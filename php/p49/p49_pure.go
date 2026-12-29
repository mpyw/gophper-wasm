//go:build !arm64 && !amd64

package p49

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p48"
	"math"
	"unsafe"
)

func Fn640(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var gC, e, cN, cO, gD, cP, a3, f, p, cQ, y, X, cR, a4, b, cS int32
	var gE, gF, gG, cT, cU, w, a5, Y, a6, a7, a8, a9, gH, cV, h, cW int32
	var cX, ba, bb, cY, gI, cZ, bc, c0, c1, bd, c2, c3, z, c4, A, Z int32
	var aa, gJ, gK, gL, gM, be, c5, c6, bf, bg, c7, c8, c9, gN, gO, gP int32
	var gQ, gR, bh, da, gS, gT, db, dc, Q, dd, bi, gU, gV, B, gW, de int32
	var df, dg, bj, gX, dh, gY, gZ, di, dj, dk, bk, bl, dl, ab, g0, dm int32
	var ac, dn, g1, do, g2, dp, dq, bm, dr, ds, g3, g4, g5, dt, g6, g7 int32
	var bn, bo, c, bp, ad, ae, du, g8, af, g9, ha, dv, hb, hc, hd, dw int32
	var he, hf, hg, dx, hh, hi, hj, dy, hk, hl, hm, hn, ho, hp, hq, hr int32
	var hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH int32
	var hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX int32
	var hY, hZ, h0, h1, h2, h3, h4, h5, C, h6, dz, h7, h8, bq, x, h9 int32
	var dA, dB, ia, ib, dC, dD, br, ic, id, ie, ig, ih, ii, ij, dE, ik int32
	var il, im, in, io, ip, iq, dF, ir, dG, is, it, iu, iv, iw, R, ag int32
	var dH, dI, dJ, ix, iy, dK, iz, iA, iB, iC, bs, dL, iD, ah, ai, dM int32
	var iE, aj, iF, iG, dN, iH, iI, iJ, dO, iK, iL, iM, dP, iN, iO, iP int32
	var dQ, q, iQ, iR, ak, bt, bu, bv, bw, iS, dR, i, dS, dT, bx, by int32
	var dU, iT, dV, bz, dW, dX, bA, dY, dZ, D, d0, E, al, am, iU, iV int32
	var iW, iX, bB, d1, d2, bC, bD, d3, d4, d5, iY, iZ, d6, d7, i0, i1 int32
	var d8, i2, S, an, d9, ea, eb, i3, i4, ec, i5, i6, i7, i8, bE, ed int32
	var i9, ao, ap, ee, ja, aq, jb, jc, ef, jd, je, jf, eg, jg, jh, ji int32
	var eh, jj, jk, jl, ei, r, jm, jn, ar, bF, bG, bH, bI, jo, ej, j int32
	var ek, el, bJ, bK, em, jp, en, bL, eo, ep, bM, eq, er, F, es, G int32
	var as, at, jq, jr, js, jt, bN, et, eu, bO, bP, ev, ew, ex, ju, jv int32
	var ey, ez, jw, jx, eA, jy, T, au, eB, eC, eD, jz, jA, eE, jB, jC int32
	var jD, jE, bQ, eF, jF, av, aw, eG, jG, ax, jH, jI, eH, jJ, jK, jL int32
	var eI, jM, jN, jO, eJ, jP, jQ, jR, eK, s, jS, jT, ay, bR, bS, bT int32
	var bU, jU, eL, k, eM, eN, bV, bW, eO, jV, eP, bX, eQ, eR, bY, eS int32
	var eT, H, eU, I, az, aA, jW, jX, jY, jZ, bZ, eV, eW, b0, b1, eX int32
	var eY, eZ, j0, j1, e0, e1, j2, j3, e2, j4, aB, aC, e3, j5, aD, j6 int32
	var j7, e4, j8, j9, ka, e5, kb, kc, kd, e6, ke, kf, kg, e7, t, kh int32
	var ki, aE, b2, b3, b4, b5, kj, e8, l, e9, fa, b6, b7, fb, kk, fc int32
	var b8, fd, fe, b9, ff, fg, J, fh, K, aF, aG, kl, km, kn, ko, ca int32
	var fi, fj, cb, cc, fk, fl, fm, kp, kq, fn, fo, kr, ks, fp, kt, U int32
	var aH, fq, fr, fs, ku, kv, ft, kw, kx, ky, kz, cd, fu, kA, aI, aJ int32
	var fv, kB, aK, kC, kD, fw, kE, kF, kG, fx, kH, kI, kJ, fy, kK, kL int32
	var kM, fz, u, kN, kO, aL, ce, cf, cg, ch, kP, fA, n, fB, fC, ci int32
	var cj, fD, kQ, fE, ck, fF, fG, cl, fH, fI, L, fJ, N, aM, aN, kR int32
	var kS, kT, kU, cm, fK, fL, cn, co, fM, fN, fO, kV, kW, fP, fQ, kX int32
	var kY, fR, kZ, V, aO, fS, fT, fU, k0, k1, fV, k2, k3, k4, k5, cp int32
	var fW, k6, aP, aQ, fX, k7, aR, k8, k9, fY, la, lb, lc, fZ, ld, le int32
	var lf, f0, lg, lh, li, f1, v, lj, lk, aS, cq, cr, cs, ct, ll, f2 int32
	var o, f3, f4, cu, cv, f5, lm, f6, cw, f7, f8, cx, f9, ga, O, gb int32
	var P, aT, aU, ln, lo, lp, lq, cy, gc, gd, cz, cA, ge, gf, gg, lr int32
	var ls, gh, gi, lt, lu, gj, lv, W, aV, gk, gl, gm, lw, lx, gn, ly int32
	var lz, lA, lB, cB, gp, lC, lD, lE, gq, lF, gr, lG, lH, lI, lJ, lK int32
	var lL, lM, lN, lO, lP, gs, lQ, lR, lS, lT, gt, gu, lU, gv, lV, lW int32
	var lX, gw, lY, lZ, aW, l5, l6, cC, l7, cD, gx, gy, aX, l8, l9, cE int32
	var ma, aY, mb, mc, cF, md, me, mf, mg, mh, mi, cG, mj, aZ, mk, ml int32
	var cH, mm, gz, d, gA, mn, mo, mp, cI, mq, a0, mr, ms, cJ, mt, gB int32
	var mu, mv, mw, mx, cK, a1, my, mz, cL, mA, a2, mB, mC, cM, mD, g int32
	_, _ = lU, lV
	gC = m.G0
	e = gC - 16
	m.G0 = e
	cN = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = cN + 1
	if 999 < cN {
		goto A
	}
	cO = l1 + 3
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	cP = gD - 137
	if 6 < uint32(cP) {
		a3 = cO
		goto k
	}
	if int32(1)<<(uint(cP)%32)&99 == 0 {
		a3 = cO
		goto k
	}
	a3 = l1 + 5
k:
	if l2 != 0 {
		goto B
	}
	f = 32
C:
	p = l0 + 20
	cQ = l0 + 45
	y = l0 + 21
	X = l1
	cR = a3
	a4 = 1
D:
	b = cR
b:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch cS {
	case 0, 1, 2, 3, 12, 13, 14, 15, 18, 20, 22, 23, 24, 25, 26, 28, 31, 32, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 113, 114, 115, 116, 117, 125, 126, 139, 144, 145, 146, 147, 148, 149, 150, 154, 155, 156, 157, 158, 159, 160, 161, 162, 163, 164, 165, 166:
		goto E
	case 4, 5, 169, 170:
		goto F
	case 6:
		goto G
	case 7:
		goto H
	case 8:
		goto I
	case 9:
		goto J
	case 10:
		goto K
	case 11:
		goto L
	case 16:
		goto M
	case 17, 21:
		goto N
	case 19:
		goto O
	case 27:
		goto P
	case 29, 35, 36, 43:
		gv = b
		goto l
	case 30, 48, 49, 56:
		gt = b
		goto m
	case 33, 34, 37, 38, 42, 44:
		goto Q
	case 39, 40, 45:
		goto R
	case 41:
		goto S
	case 46, 47, 50, 51, 55, 57:
		goto T
	case 52, 53, 58:
		goto U
	case 54:
		goto V
	case 85, 86, 89, 90, 94, 96:
		br = b
		goto n
	case 87, 88, 95:
		goto W
	case 91, 92, 97:
		goto X
	case 93:
		goto Y
	default:
		g = 3
	case 110:
		goto o
	case 111:
		bm = 0
		goto f
	case 112:
		goto Z
	case 118:
		goto aa
	case 119:
		goto ab
	case 120:
		a2 = 2
		goto g
	case 121, 122, 123, 124:
		goto ac
	case 127, 131:
		goto ad
	case 128, 129, 130, 132:
		goto ae
	case 133, 134, 135, 136, 137, 138, 140, 141, 142, 143:
		goto h
	case 151, 152, 153:
		goto af
	case 167:
		goto ag
	}
d:
	m.G0 = e + 16
	return g
A:
	g = 4
	goto d
B:
	f = 16
	goto C
F:
	b = b + 1
	goto b
g:
	mB = int32(*(*uint8)(unsafe.Add(a, uint32(X)+2)))
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(X)+1)))
	cM = mB + (X + mC<<8)
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(cM))))
	if mD == 120 {
		X = cM
		cR = cM + 3
		a4 = a2
		goto D
	}
	g = a2
	goto d
h:
	cK = Fn640(m, l0, b, l2, l3, l4)
	a = m.M
	if cK != 2 {
		goto ah
	}
	a1 = b
ai:
	my = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+2)))
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+1)))
	cL = my + (a1 + mz<<8)
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(cL))))
	if mA == 120 {
		a1 = cL
		goto ai
	}
	b = cL + 3
	goto b
ad:
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	cG = mh + (b + mi<<8)
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(cG))))
	if mj == 120 {
		goto aj
	}
	gz = cG
ak:
	d = gz + 3
e:
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch gA - 118 {
	case 0:
		goto al
	case 1:
		goto am
	case 2, 3, 4, 5, 6, 7, 8, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50:
		goto an
	case 9, 10, 11, 12, 13, 14:
		goto ao
	case 51, 52:
		goto p
	default:
	}
	if uint32(gA-4) < 2 {
		goto p
	}
an:
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch mn - 6 {
	case 0, 1, 2, 3, 4, 5, 11, 13, 15, 23, 24, 29, 30, 35, 37, 42, 43, 48, 50:
		b = d
		goto b
	default:
		goto h
	case 10:
		goto ap
	}
aa:
	mg = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	b = b + mg
	goto b
ab:
	me = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	b = me + (b + mf<<8)
	goto b
ae:
	aY = b
aq:
	mb = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+2)))
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+1)))
	cF = mb + (aY + mc<<8)
	md = int32(*(*uint8)(unsafe.Add(a, uint32(cF))))
	if md == 120 {
		aY = cF
		goto aq
	}
	b = cF + 3
	goto b
af:
	cD = 1
	gx = b + cD
	gy = Fn640(m, l0, gx, l2, l3, l4)
	a = m.M
	if uint32(cD) < uint32(gy-cD) {
		g = gy
		goto d
	}
	aX = gx
ar:
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+2)))
	l9 = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+1)))
	cE = l8 + (aX + l9<<8)
	ma = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	if ma == 120 {
		aX = cE
		goto ar
	}
	b = cE + 3
	goto b
ag:
	aW = b + 1
as:
	l5 = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+2)))
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+1)))
	cC = l5 + (aW + l6<<8)
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(cC))))
	if l7 == 120 {
		aW = cC
		goto as
	}
	b = cC + 3
	goto b
Q:
	lZ = Fn642(m, l0, b+1, 0, l2, l3)
	a = m.M
	b = lZ
	goto b
T:
	gw = 1
	lY = Fn642(m, l0, b+gw, gw, l2, l3)
	a = m.M
	b = lY
	goto b
R:
	lX = Fn642(m, l0, b+3, 0, l2, l3)
	a = m.M
	b = lX
	goto b
U:
	lW = Fn642(m, l0, b+3, 1, l2, l3)
	a = m.M
	b = lW
	goto b
a:
	a2 = a4
	goto g
l:
	lV = Fn642(m, l0, gv+1, 0, l2, l3)
	a = m.M
	goto a
S:
	gv = b + 2
	goto l
m:
	gu = 1
	lU = Fn642(m, l0, gt+gu, gu, l2, l3)
	a = m.M
	goto a
V:
	gt = b + 2
	goto m
O:
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	lL = lK | 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+21)) = uint8(lL)
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	lN = lM | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(lN)
	if l2 != 0 {
		goto at
	}
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	lT = lS | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(lT)
	goto a
N:
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	lD = lC | 60
	*(*uint8)(unsafe.Add(a, uint32(l0)+21)) = uint8(lD)
	if l2 != 0 {
		goto au
	}
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	lJ = lI | 32
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(lJ)
	goto a
G:
	lv = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	W = y
	aV = lv + 577
	gk = f
av:
	gl = 1
	gm = W - gl
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(gm))))
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(aV-gl))))
	gn = -1
	ly = lw | (lx ^ gn)
	*(*uint8)(unsafe.Add(a, uint32(gm))) = uint8(ly)
	lz = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	lB = lz | (lA ^ gn)
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(lB)
	cB = 2
	gp = gk - cB
	if gp != 0 {
		W = W + cB
		aV = aV + cB
		gk = gp
		goto av
	}
	if l2 == 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0+44))) = -1
	goto a
H:
	k6 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aP = 0
aw:
	aQ = l0 + aP
	fX = aQ + 20
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(fX))))
	aR = aP + k6
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(aR+576))))
	k9 = k7 | k8
	*(*uint8)(unsafe.Add(a, uint32(fX))) = uint8(k9)
	fY = aQ + 21
	la = int32(*(*uint8)(unsafe.Add(a, uint32(fY))))
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(aR+577))))
	lc = la | lb
	*(*uint8)(unsafe.Add(a, uint32(fY))) = uint8(lc)
	fZ = aQ + 22
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(fZ))))
	le = int32(*(*uint8)(unsafe.Add(a, uint32(aR+578))))
	lf = ld | le
	*(*uint8)(unsafe.Add(a, uint32(fZ))) = uint8(lf)
	f0 = aQ + 23
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(f0))))
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(aR+579))))
	li = lg | lh
	*(*uint8)(unsafe.Add(a, uint32(f0))) = uint8(li)
	f1 = aP + 4
	if f != f1 {
		aP = f1
		goto aw
	}
	if l2 == 0 {
		goto a
	}
	v = 128
ax:
	lj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(lj+int32(uint32(v)>>3))+512)))
	if int32(uint32(lk)>>(uint(v&7)%32))&1 != 0 {
		goto ay
	}
az:
	gj = v + 1
	if gj != 256 {
		v = gj
		goto ax
	}
	goto a
I:
	kZ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	V = y
	aO = kZ + 513
	fS = f
aA:
	fT = 1
	fU = V - fT
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(fU))))
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(aO-fT))))
	fV = -1
	k2 = k0 | (k1 ^ fV)
	*(*uint8)(unsafe.Add(a, uint32(fU))) = uint8(k2)
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	k5 = k3 | (k4 ^ fV)
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(k5)
	cp = 2
	fW = fS - cp
	if fW != 0 {
		V = V + cp
		aO = aO + cp
		fS = fW
		goto aA
	}
	if l2 == 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0+44))) = -1
	goto a
J:
	kA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aI = 0
aB:
	aJ = l0 + aI
	fv = aJ + 20
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(fv))))
	aK = aI + kA
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(aK+512))))
	kD = kB | kC
	*(*uint8)(unsafe.Add(a, uint32(fv))) = uint8(kD)
	fw = aJ + 21
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(fw))))
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(aK+513))))
	kG = kE | kF
	*(*uint8)(unsafe.Add(a, uint32(fw))) = uint8(kG)
	fx = aJ + 22
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(fx))))
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(aK+514))))
	kJ = kH | kI
	*(*uint8)(unsafe.Add(a, uint32(fx))) = uint8(kJ)
	fy = aJ + 23
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(fy))))
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(aK+515))))
	kM = kK | kL
	*(*uint8)(unsafe.Add(a, uint32(fy))) = uint8(kM)
	fz = aI + 4
	if f != fz {
		aI = fz
		goto aB
	}
	if l2 == 0 {
		goto a
	}
	u = 128
aC:
	kN = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(kN+int32(uint32(u)>>3))+512)))
	if int32(uint32(kO)>>(uint(u&7)%32))&1 != 0 {
		goto aD
	}
aE:
	fR = u + 1
	if fR != 256 {
		u = fR
		goto aC
	}
	goto a
K:
	kt = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	U = y
	aH = kt + 673
	fq = f
aF:
	fr = 1
	fs = U - fr
	ku = int32(*(*uint8)(unsafe.Add(a, uint32(fs))))
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(aH-fr))))
	ft = -1
	kw = ku | (kv ^ ft)
	*(*uint8)(unsafe.Add(a, uint32(fs))) = uint8(kw)
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	kz = kx | (ky ^ ft)
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(kz)
	cd = 2
	fu = fq - cd
	if fu != 0 {
		U = U + cd
		aH = aH + cd
		fq = fu
		goto aF
	}
	if l2 == 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0+44))) = -1
	goto a
L:
	j4 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aB = 0
aG:
	aC = l0 + aB
	e3 = aC + 20
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(e3))))
	aD = aB + j4
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(aD+672))))
	j7 = j5 | j6
	*(*uint8)(unsafe.Add(a, uint32(e3))) = uint8(j7)
	e4 = aC + 21
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(e4))))
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(aD+673))))
	ka = j8 | j9
	*(*uint8)(unsafe.Add(a, uint32(e4))) = uint8(ka)
	e5 = aC + 22
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(e5))))
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(aD+674))))
	kd = kb | kc
	*(*uint8)(unsafe.Add(a, uint32(e5))) = uint8(kd)
	e6 = aC + 23
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(e6))))
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(aD+675))))
	kg = ke | kf
	*(*uint8)(unsafe.Add(a, uint32(e6))) = uint8(kg)
	e7 = aB + 4
	if f != e7 {
		aB = e7
		goto aG
	}
	if l2 == 0 {
		goto a
	}
	t = 128
aH:
	kh = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(kh+int32(uint32(t)>>3))+512)))
	if int32(uint32(ki)>>(uint(t&7)%32))&1 != 0 {
		goto aI
	}
aJ:
	fp = t + 1
	if fp != 256 {
		t = fp
		goto aH
	}
	goto a
W:
	b = b + 1
	goto b
Y:
	b = b + 3
	goto b
n:
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(br)+1)))
	switch ic - 6 {
	case 0:
		goto aK
	case 1:
		goto aL
	case 2:
		goto aM
	case 3:
		goto aN
	case 4:
		goto aO
	case 5:
		goto aP
	default:
		g = 0
		goto d
	case 11, 15:
		goto aQ
	case 13:
		goto aR
	}
X:
	br = b + 2
	goto n
aS:
	b = x + 1
	goto b
aT:
	g = 3
	goto d
i:
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	dA = h9 - 98
	if 11 < uint32(dA) {
		goto a
	}
	dB = int32(1) << (uint(dA) % 32)
	if dB&1331 != 0 {
		goto aS
	}
	if dB&2240 == 0 {
		goto a
	}
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(x)+2)))
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	dC = ia | ib
	if dC != 0 {
		goto aU
	}
	dD = 5
aV:
	if dC == 0 {
		b = x + dD
		goto b
	}
	goto a
q:
	if l2 == 0 {
		goto aW
	}
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	hm = hk | hl
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(hm)
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	hp = hn | ho
	*(*uint8)(unsafe.Add(a, uint32(l0)+21)) = uint8(hp)
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	hs = hq | hr
	*(*uint8)(unsafe.Add(a, uint32(l0)+22)) = uint8(hs)
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+23)))
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	hv = ht | hu
	*(*uint8)(unsafe.Add(a, uint32(l0)+23)) = uint8(hv)
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	hy = hw | hx
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(hy)
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	hB = hz | hA
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(hB)
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	hE = hC | hD
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(hE)
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	hH = hF | hG
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(hH)
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	hK = hI | hJ
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(hK)
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+29)))
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	hN = hL | hM
	*(*uint8)(unsafe.Add(a, uint32(l0)+29)) = uint8(hN)
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+30)))
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	hQ = hO | hP
	*(*uint8)(unsafe.Add(a, uint32(l0)+30)) = uint8(hQ)
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+31)))
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	hT = hR | hS
	*(*uint8)(unsafe.Add(a, uint32(l0)+31)) = uint8(hT)
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	hW = hU | hV
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(hW)
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+33)))
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	hZ = hX | hY
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(hZ)
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+34)))
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	h2 = h0 | h1
	*(*uint8)(unsafe.Add(a, uint32(l0)+34)) = uint8(h2)
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+35)))
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	h5 = h3 | h4
	*(*uint8)(unsafe.Add(a, uint32(l0)+35)) = uint8(h5)
	C = 128
aX:
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(C)>>3)))))
	if int32(uint32(h6)>>(uint(C&7)%32))&1 != 0 {
		goto aY
	}
	bq = C
aZ:
	if uint32(bq) < 255 {
		C = bq + 1
		goto aX
	}
	x = bp
	goto i
o:
	c = b + 1
	bp = b + 33
	goto q
r:
	if bn != 0 {
		c = bn
		bp = bo
		goto q
	}
	x = bo
	goto i
f:
	if l2 != 0 {
		goto a0
	}
	dt = cS
a1:
	if dt&255 != 112 {
		goto o
	}
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	bn = bm
	bo = g6 + (b + g7<<8)
	goto r
Z:
	dc = 0
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if Q&4 != 0 {
		g = dc
		goto d
	}
	if Q&3 == 1 {
		g = dc
		goto d
	}
	dd = b + 4
	bi = dd & (Q << 30 >> 31)
	if l2 == 0 {
		bm = bi
		goto f
	}
	if Q&1 != 0 {
		bm = bi
		goto f
	}
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	B = dd + Q&2<<4
j:
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	switch gW {
	case 0:
		bn = bi
		bo = gU + (b + gV<<8)
		goto r
	case 1:
		goto a2
	case 2:
		goto a3
	default:
		goto aT
	}
E:
	g = 0
	goto d
ac:
	g = 2
	goto d
M:
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if gF != 10 {
		goto a4
	}
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	cT = gG << 2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[1])))
	if cU == -1 {
		goto a
	}
	w = cU
	a5 = cT + 9776516
a5:
	if l2 != 0 {
		goto a6
	}
	if uint32(w) < 256 {
		bh = w
		goto s
	}
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+51)))
	gR = gQ | 128
	*(*uint8)(unsafe.Add(a, uint32(l0)+51)) = uint8(gR)
a7:
	db = *(*int32)(unsafe.Add(a, uint32(a5)))
	if db != -1 {
		w = db
		a5 = a5 + 4
		goto a5
	}
	goto a
P:
	gE = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	b = b + gE
	goto b
a4:
	g = 0
	goto d
s:
	da = p + int32(uint32(bh)>>3)
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(da))))
	gT = int32(int64(gS) | int64(int32(1)<<(uint(bh&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(da))) = uint8(gT)
	goto a7
a6:
	Y = e + 10
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[3]))
	if a7 <= a6 {
		bf = w
		bg = a6
		goto t
	}
	a8 = a6
	a9 = 9769648
a8:
	gH = *(*int32)(unsafe.Add(a, uint32(a9)))
	if w <= gH {
		h = a8
		goto a9
	}
	cV = a8 + 1
	if a7 != cV {
		a8 = cV
		a9 = a9 + 4
		goto a8
	}
	h = a7
a9:
	cW = Y + h
	if h <= 0 {
		c7 = w
		c8 = h
		c9 = cW
		goto ba
	}
	cX = h & 3
	if cX == 0 {
		goto bb
	}
	ba = w
	bb = h
	cY = cX
bc:
	gI = ba&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(Y+bb))) = uint8(gI)
	cZ = 1
	bc = bb - cZ
	c0 = int32(uint32(ba) >> 6)
	c1 = cY - cZ
	if c1 != 0 {
		ba = c0
		bb = bc
		cY = c1
		goto bc
	}
	bd = c0
	c2 = bc
	c3 = Y + bc
bd:
	if uint32(h) < 4 {
		bf = bd
		bg = h
		goto t
	}
	z = bd
	c4 = c2 + 4
	A = c3
be:
	Z = 63
	aa = 128
	gJ = z&Z | aa
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(gJ)
	gK = int32(uint32(z)>>6)&Z | aa
	*(*uint8)(unsafe.Add(a, uint32(A-1))) = uint8(gK)
	gL = int32(uint32(z)>>12)&Z | aa
	*(*uint8)(unsafe.Add(a, uint32(A-2))) = uint8(gL)
	gM = int32(uint32(z)>>18)&Z | aa
	*(*uint8)(unsafe.Add(a, uint32(A-3))) = uint8(gM)
	be = 4
	c5 = int32(uint32(z) >> 24)
	c6 = c4 - be
	if be < c6 {
		z = c5
		c4 = c6
		A = A - be
		goto be
	}
	bf = c5
	bg = h
t:
	c7 = bf
	c8 = bg
	c9 = Y
ba:
	gN = *(*int32)(unsafe.Add(a, uint32(c8<<2)+uint32(_consts[4])))
	gO = gN | c7
	*(*uint8)(unsafe.Add(a, uint32(c9))) = uint8(gO)
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	bh = gP
	goto s
bb:
	bd = w
	c2 = h
	c3 = cW
	goto bd
a3:
	di = B + 1
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(di))))
	dk = di
bf:
	bk = dk + 1
	bl = int32(*(*int8)(unsafe.Add(a, uint32(bk))))
	if bl < -64 {
		dk = bk
		goto bf
	}
	dl = bk
bg:
	ab = dl + 1
	g0 = int32(*(*int8)(unsafe.Add(a, uint32(ab))))
	if g0 < -64 {
		dl = ab
		goto bg
	}
	dm = 255
	if uint32(bl&dm) < uint32(dj&dm) {
		B = ab
		goto j
	}
	ac = dj
bh:
	dn = p + int32(uint32(ac&248)>>3)
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(dn))))
	do = 1
	g2 = int32(int64(g1) | int64(do<<(uint(ac&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(dn))) = uint8(g2)
	dp = ac + do
	dq = 255
	if uint32(dp&dq) <= uint32(bl&dq) {
		ac = dp
		goto bh
	}
	B = ab
	goto j
a2:
	de = B + 1
	df = int32(*(*uint8)(unsafe.Add(a, uint32(de))))
	dg = de
bi:
	bj = dg + 1
	gX = int32(*(*int8)(unsafe.Add(a, uint32(bj))))
	if gX < -64 {
		dg = bj
		goto bi
	}
	dh = p + int32(uint32(df&248)>>3)
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(dh))))
	gZ = int32(int64(gY) | int64(int32(1)<<(uint(df&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(dh))) = uint8(gZ)
	B = bj
	goto j
a0:
	dr = -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = dr
	*(*int32)(unsafe.Add(a, uint32(cQ)+3)) = dr
	ds = l0 + 44
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(ds))))
	g4 = g3 | 240
	*(*uint8)(unsafe.Add(a, uint32(ds))) = uint8(g4)
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	dt = g5
	goto a1
aW:
	ad = -32
bj:
	ae = l0 + ad
	du = ae + 52
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(du))))
	af = ad + c
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(af+32))))
	ha = g8 | g9
	*(*uint8)(unsafe.Add(a, uint32(du))) = uint8(ha)
	dv = ae + 53
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(dv))))
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(af+33))))
	hd = hb | hc
	*(*uint8)(unsafe.Add(a, uint32(dv))) = uint8(hd)
	dw = ae + 54
	he = int32(*(*uint8)(unsafe.Add(a, uint32(dw))))
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(af+34))))
	hg = he | hf
	*(*uint8)(unsafe.Add(a, uint32(dw))) = uint8(hg)
	dx = ae + 55
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(dx))))
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(af+35))))
	hj = hh | hi
	*(*uint8)(unsafe.Add(a, uint32(dx))) = uint8(hj)
	dy = ad + 4
	if dy != 0 {
		ad = dy
		goto bj
	}
	x = bp
	goto i
aY:
	dz = l0 + 44
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(dz))))
	h8 = int32(int64(h7) | int64(int32(1)<<(uint(int32(uint32(C)>>6))%32)))
	*(*uint8)(unsafe.Add(a, uint32(dz))) = uint8(h8)
	bq = C | 63
	goto aZ
aU:
	dD = 0
	goto aV
c:
	b = br + 2
	goto b
aP:
	jF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	av = 0
bk:
	aw = l0 + av
	eG = aw + 20
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(eG))))
	ax = av + jF
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(ax+672))))
	jI = jG | jH
	*(*uint8)(unsafe.Add(a, uint32(eG))) = uint8(jI)
	eH = aw + 21
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(eH))))
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(ax+673))))
	jL = jJ | jK
	*(*uint8)(unsafe.Add(a, uint32(eH))) = uint8(jL)
	eI = aw + 22
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(eI))))
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(ax+674))))
	jO = jM | jN
	*(*uint8)(unsafe.Add(a, uint32(eI))) = uint8(jO)
	eJ = aw + 23
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(eJ))))
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(ax+675))))
	jR = jP | jQ
	*(*uint8)(unsafe.Add(a, uint32(eJ))) = uint8(jR)
	eK = av + 4
	if f != eK {
		av = eK
		goto bk
	}
	if l2 == 0 {
		goto c
	}
	s = 128
bl:
	jS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(jS+int32(uint32(s)>>3))+512)))
	if int32(uint32(jT)>>(uint(s&7)%32))&1 != 0 {
		goto bm
	}
bn:
	e2 = s + 1
	if e2 != 256 {
		s = e2
		goto bl
	}
	goto c
aO:
	jy = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	T = y
	au = jy + 673
	eB = f
bo:
	eC = 1
	eD = T - eC
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(eD))))
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(au-eC))))
	eE = -1
	jB = jz | (jA ^ eE)
	*(*uint8)(unsafe.Add(a, uint32(eD))) = uint8(jB)
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	jE = jC | (jD ^ eE)
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(jE)
	bQ = 2
	eF = eB - bQ
	if eF != 0 {
		T = T + bQ
		au = au + bQ
		eB = eF
		goto bo
	}
	if l2 == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l0+44))) = -1
	goto c
aN:
	i9 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ao = 0
bp:
	ap = l0 + ao
	ee = ap + 20
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(ee))))
	aq = ao + i9
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(aq+512))))
	jc = ja | jb
	*(*uint8)(unsafe.Add(a, uint32(ee))) = uint8(jc)
	ef = ap + 21
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(ef))))
	je = int32(*(*uint8)(unsafe.Add(a, uint32(aq+513))))
	jf = jd | je
	*(*uint8)(unsafe.Add(a, uint32(ef))) = uint8(jf)
	eg = ap + 22
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(eg))))
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(aq+514))))
	ji = jg | jh
	*(*uint8)(unsafe.Add(a, uint32(eg))) = uint8(ji)
	eh = ap + 23
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(eh))))
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(aq+515))))
	jl = jj | jk
	*(*uint8)(unsafe.Add(a, uint32(eh))) = uint8(jl)
	ei = ao + 4
	if f != ei {
		ao = ei
		goto bp
	}
	if l2 == 0 {
		goto c
	}
	r = 128
bq:
	jm = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(jm+int32(uint32(r)>>3))+512)))
	if int32(uint32(jn)>>(uint(r&7)%32))&1 != 0 {
		goto br
	}
bs:
	eA = r + 1
	if eA != 256 {
		r = eA
		goto bq
	}
	goto c
aM:
	i2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	S = y
	an = i2 + 513
	d9 = f
bt:
	ea = 1
	eb = S - ea
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(eb))))
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(an-ea))))
	ec = -1
	i5 = i3 | (i4 ^ ec)
	*(*uint8)(unsafe.Add(a, uint32(eb))) = uint8(i5)
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	i8 = i6 | (i7 ^ ec)
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(i8)
	bE = 2
	ed = d9 - bE
	if ed != 0 {
		S = S + bE
		an = an + bE
		d9 = ed
		goto bt
	}
	if l2 == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l0+44))) = -1
	goto c
aL:
	iD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ah = 0
bu:
	ai = l0 + ah
	dM = ai + 20
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(dM))))
	aj = ah + iD
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(aj+576))))
	iG = iE | iF
	*(*uint8)(unsafe.Add(a, uint32(dM))) = uint8(iG)
	dN = ai + 21
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(dN))))
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(aj+577))))
	iJ = iH | iI
	*(*uint8)(unsafe.Add(a, uint32(dN))) = uint8(iJ)
	dO = ai + 22
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(dO))))
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(aj+578))))
	iM = iK | iL
	*(*uint8)(unsafe.Add(a, uint32(dO))) = uint8(iM)
	dP = ai + 23
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(dP))))
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(aj+579))))
	iP = iN | iO
	*(*uint8)(unsafe.Add(a, uint32(dP))) = uint8(iP)
	dQ = ah + 4
	if f != dQ {
		ah = dQ
		goto bu
	}
	if l2 == 0 {
		goto c
	}
	q = 128
bv:
	iQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(iQ+int32(uint32(q)>>3))+512)))
	if int32(uint32(iR)>>(uint(q&7)%32))&1 != 0 {
		goto bw
	}
bx:
	d8 = q + 1
	if d8 != 256 {
		q = d8
		goto bv
	}
	goto c
aK:
	iw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	R = y
	ag = iw + 577
	dH = f
by:
	dI = 1
	dJ = R - dI
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(dJ))))
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(ag-dI))))
	dK = -1
	iz = ix | (iy ^ dK)
	*(*uint8)(unsafe.Add(a, uint32(dJ))) = uint8(iz)
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	iC = iA | (iB ^ dK)
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(iC)
	bs = 2
	dL = dH - bs
	if dL != 0 {
		R = R + bs
		ag = ag + bs
		dH = dL
		goto by
	}
	if l2 == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l0+44))) = -1
	goto c
aQ:
	io = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	ip = io | 60
	*(*uint8)(unsafe.Add(a, uint32(l0)+21)) = uint8(ip)
	if l2 != 0 {
		goto bz
	}
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	iv = iu | 32
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(iv)
	goto c
aR:
	id = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	ie = id | 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+21)) = uint8(ie)
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	ih = ig | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(ih)
	if l2 == 0 {
		im = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
		in = im | 1
		*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(in)
		goto c
	}
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	ij = ii | 14
	*(*uint8)(unsafe.Add(a, uint32(l0)+48)) = uint8(ij)
	dE = l0 + 44
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(dE))))
	il = ik | 4
	*(*uint8)(unsafe.Add(a, uint32(dE))) = uint8(il)
	goto c
bz:
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	dF = 4
	ir = iq | dF
	*(*uint8)(unsafe.Add(a, uint32(l0)+48)) = uint8(ir)
	dG = l0 + 44
	is = int32(*(*uint8)(unsafe.Add(a, uint32(dG))))
	it = is | dF
	*(*uint8)(unsafe.Add(a, uint32(dG))) = uint8(it)
	goto c
bw:
	ak = e + 10
	bt = 0
	bu = *(*int32)(unsafe.Add(a, _consts[3]))
	if bu <= bt {
		bC = q
		bD = bt
		goto u
	}
	bv = bt
	bw = 9769648
bA:
	iS = *(*int32)(unsafe.Add(a, uint32(bw)))
	if q <= iS {
		i = bv
		goto bB
	}
	dR = bv + 1
	if bu != dR {
		bv = dR
		bw = bw + 4
		goto bA
	}
	i = bu
bB:
	dS = ak + i
	if i <= 0 {
		d3 = q
		d4 = i
		d5 = dS
		goto bC
	}
	dT = i & 3
	if dT == 0 {
		goto bD
	}
	bx = q
	by = i
	dU = dT
bE:
	iT = bx&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(ak+by))) = uint8(iT)
	dV = 1
	bz = by - dV
	dW = int32(uint32(bx) >> 6)
	dX = dU - dV
	if dX != 0 {
		bx = dW
		by = bz
		dU = dX
		goto bE
	}
	bA = dW
	dY = bz
	dZ = ak + bz
bF:
	if uint32(i) < 4 {
		bC = bA
		bD = i
		goto u
	}
	D = bA
	d0 = dY + 4
	E = dZ
bG:
	al = 63
	am = 128
	iU = D&al | am
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(iU)
	iV = int32(uint32(D)>>6)&al | am
	*(*uint8)(unsafe.Add(a, uint32(E-1))) = uint8(iV)
	iW = int32(uint32(D)>>12)&al | am
	*(*uint8)(unsafe.Add(a, uint32(E-2))) = uint8(iW)
	iX = int32(uint32(D)>>18)&al | am
	*(*uint8)(unsafe.Add(a, uint32(E-3))) = uint8(iX)
	bB = 4
	d1 = int32(uint32(D) >> 24)
	d2 = d0 - bB
	if bB < d2 {
		D = d1
		d0 = d2
		E = E - bB
		goto bG
	}
	bC = d1
	bD = i
u:
	d3 = bC
	d4 = bD
	d5 = ak
bC:
	iY = *(*int32)(unsafe.Add(a, uint32(d4<<2)+uint32(_consts[4])))
	iZ = iY | d3
	*(*uint8)(unsafe.Add(a, uint32(d5))) = uint8(iZ)
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	d7 = p + int32(uint32(d6)>>3)
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(d7))))
	i1 = int32(int64(i0) | int64(int32(1)<<(uint(d6&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(d7))) = uint8(i1)
	goto bx
bD:
	bA = q
	dY = i
	dZ = dS
	goto bF
br:
	ar = e + 10
	bF = 0
	bG = *(*int32)(unsafe.Add(a, _consts[3]))
	if bG <= bF {
		bO = r
		bP = bF
		goto v
	}
	bH = bF
	bI = 9769648
bH:
	jo = *(*int32)(unsafe.Add(a, uint32(bI)))
	if r <= jo {
		j = bH
		goto bI
	}
	ej = bH + 1
	if bG != ej {
		bH = ej
		bI = bI + 4
		goto bH
	}
	j = bG
bI:
	ek = ar + j
	if j <= 0 {
		ev = r
		ew = j
		ex = ek
		goto bJ
	}
	el = j & 3
	if el == 0 {
		goto bK
	}
	bJ = r
	bK = j
	em = el
bL:
	jp = bJ&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(ar+bK))) = uint8(jp)
	en = 1
	bL = bK - en
	eo = int32(uint32(bJ) >> 6)
	ep = em - en
	if ep != 0 {
		bJ = eo
		bK = bL
		em = ep
		goto bL
	}
	bM = eo
	eq = bL
	er = ar + bL
bM:
	if uint32(j) < 4 {
		bO = bM
		bP = j
		goto v
	}
	F = bM
	es = eq + 4
	G = er
bN:
	as = 63
	at = 128
	jq = F&as | at
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(jq)
	jr = int32(uint32(F)>>6)&as | at
	*(*uint8)(unsafe.Add(a, uint32(G-1))) = uint8(jr)
	js = int32(uint32(F)>>12)&as | at
	*(*uint8)(unsafe.Add(a, uint32(G-2))) = uint8(js)
	jt = int32(uint32(F)>>18)&as | at
	*(*uint8)(unsafe.Add(a, uint32(G-3))) = uint8(jt)
	bN = 4
	et = int32(uint32(F) >> 24)
	eu = es - bN
	if bN < eu {
		F = et
		es = eu
		G = G - bN
		goto bN
	}
	bO = et
	bP = j
v:
	ev = bO
	ew = bP
	ex = ar
bJ:
	ju = *(*int32)(unsafe.Add(a, uint32(ew<<2)+uint32(_consts[4])))
	jv = ju | ev
	*(*uint8)(unsafe.Add(a, uint32(ex))) = uint8(jv)
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	ez = p + int32(uint32(ey)>>3)
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(ez))))
	jx = int32(int64(jw) | int64(int32(1)<<(uint(ey&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(ez))) = uint8(jx)
	goto bs
bK:
	bM = r
	eq = j
	er = ek
	goto bM
bm:
	ay = e + 10
	bR = 0
	bS = *(*int32)(unsafe.Add(a, _consts[3]))
	if bS <= bR {
		b0 = s
		b1 = bR
		goto w
	}
	bT = bR
	bU = 9769648
bO:
	jU = *(*int32)(unsafe.Add(a, uint32(bU)))
	if s <= jU {
		k = bT
		goto bP
	}
	eL = bT + 1
	if bS != eL {
		bT = eL
		bU = bU + 4
		goto bO
	}
	k = bS
bP:
	eM = ay + k
	if k <= 0 {
		eX = s
		eY = k
		eZ = eM
		goto bQ
	}
	eN = k & 3
	if eN == 0 {
		goto bR
	}
	bV = s
	bW = k
	eO = eN
bS:
	jV = bV&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(ay+bW))) = uint8(jV)
	eP = 1
	bX = bW - eP
	eQ = int32(uint32(bV) >> 6)
	eR = eO - eP
	if eR != 0 {
		bV = eQ
		bW = bX
		eO = eR
		goto bS
	}
	bY = eQ
	eS = bX
	eT = ay + bX
bT:
	if uint32(k) < 4 {
		b0 = bY
		b1 = k
		goto w
	}
	H = bY
	eU = eS + 4
	I = eT
bU:
	az = 63
	aA = 128
	jW = H&az | aA
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(jW)
	jX = int32(uint32(H)>>6)&az | aA
	*(*uint8)(unsafe.Add(a, uint32(I-1))) = uint8(jX)
	jY = int32(uint32(H)>>12)&az | aA
	*(*uint8)(unsafe.Add(a, uint32(I-2))) = uint8(jY)
	jZ = int32(uint32(H)>>18)&az | aA
	*(*uint8)(unsafe.Add(a, uint32(I-3))) = uint8(jZ)
	bZ = 4
	eV = int32(uint32(H) >> 24)
	eW = eU - bZ
	if bZ < eW {
		H = eV
		eU = eW
		I = I - bZ
		goto bU
	}
	b0 = eV
	b1 = k
w:
	eX = b0
	eY = b1
	eZ = ay
bQ:
	j0 = *(*int32)(unsafe.Add(a, uint32(eY<<2)+uint32(_consts[4])))
	j1 = j0 | eX
	*(*uint8)(unsafe.Add(a, uint32(eZ))) = uint8(j1)
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	e1 = p + int32(uint32(e0)>>3)
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(e1))))
	j3 = int32(int64(j2) | int64(int32(1)<<(uint(e0&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(e1))) = uint8(j3)
	goto bn
bR:
	bY = s
	eS = k
	eT = eM
	goto bT
aI:
	aE = e + 10
	b2 = 0
	b3 = *(*int32)(unsafe.Add(a, _consts[3]))
	if b3 <= b2 {
		cb = t
		cc = b2
		goto x
	}
	b4 = b2
	b5 = 9769648
bV:
	kj = *(*int32)(unsafe.Add(a, uint32(b5)))
	if t <= kj {
		l = b4
		goto bW
	}
	e8 = b4 + 1
	if b3 != e8 {
		b4 = e8
		b5 = b5 + 4
		goto bV
	}
	l = b3
bW:
	e9 = aE + l
	if l <= 0 {
		fk = t
		fl = l
		fm = e9
		goto bX
	}
	fa = l & 3
	if fa == 0 {
		goto bY
	}
	b6 = t
	b7 = l
	fb = fa
bZ:
	kk = b6&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(aE+b7))) = uint8(kk)
	fc = 1
	b8 = b7 - fc
	fd = int32(uint32(b6) >> 6)
	fe = fb - fc
	if fe != 0 {
		b6 = fd
		b7 = b8
		fb = fe
		goto bZ
	}
	b9 = fd
	ff = b8
	fg = aE + b8
b0:
	if uint32(l) < 4 {
		cb = b9
		cc = l
		goto x
	}
	J = b9
	fh = ff + 4
	K = fg
b1:
	aF = 63
	aG = 128
	kl = J&aF | aG
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(kl)
	km = int32(uint32(J)>>6)&aF | aG
	*(*uint8)(unsafe.Add(a, uint32(K-1))) = uint8(km)
	kn = int32(uint32(J)>>12)&aF | aG
	*(*uint8)(unsafe.Add(a, uint32(K-2))) = uint8(kn)
	ko = int32(uint32(J)>>18)&aF | aG
	*(*uint8)(unsafe.Add(a, uint32(K-3))) = uint8(ko)
	ca = 4
	fi = int32(uint32(J) >> 24)
	fj = fh - ca
	if ca < fj {
		J = fi
		fh = fj
		K = K - ca
		goto b1
	}
	cb = fi
	cc = l
x:
	fk = cb
	fl = cc
	fm = aE
bX:
	kp = *(*int32)(unsafe.Add(a, uint32(fl<<2)+uint32(_consts[4])))
	kq = kp | fk
	*(*uint8)(unsafe.Add(a, uint32(fm))) = uint8(kq)
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	fo = p + int32(uint32(fn)>>3)
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(fo))))
	ks = int32(int64(kr) | int64(int32(1)<<(uint(fn&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(fo))) = uint8(ks)
	goto aJ
bY:
	b9 = t
	ff = l
	fg = e9
	goto b0
aD:
	aL = e + 10
	ce = 0
	cf = *(*int32)(unsafe.Add(a, _consts[3]))
	if cf <= ce {
		cn = u
		co = ce
		goto y
	}
	cg = ce
	ch = 9769648
b2:
	kP = *(*int32)(unsafe.Add(a, uint32(ch)))
	if u <= kP {
		n = cg
		goto b3
	}
	fA = cg + 1
	if cf != fA {
		cg = fA
		ch = ch + 4
		goto b2
	}
	n = cf
b3:
	fB = aL + n
	if n <= 0 {
		fM = u
		fN = n
		fO = fB
		goto b4
	}
	fC = n & 3
	if fC == 0 {
		goto b5
	}
	ci = u
	cj = n
	fD = fC
b6:
	kQ = ci&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(aL+cj))) = uint8(kQ)
	fE = 1
	ck = cj - fE
	fF = int32(uint32(ci) >> 6)
	fG = fD - fE
	if fG != 0 {
		ci = fF
		cj = ck
		fD = fG
		goto b6
	}
	cl = fF
	fH = ck
	fI = aL + ck
b7:
	if uint32(n) < 4 {
		cn = cl
		co = n
		goto y
	}
	L = cl
	fJ = fH + 4
	N = fI
b8:
	aM = 63
	aN = 128
	kR = L&aM | aN
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(kR)
	kS = int32(uint32(L)>>6)&aM | aN
	*(*uint8)(unsafe.Add(a, uint32(N-1))) = uint8(kS)
	kT = int32(uint32(L)>>12)&aM | aN
	*(*uint8)(unsafe.Add(a, uint32(N-2))) = uint8(kT)
	kU = int32(uint32(L)>>18)&aM | aN
	*(*uint8)(unsafe.Add(a, uint32(N-3))) = uint8(kU)
	cm = 4
	fK = int32(uint32(L) >> 24)
	fL = fJ - cm
	if cm < fL {
		L = fK
		fJ = fL
		N = N - cm
		goto b8
	}
	cn = fK
	co = n
y:
	fM = cn
	fN = co
	fO = aL
b4:
	kV = *(*int32)(unsafe.Add(a, uint32(fN<<2)+uint32(_consts[4])))
	kW = kV | fM
	*(*uint8)(unsafe.Add(a, uint32(fO))) = uint8(kW)
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	fQ = p + int32(uint32(fP)>>3)
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(fQ))))
	kY = int32(int64(kX) | int64(int32(1)<<(uint(fP&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(fQ))) = uint8(kY)
	goto aE
b5:
	cl = u
	fH = n
	fI = fB
	goto b7
ay:
	aS = e + 10
	cq = 0
	cr = *(*int32)(unsafe.Add(a, _consts[3]))
	if cr <= cq {
		cz = v
		cA = cq
		goto z
	}
	cs = cq
	ct = 9769648
b9:
	ll = *(*int32)(unsafe.Add(a, uint32(ct)))
	if v <= ll {
		o = cs
		goto ca
	}
	f2 = cs + 1
	if cr != f2 {
		cs = f2
		ct = ct + 4
		goto b9
	}
	o = cr
ca:
	f3 = aS + o
	if o <= 0 {
		ge = v
		gf = o
		gg = f3
		goto cb
	}
	f4 = o & 3
	if f4 == 0 {
		goto cc
	}
	cu = v
	cv = o
	f5 = f4
cd:
	lm = cu&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(aS+cv))) = uint8(lm)
	f6 = 1
	cw = cv - f6
	f7 = int32(uint32(cu) >> 6)
	f8 = f5 - f6
	if f8 != 0 {
		cu = f7
		cv = cw
		f5 = f8
		goto cd
	}
	cx = f7
	f9 = cw
	ga = aS + cw
ce:
	if uint32(o) < 4 {
		cz = cx
		cA = o
		goto z
	}
	O = cx
	gb = f9 + 4
	P = ga
cf:
	aT = 63
	aU = 128
	ln = O&aT | aU
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(ln)
	lo = int32(uint32(O)>>6)&aT | aU
	*(*uint8)(unsafe.Add(a, uint32(P-1))) = uint8(lo)
	lp = int32(uint32(O)>>12)&aT | aU
	*(*uint8)(unsafe.Add(a, uint32(P-2))) = uint8(lp)
	lq = int32(uint32(O)>>18)&aT | aU
	*(*uint8)(unsafe.Add(a, uint32(P-3))) = uint8(lq)
	cy = 4
	gc = int32(uint32(O) >> 24)
	gd = gb - cy
	if cy < gd {
		O = gc
		gb = gd
		P = P - cy
		goto cf
	}
	cz = gc
	cA = o
z:
	ge = cz
	gf = cA
	gg = aS
cb:
	lr = *(*int32)(unsafe.Add(a, uint32(gf<<2)+uint32(_consts[4])))
	ls = lr | ge
	*(*uint8)(unsafe.Add(a, uint32(gg))) = uint8(ls)
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	gi = p + int32(uint32(gh)>>3)
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(gi))))
	lu = int32(int64(lt) | int64(int32(1)<<(uint(gh&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(gi))) = uint8(lu)
	goto az
cc:
	cx = v
	f9 = o
	ga = f3
	goto ce
au:
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	gq = 4
	lF = lE | gq
	*(*uint8)(unsafe.Add(a, uint32(l0)+48)) = uint8(lF)
	gr = l0 + 44
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(gr))))
	lH = lG | gq
	*(*uint8)(unsafe.Add(a, uint32(gr))) = uint8(lH)
	goto a
at:
	lO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	lP = lO | 14
	*(*uint8)(unsafe.Add(a, uint32(l0)+48)) = uint8(lP)
	gs = l0 + 44
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(gs))))
	lR = lQ | 4
	*(*uint8)(unsafe.Add(a, uint32(gs))) = uint8(lR)
	goto a
aj:
	aZ = cG
cg:
	mk = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+2)))
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+1)))
	cH = mk + (aZ + ml<<8)
	mm = int32(*(*uint8)(unsafe.Add(a, uint32(cH))))
	if mm == 120 {
		aZ = cH
		goto cg
	}
	gz = cH
	goto ak
ap:
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if mx == 10 {
		b = d
		goto b
	}
	goto h
am:
	mv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	d = mv + (d + mw<<8)
	goto e
al:
	mu = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	d = d + mu
	goto e
p:
	d = d + 1
	goto e
ao:
	mo = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	cI = mo + (d + mp<<8)
	mq = int32(*(*uint8)(unsafe.Add(a, uint32(cI))))
	if mq == 120 {
		goto ch
	}
	gB = cI
ci:
	d = gB + 3
	goto e
ch:
	a0 = cI
cj:
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+2)))
	ms = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+1)))
	cJ = mr + (a0 + ms<<8)
	mt = int32(*(*uint8)(unsafe.Add(a, uint32(cJ))))
	if mt == 120 {
		a0 = cJ
		goto cj
	}
	gB = cJ
	goto ci
ah:
	if cK == 1 {
		a2 = a4
		goto g
	}
	g = cK
	goto d
}
func Fn3667(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, gx, b, D, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ int32
	var gK, dA, n, gL, dB, b8, b9, gM, dC, ca, gN, dD, cb, cc, gO, dE int32
	var cd, gP, dF, ce, cf, gQ, dG, cg, Z, dH, dI, ch, gR, bk, gS, dJ int32
	var dK, gT, dL, gU, bl, dM, dN, gV, bm, dO, bn, bo, gW, dP, dQ, gX int32
	var dR, bp, gY, gZ, bq, br, g0, dS, dT, g1, dU, g2, bs, dV, g3, dW int32
	var ci, bt, dX, g4, dY, dZ, g5, g6, d0, aU, cj, bu, d1, d2, d3, g7 int32
	var d4, bv, g8, g9, L, N, O, P, ha, aI, hb, hc, hd, he, hf, hg int32
	var hh, hi, aJ, d5, hj, d6, d7, d8, hk, aV, h, r, s, ck, k, cl int32
	var q, t, aa, u, l, v, w, cm, c, H, f, x, g, I, d, J int32
	var i, aW, E, y, z, A, F, B, G, aX, e, C, d9, cn, aY, ea int32
	var bw, ab, ac, hl, eb, ec, ad, aK, R, co, cp, ed, ee, aL, hm, aM int32
	var aZ, ae, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, aN, hn, cB int32
	var ef, cC, eg, eh, ei, bx, ho, hp, ej, hq, ek, hr, hs, el, by, em int32
	var en, ht, hu, eo, hv, bz, af, W, ag, ah, ep, eq, er, cD, es, et int32
	var eu, ev, ew, cE, ex, ey, ez, eA, eB, eC, eD, eE, a0, hw, S, bA int32
	var eF, a1, a2, bB, a3, ai, a4, aO, aj, a5, a6, a7, a8, eG, eH, bC int32
	var bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, o, ak, Q, aP, hx, cF int32
	var al, aQ, hy, eI, eJ, eK, eL, bN, hz, hA, eM, hB, eN, hC, hD, hE int32
	var hF, eO, hG, eP, eQ, a9, hH, eR, hI, am, an, ao, ap, aq, ar, as int32
	var at, au, av, aw, ax, ay, az, aA, aB, aC, eS, eT, hJ, T, cG, bO int32
	var bP, hK, eU, eV, hL, cH, ba, eW, eX, bQ, eY, cI, hM, bb, hN, eZ int32
	var hO, cJ, hP, hQ, aR, e0, cK, e1, cL, bc, bd, cM, hR, hS, e2, e3 int32
	var e4, bR, bS, hT, hU, hV, e5, bT, cN, hW, be, hX, e6, hY, cO, hZ int32
	var h0, aD, h1, h2, cP, h3, U, bU, h4, e7, h5, cQ, e8, h6, h7, bV int32
	var cR, X, h8, cS, e9, fa, h9, fb, fc, bW, fd, cT, cU, ia, fe, ff int32
	var bX, fg, ib, cV, fh, fi, fj, bf, fk, ic, id, ie, ig, ih, ii, fl int32
	var fm, bg, p, aE, ij, fn, fo, ik, il, im, in, io, fp, cW, bh, ip int32
	var iq, bY, ir, fq, is, cX, bZ, fr, it, fs, iu, b0, iv, iw, ft, ix int32
	var fu, iy, iz, iA, fv, iB, aF, iC, aS, fw, cY, iD, cZ, iE, iF, fx int32
	var iG, fy, c0, fz, fA, iH, fB, c1, c2, iI, c3, iJ, iK, fC, iL, b1 int32
	var fD, fE, fF, c4, iM, bi, c5, fG, c6, iN, c7, iO, iP, fH, iQ, fI int32
	var c8, fJ, fK, iR, fL, c9, da, iS, db, iT, iU, fM, iV, dc, fN, fO int32
	var dd, de, iW, b2, df, fP, dg, fQ, dh, iX, iY, fR, iZ, i0, b3, b4 int32
	var fS, fT, fU, i1, di, dj, i2, i3, fV, i4, fW, fX, i5, b5, V, fY int32
	var dk, i6, dl, i7, i8, fZ, i9, f0, dm, f1, f2, ja, f3, dn, do, jb int32
	var dp, jc, jd, f4, je, f5, dq, f6, b6, jf, dr, jg, ds, dt, b7, du int32
	var f7, dv, jh, dw, ji, jj, f8, jk, dx, f9, ga, gb, jl, gc, gd, ge int32
	var K, Y, jm, jn, jo, bj, jp, jq, aT, jr, gf, gg, gh, gi, js, jt int32
	var dy, gj, ju, aG, gk, jv, gl, jw, gm, jx, gn, dz, gp, jy, jz, aH int32
	var gq, jA, jB, gr, jC, jD, gs, jE, jF, gt, jG, gu, jH, gv, jI, jJ int32
	var jK, jL, gw, jM int32
	var jN, jO, jP, jQ, jR, jS, jT, jU, jV int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = hr, hx, hC, iv, iE, iJ, iO, iT, iX, i2, i7, jc, ji
	j = 0
	gx = m.G0
	b = gx - 96
	m.G0 = b
	D = *(*int32)(unsafe.Add(a, _consts[5]))
	gy = *(*int32)(unsafe.Add(a, _consts[6]))
	if D == gy {
		goto Z
	}
	gz = *(*int32)(unsafe.Add(a, _consts[7]))
	if D == gz {
		goto aa
	}
	gA = *(*int32)(unsafe.Add(a, _consts[8]))
	if D == gA {
		goto ab
	}
	gB = *(*int32)(unsafe.Add(a, _consts[9]))
	if D == gB {
		goto ac
	}
	gC = *(*int32)(unsafe.Add(a, _consts[10]))
	if D == gC {
		goto ad
	}
	gD = *(*int32)(unsafe.Add(a, _consts[11]))
	if D == gD {
		goto ae
	}
	gE = *(*int32)(unsafe.Add(a, _consts[12]))
	if D == gE {
		goto af
	}
	gF = *(*int32)(unsafe.Add(a, _consts[13]))
	if D == gF {
		goto ag
	}
	gG = *(*int32)(unsafe.Add(a, _consts[14]))
	if D == gG {
		goto ah
	}
	gH = *(*int32)(unsafe.Add(a, _consts[15]))
	if D == gH {
		goto ai
	}
	gI = *(*int32)(unsafe.Add(a, _consts[16]))
	if D == gI {
		goto aj
	}
	gJ = 22738868
	gK = *(*int32)(unsafe.Add(a, _consts[17]))
	if gK == D {
		goto ak
	}
	dA = 0
al:
	n = dA
b:
	if n == 0 {
		goto am
	}
	gL = *(*int32)(unsafe.Add(a, uint32(n)+16))
	dB = *(*int32)(unsafe.Add(a, _consts[18]))
	if dB == 0 {
		goto an
	}
	b8 = dB
	b9 = 25488420
ao:
	gM = *(*int32)(unsafe.Add(a, uint32(b8)))
	if gM == gL {
		goto ap
	}
	dC = *(*int32)(unsafe.Add(a, uint32(b9)))
	if dC != 0 {
		b8 = dC
		b9 = b9 + 4
		goto ao
	}
	ca = 0
A:
	gN = *(*int32)(unsafe.Add(a, uint32(n)+20))
	dD = *(*int32)(unsafe.Add(a, _consts[18]))
	if dD == 0 {
		goto aq
	}
	cb = dD
	cc = 25488420
ar:
	gO = *(*int32)(unsafe.Add(a, uint32(cb)))
	if gO == gN {
		goto as
	}
	dE = *(*int32)(unsafe.Add(a, uint32(cc)))
	if dE != 0 {
		cb = dE
		cc = cc + 4
		goto ar
	}
	cd = 0
B:
	gP = *(*int32)(unsafe.Add(a, uint32(n)+24))
	dF = *(*int32)(unsafe.Add(a, _consts[18]))
	if dF == 0 {
		goto at
	}
	ce = dF
	cf = 25488420
au:
	gQ = *(*int32)(unsafe.Add(a, uint32(ce)))
	if gQ == gP {
		goto av
	}
	dG = *(*int32)(unsafe.Add(a, uint32(cf)))
	if dG != 0 {
		ce = dG
		cf = cf + 4
		goto au
	}
	cg = 0
C:
	Z = ca
	dH = base.B2i32(cd == 22056576)
	dI = cg
aw:
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(ch-6) <= 4294967292 {
		goto ax
	}
	bk = l0 + 48
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if gS != 6 {
		goto ay
	}
	dL = *(*int32)(unsafe.Add(a, uint32(bk)))
	if dL != 0 {
		bl = dL
		goto D
	}
	gU = *(*int32)(unsafe.Add(a, 12))
	bm = gU
	dO = 0
az:
	bn = l0 - -64
	bo = 16
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if gW != 6 {
		goto aA
	}
	dR = *(*int32)(unsafe.Add(a, uint32(bn)))
	if dR != 0 {
		bp = dR
		goto E
	}
	bq = 0
aB:
	br = l0 + 80
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if g0 != 6 {
		goto aC
	}
	dU = *(*int32)(unsafe.Add(a, uint32(br)))
	if dU != 0 {
		bs = dU
		goto F
	}
	g2 = *(*int32)(unsafe.Add(a, 12))
	dW = 0
	ci = g2
aD:
	if ch == 3 {
		eS = j
		goto G
	}
	bt = l0 + 96
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if dX != 6 {
		goto aE
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(bt)))
	d0 = g6
aF:
	aU = d0
	cj = 0
aG:
	if ch != 5 {
		aI = j
		goto k
	}
	bu = l0 + 112
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if d1 != 6 {
		goto aH
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if d4 == 0 {
		aI = j
		goto k
	}
	bv = d4
aI:
	g8 = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	g9 = Fn28022(m, bv+16)
	a = m.M
	if g8 == g9 {
		aI = bv
		goto k
	}
	L = bu
	N = 17
	O = 5
	P = 9
c:
	Fn9530(m, P, O, 0, N, L)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
h:
	m.G0 = b + 96
	return
Z:
	n = 22738924
	goto b
aa:
	n = 22738812
	goto b
ab:
	n = 22738840
	goto b
ac:
	n = 22738952
	goto b
ad:
	n = 22738980
	goto b
ae:
	n = 22738784
	goto b
af:
	n = 22738756
	goto b
ag:
	n = 22738896
	goto b
ah:
	n = 22739064
	goto b
ai:
	n = 22739008
	goto b
aj:
	n = 22739036
	goto b
ak:
	dA = gJ
	goto al
am:
	Z = 22731904
	dH = 1
	dI = 22056576
	goto aw
an:
	ca = 0
	goto A
ap:
	ca = b8
	goto A
aq:
	cd = 0
	goto B
as:
	cd = cb
	goto B
at:
	cg = 0
	goto C
av:
	cg = ce
	goto C
o:
	bP = Fn11258(m, b+28, 8809573, 12)
	a = m.M
	if bP == 0 {
		U = Z
		goto d
	}
	hK = *(*int32)(unsafe.Add(a, uint32(bP)))
	eU = 59
	eV = Fn28014(m, hK+16, eU)
	a = m.M
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(eV))))
	if hL == eU {
		goto aJ
	}
	cH = 0
aK:
	if cH == 0 {
		U = Z
		goto d
	}
	ba = cH + 1
aL:
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	switch eW {
	case 0:
		U = Z
		goto d
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto H
	case 9:
		goto aM
	default:
	}
	if eW != 32 {
		goto H
	}
aM:
	ba = ba + 1
	goto aL
G:
	eT = 0
	Fn11260(m, b+28, eT, 1104, eT)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	T = j
	cG = 1
	bO = eS
	goto o
k:
	if aU != 0 {
		goto aN
	}
	if cj == 0 {
		eS = aI
		goto G
	}
	he = Fn7673(m, cj)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	hg = *(*int32)(unsafe.Add(a, _consts[19]))
	if hg == 0 {
		aJ = he
		goto I
	}
	goto h
ax:
	Fn9529(m, 3, 5)
	a = m.M
	gR = m.ExcPending
	if gR == 0 {
		L = j
		N = j
		O = j
		P = 1
		goto c
	}
a:
	return
D:
	dM = 16
	dN = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	gV = Fn28022(m, bl+dM)
	a = m.M
	if dN == gV {
		bm = dN
		dO = bl
		goto az
	}
	L = bk
	N = dM
	O = 1
	P = 9
	goto c
ay:
	dJ = 1
	dK = Fn9547(m, bk, dJ)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	if dK != 0 {
		bl = dK
		goto D
	}
	L = bk
	N = 16
	O = dJ
	P = 9
	goto c
E:
	gY = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	gZ = Fn28022(m, bp+16)
	a = m.M
	if gY == gZ {
		bq = bp
		goto aB
	}
	L = bn
	N = bo
	O = 2
	P = 9
	goto c
aA:
	dP = 2
	dQ = Fn9547(m, bn, dP)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	if dQ != 0 {
		bp = dQ
		goto E
	}
	L = bn
	N = bo
	O = dP
	P = 9
	goto c
F:
	dV = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	g3 = Fn28022(m, bs+16)
	a = m.M
	if dV == g3 {
		dW = bs
		ci = dV
		goto aD
	}
	L = br
	N = bo
	O = 3
	P = 9
	goto c
aC:
	dS = 3
	dT = Fn9547(m, br, dS)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	if dT != 0 {
		bs = dT
		goto F
	}
	L = br
	N = bo
	O = dS
	P = 9
	goto c
aE:
	if dX == 7 {
		goto aO
	}
	dY = 4
	dZ = Fn9547(m, bt, dY)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	if dZ != 0 {
		d0 = dZ
		goto aF
	}
	L = bt
	N = 26
	O = dY
	P = 9
	goto c
aO:
	g4 = *(*int32)(unsafe.Add(a, uint32(bt)))
	aU = 0
	cj = g4
	goto aG
aH:
	if d1 == 1 {
		aI = j
		goto k
	}
	d2 = 5
	d3 = Fn9547(m, bu, d2)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	if d3 != 0 {
		bv = d3
		goto aI
	}
	L = bu
	N = 17
	O = d2
	P = 9
	goto c
I:
	d5 = 0
	Fn11260(m, b+28, d5, 1104, d5)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	if aJ == 0 {
		goto aP
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	if d6 == 0 {
		aC = j
		goto e
	}
	d7 = 1
	d8 = 0
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+16)))
	switch hk - 9 {
	case 0, 23:
		goto aQ
	case 1:
		goto aR
	default:
	case 4:
		goto aS
	case 49:
		goto aT
	}
	aV = 3
l:
	r = aJ + 16
	ck = j
	cl = d8
	t = d6
	u = aV
	v = d8
	cm = 5
	H = j
	x = j
	I = j
	J = j
	aW = j
	y = j
	A = d7
	B = d7
	aX = j
	C = j
	cn = j
	h = r
	s = ck
	k = cl
	q = t
	aa = u
	l = v
	w = cm
	c = H
	f = x
	g = I
	d = J
	i = aW
	E = y
	z = A
	F = B
	G = aX
	e = C
	d9 = cn
i:
	switch aa {
	case 0:
		goto aU
	case 1:
		goto aV
	case 2:
		goto aW
	case 3:
		goto aX
	default:
	}
	aL = q - 1
	if aL == 0 {
		goto aY
	}
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	aM = 1
	aZ = h + aM
	ae = 0
	switch hm - 9 {
	case 0, 23:
		es = aZ
		et = s
		eu = k
		ev = aL
		ew = k
		cE = w
		ex = s
		ey = s
		ez = k
		eA = w
		eB = w
		eC = ae
		eD = aM
		eE = k
		goto J
	case 1:
		cq = aZ
		cr = aL
		cs = k
		ct = s
		cu = s
		cv = k
		cw = w
		cx = w
		cy = ae
		cz = aM
		cA = k
		goto p
	default:
		bC = aZ
		bD = aL
		bE = k
		bF = s
		bG = s
		bH = k
		bI = w
		bJ = w
		bK = ae
		bL = aM
		bM = k
	case 4:
		r = aZ
		t = aL
		u = ae
		v = k
		H = s
		x = s
		I = k
		J = w
		y = w
		A = ae
		B = aM
		C = k
		h = r
		q = t
		aa = u
		l = v
		c = H
		f = x
		g = I
		d = J
		E = y
		z = A
		F = B
		e = C
		goto i
	case 49:
		a1 = aZ
		a2 = aL
		bB = ae
		a3 = k
		ai = s
		a4 = s
		aO = k
		aj = w
		a5 = w
		a6 = ae
		a7 = aM
		a8 = k
		goto m
	}
q:
	r = bC
	t = bD
	u = 3
	v = bE
	H = bF
	x = bG
	I = bH
	J = bI
	y = bJ
	A = bK
	B = bL
	C = bM
	h = r
	q = t
	aa = u
	l = v
	c = H
	f = x
	g = I
	d = J
	E = y
	z = A
	F = B
	e = C
	goto i
aZ:
	hh = Fn7835(m, aU, 2)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	aJ = hh
	goto I
aN:
	hb = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	hc = Fn28022(m, aU+16)
	a = m.M
	if hb == hc {
		goto aZ
	}
	Fn9538(m, 4, 8540610, 0)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	goto h
aP:
	T = j
	cG = 1
	bO = aI
	goto o
e:
	T = aJ
	cG = aC
	bO = aI
	goto o
aT:
	aV = 1
	goto l
aR:
	aV = 2
	goto l
aQ:
	aV = 4
	goto l
aS:
	aV = 0
	goto l
f:
	r = am
	ck = an
	cl = ao
	t = ap
	u = 4
	v = aq
	cm = ar
	H = as
	x = at
	I = au
	J = av
	aW = aw
	y = ax
	A = ay
	B = az
	aX = aA
	C = aB
	h = r
	s = ck
	k = cl
	q = t
	aa = u
	l = v
	w = cm
	c = H
	f = x
	g = I
	d = J
	i = aW
	E = y
	z = A
	F = B
	G = aX
	e = C
	goto i
aV:
	eP = 2
	if i != 0 {
		goto a0
	}
	eQ = 0
a1:
	if eQ == 0 {
		goto a2
	}
	a9 = Fn9490(m, i&-8+24)
	a = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(a9))) = 94489280513
	eR = a9 + 16
	if i != 0 {
		goto a3
	}
a4:
	hI = 0
	*(*uint8)(unsafe.Add(a, uint32(i+eR))) = uint8(hI)
	am = h
	an = a9
	ao = i
	ap = q
	aq = l
	ar = eP
	as = c
	at = f
	au = g
	av = d
	aw = G
	ax = E
	ay = z
	az = F
	aA = G
	aB = e
	goto f
g:
	aP = 0
	if Q&-2 != 2 {
		aC = aP
		goto e
	}
	hx = base.B2i32(Q == 2)
	if Q == 2 {
		goto a5
	}
	cF = i
a6:
	if cF == 0 {
		goto K
	}
	if Q == 2 {
		goto a7
	}
	al = ak
a8:
	if al == 0 {
		goto K
	}
	aQ = Fn9490(m, al&-8+24)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aQ))) = 94489280513
	eI = aQ + 16
	if al != 0 {
		goto a9
	}
ba:
	eJ = 0
	*(*uint8)(unsafe.Add(a, uint32(al+eI))) = uint8(eJ)
	if o == eJ {
		aC = aP
		goto e
	}
	eK = o + 16
	eL = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if eL != 0 {
		goto bb
	}
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aQ
	hB = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	if hB&64 != 0 {
		goto bd
	}
	eN = 262
be:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eN
	hC = Fn11293(m, b+28, o, b+72)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
bf:
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if hE&64 != 0 {
		aC = aP
		goto e
	}
	hF = *(*int32)(unsafe.Add(a, uint32(o)))
	eO = hF - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = eO
	if eO != 0 {
		aC = aP
		goto e
	}
	Fn9443(m, o)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	aC = aP
	goto e
bg:
	am = a1
	an = ai
	ao = eG + 1
	ap = a2
	aq = a3
	ar = aj
	as = ai
	at = a4
	au = aO
	av = aj
	aw = i
	ax = a5
	ay = a6
	az = a7
	aA = i
	aB = a8
	goto f
bh:
	if d == 3 {
		goto bi
	}
	eH = 5
bj:
	am = bA
	an = c
	ao = g
	ap = a0
	aq = g
	ar = eH
	as = c
	at = c
	au = g
	av = d
	aw = i
	ax = d
	ay = S
	az = S
	aA = G
	aB = g
	goto f
m:
	eG = bB + aO
	if 1 < uint32(aj) {
		goto bg
	}
	r = a1
	t = a2
	u = 1
	v = a3
	H = ai
	x = a4
	I = aO
	J = aj
	aW = eG
	y = a5
	A = a6
	B = a7
	aX = i
	C = a8
	cn = ai
	h = r
	q = t
	aa = u
	l = v
	c = H
	f = x
	g = I
	d = J
	i = aW
	E = y
	z = A
	F = B
	G = aX
	e = C
	d9 = cn
	goto i
aW:
	if z != 0 {
		o = c
		ak = g
		Q = d
		goto g
	}
	a0 = q - 1
	if a0 == 0 {
		o = c
		ak = g
		Q = d
		goto g
	}
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	S = 1
	bA = h + S
	eF = 0
	switch hw - 9 {
	case 0, 23:
		goto bh
	case 1:
		o = c
		ak = g
		Q = d
		goto g
	default:
		bC = bA
		bD = a0
		bE = g
		bF = c
		bG = c
		bH = g
		bI = d
		bJ = d
		bK = S
		bL = S
		bM = g
		goto q
	case 4:
		r = bA
		t = a0
		u = eF
		v = g
		x = c
		y = d
		A = S
		B = S
		C = g
		h = r
		q = t
		aa = u
		l = v
		f = x
		E = y
		z = A
		F = B
		e = C
		goto i
	case 49:
		a1 = bA
		a2 = a0
		bB = eF
		a3 = g
		ai = c
		a4 = c
		aO = g
		aj = d
		a5 = d
		a6 = S
		a7 = S
		a8 = g
		goto m
	}
J:
	am = es
	an = et
	ao = eu + base.B2i32(cE&-3 == 1)
	ap = ev
	aq = ew
	ar = cE
	as = ex
	at = ey
	au = ez
	av = eA
	aw = i
	ax = eB
	ay = eC
	az = eD
	aA = G
	aB = eE
	goto f
L:
	es = ep
	et = c
	eu = cD + 1
	ev = eq
	ew = er
	cE = d
	ex = c
	ey = c
	ez = cD
	eA = d
	eB = d
	eC = ac
	eD = ab
	eE = e
	goto J
aX:
	switch E {
	case 0:
		goto bk
	default:
		af = f
		W = l
		ag = E
		ah = i
	case 2:
		goto bl
	case 3:
		goto bm
	case 4:
		goto bn
	}
j:
	am = h
	an = af
	ao = W + F
	ap = q
	aq = W
	ar = ag
	as = c
	at = f
	au = g
	av = d
	aw = ah
	ax = E
	ay = z
	az = F
	aA = G
	aB = e
	goto f
aY:
	o = s
	ak = k
	Q = w
	goto g
p:
	r = cq
	t = cr
	u = 2
	v = cs
	H = ct
	x = cu
	I = cv
	J = cw
	y = cx
	A = cy
	B = cz
	C = cA
	h = r
	q = t
	aa = u
	l = v
	c = H
	f = x
	g = I
	d = J
	E = y
	z = A
	F = B
	e = C
	goto i
aU:
	aY = q - 1
	if aY == 0 {
		o = c
		ak = e
		Q = d
		goto g
	}
	ea = 1
	bw = h + ea
	ab = 2
	ac = 0
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	switch hl - 9 {
	case 0, 23:
		ep = bw
		eq = aY
		er = e
		cD = e
		goto L
	case 1:
		cq = bw
		cr = aY
		cs = e
		ct = c
		cu = c
		cv = e
		cw = d
		cx = d
		cy = ac
		cz = ab
		cA = e
		goto p
	default:
		bC = bw
		bD = aY
		bE = e
		bF = c
		bG = c
		bH = e
		bI = d
		bJ = d
		bK = ac
		bL = ab
		bM = e
		goto q
	case 4:
	case 49:
		a1 = bw
		a2 = aY
		bB = ea
		a3 = e
		ai = c
		a4 = c
		aO = e
		aj = d
		a5 = d
		a6 = ac
		a7 = ab
		a8 = e
		goto m
	}
	eb = e + 1
	ec = q - 2
	if ec == 0 {
		goto bo
	}
	ad = h + 2
	aK = ec
	R = eb
bp:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if co != 13 {
		goto bq
	}
	cp = 1
	ed = R + cp
	ee = aK - cp
	if ee != 0 {
		ad = ad + cp
		aK = ee
		R = ed
		goto bp
	}
	o = c
	ak = ed
	Q = d
	goto g
bo:
	o = c
	ak = eb
	Q = d
	goto g
bq:
	switch co - 9 {
	case 0, 23:
		goto br
	case 1:
		goto bs
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22:
		goto bt
	default:
	}
	if co == 58 {
		a1 = ad
		a2 = aK
		bB = 1
		a3 = R
		ai = c
		a4 = c
		aO = R
		aj = d
		a5 = d
		a6 = ac
		a7 = ab
		a8 = e
		goto m
	}
bt:
	bC = ad
	bD = aK
	bE = R
	bF = c
	bG = c
	bH = e
	bI = d
	bJ = d
	bK = ac
	bL = ab
	bM = e
	goto q
br:
	ep = ad
	eq = aK
	er = R
	cD = R
	goto L
bs:
	cq = ad
	cr = aK
	cs = R
	ct = c
	cu = c
	cv = R
	cw = d
	cx = d
	cy = ac
	cz = ab
	cA = e
	goto p
M:
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ht&64 != 0 {
		bz = 0
		goto N
	}
	hu = *(*int32)(unsafe.Add(a, uint32(f)))
	eo = hu - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = eo
	if eo != 0 {
		bz = 0
		goto N
	}
	Fn9443(m, f)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	bz = 0
N:
	am = h
	an = em
	ao = bz + F
	ap = q
	aq = bz
	ar = en
	as = c
	at = f
	au = g
	av = d
	aw = h
	ax = E
	ay = z
	az = F
	aA = G
	aB = e
	goto f
O:
	el = 1
	by = 0
	if f == by {
		af = by
		W = by
		ag = el
		ah = h
		goto j
	}
	em = by
	en = el
	goto M
bn:
	af = f
	W = l + 1
	ag = 3
	ah = i
	goto j
P:
	if i == 0 {
		goto O
	}
	if l == 0 {
		goto O
	}
	aN = Fn9490(m, l&-8+24)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = l
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = cB
	*(*int64)(unsafe.Add(a, uint32(aN))) = 94489280513
	ef = aN + 16
	if l != 0 {
		goto bu
	}
bv:
	cC = 0
	*(*uint8)(unsafe.Add(a, uint32(ef+l))) = uint8(cC)
	eg = 1
	if f == cC {
		af = cB
		W = cC
		ag = eg
		ah = h
		goto j
	}
	eh = f + 16
	ei = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ei != 0 {
		goto bw
	}
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aN
	hq = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	if hq&64 != 0 {
		goto by
	}
	ek = 262
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ek
	hr = Fn11293(m, b+28, f, b+72)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	em = cB
	en = eg
	goto M
bm:
	if z == 0 {
		af = f
		W = l
		ag = 3
		ah = i
		goto j
	}
	goto P
bl:
	if z != 0 {
		goto P
	}
	af = f
	W = 0
	ag = 3
	ah = h
	goto j
bk:
	af = f
	W = 0
	ag = 1
	ah = h
	goto j
bu:
	base.MemoryCopy(m, ef, i, l)
	goto bv
bw:
	bx = eh
bA:
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(ho)+uint32(_consts[20]))))
	*(*uint8)(unsafe.Add(a, uint32(bx))) = uint8(hp)
	ej = bx + 1
	if uint32(ej) < uint32(eh+ei) {
		bx = ej
		goto bA
	}
	goto bx
by:
	ek = 6
	goto bz
bi:
	eH = 4
	goto bj
K:
	if o == 0 {
		aC = aP
		goto e
	}
	goto bf
a5:
	cF = 9357320
	goto a6
a7:
	al = 0
	goto a8
a9:
	base.MemoryCopy(m, eI, cF, al)
	goto ba
bb:
	bN = eK
bB:
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(hz)+uint32(_consts[20]))))
	*(*uint8)(unsafe.Add(a, uint32(bN))) = uint8(hA)
	eM = bN + 1
	if uint32(eM) < uint32(eK+eL) {
		bN = eM
		goto bB
	}
	goto bc
bd:
	eN = 6
	goto be
a0:
	eQ = G
	goto a1
a2:
	am = h
	an = d9
	ao = i
	ap = q
	aq = l
	ar = eP
	as = c
	at = f
	au = g
	av = d
	aw = G
	ax = E
	ay = z
	az = F
	aA = G
	aB = e
	goto f
a3:
	base.MemoryCopy(m, eR, G, i)
	goto a4
d:
	bU = Fn11258(m, b+28, 8762809, 25)
	a = m.M
	if bU == 0 {
		bV = dI
		goto Q
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(bU)))
	e7 = h4 + 16
	h5 = Fn28022(m, e7)
	a = m.M
	cQ = Fn3940(m, e7, h5)
	a = m.M
	if cQ == 0 {
		goto R
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 7 < uint32(e8) {
		goto R
	}
	if int32(1)<<(uint(e8)%32)&196 != 0 {
		bV = cQ
		goto Q
	}
R:
	h6 = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(b))) = h6 + 16
	Fn8929(m, 0, 2, 8476578, b)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	bV = 22738148
Q:
	cR = dO + 16
	if bm == 0 {
		bf = cR
		goto r
	}
	X = Fn9500(m, cR, bm)
	a = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	cS = bm
bC:
	e9 = cS + X - 1
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(e9))))
	if base.B2i32(5 <= uint32(fa-9))&base.B2i32(fa != 32) == 0 {
		goto bD
	}
bE:
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if fc == 0 {
		bf = X
		goto r
	}
	bW = 0
	fd = fc
	cT = X
bF:
	cU = fd & 255
	if base.B2i32(cU == 127)|base.B2i32(uint32(cU) < 32) == 0 {
		cV = bW
		goto s
	}
	if cU != 13 {
		goto t
	}
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(cT+1))))
	if ia != 10 {
		goto t
	}
	fe = bW + 2
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(X+fe))))
	if base.B2i32(ff != 32)&base.B2i32(ff != 9) != 0 {
		goto t
	}
	bX = fe
bG:
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(bX+X+1))))
	if base.B2i32(fg != 32)&base.B2i32(fg != 9) != 0 {
		goto bH
	}
	bX = bX + 1
	goto bG
aJ:
	cH = eV
	goto aK
bI:
	eX = 9296846
	bQ = b + 72
	if ba != 0 {
		cI = ba
		goto S
	}
	eY = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if eY != 0 {
		cI = eY
		goto S
	}
	aR = 0
u:
	if aR == 0 {
		U = Z
		goto d
	}
	e0 = 8480112
	cK = 0
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if e1 == cK {
		bR = e0
		bS = cK
		goto v
	}
	cL = aR + 1
	bc = e0
	bd = e1
bJ:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	if cM == 0 {
		goto bK
	}
	if bd == cM {
		goto T
	}
	hR = Fn27873(m, bd)
	a = m.M
	hS = Fn27873(m, cM)
	a = m.M
	if hR == hS {
		goto T
	}
	bR = bc
	bS = bd
v:
	hT = Fn27873(m, bS)
	a = m.M
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	hV = Fn27873(m, hU)
	a = m.M
	if hT-hV != 0 {
		U = Z
		goto d
	}
	e5 = 9287887
	bT = b + 72
	cN = *(*int32)(unsafe.Add(a, uint32(bT)))
	if cN != 0 {
		goto bL
	}
	aD = 0
w:
	if aD != 0 {
		goto bM
	}
	cP = Z
bN:
	if cP != 0 {
		U = cP
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aD
	Fn8929(m, 0, 2, 8730336, b+16)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	U = 22725312
	goto d
H:
	goto bI
S:
	hM = Fn28029(m, cI, eX)
	a = m.M
	bb = hM + cI
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if hN == 0 {
		goto bO
	}
	hO = Fn28017(m, bb, eX)
	a = m.M
	cJ = hO + bb
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(cJ))))
	if hP != 0 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = 0
	aR = bb
	goto u
bO:
	eZ = 0
	*(*int32)(unsafe.Add(a, uint32(bQ))) = eZ
	aR = eZ
	goto u
bP:
	hQ = 0
	*(*uint8)(unsafe.Add(a, uint32(cJ))) = uint8(hQ)
	*(*int32)(unsafe.Add(a, uint32(bQ))) = cJ + 1
	aR = bb
	goto u
bQ:
	bR = e3
	bS = cK
	goto v
bK:
	bR = bc
	bS = bd
	goto v
T:
	e2 = 1
	e3 = bc + e2
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(cL))))
	if e4 != 0 {
		cL = cL + e2
		bc = e3
		bd = e4
		goto bJ
	}
	goto bQ
bL:
	hW = Fn28029(m, cN, e5)
	a = m.M
	be = hW + cN
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	if hX == 0 {
		goto bR
	}
	hY = Fn28017(m, be, e5)
	a = m.M
	cO = hY + be
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(cO))))
	if hZ != 0 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = 0
	aD = be
	goto w
bR:
	e6 = 0
	*(*int32)(unsafe.Add(a, uint32(bT))) = e6
	aD = e6
	goto w
bS:
	h0 = 0
	*(*uint8)(unsafe.Add(a, uint32(cO))) = uint8(h0)
	*(*int32)(unsafe.Add(a, uint32(bT))) = cO + 1
	aD = be
	goto w
bM:
	h1 = Fn28022(m, aD)
	a = m.M
	h2 = Fn3940(m, aD, h1)
	a = m.M
	cP = h2
	goto bN
r:
	fk = *(*int32)(unsafe.Add(a, _consts[21]))
	if fk == 22738196 {
		goto bT
	}
	fl = fk
bU:
	fm = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if fm != 0 {
		goto bV
	}
	bg = 9352412
bW:
	if fm != 0 {
		goto bX
	}
	p = 2
bY:
	aE = Fn3668(m, bq, fl, U, dH, bg, p, p+26)
	a = m.M
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	if aE == 0 {
		goto h
	}
	fn = dW + 16
	fo = *(*int32)(unsafe.Add(a, _consts[21]))
	if fo == 22738196 {
		goto bZ
	}
	fp = fo
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	cW = 1
	bh = Fn3936(m, fn, ci, fp, U, 63, cW, b+92)
	a = m.M
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	iq = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	bY = Fn3936(m, bh+16, iq, 22738148, bV, 63, 1, b+92)
	a = m.M
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	fq = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	if fq&64 != 0 {
		goto U
	}
	if fq&128 != 0 {
		goto b1
	}
	Fn9443(m, bh)
	a = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
U:
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	if cG != 0 {
		aF = cW
		goto n
	}
	cX = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if cX == 0 {
		aF = cW
		goto n
	}
	bZ = 0
	fr = T + 15
	it = int32(*(*uint8)(unsafe.Add(a, uint32(fr+cX))))
	fs = cX - base.B2i32(it == 10)
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(fs+fr))))
	b0 = fs - base.B2i32(iu == 13)
	iv = Fn11745(m, b+72, b0, bZ)
	a = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	if b0 != 0 {
		goto b2
	}
b3:
	iy = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(iy)+12)) = b0
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(T)+4)))
	if iz&64 != 0 {
		aF = bZ
		goto n
	}
	iA = *(*int32)(unsafe.Add(a, uint32(T)))
	fv = iA - 1
	*(*int32)(unsafe.Add(a, uint32(T))) = fv
	if fv != 0 {
		aF = bZ
		goto n
	}
	Fn9443(m, T)
	a = m.M
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	aF = bZ
n:
	iC = Fn11258(m, b+28, 8669498, 12)
	a = m.M
	if iC == 0 {
		goto b4
	}
	if bP != 0 {
		b5 = aF
		goto x
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aF != 0 {
		goto b5
	}
	if bi == 0 {
		c7 = p
		goto b6
	}
	c5 = bi
b7:
	fG = *(*int32)(unsafe.Add(a, uint32(c5)+12))
	c6 = fG + p
	iN = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if uint32(c6) < uint32(iN) {
		fI = c5
		c8 = c6
		fJ = fG
		goto b8
	}
	c7 = c6
b6:
	iO = Fn11745(m, b+72, c7, 0)
	a = m.M
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	fH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	iQ = *(*int32)(unsafe.Add(a, uint32(fH)+12))
	fI = fH
	c8 = c7
	fJ = iQ
b8:
	if p != 0 {
		goto b9
	}
ca:
	fK = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(fK)+12)) = c8
	fL = fK
	c9 = c8
cb:
	da = c9 + 24
	iS = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if uint32(da) < uint32(iS) {
		dc = fL
		fN = c9
		fO = da
		goto cc
	}
	db = da
cd:
	iT = Fn11745(m, b+72, db, 0)
	a = m.M
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	fM = *(*int32)(unsafe.Add(a, uint32(b)+72))
	iV = *(*int32)(unsafe.Add(a, uint32(fM)+12))
	dc = fM
	fN = iV
	fO = db
cc:
	*(*int32)(unsafe.Add(a, uint32(dc)+12)) = fO
	dd = dc + fN
	jP = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, uint32(dd)+32)) = jP
	jQ = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(dd)+24)) = jQ
	jR = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(dd)+16)) = jR
	de = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if de != 0 {
		goto ce
	}
cf:
	b2 = 0
cg:
	if b2 == 0 {
		b5 = 0
		goto x
	}
	df = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if df == 0 {
		goto ch
	}
	fP = *(*int32)(unsafe.Add(a, uint32(df)+12))
	dg = fP + 10
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if uint32(dg) < uint32(fQ) {
		b3 = df
		b4 = dg
		fS = fP
		fT = fQ
		goto ci
	}
	dh = dg
cj:
	iX = Fn11745(m, b+72, dh, 0)
	a = m.M
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	fR = *(*int32)(unsafe.Add(a, uint32(b)+72))
	iZ = *(*int32)(unsafe.Add(a, uint32(fR)+12))
	i0 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	b3 = fR
	b4 = dh
	fS = iZ
	fT = i0
ci:
	*(*int32)(unsafe.Add(a, uint32(b3)+12)) = b4
	fU = b3 + fS
	i1 = int32(*(*uint16)(unsafe.Add(a, _consts[26])))
	*(*uint16)(unsafe.Add(a, uint32(fU)+24)) = uint16(i1)
	jS = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(fU)+16)) = jS
	di = Fn28022(m, b2)
	a = m.M
	dj = di + b4
	if uint32(fT) <= uint32(dj) {
		goto ck
	}
	fW = b3
	fX = b4
cl:
	if di != 0 {
		goto cm
	}
cn:
	i5 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(i5)+12)) = dj
	b5 = 0
x:
	V = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bU == 0 {
		goto co
	}
	if V == 0 {
		goto cp
	}
	jl = *(*int32)(unsafe.Add(a, uint32(V)+12))
	gc = jl
	gd = V
cq:
	ge = 0
	*(*uint8)(unsafe.Add(a, uint32(gc+gd)+16)) = uint8(ge)
	K = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if K != 0 {
		goto cr
	}
	gj = ge
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	aG = gj
V:
	gk = 0
	jv = *(*int32)(unsafe.Add(a, _consts[28]))
	gl = Fn11258(m, jv, 8516623, 27)
	a = m.M
	if gl == gk {
		goto ct
	}
	jw = *(*int32)(unsafe.Add(a, uint32(gl)))
	gm = *(*int32)(unsafe.Add(a, uint32(jw+20)))
	jx = *(*int32)(unsafe.Add(a, _consts[29]))
	if gm != 0 {
		goto cu
	}
	gn = jx
cv:
	dz = gn
cw:
	if dz == 0 {
		goto cx
	}
	gp = dz
cy:
	jy = Fn7400(m, gp)
	a = m.M
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	aH = jy
cz:
	gq = 16
	jA = Fn7677(m, bf, aE+gq, bY+16, aG+gq, aH)
	a = m.M
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	if jA != 0 {
		goto cA
	}
	gr = 2
cB:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = gr
	if aH == 0 {
		goto y
	}
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+4)))
	if jC&64 != 0 {
		goto y
	}
	jD = *(*int32)(unsafe.Add(a, uint32(aH)))
	gs = jD - 1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gs
	if gs != 0 {
		goto y
	}
	Fn9443(m, aH)
	a = m.M
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
y:
	if bf != cR {
		goto cC
	}
cD:
	gt = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if gt&64 != 0 {
		goto z
	}
	jG = *(*int32)(unsafe.Add(a, uint32(aE)))
	gu = jG - 1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gu
	if gu != 0 {
		goto z
	}
	if gt&128 != 0 {
		goto cE
	}
	Fn9443(m, aE)
	a = m.M
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
z:
	gv = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	if gv&64 != 0 {
		goto W
	}
	if gv&128 != 0 {
		goto cF
	}
	Fn9443(m, bY)
	a = m.M
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
W:
	Fn11320(m, b+28)
	a = m.M
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+4)))
	if jK&64 != 0 {
		goto h
	}
	jL = *(*int32)(unsafe.Add(a, uint32(aG)))
	gw = jL - 1
	*(*int32)(unsafe.Add(a, uint32(aG))) = gw
	if gw != 0 {
		goto h
	}
	Fn9443(m, aG)
	a = m.M
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	goto h
bD:
	h9 = 0
	*(*uint8)(unsafe.Add(a, uint32(e9))) = uint8(h9)
	fb = cS - 1
	if fb != 0 {
		cS = fb
		goto bC
	}
	goto bE
cG:
	bf = X
	goto r
s:
	fh = cV + 1
	fi = X + fh
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(fi))))
	if fj != 0 {
		bW = fh
		fd = fj
		cT = fi
		goto bF
	}
	goto cG
bH:
	cV = bX
	goto s
t:
	ib = 32
	*(*uint8)(unsafe.Add(a, uint32(cT))) = uint8(ib)
	cV = bW
	goto s
bT:
	ic = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	id = *(*int32)(unsafe.Add(a, _consts[31]))
	ie = *(*int32)(unsafe.Add(a, _consts[32]))
	ig = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bq + 16
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ig
	ih = Fn3641(m, b+72, b+92, 1, ie, id, ic, 0)
	a = m.M
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	fl = ih
	goto bU
bV:
	bg = 9356698
	goto bW
bX:
	p = 1
	goto bY
bZ:
	ik = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	il = *(*int32)(unsafe.Add(a, _consts[31]))
	im = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fn
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ci
	in = Fn3641(m, b+72, b+92, 1, im, il, ik, 0)
	a = m.M
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	fp = in
	goto b0
b1:
	Fn28045(m, bh)
	a = m.M
	goto U
b2:
	ft = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ix = *(*int32)(unsafe.Add(a, uint32(ft)+12))
	fu = 16
	base.MemoryCopy(m, ft+ix+fu, T+fu, b0)
	goto b3
b5:
	if bi == 0 {
		goto cH
	}
	iR = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	fL = bi
	c9 = iR
	goto cb
b4:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aF == 0 {
		goto cI
	}
	if aS == 0 {
		goto cJ
	}
	iH = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	fB = aS
	c1 = iH
cK:
	c2 = c1 + 17
	iI = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if uint32(c2) < uint32(iI) {
		b1 = fB
		fD = c1
		fE = c2
		goto cL
	}
	c3 = c2
cM:
	iJ = Fn11745(m, b+72, c3, 0)
	a = m.M
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	fC = *(*int32)(unsafe.Add(a, uint32(b)+72))
	iL = *(*int32)(unsafe.Add(a, uint32(fC)+12))
	b1 = fC
	fD = iL
	fE = c3
cL:
	*(*int32)(unsafe.Add(a, uint32(b1)+12)) = fE
	fF = 0
	c4 = b1 + fD
	iM = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	*(*uint8)(unsafe.Add(a, uint32(c4)+32)) = uint8(iM)
	jN = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(c4)+24)) = jN
	jO = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(c4)+16)) = jO
	if bP == fF {
		c5 = b1
		goto b7
	}
	b5 = fF
	goto x
cI:
	if aS != 0 {
		goto cN
	}
	cZ = p
cO:
	iE = Fn11745(m, b+72, cZ, 0)
	a = m.M
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	fx = *(*int32)(unsafe.Add(a, uint32(b)+72))
	iG = *(*int32)(unsafe.Add(a, uint32(fx)+12))
	fy = fx
	c0 = cZ
	fz = iG
cP:
	if p != 0 {
		goto cQ
	}
cR:
	fA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(fA)+12)) = c0
	fB = fA
	c1 = c0
	goto cK
cN:
	fw = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	cY = fw + p
	iD = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if uint32(cY) < uint32(iD) {
		fy = aS
		c0 = cY
		fz = fw
		goto cP
	}
	cZ = cY
	goto cO
cQ:
	base.MemoryCopy(m, fy+fz+16, bg, p)
	goto cR
cJ:
	c3 = 17
	goto cM
b9:
	base.MemoryCopy(m, fI+fJ+16, bg, p)
	goto ca
cH:
	db = 24
	goto cd
ce:
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(de))))
	if iW != 0 {
		b2 = de
		goto cg
	}
	goto cf
ch:
	dh = 10
	goto cj
ck:
	i2 = Fn11745(m, b+72, dj, 0)
	a = m.M
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	fV = *(*int32)(unsafe.Add(a, uint32(b)+72))
	i4 = *(*int32)(unsafe.Add(a, uint32(fV)+12))
	fW = fV
	fX = i4
	goto cl
cm:
	base.MemoryCopy(m, fW+fX+16, b2, di)
	goto cn
cp:
	ju = *(*int32)(unsafe.Add(a, _consts[29]))
	aG = ju
	goto V
co:
	if b5 == 0 {
		goto cS
	}
	if V == 0 {
		goto cT
	}
	ja = *(*int32)(unsafe.Add(a, uint32(V)+12))
	f3 = V
	dn = ja
cU:
	do = dn + 27
	jb = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if uint32(do) < uint32(jb) {
		f5 = do
		dq = f3
		f6 = dn
		goto cV
	}
	dp = do
cW:
	jc = Fn11745(m, b+72, dp, 0)
	a = m.M
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	je = *(*int32)(unsafe.Add(a, uint32(f4)+12))
	f5 = dp
	dq = f4
	f6 = je
cV:
	*(*int32)(unsafe.Add(a, uint32(dq)+12)) = f5
	b6 = dq + f6
	jf = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, uint32(b6)+39)) = jf
	jT = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(b6)+32)) = jT
	jU = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(b6)+24)) = jU
	jV = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(b6)+16)) = jV
	dr = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	if dr != 0 {
		goto cX
	}
cY:
	ds = 0
cZ:
	if ds != 0 {
		goto c0
	}
	dt = 8476640
c1:
	b7 = Fn28022(m, dt)
	a = m.M
	du = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if du != 0 {
		goto c2
	}
	dw = b7
c3:
	ji = Fn11745(m, b+72, dw, 0)
	a = m.M
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	jk = *(*int32)(unsafe.Add(a, uint32(f8)+12))
	dx = dw
	f9 = f8
	ga = jk
c4:
	if b7 != 0 {
		goto c5
	}
c6:
	gb = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(gb)+12)) = dx
	gc = dx
	gd = gb
	goto cq
cS:
	if V != 0 {
		goto c7
	}
	dl = p
c8:
	i7 = Fn11745(m, b+72, dl, 0)
	a = m.M
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	i9 = *(*int32)(unsafe.Add(a, uint32(fZ)+12))
	f0 = fZ
	dm = dl
	f1 = i9
c9:
	if p != 0 {
		goto da
	}
db:
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(f2)+12)) = dm
	f3 = f2
	dn = dm
	goto cU
c7:
	fY = *(*int32)(unsafe.Add(a, uint32(V)+12))
	dk = fY + p
	i6 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if uint32(dk) < uint32(i6) {
		f0 = V
		dm = dk
		f1 = fY
		goto c9
	}
	dl = dk
	goto c8
da:
	base.MemoryCopy(m, f0+f1+16, bg, p)
	goto db
cT:
	dp = 27
	goto cW
cX:
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(dr))))
	if jg != 0 {
		ds = dr
		goto cZ
	}
	goto cY
c0:
	dt = ds
	goto c1
c2:
	f7 = *(*int32)(unsafe.Add(a, uint32(du)+12))
	dv = f7 + b7
	jh = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if uint32(dv) < uint32(jh) {
		dx = dv
		f9 = du
		ga = f7
		goto c4
	}
	dw = dv
	goto c3
c5:
	base.MemoryCopy(m, f9+ga+16, dt, b7)
	goto c6
cr:
	Y = *(*int32)(unsafe.Add(a, uint32(K)+12))
	jm = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if uint32(jm) <= uint32(Y) {
		goto dc
	}
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(K)+4)))
	if jn&64 != 0 {
		goto X
	}
	jo = *(*int32)(unsafe.Add(a, uint32(K)))
	if jo != 1 {
		goto X
	}
	bj = Fn9495(m, K, 1, Y, 24)
	a = m.M
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = Y
	jq = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = jq & -513
	dy = bj
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Y
	gj = dy
	goto cs
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	aG = K
	goto V
X:
	aT = Fn9490(m, Y&-8+24)
	a = m.M
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = Y
	*(*int64)(unsafe.Add(a, uint32(aT))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = 0
	gf = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if uint32(Y) < uint32(gf) {
		goto dd
	}
	gg = gf
de:
	gh = gg + 1
	if gh != 0 {
		goto df
	}
dg:
	js = int32(*(*uint8)(unsafe.Add(a, uint32(K)+4)))
	if js&64 != 0 {
		dy = aT
		goto Y
	}
	jt = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = jt - 1
	dy = aT
	goto Y
dd:
	gg = Y
	goto de
df:
	gi = 16
	base.MemoryCopy(m, aT+gi, K+gi, gh)
	goto dg
ct:
	dz = 0
	goto cw
cu:
	gn = gm
	goto cv
cx:
	if bO == 0 {
		aH = gk
		goto cz
	}
	gp = bO
	goto cy
cA:
	gr = 3
	goto cB
cC:
	Fn9443(m, bf)
	a = m.M
	jF = m.ExcPending
	if jF != 0 {
		goto a
	}
	goto cD
cE:
	Fn28045(m, aE)
	a = m.M
	goto z
cF:
	Fn28045(m, bY)
	a = m.M
	goto W
}
func Fn6235(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var fb, b, fc, fd, fe, d, bU, ff, fg, bV, fh, bW, fi, fj, r, fk int32
	var bX, fl, bY, bZ, fm, fn, fo, b0, fp, K, b1, b2, fq, fr, b3, ac int32
	var b4, ad, fs, ft, fu, b5, fv, ae, b6, b7, fw, b8, fx, fy, b9, fz int32
	var af, ag, ca, ah, fA, ai, fB, fC, cb, fD, cc, aj, L, ak, fE, cd int32
	var n, ce, fF, c, fG, cf, al, fH, am, fI, fJ, cg, fK, ch, ci, cj int32
	var ck, an, fL, ao, fM, fN, cl, fO, cm, cn, co, cp, fP, cq, ap, fQ int32
	var aq, fR, fS, cr, fT, cs, ct, cu, cv, ar, fU, as, fV, fW, cw, fX int32
	var cx, cy, cz, cA, fY, fZ, N, f0, cB, f1, cC, f2, at, cD, au, f3 int32
	var av, f4, f5, cE, f6, cF, aw, cG, cH, cI, ax, cJ, ay, f7, f8, f9 int32
	var cK, ga, cL, cM, gb, cN, cO, gc, O, az, cP, gd, ge, e, gf, gg int32
	var gh, aA, aB, cQ, aC, gi, aD, gj, gk, cR, gl, aE, cS, cT, cU, gm int32
	var gn, cV, aF, cW, aG, gp, aH, gq, gr, cX, gs, cY, cZ, c0, gt, gu int32
	var aI, aJ, gv, gw, c1, c2, gx, aK, gy, aL, c3, aM, gz, aN, gA, gB int32
	var c4, gC, c5, o, c6, aO, aP, gD, s, gE, gF, gG, c7, gH, P, c8 int32
	var c9, aQ, gI, da, aR, t, gJ, gK, db, gL, dc, dd, de, df, aS, gM int32
	var gN, gO, dg, gP, dh, di, gQ, gR, aT, gS, gT, dj, gU, aU, dk, aV int32
	var gV, u, j, Q, gW, gX, v, gY, gZ, dl, g0, g1, R, dm, dn, aW int32
	var g2, do, aX, w, g3, g4, dp, g5, dq, dr, ds, dt, aY, g6, g7, g8 int32
	var du, g9, dv, dw, ha, hb, aZ, hc, hd, dx, he, a0, dy, a1, hf, a2 int32
	var a3, hg, a4, dz, dA, a5, hh, hi, dB, hj, dC, dD, dE, hk, hl, dF int32
	var k, dG, dH, hm, x, dI, S, hn, dJ, ho, y, hp, hq, z, hr, dK int32
	var dL, hs, a6, T, a7, U, V, ht, hu, hv, dM, hw, dN, dO, dP, dQ int32
	var a8, W, a9, hx, hy, hz, dR, hA, dS, dT, hB, dU, A, hC, hD, dV int32
	var hE, dW, dX, hF, X, dY, Y, hG, hH, ba, hI, hJ, hK, B, dZ, d0 int32
	var hL, bb, C, bc, d1, bd, hM, be, hN, hO, d2, hP, bf, d3, d4, d5 int32
	var d6, bg, hQ, bh, d7, bi, hR, bj, hS, hT, d8, hU, d9, ea, eb, hV int32
	var D, hW, hX, ec, hY, ed, ee, ef, eg, p, bk, hZ, bl, h0, h1, bm int32
	var eh, bn, h2, bo, h3, h4, ei, h5, bp, ej, ek, bq, h6, el, h7, em int32
	var en, br, eo, bs, h8, bt, h9, ia, ep, ib, eq, er, es, ic, et, eu int32
	var id, E, ev, h, ie, Z, ig, ew, ex, ey, ez, bu, eA, bv, F, G int32
	var bw, ih, ii, eB, eC, eD, aa, ab, ij, ik, il, l, eE, im, eF, eG int32
	var eH, bx, by, eI, in, eJ, io, eK, bz, eL, bA, bB, ip, bC, iq, bD int32
	var ir, is, it, bE, eM, iu, iv, iw, g, eN, eO, ix, bF, H, bG, eP int32
	var bH, iy, bI, iz, iA, eQ, iB, bJ, eR, eS, eT, eU, bK, iC, bL, eV int32
	var bM, iD, bN, iE, iF, eW, iG, eX, eY, eZ, iH, I, iI, iJ, e0, iK int32
	var bO, e1, bP, iL, bQ, iM, iN, e2, iO, bR, e3, e4, iP, e5, iQ, f int32
	var i, iR, iS, iT, J, iU, iV, q, iW, e6, e7, e8, e9, iX, iY, bS int32
	var bT, iZ, fa int32
	var i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja, jb, jc, jd, je, jf int64
	var jg, jh int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fi, fn, ft, fB, fI, fM, fR, fV, f4, f8, gj, gq, gA, gE, gJ, gN
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gS, gY, g3, g7, hc, hh, hp, hu, hy, hN, hS, h3, h9, ir, iz, iE
	_ = iM
	fb = m.G0
	b = fb - 160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 0
	fc = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if fc != 0 {
		goto y
	}
	fe = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(fe-16)))
	if d == 0 {
		goto z
	}
	bW = 12
	fi = Fn11745(m, b+144, bW, 0)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+144))
	fk = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bX = r + fk
	fl = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(bX)+24)) = fl
	i0 = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, uint32(bX)+16)) = i0
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 12
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+76)))
	if bY == 1 {
		goto A
	}
	b3 = r
	ac = bW
	b4 = bY
B:
	if b4&255 == 2 {
		goto C
	}
D:
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	fx = *(*int32)(unsafe.Add(a, uint32(d)+84))
	fy = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fy
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = fx
	if b8 != 0 {
		goto E
	}
	b9 = 9140579
F:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b9
	Fn11749(m, b+144, 9301999, b+128)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if af != 0 {
		goto G
	}
H:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 0
	cN = *(*int32)(unsafe.Add(a, _consts[28]))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+20))
	if cO == 0 {
		goto c
	}
	gc = *(*int32)(unsafe.Add(a, uint32(cN)+16))
	O = gc
	az = 0
	cP = cO * 24
I:
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(O+8))))
	if gd == 0 {
		k = az
		goto j
	}
	ge = *(*int32)(unsafe.Add(a, uint32(d)+84))
	e = *(*int32)(unsafe.Add(a, uint32(O)))
	gf = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if ge != gf {
		k = az
		goto j
	}
	gg = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gg
	Fn11749(m, b+152, 9156956, b - -64)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+36)))
	if aA == 7 {
		goto J
	}
	if aA&1 != 0 {
		goto K
	}
	aI = aA
	aJ = 9357320
L:
	if aI&2 != 0 {
		goto M
	}
	c1 = aI
	c2 = aJ
N:
	if c1&4 != 0 {
		goto O
	}
P:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aK == 0 {
		goto Q
	}
	gy = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	aL = gy
	c3 = aK
R:
	aM = aL + 4
	gz = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if uint32(aM) < uint32(gz) {
		c5 = aL
		o = aM
		c6 = c3
		goto S
	}
	aN = aM
T:
	gA = Fn11745(m, b+152, aN, 0)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	gC = *(*int32)(unsafe.Add(a, uint32(c4)+12))
	c5 = gC
	o = aN
	c6 = c4
S:
	*(*int32)(unsafe.Add(a, uint32(c5+c6)+16)) = 173875262
	aO = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = o
	aP = *(*int32)(unsafe.Add(a, uint32(b)+156))
	gD = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if gD != 0 {
		goto U
	}
	aT = o + 19
	if uint32(aP) <= uint32(aT) {
		goto V
	}
	aU = aO
	dk = o
W:
	aV = aU + dk
	gV = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(aV)+31)) = gV
	i8 = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, uint32(aV)+24)) = i8
	i9 = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(aV)+16)) = i9
	u = aU
	j = aT
X:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = j
	Q = *(*int32)(unsafe.Add(a, uint32(b)+156))
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+38)))
	if gW != 1 {
		goto Y
	}
	gX = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if gX != 0 {
		goto Z
	}
	aZ = j + 19
	if uint32(Q) <= uint32(aZ) {
		goto aa
	}
	a0 = u
	dy = j
ab:
	a1 = a0 + dy
	hf = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(a1)+31)) = hf
	jc = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(a1)+24)) = jc
	jd = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(a1)+16)) = jd
	a2 = aZ
	a3 = a0
ac:
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = a2
	hg = *(*int32)(unsafe.Add(a, uint32(b)+156))
	a4 = a2
	dz = a3
	dA = hg
ad:
	a5 = a4 + 6
	if uint32(dA) <= uint32(a5) {
		goto ae
	}
	dC = dz
	dD = a4
af:
	dE = dD + dC
	hk = int32(*(*uint16)(unsafe.Add(a, _consts[48])))
	*(*uint16)(unsafe.Add(a, uint32(dE)+20)) = uint16(hk)
	hl = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(dE)+16)) = hl
	dF = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(dF)+12)) = a5
	k = dF
j:
	dG = 24
	dH = cP - dG
	if dH != 0 {
		O = O + dG
		az = k
		cP = dH
		goto I
	}
	if k == 0 {
		goto c
	}
	hm = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if hm != 0 {
		goto ag
	}
	A = k
ah:
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if hC&64 != 0 {
		goto c
	}
	hD = *(*int32)(unsafe.Add(a, uint32(A)))
	dV = hD - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = dV
	if dV != 0 {
		goto c
	}
	Fn9443(m, A)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 0
	dW = *(*int32)(unsafe.Add(a, _consts[50]))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+20))
	if dX == 0 {
		goto k
	}
	hF = *(*int32)(unsafe.Add(a, uint32(dW)+16))
	X = hF
	dY = dX * 24
	Y = 0
ai:
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(X+8))))
	if hG == 0 {
		B = Y
		goto l
	}
	hH = *(*int32)(unsafe.Add(a, uint32(d)+84))
	ba = *(*int32)(unsafe.Add(a, uint32(X)))
	hI = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	if hH != int32(uint32(hI)>>8) {
		B = Y
		goto l
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(ba)+16))
	Fn6236(m, b+152, hJ, ba, 9300056)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	B = Y + 1
l:
	dZ = 24
	d0 = dY - dZ
	if d0 != 0 {
		X = X + dZ
		dY = d0
		Y = B
		goto ai
	}
	if B == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B
	Fn11749(m, b+144, 9301785, b+16)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bb == 0 {
		goto m
	}
	C = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	if C == 0 {
		goto m
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bc != 0 {
		goto aj
	}
	be = C
ak:
	hN = Fn11745(m, b+144, be, 0)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	hP = *(*int32)(unsafe.Add(a, uint32(d2)+12))
	bf = be
	d3 = d2
	d4 = hP
al:
	if C != 0 {
		goto am
	}
an:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(d6)+12)) = bf
	bh = bf
	d7 = d6
ao:
	bi = bh + 4
	hR = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(bi) < uint32(hR) {
		d9 = bh
		ea = d7
		eb = bi
		goto ap
	}
	bj = bi
aq:
	hS = Fn11745(m, b+144, bj, 0)
	a = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	hU = *(*int32)(unsafe.Add(a, uint32(d8)+12))
	d9 = hU
	ea = d8
	eb = bj
ap:
	*(*int32)(unsafe.Add(a, uint32(d9+ea)+16)) = 175972384
	hV = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(hV)+12)) = eb
k:
	D = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if D == 0 {
		goto d
	}
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	if hW&64 != 0 {
		goto d
	}
	hX = *(*int32)(unsafe.Add(a, uint32(D)))
	ec = hX - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = ec
	if ec != 0 {
		goto d
	}
	Fn9443(m, D)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
d:
	ed = *(*int32)(unsafe.Add(a, _consts[51]))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+20))
	if ee == 0 {
		goto n
	}
	ef = *(*int32)(unsafe.Add(a, uint32(ed)+16))
	eg = ef + ee*24
	p = ef
	bk = 1
o:
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(p+8))))
	if hZ == 0 {
		goto e
	}
	bl = *(*int32)(unsafe.Add(a, uint32(p)))
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	if h0 != 1 {
		goto e
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(bl)+60))
	if h1 != d {
		goto e
	}
	if bk&1 != 0 {
		goto ar
	}
as:
	el = 0
	Fn6013(m, b+144, bl, el, 9300056)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	em = p + 24
	if em != eg {
		p = em
		bk = el
		goto o
	}
at:
	br = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if br == 0 {
		goto au
	}
	eo = *(*int32)(unsafe.Add(a, uint32(br)+12))
	bs = eo + 4
	h8 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(bs) < uint32(h8) {
		eq = br
		er = bs
		es = eo
		goto av
	}
	bt = bs
aw:
	h9 = Fn11745(m, b+144, bt, 0)
	a = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	ep = *(*int32)(unsafe.Add(a, uint32(b)+144))
	ib = *(*int32)(unsafe.Add(a, uint32(ep)+12))
	eq = ep
	er = bt
	es = ib
av:
	*(*int32)(unsafe.Add(a, uint32(eq+es)+16)) = 175972384
	ic = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(ic)+12)) = er
n:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 0
	et = *(*int32)(unsafe.Add(a, _consts[52]))
	eu = *(*int32)(unsafe.Add(a, uint32(et)+20))
	if eu == 0 {
		goto p
	}
	id = *(*int32)(unsafe.Add(a, uint32(et)+16))
	E = id
	ev = eu * 24
	h = 0
ax:
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(E+8))))
	if ie == 0 {
		g = h
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(E)))
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if ig != 1 {
		g = h
		goto b
	}
	ew = *(*int32)(unsafe.Add(a, uint32(Z)+324))
	if ew == 0 {
		g = h
		goto b
	}
	ex = *(*int32)(unsafe.Add(a, uint32(E+20)))
	ey = *(*int32)(unsafe.Add(a, uint32(ew)+20))
	ez = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bu = 0
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(ey))))
	if eA == bu {
		aa = ez
		ab = bu
		goto f
	}
	bv = ey + 1
	F = ez
	G = eA
ay:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if bw == 0 {
		goto az
	}
	if G == bw {
		goto q
	}
	ih = Fn27873(m, G)
	a = m.M
	ii = Fn27873(m, bw)
	a = m.M
	if ih == ii {
		goto q
	}
	aa = F
	ab = G
f:
	ij = Fn27873(m, ab)
	a = m.M
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	il = Fn27873(m, ik)
	a = m.M
	if ij-il != 0 {
		g = h
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(ex)+12))
	eE = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	im = *(*int32)(unsafe.Add(a, uint32(eE)+12))
	if l != im {
		g = h
		goto b
	}
	eF = 16
	eG = eE + eF
	eH = ex + eF
	if eG == eH {
		goto aA
	}
	if l == 0 {
		goto r
	}
	bx = eG
	by = eH
	eI = l
aB:
	in = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(in)+uint32(_consts[20]))))
	io = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(io)+uint32(_consts[20]))))
	if eJ == eK {
		goto aC
	}
	bA = eJ - eK
s:
	if bA != 0 {
		g = h
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bB == 0 {
		goto aD
	}
	ip = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	bC = ip + 1
	iq = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if uint32(bC) < uint32(iq) {
		bE = bC
		eM = bB
		goto aE
	}
	bD = bC
aF:
	ir = Fn11745(m, b+152, bD, 0)
	a = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	it = *(*int32)(unsafe.Add(a, uint32(b)+152))
	bE = bD
	eM = it
aE:
	iu = 10
	*(*uint8)(unsafe.Add(a, uint32(bE+eM+15))) = uint8(iu)
	iv = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(iv)+12)) = bE
	Fn6135(m, b+152, Z, 0, 9300056)
	a = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	g = h + 1
b:
	eN = 24
	eO = ev - eN
	if eO != 0 {
		E = E + eN
		ev = eO
		h = g
		goto ax
	}
	if g == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	Fn11749(m, b+144, 8389096, b)
	a = m.M
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bF == 0 {
		goto t
	}
	H = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	if H == 0 {
		goto t
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bG != 0 {
		goto aG
	}
	bI = H
aH:
	iz = Fn11745(m, b+144, bI, 0)
	a = m.M
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	iB = *(*int32)(unsafe.Add(a, uint32(eQ)+12))
	bJ = bI
	eR = iB
	eS = eQ
aI:
	if H != 0 {
		goto aJ
	}
aK:
	eU = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(eU)+12)) = bJ
	bL = bJ
	eV = eU
aL:
	bM = bL + 4
	iD = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(bM) < uint32(iD) {
		eX = bL
		eY = eV
		eZ = bM
		goto aM
	}
	bN = bM
aN:
	iE = Fn11745(m, b+144, bN, 0)
	a = m.M
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	eW = *(*int32)(unsafe.Add(a, uint32(b)+144))
	iG = *(*int32)(unsafe.Add(a, uint32(eW)+12))
	eX = iG
	eY = eW
	eZ = bN
aM:
	*(*int32)(unsafe.Add(a, uint32(eX+eY)+16)) = 175972384
	iH = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(iH)+12)) = eZ
p:
	I = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if I == 0 {
		goto g
	}
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	if iI&64 != 0 {
		goto g
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(I)))
	e0 = iJ - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = e0
	if e0 != 0 {
		goto g
	}
	Fn9443(m, I)
	a = m.M
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
g:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bO == 0 {
		goto aO
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	bP = e1 + 2
	iL = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(bP) < uint32(iL) {
		bR = bP
		e3 = bO
		e4 = e1
		goto aP
	}
	bQ = bP
aQ:
	iM = Fn11745(m, b+144, bQ, 0)
	a = m.M
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	iO = *(*int32)(unsafe.Add(a, uint32(e2)+12))
	bR = bQ
	e3 = e2
	e4 = iO
aP:
	iP = 2685
	*(*uint16)(unsafe.Add(a, uint32(e3+e4)+16)) = uint16(iP)
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	iQ = 0
	*(*uint8)(unsafe.Add(a, uint32(e5+bR)+16)) = uint8(iQ)
	*(*int32)(unsafe.Add(a, uint32(e5)+12)) = bR
	f = *(*int32)(unsafe.Add(a, uint32(b)+144))
	i = *(*int32)(unsafe.Add(a, uint32(f)+12))
	iR = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(iR) <= uint32(i) {
		goto aR
	}
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if iS&64 != 0 {
		goto u
	}
	iT = *(*int32)(unsafe.Add(a, uint32(f)))
	if iT != 1 {
		goto u
	}
	J = Fn9495(m, f, 1, i, 24)
	a = m.M
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = i
	iV = *(*int32)(unsafe.Add(a, uint32(J)+4))
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = iV & -513
	bS = J
v:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = i
	bT = bS
aS:
	*(*int32)(unsafe.Add(a, uint32(l1))) = bT
	iZ = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	if iZ&64 != 0 {
		goto aT
	}
	fa = 262
aU:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = fa
h:
	m.G0 = b + 160
	return
y:
	Fn9528(m)
	a = m.M
	fd = m.ExcPending
	if fd == 0 {
		goto h
	}
a:
	return
z:
	bU = *(*int32)(unsafe.Add(a, _consts[19]))
	if bU != 0 {
		goto aV
	}
aW:
	bV = 0
	Fn11878(m, bV, 8491231, bV)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	goto h
aV:
	ff = *(*int32)(unsafe.Add(a, uint32(bU)+16))
	fg = *(*int32)(unsafe.Add(a, _consts[53]))
	if ff == fg {
		goto h
	}
	goto aW
A:
	bZ = 24
	fm = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(fm) <= uint32(bZ) {
		goto aX
	}
	K = r
	b1 = 12
aY:
	b2 = K + b1
	fq = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(b2)+24)) = fq
	i1 = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(b2)+16)) = i1
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = 24
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(d)+76)))
	b3 = K
	ac = bZ
	b4 = fr
	goto B
aX:
	fn = Fn11745(m, b+144, 24, 0)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	fp = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	K = b0
	b1 = fp
	goto aY
C:
	ad = ac + 11
	fs = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(fs) <= uint32(ad) {
		goto aZ
	}
	ae = b3
	b6 = ac
a0:
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = ad
	b7 = ae + b6
	fw = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(b7)+23)) = fw
	i2 = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(b7)+16)) = i2
	goto D
aZ:
	ft = Fn11745(m, b+144, ad, 0)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	fv = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	ae = b5
	b6 = fv
	goto a0
E:
	b9 = b8
	goto F
G:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ag == 0 {
		goto a1
	}
	ca = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	ah = ca + 20
	fA = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(ah) < uint32(fA) {
		cc = ca
		aj = ah
		L = ag
		goto a2
	}
	ai = ah
a3:
	fB = Fn11745(m, b+144, ai, 0)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(b)+144))
	fD = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	cc = fD
	aj = ai
	L = cb
a2:
	ak = cc + L
	fE = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(ak)+32)) = fE
	i3 = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(ak)+24)) = i3
	i4 = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(ak)+16)) = i4
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aj
	cd = *(*int32)(unsafe.Add(a, uint32(af)))
	if cd != 0 {
		goto a4
	}
	ax = aj
	cJ = L
a5:
	ay = ax + 4
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(f7) <= uint32(ay) {
		goto a6
	}
	cL = cJ
	cM = ax
a7:
	*(*int32)(unsafe.Add(a, uint32(cM+cL)+16)) = 175972384
	gb = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(gb)+12)) = ay
	goto H
a1:
	ai = 20
	goto a3
a4:
	n = af + 16
	ce = cd
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ce
	Fn11749(m, b+144, 9260261, b+112)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+144))
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(n-4))))
	switch fG - 1 {
	case 0:
		goto a9
	case 1:
		goto ba
	case 2:
		goto bb
	default:
	}
	if c == 0 {
		goto bc
	}
	cv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ar = cv + 5
	fU = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(ar) < uint32(fU) {
		cx = c
		cy = ar
		cz = cv
		goto bd
	}
	as = ar
be:
	fV = Fn11745(m, b+144, as, 0)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(b)+144))
	fX = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	cx = cw
	cy = as
	cz = fX
bd:
	cA = cx + cz
	fY = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	*(*uint8)(unsafe.Add(a, uint32(cA)+20)) = uint8(fY)
	fZ = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, uint32(cA)+16)) = fZ
	N = cy
i:
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(f0)+12)) = N
	cB = *(*int32)(unsafe.Add(a, uint32(n-12)))
	if cB != 0 {
		goto bf
	}
bg:
	cC = *(*int32)(unsafe.Add(a, uint32(n-8)))
	if cC != 0 {
		goto bh
	}
bi:
	at = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if at == 0 {
		goto bj
	}
	cD = *(*int32)(unsafe.Add(a, uint32(at)+12))
	au = cD + 4
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(au) < uint32(f3) {
		cF = at
		aw = au
		cG = cD
		goto bk
	}
	av = au
bl:
	f4 = Fn11745(m, b+144, av, 0)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b)+144))
	f6 = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	cF = cE
	aw = av
	cG = f6
bk:
	*(*int32)(unsafe.Add(a, uint32(cF+cG)+16)) = 173875241
	cH = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(cH)+12)) = aw
	cI = *(*int32)(unsafe.Add(a, uint32(n)))
	if cI != 0 {
		n = n + 16
		ce = cI
		goto a8
	}
	ax = aw
	cJ = cH
	goto a5
bb:
	if c == 0 {
		goto bm
	}
	cq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ap = cq + 8
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(ap) < uint32(fQ) {
		cs = c
		ct = ap
		cu = cq
		goto bn
	}
	aq = ap
bo:
	fR = Fn11745(m, b+144, aq, 0)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b)+144))
	fT = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	cs = cr
	ct = aq
	cu = fT
bn:
	*(*int64)(unsafe.Add(a, uint32(cs+cu)+16)) = 7809644653626814543
	N = ct
	goto i
ba:
	if c == 0 {
		goto bp
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)+12))
	an = ck + 9
	fL = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(an) < uint32(fL) {
		cm = c
		cn = an
		co = ck
		goto bq
	}
	ao = an
br:
	fM = Fn11745(m, b+144, ao, 0)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(b)+144))
	fO = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	cm = cl
	cn = ao
	co = fO
bq:
	cp = cm + co
	fP = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	*(*uint8)(unsafe.Add(a, uint32(cp)+24)) = uint8(fP)
	i5 = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(cp)+16)) = i5
	N = cn
	goto i
a9:
	if c == 0 {
		goto bs
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	al = cf + 8
	fH = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(al) < uint32(fH) {
		ch = c
		ci = al
		cj = cf
		goto bt
	}
	am = al
bu:
	fI = Fn11745(m, b+144, am, 0)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)+144))
	fK = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	ch = cg
	ci = am
	cj = fK
bt:
	*(*int64)(unsafe.Add(a, uint32(ch+cj)+16)) = 7234314173708068178
	N = ci
	goto i
bs:
	am = 8
	goto bu
bp:
	ao = 9
	goto br
bm:
	aq = 8
	goto bo
bc:
	as = 5
	goto be
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cB
	Fn11749(m, b+144, 8580447, b+96)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	goto bg
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cC
	Fn11749(m, b+144, 8580447, b+80)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	goto bi
bj:
	av = 4
	goto bl
a6:
	f8 = Fn11745(m, b+144, ay, 0)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(b)+144))
	ga = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	cL = cK
	cM = ga
	goto a7
J:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aB == 0 {
		goto bv
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	aC = cQ + 3
	gi = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if uint32(aC) < uint32(gi) {
		aE = aC
		cS = aB
		cT = cQ
		goto bw
	}
	aD = aC
bx:
	gj = Fn11745(m, b+152, aD, 0)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(b)+152))
	gl = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	aE = aD
	cS = cR
	cT = gl
bw:
	cU = cS + cT
	gm = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	*(*uint8)(unsafe.Add(a, uint32(cU)+18)) = uint8(gm)
	gn = int32(*(*uint16)(unsafe.Add(a, _consts[66])))
	*(*uint16)(unsafe.Add(a, uint32(cU)+16)) = uint16(gn)
	cV = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(cV)+12)) = aE
	aL = aE
	c3 = cV
	goto R
bv:
	aD = 3
	goto bx
K:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aF == 0 {
		goto by
	}
	cW = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	aG = cW + 4
	gp = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if uint32(aG) < uint32(gp) {
		cY = aF
		cZ = aG
		c0 = cW
		goto bz
	}
	aH = aG
bA:
	gq = Fn11745(m, b+152, aH, 0)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, uint32(b)+152))
	gs = *(*int32)(unsafe.Add(a, uint32(cX)+12))
	cY = cX
	cZ = aH
	c0 = gs
bz:
	*(*int32)(unsafe.Add(a, uint32(cY+c0)+16)) = 1380275029
	gt = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(gt)+12)) = cZ
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(e)+36)))
	aI = gu
	aJ = 9227519
	goto L
by:
	aH = 4
	goto bA
M:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aJ
	Fn11749(m, b+152, 9058795, b+48)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+36)))
	c1 = gw
	c2 = 9227519
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c2
	Fn11749(m, b+152, 9078286, b+32)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	goto P
Q:
	aN = 4
	goto T
U:
	s = o + 17
	if uint32(aP) <= uint32(s) {
		goto bB
	}
	P = aO
	c8 = o
	c9 = aP
bC:
	aQ = P + c8
	gI = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	*(*uint8)(unsafe.Add(a, uint32(aQ)+32)) = uint8(gI)
	i6 = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(aQ)+24)) = i6
	i7 = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(aQ)+16)) = i7
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = s
	da = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aR = *(*int32)(unsafe.Add(a, uint32(da)+12))
	t = aR + s
	if uint32(c9) <= uint32(t) {
		goto bD
	}
	dc = P
	dd = s
bE:
	if aR != 0 {
		goto bF
	}
bG:
	df = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(df)+12)) = t
	aS = t + 2
	gM = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if uint32(gM) <= uint32(aS) {
		goto bH
	}
	dh = df
	di = t
bI:
	gQ = 2599
	*(*uint16)(unsafe.Add(a, uint32(dh+di)+16)) = uint16(gQ)
	gR = *(*int32)(unsafe.Add(a, uint32(b)+152))
	u = gR
	j = aS
	goto X
bB:
	gE = Fn11745(m, b+152, s, 0)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	gG = *(*int32)(unsafe.Add(a, uint32(b)+156))
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	gH = *(*int32)(unsafe.Add(a, uint32(c7)+12))
	P = c7
	c8 = gH
	c9 = gG
	goto bC
bD:
	gJ = Fn11745(m, b+152, t, 0)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	db = *(*int32)(unsafe.Add(a, uint32(b)+152))
	gL = *(*int32)(unsafe.Add(a, uint32(db)+12))
	dc = db
	dd = gL
	goto bE
bF:
	de = 16
	base.MemoryCopy(m, dc+dd+de, da+de, aR)
	goto bG
bH:
	gN = Fn11745(m, b+152, aS, 0)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, uint32(b)+152))
	gP = *(*int32)(unsafe.Add(a, uint32(dg)+12))
	dh = dg
	di = gP
	goto bI
V:
	gS = Fn11745(m, b+152, aT, 0)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	dj = *(*int32)(unsafe.Add(a, uint32(b)+152))
	gU = *(*int32)(unsafe.Add(a, uint32(dj)+12))
	aU = dj
	dk = gU
	goto W
Y:
	a4 = j
	dz = u
	dA = Q
	goto ad
Z:
	v = j + 17
	if uint32(Q) <= uint32(v) {
		goto bJ
	}
	R = u
	dm = Q
	dn = j
bK:
	aW = R + dn
	g2 = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	*(*uint8)(unsafe.Add(a, uint32(aW)+32)) = uint8(g2)
	ja = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(aW)+24)) = ja
	jb = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(aW)+16)) = jb
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = v
	do = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aX = *(*int32)(unsafe.Add(a, uint32(do)+12))
	w = aX + v
	if uint32(dm) <= uint32(w) {
		goto bL
	}
	dq = R
	dr = v
bM:
	if aX != 0 {
		goto bN
	}
bO:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(dt)+12)) = w
	aY = w + 2
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if uint32(g6) <= uint32(aY) {
		goto bP
	}
	dv = dt
	dw = w
bQ:
	ha = 2599
	*(*uint16)(unsafe.Add(a, uint32(dv+dw)+16)) = uint16(ha)
	hb = *(*int32)(unsafe.Add(a, uint32(b)+152))
	a2 = aY
	a3 = hb
	goto ac
bJ:
	gY = Fn11745(m, b+152, v, 0)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	dl = *(*int32)(unsafe.Add(a, uint32(b)+152))
	g0 = *(*int32)(unsafe.Add(a, uint32(dl)+12))
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	R = dl
	dm = g1
	dn = g0
	goto bK
bL:
	g3 = Fn11745(m, b+152, w, 0)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	dp = *(*int32)(unsafe.Add(a, uint32(b)+152))
	g5 = *(*int32)(unsafe.Add(a, uint32(dp)+12))
	dq = dp
	dr = g5
	goto bM
bN:
	ds = 16
	base.MemoryCopy(m, dq+dr+ds, do+ds, aX)
	goto bO
bP:
	g7 = Fn11745(m, b+152, aY, 0)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	du = *(*int32)(unsafe.Add(a, uint32(b)+152))
	g9 = *(*int32)(unsafe.Add(a, uint32(du)+12))
	dv = du
	dw = g9
	goto bQ
aa:
	hc = Fn11745(m, b+152, aZ, 0)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	dx = *(*int32)(unsafe.Add(a, uint32(b)+152))
	he = *(*int32)(unsafe.Add(a, uint32(dx)+12))
	a0 = dx
	dy = he
	goto ab
ae:
	hh = Fn11745(m, b+152, a5, 0)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	dB = *(*int32)(unsafe.Add(a, uint32(b)+152))
	hj = *(*int32)(unsafe.Add(a, uint32(dB)+12))
	dC = dB
	dD = hj
	goto af
ag:
	x = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if x == 0 {
		goto bR
	}
	dI = *(*int32)(unsafe.Add(a, uint32(x)+12))
	S = dI + 11
	hn = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(hn) <= uint32(S) {
		y = S
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = S
	dJ = x + dI
	ho = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(dJ)+23)) = ho
	je = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(dJ)+16)) = je
	a6 = x
	T = S
	a7 = k
bS:
	U = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	if U == 0 {
		a8 = a6
		W = T
		goto x
	}
	V = T + U
	ht = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(ht) <= uint32(V) {
		goto bT
	}
	dN = a6
	dO = T
bU:
	if U != 0 {
		goto bV
	}
bW:
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(dQ)+12)) = V
	a8 = dQ
	W = V
x:
	a9 = W + 4
	hx = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(hx) <= uint32(a9) {
		goto bX
	}
	dS = a8
	dT = W
bY:
	*(*int32)(unsafe.Add(a, uint32(dS+dT)+16)) = 175972384
	hB = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(hB)+12)) = a9
	dU = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if dU == 0 {
		goto c
	}
	A = dU
	goto ah
w:
	hp = Fn11745(m, b+144, y, 0)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+144))
	hr = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = y
	dK = *(*int32)(unsafe.Add(a, uint32(b)+152))
	dL = z + hr
	jf = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(dL)+16)) = jf
	hs = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(dL)+23)) = hs
	if dK == 0 {
		a8 = z
		W = y
		goto x
	}
	a6 = z
	T = y
	a7 = dK
	goto bS
bR:
	y = 11
	goto w
bT:
	hu = Fn11745(m, b+144, V, 0)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	dM = *(*int32)(unsafe.Add(a, uint32(b)+144))
	hw = *(*int32)(unsafe.Add(a, uint32(dM)+12))
	dN = dM
	dO = hw
	goto bU
bV:
	dP = 16
	base.MemoryCopy(m, dN+dO+dP, a7+dP, U)
	goto bW
bX:
	hy = Fn11745(m, b+144, a9, 0)
	a = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	dR = *(*int32)(unsafe.Add(a, uint32(b)+144))
	hA = *(*int32)(unsafe.Add(a, uint32(dR)+12))
	dS = dR
	dT = hA
	goto bY
m:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bg == 0 {
		goto bZ
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	bh = hQ
	d7 = bg
	goto ao
aj:
	d1 = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	bd = d1 + C
	hM = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(bd) < uint32(hM) {
		bf = bd
		d3 = bc
		d4 = d1
		goto al
	}
	be = bd
	goto ak
am:
	d5 = 16
	base.MemoryCopy(m, d3+d4+d5, bb+d5, C)
	goto an
bZ:
	bj = 4
	goto aq
b0:
	if bk&1 != 0 {
		goto n
	}
	goto at
e:
	en = p + 24
	if en != eg {
		p = en
		goto o
	}
	goto b0
ar:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bm == 0 {
		goto b1
	}
	eh = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	bn = eh + 17
	h2 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(bn) < uint32(h2) {
		bp = bm
		ej = bn
		ek = eh
		goto b2
	}
	bo = bn
b3:
	h3 = Fn11745(m, b+144, bo, 0)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	ei = *(*int32)(unsafe.Add(a, uint32(b)+144))
	h5 = *(*int32)(unsafe.Add(a, uint32(ei)+12))
	bp = ei
	ej = bo
	ek = h5
b2:
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = ej
	bq = bp + ek
	h6 = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	*(*uint8)(unsafe.Add(a, uint32(bq)+32)) = uint8(h6)
	jg = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(bq)+24)) = jg
	jh = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(bq)+16)) = jh
	goto as
b1:
	bo = 17
	goto b3
au:
	bt = 4
	goto aw
b4:
	aa = eC
	ab = bu
	goto f
az:
	aa = F
	ab = G
	goto f
q:
	eB = 1
	eC = F + eB
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	if eD != 0 {
		bv = bv + eB
		F = eC
		G = eD
		goto ay
	}
	goto b4
aA:
	bA = 0
	goto s
r:
	bA = base.B2i32(uint32(l) < uint32(l)) - base.B2i32(uint32(l) < uint32(l))
	goto s
aC:
	bz = 1
	eL = eI - bz
	if eL != 0 {
		bx = bx + bz
		by = by + bz
		eI = eL
		goto aB
	}
	goto r
aD:
	bD = 1
	goto aF
t:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bK == 0 {
		goto b5
	}
	iC = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	bL = iC
	eV = bK
	goto aL
aG:
	eP = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	bH = eP + H
	iy = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(bH) < uint32(iy) {
		bJ = bH
		eR = eP
		eS = bG
		goto aI
	}
	bI = bH
	goto aH
aJ:
	eT = 16
	base.MemoryCopy(m, eR+eS+eT, bF+eT, H)
	goto aK
b5:
	bN = 4
	goto aN
aO:
	bQ = 2
	goto aQ
aR:
	bT = f
	goto aS
u:
	q = Fn9490(m, i&-8+24)
	a = m.M
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = i
	*(*int64)(unsafe.Add(a, uint32(q))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	e6 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(i) < uint32(e6) {
		goto b6
	}
	e7 = e6
b7:
	e8 = e7 + 1
	if e8 != 0 {
		goto b8
	}
b9:
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if iX&64 != 0 {
		bS = q
		goto v
	}
	iY = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = iY - 1
	bS = q
	goto v
b6:
	e7 = i
	goto b7
b8:
	e9 = 16
	base.MemoryCopy(m, q+e9, f+e9, e8)
	goto b9
aT:
	fa = 6
	goto aU
}
func Fn12914(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h6, dZ, c, d0, b, u, x, d1, h7, h8, h9, ia, d2, aY, d3, aZ int32
	var a0, d4, ib, d5, H, a1, ic, a2, d6, a3, a4, d7, id, d8, I, ie int32
	var a5, d9, a6, a7, ea, ig, eb, J, ih, a8, ec, a9, ba, ed, ii, ee int32
	var K, ij, ik, il, ef, e, eg, eh, bb, ei, bc, bd, ej, im, ek, L int32
	var be, el, bf, bg, em, in, en, N, bh, eo, bi, bj, ep, io, eq, O int32
	var bk, er, bl, bm, es, ip, et, P, bn, eu, bo, bp, ev, iq, ew, Q int32
	var bq, ex, br, bs, ey, ir, ez, R, bt, eA, bu, bv, eB, is, eC, S int32
	var bw, eD, bx, by, eE, it, eF, T, iu, iv, iw, bz, eG, bA, bB, eH int32
	var ix, eI, U, bC, eJ, bD, bE, eK, iy, eL, V, bF, eM, bG, bH, eN int32
	var iz, eO, W, iA, iB, iC, bI, eP, bJ, bK, eQ, iD, eR, X, bL, eS int32
	var bM, bN, eT, iE, eU, Y, bO, eV, bP, bQ, eW, iF, eX, Z, iG, iH int32
	var iI, bR, eY, bS, bT, eZ, iJ, e0, aa, bU, e1, bV, bW, e2, iK, e3 int32
	var ab, bX, e4, bY, bZ, e5, iL, e6, ac, iM, iN, iO, b0, e7, b1, b2 int32
	var e8, iP, e9, ad, iQ, iR, s, iS, iT, ae, iU, iV, iW, iX, iY, iZ int32
	var i0, i1, i2, i3, i4, i5, b3, fa, b4, b5, fb, i6, fc, af, i7, i8 int32
	var i9, b6, fd, b7, b8, fe, ja, ff, ag, fg, jb, fh, b9, ah, jc, fi int32
	var jd, f, n, je, fj, jf, jg, jh, ai, ji, jj, jk, jl, jm, jn, jo int32
	var jp, jq, jr, js, jt, ju, jv, jw, y, jx, l, jy, jz, jA, jB, jC int32
	var jD, jE, jF, jG, jH, jI, jJ, jK, fk, ca, fl, jL, jM, cb, cc, cd int32
	var fm, jN, fn, z, fo, jO, fp, jP, p, jQ, fq, jR, jS, i, jT, fr int32
	var fs, jU, ft, jV, jW, jX, jY, jZ, j0, j1, fu, aj, j2, fv, ak, j3 int32
	var j4, j5, j6, fw, j7, ce, j8, fx, fy, j9, fz, ka, kb, kc, cf, fA int32
	var kd, fB, cg, ke, fC, fD, kf, fE, kg, kh, ki, kj, fF, ch, fG, al int32
	var kk, fH, ci, kl, km, kn, am, fI, fJ, fK, ko, fL, kp, kq, kr, ks int32
	var cj, fM, ck, cl, fN, kt, fO, an, A, ku, fP, kv, kw, B, kx, h int32
	var ky, kz, kA, kB, kC, kD, kE, kF, kG, kH, fQ, kI, fR, cm, ao, kJ int32
	var fS, kK, t, kL, fT, cn, fU, kM, kN, co, cp, cq, fV, kO, fW, C int32
	var fX, kP, cr, kQ, o, kR, fY, kS, kT, j, kU, cs, fZ, kV, f0, kW int32
	var kX, kY, kZ, k0, k1, k2, f1, ap, k3, f2, aq, k4, k5, k6, k7, f3 int32
	var k8, ct, k9, cu, f4, la, f5, lb, lc, ld, cv, cw, le, cx, lf, lg int32
	var lh, f6, cy, li, cz, f7, lj, f8, lk, ll, lm, ln, f9, ar, ga, gb int32
	var as, lo, gc, cA, gd, lp, lq, lr, at, ge, gf, gg, ls, gh, gi, au int32
	var lt, gj, q, gk, lu, lv, lw, cB, gl, cC, cD, gm, lx, gn, av, ly int32
	var cE, gp, cF, cG, gq, lz, gr, aw, gs, lA, gt, g, lB, lC, cH, gu int32
	var cI, cJ, gv, lD, gw, ax, gx, cK, gy, cL, cM, gz, lE, gA, ay, lF int32
	var gB, lG, cN, gC, cO, cP, gD, lH, gE, az, lI, cQ, gF, cR, cS, gG int32
	var lJ, gH, aA, r, lK, lL, lM, lN, lO, lP, gI, aB, gJ, lQ, gK, v int32
	var gL, gM, cT, gN, lR, D, aC, cU, cV, cW, gO, lS, gP, gQ, gR, cX int32
	var lT, lU, lV, lW, lX, lY, lZ, l2, l3, cY, gS, cZ, c0, gT, l4, gU int32
	var aD, l5, c1, gV, c2, c3, gW, l6, gX, aE, gY, c4, gZ, g0, k, l7 int32
	var l8, l9, ma, mb, mc, md, c5, g1, c6, c7, g2, me, g3, aF, c8, g4 int32
	var c9, da, g5, mf, g6, aG, E, mg, mh, mi, mj, F, mk, ml, mm, mn int32
	var mo, mp, mq, mr, ms, mt, g7, mu, g8, mv, aH, db, mw, mx, my, dc int32
	var mz, mA, mB, mC, mD, dd, g9, de, df, ha, mE, hb, aI, mF, mG, dg int32
	var hc, dh, di, hd, mH, he, aJ, dj, hf, dk, dl, hg, mI, hh, aK, dm int32
	var hi, dn, do, hj, mJ, hk, aL, mK, mL, hl, aM, mM, dp, mN, mO, mP int32
	var mQ, mR, dq, hm, dr, ds, hn, mS, ho, aN, hp, mT, dt, hq, du, dv int32
	var hr, mU, hs, aO, mV, ht, dw, hu, dx, dy, hv, mW, hw, aP, mX, dz int32
	var hx, dA, dB, hy, mY, hz, aQ, hA, hB, mZ, hC, m0, hD, dC, m1, dD int32
	var m2, dE, hE, dF, dG, hF, m3, hG, aR, m4, dH, hH, dI, dJ, hI, m5 int32
	var hJ, aS, hK, m6, m7, m8, dK, hL, dL, dM, hM, m9, hN, aT, dN, na int32
	var dO, nb, nc, hO, nd, ne, nf, ng, nh, ni, nj, nk, nl, nm, nn, no int32
	var np, nq, dP, hP, dQ, dR, hQ, nr, hR, aU, ns, hS, nt, dS, hT, dT int32
	var dU, hU, nu, hV, aV, aW, nv, hW, w, hX, nw, nx, ny, nz, hY, nA int32
	var nB, nC, nD, nE, hZ, h0, dV, h1, G, aX, h2, nF, nG, nH, nI, nJ int32
	var d, dW, h3, dX, h4, nK, nL int32
	var dY, h5 int64
	_, _, _, _, _, _, _, _, _, _ = j5, k6, mm, mr, mA, mF, mO, m6, nh, ny
	h6 = m.G0
	dZ = h6 - 16
	m.G0 = dZ
	c = l0
	d0 = l1
	b = l1
	u = 0
	x = dZ
	d1 = l0 + 120
	h7 = l0 + 104
k:
	if u != 0 {
		goto aP
	}
aQ:
	ia = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch ia - 1 {
	case 0:
		goto aR
	default:
		d = b
	case 2, 3:
		goto aS
	}
b:
	dW = b
aT:
	h3 = *(*int32)(unsafe.Add(a, uint32(dW)+24))
	if h3 != 0 {
		b = h3
		u = d
		goto k
	}
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+20))
	if d0 != dX {
		goto aU
	}
	h4 = 0
aV:
	if h4 != 0 {
		dW = dX
		goto aT
	}
	if d != 0 {
		goto aW
	}
aq:
	m.G0 = x + 16
	return
aP:
	Fn12516(m, u)
	a = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	Fn12477(m, u)
	a = m.M
	h9 = m.ExcPending
	if h9 == 0 {
		goto aQ
	}
a:
	return
h:
	Fn12912(m, c, b, 1032, 9312643, l, 0)
	a = m.M
	nF = m.ExcPending
	if nF != 0 {
		goto a
	}
	if f != 0 {
		goto aX
	}
aY:
	nI = *(*int32)(unsafe.Add(a, _consts[78]))
	m.T0[nI].(func(*base.Module, int32))(m, l)
	a = m.M
	nJ = m.ExcPending
	if nJ != 0 {
		goto a
	}
	d = b
	goto b
ar:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aX == 0 {
		d = G
		goto b
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	if 17 < uint32(h2) {
		b = aX
		u = G
		goto k
	}
	if int32(1)<<(uint(h2)%32)&131168 == 0 {
		b = aX
		u = G
		goto k
	}
	d = G
	goto b
l:
	G = 0
	goto ar
d:
	dS = *(*int32)(unsafe.Add(a, uint32(b)+8))
	hT = 8426889
	if dS == hT {
		goto aZ
	}
	if dS == 0 {
		goto a0
	}
	dT = dS
	dU = hT
a1:
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(dT))))
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(dU))))
	if hU != nu {
		goto a2
	}
	hV = 1
	if hU != 0 {
		dT = dT + hV
		dU = dU + hV
		goto a1
	}
	aV = 1
m:
	if aV == 0 {
		goto l
	}
	aW = Fn12551(m, b, 8528133)
	a = m.M
	nv = m.ExcPending
	if nv != 0 {
		goto a
	}
	hW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if hW != 0 {
		goto a3
	}
a4:
	if aW != 0 {
		goto a5
	}
a6:
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if hZ == 0 {
		d = b
		goto b
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if h0 == 0 {
		d = b
		goto b
	}
	dV = h0 + 48
a7:
	h1 = *(*int32)(unsafe.Add(a, uint32(dV)))
	if h1 != 0 {
		dV = h1
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(dV))) = hZ
	d = b
	goto b
n:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	hL = 8827883
	if dK == hL {
		goto a8
	}
	if dK == 0 {
		goto a9
	}
	dL = dK
	dM = hL
ba:
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(dL))))
	m9 = int32(*(*uint8)(unsafe.Add(a, uint32(dM))))
	if hM != m9 {
		goto bb
	}
	hN = 1
	if hM != 0 {
		dL = dL + hN
		dM = dM + hN
		goto ba
	}
	aT = 1
o:
	if aT == 0 {
		goto as
	}
	dN = Fn12523(m, b)
	a = m.M
	na = m.ExcPending
	if na != 0 {
		goto a
	}
	if dN == 0 {
		goto as
	}
	dO = Fn12465(m, dN, x+12)
	a = m.M
	nb = m.ExcPending
	if nb != 0 {
		goto a
	}
	if dO != 0 {
		goto bc
	}
bd:
	np = *(*int32)(unsafe.Add(a, _consts[78]))
	m.T0[np].(func(*base.Module, int32))(m, dN)
	a = m.M
	nq = m.ExcPending
	if nq != 0 {
		goto a
	}
as:
	dP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	hP = 8828327
	if dP == hP {
		goto be
	}
	if dP == 0 {
		goto bf
	}
	dQ = dP
	dR = hP
bg:
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(dQ))))
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(dR))))
	if hQ != nr {
		goto bh
	}
	hR = 1
	if hQ != 0 {
		dQ = dQ + hR
		dR = dR + hR
		goto bg
	}
	aU = 1
p:
	if aU == 0 {
		goto d
	}
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(c)+33)))
	if ns&2 == 0 {
		goto d
	}
	hS = 0
	Fn12912(m, c, b, 1085, 9306995, hS, hS)
	a = m.M
	nt = m.ExcPending
	if nt != 0 {
		goto a
	}
	goto d
at:
	Fn12914(m, c, b)
	a = m.M
	m8 = m.ExcPending
	if m8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = mT
	d = 0
	goto b
au:
	m6 = Fn12555(m, b, 8528133, 9357320)
	a = m.M
	m7 = m.ExcPending
	if m7 != 0 {
		goto a
	}
	goto n
aS:
	hD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if hD == 0 {
		goto av
	}
	dC = hD
bi:
	m1 = int32(*(*uint8)(unsafe.Add(a, uint32(dC))))
	switch m1 {
	case 0:
		goto av
	default:
		goto l
	case 9, 10, 13, 32:
		goto bj
	}
aR:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if d2 != 0 {
		goto bk
	}
bl:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if a1 == 0 {
		d = b
		goto b
	}
	ic = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if ic != 1 {
		d = b
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	d6 = 8827883
	if a2 == d6 {
		goto bm
	}
	if a2 == 0 {
		goto bn
	}
	a3 = a2
	a4 = d6
bo:
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	id = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if d7 != id {
		goto bp
	}
	d8 = 1
	if d7 != 0 {
		a3 = a3 + d8
		a4 = a4 + d8
		goto bo
	}
	I = 1
q:
	if I != 0 {
		goto aw
	}
	ie = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a5 = *(*int32)(unsafe.Add(a, uint32(ie)+8))
	d9 = 8784536
	if a5 == d9 {
		goto bq
	}
	if a5 == 0 {
		goto br
	}
	a6 = a5
	a7 = d9
bs:
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if ea != ig {
		goto bt
	}
	eb = 1
	if ea != 0 {
		a6 = a6 + eb
		a7 = a7 + eb
		goto bs
	}
	J = 1
r:
	if J != 0 {
		goto aw
	}
	ih = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(ih)+8))
	ec = 8700619
	if a8 == ec {
		goto bu
	}
	if a8 == 0 {
		goto bv
	}
	a9 = a8
	ba = ec
bw:
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if ed != ii {
		goto bx
	}
	ee = 1
	if ed != 0 {
		a9 = a9 + ee
		ba = ba + ee
		goto bw
	}
	K = 1
s:
	if K == 0 {
		d = b
		goto b
	}
aw:
	ij = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ik = *(*int32)(unsafe.Add(a, uint32(ij)+8))
	Fn12912(m, c, b, 1035, 9307384, ik, 0)
	a = m.M
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	d = b
	goto b
by:
	ef = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ef != 0 {
		goto bz
	}
bA:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fd = 8771872
	if b6 == fd {
		goto bB
	}
	if b6 == 0 {
		goto bC
	}
	b7 = b6
	b8 = fd
bD:
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	if fe != ja {
		goto bE
	}
	ff = 1
	if fe != 0 {
		b7 = b7 + ff
		b8 = b8 + ff
		goto bD
	}
	ag = 1
t:
	if ag != 0 {
		goto bF
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fM = 8851718
	if cj == fM {
		goto bG
	}
	if cj == 0 {
		goto bH
	}
	ck = cj
	cl = fM
bI:
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	if fN != kt {
		goto bJ
	}
	fO = 1
	if fN != 0 {
		ck = ck + fO
		cl = cl + fO
		goto bI
	}
	an = 1
u:
	if an != 0 {
		goto bK
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g1 = 8468804
	if c5 == g1 {
		goto bL
	}
	if c5 == 0 {
		goto bM
	}
	c6 = c5
	c7 = g1
bN:
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(c6))))
	me = int32(*(*uint8)(unsafe.Add(a, uint32(c7))))
	if g2 != me {
		goto bO
	}
	g3 = 1
	if g2 != 0 {
		c6 = c6 + g3
		c7 = c7 + g3
		goto bN
	}
	aF = 1
v:
	if aF == 0 {
		goto bP
	}
bQ:
	E = Fn12551(m, b, 8827883)
	a = m.M
	mg = m.ExcPending
	if mg != 0 {
		goto a
	}
	if E == 0 {
		goto d
	}
	mh = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if mh != 0 {
		goto bR
	}
	mt = *(*int32)(unsafe.Add(a, uint32(b)+36))
	g7 = Fn12508(m, b, mt, 8827883, E)
	a = m.M
	mu = m.ExcPending
	if mu != 0 {
		goto a
	}
	if g7 != 0 {
		aH = g7
		db = 0
		goto ax
	}
bS:
	g8 = 0
	Fn12912(m, c, b, 1008, 9305761, E, g8)
	a = m.M
	mv = m.ExcPending
	if mv != 0 {
		goto a
	}
	aH = g8
	db = 1
ax:
	Fn12554(m, b, 8827883)
	a = m.M
	mw = m.ExcPending
	if mw != 0 {
		goto a
	}
	mx = *(*int32)(unsafe.Add(a, _consts[78]))
	m.T0[mx].(func(*base.Module, int32))(m, E)
	a = m.M
	my = m.ExcPending
	if my != 0 {
		goto a
	}
	dc = Fn12551(m, b, 8528133)
	a = m.M
	mz = m.ExcPending
	if mz != 0 {
		goto a
	}
	if dc != 0 {
		goto bT
	}
	dd = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g9 = 8786714
	if dd == g9 {
		goto bU
	}
	if dd == 0 {
		goto bV
	}
	de = dd
	df = g9
bW:
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(de))))
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(df))))
	if ha != mE {
		goto bX
	}
	hb = 1
	if ha != 0 {
		de = de + hb
		df = df + hb
		goto bW
	}
	aI = 1
w:
	if aI == 0 {
		goto d
	}
	mF = Fn12555(m, aH, 8528133, 9357320)
	a = m.M
	mG = m.ExcPending
	if mG != 0 {
		goto a
	}
	goto d
bk:
	aY = *(*int32)(unsafe.Add(a, uint32(d2)+8))
	d3 = 9212014
	if aY == d3 {
		goto bY
	}
	if aY == 0 {
		goto bZ
	}
	aZ = aY
	a0 = d3
b0:
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if d4 != ib {
		goto b1
	}
	d5 = 1
	if d4 != 0 {
		aZ = aZ + d5
		a0 = a0 + d5
		goto b0
	}
	H = 1
x:
	if H != 0 {
		goto by
	}
	goto bl
bY:
	H = 1
	goto x
bZ:
	H = 0
	goto x
b1:
	H = 0
	goto x
bm:
	I = 1
	goto q
bn:
	I = 0
	goto q
bp:
	I = 0
	goto q
bq:
	J = 1
	goto r
br:
	J = 0
	goto r
bt:
	J = 0
	goto r
bu:
	K = 1
	goto s
bv:
	K = 0
	goto s
bx:
	K = 0
	goto s
bz:
	e = ef
b2:
	eg = *(*int32)(unsafe.Add(a, uint32(e)+24))
	eh = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if eh != 0 {
		goto b3
	}
b4:
	be = *(*int32)(unsafe.Add(a, uint32(e)+8))
	el = 8827883
	if be == el {
		goto b5
	}
	if be == 0 {
		goto b6
	}
	bf = be
	bg = el
b7:
	em = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	in = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if em != in {
		goto b8
	}
	en = 1
	if em != 0 {
		bf = bf + en
		bg = bg + en
		goto b7
	}
	N = 1
y:
	if N != 0 {
		goto b9
	}
	bz = *(*int32)(unsafe.Add(a, uint32(e)+8))
	eG = 8815075
	if bz == eG {
		goto ca
	}
	if bz == 0 {
		goto cb
	}
	bA = bz
	bB = eG
cc:
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if eH != ix {
		goto cd
	}
	eI = 1
	if eH != 0 {
		bA = bA + eI
		bB = bB + eI
		goto cc
	}
	U = 1
z:
	if U != 0 {
		goto ce
	}
	bI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	eP = 8771711
	if bI == eP {
		goto cf
	}
	if bI == 0 {
		goto cg
	}
	bJ = bI
	bK = eP
ch:
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	if eQ != iD {
		goto ci
	}
	eR = 1
	if eQ != 0 {
		bJ = bJ + eR
		bK = bK + eR
		goto ch
	}
	X = 1
A:
	if X != 0 {
		goto cj
	}
	bR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	eY = 8819684
	if bR == eY {
		goto ck
	}
	if bR == 0 {
		goto cl
	}
	bS = bR
	bT = eY
cm:
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	if eZ != iJ {
		goto cn
	}
	e0 = 1
	if eZ != 0 {
		bS = bS + e0
		bT = bT + e0
		goto cm
	}
	aa = 1
B:
	if aa != 0 {
		goto co
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	e7 = 8399916
	if b0 == e7 {
		goto cp
	}
	if b0 == 0 {
		goto cq
	}
	b1 = b0
	b2 = e7
cr:
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	if e8 != iP {
		goto cs
	}
	e9 = 1
	if e8 != 0 {
		b1 = b1 + e9
		b2 = b2 + e9
		goto cr
	}
	ad = 1
C:
	if ad != 0 {
		goto ct
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	fa = 8528133
	if b3 == fa {
		goto cu
	}
	if b3 == 0 {
		goto cv
	}
	b4 = b3
	b5 = fa
cw:
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	if fb != i6 {
		goto cx
	}
	fc = 1
	if fb != 0 {
		b4 = b4 + fc
		b5 = b5 + fc
		goto cw
	}
	af = 1
D:
	if af != 0 {
		goto c
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn12912(m, c, b, 1113, 9311821, i7, i8)
	a = m.M
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
c:
	if eg != 0 {
		e = eg
		goto b2
	}
	goto bA
b3:
	bb = *(*int32)(unsafe.Add(a, uint32(eh)+8))
	ei = 9212014
	if bb == ei {
		goto cy
	}
	if bb == 0 {
		goto cz
	}
	bc = bb
	bd = ei
cA:
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	im = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if ej != im {
		goto cB
	}
	ek = 1
	if ej != 0 {
		bc = bc + ek
		bd = bd + ek
		goto cA
	}
	L = 1
E:
	if L == 0 {
		goto c
	}
	goto b4
cy:
	L = 1
	goto E
cz:
	L = 0
	goto E
cB:
	L = 0
	goto E
b5:
	N = 1
	goto y
b6:
	N = 0
	goto y
b8:
	N = 0
	goto y
b9:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eo = 8468804
	if bh == eo {
		goto cC
	}
	if bh == 0 {
		goto cD
	}
	bi = bh
	bj = eo
cE:
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	io = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if ep != io {
		goto cF
	}
	eq = 1
	if ep != 0 {
		bi = bi + eq
		bj = bj + eq
		goto cE
	}
	O = 1
F:
	if O != 0 {
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+8))
	er = 8786714
	if bk == er {
		goto cG
	}
	if bk == 0 {
		goto cH
	}
	bl = bk
	bm = er
cI:
	es = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	if es != ip {
		goto cJ
	}
	et = 1
	if es != 0 {
		bl = bl + et
		bm = bm + et
		goto cI
	}
	P = 1
G:
	if P != 0 {
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eu = 8771772
	if bn == eu {
		goto cK
	}
	if bn == 0 {
		goto cL
	}
	bo = bn
	bp = eu
cM:
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	if ev != iq {
		goto cN
	}
	ew = 1
	if ev != 0 {
		bo = bo + ew
		bp = bp + ew
		goto cM
	}
	Q = 1
H:
	if Q != 0 {
		goto c
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ex = 8771843
	if bq == ex {
		goto cO
	}
	if bq == 0 {
		goto cP
	}
	br = bq
	bs = ex
cQ:
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	if ey != ir {
		goto cR
	}
	ez = 1
	if ey != 0 {
		br = br + ez
		bs = bs + ez
		goto cQ
	}
	R = 1
I:
	if R != 0 {
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eA = 8700619
	if bt == eA {
		goto cS
	}
	if bt == 0 {
		goto cT
	}
	bu = bt
	bv = eA
cU:
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	is = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	if eB != is {
		goto cV
	}
	eC = 1
	if eB != 0 {
		bu = bu + eC
		bv = bv + eC
		goto cU
	}
	S = 1
J:
	if S != 0 {
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eD = 8819635
	if bw == eD {
		goto cW
	}
	if bw == 0 {
		goto cX
	}
	bx = bw
	by = eD
cY:
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	it = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if eE != it {
		goto cZ
	}
	eF = 1
	if eE != 0 {
		bx = bx + eF
		by = by + eF
		goto cY
	}
	T = 1
K:
	if T != 0 {
		goto c
	}
	iu = *(*int32)(unsafe.Add(a, uint32(e)+8))
	iv = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn12912(m, c, b, 1034, 9311849, iu, iv)
	a = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	goto c
cC:
	O = 1
	goto F
cD:
	O = 0
	goto F
cF:
	O = 0
	goto F
cG:
	P = 1
	goto G
cH:
	P = 0
	goto G
cJ:
	P = 0
	goto G
cK:
	Q = 1
	goto H
cL:
	Q = 0
	goto H
cN:
	Q = 0
	goto H
cO:
	R = 1
	goto I
cP:
	R = 0
	goto I
cR:
	R = 0
	goto I
cS:
	S = 1
	goto J
cT:
	S = 0
	goto J
cV:
	S = 0
	goto J
cW:
	T = 1
	goto K
cX:
	T = 0
	goto K
cZ:
	T = 0
	goto K
ca:
	U = 1
	goto z
cb:
	U = 0
	goto z
cd:
	U = 0
	goto z
ce:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eJ = 8784536
	if bC == eJ {
		goto c0
	}
	if bC == 0 {
		goto c1
	}
	bD = bC
	bE = eJ
c2:
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	if eK != iy {
		goto c3
	}
	eL = 1
	if eK != 0 {
		bD = bD + eL
		bE = bE + eL
		goto c2
	}
	V = 1
L:
	if V != 0 {
		goto c
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eM = 8999763
	if bF == eM {
		goto c4
	}
	if bF == 0 {
		goto c5
	}
	bG = bF
	bH = eM
c6:
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	if eN != iz {
		goto c7
	}
	eO = 1
	if eN != 0 {
		bG = bG + eO
		bH = bH + eO
		goto c6
	}
	W = 1
M:
	if W != 0 {
		goto c
	}
	iA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	iB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn12912(m, c, b, 1034, 9311849, iA, iB)
	a = m.M
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	goto c
c0:
	V = 1
	goto L
c1:
	V = 0
	goto L
c3:
	V = 0
	goto L
c4:
	W = 1
	goto M
c5:
	W = 0
	goto M
c7:
	W = 0
	goto M
cf:
	X = 1
	goto A
cg:
	X = 0
	goto A
ci:
	X = 0
	goto A
cj:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eS = 8771872
	if bL == eS {
		goto c8
	}
	if bL == 0 {
		goto c9
	}
	bM = bL
	bN = eS
da:
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	if eT != iE {
		goto db
	}
	eU = 1
	if eT != 0 {
		bM = bM + eU
		bN = bN + eU
		goto da
	}
	Y = 1
N:
	if Y != 0 {
		goto c
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eV = 8851718
	if bO == eV {
		goto dc
	}
	if bO == 0 {
		goto dd
	}
	bP = bO
	bQ = eV
de:
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	if eW != iF {
		goto df
	}
	eX = 1
	if eW != 0 {
		bP = bP + eX
		bQ = bQ + eX
		goto de
	}
	Z = 1
O:
	if Z != 0 {
		goto c
	}
	iG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	iH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn12912(m, c, b, 1034, 9311849, iG, iH)
	a = m.M
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	goto c
c8:
	Y = 1
	goto N
c9:
	Y = 0
	goto N
db:
	Y = 0
	goto N
dc:
	Z = 1
	goto O
dd:
	Z = 0
	goto O
df:
	Z = 0
	goto O
ck:
	aa = 1
	goto B
cl:
	aa = 0
	goto B
cn:
	aa = 0
	goto B
co:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e1 = 8450529
	if bU == e1 {
		goto dg
	}
	if bU == 0 {
		goto dh
	}
	bV = bU
	bW = e1
di:
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	if e2 != iK {
		goto dj
	}
	e3 = 1
	if e2 != 0 {
		bV = bV + e3
		bW = bW + e3
		goto di
	}
	ab = 1
P:
	if ab != 0 {
		goto c
	}
	bX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e4 = 8819635
	if bX == e4 {
		goto dk
	}
	if bX == 0 {
		goto dl
	}
	bY = bX
	bZ = e4
dm:
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	if e5 != iL {
		goto dn
	}
	e6 = 1
	if e5 != 0 {
		bY = bY + e6
		bZ = bZ + e6
		goto dm
	}
	ac = 1
Q:
	if ac != 0 {
		goto c
	}
	iM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	iN = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn12912(m, c, b, 1034, 9311849, iM, iN)
	a = m.M
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	goto c
dg:
	ab = 1
	goto P
dh:
	ab = 0
	goto P
dj:
	ab = 0
	goto P
dk:
	ac = 1
	goto Q
dl:
	ac = 0
	goto Q
dn:
	ac = 0
	goto Q
cp:
	ad = 1
	goto C
cq:
	ad = 0
	goto C
cs:
	ad = 0
	goto C
ct:
	iQ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	iR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	s = Fn12489(m, iQ, iR, 1)
	a = m.M
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	if s == 0 {
		goto c
	}
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if iT == 0 {
		goto ay
	}
	ae = Fn12574(m, s)
	a = m.M
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	if ae == 0 {
		goto do
	}
	iX = *(*int32)(unsafe.Add(a, uint32(ae)))
	if iX == 0 {
		goto dp
	}
dq:
	i0 = *(*int32)(unsafe.Add(a, uint32(ae)+32))
	if i0 != 0 {
		goto dr
	}
ds:
	Fn12563(m, ae)
	a = m.M
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
ay:
	i4 = *(*int32)(unsafe.Add(a, _consts[78]))
	m.T0[i4].(func(*base.Module, int32))(m, s)
	a = m.M
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	goto c
do:
	iV = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Fn12912(m, c, b, 1050, 9313580, iV, s)
	a = m.M
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	goto ay
dp:
	iY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Fn12912(m, c, b, 1118, 9320370, iY, s)
	a = m.M
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	goto dq
dr:
	i1 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Fn12912(m, c, b, 1117, 9329626, i1, s)
	a = m.M
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	goto ds
cu:
	af = 1
	goto D
cv:
	af = 0
	goto D
cx:
	af = 0
	goto D
bB:
	ag = 1
	goto t
bC:
	ag = 0
	goto t
bE:
	ag = 0
	goto t
bF:
	fg = Fn12551(m, b, 8528133)
	a = m.M
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	if fg != 0 {
		f = fg
		goto R
	}
	fh = b
dt:
	b9 = 0
	ah = *(*int32)(unsafe.Add(a, uint32(fh)+20))
	if ah == b9 {
		f = b9
		goto R
	}
	jc = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	if jc != 1 {
		f = b9
		goto R
	}
	fi = Fn12551(m, ah, 8528133)
	a = m.M
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	if fi == 0 {
		fh = ah
		goto dt
	}
	f = fi
R:
	n = Fn12551(m, b, 8771711)
	a = m.M
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	if n == 0 {
		goto du
	}
	ai = Fn12574(m, n)
	a = m.M
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	if ai == 0 {
		goto dv
	}
	jo = *(*int32)(unsafe.Add(a, uint32(ai)+32))
	if jo != 0 {
		goto dw
	}
	Fn12563(m, ai)
	a = m.M
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	jw = *(*int32)(unsafe.Add(a, uint32(b)+32))
	y = Fn12539(m, jw, b)
	a = m.M
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	l = Fn12581(m, n, y)
	a = m.M
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
	if l == 0 {
		goto dx
	}
	jG = *(*int32)(unsafe.Add(a, _consts[78]))
	m.T0[jG].(func(*base.Module, int32))(m, n)
	a = m.M
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	if y != 0 {
		goto dy
	}
dz:
	jK = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if jK <= 0 {
		goto az
	}
	fk = 0
	ca = fk
	fl = fk
dA:
	jL = *(*int32)(unsafe.Add(a, uint32(c)+108))
	jM = *(*int32)(unsafe.Add(a, uint32(jL+ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(jM)+4))
	if cb == l {
		goto dB
	}
	if cb == 0 {
		goto dC
	}
	if l == 0 {
		goto dD
	}
	cc = cb
	cd = l
dE:
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	if fm != jN {
		goto dF
	}
	fn = 1
	if fm != 0 {
		cc = cc + fn
		cd = cd + fn
		goto dE
	}
	z = 1
i:
	if z == 0 {
		goto dG
	}
	fp = 0
	Fn12912(m, c, fp, 1033, 9311571, l, fp)
	a = m.M
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	goto h
du:
	fj = 0
	Fn12912(m, c, b, 1052, 9320926, fj, fj)
	a = m.M
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	if f == 0 {
		d = b
		goto b
	}
	jg = *(*int32)(unsafe.Add(a, _consts[78]))
	m.T0[jg].(func(*base.Module, int32))(m, f)
	a = m.M
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	d = b
	goto b
dv:
	Fn12912(m, c, b, 1041, 9312563, n, 0)
	a = m.M
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	if f != 0 {
		goto dH
	}
dI:
	jm = *(*int32)(unsafe.Add(a, _consts[78]))
	m.T0[jm].(func(*base.Module, int32))(m, n)
	a = m.M
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	d = b
	goto b
dH:
	jk = *(*int32)(unsafe.Add(a, _consts[78]))
	m.T0[jk].(func(*base.Module, int32))(m, f)
	a = m.M
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	goto dI
dw:
	Fn12912(m, c, b, 1041, 9312597, n, 0)
	a = m.M
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	if f != 0 {
		goto dJ
	}
dK:
	Fn12563(m, ai)
	a = m.M
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	jt = *(*int32)(unsafe.Add(a, _consts[78]))
	m.T0[jt].(func(*base.Module, int32))(m, n)
	a = m.M
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	d = b
	goto b
dJ:
	jq = *(*int32)(unsafe.Add(a, _consts[78]))
	m.T0[jq].(func(*base.Module, int32))(m, f)
	a = m.M
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	goto dK
dx:
	Fn12912(m, c, b, 1041, 9312521, n, 0)
	a = m.M
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	if f != 0 {
		goto dL
	}
dM:
	jC = *(*int32)(unsafe.Add(a, _consts[78]))
	m.T0[jC].(func(*base.Module, int32))(m, n)
	a = m.M
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	if y == 0 {
		d = b
		goto b
	}
	jE = *(*int32)(unsafe.Add(a, _consts[78]))
	m.T0[jE].(func(*base.Module, int32))(m, y)
	a = m.M
	jF = m.ExcPending
	if jF != 0 {
		goto a
	}
	d = b
	goto b
dL:
	jA = *(*int32)(unsafe.Add(a, _consts[78]))
	m.T0[jA].(func(*base.Module, int32))(m, f)
	a = m.M
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	goto dM
dy:
	jI = *(*int32)(unsafe.Add(a, _consts[78]))
	m.T0[jI].(func(*base.Module, int32))(m, y)
	a = m.M
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	goto dz
az:
	p = Fn12913(m, c, l)
	a = m.M
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	if p == 0 {
		goto dN
	}
	jS = *(*int32)(unsafe.Add(a, _consts[79]))
	i = m.T0[jS].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
	if i == 0 {
		goto dO
	}
	dY = 0
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = dY
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = dY
	*(*int64)(unsafe.Add(a, uint32(i))) = dY
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = p
	jZ = Fn12689(m, l)
	a = m.M
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = jZ
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 1
	j1 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(i))) = j1
	if f == 0 {
		goto S
	}
	if p == 0 {
		goto aA
	}
	fu = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if fu == 0 {
		goto aA
	}
	aj = fu
dP:
	j2 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if j2 == 1 {
		goto dQ
	}
	fv = *(*int32)(unsafe.Add(a, uint32(aj)+24))
	if fv != 0 {
		aj = fv
		goto dP
	}
aA:
	ak = 0
dR:
	if ak == 0 {
		goto S
	}
	j3 = Fn12549(m, ak, 8528133)
	a = m.M
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	if j3 != 0 {
		goto S
	}
	j5 = Fn12555(m, ak, 8528133, f)
	a = m.M
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
S:
	fw = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if fw != 0 {
		cf = fw
		goto aB
	}
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = 17179869184
	j7 = *(*int32)(unsafe.Add(a, _consts[79]))
	ce = m.T0[j7].(func(*base.Module, int32) int32)(m, 16)
	a = m.M
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = ce
	if ce != 0 {
		cf = ce
		goto aB
	}
	fx = 0
	fy = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if fy == fx {
		goto dS
	}
	fz = fx
dT:
	ka = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ka + 1
	kb = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn12269(m, fy, fz, kb, 18, 0)
	a = m.M
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
aC:
	if p == 0 {
		goto aD
	}
	fG = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if fG == 0 {
		goto aD
	}
	al = fG
dU:
	kk = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if kk == 1 {
		goto dV
	}
	fH = *(*int32)(unsafe.Add(a, uint32(al)+24))
	if fH != 0 {
		al = fH
		goto dU
	}
aD:
	ci = 0
dW:
	if ci == 0 {
		goto dX
	}
	Fn12914(m, c, ci)
	a = m.M
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if 0 < am {
		goto dY
	}
dZ:
	if f != 0 {
		goto d0
	}
d1:
	kr = *(*int32)(unsafe.Add(a, _consts[78]))
	m.T0[kr].(func(*base.Module, int32))(m, l)
	a = m.M
	ks = m.ExcPending
	if ks != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i
	goto d
dB:
	z = 1
	goto i
dC:
	z = 0
	goto i
dD:
	z = 0
	goto i
dF:
	z = 0
	goto i
dG:
	fo = fl + 1
	jO = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if fo < jO {
		ca = ca + 4
		fl = fo
		goto dA
	}
	goto az
dN:
	fq = 0
	Fn12912(m, c, fq, 1065, 9313437, l, fq)
	a = m.M
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	goto h
dO:
	fr = 0
	fs = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if fs == fr {
		goto d2
	}
	ft = fr
d3:
	jV = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = jV + 1
	jW = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn12269(m, fs, ft, jW, 18, 0)
	a = m.M
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	Fn12484(m, p)
	a = m.M
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	goto h
d2:
	jU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ft = jU
	goto d3
dQ:
	ak = aj
	goto dR
aB:
	fA = *(*int32)(unsafe.Add(a, uint32(c)+100))
	kd = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if kd <= fA {
		goto d4
	}
	fF = cf
	ch = fA
d5:
	*(*int32)(unsafe.Add(a, uint32(fF+ch<<2))) = i
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = ch + 1
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = i
	goto aC
dS:
	j9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fz = j9
	goto dT
d4:
	fB = 4
	cg = Fn12687(m, cf, fB, h7, fB)
	a = m.M
	ke = m.ExcPending
	if ke != 0 {
		goto a
	}
	if cg != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+108)) = cg
		kj = *(*int32)(unsafe.Add(a, uint32(c)+100))
		fF = cg
		ch = kj
		goto d5
	}
	fC = 0
	fD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if fD == fC {
		goto d6
	}
	fE = fC
d7:
	kg = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = kg + 1
	kh = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn12269(m, fD, fE, kh, 18, 0)
	a = m.M
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	goto aC
d6:
	kf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fE = kf
	goto d7
dV:
	ci = al
	goto dW
dX:
	kl = *(*int32)(unsafe.Add(a, uint32(c)+68))
	Fn12912(m, c, p, 1022, 9302421, kl, 0)
	a = m.M
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 0
	goto h
dY:
	fI = 1
	fJ = am - fI
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if am != fI {
		goto d8
	}
	fL = 0
d9:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = fL
	*(*int32)(unsafe.Add(a, uint32(fK+fJ<<2))) = 0
	goto dZ
d8:
	ko = *(*int32)(unsafe.Add(a, uint32(fK+am<<2-8)))
	fL = ko
	goto d9
d0:
	kp = *(*int32)(unsafe.Add(a, _consts[78]))
	m.T0[kp].(func(*base.Module, int32))(m, f)
	a = m.M
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
	goto d1
bG:
	an = 1
	goto u
bH:
	an = 0
	goto u
bJ:
	an = 0
	goto u
bK:
	A = Fn12551(m, b, 8771711)
	a = m.M
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
	if A == 0 {
		goto ea
	}
	kw = *(*int32)(unsafe.Add(a, uint32(b)+32))
	B = Fn12539(m, kw, b)
	a = m.M
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
	h = Fn12581(m, A, B)
	a = m.M
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	if h == 0 {
		goto eb
	}
	kE = *(*int32)(unsafe.Add(a, _consts[78]))
	m.T0[kE].(func(*base.Module, int32))(m, A)
	a = m.M
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	if B != 0 {
		goto ec
	}
ed:
	fQ = Fn12551(m, b, 8528133)
	a = m.M
	kI = m.ExcPending
	if kI != 0 {
		goto a
	}
	if fQ != 0 {
		t = fQ
		goto T
	}
	fR = b
ee:
	cm = 0
	ao = *(*int32)(unsafe.Add(a, uint32(fR)+20))
	if ao == cm {
		t = cm
		goto T
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if kJ != 1 {
		t = cm
		goto T
	}
	fS = Fn12551(m, ao, 8528133)
	a = m.M
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	if fS == 0 {
		fR = ao
		goto ee
	}
	t = fS
T:
	kL = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if kL <= 0 {
		goto aE
	}
	fT = 0
	cn = fT
	fU = fT
ef:
	kM = *(*int32)(unsafe.Add(a, uint32(c)+124))
	kN = *(*int32)(unsafe.Add(a, uint32(kM+cn)))
	co = *(*int32)(unsafe.Add(a, uint32(kN)+4))
	if co == h {
		goto eg
	}
	if co == 0 {
		goto eh
	}
	if h == 0 {
		goto ei
	}
	cp = co
	cq = h
ej:
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(cq))))
	if fV != kO {
		goto ek
	}
	fW = 1
	if fV != 0 {
		cp = cp + fW
		cq = cq + fW
		goto ej
	}
	C = 1
j:
	if C == 0 {
		goto el
	}
	cr = 0
	Fn12912(m, c, cr, 1044, 9311613, h, cr)
	a = m.M
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	k = cr
e:
	if t != 0 {
		goto em
	}
en:
	if k == 0 {
		goto eo
	}
	mc = *(*int32)(unsafe.Add(a, _consts[78]))
	m.T0[mc].(func(*base.Module, int32))(m, h)
	a = m.M
	md = m.ExcPending
	if md != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	goto d
ea:
	fP = 0
	Fn12912(m, c, b, 1052, 9320978, fP, fP)
	a = m.M
	kv = m.ExcPending
	if kv != 0 {
		goto a
	}
	d = b
	goto b
eb:
	Fn12912(m, c, b, 1041, 9313040, A, 0)
	a = m.M
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
	kA = *(*int32)(unsafe.Add(a, _consts[78]))
	m.T0[kA].(func(*base.Module, int32))(m, A)
	a = m.M
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	if B == 0 {
		d = b
		goto b
	}
	kC = *(*int32)(unsafe.Add(a, _consts[78]))
	m.T0[kC].(func(*base.Module, int32))(m, B)
	a = m.M
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	d = b
	goto b
ec:
	kG = *(*int32)(unsafe.Add(a, _consts[78]))
	m.T0[kG].(func(*base.Module, int32))(m, B)
	a = m.M
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
	goto ed
aE:
	o = Fn12913(m, c, h)
	a = m.M
	kR = m.ExcPending
	if kR != 0 {
		goto a
	}
	if o == 0 {
		goto ep
	}
	kT = *(*int32)(unsafe.Add(a, _consts[79]))
	j = m.T0[kT].(func(*base.Module, int32) int32)(m, 20)
	a = m.M
	kU = m.ExcPending
	if kU != 0 {
		goto a
	}
	if j == 0 {
		goto eq
	}
	h5 = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = h5
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = h5
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = o
	k0 = Fn12689(m, h)
	a = m.M
	k1 = m.ExcPending
	if k1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = k0
	k2 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = j
	*(*int32)(unsafe.Add(a, uint32(j))) = k2
	if t == 0 {
		goto U
	}
	if o == 0 {
		goto aF
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if f1 == 0 {
		goto aF
	}
	ap = f1
er:
	k3 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if k3 == 1 {
		goto es
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(ap)+24))
	if f2 != 0 {
		ap = f2
		goto er
	}
aF:
	aq = 0
et:
	if aq == 0 {
		goto U
	}
	k4 = Fn12549(m, aq, 8528133)
	a = m.M
	k5 = m.ExcPending
	if k5 != 0 {
		goto a
	}
	if k4 != 0 {
		goto U
	}
	k6 = Fn12555(m, aq, 8528133, t)
	a = m.M
	k7 = m.ExcPending
	if k7 != 0 {
		goto a
	}
U:
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if f3 != 0 {
		cv = f3
		goto aG
	}
	*(*int64)(unsafe.Add(a, uint32(c)+116)) = 17179869184
	k8 = *(*int32)(unsafe.Add(a, _consts[79]))
	ct = m.T0[k8].(func(*base.Module, int32) int32)(m, 16)
	a = m.M
	k9 = m.ExcPending
	if k9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = ct
	if ct != 0 {
		cv = ct
		goto aG
	}
	cu = 0
	f4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f4 == cu {
		goto eu
	}
	f5 = cu
ev:
	lb = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = lb + 1
	lc = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn12269(m, f4, f5, lc, 18, 0)
	a = m.M
	ld = m.ExcPending
	if ld != 0 {
		goto a
	}
	k = cu
	goto e
eg:
	C = 1
	goto j
eh:
	C = 0
	goto j
ei:
	C = 0
	goto j
ek:
	C = 0
	goto j
el:
	fX = fU + 1
	kP = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if fX < kP {
		cn = cn + 4
		fU = fX
		goto ef
	}
	goto aE
ep:
	fY = 0
	Fn12912(m, c, b, 1065, 9313437, h, fY)
	a = m.M
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	k = fY
	goto e
eq:
	cs = 0
	fZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if fZ == cs {
		goto ew
	}
	f0 = cs
ex:
	kW = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = kW + 1
	kX = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn12269(m, fZ, f0, kX, 18, 0)
	a = m.M
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	Fn12484(m, o)
	a = m.M
	kZ = m.ExcPending
	if kZ != 0 {
		goto a
	}
	k = cs
	goto e
ew:
	kV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f0 = kV
	goto ex
es:
	aq = ap
	goto et
aG:
	cw = *(*int32)(unsafe.Add(a, uint32(c)+116))
	le = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if le <= cw {
		goto ey
	}
	lh = *(*int32)(unsafe.Add(a, uint32(d1)))
	if lh <= cw {
		goto ez
	}
	f9 = cv
	ar = cw
eA:
	*(*int32)(unsafe.Add(a, uint32(f9+ar<<2))) = j
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = ar + 1
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = j
	ga = 0
	if ar < ga {
		k = ga
		goto e
	}
	if o == 0 {
		goto aH
	}
	gb = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if gb == 0 {
		goto aH
	}
	as = gb
eB:
	lo = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if lo == 1 {
		goto eC
	}
	gc = *(*int32)(unsafe.Add(a, uint32(as)+24))
	if gc != 0 {
		as = gc
		goto eB
	}
aH:
	cA = 0
eD:
	if cA == 0 {
		goto eE
	}
	Fn12914(m, c, cA)
	a = m.M
	lr = m.ExcPending
	if lr != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if 0 < at {
		goto eF
	}
eG:
	if o == 0 {
		goto aI
	}
	gi = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if gi == 0 {
		goto aI
	}
	au = gi
eH:
	lt = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if lt == 1 {
		goto eI
	}
	gj = *(*int32)(unsafe.Add(a, uint32(au)+24))
	if gj != 0 {
		au = gj
		goto eH
	}
aI:
	q = 0
eJ:
	if q == 0 {
		goto eK
	}
	lv = *(*int32)(unsafe.Add(a, uint32(q)+36))
	if lv == 0 {
		goto V
	}
	lw = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if lw != 1 {
		goto V
	}
	cB = *(*int32)(unsafe.Add(a, uint32(q)+8))
	gl = 8620760
	if cB == gl {
		goto eL
	}
	if cB == 0 {
		goto eM
	}
	cC = cB
	cD = gl
eN:
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(cC))))
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(cD))))
	if gm != lx {
		goto eO
	}
	gn = 1
	if gm != 0 {
		cC = cC + gn
		cD = cD + gn
		goto eN
	}
	av = 1
W:
	if av == 0 {
		goto V
	}
	ly = *(*int32)(unsafe.Add(a, uint32(q)+36))
	cE = *(*int32)(unsafe.Add(a, uint32(ly)+8))
	gp = 9212014
	if cE == gp {
		goto eP
	}
	if cE == 0 {
		goto eQ
	}
	cF = cE
	cG = gp
eR:
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(cF))))
	lz = int32(*(*uint8)(unsafe.Add(a, uint32(cG))))
	if gq != lz {
		goto eS
	}
	gr = 1
	if gq != 0 {
		cF = cF + gr
		cG = cG + gr
		goto eR
	}
	aw = 1
X:
	if aw != 0 {
		goto eT
	}
V:
	gs = 0
	Fn12912(m, c, b, 1038, 9316153, h, gs)
	a = m.M
	lA = m.ExcPending
	if lA != 0 {
		goto a
	}
	k = gs
	goto e
eu:
	la = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f5 = la
	goto ev
ey:
	cx = 0
	lf = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Fn12912(m, c, lf, 1065, 9325785, cx, cx)
	a = m.M
	lg = m.ExcPending
	if lg != 0 {
		goto a
	}
	k = cx
	goto e
ez:
	f6 = 4
	cy = Fn12687(m, cv, f6, d1, f6)
	a = m.M
	li = m.ExcPending
	if li != 0 {
		goto a
	}
	if cy != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+124)) = cy
		ln = *(*int32)(unsafe.Add(a, uint32(c)+116))
		f9 = cy
		ar = ln
		goto eA
	}
	cz = 0
	f7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f7 == cz {
		goto eU
	}
	f8 = cz
eV:
	lk = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = lk + 1
	ll = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn12269(m, f7, f8, ll, 18, 0)
	a = m.M
	lm = m.ExcPending
	if lm != 0 {
		goto a
	}
	k = cz
	goto e
eU:
	lj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f8 = lj
	goto eV
eC:
	cA = as
	goto eD
eE:
	gd = 0
	lp = *(*int32)(unsafe.Add(a, uint32(c)+68))
	Fn12912(m, c, o, 1022, 9302421, lp, gd)
	a = m.M
	lq = m.ExcPending
	if lq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 0
	k = gd
	goto e
eF:
	ge = 1
	gf = at - ge
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if at != ge {
		goto eW
	}
	gh = 0
eX:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = gh
	*(*int32)(unsafe.Add(a, uint32(gg+gf<<2))) = 0
	goto eG
eW:
	ls = *(*int32)(unsafe.Add(a, uint32(gg+at<<2-8)))
	gh = ls
	goto eX
eI:
	q = au
	goto eJ
eK:
	gk = 0
	Fn12912(m, c, b, 1022, 9310355, h, gk)
	a = m.M
	lu = m.ExcPending
	if lu != 0 {
		goto a
	}
	k = gk
	goto e
eT:
	gt = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if gt != 0 {
		goto eY
	}
eZ:
	k = j
	goto e
eL:
	av = 1
	goto W
eM:
	av = 0
	goto W
eO:
	av = 0
	goto W
eP:
	aw = 1
	goto X
eQ:
	aw = 0
	goto X
eS:
	aw = 0
	goto X
eY:
	g = gt
aJ:
	lB = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if lB == 0 {
		goto g
	}
	lC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if lC != 1 {
		goto f
	}
	cH = *(*int32)(unsafe.Add(a, uint32(g)+8))
	gu = 8450529
	if cH == gu {
		goto e0
	}
	if cH == 0 {
		goto e1
	}
	cI = cH
	cJ = gu
e2:
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(cI))))
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(cJ))))
	if gv != lD {
		goto e3
	}
	gw = 1
	if gv != 0 {
		cI = cI + gw
		cJ = cJ + gw
		goto e2
	}
	ax = 1
Y:
	gx = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if ax != 0 {
		goto e4
	}
	gB = gx
e5:
	if gB == 0 {
		goto g
	}
	lG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if lG != 1 {
		goto f
	}
	cN = *(*int32)(unsafe.Add(a, uint32(g)+8))
	gC = 8819635
	if cN == gC {
		goto e6
	}
	if cN == 0 {
		goto e7
	}
	cO = cN
	cP = gC
e8:
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(cO))))
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(cP))))
	if gD != lH {
		goto e9
	}
	gE = 1
	if gD != 0 {
		cO = cO + gE
		cP = cP + gE
		goto e8
	}
	az = 1
Z:
	if az == 0 {
		goto f
	}
	lI = *(*int32)(unsafe.Add(a, uint32(g)+36))
	cQ = *(*int32)(unsafe.Add(a, uint32(lI)+8))
	gF = 9212014
	if cQ == gF {
		goto fa
	}
	if cQ == 0 {
		goto fb
	}
	cR = cQ
	cS = gF
fc:
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	if gG != lJ {
		goto fd
	}
	gH = 1
	if gG != 0 {
		cR = cR + gH
		cS = cS + gH
		goto fc
	}
	aA = 1
aa:
	if aA == 0 {
		goto f
	}
	r = Fn12551(m, g, 8827883)
	a = m.M
	lK = m.ExcPending
	if lK != 0 {
		goto a
	}
	if r != 0 {
		goto fe
	}
	Fn12912(m, c, b, 1053, 9321965, h, 0)
	a = m.M
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
f:
	l2 = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if l2 == 0 {
		goto g
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if l3 != 1 {
		goto g
	}
	cY = *(*int32)(unsafe.Add(a, uint32(g)+8))
	gS = 8426889
	if cY == gS {
		goto ff
	}
	if cY == 0 {
		goto fg
	}
	cZ = cY
	c0 = gS
fh:
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	l4 = int32(*(*uint8)(unsafe.Add(a, uint32(c0))))
	if gT != l4 {
		goto fi
	}
	gU = 1
	if gT != 0 {
		cZ = cZ + gU
		c0 = c0 + gU
		goto fh
	}
	aD = 1
ab:
	if aD == 0 {
		goto g
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(g)+36))
	c1 = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	gV = 9212014
	if c1 == gV {
		goto fj
	}
	if c1 == 0 {
		goto fk
	}
	c2 = c1
	c3 = gV
fl:
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(c3))))
	if gW != l6 {
		goto fm
	}
	gX = 1
	if gW != 0 {
		c2 = c2 + gX
		c3 = c3 + gX
		goto fl
	}
	aE = 1
ac:
	if aE == 0 {
		goto g
	}
	gY = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if gY != 0 {
		g = gY
		goto aJ
	}
g:
	c4 = g
fn:
	gZ = *(*int32)(unsafe.Add(a, uint32(c4)+24))
	if gZ != 0 {
		g = gZ
		goto aJ
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(c4)+20))
	if g0 != b {
		c4 = g0
		goto fn
	}
	goto eZ
e0:
	ax = 1
	goto Y
e1:
	ax = 0
	goto Y
e3:
	ax = 0
	goto Y
fe:
	gI = 0
	if r == gI {
		goto ad
	}
	aB = gI
fo:
	gJ = r + aB
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(gJ))))
	gK = lQ - 9
	if 23 < uint32(gK) {
		goto aK
	}
	if int32(1)<<(uint(gK)%32)&8388627 == 0 {
		goto aK
	}
	aB = aB + 1
	goto fo
fp:
	lM = *(*int32)(unsafe.Add(a, uint32(q)+12))
	lN = Fn12952(m, lM, 0)
	a = m.M
	lO = m.ExcPending
	if lO != 0 {
		goto a
	}
	if lN != 0 {
		goto f
	}
	Fn12912(m, c, b, 1107, 9315979, h, 0)
	a = m.M
	lP = m.ExcPending
	if lP != 0 {
		goto a
	}
	goto f
e4:
	cK = *(*int32)(unsafe.Add(a, uint32(gx)+8))
	gy = 9212014
	if cK == gy {
		goto fq
	}
	if cK == 0 {
		goto fr
	}
	cL = cK
	cM = gy
fs:
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(cL))))
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(cM))))
	if gz != lE {
		goto ft
	}
	gA = 1
	if gz != 0 {
		cL = cL + gA
		cM = cM + gA
		goto fs
	}
	ay = 1
ae:
	if ay != 0 {
		goto fp
	}
	lF = *(*int32)(unsafe.Add(a, uint32(g)+36))
	gB = lF
	goto e5
fq:
	ay = 1
	goto ae
fr:
	ay = 0
	goto ae
ft:
	ay = 0
	goto ae
e6:
	az = 1
	goto Z
e7:
	az = 0
	goto Z
e9:
	az = 0
	goto Z
fa:
	aA = 1
	goto aa
fb:
	aA = 0
	goto aa
fd:
	aA = 0
	goto aa
fu:
	lU = *(*int32)(unsafe.Add(a, uint32(q)+12))
	lV = Fn12952(m, lU, r)
	a = m.M
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	if lV == 0 {
		goto fv
	}
fw:
	lY = *(*int32)(unsafe.Add(a, _consts[78]))
	m.T0[lY].(func(*base.Module, int32))(m, r)
	a = m.M
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	goto f
ad:
	goto fu
fx:
	if aB == 0 {
		goto fy
	}
	D = r
	aC = gJ
fz:
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	switch cU {
	case 0:
		cX = D
		goto af
	default:
		gP = cU
		gQ = aC
	case 9, 10, 13, 32:
		goto fA
	}
fB:
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(gP)
	gR = 1
	D = D + gR
	aC = gQ + gR
	goto fz
aK:
	goto fx
af:
	lT = 0
	*(*uint8)(unsafe.Add(a, uint32(cX))) = uint8(lT)
	goto ad
fy:
	v = r
aL:
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	switch gL {
	case 0:
		goto ad
	default:
	case 9, 10, 13, 32:
		goto fC
	}
	v = v + 1
	goto aL
fC:
	gM = gL
	cT = v
fD:
	switch gM & 255 {
	case 0:
		cX = v
		goto af
	default:
	case 9, 10, 13, 32:
		goto fE
	}
	v = cT
	goto aL
fE:
	gN = cT + 1
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(gN))))
	gM = lR
	cT = gN
	goto fD
fA:
	cV = cU
	cW = aC
fF:
	switch cV & 255 {
	case 0:
		cX = D
		goto af
	default:
		gP = cV
		gQ = cW
		goto fB
	case 9, 10, 13, 32:
	}
	gO = cW + 1
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(gO))))
	cV = lS
	cW = gO
	goto fF
fv:
	Fn12912(m, c, b, 1013, 9316044, h, r)
	a = m.M
	lX = m.ExcPending
	if lX != 0 {
		goto a
	}
	goto fw
ff:
	aD = 1
	goto ab
fg:
	aD = 0
	goto ab
fi:
	aD = 0
	goto ab
fj:
	aE = 1
	goto ac
fk:
	aE = 0
	goto ac
fm:
	aE = 0
	goto ac
em:
	l7 = *(*int32)(unsafe.Add(a, _consts[78]))
	m.T0[l7].(func(*base.Module, int32))(m, t)
	a = m.M
	l8 = m.ExcPending
	if l8 != 0 {
		goto a
	}
	goto en
eo:
	Fn12912(m, c, b, 1043, 9313078, h, 0)
	a = m.M
	l9 = m.ExcPending
	if l9 != 0 {
		goto a
	}
	ma = *(*int32)(unsafe.Add(a, _consts[78]))
	m.T0[ma].(func(*base.Module, int32))(m, h)
	a = m.M
	mb = m.ExcPending
	if mb != 0 {
		goto a
	}
	d = b
	goto b
fG:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	hc = 8827883
	if dg == hc {
		goto fH
	}
	if dg == 0 {
		goto fI
	}
	dh = dg
	di = hc
fJ:
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(dh))))
	mH = int32(*(*uint8)(unsafe.Add(a, uint32(di))))
	if hd != mH {
		goto fK
	}
	he = 1
	if hd != 0 {
		dh = dh + he
		di = di + he
		goto fJ
	}
	aJ = 1
ag:
	if aJ != 0 {
		goto aM
	}
	dj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	hf = 8828327
	if dj == hf {
		goto fL
	}
	if dj == 0 {
		goto fM
	}
	dk = dj
	dl = hf
fN:
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(dk))))
	mI = int32(*(*uint8)(unsafe.Add(a, uint32(dl))))
	if hg != mI {
		goto fO
	}
	hh = 1
	if hg != 0 {
		dk = dk + hh
		dl = dl + hh
		goto fN
	}
	aK = 1
ah:
	if aK != 0 {
		goto aM
	}
	dm = *(*int32)(unsafe.Add(a, uint32(b)+8))
	hi = 8784536
	if dm == hi {
		goto fP
	}
	if dm == 0 {
		goto fQ
	}
	dn = dm
	do = hi
fR:
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(dn))))
	mJ = int32(*(*uint8)(unsafe.Add(a, uint32(do))))
	if hj != mJ {
		goto fS
	}
	hk = 1
	if hj != 0 {
		dn = dn + hk
		do = do + hk
		goto fR
	}
	aL = 1
ai:
	if aL == 0 {
		goto fT
	}
aM:
	mK = Fn12549(m, b, 8528133)
	a = m.M
	mL = m.ExcPending
	if mL != 0 {
		goto a
	}
	if mK != 0 {
		goto n
	}
	hl = b
fU:
	aM = *(*int32)(unsafe.Add(a, uint32(hl)+20))
	if aM == 0 {
		goto au
	}
	mM = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	if mM != 1 {
		goto au
	}
	dp = Fn12551(m, aM, 8528133)
	a = m.M
	mN = m.ExcPending
	if mN != 0 {
		goto a
	}
	if dp == 0 {
		hl = aM
		goto fU
	}
	mO = Fn12555(m, b, 8528133, dp)
	a = m.M
	mP = m.ExcPending
	if mP != 0 {
		goto a
	}
	mQ = *(*int32)(unsafe.Add(a, _consts[78]))
	m.T0[mQ].(func(*base.Module, int32))(m, dp)
	a = m.M
	mR = m.ExcPending
	if mR != 0 {
		goto a
	}
	goto n
bL:
	aF = 1
	goto v
bM:
	aF = 0
	goto v
bO:
	aF = 0
	goto v
bP:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g4 = 8786714
	if c8 == g4 {
		goto fV
	}
	if c8 == 0 {
		goto fW
	}
	c9 = c8
	da = g4
fX:
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(c9))))
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(da))))
	if g5 != mf {
		goto fY
	}
	g6 = 1
	if g5 != 0 {
		c9 = c9 + g6
		da = da + g6
		goto fX
	}
	aG = 1
aj:
	if aG == 0 {
		goto fG
	}
	goto bQ
fV:
	aG = 1
	goto aj
fW:
	aG = 0
	goto aj
fY:
	aG = 0
	goto aj
bR:
	mi = *(*int32)(unsafe.Add(a, uint32(b)+32))
	mj = *(*int32)(unsafe.Add(a, uint32(b)+36))
	F = Fn12496(m, mi, mj, 8827883, 0)
	a = m.M
	mk = m.ExcPending
	if mk != 0 {
		goto a
	}
	if F == 0 {
		goto bS
	}
	ml = *(*int32)(unsafe.Add(a, uint32(b)+12))
	mm = Fn12512(m, ml, F)
	a = m.M
	mn = m.ExcPending
	if mn != 0 {
		goto a
	}
	mo = *(*int32)(unsafe.Add(a, uint32(F)+32))
	mp = Fn12486(m, mo, E)
	a = m.M
	mq = m.ExcPending
	if mq != 0 {
		goto a
	}
	mr = Fn12514(m, F, mp)
	a = m.M
	ms = m.ExcPending
	if ms != 0 {
		goto a
	}
	aH = F
	db = 0
	goto ax
bT:
	if db == 0 {
		goto fZ
	}
f0:
	mC = *(*int32)(unsafe.Add(a, _consts[78]))
	m.T0[mC].(func(*base.Module, int32))(m, dc)
	a = m.M
	mD = m.ExcPending
	if mD != 0 {
		goto a
	}
	goto d
fZ:
	mA = Fn12555(m, aH, 8528133, dc)
	a = m.M
	mB = m.ExcPending
	if mB != 0 {
		goto a
	}
	goto f0
bU:
	aI = 1
	goto w
bV:
	aI = 0
	goto w
bX:
	aI = 0
	goto w
fT:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	hm = 8453942
	if dq == hm {
		goto f1
	}
	if dq == 0 {
		goto f2
	}
	dr = dq
	ds = hm
f3:
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(dr))))
	mS = int32(*(*uint8)(unsafe.Add(a, uint32(ds))))
	if hn != mS {
		goto f4
	}
	ho = 1
	if hn != 0 {
		dr = dr + ho
		ds = ds + ho
		goto f3
	}
	aN = 1
ak:
	if d0 == b {
		goto aN
	}
	if aN == 0 {
		goto aN
	}
	hp = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if hp == 0 {
		goto d
	}
	mT = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dt = *(*int32)(unsafe.Add(a, uint32(hp)+8))
	hq = 8828052
	if dt == hq {
		goto f5
	}
	if dt == 0 {
		goto f6
	}
	du = dt
	dv = hq
f7:
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(du))))
	mU = int32(*(*uint8)(unsafe.Add(a, uint32(dv))))
	if hr != mU {
		goto f8
	}
	hs = 1
	if hr != 0 {
		du = du + hs
		dv = dv + hs
		goto f7
	}
	aO = 1
al:
	if aO != 0 {
		goto f9
	}
	ht = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ht == 0 {
		goto d
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ht)+8))
	hu = 8828327
	if dw == hu {
		goto ga
	}
	if dw == 0 {
		goto gb
	}
	dx = dw
	dy = hu
gc:
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(dx))))
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(dy))))
	if hv != mW {
		goto gd
	}
	hw = 1
	if hv != 0 {
		dx = dx + hw
		dy = dy + hw
		goto gc
	}
	aP = 1
am:
	if aP == 0 {
		goto d
	}
	mX = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = mX | 512
	goto at
fH:
	aJ = 1
	goto ag
fI:
	aJ = 0
	goto ag
fK:
	aJ = 0
	goto ag
fL:
	aK = 1
	goto ah
fM:
	aK = 0
	goto ah
fO:
	aK = 0
	goto ah
fP:
	aL = 1
	goto ai
fQ:
	aL = 0
	goto ai
fS:
	aL = 0
	goto ai
f1:
	aN = 1
	goto ak
f2:
	aN = 0
	goto ak
f4:
	aN = 0
	goto ak
aN:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+8))
	hx = 8828052
	if dz == hx {
		goto ge
	}
	if dz == 0 {
		goto gf
	}
	dA = dz
	dB = hx
gg:
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(dA))))
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(dB))))
	if hy != mY {
		goto gh
	}
	hz = 1
	if hy != 0 {
		dA = dA + hz
		dB = dB + hz
		goto gg
	}
	aQ = 1
an:
	if aQ == 0 {
		goto d
	}
	hA = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if hA&256 != 0 {
		goto gi
	}
	if hA&512 == 0 {
		goto d
	}
	hC = 0
	Fn12912(m, c, b, 1084, 9306945, hC, hC)
	a = m.M
	m0 = m.ExcPending
	if m0 != 0 {
		goto a
	}
	goto d
f5:
	aO = 1
	goto al
f6:
	aO = 0
	goto al
f8:
	aO = 0
	goto al
f9:
	mV = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = mV | 256
	goto at
ga:
	aP = 1
	goto am
gb:
	aP = 0
	goto am
gd:
	aP = 0
	goto am
ge:
	aQ = 1
	goto an
gf:
	aQ = 0
	goto an
gh:
	aQ = 0
	goto an
gi:
	hB = 0
	Fn12912(m, c, b, 1066, 9306894, hB, hB)
	a = m.M
	mZ = m.ExcPending
	if mZ != 0 {
		goto a
	}
	goto d
av:
	dD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if dD == 0 {
		d = b
		goto b
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(dD)+4))
	if m2 != 1 {
		d = b
		goto b
	}
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+8))
	hE = 8784536
	if dE == hE {
		goto gj
	}
	if dE == 0 {
		goto gk
	}
	dF = dE
	dG = hE
gl:
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(dF))))
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(dG))))
	if hF != m3 {
		goto gm
	}
	hG = 1
	if hF != 0 {
		dF = dF + hG
		dG = dG + hG
		goto gl
	}
	aR = 1
ao:
	if aR != 0 {
		goto l
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dH = *(*int32)(unsafe.Add(a, uint32(m4)+8))
	hH = 8700619
	if dH == hH {
		goto gn
	}
	if dH == 0 {
		goto gp
	}
	dI = dH
	dJ = hH
gq:
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(dI))))
	m5 = int32(*(*uint8)(unsafe.Add(a, uint32(dJ))))
	if hI != m5 {
		goto gr
	}
	hJ = 1
	if hI != 0 {
		dI = dI + hJ
		dJ = dJ + hJ
		goto gq
	}
	aS = 1
ap:
	if aS != 0 {
		goto gs
	}
	hK = b
gt:
	G = hK
	goto ar
bj:
	dC = dC + 1
	goto bi
gj:
	aR = 1
	goto ao
gk:
	aR = 0
	goto ao
gm:
	aR = 0
	goto ao
gn:
	aS = 1
	goto ap
gp:
	aS = 0
	goto ap
gr:
	aS = 0
	goto ap
gs:
	hK = 0
	goto gt
a8:
	aT = 1
	goto o
a9:
	aT = 0
	goto o
bb:
	aT = 0
	goto o
bc:
	nc = *(*int32)(unsafe.Add(a, uint32(x)+12))
	hO = Fn12546(m, b, nc)
	a = m.M
	nd = m.ExcPending
	if nd != 0 {
		goto a
	}
	if hO == 0 {
		goto gu
	}
	ng = *(*int32)(unsafe.Add(a, uint32(hO)+8))
	nh = Fn12555(m, b, 8528133, ng)
	a = m.M
	ni = m.ExcPending
	if ni != 0 {
		goto a
	}
	Fn12540(m, b, dO)
	a = m.M
	nj = m.ExcPending
	if nj != 0 {
		goto a
	}
gv:
	nk = *(*int32)(unsafe.Add(a, _consts[78]))
	m.T0[nk].(func(*base.Module, int32))(m, dO)
	a = m.M
	nl = m.ExcPending
	if nl != 0 {
		goto a
	}
	nm = *(*int32)(unsafe.Add(a, uint32(x)+12))
	nn = *(*int32)(unsafe.Add(a, _consts[78]))
	m.T0[nn].(func(*base.Module, int32))(m, nm)
	a = m.M
	no = m.ExcPending
	if no != 0 {
		goto a
	}
	goto bd
gu:
	ne = *(*int32)(unsafe.Add(a, uint32(x)+12))
	Fn12912(m, c, b, 1097, 9310619, ne, 0)
	a = m.M
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
	goto gv
be:
	aU = 1
	goto p
bf:
	aU = 0
	goto p
bh:
	aU = 0
	goto p
aZ:
	aV = 1
	goto m
a0:
	aV = 0
	goto m
a2:
	aV = 0
	goto m
a3:
	w = hW
	hX = b
gw:
	if aW == 0 {
		goto aO
	}
	nw = Fn12549(m, w, 8528133)
	a = m.M
	nx = m.ExcPending
	if nx != 0 {
		goto a
	}
	if nw != 0 {
		goto aO
	}
	ny = Fn12555(m, w, 8528133, aW)
	a = m.M
	nz = m.ExcPending
	if nz != 0 {
		goto a
	}
aO:
	hY = *(*int32)(unsafe.Add(a, uint32(w)+24))
	Fn12516(m, w)
	a = m.M
	nA = m.ExcPending
	if nA != 0 {
		goto a
	}
	nB = Fn12509(m, hX, w)
	a = m.M
	nC = m.ExcPending
	if nC != 0 {
		goto a
	}
	if hY != 0 {
		w = hY
		hX = nB
		goto gw
	}
	goto a4
a5:
	nD = *(*int32)(unsafe.Add(a, _consts[78]))
	m.T0[nD].(func(*base.Module, int32))(m, aW)
	a = m.M
	nE = m.ExcPending
	if nE != 0 {
		goto a
	}
	goto a6
aX:
	nG = *(*int32)(unsafe.Add(a, _consts[78]))
	m.T0[nG].(func(*base.Module, int32))(m, f)
	a = m.M
	nH = m.ExcPending
	if nH != 0 {
		goto a
	}
	goto aY
aU:
	h4 = dX
	goto aV
aW:
	Fn12516(m, d)
	a = m.M
	nK = m.ExcPending
	if nK != 0 {
		goto a
	}
	Fn12477(m, d)
	a = m.M
	nL = m.ExcPending
	if nL != 0 {
		goto a
	}
	goto aq
	goto aq
}
func Fn15014(m *base.Module) int32 {
	a := m.M
	var d, i, j, k, e, l, n, o, f, b, p, q, r, g, s, t int32
	var u, v, w, x, y, z, A, h, c int32
	_, _, _ = q, x, z
	d = 0
	i = *(*int32)(unsafe.Add(a, _consts[80]))
	j = Fn15883(m, 262144)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		c = d
		goto b
	}
	e = Fn16098(m, 3, 1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	switch e + 1 {
	case 0:
		c = d
		goto b
	case 1:
		goto d
	default:
		h = e
	}
e:
	*(*int32)(unsafe.Add(a, _consts[80])) = i
	c = h
b:
	return c
a:
	return 0
d:
	n = Fn16101(m, 3, 1, -1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		c = d
		goto b
	}
	f = 0
	b = Fn15906(m, 584, f, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if b == 0 {
		goto f
	}
	g = 0
	s = Fn15904(m, g, g, 9780)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto g
	}
c:
	Fn15008(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn16101(m, 3, 1, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return 0
f:
	q = Fn16101(m, 3, 1, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return 0
h:
	z = Fn15883(m, 2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	h = b
	goto e
g:
	u = Fn16101(m, 3, 1, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto h
	}
	goto c
	goto c
}
func Fn15026(m *base.Module) {
	a := m.M
	var k, l, c, n, o, d, p, q, e, h, r, i, s, f, j, b int32
	var g, t, u, v, w, x int32
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < 0 {
		goto b
	}
	c = Fn15014(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
d:
	x = m.G0
	m.G0 = x + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	o = *(*int32)(unsafe.Add(a, uint32(c)+576))
	d = base.I32_rem_s(o+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(c)+576)) = d
	p = *(*int32)(unsafe.Add(a, uint32(c)+580))
	if p == d {
		goto e
	}
f:
	e = c + d<<2
	h = e + 192
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e)+320)))
	if r&1 != 0 {
		goto g
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = f
	*(*int32)(unsafe.Add(a, uint32(e)+256)) = f
	j = f
h:
	*(*int32)(unsafe.Add(a, uint32(e+320))) = j
i:
	b = c + d<<2
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = -1
	t = *(*int32)(unsafe.Add(a, uint32(b)+384))
	Fn15908(m, t, 8745591, 109)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(b)+512))
	Fn15908(m, v, 8745591, 111)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = 0
	goto d
e:
	q = base.I32_rem_s(base.I32_extend8_s(d+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(c)+580)) = q
	goto f
g:
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if i == 0 {
		goto i
	}
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(s)
	j = 1
	goto h
}
func Fn15027(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aD, aE, h, aF, I, J, aG, aH, K, aI, aJ, L, b, aK, aL, N int32
	var O, P, r, Q, R, S, s, T, t, U, u, V, W, d, f, i int32
	var X, Y, Z, v, aa, ab, w, j, ac, x, k, l, y, ad, ae, af int32
	var ag, z, aM, aN, ah, aO, aP, ai, c, aQ, aR, aj, ak, al, A, am int32
	var an, ao, B, ap, C, aq, D, ar, as, e, g, n, at, au, av, E int32
	var aw, ax, F, o, ay, G, p, q, H, az, aA, aB, aC, aS int32
	aD = m.G0
	m.G0 = aD - 32
	aE = m.G0
	if aE < 0 {
		goto j
	}
	h = Fn15014(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if h == 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)+576))
	J = h + I<<2
	aG = *(*int32)(unsafe.Add(a, uint32(J)+384))
	Fn15908(m, aG, 8745591, 73)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	K = J + 384
	if l0 != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
g:
	z = h + I<<2
	*(*int32)(unsafe.Add(a, uint32(z)+448)) = l1
	aM = *(*int32)(unsafe.Add(a, uint32(z)+512))
	Fn15908(m, aM, 8745591, 83)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	ah = z + 512
	if l2 != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
o:
	aS = m.G0
	m.G0 = aS + 32
	return
j:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	goto o
a:
	return
p:
	aJ = Fn28022(m, l0)
	a = m.M
	L = 0
	b = Fn15905(m, aJ+1, L, L)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = b
	if b == 0 {
		goto g
	}
	if (l0^b)&3 != 0 {
		goto q
	}
	if l0&3 == 0 {
		d = l0
		f = b
		goto d
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(N)
	if N == 0 {
		goto b
	}
	O = 1
	P = b + O
	r = l0 + O
	if r&3 == 0 {
		goto r
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(Q)
	if Q == 0 {
		goto b
	}
	R = 2
	S = b + R
	s = l0 + R
	if s&3 == 0 {
		goto s
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(T)
	if T == 0 {
		goto b
	}
	t = 3
	U = b + t
	u = l0 + t
	if u&t == 0 {
		goto t
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(V)
	if V == 0 {
		goto b
	}
	W = 4
	d = l0 + W
	f = b + W
d:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	X = -2139062144
	if (16843008-i|i)&X != X {
		x = d
		k = i
		l = f
		goto h
	}
	Y = d
	Z = i
	v = f
u:
	*(*int32)(unsafe.Add(a, uint32(v))) = Z
	aa = 4
	ab = v + aa
	w = Y + aa
	j = *(*int32)(unsafe.Add(a, uint32(w)))
	ac = -2139062144
	if (16843008-j|j)&ac == ac {
		Y = w
		Z = j
		v = ab
		goto u
	}
	x = w
	k = j
	l = ab
h:
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(k)
	if k&255 == 0 {
		goto b
	}
	y = x + 1
	ad = l
v:
	ae = 1
	af = ad + ae
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(ag)
	if ag != 0 {
		y = y + ae
		ad = af
		goto v
	}
b:
	goto g
k:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aI != 0 {
		goto p
	}
	goto l
q:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	x = l0
	k = aL
	l = b
	goto h
r:
	d = r
	f = P
	goto d
s:
	d = s
	f = S
	goto d
t:
	d = u
	f = U
	goto d
w:
	aP = Fn28022(m, l2)
	a = m.M
	ai = 0
	c = Fn15905(m, aP+1, ai, ai)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = c
	if c == 0 {
		goto f
	}
	if (l2^c)&3 != 0 {
		goto x
	}
	if l2&3 == 0 {
		e = l2
		g = c
		goto e
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(aj)
	if aj == 0 {
		goto c
	}
	ak = 1
	al = c + ak
	A = l2 + ak
	if A&3 == 0 {
		goto y
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(am)
	if am == 0 {
		goto c
	}
	an = 2
	ao = c + an
	B = l2 + an
	if B&3 == 0 {
		goto z
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(ap)
	if ap == 0 {
		goto c
	}
	C = 3
	aq = c + C
	D = l2 + C
	if D&C == 0 {
		goto A
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(ar)
	if ar == 0 {
		goto c
	}
	as = 4
	e = l2 + as
	g = c + as
e:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	at = -2139062144
	if (16843008-n|n)&at != at {
		G = e
		p = n
		q = g
		goto i
	}
	au = e
	av = n
	E = g
B:
	*(*int32)(unsafe.Add(a, uint32(E))) = av
	aw = 4
	ax = E + aw
	F = au + aw
	o = *(*int32)(unsafe.Add(a, uint32(F)))
	ay = -2139062144
	if (16843008-o|o)&ay == ay {
		au = F
		av = o
		E = ax
		goto B
	}
	G = F
	p = o
	q = ax
i:
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(p)
	if p&255 == 0 {
		goto c
	}
	H = G + 1
	az = q
C:
	aA = 1
	aB = az + aA
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	*(*uint8)(unsafe.Add(a, uint32(aB))) = uint8(aC)
	if aC != 0 {
		H = H + aA
		az = aB
		goto C
	}
c:
	goto f
m:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if aO != 0 {
		goto w
	}
	goto n
x:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	G = l2
	p = aR
	q = c
	goto i
y:
	e = A
	g = al
	goto e
z:
	e = B
	g = ao
	goto e
A:
	e = D
	g = aq
	goto e
}
func Fn15028(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var c, a, d int32
	c = m.G0
	a = c - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l3
	Fn15029(m, l0, l1, l2, l3)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn15029(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, V, g, h, i, w, e, x, j, k, l, y, n, W, z, A int32
	var c, o, B, X, C, p, Y, q, D, r, Z, aa, s, E, F, t int32
	var G, H, ab, I, ac, u, J, ad, K, L, N, d, O, ae, af, ag int32
	var f, P, ah, Q, ai, v, R, aj, S, T, U int32
	b = Fn15014(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
c:
	return
a:
	return
b:
	g = *(*int32)(unsafe.Add(a, uint32(b)+576))
	if l2 != 0 {
		goto d
	}
	f = b + g<<2
	P = f + 192
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(f)+320)))
	if ah&1 != 0 {
		goto e
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(P))) = v
	*(*int32)(unsafe.Add(a, uint32(f)+256)) = v
	R = v
f:
	*(*int32)(unsafe.Add(a, uint32(f+320))) = R
	aj = *(*int32)(unsafe.Add(a, uint32(b)+576))
	S = aj
g:
	T = 2
	if l0 == T {
		goto h
	}
	U = l0<<23&2139095040 | l1&8388607
i:
	*(*int32)(unsafe.Add(a, uint32(b+S<<(uint(T)%32))+128)) = U
	goto c
d:
	h = b + 320
	i = g << 2
	w = 0
	*(*int32)(unsafe.Add(a, uint32(h+i))) = w
	e = b + 192
	x = e + i
	j = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = w
	k = b + 256
	l = *(*int32)(unsafe.Add(a, uint32(k+i)))
	if uint32(l) <= 1023 {
		goto j
	}
	c = j
	o = l
k:
	if c != 0 {
		goto l
	}
	q = 0
m:
	D = q + 1
	r = Fn15907(m, c, D, 8978884, 101)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if r != 0 {
		goto n
	}
	s = c
	E = o
o:
	F = *(*int32)(unsafe.Add(a, uint32(b)+576))
	t = F << 2
	G = e + t
	H = t + h
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if ab&1 != 0 {
		goto p
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = u
	*(*int32)(unsafe.Add(a, uint32(t+k))) = u
	J = u
q:
	*(*int32)(unsafe.Add(a, uint32(H))) = J
	ad = *(*int32)(unsafe.Add(a, uint32(b)+576))
	K = ad
r:
	if l0 == 2 {
		goto s
	}
	L = l0<<23&2139095040 | l1&8388607
t:
	if s != 0 {
		goto u
	}
	N = 0
v:
	d = K << 2
	*(*int32)(unsafe.Add(a, uint32(b+d)+128)) = L
	O = d + h
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if ae&1 != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(O))) = N
	*(*int32)(unsafe.Add(a, uint32(d+k))) = E
	*(*int32)(unsafe.Add(a, uint32(d+e))) = s
	return
j:
	y = 1024
	n = Fn15907(m, j, y, 8978884, 82)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if n != 0 {
		goto y
	}
	z = l
z:
	if n != 0 {
		goto A
	}
	A = j
B:
	c = A
	o = z
	goto k
y:
	z = y
	goto z
A:
	A = n
	goto B
l:
	B = Fn14338(m, c, o, l2, l3)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	C = 0
	if C < B {
		goto C
	}
	p = C
D:
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(c+p))) = uint8(Y)
	q = p
	goto m
C:
	p = B
	goto D
n:
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(r+q))) = uint8(aa)
	s = r
	E = D
	goto o
p:
	I = *(*int32)(unsafe.Add(a, uint32(G)))
	if I == 0 {
		K = F
		goto r
	}
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(ac)
	J = 1
	goto q
s:
	L = l1 | -2147483648
	goto t
u:
	N = 3
	goto v
w:
	af = *(*int32)(unsafe.Add(a, uint32(d+e)))
	Fn15908(m, af, 8745591, 96)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto x
e:
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if Q == 0 {
		S = g
		goto g
	}
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(ai)
	R = 1
	goto f
h:
	U = l1 | -2147483648
	goto i
}
func Fn15811(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a int64
	var b, e, f, c, g, h, i, d int32
	a = base.I64_extend_i32_u(l0) * base.I64_extend_i32_u(l1)
	if int64(uint64(a)>>32) != 0 {
		goto b
	}
	h = Fn15906(m, base.I32_wrap_i64(a), l2, l3)
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = h
c:
	return d
b:
	if l2 == 0 {
		goto d
	}
e:
	Fn15026(m)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn15027(m, l2, l3, 0)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = 0
	Fn15028(m, 15, 127, c, c)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return 0
d:
	b = 0
	if l3 == b {
		d = b
		goto c
	}
	goto e
a:
	return 0
}
func Fn15813(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a int64
	var b, e, f, c, g, h, i, d int32
	a = base.I64_extend_i32_u(l1) * base.I64_extend_i32_u(l2)
	if int64(uint64(a)>>32) != 0 {
		goto b
	}
	h = Fn15907(m, l0, base.I32_wrap_i64(a), l3, l4)
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = h
c:
	return d
b:
	if l3 == 0 {
		goto d
	}
e:
	Fn15026(m)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn15027(m, l3, l4, 0)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = 0
	Fn15028(m, 15, 127, c, c)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return 0
d:
	b = 0
	if l4 == b {
		d = b
		goto c
	}
	goto e
a:
	return 0
}
func Fn15883(m *base.Module, l0 int64) int32 {
	a := m.M
	var e, x, c, y, z, A, f, B, C, D, E, g, F, G, H, h int32
	var I, J, K, i, L, N, O, j, P, Q, R, k, S, T, U, l int32
	var V, W, X, n, Y, Z, aa, o, ab, ac, ad, p, ae, af, ag, q int32
	var ah, r, s, t, u, ai, aj, ak, v, al, am, an, ao, b int32
	var ap, aq, d, ar, w int64
	_ = ao
	e = 0
	x = m.G0
	c = x - 16
	m.G0 = c
	y = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if y != 0 {
		goto e
	}
	ap = *(*int64)(unsafe.Add(a, _consts[82]))
	*(*int64)(unsafe.Add(a, uint32(c+8))) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if aq&l0 == l0 {
		b = 1
		goto a
	}
	C = Fn16111(m, 25699496, 10113)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C == 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, _consts[83]))
	if E == 0 {
		goto g
	}
	if l0&262144 != 0 {
		b = 1
		goto a
	}
	if base.I32_wrap_i64(l0&1) != 0 {
		goto h
	}
i:
	if l0&2 != 0 {
		goto j
	}
k:
	if l0&1048576 != 0 {
		goto l
	}
m:
	if l0&2097152 != 0 {
		goto n
	}
o:
	if l0&16 != 0 {
		goto p
	}
q:
	if l0&4 != 0 {
		goto r
	}
s:
	if l0&32 != 0 {
		goto t
	}
u:
	if l0&8 != 0 {
		goto v
	}
w:
	if l0&131072 != 0 {
		goto x
	}
	if l0&128 != 0 {
		goto y
	}
z:
	if l0&64 == 0 {
		d = l0
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[84]))
	if uint32(q) <= 255 {
		goto A
	}
	r = 0
B:
	if r != 0 {
		goto C
	}
	s = *(*int32)(unsafe.Add(a, _consts[84]))
	if uint32(s) <= 255 {
		goto D
	}
	t = 0
E:
	if t == 0 {
		goto F
	}
	u = 0
	ai = Fn16111(m, 25699536, 10123)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	if ai == 0 {
		b = u
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, _consts[85]))
	if ak <= 0 {
		b = u
		goto a
	}
	d = l0
c:
	if l0&256 != 0 {
		goto G
	}
d:
	ao = 25699488
	ar = *(*int64)(unsafe.Add(a, _consts[82]))
	w = ar | d
	*(*int64)(unsafe.Add(a, _consts[82])) = w
	*(*int64)(unsafe.Add(a, uint32(c+8))) = w
	b = 1
a:
	m.G0 = c + 16
	return b
e:
	if l0&262144 != 0 {
		b = e
		goto a
	}
	Fn15026(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	Fn15027(m, 8977819, 357, 8632375)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	f = 0
	Fn15028(m, 15, 786693, f, f)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		b = e
		goto a
	}
b:
	return 0
f:
	b = 0
	goto a
g:
	b = 0
	goto a
h:
	g = 0
	F = Fn16111(m, 25699504, 10114)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F == 0 {
		b = g
		goto a
	}
	H = *(*int32)(unsafe.Add(a, _consts[86]))
	if H == 0 {
		b = g
		goto a
	}
	goto i
j:
	h = 0
	I = Fn16111(m, 25699504, 10115)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if I == 0 {
		b = h
		goto a
	}
	K = *(*int32)(unsafe.Add(a, _consts[86]))
	if K == 0 {
		b = h
		goto a
	}
	goto k
l:
	i = 0
	L = Fn16111(m, 25699512, 10116)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L == 0 {
		b = i
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	if O&1 == 0 {
		b = i
		goto a
	}
	goto m
n:
	j = 0
	P = Fn16111(m, 25699512, 10117)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if P == 0 {
		b = j
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	if R&1 == 0 {
		b = j
		goto a
	}
	goto o
p:
	k = 0
	S = Fn16111(m, 25699520, 10118)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if S == 0 {
		b = k
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if U&1 == 0 {
		b = k
		goto a
	}
	goto q
r:
	l = 0
	V = Fn16111(m, 25699520, 10119)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if V == 0 {
		b = l
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if X&1 == 0 {
		b = l
		goto a
	}
	goto s
t:
	n = 0
	Y = Fn16111(m, 25699528, 10120)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if Y == 0 {
		b = n
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[89])))
	if aa&1 == 0 {
		b = n
		goto a
	}
	goto u
v:
	o = 0
	ab = Fn16111(m, 25699528, 10121)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	if ab == 0 {
		b = o
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[89])))
	if ad&1 == 0 {
		b = o
		goto a
	}
	goto w
x:
	b = 0
	goto a
y:
	p = 0
	ae = Fn16111(m, 25699536, 10122)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	if ae == 0 {
		b = p
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, _consts[85]))
	if ag == 0 {
		b = p
		goto a
	}
	goto z
A:
	ah = *(*int32)(unsafe.Add(a, uint32(q<<3)+uint32(_consts[90])))
	r = ah
	goto B
C:
	d = l0 & -262209
	goto c
D:
	*(*int32)(unsafe.Add(a, uint32(s<<3)+uint32(_consts[90]))) = -1
	t = 1
	goto E
F:
	b = 0
	goto a
G:
	v = 0
	al = Fn16111(m, 25699548, 10125)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	if al == 0 {
		b = v
		goto a
	}
	an = *(*int32)(unsafe.Add(a, _consts[91]))
	if an == 0 {
		b = v
		goto a
	}
	goto d
	goto d
}
func Fn15904(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, h, q, e, c, r, i, s, j, k, t, u, v, f, w, x int32
	var y, z, A, l, B, n, d, C, g, b, D, E, o int32
	p = *(*int32)(unsafe.Add(a, _consts[92]))
	if p != -1 {
		goto f
	}
g:
	c = Fn15906(m, 4, 8987696, 143)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c == 0 {
		o = 0
		goto d
	}
	i = 147
	s = *(*int32)(unsafe.Add(a, _consts[92]))
	if s == -1 {
		d = i
		goto c
	}
	j = *(*int32)(unsafe.Add(a, _consts[92]))
	if uint32(j) <= 255 {
		goto h
	}
	k = 0
i:
	if k == 0 {
		d = i
		goto c
	}
	t = Fn16111(m, 25699556, 10128)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[93]))
	if v == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, _consts[94]))
	if f == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if base.B2i32(x == 1) == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	z = Fn16524(m, y, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		g = c
		goto e
	}
b:
	l = 153
	B = *(*int32)(unsafe.Add(a, _consts[92]))
	if B == -1 {
		d = l
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[92]))
	if uint32(n) <= 255 {
		goto j
	}
k:
	d = l
c:
	Fn15908(m, c, 8987696, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return 0
d:
	return o
e:
	b = Fn15905(m, 16, 8987696, 423)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if b == 0 {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	o = 1
	goto d
f:
	h = *(*int32)(unsafe.Add(a, _consts[92]))
	if uint32(h) <= 255 {
		goto m
	}
	e = 0
n:
	if e != 0 {
		g = e
		goto e
	}
	goto g
m:
	q = *(*int32)(unsafe.Add(a, uint32(h<<3)+uint32(_consts[90])))
	e = q
	goto n
a:
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(j<<3)+uint32(_consts[90]))) = c
	k = 1
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(n<<3)+uint32(_consts[90]))) = 0
	goto k
l:
	return 0
}
func Fn15905(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, j, k, e, c, l, n, o, f, g, p, h, q, i, r, b int32
	var s int32
	d = 0
	j = m.G0
	m.G0 = j - 32
	k = m.G0
	if k < d {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, _consts[95]))
	if e != 10130 {
		goto e
	}
	if l0 == 0 {
		b = d
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	if n == 0 {
		goto f
	}
g:
	f = Fn28044(m, l0)
	a = m.M
	if f != 0 {
		b = f
		goto a
	}
h:
	if l1 == 0 {
		goto i
	}
c:
	Fn15026(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	h = 0
	Fn15027(m, l1, l2, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	i = 0
	Fn15028(m, 15, 786688, i, i)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	b = h
a:
	s = m.G0
	m.G0 = s + 32
	return b
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if l0 == 0 {
		b = c
		goto a
	}
	if c == 0 {
		goto h
	}
	b = c
	goto a
b:
	return 0
f:
	o = 1
	*(*uint8)(unsafe.Add(a, _consts[96])) = uint8(o)
	goto g
i:
	g = 0
	if l2 == g {
		b = g
		goto a
	}
	goto c
	goto c
}
func Fn15906(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, k, l, g, d, n, h, o, p, i, q, r, j, s, b, e int32
	var c, t int32
	f = 0
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < f {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, _consts[95]))
	if g != 10130 {
		goto g
	}
	if l0 == 0 {
		e = f
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	if o == 0 {
		goto h
	}
i:
	i = Fn28044(m, l0)
	a = m.M
	if i != 0 {
		b = i
		goto d
	}
j:
	if l1 != 0 {
		goto e
	}
	if l2 != 0 {
		goto e
	}
	c = 0
c:
	t = m.G0
	m.G0 = t + 32
	return c
f:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = e
	goto c
d:
	if l0 == 0 {
		e = b
		goto b
	}
	base.MemoryFill(m, b, int32(0), l0)
	e = b
	goto b
g:
	d = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if d != 0 {
		goto k
	}
	h = l0
l:
	if h != 0 {
		goto j
	}
	if d != 0 {
		b = d
		goto d
	}
	c = 0
	goto c
a:
	return 0
k:
	h = 0
	goto l
h:
	p = 1
	*(*uint8)(unsafe.Add(a, _consts[96])) = uint8(p)
	goto i
e:
	Fn15026(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn15027(m, l1, l2, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 15, 786688, j, j)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = 0
	goto c
}
func Fn15907(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, p, f, d, q, g, e, r, s, t, h, u, v, i, w, j int32
	var x, k, y, l, z, n, A, b, c, B int32
	o = m.G0
	m.G0 = o - 32
	p = m.G0
	if p < 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, _consts[97]))
	if f != 10131 {
		goto g
	}
	if l0 == 0 {
		goto h
	}
	if l1 == 0 {
		goto i
	}
	k = Fn28047(m, l0, l1)
	a = m.M
	if k != 0 {
		b = k
		goto b
	}
j:
	if l2 != 0 {
		goto d
	}
	if l3 != 0 {
		goto d
	}
	c = 0
c:
	B = m.G0
	m.G0 = B + 32
	return c
f:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = b
	goto c
g:
	d = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if l1 == 0 {
		b = d
		goto b
	}
	if d == 0 {
		goto j
	}
	b = d
	goto b
a:
	return 0
h:
	g = *(*int32)(unsafe.Add(a, _consts[95]))
	if g != 10130 {
		goto k
	}
	if l1 == 0 {
		b = 0
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	if s == 0 {
		goto l
	}
m:
	h = Fn28044(m, l1)
	a = m.M
	if h != 0 {
		b = h
		goto b
	}
n:
	if l2 != 0 {
		goto e
	}
	if l3 != 0 {
		goto e
	}
	c = 0
	goto c
k:
	e = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, l3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if l1 == 0 {
		b = e
		goto b
	}
	if e == 0 {
		goto n
	}
	b = e
	goto b
l:
	t = 1
	*(*uint8)(unsafe.Add(a, _consts[96])) = uint8(t)
	goto m
e:
	Fn15026(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn15027(m, l2, l3, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 15, 786688, i, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = 0
	goto c
i:
	j = *(*int32)(unsafe.Add(a, _consts[98]))
	if j == 10132 {
		Fn28045(m, l0)
		a = m.M
		c = 0
		goto c
	}
	m.T0[j].(func(*base.Module, int32, int32, int32))(m, l0, l2, l3)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = 0
	goto c
d:
	Fn15026(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	l = 0
	Fn15027(m, l2, l3, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	n = 0
	Fn15028(m, 15, 786688, n, n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	b = l
	goto b
}
func Fn16092(m *base.Module) int32 {
	var a, b int32
	a = Fn15906(m, 24, 8974798, 60)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn16097(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var c, k, l, b, e, y, z, A, f, g, n, o, p, q, h, B int32
	var i, r, s, t, u, C, d int32
	var D, v, j, w, x int64
	c = 0
	if l0 == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint64(l1) < 16 {
		b = 1
		goto a
	}
	if uint64(l1) < 256 {
		b = 2
		goto a
	}
	if uint64(l1) < 4096 {
		b = 3
		goto a
	}
	if uint64(l1) < 65536 {
		b = 4
		goto a
	}
	if uint64(l1) < 1048576 {
		b = 5
		goto a
	}
	if uint64(l1) < 16777216 {
		b = 6
		goto a
	}
	if uint64(l1) < 268435456 {
		b = 7
		goto a
	}
	if uint64(l1) < 4294967296 {
		b = 8
		goto a
	}
	if uint64(l1) < 68719476736 {
		b = 9
		goto a
	}
	if uint64(l1) < 1099511627776 {
		b = 10
		goto a
	}
	if uint64(l1) < 17592186044416 {
		b = 11
		goto a
	}
	if uint64(l1) < 281474976710656 {
		b = 12
		goto a
	}
	if uint64(l1) < 4503599627370496 {
		b = 13
		goto a
	}
	if uint64(l1) < 72057594037927936 {
		b = 14
		goto a
	}
	if uint64(l1) < 1152921504606846976 {
		goto f
	}
	l = 16
g:
	b = l
a:
	if k < b {
		goto c
	}
	g = k
h:
	D = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if uint64(D) < uint64(l1) {
		goto i
	}
j:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if 2 <= g {
		goto k
	}
	r = n
l:
	s = r + base.I32_wrap_i64(l1)&15<<2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if l2 == 0 {
		goto m
	}
	if t != 0 {
		goto d
	}
	u = 1
n:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = u + C
d:
	*(*int32)(unsafe.Add(a, uint32(s))) = l2
	d = 1
b:
	return d
f:
	l = 15
	goto g
c:
	e = Fn15811(m, 16, 4, 8974798, 176)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto e
	}
	if e == 0 {
		d = c
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = A + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	if f < b {
		goto c
	}
	g = f
	goto h
e:
	return 0
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l1
	goto j
k:
	v = base.I64_extend_i32_u(g)
	o = n
	j = v<<2 - 4
	w = v + 1
o:
	p = o + base.I32_wrap_i64(int64(uint64(l1)>>(uint(j)%64)))&15<<2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q == 0 {
		goto p
	}
	i = q
q:
	x = w - 1
	if 2 < uint64(x) {
		o = i
		j = j - 4
		w = x
		goto o
	}
	r = i
	goto l
p:
	h = Fn15811(m, 16, 4, 8974798, 176)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = h
	if h == 0 {
		d = c
		goto b
	}
	i = h
	goto q
m:
	if t == 0 {
		goto d
	}
	u = -1
	goto n
}
func Fn16101(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, p, c, q, r, h, s, f, d, t, e, u, v, i, j, k int32
	var g, w, l, x, y, b int32
	var n int64
	_ = u
	if l1 == 1 {
		goto d
	}
	o = Fn15822(m, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	n = base.I64_extend_i32_u(o)
e:
	c = 0
	q = Fn16111(m, 25699572, 10207)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if 8 < uint32(l0) {
		b = c
		goto b
	}
	if q == 0 {
		b = c
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[99]))
	if uint32(h) <= 255 {
		goto f
	}
	f = 0
g:
	if f != 0 {
		i = f
		goto c
	}
	d = Fn15811(m, 9, 4, 8980838, 362)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if d == 0 {
		b = c
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[99]))
	u = base.B2i32(uint32(e) <= 255)
	if uint32(e) <= 255 {
		goto h
	}
i:
	if uint32(e) <= 255 {
		i = d
		goto c
	}
	Fn15908(m, d, 8980838, 369)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return 0
d:
	n = 0
	goto e
a:
	return 0
b:
	return b
c:
	j = i + l0<<2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		goto j
	}
	l = k
k:
	x = Fn16097(m, l, n, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	b = x
	goto b
f:
	s = *(*int32)(unsafe.Add(a, uint32(h<<3)+uint32(_consts[90])))
	f = s
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(e<<3)+uint32(_consts[90]))) = d
	goto i
j:
	g = Fn16092(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = g
	if g == 0 {
		b = c
		goto b
	}
	l = g
	goto k
}
func Fn16513(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, H, I, p, J, q, r, c, s, t, K, i, b, L, u, v int32
	var w, x, j, y, z, d, N, A, B, e, O, k, C, l, D, f int32
	var P, Q, E, R, n, F, S int32
	var G, g, h int64
	_, _ = N, O
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823-o < l1 {
		goto d
	}
	q = 4
	r = l1 + o
	if r <= q {
		goto e
	}
	c = r
f:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if s == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l2 == 0 {
		goto h
	}
	if i == c {
		goto c
	}
	n = c
i:
	F = Fn15813(m, s, n, 4, 8983286, 197)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if F == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = F
c:
	return 1
d:
	Fn15026(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn15027(m, 8983286, 164, 8775971)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	p = 0
	Fn15028(m, 15, 114, p, p)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		return 0
	}
a:
	return 0
e:
	c = q
	goto f
g:
	t = Fn15811(m, c, 4, 8983286, 179)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	if t != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
		return 1
	}
	return 0
h:
	if c <= i {
		goto c
	}
	b = i
k:
	if 1073741822 < b {
		goto b
	}
	if 3758096384 <= uint32(b-268435456) {
		goto l
	}
	u = b>>31 ^ 2147483647
	v = 8
	if v <= b {
		goto m
	}
	w = b
n:
	G = base.I64_extend_i32_s(w)
	x = 8
	if b <= x {
		goto o
	}
	j = b
p:
	y = 5
	z = base.I32_div_u_s(j, y)
	g = G * base.I64_extend_i32_s(j-z*y)
	d = base.I32_wrap_i64(g)
	N = base.B2i32(base.I32_wrap_i64(int64(uint64(g)>>32)) != d>>31)
	if base.I32_wrap_i64(int64(uint64(g)>>32)) != d>>31 {
		goto q
	}
	A = d
r:
	B = base.I32_div_s(A, int32(5))
	h = base.I64_extend_i32_u(z) * G
	e = base.I32_wrap_i64(h)
	O = base.B2i32(base.I32_wrap_i64(int64(uint64(h)>>32)) != e>>31)
	if base.I32_wrap_i64(int64(uint64(h)>>32)) != e>>31 {
		goto b
	}
	if base.I32_wrap_i64(int64(uint64(g)>>32)) != d>>31 {
		goto b
	}
	if base.I32_wrap_i64(int64(uint64(h)>>32)) != e>>31 {
		goto s
	}
	k = e
t:
	C = k + B
	if base.B2i32(B < 0)^base.B2i32(C < k) != 0 {
		goto b
	}
	l = C
u:
	D = 1073741823
	if D <= l {
		goto v
	}
	f = l
w:
	if f < c {
		b = f
		goto k
	}
	n = f
	goto i
x:
	Fn15026(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn15027(m, 8983286, 190, 8775971)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	E = 0
	Fn15028(m, 15, 114, E, E)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	return 0
b:
	goto x
l:
	L = base.I32_div_s(b<<3, int32(5))
	l = L
	goto u
m:
	w = v
	goto n
o:
	j = x
	goto p
q:
	A = u
	goto r
s:
	k = u
	goto t
v:
	f = D
	goto w
j:
	return 0
}
func Fn16519(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, A, B, C, D, j, E, F, G, H, k, I, J, K, l, b int32
	var n, o, p, q, r, L, N, c, d, O, e, P, f, s, t, Q int32
	var R, S, T, u, U, V, g, v, w, x, W, X, Y, Z, y, aa int32
	var z, h, ab int32
	i = 0
	A = m.G0
	m.G0 = A - 32
	B = m.G0
	if B < i {
		goto e
	}
	if l0 == 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	if F == 1073741823 {
		goto g
	}
	J = Fn16513(m, l0, 1, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto h
	}
	z = i
i:
	h = z
c:
	ab = m.G0
	m.G0 = ab + 32
	return h
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn15026(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn15027(m, 8983286, 265, 8449103)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 15, 786690, j, j)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		h = 0
		goto c
	}
a:
	return 0
g:
	Fn15026(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn15027(m, 8983286, 269, 8449103)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	k = 0
	Fn15028(m, 15, 114, k, k)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	h = 0
	goto c
h:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = 0
	if base.B2i32(l2 < b)&base.B2i32(n <= l2) == n {
		goto j
	}
	o = 2
	p = l2 << (uint(o) % 32)
	q = (b - l2) << (uint(o) % 32)
	if q != 0 {
		goto k
	}
l:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(L+p))) = l1
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = l2
	d = N
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d + 1
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if O == 0 {
		goto b
	}
	if d <= 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
b:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = aa
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l+b<<2))) = l1
	c = b
	d = b
	goto m
k:
	r = l + p
	base.MemoryCopy(m, r+4, r, q)
	goto l
n:
	if c <= 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = P + c<<2
	s = f - 4
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if t == 0 {
		goto p
	}
	S = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, e, s, f)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	u = S
q:
	if u <= 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
d:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	if U-1 <= c {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = V + c<<2
	v = g + 4
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if x == 0 {
		goto r
	}
	Y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, w, v, g)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	y = Y
s:
	if 0 <= y {
		goto b
	}
	goto o
p:
	Q = m.T0[e].(func(*base.Module, int32, int32) int32)(m, s, f)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	u = Q
	goto q
r:
	W = m.T0[w].(func(*base.Module, int32, int32) int32)(m, v, g)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	y = W
	goto s
}
func Fn16524(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d int32
	if l0 == 0 {
		return 0
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = Fn16519(m, l0, l1, b)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn20495(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bn, di, o, d, dj, dk, dl, bo, dm, bp, dn, do, bq, br, dp, ag int32
	var bs, ah, ai, dq, dr, ds, bt, dt, bu, du, dv, dw, dx, dy, dz, dA int32
	var dB, bv, bw, aj, bx, by, dC, bz, bA, dD, b, dE, dF, dG, ak, bB int32
	var bC, y, z, dH, bD, dI, dJ, al, am, an, bE, dK, dL, bF, bG, H int32
	var bH, bI, dM, dN, dO, w, bJ, dP, bK, dQ, bL, dR, ao, bM, bN, dS int32
	var f, dT, dU, dV, dW, ap, aq, bO, dX, dY, bP, dZ, bQ, d0, ar, d1 int32
	var bR, bS, d2, bT, d3, bU, as, d4, d5, d6, bV, bW, bX, bY, I, A int32
	var J, d7, d8, d9, ea, at, eb, bZ, b0, ec, b1, b2, b3, au, B, K int32
	var ed, ee, ef, eg, av, eh, b4, b5, ei, ej, c, p, aw, ax, ay, az int32
	var aA, aB, aC, u, v, ek, q, r, el, em, h, aD, b6, b7, L, aE int32
	var aF, aG, N, O, en, P, Q, eo, ep, aH, aI, aJ, aK, aL, aM, aN int32
	var aO, aP, k, l, eq, i, j, er, es, aQ, et, eu, ev, ew, ex, ey int32
	var b8, ez, eA, eB, eC, eD, eE, eF, C, eG, eH, b9, eI, eJ, eK, eL int32
	var eM, eN, g, R, aR, ca, aS, cb, cc, cd, ce, aT, cf, eO, eP, cg int32
	var ch, ci, cj, ck, cl, cm, S, eQ, eR, aU, aV, aW, cn, eS, eT, co int32
	var cp, aX, eU, cq, aY, eV, eW, cr, eX, D, aZ, eY, eZ, e0, e1, T int32
	var cs, U, e2, e3, e4, e5, e6, e7, e8, e9, V, ct, fa, cu, fb, fc int32
	var fd, W, cv, cw, fe, ff, fg, fh, fi, fj, fk, X, cx, a0, fl, cy int32
	var fm, cz, fn, fo, cA, fp, fq, cB, Y, fr, fs, ft, fu, fv, fw, s int32
	var E, fx, cC, fy, fz, fA, fB, fC, fD, e, cD, t, cE, a1, fE, fF int32
	var fG, fH, cF, fI, fJ, a2, fK, a3, fL, fM, fN, Z, fO, cG, fP, fQ int32
	var cH, cI, a4, aa, a5, n, fR, cJ, fS, a6, a7, a8, cK, fT, fU, fV int32
	var cL, fW, fX, cM, cN, cO, a9, ba, fY, cP, cQ, cR, fZ, f0, f1, f2 int32
	var cS, f3, f4, cT, cU, bb, cV, bc, cW, bd, ab, be, cX, bf, cY, x int32
	var cZ, f5, f6, f7, bg, c0, c1, f8, f9, ga, c2, gb, ac, gc, c3, gd int32
	var ge, gf, ad, bh, gg, gh, gi, gj, c4, gk, c5, bi, gl, gm, gn, ae int32
	var gp, c6, gq, gr, gs, af, bj, gt, gu, gv, gw, c7, gx, gy, gz, gA int32
	var gB, c8, F, gC, bk, gD, gE, c9, gF, G, gG, bl, da, db, bm, dc int32
	var gH, gI, dd, gJ, de, gK, df, dg, gL, gM int32
	var dh int64
	_, _, _, _, _, _, _ = dM, eZ, fb, fn, fE, fL, gD
	bn = 0
	di = m.G0
	o = di - 48
	m.G0 = o
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if dj != 0 {
		goto b
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+181)))
	if dk != 0 {
		goto u
	}
	dl = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(dl)+12))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+77)))
	*(*uint8)(unsafe.Add(a, uint32(d)+84)) = uint8(dm)
	bp = l0 + 4
	dn = *(*int32)(unsafe.Add(a, uint32(d)+24))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+78)))
	if do&1 == 0 {
		goto M
	}
N:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if 2 <= ag {
		goto O
	}
P:
	if dn&1 == 0 {
		goto Q
	}
R:
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+95)))
	if dv == 0 {
		goto u
	}
	dw = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = dw | 16
u:
	if l3 != 0 {
		goto S
	}
T:
	dz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+23)))
	if dA&1 != 0 {
		goto U
	}
	bA = l1 + 52
V:
	dD = *(*int32)(unsafe.Add(a, uint32(bA)))
	b = Fn20112(m, l0, l2, dz, dD)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	if l3 == 0 {
		goto W
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+91)))
	dG = dF - 1
	*(*uint8)(unsafe.Add(a, uint32(d)+91)) = uint8(dG)
	if b != 0 {
		goto v
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	bB = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	if 0 < bB {
		goto X
	}
Y:
	Fn20550(m, l0)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
b:
	Fn20386(m, d, l1)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	m.G0 = o + 48
	return
v:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bL == 0 {
		goto Z
	}
	dR = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ao = dR + 12
	bM = -1
aa:
	bN = bM + 1
	dS = *(*int32)(unsafe.Add(a, uint32(ao)))
	if bL != dS {
		ao = ao + 16
		bM = bN
		goto aa
	}
	f = bN
ab:
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+43)))
	if dT == 1 {
		goto ac
	}
ad:
	dW = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(dW+f<<4)))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	bO = *(*int32)(unsafe.Add(a, uint32(aq)+364))
	if bO == 0 {
		goto l
	}
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+181)))
	if dX != 0 {
		goto l
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+220)))
	if dY != 0 {
		goto l
	}
	bP = 1
	dZ = *(*int32)(unsafe.Add(a, uint32(aq)+368))
	if f == bP {
		goto ae
	}
	bQ = 8598866
af:
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	ar = m.T0[bO].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, dZ, 9, bQ, 0, ap, d0)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	if ar == 1 {
		goto ag
	}
	if ar&-3 == 0 {
		goto ah
	}
	bR = bP
	bS = 8652067
ai:
	Fn19984(m, l0, bS, 0)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bR
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bK
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = dQ + 1
	goto b
M:
	bq = 0
	br = Fn20121(m, d, bq, bp, bq)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	if br != 0 {
		bK = br
		goto w
	}
	goto N
a:
	return
O:
	bs = 4
	ah = ag<<(uint(bs)%32) - bs
	ai = ag + 1
aj:
	dq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dr = *(*int32)(unsafe.Add(a, uint32(dq+ah)))
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(dr)+78)))
	if ds&1 == 0 {
		goto ak
	}
al:
	bu = ai - 1
	if 2 < uint32(bu) {
		ah = ah - 16
		ai = bu
		goto aj
	}
	goto P
ak:
	bt = Fn20121(m, d, ai-2, bp, 0)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	if bt != 0 {
		bK = bt
		goto w
	}
	goto al
Q:
	du = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = du & -2
	goto R
S:
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+91)))
	dy = dx + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+91)) = uint8(dy)
	goto T
U:
	dB = *(*int32)(unsafe.Add(a, uint32(l0)))
	bv = *(*int32)(unsafe.Add(a, uint32(dB)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if bw == 0 {
		goto am
	}
	aj = bv + 12
	bx = -1
an:
	by = bx + 1
	dC = *(*int32)(unsafe.Add(a, uint32(aj)))
	if bw != dC {
		aj = aj + 16
		bx = by
		goto an
	}
	bz = by
ao:
	bA = bv + bz<<4
	goto V
am:
	bz = -32768
	goto ao
W:
	if b == 0 {
		goto b
	}
	goto v
X:
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	y = 0
	z = bB
ap:
	dH = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	bD = dH + y<<4
	dI = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	if dI == 0 {
		w = z
		goto h
	}
	if bC == 0 {
		goto x
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(bD)))
	al = dJ
	am = bC
aq:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if an == bE {
		goto ar
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(an)+uint32(_consts[100]))))
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+uint32(_consts[100]))))
	if dK != dL {
		w = z
		goto h
	}
as:
	bF = 1
	al = al + bF
	am = am + bF
	goto aq
h:
	bJ = y + 1
	if bJ < w {
		y = bJ
		z = w
		goto ap
	}
	goto Y
x:
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if bG != 0 {
		goto at
	}
	H = l0
au:
	bH = *(*int32)(unsafe.Add(a, uint32(H)+92))
	bI = int32(1) << (uint(y) % 32)
	if bH&bI != 0 {
		w = z
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(H)+92)) = int32(int64(bI) | int64(bH))
	if y != 1 {
		w = z
		goto h
	}
	dM = Fn20002(m, H)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	dO = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	w = dO
	goto h
ar:
	if an != 0 {
		goto as
	}
	goto x
at:
	H = bG
	goto au
Z:
	f = -32768
	goto ab
ac:
	dU = Fn20577(m, l0, b)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	if dU != 0 {
		goto b
	}
	goto ad
l:
	if l2 != 0 {
		goto av
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+43)))
	if d3 == 1 {
		goto aw
	}
	if f == 1 {
		goto ax
	}
	bV = 11
ay:
	bW = bV
az:
	bX = bW
	bY = 0
aA:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(A)+364))
	if J == 0 {
		c = I
		goto i
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+181)))
	if d7 != 0 {
		au = J
		B = I
		K = A
		goto o
	}
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+220)))
	if d8 != 0 {
		au = J
		B = I
		K = A
		goto o
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(A)+368))
	ea = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	at = m.T0[J].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, d9, bX, I, bY, ap, ea)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	if at == 1 {
		goto aB
	}
	if at&-3 == 0 {
		goto aC
	}
	bZ = 1
	b0 = 8652067
aD:
	Fn19984(m, l0, b0, 0)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bZ
	goto b
ah:
	if ar != 0 {
		goto b
	}
	goto l
ae:
	bQ = 8598847
	goto af
ag:
	bR = 23
	bS = 8894810
	goto ai
av:
	if f == 1 {
		goto aE
	}
	bT = 17
aF:
	bW = bT
	goto az
aE:
	bT = 15
	goto aF
aw:
	bU = b + 52
aG:
	as = *(*int32)(unsafe.Add(a, uint32(bU)))
	d4 = *(*int32)(unsafe.Add(a, uint32(as)))
	if d4 != d {
		bU = as + 24
		goto aG
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+4))
	bX = 30
	bY = d6
	goto aA
ax:
	bV = 13
	goto ay
i:
	if c == 0 {
		goto y
	}
	p = 0
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aw == p {
		goto aH
	}
	if aw&223 != 83 {
		goto aI
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ax == 0 {
		goto aJ
	}
	if ax&223 != 81 {
		goto aK
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if ay == 0 {
		goto aL
	}
	if ay&223 != 76 {
		goto aM
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if az == 0 {
		goto aN
	}
	if az&223 != 73 {
		goto aO
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aA == 0 {
		goto aP
	}
	if aA&223 != 84 {
		goto aQ
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if aB == 0 {
		goto aR
	}
	if aB&223 != 69 {
		goto aS
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if aC == 0 {
		goto aT
	}
	if aC == 95 {
		goto aU
	}
	u = aC + 23764176
	v = 9006373
g:
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	q = v
	r = ek
e:
	el = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	em = int32(*(*uint8)(unsafe.Add(a, uint32(el)+uint32(_consts[100]))))
	if r != em {
		goto y
	}
aU:
	h = 0
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if aD == h {
		goto aV
	}
	b6 = aD + 23764176
	b7 = aD & 223
	if b7 != 83 {
		goto aW
	}
	L = 0
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aE == L {
		goto aX
	}
	if aE&223 != 84 {
		goto aY
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if aF == 0 {
		goto aZ
	}
	if aF&223 != 65 {
		goto a0
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if aG == 0 {
		goto a1
	}
	if aG&223 == 84 {
		goto j
	}
	N = aG + 23764176
	O = 8493852
p:
	en = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	P = en
	Q = O
q:
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(eo)+uint32(_consts[100]))))
	if P == ep {
		goto j
	}
	if b7 != 80 {
		k = b6
		l = 8517471
		goto d
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aH == 0 {
		goto a2
	}
	if aH&223 != 65 {
		goto a3
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if aI == 0 {
		goto a4
	}
	if aI&223 != 82 {
		goto a5
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if aJ == 0 {
		goto a6
	}
	if aJ&223 != 65 {
		goto a7
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	if aK == 0 {
		goto a8
	}
	if aK&223 != 77 {
		goto a9
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if aL == 0 {
		goto ba
	}
	if aL&223 != 69 {
		goto bb
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	if aM == 0 {
		goto bc
	}
	if aM&223 != 84 {
		goto bd
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	if aN == 0 {
		goto be
	}
	if aN&223 != 69 {
		goto bf
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	if aO == 0 {
		goto bg
	}
	if aO&223 != 82 {
		goto bh
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if aP == 0 {
		goto bi
	}
	if aP&223 == 83 {
		goto j
	}
	k = aP + 23764176
	l = 8517480
d:
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	i = eq
	j = l
c:
	er = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	es = int32(*(*uint8)(unsafe.Add(a, uint32(er)+uint32(_consts[100]))))
	if i != es {
		goto k
	}
j:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+43)))
	if l2 != 0 {
		goto bj
	}
	if b8&255 != 2 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	Fn19984(m, l0, 8563549, o)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	goto b
o:
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(K)+181)))
	if ed != 0 {
		c = B
		goto i
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+220)))
	if ee != 0 {
		c = B
		goto i
	}
	ef = *(*int32)(unsafe.Add(a, uint32(K)+368))
	eg = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	av = m.T0[au].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, ef, 9, B, 0, ap, eg)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	if av == 1 {
		goto bk
	}
	if av&-3 == 0 {
		goto bl
	}
	b4 = 1
	b5 = 8652067
bm:
	Fn19984(m, l0, b5, 0)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b4
	goto b
aC:
	if at != 0 {
		goto b
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b)))
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+364))
	if b3 == 0 {
		c = b1
		goto i
	}
	au = b3
	B = b1
	K = b2
	goto o
aB:
	bZ = 23
	b0 = 8894810
	goto aD
bl:
	if av != 0 {
		goto b
	}
	ej = *(*int32)(unsafe.Add(a, uint32(b)))
	c = ej
	goto i
bk:
	b4 = 23
	b5 = 8894810
	goto bm
k:
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = c
	Fn19984(m, l0, 8920270, o+32)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	goto b
y:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aQ&4096 == 0 {
		goto m
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(d)+35)))
	if et&16 == 0 {
		goto m
	}
	eu = *(*int32)(unsafe.Add(a, uint32(d)+404))
	if eu != 0 {
		goto m
	}
	ev = *(*int32)(unsafe.Add(a, uint32(d)+200))
	if ev != 0 {
		goto m
	}
	ew = *(*int32)(unsafe.Add(a, uint32(d)+384))
	if ew <= 0 {
		goto k
	}
	if aQ&32768 != 0 {
		goto k
	}
	ex = *(*int32)(unsafe.Add(a, uint32(d)+408))
	if ex == 0 {
		goto j
	}
	goto k
aH:
	q = 9006367
	r = p
	goto e
aI:
	u = aw + 23764176
	v = 9006367
	goto g
aJ:
	q = 9006368
	r = p
	goto e
aK:
	u = ax + 23764176
	v = 9006368
	goto g
aL:
	q = 9006369
	r = p
	goto e
aM:
	u = ay + 23764176
	v = 9006369
	goto g
aN:
	q = 9006370
	r = p
	goto e
aO:
	u = az + 23764176
	v = 9006370
	goto g
aP:
	q = 9006371
	r = p
	goto e
aQ:
	u = aA + 23764176
	v = 9006371
	goto g
aR:
	q = 9006372
	r = p
	goto e
aS:
	u = aB + 23764176
	v = 9006372
	goto g
aT:
	q = 9006373
	r = p
	goto e
aV:
	i = h
	j = 8517471
	goto c
aW:
	N = b6
	O = 8493849
	goto p
aX:
	P = L
	Q = 8493850
	goto q
aY:
	N = aE + 23764176
	O = 8493850
	goto p
aZ:
	P = L
	Q = 8493851
	goto q
a0:
	N = aF + 23764176
	O = 8493851
	goto p
a1:
	P = L
	Q = 8493852
	goto q
a2:
	i = h
	j = 8517472
	goto c
a3:
	k = aH + 23764176
	l = 8517472
	goto d
a4:
	i = h
	j = 8517473
	goto c
a5:
	k = aI + 23764176
	l = 8517473
	goto d
a6:
	i = h
	j = 8517474
	goto c
a7:
	k = aJ + 23764176
	l = 8517474
	goto d
a8:
	i = h
	j = 8517475
	goto c
a9:
	k = aK + 23764176
	l = 8517475
	goto d
ba:
	i = h
	j = 8517476
	goto c
bb:
	k = aL + 23764176
	l = 8517476
	goto d
bc:
	i = h
	j = 8517477
	goto c
bd:
	k = aM + 23764176
	l = 8517477
	goto d
be:
	i = h
	j = 8517478
	goto c
bf:
	k = aN + 23764176
	l = 8517478
	goto d
bg:
	i = h
	j = 8517479
	goto c
bh:
	k = aO + 23764176
	l = 8517479
	goto d
bi:
	i = h
	j = 8517480
	goto c
m:
	if aQ&32768 == 0 {
		goto j
	}
	goto k
z:
	eB = Fn20543(m, l0)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	if eB == 0 {
		goto b
	}
	Fn20551(m, l0, 1, f)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	if l2 == 0 {
		goto bn
	}
bo:
	fw = m.G0
	s = fw - 32
	m.G0 = s
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	fx = *(*int32)(unsafe.Add(a, uint32(E)+16))
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if cC == 0 {
		goto bp
	}
	e = cC
bq:
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if cD != 0 {
		goto br
	}
	t = l0
bs:
	cE = *(*int32)(unsafe.Add(a, uint32(t)+92))
	a1 = int32(1) << (uint(f) % 32)
	if cE&a1 != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(t)+92)) = int32(int64(a1) | int64(cE))
	if f != 1 {
		goto A
	}
	fE = Fn20002(m, t)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
A:
	fG = *(*int32)(unsafe.Add(a, uint32(t)+88))
	*(*int32)(unsafe.Add(a, uint32(t)+88)) = int32(int64(fG) | int64(a1))
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(t)+20)))
	cF = 1
	fI = fH | cF
	*(*uint8)(unsafe.Add(a, uint32(t)+20)) = uint8(fI)
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+43)))
	if fJ != cF {
		goto B
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+108))
	fK = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if fK <= a2 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = a2 + 1
	fN = *(*int32)(unsafe.Add(a, uint32(e)+104))
	Z = fN + a2*20
	dh = 0
	*(*int64)(unsafe.Add(a, uint32(Z)+1)) = dh
	fO = 172
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(fO)
	*(*int64)(unsafe.Add(a, uint32(Z)+9)) = dh
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = 0
B:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	fP = *(*int32)(unsafe.Add(a, uint32(l0)))
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+16))
	cH = *(*int32)(unsafe.Add(a, uint32(fQ)+28))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+48))
	if cI == 0 {
		goto bu
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aa = cG
	a5 = cI
bv:
	n = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	fR = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if fR != a4 {
		goto n
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if cJ == 0 {
		goto n
	}
	fS = *(*int32)(unsafe.Add(a, uint32(b)))
	a6 = fS
	a7 = cJ
bw:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if a8 == cK {
		goto bx
	}
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+uint32(_consts[100]))))
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(cK)+uint32(_consts[100]))))
	if fU != fV {
		goto n
	}
by:
	cL = 1
	a6 = a6 + cL
	a7 = a7 + cL
	goto bw
bj:
	if b8&255 == 2 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = c
	Fn19984(m, l0, 8568526, o+16)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	goto b
bn:
	eE = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn20578(m, l0, f, 8715946, eE)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(C)+33)))
	if eG&64 == 0 {
		goto f
	}
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+43)))
	if eH != 0 {
		goto f
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b9 == 0 {
		goto bz
	}
	g = b9
bA:
	R = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aR = *(*int32)(unsafe.Add(a, uint32(b)))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if ca != 0 {
		goto bB
	}
	aT = bn
bC:
	cf = *(*int32)(unsafe.Add(a, uint32(R)+68))
	if cf != 0 {
		goto bD
	}
	ch = R + 60
	ci = R - -64
bE:
	cj = 25704900
	ck = *(*int32)(unsafe.Add(a, uint32(ch)))
	if ck == 0 {
		aX = cj
		goto r
	}
	cl = ci
	cm = ck
bF:
	S = *(*int32)(unsafe.Add(a, uint32(cl)))
	eQ = *(*int32)(unsafe.Add(a, uint32(S)+16))
	if aT != eQ {
		goto C
	}
	eR = *(*int32)(unsafe.Add(a, uint32(S)+12))
	aU = aR
	aV = eR
bG:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if aW == cn {
		goto bH
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+uint32(_consts[100]))))
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(cn)+uint32(_consts[100]))))
	if eS != eT {
		goto C
	}
bI:
	co = 1
	aU = aU + co
	aV = aV + co
	goto bG
f:
	goto bo
bz:
	eI = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if eI != 0 {
		goto D
	}
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(C)+80)))
	if eJ&8 != 0 {
		goto D
	}
	eK = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	eL = eK | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(eL)
D:
	eM = Fn20115(m, l0)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	g = eM
	goto bA
bB:
	aS = aR + 1
	cb = ca
	cc = bn
bJ:
	cd = (cc + cb&223) * -1640531535
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if ce != 0 {
		aS = aS + 1
		cb = ce
		cc = cd
		goto bJ
	}
	aT = cd
	goto bC
bD:
	eO = *(*int32)(unsafe.Add(a, uint32(R)+56))
	eP = base.I32_rem_u_s(aT, eO)
	cg = cf + eP<<3
	ch = cg
	ci = cg + 4
	goto bE
r:
	eU = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	if eU != 0 {
		U = 0
		goto s
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if cq == 0 {
		goto f
	}
	aY = cq
bK:
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+24)))
	if eV != 0 {
		goto E
	}
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(C)+34)))
	if eW&8 != 0 {
		goto E
	}
	cr = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	if cr != 0 {
		aY = cr
		goto bK
	}
	goto f
bL:
	aX = cj
	goto r
C:
	cp = cm - 1
	if cp != 0 {
		cl = S
		cm = cp
		goto bF
	}
	goto bL
bH:
	if aW != 0 {
		goto bI
	}
	aX = S
	goto r
s:
	e2 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	e3 = e2 | 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(e3)
	e4 = Fn20689(m, C, l1, 0)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	Fn20510(m, l0, e4, 0)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	e7 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	e8 = e7 & 65534
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(e8)
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+34)))
	if e9&8 != 0 {
		goto F
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)+108))
	ct = V + 2
	fa = *(*int32)(unsafe.Add(a, uint32(g)+112))
	if fa <= V {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(g)+108)) = V + 1
	fd = *(*int32)(unsafe.Add(a, uint32(g)+104))
	W = fd + V*20
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = cv
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = cv
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = ct
	*(*int64)(unsafe.Add(a, uint32(W))) = 60
bN:
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if cw == 0 {
		goto bO
	}
	X = cw
bP:
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if cx != 0 {
		goto bQ
	}
	a0 = l0
bR:
	fl = int32(*(*uint16)(unsafe.Add(a, uint32(a0)+27)))
	cy = 2
	fm = fl | cy
	*(*uint16)(unsafe.Add(a, uint32(a0)+27)) = uint16(fm)
	cz = 0
	fn = Fn20544(m, X, 72, 787, cy, cz, cz, -1)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	cA = *(*int32)(unsafe.Add(a, uint32(X)+108))
	if cA <= 0 {
		goto F
	}
	fp = *(*int32)(unsafe.Add(a, uint32(X)+104))
	fq = 4
	*(*uint16)(unsafe.Add(a, uint32(fp+cA*20-18))) = uint16(fq)
F:
	if U == 0 {
		goto f
	}
	cB = U ^ -1
	Y = *(*int32)(unsafe.Add(a, uint32(g)+12))
	fr = *(*int32)(unsafe.Add(a, uint32(Y)+64))
	fs = *(*int32)(unsafe.Add(a, uint32(Y)+68))
	if fr+fs < 0 {
		goto bS
	}
	fu = *(*int32)(unsafe.Add(a, uint32(Y)+72))
	fv = *(*int32)(unsafe.Add(a, uint32(g)+108))
	*(*int32)(unsafe.Add(a, uint32(fu+cB<<2))) = fv
	goto f
bT:
	eX = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	D = eX - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = D
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+108))
	eY = *(*int32)(unsafe.Add(a, uint32(g)+112))
	if eY <= aZ {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(g)+108)) = aZ + 1
	e1 = *(*int32)(unsafe.Add(a, uint32(g)+104))
	T = e1 + aZ*20
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = cs
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = cs
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(T))) = 4294967356
	U = D
	goto s
E:
	goto bT
bU:
	eZ = Fn20127(m, g, 60, 1, D, 0)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	U = D
	goto s
bM:
	cu = 0
	fb = Fn20127(m, g, 60, cu, ct, cu)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	goto bN
bO:
	fe = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if fe != 0 {
		goto G
	}
	ff = *(*int32)(unsafe.Add(a, uint32(l0)))
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(ff)+80)))
	if fg&8 != 0 {
		goto G
	}
	fh = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	fi = fh | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(fi)
G:
	fj = Fn20115(m, l0)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	X = fj
	goto bP
bQ:
	a0 = cx
	goto bR
bS:
	Fn20684(m, Y, g, cB)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	goto f
bp:
	fy = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if fy != 0 {
		goto H
	}
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(E)+80)))
	if fz&8 != 0 {
		goto H
	}
	fA = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	fB = fA | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(fB)
H:
	fC = Fn20115(m, l0)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	e = fC
	goto bq
br:
	t = cD
	goto bs
bt:
	a3 = 0
	fL = Fn20127(m, e, 172, a3, a3, a3)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	goto B
I:
	if a9 != 0 {
		goto bV
	}
bW:
	cQ = f<<4 + fx
	cR = *(*int32)(unsafe.Add(a, uint32(b)))
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if fZ&8 != 0 {
		goto bX
	}
	cS = cR
bY:
	f3 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = cS
	*(*int32)(unsafe.Add(a, uint32(s))) = f3
	Fn20562(m, l0, 9266774, s)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+43)))
	if l2 != 0 {
		goto bZ
	}
	if cT&255 == 1 {
		goto b0
	}
	cU = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bb = 0
J:
	cV = bb - 1
	if uint32(cU) <= uint32(cV) {
		goto b1
	}
	bc = 0
b2:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if cW != 0 {
		goto b3
	}
	x = bc
b4:
	if x != 0 {
		goto b5
	}
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(b)+43)))
	c2 = ga
b6:
	if c2&255 != 1 {
		goto b7
	}
b0:
	gb = *(*int32)(unsafe.Add(a, uint32(b)))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+108))
	gc = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if gc <= ac {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = ac + 1
	gf = *(*int32)(unsafe.Add(a, uint32(e)+104))
	ad = gf + ac*20
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(ad))) = 174
	bh = ac
b9:
	gg = *(*int32)(unsafe.Add(a, uint32(e)))
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(gg)+87)))
	if gh == 0 {
		goto ca
	}
cb:
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if c5 != 0 {
		goto cc
	}
	bi = l0
cd:
	gl = int32(*(*uint16)(unsafe.Add(a, uint32(bi)+27)))
	gm = gl | 2
	*(*uint16)(unsafe.Add(a, uint32(bi)+27)) = uint16(gm)
b7:
	gn = *(*int32)(unsafe.Add(a, uint32(b)))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+108))
	gp = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if gp <= ae {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = ae + 1
	gs = *(*int32)(unsafe.Add(a, uint32(e)+104))
	af = gs + ae*20
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(af))) = 153
	bj = ae
cf:
	gt = *(*int32)(unsafe.Add(a, uint32(e)))
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(gt)+87)))
	if gu == 0 {
		goto cg
	}
ch:
	gy = *(*int32)(unsafe.Add(a, uint32(l0)))
	gz = *(*int32)(unsafe.Add(a, uint32(gy)+16))
	gA = *(*int32)(unsafe.Add(a, uint32(gz+f<<4)+12))
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	c8 = gB + 1
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	gC = *(*int32)(unsafe.Add(a, uint32(F)+112))
	bk = *(*int32)(unsafe.Add(a, uint32(F)+108))
	if gC <= bk {
		goto ci
	}
	c9 = 1
	*(*int32)(unsafe.Add(a, uint32(F)+108)) = bk + c9
	gF = *(*int32)(unsafe.Add(a, uint32(F)+104))
	G = gF + bk*20
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = c8
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = c9
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(G))) = 102
cj:
	gG = *(*int32)(unsafe.Add(a, uint32(E)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(gG+f<<4)+12))
	da = int32(*(*uint16)(unsafe.Add(a, uint32(bl)+78)))
	if da&2 != 0 {
		goto ck
	}
cl:
	m.G0 = s + 32
	goto b
bu:
	a9 = cG
	goto I
cm:
	a9 = cM
	goto I
K:
	cO = *(*int32)(unsafe.Add(a, uint32(a5)))
	if cO != 0 {
		aa = cN
		a5 = cO
		goto bv
	}
	goto cm
t:
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = aa
	cM = n
	cN = n
	goto K
n:
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if fW != 151 {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = a4
	fX = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = fX
	goto t
bx:
	if a8 != 0 {
		goto by
	}
	if a4 != cH {
		goto t
	}
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(n)+10)))
	if fT != 0 {
		goto t
	}
	goto n
cn:
	cM = aa
	cN = aa
	goto K
bV:
	ba = a9
co:
	Fn20690(m, l0, ba)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ba)+32))
	if cP != 0 {
		ba = cP
		goto co
	}
	goto bW
bX:
	f0 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = cR
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = f0
	Fn20562(m, l0, 9064169, s+16)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(b)))
	cS = f2
	goto bY
bZ:
	c2 = cT
	goto b6
b1:
	bc = cU
	goto b2
b3:
	bd = cW
	ab = bc
cp:
	be = *(*int32)(unsafe.Add(a, uint32(bd)+44))
	if uint32(ab) < uint32(be) {
		goto cq
	}
	cX = ab
cr:
	if uint32(cV) < uint32(be) {
		goto cs
	}
	bf = cX
ct:
	cY = *(*int32)(unsafe.Add(a, uint32(bd)+20))
	if cY != 0 {
		bd = cY
		ab = bf
		goto cp
	}
	x = bf
	goto b4
cq:
	cX = be
	goto cr
cs:
	bf = ab
	goto ct
b5:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cZ == 0 {
		goto cu
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+16))
	bg = f7 + 12
	c0 = -1
cv:
	c1 = c0 + 1
	f8 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if cZ != f8 {
		bg = bg + 16
		c0 = c1
		goto cv
	}
	Fn20670(m, l0, x, c1)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	bb = x
	goto J
cu:
	Fn20670(m, l0, x, -32768)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	bb = x
	goto J
b8:
	c3 = 0
	gd = Fn20127(m, e, 174, f, c3, c3)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	bh = gd
	goto b9
ca:
	gi = *(*int32)(unsafe.Add(a, uint32(e)+104))
	if bh < 0 {
		goto cw
	}
	c4 = bh
cx:
	Fn20118(m, e, gi+c4*20, gb, 0)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	goto cb
cw:
	gj = *(*int32)(unsafe.Add(a, uint32(e)+108))
	c4 = gj - 1
	goto cx
cc:
	bi = c5
	goto cd
ce:
	c6 = 0
	gq = Fn20127(m, e, 153, f, c6, c6)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	bj = gq
	goto cf
cg:
	gv = *(*int32)(unsafe.Add(a, uint32(e)+104))
	if bj < 0 {
		goto cy
	}
	c7 = bj
cz:
	Fn20118(m, e, gv+c7*20, gn, 0)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	goto ch
cy:
	gw = *(*int32)(unsafe.Add(a, uint32(e)+108))
	c7 = gw - 1
	goto cz
ci:
	gD = Fn20127(m, F, 102, f, 1, c8)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	goto cj
ck:
	db = *(*int32)(unsafe.Add(a, uint32(bl)+16))
	if db != 0 {
		goto cA
	}
	df = bl
	dg = da
cB:
	gL = dg & 65533
	*(*uint16)(unsafe.Add(a, uint32(df)+78)) = uint16(gL)
	goto cl
cA:
	bm = db
cC:
	dc = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(dc)+43)))
	if gH == 2 {
		goto cD
	}
L:
	dd = *(*int32)(unsafe.Add(a, uint32(bm)))
	if dd != 0 {
		bm = dd
		goto cC
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(E)+16))
	de = *(*int32)(unsafe.Add(a, uint32(gJ+f<<4)+12))
	gK = int32(*(*uint16)(unsafe.Add(a, uint32(de)+78)))
	df = de
	dg = gK
	goto cB
cD:
	Fn20478(m, E, dc)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	goto L
	goto L
}
func Fn20632(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var an, I, e, J, K, b, d, ao, aV, k, di, w, h, r, dj, dk int32
	var aW, aX, dl, bA, bB, f, dm, bC, dn, do, dp, dq, dr, aY, ds, dt int32
	var du, dv, ap, aZ, a0, aq, ar, dw, x, l, g, dx, bD, bE, y, z int32
	var A, bF, bG, u, bH, bI, bJ, bK, bL, bM, bN, as, bO, bP, a1, bQ int32
	var bR, a2, a3, a4, bS, bT, bU, bV, a5, bW, bX, bY, dy, dz, dA, dB int32
	var dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, v, i, bZ int32
	var dP, dQ, L, dR, at, a6, dS, b0, dT, dU, dV, au, b1, N, dW, av int32
	var a7, dX, dY, dZ, d0, b2, O, P, aw, d1, b3, b4, a8, a9, ba, bb int32
	var bc, d2, b5, b6, bd, b7, b8, b9, ca, cb, cc, d3, d4, d5, d6, d7 int32
	var d8, d9, be, cd, ce, cf, cg, ch, ci, cj, c, s, B, C, Q, j int32
	var ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ck, cl, cm, R, cn, bf int32
	var D, bg, ek, el, em, en, S, co, bh, eo, ep, eq, er, T, cp, ax int32
	var ay, cq, es, az, E, cr, n, cs, o, et, ct, eu, cu, ev, aA, bi int32
	var ew, ex, ey, ez, U, cv, cw, eA, eB, eC, bj, eD, cx, eE, eF, eG int32
	var aB, cy, cz, V, eH, eI, eJ, cA, bk, eK, eL, eM, eN, W, cB, cC int32
	var X, cD, eO, eP, eQ, bl, eR, cE, eS, eT, eU, aC, bm, cF, aD, eV int32
	var eW, eX, Y, eY, cG, t, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8 int32
	var e9, fa, fb, fc, fd, fe, ff, aE, fg, fh, fi, fj, Z, cH, aF, aG int32
	var fk, fl, fm, fn, aa, cI, cJ, bn, fo, cK, fp, fq, fr, aH, cL, p int32
	var q, fs, ft, F, cM, fu, cN, cO, aI, fv, fw, fx, fy, ab, cP, aJ int32
	var bo, fz, fA, fB, fC, ac, cQ, bp, fD, cR, fE, fF, fG, aK, cS, ad int32
	var bq, br, aL, fH, fI, fJ, fK, ae, cT, af, bs, fL, fM, fN, fO, ag int32
	var cU, bt, fP, cV, fQ, fR, fS, aM, cW, G, fT, fU, fV, fW, ah, cX int32
	var bu, fX, fY, fZ, f0, ai, cY, bv, f1, cZ, f2, f3, f4, aN, c0, aO int32
	var aP, f5, f6, f7, c1, f8, f9, ga, gb, aj, c2, gc, c3, bw, gd, ge int32
	var gf, gg, ak, c4, c5, bx, gh, gi, c6, aQ, gj, gk, gl, gm, gn, gp int32
	var gq, gr, gs, aR, gt, gu, c7, aS, gv, gw, gx, gy, gz, gA, gB, gC int32
	var gD, gE, al, by, bz, gF, gG, gH, gI, am, c8, c9, aT, gJ, gK, gL int32
	var gM, gN, da, gO, gP, db, gQ, dc, dd, de, gR, gS, gT, df, gU, dg int32
	var gV, dh int32
	var H, aU, gW int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dJ, dL, dT, ee, eh, el, ep, eB, eE, eP, eS, fa, fc, fp, fA, fE
	_, _, _, _, _, _, _, _, _, _, _, _, _ = fM, fQ, fU, fY, f2, f9, gc, ge, gh, gr, gC, gG, gO
	an = 0
	I = m.G0
	e = I + -64
	m.G0 = e
	J = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	K = J - 2
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = K
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	aV = *(*int32)(unsafe.Add(a, uint32(ao)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if k == 136 {
		x = ao
		l = aV
		goto f
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if di != 0 {
		x = ao
		l = aV
		goto f
	}
	w = 1
	h = ao
	r = aV
t:
	dj = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	if dk < w {
		x = h
		l = r
		goto f
	}
	if r <= 0 {
		goto u
	}
	aW = h + 20
	aX = 0
v:
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(aW))))
	if w == dl {
		bB = aX
		goto h
	}
	bA = aX + 1
	if r != bA {
		aW = aW + 16
		aX = bA
		goto v
	}
w:
	f = Fn19943(m, d, 52)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	if f == 0 {
		dh = 7
		goto x
	}
	H = 0
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = H
	*(*int64)(unsafe.Add(a, uint32(f))) = H
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = H
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = H
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = bC
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = H
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = H
	dn = 65535
	*(*uint16)(unsafe.Add(a, uint32(f)+34)) = uint16(dn)
	do = 156
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(do)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 276826112
	if h == bC {
		goto y
	}
	aY = *(*int32)(unsafe.Add(a, uint32(h)))
	ds = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aY < ds {
		goto z
	}
	dt = *(*int32)(unsafe.Add(a, uint32(l0)))
	du = Fn20575(m, dt, h, f)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	ap = du
A:
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = ap
	if ap != 0 {
		a0 = ap
		goto i
	}
	aq = 0
	ar = r
j:
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if dw == 0 {
		w = w + 1
		h = aq
		r = ar
		goto t
	}
	x = aq
	l = ar
f:
	g = Fn19943(m, d, base.I64_extend_i32_u(l<<2+4))
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	if g == 0 {
		v = an
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	bD = 1
	if l <= 0 {
		goto k
	}
	bE = l & 3
	if uint32(l) < 4 {
		goto B
	}
	y = g + 16
	z = bD
	A = x + 68
	bF = an
C:
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(A-48))))
	u = 1
	*(*int32)(unsafe.Add(a, uint32(y-12))) = bG - u
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(A-32))))
	*(*int32)(unsafe.Add(a, uint32(y-8))) = bH - u
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(A-16))))
	*(*int32)(unsafe.Add(a, uint32(y-4))) = bI - u
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	*(*int32)(unsafe.Add(a, uint32(y))) = bJ - u
	if z != bG {
		goto D
	}
	bK = bF
E:
	if bH != z+1 {
		goto F
	}
	bL = bK
G:
	if bI != z+2 {
		goto H
	}
	bM = bL
I:
	bN = z + 3
	if bJ != bN {
		goto J
	}
	as = bM
K:
	bO = z + 4
	bP = A - -64
	if bN != l&2147483644 {
		y = y + 16
		z = bO
		A = bP
		bF = as
		goto C
	}
	if bE == 0 {
		bY = as
		goto L
	}
	a1 = bO
	bQ = as
	bR = bP - 60
M:
	a2 = g + a1<<2
	a3 = a1
	a4 = bR + 12
	bS = bQ
	bT = bE
N:
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(a4))))
	bV = 1
	*(*int32)(unsafe.Add(a, uint32(a2))) = bU - bV
	if a3 != bU {
		goto O
	}
	a5 = bS
P:
	bW = 1
	bX = bT - bW
	if bX != 0 {
		a2 = a2 + 4
		a3 = a3 + bW
		a4 = a4 + 16
		bS = a5
		bT = bX
		goto N
	}
	bY = a5
L:
	if bY == 0 {
		goto k
	}
	v = g
b:
	i = J - 1
	bZ = Fn20633(m, l0, l1)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	if k == 136 {
		O = an
		P = 0
		goto l
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	L = dQ + 1
	dR = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	at = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = L + at
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dS = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dS <= a6 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a6 + 1
	dV = *(*int32)(unsafe.Add(a, uint32(b)+104))
	au = dV + a6*20
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(au)+16)) = b1
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = b1
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(au))) = 73
R:
	N = Fn20634(m, d, at, 1)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	if N == 0 {
		goto m
	}
	if at <= 0 {
		goto m
	}
	av = 0
	a7 = N + 20
S:
	dX = Fn20635(m, l0, l1, av)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = dX
	dZ = *(*int32)(unsafe.Add(a, uint32(N)+16))
	d0 = 0
	*(*uint8)(unsafe.Add(a, uint32(dZ+av))) = uint8(d0)
	b2 = av + 1
	if at != b2 {
		av = b2
		a7 = a7 + 4
		goto S
	}
m:
	if k == 135 {
		O = N
		P = L
		goto l
	}
	c = N
	s = l1
	B = L
	C = 0
e:
	Q = 0
	j = *(*int32)(unsafe.Add(a, uint32(s)+44))
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = Q
	*(*int32)(unsafe.Add(a, uint32(s)+44)) = Q
	ea = *(*int32)(unsafe.Add(a, uint32(l0)))
	eb = Fn20580(m, ea, x, Q)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = eb
	ed = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	ee = Fn20762(m, l0, l1, ed, 9061960)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	eg = *(*int32)(unsafe.Add(a, uint32(j)+40))
	eh = Fn20762(m, l0, j, eg, 9061960)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	Fn20605(m, l0, l1, i)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	if k != 136 {
		goto T
	}
	ck = 0
	cl = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cl == ck {
		ax = Q
		ay = ck
		goto g
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	R = cm + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = R
	cn = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if cn != 0 {
		goto U
	}
	bf = cl
V:
	D = cm + 1
	bg = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ek = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ek <= bg {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bg + 1
	en = *(*int32)(unsafe.Add(a, uint32(b)+104))
	S = en + bg*20
	co = 0
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = co
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = co
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(S))) = 82
X:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eo = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if eo <= bh {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bh + 1
	er = *(*int32)(unsafe.Add(a, uint32(b)+104))
	T = er + bh*20
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = cp
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = cp
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(T))) = 82
	ax = D
	ay = R
g:
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if cq != 0 {
		goto Z
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = 0
	az = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	E = az + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = E
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(e)+44)) = aU
	cr = 11
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(cr)
	*(*int64)(unsafe.Add(a, uint32(e)+52)) = aU
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aU
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(cr)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aU
	n = az + 1
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = n
	cs = 2
	o = az + cs
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o
	et = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	ct = (et + 120) & 255
	if uint32(ct) <= uint32(cs) {
		goto ab
	}
	cu = 9074015
ac:
	*(*int32)(unsafe.Add(a, uint32(e))) = cu
	Fn20603(m, l0, 1, 9234739, e)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bi = aA + 1
	ew = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ew <= aA {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bi
	ez = *(*int32)(unsafe.Add(a, uint32(b)+104))
	U = ez + aA*20
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = cv
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = bi
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = cv
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(U))) = 11
	cw = aA
ae:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ax
	Fn20603(m, l0, 1, 9028707, 0)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	eB = Fn20496(m, l0, j, I+-28)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eD = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if eD <= bj {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bj + 1
	eG = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aB = eG + bj*20
	*(*int32)(unsafe.Add(a, uint32(aB)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(aB)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(aB))) = 70
ag:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(cy)+32)) = cz
	*(*uint8)(unsafe.Add(a, uint32(cy)+19)) = uint8(cz)
	V = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eH = *(*int32)(unsafe.Add(a, uint32(b)))
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(eH)+87)))
	if eI != 0 {
		goto ah
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cA = eJ + cw*20
ai:
	*(*int32)(unsafe.Add(a, uint32(cA)+8)) = V
	bk = V + 1
	eK = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if eK <= V {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bk
	eN = *(*int32)(unsafe.Add(a, uint32(b)+104))
	W = eN + V*20
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = cB
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = bk
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = cB
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(W))) = 11
	cC = V
ak:
	X = az + 3
	gW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = cD
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ay
	Fn20603(m, l0, 1, 9028598, cD)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	eP = Fn20496(m, l0, l1, I+-56)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = gW
	bl = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eR = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if eR <= bl {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bl + 1
	eU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aC = eU + bl*20
	*(*int32)(unsafe.Add(a, uint32(aC)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(aC)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(aC))) = 70
am:
	bm = 0
	cF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(cF)+32)) = bm
	*(*uint8)(unsafe.Add(a, uint32(cF)+19)) = uint8(bm)
	aD = Fn20798(m, l0, l1, I+-28, l2, X, B, c, i)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	if C != 0 {
		goto an
	}
	Y = bm
ao:
	if c == 0 {
		goto c
	}
	eY = *(*int32)(unsafe.Add(a, uint32(c)))
	cG = eY - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = cG
	if cG != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eZ = *(*int32)(unsafe.Add(a, uint32(t)+356))
	if uint32(eZ) <= uint32(c) {
		goto n
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(t)+348))
	if uint32(e0) <= uint32(c) {
		goto ap
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(t)+352))
	if uint32(c) < uint32(e2) {
		goto n
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(t)+336))
	*(*int32)(unsafe.Add(a, uint32(c))) = e3
	*(*int32)(unsafe.Add(a, uint32(t)+336)) = c
c:
	if 2 <= uint32((k+119)&255) {
		goto aq
	}
	if k != 138 {
		cN = i
		cO = i
		goto o
	}
	cM = int32(*(*int16)(unsafe.Add(a, uint32(j)+2)))
	fu = int32(*(*int16)(unsafe.Add(a, uint32(l1)+2)))
	if cM < fu {
		goto ar
	}
as:
	ad = i
	bq = i
	br = i
at:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fH = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if fH <= aL {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aL + 1
	fK = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ae = fK + aL*20
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = cT
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = cT
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(ae))) = 10
	af = aL
av:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fL = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if fL <= bs {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bs + 1
	fO = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ag = fO + bs*20
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = cU
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = cU
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = bq
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(ag))) = 12
ax:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fP = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if fP <= bt {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bt + 1
	fS = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aM = fS + bt*20
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(aM)+16)) = cW
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = cW
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(aM))) = 9
az:
	G = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if C != 0 {
		goto aA
	}
	aO = G + 1
p:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+108))
	f5 = *(*int32)(unsafe.Add(a, uint32(b)))
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(f5)+87)))
	if f6 != 0 {
		goto aB
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	c1 = f7 + cC*20
aC:
	*(*int32)(unsafe.Add(a, uint32(c1)+8)) = aP
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if f8 <= aP {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aP + 1
	gb = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aj = gb + aP*20
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = c2
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = c2
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(aj))) = 12
aE:
	gc = base.B2i32(k == 138)
	c3 = af + 1
	bw = *(*int32)(unsafe.Add(a, uint32(b)+108))
	gd = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if gd <= bw {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bw + 1
	gg = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ak = gg + bw*20
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = c4
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = c4
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(ak))) = 12
aG:
	if k == 138 {
		goto aH
	}
	c5 = c3
aI:
	if v != 0 {
		goto aJ
	}
	c7 = 1 - J
	aS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	gv = *(*int32)(unsafe.Add(a, uint32(aS)+64))
	gw = *(*int32)(unsafe.Add(a, uint32(aS)+68))
	if gv+gw < 0 {
		goto aK
	}
	gy = *(*int32)(unsafe.Add(a, uint32(aS)+72))
	gz = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(gy+c7<<2))) = gz
aL:
	gA = *(*int32)(unsafe.Add(a, uint32(e)+48))
	gB = *(*int32)(unsafe.Add(a, uint32(e)+20))
	gC = Fn20544(m, b, 92, gA, gB, l, bZ, -9)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	gE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	al = gE
q:
	if k == 138 {
		goto aM
	}
	by = af
aN:
	if k == 136 {
		goto aO
	}
	bz = c5
aP:
	gF = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if gF <= al {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = al + 1
	gI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	am = gI + al*20
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = aO
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = bz
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(am))) = 14
aR:
	c8 = 0
	c9 = c8 - J
	aT = *(*int32)(unsafe.Add(a, uint32(b)+12))
	gJ = *(*int32)(unsafe.Add(a, uint32(aT)+64))
	gK = *(*int32)(unsafe.Add(a, uint32(aT)+68))
	if gJ+gK < c8 {
		goto aS
	}
	gM = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	gN = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(gM+c9<<2))) = gN
aT:
	da = *(*int32)(unsafe.Add(a, uint32(s)+44))
	if da != 0 {
		goto aU
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = s
	*(*int32)(unsafe.Add(a, uint32(s)+44)) = j
	db = *(*int32)(unsafe.Add(a, uint32(j)+40))
	if db != 0 {
		goto aW
	}
aX:
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	if dd != 0 {
		goto aY
	}
	dg = dc
aZ:
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = dg
	gV = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	dh = base.B2i32(gV != 0)
x:
	m.G0 = e - -64
	return dh
h:
	if bB != r {
		aq = h
		ar = r
		goto j
	}
	goto w
u:
	bB = 0
	goto h
a:
	return 0
i:
	*(*uint16)(unsafe.Add(a, uint32(a0+r<<4+20))) = uint16(w)
	aq = a0
	ar = r + 1
	goto j
z:
	*(*int32)(unsafe.Add(a, uint32(h))) = aY + 1
	aZ = h + 8 + aY<<4
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(aZ)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(aZ))) = f
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = h
	a0 = h
	goto i
y:
	dp = *(*int32)(unsafe.Add(a, uint32(l0)))
	dq = Fn20509(m, dp, f)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	ap = dq
	goto A
k:
	if d == 0 {
		goto r
	}
	dy = *(*int32)(unsafe.Add(a, uint32(d)+356))
	if uint32(dy) <= uint32(g) {
		goto s
	}
	dz = *(*int32)(unsafe.Add(a, uint32(d)+348))
	if uint32(dz) <= uint32(g) {
		goto a0
	}
	dB = *(*int32)(unsafe.Add(a, uint32(d)+352))
	if uint32(g) < uint32(dB) {
		goto s
	}
	dC = *(*int32)(unsafe.Add(a, uint32(d)+336))
	*(*int32)(unsafe.Add(a, uint32(g))) = dC
	*(*int32)(unsafe.Add(a, uint32(d)+336)) = g
	v = 0
	goto b
B:
	a1 = bD
	bQ = an
	bR = x + 8
	goto M
D:
	bK = u
	goto E
F:
	bL = u
	goto G
H:
	bM = u
	goto I
J:
	as = u
	goto K
O:
	a5 = bV
	goto P
r:
	dF = *(*int32)(unsafe.Add(a, _consts[101]))
	if dF != 0 {
		goto a1
	}
a2:
	dN = *(*int32)(unsafe.Add(a, _consts[102]))
	m.T0[dN].(func(*base.Module, int32))(m, g)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	v = 0
	goto b
s:
	dD = *(*int32)(unsafe.Add(a, uint32(d)+528))
	if dD == 0 {
		goto r
	}
	Fn19923(m, d, g)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	v = 0
	goto b
a0:
	dA = *(*int32)(unsafe.Add(a, uint32(d)+344))
	*(*int32)(unsafe.Add(a, uint32(g))) = dA
	*(*int32)(unsafe.Add(a, uint32(d)+344)) = g
	v = 0
	goto b
a1:
	dG = *(*int32)(unsafe.Add(a, _consts[103]))
	dH = m.T0[dG].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	dJ = 25704416
	dK = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, _consts[104])) = dK - dH
	dL = 25704452
	dM = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int32)(unsafe.Add(a, _consts[105])) = dM - 1
	goto a2
l:
	aw = 1
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+82)))
	if d1&32 != 0 {
		goto a3
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if b3 == 0 {
		goto a4
	}
	a8 = l1
	ba = b3
	bc = 1
	b4 = a8
	a9 = ba
	bb = bc
a5:
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	if k == d2 {
		goto a6
	}
	bd = bb
a7:
	if uint32(bd) < 4 {
		goto a8
	}
	b7 = bd - 3
	b8 = 1
	b9 = int32(uint32(b7)>>(uint(b8)%32)) + b8
	ca = b9 & 7
	if 14 <= uint32(b7) {
		goto a9
	}
	ce = l1
ba:
	cf = ce
	cg = ca
bb:
	ch = *(*int32)(unsafe.Add(a, uint32(cf)+44))
	ci = cg - 1
	if ci != 0 {
		cf = ch
		cg = ci
		goto bb
	}
	cj = ch
bc:
	c = O
	s = cj
	B = P
	C = aw
	goto e
Q:
	b0 = 0
	dT = Fn20127(m, b, 73, b0, L, b0)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	goto R
a3:
	c = O
	s = l1
	B = P
	C = aw
	goto e
a4:
	c = O
	s = l1
	B = P
	C = aw
	goto e
a6:
	b5 = bb + 1
	b6 = *(*int32)(unsafe.Add(a, uint32(a9)+44))
	if b6 != 0 {
		a8 = a9
		ba = b6
		bc = b5
		b4 = a8
		a9 = ba
		bb = bc
		goto a5
	}
	bd = b5
	goto a7
a8:
	c = O
	s = l1
	B = P
	C = aw
	goto e
a9:
	cb = b9 & -8
	cc = l1
bd:
	d3 = *(*int32)(unsafe.Add(a, uint32(cc)+44))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+44))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+44))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+44))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+44))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+44))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+44))
	be = *(*int32)(unsafe.Add(a, uint32(d9)+44))
	cd = cb - 8
	if cd != 0 {
		cb = cd
		cc = be
		goto bd
	}
	if ca == 0 {
		cj = be
		goto bc
	}
	ce = be
	goto ba
T:
	ax = Q
	ay = 0
	goto g
U:
	bf = cn + 1
	goto V
W:
	el = Fn20127(m, b, 82, bf, D, 0)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	goto X
Y:
	ep = Fn20127(m, b, 82, D, R, 0)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	ax = D
	ay = R
	goto g
Z:
	Fn19924(m, d, cq)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	goto aa
ab:
	eu = *(*int32)(unsafe.Add(a, uint32(ct<<2)+uint32(_consts[106])))
	cu = eu
	goto ac
ad:
	ex = Fn20127(m, b, 11, n, 0, bi)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	cw = ex
	goto ae
af:
	cx = 0
	eE = Fn20127(m, b, 70, n, cx, cx)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	goto ag
ah:
	cA = 25704920
	goto ai
aj:
	eL = Fn20127(m, b, 11, o, 0, bk)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	cC = eL
	goto ak
al:
	cE = 0
	eS = Fn20127(m, b, 70, o, cE, cE)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	goto am
an:
	eW = Fn20798(m, l0, l1, I+-56, l2, E, B, c, i)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	Y = eW
	goto ao
n:
	e4 = *(*int32)(unsafe.Add(a, uint32(t)+528))
	if e4 != 0 {
		goto be
	}
	e6 = *(*int32)(unsafe.Add(a, _consts[101]))
	if e6 != 0 {
		goto bf
	}
bg:
	fe = *(*int32)(unsafe.Add(a, _consts[102]))
	m.T0[fe].(func(*base.Module, int32))(m, c)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	goto c
ap:
	e1 = *(*int32)(unsafe.Add(a, uint32(t)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = e1
	*(*int32)(unsafe.Add(a, uint32(t)+344)) = c
	goto c
be:
	Fn19923(m, t, c)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	goto c
bf:
	e7 = *(*int32)(unsafe.Add(a, _consts[103]))
	e8 = m.T0[e7].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	fa = 25704416
	fb = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, _consts[104])) = fb - e8
	fc = 25704452
	fd = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int32)(unsafe.Add(a, _consts[105])) = fd - 1
	goto bg
o:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fv = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if fv <= aI {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aI + 1
	fy = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ab = fy + aI*20
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = cP
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = cP
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(ab))) = 10
	aJ = aI
bi:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fz = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if fz <= bo {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bo + 1
	fC = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ac = fC + bo*20
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = cQ
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = cQ
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(ac))) = 12
bk:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fD = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if fD <= bp {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bp + 1
	fG = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aK = fG + bp*20
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(aK)+16)) = cS
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = cS
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = aJ
	*(*int64)(unsafe.Add(a, uint32(aK))) = 9
bm:
	ad = aJ
	bq = cN
	br = cO
	goto at
aq:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fg = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if fg <= aE {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aE + 1
	fj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Z = fj + aE*20
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = cH
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = cH
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(Z))) = 10
	aF = aE
bo:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fk = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if fk <= aG {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aG + 1
	fn = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aa = fn + aG*20
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = cI
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = cI
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(aa))) = 12
	cJ = aG
bq:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fo = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if fo <= bn {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bn + 1
	fr = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aH = fr + bn*20
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(aH)+16)) = cL
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = cL
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = aF
	*(*int64)(unsafe.Add(a, uint32(aH))) = 9
bs:
	p = int32(*(*int16)(unsafe.Add(a, uint32(l1)+2)))
	q = int32(*(*int16)(unsafe.Add(a, uint32(j)+2)))
	if q <= p {
		goto bt
	}
	if p+49 < q {
		F = q
		goto d
	}
	if p+31 < q {
		F = q + 1
		goto d
	}
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(q-p)+uint32(_consts[107]))))
	F = q + ft
d:
	*(*uint16)(unsafe.Add(a, uint32(l1)+2)) = uint16(F)
	cN = aF
	cO = cJ
	goto o
bn:
	fh = Fn20127(m, b, 10, E, Y, 0)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	aF = fh
	goto bo
bp:
	fl = Fn20127(m, b, 12, o, i, 0)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	cJ = fl
	goto bq
br:
	cK = 0
	fp = Fn20127(m, b, 9, cK, aF, cK)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	goto bs
bt:
	if q+49 < p {
		F = p
		goto d
	}
	if q+31 < p {
		F = p + 1
		goto d
	}
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(p-q)+uint32(_consts[107]))))
	F = p + fs
	goto d
ar:
	*(*uint16)(unsafe.Add(a, uint32(l1)+2)) = uint16(cM)
	goto as
bh:
	fw = Fn20127(m, b, 10, X, aD, 0)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	aJ = fw
	goto bi
bj:
	fA = Fn20127(m, b, 12, n, i, 0)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	goto bk
bl:
	cR = 0
	fE = Fn20127(m, b, 9, cR, aJ, cR)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	goto bm
au:
	fI = Fn20127(m, b, 10, X, aD, 0)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	af = fI
	goto av
aw:
	fM = Fn20127(m, b, 12, n, bq, 0)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	goto ax
ay:
	cV = 0
	fQ = Fn20127(m, b, 9, cV, K, cV)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	goto az
aA:
	fT = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if fT <= G {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = G + 1
	fW = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ah = fW + G*20
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = cX
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = cX
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(ah))) = 10
bv:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fX = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if fX <= bu {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bu + 1
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ai = f0 + bu*20
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = cY
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = cY
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(ai))) = 12
bx:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+108))
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if f1 <= bv {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bv + 1
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aN = f4 + bv*20
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(aN)+16)) = c0
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = c0
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(aN))) = 9
	aO = G
	goto p
bu:
	fU = Fn20127(m, b, 10, E, Y, 0)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	goto bv
bw:
	fY = Fn20127(m, b, 12, o, ad, 0)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	goto bx
by:
	cZ = 0
	f2 = Fn20127(m, b, 9, cZ, K, cZ)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	aO = G
	goto p
aB:
	c1 = 25704920
	goto aC
aD:
	f9 = Fn20127(m, b, 12, n, br, 0)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	goto aE
aF:
	ge = Fn20127(m, b, 12, o, ad, 0)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	goto aG
aH:
	c5 = af
	goto aI
aJ:
	bx = 0
	gh = Fn20544(m, b, 91, bx, bx, bx, v, -15)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	c6 = 1 - J
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	gj = *(*int32)(unsafe.Add(a, uint32(aQ)+64))
	gk = *(*int32)(unsafe.Add(a, uint32(aQ)+68))
	if gj+gk < 0 {
		goto bz
	}
	gm = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	gn = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(gm+c6<<2))) = gn
bA:
	gp = *(*int32)(unsafe.Add(a, uint32(e)+48))
	gq = *(*int32)(unsafe.Add(a, uint32(e)+20))
	gr = Fn20544(m, b, 92, gp, gq, l, bZ, -9)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aR <= 0 {
		al = aR
		goto q
	}
	gt = *(*int32)(unsafe.Add(a, uint32(b)+104))
	gu = 1
	*(*uint16)(unsafe.Add(a, uint32(gt+aR*20-18))) = uint16(gu)
	al = aR
	goto q
bz:
	Fn20684(m, aQ, b, c6)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	goto bA
aK:
	Fn20684(m, aS, b, c7)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	goto aL
aM:
	by = c3
	goto aN
aO:
	bz = af
	goto aP
aQ:
	gG = Fn20127(m, b, 14, by, bz, aO)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	goto aR
aS:
	Fn20684(m, aT, b, c9)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	goto aT
aU:
	gO = Fn20582(m, l0, 14126, da)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	goto aV
aW:
	Fn20133(m, d, db)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	goto aX
aY:
	de = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	gR = *(*int32)(unsafe.Add(a, uint32(de)))
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(gR)+87)))
	if gS != 0 {
		goto bB
	}
	gT = *(*int32)(unsafe.Add(a, uint32(de)+104))
	df = gT + dd*20
bC:
	gU = *(*int32)(unsafe.Add(a, uint32(df)+8))
	dg = gU
	goto aZ
bB:
	df = 25704920
	goto bC
}
func Fn21085(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ak, fS, b, R, c5, al, fT, c6, fU, fV, c7, fW, fX, c8, c9, da int32
	var fY, fZ, f0, am, db, f1, dc, dd, de, bx, df, a1, dg, dh, a2, di int32
	var f2, by, dj, f3, f4, bz, dk, f5, bA, dl, f6, bB, dm, f7, dn, do int32
	var bC, dp, dq, dr, bD, bE, ds, a3, bF, f8, f9, ga, gb, dt, F, du int32
	var an, gc, gd, ge, gf, dv, bG, gg, bH, gh, G, dw, gi, dx, gj, dy int32
	var bI, gk, S, gl, a4, bJ, dz, x, ao, q, l, ap, bK, gm, gn, dA int32
	var bL, gp, dB, gq, bM, r, T, H, bN, o, gr, gs, gt, bO, bP, y int32
	var bQ, bR, bS, dC, dD, dE, bT, dF, bU, gu, a5, dG, gv, gw, dH, gx int32
	var dI, bV, aq, ar, z, U, I, gy, gz, dJ, gA, gB, dK, V, dL, gC int32
	var gD, gE, gF, dM, gG, gH, gI, a6, gJ, gK, dN, gL, gM, gN, gO, bW int32
	var dO, gP, dP, bX, gQ, dQ, gR, gS, gT, bY, gU, gV, dR, dS, d, dT int32
	var gW, gX, gY, as, at, bZ, a7, gZ, b0, b1, g0, g1, dU, dV, W, b2 int32
	var a8, dW, g2, dX, dY, g3, g4, g5, dZ, a9, d0, d1, b3, b4, d2, g6 int32
	var b5, d3, b6, A, g7, g8, g9, ha, hb, hc, hd, he, d4, b7, hf, hg int32
	var hh, d5, d6, b8, hi, d7, hj, hk, hl, b9, hm, hn, d8, d9, ho, hp int32
	var hq, hr, ea, eb, ca, hs, ec, ht, hu, hv, cb, hw, hx, ed, ee, e int32
	var X, hy, hz, hA, au, av, cc, ba, hB, cd, ce, hC, hD, ef, eg, Y int32
	var cf, bb, eh, hE, ei, ej, hF, hG, hH, ek, bc, el, em, cg, ch, en int32
	var hI, ci, eo, cj, B, hJ, hK, hL, hM, hN, hO, hP, hQ, ep, ck, hR int32
	var hS, hT, eq, er, cl, hU, es, hV, hW, hX, cm, hY, hZ, et, eu, h0 int32
	var h1, J, cn, h2, h3, s, Z, ev, h4, h5, h6, aw, co, ew, h7, bd int32
	var be, h8, ex, h9, ia, ib, ax, ic, id, ie, ig, ey, ez, ih, eA, ii int32
	var ij, ik, il, im, in, io, ip, iq, ir, is, eB, it, iu, bf, iv, iw int32
	var ix, iy, iz, iA, k, cp, iB, eC, iC, cq, iD, iE, iF, iG, iH, bg int32
	var eD, eE, eF, eG, iI, iJ, iK, iL, eH, iM, iN, cr, p, cs, n, iO int32
	var f, ct, iP, bh, c, iQ, bi, iR, eI, iS, iT, eJ, bj, eK, iU, iV int32
	var iW, iX, iY, iZ, i0, i1, i2, i3, i4, i5, eL, i6, i7, eM, i8, i9 int32
	var eN, ja, ay, K, eO, jb, jc, eP, jd, cu, eQ, bk, aa, az, ab, eR int32
	var eS, je, jf, eT, jg, cv, eU, g, jh, ji, jj, aA, aB, cw, bl, jk int32
	var cx, cy, jl, jm, eV, eW, ac, cz, bm, eX, jn, eY, eZ, jo, jp, jq int32
	var e0, bn, e1, e2, cA, cB, e3, jr, cC, e4, cD, C, js, jt, ju, jv int32
	var jw, jx, jy, jz, e5, cE, aC, L, aD, bo, jA, cF, e6, jB, jC, e7 int32
	var jD, cG, e8, ad, D, ae, e9, jE, cH, bp, fa, jF, jG, fb, jH, cI int32
	var bq, cJ, aE, br, jI, fc, jJ, bs, af, aF, fd, fe, jK, jL, ff, jM int32
	var cK, fg, jN, N, t, u, jO, jP, fh, fi, jQ, jR, fj, fk, jS, jT int32
	var fl, jU, cL, fm, h, fn, jV, jW, jX, aG, aH, cM, bt, jY, cN, cO int32
	var jZ, j0, fo, fp, ag, cP, bu, fq, j1, fr, fs, j2, j3, j4, ft, bv int32
	var fu, fv, cQ, cR, fw, j5, cS, fx, cT, E, j6, j7, j8, j9, ka, kb int32
	var kc, kd, fy, cU, aI, O, aJ, fz, cV, ke, cW, cX, fA, kf, kg, fB int32
	var kh, cY, fC, P, ah, ai, ki, kj, kk, kl, fD, fE, km, kn, ko, kp int32
	var kq, kr, ks, kt, ku, kv, aj, aK, fF, kw, bw, kx, ky, kz, kA, kB int32
	var kC, kD, kE, kF, kG, kH, cZ, aL, kI, kJ, kK, kL, kM, kN, kO, kP int32
	var kQ, kR, kS, kT, kU, aM int32
	var Q, kV, kW, kX, aN, c0, kY, aO, fG, fH, fI, i, c1, fJ, aP, aQ int64
	var v, c2, fK, aR, kZ, k0, k1, fL, fM, k2, fN, k3, fO, k4, fP, k5 int64
	var aS, aT, aU, aV, w, c3, fQ, aW, aX, aY, aZ, j, c4, fR, a0 int64
	_, _, _, _, _, _, _, _, _, _, _ = im, io, iz, i0, i2, kq, ks, kB, kD, kN, kP
	ak = 0
	fS = m.G0
	b = fS - 400
	m.G0 = b
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ak
	c5 = R + 32
	al = c5 + l2*12
	if l3 != 0 {
		goto M
	}
	c6 = ak
N:
	fU = *(*int32)(unsafe.Add(a, uint32(l0)))
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+68))
	base.MemoryFill(m, b+40, int32(0), int32(96))
	c7 = *(*int32)(unsafe.Add(a, uint32(al)))
	if c7 != 0 {
		goto O
	}
	am = l0 + 44
	db = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if db != 0 {
		a3 = ak
		bF = db
		goto k
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(R)+24))
	if 2000 <= f1 {
		goto P
	}
	dd = 0
	base.MemoryFill(m, b+144, dd, int32(252))
	de = *(*int32)(unsafe.Add(a, uint32(R)+28))
	if dd < de {
		goto Q
	}
R:
	do = -32
	bC = b + 144
S:
	dp = do + 32
	dq = *(*int32)(unsafe.Add(a, uint32(bC)))
	if dq == -1 {
		do = dp
		bC = bC + 4
		goto S
	}
	dr = dp
	bD = 0
T:
	bE = 1
	ds = dr + bE
	if int32(uint32(dq)>>(uint(bD)%32))&bE != 0 {
		dr = ds
		bD = bD + bE
		goto T
	}
	a3 = ds
	bF = 0
k:
	f8 = *(*int32)(unsafe.Add(a, uint32(R)+28))
	if f8-1 == l2 {
		goto U
	}
	dt = bF
	F = R
V:
	if dt != 0 {
		aM = b
		goto d
	}
	du = F + 32
	an = du + l2*12
	gc = *(*int32)(unsafe.Add(a, uint32(an+20)))
	gd = *(*int32)(unsafe.Add(a, uint32(an+16)))
	ge = Fn19928(m)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	if ge == 0 {
		goto W
	}
X:
	*(*int32)(unsafe.Add(a, uint32(am))) = 7
	aM = b
d:
	m.G0 = aM + 400
	return
M:
	fT = *(*int32)(unsafe.Add(a, uint32(l3)))
	c6 = fT
	goto N
g:
	bK = 0
	gm = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if gm == 1 {
		goto Y
	}
	dA = bK
Z:
	bL = 0
	Fn21173(m, l0, x, 32, bL, bL, bL, l2, l, b+140)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	dB = *(*int32)(unsafe.Add(a, uint32(b)+140))
	gq = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if gq != 0 {
		s = dB
		Z = bK
		goto h
	}
	bM = 0
	r = bM
	T = dB
	H = bM
	bN = bM
	o = bK
aa:
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(T)+16)))
	if gr != 0 {
		s = T
		Z = o
		goto h
	}
	gs = *(*int32)(unsafe.Add(a, uint32(T)+72))
	gt = int32(*(*uint16)(unsafe.Add(a, uint32(gs)+4)))
	bO = T + gt*104
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+152))
	y = *(*int32)(unsafe.Add(a, uint32(bO)+156))
	if H == y {
		goto ab
	}
ac:
	if l3 != 0 {
		goto ad
	}
ae:
	a5 = 0
	if y == a5 {
		goto af
	}
	if uint32(r) < uint32(y) {
		goto ag
	}
	dI = r
	bV = o
ah:
	if y != 0 {
		goto ai
	}
aj:
	aq = dI
	ar = y
	z = a5
	U = bV
e:
	I = bO + 80
	gy = *(*int32)(unsafe.Add(a, uint32(I)+96))
	if gy == 0 {
		goto ak
	}
al:
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if dJ|z == 0 {
		goto am
	}
	dK = dJ
	V = z
an:
	if dK == 0 {
		goto ao
	}
ap:
	if base.B2i32(fV != 1) == 0 {
		goto aq
	}
	hq = *(*int32)(unsafe.Add(a, uint32(I)+96))
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(I)+100)))
	ea = *(*int32)(unsafe.Add(a, uint32(b)+56))
	eb = ea + 9
	ca = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if uint32(eb) <= uint32(ca) {
		goto ar
	}
	if ca != 0 {
		goto as
	}
	ec = 64
at:
	aQ = base.I64_extend_i32_s(ec)
au:
	if uint64(aQ) < uint64(base.I64_extend_i32_u(eb)) {
		aQ = aQ << 1
		goto au
	}
	ht = *(*int32)(unsafe.Add(a, uint32(b)+52))
	hu = Fn19928(m)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	if hu != 0 {
		goto l
	}
	cb = Fn19932(m, ht, aQ)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	if cb == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cb
	*(*uint32)(unsafe.Add(a, uint32(b)+60)) = uint32(aQ)
	hx = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ed = cb
	ee = hx
av:
	e = ed + ee
	X = hq<<1 + hr
	if uint32(X) <= 127 {
		goto aw
	}
	if uint32(X) <= 16383 {
		goto ax
	}
	v = base.I64_extend_i32_s(X)
	if uint64(v) <= 72057594037927935 {
		goto ay
	}
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(v)
	cj = base.I32_wrap_i64(v)
	B = 128
	hJ = int32(uint32(cj)>>8) | B
	*(*uint8)(unsafe.Add(a, uint32(e)+7)) = uint8(hJ)
	hK = int32(uint32(cj)>>15) | B
	*(*uint8)(unsafe.Add(a, uint32(e)+6)) = uint8(hK)
	hL = int32(uint32(cj)>>22) | B
	*(*uint8)(unsafe.Add(a, uint32(e)+5)) = uint8(hL)
	hM = base.I32_wrap_i64(int64(uint64(v)>>29)) | B
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(hM)
	hN = base.I32_wrap_i64(int64(uint64(v)>>36)) | B
	*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(hN)
	hO = base.I32_wrap_i64(int64(uint64(v)>>43)) | B
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(hO)
	hP = base.I32_wrap_i64(int64(uint64(v)>>50)) | B
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(hP)
	hQ = base.I32_wrap_i64(int64(uint64(v)>>57)) | B
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(hQ)
	ep = 9
az:
	ck = ep
m:
	hR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ck + hR
aA:
	Fn21202(m, l0, I, b+40, 14183)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	J = V
b:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn21144(m, l0, cn, 0, 0)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if h3 == 0 {
		r = aq
		T = cn
		H = ar
		bN = J
		o = U
		goto aa
	}
	s = cn
	Z = U
h:
	ev = ao + 8
	Fn21196(m, l0, b+40, ev)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if h5 == 0 {
		goto aB
	}
aC:
	if 0 < l {
		goto aD
	}
aE:
	eE = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if eE == l {
		goto n
	}
	eF = (eE - l) * 56
	if eF == 0 {
		goto n
	}
	eG = *(*int32)(unsafe.Add(a, uint32(q)+8))
	base.MemoryCopy(m, eG, eG+l*56, eF)
n:
	iI = *(*int32)(unsafe.Add(a, uint32(x)+24))
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = iI - l
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	iJ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = iJ - l
	iK = *(*int32)(unsafe.Add(a, uint32(ev)))
	if iK != 0 {
		cZ = s
		aL = b
		goto o
	}
	iL = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	eH = 1
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = iL - eH
	iM = *(*int32)(unsafe.Add(a, uint32(x)+24))
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = iM - eH
	cZ = s
	aL = b
o:
	Fn21127(m, cZ)
	a = m.M
	kI = m.ExcPending
	if kI != 0 {
		goto a
	}
	if Z != 0 {
		goto aF
	}
aG:
	if l3 == 0 {
		aM = aL
		goto d
	}
	kT = *(*int32)(unsafe.Add(a, uint32(l3)))
	kU = *(*int32)(unsafe.Add(a, uint32(aL)+100))
	*(*int32)(unsafe.Add(a, uint32(l3))) = kT - kU
	aM = aL
	goto d
O:
	fW = *(*int32)(unsafe.Add(a, uint32(al+20)))
	fX = *(*int32)(unsafe.Add(a, uint32(al+16)))
	c8 = 56
	c9 = fW + fX*c8
	da = c9 - c8
	fY = *(*int32)(unsafe.Add(a, uint32(da)))
	Fn21191(m, l0, b+40, fY)
	a = m.M
	fZ = m.ExcPending
	if fZ == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
		f0 = *(*int32)(unsafe.Add(a, uint32(c9-48)))
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = f0 + 1
		x = R
		ao = da
		q = al
		l = c7
		ap = al + 12
		goto g
	}
a:
	return
P:
	dc = 13
	*(*int32)(unsafe.Add(a, uint32(am))) = dc
	a3 = ak
	bF = dc
	goto k
Q:
	bx = ak
aH:
	df = c5 + bx*12
	a1 = *(*int32)(unsafe.Add(a, uint32(df)+4))
	if a1 <= 0 {
		goto i
	}
	dg = *(*int32)(unsafe.Add(a, uint32(df)+8))
	dh = 0
	if a1 != 1 {
		goto aI
	}
	dl = dh
aJ:
	f6 = *(*int32)(unsafe.Add(a, uint32(dg+dl*56)))
	bB = f6 - 1
	if 1999 < uint32(bB) {
		goto i
	}
	dm = b + 144 + int32(uint32(bB)>>3)&536870908
	f7 = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = int32(int64(f7) | int64(int32(1)<<(uint(bB)%32)))
i:
	dn = bx + 1
	if dn != de {
		bx = dn
		goto aH
	}
	goto R
aI:
	a2 = dg
	di = dh
aK:
	f2 = *(*int32)(unsafe.Add(a, uint32(a2)))
	by = f2 - 1
	if uint32(by) <= 1999 {
		goto aL
	}
aM:
	f4 = *(*int32)(unsafe.Add(a, uint32(a2+56)))
	bz = f4 - 1
	if uint32(bz) <= 1999 {
		goto aN
	}
aO:
	bA = di + 2
	if a1&2147483646 != bA {
		a2 = a2 + 112
		di = bA
		goto aK
	}
	if a1&1 == 0 {
		goto i
	}
	dl = bA
	goto aJ
aL:
	dj = b + 144 + int32(uint32(by)>>3)&536870908
	f3 = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = int32(int64(f3) | int64(int32(1)<<(uint(by)%32)))
	goto aM
aN:
	dk = b + 144 + int32(uint32(bz)>>3)&536870908
	f5 = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = int32(int64(f5) | int64(int32(1)<<(uint(bz)%32)))
	goto aO
U:
	Fn21197(m, am, l1)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	ga = *(*int32)(unsafe.Add(a, uint32(am)))
	gb = *(*int32)(unsafe.Add(a, uint32(l1)))
	dt = ga
	F = gb
	goto V
aP:
	bH = an + 16
	gh = *(*int32)(unsafe.Add(a, uint32(bH)))
	G = bG + gh*56
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(G)+48)) = Q
	*(*int64)(unsafe.Add(a, uint32(G)+40)) = Q
	*(*int64)(unsafe.Add(a, uint32(G)+32)) = Q
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = Q
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(G))) = Q
	dw = an + 20
	*(*int32)(unsafe.Add(a, uint32(dw))) = bG
	gi = *(*int32)(unsafe.Add(a, uint32(am)))
	if gi != 0 {
		aM = b
		goto d
	}
	dx = an + 12
	Fn21191(m, l0, b+40, a3)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	dy = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = 1
	*(*int32)(unsafe.Add(a, uint32(bH))) = dy + bI
	gk = *(*int32)(unsafe.Add(a, uint32(dw)))
	S = gk + dy*56
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(S))) = a3
	gl = *(*int32)(unsafe.Add(a, uint32(F)+24))
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = gl + bI
	a4 = du + l2*12
	bJ = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	kV = *(*int64)(unsafe.Add(a, uint32(F)+16))
	if kV == 0 {
		x = F
		ao = S
		q = a4
		l = bJ
		ap = dx
		goto g
	}
	dz = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	kW = *(*int64)(unsafe.Add(a, uint32(dz)+16))
	*(*int64)(unsafe.Add(a, uint32(S)+16)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(dz+bJ*56-32)))
	*(*int64)(unsafe.Add(a, uint32(S)+24)) = kX
	x = F
	ao = S
	q = a4
	l = bJ
	ap = dx
	goto g
W:
	dv = 56
	bG = Fn19932(m, gc, base.I64_extend_i32_u(gd*dv+dv))
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	if bG != 0 {
		goto aP
	}
	goto X
Y:
	gn = *(*int32)(unsafe.Add(a, uint32(x)+28))
	dA = base.B2i32(gn == l2+2)
	goto Z
ab:
	if H <= 0 {
		aq = r
		ar = H
		z = bN
		U = o
		goto e
	}
	bQ = 0
	if H == bQ {
		bU = bQ
		goto p
	}
	bR = bP
	bS = o
	dC = H
aQ:
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	if dD == dE {
		goto aR
	}
	bU = dD - dE
p:
	if bU == 0 {
		aq = r
		ar = H
		z = bN
		U = o
		goto e
	}
	goto ac
aR:
	bT = 1
	dF = dC - bT
	if dF != 0 {
		bR = bR + bT
		bS = bS + bT
		dC = dF
		goto aQ
	}
	bU = bQ
	goto p
ad:
	gu = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if c6 < gu {
		s = T
		Z = o
		goto h
	}
	goto ae
af:
	aq = r
	ar = 0
	z = a5
	U = o
	goto e
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 7
	aq = r
	ar = 0
	z = a5
	U = o
	goto e
ag:
	if r != 0 {
		goto aS
	}
	dG = 64
aT:
	aN = base.I64_extend_i32_s(dG)
aU:
	if uint64(aN) < uint64(base.I64_extend_i32_u(y)) {
		aN = aN << 1
		goto aU
	}
	gv = Fn19928(m)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	if gv != 0 {
		goto q
	}
	dH = Fn19932(m, o, aN)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	if dH == 0 {
		goto q
	}
	dI = base.I32_wrap_i64(aN)
	bV = dH
	goto ah
aS:
	dG = r
	goto aT
ai:
	base.MemoryCopy(m, bV, bP, y)
	goto aj
ak:
	if dA != 0 {
		J = z
		goto b
	}
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(I)+100)))
	if gz == 0 {
		J = z
		goto b
	}
	goto al
am:
	Fn21192(m, l0, b+40, y, bP)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	gB = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	dK = gB
	V = 1
	goto an
ao:
	dL = *(*int32)(unsafe.Add(a, uint32(b)+140))
	gC = *(*int32)(unsafe.Add(a, uint32(dL)+72))
	gD = int32(*(*uint16)(unsafe.Add(a, uint32(gC)+4)))
	c0 = *(*int64)(unsafe.Add(a, uint32(dL+gD*104)+168))
	gE = *(*int32)(unsafe.Add(a, uint32(l0)))
	gF = *(*int32)(unsafe.Add(a, uint32(gE)+120))
	dM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	gG = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if gF <= dM+gG {
		goto aV
	}
	a6 = dM
aW:
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+97)))
	if gJ != 0 {
		goto aX
	}
	bW = a6
	dO = 1
aY:
	kY = *(*int64)(unsafe.Add(a, uint32(b)+88))
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	dP = bW + 9
	bX = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if uint32(dP) <= uint32(bX) {
		goto aZ
	}
	if bX != 0 {
		goto a0
	}
	dQ = 64
a1:
	aO = base.I64_extend_i32_s(dQ)
a2:
	if uint64(aO) < uint64(base.I64_extend_i32_u(dP)) {
		aO = aO << 1
		goto a2
	}
	gR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	gS = Fn19928(m)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	if gS != 0 {
		goto r
	}
	bY = Fn19932(m, gR, aO)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	if bY == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bY
	*(*uint32)(unsafe.Add(a, uint32(b)+60)) = uint32(aO)
	gV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dR = gV
	dS = bY
a3:
	d = dR + dS
	fG = 0
	if dO&1 != 0 {
		goto a4
	}
	fH = fG
a5:
	if gP != 0 {
		goto a6
	}
	fI = fH
a7:
	i = c0 - fI
	if uint64(i) <= 127 {
		goto a8
	}
	if uint64(i) <= 16383 {
		goto a9
	}
	if uint64(i) <= 72057594037927935 {
		goto ba
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(i)
	b6 = base.I32_wrap_i64(i)
	A = 128
	g7 = int32(uint32(b6)>>8) | A
	*(*uint8)(unsafe.Add(a, uint32(d)+7)) = uint8(g7)
	g8 = int32(uint32(b6)>>15) | A
	*(*uint8)(unsafe.Add(a, uint32(d)+6)) = uint8(g8)
	g9 = int32(uint32(b6)>>22) | A
	*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(g9)
	ha = base.I32_wrap_i64(int64(uint64(i)>>29)) | A
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(ha)
	hb = base.I32_wrap_i64(int64(uint64(i)>>36)) | A
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(hb)
	hc = base.I32_wrap_i64(int64(uint64(i)>>43)) | A
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(hc)
	hd = base.I32_wrap_i64(int64(uint64(i)>>50)) | A
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(hd)
	he = base.I32_wrap_i64(int64(uint64(i)>>57)) | A
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(he)
	d4 = 9
bb:
	b7 = d4
s:
	hf = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b7 + hf
bc:
	hg = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+96)) = uint16(hg)
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c0
	goto ap
aV:
	Fn21195(m, l0, b+40)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	gI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a6 = gI
	goto aW
aX:
	gK = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dN = 8
	gL = a6<<(uint(dN)%32) | int32(uint32(a6&65280)>>(uint(dN)%32))
	*(*uint16)(unsafe.Add(a, uint32(gK))) = uint16(gL)
	Fn21194(m, l0, b+40, c0)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	gN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+97)))
	bW = gN
	dO = base.B2i32(gO == 0)
	goto aY
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 7
	goto bc
aZ:
	gQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dR = bW
	dS = gQ
	goto a3
a0:
	dQ = bX
	goto a1
a4:
	fH = kY
	goto a5
a6:
	fI = fG
	goto a7
a8:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(i)
	b7 = 1
	goto s
a9:
	dT = base.I32_wrap_i64(i)
	gW = dT & 127
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(gW)
	gX = int32(uint32(dT)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(gX)
	b7 = 2
	goto s
ba:
	gY = m.G0
	as = gY - 16
	c1 = i
	at = 1
	bZ = as + 3
	a7 = 0
bd:
	gZ = base.I32_wrap_i64(c1) | 128
	*(*uint8)(unsafe.Add(a, uint32(a7+(as+6)))) = uint8(gZ)
	b0 = 1
	b1 = a7 + b0
	fJ = int64(uint64(c1) >> 7)
	if fJ != 0 {
		c1 = fJ
		at = at + b0
		bZ = bZ + b0
		a7 = b1
		goto bd
	}
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(as)+6)))
	g1 = g0 & 127
	*(*uint8)(unsafe.Add(a, uint32(as)+6)) = uint8(g1)
	dU = at & 3
	dV = 0
	if 4 <= uint32(at) {
		goto be
	}
	d0 = a7
	d1 = dV
bf:
	b3 = d + d1
	b4 = as + 6 + d0
	d2 = dU
bg:
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	*(*uint8)(unsafe.Add(a, uint32(b3))) = uint8(g6)
	b5 = 1
	d3 = d2 - b5
	if d3 != 0 {
		b3 = b3 + b5
		b4 = b4 - b5
		d2 = d3
		goto bg
	}
bh:
	d4 = b1
	goto bb
be:
	W = bZ
	b2 = dV
bi:
	a8 = d + b2
	dW = 3
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(W+dW))))
	*(*uint8)(unsafe.Add(a, uint32(a8))) = uint8(g2)
	dX = 1
	dY = 2
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(W+dY))))
	*(*uint8)(unsafe.Add(a, uint32(a8+dX))) = uint8(g3)
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(W+dX))))
	*(*uint8)(unsafe.Add(a, uint32(a8+dY))) = uint8(g4)
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	*(*uint8)(unsafe.Add(a, uint32(a8+dW))) = uint8(g5)
	dZ = 4
	a9 = b2 + dZ
	if at&-4 != a9 {
		W = W - dZ
		b2 = a9
		goto bi
	}
	if dU == 0 {
		goto bh
	}
	d0 = a9 ^ -1 + b1
	d1 = a9
	goto bf
t:
	hT = *(*int32)(unsafe.Add(a, uint32(I)+96))
	if hT <= 0 {
		J = V
		goto b
	}
	eq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	er = eq + 9
	cl = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if uint32(er) <= uint32(cl) {
		goto bj
	}
	if cl != 0 {
		goto bk
	}
	es = 64
bl:
	aR = base.I64_extend_i32_s(es)
bm:
	if uint64(aR) < uint64(base.I64_extend_i32_u(er)) {
		aR = aR << 1
		goto bm
	}
	hV = *(*int32)(unsafe.Add(a, uint32(b)+52))
	hW = Fn19928(m)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	if hW != 0 {
		goto u
	}
	cm = Fn19932(m, hV, aR)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	if cm == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cm
	*(*uint32)(unsafe.Add(a, uint32(b)+60)) = uint32(aR)
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	et = cm
	eu = hZ
bn:
	h0 = 0
	*(*uint8)(unsafe.Add(a, uint32(et+eu))) = uint8(h0)
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h1 + 1
	J = V
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 7
	goto aA
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 7
	goto t
aq:
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(I)+100)))
	if hh == 0 {
		J = V
		goto b
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	d6 = d5 + 9
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if uint32(d6) <= uint32(b8) {
		goto bo
	}
	if b8 != 0 {
		goto bp
	}
	d7 = 64
bq:
	aP = base.I64_extend_i32_s(d7)
br:
	if uint64(aP) < uint64(base.I64_extend_i32_u(d6)) {
		aP = aP << 1
		goto br
	}
	hj = *(*int32)(unsafe.Add(a, uint32(b)+52))
	hk = Fn19928(m)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	if hk != 0 {
		goto v
	}
	b9 = Fn19932(m, hj, aP)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	if b9 == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b9
	*(*uint32)(unsafe.Add(a, uint32(b)+60)) = uint32(aP)
	hn = *(*int32)(unsafe.Add(a, uint32(b)+56))
	d8 = b9
	d9 = hn
bs:
	ho = 0
	*(*uint8)(unsafe.Add(a, uint32(d8+d9))) = uint8(ho)
	hp = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hp + 1
	goto t
bo:
	hi = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d8 = hi
	d9 = d5
	goto bs
bp:
	d7 = b8
	goto bq
ar:
	hs = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ed = hs
	ee = ea
	goto av
as:
	ec = ca
	goto at
aw:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(X)
	ck = 1
	goto m
ax:
	hy = X & 127
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(hy)
	hz = int32(uint32(X)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(hz)
	ck = 2
	goto m
ay:
	hA = m.G0
	au = hA - 16
	c2 = v
	av = 1
	cc = au + 3
	ba = 0
bt:
	hB = base.I32_wrap_i64(c2) | 128
	*(*uint8)(unsafe.Add(a, uint32(ba+(au+6)))) = uint8(hB)
	cd = 1
	ce = ba + cd
	fK = int64(uint64(c2) >> 7)
	if fK != 0 {
		c2 = fK
		av = av + cd
		cc = cc + cd
		ba = ce
		goto bt
	}
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(au)+6)))
	hD = hC & 127
	*(*uint8)(unsafe.Add(a, uint32(au)+6)) = uint8(hD)
	ef = av & 3
	eg = 0
	if 4 <= uint32(av) {
		goto bu
	}
	el = ba
	em = eg
bv:
	cg = e + em
	ch = au + 6 + el
	en = ef
bw:
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(ch))))
	*(*uint8)(unsafe.Add(a, uint32(cg))) = uint8(hI)
	ci = 1
	eo = en - ci
	if eo != 0 {
		cg = cg + ci
		ch = ch - ci
		en = eo
		goto bw
	}
bx:
	ep = ce
	goto az
bu:
	Y = cc
	cf = eg
by:
	bb = e + cf
	eh = 3
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(Y+eh))))
	*(*uint8)(unsafe.Add(a, uint32(bb))) = uint8(hE)
	ei = 1
	ej = 2
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(Y+ej))))
	*(*uint8)(unsafe.Add(a, uint32(bb+ei))) = uint8(hF)
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(Y+ei))))
	*(*uint8)(unsafe.Add(a, uint32(bb+ej))) = uint8(hG)
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	*(*uint8)(unsafe.Add(a, uint32(bb+eh))) = uint8(hH)
	ek = 4
	bc = cf + ek
	if av&-4 != bc {
		Y = Y - ek
		cf = bc
		goto by
	}
	if ef == 0 {
		goto bx
	}
	el = bc ^ -1 + ce
	em = bc
	goto bv
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 7
	J = V
	goto b
bj:
	hU = *(*int32)(unsafe.Add(a, uint32(b)+52))
	et = hU
	eu = eq
	goto bn
bk:
	es = cl
	goto bl
bz:
	iN = *(*int32)(unsafe.Add(a, uint32(s)+52))
	if iN <= 0 {
		goto w
	}
	cr = 0
	p = cr
	cs = cr
	n = cr
bA:
	iO = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if iO == 0 {
		goto bB
	}
	bw = p
bC:
	if bw == 0 {
		goto w
	}
	kx = *(*int32)(unsafe.Add(a, _consts[101]))
	if kx != 0 {
		goto bD
	}
bE:
	kF = *(*int32)(unsafe.Add(a, _consts[102]))
	m.T0[kF].(func(*base.Module, int32))(m, bw)
	a = m.M
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
w:
	*(*int32)(unsafe.Add(a, uint32(q))) = l
	kH = *(*int32)(unsafe.Add(a, uint32(b)+140))
	cZ = kH
	aL = b
	goto o
aB:
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if h6 == 0 {
		goto bz
	}
	goto aC
aD:
	aw = l0 + 68
	co = 32
	ew = l
bF:
	kZ = *(*int64)(unsafe.Add(a, uint32(ao)+48))
	h7 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bd = h7 + co
	k0 = *(*int64)(unsafe.Add(a, uint32(bd+16)))
	k1 = *(*int64)(unsafe.Add(a, uint32(bd+8)))
	*(*int64)(unsafe.Add(a, uint32(ao)+48)) = kZ + (k0 - k1)
	be = *(*int32)(unsafe.Add(a, uint32(bd-32)))
	fL = 37
	Fn21203(m, l0, base.I64_extend_i32_u(be)<<(uint(fL)%64), base.I64_extend_i32_u(be+1)<<(uint(fL)%64)-1)
	a = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	ex = *(*int32)(unsafe.Add(a, uint32(bd)))
	if ex != 0 {
		goto bG
	}
bH:
	ia = *(*int32)(unsafe.Add(a, uint32(aw)))
	if ia == 0 {
		goto bI
	}
bJ:
	is = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if is != 0 {
		goto x
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aw)))
	it = Fn20092(m, eB, 0)
	a = m.M
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	if it != 0 {
		goto y
	}
	fN = base.I64_extend_i32_s(be)
	bf = *(*int32)(unsafe.Add(a, uint32(eB)+100))
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+17)))
	if iv&144 != 0 {
		goto bK
	}
	ix = 4
	*(*uint16)(unsafe.Add(a, uint32(bf)+16)) = uint16(ix)
	*(*int64)(unsafe.Add(a, uint32(bf))) = fN
y:
	iy = *(*int32)(unsafe.Add(a, uint32(aw)))
	iz = Fn19972(m, iy)
	a = m.M
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(aw)))
	if k == 0 {
		goto bL
	}
	cp = *(*int32)(unsafe.Add(a, uint32(k)))
	k3 = *(*int64)(unsafe.Add(a, uint32(k)+136))
	if 0 < k3 {
		goto bM
	}
bN:
	eC = Fn19982(m, k)
	a = m.M
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = cq
	iD = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+151)) = uint8(iD)
	fO = 0
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = fO
	iE = 65282
	*(*uint16)(unsafe.Add(a, uint32(k)+148)) = uint16(iE)
	*(*int64)(unsafe.Add(a, uint32(k)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(k)+64)) = fO
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = cq
	if eC == cq {
		goto bO
	}
bP:
	iG = Fn19983(m, cp, eC)
	a = m.M
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	bg = iG
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = bg
x:
	eD = ew - 1
	if eD != 0 {
		co = co + 56
		ew = eD
		goto bF
	}
	goto aE
bG:
	fM = base.I64_extend_i32_u(be+65536) << 37
	Fn21203(m, l0, fM, fM+base.I64_extend_i32_s(ex-1))
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	goto bH
bI:
	ib = *(*int32)(unsafe.Add(a, uint32(l0)))
	k2 = *(*int64)(unsafe.Add(a, uint32(ib)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k2
	ax = Fn19948(m, 9139245, b+32)
	a = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	id = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if id == 0 {
		goto bQ
	}
	if ax == 0 {
		goto x
	}
bR:
	ii = *(*int32)(unsafe.Add(a, _consts[101]))
	if ii != 0 {
		goto bS
	}
bT:
	iq = *(*int32)(unsafe.Add(a, _consts[102]))
	m.T0[iq].(func(*base.Module, int32))(m, ax)
	a = m.M
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	goto bJ
bQ:
	if ax == 0 {
		goto bU
	}
	ie = *(*int32)(unsafe.Add(a, uint32(l0)))
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	ey = 0
	ez = Fn19971(m, ig, ax, -1, 133, ey, aw, ey)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	if ez == 1 {
		goto bV
	}
	eA = ez
bW:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = eA
	goto bR
bU:
	bg = 7
	goto j
bV:
	eA = 11
	goto bW
bS:
	ij = *(*int32)(unsafe.Add(a, _consts[103]))
	ik = m.T0[ij].(func(*base.Module, int32) int32)(m, ax)
	a = m.M
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	im = 25704416
	in = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, _consts[104])) = in - ik
	io = 25704452
	ip = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int32)(unsafe.Add(a, _consts[105])) = ip - 1
	goto bT
bK:
	Fn19987(m, bf, fN)
	a = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	goto y
bL:
	bg = 0
	goto j
bM:
	Fn19981(m, cp, k)
	a = m.M
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	goto bN
bO:
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(cp)+87)))
	if iF == 0 {
		bg = 0
		goto j
	}
	goto bP
bB:
	f = s + 80 + cs*104
	ct = *(*int32)(unsafe.Add(a, uint32(f)))
	if ct == 0 {
		aj = p
		aK = n
		goto f
	}
	iP = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if iP == 0 {
		goto bX
	}
	bh = *(*int32)(unsafe.Add(a, uint32(f)+44))
	k4 = int64(*(*uint32)(unsafe.Add(a, uint32(ct))))
	fP = k4 << 37
	k5 = int64(*(*int32)(unsafe.Add(a, uint32(f)+40)))
	aS = fP + k5
	c = Fn21160(m, l0, aS)
	a = m.M
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	if c == 0 {
		aj = p
		aK = n
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bi <= 3 {
		goto bY
	}
	eI = *(*int32)(unsafe.Add(a, uint32(c)))
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(eI)+2)))
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(eI)+3)))
	eJ = iS<<8 | iT
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eJ
	bj = eJ
bZ:
	if base.B2i32(bj <= bi)&base.B2i32(4 <= bj) == 0 {
		goto b0
	}
	if bj < bh {
		goto b1
	}
	if uint32(bi) <= uint32(n) {
		ay = p
		K = n
		goto z
	}
	if n != 0 {
		goto b2
	}
	eM = 64
b3:
	aT = base.I64_extend_i32_s(eM)
b4:
	if uint64(aT) < uint64(base.I64_extend_i32_u(bi)) {
		aT = aT << 1
		goto b4
	}
	i8 = Fn19928(m)
	a = m.M
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	if i8 != 0 {
		goto A
	}
	eN = Fn19932(m, p, aT)
	a = m.M
	ja = m.ExcPending
	if ja != 0 {
		goto a
	}
	if eN == 0 {
		goto A
	}
	ay = eN
	K = base.I32_wrap_i64(aT)
z:
	if uint32(K) <= 3 {
		goto b5
	}
	cu = ay
	eQ = K
b6:
	*(*int32)(unsafe.Add(a, uint32(cu))) = 0
	bk = cu
	aa = eQ
	az = 4
b7:
	ab = *(*int32)(unsafe.Add(a, uint32(f)+76))
	eR = az | 9
	if uint32(aa) < uint32(eR) {
		goto b8
	}
	cv = bk
	eU = aa
b9:
	g = cv + az
	if uint32(ab) <= 127 {
		goto ca
	}
	if uint32(ab) <= 16383 {
		goto cb
	}
	w = base.I64_extend_i32_s(ab)
	if uint64(w) <= 72057594037927935 {
		goto cc
	}
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(w)
	cD = base.I32_wrap_i64(w)
	C = 128
	js = int32(uint32(cD)>>8) | C
	*(*uint8)(unsafe.Add(a, uint32(g)+7)) = uint8(js)
	jt = int32(uint32(cD)>>15) | C
	*(*uint8)(unsafe.Add(a, uint32(g)+6)) = uint8(jt)
	ju = int32(uint32(cD)>>22) | C
	*(*uint8)(unsafe.Add(a, uint32(g)+5)) = uint8(ju)
	jv = base.I32_wrap_i64(int64(uint64(w)>>29)) | C
	*(*uint8)(unsafe.Add(a, uint32(g)+4)) = uint8(jv)
	jw = base.I32_wrap_i64(int64(uint64(w)>>36)) | C
	*(*uint8)(unsafe.Add(a, uint32(g)+3)) = uint8(jw)
	jx = base.I32_wrap_i64(int64(uint64(w)>>43)) | C
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(jx)
	jy = base.I32_wrap_i64(int64(uint64(w)>>50)) | C
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(jy)
	jz = base.I32_wrap_i64(int64(uint64(w)>>57)) | C
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(jz)
	e5 = 9
cd:
	cE = e5
B:
	aC = cv
	L = eU
	aD = cE + az
ce:
	bo = *(*int32)(unsafe.Add(a, uint32(f)+76))
	if bo == 0 {
		ad = aC
		D = L
		ae = aD
		goto C
	}
	jA = *(*int32)(unsafe.Add(a, uint32(f)+72))
	cF = aD + bo
	if uint32(L) < uint32(cF) {
		goto cf
	}
	cG = aC
	e8 = L
cg:
	if bo != 0 {
		goto ch
	}
ci:
	ad = cG
	D = e8
	ae = cF
C:
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bh == e9 {
		goto cj
	}
	jE = *(*int32)(unsafe.Add(a, uint32(c)))
	cH = e9 - bh
	bp = cH + ae
	if uint32(bp) <= uint32(D) {
		goto ck
	}
	if D != 0 {
		goto cl
	}
	fa = 64
cm:
	aX = base.I64_extend_i32_s(fa)
cn:
	if uint64(aX) < uint64(base.I64_extend_i32_u(bp)) {
		aX = aX << 1
		goto cn
	}
	jF = Fn19928(m)
	a = m.M
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	if jF != 0 {
		goto D
	}
	fb = Fn19932(m, ad, aX)
	a = m.M
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	if fb == 0 {
		goto D
	}
	cI = base.I32_wrap_i64(aX)
	bq = fb
co:
	if cH == 0 {
		cJ = cI
		aE = bp
		br = bq
		goto E
	}
	base.MemoryCopy(m, ae+bq, bh+jE, cH)
	cJ = cI
	aE = bp
	br = bq
E:
	jI = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if jI == 0 {
		goto cp
	}
cq:
	bs = br
	af = cJ
	aF = aE
cr:
	fd = aF + 9
	if uint32(af) < uint32(fd) {
		goto cs
	}
	cK = bs
	fg = af
ct:
	jN = 4
	*(*uint8)(unsafe.Add(a, uint32(cK+aF))) = uint8(jN)
	N = cK
	t = fg
	u = aF + 1
cu:
	jO = *(*int32)(unsafe.Add(a, uint32(f)+8))
	jP = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if jO != jP {
		P = N
		ah = t
		ai = u
		goto c
	}
	fh = *(*int32)(unsafe.Add(a, uint32(f)+52))
	fi = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if fi <= fh {
		P = N
		ah = t
		ai = u
		goto c
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(f)+48))
	jR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if jR < jQ {
		P = N
		ah = t
		ai = u
		goto c
	}
	fj = u + 9
	if uint32(t) < uint32(fj) {
		goto cv
	}
	cL = N
	fm = t
cw:
	h = cL + u
	j = base.I64_extend_i32_s(u) + base.I64_extend_i32_s(fh+(fi^-1)) - 4
	if uint64(j) <= 127 {
		goto cx
	}
	if uint64(j) <= 16383 {
		goto cy
	}
	if uint64(j) <= 72057594037927935 {
		goto cz
	}
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(j)
	cT = base.I32_wrap_i64(j)
	E = 128
	j6 = int32(uint32(cT)>>8) | E
	*(*uint8)(unsafe.Add(a, uint32(h)+7)) = uint8(j6)
	j7 = int32(uint32(cT)>>15) | E
	*(*uint8)(unsafe.Add(a, uint32(h)+6)) = uint8(j7)
	j8 = int32(uint32(cT)>>22) | E
	*(*uint8)(unsafe.Add(a, uint32(h)+5)) = uint8(j8)
	j9 = base.I32_wrap_i64(int64(uint64(j)>>29)) | E
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(j9)
	ka = base.I32_wrap_i64(int64(uint64(j)>>36)) | E
	*(*uint8)(unsafe.Add(a, uint32(h)+3)) = uint8(ka)
	kb = base.I32_wrap_i64(int64(uint64(j)>>43)) | E
	*(*uint8)(unsafe.Add(a, uint32(h)+2)) = uint8(kb)
	kc = base.I32_wrap_i64(int64(uint64(j)>>50)) | E
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(kc)
	kd = base.I32_wrap_i64(int64(uint64(j)>>57)) | E
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(kd)
	fy = 9
cA:
	cU = fy
F:
	aI = cL
	O = fm
	aJ = cU + u
cB:
	fz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if fz == cV {
		P = aI
		ah = O
		ai = aJ
		goto c
	}
	ke = *(*int32)(unsafe.Add(a, uint32(c)))
	cW = fz - cV
	cX = cW + aJ
	if uint32(O) < uint32(cX) {
		goto cC
	}
	cY = aI
	fC = O
cD:
	if cW != 0 {
		goto cE
	}
cF:
	P = cY
	ah = fC
	ai = cX
c:
	ki = *(*int32)(unsafe.Add(a, uint32(f)))
	kj = *(*int32)(unsafe.Add(a, uint32(f)+40))
	*(*int32)(unsafe.Add(a, uint32(ki)+4)) = kj
	Fn21203(m, l0, fP|1, aS)
	a = m.M
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	Fn21122(m, l0, aS, P, ai)
	a = m.M
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	fD = P
	fE = ah
cG:
	km = *(*int32)(unsafe.Add(a, _consts[101]))
	if km != 0 {
		goto cH
	}
cI:
	ku = *(*int32)(unsafe.Add(a, _consts[102]))
	m.T0[ku].(func(*base.Module, int32))(m, c)
	a = m.M
	kv = m.ExcPending
	if kv != 0 {
		goto a
	}
	aj = fD
	aK = fE
f:
	fF = cs + 1
	kw = *(*int32)(unsafe.Add(a, uint32(s)+52))
	if fF < kw {
		p = aj
		cs = fF
		n = aK
		goto bA
	}
	bw = aj
	goto bC
bX:
	*(*int64)(unsafe.Add(a, uint32(ct)+4)) = 0
	aj = p
	aK = n
	goto f
bY:
	iR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bj = iR
	goto bZ
b0:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 267
	eK = *(*int32)(unsafe.Add(a, uint32(l0)))
	iU = *(*int32)(unsafe.Add(a, uint32(eK)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iU
	*(*int64)(unsafe.Add(a, uint32(b))) = aS
	Fn21098(m, eK, 9282223, b)
	a = m.M
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	iW = *(*int32)(unsafe.Add(a, _consts[101]))
	if iW != 0 {
		goto cJ
	}
cK:
	i4 = *(*int32)(unsafe.Add(a, _consts[102]))
	m.T0[i4].(func(*base.Module, int32))(m, c)
	a = m.M
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	aj = p
	aK = n
	goto f
cJ:
	iX = *(*int32)(unsafe.Add(a, _consts[103]))
	iY = m.T0[iX].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	i0 = 25704416
	i1 = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, _consts[104])) = i1 - iY
	i2 = 25704452
	i3 = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int32)(unsafe.Add(a, _consts[105])) = i3 - 1
	goto cK
b1:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 267
	eL = *(*int32)(unsafe.Add(a, uint32(l0)))
	i6 = *(*int32)(unsafe.Add(a, uint32(eL)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i6
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aS
	Fn21098(m, eL, 9282223, b+16)
	a = m.M
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	fD = p
	fE = n
	goto cG
b2:
	eM = n
	goto b3
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 7
	ay = p
	K = n
	goto z
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 7
	bk = ay
	aa = K
	az = 0
	goto b7
b5:
	if K != 0 {
		goto cL
	}
	eO = 64
cM:
	aU = base.I64_extend_i32_u(eO)
cN:
	if uint64(aU) < 4 {
		aU = aU << 1
		goto cN
	}
	jb = Fn19928(m)
	a = m.M
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	if jb != 0 {
		goto G
	}
	eP = Fn19932(m, ay, aU)
	a = m.M
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	if eP == 0 {
		goto G
	}
	cu = eP
	eQ = base.I32_wrap_i64(aU)
	goto b6
cL:
	eO = K
	goto cM
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 7
	aC = bk
	L = aa
	aD = az
	goto ce
b8:
	if aa != 0 {
		goto cO
	}
	eS = 64
cP:
	aV = base.I64_extend_i32_u(eS)
cQ:
	if uint64(aV) < uint64(base.I64_extend_i32_u(eR)) {
		aV = aV << 1
		goto cQ
	}
	je = Fn19928(m)
	a = m.M
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	if je != 0 {
		goto H
	}
	eT = Fn19932(m, bk, aV)
	a = m.M
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	if eT == 0 {
		goto H
	}
	cv = eT
	eU = base.I32_wrap_i64(aV)
	goto b9
cO:
	eS = aa
	goto cP
ca:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(ab)
	cE = 1
	goto B
cb:
	jh = ab & 127
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(jh)
	ji = int32(uint32(ab)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(ji)
	cE = 2
	goto B
cc:
	jj = m.G0
	aA = jj - 16
	c3 = w
	aB = 1
	cw = aA + 3
	bl = 0
cR:
	jk = base.I32_wrap_i64(c3) | 128
	*(*uint8)(unsafe.Add(a, uint32(bl+(aA+6)))) = uint8(jk)
	cx = 1
	cy = bl + cx
	fQ = int64(uint64(c3) >> 7)
	if fQ != 0 {
		c3 = fQ
		aB = aB + cx
		cw = cw + cx
		bl = cy
		goto cR
	}
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+6)))
	jm = jl & 127
	*(*uint8)(unsafe.Add(a, uint32(aA)+6)) = uint8(jm)
	eV = aB & 3
	eW = 0
	if 4 <= uint32(aB) {
		goto cS
	}
	e1 = bl
	e2 = eW
cT:
	cA = g + e2
	cB = aA + 6 + e1
	e3 = eV
cU:
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(cB))))
	*(*uint8)(unsafe.Add(a, uint32(cA))) = uint8(jr)
	cC = 1
	e4 = e3 - cC
	if e4 != 0 {
		cA = cA + cC
		cB = cB - cC
		e3 = e4
		goto cU
	}
cV:
	e5 = cy
	goto cd
cS:
	ac = cw
	cz = eW
cW:
	bm = g + cz
	eX = 3
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(ac+eX))))
	*(*uint8)(unsafe.Add(a, uint32(bm))) = uint8(jn)
	eY = 1
	eZ = 2
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(ac+eZ))))
	*(*uint8)(unsafe.Add(a, uint32(bm+eY))) = uint8(jo)
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(ac+eY))))
	*(*uint8)(unsafe.Add(a, uint32(bm+eZ))) = uint8(jp)
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	*(*uint8)(unsafe.Add(a, uint32(bm+eX))) = uint8(jq)
	e0 = 4
	bn = cz + e0
	if aB&-4 != bn {
		ac = ac - e0
		cz = bn
		goto cW
	}
	if eV == 0 {
		goto cV
	}
	e1 = bn ^ -1 + cy
	e2 = bn
	goto cT
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 7
	ad = aC
	D = L
	ae = aD
	goto C
cf:
	if L != 0 {
		goto cX
	}
	e6 = 64
cY:
	aW = base.I64_extend_i32_s(e6)
cZ:
	if uint64(aW) < uint64(base.I64_extend_i32_u(cF)) {
		aW = aW << 1
		goto cZ
	}
	jB = Fn19928(m)
	a = m.M
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	if jB != 0 {
		goto I
	}
	e7 = Fn19932(m, aC, aW)
	a = m.M
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	if e7 == 0 {
		goto I
	}
	cG = e7
	e8 = base.I32_wrap_i64(aW)
	goto cg
cX:
	e6 = L
	goto cY
ch:
	base.MemoryCopy(m, cG+aD, jA, bo)
	goto ci
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 7
	bs = ad
	af = D
	aF = ae
	goto cr
cj:
	cJ = D
	aE = ae
	br = ad
	goto E
ck:
	cI = D
	bq = ad
	goto co
cl:
	fa = D
	goto cm
cp:
	fc = 8
	jJ = aE<<(uint(fc)%32) | int32(uint32(aE&65280)>>(uint(fc)%32))
	*(*uint16)(unsafe.Add(a, uint32(br)+2)) = uint16(jJ)
	goto cq
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 7
	N = bs
	t = af
	u = aF
	goto cu
cs:
	if af != 0 {
		goto c0
	}
	fe = 64
c1:
	aY = base.I64_extend_i32_s(fe)
c2:
	if uint64(aY) < uint64(base.I64_extend_i32_u(fd)) {
		aY = aY << 1
		goto c2
	}
	jK = Fn19928(m)
	a = m.M
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	if jK != 0 {
		goto J
	}
	ff = Fn19932(m, bs, aY)
	a = m.M
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	if ff == 0 {
		goto J
	}
	cK = ff
	fg = base.I32_wrap_i64(aY)
	goto ct
c0:
	fe = af
	goto c1
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 7
	aI = N
	O = t
	aJ = u
	goto cB
cv:
	if t != 0 {
		goto c3
	}
	fk = 64
c4:
	aZ = base.I64_extend_i32_s(fk)
c5:
	if uint64(aZ) < uint64(base.I64_extend_i32_u(fj)) {
		aZ = aZ << 1
		goto c5
	}
	jS = Fn19928(m)
	a = m.M
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
	if jS != 0 {
		goto K
	}
	fl = Fn19932(m, N, aZ)
	a = m.M
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	if fl == 0 {
		goto K
	}
	cL = fl
	fm = base.I32_wrap_i64(aZ)
	goto cw
c3:
	fk = t
	goto c4
cx:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(j)
	cU = 1
	goto F
cy:
	fn = base.I32_wrap_i64(j)
	jV = fn & 127
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(jV)
	jW = int32(uint32(fn)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(jW)
	cU = 2
	goto F
cz:
	jX = m.G0
	aG = jX - 16
	c4 = j
	aH = 1
	cM = aG + 3
	bt = 0
c6:
	jY = base.I32_wrap_i64(c4) | 128
	*(*uint8)(unsafe.Add(a, uint32(bt+(aG+6)))) = uint8(jY)
	cN = 1
	cO = bt + cN
	fR = int64(uint64(c4) >> 7)
	if fR != 0 {
		c4 = fR
		aH = aH + cN
		cM = cM + cN
		bt = cO
		goto c6
	}
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+6)))
	j0 = jZ & 127
	*(*uint8)(unsafe.Add(a, uint32(aG)+6)) = uint8(j0)
	fo = aH & 3
	fp = 0
	if 4 <= uint32(aH) {
		goto c7
	}
	fu = bt
	fv = fp
c8:
	cQ = h + fv
	cR = aG + 6 + fu
	fw = fo
c9:
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	*(*uint8)(unsafe.Add(a, uint32(cQ))) = uint8(j5)
	cS = 1
	fx = fw - cS
	if fx != 0 {
		cQ = cQ + cS
		cR = cR - cS
		fw = fx
		goto c9
	}
da:
	fy = cO
	goto cA
c7:
	ag = cM
	cP = fp
db:
	bu = h + cP
	fq = 3
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(ag+fq))))
	*(*uint8)(unsafe.Add(a, uint32(bu))) = uint8(j1)
	fr = 1
	fs = 2
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(ag+fs))))
	*(*uint8)(unsafe.Add(a, uint32(bu+fr))) = uint8(j2)
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(ag+fr))))
	*(*uint8)(unsafe.Add(a, uint32(bu+fs))) = uint8(j3)
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	*(*uint8)(unsafe.Add(a, uint32(bu+fq))) = uint8(j4)
	ft = 4
	bv = cP + ft
	if aH&-4 != bv {
		ag = ag - ft
		cP = bv
		goto db
	}
	if fo == 0 {
		goto da
	}
	fu = bv ^ -1 + cO
	fv = bv
	goto c8
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 7
	P = aI
	ah = O
	ai = aJ
	goto c
cC:
	if O != 0 {
		goto dc
	}
	fA = 64
dd:
	a0 = base.I64_extend_i32_s(fA)
de:
	if uint64(a0) < uint64(base.I64_extend_i32_u(cX)) {
		a0 = a0 << 1
		goto de
	}
	kf = Fn19928(m)
	a = m.M
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	if kf != 0 {
		goto L
	}
	fB = Fn19932(m, aI, a0)
	a = m.M
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
	if fB == 0 {
		goto L
	}
	cY = fB
	fC = base.I32_wrap_i64(a0)
	goto cD
dc:
	fA = O
	goto dd
cE:
	base.MemoryCopy(m, cY+aJ, cV+ke, cW)
	goto cF
cH:
	kn = *(*int32)(unsafe.Add(a, _consts[103]))
	ko = m.T0[kn].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	kq = 25704416
	kr = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, _consts[104])) = kr - ko
	ks = 25704452
	kt = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int32)(unsafe.Add(a, _consts[105])) = kt - 1
	goto cI
bD:
	ky = *(*int32)(unsafe.Add(a, _consts[103]))
	kz = m.T0[ky].(func(*base.Module, int32) int32)(m, bw)
	a = m.M
	kA = m.ExcPending
	if kA != 0 {
		goto a
	}
	kB = 25704416
	kC = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, _consts[104])) = kC - kz
	kD = 25704452
	kE = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int32)(unsafe.Add(a, _consts[105])) = kE - 1
	goto bE
aF:
	kJ = *(*int32)(unsafe.Add(a, _consts[101]))
	if kJ != 0 {
		goto df
	}
dg:
	kR = *(*int32)(unsafe.Add(a, _consts[102]))
	m.T0[kR].(func(*base.Module, int32))(m, Z)
	a = m.M
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	goto aG
df:
	kK = *(*int32)(unsafe.Add(a, _consts[103]))
	kL = m.T0[kK].(func(*base.Module, int32) int32)(m, Z)
	a = m.M
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	kN = 25704416
	kO = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, _consts[104])) = kO - kL
	kP = 25704452
	kQ = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int32)(unsafe.Add(a, _consts[105])) = kQ - 1
	goto dg
}
func Fn23061(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = Fn23062(m, l0, -1, l1)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn23062(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ad, dK, k, ae, bs, dL, h, f, dM, bt, bu, bv, dN, dO, dP, bw int32
	var dQ, af, dR, dS, dT, dU, dV, bx, dW, Q, dX, dY, dZ, d0, d1, d2 int32
	var d3, d4, d5, d6, d7, by, d8, d9, ea, j, bz, eb, bA, bB, bC, bD int32
	var aF, ec, bE, aG, bF, aH, ed, R, ee, ef, eg, aI, bG, bH, bI, bJ int32
	var bK, bL, aJ, eh, ei, ej, bM, ek, aK, aL, aM, bN, bO, el, aN, bP int32
	var bQ, ag, bR, em, S, en, l, bS, C, ah, eo, ep, eq, er, es, H int32
	var ai, bT, aO, et, eu, ev, ew, aj, ex, T, bU, t, bV, ak, aP, bW int32
	var bX, al, bY, ey, ez, eA, eB, eC, eD, eE, eF, bZ, eG, c, eH, D int32
	var d, eI, aQ, aR, i, eJ, aS, eK, eL, eM, eN, b0, eO, eP, eQ, eR int32
	var eS, eT, eU, eV, eW, eX, eY, eZ, b1, e0, b, e1, e2, e3, am, e4 int32
	var e5, e6, e7, e8, e9, A, fa, b2, b3, b4, b5, aT, fb, b6, aU, b7 int32
	var B, fc, fd, fe, aV, b8, ff, b9, fg, fh, U, fi, fj, fk, fl, fm int32
	var an, ca, fn, fo, fp, fq, fr, fs, aW, ft, fu, fv, fw, aX, cb, cc int32
	var cd, fx, fy, ce, fz, fA, aY, aZ, fB, cf, cg, g, fC, ch, fD, fE int32
	var fF, fG, fH, V, ci, fI, fJ, fK, fL, fM, W, fN, cj, fO, fP, ao int32
	var fQ, ck, fR, fS, ap, fT, fU, a0, fV, fW, a1, fX, cl, cm, cn, co int32
	var a2, fY, cp, a3, aq, fZ, ar, u, f0, f1, f2, f3, f4, f5, cq, cr int32
	var f6, f7, cs, ct, a4, f8, f9, cu, cv, a5, ga, gb, cw, X, gc, gd int32
	var cx, a6, cy, a7, I, a8, Y, cz, a9, cA, cB, as, at, cC, cD, ge int32
	var gf, cE, ba, gg, cF, bb, cG, bc, J, bd, Z, cH, be, cI, cJ, au int32
	var av, cK, cL, gh, aa, gi, ab, gj, gk, gl, gm, gn, gp, gq, K, gr int32
	var gs, v, gt, bf, gu, aw, cM, cN, gv, gw, gx, gy, gz, gA, gB, gC int32
	var gD, gE, gF, gG, gH, gI, gJ, gK, L, gL, gM, cO, cP, gN, gO, q int32
	var gP, gQ, gR, gS, cQ, gT, gU, gV, cR, cS, bg, gW, gX, gY, gZ, g0 int32
	var g1, g2, cT, g3, g4, g5, g6, g7, g8, r, g9, ha, hb, cU, hc, hd int32
	var he, cV, cW, bh, hf, hg, hh, hi, hj, hk, hl, cX, n, E, hm, ax int32
	var hn, ho, hp, hq, hr, N, ay, cY, hs, cZ, ht, hu, bi, c0, hv, c1 int32
	var hw, hx, ac, hy, hz, hA, hB, hC, az, c2, hD, hE, hF, hG, hH, hI int32
	var bj, hJ, hK, hL, hM, c3, c4, c5, hN, hO, bk, hP, O, c6, hQ, c7 int32
	var hR, hS, c8, hT, c9, da, hU, hV, db, o, F, hW, aA, hX, hY, hZ int32
	var h0, h1, P, aB, dc, bl, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib int32
	var ic, id, ie, dd, de, ig, ih, ii, df, dg, w, ij, ik, il, im, dh int32
	var in, io, ip, iq, ir, is, it, iu, iv, iw, di, dj, bm, dk, ix, iy int32
	var iz, iA, x, iB, iC, iD, iE, dl, iF, iG, iH, iI, iJ, iK, iL, iM int32
	var iN, iO, dm, dn, bn, do, iP, iQ, iR, iS, dp, iT, aC, iU, iV, y int32
	var iW, iX, iY, iZ, i0, i1, bo, i2, i3, dq, i4, dr, i5, i6, i7, ds int32
	var i8, i9, ja, jb, dt, jc, jd, je, jf, du, jg, bp, dv, jh, z, ji int32
	var p, e, jj, jk, jl, dw, dx, aD, jm, dy, jn, dz, jo, jp, jq, jr int32
	var dA, js, jt, ju, jv, jw, jx, jy, jz, jA, jB, jC, jD, jE, jF, jG int32
	var jH, jI, bq, jJ, jK, jL, jM, jN, s, jO, jP, jQ, jR, jS, jT, jU int32
	var jV, jW, jX, jY, jZ, j0, j1, j2, j3, br, j4, j5, dB, j6, dC, j7 int32
	var j8, j9, dD, ka, kb, kc, kd, dE, ke, kf, kg, kh, G int32
	var dF, aE, dG, dH, dI, ki, dJ int64
	var kj, kk float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dN, dU, d0, eu, eM, eQ, eU, eY, fg, fq, f3, gx, gz, gB, gG, gI
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = hw, hG, h4, h6, ia, ic, ig, iU, iW, jq, ju, jy, jC, jQ, jT, jV
	ad = 0
	dK = m.G0
	k = dK - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ad
	if l1 == -1 {
		goto D
	}
	ae = l1 - 4
	if ae&128 == 0 {
		goto D
	}
	bs = Fn25472(m, 284)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	if bs == 0 {
		goto ao
	}
	h = k + 12
	f = Fn23051(m, bs)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+228)) = ae
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(f)+224)) = bt
	bu = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+164)) = uint16(bu)
	bv = 24309316
	*(*int32)(unsafe.Add(a, uint32(f)+160)) = bv
	*(*uint16)(unsafe.Add(a, uint32(f)+100)) = uint16(bu)
	*(*int32)(unsafe.Add(a, uint32(f)+96)) = bv
	*(*int32)(unsafe.Add(a, uint32(f)+92)) = bt
	*(*int32)(unsafe.Add(a, uint32(f))) = 23935776
	dN = Fn25595(m, f+232, l2)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	dF = 0
	*(*int64)(unsafe.Add(a, uint32(f)+276)) = dF
	*(*int64)(unsafe.Add(a, uint32(f)+268)) = dF
	dP = *(*int32)(unsafe.Add(a, uint32(h)))
	if dP <= 0 {
		goto ap
	}
f:
	eC = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if eC <= 0 {
		G = f
		goto c
	}
	eD = *(*int32)(unsafe.Add(a, uint32(f)))
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+4))
	m.T0[eE].(func(*base.Module, int32))(m, f)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
D:
	bZ = Fn25472(m, 360)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	if bZ != 0 {
		goto aq
	}
	du = 0
	jg = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if jg <= du {
		G = du
		goto c
	}
ar:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bp
	dv = Fn25472(m, 360)
	a = m.M
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	if dv == 0 {
		G = bp
		goto c
	}
	z = k + 12
	ji = m.G0
	p = ji - 16
	m.G0 = p
	e = Fn23051(m, dv)
	a = m.M
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 23939072
	jk = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+96)) = uint16(jk)
	*(*int32)(unsafe.Add(a, uint32(e)+92)) = 24309316
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 13
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 23939232
	ki = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(p))) = ki
	Fn26754(m, e+92, p)
	a = m.M
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	dw = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+224)) = uint16(dw)
	dx = 24309316
	*(*int32)(unsafe.Add(a, uint32(e)+220)) = dx
	*(*uint16)(unsafe.Add(a, uint32(e)+160)) = uint16(dw)
	*(*int32)(unsafe.Add(a, uint32(e)+156)) = dx
	aD = Fn25595(m, e+284, l2)
	a = m.M
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(e)+356)) = dy
	dJ = 0
	*(*int64)(unsafe.Add(a, uint32(e)+344)) = dJ
	*(*int64)(unsafe.Add(a, uint32(e)+320)) = dJ
	jn = *(*int32)(unsafe.Add(a, uint32(z)))
	if dy < jn {
		goto g
	}
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = dz
	jo = *(*int32)(unsafe.Add(a, uint32(e)))
	jp = *(*int32)(unsafe.Add(a, uint32(jo)+108))
	jq = m.T0[jp].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, dz, 1, p+8)
	a = m.M
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	dA = 1
	js = *(*int32)(unsafe.Add(a, uint32(e)))
	jt = *(*int32)(unsafe.Add(a, uint32(js)+108))
	ju = m.T0[jt].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, dA, dA, p+8)
	a = m.M
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	jw = *(*int32)(unsafe.Add(a, uint32(e)))
	jx = *(*int32)(unsafe.Add(a, uint32(jw)+108))
	jy = m.T0[jx].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, 2, 1, p+8)
	a = m.M
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	jA = *(*int32)(unsafe.Add(a, uint32(e)))
	jB = *(*int32)(unsafe.Add(a, uint32(jA)+108))
	jC = m.T0[jB].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, 3, 1, p+8)
	a = m.M
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	jE = *(*int32)(unsafe.Add(a, uint32(z)))
	if jE <= 0 {
		goto as
	}
at:
	bq = Fn24648(m, aD, z)
	a = m.M
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+320)) = bq
	jK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 0 < jK {
		goto au
	}
av:
	Fn26696(m, e+156)
	a = m.M
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	Fn26696(m, e+220)
	a = m.M
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	Fn24686(m, e, aD, z)
	a = m.M
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 0 < j3 {
		goto g
	}
	br = *(*int32)(unsafe.Add(a, uint32(e)+76))
	if br == 0 {
		goto g
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(br)))
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+208))
	dB = m.T0[j5].(func(*base.Module, int32) int32)(m, br)
	a = m.M
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(e)+352)) = uint8(dB)
	if dB != 0 {
		goto aw
	}
	*(*int64)(unsafe.Add(a, uint32(e)+328)) = 4503599627370496
	dE = -1
ax:
	*(*int32)(unsafe.Add(a, uint32(e)+340)) = dE
g:
	m.G0 = p + 16
	ke = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if ke <= 0 {
		goto ay
	}
	kf = *(*int32)(unsafe.Add(a, uint32(e)))
	kg = *(*int32)(unsafe.Add(a, uint32(kf)+4))
	m.T0[kg].(func(*base.Module, int32))(m, e)
	a = m.M
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
	G = bp
c:
	m.G0 = k + 16
	return G
a:
	return 0
ao:
	G = 0
	goto c
ap:
	if uint32(ae-132) <= 4294967291 {
		goto az
	}
	if uint32(l0-4) <= 4294967290 {
		goto aA
	}
	bw = Fn23064(m, ae&3, l2)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	if bw == 0 {
		goto aB
	}
	af = Fn12170(m, bw, 23893276, 23939880, 0)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+92)) = af
	if af != 0 {
		goto aC
	}
aD:
	*(*int32)(unsafe.Add(a, uint32(h))) = 16
	goto f
az:
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	goto f
aA:
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	goto f
aC:
	dS = *(*int32)(unsafe.Add(a, uint32(af)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+120))
	dU = m.T0[dT].(func(*base.Module, int32, int32) int32)(m, af, f+96)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	if l0 == -1 {
		goto m
	}
	bx = Fn23061(m, l0, l2)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	if bx == 0 {
		goto m
	}
	Q = Fn12170(m, bx, 23893276, 23939880, 0)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	if Q == 0 {
		goto m
	}
	dY = *(*int32)(unsafe.Add(a, uint32(Q)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+120))
	d0 = m.T0[dZ].(func(*base.Module, int32, int32) int32)(m, Q, f+160)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+4))
	m.T0[d3].(func(*base.Module, int32))(m, Q)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
m:
	d5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 0 < d5 {
		goto n
	}
	d6 = Fn24769(m)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	by = Fn22874(m, d6, l2, h)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = by
	if by != 0 {
		goto n
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 0 < d9 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 7
n:
	ea = m.G0
	j = ea - 80
	m.G0 = j
	bz = f + 232
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+4)))
	switch eb {
	case 0:
		aG = 9357320
		goto o
	case 1:
		goto aE
	case 2:
		goto aF
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(f)+92)) = 0
	goto aD
E:
	aH = Fn26851(m, 0, bF, h)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	R = Fn26853(m, aH, 8523784, 0, h)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	ef = *(*int32)(unsafe.Add(a, uint32(h)))
	if 0 < ef {
		goto p
	}
	if R == 0 {
		goto aG
	}
	eg = *(*int32)(unsafe.Add(a, uint32(R)+108))
	aI = eg
aH:
	if aI < 9 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(j)+76)) = 0
	if 13 <= uint32(aI) {
		goto aI
	}
	bL = 8
aJ:
	aJ = Fn26849(m, R, bL, j+76, h)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	ei = *(*int32)(unsafe.Add(a, uint32(h)))
	if 0 < ei {
		goto q
	}
	ej = *(*int32)(unsafe.Add(a, uint32(j)+76))
	if ej < 3 {
		goto q
	}
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(aJ))))
	ek = int32(*(*uint16)(unsafe.Add(a, _consts[108])))
	aK = bM - ek
	if bM == 0 {
		ag = aK
		goto h
	}
	if aK != 0 {
		ag = aK
		goto h
	}
	aL = aJ + 2
	aM = 23935924
	bN = 2
aK:
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(aL))))
	el = int32(*(*uint16)(unsafe.Add(a, uint32(aM))))
	aN = bO - el
	if bO == 0 {
		ag = aN
		goto h
	}
	if aN != 0 {
		ag = aN
		goto h
	}
	bP = 2
	bQ = bN - 1
	if bQ != 0 {
		aL = aL + bP
		aM = aM + bP
		bN = bQ
		goto aK
	}
	bR = 0
aL:
	if bR != 0 {
		goto q
	}
	em = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+276)) = uint8(em)
q:
	S = Fn25472(m, 68)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	if S == 0 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aJ
	l = j + 12
	bS = 8
	C = *(*int32)(unsafe.Add(a, uint32(j)+76))
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(bS)
	*(*int32)(unsafe.Add(a, uint32(l))) = 24309316
	ah = *(*int32)(unsafe.Add(a, uint32(j+bS)))
	if ah == 0 {
		goto aN
	}
	if C < -1 {
		goto r
	}
	if 0&base.B2i32(C == -1) != 0 {
		goto r
	}
	if C == -1 {
		goto aO
	}
	ep = int32(*(*uint16)(unsafe.Add(a, uint32(ah+C<<1))))
	if ep != 0 {
		goto r
	}
	H = C
	ai = 8
F:
	if H <= 1023 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = H
	bT = ai | -32
aQ:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = ah
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(bT)
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = H + 1
G:
	aO = 2
	*(*uint16)(unsafe.Add(a, uint32(S)+8)) = uint16(aO)
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = 24309316
	Fn26021(m, S, l, aO, aO, h)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+224)) = S
	eu = Fn26714(m, l)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	ew = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ew
p:
	*(*int32)(unsafe.Add(a, uint32(f)+268)) = 6
	aj = Fn25472(m, 72)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+272)) = aj
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 23935980
	T = *(*int32)(unsafe.Add(a, uint32(f)+268))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = T
	if T <= 0 {
		goto H
	}
	bU = T & 3
	if 4 <= uint32(T) {
		goto aR
	}
	bW = ad
aS:
	bX = bU
	al = aj + bW*12
aT:
	*(*int64)(unsafe.Add(a, uint32(al))) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(al+8))) = 0
	bY = bX - 1
	if bY != 0 {
		bX = bY
		al = al + 12
		goto aT
	}
H:
	Fn26857(m, aH, 8777868, j+12, h)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	Fn26834(m, aH)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	eA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 0 < eA {
		goto aU
	}
aV:
	if R != 0 {
		goto aW
	}
aX:
	m.G0 = j + 80
	goto f
o:
	bF = aG
	goto E
aE:
	aG = f + 251
	goto o
aF:
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+28))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	if bB != 0 {
		aG = bB
		goto o
	}
	bC = 9357320
	bD = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	if bD != 0 {
		goto aY
	}
	aF = bC
aZ:
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if ec == 64 {
		goto a0
	}
	bE = aF
a1:
	bF = bE
	goto E
aY:
	aF = bD
	goto aZ
a0:
	bE = bC
	goto a1
aG:
	aI = 0
	goto aH
aI:
	bG = 8
	bH = *(*int32)(unsafe.Add(a, uint32(f)+228))
	bI = bH & -129
	if 132 <= bI {
		goto a2
	}
	bJ = bI + 9
a3:
	if bH < 0 {
		goto a4
	}
	bK = bJ
a5:
	bL = bK
	goto aJ
a2:
	bJ = bG
	goto a3
a4:
	bK = bG
	goto a5
h:
	bR = ag
	goto aL
aM:
	*(*int32)(unsafe.Add(a, uint32(f)+224)) = 0
	goto p
aN:
	eo = 2
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(eo)
	goto G
aO:
	if C != -1 {
		H = C
		ai = 8
		goto F
	}
	er = Fn26959(m, ah)
	a = m.M
	es = int32(*(*uint16)(unsafe.Add(a, uint32(l)+4)))
	H = er
	ai = es
	goto F
r:
	eq = 1
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(eq)
	*(*int64)(unsafe.Add(a, uint32(l)+12)) = 0
	goto G
aP:
	bT = ai&31 | H<<5
	goto aQ
aR:
	t = aj
	bV = ad
a6:
	aE = -4294967296
	*(*int64)(unsafe.Add(a, uint32(t))) = aE
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(t+8))) = ak
	*(*int32)(unsafe.Add(a, uint32(t+20))) = ak
	*(*int32)(unsafe.Add(a, uint32(t+32))) = ak
	*(*int64)(unsafe.Add(a, uint32(t+12))) = aE
	*(*int32)(unsafe.Add(a, uint32(t+44))) = ak
	*(*int64)(unsafe.Add(a, uint32(t+24))) = aE
	*(*int64)(unsafe.Add(a, uint32(t+36))) = aE
	aP = bV + 4
	if T&2147483644 != aP {
		t = t + 48
		bV = aP
		goto a6
	}
	if bU == 0 {
		goto H
	}
	bW = aP
	goto aS
aU:
	*(*int32)(unsafe.Add(a, uint32(f)+268)) = 0
	goto aV
aW:
	Fn26834(m, R)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	goto aX
aq:
	c = k + 12
	eH = m.G0
	D = eH - 16
	m.G0 = D
	d = Fn23051(m, bZ)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	aQ = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+224)) = uint16(aQ)
	aR = 24309316
	*(*int32)(unsafe.Add(a, uint32(d)+220)) = aR
	*(*uint16)(unsafe.Add(a, uint32(d)+160)) = uint16(aQ)
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = aR
	*(*uint16)(unsafe.Add(a, uint32(d)+96)) = uint16(aQ)
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = aR
	*(*int32)(unsafe.Add(a, uint32(d))) = 23939072
	i = Fn25595(m, d+284, l2)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(d)+356)) = aS
	dG = 0
	*(*int64)(unsafe.Add(a, uint32(d)+344)) = dG
	*(*int64)(unsafe.Add(a, uint32(d)+320)) = dG
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aS
	eK = *(*int32)(unsafe.Add(a, uint32(d)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+108))
	eM = m.T0[eL].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, aS, 1, D+12)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	b0 = 1
	eO = *(*int32)(unsafe.Add(a, uint32(d)))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+108))
	eQ = m.T0[eP].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, b0, b0, D+12)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	eS = *(*int32)(unsafe.Add(a, uint32(d)))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+108))
	eU = m.T0[eT].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, 2, 1, D+12)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	eW = *(*int32)(unsafe.Add(a, uint32(d)))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+108))
	eY = m.T0[eX].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, 3, 1, D+12)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	b1 = 0
	e0 = m.G0
	b = e0 - 480
	m.G0 = b
	e1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b1 < e1 {
		goto i
	}
	e2 = Fn24770(m, i)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	am = Fn22874(m, e2, i, c)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = am
	e5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < e5 {
		goto i
	}
	if am != 0 {
		goto a7
	}
	A = ad
a8:
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	switch fa {
	case 0:
		aU = 9357320
		goto s
	case 1:
		goto a9
	case 2:
		goto ba
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.G0 = b + 480
	i1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < i1 {
		goto I
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if bo == 0 {
		goto I
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(bo)))
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+208))
	dq = m.T0[i3].(func(*base.Module, int32) int32)(m, bo)
	a = m.M
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+352)) = uint8(dq)
	if dq != 0 {
		goto bb
	}
	*(*int64)(unsafe.Add(a, uint32(d)+328)) = 4503599627370496
	dt = -1
bc:
	*(*int32)(unsafe.Add(a, uint32(d)+340)) = dt
I:
	m.G0 = D + 16
	jc = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if jc <= 0 {
		G = d
		goto c
	}
	jd = *(*int32)(unsafe.Add(a, uint32(d)))
	je = *(*int32)(unsafe.Add(a, uint32(jd)+4))
	m.T0[je].(func(*base.Module, int32))(m, d)
	a = m.M
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	goto ar
a7:
	e6 = *(*int32)(unsafe.Add(a, uint32(am)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+92))
	e8 = m.T0[e7].(func(*base.Module, int32) int32)(m, am)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	A = e8
	goto a8
J:
	B = Fn26851(m, 0, b7, c)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	fd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < fd {
		goto t
	}
	if A == 0 {
		goto K
	}
	fe = Fn28015(m, A, 8688989)
	a = m.M
	if fe == 0 {
		goto K
	}
	aV = b + 472
	b8 = 9214020
	*(*int32)(unsafe.Add(a, uint32(aV))) = b8
	ff = Fn28022(m, b8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = ff
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 40
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b + 141
	*(*uint16)(unsafe.Add(a, uint32(b)+140)) = uint16(b9)
	dH = *(*int64)(unsafe.Add(a, uint32(aV)))
	fg = Fn25464(m, b+132, base.I32_wrap_i64(dH), base.I32_wrap_i64(int64(uint64(dH)>>32)), c)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	U = b + 464
	*(*int32)(unsafe.Add(a, uint32(U))) = A
	if A == 0 {
		goto bd
	}
	fi = Fn28022(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = fi
be:
	fj = *(*int32)(unsafe.Add(a, uint32(U)))
	fk = *(*int32)(unsafe.Add(a, uint32(U)+4))
	fl = Fn25464(m, b+132, fj, fk, c)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	an = b + 456
	ca = 8523802
	*(*int32)(unsafe.Add(a, uint32(an))) = ca
	fn = Fn28022(m, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(an)))
	fp = *(*int32)(unsafe.Add(a, uint32(an)+4))
	fq = Fn25464(m, fl, fo, fp, c)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	fs = *(*int32)(unsafe.Add(a, uint32(b)+132))
	aW = Fn26853(m, B, fs, 0, c)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if fu != 0 {
		goto bf
	}
bg:
	aX = 1
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	if cb != 2 {
		goto bh
	}
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = cc
	cd = Fn26853(m, B, 8523784, cc, c)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	if aW == 0 {
		aY = aX
		aZ = cd
		goto L
	}
	Fn26834(m, aW)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	aY = aX
	aZ = cd
L:
	fB = *(*int32)(unsafe.Add(a, uint32(c)))
	cf = aY
	cg = fB
	g = aZ
bi:
	if 0 < cg {
		goto d
	}
	if g == 0 {
		goto bj
	}
	fC = *(*int32)(unsafe.Add(a, uint32(g)+108))
	ch = fC
bk:
	if ch <= 8 {
		goto bl
	}
	if c == 0 {
		goto bm
	}
	fD = *(*int32)(unsafe.Add(a, uint32(c)))
	if fD <= 0 {
		goto bn
	}
bo:
	V = 0
j:
	ci = 0
	if c == ci {
		goto bp
	}
	fI = *(*int32)(unsafe.Add(a, uint32(c)))
	if fI <= 0 {
		goto bq
	}
br:
	W = 0
k:
	Fn23271(m, d, V, W)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	cj = Fn24648(m, i, c)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+320)) = cj
	fP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < fP {
		goto d
	}
	if cj == 0 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = 0
	ao = d + 156
	Fn26696(m, ao)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	ck = d + 220
	Fn26696(m, ck)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	fS = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+388)) = uint16(fS)
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 24309316
	if 3 < uint32(l0) {
		goto l
	}
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = ap
	fT = Fn25613(m, i, 8746366, ap, ap, b+452)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	if fT <= 0 {
		goto bt
	}
bu:
	a1 = 1
bv:
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	switch fX {
	case 0:
		a3 = 9357320
		goto u
	case 1:
		goto bw
	case 2:
		goto bx
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	b7 = aU
	goto J
a9:
	aU = i + 19
	goto s
ba:
	b2 = *(*int32)(unsafe.Add(a, uint32(i)+28))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	if b3 != 0 {
		aU = b3
		goto s
	}
	b4 = 9357320
	b5 = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	if b5 != 0 {
		goto by
	}
	aT = b4
bz:
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if fb == 64 {
		goto bA
	}
	b6 = aT
bB:
	b7 = b6
	goto J
by:
	aT = b5
	goto bz
bA:
	b6 = b4
	goto bB
t:
	if B == 0 {
		goto i
	}
	Fn26834(m, B)
	a = m.M
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	goto i
K:
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = ce
	fz = Fn26853(m, B, 8523784, ce, c)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	aY = b1
	aZ = fz
	goto L
bd:
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = 0
	goto be
bf:
	fv = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn25474(m, fv)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	goto bg
bh:
	cf = aX
	cg = cb
	g = aW
	goto bi
d:
	if g == 0 {
		goto t
	}
	Fn26834(m, g)
	a = m.M
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	goto t
bj:
	ch = 0
	goto bk
bl:
	*(*int32)(unsafe.Add(a, uint32(c))) = 3
	goto d
bm:
	V = 0
	goto j
bn:
	if g == 0 {
		goto bC
	}
	switch int32(1) {
	case 0:
		goto bD
	case 1:
		goto bE
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	goto bo
bC:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	V = 0
	goto j
bE:
	fG = *(*int32)(unsafe.Add(a, uint32(g)+12))
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	V = fH
	goto j
bD:
	fE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	V = fF
	goto j
bp:
	W = 0
	goto k
bq:
	if g == 0 {
		goto bF
	}
	switch ci {
	case 0:
		goto bG
	case 1:
		goto bH
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	goto br
bF:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	W = 0
	goto k
bH:
	fL = *(*int32)(unsafe.Add(a, uint32(g)+12))
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	W = fM
	goto k
bG:
	fJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	W = fK
	goto k
bs:
	*(*int32)(unsafe.Add(a, uint32(c))) = 7
	goto d
l:
	gK = base.B2i32(l0 == -1)
	if l0 == -1 {
		goto M
	}
	if l1 == -1 {
		goto M
	}
	L = Fn26707(m, b+308, b+384)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	gM = *(*int32)(unsafe.Add(a, uint32(L)+8))
	cO = int32(*(*int16)(unsafe.Add(a, uint32(L)+4)))
	if cO < 0 {
		goto bI
	}
	cP = cO >> 5
bJ:
	if cP != 0 {
		goto bK
	}
	q = Fn26846(m, g, l0, 0, c)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < gQ {
		aC = q
		goto v
	}
	if q == 0 {
		goto bL
	}
	gR = *(*int32)(unsafe.Add(a, uint32(q)+88))
	gS = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(gR)>>28))+uint32(_consts[109]))))
	cQ = gS
bM:
	switch cQ {
	case 0:
		goto bN
	default:
		aC = q
	case 8:
		goto bO
	}
v:
	*(*int32)(unsafe.Add(a, uint32(c))) = 3
	iU = Fn26714(m, L)
	a = m.M
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	y = aC
b:
	iW = Fn26714(m, b+384)
	a = m.M
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	if y == 0 {
		goto d
	}
	Fn26834(m, y)
	a = m.M
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	goto d
bt:
	a0 = 0
	fV = Fn25613(m, i, 8514557, a0, a0, b+380)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	if fV <= 0 {
		a1 = a0
		goto bv
	}
	goto bu
N:
	if aq == 0 {
		goto l
	}
	fZ = Fn28015(m, aq, 8884054)
	a = m.M
	if fZ == 0 {
		goto l
	}
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = ar
	u = Fn25594(m, b+232, aq, ar, ar, ar)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	f1 = Fn25552(m, d+40, d+4, 1, b+376)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	f3 = Fn25595(m, b+68, f1)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	if a1 == 0 {
		goto bP
	}
bQ:
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	switch gb {
	case 0:
		cw = 9357320
		goto O
	case 1:
		goto bR
	case 2:
		goto bS
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	aq = a3
	goto N
bw:
	a3 = i + 19
	goto u
bx:
	cl = *(*int32)(unsafe.Add(a, uint32(i)+28))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	if cm != 0 {
		a3 = cm
		goto u
	}
	cn = 9357320
	co = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	if co != 0 {
		goto bT
	}
	a2 = cn
bU:
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if fY == 64 {
		goto bV
	}
	cp = a2
bW:
	aq = cp
	goto N
bT:
	a2 = co
	goto bU
bV:
	cp = cn
	goto bW
e:
	gG = Fn25590(m, b+68)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	gI = Fn25590(m, u)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	goto l
bP:
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if 0 < f5 {
		goto e
	}
	cq = b + 68
	cr = 9357320
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	switch f6 {
	case 0:
		a4 = cr
		goto w
	case 1:
		goto bX
	case 2:
		goto bY
	default:
	}
bZ:
	base.Wasm_trap_unreachable()
	for {
	}
b0:
	if ga == 0 {
		goto e
	}
	goto bQ
x:
	ga = Fn28015(m, a4, a5)
	a = m.M
	goto b0
b1:
	a5 = b + 87
	goto x
w:
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+4)))
	switch f8 {
	case 0:
		a5 = cr
		goto x
	case 1:
		goto b1
	case 2:
		goto b2
	default:
		goto bZ
	}
bX:
	a4 = u + 19
	goto w
bY:
	f7 = *(*int32)(unsafe.Add(a, uint32(u)+28))
	cs = *(*int32)(unsafe.Add(a, uint32(f7)+4))
	if cs != 0 {
		goto b3
	}
	ct = 9357320
b4:
	a4 = ct
	goto w
b3:
	ct = cs
	goto b4
b2:
	f9 = *(*int32)(unsafe.Add(a, uint32(cq)+28))
	cu = *(*int32)(unsafe.Add(a, uint32(f9)+4))
	if cu != 0 {
		goto b5
	}
	cv = 9357320
b6:
	a5 = cv
	goto x
b5:
	cv = cu
	goto b6
P:
	aa = b + 376
	gi = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 0 < gi {
		goto Q
	}
	ab = Fn25472(m, 4580)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	if ab == 0 {
		goto b7
	}
	Fn23191(m, ab, i, aa, 1)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	gm = *(*int32)(unsafe.Add(a, uint32(aa)))
	if gm <= 0 {
		K = ab
		goto R
	}
	gn = *(*int32)(unsafe.Add(a, uint32(ab)))
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+4))
	m.T0[gp].(func(*base.Module, int32))(m, ab)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
Q:
	K = 0
R:
	gr = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if gr <= 0 {
		goto b8
	}
	if K == 0 {
		goto e
	}
b9:
	gD = *(*int32)(unsafe.Add(a, uint32(K)))
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+4))
	m.T0[gE].(func(*base.Module, int32))(m, K)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	goto e
y:
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	switch gf {
	case 0:
		cE = 9357320
		goto S
	case 1:
		goto ca
	case 2:
		goto cb
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	if X == 0 {
		goto y
	}
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if gc == 0 {
		goto y
	}
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(b+68)+4)))
	switch gd {
	case 0:
		cx = 9357320
		goto U
	case 1:
		goto cc
	case 2:
		goto cd
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	X = cw
	goto T
bR:
	cw = u + 14
	goto O
bS:
	X = u + 23
	goto T
V:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if cy == 0 {
		goto ce
	}
	a7 = X + 1
	I = a6
	a8 = 3
	Y = cy
cf:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if Y != cz {
		as = I
		at = Y
		goto z
	}
	if cz == 0 {
		as = I
		at = Y
		goto z
	}
	if a8 == 0 {
		as = I
		at = Y
		goto z
	}
	a9 = 1
	cA = I + a9
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if cB != 0 {
		a7 = a7 + a9
		I = cA
		a8 = a8 - a9
		Y = cB
		goto cf
	}
	as = cA
	at = 0
z:
	cC = as
	cD = at
cg:
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(cC))))
	if cD-ge != 0 {
		goto P
	}
	goto y
U:
	a6 = cx
	goto V
cc:
	cx = b + 82
	goto U
cd:
	a6 = b + 91
	goto V
ce:
	cC = a6
	cD = 0
	goto cg
W:
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(b+68)+4)))
	switch gg {
	case 0:
		cF = 9357320
		goto X
	case 1:
		goto ch
	case 2:
		goto ci
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	ba = cE
	goto W
ca:
	cE = u + 5
	goto S
cb:
	ba = u + 5
	goto W
Y:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if cG == 0 {
		goto cj
	}
	bc = ba + 1
	J = bb
	bd = 11
	Z = cG
ck:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if Z != cH {
		au = J
		av = Z
		goto A
	}
	if cH == 0 {
		au = J
		av = Z
		goto A
	}
	if bd == 0 {
		au = J
		av = Z
		goto A
	}
	be = 1
	cI = J + be
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	if cJ != 0 {
		bc = bc + be
		J = cI
		bd = bd - be
		Z = cJ
		goto ck
	}
	au = cI
	av = 0
A:
	cK = au
	cL = av
cl:
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(cK))))
	if base.B2i32(cL-gh == 0)&(a1^-1) != 0 {
		goto e
	}
	goto P
X:
	bb = cF
	goto Y
ch:
	cF = b + 73
	goto X
ci:
	bb = b + 73
	goto Y
cj:
	cK = bb
	cL = 0
	goto cl
b7:
	gk = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 0 < gk {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = 7
	K = 0
	goto R
b8:
	gs = *(*int32)(unsafe.Add(a, uint32(l0<<2)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = gs
	v = b + 132
	gt = 8
	*(*uint16)(unsafe.Add(a, uint32(v)+4)) = uint16(gt)
	*(*int32)(unsafe.Add(a, uint32(v))) = 24309316
	bf = *(*int32)(unsafe.Add(a, uint32(b+372)))
	if bf == 0 {
		goto cm
	}
	aw = Fn26959(m, bf)
	a = m.M
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(v)+4)))
	if aw <= 1023 {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = aw
	cN = cM | -32
co:
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = bf
	*(*uint16)(unsafe.Add(a, uint32(v)+4)) = uint16(cN)
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aw + 1
cp:
	gv = *(*int32)(unsafe.Add(a, uint32(b)+372))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gv
	Fn23207(m, b+308, K, v, b+376)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	gx = Fn26722(m, b+384, b+308)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	gz = Fn26714(m, b+308)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	gB = Fn26714(m, v)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	goto b9
cm:
	gu = 2
	*(*uint16)(unsafe.Add(a, uint32(v)+4)) = uint16(gu)
	goto cp
cn:
	cN = cM&31 | aw<<5
	goto co
M:
	if gK == 0 {
		goto cq
	}
	if l1 != -1 {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 3
	dp = 0
cs:
	Fn24686(m, d, i, c)
	a = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	y = dp
	goto b
Z:
	g9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < g9 {
		aC = r
		goto v
	}
	if r == 0 {
		goto ct
	}
	ha = *(*int32)(unsafe.Add(a, uint32(r)+88))
	hb = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(ha)>>28))+uint32(_consts[109]))))
	cU = hb
cu:
	switch cU {
	case 0:
		goto cv
	default:
		aC = r
		goto v
	case 8:
		goto cw
	}
bI:
	cP = gM
	goto bJ
bK:
	gN = Fn26846(m, g, l1, 0, c)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	r = gN
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = cT
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+452))
	Fn26706(m, L, 1, b+300, g3)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g5
	g6 = Fn26846(m, g, l1, 0, c)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	if q != 0 {
		goto cx
	}
cy:
	r = g6
	goto Z
bO:
	gW = Fn26849(m, q, 0, b+452, c)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	gY = Fn26849(m, q, 1, b+448, c)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = gY
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+448))
	Fn26706(m, ck, 1, b+304, g0)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+304))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g2
	cT = gW
	goto aa
bN:
	if c != 0 {
		goto cz
	}
cA:
	bg = 0
ab:
	cT = bg
	goto aa
bL:
	cQ = -1
	goto bM
cz:
	gT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < gT {
		bg = 0
		goto ab
	}
	if q != 0 {
		goto cB
	}
	cS = 1
cC:
	*(*int32)(unsafe.Add(a, uint32(c))) = cS
	goto cA
cB:
	gU = *(*int32)(unsafe.Add(a, uint32(q)+4))
	gV = *(*int32)(unsafe.Add(a, uint32(q)+88))
	cR = Fn26887(m, gU+20, gV, b+452)
	a = m.M
	if cR != 0 {
		bg = cR
		goto ab
	}
	cS = 17
	goto cC
cx:
	Fn26834(m, q)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	goto cy
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cX
	n = b + 232
	E = *(*int32)(unsafe.Add(a, uint32(b)+452))
	hm = 8
	*(*uint16)(unsafe.Add(a, uint32(n)+4)) = uint16(hm)
	*(*int32)(unsafe.Add(a, uint32(n))) = 24309316
	ax = *(*int32)(unsafe.Add(a, uint32(b+228)))
	if ax == 0 {
		goto cD
	}
	if E < -1 {
		goto B
	}
	if 0&base.B2i32(E == -1) != 0 {
		goto B
	}
	if E == -1 {
		goto cE
	}
	ho = int32(*(*uint16)(unsafe.Add(a, uint32(ax+E<<1))))
	if ho != 0 {
		goto B
	}
	N = E
	ay = 8
ad:
	if N <= 1023 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = N
	cY = ay | -32
cG:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = ax
	*(*uint16)(unsafe.Add(a, uint32(n)+4)) = uint16(cY)
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = N + 1
ae:
	hs = *(*int32)(unsafe.Add(a, uint32(b)+228))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = hs
	if cf == 0 {
		goto cH
	}
	bi = b + 216
	c0 = 9214020
	*(*int32)(unsafe.Add(a, uint32(bi))) = c0
	hv = Fn28022(m, c0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = hv
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = c1
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 40
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b + 141
	*(*uint16)(unsafe.Add(a, uint32(b)+140)) = uint16(c1)
	dI = *(*int64)(unsafe.Add(a, uint32(bi)))
	hw = Fn25464(m, b+132, base.I32_wrap_i64(dI), base.I32_wrap_i64(int64(uint64(dI)>>32)), c)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	ac = b + 208
	*(*int32)(unsafe.Add(a, uint32(ac))) = A
	if A == 0 {
		goto cI
	}
	hy = Fn28022(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = hy
cJ:
	hz = *(*int32)(unsafe.Add(a, uint32(ac)))
	hA = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	hB = Fn25464(m, b+132, hz, hA, c)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	az = b + 200
	c2 = 8821917
	*(*int32)(unsafe.Add(a, uint32(az))) = c2
	hD = Fn28022(m, c2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = hD
	hE = *(*int32)(unsafe.Add(a, uint32(az)))
	hF = *(*int32)(unsafe.Add(a, uint32(az)+4))
	hG = Fn25464(m, hB, hE, hF, c)
	a = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	hI = *(*int32)(unsafe.Add(a, uint32(b)+132))
	bj = Fn26853(m, B, hI, 0, c)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if hK != 0 {
		goto cK
	}
cL:
	c3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if c3 != 2 {
		goto cM
	}
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = c4
	c5 = Fn26853(m, B, 8821899, c4, c)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	if bj == 0 {
		bk = c5
		goto af
	}
	Fn26834(m, bj)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	bk = c5
af:
	hP = *(*int32)(unsafe.Add(a, uint32(c)))
	O = bk
	c6 = hP
cN:
	if 0 < c6 {
		goto ag
	}
	if O == 0 {
		goto cO
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(O)+108))
	c7 = hQ
cP:
	if c7 < 4 {
		goto ag
	}
	hR = Fn26849(m, O, l1-4, b+452, c)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	db = hR
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = db
	o = b + 68
	F = *(*int32)(unsafe.Add(a, uint32(b)+452))
	hW = 8
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(hW)
	*(*int32)(unsafe.Add(a, uint32(o))) = 24309316
	aA = *(*int32)(unsafe.Add(a, uint32(b - -64)))
	if aA == 0 {
		goto cR
	}
	if F < -1 {
		goto C
	}
	if 0&base.B2i32(F == -1) != 0 {
		goto C
	}
	if F == -1 {
		goto cS
	}
	hY = int32(*(*uint16)(unsafe.Add(a, uint32(aA+F<<1))))
	if hY != 0 {
		goto C
	}
	P = F
	aB = 8
ah:
	if P <= 1023 {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = P
	dc = aB | -32
cU:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aA
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(dc)
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = P + 1
ai:
	bl = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+140)) = uint16(bl)
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 24309316
	Fn26021(m, b+132, o, bl, bl, c)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	Fn26024(m, b+132, L, n, d+92, c)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	h4 = Fn26020(m, b+132)
	a = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	h6 = Fn26714(m, o)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h8
	if O != 0 {
		goto cV
	}
cW:
	ia = Fn26714(m, n)
	a = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	ic = Fn26714(m, L)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	Fn24686(m, d, i, c)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	y = r
	goto b
cw:
	hf = Fn26849(m, r, 0, b+452, c)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	hh = Fn26849(m, r, 1, b+448, c)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = hh
	hj = *(*int32)(unsafe.Add(a, uint32(b)+448))
	Fn26706(m, ao, 1, b+296, hj)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	hl = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hl
	cX = hf
	goto ac
cv:
	if c != 0 {
		goto cX
	}
cY:
	bh = 0
aj:
	cX = bh
	goto ac
ct:
	cU = -1
	goto cu
cX:
	hc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < hc {
		bh = 0
		goto aj
	}
	if r != 0 {
		goto cZ
	}
	cW = 1
c0:
	*(*int32)(unsafe.Add(a, uint32(c))) = cW
	goto cY
cZ:
	hd = *(*int32)(unsafe.Add(a, uint32(r)+4))
	he = *(*int32)(unsafe.Add(a, uint32(r)+88))
	cV = Fn26887(m, hd+20, he, b+452)
	a = m.M
	if cV != 0 {
		bh = cV
		goto aj
	}
	cW = 17
	goto c0
cD:
	hn = 2
	*(*uint16)(unsafe.Add(a, uint32(n)+4)) = uint16(hn)
	goto ae
cE:
	if E != -1 {
		N = E
		ay = 8
		goto ad
	}
	hq = Fn26959(m, ax)
	a = m.M
	hr = int32(*(*uint16)(unsafe.Add(a, uint32(n)+4)))
	N = hq
	ay = hr
	goto ad
B:
	hp = 1
	*(*uint16)(unsafe.Add(a, uint32(n)+4)) = uint16(hp)
	*(*int64)(unsafe.Add(a, uint32(n)+12)) = 0
	goto ae
cF:
	cY = ay&31 | N<<5
	goto cG
cH:
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = cZ
	ht = Fn26853(m, B, 8821899, cZ, c)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	bk = ht
	goto af
cI:
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = 0
	goto cJ
cK:
	hL = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn25474(m, hL)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	goto cL
cM:
	O = bj
	c6 = c3
	goto cN
ag:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = c8
	if g == c8 {
		goto c1
	}
	hT = *(*int32)(unsafe.Add(a, uint32(g)+108))
	c9 = hT
c2:
	if c9 <= 12 {
		goto c3
	}
	da = l1 + 5
c4:
	hU = Fn26849(m, g, da, b+452, c)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	db = hU
	goto cQ
cO:
	c7 = 0
	goto cP
c1:
	c9 = 0
	goto c2
c3:
	da = 8
	goto c4
cR:
	hX = 2
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(hX)
	goto ai
cS:
	if F != -1 {
		P = F
		aB = 8
		goto ah
	}
	h0 = Fn26959(m, aA)
	a = m.M
	h1 = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	P = h0
	aB = h1
	goto ah
C:
	hZ = 1
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(hZ)
	*(*int64)(unsafe.Add(a, uint32(o)+12)) = 0
	goto ai
cT:
	dc = aB&31 | P<<5
	goto cU
cV:
	Fn26834(m, O)
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	goto cW
cq:
	dd = 0
	de = d + 92
	ig = Fn26708(m, de, b+384, dd)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	ii = *(*int32)(unsafe.Add(a, uint32(d)+100))
	df = int32(*(*int16)(unsafe.Add(a, uint32(d)+96)))
	if df < 0 {
		goto c5
	}
	dg = df >> 5
c6:
	if dg != 0 {
		dp = dd
		goto cs
	}
	w = Fn26846(m, g, l0, 0, c)
	a = m.M
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	ik = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < ik {
		goto c7
	}
	if w == 0 {
		goto c8
	}
	il = *(*int32)(unsafe.Add(a, uint32(w)+88))
	im = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(il)>>28))+uint32(_consts[109]))))
	dh = im
c9:
	switch dh {
	case 0:
		goto da
	default:
	case 8:
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 3
	y = w
	goto b
c5:
	dg = ii
	goto c6
c7:
	*(*int32)(unsafe.Add(a, uint32(c))) = 3
	y = w
	goto b
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dk
	ix = *(*int32)(unsafe.Add(a, uint32(b)+452))
	Fn26706(m, de, 1, b+56, ix)
	a = m.M
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	iz = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = iz
	Fn24686(m, d, i, c)
	a = m.M
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	y = w
	goto b
da:
	if c != 0 {
		goto dc
	}
dd:
	bm = 0
al:
	dk = bm
	goto ak
db:
	in = Fn26849(m, w, 0, b+452, c)
	a = m.M
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	ip = Fn26849(m, w, 1, b+448, c)
	a = m.M
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ip
	ir = *(*int32)(unsafe.Add(a, uint32(b)+448))
	Fn26706(m, ao, 1, b+60, ir)
	a = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	it = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = it
	dk = in
	goto ak
c8:
	dh = -1
	goto c9
dc:
	iu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < iu {
		bm = 0
		goto al
	}
	if w != 0 {
		goto de
	}
	dj = 1
df:
	*(*int32)(unsafe.Add(a, uint32(c))) = dj
	goto dd
de:
	iv = *(*int32)(unsafe.Add(a, uint32(w)+4))
	iw = *(*int32)(unsafe.Add(a, uint32(w)+88))
	di = Fn26887(m, iv+20, iw, b+452)
	a = m.M
	if di != 0 {
		bm = di
		goto al
	}
	dj = 17
	goto df
cr:
	x = Fn26846(m, g, l1, 0, c)
	a = m.M
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	iC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < iC {
		goto dg
	}
	if x == 0 {
		goto dh
	}
	iD = *(*int32)(unsafe.Add(a, uint32(x)+88))
	iE = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(iD)>>28))+uint32(_consts[109]))))
	dl = iE
di:
	switch dl {
	case 0:
		goto dj
	default:
	case 8:
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 3
	y = x
	goto b
dg:
	*(*int32)(unsafe.Add(a, uint32(c))) = 3
	y = x
	goto b
am:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = do
	iP = *(*int32)(unsafe.Add(a, uint32(b)+452))
	Fn26706(m, d+92, 1, b+48, iP)
	a = m.M
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	iR = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = iR
	Fn24686(m, d, i, c)
	a = m.M
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	y = x
	goto b
dj:
	if c != 0 {
		goto dl
	}
dm:
	bn = 0
an:
	do = bn
	goto am
dk:
	iF = Fn26849(m, x, 0, b+452, c)
	a = m.M
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
	iH = Fn26849(m, x, 1, b+448, c)
	a = m.M
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iH
	iJ = *(*int32)(unsafe.Add(a, uint32(b)+448))
	Fn26706(m, ao, 1, b+52, iJ)
	a = m.M
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	iL = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = iL
	do = iF
	goto am
dh:
	dl = -1
	goto di
dl:
	iM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < iM {
		bn = 0
		goto an
	}
	if x != 0 {
		goto dn
	}
	dn = 1
do:
	*(*int32)(unsafe.Add(a, uint32(c))) = dn
	goto dm
dn:
	iN = *(*int32)(unsafe.Add(a, uint32(x)+4))
	iO = *(*int32)(unsafe.Add(a, uint32(x)+88))
	dm = Fn26887(m, iN+20, iO, b+452)
	a = m.M
	if dm != 0 {
		bn = dm
		goto an
	}
	dn = 17
	goto do
bb:
	dr = *(*int32)(unsafe.Add(a, uint32(d)+76))
	i5 = *(*int32)(unsafe.Add(a, uint32(dr)))
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+212))
	kj = m.T0[i6].(func(*base.Module, int32) float64)(m, dr)
	a = m.M
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(d)+328)) = kj
	ds = *(*int32)(unsafe.Add(a, uint32(d)+76))
	i8 = *(*int32)(unsafe.Add(a, uint32(ds)))
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)+216))
	ja = m.T0[i9].(func(*base.Module, int32) int32)(m, ds)
	a = m.M
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	dt = ja
	goto bc
as:
	jF = Fn24770(m, aD)
	a = m.M
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	jH = Fn22874(m, jF, aD, z)
	a = m.M
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = jH
	goto at
dp:
	*(*int32)(unsafe.Add(a, uint32(z))) = 7
	*(*int32)(unsafe.Add(a, uint32(e)+320)) = 0
	goto g
au:
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	if bq != 0 {
		goto dq
	}
dr:
	s = Fn25472(m, 564)
	a = m.M
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	if s == 0 {
		goto dp
	}
	jP = 2
	*(*uint16)(unsafe.Add(a, uint32(s)+168)) = uint16(jP)
	*(*int32)(unsafe.Add(a, uint32(s)+164)) = 24309316
	*(*int32)(unsafe.Add(a, uint32(s))) = 23937508
	jQ = Fn25592(m, s+316)
	a = m.M
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	jS = 2
	*(*uint16)(unsafe.Add(a, uint32(s)+356)) = uint16(jS)
	*(*int32)(unsafe.Add(a, uint32(s)+352)) = 24309316
	jT = Fn25592(m, s+492)
	a = m.M
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	jV = Fn25592(m, s+528)
	a = m.M
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
	jX = Fn25586(m)
	a = m.M
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	Fn24649(m, s, jX, 0, z, 1)
	a = m.M
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+320)) = s
	goto av
dq:
	jL = Fn24657(m, bq)
	a = m.M
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	Fn24939(m, jL)
	a = m.M
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
	goto dr
aw:
	dC = *(*int32)(unsafe.Add(a, uint32(e)+76))
	j7 = *(*int32)(unsafe.Add(a, uint32(dC)))
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)+212))
	kk = m.T0[j8].(func(*base.Module, int32) float64)(m, dC)
	a = m.M
	j9 = m.ExcPending
	if j9 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(e)+328)) = kk
	dD = *(*int32)(unsafe.Add(a, uint32(e)+76))
	ka = *(*int32)(unsafe.Add(a, uint32(dD)))
	kb = *(*int32)(unsafe.Add(a, uint32(ka)+216))
	kc = m.T0[kb].(func(*base.Module, int32) int32)(m, dD)
	a = m.M
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	dE = kc
	goto ax
ay:
	G = e
	goto c
}
func Fn23064(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c, d int32
	a = -1
	if l0 == a {
		b = a
	} else {
		b = l0 + 4
	}
	c = Fn23062(m, a, b, l1)
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn24316(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a2, gJ, g, gK, l, gL, a3, gM, cC, gN, e, gO, b, gP, gQ, s int32
	var an, cD, gR, gS, gT, gU, ao, gV, gW, t, ap, cE, gX, gY, gZ, g0 int32
	var u, aq, cF, g1, g2, g3, g4, cG, ar, g5, g6, v, as, cH, g7, g8 int32
	var g9, ha, hb, cI, cJ, cK, cL, a4, hc, cM, a5, cN, cO, hd, at, he int32
	var cP, cQ, cR, cS, a6, hf, cT, a7, au, hg, cU, hh, hi, hj, hk, cV int32
	var hl, hm, hn, ho, hp, cW, hq, a8, hr, hs, ht, w, av, cX, hu, hv int32
	var hw, hx, aw, cY, hy, J, ax, hz, cZ, c0, c1, c2, ay, az, c3, aA int32
	var hA, c4, aB, hB, c5, a9, c6, ba, hC, hD, x, aC, c7, hE, hF, hG int32
	var hH, K, hI, hJ, y, aD, c8, hK, hL, hM, hN, hO, bb, hP, c9, da int32
	var hQ, db, hR, hS, hT, hU, hV, hW, hX, dc, hY, dd, hZ, de, df, h0 int32
	var h1, h2, h3, h4, dg, h5, dh, di, h6, h7, h8, h9, ia, ib, ic, id int32
	var ie, dj, ig, ih, ii, ij, ik, il, im, dk, dl, in, dm, io, ip, iq int32
	var ir, is, it, dn, c, iu, k, iv, j, iw, do, ix, dp, dq, iy, iz int32
	var iA, dr, d, ds, iB, f, bc, iC, dt, aE, L, du, iD, bd, aF, be int32
	var dv, dw, dx, N, iE, dy, iF, bf, bg, dz, dA, bh, dB, bi, dC, dD int32
	var dE, dF, dG, O, bj, iG, dH, aG, P, dI, iH, bk, aH, bl, dJ, dK int32
	var dL, Q, iI, dM, iJ, bm, bn, dN, dO, bo, dP, bp, dQ, dR, dS, dT int32
	var dU, R, bq, iK, dV, aI, S, dW, iL, br, aJ, bs, dX, dY, dZ, T int32
	var iM, d0, iN, bt, bu, d1, d2, bv, d3, bw, d4, d5, d6, d7, d8, U int32
	var bx, iO, d9, aK, V, ea, iP, by, aL, bz, eb, ec, ed, W, iQ, ee int32
	var iR, bA, bB, ef, eg, bC, eh, bD, ei, ej, ek, el, em, X, bE, iS int32
	var en, aM, Y, eo, iT, bF, aN, bG, ep, eq, er, Z, iU, es, iV, bH int32
	var bI, et, eu, bJ, ev, bK, ew, ex, ey, ez, eA, aa, bL, iW, eB, aO int32
	var ab, eC, iX, bM, aP, bN, eD, eE, eF, ac, iY, eG, iZ, bO, bP, eH int32
	var eI, bQ, eJ, bR, eK, eL, eM, eN, eO, ad, bS, i0, eP, aQ, ae, eQ int32
	var i1, bT, aR, bU, eR, eS, eT, af, i2, eU, i3, bV, bW, eV, eW, bX int32
	var eX, bY, eY, eZ, e0, e1, e2, ag, e3, i4, e4, e5, i5, i6, i7, e6 int32
	var i8, e7, e8, i9, ja, jb, e9, jc, fa, fb, jd, je, jf, fc, jg, fd int32
	var fe, jh, ji, jj, ff, jk, fg, fh, jl, jm, jn, fi, jo, fj, fk, jp int32
	var jq, jr, fl, js, fm, fn, jt, ju, jv, fo, jw, fp, fq, jx, jy, jz int32
	var fr, jA, fs, ft, jB, jC, jD, fu, h, jE, fv, fw, fx, jF, fy, jG int32
	var fz, jH, jI, jJ, fA, jK, jL, fB, jM, bZ, fC, o, jN, jO, jP, aS int32
	var fD, z, jQ, b0, b1, fE, p, jR, jS, jT, jU, jV, jW, jX, fF, jY int32
	var jZ, n, j0, j1, j2, aT, j3, j4, j5, j6, fG, j7, j8, j9, A, aU int32
	var ka, kb, kc, kd, fH, ke, kf, fI, kg, kh, ki, kj, b2, kk, kl, fJ int32
	var b3, km, C, b4, kn, fK, fL, ko, fM, kp, aV, kq, b5, fN, b6, kr int32
	var D, b7, ks, fO, fP, kt, fQ, ku, aW, kv, b8, kw, kx, ky, fR, b9 int32
	var kz, E, ca, kA, fS, fT, kB, fU, kC, ah, kD, fV, cb, kE, kF, kG int32
	var fW, cc, kH, kI, fX, fY, cd, kJ, F, ce, kK, fZ, f0, kL, f1, kM int32
	var aX, kN, f2, cf, kO, kP, aY, kQ, cg, f3, ch, kR, kS, ci, cj, kT int32
	var kU, ck, f4, f5, q, ai, kV, kW, kX, kY, f6, kZ, k0, k1, B, aj int32
	var k2, k3, k4, k5, f7, k6, k7, k8, k9, f8, i, la, f9, cl, cm, lb int32
	var lc, cn, ga, co, gb, ak, cp, cq, cr, ld, gc, aZ, a0, gd, le, cs int32
	var a1, ct, ge, gf, gg, al, lf, gh, lg, cu, cv, gi, gj, cw, gk, cx int32
	var gl, gm, gn, gp, gq, am, cy, gr, gs, cz, cA, lh, li, lj, lk, ll int32
	var lm, gt, ln, gu, gv, lo, lp, lq, lr, ls, lt, lu, lv, lw, lx, gw int32
	var ly, gx, gy, lz, lA, lB, lC, G, lD, cB, gz, r, lE, lF, lG, H int32
	var lH, lI, lJ, lK, lL, lM, lN, lO, lP, lQ, lR, lS, lT, lU, lV, lW int32
	var I int32
	var gA, gB, gC, gD, gE, gF, gG, gH, gI int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = hh, h0, h3, h6, h9, ib, id, ik, ip, ir, lb, lo, lz, lO, lQ, lS
	a2 = 0
	gJ = m.G0
	g = gJ - 224
	m.G0 = g
	gK = *(*int32)(unsafe.Add(a, uint32(l2)))
	if a2 < gK {
		I = a2
		goto j
	}
	if 2 <= l1 {
		goto ae
	}
	l = Fn25472(m, 16)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	if l == 0 {
		goto af
	}
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = cC
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = 23929628
	gN = *(*int32)(unsafe.Add(a, uint32(l2)))
	if gN <= cC {
		goto ag
	}
ah:
	lU = *(*int32)(unsafe.Add(a, uint32(l)))
	lV = *(*int32)(unsafe.Add(a, uint32(lU)+4))
	m.T0[lV].(func(*base.Module, int32))(m, l)
	a = m.M
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	I = 0
j:
	m.G0 = g + 224
	return I
ae:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	I = a2
	goto j
a:
	return 0
af:
	a3 = 0
	gM = *(*int32)(unsafe.Add(a, uint32(l2)))
	if a3 < gM {
		I = a3
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	I = a3
	goto j
ag:
	e = g + 160
	gO = m.G0
	b = gO - 480
	m.G0 = b
	gP = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+416)) = uint16(gP)
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = 24309316
	gQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < gQ {
		goto ai
	}
	ao = Fn26872(m, 0, 8532953, l2)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	gW = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < gW {
		goto aj
	}
	switch l1 {
	case 0:
		cG = 8549031
		goto C
	case 1:
		goto ak
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	u = b + 412
	*(*int32)(unsafe.Add(a, uint32(e))) = 24309316
	aq = int32(*(*int16)(unsafe.Add(a, uint32(u)+4)))
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(aq)
	if aq&2 != 0 {
		goto al
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g2
	if aq < 0 {
		goto am
	}
an:
	g4 = 1
	*(*uint16)(unsafe.Add(a, uint32(u)+4)) = uint16(g4)
	*(*int64)(unsafe.Add(a, uint32(u)+12)) = 0
g:
	if ao == 0 {
		goto D
	}
	Fn26834(m, ao)
	a = m.M
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
D:
	ik = Fn26714(m, b+412)
	a = m.M
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	m.G0 = b + 480
	im = *(*int32)(unsafe.Add(a, uint32(g)+168))
	dk = int32(*(*int16)(unsafe.Add(a, uint32(g)+164)))
	if dk < 0 {
		goto ao
	}
	dl = dk >> 5
ap:
	if dl == 0 {
		goto aq
	}
ar:
	gB = 0
	*(*int64)(unsafe.Add(a, uint32(g)+136)) = gB
	it = 2
	*(*uint16)(unsafe.Add(a, uint32(g)+76)) = uint16(it)
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = dn
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = 23929752
	*(*int64)(unsafe.Add(a, uint32(g)+144)) = gB
	*(*int64)(unsafe.Add(a, uint32(g)+152)) = -1
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = 24309316
	c = g + 60
	iu = m.G0
	k = iu - 16
	m.G0 = k
	iv = *(*int32)(unsafe.Add(a, uint32(l2)))
	if dn < iv {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g + 160
	j = g + 72
E:
	iw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	do = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ix = *(*int32)(unsafe.Add(a, uint32(do)+8))
	dp = int32(*(*int16)(unsafe.Add(a, uint32(do)+4)))
	if dp < 0 {
		goto as
	}
	dq = dp >> 5
at:
	if dq <= iw {
		goto h
	}
	Fn24314(m, c, l2)
	a = m.M
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	iz = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < iz {
		goto h
	}
	iA = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < iA {
		goto d
	}
	dr = *(*int32)(unsafe.Add(a, uint32(c)+80))
	switch dr {
	case 0, 3:
		fv = dr
		goto au
	default:
	}
	d = g + 72
	ds = *(*int32)(unsafe.Add(a, uint32(c)+76))
	iB = m.G0
	f = iB - 112
	m.G0 = f
	if ds != 10 {
		h = ds
		goto c
	}
	bc = 0
	iC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dt = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if dt < bc {
		goto av
	}
	aE = dt >> 5
aw:
	L = 1
	du = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if du&L != 0 {
		O = 255
		goto k
	}
	iD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bd = base.I32_extend16_s(du)
	if bd < 0 {
		goto ax
	}
	aF = bd >> 5
ay:
	if bc < aF {
		goto az
	}
	be = aF
aA:
	dv = aF - be
	if aE < dv {
		goto aB
	}
	dw = dv
aC:
	dx = 0
	if dx <= aE {
		goto aD
	}
	N = dx
aE:
	iE = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dy = 23929760
	iF = base.B2i32(N < L)
	bf = base.B2i32(L < N) - iF
	if N < L {
		goto aF
	}
	bg = L
aG:
	if bg <= 0 {
		O = bf
		goto k
	}
	if bd&2 != 0 {
		goto aH
	}
	dz = iE
aI:
	dA = be<<1 + dz
	if dA == dy {
		O = bf
		goto k
	}
	bh = dA
	dB = bg + 1
	bi = dy
aJ:
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(bh))))
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(bi))))
	if dC == dD {
		goto aK
	}
	O = int32(uint32(dC-dD)>>15) | 1
k:
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = 23929760
	if base.I32_extend8_s(O) == 0 {
		goto aL
	}
	bj = 0
	iG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dH = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if dH < bj {
		goto aM
	}
	aG = dH >> 5
aN:
	P = 1
	dI = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if dI&P != 0 {
		R = 255
		goto l
	}
	iH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bk = base.I32_extend16_s(dI)
	if bk < 0 {
		goto aO
	}
	aH = bk >> 5
aP:
	if bj < aH {
		goto aQ
	}
	bl = aH
aR:
	dJ = aH - bl
	if aG < dJ {
		goto aS
	}
	dK = dJ
aT:
	dL = 0
	if dL <= aG {
		goto aU
	}
	Q = dL
aV:
	iI = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dM = 23929764
	iJ = base.B2i32(Q < P)
	bm = base.B2i32(P < Q) - iJ
	if Q < P {
		goto aW
	}
	bn = P
aX:
	if bn <= 0 {
		R = bm
		goto l
	}
	if bk&2 != 0 {
		goto aY
	}
	dN = iI
aZ:
	dO = bl<<1 + dN
	if dO == dM {
		R = bm
		goto l
	}
	bo = dO
	dP = bn + 1
	bp = dM
a0:
	dQ = int32(*(*uint16)(unsafe.Add(a, uint32(bo))))
	dR = int32(*(*uint16)(unsafe.Add(a, uint32(bp))))
	if dQ == dR {
		goto a1
	}
	R = int32(uint32(dQ-dR)>>15) | 1
l:
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = 23929764
	if base.I32_extend8_s(R) == 0 {
		goto a2
	}
	bq = 0
	iK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dV = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if dV < bq {
		goto a3
	}
	aI = dV >> 5
a4:
	S = 1
	dW = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if dW&S != 0 {
		U = 255
		goto m
	}
	iL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	br = base.I32_extend16_s(dW)
	if br < 0 {
		goto a5
	}
	aJ = br >> 5
a6:
	if bq < aJ {
		goto a7
	}
	bs = aJ
a8:
	dX = aJ - bs
	if aI < dX {
		goto a9
	}
	dY = dX
ba:
	dZ = 0
	if dZ <= aI {
		goto bb
	}
	T = dZ
bc:
	iM = *(*int32)(unsafe.Add(a, uint32(d)+16))
	d0 = 23929768
	iN = base.B2i32(T < S)
	bt = base.B2i32(S < T) - iN
	if T < S {
		goto bd
	}
	bu = S
be:
	if bu <= 0 {
		U = bt
		goto m
	}
	if br&2 != 0 {
		goto bf
	}
	d1 = iM
bg:
	d2 = bs<<1 + d1
	if d2 == d0 {
		U = bt
		goto m
	}
	bv = d2
	d3 = bu + 1
	bw = d0
bh:
	d4 = int32(*(*uint16)(unsafe.Add(a, uint32(bv))))
	d5 = int32(*(*uint16)(unsafe.Add(a, uint32(bw))))
	if d4 == d5 {
		goto bi
	}
	U = int32(uint32(d4-d5)>>15) | 1
m:
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = 23929768
	if base.I32_extend8_s(U) == 0 {
		goto bj
	}
	bx = 0
	iO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	d9 = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if d9 < bx {
		goto bk
	}
	aK = d9 >> 5
bl:
	V = 1
	ea = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if ea&V != 0 {
		X = 255
		goto n
	}
	iP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	by = base.I32_extend16_s(ea)
	if by < 0 {
		goto bm
	}
	aL = by >> 5
bn:
	if bx < aL {
		goto bo
	}
	bz = aL
bp:
	eb = aL - bz
	if aK < eb {
		goto bq
	}
	ec = eb
br:
	ed = 0
	if ed <= aK {
		goto bs
	}
	W = ed
bt:
	iQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ee = 23929772
	iR = base.B2i32(W < V)
	bA = base.B2i32(V < W) - iR
	if W < V {
		goto bu
	}
	bB = V
bv:
	if bB <= 0 {
		X = bA
		goto n
	}
	if by&2 != 0 {
		goto bw
	}
	ef = iQ
bx:
	eg = bz<<1 + ef
	if eg == ee {
		X = bA
		goto n
	}
	bC = eg
	eh = bB + 1
	bD = ee
by:
	ei = int32(*(*uint16)(unsafe.Add(a, uint32(bC))))
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(bD))))
	if ei == ej {
		goto bz
	}
	X = int32(uint32(ei-ej)>>15) | 1
n:
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = 23929772
	if base.I32_extend8_s(X) == 0 {
		goto bA
	}
	bE = 0
	iS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	en = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if en < bE {
		goto bB
	}
	aM = en >> 5
bC:
	Y = 1
	eo = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if eo&Y != 0 {
		aa = 255
		goto o
	}
	iT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bF = base.I32_extend16_s(eo)
	if bF < 0 {
		goto bD
	}
	aN = bF >> 5
bE:
	if bE < aN {
		goto bF
	}
	bG = aN
bG:
	ep = aN - bG
	if aM < ep {
		goto bH
	}
	eq = ep
bI:
	er = 0
	if er <= aM {
		goto bJ
	}
	Z = er
bK:
	iU = *(*int32)(unsafe.Add(a, uint32(d)+16))
	es = 23929776
	iV = base.B2i32(Z < Y)
	bH = base.B2i32(Y < Z) - iV
	if Z < Y {
		goto bL
	}
	bI = Y
bM:
	if bI <= 0 {
		aa = bH
		goto o
	}
	if bF&2 != 0 {
		goto bN
	}
	et = iU
bO:
	eu = bG<<1 + et
	if eu == es {
		aa = bH
		goto o
	}
	bJ = eu
	ev = bI + 1
	bK = es
bP:
	ew = int32(*(*uint16)(unsafe.Add(a, uint32(bJ))))
	ex = int32(*(*uint16)(unsafe.Add(a, uint32(bK))))
	if ew == ex {
		goto bQ
	}
	aa = int32(uint32(ew-ex)>>15) | 1
o:
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = 23929776
	if base.I32_extend8_s(aa) == 0 {
		goto bR
	}
	bL = 0
	iW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eB = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if eB < bL {
		goto bS
	}
	aO = eB >> 5
bT:
	ab = 1
	eC = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if eC&ab != 0 {
		ad = 255
		goto p
	}
	iX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bM = base.I32_extend16_s(eC)
	if bM < 0 {
		goto bU
	}
	aP = bM >> 5
bV:
	if bL < aP {
		goto bW
	}
	bN = aP
bX:
	eD = aP - bN
	if aO < eD {
		goto bY
	}
	eE = eD
bZ:
	eF = 0
	if eF <= aO {
		goto b0
	}
	ac = eF
b1:
	iY = *(*int32)(unsafe.Add(a, uint32(d)+16))
	eG = 23929780
	iZ = base.B2i32(ac < ab)
	bO = base.B2i32(ab < ac) - iZ
	if ac < ab {
		goto b2
	}
	bP = ab
b3:
	if bP <= 0 {
		ad = bO
		goto p
	}
	if bM&2 != 0 {
		goto b4
	}
	eH = iY
b5:
	eI = bN<<1 + eH
	if eI == eG {
		ad = bO
		goto p
	}
	bQ = eI
	eJ = bP + 1
	bR = eG
b6:
	eK = int32(*(*uint16)(unsafe.Add(a, uint32(bQ))))
	eL = int32(*(*uint16)(unsafe.Add(a, uint32(bR))))
	if eK == eL {
		goto b7
	}
	ad = int32(uint32(eK-eL)>>15) | 1
p:
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = 23929780
	if base.I32_extend8_s(ad) == 0 {
		goto b8
	}
	bS = 0
	i0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eP = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if eP < bS {
		goto b9
	}
	aQ = eP >> 5
ca:
	ae = 1
	eQ = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if eQ&ae != 0 {
		ag = 255
		goto q
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bT = base.I32_extend16_s(eQ)
	if bT < 0 {
		goto cb
	}
	aR = bT >> 5
cc:
	if bS < aR {
		goto cd
	}
	bU = aR
ce:
	eR = aR - bU
	if aQ < eR {
		goto cf
	}
	eS = eR
cg:
	eT = 0
	if eT <= aQ {
		goto ch
	}
	af = eT
ci:
	i2 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	eU = 23929784
	i3 = base.B2i32(af < ae)
	bV = base.B2i32(ae < af) - i3
	if af < ae {
		goto cj
	}
	bW = ae
ck:
	if bW <= 0 {
		ag = bV
		goto q
	}
	if bT&2 != 0 {
		goto cl
	}
	eV = i2
cm:
	eW = bU<<1 + eV
	if eW == eU {
		ag = bV
		goto q
	}
	bX = eW
	eX = bW + 1
	bY = eU
cn:
	eY = int32(*(*uint16)(unsafe.Add(a, uint32(bX))))
	eZ = int32(*(*uint16)(unsafe.Add(a, uint32(bY))))
	if eY == eZ {
		goto co
	}
	ag = int32(uint32(eY-eZ)>>15) | 1
q:
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = 23929784
	if base.I32_extend8_s(ag) == 0 {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = 23929788
	e3 = 0
	i4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e4 = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if e4 < e3 {
		goto cq
	}
	e5 = e4 >> 5
cr:
	i5 = *(*int32)(unsafe.Add(a, uint32(f+108)))
	i6 = Fn26728(m, d, e3, e5, i5, 0, 2)
	a = m.M
	i7 = *(*int32)(unsafe.Add(a, uint32(f)+108))
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = i7
	if i6 == 0 {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(f)+104)) = 23929794
	e6 = 0
	i8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e7 = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if e7 < e6 {
		goto ct
	}
	e8 = e7 >> 5
cu:
	i9 = *(*int32)(unsafe.Add(a, uint32(f+104)))
	ja = Fn26728(m, d, e6, e8, i9, 0, 3)
	a = m.M
	jb = *(*int32)(unsafe.Add(a, uint32(f)+104))
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = jb
	if ja == 0 {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(f)+100)) = 23929802
	e9 = 0
	jc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fa = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if fa < e9 {
		goto cw
	}
	fb = fa >> 5
cx:
	jd = *(*int32)(unsafe.Add(a, uint32(f+100)))
	je = Fn26728(m, d, e9, fb, jd, 0, 2)
	a = m.M
	jf = *(*int32)(unsafe.Add(a, uint32(f)+100))
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = jf
	if je == 0 {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(f)+96)) = 23929808
	fc = 0
	jg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fd = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if fd < fc {
		goto cz
	}
	fe = fd >> 5
cA:
	jh = *(*int32)(unsafe.Add(a, uint32(f+96)))
	ji = Fn26728(m, d, fc, fe, jh, 0, 6)
	a = m.M
	jj = *(*int32)(unsafe.Add(a, uint32(f)+96))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = jj
	if ji == 0 {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(f)+92)) = 23929822
	ff = 0
	jk = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fg = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if fg < ff {
		goto cC
	}
	fh = fg >> 5
cD:
	jl = *(*int32)(unsafe.Add(a, uint32(f+92)))
	jm = Fn26728(m, d, ff, fh, jl, 0, 3)
	a = m.M
	jn = *(*int32)(unsafe.Add(a, uint32(f)+92))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = jn
	if jm == 0 {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = 23929830
	fi = 0
	jo = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fj = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if fj < fi {
		goto cF
	}
	fk = fj >> 5
cG:
	jp = *(*int32)(unsafe.Add(a, uint32(f+88)))
	jq = Fn26728(m, d, fi, fk, jp, 0, 3)
	a = m.M
	jr = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = jr
	if jq == 0 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(f)+84)) = 23929838
	fl = 0
	js = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fm = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if fm < fl {
		goto cI
	}
	fn = fm >> 5
cJ:
	jt = *(*int32)(unsafe.Add(a, uint32(f+84)))
	ju = Fn26728(m, d, fl, fn, jt, 0, 2)
	a = m.M
	jv = *(*int32)(unsafe.Add(a, uint32(f)+84))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = jv
	if ju == 0 {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = 23929856
	fo = 0
	jw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fp = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if fp < fo {
		goto cL
	}
	fq = fp >> 5
cM:
	jx = *(*int32)(unsafe.Add(a, uint32(f+80)))
	jy = Fn26728(m, d, fo, fq, jx, 0, 7)
	a = m.M
	jz = *(*int32)(unsafe.Add(a, uint32(f)+80))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = jz
	if jy == 0 {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = 23929872
	fr = 0
	jA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fs = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if fs < fr {
		goto cO
	}
	ft = fs >> 5
cP:
	jB = *(*int32)(unsafe.Add(a, uint32(f+76)))
	jC = Fn26728(m, d, fr, ft, jB, 0, 7)
	a = m.M
	jD = *(*int32)(unsafe.Add(a, uint32(f)+76))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = jD
	if jC != 0 {
		goto cQ
	}
	fu = 29
cR:
	h = fu
c:
	m.G0 = f + 112
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = h
	jE = *(*int32)(unsafe.Add(a, uint32(c)+80))
	fv = jE
au:
	switch fv {
	case 0, 3:
		goto cS
	case 1:
		goto cT
	case 2:
		goto cU
	default:
	case 5:
		goto cV
	case 6:
		goto cW
	case 8, 13, 15, 16, 17, 19:
		goto cX
	case 10:
		goto cY
	case 11, 12:
		goto cZ
	case 14:
		goto c0
	case 20:
		goto c1
	case 21, 22, 23, 24, 25, 26, 27:
		goto c2
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 65792
d:
	jL = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < jL {
		goto h
	}
	fB = *(*int32)(unsafe.Add(a, uint32(c)+76))
	switch fB - 1 {
	case 0:
		goto c3
	case 1:
		goto c4
	default:
	case 9:
		goto c5
	case 10:
		goto c6
	case 11:
		goto c7
	case 12:
		goto c8
	case 13:
		goto c9
	case 14, 15, 18:
		goto F
	case 16:
		goto da
	case 20, 21, 22, 23, 24, 25, 26:
		goto db
	case 27:
		goto dc
	case 28:
		goto dd
	}
	jM = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = jM
	goto E
ai:
	s = b + 412
	*(*int32)(unsafe.Add(a, uint32(e))) = 24309316
	an = int32(*(*int16)(unsafe.Add(a, uint32(s)+4)))
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(an)
	if an&2 != 0 {
		goto de
	}
	gR = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = gS
	if an < 0 {
		goto df
	}
dg:
	gU = 1
	*(*uint16)(unsafe.Add(a, uint32(s)+4)) = uint16(gU)
	*(*int64)(unsafe.Add(a, uint32(s)+12)) = 0
t:
	goto D
de:
	if e == s {
		goto t
	}
	cD = an >> 5 << 1
	if cD == 0 {
		goto t
	}
	base.MemoryCopy(m, g+166, b+418, cD)
	goto t
df:
	gT = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = gT
	goto dg
aj:
	t = b + 412
	*(*int32)(unsafe.Add(a, uint32(e))) = 24309316
	ap = int32(*(*int16)(unsafe.Add(a, uint32(t)+4)))
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(ap)
	if ap&2 != 0 {
		goto dh
	}
	gX = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = gX
	gY = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = gY
	if ap < 0 {
		goto di
	}
dj:
	g0 = 1
	*(*uint16)(unsafe.Add(a, uint32(t)+4)) = uint16(g0)
	*(*int64)(unsafe.Add(a, uint32(t)+12)) = 0
u:
	goto g
dh:
	if e == t {
		goto u
	}
	cE = ap >> 5 << 1
	if cE == 0 {
		goto u
	}
	base.MemoryCopy(m, g+166, b+418, cE)
	goto u
di:
	gZ = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = gZ
	goto dj
C:
	ar = Fn26859(m, ao, cG, 0, l2)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < g6 {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = 0
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	switch hb {
	case 0:
		a5 = 9357320
		goto v
	case 1:
		goto dl
	case 2:
		goto dm
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	cG = 8532988
	goto C
al:
	if e == u {
		goto g
	}
	cF = aq >> 5 << 1
	if cF == 0 {
		goto g
	}
	base.MemoryCopy(m, g+166, b+418, cF)
	goto g
am:
	g3 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g3
	goto an
r:
	if ar == 0 {
		goto g
	}
	Fn26834(m, ar)
	a = m.M
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	goto g
dk:
	v = b + 412
	*(*int32)(unsafe.Add(a, uint32(e))) = 24309316
	as = int32(*(*int16)(unsafe.Add(a, uint32(v)+4)))
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(as)
	if as&2 != 0 {
		goto dn
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g8
	if as < 0 {
		goto do
	}
dp:
	ha = 1
	*(*uint16)(unsafe.Add(a, uint32(v)+4)) = uint16(ha)
	*(*int64)(unsafe.Add(a, uint32(v)+12)) = 0
w:
	goto r
dn:
	if e == v {
		goto w
	}
	cH = as >> 5 << 1
	if cH == 0 {
		goto w
	}
	base.MemoryCopy(m, g+166, b+418, cH)
	goto w
do:
	g9 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g9
	goto dp
G:
	cY = b + 144
	hy = *(*int32)(unsafe.Add(a, uint32(b)+408))
	J = hy + 1
	if J <= 0 {
		goto H
	}
	if J&1 != 0 {
		goto dq
	}
	c0 = aw
	c1 = cY
	c2 = J
dr:
	if J == 1 {
		goto H
	}
	ay = c0
	az = c1
	c3 = c2 + 2
ds:
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(ay))))
	if uint32(aA) <= 127 {
		goto dt
	}
du:
	c4 = 0
dv:
	*(*uint8)(unsafe.Add(a, uint32(az))) = uint8(c4)
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(ay+2))))
	if uint32(aB) <= 127 {
		goto dw
	}
dx:
	c5 = 0
dy:
	*(*uint8)(unsafe.Add(a, uint32(az+1))) = uint8(c5)
	a9 = 2
	c6 = c3 - a9
	if a9 < c6 {
		ay = ay + 4
		az = az + a9
		c3 = c6
		goto ds
	}
H:
	ba = Fn26859(m, ao, 8547345, 0, l2)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	hD = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < hD {
		goto dz
	}
	K = Fn26859(m, ba, b+144, 0, l2)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < hJ {
		goto dA
	}
	if K == 0 {
		goto dB
	}
	hO = *(*int32)(unsafe.Add(a, uint32(K)+108))
	bb = hO
dC:
	hP = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(hP)
	*(*int32)(unsafe.Add(a, uint32(e))) = 24309316
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c9
	if bb <= c9 {
		goto I
	}
	da = bb
dD:
	hQ = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+80)) = uint16(hQ)
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 24309316
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	db = Fn26844(m, K, b+12, b+140, l2)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = db
	hS = *(*int32)(unsafe.Add(a, uint32(l2)))
	if hS <= 0 {
		goto dE
	}
	Fn26696(m, b+76)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
dF:
	hX = *(*int32)(unsafe.Add(a, uint32(b)+140))
	dc = Fn26705(m, b+12, hX, -1)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	dd = 0
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	de = int32(*(*int16)(unsafe.Add(a, uint32(b)+16)))
	if de < dd {
		goto dG
	}
	df = de >> 5
dH:
	h0 = Fn26753(m, e, dc, dd, df)
	a = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	h2 = 58
	*(*uint16)(unsafe.Add(a, uint32(b)+476)) = uint16(h2)
	h3 = Fn26695(m, e, b+476, 0, 1)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	dg = 0
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	dh = int32(*(*int16)(unsafe.Add(a, uint32(b)+80)))
	if dh < dg {
		goto dI
	}
	di = dh >> 5
dJ:
	h6 = Fn26753(m, e, b+76, dg, di)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	h8 = 59
	*(*uint16)(unsafe.Add(a, uint32(b)+476)) = uint16(h8)
	h9 = Fn26695(m, e, b+476, 0, 1)
	a = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	ib = Fn26714(m, dc)
	a = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	id = Fn26714(m, b+76)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	dj = da - 1
	if dj != 0 {
		da = dj
		goto dD
	}
I:
	if K == 0 {
		goto J
	}
	Fn26834(m, K)
	a = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
J:
	if ba == 0 {
		goto r
	}
	Fn26834(m, ba)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	goto r
K:
	cO = Fn26861(m, ar, cN, b+408, l2)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	if cO != 0 {
		aw = cO
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	at = b + 400
	he = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	switch he {
	case 0:
		a7 = 9357320
		goto x
	case 1:
		goto dK
	case 2:
		goto dL
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	cN = a5
	goto K
dl:
	a5 = l0 + 19
	goto v
dm:
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	if cJ != 0 {
		a5 = cJ
		goto v
	}
	cK = 9357320
	cL = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	if cL != 0 {
		goto dM
	}
	a4 = cK
dN:
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if hc == 64 {
		goto dO
	}
	cM = a4
dP:
	cN = cM
	goto K
dM:
	a4 = cL
	goto dN
dO:
	cM = cK
	goto dP
L:
	*(*int32)(unsafe.Add(a, uint32(at))) = au
	if au == 0 {
		goto dQ
	}
	hg = Fn28022(m, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = hg
dR:
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 40
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b + 153
	*(*uint16)(unsafe.Add(a, uint32(b)+152)) = uint16(cU)
	gA = *(*int64)(unsafe.Add(a, uint32(at)))
	hh = Fn25464(m, b+144, base.I32_wrap_i64(gA), base.I32_wrap_i64(int64(uint64(gA)>>32)), b+12)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
dS:
	hj = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn26505(m, b+76, hj, b+12)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if cV != 0 {
		goto dT
	}
dU:
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	if hm != 0 {
		goto dV
	}
dW:
	if cV == 0 {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = 0
	hp = *(*int32)(unsafe.Add(a, uint32(b)+144))
	cW = Fn26861(m, ar, hp, b+408, b+12)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	if cW == 0 {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	a8 = cW
dZ:
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	if hr != 0 {
		goto d0
	}
d1:
	if a8 != 0 {
		aw = a8
		goto G
	}
	w = b + 412
	*(*int32)(unsafe.Add(a, uint32(e))) = 24309316
	av = int32(*(*int16)(unsafe.Add(a, uint32(w)+4)))
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(av)
	if av&2 != 0 {
		goto d2
	}
	hu = *(*int32)(unsafe.Add(a, uint32(w)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = hv
	if av < 0 {
		goto d3
	}
d4:
	hx = 1
	*(*uint16)(unsafe.Add(a, uint32(w)+4)) = uint16(hx)
	*(*int64)(unsafe.Add(a, uint32(w)+12)) = 0
y:
	goto r
x:
	au = a7
	goto L
dK:
	a7 = l0 + 19
	goto x
dL:
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+8))
	if cQ != 0 {
		a7 = cQ
		goto x
	}
	cR = 9357320
	cS = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	if cS != 0 {
		goto d5
	}
	a6 = cR
d6:
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if hf == 64 {
		goto d7
	}
	cT = a6
d8:
	au = cT
	goto L
d5:
	a6 = cS
	goto d6
d7:
	cT = cR
	goto d8
dQ:
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = 0
	goto dR
dT:
	Fn25459(m, b+144, b+76)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	goto dU
dV:
	hn = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn25474(m, hn)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	goto dW
dY:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	goto dS
dX:
	a8 = 0
	goto dZ
d0:
	hs = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn25474(m, hs)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	goto d1
d2:
	if e == w {
		goto y
	}
	cX = av >> 5 << 1
	if cX == 0 {
		goto y
	}
	base.MemoryCopy(m, g+166, b+418, cX)
	goto y
d3:
	hw = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = hw
	goto d4
dq:
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(aw))))
	if uint32(ax) <= 127 {
		goto d9
	}
ea:
	cZ = 0
eb:
	*(*uint8)(unsafe.Add(a, uint32(cY))) = uint8(cZ)
	c0 = aw + 2
	c1 = b + 145
	c2 = J - 1
	goto dr
d9:
	hz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ax)>>3)&8188)+uint32(_consts[111])))
	if int32(uint32(hz)>>(uint(ax)%32))&1 != 0 {
		cZ = ax
		goto eb
	}
	goto ea
dt:
	hA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aA)>>3)&8188)+uint32(_consts[111])))
	if int32(uint32(hA)>>(uint(aA)%32))&1 != 0 {
		c4 = aA
		goto dv
	}
	goto du
dw:
	hB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aB)>>3)&8188)+uint32(_consts[111])))
	if int32(uint32(hB)>>(uint(aB)%32))&1 != 0 {
		c5 = aB
		goto dy
	}
	goto dx
dz:
	x = b + 412
	*(*int32)(unsafe.Add(a, uint32(e))) = 24309316
	aC = int32(*(*int16)(unsafe.Add(a, uint32(x)+4)))
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(aC)
	if aC&2 != 0 {
		goto ec
	}
	hE = *(*int32)(unsafe.Add(a, uint32(x)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = hE
	hF = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = hF
	if aC < 0 {
		goto ed
	}
ee:
	hH = 1
	*(*uint16)(unsafe.Add(a, uint32(x)+4)) = uint16(hH)
	*(*int64)(unsafe.Add(a, uint32(x)+12)) = 0
z:
	goto J
ec:
	if e == x {
		goto z
	}
	c7 = aC >> 5 << 1
	if c7 == 0 {
		goto z
	}
	base.MemoryCopy(m, g+166, b+418, c7)
	goto z
ed:
	hG = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = hG
	goto ee
dA:
	y = b + 412
	*(*int32)(unsafe.Add(a, uint32(e))) = 24309316
	aD = int32(*(*int16)(unsafe.Add(a, uint32(y)+4)))
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(aD)
	if aD&2 != 0 {
		goto ef
	}
	hK = *(*int32)(unsafe.Add(a, uint32(y)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = hK
	hL = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = hL
	if aD < 0 {
		goto eg
	}
eh:
	hN = 1
	*(*uint16)(unsafe.Add(a, uint32(y)+4)) = uint16(hN)
	*(*int64)(unsafe.Add(a, uint32(y)+12)) = 0
A:
	goto I
ef:
	if e == y {
		goto A
	}
	c8 = aD >> 5 << 1
	if c8 == 0 {
		goto A
	}
	base.MemoryCopy(m, g+166, b+418, c8)
	goto A
eg:
	hM = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = hM
	goto eh
dB:
	bb = 0
	goto dC
dE:
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = db
	hT = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn26706(m, b+76, 1, b+476, hT)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	hV = *(*int32)(unsafe.Add(a, uint32(b)+476))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hV
	goto dF
dG:
	df = hZ
	goto dH
dI:
	di = h5
	goto dJ
ei:
	lS = Fn26714(m, g+160)
	a = m.M
	lT = m.ExcPending
	if lT != 0 {
		goto a
	}
	goto ah
ao:
	dl = im
	goto ap
aq:
	in = *(*int32)(unsafe.Add(a, uint32(l2)))
	if in == 7 {
		goto ei
	}
	dm = Fn23722(m, g+60, 23929664)
	a = m.M
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	ip = Fn26722(m, g+160, dm)
	a = m.M
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	ir = Fn26714(m, dm)
	a = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto ar
h:
	m.G0 = k + 16
	Fn24163(m, g+4, l0, l2)
	a = m.M
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
	Fn24164(m, g+56, g+4, l2)
	a = m.M
	lJ = m.ExcPending
	if lJ != 0 {
		goto a
	}
	lK = *(*int32)(unsafe.Add(a, uint32(g)+56))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = lK
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = 0
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	if lL != 0 {
		goto ej
	}
M:
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = 23929752
	lO = Fn26714(m, g+72)
	a = m.M
	lP = m.ExcPending
	if lP != 0 {
		goto a
	}
	lQ = Fn26714(m, g+160)
	a = m.M
	lR = m.ExcPending
	if lR != 0 {
		goto a
	}
	I = l
	goto j
f:
	lH = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = lH
	goto h
ek:
	*(*int32)(unsafe.Add(a, uint32(l2))) = H
	goto f
as:
	dq = ix
	goto at
av:
	aE = iC
	goto aw
ax:
	aF = iD
	goto ay
az:
	be = bc
	goto aA
aB:
	dw = aE
	goto aC
aD:
	N = dw
	goto aE
aF:
	bg = N
	goto aG
aH:
	dz = g + 78
	goto aI
aK:
	dE = 2
	dF = 1
	dG = dB - dF
	if dF < dG {
		bh = bh + dE
		dB = dG
		bi = bi + dE
		goto aJ
	}
	O = bf
	goto k
aL:
	h = 21
	goto c
aM:
	aG = iG
	goto aN
aO:
	aH = iH
	goto aP
aQ:
	bl = bj
	goto aR
aS:
	dK = aG
	goto aT
aU:
	Q = dK
	goto aV
aW:
	bn = Q
	goto aX
aY:
	dN = g + 78
	goto aZ
a1:
	dS = 2
	dT = 1
	dU = dP - dT
	if dT < dU {
		bo = bo + dS
		dP = dU
		bp = bp + dS
		goto a0
	}
	R = bm
	goto l
a2:
	h = 22
	goto c
a3:
	aI = iK
	goto a4
a5:
	aJ = iL
	goto a6
a7:
	bs = bq
	goto a8
a9:
	dY = aI
	goto ba
bb:
	T = dY
	goto bc
bd:
	bu = T
	goto be
bf:
	d1 = g + 78
	goto bg
bi:
	d6 = 2
	d7 = 1
	d8 = d3 - d7
	if d7 < d8 {
		bv = bv + d6
		d3 = d8
		bw = bw + d6
		goto bh
	}
	U = bt
	goto m
bj:
	h = 23
	goto c
bk:
	aK = iO
	goto bl
bm:
	aL = iP
	goto bn
bo:
	bz = bx
	goto bp
bq:
	ec = aK
	goto br
bs:
	W = ec
	goto bt
bu:
	bB = W
	goto bv
bw:
	ef = g + 78
	goto bx
bz:
	ek = 2
	el = 1
	em = eh - el
	if el < em {
		bC = bC + ek
		eh = em
		bD = bD + ek
		goto by
	}
	X = bA
	goto n
bA:
	h = 25
	goto c
bB:
	aM = iS
	goto bC
bD:
	aN = iT
	goto bE
bF:
	bG = bE
	goto bG
bH:
	eq = aM
	goto bI
bJ:
	Z = eq
	goto bK
bL:
	bI = Z
	goto bM
bN:
	et = g + 78
	goto bO
bQ:
	ey = 2
	ez = 1
	eA = ev - ez
	if ez < eA {
		bJ = bJ + ey
		ev = eA
		bK = bK + ey
		goto bP
	}
	aa = bH
	goto o
bR:
	h = 26
	goto c
bS:
	aO = iW
	goto bT
bU:
	aP = iX
	goto bV
bW:
	bN = bL
	goto bX
bY:
	eE = aO
	goto bZ
b0:
	ac = eE
	goto b1
b2:
	bP = ac
	goto b3
b4:
	eH = g + 78
	goto b5
b7:
	eM = 2
	eN = 1
	eO = eJ - eN
	if eN < eO {
		bQ = bQ + eM
		eJ = eO
		bR = bR + eM
		goto b6
	}
	ad = bO
	goto p
b8:
	h = 27
	goto c
b9:
	aQ = i0
	goto ca
cb:
	aR = i1
	goto cc
cd:
	bU = bS
	goto ce
cf:
	eS = aQ
	goto cg
ch:
	af = eS
	goto ci
cj:
	bW = af
	goto ck
cl:
	eV = g + 78
	goto cm
co:
	e0 = 2
	e1 = 1
	e2 = eX - e1
	if e1 < e2 {
		bX = bX + e0
		eX = e2
		bY = bY + e0
		goto cn
	}
	ag = bV
	goto q
cp:
	h = 24
	goto c
cq:
	e5 = i4
	goto cr
cs:
	h = 20
	goto c
ct:
	e8 = i8
	goto cu
cv:
	h = 11
	goto c
cw:
	fb = jc
	goto cx
cy:
	h = 15
	goto c
cz:
	fe = jg
	goto cA
cB:
	h = 19
	goto c
cC:
	fh = jk
	goto cD
cE:
	h = 14
	goto c
cF:
	fk = jo
	goto cG
cH:
	h = 13
	goto c
cI:
	fn = js
	goto cJ
cK:
	h = 12
	goto c
cL:
	fq = jw
	goto cM
cN:
	h = 28
	goto c
cO:
	ft = jA
	goto cP
cQ:
	fu = 10
	goto cR
cW:
	jK = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if jK&-2 == 28 {
		goto d
	}
	goto e
cT:
	fA = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if 30 < uint32(fA) {
		goto e
	}
	if int32(1)<<(uint(fA)%32)&1075566924 == 0 {
		goto e
	}
	goto d
cU:
	jJ = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if jJ != 1 {
		goto e
	}
	goto d
cZ:
	jI = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if 7 <= uint32(jI-21) {
		goto e
	}
	goto d
cX:
	jH = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if jH != 1 {
		goto e
	}
	goto d
c0:
	fz = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if 19 < uint32(fz) {
		goto e
	}
	if int32(1)<<(uint(fz)%32)&557058 == 0 {
		goto e
	}
	goto d
c1:
	jG = *(*int32)(unsafe.Add(a, uint32(c)+76))
	switch jG - 1 {
	case 0, 13:
		goto d
	default:
		goto e
	}
cV:
	fy = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if uint32(fy-21) < 7 {
		goto d
	}
	if fy != 6 {
		goto e
	}
	goto d
cY:
	jF = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if jF != 5 {
		goto e
	}
	goto d
c2:
	fx = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if 20 < uint32(fx) {
		goto e
	}
	if int32(1)<<(uint(fx)%32)&1826816 == 0 {
		goto e
	}
	goto d
cS:
	fw = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if fw == 10 {
		goto d
	}
	if fw != 30 {
		goto e
	}
	goto d
i:
	goto ek
b:
	lF = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = lF
	lG = *(*int32)(unsafe.Add(a, uint32(l2)))
	if lG <= 0 {
		goto E
	}
	goto h
N:
	G = Fn25472(m, 16)
	a = m.M
	lD = m.ExcPending
	if lD != 0 {
		goto a
	}
	if G == 0 {
		H = f8
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(G)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = 23929720
	*(*int32)(unsafe.Add(a, uint32(i)+72)) = G
	cB = G
el:
	gz = *(*int32)(unsafe.Add(a, uint32(cB)+8))
	if gz != 0 {
		cB = gz
		goto el
	}
	r = Fn25472(m, 36)
	a = m.M
	lE = m.ExcPending
	if lE != 0 {
		goto a
	}
	if r != 0 {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
en:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = r
	*(*int32)(unsafe.Add(a, uint32(cB)+4)) = r
	goto b
dc:
	Fn24314(m, c, l2)
	a = m.M
	ls = m.ExcPending
	if ls != 0 {
		goto a
	}
	lt = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < lt {
		goto f
	}
eo:
	lu = *(*int32)(unsafe.Add(a, uint32(c)+76))
	switch lu - 3 {
	case 0, 3, 27:
		goto b
	default:
	case 6:
		goto ep
	}
	lx = *(*int32)(unsafe.Add(a, uint32(c)+88))
	gw = 0
	ly = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gx = int32(*(*int16)(unsafe.Add(a, uint32(c)+16)))
	if gx < gw {
		goto eq
	}
	gy = gx >> 5
er:
	lz = Fn26753(m, lx+76, j, gw, gy)
	a = m.M
	lA = m.ExcPending
	if lA != 0 {
		goto a
	}
es:
	Fn24314(m, c, l2)
	a = m.M
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	lC = *(*int32)(unsafe.Add(a, uint32(l2)))
	if lC <= 0 {
		goto eo
	}
	goto f
O:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 0
	goto b
et:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	*(*int32)(unsafe.Add(a, uint32(bZ)+28)) = 0
	goto O
eu:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = i
	goto N
dd:
	Fn24314(m, c, l2)
	a = m.M
	lh = m.ExcPending
	if lh != 0 {
		goto a
	}
	li = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < li {
		goto f
	}
ev:
	lj = *(*int32)(unsafe.Add(a, uint32(c)+76))
	switch lj - 3 {
	case 0, 3, 27:
		goto b
	default:
	case 6:
		goto ew
	}
	lm = *(*int32)(unsafe.Add(a, uint32(c)+88))
	gt = 0
	ln = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gu = int32(*(*int16)(unsafe.Add(a, uint32(c)+16)))
	if gu < gt {
		goto ex
	}
	gv = gu >> 5
ey:
	lo = Fn26753(m, lm+140, j, gt, gv)
	a = m.M
	lp = m.ExcPending
	if lp != 0 {
		goto a
	}
ez:
	Fn24314(m, c, l2)
	a = m.M
	lq = m.ExcPending
	if lq != 0 {
		goto a
	}
	lr = *(*int32)(unsafe.Add(a, uint32(l2)))
	if lr <= 0 {
		goto ev
	}
	goto f
c5:
	f8 = 7
	i = Fn25472(m, 212)
	a = m.M
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	if i == 0 {
		H = f8
		goto i
	}
	f9 = 0
	*(*int32)(unsafe.Add(a, uint32(i)+208)) = f9
	*(*uint16)(unsafe.Add(a, uint32(i)+204)) = uint16(f9)
	cl = 2
	*(*uint16)(unsafe.Add(a, uint32(i)+144)) = uint16(cl)
	*(*uint16)(unsafe.Add(a, uint32(i)+80)) = uint16(cl)
	*(*int64)(unsafe.Add(a, uint32(i)+68)) = 0
	*(*uint16)(unsafe.Add(a, uint32(i)+8)) = uint16(cl)
	*(*int32)(unsafe.Add(a, uint32(i))) = 23929736
	cm = 24309316
	*(*int32)(unsafe.Add(a, uint32(i)+140)) = cm
	*(*int32)(unsafe.Add(a, uint32(i)+76)) = cm
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = cm
	lb = Fn26720(m, i+4, j)
	a = m.M
	lc = m.ExcPending
	if lc != 0 {
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if cn == 0 {
		goto eu
	}
	ga = cn + 68
	co = 0
	gb = *(*int32)(unsafe.Add(a, uint32(cn)+68))
	if gb == co {
		cz = ga
		cA = co
		goto P
	}
	ak = gb
	cp = ga
eA:
	cq = ak + 4
	cr = 0
	ld = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	gc = int32(*(*int16)(unsafe.Add(a, uint32(ak)+8)))
	if gc < cr {
		goto eB
	}
	aZ = gc >> 5
eC:
	a0 = 5
	gd = int32(*(*uint16)(unsafe.Add(a, uint32(cq)+4)))
	if gd&1 != 0 {
		am = 255
		goto s
	}
	le = *(*int32)(unsafe.Add(a, uint32(cq)+8))
	cs = base.I32_extend16_s(gd)
	if cs < 0 {
		goto eD
	}
	a1 = cs >> 5
eE:
	if cr < a1 {
		goto eF
	}
	ct = a1
eG:
	ge = a1 - ct
	if aZ < ge {
		goto eH
	}
	gf = ge
eI:
	gg = 0
	if gg <= aZ {
		goto eJ
	}
	al = gg
eK:
	lf = *(*int32)(unsafe.Add(a, uint32(cq)+16))
	gh = 23929682
	lg = base.B2i32(al < a0)
	cu = base.B2i32(a0 < al) - lg
	if al < a0 {
		goto eL
	}
	cv = a0
eM:
	if cv <= 0 {
		am = cu
		goto s
	}
	if cs&2 != 0 {
		goto eN
	}
	gi = lf
eO:
	gj = ct<<1 + gi
	if gj == gh {
		am = cu
		goto s
	}
	cw = gj
	gk = cv + 1
	cx = gh
eP:
	gl = int32(*(*uint16)(unsafe.Add(a, uint32(cw))))
	gm = int32(*(*uint16)(unsafe.Add(a, uint32(cx))))
	if gl == gm {
		goto eQ
	}
	am = int32(uint32(gl-gm)>>15) | 1
s:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 23929682
	cy = *(*int32)(unsafe.Add(a, uint32(cp)))
	if base.I32_extend8_s(am) == 0 {
		goto eR
	}
	gr = cy + 68
	gs = *(*int32)(unsafe.Add(a, uint32(cy)+68))
	if gs != 0 {
		ak = gs
		cp = gr
		goto eA
	}
	cz = gr
	cA = co
P:
	*(*int32)(unsafe.Add(a, uint32(i)+68)) = cA
	*(*int32)(unsafe.Add(a, uint32(cz))) = i
	goto N
db:
	k9 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(k9)+24)) = fB
	goto b
c8:
	k8 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(k8)+4)) = 1
	goto b
c4:
	f4 = 65792
	f5 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if f5 == 0 {
		H = f4
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(f5)+16))
	if q == 0 {
		H = f4
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = ai
	if -1 <= ai {
		goto eS
	}
eT:
	kW = Fn27095(m, q, ai+1, l2)
	a = m.M
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
	if kW == 0 {
		goto eU
	}
	kY = *(*int32)(unsafe.Add(a, uint32(q)+4))
	f6 = kY
eV:
	kZ = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(kZ+f6<<2))) = -1
	k0 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = k0 + 1
eU:
	k1 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	B = *(*int32)(unsafe.Add(a, uint32(k1)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = aj
	if -1 <= aj {
		goto eW
	}
eX:
	k3 = Fn27095(m, B, aj+1, l2)
	a = m.M
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
	if k3 == 0 {
		goto b
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	f7 = k5
eY:
	k6 = *(*int32)(unsafe.Add(a, uint32(B)+16))
	*(*int32)(unsafe.Add(a, uint32(k6+f7<<2))) = -1
	k7 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = k7 + 1
	goto b
c3:
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	kk = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	if kk != 1 {
		goto Q
	}
	kl = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	if kl != -1 {
		goto Q
	}
	fJ = 0
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = fJ
	b3 = k + 12
	km = *(*int32)(unsafe.Add(a, uint32(b3)))
	C = km
	b4 = fJ
eZ:
	kn = *(*int32)(unsafe.Add(a, uint32(j)+8))
	fK = int32(*(*int16)(unsafe.Add(a, uint32(j)+4)))
	if fK < 0 {
		goto e0
	}
	fL = fK >> 5
e1:
	if fL <= C {
		goto R
	}
	ko = Fn26731(m, j, C)
	a = m.M
	fM = Fn26122(m, ko, 10)
	a = m.M
	if fM < 0 {
		goto R
	}
	gE = base.I64_extend_i32_u(fM) + base.I64_extend_i32_s(b4)*10
	if gE <= 2147483647 {
		C = C + 1
		b4 = base.I32_wrap_i64(gE)
		goto eZ
	}
	aV = -1
S:
	if aV == -1 {
		goto e2
	}
	kq = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(kq)+8)) = aV
	goto b
F:
	jW = *(*int32)(unsafe.Add(a, uint32(c)+84))
	jX = *(*int32)(unsafe.Add(a, uint32(jW)+16))
	if jX != 0 {
		goto e3
	}
	fF = Fn25472(m, 20)
	a = m.M
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	if fF == 0 {
		goto e4
	}
	n = Fn27087(m, fF, l2)
	a = m.M
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if j1 <= 0 {
		goto e5
	}
	kh = *(*int32)(unsafe.Add(a, uint32(n)))
	ki = *(*int32)(unsafe.Add(a, uint32(kh)+4))
	m.T0[ki].(func(*base.Module, int32))(m, n)
	a = m.M
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	goto b
da:
	jU = *(*int32)(unsafe.Add(a, uint32(c)+84))
	jV = 1
	*(*uint8)(unsafe.Add(a, uint32(jU)+20)) = uint8(jV)
	goto F
c9:
	jS = *(*int32)(unsafe.Add(a, uint32(c)+84))
	jT = 1
	*(*uint8)(unsafe.Add(a, uint32(jS)+20)) = uint8(jT)
	goto b
c7:
	jO = *(*int32)(unsafe.Add(a, uint32(c)+88))
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+72))
	aS = jP
e6:
	fD = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	if fD != 0 {
		aS = fD
		goto e6
	}
	z = Fn25472(m, 16)
	a = m.M
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	if z == 0 {
		goto e7
	}
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = z
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = b0
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = b0
	*(*int32)(unsafe.Add(a, uint32(z))) = 23929720
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = b0
	b1 = z
e8:
	fE = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	if fE != 0 {
		b1 = fE
		goto e8
	}
	p = Fn25472(m, 36)
	a = m.M
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	if p != 0 {
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
fa:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = p
	*(*int32)(unsafe.Add(a, uint32(b1)+4)) = p
	goto b
c6:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+84))
	fC = *(*int32)(unsafe.Add(a, uint32(bZ)+32))
	if 0 < fC {
		goto fb
	}
	o = Fn25472(m, 36)
	a = m.M
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
	if o == 0 {
		goto et
	}
	gC = 0
	*(*int64)(unsafe.Add(a, uint32(o)+28)) = gC
	*(*int64)(unsafe.Add(a, uint32(o)+12)) = 4294967295
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = -4294967296
	*(*int64)(unsafe.Add(a, uint32(o)+20)) = gC
	*(*int32)(unsafe.Add(a, uint32(o))) = 23929704
	*(*int32)(unsafe.Add(a, uint32(bZ)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = o
	goto b
fb:
	*(*int32)(unsafe.Add(a, uint32(l2))) = fC
	goto O
e7:
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto f
e9:
	gD = 0
	*(*int64)(unsafe.Add(a, uint32(p)+28)) = gD
	*(*int64)(unsafe.Add(a, uint32(p)+12)) = 4294967295
	*(*int64)(unsafe.Add(a, uint32(p)+4)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(p))) = 23929704
	*(*int64)(unsafe.Add(a, uint32(p)+20)) = gD
	goto fa
e3:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 65792
	goto f
e4:
	jZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < jZ {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto b
e5:
	j2 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(j2)+16)) = n
	aT = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if -1 <= aT {
		goto fc
	}
fd:
	j4 = Fn27095(m, n, aT+1, l2)
	a = m.M
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
	if j4 == 0 {
		goto fe
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fG = j6
ff:
	j7 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(j7+fG<<2))) = -1
	j8 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = j8 + 1
fe:
	j9 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	A = *(*int32)(unsafe.Add(a, uint32(j9)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if -1 <= aU {
		goto fg
	}
fh:
	kb = Fn27095(m, A, aU+1, l2)
	a = m.M
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	if kb == 0 {
		goto fi
	}
	kd = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fH = kd
fj:
	ke = *(*int32)(unsafe.Add(a, uint32(A)+16))
	*(*int32)(unsafe.Add(a, uint32(ke+fH<<2))) = -1
	kf = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = kf + 1
fi:
	*(*int64)(unsafe.Add(a, uint32(c)+92)) = 4294967296
	fI = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(fI)+12)) = 2147483647
	kg = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*uint8)(unsafe.Add(a, uint32(fI)+21)) = uint8(base.B2i32(kg != 19))
	goto b
fc:
	j3 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if aT < j3 {
		fG = aT
		goto ff
	}
	goto fd
fg:
	ka = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if aU < ka {
		fH = aU
		goto fj
	}
	goto fh
Q:
	b5 = *(*int32)(unsafe.Add(a, uint32(b2)+16))
	if b5 == 0 {
		goto fk
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if b8 < 0 {
		goto B
	}
	kw = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	if kw <= b8 {
		goto B
	}
	kx = *(*int32)(unsafe.Add(a, uint32(b5)+16))
	ky = *(*int32)(unsafe.Add(a, uint32(kx+b8<<2)))
	if ky != -1 {
		goto B
	}
	fR = 0
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = fR
	b9 = k + 12
	kz = *(*int32)(unsafe.Add(a, uint32(b9)))
	E = kz
	ca = fR
fl:
	kA = *(*int32)(unsafe.Add(a, uint32(j)+8))
	fS = int32(*(*int16)(unsafe.Add(a, uint32(j)+4)))
	if fS < 0 {
		goto fm
	}
	fT = fS >> 5
fn:
	if fT <= E {
		goto T
	}
	kB = Fn26731(m, j, E)
	a = m.M
	fU = Fn26122(m, kB, 10)
	a = m.M
	if fU < 0 {
		goto T
	}
	gG = base.I64_extend_i32_u(fU) + base.I64_extend_i32_s(ca)*10
	if gG <= 2147483647 {
		E = E + 1
		ca = base.I32_wrap_i64(gG)
		goto fl
	}
	ah = -1
U:
	if ah == -1 {
		goto fo
	}
	kD = *(*int32)(unsafe.Add(a, uint32(c)+84))
	fV = *(*int32)(unsafe.Add(a, uint32(kD)+16))
	cb = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if cb < 0 {
		goto V
	}
	kE = *(*int32)(unsafe.Add(a, uint32(fV)+4))
	if kE <= cb {
		goto V
	}
	kF = *(*int32)(unsafe.Add(a, uint32(fV)+16))
	*(*int32)(unsafe.Add(a, uint32(kF+cb<<2))) = ah
V:
	kG = *(*int32)(unsafe.Add(a, uint32(c)+84))
	fW = *(*int32)(unsafe.Add(a, uint32(kG)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if cc < 0 {
		goto W
	}
	kH = *(*int32)(unsafe.Add(a, uint32(fW)+4))
	if kH <= cc {
		goto W
	}
	kI = *(*int32)(unsafe.Add(a, uint32(fW)+16))
	*(*int32)(unsafe.Add(a, uint32(kI+cc<<2))) = ah
W:
	goto b
R:
	kp = *(*int32)(unsafe.Add(a, uint32(b3)))
	if C == kp {
		goto fp
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = C
	aV = b4
	goto S
e0:
	fL = kn
	goto e1
fp:
	aV = -1
	goto S
e2:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 65792
	goto f
fk:
	fN = 0
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = fN
	b6 = k + 12
	kr = *(*int32)(unsafe.Add(a, uint32(b6)))
	D = kr
	b7 = fN
fq:
	ks = *(*int32)(unsafe.Add(a, uint32(j)+8))
	fO = int32(*(*int16)(unsafe.Add(a, uint32(j)+4)))
	if fO < 0 {
		goto fr
	}
	fP = fO >> 5
fs:
	if fP <= D {
		goto X
	}
	kt = Fn26731(m, j, D)
	a = m.M
	fQ = Fn26122(m, kt, 10)
	a = m.M
	if fQ < 0 {
		goto X
	}
	gF = base.I64_extend_i32_u(fQ) + base.I64_extend_i32_s(b7)*10
	if gF <= 2147483647 {
		D = D + 1
		b7 = base.I32_wrap_i64(gF)
		goto fq
	}
	aW = -1
Y:
	if aW == -1 {
		goto ft
	}
	kv = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(kv)+12)) = aW
	goto b
X:
	ku = *(*int32)(unsafe.Add(a, uint32(b6)))
	if D == ku {
		goto fu
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = D
	aW = b7
	goto Y
fr:
	fP = ks
	goto fs
fu:
	aW = -1
	goto Y
ft:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 65792
	goto f
B:
	fX = 0
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = fX
	fY = 65792
	cd = k + 12
	kJ = *(*int32)(unsafe.Add(a, uint32(cd)))
	F = kJ
	ce = fX
fv:
	kK = *(*int32)(unsafe.Add(a, uint32(j)+8))
	fZ = int32(*(*int16)(unsafe.Add(a, uint32(j)+4)))
	if fZ < 0 {
		goto fw
	}
	f0 = fZ >> 5
fx:
	if f0 <= F {
		goto Z
	}
	kL = Fn26731(m, j, F)
	a = m.M
	f1 = Fn26122(m, kL, 10)
	a = m.M
	if f1 < 0 {
		goto Z
	}
	gH = base.I64_extend_i32_u(f1) + base.I64_extend_i32_s(ce)*10
	if gH <= 2147483647 {
		F = F + 1
		ce = base.I32_wrap_i64(gH)
		goto fv
	}
	aX = -1
aa:
	if aX == -1 {
		H = fY
		goto i
	}
	kN = *(*int32)(unsafe.Add(a, uint32(c)+84))
	f2 = *(*int32)(unsafe.Add(a, uint32(kN)+16))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if cf < 0 {
		goto ab
	}
	kO = *(*int32)(unsafe.Add(a, uint32(f2)+4))
	if kO <= cf {
		goto ab
	}
	kP = *(*int32)(unsafe.Add(a, uint32(f2)+16))
	*(*int32)(unsafe.Add(a, uint32(kP+cf<<2))) = aX
ab:
	aY = 0
	kQ = *(*int32)(unsafe.Add(a, uint32(c)+84))
	cg = *(*int32)(unsafe.Add(a, uint32(kQ)+16))
	f3 = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if ch < aY {
		ci = aY
		goto ac
	}
	if f3 <= ch {
		ci = 0
		goto ac
	}
	kR = *(*int32)(unsafe.Add(a, uint32(cg)+16))
	kS = *(*int32)(unsafe.Add(a, uint32(kR+ch<<2)))
	ci = kS
ac:
	cj = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if cj < 0 {
		ck = aY
		goto ad
	}
	if f3 <= cj {
		ck = aY
		goto ad
	}
	kT = *(*int32)(unsafe.Add(a, uint32(cg)+16))
	kU = *(*int32)(unsafe.Add(a, uint32(kT+cj<<2)))
	ck = kU
ad:
	if ci <= ck {
		goto b
	}
	H = fY
	goto i
T:
	kC = *(*int32)(unsafe.Add(a, uint32(b9)))
	if E == kC {
		goto fy
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = E
	ah = ca
	goto U
fm:
	fT = kA
	goto fn
fy:
	ah = -1
	goto U
fo:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 65792
	goto f
Z:
	kM = *(*int32)(unsafe.Add(a, uint32(cd)))
	if F == kM {
		goto fz
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = F
	aX = ce
	goto aa
fw:
	f0 = kK
	goto fx
fz:
	aX = -1
	goto aa
eS:
	kV = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if ai < kV {
		f6 = ai
		goto eV
	}
	goto eT
eW:
	k2 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if aj < k2 {
		f7 = aj
		goto eY
	}
	goto eX
eB:
	aZ = ld
	goto eC
eD:
	a1 = le
	goto eE
eF:
	ct = cr
	goto eG
eH:
	gf = aZ
	goto eI
eJ:
	al = gf
	goto eK
eL:
	cv = al
	goto eM
eN:
	gi = ak + 10
	goto eO
eQ:
	gn = 2
	gp = 1
	gq = gk - gp
	if gp < gq {
		cw = cw + gn
		gk = gq
		cx = cx + gn
		goto eP
	}
	am = cu
	goto s
eR:
	cz = cp
	cA = cy
	goto P
ew:
	lk = *(*int32)(unsafe.Add(a, uint32(c)+88))
	ll = 1
	*(*uint8)(unsafe.Add(a, uint32(lk)+205)) = uint8(ll)
	goto ez
ex:
	gv = ln
	goto ey
ep:
	lv = *(*int32)(unsafe.Add(a, uint32(c)+88))
	lw = 1
	*(*uint8)(unsafe.Add(a, uint32(lv)+204)) = uint8(lw)
	goto es
eq:
	gy = ly
	goto er
em:
	gI = 0
	*(*int64)(unsafe.Add(a, uint32(r)+28)) = gI
	*(*int64)(unsafe.Add(a, uint32(r)+12)) = 4294967295
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(r))) = 23929704
	*(*int64)(unsafe.Add(a, uint32(r)+20)) = gI
	goto en
ej:
	lM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Fn25474(m, lM)
	a = m.M
	lN = m.ExcPending
	if lN != 0 {
		goto a
	}
	goto M
	goto M
}
func Fn25457(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var L, bv, d, bw, N, bx, O, by, bz, bA, bB, P, bC, bD, bE, bF int32
	var f, bG, Q, g, an, h, ao, ap, aq, i, bH, bI, bJ, b, ar, bK int32
	var bL, bM, as, bN, bO, at, bP, bQ, bR, au, w, bS, av, bT, aw, R int32
	var bU, bV, bW, bX, S, T, bY, bZ, b0, b1, U, ax, k, ay, b2, b3 int32
	var b4, b5, V, x, b6, c, b7, e, b8, b9, az, aA, aB, ca, aC, cb int32
	var aD, cc, cd, ce, cf, cg, aE, aF, W, aG, y, o, ch, z, aH, aI int32
	var aJ, A, B, C, D, l, X, aK, p, q, aL, r, j, aM, s, t int32
	var aN, ci, cj, u, v, Y, aO, ck, cl, cm, aP, aQ, cn, E, co, cp int32
	var cq, cr, cs, ct, aR, cu, cv, cw, cx, cy, Z, aS, cz, aT, aU, cA int32
	var cB, cC, aV, aa, cD, ab, cE, aW, cF, cG, ac, cH, cI, n, cJ, cK int32
	var cL, cM, aX, cN, F, cO, cP, cQ, aY, aZ, a0, a1, a2, cR, a3, G int32
	var ad, cS, a4, H, a5, cT, ae, cU, a6, cV, cW, cX, af, cY, a7, cZ int32
	var a8, a9, c0, c1, c2, ag, c3, c4, c5, c6, ba, bb, bc, bd, be, c7 int32
	var bf, I, ah, c8, bg, J, c9, da, db, dc, dd, de, bh, df, dg, dh int32
	var di, dj, bi, dk, K, dl, bj, dm, bk, ai, dn, do, dp, dq, aj, ak int32
	var dr, ds, dt, du, al, bl, dv, dw, bm, bn, bo, dx, bp, bq, br, dy int32
	var dz, dA, dB, bs, bt int32
	var am, bu int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bz, bD, ce, ci, ck, cr, cw, cH, cJ, cL, cP, cW, c0, c4, c9, dd
	_, _, _, _, _ = dg, di, dv, dy, dA
	L = 0
	bv = m.G0
	d = bv - 464
	m.G0 = d
	bw = *(*int32)(unsafe.Add(a, uint32(l4)))
	if bw <= L {
		goto p
	}
	bs = L
	bt = d
q:
	m.G0 = bt + 464
	return bs
p:
	N = Fn26701(m, d+400, l2, l3)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	O = Fn25472(m, 64)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if O != 0 {
		goto r
	}
s:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = Fn25472(m, 64)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if P != 0 {
		goto t
	}
u:
	Fn26445(m, bB, P, O, l4)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	f = d + 248
	am = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = am
	bG = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(bG)
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = 4294967321
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = am
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = am
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d + 300
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 24309088
	*(*int32)(unsafe.Add(a, uint32(f))) = 24309032
	if 0 < l3 {
		goto v
	}
w:
	bo = 0
	dx = *(*int32)(unsafe.Add(a, uint32(l4)))
	if dx <= bo {
		goto x
	}
	bp = bo
y:
	bq = d
	br = bp
z:
	dy = Fn26607(m, f)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	dA = Fn26714(m, N)
	a = m.M
	dB = m.ExcPending
	if dB == 0 {
		bs = br
		bt = bq
		goto q
	}
a:
	return 0
r:
	bz = Fn26707(m, O, N)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto s
t:
	bD = Fn26707(m, P, N)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto u
v:
	Q = d + 148
	g = L
A:
	an = l2 + g<<1
	h = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
	if h&63488 != 55296 {
		i = h
		goto b
	}
	if h&1024 == 0 {
		goto B
	}
	if g == 0 {
		i = h
		goto b
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(an-2))))
	if aq&64512 != 55296 {
		i = h
		goto b
	}
	i = h + aq<<10 - 56613888
b:
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	bI = Fn25771(m, bH, i, f)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if bI != 0 {
		goto C
	}
D:
	if uint32(i) < 65536 {
		goto E
	}
	bm = 2
F:
	bn = bm + g
	if bn < l3 {
		g = bn
		goto A
	}
	goto w
B:
	ao = g + 1
	if ao == l3 {
		i = h
		goto b
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(l2+ao<<1))))
	if ap&64512 != 56320 {
		i = h
		goto b
	}
	i = h<<10 + ap - 56613888
	goto b
C:
	b = d + 200
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = 24328680
	if f == ar {
		goto G
	}
	bK = Fn26614(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bK - 1
	bL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bM = Fn26594(m, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bM
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = -4294967296
	bN = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bN < as {
		goto g
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	at = 0
	bP = Fn26616(m, bO, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bR = Fn26615(m, bQ, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bR
g:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = au
	w = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if w <= bS {
		goto H
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bT = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if av < bT {
		goto I
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bY = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bY <= T {
		ax = 0
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T + 1
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+44))
	b1 = Fn27076(m, b0, T)
	a = m.M
	U = b1
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U
	ax = 1
J:
	if ax != 0 {
		goto i
	}
K:
	dv = Fn26917(m, b)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	goto D
G:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	bu = 4294967295
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = bu
	goto g
H:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 1
	U = 0
	goto h
I:
	aw = 1
	R = av + aw
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = R
	bU = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bV = Fn26616(m, bU, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bX = Fn26615(m, bW, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bX
	S = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = S + aw
	U = 0
	goto h
i:
	k = *(*int32)(unsafe.Add(a, uint32(d)+204))
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = ay
	b2 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ay < b2 {
		goto L
	}
	Fn26436(m, Q, 15835, 15836, 0, l4)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if !(0 < b4) {
		*(*int32)(unsafe.Add(a, uint32(d)+144)) = Q
		*(*int32)(unsafe.Add(a, uint32(Q)+16)) = 15819
	}
L:
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+144))
	*(*int32)(unsafe.Add(a, uint32(b5)+20)) = 15819
	V = d + 144
	x = 0
	b6 = m.G0
	c = b6 - 208
	m.G0 = c
	b7 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if b7 <= x {
		goto M
	}
	aX = x
N:
	m.G0 = c + 208
	if aX == 0 {
		goto O
	}
	F = Fn26701(m, d+80, l2, g)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	cP = Fn26725(m, F, k)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = -1
	aY = *(*int32)(unsafe.Add(a, uint32(d)+144))
	aZ = d + 76
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = a0 + 1
	a2 = *(*int32)(unsafe.Add(a, uint32(aY)+28))
	if a2 <= a1 {
		goto P
	}
	cR = *(*int32)(unsafe.Add(a, uint32(aY)))
	a3 = 12
	G = cR + a0*a3 + a3
	ad = a1
Q:
	cS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 0 <= cS {
		goto R
	}
	a4 = ad + 1
	if a4 < a2 {
		G = G + 12
		ad = a4
		goto Q
	}
	H = 0
j:
	if H != 0 {
		goto S
	}
T:
	db = *(*int32)(unsafe.Add(a, uint32(l1)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)+24))
	if dc < 4097 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 16
V:
	dd = Fn26714(m, F)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
W:
	bh = *(*int32)(unsafe.Add(a, uint32(d)+144))
	if bh != 0 {
		goto X
	}
Y:
	dg = Fn26917(m, b)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	bq = d
	br = 0
	goto z
M:
	e = c + 144
	b8 = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(b8)
	*(*int32)(unsafe.Add(a, uint32(e))) = 24309316
	if uint32(k) <= 65535 {
		goto Z
	}
	if 1114111 < uint32(k) {
		goto aa
	}
	b9 = int32(uint32(k)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(b9)
	az = k&1023 | -9216
	aA = 8
	aB = 66
ab:
	*(*uint16)(unsafe.Add(a, uint32(e+aA))) = uint16(az)
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(aB)
aa:
	ca = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aC = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 24309316
	cb = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+84)) = uint16(cb)
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	cc = *(*int32)(unsafe.Add(a, uint32(aD)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	ce = m.T0[cd].(func(*base.Module, int32, int32, int32, int32) int32)(m, aD, e, c+80, l4)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < cg {
		n = x
		goto c
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(c)+84)))
	if aE&1 != 0 {
		goto ac
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+96))
	W = base.I32_extend16_s(aE)
	aG = W & 2
	if aG != 0 {
		goto ad
	}
	y = aF
ae:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	ch = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if W < 0 {
		goto af
	}
	z = W >> 5
ag:
	if z == 1 {
		goto ah
	}
	if o&64512 != 55296 {
		goto ai
	}
	aH = 2
	if aG != 0 {
		goto aj
	}
	aI = aF + aH
ak:
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(aI))))
	if aJ&64512 != 56320 {
		goto al
	}
	A = aH
	B = o<<10 + aJ - 56613888
e:
	if l3 <= g {
		goto am
	}
	if aC < 0 {
		goto an
	}
	C = aC >> 5
ao:
	D = g
	l = A
	X = B
ap:
	aK = 1
	p = D + aK
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l2+D<<(uint(aK)%32)))))
	if q&64512 != 55296 {
		r = q
		j = p
		goto f
	}
	if p == l3 {
		r = q
		j = p
		goto f
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(l2+p<<1))))
	if aL&64512 != 56320 {
		r = q
		j = p
		goto f
	}
	r = q<<10 + aL - 56613888
	j = D + 2
f:
	if r == X {
		goto aq
	}
	ci = Fn26725(m, e, r)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	u = l
	v = X
d:
	if j < l3 {
		D = j
		l = u
		X = v
		goto ap
	}
	n = 0
c:
	cJ = Fn26714(m, c+80)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	cL = Fn26714(m, e)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	aX = n
	goto N
Z:
	az = k
	aA = 6
	aB = 34
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	n = x
	goto c
ad:
	y = c + 86
	goto ae
af:
	z = ch
	goto ag
ah:
	A = 1
	B = o
	goto e
ai:
	A = 1
	B = o
	goto e
aj:
	aI = c + 88
	goto ak
al:
	A = 1
	B = o
	goto e
am:
	n = 0
	goto c
an:
	C = ca
	goto ao
ar:
	Y = 0
	aO = l2 + j<<1
	ck = Fn26695(m, e, aO, Y, l3-j)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aO
	cm = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aP = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if aP < 0 {
		goto as
	}
	aQ = aP >> 5
at:
	if aQ == C {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 24309316
	ct = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(ct)
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	cu = *(*int32)(unsafe.Add(a, uint32(aR)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	cw = m.T0[cv].(func(*base.Module, int32, int32, int32, int32) int32)(m, aR, e, c+16, l4)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < cy {
		ac = Y
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2 + g<<1
	Z = c + 16
	aS = 0
	cz = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	aT = int32(*(*int16)(unsafe.Add(a, uint32(Z)+4)))
	if aT < aS {
		goto av
	}
	aU = aT >> 5
aw:
	cA = *(*int32)(unsafe.Add(a, uint32(c+12)))
	cB = Fn26728(m, Z, aS, aU, cA, 0, l3-g)
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cC
	if cB != 0 {
		ac = Y
		goto k
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	aa = base.I32_extend16_s(aV)
	if aV&17 != 0 {
		ab = 0
		goto l
	}
	if aa&2 != 0 {
		ab = c + 150
		goto l
	}
	cD = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ab = cD
l:
	cE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aa < 0 {
		goto ax
	}
	aW = aa >> 5
ay:
	cF = Fn25457(m, l0, V, ab+C<<1, aW-C, l4)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	ac = cF
k:
	cH = Fn26714(m, c+16)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	n = ac
	goto c
aq:
	if l == z {
		goto ar
	}
	aM = 1
	s = l + aM
	t = int32(*(*uint16)(unsafe.Add(a, uint32(y+l<<(uint(aM)%32)))))
	if t&64512 != 55296 {
		goto az
	}
	if s == z {
		goto aA
	}
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(y+s<<1))))
	if aN&64512 != 56320 {
		goto aB
	}
	u = l + 2
	v = t<<10 + aN - 56613888
	goto d
az:
	u = s
	v = t
	goto d
aA:
	u = s
	v = t
	goto d
aB:
	u = s
	v = t
	goto d
as:
	aQ = cm
	goto at
au:
	cn = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(cn)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 24309316
	E = Fn25472(m, 64)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if E != 0 {
		goto aC
	}
aD:
	Fn23109(m, V, c+16, E, l4)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	cr = Fn26714(m, c+16)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	n = V
	goto c
aC:
	cp = 2
	*(*uint16)(unsafe.Add(a, uint32(E)+4)) = uint16(cp)
	*(*int32)(unsafe.Add(a, uint32(E))) = 24309316
	goto aD
av:
	aU = cz
	goto aw
ax:
	aW = cE
	goto ay
m:
	bi = *(*int32)(unsafe.Add(a, uint32(d)+144))
	if bi != 0 {
		goto aE
	}
aF:
	K = *(*int32)(unsafe.Add(a, uint32(b)+32))
	dl = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if K <= dl {
		goto aG
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dm = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bj < dm {
		goto aH
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+36))
	dr = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if dr <= ak {
		bl = 0
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ak + 1
	ds = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+44))
	du = Fn27076(m, dt, ak)
	a = m.M
	al = du
n:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al
	bl = 1
aI:
	if bl != 0 {
		goto i
	}
	goto K
U:
	di = Fn26714(m, F)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	goto m
O:
	cN = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < cN {
		goto W
	}
	goto m
P:
	H = 0
	goto j
R:
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ad
	H = G
	goto j
S:
	a5 = H
aJ:
	cT = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	ae = Fn26707(m, d+12, cT)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	a6 = Fn25472(m, 64)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	if a6 == 0 {
		goto aK
	}
	af = Fn26707(m, a6, F)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	a7 = 0
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a8 = int32(*(*int16)(unsafe.Add(a, uint32(d)+16)))
	if a8 < a7 {
		goto aL
	}
	a9 = a8 >> 5
aM:
	c0 = Fn26753(m, af, ae, a7, a9)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = Fn25472(m, 64)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	if ag != 0 {
		goto aN
	}
aO:
	Fn26445(m, c2, ag, af, l4)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)+144))
	bb = d + 76
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = bc + 1
	be = *(*int32)(unsafe.Add(a, uint32(ba)+28))
	if be <= bd {
		goto aP
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ba)))
	bf = 12
	I = c7 + bc*bf + bf
	ah = bd
aQ:
	c8 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 0 <= c8 {
		goto aR
	}
	bg = ah + 1
	if bg < be {
		I = I + 12
		ah = bg
		goto aQ
	}
	J = 0
o:
	c9 = Fn26714(m, ae)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	if J != 0 {
		a5 = J
		goto aJ
	}
	goto T
aK:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	cW = Fn26714(m, ae)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto V
aL:
	a9 = cZ
	goto aM
aN:
	c4 = Fn26707(m, ag, af)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto aO
aP:
	J = 0
	goto o
aR:
	*(*int32)(unsafe.Add(a, uint32(bb))) = ah
	J = I
	goto o
X:
	Fn26438(m, bh)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	goto Y
aE:
	Fn26438(m, bi)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	goto aF
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 1
	al = 0
	goto n
aH:
	bk = 1
	ai = bj + bk
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ai
	dn = *(*int32)(unsafe.Add(a, uint32(b)+16))
	do = Fn26616(m, dn, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dq = Fn26615(m, dp, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dq
	aj = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aj + bk
	al = 0
	goto n
E:
	bm = 1
	goto F
x:
	bp = l1
	goto y
}
func Fn26379(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var db, f4, g, aq, dc, dd, b, r, de, f5, f6, df, e, f7, J, f8 int32
	var f9, aF, T, K, f, L, n, o, ba, N, ar, dg, dh, bb, di, bc int32
	var bd, dj, dk, ga, bz, dl, dm, as, aG, be, dn, bf, bS, bA, do, bg int32
	var dp, gb, bB, dq, bT, dr, ds, dt, du, dv, dw, dx, d, Y, Z, O int32
	var ae, af, ag, dy, gc, gd, ge, gf, gg, gh, gi, gj, gk, B, dz, dA int32
	var bU, aH, gl, dB, bV, dC, bW, bh, bX, gm, dD, bY, gn, dE, aa, bZ int32
	var bC, U, dF, dG, b0, dH, dI, b1, b2, bD, dJ, b3, aI, gp, dK, b4 int32
	var bi, b5, dL, b6, gq, dM, b7, gr, dN, aJ, aK, aL, aM, dO, bE, bF int32
	var b8, b9, at, P, l, gs, gt, gu, gv, gw, gx, gy, gz, C, gA, dP int32
	var dQ, ca, aN, gB, dR, cb, dS, cc, bj, cd, gC, dT, ce, gD, dU, gE int32
	var dV, dW, dX, dY, dZ, d0, d1, d2, d3, Q, ab, d4, bk, d5, cf, d6 int32
	var cg, aO, gF, d7, ch, d8, ci, bl, cj, gG, d9, ck, gH, ea, eb, ec int32
	var ed, ee, ef, eg, eh, ei, ah, D, h, i, cl, bG, p, q, s, j int32
	var c, ej, gI, cm, bm, bn, R, k, ek, gJ, cn, co, cp, cq, el, cr int32
	var em, en, gK, gL, gM, gN, gO, gP, gQ, gR, E, eo, ep, cs, aP, gS int32
	var eq, ct, er, cu, bo, cv, gT, es, cw, gU, et, eu, ev, ew, ex, ey int32
	var ez, eA, eB, eC, S, ac, eD, bp, eE, cx, eF, cy, aQ, gV, eG, cz int32
	var eH, cA, bq, cB, gW, eI, cC, gX, eJ, gY, eK, eL, eM, gZ, g0, g1 int32
	var g2, g3, g4, g5, g6, t, br, bs, eN, cD, aR, g7, eO, cE, bt, cF int32
	var eP, cG, g8, eQ, cH, g9, eR, ha, hb, hc, hd, he, hf, hg, hh, eS int32
	var V, hi, ad, cI, bH, W, eT, cJ, eU, eV, cK, cL, bI, eW, cM, aS int32
	var hj, eX, cN, bu, cO, eY, cP, hk, eZ, cQ, hl, e0, hm, au, av, aw int32
	var ax, ay, aT, az, aU, ai, aV, e1, e2, aA, aB, aW, aX, aY, bv, aZ int32
	var bw, aC, a0, e3, hn, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, cR int32
	var fe, ff, cS, fg, fh, fi, fj, fk, ho, cT, cU, fl, cV, fm, fn, fo int32
	var fp, fq, cW, fr, hp, u, v, w, x, y, F, z, G, A, H, fs int32
	var ft, fu, fv, fw, fx, fy, fz, fA, fB, cX, fC, fD, cY, fE, fF, fG int32
	var fH, fI, fJ, hq, cZ, fK, bJ, fL, bK, fM, fN, fO, fP, fQ, c0, fR int32
	var hr, fS, fT, fU, fV, fW, fX, c1, fY, fZ, bx, a1, X, a2, I, a3 int32
	var aD, c2, by, c3, c4, hs, c5, ht, c6, hu, f0, aE, bL, hv, hw, hx int32
	var hy, f1, c7, c8, f2, c9, f3, da, bM, bN, bO, bP, bQ, bR, aj, ak int32
	var al, am, an, ao, ap, a4, a5, a6, a7, a8, a9 int32
	db = 0
	f4 = m.G0
	g = f4 - 16
	m.G0 = g
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(aq)+56))
	if dc != 0 {
		goto U
	}
	dd = db
V:
	b = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	r = b + 32
	de = int32(*(*uint8)(unsafe.Add(a, uint32(b)+73)))
	f5 = *(*int32)(unsafe.Add(a, uint32(r+de<<2)))
	f6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	df = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = b + 76
	f7 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	aF = dc
	T = f8
	K = f7
	f = de
	L = df
	n = f9
	o = f5
	ba = db
	N = f6 - df
	ar = dd
W:
	dg = 0
	dh = base.B2i32(aF != dg) & base.B2i32(dg < N)
	if n&255 != 0 {
		goto X
	}
	if dh == 0 {
		goto Y
	}
	aJ = aF
	aK = T
	aL = K
	aM = L
	dO = ba
	bE = N
	bF = ar
Z:
	if uint32(J) <= uint32(aK) {
		goto aa
	}
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(aK))))
	if b8&64512 != 56320 {
		goto ab
	}
	b9 = dO + 1
	at = aK + 2
	P = aJ<<10 + b8
	l = P - 56613888
	gs = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(l-gs) < 128 {
		C = 0
		goto f
	}
	gt = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(l-gt) < 128 {
		C = 1
		goto f
	}
	gu = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if uint32(l-gu) < 128 {
		C = 2
		goto f
	}
	gv = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(l-gv) < 128 {
		C = 3
		goto f
	}
	gw = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if uint32(l-gw) < 128 {
		C = 4
		goto f
	}
	gx = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if uint32(l-gx) < 128 {
		C = 5
		goto f
	}
	gy = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if uint32(l-gy) < 128 {
		C = 6
		goto f
	}
	gz = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if 127 < uint32(l-gz) {
		goto x
	}
	C = 7
f:
	if uint32(at) < uint32(J) {
		goto ac
	}
ad:
	dP = *(*int32)(unsafe.Add(a, uint32(r+C<<2)))
	dQ = int32(*(*int8)(unsafe.Add(a, uint32(b)+75)))
	ca = dQ
ae:
	if ca <= 0 {
		goto af
	}
	aN = ca - 1
ag:
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(e+aN))))
	if gB != C {
		ca = aN
		goto ae
	}
	dR = aN + 1
	if dR != 8 {
		goto ah
	}
	cb = 0
ai:
	if dQ != cb {
		goto aj
	}
	dU = aN
ak:
	*(*uint8)(unsafe.Add(a, uint32(dU+e))) = uint8(C)
	u = l - dP | C<<8 | 57472
	v = aL
	w = C
	x = aM
	y = 1
	F = dP
	z = at
	G = b9
	A = bE
	H = bF
a:
	fs = 2
	if uint32(fs) <= uint32(A) {
		goto al
	}
	ft = u
	fu = v
	fv = w
	fw = x
	fx = y
	fy = z
	fz = fs
	fA = H
am:
	bx = 1
	a1 = fy
	X = fu
	a2 = fv
	I = fw
	a3 = fx
	aD = ft
	c2 = fz
	by = fA
y:
	c3 = aq + 76
	c4 = c2 - bx
	switch c4 - 1 {
	case 0:
		f0 = c3
		goto z
	case 1:
		c6 = c3
		goto A
	case 2:
		c5 = c3
		goto B
	case 3:
		goto an
	default:
	}
ao:
	*(*uint8)(unsafe.Add(a, uint32(aq)+63)) = uint8(c4)
	aE = int32(uint32(aD) >> (uint(c4<<3) % 32))
	bL = 15
	switch bx - 1 {
	case 0:
		goto ap
	case 1:
		goto aq
	case 2:
		goto ar
	default:
		aj = bx
		ak = a1
		al = X
		am = a2
		an = I
		ao = a3
		ap = bL
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = ap
	a4 = aj
	a5 = ak
	a6 = al
	a7 = am
	a8 = an
	a9 = ao
l:
	*(*uint8)(unsafe.Add(a, uint32(b)+73)) = uint8(a7)
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(a9)
	*(*int32)(unsafe.Add(a, uint32(aq)+56)) = a4
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = a6
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = a8
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a5
	m.G0 = g + 16
	return
U:
	dd = -1
	goto V
o:
	aj = 0
	ak = bM
	al = bR
	am = bN
	an = bO
	ao = bP
	ap = bQ
	goto g
C:
	aF = 0
	T = fX
	K = fZ
	f = fT
	L = fU + 2
	n = fV
	o = fW
	ba = c1
	N = fS + fY
	ar = c1
	goto W
D:
	fR = 8
	hr = int32(uint32(cZ) >> (uint(fR) % 32))
	*(*uint8)(unsafe.Add(a, uint32(bK))) = uint8(hr)
	*(*int32)(unsafe.Add(a, uint32(bJ))) = c0
	*(*uint8)(unsafe.Add(a, uint32(bK)+1)) = uint8(cZ)
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = c0
	fS = fK
	fT = fL
	fU = bK
	fV = fM
	fW = fN
	fX = fO
	c1 = fP
	fY = fQ
	fZ = bJ + fR
	goto C
E:
	fJ = 8
	hq = cX<<(uint(fJ)%32) | int32(uint32(cX&65280)>>(uint(fJ)%32))
	*(*uint16)(unsafe.Add(a, uint32(cY))) = uint16(hq)
	fS = fC
	fT = fD
	fU = cY
	fV = fE
	fW = fF
	fX = fG
	c1 = fH
	fY = fI
	fZ = 0
	goto C
al:
	fB = -2
	if v != 0 {
		cZ = u
		fK = fB
		bJ = v
		fL = w
		bK = x
		fM = y
		fN = F
		fO = z
		fP = G
		fQ = A
		c0 = H
		goto D
	}
	cX = u
	fC = fB
	fD = w
	cY = x
	fE = y
	fF = F
	fG = z
	fH = G
	fI = A
	goto E
F:
	hp = int32(uint32(cT) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(cV))) = uint8(hp)
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW
	cZ = cT
	fK = fr
	bJ = cU + 4
	fL = fl
	bK = cV + 1
	fM = fm
	fN = fn
	fO = fo
	fP = fp
	fQ = fq
	c0 = cW
	goto D
as:
	*(*int32)(unsafe.Add(a, uint32(aB))) = a0
	cT = aA
	cU = aB + 4
	fl = aW
	cV = e4
	fm = aY
	fn = bv
	fo = aZ
	fp = bw
	fq = aC
	cW = a0
	fr = -4
	goto F
G:
	ho = int32(uint32(cR) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(cS))) = uint8(ho)
	cX = cR
	fC = fe
	fD = ff
	cY = cS + 1
	fE = fg
	fF = fh
	fG = fi
	fH = fj
	fI = fk
	goto E
H:
	bx = fb
	a1 = fa
	X = e6
	a2 = e7
	I = e8
	a3 = e9
	aD = e5
	c2 = fc
	by = fd
	goto y
p:
	e3 = 4
	if uint32(aC) < uint32(e3) {
		e5 = aA
		e6 = aB
		e7 = aW
		e8 = aX
		e9 = aY
		fa = aZ
		fb = aC
		fc = e3
		fd = a0
		goto H
	}
	hn = int32(uint32(aA) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(aX))) = uint8(hn)
	e4 = aX + 1
	if aB != 0 {
		goto as
	}
	cR = aA
	fe = -4
	ff = aW
	cS = e4
	fg = aY
	fh = bv
	fi = aZ
	fj = bw
	fk = aC
	goto G
m:
	e1 = 3
	if uint32(ai) < uint32(e1) {
		e5 = au
		e6 = av
		e7 = aw
		e8 = ax
		e9 = ay
		fa = az
		fb = ai
		fc = e1
		fd = aV
		goto H
	}
	e2 = -3
	if av != 0 {
		cT = au
		cU = av
		fl = aw
		cV = ax
		fm = ay
		fn = aT
		fo = az
		fp = aU
		fq = ai
		cW = aV
		fr = e2
		goto F
	}
	cR = au
	fe = e2
	ff = aw
	cS = ax
	fg = ay
	fh = aT
	fi = az
	fj = aU
	fk = ai
	goto G
I:
	ah = aF
	D = T
	h = K
	i = L
	cl = ei
	bG = ba
	p = N
	q = ar
J:
	if cl == 0 {
		goto at
	}
	if uint32(J) <= uint32(D) {
		a4 = ah
		a5 = D
		a6 = h
		a7 = f
		a8 = i
		a9 = n
		goto l
	}
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	if cm&64512 != 56320 {
		goto au
	}
	bm = bG + 1
	bn = D + 2
	R = ah<<10 + cm
	k = R - 56613888
	ek = k - o
	if 127 < uint32(ek) {
		goto av
	}
	gJ = ek | 128
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(gJ)
	if h == 0 {
		cp = bn
		cq = bm
		goto t
	}
	cn = bn
	co = bm
K:
	*(*int32)(unsafe.Add(a, uint32(h))) = q
	el = h + 4
	cr = co
	em = cn
aw:
	en = 1
	ah = 0
	D = em
	h = el
	i = i + en
	cl = 0
	bG = cr
	p = p - en
	q = cr
	goto J
ax:
	ei = 1
	goto I
X:
	if dh != 0 {
		goto ax
	}
	ei = 0
	goto I
ay:
	aj = d
	ak = O
	al = Y
	am = f
	an = Z
	ao = 0
	ap = 12
	goto g
az:
	eg = 1
	eh = 2
	bx = eg
	a1 = bA + 4
	X = as
	a2 = f
	I = bf + eh
	a3 = 0
	aD = bg
	c2 = eh
	by = be - eg
	goto y
n:
	aA = aJ<<16 | b8
	aB = aL
	aW = f
	aX = aM
	aY = 0
	bv = o
	aZ = at
	bw = b9
	aC = bE
	a0 = bF
	goto p
L:
	bM = ef
	bN = f
	bO = ed
	bP = ee
	bQ = di
	bR = ec
	goto o
aA:
	eb = 2
	ec = bB
	ed = bT + L + eb
	ee = 0
	ef = T + bT + eb
	goto L
aB:
	au = d | 15728640
	av = Y
	aw = f
	ax = Z
	ay = 0
	aT = o
	az = O
	aU = ae
	ai = af
	aV = ag
	goto m
Y:
	if uint32(J) <= uint32(T) {
		goto aC
	}
	bb = 0
	di = 15
	if N <= bb {
		aj = aF
		ak = T
		al = K
		am = f
		an = L
		ao = bb
		ap = di
		goto g
	}
	bc = T + 2
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	dj = bd - 13312
	if 41983 < uint32(dj) {
		goto aD
	}
	if N == 1 {
		goto aE
	}
	dk = 8
	ga = bd<<(uint(dk)%32) | int32(uint32(bd)>>(uint(dk)%32))
	*(*uint16)(unsafe.Add(a, uint32(L))) = uint16(ga)
	if K != 0 {
		goto aF
	}
	bz = 0
aG:
	dl = L + 2
	if uint32(J) <= uint32(bc) {
		goto aH
	}
	if N < 3 {
		goto aI
	}
	dm = 2
	as = bz
	aG = 0
	be = ba + dm
	dn = N + dm
aJ:
	bf = aG + L
	bS = be - 1
	bA = T + aG
	do = bA + 4
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(bA+2))))
	dp = bg - 13312
	if 41983 < uint32(dp) {
		goto aK
	}
	if aG == N-3 {
		goto az
	}
	gb = int32(uint32(bg) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(bf+2))) = uint8(gb)
	*(*uint8)(unsafe.Add(a, uint32(bf+3))) = uint8(bg)
	if as != 0 {
		goto aL
	}
	bB = 0
aM:
	if uint32(do) < uint32(J) {
		goto aN
	}
	ds = 4
	dt = bB
	du = bf + ds
	dv = 0
	dw = bA + ds
aO:
	a4 = 0
	a5 = dw
	a6 = dt
	a7 = f
	a8 = du
	a9 = dv
	goto l
aC:
	a4 = aF
	a5 = T
	a6 = K
	a7 = f
	a8 = L
	a9 = 0
	goto l
M:
	if 48896 <= uint32(dy) {
		goto aP
	}
	if 57343 < uint32(d) {
		goto aB
	}
	if d&1024 != 0 {
		goto ay
	}
	aJ = d
	aK = O
	aL = Y
	aM = Z
	dO = ae
	bE = af
	bF = ag
	goto Z
aD:
	d = bd
	Y = K
	Z = L
	O = bc
	ae = ba + 1
	af = N
	ag = ar
	dy = dj
	goto M
aE:
	ft = bd
	fu = K
	fv = f
	fw = L
	fx = bb
	fy = bc
	fz = 2
	fA = ar
	goto am
aF:
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(K))) = ar
	bz = K + 8
	goto aG
aK:
	dx = 2
	d = bg
	Y = as
	Z = bf + dx
	O = do
	ae = be
	af = N - aG - dx
	ag = bS
	dy = dp
	goto M
aH:
	dt = bz
	du = dl
	dv = bb
	dw = bc
	goto aO
aI:
	ec = bz
	ed = dl
	ee = bb
	ef = bc
	goto L
aL:
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = bS
	*(*int32)(unsafe.Add(a, uint32(as))) = bS
	bB = as + 8
	goto aM
aN:
	dq = 2
	bT = aG + dq
	dr = dn - dq
	if dr < 5 {
		goto aA
	}
	as = bB
	aG = bT
	be = be + 1
	dn = dr
	goto aJ
aP:
	if uint32(O) < uint32(J) {
		goto aQ
	}
aR:
	if 10 <= uint32((d-48)&65535) {
		goto aS
	}
aT:
	u = f&255<<8 + 57344 | d
	v = Y
	w = f
	x = Z
	y = 1
	F = o
	z = O
	G = ae
	A = af
	H = ag
	goto a
aQ:
	gc = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	if uint32((gc-13312)&65535) < 41984 {
		u = d
		v = Y
		w = f
		x = Z
		y = 0
		F = o
		z = O
		G = ae
		A = af
		H = ag
		goto a
	}
	goto aR
aU:
	gd = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(d-gd) < 128 {
		B = 0
		goto h
	}
	ge = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(d-ge) < 128 {
		B = 1
		goto h
	}
	gf = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if uint32(d-gf) < 128 {
		B = 2
		goto h
	}
	gg = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(d-gg) < 128 {
		B = 3
		goto h
	}
	gh = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if uint32(d-gh) < 128 {
		B = 4
		goto h
	}
	gi = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if uint32(d-gi) < 128 {
		B = 5
		goto h
	}
	gj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if uint32(d-gj) < 128 {
		B = 6
		goto h
	}
	gk = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if 127 < uint32(d-gk) {
		goto aV
	}
	B = 7
h:
	dz = *(*int32)(unsafe.Add(a, uint32(r+B<<2)))
	dA = int32(*(*int8)(unsafe.Add(a, uint32(b)+75)))
	bU = dA
aW:
	if bU <= 0 {
		goto aX
	}
	aH = bU - 1
aY:
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(e+aH))))
	if gl != B {
		bU = aH
		goto aW
	}
	dB = aH + 1
	if dB != 8 {
		goto aZ
	}
	bV = 0
a0:
	if dA != bV {
		goto a1
	}
	dE = aH
a2:
	*(*uint8)(unsafe.Add(a, uint32(dE+e))) = uint8(B)
	u = d - dz | B<<8 | 57472
	v = Y
	w = B
	x = Z
	y = 1
	F = dz
	z = O
	G = ae
	A = af
	H = ag
	goto a
aS:
	if 25 < uint32((d&65503-65)&65535) {
		goto aU
	}
	goto aT
aV:
	aa = g + 12
	if uint32(d-192) <= 127 {
		goto a3
	}
	if uint32(d-592) < 128 {
		goto a4
	}
	if uint32(d-880) < 128 {
		goto a5
	}
	if uint32(d-1328) < 128 {
		goto a6
	}
	if uint32(d-12352) < 128 {
		goto a7
	}
	if uint32(d-12448) < 128 {
		goto a8
	}
	if uint32(d-65376) < 128 {
		goto a9
	}
	bZ = -1
	if uint32(d) < 128 {
		bC = bZ
		goto q
	}
	if uint32(d-118784) < 12288 {
		goto N
	}
	if uint32(d) < 13312 {
		goto N
	}
	if d&-16384 != 65536 {
		goto ba
	}
N:
	*(*int32)(unsafe.Add(a, uint32(aa))) = d & 130944
	U = int32(uint32(d) >> 7)
b:
	if U < 0 {
		u = d
		v = Y
		w = f
		x = Z
		y = 0
		F = o
		z = O
		G = ae
		A = af
		H = ag
		goto a
	}
	dF = 1
	dG = int32(*(*int8)(unsafe.Add(a, uint32(b)+75)))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(e+dG))))
	dH = dG + dF
	if dH&255 != 8 {
		goto bb
	}
	dI = 0
bc:
	*(*uint8)(unsafe.Add(a, uint32(b)+75)) = uint8(dI)
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(r+b0<<2))) = b1
	b2 = base.I32_extend8_s(b0)
	bD = b + 76
	dJ = int32(*(*int8)(unsafe.Add(a, uint32(b)+75)))
	b3 = dJ
bd:
	if b3 <= 0 {
		goto be
	}
	aI = b3 - 1
bf:
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(bD+aI))))
	if gp != b2&255 {
		b3 = aI
		goto bd
	}
	dK = aI + 1
	if dK != 8 {
		goto bg
	}
	b4 = 0
bh:
	if dJ != b4 {
		goto bi
	}
	dN = aI
bj:
	*(*uint8)(unsafe.Add(a, uint32(dN+bD))) = uint8(b2)
	au = d - b1 | (b0<<16 + 15204352 | U<<8) | 128
	av = Y
	aw = b2
	ax = Z
	ay = dF
	aT = b1
	az = O
	aU = ae
	ai = af
	aV = ag
	goto m
aX:
	aH = 7
	goto aY
aZ:
	bV = dB
	goto a0
a1:
	bW = aH
	bX = bV
	dC = bW
	bh = bX
bk:
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(e+bh))))
	*(*uint8)(unsafe.Add(a, uint32(dC+e))) = uint8(gm)
	dD = bh + 1
	if dD != 8 {
		goto bl
	}
	bY = 0
bm:
	gn = int32(*(*int8)(unsafe.Add(a, uint32(b)+75)))
	if bY != gn {
		bW = bh
		bX = bY
		dC = bW
		bh = bX
		goto bk
	}
	dE = bh
	goto a2
bl:
	bY = dD
	goto bm
a3:
	*(*int32)(unsafe.Add(a, uint32(aa))) = 192
	U = 249
	goto b
a4:
	*(*int32)(unsafe.Add(a, uint32(aa))) = 592
	U = 250
	goto b
a5:
	*(*int32)(unsafe.Add(a, uint32(aa))) = 880
	U = 251
	goto b
a6:
	*(*int32)(unsafe.Add(a, uint32(aa))) = 1328
	U = 252
	goto b
a7:
	*(*int32)(unsafe.Add(a, uint32(aa))) = 12352
	U = 253
	goto b
a8:
	*(*int32)(unsafe.Add(a, uint32(aa))) = 12448
	U = 254
	goto b
a9:
	*(*int32)(unsafe.Add(a, uint32(aa))) = 65376
	U = 255
	goto b
q:
	U = bC
	goto b
ba:
	if d == 65279 {
		bC = bZ
		goto q
	}
	if 8175 < uint32(d-57344) {
		bC = bZ
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = d & 65408
	bC = int32(uint32(d-44032) >> 7)
	goto q
bb:
	dI = dH
	goto bc
be:
	aI = 7
	goto bf
bg:
	b4 = dK
	goto bh
bi:
	b5 = b4
	b6 = aI
	bi = b5
	dL = b6
bn:
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(bD+bi))))
	*(*uint8)(unsafe.Add(a, uint32(dL+bD))) = uint8(gq)
	dM = bi + 1
	if dM != 8 {
		goto bo
	}
	b7 = 0
bp:
	gr = int32(*(*int8)(unsafe.Add(a, uint32(b)+75)))
	if b7 != gr {
		b5 = b7
		b6 = bi
		bi = b5
		dL = b6
		goto bn
	}
	dN = bi
	goto bj
bo:
	b7 = dM
	goto bp
aa:
	a4 = aJ
	a5 = aK
	a6 = aL
	a7 = f
	a8 = aM
	a9 = 0
	goto l
ab:
	aj = aJ
	ak = aK
	al = aL
	am = f
	an = aM
	ao = 0
	ap = 12
	goto g
x:
	if uint32(J) <= uint32(at) {
		goto n
	}
	gE = int32(*(*uint16)(unsafe.Add(a, uint32(at))))
	if gE != aJ&65535 {
		goto n
	}
	if uint32(P-56614080) <= 127 {
		goto bq
	}
	if uint32(P-56614480) < 128 {
		goto br
	}
	if uint32(P-56614768) < 128 {
		goto bs
	}
	if uint32(P-56615216) < 128 {
		goto bt
	}
	if uint32(P-56626240) < 128 {
		goto bu
	}
	if uint32(P-56626336) < 128 {
		goto bv
	}
	if uint32(P-56679264) < 128 {
		goto bw
	}
	if uint32(l) < 128 {
		goto n
	}
	if uint32(P-56732672) < 12288 {
		goto O
	}
	if uint32(l) < 13312 {
		goto O
	}
	if l&-16384 != 65536 {
		goto bx
	}
O:
	d2 = l & 130944
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d2
	Q = d2
	ab = int32(uint32(l) >> 7)
c:
	d4 = int32(*(*int8)(unsafe.Add(a, uint32(b)+75)))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(e+d4))))
	*(*int32)(unsafe.Add(a, uint32(r+bk<<2))) = Q
	d5 = d4 + 1
	if d5&255 != 8 {
		goto by
	}
	cf = 0
bz:
	*(*uint8)(unsafe.Add(a, uint32(b)+75)) = uint8(cf)
	d6 = base.I32_extend8_s(cf)
	cg = d6
bA:
	if cg <= 0 {
		goto bB
	}
	aO = cg - 1
bC:
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(e+aO))))
	if gF != bk {
		cg = aO
		goto bA
	}
	d7 = aO + 1
	if d7 != 8 {
		goto bD
	}
	ch = 0
bE:
	if d6 != ch {
		goto bF
	}
	ea = aO
bG:
	*(*uint8)(unsafe.Add(a, uint32(ea+e))) = uint8(bk)
	aA = l - Q | (ab<<8 + 268304384 | bk<<21) | -251658112
	aB = aL
	aW = bk
	aX = aM
	aY = 1
	bv = Q
	aZ = at
	bw = b9
	aC = bE
	a0 = bF
	goto p
ac:
	gA = int32(*(*uint16)(unsafe.Add(a, uint32(at))))
	if uint32((gA-13312)&65535) < 41984 {
		goto x
	}
	goto ad
af:
	aN = 7
	goto ag
ah:
	cb = dR
	goto ai
aj:
	cc = aN
	cd = cb
	dS = cc
	bj = cd
bH:
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(e+bj))))
	*(*uint8)(unsafe.Add(a, uint32(dS+e))) = uint8(gC)
	dT = bj + 1
	if dT != 8 {
		goto bI
	}
	ce = 0
bJ:
	gD = int32(*(*int8)(unsafe.Add(a, uint32(b)+75)))
	if ce != gD {
		cc = bj
		cd = ce
		dS = cc
		bj = cd
		goto bH
	}
	dU = bj
	goto ak
bI:
	ce = dT
	goto bJ
bq:
	dV = 192
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = dV
	Q = dV
	ab = 249
	goto c
br:
	dW = 592
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = dW
	Q = dW
	ab = 250
	goto c
bs:
	dX = 880
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = dX
	Q = dX
	ab = 251
	goto c
bt:
	dY = 1328
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = dY
	Q = dY
	ab = 252
	goto c
bu:
	dZ = 12352
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = dZ
	Q = dZ
	ab = 253
	goto c
bv:
	d0 = 12448
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d0
	Q = d0
	ab = 254
	goto c
bw:
	d1 = 65376
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d1
	Q = d1
	ab = 255
	goto c
bx:
	if l == 65279 {
		goto n
	}
	if 8175 < uint32(P-56671232) {
		goto n
	}
	d3 = l & 65408
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d3
	Q = d3
	ab = int32(uint32(P-56657920) >> 7)
	goto c
by:
	cf = d5
	goto bz
bB:
	aO = 7
	goto bC
bD:
	ch = d7
	goto bE
bF:
	ci = aO
	cj = ch
	d8 = ci
	bl = cj
bK:
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(e+bl))))
	*(*uint8)(unsafe.Add(a, uint32(d8+e))) = uint8(gG)
	d9 = bl + 1
	if d9 != 8 {
		goto bL
	}
	ck = 0
bM:
	gH = int32(*(*int8)(unsafe.Add(a, uint32(b)+75)))
	if ck != gH {
		ci = bl
		cj = ck
		d8 = ci
		bl = cj
		goto bK
	}
	ea = bl
	goto bG
bL:
	ck = d9
	goto bM
bN:
	aj = c
	ak = j
	al = h
	am = f
	an = i
	ao = n
	ap = 12
	goto g
bO:
	if uint32(c) <= 159 {
		goto bP
	}
	if c == 65279 {
		goto r
	}
	if 65520 <= uint32(c) {
		goto r
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(c-gZ) < 128 {
		t = 0
		goto i
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(c-g0) < 128 {
		t = 1
		goto i
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if uint32(c-g1) < 128 {
		t = 2
		goto i
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(c-g2) < 128 {
		t = 3
		goto i
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if uint32(c-g3) < 128 {
		t = 4
		goto i
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if uint32(c-g4) < 128 {
		t = 5
		goto i
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if uint32(c-g5) < 128 {
		t = 6
		goto i
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if 127 < uint32(c-g6) {
		goto bQ
	}
	t = 7
i:
	br = *(*int32)(unsafe.Add(a, uint32(r+t<<2)))
	if uint32(J) <= uint32(j) {
		goto u
	}
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if uint32(br+127) < uint32(bs) {
		goto v
	}
	if uint32(br) <= uint32(bs) {
		goto u
	}
	if 127 < uint32(bs) {
		goto v
	}
	if 31 < uint32(bs) {
		goto u
	}
	if int32(1)<<(uint(bs)%32)&9729 == 0 {
		goto v
	}
u:
	eN = int32(*(*int8)(unsafe.Add(a, uint32(b)+75)))
	cD = eN
bR:
	if cD <= 0 {
		goto bS
	}
	aR = cD - 1
bT:
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(e+aR))))
	if g7 != t {
		cD = aR
		goto bR
	}
	eO = aR + 1
	if eO != 8 {
		goto bU
	}
	cE = 0
bV:
	if eN != cE {
		goto bW
	}
	eR = aR
bX:
	*(*uint8)(unsafe.Add(a, uint32(eR+e))) = uint8(t)
	u = c - br | t<<8 | 4224
	v = h
	w = t
	x = i
	y = n
	F = br
	z = j
	G = s
	A = p
	H = q
	goto a
av:
	gK = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(k-gK) < 128 {
		E = 0
		goto j
	}
	gL = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(k-gL) < 128 {
		E = 1
		goto j
	}
	gM = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if uint32(k-gM) < 128 {
		E = 2
		goto j
	}
	gN = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(k-gN) < 128 {
		E = 3
		goto j
	}
	gO = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if uint32(k-gO) < 128 {
		E = 4
		goto j
	}
	gP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if uint32(k-gP) < 128 {
		E = 5
		goto j
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if uint32(k-gQ) < 128 {
		E = 6
		goto j
	}
	gR = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if 127 < uint32(k-gR) {
		goto bY
	}
	E = 7
j:
	eo = *(*int32)(unsafe.Add(a, uint32(r+E<<2)))
	ep = int32(*(*int8)(unsafe.Add(a, uint32(b)+75)))
	cs = ep
bZ:
	if cs <= 0 {
		goto b0
	}
	aP = cs - 1
b1:
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(e+aP))))
	if gS != E {
		cs = aP
		goto bZ
	}
	eq = aP + 1
	if eq != 8 {
		goto b2
	}
	ct = 0
b3:
	if ep != ct {
		goto b4
	}
	et = aP
b5:
	*(*uint8)(unsafe.Add(a, uint32(et+e))) = uint8(E)
	u = k - eo | E<<8 | 4224
	v = h
	w = E
	x = i
	y = n
	F = eo
	z = bn
	G = bm
	A = p
	H = q
	goto a
t:
	el = 0
	cr = cq
	em = cp
	goto aw
at:
	if uint32(J) <= uint32(D) {
		a4 = ah
		a5 = D
		a6 = h
		a7 = f
		a8 = i
		a9 = n
		goto l
	}
	if p <= 0 {
		goto b6
	}
	s = bG + 1
	j = D + 2
	c = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	if 95 < uint32((c-32)&65535) {
		goto b7
	}
b8:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(c)
	if h == 0 {
		cp = j
		cq = s
		goto t
	}
	cn = j
	co = s
	goto K
b6:
	aj = ah
	ak = D
	al = h
	am = f
	an = i
	ao = n
	ap = 15
	goto g
b9:
	ej = c - o
	if uint32(ej) <= 127 {
		goto ca
	}
	if c&63488 != 55296 {
		goto bO
	}
	if c&1024 != 0 {
		goto bN
	}
	ah = c
	D = j
	cl = 1
	bG = s
	goto J
cb:
	u = c | 256
	v = h
	w = f
	x = i
	y = n
	F = o
	z = j
	G = s
	A = p
	H = q
	goto a
b7:
	if 31 < uint32(c) {
		goto b9
	}
	if int32(1)<<(uint(c)%32)&9729 == 0 {
		goto cb
	}
	goto b8
ca:
	gI = ej | 128
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(gI)
	if h != 0 {
		cn = j
		co = s
		goto K
	}
	cp = j
	cq = s
	goto t
au:
	aj = ah
	ak = D
	al = h
	am = f
	an = i
	ao = n
	ap = 12
	goto g
bY:
	if uint32(R-56614080) <= 127 {
		goto cc
	}
	if uint32(R-56614480) < 128 {
		goto cd
	}
	if uint32(R-56614768) < 128 {
		goto ce
	}
	if uint32(R-56615216) < 128 {
		goto cf
	}
	if uint32(R-56626240) < 128 {
		goto cg
	}
	if uint32(R-56626336) < 128 {
		goto ch
	}
	if uint32(R-56679264) < 128 {
		goto ci
	}
	if uint32(k) < 128 {
		goto w
	}
	if uint32(R-56732672) < 12288 {
		goto P
	}
	if uint32(k) < 13312 {
		goto P
	}
	if k&-16384 != 65536 {
		goto cj
	}
P:
	eB = k & 130944
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = eB
	S = eB
	ac = int32(uint32(k) >> 7)
d:
	eD = int32(*(*int8)(unsafe.Add(a, uint32(b)+75)))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(e+eD))))
	*(*int32)(unsafe.Add(a, uint32(r+bp<<2))) = S
	eE = eD + 1
	if eE&255 != 8 {
		goto ck
	}
	cx = 0
cl:
	*(*uint8)(unsafe.Add(a, uint32(b)+75)) = uint8(cx)
	eF = base.I32_extend8_s(cx)
	cy = eF
cm:
	if cy <= 0 {
		goto cn
	}
	aQ = cy - 1
co:
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(e+aQ))))
	if gV != bp {
		cy = aQ
		goto cm
	}
	eG = aQ + 1
	if eG != 8 {
		goto cp
	}
	cz = 0
cq:
	if eF != cz {
		goto cr
	}
	eJ = aQ
cs:
	*(*uint8)(unsafe.Add(a, uint32(eJ+e))) = uint8(bp)
	aA = k - S | (ac<<8 - 131072 | bp<<21) | 184549504
	aB = h
	aW = bp
	aX = i
	aY = n
	bv = S
	aZ = bn
	bw = bm
	aC = p
	a0 = q
	goto p
b0:
	aP = 7
	goto b1
b2:
	ct = eq
	goto b3
b4:
	cu = aP
	cv = ct
	er = cu
	bo = cv
ct:
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(e+bo))))
	*(*uint8)(unsafe.Add(a, uint32(er+e))) = uint8(gT)
	es = bo + 1
	if es != 8 {
		goto cu
	}
	cw = 0
cv:
	gU = int32(*(*int8)(unsafe.Add(a, uint32(b)+75)))
	if cw != gU {
		cu = bo
		cv = cw
		er = cu
		bo = cv
		goto ct
	}
	et = bo
	goto b5
cu:
	cw = es
	goto cv
w:
	gY = 15
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(gY)
	eK = 0
	eL = 1
	if h != 0 {
		goto cw
	}
	eM = eK
cx:
	aA = ah<<16 | cm
	aB = eM
	aW = f
	aX = i + eL
	aY = eK
	bv = o
	aZ = bn
	bw = bm
	aC = p - eL
	a0 = q
	goto p
cc:
	eu = 192
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = eu
	S = eu
	ac = 249
	goto d
cd:
	ev = 592
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ev
	S = ev
	ac = 250
	goto d
ce:
	ew = 880
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ew
	S = ew
	ac = 251
	goto d
cf:
	ex = 1328
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ex
	S = ex
	ac = 252
	goto d
cg:
	ey = 12352
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ey
	S = ey
	ac = 253
	goto d
ch:
	ez = 12448
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ez
	S = ez
	ac = 254
	goto d
ci:
	eA = 65376
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = eA
	S = eA
	ac = 255
	goto d
cj:
	if k == 65279 {
		goto w
	}
	if 8175 < uint32(R-56671232) {
		goto w
	}
	eC = k & 65408
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = eC
	S = eC
	ac = int32(uint32(R-56657920) >> 7)
	goto d
ck:
	cx = eE
	goto cl
cn:
	aQ = 7
	goto co
cp:
	cz = eG
	goto cq
cr:
	cA = aQ
	cB = cz
	eH = cA
	bq = cB
cy:
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(e+bq))))
	*(*uint8)(unsafe.Add(a, uint32(eH+e))) = uint8(gW)
	eI = bq + 1
	if eI != 8 {
		goto cz
	}
	cC = 0
cA:
	gX = int32(*(*int8)(unsafe.Add(a, uint32(b)+75)))
	if cC != gX {
		cA = bq
		cB = cC
		eH = cA
		bq = cB
		goto cy
	}
	eJ = bq
	goto cs
cz:
	cC = eI
	goto cA
cw:
	*(*int32)(unsafe.Add(a, uint32(h))) = q
	eM = h + 4
	goto cx
bP:
	u = c&127 | 512
	v = h
	w = f
	x = i
	y = n
	F = o
	z = j
	G = s
	A = p
	H = q
	goto a
r:
	au = c | 917504
	av = h
	aw = f
	ax = i
	ay = n
	aT = o
	az = j
	aU = s
	ai = p
	aV = q
	goto m
bQ:
	ha = *(*int32)(unsafe.Add(a, _consts[112]))
	if uint32(c-ha) < 128 {
		goto cB
	}
	hb = *(*int32)(unsafe.Add(a, _consts[113]))
	if uint32(c-hb) < 128 {
		goto cC
	}
	hc = *(*int32)(unsafe.Add(a, _consts[114]))
	if uint32(c-hc) < 128 {
		goto cD
	}
	hd = *(*int32)(unsafe.Add(a, _consts[115]))
	if uint32(c-hd) < 128 {
		goto cE
	}
	he = *(*int32)(unsafe.Add(a, _consts[116]))
	if uint32(c-he) < 128 {
		goto cF
	}
	hf = *(*int32)(unsafe.Add(a, _consts[117]))
	if uint32(c-hf) < 128 {
		goto cG
	}
	hg = *(*int32)(unsafe.Add(a, _consts[118]))
	if uint32(c-hg) < 128 {
		goto cH
	}
	hh = *(*int32)(unsafe.Add(a, _consts[119]))
	if uint32(c-hh) < 128 {
		goto cI
	}
	eS = -1
cJ:
	V = eS
k:
	if 0 <= V {
		goto cK
	}
	ad = g + 12
	if uint32(c-192) <= 127 {
		goto cL
	}
	if uint32(c-592) < 128 {
		goto cM
	}
	if uint32(c-880) < 128 {
		goto cN
	}
	if uint32(c-1328) < 128 {
		goto cO
	}
	if uint32(c-12352) < 128 {
		goto cP
	}
	if uint32(c-12448) < 128 {
		goto cQ
	}
	if uint32(c-65376) < 128 {
		goto cR
	}
	cI = -1
	if uint32(c) < 128 {
		bH = cI
		goto s
	}
	if uint32(c-118784) < 12288 {
		goto Q
	}
	if uint32(c) < 13312 {
		goto Q
	}
	if c&-16384 != 65536 {
		goto cS
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(ad))) = c & 130944
	W = int32(uint32(c) >> 7)
e:
	if 0 <= W {
		goto cT
	}
	if 41983 < uint32((c-13312)&65535) {
		goto r
	}
	if uint32(j) < uint32(J) {
		goto cU
	}
cV:
	au = c | 983040
	av = h
	aw = f
	ax = i
	ay = 0
	aT = o
	az = j
	aU = s
	ai = p
	aV = q
	goto m
v:
	u = t<<8 + 384 | (c - br)
	v = h
	w = f
	x = i
	y = n
	F = o
	z = j
	G = s
	A = p
	H = q
	goto a
bS:
	aR = 7
	goto bT
bU:
	cE = eO
	goto bV
bW:
	cF = cE
	cG = aR
	bt = cF
	eP = cG
cW:
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(e+bt))))
	*(*uint8)(unsafe.Add(a, uint32(eP+e))) = uint8(g8)
	eQ = bt + 1
	if eQ != 8 {
		goto cX
	}
	cH = 0
cY:
	g9 = int32(*(*int8)(unsafe.Add(a, uint32(b)+75)))
	if cH != g9 {
		cF = cH
		cG = bt
		bt = cF
		eP = cG
		goto cW
	}
	eR = bt
	goto bX
cX:
	cH = eQ
	goto cY
cB:
	V = 0
	goto k
cC:
	V = 1
	goto k
cD:
	V = 2
	goto k
cE:
	V = 3
	goto k
cF:
	V = 4
	goto k
cG:
	V = 5
	goto k
cH:
	V = 6
	goto k
cI:
	eS = 7
	goto cJ
cK:
	hi = *(*int32)(unsafe.Add(a, uint32(V<<2)+uint32(_consts[112])))
	u = V<<8 + 256 | (c - hi)
	v = h
	w = f
	x = i
	y = n
	F = o
	z = j
	G = s
	A = p
	H = q
	goto a
cL:
	*(*int32)(unsafe.Add(a, uint32(ad))) = 192
	W = 249
	goto e
cM:
	*(*int32)(unsafe.Add(a, uint32(ad))) = 592
	W = 250
	goto e
cN:
	*(*int32)(unsafe.Add(a, uint32(ad))) = 880
	W = 251
	goto e
cO:
	*(*int32)(unsafe.Add(a, uint32(ad))) = 1328
	W = 252
	goto e
cP:
	*(*int32)(unsafe.Add(a, uint32(ad))) = 12352
	W = 253
	goto e
cQ:
	*(*int32)(unsafe.Add(a, uint32(ad))) = 12448
	W = 254
	goto e
cR:
	*(*int32)(unsafe.Add(a, uint32(ad))) = 65376
	W = 255
	goto e
s:
	W = bH
	goto e
cS:
	if c == 65279 {
		bH = cI
		goto s
	}
	if 8175 < uint32(c-57344) {
		bH = cI
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = c & 65408
	bH = int32(uint32(c-44032) >> 7)
	goto s
cT:
	eT = int32(*(*int8)(unsafe.Add(a, uint32(b)+75)))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(e+eT))))
	eU = eT + 1
	if eU&255 != 8 {
		goto cZ
	}
	eV = 0
c0:
	*(*uint8)(unsafe.Add(a, uint32(b)+75)) = uint8(eV)
	cK = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(r+cJ<<2))) = cK
	cL = base.I32_extend8_s(cJ)
	bI = b + 76
	eW = int32(*(*int8)(unsafe.Add(a, uint32(b)+75)))
	cM = eW
c1:
	if cM <= 0 {
		goto c2
	}
	aS = cM - 1
c3:
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(bI+aS))))
	if hj != cL&255 {
		cM = aS
		goto c1
	}
	eX = aS + 1
	if eX != 8 {
		goto c4
	}
	cN = 0
c5:
	if eW != cN {
		goto c6
	}
	e0 = aS
c7:
	*(*uint8)(unsafe.Add(a, uint32(e0+bI))) = uint8(cL)
	au = c - cK | (cJ<<16 + 1572864 | W<<8) | 128
	av = h
	aw = cL
	ax = i
	ay = n
	aT = cK
	az = j
	aU = s
	ai = p
	aV = q
	goto m
cZ:
	eV = eU
	goto c0
c2:
	aS = 7
	goto c3
c4:
	cN = eX
	goto c5
c6:
	cO = cN
	cP = aS
	bu = cO
	eY = cP
c8:
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(bI+bu))))
	*(*uint8)(unsafe.Add(a, uint32(eY+bI))) = uint8(hk)
	eZ = bu + 1
	if eZ != 8 {
		goto c9
	}
	cQ = 0
da:
	hl = int32(*(*int8)(unsafe.Add(a, uint32(b)+75)))
	if cQ != hl {
		cO = cQ
		cP = bu
		bu = cO
		eY = cP
		goto c8
	}
	e0 = bu
	goto c7
c9:
	cQ = eZ
	goto da
cU:
	hm = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if 41983 < uint32((hm-13312)&65535) {
		goto r
	}
	goto cV
z:
	*(*uint8)(unsafe.Add(a, uint32(f0))) = uint8(aD)
	goto ao
A:
	hu = int32(uint32(aD) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(c6))) = uint8(hu)
	f0 = c6 + 1
	goto z
B:
	ht = int32(uint32(aD) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(c5))) = uint8(ht)
	c6 = c5 + 1
	goto A
an:
	hs = int32(uint32(aD) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(aq)+76)) = uint8(hs)
	c5 = aq + 77
	goto B
R:
	*(*uint8)(unsafe.Add(a, uint32(da))) = uint8(aE)
	bM = a1
	bN = a2
	bO = da + 1
	bP = a3
	bQ = bL
	bR = 0
	goto o
S:
	*(*int32)(unsafe.Add(a, uint32(c9))) = by
	bM = a1
	bN = a2
	bO = f3
	bP = a3
	bQ = bL
	bR = c9 + 4
	goto o
ap:
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(aE)
	f2 = I + 1
	if X != 0 {
		c9 = X
		f3 = f2
		goto S
	}
	bM = a1
	bN = a2
	bO = f2
	bP = a3
	bQ = bL
	bR = 0
	goto o
T:
	*(*int32)(unsafe.Add(a, uint32(c8))) = by
	*(*uint8)(unsafe.Add(a, uint32(c7))) = uint8(aE)
	c9 = c8 + 4
	f3 = c7 + 1
	goto S
aq:
	hy = int32(uint32(aE) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(hy)
	f1 = I + 1
	if X == 0 {
		da = f1
		goto R
	}
	c7 = f1
	c8 = X
	goto T
ar:
	hv = int32(uint32(aE) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(hv)
	if X != 0 {
		*(*int32)(unsafe.Add(a, uint32(X))) = by
		hx = int32(uint32(aE) >> 8)
		*(*uint8)(unsafe.Add(a, uint32(I)+1)) = uint8(hx)
		c7 = I + 2
		c8 = X + 4
		goto T
	}
	hw = int32(uint32(aE) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(I)+1)) = uint8(hw)
	da = I + 2
	goto R
}
func Fn27234(m *base.Module, l0 int32) {
	a := m.M
	var gh, aO, aP, gi, gj, gk, ct, b, d, bq, cu, gl, gm, gn, gp, A int32
	var gq, gr, gs, gt, aj, br, gu, I, gv, ak, cv, cw, bs, al, am, cx int32
	var cy, cz, gw, cA, gx, cB, J, gy, cC, gz, cD, K, gA, cE, bt, bu int32
	var gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, cF, cG int32
	var aQ, cH, an, gP, cI, gQ, bv, cJ, gR, bw, gS, gT, gU, cK, L, ao int32
	var u, bx, cL, by, cM, aR, cN, bz, cO, aS, cP, cQ, bA, cR, aT, cS int32
	var B, v, C, ap, gV, aU, aV, bB, bC, cT, bD, cU, cV, bE, aq, ar int32
	var as, U, V, W, aW, aX, cW, cX, bF, cY, cZ, c0, aY, aZ, gW, gX int32
	var gY, gZ, bG, g0, g1, g2, c1, g3, c2, g4, c3, g5, c4, g6, g7, g8 int32
	var D, g9, c5, c6, ha, hb, hc, c7, hd, he, hf, c8, hg, hh, hi, c9 int32
	var hj, hk, hl, da, hm, hn, ho, db, hp, hq, hr, hs, ht, dc, hu, hv int32
	var hw, hx, o, hy, hz, hA, hB, bH, hC, hD, hE, hF, dd, hG, hH, de int32
	var hI, hJ, df, hK, dg, hL, dh, hM, h, di, hN, dj, dk, dl, hO, f int32
	var dm, hP, hQ, bI, k, at, dn, do, dp, hR, dq, dr, hS, ds, X, hT int32
	var dt, bJ, hU, du, a0, hV, hW, dv, au, p, dw, dx, dy, dz, bK, w int32
	var dA, dB, dC, a1, dD, av, hX, dE, hY, bL, hZ, h0, h1, h2, h3, h4 int32
	var h5, h6, h7, h8, h9, ia, ib, ic, id, dF, ie, bM, ig, ih, ii, dG int32
	var ij, ik, il, im, in, io, ip, iq, ir, is, it, iu, iv, dH, dI, dJ int32
	var dK, iw, r, ix, iy, a2, iz, dL, iA, iB, iC, bN, bO, dM, iD, iE int32
	var iF, dN, iG, iH, iI, g, iJ, dO, iK, iL, bP, l, aw, dP, dQ, dR int32
	var iM, dS, dT, iN, dU, Y, iO, dV, bQ, iP, dW, a3, iQ, iR, dX, ax int32
	var s, dY, dZ, d0, a4, bR, d1, iS, iT, iU, iV, d2, a5, iW, iX, bS int32
	var iY, iZ, i0, i1, bT, d3, Z, i2, i3, i4, d4, i5, bU, d5, a6, d6 int32
	var i6, i7, a7, i8, i9, ja, d7, d8, d9, x, ea, jb, j, bV, jc, jd int32
	var je, ay, c, eb, jf, ec, a8, aa, jg, ed, ee, bW, ef, eg, bX, eh int32
	var ei, bY, ej, N, ab, a9, ek, el, em, bZ, en, eo, b0, ba, ep, b1 int32
	var bb, bc, b2, eq, er, es, et, b3, eu, jh, ev, t, az, ew, ex, ey int32
	var ji, ez, eA, jj, eB, ac, jk, eC, b4, jl, eD, bd, jm, jn, eE, aA int32
	var O, eF, eG, jo, jp, eH, eI, eJ, aB, eK, q, b5, P, aC, eL, eM int32
	var jq, eN, ad, jr, eO, b6, js, eP, be, jt, ju, aD, n, jv, eQ, eR int32
	var eS, b7, eT, eU, eV, b8, eW, b9, eX, ca, eY, eZ, Q, ae, bf, e0 int32
	var e1, e2, cb, e3, e4, cc, bg, e5, cd, bh, bi, ce, e6, e7, e8, e9 int32
	var jw, fa, fb, fc, jx, jy, fd, fe, jz, E, ff, fg, cf, fh, fi, aE int32
	var fj, bj, aF, fk, cg, af, ch, jA, ci, fl, jB, fm, fn, jC, fo, cj int32
	var fp, jD, fq, fr, jE, jF, fs, ft, fu, jG, ck, cl, fv, jH, cm, aG int32
	var fw, fx, jI, jJ, fy, jK, fz, jL, jM, jN, jO, jP, jQ, jR, cn, fA int32
	var jS, R, fB, jT, fC, jU, e, y, aH, fD, fE, fF, jV, fG, fH, jW int32
	var fI, ag, jX, fJ, co, jY, fK, bk, jZ, j0, fL, aI, S, bl, cp, bm int32
	var fM, T, F, j1, cq, G, j2, fN, fO, fP, j3, fQ, fR, j4, fS, ah int32
	var j5, fT, cr, j6, fU, bn, j7, j8, fV, cs, aJ, H, j9, ka, fW, fX int32
	var fY, fZ, f0, ai, kb, bo, f1, f2, f3, kc, kd, bp, ke, kf, kg, f4 int32
	var f5, aK, kh, f6, ki, kj, aL, aM, kk, f7, f8, f9, kl, km, kn, ko int32
	var kp, kq, kr, ks, kt, ku, kv, kw, kx, ky, kz, kA, kB, kC, kD, ga int32
	var kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN, kO, gb, aN, kP, kQ, kR int32
	var gc, i, gd, ge, gf, gg int32
	var z, kS, kT int64
	_, _ = gX, ig
	gh = m.G0
	aO = gh - 160
	m.G0 = aO
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+640))
	*(*int32)(unsafe.Add(a, uint32(l0)+644)) = aP
	gi = *(*int32)(unsafe.Add(a, uint32(l0)+648))
	if aP < gi {
		goto aq
	}
	ct = -1
ar:
	if ct != 0 {
		i = aO
		goto c
	}
	b = l0
	d = aO
	bq = l0 + 740
	cu = l0 + 724
	gl = l0 + 568
	gm = l0 + 228
as:
	gn = Fn27219(m, d+140, 4, b)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	if gn != 0 {
		i = d
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+140))
	if A <= 3 {
		goto at
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+147)))
	br = base.I32_extend8_s(aj)
	if uint32(A) < 30001 {
		goto P
	}
	switch aj - 65 {
	case 0, 3, 4, 13, 19, 21, 35, 51:
		goto P
	default:
	}
	Fn27235(m, b, br, A)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	i = d
c:
	m.G0 = i + 160
	return
aq:
	*(*int32)(unsafe.Add(a, uint32(l0)+644)) = aP + 1
	gj = *(*int32)(unsafe.Add(a, uint32(l0)+632))
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(gj+aP))))
	*(*uint8)(unsafe.Add(a, uint32(aO+147))) = uint8(gk)
	ct = 0
	goto ar
au:
	i = d
	goto c
a:
	return
at:
	gq = int32(*(*int8)(unsafe.Add(a, uint32(d)+147)))
	*(*int32)(unsafe.Add(a, uint32(d))) = gq
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = A
	Fn27228(m, b, 8958154, d)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	Fn27148(m, b)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 2
	Fn27109(m, b, 1)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 1
	i = d
	goto c
P:
	I = A - 4
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = I
	gv = *(*int32)(unsafe.Add(a, uint32(b)+648))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+644))
	if gv-ak < I {
		goto av
	}
	switch aj - 65 {
	case 0:
		goto aw
	default:
	case 13:
		goto ax
	}
	gH = *(*int32)(unsafe.Add(a, uint32(b)+260))
	switch gH {
	case 0:
		goto ay
	case 1:
		goto az
	default:
		i = d
		goto c
	}
av:
	cv = ak + I
	cw = 0
	bs = *(*int32)(unsafe.Add(a, uint32(b)+636))
	if uint32(cv) <= uint32(bs) {
		bt = cw
		goto B
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+640))
	am = cv - al
	cx = *(*int32)(unsafe.Add(a, uint32(b)+648))
	if al < cx {
		goto aA
	}
	*(*int64)(unsafe.Add(a, uint32(b)+644)) = 0
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = 0
aC:
	if uint32(am) <= uint32(bs) {
		bt = cw
		goto B
	}
	cB = bs
aD:
	J = cB << 1
	if 0 < J {
		goto aE
	}
aF:
	if uint32(J) < uint32(am) {
		goto C
	}
	if J <= 0 {
		goto C
	}
	gy = *(*int32)(unsafe.Add(a, uint32(b)+632))
	cC = Fn28047(m, gy, J)
	a = m.M
	if cC == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+636)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+632)) = cC
	bu = 0
Q:
	if bu == 0 {
		i = d
		goto c
	}
	Fn27148(m, b)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 2
	Fn27109(m, b, 1)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 1
	i = d
	goto c
B:
	bu = bt
	goto Q
aA:
	if al <= 0 {
		goto aC
	}
	cy = cx - al
	if cy != 0 {
		goto aG
	}
aH:
	gw = *(*int32)(unsafe.Add(a, uint32(b)+648))
	cA = *(*int32)(unsafe.Add(a, uint32(b)+640))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = gw - cA
	gx = *(*int32)(unsafe.Add(a, uint32(b)+644))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = gx - cA
	goto aB
aG:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+632))
	base.MemoryCopy(m, cz, al+cz, cy)
	goto aH
aE:
	if uint32(J) < uint32(am) {
		cB = J
		goto aD
	}
	goto aF
C:
	gz = *(*int32)(unsafe.Add(a, uint32(b)+636))
	cD = gz
aI:
	K = cD - -8192
	if 0 < K {
		goto aJ
	}
aK:
	if uint32(K) < uint32(am) {
		goto D
	}
	if K <= 0 {
		goto D
	}
	gA = *(*int32)(unsafe.Add(a, uint32(b)+632))
	cE = Fn28047(m, gA, K)
	a = m.M
	if cE == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+636)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+632)) = cE
	bu = 0
	goto Q
aJ:
	if uint32(K) < uint32(am) {
		cD = K
		goto aI
	}
	goto aK
D:
	Fn27260(m, b+724, 9315895)
	a = m.M
	bt = -1
	goto B
b:
	ga = *(*int32)(unsafe.Add(a, uint32(b)+644))
	kE = *(*int32)(unsafe.Add(a, uint32(b)+640))
	kF = *(*int32)(unsafe.Add(a, uint32(d)+140))
	if ga == kE+kF+5 {
		goto aL
	}
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+684)))
	if kI == 1 {
		goto aM
	}
aN:
	kK = int32(*(*int8)(unsafe.Add(a, uint32(d)+147)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = kK
	Fn27228(m, b, 9284332, d+16)
	a = m.M
	kL = m.ExcPending
	if kL != 0 {
		goto a
	}
	Fn27148(m, b)
	a = m.M
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 2
	kN = *(*int32)(unsafe.Add(a, uint32(d)+140))
	kO = *(*int32)(unsafe.Add(a, uint32(b)+640))
	gb = kN + kO + 5
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = gb
	aN = gb
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = aN
	kP = *(*int32)(unsafe.Add(a, uint32(b)+648))
	if aN < kP {
		goto aP
	}
	gc = -1
aQ:
	if gc == 0 {
		goto as
	}
	goto au
ax:
	gF = Fn27237(m, b, 0)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	if gF == 0 {
		goto b
	}
	i = d
	goto c
aw:
	gD = Fn27236(m, b)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	if gD == 0 {
		goto b
	}
	i = d
	goto c
az:
	switch aj - 49 {
	case 0:
		goto aR
	case 1, 50:
		goto b
	case 2:
		goto aS
	default:
	case 18:
		goto aT
	case 19:
		goto aU
	case 20:
		goto aV
	case 22:
		goto aW
	case 23:
		goto aX
	case 24:
		goto aY
	case 26:
		goto aZ
	case 34:
		goto a0
	case 35:
		goto a1
	case 38:
		goto a2
	case 41:
		goto a3
	case 51:
		goto a4
	case 61:
		goto a5
	case 67:
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = br
	Fn27228(m, b, 9284200, d+32)
	a = m.M
	kA = m.ExcPending
	if kA != 0 {
		goto a
	}
	Fn27148(m, b)
	a = m.M
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 2
	kC = *(*int32)(unsafe.Add(a, uint32(b)+644))
	kD = *(*int32)(unsafe.Add(a, uint32(d)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = kC + kD
	goto b
ay:
	switch aj - 69 {
	case 0:
		goto a7
	default:
	case 14:
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = br
	Fn27145(m, gm, 8835991, d+128)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	gN = *(*int32)(unsafe.Add(a, uint32(b)+644))
	gO = *(*int32)(unsafe.Add(a, uint32(d)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = gN + gO
	goto b
a8:
	gK = Fn27238(m, b)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	if gK == 0 {
		goto b
	}
	i = d
	goto c
a7:
	gI = Fn27237(m, b, 0)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	if gI == 0 {
		goto b
	}
	i = d
	goto c
E:
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = ak + I
	goto b
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = ak + I
	goto b
a2:
	ky = Fn27239(m, b, 8)
	a = m.M
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
	if ky != 0 {
		i = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 6
	goto b
aX:
	kw = Fn27239(m, b, 3)
	a = m.M
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
	if kw != 0 {
		i = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 5
	goto b
aW:
	ku = Fn27239(m, b, 4)
	a = m.M
	kv = m.ExcPending
	if kv != 0 {
		goto a
	}
	if ku != 0 {
		i = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 4
	goto b
aU:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if bT != 0 {
		goto a9
	}
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+684)))
	if kp != 0 {
		goto E
	}
ba:
	Fn27228(m, b, 9239404, 0)
	a = m.M
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
	Fn27148(m, b)
	a = m.M
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	ks = *(*int32)(unsafe.Add(a, uint32(b)+644))
	kt = *(*int32)(unsafe.Add(a, uint32(d)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = ks + kt
	goto b
a6:
	g = Fn27140(m, b, 1)
	a = m.M
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	if g == 0 {
		goto bb
	}
	dO = g + 20
	iK = Fn27219(m, dO, 2, b)
	a = m.M
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	if iK != 0 {
		a5 = 8849461
		goto F
	}
	bP = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 0 < bP {
		goto bc
	}
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = g
	goto b
a5:
	dM = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if dM == 0 {
		goto b
	}
	iD = *(*int32)(unsafe.Add(a, uint32(dM)))
	if iD != 3 {
		goto b
	}
	iE = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if iE != 0 {
		goto G
	}
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+684)))
	if iF != 0 {
		goto G
	}
	dN = Fn27140(m, b, 1)
	a = m.M
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = dN
	if dN != 0 {
		goto G
	}
	Fn27228(m, b, 8397351, 0)
	a = m.M
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	Fn27148(m, b)
	a = m.M
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 2
	goto b
a1:
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+684)))
	if hJ == 0 {
		goto be
	}
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = ak + I
	goto b
aZ:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+576))
	if dc != 0 {
		goto bg
	}
bh:
	hu = Fn27219(m, gl, 4, b)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	if hu != 0 {
		i = d
		goto c
	}
	hw = *(*int32)(unsafe.Add(a, uint32(b)+640))
	hx = *(*int32)(unsafe.Add(a, uint32(b)+644))
	o = A + (hw - hx) + 1
	if o == 4 {
		goto R
	}
	hy = *(*int32)(unsafe.Add(a, uint32(b)+464))
	if hy == 196608 {
		goto bi
	}
	if o <= 3 {
		goto bj
	}
	if uint32(o) < 257 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = o
	Fn27228(m, b, 9232761, d+80)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
H:
	Fn27148(m, b)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 2
	Fn27109(m, b, 1)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 1
	goto b
a0:
	hs = Fn27238(m, b)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	if hs == 0 {
		goto b
	}
	i = d
	goto c
aS:
	da = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if da == 0 {
		goto b
	}
	hm = *(*int32)(unsafe.Add(a, uint32(da)))
	if hm != 5 {
		goto b
	}
	hn = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if hn != 0 {
		goto I
	}
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(b)+684)))
	if ho != 0 {
		goto I
	}
	db = Fn27140(m, b, 1)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = db
	if db != 0 {
		goto I
	}
	Fn27228(m, b, 8397351, 0)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	Fn27148(m, b)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 2
	goto b
aR:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if c8 == 0 {
		goto b
	}
	hg = *(*int32)(unsafe.Add(a, uint32(c8)))
	if hg != 2 {
		goto b
	}
	hh = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if hh != 0 {
		goto J
	}
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+684)))
	if hi != 0 {
		goto J
	}
	c9 = Fn27140(m, b, 1)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = c9
	if c9 != 0 {
		goto J
	}
	Fn27228(m, b, 8397351, 0)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	Fn27148(m, b)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 2
	goto b
aY:
	hb = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if hb != 0 {
		goto K
	}
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+684)))
	if hc != 0 {
		goto K
	}
	c7 = Fn27140(m, b, 0)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = c7
	if c7 != 0 {
		goto K
	}
	Fn27228(m, b, 8397351, 0)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	Fn27148(m, b)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 2
	goto b
a3:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+644))
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+648))
	if bG < g0 {
		goto bk
	}
	c1 = -1
bl:
	if c1 != 0 {
		i = d
		goto c
	}
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+156)))
	c2 = (g3 - 69) & 255
	if uint32(c2) < 16 {
		goto bm
	}
	c3 = 4
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = c3
	g5 = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if g5 != 0 {
		goto bo
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if D == 0 {
		goto S
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if g9 == 4 {
		goto S
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = c5
	if c5 == 0 {
		goto bp
	}
bq:
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 0
	c6 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if c6 != 0 {
		goto br
	}
bs:
	ha = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = ha
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = D
S:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 0
	goto b
aV:
	gY = Fn27237(m, b, 1)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	if gY != 0 {
		i = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 2
	goto b
aT:
	cF = -1
	cG = *(*int32)(unsafe.Add(a, uint32(b)+648))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+644))
	if cG <= aQ {
		bv = cF
		goto T
	}
	cH = *(*int32)(unsafe.Add(a, uint32(b)+632))
	an = 0
bt:
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(an+(cH+aQ)))))
	if gP != 0 {
		goto bu
	}
	Fn27256(m, bq)
	a = m.M
	gQ = *(*int32)(unsafe.Add(a, uint32(b)+644))
	Fn27261(m, bq, cH+gQ, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = an + aQ + 1
	bv = 0
T:
	if bv != 0 {
		i = d
		goto c
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if cJ != 0 {
		L = cJ
		goto U
	}
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+684)))
	if gR != 0 {
		goto V
	}
	bw = Fn27140(m, b, 1)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = bw
	if bw != 0 {
		L = bw
		goto U
	}
	Fn27228(m, b, 8397351, 0)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	Fn27148(m, b)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if cK == 0 {
		goto V
	}
	L = cK
U:
	ao = L + 32
	u = *(*int32)(unsafe.Add(a, uint32(bq)))
	bx = 63
	if (ao^u)&3 != 0 {
		goto bv
	}
	if u&3 == 0 {
		goto bw
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(cL)
	if cL == 0 {
		goto bx
	}
	by = L + 33
	cM = 62
	aR = u + 1
	if aR&3 == 0 {
		B = by
		v = aR
		C = cM
		ap = 1
		goto k
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	*(*uint8)(unsafe.Add(a, uint32(by))) = uint8(cN)
	if cN == 0 {
		U = by
		V = aR
		W = cM
		goto f
	}
	bz = L + 34
	cO = 61
	aS = u + 2
	if aS&3 == 0 {
		B = bz
		v = aS
		C = cO
		ap = 1
		goto k
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	*(*uint8)(unsafe.Add(a, uint32(bz))) = uint8(cP)
	if cP == 0 {
		U = bz
		V = aS
		W = cO
		goto f
	}
	cQ = 3
	bA = L + 35
	cR = 60
	aT = u + cQ
	if aT&cQ == 0 {
		B = bA
		v = aT
		C = cR
		ap = 1
		goto k
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	*(*uint8)(unsafe.Add(a, uint32(bA))) = uint8(cS)
	if cS == 0 {
		U = bA
		V = aT
		W = cR
		goto f
	}
	B = L + 36
	v = u + 4
	C = 59
	ap = 1
k:
	if ap == 0 {
		aY = B
		aZ = v
		goto L
	}
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if gV == 0 {
		aq = B
		ar = v
		as = C
		goto M
	}
	if uint32(C) < 4 {
		aq = B
		ar = v
		as = C
		goto M
	}
	aU = B
	aV = v
	bB = C
by:
	bC = *(*int32)(unsafe.Add(a, uint32(aV)))
	cT = -2139062144
	if (16843008-bC|bC)&cT != cT {
		U = aU
		V = aV
		W = bB
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bC
	bD = 4
	cU = aU + bD
	cV = aV + bD
	bE = bB - bD
	if 3 < uint32(bE) {
		aU = cU
		aV = cV
		bB = bE
		goto by
	}
	aq = cU
	ar = cV
	as = bE
M:
	if as == 0 {
		aY = aq
		aZ = ar
		goto L
	}
	U = aq
	V = ar
	W = as
f:
	aW = U
	aX = V
	cW = W
bz:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	*(*uint8)(unsafe.Add(a, uint32(aW))) = uint8(cX)
	if cX == 0 {
		aY = aW
		aZ = aX
		goto L
	}
	bF = 1
	cY = aW + bF
	cZ = aX + bF
	c0 = cW - bF
	if c0 != 0 {
		aW = cY
		aX = cZ
		cW = c0
		goto bz
	}
	aY = cY
	aZ = cZ
L:
	gW = 0
	*(*uint8)(unsafe.Add(a, uint32(aY))) = uint8(gW)
	gX = Fn28022(m, aZ)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 2
	goto b
bu:
	cI = an + 1
	if cG-aQ != cI {
		an = cI
		goto bt
	}
	bv = cF
	goto T
bv:
	aq = ao
	ar = u
	as = bx
	goto M
bw:
	B = ao
	v = u
	C = bx
	ap = 1
	goto k
bx:
	U = ao
	V = u
	W = bx
	goto f
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = bG + 1
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+632))
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(g1+bG))))
	*(*uint8)(unsafe.Add(a, uint32(d+156))) = uint8(g2)
	c1 = 0
	goto bl
bm:
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(c2)+uint32(_consts[120]))))
	c3 = g4
	goto bn
bo:
	c4 = Fn27140(m, b, 10)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = c4
	if c4 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+260)) = 2
		*(*int32)(unsafe.Add(a, uint32(b)+276)) = 1
		goto b
	}
	Fn27228(m, b, 8397351, 0)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	Fn27148(m, b)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	goto b
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 0
	goto bq
br:
	Fn28045(m, c6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = 0
	goto bs
bg:
	Fn28045(m, dc)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+572)) = 0
	goto bh
bA:
	hF = *(*int32)(unsafe.Add(a, uint32(b)+648))
	dd = *(*int32)(unsafe.Add(a, uint32(b)+644))
	if uint32(o) <= uint32(hF-dd) {
		goto bB
	}
	de = -1
bC:
	if de != 0 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = o
	goto b
R:
	bH = Fn28044(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = bH
	if bH != 0 {
		goto bA
	}
	Fn27228(m, b, 8397351, 0)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	goto H
bi:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = o
	Fn27228(m, b, 9232958, d+48)
	a = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	goto H
bj:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = o
	Fn27228(m, b, 9232860, d - -64)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	goto H
bB:
	if o != 0 {
		goto bE
	}
bF:
	hH = *(*int32)(unsafe.Add(a, uint32(b)+644))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = hH + o
	de = 0
	goto bC
bE:
	hG = *(*int32)(unsafe.Add(a, uint32(b)+632))
	base.MemoryCopy(m, bH, hG+dd, o)
	goto bF
bD:
	hI = *(*int32)(unsafe.Add(a, uint32(b)+576))
	Fn28045(m, hI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = 0
	i = d
	goto c
W:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 2
	i = d
	goto c
X:
	dh = 0
	hM = m.G0
	h = hM - 32
	m.G0 = h
	di = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if di == dh {
		goto Y
	}
	hN = *(*int32)(unsafe.Add(a, uint32(di)))
	if hN == 3 {
		goto Y
	}
	dk = 2
bG:
	dl = Fn27140(m, b, dk)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	if dl != 0 {
		f = dl
		goto Z
	}
	a2 = dh
aa:
	Fn27147(m, b)
	a = m.M
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	if a2 != 0 {
		goto bH
	}
	dL = 8471874
bI:
	*(*int32)(unsafe.Add(a, uint32(h))) = dL
	Fn27259(m, b+724, 9315432, h)
	a = m.M
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	Fn27148(m, b)
	a = m.M
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	iC = *(*int32)(unsafe.Add(a, uint32(b)+640))
	bN = I + iC + 5
	bO = 644
ab:
	*(*int32)(unsafe.Add(a, uint32(b+bO))) = bN
bJ:
	m.G0 = h + 32
	goto b
bK:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if dg == 0 {
		goto W
	}
	hL = *(*int32)(unsafe.Add(a, uint32(dg)))
	if hL != 3 {
		goto W
	}
	goto X
be:
	df = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if df == 0 {
		goto X
	}
	hK = *(*int32)(unsafe.Add(a, uint32(df)+28))
	if hK != 7 {
		goto bK
	}
	goto bf
Z:
	dm = f + 4
	hP = Fn27219(m, dm, 2, b)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	if hP != 0 {
		goto bL
	}
	bI = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 0 < bI {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(f)+96)) = 0
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = f
	dI = 2
	dJ = 260
	dK = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if dK == 0 {
		bN = dI
		bO = dJ
		goto ab
	}
	iw = *(*int32)(unsafe.Add(a, uint32(dK)))
	if iw != 3 {
		goto bJ
	}
	bN = dI
	bO = dJ
	goto ab
Y:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if dj != 0 {
		f = dj
		goto Z
	}
	dk = 1
	goto bG
d:
	ix = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if f == ix {
		a2 = r
		goto aa
	}
	Fn27143(m, f)
	a = m.M
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	a2 = r
	goto aa
bL:
	r = 8849494
	goto d
bM:
	k = bI * 28
	at = 0
	if f == at {
		au = at
		goto l
	}
	if k == 0 {
		goto bO
	}
	dn = *(*int32)(unsafe.Add(a, uint32(f)+148))
	do = base.I32_rem_s(dn, int32(8))
	if do == 0 {
		goto bP
	}
	dp = 8 - do
	*(*int32)(unsafe.Add(a, uint32(f)+148)) = dp + dn
	hR = *(*int32)(unsafe.Add(a, uint32(f)+152))
	*(*int32)(unsafe.Add(a, uint32(f)+152)) = hR - dp
bP:
	dq = *(*int32)(unsafe.Add(a, uint32(f)+152))
	if uint32(k) <= uint32(dq) {
		goto bQ
	}
	if 1024 <= uint32(k) {
		goto bR
	}
	a0 = Fn28044(m, 2048)
	a = m.M
	if a0 == 0 {
		au = at
		goto l
	}
	hV = *(*int32)(unsafe.Add(a, uint32(f)+144))
	*(*int32)(unsafe.Add(a, uint32(f)+144)) = a0
	*(*int32)(unsafe.Add(a, uint32(a0))) = hV
	hW = *(*int32)(unsafe.Add(a, uint32(f)+156))
	*(*int32)(unsafe.Add(a, uint32(f)+156)) = hW + 2048
	*(*int32)(unsafe.Add(a, uint32(f)+152)) = 2040 - k
	dv = 8
	*(*int32)(unsafe.Add(a, uint32(f)+148)) = dv + k
	au = dv + a0
l:
	p = au
m:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = p
	if p == 0 {
		goto bS
	}
	if 1024 < uint32(k) {
		goto ac
	}
	if p&3 != 0 {
		goto ac
	}
	if k == 0 {
		goto n
	}
	dw = p + k
	dx = p + 4
	if uint32(dx) < uint32(dw) {
		goto bT
	}
	dy = dx
bU:
	dz = (p^-1+dy)&-4 + 4
	if dz == 0 {
		goto n
	}
	base.MemoryFill(m, p, int32(0), dz)
n:
	*(*int32)(unsafe.Add(a, uint32(f)+96)) = 1
	bK = b + 740
	w = 0
	dA = bI
bV:
	dB = -1
	dC = *(*int32)(unsafe.Add(a, uint32(b)+648))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+644))
	if dC <= a1 {
		bL = dB
		goto ad
	}
	dD = *(*int32)(unsafe.Add(a, uint32(b)+632))
	av = 0
bW:
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(av+(dD+a1)))))
	if hX != 0 {
		goto bX
	}
	Fn27256(m, bK)
	a = m.M
	hY = *(*int32)(unsafe.Add(a, uint32(b)+644))
	Fn27261(m, bK, dD+hY, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = av + a1 + 1
	bL = 0
ad:
	if bL != 0 {
		goto bY
	}
	hZ = Fn27219(m, h+28, 4, b)
	a = m.M
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	if hZ != 0 {
		goto bZ
	}
	h1 = Fn27219(m, h+24, 2, b)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	if h1 != 0 {
		goto b0
	}
	h3 = Fn27219(m, h+20, 4, b)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	if h3 != 0 {
		goto b1
	}
	h5 = Fn27219(m, h+16, 2, b)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	if h5 != 0 {
		goto b2
	}
	h7 = Fn27219(m, h+12, 4, b)
	a = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	if h7 != 0 {
		goto b3
	}
	h9 = Fn27219(m, h+8, 2, b)
	a = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	if h9 != 0 {
		goto b4
	}
	ib = int32(*(*int16)(unsafe.Add(a, uint32(h)+24)))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = ib
	ic = int32(*(*int16)(unsafe.Add(a, uint32(h)+16)))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ic
	id = int32(*(*int16)(unsafe.Add(a, uint32(h)+8)))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = id
	dF = *(*int32)(unsafe.Add(a, uint32(bK)))
	ie = Fn28022(m, dF)
	a = m.M
	bM = Fn27141(m, f, ie+1, 0)
	a = m.M
	if bM != 0 {
		goto b5
	}
b6:
	ih = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(ih+w))) = bM
	ii = *(*int32)(unsafe.Add(a, uint32(f)+8))
	dG = ii + w
	ij = *(*int32)(unsafe.Add(a, uint32(dG)))
	if ij == 0 {
		goto b7
	}
	ik = *(*int32)(unsafe.Add(a, uint32(h)+28))
	*(*int32)(unsafe.Add(a, uint32(dG+4))) = ik
	il = *(*int32)(unsafe.Add(a, uint32(f)+8))
	im = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(il+w+8))) = im
	in = *(*int32)(unsafe.Add(a, uint32(f)+8))
	io = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(in+w+12))) = io
	ip = *(*int32)(unsafe.Add(a, uint32(f)+8))
	iq = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(ip+w+16))) = iq
	ir = *(*int32)(unsafe.Add(a, uint32(f)+8))
	is = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(ir+w+20))) = is
	it = *(*int32)(unsafe.Add(a, uint32(f)+8))
	iu = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(it+w+24))) = iu
	iv = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if iv != 1 {
		goto b8
	}
b9:
	dH = dA - 1
	if dH != 0 {
		w = w + 28
		dA = dH
		goto bV
	}
	goto bN
bO:
	p = f + 140
	goto m
bQ:
	*(*int32)(unsafe.Add(a, uint32(f)+152)) = dq - k
	dr = *(*int32)(unsafe.Add(a, uint32(f)+148))
	*(*int32)(unsafe.Add(a, uint32(f)+148)) = dr + k
	hS = *(*int32)(unsafe.Add(a, uint32(f)+144))
	p = dr + hS
	goto m
bR:
	if 4294967287 < uint32(k) {
		au = at
		goto l
	}
	ds = k + 8
	X = Fn28044(m, ds)
	a = m.M
	if X == 0 {
		au = at
		goto l
	}
	hT = *(*int32)(unsafe.Add(a, uint32(f)+156))
	*(*int32)(unsafe.Add(a, uint32(f)+156)) = hT + ds
	dt = X + 8
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+144))
	if bJ == 0 {
		du = 0
		*(*int32)(unsafe.Add(a, uint32(f)+152)) = du
		*(*int32)(unsafe.Add(a, uint32(f)+144)) = X
		*(*int32)(unsafe.Add(a, uint32(X))) = du
		p = dt
		goto m
	}
	hU = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(X))) = hU
	*(*int32)(unsafe.Add(a, uint32(bJ))) = X
	p = dt
	goto m
bS:
	r = 0
	goto d
ac:
	if k == 0 {
		goto n
	}
	base.MemoryFill(m, p, int32(0), k)
	goto n
bT:
	dy = dw
	goto bU
bX:
	dE = av + 1
	if dC-a1 != dE {
		av = dE
		goto bW
	}
	bL = dB
	goto ad
bY:
	r = 8849494
	goto d
bZ:
	r = 8849494
	goto d
b0:
	r = 8849494
	goto d
b1:
	r = 8849494
	goto d
b2:
	r = 8849494
	goto d
b3:
	r = 8849494
	goto d
b4:
	r = 8849494
	goto d
b5:
	ig = Fn28016(m, bM, dF)
	a = m.M
	goto b6
b7:
	r = 0
	goto d
b8:
	*(*int32)(unsafe.Add(a, uint32(f)+96)) = 0
	goto b9
bH:
	dL = a2
	goto bI
N:
	Fn27147(m, b)
	a = m.M
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = bS
	Fn27259(m, cu, 9315432, d+96)
	a = m.M
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	Fn27148(m, b)
	a = m.M
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(b)+640))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = A + i1 + 1
	goto b
bb:
	bS = 8397351
	goto N
F:
	iW = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if g == iW {
		bS = a5
		goto N
	}
	Fn27143(m, g)
	a = m.M
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	bS = a5
	goto N
ca:
	a5 = 8849461
	goto F
bc:
	l = bP << 2
	aw = 0
	if g == aw {
		ax = aw
		goto o
	}
	if l == 0 {
		goto cb
	}
	dP = *(*int32)(unsafe.Add(a, uint32(g)+148))
	dQ = base.I32_rem_s(dP, int32(8))
	if dQ == 0 {
		goto cc
	}
	dR = 8 - dQ
	*(*int32)(unsafe.Add(a, uint32(g)+148)) = dR + dP
	iM = *(*int32)(unsafe.Add(a, uint32(g)+152))
	*(*int32)(unsafe.Add(a, uint32(g)+152)) = iM - dR
cc:
	dS = *(*int32)(unsafe.Add(a, uint32(g)+152))
	if uint32(l) <= uint32(dS) {
		goto cd
	}
	if 1024 <= uint32(l) {
		goto ce
	}
	a3 = Fn28044(m, 2048)
	a = m.M
	if a3 == 0 {
		ax = aw
		goto o
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(g)+144))
	*(*int32)(unsafe.Add(a, uint32(g)+144)) = a3
	*(*int32)(unsafe.Add(a, uint32(a3))) = iQ
	iR = *(*int32)(unsafe.Add(a, uint32(g)+156))
	*(*int32)(unsafe.Add(a, uint32(g)+156)) = iR + 2048
	*(*int32)(unsafe.Add(a, uint32(g)+152)) = 2040 - l
	dX = 8
	*(*int32)(unsafe.Add(a, uint32(g)+148)) = dX + l
	ax = dX + a3
o:
	s = ax
p:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = s
	if s == 0 {
		a5 = 8397351
		goto F
	}
	if 1024 < uint32(l) {
		a4 = l
		goto ae
	}
	if s&3 != 0 {
		a4 = l
		goto ae
	}
	if l == 0 {
		goto af
	}
	dY = s + l
	dZ = s + 4
	if uint32(dZ) < uint32(dY) {
		goto cf
	}
	d0 = dZ
cg:
	a4 = (s^-1+d0)&-4 + 4
ae:
	if a4 == 0 {
		goto af
	}
	base.MemoryFill(m, s, int32(0), a4)
af:
	bR = 0
	d1 = bP
ch:
	iS = Fn27219(m, d+156, 4, b)
	a = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	if iS != 0 {
		goto ca
	}
	iU = *(*int32)(unsafe.Add(a, uint32(g)+24))
	iV = *(*int32)(unsafe.Add(a, uint32(d)+156))
	*(*int32)(unsafe.Add(a, uint32(iU+bR))) = iV
	d2 = d1 - 1
	if d2 != 0 {
		bR = bR + 4
		d1 = d2
		goto ch
	}
	goto bd
cb:
	s = g + 140
	goto p
cd:
	*(*int32)(unsafe.Add(a, uint32(g)+152)) = dS - l
	dT = *(*int32)(unsafe.Add(a, uint32(g)+148))
	*(*int32)(unsafe.Add(a, uint32(g)+148)) = dT + l
	iN = *(*int32)(unsafe.Add(a, uint32(g)+144))
	s = dT + iN
	goto p
ce:
	if 4294967287 < uint32(l) {
		ax = aw
		goto o
	}
	dU = l + 8
	Y = Fn28044(m, dU)
	a = m.M
	if Y == 0 {
		ax = aw
		goto o
	}
	iO = *(*int32)(unsafe.Add(a, uint32(g)+156))
	*(*int32)(unsafe.Add(a, uint32(g)+156)) = iO + dU
	dV = Y + 8
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+144))
	if bQ == 0 {
		dW = 0
		*(*int32)(unsafe.Add(a, uint32(g)+152)) = dW
		*(*int32)(unsafe.Add(a, uint32(g)+144)) = Y
		*(*int32)(unsafe.Add(a, uint32(Y))) = dW
		s = dV
		goto p
	}
	iP = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = iP
	*(*int32)(unsafe.Add(a, uint32(bQ))) = Y
	s = dV
	goto p
cf:
	d0 = dY
	goto cg
a9:
	d3 = *(*int32)(unsafe.Add(a, uint32(bT)+28))
	switch d3 - 2 {
	case 0, 10:
		goto ci
	default:
	}
	if d3 == 7 {
		goto E
	}
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(b)+684)))
	if ko&1 == 0 {
		goto ba
	}
	goto E
ci:
	Z = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	i2 = Fn27219(m, d+152, 2, b)
	a = m.M
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	if i2 != 0 {
		goto cj
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(d)+152))
	if Z != i4 {
		goto ck
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+672))
	i5 = *(*int32)(unsafe.Add(a, uint32(b)+676))
	if i5 < Z {
		goto cl
	}
	d5 = d4
cm:
	if 0 < Z {
		goto cn
	}
co:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = x
	ea = d + 156
	jb = *(*int32)(unsafe.Add(a, uint32(b)+672))
	j = *(*int32)(unsafe.Add(a, uint32(b)+680))
	bV = *(*int32)(unsafe.Add(a, uint32(j)+4))
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+280)))
	if jc != 1 {
		e = j
		goto ag
	}
	jd = *(*int32)(unsafe.Add(a, uint32(b)+688))
	if jd != 0 {
		e = j
		goto ag
	}
	je = m.G0
	ay = je - 16
	m.G0 = ay
	if j == 0 {
		R = x
		goto O
	}
	c = Fn28044(m, 160)
	a = m.M
	if c == 0 {
		R = x
		goto O
	}
	z = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(c))) = z
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+116)) = z
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = eb
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(eb)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 8589934592
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+133)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = 687194767360
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+108)) = z
	jf = *(*int32)(unsafe.Add(a, uint32(j)+124))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = jf
	ec = 32
	a8 = c + ec
	aa = j + ec
	if (aa^a8)&3 != 0 {
		goto cp
	}
	if aa&3 == 0 {
		N = aa
		ab = a8
		goto q
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	*(*uint8)(unsafe.Add(a, uint32(a8))) = uint8(ed)
	if ed == 0 {
		goto g
	}
	gd = 33
	ee = c + gd
	bW = j + gd
	if bW&3 == 0 {
		goto cq
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	*(*uint8)(unsafe.Add(a, uint32(ee))) = uint8(ef)
	if ef == 0 {
		goto g
	}
	ge = 34
	eg = c + ge
	bX = j + ge
	if bX&3 == 0 {
		goto cr
	}
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	*(*uint8)(unsafe.Add(a, uint32(eg))) = uint8(eh)
	if eh == 0 {
		goto g
	}
	gf = 35
	ei = c + gf
	bY = j + gf
	if bY&3 == 0 {
		goto cs
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	*(*uint8)(unsafe.Add(a, uint32(ei))) = uint8(ej)
	if ej == 0 {
		goto g
	}
	gg = 36
	N = j + gg
	ab = c + gg
q:
	a9 = *(*int32)(unsafe.Add(a, uint32(N)))
	ek = -2139062144
	if (16843008-a9|a9)&ek != ek {
		b1 = N
		bb = a9
		bc = ab
		goto ah
	}
	el = N
	em = a9
	bZ = ab
ct:
	*(*int32)(unsafe.Add(a, uint32(bZ))) = em
	en = 4
	eo = bZ + en
	b0 = el + en
	ba = *(*int32)(unsafe.Add(a, uint32(b0)))
	ep = -2139062144
	if (16843008-ba|ba)&ep == ep {
		el = b0
		em = ba
		bZ = eo
		goto ct
	}
	b1 = b0
	bb = ba
	bc = eo
ah:
	*(*uint8)(unsafe.Add(a, uint32(bc))) = uint8(bb)
	if bb&255 == 0 {
		goto g
	}
	b2 = b1 + 1
	eq = bc
cu:
	er = 1
	es = eq + er
	et = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	*(*uint8)(unsafe.Add(a, uint32(es))) = uint8(et)
	if et != 0 {
		b2 = b2 + er
		eq = es
		goto cu
	}
g:
	b3 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if c == 0 {
		E = x
		goto e
	}
	if c == 25523552 {
		E = x
		goto e
	}
	jh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 0 < jh {
		E = x
		goto e
	}
	ev = 1
	if b3 <= 0 {
		E = ev
		goto e
	}
	if eu == 0 {
		E = ev
		goto e
	}
	t = b3 * 28
	az = 0
	if c == az {
		aA = az
		goto r
	}
	if t == 0 {
		goto cv
	}
	ew = *(*int32)(unsafe.Add(a, uint32(c)+148))
	ex = base.I32_rem_s(ew, int32(8))
	if ex == 0 {
		goto cw
	}
	ey = 8 - ex
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = ey + ew
	ji = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = ji - ey
cw:
	ez = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if uint32(t) <= uint32(ez) {
		goto cx
	}
	if 1024 <= uint32(t) {
		goto cy
	}
	bd = Fn28044(m, 2048)
	a = m.M
	if bd == 0 {
		aA = az
		goto r
	}
	jm = *(*int32)(unsafe.Add(a, uint32(c)+144))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = bd
	*(*int32)(unsafe.Add(a, uint32(bd))) = jm
	jn = *(*int32)(unsafe.Add(a, uint32(c)+156))
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = jn + 2048
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = 2040 - t
	eE = 8
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = eE + t
	aA = eE + bd
r:
	O = aA
s:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = O
	eF = 0
	if O == eF {
		E = eF
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b3
	if t != 0 {
		goto cz
	}
cA:
	eG = 1
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = eG
	jo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if jo <= 0 {
		E = eG
		goto e
	}
	jp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eH = 0
	eI = jp
	eJ = eH
	aB = eH
cB:
	eK = eI + aB
	q = *(*int32)(unsafe.Add(a, uint32(eK)))
	if q != 0 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(eK))) = c + 140
cD:
	fa = 0
	fb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fc = fb + aB
	jx = *(*int32)(unsafe.Add(a, uint32(fc)))
	if jx == fa {
		ff = fa
		goto cE
	}
	jy = *(*int32)(unsafe.Add(a, uint32(fc+12)))
	if jy == 0 {
		goto cF
	}
cG:
	fd = 1
	fe = eJ + fd
	jz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if fe < jz {
		eI = fb
		eJ = fe
		aB = aB + 28
		goto cB
	}
	E = fd
e:
	ff = E
cE:
	if ff == 0 {
		goto ai
	}
	fg = c + 100
	kS = *(*int64)(unsafe.Add(a, uint32(j)+108))
	*(*int64)(unsafe.Add(a, uint32(fg)+8)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(j)+100))
	*(*int64)(unsafe.Add(a, uint32(fg))) = kT
	cf = *(*int32)(unsafe.Add(a, uint32(j)+120))
	if 0 < cf {
		goto cH
	}
	jH = *(*int32)(unsafe.Add(a, uint32(c)+120))
	cm = jH
cI:
	if 0 < cm {
		goto cJ
	}
cK:
	R = c
O:
	m.G0 = ay + 16
	fB = 0
	if R == fB {
		aM = fB
		goto t
	}
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+281)))
	if jT != 0 {
		goto cL
	}
	fC = 12
cM:
	*(*int32)(unsafe.Add(a, uint32(R)+28)) = fC
	jU = *(*int32)(unsafe.Add(a, uint32(b)+680))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = jU
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = R
	e = R
ag:
	y = bV << 3
	aH = 0
	if e == aH {
		aI = aH
		goto u
	}
	if y == 0 {
		goto cN
	}
	fD = *(*int32)(unsafe.Add(a, uint32(e)+148))
	fE = base.I32_rem_s(fD, int32(8))
	if fE == 0 {
		goto cO
	}
	fF = 8 - fE
	*(*int32)(unsafe.Add(a, uint32(e)+148)) = fF + fD
	jV = *(*int32)(unsafe.Add(a, uint32(e)+152))
	*(*int32)(unsafe.Add(a, uint32(e)+152)) = jV - fF
cO:
	fG = *(*int32)(unsafe.Add(a, uint32(e)+152))
	if uint32(y) <= uint32(fG) {
		goto cP
	}
	if 1024 <= uint32(y) {
		goto cQ
	}
	bk = Fn28044(m, 2048)
	a = m.M
	if bk == 0 {
		aI = aH
		goto u
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(e)+144))
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = bk
	*(*int32)(unsafe.Add(a, uint32(bk))) = jZ
	j0 = *(*int32)(unsafe.Add(a, uint32(e)+156))
	*(*int32)(unsafe.Add(a, uint32(e)+156)) = j0 + 2048
	*(*int32)(unsafe.Add(a, uint32(e)+152)) = 2040 - y
	fL = 8
	*(*int32)(unsafe.Add(a, uint32(e)+148)) = fL + y
	aI = fL + bk
u:
	S = aI
v:
	if S == 0 {
		aL = x
		goto h
	}
	if 0 < bV {
		goto cR
	}
cS:
	f0 = *(*int32)(unsafe.Add(a, uint32(e)))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if f0 < ai {
		goto cT
	}
	if ai <= 1073741823 {
		goto cU
	}
	if ai != 2147483647 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ea))) = 8547601
	aM = 0
t:
	if aM != 0 {
		goto b
	}
i:
	Fn27147(m, b)
	a = m.M
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(d)+156))
	if f7 == 0 {
		goto cV
	}
	f9 = f7
cW:
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = f9
	Fn27259(m, cu, 9315432, d+112)
	a = m.M
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	Fn27148(m, b)
	a = m.M
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	kn = *(*int32)(unsafe.Add(a, uint32(b)+640))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = A + kn + 1
	goto b
cj:
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = 8849565
	goto i
ck:
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = 8849527
	goto i
cl:
	bU = Fn28047(m, d4, Z<<3)
	a = m.M
	if bU != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+676)) = Z
		*(*int32)(unsafe.Add(a, uint32(b)+672)) = bU
		d5 = bU
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = 0
	goto i
cn:
	a6 = d5
	d6 = Z
cX:
	i6 = Fn27219(m, d+148, 4, b)
	a = m.M
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	if i6 != 0 {
		goto cY
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+148))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a7
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+632))
	i9 = *(*int32)(unsafe.Add(a, uint32(b)+644))
	*(*int32)(unsafe.Add(a, uint32(a6+4))) = i8 + i9
	if a7 <= 0 {
		goto ak
	}
	ja = *(*int32)(unsafe.Add(a, uint32(b)+648))
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+644))
	if uint32(a7) <= uint32(ja-d7) {
		goto cZ
	}
	d8 = -1
c0:
	if d8 == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = 8849565
	goto i
cY:
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = 8849565
	goto i
ak:
	d9 = d6 - 1
	if d9 != 0 {
		a6 = a6 + 8
		d6 = d9
		goto cX
	}
	goto co
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = a7 + d7
	d8 = 0
	goto c0
cp:
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	b1 = aa
	bb = jg
	bc = a8
	goto ah
cq:
	N = bW
	ab = ee
	goto q
cr:
	N = bX
	ab = eg
	goto q
cs:
	N = bY
	ab = ei
	goto q
ai:
	Fn27143(m, c)
	a = m.M
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	R = 0
	goto O
cv:
	O = c + 140
	goto s
cx:
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = ez - t
	eA = *(*int32)(unsafe.Add(a, uint32(c)+148))
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = eA + t
	jj = *(*int32)(unsafe.Add(a, uint32(c)+144))
	O = eA + jj
	goto s
cy:
	if 4294967287 < uint32(t) {
		aA = az
		goto r
	}
	eB = t + 8
	ac = Fn28044(m, eB)
	a = m.M
	if ac == 0 {
		aA = az
		goto r
	}
	jk = *(*int32)(unsafe.Add(a, uint32(c)+156))
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = jk + eB
	eC = ac + 8
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if b4 == 0 {
		eD = 0
		*(*int32)(unsafe.Add(a, uint32(c)+152)) = eD
		*(*int32)(unsafe.Add(a, uint32(c)+144)) = ac
		*(*int32)(unsafe.Add(a, uint32(ac))) = eD
		O = eC
		goto s
	}
	jl = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = jl
	*(*int32)(unsafe.Add(a, uint32(b4))) = ac
	O = eC
	goto s
cz:
	base.MemoryCopy(m, O, eu, t)
	goto cA
cC:
	b5 = Fn28022(m, q)
	a = m.M
	P = b5 + 1
	aC = 0
	if c == aC {
		aD = aC
		goto w
	}
	if P == 0 {
		goto c1
	}
	eL = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if uint32(P) <= uint32(eL) {
		goto c2
	}
	if 1024 <= uint32(P) {
		goto c3
	}
	be = Fn28044(m, 2048)
	a = m.M
	if be == 0 {
		aD = aC
		goto w
	}
	jt = *(*int32)(unsafe.Add(a, uint32(c)+144))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = be
	*(*int32)(unsafe.Add(a, uint32(be))) = jt
	ju = *(*int32)(unsafe.Add(a, uint32(c)+156))
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = ju + 2048
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = 2044 - P
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = b5 + 5
	aD = 4 + be
w:
	n = aD
x:
	if n != 0 {
		goto c4
	}
c5:
	jw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(jw+aB))) = n
	goto cD
c1:
	n = c + 140
	goto x
c2:
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = eL - P
	eM = *(*int32)(unsafe.Add(a, uint32(c)+148))
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = eM + P
	jq = *(*int32)(unsafe.Add(a, uint32(c)+144))
	n = eM + jq
	goto x
c3:
	if 4294967287 < uint32(P) {
		aD = aC
		goto w
	}
	eN = b5 + 9
	ad = Fn28044(m, eN)
	a = m.M
	if ad == 0 {
		aD = aC
		goto w
	}
	jr = *(*int32)(unsafe.Add(a, uint32(c)+156))
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = jr + eN
	eO = ad + 8
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if b6 == 0 {
		eP = 0
		*(*int32)(unsafe.Add(a, uint32(c)+152)) = eP
		*(*int32)(unsafe.Add(a, uint32(c)+144)) = ad
		*(*int32)(unsafe.Add(a, uint32(ad))) = eP
		n = eO
		goto x
	}
	js = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = js
	*(*int32)(unsafe.Add(a, uint32(b6))) = ad
	n = eO
	goto x
c4:
	if (q^n)&3 != 0 {
		goto c6
	}
	if q&3 == 0 {
		Q = q
		ae = n
		goto y
	}
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(eQ)
	if eQ == 0 {
		goto j
	}
	eR = 1
	eS = n + eR
	b7 = q + eR
	if b7&3 == 0 {
		goto c7
	}
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	*(*uint8)(unsafe.Add(a, uint32(eS))) = uint8(eT)
	if eT == 0 {
		goto j
	}
	eU = 2
	eV = n + eU
	b8 = q + eU
	if b8&3 == 0 {
		goto c8
	}
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	*(*uint8)(unsafe.Add(a, uint32(eV))) = uint8(eW)
	if eW == 0 {
		goto j
	}
	b9 = 3
	eX = n + b9
	ca = q + b9
	if ca&b9 == 0 {
		goto c9
	}
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	*(*uint8)(unsafe.Add(a, uint32(eX))) = uint8(eY)
	if eY == 0 {
		goto j
	}
	eZ = 4
	Q = q + eZ
	ae = n + eZ
y:
	bf = *(*int32)(unsafe.Add(a, uint32(Q)))
	e0 = -2139062144
	if (16843008-bf|bf)&e0 != e0 {
		cd = Q
		bh = bf
		bi = ae
		goto al
	}
	e1 = Q
	e2 = bf
	cb = ae
da:
	*(*int32)(unsafe.Add(a, uint32(cb))) = e2
	e3 = 4
	e4 = cb + e3
	cc = e1 + e3
	bg = *(*int32)(unsafe.Add(a, uint32(cc)))
	e5 = -2139062144
	if (16843008-bg|bg)&e5 == e5 {
		e1 = cc
		e2 = bg
		cb = e4
		goto da
	}
	cd = cc
	bh = bg
	bi = e4
al:
	*(*uint8)(unsafe.Add(a, uint32(bi))) = uint8(bh)
	if bh&255 == 0 {
		goto j
	}
	ce = cd + 1
	e6 = bi
db:
	e7 = 1
	e8 = e6 + e7
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(ce))))
	*(*uint8)(unsafe.Add(a, uint32(e8))) = uint8(e9)
	if e9 != 0 {
		ce = ce + e7
		e6 = e8
		goto db
	}
j:
	goto c5
c6:
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	cd = q
	bh = jv
	bi = n
	goto al
c7:
	Q = b7
	ae = eS
	goto y
c8:
	Q = b8
	ae = eV
	goto y
c9:
	Q = ca
	ae = eX
	goto y
cF:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 0
	goto cG
cH:
	fh = *(*int32)(unsafe.Add(a, uint32(j)+116))
	fi = c + 156
	aE = 0
	if fh == aE {
		ck = aE
		goto am
	}
	fj = cf * 20
	bj = Fn28044(m, fj)
	a = m.M
	if bj == 0 {
		ck = aE
		goto am
	}
	aF = aE
	fk = fj
	cg = aE
dc:
	af = aF + bj
	ch = fh + aF
	jA = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(af))) = jA
	ci = 0
	*(*uint8)(unsafe.Add(a, uint32(af+16))) = uint8(ci)
	*(*int32)(unsafe.Add(a, uint32(af+12))) = ci
	fl = 8
	jB = *(*int32)(unsafe.Add(a, uint32(ch+fl)))
	*(*int32)(unsafe.Add(a, uint32(af+fl))) = jB
	fm = 4
	fn = ch + fm
	jC = *(*int32)(unsafe.Add(a, uint32(fn)))
	fo = Fn28018(m, jC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af+fm))) = fo
	if fo == ci {
		goto dd
	}
	jE = *(*int32)(unsafe.Add(a, uint32(fn)))
	jF = Fn28022(m, jE)
	a = m.M
	fs = 1
	ft = jF + fk + fs
	fu = cg + fs
	if cf != fu {
		aF = aF + 20
		fk = ft
		cg = fu
		goto dc
	}
	jG = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = jG + ft
	ck = bj
am:
	cl = ck
de:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = cl
	if cl == 0 {
		goto ai
	}
	fv = *(*int32)(unsafe.Add(a, uint32(j)+120))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = fv
	cm = fv
	goto cI
dd:
	if aF != 0 {
		goto df
	}
dg:
	Fn28045(m, bj)
	a = m.M
	cl = 0
	goto de
df:
	cj = af - 16
	fp = cg + 1
dh:
	jD = *(*int32)(unsafe.Add(a, uint32(cj)))
	Fn28045(m, jD)
	a = m.M
	fq = 1
	fr = fp - fq
	if fq < fr {
		cj = cj - 20
		fp = fr
		goto dh
	}
	goto dg
cJ:
	aG = 16
	fw = cm
	fx = x
di:
	jI = *(*int32)(unsafe.Add(a, uint32(j)+116))
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(jI+aG))))
	if jJ == 1 {
		goto dj
	}
	cn = fw
dk:
	fA = fx + 1
	if fA < cn {
		aG = aG + 20
		fw = cn
		fx = fA
		goto di
	}
	goto cK
dj:
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = c
	fy = 8
	jK = *(*int32)(unsafe.Add(a, uint32(c)+116))
	fz = jK + aG
	jL = *(*int32)(unsafe.Add(a, uint32(fz-fy)))
	jM = *(*int32)(unsafe.Add(a, uint32(fz-16)))
	jN = m.T0[jM].(func(*base.Module, int32, int32, int32) int32)(m, 4, ay+fy, jL)
	a = m.M
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	if jN != 0 {
		goto dl
	}
dm:
	jR = *(*int32)(unsafe.Add(a, uint32(c)+120))
	cn = jR
	goto dk
dl:
	jP = *(*int32)(unsafe.Add(a, uint32(c)+116))
	jQ = 1
	*(*uint8)(unsafe.Add(a, uint32(jP+aG))) = uint8(jQ)
	goto dm
cL:
	fC = 9
	goto cM
aj:
	*(*int32)(unsafe.Add(a, uint32(ea))) = 8424155
	aM = 0
	goto t
h:
	aM = aL
	goto t
cN:
	S = e + 140
	goto v
cP:
	*(*int32)(unsafe.Add(a, uint32(e)+152)) = fG - y
	fH = *(*int32)(unsafe.Add(a, uint32(e)+148))
	*(*int32)(unsafe.Add(a, uint32(e)+148)) = fH + y
	jW = *(*int32)(unsafe.Add(a, uint32(e)+144))
	S = fH + jW
	goto v
cQ:
	if 4294967287 < uint32(y) {
		aI = aH
		goto u
	}
	fI = y + 8
	ag = Fn28044(m, fI)
	a = m.M
	if ag == 0 {
		aI = aH
		goto u
	}
	jX = *(*int32)(unsafe.Add(a, uint32(e)+156))
	*(*int32)(unsafe.Add(a, uint32(e)+156)) = jX + fI
	fJ = ag + 8
	co = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if co == 0 {
		fK = 0
		*(*int32)(unsafe.Add(a, uint32(e)+152)) = fK
		*(*int32)(unsafe.Add(a, uint32(e)+144)) = ag
		*(*int32)(unsafe.Add(a, uint32(ag))) = fK
		S = fJ
		goto v
	}
	jY = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = jY
	*(*int32)(unsafe.Add(a, uint32(co))) = ag
	S = fJ
	goto v
cR:
	bl = S
	cp = 12
	bm = jb
	fM = bV
dn:
	T = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 0 <= T {
		goto do
	}
	fW = e + 140
	fX = -1
dp:
	*(*int32)(unsafe.Add(a, uint32(bl))) = fX
	*(*int32)(unsafe.Add(a, uint32(bl+4))) = fW
	fY = 8
	fZ = fM - 1
	if fZ != 0 {
		bl = bl + fY
		cp = cp + 28
		bm = bm + fY
		fM = fZ
		goto dn
	}
	goto cS
do:
	F = T + 1
	j1 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(j1+cp)))
	G = 0
	j2 = base.B2i32(cq != G)
	if e == G {
		aJ = G
		goto z
	}
	if F == 0 {
		goto dq
	}
	if j2 == 0 {
		goto an
	}
	fN = *(*int32)(unsafe.Add(a, uint32(e)+148))
	fO = base.I32_rem_s(fN, int32(8))
	if fO == 0 {
		goto an
	}
	fP = 8 - fO
	*(*int32)(unsafe.Add(a, uint32(e)+148)) = fP + fN
	j3 = *(*int32)(unsafe.Add(a, uint32(e)+152))
	*(*int32)(unsafe.Add(a, uint32(e)+152)) = j3 - fP
an:
	fQ = *(*int32)(unsafe.Add(a, uint32(e)+152))
	if uint32(F) <= uint32(fQ) {
		goto dr
	}
	if 1024 <= uint32(F) {
		goto ds
	}
	bn = Fn28044(m, 2048)
	a = m.M
	if bn == 0 {
		aJ = G
		goto z
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(e)+144))
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = bn
	*(*int32)(unsafe.Add(a, uint32(bn))) = j7
	j8 = *(*int32)(unsafe.Add(a, uint32(e)+156))
	*(*int32)(unsafe.Add(a, uint32(e)+156)) = j8 + 2048
	if cq != G {
		goto dt
	}
	fV = 2044
du:
	*(*int32)(unsafe.Add(a, uint32(e)+152)) = fV - F
	if cq != G {
		goto dv
	}
	cs = 4
dw:
	*(*int32)(unsafe.Add(a, uint32(e)+148)) = cs + F
	aJ = cs + bn
z:
	H = aJ
A:
	if H == 0 {
		aL = x
		goto h
	}
	if T != 0 {
		goto dx
	}
dy:
	ka = 0
	*(*uint8)(unsafe.Add(a, uint32(H+T))) = uint8(ka)
	fW = H
	fX = T
	goto dp
dq:
	H = e + 140
	goto A
dr:
	*(*int32)(unsafe.Add(a, uint32(e)+152)) = fQ - F
	fR = *(*int32)(unsafe.Add(a, uint32(e)+148))
	*(*int32)(unsafe.Add(a, uint32(e)+148)) = fR + F
	j4 = *(*int32)(unsafe.Add(a, uint32(e)+144))
	H = fR + j4
	goto A
ds:
	if 4294967287 < uint32(F) {
		aJ = G
		goto z
	}
	fS = T + 9
	ah = Fn28044(m, fS)
	a = m.M
	if ah == 0 {
		aJ = G
		goto z
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(e)+156))
	*(*int32)(unsafe.Add(a, uint32(e)+156)) = j5 + fS
	fT = ah + 8
	cr = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if cr == 0 {
		fU = 0
		*(*int32)(unsafe.Add(a, uint32(e)+152)) = fU
		*(*int32)(unsafe.Add(a, uint32(e)+144)) = ah
		*(*int32)(unsafe.Add(a, uint32(ah))) = fU
		H = fT
		goto A
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = j6
	*(*int32)(unsafe.Add(a, uint32(cr))) = ah
	H = fT
	goto A
dt:
	fV = 2040
	goto du
dv:
	cs = 8
	goto dw
dx:
	j9 = *(*int32)(unsafe.Add(a, uint32(bm+4)))
	base.MemoryCopy(m, H, j9, T)
	goto dy
ao:
	*(*int32)(unsafe.Add(a, uint32(f4+f5<<2))) = S
	aK = 1
	kh = *(*int32)(unsafe.Add(a, uint32(e)))
	f6 = kh + aK
	*(*int32)(unsafe.Add(a, uint32(e))) = f6
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(b)+280)))
	if ki != aK {
		aL = aK
		goto h
	}
	kj = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if f6 < kj {
		aL = aK
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 3
	aL = aK
	goto h
cT:
	kb = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f4 = kb
	f5 = f0
	goto ao
ap:
	f1 = bo << 2
	f2 = 0
	f3 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f3 == f2 {
		goto dz
	}
	kd = Fn28047(m, f3, f1)
	a = m.M
	bp = kd
dA:
	if bp == 0 {
		aM = f2
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bp
	ke = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bo
	kf = *(*int32)(unsafe.Add(a, uint32(e)+156))
	*(*int32)(unsafe.Add(a, uint32(e)+156)) = kf + (bo-ke)<<2
	kg = *(*int32)(unsafe.Add(a, uint32(e)))
	f4 = bp
	f5 = kg
	goto ao
dB:
	if 536870912 <= uint32(ai) {
		goto aj
	}
	bo = ai << 1
	goto ap
cU:
	if 0 < ai {
		goto dB
	}
	bo = 128
	goto ap
dz:
	kc = Fn28044(m, f1)
	a = m.M
	bp = kc
	goto dA
cV:
	f8 = 8471874
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = f8
	f9 = f8
	goto cW
aL:
	Fn27222(m, b, ga)
	a = m.M
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	kH = *(*int32)(unsafe.Add(a, uint32(b)+640))
	aN = kH
	goto aO
aM:
	kJ = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if kJ == 1 {
		i = d
		goto c
	}
	goto aN
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = aN + 1
	kQ = *(*int32)(unsafe.Add(a, uint32(b)+632))
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(kQ+aN))))
	*(*uint8)(unsafe.Add(a, uint32(d+147))) = uint8(kR)
	gc = 0
	goto aQ
}
func Fn27376(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var br, dQ, aH, dR, b, x, ag, c, bs, aI, dS, dT, dU, bt, ah, bu int32
	var ai, bv, aj, bw, ak, bx, E, aU, by, aV, bz, bA, bB, aW, aX, bC int32
	var aY, bD, aJ, bE, z, al, dV, dW, dX, am, aK, bF, t, bG, d, an int32
	var n, bH, r, e, k, h, f, g, l, o, v, s, A, w, bI, aZ int32
	var y, bJ, bK, bL, bM, a0, bN, bO, K, a1, dY, bP, bQ, bR, bS, B int32
	var C, bT, bU, bV, dZ, a2, bW, a3, bX, p, bY, bZ, b0, j, u, L int32
	var F, N, b1, b2, q, G, ao, aL, b3, b4, b5, b6, b7, d0, b8, b9 int32
	var ca, cb, cc, cd, ce, cf, cg, ch, a4, ci, cj, ck, cl, cm, cn, co int32
	var cp, d1, cq, cr, cs, ct, cu, d2, cv, cw, cx, cy, cz, d3, cA, a5 int32
	var H, D, cB, d4, d5, d6, cC, cD, d7, aM, cE, a6, aN, O, a7, d8 int32
	var cF, cG, cH, cI, cJ, cK, ap, cL, aq, cM, d9, ea, cN, eb, ec, cO int32
	var ar, cP, as, cQ, ed, ee, cR, ef, eg, cS, cT, eh, cU, cV, cW, cX int32
	var a8, aO, ei, a9, cY, at, cZ, c0, ej, ek, ba, c1, c2, el, em, en int32
	var eo, aP, c3, ep, c4, c5, c6, c7, c8, P, c9, bb, da, db, eq, aQ int32
	var bc, bd, dc, be, au, er, es, et, eu, dd, de, ev, df, dg, dh, ew int32
	var ex, ey, di, dj, bf, dk, dl, dm, bg, ez, eA, eB, eC, eD, dn, bh int32
	var do, aR, bi, eE, eF, dp, eG, eH, eI, dq, bj, Q, R, bk, dr, ds int32
	var dt, du, bl, dv, eJ, dw, eK, dx, dy, eL, dz, bm, dA, dB, eM, eN int32
	var eO, eP, eQ, eR, dC, eS, dD, eT, dE, dF, eU, eV, eW, av, dG, dH int32
	var eX, eY, bn, dI, dJ, eZ, e0, e1, e2, aS, e3, i, e4, e5, dK, dL int32
	var dM, dN, bo, bp, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, S int32
	var T, I, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, e6, dO, bq int32
	var e7, e8, e9, af, dP int32
	var fa, fb, fc, fd, fe, ff, fg, fh, fi, fj int64
	var fk, J, aT float64
	_ = ez
	br = 0
	dQ = m.G0
	aH = dQ - 1360
	m.G0 = aH
	dR = *(*int32)(unsafe.Add(a, _consts[80]))
	b = l0
	x = l1
	ag = l2
	c = aH
	bs = br
	aI = br
	dS = dR
	dT = aH + 320 | 4
	dU = aH + 48 | 8
r:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bt == 37 {
		goto H
	}
	if bt == 0 {
		af = c
		goto g
	}
	ah = x + 1
	if ah&3 == 0 {
		E = ah
		goto h
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if bu == 0 {
		goto I
	}
	if bu != 37 {
		goto J
	}
	al = ah
s:
	Fn27377(m, x, al-x, b)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if dW != 0 {
		af = c
		goto g
	}
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if dX == 0 {
		af = c
		goto g
	}
	am = al
K:
	if aI != 0 {
		goto L
	}
	aK = am
M:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(am)+1)))
	if bF != 115 {
		goto N
	}
	dO = *(*int32)(unsafe.Add(a, uint32(ag)))
	if dO != 0 {
		goto O
	}
	bq = 9237190
P:
	e7 = Fn28022(m, bq)
	a = m.M
	Fn27377(m, bq, e7, b)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if e9 == 0 {
		x = am + 2
		ag = ag + 4
		aI = aK
		goto r
	}
	af = c
g:
	m.G0 = af + 1360
	return
H:
	am = x
	goto K
d:
	al = z
	goto s
h:
	aU = *(*int32)(unsafe.Add(a, uint32(E)))
	by = -2139062144
	if (16843008-aU|aU)&by != by {
		aY = E
		goto t
	}
	aV = E
	bz = aU
Q:
	bA = bz ^ 623191333
	bB = -2139062144
	if (16843008-bA|bA)&bB != bB {
		aY = aV
		goto t
	}
	aW = aV + 4
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	bC = -2139062144
	if (16843008-aX|aX)&bC == bC {
		aV = aW
		bz = aX
		goto Q
	}
	aY = aW
t:
	bD = aY - 1
R:
	aJ = bD + 1
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if bE == 0 {
		z = aJ
		goto d
	}
	if bE != 37 {
		bD = aJ
		goto R
	}
	z = aJ
	goto d
J:
	ai = x + 2
	if ai&3 == 0 {
		goto S
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if bv == 0 {
		z = ai
		goto d
	}
	if bv == 37 {
		z = ai
		goto d
	}
	dP = 3
	aj = x + dP
	if aj&dP == 0 {
		goto T
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if bw == 0 {
		z = aj
		goto d
	}
	if bw == 37 {
		z = aj
		goto d
	}
	ak = x + 4
	if ak&3 == 0 {
		goto U
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if bx == 0 {
		z = ak
		goto d
	}
	if bx == 37 {
		z = ak
		goto d
	}
	E = x + 5
	goto h
I:
	al = ah
	goto s
S:
	E = ai
	goto h
T:
	E = aj
	goto h
U:
	E = ak
	goto h
a:
	return
L:
	aK = aI
	goto M
N:
	t = 0
	bG = am + 1
	d = ag
	an = bF
	n = t
	bH = t
	r = bs
	e = t
	k = t
	h = t
	f = t
	g = t
	l = t
	o = t
	v = t
	s = t
	A = t
	w = t
V:
	bI = 1
	aZ = bG + bI
	y = base.I32_extend8_s(an)
	switch an&255 - 36 {
	case 0:
		goto W
	case 1:
		goto X
	default:
	case 3, 68:
		bo = g
		bp = w
		goto l
	case 6:
		goto Y
	case 7:
		goto Z
	case 9:
		S = d
		T = bI
		I = bH
		U = r
		V = e
		W = h
		X = f
		Y = g
		Z = l
		aa = o
		ab = v
		ac = s
		ad = A
		ae = w
		goto e
	case 10:
		goto aa
	case 12:
		goto ab
	case 13, 14, 15, 16, 17, 18, 19, 20, 21:
		bK = f
		goto u
	case 33, 35, 65, 66, 67:
		goto ac
	case 52, 75, 81, 84:
		goto ad
	case 63:
		goto ae
	case 64, 69:
		goto af
	case 72:
		goto ag
	case 73:
		goto ah
	case 76:
		goto ai
	case 79:
		goto aj
	case 86:
		goto ak
	}
c:
	e5 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(e5)
	*(*int32)(unsafe.Add(a, _consts[80])) = 28
	af = c
	goto g
e:
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	bG = aZ
	d = S
	an = e6
	n = I
	bH = I
	r = U
	e = V
	k = T
	h = W
	f = X
	g = Y
	l = Z
	o = aa
	v = ab
	s = ac
	A = ad
	w = ae
	goto V
i:
	S = d
	T = k
	I = aG
	U = aw
	V = ax
	W = ay
	X = az
	Y = aA
	Z = aB
	aa = aC
	ab = v
	ac = aD
	ad = aE
	ae = aF
	goto e
l:
	aw = r
	ax = e
	ay = h
	az = f
	aA = bo
	aB = l
	aC = o
	aD = s
	aE = A
	aF = bp
	aG = n
	goto i
v:
	S = d + 4
	T = dK
	I = bN
	U = 0
	V = dL
	W = dM
	X = f
	Y = g
	Z = a0
	aa = dN
	ab = v
	ac = s
	ad = A
	ae = w
	goto e
b:
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if e4 == 0 {
		x = aZ
		ag = i
		bs = r
		aI = aK
		goto r
	}
	af = c
	goto g
X:
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	dG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if dG == 0 {
		aS = av
		goto w
	}
	if uint32(av) < uint32(dG) {
		aS = av
		goto w
	}
	dH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if dH == 0 {
		goto al
	}
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if eY != 0 {
		goto m
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if av == bn {
		goto m
	}
	dI = av - bn
	dJ = Fn27978(m, bn, 1, dI, dH)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dJ + e0
	if dI == dJ {
		goto m
	}
	e1 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(e1)
m:
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aS = e2
w:
	*(*int32)(unsafe.Add(a, uint32(b))) = aS + 1
	e3 = 37
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(e3)
	i = d
	goto b
ah:
	dF = Fn27384(m, dS, c+320, 256)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	eV = Fn28022(m, dF)
	a = m.M
	Fn27377(m, dF, eV, b)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	i = d
	goto b
ac:
	di = (d + 7) & -8
	dj = di + 8
	bf = r & 1
	if bf != 0 {
		goto am
	}
	dk = di
an:
	J = *(*float64)(unsafe.Add(a, uint32(dk)))
	if base.F64_ne(J, J) != 0 {
		goto ao
	}
	if base.F64_lt(J, float64(0)) != 0 {
		goto x
	}
	if base.B2i32(base.I64_reinterpret_f64(J) != 0)&base.F64_eq(J, float64(0)) != 0 {
		goto x
	}
	if g != 0 {
		goto ap
	}
	dm = 0
aq:
	aT = J
	bg = dm
ar:
	if base.F64_eq(base.F64_abs(aT), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto as
	}
	if e != 0 {
		goto at
	}
	dp = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+1354)) = uint8(dp)
	*(*uint8)(unsafe.Add(a, uint32(c)+1353)) = uint8(an)
	eG = 37
	*(*uint8)(unsafe.Add(a, uint32(c)+1352)) = uint8(eG)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = aT
	eH = Fn27984(m, c+320, 1024, c+1352, c+32)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	dq = dp
	bj = eH
au:
	if bj < 0 {
		goto av
	}
	Q = dq
	R = bj
	bk = bg
y:
	if e != 0 {
		goto aw
	}
	dr = n
ax:
	if l != 0 {
		goto ay
	}
	ds = dr
az:
	dt = ds - (Q + R)
	du = 0
	if du < dt {
		goto aA
	}
	bl = du
aB:
	if k != 0 {
		goto aC
	}
	dv = bl
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+316)) = dv
	Fn27380(m, f, bk, c+316, b)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	if 0 < Q {
		goto aE
	}
	Fn27377(m, c+320, R, b)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
z:
	dC = *(*int32)(unsafe.Add(a, uint32(c)+316))
	if 0 <= dC {
		goto A
	}
	Fn27379(m, 32, 0-dC, b)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	if bf != 0 {
		goto aF
	}
	dD = dj
aG:
	i = dD
	goto b
ai:
	dd = r & 1
	if dd != 0 {
		goto aH
	}
	de = d
aI:
	ev = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ev
	if dd != 0 {
		goto aJ
	}
	df = 4
aK:
	dg = d + df
	dh = Fn27984(m, c+320, 64, 8632042, c)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	if dh < 0 {
		goto aL
	}
	Fn27377(m, c+320, dh, b)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	i = dg
	goto b
aj:
	if e != 0 {
		goto aM
	}
	c4 = n
aN:
	if l != 0 {
		goto aO
	}
	c5 = c4
aP:
	c6 = r & 1
	if c6 != 0 {
		goto aQ
	}
	c7 = d
aR:
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	if c8 != 0 {
		goto aS
	}
	P = 9237190
aT:
	if c6 != 0 {
		goto aU
	}
	c9 = 4
aV:
	if e != 0 {
		goto aW
	}
	eq = Fn28022(m, P)
	a = m.M
	aQ = eq
aX:
	bc = d + c9
	bd = 0
	dc = c5 - aQ
	if bd < dc {
		goto aY
	}
	be = bd
aZ:
	if k != 0 {
		goto a0
	}
	au = be
a1:
	if 0 < au {
		goto a2
	}
	Fn27377(m, P, aQ, b)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	if 0 <= au {
		i = bc
		goto b
	}
	Fn27379(m, 32, 0-au, b)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	i = bc
	goto b
ae:
	cS = r & 1
	if cS != 0 {
		goto a3
	}
	cT = d
a4:
	eh = *(*int32)(unsafe.Add(a, uint32(cT)))
	if e != 0 {
		goto a5
	}
	cU = n
a6:
	if l != 0 {
		goto a7
	}
	cV = cU
a8:
	cW = cV - 1
	cX = 0
	if cX < cW {
		goto a9
	}
	a8 = cX
ba:
	if k != 0 {
		goto bb
	}
	aO = a8
bc:
	if 0 < aO {
		goto bd
	}
	a9 = aO
be:
	if cS != 0 {
		goto bf
	}
	cY = 4
bg:
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if cZ == 0 {
		aP = at
		goto B
	}
	if uint32(at) < uint32(cZ) {
		aP = at
		goto B
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c0 == 0 {
		goto bh
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if ek != 0 {
		goto n
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if at == ba {
		goto n
	}
	c1 = at - ba
	c2 = Fn27978(m, ba, 1, c1, c0)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	em = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c2 + em
	if c1 == c2 {
		goto n
	}
	en = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(en)
n:
	eo = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aP = eo
B:
	*(*int32)(unsafe.Add(a, uint32(b))) = aP + 1
	*(*uint8)(unsafe.Add(a, uint32(aP))) = uint8(eh)
bi:
	c3 = d + cY
	if 0 <= a9 {
		i = c3
		goto b
	}
	Fn27379(m, 32, 0-a9, b)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	i = c3
	goto b
ad:
	if e != 0 {
		goto bj
	}
	cO = o
bk:
	if l != 0 {
		goto bl
	}
	ar = cO
bm:
	if e != 0 {
		goto bn
	}
	cP = n
bo:
	if l != 0 {
		goto bp
	}
	as = cP
bq:
	if r&1 != 0 {
		goto br
	}
	if s != 0 {
		goto bs
	}
	fi = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	Fn27378(m, fi, y, g, k, as, f, ar, e, b)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	i = d + 4
	goto b
af:
	if e != 0 {
		goto bt
	}
	cK = o
bu:
	if l != 0 {
		goto bv
	}
	ap = cK
bw:
	if e != 0 {
		goto bx
	}
	cL = n
by:
	if l != 0 {
		goto bz
	}
	aq = cL
bA:
	if r&1 != 0 {
		goto bB
	}
	if s != 0 {
		goto bC
	}
	fe = int64(*(*int32)(unsafe.Add(a, uint32(d))))
	Fn27378(m, fe, y, g, k, aq, f, ap, e, b)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	i = d + 4
	goto b
ak:
	bo = g
	bp = 1
	goto l
ag:
	if w != 0 {
		goto bD
	}
	cJ = s
bE:
	aw = r
	ax = e
	ay = h
	az = f
	aA = g
	aB = l
	aC = o
	aD = cJ
	aE = A
	aF = 1
	aG = n
	goto i
W:
	if r&1 != 0 {
		goto o
	}
	bS = 0
	base.MemoryFill(m, c+320, bS, int32(128))
	B = aK
	C = bS
j:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if bT != 37 {
		goto bF
	}
	bW = B
bG:
	a3 = 0
	bX = bW + 1
	p = a3
	bY = C
	bZ = a3
	b0 = a3
bH:
	j = bX
	u = bY
	L = 0
	F = bZ
	N = b0
f:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	switch b1 - 36 {
	case 0:
		goto bI
	case 1, 73:
		goto bJ
	default:
		goto c
	case 3, 7, 9, 68:
		j = j + 1
		goto f
	case 6:
		goto bK
	case 10:
		goto bL
	case 12, 13, 14, 15, 16, 17, 18, 19, 20, 21:
		goto bM
	case 33, 35, 65, 66, 67:
		goto bN
	case 52, 64, 69, 75, 81, 84:
		goto bO
	case 63:
		goto bP
	case 72:
		goto bQ
	case 76, 79:
		goto bR
	case 86:
		goto bS
	}
Y:
	a0 = 1
	bN = 0
	if r&a0 != 0 {
		goto bT
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if e != 0 {
		goto bU
	}
	bQ = K >> 31
	if K < 0 {
		goto bV
	}
	bR = k
bW:
	dK = bR
	dL = 0
	dM = K ^ bQ - bQ
	dN = o
	goto v
aa:
	if l != 0 {
		goto bX
	}
	bL = n
bY:
	bM = 0
	aw = r
	ax = 1
	ay = bL
	az = f
	aA = g
	aB = bM
	aC = o
	aD = s
	aE = A
	aF = w
	aG = bM
	goto i
u:
	aw = r
	ax = e
	ay = h
	az = bK
	aA = g
	aB = l
	aC = o
	aD = s
	aE = A
	aF = w
	aG = n*10 + y - 48
	goto i
ab:
	if n|e != 0 {
		goto bZ
	}
	bJ = 48
b0:
	bK = bJ
	goto u
Z:
	bo = 1
	bp = w
	goto l
bZ:
	bJ = f
	goto b0
bX:
	bL = h
	goto bY
bT:
	bO = 1
	S = d
	T = k
	I = bN
	U = bO
	V = e
	W = h
	X = f
	Y = g
	Z = a0
	aa = o
	ab = v
	ac = s
	ad = bO
	ae = w
	goto e
bU:
	a1 = 0
	dY = base.B2i32(a1 <= K)
	if a1 <= K {
		goto b1
	}
	bP = a1
b2:
	dK = k
	dL = dY
	dM = h
	dN = bP
	goto v
b1:
	bP = K
	goto b2
bV:
	bR = 1
	goto bW
o:
	a6 = 1
	aN = 0
	if A == aN {
		goto b3
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+48+n<<3)))
	if e != 0 {
		goto b4
	}
	cG = O >> 31
	if O < 0 {
		goto b5
	}
	cH = k
b6:
	cI = 0
	S = d
	T = cH
	I = cI
	U = a6
	V = cI
	W = O ^ cG - cG
	X = f
	Y = g
	Z = l
	aa = o
	ab = v
	ac = s
	ad = aN
	ae = w
	goto e
b7:
	if C <= 0 {
		goto o
	}
	a5 = dT
	H = dU
	D = d
	cB = 1
b8:
	d4 = *(*int32)(unsafe.Add(a, uint32(a5)))
	switch d4 {
	case 0:
		goto c
	case 1:
		goto b9
	case 2:
		goto ca
	case 3:
		goto cb
	case 4:
		goto cc
	case 5:
		goto cd
	default:
		aM = D
	}
p:
	cE = cB + 1
	if cE <= C {
		a5 = a5 + 4
		H = H + 8
		D = aM
		cB = cE
		goto b8
	}
	goto o
C:
	goto b7
bF:
	if bT == 0 {
		goto C
	}
	bU = 37
	bV = Fn28014(m, B+1, bU)
	a = m.M
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	if dZ == bU {
		goto ce
	}
	a2 = 0
cf:
	if a2 == 0 {
		goto C
	}
	bW = a2
	goto bG
ce:
	a2 = bV
	goto cf
bJ:
	B = j + 1
	C = u
	goto j
D:
	if p == 0 {
		goto c
	}
	cz = c + 320 + p<<2
	d3 = *(*int32)(unsafe.Add(a, uint32(cz)))
	switch d3 {
	case 0, 4:
		goto cg
	default:
		goto c
	}
bN:
	cx = 0
	cy = j + 1
	goto D
ch:
	cw = 1
	cx = cw
	cy = q + cw
	goto D
E:
	if p == 0 {
		goto c
	}
	cu = c + 320 + p<<2
	d2 = *(*int32)(unsafe.Add(a, uint32(cu)))
	switch d2 {
	case 0, 5:
		goto ci
	default:
		goto c
	}
bR:
	cs = 0
	ct = j + 1
	goto E
cj:
	cr = 1
	cs = cr
	ct = q + cr
	goto E
F:
	if p == 0 {
		goto c
	}
	cp = c + 320 + p<<2
	d1 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1 < uint32(d1) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = 1
	if p < u {
		goto ck
	}
	cq = p
cl:
	if cn == 0 {
		B = co
		C = cq
		goto j
	}
	goto c
bP:
	cn = 0
	co = j + 1
	goto F
cm:
	cm = 1
	cn = cm
	co = q + cm
	goto F
G:
	if p == 0 {
		goto c
	}
	if ce != 0 {
		goto cn
	}
	ch = 1
co:
	if cf != 0 {
		goto cp
	}
	a4 = ch
cq:
	ci = c + 320 + p<<2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	if a4 != cj {
		goto cr
	}
	ck = 0
cs:
	if ck != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = a4
	if p < u {
		goto ct
	}
	cl = p
cu:
	if cd == 0 {
		B = cg
		C = cl
		goto j
	}
	goto c
bO:
	cd = 0
	ce = F
	cf = N
	cg = j + 1
	goto G
cv:
	cc = 1
	cd = cc
	ce = ao
	cf = aL
	cg = q + cc
	goto G
bQ:
	if F != 0 {
		goto cw
	}
	ca = N
cx:
	cb = 1
	j = j + cb
	F = cb
	N = ca
	goto f
cy:
	if uint32(G-32) < 4294967265 {
		goto c
	}
	b7 = c + 320 + G<<2
	d0 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1 < uint32(d0) {
		goto c
	}
	b8 = 1
	*(*int32)(unsafe.Add(a, uint32(b7))) = b8
	if G < u {
		goto cz
	}
	b9 = G
cA:
	j = q + b8
	u = b9
	L = 0
	F = ao
	N = aL
	goto f
bI:
	if 4294967265 <= uint32(L-32) {
		bX = j + 1
		p = L
		bY = u
		bZ = F
		b0 = N
		goto bH
	}
	goto c
bK:
	q = j + 1
	G = 0
	ao = F
	aL = N
k:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	switch b3 - 36 {
	case 0:
		goto cy
	default:
		goto c
	case 3, 7, 9, 68:
		q = q + 1
		goto k
	case 10:
		goto cB
	case 12, 13, 14, 15, 16, 17, 18, 19, 20, 21:
		goto cC
	case 33, 35, 65, 66, 67:
		goto ch
	case 52, 64, 69, 75, 81, 84:
		goto cv
	case 63:
		goto cm
	case 72:
		goto cD
	case 76, 79:
		goto cj
	case 86:
		goto cE
	}
bL:
	j = j + 1
	L = 0
	goto f
bM:
	j = j + 1
	L = L*10 + b1 - 48
	goto f
bS:
	b2 = 1
	j = j + b2
	F = b2
	goto f
cB:
	q = q + 1
	G = 0
	goto k
cC:
	q = q + 1
	G = G*10 + b3 - 48
	goto k
cD:
	if ao != 0 {
		goto cF
	}
	b5 = aL
cG:
	b6 = 1
	q = q + b6
	ao = b6
	aL = b5
	goto k
cE:
	b4 = 1
	q = q + b4
	ao = b4
	goto k
cF:
	b5 = 1
	goto cG
cz:
	b9 = u
	goto cA
cw:
	ca = 1
	goto cx
cn:
	ch = 2
	goto co
cp:
	a4 = 3
	goto cq
cr:
	ck = cj
	goto cs
ct:
	cl = u
	goto cu
ck:
	cq = u
	goto cl
ci:
	*(*int32)(unsafe.Add(a, uint32(cu))) = 5
	if p < u {
		goto cH
	}
	cv = p
cI:
	if cs == 0 {
		B = ct
		C = cv
		goto j
	}
	goto c
cH:
	cv = u
	goto cI
cg:
	*(*int32)(unsafe.Add(a, uint32(cz))) = 4
	if p < u {
		goto cJ
	}
	cA = p
cK:
	if cx == 0 {
		B = cy
		C = cA
		goto j
	}
	goto c
cJ:
	cA = u
	goto cK
q:
	aM = D + 4
	goto p
cd:
	d7 = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(H))) = d7
	goto q
cc:
	cD = (D + 7) & -8
	fk = *(*float64)(unsafe.Add(a, uint32(cD)))
	*(*float64)(unsafe.Add(a, uint32(H))) = fk
	aM = cD + 8
	goto p
cb:
	cC = (D + 7) & -8
	fa = *(*int64)(unsafe.Add(a, uint32(cC)))
	*(*int64)(unsafe.Add(a, uint32(H))) = fa
	aM = cC + 8
	goto p
ca:
	d6 = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(H))) = d6
	goto q
b9:
	d5 = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(H))) = d5
	goto q
b3:
	S = d
	T = k
	I = 0
	U = a6
	V = e
	W = h
	X = f
	Y = g
	Z = l
	aa = o
	ab = n
	ac = s
	ad = aN
	ae = w
	goto e
b4:
	a7 = 0
	d8 = base.B2i32(a7 <= O)
	if a7 <= O {
		goto cL
	}
	cF = a7
cM:
	aw = a6
	ax = d8
	ay = h
	az = f
	aA = g
	aB = l
	aC = cF
	aD = s
	aE = aN
	aF = w
	aG = 0
	goto i
cL:
	cF = O
	goto cM
b5:
	cH = 1
	goto b6
bD:
	cJ = 1
	goto bE
bt:
	cK = n
	goto bu
bv:
	ap = o
	goto bw
bx:
	cL = h
	goto by
bz:
	aq = h
	goto bA
bB:
	cM = c + 48 + v<<3
	if s != 0 {
		goto cN
	}
	fc = int64(*(*int32)(unsafe.Add(a, uint32(cM))))
	Fn27378(m, fc, y, g, k, aq, f, ap, e, b)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	i = d
	goto b
cN:
	fb = *(*int64)(unsafe.Add(a, uint32(cM)))
	Fn27378(m, fb, y, g, k, aq, f, ap, e, b)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	i = d
	goto b
bC:
	cN = (d + 7) & -8
	fd = *(*int64)(unsafe.Add(a, uint32(cN)))
	Fn27378(m, fd, y, g, k, aq, f, ap, e, b)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	i = cN + 8
	goto b
bj:
	cO = n
	goto bk
bl:
	ar = o
	goto bm
bn:
	cP = h
	goto bo
bp:
	as = h
	goto bq
br:
	cQ = c + 48 + v<<3
	if s != 0 {
		goto cO
	}
	fg = int64(*(*uint32)(unsafe.Add(a, uint32(cQ))))
	Fn27378(m, fg, y, g, k, as, f, ar, e, b)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	i = d
	goto b
cO:
	ff = *(*int64)(unsafe.Add(a, uint32(cQ)))
	Fn27378(m, ff, y, g, k, as, f, ar, e, b)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	i = d
	goto b
bs:
	cR = (d + 7) & -8
	fh = *(*int64)(unsafe.Add(a, uint32(cR)))
	Fn27378(m, fh, y, g, k, as, f, ar, e, b)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	i = cR + 8
	goto b
a3:
	cT = c + 48 + v<<3
	goto a4
a5:
	cU = h
	goto a6
a7:
	cV = h
	goto a8
a9:
	a8 = cW
	goto ba
bb:
	aO = 0 - a8
	goto bc
bd:
	Fn27379(m, 32, aO, b)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	a9 = 0
	goto be
bf:
	cY = 0
	goto bg
bh:
	ej = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ej + 1
	goto bi
aM:
	c4 = h
	goto aN
aO:
	c5 = h
	goto aP
aQ:
	c7 = c + 48 + v<<3
	goto aR
aS:
	P = c8
	goto aT
aU:
	c9 = 0
	goto aV
aW:
	if l != 0 {
		goto cP
	}
	bb = n
cQ:
	da = Fn28008(m, P, 0, bb)
	a = m.M
	if da != 0 {
		goto cR
	}
	db = bb
cS:
	aQ = db
	goto aX
cP:
	bb = o
	goto cQ
cR:
	db = da - P
	goto cS
aY:
	be = dc
	goto aZ
a0:
	au = bd - be
	goto a1
a2:
	Fn27379(m, 32, au, b)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	Fn27377(m, P, aQ, b)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	i = bc
	goto b
aH:
	de = c + 48 + v<<3
	goto aI
aJ:
	df = 0
	goto aK
aL:
	ex = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(ex)
	i = dg
	goto b
A:
	if bf != 0 {
		goto cT
	}
	dE = dj
cU:
	i = dE
	goto b
av:
	eT = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(eT)
	goto A
am:
	dk = c + 48 + v<<3
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = 5136718
	dl = 0
	Q = dl
	R = 3
	bk = dl
	goto y
x:
	aT = base.F64_neg(J)
	bg = 45
	goto ar
ap:
	dm = 43
	goto aq
as:
	ez = 8393360
	eA = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	*(*uint8)(unsafe.Add(a, uint32(c)+328)) = uint8(eA)
	fj = *(*int64)(unsafe.Add(a, _consts[122]))
	*(*int64)(unsafe.Add(a, uint32(c)+320)) = fj
	Q = 0
	R = 8
	bk = bg
	goto y
at:
	eB = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+1356)) = uint8(eB)
	*(*uint8)(unsafe.Add(a, uint32(c)+1355)) = uint8(an)
	eC = 42
	*(*uint8)(unsafe.Add(a, uint32(c)+1354)) = uint8(eC)
	eD = 11813
	*(*uint16)(unsafe.Add(a, uint32(c)+1352)) = uint16(eD)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = aT
	if e != 0 {
		goto cV
	}
	dn = o
cW:
	if l != 0 {
		goto cX
	}
	bh = dn
cY:
	do = 0
	if do < bh {
		goto cZ
	}
	aR = do
c0:
	if 350 <= aR {
		goto c1
	}
	bi = aR
c2:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bi
	eE = Fn27984(m, c+320, 1024, c+1352, c+16)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	dq = aR - bi
	bj = eE
	goto au
cV:
	dn = n
	goto cW
cX:
	bh = o
	goto cY
cZ:
	aR = bh
	goto c0
c1:
	bi = 350
	goto c2
aw:
	dr = h
	goto ax
ay:
	ds = h
	goto az
aA:
	bl = dt
	goto aB
aC:
	dv = 0 - bl
	goto aD
aE:
	dw = c + 320
	eK = Fn28022(m, dw)
	a = m.M
	dx = Fn28010(m, dw, 101, eK+1)
	a = m.M
	if dx == 0 {
		goto c3
	}
	bm = dx
c4:
	dA = c + 320
	dB = bm - dA
	Fn27377(m, dA, dB, b)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	Fn27379(m, 48, Q, b)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	Fn27377(m, bm, R-dB, b)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	goto z
c5:
	Fn27377(m, c+320, R, b)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	Fn27379(m, 48, Q, b)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	goto z
c3:
	dy = c + 320
	eL = Fn28022(m, dy)
	a = m.M
	dz = Fn28010(m, dy, 69, eL+1)
	a = m.M
	if dz == 0 {
		goto c5
	}
	bm = dz
	goto c4
aF:
	dD = d
	goto aG
cT:
	dE = d
	goto cU
al:
	eX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eX + 1
	i = d
	goto b
O:
	bq = dO
	goto P
}
func Fn27381(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var h, a, c, d, e, i, j, f, k, l, n, o, g int32
	h = m.G0
	a = h - 32
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a))) = l3
	*(*int64)(unsafe.Add(b, uint32(a)+20)) = 0
	if l1 != 0 {
		c = l0
	} else {
		c = a + 7
	}
	d = 1
	if uint32(l1) <= uint32(d) {
		e = d
	} else {
		e = l1
	}
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = c + e - 1
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = c
	i = 0
	*(*uint8)(unsafe.Add(b, uint32(a)+28)) = uint8(i)
	Fn27376(m, a+8, l2, l3)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		return 0
	}
	f = *(*int32)(unsafe.Add(b, uint32(a)+8))
	k = 0
	*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(k)
	l = *(*int32)(unsafe.Add(b, uint32(a)+12))
	n = *(*int32)(unsafe.Add(b, uint32(a)+24))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(a)+28)))
	m.G0 = a + 32
	if o != 0 {
		g = -1
	} else {
		g = n + (f - l)
	}
	return g
}
func Fn27384(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var k, c, d, f, e, l, g, h, i, j, n, o, a int32
	_ = n
	k = m.G0
	c = k - 16
	m.G0 = c
	d = Fn27826(m, l0)
	b = m.M
	f = Fn28022(m, d)
	b = m.M
	if uint32(l2) <= uint32(f) {
		goto c
	}
	g = f + 1
	if g != 0 {
		goto d
	}
e:
	h = 0
f:
	i = h
g:
	if l1 == 0 {
		goto b
	}
	if i != 0 {
		goto b
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if j == 63 {
		goto b
	}
	if j != 0 {
		goto h
	}
b:
	switch l0 - 1 {
	case 0:
		a = 9099471
		goto a
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	case 4:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	case 7:
		goto o
	case 8:
		goto p
	case 9:
		goto q
	case 10, 16, 18, 24, 35, 45, 46, 48, 49, 55, 61, 64, 66, 69, 71:
		goto r
	case 11:
		goto s
	case 12:
		goto t
	case 13:
		goto u
	case 14:
		goto v
	case 15:
		goto w
	case 17:
		goto x
	case 19:
		goto y
	case 20:
		goto z
	case 21:
		goto A
	case 22:
		goto B
	case 23:
		goto C
	case 25:
		goto D
	case 26:
		goto E
	case 27:
		goto F
	case 28:
		goto G
	case 29:
		goto H
	case 30:
		goto I
	case 31:
		goto J
	case 32:
		goto K
	case 33:
		goto L
	case 34:
		goto M
	case 36:
		goto N
	case 37:
		goto O
	case 38:
		goto P
	case 39:
		goto Q
	case 40:
		goto R
	case 41:
		goto S
	case 42:
		goto T
	case 43:
		goto U
	case 44:
		goto V
	case 47:
		goto W
	case 50:
		goto X
	case 51:
		goto Y
	case 52:
		goto Z
	case 53:
		goto aa
	case 54:
		goto ab
	case 56:
		goto ac
	case 57:
		goto ad
	case 58:
		goto ae
	case 59:
		goto af
	case 60:
		goto ag
	case 62:
		goto ah
	case 63:
		goto ai
	case 65:
		goto aj
	case 67:
		goto ak
	case 68:
		goto al
	case 70:
		goto am
	case 72:
		goto an
	case 73:
		goto ao
	case 74:
		goto ap
	default:
	}
	if l0 == 65536 {
		goto aq
	}
r:
	*(*int32)(unsafe.Add(b, uint32(c))) = l0
	n = Fn27381(m, l1, l2, 8956134, c)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto ar
	}
h:
	a = l1
a:
	m.G0 = c + 16
	return a
c:
	if l2 == 0 {
		h = 68
		goto f
	}
	e = l2 - 1
	if e != 0 {
		goto as
	}
at:
	l = 0
	*(*uint8)(unsafe.Add(b, uint32(l1+e))) = uint8(l)
	i = 68
	goto g
as:
	base.MemoryCopy(m, l1, d, e)
	goto at
d:
	base.MemoryCopy(m, l1, d, g)
	goto e
aq:
	a = 9069563
	goto a
ap:
	a = 9018571
	goto a
ao:
	a = 9008873
	goto a
an:
	a = 9020259
	goto a
am:
	a = 9094428
	goto a
al:
	a = 9046824
	goto a
ak:
	a = 9116001
	goto a
aj:
	a = 9021921
	goto a
ai:
	a = 9109619
	goto a
ah:
	a = 9077725
	goto a
ag:
	a = 9017077
	goto a
af:
	a = 9068229
	goto a
ae:
	a = 9008542
	goto a
ad:
	a = 9064756
	goto a
ac:
	a = 9087683
	goto a
ab:
	a = 9008627
	goto a
aa:
	a = 9058774
	goto a
Z:
	a = 9074094
	goto a
Y:
	a = 9038207
	goto a
X:
	a = 9127614
	goto a
W:
	a = 9078512
	goto a
V:
	a = 9129123
	goto a
U:
	a = 9024755
	goto a
T:
	a = 9018577
	goto a
S:
	a = 9046797
	goto a
R:
	a = 9113727
	goto a
Q:
	a = 9094544
	goto a
P:
	a = 9029201
	goto a
O:
	a = 9069573
	goto a
N:
	a = 9095832
	goto a
M:
	a = 9102677
	goto a
L:
	a = 9087167
	goto a
K:
	a = 9113740
	goto a
J:
	a = 9065666
	goto a
I:
	a = 9058788
	goto a
H:
	a = 9074103
	goto a
G:
	a = 9068286
	goto a
F:
	a = 9084349
	goto a
E:
	a = 9054056
	goto a
D:
	a = 9040495
	goto a
C:
	a = 9077731
	goto a
B:
	a = 9094531
	goto a
A:
	a = 9099459
	goto a
z:
	a = 9027331
	goto a
y:
	a = 9020922
	goto a
x:
	a = 9077941
	goto a
w:
	a = 9087340
	goto a
v:
	a = 9029211
	goto a
u:
	a = 9124206
	goto a
t:
	a = 9123354
	goto a
s:
	a = 9121338
	goto a
q:
	a = 9008861
	goto a
p:
	a = 9094859
	goto a
o:
	a = 9101823
	goto a
n:
	a = 9013205
	goto a
m:
	a = 9074948
	goto a
l:
	a = 9021937
	goto a
k:
	a = 9083701
	goto a
j:
	a = 9106840
	goto a
i:
	a = 9052106
	goto a
ar:
	return 0
}
