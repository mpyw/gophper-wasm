//go:build !arm64 && !amd64

package p61

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p60"
	"math"
	"unsafe"
)

func Fn482(m *base.Module, l0 int32, l1 int32) {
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
	b8 = Fn9565(m, b7, 9289122, b+32)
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
	aS = Fn524(m, aR, ca, 5)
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
	Fn16925(m, v)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+136))
	fK = Fn14297(m, fJ)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	fM = Fn14297(m, w)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	fO = Fn14297(m, x)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	Fn16253(m, t)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	Fn16527(m, u, 219)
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
	k = Fn526(m, cd, 4)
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
	p = Fn536(m, cf, cg, 1, 8623239)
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
	d = Fn16284(m, p, b+136)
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
	a0 = Fn536(m, aZ, cp, 6, 8425811)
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
	aU = Fn15016(m)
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
	aY = Fn15016(m)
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
	aW = Fn9519(m, 1, 72)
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
	cy = Fn16144(m, cx)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if cy != 22 {
		goto Q
	}
	cD = Fn16276(m, d, 2, 0)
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
	Fn15026(m)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	Fn15027(m, 8986537, 239, 8404886)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	ao = 0
	Fn15028(m, 33, 122, ao, ao)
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
	b1 = Fn15016(m)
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
	fG = Fn14297(m, T)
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
	a2 = Fn536(m, a1, cr, 7, 8425811)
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
	Fn15026(m)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	Fn15027(m, 8986537, 228, 8404886)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	a4 = 0
	Fn15028(m, 33, 143, a4, a4)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	H = c
	goto e
Q:
	Fn15026(m)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	Fn15027(m, 8986537, 233, 8404886)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	a5 = 0
	Fn15028(m, 33, 113, a5, a5)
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
	cI = Fn16276(m, d, 2, 0)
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
	Fn15026(m)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	Fn15027(m, 8986537, 252, 8404886)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	ap = 0
	Fn15028(m, 33, 118, ap, ap)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	H = ap
	goto e
h:
	l = Fn16282(m, d)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if l != 0 {
		goto V
	}
W:
	Fn15026(m)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	Fn15027(m, 8986537, 260, 8404886)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	aq = 0
	Fn15028(m, 33, 123, aq, aq)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	H = aq
	goto e
X:
	g = Fn16288(m, d, f, y)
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
	E = Fn16990(m, a7, a8)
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
	cW = Fn16899(m, q+12, f, 4)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	if cW == 0 {
		goto g
	}
	cY = Fn16280(m, d)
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
	c7 = Fn16993(m, E, k, ab, c6)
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
	dg = Fn16978(m, E)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	if 0 < dg {
		goto ap
	}
	bd = *(*int32)(unsafe.Add(a, uint32(E)+100))
	Fn15026(m)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	Fn15027(m, 8986537, 297, 8404886)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	if uint32(bd) <= 103 {
		goto aq
	}
	be = 8590591
ar:
	*(*int32)(unsafe.Add(a, uint32(q))) = be
	Fn15028(m, 33, 117, 8571680, q)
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
	Fn16992(m, E)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	Fn15908(m, C, 8986537, 354)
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
	aP = Fn14320(m, aO)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	e1 = Fn14297(m, aO)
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
	Fn16515(m, g)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	Fn16515(m, e4)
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
	h = Fn16269(m, d, U)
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
	r = Fn15905(m, 4096, 8986537, 319)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	if r == 0 {
		goto aA
	}
	bj = Fn14306(m, h, r, 4096)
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
	dz = Fn14575(m, n, D)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	if dz != 0 {
		goto v
	}
	Fn15026(m)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	Fn15027(m, 8986537, 331, 8404886)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	au = 0
	Fn15028(m, 33, 129, au, au)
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
	c0 = Fn16899(m, q+12, cY, 4)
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
	Fn15026(m)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	Fn15027(m, 8986537, 286, 8404886)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	ar = 0
	Fn15028(m, 33, 524299, ar, ar)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	bQ = ar
	goto as
al:
	dc = Fn17002(m, E, 8677316)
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
	dl = *(*int32)(unsafe.Add(a, uint32(bd<<2)+uint32(_consts[1])))
	be = dl
	goto ar
ay:
	as = Fn14296(m, 23331388)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	if as == 0 {
		goto aF
	}
	bh = 0
	ds = Fn14304(m, as, 130, bh, bh)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	n = as
	goto az
aF:
	Fn15026(m)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	Fn15027(m, 8986537, 311, 8404886)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	at = 0
	Fn15028(m, 33, 524320, at, at)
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
	bl = Fn14306(m, h, r, 4096)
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
	dw = Fn14309(m, n, r, bk)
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
	F = Fn15082(m)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	if F == 0 {
		goto aS
	}
	dS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dT = Fn16144(m, dS)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	if dT == 22 {
		goto w
	}
	dV = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dW = Fn16144(m, dV)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	if dW == 24 {
		goto w
	}
	Fn15026(m)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	Fn15027(m, 8977770, 1060, 8404980)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	bo = 0
	Fn15028(m, 33, 114, bo, bo)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	i = 0
	j = af
b:
	eO = *(*int32)(unsafe.Add(a, uint32(e)+88))
	Fn15908(m, eO, 8977770, 1147)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	Fn15083(m, F)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	Fn15079(m, i)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	m.G0 = e + 96
	if 0 < j {
		goto aT
	}
	Fn15026(m)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	Fn15027(m, 8986537, 343, 8404886)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	aM = 0
	Fn15028(m, 33, 105, aM, aM)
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
	Fn15026(m)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	Fn15027(m, 8977770, 1055, 8404980)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	bn = 0
	Fn15028(m, 33, 524294, bn, bn)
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
	ay = Fn16144(m, d2)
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
	ag = Fn14321(m, bp, 520)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	if ag == 0 {
		goto x
	}
	d5 = Fn14304(m, ag, 120, 0, e+92)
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
	Fn15026(m)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	Fn15027(m, 8977770, 1069, 8404980)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	aL = 0
	Fn15028(m, 33, 108, aL, aL)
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
	eg = Fn15097(m, F, ef)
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
	ej = Fn15092(m, F, e+16, e+12)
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
	bx = Fn16880(m, K, 51, -1)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	if bx < 0 {
		goto p
	}
	em = Fn16881(m, K, bx)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	aD = Fn16889(m, em, 0)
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
	es = Fn16136(m, ay)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	G = Fn15101(m, aw, es, ax)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	if G == 0 {
		goto n
	}
	ev = Fn15089(m, F, G)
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
	bG = Fn14188(m, K, e+88, 23544592)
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
	ey = Fn15090(m, F, bH, bG)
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
	Fn15026(m)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	Fn15027(m, 8977770, 1074, 8404980)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	aA = 0
	Fn15028(m, 33, 786691, aA, aA)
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
	Fn15026(m)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	Fn15027(m, 8977770, P, 8404980)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	bM = 0
	Fn15028(m, 33, O, bM, bM)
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
	bK = Fn16901(m, ae)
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
	eD = Fn15695(m, F, eB, eC, bK, aw, ax)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	if 0 < eD {
		goto a8
	}
	Fn15026(m)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	Fn15027(m, 8977770, 1141, 8404980)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	bL = 0
	Fn15028(m, 33, 105, bL, bL)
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
	eW = Fn14297(m, B)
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
	aj = Fn536(m, bR, e6, 3, 8425811)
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
	Fn8929(m, 0, 2, 8752939, b)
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
	fw = Fn16200(m, 10261, 9166283, T, d, aQ, aQ, aQ)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	if fw != 0 {
		goto u
	}
	b0 = 0
	Fn8929(m, b0, 2, 8832712, b0)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	Fn446(m)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto u
bb:
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	s = Fn16288(m, d, f, e8)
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
	Fn446(m)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	fs = Fn14297(m, aj)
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
	Fn16515(m, s)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	fp = Fn14297(m, aj)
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
	fe = Fn16219(m, aj, al)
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
	bT = Fn15016(m)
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
	Fn8929(m, 0, 2, 8956438, b+16)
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
	bX = Fn15016(m)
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
	bV = Fn9519(m, 1, 72)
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
	b5 = Fn15016(m)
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
	b3 = Fn9519(m, 1, 72)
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
func Fn2134(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[2])))
	if aO == x {
		goto K
	}
L:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[3]))) = 0
	if l3 == -5 {
		goto M
	}
	ef = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[4])))
	if l2 < ef {
		u = x
		goto c
	}
	eg = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[5])))
	if eg < l2 {
		u = x
		goto c
	}
	eh = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[6])))
	if l1 < eh {
		u = x
		goto c
	}
	ei = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[7])))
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
	eC = Fn2089(m, E, ah)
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
	eH = Fn2089(m, 16, eG)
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
	d = Fn9502(m, eL<<(uint(bK)%32))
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
	eQ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[4])))
	if c < eQ {
		S = aJ
		goto e
	}
	eR = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[5])))
	if eR < c {
		S = aJ
		goto e
	}
	eS = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[6])))
	if C < eS {
		S = aJ
		goto e
	}
	eT = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[7])))
	if eT < C {
		S = aJ
		goto e
	}
	eU = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[2])))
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
	Fn2120(m, l0, C, c, l3)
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
	fi = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[4])))
	a6 = r<<2 + 4
	am = r
ae:
	a7 = am + 1
	aM = 0
	if c < fi {
		V = aM
		goto f
	}
	fj = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[5])))
	if fj < c {
		V = aM
		goto f
	}
	fk = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[6])))
	if a7 < fk {
		V = aM
		goto f
	}
	fl = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[7])))
	if fl <= am {
		V = aM
		goto f
	}
	fm = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[2])))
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
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[3]))) = b7
	goto d
o:
	Fn9443(m, aN)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto b
	}
	goto a
M:
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[8])))
	if b8 == 0 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[4])))
	if l2 < b9 {
		H = 0
		goto g
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[5])))
	if ca < l2 {
		H = 0
		goto g
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[6])))
	if l1 < cb {
		H = 0
		goto g
	}
	a8 = 0
	if aO == a8 {
		H = a8
		goto g
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[7])))
	if cc < l1 {
		H = 0
		goto g
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[9])))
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
	cg = Fn2089(m, i, W)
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
	cl = Fn2089(m, 16, ck)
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
	I = Fn9503(m, cn*co, 1)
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
	e = Fn9502(m, cs<<(uint(ba)%32))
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
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[4])))
	if l2 < cu {
		X = an
		goto q
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[5])))
	if cv < l2 {
		X = an
		goto q
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[6])))
	if l1 < cw {
		X = an
		goto q
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[7])))
	if cx < l1 {
		X = an
		goto q
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[2])))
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
	Fn9443(m, I)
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
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[9])))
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
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[4])))
	if b < cJ {
		K = ar
		goto h
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[5])))
	if cK < b {
		K = ar
		goto h
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[6])))
	if t < cL {
		K = ar
		goto h
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[7])))
	if cM < t {
		K = ar
		goto h
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[2])))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[8])))
	if g == 0 {
		goto as
	}
	cU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	as = base.I32_rem_s(t, cU)
	at = 0
	cV = *(*int32)(unsafe.Add(a, uint32(g)+8))
	au = base.I32_rem_s(b, cV)
	cW = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[4])))
	if au < cW {
		j = at
		goto i
	}
	cX = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[5])))
	if cX < au {
		j = at
		goto i
	}
	cY = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[6])))
	if as < cY {
		j = at
		goto i
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[7])))
	if cZ < as {
		j = at
		goto i
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[2])))
	if c0 != 0 {
		goto at
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(g)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4+au<<2)))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(c5+as))))
	j = c6
i:
	c7 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[10])))
	if c7 == j {
		goto au
	}
	bl = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[2])))
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[2])))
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
	di = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[11])))
	dj = Fn2117(m, l0, df, dg, dh, di)
	a = m.M
	bn = dj
ax:
	aa = bn
r:
	bo = 1
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(bo)
	Fn2120(m, l0, t, b, aa)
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
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[9])))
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
	c1 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[9])))
	bk = 2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1+au<<(uint(bk)%32))))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2+as<<(uint(bk)%32))))
	j = c3
	goto i
au:
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[10])))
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
	db = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[11])))
	dc = *(*int32)(unsafe.Add(a, uint32(av+1040)))
	dd = *(*int32)(unsafe.Add(a, uint32(av+2064)))
	aa = da<<(uint(bm)%32) + db<<24 + dc<<8 + dd
	goto r
aw:
	aR = 255
	de = Fn2117(m, l0, int32(uint32(j)>>16)&aR, int32(uint32(j)>>8)&aR, j&aR, int32(uint32(j)>>24)&127)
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
	do = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[4])))
	if b < do {
		N = ay
		goto j
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[5])))
	if dp < b {
		N = ay
		goto j
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[6])))
	if q < dq {
		N = ay
		goto j
	}
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[7])))
	if dr < q {
		N = ay
		goto j
	}
	ds = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[2])))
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
	h = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[8])))
	if h == 0 {
		goto aL
	}
	dz = *(*int32)(unsafe.Add(a, uint32(h)+4))
	az = base.I32_rem_s(q, dz)
	aA = 0
	dA = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aB = base.I32_rem_s(b, dA)
	dB = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[4])))
	if aB < dB {
		k = aA
		goto k
	}
	dC = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[5])))
	if dC < aB {
		k = aA
		goto k
	}
	dD = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[6])))
	if az < dD {
		k = aA
		goto k
	}
	dE = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[7])))
	if dE < az {
		k = aA
		goto k
	}
	dF = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[2])))
	if dF != 0 {
		goto aM
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(h)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ+aB<<2)))
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(dK+az))))
	k = dL
k:
	dM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[10])))
	if dM == k {
		goto aN
	}
	by = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[2])))
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[2])))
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
	dX = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[11])))
	dY = Fn2117(m, l0, dU, dV, dW, dX)
	a = m.M
	bA = dY
aQ:
	ae = bA
t:
	bB = 1
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(bB)
	Fn2120(m, l0, q, b, ae)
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
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[9])))
	du = *(*int32)(unsafe.Add(a, uint32(dt+b<<2)))
	dv = *(*int32)(unsafe.Add(a, uint32(du+aV)))
	N = dv
	goto j
aL:
	ae = -1
	goto t
aM:
	dG = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[9])))
	bx = 2
	dH = *(*int32)(unsafe.Add(a, uint32(dG+aB<<(uint(bx)%32))))
	dI = *(*int32)(unsafe.Add(a, uint32(dH+az<<(uint(bx)%32))))
	k = dI
	goto k
aN:
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[10])))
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
	dQ = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[11])))
	dR = *(*int32)(unsafe.Add(a, uint32(aC+1040)))
	dS = *(*int32)(unsafe.Add(a, uint32(aC+2064)))
	ae = dP<<(uint(bz)%32) + dQ<<24 + dR<<8 + dS
	goto t
aP:
	aW = 255
	dT = Fn2117(m, l0, int32(uint32(k)>>16)&aW, int32(uint32(k)>>8)&aW, k&aW, int32(uint32(k)>>24)&127)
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
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[4])))
	if b < d3 {
		P = aF
		goto l
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[5])))
	if d4 < b {
		P = aF
		goto l
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[6])))
	if O < d5 {
		P = aF
		goto l
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[7])))
	if d6 <= ag {
		P = aF
		goto l
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[2])))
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
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[9])))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8+b<<2)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9+aZ)))
	P = ea
	goto l
N:
	ej = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[9])))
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
	ep = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[4])))
	if z < ep {
		Q = aG
		goto m
	}
	eq = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[5])))
	if eq < z {
		Q = aG
		goto m
	}
	er = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[6])))
	if F < er {
		Q = aG
		goto m
	}
	es = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[7])))
	if es < F {
		Q = aG
		goto m
	}
	et = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[2])))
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
	Fn2120(m, l0, F, z, l3)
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
	eu = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[9])))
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
	eV = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[9])))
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
	e4 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[4])))
	if c < e4 {
		T = aL
		goto n
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[5])))
	if e5 < c {
		T = aL
		goto n
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[6])))
	if G < e6 {
		T = aL
		goto n
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[7])))
	if e7 < G {
		T = aL
		goto n
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[2])))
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
	Fn2120(m, l0, G, c, l3)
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
	e9 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[9])))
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
	fn = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[9])))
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
func Fn4751(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int64)(unsafe.Add(a, _consts[12])) = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = Z
	aU = Fn9188(m, Z)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	if aU == 0 {
		goto O
	}
	c = Fn9498(m, 1, 232)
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
	Fn11260(m, ab, 112, 3602, 0)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	aY = 0
	Fn11260(m, c+124, 4, aY, aY)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	aZ = 0
	Fn11260(m, c+80, 4, aZ, aZ)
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
	Fn4827(m, a1, l0+a0)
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = l2
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bI
	if l2 != 0 {
		goto T
	}
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = bJ
	L = int32(*(*uint16)(unsafe.Add(a, uint32(c)+228)))
	if L&32 == bJ {
		goto U
	}
	if L&128 != 0 {
		goto V
	}
	bK = 8628645
W:
	z = bK
h:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = z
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
	B = Fn9500(m, cc, A)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	at = -48
ae:
	cd = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[18])))
	C = Fn28022(m, cd)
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
	eQ = Fn28022(m, B)
	a = m.M
	ck = Fn28010(m, B, 46, eQ+1)
	a = m.M
	if ck == 0 {
		goto ai
	}
	cl = ck
ah:
	eR = 0
	*(*uint8)(unsafe.Add(a, uint32(cl))) = uint8(eR)
ai:
	az = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if eS == 46 {
		goto aj
	}
	cn = az
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = B
	co = 0
	eT = Fn11852(m, b+4472, co, 8562526, b+112)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	Fn9443(m, B)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	eW = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cp = Fn9500(m, R, eW-A)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cp
	eY = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eY
	g = Fn11854(m, 0, 8559703, b+96)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	e2 = Fn28022(m, e1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g + e0 - e2 + 15
	Fn9443(m, cp)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	Fn9443(m, e4)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	e6 = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if e6 != 1 {
		goto z
	}
	e7 = 25547688
	cq = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cq == 0 {
		goto al
	}
	aA = cq
am:
	aB = *(*int32)(unsafe.Add(a, _consts[20]))
	fa = *(*int32)(unsafe.Add(a, _consts[21]))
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
	fd = Fn28009(m, V+16, g+16, ct)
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
	ff = *(*int32)(unsafe.Add(a, _consts[22]))
	fg = Fn10008(m, ff, 0, 8442376, b+80)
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
	Fn9443(m, h)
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
	Fn4817(m, i+200)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	Fn11320(m, i+36)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	Fn11320(m, i+124)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	Fn11320(m, i+80)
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
	Fn9443(m, w)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
k:
	Fn9443(m, i)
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
	c5 = *(*int32)(unsafe.Add(a, _consts[23]))
	aV = 0
	c6 = Fn10008(m, c5, aV, 8832411, aV)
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
	b9 = 9189772
aw:
	z = b9
	goto h
T:
	eq = Fn28022(m, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = eq
	l = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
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
	bN = 8621488
aF:
	if N == 1048576 {
		goto aG
	}
	bO = bN
aH:
	z = bO
	goto h
o:
	Fn4817(m, a1)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	Fn11320(m, ab)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	em = *(*int32)(unsafe.Add(a, uint32(c)+180))
	en = Fn9235(m, em, 3)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	Fn9443(m, c)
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
	ei = Fn10008(m, a8, 0, 8503025, b+160)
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
	dq = Fn4887(m, b+208, b+320, 1)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	if dq == -1 {
		goto aO
	}
	bb = 0
	dx = Fn4878(m, b+208, bb, bb)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	dz = *(*int32)(unsafe.Add(a, uint32(a6)+104))
	dA = Fn4876(m, b+208, 0)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	dC = *(*int32)(unsafe.Add(a, uint32(b)+208))
	dD = Fn9258(m, dA, a6, dC, 0)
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
	Fn4828(m, b+232)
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
	bC = Fn11775(m, K+16, d8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = bC
	bD = bC
aW:
	*(*uint16)(unsafe.Add(a, uint32(b)+312)) = uint16(bD)
aX:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 0
	bE = Fn11291(m, ab, d9, b+320)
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
	Fn4892(m, c, bF+16, eg)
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
	do = Fn9499(m, a5)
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
	a8 = *(*int32)(unsafe.Add(a, _consts[24]))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if ba == 0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a7
	dt = Fn10008(m, a8, 0, 8570761, b+176)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	dv = *(*int32)(unsafe.Add(a, uint32(b)+320))
	Fn9443(m, dv)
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
	dI = *(*int32)(unsafe.Add(a, _consts[24]))
	dJ = Fn10008(m, dI, 0, 8502954, b+192)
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
	ee = Fn9472(m)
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
	ec = Fn9441(m, 112)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	an = ec
	goto bi
V:
	bK = 8629524
	goto W
aD:
	ao = L & 128
	if N == 2097152 {
		goto au
	}
	if ao != 0 {
		goto bj
	}
	bL = 8389781
bk:
	if N == 1048576 {
		z = bL
		goto h
	}
	if ao != 0 {
		goto bl
	}
	bM = 8620625
bm:
	z = bM
	goto h
bj:
	bL = 8389786
	goto bk
bl:
	bM = 8620648
	goto bm
aE:
	bN = 9189786
	goto aF
aG:
	bO = 8389794
	goto aH
d:
	if uint32(r) < 2 {
		goto X
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	b7 = *(*int32)(unsafe.Add(a, _consts[22]))
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+228)))
	if eG&128 != 0 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b6
	eJ = Fn10008(m, b7, 0, 8566326, b+128)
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = 8871361
	r = 3
	goto d
ax:
	er = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if er != 46 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = 8871333
	r = 4
	goto d
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = 8602078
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = v
	r = u
	goto d
bp:
	bZ = 4
	b0 = 8871333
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
	b2 = 8871361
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = 8740366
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
	bX = 8602078
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bX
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
	bT = 8602078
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = bQ ^ -1 + (d + 1)
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bR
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
		v = 8620522
		goto f
	default:
		goto n
	case 5:
		goto bv
	}
bG:
	bP = l + 1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bP
	bQ = bP
	goto bH
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = 8740355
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = bV
	bW = l + bU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bW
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
	eH = Fn10008(m, b7, 0, 8566321, b+144)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	i = c
	goto e
av:
	b9 = 9189777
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
	eO = Fn28022(m, cb)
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = cm
	cn = cm
	goto ak
z:
	fi = 25547364
	cw = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cw == 0 {
		goto bJ
	}
	aG = cw
bK:
	aH = *(*int32)(unsafe.Add(a, _consts[26]))
	fl = *(*int32)(unsafe.Add(a, _consts[27]))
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
	fo = Fn28009(m, X+16, g+16, cz)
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
	fA = Fn9266(m, G, cK, b+320, cK)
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
	fY = Fn4831(m, G, cM, cL, b+4428, 0, cQ, cQ)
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
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f1
	f2 = *(*int32)(unsafe.Add(a, _consts[22]))
	f3 = Fn10008(m, f2, 0, 8566280, b+48)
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
	e8 = Fn11774(m, g)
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
	gs = *(*int32)(unsafe.Add(a, _consts[22]))
	gt = Fn10008(m, gs, 0, 8500280, b - -64)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	s = c
	goto i
bJ:
	fj = Fn11774(m, g)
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
	Fn4816(m, c)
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
	f9 = Fn4822(m, e, 0, 1, b+4436)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	gb = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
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
	Fn9443(m, h)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
u:
	cU = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = cU
	gm = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	if gm&64 != 0 {
		goto b3
	}
	cV = 262
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = cV
	gn = int32(*(*uint16)(unsafe.Add(a, uint32(e)+228)))
	if gn&128 != 0 {
		goto b5
	}
	cW = 25547316
b6:
	gp = *(*int32)(unsafe.Add(a, uint32(cW)))
	gq = Fn9575(m, b+4456, gp, 1, b+4440, 0)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	if gq != 0 {
		i = F
		goto e
	}
	cX = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	if cX == 0 {
		i = F
		goto e
	}
	H = cX
	goto j
bS:
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f6
	if E == e {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 0
	goto g
bQ:
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	fC = *(*int32)(unsafe.Add(a, _consts[22]))
	fD = Fn10008(m, fC, 0, 8668630, b)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	goto M
bR:
	aS = 1
	fG = Fn4831(m, G, cM, cL, b+4428, aS, aS, aS)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	if fG != 0 {
		goto b7
	}
	fN = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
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
	fR = Fn9500(m, G, cO)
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	fW = Fn11293(m, 25547412, p, b+4480)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	goto g
b7:
	fI = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fJ
	fK = *(*int32)(unsafe.Add(a, _consts[22]))
	fL = Fn10008(m, fK, 0, 8566285, b+32)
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
	fP = Fn9501(m, G, cO)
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	f7 = Fn11293(m, 25547364, p, b+4480)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	goto b0
b1:
	gc = Fn11316(m, 25547364, p)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	ge = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ge
	gf = *(*int32)(unsafe.Add(a, _consts[22]))
	gg = Fn10008(m, gf, 0, 8580673, b+16)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	gi = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	Fn9443(m, gi)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	s = 0
	goto i
b2:
	Fn28045(m, h)
	a = m.M
	goto u
b3:
	cV = 6
	goto b4
b5:
	cW = 25547308
	goto b6
aq:
	Fn28045(m, h)
	a = m.M
	i = s
	goto e
ar:
	gB = Fn9235(m, c0, 3)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	goto as
at:
	Fn28045(m, w)
	a = m.M
	goto k
}
func Fn7193(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var J, b1, b, aG, b2, af, b3, aH, b4, b5, ag, aI, b6, b7, b8, K int32
	var b9, aJ, ca, cb, aK, L, cc, cd, ce, aL, ah, B, cf, ai, aM, aN int32
	var aO, cg, aj, c, N, ch, d, ci, cj, e, ck, aP, aQ, aR, aS, aT int32
	var cl, O, P, cm, aU, aV, aW, s, t, aX, C, cn, aY, aZ, co, cp int32
	var cq, cr, cs, j, ct, cu, r, a0, cv, a1, cw, cx, k, Q, cy, ak int32
	var a2, R, cz, a3, a4, cA, S, a5, cB, a6, cC, a7, cD, cE, l, cF int32
	var a8, al, a9, T, cG, U, ba, cH, cI, bb, cJ, cK, cL, cM, cN, am int32
	var bc, cO, cP, cQ, n, u, cR, V, bd, W, cS, D, an, cT, cU, cV int32
	var ao, be, cW, cX, cY, o, v, cZ, X, bf, Y, c0, E, ap, c1, bg int32
	var c2, c3, c4, aq, bh, c5, c6, c7, bi, bj, p, c8, ar, bk, F, f int32
	var w, bl, c9, G, as, bm, Z, bn, bo, bp, bq, aa, br, at, bs, da int32
	var bt, bu, bv, ab, db, dc, bw, H, dd, au, bx, de, df, dg, by, bz int32
	var q, dh, av, bA, bB, bC, g, x, bD, di, I, aw, bE, ac, bF, bG int32
	var bH, bI, ad, bJ, ax, bK, dj, bL, bM, bN, ae, dk, dl, bO, dm, dn int32
	var do, dp, dq, dr, bP, bQ, ay, az, aA, aB, ds int32
	var y, h, bR, aC, bS, aD, i, z, A, bT, aE, dt, bU, du, bV, dv float64
	var bW, dw, bX, aF, dx, bY, dy, bZ, dz, b0, dA, dB float64
	_, _, _ = cL, c3, do
	J = 0
	b1 = m.G0
	b = b1 - 256
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = J
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aG&-2 != 2 {
		goto n
	}
	af = l0 + 48
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if uint32((b3-4)&255) <= 2 {
		goto o
	}
	aH = 1
	b4 = Fn9558(m, af, b+252, aH)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if b4 == 0 {
		bP = aH
		bQ = af
		goto g
	}
p:
	ag = l0 - -64
	aI = 2
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if uint32((b6-4)&255) <= uint32(aI) {
		goto q
	}
	b7 = Fn9558(m, ag, b+248, 2)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if b7 == 0 {
		bP = aI
		bQ = ag
		goto g
	}
r:
	if aG == 2 {
		goto h
	}
	K = l0 + 80
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if b9&254 == 4 {
		goto s
	}
	aJ = 3
	ca = Fn9557(m, K, b+244, aJ)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if ca != 0 {
		goto h
	}
	ay = 22
	az = aJ
	aA = K
	aB = 9
i:
	Fn9530(m, aB, az, 0, ay, aA)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
b:
	m.G0 = b + 256
	return
n:
	Fn9529(m, 2, 3)
	a = m.M
	b2 = m.ExcPending
	if b2 == 0 {
		ay = 0
		az = J
		aA = J
		aB = 1
		goto i
	}
a:
	return
g:
	ay = 24
	az = bP
	aA = bQ
	aB = 9
	goto i
o:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = af
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ag
	goto r
j:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+252))
	d = Fn7194(m, ch, 1, b+212, b+216)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b)+248))
	e = Fn7194(m, cj, 2, b+196, b+200)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	if base.B2i32(uint32(e) < 6)&base.B2i32(uint32(d) <= 5) == 0 {
		goto t
	}
	aU = d
	aV = e
