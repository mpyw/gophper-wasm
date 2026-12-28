//go:build !arm64 && !amd64

package p40

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p39"
	"unsafe"
)

func Fn1775(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32) int32 {
	a := m.M
	var n, aa, d, ab, ac, ad, i, D, j, t, e, f, ae, af, E, ag int32
	var ah, ai, aj, ak, F, al, am, G, H, an, ao, ap, I, aq, o, ar int32
	var u, as, at, au, av, aw, ax, ay, az, aA, aB, aC, J, K, v, L int32
	var b, w, k, x, N, y, h, aD, z, aE, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, O, aO, aP, aQ, P, Q, aR, aS, R, aT, p, S, aU int32
	var aV, T, aW, q, U, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int32
	var a8, a9, ba, bb, bc, V, bd, be, A, W, r, bf, bg, bh, X, g int32
	var s, B, C, bi, Y, l, Z, bj, c int32
	n = 0
	aa = m.G0
	d = aa - 192
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+184)) = n
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	base.MemoryFill(m, d+8, n, int32(176))
	ac = Fn1752(m, l0, n)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == -1 {
		c = -1
		goto b
	}
	if l13 != 0 {
		goto o
	}
	i = d + 184
p:
	if l2 == 0 {
		goto g
	}
	D = ab & 16780304
	if l14 != 0 {
		goto q
	}
	j = d + 188
r:
	t = l2 - 1
	e = 0
s:
	f = l1 + e*432
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	switch ae - 5 {
	case 0, 8, 12, 13, 14, 15, 36, 41, 56:
		goto t
	default:
	case 40:
		goto u
	}
i:
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if l5&ag != l5 {
		g = e
		goto c
	}
u:
	ah = Fn1776(m, l0, f, d+8, l3, l4, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == -1 {
		goto v
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = ak
	F = Fn1777(m, l0, f, l3, d+8, l4, 0, l5, l6, l7, l8, l9, l10, l11, l12, i, j)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	switch F + 1 {
	case 0:
		c = F
		goto b
	case 1:
		goto w
	default:
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	if am == 41 {
		goto x
	}
y:
	H = Fn1778(m, l0, f)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	switch H + 1 {
	case 0:
		c = H
		goto b
	case 1:
		g = e
		goto c
	default:
	}
z:
	ap = *(*int32)(unsafe.Add(a, uint32(l12)))
	I = Fn1779(m, l0, f, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if I != 0 {
		goto A
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(f)+160)))
	if ar == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	if D != 0 {
		goto j
	}
	u = 1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	*(*int32)(unsafe.Add(a, uint32(l11))) = u
	*(*int32)(unsafe.Add(a, uint32(l10))) = u
	as = *(*int32)(unsafe.Add(a, uint32(l12)))
	if as == 0 {
		goto B
	}
C:
	av = Fn1780(m, l0, f)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == -1 {
		c = -1
		goto b
	}
j:
	ax = *(*int32)(unsafe.Add(a, uint32(d)+164))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	az = Fn1781(m, l0, f, ax, l4, ay)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az != 1 {
		g = e
		goto c
	}
	aB = Fn1752(m, l0, 1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == -1 {
		c = -1
		goto b
	}
	J = e + 1
	if uint32(l2) <= uint32(J) {
		goto D
	}
	K = e
	v = J
	L = 1
E:
	w = l1 + v*432
	x = v
	y = K
	b = w
	k = x
	N = y
F:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	if h == 0 {
		r = N
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b+20)))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aD
	if uint32(L) < uint32(h) {
		goto G
	}
	aE = Fn1776(m, l0, b, d+8, l3, l4, h)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == -1 {
		goto H
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aH&2 != 0 {
		goto I
	}
J:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(b+10))))
	if aL&254 == 2 {
		goto K
	}
L:
	O = Fn1777(m, l0, b, l3, d+8, l4, h, l5, l6, l7, l8, l9, l10, l11, l12, i, j)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	switch O + 1 {
	case 0:
		c = O
		goto b
	case 1:
		goto M
	default:
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b+6))))
	if aQ == 41 {
		goto N
	}
O:
	Q = Fn1778(m, l0, b)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	switch Q + 1 {
	case 0:
		c = Q
		goto b
	case 1:
		goto P
	default:
	}
Q:
	R = h << 4
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = R + aT
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 1
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b+6))))
	if S == 47 {
		goto R
	}
	aU = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if aU == 0 {
		goto S
	}
	if S == 3 {
		goto f
	}
k:
	aV = *(*int32)(unsafe.Add(a, uint32(l12)))
	T = Fn1779(m, l0, b, aV)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if T != 0 {
		goto T
	}
	U = b + 160
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if aX != 0 {
		goto U
	}
V:
	if D != 0 {
		goto l
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if aY == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	aZ = *(*int32)(unsafe.Add(a, uint32(l10)))
	if aZ != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l10))) = 1
	a0 = *(*int32)(unsafe.Add(a, uint32(l12)))
	if a0 != 0 {
		goto m
	}
	a1 = Fn1748(m, l0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 == -1 {
		c = -1
		goto b
	}
m:
	a3 = *(*int32)(unsafe.Add(a, uint32(l11)))
	if a3 == 0 {
		goto n
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if a4&16 != 0 {
		goto n
	}
	a5 = Fn1745(m, l0, 9298503, 0)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 == -1 {
		c = -1
		goto b
	}
n:
	a7 = Fn1780(m, l0, b)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 == -1 {
		c = -1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l11))) = 1
l:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+164))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bb = Fn1781(m, l0, b, a9, l4, ba+R)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	V = h - base.B2i32(bb <= 0) + 1
	bd = Fn1752(m, l0, V)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd != -1 {
		A = V
		goto h
	}
	c = -1
b:
	m.G0 = d + 192
	return c
a:
	return 0
o:
	i = l13
	goto p
g:
	bj = *(*int32)(unsafe.Add(a, uint32(i)))
	c = bj
	goto b
q:
	j = l14
	goto r
d:
	Z = l + 1
	if uint32(Z) < uint32(l2) {
		e = Z
		goto s
	}
	goto g
c:
	if uint32(t) < uint32(g) {
		goto W
	}
	s = t
X:
	if uint32(t) <= uint32(g) {
		goto Y
	}
	B = g
	C = l1 + 434 + g*432
Z:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if bi == 0 {
		l = B
		goto d
	}
	Y = B + 1
	if s != Y {
		B = Y
		C = C + 432
		goto Z
	}
	l = s
	goto d
t:
	af = *(*int32)(unsafe.Add(a, uint32(f)+28))
	E = af & 96
	if l6 != 0 {
		goto aa
	}
	if E == 32 {
		g = e
		goto c
	}
	goto i
aa:
	if E != 64 {
		goto i
	}
	g = e
	goto c
v:
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+168))
	if aj != -1 {
		g = e
		goto c
	}
	l = e
	goto d
w:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ao != 33 {
		g = e
		goto c
	}
	goto z
x:
	G = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = G
	*(*int32)(unsafe.Add(a, uint32(i))) = G
	goto y
A:
	o = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = o
	*(*int32)(unsafe.Add(a, uint32(l11))) = o
	*(*int32)(unsafe.Add(a, uint32(l10))) = o
	*(*int32)(unsafe.Add(a, uint32(i))) = o
	*(*int32)(unsafe.Add(a, uint32(l12))) = 0
	c = I
	goto b
B:
	at = Fn1748(m, l0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == -1 {
		c = -1
		goto b
	}
	goto C
e:
	bf = *(*int32)(unsafe.Add(a, uint32(l10)))
	if bf != 0 {
		goto ab
	}
ac:
	bg = *(*int32)(unsafe.Add(a, uint32(j)))
	if bg != 0 {
		goto ad
	}
ae:
	l = r
	goto d
D:
	r = e
	goto e
af:
	r = k
	goto e
h:
	W = k + 1
	if uint32(W) < uint32(l2) {
		K = k
		v = W
		L = A
		goto E
	}
	goto af
f:
	A = h
	goto h
ag:
	r = z - 1
	goto e
G:
	z = k + 1
	if uint32(l2) <= uint32(z) {
		goto ag
	}
	w = b + 432
	x = z
	y = k
	b = w
	k = x
	N = y
	goto F
H:
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+168))
	if aG != -1 {
		g = k
		goto c
	}
	A = h
	goto h
I:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+h<<4-16)))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aI + aK
	goto J
K:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+h<<4)+8))
	if aN == 1 {
		goto f
	}
	goto L
M:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	if aP == 33 {
		goto Q
	}
	goto f
N:
	P = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	goto O
P:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(aS+h<<4)+8)) = 0
	goto f
R:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 0
	goto k
S:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 1
	goto k
T:
	q = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = q
	*(*int32)(unsafe.Add(a, uint32(l11))) = q
	*(*int32)(unsafe.Add(a, uint32(l10))) = q
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	*(*int32)(unsafe.Add(a, uint32(l12))) = 0
	c = T
	goto b
U:
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	goto V
ab:
	*(*int32)(unsafe.Add(a, uint32(l12))) = 0
	goto ac
ad:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if bh&32 == 0 {
		goto g
	}
	X = 0
	*(*int32)(unsafe.Add(a, uint32(l10))) = X
	*(*int32)(unsafe.Add(a, uint32(l12))) = X
	goto ae
W:
	s = g
	goto X
Y:
	l = s
	goto d
}
func Fn1777(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32, l15 int32) int32 {
	a := m.M
	var eq, d, f, cf, er, es, cg, et, eu, b, ev, ew, ch, aW, e, ex int32
	var ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, ci, n, cj, o, l, aX int32
	var bp, eI, aD, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw int32
	var cx, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, aY, bq, eT, av, br int32
	var eU, eV, aZ, cy, cz, eW, eX, a0, cA, cB, eY, eZ, a1, e0, e1, a2 int32
	var bs, cC, cD, e2, e3, bt, e4, e5, a3, cE, e6, e7, bu, e8, e9, a4 int32
	var cF, cG, cH, cI, fa, fb, a5, cJ, fc, fd, a6, fe, ff, a7, fg, fh int32
	var a8, fi, fj, fk, fl, q, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv int32
	var fw, fx, fy, aE, fz, cK, fA, fB, fC, fD, fE, fF, aw, fG, cL, fH int32
	var fI, fJ, j, ax, cM, cN, cO, cP, cQ, fK, a9, fL, cR, aF, fM, ba int32
	var fN, fO, R, fP, fQ, cS, cT, bb, fR, fS, bc, cU, fT, cV, fU, ay int32
	var fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, Q, f7, f8, cW int32
	var f9, ga, gb, cX, gc, gd, ge, gf, cY, gg, bv, cZ, c0, bw, c1, bd int32
	var az, gh, aA, be, gi, gj, c2, c3, bf, bx, by, bz, gk, c4, bA, bB int32
	var gl, bC, bD, bE, bF, gm, gn, gp, gq, gr, gs, gt, c5, gu, gv, bG int32
	var gw, c6, gx, gy, gz, gA, gB, gC, gD, gE, gF, c7, p, bH, gG, bg int32
	var gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, S, gT, C, gU int32
	var gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, T, g5, g6, g7, aG, g8 int32
	var D, g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, U, hk, hl, hm int32
	var hn, ho, hp, hq, hr, bI, bJ, c8, hs, bK, bL, c9, ht, V, hu, hv int32
	var aH, bM, hw, hx, hy, hz, hA, bN, hB, da, aI, hC, hD, bh, db, bO int32
	var dc, hE, hF, hG, hH, bP, dd, hI, hJ, aB, hK, aJ, de, aC, df, dg int32
	var bi, hL, dh, bQ, di, dj, bR, dk, E, dl, F, hM, dm, hN, dn, hO int32
	var do, hP, dp, hQ, dq, hR, dr, hS, ds, hT, bS, dt, du, bT, hU, dv int32
	var bU, hV, hW, hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, W, h8 int32
	var G, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik, X, il, im, in int32
	var aK, bV, bW, io, H, ip, iq, ir, is, it, iu, iv, iw, ix, iy, iz int32
	var Y, iA, iB, iC, iD, iE, iF, iG, iH, bX, bY, dw, iI, bZ, b0, dx int32
	var iJ, Z, iK, iL, aL, b1, iM, iN, iO, iP, iQ, b2, iR, iS, iT, iU int32
	var iV, iW, iX, iY, iZ, i0, i1, i2, aa, i3, I, i4, i5, i6, i7, i8 int32
	var i9, ja, jb, jc, jd, je, ab, jf, jg, jh, aM, ji, J, jj, jk, jl int32
	var jm, jn, jo, jp, jq, jr, js, jt, ac, ju, jv, jw, jx, jy, jz, jA int32
	var jB, b3, b4, dy, jC, b5, b6, dz, jD, ad, jE, jF, aN, b7, jG, jH int32
	var jI, jJ, jK, b8, jL, jM, jN, jO, dA, jP, K, jQ, jR, jS, jT, jU int32
	var jV, jW, jX, jY, jZ, j0, ae, j1, j2, j3, j4, j5, j6, j7, j8, b9 int32
	var ca, dB, j9, cb, cc, dC, ka, af, kb, kc, aO, cd, kd, ce, dD, ke int32
	var kf, kg, kh, ki, kj, kk, kl, km, kn, ko, kp, kq, kr, ks, kt, ku int32
	var kv, ag, kw, L, kx, ky, kz, kA, kB, kC, kD, kE, kF, kG, kH, ah int32
	var kI, kJ, kK, aP, dE, kL, c int32
	var dF, w, x, dG, dH, dI, dJ, dK, ai, dL, dM, dN, dO, dP, dQ, dR int64
	var kM, kN, dS, k, r, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3 int64
	var d4, kO, aj, d5, d6, d7, d8, d9, ea, eb, kP, kQ, kR, s, y, g int64
	var ak, kS, kT, al, N, kU, kV, am, kW, t, z, an, ec, ed, ee, ef int64
	var eg, eh, ei, h, ao, kX, kY, ap, O, kZ, k0, aq, k1, u, A, i int64
	var ar, k2, k3, as, P, k4, k5, at, k6, B, aQ, aR, aS, aT, au, ej int64
	var ek, el, em, en, eo, ep, aU, aV, v int64
	var k7, k8, k9, la, bj, lb, lc, ld, le, bk, lf, lg, lh, li, bl float32
	var lj, lk, ll, lm, bm, ln, lo, lp, lq, bn, lr, ls, lt, lu, bo float64
	_, _, _, _, _, _, _, _ = eD, eN, eR, fq, fu, fB, fE, fY
	eq = m.G0
	d = eq - 400
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+396)) = f
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(l9))))
	er = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+208)))
	if uint32(er) <= uint32(cf) {
		goto aK
	}
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(l10))))
	et = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+210)))
	if uint32(et) <= uint32(cg) {
		goto aL
	}
	b = l0 + 80
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	ew = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	ch = 1
	aW = *(*int32)(unsafe.Add(a, uint32(l3)+152))
	e = *(*int32)(unsafe.Add(a, uint32(l3)+156))
	Fn1782(m, l0, b, ev, ew&ch, aW, l4+f, e, l1)
	a = m.M
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if ex&ch != 0 {
		goto aM
	}
aN:
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if eH&1 == 0 {
		j = f
		goto R
	}
	ci = int32(*(*int8)(unsafe.Add(a, uint32(l1)+8)))
	n = ci & 32
	cj = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	dF = base.I64_extend_i32_s(cj)
	if 0 <= ci {
		r = dF
		goto S
	}
	o = 0
	w = dF + base.I64_extend_i32_u(f)
	if w < 0 {
		c = o
		goto a
	}
	x = base.I64_extend_i32_u(e)
	if uint64(x) < uint64(w) {
		c = o
		goto a
	}
	l = f + aW + cj
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if l8 == 0 {
		aD = aX
		goto T
	}
	bp = aX - 7
	if 53 < uint32(bp&255) {
		aD = aX
		goto T
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(15199858582094655))>>(uint(base.I64_extend_i32_u(bp))%64)))&1 == 0 {
		aD = aX
		goto T
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(bp&255)+uint32(_consts[0]))))
	aD = eI
T:
	switch aD - 1 {
	case 0:
		goto aO
	case 1:
		goto aP
	default:
	case 3:
		goto aQ
	case 6:
		goto aR
	case 7, 38:
		goto aS
	case 9:
		goto aT
	case 10, 39:
		goto aU
	case 22:
		goto aV
	case 24:
		goto aW
	case 25:
		goto aX
	case 60:
		goto aY
	}
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if eL&1 == 0 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = aD
	eM = *(*int32)(unsafe.Add(a, _consts[1]))
	eN = Fn27900(m, eM, 9324575, d+128)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto b
	}
	c = o
a:
	m.G0 = d + 400
	return c
aK:
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = cf
	Fn1744(m, l0, 0, 8935190, d+208)
	a = m.M
	es = m.ExcPending
	if es == 0 {
		c = -1
		goto a
	}
b:
	return 0
aL:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = cg
	Fn1744(m, l0, 0, 8935220, d+192)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto b
	}
	c = -1
	goto a
aM:
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	ez = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(l9))))
	eB = int32(*(*uint16)(unsafe.Add(a, uint32(l10))))
	*(*int32)(unsafe.Add(a, uint32(d+184))) = eB
	*(*int32)(unsafe.Add(a, uint32(d+180))) = eA
	*(*int32)(unsafe.Add(a, uint32(d+176))) = e
	*(*int32)(unsafe.Add(a, uint32(d)+172)) = l4
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+164)) = ez
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = ey
	eC = *(*int32)(unsafe.Add(a, _consts[1]))
	eD = Fn27900(m, eC, 9343432, d+160)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto b
	}
	Fn1783(m, f, b)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto b
	}
	Fn1768(m, l1)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto b
	}
	goto aN
R:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	switch ax - 1 {
	case 0:
		goto aZ
	case 1, 6, 9:
		goto a0
	default:
	case 3, 5, 7, 8, 10, 11, 13, 14, 15, 20, 21, 22, 32, 33, 34:
		goto a1
	case 4, 12, 19, 60:
		goto a2
	case 16:
		goto a3
	case 35, 36, 37:
		goto a4
	case 40:
		goto a5
	case 44:
		goto a6
	case 45:
		goto a7
	case 48, 49, 50:
		goto a8
	}
f:
	p = 1
	if l8 == 0 {
		bg = ax
		goto U
	}
	bH = ax - 7
	if 53 < uint32(bH&255) {
		bg = ax
		goto U
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(15199858582094655))>>(uint(base.I64_extend_i32_u(bH))%64)))&1 == 0 {
		bg = ax
		goto U
	}
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(bH&255)+uint32(_consts[0]))))
	bg = gG
U:
	switch bg - 1 {
	case 0:
		goto a9
	case 1, 54, 57:
		goto ba
	case 2, 16, 19, 44, 45, 46, 47, 48, 49, 50:
		c = p
		goto a
	case 3, 5, 13:
		goto bb
	case 4, 17, 18, 60:
		goto bc
	case 6, 56, 59:
		goto bd
	case 7, 8, 14:
		goto be
	case 9, 55, 58:
		goto bf
	case 10, 11, 15:
		goto bg
	case 12:
		goto bh
	case 20, 21, 22:
		goto bi
	case 23, 26, 29, 41, 51:
		goto bj
	case 24, 27, 30, 42:
		goto bk
	case 25, 28, 31, 43:
		goto bl
	case 32:
		goto bm
	case 33:
		goto bn
	case 34:
		goto bo
	case 35:
		goto bp
	case 36:
		goto bq
	case 37:
		goto br
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	Fn1746(m, l0, 9251089, d)
	a = m.M
	kj = m.ExcPending
	if kj != 0 {
		goto b
	}
	c = 0
	goto a
S:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if l8 == 0 {
		av = aY
		goto V
	}
	bq = aY - 7
	if 53 < uint32(bq&255) {
		av = aY
		goto V
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(15199858582094655))>>(uint(base.I64_extend_i32_u(bq))%64)))&1 == 0 {
		av = aY
		goto V
	}
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(bq&255)+uint32(_consts[0]))))
	av = eT
V:
	switch av - 1 {
	case 0:
		goto bs
	case 1:
		goto bt
	default:
	case 3:
		goto bu
	case 6:
		goto bv
	case 7, 38:
		goto bw
	case 9:
		goto bx
	case 10, 39:
		goto by
	case 22:
		goto bz
	case 24:
		goto bA
	case 25:
		goto bB
	case 60:
		goto bC
	}
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if fo&1 == 0 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = av
	fp = *(*int32)(unsafe.Add(a, _consts[1]))
	fq = Fn27900(m, fp, 9324618, d+96)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto b
	}
	c = 0
	goto a
c:
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if eP&1 == 0 {
		r = k
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(d)+144)) = k
	eQ = *(*int32)(unsafe.Add(a, _consts[1]))
	eR = Fn27900(m, eQ, 9322275, d+144)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto b
	}
	r = k
	goto S
bE:
	dS = 255
	k = base.I64_extend_i32_u(ck)&dS | base.I64_extend_i32_u(cl)&dS<<8
	goto c
aY:
	if uint32(e) < uint32(f) {
		c = o
		goto a
	}
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if uint32(e-f) < uint32(eJ) {
		c = o
		goto a
	}
	kN = Fn27937(m, b, 0, 8)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto b
	}
	k = kN
	goto c
aW:
	if uint64(x-w) < 8 {
		c = o
		goto a
	}
	kM = *(*int64)(unsafe.Add(a, uint32(l)))
	k = kM
	goto c
aX:
	if uint64(x-w) < 8 {
		c = o
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l)))
	dL = 56
	dM = 65280
	dN = 40
	dO = 16711680
	dP = 24
	dQ = 4278190080
	dR = 8
	k = ai<<(uint(dL)%64) | ai&dM<<(uint(dN)%64) | (ai&dO<<(uint(dP)%64) | ai&dQ<<(uint(dR)%64)) | (int64(uint64(ai)>>(uint(dR)%64))&dQ | int64(uint64(ai)>>(uint(dP)%64))&dO | (int64(uint64(ai)>>(uint(dN)%64))&dM | int64(uint64(ai)>>(uint(dL)%64))))
	goto c
aV:
	if uint64(x-w) < 4 {
		c = o
		goto a
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if n != 0 {
		k = base.I64_extend_i32_s(cv | (cw<<16 | cx<<24 | cu<<8))
		goto c
	}
	k = base.I64_extend_i32_u(cv) | (base.I64_extend_i32_u(cw)<<16 | base.I64_extend_i32_u(cx)<<24 | base.I64_extend_i32_u(cu)<<8)
	goto c
aU:
	if uint64(x-w) < 4 {
		c = o
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l)))
	if n != 0 {
		k = base.I64_extend_i32_s(ct)
		goto c
	}
	k = base.I64_extend_i32_u(ct)
	goto c
aS:
	if uint64(x-w) < 4 {
		c = o
		goto a
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if n != 0 {
		k = base.I64_extend_i32_s(cq | (cr<<16 | cs<<24 | cp<<8))
		goto c
	}
	k = base.I64_extend_i32_u(cq) | (base.I64_extend_i32_u(cr)<<16 | base.I64_extend_i32_u(cs)<<24 | base.I64_extend_i32_u(cp)<<8)
	goto c
aQ:
	if uint64(x-w) < 4 {
		c = o
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(l)))
	if n != 0 {
		goto bF
	}
	dK = base.I64_extend_i32_u(co)
bG:
	k = dK
	goto c
aT:
	if uint64(x-w) < 2 {
		c = o
		goto a
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if n != 0 {
		k = base.I64_extend16_s(base.I64_extend_i32_u(cm | cn<<8))
		goto c
	}
	dJ = 255
	k = base.I64_extend_i32_u(cm)&dJ | base.I64_extend_i32_u(cn)&dJ<<8
	goto c
aR:
	if uint64(x-w) < 2 {
		c = o
		goto a
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if n == 0 {
		goto bE
	}
	k = base.I64_extend16_s(base.I64_extend_i32_u(ck&255 | cl<<8))
	goto c
aP:
	if uint64(x-w) < 2 {
		c = o
		goto a
	}
	dH = int64(*(*uint16)(unsafe.Add(a, uint32(l))))
	if n != 0 {
		goto bH
	}
	dI = dH
bI:
	k = dI
	goto c
aO:
	if uint64(x) <= uint64(w) {
		c = o
		goto a
	}
	dG = int64(*(*int8)(unsafe.Add(a, uint32(l))))
	if n != 0 {
		k = dG
		goto c
	}
	k = dG & 255
	goto c
bH:
	dI = base.I64_extend16_s(dH)
	goto bI
bF:
	dK = base.I64_extend_i32_s(co)
	goto bG
W:
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	cL = 0
	Fn1782(m, l0, b, fG, cL, aW, aw, e, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aw
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if fH&1 == cL {
		j = aw
		goto R
	}
	Fn1783(m, aw, b)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto b
	}
	Fn1768(m, l1)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto b
	}
	j = aw
	goto R
bJ:
	if l5 == 0 {
		goto bK
	}
	fw = *(*int32)(unsafe.Add(a, uint32(d)+396))
	fx = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	fy = *(*int32)(unsafe.Add(a, uint32(fx+l5<<4-16)))
	aE = fw + fy
	*(*int32)(unsafe.Add(a, uint32(d)+396)) = aE
	fz = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	cK = fz & 1
	if aE == 0 {
		goto bL
	}
	if cK == 0 {
		aw = aE
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = aE
	fD = *(*int32)(unsafe.Add(a, _consts[1]))
	fE = Fn27900(m, fD, 9302625, d+112)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto b
	}
	aw = aE
	goto W
d:
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if fm&4 != 0 {
		goto bJ
	}
	fn = *(*int32)(unsafe.Add(a, uint32(d)+396))
	aw = fn
	goto W
bC:
	a8 = 0
	if uint32(e) < uint32(f) {
		c = a8
		goto a
	}
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if uint32(e-f) < uint32(fi) {
		c = a8
		goto a
	}
	kP = Fn27937(m, b, 0, 8)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto b
	}
	fk = Fn1785(m, l0, l1, d+396, kP, r)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto b
	}
	if fk != 0 {
		c = a8
		goto a
	}
	q = a8
	goto d
bB:
	a7 = 0
	if uint32(e) < uint32(f) {
		c = a7
		goto a
	}
	if uint32(e-f) < 8 {
		c = a7
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	d5 = 56
	d6 = 65280
	d7 = 40
	d8 = 16711680
	d9 = 24
	ea = 4278190080
	eb = 8
	fg = Fn1785(m, l0, l1, d+396, aj<<(uint(d5)%64)|aj&d6<<(uint(d7)%64)|(aj&d8<<(uint(d9)%64)|aj&ea<<(uint(eb)%64))|(int64(uint64(aj)>>(uint(eb)%64))&ea|int64(uint64(aj)>>(uint(d9)%64))&d8|(int64(uint64(aj)>>(uint(d7)%64))&d6|int64(uint64(aj)>>(uint(d5)%64)))), r)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto b
	}
	if fg == 0 {
		q = a7
		goto d
	}
	c = a7
	goto a
bA:
	a6 = 0
	if uint32(e) < uint32(f) {
		c = a6
		goto a
	}
	if uint32(e-f) < 8 {
		c = a6
		goto a
	}
	kO = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	fe = Fn1785(m, l0, l1, d+396, kO, r)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto b
	}
	if fe == 0 {
		q = a6
		goto d
	}
	c = a6
	goto a
bu:
	a5 = 0
	if uint32(e) < uint32(f) {
		c = a5
		goto a
	}
	if uint32(e-f) < 4 {
		c = a5
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if n != 0 {
		goto bM
	}
	d4 = base.I64_extend_i32_u(cJ)
bN:
	fc = Fn1785(m, l0, l1, d+396, d4, r)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto b
	}
	if fc == 0 {
		q = a5
		goto d
	}
	c = a5
	goto a
bz:
	a4 = 0
	if uint32(e) < uint32(f) {
		c = a4
		goto a
	}
	if uint32(e-f) < 4 {
		c = a4
		goto a
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+82)))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+83)))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+81)))
	if n != 0 {
		goto bO
	}
	d3 = base.I64_extend_i32_u(cF) | (base.I64_extend_i32_u(cH)<<16 | base.I64_extend_i32_u(cI)<<24 | base.I64_extend_i32_u(cG)<<8)
bP:
	fa = Fn1785(m, l0, l1, d+396, d3, r)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto b
	}
	if fa == 0 {
		q = a4
		goto d
	}
	c = a4
	goto a
by:
	a3 = 0
	if uint32(e) < uint32(f) {
		c = a3
		goto a
	}
	if uint32(e-f) < 4 {
		c = a3
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b)))
	if av == 40 {
		goto bQ
	}
	bu = cE
bR:
	if n != 0 {
		goto bS
	}
	d2 = base.I64_extend_i32_u(bu)
bT:
	e8 = Fn1785(m, l0, l1, d+396, d2, r)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto b
	}
	if e8 == 0 {
		q = a3
		goto d
	}
	c = a3
	goto a
bw:
	a2 = 0
	if uint32(e) < uint32(f) {
		c = a2
		goto a
	}
	if uint32(e-f) < 4 {
		c = a2
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	cC = 8
	cD = int32(uint32((bs^base.I32_rotr(bs, int32(16)))&-16711936)>>(uint(cC)%32)) ^ base.I32_rotr(bs, cC)
	if av == 39 {
		goto bU
	}
	bt = cD
bV:
	if n != 0 {
		goto bW
	}
	d1 = base.I64_extend_i32_u(bt)
bX:
	e4 = Fn1785(m, l0, l1, d+396, d1, r)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto b
	}
	if e4 == 0 {
		q = a2
		goto d
	}
	c = a2
	goto a
bt:
	a1 = 0
	if uint32(e) < uint32(f) {
		c = a1
		goto a
	}
	if uint32(e-f) < 2 {
		c = a1
		goto a
	}
	dZ = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+80)))
	if n != 0 {
		goto bY
	}
	d0 = dZ
bZ:
	e0 = Fn1785(m, l0, l1, d+396, d0, r)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto b
	}
	if e0 == 0 {
		q = a1
		goto d
	}
	c = a1
	goto a
bx:
	a0 = 0
	if uint32(e) < uint32(f) {
		c = a0
		goto a
	}
	if uint32(e-f) < 2 {
		c = a0
		goto a
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+81)))
	if n != 0 {
		goto b0
	}
	dX = 255
	dY = base.I64_extend_i32_u(cA)&dX | base.I64_extend_i32_u(cB)&dX<<8
b1:
	eY = Fn1785(m, l0, l1, d+396, dY, r)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto b
	}
	if eY == 0 {
		q = a0
		goto d
	}
	c = a0
	goto a
bv:
	aZ = 0
	if uint32(e) < uint32(f) {
		c = aZ
		goto a
	}
	if uint32(e-f) < 2 {
		c = aZ
		goto a
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+81)))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if n != 0 {
		goto b2
	}
	dV = 255
	dW = base.I64_extend_i32_u(cy)&dV | base.I64_extend_i32_u(cz)&dV<<8
b3:
	eW = Fn1785(m, l0, l1, d+396, dW, r)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto b
	}
	if eW == 0 {
		q = aZ
		goto d
	}
	c = aZ
	goto a
bs:
	br = 0
	if uint32(e) <= uint32(f) {
		c = br
		goto a
	}
	dT = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if n != 0 {
		goto b4
	}
	dU = dT
b5:
	eU = Fn1785(m, l0, l1, d+396, dU, r)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto b
	}
	if eU == 0 {
		q = br
		goto d
	}
	c = br
	goto a
b4:
	dU = base.I64_extend8_s(dT)
	goto b5
b2:
	dW = base.I64_extend16_s(base.I64_extend_i32_u(cy&255 | cz<<8))
	goto b3
b0:
	dY = base.I64_extend16_s(base.I64_extend_i32_u(cA&255 | cB<<8))
	goto b1
bY:
	d0 = base.I64_extend16_s(dZ)
	goto bZ
bU:
	e2 = Fn1786(m, l0, cD)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto b
	}
	bt = e2
	goto bV
bW:
	d1 = base.I64_extend_i32_s(bt)
	goto bX
bQ:
	e6 = Fn1786(m, l0, cE)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto b
	}
	bu = e6
	goto bR
bS:
	d2 = base.I64_extend_i32_s(bu)
	goto bT
bO:
	d3 = base.I64_extend_i32_s(cH<<16 | cI<<24 | cG<<8 | cF)
	goto bP
bM:
	d4 = base.I64_extend_i32_s(cJ)
	goto bN
bD:
	c = 0
	goto a
bK:
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if fs&1 == 0 {
		c = q
		goto a
	}
	ft = *(*int32)(unsafe.Add(a, _consts[1]))
	fu = Fn27911(m, 9316746, 27, 1, ft)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto b
	}
	c = q
	goto a
bL:
	if cK == 0 {
		c = q
		goto a
	}
	fA = *(*int32)(unsafe.Add(a, _consts[1]))
	fB = Fn27911(m, 9304513, 23, 1, fA)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto b
	}
	c = q
	goto a
a6:
	gD = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if gD&16780304 != 0 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = l1 + 160
	gE = Fn1745(m, l0, 8580213, d+80)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto b
	}
	if gE == -1 {
		goto b7
	}
	c7 = 1
b8:
	c = c7
	goto a
a7:
	if uint32(e) < uint32(j) {
		goto b9
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	gg = base.B2i32(cY == 94)
	if cY == 94 {
		goto ca
	}
	bv = l1 + 32
cb:
	cZ = d + 216
	c0 = -1
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	if c1 == bw {
		bB = c0
		goto X
	}
	bd = c1
cc:
	az = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	if az != 0 {
		goto cd
	}
ce:
	c3 = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	if bw != c3 {
		bd = c3
		goto cc
	}
	bB = c0
X:
	if bB == -1 {
		goto cf
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bE = bD << 4
	bF = Fn9485(m, bE)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bF
	if bF == 0 {
		goto cg
	}
	if bE != 0 {
		goto ch
	}
ci:
	gq = *(*int32)(unsafe.Add(a, uint32(l12)))
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if gr&16 != 0 {
		goto cj
	}
ck:
	gs = int32(*(*uint16)(unsafe.Add(a, uint32(l10))))
	gt = gs + 1
	*(*uint16)(unsafe.Add(a, uint32(l10))) = uint16(gt)
	*(*int32)(unsafe.Add(a, uint32(d)+212)) = 0
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	gu = *(*int32)(unsafe.Add(a, uint32(d)+216))
	gv = *(*int32)(unsafe.Add(a, uint32(d)+220))
	bG = Fn1775(m, l0, gu, gv, l2, l4+j, l6, l7, gg^l8, l9, l10, l11, l12, l13, l14, d+212)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto b
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+212))
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = base.I64_extend_i32_s(c6)
	gx = *(*int32)(unsafe.Add(a, uint32(l15)))
	*(*int32)(unsafe.Add(a, uint32(l15))) = c6 | gx
	gy = int32(*(*uint16)(unsafe.Add(a, uint32(l10))))
	gz = gy - 1
	*(*uint16)(unsafe.Add(a, uint32(l10))) = uint16(gz)
	gA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn9438(m, gA)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bC
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bD
	if bG == 1 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(l12))) = gq
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c5
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = j
	if bG != 0 {
		c = bG
		goto a
	}
	gC = *(*int32)(unsafe.Add(a, uint32(l15)))
	c = gC
	goto a
a5:
	a9 = 0
	fL = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	cR = 1
	aF = j + (a9-fL&cR)&l4
	if uint32(e) <= uint32(aF-cR) {
		c = a9
		goto a
	}
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if fM&1 != 0 {
		R = a9
		goto Y
	}
	ba = Fn9458(m)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto b
	}
	if ba == 0 {
		R = a9
		goto Y
	}
	kQ = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(ba))) = kQ
	fO = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = fO
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	R = ba
Y:
	if R == 0 {
		goto cm
	}
	fP = int32(*(*uint16)(unsafe.Add(a, uint32(l9))))
	fQ = fP + 1
	*(*uint16)(unsafe.Add(a, uint32(l9))) = uint16(fQ)
	base.MemoryCopy(m, d+216, l2, int32(176))
	*(*int64)(unsafe.Add(a, uint32(d)+380)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+372)) = e - aF
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = aF + aW
	cS = *(*int32)(unsafe.Add(a, uint32(l0)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+12))
	if cT == cS {
		goto cn
	}
	bb = cT
co:
	fR = *(*int32)(unsafe.Add(a, uint32(bb)))
	fS = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	bc = 0
	cU = Fn1775(m, l0, fR, fS, d+216, bc, 32, l7, bc, l9, l10, l11, l12, l13, bc, bc)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto b
	}
	if cU != 0 {
		ay = cU
		goto Z
	}
	cV = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	fU = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cV != fU {
		bb = cV
		goto co
	}
	ay = 0
Z:
	Fn1733(m, d+216)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto b
	}
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if fW&1 != 0 {
		goto cp
	}
cq:
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if f0&1 != 0 {
		goto cr
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	kR = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = kR
	f5 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = f5
	Fn9438(m, R)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto b
	}
	Q = f4
cs:
	if Q != 0 {
		goto aa
	}
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if f7&1 == 0 {
		goto aa
	}
	c = -1
	goto a
a3:
	if uint32(j) <= uint32(e) {
		goto f
	}
	c = 0
	goto a
a2:
	cQ = 0
	if uint32(e) < uint32(j) {
		c = cQ
		goto a
	}
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if uint32(e-j) < uint32(fK) {
		c = cQ
		goto a
	}
	goto f
a8:
	cP = 0
	if uint32(e) < uint32(j) {
		c = cP
		goto a
	}
	if 15 < uint32(e-j) {
		goto f
	}
	c = cP
	goto a
a4:
	cO = 0
	if uint32(e) < uint32(j) {
		c = cO
		goto a
	}
	if 7 < uint32(e-j) {
		goto f
	}
	c = cO
	goto a
a1:
	cN = 0
	if uint32(e) < uint32(j) {
		c = cN
		goto a
	}
	if 3 < uint32(e-j) {
		goto f
	}
	c = cN
	goto a
a0:
	cM = 0
	if uint32(e) < uint32(j) {
		c = cM
		goto a
	}
	if 1 < uint32(e-j) {
		goto f
	}
	c = cM
	goto a
aZ:
	if uint32(j) < uint32(e) {
		goto f
	}
	c = 0
	goto a
cm:
	c = -1
	goto a
cn:
	ay = -1
	goto Z
cp:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = ay
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aF
	fX = *(*int32)(unsafe.Add(a, _consts[1]))
	fY = Fn27900(m, fX, 9326312, d+48)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto b
	}
	goto cq
aa:
	if ay != 1 {
		goto ab
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f8&16780304 != 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aF
	cW = -1
	f9 = Fn1745(m, l0, l1+160, d+32)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto b
	}
	if f9 != -1 {
		goto ac
	}
	if Q == 0 {
		c = cW
		goto a
	}
	Fn9438(m, Q)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto b
	}
	c = cW
	goto a
cr:
	f1 = *(*int32)(unsafe.Add(a, uint32(R)))
	Fn9438(m, f1)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto b
	}
	Fn9438(m, R)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto b
	}
	Q = 0
	goto cs
ab:
	if Q == 0 {
		goto ct
	}
	Fn9438(m, Q)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto b
	}
	c = ay
	goto a
ac:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = Q
	cX = -1
	gc = Fn1745(m, l0, 8580213, d+16)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto b
	}
	if gc != -1 {
		goto ab
	}
	if Q == 0 {
		c = cX
		goto a
	}
	Fn9438(m, Q)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto b
	}
	c = cX
	goto a
ct:
	c = ay
	goto a
b9:
	c = 0
	goto a
ca:
	bv = l1 + 33
	goto cb
cu:
	*(*int32)(unsafe.Add(a, uint32(cZ))) = aA
	bf = be + 1
	if uint32(bf) < uint32(az) {
		goto cv
	}
	bx = bf
cw:
	if uint32(az) <= uint32(bf) {
		bA = bx
		goto ad
	}
	by = aA + 434
	bz = bf
cx:
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if gk != 0 {
		goto cy
	}
	bA = bz
ad:
	*(*int32)(unsafe.Add(a, uint32(cZ)+4)) = bA - be
	bB = 0
	goto X
cd:
	gh = *(*int32)(unsafe.Add(a, uint32(bd)))
	aA = gh
	be = 0
cz:
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(aA+6))))
	if gi == 45 {
		goto cA
	}
cB:
	c2 = be + 1
	if az != c2 {
		aA = aA + 432
		be = c2
		goto cz
	}
	goto ce
cA:
	gj = Fn27948(m, aA+32, bv)
	a = m.M
	if gj == 0 {
		goto cu
	}
	goto cB
cv:
	bx = az
	goto cw
cy:
	c4 = bz + 1
	if uint32(c4) < uint32(az) {
		by = by + 432
		bz = c4
		goto cx
	}
	bA = bx
	goto ad
cf:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = bv
	Fn1744(m, l0, 0, 9259565, d - -64)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto b
	}
	c = -1
	goto a
cg:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bC
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bD
	gn = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn1744(m, l0, gn, 8656889, 0)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto b
	}
	c = -1
	goto a
ch:
	base.MemoryCopy(m, bF, bC, bE)
	goto ci
cj:
	*(*int32)(unsafe.Add(a, uint32(l12))) = 0
	goto ck
cl:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c5
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = j
	c = 1
	goto a
b6:
	c = 1
	goto a
b7:
	c7 = -1
	goto b8
e:
	dE = 0
	Fn1746(m, l0, 9251045, dE)
	a = m.M
	kL = m.ExcPending
	if kL != 0 {
		goto b
	}
	c = dE
	goto a
a9:
	v = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if kk&8 != 0 {
		goto cC
	}
	if v != 0 {
		goto cD
	}
cE:
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if kI&64 == 0 {
		goto ae
	}
cF:
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	kK = kJ ^ -1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(kK)
ae:
	aP = 0
D:
	if aP != -1 {
		c = p
		goto a
	}
	goto e
br:
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	if aV == 0 {
		goto af
	}
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	switch ki&7 - 3 {
	case 0:
		goto cG
	case 1:
		goto cH
	case 2:
		goto cI
	case 3:
		goto cJ
	default:
	}
af:
	c = p
	goto a
bq:
	au = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	ej = 56
	ek = 65280
	el = 40
	em = 16711680
	en = 24
	eo = 4278190080
	ep = 8
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = au<<(uint(ej)%64) | au&ek<<(uint(el)%64) | (au&em<<(uint(en)%64) | au&eo<<(uint(ep)%64)) | (int64(uint64(au)>>(uint(ep)%64))&eo | int64(uint64(au)>>(uint(en)%64))&em | (int64(uint64(au)>>(uint(el)%64))&ek | int64(uint64(au)>>(uint(ej)%64))))
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	if aU == 0 {
		goto ag
	}
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	switch kh&7 - 3 {
	case 0:
		goto cK
	case 1:
		goto cL
	case 2:
		goto cM
	case 3:
		goto cN
	default:
	}
ag:
	c = p
	goto a
bp:
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	if aT == 0 {
		goto ah
	}
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	switch kg&7 - 3 {
	case 0:
		goto cO
	case 1:
		goto cP
	case 2:
		goto cQ
	case 3:
		goto cR
	default:
	}
ah:
	c = p
	goto a
bo:
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	if aS == 0 {
		goto ai
	}
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	switch kf&7 - 3 {
	case 0:
		goto cS
	case 1:
		goto cT
	case 2:
		goto cU
	case 3:
		goto cV
	default:
	}
ai:
	c = p
	goto a
bn:
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	dD = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = int32(uint32((ce^base.I32_rotr(ce, int32(16)))&-16711936)>>(uint(dD)%32)) ^ base.I32_rotr(ce, dD)
	aR = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	if aR == 0 {
		goto aj
	}
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	switch ke&7 - 3 {
	case 0:
		goto cW
	case 1:
		goto cX
	case 2:
		goto cY
	case 3:
		goto cZ
	default:
	}
aj:
	c = 1
	goto a
bm:
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	if aQ == 0 {
		goto ak
	}
	kd = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	switch kd&7 - 3 {
	case 0:
		goto c0
	case 1:
		goto c1
	case 2:
		goto c2
	case 3:
		goto c3
	default:
	}
ak:
	c = p
	goto a
bi:
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+82)))
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+81)))
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+83)))
	dA = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = jL | (jM<<16 | jN<<24 | jO<<(uint(dA)%32))
	B = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if jP&dA != 0 {
		goto c4
	}
	if B != 0 {
		goto c5
	}
c6:
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if kb&64 == 0 {
		goto al
	}
c7:
	kc = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = kc ^ -1
al:
	aO = 0
E:
	cd = aO
am:
	if cd == -1 {
		goto e
	}
	c = p
	goto a
bk:
	i = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if jG&8 != 0 {
		goto c8
	}
	if i != 0 {
		goto c9
	}
da:
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if jK&64 == 0 {
		goto an
	}
db:
	k6 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b))) = k6 ^ -1
an:
	b8 = 0
ao:
	if b8 == -1 {
		goto e
	}
	c = p
	goto a
bg:
	A = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ji&8 != 0 {
		goto dc
	}
	if A != 0 {
		goto dd
	}
de:
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if jE&64 == 0 {
		goto ap
	}
df:
	jF = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = jF ^ -1
ap:
	aN = 0
F:
	b7 = aN
aq:
	if b7 == -1 {
		goto e
	}
	c = p
	goto a
bf:
	u = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if iR&8 != 0 {
		goto dg
	}
	if u != 0 {
		goto dh
	}
di:
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if jf&64 == 0 {
		goto ar
	}
dj:
	jg = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	jh = jg ^ -1
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(jh)
ar:
	aM = 0
G:
	if aM == -1 {
		goto e
	}
	c = p
	goto a
bl:
	an = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	ec = 56
	ed = 65280
	ee = 40
	ef = 16711680
	eg = 24
	eh = 4278190080
	ei = 8
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = an<<(uint(ec)%64) | an&ed<<(uint(ee)%64) | (an&ef<<(uint(eg)%64) | an&eh<<(uint(ei)%64)) | (int64(uint64(an)>>(uint(ei)%64))&eh | int64(uint64(an)>>(uint(eg)%64))&ef | (int64(uint64(an)>>(uint(ee)%64))&ed | int64(uint64(an)>>(uint(ec)%64))))
	h = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if iM&8 != 0 {
		goto dk
	}
	if h != 0 {
		goto dl
	}
dm:
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if iQ&64 == 0 {
		goto as
	}
dn:
	k1 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b))) = k1 ^ -1
as:
	b2 = 0
at:
	if b2 == -1 {
		goto e
	}
	c = p
	goto a
be:
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bW = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = int32(uint32((bV^base.I32_rotr(bV, int32(16)))&-16711936)>>(uint(bW)%32)) ^ base.I32_rotr(bV, bW)
	z = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	io = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if io&bW != 0 {
		goto do
	}
	if z != 0 {
		goto dp
	}
dq:
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if iK&64 == 0 {
		goto au
	}
dr:
	iL = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = iL ^ -1
au:
	aL = 0
H:
	b1 = aL
av:
	if b1 == -1 {
		goto e
	}
	c = 1
	goto a
bd:
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+80)))
	bU = 8
	hV = dv<<(uint(bU)%32) | int32(uint32(dv)>>(uint(bU)%32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+80)) = uint16(hV)
	t = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if hW&bU != 0 {
		goto ds
	}
	if t != 0 {
		goto dt
	}
du:
	il = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if il&64 == 0 {
		goto aw
	}
dv:
	im = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	in = im ^ -1
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(in)
aw:
	aK = 0
I:
	if aK == -1 {
		goto e
	}
	c = 1
	goto a
bh:
	da = 0
	aI = Fn1723(m, l0, l1)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto b
	}
	if aI == -1 {
		c = da
		goto a
	}
	hD = m.G0
	bh = hD - 16
	m.G0 = bh
	db = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bO = db & 3968
	if base.I32_popcnt(bO) == 1 {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = bO
	Fn1744(m, l0, 0, 9242665, bh)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto b
	}
	aJ = -1
ax:
	m.G0 = bh + 16
	if aJ == -1 {
		c = da
		goto a
	}
	de = 128 - aI
	if uint32(aJ) < uint32(de) {
		goto dx
	}
	aC = de
dy:
	if aC == 0 {
		bT = b
		goto ay
	}
	df = aC & 7
	if df == 0 {
		goto dz
	}
	dg = df
	bi = b
dA:
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(aI+bi))))
	*(*uint8)(unsafe.Add(a, uint32(bi))) = uint8(hL)
	dh = 1
	bQ = bi + dh
	di = dg - dh
	if di != 0 {
		dg = di
		bi = bQ
		goto dA
	}
	dj = aC & -8
	bR = bQ
	dk = aI + bQ
dB:
	if uint32(aC) < 8 {
		bT = bR
		goto ay
	}
	E = dk
	dl = dj
	F = bR
dC:
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(hM)
	dm = 1
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(E+dm))))
	*(*uint8)(unsafe.Add(a, uint32(F+dm))) = uint8(hN)
	dn = 2
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(E+dn))))
	*(*uint8)(unsafe.Add(a, uint32(F+dn))) = uint8(hO)
	do = 3
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(E+do))))
	*(*uint8)(unsafe.Add(a, uint32(F+do))) = uint8(hP)
	dp = 4
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(E+dp))))
	*(*uint8)(unsafe.Add(a, uint32(F+dp))) = uint8(hQ)
	dq = 5
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(E+dq))))
	*(*uint8)(unsafe.Add(a, uint32(F+dq))) = uint8(hR)
	dr = 6
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(E+dr))))
	*(*uint8)(unsafe.Add(a, uint32(F+dr))) = uint8(hS)
	ds = 7
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(E+ds))))
	*(*uint8)(unsafe.Add(a, uint32(F+ds))) = uint8(hT)
	bS = 8
	dt = F + bS
	du = dl - bS
	if du != 0 {
		E = E + bS
		dl = du
		F = dt
		goto dC
	}
	bT = dt
ay:
	hU = 0
	*(*uint8)(unsafe.Add(a, uint32(bT))) = uint8(hU)
	c = 1
	goto a
bc:
	hB = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+207)) = uint8(hB)
	c = p
	goto a
bj:
	g = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if hw&8 != 0 {
		goto dD
	}
	if g != 0 {
		goto dE
	}
dF:
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if hA&64 == 0 {
		goto az
	}
dG:
	kW = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b))) = kW ^ -1
az:
	bN = 0
aA:
	if bN == -1 {
		goto e
	}
	c = p
	goto a
bb:
	y = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if g8&8 != 0 {
		goto dH
	}
	if y != 0 {
		goto dI
	}
dJ:
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if hu&64 == 0 {
		goto aB
	}
dK:
	hv = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = hv ^ -1
aB:
	aH = 0
J:
	bM = aH
aC:
	if bM == -1 {
		goto e
	}
	c = p
	goto a
ba:
	s = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if gH&8 != 0 {
		goto dL
	}
	if s != 0 {
		goto dM
	}
dN:
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if g5&64 == 0 {
		goto aD
	}
dO:
	g6 = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	g7 = g6 ^ -1
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(g7)
aD:
	aG = 0
K:
	if aG == -1 {
		goto e
	}
	c = p
	goto a
dL:
	if s != 0 {
		goto dP
	}
dQ:
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if gT&64 != 0 {
		goto dO
	}
	goto aD
dP:
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	switch gI&7 - 1 {
	case 0:
		goto dR
	case 1:
		goto dS
	case 2:
		goto dT
	case 3:
		goto dU
	case 4:
		goto dV
	case 5:
		goto dW
	case 6:
		goto dX
	default:
	}
	gJ = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	S = gJ & base.I32_wrap_i64(s)
g:
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(S)
	goto dQ
dX:
	if s&65535 == 0 {
		goto dY
	}
	gR = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	gS = base.I32_rem_u_s(gR, base.I32_wrap_i64(s)&65535)
	S = gS
	goto g
dW:
	if s&65535 == 0 {
		goto dZ
	}
	gP = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	gQ = base.I32_div_u_s(gP, base.I32_wrap_i64(s)&65535)
	S = gQ
	goto g
dV:
	gO = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	S = gO * base.I32_wrap_i64(s)
	goto g
dU:
	gN = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	S = gN - base.I32_wrap_i64(s)
	goto g
dT:
	gM = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	S = gM + base.I32_wrap_i64(s)
	goto g
dS:
	gL = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	S = gL ^ base.I32_wrap_i64(s)
	goto g
dR:
	gK = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	S = gK | base.I32_wrap_i64(s)
	goto g
dZ:
	aG = -1
	goto K
dY:
	aG = -1
	goto K
dM:
	C = base.I32_wrap_i64(s)
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	switch gU&7 - 1 {
	case 0:
		goto d0
	case 1:
		goto d1
	case 2:
		goto d2
	case 3:
		goto d3
	case 4:
		goto d4
	case 5:
		goto d5
	case 6:
		goto d6
	default:
	}
	gV = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	T = gV & C
h:
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(T)
	goto dN
d6:
	if C&65535 == 0 {
		goto d7
	}
	g3 = int32(*(*int16)(unsafe.Add(a, uint32(b))))
	g4 = base.I32_rem_s(g3, base.I32_extend16_s(C))
	T = g4
	goto h
d5:
	if C&65535 == 0 {
		goto d8
	}
	g1 = int32(*(*int16)(unsafe.Add(a, uint32(b))))
	g2 = base.I32_div_s(g1, base.I32_extend16_s(C))
	T = g2
	goto h
d4:
	g0 = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	T = g0 * C
	goto h
d3:
	gZ = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	T = gZ - C
	goto h
d2:
	gY = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	T = gY + C
	goto h
d1:
	gX = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	T = gX ^ C
	goto h
d0:
	gW = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	T = gW | C
	goto h
d8:
	aG = -1
	goto K
d7:
	aG = -1
	goto K
dH:
	if y != 0 {
		goto d9
	}
ea:
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if hk&64 != 0 {
		goto dK
	}
	goto aB
d9:
	D = base.I32_wrap_i64(y)
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	switch g9&7 - 1 {
	case 0:
		goto eb
	case 1:
		goto ec
	case 2:
		goto ed
	case 3:
		goto ee
	case 4:
		goto ef
	case 5:
		goto eg
	case 6:
		goto eh
	default:
	}
	ha = *(*int32)(unsafe.Add(a, uint32(b)))
	U = ha & D
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	goto ea
eh:
	if D == 0 {
		goto ei
	}
	hi = *(*int32)(unsafe.Add(a, uint32(b)))
	hj = base.I32_rem_u_s(hi, D)
	U = hj
	goto i
eg:
	if D == 0 {
		goto ej
	}
	hg = *(*int32)(unsafe.Add(a, uint32(b)))
	hh = base.I32_div_u_s(hg, D)
	U = hh
	goto i
ef:
	hf = *(*int32)(unsafe.Add(a, uint32(b)))
	U = hf * D
	goto i
ee:
	he = *(*int32)(unsafe.Add(a, uint32(b)))
	U = he - D
	goto i
ed:
	hd = *(*int32)(unsafe.Add(a, uint32(b)))
	U = hd + D
	goto i
ec:
	hc = *(*int32)(unsafe.Add(a, uint32(b)))
	U = hc ^ D
	goto i
eb:
	hb = *(*int32)(unsafe.Add(a, uint32(b)))
	U = hb | D
	goto i
ej:
	bM = -1
	goto aC
ei:
	bM = -1
	goto aC
dI:
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	switch hl&7 - 1 {
	case 0:
		goto ek
	case 1:
		goto el
	case 2:
		goto em
	case 3:
		goto en
	case 4:
		goto eo
	case 5:
		goto ep
	case 6:
		goto eq
	default:
	}
	hm = *(*int32)(unsafe.Add(a, uint32(b)))
	V = hm & base.I32_wrap_i64(y)
j:
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	goto dJ
eq:
	bK = -1
	bL = base.I32_wrap_i64(y)
	c9 = *(*int32)(unsafe.Add(a, uint32(b)))
	if base.B2i32(bL == bK)&base.B2i32(c9 == -2147483648) != 0 {
		aH = bK
		goto J
	}
	if bL == 0 {
		aH = bK
		goto J
	}
	ht = base.I32_rem_s(c9, bL)
	V = ht
	goto j
ep:
	bI = -1
	bJ = base.I32_wrap_i64(y)
	c8 = *(*int32)(unsafe.Add(a, uint32(b)))
	if base.B2i32(bJ == bI)&base.B2i32(c8 == -2147483648) != 0 {
		aH = bI
		goto J
	}
	if bJ == 0 {
		aH = bI
		goto J
	}
	hs = base.I32_div_s(c8, bJ)
	V = hs
	goto j
eo:
	hr = *(*int32)(unsafe.Add(a, uint32(b)))
	V = hr * base.I32_wrap_i64(y)
	goto j
en:
	hq = *(*int32)(unsafe.Add(a, uint32(b)))
	V = hq - base.I32_wrap_i64(y)
	goto j
em:
	hp = *(*int32)(unsafe.Add(a, uint32(b)))
	V = hp + base.I32_wrap_i64(y)
	goto j
el:
	ho = *(*int32)(unsafe.Add(a, uint32(b)))
	V = ho ^ base.I32_wrap_i64(y)
	goto j
ek:
	hn = *(*int32)(unsafe.Add(a, uint32(b)))
	V = hn | base.I32_wrap_i64(y)
	goto j
dD:
	if g != 0 {
		goto er
	}
es:
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if hy&64 != 0 {
		goto dG
	}
	goto az
er:
	ak = *(*int64)(unsafe.Add(a, uint32(b)))
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	switch hx&7 - 1 {
	case 0:
		goto et
	case 1:
		goto eu
	case 2:
		goto ev
	case 3:
		goto ew
	case 4:
		goto ex
	case 5:
		goto ey
	case 6:
		goto ez
	default:
	}
	al = g & ak
k:
	*(*int64)(unsafe.Add(a, uint32(b))) = al
	goto es
ez:
	kT = base.I64_rem_u_s(ak, g)
	al = kT
	goto k
ey:
	kS = base.I64_div_u_s(ak, g)
	al = kS
	goto k
ex:
	al = g * ak
	goto k
ew:
	al = ak - g
	goto k
ev:
	al = g + ak
	goto k
eu:
	al = g ^ ak
	goto k
et:
	al = g | ak
	goto k
dE:
	N = *(*int64)(unsafe.Add(a, uint32(b)))
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	switch hz&7 - 1 {
	case 0:
		goto eA
	case 1:
		goto eB
	case 2:
		goto eC
	case 3:
		goto eD
	case 4:
		goto eE
	case 5:
		goto eF
	case 6:
		goto eG
	default:
	}
	am = g & N
l:
	*(*int64)(unsafe.Add(a, uint32(b))) = am
	goto dF
eG:
	if g != -1 {
		goto aE
	}
	if N != int64(-9223372036854775807-1) {
		goto aE
	}
	bN = -1
	goto aA
eF:
	if g != -1 {
		goto aF
	}
	if N != int64(-9223372036854775807-1) {
		goto aF
	}
	bN = -1
	goto aA
eE:
	am = g * N
	goto l
eD:
	am = N - g
	goto l
eC:
	am = g + N
	goto l
eB:
	am = g ^ N
	goto l
eA:
	am = g | N
	goto l
aF:
	kU = base.I64_div_s(N, g)
	am = kU
	goto l
aE:
	kV = base.I64_rem_s(N, g)
	am = kV
	goto l
C:
	if db&4096 == 0 {
		aJ = aB
		goto ax
	}
	hK = *(*int32)(unsafe.Add(a, uint32(dc<<2)+uint32(_consts[3])))
	aJ = hK + aB
	goto ax
eH:
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aB = hJ
	goto C
dw:
	dc = base.I32_ctz(bO)
	switch dc - 8 {
	case 0:
		goto eI
	case 1:
		goto eJ
	case 2:
	case 3:
		goto eK
	default:
		goto eH
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)))
	dd = 8
	aB = int32(uint32((bP^base.I32_rotr(bP, int32(16)))&-16711936)>>(uint(dd)%32)) ^ base.I32_rotr(bP, dd)
	goto C
eK:
	hH = *(*int32)(unsafe.Add(a, uint32(b)))
	aB = hH
	goto C
eI:
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aB = hF | hG<<8
	goto C
eJ:
	hE = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	aB = hE
	goto C
dx:
	aC = aJ
	goto dy
dz:
	dj = aC
	bR = b
	dk = aI + b
	goto dB
ds:
	if t != 0 {
		goto eL
	}
eM:
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if h8&64 != 0 {
		goto dv
	}
	goto aw
eL:
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	switch hX&7 - 1 {
	case 0:
		goto eN
	case 1:
		goto eO
	case 2:
		goto eP
	case 3:
		goto eQ
	case 4:
		goto eR
	case 5:
		goto eS
	case 6:
		goto eT
	default:
	}
	hY = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	W = hY & base.I32_wrap_i64(t)
m:
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(W)
	goto eM
eT:
	if t&65535 == 0 {
		goto eU
	}
	h6 = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	h7 = base.I32_rem_u_s(h6, base.I32_wrap_i64(t)&65535)
	W = h7
	goto m
eS:
	if t&65535 == 0 {
		goto eV
	}
	h4 = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	h5 = base.I32_div_u_s(h4, base.I32_wrap_i64(t)&65535)
	W = h5
	goto m
eR:
	h3 = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	W = h3 * base.I32_wrap_i64(t)
	goto m
eQ:
	h2 = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	W = h2 - base.I32_wrap_i64(t)
	goto m
eP:
	h1 = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	W = h1 + base.I32_wrap_i64(t)
	goto m
eO:
	h0 = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	W = h0 ^ base.I32_wrap_i64(t)
	goto m
eN:
	hZ = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	W = hZ | base.I32_wrap_i64(t)
	goto m
eV:
	aK = -1
	goto I
eU:
	aK = -1
	goto I
dt:
	G = base.I32_wrap_i64(t)
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	switch h9&7 - 1 {
	case 0:
		goto eW
	case 1:
		goto eX
	case 2:
		goto eY
	case 3:
		goto eZ
	case 4:
		goto e0
	case 5:
		goto e1
	case 6:
		goto e2
	default:
	}
	ia = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	X = ia & G
n:
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(X)
	goto du
e2:
	if G&65535 == 0 {
		goto e3
	}
	ij = int32(*(*int16)(unsafe.Add(a, uint32(b))))
	ik = base.I32_rem_s(ij, base.I32_extend16_s(G))
	X = ik
	goto n
e1:
	if G&65535 == 0 {
		goto e4
	}
	ih = int32(*(*int16)(unsafe.Add(a, uint32(b))))
	ii = base.I32_div_s(ih, base.I32_extend16_s(G))
	X = ii
	goto n
e0:
	ig = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	X = ig * G
	goto n
eZ:
	ie = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	X = ie - G
	goto n
eY:
	id = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	X = id + G
	goto n
eX:
	ic = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	X = ic ^ G
	goto n
eW:
	ib = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	X = ib | G
	goto n
e4:
	aK = -1
	goto I
e3:
	aK = -1
	goto I
do:
	if z != 0 {
		goto e5
	}
e6:
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if iA&64 != 0 {
		goto dr
	}
	goto au
e5:
	H = base.I32_wrap_i64(z)
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	switch ip&7 - 1 {
	case 0:
		goto e7
	case 1:
		goto e8
	case 2:
		goto e9
	case 3:
		goto fa
	case 4:
		goto fb
	case 5:
		goto fc
	case 6:
		goto fd
	default:
	}
	iq = *(*int32)(unsafe.Add(a, uint32(b)))
	Y = iq & H
o:
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	goto e6
fd:
	if H == 0 {
		goto fe
	}
	iy = *(*int32)(unsafe.Add(a, uint32(b)))
	iz = base.I32_rem_u_s(iy, H)
	Y = iz
	goto o
fc:
	if H == 0 {
		goto ff
	}
	iw = *(*int32)(unsafe.Add(a, uint32(b)))
	ix = base.I32_div_u_s(iw, H)
	Y = ix
	goto o
fb:
	iv = *(*int32)(unsafe.Add(a, uint32(b)))
	Y = iv * H
	goto o
fa:
	iu = *(*int32)(unsafe.Add(a, uint32(b)))
	Y = iu - H
	goto o
e9:
	it = *(*int32)(unsafe.Add(a, uint32(b)))
	Y = it + H
	goto o
e8:
	is = *(*int32)(unsafe.Add(a, uint32(b)))
	Y = is ^ H
	goto o
e7:
	ir = *(*int32)(unsafe.Add(a, uint32(b)))
	Y = ir | H
	goto o
ff:
	b1 = -1
	goto av
fe:
	b1 = -1
	goto av
dp:
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	switch iB&7 - 1 {
	case 0:
		goto fg
	case 1:
		goto fh
	case 2:
		goto fi
	case 3:
		goto fj
	case 4:
		goto fk
	case 5:
		goto fl
	case 6:
		goto fm
	default:
	}
	iC = *(*int32)(unsafe.Add(a, uint32(b)))
	Z = iC & base.I32_wrap_i64(z)
p:
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	goto dq
fm:
	bZ = -1
	b0 = base.I32_wrap_i64(z)
	dx = *(*int32)(unsafe.Add(a, uint32(b)))
	if base.B2i32(b0 == bZ)&base.B2i32(dx == -2147483648) != 0 {
		aL = bZ
		goto H
	}
	if b0 == 0 {
		aL = bZ
		goto H
	}
	iJ = base.I32_rem_s(dx, b0)
	Z = iJ
	goto p
fl:
	bX = -1
	bY = base.I32_wrap_i64(z)
	dw = *(*int32)(unsafe.Add(a, uint32(b)))
	if base.B2i32(bY == bX)&base.B2i32(dw == -2147483648) != 0 {
		aL = bX
		goto H
	}
	if bY == 0 {
		aL = bX
		goto H
	}
	iI = base.I32_div_s(dw, bY)
	Z = iI
	goto p
fk:
	iH = *(*int32)(unsafe.Add(a, uint32(b)))
	Z = iH * base.I32_wrap_i64(z)
	goto p
fj:
	iG = *(*int32)(unsafe.Add(a, uint32(b)))
	Z = iG - base.I32_wrap_i64(z)
	goto p
fi:
	iF = *(*int32)(unsafe.Add(a, uint32(b)))
	Z = iF + base.I32_wrap_i64(z)
	goto p
fh:
	iE = *(*int32)(unsafe.Add(a, uint32(b)))
	Z = iE ^ base.I32_wrap_i64(z)
	goto p
fg:
	iD = *(*int32)(unsafe.Add(a, uint32(b)))
	Z = iD | base.I32_wrap_i64(z)
	goto p
dk:
	if h != 0 {
		goto fn
	}
fo:
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if iO&64 != 0 {
		goto dn
	}
	goto as
fn:
	ao = *(*int64)(unsafe.Add(a, uint32(b)))
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	switch iN&7 - 1 {
	case 0:
		goto fp
	case 1:
		goto fq
	case 2:
		goto fr
	case 3:
		goto fs
	case 4:
		goto ft
	case 5:
		goto fu
	case 6:
		goto fv
	default:
	}
	ap = h & ao
q:
	*(*int64)(unsafe.Add(a, uint32(b))) = ap
	goto fo
fv:
	kY = base.I64_rem_u_s(ao, h)
	ap = kY
	goto q
fu:
	kX = base.I64_div_u_s(ao, h)
	ap = kX
	goto q
ft:
	ap = h * ao
	goto q
fs:
	ap = ao - h
	goto q
fr:
	ap = h + ao
	goto q
fq:
	ap = h ^ ao
	goto q
fp:
	ap = h | ao
	goto q
dl:
	O = *(*int64)(unsafe.Add(a, uint32(b)))
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	switch iP&7 - 1 {
	case 0:
		goto fw
	case 1:
		goto fx
	case 2:
		goto fy
	case 3:
		goto fz
	case 4:
		goto fA
	case 5:
		goto fB
	case 6:
		goto fC
	default:
	}
	aq = h & O
r:
	*(*int64)(unsafe.Add(a, uint32(b))) = aq
	goto dm
fC:
	if h != -1 {
		goto aG
	}
	if O != int64(-9223372036854775807-1) {
		goto aG
	}
	b2 = -1
	goto at
fB:
	if h != -1 {
		goto aH
	}
	if O != int64(-9223372036854775807-1) {
		goto aH
	}
	b2 = -1
	goto at
fA:
	aq = h * O
	goto r
fz:
	aq = O - h
	goto r
fy:
	aq = h + O
	goto r
fx:
	aq = h ^ O
	goto r
fw:
	aq = h | O
	goto r
aH:
	kZ = base.I64_div_s(O, h)
	aq = kZ
	goto r
aG:
	k0 = base.I64_rem_s(O, h)
	aq = k0
	goto r
dg:
	if u != 0 {
		goto fD
	}
fE:
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if i3&64 != 0 {
		goto dj
	}
	goto ar
fD:
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	switch iS&7 - 1 {
	case 0:
		goto fF
	case 1:
		goto fG
	case 2:
		goto fH
	case 3:
		goto fI
	case 4:
		goto fJ
	case 5:
		goto fK
	case 6:
		goto fL
	default:
	}
	iT = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	aa = iT & base.I32_wrap_i64(u)
s:
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(aa)
	goto fE
fL:
	if u&65535 == 0 {
		goto fM
	}
	i1 = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	i2 = base.I32_rem_u_s(i1, base.I32_wrap_i64(u)&65535)
	aa = i2
	goto s
fK:
	if u&65535 == 0 {
		goto fN
	}
	iZ = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	i0 = base.I32_div_u_s(iZ, base.I32_wrap_i64(u)&65535)
	aa = i0
	goto s
fJ:
	iY = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	aa = iY * base.I32_wrap_i64(u)
	goto s
fI:
	iX = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	aa = iX - base.I32_wrap_i64(u)
	goto s
fH:
	iW = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	aa = iW + base.I32_wrap_i64(u)
	goto s
fG:
	iV = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	aa = iV ^ base.I32_wrap_i64(u)
	goto s
fF:
	iU = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	aa = iU | base.I32_wrap_i64(u)
	goto s
fN:
	aM = -1
	goto G
fM:
	aM = -1
	goto G
dh:
	I = base.I32_wrap_i64(u)
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	switch i4&7 - 1 {
	case 0:
		goto fO
	case 1:
		goto fP
	case 2:
		goto fQ
	case 3:
		goto fR
	case 4:
		goto fS
	case 5:
		goto fT
	case 6:
		goto fU
	default:
	}
	i5 = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	ab = i5 & I
t:
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(ab)
	goto di
fU:
	if I&65535 == 0 {
		goto fV
	}
	jd = int32(*(*int16)(unsafe.Add(a, uint32(b))))
	je = base.I32_rem_s(jd, base.I32_extend16_s(I))
	ab = je
	goto t
fT:
	if I&65535 == 0 {
		goto fW
	}
	jb = int32(*(*int16)(unsafe.Add(a, uint32(b))))
	jc = base.I32_div_s(jb, base.I32_extend16_s(I))
	ab = jc
	goto t
fS:
	ja = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	ab = ja * I
	goto t
fR:
	i9 = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	ab = i9 - I
	goto t
fQ:
	i8 = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	ab = i8 + I
	goto t
fP:
	i7 = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	ab = i7 ^ I
	goto t
fO:
	i6 = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	ab = i6 | I
	goto t
fW:
	aM = -1
	goto G
fV:
	aM = -1
	goto G
dc:
	if A != 0 {
		goto fX
	}
fY:
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if ju&64 != 0 {
		goto df
	}
	goto ap
fX:
	J = base.I32_wrap_i64(A)
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	switch jj&7 - 1 {
	case 0:
		goto fZ
	case 1:
		goto f0
	case 2:
		goto f1
	case 3:
		goto f2
	case 4:
		goto f3
	case 5:
		goto f4
	case 6:
		goto f5
	default:
	}
	jk = *(*int32)(unsafe.Add(a, uint32(b)))
	ac = jk & J
u:
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	goto fY
f5:
	if J == 0 {
		goto f6
	}
	js = *(*int32)(unsafe.Add(a, uint32(b)))
	jt = base.I32_rem_u_s(js, J)
	ac = jt
	goto u
f4:
	if J == 0 {
		goto f7
	}
	jq = *(*int32)(unsafe.Add(a, uint32(b)))
	jr = base.I32_div_u_s(jq, J)
	ac = jr
	goto u
f3:
	jp = *(*int32)(unsafe.Add(a, uint32(b)))
	ac = jp * J
	goto u
f2:
	jo = *(*int32)(unsafe.Add(a, uint32(b)))
	ac = jo - J
	goto u
f1:
	jn = *(*int32)(unsafe.Add(a, uint32(b)))
	ac = jn + J
	goto u
f0:
	jm = *(*int32)(unsafe.Add(a, uint32(b)))
	ac = jm ^ J
	goto u
fZ:
	jl = *(*int32)(unsafe.Add(a, uint32(b)))
	ac = jl | J
	goto u
f7:
	b7 = -1
	goto aq
f6:
	b7 = -1
	goto aq
dd:
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	switch jv&7 - 1 {
	case 0:
		goto f8
	case 1:
		goto f9
	case 2:
		goto ga
	case 3:
		goto gb
	case 4:
		goto gc
	case 5:
		goto gd
	case 6:
		goto ge
	default:
	}
	jw = *(*int32)(unsafe.Add(a, uint32(b)))
	ad = jw & base.I32_wrap_i64(A)
v:
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	goto de
ge:
	b5 = -1
	b6 = base.I32_wrap_i64(A)
	dz = *(*int32)(unsafe.Add(a, uint32(b)))
	if base.B2i32(b6 == b5)&base.B2i32(dz == -2147483648) != 0 {
		aN = b5
		goto F
	}
	if b6 == 0 {
		aN = b5
		goto F
	}
	jD = base.I32_rem_s(dz, b6)
	ad = jD
	goto v
gd:
	b3 = -1
	b4 = base.I32_wrap_i64(A)
	dy = *(*int32)(unsafe.Add(a, uint32(b)))
	if base.B2i32(b4 == b3)&base.B2i32(dy == -2147483648) != 0 {
		aN = b3
		goto F
	}
	if b4 == 0 {
		aN = b3
		goto F
	}
	jC = base.I32_div_s(dy, b4)
	ad = jC
	goto v
gc:
	jB = *(*int32)(unsafe.Add(a, uint32(b)))
	ad = jB * base.I32_wrap_i64(A)
	goto v
gb:
	jA = *(*int32)(unsafe.Add(a, uint32(b)))
	ad = jA - base.I32_wrap_i64(A)
	goto v
ga:
	jz = *(*int32)(unsafe.Add(a, uint32(b)))
	ad = jz + base.I32_wrap_i64(A)
	goto v
f9:
	jy = *(*int32)(unsafe.Add(a, uint32(b)))
	ad = jy ^ base.I32_wrap_i64(A)
	goto v
f8:
	jx = *(*int32)(unsafe.Add(a, uint32(b)))
	ad = jx | base.I32_wrap_i64(A)
	goto v
c8:
	if i != 0 {
		goto gf
	}
gg:
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if jI&64 != 0 {
		goto db
	}
	goto an
gf:
	ar = *(*int64)(unsafe.Add(a, uint32(b)))
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	switch jH&7 - 1 {
	case 0:
		goto gh
	case 1:
		goto gi
	case 2:
		goto gj
	case 3:
		goto gk
	case 4:
		goto gl
	case 5:
		goto gm
	case 6:
		goto gn
	default:
	}
	as = i & ar
w:
	*(*int64)(unsafe.Add(a, uint32(b))) = as
	goto gg
gn:
	k3 = base.I64_rem_u_s(ar, i)
	as = k3
	goto w
gm:
	k2 = base.I64_div_u_s(ar, i)
	as = k2
	goto w
gl:
	as = i * ar
	goto w
gk:
	as = ar - i
	goto w
gj:
	as = i + ar
	goto w
gi:
	as = i ^ ar
	goto w
gh:
	as = i | ar
	goto w
c9:
	P = *(*int64)(unsafe.Add(a, uint32(b)))
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	switch jJ&7 - 1 {
	case 0:
		goto gp
	case 1:
		goto gq
	case 2:
		goto gr
	case 3:
		goto gs
	case 4:
		goto gt
	case 5:
		goto gu
	case 6:
		goto gv
	default:
	}
	at = i & P
x:
	*(*int64)(unsafe.Add(a, uint32(b))) = at
	goto da
gv:
	if i != -1 {
		goto aI
	}
	if P != int64(-9223372036854775807-1) {
		goto aI
	}
	b8 = -1
	goto ao
gu:
	if i != -1 {
		goto aJ
	}
	if P != int64(-9223372036854775807-1) {
		goto aJ
	}
	b8 = -1
	goto ao
gt:
	at = i * P
	goto x
gs:
	at = P - i
	goto x
gr:
	at = i + P
	goto x
gq:
	at = i ^ P
	goto x
gp:
	at = i | P
	goto x
aJ:
	k4 = base.I64_div_s(P, i)
	at = k4
	goto x
aI:
	k5 = base.I64_rem_s(P, i)
	at = k5
	goto x
c4:
	if B != 0 {
		goto gw
	}
gx:
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if j1&64 != 0 {
		goto c7
	}
	goto al
gw:
	K = base.I32_wrap_i64(B)
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	switch jQ&7 - 1 {
	case 0:
		goto gy
	case 1:
		goto gz
	case 2:
		goto gA
	case 3:
		goto gB
	case 4:
		goto gC
	case 5:
		goto gD
	case 6:
		goto gE
	default:
	}
	jR = *(*int32)(unsafe.Add(a, uint32(b)))
	ae = jR & K
y:
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	goto gx
gE:
	if K == 0 {
		goto gF
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(b)))
	j0 = base.I32_rem_u_s(jZ, K)
	ae = j0
	goto y
gD:
	if K == 0 {
		goto gG
	}
	jX = *(*int32)(unsafe.Add(a, uint32(b)))
	jY = base.I32_div_u_s(jX, K)
	ae = jY
	goto y
gC:
	jW = *(*int32)(unsafe.Add(a, uint32(b)))
	ae = jW * K
	goto y
gB:
	jV = *(*int32)(unsafe.Add(a, uint32(b)))
	ae = jV - K
	goto y
gA:
	jU = *(*int32)(unsafe.Add(a, uint32(b)))
	ae = jU + K
	goto y
gz:
	jT = *(*int32)(unsafe.Add(a, uint32(b)))
	ae = jT ^ K
	goto y
gy:
	jS = *(*int32)(unsafe.Add(a, uint32(b)))
	ae = jS | K
	goto y
gG:
	cd = -1
	goto am
gF:
	cd = -1
	goto am
c5:
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	switch j2&7 - 1 {
	case 0:
		goto gH
	case 1:
		goto gI
	case 2:
		goto gJ
	case 3:
		goto gK
	case 4:
		goto gL
	case 5:
		goto gM
	case 6:
		goto gN
	default:
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(b)))
	af = j3 & base.I32_wrap_i64(B)
z:
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	goto c6
gN:
	cb = -1
	cc = base.I32_wrap_i64(B)
	dC = *(*int32)(unsafe.Add(a, uint32(b)))
	if base.B2i32(cc == cb)&base.B2i32(dC == -2147483648) != 0 {
		aO = cb
		goto E
	}
	if cc == 0 {
		aO = cb
		goto E
	}
	ka = base.I32_rem_s(dC, cc)
	af = ka
	goto z
gM:
	b9 = -1
	ca = base.I32_wrap_i64(B)
	dB = *(*int32)(unsafe.Add(a, uint32(b)))
	if base.B2i32(ca == b9)&base.B2i32(dB == -2147483648) != 0 {
		aO = b9
		goto E
	}
	if ca == 0 {
		aO = b9
		goto E
	}
	j9 = base.I32_div_s(dB, ca)
	af = j9
	goto z
gL:
	j8 = *(*int32)(unsafe.Add(a, uint32(b)))
	af = j8 * base.I32_wrap_i64(B)
	goto z
gK:
	j7 = *(*int32)(unsafe.Add(a, uint32(b)))
	af = j7 - base.I32_wrap_i64(B)
	goto z
gJ:
	j6 = *(*int32)(unsafe.Add(a, uint32(b)))
	af = j6 + base.I32_wrap_i64(B)
	goto z
gI:
	j5 = *(*int32)(unsafe.Add(a, uint32(b)))
	af = j5 ^ base.I32_wrap_i64(B)
	goto z
gH:
	j4 = *(*int32)(unsafe.Add(a, uint32(b)))
	af = j4 | base.I32_wrap_i64(B)
	goto z
L:
	*(*float32)(unsafe.Add(a, uint32(b))) = bj
	goto ak
c3:
	la = *(*float32)(unsafe.Add(a, uint32(b)))
	bj = base.F32_div(la, base.F32_convert_i64_u(aQ))
	goto L
c2:
	k9 = *(*float32)(unsafe.Add(a, uint32(b)))
	bj = base.F32_mul(k9, base.F32_convert_i64_u(aQ))
	goto L
c1:
	k8 = *(*float32)(unsafe.Add(a, uint32(b)))
	bj = base.F32_sub(k8, base.F32_convert_i64_u(aQ))
	goto L
c0:
	k7 = *(*float32)(unsafe.Add(a, uint32(b)))
	bj = base.F32_add(k7, base.F32_convert_i64_u(aQ))
	goto L
M:
	*(*float32)(unsafe.Add(a, uint32(b))) = bk
	goto aj
cZ:
	le = *(*float32)(unsafe.Add(a, uint32(b)))
	bk = base.F32_div(le, base.F32_convert_i64_u(aR))
	goto M
cY:
	ld = *(*float32)(unsafe.Add(a, uint32(b)))
	bk = base.F32_mul(ld, base.F32_convert_i64_u(aR))
	goto M
cX:
	lc = *(*float32)(unsafe.Add(a, uint32(b)))
	bk = base.F32_sub(lc, base.F32_convert_i64_u(aR))
	goto M
cW:
	lb = *(*float32)(unsafe.Add(a, uint32(b)))
	bk = base.F32_add(lb, base.F32_convert_i64_u(aR))
	goto M
N:
	*(*float32)(unsafe.Add(a, uint32(b))) = bl
	goto ai
cV:
	li = *(*float32)(unsafe.Add(a, uint32(b)))
	bl = base.F32_div(li, base.F32_convert_i64_u(aS))
	goto N
cU:
	lh = *(*float32)(unsafe.Add(a, uint32(b)))
	bl = base.F32_mul(lh, base.F32_convert_i64_u(aS))
	goto N
cT:
	lg = *(*float32)(unsafe.Add(a, uint32(b)))
	bl = base.F32_sub(lg, base.F32_convert_i64_u(aS))
	goto N
cS:
	lf = *(*float32)(unsafe.Add(a, uint32(b)))
	bl = base.F32_add(lf, base.F32_convert_i64_u(aS))
	goto N
O:
	*(*float64)(unsafe.Add(a, uint32(b))) = bm
	goto ah
cR:
	lm = *(*float64)(unsafe.Add(a, uint32(b)))
	bm = base.F64_div(lm, base.F64_convert_i64_u(aT))
	goto O
cQ:
	ll = *(*float64)(unsafe.Add(a, uint32(b)))
	bm = base.F64_mul(ll, base.F64_convert_i64_u(aT))
	goto O
cP:
	lk = *(*float64)(unsafe.Add(a, uint32(b)))
	bm = base.F64_sub(lk, base.F64_convert_i64_u(aT))
	goto O
cO:
	lj = *(*float64)(unsafe.Add(a, uint32(b)))
	bm = base.F64_add(lj, base.F64_convert_i64_u(aT))
	goto O
P:
	*(*float64)(unsafe.Add(a, uint32(b))) = bn
	goto ag
cN:
	lq = *(*float64)(unsafe.Add(a, uint32(b)))
	bn = base.F64_div(lq, base.F64_convert_i64_u(aU))
	goto P
cM:
	lp = *(*float64)(unsafe.Add(a, uint32(b)))
	bn = base.F64_mul(lp, base.F64_convert_i64_u(aU))
	goto P
cL:
	lo = *(*float64)(unsafe.Add(a, uint32(b)))
	bn = base.F64_sub(lo, base.F64_convert_i64_u(aU))
	goto P
cK:
	ln = *(*float64)(unsafe.Add(a, uint32(b)))
	bn = base.F64_add(ln, base.F64_convert_i64_u(aU))
	goto P
Q:
	*(*float64)(unsafe.Add(a, uint32(b))) = bo
	goto af
cJ:
	lu = *(*float64)(unsafe.Add(a, uint32(b)))
	bo = base.F64_div(lu, base.F64_convert_i64_u(aV))
	goto Q
cI:
	lt = *(*float64)(unsafe.Add(a, uint32(b)))
	bo = base.F64_mul(lt, base.F64_convert_i64_u(aV))
	goto Q
cH:
	ls = *(*float64)(unsafe.Add(a, uint32(b)))
	bo = base.F64_sub(ls, base.F64_convert_i64_u(aV))
	goto Q
cG:
	lr = *(*float64)(unsafe.Add(a, uint32(b)))
	bo = base.F64_add(lr, base.F64_convert_i64_u(aV))
	goto Q
cC:
	if v != 0 {
		goto gO
	}
gP:
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if kw&64 != 0 {
		goto cF
	}
	goto ae
gO:
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	switch kl&7 - 1 {
	case 0:
		goto gQ
	case 1:
		goto gR
	case 2:
		goto gS
	case 3:
		goto gT
	case 4:
		goto gU
	case 5:
		goto gV
	case 6:
		goto gW
	default:
	}
	km = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	ag = km & base.I32_wrap_i64(v)
A:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ag)
	goto gP
gW:
	if v&255 == 0 {
		aP = -1
		goto D
	}
	ku = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	kv = base.I32_rem_u_s(ku, base.I32_wrap_i64(v)&255)
	ag = kv
	goto A
gV:
	if v&255 == 0 {
		aP = -1
		goto D
	}
	ks = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	kt = base.I32_div_u_s(ks, base.I32_wrap_i64(v)&255)
	ag = kt
	goto A
gU:
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	ag = kr * base.I32_wrap_i64(v)
	goto A
gT:
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	ag = kq - base.I32_wrap_i64(v)
	goto A
gS:
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	ag = kp + base.I32_wrap_i64(v)
	goto A
gR:
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	ag = ko ^ base.I32_wrap_i64(v)
	goto A
gQ:
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	ag = kn | base.I32_wrap_i64(v)
	goto A
cD:
	L = base.I32_wrap_i64(v)
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	switch kx&7 - 1 {
	case 0:
		goto gX
	case 1:
		goto gY
	case 2:
		goto gZ
	case 3:
		goto g0
	case 4:
		goto g1
	case 5:
		goto g2
	case 6:
		goto g3
	default:
	}
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	ah = ky & L
B:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ah)
	goto cE
g3:
	if L&255 == 0 {
		aP = -1
		goto D
	}
	kG = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	kH = base.I32_rem_s(kG, base.I32_extend8_s(L))
	ah = kH
	goto B
g2:
	if L&255 == 0 {
		aP = -1
		goto D
	}
	kE = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	kF = base.I32_div_s(kE, base.I32_extend8_s(L))
	ah = kF
	goto B
g1:
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	ah = kD * L
	goto B
g0:
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	ah = kC - L
	goto B
gZ:
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	ah = kB + L
	goto B
gY:
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	ah = kA ^ L
	goto B
gX:
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	ah = kz | L
	goto B
}
func Fn1975(m *base.Module, l0 int32) int32 {
	a := m.M
	var G, gg, e, d, gh, gi, gj, a6, gk, gl, gm, gn, gp, gq, a7, gr int32
	var gs, gt, gu, gv, b, gw, gx, au, gy, gz, L, a8, ch, gA, gB, ci int32
	var gC, gD, cj, gE, gF, gG, gH, gI, av, ck, gJ, cl, cm, gK, cn, co int32
	var gL, gM, a9, gN, gO, cp, gP, gQ, cq, gR, gS, gT, gU, gV, gW, gX int32
	var gY, gZ, g0, cr, g1, g2, cs, g3, g4, ba, ct, cu, g5, g6, g7, w int32
	var aw, g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, aj, cv, cw int32
	var cx, hk, hl, cy, cz, cA, cB, hm, hn, ho, hp, bb, hq, hr, cC, hs int32
	var ht, cD, hu, hv, bc, hw, cE, cF, cG, hx, hy, hz, hA, hB, hC, hD int32
	var hE, hF, hG, hH, hI, hJ, hK, bd, cH, cI, hL, cJ, cK, cL, hM, hN int32
	var be, bf, bg, cM, hO, hP, cN, hQ, hR, hS, hT, hU, ax, ay, hV, hW int32
	var cO, cP, bh, cQ, cR, hX, hY, cS, hZ, cT, h0, h1, az, cU, bi, cV int32
	var ak, h2, bj, h3, cW, cX, h4, h5, h6, h7, h8, h9, ia, c, ib, ic int32
	var cY, id, bk, ie, H, S, ig, bl, cZ, c0, ih, ii, ij, ik, il, im int32
	var c1, in, io, c2, c3, ip, iq, bm, ir, is, c4, c5, c6, aA, it, iu int32
	var c7, bn, c8, iv, iw, aB, ix, aC, c9, da, iy, db, iz, dc, iA, dd int32
	var de, df, iB, iC, dg, dh, di, v, bo, iD, n, T, iE, bp, dj, dk int32
	var iF, iG, iH, iI, iJ, iK, dl, iL, iM, dm, dn, iN, iO, bq, iP, iQ int32
	var do, aD, dp, dq, aE, iR, iS, al, I, am, iT, iU, dr, ds, iV, aF int32
	var iW, dt, iX, du, dv, iY, aG, iZ, dw, i0, dx, dy, i1, aH, i2, dz int32
	var i3, dA, i4, aI, i5, dB, i6, i7, an, dC, i8, i9, dD, dE, dF, o int32
	var br, ja, x, J, jb, bs, dG, dH, jc, jd, je, jf, jg, jh, dI, ji int32
	var jj, dJ, dK, jk, jl, bt, jm, jn, jo, dL, dM, dN, aJ, dO, jp, jq int32
	var bu, aK, bv, jr, js, jt, aL, ju, dP, jv, dQ, jw, jx, aM, jy, dR int32
	var jz, dS, jA, dT, jB, jC, dU, dV, dW, jD, jE, q, jF, U, y, jG int32
	var dX, bw, dY, ao, jH, jI, dZ, aN, aO, d0, bx, d1, jJ, jK, jL, jM int32
	var jN, d2, jO, jP, d3, d4, jQ, jR, by, jS, jT, jU, d5, d6, d7, d8 int32
	var aP, jV, jW, d9, bz, bA, jX, jY, aQ, jZ, ea, j0, eb, j1, ec, j2 int32
	var j3, ed, ee, ef, j4, j5, p, j6, f, ap, bB, aq, V, W, X, K int32
	var j7, j8, j9, ka, kb, kc, kd, ke, kf, kg, F, kh, ki, kj, kk, kl int32
	var km, kn, ko, kp, kq, kr, ks, kt, bC, bD, l, eg, aR, aS, aT, ku int32
	var kv, eh, kw, kx, ei, ej, ek, ky, kz, bE, kA, kB, el, em, en, aU int32
	var kC, kD, eo, bF, kE, kF, kG, N, aV, Y, ep, bG, eq, er, es, bH int32
	var et, eu, ev, ew, ex, ey, bI, ez, eA, aW, eB, eC, kH, z, Z, eD int32
	var bJ, eE, eF, eG, bK, eH, eI, eJ, eK, eL, eM, bL, eN, eO, aX, eP int32
	var eQ, kI, A, ar, aa, eR, bM, eS, eT, eU, bN, eV, eW, eX, eY, eZ int32
	var e0, bO, e1, e2, aY, e3, e4, kJ, B, ab, e5, e6, bP, e7, e8, e9 int32
	var bQ, fa, fb, fc, fd, fe, bR, ff, bS, fg, fh, aZ, bT, fi, fj, fk int32
	var bU, kK, bV, kL, kM, kN, kO, kP, kQ, kR, kS, kT, kU, kV, as, a0 int32
	var ac, fl, bW, fm, fn, fo, bX, fp, fq, fr, fs, bY, ft, bZ, fu, fv int32
	var a1, fw, b0, kW, kX, C, ad, fx, b1, fy, fz, fA, b2, fB, fC, fD int32
	var fE, b3, fF, b4, fG, fH, a2, fI, b5, kY, kZ, D, a3, ae, fJ, b6 int32
	var fK, fL, fM, b7, fN, fO, fP, fQ, b8, fR, b9, fS, fT, a4, fU, ca int32
	var k0, k1, E, af, fV, fW, cb, fX, fY, fZ, cc, f0, f1, f2, f3, cd int32
	var f4, f5, ce, f6, f7, a5, f8, cf, k2, k3, at, cg, k4, r, s, t int32
	var u, f9, k5, ga, k6, k7, gb, gc, gd, g, h, i, j, k, ag, ah int32
	var O, ai, P, k8, k9, la, ge, Q, R int32
	var gf int64
	_ = g6
	G = 0
	gg = m.G0
	e = gg - 32
	m.G0 = e
	d = Fn9498(m, 1, 16)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	if d == 0 {
		Q = G
		R = e
		goto j
	}
	gi = Fn2049(m, d, l0)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	if gi == 0 {
		goto m
	}
	a6 = d + 4
	gk = Fn2051(m, a6, l0)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	if gk == 0 {
		goto m
	}
	gm = Fn2049(m, d+8, l0)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	if gm == 0 {
		goto m
	}
	gp = Fn2049(m, d+10, l0)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	if gp == 0 {
		goto m
	}
	a7 = d + 12
	gr = Fn2051(m, a7, l0)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	if gr != 0 {
		goto Q
	}
m:
	Fn9438(m, d)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	Q = G
	R = e
j:
	m.G0 = R + 32
	return Q
a:
	return 0
Q:
	gu = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if gu != 19778 {
		goto R
	}
	b = Fn9498(m, 1, 64)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	if b == 0 {
		goto S
	}
	au = b + 4
	gy = Fn2051(m, au, l0)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	if gy == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(au)))
	a8 = base.I32_rotl(L-12, int32(30))
	if 28 < uint32(a8) {
		goto b
	}
	ch = int32(1) << (uint(a8) % 32)
	if ch&285215872 == 0 {
		goto T
	}
	co = b + 8
	gL = Fn2051(m, co, l0)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	if gL == 0 {
		goto b
	}
	a9 = b + 12
	gN = Fn2051(m, a9, l0)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	if gN == 0 {
		goto b
	}
	cp = b + 18
	gP = Fn2049(m, cp, l0)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	if gP == 0 {
		goto b
	}
	cq = b + 20
	gR = Fn2049(m, cq, l0)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	if gR == 0 {
		goto b
	}
	gT = Fn2051(m, b+24, l0)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	if gT == 0 {
		goto b
	}
	gV = Fn2051(m, b+28, l0)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	if gV == 0 {
		goto b
	}
	gX = Fn2051(m, b+32, l0)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	if gX == 0 {
		goto b
	}
	gZ = Fn2051(m, b+36, l0)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	if gZ == 0 {
		goto b
	}
	cr = b + 40
	g1 = Fn2051(m, cr, l0)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	if g1 == 0 {
		goto b
	}
	cs = b + 44
	g3 = Fn2051(m, cs, l0)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	if g3 == 0 {
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	ct = -2147483648
	if ba|ct == ct {
		goto b
	}
	if ba < 0 {
		goto U
	}
	cu = G
V:
	g5 = 2
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(g5)
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(cu)
	if L < 41 {
		goto E
	}
	if uint32(L) < 52 {
		goto b
	}
	g6 = base.B2i32(55 < uint32(L))
	g7 = m.G0
	w = g7 - 16
	m.G0 = w
	aw = 1
	g8 = Fn2051(m, w+12, l0)
	a = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	if g8 == 0 {
		aj = aw
		goto n
	}
	ha = Fn2051(m, w+8, l0)
	a = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	if ha == 0 {
		aj = aw
		goto n
	}
	hc = Fn2051(m, w+4, l0)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	if hc == 0 {
		aj = aw
		goto n
	}
	he = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = he
	hf = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hg
	if 55 < uint32(L) {
		goto W
	}
X:
	aj = 0
n:
	m.G0 = w + 16
	if aj != 0 {
		goto b
	}
	if 55 < uint32(L) {
		goto Y
	}
	cv = -12
Z:
	cw = L - 40 + cv
	if cw <= 0 {
		goto E
	}
	cx = cw
aa:
	hk = Fn2047(m, e, l0)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	if hk == 0 {
		goto b
	}
	cy = cx - 1
	if cy != 0 {
		cx = cy
		goto aa
	}
E:
	cz = *(*int32)(unsafe.Add(a, uint32(co)))
	if cz <= 0 {
		goto b
	}
	cA = int32(*(*int16)(unsafe.Add(a, uint32(cp))))
	if cA <= 0 {
		goto b
	}
	cB = int32(*(*int16)(unsafe.Add(a, uint32(cq))))
	if cB <= 0 {
		goto b
	}
	hm = *(*int32)(unsafe.Add(a, uint32(cr)))
	if hm < 0 {
		goto b
	}
	hn = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 0 <= hn {
		be = cA
		bf = cB
		bg = cz
		goto t
	}
b:
	Fn9438(m, d)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	Fn9438(m, b)
	a = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	Q = G
	R = e
	goto j
R:
	Fn9438(m, d)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	Q = G
	R = e
	goto j
S:
	Fn9438(m, d)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	Q = G
	R = e
	goto j
F:
	Q = 0
	R = ge
	goto j
G:
	if c == 0 {
		goto ab
	}
	cY = 1
	id = int32(*(*uint16)(unsafe.Add(a, uint32(b)+20)))
	switch id - cY {
	case 0:
		goto ac
	case 1:
		goto ad
	default:
		ag = b
		ah = cY
		O = c
		ai = d
		P = e
	case 3:
		goto ae
	case 7:
		goto af
	case 15, 23, 31:
		goto ag
	}
l:
	Fn9438(m, ai)
	a = m.M
	k8 = m.ExcPending
	if k8 != 0 {
		goto a
	}
	Fn9438(m, ag)
	a = m.M
	k9 = m.ExcPending
	if k9 != 0 {
		goto a
	}
	if ah == 0 {
		Q = O
		R = P
		goto j
	}
	Fn2108(m, O)
	a = m.M
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	ge = P
	goto F
ah:
	h9 = Fn2106(m, cX, cW)
	a = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	c = h9
	goto G
t:
	cM = *(*int32)(unsafe.Add(a, uint32(a7)))
	hO = *(*int32)(unsafe.Add(a, uint32(au)))
	if cM < hO+14 {
		goto b
	}
	hP = *(*int32)(unsafe.Add(a, uint32(a6)))
	if hP|cM < 0 {
		goto b
	}
	if be != 1 {
		goto b
	}
	cN = bf&65535 - 1
	if 31 < uint32(cN) {
		goto b
	}
	if int32(1)<<(uint(cN)%32)&-2139062133 == 0 {
		goto b
	}
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if hQ != 0 {
		goto ai
	}
aj:
	hS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	hT = Fn2084(m, bg, hS)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	if hT != 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ax < 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ay < 0 {
		goto b
	}
	if ax == 0 {
		goto H
	}
	if ay == 0 {
		goto H
	}
	hV = base.I32_div_u_s(ax, ay)
	if 1000 < uint32(hV) {
		goto b
	}
	hW = base.I32_div_u_s(ay, ax)
	if 1000 < uint32(hW) {
		goto b
	}
H:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if 6 < uint32(cO) {
		goto o
	}
	if int32(1)<<(uint(cO)%32)&73 == 0 {
		goto o
	}
	cP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bh = 1
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cR = int32(*(*int16)(unsafe.Add(a, uint32(b)+20)))
	hX = Fn2084(m, cQ, cR)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	if hX != 0 {
		az = bh
		goto u
	}
	cS = cR * cQ
	if 2147483616 < cS {
		az = bh
		goto u
	}
	hZ = base.I32_div_s(cS+31, int32(32))
	cT = hZ << 2
	h0 = Fn2084(m, cT, cP)
	a = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	if h0 != 0 {
		az = bh
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cT * cP
	az = 0
u:
	if az != 0 {
		goto b
	}
	cU = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	if cU != bi {
		goto ak
	}
	cV = 0
al:
	if cV != 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(a6)))
	if ak == 0 {
		goto o
	}
	if bi < 0 {
		goto b
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(a7)))
	bj = h2 + bi
	if ak < bj {
		goto am
	}
an:
	if ak <= bj {
		goto o
	}
	if 1048577 <= ak-bj {
		goto b
	}
o:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	h4 = int32(*(*int16)(unsafe.Add(a, uint32(b)+20)))
	if h4 < 16 {
		goto ah
	}
	h5 = Fn2107(m, cX, cW)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	c = h5
	goto G
ao:
	ho = Fn2051(m, b+8, l0)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	if ho == 0 {
		goto b
	}
	bb = b + 12
	hq = Fn2051(m, bb, l0)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	if hq == 0 {
		goto b
	}
	cC = b + 18
	hs = Fn2049(m, cC, l0)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	if hs == 0 {
		goto b
	}
	cD = b + 20
	hu = Fn2049(m, cD, l0)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	if hu == 0 {
		goto b
	}
	bc = b + 24
	hw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if hw == 16 {
		goto ap
	}
	hx = Fn2051(m, bc, l0)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	if hx == 0 {
		goto b
	}
	hz = Fn2051(m, b+28, l0)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	if hz == 0 {
		goto b
	}
	hB = Fn2051(m, b+32, l0)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	if hB == 0 {
		goto b
	}
	hD = Fn2051(m, b+36, l0)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	if hD == 0 {
		goto b
	}
	hF = Fn2051(m, b+40, l0)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	if hF == 0 {
		goto b
	}
	hH = Fn2051(m, b+44, l0)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	if hH == 0 {
		goto b
	}
	hJ = Fn2053(m, e, 24, l0)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	if hJ == 0 {
		goto b
	}
aq:
	bd = *(*int32)(unsafe.Add(a, uint32(bb)))
	cH = -2147483648
	if bd|cH == cH {
		goto b
	}
	if bd < 0 {
		goto ar
	}
	cI = G
as:
	hL = 2
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(hL)
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(cI)
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if cJ <= 0 {
		goto b
	}
	cK = int32(*(*int16)(unsafe.Add(a, uint32(cC))))
	if cK <= 0 {
		goto b
	}
	cL = int32(*(*int16)(unsafe.Add(a, uint32(cD))))
	if cL <= 0 {
		goto b
	}
	hM = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if hM < 0 {
		goto b
	}
	hN = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if hN < 0 {
		goto b
	}
	be = cK
	bf = cL
	bg = cJ
	goto t
T:
	if ch&8194 != 0 {
		goto ao
	}
	if a8 != 0 {
		goto b
	}
	gA = Fn2049(m, b+8, l0)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	if gA == 0 {
		goto b
	}
	ci = b + 12
	gC = Fn2049(m, ci, l0)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	if gC == 0 {
		goto b
	}
	cj = b + 18
	gE = Fn2049(m, cj, l0)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	if gE == 0 {
		goto b
	}
	gG = Fn2049(m, b+20, l0)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	if gG == 0 {
		goto b
	}
	gI = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(gI)
	av = int32(*(*uint16)(unsafe.Add(a, uint32(b)+20)))
	if 24 < uint32(av) {
		goto b
	}
	ck = int32(1) << (uint(av) % 32)
	if ck&16843026 == 0 {
		goto b
	}
	gJ = 1
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(gJ)
	if uint32(av) < 9 {
		goto at
	}
	cl = 0
au:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if cm <= 0 {
		goto b
	}
	gK = *(*int32)(unsafe.Add(a, uint32(ci)))
	if gK <= 0 {
		goto b
	}
	cn = int32(*(*int16)(unsafe.Add(a, uint32(cj))))
	if cn <= 0 {
		goto b
	}
	be = cn
	bf = av
	bg = cm
	goto t
at:
	cl = ck
	goto au
U:
	*(*int32)(unsafe.Add(a, uint32(a9))) = 0 - ba
	cu = 1
	goto V
W:
	hh = Fn2051(m, w, l0)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	if hh == 0 {
		aj = aw
		goto n
	}
	hj = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hj
	goto X
Y:
	cv = -16
	goto Z
ap:
	gf = 0
	*(*int64)(unsafe.Add(a, uint32(bc)+8)) = gf
	*(*int64)(unsafe.Add(a, uint32(bc))) = gf
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cE
	cF = int32(*(*int16)(unsafe.Add(a, uint32(b)+20)))
	if cF < 9 {
		goto av
	}
	cG = cE
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cG
	goto aq
av:
	cG = int32(1) << (uint(cF) % 32)
	goto aw
ar:
	*(*int32)(unsafe.Add(a, uint32(bb))) = 0 - bd
	cI = 1
	goto as
ai:
	hR = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(hR-1) < 2 {
		goto b
	}
	goto aj
ak:
	cV = cU
	goto al
am:
	h3 = *(*int32)(unsafe.Add(a, uint32(au)))
	if ak != h3+14 {
		goto b
	}
	goto an
ab:
	Fn9438(m, d)
	a = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	Fn9438(m, b)
	a = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	ge = e
	goto F
ag:
	j6 = m.G0
	f = j6 - 48
	m.G0 = f
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = ap
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ap
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ap
	*(*uint16)(unsafe.Add(a, uint32(f)+18)) = uint16(ap)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ap
	bB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(b)+20)))
	switch aq - 16 {
	case 0:
		goto ax
	default:
	case 16:
		goto ay
	}
	X = 1
	switch bB {
	case 0:
		l = X
		goto i
	case 1:
		bC = X
		goto v
	case 2:
		bD = X
		goto w
	case 3:
		K = X
		goto x
	default:
		g = X
		h = b
		i = c
		j = d
		k = e
	case 6:
		F = X
		goto y
	}
c:
	m.G0 = f + 48
	ag = h
	ah = g
	O = i
	ai = j
	P = k
	goto l
af:
	jF = m.G0
	U = jF - 16
	m.G0 = U
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = 0
	y = 1
	jG = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(y) < uint32(jG) {
		p = y
		goto d
	}
	dX = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	bw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bw == 0 {
		goto az
	}
	if 1024 < uint32(bw) {
		p = y
		goto d
	}
	ao = bw
aA:
	jH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	jI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if dX == 2 {
		goto aB
	}
	dZ = 3
aC:
	aN = base.I32_div_s(jH-jI-14, dZ)
	if aN <= 0 {
		p = y
		goto d
	}
	if uint32(ao) < uint32(aN) {
		goto aD
	}
	aO = aN
aE:
	if base.B2i32(uint32(aO) < 257)&base.B2i32(uint32(ao) <= uint32(aN)) == 0 {
		goto aF
	}
	d1 = ao
aG:
	jJ = Fn1976(m, c, l0, d1, base.B2i32(dX == 2))
	a = m.M
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	if jJ != 0 {
		p = y
		goto d
	}
	jL = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = jL
	jM = Fn2055(m, l0)
	a = m.M
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if jM != d2 {
		goto aH
	}
aI:
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d4 = int32(*(*int16)(unsafe.Add(a, uint32(b)+20)))
	jQ = Fn2084(m, d3, d4)
	a = m.M
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	if jQ != 0 {
		p = y
		goto d
	}
	by = d4 * d3
	if 2147483616 < by {
		p = y
		goto d
	}
	jS = base.I32_div_s(by+7, int32(-8))
	jT = base.I32_div_s(by+31, int32(32))
	jU = *(*int32)(unsafe.Add(a, uint32(b)+24))
	switch jU {
	case 0:
		goto aJ
	case 1:
		goto aK
	default:
		p = y
	}
d:
	m.G0 = U + 16
	ag = b
	ah = p
	O = c
	ai = d
	P = e
	goto l
ae:
	br = 0
	ja = m.G0
	x = ja - 16
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = br
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = br
	J = 1
	jb = *(*int32)(unsafe.Add(a, uint32(b)+24))
	switch jb {
	case 0, 2:
		goto aL
	default:
		q = J
	}
f:
	m.G0 = x + 16
	ag = b
	ah = q
	O = c
	ai = d
	P = e
	goto l
ad:
	bo = 0
	iD = m.G0
	n = iD - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bo
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bo
	T = 1
	iE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if iE != 0 {
		o = T
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bp == 0 {
		goto aM
	}
	if 4 < uint32(bp) {
		o = T
		goto e
	}
	dk = bp
aN:
	iF = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	iG = Fn1976(m, c, l0, dk, base.B2i32(iF == 2))
	a = m.M
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	if iG != 0 {
		o = T
		goto e
	}
	iI = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = iI
	iJ = Fn2055(m, l0)
	a = m.M
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	dl = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if iJ != dl {
		goto aO
	}
aP:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dn = int32(*(*int16)(unsafe.Add(a, uint32(b)+20)))
	iN = Fn2084(m, dm, dn)
	a = m.M
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	if iN != 0 {
		o = T
		goto e
	}
	bq = dm * dn
	if 2147483616 < bq {
		o = T
		goto e
	}
	iP = base.I32_div_s(bq+7, int32(-8))
	iQ = base.I32_div_s(bq+31, int32(32))
	do = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if do <= 0 {
		goto aQ
	}
	aD = c + 3088
	dp = iQ<<2 + iP
	dq = do
	aE = bo
aR:
	iR = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 0 < iR {
		goto aS
	}
aT:
	if dp <= 0 {
		goto I
	}
	dC = dp + 1
aU:
	i8 = Fn2047(m, n+12, l0)
	a = m.M
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	if i8 != 0 {
		goto aV
	}
	o = 1
e:
	m.G0 = n + 16
	ag = b
	ah = o
	O = c
	ai = d
	P = e
	goto l
ac:
	bk = 0
	ie = m.G0
	H = ie - 16
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = bk
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = bk
	S = 1
	ig = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ig != 0 {
		v = S
		goto h
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bl == 0 {
		goto aW
	}
	if 2 < uint32(bl) {
		v = S
		goto h
	}
	c0 = bl
aX:
	ih = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	ii = Fn1976(m, c, l0, c0, base.B2i32(ih == 2))
	a = m.M
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	if ii != 0 {
		v = S
		goto h
	}
	ik = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ik
	il = Fn2055(m, l0)
	a = m.M
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if il != c1 {
		goto aY
	}
aZ:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c3 = int32(*(*int16)(unsafe.Add(a, uint32(b)+20)))
	ip = Fn2084(m, c2, c3)
	a = m.M
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	if ip != 0 {
		v = S
		goto h
	}
	bm = c2 * c3
	if 2147483616 < bm {
		v = S
		goto h
	}
	ir = base.I32_div_s(bm+7, int32(-8))
	is = base.I32_div_s(bm+31, int32(32))
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c4 <= 0 {
		goto a0
	}
	c5 = is<<2 + ir
	c6 = c4
	aA = bk
a1:
	it = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 0 < it {
		goto a2
	}
a3:
	if c5 <= 0 {
		goto J
	}
	df = c5 + 1
a4:
	iB = Fn2047(m, H+12, l0)
	a = m.M
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	if iB != 0 {
		goto a5
	}
	v = 1
h:
	m.G0 = H + 16
	ag = b
	ah = v
	O = c
	ai = d
	P = e
	goto l
aW:
	cZ = 2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cZ
	c0 = cZ
	goto aX
aY:
	in = Fn2054(m, l0, c1)
	a = m.M
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	if in == 0 {
		v = S
		goto h
	}
	goto aZ
a0:
	v = 0
	goto h
a6:
	v = 0
	goto h
a2:
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if iu != 0 {
		goto a7
	}
	c7 = c6 + (aA ^ -1)
a8:
	bn = 0
a9:
	c8 = 1
	iv = Fn2047(m, H+8, l0)
	a = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	if iv == 0 {
		v = c8
		goto h
	}
	aB = 0
ba:
	ix = *(*int32)(unsafe.Add(a, uint32(H)+8))
	aC = int32(uint32(ix<<(uint(aB)%32)&128) >> 7)
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = aC
	c9 = aB + bn
	da = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if da <= c9 {
		dd = da
		goto bb
	}
	iy = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if iy <= aC {
		v = c8
		goto h
	}
	db = c + 3088 + aC<<2
	iz = *(*int32)(unsafe.Add(a, uint32(db)))
	if iz != 0 {
		goto bc
	}
bd:
	Fn2115(m, c, c9, c7, aC)
	a = m.M
	dc = aB + 1
	if dc != 8 {
		aB = dc
		goto ba
	}
	iA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dd = iA
bb:
	de = bn + 8
	if de < dd {
		bn = de
		goto a9
	}
	goto a3
a7:
	c7 = aA
	goto a8
bc:
	*(*int32)(unsafe.Add(a, uint32(db))) = 0
	goto bd
J:
	dh = aA + 1
	di = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if dh < di {
		c6 = di
		aA = dh
		goto a1
	}
	goto a6
a5:
	dg = df - 1
	if 2 <= dg {
		df = dg
		goto a4
	}
	goto J
aM:
	dj = 4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dj
	dk = dj
	goto aN
aO:
	iL = Fn2054(m, l0, dl)
	a = m.M
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	if iL == 0 {
		o = T
		goto e
	}
	goto aP
aQ:
	o = 0
	goto e
be:
	o = 0
	goto e
aS:
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if iS != 0 {
		goto bf
	}
	al = dq + (aE ^ -1)
bg:
	I = 3
bh:
	am = 1
	iT = Fn2047(m, n+8, l0)
	a = m.M
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	if iT == 0 {
		o = am
		goto e
	}
	dr = I - 3
	ds = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ds <= dr {
		an = ds
		goto p
	}
	iV = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aF = int32(uint32(iV)>>6) & 3
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aF
	iW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if iW <= aF {
		o = am
		goto e
	}
	dt = aD + aF<<2
	iX = *(*int32)(unsafe.Add(a, uint32(dt)))
	if iX != 0 {
		goto bi
	}
bj:
	Fn2115(m, c, dr, al, aF)
	a = m.M
	du = I - 2
	dv = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if dv <= du {
		an = dv
		goto p
	}
	iY = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aG = int32(uint32(iY)>>4) & 3
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aG
	iZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if iZ <= aG {
		o = am
		goto e
	}
	dw = aD + aG<<2
	i0 = *(*int32)(unsafe.Add(a, uint32(dw)))
	if i0 != 0 {
		goto bk
	}
bl:
	Fn2115(m, c, du, al, aG)
	a = m.M
	dx = I - 1
	dy = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if dy <= dx {
		an = dy
		goto p
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aH = int32(uint32(i1)>>2) & 3
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aH
	i2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if i2 <= aH {
		o = am
		goto e
	}
	dz = aD + aH<<2
	i3 = *(*int32)(unsafe.Add(a, uint32(dz)))
	if i3 != 0 {
		goto bm
	}
bn:
	Fn2115(m, c, dx, al, aH)
	a = m.M
	dA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if dA <= I {
		an = dA
		goto p
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aI = i4 & 3
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aI
	i5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if i5 <= aI {
		o = am
		goto e
	}
	dB = aD + aI<<2
	i6 = *(*int32)(unsafe.Add(a, uint32(dB)))
	if i6 != 0 {
		goto bo
	}
bp:
	Fn2115(m, c, I, al, aI)
	a = m.M
	i7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	an = i7
p:
	if I+1 < an {
		I = I + 4
		goto bh
	}
	goto aT
bf:
	al = aE
	goto bg
bi:
	*(*int32)(unsafe.Add(a, uint32(dt))) = 0
	goto bj
bk:
	*(*int32)(unsafe.Add(a, uint32(dw))) = 0
	goto bl
bm:
	*(*int32)(unsafe.Add(a, uint32(dz))) = 0
	goto bn
bo:
	*(*int32)(unsafe.Add(a, uint32(dB))) = 0
	goto bp
I:
	dE = aE + 1
	dF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if dE < dF {
		dq = dF
		aE = dE
		goto aR
	}
	goto be
aV:
	dD = dC - 1
	if 2 <= dD {
		dC = dD
		goto aU
	}
	goto I
aL:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bs == 0 {
		goto bq
	}
	if 16 < uint32(bs) {
		q = J
		goto f
	}
	dH = bs
br:
	jc = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	jd = Fn1976(m, c, l0, dH, base.B2i32(jc == 2))
	a = m.M
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	if jd != 0 {
		q = J
		goto f
	}
	jf = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = jf
	jg = Fn2055(m, l0)
	a = m.M
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	dI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if jg != dI {
		goto bs
	}
bt:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dK = int32(*(*int16)(unsafe.Add(a, uint32(b)+20)))
	jk = Fn2084(m, dJ, dK)
	a = m.M
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	if jk != 0 {
		q = J
		goto f
	}
	bt = dJ * dK
	if 2147483616 < bt {
		q = J
		goto f
	}
	jm = base.I32_div_s(bt+7, int32(-8))
	jn = base.I32_div_s(bt+31, int32(32))
	jo = *(*int32)(unsafe.Add(a, uint32(b)+24))
	switch jo {
	case 0:
		goto bu
	default:
		q = J
		goto f
	case 2:
		goto bv
	}
bq:
	dG = 16
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dG
	dH = dG
	goto br
bs:
	ji = Fn2054(m, l0, dI)
	a = m.M
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	if ji == 0 {
		q = J
		goto f
	}
	goto bt
z:
	q = 0
	goto f
bv:
	jD = Fn1977(m, c, l0, b)
	a = m.M
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	if jD != 0 {
		q = J
		goto f
	}
	goto z
bu:
	dL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if dL <= 0 {
		goto z
	}
	dM = c + 3088
	dN = jn<<2 + jm
	aJ = br
	dO = dL
bw:
	jp = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if jp <= 0 {
		goto K
	}
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if jq != 0 {
		goto bx
	}
	bu = dO + (aJ ^ -1)
by:
	aK = 0
bz:
	bv = 1
	jr = Fn2047(m, x+8, l0)
	a = m.M
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	if jr == 0 {
		q = bv
		goto f
	}
	jt = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aL = int32(uint32(jt)>>4) & 15
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aL
	ju = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ju <= aL {
		q = bv
		goto f
	}
	dP = dM + aL<<2
	jv = *(*int32)(unsafe.Add(a, uint32(dP)))
	if jv != 0 {
		goto bA
	}
bB:
	Fn2115(m, c, aK, bu, aL)
	a = m.M
	dQ = aK + 1
	jw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if jw <= dQ {
		goto K
	}
	jx = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aM = jx & 15
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aM
	jy = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if jy <= aM {
		q = bv
		goto f
	}
	dR = dM + aM<<2
	jz = *(*int32)(unsafe.Add(a, uint32(dR)))
	if jz != 0 {
		goto bC
	}
bD:
	Fn2115(m, c, dQ, bu, aM)
	a = m.M
	dS = aK + 2
	jA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if dS < jA {
		aK = dS
		goto bz
	}
K:
	if dN <= 0 {
		goto L
	}
	dT = dN + 1
bE:
	jB = Fn2047(m, x+12, l0)
	a = m.M
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	if jB != 0 {
		goto bF
	}
	q = 1
	goto f
bx:
	bu = aJ
	goto by
bA:
	*(*int32)(unsafe.Add(a, uint32(dP))) = 0
	goto bB
bC:
	*(*int32)(unsafe.Add(a, uint32(dR))) = 0
	goto bD
L:
	dV = aJ + 1
	dW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if dV < dW {
		aJ = dV
		dO = dW
		goto bw
	}
	goto z
bF:
	dU = dT - 1
	if 2 <= dU {
		dT = dU
		goto bE
	}
	goto L
az:
	dY = 256
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dY
	ao = dY
	goto aA
aB:
	dZ = 4
	goto aC
aD:
	aO = ao
	goto aE
aF:
	d0 = 256
	if uint32(d0) <= uint32(aO) {
		goto bG
	}
	bx = aO
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bx
	d1 = bx
	goto aG
bG:
	bx = d0
	goto bH
aH:
	jO = Fn2054(m, l0, d2)
	a = m.M
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	if jO == 0 {
		p = y
		goto d
	}
	goto aI
A:
	p = 0
	goto d
aK:
	j4 = Fn1977(m, c, l0, b)
	a = m.M
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
	if j4 != 0 {
		p = y
		goto d
	}
	goto A
aJ:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d5 <= 0 {
		goto A
	}
	d6 = jT<<2 + jS
	d7 = 0
	d8 = d5
	aP = d7
bI:
	jV = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 0 < jV {
		goto bJ
	}
bK:
	if d6 <= d7 {
		goto M
	}
	ec = d6 + 1
bL:
	j2 = Fn2047(m, U+12, l0)
	a = m.M
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	if j2 != 0 {
		goto bM
	}
	p = 1
	goto d
bJ:
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if jW != 0 {
		goto bN
	}
	d9 = d8 + (aP ^ -1)
bO:
	bz = 0
bP:
	bA = 1
	jX = Fn2047(m, U+12, l0)
	a = m.M
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	if jX == 0 {
		p = bA
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if aQ < 0 {
		p = bA
		goto d
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if jZ <= aQ {
		p = bA
		goto d
	}
	ea = c + 3088 + aQ<<2
	j0 = *(*int32)(unsafe.Add(a, uint32(ea)))
	if j0 != 0 {
		goto bQ
	}
bR:
	Fn2115(m, c, bz, d9, aQ)
	a = m.M
	eb = bz + 1
	j1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if eb < j1 {
		bz = eb
		goto bP
	}
	goto bK
bN:
	d9 = aP
	goto bO
bQ:
	*(*int32)(unsafe.Add(a, uint32(ea))) = 0
	goto bR
M:
	ee = aP + 1
	ef = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ee < ef {
		d8 = ef
		aP = ee
		goto bI
	}
	goto A
bM:
	ed = ec - 1
	if 2 <= ed {
		ec = ed
		goto bL
	}
	goto M
k:
	g = 1
	h = b
	i = c
	j = d
	k = e
	goto c
i:
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(b)+20)))
	switch eg - 16 {
	case 0, 16:
		goto bS
	default:
	}
N:
	ku = Fn2055(m, l0)
	a = m.M
	kv = m.ExcPending
	if kv != 0 {
		goto a
	}
	eh = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ku != eh {
		goto bT
	}
bU:
	ei = 1
	ej = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ek = int32(*(*int16)(unsafe.Add(a, uint32(b)+20)))
	ky = Fn2084(m, ej, ek)
	a = m.M
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
	if ky != 0 {
		g = ei
		h = b
		i = c
		j = d
		k = e
		goto c
	}
	bE = ej * ek
	if 2147483616 < bE {
		g = ei
		h = b
		i = c
		j = d
		k = e
		goto c
	}
	kA = base.I32_div_s(bE+7, int32(-8))
	kB = base.I32_div_s(bE+31, int32(32))
	el = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if el <= 0 {
		goto bV
	}
	em = kB<<2 + kA
	en = el
	aU = G
bW:
	kC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 0 < kC {
		goto bX
	}
bY:
	if base.B2i32(em <= 0) == 0 {
		goto bZ
	}
O:
	gc = aU + 1
	gd = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if gc < gd {
		en = gd
		aU = gc
		goto bW
	}
	g = 0
	h = b
	i = c
	j = d
	k = e
	goto c
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 31
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 4260607589376
	l = V
	goto i
w:
	if aq == 4 {
		l = bD
		goto i
	}
	goto k
v:
	if aq == 8 {
		l = bC
		goto i
	}
	goto k
y:
	switch aq - 16 {
	case 0, 16:
		goto b1
	default:
		g = F
		h = b
		i = c
		j = d
		k = e
		goto c
	}
x:
	if aq == 24 {
		g = K
		h = b
		i = c
		j = d
		k = e
		goto c
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if j7 != 40 {
		l = K
		goto i
	}
	j8 = Fn2051(m, f+44, l0)
	a = m.M
	j9 = m.ExcPending
	if j9 != 0 {
		goto a
	}
	if j8 == 0 {
		g = K
		h = b
		i = c
		j = d
		k = e
		goto c
	}
	ka = Fn2051(m, f+40, l0)
	a = m.M
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	if ka == 0 {
		g = K
		h = b
		i = c
		j = d
		k = e
		goto c
	}
	kc = Fn2051(m, f+36, l0)
	a = m.M
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	if kc == 0 {
		g = K
		h = b
		i = c
		j = d
		k = e
		goto c
	}
	ke = *(*int32)(unsafe.Add(a, uint32(f)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ke
	kf = *(*int32)(unsafe.Add(a, uint32(f)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kf
	kg = *(*int32)(unsafe.Add(a, uint32(f)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kg
	l = K
	goto i
ay:
	W = 1
	switch bB {
	case 0:
		goto b2
	case 1:
		bC = W
		goto v
	case 2:
		bD = W
		goto w
	case 3:
		K = W
		goto x
	default:
		g = W
		h = b
		i = c
		j = d
		k = e
		goto c
	case 6:
		F = W
		goto y
	}
ax:
	V = 1
	switch bB {
	case 0:
		goto b0
	case 1:
		bC = V
		goto v
	case 2:
		bD = V
		goto w
	case 3:
		K = V
		goto x
	default:
		g = V
		h = b
		i = c
		j = d
		k = e
		goto c
	case 6:
		F = V
		goto y
	}
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 255
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 280375481794560
	l = W
	goto i
b1:
	kh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if kh != 40 {
		l = F
		goto i
	}
	ki = Fn2051(m, f+44, l0)
	a = m.M
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	if ki == 0 {
		g = F
		h = b
		i = c
		j = d
		k = e
		goto c
	}
	kk = Fn2051(m, f+40, l0)
	a = m.M
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	if kk == 0 {
		g = F
		h = b
		i = c
		j = d
		k = e
		goto c
	}
	km = Fn2051(m, f+36, l0)
	a = m.M
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	if km == 0 {
		g = F
		h = b
		i = c
		j = d
		k = e
		goto c
	}
	ko = *(*int32)(unsafe.Add(a, uint32(f)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ko
	kp = *(*int32)(unsafe.Add(a, uint32(f)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kp
	kq = *(*int32)(unsafe.Add(a, uint32(f)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kq
	kr = Fn2051(m, f+32, l0)
	a = m.M
	ks = m.ExcPending
	if ks != 0 {
		goto a
	}
	if kr == 0 {
		g = F
		h = b
		i = c
		j = d
		k = e
		goto c
	}
	kt = *(*int32)(unsafe.Add(a, uint32(f)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = kt
	l = F
	goto i
bS:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aR == 0 {
		g = l
		h = b
		i = c
		j = d
		k = e
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aS == 0 {
		g = l
		h = b
		i = c
		j = d
		k = e
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aT == 0 {
		g = l
		h = b
		i = c
		j = d
		k = e
		goto c
	}
	if aR&aS != 0 {
		g = l
		h = b
		i = c
		j = d
		k = e
		goto c
	}
	if aR&aT != 0 {
		g = l
		h = b
		i = c
		j = d
		k = e
		goto c
	}
	if aS&aT != 0 {
		g = l
		h = b
		i = c
		j = d
		k = e
		goto c
	}
	if eg != 16 {
		goto N
	}
	if 65535 < uint32(aR|aS|aT) {
		g = l
		h = b
		i = c
		j = d
		k = e
		goto c
	}
	goto N
bT:
	kw = Fn2054(m, l0, eh)
	a = m.M
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
	if kw == 0 {
		goto k
	}
	goto bU
bV:
	g = 0
	h = b
	i = c
	j = d
	k = e
	goto c
bX:
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if kD != 0 {
		goto b3
	}
	eo = en + (aU ^ -1)
b4:
	bF = 0
b5:
	kE = int32(*(*uint16)(unsafe.Add(a, uint32(b)+20)))
	switch kE - 16 {
	case 0:
		goto b6
	default:
	case 8:
		goto b7
	}
	kU = Fn2051(m, f+12, l0)
	a = m.M
	kV = m.ExcPending
	if kV != 0 {
		goto a
	}
	if kU == 0 {
		goto k
	}
	as = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ac == as {
		C = as
		goto q
	}
	fl = ac & a0
	if ac&1 != 0 {
		goto b8
	}
	bW = ac
	fm = 0
b9:
	fn = 1
	fo = fm + fn
	if bW&2 == 0 {
		bW = int32(uint32(bW) >> (uint(fn) % 32))
		fm = fo
		goto b9
	}
	bX = ac
	fp = 0
ca:
	fq = 1
	fr = fp + fq
	if bX&2 == 0 {
		bX = int32(uint32(bX) >> (uint(fq) % 32))
		fp = fr
		goto ca
	}
	fs = fr
	bY = int32(uint32(fl) >> (uint(fo) % 32))
cb:
	ft = int32(uint32(ac) >> (uint(fs) % 32))
	if ft&1 == 0 {
		C = as
		goto q
	}
	bZ = ft
	fu = -1
cc:
	fv = 1
	a1 = fu + fv
	if bZ&2 != 0 {
		bZ = int32(uint32(bZ) >> (uint(fv) % 32))
		fu = a1
		goto cc
	}
	if 31 <= uint32(a1) {
		goto cd
	}
	fw = bY * 255
	b0 = int32(int64(int32(-2)<<(uint(a1)%32)) ^ int64(int32(-1)))
	if 7 <= uint32(a1) {
		goto ce
	}
	kX = base.I32_div_u_s(int32(uint32(b0)>>1)+fw, b0)
	C = kX
q:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = C
	ad = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ad == 0 {
		D = as
		goto r
	}
	fx = ad & a0
	if ad&1 != 0 {
		goto cf
	}
	b1 = ad
	fy = 0
cg:
	fz = 1
	fA = fy + fz
	if b1&2 == 0 {
		b1 = int32(uint32(b1) >> (uint(fz) % 32))
		fy = fA
		goto cg
	}
	b2 = ad
	fB = 0
ch:
	fC = 1
	fD = fB + fC
	if b2&2 == 0 {
		b2 = int32(uint32(b2) >> (uint(fC) % 32))
		fB = fD
		goto ch
	}
	fE = fD
	b3 = int32(uint32(fx) >> (uint(fA) % 32))
ci:
	fF = int32(uint32(ad) >> (uint(fE) % 32))
	if fF&1 == 0 {
		D = as
		goto r
	}
	b4 = fF
	fG = -1
cj:
	fH = 1
	a2 = fG + fH
	if b4&2 != 0 {
		b4 = int32(uint32(b4) >> (uint(fH) % 32))
		fG = a2
		goto cj
	}
	if 31 <= uint32(a2) {
		goto ck
	}
	fI = b3 * 255
	b5 = int32(int64(int32(-2)<<(uint(a2)%32)) ^ int64(int32(-1)))
	if 7 <= uint32(a2) {
		goto cl
	}
	kZ = base.I32_div_u_s(int32(uint32(b5)>>1)+fI, b5)
	D = kZ
r:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = D
	a3 = 0
	ae = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ae == a3 {
		E = a3
		goto s
	}
	fJ = ae & a0
	if ae&1 != 0 {
		goto cm
	}
	b6 = ae
	fK = 0
cn:
	fL = 1
	fM = fK + fL
	if b6&2 == 0 {
		b6 = int32(uint32(b6) >> (uint(fL) % 32))
		fK = fM
		goto cn
	}
	b7 = ae
	fN = 0
co:
	fO = 1
	fP = fN + fO
	if b7&2 == 0 {
		b7 = int32(uint32(b7) >> (uint(fO) % 32))
		fN = fP
		goto co
	}
	fQ = fP
	b8 = int32(uint32(fJ) >> (uint(fM) % 32))
cp:
	fR = int32(uint32(ae) >> (uint(fQ) % 32))
	if fR&1 == 0 {
		E = a3
		goto s
	}
	b9 = fR
	fS = -1
cq:
	fT = 1
	a4 = fS + fT
	if b9&2 != 0 {
		b9 = int32(uint32(b9) >> (uint(fT) % 32))
		fS = a4
		goto cq
	}
	if 31 <= uint32(a4) {
		goto cr
	}
	fU = b8 * 255
	ca = int32(int64(int32(-2)<<(uint(a4)%32)) ^ int64(int32(-1)))
	if 7 <= uint32(a4) {
		goto cs
	}
	k1 = base.I32_div_u_s(int32(uint32(ca)>>1)+fU, ca)
	E = k1
s:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = E
	af = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if af == 0 {
		r = E
		s = a3
		t = D
		u = C
		goto g
	}
	fV = af & a0
	fW = 0
	if af&1 == fW {
		goto ct
	}
	f3 = fW
	cd = fV
cu:
	f4 = 127
	f5 = int32(uint32(af) >> (uint(f3) % 32))
	if f5&1 == 0 {
		r = E
		s = f4
		t = D
		u = C
		goto g
	}
	ce = f5
	f6 = -1
cv:
	f7 = 1
	a5 = f6 + f7
	if ce&2 != 0 {
		ce = int32(uint32(ce) >> (uint(f7) % 32))
		f6 = a5
		goto cv
	}
	if 31 <= uint32(a5) {
		at = int32(uint32(cd) >> 24)
		goto P
	}
	f8 = cd * 255
	cf = int32(int64(int32(-2)<<(uint(a5)%32)) ^ int64(int32(-1)))
	if 7 <= uint32(a5) {
		goto cw
	}
	k3 = base.I32_div_u_s(int32(uint32(cf)>>1)+f8, cf)
	at = k3
P:
	if at <= 0 {
		r = E
		s = f4
		t = D
		u = C
		goto g
	}
	if 254 < uint32(at) {
		goto cx
	}
	cg = 127
	k4 = base.I32_div_u_s((at*cg+cg)&65535, int32(255))
	r = E
	s = k4 ^ cg
	t = D
	u = C
g:
	Fn2115(m, c, bF, eo, u<<16+s<<24+t<<8+r)
	a = m.M
	f9 = bF + 1
	k5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f9 < k5 {
		bF = f9
		goto b5
	}
	goto bY
b3:
	eo = aU
	goto b4
b7:
	bV = 1
	kL = Fn2047(m, f+20, l0)
	a = m.M
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	if kL == 0 {
		g = bV
		h = b
		i = c
		j = d
		k = e
		goto c
	}
	kN = Fn2047(m, f+24, l0)
	a = m.M
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	if kN == 0 {
		g = bV
		h = b
		i = c
		j = d
		k = e
		goto c
	}
	kP = Fn2047(m, f+28, l0)
	a = m.M
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	if kP == 0 {
		g = bV
		h = b
		i = c
		j = d
		k = e
		goto c
	}
	kR = *(*int32)(unsafe.Add(a, uint32(f)+20))
	kS = *(*int32)(unsafe.Add(a, uint32(f)+24))
	kT = *(*int32)(unsafe.Add(a, uint32(f)+28))
	r = kR
	s = 0
	t = kS
	u = kT
	goto g
b6:
	kF = Fn2049(m, f+18, l0)
	a = m.M
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	if kF == 0 {
		goto k
	}
	N = 0
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(f)+18)))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if Y == N {
		z = N
		goto B
	}
	ep = Y & aV
	if Y&1 != 0 {
		goto cy
	}
	bG = Y
	eq = 0
cz:
	er = 1
	es = eq + er
	if bG&2 == 0 {
		bG = int32(uint32(bG) >> (uint(er) % 32))
		eq = es
		goto cz
	}
	bH = Y
	et = 0
cA:
	eu = 1
	ev = et + eu
	if bH&2 == 0 {
		bH = int32(uint32(bH) >> (uint(eu) % 32))
		et = ev
		goto cA
	}
	ew = ev
	ex = int32(uint32(ep) >> (uint(es) % 32))
cB:
	ey = int32(uint32(Y) >> (uint(ew) % 32))
	if ey&1 == 0 {
		z = N
		goto B
	}
	bI = ey
	ez = -1
cC:
	eA = 1
	aW = ez + eA
	if bI&2 != 0 {
		bI = int32(uint32(bI) >> (uint(eA) % 32))
		ez = aW
		goto cC
	}
	if 30 < uint32(aW) {
		z = N
		goto B
	}
	eB = int32(int64(int32(-2)<<(uint(aW)%32)) ^ int64(int32(-1)))
	if uint32(aW) <= 6 {
		goto cD
	}
	eC = 0
cE:
	kH = base.I32_div_u_s(ex*255+eC, eB)
	z = kH
B:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = z
	Z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if Z == 0 {
		A = N
		goto C
	}
	eD = Z & aV
	if Z&1 != 0 {
		goto cF
	}
	bJ = Z
	eE = 0
cG:
	eF = 1
	eG = eE + eF
	if bJ&2 == 0 {
		bJ = int32(uint32(bJ) >> (uint(eF) % 32))
		eE = eG
		goto cG
	}
	bK = Z
	eH = 0
cH:
	eI = 1
	eJ = eH + eI
	if bK&2 == 0 {
		bK = int32(uint32(bK) >> (uint(eI) % 32))
		eH = eJ
		goto cH
	}
	eK = eJ
	eL = int32(uint32(eD) >> (uint(eG) % 32))
cI:
	eM = int32(uint32(Z) >> (uint(eK) % 32))
	if eM&1 == 0 {
		A = N
		goto C
	}
	bL = eM
	eN = -1
cJ:
	eO = 1
	aX = eN + eO
	if bL&2 != 0 {
		bL = int32(uint32(bL) >> (uint(eO) % 32))
		eN = aX
		goto cJ
	}
	if 30 < uint32(aX) {
		A = N
		goto C
	}
	eP = int32(int64(int32(-2)<<(uint(aX)%32)) ^ int64(int32(-1)))
	if uint32(aX) <= 6 {
		goto cK
	}
	eQ = 0
cL:
	kI = base.I32_div_u_s(eL*255+eQ, eP)
	A = kI
C:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = A
	ar = 0
	aa = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aa == ar {
		B = ar
		goto D
	}
	eR = aa & aV
	if aa&1 != 0 {
		goto cM
	}
	bM = aa
	eS = 0
cN:
	eT = 1
	eU = eS + eT
	if bM&2 == 0 {
		bM = int32(uint32(bM) >> (uint(eT) % 32))
		eS = eU
		goto cN
	}
	bN = aa
	eV = 0
cO:
	eW = 1
	eX = eV + eW
	if bN&2 == 0 {
		bN = int32(uint32(bN) >> (uint(eW) % 32))
		eV = eX
		goto cO
	}
	eY = eX
	eZ = int32(uint32(eR) >> (uint(eU) % 32))
cP:
	e0 = int32(uint32(aa) >> (uint(eY) % 32))
	if e0&1 == 0 {
		B = ar
		goto D
	}
	bO = e0
	e1 = -1
cQ:
	e2 = 1
	aY = e1 + e2
	if bO&2 != 0 {
		bO = int32(uint32(bO) >> (uint(e2) % 32))
		e1 = aY
		goto cQ
	}
	if 30 < uint32(aY) {
		B = ar
		goto D
	}
	e3 = int32(int64(int32(-2)<<(uint(aY)%32)) ^ int64(int32(-1)))
	if uint32(aY) <= 6 {
		goto cR
	}
	e4 = 0
cS:
	kJ = base.I32_div_u_s(eZ*255+e4, e3)
	B = kJ
D:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = B
	ab = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ab == 0 {
		r = B
		s = ar
		t = A
		u = z
		goto g
	}
	e5 = ab & aV
	e6 = 0
	if ab&1 == e6 {
		goto cT
	}
	fd = e6
	fe = e5
cU:
	bR = 127
	ff = int32(uint32(ab) >> (uint(fd) % 32))
	if ff&1 == 0 {
		r = B
		s = bR
		t = A
		u = z
		goto g
	}
	bS = ff
	fg = -1
cV:
	fh = 1
	aZ = fg + fh
	if bS&2 != 0 {
		bS = int32(uint32(bS) >> (uint(fh) % 32))
		fg = aZ
		goto cV
	}
	if 30 < uint32(aZ) {
		r = B
		s = bR
		t = A
		u = z
		goto g
	}
	bT = int32(int64(int32(-2)<<(uint(aZ)%32)) ^ int64(int32(-1)))
	if uint32(aZ) <= 6 {
		goto cW
	}
	fi = 0
cX:
	fj = fe*255 + fi
	fk = base.I32_div_u_s(fj, bT)
	if uint32(fj) < uint32(bT) {
		r = B
		s = bR
		t = A
		u = z
		goto g
	}
	if 254 < uint32(fk) {
		goto cY
	}
	bU = 127
	kK = base.I32_div_u_s((fk*bU+bU)&65535, int32(255))
	r = B
	s = kK ^ bU
	t = A
	u = z
	goto g
cy:
	ew = 0
	ex = ep
	goto cB
cD:
	eC = int32(uint32(eB) >> 1)
	goto cE
cF:
	eK = 0
	eL = eD
	goto cI
cK:
	eQ = int32(uint32(eP) >> 1)
	goto cL
cM:
	eY = 0
	eZ = eR
	goto cP
cR:
	e4 = int32(uint32(e3) >> 1)
	goto cS
cT:
	bP = ab
	e7 = 0
cZ:
	e8 = 1
	e9 = e7 + e8
	if bP&2 == 0 {
		bP = int32(uint32(bP) >> (uint(e8) % 32))
		e7 = e9
		goto cZ
	}
	bQ = ab
	fa = 0
c0:
	fb = 1
	fc = fa + fb
	if bQ&2 == 0 {
		bQ = int32(uint32(bQ) >> (uint(fb) % 32))
		fa = fc
		goto c0
	}
	fd = fc
	fe = int32(uint32(e5) >> (uint(e9) % 32))
	goto cU
cW:
	fi = int32(uint32(bT) >> 1)
	goto cX
cY:
	r = B
	s = 0
	t = A
	u = z
	goto g
b8:
	fs = 0
	bY = fl
	goto cb
cd:
	C = int32(uint32(bY) >> 24)
	goto q
ce:
	kW = base.I32_div_u_s(fw, b0)
	C = kW
	goto q
cf:
	fE = 0
	b3 = fx
	goto ci
ck:
	D = int32(uint32(b3) >> 24)
	goto r
cl:
	kY = base.I32_div_u_s(fI, b5)
	D = kY
	goto r
cm:
	fQ = 0
	b8 = fJ
	goto cp
cr:
	E = int32(uint32(b8) >> 24)
	goto s
cs:
	k0 = base.I32_div_u_s(fU, ca)
	E = k0
	goto s
ct:
	cb = af
	fX = 0
c1:
	fY = 1
	fZ = fX + fY
	if cb&2 == 0 {
		cb = int32(uint32(cb) >> (uint(fY) % 32))
		fX = fZ
		goto c1
	}
	cc = af
	f0 = 0
c2:
	f1 = 1
	f2 = f0 + f1
	if cc&2 == 0 {
		cc = int32(uint32(cc) >> (uint(f1) % 32))
		f0 = f2
		goto c2
	}
	f3 = f2
	cd = int32(uint32(fV) >> (uint(fZ) % 32))
	goto cu
cw:
	k2 = base.I32_div_u_s(f8, cf)
	at = k2
	goto P
cx:
	r = E
	s = 0
	t = D
	u = C
	goto g
bZ:
	ga = em + 1
c3:
	k6 = Fn2047(m, f+28, l0)
	a = m.M
	k7 = m.ExcPending
	if k7 != 0 {
		goto a
	}
	if k6 == 0 {
		goto k
	}
	gb = ga - 1
	if 2 <= gb {
		ga = gb
		goto c3
	}
	goto O
	goto O
}
func Fn2147(m *base.Module, l0 int32) {
	a := m.M
	var b, o, i, aj, ak, al, am, an, ao, ap, aq, g, n, ar, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, p, aD, aE, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be int32
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu int32
	var bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK int32
	var bL, bM, bN, bO, bP, bQ, bR, fr, fs, ft, fu, fv, fw, fx, fy, fz int32
	var fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP int32
	var fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, q, f1, af, bS, f2 int32
	var f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, h, r, gd, bT, c, ge int32
	var gf, gg, gh, gi, gj, s, bU, gk, j3, gl, t, bV, bW, u, bX, gm int32
	var gn, v, gp, bY, gq, w, bZ, gr, x, b0, gs, j4, y, b1, z, b2 int32
	var b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, gt, ch int32
	var gu, ci, cj, ck, cl, gv, cm, gw, cn, co, cp, cq, gx, cr, gy, cs int32
	var gz, ct, cu, cv, gA, gB, cw, cx, cy, gC, cz, gD, cA, gE, gF, gG int32
	var cB, gH, cC, cD, gI, cE, gJ, cF, cG, cH, gK, cI, gL, cJ, gM, gN int32
	var cK, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2 int32
	var g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, hf, A, hg, ag int32
	var cL, hh, hi, hj, hk, hl, hm, hn, ho, j, B, hp, cM, d, hq, hr int32
	var hs, ht, C, cN, hu, j5, D, cO, hv, E, cP, cQ, hw, hx, F, hy int32
	var cR, hz, G, cS, hA, H, cT, hB, j6, I, cU, cV, J, cW, cX, cY int32
	var hC, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, hD, c9, hE, da, db int32
	var hF, dc, hG, dd, de, df, dg, dh, di, dj, hH, dk, hI, dl, hJ, dm int32
	var dn, do, hK, hL, dp, dq, dr, hM, ds, dt, hN, hO, hP, hQ, du, hR int32
	var dv, dw, hS, dx, hT, dy, hU, hV, dz, dA, dB, hW, dC, hX, dD, hY int32
	var hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, id, ie int32
	var ig, ih, ii, ij, ik, il, im, in, io, ip, iq, K, ir, ah, dE, is int32
	var it, iu, iv, iw, ix, iy, iz, k, L, iA, dF, e, iB, iC, iD, iE int32
	var N, dG, iF, j7, iG, O, dH, dI, P, dJ, iH, iI, Q, iJ, dK, iK int32
	var R, dL, iL, S, dM, iM, j8, T, dN, U, dO, dP, dQ, dR, dS, dT int32
	var dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, iN, d4, iO, d5, d6, iP int32
	var d7, d8, d9, ea, eb, ec, ed, iQ, ee, iR, ef, eg, eh, iS, ei, iT int32
	var iU, ej, ek, el, iV, em, iW, en, iX, iY, iZ, eo, i0, ep, eq, i1 int32
	var er, i2, es, i3, et, eu, ev, i4, ew, i5, i6, ex, i7, i8, i9, ja int32
	var jb, jc, jd, je, jf, jg, jh, ji, jj, jk, jl, jm, jn, jo, jp, jq int32
	var jr, js, jt, ju, jv, jw, jx, jy, V, jz, ai, ey, jA, jB, jC, jD int32
	var jE, jF, jG, jH, l, W, jI, ez, f, jJ, jK, jL, jM, X, eA, jN int32
	var j9, jO, Y, eB, eC, Z, eD, jP, jQ, aa, jR, eE, jS, ab, eF, jT int32
	var ac, eG, jU, ka, eH, eI, ad, eJ, eK, eL, eM, eN, eO, ae, eP, eQ int32
	var jV, eR, jW, eS, eT, jX, eU, jY, eV, eW, eX, eY, eZ, e0, e1, e2 int32
	var jZ, e3, e4, j0, e5, j1, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff int32
	var fg, fh, j2, fi, fj, fk, fl, fm, fn, fo, fp, fq, kb int32
	b = 0
	i = b
	ak = b
	am = b
	ao = b
	aq = b
	n = 20750448
	as = b
	au = b
	aw = b
	ay = b
	aA = b
	aC = b
	aD = b
	aF = b
	aH = b
	aJ = b
	aL = b
	aN = b
	aP = b
	aR = b
	aT = b
	aV = b
	aX = b
	aZ = b
	a1 = b
	a3 = b
	a5 = b
	a7 = b
	a9 = b
	bb = b
	bd = b
	bf = b
	bh = b
	bj = b
	bl = b
	bn = b
	bp = b
	br = b
	bt = b
	bv = b
	bx = b
	bz = b
	bB = b
	bD = b
	bF = b
	bH = b
	bJ = b
	bL = b
	bN = b
	bP = b
	bR = b
	o = i
	aj = ak
	al = am
	an = ao
	ap = aq
	g = n
	ar = as
	at = au
	av = aw
	ax = ay
	az = aA
	aB = aC
	p = aD
	aE = aF
	aG = aH
	aI = aJ
	aK = aL
	aM = aN
	aO = aP
	aQ = aR
	aS = aT
	aU = aV
	aW = aX
	aY = aZ
	a0 = a1
	a2 = a3
	a4 = a5
	a6 = a7
	a8 = a9
	ba = bb
	bc = bd
	be = bf
	bg = bh
	bi = bj
	bk = bl
	bm = bn
	bo = bp
	bq = br
	bs = bt
	bu = bv
	bw = bx
	by = bz
	bA = bB
	bC = bD
	bE = bF
	bG = bH
	bI = bJ
	bK = bL
	bM = bN
	bO = bP
	bQ = bR
	for {
		switch o {
		case 0:
			fr = *(*int32)(unsafe.Add(a, uint32(l0)+196))
			fs = *(*int32)(unsafe.Add(a, uint32(l0)+156))
			ft = *(*int32)(unsafe.Add(a, uint32(l0)+116))
			fu = *(*int32)(unsafe.Add(a, uint32(l0)+76))
			fv = *(*int32)(unsafe.Add(a, uint32(l0)+36))
			fw = *(*int32)(unsafe.Add(a, uint32(l0)+188))
			fx = *(*int32)(unsafe.Add(a, uint32(l0)+108))
			fy = *(*int32)(unsafe.Add(a, uint32(l0)+68))
			fz = *(*int32)(unsafe.Add(a, uint32(l0)+28))
			fA = *(*int32)(unsafe.Add(a, uint32(l0)+168))
			fB = *(*int32)(unsafe.Add(a, uint32(l0)+128))
			fC = *(*int32)(unsafe.Add(a, uint32(l0)+88))
			fD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			fE = *(*int32)(unsafe.Add(a, uint32(l0)+176))
			fF = *(*int32)(unsafe.Add(a, uint32(l0)+136))
			fG = *(*int32)(unsafe.Add(a, uint32(l0)+96))
			fH = *(*int32)(unsafe.Add(a, uint32(l0)+56))
			fI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
			fJ = *(*int32)(unsafe.Add(a, uint32(l0)+148))
			fK = *(*int32)(unsafe.Add(a, uint32(l0)+164))
			fL = *(*int32)(unsafe.Add(a, uint32(l0)+124))
			fM = *(*int32)(unsafe.Add(a, uint32(l0)+84))
			fN = *(*int32)(unsafe.Add(a, uint32(l0)+44))
			fO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			fP = *(*int32)(unsafe.Add(a, uint32(l0)+184))
			fQ = *(*int32)(unsafe.Add(a, uint32(l0)+144))
			fR = *(*int32)(unsafe.Add(a, uint32(l0)+104))
			fS = *(*int32)(unsafe.Add(a, uint32(l0)+64))
			fT = *(*int32)(unsafe.Add(a, uint32(l0)+24))
			fU = fP ^ (fQ ^ (fR ^ (fS ^ fT)))
			fV = *(*int32)(unsafe.Add(a, uint32(l0)+172))
			fW = *(*int32)(unsafe.Add(a, uint32(l0)+132))
			fX = *(*int32)(unsafe.Add(a, uint32(l0)+92))
			fY = *(*int32)(unsafe.Add(a, uint32(l0)+52))
			fZ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			f0 = fV ^ (fW ^ (fX ^ (fY ^ fZ)))
			q = fU ^ f0
			f1 = *(*int32)(unsafe.Add(a, uint32(l0)+100))
			af = 22
			bS = base.I32_rotl(q^f1, af)
			f2 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
			f3 = *(*int32)(unsafe.Add(a, uint32(l0)+120))
			f4 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
			f5 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
			f6 = *(*int32)(unsafe.Add(a, uint32(l0)))
			f7 = f2 ^ (f3 ^ (f4 ^ (f5 ^ f6)))
			f8 = *(*int32)(unsafe.Add(a, uint32(l0)+180))
			f9 = *(*int32)(unsafe.Add(a, uint32(l0)+140))
			ga = *(*int32)(unsafe.Add(a, uint32(l0)+60))
			gb = *(*int32)(unsafe.Add(a, uint32(l0)+20))
			gc = f8 ^ (f9 ^ (ga ^ gb ^ f1))
			h = 1
			r = f7 ^ base.I32_rotl(gc, h)
			gd = *(*int32)(unsafe.Add(a, uint32(l0)+48))
			bT = base.I32_rotl(r^gd, af)
			c = -1
			ge = *(*int32)(unsafe.Add(a, uint32(l0)+192))
			gf = *(*int32)(unsafe.Add(a, uint32(l0)+152))
			gg = *(*int32)(unsafe.Add(a, uint32(l0)+112))
			gh = *(*int32)(unsafe.Add(a, uint32(l0)+72))
			gi = *(*int32)(unsafe.Add(a, uint32(l0)+32))
			gj = ge ^ (gf ^ (gg ^ (gh ^ gi)))
			s = gj ^ base.I32_rotl(f0, h)
			bU = f6 ^ s
			gk = bS&(bT^c) ^ bU
			*(*int32)(unsafe.Add(a, uint32(l0))) = gk
			j3 = *(*int32)(unsafe.Add(a, uint32(g)))
			gl = fK ^ (fL ^ (fM ^ (fO ^ fN)))
			t = fU ^ base.I32_rotl(gl, h)
			bV = 7
			bW = base.I32_rotl(ge^t, bV)
			*(*int32)(unsafe.Add(a, uint32(l0)+192)) = bW ^ bT&(bU^c)
			u = gc ^ gj
			bX = base.I32_rotl(fJ^u, int32(11))
			*(*int32)(unsafe.Add(a, uint32(l0)+148)) = bU&(bW^c) ^ bX
			*(*int32)(unsafe.Add(a, uint32(l0)+100)) = bW&(bX^c) ^ bS
			*(*int32)(unsafe.Add(a, uint32(l0)+48)) = bX&(bS^c) ^ bT
			gm = fA ^ (fB ^ (fC ^ (fD ^ gd)))
			gn = fw ^ (fJ ^ (fx ^ (fz ^ fy)))
			v = gm ^ base.I32_rotl(gn, h)
			gp = 21
			bY = base.I32_rotl(fG^v, gp)
			gq = fE ^ (fF ^ (fG ^ (fI ^ fH)))
			w = gl ^ gq
			bZ = base.I32_rotl(fY^w, af)
			gr = fr ^ (fs ^ (ft ^ (fu ^ fv)))
			x = gm ^ gr
			b0 = fO ^ x
			gs = bY&(bZ^c) ^ b0
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gs
			*(*int32)(unsafe.Add(a, uint32(l0))) = gk ^ j3
			j4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
			y = gn ^ f7
			b1 = base.I32_rotl(fr^y, bV)
			*(*int32)(unsafe.Add(a, uint32(l0)+196)) = b1 ^ bZ&(b0^c)
			z = gq ^ base.I32_rotl(gr, h)
			b2 = 10
			b3 = base.I32_rotl(fQ^z, b2)
			*(*int32)(unsafe.Add(a, uint32(l0)+144)) = b3 ^ b0&(b1^c)
			*(*int32)(unsafe.Add(a, uint32(l0)+96)) = b1&(b3^c) ^ bY
			*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b3&(bY^c) ^ bZ
			b4 = base.I32_rotl(x^fM, int32(2))
			b5 = 31
			b6 = base.I32_rotl(q^f8, b5)
			b7 = base.I32_rotl(w^fW, int32(23))
			*(*int32)(unsafe.Add(a, uint32(l0)+180)) = b4 ^ b6&(b7^c)
			b8 = base.I32_rotl(t^gh, b2)
			*(*int32)(unsafe.Add(a, uint32(l0)+132)) = b8 ^ b7&(b4^c)
			b9 = 14
			ca = base.I32_rotl(z^fT, b9)
			*(*int32)(unsafe.Add(a, uint32(l0)+84)) = b4&(b8^c) ^ ca
			cb = base.I32_rotl(s^f4, h)
			cc = base.I32_rotl(v^fE, int32(30))
			cd = base.I32_rotl(r^fB, af)
			*(*int32)(unsafe.Add(a, uint32(l0)+176)) = cb ^ cc&(cd^c)
			ce = base.I32_rotl(y^fu, b2)
			*(*int32)(unsafe.Add(a, uint32(l0)+128)) = ce ^ cd&(cb^c)
			cf = base.I32_rotl(u^fz, b9)
			*(*int32)(unsafe.Add(a, uint32(l0)+80)) = cf ^ cb&(ce^c)
			*(*int32)(unsafe.Add(a, uint32(l0)+72)) = b8&(ca^c) ^ b6
			*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ca&(b6^c) ^ b7
			cg = base.I32_rotl(w^fZ, h)
			gt = 13
			ch = base.I32_rotl(u^fx, gt)
			gu = 3
			ci = base.I32_rotl(v^fH, gu)
			*(*int32)(unsafe.Add(a, uint32(l0)+160)) = cg ^ ch&(ci^c)
			*(*int32)(unsafe.Add(a, uint32(l0)+76)) = cc ^ ce&(cf^c)
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = cf&(cc^c) ^ cd
			cj = r ^ fD
			ck = base.I32_rotl(z^fR, int32(12))
			cl = base.I32_rotl(q^ga, gu)
			*(*int32)(unsafe.Add(a, uint32(l0)+164)) = cj ^ ck&(cl^c)
			gv = 9
			cm = base.I32_rotl(s^f2, gv)
			*(*int32)(unsafe.Add(a, uint32(l0)+152)) = cm ^ ci&(cg^c)
			gw = 4
			cn = base.I32_rotl(t^gf, gw)
			*(*int32)(unsafe.Add(a, uint32(l0)+108)) = cn ^ cg&(cm^c)
			*(*int32)(unsafe.Add(a, uint32(l0)+56)) = cm&(cn^c) ^ ch
			*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cn&(ch^c) ^ ci
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j4 ^ gs
			co = base.I32_rotl(x^fK, gv)
			*(*int32)(unsafe.Add(a, uint32(l0)+156)) = co ^ cl&(cj^c)
			cp = base.I32_rotl(y^fs, gw)
			*(*int32)(unsafe.Add(a, uint32(l0)+104)) = cp ^ cj&(co^c)
			*(*int32)(unsafe.Add(a, uint32(l0)+60)) = co&(cp^c) ^ ck
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cl ^ cp&(ck^c)
			cq = base.I32_rotl(y^fv, b9)
			gx = 5
			cr = base.I32_rotl(r^fC, gx)
			gy = 18
			cs = base.I32_rotl(s^f5, gy)
			*(*int32)(unsafe.Add(a, uint32(l0)+40)) = cq ^ cr&(cs^c)
			gz = 8
			ct = base.I32_rotl(q^f9, gz)
			*(*int32)(unsafe.Add(a, uint32(l0)+88)) = ct&(cr^c) ^ cs
			cu = 28
			cv = base.I32_rotl(z^fP, cu)
			*(*int32)(unsafe.Add(a, uint32(l0)+140)) = cv&(ct^c) ^ cr
			gA = ct ^ cq&(cv^c)
			*(*int32)(unsafe.Add(a, uint32(l0)+184)) = gA
			gB = cv ^ cs&(cq^c)
			*(*int32)(unsafe.Add(a, uint32(l0)+36)) = gB
			cw = base.I32_rotl(t^gi, gt)
			cx = base.I32_rotl(w^fX, gx)
			cy = base.I32_rotl(x^fN, gy)
			gC = cw ^ cx&(cy^c)
			*(*int32)(unsafe.Add(a, uint32(l0)+44)) = gC
			cz = base.I32_rotl(v^fF, bV)
			gD = cz&(cx^c) ^ cy
			*(*int32)(unsafe.Add(a, uint32(l0)+92)) = gD
			cA = base.I32_rotl(u^fw, cu)
			gE = cA&(cz^c) ^ cx
			*(*int32)(unsafe.Add(a, uint32(l0)+136)) = gE
			gF = cw&(cA^c) ^ cz
			*(*int32)(unsafe.Add(a, uint32(l0)+188)) = gF
			gG = cy&(cw^c) ^ cA
			*(*int32)(unsafe.Add(a, uint32(l0)+32)) = gG
			cB = base.I32_rotl(v^fI, b5)
			gH = 20
			cC = base.I32_rotl(y^ft, gH)
			cD = base.I32_rotl(u^fy, cu)
			gI = cB ^ cC&(cD^c)
			*(*int32)(unsafe.Add(a, uint32(l0)+124)) = gI
			cE = base.I32_rotl(x^fL, gp)
			gJ = cE&(cC^c) ^ cD
			*(*int32)(unsafe.Add(a, uint32(l0)+168)) = gJ
			cF = base.I32_rotl(z^fS, int32(27))
			cG = base.I32_rotl(s^f3, gH)
			cH = base.I32_rotl(t^gg, int32(19))
			gK = cF ^ cG&(cH^c)
			*(*int32)(unsafe.Add(a, uint32(l0)+172)) = gK
			cI = base.I32_rotl(q^gb, b5)
			gL = cI ^ cH&(cF^c)
			*(*int32)(unsafe.Add(a, uint32(l0)+120)) = gL
			cJ = base.I32_rotl(r^fA, h)
			gM = cJ ^ cD&(cB^c)
			*(*int32)(unsafe.Add(a, uint32(l0)+116)) = gM
			*(*int32)(unsafe.Add(a, uint32(l0)+68)) = cB&(cJ^c) ^ cE
			gN = cC ^ cJ&(cE^c)
			*(*int32)(unsafe.Add(a, uint32(l0)+16)) = gN
			cK = base.I32_rotl(w^fV, h)
			gO = cK ^ cF&(cI^c)
			*(*int32)(unsafe.Add(a, uint32(l0)+112)) = gO
			gP = cI&(cK^c) ^ cG
			*(*int32)(unsafe.Add(a, uint32(l0)+64)) = gP
			gQ = cH ^ cK&(cG^c)
			*(*int32)(unsafe.Add(a, uint32(l0)+20)) = gQ
			i = h
			n = g + gz
			as = gO
			au = gN
			aH = gG
			aJ = gB
			aR = gE
			aT = gL
			a7 = gD
			a9 = gK
			bb = gI
			bd = gC
			bf = gP
			bp = gM
			br = gJ
			bt = gQ
			bv = gF
			bx = gA
			o = i
			g = n
			ar = as
			at = au
			aG = aH
			aI = aJ
			aQ = aR
			aS = aT
			a6 = a7
			a8 = a9
			ba = bb
			bc = bd
			be = bf
			bo = bp
			bq = br
			bs = bt
			bu = bv
			bw = bx
			continue
		case 1:
			gR = *(*int32)(unsafe.Add(a, uint32(l0)+156))
			gS = *(*int32)(unsafe.Add(a, uint32(l0)+76))
			gT = *(*int32)(unsafe.Add(a, uint32(l0)+196))
			gU = *(*int32)(unsafe.Add(a, uint32(l0)+104))
			gV = *(*int32)(unsafe.Add(a, uint32(l0)+28))
			gW = *(*int32)(unsafe.Add(a, uint32(l0)+144))
			gX = *(*int32)(unsafe.Add(a, uint32(l0)+88))
			gY = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			gZ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
			g0 = *(*int32)(unsafe.Add(a, uint32(l0)+140))
			g1 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
			g2 = *(*int32)(unsafe.Add(a, uint32(l0)+180))
			g3 = *(*int32)(unsafe.Add(a, uint32(l0)+100))
			g4 = *(*int32)(unsafe.Add(a, uint32(l0)+164))
			g5 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
			g6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			g7 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
			g8 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
			g9 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
			ha = *(*int32)(unsafe.Add(a, uint32(l0)+148))
			hb = g7 ^ (g8 ^ (g9 ^ ha) ^ bw)
			hc = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			hd = *(*int32)(unsafe.Add(a, uint32(l0)+128))
			he = *(*int32)(unsafe.Add(a, uint32(l0)+52))
			hf = hc ^ (hd ^ he) ^ a6 ^ a8
			A = hb ^ hf
			hg = *(*int32)(unsafe.Add(a, uint32(l0)+60))
			ag = 22
			cL = base.I32_rotl(A^hg, ag)
			hh = *(*int32)(unsafe.Add(a, uint32(l0)+40))
			hi = *(*int32)(unsafe.Add(a, uint32(l0)+160))
			hj = *(*int32)(unsafe.Add(a, uint32(l0)+84))
			hk = *(*int32)(unsafe.Add(a, uint32(l0)))
			hl = hh ^ (hi ^ (hj ^ hk)) ^ ba
			hm = *(*int32)(unsafe.Add(a, uint32(l0)+176))
			hn = *(*int32)(unsafe.Add(a, uint32(l0)+96))
			ho = hm ^ hn ^ hg ^ aQ ^ bs
			j = 1
			B = hl ^ base.I32_rotl(ho, j)
			hp = *(*int32)(unsafe.Add(a, uint32(l0)+132))
			cM = base.I32_rotl(B^hp, ag)
			d = -1
			hq = *(*int32)(unsafe.Add(a, uint32(l0)+152))
			hr = *(*int32)(unsafe.Add(a, uint32(l0)+72))
			hs = *(*int32)(unsafe.Add(a, uint32(l0)+192))
			ht = hq ^ (hr ^ hs) ^ aI ^ bo
			C = ht ^ base.I32_rotl(hf, j)
			cN = hk ^ C
			hu = cL&(cM^d) ^ cN
			*(*int32)(unsafe.Add(a, uint32(l0))) = hu
			j5 = *(*int32)(unsafe.Add(a, uint32(g)))
			D = ho ^ ht
			cO = base.I32_rotl(bu^D, int32(11))
			*(*int32)(unsafe.Add(a, uint32(l0)+132)) = cO&(cL^d) ^ cM
			hv = g4 ^ (g6 ^ g5) ^ bc ^ aS
			E = hb ^ base.I32_rotl(hv, j)
			cP = 7
			cQ = base.I32_rotl(E^bo, cP)
			*(*int32)(unsafe.Add(a, uint32(l0)+188)) = cN&(cQ^d) ^ cO
			*(*int32)(unsafe.Add(a, uint32(l0)+60)) = cQ&(cO^d) ^ cL
			*(*int32)(unsafe.Add(a, uint32(l0)+116)) = cQ ^ cM&(cN^d)
			hw = gX ^ (gY ^ (hp ^ gZ)) ^ bq
			hx = gU ^ (gW ^ gV) ^ bu ^ be
			F = hw ^ base.I32_rotl(hx, j)
			hy = 21
			cR = base.I32_rotl(g1^F, hy)
			hz = g0 ^ (g1 ^ (g2 ^ g3)) ^ at
			G = hv ^ hz
			cS = base.I32_rotl(hd^G, ag)
			hA = gR ^ (gS ^ gT) ^ aG ^ ar
			H = hw ^ hA
			cT = g6 ^ H
			hB = cR&(cS^d) ^ cT
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = hB
			*(*int32)(unsafe.Add(a, uint32(l0))) = hu ^ j5
			j6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
			I = hz ^ base.I32_rotl(hA, j)
			cU = 10
			cV = base.I32_rotl(bw^I, cU)
			*(*int32)(unsafe.Add(a, uint32(l0)+128)) = cV&(cR^d) ^ cS
			J = hl ^ hx
			cW = base.I32_rotl(J^ar, cP)
			*(*int32)(unsafe.Add(a, uint32(l0)+184)) = cV ^ cT&(cW^d)
			*(*int32)(unsafe.Add(a, uint32(l0)+56)) = cW&(cV^d) ^ cR
			cX = 14
			cY = base.I32_rotl(I^ha, cX)
			hC = 2
			cZ = base.I32_rotl(H^g4, hC)
			c0 = base.I32_rotl(E^hr, cU)
			*(*int32)(unsafe.Add(a, uint32(l0)+164)) = cY ^ cZ&(c0^d)
			*(*int32)(unsafe.Add(a, uint32(l0)+112)) = cW ^ cS&(cT^d)
			c1 = base.I32_rotl(G^a6, int32(23))
			*(*int32)(unsafe.Add(a, uint32(l0)+92)) = c0 ^ c1&(cZ^d)
			c2 = 31
			c3 = base.I32_rotl(A^bs, c2)
			*(*int32)(unsafe.Add(a, uint32(l0)+148)) = cY&(c3^d) ^ c1
			*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c3&(c1^d) ^ cZ
			c4 = base.I32_rotl(D^gW, cX)
			c5 = base.I32_rotl(C^hi, j)
			c6 = base.I32_rotl(J^gS, cU)
			*(*int32)(unsafe.Add(a, uint32(l0)+160)) = c4 ^ c5&(c6^d)
			*(*int32)(unsafe.Add(a, uint32(l0)+72)) = c0&(cY^d) ^ c3
			c7 = base.I32_rotl(B^gX, ag)
			*(*int32)(unsafe.Add(a, uint32(l0)+88)) = c6 ^ c7&(c5^d)
			c8 = base.I32_rotl(F^at, int32(30))
			*(*int32)(unsafe.Add(a, uint32(l0)+144)) = c4&(c8^d) ^ c7
			*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c8&(c7^d) ^ c5
			hD = 13
			c9 = base.I32_rotl(D^gU, hD)
			hE = 3
			da = base.I32_rotl(F^g2, hE)
			db = base.I32_rotl(G^he, j)
			*(*int32)(unsafe.Add(a, uint32(l0)+124)) = c9&(da^d) ^ db
			*(*int32)(unsafe.Add(a, uint32(l0)+76)) = c8 ^ c6&(c4^d)
			hF = 9
			dc = base.I32_rotl(C^ba, hF)
			hG = 4
			dd = base.I32_rotl(E^aI, hG)
			*(*int32)(unsafe.Add(a, uint32(l0)+180)) = dc&(dd^d) ^ c9
			*(*int32)(unsafe.Add(a, uint32(l0)+52)) = dd&(c9^d) ^ da
			*(*int32)(unsafe.Add(a, uint32(l0)+104)) = dd ^ db&(dc^d)
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j6 ^ hB
			de = B ^ gZ
			df = base.I32_rotl(I^g8, int32(12))
			dg = base.I32_rotl(A^hm, hE)
			*(*int32)(unsafe.Add(a, uint32(l0)+120)) = de ^ df&(dg^d)
			*(*int32)(unsafe.Add(a, uint32(l0)+36)) = da&(db^d) ^ dc
			dh = base.I32_rotl(J^aG, hG)
			*(*int32)(unsafe.Add(a, uint32(l0)+48)) = dg ^ dh&(df^d)
			di = base.I32_rotl(H^aS, hF)
			*(*int32)(unsafe.Add(a, uint32(l0)+176)) = di&(dh^d) ^ df
			*(*int32)(unsafe.Add(a, uint32(l0)+108)) = dh ^ de&(di^d)
			dj = base.I32_rotl(J^gT, cX)
			hH = 5
			dk = base.I32_rotl(B^gY, hH)
			hI = 18
			dl = base.I32_rotl(C^hj, hI)
			*(*int32)(unsafe.Add(a, uint32(l0)+84)) = dj ^ dk&(dl^d)
			*(*int32)(unsafe.Add(a, uint32(l0)+32)) = dg&(de^d) ^ di
			hJ = 8
			dm = base.I32_rotl(A^aQ, hJ)
			*(*int32)(unsafe.Add(a, uint32(l0)+12)) = dm&(dk^d) ^ dl
			dn = 28
			do = base.I32_rotl(I^g7, dn)
			*(*int32)(unsafe.Add(a, uint32(l0)+136)) = do&(dm^d) ^ dk
			hK = dm ^ dj&(do^d)
			*(*int32)(unsafe.Add(a, uint32(l0)+68)) = hK
			hL = do ^ dl&(dj^d)
			*(*int32)(unsafe.Add(a, uint32(l0)+196)) = hL
			dp = base.I32_rotl(G^hc, hH)
			dq = base.I32_rotl(D^be, dn)
			dr = base.I32_rotl(F^g0, cP)
			hM = dp ^ dq&(dr^d)
			*(*int32)(unsafe.Add(a, uint32(l0)+140)) = hM
			ds = base.I32_rotl(E^hs, hD)
			dt = base.I32_rotl(H^g5, hI)
			hN = ds ^ dp&(dt^d)
			*(*int32)(unsafe.Add(a, uint32(l0)+80)) = hN
			hO = dr&(dp^d) ^ dt
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = hO
			hP = ds&(dq^d) ^ dr
			*(*int32)(unsafe.Add(a, uint32(l0)+64)) = hP
			hQ = dt&(ds^d) ^ dq
			*(*int32)(unsafe.Add(a, uint32(l0)+192)) = hQ
			du = base.I32_rotl(F^g3, c2)
			hR = 20
			dv = base.I32_rotl(J^gR, hR)
			dw = base.I32_rotl(D^gV, dn)
			hS = du ^ dv&(dw^d)
			*(*int32)(unsafe.Add(a, uint32(l0)+44)) = hS
			dx = base.I32_rotl(H^bc, hy)
			hT = dx&(dv^d) ^ dw
			*(*int32)(unsafe.Add(a, uint32(l0)+168)) = hT
			dy = base.I32_rotl(B^bq, j)
			hU = dv ^ dy&(dx^d)
			*(*int32)(unsafe.Add(a, uint32(l0)+100)) = hU
			hV = dw&(du^d) ^ dy
			*(*int32)(unsafe.Add(a, uint32(l0)+156)) = hV
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = du&(dy^d) ^ dx
			dz = base.I32_rotl(I^g9, int32(27))
			dA = base.I32_rotl(C^hh, hR)
			dB = base.I32_rotl(E^hq, int32(19))
			hW = dz ^ dA&(dB^d)
			*(*int32)(unsafe.Add(a, uint32(l0)+172)) = hW
			dC = base.I32_rotl(A^hn, c2)
			hX = dC ^ dB&(dz^d)
			*(*int32)(unsafe.Add(a, uint32(l0)+40)) = hX
			dD = base.I32_rotl(G^a8, j)
			hY = dB ^ dD&(dA^d)
			*(*int32)(unsafe.Add(a, uint32(l0)+96)) = hY
			hZ = dz&(dC^d) ^ dD
			*(*int32)(unsafe.Add(a, uint32(l0)+152)) = hZ
			h0 = dC&(dD^d) ^ dA
			*(*int32)(unsafe.Add(a, uint32(l0)+24)) = h0
			i = hC
			ak = hO
			am = hT
			n = g + hJ
			aw = hL
			ay = hV
			aF = h0
			aN = hK
			aV = hQ
			aX = hN
			bh = hU
			bj = hM
			bl = hS
			bz = hZ
			bB = hW
			bD = hY
			bF = hX
			bH = hP
			o = i
			aj = ak
			al = am
			g = n
			av = aw
			ax = ay
			aE = aF
			aM = aN
			aU = aV
			aW = aX
			bg = bh
			bi = bj
			bk = bl
			by = bz
			bA = bB
			bC = bD
			bE = bF
			bG = bH
			continue
		case 2:
			h1 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
			h2 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
			h3 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
			h4 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
			h5 = *(*int32)(unsafe.Add(a, uint32(l0)+144))
			h6 = *(*int32)(unsafe.Add(a, uint32(l0)+184))
			h7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			h8 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
			h9 = *(*int32)(unsafe.Add(a, uint32(l0)+132))
			ia = *(*int32)(unsafe.Add(a, uint32(l0)+136))
			ib = *(*int32)(unsafe.Add(a, uint32(l0)+180))
			ic = *(*int32)(unsafe.Add(a, uint32(l0)+20))
			id = *(*int32)(unsafe.Add(a, uint32(l0)+60))
			ie = *(*int32)(unsafe.Add(a, uint32(l0)+120))
			ig = *(*int32)(unsafe.Add(a, uint32(l0)+160))
			ih = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			ii = *(*int32)(unsafe.Add(a, uint32(l0)+28))
			ij = *(*int32)(unsafe.Add(a, uint32(l0)+104))
			ik = *(*int32)(unsafe.Add(a, uint32(l0)+148))
			il = *(*int32)(unsafe.Add(a, uint32(l0)+188))
			im = ii ^ (ij ^ (ik ^ il) ^ aM)
			in = *(*int32)(unsafe.Add(a, uint32(l0)+48))
			io = *(*int32)(unsafe.Add(a, uint32(l0)+88))
			ip = *(*int32)(unsafe.Add(a, uint32(l0)+128))
			iq = in ^ (io ^ ip) ^ aj ^ bA
			K = im ^ iq
			ir = *(*int32)(unsafe.Add(a, uint32(l0)+176))
			ah = 22
			dE = base.I32_rotl(K^ir, ah)
			is = *(*int32)(unsafe.Add(a, uint32(l0)+84))
			it = *(*int32)(unsafe.Add(a, uint32(l0)+124))
			iu = *(*int32)(unsafe.Add(a, uint32(l0)+164))
			iv = *(*int32)(unsafe.Add(a, uint32(l0)))
			iw = is ^ (it ^ (iu ^ iv)) ^ bk
			ix = *(*int32)(unsafe.Add(a, uint32(l0)+16))
			iy = *(*int32)(unsafe.Add(a, uint32(l0)+56))
			iz = ix ^ iy ^ ir ^ bi ^ bC
			k = 1
			L = iw ^ base.I32_rotl(iz, k)
			iA = *(*int32)(unsafe.Add(a, uint32(l0)+92))
			dF = base.I32_rotl(L^iA, ah)
			e = -1
			iB = *(*int32)(unsafe.Add(a, uint32(l0)+36))
			iC = *(*int32)(unsafe.Add(a, uint32(l0)+72))
			iD = *(*int32)(unsafe.Add(a, uint32(l0)+116))
			iE = iB ^ (iC ^ iD) ^ av ^ ax
			N = iE ^ base.I32_rotl(iq, k)
			dG = iv ^ N
			iF = dE&(dF^e) ^ dG
			*(*int32)(unsafe.Add(a, uint32(l0))) = iF
			j7 = *(*int32)(unsafe.Add(a, uint32(g)))
			iG = ie ^ (ih ^ ig) ^ aW ^ bE
			O = im ^ base.I32_rotl(iG, k)
			dH = 7
			dI = base.I32_rotl(O^ax, dH)
			P = iE ^ iz
			dJ = base.I32_rotl(bG^P, int32(11))
			*(*int32)(unsafe.Add(a, uint32(l0)+176)) = dI&(dJ^e) ^ dE
			*(*int32)(unsafe.Add(a, uint32(l0)+92)) = dJ&(dE^e) ^ dF
			*(*int32)(unsafe.Add(a, uint32(l0)+156)) = dI ^ dF&(dG^e)
			*(*int32)(unsafe.Add(a, uint32(l0)+64)) = dG&(dI^e) ^ dJ
			iH = h7 ^ (h8 ^ (iA ^ h9)) ^ al
			iI = h4 ^ (h6 ^ h5) ^ bG ^ aE
			Q = iH ^ base.I32_rotl(iI, k)
			iJ = 21
			dK = base.I32_rotl(ib^Q, iJ)
			iK = ia ^ (ib ^ (ic ^ id)) ^ bg
			R = iG ^ iK
			dL = base.I32_rotl(io^R, ah)
			iL = h1 ^ (h2 ^ h3) ^ aU ^ by
			S = iH ^ iL
			dM = ih ^ S
			iM = dK&(dL^e) ^ dM
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = iM
			*(*int32)(unsafe.Add(a, uint32(l0))) = iF ^ j7
			j8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
			T = iI ^ iw
			dN = base.I32_rotl(T^by, dH)
			U = iK ^ base.I32_rotl(iL, k)
			dO = 10
			dP = base.I32_rotl(aM^U, dO)
			*(*int32)(unsafe.Add(a, uint32(l0)+180)) = dN&(dP^e) ^ dK
			*(*int32)(unsafe.Add(a, uint32(l0)+88)) = dP&(dK^e) ^ dL
			*(*int32)(unsafe.Add(a, uint32(l0)+152)) = dN ^ dL&(dM^e)
			*(*int32)(unsafe.Add(a, uint32(l0)+68)) = dP ^ dM&(dN^e)
			dQ = 14
			dR = base.I32_rotl(U^il, dQ)
			dS = base.I32_rotl(S^ie, int32(2))
			dT = base.I32_rotl(O^iC, dO)
			*(*int32)(unsafe.Add(a, uint32(l0)+120)) = dR ^ dS&(dT^e)
			dU = base.I32_rotl(R^aj, int32(23))
			dV = 31
			dW = base.I32_rotl(K^bC, dV)
			*(*int32)(unsafe.Add(a, uint32(l0)+188)) = dU ^ dR&(dW^e)
			*(*int32)(unsafe.Add(a, uint32(l0)+96)) = dW&(dU^e) ^ dS
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dT ^ dU&(dS^e)
			dX = base.I32_rotl(P^h6, dQ)
			dY = base.I32_rotl(N^it, k)
			dZ = base.I32_rotl(T^h2, dO)
			*(*int32)(unsafe.Add(a, uint32(l0)+124)) = dX ^ dY&(dZ^e)
			*(*int32)(unsafe.Add(a, uint32(l0)+72)) = dT&(dR^e) ^ dW
			d0 = base.I32_rotl(h7^L, ah)
			d1 = base.I32_rotl(Q^bg, int32(30))
			*(*int32)(unsafe.Add(a, uint32(l0)+184)) = d0 ^ dX&(d1^e)
			*(*int32)(unsafe.Add(a, uint32(l0)+100)) = d1&(d0^e) ^ dY
			*(*int32)(unsafe.Add(a, uint32(l0)+12)) = dZ ^ d0&(dY^e)
			*(*int32)(unsafe.Add(a, uint32(l0)+76)) = d1 ^ dZ&(dX^e)
			d2 = 3
			d3 = base.I32_rotl(Q^ic, d2)
			iN = 4
			d4 = base.I32_rotl(O^av, iN)
			iO = 13
			d5 = base.I32_rotl(P^h4, iO)
			*(*int32)(unsafe.Add(a, uint32(l0)+128)) = d3 ^ d4&(d5^e)
			d6 = base.I32_rotl(R^ip, k)
			*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d6 ^ d5&(d3^e)
			iP = 9
			d7 = base.I32_rotl(N^bk, iP)
			*(*int32)(unsafe.Add(a, uint32(l0)+196)) = d3&(d6^e) ^ d7
			*(*int32)(unsafe.Add(a, uint32(l0)+108)) = d4 ^ d6&(d7^e)
			*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d7&(d4^e) ^ d5
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j8 ^ iM
			d8 = base.I32_rotl(K^ix, d2)
			d9 = base.I32_rotl(T^aU, iN)
			ea = base.I32_rotl(U^ij, int32(12))
			*(*int32)(unsafe.Add(a, uint32(l0)+132)) = d8 ^ d9&(ea^e)
			eb = L ^ h9
			*(*int32)(unsafe.Add(a, uint32(l0)+40)) = eb ^ ea&(d8^e)
			ec = base.I32_rotl(S^bE, iP)
			*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ec&(d9^e) ^ ea
			*(*int32)(unsafe.Add(a, uint32(l0)+104)) = d9 ^ eb&(ec^e)
			*(*int32)(unsafe.Add(a, uint32(l0)+192)) = d8&(eb^e) ^ ec
			ed = base.I32_rotl(T^h3, dQ)
			iQ = 5
			ee = base.I32_rotl(L^h8, iQ)
			iR = 18
			ef = base.I32_rotl(N^iu, iR)
			*(*int32)(unsafe.Add(a, uint32(l0)+164)) = ed ^ ee&(ef^e)
			eg = 28
			eh = base.I32_rotl(U^ii, eg)
			iS = 8
			ei = base.I32_rotl(K^bi, iS)
			*(*int32)(unsafe.Add(a, uint32(l0)+140)) = eh&(ei^e) ^ ee
			*(*int32)(unsafe.Add(a, uint32(l0)+52)) = ei&(ee^e) ^ ef
			iT = ei ^ ed&(eh^e)
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = iT
			iU = eh ^ ef&(ed^e)
			*(*int32)(unsafe.Add(a, uint32(l0)+112)) = iU
			ej = base.I32_rotl(O^iD, iO)
			ek = base.I32_rotl(R^in, iQ)
			el = base.I32_rotl(S^ig, iR)
			iV = ej ^ ek&(el^e)
			*(*int32)(unsafe.Add(a, uint32(l0)+160)) = iV
			em = base.I32_rotl(Q^ia, dH)
			iW = em&(ek^e) ^ el
			*(*int32)(unsafe.Add(a, uint32(l0)+48)) = iW
			en = base.I32_rotl(P^aE, eg)
			iX = en&(em^e) ^ ek
			*(*int32)(unsafe.Add(a, uint32(l0)+136)) = iX
			iY = ej&(en^e) ^ em
			*(*int32)(unsafe.Add(a, uint32(l0)+24)) = iY
			iZ = el&(ej^e) ^ en
			*(*int32)(unsafe.Add(a, uint32(l0)+116)) = iZ
			eo = base.I32_rotl(Q^id, dV)
			i0 = 20
			ep = base.I32_rotl(T^h1, i0)
			eq = base.I32_rotl(P^h5, eg)
			i1 = eo ^ ep&(eq^e)
			*(*int32)(unsafe.Add(a, uint32(l0)+80)) = i1
			er = base.I32_rotl(S^aW, iJ)
			i2 = er&(ep^e) ^ eq
			*(*int32)(unsafe.Add(a, uint32(l0)+168)) = i2
			es = base.I32_rotl(al^L, k)
			i3 = ep ^ es&(er^e)
			*(*int32)(unsafe.Add(a, uint32(l0)+60)) = i3
			*(*int32)(unsafe.Add(a, uint32(l0)+144)) = eo&(es^e) ^ er
			et = base.I32_rotl(ik^U, int32(27))
			eu = base.I32_rotl(N^is, i0)
			ev = base.I32_rotl(O^iB, int32(19))
			i4 = et ^ eu&(ev^e)
			*(*int32)(unsafe.Add(a, uint32(l0)+172)) = i4
			ew = base.I32_rotl(K^iy, dV)
			i5 = ew ^ ev&(et^e)
			*(*int32)(unsafe.Add(a, uint32(l0)+84)) = i5
			i6 = eq&(eo^e) ^ es
			*(*int32)(unsafe.Add(a, uint32(l0)+32)) = i6
			ex = base.I32_rotl(R^bA, k)
			i7 = ew&(ex^e) ^ eu
			*(*int32)(unsafe.Add(a, uint32(l0)+148)) = i7
			i8 = ev ^ ex&(eu^e)
			*(*int32)(unsafe.Add(a, uint32(l0)+56)) = i8
			i9 = et&(ew^e) ^ ex
			*(*int32)(unsafe.Add(a, uint32(l0)+36)) = i9
			i = d2
			ao = iW
			aq = i9
			aA = iU
			aC = iZ
			aD = g + iS
			aL = iY
			aP = i7
			aZ = i6
			a1 = i3
			a3 = iV
			a5 = iT
			bn = i2
			bJ = i4
			bL = iX
			bN = i8
			bP = i1
			bR = i5
			o = i
			an = ao
			ap = aq
			az = aA
			aB = aC
			p = aD
			aK = aL
			aO = aP
			aY = aZ
			a0 = a1
			a2 = a3
			a4 = a5
			bm = bn
			bI = bJ
			bK = bL
			bM = bN
			bO = bP
			bQ = bR
			continue
		default:
		}
		ja = *(*int32)(unsafe.Add(a, uint32(l0)+192))
		jb = *(*int32)(unsafe.Add(a, uint32(l0)+76))
		jc = *(*int32)(unsafe.Add(a, uint32(l0)+152))
		jd = *(*int32)(unsafe.Add(a, uint32(l0)+104))
		je = *(*int32)(unsafe.Add(a, uint32(l0)+184))
		jf = *(*int32)(unsafe.Add(a, uint32(l0)+68))
		jg = *(*int32)(unsafe.Add(a, uint32(l0)+52))
		jh = *(*int32)(unsafe.Add(a, uint32(l0)+128))
		ji = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		jj = *(*int32)(unsafe.Add(a, uint32(l0)+140))
		jk = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		jl = *(*int32)(unsafe.Add(a, uint32(l0)+96))
		jm = *(*int32)(unsafe.Add(a, uint32(l0)+176))
		jn = *(*int32)(unsafe.Add(a, uint32(l0)+40))
		jo = *(*int32)(unsafe.Add(a, uint32(l0)+124))
		jp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		jq = *(*int32)(unsafe.Add(a, uint32(l0)+144))
		jr = *(*int32)(unsafe.Add(a, uint32(l0)+108))
		js = *(*int32)(unsafe.Add(a, uint32(l0)+188))
		jt = *(*int32)(unsafe.Add(a, uint32(l0)+64))
		ju = jq ^ (jr ^ (js ^ jt) ^ a4)
		jv = *(*int32)(unsafe.Add(a, uint32(l0)+132))
		jw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		jx = *(*int32)(unsafe.Add(a, uint32(l0)+88))
		jy = jv ^ (jw ^ jx) ^ an ^ bI
		V = ju ^ jy
		jz = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		ai = 22
		ey = base.I32_rotl(V^jz, ai)
		jA = *(*int32)(unsafe.Add(a, uint32(l0)+164))
		jB = *(*int32)(unsafe.Add(a, uint32(l0)+44))
		jC = *(*int32)(unsafe.Add(a, uint32(l0)+120))
		jD = *(*int32)(unsafe.Add(a, uint32(l0)))
		jE = jA ^ (jB ^ (jC ^ jD)) ^ bO
		jF = *(*int32)(unsafe.Add(a, uint32(l0)+100))
		jG = *(*int32)(unsafe.Add(a, uint32(l0)+180))
		jH = jF ^ jG ^ jz ^ bK ^ bM
		l = 1
		W = jE ^ base.I32_rotl(jH, l)
		jI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		ez = base.I32_rotl(W^jI, ai)
		f = -1
		jJ = *(*int32)(unsafe.Add(a, uint32(l0)+196))
		jK = *(*int32)(unsafe.Add(a, uint32(l0)+72))
		jL = *(*int32)(unsafe.Add(a, uint32(l0)+156))
		jM = jJ ^ (jK ^ jL) ^ az ^ aY
		X = jM ^ base.I32_rotl(jy, l)
		eA = jD ^ X
		jN = ey&(ez^f) ^ eA
		*(*int32)(unsafe.Add(a, uint32(l0))) = jN
		j9 = *(*int32)(unsafe.Add(a, uint32(p)))
		jO = jn ^ (jp ^ jo) ^ a2 ^ bQ
		Y = ju ^ base.I32_rotl(jO, l)
		eB = 7
		eC = base.I32_rotl(Y^aY, eB)
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = eC ^ ez&(eA^f)
		Z = jH ^ jM
		eD = base.I32_rotl(aK^Z, int32(11))
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = eA&(eC^f) ^ eD
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = eC&(eD^f) ^ ey
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = eD&(ey^f) ^ ez
		jP = jg ^ (jh ^ (ji ^ jI)) ^ bm
		jQ = jd ^ (jf ^ je) ^ aK ^ aO
		aa = jP ^ base.I32_rotl(jQ, l)
		jR = 21
		eE = base.I32_rotl(jk^aa, jR)
		jS = jj ^ (jk ^ (jl ^ jm)) ^ a0
		ab = jO ^ jS
		eF = base.I32_rotl(jw^ab, ai)
		jT = ja ^ (jb ^ jc) ^ aB ^ ap
		ac = jP ^ jT
		eG = jp ^ ac
		jU = eE&(eF^f) ^ eG
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = jU
		*(*int32)(unsafe.Add(a, uint32(l0))) = jN ^ j9
		ka = *(*int32)(unsafe.Add(a, uint32(p)+4))
		eH = 10
		eI = base.I32_rotl(Y^jK, eH)
		ad = jS ^ base.I32_rotl(jT, l)
		eJ = 14
		eK = base.I32_rotl(jt^ad, eJ)
		eL = 31
		eM = base.I32_rotl(V^bM, eL)
		*(*int32)(unsafe.Add(a, uint32(l0)+72)) = eI&(eK^f) ^ eM
		eN = base.I32_rotl(ab^an, int32(23))
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = eN ^ eK&(eM^f)
		eO = base.I32_rotl(ac^jn, int32(2))
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = eO ^ eM&(eN^f)
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = eI ^ eN&(eO^f)
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = eO&(eI^f) ^ eK
		ae = jE ^ jQ
		eP = base.I32_rotl(ae^ap, eB)
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = eP ^ eF&(eG^f)
		eQ = base.I32_rotl(ad^a4, eH)
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = eQ ^ eG&(eP^f)
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = eP&(eQ^f) ^ eE
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = eQ&(eE^f) ^ eF
		jV = 9
		eR = base.I32_rotl(X^bO, jV)
		jW = 3
		eS = base.I32_rotl(aa^jl, jW)
		eT = base.I32_rotl(ab^jx, l)
		*(*int32)(unsafe.Add(a, uint32(l0)+112)) = eR ^ eS&(eT^f)
		jX = 4
		eU = base.I32_rotl(Y^az, jX)
		*(*int32)(unsafe.Add(a, uint32(l0)+104)) = eU ^ eT&(eR^f)
		jY = 13
		eV = base.I32_rotl(Z^jd, jY)
		*(*int32)(unsafe.Add(a, uint32(l0)+96)) = eV ^ eR&(eU^f)
		*(*int32)(unsafe.Add(a, uint32(l0)+88)) = eU&(eV^f) ^ eS
		*(*int32)(unsafe.Add(a, uint32(l0)+80)) = eV&(eS^f) ^ eT
		eW = base.I32_rotl(aa^a0, int32(30))
		eX = base.I32_rotl(ae^jb, eH)
		eY = base.I32_rotl(Z^jf, eJ)
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = eW ^ eX&(eY^f)
		eZ = base.I32_rotl(W^jg, ai)
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = eZ ^ eY&(eW^f)
		e0 = base.I32_rotl(X^jB, l)
		*(*int32)(unsafe.Add(a, uint32(l0)+60)) = eW&(eZ^f) ^ e0
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = eX ^ eZ&(e0^f)
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = e0&(eX^f) ^ eY
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ka ^ jU
		e1 = 28
		e2 = base.I32_rotl(ad^jq, e1)
		jZ = 18
		e3 = base.I32_rotl(X^jC, jZ)
		e4 = base.I32_rotl(ae^jc, eJ)
		*(*int32)(unsafe.Add(a, uint32(l0)+152)) = e2 ^ e3&(e4^f)
		j0 = 8
		e5 = base.I32_rotl(V^bK, j0)
		*(*int32)(unsafe.Add(a, uint32(l0)+144)) = e5 ^ e4&(e2^f)
		j1 = 5
		e6 = base.I32_rotl(W^jh, j1)
		*(*int32)(unsafe.Add(a, uint32(l0)+136)) = e2&(e5^f) ^ e6
		*(*int32)(unsafe.Add(a, uint32(l0)+128)) = e5&(e6^f) ^ e3
		*(*int32)(unsafe.Add(a, uint32(l0)+120)) = e4 ^ e6&(e3^f)
		e7 = base.I32_rotl(ac^bQ, jV)
		e8 = base.I32_rotl(V^jF, jW)
		e9 = W ^ ji
		*(*int32)(unsafe.Add(a, uint32(l0)+116)) = e7 ^ e8&(e9^f)
		fa = base.I32_rotl(ae^aB, jX)
		*(*int32)(unsafe.Add(a, uint32(l0)+108)) = fa ^ e9&(e7^f)
		fb = base.I32_rotl(ad^jr, int32(12))
		*(*int32)(unsafe.Add(a, uint32(l0)+100)) = e7&(fa^f) ^ fb
		*(*int32)(unsafe.Add(a, uint32(l0)+92)) = e8 ^ fa&(fb^f)
		*(*int32)(unsafe.Add(a, uint32(l0)+84)) = fb&(e8^f) ^ e9
		fc = base.I32_rotl(Y^jL, jY)
		fd = base.I32_rotl(ab^jv, j1)
		fe = base.I32_rotl(ac^jo, jZ)
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = fc ^ fd&(fe^f)
		ff = base.I32_rotl(aa^jj, eB)
		*(*int32)(unsafe.Add(a, uint32(l0)+132)) = ff&(fd^f) ^ fe
		fg = base.I32_rotl(Z^aO, e1)
		*(*int32)(unsafe.Add(a, uint32(l0)+140)) = fg&(ff^f) ^ fd
		*(*int32)(unsafe.Add(a, uint32(l0)+148)) = fc&(fg^f) ^ ff
		*(*int32)(unsafe.Add(a, uint32(l0)+156)) = fe&(fc^f) ^ fg
		fh = base.I32_rotl(aa^jm, eL)
		j2 = 20
		fi = base.I32_rotl(ae^ja, j2)
		fj = base.I32_rotl(Z^je, e1)
		*(*int32)(unsafe.Add(a, uint32(l0)+160)) = fh ^ fi&(fj^f)
		fk = base.I32_rotl(ac^a2, jR)
		*(*int32)(unsafe.Add(a, uint32(l0)+168)) = fk&(fi^f) ^ fj
		fl = base.I32_rotl(W^bm, l)
		*(*int32)(unsafe.Add(a, uint32(l0)+176)) = fi ^ fl&(fk^f)
		*(*int32)(unsafe.Add(a, uint32(l0)+184)) = fh&(fl^f) ^ fk
		*(*int32)(unsafe.Add(a, uint32(l0)+192)) = fj&(fh^f) ^ fl
		fm = base.I32_rotl(ab^bI, l)
		fn = base.I32_rotl(ad^js, int32(27))
		fo = base.I32_rotl(V^jG, eL)
		*(*int32)(unsafe.Add(a, uint32(l0)+196)) = fm ^ fn&(fo^f)
		fp = base.I32_rotl(X^jA, j2)
		*(*int32)(unsafe.Add(a, uint32(l0)+188)) = fp ^ fo&(fm^f)
		fq = base.I32_rotl(Y^jJ, int32(19))
		*(*int32)(unsafe.Add(a, uint32(l0)+180)) = fq ^ fm&(fp^f)
		*(*int32)(unsafe.Add(a, uint32(l0)+172)) = fp&(fq^f) ^ fn
		*(*int32)(unsafe.Add(a, uint32(l0)+164)) = fq&(fn^f) ^ fo
		kb = *(*int32)(unsafe.Add(a, uint32(p)+8))
		if kb != 255 {
			i = 0
			n = p + j0
			o = i
			g = n
			continue
		}
		break
		break
	}
	return
}
func Fn5006(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var cU, b, aA, ax, cV, ap, cW, cX, e, cY, aB, cZ, c0, ay, as, c1 int32
	var aC, c2, aq, aD, aE, c3, aF, at, au, aG, c4, c5, az, c6, c7, aH int32
	var aI, c8, aJ, c9, da, db, dc, dd, de, aK, c, df, dg, k, dh, di int32
	var dj, aL, dk, aM, dl, aN, dm, l, dn, do, dp, aO, dq, aP, dr, ds int32
	var n, dt, du, dv, aQ, dw, aR, dx, dy, o, dz, dA, dB, aS, dC, aT int32
	var dD, aU, dE, p, dF, dG, dH, aV, dI, aW, dJ, dK, q, dL, dM, dN int32
	var aX, dO, aY, dP, dQ, r, dR, dS, dT, aZ, dU, a0, dV, dW, s, dX int32
	var dY, dZ, a1, d0, a2, d1, d2, t, d3, d4, d5, a3, d6, a4, d7, a5 int32
	var d8, u, d9, ea, eb, a6, ec, a7, ed, ee, v, ef, eg, eh, a8, ei int32
	var a9, ej, ba, ek, w, el, em, en, bb, eo, bc, ep, eq, x, er, es int32
	var et, bd, eu, be, ev, ew, y, ex, ey, ez, bf, eA, bg, eB, eC, z int32
	var eD, eE, eF, bh, eG, bi, eH, eI, A, eJ, eK, eL, bj, eM, bk, eN int32
	var eO, B, eP, eQ, eR, bl, eS, bm, eT, eU, C, eV, eW, eX, bn, eY int32
	var bo, eZ, e0, D, e1, e2, e3, bp, e4, bq, e5, e6, E, e7, e8, e9 int32
	var br, fa, bs, fb, fc, F, fd, fe, ff, bt, fg, bu, fh, bv, fi, G int32
	var fj, fk, fl, bw, fm, bx, fn, by, fo, H, fp, fq, fr, bz, fs, bA int32
	var ft, fu, I, fv, fw, fx, bB, fy, bC, fz, bD, fA, J, fB, fC, fD int32
	var bE, fE, bF, fF, bG, fG, K, fH, fI, fJ, bH, fK, bI, fL, fM, L int32
	var fN, fO, fP, bJ, fQ, bK, fR, fS, N, fT, fU, fV, bL, fW, bM, fX int32
	var fY, O, fZ, f0, f1, bN, f2, bO, f3, P, f4, f5, f6, f7, f8, Q int32
	var f9, ga, gb, bP, gc, bQ, gd, R, ge, gf, gg, gh, gi, S, gj, gk int32
	var gl, bR, gm, bS, gn, ar, gp, gq, gr, T, gs, gt, gu, bT, gv, bU int32
	var gw, U, gx, gy, gz, gA, gB, V, gC, gD, gE, bV, gF, bW, gG, gH int32
	var W, gI, gJ, gK, bX, gL, bY, gM, gN, X, gO, gP, gQ, bZ, gR, b0 int32
	var gS, gT, Y, gU, gV, gW, b1, gX, b2, gY, gZ, Z, g0, g1, g2, b3 int32
	var g3, b4, g4, g5, aa, g6, g7, g8, b5, g9, b6, ha, b7, hb, ab, hc int32
	var hd, he, b8, hf, b9, hg, hh, ac, hi, hj, hk, ca, hl, cb, hm, hn int32
	var ad, ho, hp, hq, cc, hr, cd, hs, ce, ht, ae, hu, hv, hw, cf, hx int32
	var cg, hy, hz, af, hA, hB, hC, ch, hD, ci, hE, hF, ag, hG, hH, hI int32
	var cj, hJ, ck, hK, hL, ah, hM, cl, hN, cm, cn, hO, hP, hQ, co, hR int32
	var cp, hS, hT, ai, hU, hV, cq, cr, hW, hX, hY, cs, hZ, ct, h0, h1 int32
	var i, h2, h3, h4, cu, h5, h6, d, h7, h8, h9, cv, h, ia, ib, aj int32
	var ic, id, ie, cw, ig, cx, ih, ii, ak, ij, ik, il, cy, im, cz, in int32
	var cA, io, al, ip, iq, ir, cB, is, cC, it, iu, am, iv, iw, ix, cD int32
	var iy, cE, iz, iA, an, iB, iC, iD, cF, iE, cG, iF, iG, ao, iH, iI int32
	var cH, cI, iJ, iK, iL, cJ, iM, cK, iN, iO, iP, iQ, iR, cL, iS, iT int32
	var iU, j, iV, iW, iX, cM, iY, iZ, i0, i1, i2, i3, i4, cN, i5, i6 int32
	var f, i7, i8, i9, ja, cO, av, g, jb, jc, jd, je, cP, aw, jf, jg int32
	var cQ, cR, cS, jh, ji, jj, cT int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cW, c1, di, do, du, dA, dG, dM, dS, dY, d4, ea, eg, em, es, ey
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = eE, eK, eQ, eW, e2, e8, fe, fk, fq, fw, fC, fI, fO, fU, f0, ga
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gk, gt, gD, gJ, gP, gV, g1, g7, hd, hj, hp, hv, hB, hH, hP, hX
	_, _, _, _, _, _ = id, ik, iq, iw, iC, iK
	cU = m.G0
	b = cU - 1072
	m.G0 = b
	aA = 16
	ax = b + aA
	cV = m.G0
	ap = cV - aA
	m.G0 = ap
	if ax != 0 {
		goto af
	}
ag:
	m.G0 = ap + 16
	jh = *(*int64)(unsafe.Add(a, uint32(b)+16))
	ji = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, _consts[4])) = base.I64_extend_i32_u(base.I32_wrap_i64(jh*ji) - 1)
	e = Fn9463(m)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 137438953472
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	aB = e + 16
	cZ = Fn4936(m, aB, 32, 0)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	if cZ != 0 {
		goto ah
	}
	at = 25548812
	au = aB
	aG = 32
ai:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c4)>>4))+uint32(_consts[5]))))
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(c5)
	az = 1
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(c6&15)+uint32(_consts[5]))))
	*(*uint8)(unsafe.Add(a, uint32(at+az))) = uint8(c7)
	aH = aG - az
	if aH != 0 {
		at = at + 2
		au = au + az
		aG = aH
		goto ai
	}
	aI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aI&64 != 0 {
		goto b
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(e)))
	aJ = c8 - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ
	if aJ != 0 {
		goto b
	}
	if aI&128 == 0 {
		goto ae
	}
	Fn27978(m, e)
	a = m.M
b:
	da = 0
	*(*uint8)(unsafe.Add(a, _consts[6])) = uint8(da)
	Fn11404(m, 22811584, l1, l0)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	base.MemoryFill(m, b+740, int32(0), int32(332))
	dc = *(*int32)(unsafe.Add(a, _consts[7]))
	dd = m.T0[dc].(func(*base.Module, int32, int32, int32) int32)(m, 8534821, 5, 1)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = 22790736
	*(*int32)(unsafe.Add(a, uint32(b)+980)) = 23221520
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = dd
	aK = 0
	c = Fn9617(m, b+740, aK, aK)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+728)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+720)) = 0
	dg = *(*int32)(unsafe.Add(a, _consts[7]))
	k = m.T0[dg].(func(*base.Module, int32, int32, int32) int32)(m, 9118828, 15, 1)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	di = Fn9643(m, c, k, b+720, 1, 0)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aL&64 != 0 {
		goto e
	}
	dk = *(*int32)(unsafe.Add(a, uint32(k)))
	aM = dk - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = aM
	if aM != 0 {
		goto e
	}
	if aL&128 != 0 {
		goto aj
	}
	Fn9438(m, k)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = 4
	aN = 1
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = aN
	dm = *(*int32)(unsafe.Add(a, _consts[7]))
	l = m.T0[dm].(func(*base.Module, int32, int32, int32) int32)(m, 9094743, 12, aN)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	do = Fn9643(m, c, l, b+704, 1, 0)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if aO&64 != 0 {
		goto f
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l)))
	aP = dq - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = aP
	if aP != 0 {
		goto f
	}
	if aO&128 != 0 {
		goto ak
	}
	Fn9438(m, l)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = 2
	ds = *(*int32)(unsafe.Add(a, _consts[7]))
	n = m.T0[ds].(func(*base.Module, int32, int32, int32) int32)(m, 9027212, 9, 1)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	du = Fn9643(m, c, n, b+688, 1, 0)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if aQ&64 != 0 {
		goto g
	}
	dw = *(*int32)(unsafe.Add(a, uint32(n)))
	aR = dw - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = aR
	if aR != 0 {
		goto g
	}
	if aQ&128 != 0 {
		goto al
	}
	Fn9438(m, n)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = 3
	dy = *(*int32)(unsafe.Add(a, _consts[7]))
	o = m.T0[dy].(func(*base.Module, int32, int32, int32) int32)(m, 9019412, 10, 1)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	dA = Fn9643(m, c, o, b+672, 1, 0)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if aS&64 != 0 {
		goto h
	}
	dC = *(*int32)(unsafe.Add(a, uint32(o)))
	aT = dC - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = aT
	if aT != 0 {
		goto h
	}
	if aS&128 != 0 {
		goto am
	}
	Fn9438(m, o)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
h:
	aU = 4
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = aU
	dE = *(*int32)(unsafe.Add(a, _consts[7]))
	p = m.T0[dE].(func(*base.Module, int32, int32, int32) int32)(m, 9027376, 10, 1)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	dG = Fn9643(m, c, p, b+656, 1, 0)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if aV&64 != 0 {
		goto i
	}
	dI = *(*int32)(unsafe.Add(a, uint32(p)))
	aW = dI - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = aW
	if aW != 0 {
		goto i
	}
	if aV&128 != 0 {
		goto an
	}
	Fn9438(m, p)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = 5
	dK = *(*int32)(unsafe.Add(a, _consts[7]))
	q = m.T0[dK].(func(*base.Module, int32, int32, int32) int32)(m, 9091022, 10, 1)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	dM = Fn9643(m, c, q, b+640, 1, 0)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if aX&64 != 0 {
		goto j
	}
	dO = *(*int32)(unsafe.Add(a, uint32(q)))
	aY = dO - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = aY
	if aY != 0 {
		goto j
	}
	if aX&128 != 0 {
		goto ao
	}
	Fn9438(m, q)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+632)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = 6
	dQ = *(*int32)(unsafe.Add(a, _consts[7]))
	r = m.T0[dQ].(func(*base.Module, int32, int32, int32) int32)(m, 9077963, 12, 1)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	dS = Fn9643(m, c, r, b+624, 1, 0)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if aZ&64 != 0 {
		goto k
	}
	dU = *(*int32)(unsafe.Add(a, uint32(r)))
	a0 = dU - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = a0
	if a0 != 0 {
		goto k
	}
	if aZ&128 != 0 {
		goto ap
	}
	Fn9438(m, r)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = 7
	dW = *(*int32)(unsafe.Add(a, _consts[7]))
	s = m.T0[dW].(func(*base.Module, int32, int32, int32) int32)(m, 9027402, 15, 1)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	dY = Fn9643(m, c, s, b+608, 1, 0)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if a1&64 != 0 {
		goto l
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(s)))
	a2 = d0 - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = a2
	if a2 != 0 {
		goto l
	}
	if a1&128 != 0 {
		goto aq
	}
	Fn9438(m, s)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = 0
	d2 = *(*int32)(unsafe.Add(a, _consts[7]))
	t = m.T0[d2].(func(*base.Module, int32, int32, int32) int32)(m, 9127080, 6, 1)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	d4 = Fn9643(m, c, t, b+592, 1, 0)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if a3&64 != 0 {
		goto m
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(t)))
	a4 = d6 - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = a4
	if a4 != 0 {
		goto m
	}
	if a3&128 != 0 {
		goto ar
	}
	Fn9438(m, t)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = 4
	a5 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = a5
	d8 = *(*int32)(unsafe.Add(a, _consts[7]))
	u = m.T0[d8].(func(*base.Module, int32, int32, int32) int32)(m, 9087313, 5, a5)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	ea = Fn9643(m, c, u, b+576, 1, 0)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if a6&64 != 0 {
		goto n
	}
	ec = *(*int32)(unsafe.Add(a, uint32(u)))
	a7 = ec - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = a7
	if a7 != 0 {
		goto n
	}
	if a6&128 != 0 {
		goto as
	}
	Fn9438(m, u)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = 2
	ee = *(*int32)(unsafe.Add(a, _consts[7]))
	v = m.T0[ee].(func(*base.Module, int32, int32, int32) int32)(m, 9108988, 8, 1)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	eg = Fn9643(m, c, v, b+560, 1, 0)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if a8&64 != 0 {
		goto o
	}
	ei = *(*int32)(unsafe.Add(a, uint32(v)))
	a9 = ei - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = a9
	if a9 != 0 {
		goto o
	}
	if a8&128 != 0 {
		goto at
	}
	Fn9438(m, v)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = 4
	ba = 1
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = ba
	ek = *(*int32)(unsafe.Add(a, _consts[7]))
	w = m.T0[ek].(func(*base.Module, int32, int32, int32) int32)(m, 9057522, 14, ba)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	em = Fn9643(m, c, w, b+544, 1, 0)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if bb&64 != 0 {
		goto p
	}
	eo = *(*int32)(unsafe.Add(a, uint32(w)))
	bc = eo - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = bc
	if bc != 0 {
		goto p
	}
	if bb&128 != 0 {
		goto au
	}
	Fn9438(m, w)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = 2
	eq = *(*int32)(unsafe.Add(a, _consts[7]))
	x = m.T0[eq].(func(*base.Module, int32, int32, int32) int32)(m, 9012935, 10, 1)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	es = Fn9643(m, c, x, b+528, 1, 0)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if bd&64 != 0 {
		goto q
	}
	eu = *(*int32)(unsafe.Add(a, uint32(x)))
	be = eu - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = be
	if be != 0 {
		goto q
	}
	if bd&128 != 0 {
		goto av
	}
	Fn9438(m, x)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = 3
	ew = *(*int32)(unsafe.Add(a, _consts[7]))
	y = m.T0[ew].(func(*base.Module, int32, int32, int32) int32)(m, 9018596, 16, 1)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	ey = Fn9643(m, c, y, b+512, 1, 0)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if bf&64 != 0 {
		goto r
	}
	eA = *(*int32)(unsafe.Add(a, uint32(y)))
	bg = eA - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = bg
	if bg != 0 {
		goto r
	}
	if bf&128 != 0 {
		goto aw
	}
	Fn9438(m, y)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = 6
	eC = *(*int32)(unsafe.Add(a, _consts[7]))
	z = m.T0[eC].(func(*base.Module, int32, int32, int32) int32)(m, 9102617, 17, 1)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	eE = Fn9643(m, c, z, b+496, 1, 0)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if bh&64 != 0 {
		goto s
	}
	eG = *(*int32)(unsafe.Add(a, uint32(z)))
	bi = eG - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = bi
	if bi != 0 {
		goto s
	}
	if bh&128 != 0 {
		goto ax
	}
	Fn9438(m, z)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = 7
	eI = *(*int32)(unsafe.Add(a, _consts[7]))
	A = m.T0[eI].(func(*base.Module, int32, int32, int32) int32)(m, 9071368, 15, 1)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	eK = Fn9643(m, c, A, b+480, 1, 0)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if bj&64 != 0 {
		goto t
	}
	eM = *(*int32)(unsafe.Add(a, uint32(A)))
	bk = eM - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = bk
	if bk != 0 {
		goto t
	}
	if bj&128 != 0 {
		goto ay
	}
	Fn9438(m, A)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = 8
	eO = *(*int32)(unsafe.Add(a, _consts[7]))
	B = m.T0[eO].(func(*base.Module, int32, int32, int32) int32)(m, 9083427, 17, 1)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	eQ = Fn9643(m, c, B, b+464, 1, 0)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if bl&64 != 0 {
		goto u
	}
	eS = *(*int32)(unsafe.Add(a, uint32(B)))
	bm = eS - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = bm
	if bm != 0 {
		goto u
	}
	if bl&128 != 0 {
		goto az
	}
	Fn9438(m, B)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = 9
	eU = *(*int32)(unsafe.Add(a, _consts[7]))
	C = m.T0[eU].(func(*base.Module, int32, int32, int32) int32)(m, 9082391, 21, 1)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	eW = Fn9643(m, c, C, b+448, 1, 0)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if bn&64 != 0 {
		goto v
	}
	eY = *(*int32)(unsafe.Add(a, uint32(C)))
	bo = eY - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = bo
	if bo != 0 {
		goto v
	}
	if bn&128 != 0 {
		goto aA
	}
	Fn9438(m, C)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = 10
	e0 = *(*int32)(unsafe.Add(a, _consts[7]))
	D = m.T0[e0].(func(*base.Module, int32, int32, int32) int32)(m, 9080499, 26, 1)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	e2 = Fn9643(m, c, D, b+432, 1, 0)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if bp&64 != 0 {
		goto w
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(D)))
	bq = e4 - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = bq
	if bq != 0 {
		goto w
	}
	if bp&128 != 0 {
		goto aB
	}
	Fn9438(m, D)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = 15
	e6 = *(*int32)(unsafe.Add(a, _consts[7]))
	E = m.T0[e6].(func(*base.Module, int32, int32, int32) int32)(m, 9040573, 23, 1)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	e8 = Fn9643(m, c, E, b+416, 1, 0)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if br&64 != 0 {
		goto x
	}
	fa = *(*int32)(unsafe.Add(a, uint32(E)))
	bs = fa - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = bs
	if bs != 0 {
		goto x
	}
	if br&128 != 0 {
		goto aC
	}
	Fn9438(m, E)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = 0
	fc = *(*int32)(unsafe.Add(a, _consts[7]))
	F = m.T0[fc].(func(*base.Module, int32, int32, int32) int32)(m, 9108458, 15, 1)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	fe = Fn9643(m, c, F, b+400, 1, 0)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if bt&64 != 0 {
		goto y
	}
	fg = *(*int32)(unsafe.Add(a, uint32(F)))
	bu = fg - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = bu
	if bu != 0 {
		goto y
	}
	if bt&128 != 0 {
		goto aD
	}
	Fn9438(m, F)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = 4
	bv = 1
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = bv
	fi = *(*int32)(unsafe.Add(a, _consts[7]))
	G = m.T0[fi].(func(*base.Module, int32, int32, int32) int32)(m, 9064997, 14, bv)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	fk = Fn9643(m, c, G, b+384, 1, 0)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if bw&64 != 0 {
		goto z
	}
	fm = *(*int32)(unsafe.Add(a, uint32(G)))
	bx = fm - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = bx
	if bx != 0 {
		goto z
	}
	if bw&128 != 0 {
		goto aE
	}
	Fn9438(m, G)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
z:
	by = 4
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = by
	fo = *(*int32)(unsafe.Add(a, _consts[7]))
	H = m.T0[fo].(func(*base.Module, int32, int32, int32) int32)(m, 9068761, 15, 1)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	fq = Fn9643(m, c, H, b+368, 1, 0)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if bz&64 != 0 {
		goto A
	}
	fs = *(*int32)(unsafe.Add(a, uint32(H)))
	bA = fs - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = bA
	if bA != 0 {
		goto A
	}
	if bz&128 != 0 {
		goto aF
	}
	Fn9438(m, H)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = 0
	fu = *(*int32)(unsafe.Add(a, _consts[7]))
	I = m.T0[fu].(func(*base.Module, int32, int32, int32) int32)(m, 9108554, 16, 1)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	fw = Fn9643(m, c, I, b+352, 1, 0)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if bB&64 != 0 {
		goto B
	}
	fy = *(*int32)(unsafe.Add(a, uint32(I)))
	bC = fy - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = bC
	if bC != 0 {
		goto B
	}
	if bB&128 != 0 {
		goto aG
	}
	Fn9438(m, I)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
B:
	bD = 4
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = bD
	fA = *(*int32)(unsafe.Add(a, _consts[7]))
	J = m.T0[fA].(func(*base.Module, int32, int32, int32) int32)(m, 9075360, 8, 1)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	fC = Fn9643(m, c, J, b+336, 1, 0)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if bE&64 != 0 {
		goto C
	}
	fE = *(*int32)(unsafe.Add(a, uint32(J)))
	bF = fE - 1
	*(*int32)(unsafe.Add(a, uint32(J))) = bF
	if bF != 0 {
		goto C
	}
	if bE&128 != 0 {
		goto aH
	}
	Fn9438(m, J)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 4
	bG = 1
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = bG
	fG = *(*int32)(unsafe.Add(a, _consts[7]))
	K = m.T0[fG].(func(*base.Module, int32, int32, int32) int32)(m, 9007529, 10, bG)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	fI = Fn9643(m, c, K, b+320, 1, 0)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if bH&64 != 0 {
		goto D
	}
	fK = *(*int32)(unsafe.Add(a, uint32(K)))
	bI = fK - 1
	*(*int32)(unsafe.Add(a, uint32(K))) = bI
	if bI != 0 {
		goto D
	}
	if bH&128 != 0 {
		goto aI
	}
	Fn9438(m, K)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 0
	fM = *(*int32)(unsafe.Add(a, _consts[7]))
	L = m.T0[fM].(func(*base.Module, int32, int32, int32) int32)(m, 9007540, 12, 1)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	fO = Fn9643(m, c, L, b+304, 1, 0)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if bJ&64 != 0 {
		goto E
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(L)))
	bK = fQ - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = bK
	if bK != 0 {
		goto E
	}
	if bJ&128 != 0 {
		goto aJ
	}
	Fn9438(m, L)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = 2
	fS = *(*int32)(unsafe.Add(a, _consts[7]))
	N = m.T0[fS].(func(*base.Module, int32, int32, int32) int32)(m, 9012974, 11, 1)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	fU = Fn9643(m, c, N, b+288, 1, 0)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if bL&64 != 0 {
		goto F
	}
	fW = *(*int32)(unsafe.Add(a, uint32(N)))
	bM = fW - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = bM
	if bM != 0 {
		goto F
	}
	if bL&128 != 0 {
		goto aK
	}
	Fn9438(m, N)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 3
	fY = *(*int32)(unsafe.Add(a, _consts[7]))
	O = m.T0[fY].(func(*base.Module, int32, int32, int32) int32)(m, 9013119, 13, 1)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	f0 = Fn9643(m, c, O, b+272, 1, 0)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if bN&64 != 0 {
		goto G
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(O)))
	bO = f2 - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = bO
	if bO != 0 {
		goto G
	}
	if bN&128 != 0 {
		goto aL
	}
	Fn9438(m, O)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
G:
	P = Fn9436(m, 24)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = 25769803776
	*(*int64)(unsafe.Add(a, uint32(P))) = 644245094401
	f5 = 0
	*(*uint8)(unsafe.Add(a, uint32(P)+22)) = uint8(f5)
	f6 = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = f6
	f7 = int32(*(*uint16)(unsafe.Add(a, _consts[9])))
	*(*uint16)(unsafe.Add(a, uint32(P)+20)) = uint16(f7)
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = P
	f8 = *(*int32)(unsafe.Add(a, _consts[7]))
	Q = m.T0[f8].(func(*base.Module, int32, int32, int32) int32)(m, 9106901, 6, 1)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	ga = Fn9643(m, c, Q, b+256, 1, 0)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if bP&64 != 0 {
		goto H
	}
	gc = *(*int32)(unsafe.Add(a, uint32(Q)))
	bQ = gc - 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bQ
	if bQ != 0 {
		goto H
	}
	if bP&128 != 0 {
		goto aM
	}
	Fn9438(m, Q)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
H:
	R = Fn9436(m, 24)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = 21474836480
	*(*int64)(unsafe.Add(a, uint32(R))) = 644245094401
	gf = 0
	*(*uint8)(unsafe.Add(a, uint32(R)+21)) = uint8(gf)
	gg = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = gg
	gh = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	*(*uint8)(unsafe.Add(a, uint32(R)+20)) = uint8(gh)
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = R
	gi = *(*int32)(unsafe.Add(a, _consts[7]))
	S = m.T0[gi].(func(*base.Module, int32, int32, int32) int32)(m, 9058635, 5, 1)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	gk = Fn9643(m, c, S, b+240, 1, 0)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if bR&64 != 0 {
		goto I
	}
	gm = *(*int32)(unsafe.Add(a, uint32(S)))
	bS = gm - 1
	*(*int32)(unsafe.Add(a, uint32(S))) = bS
	if bS != 0 {
		goto I
	}
	if bR&128 != 0 {
		goto aN
	}
	Fn9438(m, S)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
I:
	ar = Fn9436(m, 24)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	gq = 0
	*(*uint8)(unsafe.Add(a, uint32(ar)+20)) = uint8(gq)
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = 1952867692
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = 17179869184
	*(*int64)(unsafe.Add(a, uint32(ar))) = 644245094401
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ar
	gr = *(*int32)(unsafe.Add(a, _consts[7]))
	T = m.T0[gr].(func(*base.Module, int32, int32, int32) int32)(m, 9027155, 4, 1)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	gt = Fn9643(m, c, T, b+224, 1, 0)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if bT&64 != 0 {
		goto J
	}
	gv = *(*int32)(unsafe.Add(a, uint32(T)))
	bU = gv - 1
	*(*int32)(unsafe.Add(a, uint32(T))) = bU
	if bU != 0 {
		goto J
	}
	if bT&128 != 0 {
		goto aO
	}
	Fn9438(m, T)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
J:
	U = Fn9436(m, 24)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = 21474836480
	*(*int64)(unsafe.Add(a, uint32(U))) = 644245094401
	gy = 0
	*(*uint8)(unsafe.Add(a, uint32(U)+21)) = uint8(gy)
	gz = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = gz
	gA = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	*(*uint8)(unsafe.Add(a, uint32(U)+20)) = uint8(gA)
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = U
	gB = *(*int32)(unsafe.Add(a, _consts[7]))
	V = m.T0[gB].(func(*base.Module, int32, int32, int32) int32)(m, 9027046, 5, 1)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	gD = Fn9643(m, c, V, b+208, 1, 0)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if bV&64 != 0 {
		goto K
	}
	gF = *(*int32)(unsafe.Add(a, uint32(V)))
	bW = gF - 1
	*(*int32)(unsafe.Add(a, uint32(V))) = bW
	if bW != 0 {
		goto K
	}
	if bV&128 != 0 {
		goto aP
	}
	Fn9438(m, V)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 11
	gH = *(*int32)(unsafe.Add(a, _consts[7]))
	W = m.T0[gH].(func(*base.Module, int32, int32, int32) int32)(m, 9050013, 15, 1)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	gJ = Fn9643(m, c, W, b+192, 1, 0)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if bX&64 != 0 {
		goto L
	}
	gL = *(*int32)(unsafe.Add(a, uint32(W)))
	bY = gL - 1
	*(*int32)(unsafe.Add(a, uint32(W))) = bY
	if bY != 0 {
		goto L
	}
	if bX&128 != 0 {
		goto aQ
	}
	Fn9438(m, W)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 12
	gN = *(*int32)(unsafe.Add(a, _consts[7]))
	X = m.T0[gN].(func(*base.Module, int32, int32, int32) int32)(m, 9076690, 21, 1)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	gP = Fn9643(m, c, X, b+176, 1, 0)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if bZ&64 != 0 {
		goto M
	}
	gR = *(*int32)(unsafe.Add(a, uint32(X)))
	b0 = gR - 1
	*(*int32)(unsafe.Add(a, uint32(X))) = b0
	if b0 != 0 {
		goto M
	}
	if bZ&128 != 0 {
		goto aR
	}
	Fn9438(m, X)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	gT = *(*int32)(unsafe.Add(a, _consts[7]))
	Y = m.T0[gT].(func(*base.Module, int32, int32, int32) int32)(m, 9025462, 25, 1)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	gV = Fn9643(m, c, Y, b+160, 1, 0)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if b1&64 != 0 {
		goto N
	}
	gX = *(*int32)(unsafe.Add(a, uint32(Y)))
	b2 = gX - 1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b2
	if b2 != 0 {
		goto N
	}
	if b1&128 != 0 {
		goto aS
	}
	Fn9438(m, Y)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 6
	gZ = *(*int32)(unsafe.Add(a, _consts[7]))
	Z = m.T0[gZ].(func(*base.Module, int32, int32, int32) int32)(m, 9024594, 26, 1)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	g1 = Fn9643(m, c, Z, b+144, 1, 0)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if b3&64 != 0 {
		goto O
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(Z)))
	b4 = g3 - 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b4
	if b4 != 0 {
		goto O
	}
	if b3&128 != 0 {
		goto aT
	}
	Fn9438(m, Z)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 5
	g5 = *(*int32)(unsafe.Add(a, _consts[7]))
	aa = m.T0[g5].(func(*base.Module, int32, int32, int32) int32)(m, 9076046, 25, 1)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	g7 = Fn9643(m, c, aa, b+128, 1, 0)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if b5&64 != 0 {
		goto P
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(aa)))
	b6 = g9 - 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b6
	if b6 != 0 {
		goto P
	}
	if b5&128 != 0 {
		goto aU
	}
	Fn9438(m, aa)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
P:
	b7 = 4
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b7
	hb = *(*int32)(unsafe.Add(a, _consts[7]))
	ab = m.T0[hb].(func(*base.Module, int32, int32, int32) int32)(m, 9084086, 29, 1)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	hd = Fn9643(m, c, ab, b+112, 1, 0)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if b8&64 != 0 {
		goto Q
	}
	hf = *(*int32)(unsafe.Add(a, uint32(ab)))
	b9 = hf - 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = b9
	if b9 != 0 {
		goto Q
	}
	if b8&128 != 0 {
		goto aV
	}
	Fn9438(m, ab)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	hh = *(*int32)(unsafe.Add(a, _consts[7]))
	ac = m.T0[hh].(func(*base.Module, int32, int32, int32) int32)(m, 9058032, 29, 1)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	hj = Fn9643(m, c, ac, b+96, 1, 0)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if ca&64 != 0 {
		goto R
	}
	hl = *(*int32)(unsafe.Add(a, uint32(ac)))
	cb = hl - 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cb
	if cb != 0 {
		goto R
	}
	if ca&128 != 0 {
		goto aW
	}
	Fn9438(m, ac)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 3
	hn = *(*int32)(unsafe.Add(a, _consts[7]))
	ad = m.T0[hn].(func(*base.Module, int32, int32, int32) int32)(m, 9058062, 30, 1)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	hp = Fn9643(m, c, ad, b+80, 1, 0)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if cc&64 != 0 {
		goto S
	}
	hr = *(*int32)(unsafe.Add(a, uint32(ad)))
	cd = hr - 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cd
	if cd != 0 {
		goto S
	}
	if cc&128 != 0 {
		goto aX
	}
	Fn9438(m, ad)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 4
	ce = 1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ce
	ht = *(*int32)(unsafe.Add(a, _consts[7]))
	ae = m.T0[ht].(func(*base.Module, int32, int32, int32) int32)(m, 9058093, 37, ce)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	hv = Fn9643(m, c, ae, b - -64, 1, 0)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if cf&64 != 0 {
		goto T
	}
	hx = *(*int32)(unsafe.Add(a, uint32(ae)))
	cg = hx - 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cg
	if cg != 0 {
		goto T
	}
	if cf&128 != 0 {
		goto aY
	}
	Fn9438(m, ae)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 13
	hz = *(*int32)(unsafe.Add(a, _consts[7]))
	af = m.T0[hz].(func(*base.Module, int32, int32, int32) int32)(m, 9106273, 16, 1)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	hB = Fn9643(m, c, af, b+48, 1, 0)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if ch&64 != 0 {
		goto U
	}
	hD = *(*int32)(unsafe.Add(a, uint32(af)))
	ci = hD - 1
	*(*int32)(unsafe.Add(a, uint32(af))) = ci
	if ci != 0 {
		goto U
	}
	if ch&128 != 0 {
		goto aZ
	}
	Fn9438(m, af)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 14
	hF = *(*int32)(unsafe.Add(a, _consts[7]))
	ag = m.T0[hF].(func(*base.Module, int32, int32, int32) int32)(m, 9066057, 15, 1)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	hH = Fn9643(m, c, ag, b+32, 1, 0)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if cj&64 != 0 {
		goto V
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(ag)))
	ck = hJ - 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ck
	if ck != 0 {
		goto V
	}
	if cj&128 != 0 {
		goto a0
	}
	Fn9438(m, ag)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
V:
	hL = *(*int32)(unsafe.Add(a, _consts[7]))
	ah = m.T0[hL].(func(*base.Module, int32, int32, int32) int32)(m, 8601132, 18, 1)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	cl = c + 44
	hN = Fn11250(m, cl, 8733714, 4)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(hN)))
	cn = 0
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(cm))))
	hP = Fn9722(m, cm+32, ah, cn, base.B2i32(hO != 2), 1, cn)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	if co&64 != 0 {
		goto W
	}
	hR = *(*int32)(unsafe.Add(a, uint32(ah)))
	cp = hR - 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cp
	if cp != 0 {
		goto W
	}
	if co&128 != 0 {
		goto a1
	}
	Fn9438(m, ah)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
W:
	hT = *(*int32)(unsafe.Add(a, _consts[7]))
	ai = m.T0[hT].(func(*base.Module, int32, int32, int32) int32)(m, 8601132, 18, 1)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	hV = Fn11250(m, cl, 8789301, 7)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(hV)))
	cr = 0
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(cq))))
	hX = Fn9722(m, cq+32, ai, cr, base.B2i32(hW != 2), 8, cr)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if cs&64 != 0 {
		goto X
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	ct = hZ - 1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ct
	if ct != 0 {
		goto X
	}
	if cs&128 != 0 {
		goto a2
	}
	Fn9438(m, ai)
	a = m.M
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
X:
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = 3814
	*(*int32)(unsafe.Add(a, _consts[14])) = c
	h1 = m.G0
	i = h1 - 336
	m.G0 = i
	base.MemoryFill(m, i+4, int32(0), int32(332))
	h2 = *(*int32)(unsafe.Add(a, _consts[7]))
	h3 = m.T0[h2].(func(*base.Module, int32, int32, int32) int32)(m, 8414630, 10, 1)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+324)) = 22812944
	*(*int32)(unsafe.Add(a, uint32(i)+244)) = 23221520
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = h3
	cu = Fn9615(m, i+4)
	a = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = cu
	*(*int32)(unsafe.Add(a, uint32(cu)+252)) = 4182
	m.G0 = i + 336
	h6 = m.G0
	d = h6 - 416
	m.G0 = d
	base.MemoryFill(m, d+84, int32(0), int32(332))
	h7 = *(*int32)(unsafe.Add(a, _consts[7]))
	h8 = m.T0[h7].(func(*base.Module, int32, int32, int32) int32)(m, 8598016, 12, 1)
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+404)) = 22815744
	*(*int32)(unsafe.Add(a, uint32(d)+324)) = 23221520
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = h8
	cv = 0
	h = Fn9617(m, d+84, cv, cv)
	a = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = 4
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = 5
	ib = *(*int32)(unsafe.Add(a, _consts[7]))
	aj = m.T0[ib].(func(*base.Module, int32, int32, int32) int32)(m, 9057949, 18, 1)
	a = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	id = Fn9643(m, h, aj, d - -64, 1, 0)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if cw&64 != 0 {
		goto Y
	}
	ig = *(*int32)(unsafe.Add(a, uint32(aj)))
	cx = ig - 1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cx
	if cx != 0 {
		goto Y
	}
	if cw&128 != 0 {
		goto a3
	}
	Fn9438(m, aj)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 4
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	ii = *(*int32)(unsafe.Add(a, _consts[7]))
	ak = m.T0[ii].(func(*base.Module, int32, int32, int32) int32)(m, 9108474, 13, 1)
	a = m.M
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	ik = Fn9643(m, h, ak, d+48, 1, 0)
	a = m.M
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if cy&64 != 0 {
		goto Z
	}
	im = *(*int32)(unsafe.Add(a, uint32(ak)))
	cz = im - 1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cz
	if cz != 0 {
		goto Z
	}
	if cy&128 != 0 {
		goto a4
	}
	Fn9438(m, ak)
	a = m.M
	in = m.ExcPending
	if in != 0 {
		goto a
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 4
	cA = 1
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = cA
	io = *(*int32)(unsafe.Add(a, _consts[7]))
	al = m.T0[io].(func(*base.Module, int32, int32, int32) int32)(m, 9055101, 14, cA)
	a = m.M
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	iq = Fn9643(m, h, al, d+32, 1, 0)
	a = m.M
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if cB&64 != 0 {
		goto aa
	}
	is = *(*int32)(unsafe.Add(a, uint32(al)))
	cC = is - 1
	*(*int32)(unsafe.Add(a, uint32(al))) = cC
	if cC != 0 {
		goto aa
	}
	if cB&128 != 0 {
		goto a5
	}
	Fn9438(m, al)
	a = m.M
	it = m.ExcPending
	if it != 0 {
		goto a
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 4
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 2
	iu = *(*int32)(unsafe.Add(a, _consts[7]))
	am = m.T0[iu].(func(*base.Module, int32, int32, int32) int32)(m, 9103671, 19, 1)
	a = m.M
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	iw = Fn9643(m, h, am, d+16, 1, 0)
	a = m.M
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if cD&64 != 0 {
		goto ab
	}
	iy = *(*int32)(unsafe.Add(a, uint32(am)))
	cE = iy - 1
	*(*int32)(unsafe.Add(a, uint32(am))) = cE
	if cE != 0 {
		goto ab
	}
	if cD&128 != 0 {
		goto a6
	}
	Fn9438(m, am)
	a = m.M
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
	iA = *(*int32)(unsafe.Add(a, _consts[7]))
	an = m.T0[iA].(func(*base.Module, int32, int32, int32) int32)(m, 9045373, 26, 1)
	a = m.M
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	iC = Fn9643(m, h, an, d, 1, 0)
	a = m.M
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if cF&64 != 0 {
		goto ac
	}
	iE = *(*int32)(unsafe.Add(a, uint32(an)))
	cG = iE - 1
	*(*int32)(unsafe.Add(a, uint32(an))) = cG
	if cG != 0 {
		goto ac
	}
	if cF&128 != 0 {
		goto a7
	}
	Fn9438(m, an)
	a = m.M
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
ac:
	iG = *(*int32)(unsafe.Add(a, _consts[7]))
	ao = m.T0[iG].(func(*base.Module, int32, int32, int32) int32)(m, 8601132, 18, 1)
	a = m.M
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	iI = Fn11250(m, h+44, 8487828, 11)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(iI)))
	cI = 0
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(cH))))
	iK = Fn9722(m, cH+32, ao, cI, base.B2i32(iJ != 2), 6, cI)
	a = m.M
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if cJ&64 != 0 {
		goto ad
	}
	iM = *(*int32)(unsafe.Add(a, uint32(ao)))
	cK = iM - 1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cK
	if cK != 0 {
		goto ad
	}
	if cJ&128 != 0 {
		goto a8
	}
	Fn9438(m, ao)
	a = m.M
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
ad:
	*(*int32)(unsafe.Add(a, _consts[16])) = h
	*(*int32)(unsafe.Add(a, uint32(h)+252)) = 4216
	iO = *(*int32)(unsafe.Add(a, _consts[17]))
	base.MemoryFill(m, d+84, int32(0), int32(332))
	iP = *(*int32)(unsafe.Add(a, _consts[7]))
	iQ = m.T0[iP].(func(*base.Module, int32, int32, int32) int32)(m, 8647137, 21, 1)
	a = m.M
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(d)+404)) = cL
	*(*int32)(unsafe.Add(a, uint32(d)+324)) = 23221520
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = iQ
	iS = Fn9617(m, d+84, iO, cL)
	a = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = iS
	m.G0 = d + 416
	iU = m.G0
	j = iU - 336
	m.G0 = j
	base.MemoryFill(m, j+4, int32(0), int32(332))
	iV = *(*int32)(unsafe.Add(a, _consts[7]))
	iW = m.T0[iV].(func(*base.Module, int32, int32, int32) int32)(m, 8714036, 13, 1)
	a = m.M
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+324)) = 22835184
	*(*int32)(unsafe.Add(a, uint32(j)+244)) = 23221520
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = iW
	cM = Fn9615(m, j+4)
	a = m.M
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = cM
	*(*int32)(unsafe.Add(a, uint32(cM)+252)) = 4533
	m.G0 = j + 336
	iZ = Fn11510(m, 0, 3815, 8842823, l1)
	a = m.M
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = iZ
	i1 = *(*int32)(unsafe.Add(a, _consts[17]))
	base.MemoryFill(m, b+740, int32(0), int32(332))
	i2 = *(*int32)(unsafe.Add(a, _consts[7]))
	i3 = m.T0[i2].(func(*base.Module, int32, int32, int32) int32)(m, 8647061, 14, 1)
	a = m.M
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+980)) = 23221520
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = i3
	i5 = Fn9617(m, b+740, i1, cN)
	a = m.M
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = i5
	f = -128
a9:
	i7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[22])))
	if i7 == 0 {
		goto ba
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[23])))
	if i8 == 0 {
		goto bb
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[24])))
	if i9 == 0 {
		goto bc
	}
	ja = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[25])))
	if ja == 0 {
		goto bd
	}
	cO = f + 16
	if cO != 0 {
		f = cO
		goto a9
	}
be:
	g = -128
bf:
	jb = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[22])))
	if jb == 0 {
		goto bg
	}
	jc = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[23])))
	if jc == 0 {
		goto bh
	}
	jd = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[24])))
	if jd == 0 {
		goto bi
	}
	je = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[25])))
	if je == 0 {
		goto bj
	}
	cP = g + 16
	if cP != 0 {
		g = cP
		goto bf
	}
bk:
	jf = Fn11510(m, 0, 3816, 8704038, l1)
	a = m.M
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = jf
	m.G0 = b + 1072
	return 0
af:
	*(*int64)(unsafe.Add(a, uint32(ap)+8)) = 0
	cW = Fn27713(m, 0, 1000, ap+8)
	a = m.M
	cQ = *(*int64)(unsafe.Add(a, uint32(ap)+8))
	cR = 1000000000
	cS = base.I64_div_u_s(cQ, cR)
	*(*int64)(unsafe.Add(a, uint32(ax))) = cS
	cX = base.I32_div_u_s(base.I32_wrap_i64(cQ-cS*cR), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = base.I64_extend_i32_u(cX)
	goto ag
a:
	return 0
ae:
	Fn9438(m, e)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto b
ah:
	ay = 25548812
	as = 64
bl:
	c1 = 25709960
	jj = *(*int64)(unsafe.Add(a, _consts[4]))
	cT = jj*6364136223846793005 + 1
	*(*int64)(unsafe.Add(a, _consts[4])) = cT
	*(*int32)(unsafe.Add(a, uint32(b))) = base.I32_wrap_i64(int64(uint64(cT) >> 33))
	aC = Fn9111(m, b+740, 9, 8421483, b)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	if as < aC {
		goto bm
	}
	aq = aC
bn:
	if aq != 0 {
		goto bo
	}
bp:
	aD = as - aq
	if aD != 0 {
		ay = aq + ay
		as = aD
		goto bl
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aE&64 != 0 {
		goto b
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(e)))
	aF = c3 - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		goto b
	}
	if aE&128 == 0 {
		goto ae
	}
	Fn27978(m, e)
	a = m.M
	goto b
bm:
	aq = as
	goto bn
bo:
	base.MemoryCopy(m, ay, b+740, aq)
	goto bp
aj:
	Fn27978(m, k)
	a = m.M
	goto e
ak:
	Fn27978(m, l)
	a = m.M
	goto f
al:
	Fn27978(m, n)
	a = m.M
	goto g
am:
	Fn27978(m, o)
	a = m.M
	goto h
an:
	Fn27978(m, p)
	a = m.M
	goto i
ao:
	Fn27978(m, q)
	a = m.M
	goto j
ap:
	Fn27978(m, r)
	a = m.M
	goto k
aq:
	Fn27978(m, s)
	a = m.M
	goto l
ar:
	Fn27978(m, t)
	a = m.M
	goto m
as:
	Fn27978(m, u)
	a = m.M
	goto n
at:
	Fn27978(m, v)
	a = m.M
	goto o
au:
	Fn27978(m, w)
	a = m.M
	goto p
av:
	Fn27978(m, x)
	a = m.M
	goto q
aw:
	Fn27978(m, y)
	a = m.M
	goto r
ax:
	Fn27978(m, z)
	a = m.M
	goto s
ay:
	Fn27978(m, A)
	a = m.M
	goto t
az:
	Fn27978(m, B)
	a = m.M
	goto u
aA:
	Fn27978(m, C)
	a = m.M
	goto v
aB:
	Fn27978(m, D)
	a = m.M
	goto w
aC:
	Fn27978(m, E)
	a = m.M
	goto x
aD:
	Fn27978(m, F)
	a = m.M
	goto y
aE:
	Fn27978(m, G)
	a = m.M
	goto z
aF:
	Fn27978(m, H)
	a = m.M
	goto A
aG:
	Fn27978(m, I)
	a = m.M
	goto B
aH:
	Fn27978(m, J)
	a = m.M
	goto C
aI:
	Fn27978(m, K)
	a = m.M
	goto D
aJ:
	Fn27978(m, L)
	a = m.M
	goto E
aK:
	Fn27978(m, N)
	a = m.M
	goto F
aL:
	Fn27978(m, O)
	a = m.M
	goto G
aM:
	Fn27978(m, Q)
	a = m.M
	goto H
aN:
	Fn27978(m, S)
	a = m.M
	goto I
aO:
	Fn27978(m, T)
	a = m.M
	goto J
aP:
	Fn27978(m, V)
	a = m.M
	goto K
aQ:
	Fn27978(m, W)
	a = m.M
	goto L
aR:
	Fn27978(m, X)
	a = m.M
	goto M
aS:
	Fn27978(m, Y)
	a = m.M
	goto N
aT:
	Fn27978(m, Z)
	a = m.M
	goto O
aU:
	Fn27978(m, aa)
	a = m.M
	goto P
aV:
	Fn27978(m, ab)
	a = m.M
	goto Q
aW:
	Fn27978(m, ac)
	a = m.M
	goto R
aX:
	Fn27978(m, ad)
	a = m.M
	goto S
aY:
	Fn27978(m, ae)
	a = m.M
	goto T
aZ:
	Fn27978(m, af)
	a = m.M
	goto U
a0:
	Fn27978(m, ag)
	a = m.M
	goto V
a1:
	Fn27978(m, ah)
	a = m.M
	goto W
a2:
	Fn27978(m, ai)
	a = m.M
	goto X
a3:
	Fn27978(m, aj)
	a = m.M
	goto Y
a4:
	Fn27978(m, ak)
	a = m.M
	goto Z
a5:
	Fn27978(m, al)
	a = m.M
	goto aa
a6:
	Fn27978(m, am)
	a = m.M
	goto ab
a7:
	Fn27978(m, an)
	a = m.M
	goto ac
a8:
	Fn27978(m, ao)
	a = m.M
	goto ad
c:
	*(*int32)(unsafe.Add(a, uint32(av))) = 25487936
	goto be
ba:
	av = f + 25488736
	goto c
bb:
	av = f + 25488740
	goto c
bc:
	av = f + 25488744
	goto c
bd:
	av = f + 25488748
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(aw))) = 25487976
	goto bk
bg:
	aw = g + 25488736
	goto d
bh:
	aw = g + 25488740
	goto d
bi:
	aw = g + 25488744
	goto d
bj:
	aw = g + 25488748
	goto d
}
func Fn9800(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var hs, b, ht, hu, at, V, cv, hv, cw, bi, cx, bj, bk, hw, cy, hx int32
	var j, cz, bl, cA, au, bm, hy, cB, av, hz, hA, hB, hC, cC, bn, hD int32
	var u, bo, hE, cD, bp, bq, br, cE, cF, cG, bs, cH, bt, cI, g, hF int32
	var hG, hH, hI, hJ, hK, cJ, cK, bu, cL, aw, hL, hM, cM, cN, cO, hN int32
	var v, cP, hO, cQ, cR, hP, hQ, hR, cS, hS, cT, hT, cU, hU, cV, hV int32
	var w, cW, hW, cX, hX, hY, hZ, h0, cY, W, h1, h2, h3, bv, cZ, c0 int32
	var c1, c2, h4, c3, h5, x, c4, h6, c5, h7, h8, h9, ia, ib, ic, id int32
	var c6, c7, c8, c9, ax, X, k, bw, ay, p, az, da, ie, ig, ih, aA int32
	var ii, ij, db, dc, dd, bx, by, de, bz, bA, bB, bC, bD, ik, df, dg int32
	var dh, di, dj, aB, d, dk, l, il, im, aC, in, io, dl, dm, dn, bE int32
	var bF, do, bG, bH, bI, bJ, bK, ip, dp, dq, dr, ds, dt, aD, i, iq int32
	var ir, h, Y, aE, is, du, dv, dw, it, iu, bL, dx, iv, dy, dz, dA int32
	var iw, ix, bM, dB, iy, dC, dD, dE, iz, iA, bN, dF, iB, dG, bO, bP int32
	var iC, iD, dH, iE, e, iF, iG, Z, iH, dI, iI, dJ, iJ, dK, dL, dM int32
	var dN, iK, dO, iL, dP, iM, y, dQ, iN, dR, iO, iP, iQ, iR, aF, iS int32
	var aa, dS, iT, dT, bQ, dU, iU, iV, iW, bR, dV, dW, aG, iX, iY, dX int32
	var iZ, dY, dZ, i0, z, d0, i1, d1, d2, i2, i3, i4, d3, i5, d4, i6 int32
	var d5, i7, d6, i8, A, d7, i9, d8, ja, jb, jc, jd, je, jf, jg, jh int32
	var ji, jj, jk, jl, B, jm, jn, d9, ea, eb, jo, jp, bS, aH, jq, ec int32
	var jr, js, jt, ed, ee, ef, ju, jv, bT, aI, jw, eg, jx, jy, jz, eh int32
	var ei, ej, jA, jB, bU, aJ, jC, ek, jD, jE, jF, el, em, en, jG, eo int32
	var jH, ep, jI, C, eq, jJ, er, jK, jL, jM, jN, jO, jP, jQ, c, jR int32
	var jS, ab, aK, jT, D, es, jU, et, bV, eu, jV, ev, jW, ew, jX, ex int32
	var ey, ez, aL, jY, jZ, eA, j0, eB, eC, j1, E, eD, j2, eE, eF, j3 int32
	var j4, j5, eG, j6, eH, j7, eI, j8, eJ, j9, F, eK, ka, eL, kb, kc int32
	var kd, ke, aM, bW, kf, kg, ac, bX, kh, ad, ki, eM, kj, eN, kk, eO int32
	var eP, eQ, aN, kl, km, eR, kn, eS, eT, ko, G, eU, kp, eV, eW, kq int32
	var kr, ks, kt, eX, ku, eY, eZ, kv, e0, kw, e1, kx, H, e2, ky, e3 int32
	var kz, kA, kB, kC, I, aO, J, kD, e4, kE, e5, kF, e6, e7, e8, e9 int32
	var kG, fa, kH, fb, kI, K, fc, kJ, fd, kK, kL, kM, kN, kO, q, fe int32
	var aP, kP, kQ, kR, ff, kS, aQ, kT, kU, fg, kV, kW, fh, L, fi, fj int32
	var bY, kX, fk, fl, kY, ae, fm, kZ, fn, k0, k1, k2, k3, k4, fo, af int32
	var fp, fq, k5, k6, k7, bZ, b0, b1, aR, fr, fs, k8, ft, k9, fu, la int32
	var N, fv, lb, fw, lc, ld, le, lf, fx, fy, fz, fA, fB, fC, fD, lg int32
	var fE, lh, O, fF, li, fG, lj, lk, ll, lm, ln, o, fH, f, lo, fI int32
	var lp, lq, lr, fJ, ls, n, r, fK, b2, lt, lu, aS, s, lv, fL, aT int32
	var b3, t, fM, lw, lx, ag, b4, fN, ly, fO, b5, fP, aU, aV, lz, fQ int32
	var lA, lB, fR, b6, fS, b7, P, lC, fT, lD, fU, Q, lE, b8, fV, fW int32
	var lF, aW, fX, lG, b9, lH, fY, lI, lJ, fZ, f0, ca, lK, lL, aX, aY int32
	var lM, cb, lN, lO, lP, lQ, lR, lS, lT, lU, lV, lW, cc, lX, lY, f1 int32
	var lZ, f2, f3, l4, f4, f5, ah, f6, l5, f7, l6, l7, R, f8, l8, f9 int32
	var l9, aZ, ga, gb, gc, ma, mb, mc, gd, md, me, ge, gf, mf, mg, gg int32
	var gh, mh, ai, gi, mi, gj, mj, mk, ml, mm, mn, aj, a0, gk, gl, gm int32
	var gn, mo, gp, mp, S, gq, mq, gr, mr, ms, mt, mu, mv, gs, a1, a2 int32
	var ak, mw, cd, gt, gu, mx, a3, gv, my, ce, mz, gw, mA, mB, gx, gy int32
	var cf, gz, cg, gA, gB, mC, a4, ch, a5, mD, mE, mF, mG, mH, mI, mJ int32
	var mK, mL, mM, mN, ci, mO, mP, gC, mQ, gD, gE, mR, gF, gG, a6, a7 int32
	var a8, gH, mS, gI, mT, al, am, cj, an, gJ, T, ao, a9, ap, ck, ba int32
	var mU, mV, cl, gK, gL, gM, mW, bb, gN, mX, cm, mY, gO, mZ, m0, gP int32
	var gQ, cn, gR, gS, m1, co, gT, gU, gV, m2, bc, cp, bd, m3, m4, m5 int32
	var m6, be, bf, m7, m8, m9, na, nb, nc, nd, ne, nf, gW, gX, ng, nh int32
	var gY, gZ, bg, ni, nj, nk, nl, cq, nm, cr, g0, nn, g1, no, bh, g2 int32
	var np, cs, nq, g3, nr, ns, g4, g5, g6, aq, nt, nu, nv, nw, nx, g7 int32
	var g8, ny, U, g9, ha, nz, ar, hb, nA, nB, nC, nD, nE, nF, nG, nH int32
	var nI, hc, nJ, nK, nL, nM, hd, he, hf, hg, hh, nN, hi, hj, nO, as int32
	var nP, hk, nQ, hl, nR, nS, nT, nU, nV, nW, nX, hm, hn, nY, nZ, ho int32
	var n0, n1, n2, ct, hp, hq, hr, n3, cu, n4 int32
	var n5, n6, n7, n8, n9 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = hv, hL, ic, iX, jg, jk, js, jy, jE, jP, jY, kl, lQ, md, mf, mH
	_, _ = m9, nB
	hs = m.G0
	b = hs - 48
	m.G0 = b
	ht = Fn11253(m)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = ht
	at = *(*int32)(unsafe.Add(a, _consts[27]))
	if at == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, _consts[28]))
	if V != 0 {
		goto ag
	}
ah:
	if l1 == 0 {
		goto ai
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(at)+32))
	if c6 == 0 {
		goto b
	}
	c7 = c6
	c8 = at
aj:
	c9 = l2 & 2
	ax = 0
	X = ax
	k = c7
	bw = ax
	ay = ax
	p = ax
	az = c8
ak:
	if l3 <= ay {
		goto al
	}
	da = 0
am:
	if da != 0 {
		goto b
	}
	ie = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if ie != 0 {
		goto an
	}
	ig = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if ig != 0 {
		aB = k
		goto j
	}
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(k)+24)))
	if ih != 8 {
		aB = k
		goto j
	}
	aA = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ii = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	ij = *(*int32)(unsafe.Add(a, _consts[29]))
	if ii != ij {
		aB = k
		goto j
	}
	db = *(*int32)(unsafe.Add(a, uint32(k)+32))
	dc = *(*int32)(unsafe.Add(a, uint32(aA)+128))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+128))
	if dd != 0 {
		goto ao
	}
	dh = aA
	di = db
ap:
	dj = *(*int32)(unsafe.Add(a, uint32(dh)+48))
	*(*int32)(unsafe.Add(a, uint32(dj)+32)) = di
	aB = dj
j:
	d = aB
aq:
	dk = *(*int32)(unsafe.Add(a, uint32(d)+24))
	l = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if l == 0 {
		goto ar
	}
	if dk&16777216 == 0 {
		i = l
		goto A
	}
	il = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if il != 0 {
		aD = l
		goto k
	}
	im = int32(*(*uint8)(unsafe.Add(a, uint32(l)+24)))
	if im != 8 {
		aD = l
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l)+16))
	in = *(*int32)(unsafe.Add(a, uint32(aC)+16))
	io = *(*int32)(unsafe.Add(a, _consts[29]))
	if in != io {
		aD = l
		goto k
	}
	dl = *(*int32)(unsafe.Add(a, uint32(l)+32))
	dm = *(*int32)(unsafe.Add(a, uint32(aC)+128))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+128))
	if dn != 0 {
		goto as
	}
	dr = aC
	ds = dl
at:
	dt = *(*int32)(unsafe.Add(a, uint32(dr)+48))
	*(*int32)(unsafe.Add(a, uint32(dt)+32)) = ds
	aD = dt
k:
	i = aD
A:
	iq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(iq))))
	if ir == 1 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(h)+24)))
	if Y&252 != 204 {
		goto c
	}
	aE = 0
	is = base.B2i32(Y == 204)
	if Y == 204 {
		bO = aE
		bP = aE
		goto B
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(h)+25)))
	dv = h + 4
	dw = 0
	if base.I32_popcnt(du) != 1 {
		bL = dw
		goto C
	}
	switch base.I32_ctz(du) {
	case 0:
		goto au
	case 1, 2, 3:
		goto av
	default:
		bL = dw
	}
C:
	dx = bL
aw:
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(dx)+8)))
	if iv == 0 {
		goto c
	}
	if uint32(Y) < 206 {
		bO = aE
		bP = 0
		goto B
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(h)+26)))
	dz = h + 8
	dA = 0
	if base.I32_popcnt(dy) != 1 {
		bM = dA
		goto D
	}
	switch base.I32_ctz(dy) {
	case 0:
		goto ax
	case 1, 2, 3:
		goto ay
	default:
		bM = dA
	}
D:
	dB = bM
az:
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(dB)+8)))
	if iy == 0 {
		goto c
	}
	if Y == 207 {
		goto aA
	}
	dG = aE
aB:
	bO = dG
	bP = 1
B:
	iC = *(*int32)(unsafe.Add(a, _consts[30]))
	iD = *(*int32)(unsafe.Add(a, uint32(h)+16))
	dH = *(*int32)(unsafe.Add(a, uint32(iC+iD<<2)))
	if az != 0 {
		goto aC
	}
aD:
	e = Fn11253(m)
	a = m.M
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	Fn11264(m, e)
	a = m.M
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(dH)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+4)))
	if iH&64 != 0 {
		goto aE
	}
	iI = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = iI + 1
	dJ = 262
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dJ
	iJ = *(*int32)(unsafe.Add(a, uint32(b)))
	dK = iJ
	dL = dJ
aF:
	dM = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dN = 1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = dM + dN
	iK = *(*int32)(unsafe.Add(a, _consts[31]))
	dO = *(*int32)(unsafe.Add(a, uint32(iK)+8))
	iL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dP = dM * 24
	iM = *(*int32)(unsafe.Add(a, uint32(e)+16))
	y = dP + iM
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = dL
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = iL
	*(*int32)(unsafe.Add(a, uint32(y))) = dK
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = dO
	dQ = *(*int32)(unsafe.Add(a, uint32(dO)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = dQ
	iN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dR = (dQ | iN) << 2
	iO = *(*int32)(unsafe.Add(a, uint32(e)+16))
	iP = *(*int32)(unsafe.Add(a, uint32(dR+iO)))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = iP
	iQ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(iQ+dR))) = dP
	iR = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = iR + dN
	aF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aF == 0 {
		goto l
	}
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if iS == 1 {
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(aF)+104))
	dS = *(*int32)(unsafe.Add(a, uint32(d)))
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(dS)+24)))
	if iT == 149 {
		goto aG
	}
	bQ = dS + 20
E:
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	dU = *(*int32)(unsafe.Add(a, uint32(bQ)))
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+4)))
	if iU&64 == 0 {
		goto aH
	}
	bR = 6
	dV = aa
aI:
	dW = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aG = 1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = dW + aG
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bR
	iX = 25641176
	iY = *(*int32)(unsafe.Add(a, _consts[31]))
	dX = *(*int32)(unsafe.Add(a, uint32(iY)))
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dY = 24
	dZ = dW * dY
	i0 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	z = dZ + i0
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = bR
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = iZ
	*(*int32)(unsafe.Add(a, uint32(z))) = dV
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = dX
	d0 = *(*int32)(unsafe.Add(a, uint32(dX)+8))
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = d0
	i1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	d1 = 2
	d2 = (d0 | i1) << (uint(d1) % 32)
	i2 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	i3 = *(*int32)(unsafe.Add(a, uint32(d2+i2)))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = i3
	i4 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(i4+d2))) = dZ
	d3 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = d3 + aG
	i5 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = i5 + aG
	d4 = 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d4
	*(*int32)(unsafe.Add(a, uint32(b))) = dU
	i6 = *(*int32)(unsafe.Add(a, _consts[31]))
	d5 = *(*int32)(unsafe.Add(a, uint32(i6)+4))
	i7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d6 = d3 * dY
	i8 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	A = d6 + i8
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = d4
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = i7
	*(*int32)(unsafe.Add(a, uint32(A))) = dU
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = d5
	d7 = *(*int32)(unsafe.Add(a, uint32(d5)+8))
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = d7
	i9 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	d8 = (d7 | i9) << (uint(d1) % 32)
	ja = *(*int32)(unsafe.Add(a, uint32(e)+16))
	jb = *(*int32)(unsafe.Add(a, uint32(d8+ja)))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = jb
	jc = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(jc+d8))) = d6
	jd = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = jd + aG
	if X == 0 {
		goto l
	}
	je = *(*int32)(unsafe.Add(a, _consts[31]))
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	jg = Fn11308(m, X, jf)
	a = m.M
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	ji = *(*int32)(unsafe.Add(a, _consts[31]))
	jj = *(*int32)(unsafe.Add(a, uint32(ji)+4))
	jk = Fn11308(m, X, jj)
	a = m.M
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
l:
	if c9 == 0 {
		goto aJ
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	jO = *(*int32)(unsafe.Add(a, uint32(l0)))
	jP = Fn11301(m, jO, b)
	a = m.M
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
c:
	c = Fn11253(m)
	a = m.M
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	Fn11264(m, c)
	a = m.M
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	ab = 0
	if i == ab {
		I = ab
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if aK == 0 {
		goto F
	}
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if jT == 1 {
		goto F
	}
	D = *(*int32)(unsafe.Add(a, uint32(aK)+104))
	es = *(*int32)(unsafe.Add(a, uint32(i)))
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(es)+24)))
	if jU == 149 {
		goto aL
	}
	bV = es + 20
G:
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	eu = *(*int32)(unsafe.Add(a, uint32(bV)))
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	if jV&64 != 0 {
		goto aM
	}
	jW = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = jW + 1
	ew = 262
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ew
	jX = *(*int32)(unsafe.Add(a, uint32(b)))
	ex = jX
	ey = ew
aN:
	ez = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aL = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ez + aL
	jY = 25641176
	jZ = *(*int32)(unsafe.Add(a, _consts[31]))
	eA = *(*int32)(unsafe.Add(a, uint32(jZ)))
	j0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eB = 24
	eC = ez * eB
	j1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	E = eC + j1
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = ey
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = j0
	*(*int32)(unsafe.Add(a, uint32(E))) = ex
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = eA
	eD = *(*int32)(unsafe.Add(a, uint32(eA)+8))
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = eD
	j2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eE = 2
	eF = (eD | j2) << (uint(eE) % 32)
	j3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	j4 = *(*int32)(unsafe.Add(a, uint32(eF+j3)))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = j4
	j5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(j5+eF))) = eC
	eG = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = eG + aL
	j6 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = j6 + aL
	eH = 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eH
	*(*int32)(unsafe.Add(a, uint32(b))) = eu
	j7 = *(*int32)(unsafe.Add(a, _consts[31]))
	eI = *(*int32)(unsafe.Add(a, uint32(j7)+4))
	j8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eJ = eG * eB
	j9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	F = eJ + j9
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = eH
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = j8
	*(*int32)(unsafe.Add(a, uint32(F))) = eu
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = eI
	eK = *(*int32)(unsafe.Add(a, uint32(eI)+8))
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = eK
	ka = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eL = (eK | ka) << (uint(eE) % 32)
	kb = *(*int32)(unsafe.Add(a, uint32(c)+16))
	kc = *(*int32)(unsafe.Add(a, uint32(eL+kb)))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = kc
	kd = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(kd+eL))) = eJ
	ke = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ke + aL
	I = D
e:
	if bw&1 != 0 {
		goto H
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	J = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	if J == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(J)+4)))
	if kD&64 != 0 {
		goto aO
	}
	kE = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = kE + 1
	e5 = 262
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e5
	kF = *(*int32)(unsafe.Add(a, uint32(b)))
	e6 = kF
	e7 = e5
aP:
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	e9 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e8 + e9
	kG = *(*int32)(unsafe.Add(a, _consts[31]))
	fa = *(*int32)(unsafe.Add(a, uint32(kG)+8))
	kH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fb = e8 * 24
	kI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	K = fb + kI
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = e7
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = kH
	*(*int32)(unsafe.Add(a, uint32(K))) = e6
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = fa
	fc = *(*int32)(unsafe.Add(a, uint32(fa)+8))
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = fc
	kJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fd = (fc | kJ) << 2
	kK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	kL = *(*int32)(unsafe.Add(a, uint32(fd+kK)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = kL
	kM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(kM+fd))) = fb
	kN = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = kN + e9
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if kO == 8 {
		goto aQ
	}
	fo = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	if fo == 0 {
		goto aR
	}
	af = *(*int32)(unsafe.Add(a, uint32(fo)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	fp = 28
	fq = 12
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(af)+4)))
	if k5&64 != 0 {
		bZ = af
		b0 = fq
		b1 = fp
		aR = 6
		goto I
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = k6 + 1
	k7 = *(*int32)(unsafe.Add(a, uint32(b)))
	bZ = k7
	b0 = fq
	b1 = fp
	aR = 262
I:
	fr = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fs = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = fr + fs
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aR
	k8 = *(*int32)(unsafe.Add(a, _consts[31]))
	ft = *(*int32)(unsafe.Add(a, uint32(k8+b0)))
	k9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fu = fr * 24
	la = *(*int32)(unsafe.Add(a, uint32(c)+16))
	N = fu + la
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = k9
	*(*int32)(unsafe.Add(a, uint32(N))) = bZ
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = ft
	fv = *(*int32)(unsafe.Add(a, uint32(ft)+8))
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = fv
	lb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fw = (fv | lb) << 2
	lc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ld = *(*int32)(unsafe.Add(a, uint32(fw+lc)))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ld
	le = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(le+fw))) = fu
	lf = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = lf + fs
	fx = b1
aS:
	fy = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fz = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = fy + fz
	fA = *(*int32)(unsafe.Add(a, _consts[31]))
	fB = *(*int32)(unsafe.Add(a, uint32(fA+fx)))
	fC = 6
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fC
	*(*int32)(unsafe.Add(a, uint32(b))) = fB
	fD = *(*int32)(unsafe.Add(a, uint32(fA)+20))
	lg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fE = fy * 24
	lh = *(*int32)(unsafe.Add(a, uint32(c)+16))
	O = fE + lh
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = fC
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = lg
	*(*int32)(unsafe.Add(a, uint32(O))) = fB
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = fD
	fF = *(*int32)(unsafe.Add(a, uint32(fD)+8))
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = fF
	li = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fG = (fF | li) << 2
	lj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	lk = *(*int32)(unsafe.Add(a, uint32(fG+lj)))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = lk
	ll = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(ll+fG))) = fE
	lm = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = lm + fz
aR:
	if c9 != 0 {
		goto m
	}
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if ln == 4 {
		goto m
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if o == 0 {
		goto aT
	}
	fH = 1
	f = Fn11257(m, o)
	a = m.M
	lo = m.ExcPending
	if lo != 0 {
		goto a
	}
	if f == 0 {
		cu = fH
		goto n
	}
	fI = 1
	lp = Fn11261(m, f, fI, fI)
	a = m.M
	lq = m.ExcPending
	if lq != 0 {
		goto a
	}
	if lp == -1 {
		goto aU
	}
	fJ = d + 48
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	ls = *(*int32)(unsafe.Add(a, uint32(f)+16))
	n = *(*int32)(unsafe.Add(a, uint32(f)+20))
	r = ls + n<<4
	fK = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	if lt != 2 {
		al = fK
		am = fJ
		cj = r
		an = n
		goto J
	}
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(b2)+6)))
	if lu&4 != 0 {
		al = fK
		am = fJ
		cj = r
		an = n
		goto J
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b2)+20))
	if uint32(o) < uint32(aS) {
		goto aV
	}
	s = aS
aW:
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+26)))
	if lv&16 != 0 {
		goto aX
	}
	if aS != 0 {
		goto aY
	}
	a6 = 0
	a7 = r
	a8 = n
o:
	gH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	mS = *(*int32)(unsafe.Add(a, uint32(gH)+60))
	gI = 4
	mT = *(*int32)(unsafe.Add(a, uint32(gH)+44))
	al = a6
	am = d + mS<<(uint(gI)%32) + mT<<(uint(gI)%32) + 48
	cj = a7
	an = a8
J:
	if uint32(al) < uint32(o) {
		goto aZ
	}
	bg = an
a0:
	ni = *(*int32)(unsafe.Add(a, uint32(f)+24))
	nj = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ni + (bg - nj)
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = bg
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = bg
	nk = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(nk)+24)) = o
a1:
	nl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+27)))
	if nl&8 == 0 {
		goto p
	}
	cq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	nm = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+5)))
	if nm&64 == 0 {
		goto p
	}
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+32))
	g0 = 18
	nn = *(*int32)(unsafe.Add(a, uint32(cq)+20))
	if cr == 0 {
		goto K
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(cr)+20))
	if g1 == 0 {
		goto K
	}
	no = *(*int32)(unsafe.Add(a, uint32(cr)+16))
	bh = no
	g2 = g1 << 4
a2:
	np = int32(*(*uint8)(unsafe.Add(a, uint32(bh+8))))
	if np == 0 {
		goto q
	}
	cs = *(*int32)(unsafe.Add(a, uint32(bh)))
	nq = *(*int32)(unsafe.Add(a, uint32(cs)+20))
	if nq != nn+1 {
		goto q
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	nr = *(*int32)(unsafe.Add(a, uint32(g3)+12))
	if nr != g0 {
		goto q
	}
	ns = Fn27942(m, g3+16, 8600287, g0)
	a = m.M
	if ns == 0 {
		g6 = cs
		goto a3
	}
q:
	g4 = 16
	g5 = g2 - g4
	if g5 != 0 {
		bh = bh + g4
		g2 = g5
		goto a2
	}
K:
	g6 = 0
a3:
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	nt = *(*int32)(unsafe.Add(a, uint32(aq)))
	if uint32(nt) < 2 {
		goto L
	}
	nu = Fn11278(m, aq)
	a = m.M
	nv = m.ExcPending
	if nv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = nu
	nw = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+4)))
	if nw&64 != 0 {
		goto L
	}
	nx = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = nx - 1
L:
	g7 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+20))
	if g8 == 0 {
		goto p
	}
	ny = *(*int32)(unsafe.Add(a, uint32(g7)+16))
	U = ny
	g9 = g8 * 24
a4:
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(U+8))))
	if ha != 0 {
		goto a5
	}
a6:
	he = 24
	hf = g9 - he
	if hf != 0 {
		U = U + he
		g9 = hf
		goto a4
	}
p:
	hg = *(*int32)(unsafe.Add(a, uint32(c)+20))
	hh = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = hg + hh
	nN = *(*int32)(unsafe.Add(a, _consts[31]))
	hi = *(*int32)(unsafe.Add(a, uint32(nN)+32))
	n9 = *(*int64)(unsafe.Add(a, uint32(b)))
	hj = hg * 24
	nO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	as = hj + nO
	nP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = nP
	*(*int64)(unsafe.Add(a, uint32(as))) = n9
	*(*int32)(unsafe.Add(a, uint32(as)+20)) = hi
	hk = *(*int32)(unsafe.Add(a, uint32(hi)+8))
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = hk
	nQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hl = (hk | nQ) << 2
	nR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	nS = *(*int32)(unsafe.Add(a, uint32(hl+nR)))
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = nS
	nT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(nT+hl))) = hj
	nU = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = nU + hh
m:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	nV = *(*int32)(unsafe.Add(a, uint32(l0)))
	nW = Fn11303(m, nV, b)
	a = m.M
	nX = m.ExcPending
	if nX != 0 {
		goto a
	}
	if nW == -1 {
		goto M
	}
	hm = c
	hn = ay + 1
a7:
	nY = *(*int32)(unsafe.Add(a, _consts[32]))
	if nY != 0 {
		goto b
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if nZ&196608 != 131072 {
		goto d
	}
	if (bw|base.B2i32(i == 0))&1 != 0 {
		goto d
	}
	ho = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if ho == 0 {
		goto d
	}
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(ho))))
	if n0 == 1 {
		goto d
	}
	n1 = *(*int32)(unsafe.Add(a, uint32(i)))
	n2 = int32(*(*uint8)(unsafe.Add(a, uint32(n1)+24)))
	if n2 != 73 {
		goto d
	}
	ct = d
	hp = 1
	hq = p
	hr = az
a8:
	if ct != 0 {
		X = hm
		k = ct
		bw = hp
		ay = hn
		p = hq
		az = hr
		goto ak
	}
b:
	m.G0 = b + 48
	return
a:
	return
ag:
	cv = *(*int32)(unsafe.Add(a, _consts[33]))
	hv = 25637292
	*(*int64)(unsafe.Add(a, _consts[28])) = -4294967296
	cw = *(*int32)(unsafe.Add(a, _consts[28]))
	if cw != 0 {
		j = cw
		goto r
	}
	bi = 0
	cx = *(*int32)(unsafe.Add(a, _consts[27]))
	if cx == bi {
		j = bi
		goto r
	}
	bj = cx
a9:
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	if bk != 0 {
		goto ba
	}
bb:
	cy = *(*int32)(unsafe.Add(a, uint32(bj)+32))
	if cy != 0 {
		bj = cy
		goto a9
	}
	j = bi
r:
	cz = *(*int32)(unsafe.Add(a, _consts[33]))
	if cz != -1 {
		u = cz
		goto s
	}
	bl = 0
	cA = *(*int32)(unsafe.Add(a, _consts[27]))
	if cA == bl {
		u = bl
		goto s
	}
	au = cA
bc:
	bm = *(*int32)(unsafe.Add(a, uint32(au)+12))
	if bm != 0 {
		goto bd
	}
be:
	cB = *(*int32)(unsafe.Add(a, uint32(au)+32))
	if cB != 0 {
		au = cB
		goto bc
	}
	u = bl
s:
	if j == 0 {
		goto N
	}
	if j == V {
		goto bf
	}
	bo = *(*int32)(unsafe.Add(a, uint32(j)+12))
	hE = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if bo != hE {
		goto O
	}
	cD = 16
	bp = 0
	if bo == bp {
		bt = bp
		goto P
	}
	bq = j + cD
	br = V + cD
	cE = bo
bg:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if cF == cG {
		goto bh
	}
	bt = cF - cG
P:
	cI = base.B2i32(bt == 0)
bi:
	if cI == 0 {
		goto O
	}
	if cv == u {
		goto N
	}
O:
	g = Fn11253(m)
	a = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	Fn11264(m, g)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if hH&64 != 0 {
		goto bj
	}
	hI = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = hI + 1
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hK = *(*int32)(unsafe.Add(a, uint32(b)))
	cJ = hK
	cK = hJ
	bu = 262
bk:
	cL = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aw = 1
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = cL + aw
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bu
	hL = 25641176
	hM = *(*int32)(unsafe.Add(a, _consts[31]))
	cM = *(*int32)(unsafe.Add(a, uint32(hM)))
	cN = 24
	cO = cL * cN
	hN = *(*int32)(unsafe.Add(a, uint32(g)+16))
	v = cO + hN
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = bu
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = cK
	*(*int32)(unsafe.Add(a, uint32(v))) = cJ
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = cM
	cP = *(*int32)(unsafe.Add(a, uint32(cM)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = cP
	hO = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cQ = 2
	cR = (cP | hO) << (uint(cQ) % 32)
	hP = *(*int32)(unsafe.Add(a, uint32(g)+16))
	hQ = *(*int32)(unsafe.Add(a, uint32(cR+hP)))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = hQ
	hR = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(hR+cR))) = cO
	cS = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = cS + aw
	hS = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = hS + aw
	cT = 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cT
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	hT = *(*int32)(unsafe.Add(a, _consts[31]))
	cU = *(*int32)(unsafe.Add(a, uint32(hT)+4))
	hU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cV = cS * cN
	hV = *(*int32)(unsafe.Add(a, uint32(g)+16))
	w = cV + hV
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = cT
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = hU
	*(*int32)(unsafe.Add(a, uint32(w))) = u
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = cU
	cW = *(*int32)(unsafe.Add(a, uint32(cU)+8))
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = cW
	hW = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cX = (cW | hW) << (uint(cQ) % 32)
	hX = *(*int32)(unsafe.Add(a, uint32(g)+16))
	hY = *(*int32)(unsafe.Add(a, uint32(cX+hX)))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(hZ+cX))) = cV
	h0 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = h0 + aw
	cY = *(*int32)(unsafe.Add(a, _consts[31]))
	W = *(*int32)(unsafe.Add(a, uint32(cY)+332))
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(W)+4)))
	if h1&64 == 0 {
		goto bl
	}
	bv = 6
	cZ = W
bm:
	c0 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	c1 = 1
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = c0 + c1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bv
	c2 = *(*int32)(unsafe.Add(a, uint32(cY)+8))
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c3 = c0 * 24
	h5 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	x = c3 + h5
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = bv
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = h4
	*(*int32)(unsafe.Add(a, uint32(x))) = cZ
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = c2
	c4 = *(*int32)(unsafe.Add(a, uint32(c2)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = c4
	h6 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c5 = (c4 | h6) << 2
	h7 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	h8 = *(*int32)(unsafe.Add(a, uint32(c5+h7)))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = h8
	h9 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(h9+c5))) = c3
	ia = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ia + c1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	ib = *(*int32)(unsafe.Add(a, uint32(l0)))
	ic = Fn11301(m, ib, b)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
N:
	*(*int32)(unsafe.Add(a, _consts[33])) = cv
	*(*int32)(unsafe.Add(a, _consts[28])) = V
	goto ah
bn:
	hx = *(*int32)(unsafe.Add(a, uint32(bk)+104))
	j = hx
	goto r
ba:
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if hw != 1 {
		goto bn
	}
	goto bb
bo:
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if av == 0 {
		goto bp
	}
	hA = *(*int32)(unsafe.Add(a, _consts[34]))
	if hA == 0 {
		goto t
	}
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(av)+24)))
	if hB != 149 {
		goto t
	}
	hC = *(*int32)(unsafe.Add(a, uint32(av)+20))
	if hC != 0 {
		goto t
	}
	cC = *(*int32)(unsafe.Add(a, _consts[35]))
	if cC != 0 {
		bn = cC
		goto Q
	}
t:
	bn = av
Q:
	hD = *(*int32)(unsafe.Add(a, uint32(bn)+20))
	u = hD
	goto s
bd:
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	if hy != 1 {
		goto bo
	}
	goto be
bp:
	hz = *(*int32)(unsafe.Add(a, uint32(bm)+68))
	bn = hz
	goto Q
bf:
	cI = 1
	goto bi
bh:
	bs = 1
	cH = cE - bs
	if cH != 0 {
		bq = bq + bs
		br = br + bs
		cE = cH
		goto bg
	}
	bt = bp
	goto P
bj:
	cJ = j
	cK = 0
	bu = 6
	goto bk
bl:
	h2 = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = h2 + 1
	h3 = *(*int32)(unsafe.Add(a, uint32(b)))
	bv = 262
	cZ = h3
	goto bm
ai:
	c7 = at
	c8 = 0
	goto aj
M:
	Fn11314(m, c)
	a = m.M
	n4 = m.ExcPending
	if n4 != 0 {
		goto a
	}
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cu
	goto M
bq:
	Fn11796(m, b)
	a = m.M
	n3 = m.ExcPending
	if n3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 23159960
	cu = 7
	goto n
al:
	da = l3
	goto am
an:
	d = k
	goto aq
ao:
	by = aA
	bz = db
	bB = dc
	bD = dd
	bx = by
	de = bz
	bA = bB
	bC = bD
br:
	ik = *(*int32)(unsafe.Add(a, uint32(bx)+48))
	*(*int32)(unsafe.Add(a, uint32(ik)+32)) = de
	df = *(*int32)(unsafe.Add(a, uint32(bx)+48))
	dg = *(*int32)(unsafe.Add(a, uint32(bC)+128))
	if dg != 0 {
		by = bA
		bz = df
		bB = bC
		bD = dg
		bx = by
		de = bz
		bA = bB
		bC = bD
		goto br
	}
	dh = bA
	di = df
	goto ap
ar:
	if dk&131072 == 0 {
		goto b
	}
	i = 0
	goto A
as:
	bF = aC
	bG = dl
	bI = dm
	bK = dn
	bE = bF
	do = bG
	bH = bI
	bJ = bK
bs:
	ip = *(*int32)(unsafe.Add(a, uint32(bE)+48))
	*(*int32)(unsafe.Add(a, uint32(ip)+32)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(bE)+48))
	dq = *(*int32)(unsafe.Add(a, uint32(bJ)+128))
	if dq != 0 {
		bF = bH
		bG = dp
		bI = bJ
		bK = dq
		bE = bF
		do = bG
		bH = bI
		bJ = bK
		goto bs
	}
	dr = bH
	ds = dp
	goto at
av:
	iu = *(*int32)(unsafe.Add(a, uint32(dv)))
	bL = d + iu
	goto C
au:
	it = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = it
	goto aw
ay:
	ix = *(*int32)(unsafe.Add(a, uint32(dz)))
	bM = d + ix
	goto D
ax:
	iw = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = iw
	goto az
aA:
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(h)+53)))
	dD = h + 32
	dE = 0
	if base.I32_popcnt(dC) != 1 {
		bN = dE
		goto R
	}
	switch base.I32_ctz(dC) {
	case 0:
		goto bt
	case 1, 2, 3:
		goto bu
	default:
		bN = dE
	}
R:
	dF = bN
bv:
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(dF)+8)))
	if iB == 0 {
		goto c
	}
	dG = 1
	goto aB
bu:
	iA = *(*int32)(unsafe.Add(a, uint32(dD)))
	bN = d + iA
	goto R
bt:
	iz = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = iz
	goto bv
aC:
	iE = *(*int32)(unsafe.Add(a, uint32(az)+12))
	if iE == dH {
		goto c
	}
	goto aD
aE:
	dI = 6
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dI
	dK = Z
	dL = dI
	goto aF
aG:
	dT = *(*int32)(unsafe.Add(a, _consts[35]))
	if dT == 0 {
		bQ = aF + 112
		goto E
	}
	bQ = dT + 20
	goto E
aH:
	iV = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = iV + 1
	iW = *(*int32)(unsafe.Add(a, uint32(b)))
	bR = 262
	dV = iW
	goto aI
aJ:
	B = Fn11253(m)
	a = m.M
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	Fn11264(m, B)
	a = m.M
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	if is == 0 {
		goto bw
	}
bx:
	if bP != 0 {
		goto by
	}
bz:
	if bO != 0 {
		goto bA
	}
bB:
	el = *(*int32)(unsafe.Add(a, uint32(e)+20))
	em = 1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = el + em
	en = 775
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = en
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	jG = *(*int32)(unsafe.Add(a, _consts[31]))
	eo = *(*int32)(unsafe.Add(a, uint32(jG)+32))
	jH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ep = el * 24
	jI = *(*int32)(unsafe.Add(a, uint32(e)+16))
	C = ep + jI
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = en
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = jH
	*(*int32)(unsafe.Add(a, uint32(C))) = B
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = eo
	eq = *(*int32)(unsafe.Add(a, uint32(eo)+8))
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = eq
	jJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	er = (eq | jJ) << 2
	jK = *(*int32)(unsafe.Add(a, uint32(e)+16))
	jL = *(*int32)(unsafe.Add(a, uint32(er+jK)))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = jL
	jM = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(jM+er))) = ep
	jN = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = jN + em
	goto aK
bw:
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+25)))
	ea = h + 4
	eb = 0
	if base.I32_popcnt(d9) != 1 {
		bS = eb
		goto S
	}
	switch base.I32_ctz(d9) {
	case 0:
		goto bC
	case 1, 2, 3:
		goto bD
	default:
		bS = eb
	}
S:
	aH = bS
bE:
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+9)))
	if jq != 0 {
		goto bF
	}
bG:
	js = Fn11301(m, B, aH)
	a = m.M
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	goto bx
bD:
	jp = *(*int32)(unsafe.Add(a, uint32(ea)))
	bS = d + jp
	goto S
bC:
	jo = *(*int32)(unsafe.Add(a, uint32(ea)))
	aH = jo
	goto bE
bF:
	ec = *(*int32)(unsafe.Add(a, uint32(aH)))
	jr = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = jr + 1
	goto bG
by:
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(h)+26)))
	ee = h + 8
	ef = 0
	if base.I32_popcnt(ed) != 1 {
		bT = ef
		goto T
	}
	switch base.I32_ctz(ed) {
	case 0:
		goto bH
	case 1, 2, 3:
		goto bI
	default:
		bT = ef
	}
T:
	aI = bT
bJ:
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+9)))
	if jw != 0 {
		goto bK
	}
bL:
	jy = Fn11301(m, B, aI)
	a = m.M
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	goto bz
bI:
	jv = *(*int32)(unsafe.Add(a, uint32(ee)))
	bT = d + jv
	goto T
bH:
	ju = *(*int32)(unsafe.Add(a, uint32(ee)))
	aI = ju
	goto bJ
bK:
	eg = *(*int32)(unsafe.Add(a, uint32(aI)))
	jx = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = jx + 1
	goto bL
bA:
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(h)+53)))
	ei = h + 32
	ej = 0
	if base.I32_popcnt(eh) != 1 {
		bU = ej
		goto U
	}
	switch base.I32_ctz(eh) {
	case 0:
		goto bM
	case 1, 2, 3:
		goto bN
	default:
		bU = ej
	}
U:
	aJ = bU
bO:
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+9)))
	if jC != 0 {
		goto bP
	}
bQ:
	jE = Fn11301(m, B, aJ)
	a = m.M
	jF = m.ExcPending
	if jF != 0 {
		goto a
	}
	goto bB
bN:
	jB = *(*int32)(unsafe.Add(a, uint32(ei)))
	bU = d + jB
	goto U
bM:
	jA = *(*int32)(unsafe.Add(a, uint32(ei)))
	aJ = jA
	goto bO
bP:
	ek = *(*int32)(unsafe.Add(a, uint32(aJ)))
	jD = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = jD + 1
	goto bQ
F:
	aM = i
V:
	bW = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	if bW == 0 {
		goto W
	}
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	if kf != 1 {
		goto W
	}
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+6)))
	if kg&4 == 0 {
		I = ab
		goto e
	}
W:
	ac = *(*int32)(unsafe.Add(a, uint32(aM)+32))
	if ac == 0 {
		I = ab
		goto e
	}
	bX = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if bX == 0 {
		aM = ac
		goto V
	}
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	if kh == 1 {
		aM = ac
		goto V
	}
	ad = *(*int32)(unsafe.Add(a, uint32(bX)+104))
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+4)))
	if ki&64 != 0 {
		goto bR
	}
	kj = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = kj + 1
	eN = 262
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eN
	kk = *(*int32)(unsafe.Add(a, uint32(b)))
	eO = kk
	eP = eN
bS:
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aN = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = eQ + aN
	kl = 25641176
	km = *(*int32)(unsafe.Add(a, _consts[31]))
	eR = *(*int32)(unsafe.Add(a, uint32(km)))
	kn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eS = 24
	eT = eQ * eS
	ko = *(*int32)(unsafe.Add(a, uint32(c)+16))
	G = eT + ko
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = eP
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = kn
	*(*int32)(unsafe.Add(a, uint32(G))) = eO
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = eR
	eU = *(*int32)(unsafe.Add(a, uint32(eR)+8))
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = eU
	kp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eV = 2
	eW = (eU | kp) << (uint(eV) % 32)
	kq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	kr = *(*int32)(unsafe.Add(a, uint32(eW+kq)))
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = kr
	ks = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(ks+eW))) = eT
	kt = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = kt + aN
	eX = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = eX + aN
	ku = *(*int32)(unsafe.Add(a, uint32(ac)))
	eY = 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(ku)+20))
	*(*int32)(unsafe.Add(a, uint32(b))) = eZ
	kv = *(*int32)(unsafe.Add(a, _consts[31]))
	e0 = *(*int32)(unsafe.Add(a, uint32(kv)+4))
	kw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e1 = eX * eS
	kx = *(*int32)(unsafe.Add(a, uint32(c)+16))
	H = e1 + kx
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = eY
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = kw
	*(*int32)(unsafe.Add(a, uint32(H))) = eZ
	e2 = *(*int32)(unsafe.Add(a, uint32(e0)+8))
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = e2
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = e0
	ky = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e3 = (e2 | ky) << (uint(eV) % 32)
	kz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	kA = *(*int32)(unsafe.Add(a, uint32(e3+kz)))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = kA
	kB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(kB+e3))) = e1
	kC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = kC + aN
	I = ab
	goto e
aL:
	et = *(*int32)(unsafe.Add(a, _consts[35]))
	if et == 0 {
		bV = aK + 112
		goto G
	}
	bV = et + 20
	goto G
aM:
	ev = 6
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ev
	ex = D
	ey = ev
	goto aN
bR:
	eM = 6
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eM
	eO = ad
	eP = eM
	goto bS
f:
	goto bq
aY:
	gs = 0
	a1 = gs
	a2 = gs
bT:
	ak = a1 + r
	mw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(mw)+32))
	gt = 18
	if cd == 0 {
		goto X
	}
	gu = *(*int32)(unsafe.Add(a, uint32(cd)+20))
	if gu == 0 {
		goto X
	}
	mx = *(*int32)(unsafe.Add(a, uint32(cd)+16))
	a3 = mx
	gv = gu << 4
bU:
	my = int32(*(*uint8)(unsafe.Add(a, uint32(a3+8))))
	if my == 0 {
		goto u
	}
	ce = *(*int32)(unsafe.Add(a, uint32(a3)))
	mz = *(*int32)(unsafe.Add(a, uint32(ce)+20))
	if mz != a2+1 {
		goto u
	}
	gw = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	mA = *(*int32)(unsafe.Add(a, uint32(gw)+12))
	if mA != gt {
		goto u
	}
	mB = Fn27942(m, gw+16, 8600287, gt)
	a = m.M
	if mB == 0 {
		cf = ce
		goto bV
	}
u:
	gx = 16
	gy = gv - gx
	if gy != 0 {
		a3 = a3 + gx
		gv = gy
		goto bU
	}
X:
	cf = 0
bV:
	gz = d + a1
	cg = *(*int32)(unsafe.Add(a, uint32(gz+56)))
	if cg != 0 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	if cf != 0 {
		goto Y
	}
	gC = 1
bX:
	mQ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	gD = gC
	gE = mQ
bY:
	mR = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(ak))) = gE
	*(*int32)(unsafe.Add(a, uint32(ak+8))) = gD
	*(*int32)(unsafe.Add(a, uint32(ak+4))) = mR
bZ:
	gF = a1 + 16
	gG = a2 + 1
	if s != gG {
		a1 = gF
		a2 = gG
		goto bT
	}
	a6 = s
	a7 = gF + r
	a8 = s + n
	goto o
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(b))) = 23159960
	goto a1
H:
	ah = 0
	if i == ah {
		R = ah
		goto g
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if f6 == 0 {
		R = ah
		goto g
	}
	l5 = int32(*(*uint8)(unsafe.Add(a, uint32(f6))))
	if l5 == 1 {
		R = ah
		goto g
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(i)))
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(f7)+24)))
	if l6 != 73 {
		R = ah
		goto g
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(f7)+16))
	R = l7
g:
	if base.I32_popcnt(R) != 1 {
		goto b0
	}
	switch base.I32_ctz(R) {
	case 0:
		goto b1
	case 1:
		aZ = 60
		goto h
	case 2:
		goto b2
	case 3:
		goto b3
	case 4:
		goto b4
	default:
	}
b0:
	if I == 0 {
		goto b5
	}
	f9 = *(*int32)(unsafe.Add(a, _consts[31]))
	l9 = *(*int32)(unsafe.Add(a, uint32(f9)+40))
	aj = l9
	a0 = f9
v:
	gk = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gl = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = gk + gl
	gm = 6
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gm
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	gn = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	mo = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gp = gk * 24
	mp = *(*int32)(unsafe.Add(a, uint32(c)+16))
	S = gp + mp
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = gm
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = mo
	*(*int32)(unsafe.Add(a, uint32(S))) = aj
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = gn
	gq = *(*int32)(unsafe.Add(a, uint32(gn)+8))
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = gq
	mq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gr = (gq | mq) << 2
	mr = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ms = *(*int32)(unsafe.Add(a, uint32(gr+mr)))
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = ms
	mt = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(mt+gr))) = gp
	mu = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = mu + gl
	goto m
aO:
	e4 = 6
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e4
	e6 = J
	e7 = e4
	goto aP
aQ:
	q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	fe = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	if fe != 0 {
		goto b6
	}
	kR = *(*int32)(unsafe.Add(a, uint32(q)+20))
	ff = *(*int32)(unsafe.Add(a, uint32(kR)+68))
	if ff == 7326 {
		goto b7
	}
	fg = m.T0[ff].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	kV = m.ExcPending
	if kV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = fg
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(fg)+4)))
	if kW&64 != 0 {
		goto b8
	}
	fh = 262
b9:
	L = fh
i:
	fi = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fj = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = fi + fj
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L
	bY = 24
	kX = *(*int32)(unsafe.Add(a, _consts[31]))
	fk = *(*int32)(unsafe.Add(a, uint32(kX)+12))
	n5 = *(*int64)(unsafe.Add(a, uint32(b)))
	fl = fi * bY
	kY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ae = fl + kY
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(ae))) = n5
	*(*int32)(unsafe.Add(a, uint32(ae)+20)) = fk
	fm = *(*int32)(unsafe.Add(a, uint32(fk)+8))
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = fm
	kZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fn = (fm | kZ) << 2
	k0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k1 = *(*int32)(unsafe.Add(a, uint32(fn+k0)))
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = k1
	k2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(k2+fn))) = fl
	k3 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = k3 + fj
	if l2&1 == 0 {
		fx = bY
		goto aS
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = k4 + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	bZ = q
	b0 = 16
	b1 = bY
	aR = 776
	goto I
b6:
	aP = *(*int32)(unsafe.Add(a, uint32(fe)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = aP
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+4)))
	if kP&64 != 0 {
		L = 6
		goto i
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = kQ + 1
	L = 262
	goto i
b7:
	kS = *(*int32)(unsafe.Add(a, uint32(q)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(kS)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = aQ
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+4)))
	if kT&64 != 0 {
		L = 6
		goto i
	}
	kU = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = kU + 1
	L = 262
	goto i
b8:
	fh = 6
	goto b9
aU:
	Fn9438(m, f)
	a = m.M
	lr = m.ExcPending
	if lr != 0 {
		goto a
	}
	cu = fH
	goto n
aV:
	s = o
	goto aW
ca:
	fL = 0
	aT = fL
	b3 = fL
	t = r
cb:
	fM = *(*int32)(unsafe.Add(a, uint32(d)+36))
	lw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	lx = *(*int32)(unsafe.Add(a, uint32(lw)+80))
	ag = *(*int32)(unsafe.Add(a, uint32(lx+b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(fM)+16))
	fN = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	ly = *(*int32)(unsafe.Add(a, uint32(fM)+12))
	fO = *(*int32)(unsafe.Add(a, uint32(b4+(fN|ly)<<2)))
	if fO == -1 {
		goto cc
	}
	b5 = fO + b4
	fP = *(*int32)(unsafe.Add(a, uint32(b5)+20))
	if fP == ag {
		b7 = b5
		goto Z
	}
	aU = b5
	aV = fP
cd:
	lz = *(*int32)(unsafe.Add(a, uint32(aU)+16))
	if lz != fN {
		goto w
	}
	if aV == 0 {
		goto w
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	lA = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	if fQ != lA {
		goto w
	}
	lB = Fn27942(m, aV+16, ag+16, fQ)
	a = m.M
	if lB == 0 {
		b7 = aU
		goto Z
	}
w:
	fR = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	if fR == -1 {
		goto ce
	}
	b6 = fR + b4
	fS = *(*int32)(unsafe.Add(a, uint32(b6)+20))
	if fS != ag {
		aU = b6
		aV = fS
		goto cd
	}
	b7 = b6
Z:
	P = b7
aa:
	if P == 0 {
		Q = 0
		goto ab
	}
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(P)+8)))
	if lC != 12 {
		goto cf
	}
	fT = *(*int32)(unsafe.Add(a, uint32(P)))
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(fT)+8)))
	if lD != 0 {
		goto cg
	}
	fU = 0
ch:
	Q = fU
ab:
	lE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(lE)+32))
	fV = 18
	if b8 == 0 {
		goto ac
	}
	fW = *(*int32)(unsafe.Add(a, uint32(b8)+20))
	if fW == 0 {
		goto ac
	}
	lF = *(*int32)(unsafe.Add(a, uint32(b8)+16))
	aW = lF
	fX = fW << 4
ci:
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(aW+8))))
	if lG == 0 {
		goto x
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(aW)))
	lH = *(*int32)(unsafe.Add(a, uint32(b9)+20))
	if lH != aT+1 {
		goto x
	}
	fY = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	lI = *(*int32)(unsafe.Add(a, uint32(fY)+12))
	if lI != fV {
		goto x
	}
	lJ = Fn27942(m, fY+16, 8600287, fV)
	a = m.M
	if lJ == 0 {
		ca = b9
		goto cj
	}
x:
	fZ = 16
	f0 = fX - fZ
	if f0 != 0 {
		aW = aW + fZ
		fX = f0
		goto ci
	}
ac:
	ca = 0
cj:
	if Q != 0 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	if ca != 0 {
		goto ad
	}
	f1 = 1
cl:
	lZ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	f2 = f1
	f3 = lZ
cm:
	l4 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(t))) = f3
	*(*int32)(unsafe.Add(a, uint32(t+8))) = f2
	*(*int32)(unsafe.Add(a, uint32(t+4))) = l4
cn:
	f4 = t + 16
	f5 = aT + 1
	if s != f5 {
		aT = f5
		b3 = b3 + 4
		t = f4
		goto cb
	}
	a6 = s
	a7 = f4
	a8 = s + n
	goto o
aX:
	if aS != 0 {
		goto ca
	}
	a6 = 0
	a7 = r
	a8 = n
	goto o
cc:
	P = 0
	goto aa
ce:
	P = 0
	goto aa
cf:
	Q = P
	goto ab
cg:
	fU = fT
	goto ch
ad:
	lP = *(*int32)(unsafe.Add(a, _consts[36]))
	lQ = Fn9569(m, b+16, lP)
	a = m.M
	lR = m.ExcPending
	if lR != 0 {
		goto a
	}
	lS = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9711(m, lS, b+32)
	a = m.M
	lT = m.ExcPending
	if lT != 0 {
		goto a
	}
	n6 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	lU = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(t+8))) = lU
	*(*int64)(unsafe.Add(a, uint32(t))) = n6
	lV = *(*int32)(unsafe.Add(a, _consts[32]))
	if lV == 0 {
		goto cn
	}
	Fn11796(m, b+16)
	a = m.M
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 0
	cc = aT + n
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = cc
	lX = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = cc
	lY = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = cc + (lY - lX)
	goto f
ck:
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+8)))
	if lK == 10 {
		goto co
	}
	aX = Q
cp:
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	lM = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = lM
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aY
	if ca != 0 {
		goto ad
	}
	if cb&65280 == 0 {
		f2 = cb
		f3 = aY
		goto cm
	}
	lN = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = lN + 1
	lO = *(*int32)(unsafe.Add(a, uint32(b)+40))
	f1 = lO
	goto cl
co:
	lL = *(*int32)(unsafe.Add(a, uint32(Q)))
	aX = lL + 8
	goto cp
b5:
	Fn11314(m, c)
	a = m.M
	mv = m.ExcPending
	if mv != 0 {
		goto a
	}
	hm = X
	hn = ay
	goto a7
h:
	ga = *(*int32)(unsafe.Add(a, _consts[31]))
	gb = *(*int32)(unsafe.Add(a, uint32(ga+aZ)))
	if p == 0 {
		aj = gb
		a0 = ga
		goto v
	}
	gc = Fn11253(m)
	a = m.M
	ma = m.ExcPending
	if ma != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	mb = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if mb&64 != 0 {
		goto cq
	}
	mc = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = mc + 1
	gd = 262
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gd
	md = Fn11301(m, gc, b)
	a = m.M
	me = m.ExcPending
	if me != 0 {
		goto a
	}
	ge = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gf = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ge + gf
	mf = 25641176
	mg = *(*int32)(unsafe.Add(a, _consts[31]))
	gg = *(*int32)(unsafe.Add(a, uint32(mg)+32))
	gh = ge * 24
	mh = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ai = gh + mh
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(ai))) = gc
	*(*int32)(unsafe.Add(a, uint32(ai)+20)) = gg
	gi = *(*int32)(unsafe.Add(a, uint32(gg)+8))
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = gi
	mi = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gj = (gi | mi) << 2
	mj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	mk = *(*int32)(unsafe.Add(a, uint32(gj+mj)))
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = mk
	ml = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(ml+gj))) = gh
	mm = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = mm + gf
	mn = *(*int32)(unsafe.Add(a, _consts[31]))
	aj = gb
	a0 = mn
	goto v
b3:
	aZ = 64
	goto h
b4:
	aZ = 72
	goto h
b2:
	aZ = 68
	goto h
b1:
	f8 = *(*int32)(unsafe.Add(a, _consts[31]))
	l8 = *(*int32)(unsafe.Add(a, uint32(f8)+56))
	aj = l8
	a0 = f8
	goto v
cq:
	gd = 6
	goto cr
Y:
	mG = *(*int32)(unsafe.Add(a, _consts[36]))
	mH = Fn9569(m, b+16, mG)
	a = m.M
	mI = m.ExcPending
	if mI != 0 {
		goto a
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9711(m, mJ, b+32)
	a = m.M
	mK = m.ExcPending
	if mK != 0 {
		goto a
	}
	mL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	n7 = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(ak+4))) = n7
	*(*int32)(unsafe.Add(a, uint32(ak))) = mL
	mM = *(*int32)(unsafe.Add(a, _consts[32]))
	if mM == 0 {
		goto bZ
	}
	Fn11796(m, b+16)
	a = m.M
	mN = m.ExcPending
	if mN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 0
	ci = a2 + n
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = ci
	mO = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ci
	mP = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ci + (mP - mO)
	goto f
bW:
	gA = gz + 48
	if cg&255 == 10 {
		goto cs
	}
	a4 = cg
	ch = gA
ct:
	a5 = *(*int32)(unsafe.Add(a, uint32(ch)))
	mD = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = mD
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a5
	if cf != 0 {
		goto Y
	}
	if a4&65280 == 0 {
		gD = a4
		gE = a5
		goto bY
	}
	mE = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = mE + 1
	mF = *(*int32)(unsafe.Add(a, uint32(b)+40))
	gC = mF
	goto bX
cs:
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	mC = *(*int32)(unsafe.Add(a, uint32(gB)+16))
	a4 = mC
	ch = gB + 8
	goto ct
aZ:
	gJ = 0
	T = gJ
	ao = al
	a9 = gJ - an
cu:
	ap = T + cj
	ck = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(ck)+20))
	mU = base.B2i32(uint32(ao) < uint32(ba))
	if mU == 0 {
		goto cv
	}
cw:
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+32))
	gK = 18
	if uint32(ao) < uint32(ba) {
		goto cx
	}
	gL = ba
cy:
	if cl == 0 {
		goto ae
	}
	gM = *(*int32)(unsafe.Add(a, uint32(cl)+20))
	if gM == 0 {
		goto ae
	}
	mW = *(*int32)(unsafe.Add(a, uint32(cl)+16))
	bb = mW
	gN = gM << 4
cz:
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(bb+8))))
	if mX == 0 {
		goto y
	}
	cm = *(*int32)(unsafe.Add(a, uint32(bb)))
	mY = *(*int32)(unsafe.Add(a, uint32(cm)+20))
	if mY != gL+1 {
		goto y
	}
	gO = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	mZ = *(*int32)(unsafe.Add(a, uint32(gO)+12))
	if mZ != gK {
		goto y
	}
	m0 = Fn27942(m, gO+16, 8600287, gK)
	a = m.M
	if m0 == 0 {
		cn = cm
		goto cA
	}
y:
	gP = 16
	gQ = gN - gP
	if gQ != 0 {
		bb = bb + gP
		gN = gQ
		goto cz
	}
ae:
	cn = 0
cA:
	gR = *(*int32)(unsafe.Add(a, uint32(T+am+8)))
	if gR == 0 {
		goto cB
	}
	co = gR
	gT = base.B2i32(cn != 0)
cC:
	gU = T + am
	if co&255 == 10 {
		goto cD
	}
	bc = co
	cp = gU
cE:
	bd = *(*int32)(unsafe.Add(a, uint32(cp)))
	m3 = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = m3
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bd
	if gT != 0 {
		goto af
	}
	if bc&65280 == 0 {
		be = bc
		bf = bd
		goto z
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = m4 + 1
	m5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	m6 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	be = m5
	bf = m6
z:
	m7 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(ap))) = bf
	*(*int32)(unsafe.Add(a, uint32(ap+8))) = be
	*(*int32)(unsafe.Add(a, uint32(ap+4))) = m7
cF:
	gY = 1
	gZ = ao + gY
	if o != gZ {
		T = T + 16
		ao = gZ
		a9 = a9 - gY
		goto cu
	}
	bg = an + o - al
	goto a0
af:
	m8 = *(*int32)(unsafe.Add(a, _consts[36]))
	m9 = Fn9569(m, b+16, m8)
	a = m.M
	na = m.ExcPending
	if na != 0 {
		goto a
	}
	nb = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9711(m, nb, b+32)
	a = m.M
	nc = m.ExcPending
	if nc != 0 {
		goto a
	}
	nd = *(*int32)(unsafe.Add(a, uint32(b)+16))
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(ap+4))) = n8
	*(*int32)(unsafe.Add(a, uint32(ap))) = nd
	ne = *(*int32)(unsafe.Add(a, _consts[32]))
	if ne == 0 {
		goto cF
	}
	Fn11796(m, b+16)
	a = m.M
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
	gW = 0
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = gW
	gX = gW - a9
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = gX
	ng = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = gX
	nh = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = nh - ng - a9
	goto f
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	if cn != 0 {
		goto af
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	be = 1
	bf = m1
	goto z
cG:
	gS = *(*int32)(unsafe.Add(a, uint32(T+am+8)))
	if gS != 0 {
		co = gS
		gT = 0
		goto cC
	}
	be = 1
	bf = ba
	goto z
cv:
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(ck)+5)))
	if mV&64 == 0 {
		goto cG
	}
	goto cw
cx:
	gL = ao
	goto cy
cD:
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	m2 = *(*int32)(unsafe.Add(a, uint32(gV)+16))
	bc = m2
	cp = gV + 8
	goto cE
a5:
	if ha == 10 {
		goto cH
	}
	ar = U
cI:
	hb = *(*int32)(unsafe.Add(a, uint32(U+20)))
	if g6 != 0 {
		goto cJ
	}
	nI = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+9)))
	if nI != 0 {
		goto cK
	}
cL:
	nK = *(*int32)(unsafe.Add(a, uint32(b)))
	nL = Fn11288(m, nK, hb, ar)
	a = m.M
	nM = m.ExcPending
	if nM != 0 {
		goto a
	}
	hd = nL
cM:
	if hd == -1 {
		goto f
	}
	goto a6
cH:
	nz = *(*int32)(unsafe.Add(a, uint32(U)))
	ar = nz + 8
	goto cI
cJ:
	nA = *(*int32)(unsafe.Add(a, _consts[36]))
	nB = Fn9569(m, b+32, nA)
	a = m.M
	nC = m.ExcPending
	if nC != 0 {
		goto a
	}
	nD = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn9711(m, nD, ar)
	a = m.M
	nE = m.ExcPending
	if nE != 0 {
		goto a
	}
	nF = *(*int32)(unsafe.Add(a, uint32(b)))
	nG = Fn11288(m, nF, hb, b+32)
	a = m.M
	nH = m.ExcPending
	if nH != 0 {
		goto a
	}
	hd = nG
	goto cM
cK:
	hc = *(*int32)(unsafe.Add(a, uint32(ar)))
	nJ = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = nJ + 1
	goto cL
d:
	ct = i
	hp = 0
	hq = I
	hr = d
	goto a8
}
func Fn12987(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var U, bP, c, aE, b, d, bQ, bR, aF, A, bS, V, bT, W, bU, bV int32
	var l, aG, aH, bW, aI, bX, X, Y, bY, Z, aa, bZ, b0, b1, b2, b3 int32
	var aJ, b4, b5, aK, b6, b7, B, b8, b9, ca, aL, cb, cc, C, cd, ce int32
	var cf, cg, ch, ci, cj, ck, aM, cl, cm, aN, cn, co, aO, cp, cq, n int32
	var aP, ab, cr, D, aQ, ac, aR, cs, ct, aS, E, aT, ad, aU, aV, cu int32
	var aW, cv, cw, cx, cy, aX, aY, ae, cz, cA, o, cB, aZ, cC, cD, cE int32
	var F, af, cF, a0, p, cG, cH, cI, cJ, ag, a1, a2, q, a3, cK, cL int32
	var cM, cN, ah, a4, a5, cO, cP, cQ, cR, cS, ai, cT, cU, a6, r, cV int32
	var cW, cX, cY, cZ, c0, c1, aj, c2, c3, c4, ak, c5, a7, s, c6, c7 int32
	var c8, a8, c9, e, a9, al, G, am, H, i, I, ba, bb, t, bc, bd int32
	var J, u, be, h, j, da, db, bf, bg, bh, v, bi, bj, an, w, bk int32
	var bl, dc, x, K, L, N, dd, O, de, bm, bn, bo, bp, ao, bq, br int32
	var bs, ap, bt, bu, bv, bw, P, aq, bx, ar, by, bz, bA, as, bB, bC int32
	var at, au, av, bD, bE, aw, ax, ay, bF, df, dg, dh, k, di, dj, dk int32
	var bG, dl, dm, dn, f, do, dp, Q, dq, R, dr, ds, dt, du, dv, dw int32
	var dx, dy, dz, dA, dB, dC, dD, az, dE, dF, bH, y, dG, dH, dI, aA int32
	var bI, dJ, dK, dL, dM, dN, dO, bJ, g, z, bK, dP, bL, aB, dQ, dR int32
	var aC, dS, dT, aD, bM, S, dU, bN, bO, T, dV int32
	U = 0
	bP = m.G0
	c = bP - 16
	m.G0 = c
	if l0 == U {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if aE&262144 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aE | 262144
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if d == 0 {
		goto F
	}
	Fn12987(m, d, l1)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	if bR&2 == 0 {
		goto G
	}
	V = U
H:
	if l0 != d {
		goto I
	}
	Z = d
J:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aa
	bZ = Fn12981(m, c+12, Z)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = Fn12981(m, c+8, d)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	Fn12955(m, l1, 3049, Z, aa, 9263033, bZ, b1, 0)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aJ != 0 {
		goto K
	}
L:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aK != 0 {
		goto M
	}
N:
	B = 3049
o:
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+28))
	if b == b9 {
		n = B
		goto i
	}
	ca = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+48))
	cb = Fn13063(m, l1, b, ca, int32(uint32(aL)>>14)&2|int32(uint32(aL)>>16)&1)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if cb == 0 {
		n = B
		goto i
	}
	C = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = C
	cd = Fn12981(m, c+12, b)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cf = Fn12981(m, c+8, d)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ci = Fn12981(m, c+4, ch)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	Fn12955(m, l1, 3047, l0, C, 9262669, cd, cf, ci)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aM != 0 {
		goto O
	}
P:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aN != 0 {
		goto Q
	}
R:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aO != 0 {
		goto S
	}
T:
	n = 3047
i:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if aP == 0 {
		goto p
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	switch ab - 1 {
	case 0:
		goto U
	default:
	case 3:
		goto q
	case 4:
		goto r
	}
s:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cs != 45 {
		goto c
	}
r:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+52))
	switch ct - 4 {
	case 0, 2:
		goto V
	default:
	}
c:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if aV == 0 {
		goto W
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if cu&8 != 0 {
		goto X
	}
	aW = 8472682
Y:
	cv = Fn12482(m, aV, aW)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(b)))
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aX = cv
	aY = cy
	ae = cx
Z:
	if ae != 5 {
		goto aa
	}
ab:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+52))
	switch cA - 3 {
	case 0:
		goto ac
	case 1, 3:
		goto d
	default:
	}
t:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ak = 0
	Fn12955(m, l1, 3059, b, c4, 8839473, ak, ak, ak)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
F:
	n = U
	goto i
a:
	return
G:
	aF = 3046
	A = 0
	Fn12955(m, l1, aF, l0, A, 8662618, A, A, A)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	V = aF
	goto H
I:
	bT = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if bT == 0 {
		B = V
		goto o
	}
	W = 0
	bU = m.G0
	m.G0 = bU - 32
	bV = m.G0
	if bV < W {
		goto ad
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if l == 0 {
		X = W
		goto u
	}
	if d == l {
		goto ae
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l)+48))
	if aG&512 != 0 {
		X = W
		goto u
	}
	aH = 512
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = aG | aH
	bW = Fn13062(m, d, l)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(d)+80))
	bX = *(*int32)(unsafe.Add(a, uint32(aI)+48))
	*(*int32)(unsafe.Add(a, uint32(aI)+48)) = bX ^ aH
	X = bW
u:
	Y = X
af:
	bY = m.G0
	m.G0 = bY + 32
	if Y == 0 {
		B = V
		goto o
	}
	Z = Y
	goto J
ad:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	Y = d
	goto af
K:
	b4 = *(*int32)(unsafe.Add(a, _consts[37]))
	m.T0[b4].(func(*base.Module, int32))(m, aJ)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto L
M:
	b6 = *(*int32)(unsafe.Add(a, _consts[37]))
	m.T0[b6].(func(*base.Module, int32))(m, aK)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto N
O:
	cl = *(*int32)(unsafe.Add(a, _consts[37]))
	m.T0[cl].(func(*base.Module, int32))(m, aM)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto P
Q:
	cn = *(*int32)(unsafe.Add(a, _consts[37]))
	m.T0[cn].(func(*base.Module, int32))(m, aN)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto R
S:
	cp = *(*int32)(unsafe.Add(a, _consts[37]))
	m.T0[cp].(func(*base.Module, int32))(m, aO)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto T
v:
	T = 0
	Fn12955(m, l1, 3048, l0, T, 8650203, T, T, T)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	goto b
w:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if a8 == 0 {
		goto b
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	if c9&16 != 0 {
		goto b
	}
	e = a8
ag:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if a9&8192 != 0 {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)+28))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if al == G {
		goto j
	}
	am = 0
	if G == am {
		u = am
		goto k
	}
	H = G
	i = am
ah:
	I = *(*int32)(unsafe.Add(a, uint32(H)+64))
	if H == I {
		u = i
		goto k
	}
	if i&524288 != 0 {
		goto ai
	}
	ba = i | 262144
aj:
	bb = *(*int32)(unsafe.Add(a, uint32(H)+48))
	if int32(uint32(bb&2)>>1) != 0 {
		goto ak
	}
	t = i
al:
	bc = 524288
	if t&bc != 0 {
		goto am
	}
	bd = t | bc
an:
	if int32(uint32(bb&4)>>2) != 0 {
		goto ao
	}
	J = t
ap:
	if I == 0 {
		u = J
		goto k
	}
	if I != al {
		H = I
		i = J
		goto ah
	}
	u = J
k:
	be = G
	h = a9 << 7 & 786432
aq:
	j = *(*int32)(unsafe.Add(a, uint32(be)+64))
	if j == 0 {
		w = h
		goto x
	}
	da = *(*int32)(unsafe.Add(a, uint32(j)))
	if da != 5 {
		goto ar
	}
as:
	bf = 262144
	if h&bf != 0 {
		goto at
	}
	bg = h | bf
au:
	bh = *(*int32)(unsafe.Add(a, uint32(j)+48))
	if int32(uint32(bh&262144)>>18) != 0 {
		goto av
	}
	v = h
aw:
	bi = 524288
	if v&bi != 0 {
		goto ax
	}
	bj = v | bi
ay:
	if int32(uint32(bh&524288)>>19) != 0 {
		goto az
	}
	an = v
aA:
	if j != al {
		be = j
		h = an
		goto aq
	}
	w = an
x:
	if w == 0 {
		goto j
	}
	bk = 262144
	if u&bk != 0 {
		goto aB
	}
	bl = 0
aC:
	if bl != 0 {
		goto e
	}
	if w&524288 == 0 {
		goto j
	}
	if u&524288 != 0 {
		goto e
	}
j:
	dc = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	x = *(*int32)(unsafe.Add(a, uint32(dc)+24))
	if x != 0 {
		goto aD
	}
aE:
	dk = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	bG = Fn12219(m, 10, dk)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	dm = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(dm)+24)) = bG
	if bG == 0 {
		goto f
	}
aF:
	dn = *(*int32)(unsafe.Add(a, _consts[38]))
	f = m.T0[dn].(func(*base.Module, int32) int32)(m, 8)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	if f == 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	dp = *(*int32)(unsafe.Add(a, _consts[38]))
	Q = m.T0[dp].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	if Q == 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(Q))) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = Q
	du = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	dv = *(*int32)(unsafe.Add(a, uint32(du)+24))
	dw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(e)+52))
	dy = Fn12228(m, dv, dw, dx, f)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	if dy == 0 {
		bJ = f
		goto y
	}
	dA = Fn12622(m, 9297755)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	dC = Fn12636(m, dA, 8603123)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	az = Fn12636(m, dC, 9343065)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	dF = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch dF - 1 {
	case 0:
		goto aH
	case 1:
		bH = 1818
		goto z
	default:
	}
aI:
	if az != 0 {
		goto aJ
	}
aK:
	aA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aA != 0 {
		goto aL
	}
aM:
	dN = *(*int32)(unsafe.Add(a, _consts[37]))
	m.T0[dN].(func(*base.Module, int32))(m, f)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
f:
	bN = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if bN&131072 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = bN | 131072
e:
	bO = *(*int32)(unsafe.Add(a, uint32(e)+80))
	if bO != 0 {
		e = bO
		goto ag
	}
	goto b
p:
	if n != 0 {
		goto b
	}
	goto w
q:
	D = b
aN:
	aQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if aQ == 5 {
		goto m
	}
	ac = *(*int32)(unsafe.Add(a, uint32(D)+88))
	if ac == 45 {
		goto m
	}
	if aQ == 1 {
		goto aO
	}
aP:
	aR = *(*int32)(unsafe.Add(a, uint32(D)+28))
	if aR != 0 {
		D = aR
		goto aN
	}
m:
	if ab == 5 {
		goto r
	}
	goto s
U:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cr == 45 {
		goto s
	}
	goto q
aO:
	if ac == 23 {
		goto v
	}
	if ac == 46 {
		goto m
	}
	goto aP
V:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aS == 0 {
		goto c
	}
	E = aS
aQ:
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	if aT == 5 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(E)+88))
	if ad == 45 {
		goto c
	}
	if aT == 1 {
		goto aR
	}
aS:
	aU = *(*int32)(unsafe.Add(a, uint32(E)+28))
	if aU != 0 {
		E = aU
		goto aQ
	}
	goto c
aR:
	if ad == 23 {
		goto v
	}
	if ad == 46 {
		goto c
	}
	goto aS
W:
	aX = 0
	aY = aP
	ae = ab
	goto Z
X:
	aW = 8894817
	goto Y
A:
	if aj == 0 {
		goto b
	}
	c7 = *(*int32)(unsafe.Add(a, _consts[37]))
	m.T0[c7].(func(*base.Module, int32))(m, aj)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto b
B:
	s = 0
	Fn12930(m, l1, 2, a7, s, s, aj, 8580743, s, s, s)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto A
aT:
	a7 = 3069
	goto B
d:
	switch ae - 1 {
	case 0:
		goto aU
	default:
	case 3:
		ah = b
		goto n
	}
aV:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	switch cM - 4 {
	case 0, 2:
		goto aW
	default:
		goto p
	}
aa:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cz != 45 {
		goto d
	}
	goto ab
ac:
	o = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if o == 0 {
		goto d
	}
	cB = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if cB == 0 {
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if aZ == 0 {
		goto d
	}
	cC = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 2 < uint32(cC-6) {
		goto t
	}
	cD = m.G0
	m.G0 = cD - 32
	cE = m.G0
	if cE < 0 {
		goto aX
	}
	F = 1
	af = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if af == 0 {
		q = F
		goto g
	}
	cF = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if cF == 0 {
		q = F
		goto g
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if a0 == 0 {
		q = F
		goto g
	}
	p = a0
aY:
	cG = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	switch cH - 2 {
	case 0, 12:
		goto aZ
	default:
	}
	cJ = Fn13061(m, p)
	a = m.M
	ag = base.B2i32(cJ == 0)
a0:
	a1 = *(*int32)(unsafe.Add(a, uint32(af)))
	if a1 == 7 {
		goto a1
	}
	if ag == 0 {
		goto C
	}
	q = 0
g:
	a3 = q
a2:
	cK = m.G0
	m.G0 = cK + 32
	if a3 == 0 {
		goto t
	}
	goto d
aX:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	a3 = base.B2i32(a1 != 7)
	goto a2
aZ:
	cI = *(*int32)(unsafe.Add(a, uint32(p)+16))
	ag = base.B2i32(cI != 0)
	goto a0
C:
	a2 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if a2 != 0 {
		p = a2
		goto aY
	}
	goto a3
a1:
	if ag == 0 {
		q = F
		goto g
	}
	goto C
n:
	a4 = 1
	a5 = Fn12928(m, l1, aX, ah, aY, l0+96, a4, a4, 0)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	if a5 < 0 {
		goto a4
	}
	if a5|n == 0 {
		goto w
	}
	goto b
aU:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cL != 45 {
		ah = b
		goto n
	}
	goto aV
aW:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ah = cN
	goto n
a4:
	cP = Fn12622(m, 9297755)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	cR = Fn12636(m, cP, 9255094)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	ai = Fn12636(m, cR, 9343065)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch cU - 1 {
	case 0:
		goto a5
	case 1:
		a6 = 1818
		goto D
	default:
	}
a6:
	if ai != 0 {
		goto a7
	}
a8:
	cY = Fn12622(m, 9297755)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	c0 = Fn12636(m, cY, 8660507)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	aj = Fn12636(m, c0, 9343065)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch c3 - 1 {
	case 0:
		goto aT
	case 1:
		a7 = 1818
		goto B
	default:
		goto A
	}
D:
	r = 0
	Fn12930(m, l1, 2, a6, r, r, ai, 8472802, r, r, r)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto a6
a5:
	a6 = 3069
	goto D
a7:
	cW = *(*int32)(unsafe.Add(a, _consts[37]))
	m.T0[cW].(func(*base.Module, int32))(m, ai)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto a8
ai:
	ba = i
	goto aj
ak:
	t = ba
	goto al
am:
	bd = t
	goto an
ao:
	J = bd
	goto ap
ar:
	db = *(*int32)(unsafe.Add(a, uint32(j)+88))
	if db != 45 {
		w = h
		goto x
	}
	goto as
at:
	bg = h
	goto au
av:
	v = bg
	goto aw
ax:
	bj = v
	goto ay
az:
	an = bj
	goto aA
aB:
	bl = w & bk
	goto aC
l:
	S = 0
	Fn12202(m, S, S, S, 16, S)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	goto f
y:
	g = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	z = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bK < z {
		goto a9
	}
	if z <= 0 {
		goto ba
	}
	if 536870911 < uint32(z) {
		goto l
	}
	bL = 1
	aB = int32(uint32(z+bL)>>(uint(bL)%32)) + z
bb:
	dQ = *(*int32)(unsafe.Add(a, uint32(g)))
	dR = *(*int32)(unsafe.Add(a, _consts[39]))
	aC = m.T0[dR].(func(*base.Module, int32, int32) int32)(m, dQ, aB<<2)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	if aC == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(g))) = aC
	dT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aD = dT
	bM = aC
bc:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aD + 1
	*(*int32)(unsafe.Add(a, uint32(bM+aD<<2))) = l0
	goto f
aD:
	K = *(*int32)(unsafe.Add(a, uint32(e)+8))
	L = *(*int32)(unsafe.Add(a, uint32(e)+52))
	N = 0
	dd = m.G0
	O = dd - 16
	m.G0 = O
	if x == N {
		k = N
		goto h
	}
	if K == 0 {
		k = N
		goto h
	}
	de = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if de == 0 {
		k = N
		goto h
	}
	bm = *(*int32)(unsafe.Add(a, uint32(x)+16))
	bn = base.I32_rotl(bm, int32(15))
	bo = bm ^ 15104
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bp != 0 {
		goto bd
	}
	bv = bn
	bw = bo
be:
	P = bw * 9
	aq = base.I32_rotl(bv+P, int32(7)) * 5
	if L == 0 {
		at = aq
		au = P
		goto E
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if bx == 0 {
		at = aq
		au = P
		goto E
	}
	ar = L + 1
	by = bx
	bz = aq
	bA = P
bf:
	as = (bA + by&255) * 9
	bB = base.I32_rotl(as+bz, int32(7)) * 5
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if bC != 0 {
		ar = ar + 1
		by = bC
		bz = bB
		bA = as
		goto bf
	}
	at = bB
	au = as
E:
	av = 0
	bD = au * 9
	bE = 5
	aw = base.I32_rotl(at+bD, int32(7)) * bE
	ax = aw ^ bD + base.I32_rotl(aw, int32(14))
	ay = ax ^ aw + base.I32_rotl(ax, int32(26))
	bF = ay ^ ax + base.I32_rotl(ay, bE)
	df = Fn12225(m, x, K, L, av, bF^ay+base.I32_rotl(bF, int32(24)), O+12)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if dg == av {
		k = av
		goto h
	}
	dh = *(*int32)(unsafe.Add(a, uint32(df)+16))
	k = dh
h:
	m.G0 = O + 16
	if k != 0 {
		bJ = k
		goto y
	}
	di = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	dj = *(*int32)(unsafe.Add(a, uint32(di)+24))
	if dj != 0 {
		goto aF
	}
	goto aE
bd:
	ao = K + 1
	bq = bp
	br = bn
	bs = bo
bg:
	ap = (bs + bq&255) * 9
	bt = base.I32_rotl(ap+br, int32(7)) * 5
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if bu != 0 {
		ao = ao + 1
		bq = bu
		br = bt
		bs = ap
		goto bg
	}
	bv = bt
	bw = ap
	goto be
aG:
	R = 0
	Fn12202(m, R, R, R, 16, R)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 0
	ds = *(*int32)(unsafe.Add(a, _consts[37]))
	m.T0[ds].(func(*base.Module, int32))(m, f)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto f
z:
	y = 0
	Fn12930(m, l1, 2, bH, y, y, az, 8936389, y, y, y)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	goto aI
aH:
	bH = 3069
	goto z
aJ:
	dH = *(*int32)(unsafe.Add(a, _consts[37]))
	m.T0[dH].(func(*base.Module, int32))(m, az)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	goto aK
aL:
	bI = *(*int32)(unsafe.Add(a, uint32(aA)))
	if bI != 0 {
		goto bh
	}
bi:
	dL = *(*int32)(unsafe.Add(a, _consts[37]))
	m.T0[dL].(func(*base.Module, int32))(m, aA)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto aM
bh:
	dJ = *(*int32)(unsafe.Add(a, _consts[37]))
	m.T0[dJ].(func(*base.Module, int32))(m, bI)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	goto bi
a9:
	dP = *(*int32)(unsafe.Add(a, uint32(g)))
	aD = bK
	bM = dP
	goto bc
ba:
	aB = 20
	goto bb
}
func Fn13281(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var dI, un, uo, bl, up, uq, b, ur, bU, us, hC, ut, uu, uv, uw, hD int32
	var ux, hE, hF, hG, uy, uz, hH, uA, uB, hI, hJ, uC, uD, uE, uF, hK int32
	var e1, e2, ak, uG, uH, uI, uJ, uK, uL, e3, hL, hM, uM, e4, e5, uN int32
	var hN, hO, uO, cs, cQ, uP, uQ, uR, uS, hP, uT, e6, hQ, dJ, uU, hR int32
	var uV, dK, uW, hS, uX, hT, uY, uZ, u0, hU, dL, u1, hV, u2, hW, u3 int32
	var u4, hX, u5, hY, u6, hZ, u7, aS, h0, h1, al, u8, u9, va, vb, vc int32
	var vd, h2, ve, vf, vg, e7, h3, e8, vh, vi, h4, vj, vk, h5, vl, vm int32
	var ct, h6, cR, vn, cS, h7, vo, h8, vp, h9, vq, ia, vr, ib, ic, vs int32
	var id, ie, ig, ih, ii, vt, ij, vu, vv, aT, ik, il, am, vw, vx, vy int32
	var vz, vA, vB, im, vC, vD, in, io, vE, vF, ip, vG, iq, vH, ir, vI int32
	var is, vJ, it, vK, iu, dM, vL, vM, vN, iv, vO, vP, vQ, vR, iw, vS int32
	var vT, vU, ix, vV, vW, vX, iy, iz, vY, iA, iB, iC, iD, iE, vZ, iF int32
	var v0, v1, v2, e9, v3, iG, iH, v4, v5, iI, v6, v7, v8, v9, wa, iJ int32
	var wb, wc, Z, bV, aU, dN, wd, we, fa, iK, iL, iM, wf, fb, wg, fc int32
	var iN, iO, wh, wi, fd, iP, iQ, iR, wj, wk, iS, bW, cu, cv, fe, iT int32
	var iU, bX, iV, iW, iX, iY, iZ, wl, dO, cT, Q, wm, cU, wn, cV, wo int32
	var cW, cX, wp, i0, wq, dP, wr, ws, wt, wu, i1, wv, dQ, ww, wx, wy int32
	var wz, i2, wA, dR, wB, wC, wD, wE, i3, wF, dS, wG, wH, wI, wJ, i4 int32
	var i5, i6, bY, i7, i8, i9, ja, jb, wK, wL, wM, wN, wO, jc, p, q int32
	var r, wP, jd, wQ, je, wR, jf, wS, jg, wT, jh, wU, ji, wV, jj, wW int32
	var jk, wX, jl, wY, jm, wZ, jn, w0, jo, w1, jp, w2, jq, w3, jr, w4 int32
	var js, w5, jt, w6, ju, w7, jv, w8, ff, dT, fg, an, jw, fh, w9, bm int32
	var aV, xa, ao, jx, xb, xc, jy, xd, xe, jz, xf, xg, jA, xh, xi, jB int32
	var xj, xk, jC, xl, xm, jD, jE, xn, xo, jF, jG, fi, bn, bo, dU, xp int32
	var xq, fj, xr, jH, xs, fk, xt, xu, fl, xv, xw, fm, xx, xy, fn, xz int32
	var xA, fo, xB, xC, bp, jI, xD, jJ, jK, jL, bZ, xE, jM, fp, jN, dV int32
	var xF, xG, xH, xI, fq, xJ, xK, xL, xM, aa, b0, aW, dW, xN, xO, fr int32
	var jO, jP, jQ, xP, fs, xQ, ft, jR, jS, xR, xS, fu, jT, jU, jV, xT int32
	var xU, jW, b1, cw, cx, fv, jX, jY, b2, jZ, j0, j1, j2, j3, xV, dX int32
	var cY, R, xW, cZ, xX, c0, xY, c1, c2, xZ, j4, x0, dY, x1, x2, x3 int32
	var x4, j5, x5, dZ, x6, x7, x8, x9, j6, ya, d0, yb, yc, yd, ye, j7 int32
	var yf, d1, yg, yh, yi, yj, j8, j9, ka, b3, kb, kc, kd, ke, kf, yk int32
	var yl, ym, yn, yo, kg, s, t, u, yp, kh, yq, ki, yr, kj, ys, kk int32
	var yt, kl, yu, km, yv, kn, yw, ko, yx, kp, yy, kq, yz, kr, yA, ks int32
	var yB, kt, yC, ku, yD, kv, yE, kw, yF, kx, yG, ky, yH, kz, yI, fw int32
	var d2, fx, ap, kA, fy, yJ, bq, aX, yK, aq, kB, yL, yM, kC, yN, yO int32
	var kD, yP, yQ, kE, yR, yS, kF, yT, yU, kG, yV, yW, kH, kI, yX, yY int32
	var kJ, kK, fz, br, bs, d3, yZ, y0, fA, y1, kL, y2, fB, y3, y4, fC int32
	var y5, y6, fD, y7, y8, fE, y9, za, fF, zb, zc, bt, kM, zd, e, kN int32
	var kO, kP, ze, zf, kQ, zg, zh, kR, kS, zi, zj, zk, zl, kT, kU, kV int32
	var ar, zm, zn, zo, zp, zq, zr, kW, zs, zt, fG, kX, c3, kY, zu, zv int32
	var zw, zx, aY, zy, zz, zA, ab, aZ, d4, zB, zC, fH, kZ, k0, k1, zD int32
	var fI, zE, fJ, k2, k3, zF, zG, fK, k4, k5, k6, zH, zI, k7, b4, cy int32
	var cz, fL, k8, k9, b5, la, lb, lc, ld, le, zJ, d5, c4, S, zK, c5 int32
	var zL, c6, zM, c7, c8, zN, lf, zO, d6, zP, zQ, zR, zS, lg, zT, d7 int32
	var zU, zV, zW, zX, lh, zY, d8, zZ, z0, z1, z2, li, z3, d9, z4, z5 int32
	var z6, z7, lj, lk, ll, b6, lm, ln, lo, lp, lq, z8, z9, Aa, Ab, Ac int32
	var lr, v, w, x, Ad, ls, Ae, lt, Af, lu, Ag, lv, Ah, lw, Ai, lx int32
	var Aj, ly, Ak, lz, Al, lA, Am, lB, An, lC, Ao, lD, Ap, lE, Aq, lF int32
	var Ar, lG, As, lH, At, lI, Au, lJ, Av, lK, Aw, fM, ea, fN, as, lL int32
	var fO, Ax, bu, a0, Ay, at, lM, Az, AA, lN, AB, AC, lO, AD, AE, lP int32
	var AF, AG, lQ, AH, AI, lR, AJ, AK, lS, lT, AL, AM, lU, lV, fP, bv int32
	var bw, eb, AN, AO, fQ, AP, lW, AQ, fR, AR, AS, fS, AT, AU, fT, AV int32
	var AW, fU, AX, AY, fV, AZ, A0, bx, lX, A1, f, lY, lZ, l2, A2, A3 int32
	var l3, A4, A5, l4, l5, A6, A7, A8, A9, l6, l7, l8, au, Ba, Bb, Bc int32
	var Bd, Be, Bf, l9, Bg, Bh, fW, ma, mb, Bi, Bj, Bk, c9, mc, ec, md int32
	var Bl, Bm, fX, Bn, Bo, Bp, Bq, ac, b7, a1, ed, Br, Bs, fY, me, mf int32
	var mg, Bt, fZ, Bu, f0, mh, mi, Bv, Bw, f1, mj, mk, ml, Bx, By, mm int32
	var b8, cA, cB, f2, mn, mo, b9, mp, mq, mr, ms, mt, Bz, ee, da, T int32
	var BA, db, BB, dc, BC, dd, de, BD, mu, BE, ef, BF, BG, BH, BI, mv int32
	var BJ, eg, BK, BL, BM, BN, mw, BO, eh, BP, BQ, BR, BS, mx, BT, ei int32
	var BU, BV, BW, BX, my, mz, mA, ca, mB, mC, mD, mE, mF, BY, BZ, B0 int32
	var B1, B2, mG, y, z, A, B3, mH, B4, mI, B5, mJ, B6, mK, B7, mL int32
	var B8, mM, B9, mN, Ca, mO, Cb, mP, Cc, mQ, Cd, mR, Ce, mS, Cf, mT int32
	var Cg, mU, Ch, mV, Ci, mW, Cj, mX, Ck, mY, Cl, mZ, Cm, f3, ej, f4 int32
	var av, m0, f5, Cn, by, a2, Co, aw, m1, Cp, Cq, m2, Cr, Cs, m3, Ct int32
	var Cu, m4, Cv, Cw, m5, Cx, Cy, m6, Cz, CA, m7, m8, CB, CC, m9, na int32
	var f6, bz, bA, ek, CD, CE, f7, CF, nb, CG, f8, CH, CI, f9, CJ, CK int32
	var ga, CL, CM, gb, CN, CO, gc, CP, CQ, bB, nc, CR, CS, CT, df, nd int32
	var el, CU, CV, CW, CX, ad, cb, a3, em, CY, CZ, gd, ne, nf, ng, C0 int32
	var ge, C1, gf, nh, ni, C2, C3, gg, nj, nk, nl, C4, C5, nm, cc, cC int32
	var cD, gh, nn, no, cd, np, nq, nr, ns, nt, C6, en, dg, U, C7, dh int32
	var C8, di, C9, dj, dk, Da, nu, Db, eo, Dc, Dd, De, Df, nv, Dg, ep int32
	var Dh, Di, Dj, Dk, nw, Dl, eq, Dm, Dn, Do, Dp, nx, Dq, er, Dr, Ds int32
	var Dt, Du, ny, nz, nA, ce, nB, nC, nD, nE, nF, Dv, Dw, Dx, Dy, Dz int32
	var nG, B, C, D, DA, nH, DB, nI, DC, nJ, DD, nK, DE, nL, DF, nM int32
	var DG, nN, DH, nO, DI, nP, DJ, nQ, DK, nR, DL, nS, DM, nT, DN, nU int32
	var DO, nV, DP, nW, DQ, nX, DR, nY, DS, nZ, DT, gi, es, gj, ax, n0 int32
	var gk, DU, bC, a4, DV, ay, n1, DW, DX, n2, DY, DZ, n3, D0, D1, n4 int32
	var D2, D3, n5, D4, D5, n6, D6, D7, n7, n8, D8, D9, n9, oa, gl, bD int32
	var bE, et, Ea, Eb, gm, Ec, ob, Ed, gn, Ee, Ef, gp, Eg, Eh, gq, Ei int32
	var Ej, gr, Ek, El, gs, Em, En, bF, oc, g, od, oe, of, Eo, Ep, og int32
	var Eq, Er, oh, oi, Es, Et, Eu, Ev, oj, ok, ol, az, Ew, Ex, Ey, Ez int32
	var EA, EB, om, EC, ED, EE, on, gt, oo, dl, op, oq, EF, or, EG, EH int32
	var EI, os, EJ, EK, ae, cf, a5, eu, EL, EM, gu, ot, ou, ov, EN, gv int32
	var EO, gw, ow, ox, EP, EQ, gx, oy, oz, oA, ER, ES, oB, cg, cE, cF int32
	var gy, oC, oD, ch, oE, oF, oG, oH, oI, ET, ev, dm, V, EU, dn, EV int32
	var do, EW, dp, dq, EX, oJ, EY, ew, EZ, E0, E1, E2, oK, E3, ex, E4 int32
	var E5, E6, E7, oL, E8, ey, E9, Fa, Fb, Fc, oM, Fd, ez, Fe, Ff, Fg int32
	var Fh, oN, oO, oP, ci, oQ, oR, oS, oT, oU, Fi, Fj, Fk, Fl, Fm, oV int32
	var E, F, G, Fn, oW, Fo, oX, Fp, oY, Fq, oZ, Fr, o0, Fs, o1, Ft int32
	var o2, Fu, o3, Fv, o4, Fw, o5, Fx, o6, Fy, o7, Fz, o8, FA, o9, FB int32
	var pa, FC, pb, FD, pc, FE, pd, FF, pe, FG, gz, eA, gA, aA, pf, gB int32
	var FH, bG, a6, FI, aB, pg, FJ, FK, ph, FL, FM, pi, FN, FO, pj, FP int32
	var FQ, pk, FR, FS, pl, FT, FU, pm, pn, FV, FW, po, pp, gC, bH, bI int32
	var eB, FX, FY, gD, FZ, pq, F0, gE, F1, F2, gF, F3, F4, gG, F5, F6 int32
	var gH, F7, F8, gI, F9, Ga, bJ, pr, Gb, Gc, Gd, dr, ps, eC, Ge, Gf int32
	var Gg, Gh, af, cj, a7, eD, Gi, Gj, gJ, pt, pu, pv, Gk, gK, Gl, gL int32
	var pw, px, Gm, Gn, gM, py, pz, pA, Go, Gp, pB, ck, cG, cH, gN, pC int32
	var pD, cl, pE, pF, pG, pH, pI, Gq, eE, ds, W, Gr, dt, Gs, du, Gt int32
	var dv, dw, Gu, pJ, Gv, eF, Gw, Gx, Gy, Gz, pK, GA, eG, GB, GC, GD int32
	var GE, pL, GF, eH, GG, GH, GI, GJ, pM, GK, eI, GL, GM, GN, GO, pN int32
	var pO, pP, cm, pQ, pR, pS, pT, pU, GP, GQ, GR, GS, GT, pV, H, I int32
	var J, GU, pW, GV, pX, GW, pY, GX, pZ, GY, p0, GZ, p1, G1, p2, G2 int32
	var p3, G3, p4, G4, p5, G5, p6, G6, p7, G7, p8, G8, p9, G9, qa, Ha int32
	var qb, Hb, qc, Hc, qd, Hd, qe, He, gO, eJ, gP, aC, qf, gQ, Hf, bK int32
	var a8, Hg, aD, qg, Hh, Hi, qh, Hj, Hk, qi, Hl, Hm, qj, Hn, Ho, qk int32
	var Hp, Hq, ql, Hr, Hs, qm, qn, Ht, Hu, qo, qp, gR, bL, bM, eK, Hv int32
	var Hw, gS, Hx, qq, Hy, gT, Hz, HA, gU, HB, HC, gV, HD, HE, gW, HF int32
	var HG, gX, HH, HI, bN, qr, h, qs, qt, qu, HJ, HK, qv, HL, HM, qw int32
	var qx, HN, HO, HP, HQ, qy, qz, qA, aE, HR, HS, HT, HU, HV, HW, qB int32
	var HX, HY, HZ, qC, gY, qD, dx, qE, qF, H0, qG, H1, H2, H3, qH, H4 int32
	var H5, ag, cn, a9, eL, H6, H7, gZ, qI, qJ, qK, H8, g0, H9, g1, qL int32
	var qM, Ia, Ib, g2, qN, qO, qP, Ic, Id, qQ, co, cI, cJ, g3, qR, qS int32
	var cp, qT, qU, qV, qW, qX, Ie, eM, dy, X, If, dz, Ig, dA, Ih, dB int32
	var dC, Ii, qY, Ij, eN, Ik, Il, Im, In, qZ, Io, eO, Ip, Iq, Ir, Is int32
	var q0, It, eP, Iu, Iv, Iw, Ix, q1, Iy, eQ, Iz, IA, IB, IC, q2, q3 int32
	var q4, cq, q5, q6, q7, q8, q9, ID, IE, IF, IG, IH, ra, K, L, N int32
	var II, rb, IJ, rc, IK, rd, IL, re, IM, rf, IN, rg, IO, rh, IP, ri int32
	var IQ, rj, IR, rk, IS, rl, IT, rm, IU, rn, IV, ro, IW, rp, IX, rq int32
	var IY, rr, IZ, rs, I0, rt, I1, g4, eR, g5, aF, ru, g6, I2, bO, ba int32
	var I3, aG, rv, I4, I5, rw, I6, I7, rx, I8, I9, ry, Ja, Jb, rz, Jc int32
	var Jd, rA, Je, Jf, rB, rC, Jg, Jh, rD, rE, g7, bP, bQ, eS, Ji, Jj int32
	var g8, Jk, rF, Jl, g9, Jm, Jn, ha, Jo, Jp, hb, Jq, Jr, hc, Js, Jt int32
	var hd, Ju, Jv, bR, rG, Jw, Jx, Jy, rH, bb, rI, rJ, aH, Jz, JA, JB int32
	var JC, JD, JE, rK, JF, JG, he, rL, JH, JI, rM, JJ, JK, JL, bc, rN int32
	var rO, aI, JM, JN, JO, JP, JQ, JR, rP, JS, JT, JU, eT, dD, cK, JV int32
	var JW, Y, ah, c, rQ, JX, JY, JZ, J0, hf, J1, J2, rR, rS, cL, J3 int32
	var rT, J4, rU, J5, rV, J6, J7, J8, J9, rW, Ka, Kb, hg, Kc, rX, Kd int32
	var bd, i, rY, rZ, r0, Ke, Kf, r1, Kg, Kh, r2, r3, Ki, Kj, Kk, Kl int32
	var r4, r5, r6, aJ, Km, Kn, Ko, Kp, Kq, Kr, r7, Ks, Kt, Ku, hh, Kv int32
	var r8, Kw, Kx, be, j, r9, sa, sb, Ky, Kz, sc, KA, KB, sd, se, KC int32
	var KD, KE, KF, sf, sg, sh, aK, KG, KH, KI, KJ, KK, KL, si, KM, KN int32
	var KO, sj, KP, hi, KQ, sk, KR, KS, bf, k, sl, sm, sn, KT, KU, so int32
	var KV, KW, sp, sq, KX, KY, KZ, K0, sr, ss, st, aL, K1, K2, K3, K4 int32
	var K5, K6, su, K7, K8, K9, dE, sv, La, eU, sw, hj, aM, sx, dF, ai int32
	var Lb, Lc, Ld, hk, hl, bS, sy, Le, sz, Lf, sA, Lg, sB, Lh, sC, Li int32
	var sD, Lj, sE, Lk, sF, Ll, bT, sG, eV, hm, cM, Lm, sH, Ln, sI, sJ int32
	var Lo, sK, sL, Lp, sM, sN, Lq, Lr, Ls, sO, Lt, Lu, Lv, Lw, sP, Lx int32
	var Ly, dG, Lz, sQ, hn, LA, sR, cN, LB, sS, sT, LC, sU, LD, sV, LE int32
	var LF, LG, LH, sW, LI, LJ, sX, ho, LK, sY, LL, bg, l, sZ, s0, s1 int32
	var LM, LN, s2, LO, LP, s3, s4, LQ, LR, LS, LT, s5, s6, s7, aN, LU int32
	var LV, LW, LX, LY, LZ, s8, L0, L2, L3, hp, L6, s9, L7, L8, bh, n int32
	var ta, tb, tc, L9, Ma, td, Mb, Mc, te, tf, Md, Me, Mf, Mg, tg, th int32
	var ti, aO, Mh, Mi, Mj, Mk, Ml, Mm, tj, Mn, Mo, Mp, tk, Mq, hq, Mr int32
	var tl, Ms, Mt, bi, o, tm, tn, to, Mu, Mv, tp, Mw, Mx, tq, tr, My int32
	var Mz, MA, MB, ts, tt, tu, aP, MC, MD, ME, MF, MG, MH, tv, MI, MJ int32
	var MK, dH, ML, MM, MN, cO, MO, MP, hr, hs, tw, tx, MQ, ty, MR, MS int32
	var tz, tA, ht, eW, tB, tC, MT, tD, MU, MV, tE, MW, hu, eX, tF, tG int32
	var MX, tH, MY, MZ, tI, tJ, M0, M1, M2, tK, eY, eZ, M3, tL, tM, tN int32
	var M4, tO, M5, M6, tP, tQ, M7, tR, hv, e0, tS, tT, M8, tU, M9, Na int32
	var tV, Nb, hw, Nc, tW, cP, Nd, tX, Ne, tY, Nf, Ng, tZ, Nh, Ni, Nj int32
	var Nk, hx, t0, Nl, Nm, hy, bj, t1, t2, aQ, Nn, No, Np, Nq, Nr, Ns int32
	var t3, Nt, Nu, O, hz, d, t4, hA, t5, cr, Nv, t6, Nw, Nx, t7, Ny int32
	var t8, Nz, NA, t9, NB, NC, ua, ND, NE, ub, NF, NG, NH, uc, NI, NJ int32
	var NK, ud, hB, NL, NM, ue, NN, NO, uf, NP, ug, NQ, uh, ui, NR, bk int32
	var uj, uk, aR, NS, NT, NU, NV, NW, NX, ul, NY, um, NZ, aj, P, N0 int32
	dI = 0
	un = m.G0
	m.G0 = un - 32
	uo = m.G0
	if uo < dI {
		goto aR
	}
	bl = -2
	if l0 == 0 {
		aj = bl
		goto b
	}
	up = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if up == 0 {
		aj = bl
		goto b
	}
	uq = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uq == 0 {
		aj = bl
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b == 0 {
		aj = bl
		goto b
	}
	ur = *(*int32)(unsafe.Add(a, uint32(b)))
	if ur != l0 {
		aj = bl
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch bU - 57 {
	case 0, 12, 16, 34, 46, 56:
		goto E
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 47, 48, 49, 50, 51, 52, 53, 54, 55:
		aj = bl
		goto b
	default:
	}
	if bU == 666 {
		goto E
	}
	if bU != 42 {
		aj = bl
		goto b
	}
E:
	if 5 < uint32(l1) {
		aj = bl
		goto b
	}
	us = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if us == 0 {
		goto F
	}
	hC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if hC != 0 {
		goto aS
	}
aT:
	if l1 == 4 {
		goto G
	}
	if bU != 666 {
		goto G
	}
F:
	uu = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = uu
	P = -2
a:
	N0 = m.G0
	m.G0 = N0 + 32
	return P
aR:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	P = aj
	goto a
G:
	uv = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uv == 0 {
		goto aU
	}
	hD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l1
	ux = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ux != 0 {
		goto aV
	}
	if hC != 0 {
		cs = bU
		cQ = dI
		goto m
	}
	if l1 == 4 {
		cs = bU
		cQ = dI
		goto m
	}
	if l1 == 5 {
		goto aW
	}
	hN = 0
aX:
	if 4 < hD {
		goto aY
	}
	hO = 0
aZ:
	if hD<<1+hO < l1<<1+hN {
		cs = bU
		cQ = dI
		goto m
	}
	uO = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = uO
	P = -5
	goto a
aS:
	ut = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ut == 0 {
		goto F
	}
	goto aT
aU:
	uw = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = uw
	P = -5
	goto a
m:
	if cs != 42 {
		goto a0
	}
	uR = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uR == 0 {
		goto a1
	}
	uS = *(*int32)(unsafe.Add(a, uint32(b)+48))
	hP = 0
	uT = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if 1 < uT {
		dJ = hP
		goto z
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if e6 < 2 {
		dJ = hP
		goto z
	}
	if uint32(e6) < 6 {
		dJ = 64
		goto z
	}
	if e6 == 6 {
		goto a2
	}
	hQ = 192
a3:
	dJ = hQ
z:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cQ + 1
	uU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	hR = dJ | (uS<<12 - 30720)
	uV = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if uV != 0 {
		goto a4
	}
	dK = hR
a5:
	uW = int32(uint32(dK) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(uU+cQ))) = uint8(uW)
	hS = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hS + 1
	uX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	hT = 31
	uY = base.I32_rem_u_s(dK, hT)
	uZ = uY | dK ^ hT
	*(*uint8)(unsafe.Add(a, uint32(hS+uX))) = uint8(uZ)
	u0 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if u0 != 0 {
		goto a6
	}
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 113
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 1
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Fn13298(m, aS)
	a = m.M
	h0 = *(*int32)(unsafe.Add(a, uint32(aS)+20))
	h1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(h0) < uint32(h1) {
		goto a8
	}
	al = h1
a9:
	if al == 0 {
		goto H
	}
	if al != 0 {
		goto ba
	}
bb:
	va = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = va + al
	vb = *(*int32)(unsafe.Add(a, uint32(aS)+16))
	*(*int32)(unsafe.Add(a, uint32(aS)+16)) = vb + al
	vc = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = vc + al
	vd = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = vd - al
	h2 = *(*int32)(unsafe.Add(a, uint32(aS)+20))
	*(*int32)(unsafe.Add(a, uint32(aS)+20)) = h2 - al
	if h2 != al {
		goto H
	}
	ve = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	*(*int32)(unsafe.Add(a, uint32(aS)+16)) = ve
H:
	vf = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if vf != 0 {
		goto bc
	}
	vg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e7 = vg
bd:
	if e7 == 57 {
		goto be
	}
	jJ = e7
bf:
	switch jJ - 69 {
	case 0:
		goto I
	default:
	case 4:
		goto J
	case 22:
		goto K
	case 34:
		goto L
	}
M:
	JU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if JU != 0 {
		Y = l0
		ah = l1
		c = b
		goto N
	}
	eT = l0
	dD = l1
	cK = b
bg:
	JV = *(*int32)(unsafe.Add(a, uint32(cK)+116))
	if JV != 0 {
		Y = eT
		ah = dD
		c = cK
		goto N
	}
	if dD == 0 {
		goto bh
	}
	JW = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	if JW == 666 {
		O = eT
		hz = dD
		d = cK
		goto A
	}
	Y = eT
	ah = dD
	c = cK
N:
	rQ = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if rQ == 0 {
		goto bi
	}
	JY = *(*int32)(unsafe.Add(a, uint32(c)+136))
	switch JY - 2 {
	case 0:
		goto B
	case 1:
		goto n
	default:
	}
	ML = *(*int32)(unsafe.Add(a, uint32(rQ*12)+uint32(_consts[42])))
	MM = m.T0[ML].(func(*base.Module, int32, int32) int32)(m, c, ah)
	a = m.M
	MN = m.ExcPending
	if MN != 0 {
		goto bj
	}
	cO = MM
C:
	if cO&-2 == 2 {
		goto bk
	}
bl:
	if cO&-3 == 0 {
		goto bm
	}
	if cO != 1 {
		O = Y
		hz = ah
		d = c
		goto A
	}
	switch ah - 1 {
	case 0:
		goto bn
	default:
	case 4:
		goto o
	}
	eY = 0
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[43])))
	if 14 <= eZ {
		goto bo
	}
	M7 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[44]))))
	tR = int32(int64(M7) | int64(eY<<(uint(eZ)%32)))
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[44]))) = uint16(tR)
	hv = tR
	e0 = eZ + 3
bp:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[43]))) = e0
	if 9 <= e0 {
		goto bq
	}
	if e0 <= 0 {
		goto O
	}
	tV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = tV + 1
	Nb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(tV+Nb))) = uint8(hv)
O:
	hw = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[44]))) = uint16(hw)
	Nc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[43]))) = hw
	tW = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cP = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = tW + cP
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[45]))) = (Nc-cP)&7 + cP
	Nd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(tW+Nd))) = uint8(eY)
	tX = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = tX + cP
	Ne = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(tX+Ne))) = uint8(hw)
	tY = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = tY + cP
	Nf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Ng = 65535
	*(*uint8)(unsafe.Add(a, uint32(tY+Nf))) = uint8(Ng)
	tZ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = tZ + cP
	Nh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Ni = 255
	*(*uint8)(unsafe.Add(a, uint32(tZ+Nh))) = uint8(Ni)
	Nj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = Nj + eY
	if ah != 3 {
		goto o
	}
	Nk = *(*int32)(unsafe.Add(a, uint32(c)+76))
	hx = Nk<<1 - 2
	t0 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	Nl = 0
	*(*uint16)(unsafe.Add(a, uint32(hx+t0))) = uint16(Nl)
	if hx != 0 {
		goto br
	}
bs:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[46]))) = 0
	Nm = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if Nm != 0 {
		goto o
	}
	hy = 0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[47]))) = hy
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = hy
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = hy
o:
	bj = *(*int32)(unsafe.Add(a, uint32(Y)+28))
	Fn13298(m, bj)
	a = m.M
	t1 = *(*int32)(unsafe.Add(a, uint32(bj)+20))
	t2 = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	if uint32(t1) < uint32(t2) {
		goto bt
	}
	aQ = t2
bu:
	if aQ == 0 {
		goto P
	}
	if aQ != 0 {
		goto bv
	}
bw:
	Np = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = Np + aQ
	Nq = *(*int32)(unsafe.Add(a, uint32(bj)+16))
	*(*int32)(unsafe.Add(a, uint32(bj)+16)) = Nq + aQ
	Nr = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = Nr + aQ
	Ns = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = Ns - aQ
	t3 = *(*int32)(unsafe.Add(a, uint32(bj)+20))
	*(*int32)(unsafe.Add(a, uint32(bj)+20)) = t3 - aQ
	if t3 != aQ {
		goto P
	}
	Nt = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	*(*int32)(unsafe.Add(a, uint32(bj)+16)) = Nt
P:
	Nu = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	if Nu != 0 {
		O = Y
		hz = ah
		d = c
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = -1
	P = 0
	goto a
aV:
	hE = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	if hE == 16 {
		goto bx
	}
	if hE < 8 {
		goto by
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hJ + 1
	uC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	uD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))))
	*(*uint8)(unsafe.Add(a, uint32(hJ+uC))) = uint8(uD)
	uE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = uint16(uE)
	uF = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	hK = uF - 8
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = hK
by:
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(e1) < uint32(e2) {
		goto bA
	}
	ak = e2
bB:
	if ak == 0 {
		e4 = e2
		e5 = e1
		goto Q
	}
	if ak != 0 {
		goto bC
	}
bD:
	uI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = uI + ak
	uJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = uJ + ak
	uK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = uK + ak
	uL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e3 = uL - ak
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e3
	hL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	hM = hL - ak
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hM
	if ak != hL {
		e4 = e3
		e5 = hM
		goto Q
	}
	uM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = uM
	e4 = e3
	e5 = 0
Q:
	if e4 != 0 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = -1
	P = 0
	goto a
bx:
	hF = *(*int32)(unsafe.Add(a, uint32(b)+20))
	hG = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hF + hG
	uy = *(*int32)(unsafe.Add(a, uint32(b)+8))
	uz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))))
	*(*uint8)(unsafe.Add(a, uint32(hF+uy))) = uint8(uz)
	hH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hH + hG
	uA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	uB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))))
	*(*uint8)(unsafe.Add(a, uint32(hH+uA))) = uint8(uB)
	hI = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = uint16(hI)
	hK = hI
	goto bz
bA:
	ak = e1
	goto bB
bC:
	uG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	uH = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, uG, uH, ak)
	goto bD
bE:
	uN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cs = uN
	cQ = e5
	goto m
aW:
	hN = -9
	goto aX
aY:
	hO = -9
	goto aZ
A:
	if hz != 4 {
		goto bF
	}
	t4 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if t4 <= 0 {
		aj = 1
		goto b
	}
	hA = *(*int32)(unsafe.Add(a, uint32(O)+48))
	if t4 == 2 {
		goto bG
	}
	ud = *(*int32)(unsafe.Add(a, uint32(d)+20))
	hB = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ud + hB
	NL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	NM = int32(uint32(hA) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(ud+NL))) = uint8(NM)
	ue = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ue + hB
	NN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	NO = int32(uint32(hA) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(ue+NN))) = uint8(NO)
	uf = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = uf + hB
	NP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ug = *(*int32)(unsafe.Add(a, uint32(O)+48))
	NQ = int32(uint32(ug) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(uf+NP))) = uint8(NQ)
	uh = ug
bH:
	ui = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ui + 1
	NR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*uint8)(unsafe.Add(a, uint32(ui+NR))) = uint8(uh)
	bk = *(*int32)(unsafe.Add(a, uint32(O)+28))
	Fn13298(m, bk)
	a = m.M
	uj = *(*int32)(unsafe.Add(a, uint32(bk)+20))
	uk = *(*int32)(unsafe.Add(a, uint32(O)+16))
	if uint32(uj) < uint32(uk) {
		goto bI
	}
	aR = uk
bJ:
	if aR == 0 {
		goto R
	}
	if aR != 0 {
		goto bK
	}
bL:
	NU = *(*int32)(unsafe.Add(a, uint32(O)+12))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = NU + aR
	NV = *(*int32)(unsafe.Add(a, uint32(bk)+16))
	*(*int32)(unsafe.Add(a, uint32(bk)+16)) = NV + aR
	NW = *(*int32)(unsafe.Add(a, uint32(O)+20))
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = NW + aR
	NX = *(*int32)(unsafe.Add(a, uint32(O)+16))
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = NX - aR
	ul = *(*int32)(unsafe.Add(a, uint32(bk)+20))
	*(*int32)(unsafe.Add(a, uint32(bk)+20)) = ul - aR
	if ul != aR {
		goto R
	}
	NY = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	*(*int32)(unsafe.Add(a, uint32(bk)+16)) = NY
R:
	um = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if 0 < um {
		goto bM
	}
bN:
	NZ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aj = base.B2i32(NZ == 0)
	goto b
S:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = -1
	P = 0
	goto a
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = -1
	P = 0
	goto a
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = -1
	P = 0
	goto a
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = -1
	P = 0
	goto a
L:
	Jw = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Jx = *(*int32)(unsafe.Add(a, uint32(Jw)+44))
	if Jx != 0 {
		goto bR
	}
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 113
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Fn13298(m, bc)
	a = m.M
	rN = *(*int32)(unsafe.Add(a, uint32(bc)+20))
	rO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(rN) < uint32(rO) {
		goto bT
	}
	aI = rO
bU:
	if aI == 0 {
		goto T
	}
	if aI != 0 {
		goto bV
	}
bW:
	JO = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = JO + aI
	JP = *(*int32)(unsafe.Add(a, uint32(bc)+16))
	*(*int32)(unsafe.Add(a, uint32(bc)+16)) = JP + aI
	JQ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = JQ + aI
	JR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = JR - aI
	rP = *(*int32)(unsafe.Add(a, uint32(bc)+20))
	*(*int32)(unsafe.Add(a, uint32(bc)+20)) = rP - aI
	if rP != aI {
		goto T
	}
	JS = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	*(*int32)(unsafe.Add(a, uint32(bc)+16)) = JS
T:
	JT = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if JT == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = -1
	P = 0
	goto a
K:
	Gb = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Gc = *(*int32)(unsafe.Add(a, uint32(Gb)+36))
	if Gc == 0 {
		goto D
	}
	Gd = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dr = Gd
bX:
	ps = *(*int32)(unsafe.Add(a, uint32(b)+28))
	eC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Ge = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if eC == Ge {
		goto bY
	}
	gY = eC
	qD = ps
	dx = dr
bZ:
	qE = *(*int32)(unsafe.Add(a, uint32(b)+32))
	qF = 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = qE + qF
	H0 = *(*int32)(unsafe.Add(a, uint32(qD)+36))
	qG = int32(*(*uint8)(unsafe.Add(a, uint32(qE+H0))))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gY + qF
	H1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*uint8)(unsafe.Add(a, uint32(H1+gY))) = uint8(qG)
	if qG != 0 {
		dr = dx
		goto bX
	}
	H2 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	H3 = *(*int32)(unsafe.Add(a, uint32(H2)+44))
	if H3 == 0 {
		goto D
	}
	qH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(qH) <= uint32(dx) {
		goto D
	}
	H4 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	H5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ag = H5 + dx
	cn = qH - dx
	a9 = 0
	if ag == a9 {
		goto b0
	}
	eL = H4 ^ -1
	if 23 <= uint32(cn) {
		goto b1
	}
	g4 = ag
	eR = cn
	g5 = eL
b2:
	if 8 <= uint32(eR) {
		goto b3
	}
	bP = g4
	bQ = eR
	eS = g5
b4:
	if bQ == 0 {
		bR = eS
		goto c
	}
	Ji = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	Jj = *(*int32)(unsafe.Add(a, uint32((Ji^eS)&255<<2)+uint32(_consts[49])))
	g8 = Jj ^ int32(uint32(eS)>>8)
	if bQ == 1 {
		bR = g8
		goto c
	}
	Jk = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+1)))
	rF = 2
	Jl = *(*int32)(unsafe.Add(a, uint32((Jk^g8)&255<<(uint(rF)%32))+uint32(_consts[49])))
	g9 = Jl ^ int32(uint32(g8)>>8)
	if bQ == rF {
		bR = g9
		goto c
	}
	Jm = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+2)))
	Jn = *(*int32)(unsafe.Add(a, uint32((Jm^g9)&255<<2)+uint32(_consts[49])))
	ha = Jn ^ int32(uint32(g9)>>8)
	if bQ == 3 {
		bR = ha
		goto c
	}
	Jo = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+3)))
	Jp = *(*int32)(unsafe.Add(a, uint32((Jo^ha)&255<<2)+uint32(_consts[49])))
	hb = Jp ^ int32(uint32(ha)>>8)
	if bQ == 4 {
		bR = hb
		goto c
	}
	Jq = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+4)))
	Jr = *(*int32)(unsafe.Add(a, uint32((Jq^hb)&255<<2)+uint32(_consts[49])))
	hc = Jr ^ int32(uint32(hb)>>8)
	if bQ == 5 {
		bR = hc
		goto c
	}
	Js = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+5)))
	Jt = *(*int32)(unsafe.Add(a, uint32((Js^hc)&255<<2)+uint32(_consts[49])))
	hd = Jt ^ int32(uint32(hc)>>8)
	if bQ == 6 {
		bR = hd
		goto c
	}
	Ju = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+6)))
	Jv = *(*int32)(unsafe.Add(a, uint32((Ju^hd)&255<<2)+uint32(_consts[49])))
	bR = Jv ^ int32(uint32(hd)>>8)
c:
	rG = bR ^ -1
b5:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = rG
D:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 103
	goto L
J:
	CR = *(*int32)(unsafe.Add(a, uint32(b)+28))
	CS = *(*int32)(unsafe.Add(a, uint32(CR)+28))
	if CS != 0 {
		goto b6
	}
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 91
	goto K
I:
	jK = *(*int32)(unsafe.Add(a, uint32(b)+28))
	jL = *(*int32)(unsafe.Add(a, uint32(jK)+16))
	if jL != 0 {
		goto b8
	}
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 73
	goto J
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = -1
	P = 0
	goto a
a0:
	if cs != 666 {
		e7 = cs
		goto bd
	}
	uP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uP == 0 {
		eT = l0
		dD = l1
		cK = b
		goto bg
	}
	uQ = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = uQ
	P = -5
	goto a
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 113
	goto M
a2:
	hQ = 128
	goto a3
a4:
	dK = hR | 32
	goto a5
a6:
	hU = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dL = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hU + dL
	u1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	hV = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	u2 = int32(uint32(hV) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(hU+u1))) = uint8(u2)
	hW = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hW + dL
	u3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u4 = int32(uint32(hV) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(hW+u3))) = uint8(u4)
	hX = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hX + dL
	u5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	hY = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	u6 = int32(uint32(hY) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(hX+u5))) = uint8(u6)
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hZ + dL
	u7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*uint8)(unsafe.Add(a, uint32(hZ+u7))) = uint8(hY)
	goto a7
a8:
	al = h0
	goto a9
ba:
	u8 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u9 = *(*int32)(unsafe.Add(a, uint32(aS)+16))
	base.MemoryCopy(m, u8, u9, al)
	goto bb
be:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e8 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h3 + e8
	vh = *(*int32)(unsafe.Add(a, uint32(b)+8))
	vi = 31
	*(*uint8)(unsafe.Add(a, uint32(h3+vh))) = uint8(vi)
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h4 + e8
	vj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	vk = 139
	*(*uint8)(unsafe.Add(a, uint32(h4+vj))) = uint8(vk)
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h5 + e8
	vl = *(*int32)(unsafe.Add(a, uint32(b)+8))
	vm = 8
	*(*uint8)(unsafe.Add(a, uint32(h5+vl))) = uint8(vm)
	ct = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ct == 0 {
		goto ca
	}
	in = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = in + 1
	io = 2
	vE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	vF = *(*int32)(unsafe.Add(a, uint32(ct)))
	ip = 0
	vG = *(*int32)(unsafe.Add(a, uint32(ct)+44))
	if vG != 0 {
		goto cb
	}
	iq = ip
cc:
	vH = *(*int32)(unsafe.Add(a, uint32(ct)+16))
	if vH != 0 {
		goto cd
	}
	ir = 0
ce:
	vI = *(*int32)(unsafe.Add(a, uint32(ct)+28))
	if vI != 0 {
		goto cf
	}
	is = 0
cg:
	vJ = *(*int32)(unsafe.Add(a, uint32(ct)+36))
	if vJ != 0 {
		goto ch
	}
	it = 0
ci:
	vK = base.B2i32(vF != ip) | iq | ir | is | it
	*(*uint8)(unsafe.Add(a, uint32(in+vE))) = uint8(vK)
	iu = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dM = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iu + dM
	vL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	vM = *(*int32)(unsafe.Add(a, uint32(b)+28))
	vN = *(*int32)(unsafe.Add(a, uint32(vM)+4))
	*(*uint8)(unsafe.Add(a, uint32(iu+vL))) = uint8(vN)
	iv = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iv + dM
	vO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	vP = *(*int32)(unsafe.Add(a, uint32(b)+28))
	vQ = *(*int32)(unsafe.Add(a, uint32(vP)+4))
	vR = int32(uint32(vQ) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(iv+vO))) = uint8(vR)
	iw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iw + dM
	vS = *(*int32)(unsafe.Add(a, uint32(b)+8))
	vT = *(*int32)(unsafe.Add(a, uint32(b)+28))
	vU = int32(*(*uint16)(unsafe.Add(a, uint32(vT)+6)))
	*(*uint8)(unsafe.Add(a, uint32(iw+vS))) = uint8(vU)
	ix = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ix + dM
	vV = *(*int32)(unsafe.Add(a, uint32(b)+8))
	vW = *(*int32)(unsafe.Add(a, uint32(b)+28))
	vX = int32(*(*uint8)(unsafe.Add(a, uint32(vW)+7)))
	*(*uint8)(unsafe.Add(a, uint32(ix+vV))) = uint8(vX)
	iy = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if iy != 9 {
		goto cj
	}
	iC = io
ck:
	iD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	iE = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iD + iE
	vZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*uint8)(unsafe.Add(a, uint32(iD+vZ))) = uint8(iC)
	iF = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iF + iE
	v0 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v1 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	v2 = *(*int32)(unsafe.Add(a, uint32(v1)+12))
	*(*uint8)(unsafe.Add(a, uint32(iF+v0))) = uint8(v2)
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	v3 = *(*int32)(unsafe.Add(a, uint32(e9)+16))
	if v3 != 0 {
		goto cl
	}
	iJ = e9
cm:
	wb = *(*int32)(unsafe.Add(a, uint32(iJ)+44))
	if wb != 0 {
		goto cn
	}
co:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 69
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	goto I
cp:
	xD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jJ = xD
	goto bf
ca:
	h6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cR = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h6 + cR
	vn = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cS = 0
	*(*uint8)(unsafe.Add(a, uint32(h6+vn))) = uint8(cS)
	h7 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h7 + cR
	vo = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*uint8)(unsafe.Add(a, uint32(h7+vo))) = uint8(cS)
	h8 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h8 + cR
	vp = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*uint8)(unsafe.Add(a, uint32(h8+vp))) = uint8(cS)
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h9 + cR
	vq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*uint8)(unsafe.Add(a, uint32(h9+vq))) = uint8(cS)
	ia = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ia + cR
	vr = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*uint8)(unsafe.Add(a, uint32(ia+vr))) = uint8(cS)
	ib = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ib != 9 {
		goto cq
	}
	ig = 2
cr:
	ih = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ii = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ih + ii
	vt = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*uint8)(unsafe.Add(a, uint32(ih+vt))) = uint8(ig)
	ij = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ij + ii
	vu = *(*int32)(unsafe.Add(a, uint32(b)+8))
	vv = 3
	*(*uint8)(unsafe.Add(a, uint32(ij+vu))) = uint8(vv)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 113
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Fn13298(m, aT)
	a = m.M
	ik = *(*int32)(unsafe.Add(a, uint32(aT)+20))
	il = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(ik) < uint32(il) {
		goto cs
	}
	am = il
ct:
	if am == 0 {
		goto U
	}
	if am != 0 {
		goto cu
	}
cv:
	vy = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = vy + am
	vz = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	*(*int32)(unsafe.Add(a, uint32(aT)+16)) = vz + am
	vA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = vA + am
	vB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = vB - am
	im = *(*int32)(unsafe.Add(a, uint32(aT)+20))
	*(*int32)(unsafe.Add(a, uint32(aT)+20)) = im - am
	if im != am {
		goto U
	}
	vC = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	*(*int32)(unsafe.Add(a, uint32(aT)+16)) = vC
U:
	vD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if vD == 0 {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = -1
	P = 0
	goto a
cq:
	ic = 4
	vs = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if 1 < vs {
		goto cw
	}
	id = 0
cx:
	if ib < 2 {
		goto cy
	}
	ie = id
cz:
	ig = ie
	goto cr
cw:
	id = ic
	goto cx
cy:
	ie = ic
	goto cz
cs:
	am = ik
	goto ct
cu:
	vw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	vx = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	base.MemoryCopy(m, vw, vx, am)
	goto cv
cb:
	iq = io
	goto cc
cd:
	ir = 4
	goto ce
cf:
	is = 8
	goto cg
ch:
	it = 16
	goto ci
cj:
	iz = 4
	vY = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if 1 < vY {
		goto cA
	}
	iA = 0
cB:
	if iy < 2 {
		goto cC
	}
	iB = iA
cD:
	iC = iB
	goto ck
cA:
	iA = iz
	goto cB
cC:
	iB = iz
	goto cD
cl:
	iG = *(*int32)(unsafe.Add(a, uint32(b)+20))
	iH = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iG + iH
	v4 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v5 = *(*int32)(unsafe.Add(a, uint32(e9)+20))
	*(*uint8)(unsafe.Add(a, uint32(iG+v4))) = uint8(v5)
	iI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iI + iH
	v6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v7 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	v8 = *(*int32)(unsafe.Add(a, uint32(v7)+20))
	v9 = int32(uint32(v8) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(iI+v6))) = uint8(v9)
	wa = *(*int32)(unsafe.Add(a, uint32(b)+28))
	iJ = wa
	goto cm
cn:
	wc = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aU = 0
	if Z == aU {
		goto cE
	}
	dN = wc ^ -1
	if 23 <= uint32(bV) {
		goto cF
	}
	ff = Z
	dT = bV
	fg = dN
cG:
	if 8 <= uint32(dT) {
		goto cH
	}
	bn = ff
	bo = dT
	dU = fg
cI:
	if bo == 0 {
		bp = dU
		goto d
	}
	xp = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	xq = *(*int32)(unsafe.Add(a, uint32((xp^dU)&255<<2)+uint32(_consts[49])))
	fj = xq ^ int32(uint32(dU)>>8)
	if bo == 1 {
		bp = fj
		goto d
	}
	xr = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+1)))
	jH = 2
	xs = *(*int32)(unsafe.Add(a, uint32((xr^fj)&255<<(uint(jH)%32))+uint32(_consts[49])))
	fk = xs ^ int32(uint32(fj)>>8)
	if bo == jH {
		bp = fk
		goto d
	}
	xt = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+2)))
	xu = *(*int32)(unsafe.Add(a, uint32((xt^fk)&255<<2)+uint32(_consts[49])))
	fl = xu ^ int32(uint32(fk)>>8)
	if bo == 3 {
		bp = fl
		goto d
	}
	xv = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+3)))
	xw = *(*int32)(unsafe.Add(a, uint32((xv^fl)&255<<2)+uint32(_consts[49])))
	fm = xw ^ int32(uint32(fl)>>8)
	if bo == 4 {
		bp = fm
		goto d
	}
	xx = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+4)))
	xy = *(*int32)(unsafe.Add(a, uint32((xx^fm)&255<<2)+uint32(_consts[49])))
	fn = xy ^ int32(uint32(fm)>>8)
	if bo == 5 {
		bp = fn
		goto d
	}
	xz = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+5)))
	xA = *(*int32)(unsafe.Add(a, uint32((xz^fn)&255<<2)+uint32(_consts[49])))
	fo = xA ^ int32(uint32(fn)>>8)
	if bo == 6 {
		bp = fo
		goto d
	}
	xB = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+6)))
	xC = *(*int32)(unsafe.Add(a, uint32((xB^fo)&255<<2)+uint32(_consts[49])))
	bp = xC ^ int32(uint32(fo)>>8)
d:
	jI = bp ^ -1
cJ:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = jI
	goto co
cE:
	jI = 0
	goto cJ
cF:
	if Z&3 == 0 {
		bW = Z
		cu = bV
		cv = dN
		goto p
	}
	wd = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	we = *(*int32)(unsafe.Add(a, uint32((wd^dN)&255<<2)+uint32(_consts[49])))
	fa = we ^ int32(uint32(dN)>>8)
	iK = 1
	iL = Z + iK
	iM = bV - iK
	if iM == 0 {
		goto V
	}
	if iL&3 == 0 {
		goto V
	}
	wf = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+1)))
	fb = 2
	wg = *(*int32)(unsafe.Add(a, uint32((wf^fa)&255<<(uint(fb)%32))+uint32(_consts[49])))
	fc = wg ^ int32(uint32(fa)>>8)
	iN = Z + fb
	iO = bV - fb
	if iO == 0 {
		goto W
	}
	if iN&3 == 0 {
		goto W
	}
	wh = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+2)))
	wi = *(*int32)(unsafe.Add(a, uint32((wh^fc)&255<<2)+uint32(_consts[49])))
	fd = wi ^ int32(uint32(fc)>>8)
	iP = 3
	iQ = Z + iP
	iR = bV - iP
	if iR == 0 {
		goto X
	}
	if iQ&3 == 0 {
		goto X
	}
	wj = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+3)))
	wk = *(*int32)(unsafe.Add(a, uint32((wj^fd)&255<<2)+uint32(_consts[49])))
	iS = 4
	bW = Z + iS
	cu = bV - iS
	cv = wk ^ int32(uint32(fd)>>8)
p:
	fe = base.I32_div_u_s(cu, int32(20))
	iT = fe - 1
	if iT == 0 {
		goto cK
	}
	iU = cv
	bX = bW
	iV = aU
	iW = aU
	iX = aU
	iY = aU
	iZ = iT
cL:
	wl = *(*int32)(unsafe.Add(a, uint32(bX)))
	dO = wl ^ iU
	cT = 22
	Q = 1020
	wm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dO)>>(uint(cT)%32))&Q)+uint32(_consts[50])))
	cU = 14
	wn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dO)>>(uint(cU)%32))&Q)+uint32(_consts[51])))
	cV = 6
	wo = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dO)>>(uint(cV)%32))&Q)+uint32(_consts[52])))
	cW = 255
	cX = 2
	wp = *(*int32)(unsafe.Add(a, uint32(dO&cW<<(uint(cX)%32))+uint32(_consts[53])))
	i0 = wm ^ (wn ^ (wo ^ wp))
	wq = *(*int32)(unsafe.Add(a, uint32(bX+16)))
	dP = wq ^ iY
	wr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dP)>>(uint(cT)%32))&Q)+uint32(_consts[50])))
	ws = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dP)>>(uint(cU)%32))&Q)+uint32(_consts[51])))
	wt = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dP)>>(uint(cV)%32))&Q)+uint32(_consts[52])))
	wu = *(*int32)(unsafe.Add(a, uint32(dP&cW<<(uint(cX)%32))+uint32(_consts[53])))
	i1 = wr ^ (ws ^ (wt ^ wu))
	wv = *(*int32)(unsafe.Add(a, uint32(bX+12)))
	dQ = wv ^ iX
	ww = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dQ)>>(uint(cT)%32))&Q)+uint32(_consts[50])))
	wx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dQ)>>(uint(cU)%32))&Q)+uint32(_consts[51])))
	wy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dQ)>>(uint(cV)%32))&Q)+uint32(_consts[52])))
	wz = *(*int32)(unsafe.Add(a, uint32(dQ&cW<<(uint(cX)%32))+uint32(_consts[53])))
	i2 = ww ^ (wx ^ (wy ^ wz))
	wA = *(*int32)(unsafe.Add(a, uint32(bX+8)))
	dR = wA ^ iV
	wB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dR)>>(uint(cT)%32))&Q)+uint32(_consts[50])))
	wC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dR)>>(uint(cU)%32))&Q)+uint32(_consts[51])))
	wD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dR)>>(uint(cV)%32))&Q)+uint32(_consts[52])))
	wE = *(*int32)(unsafe.Add(a, uint32(dR&cW<<(uint(cX)%32))+uint32(_consts[53])))
	i3 = wB ^ (wC ^ (wD ^ wE))
	wF = *(*int32)(unsafe.Add(a, uint32(bX+4)))
	dS = wF ^ iW
	wG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dS)>>(uint(cT)%32))&Q)+uint32(_consts[50])))
	wH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dS)>>(uint(cU)%32))&Q)+uint32(_consts[51])))
	wI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dS)>>(uint(cV)%32))&Q)+uint32(_consts[52])))
	wJ = *(*int32)(unsafe.Add(a, uint32(dS&cW<<(uint(cX)%32))+uint32(_consts[53])))
	i4 = wG ^ (wH ^ (wI ^ wJ))
	i5 = iZ - 1
	if i5 != 0 {
		iU = i0
		bX = bX + 20
		iV = i3
		iW = i4
		iX = i2
		iY = i1
		iZ = i5
		goto cL
	}
	i6 = 20
	bY = bW + fe*i6 - i6
	i7 = i0
	i8 = i3
	i9 = i4
	ja = i2
	jb = i1
cM:
	wK = *(*int32)(unsafe.Add(a, uint32(bY)+16))
	wL = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	wM = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	wN = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	wO = *(*int32)(unsafe.Add(a, uint32(bY)))
	jc = wO ^ i7
	p = 8
	q = 255
	r = 2
	wP = *(*int32)(unsafe.Add(a, uint32(jc&q<<(uint(r)%32))+uint32(_consts[49])))
	jd = int32(uint32(jc)>>(uint(p)%32)) ^ wP
	wQ = *(*int32)(unsafe.Add(a, uint32(jd&q<<(uint(r)%32))+uint32(_consts[49])))
	je = int32(uint32(jd)>>(uint(p)%32)) ^ wQ
	wR = *(*int32)(unsafe.Add(a, uint32(je&q<<(uint(r)%32))+uint32(_consts[49])))
	jf = int32(uint32(je)>>(uint(p)%32)) ^ wR
	wS = *(*int32)(unsafe.Add(a, uint32(jf&q<<(uint(r)%32))+uint32(_consts[49])))
	jg = wN ^ (wS ^ i9) ^ int32(uint32(jf)>>(uint(p)%32))
	wT = *(*int32)(unsafe.Add(a, uint32(jg&q<<(uint(r)%32))+uint32(_consts[49])))
	jh = int32(uint32(jg)>>(uint(p)%32)) ^ wT
	wU = *(*int32)(unsafe.Add(a, uint32(jh&q<<(uint(r)%32))+uint32(_consts[49])))
	ji = int32(uint32(jh)>>(uint(p)%32)) ^ wU
	wV = *(*int32)(unsafe.Add(a, uint32(ji&q<<(uint(r)%32))+uint32(_consts[49])))
	jj = int32(uint32(ji)>>(uint(p)%32)) ^ wV
	wW = *(*int32)(unsafe.Add(a, uint32(jj&q<<(uint(r)%32))+uint32(_consts[49])))
	jk = wM ^ (wW ^ i8) ^ int32(uint32(jj)>>(uint(p)%32))
	wX = *(*int32)(unsafe.Add(a, uint32(jk&q<<(uint(r)%32))+uint32(_consts[49])))
	jl = int32(uint32(jk)>>(uint(p)%32)) ^ wX
	wY = *(*int32)(unsafe.Add(a, uint32(jl&q<<(uint(r)%32))+uint32(_consts[49])))
	jm = int32(uint32(jl)>>(uint(p)%32)) ^ wY
	wZ = *(*int32)(unsafe.Add(a, uint32(jm&q<<(uint(r)%32))+uint32(_consts[49])))
	jn = int32(uint32(jm)>>(uint(p)%32)) ^ wZ
	w0 = *(*int32)(unsafe.Add(a, uint32(jn&q<<(uint(r)%32))+uint32(_consts[49])))
	jo = wL ^ (w0 ^ ja) ^ int32(uint32(jn)>>(uint(p)%32))
	w1 = *(*int32)(unsafe.Add(a, uint32(jo&q<<(uint(r)%32))+uint32(_consts[49])))
	jp = int32(uint32(jo)>>(uint(p)%32)) ^ w1
	w2 = *(*int32)(unsafe.Add(a, uint32(jp&q<<(uint(r)%32))+uint32(_consts[49])))
	jq = int32(uint32(jp)>>(uint(p)%32)) ^ w2
	w3 = *(*int32)(unsafe.Add(a, uint32(jq&q<<(uint(r)%32))+uint32(_consts[49])))
	jr = int32(uint32(jq)>>(uint(p)%32)) ^ w3
	w4 = *(*int32)(unsafe.Add(a, uint32(jr&q<<(uint(r)%32))+uint32(_consts[49])))
	js = wK ^ (w4 ^ jb) ^ int32(uint32(jr)>>(uint(p)%32))
	w5 = *(*int32)(unsafe.Add(a, uint32(js&q<<(uint(r)%32))+uint32(_consts[49])))
	jt = int32(uint32(js)>>(uint(p)%32)) ^ w5
	w6 = *(*int32)(unsafe.Add(a, uint32(jt&q<<(uint(r)%32))+uint32(_consts[49])))
	ju = int32(uint32(jt)>>(uint(p)%32)) ^ w6
	w7 = *(*int32)(unsafe.Add(a, uint32(ju&q<<(uint(r)%32))+uint32(_consts[49])))
	jv = int32(uint32(ju)>>(uint(p)%32)) ^ w7
	w8 = *(*int32)(unsafe.Add(a, uint32(jv&q<<(uint(r)%32))+uint32(_consts[49])))
	ff = bY + 20
	dT = cu + fe*-20
	fg = int32(uint32(jv)>>(uint(p)%32)) ^ w8
	goto cG
V:
	bW = iL
	cu = iM
	cv = fa
	goto p
W:
	bW = iN
	cu = iO
	cv = fc
	goto p
X:
	bW = iQ
	cu = iR
	cv = fd
	goto p
cK:
	bY = bW
	i7 = cv
	i8 = aU
	i9 = aU
	ja = aU
	jb = aU
	goto cM
cH:
	an = ff
	jw = dT
	fh = fg
cN:
	w9 = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	bm = 255
	aV = 2
	xa = *(*int32)(unsafe.Add(a, uint32((w9^fh)&bm<<(uint(aV)%32))+uint32(_consts[49])))
	ao = 8
	jx = xa ^ int32(uint32(fh)>>(uint(ao)%32))
	xb = int32(*(*uint8)(unsafe.Add(a, uint32(an+1))))
	xc = *(*int32)(unsafe.Add(a, uint32((xb^jx)&bm<<(uint(aV)%32))+uint32(_consts[49])))
	jy = int32(uint32(jx)>>(uint(ao)%32)) ^ xc
	xd = int32(*(*uint8)(unsafe.Add(a, uint32(an+aV))))
	xe = *(*int32)(unsafe.Add(a, uint32((xd^jy)&bm<<(uint(aV)%32))+uint32(_consts[49])))
	jz = int32(uint32(jy)>>(uint(ao)%32)) ^ xe
	xf = int32(*(*uint8)(unsafe.Add(a, uint32(an+3))))
	xg = *(*int32)(unsafe.Add(a, uint32((xf^jz)&bm<<(uint(aV)%32))+uint32(_consts[49])))
	jA = int32(uint32(jz)>>(uint(ao)%32)) ^ xg
	xh = int32(*(*uint8)(unsafe.Add(a, uint32(an+4))))
	xi = *(*int32)(unsafe.Add(a, uint32((xh^jA)&bm<<(uint(aV)%32))+uint32(_consts[49])))
	jB = int32(uint32(jA)>>(uint(ao)%32)) ^ xi
	xj = int32(*(*uint8)(unsafe.Add(a, uint32(an+5))))
	xk = *(*int32)(unsafe.Add(a, uint32((xj^jB)&bm<<(uint(aV)%32))+uint32(_consts[49])))
	jC = int32(uint32(jB)>>(uint(ao)%32)) ^ xk
	xl = int32(*(*uint8)(unsafe.Add(a, uint32(an+6))))
	xm = *(*int32)(unsafe.Add(a, uint32((xl^jC)&bm<<(uint(aV)%32))+uint32(_consts[49])))
	jD = int32(uint32(jC)>>(uint(ao)%32)) ^ xm
	jE = 7
	xn = int32(*(*uint8)(unsafe.Add(a, uint32(an+jE))))
	xo = *(*int32)(unsafe.Add(a, uint32((xn^jD)&bm<<(uint(aV)%32))+uint32(_consts[49])))
	jF = int32(uint32(jD)>>(uint(ao)%32)) ^ xo
	jG = an + ao
	fi = jw - ao
	if uint32(jE) < uint32(fi) {
		an = jG
		jw = fi
		fh = jF
		goto cN
	}
	bn = jG
	bo = fi
	dU = jF
	goto cI
b8:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	xE = int32(*(*uint16)(unsafe.Add(a, uint32(jK)+20)))
	jM = *(*int32)(unsafe.Add(a, uint32(b)+32))
	fp = xE - jM
	jN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(jN) < uint32(bZ+fp) {
		goto cO
	}
	c9 = bZ
	mc = jL
	ec = fp
	md = jM
cP:
	if ec != 0 {
		goto cQ
	}
cR:
	Bm = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fX = Bm + ec
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fX
	Bn = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Bo = *(*int32)(unsafe.Add(a, uint32(Bn)+44))
	if Bo == 0 {
		goto Y
	}
	if uint32(fX) <= uint32(c9) {
		goto Y
	}
	Bp = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Bq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ac = Bq + c9
	b7 = fX - c9
	a1 = 0
	if ac == a1 {
		goto cS
	}
	ed = Bp ^ -1
	if 23 <= uint32(b7) {
		goto cT
	}
	f3 = ac
	ej = b7
	f4 = ed
cU:
	if 8 <= uint32(ej) {
		goto cV
	}
	bz = f3
	bA = ej
	ek = f4
cW:
	if bA == 0 {
		bB = ek
		goto e
	}
	CD = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	CE = *(*int32)(unsafe.Add(a, uint32((CD^ek)&255<<2)+uint32(_consts[49])))
	f7 = CE ^ int32(uint32(ek)>>8)
	if bA == 1 {
		bB = f7
		goto e
	}
	CF = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+1)))
	nb = 2
	CG = *(*int32)(unsafe.Add(a, uint32((CF^f7)&255<<(uint(nb)%32))+uint32(_consts[49])))
	f8 = CG ^ int32(uint32(f7)>>8)
	if bA == nb {
		bB = f8
		goto e
	}
	CH = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+2)))
	CI = *(*int32)(unsafe.Add(a, uint32((CH^f8)&255<<2)+uint32(_consts[49])))
	f9 = CI ^ int32(uint32(f8)>>8)
	if bA == 3 {
		bB = f9
		goto e
	}
	CJ = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+3)))
	CK = *(*int32)(unsafe.Add(a, uint32((CJ^f9)&255<<2)+uint32(_consts[49])))
	ga = CK ^ int32(uint32(f9)>>8)
	if bA == 4 {
		bB = ga
		goto e
	}
	CL = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+4)))
	CM = *(*int32)(unsafe.Add(a, uint32((CL^ga)&255<<2)+uint32(_consts[49])))
	gb = CM ^ int32(uint32(ga)>>8)
	if bA == 5 {
		bB = gb
		goto e
	}
	CN = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+5)))
	CO = *(*int32)(unsafe.Add(a, uint32((CN^gb)&255<<2)+uint32(_consts[49])))
	gc = CO ^ int32(uint32(gb)>>8)
	if bA == 6 {
		bB = gc
		goto e
	}
	CP = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+6)))
	CQ = *(*int32)(unsafe.Add(a, uint32((CP^gc)&255<<2)+uint32(_consts[49])))
	bB = CQ ^ int32(uint32(gc)>>8)
e:
	nc = bB ^ -1
cX:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = nc
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	goto b9
cO:
	dV = jN - bZ
	if dV != 0 {
		goto cY
	}
cZ:
	fq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fq
	xJ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	xK = *(*int32)(unsafe.Add(a, uint32(xJ)+44))
	if xK == 0 {
		goto Z
	}
	if uint32(fq) <= uint32(bZ) {
		goto Z
	}
	xL = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	xM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aa = xM + bZ
	b0 = fq - bZ
	aW = 0
	if aa == aW {
		goto c0
	}
	dW = xL ^ -1
	if 23 <= uint32(b0) {
		goto c1
	}
	fw = aa
	d2 = b0
	fx = dW
c2:
	if 8 <= uint32(d2) {
		goto c3
	}
	br = fw
	bs = d2
	d3 = fx
c4:
	if bs == 0 {
		bt = d3
		goto f
	}
	yZ = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	y0 = *(*int32)(unsafe.Add(a, uint32((yZ^d3)&255<<2)+uint32(_consts[49])))
	fA = y0 ^ int32(uint32(d3)>>8)
	if bs == 1 {
		bt = fA
		goto f
	}
	y1 = int32(*(*uint8)(unsafe.Add(a, uint32(br)+1)))
	kL = 2
	y2 = *(*int32)(unsafe.Add(a, uint32((y1^fA)&255<<(uint(kL)%32))+uint32(_consts[49])))
	fB = y2 ^ int32(uint32(fA)>>8)
	if bs == kL {
		bt = fB
		goto f
	}
	y3 = int32(*(*uint8)(unsafe.Add(a, uint32(br)+2)))
	y4 = *(*int32)(unsafe.Add(a, uint32((y3^fB)&255<<2)+uint32(_consts[49])))
	fC = y4 ^ int32(uint32(fB)>>8)
	if bs == 3 {
		bt = fC
		goto f
	}
	y5 = int32(*(*uint8)(unsafe.Add(a, uint32(br)+3)))
	y6 = *(*int32)(unsafe.Add(a, uint32((y5^fC)&255<<2)+uint32(_consts[49])))
	fD = y6 ^ int32(uint32(fC)>>8)
	if bs == 4 {
		bt = fD
		goto f
	}
	y7 = int32(*(*uint8)(unsafe.Add(a, uint32(br)+4)))
	y8 = *(*int32)(unsafe.Add(a, uint32((y7^fD)&255<<2)+uint32(_consts[49])))
	fE = y8 ^ int32(uint32(fD)>>8)
	if bs == 5 {
		bt = fE
		goto f
	}
	y9 = int32(*(*uint8)(unsafe.Add(a, uint32(br)+5)))
	za = *(*int32)(unsafe.Add(a, uint32((y9^fE)&255<<2)+uint32(_consts[49])))
	fF = za ^ int32(uint32(fE)>>8)
	if bs == 6 {
		bt = fF
		goto f
	}
	zb = int32(*(*uint8)(unsafe.Add(a, uint32(br)+6)))
	zc = *(*int32)(unsafe.Add(a, uint32((zb^fF)&255<<2)+uint32(_consts[49])))
	bt = zc ^ int32(uint32(fF)>>8)
f:
	kM = bt ^ -1
c5:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = kM
Z:
	zd = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = zd + dV
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	kN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[43])))
	if kN == 16 {
		goto c6
	}
	if kN < 8 {
		goto c7
	}
	kS = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = kS + 1
	zi = *(*int32)(unsafe.Add(a, uint32(e)+8))
	zj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[44]))))
	*(*uint8)(unsafe.Add(a, uint32(kS+zi))) = uint8(zj)
	zk = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[48]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+uint32(_consts[44]))) = uint16(zk)
	zl = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[43])))
	kT = zl - 8
c8:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[43]))) = kT
c7:
	kU = *(*int32)(unsafe.Add(a, uint32(e)+20))
	kV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(kU) < uint32(kV) {
		goto c9
	}
	ar = kV
da:
	if ar == 0 {
		goto aa
	}
	if ar != 0 {
		goto db
	}
dc:
	zo = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = zo + ar
	zp = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = zp + ar
	zq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = zq + ar
	zr = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = zr - ar
	kW = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = kW - ar
	if ar != kW {
		goto aa
	}
	zs = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = zs
aa:
	zt = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if zt != 0 {
		goto S
	}
	fG = fp - dV
	kX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(kX) < uint32(fG) {
		goto dd
	}
	mb = fG
de:
	Bi = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Bj = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Bk = *(*int32)(unsafe.Add(a, uint32(Bj)+16))
	c9 = 0
	mc = Bk
	ec = mb
	md = Bi
	goto cP
cY:
	xF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	xG = *(*int32)(unsafe.Add(a, uint32(b)+28))
	xH = *(*int32)(unsafe.Add(a, uint32(xG)+16))
	xI = *(*int32)(unsafe.Add(a, uint32(b)+32))
	base.MemoryCopy(m, xF+bZ, xH+xI, dV)
	goto cZ
c0:
	kM = 0
	goto c5
c1:
	if aa&3 == 0 {
		b1 = aa
		cw = b0
		cx = dW
		goto q
	}
	xN = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	xO = *(*int32)(unsafe.Add(a, uint32((xN^dW)&255<<2)+uint32(_consts[49])))
	fr = xO ^ int32(uint32(dW)>>8)
	jO = 1
	jP = aa + jO
	jQ = b0 - jO
	if jQ == 0 {
		goto ab
	}
	if jP&3 == 0 {
		goto ab
	}
	xP = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+1)))
	fs = 2
	xQ = *(*int32)(unsafe.Add(a, uint32((xP^fr)&255<<(uint(fs)%32))+uint32(_consts[49])))
	ft = xQ ^ int32(uint32(fr)>>8)
	jR = aa + fs
	jS = b0 - fs
	if jS == 0 {
		goto ac
	}
	if jR&3 == 0 {
		goto ac
	}
	xR = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+2)))
	xS = *(*int32)(unsafe.Add(a, uint32((xR^ft)&255<<2)+uint32(_consts[49])))
	fu = xS ^ int32(uint32(ft)>>8)
	jT = 3
	jU = aa + jT
	jV = b0 - jT
	if jV == 0 {
		goto ad
	}
	if jU&3 == 0 {
		goto ad
	}
	xT = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+3)))
	xU = *(*int32)(unsafe.Add(a, uint32((xT^fu)&255<<2)+uint32(_consts[49])))
	jW = 4
	b1 = aa + jW
	cw = b0 - jW
	cx = xU ^ int32(uint32(fu)>>8)
q:
	fv = base.I32_div_u_s(cw, int32(20))
	jX = fv - 1
	if jX == 0 {
		goto df
	}
	jY = cx
	b2 = b1
	jZ = aW
	j0 = aW
	j1 = aW
	j2 = aW
	j3 = jX
dg:
	xV = *(*int32)(unsafe.Add(a, uint32(b2)))
	dX = xV ^ jY
	cY = 22
	R = 1020
	xW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dX)>>(uint(cY)%32))&R)+uint32(_consts[50])))
	cZ = 14
	xX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dX)>>(uint(cZ)%32))&R)+uint32(_consts[51])))
	c0 = 6
	xY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dX)>>(uint(c0)%32))&R)+uint32(_consts[52])))
	c1 = 255
	c2 = 2
	xZ = *(*int32)(unsafe.Add(a, uint32(dX&c1<<(uint(c2)%32))+uint32(_consts[53])))
	j4 = xW ^ (xX ^ (xY ^ xZ))
	x0 = *(*int32)(unsafe.Add(a, uint32(b2+16)))
	dY = x0 ^ j2
	x1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dY)>>(uint(cY)%32))&R)+uint32(_consts[50])))
	x2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dY)>>(uint(cZ)%32))&R)+uint32(_consts[51])))
	x3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dY)>>(uint(c0)%32))&R)+uint32(_consts[52])))
	x4 = *(*int32)(unsafe.Add(a, uint32(dY&c1<<(uint(c2)%32))+uint32(_consts[53])))
	j5 = x1 ^ (x2 ^ (x3 ^ x4))
	x5 = *(*int32)(unsafe.Add(a, uint32(b2+12)))
	dZ = x5 ^ j1
	x6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dZ)>>(uint(cY)%32))&R)+uint32(_consts[50])))
	x7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dZ)>>(uint(cZ)%32))&R)+uint32(_consts[51])))
	x8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dZ)>>(uint(c0)%32))&R)+uint32(_consts[52])))
	x9 = *(*int32)(unsafe.Add(a, uint32(dZ&c1<<(uint(c2)%32))+uint32(_consts[53])))
	j6 = x6 ^ (x7 ^ (x8 ^ x9))
	ya = *(*int32)(unsafe.Add(a, uint32(b2+8)))
	d0 = ya ^ jZ
	yb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d0)>>(uint(cY)%32))&R)+uint32(_consts[50])))
	yc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d0)>>(uint(cZ)%32))&R)+uint32(_consts[51])))
	yd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d0)>>(uint(c0)%32))&R)+uint32(_consts[52])))
	ye = *(*int32)(unsafe.Add(a, uint32(d0&c1<<(uint(c2)%32))+uint32(_consts[53])))
	j7 = yb ^ (yc ^ (yd ^ ye))
	yf = *(*int32)(unsafe.Add(a, uint32(b2+4)))
	d1 = yf ^ j0
	yg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d1)>>(uint(cY)%32))&R)+uint32(_consts[50])))
	yh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d1)>>(uint(cZ)%32))&R)+uint32(_consts[51])))
	yi = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d1)>>(uint(c0)%32))&R)+uint32(_consts[52])))
	yj = *(*int32)(unsafe.Add(a, uint32(d1&c1<<(uint(c2)%32))+uint32(_consts[53])))
	j8 = yg ^ (yh ^ (yi ^ yj))
	j9 = j3 - 1
	if j9 != 0 {
		jY = j4
		b2 = b2 + 20
		jZ = j7
		j0 = j8
		j1 = j6
		j2 = j5
		j3 = j9
		goto dg
	}
	ka = 20
	b3 = b1 + fv*ka - ka
	kb = j4
	kc = j7
	kd = j8
	ke = j6
	kf = j5
dh:
	yk = *(*int32)(unsafe.Add(a, uint32(b3)+16))
	yl = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	ym = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	yn = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	yo = *(*int32)(unsafe.Add(a, uint32(b3)))
	kg = yo ^ kb
	s = 8
	t = 255
	u = 2
	yp = *(*int32)(unsafe.Add(a, uint32(kg&t<<(uint(u)%32))+uint32(_consts[49])))
	kh = int32(uint32(kg)>>(uint(s)%32)) ^ yp
	yq = *(*int32)(unsafe.Add(a, uint32(kh&t<<(uint(u)%32))+uint32(_consts[49])))
	ki = int32(uint32(kh)>>(uint(s)%32)) ^ yq
	yr = *(*int32)(unsafe.Add(a, uint32(ki&t<<(uint(u)%32))+uint32(_consts[49])))
	kj = int32(uint32(ki)>>(uint(s)%32)) ^ yr
	ys = *(*int32)(unsafe.Add(a, uint32(kj&t<<(uint(u)%32))+uint32(_consts[49])))
	kk = yn ^ (ys ^ kd) ^ int32(uint32(kj)>>(uint(s)%32))
	yt = *(*int32)(unsafe.Add(a, uint32(kk&t<<(uint(u)%32))+uint32(_consts[49])))
	kl = int32(uint32(kk)>>(uint(s)%32)) ^ yt
	yu = *(*int32)(unsafe.Add(a, uint32(kl&t<<(uint(u)%32))+uint32(_consts[49])))
	km = int32(uint32(kl)>>(uint(s)%32)) ^ yu
	yv = *(*int32)(unsafe.Add(a, uint32(km&t<<(uint(u)%32))+uint32(_consts[49])))
	kn = int32(uint32(km)>>(uint(s)%32)) ^ yv
	yw = *(*int32)(unsafe.Add(a, uint32(kn&t<<(uint(u)%32))+uint32(_consts[49])))
	ko = ym ^ (yw ^ kc) ^ int32(uint32(kn)>>(uint(s)%32))
	yx = *(*int32)(unsafe.Add(a, uint32(ko&t<<(uint(u)%32))+uint32(_consts[49])))
	kp = int32(uint32(ko)>>(uint(s)%32)) ^ yx
	yy = *(*int32)(unsafe.Add(a, uint32(kp&t<<(uint(u)%32))+uint32(_consts[49])))
	kq = int32(uint32(kp)>>(uint(s)%32)) ^ yy
	yz = *(*int32)(unsafe.Add(a, uint32(kq&t<<(uint(u)%32))+uint32(_consts[49])))
	kr = int32(uint32(kq)>>(uint(s)%32)) ^ yz
	yA = *(*int32)(unsafe.Add(a, uint32(kr&t<<(uint(u)%32))+uint32(_consts[49])))
	ks = yl ^ (yA ^ ke) ^ int32(uint32(kr)>>(uint(s)%32))
	yB = *(*int32)(unsafe.Add(a, uint32(ks&t<<(uint(u)%32))+uint32(_consts[49])))
	kt = int32(uint32(ks)>>(uint(s)%32)) ^ yB
	yC = *(*int32)(unsafe.Add(a, uint32(kt&t<<(uint(u)%32))+uint32(_consts[49])))
	ku = int32(uint32(kt)>>(uint(s)%32)) ^ yC
	yD = *(*int32)(unsafe.Add(a, uint32(ku&t<<(uint(u)%32))+uint32(_consts[49])))
	kv = int32(uint32(ku)>>(uint(s)%32)) ^ yD
	yE = *(*int32)(unsafe.Add(a, uint32(kv&t<<(uint(u)%32))+uint32(_consts[49])))
	kw = yk ^ (yE ^ kf) ^ int32(uint32(kv)>>(uint(s)%32))
	yF = *(*int32)(unsafe.Add(a, uint32(kw&t<<(uint(u)%32))+uint32(_consts[49])))
	kx = int32(uint32(kw)>>(uint(s)%32)) ^ yF
	yG = *(*int32)(unsafe.Add(a, uint32(kx&t<<(uint(u)%32))+uint32(_consts[49])))
	ky = int32(uint32(kx)>>(uint(s)%32)) ^ yG
	yH = *(*int32)(unsafe.Add(a, uint32(ky&t<<(uint(u)%32))+uint32(_consts[49])))
	kz = int32(uint32(ky)>>(uint(s)%32)) ^ yH
	yI = *(*int32)(unsafe.Add(a, uint32(kz&t<<(uint(u)%32))+uint32(_consts[49])))
	fw = b3 + 20
	d2 = cw + fv*-20
	fx = int32(uint32(kz)>>(uint(s)%32)) ^ yI
	goto c2
ab:
	b1 = jP
	cw = jQ
	cx = fr
	goto q
ac:
	b1 = jR
	cw = jS
	cx = ft
	goto q
ad:
	b1 = jU
	cw = jV
	cx = fu
	goto q
df:
	b3 = b1
	kb = cx
	kc = aW
	kd = aW
	ke = aW
	kf = aW
	goto dh
c3:
	ap = fw
	kA = d2
	fy = fx
di:
	yJ = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	bq = 255
	aX = 2
	yK = *(*int32)(unsafe.Add(a, uint32((yJ^fy)&bq<<(uint(aX)%32))+uint32(_consts[49])))
	aq = 8
	kB = yK ^ int32(uint32(fy)>>(uint(aq)%32))
	yL = int32(*(*uint8)(unsafe.Add(a, uint32(ap+1))))
	yM = *(*int32)(unsafe.Add(a, uint32((yL^kB)&bq<<(uint(aX)%32))+uint32(_consts[49])))
	kC = int32(uint32(kB)>>(uint(aq)%32)) ^ yM
	yN = int32(*(*uint8)(unsafe.Add(a, uint32(ap+aX))))
	yO = *(*int32)(unsafe.Add(a, uint32((yN^kC)&bq<<(uint(aX)%32))+uint32(_consts[49])))
	kD = int32(uint32(kC)>>(uint(aq)%32)) ^ yO
	yP = int32(*(*uint8)(unsafe.Add(a, uint32(ap+3))))
	yQ = *(*int32)(unsafe.Add(a, uint32((yP^kD)&bq<<(uint(aX)%32))+uint32(_consts[49])))
	kE = int32(uint32(kD)>>(uint(aq)%32)) ^ yQ
	yR = int32(*(*uint8)(unsafe.Add(a, uint32(ap+4))))
	yS = *(*int32)(unsafe.Add(a, uint32((yR^kE)&bq<<(uint(aX)%32))+uint32(_consts[49])))
	kF = int32(uint32(kE)>>(uint(aq)%32)) ^ yS
	yT = int32(*(*uint8)(unsafe.Add(a, uint32(ap+5))))
	yU = *(*int32)(unsafe.Add(a, uint32((yT^kF)&bq<<(uint(aX)%32))+uint32(_consts[49])))
	kG = int32(uint32(kF)>>(uint(aq)%32)) ^ yU
	yV = int32(*(*uint8)(unsafe.Add(a, uint32(ap+6))))
	yW = *(*int32)(unsafe.Add(a, uint32((yV^kG)&bq<<(uint(aX)%32))+uint32(_consts[49])))
	kH = int32(uint32(kG)>>(uint(aq)%32)) ^ yW
	kI = 7
	yX = int32(*(*uint8)(unsafe.Add(a, uint32(ap+kI))))
	yY = *(*int32)(unsafe.Add(a, uint32((yX^kH)&bq<<(uint(aX)%32))+uint32(_consts[49])))
	kJ = int32(uint32(kH)>>(uint(aq)%32)) ^ yY
	kK = ap + aq
	fz = kA - aq
	if uint32(kI) < uint32(fz) {
		ap = kK
		kA = fz
		fy = kJ
		goto di
	}
	br = kK
	bs = fz
	d3 = kJ
	goto c4
c6:
	kO = *(*int32)(unsafe.Add(a, uint32(e)+20))
	kP = 1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = kO + kP
	ze = *(*int32)(unsafe.Add(a, uint32(e)+8))
	zf = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[44]))))
	*(*uint8)(unsafe.Add(a, uint32(kO+ze))) = uint8(zf)
	kQ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = kQ + kP
	zg = *(*int32)(unsafe.Add(a, uint32(e)+8))
	zh = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[48]))))
	*(*uint8)(unsafe.Add(a, uint32(kQ+zg))) = uint8(zh)
	kR = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+uint32(_consts[44]))) = uint16(kR)
	kT = kR
	goto c8
c9:
	ar = kU
	goto da
db:
	zm = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	zn = *(*int32)(unsafe.Add(a, uint32(e)+16))
	base.MemoryCopy(m, zm, zn, ar)
	goto dc
dd:
	c3 = kX
	kY = fG
dj:
	if c3 != 0 {
		goto dk
	}
dl:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aY
	zy = *(*int32)(unsafe.Add(a, uint32(b)+28))
	zz = *(*int32)(unsafe.Add(a, uint32(zy)+44))
	if zz == 0 {
		goto ae
	}
	if aY == 0 {
		goto ae
	}
	zA = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aZ = 0
	if ab == aZ {
		goto dm
	}
	d4 = zA ^ -1
	if 23 <= uint32(aY) {
		goto dn
	}
	fM = ab
	ea = aY
	fN = d4
do:
	if 8 <= uint32(ea) {
		goto dp
	}
	bv = fM
	bw = ea
	eb = fN
dq:
	if bw == 0 {
		bx = eb
		goto g
	}
	AN = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	AO = *(*int32)(unsafe.Add(a, uint32((AN^eb)&255<<2)+uint32(_consts[49])))
	fQ = AO ^ int32(uint32(eb)>>8)
	if bw == 1 {
		bx = fQ
		goto g
	}
	AP = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+1)))
	lW = 2
	AQ = *(*int32)(unsafe.Add(a, uint32((AP^fQ)&255<<(uint(lW)%32))+uint32(_consts[49])))
	fR = AQ ^ int32(uint32(fQ)>>8)
	if bw == lW {
		bx = fR
		goto g
	}
	AR = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+2)))
	AS = *(*int32)(unsafe.Add(a, uint32((AR^fR)&255<<2)+uint32(_consts[49])))
	fS = AS ^ int32(uint32(fR)>>8)
	if bw == 3 {
		bx = fS
		goto g
	}
	AT = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+3)))
	AU = *(*int32)(unsafe.Add(a, uint32((AT^fS)&255<<2)+uint32(_consts[49])))
	fT = AU ^ int32(uint32(fS)>>8)
	if bw == 4 {
		bx = fT
		goto g
	}
	AV = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+4)))
	AW = *(*int32)(unsafe.Add(a, uint32((AV^fT)&255<<2)+uint32(_consts[49])))
	fU = AW ^ int32(uint32(fT)>>8)
	if bw == 5 {
		bx = fU
		goto g
	}
	AX = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+5)))
	AY = *(*int32)(unsafe.Add(a, uint32((AX^fU)&255<<2)+uint32(_consts[49])))
	fV = AY ^ int32(uint32(fU)>>8)
	if bw == 6 {
		bx = fV
		goto g
	}
	AZ = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+6)))
	A0 = *(*int32)(unsafe.Add(a, uint32((AZ^fV)&255<<2)+uint32(_consts[49])))
	bx = A0 ^ int32(uint32(fV)>>8)
g:
	lX = bx ^ -1
dr:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = lX
ae:
	A1 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A1 + c3
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	lY = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[43])))
	if lY == 16 {
		goto ds
	}
	if lY < 8 {
		goto dt
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = l5 + 1
	A6 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	A7 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[44]))))
	*(*uint8)(unsafe.Add(a, uint32(l5+A6))) = uint8(A7)
	A8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[48]))))
	*(*uint16)(unsafe.Add(a, uint32(f)+uint32(_consts[44]))) = uint16(A8)
	A9 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[43])))
	l6 = A9 - 8
du:
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[43]))) = l6
dt:
	l7 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	l8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(l7) < uint32(l8) {
		goto dv
	}
	au = l8
dw:
	if au == 0 {
		goto af
	}
	if au != 0 {
		goto dx
	}
dy:
	Bc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = Bc + au
	Bd = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = Bd + au
	Be = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Be + au
	Bf = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = Bf - au
	l9 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = l9 - au
	if au != l9 {
		goto af
	}
	Bg = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = Bg
af:
	Bh = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if Bh != 0 {
		goto S
	}
	fW = kY - c3
	ma = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(ma) < uint32(fW) {
		c3 = ma
		kY = fW
		goto dj
	}
	mb = fW
	goto de
dk:
	zu = *(*int32)(unsafe.Add(a, uint32(b)+8))
	zv = *(*int32)(unsafe.Add(a, uint32(b)+28))
	zw = *(*int32)(unsafe.Add(a, uint32(zv)+16))
	zx = *(*int32)(unsafe.Add(a, uint32(b)+32))
	base.MemoryCopy(m, zu, zw+zx, c3)
	goto dl
dm:
	lX = 0
	goto dr
dn:
	if ab&3 == 0 {
		b4 = ab
		cy = aY
		cz = d4
		goto r
	}
	zB = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	zC = *(*int32)(unsafe.Add(a, uint32((zB^d4)&255<<2)+uint32(_consts[49])))
	fH = zC ^ int32(uint32(d4)>>8)
	kZ = 1
	k0 = ab + kZ
	k1 = aY - kZ
	if k1 == 0 {
		goto ag
	}
	if k0&3 == 0 {
		goto ag
	}
	zD = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+1)))
	fI = 2
	zE = *(*int32)(unsafe.Add(a, uint32((zD^fH)&255<<(uint(fI)%32))+uint32(_consts[49])))
	fJ = zE ^ int32(uint32(fH)>>8)
	k2 = ab + fI
	k3 = aY - fI
	if k3 == 0 {
		goto ah
	}
	if k2&3 == 0 {
		goto ah
	}
	zF = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+2)))
	zG = *(*int32)(unsafe.Add(a, uint32((zF^fJ)&255<<2)+uint32(_consts[49])))
	fK = zG ^ int32(uint32(fJ)>>8)
	k4 = 3
	k5 = ab + k4
	k6 = aY - k4
	if k6 == 0 {
		goto ai
	}
	if k5&3 == 0 {
		goto ai
	}
	zH = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+3)))
	zI = *(*int32)(unsafe.Add(a, uint32((zH^fK)&255<<2)+uint32(_consts[49])))
	k7 = 4
	b4 = ab + k7
	cy = aY - k7
	cz = zI ^ int32(uint32(fK)>>8)
r:
	fL = base.I32_div_u_s(cy, int32(20))
	k8 = fL - 1
	if k8 == 0 {
		goto dz
	}
	k9 = cz
	b5 = b4
	la = aZ
	lb = aZ
	lc = aZ
	ld = aZ
	le = k8
dA:
	zJ = *(*int32)(unsafe.Add(a, uint32(b5)))
	d5 = zJ ^ k9
	c4 = 22
	S = 1020
	zK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d5)>>(uint(c4)%32))&S)+uint32(_consts[50])))
	c5 = 14
	zL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d5)>>(uint(c5)%32))&S)+uint32(_consts[51])))
	c6 = 6
	zM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d5)>>(uint(c6)%32))&S)+uint32(_consts[52])))
	c7 = 255
	c8 = 2
	zN = *(*int32)(unsafe.Add(a, uint32(d5&c7<<(uint(c8)%32))+uint32(_consts[53])))
	lf = zK ^ (zL ^ (zM ^ zN))
	zO = *(*int32)(unsafe.Add(a, uint32(b5+16)))
	d6 = zO ^ ld
	zP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d6)>>(uint(c4)%32))&S)+uint32(_consts[50])))
	zQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d6)>>(uint(c5)%32))&S)+uint32(_consts[51])))
	zR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d6)>>(uint(c6)%32))&S)+uint32(_consts[52])))
	zS = *(*int32)(unsafe.Add(a, uint32(d6&c7<<(uint(c8)%32))+uint32(_consts[53])))
	lg = zP ^ (zQ ^ (zR ^ zS))
	zT = *(*int32)(unsafe.Add(a, uint32(b5+12)))
	d7 = zT ^ lc
	zU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d7)>>(uint(c4)%32))&S)+uint32(_consts[50])))
	zV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d7)>>(uint(c5)%32))&S)+uint32(_consts[51])))
	zW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d7)>>(uint(c6)%32))&S)+uint32(_consts[52])))
	zX = *(*int32)(unsafe.Add(a, uint32(d7&c7<<(uint(c8)%32))+uint32(_consts[53])))
	lh = zU ^ (zV ^ (zW ^ zX))
	zY = *(*int32)(unsafe.Add(a, uint32(b5+8)))
	d8 = zY ^ la
	zZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d8)>>(uint(c4)%32))&S)+uint32(_consts[50])))
	z0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d8)>>(uint(c5)%32))&S)+uint32(_consts[51])))
	z1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d8)>>(uint(c6)%32))&S)+uint32(_consts[52])))
	z2 = *(*int32)(unsafe.Add(a, uint32(d8&c7<<(uint(c8)%32))+uint32(_consts[53])))
	li = zZ ^ (z0 ^ (z1 ^ z2))
	z3 = *(*int32)(unsafe.Add(a, uint32(b5+4)))
	d9 = z3 ^ lb
	z4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d9)>>(uint(c4)%32))&S)+uint32(_consts[50])))
	z5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d9)>>(uint(c5)%32))&S)+uint32(_consts[51])))
	z6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d9)>>(uint(c6)%32))&S)+uint32(_consts[52])))
	z7 = *(*int32)(unsafe.Add(a, uint32(d9&c7<<(uint(c8)%32))+uint32(_consts[53])))
	lj = z4 ^ (z5 ^ (z6 ^ z7))
	lk = le - 1
	if lk != 0 {
		k9 = lf
		b5 = b5 + 20
		la = li
		lb = lj
		lc = lh
		ld = lg
		le = lk
		goto dA
	}
	ll = 20
	b6 = b4 + fL*ll - ll
	lm = lf
	ln = li
	lo = lj
	lp = lh
	lq = lg
dB:
	z8 = *(*int32)(unsafe.Add(a, uint32(b6)+16))
	z9 = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	Aa = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	Ab = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	Ac = *(*int32)(unsafe.Add(a, uint32(b6)))
	lr = Ac ^ lm
	v = 8
	w = 255
	x = 2
	Ad = *(*int32)(unsafe.Add(a, uint32(lr&w<<(uint(x)%32))+uint32(_consts[49])))
	ls = int32(uint32(lr)>>(uint(v)%32)) ^ Ad
	Ae = *(*int32)(unsafe.Add(a, uint32(ls&w<<(uint(x)%32))+uint32(_consts[49])))
	lt = int32(uint32(ls)>>(uint(v)%32)) ^ Ae
	Af = *(*int32)(unsafe.Add(a, uint32(lt&w<<(uint(x)%32))+uint32(_consts[49])))
	lu = int32(uint32(lt)>>(uint(v)%32)) ^ Af
	Ag = *(*int32)(unsafe.Add(a, uint32(lu&w<<(uint(x)%32))+uint32(_consts[49])))
	lv = Ab ^ (Ag ^ lo) ^ int32(uint32(lu)>>(uint(v)%32))
	Ah = *(*int32)(unsafe.Add(a, uint32(lv&w<<(uint(x)%32))+uint32(_consts[49])))
	lw = int32(uint32(lv)>>(uint(v)%32)) ^ Ah
	Ai = *(*int32)(unsafe.Add(a, uint32(lw&w<<(uint(x)%32))+uint32(_consts[49])))
	lx = int32(uint32(lw)>>(uint(v)%32)) ^ Ai
	Aj = *(*int32)(unsafe.Add(a, uint32(lx&w<<(uint(x)%32))+uint32(_consts[49])))
	ly = int32(uint32(lx)>>(uint(v)%32)) ^ Aj
	Ak = *(*int32)(unsafe.Add(a, uint32(ly&w<<(uint(x)%32))+uint32(_consts[49])))
	lz = Aa ^ (Ak ^ ln) ^ int32(uint32(ly)>>(uint(v)%32))
	Al = *(*int32)(unsafe.Add(a, uint32(lz&w<<(uint(x)%32))+uint32(_consts[49])))
	lA = int32(uint32(lz)>>(uint(v)%32)) ^ Al
	Am = *(*int32)(unsafe.Add(a, uint32(lA&w<<(uint(x)%32))+uint32(_consts[49])))
	lB = int32(uint32(lA)>>(uint(v)%32)) ^ Am
	An = *(*int32)(unsafe.Add(a, uint32(lB&w<<(uint(x)%32))+uint32(_consts[49])))
	lC = int32(uint32(lB)>>(uint(v)%32)) ^ An
	Ao = *(*int32)(unsafe.Add(a, uint32(lC&w<<(uint(x)%32))+uint32(_consts[49])))
	lD = z9 ^ (Ao ^ lp) ^ int32(uint32(lC)>>(uint(v)%32))
	Ap = *(*int32)(unsafe.Add(a, uint32(lD&w<<(uint(x)%32))+uint32(_consts[49])))
	lE = int32(uint32(lD)>>(uint(v)%32)) ^ Ap
	Aq = *(*int32)(unsafe.Add(a, uint32(lE&w<<(uint(x)%32))+uint32(_consts[49])))
	lF = int32(uint32(lE)>>(uint(v)%32)) ^ Aq
	Ar = *(*int32)(unsafe.Add(a, uint32(lF&w<<(uint(x)%32))+uint32(_consts[49])))
	lG = int32(uint32(lF)>>(uint(v)%32)) ^ Ar
	As = *(*int32)(unsafe.Add(a, uint32(lG&w<<(uint(x)%32))+uint32(_consts[49])))
	lH = z8 ^ (As ^ lq) ^ int32(uint32(lG)>>(uint(v)%32))
	At = *(*int32)(unsafe.Add(a, uint32(lH&w<<(uint(x)%32))+uint32(_consts[49])))
	lI = int32(uint32(lH)>>(uint(v)%32)) ^ At
	Au = *(*int32)(unsafe.Add(a, uint32(lI&w<<(uint(x)%32))+uint32(_consts[49])))
	lJ = int32(uint32(lI)>>(uint(v)%32)) ^ Au
	Av = *(*int32)(unsafe.Add(a, uint32(lJ&w<<(uint(x)%32))+uint32(_consts[49])))
	lK = int32(uint32(lJ)>>(uint(v)%32)) ^ Av
	Aw = *(*int32)(unsafe.Add(a, uint32(lK&w<<(uint(x)%32))+uint32(_consts[49])))
	fM = b6 + 20
	ea = cy + fL*-20
	fN = int32(uint32(lK)>>(uint(v)%32)) ^ Aw
	goto do
ag:
	b4 = k0
	cy = k1
	cz = fH
	goto r
ah:
	b4 = k2
	cy = k3
	cz = fJ
	goto r
ai:
	b4 = k5
	cy = k6
	cz = fK
	goto r
dz:
	b6 = b4
	lm = cz
	ln = aZ
	lo = aZ
	lp = aZ
	lq = aZ
	goto dB
dp:
	as = fM
	lL = ea
	fO = fN
dC:
	Ax = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	bu = 255
	a0 = 2
	Ay = *(*int32)(unsafe.Add(a, uint32((Ax^fO)&bu<<(uint(a0)%32))+uint32(_consts[49])))
	at = 8
	lM = Ay ^ int32(uint32(fO)>>(uint(at)%32))
	Az = int32(*(*uint8)(unsafe.Add(a, uint32(as+1))))
	AA = *(*int32)(unsafe.Add(a, uint32((Az^lM)&bu<<(uint(a0)%32))+uint32(_consts[49])))
	lN = int32(uint32(lM)>>(uint(at)%32)) ^ AA
	AB = int32(*(*uint8)(unsafe.Add(a, uint32(as+a0))))
	AC = *(*int32)(unsafe.Add(a, uint32((AB^lN)&bu<<(uint(a0)%32))+uint32(_consts[49])))
	lO = int32(uint32(lN)>>(uint(at)%32)) ^ AC
	AD = int32(*(*uint8)(unsafe.Add(a, uint32(as+3))))
	AE = *(*int32)(unsafe.Add(a, uint32((AD^lO)&bu<<(uint(a0)%32))+uint32(_consts[49])))
	lP = int32(uint32(lO)>>(uint(at)%32)) ^ AE
	AF = int32(*(*uint8)(unsafe.Add(a, uint32(as+4))))
	AG = *(*int32)(unsafe.Add(a, uint32((AF^lP)&bu<<(uint(a0)%32))+uint32(_consts[49])))
	lQ = int32(uint32(lP)>>(uint(at)%32)) ^ AG
	AH = int32(*(*uint8)(unsafe.Add(a, uint32(as+5))))
	AI = *(*int32)(unsafe.Add(a, uint32((AH^lQ)&bu<<(uint(a0)%32))+uint32(_consts[49])))
	lR = int32(uint32(lQ)>>(uint(at)%32)) ^ AI
	AJ = int32(*(*uint8)(unsafe.Add(a, uint32(as+6))))
	AK = *(*int32)(unsafe.Add(a, uint32((AJ^lR)&bu<<(uint(a0)%32))+uint32(_consts[49])))
	lS = int32(uint32(lR)>>(uint(at)%32)) ^ AK
	lT = 7
	AL = int32(*(*uint8)(unsafe.Add(a, uint32(as+lT))))
	AM = *(*int32)(unsafe.Add(a, uint32((AL^lS)&bu<<(uint(a0)%32))+uint32(_consts[49])))
	lU = int32(uint32(lS)>>(uint(at)%32)) ^ AM
	lV = as + at
	fP = lL - at
	if uint32(lT) < uint32(fP) {
		as = lV
		lL = fP
		fO = lU
		goto dC
	}
	bv = lV
	bw = fP
	eb = lU
	goto dq
ds:
	lZ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	l2 = 1
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = lZ + l2
	A2 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	A3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[44]))))
	*(*uint8)(unsafe.Add(a, uint32(lZ+A2))) = uint8(A3)
	l3 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = l3 + l2
	A4 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	A5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[48]))))
	*(*uint8)(unsafe.Add(a, uint32(l3+A4))) = uint8(A5)
	l4 = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+uint32(_consts[44]))) = uint16(l4)
	l6 = l4
	goto du
dv:
	au = l7
	goto dw
dx:
	Ba = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Bb = *(*int32)(unsafe.Add(a, uint32(f)+16))
	base.MemoryCopy(m, Ba, Bb, au)
	goto dy
cQ:
	Bl = *(*int32)(unsafe.Add(a, uint32(b)+8))
	base.MemoryCopy(m, Bl+c9, mc+md, ec)
	goto cR
cS:
	nc = 0
	goto cX
cT:
	if ac&3 == 0 {
		b8 = ac
		cA = b7
		cB = ed
		goto s
	}
	Br = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	Bs = *(*int32)(unsafe.Add(a, uint32((Br^ed)&255<<2)+uint32(_consts[49])))
	fY = Bs ^ int32(uint32(ed)>>8)
	me = 1
	mf = ac + me
	mg = b7 - me
	if mg == 0 {
		goto aj
	}
	if mf&3 == 0 {
		goto aj
	}
	Bt = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+1)))
	fZ = 2
	Bu = *(*int32)(unsafe.Add(a, uint32((Bt^fY)&255<<(uint(fZ)%32))+uint32(_consts[49])))
	f0 = Bu ^ int32(uint32(fY)>>8)
	mh = ac + fZ
	mi = b7 - fZ
	if mi == 0 {
		goto ak
	}
	if mh&3 == 0 {
		goto ak
	}
	Bv = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+2)))
	Bw = *(*int32)(unsafe.Add(a, uint32((Bv^f0)&255<<2)+uint32(_consts[49])))
	f1 = Bw ^ int32(uint32(f0)>>8)
	mj = 3
	mk = ac + mj
	ml = b7 - mj
	if ml == 0 {
		goto al
	}
	if mk&3 == 0 {
		goto al
	}
	Bx = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+3)))
	By = *(*int32)(unsafe.Add(a, uint32((Bx^f1)&255<<2)+uint32(_consts[49])))
	mm = 4
	b8 = ac + mm
	cA = b7 - mm
	cB = By ^ int32(uint32(f1)>>8)
s:
	f2 = base.I32_div_u_s(cA, int32(20))
	mn = f2 - 1
	if mn == 0 {
		goto dD
	}
	mo = cB
	b9 = b8
	mp = a1
	mq = a1
	mr = a1
	ms = a1
	mt = mn
dE:
	Bz = *(*int32)(unsafe.Add(a, uint32(b9)))
	ee = Bz ^ mo
	da = 22
	T = 1020
	BA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ee)>>(uint(da)%32))&T)+uint32(_consts[50])))
	db = 14
	BB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ee)>>(uint(db)%32))&T)+uint32(_consts[51])))
	dc = 6
	BC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ee)>>(uint(dc)%32))&T)+uint32(_consts[52])))
	dd = 255
	de = 2
	BD = *(*int32)(unsafe.Add(a, uint32(ee&dd<<(uint(de)%32))+uint32(_consts[53])))
	mu = BA ^ (BB ^ (BC ^ BD))
	BE = *(*int32)(unsafe.Add(a, uint32(b9+16)))
	ef = BE ^ ms
	BF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ef)>>(uint(da)%32))&T)+uint32(_consts[50])))
	BG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ef)>>(uint(db)%32))&T)+uint32(_consts[51])))
	BH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ef)>>(uint(dc)%32))&T)+uint32(_consts[52])))
	BI = *(*int32)(unsafe.Add(a, uint32(ef&dd<<(uint(de)%32))+uint32(_consts[53])))
	mv = BF ^ (BG ^ (BH ^ BI))
	BJ = *(*int32)(unsafe.Add(a, uint32(b9+12)))
	eg = BJ ^ mr
	BK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eg)>>(uint(da)%32))&T)+uint32(_consts[50])))
	BL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eg)>>(uint(db)%32))&T)+uint32(_consts[51])))
	BM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eg)>>(uint(dc)%32))&T)+uint32(_consts[52])))
	BN = *(*int32)(unsafe.Add(a, uint32(eg&dd<<(uint(de)%32))+uint32(_consts[53])))
	mw = BK ^ (BL ^ (BM ^ BN))
	BO = *(*int32)(unsafe.Add(a, uint32(b9+8)))
	eh = BO ^ mp
	BP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eh)>>(uint(da)%32))&T)+uint32(_consts[50])))
	BQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eh)>>(uint(db)%32))&T)+uint32(_consts[51])))
	BR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eh)>>(uint(dc)%32))&T)+uint32(_consts[52])))
	BS = *(*int32)(unsafe.Add(a, uint32(eh&dd<<(uint(de)%32))+uint32(_consts[53])))
	mx = BP ^ (BQ ^ (BR ^ BS))
	BT = *(*int32)(unsafe.Add(a, uint32(b9+4)))
	ei = BT ^ mq
	BU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ei)>>(uint(da)%32))&T)+uint32(_consts[50])))
	BV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ei)>>(uint(db)%32))&T)+uint32(_consts[51])))
	BW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ei)>>(uint(dc)%32))&T)+uint32(_consts[52])))
	BX = *(*int32)(unsafe.Add(a, uint32(ei&dd<<(uint(de)%32))+uint32(_consts[53])))
	my = BU ^ (BV ^ (BW ^ BX))
	mz = mt - 1
	if mz != 0 {
		mo = mu
		b9 = b9 + 20
		mp = mx
		mq = my
		mr = mw
		ms = mv
		mt = mz
		goto dE
	}
	mA = 20
	ca = b8 + f2*mA - mA
	mB = mu
	mC = mx
	mD = my
	mE = mw
	mF = mv
dF:
	BY = *(*int32)(unsafe.Add(a, uint32(ca)+16))
	BZ = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	B0 = *(*int32)(unsafe.Add(a, uint32(ca)+8))
	B1 = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	B2 = *(*int32)(unsafe.Add(a, uint32(ca)))
	mG = B2 ^ mB
	y = 8
	z = 255
	A = 2
	B3 = *(*int32)(unsafe.Add(a, uint32(mG&z<<(uint(A)%32))+uint32(_consts[49])))
	mH = int32(uint32(mG)>>(uint(y)%32)) ^ B3
	B4 = *(*int32)(unsafe.Add(a, uint32(mH&z<<(uint(A)%32))+uint32(_consts[49])))
	mI = int32(uint32(mH)>>(uint(y)%32)) ^ B4
	B5 = *(*int32)(unsafe.Add(a, uint32(mI&z<<(uint(A)%32))+uint32(_consts[49])))
	mJ = int32(uint32(mI)>>(uint(y)%32)) ^ B5
	B6 = *(*int32)(unsafe.Add(a, uint32(mJ&z<<(uint(A)%32))+uint32(_consts[49])))
	mK = B1 ^ (B6 ^ mD) ^ int32(uint32(mJ)>>(uint(y)%32))
	B7 = *(*int32)(unsafe.Add(a, uint32(mK&z<<(uint(A)%32))+uint32(_consts[49])))
	mL = int32(uint32(mK)>>(uint(y)%32)) ^ B7
	B8 = *(*int32)(unsafe.Add(a, uint32(mL&z<<(uint(A)%32))+uint32(_consts[49])))
	mM = int32(uint32(mL)>>(uint(y)%32)) ^ B8
	B9 = *(*int32)(unsafe.Add(a, uint32(mM&z<<(uint(A)%32))+uint32(_consts[49])))
	mN = int32(uint32(mM)>>(uint(y)%32)) ^ B9
	Ca = *(*int32)(unsafe.Add(a, uint32(mN&z<<(uint(A)%32))+uint32(_consts[49])))
	mO = B0 ^ (Ca ^ mC) ^ int32(uint32(mN)>>(uint(y)%32))
	Cb = *(*int32)(unsafe.Add(a, uint32(mO&z<<(uint(A)%32))+uint32(_consts[49])))
	mP = int32(uint32(mO)>>(uint(y)%32)) ^ Cb
	Cc = *(*int32)(unsafe.Add(a, uint32(mP&z<<(uint(A)%32))+uint32(_consts[49])))
	mQ = int32(uint32(mP)>>(uint(y)%32)) ^ Cc
	Cd = *(*int32)(unsafe.Add(a, uint32(mQ&z<<(uint(A)%32))+uint32(_consts[49])))
	mR = int32(uint32(mQ)>>(uint(y)%32)) ^ Cd
	Ce = *(*int32)(unsafe.Add(a, uint32(mR&z<<(uint(A)%32))+uint32(_consts[49])))
	mS = BZ ^ (Ce ^ mE) ^ int32(uint32(mR)>>(uint(y)%32))
	Cf = *(*int32)(unsafe.Add(a, uint32(mS&z<<(uint(A)%32))+uint32(_consts[49])))
	mT = int32(uint32(mS)>>(uint(y)%32)) ^ Cf
	Cg = *(*int32)(unsafe.Add(a, uint32(mT&z<<(uint(A)%32))+uint32(_consts[49])))
	mU = int32(uint32(mT)>>(uint(y)%32)) ^ Cg
	Ch = *(*int32)(unsafe.Add(a, uint32(mU&z<<(uint(A)%32))+uint32(_consts[49])))
	mV = int32(uint32(mU)>>(uint(y)%32)) ^ Ch
	Ci = *(*int32)(unsafe.Add(a, uint32(mV&z<<(uint(A)%32))+uint32(_consts[49])))
	mW = BY ^ (Ci ^ mF) ^ int32(uint32(mV)>>(uint(y)%32))
	Cj = *(*int32)(unsafe.Add(a, uint32(mW&z<<(uint(A)%32))+uint32(_consts[49])))
	mX = int32(uint32(mW)>>(uint(y)%32)) ^ Cj
	Ck = *(*int32)(unsafe.Add(a, uint32(mX&z<<(uint(A)%32))+uint32(_consts[49])))
	mY = int32(uint32(mX)>>(uint(y)%32)) ^ Ck
	Cl = *(*int32)(unsafe.Add(a, uint32(mY&z<<(uint(A)%32))+uint32(_consts[49])))
	mZ = int32(uint32(mY)>>(uint(y)%32)) ^ Cl
	Cm = *(*int32)(unsafe.Add(a, uint32(mZ&z<<(uint(A)%32))+uint32(_consts[49])))
	f3 = ca + 20
	ej = cA + f2*-20
	f4 = int32(uint32(mZ)>>(uint(y)%32)) ^ Cm
	goto cU
aj:
	b8 = mf
	cA = mg
	cB = fY
	goto s
ak:
	b8 = mh
	cA = mi
	cB = f0
	goto s
al:
	b8 = mk
	cA = ml
	cB = f1
	goto s
dD:
	ca = b8
	mB = cB
	mC = a1
	mD = a1
	mE = a1
	mF = a1
	goto dF
cV:
	av = f3
	m0 = ej
	f5 = f4
dG:
	Cn = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	by = 255
	a2 = 2
	Co = *(*int32)(unsafe.Add(a, uint32((Cn^f5)&by<<(uint(a2)%32))+uint32(_consts[49])))
	aw = 8
	m1 = Co ^ int32(uint32(f5)>>(uint(aw)%32))
	Cp = int32(*(*uint8)(unsafe.Add(a, uint32(av+1))))
	Cq = *(*int32)(unsafe.Add(a, uint32((Cp^m1)&by<<(uint(a2)%32))+uint32(_consts[49])))
	m2 = int32(uint32(m1)>>(uint(aw)%32)) ^ Cq
	Cr = int32(*(*uint8)(unsafe.Add(a, uint32(av+a2))))
	Cs = *(*int32)(unsafe.Add(a, uint32((Cr^m2)&by<<(uint(a2)%32))+uint32(_consts[49])))
	m3 = int32(uint32(m2)>>(uint(aw)%32)) ^ Cs
	Ct = int32(*(*uint8)(unsafe.Add(a, uint32(av+3))))
	Cu = *(*int32)(unsafe.Add(a, uint32((Ct^m3)&by<<(uint(a2)%32))+uint32(_consts[49])))
	m4 = int32(uint32(m3)>>(uint(aw)%32)) ^ Cu
	Cv = int32(*(*uint8)(unsafe.Add(a, uint32(av+4))))
	Cw = *(*int32)(unsafe.Add(a, uint32((Cv^m4)&by<<(uint(a2)%32))+uint32(_consts[49])))
	m5 = int32(uint32(m4)>>(uint(aw)%32)) ^ Cw
	Cx = int32(*(*uint8)(unsafe.Add(a, uint32(av+5))))
	Cy = *(*int32)(unsafe.Add(a, uint32((Cx^m5)&by<<(uint(a2)%32))+uint32(_consts[49])))
	m6 = int32(uint32(m5)>>(uint(aw)%32)) ^ Cy
	Cz = int32(*(*uint8)(unsafe.Add(a, uint32(av+6))))
	CA = *(*int32)(unsafe.Add(a, uint32((Cz^m6)&by<<(uint(a2)%32))+uint32(_consts[49])))
	m7 = int32(uint32(m6)>>(uint(aw)%32)) ^ CA
	m8 = 7
	CB = int32(*(*uint8)(unsafe.Add(a, uint32(av+m8))))
	CC = *(*int32)(unsafe.Add(a, uint32((CB^m7)&by<<(uint(a2)%32))+uint32(_consts[49])))
	m9 = int32(uint32(m7)>>(uint(aw)%32)) ^ CC
	na = av + aw
	f6 = m0 - aw
	if uint32(m8) < uint32(f6) {
		av = na
		m0 = f6
		f5 = m9
		goto dG
	}
	bz = na
	bA = f6
	ek = m9
	goto cW
b6:
	CT = *(*int32)(unsafe.Add(a, uint32(b)+20))
	df = CT
dH:
	nd = *(*int32)(unsafe.Add(a, uint32(b)+28))
	el = *(*int32)(unsafe.Add(a, uint32(b)+20))
	CU = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if el == CU {
		goto dI
	}
	gt = el
	oo = nd
	dl = df
dJ:
	op = *(*int32)(unsafe.Add(a, uint32(b)+32))
	oq = 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = op + oq
	EF = *(*int32)(unsafe.Add(a, uint32(oo)+28))
	or = int32(*(*uint8)(unsafe.Add(a, uint32(op+EF))))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gt + oq
	EG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*uint8)(unsafe.Add(a, uint32(EG+gt))) = uint8(or)
	if or != 0 {
		df = dl
		goto dH
	}
	EH = *(*int32)(unsafe.Add(a, uint32(b)+28))
	EI = *(*int32)(unsafe.Add(a, uint32(EH)+44))
	if EI == 0 {
		goto am
	}
	os = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(os) <= uint32(dl) {
		goto am
	}
	EJ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	EK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ae = EK + dl
	cf = os - dl
	a5 = 0
	if ae == a5 {
		goto dK
	}
	eu = EJ ^ -1
	if 23 <= uint32(cf) {
		goto dL
	}
	gz = ae
	eA = cf
	gA = eu
dM:
	if 8 <= uint32(eA) {
		goto dN
	}
	bH = gz
	bI = eA
	eB = gA
dO:
	if bI == 0 {
		bJ = eB
		goto h
	}
	FX = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	FY = *(*int32)(unsafe.Add(a, uint32((FX^eB)&255<<2)+uint32(_consts[49])))
	gD = FY ^ int32(uint32(eB)>>8)
	if bI == 1 {
		bJ = gD
		goto h
	}
	FZ = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+1)))
	pq = 2
	F0 = *(*int32)(unsafe.Add(a, uint32((FZ^gD)&255<<(uint(pq)%32))+uint32(_consts[49])))
	gE = F0 ^ int32(uint32(gD)>>8)
	if bI == pq {
		bJ = gE
		goto h
	}
	F1 = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+2)))
	F2 = *(*int32)(unsafe.Add(a, uint32((F1^gE)&255<<2)+uint32(_consts[49])))
	gF = F2 ^ int32(uint32(gE)>>8)
	if bI == 3 {
		bJ = gF
		goto h
	}
	F3 = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+3)))
	F4 = *(*int32)(unsafe.Add(a, uint32((F3^gF)&255<<2)+uint32(_consts[49])))
	gG = F4 ^ int32(uint32(gF)>>8)
	if bI == 4 {
		bJ = gG
		goto h
	}
	F5 = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+4)))
	F6 = *(*int32)(unsafe.Add(a, uint32((F5^gG)&255<<2)+uint32(_consts[49])))
	gH = F6 ^ int32(uint32(gG)>>8)
	if bI == 5 {
		bJ = gH
		goto h
	}
	F7 = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+5)))
	F8 = *(*int32)(unsafe.Add(a, uint32((F7^gH)&255<<2)+uint32(_consts[49])))
	gI = F8 ^ int32(uint32(gH)>>8)
	if bI == 6 {
		bJ = gI
		goto h
	}
	F9 = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+6)))
	Ga = *(*int32)(unsafe.Add(a, uint32((F9^gI)&255<<2)+uint32(_consts[49])))
	bJ = Ga ^ int32(uint32(gI)>>8)
h:
	pr = bJ ^ -1
dP:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = pr
am:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	goto b7
dI:
	CV = *(*int32)(unsafe.Add(a, uint32(nd)+44))
	if CV == 0 {
		goto an
	}
	if uint32(el) <= uint32(df) {
		goto an
	}
	CW = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	CX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ad = CX + df
	cb = el - df
	a3 = 0
	if ad == a3 {
		goto dQ
	}
	em = CW ^ -1
	if 23 <= uint32(cb) {
		goto dR
	}
	gi = ad
	es = cb
	gj = em
dS:
	if 8 <= uint32(es) {
		goto dT
	}
	bD = gi
	bE = es
	et = gj
dU:
	if bE == 0 {
		bF = et
		goto i
	}
	Ea = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	Eb = *(*int32)(unsafe.Add(a, uint32((Ea^et)&255<<2)+uint32(_consts[49])))
	gm = Eb ^ int32(uint32(et)>>8)
	if bE == 1 {
		bF = gm
		goto i
	}
	Ec = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+1)))
	ob = 2
	Ed = *(*int32)(unsafe.Add(a, uint32((Ec^gm)&255<<(uint(ob)%32))+uint32(_consts[49])))
	gn = Ed ^ int32(uint32(gm)>>8)
	if bE == ob {
		bF = gn
		goto i
	}
	Ee = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+2)))
	Ef = *(*int32)(unsafe.Add(a, uint32((Ee^gn)&255<<2)+uint32(_consts[49])))
	gp = Ef ^ int32(uint32(gn)>>8)
	if bE == 3 {
		bF = gp
		goto i
	}
	Eg = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+3)))
	Eh = *(*int32)(unsafe.Add(a, uint32((Eg^gp)&255<<2)+uint32(_consts[49])))
	gq = Eh ^ int32(uint32(gp)>>8)
	if bE == 4 {
		bF = gq
		goto i
	}
	Ei = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+4)))
	Ej = *(*int32)(unsafe.Add(a, uint32((Ei^gq)&255<<2)+uint32(_consts[49])))
	gr = Ej ^ int32(uint32(gq)>>8)
	if bE == 5 {
		bF = gr
		goto i
	}
	Ek = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+5)))
	El = *(*int32)(unsafe.Add(a, uint32((Ek^gr)&255<<2)+uint32(_consts[49])))
	gs = El ^ int32(uint32(gr)>>8)
	if bE == 6 {
		bF = gs
		goto i
	}
	Em = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+6)))
	En = *(*int32)(unsafe.Add(a, uint32((Em^gs)&255<<2)+uint32(_consts[49])))
	bF = En ^ int32(uint32(gs)>>8)
i:
	oc = bF ^ -1
dV:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = oc
an:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	od = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[43])))
	if od == 16 {
		goto dW
	}
	if od < 8 {
		goto dX
	}
	oi = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = oi + 1
	Es = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Et = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[44]))))
	*(*uint8)(unsafe.Add(a, uint32(oi+Es))) = uint8(Et)
	Eu = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[48]))))
	*(*uint16)(unsafe.Add(a, uint32(g)+uint32(_consts[44]))) = uint16(Eu)
	Ev = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[43])))
	oj = Ev - 8
dY:
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[43]))) = oj
dX:
	ok = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ol = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(ok) < uint32(ol) {
		goto dZ
	}
	az = ol
d0:
	if az == 0 {
		goto ao
	}
	if az != 0 {
		goto d1
	}
d2:
	Ey = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = Ey + az
	Ez = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = Ez + az
	EA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = EA + az
	EB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = EB - az
	om = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = om - az
	if az != om {
		goto ao
	}
	EC = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = EC
ao:
	ED = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ED != 0 {
		goto bQ
	}
	EE = *(*int32)(unsafe.Add(a, uint32(b)+28))
	on = 0
	gt = on
	oo = EE
	dl = on
	goto dJ
dQ:
	oc = 0
	goto dV
dR:
	if ad&3 == 0 {
		cc = ad
		cC = cb
		cD = em
		goto t
	}
	CY = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	CZ = *(*int32)(unsafe.Add(a, uint32((CY^em)&255<<2)+uint32(_consts[49])))
	gd = CZ ^ int32(uint32(em)>>8)
	ne = 1
	nf = ad + ne
	ng = cb - ne
	if ng == 0 {
		goto ap
	}
	if nf&3 == 0 {
		goto ap
	}
	C0 = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+1)))
	ge = 2
	C1 = *(*int32)(unsafe.Add(a, uint32((C0^gd)&255<<(uint(ge)%32))+uint32(_consts[49])))
	gf = C1 ^ int32(uint32(gd)>>8)
	nh = ad + ge
	ni = cb - ge
	if ni == 0 {
		goto aq
	}
	if nh&3 == 0 {
		goto aq
	}
	C2 = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+2)))
	C3 = *(*int32)(unsafe.Add(a, uint32((C2^gf)&255<<2)+uint32(_consts[49])))
	gg = C3 ^ int32(uint32(gf)>>8)
	nj = 3
	nk = ad + nj
	nl = cb - nj
	if nl == 0 {
		goto ar
	}
	if nk&3 == 0 {
		goto ar
	}
	C4 = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+3)))
	C5 = *(*int32)(unsafe.Add(a, uint32((C4^gg)&255<<2)+uint32(_consts[49])))
	nm = 4
	cc = ad + nm
	cC = cb - nm
	cD = C5 ^ int32(uint32(gg)>>8)
t:
	gh = base.I32_div_u_s(cC, int32(20))
	nn = gh - 1
	if nn == 0 {
		goto d3
	}
	no = cD
	cd = cc
	np = a3
	nq = a3
	nr = a3
	ns = a3
	nt = nn
d4:
	C6 = *(*int32)(unsafe.Add(a, uint32(cd)))
	en = C6 ^ no
	dg = 22
	U = 1020
	C7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(en)>>(uint(dg)%32))&U)+uint32(_consts[50])))
	dh = 14
	C8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(en)>>(uint(dh)%32))&U)+uint32(_consts[51])))
	di = 6
	C9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(en)>>(uint(di)%32))&U)+uint32(_consts[52])))
	dj = 255
	dk = 2
	Da = *(*int32)(unsafe.Add(a, uint32(en&dj<<(uint(dk)%32))+uint32(_consts[53])))
	nu = C7 ^ (C8 ^ (C9 ^ Da))
	Db = *(*int32)(unsafe.Add(a, uint32(cd+16)))
	eo = Db ^ ns
	Dc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eo)>>(uint(dg)%32))&U)+uint32(_consts[50])))
	Dd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eo)>>(uint(dh)%32))&U)+uint32(_consts[51])))
	De = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eo)>>(uint(di)%32))&U)+uint32(_consts[52])))
	Df = *(*int32)(unsafe.Add(a, uint32(eo&dj<<(uint(dk)%32))+uint32(_consts[53])))
	nv = Dc ^ (Dd ^ (De ^ Df))
	Dg = *(*int32)(unsafe.Add(a, uint32(cd+12)))
	ep = Dg ^ nr
	Dh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ep)>>(uint(dg)%32))&U)+uint32(_consts[50])))
	Di = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ep)>>(uint(dh)%32))&U)+uint32(_consts[51])))
	Dj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ep)>>(uint(di)%32))&U)+uint32(_consts[52])))
	Dk = *(*int32)(unsafe.Add(a, uint32(ep&dj<<(uint(dk)%32))+uint32(_consts[53])))
	nw = Dh ^ (Di ^ (Dj ^ Dk))
	Dl = *(*int32)(unsafe.Add(a, uint32(cd+8)))
	eq = Dl ^ np
	Dm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eq)>>(uint(dg)%32))&U)+uint32(_consts[50])))
	Dn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eq)>>(uint(dh)%32))&U)+uint32(_consts[51])))
	Do = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eq)>>(uint(di)%32))&U)+uint32(_consts[52])))
	Dp = *(*int32)(unsafe.Add(a, uint32(eq&dj<<(uint(dk)%32))+uint32(_consts[53])))
	nx = Dm ^ (Dn ^ (Do ^ Dp))
	Dq = *(*int32)(unsafe.Add(a, uint32(cd+4)))
	er = Dq ^ nq
	Dr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(er)>>(uint(dg)%32))&U)+uint32(_consts[50])))
	Ds = *(*int32)(unsafe.Add(a, uint32(int32(uint32(er)>>(uint(dh)%32))&U)+uint32(_consts[51])))
	Dt = *(*int32)(unsafe.Add(a, uint32(int32(uint32(er)>>(uint(di)%32))&U)+uint32(_consts[52])))
	Du = *(*int32)(unsafe.Add(a, uint32(er&dj<<(uint(dk)%32))+uint32(_consts[53])))
	ny = Dr ^ (Ds ^ (Dt ^ Du))
	nz = nt - 1
	if nz != 0 {
		no = nu
		cd = cd + 20
		np = nx
		nq = ny
		nr = nw
		ns = nv
		nt = nz
		goto d4
	}
	nA = 20
	ce = cc + gh*nA - nA
	nB = nu
	nC = nx
	nD = ny
	nE = nw
	nF = nv
d5:
	Dv = *(*int32)(unsafe.Add(a, uint32(ce)+16))
	Dw = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	Dx = *(*int32)(unsafe.Add(a, uint32(ce)+8))
	Dy = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	Dz = *(*int32)(unsafe.Add(a, uint32(ce)))
	nG = Dz ^ nB
	B = 8
	C = 255
	D = 2
	DA = *(*int32)(unsafe.Add(a, uint32(nG&C<<(uint(D)%32))+uint32(_consts[49])))
	nH = int32(uint32(nG)>>(uint(B)%32)) ^ DA
	DB = *(*int32)(unsafe.Add(a, uint32(nH&C<<(uint(D)%32))+uint32(_consts[49])))
	nI = int32(uint32(nH)>>(uint(B)%32)) ^ DB
	DC = *(*int32)(unsafe.Add(a, uint32(nI&C<<(uint(D)%32))+uint32(_consts[49])))
	nJ = int32(uint32(nI)>>(uint(B)%32)) ^ DC
	DD = *(*int32)(unsafe.Add(a, uint32(nJ&C<<(uint(D)%32))+uint32(_consts[49])))
	nK = Dy ^ (DD ^ nD) ^ int32(uint32(nJ)>>(uint(B)%32))
	DE = *(*int32)(unsafe.Add(a, uint32(nK&C<<(uint(D)%32))+uint32(_consts[49])))
	nL = int32(uint32(nK)>>(uint(B)%32)) ^ DE
	DF = *(*int32)(unsafe.Add(a, uint32(nL&C<<(uint(D)%32))+uint32(_consts[49])))
	nM = int32(uint32(nL)>>(uint(B)%32)) ^ DF
	DG = *(*int32)(unsafe.Add(a, uint32(nM&C<<(uint(D)%32))+uint32(_consts[49])))
	nN = int32(uint32(nM)>>(uint(B)%32)) ^ DG
	DH = *(*int32)(unsafe.Add(a, uint32(nN&C<<(uint(D)%32))+uint32(_consts[49])))
	nO = Dx ^ (DH ^ nC) ^ int32(uint32(nN)>>(uint(B)%32))
	DI = *(*int32)(unsafe.Add(a, uint32(nO&C<<(uint(D)%32))+uint32(_consts[49])))
	nP = int32(uint32(nO)>>(uint(B)%32)) ^ DI
	DJ = *(*int32)(unsafe.Add(a, uint32(nP&C<<(uint(D)%32))+uint32(_consts[49])))
	nQ = int32(uint32(nP)>>(uint(B)%32)) ^ DJ
	DK = *(*int32)(unsafe.Add(a, uint32(nQ&C<<(uint(D)%32))+uint32(_consts[49])))
	nR = int32(uint32(nQ)>>(uint(B)%32)) ^ DK
	DL = *(*int32)(unsafe.Add(a, uint32(nR&C<<(uint(D)%32))+uint32(_consts[49])))
	nS = Dw ^ (DL ^ nE) ^ int32(uint32(nR)>>(uint(B)%32))
	DM = *(*int32)(unsafe.Add(a, uint32(nS&C<<(uint(D)%32))+uint32(_consts[49])))
	nT = int32(uint32(nS)>>(uint(B)%32)) ^ DM
	DN = *(*int32)(unsafe.Add(a, uint32(nT&C<<(uint(D)%32))+uint32(_consts[49])))
	nU = int32(uint32(nT)>>(uint(B)%32)) ^ DN
	DO = *(*int32)(unsafe.Add(a, uint32(nU&C<<(uint(D)%32))+uint32(_consts[49])))
	nV = int32(uint32(nU)>>(uint(B)%32)) ^ DO
	DP = *(*int32)(unsafe.Add(a, uint32(nV&C<<(uint(D)%32))+uint32(_consts[49])))
	nW = Dv ^ (DP ^ nF) ^ int32(uint32(nV)>>(uint(B)%32))
	DQ = *(*int32)(unsafe.Add(a, uint32(nW&C<<(uint(D)%32))+uint32(_consts[49])))
	nX = int32(uint32(nW)>>(uint(B)%32)) ^ DQ
	DR = *(*int32)(unsafe.Add(a, uint32(nX&C<<(uint(D)%32))+uint32(_consts[49])))
	nY = int32(uint32(nX)>>(uint(B)%32)) ^ DR
	DS = *(*int32)(unsafe.Add(a, uint32(nY&C<<(uint(D)%32))+uint32(_consts[49])))
	nZ = int32(uint32(nY)>>(uint(B)%32)) ^ DS
	DT = *(*int32)(unsafe.Add(a, uint32(nZ&C<<(uint(D)%32))+uint32(_consts[49])))
	gi = ce + 20
	es = cC + gh*-20
	gj = int32(uint32(nZ)>>(uint(B)%32)) ^ DT
	goto dS
ap:
	cc = nf
	cC = ng
	cD = gd
	goto t
aq:
	cc = nh
	cC = ni
	cD = gf
	goto t
ar:
	cc = nk
	cC = nl
	cD = gg
	goto t
d3:
	ce = cc
	nB = cD
	nC = a3
	nD = a3
	nE = a3
	nF = a3
	goto d5
dT:
	ax = gi
	n0 = es
	gk = gj
d6:
	DU = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	bC = 255
	a4 = 2
	DV = *(*int32)(unsafe.Add(a, uint32((DU^gk)&bC<<(uint(a4)%32))+uint32(_consts[49])))
	ay = 8
	n1 = DV ^ int32(uint32(gk)>>(uint(ay)%32))
	DW = int32(*(*uint8)(unsafe.Add(a, uint32(ax+1))))
	DX = *(*int32)(unsafe.Add(a, uint32((DW^n1)&bC<<(uint(a4)%32))+uint32(_consts[49])))
	n2 = int32(uint32(n1)>>(uint(ay)%32)) ^ DX
	DY = int32(*(*uint8)(unsafe.Add(a, uint32(ax+a4))))
	DZ = *(*int32)(unsafe.Add(a, uint32((DY^n2)&bC<<(uint(a4)%32))+uint32(_consts[49])))
	n3 = int32(uint32(n2)>>(uint(ay)%32)) ^ DZ
	D0 = int32(*(*uint8)(unsafe.Add(a, uint32(ax+3))))
	D1 = *(*int32)(unsafe.Add(a, uint32((D0^n3)&bC<<(uint(a4)%32))+uint32(_consts[49])))
	n4 = int32(uint32(n3)>>(uint(ay)%32)) ^ D1
	D2 = int32(*(*uint8)(unsafe.Add(a, uint32(ax+4))))
	D3 = *(*int32)(unsafe.Add(a, uint32((D2^n4)&bC<<(uint(a4)%32))+uint32(_consts[49])))
	n5 = int32(uint32(n4)>>(uint(ay)%32)) ^ D3
	D4 = int32(*(*uint8)(unsafe.Add(a, uint32(ax+5))))
	D5 = *(*int32)(unsafe.Add(a, uint32((D4^n5)&bC<<(uint(a4)%32))+uint32(_consts[49])))
	n6 = int32(uint32(n5)>>(uint(ay)%32)) ^ D5
	D6 = int32(*(*uint8)(unsafe.Add(a, uint32(ax+6))))
	D7 = *(*int32)(unsafe.Add(a, uint32((D6^n6)&bC<<(uint(a4)%32))+uint32(_consts[49])))
	n7 = int32(uint32(n6)>>(uint(ay)%32)) ^ D7
	n8 = 7
	D8 = int32(*(*uint8)(unsafe.Add(a, uint32(ax+n8))))
	D9 = *(*int32)(unsafe.Add(a, uint32((D8^n7)&bC<<(uint(a4)%32))+uint32(_consts[49])))
	n9 = int32(uint32(n7)>>(uint(ay)%32)) ^ D9
	oa = ax + ay
	gl = n0 - ay
	if uint32(n8) < uint32(gl) {
		ax = oa
		n0 = gl
		gk = n9
		goto d6
	}
	bD = oa
	bE = gl
	et = n9
	goto dU
dW:
	oe = *(*int32)(unsafe.Add(a, uint32(g)+20))
	of = 1
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = oe + of
	Eo = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Ep = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[44]))))
	*(*uint8)(unsafe.Add(a, uint32(oe+Eo))) = uint8(Ep)
	og = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = og + of
	Eq = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Er = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[48]))))
	*(*uint8)(unsafe.Add(a, uint32(og+Eq))) = uint8(Er)
	oh = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+uint32(_consts[44]))) = uint16(oh)
	oj = oh
	goto dY
dZ:
	az = ok
	goto d0
d1:
	Ew = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Ex = *(*int32)(unsafe.Add(a, uint32(g)+16))
	base.MemoryCopy(m, Ew, Ex, az)
	goto d2
dK:
	pr = 0
	goto dP
dL:
	if ae&3 == 0 {
		cg = ae
		cE = cf
		cF = eu
		goto u
	}
	EL = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	EM = *(*int32)(unsafe.Add(a, uint32((EL^eu)&255<<2)+uint32(_consts[49])))
	gu = EM ^ int32(uint32(eu)>>8)
	ot = 1
	ou = ae + ot
	ov = cf - ot
	if ov == 0 {
		goto as
	}
	if ou&3 == 0 {
		goto as
	}
	EN = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+1)))
	gv = 2
	EO = *(*int32)(unsafe.Add(a, uint32((EN^gu)&255<<(uint(gv)%32))+uint32(_consts[49])))
	gw = EO ^ int32(uint32(gu)>>8)
	ow = ae + gv
	ox = cf - gv
	if ox == 0 {
		goto at
	}
	if ow&3 == 0 {
		goto at
	}
	EP = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+2)))
	EQ = *(*int32)(unsafe.Add(a, uint32((EP^gw)&255<<2)+uint32(_consts[49])))
	gx = EQ ^ int32(uint32(gw)>>8)
	oy = 3
	oz = ae + oy
	oA = cf - oy
	if oA == 0 {
		goto au
	}
	if oz&3 == 0 {
		goto au
	}
	ER = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+3)))
	ES = *(*int32)(unsafe.Add(a, uint32((ER^gx)&255<<2)+uint32(_consts[49])))
	oB = 4
	cg = ae + oB
	cE = cf - oB
	cF = ES ^ int32(uint32(gx)>>8)
u:
	gy = base.I32_div_u_s(cE, int32(20))
	oC = gy - 1
	if oC == 0 {
		goto d7
	}
	oD = cF
	ch = cg
	oE = a5
	oF = a5
	oG = a5
	oH = a5
	oI = oC
d8:
	ET = *(*int32)(unsafe.Add(a, uint32(ch)))
	ev = ET ^ oD
	dm = 22
	V = 1020
	EU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ev)>>(uint(dm)%32))&V)+uint32(_consts[50])))
	dn = 14
	EV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ev)>>(uint(dn)%32))&V)+uint32(_consts[51])))
	do = 6
	EW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ev)>>(uint(do)%32))&V)+uint32(_consts[52])))
	dp = 255
	dq = 2
	EX = *(*int32)(unsafe.Add(a, uint32(ev&dp<<(uint(dq)%32))+uint32(_consts[53])))
	oJ = EU ^ (EV ^ (EW ^ EX))
	EY = *(*int32)(unsafe.Add(a, uint32(ch+16)))
	ew = EY ^ oH
	EZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ew)>>(uint(dm)%32))&V)+uint32(_consts[50])))
	E0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ew)>>(uint(dn)%32))&V)+uint32(_consts[51])))
	E1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ew)>>(uint(do)%32))&V)+uint32(_consts[52])))
	E2 = *(*int32)(unsafe.Add(a, uint32(ew&dp<<(uint(dq)%32))+uint32(_consts[53])))
	oK = EZ ^ (E0 ^ (E1 ^ E2))
	E3 = *(*int32)(unsafe.Add(a, uint32(ch+12)))
	ex = E3 ^ oG
	E4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ex)>>(uint(dm)%32))&V)+uint32(_consts[50])))
	E5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ex)>>(uint(dn)%32))&V)+uint32(_consts[51])))
	E6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ex)>>(uint(do)%32))&V)+uint32(_consts[52])))
	E7 = *(*int32)(unsafe.Add(a, uint32(ex&dp<<(uint(dq)%32))+uint32(_consts[53])))
	oL = E4 ^ (E5 ^ (E6 ^ E7))
	E8 = *(*int32)(unsafe.Add(a, uint32(ch+8)))
	ey = E8 ^ oE
	E9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ey)>>(uint(dm)%32))&V)+uint32(_consts[50])))
	Fa = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ey)>>(uint(dn)%32))&V)+uint32(_consts[51])))
	Fb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ey)>>(uint(do)%32))&V)+uint32(_consts[52])))
	Fc = *(*int32)(unsafe.Add(a, uint32(ey&dp<<(uint(dq)%32))+uint32(_consts[53])))
	oM = E9 ^ (Fa ^ (Fb ^ Fc))
	Fd = *(*int32)(unsafe.Add(a, uint32(ch+4)))
	ez = Fd ^ oF
	Fe = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ez)>>(uint(dm)%32))&V)+uint32(_consts[50])))
	Ff = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ez)>>(uint(dn)%32))&V)+uint32(_consts[51])))
	Fg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ez)>>(uint(do)%32))&V)+uint32(_consts[52])))
	Fh = *(*int32)(unsafe.Add(a, uint32(ez&dp<<(uint(dq)%32))+uint32(_consts[53])))
	oN = Fe ^ (Ff ^ (Fg ^ Fh))
	oO = oI - 1
	if oO != 0 {
		oD = oJ
		ch = ch + 20
		oE = oM
		oF = oN
		oG = oL
		oH = oK
		oI = oO
		goto d8
	}
	oP = 20
	ci = cg + gy*oP - oP
	oQ = oJ
	oR = oM
	oS = oN
	oT = oL
	oU = oK
d9:
	Fi = *(*int32)(unsafe.Add(a, uint32(ci)+16))
	Fj = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	Fk = *(*int32)(unsafe.Add(a, uint32(ci)+8))
	Fl = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	Fm = *(*int32)(unsafe.Add(a, uint32(ci)))
	oV = Fm ^ oQ
	E = 8
	F = 255
	G = 2
	Fn = *(*int32)(unsafe.Add(a, uint32(oV&F<<(uint(G)%32))+uint32(_consts[49])))
	oW = int32(uint32(oV)>>(uint(E)%32)) ^ Fn
	Fo = *(*int32)(unsafe.Add(a, uint32(oW&F<<(uint(G)%32))+uint32(_consts[49])))
	oX = int32(uint32(oW)>>(uint(E)%32)) ^ Fo
	Fp = *(*int32)(unsafe.Add(a, uint32(oX&F<<(uint(G)%32))+uint32(_consts[49])))
	oY = int32(uint32(oX)>>(uint(E)%32)) ^ Fp
	Fq = *(*int32)(unsafe.Add(a, uint32(oY&F<<(uint(G)%32))+uint32(_consts[49])))
	oZ = Fl ^ (Fq ^ oS) ^ int32(uint32(oY)>>(uint(E)%32))
	Fr = *(*int32)(unsafe.Add(a, uint32(oZ&F<<(uint(G)%32))+uint32(_consts[49])))
	o0 = int32(uint32(oZ)>>(uint(E)%32)) ^ Fr
	Fs = *(*int32)(unsafe.Add(a, uint32(o0&F<<(uint(G)%32))+uint32(_consts[49])))
	o1 = int32(uint32(o0)>>(uint(E)%32)) ^ Fs
	Ft = *(*int32)(unsafe.Add(a, uint32(o1&F<<(uint(G)%32))+uint32(_consts[49])))
	o2 = int32(uint32(o1)>>(uint(E)%32)) ^ Ft
	Fu = *(*int32)(unsafe.Add(a, uint32(o2&F<<(uint(G)%32))+uint32(_consts[49])))
	o3 = Fk ^ (Fu ^ oR) ^ int32(uint32(o2)>>(uint(E)%32))
	Fv = *(*int32)(unsafe.Add(a, uint32(o3&F<<(uint(G)%32))+uint32(_consts[49])))
	o4 = int32(uint32(o3)>>(uint(E)%32)) ^ Fv
	Fw = *(*int32)(unsafe.Add(a, uint32(o4&F<<(uint(G)%32))+uint32(_consts[49])))
	o5 = int32(uint32(o4)>>(uint(E)%32)) ^ Fw
	Fx = *(*int32)(unsafe.Add(a, uint32(o5&F<<(uint(G)%32))+uint32(_consts[49])))
	o6 = int32(uint32(o5)>>(uint(E)%32)) ^ Fx
	Fy = *(*int32)(unsafe.Add(a, uint32(o6&F<<(uint(G)%32))+uint32(_consts[49])))
	o7 = Fj ^ (Fy ^ oT) ^ int32(uint32(o6)>>(uint(E)%32))
	Fz = *(*int32)(unsafe.Add(a, uint32(o7&F<<(uint(G)%32))+uint32(_consts[49])))
	o8 = int32(uint32(o7)>>(uint(E)%32)) ^ Fz
	FA = *(*int32)(unsafe.Add(a, uint32(o8&F<<(uint(G)%32))+uint32(_consts[49])))
	o9 = int32(uint32(o8)>>(uint(E)%32)) ^ FA
	FB = *(*int32)(unsafe.Add(a, uint32(o9&F<<(uint(G)%32))+uint32(_consts[49])))
	pa = int32(uint32(o9)>>(uint(E)%32)) ^ FB
	FC = *(*int32)(unsafe.Add(a, uint32(pa&F<<(uint(G)%32))+uint32(_consts[49])))
	pb = Fi ^ (FC ^ oU) ^ int32(uint32(pa)>>(uint(E)%32))
	FD = *(*int32)(unsafe.Add(a, uint32(pb&F<<(uint(G)%32))+uint32(_consts[49])))
	pc = int32(uint32(pb)>>(uint(E)%32)) ^ FD
	FE = *(*int32)(unsafe.Add(a, uint32(pc&F<<(uint(G)%32))+uint32(_consts[49])))
	pd = int32(uint32(pc)>>(uint(E)%32)) ^ FE
	FF = *(*int32)(unsafe.Add(a, uint32(pd&F<<(uint(G)%32))+uint32(_consts[49])))
	pe = int32(uint32(pd)>>(uint(E)%32)) ^ FF
	FG = *(*int32)(unsafe.Add(a, uint32(pe&F<<(uint(G)%32))+uint32(_consts[49])))
	gz = ci + 20
	eA = cE + gy*-20
	gA = int32(uint32(pe)>>(uint(E)%32)) ^ FG
	goto dM
as:
	cg = ou
	cE = ov
	cF = gu
	goto u
at:
	cg = ow
	cE = ox
	cF = gw
	goto u
au:
	cg = oz
	cE = oA
	cF = gx
	goto u
d7:
	ci = cg
	oQ = cF
	oR = a5
	oS = a5
	oT = a5
	oU = a5
	goto d9
dN:
	aA = gz
	pf = eA
	gB = gA
ea:
	FH = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	bG = 255
	a6 = 2
	FI = *(*int32)(unsafe.Add(a, uint32((FH^gB)&bG<<(uint(a6)%32))+uint32(_consts[49])))
	aB = 8
	pg = FI ^ int32(uint32(gB)>>(uint(aB)%32))
	FJ = int32(*(*uint8)(unsafe.Add(a, uint32(aA+1))))
	FK = *(*int32)(unsafe.Add(a, uint32((FJ^pg)&bG<<(uint(a6)%32))+uint32(_consts[49])))
	ph = int32(uint32(pg)>>(uint(aB)%32)) ^ FK
	FL = int32(*(*uint8)(unsafe.Add(a, uint32(aA+a6))))
	FM = *(*int32)(unsafe.Add(a, uint32((FL^ph)&bG<<(uint(a6)%32))+uint32(_consts[49])))
	pi = int32(uint32(ph)>>(uint(aB)%32)) ^ FM
	FN = int32(*(*uint8)(unsafe.Add(a, uint32(aA+3))))
	FO = *(*int32)(unsafe.Add(a, uint32((FN^pi)&bG<<(uint(a6)%32))+uint32(_consts[49])))
	pj = int32(uint32(pi)>>(uint(aB)%32)) ^ FO
	FP = int32(*(*uint8)(unsafe.Add(a, uint32(aA+4))))
	FQ = *(*int32)(unsafe.Add(a, uint32((FP^pj)&bG<<(uint(a6)%32))+uint32(_consts[49])))
	pk = int32(uint32(pj)>>(uint(aB)%32)) ^ FQ
	FR = int32(*(*uint8)(unsafe.Add(a, uint32(aA+5))))
	FS = *(*int32)(unsafe.Add(a, uint32((FR^pk)&bG<<(uint(a6)%32))+uint32(_consts[49])))
	pl = int32(uint32(pk)>>(uint(aB)%32)) ^ FS
	FT = int32(*(*uint8)(unsafe.Add(a, uint32(aA+6))))
	FU = *(*int32)(unsafe.Add(a, uint32((FT^pl)&bG<<(uint(a6)%32))+uint32(_consts[49])))
	pm = int32(uint32(pl)>>(uint(aB)%32)) ^ FU
	pn = 7
	FV = int32(*(*uint8)(unsafe.Add(a, uint32(aA+pn))))
	FW = *(*int32)(unsafe.Add(a, uint32((FV^pm)&bG<<(uint(a6)%32))+uint32(_consts[49])))
	po = int32(uint32(pm)>>(uint(aB)%32)) ^ FW
	pp = aA + aB
	gC = pf - aB
	if uint32(pn) < uint32(gC) {
		aA = pp
		pf = gC
		gB = po
		goto ea
	}
	bH = pp
	bI = gC
	eB = po
	goto dO
bY:
	Gf = *(*int32)(unsafe.Add(a, uint32(ps)+44))
	if Gf == 0 {
		goto av
	}
	if uint32(eC) <= uint32(dr) {
		goto av
	}
	Gg = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Gh = *(*int32)(unsafe.Add(a, uint32(b)+8))
	af = Gh + dr
	cj = eC - dr
	a7 = 0
	if af == a7 {
		goto eb
	}
	eD = Gg ^ -1
	if 23 <= uint32(cj) {
		goto ec
	}
	gO = af
	eJ = cj
	gP = eD
ed:
	if 8 <= uint32(eJ) {
		goto ee
	}
	bL = gO
	bM = eJ
	eK = gP
ef:
	if bM == 0 {
		bN = eK
		goto j
	}
	Hv = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	Hw = *(*int32)(unsafe.Add(a, uint32((Hv^eK)&255<<2)+uint32(_consts[49])))
	gS = Hw ^ int32(uint32(eK)>>8)
	if bM == 1 {
		bN = gS
		goto j
	}
	Hx = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+1)))
	qq = 2
	Hy = *(*int32)(unsafe.Add(a, uint32((Hx^gS)&255<<(uint(qq)%32))+uint32(_consts[49])))
	gT = Hy ^ int32(uint32(gS)>>8)
	if bM == qq {
		bN = gT
		goto j
	}
	Hz = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+2)))
	HA = *(*int32)(unsafe.Add(a, uint32((Hz^gT)&255<<2)+uint32(_consts[49])))
	gU = HA ^ int32(uint32(gT)>>8)
	if bM == 3 {
		bN = gU
		goto j
	}
	HB = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+3)))
	HC = *(*int32)(unsafe.Add(a, uint32((HB^gU)&255<<2)+uint32(_consts[49])))
	gV = HC ^ int32(uint32(gU)>>8)
	if bM == 4 {
		bN = gV
		goto j
	}
	HD = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+4)))
	HE = *(*int32)(unsafe.Add(a, uint32((HD^gV)&255<<2)+uint32(_consts[49])))
	gW = HE ^ int32(uint32(gV)>>8)
	if bM == 5 {
		bN = gW
		goto j
	}
	HF = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+5)))
	HG = *(*int32)(unsafe.Add(a, uint32((HF^gW)&255<<2)+uint32(_consts[49])))
	gX = HG ^ int32(uint32(gW)>>8)
	if bM == 6 {
		bN = gX
		goto j
	}
	HH = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+6)))
	HI = *(*int32)(unsafe.Add(a, uint32((HH^gX)&255<<2)+uint32(_consts[49])))
	bN = HI ^ int32(uint32(gX)>>8)
j:
	qr = bN ^ -1
eg:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = qr
av:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	qs = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[43])))
	if qs == 16 {
		goto eh
	}
	if qs < 8 {
		goto ei
	}
	qx = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = qx + 1
	HN = *(*int32)(unsafe.Add(a, uint32(h)+8))
	HO = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[44]))))
	*(*uint8)(unsafe.Add(a, uint32(qx+HN))) = uint8(HO)
	HP = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[48]))))
	*(*uint16)(unsafe.Add(a, uint32(h)+uint32(_consts[44]))) = uint16(HP)
	HQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[43])))
	qy = HQ - 8
ej:
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[43]))) = qy
ei:
	qz = *(*int32)(unsafe.Add(a, uint32(h)+20))
	qA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(qz) < uint32(qA) {
		goto ek
	}
	aE = qA
el:
	if aE == 0 {
		goto aw
	}
	if aE != 0 {
		goto em
	}
en:
	HT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = HT + aE
	HU = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = HU + aE
	HV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = HV + aE
	HW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = HW - aE
	qB = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = qB - aE
	if aE != qB {
		goto aw
	}
	HX = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = HX
aw:
	HY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if HY != 0 {
		goto bP
	}
	HZ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	qC = 0
	gY = qC
	qD = HZ
	dx = qC
	goto bZ
eb:
	qr = 0
	goto eg
ec:
	if af&3 == 0 {
		ck = af
		cG = cj
		cH = eD
		goto v
	}
	Gi = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	Gj = *(*int32)(unsafe.Add(a, uint32((Gi^eD)&255<<2)+uint32(_consts[49])))
	gJ = Gj ^ int32(uint32(eD)>>8)
	pt = 1
	pu = af + pt
	pv = cj - pt
	if pv == 0 {
		goto ax
	}
	if pu&3 == 0 {
		goto ax
	}
	Gk = int32(*(*uint8)(unsafe.Add(a, uint32(af)+1)))
	gK = 2
	Gl = *(*int32)(unsafe.Add(a, uint32((Gk^gJ)&255<<(uint(gK)%32))+uint32(_consts[49])))
	gL = Gl ^ int32(uint32(gJ)>>8)
	pw = af + gK
	px = cj - gK
	if px == 0 {
		goto ay
	}
	if pw&3 == 0 {
		goto ay
	}
	Gm = int32(*(*uint8)(unsafe.Add(a, uint32(af)+2)))
	Gn = *(*int32)(unsafe.Add(a, uint32((Gm^gL)&255<<2)+uint32(_consts[49])))
	gM = Gn ^ int32(uint32(gL)>>8)
	py = 3
	pz = af + py
	pA = cj - py
	if pA == 0 {
		goto az
	}
	if pz&3 == 0 {
		goto az
	}
	Go = int32(*(*uint8)(unsafe.Add(a, uint32(af)+3)))
	Gp = *(*int32)(unsafe.Add(a, uint32((Go^gM)&255<<2)+uint32(_consts[49])))
	pB = 4
	ck = af + pB
	cG = cj - pB
	cH = Gp ^ int32(uint32(gM)>>8)
v:
	gN = base.I32_div_u_s(cG, int32(20))
	pC = gN - 1
	if pC == 0 {
		goto eo
	}
	pD = cH
	cl = ck
	pE = a7
	pF = a7
	pG = a7
	pH = a7
	pI = pC
ep:
	Gq = *(*int32)(unsafe.Add(a, uint32(cl)))
	eE = Gq ^ pD
	ds = 22
	W = 1020
	Gr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eE)>>(uint(ds)%32))&W)+uint32(_consts[50])))
	dt = 14
	Gs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eE)>>(uint(dt)%32))&W)+uint32(_consts[51])))
	du = 6
	Gt = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eE)>>(uint(du)%32))&W)+uint32(_consts[52])))
	dv = 255
	dw = 2
	Gu = *(*int32)(unsafe.Add(a, uint32(eE&dv<<(uint(dw)%32))+uint32(_consts[53])))
	pJ = Gr ^ (Gs ^ (Gt ^ Gu))
	Gv = *(*int32)(unsafe.Add(a, uint32(cl+16)))
	eF = Gv ^ pH
	Gw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eF)>>(uint(ds)%32))&W)+uint32(_consts[50])))
	Gx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eF)>>(uint(dt)%32))&W)+uint32(_consts[51])))
	Gy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eF)>>(uint(du)%32))&W)+uint32(_consts[52])))
	Gz = *(*int32)(unsafe.Add(a, uint32(eF&dv<<(uint(dw)%32))+uint32(_consts[53])))
	pK = Gw ^ (Gx ^ (Gy ^ Gz))
	GA = *(*int32)(unsafe.Add(a, uint32(cl+12)))
	eG = GA ^ pG
	GB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eG)>>(uint(ds)%32))&W)+uint32(_consts[50])))
	GC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eG)>>(uint(dt)%32))&W)+uint32(_consts[51])))
	GD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eG)>>(uint(du)%32))&W)+uint32(_consts[52])))
	GE = *(*int32)(unsafe.Add(a, uint32(eG&dv<<(uint(dw)%32))+uint32(_consts[53])))
	pL = GB ^ (GC ^ (GD ^ GE))
	GF = *(*int32)(unsafe.Add(a, uint32(cl+8)))
	eH = GF ^ pE
	GG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eH)>>(uint(ds)%32))&W)+uint32(_consts[50])))
	GH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eH)>>(uint(dt)%32))&W)+uint32(_consts[51])))
	GI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eH)>>(uint(du)%32))&W)+uint32(_consts[52])))
	GJ = *(*int32)(unsafe.Add(a, uint32(eH&dv<<(uint(dw)%32))+uint32(_consts[53])))
	pM = GG ^ (GH ^ (GI ^ GJ))
	GK = *(*int32)(unsafe.Add(a, uint32(cl+4)))
	eI = GK ^ pF
	GL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eI)>>(uint(ds)%32))&W)+uint32(_consts[50])))
	GM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eI)>>(uint(dt)%32))&W)+uint32(_consts[51])))
	GN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eI)>>(uint(du)%32))&W)+uint32(_consts[52])))
	GO = *(*int32)(unsafe.Add(a, uint32(eI&dv<<(uint(dw)%32))+uint32(_consts[53])))
	pN = GL ^ (GM ^ (GN ^ GO))
	pO = pI - 1
	if pO != 0 {
		pD = pJ
		cl = cl + 20
		pE = pM
		pF = pN
		pG = pL
		pH = pK
		pI = pO
		goto ep
	}
	pP = 20
	cm = ck + gN*pP - pP
	pQ = pJ
	pR = pM
	pS = pN
	pT = pL
	pU = pK
eq:
	GP = *(*int32)(unsafe.Add(a, uint32(cm)+16))
	GQ = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	GR = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	GS = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	GT = *(*int32)(unsafe.Add(a, uint32(cm)))
	pV = GT ^ pQ
	H = 8
	I = 255
	J = 2
	GU = *(*int32)(unsafe.Add(a, uint32(pV&I<<(uint(J)%32))+uint32(_consts[49])))
	pW = int32(uint32(pV)>>(uint(H)%32)) ^ GU
	GV = *(*int32)(unsafe.Add(a, uint32(pW&I<<(uint(J)%32))+uint32(_consts[49])))
	pX = int32(uint32(pW)>>(uint(H)%32)) ^ GV
	GW = *(*int32)(unsafe.Add(a, uint32(pX&I<<(uint(J)%32))+uint32(_consts[49])))
	pY = int32(uint32(pX)>>(uint(H)%32)) ^ GW
	GX = *(*int32)(unsafe.Add(a, uint32(pY&I<<(uint(J)%32))+uint32(_consts[49])))
	pZ = GS ^ (GX ^ pS) ^ int32(uint32(pY)>>(uint(H)%32))
	GY = *(*int32)(unsafe.Add(a, uint32(pZ&I<<(uint(J)%32))+uint32(_consts[49])))
	p0 = int32(uint32(pZ)>>(uint(H)%32)) ^ GY
	GZ = *(*int32)(unsafe.Add(a, uint32(p0&I<<(uint(J)%32))+uint32(_consts[49])))
	p1 = int32(uint32(p0)>>(uint(H)%32)) ^ GZ
	G1 = *(*int32)(unsafe.Add(a, uint32(p1&I<<(uint(J)%32))+uint32(_consts[49])))
	p2 = int32(uint32(p1)>>(uint(H)%32)) ^ G1
	G2 = *(*int32)(unsafe.Add(a, uint32(p2&I<<(uint(J)%32))+uint32(_consts[49])))
	p3 = GR ^ (G2 ^ pR) ^ int32(uint32(p2)>>(uint(H)%32))
	G3 = *(*int32)(unsafe.Add(a, uint32(p3&I<<(uint(J)%32))+uint32(_consts[49])))
	p4 = int32(uint32(p3)>>(uint(H)%32)) ^ G3
	G4 = *(*int32)(unsafe.Add(a, uint32(p4&I<<(uint(J)%32))+uint32(_consts[49])))
	p5 = int32(uint32(p4)>>(uint(H)%32)) ^ G4
	G5 = *(*int32)(unsafe.Add(a, uint32(p5&I<<(uint(J)%32))+uint32(_consts[49])))
	p6 = int32(uint32(p5)>>(uint(H)%32)) ^ G5
	G6 = *(*int32)(unsafe.Add(a, uint32(p6&I<<(uint(J)%32))+uint32(_consts[49])))
	p7 = GQ ^ (G6 ^ pT) ^ int32(uint32(p6)>>(uint(H)%32))
	G7 = *(*int32)(unsafe.Add(a, uint32(p7&I<<(uint(J)%32))+uint32(_consts[49])))
	p8 = int32(uint32(p7)>>(uint(H)%32)) ^ G7
	G8 = *(*int32)(unsafe.Add(a, uint32(p8&I<<(uint(J)%32))+uint32(_consts[49])))
	p9 = int32(uint32(p8)>>(uint(H)%32)) ^ G8
	G9 = *(*int32)(unsafe.Add(a, uint32(p9&I<<(uint(J)%32))+uint32(_consts[49])))
	qa = int32(uint32(p9)>>(uint(H)%32)) ^ G9
	Ha = *(*int32)(unsafe.Add(a, uint32(qa&I<<(uint(J)%32))+uint32(_consts[49])))
	qb = GP ^ (Ha ^ pU) ^ int32(uint32(qa)>>(uint(H)%32))
	Hb = *(*int32)(unsafe.Add(a, uint32(qb&I<<(uint(J)%32))+uint32(_consts[49])))
	qc = int32(uint32(qb)>>(uint(H)%32)) ^ Hb
	Hc = *(*int32)(unsafe.Add(a, uint32(qc&I<<(uint(J)%32))+uint32(_consts[49])))
	qd = int32(uint32(qc)>>(uint(H)%32)) ^ Hc
	Hd = *(*int32)(unsafe.Add(a, uint32(qd&I<<(uint(J)%32))+uint32(_consts[49])))
	qe = int32(uint32(qd)>>(uint(H)%32)) ^ Hd
	He = *(*int32)(unsafe.Add(a, uint32(qe&I<<(uint(J)%32))+uint32(_consts[49])))
	gO = cm + 20
	eJ = cG + gN*-20
	gP = int32(uint32(qe)>>(uint(H)%32)) ^ He
	goto ed
ax:
	ck = pu
	cG = pv
	cH = gJ
	goto v
ay:
	ck = pw
	cG = px
	cH = gL
	goto v
az:
	ck = pz
	cG = pA
	cH = gM
	goto v
eo:
	cm = ck
	pQ = cH
	pR = a7
	pS = a7
	pT = a7
	pU = a7
	goto eq
ee:
	aC = gO
	qf = eJ
	gQ = gP
er:
	Hf = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	bK = 255
	a8 = 2
	Hg = *(*int32)(unsafe.Add(a, uint32((Hf^gQ)&bK<<(uint(a8)%32))+uint32(_consts[49])))
	aD = 8
	qg = Hg ^ int32(uint32(gQ)>>(uint(aD)%32))
	Hh = int32(*(*uint8)(unsafe.Add(a, uint32(aC+1))))
	Hi = *(*int32)(unsafe.Add(a, uint32((Hh^qg)&bK<<(uint(a8)%32))+uint32(_consts[49])))
	qh = int32(uint32(qg)>>(uint(aD)%32)) ^ Hi
	Hj = int32(*(*uint8)(unsafe.Add(a, uint32(aC+a8))))
	Hk = *(*int32)(unsafe.Add(a, uint32((Hj^qh)&bK<<(uint(a8)%32))+uint32(_consts[49])))
	qi = int32(uint32(qh)>>(uint(aD)%32)) ^ Hk
	Hl = int32(*(*uint8)(unsafe.Add(a, uint32(aC+3))))
	Hm = *(*int32)(unsafe.Add(a, uint32((Hl^qi)&bK<<(uint(a8)%32))+uint32(_consts[49])))
	qj = int32(uint32(qi)>>(uint(aD)%32)) ^ Hm
	Hn = int32(*(*uint8)(unsafe.Add(a, uint32(aC+4))))
	Ho = *(*int32)(unsafe.Add(a, uint32((Hn^qj)&bK<<(uint(a8)%32))+uint32(_consts[49])))
	qk = int32(uint32(qj)>>(uint(aD)%32)) ^ Ho
	Hp = int32(*(*uint8)(unsafe.Add(a, uint32(aC+5))))
	Hq = *(*int32)(unsafe.Add(a, uint32((Hp^qk)&bK<<(uint(a8)%32))+uint32(_consts[49])))
	ql = int32(uint32(qk)>>(uint(aD)%32)) ^ Hq
	Hr = int32(*(*uint8)(unsafe.Add(a, uint32(aC+6))))
	Hs = *(*int32)(unsafe.Add(a, uint32((Hr^ql)&bK<<(uint(a8)%32))+uint32(_consts[49])))
	qm = int32(uint32(ql)>>(uint(aD)%32)) ^ Hs
	qn = 7
	Ht = int32(*(*uint8)(unsafe.Add(a, uint32(aC+qn))))
	Hu = *(*int32)(unsafe.Add(a, uint32((Ht^qm)&bK<<(uint(a8)%32))+uint32(_consts[49])))
	qo = int32(uint32(qm)>>(uint(aD)%32)) ^ Hu
	qp = aC + aD
	gR = qf - aD
	if uint32(qn) < uint32(gR) {
		aC = qp
		qf = gR
		gQ = qo
		goto er
	}
	bL = qp
	bM = gR
	eK = qo
	goto ef
eh:
	qt = *(*int32)(unsafe.Add(a, uint32(h)+20))
	qu = 1
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = qt + qu
	HJ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	HK = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[44]))))
	*(*uint8)(unsafe.Add(a, uint32(qt+HJ))) = uint8(HK)
	qv = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = qv + qu
	HL = *(*int32)(unsafe.Add(a, uint32(h)+8))
	HM = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[48]))))
	*(*uint8)(unsafe.Add(a, uint32(qv+HL))) = uint8(HM)
	qw = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+uint32(_consts[44]))) = uint16(qw)
	qy = qw
	goto ej
ek:
	aE = qz
	goto el
em:
	HR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	HS = *(*int32)(unsafe.Add(a, uint32(h)+16))
	base.MemoryCopy(m, HR, HS, aE)
	goto en
b0:
	rG = 0
	goto b5
b1:
	if ag&3 == 0 {
		co = ag
		cI = cn
		cJ = eL
		goto w
	}
	H6 = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	H7 = *(*int32)(unsafe.Add(a, uint32((H6^eL)&255<<2)+uint32(_consts[49])))
	gZ = H7 ^ int32(uint32(eL)>>8)
	qI = 1
	qJ = ag + qI
	qK = cn - qI
	if qK == 0 {
		goto aA
	}
	if qJ&3 == 0 {
		goto aA
	}
	H8 = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+1)))
	g0 = 2
	H9 = *(*int32)(unsafe.Add(a, uint32((H8^gZ)&255<<(uint(g0)%32))+uint32(_consts[49])))
	g1 = H9 ^ int32(uint32(gZ)>>8)
	qL = ag + g0
	qM = cn - g0
	if qM == 0 {
		goto aB
	}
	if qL&3 == 0 {
		goto aB
	}
	Ia = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+2)))
	Ib = *(*int32)(unsafe.Add(a, uint32((Ia^g1)&255<<2)+uint32(_consts[49])))
	g2 = Ib ^ int32(uint32(g1)>>8)
	qN = 3
	qO = ag + qN
	qP = cn - qN
	if qP == 0 {
		goto aC
	}
	if qO&3 == 0 {
		goto aC
	}
	Ic = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+3)))
	Id = *(*int32)(unsafe.Add(a, uint32((Ic^g2)&255<<2)+uint32(_consts[49])))
	qQ = 4
	co = ag + qQ
	cI = cn - qQ
	cJ = Id ^ int32(uint32(g2)>>8)
w:
	g3 = base.I32_div_u_s(cI, int32(20))
	qR = g3 - 1
	if qR == 0 {
		goto es
	}
	qS = cJ
	cp = co
	qT = a9
	qU = a9
	qV = a9
	qW = a9
	qX = qR
et:
	Ie = *(*int32)(unsafe.Add(a, uint32(cp)))
	eM = Ie ^ qS
	dy = 22
	X = 1020
	If = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eM)>>(uint(dy)%32))&X)+uint32(_consts[50])))
	dz = 14
	Ig = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eM)>>(uint(dz)%32))&X)+uint32(_consts[51])))
	dA = 6
	Ih = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eM)>>(uint(dA)%32))&X)+uint32(_consts[52])))
	dB = 255
	dC = 2
	Ii = *(*int32)(unsafe.Add(a, uint32(eM&dB<<(uint(dC)%32))+uint32(_consts[53])))
	qY = If ^ (Ig ^ (Ih ^ Ii))
	Ij = *(*int32)(unsafe.Add(a, uint32(cp+16)))
	eN = Ij ^ qW
	Ik = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eN)>>(uint(dy)%32))&X)+uint32(_consts[50])))
	Il = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eN)>>(uint(dz)%32))&X)+uint32(_consts[51])))
	Im = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eN)>>(uint(dA)%32))&X)+uint32(_consts[52])))
	In = *(*int32)(unsafe.Add(a, uint32(eN&dB<<(uint(dC)%32))+uint32(_consts[53])))
	qZ = Ik ^ (Il ^ (Im ^ In))
	Io = *(*int32)(unsafe.Add(a, uint32(cp+12)))
	eO = Io ^ qV
	Ip = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eO)>>(uint(dy)%32))&X)+uint32(_consts[50])))
	Iq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eO)>>(uint(dz)%32))&X)+uint32(_consts[51])))
	Ir = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eO)>>(uint(dA)%32))&X)+uint32(_consts[52])))
	Is = *(*int32)(unsafe.Add(a, uint32(eO&dB<<(uint(dC)%32))+uint32(_consts[53])))
	q0 = Ip ^ (Iq ^ (Ir ^ Is))
	It = *(*int32)(unsafe.Add(a, uint32(cp+8)))
	eP = It ^ qT
	Iu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eP)>>(uint(dy)%32))&X)+uint32(_consts[50])))
	Iv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eP)>>(uint(dz)%32))&X)+uint32(_consts[51])))
	Iw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eP)>>(uint(dA)%32))&X)+uint32(_consts[52])))
	Ix = *(*int32)(unsafe.Add(a, uint32(eP&dB<<(uint(dC)%32))+uint32(_consts[53])))
	q1 = Iu ^ (Iv ^ (Iw ^ Ix))
	Iy = *(*int32)(unsafe.Add(a, uint32(cp+4)))
	eQ = Iy ^ qU
	Iz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eQ)>>(uint(dy)%32))&X)+uint32(_consts[50])))
	IA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eQ)>>(uint(dz)%32))&X)+uint32(_consts[51])))
	IB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eQ)>>(uint(dA)%32))&X)+uint32(_consts[52])))
	IC = *(*int32)(unsafe.Add(a, uint32(eQ&dB<<(uint(dC)%32))+uint32(_consts[53])))
	q2 = Iz ^ (IA ^ (IB ^ IC))
	q3 = qX - 1
	if q3 != 0 {
		qS = qY
		cp = cp + 20
		qT = q1
		qU = q2
		qV = q0
		qW = qZ
		qX = q3
		goto et
	}
	q4 = 20
	cq = co + g3*q4 - q4
	q5 = qY
	q6 = q1
	q7 = q2
	q8 = q0
	q9 = qZ
eu:
	ID = *(*int32)(unsafe.Add(a, uint32(cq)+16))
	IE = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	IF = *(*int32)(unsafe.Add(a, uint32(cq)+8))
	IG = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	IH = *(*int32)(unsafe.Add(a, uint32(cq)))
	ra = IH ^ q5
	K = 8
	L = 255
	N = 2
	II = *(*int32)(unsafe.Add(a, uint32(ra&L<<(uint(N)%32))+uint32(_consts[49])))
	rb = int32(uint32(ra)>>(uint(K)%32)) ^ II
	IJ = *(*int32)(unsafe.Add(a, uint32(rb&L<<(uint(N)%32))+uint32(_consts[49])))
	rc = int32(uint32(rb)>>(uint(K)%32)) ^ IJ
	IK = *(*int32)(unsafe.Add(a, uint32(rc&L<<(uint(N)%32))+uint32(_consts[49])))
	rd = int32(uint32(rc)>>(uint(K)%32)) ^ IK
	IL = *(*int32)(unsafe.Add(a, uint32(rd&L<<(uint(N)%32))+uint32(_consts[49])))
	re = IG ^ (IL ^ q7) ^ int32(uint32(rd)>>(uint(K)%32))
	IM = *(*int32)(unsafe.Add(a, uint32(re&L<<(uint(N)%32))+uint32(_consts[49])))
	rf = int32(uint32(re)>>(uint(K)%32)) ^ IM
	IN = *(*int32)(unsafe.Add(a, uint32(rf&L<<(uint(N)%32))+uint32(_consts[49])))
	rg = int32(uint32(rf)>>(uint(K)%32)) ^ IN
	IO = *(*int32)(unsafe.Add(a, uint32(rg&L<<(uint(N)%32))+uint32(_consts[49])))
	rh = int32(uint32(rg)>>(uint(K)%32)) ^ IO
	IP = *(*int32)(unsafe.Add(a, uint32(rh&L<<(uint(N)%32))+uint32(_consts[49])))
	ri = IF ^ (IP ^ q6) ^ int32(uint32(rh)>>(uint(K)%32))
	IQ = *(*int32)(unsafe.Add(a, uint32(ri&L<<(uint(N)%32))+uint32(_consts[49])))
	rj = int32(uint32(ri)>>(uint(K)%32)) ^ IQ
	IR = *(*int32)(unsafe.Add(a, uint32(rj&L<<(uint(N)%32))+uint32(_consts[49])))
	rk = int32(uint32(rj)>>(uint(K)%32)) ^ IR
	IS = *(*int32)(unsafe.Add(a, uint32(rk&L<<(uint(N)%32))+uint32(_consts[49])))
	rl = int32(uint32(rk)>>(uint(K)%32)) ^ IS
	IT = *(*int32)(unsafe.Add(a, uint32(rl&L<<(uint(N)%32))+uint32(_consts[49])))
	rm = IE ^ (IT ^ q8) ^ int32(uint32(rl)>>(uint(K)%32))
	IU = *(*int32)(unsafe.Add(a, uint32(rm&L<<(uint(N)%32))+uint32(_consts[49])))
	rn = int32(uint32(rm)>>(uint(K)%32)) ^ IU
	IV = *(*int32)(unsafe.Add(a, uint32(rn&L<<(uint(N)%32))+uint32(_consts[49])))
	ro = int32(uint32(rn)>>(uint(K)%32)) ^ IV
	IW = *(*int32)(unsafe.Add(a, uint32(ro&L<<(uint(N)%32))+uint32(_consts[49])))
	rp = int32(uint32(ro)>>(uint(K)%32)) ^ IW
	IX = *(*int32)(unsafe.Add(a, uint32(rp&L<<(uint(N)%32))+uint32(_consts[49])))
	rq = ID ^ (IX ^ q9) ^ int32(uint32(rp)>>(uint(K)%32))
	IY = *(*int32)(unsafe.Add(a, uint32(rq&L<<(uint(N)%32))+uint32(_consts[49])))
	rr = int32(uint32(rq)>>(uint(K)%32)) ^ IY
	IZ = *(*int32)(unsafe.Add(a, uint32(rr&L<<(uint(N)%32))+uint32(_consts[49])))
	rs = int32(uint32(rr)>>(uint(K)%32)) ^ IZ
	I0 = *(*int32)(unsafe.Add(a, uint32(rs&L<<(uint(N)%32))+uint32(_consts[49])))
	rt = int32(uint32(rs)>>(uint(K)%32)) ^ I0
	I1 = *(*int32)(unsafe.Add(a, uint32(rt&L<<(uint(N)%32))+uint32(_consts[49])))
	g4 = cq + 20
	eR = cI + g3*-20
	g5 = int32(uint32(rt)>>(uint(K)%32)) ^ I1
	goto b2
aA:
	co = qJ
	cI = qK
	cJ = gZ
	goto w
aB:
	co = qL
	cI = qM
	cJ = g1
	goto w
aC:
	co = qO
	cI = qP
	cJ = g2
	goto w
es:
	cq = co
	q5 = cJ
	q6 = a9
	q7 = a9
	q8 = a9
	q9 = a9
	goto eu
b3:
	aF = g4
	ru = eR
	g6 = g5
ev:
	I2 = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	bO = 255
	ba = 2
	I3 = *(*int32)(unsafe.Add(a, uint32((I2^g6)&bO<<(uint(ba)%32))+uint32(_consts[49])))
	aG = 8
	rv = I3 ^ int32(uint32(g6)>>(uint(aG)%32))
	I4 = int32(*(*uint8)(unsafe.Add(a, uint32(aF+1))))
	I5 = *(*int32)(unsafe.Add(a, uint32((I4^rv)&bO<<(uint(ba)%32))+uint32(_consts[49])))
	rw = int32(uint32(rv)>>(uint(aG)%32)) ^ I5
	I6 = int32(*(*uint8)(unsafe.Add(a, uint32(aF+ba))))
	I7 = *(*int32)(unsafe.Add(a, uint32((I6^rw)&bO<<(uint(ba)%32))+uint32(_consts[49])))
	rx = int32(uint32(rw)>>(uint(aG)%32)) ^ I7
	I8 = int32(*(*uint8)(unsafe.Add(a, uint32(aF+3))))
	I9 = *(*int32)(unsafe.Add(a, uint32((I8^rx)&bO<<(uint(ba)%32))+uint32(_consts[49])))
	ry = int32(uint32(rx)>>(uint(aG)%32)) ^ I9
	Ja = int32(*(*uint8)(unsafe.Add(a, uint32(aF+4))))
	Jb = *(*int32)(unsafe.Add(a, uint32((Ja^ry)&bO<<(uint(ba)%32))+uint32(_consts[49])))
	rz = int32(uint32(ry)>>(uint(aG)%32)) ^ Jb
	Jc = int32(*(*uint8)(unsafe.Add(a, uint32(aF+5))))
	Jd = *(*int32)(unsafe.Add(a, uint32((Jc^rz)&bO<<(uint(ba)%32))+uint32(_consts[49])))
	rA = int32(uint32(rz)>>(uint(aG)%32)) ^ Jd
	Je = int32(*(*uint8)(unsafe.Add(a, uint32(aF+6))))
	Jf = *(*int32)(unsafe.Add(a, uint32((Je^rA)&bO<<(uint(ba)%32))+uint32(_consts[49])))
	rB = int32(uint32(rA)>>(uint(aG)%32)) ^ Jf
	rC = 7
	Jg = int32(*(*uint8)(unsafe.Add(a, uint32(aF+rC))))
	Jh = *(*int32)(unsafe.Add(a, uint32((Jg^rB)&bO<<(uint(ba)%32))+uint32(_consts[49])))
	rD = int32(uint32(rB)>>(uint(aG)%32)) ^ Jh
	rE = aF + aG
	g7 = ru - aG
	if uint32(rC) < uint32(g7) {
		aF = rE
		ru = g7
		g6 = rD
		goto ev
	}
	bP = rE
	bQ = g7
	eS = rD
	goto b4
bR:
	Jy = *(*int32)(unsafe.Add(a, uint32(b)+12))
	rH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(Jy) < uint32(rH+2) {
		goto ew
	}
	he = rH
ex:
	rL = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = he + rL
	JH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	JI = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*uint8)(unsafe.Add(a, uint32(JH+he))) = uint8(JI)
	rM = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = rM + rL
	JJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	JK = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	JL = int32(uint32(JK) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(rM+JJ))) = uint8(JL)
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	goto bS
ew:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Fn13298(m, bb)
	a = m.M
	rI = *(*int32)(unsafe.Add(a, uint32(bb)+20))
	rJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(rI) < uint32(rJ) {
		goto ey
	}
	aH = rJ
ez:
	if aH == 0 {
		goto aD
	}
	if aH != 0 {
		goto eA
	}
eB:
	JB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = JB + aH
	JC = *(*int32)(unsafe.Add(a, uint32(bb)+16))
	*(*int32)(unsafe.Add(a, uint32(bb)+16)) = JC + aH
	JD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = JD + aH
	JE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = JE - aH
	rK = *(*int32)(unsafe.Add(a, uint32(bb)+20))
	*(*int32)(unsafe.Add(a, uint32(bb)+20)) = rK - aH
	if rK != aH {
		goto aD
	}
	JF = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	*(*int32)(unsafe.Add(a, uint32(bb)+16)) = JF
aD:
	JG = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if JG != 0 {
		goto bO
	}
	he = 0
	goto ex
ey:
	aH = rI
	goto ez
eA:
	Jz = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	JA = *(*int32)(unsafe.Add(a, uint32(bb)+16))
	base.MemoryCopy(m, Jz, JA, aH)
	goto eB
bT:
	aI = rN
	goto bU
bV:
	JM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	JN = *(*int32)(unsafe.Add(a, uint32(bc)+16))
	base.MemoryCopy(m, JM, JN, aI)
	goto bW
bh:
	P = 0
	goto a
bi:
	JX = Fn13283(m, c, ah)
	a = m.M
	cO = JX
	goto C
n:
	sv = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if 259 <= uint32(sv) {
		goto eC
	}
	Fn13280(m, c)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if ah != 0 {
		goto aE
	}
	if 259 <= uint32(eU) {
		goto aE
	}
	dH = 0
x:
	cO = dH
	goto C
B:
	JZ = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if JZ != 0 {
		goto aF
	}
	Fn13280(m, c)
	a = m.M
	J0 = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if J0 != 0 {
		goto aF
	}
	if ah != 0 {
		goto eD
	}
	dE = 0
y:
	cO = dE
	goto C
eD:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[47]))) = 0
	if ah == 4 {
		goto eE
	}
	KP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[54])))
	if KP == 0 {
		goto aG
	}
	hi = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 <= hi {
		goto eF
	}
	sk = 0
eG:
	KR = *(*int32)(unsafe.Add(a, uint32(c)+108))
	Fn13299(m, c, sk, KR-hi, 0)
	a = m.M
	KS = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = KS
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(bf)+28))
	sl = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[43])))
	if sl == 16 {
		goto eH
	}
	if sl < 8 {
		goto eI
	}
	sq = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = sq + 1
	KX = *(*int32)(unsafe.Add(a, uint32(k)+8))
	KY = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[44]))))
	*(*uint8)(unsafe.Add(a, uint32(sq+KX))) = uint8(KY)
	KZ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[48]))))
	*(*uint16)(unsafe.Add(a, uint32(k)+uint32(_consts[44]))) = uint16(KZ)
	K0 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[43])))
	sr = K0 - 8
eJ:
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[43]))) = sr
eI:
	ss = *(*int32)(unsafe.Add(a, uint32(k)+20))
	st = *(*int32)(unsafe.Add(a, uint32(bf)+16))
	if uint32(ss) < uint32(st) {
		goto eK
	}
	aL = st
eL:
	if aL == 0 {
		goto aH
	}
	if aL != 0 {
		goto eM
	}
eN:
	K3 = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = K3 + aL
	K4 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = K4 + aL
	K5 = *(*int32)(unsafe.Add(a, uint32(bf)+20))
	*(*int32)(unsafe.Add(a, uint32(bf)+20)) = K5 + aL
	K6 = *(*int32)(unsafe.Add(a, uint32(bf)+16))
	*(*int32)(unsafe.Add(a, uint32(bf)+16)) = K6 - aL
	su = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = su - aL
	if aL != su {
		goto aH
	}
	K7 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = K7
aH:
	K8 = *(*int32)(unsafe.Add(a, uint32(c)))
	K9 = *(*int32)(unsafe.Add(a, uint32(K8)+16))
	if K9 != 0 {
		goto aG
	}
	dE = 0
	goto y
eO:
	dE = 0
	goto y
aF:
	hf = 0
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = hf
	J1 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	J2 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	rR = int32(*(*uint8)(unsafe.Add(a, uint32(J1+J2))))
	rS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[54])))
	cL = 1
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[54]))) = rS + cL
	J3 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[55])))
	*(*uint8)(unsafe.Add(a, uint32(rS+J3))) = uint8(hf)
	rT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[54]))) = rT + cL
	J4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[55])))
	*(*uint8)(unsafe.Add(a, uint32(rT+J4))) = uint8(hf)
	rU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[54]))) = rU + cL
	J5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[55])))
	*(*uint8)(unsafe.Add(a, uint32(rU+J5))) = uint8(rR)
	rV = c + 148 + rR<<2
	J6 = int32(*(*uint16)(unsafe.Add(a, uint32(rV))))
	J7 = J6 + cL
	*(*uint16)(unsafe.Add(a, uint32(rV))) = uint16(J7)
	J8 = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = J8 - cL
	J9 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	rW = J9 + cL
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = rW
	Ka = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[54])))
	Kb = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[56])))
	if Ka != Kb {
		goto B
	}
	hg = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 <= hg {
		goto eP
	}
	rX = 0
eQ:
	Fn13299(m, c, rX, rW-hg, 0)
	a = m.M
	Kd = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = Kd
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	i = *(*int32)(unsafe.Add(a, uint32(bd)+28))
	rY = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[43])))
	if rY == 16 {
		goto eR
	}
	if rY < 8 {
		goto eS
	}
	r3 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = r3 + 1
	Ki = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Kj = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[44]))))
	*(*uint8)(unsafe.Add(a, uint32(r3+Ki))) = uint8(Kj)
	Kk = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[48]))))
	*(*uint16)(unsafe.Add(a, uint32(i)+uint32(_consts[44]))) = uint16(Kk)
	Kl = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[43])))
	r4 = Kl - 8
eT:
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[43]))) = r4
eS:
	r5 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	r6 = *(*int32)(unsafe.Add(a, uint32(bd)+16))
	if uint32(r5) < uint32(r6) {
		goto eU
	}
	aJ = r6
eV:
	if aJ == 0 {
		goto aI
	}
	if aJ != 0 {
		goto eW
	}
eX:
	Ko = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = Ko + aJ
	Kp = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = Kp + aJ
	Kq = *(*int32)(unsafe.Add(a, uint32(bd)+20))
	*(*int32)(unsafe.Add(a, uint32(bd)+20)) = Kq + aJ
	Kr = *(*int32)(unsafe.Add(a, uint32(bd)+16))
	*(*int32)(unsafe.Add(a, uint32(bd)+16)) = Kr - aJ
	r7 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = r7 - aJ
	if aJ != r7 {
		goto aI
	}
	Ks = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = Ks
aI:
	Kt = *(*int32)(unsafe.Add(a, uint32(c)))
	Ku = *(*int32)(unsafe.Add(a, uint32(Kt)+16))
	if Ku != 0 {
		goto B
	}
	goto eO
eP:
	Kc = *(*int32)(unsafe.Add(a, uint32(c)+56))
	rX = Kc + hg
	goto eQ
eR:
	rZ = *(*int32)(unsafe.Add(a, uint32(i)+20))
	r0 = 1
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = rZ + r0
	Ke = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Kf = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[44]))))
	*(*uint8)(unsafe.Add(a, uint32(rZ+Ke))) = uint8(Kf)
	r1 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = r1 + r0
	Kg = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Kh = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[48]))))
	*(*uint8)(unsafe.Add(a, uint32(r1+Kg))) = uint8(Kh)
	r2 = 0
	*(*uint16)(unsafe.Add(a, uint32(i)+uint32(_consts[44]))) = uint16(r2)
	r4 = r2
	goto eT
eU:
	aJ = r5
	goto eV
eW:
	Km = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	Kn = *(*int32)(unsafe.Add(a, uint32(i)+16))
	base.MemoryCopy(m, Km, Kn, aJ)
	goto eX
eE:
	hh = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 <= hh {
		goto eY
	}
	r8 = 0
eZ:
	Kw = *(*int32)(unsafe.Add(a, uint32(c)+108))
	Fn13299(m, c, r8, Kw-hh, 1)
	a = m.M
	Kx = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = Kx
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(be)+28))
	r9 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[43])))
	if r9 == 16 {
		goto e0
	}
	if r9 < 8 {
		goto e1
	}
	se = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = se + 1
	KC = *(*int32)(unsafe.Add(a, uint32(j)+8))
	KD = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[44]))))
	*(*uint8)(unsafe.Add(a, uint32(se+KC))) = uint8(KD)
	KE = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[48]))))
	*(*uint16)(unsafe.Add(a, uint32(j)+uint32(_consts[44]))) = uint16(KE)
	KF = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[43])))
	sf = KF - 8
e2:
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[43]))) = sf
e1:
	sg = *(*int32)(unsafe.Add(a, uint32(j)+20))
	sh = *(*int32)(unsafe.Add(a, uint32(be)+16))
	if uint32(sg) < uint32(sh) {
		goto e3
	}
	aK = sh
e4:
	if aK == 0 {
		goto aJ
	}
	if aK != 0 {
		goto e5
	}
e6:
	KI = *(*int32)(unsafe.Add(a, uint32(be)+12))
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = KI + aK
	KJ = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = KJ + aK
	KK = *(*int32)(unsafe.Add(a, uint32(be)+20))
	*(*int32)(unsafe.Add(a, uint32(be)+20)) = KK + aK
	KL = *(*int32)(unsafe.Add(a, uint32(be)+16))
	*(*int32)(unsafe.Add(a, uint32(be)+16)) = KL - aK
	si = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = si - aK
	if aK != si {
		goto aJ
	}
	KM = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = KM
aJ:
	KN = *(*int32)(unsafe.Add(a, uint32(c)))
	KO = *(*int32)(unsafe.Add(a, uint32(KN)+16))
	if KO != 0 {
		goto e7
	}
	sj = 2
e8:
	dE = sj
	goto y
eY:
	Kv = *(*int32)(unsafe.Add(a, uint32(c)+56))
	r8 = Kv + hh
	goto eZ
e0:
	sa = *(*int32)(unsafe.Add(a, uint32(j)+20))
	sb = 1
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = sa + sb
	Ky = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Kz = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[44]))))
	*(*uint8)(unsafe.Add(a, uint32(sa+Ky))) = uint8(Kz)
	sc = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = sc + sb
	KA = *(*int32)(unsafe.Add(a, uint32(j)+8))
	KB = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[48]))))
	*(*uint8)(unsafe.Add(a, uint32(sc+KA))) = uint8(KB)
	sd = 0
	*(*uint16)(unsafe.Add(a, uint32(j)+uint32(_consts[44]))) = uint16(sd)
	sf = sd
	goto e2
e3:
	aK = sg
	goto e4
e5:
	KG = *(*int32)(unsafe.Add(a, uint32(be)+12))
	KH = *(*int32)(unsafe.Add(a, uint32(j)+16))
	base.MemoryCopy(m, KG, KH, aK)
	goto e6
e7:
	sj = 3
	goto e8
aG:
	dE = 1
	goto y
eF:
	KQ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	sk = KQ + hi
	goto eG
eH:
	sm = *(*int32)(unsafe.Add(a, uint32(k)+20))
	sn = 1
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = sm + sn
	KT = *(*int32)(unsafe.Add(a, uint32(k)+8))
	KU = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[44]))))
	*(*uint8)(unsafe.Add(a, uint32(sm+KT))) = uint8(KU)
	so = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = so + sn
	KV = *(*int32)(unsafe.Add(a, uint32(k)+8))
	KW = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[48]))))
	*(*uint8)(unsafe.Add(a, uint32(so+KV))) = uint8(KW)
	sp = 0
	*(*uint16)(unsafe.Add(a, uint32(k)+uint32(_consts[44]))) = uint16(sp)
	sr = sp
	goto eJ
eK:
	aL = ss
	goto eL
eM:
	K1 = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	K2 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	base.MemoryCopy(m, K1, K2, aL)
	goto eN
e9:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[47]))) = 0
	if ah == 4 {
		goto fa
	}
	Mq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[54])))
	if Mq == 0 {
		goto aK
	}
	hq = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 <= hq {
		goto fb
	}
	tl = 0
fc:
	Ms = *(*int32)(unsafe.Add(a, uint32(c)+108))
	Fn13299(m, c, tl, Ms-hq, 0)
	a = m.M
	Mt = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = Mt
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(bi)+28))
	tm = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[43])))
	if tm == 16 {
		goto fd
	}
	if tm < 8 {
		goto fe
	}
	tr = *(*int32)(unsafe.Add(a, uint32(o)+20))
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = tr + 1
	My = *(*int32)(unsafe.Add(a, uint32(o)+8))
	Mz = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[44]))))
	*(*uint8)(unsafe.Add(a, uint32(tr+My))) = uint8(Mz)
	MA = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[48]))))
	*(*uint16)(unsafe.Add(a, uint32(o)+uint32(_consts[44]))) = uint16(MA)
	MB = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[43])))
	ts = MB - 8
ff:
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[43]))) = ts
fe:
	tt = *(*int32)(unsafe.Add(a, uint32(o)+20))
	tu = *(*int32)(unsafe.Add(a, uint32(bi)+16))
	if uint32(tt) < uint32(tu) {
		goto fg
	}
	aP = tu
fh:
	if aP == 0 {
		goto aL
	}
	if aP != 0 {
		goto fi
	}
fj:
	ME = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = ME + aP
	MF = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = MF + aP
	MG = *(*int32)(unsafe.Add(a, uint32(bi)+20))
	*(*int32)(unsafe.Add(a, uint32(bi)+20)) = MG + aP
	MH = *(*int32)(unsafe.Add(a, uint32(bi)+16))
	*(*int32)(unsafe.Add(a, uint32(bi)+16)) = MH - aP
	tv = *(*int32)(unsafe.Add(a, uint32(o)+20))
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = tv - aP
	if aP != tv {
		goto aL
	}
	MI = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = MI
aL:
	MJ = *(*int32)(unsafe.Add(a, uint32(c)))
	MK = *(*int32)(unsafe.Add(a, uint32(MJ)+16))
	if MK != 0 {
		goto aK
	}
	dH = 0
	goto x
fk:
	dH = 0
	goto x
aM:
	ho = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 <= ho {
		goto fl
	}
	sY = 0
fm:
	Fn13299(m, c, sY, sX-ho, 0)
	a = m.M
	LL = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = LL
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(bg)+28))
	sZ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[43])))
	if sZ == 16 {
		goto fn
	}
	if sZ < 8 {
		goto fo
	}
	s4 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = s4 + 1
	LQ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	LR = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[44]))))
	*(*uint8)(unsafe.Add(a, uint32(s4+LQ))) = uint8(LR)
	LS = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[48]))))
	*(*uint16)(unsafe.Add(a, uint32(l)+uint32(_consts[44]))) = uint16(LS)
	LT = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[43])))
	s5 = LT - 8
fp:
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[43]))) = s5
fo:
	s6 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	s7 = *(*int32)(unsafe.Add(a, uint32(bg)+16))
	if uint32(s6) < uint32(s7) {
		goto fq
	}
	aN = s7
fr:
	if aN == 0 {
		goto aN
	}
	if aN != 0 {
		goto fs
	}
ft:
	LW = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = LW + aN
	LX = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = LX + aN
	LY = *(*int32)(unsafe.Add(a, uint32(bg)+20))
	*(*int32)(unsafe.Add(a, uint32(bg)+20)) = LY + aN
	LZ = *(*int32)(unsafe.Add(a, uint32(bg)+16))
	*(*int32)(unsafe.Add(a, uint32(bg)+16)) = LZ - aN
	s8 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = s8 - aN
	if aN != s8 {
		goto aN
	}
	L0 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = L0
aN:
	L2 = *(*int32)(unsafe.Add(a, uint32(c)))
	L3 = *(*int32)(unsafe.Add(a, uint32(L2)+16))
	if L3 != 0 {
		goto n
	}
	goto fk
aO:
	LA = *(*int32)(unsafe.Add(a, uint32(c)+56))
	sR = int32(*(*uint8)(unsafe.Add(a, uint32(LA+sQ))))
	cN = 1
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[54]))) = hn + cN
	LB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[55])))
	sS = 0
	*(*uint8)(unsafe.Add(a, uint32(LB+hn))) = uint8(sS)
	sT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[54]))) = sT + cN
	LC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[55])))
	*(*uint8)(unsafe.Add(a, uint32(sT+LC))) = uint8(sS)
	sU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[54]))) = sU + cN
	LD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[55])))
	*(*uint8)(unsafe.Add(a, uint32(sU+LD))) = uint8(sR)
	sV = c + 148 + sR<<2
	LE = int32(*(*uint16)(unsafe.Add(a, uint32(sV))))
	LF = LE + cN
	*(*uint16)(unsafe.Add(a, uint32(sV))) = uint16(LF)
	LG = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = LG - cN
	LH = *(*int32)(unsafe.Add(a, uint32(c)+108))
	sW = LH + cN
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = sW
	LI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[54])))
	LJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[56])))
	if LI != LJ {
		goto n
	}
	sX = sW
	goto aM
l:
	Lz = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[54])))
	sQ = dG
	hn = Lz
	goto aO
aP:
	if aM == 0 {
		dG = aM
		goto l
	}
	sx = *(*int32)(unsafe.Add(a, uint32(c)+56))
	dF = sx + aM
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(dF-1))))
	Lb = int32(*(*uint8)(unsafe.Add(a, uint32(dF))))
	if ai != Lb {
		dG = aM
		goto l
	}
	Lc = int32(*(*uint8)(unsafe.Add(a, uint32(dF)+1)))
	if ai != Lc {
		dG = aM
		goto l
	}
	Ld = int32(*(*uint8)(unsafe.Add(a, uint32(dF)+2)))
	if ai != Ld {
		dG = aM
		goto l
	}
	hk = sx
	hl = 2
fu:
	bS = aM + hk
	sy = bS + 3
	Le = int32(*(*uint8)(unsafe.Add(a, uint32(sy))))
	if ai != Le {
		bT = sy
		goto k
	}
	sz = bS + 4
	Lf = int32(*(*uint8)(unsafe.Add(a, uint32(sz))))
	if ai != Lf {
		bT = sz
		goto k
	}
	sA = bS + 5
	Lg = int32(*(*uint8)(unsafe.Add(a, uint32(sA))))
	if ai != Lg {
		bT = sA
		goto k
	}
	sB = bS + 6
	Lh = int32(*(*uint8)(unsafe.Add(a, uint32(sB))))
	if ai != Lh {
		bT = sB
		goto k
	}
	sC = bS + 7
	Li = int32(*(*uint8)(unsafe.Add(a, uint32(sC))))
	if ai != Li {
		bT = sC
		goto k
	}
	sD = bS + 8
	Lj = int32(*(*uint8)(unsafe.Add(a, uint32(sD))))
	if ai != Lj {
		bT = sD
		goto k
	}
	sE = bS + 9
	Lk = int32(*(*uint8)(unsafe.Add(a, uint32(sE))))
	if ai != Lk {
		bT = sE
		goto k
	}
	sF = hk + 8
	Ll = int32(*(*uint8)(unsafe.Add(a, uint32(bS+10))))
	if Ll == ai {
		goto fv
	}
fw:
	bT = aM + sF + 2
k:
	sG = bT - (dF + 258) + 258
	if uint32(sG) < uint32(hj) {
		goto fx
	}
	eV = hj
fy:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = eV
	hm = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[54])))
	if uint32(eV) < 3 {
		sQ = aM
		hn = hm
		goto aO
	}
	cM = 1
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[54]))) = hm + cM
	Lm = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[55])))
	*(*uint8)(unsafe.Add(a, uint32(Lm+hm))) = uint8(cM)
	sH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[54]))) = sH + cM
	Ln = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[55])))
	sI = 0
	*(*uint8)(unsafe.Add(a, uint32(sH+Ln))) = uint8(sI)
	sJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[54]))) = sJ + cM
	Lo = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[55])))
	sK = eV - 3
	*(*uint8)(unsafe.Add(a, uint32(sJ+Lo))) = uint8(sK)
	sL = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = sI
	Lp = int32(*(*uint8)(unsafe.Add(a, uint32(sK&255)+uint32(_consts[57]))))
	sM = 2
	sN = c + 1176 + Lp<<(uint(sM)%32)
	Lq = int32(*(*uint16)(unsafe.Add(a, uint32(sN))))
	Lr = Lq + cM
	*(*uint16)(unsafe.Add(a, uint32(sN))) = uint16(Lr)
	Ls = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	sO = c + 2440 + Ls<<(uint(sM)%32)
	Lt = int32(*(*uint16)(unsafe.Add(a, uint32(sO))))
	Lu = Lt + cM
	*(*uint16)(unsafe.Add(a, uint32(sO))) = uint16(Lu)
	Lv = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = Lv - sL
	Lw = *(*int32)(unsafe.Add(a, uint32(c)+108))
	sP = sL + Lw
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = sP
	Lx = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[54])))
	Ly = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[56])))
	if Lx != Ly {
		goto n
	}
	sX = sP
	goto aM
eC:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 0
	La = *(*int32)(unsafe.Add(a, uint32(c)+108))
	hj = sv
	aM = La
	goto aP
aE:
	if eU == 0 {
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 0
	sw = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if uint32(eU) < 3 {
		dG = sw
		goto l
	}
	hj = eU
	aM = sw
	goto aP
fv:
	if uint32(hl) < 250 {
		hk = sF
		hl = hl + 8
		goto fu
	}
	goto fw
fx:
	eV = sG
	goto fy
fl:
	LK = *(*int32)(unsafe.Add(a, uint32(c)+56))
	sY = LK + ho
	goto fm
fn:
	s0 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	s1 = 1
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = s0 + s1
	LM = *(*int32)(unsafe.Add(a, uint32(l)+8))
	LN = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[44]))))
	*(*uint8)(unsafe.Add(a, uint32(s0+LM))) = uint8(LN)
	s2 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = s2 + s1
	LO = *(*int32)(unsafe.Add(a, uint32(l)+8))
	LP = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[48]))))
	*(*uint8)(unsafe.Add(a, uint32(s2+LO))) = uint8(LP)
	s3 = 0
	*(*uint16)(unsafe.Add(a, uint32(l)+uint32(_consts[44]))) = uint16(s3)
	s5 = s3
	goto fp
fq:
	aN = s6
	goto fr
fs:
	LU = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	LV = *(*int32)(unsafe.Add(a, uint32(l)+16))
	base.MemoryCopy(m, LU, LV, aN)
	goto ft
fa:
	hp = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 <= hp {
		goto fz
	}
	s9 = 0
fA:
	L7 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	Fn13299(m, c, s9, L7-hp, 1)
	a = m.M
	L8 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = L8
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(bh)+28))
	ta = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[43])))
	if ta == 16 {
		goto fB
	}
	if ta < 8 {
		goto fC
	}
	tf = *(*int32)(unsafe.Add(a, uint32(n)+20))
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = tf + 1
	Md = *(*int32)(unsafe.Add(a, uint32(n)+8))
	Me = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[44]))))
	*(*uint8)(unsafe.Add(a, uint32(tf+Md))) = uint8(Me)
	Mf = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[48]))))
	*(*uint16)(unsafe.Add(a, uint32(n)+uint32(_consts[44]))) = uint16(Mf)
	Mg = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[43])))
	tg = Mg - 8
fD:
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[43]))) = tg
fC:
	th = *(*int32)(unsafe.Add(a, uint32(n)+20))
	ti = *(*int32)(unsafe.Add(a, uint32(bh)+16))
	if uint32(th) < uint32(ti) {
		goto fE
	}
	aO = ti
fF:
	if aO == 0 {
		goto aQ
	}
	if aO != 0 {
		goto fG
	}
fH:
	Mj = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = Mj + aO
	Mk = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = Mk + aO
	Ml = *(*int32)(unsafe.Add(a, uint32(bh)+20))
	*(*int32)(unsafe.Add(a, uint32(bh)+20)) = Ml + aO
	Mm = *(*int32)(unsafe.Add(a, uint32(bh)+16))
	*(*int32)(unsafe.Add(a, uint32(bh)+16)) = Mm - aO
	tj = *(*int32)(unsafe.Add(a, uint32(n)+20))
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = tj - aO
	if aO != tj {
		goto aQ
	}
	Mn = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = Mn
aQ:
	Mo = *(*int32)(unsafe.Add(a, uint32(c)))
	Mp = *(*int32)(unsafe.Add(a, uint32(Mo)+16))
	if Mp != 0 {
		goto fI
	}
	tk = 2
fJ:
	dH = tk
	goto x
fz:
	L6 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	s9 = L6 + hp
	goto fA
fB:
	tb = *(*int32)(unsafe.Add(a, uint32(n)+20))
	tc = 1
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = tb + tc
	L9 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	Ma = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[44]))))
	*(*uint8)(unsafe.Add(a, uint32(tb+L9))) = uint8(Ma)
	td = *(*int32)(unsafe.Add(a, uint32(n)+20))
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = td + tc
	Mb = *(*int32)(unsafe.Add(a, uint32(n)+8))
	Mc = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[48]))))
	*(*uint8)(unsafe.Add(a, uint32(td+Mb))) = uint8(Mc)
	te = 0
	*(*uint16)(unsafe.Add(a, uint32(n)+uint32(_consts[44]))) = uint16(te)
	tg = te
	goto fD
fE:
	aO = th
	goto fF
fG:
	Mh = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	Mi = *(*int32)(unsafe.Add(a, uint32(n)+16))
	base.MemoryCopy(m, Mh, Mi, aO)
	goto fH
fI:
	tk = 3
	goto fJ
aK:
	dH = 1
	goto x
fb:
	Mr = *(*int32)(unsafe.Add(a, uint32(c)+56))
	tl = Mr + hq
	goto fc
fd:
	tn = *(*int32)(unsafe.Add(a, uint32(o)+20))
	to = 1
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = tn + to
	Mu = *(*int32)(unsafe.Add(a, uint32(o)+8))
	Mv = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[44]))))
	*(*uint8)(unsafe.Add(a, uint32(tn+Mu))) = uint8(Mv)
	tp = *(*int32)(unsafe.Add(a, uint32(o)+20))
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = tp + to
	Mw = *(*int32)(unsafe.Add(a, uint32(o)+8))
	Mx = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[48]))))
	*(*uint8)(unsafe.Add(a, uint32(tp+Mw))) = uint8(Mx)
	tq = 0
	*(*uint16)(unsafe.Add(a, uint32(o)+uint32(_consts[44]))) = uint16(tq)
	ts = tq
	goto ff
fg:
	aP = tt
	goto fh
fi:
	MC = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	MD = *(*int32)(unsafe.Add(a, uint32(o)+16))
	base.MemoryCopy(m, MC, MD, aP)
	goto fj
bj:
	return 0
bk:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 666
	goto bl
bm:
	MO = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	if MO != 0 {
		aj = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = -1
	P = 0
	goto a
bn:
	MP = int32(*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[44]))))
	hr = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[43])))
	hs = int32(int64(MP) | int64(int32(2)<<(uint(hr)%32)))
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[44]))) = uint16(hs)
	if 14 <= hr {
		goto fK
	}
	ht = hs
	eW = hr + 3
fL:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[43]))) = eW
	if 10 <= eW {
		goto fM
	}
	hu = ht
	eX = eW + 7
fN:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[43]))) = eX
	if eX == 16 {
		goto fO
	}
	if eX < 8 {
		goto fP
	}
	tJ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = tJ + 1
	M0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(tJ+M0))) = uint8(hu)
	M1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[48]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[44]))) = uint16(M1)
	M2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[43])))
	tK = M2 - 8
fQ:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[43]))) = tK
fP:
	goto o
fK:
	tw = *(*int32)(unsafe.Add(a, uint32(c)+20))
	tx = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = tw + tx
	MQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(tw+MQ))) = uint8(hs)
	ty = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ty + tx
	MR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	MS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[48]))))
	*(*uint8)(unsafe.Add(a, uint32(ty+MR))) = uint8(MS)
	tz = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[43])))
	tA = int32(base.Ui32(int32(2)) >> (uint(16-tz) % 32))
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[44]))) = uint16(tA)
	ht = tA
	eW = tz - 13
	goto fL
fM:
	tB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	tC = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = tB + tC
	MT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(tB+MT))) = uint8(ht)
	tD = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = tD + tC
	MU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	MV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[48]))))
	*(*uint8)(unsafe.Add(a, uint32(tD+MU))) = uint8(MV)
	tE = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[44]))) = uint16(tE)
	MW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[43])))
	hu = tE
	eX = MW - 9
	goto fN
fO:
	tF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	tG = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = tF + tG
	MX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(tF+MX))) = uint8(hu)
	tH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = tH + tG
	MY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	MZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[48]))))
	*(*uint8)(unsafe.Add(a, uint32(tH+MY))) = uint8(MZ)
	tI = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[44]))) = uint16(tI)
	tK = tI
	goto fQ
bo:
	M3 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[44]))))
	tL = int32(int64(M3) | int64(eY<<(uint(eZ)%32)))
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[44]))) = uint16(tL)
	tM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	tN = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = tM + tN
	M4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(tM+M4))) = uint8(tL)
	tO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = tO + tN
	M5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	M6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[48]))))
	*(*uint8)(unsafe.Add(a, uint32(tO+M5))) = uint8(M6)
	tP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[43])))
	tQ = int32(base.Ui32(int32(0)) >> (uint(16-tP) % 32))
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[44]))) = uint16(tQ)
	hv = tQ
	e0 = tP - 13
	goto bp
bq:
	tS = *(*int32)(unsafe.Add(a, uint32(c)+20))
	tT = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = tS + tT
	M8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(tS+M8))) = uint8(hv)
	tU = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = tU + tT
	M9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Na = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[48]))))
	*(*uint8)(unsafe.Add(a, uint32(tU+M9))) = uint8(Na)
	goto O
br:
	base.MemoryFill(m, t0, int32(0), hx)
	goto bs
bt:
	aQ = t1
	goto bu
bv:
	Nn = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	No = *(*int32)(unsafe.Add(a, uint32(bj)+16))
	base.MemoryCopy(m, Nn, No, aQ)
	goto bw
bF:
	P = 0
	goto a
bG:
	t5 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cr = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = t5 + cr
	Nv = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*uint8)(unsafe.Add(a, uint32(t5+Nv))) = uint8(hA)
	t6 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = t6 + cr
	Nw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Nx = *(*int32)(unsafe.Add(a, uint32(O)+48))
	t7 = 8
	Ny = int32(uint32(Nx) >> (uint(t7) % 32))
	*(*uint8)(unsafe.Add(a, uint32(t6+Nw))) = uint8(Ny)
	t8 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = t8 + cr
	Nz = *(*int32)(unsafe.Add(a, uint32(d)+8))
	NA = int32(*(*uint16)(unsafe.Add(a, uint32(O)+50)))
	*(*uint8)(unsafe.Add(a, uint32(t8+Nz))) = uint8(NA)
	t9 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = t9 + cr
	NB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	NC = int32(*(*uint8)(unsafe.Add(a, uint32(O)+51)))
	*(*uint8)(unsafe.Add(a, uint32(t9+NB))) = uint8(NC)
	ua = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ua + cr
	ND = *(*int32)(unsafe.Add(a, uint32(d)+8))
	NE = *(*int32)(unsafe.Add(a, uint32(O)+8))
	*(*uint8)(unsafe.Add(a, uint32(ua+ND))) = uint8(NE)
	ub = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ub + cr
	NF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	NG = *(*int32)(unsafe.Add(a, uint32(O)+8))
	NH = int32(uint32(NG) >> (uint(t7) % 32))
	*(*uint8)(unsafe.Add(a, uint32(ub+NF))) = uint8(NH)
	uc = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = uc + cr
	NI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	NJ = int32(*(*uint16)(unsafe.Add(a, uint32(O)+10)))
	*(*uint8)(unsafe.Add(a, uint32(uc+NI))) = uint8(NJ)
	NK = int32(*(*uint8)(unsafe.Add(a, uint32(O)+11)))
	uh = NK
	goto bH
bI:
	aR = uj
	goto bJ
bK:
	NS = *(*int32)(unsafe.Add(a, uint32(O)+12))
	NT = *(*int32)(unsafe.Add(a, uint32(bk)+16))
	base.MemoryCopy(m, NS, NT, aR)
	goto bL
bM:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0 - um
	goto bN
}
func Fn14023(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var T, gq, gr, gs, gt, gu, cu, gv, gw, gx, gy, gz, gA, cv, gB, gC int32
	var gD, gE, cw, gF, gG, gH, gI, gJ, cx, gK, gL, gM, gN, gO, gP, cy int32
	var aj, gQ, d, cz, gR, cA, gS, gT, gU, gV, t, gW, gX, cB, gY, cC int32
	var gZ, g0, cD, g1, g2, g3, g4, g5, g6, aV, cE, cF, g7, cG, g8, cH int32
	var g9, aW, ha, hb, hc, cI, hd, he, hf, cJ, hg, hh, cK, hi, hj, cL int32
	var hk, hl, cM, hm, hn, aX, cN, ho, hp, cO, cP, hq, hr, hs, ht, k int32
	var hu, hv, hw, hx, aY, hy, b, hz, hA, hB, aZ, hC, cQ, hD, hE, cR int32
	var cS, cT, cU, r, a0, a1, hF, U, ak, cV, cW, hG, cX, hH, cY, hI int32
	var hJ, a2, a3, a4, cZ, hK, hL, c0, c1, hM, hN, a5, hO, c2, a6, al int32
	var hP, hQ, hR, J, hS, c3, a7, V, am, c4, hT, hU, hV, an, hW, hX int32
	var a8, hY, c5, hZ, h0, c6, h1, h2, h3, a9, h4, h5, h6, h7, h8, ba int32
	var h9, D, ia, ib, ic, bb, id, W, c7, ie, ig, c8, c9, ih, ii, ao int32
	var ij, ik, bc, il, da, db, im, in, io, ip, dc, iq, ir, is, it, iu int32
	var iv, X, ap, iw, ix, iy, iz, iA, bd, iB, iC, dd, iD, de, iE, iF int32
	var be, iG, iH, df, iI, iJ, iK, iL, iM, iN, iO, bf, dg, dh, iP, di int32
	var iQ, Y, iR, iS, iT, bg, iU, iV, iW, iX, dj, iY, dk, iZ, bh, i0 int32
	var i1, i2, dl, i3, i4, i5, dm, i6, i7, aq, dn, bi, i8, do, dp, dq int32
	var dr, ds, dt, i9, bj, bk, ja, jb, jc, du, jd, je, K, jf, Z, jg int32
	var ar, dv, jh, ji, dw, jj, jk, as, at, au, dx, jl, jm, jn, jo, bl int32
	var jp, e, f, jq, jr, js, dy, jt, c, ju, u, dz, dA, bm, jv, jw int32
	var aa, jx, jy, dB, jz, dC, jA, jB, dD, jC, jD, jE, jF, dE, jG, dF int32
	var jH, jI, dG, jJ, jK, jL, dH, jM, jN, jO, jP, jQ, ab, jR, jS, jT int32
	var dI, jU, jV, jW, dJ, jX, jY, jZ, j0, j1, j2, j3, j4, j5, dK, j6 int32
	var j7, j8, j9, dL, ka, bn, kb, kc, kd, ke, dM, kf, kg, dN, kh, dO int32
	var ki, kj, kk, dP, bo, bp, kl, km, ac, dQ, kn, ko, dR, kp, dS, bq int32
	var kq, kr, dT, dU, br, av, ks, kt, dV, ku, kv, bs, kw, kx, dW, ky int32
	var kz, kA, kB, dX, kC, kD, v, kE, kF, kG, kH, kI, dY, kJ, kK, kL int32
	var kM, kN, kO, dZ, kP, kQ, kR, kS, kT, kU, kV, kW, d0, kX, kY, d1 int32
	var kZ, k0, bt, d2, L, d3, aw, bu, k1, k2, d4, k3, k4, k5, k6, d5 int32
	var k7, k8, w, k9, la, lb, lc, ld, d6, le, lf, lg, lh, li, lj, d7 int32
	var lk, ll, lm, ln, lo, lp, lq, lr, d8, bv, ls, lt, d9, bw, bx, ax int32
	var lu, lv, ea, lw, x, lx, ly, lz, eb, lA, N, by, lB, h, ec, ed int32
	var ay, az, lC, lD, O, P, j, bz, ee, bA, ef, ad, ae, eg, eh, bB int32
	var ei, ej, bC, ek, el, em, en, eo, aA, lE, ep, bD, eq, bE, er, bF int32
	var es, et, eu, ev, ew, aB, ex, lF, aC, ey, ez, bG, bH, aD, eA, eB int32
	var lG, aE, eC, eD, lH, aF, eE, eF, eG, eH, af, eI, lI, aG, eJ, bI int32
	var bJ, aH, eK, eL, lJ, aI, eM, eN, lK, aJ, eO, eP, eQ, E, eR, lL int32
	var lM, lN, lO, eS, lP, lQ, lR, lS, lT, eT, lU, lV, lW, lX, eU, lY int32
	var i, eV, lZ, l2, l3, l4, l5, l6, l7, l8, l9, Q, ma, eW, eX, eY int32
	var aK, ag, mb, l, mc, md, me, mf, mg, aL, mh, mi, mj, mk, F, G int32
	var ml, mm, g, bK, bL, bM, mn, eZ, mo, bN, aM, e0, e1, e2, bO, e3 int32
	var e4, bP, bQ, e5, e6, bR, bS, e7, bT, bU, e8, bV, bW, e9, fa, fb int32
	var fc, fd, fe, ff, fg, mp, bX, fh, fi, bY, fj, bZ, b0, fk, b1, b2 int32
	var fl, b3, b4, fm, fn, b5, fo, aN, mq, mr, ms, b6, mt, fp, b7, b8 int32
	var fq, fr, fs, mu, ft, b9, ah, ca, fu, fv, mv, mw, fw, fx, fy, fz int32
	var fA, mx, my, fB, cb, cc, cd, mz, mA, ai, mB, n, fC, mC, fD, mD int32
	var ce, fE, fF, mE, mF, fG, mG, aO, mH, mI, R, mJ, mK, mL, cf, mM int32
	var mN, mO, mP, mQ, fH, mR, fI, mS, mT, mU, mV, mW, fJ, mX, o, mY int32
	var cg, ch, mZ, ci, m0, m1, fK, m2, cj, m3, fL, aP, m4, m5, ck, m6 int32
	var m7, m8, cl, m9, fM, na, fN, nb, nc, nd, ne, nf, ng, fO, nh, ni int32
	var nj, nk, fP, fQ, fR, nl, nm, y, z, nn, no, fS, fT, np, s, nq int32
	var fU, cm, nr, ns, fV, nt, fW, nu, nv, nw, nx, fX, ny, nz, fY, fZ int32
	var f0, nA, nB, cn, nC, f1, nD, nE, p, nF, nG, nH, co, nI, aQ, nJ int32
	var nK, nL, nM, f2, nN, nO, nP, nQ, nR, f3, nS, nT, nU, nV, nW, f4 int32
	var nX, nY, nZ, n0, n1, n2, n3, f5, n4, n5, n6, n7, A, B, n8, f6 int32
	var n9, oa, f7, ob, f8, f9, ga, S, oc, od, oe, gb, of, og, oh, H int32
	var oi, oj, ok, gc, ol, om, on, oo, op, oq, or, gd, os, aR, ot, aS int32
	var ou, aT, cp, ov, ow, ox, oy, oz, oA, oB, ge, oC, oD, oE, oF, oG int32
	var gf, oH, oI, oJ, oK, oL, oM, oN, oO, oP, oQ, C, oR, oS, gg, cq int32
	var gh, I, gi, gj, cr, cs, aU, oT, oU, gk, oV, oW, oX, gl, gm, oY int32
	var oZ, o0, gn, o1, ct, o2, o3, o4, o5, o6, o7, q, o8 int32
	var o9, pa, gp, pb, pc int64
	T = 0
	gq = m.G0
	m.G0 = gq - 32
	gr = m.G0
	if gr < T {
		goto P
	}
	gs = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	switch gs - 22 {
	case 0:
		goto Q
	default:
	case 8:
		goto R
	case 10:
		goto S
	case 11:
		goto T
	case 12:
		goto U
	case 13:
		goto V
	case 14:
		goto W
	case 26:
		goto X
	case 31:
		goto Y
	}
	Fn14959(m)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	Fn14960(m, 8977723, 1416, 8847405)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	cu = 0
	Fn13931(m, l0, 80, 786691, cu, cu)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	q = 0
d:
	o8 = m.G0
	m.G0 = o8 + 32
	return q
P:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	o6 = Fn13980(m, l0, l1)
	a = m.M
	o7 = m.ExcPending
	if o7 != 0 {
		goto a
	}
	q = o6
	goto d
W:
	o4 = Fn13982(m, l0, l1)
	a = m.M
	o5 = m.ExcPending
	if o5 != 0 {
		goto a
	}
	q = o4
	goto d
V:
	o2 = Fn13981(m, l0, l1)
	a = m.M
	o3 = m.ExcPending
	if o3 != 0 {
		goto a
	}
	q = o2
	goto d
U:
	gg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if gg == 0 {
		goto m
	}
	cq = gg - 1
	gh = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(gh))))
	if uint32(cq) < uint32(I) {
		goto m
	}
	gi = cq - I
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = gi
	gj = gh + 1
	cr = gj + I
	*(*int32)(unsafe.Add(a, uint32(l1))) = cr
	if I == cq {
		goto m
	}
	cs = gi - 1
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	if uint32(cs) < uint32(aU) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cs - aU
	*(*int32)(unsafe.Add(a, uint32(l1))) = aU + cr + 1
	if aU == cs {
		goto Z
	}
m:
	Fn14959(m)
	a = m.M
	oT = m.ExcPending
	if oT != 0 {
		goto a
	}
	Fn14960(m, 8977723, 4718, 8632048)
	a = m.M
	oU = m.ExcPending
	if oU != 0 {
		goto a
	}
	gk = 0
	Fn13931(m, l0, 50, 159, gk, gk)
	a = m.M
	oV = m.ExcPending
	if oV != 0 {
		goto a
	}
	ct = 0
x:
	q = ct
	goto d
T:
	oR = Fn13976(m, l0, l1)
	a = m.M
	oS = m.ExcPending
	if oS != 0 {
		goto a
	}
	q = oR
	goto d
S:
	jt = m.G0
	c = jt - 544
	m.G0 = c
	ju = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	u = *(*int32)(unsafe.Add(a, uint32(ju)+16))
	if u&456 != 0 {
		goto aa
	}
ab:
	if u&8 != 0 {
		goto ac
	}
	if u&65 != 0 {
		goto ad
	}
	if u&258 != 0 {
		goto ae
	}
	if u&132 != 0 {
		goto af
	}
	if u&32 != 0 {
		goto ag
	}
	if u&16 != 0 {
		goto ah
	}
	if u&512 != 0 {
		goto ai
	}
	Fn14959(m)
	a = m.M
	n9 = m.ExcPending
	if n9 != 0 {
		goto a
	}
	Fn14960(m, 8977723, 3790, 8845779)
	a = m.M
	oa = m.ExcPending
	if oa != 0 {
		goto a
	}
	f7 = 0
	Fn13931(m, l0, 80, 249, f7, f7)
	a = m.M
	ob = m.ExcPending
	if ob != 0 {
		goto a
	}
b:
	oO = *(*int32)(unsafe.Add(a, uint32(l0)+708))
	oP = *(*int32)(unsafe.Add(a, uint32(l0)+712))
	Fn15843(m, oO, oP, 8977723, 3797)
	a = m.M
	oQ = m.ExcPending
	if oQ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+708)) = 0
	C = 0
f:
	m.G0 = c + 544
	q = C
	goto d
R:
	gQ = m.G0
	d = gQ - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(l0)+2720))
	cA = *(*int32)(unsafe.Add(a, uint32(gR)+52))
	if cA != 0 {
		goto aj
	}
ak:
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2280)))
	switch gU {
	case 0:
		goto al
	default:
	case 2:
		goto am
	}
	Fn14959(m)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	Fn14960(m, 8977723, 3980, 8793278)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	aY = 0
	Fn13931(m, l0, 43, 247, aY, aY)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	e = 0
	f = aY
c:
	jq = *(*int32)(unsafe.Add(a, uint32(d)+28))
	Fn17028(m, jq)
	a = m.M
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	Fn16528(m, f)
	a = m.M
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	dy = e
an:
	m.G0 = d + 32
	q = dy
	goto d
Y:
	gy = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if gy != 0 {
		goto ao
	}
	gC = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if gC&-2 != 10 {
		goto ap
	}
	gG = Fn13702(m, l0+2708)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	if gG != 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = 12
	gL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	gM = *(*int32)(unsafe.Add(a, uint32(gL)+116))
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+8))
	gO = m.T0[gN].(func(*base.Module, int32, int32) int32)(m, l0, 161)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	if gO != 0 {
		goto ar
	}
	cy = 0
as:
	aj = cy
r:
	q = aj
	goto d
Q:
	gw = Fn14024(m, l0, l1)
	a = m.M
	gx = m.ExcPending
	if gx == 0 {
		q = gw
		goto d
	}
a:
	return 0
ao:
	Fn14959(m)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	Fn14960(m, 8977723, 4749, 8995158)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	cv = 0
	Fn13931(m, l0, 50, 159, cv, cv)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	aj = 0
	goto r
ap:
	Fn14959(m)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	Fn14960(m, 8977723, 4755, 8995158)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	cw = 0
	Fn13931(m, l0, 80, 786691, cw, cw)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	aj = 0
	goto r
aq:
	Fn14959(m)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	Fn14960(m, 8977723, 4764, 8995158)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	cx = 0
	Fn13931(m, l0, 10, 182, cx, cx)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	aj = 0
	goto r
ar:
	cy = 3
	goto as
aj:
	gS = *(*int32)(unsafe.Add(a, uint32(l0)+2728))
	m.T0[cA].(func(*base.Module, int32, int32))(m, gS, 0)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	goto ak
al:
	b = Fn16444(m)
	a = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	if b != 0 {
		goto at
	}
au:
	if b == 0 {
		goto av
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	hD = *(*int32)(unsafe.Add(a, uint32(cQ)+116))
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(hD)+40)))
	if hE&8 != 0 {
		goto k
	}
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if cR < 772 {
		goto k
	}
	if cR == 65536 {
		goto k
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cS == 0 {
		goto n
	}
	cT = cS - 1
	cU = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(cU))))
	if uint32(cT) < uint32(r) {
		goto n
	}
	a0 = cU + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = a0 + r
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cT - r
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+2624))
	if a1 == 0 {
		goto aw
	}
	hF = *(*int32)(unsafe.Add(a, uint32(l0)+2628))
	if hF != r {
		goto n
	}
	U = 0
	if r == U {
		goto ax
	}
	if r != 1 {
		goto ay
	}
	a4 = U
	cZ = U
az:
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(a0+a4))))
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(a1+a4))))
	c0 = cZ | (hK ^ hL)
aA:
	c1 = c0
aB:
	if c1 == 0 {
		goto k
	}
n:
	Fn14959(m)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	Fn14960(m, 8977723, 3995, 8793278)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	a5 = 0
	Fn13931(m, l0, 50, 282, a5, a5)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	e = a5
	f = b
	goto c
am:
	gV = m.G0
	t = gV - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 0
	gW = Fn13985(m, l0, l1, t+12)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	if gW == 0 {
		k = T
		goto e
	}
	cB = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if cB == 0 {
		goto aC
	}
	g2 = Fn13407(m, l0, cB)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	if 0 < g2 {
		goto y
	}
	Fn14959(m)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	Fn14960(m, 8977723, 3890, 8720095)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(l0)+1992))
	aV = 23326124
aD:
	cE = aV + 8
	cF = *(*int32)(unsafe.Add(a, uint32(aV+4)))
	if cF == 0 {
		goto aE
	}
	if g6 != cF {
		aV = cE
		goto aD
	}
aE:
	g7 = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = 0
	Fn13931(m, l0, g7, 134, cG, cG)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	k = T
e:
	hu = *(*int32)(unsafe.Add(a, uint32(t)+12))
	Fn15598(m, hu)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	m.G0 = t + 16
	dy = k
	goto an
y:
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	g9 = *(*int32)(unsafe.Add(a, uint32(l0)+2616))
	if g9 == 4 {
		goto aF
	}
	cJ = cH
aG:
	hg = *(*int32)(unsafe.Add(a, uint32(cJ)+672))
	Fn17028(m, hg)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	*(*int32)(unsafe.Add(a, uint32(cK)+672)) = 0
	hi = *(*int32)(unsafe.Add(a, uint32(cK)+676))
	Fn16460(m, hi, 219)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	*(*int32)(unsafe.Add(a, uint32(cL)+676)) = 0
	hk = *(*int32)(unsafe.Add(a, uint32(cL)+668))
	Fn15598(m, hk)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	hm = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(cM)+668)) = hm
	hn = *(*int32)(unsafe.Add(a, uint32(l0)+1992))
	*(*int32)(unsafe.Add(a, uint32(cM)+680)) = hn
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 0
	aX = 3
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ho = *(*int32)(unsafe.Add(a, uint32(cN)+116))
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(ho)+40)))
	if hp&8 != 0 {
		k = aX
		goto e
	}
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	if cO < 772 {
		k = aX
		goto e
	}
	if cO == 65536 {
		k = aX
		goto e
	}
	cP = 0
	hq = Fn13359(m, l0, 1)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	if hq == 0 {
		k = cP
		goto e
	}
	hs = Fn13530(m, l0, l0+1788, 64, l0+1852)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	if hs == 0 {
		k = cP
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[59]))) = 0
	k = 3
	goto e
aC:
	gY = *(*int32)(unsafe.Add(a, uint32(l0)+1952))
	cC = 3
	if gY&cC != cC {
		goto y
	}
	Fn14959(m)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	Fn14960(m, 8977723, 3884, 8720095)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	cD = 0
	Fn13931(m, l0, 116, 199, cD, cD)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	k = T
	goto e
aF:
	aW = Fn13589(m, cH)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	if aW == 0 {
		goto aH
	}
	he = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	Fn13588(m, he)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1896)) = aW
	cJ = aW
	goto aG
aH:
	Fn14959(m)
	a = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	Fn14960(m, 8977723, 3905, 8720095)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	cI = 0
	Fn13931(m, l0, 80, 786688, cI, cI)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	k = T
	goto e
at:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9382
	goto au
av:
	Fn14959(m)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	Fn14960(m, 8977723, 3985, 8793278)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	aZ = 0
	Fn13931(m, l0, 80, 524303, aZ, aZ)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	e = 0
	f = aZ
	goto c
k:
	c2 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(c2) < 3 {
		goto s
	}
	a6 = c2 - 3
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(al)+1)))
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(al)+2)))
	J = hP<<8 | hQ<<16 | hR
	if uint32(a6) < uint32(J) {
		goto s
	}
	hS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = a6 - J
	c3 = al + 3
	*(*int32)(unsafe.Add(a, uint32(l1))) = c3 + J
	if J != a6 {
		goto s
	}
	if J != 0 {
		goto aI
	}
aJ:
	if b == 0 {
		goto aK
	}
	iC = *(*int32)(unsafe.Add(a, uint32(b)))
	dd = iC
aL:
	if dd <= 0 {
		goto aM
	}
	iK = Fn13409(m, l0, b)
	a = m.M
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	if iK <= 0 {
		goto aN
	}
	Y = 0
	if b == Y {
		bg = Y
		goto z
	}
	iR = *(*int32)(unsafe.Add(a, uint32(b)))
	if iR <= Y {
		bg = Y
		goto z
	}
	iS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iT = *(*int32)(unsafe.Add(a, uint32(iS+0)))
	bg = iT
z:
	iU = Fn16834(m, bg)
	a = m.M
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	if iU != 0 {
		goto t
	}
	Fn14959(m)
	a = m.M
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	Fn14960(m, 8977723, 4078, 8793278)
	a = m.M
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	dj = 0
	Fn13931(m, l0, 40, 247, dj, dj)
	a = m.M
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	e = Y
	f = b
	goto c
aw:
	if r != 0 {
		goto n
	}
	goto k
ax:
	c1 = 0
	goto aB
ay:
	ak = U
	cV = U
aO:
	cW = a0 + ak
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(cW))))
	cX = a1 + ak
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(cX))))
	cY = 1
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(cW+cY))))
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(cX+cY))))
	a2 = cV | (hG ^ hH) | (hI ^ hJ)
	a3 = ak + 2
	if r&-2 != a3 {
		ak = a3
		cV = a2
		goto aO
	}
	if r&1 == 0 {
		c0 = a2
		goto aA
	}
	a4 = a3
	cZ = a2
	goto az
s:
	Fn14959(m)
	a = m.M
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	Fn14960(m, 8977723, 4001, 8793278)
	a = m.M
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	bl = 0
	Fn13931(m, l0, 50, 159, bl, bl)
	a = m.M
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	e = bl
	f = b
	goto c
aI:
	a7 = J
	V = c3
	am = 0
aP:
	if 3 <= uint32(a7) {
		goto aQ
	}
aR:
	Fn14959(m)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	Fn14960(m, 8977723, 4008, 8793278)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	a8 = 0
	Fn13931(m, l0, 50, 135, a8, a8)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	e = a8
	f = b
	goto c
aS:
	c5 = V + 3
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = c5
	hZ = *(*int32)(unsafe.Add(a, uint32(cz)))
	h0 = *(*int32)(unsafe.Add(a, uint32(cz)+672))
	c6 = Fn17031(m, hZ, h0)
	a = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = c6
	if c6 == 0 {
		goto aT
	}
	h5 = Fn17026(m, d+28, d+24, an)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	if h5 == 0 {
		goto aU
	}
	D = an + c5
	ia = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if D != ia {
		goto aV
	}
	W = c4 - an
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ie = *(*int32)(unsafe.Add(a, uint32(c7)+116))
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(ie)+40)))
	if ig&8 != 0 {
		X = W
		ap = D
		goto o
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	if c8 < 772 {
		X = W
		ap = D
		goto o
	}
	if c8 == 65536 {
		X = W
		ap = D
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	if 2 <= uint32(W) {
		goto aW
	}
aX:
	Fn14959(m)
	a = m.M
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	Fn14960(m, 8977723, 4033, 8793278)
	a = m.M
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	bc = 0
	Fn13931(m, l0, 50, 271, bc, bc)
	a = m.M
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	e = bc
	f = b
	goto c
aQ:
	c4 = a7 - 3
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(V)+2)))
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(V)+1)))
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	an = hT | (hU<<8 | hV<<16)
	if uint32(an) <= uint32(c4) {
		goto aS
	}
	goto aR
aT:
	Fn14959(m)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	Fn14960(m, 8977723, 4015, 8793278)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	a9 = 0
	Fn13931(m, l0, 50, 524299, a9, a9)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	e = a9
	f = b
	goto c
aU:
	Fn14959(m)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	Fn14960(m, 8977723, 4019, 8793278)
	a = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	ba = 0
	Fn13931(m, l0, 50, 524301, ba, ba)
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	e = ba
	f = b
	goto c
aV:
	Fn14959(m)
	a = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	Fn14960(m, 8977723, 4024, 8793278)
	a = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	bb = 0
	Fn13931(m, l0, 50, 135, bb, bb)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	e = bb
	f = b
	goto c
o:
	iw = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ix = Fn16457(m, b, iw)
	a = m.M
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	if ix == 0 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	if X != 0 {
		a7 = X
		V = ap
		am = am + 1
		goto aP
	}
	goto aJ
aZ:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = hS
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ao
	da = D + 2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = da
	db = 0
	im = Fn13782(m, l0, d+8, 4096, d+20, db, base.B2i32(am == db))
	a = m.M
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	if im != 0 {
		goto a0
	}
a1:
	is = *(*int32)(unsafe.Add(a, uint32(d)+20))
	Fn15841(m, is, 8977723, 4042)
	a = m.M
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	e = 0
	f = b
	goto c
aW:
	c9 = W - 2
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	ao = ih | ii<<8
	if uint32(ao) <= uint32(c9) {
		goto aZ
	}
	goto aX
a2:
	iu = *(*int32)(unsafe.Add(a, uint32(d)+20))
	Fn15841(m, iu, 8977723, 4045)
	a = m.M
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	X = dc
	ap = ao + da
	goto o
a0:
	io = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ip = *(*int32)(unsafe.Add(a, uint32(d)+28))
	dc = c9 - ao
	iq = Fn13784(m, l0, 4096, io, ip, am, base.B2i32(dc == 0))
	a = m.M
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	if iq != 0 {
		goto a2
	}
	goto a1
aY:
	Fn14959(m)
	a = m.M
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	Fn14960(m, 8977723, 4049, 8793278)
	a = m.M
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	bd = 0
	Fn13931(m, l0, 80, 524303, bd, bd)
	a = m.M
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	e = bd
	f = b
	goto c
t:
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	iZ = *(*int32)(unsafe.Add(a, uint32(l0)+2616))
	if iZ == 4 {
		goto a3
	}
	dm = dk
a4:
	i6 = *(*int32)(unsafe.Add(a, uint32(dm)+672))
	Fn17028(m, i6)
	a = m.M
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	aq = 0
	if b == aq {
		bj = aq
		goto A
	}
	dn = *(*int32)(unsafe.Add(a, uint32(b)))
	if dn == 0 {
		bj = aq
		goto A
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i8 = *(*int32)(unsafe.Add(a, uint32(bi)))
	do = 1
	dp = dn - do
	if dp != 0 {
		goto a5
	}
	ds = do
	dt = aq
a6:
	*(*int32)(unsafe.Add(a, uint32(b))) = dt
	i9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ds | base.B2i32(i9 != 0)
	bj = i8
A:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	*(*int32)(unsafe.Add(a, uint32(bk)+672)) = bj
	ja = *(*int32)(unsafe.Add(a, uint32(l0)+1992))
	*(*int32)(unsafe.Add(a, uint32(bk)+680)) = ja
	jb = *(*int32)(unsafe.Add(a, uint32(bk)+676))
	Fn16528(m, jb)
	a = m.M
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	du = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	*(*int32)(unsafe.Add(a, uint32(du)+676)) = b
	jd = *(*int32)(unsafe.Add(a, uint32(du)+668))
	Fn15598(m, jd)
	a = m.M
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	K = 0
	jf = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	*(*int32)(unsafe.Add(a, uint32(jf)+668)) = K
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	jg = *(*int32)(unsafe.Add(a, uint32(Z)+116))
	ar = *(*int32)(unsafe.Add(a, uint32(jg)+40))
	if ar&8 != 0 {
		as = ar
		at = Z
		goto u
	}
	dv = *(*int32)(unsafe.Add(a, uint32(Z)))
	if dv < 772 {
		as = ar
		at = Z
		goto u
	}
	if dv == 65536 {
		as = ar
		at = Z
		goto u
	}
	jh = Fn13359(m, l0, 1)
	a = m.M
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	if jh == 0 {
		goto B
	}
	dw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	jj = *(*int32)(unsafe.Add(a, uint32(dw)+116))
	jk = *(*int32)(unsafe.Add(a, uint32(jj)+40))
	as = jk
	at = dw
u:
	au = 3
	if as&8 != 0 {
		e = au
		f = K
		goto c
	}
	dx = *(*int32)(unsafe.Add(a, uint32(at)))
	if dx < 772 {
		e = au
		f = K
		goto c
	}
	if dx == 65536 {
		e = au
		f = K
		goto c
	}
	jl = Fn13530(m, l0, l0+1788, 64, l0+1852)
	a = m.M
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	if jl == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[59]))) = 0
	e = au
	f = K
	goto c
aK:
	dd = -1
	goto aL
aM:
	iD = *(*int32)(unsafe.Add(a, uint32(l0)+1952))
	de = 3
	if iD&de == de {
		goto a7
	}
	iH = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	if iH == 0 {
		goto t
	}
	df = 0
	iI = Fn13359(m, l0, df)
	a = m.M
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	if iI == 0 {
		e = df
		f = b
		goto c
	}
	goto t
a7:
	Fn14959(m)
	a = m.M
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	Fn14960(m, 8977723, 4059, 8793278)
	a = m.M
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	be = 0
	Fn13931(m, l0, 116, 199, be, be)
	a = m.M
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
	e = be
	f = b
	goto c
aN:
	Fn14959(m)
	a = m.M
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	Fn14960(m, 8977723, 4072, 8793278)
	a = m.M
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	iO = *(*int32)(unsafe.Add(a, uint32(l0)+1992))
	bf = 23326124
a8:
	dg = bf + 8
	dh = *(*int32)(unsafe.Add(a, uint32(bf+4)))
	if dh == 0 {
		goto a9
	}
	if iO != dh {
		bf = dg
		goto a8
	}
a9:
	iP = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = 0
	Fn13931(m, l0, iP, 134, di, di)
	a = m.M
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	e = 0
	f = b
	goto c
a3:
	bh = Fn13589(m, dk)
	a = m.M
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	if bh == 0 {
		goto ba
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	Fn13588(m, i4)
	a = m.M
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1896)) = bh
	dm = bh
	goto a4
ba:
	Fn14959(m)
	a = m.M
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	Fn14960(m, 8977723, 4093, 8793278)
	a = m.M
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	dl = 0
	Fn13931(m, l0, 80, 524308, dl, dl)
	a = m.M
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	e = 0
	f = b
	goto c
a5:
	dq = dp << 2
	if dq != 0 {
		goto bb
	}
bc:
	dr = *(*int32)(unsafe.Add(a, uint32(b)))
	ds = base.B2i32(dr < 3)
	dt = dr - 1
	goto a6
bb:
	base.MemoryCopy(m, bi, bi+4, dq)
	goto bc
B:
	e = 0
	f = K
	goto c
aa:
	dz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 2 <= uint32(dz) {
		goto bd
	}
be:
	Fn14959(m)
	a = m.M
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	Fn14960(m, 8977723, 3254, 8835449)
	a = m.M
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
	dB = 0
	Fn13931(m, l0, 50, 159, dB, dB)
	a = m.M
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	goto b
bf:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = dA - aa
	dC = bm + 2
	*(*int32)(unsafe.Add(a, uint32(l1))) = dC + aa
	if 257 <= uint32(aa) {
		goto bg
	}
	jD = *(*int32)(unsafe.Add(a, uint32(l0)+1976))
	if jD == 0 {
		goto bh
	}
	dF = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	jH = *(*int32)(unsafe.Add(a, uint32(dF)+660))
	Fn15841(m, jH, 8744584, 516)
	a = m.M
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	dG = Fn15853(m, dC, aa, 8744584, 519)
	a = m.M
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(dF)+660)) = dG
	if dG == 0 {
		goto bi
	}
	jN = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	jO = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+660))
	jQ = *(*int32)(unsafe.Add(a, uint32(l0)+1976))
	ab = m.T0[jQ].(func(*base.Module, int32, int32, int32, int32) int32)(m, jN, jP, c, 512)
	a = m.M
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	if 513 <= uint32(ab) {
		goto bj
	}
	if ab == 0 {
		goto bk
	}
	jY = *(*int32)(unsafe.Add(a, uint32(l0)+708))
	Fn15841(m, jY, 8977723, 3286)
	a = m.M
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	j0 = Fn15855(m, c, ab, 8977723, 3287)
	a = m.M
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+708)) = j0
	Fn15844(m, c, ab)
	a = m.M
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(l0)+708))
	if j3 == 0 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+712)) = ab
	goto ab
bd:
	dA = dz - 2
	bm = *(*int32)(unsafe.Add(a, uint32(l1)))
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+1)))
	aa = jv<<8 | jw
	if uint32(aa) <= uint32(dA) {
		goto bf
	}
	goto be
bg:
	Fn14959(m)
	a = m.M
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
	Fn14960(m, 8977723, 3258, 8835449)
	a = m.M
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	dD = 0
	Fn13931(m, l0, 50, 146, dD, dD)
	a = m.M
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	goto b
bh:
	Fn14959(m)
	a = m.M
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	Fn14960(m, 8977723, 3262, 8835449)
	a = m.M
	jF = m.ExcPending
	if jF != 0 {
		goto a
	}
	dE = 0
	Fn13931(m, l0, 80, 225, dE, dE)
	a = m.M
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	goto b
bi:
	Fn14959(m)
	a = m.M
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	Fn14960(m, 8977723, 3267, 8835449)
	a = m.M
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	dH = 0
	Fn13931(m, l0, 80, 786691, dH, dH)
	a = m.M
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	goto b
bj:
	Fn14959(m)
	a = m.M
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	Fn14960(m, 8977723, 3276, 8835449)
	a = m.M
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
	dI = 0
	Fn13931(m, l0, 80, 786691, dI, dI)
	a = m.M
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	goto b
bk:
	Fn14959(m)
	a = m.M
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	Fn14960(m, 8977723, 3282, 8835449)
	a = m.M
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
	dJ = 0
	Fn13931(m, l0, 115, 223, dJ, dJ)
	a = m.M
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	goto b
bl:
	*(*int32)(unsafe.Add(a, uint32(l0)+712)) = 0
	Fn14959(m)
	a = m.M
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	Fn14960(m, 8977723, 3292, 8835449)
	a = m.M
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
	dK = 0
	Fn13931(m, l0, 80, 524303, dK, dK)
	a = m.M
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	goto b
ac:
	j7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if j7 != 0 {
		goto bm
	}
	bn = 0
	kb = Fn13384(m, l0, bn, bn, bn)
	a = m.M
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	if kb == 0 {
		goto b
	}
	C = 2
	goto f
bm:
	Fn14959(m)
	a = m.M
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	Fn14960(m, 8977723, 3751, 8845779)
	a = m.M
	j9 = m.ExcPending
	if j9 != 0 {
		goto a
	}
	dL = 0
	Fn13931(m, l0, 50, 159, dL, dL)
	a = m.M
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
	goto b
C:
	ga = 48
	*(*int32)(unsafe.Add(a, uint32(c)+540)) = ga
	S = Fn15838(m, ga, 8977723, 3335)
	a = m.M
	oc = m.ExcPending
	if oc != 0 {
		goto a
	}
	if S == 0 {
		goto bn
	}
	og = *(*int32)(unsafe.Add(a, uint32(dO)))
	oh = *(*int32)(unsafe.Add(a, uint32(dO)+672))
	H = Fn15646(m, og, dM, oh)
	a = m.M
	oi = m.ExcPending
	if oi != 0 {
		goto a
	}
	if H == 0 {
		goto bo
	}
	om = Fn14985(m, H)
	a = m.M
	on = m.ExcPending
	if on != 0 {
		goto a
	}
	if 0 < om {
		goto bp
	}
bq:
	Fn14959(m)
	a = m.M
	oq = m.ExcPending
	if oq != 0 {
		goto a
	}
	Fn14960(m, 8977723, 3360, 8999543)
	a = m.M
	or = m.ExcPending
	if or != 0 {
		goto a
	}
	gd = 0
	Fn13931(m, l0, 51, 147, gd, gd)
	a = m.M
	os = m.ExcPending
	if os != 0 {
		goto a
	}
v:
	Fn15841(m, S, 8977723, 3399)
	a = m.M
	oI = m.ExcPending
	if oI != 0 {
		goto a
	}
	Fn15645(m, H)
	a = m.M
	oJ = m.ExcPending
	if oJ != 0 {
		goto a
	}
	goto b
ad:
	kd = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	ke = *(*int32)(unsafe.Add(a, uint32(kd)+20))
	dM = *(*int32)(unsafe.Add(a, uint32(ke)+4))
	if dM == 0 {
		goto br
	}
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ki = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if ki == 256 {
		goto bs
	}
	dP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(dP) < 2 {
		goto D
	}
	bo = dP - 2
	bp = *(*int32)(unsafe.Add(a, uint32(l1)))
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	km = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+1)))
	ac = kl<<8 | km
	if uint32(bo) < uint32(ac) {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bo - ac
	dQ = bp + 2
	*(*int32)(unsafe.Add(a, uint32(l1))) = dQ + ac
	if ac == bo {
		f8 = ac
		f9 = dQ
		goto C
	}
D:
	Fn14959(m)
	a = m.M
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	Fn14960(m, 8977723, 3329, 8999543)
	a = m.M
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	dR = 0
	Fn13931(m, l0, 50, 159, dR, dR)
	a = m.M
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	goto b
br:
	Fn14959(m)
	a = m.M
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
	Fn14960(m, 8977723, 3319, 8999543)
	a = m.M
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	dN = 0
	Fn13931(m, l0, 80, 168, dN, dN)
	a = m.M
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
	goto b
bs:
	kj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	kk = *(*int32)(unsafe.Add(a, uint32(l1)))
	f8 = kj
	f9 = kk
	goto C
ae:
	dS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 2 <= uint32(dS) {
		goto bt
	}
bu:
	Fn14959(m)
	a = m.M
	ks = m.ExcPending
	if ks != 0 {
		goto a
	}
	Fn14960(m, 8977723, 3413, 8842393)
	a = m.M
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	dV = 0
	Fn13931(m, l0, 50, 148, dV, dV)
	a = m.M
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
	Fn15598(m, 0)
	a = m.M
	kv = m.ExcPending
	if kv != 0 {
		goto a
	}
	goto b
bv:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+612))
	if bs == 0 {
		goto bw
	}
	if av == 0 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = av + br
	v = Fn15594(m)
	a = m.M
	kE = m.ExcPending
	if kE != 0 {
		goto a
	}
	if v != 0 {
		goto by
	}
bz:
	Fn14959(m)
	a = m.M
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
	Fn14960(m, 8977723, 3433, 8842393)
	a = m.M
	kI = m.ExcPending
	if kI != 0 {
		goto a
	}
	dY = 0
	Fn13931(m, l0, 80, 296, dY, dY)
	a = m.M
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
	Fn15598(m, v)
	a = m.M
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	goto b
bt:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)))
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+1)))
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	dT = 2
	dU = dS - dT
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = dU
	br = bq + dT
	*(*int32)(unsafe.Add(a, uint32(l1))) = br
	av = kq | kr<<8
	if dU == av {
		goto bv
	}
	goto bu
bw:
	Fn14959(m)
	a = m.M
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	Fn14960(m, 8977723, 3418, 8842393)
	a = m.M
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
	dW = 0
	Fn13931(m, l0, 80, 171, dW, dW)
	a = m.M
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	Fn15598(m, 0)
	a = m.M
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
	goto b
bx:
	Fn14959(m)
	a = m.M
	kA = m.ExcPending
	if kA != 0 {
		goto a
	}
	Fn14960(m, 8977723, 3423, 8842393)
	a = m.M
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	dX = 0
	Fn13931(m, l0, 50, 171, dX, dX)
	a = m.M
	kC = m.ExcPending
	if kC != 0 {
		goto a
	}
	Fn15598(m, 0)
	a = m.M
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	goto b
bA:
	kL = Fn15618(m, v, br, av)
	a = m.M
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	if kL <= 0 {
		goto bB
	}
	kR = Fn13389(m, l0, bs, v, 1)
	a = m.M
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	if kR == 0 {
		goto bC
	}
	kU = *(*int32)(unsafe.Add(a, uint32(l0)+612))
	Fn15598(m, kU)
	a = m.M
	kV = m.ExcPending
	if kV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+612)) = 0
	Fn15598(m, v)
	a = m.M
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	C = 2
	goto f
by:
	kF = Fn15587(m, v, bs)
	a = m.M
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	if kF != 0 {
		goto bA
	}
	goto bz
bB:
	Fn14959(m)
	a = m.M
	kN = m.ExcPending
	if kN != 0 {
		goto a
	}
	Fn14960(m, 8977723, 3438, 8842393)
	a = m.M
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	dZ = 0
	Fn13931(m, l0, 47, 108, dZ, dZ)
	a = m.M
	kP = m.ExcPending
	if kP != 0 {
		goto a
	}
	Fn15598(m, v)
	a = m.M
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	goto b
bC:
	Fn15598(m, v)
	a = m.M
	kT = m.ExcPending
	if kT != 0 {
		goto a
	}
	goto b
af:
	d0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d0 == 0 {
		goto bD
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+612))
	d2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d2))))
	d3 = 1
	aw = d0 - d3
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aw
	bu = d2 + d3
	*(*int32)(unsafe.Add(a, uint32(l1))) = bu
	if L == 0 {
		goto E
	}
	if uint32(aw) < uint32(L) {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aw - L
	*(*int32)(unsafe.Add(a, uint32(l1))) = L + bu
	if L == aw {
		goto bE
	}
E:
	Fn14959(m)
	a = m.M
	k1 = m.ExcPending
	if k1 != 0 {
		goto a
	}
	Fn14960(m, 8977723, 3480, 8842320)
	a = m.M
	k2 = m.ExcPending
	if k2 != 0 {
		goto a
	}
	d4 = 0
	Fn13931(m, l0, 50, 159, d4, d4)
	a = m.M
	k3 = m.ExcPending
	if k3 != 0 {
		goto a
	}
	Fn15598(m, 0)
	a = m.M
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
	goto b
bD:
	Fn14959(m)
	a = m.M
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
	Fn14960(m, 8977723, 3463, 8842320)
	a = m.M
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	d1 = 0
	Fn13931(m, l0, 40, 311, d1, d1)
	a = m.M
	kZ = m.ExcPending
	if kZ != 0 {
		goto a
	}
	Fn15598(m, 0)
	a = m.M
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	goto b
bE:
	if bt == 0 {
		goto bF
	}
	w = Fn15594(m)
	a = m.M
	k9 = m.ExcPending
	if k9 != 0 {
		goto a
	}
	if w != 0 {
		goto bG
	}
bH:
	Fn14959(m)
	a = m.M
	lc = m.ExcPending
	if lc != 0 {
		goto a
	}
	Fn14960(m, 8977723, 3490, 8842320)
	a = m.M
	ld = m.ExcPending
	if ld != 0 {
		goto a
	}
	d6 = 0
	Fn13931(m, l0, 80, 296, d6, d6)
	a = m.M
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	Fn15598(m, w)
	a = m.M
	lf = m.ExcPending
	if lf != 0 {
		goto a
	}
	goto b
bF:
	Fn14959(m)
	a = m.M
	k5 = m.ExcPending
	if k5 != 0 {
		goto a
	}
	Fn14960(m, 8977723, 3484, 8842320)
	a = m.M
	k6 = m.ExcPending
	if k6 != 0 {
		goto a
	}
	d5 = 0
	Fn13931(m, l0, 80, 311, d5, d5)
	a = m.M
	k7 = m.ExcPending
	if k7 != 0 {
		goto a
	}
	Fn15598(m, 0)
	a = m.M
	k8 = m.ExcPending
	if k8 != 0 {
		goto a
	}
	goto b
bI:
	lg = Fn15618(m, w, bu, L)
	a = m.M
	lh = m.ExcPending
	if lh != 0 {
		goto a
	}
	if lg <= 0 {
		goto bJ
	}
	lm = Fn13389(m, l0, bt, w, 1)
	a = m.M
	ln = m.ExcPending
	if ln != 0 {
		goto a
	}
	if lm == 0 {
		goto bK
	}
	lp = *(*int32)(unsafe.Add(a, uint32(l0)+612))
	Fn15598(m, lp)
	a = m.M
	lq = m.ExcPending
	if lq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+612)) = 0
	Fn15598(m, w)
	a = m.M
	lr = m.ExcPending
	if lr != 0 {
		goto a
	}
	C = 2
	goto f
bG:
	la = Fn15587(m, w, bt)
	a = m.M
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	if 0 < la {
		goto bI
	}
	goto bH
bJ:
	Fn14959(m)
	a = m.M
	li = m.ExcPending
	if li != 0 {
		goto a
	}
	Fn14960(m, 8977723, 3495, 8842320)
	a = m.M
	lj = m.ExcPending
	if lj != 0 {
		goto a
	}
	d7 = 0
	Fn13931(m, l0, 47, 108, d7, d7)
	a = m.M
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	Fn15598(m, w)
	a = m.M
	ll = m.ExcPending
	if ll != 0 {
		goto a
	}
	goto b
bK:
	Fn15598(m, w)
	a = m.M
	lo = m.ExcPending
	if lo != 0 {
		goto a
	}
	goto b
ag:
	d8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 2 <= uint32(d8) {
		goto bL
	}
bM:
	Fn14959(m)
	a = m.M
	lu = m.ExcPending
	if lu != 0 {
		goto a
	}
	Fn14960(m, 8977723, 3522, 8625515)
	a = m.M
	lv = m.ExcPending
	if lv != 0 {
		goto a
	}
	ea = 0
	Fn13931(m, l0, 50, 347, ea, ea)
	a = m.M
	lw = m.ExcPending
	if lw != 0 {
		goto a
	}
	ai = 0
p:
	if ai == 0 {
		goto b
	}
	C = 2
	goto f
bN:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bw - ax
	*(*int32)(unsafe.Add(a, uint32(l1))) = ax + bx
	x = Fn14349(m, bx, ax, 0)
	a = m.M
	lx = m.ExcPending
	if lx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2676)) = x
	if x == 0 {
		goto bO
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+2660))
	by = 0
	lB = m.G0
	h = lB - 16
	if N != 0 {
		goto bP
	}
	ec = by
bQ:
	if ec == 0 {
		goto bR
	}
	ay = *(*int32)(unsafe.Add(a, uint32(N)))
	az = *(*int32)(unsafe.Add(a, uint32(x)))
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	if lC&4 == 0 {
		goto bS
	}
bT:
	O = *(*int32)(unsafe.Add(a, uint32(x)+4))
	P = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if O < P {
		goto bU
	}
	j = P
bV:
	if j <= 0 {
		aB = by
		goto bW
	}
	bz = az
	ee = by
	bA = ay
	ef = j
bX:
	ad = *(*int32)(unsafe.Add(a, uint32(bz)))
	ae = *(*int32)(unsafe.Add(a, uint32(bA)))
	eg = ad ^ ae
	eh = 31
	bB = (ad - ae ^ ae | eg ^ ad) >> (uint(eh) % 32)
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bB
	ei = -1
	ej = bB ^ ei
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ej
	bC = (ae ^ (ad ^ (ae - ad) | eg)) >> (uint(eh) % 32)
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bC
	ek = bC ^ ei
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ek
	el = 1
	em = ek&(bB|ee&ej) | bC&el
	en = 4
	eo = ef - el
	if eo != 0 {
		bz = bz + en
		ee = em
		bA = bA + en
		ef = eo
		goto bX
	}
	aB = em
bW:
	if O <= P {
		af = aB
		goto F
	}
	ex = O - j
	if ex&1 != 0 {
		goto bY
	}
	bG = aB
	bH = j
bZ:
	if ex == 1 {
		af = bG
		goto F
	}
	aD = az + bH<<2
	eA = O - bH
	eB = bG
b0:
	lG = *(*int32)(unsafe.Add(a, uint32(aD)))
	if lG != 0 {
		goto b1
	}
	aE = -1
b2:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aE
	eC = -1
	eD = aE ^ eC
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = eD
	lH = *(*int32)(unsafe.Add(a, uint32(aD+4)))
	if lH != 0 {
		goto b3
	}
	aF = eC
b4:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aF
	eE = aF ^ -1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = eE
	eF = 1
	eG = eE&eF | aF&(eD&eF|eB&aE)
	eH = eA - 2
	if eH != 0 {
		aD = aD + 8
		eA = eH
		eB = eG
		goto b0
	}
	af = eG
F:
	if P <= O {
		E = af
		goto i
	}
	eI = P - j
	if eI&1 != 0 {
		goto b5
	}
	bI = af
	bJ = j
b6:
	if eI == 1 {
		E = bI
		goto i
	}
	aH = ay + bJ<<2
	eK = P - bJ
	eL = bI
b7:
	lJ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if lJ != 0 {
		goto b8
	}
	aI = -1
b9:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aI
	eM = -1
	eN = aI ^ eM
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = eN
	lK = *(*int32)(unsafe.Add(a, uint32(aH+4)))
	if lK != 0 {
		goto ca
	}
	aJ = eM
cb:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aJ
	eO = aJ ^ -1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = eO
	eP = eO | aJ&(eN|eL&aI)
	eQ = eK - 2
	if eQ != 0 {
		aH = aH + 8
		eK = eQ
		eL = eP
		goto b7
	}
	E = eP
i:
	eR = E
cc:
	if eR < 0 {
		goto cd
	}
ce:
	Fn14959(m)
	a = m.M
	lN = m.ExcPending
	if lN != 0 {
		goto a
	}
	Fn14960(m, 8977723, 3530, 8625515)
	a = m.M
	lO = m.ExcPending
	if lO != 0 {
		goto a
	}
	eS = 0
	Fn13931(m, l0, 47, 371, eS, eS)
	a = m.M
	lP = m.ExcPending
	if lP != 0 {
		goto a
	}
	ai = 0
	goto p
bL:
	bv = *(*int32)(unsafe.Add(a, uint32(l1)))
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+1)))
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	d9 = 2
	bw = d8 - d9
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bw
	bx = bv + d9
	*(*int32)(unsafe.Add(a, uint32(l1))) = bx
	ax = ls | lt<<8
	if uint32(ax) <= uint32(bw) {
		goto bN
	}
	goto bM
bO:
	Fn14959(m)
	a = m.M
	ly = m.ExcPending
	if ly != 0 {
		goto a
	}
	Fn14960(m, 8977723, 3526, 8625515)
	a = m.M
	lz = m.ExcPending
	if lz != 0 {
		goto a
	}
	eb = 0
	Fn13931(m, l0, 80, 524291, eb, eb)
	a = m.M
	lA = m.ExcPending
	if lA != 0 {
		goto a
	}
	ai = 0
	goto p
cf:
	lQ = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)+772))
	Fn15841(m, lR, 8977723, 3533)
	a = m.M
	lS = m.ExcPending
	if lS != 0 {
		goto a
	}
	lT = *(*int32)(unsafe.Add(a, uint32(l0)+2656))
	eT = Fn15852(m, lT, 8977723, 3534)
	a = m.M
	lU = m.ExcPending
	if lU != 0 {
		goto a
	}
	lV = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	*(*int32)(unsafe.Add(a, uint32(lV)+772)) = eT
	if eT == 0 {
		goto cg
	}
	i = 0
	eV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lZ = *(*int32)(unsafe.Add(a, uint32(l0)+2676))
	l2 = *(*int32)(unsafe.Add(a, uint32(l0)+2660))
	l3 = Fn16440(m, lZ, l2)
	a = m.M
	l4 = m.ExcPending
	if l4 != 0 {
		goto a
	}
	if l3 == 0 {
		goto G
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(l0)+2676))
	l6 = *(*int32)(unsafe.Add(a, uint32(l0)+2672))
	l7 = *(*int32)(unsafe.Add(a, uint32(l0)+2660))
	l8 = *(*int32)(unsafe.Add(a, uint32(eV)))
	l9 = *(*int32)(unsafe.Add(a, uint32(eV)+672))
	Q = Fn16439(m, l5, l6, l7, l8, l9)
	a = m.M
	ma = m.ExcPending
	if ma != 0 {
		goto a
	}
	if Q == 0 {
		goto G
	}
	eW = *(*int32)(unsafe.Add(a, uint32(l0)+2676))
	eX = *(*int32)(unsafe.Add(a, uint32(l0)+2688))
	eY = *(*int32)(unsafe.Add(a, uint32(l0)+2684))
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+2660))
	if aK == 0 {
		g = i
		goto l
	}
	if eY == 0 {
		g = i
		goto l
	}
	if eX == 0 {
		g = i
		goto l
	}
	if eW == 0 {
		g = i
		goto l
	}
	if Q == 0 {
		g = i
		goto l
	}
	ag = Fn14313(m)
	a = m.M
	mb = m.ExcPending
	if mb != 0 {
		goto a
	}
	if ag == 0 {
		F = i
		G = i
		goto j
	}
	l = Fn14340(m)
	a = m.M
	mc = m.ExcPending
	if mc != 0 {
		goto a
	}
	if l == 0 {
		goto ch
	}
	md = Fn14330(m, l, eX, Q, aK, ag)
	a = m.M
	me = m.ExcPending
	if me != 0 {
		goto a
	}
	if md == 0 {
		F = i
		G = l
		goto j
	}
	mf = Fn14391(m, l, eW, l, aK, ag)
	a = m.M
	mg = m.ExcPending
	if mg != 0 {
		goto a
	}
	if mf == 0 {
		F = i
		G = l
		goto j
	}
	aL = Fn14340(m)
	a = m.M
	mh = m.ExcPending
	if mh != 0 {
		goto a
	}
	if aL == 0 {
		F = i
		G = l
		goto j
	}
	mi = Fn14330(m, aL, l, eY, aK, ag)
	a = m.M
	mj = m.ExcPending
	if mj != 0 {
		goto a
	}
	if mi != 0 {
		goto ci
	}
	Fn14339(m, aL)
	a = m.M
	mk = m.ExcPending
	if mk != 0 {
		goto a
	}
	F = i
	G = l
j:
	Fn14316(m, ag)
	a = m.M
	ml = m.ExcPending
	if ml != 0 {
		goto a
	}
	Fn14337(m, G)
	a = m.M
	mm = m.ExcPending
	if mm != 0 {
		goto a
	}
	g = F
l:
	if g == 0 {
		fB = Q
		goto H
	}
	bK = 0
	bL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bM = bL - 1
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if mn&4 != 0 {
		goto cj
	}
	if bL == 0 {
		goto ck
	}
	mp = *(*int32)(unsafe.Add(a, uint32(g)))
	bX = *(*int32)(unsafe.Add(a, uint32(mp+bM<<2)))
	fh = 0
	fi = 16
	bY = int32(uint32(bX) >> (uint(fi) % 32))
	if bY != 0 {
		goto cl
	}
	fj = fh
cm:
	if bY != 0 {
		goto cn
	}
	bZ = bX
co:
	b0 = int32(uint32(bZ) >> 8)
	if b0 != 0 {
		goto cp
	}
	fk = 0
cq:
	if b0 != 0 {
		goto cr
	}
	b1 = bZ
cs:
	b2 = int32(uint32(b1) >> 4)
	if b2 != 0 {
		goto ct
	}
	fl = 0
cu:
	if b2 != 0 {
		goto cv
	}
	b3 = b1
cw:
	b4 = int32(uint32(b3) >> 2)
	if b4 != 0 {
		goto cx
	}
	fm = 0
cy:
	if b4 != 0 {
		goto cz
	}
	fn = b3
cA:
	b5 = bM<<5 | base.B2i32(bX != fh) | fj | fk | fl | fm + base.B2i32(1 < uint32(fn))
I:
	fo = base.I32_div_s(b5+7, int32(8))
	aN = Fn15838(m, fo, 8978638, 323)
	a = m.M
	mq = m.ExcPending
	if mq != 0 {
		goto a
	}
	if aN == 0 {
		goto cB
	}
	fp = 0
	b7 = Fn14336(m, g)
	a = m.M
	b8 = base.I32_div_s(b7+7, int32(8))
	fq = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if fq == fp {
		goto cC
	}
	if uint32(b7+14) < 15 {
		goto q
	}
	fr = 1
	fs = 0
	mu = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ft = 2
	b9 = fs - mu<<(uint(ft)%32)
	ah = fs
	ca = b8
	fu = fp
cD:
	fv = 31
	mv = *(*int32)(unsafe.Add(a, uint32(g)))
	mw = *(*int32)(unsafe.Add(a, uint32(mv+ah&-4)))
	fw = 255
	fx = b9 >> (uint(fv) % 32) & int32(uint32(mw)>>(uint(ah<<3)%32)) & fw
	fy = fx + fu
	*(*uint8)(unsafe.Add(a, uint32(ca+(aN-fr)))) = uint8(fy)
	fz = 1
	fA = ca - fz
	if fA != 0 {
		b9 = b9 + fz
		ah = int32(uint32(ah+(fr-fq<<(uint(ft)%32)))>>(uint(fv)%32)) + ah
		ca = fA
		fu = base.B2i32(uint32(fy&fw) < uint32(fx))
		goto cD
	}
q:
	mx = Fn13384(m, l0, aN, fo, 1)
	a = m.M
	my = m.ExcPending
	if my != 0 {
		goto a
	}
	cb = g
	cc = Q
	cd = mx
J:
	Fn14337(m, cb)
	a = m.M
	mz = m.ExcPending
	if mz != 0 {
		goto a
	}
	Fn14337(m, cc)
	a = m.M
	mA = m.ExcPending
	if mA != 0 {
		goto a
	}
	ai = base.B2i32(cd != 0)
	goto p
bP:
	ec = x
	goto bQ
bR:
	ed = 0
	eR = base.B2i32(N == ed) - base.B2i32(x == ed)
	goto cc
cE:
	aA = *(*int32)(unsafe.Add(a, uint32(x)+4))
	lE = *(*int32)(unsafe.Add(a, uint32(N)+4))
	ep = aA - lE
	if ep != 0 {
		E = ep
		goto i
	}
	bD = 0
	if aA <= bD {
		E = bD
		goto i
	}
	eq = aA<<2 - 4
	bE = eq + ay
	er = aA + 1
	bF = az + eq
cF:
	es = *(*int32)(unsafe.Add(a, uint32(bF)))
	et = *(*int32)(unsafe.Add(a, uint32(bE)))
	if es == et {
		goto cG
	}
	if uint32(et) < uint32(es) {
		goto cH
	}
	ew = -1
cI:
	E = ew
	goto i
bS:
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(N)+16)))
	if lD&4 == 0 {
		goto cE
	}
	goto bT
bU:
	j = O
	goto bV
cG:
	eu = 4
	ev = er - 1
	if 2 <= ev {
		bE = bE - eu
		er = ev
		bF = bF - eu
		goto cF
	}
	E = bD
	goto i
cH:
	ew = 1
	goto cI
bY:
	lF = *(*int32)(unsafe.Add(a, uint32(az+j<<2)))
	if lF != 0 {
		goto cJ
	}
	aC = -1
cK:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aC
	ey = aC ^ -1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ey
	ez = 1
	bG = ey&ez | aC&aB
	bH = j + ez
	goto bZ
cJ:
	aC = 0
	goto cK
b1:
	aE = 0
	goto b2
b3:
	aF = 0
	goto b4
b5:
	lI = *(*int32)(unsafe.Add(a, uint32(ay+j<<2)))
	if lI != 0 {
		goto cL
	}
	aG = -1
cM:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aG
	eJ = aG ^ -1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = eJ
	bI = eJ | aG&af
	bJ = j + 1
	goto b6
cL:
	aG = 0
	goto cM
b8:
	aI = 0
	goto b9
ca:
	aJ = 0
	goto cb
cd:
	lL = *(*int32)(unsafe.Add(a, uint32(l0)+2676))
	lM = *(*int32)(unsafe.Add(a, uint32(lL)+4))
	if base.B2i32(lM == 0) == 0 {
		goto cf
	}
	goto ce
cg:
	Fn14959(m)
	a = m.M
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	Fn14960(m, 8977723, 3536, 8625515)
	a = m.M
	lX = m.ExcPending
	if lX != 0 {
		goto a
	}
	eU = 0
	Fn13931(m, l0, 80, 524303, eU, eU)
	a = m.M
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
	ai = 0
	goto p
H:
	cb = 0
	cc = fB
	cd = i
	goto J
G:
	fB = 0
	goto H
ch:
	F = i
	G = 0
	goto j
ci:
	F = aL
	G = l
	goto j
cj:
	eZ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 0 < eZ {
		goto cN
	}
	ff = bK
cO:
	if bL != 0 {
		goto cP
	}
	fg = 0
cQ:
	b5 = fg
	goto I
cN:
	mo = *(*int32)(unsafe.Add(a, uint32(g)))
	bN = mo
	aM = bM
	e0 = bK
	e1 = eZ
	e2 = bK
cR:
	if aM != 0 {
		goto cS
	}
	bO = -1
cT:
	e3 = 0
	e4 = 16
	bP = *(*int32)(unsafe.Add(a, uint32(bN)))
	bQ = int32(uint32(bP) >> (uint(e4) % 32))
	if bQ != 0 {
		goto cU
	}
	e5 = e3
cV:
	e6 = 0
	if bQ != 0 {
		goto cW
	}
	bR = bP
cX:
	bS = int32(uint32(bR) >> 8)
	if bS != 0 {
		goto cY
	}
	e7 = e6
cZ:
	if bS != 0 {
		goto c0
	}
	bT = bR
c1:
	bU = int32(uint32(bT) >> 4)
	if bU != 0 {
		goto c2
	}
	e8 = 0
c3:
	if bU != 0 {
		goto c4
	}
	bV = bT
c5:
	bW = int32(uint32(bV) >> 2)
	if bW != 0 {
		goto c6
	}
	e9 = 0
c7:
	if bW != 0 {
		goto c8
	}
	fa = bV
c9:
	if aM != 0 {
		goto da
	}
	fb = e5 | base.B2i32(bP != e6) | e7 | e8 | e9 + base.B2i32(1 < uint32(fa))
db:
	fc = (bO^-1)&32 + e0 + fb
	fd = 1
	fe = e1 - fd
	if fe != 0 {
		bN = bN + 4
		aM = aM - fd
		e0 = fc
		e1 = fe
		e2 = bO
		goto cR
	}
	ff = fc
	goto cO
cS:
	bO = e2
	goto cT
cU:
	e5 = e4
	goto cV
cW:
	bR = bQ
	goto cX
cY:
	e7 = 8
	goto cZ
c0:
	bT = bS
	goto c1
c2:
	e8 = 4
	goto c3
c4:
	bV = bU
	goto c5
c6:
	e9 = 2
	goto c7
c8:
	fa = bW
	goto c9
da:
	fb = e3
	goto db
cP:
	fg = ff
	goto cQ
ck:
	b5 = 0
	goto I
cl:
	fj = fi
	goto cm
cn:
	bZ = bY
	goto co
cp:
	fk = 8
	goto cq
cr:
	b1 = b0
	goto cs
ct:
	fl = 4
	goto cu
cv:
	b3 = b2
	goto cw
cx:
	fm = 2
	goto cy
cz:
	fn = b4
	goto cA
cB:
	Fn14959(m)
	a = m.M
	mr = m.ExcPending
	if mr != 0 {
		goto a
	}
	Fn14960(m, 8978638, 324, 8483314)
	a = m.M
	ms = m.ExcPending
	if ms != 0 {
		goto a
	}
	b6 = 0
	Fn13931(m, l0, 80, 524303, b6, b6)
	a = m.M
	mt = m.ExcPending
	if mt != 0 {
		goto a
	}
	cb = g
	cc = Q
	cd = b6
	goto J
cC:
	if uint32(b7+14) < 15 {
		goto q
	}
	if b8 == 0 {
		goto q
	}
	base.MemoryFill(m, aN, int32(0), b8)
	goto q
ah:
	mB = m.G0
	n = mB - 48
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 32
	fC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mC = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	fD = *(*int32)(unsafe.Add(a, uint32(mC)+20))
	if fD&128 != 0 {
		goto dc
	}
	if fD&32 == 0 {
		aO = 0
		goto w
	}
	mE = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	mF = *(*int32)(unsafe.Add(a, uint32(mE)+20))
	fG = mF
dd:
	mG = *(*int32)(unsafe.Add(a, uint32(fG)+84))
	aO = mG
w:
	mH = *(*int32)(unsafe.Add(a, uint32(fC)))
	mI = *(*int32)(unsafe.Add(a, uint32(fC)+672))
	R = Fn15646(m, mH, aO, mI)
	a = m.M
	mJ = m.ExcPending
	if mJ != 0 {
		goto a
	}
	if R == 0 {
		goto de
	}
	mN = Fn14985(m, R)
	a = m.M
	mO = m.ExcPending
	if mO != 0 {
		goto a
	}
	if mN <= 0 {
		goto df
	}
	fI = Fn13977(m, l0)
	a = m.M
	mS = m.ExcPending
	if mS != 0 {
		goto a
	}
	if fI == 0 {
		goto K
	}
	mT = Fn15428(m, R, fI)
	a = m.M
	mU = m.ExcPending
	if mU != 0 {
		goto a
	}
	if 0 < mT {
		goto K
	}
	Fn14946(m)
	a = m.M
	mV = m.ExcPending
	if mV != 0 {
		goto a
	}
K:
	mW = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = mW
	fJ = 0
	mX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = Fn14112(m, fJ, n+8, mX, 23326660)
	a = m.M
	mY = m.ExcPending
	if mY != 0 {
		goto a
	}
	if o == 0 {
		goto L
	}
	cg = *(*int32)(unsafe.Add(a, uint32(o)))
	if cg == 0 {
		goto L
	}
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	switch ch - 1 {
	case 0, 4:
		ci = ch
		goto M
	default:
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	if mZ != 0 {
		ci = ch
		goto M
	}
	ci = 0
M:
	if ci == 16 {
		goto dg
	}
L:
	Fn14959(m)
	a = m.M
	m0 = m.ExcPending
	if m0 != 0 {
		goto a
	}
	Fn14960(m, 8977723, 3612, 8439075)
	a = m.M
	m1 = m.ExcPending
	if m1 != 0 {
		goto a
	}
	fK = 0
	Fn13931(m, l0, 50, 147, fK, fK)
	a = m.M
	m2 = m.ExcPending
	if m2 != 0 {
		goto a
	}
	y = fJ
	z = o
g:
	Fn15645(m, R)
	a = m.M
	nn = m.ExcPending
	if nn != 0 {
		goto a
	}
	Fn14126(m, z, 23326660)
	a = m.M
	no = m.ExcPending
	if no != 0 {
		goto a
	}
	fS = y
dh:
	m.G0 = n + 48
	if fS == 0 {
		goto b
	}
	C = 2
	goto f
dc:
	mD = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	ce = *(*int32)(unsafe.Add(a, uint32(mD)+20))
	fE = *(*int32)(unsafe.Add(a, uint32(ce)+124))
	if fE != 0 {
		aO = fE
		goto w
	}
	fF = *(*int32)(unsafe.Add(a, uint32(ce)+104))
	if fF == 0 {
		fG = ce
		goto dd
	}
	aO = fF
	goto w
de:
	Fn14959(m)
	a = m.M
	mK = m.ExcPending
	if mK != 0 {
		goto a
	}
	Fn14960(m, 8977723, 3586, 8439075)
	a = m.M
	mL = m.ExcPending
	if mL != 0 {
		goto a
	}
	cf = 0
	Fn13931(m, l0, 80, 524294, cf, cf)
	a = m.M
	mM = m.ExcPending
	if mM != 0 {
		goto a
	}
	fS = cf
	goto dh
df:
	Fn14959(m)
	a = m.M
	mP = m.ExcPending
	if mP != 0 {
		goto a
	}
	Fn14960(m, 8977723, 3590, 8439075)
	a = m.M
	mQ = m.ExcPending
	if mQ != 0 {
		goto a
	}
	fH = 0
	Fn13931(m, l0, 80, 786691, fH, fH)
	a = m.M
	mR = m.ExcPending
	if mR != 0 {
		goto a
	}
	y = 0
	z = 0
	goto g
dg:
	cj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m3 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	fL = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = m3 - fL
	if uint32(cj) < uint32(aP) {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cj - aP
	*(*int32)(unsafe.Add(a, uint32(l1))) = aP + fL
	if aP != cj {
		goto dj
	}
	fM = 0
	na = *(*int32)(unsafe.Add(a, uint32(o)))
	fN = *(*int32)(unsafe.Add(a, uint32(na)+4))
	nb = *(*int32)(unsafe.Add(a, uint32(fN)+8))
	nc = *(*int32)(unsafe.Add(a, uint32(fN)))
	nd = Fn14986(m, R, n+16, n+12, nb, nc)
	a = m.M
	ne = m.ExcPending
	if ne != 0 {
		goto a
	}
	if nd <= 0 {
		goto dk
	}
	ni = *(*int32)(unsafe.Add(a, uint32(n)+12))
	nj = Fn13384(m, l0, n+16, ni, 0)
	a = m.M
	nk = m.ExcPending
	if nk != 0 {
		goto a
	}
	if nj == 0 {
		y = fM
		z = o
		goto g
	}
	fP = 1
	fQ = -1
	fR = 2
	nl = Fn15658(m, R, fQ, fQ, fR, fR, 0)
	a = m.M
	nm = m.ExcPending
	if nm != 0 {
		goto a
	}
	if nl <= 0 {
		y = fP
		z = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = 1
	y = fP
	z = o
	goto g
di:
	Fn14959(m)
	a = m.M
	m4 = m.ExcPending
	if m4 != 0 {
		goto a
	}
	Fn14960(m, 8977723, 3617, 8439075)
	a = m.M
	m5 = m.ExcPending
	if m5 != 0 {
		goto a
	}
	ck = 0
	Fn13931(m, l0, 80, 147, ck, ck)
	a = m.M
	m6 = m.ExcPending
	if m6 != 0 {
		goto a
	}
	y = ck
	z = o
	goto g
dj:
	Fn14959(m)
	a = m.M
	m7 = m.ExcPending
	if m7 != 0 {
		goto a
	}
	Fn14960(m, 8977723, 3622, 8439075)
	a = m.M
	m8 = m.ExcPending
	if m8 != 0 {
		goto a
	}
	cl = 0
	Fn13931(m, l0, 80, 147, cl, cl)
	a = m.M
	m9 = m.ExcPending
	if m9 != 0 {
		goto a
	}
	y = cl
	z = o
	goto g
dk:
	Fn14959(m)
	a = m.M
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
	Fn14960(m, 8977723, 3632, 8439075)
	a = m.M
	ng = m.ExcPending
	if ng != 0 {
		goto a
	}
	fO = 0
	Fn13931(m, l0, 50, 147, fO, fO)
	a = m.M
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	y = fM
	z = o
	goto g
ai:
	fT = 0
	np = m.G0
	s = np - 80
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 32
	nq = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	fU = *(*int32)(unsafe.Add(a, uint32(nq)+24))
	if fU&4194304 != 0 {
		goto dl
	}
	cm = fU << 8 >> 31 & 1013
dm:
	if cm == 0 {
		goto dn
	}
	fW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	nu = Fn13959(m, l0, s+48)
	a = m.M
	nv = m.ExcPending
	if nv != 0 {
		goto a
	}
	if nu <= 0 {
		goto do
	}
	nz = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	fY = *(*int32)(unsafe.Add(a, uint32(nz)+20))
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)+124))
	if fZ != 0 {
		f1 = fZ
		goto N
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(fY)+104))
	if f0 != 0 {
		f1 = f0
		goto N
	}
	Fn14959(m)
	a = m.M
	nA = m.ExcPending
	if nA != 0 {
		goto a
	}
	Fn14960(m, 8977723, 3684, 9163223)
	a = m.M
	nB = m.ExcPending
	if nB != 0 {
		goto a
	}
	cn = 0
	Fn13931(m, l0, 80, 236, cn, cn)
	a = m.M
	nC = m.ExcPending
	if nC != 0 {
		goto a
	}
	A = 0
	B = cn
h:
	Fn15645(m, A)
	a = m.M
	n8 = m.ExcPending
	if n8 != 0 {
		goto a
	}
	f6 = B
dp:
	m.G0 = s + 80
	if f6 == 0 {
		goto b
	}
	C = 2
	goto f
dl:
	cm = 1188
	goto dm
dn:
	Fn14959(m)
	a = m.M
	nr = m.ExcPending
	if nr != 0 {
		goto a
	}
	Fn14960(m, 8977723, 3672, 9163223)
	a = m.M
	ns = m.ExcPending
	if ns != 0 {
		goto a
	}
	fV = 0
	Fn13931(m, l0, 80, 786691, fV, fV)
	a = m.M
	nt = m.ExcPending
	if nt != 0 {
		goto a
	}
	f6 = fT
	goto dp
do:
	Fn14959(m)
	a = m.M
	nw = m.ExcPending
	if nw != 0 {
		goto a
	}
	Fn14960(m, 8977723, 3677, 9163223)
	a = m.M
	nx = m.ExcPending
	if nx != 0 {
		goto a
	}
	fX = 0
	Fn13931(m, l0, 80, 786691, fX, fX)
	a = m.M
	ny = m.ExcPending
	if ny != 0 {
		goto a
	}
	A = 0
	B = fT
	goto h
N:
	nD = *(*int32)(unsafe.Add(a, uint32(fW)))
	nE = *(*int32)(unsafe.Add(a, uint32(fW)+672))
	p = Fn15646(m, nD, f1, nE)
	a = m.M
	nF = m.ExcPending
	if nF != 0 {
		goto a
	}
	if p == 0 {
		goto dq
	}
	aQ = 0
	nJ = Fn14985(m, p)
	a = m.M
	nK = m.ExcPending
	if nK != 0 {
		goto a
	}
	if nJ <= 0 {
		goto dr
	}
	nO = Fn15658(m, p, -1, 1024, 8, 32, s+48)
	a = m.M
	nP = m.ExcPending
	if nP != 0 {
		goto a
	}
	if nO <= 0 {
		goto ds
	}
	nT = Fn15658(m, p, -1, 1024, 12, cm, 0)
	a = m.M
	nU = m.ExcPending
	if nU != 0 {
		goto a
	}
	if nT <= 0 {
		goto dt
	}
	nY = *(*int32)(unsafe.Add(a, uint32(l1)))
	nZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n0 = Fn14986(m, p, s+16, s+12, nY, nZ)
	a = m.M
	n1 = m.ExcPending
	if n1 != 0 {
		goto a
	}
	if n0 <= 0 {
		goto du
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	n6 = Fn13384(m, l0, s+16, n5, 0)
	a = m.M
	n7 = m.ExcPending
	if n7 != 0 {
		goto a
	}
	A = p
	B = base.B2i32(n6 != 0)
	goto h
dq:
	Fn14959(m)
	a = m.M
	nG = m.ExcPending
	if nG != 0 {
		goto a
	}
	Fn14960(m, 8977723, 3690, 9163223)
	a = m.M
	nH = m.ExcPending
	if nH != 0 {
		goto a
	}
	co = 0
	Fn13931(m, l0, 80, 524294, co, co)
	a = m.M
	nI = m.ExcPending
	if nI != 0 {
		goto a
	}
	A = 0
	B = co
	goto h
dr:
	Fn14959(m)
	a = m.M
	nL = m.ExcPending
	if nL != 0 {
		goto a
	}
	Fn14960(m, 8977723, 3694, 9163223)
	a = m.M
	nM = m.ExcPending
	if nM != 0 {
		goto a
	}
	f2 = 0
	Fn13931(m, l0, 80, 786691, f2, f2)
	a = m.M
	nN = m.ExcPending
	if nN != 0 {
		goto a
	}
	A = p
	B = aQ
	goto h
ds:
	Fn14959(m)
	a = m.M
	nQ = m.ExcPending
	if nQ != 0 {
		goto a
	}
	Fn14960(m, 8977723, 3701, 9163223)
	a = m.M
	nR = m.ExcPending
	if nR != 0 {
		goto a
	}
	f3 = 0
	Fn13931(m, l0, 80, 274, f3, f3)
	a = m.M
	nS = m.ExcPending
	if nS != 0 {
		goto a
	}
	A = p
	B = aQ
	goto h
dt:
	Fn14959(m)
	a = m.M
	nV = m.ExcPending
	if nV != 0 {
		goto a
	}
	Fn14960(m, 8977723, 3708, 9163223)
	a = m.M
	nW = m.ExcPending
	if nW != 0 {
		goto a
	}
	f4 = 0
	Fn13931(m, l0, 80, 274, f4, f4)
	a = m.M
	nX = m.ExcPending
	if nX != 0 {
		goto a
	}
	A = p
	B = aQ
	goto h
du:
	Fn14959(m)
	a = m.M
	n2 = m.ExcPending
	if n2 != 0 {
		goto a
	}
	Fn14960(m, 8977723, 3715, 9163223)
	a = m.M
	n3 = m.ExcPending
	if n3 != 0 {
		goto a
	}
	f5 = 0
	Fn13931(m, l0, 50, 147, f5, f5)
	a = m.M
	n4 = m.ExcPending
	if n4 != 0 {
		goto a
	}
	A = p
	B = aQ
	goto h
bn:
	Fn14959(m)
	a = m.M
	od = m.ExcPending
	if od != 0 {
		goto a
	}
	Fn14960(m, 8977723, 3337, 8999543)
	a = m.M
	oe = m.ExcPending
	if oe != 0 {
		goto a
	}
	gb = 0
	Fn13931(m, l0, 80, 524303, gb, gb)
	a = m.M
	of = m.ExcPending
	if of != 0 {
		goto a
	}
	goto b
dv:
	oK = Fn13384(m, l0, S, 48, 0)
	a = m.M
	oL = m.ExcPending
	if oL != 0 {
		goto a
	}
	Fn15841(m, S, 8977723, 3399)
	a = m.M
	oM = m.ExcPending
	if oM != 0 {
		goto a
	}
	Fn15645(m, H)
	a = m.M
	oN = m.ExcPending
	if oN != 0 {
		goto a
	}
	if oK == 0 {
		goto b
	}
	C = 2
	goto f
bo:
	Fn14959(m)
	a = m.M
	oj = m.ExcPending
	if oj != 0 {
		goto a
	}
	Fn14960(m, 8977723, 3343, 8999543)
	a = m.M
	ok = m.ExcPending
	if ok != 0 {
		goto a
	}
	gc = 0
	Fn13931(m, l0, 80, 524294, gc, gc)
	a = m.M
	ol = m.ExcPending
	if ol != 0 {
		goto a
	}
	goto v
dw:
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0 + 2036
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(c))) = 8668670
	aR = c + 20
	ot = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2010)))
	if ot&128 != 0 {
		goto dx
	}
	aT = aR
dy:
	cp = c + 520
	*(*int32)(unsafe.Add(a, uint32(cp)+16)) = 0
	gp = 0
	*(*int64)(unsafe.Add(a, uint32(cp)+8)) = gp
	*(*int64)(unsafe.Add(a, uint32(cp))) = gp
	ov = *(*int32)(unsafe.Add(a, uint32(c)+536))
	*(*int32)(unsafe.Add(a, uint32(aT)+16)) = ov
	pb = *(*int64)(unsafe.Add(a, uint32(c)+528))
	*(*int64)(unsafe.Add(a, uint32(aT)+8)) = pb
	pc = *(*int64)(unsafe.Add(a, uint32(c)+520))
	*(*int64)(unsafe.Add(a, uint32(aT))) = pc
	ow = Fn15651(m, H, c)
	a = m.M
	ox = m.ExcPending
	if ox != 0 {
		goto a
	}
	if ow != 0 {
		goto dz
	}
dA:
	Fn14959(m)
	a = m.M
	oA = m.ExcPending
	if oA != 0 {
		goto a
	}
	Fn14960(m, 8977723, 3377, 8999543)
	a = m.M
	oB = m.ExcPending
	if oB != 0 {
		goto a
	}
	ge = 0
	Fn13931(m, l0, 51, 147, ge, ge)
	a = m.M
	oC = m.ExcPending
	if oC != 0 {
		goto a
	}
	goto v
bp:
	oo = Fn16395(m, H, 7)
	a = m.M
	op = m.ExcPending
	if op != 0 {
		goto a
	}
	if 0 < oo {
		goto dw
	}
	goto bq
dx:
	aS = c + 520
	*(*int64)(unsafe.Add(a, uint32(aS)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = l0 + 36
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(aS))) = 8668730
	ou = *(*int32)(unsafe.Add(a, uint32(c)+536))
	*(*int32)(unsafe.Add(a, uint32(aR)+16)) = ou
	o9 = *(*int64)(unsafe.Add(a, uint32(c)+528))
	*(*int64)(unsafe.Add(a, uint32(aR)+8)) = o9
	pa = *(*int64)(unsafe.Add(a, uint32(c)+520))
	*(*int64)(unsafe.Add(a, uint32(aR))) = pa
	aT = c + 40
	goto dy
dB:
	oD = *(*int32)(unsafe.Add(a, uint32(c)+540))
	if oD == 48 {
		goto dv
	}
	Fn15844(m, S, 48)
	a = m.M
	oE = m.ExcPending
	if oE != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	oF = m.ExcPending
	if oF != 0 {
		goto a
	}
	Fn14960(m, 8977723, 3387, 8999543)
	a = m.M
	oG = m.ExcPending
	if oG != 0 {
		goto a
	}
	gf = 0
	Fn13931(m, l0, 51, 147, gf, gf)
	a = m.M
	oH = m.ExcPending
	if oH != 0 {
		goto a
	}
	goto v
dz:
	oy = Fn14986(m, H, S, c+540, f9, f8)
	a = m.M
	oz = m.ExcPending
	if oz != 0 {
		goto a
	}
	if 0 < oy {
		goto dB
	}
	goto dA
Z:
	oW = *(*int32)(unsafe.Add(a, uint32(l0)+2216))
	Fn15841(m, oW, 8744584, 487)
	a = m.M
	oX = m.ExcPending
	if oX != 0 {
		goto a
	}
	gl = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+2216)) = gl
	if I == gl {
		goto O
	}
	gm = Fn15855(m, gj, I, 8744584, 496)
	a = m.M
	oY = m.ExcPending
	if oY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2216)) = gm
	if gm != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2220)) = 0
	Fn14959(m)
	a = m.M
	oZ = m.ExcPending
	if oZ != 0 {
		goto a
	}
	Fn14960(m, 8977723, 4724, 8632048)
	a = m.M
	o0 = m.ExcPending
	if o0 != 0 {
		goto a
	}
	gn = 0
	Fn13931(m, l0, 80, 786691, gn, gn)
	a = m.M
	o1 = m.ExcPending
	if o1 != 0 {
		goto a
	}
	ct = 0
	goto x
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+2220)) = I
	ct = 3
	goto x
}
func Fn20897(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, c8, bC, jQ, bD, jR, E, c9, da, db, bE, jS, bF, dc, bG, jT int64
	var bH, dd, F, de, df, G, dg, dh, jU, jV, bI, di, H, dj, jW, jX int64
	var I, dk, dl, jY, J, K, dm, dn, jZ, L, do, dp, j0, dq, dr, N int64
	var ds, dt, du, O, dv, j1, j2, dw, P, dx, j3, j4, Q, dy, dz, j5 int64
	var dA, R, dB, dC, dD, S, dE, j6, j7, T, dF, dG, dH, dI, j8, dJ int64
	var bJ, dK, U, dL, dM, dN, dO, dP, ah, bK, V, dQ, dR, j9, dS, ai int64
	var W, dT, dU, ka int64
	var kb, b, bL, kc, kd, dV, a2, ke, kf, aj, kg, dW, kh, ki, kj, kk int32
	var kl, dX, km, bM, kn, ko, t, X, kp, dY, kq, kr, a3, ks, dZ, kt int32
	var ku, d0, kv, kw, p, d1, d2, kx, ak, a4, Y, u, ky, kz, kA, d3 int32
	var d4, d5, bN, bO, d6, d7, d8, d9, bP, al, ea, kB, kC, eb, ec, kD int32
	var ed, am, bQ, an, ee, kE, kF, kG, kH, kI, bR, ao, bS, ef, ap, kJ int32
	var kK, aq, kL, kM, kN, eg, eh, kO, kP, ei, ej, ar, ek, kQ, kR, kS int32
	var el, em, kT, en, eo, kU, ep, kV, kW, kX, kY, kZ, eq, er, k0, k1 int32
	var a5, bT, es, k2, k3, et, a6, k4, k5, as, k6, eu, k7, k8, k9, la int32
	var lb, lc, ld, ev, le, ew, lf, lg, ex, lh, a7, bU, ey, li, lj, a8 int32
	var bV, ez, lk, ll, lm, ln, lo, lp, eA, a9, lq, lr, at, ls, eB, lt int32
	var lu, lv, lw, lx, eC, ly, eD, lz, lA, lB, lC, lD, au, av, Z, eE int32
	var aa, eF, eG, lE, lF, lG, lH, lI, aw, d, bW, lJ, lK, lL, e, j int32
	var lM, q, s, ba, eH, bX, eI, eJ, lN, eK, lO, lP, lQ, lR, lS, bb int32
	var eL, bY, eM, lT, lU, eN, eO, lV, lW, eP, eQ, ax, eR, lX, lY, lZ int32
	var eS, eT, l4, eU, eV, l5, eW, l6, l7, l8, l9, ma, eX, eY, mb, bZ int32
	var mc, md, me, bc, eZ, b0, e0, mf, mg, e1, e2, mh, mi, e3, e4, ay int32
	var e5, mj, mk, ml, e6, e7, mm, e8, e9, mn, fa, mo, mp, mq, mr, ms int32
	var fb, fc, mt, fd, mu, mv, mw, bd, fe, b1, ff, mx, fg, my, mz, mA int32
	var mB, be, fh, b2, fi, mC, mD, fj, mE, mF, mG, fk, fl, mH, mI, mJ int32
	var mK, fm, bf, fn, b3, fo, fp, mL, mM, mN, fq, mO, mP, b4, b5, fr int32
	var az, mQ, o, r, fs, bg, mR, mS, aA, bh, ab, v, mT, mU, mV, ft int32
	var fu, fv, b6, b7, fw, fx, fy, fz, b8, aB, fA, mW, mX, fB, fC, mY int32
	var fD, aC, mZ, aD, bi, ac, w, m0, m1, m2, fE, fF, fG, b9, ca, fH int32
	var fI, fJ, fK, cb, aE, fL, m3, m4, fM, fN, m5, fO, aF, n, m6, fP int32
	var m7, m8, m9, na, nb, nc, nd, ne, nf, ng, nh, ni, nj, nk, nl, nm int32
	var nn, no, np, fQ, nq, aG, bj, ad, x, nr, ns, nt, fR, fS, fT, cc int32
	var cd, fU, fV, fW, fX, ce, aH, fY, nu, nv, fZ, f0, nw, f1, aI, nx int32
	var aJ, bk, ae, y, ny, nz, nA, f2, f3, f4, cf, cg, f5, f6, f7, f8 int32
	var ch, aK, f9, nB, nC, ga, gb, nD, gc, aL, bl, ci, cj, nE, nF, nG int32
	var gd, nH, ge, gf, nI, gg, ck, gh, gi, gj, gk, gl, nJ, nK, nL, nM int32
	var nN, cl, nO, gm, gn, nP, nQ, gp, gq, gr, gs, aM, gt, gu, nR, gv int32
	var nS, cm, bm, cn, gw, bn, nT, nU, aN, nV, nW, gx, gy, nX, nY, gz int32
	var gA, aO, gB, nZ, n0, n1, gC, gD, n2, gE, gF, n3, gG, n4, n5, n6 int32
	var n7, n8, gH, gI, n9, gJ, gK, co, oa, gL, ob, aP, bo, af, z, oc int32
	var od, oe, gM, gN, gO, cp, cq, gP, gQ, gR, gS, cr, aQ, gT, of, og int32
	var gU, gV, oh, gW, aR, cs, gX, bp, oi, oj, ok, f, ol, om, gY, gZ int32
	var on, oo, g0, g1, aS, g2, op, oq, or, g3, g4, os, g5, g6, ot, g7 int32
	var ou, ov, ow, ox, oy, g8, g9, oz, oA, oB, ha, hb, oC, oD, hc, hd int32
	var aT, he, oE, oF, oG, hf, hg, oH, hh, hi, oI, hj, oJ, oK, oL, oM int32
	var oN, hk, hl, oO, hm, hn, ho, aU, oP, oQ, oR, ct, oS, oT, oU, hp int32
	var hq, oV, oW, hr, hs, aV, ht, oX, oY, oZ, hu, hv, o0, hw, hx, o1 int32
	var hy, o2, o3, o4, o5, o6, hz, hA, o7, hB, hC, cu, bq, cv, o8, br int32
	var hD, hE, hF, o9, hG, hH, pa, pb, hI, hJ, pc, pd, pe, hK, pf, hL int32
	var hM, pg, hN, cw, hO, hP, hQ, hR, hS, ph, pi, pj, pk, pl, cx, pm int32
	var hT, hU, pn, hV, po, bs, pp, hW, pq, cy, pr, ps, pt, pu, hX, pv int32
	var hY, hZ, pw, h0, cz, h1, h2, h3, h4, h5, px, py, pz, pA, pB, cA int32
	var pC, h6, h7, pD, h8, pE, h9, ia, bt, ib, cB, pF, pG, pH, cC, pI int32
	var pJ, pK, ic, id, pL, pM, ie, ig, aW, ih, pN, pO, pP, ii, ij, pQ int32
	var ik, il, pR, im, pS, pT, pU, pV, pW, in, io, pX, ip, iq, ir, cD int32
	var pY, cE, pZ, cF, p0, cG, p1, cH, p2, cI, p3, cJ, p4, cK, p5, h int32
	var i, p6, p7, is, bu, it, cL, iu, p8, p9, bv, iv, cM, iw, qa, qb int32
	var qc, qd, qe, qf, qg, qh, qi, cN, qj, qk, ix, ql, iy, iz, qm, iA int32
	var cO, iB, iC, iD, iE, iF, iG, qn, ag, qo, cP, qp, qq, bw, cQ, iH int32
	var qr, qs, bx, cR, iI, qt, qu, by, cS, iJ, qv, qw, qx, cT, qy, cU int32
	var qz, cV, qA, cW, qB, cX, qC, cY, qD, k, l, qE, qF, qG, qH, qI int32
	var qJ, iK, qK, iL, iM, qL, iN, cZ, iO, iP, iQ, iR, iS, qM, qN, qO int32
	var qP, qQ, c0, qR, iT, iU, qS, iV, qT, qU, iW, iX, qV, qW, iY, iZ int32
	var aX, i0, qX, qY, qZ, i1, i2, q0, i3, i4, q1, i5, q2, q3, q4, q5 int32
	var q6, i6, i7, q7, i8, bz, i9, c1, ja, q8, q9, ra, rb, rc, jb, jc int32
	var rd, re, jd, je, aY, jf, rf, rg, rh, jg, jh, ri, ji, jj, rj, jk int32
	var rk, rl, rm, rn, ro, jl, jm, rp, c2, rq, rr, rs, g, rt, ru, jn int32
	var jo, rv, rw, jp, jq, aZ, jr, rx, ry, rz, js, jt, rA, ju, jv, rB int32
	var jw, rC, rD, rE, rF, rG, jx, jy, rH, rI, rJ, rK, rL, rM, A, jz int32
	var rN, rO, jA, jB, rP, rQ, jC, jD, a0, jE, rR, rS, rT, jF, jG, rU int32
	var jH, jI, rV, jJ, rW, rX, rY, rZ, r0, jK, jL, r1, jM, r2, bA, r3 int32
	var r4, r5, c int32
	var r6, c3, r7, r8, B, r9, sa, c4, sb, c5, bB, c6, sc, sd, se, c7 float64
	var sf, sg, sh, si, C, jN, jO, sj, a1, sk, sl, sm, sn float64
	var jP, so float32
	_, _, _ = lK, nj, nl
	D = 0
	kb = m.G0
	b = kb - 176
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = D
	*(*int64)(unsafe.Add(a, uint32(l3)+32)) = D
	*(*int64)(unsafe.Add(a, uint32(l3)+24)) = D
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = D
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(l3))) = D
	if l1 == 0 {
		goto ax
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	X = int32(*(*uint16)(unsafe.Add(a, uint32(t)+16)))
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(X&63)+uint32(_consts[60]))))
	dY = 1
	if uint32((kp-dY)&255) <= uint32(dY) {
		goto ay
	}
	dZ = 514
	if X&dZ != dZ {
		goto K
	}
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(t)+18)))
	if kt != 1 {
		goto K
	}
	ku = *(*int32)(unsafe.Add(a, uint32(t)+8))
	p = ku
az:
	if p == 0 {
		goto aA
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b + 112
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b + 116
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b + 120
	d2 = p + base.B2i32(d1 == 45)
	kx = m.G0
	ak = kx - 16
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = b + 80
	a4 = d2
	Y = 8949406
	u = 0
aB:
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+1)))
	kz = int32(*(*int8)(unsafe.Add(a, uint32(Y)+2)))
	kA = int32(*(*uint16)(unsafe.Add(a, uint32(kz<<1)+uint32(_consts[61]))))
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+3)))
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if d4 == 48 {
		goto aC
	}
	d5 = d4 - 49
	bN = a4
	bO = d5
	d6 = 0
aD:
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	if uint32((d7-58)&255) < 246 {
		am = u
		goto h
	}
	d8 = 1
	d9 = d6*10 + d7 - 48
	if bO&255 != 0 {
		bN = bN + d8
		bO = bO - d8
		d6 = d9
		goto aD
	}
	bP = a4 + d5&255 + 1
	al = d9
aE:
	if al < base.I32_extend8_s(ky-48) {
		am = u
		goto h
	}
	if kA < al {
		am = u
		goto h
	}
	if d3 == 0 {
		goto aF
	}
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	if d3 != kC {
		am = u
		goto h
	}
	eb = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	ec = 4
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = eb + ec
	kD = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = al
	ed = 1
	a4 = bP + ed
	Y = Y + ec
	u = u + ed
	goto aB
a:
	m.G0 = b + 176
	return c
f:
	if 2 <= l1 {
		goto aG
	}
aH:
	rN = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+40)))
	if rN != 0 {
		goto p
	}
	rO = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+41)))
	if rO == 0 {
		goto aI
	}
	jB = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(jB-10000) < 4294952583 {
		goto aJ
	}
	rP = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	rQ = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	jC = jB
	jD = rP
	a0 = rQ
aK:
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	if jE&1 == 0 {
		goto aL
	}
aJ:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = W
	*(*int64)(unsafe.Add(a, uint32(l3)+32)) = W
	*(*int64)(unsafe.Add(a, uint32(l3)+24)) = W
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = W
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(l3))) = W
	rR = 2
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(rR)
aM:
	jM = 1
	r2 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	if r2&2 != 0 {
		c = jM
		goto a
	}
	ka = *(*int64)(unsafe.Add(a, uint32(l3)))
	if 464269060799999 < uint64(ka) {
		c = jM
		goto a
	}
	bA = 0
	if l1 != 1 {
		c = bA
		goto a
	}
	r3 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+41)))
	if r3 == 0 {
		c = bA
		goto a
	}
	r4 = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if r4 < 29 {
		c = bA
		goto a
	}
	r5 = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+41)) = uint8(r5)
	c = bA
	goto a
aN:
	bB = *(*float64)(unsafe.Add(a, uint32(b)+168))
	*(*float64)(unsafe.Add(a, uint32(l3)+32)) = bB
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	lC = lB | 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(lC)
	if base.F64_ge(bB, float64(0)) == 0 {
		goto f
	}
	if base.F64_lt(bB, float64(5.3734845e+06)) == 0 {
		goto f
	}
	lD = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+40)) = uint8(lD)
	*(*int64)(unsafe.Add(a, uint32(l3))) = base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(bB, float64(8.64e+07)), float64(0.5)))
	goto f
i:
	c = 1
	goto a
L:
	*(*int64)(unsafe.Add(a, uint32(l3))) = 0
	goto i
aO:
	*(*int64)(unsafe.Add(a, uint32(a6))) = 0
	goto L
aP:
	dd = 0
	*(*int64)(unsafe.Add(a, uint32(a2))) = dd
	*(*int64)(unsafe.Add(a, uint32(l3))) = dd
	c = bL
	goto a
ax:
	bL = 1
	kc = Fn20909(m, l0)
	a = m.M
	kd = m.ExcPending
	if kd != 0 {
		goto b
	}
	if kc == 0 {
		c = bL
		goto a
	}
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c8 = *(*int64)(unsafe.Add(a, uint32(dV)+56))
	if c8 == 0 {
		goto aQ
	}
	bD = c8
aR:
	*(*int64)(unsafe.Add(a, uint32(l3))) = bD
	if bD <= 0 {
		c = bL
		goto a
	}
	km = 1
	*(*uint16)(unsafe.Add(a, uint32(l3)+40)) = uint16(km)
	bM = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+42)) = uint8(bM)
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = bM
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	ko = kn&231 | 8
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(ko)
	c = bM
	goto a
b:
	return 0
aQ:
	a2 = dV + 56
	ke = *(*int32)(unsafe.Add(a, uint32(l0)))
	kf = *(*int32)(unsafe.Add(a, uint32(ke)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(kf)))
	kg = *(*int32)(unsafe.Add(a, uint32(aj)))
	if kg < 2 {
		goto M
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aj)+72))
	if dW == 0 {
		goto M
	}
	kh = m.T0[dW].(func(*base.Module, int32, int32) int32)(m, aj, a2)
	a = m.M
	ki = m.ExcPending
	if ki != 0 {
		goto b
	}
	dX = kh
aS:
	if dX != 0 {
		goto aP
	}
	jQ = *(*int64)(unsafe.Add(a, uint32(a2)))
	bD = jQ
	goto aR
M:
	kj = *(*int32)(unsafe.Add(a, uint32(aj)+64))
	kk = m.T0[kj].(func(*base.Module, int32, int32) int32)(m, aj, b+120)
	a = m.M
	kl = m.ExcPending
	if kl != 0 {
		goto b
	}
	r6 = *(*float64)(unsafe.Add(a, uint32(b)+120))
	c3 = base.F64_mul(r6, float64(8.64e+07))
	if base.F64_lt(c3, float64(-9.223372036854775e+18)) != 0 {
		bC = int64(-9223372036854775807 - 1)
		goto N
	}
	if base.F64_gt(c3, float64(9.223372036854775e+18)) != 0 {
		bC = 9223372036854775807
		goto N
	}
	bC = base.I64_trunc_sat_f64_s(c3)
N:
	*(*int64)(unsafe.Add(a, uint32(a2))) = bC
	dX = kk
	goto aS
ay:
	if X&8 != 0 {
		goto aT
	}
	if X&36 != 0 {
		goto aU
	}
	if X&18 == 0 {
		B = float64(0)
		a3 = 1
		goto E
	}
	r8 = Fn19869(m, t)
	a = m.M
	kq = m.ExcPending
	if kq != 0 {
		goto b
	}
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	B = r8
	a3 = kr | 1
E:
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(a3)
	*(*float64)(unsafe.Add(a, uint32(l3)+32)) = B
	if base.F64_ge(B, float64(0)) == 0 {
		goto f
	}
	if base.F64_lt(B, float64(5.3734845e+06)) == 0 {
		goto f
	}
	ks = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+40)) = uint8(ks)
	*(*int64)(unsafe.Add(a, uint32(l3))) = base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(B, float64(8.64e+07)), float64(0.5)))
	goto f
aT:
	r7 = *(*float64)(unsafe.Add(a, uint32(t)))
	B = r7
	a3 = 1
	goto E
aU:
	jR = *(*int64)(unsafe.Add(a, uint32(t)))
	B = base.F64_convert_i64_s(jR)
	a3 = 1
	goto E
K:
	d0 = 1
	if X&d0 != 0 {
		c = d0
		goto a
	}
	kv = Fn19870(m, t, 1)
	a = m.M
	kw = m.ExcPending
	if kw != 0 {
		goto b
	}
	p = kv
	goto az
aA:
	c = 1
	goto a
O:
	k1 = Fn20911(m, p, l3)
	a = m.M
	if k1 == 0 {
		goto f
	}
	a5 = 0
aV:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(a5+p))))
	es = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+uint32(_consts[62]))))
	if bT == es {
		goto aW
	}
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+uint32(_consts[63]))))
	la = int32(*(*uint8)(unsafe.Add(a, uint32(es)+uint32(_consts[63]))))
	if k9 != la {
		goto P
	}
aX:
	a5 = a5 + 1
	goto aV
aY:
	if am != 3 {
		goto O
	}
	bQ = d2 + 9
Q:
	an = bQ + 1
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(ee)+uint32(_consts[64]))))
	if ee == 84 {
		bQ = an
		goto Q
	}
	if kE&1 != 0 {
		bQ = an
		goto Q
	}
	kF = Fn20911(m, an, l3)
	a = m.M
	if kF != 0 {
		goto aZ
	}
a0:
	kI = 256
	*(*uint16)(unsafe.Add(a, uint32(l3)+40)) = uint16(kI)
	bR = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = bR
	ao = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = ao
	bS = 0
	ef = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if d1 == 45 {
		goto a1
	}
	ap = ef
a2:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = ap
	if ao < 29 {
		aq = bS
		goto q
	}
	if int32(1)<<(uint(bR)%32)&5546 != 0 {
		aq = bS
		goto q
	}
	if bR != 2 {
		goto a3
	}
	if ap&3 == 0 {
		goto a4
	}
a5:
	aq = ao - 28
q:
	*(*uint8)(unsafe.Add(a, uint32(l3)+43)) = uint8(aq)
	kL = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	if kL == 0 {
		goto f
	}
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+40)))
	if kM != 0 {
		goto r
	}
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+41)))
	if kN == 0 {
		goto a6
	}
	eh = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(eh-10000) < 4294952583 {
		goto a7
	}
	kO = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	kP = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	ei = eh
	ej = kO
	ar = kP
a8:
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	if ek&1 == 0 {
		goto a9
	}
a7:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = E
	*(*int64)(unsafe.Add(a, uint32(l3)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(l3)+24)) = E
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l3))) = E
	kQ = 2
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(kQ)
ba:
	goto f
h:
	goto aY
aC:
	bP = a4
	al = 0
	goto aE
aF:
	ea = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = ea + 4
	kB = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = al
	am = u + 1
	goto h
aZ:
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if kG != 0 {
		goto O
	}
	kH = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+42)) = uint8(kH)
	goto a0
a1:
	ap = bS - ef
	goto a2
a3:
	aq = base.B2i32(ao == 31)
	goto q
R:
	aq = ao - 29
	goto q
a4:
	kJ = base.I32_rem_s(ap, int32(400))
	kK = base.I32_rem_s(ap, int32(100))
	if kK != 0 {
		goto R
	}
	if kJ == 0 {
		goto R
	}
	goto a5
r:
	goto ba
a9:
	kR = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+40)) = uint8(kR)
	kS = base.B2i32(ar < 3)
	if ar < 3 {
		goto bb
	}
	el = ar
bc:
	em = 306001
	kT = base.I32_div_s(el*em+em, int32(10000))
	en = ei - kS
	eo = 100
	kU = base.I32_div_u_s(en*36525+172251900, eo)
	ep = (en + 4800) & 65535
	kV = base.I32_div_u_s(ep, eo)
	kW = base.I32_div_u_s(ep, int32(400))
	c9 = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(ej+kT+kU-kV+kW+38), float64(-1524.5)), float64(8.64e+07)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = c9
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+42)))
	if kX == 0 {
		goto r
	}
	kY = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	kZ = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	r9 = *(*float64)(unsafe.Add(a, uint32(l3)+32))
	da = base.I64_extend_i32_s(kY*60000+kZ*3600000) + (base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(r9, float64(1000)), float64(0.5))) + c9)
	*(*int64)(unsafe.Add(a, uint32(l3))) = da
	eq = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	if eq == 0 {
		goto r
	}
	er = 0
	*(*uint16)(unsafe.Add(a, uint32(l3)+41)) = uint16(er)
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = er
	k0 = ek&230 | 8
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(k0)
	*(*int64)(unsafe.Add(a, uint32(l3))) = da - base.I64_extend_i32_s(eq*60000)
	goto r
a6:
	eg = 1
	ei = 2000
	ej = eg
	ar = eg
	goto a8
bb:
	el = ar + 12
	goto bc
P:
	ex = 0
	lh = Fn20121(m, p, b+168)
	a = m.M
	if ex < lh {
		goto aN
	}
	a7 = ex
bd:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(a7+p))))
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+uint32(_consts[65]))))
	if bU == ey {
		goto be
	}
	li = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+uint32(_consts[63]))))
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(ey)+uint32(_consts[63]))))
	if li == lj {
		goto S
	}
	a8 = 0
bf:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(a8+p))))
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+uint32(_consts[66]))))
	if bV == ez {
		goto bg
	}
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+uint32(_consts[63]))))
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(ez)+uint32(_consts[63]))))
	if lk != ll {
		goto i
	}
bh:
	a8 = a8 + 1
	goto bf
T:
	*(*int64)(unsafe.Add(a, uint32(l3))) = bF
	if bF <= 0 {
		goto i
	}
	le = 1
	*(*uint16)(unsafe.Add(a, uint32(l3)+40)) = uint16(le)
	ew = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+42)) = uint8(ew)
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = ew
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	lg = lf&231 | 8
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(lg)
	goto f
U:
	if ev != 0 {
		goto aO
	}
	jS = *(*int64)(unsafe.Add(a, uint32(a6)))
	bF = jS
	goto T
bi:
	lb = *(*int32)(unsafe.Add(a, uint32(as)+64))
	lc = m.T0[lb].(func(*base.Module, int32, int32) int32)(m, as, b+120)
	a = m.M
	ld = m.ExcPending
	if ld != 0 {
		goto b
	}
	sa = *(*float64)(unsafe.Add(a, uint32(b)+120))
	c4 = base.F64_mul(sa, float64(8.64e+07))
	if base.F64_lt(c4, float64(-9.223372036854775e+18)) != 0 {
		bE = int64(-9223372036854775807 - 1)
		goto V
	}
	if base.F64_gt(c4, float64(9.223372036854775e+18)) != 0 {
		bE = 9223372036854775807
		goto V
	}
	bE = base.I64_trunc_sat_f64_s(c4)
V:
	*(*int64)(unsafe.Add(a, uint32(a6))) = bE
	ev = lc
	goto U
W:
	goto bi
aW:
	if bT != 0 {
		goto aX
	}
	k2 = Fn20909(m, l0)
	a = m.M
	k3 = m.ExcPending
	if k3 != 0 {
		goto b
	}
	if k2 == 0 {
		goto P
	}
	et = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	db = *(*int64)(unsafe.Add(a, uint32(et)+56))
	if db != 0 {
		bF = db
		goto T
	}
	a6 = et + 56
	k4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)+20))
	as = *(*int32)(unsafe.Add(a, uint32(k5)))
	k6 = *(*int32)(unsafe.Add(a, uint32(as)))
	if k6 < 2 {
		goto W
	}
	eu = *(*int32)(unsafe.Add(a, uint32(as)+72))
	if eu == 0 {
		goto W
	}
	k7 = m.T0[eu].(func(*base.Module, int32, int32) int32)(m, as, a6)
	a = m.M
	k8 = m.ExcPending
	if k8 != 0 {
		goto b
	}
	ev = k7
	goto U
S:
	a7 = a7 + 1
	goto bd
X:
	lm = Fn20909(m, l0)
	a = m.M
	ln = m.ExcPending
	if ln != 0 {
		goto b
	}
	if lm == 0 {
		goto i
	}
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	lp = lo | 4
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(lp)
	eA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dc = *(*int64)(unsafe.Add(a, uint32(eA)+56))
	if dc == 0 {
		goto bj
	}
	bH = dc
bk:
	*(*int64)(unsafe.Add(a, uint32(l3))) = bH
	if bH <= 0 {
		goto i
	}
	ly = 1
	*(*uint16)(unsafe.Add(a, uint32(l3)+40)) = uint16(ly)
	eD = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+42)) = uint8(eD)
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = eD
	lz = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	lA = lz&231 | 8
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(lA)
	goto f
be:
	if bU == 0 {
		goto X
	}
	goto S
bg:
	if bV != 0 {
		goto bh
	}
	goto X
bl:
	*(*int64)(unsafe.Add(a, uint32(a9))) = 0
	goto L
bj:
	a9 = eA + 56
	lq = *(*int32)(unsafe.Add(a, uint32(l0)))
	lr = *(*int32)(unsafe.Add(a, uint32(lq)+20))
	at = *(*int32)(unsafe.Add(a, uint32(lr)))
	ls = *(*int32)(unsafe.Add(a, uint32(at)))
	if ls < 2 {
		goto Y
	}
	eB = *(*int32)(unsafe.Add(a, uint32(at)+72))
	if eB == 0 {
		goto Y
	}
	lt = m.T0[eB].(func(*base.Module, int32, int32) int32)(m, at, a9)
	a = m.M
	lu = m.ExcPending
	if lu != 0 {
		goto b
	}
	eC = lt
bm:
	if eC != 0 {
		goto bl
	}
	jT = *(*int64)(unsafe.Add(a, uint32(a9)))
	bH = jT
	goto bk
Y:
	lv = *(*int32)(unsafe.Add(a, uint32(at)+64))
	lw = m.T0[lv].(func(*base.Module, int32, int32) int32)(m, at, b+120)
	a = m.M
	lx = m.ExcPending
	if lx != 0 {
		goto b
	}
	sb = *(*float64)(unsafe.Add(a, uint32(b)+120))
	c5 = base.F64_mul(sb, float64(8.64e+07))
	if base.F64_lt(c5, float64(-9.223372036854775e+18)) != 0 {
		bG = int64(-9223372036854775807 - 1)
		goto Z
	}
	if base.F64_gt(c5, float64(9.223372036854775e+18)) != 0 {
		bG = 9223372036854775807
		goto Z
	}
	bG = base.I64_trunc_sat_f64_s(c5)
Z:
	*(*int64)(unsafe.Add(a, uint32(a9))) = bG
	eC = lw
	goto bm
aG:
	au = l3 + 8
	av = b + 128
	Z = 1
bn:
	eE = l2 + Z<<2
	aa = *(*int32)(unsafe.Add(a, uint32(eE)))
	eF = int32(*(*uint16)(unsafe.Add(a, uint32(aa)+16)))
	eG = 514
	if eF&eG != eG {
		goto aa
	}
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+18)))
	if lE != 1 {
		goto aa
	}
	lF = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	aw = aa
	d = lF
ab:
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(aw)+16)))
	if bW&2 != 0 {
		goto bo
	}
	if bW&17 != 0 {
		goto F
	}
bp:
	lK = Fn19987(m, aw, 1)
	a = m.M
	lL = m.ExcPending
	if lL != 0 {
		goto b
	}
F:
	e = 1
	if d == 0 {
		c = e
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[63]))))
	switch lM - 43 {
	case 0, 2, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto bq
	default:
		c = e
		goto a
	case 54:
		goto br
	case 56:
		goto bs
	case 59:
		goto bt
	case 63:
		goto bu
	case 65:
		goto bv
	case 72:
		goto bw
	case 74:
		goto bx
	case 76:
		goto by
	}
bz:
	goto aH
aa:
	if eF&1 != 0 {
		aw = aa
		d = 0
		goto ab
	}
	lG = Fn19870(m, aa, 1)
	a = m.M
	lH = m.ExcPending
	if lH != 0 {
		goto b
	}
	lI = *(*int32)(unsafe.Add(a, uint32(eE)))
	aw = lI
	d = lG
	goto ab
bo:
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+18)))
	if lJ == 1 {
		goto F
	}
	if bW&17 == 0 {
		goto bp
	}
	goto F
c:
	jz = Z + 1
	if jz != l1 {
		Z = jz
		goto bn
	}
	goto bz
g:
	if A != 0 {
		c = e
		goto a
	}
	goto c
ac:
	bz = 0
	i9 = j
bA:
	c1 = i9 & 255
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+uint32(_consts[67]))))
	if c1 == ja {
		goto bB
	}
	rK = int32(*(*uint8)(unsafe.Add(a, uint32(c1)+uint32(_consts[63]))))
	rL = int32(*(*uint8)(unsafe.Add(a, uint32(ja)+uint32(_consts[63]))))
	if rK != rL {
		c = e
		goto a
	}
bC:
	rM = int32(*(*uint8)(unsafe.Add(a, uint32(bz+fm))))
	bz = bz + 1
	i9 = rM
	goto bA
ad:
	qG = Fn20121(m, d+8, b+168)
	a = m.M
	if qG <= 0 {
		c = e
		goto a
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+168))
	if base.F64_ge(a1, float64(0)) == 0 {
		c = e
		goto a
	}
	if base.F64_lt(a1, float64(7)) == 0 {
		c = e
		goto a
	}
	if base.F64_ne(a1, base.F64_trunc(a1)) != 0 {
		c = e
		goto a
	}
	qH = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+41)))
	if qH != 0 {
		goto ae
	}
	qI = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+40)))
	if qI == 0 {
		goto bD
	}
	dD = *(*int64)(unsafe.Add(a, uint32(l3)))
	if 464269060800000 <= uint64(dD) {
		goto bE
	}
	dE = base.I64_div_u_s(dD+43200000, int64(86400000))
	iK = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i64_u(dE), float64(32044.75)), float64(36524.25)))
	qK = base.I32_div_s(iK+48, int32(-4))
	iL = base.I32_wrap_i64(dE) + iK + qK + 1498
	iM = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i32_s(iL), float64(-122.1)), float64(365.25)))
	qL = base.I32_div_u_s(iM&32767*36525, int32(100))
	iN = iL - qL
	cZ = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_convert_i32_s(iN), float64(30.6001)))
	if cZ < 14 {
		goto bF
	}
	iO = -13
bG:
	iP = iO + cZ
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = iP
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = iN - base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_convert_i32_s(cZ), float64(30.6001)))
	if 2 < iP {
		goto bH
	}
	iQ = -4715
bI:
	iR = iQ + iM
	iS = 8
bJ:
	qM = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+41)) = uint8(qM)
	*(*int32)(unsafe.Add(a, uint32(l3+iS))) = iR
ae:
	qN = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+42)))
	if qN == 0 {
		goto bK
	}
bL:
	iV = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+40)) = uint8(iV)
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = iV
	qT = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+40)))
	if qT != 0 {
		goto s
	}
	qU = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+41)))
	if qU == 0 {
		goto bM
	}
	iX = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(iX-10000) < 4294952583 {
		goto bN
	}
	qV = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	qW = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	iY = iX
	iZ = qV
	aX = qW
bO:
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	if i0&1 == 0 {
		goto bP
	}
bN:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = T
	*(*int64)(unsafe.Add(a, uint32(l3)+32)) = T
	*(*int64)(unsafe.Add(a, uint32(l3)+24)) = T
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = T
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(l3))) = T
	qX = 2
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(qX)
bQ:
	i8 = 0
	*(*uint16)(unsafe.Add(a, uint32(l3)+41)) = uint16(i8)
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = i8
	dH = base.I64_extend_i32_s(base.I32_trunc_sat_f64_s(a1))
	dI = *(*int64)(unsafe.Add(a, uint32(l3)))
	j8 = base.I64_div_s(dI+129600000, int64(86400000))
	dJ = 7
	bJ = base.I64_rem_s(j8, dJ)
	if dH < bJ {
		goto bR
	}
	dK = bJ
bS:
	*(*int64)(unsafe.Add(a, uint32(l3))) = (dH-dK)*86400000 + dI
	goto c
e:
	qE = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	qF = int32(*(*uint8)(unsafe.Add(a, uint32(qE)+uint32(_consts[63]))))
	if qF != k {
		c = e
		goto a
	}
	goto ad
bT:
	if b4&223 != 69 {
		goto bU
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if cT == 0 {
		k = s
		l = 9290232
		goto e
	}
	if cT&223 != 69 {
		goto bV
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if cU == 0 {
		k = s
		l = 9290233
		goto e
	}
	if cU&223 != 75 {
		goto bW
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if cV == 0 {
		k = s
		l = 9290234
		goto e
	}
	if cV&223 != 68 {
		goto bX
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if cW == 0 {
		k = s
		l = 9290235
		goto e
	}
	if cW&223 != 65 {
		goto bY
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if cX == 0 {
		k = s
		l = 9290236
		goto e
	}
	if cX&223 != 89 {
		goto bZ
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	if cY == 0 {
		k = s
		l = 9290237
		goto e
	}
	if cY == 32 {
		goto ad
	}
	qD = int32(*(*uint8)(unsafe.Add(a, uint32(cY)+uint32(_consts[63]))))
	k = qD
	l = 9290237
	goto e
af:
	qg = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+40)))
	if qg == 0 {
		goto b0
	}
	cN = d + 9
	qj = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+41)))
	if qj != 0 {
		ag = cN
		goto G
	}
	dA = *(*int64)(unsafe.Add(a, uint32(l3)))
	if 464269060800000 <= uint64(dA) {
		goto b1
	}
	dB = base.I64_div_u_s(dA+43200000, int64(86400000))
	ix = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i64_u(dB), float64(32044.75)), float64(36524.25)))
	ql = base.I32_div_s(ix+48, int32(-4))
	iy = base.I32_wrap_i64(dB) + ix + ql + 1498
	iz = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i32_s(iy), float64(-122.1)), float64(365.25)))
	qm = base.I32_div_u_s(iz&32767*36525, int32(100))
	iA = iy - qm
	cO = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_convert_i32_s(iA), float64(30.6001)))
	if cO < 14 {
		goto b2
	}
	iB = -13
b3:
	iC = iB + cO
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = iC
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = iA - base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_convert_i32_s(cO), float64(30.6001)))
	if 2 < iC {
		goto b4
	}
	iD = -4715
b5:
	iE = iD + iz
	iF = cN
	iG = 8
b6:
	qn = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+41)) = uint8(qn)
	*(*int32)(unsafe.Add(a, uint32(l3+iG))) = iE
	ag = iF
G:
	qo = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+42)) = uint8(qo)
	dC = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+32)) = dC
	*(*int64)(unsafe.Add(a, uint32(l3)+20)) = dC
	cP = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+40)) = uint8(cP)
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = cP
	qp = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	qq = qp & 254
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(qq)
	bw = cP
b7:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(bw+ag))))
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+uint32(_consts[68]))))
	if cQ == iH {
		goto b8
	}
	qr = int32(*(*uint8)(unsafe.Add(a, uint32(cQ)+uint32(_consts[63]))))
	qs = int32(*(*uint8)(unsafe.Add(a, uint32(iH)+uint32(_consts[63]))))
	if qr == qs {
		goto ag
	}
	bx = 0
b9:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(bx+ag))))
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+uint32(_consts[69]))))
	if cR == iI {
		goto ca
	}
	qt = int32(*(*uint8)(unsafe.Add(a, uint32(cR)+uint32(_consts[63]))))
	qu = int32(*(*uint8)(unsafe.Add(a, uint32(iI)+uint32(_consts[63]))))
	if qt == qu {
		goto ah
	}
	by = 0
cb:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(by+ag))))
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(by)+uint32(_consts[70]))))
	if cS == iJ {
		goto cc
	}
	qv = int32(*(*uint8)(unsafe.Add(a, uint32(cS)+uint32(_consts[63]))))
	qw = int32(*(*uint8)(unsafe.Add(a, uint32(iJ)+uint32(_consts[63]))))
	if qv != qw {
		c = e
		goto a
	}
cd:
	by = by + 1
	goto cb
d:
	p6 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	p7 = int32(*(*uint8)(unsafe.Add(a, uint32(p6)+uint32(_consts[63]))))
	if p7 == h {
		goto af
	}
	is = d + 1
	bu = 0
	it = j
ce:
	cL = it & 255
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+uint32(_consts[65]))))
	if cL == iu {
		goto cf
	}
	p8 = int32(*(*uint8)(unsafe.Add(a, uint32(cL)+uint32(_consts[63]))))
	p9 = int32(*(*uint8)(unsafe.Add(a, uint32(iu)+uint32(_consts[63]))))
	if p8 == p9 {
		goto ai
	}
	bv = 0
	iv = j
cg:
	cM = iv & 255
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+uint32(_consts[66]))))
	if cM == iw {
		goto ch
	}
	qa = int32(*(*uint8)(unsafe.Add(a, uint32(cM)+uint32(_consts[63]))))
	qb = int32(*(*uint8)(unsafe.Add(a, uint32(iw)+uint32(_consts[63]))))
	if qa != qb {
		c = e
		goto a
	}
ci:
	qc = int32(*(*uint8)(unsafe.Add(a, uint32(bv+is))))
	bv = bv + 1
	iv = qc
	goto cg
cj:
	if b5&223 != 84 {
		goto ck
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if cE == 0 {
		h = q
		i = 9292447
		goto d
	}
	if cE&223 != 65 {
		goto cl
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if cF == 0 {
		h = q
		i = 9292448
		goto d
	}
	if cF&223 != 82 {
		goto cm
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if cG == 0 {
		h = q
		i = 9292449
		goto d
	}
	if cG&223 != 84 {
		goto cn
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if cH == 0 {
		h = q
		i = 9292450
		goto d
	}
	if cH != 32 {
		goto co
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if cI == 0 {
		h = q
		i = 9292451
		goto d
	}
	if cI&223 != 79 {
		goto cp
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	if cJ == 0 {
		h = q
		i = 9292452
		goto d
	}
	if cJ&223 != 70 {
		goto cq
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if cK == 0 {
		h = q
		i = 9292453
		goto d
	}
	if cK == 32 {
		goto af
	}
	p5 = int32(*(*uint8)(unsafe.Add(a, uint32(cK)+uint32(_consts[63]))))
	h = p5
	i = 9292453
	goto d
bq:
	fr = 1
	az = d + fr
	mQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(mQ)+20))
	r = fr
	bI = 2
cr:
	fs = r + d
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(fs))))
	if bg == 0 {
		goto j
	}
	if bg == 58 {
		goto j
	}
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+uint32(_consts[64]))))
	if mR&1 != 0 {
		goto j
	}
	if bg != 45 {
		goto H
	}
	switch r - 5 {
	case 0:
		goto cs
	case 1:
		goto ct
	default:
	}
H:
	r = r + 1
	bI = bI + 1
	goto cr
cu:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if b5 != 0 {
		goto cj
	}
	h = q
	i = 9292446
	goto d
cv:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if b4 != 0 {
		goto bT
	}
	k = s
	l = 9290231
	goto e
bx:
	fm = d + 1
	bf = 0
	fn = j
cw:
	b3 = fn & 255
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+uint32(_consts[71]))))
	if b3 == fo {
		goto cx
	}
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+uint32(_consts[63]))))
	mM = int32(*(*uint8)(unsafe.Add(a, uint32(fo)+uint32(_consts[63]))))
	if mL != mM {
		goto ac
	}
cy:
	mN = int32(*(*uint8)(unsafe.Add(a, uint32(bf+fm))))
	bf = bf + 1
	fn = mN
	goto cw
bv:
	be = 0
	fh = j
cz:
	b2 = fh & 255
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(be)+uint32(_consts[72]))))
	if b2 == fi {
		goto cA
	}
	mI = int32(*(*uint8)(unsafe.Add(a, uint32(b2)+uint32(_consts[63]))))
	mJ = int32(*(*uint8)(unsafe.Add(a, uint32(fi)+uint32(_consts[63]))))
	if mI != mJ {
		c = e
		goto a
	}
cB:
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(be+(d+1)))))
	be = be + 1
	fh = mK
	goto cz
bu:
	bd = 0
	fe = j
cC:
	b1 = fe & 255
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+uint32(_consts[73]))))
	if b1 == ff {
		goto cD
	}
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+uint32(_consts[63]))))
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(ff)+uint32(_consts[63]))))
	if mz != mA {
		c = e
		goto a
	}
cE:
	mB = int32(*(*uint8)(unsafe.Add(a, uint32(bd+(d+1)))))
	bd = bd + 1
	fe = mB
	goto cC
bt:
	bc = 0
	eZ = j
cF:
	b0 = eZ & 255
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+uint32(_consts[74]))))
	if b0 == e0 {
		goto cG
	}
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+uint32(_consts[63]))))
	mv = int32(*(*uint8)(unsafe.Add(a, uint32(e0)+uint32(_consts[63]))))
	if mu != mv {
		c = e
		goto a
	}
cH:
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(bc+(d+1)))))
	bc = bc + 1
	eZ = mw
	goto cF
bs:
	bb = 0
	eL = j
cI:
	bY = eL & 255
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+uint32(_consts[75]))))
	if bY == eM {
		goto cJ
	}
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+uint32(_consts[63]))))
	md = int32(*(*uint8)(unsafe.Add(a, uint32(eM)+uint32(_consts[63]))))
	if mc != md {
		c = e
		goto a
	}
cK:
	me = int32(*(*uint8)(unsafe.Add(a, uint32(bb+(d+1)))))
	bb = bb + 1
	eL = me
	goto cI
br:
	ba = 0
	eH = j
cL:
	bX = eH & 255
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+uint32(_consts[76]))))
	if bX == eI {
		goto cM
	}
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+uint32(_consts[63]))))
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(eI)+uint32(_consts[63]))))
	if lQ != lR {
		c = e
		goto a
	}
cN:
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(ba+(d+1)))))
	ba = ba + 1
	eH = lS
	goto cL
by:
	s = 0
	if j != 0 {
		goto cv
	}
	k = s
	l = 9290230
	goto e
bw:
	q = 0
	if j != 0 {
		goto cu
	}
	h = q
	i = 9292445
	goto d
cM:
	if bX != 0 {
		goto cN
	}
	if 1 < uint32(Z) {
		c = e
		goto a
	}
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	if eJ&1 == 0 {
		goto aj
	}
	lN = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+40)))
	if lN != 0 {
		goto aj
	}
	c6 = *(*float64)(unsafe.Add(a, uint32(l3)+32))
	if base.F64_ge(c6, float64(-2.1086676e+11)) == 0 {
		goto c
	}
	if base.F64_le(c6, float64(2.53402300799e+11)) == 0 {
		goto c
	}
	eK = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+42)) = uint8(eK)
	lO = 1
	*(*uint16)(unsafe.Add(a, uint32(l3)+40)) = uint16(lO)
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = eK
	*(*int64)(unsafe.Add(a, uint32(l3))) = base.I64_trunc_sat_f64_s(base.F64_add(base.F64_add(base.F64_mul(c6, float64(1000)), float64(2.1086676e+14)), float64(0.5)))
aj:
	lP = eJ & 254
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(lP)
	goto c
cJ:
	if bY != 0 {
		goto cK
	}
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+40)))
	if lT != 0 {
		goto t
	}
	lU = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+41)))
	if lU == 0 {
		goto cO
	}
	eO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(eO-10000) < 4294952583 {
		goto cP
	}
	lV = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	lW = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	eP = eO
	eQ = lV
	ax = lW
cQ:
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	if eR&1 == 0 {
		goto cR
	}
cP:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = F
	*(*int64)(unsafe.Add(a, uint32(l3)+32)) = F
	*(*int64)(unsafe.Add(a, uint32(l3)+24)) = F
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(l3))) = F
	lX = 2
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(lX)
cS:
	bZ = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+43)) = uint8(bZ)
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = bZ
	*(*uint16)(unsafe.Add(a, uint32(l3)+41)) = uint16(bZ)
	goto c
t:
	goto cS
cR:
	lY = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+40)) = uint8(lY)
	lZ = base.B2i32(ax < 3)
	if ax < 3 {
		goto cT
	}
	eS = ax
cU:
	eT = 306001
	l4 = base.I32_div_s(eS*eT+eT, int32(10000))
	eU = eP - lZ
	eV = 100
	l5 = base.I32_div_u_s(eU*36525+172251900, eV)
	eW = (eU + 4800) & 65535
	l6 = base.I32_div_u_s(eW, eV)
	l7 = base.I32_div_u_s(eW, int32(400))
	de = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(eQ+l4+l5-l6+l7+38), float64(-1524.5)), float64(8.64e+07)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = de
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+42)))
	if l8 == 0 {
		goto t
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	ma = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	sc = *(*float64)(unsafe.Add(a, uint32(l3)+32))
	df = base.I64_extend_i32_s(l9*60000+ma*3600000) + (base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(sc, float64(1000)), float64(0.5))) + de)
	*(*int64)(unsafe.Add(a, uint32(l3))) = df
	eX = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	if eX == 0 {
		goto t
	}
	eY = 0
	*(*uint16)(unsafe.Add(a, uint32(l3)+41)) = uint16(eY)
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = eY
	mb = eR&230 | 8
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(mb)
	*(*int64)(unsafe.Add(a, uint32(l3))) = df - base.I64_extend_i32_s(eX*60000)
	goto t
cO:
	eN = 1
	eP = 2000
	eQ = eN
	ax = eN
	goto cQ
cT:
	eS = ax + 12
	goto cU
cG:
	if b0 != 0 {
		goto cH
	}
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+40)))
	if mf != 0 {
		goto u
	}
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+41)))
	if mg == 0 {
		goto cV
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(e2-10000) < 4294952583 {
		goto cW
	}
	mh = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	mi = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	e3 = e2
	e4 = mh
	ay = mi
cX:
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	if e5&1 == 0 {
		goto cY
	}
cW:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = G
	*(*int64)(unsafe.Add(a, uint32(l3)+32)) = G
	*(*int64)(unsafe.Add(a, uint32(l3)+24)) = G
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = G
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(l3))) = G
	mj = 2
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(mj)
cZ:
	fd = 0
	*(*uint16)(unsafe.Add(a, uint32(l3)+41)) = uint16(fd)
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = fd
	jU = *(*int64)(unsafe.Add(a, uint32(l3)))
	jV = int64(*(*int8)(unsafe.Add(a, uint32(l3)+43)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = jU - jV*371085174374400000>>32
	goto c
u:
	goto cZ
cY:
	mk = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+40)) = uint8(mk)
	ml = base.B2i32(ay < 3)
	if ay < 3 {
		goto c0
	}
	e6 = ay
c1:
	e7 = 306001
	mm = base.I32_div_s(e6*e7+e7, int32(10000))
	e8 = e3 - ml
	e9 = 100
	mn = base.I32_div_u_s(e8*36525+172251900, e9)
	fa = (e8 + 4800) & 65535
	mo = base.I32_div_u_s(fa, e9)
	mp = base.I32_div_u_s(fa, int32(400))
	dg = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(e4+mm+mn-mo+mp+38), float64(-1524.5)), float64(8.64e+07)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = dg
	mq = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+42)))
	if mq == 0 {
		goto u
	}
	mr = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	ms = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	sd = *(*float64)(unsafe.Add(a, uint32(l3)+32))
	dh = base.I64_extend_i32_s(mr*60000+ms*3600000) + (base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(sd, float64(1000)), float64(0.5))) + dg)
	*(*int64)(unsafe.Add(a, uint32(l3))) = dh
	fb = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	if fb == 0 {
		goto u
	}
	fc = 0
	*(*uint16)(unsafe.Add(a, uint32(l3)+41)) = uint16(fc)
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = fc
	mt = e5&230 | 8
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(mt)
	*(*int64)(unsafe.Add(a, uint32(l3))) = dh - base.I64_extend_i32_s(fb*60000)
	goto u
cV:
	e1 = 1
	e3 = 2000
	e4 = e1
	ay = e1
	goto cX
c0:
	e6 = ay + 12
	goto c1
cD:
	if b1 != 0 {
		goto cE
	}
	if 1 < uint32(Z) {
		c = e
		goto a
	}
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+40)))
	if mx == 0 {
		c = e
		goto a
	}
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	if fg&1 == 0 {
		c = e
		goto a
	}
	my = fg & 254
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(my)
	goto c
cA:
	if b2 != 0 {
		goto cB
	}
	mC = Fn20909(m, l0)
	a = m.M
	mD = m.ExcPending
	if mD != 0 {
		goto b
	}
	if mC == 0 {
		c = e
		goto a
	}
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	if fj&16 != 0 {
		goto c2
	}
	mE = Fn20912(m, l3, l0)
	a = m.M
	mF = m.ExcPending
	if mF != 0 {
		goto b
	}
	mG = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	fk = mE
	fl = mG
c3:
	mH = fl&231 | 16
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(mH)
	A = fk
	goto g
c2:
	fk = 0
	fl = fj
	goto c3
c4:
	if 1 < uint32(Z) {
		c = e
		goto a
	}
	se = *(*float64)(unsafe.Add(a, uint32(l3)+32))
	c7 = base.F64_add(base.F64_mul(se, float64(1000)), float64(2.1086676e+14))
	if base.F64_ge(c7, float64(0)) == 0 {
		c = e
		goto a
	}
	if base.F64_lt(c7, float64(4.642690608e+14)) == 0 {
		c = e
		goto a
	}
	fq = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+42)) = uint8(fq)
	mO = 1
	*(*uint16)(unsafe.Add(a, uint32(l3)+40)) = uint16(mO)
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = fq
	mP = fp & 254
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(mP)
	*(*int64)(unsafe.Add(a, uint32(l3))) = base.I64_trunc_sat_f64_s(base.F64_add(c7, float64(0.5)))
	goto c
cx:
	if b3 != 0 {
		goto cy
	}
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	if fp&1 != 0 {
		goto c4
	}
	goto ac
j:
	n = Fn19876(m, o, bI)
	a = m.M
	m6 = m.ExcPending
	if m6 != 0 {
		goto b
	}
	if n == 0 {
		c = e
		goto a
	}
	if r != 0 {
		goto c5
	}
c6:
	fP = 0
	*(*uint8)(unsafe.Add(a, uint32(n+r))) = uint8(fP)
	m7 = Fn20121(m, n, b+168)
	a = m.M
	if o == fP {
		goto ak
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(o)+356))
	if uint32(m8) <= uint32(n) {
		goto al
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(o)+348))
	if uint32(m9) <= uint32(n) {
		goto c7
	}
	nb = *(*int32)(unsafe.Add(a, uint32(o)+352))
	if uint32(n) < uint32(nb) {
		goto al
	}
	nc = *(*int32)(unsafe.Add(a, uint32(o)+336))
	*(*int32)(unsafe.Add(a, uint32(n))) = nc
	*(*int32)(unsafe.Add(a, uint32(o)+336)) = n
I:
	if m7 <= 0 {
		c = e
		goto a
	}
	np = int32(*(*uint8)(unsafe.Add(a, uint32(fs))))
	if np != 45 {
		goto c8
	}
	switch j - 43 {
	case 0, 2:
		goto c9
	default:
		A = 1
		goto g
	}
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 116
	mZ = m.G0
	aD = mZ - 16
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = b + 48
	bi = az
	ac = 8771961
	w = 0
da:
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+1)))
	m1 = int32(*(*int8)(unsafe.Add(a, uint32(ac)+2)))
	m2 = int32(*(*uint16)(unsafe.Add(a, uint32(m1<<1)+uint32(_consts[61]))))
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+3)))
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if fF == 48 {
		goto db
	}
	fG = fF - 49
	b9 = bi
	ca = fG
	fH = 0
dc:
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	if uint32((fI-58)&255) < 246 {
		aF = w
		goto k
	}
	fJ = 1
	fK = fH*10 + fI - 48
	if ca&255 != 0 {
		b9 = b9 + fJ
		ca = ca - fJ
		fH = fK
		goto dc
	}
	cb = bi + fG&255 + 1
	aE = fK
dd:
	if aE < base.I32_extend8_s(m0-48) {
		aF = w
		goto k
	}
	if m2 < aE {
		aF = w
		goto k
	}
	if fE == 0 {
		goto de
	}
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	if fE != m4 {
		aF = w
		goto k
	}
	fM = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	fN = 4
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = fM + fN
	m5 = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(m5))) = aE
	fO = 1
	bi = cb + fO
	ac = ac + fN
	w = w + fO
	goto da
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 116
	mS = m.G0
	aA = mS - 16
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = b - -64
	bh = az
	ab = 8771957
	v = 0
df:
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+1)))
	mU = int32(*(*int8)(unsafe.Add(a, uint32(ab)+2)))
	mV = int32(*(*uint16)(unsafe.Add(a, uint32(mU<<1)+uint32(_consts[61]))))
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+3)))
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if fu == 48 {
		goto dg
	}
	fv = fu - 49
	b6 = bh
	b7 = fv
	fw = 0
dh:
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	if uint32((fx-58)&255) < 246 {
		aC = v
		goto l
	}
	fy = 1
	fz = fw*10 + fx - 48
	if b7&255 != 0 {
		b6 = b6 + fy
		b7 = b7 - fy
		fw = fz
		goto dh
	}
	b8 = bh + fv&255 + 1
	aB = fz
di:
	if aB < base.I32_extend8_s(mT-48) {
		aC = v
		goto l
	}
	if mV < aB {
		aC = v
		goto l
	}
	if ft == 0 {
		goto dj
	}
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	if ft != mX {
		aC = v
		goto l
	}
	fB = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	fC = 4
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = fB + fC
	mY = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(mY))) = aB
	fD = 1
	bh = b8 + fD
	ab = ab + fC
	v = v + fD
	goto df
dk:
	if aC == 1 {
		goto j
	}
	goto H
l:
	goto dk
dg:
	b8 = bh
	aB = 0
	goto di
dj:
	fA = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = fA + 4
	mW = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(mW))) = aB
	aC = v + 1
	goto l
dl:
	if aF != 1 {
		goto H
	}
	goto j
k:
	goto dl
db:
	cb = bi
	aE = 0
	goto dd
de:
	fL = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = fL + 4
	m3 = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(m3))) = aE
	aF = w + 1
	goto k
c5:
	base.MemoryCopy(m, n, d, r)
	goto c6
ak:
	nf = *(*int32)(unsafe.Add(a, _consts[77]))
	if nf != 0 {
		goto dm
	}
dn:
	nn = *(*int32)(unsafe.Add(a, _consts[78]))
	m.T0[nn].(func(*base.Module, int32))(m, n)
	a = m.M
	no = m.ExcPending
	if no != 0 {
		goto b
	}
	goto I
al:
	nd = *(*int32)(unsafe.Add(a, uint32(o)+528))
	if nd == 0 {
		goto ak
	}
	Fn19856(m, o, n)
	a = m.M
	ne = m.ExcPending
	if ne != 0 {
		goto b
	}
	goto I
c7:
	na = *(*int32)(unsafe.Add(a, uint32(o)+344))
	*(*int32)(unsafe.Add(a, uint32(n))) = na
	*(*int32)(unsafe.Add(a, uint32(o)+344)) = n
	goto I
dm:
	ng = *(*int32)(unsafe.Add(a, _consts[79]))
	nh = m.T0[ng].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	ni = m.ExcPending
	if ni != 0 {
		goto b
	}
	nj = 25702016
	nk = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = nk - nh
	nl = 25702052
	nm = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, _consts[81])) = nm - 1
	goto dn
am:
	oi = int32(*(*uint8)(unsafe.Add(a, uint32(cs+bp))))
	if oi == 58 {
		goto do
	}
	hn = cs + gX - 1
dp:
	ho = 1
	aU = hn + ho
	oP = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	oQ = int32(*(*uint8)(unsafe.Add(a, uint32(oP)+uint32(_consts[64]))))
	if oQ&ho != 0 {
		hn = aU
		goto dp
	}
	oR = Fn27955(m, aU)
	a = m.M
	ct = oR & 1073741823
	if uint32(ct-11) < 4294967288 {
		A = 1
		goto g
	}
	oS = int32(*(*uint8)(unsafe.Add(a, uint32(ct+aU-1))))
	oT = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+40)))
	if oT != 0 {
		goto v
	}
	oU = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+41)))
	if oU == 0 {
		goto dq
	}
	hq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(hq-10000) < 4294952583 {
		goto dr
	}
	oV = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	oW = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	hr = hq
	hs = oV
	aV = oW
ds:
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	if ht&1 == 0 {
		goto dt
	}
dr:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = N
	*(*int64)(unsafe.Add(a, uint32(l3)+32)) = N
	*(*int64)(unsafe.Add(a, uint32(l3)+24)) = N
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = N
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(l3))) = N
	oX = 2
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(oX)
du:
	hB = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+43)) = uint8(hB)
	C = *(*float64)(unsafe.Add(a, uint32(b)+168))
	if base.F64_lt(C, float64(0)) != 0 {
		goto dv
	}
	jN = float64(0.5)
dw:
	hC = ct - base.B2i32(oS&223 == 83)
	cu = 23786129
	bq = hB
dx:
	cv = bq << 4
	o8 = int32(*(*uint8)(unsafe.Add(a, uint32(cv)+uint32(_consts[82]))))
	if hC != o8 {
		goto w
	}
	br = 0
dy:
	hD = br + aU
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(br+cu))))
	if hE == 0 {
		goto dz
	}
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(hE)+uint32(_consts[63]))))
	o9 = int32(*(*uint8)(unsafe.Add(a, uint32(hD))))
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(o9)+uint32(_consts[63]))))
	if hF != hG {
		hI = hG
		hJ = hF
		goto an
	}
	hH = br + 1
	if hC != hH {
		br = hH
		goto dy
	}
dA:
	jP = *(*float32)(unsafe.Add(a, uint32(cv)+uint32(_consts[83])))
	if base.F64_gt(C, base.F64_promote_f32(base.F32_neg(jP))) == 0 {
		goto w
	}
	if base.F64_lt(C, base.F64_promote_f32(jP)) == 0 {
		goto w
	}
	switch bq - 4 {
	case 0:
		goto dB
	case 1:
		goto dC
	default:
		jO = C
	}
dD:
	pJ = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+40)))
	if pJ != 0 {
		goto x
	}
	pK = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+41)))
	if pK == 0 {
		goto dE
	}
	id = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(id-10000) < 4294952583 {
		goto dF
	}
	pL = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	pM = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	ie = id
	ig = pL
	aW = pM
dG:
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	if ih&1 == 0 {
		goto dH
	}
dF:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = Q
	*(*int64)(unsafe.Add(a, uint32(l3)+32)) = Q
	*(*int64)(unsafe.Add(a, uint32(l3)+24)) = Q
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(l3))) = Q
	pN = 2
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(pN)
dI:
	j5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	so = *(*float32)(unsafe.Add(a, uint32(cv)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(l3))) = j5 + base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(base.F64_mul(jO, float64(1000)), base.F64_promote_f32(so)), jN))
	ir = 0
dJ:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = cD
	*(*uint16)(unsafe.Add(a, uint32(l3)+41)) = uint16(cD)
	if ir == cD {
		goto c
	}
	c = e
	goto a
c8:
	cs = r
	gX = d
	bp = d
	goto am
c9:
	if r == 5 {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 108
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 112
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 116
	nx = m.G0
	aJ = nx - 16
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = b + 32
	bk = az
	ae = 8949418
	y = 0
dL:
	ny = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+1)))
	nz = int32(*(*int8)(unsafe.Add(a, uint32(ae)+2)))
	nA = int32(*(*uint16)(unsafe.Add(a, uint32(nz<<1)+uint32(_consts[61]))))
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+3)))
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if f3 == 48 {
		goto dM
	}
	f4 = f3 - 49
	cf = bk
	cg = f4
	f5 = 0
dN:
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	if uint32((f6-58)&255) < 246 {
		aL = y
		goto m
	}
	f7 = 1
	f8 = f5*10 + f6 - 48
	if cg&255 != 0 {
		cf = cf + f7
		cg = cg - f7
		f5 = f8
		goto dN
	}
	ch = bk + f4&255 + 1
	aK = f8
dO:
	if aK < base.I32_extend8_s(ny-48) {
		aL = y
		goto m
	}
	if nA < aK {
		aL = y
		goto m
	}
	if f2 == 0 {
		goto dP
	}
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(ch))))
	if f2 != nC {
		aL = y
		goto m
	}
	ga = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	gb = 4
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = ga + gb
	nD = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(nD))) = aK
	gc = 1
	bk = ch + gc
	ae = ae + gb
	y = y + gc
	goto dL
ao:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if 11 < ci {
		c = e
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if 30 < cj {
		c = e
		goto a
	}
	nE = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+41)))
	if nE != 0 {
		goto ap
	}
	nF = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+40)))
	if nF == 0 {
		goto dQ
	}
	di = *(*int64)(unsafe.Add(a, uint32(l3)))
	if 464269060800000 <= uint64(di) {
		goto dR
	}
	dj = base.I64_div_u_s(di+43200000, int64(86400000))
	gd = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i64_u(dj), float64(32044.75)), float64(36524.25)))
	nH = base.I32_div_s(gd+48, int32(-4))
	ge = base.I32_wrap_i64(dj) + gd + nH + 1498
	gf = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i32_s(ge), float64(-122.1)), float64(365.25)))
	nI = base.I32_div_u_s(gf&32767*36525, int32(100))
	gg = ge - nI
	ck = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_convert_i32_s(gg), float64(30.6001)))
	if ck < 14 {
		goto dS
	}
	gh = -13
dT:
	gi = gh + ck
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = gi
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = gg - base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_convert_i32_s(ck), float64(30.6001)))
	if 2 < gi {
		goto dU
	}
	gj = -4715
dV:
	gk = gj + gf
	gl = 8
dW:
	nJ = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+41)) = uint8(nJ)
	*(*int32)(unsafe.Add(a, uint32(l3+gl))) = gk
ap:
	nK = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+42)))
	if nK == 0 {
		goto dX
	}
dY:
	nQ = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+40)) = uint8(nQ)
	gp = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	gq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	gr = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if j == 45 {
		goto dZ
	}
	aM = ci + gp
	gt = cj
	gu = gr + gq
d0:
	if 0 < aM {
		goto d1
	}
	gv = 12
	nS = base.I32_div_u_s(gv-aM, gv)
	cm = 0 - nS
d2:
	bm = gu + cm
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = bm
	cn = cm*-12 + aM
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = cn
	gw = 0
	bn = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if bn < 29 {
		aN = gw
		goto y
	}
	if int32(1)<<(uint(cn)%32)&5546 != 0 {
		aN = 0
		goto y
	}
	if cn != 2 {
		aN = base.B2i32(bn == 31)
		goto y
	}
	if bm&3 == 0 {
		goto d3
	}
d4:
	aN = bn - 28
y:
	*(*uint8)(unsafe.Add(a, uint32(l3)+43)) = uint8(aN)
	nV = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+40)))
	if nV != 0 {
		goto z
	}
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+41)))
	if nW == 0 {
		goto d5
	}
	gy = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(gy-10000) < 4294952583 {
		goto d6
	}
	nX = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	nY = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	gz = gy
	gA = nX
	aO = nY
d7:
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	if gB&1 == 0 {
		goto d8
	}
d6:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = I
	*(*int64)(unsafe.Add(a, uint32(l3)+32)) = I
	*(*int64)(unsafe.Add(a, uint32(l3)+24)) = I
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = I
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(l3))) = I
	nZ = 2
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(nZ)
d9:
	gJ = 0
	*(*uint16)(unsafe.Add(a, uint32(l3)+41)) = uint16(gJ)
	jY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = jY + base.I64_extend_i32_s(gt)*86400000
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+11)))
	if gK == gJ {
		A = gw
		goto g
	}
	co = 1
	oa = int32(*(*uint8)(unsafe.Add(a, uint32(gK)+uint32(_consts[64]))))
	if oa&co == 0 {
		A = co
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 100
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 104
	gL = bl + 12
	ob = m.G0
	aP = ob - 16
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = b
	bo = gL
	af = 8875536
	z = 0
ea:
	oc = int32(*(*uint8)(unsafe.Add(a, uint32(af)+1)))
	od = int32(*(*int8)(unsafe.Add(a, uint32(af)+2)))
	oe = int32(*(*uint16)(unsafe.Add(a, uint32(od<<1)+uint32(_consts[61]))))
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(af)+3)))
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if gN == 48 {
		goto eb
	}
	gO = gN - 49
	cp = bo
	cq = gO
	gP = 0
ec:
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	if uint32((gQ-58)&255) < 246 {
		aR = z
		goto n
	}
	gR = 1
	gS = gP*10 + gQ - 48
	if cq&255 != 0 {
		cp = cp + gR
		cq = cq - gR
		gP = gS
		goto ec
	}
	cr = bo + gO&255 + 1
	aQ = gS
ed:
	if aQ < base.I32_extend8_s(oc-48) {
		aR = z
		goto n
	}
	if oe < aQ {
		aR = z
		goto n
	}
	if gM == 0 {
		goto ee
	}
	og = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	if gM != og {
		aR = z
		goto n
	}
	gU = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	gV = 4
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = gU + gV
	oh = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(oh))) = aQ
	gW = 1
	bo = cr + gW
	af = af + gV
	z = z + gW
	goto ea
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 108
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 112
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 116
	fQ = 16
	nq = m.G0
	aG = nq - fQ
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = b + fQ
	bj = az
	ad = 8949430
	x = 0
ef:
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+1)))
	ns = int32(*(*int8)(unsafe.Add(a, uint32(ad)+2)))
	nt = int32(*(*uint16)(unsafe.Add(a, uint32(ns<<1)+uint32(_consts[61]))))
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+3)))
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if fS == 48 {
		goto eg
	}
	fT = fS - 49
	cc = bj
	cd = fT
	fU = 0
eh:
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	if uint32((fV-58)&255) < 246 {
		aI = x
		goto o
	}
	fW = 1
	fX = fU*10 + fV - 48
	if cd&255 != 0 {
		cc = cc + fW
		cd = cd - fW
		fU = fX
		goto eh
	}
	ce = bj + fT&255 + 1
	aH = fX
ei:
	if aH < base.I32_extend8_s(nr-48) {
		aI = x
		goto o
	}
	if nt < aH {
		aI = x
		goto o
	}
	if fR == 0 {
		goto ej
	}
	nv = int32(*(*uint8)(unsafe.Add(a, uint32(ce))))
	if fR != nv {
		aI = x
		goto o
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	f0 = 4
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = fZ + f0
	nw = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(nw))) = aH
	f1 = 1
	bj = ce + f1
	ad = ad + f0
	x = x + f1
	goto ef
ek:
	if aI == 3 {
		bl = d
		goto ao
	}
	c = e
	goto a
o:
	goto ek
eg:
	ce = bj
	aH = 0
	goto ei
ej:
	fY = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = fY + 4
	nu = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(nu))) = aH
	aI = x + 1
	goto o
el:
	if aL == 3 {
		bl = az
		goto ao
	}
	c = e
	goto a
m:
	goto el
dM:
	ch = bk
	aK = 0
	goto dO
dP:
	f9 = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = f9 + 4
	nB = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(nB))) = aK
	aL = y + 1
	goto m
dQ:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 4294969296
	gk = 1
	gl = 16
	goto dW
dR:
	H = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = H
	*(*int64)(unsafe.Add(a, uint32(l3)+32)) = H
	*(*int64)(unsafe.Add(a, uint32(l3)+24)) = H
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = H
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(l3))) = H
	nG = 2
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(nG)
	goto ap
dS:
	gh = -1
	goto dT
dU:
	gj = -4716
	goto dV
dX:
	Fn20898(m, l3)
	a = m.M
	nL = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+42)) = uint8(nL)
	nM = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	nN = nM & 254
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(nN)
	jW = *(*int64)(unsafe.Add(a, uint32(l3)))
	jX = base.I64_rem_s(jW+43200000, int64(86400000))
	cl = base.I32_wrap_i64(jX)
	nO = base.I32_div_s(cl, int32(3600000))
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = nO
	gm = 60000
	gn = base.I32_div_s(cl, gm)
	nP = base.I32_rem_s(base.I32_extend16_s(gn), int32(60))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = nP
	*(*float64)(unsafe.Add(a, uint32(l3)+32)) = base.F64_div(base.F64_convert_i32_s(cl-gn*gm), float64(1000))
	goto dY
dZ:
	gs = 0 - cj
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gs
	aM = gp - ci
	gt = gs
	gu = gq - gr
	goto d0
d1:
	nR = base.I32_div_u_s(aM-1, int32(12))
	cm = nR
	goto d2
aq:
	aN = bn - 29
	goto y
d3:
	nT = base.I32_rem_s(bm, int32(400))
	nU = base.I32_rem_s(bm, int32(100))
	if nU != 0 {
		goto aq
	}
	if nT == 0 {
		goto aq
	}
	goto d4
z:
	goto d9
d8:
	n0 = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+40)) = uint8(n0)
	n1 = base.B2i32(aO < 3)
	if aO < 3 {
		goto em
	}
	gC = aO
en:
	gD = 306001
	n2 = base.I32_div_s(gC*gD+gD, int32(10000))
	gE = gz - n1
	gF = 100
	n3 = base.I32_div_u_s(gE*36525+172251900, gF)
	gG = (gE + 4800) & 65535
	n4 = base.I32_div_u_s(gG, gF)
	n5 = base.I32_div_u_s(gG, int32(400))
	dk = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(gA+n2+n3-n4+n5+38), float64(-1524.5)), float64(8.64e+07)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = dk
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+42)))
	if n6 == 0 {
		goto z
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	n8 = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	sf = *(*float64)(unsafe.Add(a, uint32(l3)+32))
	dl = base.I64_extend_i32_s(n7*60000+n8*3600000) + (base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(sf, float64(1000)), float64(0.5))) + dk)
	*(*int64)(unsafe.Add(a, uint32(l3))) = dl
	gH = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	if gH == 0 {
		goto z
	}
	gI = 0
	*(*uint16)(unsafe.Add(a, uint32(l3)+41)) = uint16(gI)
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = gI
	n9 = gB&230 | 8
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(n9)
	*(*int64)(unsafe.Add(a, uint32(l3))) = dl - base.I64_extend_i32_s(gH*60000)
	goto z
d5:
	gx = 1
	gz = 2000
	gA = gx
	aO = gx
	goto d7
em:
	gC = aO + 12
	goto en
eo:
	if aR != 2 {
		A = co
		goto g
	}
	cs = 2
	gX = bl
	bp = gL
	goto am
n:
	goto eo
eb:
	cr = bo
	aQ = 0
	goto ed
ee:
	gT = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = gT + 4
	of = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(of))) = aQ
	aR = z + 1
	goto n
do:
	oj = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = J
	ok = Fn20911(m, bp+base.B2i32(uint32((oj-58)&255) < 246), b+120)
	a = m.M
	if ok != 0 {
		A = 1
		goto g
	}
	f = b + 120
	ol = int32(*(*uint8)(unsafe.Add(a, uint32(f)+40)))
	if ol != 0 {
		goto A
	}
	om = int32(*(*uint8)(unsafe.Add(a, uint32(f)+41)))
	if om == 0 {
		goto ep
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(gZ-10000) < 4294952583 {
		goto eq
	}
	on = *(*int32)(unsafe.Add(a, uint32(f)+16))
	oo = *(*int32)(unsafe.Add(a, uint32(f)+12))
	g0 = gZ
	g1 = on
	aS = oo
er:
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+44)))
	if g2&1 == 0 {
		goto es
	}
eq:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = K
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = K
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = K
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = K
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(f))) = K
	op = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+44)) = uint8(op)
et:
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+120))
	oA = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+40)))
	if oA != 0 {
		goto B
	}
	oB = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+41)))
	if oB == 0 {
		goto eu
	}
	hb = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(hb-10000) < 4294952583 {
		goto ev
	}
	oC = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	oD = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	hc = hb
	hd = oC
	aT = oD
ew:
	he = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	if he&1 == 0 {
		goto ex
	}
ev:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = L
	*(*int64)(unsafe.Add(a, uint32(l3)+32)) = L
	*(*int64)(unsafe.Add(a, uint32(l3)+24)) = L
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = L
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(l3))) = L
	oE = 2
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(oE)
ey:
	hm = 0
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = hm
	*(*uint16)(unsafe.Add(a, uint32(l3)+41)) = uint16(hm)
	j0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	dq = base.I64_rem_s(jZ-43200000, int64(86400000))
	if j == 45 {
		goto ez
	}
	dr = dq
eA:
	*(*int64)(unsafe.Add(a, uint32(l3))) = j0 + dr
	goto c
A:
	goto et
es:
	oq = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+40)) = uint8(oq)
	or = base.B2i32(aS < 3)
	if aS < 3 {
		goto eB
	}
	g3 = aS
eC:
	g4 = 306001
	os = base.I32_div_s(g3*g4+g4, int32(10000))
	g5 = g0 - or
	g6 = 100
	ot = base.I32_div_u_s(g5*36525+172251900, g6)
	g7 = (g5 + 4800) & 65535
	ou = base.I32_div_u_s(g7, g6)
	ov = base.I32_div_u_s(g7, int32(400))
	dm = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(g1+os+ot-ou+ov+38), float64(-1524.5)), float64(8.64e+07)))
	*(*int64)(unsafe.Add(a, uint32(f))) = dm
	ow = int32(*(*uint8)(unsafe.Add(a, uint32(f)+42)))
	if ow == 0 {
		goto A
	}
	ox = *(*int32)(unsafe.Add(a, uint32(f)+24))
	oy = *(*int32)(unsafe.Add(a, uint32(f)+20))
	sg = *(*float64)(unsafe.Add(a, uint32(f)+32))
	dn = base.I64_extend_i32_s(ox*60000+oy*3600000) + (base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(sg, float64(1000)), float64(0.5))) + dm)
	*(*int64)(unsafe.Add(a, uint32(f))) = dn
	g8 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if g8 == 0 {
		goto A
	}
	g9 = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+41)) = uint16(g9)
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = g9
	oz = g2&230 | 8
	*(*uint8)(unsafe.Add(a, uint32(f)+44)) = uint8(oz)
	*(*int64)(unsafe.Add(a, uint32(f))) = dn - base.I64_extend_i32_s(g8*60000)
	goto A
ep:
	gY = 1
	g0 = 2000
	g1 = gY
	aS = gY
	goto er
eB:
	g3 = aS + 12
	goto eC
B:
	goto ey
ex:
	oF = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+40)) = uint8(oF)
	oG = base.B2i32(aT < 3)
	if aT < 3 {
		goto eD
	}
	hf = aT
eE:
	hg = 306001
	oH = base.I32_div_s(hf*hg+hg, int32(10000))
	hh = hc - oG
	hi = 100
	oI = base.I32_div_u_s(hh*36525+172251900, hi)
	hj = (hh + 4800) & 65535
	oJ = base.I32_div_u_s(hj, hi)
	oK = base.I32_div_u_s(hj, int32(400))
	do = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(hd+oH+oI-oJ+oK+38), float64(-1524.5)), float64(8.64e+07)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = do
	oL = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+42)))
	if oL == 0 {
		goto B
	}
	oM = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	oN = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	sh = *(*float64)(unsafe.Add(a, uint32(l3)+32))
	dp = base.I64_extend_i32_s(oM*60000+oN*3600000) + (base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(sh, float64(1000)), float64(0.5))) + do)
	*(*int64)(unsafe.Add(a, uint32(l3))) = dp
	hk = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	if hk == 0 {
		goto B
	}
	hl = 0
	*(*uint16)(unsafe.Add(a, uint32(l3)+41)) = uint16(hl)
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = hl
	oO = he&230 | 8
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(oO)
	*(*int64)(unsafe.Add(a, uint32(l3))) = dp - base.I64_extend_i32_s(hk*60000)
	goto B
eu:
	ha = 1
	hc = 2000
	hd = ha
	aT = ha
	goto ew
eD:
	hf = aT + 12
	goto eE
ez:
	dr = 0 - dq
	goto eA
v:
	goto du
dt:
	oY = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+40)) = uint8(oY)
	oZ = base.B2i32(aV < 3)
	if aV < 3 {
		goto eF
	}
	hu = aV
eG:
	hv = 306001
	o0 = base.I32_div_s(hu*hv+hv, int32(10000))
	hw = hr - oZ
	hx = 100
	o1 = base.I32_div_u_s(hw*36525+172251900, hx)
	hy = (hw + 4800) & 65535
	o2 = base.I32_div_u_s(hy, hx)
	o3 = base.I32_div_u_s(hy, int32(400))
	ds = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(hs+o0+o1-o2+o3+38), float64(-1524.5)), float64(8.64e+07)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = ds
	o4 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+42)))
	if o4 == 0 {
		goto v
	}
	o5 = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	o6 = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	si = *(*float64)(unsafe.Add(a, uint32(l3)+32))
	dt = base.I64_extend_i32_s(o5*60000+o6*3600000) + (base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(si, float64(1000)), float64(0.5))) + ds)
	*(*int64)(unsafe.Add(a, uint32(l3))) = dt
	hz = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	if hz == 0 {
		goto v
	}
	hA = 0
	*(*uint16)(unsafe.Add(a, uint32(l3)+41)) = uint16(hA)
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = hA
	o7 = ht&230 | 8
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(o7)
	*(*int64)(unsafe.Add(a, uint32(l3))) = dt - base.I64_extend_i32_s(hz*60000)
	goto v
dq:
	hp = 1
	hr = 2000
	hs = hp
	aV = hp
	goto ds
eF:
	hu = aV + 12
	goto eG
dv:
	jN = float64(-0.5)
	goto dw
w:
	ip = 1
	iq = bq + ip
	if iq != 6 {
		cu = cu + 16
		bq = iq
		goto dx
	}
	ir = ip
	goto dJ
an:
	if hJ != hI&255 {
		goto w
	}
	goto dA
dz:
	pa = int32(*(*uint8)(unsafe.Add(a, uint32(hD))))
	pb = int32(*(*uint8)(unsafe.Add(a, uint32(pa)+uint32(_consts[63]))))
	hI = pb
	hJ = 0
	goto an
ar:
	ia = 0
	bt = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if bt < 29 {
		cC = ia
		goto J
	}
	ib = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if int32(1)<<(uint(ib)%32)&5546 != 0 {
		cC = ia
		goto J
	}
	if ib != 2 {
		goto eH
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cB&3 == 0 {
		goto eI
	}
eJ:
	pH = bt - 28
	*(*uint8)(unsafe.Add(a, uint32(l3)+43)) = uint8(pH)
as:
	pI = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+40)) = uint8(pI)
	jO = base.F64_sub(C, base.F64_convert_i32_s(h9))
	goto dD
dC:
	ps = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+41)))
	if ps != 0 {
		goto at
	}
	pt = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+40)))
	if pt == 0 {
		goto eK
	}
	dw = *(*int64)(unsafe.Add(a, uint32(l3)))
	if 464269060800000 <= uint64(dw) {
		goto eL
	}
	dx = base.I64_div_u_s(dw+43200000, int64(86400000))
	hX = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i64_u(dx), float64(32044.75)), float64(36524.25)))
	pv = base.I32_div_s(hX+48, int32(-4))
	hY = base.I32_wrap_i64(dx) + hX + pv + 1498
	hZ = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i32_s(hY), float64(-122.1)), float64(365.25)))
	pw = base.I32_div_u_s(hZ&32767*36525, int32(100))
	h0 = hY - pw
	cz = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_convert_i32_s(h0), float64(30.6001)))
	if cz < 14 {
		goto eM
	}
	h1 = -13
eN:
	h2 = h1 + cz
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = h2
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = h0 - base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_convert_i32_s(cz), float64(30.6001)))
	if 2 < h2 {
		goto eO
	}
	h3 = -4715
eP:
	h4 = h3 + hZ
	h5 = 8
eQ:
	px = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+41)) = uint8(px)
	*(*int32)(unsafe.Add(a, uint32(l3+h5))) = h4
at:
	py = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+42)))
	if py == 0 {
		goto eR
	}
eS:
	h8 = base.I32_trunc_sat_f64_s(C)
	pE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = h8 + pE
	h9 = h8
	goto ar
dB:
	pc = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+41)))
	if pc != 0 {
		goto au
	}
	pd = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+40)))
	if pd == 0 {
		goto eT
	}
	du = *(*int64)(unsafe.Add(a, uint32(l3)))
	if 464269060800000 <= uint64(du) {
		goto eU
	}
	dv = base.I64_div_u_s(du+43200000, int64(86400000))
	hK = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i64_u(dv), float64(32044.75)), float64(36524.25)))
	pf = base.I32_div_s(hK+48, int32(-4))
	hL = base.I32_wrap_i64(dv) + hK + pf + 1498
	hM = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i32_s(hL), float64(-122.1)), float64(365.25)))
	pg = base.I32_div_u_s(hM&32767*36525, int32(100))
	hN = hL - pg
	cw = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_convert_i32_s(hN), float64(30.6001)))
	if cw < 14 {
		goto eV
	}
	hO = -13
eW:
	hP = hO + cw
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = hP
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = hN - base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_convert_i32_s(cw), float64(30.6001)))
	if 2 < hP {
		goto eX
	}
	hQ = -4715
eY:
	hR = hQ + hM
	hS = 8
eZ:
	ph = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+41)) = uint8(ph)
	*(*int32)(unsafe.Add(a, uint32(l3+hS))) = hR
au:
	pi = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+42)))
	if pi == 0 {
		goto e0
	}
e1:
	hV = base.I32_trunc_sat_f64_s(C)
	po = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	bs = hV + po
	if 0 < bs {
		goto e2
	}
	hW = 12
	pq = base.I32_div_u_s(hW-bs, hW)
	cy = 0 - pq
e3:
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = cy*-12 + bs
	pr = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = pr + cy
	h9 = hV
	goto ar
eT:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 4294969296
	hR = 1
	hS = 16
	goto eZ
eU:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = O
	*(*int64)(unsafe.Add(a, uint32(l3)+32)) = O
	*(*int64)(unsafe.Add(a, uint32(l3)+24)) = O
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = O
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(l3))) = O
	pe = 2
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(pe)
	goto au
eV:
	hO = -1
	goto eW
eX:
	hQ = -4716
	goto eY
e0:
	Fn20898(m, l3)
	a = m.M
	pj = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+42)) = uint8(pj)
	pk = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	pl = pk & 254
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(pl)
	j1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	j2 = base.I64_rem_s(j1+43200000, int64(86400000))
	cx = base.I32_wrap_i64(j2)
	pm = base.I32_div_s(cx, int32(3600000))
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = pm
	hT = 60000
	hU = base.I32_div_s(cx, hT)
	pn = base.I32_rem_s(base.I32_extend16_s(hU), int32(60))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = pn
	*(*float64)(unsafe.Add(a, uint32(l3)+32)) = base.F64_div(base.F64_convert_i32_s(cx-hU*hT), float64(1000))
	goto e1
e2:
	pp = base.I32_div_u_s(bs-1, int32(12))
	cy = pp
	goto e3
eK:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 4294969296
	h4 = 1
	h5 = 16
	goto eQ
eL:
	P = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = P
	*(*int64)(unsafe.Add(a, uint32(l3)+32)) = P
	*(*int64)(unsafe.Add(a, uint32(l3)+24)) = P
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = P
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(l3))) = P
	pu = 2
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(pu)
	goto at
eM:
	h1 = -1
	goto eN
eO:
	h3 = -4716
	goto eP
eR:
	Fn20898(m, l3)
	a = m.M
	pz = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+42)) = uint8(pz)
	pA = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	pB = pA & 254
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(pB)
	j3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	j4 = base.I64_rem_s(j3+43200000, int64(86400000))
	cA = base.I32_wrap_i64(j4)
	pC = base.I32_div_s(cA, int32(3600000))
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = pC
	h6 = 60000
	h7 = base.I32_div_s(cA, h6)
	pD = base.I32_rem_s(base.I32_extend16_s(h7), int32(60))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = pD
	*(*float64)(unsafe.Add(a, uint32(l3)+32)) = base.F64_div(base.F64_convert_i32_s(cA-h7*h6), float64(1000))
	goto eS
J:
	*(*uint8)(unsafe.Add(a, uint32(l3)+43)) = uint8(cC)
	goto as
eH:
	*(*uint8)(unsafe.Add(a, uint32(l3)+43)) = uint8(base.B2i32(bt == 31))
	goto as
av:
	cC = bt - 29
	goto J
eI:
	pF = base.I32_rem_s(cB, int32(400))
	pG = base.I32_rem_s(cB, int32(100))
	if pG != 0 {
		goto av
	}
	if pF == 0 {
		goto av
	}
	goto eJ
x:
	goto dI
dH:
	pO = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+40)) = uint8(pO)
	pP = base.B2i32(aW < 3)
	if aW < 3 {
		goto e4
	}
	ii = aW
e5:
	ij = 306001
	pQ = base.I32_div_s(ii*ij+ij, int32(10000))
	ik = ie - pP
	il = 100
	pR = base.I32_div_u_s(ik*36525+172251900, il)
	im = (ik + 4800) & 65535
	pS = base.I32_div_u_s(im, il)
	pT = base.I32_div_u_s(im, int32(400))
	dy = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(ig+pQ+pR-pS+pT+38), float64(-1524.5)), float64(8.64e+07)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = dy
	pU = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+42)))
	if pU == 0 {
		goto x
	}
	pV = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	pW = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	sj = *(*float64)(unsafe.Add(a, uint32(l3)+32))
	dz = base.I64_extend_i32_s(pV*60000+pW*3600000) + (base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(sj, float64(1000)), float64(0.5))) + dy)
	*(*int64)(unsafe.Add(a, uint32(l3))) = dz
	in = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	if in == 0 {
		goto x
	}
	io = 0
	*(*uint16)(unsafe.Add(a, uint32(l3)+41)) = uint16(io)
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = io
	pX = ih&230 | 8
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(pX)
	*(*int64)(unsafe.Add(a, uint32(l3))) = dz - base.I64_extend_i32_s(in*60000)
	goto x
dE:
	ic = 1
	ie = 2000
	ig = ic
	aW = ic
	goto dG
e4:
	ii = aW + 12
	goto e5
ck:
	pY = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+uint32(_consts[63]))))
	h = pY
	i = 9292446
	goto d
cl:
	pZ = int32(*(*uint8)(unsafe.Add(a, uint32(cE)+uint32(_consts[63]))))
	h = pZ
	i = 9292447
	goto d
cm:
	p0 = int32(*(*uint8)(unsafe.Add(a, uint32(cF)+uint32(_consts[63]))))
	h = p0
	i = 9292448
	goto d
cn:
	p1 = int32(*(*uint8)(unsafe.Add(a, uint32(cG)+uint32(_consts[63]))))
	h = p1
	i = 9292449
	goto d
co:
	p2 = int32(*(*uint8)(unsafe.Add(a, uint32(cH)+uint32(_consts[63]))))
	h = p2
	i = 9292450
	goto d
cp:
	p3 = int32(*(*uint8)(unsafe.Add(a, uint32(cI)+uint32(_consts[63]))))
	h = p3
	i = 9292451
	goto d
cq:
	p4 = int32(*(*uint8)(unsafe.Add(a, uint32(cJ)+uint32(_consts[63]))))
	h = p4
	i = 9292452
	goto d
ai:
	qf = int32(*(*uint8)(unsafe.Add(a, uint32(bu+is))))
	bu = bu + 1
	it = qf
	goto ce
aw:
	qd = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	qe = qd | 4
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(qe)
	goto c
cf:
	if cL == 0 {
		goto aw
	}
	goto ai
ch:
	if cM != 0 {
		goto ci
	}
	goto aw
b0:
	qh = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+41)))
	if qh != 0 {
		ag = d + 9
		goto G
	}
	qi = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+42)))
	if qi == 0 {
		c = e
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 4294969296
	iE = 1
	iF = d + 9
	iG = 16
	goto b6
b1:
	R = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = R
	*(*int64)(unsafe.Add(a, uint32(l3)+32)) = R
	*(*int64)(unsafe.Add(a, uint32(l3)+24)) = R
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = R
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(l3))) = R
	qk = 2
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(qk)
	ag = cN
	goto G
b2:
	iB = -1
	goto b3
b4:
	iD = -4716
	goto b5
ag:
	bw = bw + 1
	goto b7
e6:
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = 1
	goto c
b8:
	if cQ == 0 {
		goto e6
	}
	goto ag
ah:
	bx = bx + 1
	goto b9
e7:
	*(*int64)(unsafe.Add(a, uint32(l3)+12)) = 4294967297
	goto c
ca:
	if cR == 0 {
		goto e7
	}
	goto ah
cc:
	if cS != 0 {
		goto cd
	}
	goto c
bU:
	qx = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+uint32(_consts[63]))))
	k = qx
	l = 9290231
	goto e
bV:
	qy = int32(*(*uint8)(unsafe.Add(a, uint32(cT)+uint32(_consts[63]))))
	k = qy
	l = 9290232
	goto e
bW:
	qz = int32(*(*uint8)(unsafe.Add(a, uint32(cU)+uint32(_consts[63]))))
	k = qz
	l = 9290233
	goto e
bX:
	qA = int32(*(*uint8)(unsafe.Add(a, uint32(cV)+uint32(_consts[63]))))
	k = qA
	l = 9290234
	goto e
bY:
	qB = int32(*(*uint8)(unsafe.Add(a, uint32(cW)+uint32(_consts[63]))))
	k = qB
	l = 9290235
	goto e
bZ:
	qC = int32(*(*uint8)(unsafe.Add(a, uint32(cX)+uint32(_consts[63]))))
	k = qC
	l = 9290236
	goto e
bD:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 4294969296
	iR = 1
	iS = 16
	goto bJ
bE:
	S = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = S
	*(*int64)(unsafe.Add(a, uint32(l3)+32)) = S
	*(*int64)(unsafe.Add(a, uint32(l3)+24)) = S
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = S
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(l3))) = S
	qJ = 2
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(qJ)
	goto ae
bF:
	iO = -1
	goto bG
bH:
	iQ = -4716
	goto bI
bK:
	Fn20898(m, l3)
	a = m.M
	qO = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+42)) = uint8(qO)
	qP = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	qQ = qP & 254
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(qQ)
	j6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	j7 = base.I64_rem_s(j6+43200000, int64(86400000))
	c0 = base.I32_wrap_i64(j7)
	qR = base.I32_div_s(c0, int32(3600000))
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = qR
	iT = 60000
	iU = base.I32_div_s(c0, iT)
	qS = base.I32_rem_s(base.I32_extend16_s(iU), int32(60))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = qS
	*(*float64)(unsafe.Add(a, uint32(l3)+32)) = base.F64_div(base.F64_convert_i32_s(c0-iU*iT), float64(1000))
	goto bL
s:
	goto bQ
bP:
	qY = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+40)) = uint8(qY)
	qZ = base.B2i32(aX < 3)
	if aX < 3 {
		goto e8
	}
	i1 = aX
e9:
	i2 = 306001
	q0 = base.I32_div_s(i1*i2+i2, int32(10000))
	i3 = iY - qZ
	i4 = 100
	q1 = base.I32_div_u_s(i3*36525+172251900, i4)
	i5 = (i3 + 4800) & 65535
	q2 = base.I32_div_u_s(i5, i4)
	q3 = base.I32_div_u_s(i5, int32(400))
	dF = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(iZ+q0+q1-q2+q3+38), float64(-1524.5)), float64(8.64e+07)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = dF
	q4 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+42)))
	if q4 == 0 {
		goto s
	}
	q5 = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	q6 = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	sk = *(*float64)(unsafe.Add(a, uint32(l3)+32))
	dG = base.I64_extend_i32_s(q5*60000+q6*3600000) + (base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(sk, float64(1000)), float64(0.5))) + dF)
	*(*int64)(unsafe.Add(a, uint32(l3))) = dG
	i6 = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	if i6 == 0 {
		goto s
	}
	i7 = 0
	*(*uint16)(unsafe.Add(a, uint32(l3)+41)) = uint16(i7)
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = i7
	q7 = i0&230 | 8
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(q7)
	*(*int64)(unsafe.Add(a, uint32(l3))) = dG - base.I64_extend_i32_s(i6*60000)
	goto s
bM:
	iW = 1
	iY = 2000
	iZ = iW
	aX = iW
	goto bO
e8:
	i1 = aX + 12
	goto e9
bR:
	dK = bJ - dJ
	goto bS
bB:
	if c1 != 0 {
		goto bC
	}
	q8 = Fn20909(m, l0)
	a = m.M
	q9 = m.ExcPending
	if q9 != 0 {
		goto b
	}
	if q8 == 0 {
		c = e
		goto a
	}
	ra = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	if ra&8 != 0 {
		goto c
	}
	rb = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+40)))
	if rb != 0 {
		goto C
	}
	rc = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+41)))
	if rc == 0 {
		goto fa
	}
	jc = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(jc-10000) < 4294952583 {
		goto fb
	}
	rd = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	re = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	jd = jc
	je = rd
	aY = re
fc:
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	if jf&1 == 0 {
		goto fd
	}
fb:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = U
	*(*int64)(unsafe.Add(a, uint32(l3)+32)) = U
	*(*int64)(unsafe.Add(a, uint32(l3)+24)) = U
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = U
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(l3))) = U
	rf = 2
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(rf)
fe:
	dN = *(*int64)(unsafe.Add(a, uint32(l3)))
	c2 = 0
	dO = dN
	dP = 0
ff:
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(av)+32)) = ah
	*(*int64)(unsafe.Add(a, uint32(av)+24)) = ah
	*(*int64)(unsafe.Add(a, uint32(av)+16)) = ah
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(av))) = ah
	rq = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+160)) = uint8(rq)
	bK = dO - dP
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bK
	rr = Fn20912(m, b+120, l0)
	a = m.M
	rs = m.ExcPending
	if rs != 0 {
		goto b
	}
	if rr != 0 {
		c = e
		goto a
	}
	g = b + 120
	rt = int32(*(*uint8)(unsafe.Add(a, uint32(g)+40)))
	if rt != 0 {
		goto D
	}
	ru = int32(*(*uint8)(unsafe.Add(a, uint32(g)+41)))
	if ru == 0 {
		goto fg
	}
	jo = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(jo-10000) < 4294952583 {
		goto fh
	}
	rv = *(*int32)(unsafe.Add(a, uint32(g)+16))
	rw = *(*int32)(unsafe.Add(a, uint32(g)+12))
	jp = jo
	jq = rv
	aZ = rw
fi:
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(g)+44)))
	if jr&1 == 0 {
		goto fj
	}
fh:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = V
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = V
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = V
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = V
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(g))) = V
	rx = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+44)) = uint8(rx)
fk:
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	dS = j9 - dN
	if dS != 0 {
		goto fl
	}
fm:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(au)+32)) = ai
	*(*int64)(unsafe.Add(a, uint32(au)+24)) = ai
	*(*int64)(unsafe.Add(a, uint32(au)+16)) = ai
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(au))) = ai
	*(*int64)(unsafe.Add(a, uint32(l3))) = bK
	rI = 8
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(rI)
	rJ = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+40)) = uint8(rJ)
	goto c
C:
	goto fe
fd:
	rg = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+40)) = uint8(rg)
	rh = base.B2i32(aY < 3)
	if aY < 3 {
		goto fn
	}
	jg = aY
fo:
	jh = 306001
	ri = base.I32_div_s(jg*jh+jh, int32(10000))
	ji = jd - rh
	jj = 100
	rj = base.I32_div_u_s(ji*36525+172251900, jj)
	jk = (ji + 4800) & 65535
	rk = base.I32_div_u_s(jk, jj)
	rl = base.I32_div_u_s(jk, int32(400))
	dL = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(je+ri+rj-rk+rl+38), float64(-1524.5)), float64(8.64e+07)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = dL
	rm = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+42)))
	if rm == 0 {
		goto C
	}
	rn = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	ro = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	sl = *(*float64)(unsafe.Add(a, uint32(l3)+32))
	dM = base.I64_extend_i32_s(rn*60000+ro*3600000) + (base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(sl, float64(1000)), float64(0.5))) + dL)
	*(*int64)(unsafe.Add(a, uint32(l3))) = dM
	jl = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	if jl == 0 {
		goto C
	}
	jm = 0
	*(*uint16)(unsafe.Add(a, uint32(l3)+41)) = uint16(jm)
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = jm
	rp = jf&230 | 8
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(rp)
	*(*int64)(unsafe.Add(a, uint32(l3))) = dM - base.I64_extend_i32_s(jl*60000)
	goto C
fa:
	jb = 1
	jd = 2000
	je = jb
	aY = jb
	goto fc
fn:
	jg = aY + 12
	goto fo
D:
	goto fk
fj:
	ry = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+40)) = uint8(ry)
	rz = base.B2i32(aZ < 3)
	if aZ < 3 {
		goto fp
	}
	js = aZ
fq:
	jt = 306001
	rA = base.I32_div_s(js*jt+jt, int32(10000))
	ju = jp - rz
	jv = 100
	rB = base.I32_div_u_s(ju*36525+172251900, jv)
	jw = (ju + 4800) & 65535
	rC = base.I32_div_u_s(jw, jv)
	rD = base.I32_div_u_s(jw, int32(400))
	dQ = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(jq+rA+rB-rC+rD+38), float64(-1524.5)), float64(8.64e+07)))
	*(*int64)(unsafe.Add(a, uint32(g))) = dQ
	rE = int32(*(*uint8)(unsafe.Add(a, uint32(g)+42)))
	if rE == 0 {
		goto D
	}
	rF = *(*int32)(unsafe.Add(a, uint32(g)+24))
	rG = *(*int32)(unsafe.Add(a, uint32(g)+20))
	sm = *(*float64)(unsafe.Add(a, uint32(g)+32))
	dR = base.I64_extend_i32_s(rF*60000+rG*3600000) + (base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(sm, float64(1000)), float64(0.5))) + dQ)
	*(*int64)(unsafe.Add(a, uint32(g))) = dR
	jx = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if jx == 0 {
		goto D
	}
	jy = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+41)) = uint16(jy)
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = jy
	rH = jr&230 | 8
	*(*uint8)(unsafe.Add(a, uint32(g)+44)) = uint8(rH)
	*(*int64)(unsafe.Add(a, uint32(g))) = dR - base.I64_extend_i32_s(jx*60000)
	goto D
fg:
	jn = 1
	jp = 2000
	jq = jn
	aZ = jn
	goto fi
fp:
	js = aZ + 12
	goto fq
fl:
	if uint32(c2) < 3 {
		c2 = c2 + 1
		dO = bK
		dP = dS
		goto ff
	}
	goto fm
p:
	goto aM
aL:
	rS = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+40)) = uint8(rS)
	rT = base.B2i32(a0 < 3)
	if a0 < 3 {
		goto fr
	}
	jF = a0
fs:
	jG = 306001
	rU = base.I32_div_s(jF*jG+jG, int32(10000))
	jH = jC - rT
	jI = 100
	rV = base.I32_div_u_s(jH*36525+172251900, jI)
	jJ = (jH + 4800) & 65535
	rW = base.I32_div_u_s(jJ, jI)
	rX = base.I32_div_u_s(jJ, int32(400))
	dT = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(jD+rU+rV-rW+rX+38), float64(-1524.5)), float64(8.64e+07)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = dT
	rY = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+42)))
	if rY == 0 {
		goto p
	}
	rZ = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	r0 = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	sn = *(*float64)(unsafe.Add(a, uint32(l3)+32))
	dU = base.I64_extend_i32_s(rZ*60000+r0*3600000) + (base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(sn, float64(1000)), float64(0.5))) + dT)
	*(*int64)(unsafe.Add(a, uint32(l3))) = dU
	jK = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	if jK == 0 {
		goto p
	}
	jL = 0
	*(*uint16)(unsafe.Add(a, uint32(l3)+41)) = uint16(jL)
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = jL
	r1 = jE&230 | 8
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(r1)
	*(*int64)(unsafe.Add(a, uint32(l3))) = dU - base.I64_extend_i32_s(jK*60000)
	goto p
aI:
	jA = 1
	jC = 2000
	jD = jA
	a0 = jA
	goto aK
fr:
	jF = a0 + 12
	goto fs
}
func Fn21098(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, gI, b, an, c, k, gJ, gK, gL, W, gM, ds, dt, bM, bN, bO int32
	var aR, gN, aS, gO, du, aT, dv, aU, ao, X, dw, gP, dx, bP, bQ, bR int32
	var dy, bS, bT, dz, Y, dA, gQ, gR, gS, r, gT, gU, bU, i, x, L int32
	var s, gV, gW, l, gX, gY, N, gZ, dB, dC, dD, g, bV, Z, g0, dE int32
	var g1, g2, dF, g3, bW, dG, dH, g4, g5, dI, g6, bX, dJ, aV, aa, ab int32
	var bY, dK, g7, g8, dL, g9, bZ, dM, ha, t, b0, ap, hb, hc, dN, dO int32
	var dP, b1, aW, b2, dQ, b3, dR, h, v, b4, b5, b6, e, hd, aq, aX int32
	var aY, aZ, he, hf, b7, b8, b9, dS, dT, dU, ca, dV, cb, dW, hg, hh int32
	var cc, dX, hi, hj, hk, ar, hl, dY, hm, hn, ho, dZ, hp, as, hq, hr int32
	var hs, ht, d0, d1, hu, d2, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE int32
	var d3, d4, d5, f, hF, hG, a0, hH, hI, hJ, hK, hL, d6, d7, a1, hM int32
	var cd, hN, hO, hP, hQ, hR, hS, hT, hU, at, ce, cf, hV, d8, hW, cg int32
	var hX, hY, hZ, h0, h1, d9, h2, h3, h4, ea, eb, ec, ac, h5, h6, ed int32
	var h7, h8, au, av, ee, ch, ef, a2, h9, u, a3, eg, eh, ei, B, ci int32
	var ej, ek, el, cj, em, aw, en, a4, eo, ck, ep, eq, cl, a5, er, es int32
	var et, eu, ev, ew, ia, ex, C, ib, ax, a6, ic, id, a7, ie, D, ig int32
	var ih, ii, ey, ez, eA, cm, eB, ij, eC, cn, ik, il, im, a8, eD, co int32
	var eE, eF, eG, in, io, cp, cq, cr, eH, eI, ip, ay, iq, ir, is, eJ int32
	var it, iu, iv, iw, ix, iy, iz, a9, iA, cs, eK, iB, eL, ba, bb, eM int32
	var iC, iD, ad, eN, iE, ct, iF, iG, eO, iH, iI, iJ, cu, iK, iL, eP int32
	var eQ, iM, iN, iO, iP, eR, Q, eS, ae, cv, eT, eU, eV, cw, cx, cy int32
	var eW, eX, eY, cz, eZ, cA, iQ, cB, iR, iS, iT, iU, iV, iW, iX, iY int32
	var iZ, i0, i1, cC, cD, bc, i2, i3, cE, cF, cG, e0, e1, e2, cH, e3 int32
	var bd, e4, az, e5, i4, be, i5, i6, i7, e6, i8, i9, ja, jb, jc, jd int32
	var af, je, e7, jf, aA, bf, jg, jh, ji, e8, jj, jk, jl, bg, aB, jm int32
	var ag, bh, aC, j, E, jn, jo, jp, e9, fa, fb, fc, cI, fd, cJ, jq int32
	var jr, js, jt, ju, jv, jw, jx, jy, jz, jA, cK, fe, jB, jC, jD, jE int32
	var jF, jG, jH, jI, jJ, jK, aD, jL, jM, ff, jN, jO, jP, cL, jQ, cM int32
	var jR, bi, jS, jT, fg, aE, fh, jU, jV, jW, bj, jX, aF, O, jY, jZ int32
	var j0, j1, j2, j3, j4, j5, j6, ah, cN, j7, j8, j9, ka, kb, bk, cO int32
	var fi, kc, cP, cQ, kd, ke, kf, kg, kh, ki, kj, kk, kl, km, fj, fk int32
	var fl, cR, fm, kn, ko, fn, kp, kq, p, kr, fo, fp, aG, ks, kt, ku int32
	var kv, kw, kx, fq, ky, kz, kA, bl, kB, kC, kD, kE, kF, cS, kG, kH int32
	var kI, cT, kJ, kK, fr, kL, d, fs, kM, q, F, G, cU, ft, fu, fv int32
	var cV, fw, aH, fx, bm, fy, cW, fz, fA, cX, bn, fB, fC, fD, fE, fF int32
	var fG, kN, fH, H, kO, kP, kQ, kR, kS, kT, bo, kU, I, kV, kW, kX int32
	var fI, fJ, fK, cY, fL, kY, fM, cZ, kZ, k0, k1, bp, fN, c0, fO, fP int32
	var fQ, k2, k3, c1, c2, c3, fR, fS, k4, aI, k5, bq, k6, k7, k8, br int32
	var k9, la, lb, lc, ld, le, lf, lg, lh, li, c4, lj, lk, ll, lm, ln int32
	var fT, bs, lo, fU, c5, lp, lq, lr, ls, lt, lu, lv, lw, lx, ly, fV int32
	var fW, fX, fY, fZ, c6, f0, c7, lz, lA, lB, lC, lD, lE, lF, lG, lH int32
	var lI, lJ, c8, f1, lK, lL, lM, lN, lO, lP, lQ, lR, lS, lT, c9, lU int32
	var lV, lW, lX, lY, lZ, l6, l7, l8, l9, R, ma, mb, mc, md, f2, me int32
	var mf, mg, bt, aJ, bu, mh, mi, mj, f3, mk, ml, mm, n, y, f4, f5 int32
	var da, bv, bw, f6, f7, S, f8, mn, bx, f9, mo, ga, mp, gb, mq, db int32
	var gc, gd, by, mr, ge, gf, ms, mt, dc, dd, gg, mu, mv, mw, mx, gh int32
	var my, mz, mA, bz, mB, mC, mD, mE, mF, de, mG, mH, mI, df, mJ, mK int32
	var gi, mL, dg, dh, mM, w, mN, mO, bA, gj, gk, gl, gm, gn, di, gp int32
	var dj, mP, mQ, mR, mS, mT, mU, mV, mW, mX, mY, mZ, dk, gq, m0, m1 int32
	var m2, m3, m4, m5, m6, m7, m8, m9, na, nb, nc, nd, ne, nf, ng, nh int32
	var ni, nj, P, J, z, A, K, dl, nk, bB, bC, bD, bE, bF, bG, bH int32
	var nl, nm, nn, gr, no, np, nq, ai, aj, T, U, ak, aK, gs, nr, ns int32
	var nt, bI, bJ, aL, aM, al, nu, nv, nw, nx, ny, nz, nA, nB, nC, nD int32
	var dm, bK, nE int32
	var bL, nF, am, dn, aN, aO, aP, gt, nG, gu, gv, nH, gw, aQ, do, nI int64
	var dp, gx, nJ, dq, V, gy, gz, gA, gB, gC, nK, dr, gD, nL, gE, gF int64
	var gG, gH int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = hz, hB, hQ, h2, iV, iX, ju, jw, jF, jH, kh, kj, kH, ld, lf, lt
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = lv, lD, lF, lO, lQ, lY, l6, mH, mT, mV, m4, m6, ne, ng, ny, nA
	o = 0
	gI = m.G0
	b = gI - 80
	m.G0 = b
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	c = l0 + 44
	k = l2 + 1
	if k == o {
		goto as
	}
	bL = 64
at:
	if uint64(bL) < uint64(base.I64_extend_i32_u(k)) {
		bL = bL << 1
		goto at
	}
	gK = Fn19861(m)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	if gK == 0 {
		goto au
	}
av:
	*(*int32)(unsafe.Add(a, uint32(c))) = 7
	dm = b
	bK = c
H:
	nE = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = 0
	m.G0 = dm + 80
	return nE
g:
	*(*int32)(unsafe.Add(a, uint32(bI))) = bJ
	if al == 0 {
		dm = aL
		bK = aM
		goto H
	}
	nu = *(*int32)(unsafe.Add(a, _consts[77]))
	if nu != 0 {
		goto aw
	}
ax:
	nC = *(*int32)(unsafe.Add(a, _consts[78]))
	m.T0[nC].(func(*base.Module, int32))(m, al)
	a = m.M
	nD = m.ExcPending
	if nD != 0 {
		goto a
	}
	dm = aL
	bK = aM
	goto H
h:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = aK
	gs = *(*int32)(unsafe.Add(a, uint32(ai)+52))
	if gs == aK {
		bI = aj
		bJ = aK
		aL = T
		aM = U
		al = ak
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(ai)+52)) = 0
	nr = Fn20067(m, gs)
	a = m.M
	ns = m.ExcPending
	if ns != 0 {
		goto a
	}
	nt = *(*int32)(unsafe.Add(a, uint32(ai)+44))
	if nt != 0 {
		bI = aj
		bJ = aK
		aL = T
		aM = U
		al = ak
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = nr
	bI = aj
	bJ = aK
	aL = T
	aM = U
	al = ak
	goto g
I:
	bH = *(*int32)(unsafe.Add(a, uint32(bD)+28))
	nl = *(*int32)(unsafe.Add(a, uint32(bD)+24))
	Fn21059(m, nl)
	a = m.M
	nm = m.ExcPending
	if nm != 0 {
		goto a
	}
	Fn21060(m, bD)
	a = m.M
	nn = m.ExcPending
	if nn != 0 {
		goto a
	}
	gr = *(*int32)(unsafe.Add(a, uint32(bH)+52))
	if gr == 0 {
		ai = bB
		aj = bC
		T = bE
		U = bF
		ak = bG
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(bH)+52)) = 0
	no = Fn20067(m, gr)
	a = m.M
	np = m.ExcPending
	if np != 0 {
		goto a
	}
	nq = *(*int32)(unsafe.Add(a, uint32(bH)+44))
	if nq != 0 {
		ai = bB
		aj = bC
		T = bE
		U = bF
		ak = bG
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(bH)+44)) = no
	ai = bB
	aj = bC
	T = bE
	U = bF
	ak = bG
	goto h
f:
	dl = *(*int32)(unsafe.Add(a, uint32(z)+12))
	nk = *(*int32)(unsafe.Add(a, uint32(A)))
	if nk == 0 {
		bI = J
		bJ = dl
		aL = z
		aM = A
		al = K
		goto g
	}
	if dl == 0 {
		ai = P
		aj = J
		T = z
		U = A
		ak = K
		goto h
	}
	bB = P
	bC = J
	bD = dl
	bE = z
	bF = A
	bG = K
	goto I
J:
	if r == 0 {
		goto K
	}
	gk = *(*int32)(unsafe.Add(a, uint32(r)))
	gl = 1
	*(*int32)(unsafe.Add(a, uint32(r))) = gk - gl
	if gl < gk {
		goto K
	}
	gm = *(*int32)(unsafe.Add(a, uint32(r)+28))
	if 0 < gm {
		goto ay
	}
az:
	m0 = *(*int32)(unsafe.Add(a, _consts[77]))
	if m0 != 0 {
		goto aA
	}
aB:
	m8 = *(*int32)(unsafe.Add(a, _consts[78]))
	m.T0[m8].(func(*base.Module, int32))(m, r)
	a = m.M
	m9 = m.ExcPending
	if m9 != 0 {
		goto a
	}
K:
	if bA != 0 {
		goto aC
	}
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gj
	P = l0
	J = l5
	z = b
	A = c
	K = Y
	goto f
r:
	base.MemoryFill(m, w, int32(0), int32(296))
	*(*int32)(unsafe.Add(a, uint32(w)+48)) = 14169
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = l0
	*(*int32)(unsafe.Add(a, uint32(w)+72)) = w + 288
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = n
	if gg != 0 {
		goto aE
	}
	mO = 1
	*(*uint8)(unsafe.Add(a, uint32(w)+16)) = uint8(mO)
aF:
	bA = y
	gj = w
	goto J
s:
	Fn21059(m, dg)
	a = m.M
	mM = m.ExcPending
	if mM != 0 {
		goto a
	}
	bA = dh
	gj = o
	goto J
b:
	f4 = 0
	f5 = base.B2i32(n != f4)
	da = *(*int32)(unsafe.Add(a, uint32(c)))
	if n == f4 {
		dc = f5
		dd = da
		goto L
	}
	if da != 0 {
		dc = f5
		dd = da
		goto L
	}
	nK = *(*int64)(unsafe.Add(a, uint32(n)+32))
	if nK <= 0 {
		goto aG
	}
	dr = 0
aH:
	bv = *(*int32)(unsafe.Add(a, uint32(n+56+base.I32_wrap_i64(dr)<<2)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+52))
	if bw <= 0 {
		goto M
	}
	f6 = bw & 3
	f7 = 0
	if 4 <= uint32(bw) {
		goto aI
	}
	gc = f7
aJ:
	gd = f6
	by = bv + gc*104 + 84
aK:
	mr = *(*int32)(unsafe.Add(a, uint32(by)))
	ge = 1
	*(*int32)(unsafe.Add(a, uint32(by))) = mr | ge
	gf = gd - ge
	if gf != 0 {
		gd = gf
		by = by + 104
		goto aK
	}
M:
	Fn21114(m, l0, bv)
	a = m.M
	ms = m.ExcPending
	if ms != 0 {
		goto a
	}
	gD = dr + 1
	nL = *(*int64)(unsafe.Add(a, uint32(n)+32))
	if gD < nL {
		dr = gD
		goto aH
	}
	mt = *(*int32)(unsafe.Add(a, uint32(c)))
	dc = 1
	dd = mt
L:
	if dd != 0 {
		dg = n
		dh = y
		goto s
	}
	gg = dc
aL:
	mu = Fn19861(m)
	a = m.M
	mv = m.ExcPending
	if mv != 0 {
		goto a
	}
	if mu != 0 {
		goto t
	}
	mw = *(*int32)(unsafe.Add(a, _consts[77]))
	if mw != 0 {
		goto aM
	}
	mK = *(*int32)(unsafe.Add(a, _consts[85]))
	gi = m.T0[mK].(func(*base.Module, int32) int32)(m, 296)
	a = m.M
	mL = m.ExcPending
	if mL != 0 {
		goto a
	}
	if gi != 0 {
		w = gi
		goto r
	}
t:
	*(*int32)(unsafe.Add(a, uint32(c))) = 7
	dg = n
	dh = y
	goto s
N:
	if g == 0 {
		n = i
		y = aJ
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(g)+28))
	mh = *(*int32)(unsafe.Add(a, uint32(g)+24))
	Fn21059(m, mh)
	a = m.M
	mi = m.ExcPending
	if mi != 0 {
		goto a
	}
	Fn21060(m, g)
	a = m.M
	mj = m.ExcPending
	if mj != 0 {
		goto a
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(bu)+52))
	if f3 == 0 {
		n = i
		y = aJ
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(bu)+52)) = 0
	mk = Fn20067(m, f3)
	a = m.M
	ml = m.ExcPending
	if ml != 0 {
		goto a
	}
	mm = *(*int32)(unsafe.Add(a, uint32(bu)+44))
	if mm != 0 {
		n = i
		y = aJ
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(bu)+44)) = mk
	n = i
	y = aJ
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(c))) = 7
	aJ = bt
	goto N
j:
	if aC <= bh {
		goto aN
	}
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 32
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ag != 0 {
		bi = aD
		goto u
	}
	jL = *(*int32)(unsafe.Add(a, uint32(aD)+68))
	if jL != 0 {
		bi = aD
		goto u
	}
	jM = *(*int32)(unsafe.Add(a, uint32(aD)+156))
	if jM == 0 {
		bi = aD
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 16
	ff = 0
	jN = *(*int32)(unsafe.Add(a, uint32(c)))
	if jN != 0 {
		cM = ff
		goto O
	}
	jO = Fn19861(m)
	a = m.M
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	if jO == 0 {
		goto aO
	}
aP:
	*(*int32)(unsafe.Add(a, uint32(c))) = 7
	cM = ff
O:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cM
	jR = *(*int32)(unsafe.Add(a, uint32(l0)))
	bi = jR
u:
	jS = *(*int32)(unsafe.Add(a, uint32(bi)+68))
	if jS == 1 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 120
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 15
	fg = 14175
	aE = 1440
	fh = 14176
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fg
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fh
	jU = *(*int32)(unsafe.Add(a, uint32(c)))
	if jU != 0 {
		goto aS
	}
	jV = Fn19861(m)
	a = m.M
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
	if jV == 0 {
		goto aT
	}
aU:
	if aE == 0 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 7
	aF = 0
k:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aF
	O = Fn21014(m, l0)
	a = m.M
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if jZ != 0 {
		goto aW
	}
	if ag != 0 {
		goto aX
	}
aY:
	j3 = ag + 48
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(j3)
	Fn21112(m, l0, l4, j, k, 1, 14177, b+32)
	a = m.M
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if 0 < j5 {
		goto aZ
	}
a0:
	ko = *(*int32)(unsafe.Add(a, uint32(c)))
	if ko != 0 {
		goto l
	}
	fn = *(*int32)(unsafe.Add(a, uint32(b)+64))
	kp = Fn19861(m)
	a = m.M
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
	if kp == 0 {
		goto a1
	}
a2:
	if fn < -19 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 7
l:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	lj = *(*int32)(unsafe.Add(a, uint32(c)))
	if lj != 0 {
		bs = c4
		goto v
	}
	lk = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if lk == 0 {
		bs = c4
		goto v
	}
	Fn21113(m, l0, c4)
	a = m.M
	ll = m.ExcPending
	if ll != 0 {
		goto a
	}
	lm = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ln = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(lm)+24)) = ln
	fT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fT
	bs = fT
v:
	Fn21059(m, bs)
	a = m.M
	lo = m.ExcPending
	if lo != 0 {
		goto a
	}
	fU = b + 60
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if c5 != 0 {
		goto a3
	}
a4:
	fV = 0
	*(*int32)(unsafe.Add(a, uint32(fU)+8)) = fV
	*(*int64)(unsafe.Add(a, uint32(fU))) = 0
	if O == fV {
		goto P
	}
	fW = *(*int32)(unsafe.Add(a, uint32(O)))
	fX = 1
	*(*int32)(unsafe.Add(a, uint32(O))) = fW - fX
	if fX < fW {
		goto P
	}
	fY = *(*int32)(unsafe.Add(a, uint32(O)+28))
	if 0 < fY {
		goto a5
	}
a6:
	lK = *(*int32)(unsafe.Add(a, _consts[77]))
	if lK != 0 {
		goto a7
	}
a8:
	lS = *(*int32)(unsafe.Add(a, _consts[78]))
	m.T0[lS].(func(*base.Module, int32))(m, O)
	a = m.M
	lT = m.ExcPending
	if lT != 0 {
		goto a
	}
P:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if c9 != 0 {
		goto a9
	}
ba:
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if R == 0 {
		P = l0
		J = l5
		z = b
		A = c
		K = j
		goto f
	}
	Fn21105(m, c, R)
	a = m.M
	ma = m.ExcPending
	if ma != 0 {
		goto a
	}
	mb = *(*int32)(unsafe.Add(a, uint32(c)))
	if mb != 0 {
		bB = l0
		bC = l5
		bD = R
		bE = b
		bF = c
		bG = j
		goto I
	}
	mc = *(*int32)(unsafe.Add(a, uint32(R)+72))
	md = int32(*(*uint16)(unsafe.Add(a, uint32(mc)+4)))
	f2 = R + md*104
	me = *(*int32)(unsafe.Add(a, uint32(f2)+92))
	if me == 0 {
		P = l0
		J = l5
		z = b
		A = c
		K = j
		goto f
	}
	mf = *(*int32)(unsafe.Add(a, uint32(R)+48))
	m.T0[mf].(func(*base.Module, int32, int32))(m, R, f2+80)
	a = m.M
	mg = m.ExcPending
	if mg != 0 {
		goto a
	}
	P = l0
	J = l5
	z = b
	A = c
	K = j
	goto f
Q:
	if dz != 0 {
		goto bb
	}
	dA = 1
bc:
	if dA != 0 {
		goto bd
	}
	gR = 48
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(gR)
	Fn21013(m, l0)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	r = Fn21014(m, l0)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	gU = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if gU != 0 {
		dg = o
		dh = o
		goto s
	}
	bU = l0 + 76
	i = o
	x = o
	L = o
	s = o
be:
	if i != 0 {
		goto bf
	}
	l = 0
bg:
	nF = int64(*(*int32)(unsafe.Add(a, uint32(r)+24)))
	am = 2
bh:
	if am < nF {
		am = am << 1
		goto bh
	}
	dn = am*104 + am<<2 + 80
	gX = Fn19861(m)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	if gX == 0 {
		goto bi
	}
bj:
	dB = 0
	if dn <= 0 {
		g = dB
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 7
	g = dB
R:
	if L != 0 {
		goto bk
	}
	if k == 0 {
		goto bl
	}
	if uint32(s) < uint32(k) {
		goto bm
	}
	bX = x
	dJ = s
bn:
	if k != 0 {
		goto bo
	}
bp:
	t = bX
	b0 = dJ
	ap = k
S:
	hb = *(*int32)(unsafe.Add(a, uint32(c)))
	if hb != 0 {
		aJ = t
		goto N
	}
	hc = *(*int32)(unsafe.Add(a, uint32(r)+28))
	if 0 < hc {
		goto bq
	}
br:
	if l == 0 {
		goto m
	}
	iD = *(*int32)(unsafe.Add(a, uint32(l)+92))
	if iD != 0 {
		goto m
	}
	ad = *(*int32)(unsafe.Add(a, uint32(L)+4))
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(l)+156)) = eN
	if ad == eN {
		goto m
	}
	iE = *(*int32)(unsafe.Add(a, uint32(L)))
	ct = *(*int32)(unsafe.Add(a, uint32(l)+160))
	if uint32(ad) <= uint32(ct) {
		goto bs
	}
	iG = *(*int32)(unsafe.Add(a, uint32(l)+28))
	if ct != 0 {
		goto bt
	}
	eO = 64
bu:
	aQ = base.I64_extend_i32_s(eO)
bv:
	if uint64(aQ) < uint64(base.I64_extend_i32_u(ad)) {
		aQ = aQ << 1
		goto bv
	}
	iH = *(*int32)(unsafe.Add(a, uint32(l)+152))
	iI = Fn19861(m)
	a = m.M
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	if iI != 0 {
		goto T
	}
	cu = Fn19865(m, iH, aQ)
	a = m.M
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	if cu == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l)+152)) = cu
	*(*uint32)(unsafe.Add(a, uint32(l)+160)) = uint32(aQ)
	iL = *(*int32)(unsafe.Add(a, uint32(l)+156))
	eP = cu
	eQ = iL
bw:
	if ad != 0 {
		goto bx
	}
by:
	iM = *(*int32)(unsafe.Add(a, uint32(l)+156))
	*(*int32)(unsafe.Add(a, uint32(l)+156)) = iM + ad
m:
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = l4
	iN = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+60)) = uint8(iN)
	Fn21105(m, c, g)
	a = m.M
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	iP = *(*int32)(unsafe.Add(a, uint32(g)+52))
	if 0 < iP {
		goto bz
	}
bA:
	be = *(*int32)(unsafe.Add(a, uint32(g)+28))
	i5 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	Fn21059(m, i5)
	a = m.M
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	Fn21060(m, g)
	a = m.M
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(be)+52))
	if e6 == 0 {
		n = i
		y = t
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(be)+52)) = 0
	i8 = Fn20067(m, e6)
	a = m.M
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	ja = *(*int32)(unsafe.Add(a, uint32(be)+44))
	if ja != 0 {
		n = i
		y = t
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(be)+44)) = i8
	n = i
	y = t
	goto b
w:
	X = *(*int32)(unsafe.Add(a, uint32(an)+28))
	if X <= 0 {
		goto bB
	}
	dw = 1
	gP = *(*int32)(unsafe.Add(a, uint32(an)+32))
	dx = 0
	bP = dx
	bQ = gP
	bR = dx
bC:
	dy = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if aU != dy {
		goto bD
	}
	ag = bR
	bh = X
	aC = bP + 1
	j = ao
	goto j
bE:
	if l2 != 0 {
		goto bF
	}
bG:
	if l3&1 == 0 {
		dz = ds
		Y = W
		goto Q
	}
	bN = o
	bO = o
bH:
	aR = bO + 1
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bO))))
	if uint32(gN) < 192 {
		aT = aR
		goto x
	}
	if l2 <= aR {
		aT = aR
		goto x
	}
	aS = aR
bI:
	gO = int32(*(*int8)(unsafe.Add(a, uint32(l1+aS))))
	if -65 < gO {
		aT = aS
		goto x
	}
	du = aS + 1
	if l2 != du {
		aS = du
		goto bI
	}
	aU = bN + 1
	ao = W
	goto w
U:
	if l3&1 != 0 {
		aU = o
		ao = bM
		goto w
	}
	dz = dt
	Y = bM
	goto Q
as:
	gJ = *(*int32)(unsafe.Add(a, uint32(an)+60))
	dt = gJ
	bM = o
	goto U
bJ:
	ds = *(*int32)(unsafe.Add(a, uint32(an)+60))
	if 0 < l2 {
		goto bE
	}
	dt = ds
	bM = W
	goto U
a:
	return 0
au:
	W = Fn19865(m, 0, bL)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	if W != 0 {
		goto bJ
	}
	goto av
bF:
	base.MemoryCopy(m, W+1, l1, l2)
	goto bG
bK:
	aU = dv
	ao = W
	goto w
x:
	dv = bN + 1
	if aT < l2 {
		bN = dv
		bO = aT
		goto bH
	}
	goto bK
bB:
	ag = 0
	bh = X
	aC = 1
	j = ao
	goto j
bD:
	bS = bP + 1
	if dy == aU+dw {
		goto bL
	}
	bT = bR
bM:
	if bS != X {
		bP = bS
		bQ = bQ + 4
		bR = bT
		goto bC
	}
	ag = bT
	bh = X
	aC = X + dw
	j = ao
	goto j
bL:
	bT = bS
	goto bM
bb:
	dA = l3 & 136
	goto bc
bd:
	gQ = *(*int32)(unsafe.Add(a, uint32(an)+28))
	ag = 0
	bh = gQ
	aC = o
	j = Y
	goto j
bN:
	n = aB
	y = t
	goto b
bf:
	gV = *(*int32)(unsafe.Add(a, uint32(i)+32))
	gW = *(*int32)(unsafe.Add(a, uint32(i+gV<<2+52)))
	l = gW
	goto bg
bO:
	dC = base.I32_wrap_i64(dn)
	if dC != 0 {
		goto bP
	}
bQ:
	dD = base.I32_wrap_i64(am)
	*(*int32)(unsafe.Add(a, uint32(N)+52)) = dD
	*(*int32)(unsafe.Add(a, uint32(N)+48)) = 14169
	*(*int32)(unsafe.Add(a, uint32(N)+28)) = l0
	*(*int32)(unsafe.Add(a, uint32(N)+72)) = N + dD*104 + 80
	g = N
	goto R
bi:
	N = Fn19863(m, dn)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	if N != 0 {
		goto bO
	}
	goto bj
bP:
	base.MemoryFill(m, N, int32(0), dC)
	goto bQ
y:
	bY = aV + 1
	if uint32(ab) < uint32(bY) {
		goto bR
	}
	bZ = aa
	dM = ab
bS:
	ha = 0
	*(*uint8)(unsafe.Add(a, uint32(aV+bZ))) = uint8(ha)
	t = bZ
	b0 = dM
	ap = bY
	goto S
V:
	*(*int32)(unsafe.Add(a, uint32(c))) = 7
	aV = bV
	aa = x
	ab = s
	goto y
bk:
	bV = 0
	Z = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if Z == bV {
		aV = bV
		aa = x
		ab = s
		goto y
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(L)))
	if uint32(s) < uint32(Z) {
		goto bT
	}
	bW = x
	dG = s
bU:
	if Z != 0 {
		goto bV
	}
bW:
	aV = Z
	aa = bW
	ab = dG
	goto y
bT:
	if s != 0 {
		goto bX
	}
	dE = 64
bY:
	aN = base.I64_extend_i32_s(dE)
bZ:
	if uint64(aN) < uint64(base.I64_extend_i32_u(Z)) {
		aN = aN << 1
		goto bZ
	}
	g1 = Fn19861(m)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	if g1 != 0 {
		goto V
	}
	dF = Fn19865(m, x, aN)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	if dF == 0 {
		goto V
	}
	bW = dF
	dG = base.I32_wrap_i64(aN)
	goto bU
bX:
	dE = s
	goto bY
bV:
	base.MemoryCopy(m, bW, g0, Z)
	goto bW
bl:
	t = x
	b0 = s
	ap = 0
	goto S
bm:
	if s != 0 {
		goto b0
	}
	dH = 64
b1:
	aO = base.I64_extend_i32_s(dH)
b2:
	if uint64(aO) < uint64(base.I64_extend_i32_u(k)) {
		aO = aO << 1
		goto b2
	}
	g4 = Fn19861(m)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	if g4 != 0 {
		bt = x
		goto i
	}
	dI = Fn19865(m, x, aO)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	if dI == 0 {
		bt = x
		goto i
	}
	bX = dI
	dJ = base.I32_wrap_i64(aO)
	goto bn
b0:
	dH = s
	goto b1
bo:
	base.MemoryCopy(m, bX, Y, k)
	goto bp
bR:
	if ab != 0 {
		goto b3
	}
	dK = 64
b4:
	aP = base.I64_extend_i32_s(dK)
b5:
	if uint64(aP) < uint64(base.I64_extend_i32_u(bY)) {
		aP = aP << 1
		goto b5
	}
	g7 = Fn19861(m)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	if g7 != 0 {
		bt = aa
		goto i
	}
	dL = Fn19865(m, aa, aP)
	a = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	if dL == 0 {
		bt = aa
		goto i
	}
	bZ = dL
	dM = base.I32_wrap_i64(aP)
	goto bS
b3:
	dK = ab
	goto b4
bq:
	dN = 80
	dO = 0
	if l != 0 {
		goto b6
	}
	dP = dO
b7:
	b1 = dP
	aW = g + dN
	b2 = dO
b8:
	dQ = r + 32 + b2*12
	b3 = *(*int32)(unsafe.Add(a, uint32(dQ)+4))
	if b3 <= 0 {
		ba = b1
		bb = aW
		goto z
	}
	dR = 56
	h = aW + 104
	v = b1
	b4 = b3*dR - dR
	b5 = b3
	b6 = aW
b9:
	e = h - 104
	hd = *(*int32)(unsafe.Add(a, uint32(dQ)+8))
	aq = hd + b4
	if v != 0 {
		goto ca
	}
	Fn21099(m, l0, t, ap, 264, aq, e)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	hh = *(*int32)(unsafe.Add(a, uint32(e)))
	cc = *(*int32)(unsafe.Add(a, uint32(hh)+32))
	if cc <= 0 {
		goto n
	}
	dX = 0
	hi = *(*int32)(unsafe.Add(a, uint32(c)))
	if hi != 0 {
		goto cb
	}
	hj = Fn19861(m)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	if hj == 0 {
		goto cc
	}
cd:
	*(*int32)(unsafe.Add(a, uint32(c))) = 7
	ba = dX
	bb = h
z:
	eM = b2 + 1
	iC = *(*int32)(unsafe.Add(a, uint32(r)+28))
	if eM < iC {
		b1 = ba
		aW = bb
		b2 = eM
		goto b8
	}
	goto br
b6:
	dP = l + dN
	goto b7
ce:
	ba = cs
	bb = eK - 104
	goto z
n:
	if v != 0 {
		goto cf
	}
	cs = 0
cg:
	eK = h + 104
	iB = *(*int32)(unsafe.Add(a, uint32(c)))
	if iB == 0 {
		goto ch
	}
ci:
	goto ce
c:
	a9 = *(*int32)(unsafe.Add(a, uint32(v)+32))
	if a9 == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(h-72))) = a9
	iA = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = iA + 1
	goto n
W:
	hm = *(*int32)(unsafe.Add(a, uint32(v)+52))
	hn = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+8))
	if ho < hm {
		goto cj
	}
	Fn21099(m, l0, t, ap, 264, aq, e)
	a = m.M
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	goto c
ca:
	aX = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(v)+76))
	if aX < aY {
		goto ck
	}
	aZ = aY
cl:
	if 0 < aZ {
		goto cm
	}
	if aY == aX {
		goto W
	}
X:
	dW = 104
	base.MemoryCopy(m, e, v, dW)
	base.MemoryFill(m, v, int32(0), dW)
	goto c
ck:
	aZ = aX
	goto cl
cm:
	he = *(*int32)(unsafe.Add(a, uint32(L)))
	hf = *(*int32)(unsafe.Add(a, uint32(v)+72))
	b7 = 0
	if aZ == b7 {
		cb = b7
		goto Y
	}
	b8 = he
	b9 = hf
	dS = aZ
cn:
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	if dT == dU {
		goto co
	}
	cb = dT - dU
Y:
	if aY != aX {
		goto X
	}
	if cb != 0 {
		goto X
	}
	goto W
co:
	ca = 1
	dV = dS - ca
	if dV != 0 {
		b8 = b8 + ca
		b9 = b9 + ca
		dS = dV
		goto cn
	}
	cb = b7
	goto Y
cb:
	ba = dX
	bb = h
	goto z
cp:
	dY = base.I32_wrap_i64(gt)
	if dY != 0 {
		goto cq
	}
cr:
	*(*int32)(unsafe.Add(a, uint32(ar))) = 1
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = cc
	*(*int32)(unsafe.Add(a, uint32(h-72))) = ar
	goto n
cc:
	gt = base.I64_extend_i32_u(cc+1)<<2 + 8
	ar = Fn19863(m, gt)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	if ar != 0 {
		goto cp
	}
	goto cd
cq:
	base.MemoryFill(m, ar, int32(0), dY)
	goto cr
cj:
	dZ = *(*int32)(unsafe.Add(a, uint32(bU)))
	if dZ != 0 {
		f = dZ
		goto Z
	}
	hp = *(*int32)(unsafe.Add(a, uint32(l0)))
	nG = *(*int64)(unsafe.Add(a, uint32(hp)+8))
	*(*int64)(unsafe.Add(a, uint32(b))) = nG
	as = Fn19881(m, 9206028, b)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	hr = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if hr == 0 {
		goto cs
	}
	if as == 0 {
		goto aa
	}
ct:
	hv = *(*int32)(unsafe.Add(a, _consts[77]))
	if hv != 0 {
		goto cu
	}
cv:
	hD = *(*int32)(unsafe.Add(a, _consts[78]))
	m.T0[hD].(func(*base.Module, int32))(m, as)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
aa:
	d3 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if d3 != 0 {
		f = d3
		goto Z
	}
	d4 = 0
	d5 = 96
	base.MemoryFill(m, h-d5, d4, d5)
	*(*int32)(unsafe.Add(a, uint32(h-100))) = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	au = b6 + 4
	av = d4
o:
	ee = h - 92
	ch = *(*int32)(unsafe.Add(a, uint32(ee)))
	if ch == 0 {
		goto c
	}
	ef = h - 56
	a2 = *(*int32)(unsafe.Add(a, uint32(ch)+8))
	*(*int32)(unsafe.Add(a, uint32(ef))) = a2
	h9 = *(*int32)(unsafe.Add(a, uint32(ch)))
	u = a2 + h9
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if 0 <= base.I32_extend8_s(a3) {
		ax = a3
		a6 = 1
		goto A
	}
	eg = int32(*(*int8)(unsafe.Add(a, uint32(u)+1)))
	eh = eg & 255
	if 0 <= eg {
		goto cw
	}
	ei = int32(*(*int8)(unsafe.Add(a, uint32(u)+2)))
	if 0 <= ei {
		goto cx
	}
	B = b + 32
	ci = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	if 0 <= ci {
		goto cy
	}
	ej = 255
	ek = ci & ej
	el = int32(*(*int8)(unsafe.Add(a, uint32(u)+1)))
	cj = el & ej
	if 0 <= el {
		goto cz
	}
	em = int32(*(*int8)(unsafe.Add(a, uint32(u)+2)))
	aw = (em&127 | ek<<14) & 2080895
	if 0 <= em {
		goto cA
	}
	en = int32(*(*int8)(unsafe.Add(a, uint32(u)+3)))
	a4 = (cj<<14 | en&127) & 2080895
	if 0 <= en {
		goto cB
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	ck = eo | aw<<14
	ep = base.I32_extend8_s(eo)
	if 0 <= ep {
		goto cC
	}
	eq = int32(*(*int8)(unsafe.Add(a, uint32(u)+5)))
	cl = eq&255 | a4<<14
	a5 = a4 | aw<<7
	if 0 <= eq {
		goto cD
	}
	er = int32(*(*int8)(unsafe.Add(a, uint32(u)+6)))
	es = er&255 | ck<<14
	if 0 <= er {
		goto cE
	}
	eu = int32(*(*int8)(unsafe.Add(a, uint32(u)+7)))
	ev = eu&255 | cl<<14
	ew = es & 2080895
	if 0 <= eu {
		goto cF
	}
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	ex = 15
	*(*int64)(unsafe.Add(a, uint32(B))) = base.I64_extend_i32_u(ev<<8&532709120|(ia|ew<<(uint(ex)%32))) | base.I64_extend_i32_u(int32(uint32(ep)>>3)&ex|a5<<4)<<32
	C = 9
d:
	ib = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ax = ib & 2147483647
	a6 = C
A:
	*(*int32)(unsafe.Add(a, uint32(ef))) = a2 + a6
	if a2 < ax {
		goto cG
	}
	*(*int64)(unsafe.Add(a, uint32(h-80))) = base.I64_extend_i32_u(ax)
	Fn21103(m, l0, e, 0)
	a = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	id = m.G0
	a7 = id - 16
	m.G0 = a7
	ie = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if ie == 0 {
		goto cH
	}
cI:
	m.G0 = a7 + 16
	if av == 0 {
		goto c
	}
	iq = *(*int32)(unsafe.Add(a, uint32(au)))
	ir = *(*int32)(unsafe.Add(a, uint32(e)))
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	eJ = *(*int32)(unsafe.Add(a, uint32(h+-64)))
	it = *(*int32)(unsafe.Add(a, uint32(h-96)))
	if eJ == it {
		goto cJ
	}
cK:
	ix = Fn21104(m, l0, iq&2, is, eJ)
	a = m.M
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h-36))) = ix
	goto c
Z:
	gu = int64(*(*int32)(unsafe.Add(a, uint32(aq))))
	hF = Fn20025(m, f, 0)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	if hF != 0 {
		goto ab
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+100))
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+17)))
	if hH&144 != 0 {
		goto cL
	}
	hJ = 4
	*(*uint16)(unsafe.Add(a, uint32(a0)+16)) = uint16(hJ)
	*(*int64)(unsafe.Add(a, uint32(a0))) = gu
ab:
	hK = Fn20025(m, f, 1)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	if t == 0 {
		goto B
	}
	if hK != 0 {
		goto B
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(f)+100))
	d7 = 0
	a1 = Fn19921(m, d6+40, t, base.I64_extend_i32_s(ap-1), d7, d7)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(f)))
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(cd)+84)))
	*(*uint8)(unsafe.Add(a, uint32(d6)+58)) = uint8(hN)
	if a1 == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(cd)+64)) = a1
	Fn19925(m, cd, a1)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	hP = *(*int32)(unsafe.Add(a, uint32(f)))
	hQ = Fn19916(m, hP, a1)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
B:
	hS = Fn19905(m, f)
	a = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	if hS != 100 {
		goto cM
	}
	gv = Fn19906(m, f, 0)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	at = base.I32_wrap_i64(gv) & 1
	ce = base.I32_wrap_i64(int64(uint64(gv) >> 1))
cN:
	cf = *(*int32)(unsafe.Add(a, uint32(f)))
	nH = *(*int64)(unsafe.Add(a, uint32(f)+136))
	if 0 < nH {
		goto cO
	}
cP:
	d8 = Fn19915(m, f)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = cg
	hX = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+151)) = uint8(hX)
	gw = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = gw
	hY = 65282
	*(*uint16)(unsafe.Add(a, uint32(f)+148)) = uint16(hY)
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(f)+64)) = gw
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = cg
	if d8 == cg {
		goto cQ
	}
cR:
	h0 = Fn19916(m, cf, d8)
	a = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	d9 = h0
cS:
	*(*int32)(unsafe.Add(a, uint32(c))) = d9
	h2 = Fn20025(m, f, 1)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if h4 != 0 {
		goto c
	}
	ea = 96
	eb = h - ea
	ec = 0
	base.MemoryFill(m, eb, ec, ea)
	ac = h - 100
	*(*int32)(unsafe.Add(a, uint32(ac))) = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	if ce < ec {
		au = ac
		av = at
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(eb))) = ce - 1
	Fn21084(m, l0, e)
	a = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if h6&2 != 0 {
		goto cT
	}
	ed = h - 68
	h7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)+68))
	if h8 == 1 {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(ed))) = 14172
	au = ac
	av = at
	goto o
cs:
	if as == 0 {
		*(*int32)(unsafe.Add(a, uint32(c))) = 7
		goto aa
	}
	hs = *(*int32)(unsafe.Add(a, uint32(l0)))
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	d0 = 0
	d1 = Fn19904(m, ht, as, -1, 133, d0, bU, d0)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	if d1 == 1 {
		goto cV
	}
	d2 = d1
cW:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d2
	goto ct
cV:
	d2 = 11
	goto cW
cu:
	hw = *(*int32)(unsafe.Add(a, _consts[79]))
	hx = m.T0[hw].(func(*base.Module, int32) int32)(m, as)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	hz = 25702016
	hA = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = hA - hx
	hB = 25702052
	hC = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, _consts[81])) = hC - 1
	goto cv
cL:
	Fn19920(m, a0, gu)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	goto ab
cM:
	at = 0
	ce = -1
	goto cN
cO:
	Fn19914(m, cf, f)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	goto cP
cQ:
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(cf)+87)))
	if hZ == 0 {
		d9 = 0
		goto cS
	}
	goto cR
cT:
	*(*int32)(unsafe.Add(a, uint32(h-68))) = 14170
	au = ac
	av = at
	goto o
cU:
	*(*int32)(unsafe.Add(a, uint32(ed))) = 14171
	au = ac
	av = at
	goto o
cw:
	ax = a3<<7&16256 | eh
	a6 = 2
	goto A
cx:
	ax = eh<<7&16256 | a3<<14&2080768 | ei
	a6 = 3
	goto A
cy:
	*(*int64)(unsafe.Add(a, uint32(B))) = base.I64_extend_i32_u(ci) & 255
	C = 1
	goto d
cz:
	*(*int64)(unsafe.Add(a, uint32(B))) = base.I64_extend_i32_u(ek<<7&16256 | cj)
	C = 2
	goto d
cA:
	*(*int64)(unsafe.Add(a, uint32(B))) = base.I64_extend_i32_u(aw | cj<<7&16256)
	C = 3
	goto d
cB:
	*(*int64)(unsafe.Add(a, uint32(B))) = base.I64_extend_i32_u(a4 | aw<<7)
	C = 4
	goto d
cC:
	*(*int64)(unsafe.Add(a, uint32(B))) = base.I64_extend_i32_u(ck|a4<<7) | base.I64_extend_i32_u(int32(uint32(aw)>>18))<<32
	C = 5
	goto d
cD:
	*(*int64)(unsafe.Add(a, uint32(B))) = base.I64_extend_i32_u(cl|ck<<7&266354560) | base.I64_extend_i32_u(int32(uint32(a5)>>18))<<32
	C = 6
	goto d
cE:
	et = 7
	*(*int64)(unsafe.Add(a, uint32(B))) = base.I64_extend_i32_u(es&-266354561|cl<<(uint(et)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(a5)>>11))<<32
	C = et
	goto d
cF:
	*(*int64)(unsafe.Add(a, uint32(B))) = base.I64_extend_i32_u(ev&-266354561|ew<<7) | base.I64_extend_i32_u(int32(uint32(a5)>>4))<<32
	C = 8
	goto d
cG:
	*(*int32)(unsafe.Add(a, uint32(c))) = 267
	goto c
cH:
	D = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ig = *(*int32)(unsafe.Add(a, uint32(l0)))
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+68))
	if ih == 1 {
		goto cX
	}
	il = *(*int32)(unsafe.Add(a, uint32(e)+12))
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	a8 = im + D
	eD = int32(*(*int8)(unsafe.Add(a, uint32(a8))))
	co = eD & 255
	if 0 <= eD {
		goto cY
	}
	eE = int32(*(*int8)(unsafe.Add(a, uint32(a8)+1)))
	eF = eE & 255
	if 0 <= eE {
		goto cZ
	}
	eG = int32(*(*int8)(unsafe.Add(a, uint32(a8)+2)))
	if 0 <= eG {
		goto c0
	}
	in = Fn21085(m, a8, a7+8)
	a = m.M
	io = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	cp = in
	cq = io & 2147483647
ac:
	cr = cq
	eH = cp + D
c1:
	eI = 1
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = int32(uint32(cr) >> (uint(eI) % 32))
	ip = cr & eI
	*(*uint8)(unsafe.Add(a, uint32(e)+100)) = uint8(ip)
	ay = eH
p:
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_s(ay)
	goto cI
cX:
	ii = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+100)) = uint8(ii)
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = 1
	ey = *(*int32)(unsafe.Add(a, uint32(e)+52))
	ez = *(*int32)(unsafe.Add(a, uint32(e)+12))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+8))
	if ey < eA {
		goto c2
	}
	cm = eA
c3:
	if cm <= D {
		goto c4
	}
	eB = *(*int32)(unsafe.Add(a, uint32(ez)))
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(eB+D))))
	if ij != 0 {
		goto c5
	}
	eC = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+100)) = uint8(eC)
	cn = D + eC
	if cm <= cn {
		goto ad
	}
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(cn+eB))))
	if ik != 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = 1
	ay = D + 2
	goto p
c2:
	cm = ey
	goto c3
c4:
	ay = D
	goto p
c5:
	ay = D
	goto p
ad:
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = 0
	ay = cn
	goto p
cY:
	cr = co
	eH = D + 1
	goto c1
cZ:
	cp = 2
	cq = co<<7&16256 | eF
	goto ac
c0:
	cp = 3
	cq = eF<<7&16256 | co<<14&2080768 | eG
	goto ac
cJ:
	iu = *(*int32)(unsafe.Add(a, uint32(h-52)))
	iv = *(*int32)(unsafe.Add(a, uint32(ee)))
	iw = *(*int32)(unsafe.Add(a, uint32(iv)+8))
	if iu < iw {
		goto c
	}
	goto cK
cf:
	cs = v + 104
	goto cg
ch:
	eL = 1
	if eL < b5 {
		h = eK
		v = cs
		b4 = b4 - 56
		b5 = b5 - eL
		b6 = b6 + 104
		goto b9
	}
	goto ci
T:
	*(*int32)(unsafe.Add(a, uint32(iG)+44)) = 7
	goto m
bs:
	iF = *(*int32)(unsafe.Add(a, uint32(l)+152))
	eP = iF
	eQ = 0
	goto bw
bt:
	eO = ct
	goto bu
bx:
	base.MemoryCopy(m, eP+eQ, iE, ad)
	goto by
c6:
	jb = *(*int32)(unsafe.Add(a, uint32(c)))
	if jb != 0 {
		aA = i
		goto ae
	}
	if i != 0 {
		goto c7
	}
	dp = 16
c8:
	jc = Fn19861(m)
	a = m.M
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	if jc == 0 {
		goto c9
	}
da:
	*(*int32)(unsafe.Add(a, uint32(c))) = 7
	aA = i
ae:
	bf = *(*int32)(unsafe.Add(a, uint32(g)+28))
	jg = *(*int32)(unsafe.Add(a, uint32(g)+24))
	Fn21059(m, jg)
	a = m.M
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	Fn21060(m, g)
	a = m.M
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(bf)+52))
	if e8 == 0 {
		aB = aA
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(bf)+52)) = 0
	jj = Fn20067(m, e8)
	a = m.M
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	jl = *(*int32)(unsafe.Add(a, uint32(bf)+44))
	if jl != 0 {
		aB = aA
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(bf)+44)) = jj
	aB = aA
C:
	jm = *(*int32)(unsafe.Add(a, uint32(c)))
	if jm == 0 {
		i = aB
		x = t
		L = az
		s = b0
		goto be
	}
	goto bN
bz:
	eR = 0
	Q = g + 92
	eS = eR
	ae = eR
db:
	cv = Q + 60
	eT = Q - -64
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	if eU <= l2 {
		goto af
	}
	eV = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = 0
	if k == cw {
		cA = cw
		goto ag
	}
	cx = eV
	cy = Y
	eW = k
dc:
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(cx))))
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(cy))))
	if eX == eY {
		goto dd
	}
	cA = eX - eY
ag:
	if cA != 0 {
		goto af
	}
	if eU == k {
		goto ah
	}
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(eV+k))))
	if iQ == 0 {
		goto ah
	}
af:
	cB = *(*int32)(unsafe.Add(a, uint32(Q)))
	if cB != 0 {
		goto de
	}
df:
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
ah:
	i1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if i1 == 0 {
		az = ae
		goto ai
	}
	if ae != 0 {
		goto dg
	}
dh:
	az = cv
ai:
	e5 = eS + 1
	i4 = *(*int32)(unsafe.Add(a, uint32(g)+52))
	if e5 < i4 {
		Q = Q + 104
		eS = e5
		ae = az
		goto db
	}
	if az != 0 {
		goto c6
	}
	goto bA
dd:
	cz = 1
	eZ = eW - cz
	if eZ != 0 {
		cx = cx + cz
		cy = cy + cz
		eW = eZ
		goto dc
	}
	cA = cw
	goto ag
de:
	iR = *(*int32)(unsafe.Add(a, _consts[77]))
	if iR != 0 {
		goto di
	}
dj:
	iZ = *(*int32)(unsafe.Add(a, _consts[78]))
	m.T0[iZ].(func(*base.Module, int32))(m, cB)
	a = m.M
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	goto df
di:
	iS = *(*int32)(unsafe.Add(a, _consts[79]))
	iT = m.T0[iS].(func(*base.Module, int32) int32)(m, cB)
	a = m.M
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	iV = 25702016
	iW = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = iW - iT
	iX = 25702052
	iY = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, _consts[81])) = iY - 1
	goto dj
dg:
	cC = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(eT)))
	if cC < cD {
		goto dk
	}
	bc = cD
dl:
	if 0 < bc {
		goto dm
	}
dn:
	e4 = cC - cD
do:
	if e4 <= 0 {
		az = ae
		goto ai
	}
	goto dh
dk:
	bc = cC
	goto dl
dm:
	i2 = *(*int32)(unsafe.Add(a, uint32(ae)))
	i3 = *(*int32)(unsafe.Add(a, uint32(cv)))
	cE = 0
	if bc == cE {
		bd = cE
		goto aj
	}
	cF = i2
	cG = i3
	e0 = bc
dp:
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(cF))))
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(cG))))
	if e1 == e2 {
		goto dq
	}
	bd = e1 - e2
aj:
	if bd != 0 {
		e4 = bd
		goto do
	}
	goto dn
dq:
	cH = 1
	e3 = e0 - cH
	if e3 != 0 {
		cF = cF + cH
		cG = cG + cH
		e0 = e3
		goto dp
	}
	bd = cE
	goto aj
ak:
	*(*int64)(unsafe.Add(a, uint32(bg)+32)) = dq + 1
	*(*int32)(unsafe.Add(a, uint32(bg+base.I32_wrap_i64(dq)<<2+56))) = g
	aB = bg
	goto C
dr:
	nJ = *(*int64)(unsafe.Add(a, uint32(af)+32))
	dq = nJ
	bg = af
	goto ak
c7:
	do = *(*int64)(unsafe.Add(a, uint32(i)+32))
	nI = *(*int64)(unsafe.Add(a, uint32(i)+40))
	if do != nI {
		dq = do
		bg = i
		goto ak
	}
	dp = do << 1
	goto c8
ds:
	if i != 0 {
		goto al
	}
	e7 = base.I32_wrap_i64(gx)
	if e7 == 0 {
		goto al
	}
	base.MemoryFill(m, af, int32(0), e7)
al:
	*(*int64)(unsafe.Add(a, uint32(af)+40)) = dp
	jf = *(*int32)(unsafe.Add(a, uint32(c)))
	if jf == 0 {
		goto dr
	}
	aA = af
	goto ae
c9:
	gx = dp*80 + 136
	af = Fn19865(m, i, gx)
	a = m.M
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	if af != 0 {
		goto ds
	}
	goto da
aN:
	E = Fn21014(m, l0)
	a = m.M
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	jo = aC + 48
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(jo)
	if E == 0 {
		P = l0
		J = l5
		z = b
		A = c
		K = j
		goto f
	}
	Fn21106(m, l0, E, l3|16, l4, j, k, -1, 0, b+12)
	a = m.M
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(E)))
	fa = 1
	*(*int32)(unsafe.Add(a, uint32(E))) = e9 - fa
	if fa < e9 {
		P = l0
		J = l5
		z = b
		A = c
		K = j
		goto f
	}
	fb = *(*int32)(unsafe.Add(a, uint32(E)+28))
	if 0 < fb {
		goto dt
	}
du:
	jB = *(*int32)(unsafe.Add(a, _consts[77]))
	if jB != 0 {
		goto dv
	}
dw:
	jJ = *(*int32)(unsafe.Add(a, _consts[78]))
	m.T0[jJ].(func(*base.Module, int32))(m, E)
	a = m.M
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	P = l0
	J = l5
	z = b
	A = c
	K = j
	goto f
dt:
	fc = 0
	cI = E + 40
	fd = fb
dx:
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	if cJ != 0 {
		goto dy
	}
	cK = fd
dz:
	fe = fc + 1
	if fe < cK {
		fc = fe
		cI = cI + 12
		fd = cK
		goto dx
	}
	goto du
dy:
	jq = *(*int32)(unsafe.Add(a, _consts[77]))
	if jq != 0 {
		goto dA
	}
dB:
	jy = *(*int32)(unsafe.Add(a, _consts[78]))
	m.T0[jy].(func(*base.Module, int32))(m, cJ)
	a = m.M
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	jA = *(*int32)(unsafe.Add(a, uint32(E)+28))
	cK = jA
	goto dz
dA:
	jr = *(*int32)(unsafe.Add(a, _consts[79]))
	js = m.T0[jr].(func(*base.Module, int32) int32)(m, cJ)
	a = m.M
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	ju = 25702016
	jv = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = jv - js
	jw = 25702052
	jx = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, _consts[81])) = jx - 1
	goto dB
dv:
	jC = *(*int32)(unsafe.Add(a, _consts[79]))
	jD = m.T0[jC].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	jF = 25702016
	jG = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = jG - jD
	jH = 25702052
	jI = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, _consts[81])) = jI - 1
	goto dw
dC:
	base.MemoryFill(m, cL, int32(0), int32(136))
	cM = cL
	goto O
aO:
	cL = Fn19863(m, 136)
	a = m.M
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	if cL != 0 {
		goto dC
	}
	goto aP
aQ:
	jT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	fg = 14173
	aE = jT * 12
	fh = 14174
	goto aR
aS:
	aF = 0
	goto k
dD:
	if aE == 0 {
		aF = bj
		goto k
	}
	base.MemoryFill(m, bj, int32(0), aE)
	aF = bj
	goto k
aT:
	bj = Fn19863(m, base.I64_extend_i32_u(aE))
	a = m.M
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	if bj != 0 {
		goto dD
	}
	goto aU
aV:
	aF = 0
	goto k
aW:
	j0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bs = j0
	goto v
aX:
	j1 = 48
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(j1)
	Fn21112(m, l0, l4, j, k, 0, 14177, b+32)
	a = m.M
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	goto aY
aZ:
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ah = 0
	cN = j6
dE:
	j7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if j7 == 0 {
		goto dF
	}
	bk = cN
dG:
	if bk <= 0 {
		goto dH
	}
	cO = ah * 12
	fi = ah
dI:
	kc = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cP = kc + cO
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	if cQ != 0 {
		goto dJ
	}
dK:
	*(*int32)(unsafe.Add(a, uint32(cP)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(cP))) = 0
	fj = fi + 1
	fk = *(*int32)(unsafe.Add(a, uint32(b)+48))
	fl = fk + ah
	if fj < fl {
		cO = cO + 12
		fi = fj
		goto dI
	}
	cR = fl
	fm = fk
dL:
	kn = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cR < kn {
		ah = cR
		cN = fm
		goto dE
	}
	goto a0
dF:
	j8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	j9 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	m.T0[j9].(func(*base.Module, int32, int32, int32, int32))(m, l0, b+60, cN, j8+ah*12)
	a = m.M
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
	kb = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bk = kb
	goto dG
dH:
	cR = ah + bk
	fm = bk
	goto dL
dJ:
	kd = *(*int32)(unsafe.Add(a, _consts[77]))
	if kd != 0 {
		goto dM
	}
dN:
	kl = *(*int32)(unsafe.Add(a, _consts[78]))
	m.T0[kl].(func(*base.Module, int32))(m, cQ)
	a = m.M
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	goto dK
dM:
	ke = *(*int32)(unsafe.Add(a, _consts[79]))
	kf = m.T0[ke].(func(*base.Module, int32) int32)(m, cQ)
	a = m.M
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	kh = 25702016
	ki = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = ki - kf
	kj = 25702052
	kk = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, _consts[81])) = kk - 1
	goto dN
dO:
	fo = base.I32_wrap_i64(gy)
	if fo != 0 {
		goto dP
	}
dQ:
	fp = p + 12
	*(*int32)(unsafe.Add(a, uint32(p))) = fp
	aG = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = aG
	if aG == 0 {
		goto am
	}
	if aG == 0 {
		goto am
	}
	ks = *(*int32)(unsafe.Add(a, uint32(b)+60))
	base.MemoryCopy(m, fp, ks, aG)
am:
	kt = *(*int32)(unsafe.Add(a, uint32(c)))
	if kt != 0 {
		br = p
		goto an
	}
	ku = Fn19861(m)
	a = m.M
	kv = m.ExcPending
	if kv != 0 {
		goto a
	}
	if ku != 0 {
		goto D
	}
	kw = *(*int32)(unsafe.Add(a, _consts[77]))
	if kw != 0 {
		goto dR
	}
	kK = *(*int32)(unsafe.Add(a, _consts[85]))
	fr = m.T0[kK].(func(*base.Module, int32) int32)(m, 296)
	a = m.M
	kL = m.ExcPending
	if kL != 0 {
		goto a
	}
	if fr != 0 {
		d = fr
		goto E
	}
D:
	*(*int32)(unsafe.Add(a, uint32(c))) = 7
	br = p
an:
	k9 = *(*int32)(unsafe.Add(a, _consts[77]))
	if k9 != 0 {
		goto dS
	}
dT:
	lh = *(*int32)(unsafe.Add(a, _consts[78]))
	m.T0[lh].(func(*base.Module, int32))(m, br)
	a = m.M
	li = m.ExcPending
	if li != 0 {
		goto a
	}
	goto l
a1:
	gy = base.I64_extend_i32_s(fn) + 20
	p = Fn19863(m, gy)
	a = m.M
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	if p != 0 {
		goto dO
	}
	goto a2
dP:
	base.MemoryFill(m, p, int32(0), fo)
	goto dQ
E:
	fs = 0
	base.MemoryFill(m, d, fs, int32(296))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = 2
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = d + 288
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 14169
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = l0
	kM = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if fs < kM {
		goto dU
	}
	k5 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(k5)
	bq = p
ao:
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+188)))
	if k6&2 != 0 {
		goto dV
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)+68))
	if k8 == 1 {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(d)+220)) = 14172
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	if bq == 0 {
		goto l
	}
	br = bq
	goto an
dR:
	kx = *(*int32)(unsafe.Add(a, _consts[86]))
	fq = m.T0[kx].(func(*base.Module, int32) int32)(m, 296)
	a = m.M
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	kz = *(*int32)(unsafe.Add(a, _consts[87]))
	if uint32(kz) <= 295 {
		goto dX
	}
dY:
	gz = *(*int64)(unsafe.Add(a, _consts[88]))
	if gz <= 0 {
		goto F
	}
	gA = base.I64_extend_i32_s(fq)
	gB = int64(*(*uint32)(unsafe.Add(a, _consts[80])))
	if gz-gA <= gB {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, _consts[89])) = 0
F:
	kA = *(*int32)(unsafe.Add(a, _consts[85]))
	bl = m.T0[kA].(func(*base.Module, int32) int32)(m, fq)
	a = m.M
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	if bl == 0 {
		goto D
	}
	kC = *(*int32)(unsafe.Add(a, _consts[79]))
	kD = m.T0[kC].(func(*base.Module, int32) int32)(m, bl)
	a = m.M
	kE = m.ExcPending
	if kE != 0 {
		goto a
	}
	kF = *(*int32)(unsafe.Add(a, _consts[80]))
	cS = kD + kF
	*(*int32)(unsafe.Add(a, _consts[80])) = cS
	kG = *(*int32)(unsafe.Add(a, _consts[90]))
	if uint32(kG) < uint32(cS) {
		goto d0
	}
d1:
	kH = 25702052
	kI = *(*int32)(unsafe.Add(a, _consts[81]))
	cT = kI + 1
	*(*int32)(unsafe.Add(a, _consts[81])) = cT
	kJ = *(*int32)(unsafe.Add(a, _consts[91]))
	if uint32(cT) <= uint32(kJ) {
		d = bl
		goto E
	}
	*(*int32)(unsafe.Add(a, _consts[91])) = cT
	d = bl
	goto E
dX:
	*(*int32)(unsafe.Add(a, _consts[87])) = 296
	goto dY
dZ:
	*(*int32)(unsafe.Add(a, _consts[89])) = 1
	gC = *(*int64)(unsafe.Add(a, _consts[92]))
	if gC == 0 {
		goto F
	}
	if gB < gC-gA {
		goto F
	}
	goto D
d0:
	*(*int32)(unsafe.Add(a, _consts[90])) = cS
	goto d1
dU:
	q = d + 184
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = p
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	G = d + 272
	cU = int32(*(*int8)(unsafe.Add(a, uint32(F))))
	if 0 <= cU {
		goto d2
	}
	ft = 255
	fu = cU & ft
	fv = int32(*(*int8)(unsafe.Add(a, uint32(F)+1)))
	cV = fv & ft
	if 0 <= fv {
		goto d3
	}
	fw = int32(*(*int8)(unsafe.Add(a, uint32(F)+2)))
	aH = (fw&127 | fu<<14) & 2080895
	if 0 <= fw {
		goto d4
	}
	fx = int32(*(*int8)(unsafe.Add(a, uint32(F)+3)))
	bm = (cV<<14 | fx&127) & 2080895
	if 0 <= fx {
		goto d5
	}
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(F)+4)))
	cW = fy | aH<<14
	fz = base.I32_extend8_s(fy)
	if 0 <= fz {
		goto d6
	}
	fA = int32(*(*int8)(unsafe.Add(a, uint32(F)+5)))
	cX = fA&255 | bm<<14
	bn = bm | aH<<7
	if 0 <= fA {
		goto d7
	}
	fB = int32(*(*int8)(unsafe.Add(a, uint32(F)+6)))
	fC = fB&255 | cW<<14
	if 0 <= fB {
		goto d8
	}
	fE = int32(*(*int8)(unsafe.Add(a, uint32(F)+7)))
	fF = fE&255 | cX<<14
	fG = fC & 2080895
	if 0 <= fE {
		goto d9
	}
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	fH = 15
	*(*int64)(unsafe.Add(a, uint32(G))) = base.I64_extend_i32_u(fF<<8&532709120|(kN|fG<<(uint(fH)%32))) | base.I64_extend_i32_u(int32(uint32(fz)>>3)&fH|bn<<4)<<32
	H = 9
e:
	*(*int64)(unsafe.Add(a, uint32(d)+208)) = base.I64_extend_i32_u(H)
	kO = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+236)) = kO
	kP = *(*int32)(unsafe.Add(a, uint32(d)+72))
	kQ = 1
	*(*uint16)(unsafe.Add(a, uint32(kP)+4)) = uint16(kQ)
	if l3&2 != 0 {
		goto ea
	}
	kT = m.G0
	bo = kT - 16
	m.G0 = bo
	kU = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if kU == 0 {
		goto eb
	}
ec:
	m.G0 = bo + 16
	bq = 0
	goto ao
d2:
	*(*int64)(unsafe.Add(a, uint32(G))) = base.I64_extend_i32_u(cU) & 255
	H = 1
	goto e
d3:
	*(*int64)(unsafe.Add(a, uint32(G))) = base.I64_extend_i32_u(fu<<7&16256 | cV)
	H = 2
	goto e
d4:
	*(*int64)(unsafe.Add(a, uint32(G))) = base.I64_extend_i32_u(aH | cV<<7&16256)
	H = 3
	goto e
d5:
	*(*int64)(unsafe.Add(a, uint32(G))) = base.I64_extend_i32_u(bm | aH<<7)
	H = 4
	goto e
d6:
	*(*int64)(unsafe.Add(a, uint32(G))) = base.I64_extend_i32_u(cW|bm<<7) | base.I64_extend_i32_u(int32(uint32(aH)>>18))<<32
	H = 5
	goto e
d7:
	*(*int64)(unsafe.Add(a, uint32(G))) = base.I64_extend_i32_u(cX|cW<<7&266354560) | base.I64_extend_i32_u(int32(uint32(bn)>>18))<<32
	H = 6
	goto e
d8:
	fD = 7
	*(*int64)(unsafe.Add(a, uint32(G))) = base.I64_extend_i32_u(fC&-266354561|cX<<(uint(fD)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(bn)>>11))<<32
	H = fD
	goto e
d9:
	*(*int64)(unsafe.Add(a, uint32(G))) = base.I64_extend_i32_u(fF&-266354561|fG<<7) | base.I64_extend_i32_u(int32(uint32(bn)>>4))<<32
	H = 8
	goto e
ea:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 1
	kR = *(*int32)(unsafe.Add(a, uint32(d)+188))
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = kR | 2
	Fn21094(m, l0, q)
	a = m.M
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	bq = 0
	goto ao
eb:
	I = *(*int32)(unsafe.Add(a, uint32(q)+24))
	kV = *(*int32)(unsafe.Add(a, uint32(l0)))
	kW = *(*int32)(unsafe.Add(a, uint32(kV)+68))
	if kW == 1 {
		goto ed
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	bp = k1 + I
	fN = int32(*(*int8)(unsafe.Add(a, uint32(bp))))
	c0 = fN & 255
	if 0 <= fN {
		goto ee
	}
	fO = int32(*(*int8)(unsafe.Add(a, uint32(bp)+1)))
	fP = fO & 255
	if 0 <= fO {
		goto ef
	}
	fQ = int32(*(*int8)(unsafe.Add(a, uint32(bp)+2)))
	if 0 <= fQ {
		goto eg
	}
	k2 = Fn21085(m, bp, bo+8)
	a = m.M
	k3 = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	c1 = k2
	c2 = k3 & 2147483647
aq:
	c3 = c2
	fR = c1 + I
eh:
	fS = 1
	*(*int32)(unsafe.Add(a, uint32(q)+96)) = int32(uint32(c3) >> (uint(fS) % 32))
	k4 = c3 & fS
	*(*uint8)(unsafe.Add(a, uint32(q)+100)) = uint8(k4)
	aI = fR
q:
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = base.I64_extend_i32_s(aI)
	goto ec
ed:
	kX = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+100)) = uint8(kX)
	*(*int32)(unsafe.Add(a, uint32(q)+96)) = 1
	fI = *(*int32)(unsafe.Add(a, uint32(q)+52))
	fJ = *(*int32)(unsafe.Add(a, uint32(q)+12))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+8))
	if fI < fK {
		goto ei
	}
	cY = fK
ej:
	if cY <= I {
		goto ek
	}
	fL = *(*int32)(unsafe.Add(a, uint32(fJ)))
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(fL+I))))
	if kY != 0 {
		goto el
	}
	fM = 1
	*(*uint8)(unsafe.Add(a, uint32(q)+100)) = uint8(fM)
	cZ = I + fM
	if cY <= cZ {
		goto ar
	}
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(cZ+fL))))
	if kZ != 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(q)+96)) = 1
	aI = I + 2
	goto q
ei:
	cY = fI
	goto ej
ek:
	aI = I
	goto q
el:
	aI = I
	goto q
ar:
	*(*int32)(unsafe.Add(a, uint32(q)+96)) = 0
	aI = cZ
	goto q
ee:
	c3 = c0
	fR = I + 1
	goto eh
ef:
	c1 = 2
	c2 = c0<<7&16256 | fP
	goto aq
eg:
	c1 = 3
	c2 = fP<<7&16256 | c0<<14&2080768 | fQ
	goto aq
dV:
	*(*int32)(unsafe.Add(a, uint32(d)+220)) = 14170
	goto ap
dW:
	*(*int32)(unsafe.Add(a, uint32(d)+220)) = 14171
	goto ap
dS:
	la = *(*int32)(unsafe.Add(a, _consts[79]))
	lb = m.T0[la].(func(*base.Module, int32) int32)(m, br)
	a = m.M
	lc = m.ExcPending
	if lc != 0 {
		goto a
	}
	ld = 25702016
	le = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = le - lb
	lf = 25702052
	lg = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, _consts[81])) = lg - 1
	goto dT
a3:
	lp = *(*int32)(unsafe.Add(a, _consts[77]))
	if lp != 0 {
		goto em
	}
en:
	lx = *(*int32)(unsafe.Add(a, _consts[78]))
	m.T0[lx].(func(*base.Module, int32))(m, c5)
	a = m.M
	ly = m.ExcPending
	if ly != 0 {
		goto a
	}
	goto a4
em:
	lq = *(*int32)(unsafe.Add(a, _consts[79]))
	lr = m.T0[lq].(func(*base.Module, int32) int32)(m, c5)
	a = m.M
	ls = m.ExcPending
	if ls != 0 {
		goto a
	}
	lt = 25702016
	lu = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = lu - lr
	lv = 25702052
	lw = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, _consts[81])) = lw - 1
	goto en
a5:
	fZ = 0
	c6 = O + 40
	f0 = fY
eo:
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if c7 != 0 {
		goto ep
	}
	c8 = f0
eq:
	f1 = fZ + 1
	if f1 < c8 {
		fZ = f1
		c6 = c6 + 12
		f0 = c8
		goto eo
	}
	goto a6
ep:
	lz = *(*int32)(unsafe.Add(a, _consts[77]))
	if lz != 0 {
		goto er
	}
es:
	lH = *(*int32)(unsafe.Add(a, _consts[78]))
	m.T0[lH].(func(*base.Module, int32))(m, c7)
	a = m.M
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(O)+28))
	c8 = lJ
	goto eq
er:
	lA = *(*int32)(unsafe.Add(a, _consts[79]))
	lB = m.T0[lA].(func(*base.Module, int32) int32)(m, c7)
	a = m.M
	lC = m.ExcPending
	if lC != 0 {
		goto a
	}
	lD = 25702016
	lE = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = lE - lB
	lF = 25702052
	lG = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, _consts[81])) = lG - 1
	goto es
a7:
	lL = *(*int32)(unsafe.Add(a, _consts[79]))
	lM = m.T0[lL].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	lN = m.ExcPending
	if lN != 0 {
		goto a
	}
	lO = 25702016
	lP = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = lP - lM
	lQ = 25702052
	lR = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, _consts[81])) = lR - 1
	goto a8
a9:
	lU = *(*int32)(unsafe.Add(a, _consts[77]))
	if lU != 0 {
		goto et
	}
eu:
	l8 = *(*int32)(unsafe.Add(a, _consts[78]))
	m.T0[l8].(func(*base.Module, int32))(m, c9)
	a = m.M
	l9 = m.ExcPending
	if l9 != 0 {
		goto a
	}
	goto ba
et:
	lV = *(*int32)(unsafe.Add(a, _consts[79]))
	lW = m.T0[lV].(func(*base.Module, int32) int32)(m, c9)
	a = m.M
	lX = m.ExcPending
	if lX != 0 {
		goto a
	}
	lY = 25702016
	lZ = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = lZ - lW
	l6 = 25702052
	l7 = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, _consts[81])) = l7 - 1
	goto eu
aG:
	gg = 1
	goto aL
aI:
	S = bv + 396
	f8 = f7
ev:
	mn = *(*int32)(unsafe.Add(a, uint32(S)))
	bx = 1
	*(*int32)(unsafe.Add(a, uint32(S))) = mn | bx
	f9 = S - 312
	mo = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = mo | bx
	ga = S - 208
	mp = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = mp | bx
	gb = S - 104
	mq = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = mq | bx
	db = f8 + 4
	if bw&2147483644 != db {
		S = S + 416
		f8 = db
		goto ev
	}
	if f6 == 0 {
		goto M
	}
	gc = db
	goto aJ
aM:
	mx = *(*int32)(unsafe.Add(a, _consts[86]))
	gh = m.T0[mx].(func(*base.Module, int32) int32)(m, 296)
	a = m.M
	my = m.ExcPending
	if my != 0 {
		goto a
	}
	mz = *(*int32)(unsafe.Add(a, _consts[87]))
	if uint32(mz) <= 295 {
		goto ew
	}
ex:
	gE = *(*int64)(unsafe.Add(a, _consts[88]))
	if gE <= 0 {
		goto G
	}
	gF = base.I64_extend_i32_s(gh)
	gG = int64(*(*uint32)(unsafe.Add(a, _consts[80])))
	if gE-gF <= gG {
		goto ey
	}
	*(*int32)(unsafe.Add(a, _consts[89])) = 0
G:
	mA = *(*int32)(unsafe.Add(a, _consts[85]))
	bz = m.T0[mA].(func(*base.Module, int32) int32)(m, gh)
	a = m.M
	mB = m.ExcPending
	if mB != 0 {
		goto a
	}
	if bz == 0 {
		goto t
	}
	mC = *(*int32)(unsafe.Add(a, _consts[79]))
	mD = m.T0[mC].(func(*base.Module, int32) int32)(m, bz)
	a = m.M
	mE = m.ExcPending
	if mE != 0 {
		goto a
	}
	mF = *(*int32)(unsafe.Add(a, _consts[80]))
	de = mD + mF
	*(*int32)(unsafe.Add(a, _consts[80])) = de
	mG = *(*int32)(unsafe.Add(a, _consts[90]))
	if uint32(mG) < uint32(de) {
		goto ez
	}
eA:
	mH = 25702052
	mI = *(*int32)(unsafe.Add(a, _consts[81]))
	df = mI + 1
	*(*int32)(unsafe.Add(a, _consts[81])) = df
	mJ = *(*int32)(unsafe.Add(a, _consts[91]))
	if uint32(df) <= uint32(mJ) {
		w = bz
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[91])) = df
	w = bz
	goto r
ew:
	*(*int32)(unsafe.Add(a, _consts[87])) = 296
	goto ex
ey:
	*(*int32)(unsafe.Add(a, _consts[89])) = 1
	gH = *(*int64)(unsafe.Add(a, _consts[92]))
	if gH == 0 {
		goto G
	}
	if gG < gH-gF {
		goto G
	}
	goto t
ez:
	*(*int32)(unsafe.Add(a, _consts[90])) = de
	goto eA
aE:
	Fn21082(m, w)
	a = m.M
	mN = m.ExcPending
	if mN != 0 {
		goto a
	}
	goto aF
ay:
	gn = 0
	di = r + 40
	gp = gm
eB:
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	if dj != 0 {
		goto eC
	}
	dk = gp
eD:
	gq = gn + 1
	if gq < dk {
		gn = gq
		di = di + 12
		gp = dk
		goto eB
	}
	goto az
eC:
	mP = *(*int32)(unsafe.Add(a, _consts[77]))
	if mP != 0 {
		goto eE
	}
eF:
	mX = *(*int32)(unsafe.Add(a, _consts[78]))
	m.T0[mX].(func(*base.Module, int32))(m, dj)
	a = m.M
	mY = m.ExcPending
	if mY != 0 {
		goto a
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(r)+28))
	dk = mZ
	goto eD
eE:
	mQ = *(*int32)(unsafe.Add(a, _consts[79]))
	mR = m.T0[mQ].(func(*base.Module, int32) int32)(m, dj)
	a = m.M
	mS = m.ExcPending
	if mS != 0 {
		goto a
	}
	mT = 25702016
	mU = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = mU - mR
	mV = 25702052
	mW = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, _consts[81])) = mW - 1
	goto eF
aA:
	m1 = *(*int32)(unsafe.Add(a, _consts[79]))
	m2 = m.T0[m1].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	m3 = m.ExcPending
	if m3 != 0 {
		goto a
	}
	m4 = 25702016
	m5 = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = m5 - m2
	m6 = 25702052
	m7 = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, _consts[81])) = m7 - 1
	goto aB
aC:
	na = *(*int32)(unsafe.Add(a, _consts[77]))
	if na != 0 {
		goto eG
	}
eH:
	ni = *(*int32)(unsafe.Add(a, _consts[78]))
	m.T0[ni].(func(*base.Module, int32))(m, bA)
	a = m.M
	nj = m.ExcPending
	if nj != 0 {
		goto a
	}
	goto aD
eG:
	nb = *(*int32)(unsafe.Add(a, _consts[79]))
	nc = m.T0[nb].(func(*base.Module, int32) int32)(m, bA)
	a = m.M
	nd = m.ExcPending
	if nd != 0 {
		goto a
	}
	ne = 25702016
	nf = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = nf - nc
	ng = 25702052
	nh = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, _consts[81])) = nh - 1
	goto eH
aw:
	nv = *(*int32)(unsafe.Add(a, _consts[79]))
	nw = m.T0[nv].(func(*base.Module, int32) int32)(m, al)
	a = m.M
	nx = m.ExcPending
	if nx != 0 {
		goto a
	}
	ny = 25702016
	nz = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = nz - nw
	nA = 25702052
	nB = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, _consts[81])) = nB - 1
	goto ax
}
func Fn22992(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	base.Wasm_trap_unreachable()
	for {
	}
}