u:
	aW = 5
	if aj|(base.B2i32(aV == aW)|base.B2i32(aU == aW)) == 1 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+212))
	t = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if s <= t {
		goto v
	}
	aX = s - t
	if uint32(aX) < uint32(c) {
		goto c
	}
	C = base.I32_div_u_s(aX, c)
	if uint32(C) < 33554431 {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b+128))) = 33554432
	*(*int64)(unsafe.Add(a, uint32(b+120))) = base.I64_extend_i32_u(C)
	*(*int32)(unsafe.Add(a, uint32(b+112))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = base.I64_extend_i32_u(C - 33554431)
	Fn11882(m, 9217177, b+96)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	goto b
k:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(L)+8)))
	if cc == 5 {
		goto x
	}
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	if B < 0 {
		goto y
	}
	ai = B
z:
	aM = ai
	aN = int32(uint32(B) >> 31)
	aD = base.F64_convert_i32_u(ai)
	aO = 0
A:
	if base.F64_ne(aD, float64(0)) != 0 {
		aj = aO
		c = aM
		N = aN
		i = aD
		goto j
	}
	Fn9538(m, 3, 9213491, 0)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto b
h:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if aK != 0 {
		L = aK
		goto k
	}
	aj = 0
	c = 1
	N = J
	i = float64(1)
	goto j
s:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = K
	L = K
	goto k
x:
	y = *(*float64)(unsafe.Add(a, uint32(L)))
	if base.F64_eq(base.F64_abs(y), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto B
	}
	if base.F64_ne(y, y) != 0 {
		goto C
	}
	aL = base.F64_lt(y, float64(0))
	if aL != 0 {
		goto D
	}
	h = y
E:
	if base.F64_gt(h, float64(2.147483647e+09))|base.F64_lt(h, float64(-2.147483648e+09)) != 0 {
		goto F
	}
	ah = base.I32_trunc_sat_f64_s(h)
G:
	aM = ah
	aN = aL
	aD = h
	aO = base.F64_ne(base.F64_convert_i32_s(ah), h)
	goto A
B:
	Fn9538(m, 3, 8935923, 0)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto b
C:
	Fn9538(m, 3, 8935885, 0)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto b
D:
	h = base.F64_neg(y)
	goto E
F:
	bR = float64(4.294967296e+09)
	aC = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), bR)), h)
	if base.F64_lt(aC, float64(0)) != 0 {
		goto H
	}
	bS = aC
I:
	ah = base.I32_trunc_sat_f64_u(bS)
	goto G
H:
	bS = base.F64_add(base.F64_ceil(aC), bR)
	goto I
y:
	if B != -2147483648 {
		ai = 0 - B
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = -2147483648
	Fn9538(m, 3, 8957869, b+192)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto b
c:
	Fn9538(m, 3, 9240034, 0)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto b
e:
	Fn9538(m, 3, 8551324, 0)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto b
v:
	if s < t {
		goto J
	}
	bO = Fn11261(m)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 4
	dn = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = dn
	do = Fn11309(m, bO, b+224)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto b
w:
	aq = C + 1
	bh = Fn11264(m, aq)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = bh
	c6 = Fn11271(m, bh)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	if c6 == -1 {
		goto b
	}
	bi = 3
	bj = aq & bi
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	c8 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(p)+20))
	bk = c8 + ar<<4
	if uint32(C) < uint32(bi) {
		goto K
	}
	F = 0
	f = bk
	w = F
	bl = F
L:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	G = 4
	*(*int32)(unsafe.Add(a, uint32(f+8))) = G
	*(*int32)(unsafe.Add(a, uint32(f))) = c9 + w
	as = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(f+56))) = G
	*(*int32)(unsafe.Add(a, uint32(f+40))) = G
	*(*int32)(unsafe.Add(a, uint32(f+24))) = G
	*(*int32)(unsafe.Add(a, uint32(f+48))) = as + (w + c*-3)
	*(*int32)(unsafe.Add(a, uint32(f+32))) = as + (w + (F - c<<1))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = as + (w + (F - c))
	bm = f - -64
	Z = bl - G
	if F-aq&67108860 != Z {
		f = bm
		w = w - c<<2
		bl = Z
		goto L
	}
	bn = ar - Z
	if bj == 0 {
		ab = bn
		goto M
	}
	bo = bm
	bp = bn
	bq = 0 - Z
N:
	aa = bo
	br = bp
	at = 0 - bq*c
	bs = bj
O:
	da = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(aa+8))) = 4
	*(*int32)(unsafe.Add(a, uint32(aa))) = da + at
	bt = 1
	bu = br + bt
	bv = bs - bt
	if bv != 0 {
		aa = aa + 16
		br = bu
		at = at - c
		bs = bv
		goto O
	}
	ab = bu
M:
	*(*int32)(unsafe.Add(a, uint32(p)+36)) = ab
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = 0
	db = *(*int32)(unsafe.Add(a, uint32(p)+20))
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = ab
	dc = *(*int32)(unsafe.Add(a, uint32(p)+24))
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = dc + (ab - db)
	goto b
P:
	if base.F64_lt(z, A) != 0 {
		goto Q
	}
	bg = Fn11261(m)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 5
	dB = *(*float64)(unsafe.Add(a, uint32(b)+216))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = dB
	c3 = Fn11309(m, bg, b+224)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto b
R:
	dt = Fn7678(m, aE, 0, 1)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	am = base.I32_trunc_sat_f64_u(dt)
	bc = Fn11264(m, am)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = bc
	cP = Fn11271(m, bc)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	if cP == -1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if am == 0 {
		goto S
	}
	bU = *(*float64)(unsafe.Add(a, uint32(b)+216))
	du = *(*float64)(unsafe.Add(a, uint32(b)+200))
	if base.F64_ge(bU, du) == 0 {
		goto T
	}
	cR = *(*int32)(unsafe.Add(a, uint32(n)+16))
	V = cR + u<<4
	bd = 0
	bV = bU
U:
	*(*float64)(unsafe.Add(a, uint32(V))) = bV
	*(*int32)(unsafe.Add(a, uint32(V+8))) = 5
	W = bd + 1
	if uint32(am) <= uint32(W) {
		goto V
	}
	dv = *(*float64)(unsafe.Add(a, uint32(b)+216))
	bW = base.F64_sub(dv, base.F64_mul(i, base.F64_convert_i32_u(W)))
	dw = *(*float64)(unsafe.Add(a, uint32(b)+200))
	if base.F64_ge(bW, dw) != 0 {
		V = V + 16
		bd = W
		bV = bW
		goto U
	}
V:
	cS = *(*int32)(unsafe.Add(a, uint32(n)+20))
	D = u + W
	an = cS
l:
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = D
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = 0
	cT = *(*int32)(unsafe.Add(a, uint32(n)+24))
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = cT + (D - an)
	goto b
W:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+252))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(cs)+16)))
	ct = *(*int32)(unsafe.Add(a, uint32(b)+248))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+16)))
	if uint32(r) < uint32(j) {
		goto X
	}
	if uint32(j) < uint32(r) {
		goto Y
	}
	bb = Fn11261(m)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 6
	cK = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cK
	cL = Fn11309(m, bb, b+224)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto b
d:
	z = *(*float64)(unsafe.Add(a, uint32(b)+216))
	A = *(*float64)(unsafe.Add(a, uint32(b)+200))
	if base.F64_gt(z, A) == 0 {
		goto P
	}
	bT = base.F64_sub(z, A)
	if base.F64_lt(bT, i) != 0 {
		goto c
	}
	aE = base.F64_add(base.F64_div(bT, i), float64(1))
	if base.F64_ge(aE, float64(3.3554432e+07)) == 0 {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(b+32))) = 4719772409484279808
	*(*float64)(unsafe.Add(a, uint32(b+24))) = i
	*(*float64)(unsafe.Add(a, uint32(b+16))) = z
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = A
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_add(aE, float64(-3.3554432e+07))
	Fn11882(m, 8772886, b)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto b
Z:
	if aj == 0 {
		goto W
	}
	aY = 6
	if base.B2i32(d != aY)&base.B2i32(e != aY) != 0 {
		goto d
	}
	aZ = 0
	Fn8929(m, aZ, 2, 9212755, aZ)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, _consts[34]))
	if cp != 0 {
		goto b
	}
	goto d
t:
	if base.B2i32(5 < uint32(e))&base.B2i32(6 <= uint32(d)) != 0 {
		goto Z
	}
	if uint32(d) <= 5 {
		goto aa
	}
	if 5 < uint32(e) {
		O = d
		P = e
		goto f
	}
	aQ = 4
	if d == 7 {
		O = aQ
		P = e
		goto f
	}
	aR = aQ
	aS = e
	aT = 9212857
ab:
	Fn8929(m, 0, 2, aT, 0)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	O = aR
	P = aS
f:
	cm = *(*int32)(unsafe.Add(a, _consts[34]))
	if cm != 0 {
		goto b
	}
	aU = O
	aV = P
	goto u
aa:
	aP = 4
	if e == 7 {
		O = d
		P = aP
		goto f
	}
	aR = d
	aS = aP
	aT = 9212990
	goto ab
X:
	a0 = j - r
	if a0 < c {
		goto c
	}
	cv = base.I32_div_s(a0, c)
	a1 = Fn11264(m, cv+1)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = a1
	Fn11270(m, a1)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if uint32(j) < uint32(r) {
		goto ac
	}
	cy = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ak = j
	a2 = Q
	R = cy + Q<<4
ad:
	cz = *(*int32)(unsafe.Add(a, uint32(ak&255<<2)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(R+8))) = 6
	*(*int32)(unsafe.Add(a, uint32(R))) = cz
	a3 = a2 + 1
	a4 = ak - c
	if r <= a4 {
		ak = a4
		a2 = a3
		R = R + 16
		goto ad
	}
	cA = *(*int32)(unsafe.Add(a, uint32(k)+20))
	S = a3
	a5 = cA
ae:
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = S
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = 0
	cB = *(*int32)(unsafe.Add(a, uint32(k)+24))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = cB + (S - a5)
	goto b
ac:
	S = Q
	a5 = Q
	goto ae
Y:
	if N != 0 {
		goto e
	}
	a6 = r - j
	if a6 < c {
		goto c
	}
	cC = base.I32_div_s(a6, c)
	a7 = Fn11264(m, cC+1)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = a7
	Fn11270(m, a7)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	cF = *(*int32)(unsafe.Add(a, uint32(l)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	al = j
	a9 = a8
	T = cF + a8<<4
af:
	cG = *(*int32)(unsafe.Add(a, uint32(al&255<<2)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(T+8))) = 6
	*(*int32)(unsafe.Add(a, uint32(T))) = cG
	U = a9 + 1
	ba = al + c
	if ba <= r {
		al = ba
		a9 = U
		T = T + 16
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = U
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = 0
	cH = *(*int32)(unsafe.Add(a, uint32(l)+20))
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = U
	cI = *(*int32)(unsafe.Add(a, uint32(l)+24))
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = cI - cH + U
	goto b
S:
	D = u
	an = u
	goto l
T:
	D = u
	an = u
	goto l
Q:
	if N != 0 {
		goto e
	}
	bX = base.F64_sub(A, z)
	if base.F64_lt(bX, i) != 0 {
		goto c
	}
	aF = base.F64_add(base.F64_div(bX, i), float64(1))
	if base.F64_ge(aF, float64(3.3554432e+07)) != 0 {
		goto ag
	}
	dx = Fn7678(m, aF, 0, 1)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	ao = base.I32_trunc_sat_f64_u(dx)
	be = Fn11264(m, ao)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = be
	cX = Fn11271(m, be)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	if cX == -1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if ao == 0 {
		goto ah
	}
	bY = *(*float64)(unsafe.Add(a, uint32(b)+216))
	dy = *(*float64)(unsafe.Add(a, uint32(b)+200))
	if base.F64_le(bY, dy) == 0 {
		goto ai
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(o)+16))
	X = cZ + v<<4
	bf = 0
	bZ = bY
aj:
	*(*float64)(unsafe.Add(a, uint32(X))) = bZ
	*(*int32)(unsafe.Add(a, uint32(X+8))) = 5
	Y = bf + 1
	if uint32(ao) <= uint32(Y) {
		goto ak
	}
	dz = *(*float64)(unsafe.Add(a, uint32(b)+216))
	b0 = base.F64_add(base.F64_mul(i, base.F64_convert_i32_u(Y)), dz)
	dA = *(*float64)(unsafe.Add(a, uint32(b)+200))
	if base.F64_le(b0, dA) != 0 {
		X = X + 16
		bf = Y
		bZ = b0
		goto aj
	}
ak:
	c0 = *(*int32)(unsafe.Add(a, uint32(o)+20))
	E = v + Y
	ap = c0
m:
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = E
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = 0
	c1 = *(*int32)(unsafe.Add(a, uint32(o)+24))
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = c1 + (E - ap)
	goto b
ag:
	*(*int64)(unsafe.Add(a, uint32(b+80))) = 4719772409484279808
	*(*float64)(unsafe.Add(a, uint32(b+72))) = i
	*(*float64)(unsafe.Add(a, uint32(b - -64))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+56)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_add(aF, float64(-3.3554432e+07))
	Fn11882(m, 8772886, b+48)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	goto b
ah:
	E = v
	ap = v
	goto m
ai:
	E = v
	ap = v
	goto m
K:
	bo = bk
	bp = ar
	bq = 0
	goto N
J:
	if N != 0 {
		goto e
	}
	bw = t - s
	if uint32(bw) < uint32(c) {
		goto c
	}
	H = base.I32_div_u_s(bw, c)
	if 33554431 <= uint32(H) {
		goto al
	}
	au = H + 1
	bx = Fn11264(m, au)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = bx
	df = Fn11271(m, bx)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	if df == -1 {
		goto b
	}
	by = 3
	bz = au & by
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	dh = *(*int32)(unsafe.Add(a, uint32(q)+16))
	av = *(*int32)(unsafe.Add(a, uint32(q)+20))
	bA = dh + av<<4
	bB = 0
	if uint32(by) <= uint32(H) {
		goto am
	}
	bG = bA
	bH = av
	bI = bB
an:
	ad = bG
	bJ = bH
	ax = bI * c
	bK = bz
ao:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(ad+8))) = 4
	*(*int32)(unsafe.Add(a, uint32(ad))) = dj + ax
	bL = 1
	bM = bJ + bL
	bN = bK - bL
	if bN != 0 {
		ad = ad + 16
		bJ = bM
		ax = ax + c
		bK = bN
		goto ao
	}
	ae = bM
ap:
	*(*int32)(unsafe.Add(a, uint32(q)+36)) = ae
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = 0
	dk = *(*int32)(unsafe.Add(a, uint32(q)+20))
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = ae
	dl = *(*int32)(unsafe.Add(a, uint32(q)+24))
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = dl + (ae - dk)
	goto b
al:
	*(*int64)(unsafe.Add(a, uint32(b+176))) = 33554432
	*(*int64)(unsafe.Add(a, uint32(b+168))) = base.I64_extend_i32_u(H)
	*(*int32)(unsafe.Add(a, uint32(b+160))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = base.I64_extend_i32_u(H - 33554431)
	Fn11882(m, 9217177, b+144)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto b
am:
	bC = 0
	g = bA
	x = bB
	bD = bC
aq:
	di = *(*int32)(unsafe.Add(a, uint32(b)+212))
	I = 4
	*(*int32)(unsafe.Add(a, uint32(g+8))) = I
	*(*int32)(unsafe.Add(a, uint32(g))) = di + x
	aw = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(g+56))) = I
	*(*int32)(unsafe.Add(a, uint32(g+40))) = I
	*(*int32)(unsafe.Add(a, uint32(g+24))) = I
	*(*int32)(unsafe.Add(a, uint32(g+48))) = aw + (x + c*3)
	*(*int32)(unsafe.Add(a, uint32(g+32))) = aw + (x + c<<1)
	*(*int32)(unsafe.Add(a, uint32(g+16))) = aw + (x + c)
	bE = g - -64
	ac = bD - I
	if bC-au&67108860 != ac {
		g = bE
		x = x + c<<2
		bD = ac
		goto aq
	}
	bF = av - ac
	if bz == 0 {
		ae = bF
		goto ap
	}
	bG = bE
	bH = bF
	bI = 0 - ac
	goto an
}
func Fn8257(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	g5 = Fn8260(m, l0+8, bP, l3)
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
	hs = Fn8234(m, l0, ep, int32(uint32(eK&8)>>(uint(eJ)%32))|base.B2i32(hr == 1), l3)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	if hs == 0 {
		goto ao
	}
	Fn8243(m, l0, l3)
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
	is = Fn8261(m, B, y+12, X)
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
	h8 = Fn8260(m, c+56, ci, v)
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
	io = Fn8260(m, c - -64, cr, v)
	a = m.M
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	fO = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if io != 0 {
		goto aA
	}
	Fn8256(m, c, fO, v)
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
	Fn8256(m, l0, 0, l3)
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
	gB = Fn8260(m, l0+16, bx, l3)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	if gB != 0 {
		goto aU
	}
B:
	Fn8256(m, l0, A, l3)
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
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(cN)+uint32(_consts[35]))))
	cO = fV
	goto aW
aX:
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(cP)+uint32(_consts[35]))))
	cQ = fX
	goto aY
aZ:
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(cR)+uint32(_consts[36]))))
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
	dF = Fn8237(m, gr)
	a = m.M
	dG = Fn8237(m, gq)
	a = m.M
	dH = dF<<4 + dG
	gs = Fn8264(m, dH)
	a = m.M
	if gs != 0 {
		goto b3
	}
	gt = 37
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(gt)
	dI = 1
	gu = Fn8238(m, dF, dI)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(s)+1)) = uint8(gu)
	gv = Fn8238(m, dG, dI)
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
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(dZ)+uint32(_consts[35]))))
	d0 = gO
	goto b5
b6:
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(d1)+uint32(_consts[35]))))
	d2 = gQ
	goto b7
b8:
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(d3)+uint32(_consts[36]))))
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
	d9 = Fn8237(m, gV)
	a = m.M
	ea = Fn8237(m, gU)
	a = m.M
	eb = d9<<4 + ea
	gW = Fn8264(m, eb)
	a = m.M
	if gW != 0 {
		goto ci
	}
	gX = 37
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(gX)
	ec = 1
	gY = Fn8238(m, d9, ec)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(t)+1)) = uint8(gY)
	gZ = Fn8238(m, ea, ec)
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
	Fn8256(m, l0, en, l3)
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
	et = Fn8237(m, hc)
	a = m.M
	eu = Fn8237(m, hb)
	a = m.M
	ev = et<<4 + eu
	hd = Fn8264(m, ev)
	a = m.M
	if hd != 0 {
		goto cs
	}
	he = 37
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(he)
	ew = 1
	hf = Fn8238(m, et, ew)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(u)+1)) = uint8(hf)
	hg = Fn8238(m, eu, ew)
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
	hm = Fn8260(m, aT, aT+4, l3)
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
	Fn8256(m, l0, ho, l3)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	d = 3
	e = b
	goto b
ao:
	Fn8256(m, l0, eK, l3)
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
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(eO)+uint32(_consts[35]))))
	eP = hD
	goto cx
cy:
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(eQ)+uint32(_consts[35]))))
	eR = hF
	goto cz
cA:
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(eS)+uint32(_consts[36]))))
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
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(eZ)+uint32(_consts[35]))))
	e0 = hK
	goto cD
cE:
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(e1)+uint32(_consts[35]))))
	e2 = hM
	goto cF
cG:
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(e3)+uint32(_consts[36]))))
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
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(e9)+uint32(_consts[35]))))
	fa = hQ
	goto cJ
cK:
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(fb)+uint32(_consts[35]))))
	fc = hS
	goto cL
cM:
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(fd)+uint32(_consts[36]))))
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
	fj = Fn8237(m, hY)
	a = m.M
	fk = Fn8237(m, hX)
	a = m.M
	fl = fj<<4 + fk
	hZ = Fn8264(m, fl)
	a = m.M
	if hZ != 0 {
		goto cW
	}
	h0 = 37
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(h0)
	fm = 1
	h1 = Fn8238(m, fj, fm)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(w)+1)) = uint8(h1)
	h2 = Fn8238(m, fk, fm)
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
	Fn8256(m, c, fx, v)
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
	fA = Fn8237(m, id)
	a = m.M
	fB = Fn8237(m, ic)
	a = m.M
	fC = fA<<4 + fB
	ie = Fn8264(m, fC)
	a = m.M
	if ie != 0 {
		goto c5
	}
	ig = 37
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(ig)
	fD = 1
	ih = Fn8238(m, fA, fD)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(x)+1)) = uint8(ih)
	ii = Fn8238(m, fB, fD)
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
	Fn8256(m, B, iu, X)
	a = m.M
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	d = 3
	e = y
	goto b
}
func Fn9374(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var f, ae, i, o, af, ag, ah, ai, aj, ak, al, am, an, y, ao, ap int32
	var g, d, aq, c, z, ar, s, A, B, h, as, t, C, at, au, D int32
	var E, av, aw, ax, ay, az, b, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	var aJ, aK, aL, u, aM, aN, aO, F, aP, G, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb int32
	var bc, bd, be, bf, bg, bh, bi, bj, bk, l, bl, bm, bn, bo, bp, bq int32
	var br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG int32
	var bH, H, bI, I, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU int32
	var J, bV, bW, bX, bY, v, bZ, b0, b1, b2, b3, b4, b5, K, b6, b7 int32
	var b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, L, cm int32
	var cn, co, cp, cq, cr, N, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB int32
	var cC, O, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ int32
	var cR, cS, cT, cU, cV, cW, cX, e, P, cY, cZ, c0, c1, w, c2, Q int32
	var x, R, c3, S, n, k, T, p, c4, c5, c6, U, q, V, W, c7 int32
	var c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, r, X, Y int32
	var dl, dm, dn, Z, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, aa int32
	var dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO int32
	var dP, dQ, dR, dS, dT, dU, dV, j, dW, dX, dY, dZ, d0, d1, d2, d3 int32
	var d4, ab, d5, d6, d7, d8, d9, ea, ac, eb, ec, ed, ee, ef, ad, eg int32
	var eh, ei, ej, ek, el, em int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ag, am, ay, aA, aD, aK, aN, aQ, aT, aV, aX, aZ, a1, a3, a5, a7
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = a9, bb, bd, bf, bh, bj, bl, bn, bp, br, bt, bv, bx, bz, bB, bD
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bF, bJ, bL, bN, bP, bR, bT, bV, bX, bZ, b1, b3, b6, b9, cc, cf
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ci, ck, cs, cy, cD, cK, cP, cT, c8, da, de, dj, dl, do, du, dz
	_, _, _, _, _, _, _, _ = dI, dP, dR, dY, d3, eb, eg, el
	f = 0
	ae = m.G0
	i = ae - 48
	m.G0 = i
	o = *(*int32)(unsafe.Add(a, _consts[37]))
	if l3&32 != 0 {
		goto r
	}
s:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aj = base.I32_div_s(l2-ai, int32(28))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = aj
	ak = Fn27967(m, o, 8430160, i+16)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 32
	*(*int32)(unsafe.Add(a, uint32(i))) = 5 - ak
	am = Fn27967(m, o, 8990494, i)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if l3&8 == 0 {
		goto t
	}
	if l4 == 0 {
		goto u
	}
	y = *(*int32)(unsafe.Add(a, uint32(l4)+36))
	if y == 0 {
		g = l4
		d = f
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ap = base.I32_div_s(l2-ao, int32(28))
	g = l4
	d = y + ap*36
g:
	aq = m.G0
	c = aq - 240
	m.G0 = c
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	if 213 < uint32(z) {
		goto v
	}
	ar = *(*int32)(unsafe.Add(a, uint32(z<<2)+uint32(_consts[38])))
	s = ar
w:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	if uint32(A) < 214 {
		goto x
	}
	B = 0
y:
	h = *(*int32)(unsafe.Add(a, uint32(B<<2)+uint32(_consts[39])))
	if d != 0 {
		goto z
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+27)))
	if D&14 == 0 {
		goto h
	}
	E = D
A:
	av = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Fn9369(m, l0, E, int32(uint32(av)>>4)-3)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
B:
	ax = *(*int32)(unsafe.Add(a, _consts[37]))
	ay = Fn27978(m, 9296845, 3, 1, ax)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
h:
	b = *(*int32)(unsafe.Add(a, _consts[37]))
	if s != 0 {
		goto C
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = aC
	aD = Fn27967(m, b, 8951155, c+224)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
D:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	if aF&252 == 204 {
		goto E
	}
F:
	u = h & 251658240
	switch int32(uint32(u)>>24) - 1 {
	case 0:
		goto G
	default:
	case 3:
		goto H
	case 6:
		goto I
	case 7:
		goto J
	case 8:
		goto K
	case 10:
		goto L
	}
	if h&65536 == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if v&2 != 0 {
		goto M
	}
	if v&4 != 0 {
		goto N
	}
	if v&8 == 0 {
		goto f
	}
	b3 = Fn27978(m, 9237415, 14, 1, b)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
f:
	if h&131072 != 0 {
		goto O
	}
P:
	if h&524288 == 0 {
		goto j
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = int32(uint32(b8) >> 2)
	b9 = Fn27967(m, b, 8433262, c+160)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if cb&2 != 0 {
		goto j
	}
	cc = Fn27978(m, 9241298, 9, 1, b)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
j:
	if h&1048576 == 0 {
		goto k
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if ce&1 == 0 {
		goto k
	}
	cf = Fn27978(m, 9238182, 6, 1, b)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
k:
	if h&6291456 == 0 {
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	switch ch&3 - 1 {
	case 0:
		goto Q
	case 1:
		goto R
	default:
	}
b:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+25)))
	if L == 1 {
		goto S
	}
	if L&14 != 0 {
		goto T
	}
	if h&240 == 32 {
		goto U
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = cR
	Fn9373(m, l2, c+156, h&255)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	e = f
c:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+26)))
	if P == 1 {
		goto V
	}
	if P&14 != 0 {
		goto W
	}
	if h&61440 == 8192 {
		goto X
	}
	dK = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = dK
	Fn9373(m, l2, c+124, int32(uint32(h)>>8)&255)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	j = e
d:
	if u != 50331648 {
		goto i
	}
	if l1 == 0 {
		goto l
	}
	dW = *(*int32)(unsafe.Add(a, uint32(l1)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW+j<<2)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dX
	dY = Fn27967(m, b, 8951288, c+16)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
i:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+27)))
	if ab == 1 {
		goto Y
	}
	if d == 0 {
		goto e
	}
	if ab&14 == 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ac < 0 {
		goto e
	}
	eb = Fn27970(m, 32, b)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+27)))
	ee = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Fn9370(m, l0, g, ac, ed, int32(uint32(ee)>>4)-3, l3)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if ad < 0 {
		goto e
	}
	eg = Fn27978(m, 9296735, 4, 1, b)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+27)))
	ej = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Fn9370(m, l0, g, ad, ei, int32(uint32(ej)>>4)-3, l3)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
e:
	m.G0 = c + 240
	el = Fn27970(m, 10, o)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	m.G0 = i + 48
	return
r:
	af = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = af
	ag = Fn27967(m, o, 9292102, i+32)
	a = m.M
	ah = m.ExcPending
	if ah == 0 {
		goto s
	}
a:
	return
t:
	g = 0
	d = f
	goto g
u:
	g = 0
	d = f
	goto g
v:
	s = 0
	goto w
x:
	B = A
	goto y
z:
	as = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0 <= as {
		goto h
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+27)))
	if t&14 == 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if C < 0 {
		E = t
		goto A
	}
	at = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Fn9370(m, l0, g, C, t, int32(uint32(at)>>4)-3, l3)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto B
C:
	aA = Fn27971(m, s+5, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto D
E:
	aG = *(*int32)(unsafe.Add(a, _consts[40]))
	aH = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(aG+aH<<2)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = aJ + 16
	aK = Fn27967(m, b, 9234929, c+208)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto F
L:
	J = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if J == 2 {
		goto Z
	}
	if J&1 == 0 {
		goto b
	}
	bX = Fn27978(m, 9236576, 11, 1, b)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto b
J:
	I = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if base.I32_popcnt(I) != 1 {
		goto aa
	}
	switch base.I32_ctz(I) {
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
	default:
	}
aa:
	bT = Fn27978(m, 9248225, 6, 1, b)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto b
K:
	l = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if l <= 127 {
		goto ag
	}
	if l == 128 {
		goto ah
	}
	if l == 256 {
		goto ai
	}
	if l != 512 {
		goto m
	}
	bl = Fn27978(m, 9239728, 11, 1, b)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto b
I:
	aS = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	switch aS - 1 {
	case 0:
		goto aj
	case 1:
		goto ak
	case 2:
		goto al
	case 3:
		goto am
	case 4:
		goto an
	case 5:
		goto ao
	case 6:
		goto ap
	case 7:
		goto aq
	case 8:
		goto ar
	default:
	case 11:
		goto as
	case 13:
		goto at
	case 16:
		goto au
	case 17:
		goto av
	}
	bj = Fn27978(m, 9248225, 6, 1, b)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto b
H:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if 213 < uint32(F) {
		goto aw
	}
	aP = *(*int32)(unsafe.Add(a, uint32(F<<2)+uint32(_consts[38])))
	G = aP
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = G + 5
	aQ = Fn27967(m, b, 9234928, c+192)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto b
G:
	aM = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = aM
	aN = Fn27967(m, b, 8433262, c+176)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
aw:
	G = 0
	goto ax
au:
	bh = Fn27978(m, 9235638, 8, 1, b)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto b
at:
	bf = Fn27978(m, 9240412, 7, 1, b)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto b
as:
	bd = Fn27978(m, 9239222, 11, 1, b)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto b
av:
	bb = Fn27978(m, 9237149, 7, 1, b)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto b
ar:
	a9 = Fn27978(m, 9239728, 11, 1, b)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto b
aq:
	a7 = Fn27978(m, 9231635, 9, 1, b)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
ap:
	a5 = Fn27978(m, 9228798, 8, 1, b)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto b
ao:
	a3 = Fn27978(m, 9237968, 9, 1, b)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto b
an:
	a1 = Fn27978(m, 9239185, 9, 1, b)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto b
am:
	aZ = Fn27978(m, 9237901, 7, 1, b)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto b
al:
	aX = Fn27978(m, 9238427, 7, 1, b)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto b
ak:
	aV = Fn27978(m, 9238506, 8, 1, b)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto b
aj:
	aT = Fn27978(m, 9237189, 7, 1, b)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
m:
	bF = Fn27978(m, 9109506, 5, 1, b)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	H = 0
	Fn9371(m, bH, H, H, l3)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto b
ay:
	bD = Fn27978(m, 9237149, 7, 1, b)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto b
ai:
	bB = Fn27978(m, 9231635, 9, 1, b)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto b
ah:
	bz = Fn27978(m, 9228798, 8, 1, b)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto b
az:
	bx = Fn27978(m, 9237968, 9, 1, b)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto b
aA:
	bv = Fn27978(m, 9239185, 9, 1, b)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto b
aB:
	bt = Fn27978(m, 9237901, 7, 1, b)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto b
aC:
	br = Fn27978(m, 9238427, 7, 1, b)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto b
aD:
	bp = Fn27978(m, 9238506, 8, 1, b)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto b
aE:
	bn = Fn27978(m, 9237189, 7, 1, b)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto b
ag:
	switch l - 2 {
	case 0:
		goto aE
	default:
		goto m
	case 2:
		goto aD
	case 6:
		goto aC
	case 10:
		goto ay
	case 14:
		goto aB
	case 30:
		goto aA
	case 62:
		goto az
	}
af:
	bR = Fn27978(m, 9239740, 15, 1, b)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto b
ae:
	bP = Fn27978(m, 9238830, 10, 1, b)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto b
ad:
	bN = Fn27978(m, 9239756, 15, 1, b)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto b
ac:
	bL = Fn27978(m, 9239654, 10, 1, b)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto b
ab:
	bJ = Fn27978(m, 9237317, 7, 1, b)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto b
Z:
	bV = Fn27978(m, 9238435, 8, 1, b)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto b
M:
	bZ = Fn27978(m, 9237405, 9, 1, b)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto f
N:
	b1 = Fn27978(m, 9237396, 8, 1, b)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto f
O:
	b5 = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if b5&1 != 0 {
		goto aF
	}
	K = 9231331
aG:
	b6 = Fn27978(m, K, 8, 1, b)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto P
aF:
	K = 9227893
	goto aG
R:
	ck = Fn27978(m, 9238444, 12, 1, b)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto b
Q:
	ci = Fn27978(m, 9238182, 6, 1, b)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto b
S:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if cm&2 != 0 {
		goto aH
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	cq = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn9368(m, cp+cq<<4)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	e = f
	goto c
aH:
	cn = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn9368(m, cn)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	e = f
	goto c
aI:
	cT = Fn27970(m, 32, b)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+25)))
	cW = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn9369(m, l0, cV, int32(uint32(cW)>>4)-3)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	e = f
	goto c
T:
	if d == 0 {
		goto aI
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 <= N {
		goto aJ
	}
	cx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 0 <= cx {
		goto n
	}
	cy = Fn27970(m, 32, b)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+25)))
	cB = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn9369(m, l0, cA, int32(uint32(cB)>>4)-3)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
n:
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if O < 0 {
		e = f
		goto c
	}
	cD = Fn27978(m, 9296735, 4, 1, b)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+25)))
	cG = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn9370(m, l0, g, O, cF, int32(uint32(cG)>>4)-3, l3)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	e = f
	goto c
aJ:
	cs = Fn27970(m, 32, b)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+25)))
	cv = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn9370(m, l0, g, N, cu, int32(uint32(cv)>>4)-3, l3)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto n
U:
	if l1 != 0 {
		goto aK
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	cO = base.I32_div_s(cM-cN, int32(28))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = cO
	cP = Fn27967(m, b, 8430159, c+128)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	e = f
	goto c
aK:
	cI = *(*int32)(unsafe.Add(a, uint32(l1)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = cJ
	cK = Fn27967(m, b, 8951288, c+144)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	e = 1
	goto c
l:
	d0 = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	d2 = base.I32_div_s(l2+d0-d1, int32(28))
	*(*int32)(unsafe.Add(a, uint32(c))) = d2
	d3 = Fn27967(m, b, 8430159, c)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	goto i
V:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if cY&2 != 0 {
		goto aL
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	c1 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	w = c0 + c1<<4
aM:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	Q = c2 - 187
	if 8 < uint32(Q) {
		goto o
	}
	if int32(1)<<(uint(Q)%32)&259 == 0 {
		goto o
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	R = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if R != 0 {
		goto aN
	}
	Y = e
aO:
	dl = Fn27978(m, 9158414, 9, 1, b)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	j = Y
	goto d
aL:
	cZ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	w = cZ
	goto aM
o:
	Fn9368(m, w)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	j = e
	goto d
aN:
	c3 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	S = R
	n = e
	k = c3
	T = f
	p = f
aP:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if c4&4 != 0 {
		goto aQ
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	c6 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	U = c6
	q = c5
	V = p
	W = k + 24
aR:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if c7 == 0 {
		r = n
		goto p
	}
	if q != 0 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = U
	da = Fn27967(m, b, 9159461, c - -64)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
aT:
	if l1 != 0 {
		goto aU
	}
	dg = *(*int32)(unsafe.Add(a, uint32(k)))
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	di = base.I32_div_s(l2+dg-dh, int32(28))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = di
	dj = Fn27967(m, b, 9227326, c+32)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	r = n
p:
	X = S - 1
	if X != 0 {
		S = X
		n = r
		k = W
		T = q
		p = V
		goto aP
	}
	Y = r
	goto aO
aQ:
	U = p
	q = T
	V = p + 1
	W = k + 16
	goto aR
aS:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = q + 16
	c8 = Fn27967(m, b, 9159773, c+80)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto aT
aU:
	dc = *(*int32)(unsafe.Add(a, uint32(l1)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc+n<<2)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dd
	de = Fn27967(m, b, 9227417, c+48)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	r = n + 1
	goto p
aV:
	dR = Fn27970(m, 32, b)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+26)))
	dU = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	Fn9369(m, l0, dT, int32(uint32(dU)>>4)-3)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	j = e
	goto d
W:
	if d == 0 {
		goto aV
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if 0 <= Z {
		goto aW
	}
	dt = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if 0 <= dt {
		goto q
	}
	du = Fn27970(m, 32, b)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+26)))
	dx = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	Fn9369(m, l0, dw, int32(uint32(dx)>>4)-3)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
q:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aa < 0 {
		j = e
		goto d
	}
	dz = Fn27978(m, 9296735, 4, 1, b)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+26)))
	dC = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	Fn9370(m, l0, g, aa, dB, int32(uint32(dC)>>4)-3, l3)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	j = e
	goto d
aW:
	do = Fn27970(m, 32, b)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+26)))
	dr = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	Fn9370(m, l0, g, Z, dq, int32(uint32(dr)>>4)-3, l3)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto q
aX:
	dM = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	dO = base.I32_div_s(dM-dN, int32(28))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = dO
	dP = Fn27967(m, b, 8430159, c+96)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	if u != 50331648 {
		goto i
	}
	goto l
X:
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	if dE == 107 {
		goto aY
	}
aZ:
	if l1 == 0 {
		goto aX
	}
	dG = *(*int32)(unsafe.Add(a, uint32(l1)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG+e<<2)))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = dH
	dI = Fn27967(m, b, 8951288, c+112)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	j = e + 1
	goto d
aY:
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if dF&1 != 0 {
		j = e
		goto d
	}
	goto aZ
Y:
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if d5&2 != 0 {
		goto a0
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	d9 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Fn9368(m, d8+d9<<4)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	goto e
a0:
	d6 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Fn9368(m, d6)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn13526(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var B, a5, c, a6, an, a7, l, H, C, I, f, a8, a9, ba, bb, bc int32
	var bd, be, bf, bg, bh, bi, bj, bk, bl, b, bm, ao, ap, J, bn, t int32
	var bo, bp, K, bq, br, bs, bt, L, bu, bv, bw, N, bx, by, bz, O int32
	var bA, bB, bC, bD, bE, bF, bG, P, bH, bI, bJ, bK, Q, bL, bM, d int32
	var bN, bO, bP, aq, bQ, bR, bS, q, bT, bU, bV, ar, bW, as, u, at int32
	var bX, R, bY, bZ, b0, S, b1, b2, b3, T, b4, b5, au, b6, b7, b8 int32
	var b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, r, cm, cn int32
	var U, co, av, aw, cp, cq, ax, cr, cs, V, ct, ay, cu, cv, cw, cx int32
	var az, cy, v, D, E, cz, cA, cB, cC, aA, cD, cE, W, cF, cG, cH int32
	var cI, cJ, aB, cK, cL, X, i, n, o, cM, cN, cO, cP, Y, cQ, cR int32
	var Z, cS, cT, cU, j, cV, cW, aC, cX, cY, cZ, c0, aD, c1, aa, c2 int32
	var c3, c4, c5, aE, c6, c7, c8, c9, w, da, e, db, dc, dd, ab, de int32
	var df, dg, dh, ac, di, dj, dk, ad, dl, dm, g, dn, do, ae, dp, dq int32
	var dr, ds, af, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, F, aF int32
	var dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, ag, dO, k, dP, G, aG int32
	var dQ, dR, dS, aH, dT, h, dU, dV, aI, dW, dX, dY, dZ, aJ, d0, d1 int32
	var d2, d3, d4, d5, aK, d6, d7, d8, d9, ea, eb, aL, ec, ed, ee, ef int32
	var eg, aM, eh, ei, ej, ek, el, aN, em, en, eo, ep, eq, er, aO, es int32
	var et, eu, ev, ew, ex, aP, ey, ez, eA, aQ, eB, ah, eC, eD, ai, eE int32
	var eF, eG, p, eH, eI, eJ, aj, eK, x, eL, eM, eN, aR, ak, aS, aT int32
	var aU, eO, aV, aW, y, aX, al, aY, am, eP, aZ, a0, eQ, eR, a1, eS int32
	var z, A, eT, eU, a2, eV, eW, eX, a3 int32
	var a4, eY, eZ, s, e0 int64
	_, _, _, _ = bg, c2, c7, eH
	B = 0
	a5 = m.G0
	c = a5 - 1568
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 1508
	if l1 == B {
		goto f
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if a6 == 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+1560)) = a7
	l = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+1564)) = l
	H = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	I = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	f = Fn15905(m, l, 8982989, 1785)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if f == 0 {
		goto f
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(a9))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1558)) = uint16(ba)
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	bd = Fn13518(m, bb, bc, c+48, c+44)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd != 1 {
		goto w
	}
	bg = Fn15030(m)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(an)+672))
	bj = *(*int32)(unsafe.Add(a, uint32(an)))
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(c)+1562)))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(bk)
	bl = *(*int32)(unsafe.Add(a, uint32(c)+1558))
	*(*int32)(unsafe.Add(a, uint32(c))) = bl
	b = Fn15785(m, c, 1, bj, bi)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if b == 0 {
		goto m
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	ap = c + 48
	J = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bn = m.G0
	t = bn - 16
	m.G0 = t
	if b == 0 {
		goto i
	}
	if H == 0 {
		goto i
	}
	if C == 0 {
		goto i
	}
	if ao != 0 {
		goto x
	}
i:
	Fn15026(m)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	Fn15027(m, 8986725, 1126, 8631621)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	K = 0
	Fn15028(m, 15, 524550, K, K)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	j = K
b:
	m.G0 = t + 16
	if j != 1 {
		goto m
	}
	if l5 == 0 {
		goto n
	}
	if b == 0 {
		goto y
	}
	cY = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if cY == 0 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 1
	aa = 1
o:
	if aa == 1 {
		goto n
	}
	c2 = Fn15033(m)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	Fn15027(m, 8982989, 1836, 8745323)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	aE = 0
	Fn13998(m, l0, 80, 786691, aE, aE)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
A:
	Fn15786(m, b)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
B:
	Fn15908(m, f, 8982989, 1849)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
f:
	a3 = 0
C:
	m.G0 = c + 1568
	return a3
a:
	return 0
w:
	Fn15908(m, f, 8982989, 1801)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto f
n:
	w = c + 1564
	da = m.G0
	e = da - 16
	m.G0 = e
	if b == 0 {
		goto g
	}
	if f == 0 {
		goto g
	}
	if w == 0 {
		goto g
	}
	if l == 0 {
		goto g
	}
	if I == 0 {
		goto g
	}
	db = *(*int32)(unsafe.Add(a, uint32(w)))
	if db != 0 {
		goto D
	}
g:
	Fn15026(m)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	Fn15027(m, 8986725, 1217, 8685675)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	ab = 0
	Fn15028(m, 15, 524550, ab, ab)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	p = ab
c:
	m.G0 = e + 16
	eH = Fn15031(m)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	Fn15786(m, b)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	if p != 1 {
		goto B
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+1564))
	*(*int32)(unsafe.Add(a, uint32(l6))) = aj
	eK = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if eK == 65037 {
		goto E
	}
	Fn15026(m)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	Fn15027(m, 8982989, 1913, 8745323)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	a1 = 0
	Fn13998(m, l0, 47, 110, a1, a1)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
p:
	Fn15908(m, f, 8982989, 1916)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	goto f
m:
	c7 = Fn15031(m)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto A
x:
	br = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if br != 1 {
		goto F
	}
	if 1025 <= uint32(J) {
		goto G
	}
	if ap != 0 {
		goto q
	}
	if J == 0 {
		goto q
	}
	Fn15026(m)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	Fn15027(m, 8986725, 1138, 8631621)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	O = 0
	Fn15028(m, 15, 524550, O, O)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	j = O
	goto b
F:
	Fn15026(m)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	Fn15027(m, 8986725, 1130, 8631621)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	L = 0
	Fn15028(m, 15, 524550, L, L)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	j = L
	goto b
G:
	Fn15026(m)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	Fn15027(m, 8986725, 1134, 8631621)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	N = 0
	Fn15028(m, 15, 524550, N, N)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	j = N
	goto b
q:
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	*(*uint16)(unsafe.Add(a, uint32(t)+12)) = uint16(bB)
	bC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = bC
	bD = Fn15788(m, t+8)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if uint32(C) <= uint32(bD-1) {
		goto H
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bI != 0 {
		goto I
	}
	bM = m.G0
	d = bM - 80
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	bN = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bN != 0 {
		goto J
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q = Fn15713(m, bR, ao, bS)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if q == 0 {
		goto K
	}
	as = 0
	u = d + 32
	at = 9078549
	bX = Fn28022(m, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = bX
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(u))) = 8660747
	R = d + 8
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = 0
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = a4
	*(*int64)(unsafe.Add(a, uint32(R))) = a4
	bY = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = bY
	eY = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+60)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = eZ
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bZ&-2 == 2 {
		goto L
	}
	ay = 1
	cu = Fn15511(m, q, d+32)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	if cu == 1 {
		v = as
		D = ay
		goto r
	}
	Fn15026(m)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	Fn15027(m, 8986725, 612, 8631610)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	az = 0
	Fn15028(m, 15, 786691, az, az)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	i = B
	n = as
	o = ay
d:
	Fn15712(m, q)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	Fn15665(m, n)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if o == 0 {
		Y = i
		goto s
	}
	cO = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn15908(m, cO, 8986725, 636)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	Y = i
s:
	m.G0 = d + 80
	if Y == 0 {
		goto M
	}
	cT = Fn15789(m, b, ap, J)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	j = cT
	goto b
H:
	Fn15026(m)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	Fn15027(m, 8986725, 1143, 8631621)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	P = 0
	Fn15028(m, 15, 524550, P, P)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	j = P
	goto b
I:
	Fn15026(m)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	Fn15027(m, 8986725, 1148, 8631621)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	Q = 0
	Fn15028(m, 15, 786689, Q, Q)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	j = Q
	goto b
J:
	Fn15026(m)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	Fn15027(m, 8986725, 569, 8631610)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	aq = 0
	Fn15028(m, 15, 786689, aq, aq)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	Y = B
	goto s
j:
	i = X
	n = 0
	o = 1
	goto d
K:
	Fn15026(m)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	Fn15027(m, 8986725, 574, 8631610)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	ar = 0
	Fn15028(m, 15, 786691, ar, ar)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	X = B
	goto j
r:
	E = 0
	cz = Fn15512(m, q, E, d+28, H, C)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if cz != 1 {
		goto N
	}
	cE = *(*int32)(unsafe.Add(a, uint32(d)+28))
	W = Fn15905(m, cE, 8986725, 620)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = W
	if W == 0 {
		i = E
		n = v
		o = D
		goto d
	}
	cG = Fn15512(m, q, W, d+28, H, C)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if cG != 1 {
		goto O
	}
	cL = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cL
	i = 1
	n = v
	o = 0
	goto d
L:
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	S = Fn15791(m, b0)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if S == 0 {
		goto P
	}
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	au = Fn15791(m, b5)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if au == 0 {
		goto t
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(au)+8))
	if b7 == 0 {
		goto t
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(S)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cd = Fn15787(m, b8, b9, ca, cb, cc)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	r = cd
Q:
	if r == 0 {
		goto R
	}
	av = 1
	aw = 0
	if r == aw {
		ax = aw
		goto S
	}
	cp = Fn15506(m, q, 8192, d+32, r)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	ax = cp
S:
	if ax == 1 {
		v = r
		D = av
		goto r
	}
	Fn15026(m)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	Fn15027(m, 8986725, 607, 8631610)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	V = 0
	Fn15028(m, 15, 786691, V, V)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	i = V
	n = r
	o = av
	goto d
P:
	Fn15026(m)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	Fn15027(m, 8986725, 587, 8631610)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	T = 0
	Fn15028(m, 15, 786691, T, T)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	X = T
	goto j
t:
	cf = *(*int32)(unsafe.Add(a, uint32(b)))
	cg = *(*int32)(unsafe.Add(a, uint32(S)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cj = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ck = Fn15669(m, cf, cg, ch, ci, cj)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	r = ck
	goto Q
R:
	Fn15026(m)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	Fn15027(m, 8986725, 603, 8631610)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	U = 0
	Fn15028(m, 15, 786691, U, U)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	X = U
	goto j
N:
	Fn15026(m)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	Fn15027(m, 8986725, 617, 8631610)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	aA = 0
	Fn15028(m, 15, 786691, aA, aA)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	i = E
	n = v
	o = D
	goto d
O:
	Fn15026(m)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	Fn15027(m, 8986725, 626, 8631610)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	aB = 0
	Fn15028(m, 15, 786691, aB, aB)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	i = E
	n = v
	o = D
	goto d
M:
	Fn15026(m)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	Fn15027(m, 8986725, 1153, 8631621)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	Z = 0
	Fn15028(m, 15, 786691, Z, Z)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	j = Z
	goto b
y:
	Fn15026(m)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	Fn15027(m, 8986725, 1053, 8623624)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	aC = 0
	Fn15028(m, 15, 786690, aC, aC)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	aa = 0
	goto o
z:
	Fn15026(m)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	Fn15027(m, 8986725, 1062, 8623624)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	aD = 0
	Fn15028(m, 15, 524550, aD, aD)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	aa = 0
	goto o
D:
	df = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if df != 1 {
		goto T
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if s == -1 {
		goto U
	}
	dm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if dm != 0 {
		goto V
	}
W:
	Fn15026(m)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	Fn15027(m, 8986725, 1230, 8685675)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	ae = 0
	Fn15028(m, 15, 524550, ae, ae)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	p = ae
	goto c
T:
	Fn15026(m)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	Fn15027(m, 8986725, 1221, 8685675)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	ac = 0
	Fn15028(m, 15, 524550, ac, ac)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	p = ac
	goto c
U:
	Fn15026(m)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	Fn15027(m, 8986725, 1225, 8685675)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	ad = 0
	Fn15028(m, 15, 786689, ad, ad)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	p = ad
	goto c
X:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if dq != 12 {
		goto Y
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(du)
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	*(*uint8)(unsafe.Add(a, uint32(e)+7)) = uint8(dx)
	*(*uint8)(unsafe.Add(a, uint32(e)+6)) = uint8(dw)
	*(*uint8)(unsafe.Add(a, uint32(e)+5)) = uint8(dv)
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(g)+6)))
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(g)+7)))
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	F = base.I32_wrap_i64(s)
	aF = 16
	dE = dD ^ int32(uint32(F)>>(uint(aF)%32))
	*(*uint8)(unsafe.Add(a, uint32(e)+13)) = uint8(dE)
	dF = dC ^ int32(uint32(F)>>24)
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(dF)
	dG = dB ^ base.I32_wrap_i64(int64(uint64(s)>>32))
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(dG)
	dH = dA ^ base.I32_wrap_i64(int64(uint64(s)>>40))
	*(*uint8)(unsafe.Add(a, uint32(e)+10)) = uint8(dH)
	dI = dz ^ base.I32_wrap_i64(int64(uint64(s)>>48))
	*(*uint8)(unsafe.Add(a, uint32(e)+9)) = uint8(dI)
	dJ = dy ^ base.I32_wrap_i64(int64(uint64(s)>>56))
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(dJ)
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(g)+10)))
	dL = dK ^ int32(uint32(F)>>8)
	*(*uint8)(unsafe.Add(a, uint32(e)+14)) = uint8(dL)
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(g)+11)))
	dN = dM ^ F
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(dN)
	ag = 0
	dO = m.G0
	k = dO - aF
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ag
	dP = *(*int32)(unsafe.Add(a, uint32(b)+28))
	G = *(*int32)(unsafe.Add(a, uint32(dP)+8))
	if uint32(l) <= uint32(G) {
		goto u
	}
	if l|l3 < 0 {
		goto u
	}
	aG = l - G
	dQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(aG) <= uint32(dQ) {
		goto Z
	}
u:
	Fn15026(m)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	Fn15027(m, 8986725, 154, 8972136)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	aH = 0
	Fn15028(m, 15, 524550, aH, aH)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	ah = ag
v:
	m.G0 = k + 16
	if ah == 0 {
		goto aa
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e0 + 1
	Fn15911(m, e+4, 12)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	p = 1
	goto c
V:
	g = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if g != 0 {
		goto X
	}
	goto W
Y:
	Fn15026(m)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	Fn15027(m, 8986725, 1235, 8685675)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	af = 0
	Fn15028(m, 15, 786691, af, af)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	p = af
	goto c
Z:
	h = Fn15125(m)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	if h == 0 {
		ah = ag
		goto v
	}
	dV = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aI = 0
	dW = Fn15138(m, h, dV, aI, aI)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	if dW != 1 {
		goto ab
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	d2 = Fn15141(m, h, 9, d1, 0)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	if d2 != 1 {
		goto ac
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	d8 = Fn15138(m, h, 0, d7, e+4)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	if d8 != 1 {
		goto ad
	}
	if l4 == 0 {
		goto k
	}
	if l3 == 0 {
		goto k
	}
	ed = Fn15133(m, h, 0, k+12, l4, l3)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	if ed == 1 {
		goto k
	}
	Fn15026(m)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	Fn15027(m, 8986725, 179, 8972136)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	aM = 0
	Fn15028(m, 15, 786691, aM, aM)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
e:
	ez = *(*int32)(unsafe.Add(a, uint32(w)))
	Fn15911(m, f, ez)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	aQ = 0
ae:
	Fn15126(m, h)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	ah = aQ
	goto v
ab:
	Fn15026(m)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	Fn15027(m, 8986725, 162, 8972136)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	aJ = 0
	Fn15028(m, 15, 786691, aJ, aJ)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	goto e
ac:
	Fn15026(m)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	Fn15027(m, 8986725, 168, 8972136)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	aK = 0
	Fn15028(m, 15, 786691, aK, aK)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	goto e
ad:
	Fn15026(m)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	Fn15027(m, 8986725, 173, 8972136)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	aL = 0
	Fn15028(m, 15, 786691, aL, aL)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	goto e
k:
	ei = Fn15133(m, h, f, k+12, I, aG)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	if ei != 1 {
		goto af
	}
	en = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(w))) = en
	eo = Fn15141(m, h, 17, G, l+I-G)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	if eo == 0 {
		goto ag
	}
	et = *(*int32)(unsafe.Add(a, uint32(k)+12))
	eu = Fn15136(m, h, f+et, k+12)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	if 0 < eu {
		aQ = 1
		goto ae
	}
	Fn15026(m)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	Fn15027(m, 8986725, 195, 8972136)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	aP = 0
	Fn15028(m, 15, 786691, aP, aP)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	goto e
af:
	Fn15026(m)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	Fn15027(m, 8986725, 184, 8972136)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	aN = 0
	Fn15028(m, 15, 786691, aN, aN)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	goto e
ag:
	Fn15026(m)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	Fn15027(m, 8986725, 190, 8972136)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	aO = 0
	Fn15028(m, 15, 786691, aO, aO)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	goto e
aa:
	Fn15026(m)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	Fn15027(m, 8986725, 1239, 8685675)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	ai = 0
	Fn15028(m, 15, 786691, ai, ai)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	Fn15911(m, e+4, 12)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	p = ai
	goto c
h:
	Fn15026(m)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	Fn15027(m, 8982989, A, 8745323)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	a2 = 0
	Fn13998(m, l0, z, 110, a2, a2)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	goto p
E:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = x
	eL = 65535
	*(*uint16)(unsafe.Add(a, uint32(c)+30)) = uint16(eL)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = -1
	if aj < x {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2472)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	eM = Fn13525(m, l0, c+8, c+36, c+40, c+32, c+30, c+20, c+24)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	if eM == 0 {
		goto p
	}
	aR = 50
	ak = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aS = ak + 2
	aT = *(*int32)(unsafe.Add(a, uint32(c)+1564))
	if uint32(aT) < uint32(aS) {
		goto ai
	}
	aU = f + ak
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	aV = eO << 8
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aU+1))))
	y = aV | aW + aS
	if uint32(aT) < uint32(y) {
		goto aj
	}
	aX = 47
	al = *(*int32)(unsafe.Add(a, uint32(l6)))
	if uint32(al) < uint32(y) {
		goto ak
	}
	if al == y {
		goto l
	}
	aY = ak + aV + aW - al + 2
	am = f + y
al:
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if eP == 0 {
		goto am
	}
	z = aX
	A = 1903
	goto h
ah:
	z = 80
	A = 1870
	goto h
ai:
	z = aR
	A = 1884
	goto h
aj:
	z = aR
	A = 1892
	goto h
ak:
	z = aX
	A = 1898
	goto h
l:
	*(*int32)(unsafe.Add(a, uint32(l6))) = y
	a3 = f
	goto C
am:
	aZ = 1
	a0 = aY + aZ
	if a0 != 0 {
		aY = a0
		am = am + aZ
		goto al
	}
	goto l
	goto l
}
func Fn14013(m *base.Module, l0 int32, l1 int32) int32 {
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
	af = Fn14062(m, l0)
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
	ba = Fn13520(m, l0, d+-56, d+-50)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba == 1 {
		goto y
	}
z:
	Fn15026(m)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	Fn15027(m, 8976964, 1237, 8634492)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	C = 0
	Fn13998(m, l0, 80, 524556, C, C)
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
	Fn15026(m)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	Fn15027(m, 8976964, 1228, 8634492)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	ag = 0
	Fn13998(m, l0, 80, af, ag, ag)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	f = x
	goto b
x:
	a7 = Fn14018(m, l0, l1)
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
	bt = Fn14059(m, l0, bs, 0)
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
	bz = Fn13660(m, l0, ak)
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
	bH = Fn16360(m, bG, l0+1916, 32, al)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if 0 < bH {
		goto r
	}
	Fn15026(m)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	Fn15027(m, 8976964, 1280, 8634492)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	am = 0
	Fn13998(m, l0, 80, 786691, am, am)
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
	aj = Fn15919(m, ai, 8976964, 1249)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2292)) = aj
	if aj != 0 {
		goto j
	}
	Fn15026(m)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	Fn15027(m, 8976964, 1251, 8634492)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	E = 0
	Fn13998(m, l0, 80, 786691, E, E)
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
	Fn15026(m)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	Fn15027(m, 8976964, 1242, 8634492)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	D = 0
	Fn13998(m, l0, 80, 524556, D, D)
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
	p = Fn14499(m)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if p != 0 {
		goto I
	}
	Fn15026(m)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	Fn15027(m, 8976964, 1309, 8634492)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	a0 = 0
	Fn13998(m, l0, 80, 786691, a0, a0)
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
	Fn15908(m, eO, 8976964, 1388)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(l0)+2572))
	Fn15908(m, eQ, 8976964, 1389)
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
	bQ = Fn15943(m, d+-28, p)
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
	bX = Fn14018(m, l0, d+-28)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if bX == 0 {
		q = t
		goto e
	}
	bZ = Fn15939(m, d+-28)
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
	Fn15908(m, b3, 8976964, 1312)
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
	b5 = Fn13527(m, l0, aq, as, ar)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if b5 != 1 {
		q = 1318
		goto e
	}
	Fn15955(m, d+-28)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	Fn14500(m, p)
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
	ce = Fn14091(m, l0, d+-40)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if ce == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2396)) = 0
	cj = Fn14018(m, l0, l1)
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
	Fn15026(m)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	Fn15027(m, 8982989, 698, 8451717)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	L = 0
	Fn13998(m, l0, 80, 786691, L, L)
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
	Fn15908(m, aY, 8976964, 1377)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	eE = *(*int32)(unsafe.Add(a, uint32(l0)+2572))
	Fn15908(m, eE, 8976964, 1378)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2572)) = 0
	f = K
	goto b
e:
	Fn15026(m)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	Fn15027(m, 8976964, q, 8634492)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	aZ = 0
	Fn13998(m, l0, 80, 786691, aZ, aZ)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	Fn15955(m, d+-28)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	Fn14500(m, p)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	goto d
K:
	Fn15026(m)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	Fn15027(m, 8976964, 1334, 8634492)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	au = 0
	Fn13998(m, l0, 80, 786691, au, au)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto d
L:
	Fn15026(m)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	Fn15027(m, 8976964, 1343, 8634492)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	aw = 0
	Fn13998(m, l0, 80, 786691, aw, aw)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto d
M:
	Fn15026(m)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	Fn15027(m, 8976964, 1360, 8634492)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	ax = 0
	Fn13998(m, l0, 80, 786691, ax, ax)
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
	Fn15026(m)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	Fn15027(m, 8982989, 707, 8451717)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	N = 0
	Fn13998(m, l0, 80, 786691, N, N)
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
	cG = Fn15939(m, l1)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if cG == 0 {
		goto Y
	}
	v = Fn15906(m, u, 8982989, 727)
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
	Fn15908(m, cP, 8982989, 737)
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
	Fn15026(m)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	Fn15027(m, 8986725, 1175, 8719392)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	W = 0
	Fn15028(m, 15, 524550, W, W)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	n = W
g:
	m.G0 = b + 16
	Fn15908(m, v, 8982989, 741)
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
	Fn15026(m)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	Fn15027(m, 8982989, 721, 8451717)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	R = 0
	Fn13998(m, l0, 80, 786691, R, R)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	o = R
	goto f
Z:
	Fn15026(m)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	Fn15027(m, 8982989, 729, 8451717)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	S = 0
	Fn13998(m, l0, 80, 786691, S, S)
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
	Fn15026(m)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	Fn15027(m, 8986725, 1188, 8719392)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	Z = 0
	Fn15028(m, 15, 524550, Z, Z)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	n = Z
	goto g
ah:
	Fn15026(m)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	Fn15027(m, 8986725, 1179, 8719392)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	X = 0
	Fn15028(m, 15, 524550, X, X)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	n = X
	goto g
ai:
	Fn15026(m)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	Fn15027(m, 8986725, 1183, 8719392)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	Y = 0
	Fn15028(m, 15, 786689, Y, Y)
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
	Fn15026(m)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	Fn15027(m, 8986725, 233, 8969160)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	ab = 0
	Fn15028(m, 15, 524550, ab, ab)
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
	Fn15911(m, b+4, 12)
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
	Fn15026(m)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	Fn15027(m, 8986725, 1193, 8719392)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	aa = 0
	Fn15028(m, 15, 786691, aa, aa)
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
	k = Fn15125(m)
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
	dF = Fn15137(m, k, dE, aJ, aJ)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	if dF != 1 {
		goto ar
	}
	dK = *(*int32)(unsafe.Add(a, uint32(e)+68))
	dL = Fn15141(m, k, 9, dK, 0)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	if dL != 1 {
		goto as
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(e)+56))
	dR = Fn15137(m, k, 0, dQ, b+4)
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
	dW = Fn15132(m, k, 0, j+28, T, V)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	if dW == 1 {
		goto m
	}
	Fn15026(m)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	Fn15027(m, 8986725, 262, 8969160)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	aN = 0
	Fn15028(m, 15, 786691, aN, aN)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
h:
	ek = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn15911(m, w, ek)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	aS = 0
au:
	Fn15126(m, k)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	B = aS
	goto l
ap:
	Fn15026(m)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	Fn15027(m, 8986725, 237, 8969160)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	ac = 0
	Fn15028(m, 15, 524550, ac, ac)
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
	Fn15026(m)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	Fn15027(m, 8986725, 245, 8969160)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	aK = 0
	Fn15028(m, 15, 786691, aK, aK)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	goto h
as:
	Fn15026(m)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	Fn15027(m, 8986725, 251, 8969160)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	aL = 0
	Fn15028(m, 15, 786691, aL, aL)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	goto h
at:
	Fn15026(m)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	Fn15027(m, 8986725, 256, 8969160)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	aM = 0
	Fn15028(m, 15, 786691, aM, aM)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	goto h
m:
	d1 = Fn15132(m, k, w, j+28, v, u)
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
	d6 = Fn15135(m, k, aP+w, j+28)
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
	ed = Fn15141(m, k, 16, l, j)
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
	Fn15026(m)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	Fn15027(m, 8986725, 267, 8969160)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	aO = 0
	Fn15028(m, 15, 786691, aO, aO)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	goto h
aw:
	Fn15026(m)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	Fn15027(m, 8986725, 273, 8969160)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	aQ = 0
	Fn15028(m, 15, 786691, aQ, aQ)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	goto h
ax:
	Fn15026(m)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	Fn15027(m, 8986725, 279, 8969160)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	aR = 0
	Fn15028(m, 15, 786691, aR, aR)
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
	Fn15026(m)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	Fn15027(m, 8986725, 1197, 8719392)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	ad = 0
	Fn15028(m, 15, 786691, ad, ad)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	Fn15911(m, b+4, 12)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	n = ad
	goto g
ad:
	Fn15026(m)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	Fn15027(m, 8982989, 743, 8451717)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	aT = 0
	Fn13998(m, l0, 80, 786691, aT, aT)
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
	Fn15026(m)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	Fn15027(m, 8976964, 1371, 8634492)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	aW = 0
	Fn13998(m, l0, 80, 786691, aW, aW)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn15590(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bF = Fn15591(m, l0, l1)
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
	Fn15026(m)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	Fn15027(m, 8986034, 407, 8535560)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	dW = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = dW
	Fn15028(m, 6, 786689, 9007523, b)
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
	Q = Fn15720(m, f1)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	e = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	f3 = Fn28022(m, e)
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
	f8 = Fn28015(m, cB, cD)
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
	f = Fn15906(m, dg, 8976391, 327)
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
	Fn14406(m, g2)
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
	eZ = Fn28022(m, cl)
	a = m.M
	if 3 < uint32(eZ+(cm+cn)) {
		w = aM
		goto j
	}
	Fn15026(m)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	Fn15027(m, 8986034, 573, 8535560)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	co = 0
	Fn15028(m, 6, 786691, co, co)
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
	Fn15026(m)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	Fn15027(m, 8986034, 446, 8535560)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	bH = 0
	Fn15028(m, 6, 147, bH, bH)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	c = -2
	goto b
aj:
	Fn15026(m)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	Fn15027(m, 8986034, 424, 8535560)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d0
	Fn15028(m, 6, 524556, 9007523, b+16)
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
	ey = Fn28022(m, aF)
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
	Fn15026(m)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	Fn15027(m, 8986034, 492, 8535560)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	et = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = et
	Fn15028(m, 6, 524556, 8712747, b+32)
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
	aB = Fn15905(m, b8, 8986034, 473)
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
	ek = Fn14419(m, ej, aB, b9, ca, ca)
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
	Fn15908(m, el, 8986034, 480)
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
	Fn15026(m)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	Fn15027(m, 8986034, 555, 8535560)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	eU = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eU
	Fn15028(m, 6, 147, 8897548, b - -64)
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
	Fn15026(m)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	Fn15027(m, 8986034, 649, 8535560)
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
	Fn15028(m, 6, 524556, 8958606, b+80)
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
	fn = Fn16001(m, fl, fm, l2+28)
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
	fj = Fn15993(m, fh, l2+24, fi, l2+20)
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
	ff = Fn15991(m, fc, fd, fe)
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
	fa = Fn15979(m, cp, l2+20)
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
	e6 = Fn15974(m, e5, l2+20)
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
	e8 = Fn15988(m, cp, cq)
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
	Fn15026(m)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	Fn15027(m, 8986034, 695, 8535560)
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
	Fn15028(m, 6, 524556, 8958660, b+96)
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
	fT = Fn16003(m, fQ, fS, cs)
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
	fO = Fn15996(m, fM, fN, cs)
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
	fK = Fn15994(m, fI, fJ)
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
	fG = Fn15981(m, cv, I)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	c = fG
	goto b
bB:
	fB = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	fC = Fn15976(m, fB, I)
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
	Fn15026(m)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	Fn15027(m, 8986034, 667, 8535560)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	aT = 0
	Fn15028(m, 6, 786691, aT, aT)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	c = aT
	goto b
bG:
	fE = Fn15989(m, cv, cw)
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
	Fn14406(m, g7)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	K = 0
	goto i
bH:
	Fn15026(m)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	Fn15027(m, 8976391, 122, 8435729)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	dQ = 0
	Fn15028(m, 15, 103, dQ, dQ)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	goto c
bI:
	gG = Fn28022(m, e)
	a = m.M
	d = gG + 1
	goto f
Q:
	if y != 0 {
		d = f3
		goto f
	}
	de = Fn28022(m, e)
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
	Fn15026(m)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	Fn15027(m, 8976391, 112, 8435729)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	dd = 0
	Fn15028(m, 15, 524550, dd, dd)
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
	gf = Fn14377(m, aW, R+2)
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
	gt = Fn14496(m, cL, 1)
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
	Fn15026(m)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	Fn15027(m, 8976391, 102, 8435729)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	dc = 0
	Fn15028(m, 15, 116, dc, dc)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	goto c
bJ:
	ga = Fn14377(m, g+8, e)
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
	gh = Fn14378(m, aW, R)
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
	Fn15026(m)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	Fn15027(m, 8976391, 60, 8435729)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	cJ = 0
	Fn15028(m, 15, 122, cJ, cJ)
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
	gJ = Fn14419(m, dh, f, d, di, di)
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
	gX = Fn15927(m, f, d, g+12, e)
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
	Fn14406(m, gZ)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	Fn15908(m, f, 8976391, 334)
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
	Fn15026(m)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	Fn15027(m, 8986034, 586, 8535560)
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
	Fn15028(m, 6, 147, 8560356, b+48)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	c = -2
	goto b
}
func Fn19613(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	dH = Fn16356(m, dG, k, dF, 0)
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
	bo = Fn19608(m, l4, l5, l0+8, dJ, dK, b+16, b+12)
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
	dX = Fn15941(m, b+1128, l1, N)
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
	eF = Fn15951(m, bY, g, b0)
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
	Fn15911(m, g, 32)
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
	eQ = Fn19607(m, d, b+1156, b+1168, l, b+1040, b+1088)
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
	fG = Fn17963(m, d, c+32, c1, fF, l, n, h)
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
	Fn15911(m, c+c4, c4)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	Fn15911(m, c - -64, 67)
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
	fM = Fn15934(m, h, cA, H+12)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	if fM == 0 {
		goto as
	}
	fO = *(*int32)(unsafe.Add(a, uint32(H)+12))
	fP = Fn17964(m, d, f, be^1, bf, l, n, fO, cA)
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
	Fn15911(m, e+16, 32)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	m.G0 = e + 80
	o = base.B2i32(T == 0)
b:
	fY = Fn15947(m, b+1128)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	Fn15911(m, b+1168, 49)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	Fn15911(m, b+1088, 32)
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
	Fn15911(m, l1, N)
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
	Fn15911(m, p+16, 1024)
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
	Fn15911(m, v, 32)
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
	Fn15026(m)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	Fn15027(m, 8989182, 74, 8717453)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(b))) = l3
	Fn15028(m, 57, 179, 8427741, b)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	goto az
x:
	Fn15026(m)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	Fn15027(m, 8989182, 80, 8717453)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	aq = 0
	Fn15028(m, 57, 128, aq, aq)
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
	eH = Fn19606(m, d, f, l, aD, aR^1+aP, aQ, g)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	if eH == 0 {
		F = aO
		goto c
	}
	eJ = Fn15951(m, bY, g, b0)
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
	fV = Fn17965(m, d, O, e+4, db, l, e+48, db)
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
	Fn15910(m, w, W, 8989182, 309)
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
func Fn19833(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var av, bj, bk, bl, bm, bn, bo, aw, d, bp, k, bq, e, br, c, ax int32
	var ay, bs, bt, az, bu, T, aA, l, f, b, bv, g, h, bw, i, bx int32
	var j, by, aB, U, n, bz, bA, bB, bC, aC, V, aD, o, bD, bE, bF int32
	var bG, aE, W, p, bH, bI, bJ, bK, aF, X, aG, q, bL, bM, bN, bO int32
	var aH, Y, r, bP, bQ, bR, bS, aI, Z, aJ, s, bT, bU, bV, bW, aK int32
	var aa, t, bX, bY, bZ, b0, aL, ab, aM, u, b1, b2, b3, b4, aN, ac int32
	var v, b5, b6, b7, b8, aO, ad, aP, w, b9, ca, cb, cc, aQ, ae, x int32
	var cd, ce, cf, cg, aR, af, aS, y, ch, ci, cj, ck, aT, ag, z, cl int32
	var cm, cn, co, aU, ah, aV, A, cp, cq, cr, cs, aW, ai, B, ct, cu int32
	var cv, cw, aX, aj, aY, C, cx, cy, cz, cA, aZ, ak, D, cB, cC, cD int32
	var cE, a0, al, a1, E, cF, cG, cH, cI, a2, am, F, cJ, cK, cL, cM int32
	var a3, an, a4, G, cN, cO, cP, cQ, a5, ao, H, cR, cS, cT, cU, a6 int32
	var ap, a7, I, cV, cW, cX, cY, a8, aq, J, cZ, c0, c1, c2, a9, ar int32
	var ba, K, c3, c4, c5, c6, bb, as, L, c7, c8, c9, da, bc, at, bd int32
	var N, db, dc, dd, de, be, au, O, df, dg, dh, di, bf, bg, P, dj int32
	var dk, dl, dm, bh, Q, dn, do, dp, dq, bi, R, dr, ds, dt, du, S int32
	var dv, dw, dx, dy int32
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	d = l0 + 128
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	k = 16
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	e = 24
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	c = 8
	ax = bp<<(uint(k)%32) | bq<<(uint(e)%32) | br<<(uint(c)%32)
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	T = bs | (bt<<(uint(k)%32) | az<<(uint(e)%32)) | bu<<(uint(c)%32)
	aA = 1640531527
	l = ax | ay - T - aA
	f = 6
	b = 1020
	bv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(l)>>(uint(f)%32))&b)+uint32(_consts[41])))
	g = 255
	h = 2
	bw = *(*int32)(unsafe.Add(a, uint32(l&g<<(uint(h)%32))+uint32(_consts[42])))
	i = 14
	bx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(l)>>(uint(i)%32))&b)+uint32(_consts[43])))
	j = 22
	by = *(*int32)(unsafe.Add(a, uint32(int32(uint32(l)>>(uint(j)%32))&b)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bv ^ bw ^ bx ^ by
	aB = bk<<(uint(k)%32) | bl<<(uint(e)%32) | bj<<(uint(c)%32)
	U = bn | (bo<<(uint(k)%32) | aw<<(uint(e)%32)) | bm<<(uint(c)%32)
	n = av | aB + U + aA
	bz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(n)>>(uint(f)%32))&b)+uint32(_consts[41])))
	bA = *(*int32)(unsafe.Add(a, uint32(n&g<<(uint(h)%32))+uint32(_consts[42])))
	bB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(n)>>(uint(i)%32))&b)+uint32(_consts[43])))
	bC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(n)>>(uint(j)%32))&b)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(d))) = bz ^ bA ^ bB ^ bC
	aC = int32(uint32(ax) >> (uint(c) % 32))
	V = aC | av<<(uint(e)%32)
	aD = 1013904243
	o = V - T + aD
	bD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(o)>>(uint(f)%32))&b)+uint32(_consts[41])))
	bE = *(*int32)(unsafe.Add(a, uint32(o&g<<(uint(h)%32))+uint32(_consts[42])))
	bF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(o)>>(uint(i)%32))&b)+uint32(_consts[43])))
	bG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(o)>>(uint(j)%32))&b)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bD ^ bE ^ bF ^ bG
	aE = int32(uint32(aB) >> (uint(c) % 32))
	W = aE | ay<<(uint(e)%32)
	p = W + U - aD
	bH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(p)>>(uint(f)%32))&b)+uint32(_consts[41])))
	bI = *(*int32)(unsafe.Add(a, uint32(p&g<<(uint(h)%32))+uint32(_consts[42])))
	bJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(p)>>(uint(i)%32))&b)+uint32(_consts[43])))
	bK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(p)>>(uint(j)%32))&b)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bH ^ bI ^ bJ ^ bK
	aF = T << (uint(c) % 32)
	X = aw | aF
	aG = 2027808486
	q = V - X + aG
	bL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(q)>>(uint(f)%32))&b)+uint32(_consts[41])))
	bM = *(*int32)(unsafe.Add(a, uint32(q&g<<(uint(h)%32))+uint32(_consts[42])))
	bN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(q)>>(uint(i)%32))&b)+uint32(_consts[43])))
	bO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(q)>>(uint(j)%32))&b)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bL ^ bM ^ bN ^ bO
	aH = U << (uint(c) % 32)
	Y = az | aH
	r = W + Y - aG
	bP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(f)%32))&b)+uint32(_consts[41])))
	bQ = *(*int32)(unsafe.Add(a, uint32(r&g<<(uint(h)%32))+uint32(_consts[42])))
	bR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(i)%32))&b)+uint32(_consts[43])))
	bS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(j)%32))&b)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bP ^ bQ ^ bR ^ bS
	aI = int32(uint32(V) >> (uint(c) % 32))
	Z = aE<<(uint(e)%32) | aI
	aJ = 239350324
	s = Z - X - aJ
	bT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(s)>>(uint(f)%32))&b)+uint32(_consts[41])))
	bU = *(*int32)(unsafe.Add(a, uint32(s&g<<(uint(h)%32))+uint32(_consts[42])))
	bV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(s)>>(uint(i)%32))&b)+uint32(_consts[43])))
	bW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(s)>>(uint(j)%32))&b)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bT ^ bU ^ bV ^ bW
	aK = int32(uint32(W) >> (uint(c) % 32))
	aa = aK | aC<<(uint(e)%32)
	t = aa + Y + aJ
	bX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(f)%32))&b)+uint32(_consts[41])))
	bY = *(*int32)(unsafe.Add(a, uint32(t&g<<(uint(h)%32))+uint32(_consts[42])))
	bZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(i)%32))&b)+uint32(_consts[43])))
	b0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(j)%32))&b)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bX ^ bY ^ bZ ^ b0
	aL = X << (uint(c) % 32)
	ab = aL | int32(uint32(aH)>>(uint(e)%32))
	aM = 478700647
	u = Z - ab - aM
	b1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(f)%32))&b)+uint32(_consts[41])))
	b2 = *(*int32)(unsafe.Add(a, uint32(u&g<<(uint(h)%32))+uint32(_consts[42])))
	b3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(i)%32))&b)+uint32(_consts[43])))
	b4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(j)%32))&b)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = b1 ^ b2 ^ b3 ^ b4
	aN = Y << (uint(c) % 32)
	ac = aN | int32(uint32(aF)>>(uint(e)%32))
	v = aa + ac + aM
	b5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(f)%32))&b)+uint32(_consts[41])))
	b6 = *(*int32)(unsafe.Add(a, uint32(v&g<<(uint(h)%32))+uint32(_consts[42])))
	b7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(i)%32))&b)+uint32(_consts[43])))
	b8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(j)%32))&b)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = b5 ^ b6 ^ b7 ^ b8
	aO = int32(uint32(Z) >> (uint(c) % 32))
	ad = aK<<(uint(e)%32) | aO
	aP = 957401293
	w = ad - ab - aP
	b9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(w)>>(uint(f)%32))&b)+uint32(_consts[41])))
	ca = *(*int32)(unsafe.Add(a, uint32(w&g<<(uint(h)%32))+uint32(_consts[42])))
	cb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(w)>>(uint(i)%32))&b)+uint32(_consts[43])))
	cc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(w)>>(uint(j)%32))&b)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = b9 ^ ca ^ cb ^ cc
	aQ = int32(uint32(aa) >> (uint(c) % 32))
	ae = aI<<(uint(e)%32) | aQ
	x = ae + ac + aP
	cd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(f)%32))&b)+uint32(_consts[41])))
	ce = *(*int32)(unsafe.Add(a, uint32(x&g<<(uint(h)%32))+uint32(_consts[42])))
	cf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(i)%32))&b)+uint32(_consts[43])))
	cg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(j)%32))&b)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = cd ^ ce ^ cf ^ cg
	aR = ab << (uint(c) % 32)
	af = aR | int32(uint32(aN)>>(uint(e)%32))
	aS = 1914802585
	y = ad - af - aS
	ch = *(*int32)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(f)%32))&b)+uint32(_consts[41])))
	ci = *(*int32)(unsafe.Add(a, uint32(y&g<<(uint(h)%32))+uint32(_consts[42])))
	cj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(i)%32))&b)+uint32(_consts[43])))
	ck = *(*int32)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(j)%32))&b)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = ch ^ ci ^ cj ^ ck
	aT = ac << (uint(c) % 32)
	ag = aT | int32(uint32(aL)>>(uint(e)%32))
	z = ae + ag + aS
	cl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(f)%32))&b)+uint32(_consts[41])))
	cm = *(*int32)(unsafe.Add(a, uint32(z&g<<(uint(h)%32))+uint32(_consts[42])))
	cn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(i)%32))&b)+uint32(_consts[43])))
	co = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(j)%32))&b)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cl ^ cm ^ cn ^ co
	aU = int32(uint32(ad) >> (uint(c) % 32))
	ah = aU | aQ<<(uint(e)%32)
	aV = 465362127
	A = ah - af + aV
	cp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(f)%32))&b)+uint32(_consts[41])))
	cq = *(*int32)(unsafe.Add(a, uint32(A&g<<(uint(h)%32))+uint32(_consts[42])))
	cr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(i)%32))&b)+uint32(_consts[43])))
	cs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(j)%32))&b)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = cp ^ cq ^ cr ^ cs
	aW = int32(uint32(ae) >> (uint(c) % 32))
	ai = aO<<(uint(e)%32) | aW
	B = ai + ag - aV
	ct = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(f)%32))&b)+uint32(_consts[41])))
	cu = *(*int32)(unsafe.Add(a, uint32(B&g<<(uint(h)%32))+uint32(_consts[42])))
	cv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(i)%32))&b)+uint32(_consts[43])))
	cw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(j)%32))&b)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = ct ^ cu ^ cv ^ cw
	aX = af << (uint(c) % 32)
	aj = aX | int32(uint32(aT)>>(uint(e)%32))
	aY = 930724254
	C = ah - aj + aY
	cx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(f)%32))&b)+uint32(_consts[41])))
	cy = *(*int32)(unsafe.Add(a, uint32(C&g<<(uint(h)%32))+uint32(_consts[42])))
	cz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(i)%32))&b)+uint32(_consts[43])))
	cA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(j)%32))&b)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = cx ^ cy ^ cz ^ cA
	aZ = ag << (uint(c) % 32)
	ak = aZ | int32(uint32(aR)>>(uint(e)%32))
	D = ai + ak - aY
	cB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(f)%32))&b)+uint32(_consts[41])))
	cC = *(*int32)(unsafe.Add(a, uint32(D&g<<(uint(h)%32))+uint32(_consts[42])))
	cD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(i)%32))&b)+uint32(_consts[43])))
	cE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(j)%32))&b)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = cB ^ cC ^ cD ^ cE
	a0 = int32(uint32(ah) >> (uint(c) % 32))
	al = aW<<(uint(e)%32) | a0
	a1 = 1861448508
	E = al - aj + a1
	cF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(f)%32))&b)+uint32(_consts[41])))
	cG = *(*int32)(unsafe.Add(a, uint32(E&g<<(uint(h)%32))+uint32(_consts[42])))
	cH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(i)%32))&b)+uint32(_consts[43])))
	cI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(j)%32))&b)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = cF ^ cG ^ cH ^ cI
	a2 = int32(uint32(ai) >> (uint(c) % 32))
	am = aU<<(uint(e)%32) | a2
	F = am + ak - a1
	cJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(f)%32))&b)+uint32(_consts[41])))
	cK = *(*int32)(unsafe.Add(a, uint32(F&g<<(uint(h)%32))+uint32(_consts[42])))
	cL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(i)%32))&b)+uint32(_consts[43])))
	cM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(j)%32))&b)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = cJ ^ cK ^ cL ^ cM
	a3 = aj << (uint(c) % 32)
	an = a3 | int32(uint32(aZ)>>(uint(e)%32))
	a4 = 572070280
	G = al - an - a4
	cN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(f)%32))&b)+uint32(_consts[41])))
	cO = *(*int32)(unsafe.Add(a, uint32(G&g<<(uint(h)%32))+uint32(_consts[42])))
	cP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(i)%32))&b)+uint32(_consts[43])))
	cQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(j)%32))&b)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = cN ^ cO ^ cP ^ cQ
	a5 = ak << (uint(c) % 32)
	ao = a5 | int32(uint32(aX)>>(uint(e)%32))
	H = am + ao + a4
	cR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(f)%32))&b)+uint32(_consts[41])))
	cS = *(*int32)(unsafe.Add(a, uint32(H&g<<(uint(h)%32))+uint32(_consts[42])))
	cT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(i)%32))&b)+uint32(_consts[43])))
	cU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(j)%32))&b)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = cR ^ cS ^ cT ^ cU
	a6 = int32(uint32(al) >> (uint(c) % 32))
	ap = a2<<(uint(e)%32) | a6
	a7 = 1144140559
	I = ap - an - a7
	cV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(f)%32))&b)+uint32(_consts[41])))
	cW = *(*int32)(unsafe.Add(a, uint32(I&g<<(uint(h)%32))+uint32(_consts[42])))
	cX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(i)%32))&b)+uint32(_consts[43])))
	cY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(j)%32))&b)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = cV ^ cW ^ cX ^ cY
	a8 = int32(uint32(am) >> (uint(c) % 32))
	aq = a0<<(uint(e)%32) | a8
	J = aq + ao + a7
	cZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(f)%32))&b)+uint32(_consts[41])))
	c0 = *(*int32)(unsafe.Add(a, uint32(J&g<<(uint(h)%32))+uint32(_consts[42])))
	c1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(i)%32))&b)+uint32(_consts[43])))
	c2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(j)%32))&b)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = cZ ^ c0 ^ c1 ^ c2
	a9 = an << (uint(c) % 32)
	ar = a9 | int32(uint32(a5)>>(uint(e)%32))
	ba = 2006686179
	K = ap - ar + ba
	c3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(f)%32))&b)+uint32(_consts[41])))
	c4 = *(*int32)(unsafe.Add(a, uint32(K&g<<(uint(h)%32))+uint32(_consts[42])))
	c5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(i)%32))&b)+uint32(_consts[43])))
	c6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(j)%32))&b)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = c3 ^ c4 ^ c5 ^ c6
	bb = ao << (uint(c) % 32)
	as = bb | int32(uint32(a3)>>(uint(e)%32))
	L = aq + as - ba
	c7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(f)%32))&b)+uint32(_consts[41])))
	c8 = *(*int32)(unsafe.Add(a, uint32(L&g<<(uint(h)%32))+uint32(_consts[42])))
	c9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(i)%32))&b)+uint32(_consts[43])))
	da = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(j)%32))&b)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = c7 ^ c8 ^ c9 ^ da
	bc = int32(uint32(ap) >> (uint(c) % 32))
	at = a8<<(uint(e)%32) | bc
	bd = 281594938
	N = at - ar - bd
	db = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(f)%32))&b)+uint32(_consts[41])))
	dc = *(*int32)(unsafe.Add(a, uint32(N&g<<(uint(h)%32))+uint32(_consts[42])))
	dd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(i)%32))&b)+uint32(_consts[43])))
	de = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(j)%32))&b)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = db ^ dc ^ dd ^ de
	be = int32(uint32(aq) >> (uint(c) % 32))
	au = a6<<(uint(e)%32) | be
	O = au + as + bd
	df = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(f)%32))&b)+uint32(_consts[41])))
	dg = *(*int32)(unsafe.Add(a, uint32(O&g<<(uint(h)%32))+uint32(_consts[42])))
	dh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(i)%32))&b)+uint32(_consts[43])))
	di = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(j)%32))&b)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = df ^ dg ^ dh ^ di
	bf = ar<<(uint(c)%32) | int32(uint32(bb)>>(uint(e)%32))
	bg = 563189875
	P = at - bf - bg
	dj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(f)%32))&b)+uint32(_consts[41])))
	dk = *(*int32)(unsafe.Add(a, uint32(P&g<<(uint(h)%32))+uint32(_consts[42])))
	dl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(i)%32))&b)+uint32(_consts[43])))
	dm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(j)%32))&b)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = dj ^ dk ^ dl ^ dm
	bh = as<<(uint(c)%32) | int32(uint32(a9)>>(uint(e)%32))
	Q = au + bh + bg
	dn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(f)%32))&b)+uint32(_consts[41])))
	do = *(*int32)(unsafe.Add(a, uint32(Q&g<<(uint(h)%32))+uint32(_consts[42])))
	dp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(i)%32))&b)+uint32(_consts[43])))
	dq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(j)%32))&b)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = dn ^ do ^ dp ^ dq
	bi = 1126379749
	R = be<<(uint(e)%32) | int32(uint32(at)>>(uint(c)%32)) - bf - bi
	dr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(f)%32))&b)+uint32(_consts[41])))
	ds = *(*int32)(unsafe.Add(a, uint32(R&g<<(uint(h)%32))+uint32(_consts[42])))
	dt = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(i)%32))&b)+uint32(_consts[43])))
	du = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(j)%32))&b)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = dr ^ ds ^ dt ^ du
	S = bc<<(uint(e)%32) | int32(uint32(au)>>(uint(c)%32)) + bh + bi
	dv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(f)%32))&b)+uint32(_consts[41])))
	dw = *(*int32)(unsafe.Add(a, uint32(S&g<<(uint(h)%32))+uint32(_consts[42])))
	dx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(i)%32))&b)+uint32(_consts[43])))
	dy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(j)%32))&b)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = dv ^ dw ^ dx ^ dy
	return 1
}
func Fn20276(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aw, cm, b, k, cn, ax, a0, aa, q, a1, co, a2, cp, cq, ab, r int32
	var F, cr, cs, ct, cu, cv, cw, a3, cx, cy, cz, cA, cB, cC, ac, cD int32
	var ay, a4, az, d, aA, ad, cE, cF, cG, ae, cH, cI, cJ, a5, a6, cK int32
	var s, a7, cL, a8, cM, c, i, cN, a9, cO, ba, cP, bb, bc, j, aB int32
	var t, G, cQ, cR, cS, cT, cU, cV, bd, cW, cX, cY, cZ, c0, c1, af int32
	var c2, be, c3, c4, bf, c5, bg, bh, c6, u, H, c7, c8, c9, da, db int32
	var dc, bi, dd, de, df, dg, dh, di, ag, dj, dk, dl, bj, v, I, dm int32
	var dn, do, dp, dq, dr, bk, ds, dt, du, dv, dw, dx, ah, dy, dz, dA int32
	var bl, ai, aC, aD, aE, aF, bm, bn, dB, bo, dC, w, x, J, dD, dE int32
	var dF, dG, dH, dI, bp, dJ, dK, dL, dM, dN, dO, aj, bq, dP, dQ, dR int32
	var dS, dT, ak, br, bs, dU, dV, dW, al, dX, bt, dY, am, bu, K, aG int32
	var aH, aI, bv, bw, aJ, aK, bx, an, by, bz, bA, bB, L, aL, bC, aM int32
	var aN, bD, ao, bE, bF, N, dZ, bG, aO, aP, y, aQ, bH, aR, O, bI int32
	var d0, z, P, d1, d2, d3, d4, d5, d6, bJ, d7, d8, d9, ea, eb, ec int32
	var ap, aq, ed, bK, aS, Q, aT, bL, bM, A, l, aU, bN, bO, ee, ef int32
	var bP, bQ, bR, bS, bT, bU, aV, bV, n, bW, eg, eh, ei, bX, ej, bY int32
	var ek, el, R, S, T, bZ, U, V, B, W, em, ar, en, eo, ep, b0 int32
	var C, X, eq, er, es, et, eu, ev, ew, b1, ex, ey, ez, eA, eB, eC int32
	var as, eD, at, b2, eE, eF, b3, b4, o, b5, b6, eG, b7, b8, eH, eI int32
	var b9, eJ, ca, cb, cc, cd, eK, ce, eL, cf, eM, eN, aW, cg, eO, eP int32
	var eQ, ch, D, eR, eS, ci, cj, ck, eT, eU, eV, cl, eW, eX, eY, aX int32
	var aY, aZ, e, g, f, Y, eZ, au, e0, e1, e2, p, E, Z, e3, av int32
	var e4, e5, e6, h int32
	_ = dZ
	aw = 0
	cm = m.G0
	b = cm - 96
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(k)+56))
	ax = *(*int32)(unsafe.Add(a, uint32(cn)+36))
	a0 = 8
	aa = int32(uint32((ax^base.I32_rotr(ax, int32(16)))&-16711936)>>(uint(a0)%32)) ^ base.I32_rotr(ax, a0)
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(q) <= uint32(aa) {
		goto F
	}
	if aa != 0 {
		goto G
	}
	C = *(*int32)(unsafe.Add(a, uint32(k)+72))
	X = *(*int32)(unsafe.Add(a, uint32(C)+20))
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	er = int32(*(*uint8)(unsafe.Add(a, uint32(C)+28)))
	if er&4 == 0 {
		goto l
	}
	es = *(*int32)(unsafe.Add(a, uint32(X)+28))
	et = *(*int32)(unsafe.Add(a, uint32(C)+24))
	if uint32(es) < uint32(et) {
		goto l
	}
	eu = *(*int32)(unsafe.Add(a, uint32(X)+104))
	if eu == 0 {
		at = q
		goto H
	}
	ev = Fn20013(m, C)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	as = ev
m:
	if as != 0 {
		h = as
		goto c
	}
	eD = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	at = eD
H:
	b2 = at + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b2
	eE = *(*int32)(unsafe.Add(a, _consts[45]))
	eF = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	b3 = base.I32_div_u_s(eE, eF)
	if b3 == at {
		goto I
	}
	o = b2
J:
	b5 = 0
	b6 = base.B2i32(eq == b5)
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if eG == b5 {
		D = o
		goto i
	}
	if 2 <= uint32(o) {
		goto K
	}
	cc = 0
L:
	if cc != o {
		D = o
		goto i
	}
	cd = Fn20282(m, l0, o, b+92, b6)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	if cd != 0 {
		h = cd
		goto c
	}
	ce = *(*int32)(unsafe.Add(a, uint32(b)+92))
	eL = *(*int32)(unsafe.Add(a, uint32(ce)+72))
	cf = Fn20023(m, eL)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	Fn20277(m, ce)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	if cf != 0 {
		h = cf
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	cg = aW + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = cg
	eO = *(*int32)(unsafe.Add(a, _consts[45]))
	eP = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	eQ = base.I32_div_u_s(eO, eP)
	if aW != eQ {
		D = cg
		goto i
	}
	ch = aW + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ch
	D = ch
i:
	eR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+56))
	ci = 8
	*(*int32)(unsafe.Add(a, uint32(eS)+28)) = int32(uint32((D^base.I32_rotr(D, int32(16)))&-16711936)>>(uint(ci)%32)) ^ base.I32_rotr(D, ci)
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l2))) = cj
	ck = Fn20282(m, l0, cj, l1, b6)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	if ck != 0 {
		h = ck
		goto c
	}
	eU = *(*int32)(unsafe.Add(a, uint32(l1)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+72))
	cl = Fn20023(m, eV)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	if cl == 0 {
		goto M
	}
	eX = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn20277(m, eX)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	h = cl
c:
	m.G0 = b + 96
	return h
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 79763
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 8646157
	a1 = 11
	Fn19918(m, a1, 9006668, b - -64)
	a = m.M
	co = m.ExcPending
	if co == 0 {
		h = a1
		goto c
	}
a:
	return 0
e:
	if E == 0 {
		h = p
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(E)+72))
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+28)))
	if e3&32 != 0 {
		goto N
	}
	Fn19977(m, Z)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	h = p
	goto c
b:
	Y = *(*int32)(unsafe.Add(a, uint32(g)+72))
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+28)))
	if eZ&32 != 0 {
		goto O
	}
	Fn19977(m, Y)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	p = e
	E = f
	goto e
n:
	if aY == 0 {
		p = aX
		E = aZ
		goto e
	}
	e = aX
	g = aY
	f = aZ
	goto b
G:
	switch l4 - 1 {
	case 0:
		goto P
	case 1:
		goto Q
	default:
		ab = aw
	}
j:
	r = *(*int32)(unsafe.Add(a, uint32(k)+72))
	F = *(*int32)(unsafe.Add(a, uint32(r)+20))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(r)+28)))
	if cr&4 == 0 {
		goto o
	}
	cs = *(*int32)(unsafe.Add(a, uint32(F)+28))
	ct = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if uint32(cs) < uint32(ct) {
		goto o
	}
	cu = *(*int32)(unsafe.Add(a, uint32(F)+104))
	if cu == 0 {
		goto R
	}
	cv = Fn20013(m, r)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	ac = cv
p:
	if ac != 0 {
		h = ac
		goto c
	}
R:
	cD = *(*int32)(unsafe.Add(a, uint32(k)+56))
	ay = aa - 1
	a4 = 8
	*(*int32)(unsafe.Add(a, uint32(cD)+36)) = int32(uint32((ay^base.I32_rotr(ay, int32(16)))&-16711936)>>(uint(a4)%32)) ^ base.I32_rotr(ay, a4)
	az = ab
	d = 0
	aA = aw
S:
	if d != 0 {
		goto T
	}
	ae = *(*int32)(unsafe.Add(a, uint32(k)+56))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+33)))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+32)))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+34)))
	a5 = cH<<16 | cI<<24 | cJ<<8
	a6 = ae + 35
U:
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	s = cK | a5
	if base.B2i32(uint32(s) <= uint32(q))&base.B2i32(uint32(aA) <= uint32(aa)) == 0 {
		goto V
	}
	a8 = Fn20282(m, l0, s, b+92, 0)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if a8 != 0 {
		p = a8
		E = d
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+92))
	i = *(*int32)(unsafe.Add(a, uint32(c)+56))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(i)+5)))
	a9 = cN << 16
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	ba = cO << 24
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(i)+6)))
	bb = cP << 8
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(i)+7)))
	j = a9 | ba | bb | bc
	aB = az & 255
	if aB != 0 {
		goto q
	}
	if j != 0 {
		goto q
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+72))
	G = *(*int32)(unsafe.Add(a, uint32(t)+20))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(t)+28)))
	if cQ&4 == 0 {
		goto r
	}
	cR = *(*int32)(unsafe.Add(a, uint32(G)+28))
	cS = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if uint32(cR) < uint32(cS) {
		goto r
	}
	cT = *(*int32)(unsafe.Add(a, uint32(G)+104))
	if cT == 0 {
		be = i
		goto W
	}
	cU = Fn20013(m, t)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	af = cU
s:
	if af != 0 {
		e = af
		g = c
		f = d
		goto b
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	be = c2
W:
	*(*int32)(unsafe.Add(a, uint32(l2))) = s
	c3 = *(*int32)(unsafe.Add(a, uint32(k)+56))
	c4 = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(c3)+32)) = c4
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	bf = 0
	R = bf
	S = bf
	T = b + 92
f:
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(T))) = bZ
	U = R
	V = bZ
	B = S
g:
	if d == 0 {
		goto t
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+72))
	em = int32(*(*uint8)(unsafe.Add(a, uint32(W)+28)))
	if em&32 != 0 {
		goto X
	}
	Fn19977(m, W)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
t:
	b0 = 1
	if V&255 != 0 {
		az = b0
		d = B
		aA = aA + b0
		goto S
	}
	aX = U
	aY = B
	aZ = 0
	goto n
Q:
	ab = 1
	goto j
P:
	if uint32(q) < uint32(l3) {
		ab = aw
		goto j
	}
	a2 = Fn20275(m, l0, l3, b+92, 0)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if a2 != 0 {
		h = a2
		goto c
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+92)))
	ab = base.B2i32(cq == 2)
	goto j
o:
	a3 = *(*int32)(unsafe.Add(a, uint32(F)+44))
	if a3 != 0 {
		h = a3
		goto c
	}
	cx = *(*int32)(unsafe.Add(a, uint32(F)+156))
	cy = *(*int32)(unsafe.Add(a, uint32(F)+168))
	if uint32(cy) < uint32(cx) {
		goto Y
	}
	cB = Fn20015(m, r)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	ac = cB
	goto p
Y:
	cz = Fn20014(m, r)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	ac = cz
	goto p
T:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+56))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+1)))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+2)))
	a5 = cE<<16 | cF<<24 | cG<<8
	a6 = ad + 3
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 79819
	*(*int32)(unsafe.Add(a, uint32(b))) = 8646157
	a7 = 11
	Fn19918(m, a7, 9006668, b)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	p = a7
	E = d
	goto e
q:
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bg = 2
	if uint32(int32(uint32(c5)>>(uint(bg)%32))-bg) < uint32(j) {
		goto Z
	}
	if aB == 0 {
		goto u
	}
	if l3 != s {
		goto aa
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	*(*int32)(unsafe.Add(a, uint32(l2))) = s
	u = *(*int32)(unsafe.Add(a, uint32(c)+72))
	H = *(*int32)(unsafe.Add(a, uint32(u)+20))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+28)))
	if c7&4 == 0 {
		goto v
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(H)+28))
	c9 = *(*int32)(unsafe.Add(a, uint32(u)+24))
	if uint32(c8) < uint32(c9) {
		goto v
	}
	da = *(*int32)(unsafe.Add(a, uint32(H)+104))
	if da == 0 {
		goto ac
	}
	db = Fn20013(m, u)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	ag = db
w:
	if ag != 0 {
		e = ag
		g = c
		f = d
		goto b
	}
ac:
	if j == 0 {
		goto ad
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+9)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+8)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+10)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+11)))
	bm = aC<<16 | aD<<24 | aE<<8 | aF
	if uint32(q) < uint32(bm) {
		goto ae
	}
	bo = Fn20282(m, l0, bm, b+88, 0)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	if bo != 0 {
		e = bo
		g = c
		f = d
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	x = *(*int32)(unsafe.Add(a, uint32(w)+72))
	J = *(*int32)(unsafe.Add(a, uint32(x)+20))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(x)+28)))
	if dD&4 == 0 {
		goto x
	}
	dE = *(*int32)(unsafe.Add(a, uint32(J)+28))
	dF = *(*int32)(unsafe.Add(a, uint32(x)+24))
	if uint32(dE) < uint32(dF) {
		goto x
	}
	dG = *(*int32)(unsafe.Add(a, uint32(J)+104))
	if dG == 0 {
		goto y
	}
	dH = Fn20013(m, x)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	aj = dH
z:
	if aj == 0 {
		goto y
	}
	bq = aj
af:
	Fn20277(m, w)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	e = bq
	g = c
	f = d
	goto b
r:
	bd = *(*int32)(unsafe.Add(a, uint32(G)+44))
	if bd != 0 {
		e = bd
		g = c
		f = d
		goto b
	}
	cW = *(*int32)(unsafe.Add(a, uint32(G)+156))
	cX = *(*int32)(unsafe.Add(a, uint32(G)+168))
	if uint32(cX) < uint32(cW) {
		goto ag
	}
	c0 = Fn20015(m, t)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	af = c0
	goto s
ag:
	cY = Fn20014(m, t)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	af = cY
	goto s
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 79848
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8646157
	bh = 11
	Fn19918(m, bh, 9006668, b+16)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	e = bh
	g = c
	f = d
	goto b
u:
	if j == 0 {
		goto ah
	}
	K = 0
	if l3 == K {
		y = K
		goto h
	}
	if l4 == 2 {
		goto ai
	}
	if j == 1 {
		y = K
		goto h
	}
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bx = 8
	an = int32(uint32((aK^base.I32_rotr(aK, int32(16)))&-16711936)>>(uint(bx)%32)) ^ base.I32_rotr(aK, bx) - l3
	by = aJ - an
	if base.B2i32(by < aJ)^base.B2i32(aJ < an) != 0 {
		goto aj
	}
	bz = by
ak:
	if an < 0 {
		goto al
	}
	bA = an
am:
	bB = K
	L = bA
	aL = i + 15
	bC = 0
an:
	aM = 0
	aN = *(*int32)(unsafe.Add(a, uint32(aL-3)))
	bD = 8
	ao = int32(uint32((aN^base.I32_rotr(aN, int32(16)))&-16711936)>>(uint(bD)%32)) ^ base.I32_rotr(aN, bD) - l3
	bE = aM - ao
	if base.B2i32(bE < aM)^base.B2i32(aM < ao) != 0 {
		goto ao
	}
	bF = bE
ap:
	if ao < 0 {
		goto aq
	}
	N = ao
ar:
	dZ = base.B2i32(uint32(N) < uint32(L))
	if uint32(N) < uint32(L) {
		goto as
	}
	bG = L
at:
	aO = bC + 1
	if uint32(N) < uint32(L) {
		goto au
	}
	aP = bB
av:
	if aO != a9+ba+bb+bc-1 {
		bB = aP
		L = bG
		aL = aL + 4
		bC = aO
		goto an
	}
	y = aP
h:
	aQ = 8
	bH = i + y<<2 + aQ
	aR = *(*int32)(unsafe.Add(a, uint32(bH)))
	O = int32(uint32((aR^base.I32_rotr(aR, int32(16)))&-16711936)>>(uint(aQ)%32)) ^ base.I32_rotr(aR, aQ)
	if base.B2i32(uint32(O) <= uint32(q))&base.B2i32(1 < uint32(O)) == 0 {
		goto aw
	}
	if l3 == O {
		goto k
	}
	if base.B2i32(l4 != 2)|base.B2i32(uint32(l3) <= uint32(O)) == 0 {
		goto k
	}
	if aB == 0 {
		goto k
	}
	U = 0
	V = 1
	B = c
	goto g
aa:
	if base.B2i32(l4 == 2)&base.B2i32(uint32(s) < uint32(l3)) == 0 {
		goto u
	}
	goto ab
v:
	bi = *(*int32)(unsafe.Add(a, uint32(H)+44))
	if bi != 0 {
		e = bi
		g = c
		f = d
		goto b
	}
	dd = *(*int32)(unsafe.Add(a, uint32(H)+156))
	de = *(*int32)(unsafe.Add(a, uint32(H)+168))
	if uint32(de) < uint32(dd) {
		goto ax
	}
	dh = Fn20015(m, u)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	ag = dh
	goto w
ax:
	df = Fn20014(m, u)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	ag = df
	goto w
ad:
	if d == 0 {
		goto ay
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+72))
	I = *(*int32)(unsafe.Add(a, uint32(v)+20))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(v)+28)))
	if dm&4 == 0 {
		goto A
	}
	dn = *(*int32)(unsafe.Add(a, uint32(I)+28))
	do = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if uint32(dn) < uint32(do) {
		goto A
	}
	dp = *(*int32)(unsafe.Add(a, uint32(I)+104))
	if dp == 0 {
		goto az
	}
	dq = Fn20013(m, v)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	ah = dq
B:
	if ah != 0 {
		e = ah
		g = c
		f = d
		goto b
	}
az:
	dy = *(*int32)(unsafe.Add(a, uint32(d)+56))
	dz = *(*int32)(unsafe.Add(a, uint32(c)+56))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA
	bl = 0
	R = bl
	S = bl
	T = b + 92
	goto f
ay:
	dj = *(*int32)(unsafe.Add(a, uint32(k)+56))
	dk = *(*int32)(unsafe.Add(a, uint32(c)+56))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj)+32)) = dl
	bj = 0
	R = bj
	S = bj
	T = b + 92
	goto f
A:
	bk = *(*int32)(unsafe.Add(a, uint32(I)+44))
	if bk != 0 {
		e = bk
		g = c
		f = d
		goto b
	}
	ds = *(*int32)(unsafe.Add(a, uint32(I)+156))
	dt = *(*int32)(unsafe.Add(a, uint32(I)+168))
	if uint32(dt) < uint32(ds) {
		goto aA
	}
	dw = Fn20015(m, v)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	ah = dw
	goto B
aA:
	du = Fn20014(m, v)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	ah = du
	goto B
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 79882
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8646157
	bn = 11
	Fn19918(m, bn, 9006668, b+48)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	e = bn
	g = c
	f = d
	goto b
y:
	dQ = *(*int32)(unsafe.Add(a, uint32(w)+56))
	dR = *(*int32)(unsafe.Add(a, uint32(c)+56))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(w)+56))
	ak = j - 1
	br = 8
	*(*int32)(unsafe.Add(a, uint32(dT)+4)) = int32(uint32((ak^base.I32_rotr(ak, int32(16)))&-16711936)>>(uint(br)%32)) ^ base.I32_rotr(ak, br)
	bs = ak << 2
	if bs != 0 {
		goto aB
	}
aC:
	Fn20277(m, w)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	if d == 0 {
		goto aD
	}
	dX = *(*int32)(unsafe.Add(a, uint32(d)+72))
	bt = Fn20023(m, dX)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	if bt != 0 {
		e = bt
		g = c
		f = d
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*uint8)(unsafe.Add(a, uint32(am)+3)) = uint8(aF)
	*(*uint8)(unsafe.Add(a, uint32(am)+2)) = uint8(aE)
	*(*uint8)(unsafe.Add(a, uint32(am)+1)) = uint8(aC)
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(aD)
aE:
	bu = 0
	R = bu
	S = bu
	T = b + 92
	goto f
x:
	bp = *(*int32)(unsafe.Add(a, uint32(J)+44))
	if bp != 0 {
		bq = bp
		goto af
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(J)+156))
	dK = *(*int32)(unsafe.Add(a, uint32(J)+168))
	if uint32(dK) < uint32(dJ) {
		goto aF
	}
	dN = Fn20015(m, x)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	aj = dN
	goto z
aF:
	dL = Fn20014(m, x)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	aj = dL
	goto z
aB:
	dU = *(*int32)(unsafe.Add(a, uint32(w)+56))
	dV = *(*int32)(unsafe.Add(a, uint32(c)+56))
	base.MemoryCopy(m, dU+8, dV+12, bs)
	goto aC
aD:
	al = *(*int32)(unsafe.Add(a, uint32(k)+56))
	*(*uint8)(unsafe.Add(a, uint32(al)+35)) = uint8(aF)
	*(*uint8)(unsafe.Add(a, uint32(al)+34)) = uint8(aE)
	*(*uint8)(unsafe.Add(a, uint32(al)+33)) = uint8(aC)
	*(*uint8)(unsafe.Add(a, uint32(al)+32)) = uint8(aD)
	goto aE
ah:
	U = 0
	V = az
	B = c
	goto g
ai:
	aG = K
	aH = i + 11
aG:
	aI = *(*int32)(unsafe.Add(a, uint32(aH-3)))
	bv = 8
	if uint32(int32(uint32((aI^base.I32_rotr(aI, int32(16)))&-16711936)>>(uint(bv)%32))^base.I32_rotr(aI, bv)) <= uint32(l3) {
		y = aG
		goto h
	}
	bw = aG + 1
	if j != bw {
		aG = bw
		aH = aH + 4
		goto aG
	}
	y = 0
	goto h
aj:
	bz = 2147483647
	goto ak
al:
	bA = bz
	goto am
ao:
	bF = 2147483647
	goto ap
aq:
	N = bF
	goto ar
as:
	bG = N
	goto at
au:
	aP = aO
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 79947
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8646157
	bI = 11
	Fn19918(m, bI, 9006668, b+32)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	aX = bI
	aY = c
	aZ = d
	goto n
k:
	*(*int32)(unsafe.Add(a, uint32(l2))) = O
	z = *(*int32)(unsafe.Add(a, uint32(c)+72))
	P = *(*int32)(unsafe.Add(a, uint32(z)+20))
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+28)))
	if d1&4 == 0 {
		goto C
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(P)+28))
	d3 = *(*int32)(unsafe.Add(a, uint32(z)+24))
	if uint32(d2) < uint32(d3) {
		goto C
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(P)+104))
	if d4 == 0 {
		goto aH
	}
	d5 = Fn20013(m, z)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	ap = d5
D:
	if ap != 0 {
		e = ap
		g = c
		f = d
		goto b
	}
aH:
	aq = j - 1
	if uint32(y) < uint32(aq) {
		goto aI
	}
aJ:
	bK = 8
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = int32(uint32((aq^base.I32_rotr(aq, int32(16)))&-16711936)>>(uint(bK)%32)) ^ base.I32_rotr(aq, bK)
	aS = *(*int32)(unsafe.Add(a, uint32(l2)))
	Q = 1
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if aT == 0 {
		n = Q
		goto d
	}
	bL = *(*int32)(unsafe.Add(a, uint32(aT)))
	if uint32(bL) < uint32(aS) {
		goto E
	}
	bM = aS - 1
	if uint32(bL) <= uint32(bM) {
		n = Q
		goto d
	}
	A = aT
	l = bM
aK:
	aU = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if aU != 0 {
		goto aL
	}
	ee = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(ee) <= 4000 {
		goto aM
	}
	bP = A + 12
	bQ = base.I32_rem_u_s(l, int32(125))
	bR = *(*int32)(unsafe.Add(a, uint32(bP+bQ<<2)))
	if bR == 0 {
		n = Q
		goto d
	}
	bS = bR
	bT = bQ
aN:
	if bS == l+1 {
		goto E
	}
	bU = bT + 1
	if bU != 125 {
		goto aO
	}
	aV = 0
aP:
	bV = *(*int32)(unsafe.Add(a, uint32(bP+aV<<2)))
	if bV != 0 {
		bS = bV
		bT = aV
		goto aN
	}
	n = Q
d:
	bW = Fn20282(m, l0, aS, l1, n)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	if bW != 0 {
		goto aQ
	}
	eh = *(*int32)(unsafe.Add(a, uint32(l1)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+72))
	bX = Fn20023(m, ei)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	if bX == 0 {
		goto aR
	}
	ek = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn20277(m, ek)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	R = bX
	S = c
	T = l1
	goto f
C:
	bJ = *(*int32)(unsafe.Add(a, uint32(P)+44))
	if bJ != 0 {
		e = bJ
		g = c
		f = d
		goto b
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(P)+156))
	d8 = *(*int32)(unsafe.Add(a, uint32(P)+168))
	if uint32(d8) < uint32(d7) {
		goto aS
	}
	eb = Fn20015(m, z)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	ap = eb
	goto D
aS:
	d9 = Fn20014(m, z)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	ap = d9
	goto D
aI:
	ed = *(*int32)(unsafe.Add(a, uint32(i+j<<2+4)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = ed
	goto aJ
E:
	n = 0
	goto d
aL:
	bN = base.I32_div_u_s(l, aU)
	bO = *(*int32)(unsafe.Add(a, uint32(A+bN<<2)+12))
	if bO != 0 {
		A = bO
		l = l - bN*aU
		goto aK
	}
	n = Q
	goto d
aM:
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(A+int32(uint32(l)>>3))+12)))
	n = (int32(uint32(ef)>>(uint(l&7)%32)) ^ -1) & 1
	goto d
aO:
	aV = bU
	goto aP
aQ:
	U = bW
	V = 0
	B = c
	goto g
aR:
	bY = 0
	U = bY
	V = bY
	B = c
	goto g
X:
	ar = *(*int32)(unsafe.Add(a, uint32(W)+20))
	en = *(*int32)(unsafe.Add(a, uint32(ar)+144))
	*(*int32)(unsafe.Add(a, uint32(ar)+144)) = W
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(ar)+128))
	*(*int32)(unsafe.Add(a, uint32(ar)+128)) = eo - 1
	goto t
l:
	b1 = *(*int32)(unsafe.Add(a, uint32(X)+44))
	if b1 != 0 {
		h = b1
		goto c
	}
	ex = *(*int32)(unsafe.Add(a, uint32(X)+156))
	ey = *(*int32)(unsafe.Add(a, uint32(X)+168))
	if uint32(ey) < uint32(ex) {
		goto aT
	}
	eB = Fn20015(m, C)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	as = eB
	goto m
aT:
	ez = Fn20014(m, C)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	as = ez
	goto m
I:
	b4 = at + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b4
	o = b4
	goto J
K:
	b7 = 2
	b8 = o - b7
	eH = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	eI = base.I32_div_u_s(eH, int32(5))
	b9 = 1
	eJ = base.I32_rem_u_s(b8, eI+b9)
	ca = b8 - eJ
	if ca+b9 == b3 {
		goto aU
	}
	cb = b7
aV:
	cc = cb + ca
	goto L
aU:
	cb = 3
	goto aV
M:
	h = 0
	goto c
O:
	au = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	e0 = *(*int32)(unsafe.Add(a, uint32(au)+144))
	*(*int32)(unsafe.Add(a, uint32(au)+144)) = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(au)+128))
	*(*int32)(unsafe.Add(a, uint32(au)+128)) = e1 - 1
	p = e
	E = f
	goto e
N:
	av = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	e4 = *(*int32)(unsafe.Add(a, uint32(av)+144))
	*(*int32)(unsafe.Add(a, uint32(av)+144)) = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(av)+128))
	*(*int32)(unsafe.Add(a, uint32(av)+128)) = e5 - 1
	h = p
	goto c
}
func Fn20533(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aj, b, c, ak, al, w, am, x, an, ao, y, z, ap, l, A, n int32
	var o, aq, ar, as, B, at, C, au, av, aw, ax, p, ay, az, aA, D int32
	var E, aB, F, aC, aD, aE, aF, q, aG, aH, aI, G, aJ, aK, d, aL int32
	var aM, f, aN, aO, H, I, J, aP, K, aQ, aR, aS, r, aT, aU, aV int32
	var L, N, aW, aX, g, aY, aZ, h, a0, a1, O, P, Q, a2, R, a3 int32
	var a4, a5, s, a6, a7, a8, S, a9, ba, bb, bc, T, t, U, bd, be int32
	var bf, V, bg, u, bh, W, X, bi, Y, bj, bk, bl, bm, bn, bo, bp int32
	var e, Z, aa, ab, ac, i, bq, br, bs, ad, ae, af, bt, ag, v, bu int32
	var ah, bv, bw, bx, j, ai, by, bz, bA, bB int32
	var k int64
	_, _, _, _ = aE, aR, a4, bv
	aj = m.G0
	b = aj - 112
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+181)))
	if ak != 0 {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+16))
	w = *(*int32)(unsafe.Add(a, uint32(al)+12))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(w)+77)))
	*(*uint8)(unsafe.Add(a, uint32(c)+84)) = uint8(am)
	x = l0 + 4
	an = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(w)+78)))
	if ao&1 == 0 {
		goto l
	}
m:
	l = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if 2 <= l {
		goto n
	}
o:
	if an&1 == 0 {
		goto p
	}
q:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+95)))
	if av == 0 {
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aw | 16
e:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if ax != 0 {
		goto b
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	p = 0
	if l4 == p {
		d = p
		goto f
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	if ay != 60 {
		goto r
	}
	aD = 118
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(aD)
	d = p
f:
	if l5 == 0 {
		g = d
		goto g
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l5))))
	if aL == 60 {
		goto s
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+228))
	aO = *(*int32)(unsafe.Add(a, uint32(l5)+24))
	H = aN + aO
	*(*int32)(unsafe.Add(a, uint32(f)+228)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 14131
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d & -134254609
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
	if d&524288 != 0 {
		goto t
	}
	J = 14130
u:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b + 48
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	K = *(*int32)(unsafe.Add(a, uint32(aP)+132))
	if K < H {
		goto v
	}
	aR = Fn20528(m, b+84, l5)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aT = *(*int32)(unsafe.Add(a, uint32(r)+228))
	aU = *(*int32)(unsafe.Add(a, uint32(l5)+24))
	*(*int32)(unsafe.Add(a, uint32(r)+228)) = aT - aU
	aV = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	L = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = aV | L&32784
	N = L | d&134254608
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	aW = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if 0 < aW {
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(r)+40))
	if 0 < aX {
		goto b
	}
	g = N
g:
	if l6 == 0 {
		goto h
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l6))))
	if aY == 60 {
		goto w
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+48))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+228))
	a1 = *(*int32)(unsafe.Add(a, uint32(l6)+24))
	O = a0 + a1
	*(*int32)(unsafe.Add(a, uint32(h)+228)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 14131
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g & -134254609
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = P
	if g&524288 != 0 {
		goto x
	}
	Q = 14130
y:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b + 48
	a2 = *(*int32)(unsafe.Add(a, uint32(h)))
	R = *(*int32)(unsafe.Add(a, uint32(a2)+132))
	if R < O {
		goto z
	}
	a4 = Fn20528(m, b+84, l6)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+84))
	a6 = *(*int32)(unsafe.Add(a, uint32(s)+228))
	a7 = *(*int32)(unsafe.Add(a, uint32(l6)+24))
	*(*int32)(unsafe.Add(a, uint32(s)+228)) = a6 - a7
	a8 = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	S = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = a8 | S&32784
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S | g&134254608
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if 0 < a9 {
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(s)+40))
	if 0 < ba {
		goto b
	}
h:
	if l3 == 0 {
		goto c
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if bb == 118 {
		goto A
	}
	T = 0
B:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = *(*int32)(unsafe.Add(a, uint32(t)+364))
	if U == 0 {
		goto c
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(t)+181)))
	if bd != 0 {
		goto c
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+220)))
	if be != 0 {
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(t)+368))
	V = 0
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	u = m.T0[U].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, bf, l1, T, V, V, bg)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if u == 1 {
		goto C
	}
	if u&-3 == 0 {
		goto D
	}
	W = 1
	X = 8652067
E:
	Fn19984(m, l0, X, 0)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = W
b:
	if l4 == 0 {
		goto F
	}
d:
	Fn19924(m, c, l4)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
F:
	if l5 != 0 {
		goto G
	}
H:
	if l6 != 0 {
		goto I
	}
i:
	m.G0 = b + 112
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ai
	by = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = by + 1
	goto b
l:
	y = 0
	z = Fn20121(m, c, y, x, y)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if z != 0 {
		ai = z
		goto j
	}
	goto m
a:
	return
n:
	A = 4
	n = l<<(uint(A)%32) - A
	o = l + 1
J:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+n)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+78)))
	if as&1 == 0 {
		goto K
	}
L:
	C = o - 1
	if 2 < uint32(C) {
		n = n - 16
		o = C
		goto J
	}
	goto o
K:
	B = Fn20121(m, c, o-2, x, 0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if B != 0 {
		ai = B
		goto j
	}
	goto L
p:
	au = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = au & -2
	goto q
M:
	aE = Fn20528(m, b+84, l4)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aG = *(*int32)(unsafe.Add(a, uint32(q)+228))
	aH = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	*(*int32)(unsafe.Add(a, uint32(q)+228)) = aG - aH
	aI = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = aI | G&32784
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if 0 < aJ {
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(q)+40))
	if 0 < aK {
		goto d
	}
	d = G
	goto f
r:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	aA = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	D = az + aA
	*(*int32)(unsafe.Add(a, uint32(l0)+228)) = D
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 14130
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 14131
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l0
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = *(*int32)(unsafe.Add(a, uint32(aB)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b + 48
	if D <= F {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	Fn19984(m, l0, 9244169, b+32)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto d
s:
	aM = 118
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(aM)
	g = d
	goto g
t:
	J = I
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = K
	Fn19984(m, f, 9244169, b+16)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto b
w:
	aZ = 118
	*(*uint8)(unsafe.Add(a, uint32(l6))) = uint8(aZ)
	goto h
x:
	Q = P
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	Fn19984(m, h, 9244169, b)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto b
c:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if Y == 0 {
		goto N
	}
	e = Y
O:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if 4 <= Z {
		goto P
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ac + 4
	i = ac + 1
Q:
	Fn20546(m, l0, l4, i)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	Fn20546(m, l0, l5, i+1)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	Fn20546(m, l0, l6, i+2)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	ad = 0
	ae = i + 3
	af = int32(*(*int16)(unsafe.Add(a, uint32(l2))))
	Fn20717(m, l0, ad, ae-af, ae, af, l2, ad)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	ag = base.B2i32(l1 == 24)
	v = *(*int32)(unsafe.Add(a, uint32(e)+108))
	bu = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if bu <= v {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = v + 1
	bx = *(*int32)(unsafe.Add(a, uint32(e)+104))
	j = bx + v*20
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(j))) = 168
	goto b
A:
	bc = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	T = bc
	goto B
D:
	if u != 0 {
		goto b
	}
	goto c
C:
	W = 23
	X = 8894810
	goto E
N:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if bj != 0 {
		goto k
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0)))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+80)))
	if bl&8 != 0 {
		goto k
	}
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	bn = bm | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(bn)
k:
	bo = Fn20115(m, l0)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	e = bo
	goto O
P:
	aa = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = Z - aa
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ab + aa
	i = ab
	goto Q
R:
	ah = 0
	bv = Fn20127(m, e, 168, ag, ah, ah)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto b
G:
	Fn19924(m, c, l5)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto H
I:
	Fn19924(m, c, l6)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn20822(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
		k = 9088135
		goto d
	}
	a2 = 8590136
	ac = l & 255
	if 28 < uint32(ac) {
		k = a2
		goto d
	}
	if int32(1)<<(uint(ac)%32)&21037060 != 0 {
		k = a2
		goto d
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ac<<2)+uint32(_consts[46])))
	k = cC
d:
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = k
	Fn19984(m, c, 8580673, i+32)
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
	cL = Fn20002(m, g)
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
	Fn19984(m, aX, 8397351, 0)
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
	k = 8839872
	goto d
x:
	k = 8839561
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
	cH = Fn20002(m, v)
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
	cO = *(*int32)(unsafe.Add(a, _consts[47]))
	if cO != 0 {
		goto aB
	}
aC:
	cW = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[cW].(func(*base.Module, int32))(m, an)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto X
aB:
	cP = *(*int32)(unsafe.Add(a, _consts[49]))
	cQ = m.T0[cP].(func(*base.Module, int32) int32)(m, an)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	cS = 25704416
	cT = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[50])) = cT - cQ
	cU = 25704452
	cV = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = cV - 1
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
	Fn19984(m, c, 8652041, i)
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
	cZ = *(*int32)(unsafe.Add(a, _consts[47]))
	if cZ != 0 {
		goto aP
	}
aQ:
	c7 = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[c7].(func(*base.Module, int32))(m, ao)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto aO
aP:
	c0 = *(*int32)(unsafe.Add(a, _consts[49]))
	c1 = m.T0[c0].(func(*base.Module, int32) int32)(m, ao)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	c3 = 25704416
	c4 = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[50])) = c4 - c1
	c5 = 25704452
	c6 = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = c6 - 1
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
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(aH)&7<<1)+uint32(_consts[52]))))
	b3 = ay + ej - 10
aV:
	*(*uint16)(unsafe.Add(a, uint32(b)+22)) = uint16(b3)
	ek = *(*int32)(unsafe.Add(a, uint32(b)+40))
	el = *(*int32)(unsafe.Add(a, uint32(l4)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ek&-4097 | el<<12&4096
	b4 = Fn20823(m, l0, b)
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
	Fn19984(m, c, 8652041, i+16)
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
	dj = *(*int32)(unsafe.Add(a, _consts[47]))
	if dj != 0 {
		goto ba
	}
bb:
	dr = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[dr].(func(*base.Module, int32))(m, aq)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto aL
ba:
	dk = *(*int32)(unsafe.Add(a, _consts[49]))
	dl = m.T0[dk].(func(*base.Module, int32) int32)(m, aq)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	dn = 25704416
	do = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[50])) = do - dl
	dp = 25704452
	dq = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = dq - 1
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
	dH = *(*int32)(unsafe.Add(a, _consts[47]))
	if dH != 0 {
		goto bg
	}
bh:
	dP = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[dP].(func(*base.Module, int32))(m, as)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	goto bf
bg:
	dI = *(*int32)(unsafe.Add(a, _consts[49]))
	dJ = m.T0[dI].(func(*base.Module, int32) int32)(m, as)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	dL = 25704416
	dM = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[50])) = dM - dJ
	dN = 25704452
	dO = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = dO - 1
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
	dX = *(*int32)(unsafe.Add(a, _consts[47]))
	if dX != 0 {
		goto bi
	}
bj:
	d5 = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[d5].(func(*base.Module, int32))(m, au)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	goto a3
bi:
	dY = *(*int32)(unsafe.Add(a, _consts[49]))
	dZ = m.T0[dY].(func(*base.Module, int32) int32)(m, au)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	d1 = 25704416
	d2 = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[50])) = d2 - dZ
	d3 = 25704452
	d4 = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = d4 - 1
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
	ei = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(aD)&7<<1)+uint32(_consts[52]))))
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
	en = *(*int32)(unsafe.Add(a, _consts[47]))
	if en != 0 {
		goto bu
	}
bv:
	ev = *(*int32)(unsafe.Add(a, _consts[48]))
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
	eo = *(*int32)(unsafe.Add(a, _consts[49]))
	ep = m.T0[eo].(func(*base.Module, int32) int32)(m, az)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	er = 25704416
	es = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[50])) = es - ep
	et = 25704452
	eu = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = eu - 1
	goto bv
}
func Fn21820(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+uint32(_consts[53]))))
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
	aK = Fn28022(m, i)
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
	aN = Fn28014(m, i, aM)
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
	aR = Fn28014(m, aO, aQ)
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
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+uint32(_consts[54]))))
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
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+uint32(_consts[54]))))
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
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+uint32(_consts[54]))))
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
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+uint32(_consts[54]))))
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
	cU = Fn21385(m, l0, c)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	bt = Fn22074(m, l0, bs, E, 0, cU, b+268)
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
	c5 = Fn22183(m, bC, b+608, 256)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c5
	Fn21514(m, l0, 8574357, b+16)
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
	eO = Fn22129(m, l0, eN, c, 1)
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
	Fn21724(m, l0, cr, 9)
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
	cL = Fn12020(m, cK, b+544, b+540)
	a = m.M
	if cL != 0 {
		goto ax
	}
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+544)))
	cR = Fn22175(m, cQ, b+544|4, b+272, 255)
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
	cM = *(*int32)(unsafe.Add(a, _consts[55]))
	cN = Fn22183(m, cM, b+608, 256)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cN
	Fn21514(m, l0, 8576660, b+256)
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
	Fn21514(m, l0, 8577906, b+240)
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
	db = *(*int32)(unsafe.Add(a, _consts[56]))
	if db <= 0 {
		goto e
	}
aB:
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+152)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc<<2)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = dd
	Fn21526(m, l0, 8484587, b+224)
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
	dk = Fn12015(m, bE, b+544, dj)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	if dk == 0 {
		ao = q
		goto x
	}
	am = *(*int32)(unsafe.Add(a, _consts[55]))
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
	dB = Fn12020(m, bE, b+544, b+540)
	a = m.M
	if dB != 0 {
		goto aM
	}
	if l0 != 0 {
		goto aN
	}
	dS = *(*int32)(unsafe.Add(a, uint32(b)+604))
	dT = Fn12016(m, dS, 1)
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
	Fn22072(m, j, b+864, 47)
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
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 23806469
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b + 864
	I = Fn21784(m, l0, l1, 8389022, b+112)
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
	bU = 8590163
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bU
	Fn21514(m, l0, 8575483, b+96)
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
	F = Fn21385(m, l0, c)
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
	c4 = *(*int32)(unsafe.Add(a, _consts[55]))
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
	c2 = Fn21404(m, l0, p, b+604)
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
	da = *(*int32)(unsafe.Add(a, _consts[56]))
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
	do = Fn22183(m, 4, b+608, 256)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = do
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = q & 65535
	Fn21517(m, l0, 8576145, b+192)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = 48
	bM = 0
	dr = *(*int32)(unsafe.Add(a, uint32(c)+216))
	ds = Fn12020(m, dr, b+544, b+540)
	a = m.M
	if ds == bM {
		bH = bM
		goto aF
	}
	dt = *(*int32)(unsafe.Add(a, _consts[55]))
	du = Fn22183(m, dt, b+608, 256)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = du
	Fn21514(m, l0, 8576660, b+176)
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
	dx = Fn22183(m, am, b+608, 256)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dx
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = q & 65535
	Fn21514(m, l0, 8576487, b+208)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	goto j
aL:
	Fn21514(m, l0, 8501508, 0)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	goto j
aM:
	dC = *(*int32)(unsafe.Add(a, _consts[55]))
	dD = Fn22183(m, dC, b+608, 256)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dD
	Fn21514(m, l0, 8576660, b+160)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	goto j
y:
	ex = *(*int32)(unsafe.Add(a, _consts[55]))
	ey = Fn22183(m, ex, b+608, 256)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ey
	Fn21514(m, l0, 8574357, b+128)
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
	dJ = *(*int32)(unsafe.Add(a, _consts[56]))
	if dJ <= 0 {
		goto k
	}
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ao & 65535
	Fn21526(m, l0, 8955033, b+144)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
k:
	dL = *(*int32)(unsafe.Add(a, uint32(b)+604))
	dM = Fn12016(m, dL, 1)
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
	dQ = *(*int32)(unsafe.Add(a, _consts[56]))
	if dQ <= 0 {
		goto f
	}
bb:
	Fn21526(m, l0, 8448136, 0)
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
	dI = *(*int32)(unsafe.Add(a, _consts[56]))
	if 0 < dI {
		goto a9
	}
	goto k
ba:
	dO = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	if dO <= 0 {
		goto f
	}
	dP = *(*int32)(unsafe.Add(a, _consts[56]))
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
	d7 = *(*int32)(unsafe.Add(a, _consts[56]))
	if d7 <= 0 {
		goto c
	}
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 9022011
	d8 = *(*int32)(unsafe.Add(a, uint32(b4<<2)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d8
	Fn21526(m, l0, 9006936, b+32)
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
	Fn21362(m, l0, c, b6)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	ed = *(*int32)(unsafe.Add(a, _consts[58]))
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
	b8 = Fn21369(m, f+12, 25520400, e)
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
	Fn21370(m, l0, c, 1, b9)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	ar = l0 + 1056
	Fn22200(m, ar)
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
	Fn21519(m, l0, as, 8953474, f)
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
	dX = *(*int32)(unsafe.Add(a, uint32(I<<2)+uint32(_consts[59])))
	bU = dX
	goto aS
bn:
	b0 = 0
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(b0)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = int32(uint32(bY) >> 8)
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bY & 255
	dZ = Fn21683(m, ap, 20, 8954156, b+80)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 23806474
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b + 608
	K = Fn21784(m, l0, l1, 8564808, b - -64)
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
	b1 = 8590163
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b1
	Fn21514(m, l0, 8575516, b+48)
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
	d2 = *(*int32)(unsafe.Add(a, uint32(K<<2)+uint32(_consts[59])))
	b1 = d2
	goto bp
bc:
	d5 = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	if d5 <= 0 {
		goto c
	}
	d6 = *(*int32)(unsafe.Add(a, _consts[56]))
	if 0 < d6 {
		goto bd
	}
	goto c
z:
	et = *(*int32)(unsafe.Add(a, _consts[60]))
	m.T0[et].(func(*base.Module, int32))(m, cc)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	ev = *(*int32)(unsafe.Add(a, _consts[60]))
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
	Fn22058(m, l0, b+268)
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
	eG = *(*int32)(unsafe.Add(a, _consts[56]))
	if eG <= 0 {
		goto d
	}
br:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9065370
	eH = *(*int32)(unsafe.Add(a, uint32(ce<<2)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eH
	Fn21526(m, l0, 9006936, b)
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
	eF = *(*int32)(unsafe.Add(a, _consts[56]))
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
	eT = Fn12030(m, ax)
	a = m.M
	goto aw
bs:
	Fn21720(m, l0, ax)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	goto A
	goto A
}
func Fn23468(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		bo = 9357320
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
	as = 23905136
	goto l
H:
	if 3 <= uint32(l2) {
		goto k
	}
	as = 23905124
	goto l
G:
	if 3 <= uint32(l2) {
		goto k
	}
	as = 23905112
	goto l
m:
	m.G0 = l + 144
	dj = 0
	gy = *(*int32)(unsafe.Add(a, uint32(l3)))
	if dj < gy {
		dk = dj
		goto K
	}
	U = Fn25472(m, 12)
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
	dq = Fn28022(m, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = dq
P:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(l)+140)) = bp
	*(*int32)(unsafe.Add(a, uint32(l)+92)) = 40
	*(*int32)(unsafe.Add(a, uint32(l)+88)) = l + 97
	*(*uint16)(unsafe.Add(a, uint32(l)+96)) = uint16(bp)
	dl = *(*int64)(unsafe.Add(a, uint32(V)))
	dr = Fn25464(m, l+88, base.I32_wrap_i64(dl), base.I32_wrap_i64(int64(uint64(dl)>>32)), l3)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	dt = Fn25467(m, l+88, 58, l3)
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
	dv = Fn28022(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = dv
R:
	dw = *(*int32)(unsafe.Add(a, uint32(H)))
	dx = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dy = Fn25464(m, dt, dw, dx, l3)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	dA = *(*int32)(unsafe.Add(a, uint32(l)+88))
	X = Fn26705(m, l+8, dA, -1)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	Fn26561(m, 25705628)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, _consts[61]))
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
	B = Fn25472(m, 56)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	if B != 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	*(*int32)(unsafe.Add(a, _consts[61])) = 0
w:
	m.G0 = I + 16
	dK = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < dK {
		goto U
	}
	dL = *(*int32)(unsafe.Add(a, _consts[61]))
	br = dL
V:
	dM = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = Fn26443(m, dM, X)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	dO = *(*int32)(unsafe.Add(a, _consts[62]))
	Fn27846(m, dO)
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
		bv = 9357320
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
	bn = 9357320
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
	gt = Fn26714(m, X)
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
	Fn25474(m, gw)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	bk = F
	goto m
U:
	gs = *(*int32)(unsafe.Add(a, _consts[62]))
	Fn27846(m, gs)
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
	Fn26436(m, au, 15835, 15836, at, I+12)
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
	*(*int32)(unsafe.Add(a, _consts[61])) = B
	dI = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(dI)+20)) = 16036
	Fn24990(m, 35, 16037)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	goto w
aa:
	*(*int32)(unsafe.Add(a, uint32(B))) = au
	*(*int32)(unsafe.Add(a, uint32(au)+16)) = 15819
	goto ab
y:
	bx = Fn26851(m, C, bw, l3)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	Y = Fn26853(m, bx, 8642859, bx, l3)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 23904536
	*(*int64)(unsafe.Add(a, uint32(b)+300)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+308)) = bl
	dW = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+316)) = uint8(dW)
	aa = 24309316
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
	Fn26857(m, Y, b, b+32, l3)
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
	d2 = Fn28015(m, b, z)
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
	Fn26857(m, Y, b, b+32, l3)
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
	Fn26834(m, Y)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 23904536
	f6 = Fn26714(m, d)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	f8 = Fn26714(m, b9)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	ga = Fn26714(m, ca)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	gc = Fn26714(m, e)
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
	Fn26561(m, 25705628)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	gg = *(*int32)(unsafe.Add(a, _consts[61]))
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	dg = Fn26443(m, gh, X)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	if dg != 0 {
		goto az
	}
	gn = *(*int32)(unsafe.Add(a, _consts[61]))
	Fn23109(m, gn, X, T, l3)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	gq = *(*int32)(unsafe.Add(a, uint32(l3)))
	gr = *(*int32)(unsafe.Add(a, _consts[62]))
	Fn27846(m, gr)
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
	bu = 9357320
aD:
	bw = bu
	goto y
aC:
	bu = bt
	goto aD
ac:
	Fn26834(m, Y)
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
	r = Fn25472(m, 144)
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
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 24309316
	Fn26021(m, r+4, ca, aT, aT, l3)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	aU = 2
	*(*uint16)(unsafe.Add(a, uint32(r)+80)) = uint16(aU)
	*(*int32)(unsafe.Add(a, uint32(r)+76)) = 24309316
	Fn26021(m, r+72, b9, aU, aU, l3)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	switch eg {
	case 0:
		cb = 9357320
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
	s = Fn25472(m, 140)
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
	*(*int32)(unsafe.Add(a, uint32(s))) = 23904972
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 24309316
	Fn26021(m, s+4, e, bi, bi, l3)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	bj = 2
	*(*uint16)(unsafe.Add(a, uint32(s)+80)) = uint16(bj)
	*(*int32)(unsafe.Add(a, uint32(s)+76)) = 24309316
	Fn26021(m, s+72, d, bj, bj, l3)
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
	f3 = Fn23463(m, r)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	Fn24939(m, f3)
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
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 23905036
	g = c + 176
	fr = 8
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(fr)
	*(*int32)(unsafe.Add(a, uint32(g))) = 24309316
	ba = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if ba == 0 {
		goto aM
	}
	aq = Fn26959(m, ba)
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
	fA = Fn28009(m, c1, c0, bb<<1)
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
	fH = Fn28009(m, c8, c7, bd<<1)
	a = m.M
	R = base.B2i32(base.B2i32(fH == 0) != 0)
p:
	if (Q|R)&1 == 0 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 23905054
	q = c + 108
	fK = 8
	*(*uint16)(unsafe.Add(a, uint32(q)+4)) = uint16(fK)
	*(*int32)(unsafe.Add(a, uint32(q))) = 24309316
	bf = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if bf == 0 {
		goto a9
	}
	ar = Fn26959(m, bf)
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
	k = Fn25472(m, 280)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	if k != 0 {
		goto bd
	}
be:
	fU = Fn26714(m, q)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	fW = Fn26714(m, g)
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
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = 23904784
	f = c + 176
	el = 8
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(el)
	*(*int32)(unsafe.Add(a, uint32(f))) = 24309316
	aV = *(*int32)(unsafe.Add(a, uint32(c+172)))
	if aV == 0 {
		goto bf
	}
	ak = Fn26959(m, aV)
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
	eu = Fn28009(m, cj, ci, aW<<1)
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
	eB = Fn28009(m, cq, cp, aY<<1)
	a = m.M
	L = base.B2i32(base.B2i32(eB == 0) != 0)
r:
	if (K|L)&1 != 0 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 23904996
	i = c + 108
	eQ = 8
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(eQ)
	*(*int32)(unsafe.Add(a, uint32(i))) = 24309316
	a3 = *(*int32)(unsafe.Add(a, uint32(c+100)))
	if a3 == 0 {
		goto bC
	}
	am = Fn26959(m, a3)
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
	eZ = Fn28009(m, cF, cE, a4<<1)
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
	e6 = Fn28009(m, cL, cK, a6<<1)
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
	fj = Fn26714(m, i)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	fl = Fn26714(m, f)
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
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 23904804
	o = c + 108
	eC = 8
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(eC)
	*(*int32)(unsafe.Add(a, uint32(o))) = 24309316
	a0 = *(*int32)(unsafe.Add(a, uint32(c+104)))
	if a0 == 0 {
		goto b0
	}
	al = Fn26959(m, a0)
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
	h = Fn25472(m, 280)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	if h != 0 {
		goto b4
	}
b5:
	eM = Fn26714(m, o)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	eO = Fn26714(m, f)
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
	*(*int32)(unsafe.Add(a, uint32(h))) = 23904972
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 24309316
	Fn26021(m, h+4, e, a1, a1, l3)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	a2 = 2
	*(*uint16)(unsafe.Add(a, uint32(h)+80)) = uint16(a2)
	*(*int32)(unsafe.Add(a, uint32(h)+76)) = 24309316
	Fn26021(m, h+72, d, a2, a2, l3)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	eI = 2
	*(*uint16)(unsafe.Add(a, uint32(h)+152)) = uint16(eI)
	*(*int32)(unsafe.Add(a, uint32(h)+148)) = 24309316
	*(*int32)(unsafe.Add(a, uint32(h)+140)) = 16038
	*(*int32)(unsafe.Add(a, uint32(h))) = 23904832
	if K&1 != 0 {
		goto b6
	}
	ct = e
b7:
	cu = 2
	Fn26021(m, h+144, ct, cu, cu, l3)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	eK = 2
	*(*uint16)(unsafe.Add(a, uint32(h)+220)) = uint16(eK)
	*(*int32)(unsafe.Add(a, uint32(h)+216)) = 24309316
	if L&1 != 0 {
		goto b8
	}
	cv = d
b9:
	cw = 2
	Fn26021(m, h+212, cv, cw, cw, l3)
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
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 23905016
	p = c + 36
	e7 = 8
	*(*uint16)(unsafe.Add(a, uint32(p)+4)) = uint16(e7)
	*(*int32)(unsafe.Add(a, uint32(p))) = 24309316
	a7 = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if a7 == 0 {
		goto ca
	}
	ap = Fn26959(m, a7)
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
	j = Fn25472(m, 280)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	if j != 0 {
		goto ce
	}
cf:
	fh = Fn26714(m, p)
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
	*(*int32)(unsafe.Add(a, uint32(j))) = 23904972
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 24309316
	Fn26021(m, j+4, e, a8, a8, l3)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	a9 = 2
	*(*uint16)(unsafe.Add(a, uint32(j)+80)) = uint16(a9)
	*(*int32)(unsafe.Add(a, uint32(j)+76)) = 24309316
	Fn26021(m, j+72, d, a9, a9, l3)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	fd = 2
	*(*uint16)(unsafe.Add(a, uint32(j)+152)) = uint16(fd)
	*(*int32)(unsafe.Add(a, uint32(j)+148)) = 24309316
	*(*int32)(unsafe.Add(a, uint32(j)+140)) = 16039
	*(*int32)(unsafe.Add(a, uint32(j))) = 23904832
	if N&1 != 0 {
		goto cg
	}
	cP = e
ch:
	cQ = 2
	Fn26021(m, j+144, cP, cQ, cQ, l3)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	ff = 2
	*(*uint16)(unsafe.Add(a, uint32(j)+220)) = uint16(ff)
	*(*int32)(unsafe.Add(a, uint32(j)+216)) = 24309316
	if P&1 != 0 {
		goto ci
	}
	cR = d
cj:
	cS = 2
	Fn26021(m, j+212, cR, cS, cS, l3)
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
	fI = Fn26714(m, g)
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
	*(*int32)(unsafe.Add(a, uint32(k))) = 23904972
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 24309316
	Fn26021(m, k+4, e, bg, bg, l3)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	bh = 2
	*(*uint16)(unsafe.Add(a, uint32(k)+80)) = uint16(bh)
	*(*int32)(unsafe.Add(a, uint32(k)+76)) = 24309316
	Fn26021(m, k+72, d, bh, bh, l3)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	fQ = 2
	*(*uint16)(unsafe.Add(a, uint32(k)+152)) = uint16(fQ)
	*(*int32)(unsafe.Add(a, uint32(k)+148)) = 24309316
	*(*int32)(unsafe.Add(a, uint32(k)+140)) = 16040
	*(*int32)(unsafe.Add(a, uint32(k))) = 23904832
	if Q&1 != 0 {
		goto ck
	}
	db = e
cl:
	dc = 2
	Fn26021(m, k+144, db, dc, dc, l3)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	fS = 2
	*(*uint16)(unsafe.Add(a, uint32(k)+220)) = uint16(fS)
	*(*int32)(unsafe.Add(a, uint32(k)+216)) = 24309316
	if R&1 != 0 {
		goto cm
	}
	dd = d
cn:
	de = 2
	Fn26021(m, k+212, dd, de, de, l3)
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
	gm = *(*int32)(unsafe.Add(a, _consts[62]))
	Fn27846(m, gm)
	a = m.M
	F = dg
	goto d
co:
	gj = Fn23463(m, T)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	Fn24939(m, gj)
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
	*(*int32)(unsafe.Add(a, uint32(U))) = 23904516
	return U
}
func Fn24451(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn26061(m, l0+44, cr, 16, 16717, aK, aK, J+12)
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
func Fn26214(m *base.Module, l0 int32, l1 int32) {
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
	bQ = int32(*(*int8)(unsafe.Add(a, uint32(dF)+uint32(_consts[63]))))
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
	ef = int32(*(*uint16)(unsafe.Add(a, uint32(ch<<(uint(ci)%32))+uint32(_consts[64]))))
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
	eM = int32(*(*uint16)(unsafe.Add(a, uint32(ay<<(uint(cs)%32))+uint32(_consts[65]))))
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
	ey = Fn26248(m, cC, c, O, O, O, O, aB+12, base.I32_extend8_s(e), 1)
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
	eL = Fn26248(m, cY, c, Q, Q, Q, Q, aF+12, base.I32_extend8_s(e), 1)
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
	eV = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	*(*uint8)(unsafe.Add(a, uint32(br)+2)) = uint8(eV)
	eW = int32(*(*uint16)(unsafe.Add(a, _consts[67])))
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
	base.MemoryCopy(m, bP, dF*6+24282320, bQ)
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
func Fn26875(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var c, by, b, i, bz, D, bA, bB, bC, bD, bE, bF, bG, o, aB, bH int32
	var p, bI, aC, bJ, E, F, G, aD, aE, aF, H, aG, I, aH, bK, bL int32
	var J, bM, bN, aI, aJ, bO, bP, aK, K, bQ, j, bR, L, bS, bT, bU int32
	var bV, bW, bX, bY, aL, bZ, b0, b1, b2, b3, b4, b5, b6, b7, N, b8 int32
	var q, b9, ca, cb, r, cc, cd, ce, cf, cg, s, ch, aM, ci, O, P int32
	var Q, aN, aO, aP, R, aQ, S, cj, ck, cl, cm, cn, T, aR, co, U int32
	var cp, cq, V, W, X, aS, aT, aU, Y, aV, Z, cr, cs, ct, aW, cu int32
	var k, cv, aa, cw, cx, cy, cz, cA, cB, cC, cD, aX, cE, ab, aY, cF int32
	var cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, aZ, cR, cS, cT, cU int32
	var a0, cV, cW, d, cX, cY, cZ, c0, c1, c2, c3, c4, t, c5, c6, c7 int32
	var ac, ad, ae, a1, a2, a3, af, a4, ag, ah, c8, u, c9, da, db, dc int32
	var dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds int32
	var dt, a5, du, dv, v, dw, dx, ai, a6, dy, aj, ak, al, a7, a8, a9 int32
	var am, ba, an, bb, bc, dz, dA, dB, dC, dD, dE, bd, dF, ao, dG, ap int32
	var dH, dI, dJ, dK, dL, dM, dN, dO, be, dP, aq, bf, dQ, dR, dS, dT int32
	var dU, dV, dW, dX, dY, dZ, d0, d1, bg, d2, d3, d4, d5, d6, d7, d8 int32
	var d9, ar, ea, eb, g, ec, ed, w, ee, bh, ef, as, at, au, bi, bj int32
	var bk, av, bl, aw, bm, eg, eh, x, bn, ei, ej, ek, el, em, l, en int32
	var eo, ep, eq, er, y, bo, es, et, eu, ev, ew, ex, ey, ez, eA, z int32
	var bp, eB, eC, eD, eE, eF, n, eG, eH, eI, eJ, eK, A, bq, eL, eM int32
	var eN, eO, eP, eQ, eR, eS, eT, eU, eV, br, eW, B, h, ax, ay, eX int32
	var e, bs, eY, C, eZ, e0, f, e1, bt, e2, bu, bv, az, e3, e4, e5 int32
	var e6, e7, e8, e9, fa, fb, aA, fc, fd, fe, ff, fg, fh, fi, fj, fk int32
	var fl, fm, fn int32
	var fo, fp, bw, bx, fq, fr int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = bS, b6, cf, cw, cA, cI, dc, dB, dH, dL, dT, ez, eS, eZ
	c = 0
	by = m.G0
	b = by - 896
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = c
	i = 40
	*(*int32)(unsafe.Add(a, uint32(b)+844)) = i
	*(*uint16)(unsafe.Add(a, uint32(b)+848)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+840)) = b + 849
	*(*int32)(unsafe.Add(a, uint32(b)+836)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+788)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+784)) = b + 793
	*(*uint16)(unsafe.Add(a, uint32(b)+792)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+780)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+732)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+728)) = b + 737
	*(*uint16)(unsafe.Add(a, uint32(b)+736)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = b + 681
	*(*uint16)(unsafe.Add(a, uint32(b)+680)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = b + 625
	*(*uint16)(unsafe.Add(a, uint32(b)+624)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = c
	bz = *(*int32)(unsafe.Add(a, uint32(l7)))
	if c < bz {
		aA = c
		goto n
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = 40
	*(*uint16)(unsafe.Add(a, uint32(b)+340)) = uint16(D)
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = b + 341
	if l4 == D {
		goto h
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	if bA == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = l4
	bB = Fn28022(m, l4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bB
	fo = *(*int64)(unsafe.Add(a, uint32(b)+268))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fo
	Fn26494(m, b+276, l5, b+24, b+388)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	Fn25459(m, b+332, b+276)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+284)))
	if bE != 0 {
		goto A
	}
B:
	o = b + 260
	aB = 8472840
	*(*int32)(unsafe.Add(a, uint32(o))) = aB
	bH = Fn28022(m, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = bH
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if p != bI {
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if p != 0 {
		goto C
	}
D:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = aH
	*(*uint8)(unsafe.Add(a, uint32(aC))) = uint8(aH)
h:
	if l5 == 0 {
		goto E
	}
	J = l5
F:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = J
	bM = Fn28022(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bM
	fp = *(*int64)(unsafe.Add(a, uint32(b)+252))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fp
	Fn26510(m, b+276, b+16, b+388)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	aI = 0
	aJ = 112
	base.MemoryFill(m, b+504, aI, aJ)
	base.MemoryFill(m, b+392, aI, aJ)
	Fn25462(m, b+672, b+276, b+388)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	Fn25462(m, b+728, b+276, b+388)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+388))
	if aK <= 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = aK
	az = 0
G:
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+284)))
	if e3 != 0 {
		goto H
	}
I:
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+340)))
	if e6 != 0 {
		goto J
	}
K:
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+624)))
	if e9 == 0 {
		aA = az
		goto n
	}
	fa = *(*int32)(unsafe.Add(a, uint32(b)+616))
	Fn25474(m, fa)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	aA = az
n:
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+680)))
	if fc != 0 {
		goto L
	}
M:
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(b)+736)))
	if ff != 0 {
		goto N
	}
O:
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+792)))
	if fi != 0 {
		goto P
	}
Q:
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+848)))
	if fl != 0 {
		goto R
	}
p:
	m.G0 = b + 896
	return aA
a:
	return 0
A:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+276))
	Fn25474(m, bF)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto B
C:
	bJ = *(*int32)(unsafe.Add(a, uint32(o)))
	E = 0
	if p == E {
		I = E
		goto q
	}
	F = aC
	G = bJ
	aD = p
S:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if aE == aF {
		goto T
	}
	I = aE - aF
q:
	if I != 0 {
		goto h
	}
	goto D
T:
	H = 1
	aG = aD - H
	if aG != 0 {
		F = F + H
		G = G + H
		aD = aG
		goto S
	}
	I = E
	goto q
E:
	bK = Fn25585(m)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	J = bK
	goto F
o:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = K
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+672))
	j = Fn26850(m, K, l2, bQ, K, b+388)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+388))
	if 0 < L {
		goto U
	}
	if L != 0 {
		goto d
	}
	bS = Fn26859(m, j, l3, b+504, b+388)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b)+388))
	if bU != 0 {
		goto d
	}
	bV = Fn26861(m, b+504, 8472840, b+168, b+388)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(b)+388))
	if 0 < bX {
		goto d
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bY == 0 {
		goto d
	}
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = aL
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+840))
	*(*uint8)(unsafe.Add(a, uint32(bZ))) = uint8(aL)
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn25471(m, b+840, bV, b0, b+388)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	Fn25462(m, b+784, b+672, b+388)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if b3 != 0 {
		goto d
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+840))
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+892))
	b6 = Fn25464(m, b+332, b4, b5, b+388)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = 0
	if j != 0 {
		goto V
	}
W:
	s = *(*int32)(unsafe.Add(a, uint32(b)+780))
	ch = *(*int32)(unsafe.Add(a, uint32(b)+724))
	if s == ch {
		goto X
	}
Y:
	Fn25462(m, b+672, b+728, b+388)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
Z:
	Fn26834(m, j)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(b)+892))
	if cm != 0 {
		goto i
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b)+780))
	if cn == 0 {
		goto i
	}
	T = b + 232
	aR = 8454427
	*(*int32)(unsafe.Add(a, uint32(T))) = aR
	co = Fn28022(m, aR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = co
	bw = *(*int64)(unsafe.Add(a, uint32(T)))
	bx = int64(uint64(bw) >> 32)
	U = base.I32_wrap_i64(bx)
	cp = *(*int32)(unsafe.Add(a, uint32(b)+780))
	if U == cp {
		goto aa
	}
ab:
	cr = *(*int32)(unsafe.Add(a, uint32(l7)))
	if cr <= 0 {
		goto o
	}
i:
	Fn25462(m, b+672, b+276, b+388)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	Fn25462(m, b+728, b+276, b+388)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
ac:
	aW = 0
	cu = *(*int32)(unsafe.Add(a, uint32(b)+672))
	k = Fn26850(m, aW, l2, cu, aW, b+388)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+388))
	if 0 < aa {
		goto ad
	}
	if aa != 0 {
		goto b
	}
	cw = Fn26859(m, k, l3, b+504, b+388)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(b)+388))
	if cy != 0 {
		goto b
	}
	cz = *(*int32)(unsafe.Add(a, uint32(b)+332))
	cA = Fn26859(m, b+504, cz, b+392, b+388)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(b)+388))
	if cC != 0 {
		goto b
	}
	cD = *(*int32)(unsafe.Add(a, uint32(b)+724))
	if cD == 0 {
		goto ae
	}
	Fn25462(m, b+616, b+672, b+388)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
af:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+836))
	cM = *(*int32)(unsafe.Add(a, uint32(b)+668))
	if cL <= cM {
		goto b
	}
	cN = Fn26861(m, b+504, 8472840, b+168, b+388)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	cP = *(*int32)(unsafe.Add(a, uint32(b)+388))
	if 0 < cP {
		goto b
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if cQ == 0 {
		goto b
	}
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = aZ
	cR = *(*int32)(unsafe.Add(a, uint32(b)+840))
	*(*uint8)(unsafe.Add(a, uint32(cR))) = uint8(aZ)
	cS = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn25471(m, b+840, cN, cS, b+388)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	Fn25462(m, b+784, b+616, b+388)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
b:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = a0
	if k == a0 {
		goto e
	}
	cV = Fn28015(m, l3, 8526276)
	a = m.M
	if cV != 0 {
		goto e
	}
	cW = *(*int32)(unsafe.Add(a, uint32(k)+12))
	d = *(*int32)(unsafe.Add(a, uint32(cW)))
	if d == 0 {
		goto e
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if cX == 0 {
		goto e
	}
	cY = Fn28015(m, d, 8454427)
	a = m.M
	if cY == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d
	cZ = Fn28022(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cZ
	fq = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fq
	Fn26496(m, b+168, b+8, b+388)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+724))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+672))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c2
	fr = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = fr
	Fn26496(m, b+104, b, b+388)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+388))
	if 0 < c4 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+220))
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if t == c5 {
		goto ag
	}
ah:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+780)) = ah
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+728))
	*(*uint8)(unsafe.Add(a, uint32(c8))) = uint8(ah)
	u = b + 88
	*(*int32)(unsafe.Add(a, uint32(u))) = d
	if d == ah {
		goto ai
	}
	c9 = Fn28022(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = c9
aj:
	da = *(*int32)(unsafe.Add(a, uint32(u)))
	db = *(*int32)(unsafe.Add(a, uint32(b)+92))
	dc = Fn25464(m, b+728, da, db, b+388)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(b)+112)))
	if de != 0 {
		goto ak
	}
al:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+176)))
	if dh != 0 {
		goto am
	}
an:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = 0
ao:
	dr = *(*int32)(unsafe.Add(a, uint32(b)+728))
	Fn26876(m, dr, k, b+504, b+672)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	Fn26834(m, k)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+668))
	if a5 != 0 {
		g = a5
		goto f
	}
	du = *(*int32)(unsafe.Add(a, uint32(b)+780))
	if du != 0 {
		goto ap
	}
aq:
	v = *(*int32)(unsafe.Add(a, uint32(b)+384))
	dw = *(*int32)(unsafe.Add(a, uint32(b)+892))
	if v != dw {
		goto ar
	}
	ai = 0
	if v == ai {
		g = ai
		goto f
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+332))
	dy = *(*int32)(unsafe.Add(a, uint32(b)+840))
	aj = 0
	if v == aj {
		an = aj
		goto r
	}
	ak = a6
	al = dy
	a7 = v
as:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if a8 == a9 {
		goto at
	}
	an = a8 - a9
r:
	if an == 0 {
		g = ai
		goto f
	}
	bb = a6
au:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = bc
	*(*uint8)(unsafe.Add(a, uint32(bb))) = uint8(bc)
	dz = *(*int32)(unsafe.Add(a, uint32(b)+840))
	dA = *(*int32)(unsafe.Add(a, uint32(b)+892))
	dB = Fn25464(m, b+332, dz, dA, b+388)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	Fn25462(m, b+672, b+276, b+388)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	Fn25462(m, b+728, b+276, b+388)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
av:
	bd = 0
	dF = *(*int32)(unsafe.Add(a, uint32(b)+672))
	ao = Fn26850(m, bd, l2, dF, bd, b+388)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+388))
	if 0 < ap {
		goto aw
	}
	if ap != 0 {
		goto c
	}
	dH = Fn26859(m, ao, l3, b+504, b+388)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+388))
	if dJ != 0 {
		goto c
	}
	dK = *(*int32)(unsafe.Add(a, uint32(b)+332))
	dL = Fn26859(m, b+504, dK, b+392, b+388)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	dN = *(*int32)(unsafe.Add(a, uint32(b)+388))
	if dN != 0 {
		goto c
	}
	dO = *(*int32)(unsafe.Add(a, uint32(b)+724))
	if dO == 0 {
		goto ax
	}
	Fn25462(m, b+616, b+672, b+388)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
ay:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+836))
	dX = *(*int32)(unsafe.Add(a, uint32(b)+668))
	if dW <= dX {
		goto c
	}
	dY = Fn26861(m, b+504, 8472840, b+168, b+388)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+388))
	if 0 < d0 {
		goto c
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if d1 == 0 {
		goto c
	}
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = bg
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+840))
	*(*uint8)(unsafe.Add(a, uint32(d2))) = uint8(bg)
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn25471(m, b+840, dY, d3, b+388)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	Fn25462(m, b+784, b+616, b+388)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = 0
	Fn25462(m, b+728, b+672, b+388)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+728))
	Fn26876(m, d7, ao, b+504, b+672)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	Fn26834(m, ao)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = 0
	ar = *(*int32)(unsafe.Add(a, uint32(b)+668))
	if ar != 0 {
		g = ar
		goto f
	}
	ea = *(*int32)(unsafe.Add(a, uint32(b)+780))
	if ea == 0 {
		g = ar
		goto f
	}
	eb = *(*int32)(unsafe.Add(a, uint32(l7)))
	if eb <= 0 {
		goto av
	}
j:
	Fn26834(m, b+504)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	Fn26834(m, b+392)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	br = 0
	eW = *(*int32)(unsafe.Add(a, uint32(l7)))
	if eW <= br {
		goto az
	}
	e0 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(e0)
	f = br
s:
	if l7 == 0 {
		goto k
	}
	if f < 0 {
		goto k
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < e1 {
		goto k
	}
	if f < l1 {
		goto aA
	}
	if l1 == f {
		goto aB
	}
	bu = 15
aC:
	bv = bu
aD:
	*(*int32)(unsafe.Add(a, uint32(l7))) = bv
k:
	az = f
	goto G
U:
	*(*int32)(unsafe.Add(a, uint32(l7))) = L
	goto d
V:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+780)) = N
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+728))
	*(*uint8)(unsafe.Add(a, uint32(b8))) = uint8(N)
	q = b + 244
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+388))
	if b9 <= N {
		goto aE
	}
	r = 0
aF:
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r == 0 {
		goto aG
	}
	cc = Fn28022(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = cc
aH:
	cd = *(*int32)(unsafe.Add(a, uint32(q)))
	ce = *(*int32)(unsafe.Add(a, uint32(b)+248))
	cf = Fn25464(m, b+728, cd, ce, b+388)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto W
aE:
	ca = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	r = cb
	goto aF
aG:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 0
	goto aH
t:
	Fn26876(m, aM, j, b+504, b+672)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto Z
X:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+728))
	if s == 0 {
		goto t
	}
	ci = *(*int32)(unsafe.Add(a, uint32(b)+672))
	O = 0
	if s == O {
		S = O
		goto u
	}
	P = aM
	Q = ci
	aN = s
aI:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if aO == aP {
		goto aJ
	}
	S = aO - aP
u:
	if S == 0 {
		goto t
	}
	goto Y
aJ:
	R = 1
	aQ = aN - R
	if aQ != 0 {
		P = P + R
		Q = Q + R
		aN = aQ
		goto aI
	}
	S = O
	goto u
aa:
	if bx == 0 {
		goto i
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)+728))
	V = 0
	if U == V {
		Z = V
		goto v
	}
	W = cq
	X = base.I32_wrap_i64(bw)
	aS = U
aK:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if aT == aU {
		goto aL
	}
	Z = aT - aU
v:
	if Z == 0 {
		goto i
	}
	goto ab
aL:
	Y = 1
	aV = aS - Y
	if aV != 0 {
		W = W + Y
		X = X + Y
		aS = aV
		goto aK
	}
	Z = V
	goto v
f:
	ec = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < ec {
		goto j
	}
	if g == 0 {
		goto aM
	}
	if l6 == 0 {
		goto g
	}
	ed = *(*int32)(unsafe.Add(a, uint32(b)+836))
	if g < ed {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+384))
	ee = *(*int32)(unsafe.Add(a, uint32(b)+892))
	if w != ee {
		goto g
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if w != 0 {
		goto aN
	}
aO:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = bm
	*(*uint8)(unsafe.Add(a, uint32(bh))) = uint8(bm)
g:
	Fn25462(m, b+728, b+616, b+388)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	eh = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if eh != 0 {
		goto aP
	}
	if l6 != 0 {
		goto j
	}
	z = b + 48
	bp = 9137954
	*(*int32)(unsafe.Add(a, uint32(z))) = bp
	eB = Fn28022(m, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(z)))
	eD = *(*int32)(unsafe.Add(a, uint32(z)+4))
	eE = Fn25464(m, b+728, eC, eD, b+388)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	n = b + 40
	*(*int32)(unsafe.Add(a, uint32(n))) = l4
	if l4 == 0 {
		goto aQ
	}
	eG = Fn28022(m, l4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = eG
aR:
	eH = *(*int32)(unsafe.Add(a, uint32(n)))
	eI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eJ = Fn25464(m, eE, eH, eI, b+388)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	A = b + 32
	bq = 9156951
	*(*int32)(unsafe.Add(a, uint32(A))) = bq
	eL = Fn28022(m, bq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(A)))
	eN = *(*int32)(unsafe.Add(a, uint32(A)+4))
	eO = Fn25464(m, eJ, eM, eN, b+388)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+840))
	eR = *(*int32)(unsafe.Add(a, uint32(b)+892))
	eS = Fn25464(m, eO, eQ, eR, b+388)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	goto j
ad:
	*(*int32)(unsafe.Add(a, uint32(l7))) = aa
	goto b
ae:
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = aX
	cE = *(*int32)(unsafe.Add(a, uint32(b)+616))
	*(*uint8)(unsafe.Add(a, uint32(cE))) = uint8(aX)
	ab = b + 224
	aY = 8454427
	*(*int32)(unsafe.Add(a, uint32(ab))) = aY
	cF = Fn28022(m, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(ab)))
	cH = *(*int32)(unsafe.Add(a, uint32(b)+228))
	cI = Fn25464(m, b+616, cG, cH, b+388)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto af
e:
	Fn25462(m, b+728, b+672, b+388)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto ao
l:
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+112)))
	if dk != 0 {
		goto aS
	}
aT:
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+176)))
	if dn != 0 {
		goto aU
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = 0
	goto e
ag:
	if t == 0 {
		goto l
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ac = 0
	if t == ac {
		ag = ac
		goto w
	}
	ad = c6
	ae = c7
	a1 = t
aW:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if a2 == a3 {
		goto aX
	}
	ag = a2 - a3
w:
	if ag == 0 {
		goto l
	}
	goto ah
aX:
	af = 1
	a4 = a1 - af
	if a4 != 0 {
		ad = ad + af
		ae = ae + af
		a1 = a4
		goto aW
	}
	ag = ac
	goto w
ai:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 0
	goto aj
ak:
	df = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn25474(m, df)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	goto al
am:
	di = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn25474(m, di)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	goto an
aS:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn25474(m, dl)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	goto aT
aU:
	do = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn25474(m, do)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto aV
ap:
	dv = *(*int32)(unsafe.Add(a, uint32(l7)))
	if dv <= 0 {
		goto ac
	}
	goto aq
ar:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+332))
	bb = dx
	goto au
at:
	am = 1
	ba = a7 - am
	if ba != 0 {
		ak = ak + am
		al = al + am
		a7 = ba
		goto as
	}
	an = aj
	goto r
aw:
	*(*int32)(unsafe.Add(a, uint32(l7))) = ap
	goto c
ax:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = be
	dP = *(*int32)(unsafe.Add(a, uint32(b)+616))
	*(*uint8)(unsafe.Add(a, uint32(dP))) = uint8(be)
	aq = b + 80
	bf = 8454427
	*(*int32)(unsafe.Add(a, uint32(aq))) = bf
	dQ = Fn28022(m, bf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(aq)))
	dS = *(*int32)(unsafe.Add(a, uint32(b)+84))
	dT = Fn25464(m, b+616, dR, dS, b+388)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	goto ay
aM:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 2
	goto g
aN:
	ef = *(*int32)(unsafe.Add(a, uint32(b)+840))
	as = 0
	if w == as {
		aw = as
		goto x
	}
	at = bh
	au = ef
	bi = w
aY:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if bj == bk {
		goto aZ
	}
	aw = bj - bk
x:
	if aw != 0 {
		goto g
	}
	goto aO
aZ:
	av = 1
	bl = bi - av
	if bl != 0 {
		at = at + av
		au = au + av
		bi = bl
		goto aY
	}
	aw = as
	goto x
aP:
	x = b + 72
	bn = 9137954
	*(*int32)(unsafe.Add(a, uint32(x))) = bn
	ei = Fn28022(m, bn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(x)))
	ek = *(*int32)(unsafe.Add(a, uint32(x)+4))
	el = Fn25464(m, b+728, ej, ek, b+388)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	l = b - -64
	*(*int32)(unsafe.Add(a, uint32(l))) = l4
	if l4 == 0 {
		goto a0
	}
	en = Fn28022(m, l4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = en
a1:
	eo = *(*int32)(unsafe.Add(a, uint32(l)))
	ep = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eq = Fn25464(m, el, eo, ep, b+388)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	y = b + 56
	bo = 9156951
	*(*int32)(unsafe.Add(a, uint32(y))) = bo
	es = Fn28022(m, bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = es
	et = *(*int32)(unsafe.Add(a, uint32(y)))
	eu = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ev = Fn25464(m, eq, et, eu, b+388)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	ex = *(*int32)(unsafe.Add(a, uint32(b)+332))
	ey = *(*int32)(unsafe.Add(a, uint32(b)+384))
	ez = Fn25464(m, ev, ex, ey, b+388)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	goto j
a0:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 0
	goto a1
aQ:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 0
	goto aR
az:
	B = *(*int32)(unsafe.Add(a, uint32(b)+780))
	if B < l1 {
		goto a2
	}
	h = l1
a3:
	if 0 < h {
		goto a4
	}
a5:
	if B != 0 {
		f = B
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = 2
	f = 0
	goto s
a2:
	h = B
	goto a3
a4:
	ax = b + 728
	ay = b + 388
	eX = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 0 < eX {
		goto y
	}
	if 0 <= h {
		goto a6
	}
a7:
	*(*int32)(unsafe.Add(a, uint32(ay))) = 1
y:
	goto a5
z:
	e = *(*int32)(unsafe.Add(a, uint32(ax)+52))
	bs = *(*int32)(unsafe.Add(a, uint32(ax)))
	if bs == l0 {
		C = e
		goto m
	}
	if e <= 0 {
		C = e
		goto m
	}
	if h < e {
		C = e
		goto m
	}
	if e != 0 {
		goto a8
	}
a9:
	eY = *(*int32)(unsafe.Add(a, uint32(ax)+52))
	C = eY
m:
	eZ = Fn26974(m, l0, h, C, ay)
	a = m.M
	goto y
a6:
	if l0 != 0 {
		goto z
	}
	if h == 0 {
		goto z
	}
	goto a7
a8:
	base.MemoryCopy(m, l0, bs, e)
	goto a9
aA:
	bt = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+f))) = uint8(bt)
	e2 = *(*int32)(unsafe.Add(a, uint32(l7)))
	if e2 == -124 {
		bv = bt
		goto aD
	}
	goto k
aB:
	bu = -124
	goto aC
H:
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+276))
	Fn25474(m, e4)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	goto I
J:
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+332))
	Fn25474(m, e7)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	goto K
L:
	fd = *(*int32)(unsafe.Add(a, uint32(b)+672))
	Fn25474(m, fd)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	goto M
N:
	fg = *(*int32)(unsafe.Add(a, uint32(b)+728))
	Fn25474(m, fg)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	goto O
P:
	fj = *(*int32)(unsafe.Add(a, uint32(b)+784))
	Fn25474(m, fj)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	goto Q
R:
	fm = *(*int32)(unsafe.Add(a, uint32(b)+840))
	Fn25474(m, fm)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	goto p
	goto p
}
func Fn27423(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aq, aV, Y, Z, aa, ab, ac, ad, ae, c, b, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, aL, aM, aN, aO, aP, aQ, aR, a5, a6, a7, a8, a9 int32
	var ba, bb, bc, bd, be, bf, bg, bh, bi int32
	var R, bj, bk, bl, bm, bn, bo, bp, bI, bJ, bK, bL, bM, bN, bO, bP int64
	var bQ, bR, bS, S, d, e, f, ar, aS, bq, bT, C, D, g, h, i int64
	var aT, af, q, bU, bV, br, E, r, bW, bX, bs, F, s, bY, bZ, bt int64
	var G, t, b0, b1, bu, u, H, b2, b3, bv, v, I, b4, b5, bw, w int64
	var J, b6, b7, bx, x, K, b8, b9, by, y, L, ca, cb, bz, z, N int64
	var cc, cd, bA, A, O, ce, cf, bB, B, P, cg, ch, bC, Q, T, ci int64
	var cj, bD, V, X, ck, cl, bE, ag, ah, cm, cn, bF, bG, co, bH, as int64
	var j, k, l, at, n, o, p, U, au, W, av, ai, aw, ax, aj, ay int64
	var az, ak, aA, aB, al, aC, aD, am, aE, aF, an, ao, aG, aU, ap, cp int64
	var aH, cq, aI, cr, aJ, cs, aK, ct, cu, cv, cw, cx, cy, cz, cA, cB int64
	var cC, cD, cE, cF, cG, cH, cI int64
	aq = 0
	for {
		R = *(*int64)(unsafe.Add(a, uint32(l1+aq)))
		bj = 56
		bk = 65280
		bl = 40
		bm = 16711680
		bn = 24
		bo = 4278190080
		bp = 8
		*(*int64)(unsafe.Add(a, uint32(l2+aq))) = R<<(uint(bj)%64) | R&bk<<(uint(bl)%64) | (R&bm<<(uint(bn)%64) | R&bo<<(uint(bp)%64)) | (int64(uint64(R)>>(uint(bp)%64))&bo | int64(uint64(R)>>(uint(bn)%64))&bm | (int64(uint64(R)>>(uint(bl)%64))&bk | int64(uint64(R)>>(uint(bj)%64))))
		aV = aq + 8
		if aV != 128 {
			aq = aV
			continue
		}
		break
		break
	}
	bI = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(l3)+56)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(l3)+48)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l3)+32)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(l3)+24)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = bP
	Y = l3 + 40
	Z = l3 + 48
	aa = l3 + 32
	ab = l3 + 56
	ac = l3 + 24
	ad = l3 + 8
	ae = l3 + 16
	c = -512
	for {
		bQ = *(*int64)(unsafe.Add(a, uint32(ab)))
		bR = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[68])))
		b = l2 + c
		aW = b + 512
		bS = *(*int64)(unsafe.Add(a, uint32(aW)))
		S = *(*int64)(unsafe.Add(a, uint32(aa)))
		d = 50
		e = 46
		f = 23
		ar = *(*int64)(unsafe.Add(a, uint32(Y)))
		aS = *(*int64)(unsafe.Add(a, uint32(Z)))
		bq = bQ + (bR + (bS + (base.I64_rotl(S, d) ^ base.I64_rotl(S, e) ^ base.I64_rotl(S, f))) + (S&(ar^aS) ^ aS))
		bT = *(*int64)(unsafe.Add(a, uint32(ac)))
		C = bq + bT
		*(*int64)(unsafe.Add(a, uint32(ac))) = C
		D = *(*int64)(unsafe.Add(a, uint32(l3)))
		g = 36
		h = 30
		i = 25
		aT = *(*int64)(unsafe.Add(a, uint32(ae)))
		af = *(*int64)(unsafe.Add(a, uint32(ad)))
		q = base.I64_rotl(D, g) ^ base.I64_rotl(D, h) ^ base.I64_rotl(D, i) + bq + ((aT|af)&D | aT&af)
		*(*int64)(unsafe.Add(a, uint32(ab))) = q
		bU = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[69])))
		aX = b + 520
		bV = *(*int64)(unsafe.Add(a, uint32(aX)))
		br = bU + (bV + (aS + (ar ^ C&(ar^S)) + (base.I64_rotl(C, d) ^ base.I64_rotl(C, e) ^ base.I64_rotl(C, f))))
		E = aT + br
		*(*int64)(unsafe.Add(a, uint32(ae))) = E
		r = q&(D|af) | D&af + br + (base.I64_rotl(q, g) ^ base.I64_rotl(q, h) ^ base.I64_rotl(q, i))
		*(*int64)(unsafe.Add(a, uint32(Z))) = r
		bW = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[70])))
		aY = b + 528
		bX = *(*int64)(unsafe.Add(a, uint32(aY)))
		bs = bW + (ar + bX) + (S ^ E&(C^S)) + (base.I64_rotl(E, d) ^ base.I64_rotl(E, e) ^ base.I64_rotl(E, f))
		F = af + bs
		*(*int64)(unsafe.Add(a, uint32(ad))) = F
		s = r&(D|q) | D&q + (base.I64_rotl(r, g) ^ base.I64_rotl(r, h) ^ base.I64_rotl(r, i)) + bs
		*(*int64)(unsafe.Add(a, uint32(Y))) = s
		bY = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[71])))
		aZ = b + 536
		bZ = *(*int64)(unsafe.Add(a, uint32(aZ)))
		bt = bY + (S + bZ) + (F&(C^E) ^ C) + (base.I64_rotl(F, d) ^ base.I64_rotl(F, e) ^ base.I64_rotl(F, f))
		G = D + bt
		*(*int64)(unsafe.Add(a, uint32(l3))) = G
		t = s&(q|r) | q&r + (base.I64_rotl(s, g) ^ base.I64_rotl(s, h) ^ base.I64_rotl(s, i)) + bt
		*(*int64)(unsafe.Add(a, uint32(aa))) = t
		b0 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[72])))
		a0 = b + 544
		b1 = *(*int64)(unsafe.Add(a, uint32(a0)))
		bu = b0 + (b1 + C) + (G&(E^F) ^ E) + (base.I64_rotl(G, d) ^ base.I64_rotl(G, e) ^ base.I64_rotl(G, f))
		u = bu + (t&(s|r) | s&r + (base.I64_rotl(t, g) ^ base.I64_rotl(t, h) ^ base.I64_rotl(t, i)))
		*(*int64)(unsafe.Add(a, uint32(ac))) = u
		H = q + bu
		*(*int64)(unsafe.Add(a, uint32(ab))) = H
		b2 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[73])))
		a1 = b + 552
		b3 = *(*int64)(unsafe.Add(a, uint32(a1)))
		bv = b2 + (b3 + E) + (H&(F^G) ^ F) + (base.I64_rotl(H, d) ^ base.I64_rotl(H, e) ^ base.I64_rotl(H, f))
		v = bv + (u&(t|s) | t&s + (base.I64_rotl(u, g) ^ base.I64_rotl(u, h) ^ base.I64_rotl(u, i)))
		*(*int64)(unsafe.Add(a, uint32(ae))) = v
		I = bv + r
		*(*int64)(unsafe.Add(a, uint32(Z))) = I
		b4 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[74])))
		a2 = b + 560
		b5 = *(*int64)(unsafe.Add(a, uint32(a2)))
		bw = b4 + (b5 + F) + (I&(G^H) ^ G) + (base.I64_rotl(I, d) ^ base.I64_rotl(I, e) ^ base.I64_rotl(I, f))
		w = bw + (v&(t|u) | t&u + (base.I64_rotl(v, g) ^ base.I64_rotl(v, h) ^ base.I64_rotl(v, i)))
		*(*int64)(unsafe.Add(a, uint32(ad))) = w
		J = s + bw
		*(*int64)(unsafe.Add(a, uint32(Y))) = J
		b6 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[75])))
		a3 = b + 568
		b7 = *(*int64)(unsafe.Add(a, uint32(a3)))
		bx = b6 + (b7 + G) + (J&(I^H) ^ H) + (base.I64_rotl(J, d) ^ base.I64_rotl(J, e) ^ base.I64_rotl(J, f))
		x = bx + (w&(v|u) | v&u + (base.I64_rotl(w, g) ^ base.I64_rotl(w, h) ^ base.I64_rotl(w, i)))
		*(*int64)(unsafe.Add(a, uint32(l3))) = x
		K = t + bx
		*(*int64)(unsafe.Add(a, uint32(aa))) = K
		b8 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[76])))
		a4 = b + 576
		b9 = *(*int64)(unsafe.Add(a, uint32(a4)))
		by = b8 + (b9 + H) + (K&(I^J) ^ I) + (base.I64_rotl(K, d) ^ base.I64_rotl(K, e) ^ base.I64_rotl(K, f))
		y = by + (x&(v|w) | v&w + (base.I64_rotl(x, g) ^ base.I64_rotl(x, h) ^ base.I64_rotl(x, i)))
		*(*int64)(unsafe.Add(a, uint32(ab))) = y
		L = u + by
		*(*int64)(unsafe.Add(a, uint32(ac))) = L
		ca = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[77])))
		aL = b + 584
		cb = *(*int64)(unsafe.Add(a, uint32(aL)))
		bz = ca + (cb + I) + (L&(J^K) ^ J) + (base.I64_rotl(L, d) ^ base.I64_rotl(L, e) ^ base.I64_rotl(L, f))
		z = bz + (y&(x|w) | x&w + (base.I64_rotl(y, g) ^ base.I64_rotl(y, h) ^ base.I64_rotl(y, i)))
		*(*int64)(unsafe.Add(a, uint32(Z))) = z
		N = v + bz
		*(*int64)(unsafe.Add(a, uint32(ae))) = N
		cc = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[78])))
		aM = b + 592
		cd = *(*int64)(unsafe.Add(a, uint32(aM)))
		bA = cc + (J + cd) + (N&(K^L) ^ K) + (base.I64_rotl(N, d) ^ base.I64_rotl(N, e) ^ base.I64_rotl(N, f))
		A = bA + (z&(y|x) | y&x + (base.I64_rotl(z, g) ^ base.I64_rotl(z, h) ^ base.I64_rotl(z, i)))
		*(*int64)(unsafe.Add(a, uint32(Y))) = A
		O = bA + w
		*(*int64)(unsafe.Add(a, uint32(ad))) = O
		ce = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[79])))
		aN = b + 600
		cf = *(*int64)(unsafe.Add(a, uint32(aN)))
		bB = ce + cf + K + (O&(N^L) ^ L) + (base.I64_rotl(O, d) ^ base.I64_rotl(O, e) ^ base.I64_rotl(O, f))
		B = bB + (A&(y|z) | y&z + (base.I64_rotl(A, g) ^ base.I64_rotl(A, h) ^ base.I64_rotl(A, i)))
		*(*int64)(unsafe.Add(a, uint32(aa))) = B
		P = x + bB
		*(*int64)(unsafe.Add(a, uint32(l3))) = P
		cg = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[80])))
		aO = b + 608
		ch = *(*int64)(unsafe.Add(a, uint32(aO)))
		bC = cg + ch + L + (P&(N^O) ^ N) + (base.I64_rotl(P, d) ^ base.I64_rotl(P, e) ^ base.I64_rotl(P, f))
		Q = bC + (B&(A|z) | A&z + (base.I64_rotl(B, g) ^ base.I64_rotl(B, h) ^ base.I64_rotl(B, i)))
		*(*int64)(unsafe.Add(a, uint32(ac))) = Q
		T = y + bC
		*(*int64)(unsafe.Add(a, uint32(ab))) = T
		ci = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[81])))
		aP = b + 616
		cj = *(*int64)(unsafe.Add(a, uint32(aP)))
		bD = ci + cj + N + (T&(P^O) ^ O) + (base.I64_rotl(T, d) ^ base.I64_rotl(T, e) ^ base.I64_rotl(T, f))
		V = bD + (Q&(A|B) | A&B + (base.I64_rotl(Q, g) ^ base.I64_rotl(Q, h) ^ base.I64_rotl(Q, i)))
		*(*int64)(unsafe.Add(a, uint32(ae))) = V
		X = z + bD
		*(*int64)(unsafe.Add(a, uint32(Z))) = X
		ck = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[82])))
		aQ = b + 624
		cl = *(*int64)(unsafe.Add(a, uint32(aQ)))
		bE = ck + cl + O + (X&(T^P) ^ P) + (base.I64_rotl(X, d) ^ base.I64_rotl(X, e) ^ base.I64_rotl(X, f))
		ag = bE + (V&(B|Q) | B&Q + (base.I64_rotl(V, g) ^ base.I64_rotl(V, h) ^ base.I64_rotl(V, i)))
		*(*int64)(unsafe.Add(a, uint32(ad))) = ag
		ah = A + bE
		*(*int64)(unsafe.Add(a, uint32(Y))) = ah
		cm = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[83])))
		aR = b + 632
		cn = *(*int64)(unsafe.Add(a, uint32(aR)))
		bF = cm + cn + P + (ah&(T^X) ^ T) + (base.I64_rotl(ah, d) ^ base.I64_rotl(ah, e) ^ base.I64_rotl(ah, f))
		bG = bF + (ag&(V|Q) | V&Q + (base.I64_rotl(ag, g) ^ base.I64_rotl(ag, h) ^ base.I64_rotl(ag, i)))
		*(*int64)(unsafe.Add(a, uint32(l3))) = bG
		*(*int64)(unsafe.Add(a, uint32(aa))) = bF + B
		if c != 0 {
			co = *(*int64)(unsafe.Add(a, uint32(aW)))
			bH = *(*int64)(unsafe.Add(a, uint32(aL)))
			as = *(*int64)(unsafe.Add(a, uint32(aQ)))
			j = 45
			k = 3
			l = 6
			at = *(*int64)(unsafe.Add(a, uint32(aX)))
			n = 63
			o = 56
			p = 7
			U = co + (bH + (base.I64_rotl(as, j) ^ base.I64_rotl(as, k) ^ int64(uint64(as)>>(uint(l)%64)))) + (base.I64_rotl(at, n) ^ base.I64_rotl(at, o) ^ int64(uint64(at)>>(uint(p)%64)))
			*(*int64)(unsafe.Add(a, uint32(b+640))) = U
			au = *(*int64)(unsafe.Add(a, uint32(aM)))
			W = *(*int64)(unsafe.Add(a, uint32(aR)))
			av = *(*int64)(unsafe.Add(a, uint32(aY)))
			ai = at + au + (base.I64_rotl(W, j) ^ base.I64_rotl(W, k) ^ int64(uint64(W)>>(uint(l)%64))) + (base.I64_rotl(av, n) ^ base.I64_rotl(av, o) ^ int64(uint64(av)>>(uint(p)%64)))
			*(*int64)(unsafe.Add(a, uint32(b+648))) = ai
			aw = *(*int64)(unsafe.Add(a, uint32(aN)))
			ax = *(*int64)(unsafe.Add(a, uint32(aZ)))
			aj = av + (aw + (base.I64_rotl(U, j) ^ base.I64_rotl(U, k) ^ int64(uint64(U)>>(uint(l)%64)))) + (base.I64_rotl(ax, n) ^ base.I64_rotl(ax, o) ^ int64(uint64(ax)>>(uint(p)%64)))
			*(*int64)(unsafe.Add(a, uint32(b+656))) = aj
			ay = *(*int64)(unsafe.Add(a, uint32(aO)))
			az = *(*int64)(unsafe.Add(a, uint32(a0)))
			ak = ax + (ay + (base.I64_rotl(ai, j) ^ base.I64_rotl(ai, k) ^ int64(uint64(ai)>>(uint(l)%64)))) + (base.I64_rotl(az, n) ^ base.I64_rotl(az, o) ^ int64(uint64(az)>>(uint(p)%64)))
			*(*int64)(unsafe.Add(a, uint32(b+664))) = ak
			aA = *(*int64)(unsafe.Add(a, uint32(aP)))
			aB = *(*int64)(unsafe.Add(a, uint32(a1)))
			al = az + (aA + (base.I64_rotl(aj, j) ^ base.I64_rotl(aj, k) ^ int64(uint64(aj)>>(uint(l)%64)))) + (base.I64_rotl(aB, n) ^ base.I64_rotl(aB, o) ^ int64(uint64(aB)>>(uint(p)%64)))
			*(*int64)(unsafe.Add(a, uint32(b+672))) = al
			aC = *(*int64)(unsafe.Add(a, uint32(aQ)))
			aD = *(*int64)(unsafe.Add(a, uint32(a2)))
			am = aB + (aC + (base.I64_rotl(ak, j) ^ base.I64_rotl(ak, k) ^ int64(uint64(ak)>>(uint(l)%64)))) + (base.I64_rotl(aD, n) ^ base.I64_rotl(aD, o) ^ int64(uint64(aD)>>(uint(p)%64)))
			*(*int64)(unsafe.Add(a, uint32(b+680))) = am
			aE = *(*int64)(unsafe.Add(a, uint32(a3)))
			aF = *(*int64)(unsafe.Add(a, uint32(a4)))
			an = aE + U + (base.I64_rotl(am, j) ^ base.I64_rotl(am, k) ^ int64(uint64(am)>>(uint(l)%64))) + (base.I64_rotl(aF, n) ^ base.I64_rotl(aF, o) ^ int64(uint64(aF)>>(uint(p)%64)))
			*(*int64)(unsafe.Add(a, uint32(b+696))) = an
			ao = aD + (W + (base.I64_rotl(al, j) ^ base.I64_rotl(al, k) ^ int64(uint64(al)>>(uint(l)%64)))) + (base.I64_rotl(aE, n) ^ base.I64_rotl(aE, o) ^ int64(uint64(aE)>>(uint(p)%64)))
			*(*int64)(unsafe.Add(a, uint32(b+688))) = ao
			aG = bH + (base.I64_rotl(au, n) ^ base.I64_rotl(au, o) ^ int64(uint64(au)>>(uint(p)%64))) + aj + (base.I64_rotl(an, j) ^ base.I64_rotl(an, k) ^ int64(uint64(an)>>(uint(l)%64)))
			*(*int64)(unsafe.Add(a, uint32(b+712))) = aG
			aU = *(*int64)(unsafe.Add(a, uint32(aL)))
			ap = ai + aF + (base.I64_rotl(ao, j) ^ base.I64_rotl(ao, k) ^ int64(uint64(ao)>>(uint(l)%64))) + (base.I64_rotl(aU, n) ^ base.I64_rotl(aU, o) ^ int64(uint64(aU)>>(uint(p)%64)))
			*(*int64)(unsafe.Add(a, uint32(b+704))) = ap
			cp = *(*int64)(unsafe.Add(a, uint32(aN)))
			aH = cp + (al + (base.I64_rotl(ay, n) ^ base.I64_rotl(ay, o) ^ int64(uint64(ay)>>(uint(p)%64)))) + (base.I64_rotl(aG, j) ^ base.I64_rotl(aG, k) ^ int64(uint64(aG)>>(uint(l)%64)))
			*(*int64)(unsafe.Add(a, uint32(b+728))) = aH
			cq = *(*int64)(unsafe.Add(a, uint32(aM)))
			aI = cq + (ak + (base.I64_rotl(aw, n) ^ base.I64_rotl(aw, o) ^ int64(uint64(aw)>>(uint(p)%64)))) + (base.I64_rotl(ap, j) ^ base.I64_rotl(ap, k) ^ int64(uint64(ap)>>(uint(l)%64)))
			*(*int64)(unsafe.Add(a, uint32(b+720))) = aI
			cr = *(*int64)(unsafe.Add(a, uint32(aO)))
			aJ = cr + (am + (base.I64_rotl(aA, n) ^ base.I64_rotl(aA, o) ^ int64(uint64(aA)>>(uint(p)%64)))) + (base.I64_rotl(aI, j) ^ base.I64_rotl(aI, k) ^ int64(uint64(aI)>>(uint(l)%64)))
			*(*int64)(unsafe.Add(a, uint32(b+736))) = aJ
			cs = *(*int64)(unsafe.Add(a, uint32(aP)))
			aK = cs + (ao + (base.I64_rotl(aC, n) ^ base.I64_rotl(aC, o) ^ int64(uint64(aC)>>(uint(p)%64)))) + (base.I64_rotl(aH, j) ^ base.I64_rotl(aH, k) ^ int64(uint64(aH)>>(uint(l)%64)))
			*(*int64)(unsafe.Add(a, uint32(b+744))) = aK
			*(*int64)(unsafe.Add(a, uint32(b+752))) = as + (base.I64_rotl(W, n) ^ base.I64_rotl(W, o) ^ int64(uint64(W)>>(uint(p)%64))) + an + (base.I64_rotl(aJ, j) ^ base.I64_rotl(aJ, k) ^ int64(uint64(aJ)>>(uint(l)%64)))
			ct = *(*int64)(unsafe.Add(a, uint32(aR)))
			*(*int64)(unsafe.Add(a, uint32(b+760))) = ct + (ap + (base.I64_rotl(U, n) ^ base.I64_rotl(U, o) ^ int64(uint64(U)>>(uint(p)%64)))) + (base.I64_rotl(aK, j) ^ base.I64_rotl(aK, k) ^ int64(uint64(aK)>>(uint(l)%64)))
			c = c + 128
			continue
		}
		break
		break
	}
	cu = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cu + bG
	a5 = 8
	a6 = l0 + a5
	cv = *(*int64)(unsafe.Add(a, uint32(a6)))
	cw = *(*int64)(unsafe.Add(a, uint32(l3+a5)))
	*(*int64)(unsafe.Add(a, uint32(a6))) = cv + cw
	a7 = 16
	a8 = l0 + a7
	cx = *(*int64)(unsafe.Add(a, uint32(a8)))
	cy = *(*int64)(unsafe.Add(a, uint32(l3+a7)))
	*(*int64)(unsafe.Add(a, uint32(a8))) = cx + cy
	a9 = 24
	ba = l0 + a9
	cz = *(*int64)(unsafe.Add(a, uint32(ba)))
	cA = *(*int64)(unsafe.Add(a, uint32(l3+a9)))
	*(*int64)(unsafe.Add(a, uint32(ba))) = cz + cA
	bb = 32
	bc = l0 + bb
	cB = *(*int64)(unsafe.Add(a, uint32(bc)))
	cC = *(*int64)(unsafe.Add(a, uint32(l3+bb)))
	*(*int64)(unsafe.Add(a, uint32(bc))) = cB + cC
	bd = 40
	be = l0 + bd
	cD = *(*int64)(unsafe.Add(a, uint32(be)))
	cE = *(*int64)(unsafe.Add(a, uint32(l3+bd)))
	*(*int64)(unsafe.Add(a, uint32(be))) = cD + cE
	bf = 48
	bg = l0 + bf
	cF = *(*int64)(unsafe.Add(a, uint32(bg)))
	cG = *(*int64)(unsafe.Add(a, uint32(l3+bf)))
	*(*int64)(unsafe.Add(a, uint32(bg))) = cF + cG
	bh = 56
	bi = l0 + bh
	cH = *(*int64)(unsafe.Add(a, uint32(bi)))
	cI = *(*int64)(unsafe.Add(a, uint32(l3+bh)))
	*(*int64)(unsafe.Add(a, uint32(bi))) = cH + cI
	return
}
func Fn27565(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
		bD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[84])))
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
		bG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[85])))
		aZ = b + 196
		bH = *(*int32)(unsafe.Add(a, uint32(aZ)))
		a0 = bG + (bH + (aL + (aq ^ C&(aq^R)) + (base.I32_rotl(C, d) ^ base.I32_rotl(C, e) ^ base.I32_rotl(C, f))))
		E = aM + a0
		*(*int32)(unsafe.Add(a, uint32(ad))) = E
		r = q&(D|ae) | D&ae + a0 + (base.I32_rotl(q, g) ^ base.I32_rotl(q, h) ^ base.I32_rotl(q, i))
		*(*int32)(unsafe.Add(a, uint32(Y))) = r
		bI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[86])))
		a1 = b + 200
		bJ = *(*int32)(unsafe.Add(a, uint32(a1)))
		a2 = bI + (aq + bJ) + (R ^ E&(R^C)) + (base.I32_rotl(E, d) ^ base.I32_rotl(E, e) ^ base.I32_rotl(E, f))
		F = ae + a2
		*(*int32)(unsafe.Add(a, uint32(ac))) = F
		s = r&(q|D) | q&D + (base.I32_rotl(r, g) ^ base.I32_rotl(r, h) ^ base.I32_rotl(r, i)) + a2
		*(*int32)(unsafe.Add(a, uint32(X))) = s
		bK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[87])))
		a3 = b + 204
		bL = *(*int32)(unsafe.Add(a, uint32(a3)))
		a4 = bK + (R + bL) + (F&(E^C) ^ C) + (base.I32_rotl(F, d) ^ base.I32_rotl(F, e) ^ base.I32_rotl(F, f))
		G = D + a4
		*(*int32)(unsafe.Add(a, uint32(l3))) = G
		t = s&(q|r) | q&r + (base.I32_rotl(s, g) ^ base.I32_rotl(s, h) ^ base.I32_rotl(s, i)) + a4
		*(*int32)(unsafe.Add(a, uint32(Z))) = t
		bM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[88])))
		a5 = b + 208
		bN = *(*int32)(unsafe.Add(a, uint32(a5)))
		a6 = bM + (bN + C) + (G&(E^F) ^ E) + (base.I32_rotl(G, d) ^ base.I32_rotl(G, e) ^ base.I32_rotl(G, f))
		u = a6 + (t&(s|r) | s&r + (base.I32_rotl(t, g) ^ base.I32_rotl(t, h) ^ base.I32_rotl(t, i)))
		*(*int32)(unsafe.Add(a, uint32(ab))) = u
		H = q + a6
		*(*int32)(unsafe.Add(a, uint32(aa))) = H
		bO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[89])))
		a7 = b + 212
		bP = *(*int32)(unsafe.Add(a, uint32(a7)))
		a8 = bO + (bP + E) + (H&(G^F) ^ F) + (base.I32_rotl(H, d) ^ base.I32_rotl(H, e) ^ base.I32_rotl(H, f))
		v = a8 + (u&(s|t) | s&t + (base.I32_rotl(u, g) ^ base.I32_rotl(u, h) ^ base.I32_rotl(u, i)))
		*(*int32)(unsafe.Add(a, uint32(ad))) = v
		I = a8 + r
		*(*int32)(unsafe.Add(a, uint32(Y))) = I
		bQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[90])))
		a9 = b + 216
		bR = *(*int32)(unsafe.Add(a, uint32(a9)))
		ba = bQ + (bR + F) + (I&(G^H) ^ G) + (base.I32_rotl(I, d) ^ base.I32_rotl(I, e) ^ base.I32_rotl(I, f))
		w = ba + (v&(t|u) | t&u + (base.I32_rotl(v, g) ^ base.I32_rotl(v, h) ^ base.I32_rotl(v, i)))
		*(*int32)(unsafe.Add(a, uint32(ac))) = w
		J = s + ba
		*(*int32)(unsafe.Add(a, uint32(X))) = J
		bS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[91])))
		bb = b + 220
		bT = *(*int32)(unsafe.Add(a, uint32(bb)))
		bc = bS + (bT + G) + (J&(I^H) ^ H) + (base.I32_rotl(J, d) ^ base.I32_rotl(J, e) ^ base.I32_rotl(J, f))
		x = bc + (w&(v|u) | v&u + (base.I32_rotl(w, g) ^ base.I32_rotl(w, h) ^ base.I32_rotl(w, i)))
		*(*int32)(unsafe.Add(a, uint32(l3))) = x
		K = t + bc
		*(*int32)(unsafe.Add(a, uint32(Z))) = K
		bU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[92])))
		bd = b + 224
		bV = *(*int32)(unsafe.Add(a, uint32(bd)))
		be = bU + (bV + H) + (K&(I^J) ^ I) + (base.I32_rotl(K, d) ^ base.I32_rotl(K, e) ^ base.I32_rotl(K, f))
		y = be + (x&(v|w) | v&w + (base.I32_rotl(x, g) ^ base.I32_rotl(x, h) ^ base.I32_rotl(x, i)))
		*(*int32)(unsafe.Add(a, uint32(aa))) = y
		L = u + be
		*(*int32)(unsafe.Add(a, uint32(ab))) = L
		bW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[93])))
		aN = b + 228
		bX = *(*int32)(unsafe.Add(a, uint32(aN)))
		bf = bW + (bX + I) + (L&(K^J) ^ J) + (base.I32_rotl(L, d) ^ base.I32_rotl(L, e) ^ base.I32_rotl(L, f))
		z = bf + (y&(x|w) | x&w + (base.I32_rotl(y, g) ^ base.I32_rotl(y, h) ^ base.I32_rotl(y, i)))
		*(*int32)(unsafe.Add(a, uint32(Y))) = z
		N = v + bf
		*(*int32)(unsafe.Add(a, uint32(ad))) = N
		bY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[94])))
		aO = b + 232
		bZ = *(*int32)(unsafe.Add(a, uint32(aO)))
		bg = bY + (J + bZ) + (N&(K^L) ^ K) + (base.I32_rotl(N, d) ^ base.I32_rotl(N, e) ^ base.I32_rotl(N, f))
		A = bg + (z&(x|y) | x&y + (base.I32_rotl(z, g) ^ base.I32_rotl(z, h) ^ base.I32_rotl(z, i)))
		*(*int32)(unsafe.Add(a, uint32(X))) = A
		O = w + bg
		*(*int32)(unsafe.Add(a, uint32(ac))) = O
		b0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[95])))
		aP = b + 236
		b1 = *(*int32)(unsafe.Add(a, uint32(aP)))
		bh = b0 + b1 + K + (O&(N^L) ^ L) + (base.I32_rotl(O, d) ^ base.I32_rotl(O, e) ^ base.I32_rotl(O, f))
		B = bh + (A&(y|z) | y&z + (base.I32_rotl(A, g) ^ base.I32_rotl(A, h) ^ base.I32_rotl(A, i)))
		*(*int32)(unsafe.Add(a, uint32(Z))) = B
		P = x + bh
		*(*int32)(unsafe.Add(a, uint32(l3))) = P
		b2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[96])))
		aQ = b + 240
		b3 = *(*int32)(unsafe.Add(a, uint32(aQ)))
		bi = b2 + b3 + L + (P&(N^O) ^ N) + (base.I32_rotl(P, d) ^ base.I32_rotl(P, e) ^ base.I32_rotl(P, f))
		Q = bi + (B&(A|z) | A&z + (base.I32_rotl(B, g) ^ base.I32_rotl(B, h) ^ base.I32_rotl(B, i)))
		*(*int32)(unsafe.Add(a, uint32(ab))) = Q
		S = y + bi
		*(*int32)(unsafe.Add(a, uint32(aa))) = S
		b4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[97])))
		aR = b + 244
		b5 = *(*int32)(unsafe.Add(a, uint32(aR)))
		bj = b4 + b5 + N + (S&(P^O) ^ O) + (base.I32_rotl(S, d) ^ base.I32_rotl(S, e) ^ base.I32_rotl(S, f))
		U = bj + (Q&(A|B) | A&B + (base.I32_rotl(Q, g) ^ base.I32_rotl(Q, h) ^ base.I32_rotl(Q, i)))
		*(*int32)(unsafe.Add(a, uint32(ad))) = U
		W = z + bj
		*(*int32)(unsafe.Add(a, uint32(Y))) = W
		b6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[98])))
		aS = b + 248
		b7 = *(*int32)(unsafe.Add(a, uint32(aS)))
		bk = b6 + b7 + O + (W&(P^S) ^ P) + (base.I32_rotl(W, d) ^ base.I32_rotl(W, e) ^ base.I32_rotl(W, f))
		af = bk + (U&(Q|B) | Q&B + (base.I32_rotl(U, g) ^ base.I32_rotl(U, h) ^ base.I32_rotl(U, i)))
		*(*int32)(unsafe.Add(a, uint32(ac))) = af
		ag = A + bk
		*(*int32)(unsafe.Add(a, uint32(X))) = ag
		b8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[99])))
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
