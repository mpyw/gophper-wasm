//go:build !arm64 && !amd64

package p92

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p91"
	"unsafe"
)

func Fn825(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, bW, b, at, au, av, E, r, bX, aw, bY, aa, ab, ax, ay, az int32
	var F, aA, G, aB, bZ, b0, aC, aD, b1, b2, b3, b4, j, k, aE, aF int32
	var H, s, b5, aG, b6, ac, ad, aH, aI, aJ, I, aK, J, aL, b7, b8 int32
	var aM, aN, b9, ca, cb, cc, l, n, aO, cd, ce, cf, cg, ch, aP, ci int32
	var cj, ck, cl, aQ, cm, aR, cn, co, cp, aS, cq, cr, cs, ct, c, d int32
	var cu, t, u, y, o, cv, aT, aU, aV, cw, cx, cy, aW, cz, ae, af int32
	var aX, aY, aZ, K, z, ag, cA, cB, a0, cC, L, a1, cD, A, p, cE int32
	var a2, a3, a4, cF, cG, cH, a5, cI, ah, ai, a6, a7, a8, N, B, aj int32
	var cJ, cK, a9, cL, O, ba, cM, C, cN, q, cO, bb, bc, bd, cP, cQ int32
	var cR, be, cS, ak, al, bf, bg, bh, P, D, am, cT, cU, bi, cV, Q int32
	var bj, cW, R, cX, cY, cZ, c0, bk, c1, c2, an, c3, c4, c5, bl, c6 int32
	var c7, S, ao, c8, c9, bm, da, T, bn, db, bo, dc, dd, U, ap, de int32
	var df, bp, dg, V, bq, dh, br, di, dj, bs, bt, dk, dl, dm, dn, do int32
	var dp, h, dq, dr, v, ds, aq, dt, bu, W, ar, du, bv, dv, dw, bw int32
	var X, bx, dx, w, x, by, dy, as, bz, bA, dz, bB, dA, bC, bD, bE int32
	var Y, bF, Z, bG, bH, bI, bJ, bK, bL, e, f, bM, bN, bO, bP, bQ int32
	var bR, bS, bT, dB, dC, dD, dE, bU, dF, dG, i int32
	var bV, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ int64
	_, _ = c1, c6
	g = 0
	bW = m.G0
	b = bW - 48
	m.G0 = b
	if base.B2i32(l0 != 12)&base.B2i32(5 <= uint32(l0-1)) != 0 {
		i = -1
		goto c
	}
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = at
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if au == 8 {
		goto v
	}
	aC = au
w:
	aD = -1
	switch aC&255 - 1 {
	case 0:
		i = aD
		goto c
	default:
	case 3:
		goto x
	case 5:
		goto y
	}
	b3 = Fn9548(m, l2, b+44, 1)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if b3 == 0 {
		i = aD
		goto c
	}
	j = 0
	k = g
e:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	if aE == 8 {
		goto z
	}
	aM = aE
A:
	aN = -1
	switch aM&255 - 1 {
	case 0:
		i = aN
		goto c
	default:
	case 3:
		goto B
	case 5:
		goto C
	}
	cb = Fn9548(m, l3, b+40, 1)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if cb == 0 {
		i = aN
		goto c
	}
	l = 0
	n = g
f:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aO
	if j != 0 {
		goto D
	}
	if k == 0 {
		goto E
	}
	aP = k + 16
	ci = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cj = Fn905(m, b+36, aP, aP+ci, 0, b+28, 1)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if cj != 0 {
		goto q
	}
	Fn11873(m, 8618311, 0)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
d:
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if dD != 8 {
		goto F
	}
r:
	bU = -1
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	if dF == 8 {
		i = bU
		goto c
	}
	Fn890(m, b+32)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	i = bU
c:
	m.G0 = b + 48
	return i
v:
	av = *(*int32)(unsafe.Add(a, uint32(l2)))
	E = *(*int32)(unsafe.Add(a, uint32(av)+16))
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	if E == r {
		j = av
		k = g
		goto e
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if bX&1 != 0 {
		goto G
	}
	az = E
H:
	F = *(*int32)(unsafe.Add(a, uint32(az)+8))
	aA = base.B2i32(F == r)
	if F == r {
		G = aA
		goto g
	}
	if F != 0 {
		az = F
		goto H
	}
	G = aA
g:
	aB = G
I:
	if aB != 0 {
		goto J
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	aC = b0
	goto w
G:
	aw = *(*int32)(unsafe.Add(a, uint32(E)+272))
	if aw == 0 {
		goto K
	}
	bY = *(*int32)(unsafe.Add(a, uint32(E)+288))
	aa = bY
	ab = aw - 1
L:
	ax = *(*int32)(unsafe.Add(a, uint32(aa)))
	ay = base.B2i32(ax == r)
	if ax == r {
		G = ay
		goto g
	}
	if ab != 0 {
		aa = aa + 4
		ab = ab - 1
		goto L
	}
	G = ay
	goto g
K:
	aB = 0
	goto I
J:
	bZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = bZ
	k = g
	goto e
y:
	b2 = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = 0
	k = b2
	goto e
x:
	b1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b1
	j = 0
	k = g
	goto e
a:
	return 0
z:
	aF = *(*int32)(unsafe.Add(a, uint32(l3)))
	H = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if H == s {
		l = aF
		n = g
		goto f
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if b5&1 != 0 {
		goto M
	}
	aJ = H
N:
	I = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	aK = base.B2i32(I == s)
	if I == s {
		J = aK
		goto h
	}
	if I != 0 {
		aJ = I
		goto N
	}
	J = aK
h:
	aL = J
O:
	if aL != 0 {
		goto P
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	aM = b8
	goto A
M:
	aG = *(*int32)(unsafe.Add(a, uint32(H)+272))
	if aG == 0 {
		goto Q
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(H)+288))
	ac = b6
	ad = aG - 1
R:
	aH = *(*int32)(unsafe.Add(a, uint32(ac)))
	aI = base.B2i32(aH == s)
	if aH == s {
		J = aI
		goto h
	}
	if ad != 0 {
		ac = ac + 4
		ad = ad - 1
		goto R
	}
	J = aI
	goto h
Q:
	aL = 0
	goto O
P:
	b7 = *(*int32)(unsafe.Add(a, uint32(l3)))
	l = b7
	n = g
	goto f
C:
	ca = *(*int32)(unsafe.Add(a, uint32(l3)))
	l = 0
	n = ca
	goto f
B:
	b9 = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b9
	l = 0
	n = g
	goto f
q:
	if l != 0 {
		goto S
	}
	if n == 0 {
		goto T
	}
	aS = n + 16
	cq = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cr = Fn905(m, b+32, aS, aS+cq, 0, b+24, 1)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if cr == 0 {
		goto U
	}
	ct = *(*int32)(unsafe.Add(a, uint32(b)+24))
	c = ct
s:
	d = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if d|c < 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(b)+32))
	u = *(*int32)(unsafe.Add(a, uint32(b)+36))
	switch l0 - 2 {
	case 0:
		goto W
	case 1:
		goto X
	case 2:
		goto Y
	case 3:
		goto Z
	case 4, 5, 6, 7, 8, 9:
		goto aa
	case 10:
		goto ab
	default:
	}
	if uint32(c) < uint32(d) {
		goto ac
	}
	y = c
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	o = Fn875(m, u, t, y)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if uint32(y) < uint32(aT) {
		goto ae
	}
	aU = aT
af:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	aV = 1
	cw = *(*int32)(unsafe.Add(a, _consts[1]))
	if o == cw {
		K = aV
		goto i
	}
	cx = *(*int32)(unsafe.Add(a, uint32(o)))
	cy = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aW = cx + cy
	if aW == 0 {
		K = aV
		goto i
	}
	cz = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ae = cz
	af = aW - 1
ag:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	aY = base.B2i32(aX == 0)
	if aX != 0 {
		K = aY
		goto i
	}
	aZ = 1
	if af != 0 {
		ae = ae + aZ
		af = af - aZ
		goto ag
	}
	K = aY
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if K != 0 {
		goto ah
	}
ai:
	ag = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if ag == 0 {
		goto b
	}
	cA = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(z)))
	a0 = cA + cB
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(a0+ag-1))))
	if cC != 0 {
		goto b
	}
	L = ag - 1
aj:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = L
	a1 = L - 1
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(a1+a0))))
	if cD != 0 {
		goto b
	}
	if L != 0 {
		L = a1
		goto aj
	}
b:
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if dk != 8 {
		goto ak
	}
al:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	if dm != 8 {
		goto am
	}
an:
	do = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dp = *(*int32)(unsafe.Add(a, uint32(b)+16))
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	dq = *(*int32)(unsafe.Add(a, uint32(h)+24))
	dr = *(*int32)(unsafe.Add(a, uint32(h)+16))
	v = Fn9485(m, (dq-int32(uint32(dr^-1)>>30)&1)<<4 - -64)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	bV = 0
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = bV
	*(*int64)(unsafe.Add(a, uint32(v))) = bV
	aq = v + 16
	Fn11593(m, aq, h)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(aq)+24)) = bu
	W = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if W == bu {
		goto j
	}
	ar = v + 48
	du = int32(*(*uint8)(unsafe.Add(a, uint32(h)+19)))
	if du&2 == 0 {
		goto t
	}
	bv = *(*int32)(unsafe.Add(a, uint32(h)+176))
	if bv == 0 {
		goto t
	}
	dv = *(*int32)(unsafe.Add(a, _consts[2]))
	dw = *(*int32)(unsafe.Add(a, uint32(dv+bv)))
	bw = dw
ao:
	X = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = X + W<<4
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if dx != 1 {
		goto ap
	}
	bE = W & 3
	if bE != 0 {
		goto aq
	}
	bK = ar
	bL = X
ar:
	if uint32((W-1)&268435455) < 3 {
		goto j
	}
	e = bK
	f = bL
as:
	dJ = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(e))) = dK
	bM = 24
	dL = *(*int64)(unsafe.Add(a, uint32(f+bM)))
	*(*int64)(unsafe.Add(a, uint32(e+bM))) = dL
	bN = 16
	dM = *(*int64)(unsafe.Add(a, uint32(f+bN)))
	*(*int64)(unsafe.Add(a, uint32(e+bN))) = dM
	bO = 40
	dN = *(*int64)(unsafe.Add(a, uint32(f+bO)))
	*(*int64)(unsafe.Add(a, uint32(e+bO))) = dN
	bP = 32
	dO = *(*int64)(unsafe.Add(a, uint32(f+bP)))
	*(*int64)(unsafe.Add(a, uint32(e+bP))) = dO
	bQ = 48
	dP = *(*int64)(unsafe.Add(a, uint32(f+bQ)))
	*(*int64)(unsafe.Add(a, uint32(e+bQ))) = dP
	bR = 56
	dQ = *(*int64)(unsafe.Add(a, uint32(f+bR)))
	*(*int64)(unsafe.Add(a, uint32(e+bR))) = dQ
	bS = -64
	bT = f - bS
	if bT != bx {
		e = e - bS
		f = bT
		goto as
	}
j:
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = dp
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = do
	if l1 == l2 {
		goto at
	}
au:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = aq
	i = 0
	goto c
u:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aQ
	goto q
D:
	cd = *(*int32)(unsafe.Add(a, uint32(j-8)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(j-12)))
	aQ = ce
	goto u
E:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cg = Fn887(m, cf)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cg
	aQ = 0
	goto u
U:
	Fn11873(m, 8618253, 0)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto d
S:
	cm = *(*int32)(unsafe.Add(a, uint32(l-8)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cm
	aR = *(*int32)(unsafe.Add(a, uint32(l-12)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aR
	c = aR
	goto s
T:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+40))
	co = Fn887(m, cn)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = co
	c = 0
	goto s
V:
	*(*int32)(unsafe.Add(a, uint32(b))) = 2147483647
	Fn11873(m, 8958152, b)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto d
av:
	U = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if ap == 0 {
		goto k
	}
	de = *(*int32)(unsafe.Add(a, uint32(U)+8))
	df = *(*int32)(unsafe.Add(a, uint32(U)))
	bp = de + df
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(bp+ap-1))))
	if dg != 0 {
		goto k
	}
	V = ap - 1
aw:
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = V
	bq = V - 1
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(bq+bp))))
	if dh != 0 {
		goto k
	}
	if V != 0 {
		V = bq
		goto aw
	}
k:
	br = 10
	di = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dj = *(*int32)(unsafe.Add(a, uint32(di)+4))
	bs = R - dj
	if uint32(br) <= uint32(bs) {
		goto ax
	}
	bt = bs
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = R - bt
	goto b
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	bo = 1
	dc = Fn858(m, u, t, b+20, d, b+16, bo, bo)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	if dc != -1 {
		goto b
	}
	goto d
Z:
	if uint32(c) < uint32(d) {
		goto az
	}
	an = c
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = an
	c3 = Fn883(m, u, t, b+20, an)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	if c3 == 0 {
		goto aB
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ao = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if ao == 0 {
		goto l
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(S)))
	bm = c8 + c9
	da = int32(*(*uint8)(unsafe.Add(a, uint32(bm+ao-1))))
	if da != 0 {
		goto l
	}
	T = ao - 1
aC:
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = T
	bn = T - 1
	db = int32(*(*uint8)(unsafe.Add(a, uint32(bn+bm))))
	if db != 0 {
		goto l
	}
	if T != 0 {
		T = bn
		goto aC
	}
l:
	goto b
Y:
	R = d + 10
	if R < 0 {
		goto aD
	}
	cY = Fn881(m, u, t, b+20, R)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	if cY != 0 {
		goto av
	}
	c0 = *(*int32)(unsafe.Add(a, _consts[3]))
	bk = 0
	c1 = Fn10001(m, c0, bk, 8632827, bk)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto d
X:
	C = c + d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C
	if C < 0 {
		goto aE
	}
	q = Fn899(m, u, t, C)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if uint32(C) < uint32(bb) {
		goto aF
	}
	bc = bb
aG:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	bd = 1
	cP = *(*int32)(unsafe.Add(a, _consts[1]))
	if q == cP {
		P = bd
		goto m
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(q)))
	cR = *(*int32)(unsafe.Add(a, uint32(q)+4))
	be = cQ + cR
	if be == 0 {
		P = bd
		goto m
	}
	cS = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ak = cS
	al = be - 1
aH:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	bg = base.B2i32(bf == 0)
	if bf != 0 {
		P = bg
		goto m
	}
	bh = 1
	if al != 0 {
		ak = ak + bh
		al = al - bh
		goto aH
	}
	P = bg
m:
	D = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if P != 0 {
		goto aI
	}
aJ:
	am = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if am == 0 {
		goto n
	}
	cT = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(D)))
	bi = cT + cU
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(bi+am-1))))
	if cV != 0 {
		goto n
	}
	Q = am - 1
aK:
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = Q
	bj = Q - 1
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(bj+bi))))
	if cW != 0 {
		goto n
	}
	if Q != 0 {
		Q = bj
		goto aK
	}
n:
	goto b
W:
	if uint32(c) < uint32(d) {
		goto aL
	}
	A = c
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	p = Fn906(m, u, t, A)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if uint32(A) < uint32(a2) {
		goto aN
	}
	a3 = a2
aO:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	a4 = 1
	cF = *(*int32)(unsafe.Add(a, _consts[1]))
	if p == cF {
		N = a4
		goto o
	}
	cG = *(*int32)(unsafe.Add(a, uint32(p)))
	cH = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a5 = cG + cH
	if a5 == 0 {
		N = a4
		goto o
	}
	cI = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ah = cI
	ai = a5 - 1
aP:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	a7 = base.B2i32(a6 == 0)
	if a6 != 0 {
		N = a7
		goto o
	}
	a8 = 1
	if ai != 0 {
		ah = ah + a8
		ai = ai - a8
		goto aP
	}
	N = a7
o:
	B = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if N != 0 {
		goto aQ
	}
aR:
	aj = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if aj == 0 {
		goto p
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(B)))
	a9 = cJ + cK
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(a9+aj-1))))
	if cL != 0 {
		goto p
	}
	O = aj - 1
aS:
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = O
	ba = O - 1
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(ba+a9))))
	if cM != 0 {
		goto p
	}
	if O != 0 {
		O = ba
		goto aS
	}
p:
	goto b
ac:
	y = d
	goto ad
ae:
	aU = y
	goto af
ah:
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = 0
	goto ai
aL:
	A = d
	goto aM
aN:
	a3 = A
	goto aO
aQ:
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = 0
	goto aR
aE:
	Fn11873(m, 8843552, 0)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto d
aF:
	bc = C
	goto aG
aI:
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = 0
	goto aJ
aD:
	Fn11873(m, 8843552, 0)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto d
az:
	an = d
	goto aA
aB:
	c5 = *(*int32)(unsafe.Add(a, _consts[3]))
	bl = 0
	c6 = Fn10001(m, c5, bl, 8632812, bl)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	goto d
ax:
	bt = br
	goto ay
ak:
	Fn890(m, b+36)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	goto al
am:
	Fn890(m, b+32)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	goto an
t:
	bw = h + 32
	goto ao
ap:
	w = ar
	x = X
aT:
	by = 4
	dy = *(*int32)(unsafe.Add(a, uint32(x+by)))
	as = *(*int32)(unsafe.Add(a, uint32(x)))
	bz = 8
	bA = *(*int32)(unsafe.Add(a, uint32(x+bz)))
	*(*int32)(unsafe.Add(a, uint32(w+bz))) = bA
	*(*int32)(unsafe.Add(a, uint32(w+by))) = dy
	*(*int32)(unsafe.Add(a, uint32(w))) = as
	if bA&65280 != 0 {
		goto aU
	}
aV:
	bB = 12
	dA = *(*int32)(unsafe.Add(a, uint32(x+bB)))
	*(*int32)(unsafe.Add(a, uint32(w+bB))) = dA
	bC = 16
	bD = x + bC
	if bD != bx {
		w = w + bC
		x = bD
		goto aT
	}
	goto j
aU:
	dz = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = dz + 1
	goto aV
aq:
	Y = ar
	bF = bE
	Z = X
aW:
	dH = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(Y))) = dI
	bG = 16
	bH = Y + bG
	bI = Z + bG
	bJ = bF - 1
	if bJ != 0 {
		Y = bH
		bF = bJ
		Z = bI
		goto aW
	}
	bK = bH
	bL = bI
	goto ar
at:
	Fn11796(m, l1)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	goto au
F:
	Fn890(m, b+36)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	goto r
	goto r
}
func Fn1296(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, W, b, X, Y, Z, w, aa, l, ab, ac, ad, ae, af, x, y int32
	var h, ag, z, A, B, n, C, ah, d, ai, o, aj, D, E, F, G int32
	var ak, c, al, am, an, p, H, i, I, j, ao, ap, aq, J, K, ar int32
	var as, at, au, q, av, L, r, aw, s, ax, ay, az, aA, aB, aC, N int32
	var aD, aE, aF, aG, aH, aI, aJ, t, O, P, f, aK, aL, aM, Q, k int32
	var aN, aO, aP, aQ, aR, aS, R, aT, S, aU, aV, T, aW, u, aX, U int32
	var aY, aZ, a0, a1, a2, a3, a4 int32
	var V, e, g int64
	_, _, _ = aF, aH, a2
	v = 0
	W = m.G0
	b = W - 20720
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = v
	X = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+32))) = b + 20700
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 20712
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 20704
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 20696
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 20708
	Y = Fn9560(m, X, 9287492, b+16)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == -1 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	if w&2147409887 != 0 {
		goto i
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 8392921
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 4294967297
	ab = int32(uint32(w)>>13) & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(ab)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = l
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = V
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))))
	if ac&32 != 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, _consts[14]))
	if base.B2i32(ad == 179) == 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = 716
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = 715
d:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = b + 20660
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = x
	y = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	h = 20864392
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = h
	ag = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+52)) = uint8(ag)
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = e
	z = 4096
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b + 148
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 8388673
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b + 4244
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b + 20716
	A = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if A != 0 {
		goto l
	}
	Fn1299(m, b+20628, b+20704, b+52, b+20660)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
m:
	c = Fn3340(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	am = Fn3341(m, c)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+108))
	H = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	if H != 0 {
		goto n
	}
o:
	ar = Fn1301(m, b+20640, c, p, b+52, b+20636, b+20632)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto c
	}
	at = Fn3342(m, c)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at != 0 {
		goto c
	}
	q = Fn1566(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	r = Fn1321(m, c, b+48, int32(uint32(L&65536)>>16), int32(uint32(L^-1)>>31), q)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(s)+43)))
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = uint8(ax)
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(s)+44)))
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint16(ay)
	az = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = aA
	if r != 0 {
		goto p
	}
	aH = Fn3339(m, c)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))))
	if aJ&32 == 0 {
		goto e
	}
	t = 0
	O = *(*int32)(unsafe.Add(a, uint32(b)+48))
	P = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if P == t {
		k = t
		goto f
	}
	f = P
q:
	aK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aK != 1 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aM = Fn27948(m, aL, 8708661)
	a = m.M
	if aM != 0 {
		goto g
	}
	k = f
f:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))))
	if aN == 0 {
		goto r
	}
s:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))))
	if aP == 0 {
		goto t
	}
u:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))))
	if aR != 0 {
		goto e
	}
	Fn1302(m, O, 8708661)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
e:
	R = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if R != 0 {
		goto v
	}
	S = 9164328
w:
	aU = Fn12622(m, S)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(T)+60)) = aU
	aW = *(*int32)(unsafe.Add(a, _consts[25]))
	u = Fn1540(m, l1, aW, T)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = 9927344
	aY = 2
	*(*uint8)(unsafe.Add(a, uint32(U)+24)) = uint8(aY)
	aZ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))))
	*(*uint8)(unsafe.Add(a, uint32(aZ+25))) = uint8(a0)
	a1 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = q
b:
	m.G0 = b + 20720
	return
a:
	return
i:
	Fn9533(m, 2, 9244825, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
j:
	ae = *(*int32)(unsafe.Add(a, _consts[26]))
	af = *(*int32)(unsafe.Add(a, _consts[27]))
	if (ae|af)&2 == 0 {
		goto d
	}
	goto k
l:
	B = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	n = 0
	if B == n {
		d = n
		goto h
	}
	C = Fn2989(m, 20864784, A, B)
	a = m.M
	if C == 0 {
		d = n
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(C)+4))
	d = ah
h:
	if d == 0 {
		goto x
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 4096
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 9905792
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	o = *(*int32)(unsafe.Add(a, uint32(b)+140))
	aj = base.B2i32(d == o)
	*(*uint8)(unsafe.Add(a, uint32(b)+52)) = uint8(aj)
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = D
	if d == o {
		goto y
	}
	E = D
z:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = E
	F = b + 4244
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	if d == o {
		goto A
	}
	G = F
B:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = G
	goto m
x:
	Fn9533(m, 3, 8762013, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
y:
	E = y
	goto z
A:
	G = 0
	goto B
c:
	a2 = Fn3339(m, c)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	Fn1201(m, 11, 1)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto b
n:
	i = H
C:
	I = 4096
	if uint32(I) <= uint32(i) {
		goto D
	}
	j = i
E:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = i - j
	ao = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	ap = Fn1300(m, b+20640, c, p, b+20628, ao+j, b+52, b+20636, b+20632)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	if J != 0 {
		goto F
	}
G:
	K = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	if K != 0 {
		i = K
		goto C
	}
	goto o
D:
	j = I
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = J + j
	goto G
p:
	Fn1569(m, q)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if uint32(r) <= 4 {
		goto H
	}
	N = 8589549
I:
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	aD = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aD
	Fn374(m, 0, 8566493, b)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = Fn3339(m, c)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
H:
	aC = *(*int32)(unsafe.Add(a, uint32(r<<2)+uint32(_consts[31])))
	N = aC
	goto I
J:
	k = t
	goto f
g:
	Q = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if Q != 0 {
		f = Q
		goto q
	}
	goto J
r:
	Fn1302(m, k, 8948223)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto s
t:
	Fn1302(m, k, 8411934)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto u
v:
	aT = *(*int32)(unsafe.Add(a, uint32(R)+20))
	S = aT
	goto w
}
func Fn1394(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var a9, e, ba, ah, ai, bb, bc, B, aj, ak, bd, be, bf, bg, al, am int32
	var bh, bi, bj, bk, an, ao, bl, bm, bn, d, c, f, C, ap, aq, ar int32
	var l, as, bo, bp, at, bq, br, bs, bt, D, au, E, bu, bv, bw, h int32
	var av, bx, F, by, bz, aw, n, bA, ax, ay, bB, az, o, bC, bD, bE int32
	var aA, p, bF, bG, aB, bH, bI, bJ, bK, aC, bL, bM, bN, bO, G, aD int32
	var q, bP, aE, aF, H, bQ, aG, aH, r, bR, aI, aJ, s, bS, t, bT int32
	var u, bU, aK, bV, bW, b, I, bX, bY, J, bZ, aL, v, K, b0, b1 int32
	var aM, L, N, b2, b3, aN, aO, O, aP, i, P, b4, b5, Q, b6, aQ int32
	var w, R, b7, b8, aR, S, T, b9, ca, aS, aT, U, aU, x, cb, aV int32
	var V, aW, W, aX, cc, j, X, cd, ce, Y, cf, aY, y, Z, cg, ch int32
	var aZ, aa, ab, ci, cj, a0, a1, ac, a2, ck, ad, ae, cl, g, k, z int32
	var a3, cm, cn, af, a4, A, co, a5, cp, a6, a7, cq, cr, cs, ct, cu int32
	var ag, cv, a8, cw int32
	_, _ = bV, cq
	a9 = m.G0
	e = a9 - 80
	m.G0 = e
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l2&1 != 0 {
		goto y
	}
	ah = 25533608
z:
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = ai
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = ai
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = e + 76
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = e + 72
	bb = Fn9560(m, ba, 9066408, e+48)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb == -1 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = B - 16
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if ak == 0 {
		goto A
	}
	bg = *(*int32)(unsafe.Add(a, uint32(e)+76))
	al = *(*int32)(unsafe.Add(a, uint32(bg)))
	am = *(*int32)(unsafe.Add(a, uint32(al-16)))
	if am == 0 {
		goto B
	}
	bk = *(*int32)(unsafe.Add(a, uint32(e)+72))
	an = *(*int32)(unsafe.Add(a, uint32(bk)))
	ao = *(*int32)(unsafe.Add(a, uint32(an-16)))
	if ao == 0 {
		goto C
	}
	d = *(*int32)(unsafe.Add(a, uint32(ak)))
	c = *(*int32)(unsafe.Add(a, uint32(am)))
	f = *(*int32)(unsafe.Add(a, uint32(ao)))
	C = B - 12
	ap = *(*int32)(unsafe.Add(a, uint32(C)))
	if ap != 0 {
		goto D
	}
E:
	ar = 9908232
F:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+9)))
	as = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if as == 0 {
		goto i
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if as == bo {
		goto i
	}
	Fn1201(m, 4, l)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = e + 80
	return
y:
	ah = 25533656
	goto z
a:
	return
A:
	bd = *(*int32)(unsafe.Add(a, uint32(B)+16))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	*(*int32)(unsafe.Add(a, uint32(e))) = be
	Fn11869(m, 0, 9034556, e)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto b
B:
	bh = *(*int32)(unsafe.Add(a, uint32(al)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bi
	Fn11869(m, 0, 9034556, e+16)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto b
C:
	bl = *(*int32)(unsafe.Add(a, uint32(an)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = bm
	Fn11869(m, 0, 9034556, e+32)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto b
D:
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if aq != 0 {
		ar = aq
		goto F
	}
	goto E
i:
	if l2&1 != 0 {
		goto G
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if (base.B2i32(14 < uint32(aB))|int32(base.Ui32(int32(10855))>>(uint(aB)%32)))&1 == 0 {
		goto H
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bH == 0 {
		goto I
	}
	bI = Fn1391(m, d, c, l, 0)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if bI == 0 {
		goto J
	}
	bK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aC = 2
	bL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if base.B2i32(bK == aC)^base.B2i32(bL != aC) == 0 {
		goto K
	}
	bN = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if bN == d {
		goto d
	}
	Fn1201(m, 8, l)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	bU = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if bU != 0 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if aK == 0 {
		goto c
	}
	bV = Fn12438(m, c, aK)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(C)))
	if b == 0 {
		goto c
	}
	I = Fn1500(m, c)
	a = m.M
	if I != 0 {
		goto L
	}
M:
	J = 1
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bZ != J {
		O = J
		goto j
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aL == 0 {
		O = J
		goto j
	}
	v = aL
N:
	K = Fn1500(m, v)
	a = m.M
	if K == 0 {
		goto k
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if b0 != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = b
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b1 + 1
k:
	aM = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if aM != 0 {
		goto O
	}
P:
	aO = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if aO != 0 {
		v = aO
		goto N
	}
	O = 1
j:
	aP = O
Q:
	if aP == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if i == 0 {
		goto c
	}
	P = Fn1500(m, i)
	a = m.M
	if P != 0 {
		goto R
	}
S:
	Q = 1
	b6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if b6 != Q {
		U = Q
		goto l
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+44))
	if aQ == 0 {
		U = Q
		goto l
	}
	w = aQ
T:
	R = Fn1500(m, w)
	a = m.M
	if R == 0 {
		goto m
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if b7 != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = b
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b8 + 1
m:
	aR = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if aR != 0 {
		goto U
	}
V:
	aT = *(*int32)(unsafe.Add(a, uint32(w)+24))
	if aT != 0 {
		w = aT
		goto T
	}
	U = 1
l:
	aU = U
W:
	if aU == 0 {
		goto c
	}
	x = i
X:
	cb = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if cb == 1 {
		goto Y
	}
Z:
	V = x
aa:
	aW = *(*int32)(unsafe.Add(a, uint32(V)+24))
	if aW != 0 {
		j = aW
		goto n
	}
	W = *(*int32)(unsafe.Add(a, uint32(V)+20))
	if W == c {
		goto c
	}
	if W != 0 {
		V = W
		goto aa
	}
	aX = 0
	Fn11869(m, aX, 9223788, aX)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
c:
	ck = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ck == 11 {
		goto ab
	}
	if c == f {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if af == 0 {
		goto ac
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if a4 != 0 {
		goto ad
	}
ae:
	cp = *(*int32)(unsafe.Add(a, uint32(af)+44))
	a6 = cp
af:
	a7 = a6
ag:
	cq = Fn12450(m, f, c)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if l2&1 == 0 {
		goto ah
	}
o:
	if a7 != f {
		goto e
	}
	cu = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(cu)+44)) = c
e:
	ag = *(*int32)(unsafe.Add(a, uint32(C)))
	if ag == 0 {
		goto p
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	a8 = cv + 1
	if a8 == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = a8
p:
	Fn1506(m, f, l1, aj)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto b
ai:
	G = 1
	aD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aD == 0 {
		u = G
		goto g
	}
	q = aD
aj:
	bP = *(*int32)(unsafe.Add(a, uint32(q)+4))
	switch bP - 1 {
	case 0:
		goto ak
	default:
	case 2, 3:
		goto q
	}
	aE = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if aE != 0 {
		q = aE
		goto aj
	}
	u = G
g:
	if u == 0 {
		goto b
	}
	goto d
G:
	at = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if (base.B2i32(13 < uint32(at))|int32(base.Ui32(int32(5629))>>(uint(at)%32)))&1 != 0 {
		goto al
	}
	if d == 0 {
		goto h
	}
	if c == 0 {
		goto h
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bs = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if br != bs {
		goto h
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bt == 9 {
		goto am
	}
	D = d
an:
	if D == c {
		goto ao
	}
	au = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if au != 0 {
		D = au
		goto an
	}
h:
	E = 0
r:
	if E != 0 {
		goto ap
	}
	bv = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if d != bv {
		goto aq
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if int32(1)<<(uint(h)%32)&18842 != 0 {
		goto ar
	}
	av = 0
as:
	if av == 0 {
		goto at
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	switch F - 9 {
	case 0, 4:
		goto au
	default:
	}
av:
	if h == 14 {
		goto aw
	}
	if F != 13 {
		goto d
	}
ax:
	switch h - 1 {
	case 0:
		goto ay
	default:
		goto d
	case 10:
		goto ai
	case 13:
		goto az
	}
al:
	Fn1201(m, 3, 1)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto b
am:
	E = -1
	goto r
ao:
	E = -1
	goto r
ap:
	Fn1201(m, 3, 1)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto b
aq:
	Fn1201(m, 8, 1)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto b
ar:
	av = base.B2i32(uint32(h) <= 14)
	goto as
at:
	Fn1201(m, 3, 1)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto b
au:
	if uint32(h-3) <= 1 {
		goto aA
	}
	switch F - 9 {
	case 0, 4:
		goto ax
	default:
		goto av
	}
aA:
	Fn1200(m, 3, 8465006, 1)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto b
aw:
	Fn1200(m, 3, 8464900, 1)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto b
az:
	bE = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if f == bE {
		goto aB
	}
aC:
	Fn1200(m, 3, 8464793, 1)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto b
ay:
	if d == 0 {
		goto s
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aw == 0 {
		goto s
	}
	n = aw
aD:
	bA = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if bA == 1 {
		goto aE
	}
	ax = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if ax != 0 {
		n = ax
		goto aD
	}
s:
	ay = 0
aF:
	if ay != f {
		goto aG
	}
	az = f
aH:
	o = *(*int32)(unsafe.Add(a, uint32(az)+24))
	if o != 0 {
		goto aI
	}
aJ:
	if base.B2i32(o != 0) == 0 {
		goto d
	}
	Fn1200(m, 3, 8464793, 1)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto b
aE:
	ay = n
	goto aF
aG:
	Fn1200(m, 3, 8464846, 1)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto b
aI:
	bC = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if bC != 14 {
		az = o
		goto aH
	}
	goto aJ
aB:
	aA = f
aK:
	p = *(*int32)(unsafe.Add(a, uint32(aA)+28))
	if p != 0 {
		goto aL
	}
aM:
	if base.B2i32(p != 0) == 0 {
		goto d
	}
	goto aC
aL:
	bF = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if bF != 1 {
		aA = p
		goto aK
	}
	goto aM
H:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
I:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
J:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
K:
	Fn1201(m, 3, l)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	Fn1200(m, 3, t, 1)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	u = 0
	goto g
q:
	t = 8465006
	goto f
ak:
	aF = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if aF != 0 {
		goto aN
	}
aO:
	aH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aH == 0 {
		goto aP
	}
	r = aH
aQ:
	if r != f {
		goto aR
	}
aS:
	aI = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if aI != 0 {
		r = aI
		goto aQ
	}
aP:
	aJ = f
aT:
	s = *(*int32)(unsafe.Add(a, uint32(aJ)+24))
	if s != 0 {
		goto aU
	}
aV:
	if base.B2i32(s != 0) == 0 {
		u = G
		goto g
	}
	t = 8464793
	goto f
aW:
	t = 8464846
	goto f
aN:
	H = aF
aX:
	bQ = *(*int32)(unsafe.Add(a, uint32(H)+4))
	switch bQ - 1 {
	case 0:
		goto aW
	default:
	case 2, 3:
		goto q
	}
	aG = *(*int32)(unsafe.Add(a, uint32(H)+24))
	if aG != 0 {
		H = aG
		goto aX
	}
	goto aO
aY:
	t = 8464846
	goto f
aR:
	bR = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if bR == 1 {
		goto aY
	}
	goto aS
aU:
	bS = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if bS != 14 {
		aJ = s
		goto aT
	}
	goto aV
L:
	bX = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if bX == 0 {
		*(*int32)(unsafe.Add(a, uint32(I)+4)) = b
		bY = *(*int32)(unsafe.Add(a, uint32(b)+20))
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = bY + 1
		goto M
	}
	aP = 0
	goto Q
O:
	L = aM
aZ:
	N = Fn1500(m, L)
	a = m.M
	if N == 0 {
		goto t
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if b2 != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = b
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b3 + 1
t:
	aN = *(*int32)(unsafe.Add(a, uint32(L)+24))
	if aN != 0 {
		L = aN
		goto aZ
	}
	goto P
R:
	b4 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if b4 == 0 {
		*(*int32)(unsafe.Add(a, uint32(P)+4)) = b
		b5 = *(*int32)(unsafe.Add(a, uint32(b)+20))
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = b5 + 1
		goto S
	}
	aU = 0
	goto W
U:
	S = aR
a0:
	T = Fn1500(m, S)
	a = m.M
	if T == 0 {
		goto u
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if b9 != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = b
	ca = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ca + 1
u:
	aS = *(*int32)(unsafe.Add(a, uint32(S)+24))
	if aS != 0 {
		S = aS
		goto a0
	}
	goto V
n:
	X = Fn1500(m, j)
	a = m.M
	if X != 0 {
		goto a1
	}
a2:
	Y = 1
	cf = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if cf != Y {
		ac = Y
		goto v
	}
	aY = *(*int32)(unsafe.Add(a, uint32(j)+44))
	if aY == 0 {
		ac = Y
		goto v
	}
	y = aY
a3:
	Z = Fn1500(m, y)
	a = m.M
	if Z == 0 {
		goto w
	}
	cg = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if cg != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = b
	ch = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ch + 1
w:
	aZ = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if aZ != 0 {
		goto a4
	}
a5:
	a1 = *(*int32)(unsafe.Add(a, uint32(y)+24))
	if a1 != 0 {
		y = a1
		goto a3
	}
	ac = 1
v:
	a2 = ac
a6:
	if a2 != 0 {
		x = j
		goto X
	}
	goto c
Y:
	aV = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if aV != 0 {
		j = aV
		goto n
	}
	goto Z
a1:
	cd = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if cd == 0 {
		*(*int32)(unsafe.Add(a, uint32(X)+4)) = b
		ce = *(*int32)(unsafe.Add(a, uint32(b)+20))
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = ce + 1
		goto a2
	}
	a2 = 0
	goto a6
a4:
	aa = aZ
a7:
	ab = Fn1500(m, aa)
	a = m.M
	if ab == 0 {
		goto x
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if ci != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = b
	cj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cj + 1
x:
	a0 = *(*int32)(unsafe.Add(a, uint32(aa)+24))
	if a0 != 0 {
		aa = a0
		goto a7
	}
	goto a5
ab:
	ad = *(*int32)(unsafe.Add(a, uint32(f)+24))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+28))
	Fn12449(m, f)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ae == 0 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+24)) = g
a9:
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = ae
	if ad == 0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = ad
bb:
	z = g
bc:
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = d
	if z == k {
		goto bd
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(z)+24))
	if a3 != 0 {
		z = a3
		goto bc
	}
bd:
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	if l2&1 != 0 {
		goto e
	}
	cm = *(*int32)(unsafe.Add(a, uint32(d)+32))
	Fn1547(m, cm, g, k)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	goto e
a8:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	goto a9
ba:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = k
	goto bb
ac:
	a7 = 0
	goto ag
ad:
	A = a4
be:
	co = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if co == 14 {
		a6 = A
		goto af
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(A)+24))
	if a5 != 0 {
		A = a5
		goto be
	}
	goto ae
ah:
	cs = *(*int32)(unsafe.Add(a, uint32(d)+32))
	Fn1546(m, cs, c)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto o
	goto o
}
func Fn1895(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Q, aK, f, aL, aM, aN, aO, aP, aQ, e, aR, c, aS, R, A, aT int32
	var aU, d, S, aV, aW, w, aX, aY, aZ, x, h, B, i, T, g, C int32
	var j, k, D, U, a0, a1, a2, V, a3, a4, W, a5, X, a6, a7, a8 int32
	var l, E, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm int32
	var bn, bo, bp, bq, br, bs, bt, bu, bv, Y, bw, Z, F, bx, b, y int32
	var z, aa, G, ab, ac, ad, by, bz, bA, bB, ae, bC, af, bD, bE, bF int32
	var bG, ag, bH, bI, ah, bJ, ai, bK, aj, bL, bM, n, H, o, bN, bO int32
	var ak, al, bP, bQ, bR, bS, am, bT, an, bU, bV, bW, bX, ao, bY, bZ int32
	var ap, b0, aq, b1, ar, b2, b3, p, I, J, q, r, b4, as, s, at int32
	var K, b5, au, av, L, t, aw, b6, N, b7, b8, O, ax, ay, b9, u int32
	var az, aA, ca, cb, cc, cd, aB, ce, aC, cf, cg, ch, ci, aD, cj, ck int32
	var aE, cl, aF, cm, aG, cn, co, v, P, aH, cp, cq, cr, cs, ct, cu int32
	var cv, cw, aI, cx, cy, aJ int32
	_ = a0
	Q = 0
	aK = m.G0
	f = aK - 32
	m.G0 = f
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = Q
	aM = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f + 24
	*(*int32)(unsafe.Add(a, uint32(f))) = f + 28
	aN = Fn9560(m, aL, 9286306, f)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN != -1 {
		goto l
	}
m:
	m.G0 = f + 32
	return
a:
	return
l:
	aP = *(*int32)(unsafe.Add(a, uint32(f)+28))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	e = *(*int32)(unsafe.Add(a, uint32(aQ-8)))
	aR = *(*int32)(unsafe.Add(a, uint32(f)+24))
	c = Fn1893(m, aR)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if c != 0 {
		goto n
	}
	aJ = 2
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aJ
	goto m
n:
	R = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[33])))
	A = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[34])))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[35])))
	if aT != 0 {
		goto p
	}
q:
	aU = m.G0
	d = aU - 30368
	m.G0 = d
	S = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[36])))
	aV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[35])))
	if aV != 0 {
		goto r
	}
	h = e
	B = Q
s:
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if i < 3 {
		g = 1
		goto b
	}
	if uint32(i) < 5 {
		g = 2
		goto b
	}
	if uint32(i) < 9 {
		g = 3
		goto b
	}
	if uint32(i) < 17 {
		g = 4
		goto b
	}
	if uint32(i) < 33 {
		g = 5
		goto b
	}
	if uint32(i) < 65 {
		g = 6
		goto b
	}
	if uint32(i) < 129 {
		g = 7
		goto b
	}
	if uint32(i) < 257 {
		goto t
	}
	T = 0
u:
	g = T
b:
	C = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[37])))
	j = *(*int32)(unsafe.Add(a, uint32(h)+8))
	k = *(*int32)(unsafe.Add(a, uint32(h)+4))
	D = 0
	base.MemoryFill(m, d+36, D, int32(30332))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[38]))) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = S
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = j * k
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	if C < D {
		goto v
	}
	U = 9004324
w:
	a0 = Fn2052(m, U, 6, c)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	Fn2043(m, k&255, c)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	V = int32(uint32(k) >> 8)
	Fn2043(m, V&255, c)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	Fn2043(m, j&255, c)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	W = int32(uint32(j) >> 8)
	Fn2043(m, W&255, c)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	X = g - 1
	Fn2043(m, (X<<4|X|128)&255, c)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	Fn2043(m, 0, c)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	Fn2043(m, 0, c)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	l = h + 2064
	E = 1
x:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l-2048))))
	Fn2043(m, a9, c)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l-1024))))
	Fn2043(m, bb, c)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	Fn2043(m, bd, c)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if int32(uint32(E)>>(uint(g)%32)) == 0 {
		l = l + 4
		E = E + 1
		goto x
	}
	if 0 <= C {
		goto y
	}
z:
	Fn2043(m, 44, c)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	Fn2043(m, 0, c)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	Fn2043(m, 0, c)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	Fn2043(m, 0, c)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	Fn2043(m, 0, c)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	Fn2043(m, k&255, c)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	Fn2043(m, V&255, c)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	Fn2043(m, j&255, c)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	Fn2043(m, W&255, c)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if S != 0 {
		goto A
	}
	Y = 0
B:
	Fn2043(m, Y, c)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	Z = 2
	if uint32(g) <= uint32(Z) {
		goto C
	}
	F = g
D:
	Fn2043(m, F, c)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	b = d + 8
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[39]))) = c
	y = 1
	z = F + y
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[40]))) = z
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[38]))) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[41]))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[42]))) = aa
	G = y << (uint(z-y) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[43]))) = G
	ab = -1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = int32(int64(ab<<(uint(z)%32)) ^ int64(ab))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[44]))) = int32(int64(G) + int64(y))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[45]))) = int32(int64(G) + int64(int32(2)))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ac == aa {
		goto E
	}
	ad = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ac - ad
	by = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bA = Fn2117(m, h, by, bz)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ae = bB + ad
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ae
	bC = *(*int32)(unsafe.Add(a, uint32(b)))
	if ae != bC {
		goto c
	}
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = af
	bD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bD == af {
		goto F
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+20))
	switch bF {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto I
	case 3:
		goto J
	default:
	}
c:
	H = bA
K:
	o = d + 44
	base.MemoryFill(m, o, int32(255), int32(20012))
	bN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[43])))
	Fn1997(m, bN, b)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ak == 0 {
		goto L
	}
	al = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ak - al
	bP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bR = Fn2117(m, h, bP, bQ)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(b)+8))
	am = bS + al
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = am
	bT = *(*int32)(unsafe.Add(a, uint32(b)))
	if am != bT {
		goto d
	}
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an
	bU = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bU == an {
		goto M
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b)+20))
	switch bW {
	case 0:
		goto N
	case 1:
		goto O
	case 2:
		goto P
	case 3:
		goto Q
	default:
	}
d:
	I = bR
R:
	if I != -1 {
		goto S
	}
	aH = H
T:
	Fn1997(m, aH, b)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[46]))) = cq + 1
	cr = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[44])))
	Fn1997(m, cr, b)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	Fn2043(m, 0, c)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	Fn2043(m, 59, c)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if B == 0 {
		goto j
	}
	Fn2108(m, B)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
j:
	m.G0 = d + 30368
	cw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[35])))
	if cw != 0 {
		goto U
	}
V:
	cx = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.T0[cx].(func(*base.Module, int32))(m, c)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	aJ = 3
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[34]))) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[33]))) = 0
	goto q
r:
	aW = m.G0
	w = aW - 16
	m.G0 = w
	aX = Fn2091(m, e, 1, 256, w+12)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(w)+12))
	m.G0 = w + 16
	if aX != 0 {
		goto W
	}
	x = 0
X:
	if x == 0 {
		goto j
	}
	h = x
	B = x
	goto s
W:
	x = aZ
	goto X
t:
	T = 8
	goto u
v:
	U = 9004331
	goto w
y:
	Fn2043(m, 33, c)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	Fn2043(m, 249, c)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	Fn2043(m, 4, c)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	Fn2043(m, 1, c)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	Fn2043(m, 0, c)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	Fn2043(m, 0, c)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	Fn2043(m, C&255, c)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	Fn2043(m, 0, c)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto z
A:
	Y = 64
	goto B
C:
	F = Z
	goto D
E:
	H = -1
	goto K
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	goto c
F:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = bE + 1
	goto e
J:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = bM + 2
	goto e
I:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aj = bK + 4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aj
	bL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aj < bL {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3
	n = 1
	goto e
H:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ah = bI + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ah
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ah < bJ {
		goto c
	}
	ai = 2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ai
	n = ai
	goto e
G:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ag = bG + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ag
	bH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ag < bH {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	n = 4
	goto e
L:
	I = -1
	goto R
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	goto d
M:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = bV + 1
	goto f
Q:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = b3 + 2
	goto f
P:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = b1 + 4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ar
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ar < b2 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3
	p = 1
	goto f
O:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ap = bZ + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ap
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ap < b0 {
		goto d
	}
	aq = 2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aq
	p = aq
	goto f
N:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ao = bX + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao
	bY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ao < bY {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	p = 4
	goto f
S:
	J = d + 20056
	q = H
	r = I
Y:
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[38]))) = b4 + 1
	as = r << 4
	s = as ^ q
	at = *(*int32)(unsafe.Add(a, uint32(o+s<<2)))
	K = r<<12 + q
	if at == K {
		goto Z
	}
	if 0 <= at {
		goto aa
	}
	N = s
ab:
	Fn1997(m, q, b)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[46]))) = b8 + 1
	O = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[45])))
	if O <= 4095 {
		goto ac
	}
	base.MemoryFill(m, o, int32(255), int32(20012))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[41]))) = 1
	ay = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[45]))) = ay + 2
	Fn1997(m, ay, b)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	u = r
i:
	az = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if az == 0 {
		goto ad
	}
	aA = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = az - aA
	ca = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cc = Fn2117(m, h, ca, cb)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aB = cd + aA
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aB
	ce = *(*int32)(unsafe.Add(a, uint32(b)))
	if aB != ce {
		goto g
	}
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aC
	cf = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if cf == aC {
		goto ae
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b)+20))
	switch ch {
	case 0:
		goto af
	case 1:
		goto ag
	case 2:
		goto ah
	case 3:
		goto ai
	default:
	}
g:
	P = cc
aj:
	if P != -1 {
		q = u
		r = P
		goto Y
	}
	aH = u
	goto T
Z:
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(J+s<<1))))
	u = b5
	goto i
aa:
	if q == as {
		goto ak
	}
	au = s - 5003
al:
	av = s
am:
	L = av + au
	if L < 0 {
		goto an
	}
	t = L
ao:
	aw = *(*int32)(unsafe.Add(a, uint32(o+t<<2)))
	if K == aw {
		goto ap
	}
	if 0 < aw {
		av = t
		goto am
	}
	N = t
	goto ab
ak:
	au = -1
	goto al
an:
	t = L + 5003
	goto ao
ap:
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(J+t<<1))))
	u = b6
	goto i
ac:
	ax = 1
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[45]))) = O + ax
	*(*uint16)(unsafe.Add(a, uint32(J+N<<(uint(ax)%32)))) = uint16(O)
	*(*int32)(unsafe.Add(a, uint32(o+N<<2))) = K
	u = r
	goto i
ad:
	P = -1
	goto aj
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	goto g
ae:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+12))
	v = cg + 1
	goto h
ai:
	co = *(*int32)(unsafe.Add(a, uint32(b)+12))
	v = co + 2
	goto h
ah:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aG = cm + 4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aG
	cn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aG < cn {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3
	v = 1
	goto h
ag:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aE = ck + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aE
	cl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aE < cl {
		goto g
	}
	aF = 2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aF
	v = aF
	goto h
af:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aD = ci + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aD
	cj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aD < cj {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	v = 4
	goto h
U:
	if A == 3 {
		goto k
	}
	if 3 < uint32(A) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[34]))) = A
	if uint32(R) <= 10 {
		goto aq
	}
	aI = 0
ar:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[33]))) = aI
k:
	goto V
aq:
	aI = R
	goto ar
}
func Fn2836(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var W, X, Y, Z, aa, i, ab, o, ac, w, ad, x, b, ae, af, ag int32
	var ah, f, ai, aj, e, ak, y, z, al, am, an, A, ao, B, C, ap int32
	var aq, ar, as, at, au, av, aw, p, ax, ay, az, aA, D, aB, aC, aD int32
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, E, F, aO, g, aP, aQ int32
	var j, aR, aS, aT, G, aU, aV, H, aW, aX, aY, aZ, a0, a1, I, q int32
	var a2, a3, c, a4, k, a5, r, s, a6, d, a7, a8, a9, ba, bb, bc int32
	var J, K, L, N, bd, be, bf, bg, O, bh, bi, P, bj, bk, Q, bl int32
	var bm, bn, t, bo, R, bp, bq, br, bs, h, bt, bu, bv, bw, bx, S int32
	var by, l, n, bz, T, bA, bB, bC, U, bD int32
	var u, v, V int64
	_, _, _, _, _, _, _ = as, av, aE, aH, aS, aW, bv
	W = m.G0
	m.G0 = W - 32
	X = m.G0
	if X < 0 {
		goto o
	}
	Fn2371(m, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if Z != 0 {
		goto p
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn2371(m, i-16)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	o = i - 8
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	if ac != 0 {
		goto q
	}
	x = 0
	b = i - 12
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	if x < ae {
		h = x
		goto c
	}
	af = *(*int32)(unsafe.Add(a, _consts[47]))
	if af == 2 {
		goto f
	}
	ag = Fn26496(m, 25705392)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto f
	}
	f = Fn25405(m, 152)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if f != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, _consts[48])) = f
	e = Fn25405(m, 152)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if e == 0 {
		goto t
	}
	v = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = v
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(ao)
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 4294967321
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = v
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e + 52
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 24307056
	*(*int32)(unsafe.Add(a, uint32(e))) = 24307000
	*(*int32)(unsafe.Add(a, _consts[49])) = e
	B = *(*int32)(unsafe.Add(a, _consts[48]))
	if B != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 7
	C = e
v:
	ap = Fn26540(m, C)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Fn24872(m, ap)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, _consts[49])) = 0
h:
	aM = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[50])) = aM
	Fn26497(m, 25705392)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
w:
	F = 0
	aO = *(*int32)(unsafe.Add(a, uint32(b)))
	if F < aO {
		h = F
		goto c
	}
	g = Fn25405(m, 28)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if g == 0 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(g)+20)) = 3458764513820540928
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = 23942452
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = 281471625854447
	aQ = *(*int32)(unsafe.Add(a, uint32(b)))
	if 0 < aQ {
		goto i
	}
	j = Fn25405(m, 152)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if j != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = j
	G = Fn25416(m, 9355702)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = G
	aV = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if G != 0 {
		goto A
	}
	H = 0
B:
	if H == 0 {
		goto C
	}
	aW = Fn26581(m, j)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
i:
	aY = *(*int32)(unsafe.Add(a, uint32(b)))
	if 0 < aY {
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[51]))
	if aZ == 2 {
		goto j
	}
	a0 = Fn26496(m, 25705408)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		goto j
	}
	I = 0
	q = Fn26350(m, I, 8429784, 8548343, 17130, I, b)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 0 < a3 {
		goto e
	}
	c = Fn25405(m, 32)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if c != 0 {
		goto D
	}
	P = 0
	*(*int32)(unsafe.Add(a, _consts[52])) = P
	bj = *(*int32)(unsafe.Add(a, uint32(b)))
	if P < bj {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 7
e:
	bl = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[53])) = bl
	Fn26497(m, 25705408)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
E:
	bn = *(*int32)(unsafe.Add(a, uint32(b)))
	if 0 < bn {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, _consts[52]))
	bo = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = bo + 1
	R = t
F:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = R
	bp = *(*int32)(unsafe.Add(a, uint32(b)))
	if 0 < bp {
		goto G
	}
	h = g
c:
	*(*int32)(unsafe.Add(a, uint32(o))) = h
	bt = *(*int32)(unsafe.Add(a, uint32(b)))
	if 0 < bt {
		goto H
	}
	S = h
I:
	by = m.G0
	l = by - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 0
	n = Fn25038(m, S, l+12)
	a = m.M
	if n != 0 {
		goto J
	}
K:
	m.G0 = l + 16
	T = Fn25405(m, 168)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if T == 0 {
		goto L
	}
	bB = Fn25042(m, T)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	U = bB
M:
	*(*int32)(unsafe.Add(a, uint32(i-4))) = U
l:
	bD = m.G0
	m.G0 = bD + 32
	return
o:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
p:
	Fn9523(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto l
q:
	w = 0
	Fn11869(m, w, 8905549, w)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto l
f:
	E = *(*int32)(unsafe.Add(a, _consts[50]))
	if E <= 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	h = 0
	goto c
r:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = u
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(aj)
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = 4294967321
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = u
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f + 52
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 24307056
	*(*int32)(unsafe.Add(a, uint32(f))) = 24307000
	goto s
u:
	as = Fn26614(m, B, 28673, 10, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, _consts[49]))
	av = Fn26614(m, au, 28673, 11, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[48]))
	ax = *(*int32)(unsafe.Add(a, uint32(b)))
	if 0 < ax {
		goto N
	}
	aE = Fn26581(m, p)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, _consts[49]))
	aH = Fn26581(m, aG)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = Fn25623(m, b)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = aJ
	Fn24923(m, 3, 17129)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto h
t:
	*(*int32)(unsafe.Add(a, uint32(b))) = 7
	y = 0
	*(*int32)(unsafe.Add(a, _consts[49])) = y
	z = *(*int32)(unsafe.Add(a, _consts[48]))
	if z == y {
		goto g
	}
	al = Fn26540(m, z)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn24872(m, al)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[48])) = 0
	A = *(*int32)(unsafe.Add(a, _consts[49]))
	if A != 0 {
		C = A
		goto v
	}
	goto g
N:
	if p != 0 {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, _consts[48])) = 0
	D = *(*int32)(unsafe.Add(a, _consts[49]))
	if D != 0 {
		goto Q
	}
R:
	*(*int32)(unsafe.Add(a, _consts[49])) = 0
	goto h
O:
	ay = Fn26540(m, p)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn24872(m, ay)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto P
Q:
	aB = Fn26540(m, D)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Fn24872(m, aB)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto R
x:
	*(*int32)(unsafe.Add(a, uint32(b))) = 7
	h = 0
	goto c
y:
	aS = Fn26529(m, j, 0, 1114111)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto z
A:
	H = aV
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(b))) = 7
	goto i
d:
	R = 0
	goto F
k:
	*(*int32)(unsafe.Add(a, _consts[52])) = 0
	goto e
j:
	Q = *(*int32)(unsafe.Add(a, _consts[53]))
	if Q <= 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	goto d
S:
	Fn24923(m, 4, 17131)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto e
D:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	V = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = V
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = V
	a5 = *(*int32)(unsafe.Add(a, uint32(b)))
	if k < a5 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	r = 0
	if q == r {
		d = r
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if s == 0 {
		d = r
		goto n
	}
	a6 = Fn26336(m, s)
	a = m.M
	d = a6 + s
n:
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	a7 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 0 < a7 {
		goto b
	}
	if d == 0 {
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a8 != 944111087 {
		goto b
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if a9 != 2 {
		goto b
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if ba != 0 {
		goto b
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if bb != 0 {
		goto b
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	if bc == 0 {
		goto T
	}
b:
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	N = 0
U:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = N
m:
	*(*int32)(unsafe.Add(a, _consts[52])) = c
	bd = *(*int32)(unsafe.Add(a, uint32(b)))
	if bd <= 0 {
		goto S
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if be != 0 {
		goto V
	}
W:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if O != 0 {
		goto X
	}
Y:
	Fn24872(m, c)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto k
T:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if J != 0 {
		goto Z
	}
aa:
	K = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if K != 0 {
		goto ab
	}
ac:
	L = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if L == 0 {
		goto m
	}
	N = d + L
	goto U
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d + J
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d + K
	goto ac
V:
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn25407(m, bf)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto W
X:
	Fn26356(m, O)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto Y
G:
	bq = *(*int32)(unsafe.Add(a, uint32(g)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	m.T0[br].(func(*base.Module, int32))(m, g)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	h = 0
	goto c
H:
	bu = *(*int32)(unsafe.Add(a, _consts[55]))
	bv = Fn9980(m, bu, 8604780, 0)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(o)))
	S = bx
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 805306368
	bz = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bz | 16
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(b))) = 7
	U = 0
	goto M
}
func Fn3451(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aI, W, aJ, aK, aL, b, aM, X, y, Y, e, z, Z, l, aN, aa int32
	var aO, ab, A, ac, aP, c, aQ, ad, aR, B, aS, ae, aT, aU, aV, aW int32
	var af, C, ag, ah, f, D, ai, n, aX, aj, aY, E, ak, o, d, p int32
	var g, h, F, al, q, aZ, am, a0, G, an, i, H, ao, r, a1, ap int32
	var a2, I, aq, ar, s, as, J, a3, at, au, a4, av, a5, aw, a6, a7 int32
	var a8, ax, K, ay, j, L, az, t, a9, aA, ba, aB, N, u, aC, O int32
	var aD, v, bb, w, bc, bd, be, bf, P, Q, bg, R, S, aE, T, k int32
	var U, aF, x, bh, aG, bi, V, aH int32
	_ = a3
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	W = *(*int32)(unsafe.Add(a, uint32(aI)+28))
	aJ = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if aJ != 0 {
		goto b
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if aK != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = l1
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aL
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = l1
	if l1 == l2 {
		goto d
	}
	b = l1
e:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch aM {
	case 0:
		goto f
	default:
		P = b
	case 13:
		goto g
	case 38:
		goto h
	case 39:
		goto i
	}
c:
	Q = P + 1
	if Q != l2 {
		b = Q
		goto e
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	R = Q
	S = bg
j:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	k = R - S
	if uint32(aE) < uint32(T+k) {
		goto k
	}
	V = T
	aH = S
l:
	if k != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = k + V
	return R
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	return l2
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	return l2
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	return l2
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	return l2
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	return l2
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	return l2
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	return l2
d:
	R = l1
	S = l1
	goto j
f:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if a4 == 1 {
		goto v
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	j = b - ay
	if uint32(ax) < uint32(K+j) {
		goto w
	}
	aB = ay
	N = K
x:
	if j != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = b + 1
	u = j + N
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = u
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(aC) < uint32(u+3) {
		goto A
	}
	w = u
B:
	bc = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	*(*uint8)(unsafe.Add(a, uint32(w)+2)) = uint8(bc)
	bd = int32(*(*uint16)(unsafe.Add(a, _consts[57])))
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(bd)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = w + 3
	be = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3114(m, be, b, 45)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	P = b
	goto c
g:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	g = b + 1
	if uint32(l2) <= uint32(g) {
		goto C
	}
	i = g - p
	if uint32(o) < uint32(d+i) {
		goto D
	}
	I = d
	aq = p
E:
	if i != 0 {
		goto F
	}
G:
	ar = I + i
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ar
	s = 10
	*(*uint8)(unsafe.Add(a, uint32(ar-1))) = uint8(s)
	as = b + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = as
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	a3 = base.B2i32(J == s)
	if J == s {
		goto H
	}
	at = g
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = at
	if J == s {
		goto J
	}
	au = b
K:
	P = au
	goto c
h:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ag = b + 1
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	f = ag - ah
	if uint32(af) < uint32(C+f) {
		goto L
	}
	E = C
	ak = ah
M:
	if f != 0 {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 2586
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2602
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = f + E
	return ag
i:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	e = b - Y
	if uint32(X) < uint32(y+e) {
		goto P
	}
	ab = Y
	A = y
Q:
	if e != 0 {
		goto R
	}
S:
	ac = e + A
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ac
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	c = *(*int32)(unsafe.Add(a, uint32(aP)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ad = ac - aQ
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ad
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	B = Fn2981(m, aR, ad+1)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = B
	if B == 0 {
		goto T
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ae != 0 {
		goto U
	}
V:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aW = 0
	*(*uint8)(unsafe.Add(a, uint32(aU+aV))) = uint8(aW)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2601
	return b + 1
P:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Z = e + X - z + 4096
	l = Fn3530(m, z, Z)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = l
	if l == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = l + Z
	aa = l + (y - z)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aa
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	ab = aO
	A = aa
	goto Q
a:
	return 0
R:
	base.MemoryCopy(m, A, ab, e)
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	return l2
U:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	base.MemoryCopy(m, B, aT, ae)
	goto V
L:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ai = f + af - D + 4096
	n = Fn3530(m, D, ai)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = n
	if n == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = n + ai
	aj = n + (C - D)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aj
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	E = aj
	ak = aY
	goto M
N:
	base.MemoryCopy(m, E, ak, f)
	goto O
C:
	h = b - p
	if uint32(o) < uint32(d+h) {
		goto W
	}
	G = d
	an = p
X:
	if h != 0 {
		goto Y
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 2586
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2521
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = h + G
	return g
W:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	al = h + o - F + 4096
	q = Fn3530(m, F, al)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = q
	if q == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = q + al
	am = q + (d - F)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = am
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	G = am
	an = a0
	goto X
Y:
	base.MemoryCopy(m, G, an, h)
	goto Z
D:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ao = i + o - H + 4096
	r = Fn3530(m, H, ao)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = r
	if r == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = r + ao
	ap = r + (d - H)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ap
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	I = ap
	aq = a2
	goto E
F:
	base.MemoryCopy(m, I, aq, i)
	goto G
H:
	at = as
	goto I
J:
	au = g
	goto K
v:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aw = *(*int32)(unsafe.Add(a, uint32(a5)+28))
	a6 = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	if a6 != 0 {
		goto aa
	}
ab:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3114(m, a7, av, 16)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	return l2
aa:
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = av
	goto ab
w:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	az = j + ax - L + 4096
	t = Fn3530(m, L, az)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = t
	if t == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = t + az
	aA = t + (K - L)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aA
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aB = ba
	N = aA
	goto x
y:
	base.MemoryCopy(m, N, aB, j)
	goto z
A:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aD = aC - O + 4099
	v = Fn3530(m, O, aD)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = v
	if v == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = v + aD
	w = v + (u - O)
	goto B
k:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aF = k + aE - U + 4096
	x = Fn3530(m, U, aF)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = x
	if x == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = x + aF
	aG = x + (T - U)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aG
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	V = aG
	aH = bi
	goto l
m:
	base.MemoryCopy(m, V, aH, k)
	goto n
}
func Fn4286(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, k, l, n, o, p, q, d, r, s, t, u, v, w, x int32
	var y, z, A, e, B, C, D, E, F, G, H, I, J, K, L, N int32
	var f, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac int32
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int32
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, g, aU, aV, aW, aX int32
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd int32
	var h, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, i int32
	var bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, j, bG int32
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW int32
	var bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7 int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = r, t, v, x, z, B, D, F, H, J, L, O, Q, S, U, W
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Y, aa, ac, ae, ag, ai, ak, am, ao, aq, as, au, aw, ay, aA, aC
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aE, aG, aI, aK, aM, aO, aQ, aS, aU, aW, aY, a0, a2, a4, a6, a8
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ba, bc, be, bg, bi, bk, bm, bo, bq, bs, bu, bw, by, bA, bC, bE
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = bG, bI, bK, bM, bO, bQ, bS, bU, bW, bY, b0, b2, b4, b6
	c = 0
	b = Fn9968(m, 8513979, c, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn9969(m, b, 8775668, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn9969(m, b, 8908139, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn9969(m, b, 8472859, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn9969(m, b, 8393381, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn9969(m, b, 8879757, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = b
	d = 1
	r = Fn9949(m, 9097759, 7, d, d, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn9949(m, 9124608, 9, 2, 1, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = Fn9949(m, 9073415, 7, 3205, 1, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn9949(m, 9082358, 7, 0, 1, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn9949(m, 9053024, 7, 3206, 1, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = 1
	B = Fn9949(m, 9063418, 6, e, e, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn9949(m, 9022939, 6, 2, 1, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn9949(m, 9025898, 7, 3, 1, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn9949(m, 9081250, 6, 4, 1, l1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = Fn9949(m, 9065979, 7, 5, 1, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn9949(m, 9021324, 7, 6, 1, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	f = 6
	O = Fn9949(m, 9022090, f, f, 1, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn9949(m, 9037153, 6, 7, 1, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = Fn9949(m, 9108073, 6, 8, 1, l1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn9949(m, 9081242, 7, 9, 1, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = Fn9949(m, 9201256, 7, 10, 1, l1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = Fn9949(m, 9017007, 7, 11, 1, l1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = Fn9949(m, 9190086, 7, 12, 1, l1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = Fn9949(m, 9108059, 7, 13, 1, l1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = Fn9949(m, 9076103, 7, 14, 1, l1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn9949(m, 9076150, 7, 15, 1, l1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn9949(m, 9025850, 9, 16, 1, l1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = Fn9949(m, 9119793, 7, 17, 1, l1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = Fn9949(m, 9022680, 7, 18, 1, l1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = Fn9949(m, 9063815, 7, 19, 1, l1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = Fn9949(m, 9063482, 7, 20, 1, l1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = Fn9949(m, 9072865, 7, 21, 1, l1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = Fn9949(m, 9017237, 7, 22, 1, l1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = Fn9949(m, 9093315, 6, 23, 1, l1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = Fn9949(m, 9017229, 7, 24, 1, l1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = Fn9949(m, 9006549, 7, 25, 1, l1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = Fn9949(m, 9076093, 9, 26, 1, l1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = Fn9949(m, 9098956, 7, 27, 1, l1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = Fn9949(m, 9092901, 8, 28, 1, l1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = Fn9949(m, 9081212, 7, 29, 1, l1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = Fn9949(m, 9066722, 5, 29, 1, l1)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = Fn9949(m, 9052060, 6, 30, 1, l1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = Fn9949(m, 9036662, 6, 31, 1, l1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = Fn9949(m, 9011767, 7, 31, 1, l1)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = Fn9949(m, 9086224, 9, 0, 1, l1)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	g = 1
	aU = Fn9949(m, 9086245, 11, g, g, l1)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = Fn9949(m, 9084931, 11, 2, 1, l1)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = Fn9949(m, 9058885, 7, 0, 1, l1)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = Fn9949(m, 9082484, 9, 128, 1, l1)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = Fn9949(m, 9103306, 8, -1, 1, l1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = Fn9949(m, 9059444, 8, -2, 1, l1)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = Fn9949(m, 9062407, 8, -3, 1, l1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = Fn9949(m, 9066744, 10, -4, 1, l1)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = Fn9949(m, 9066719, 8, -5, 1, l1)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = Fn9949(m, 9081233, 8, -6, 1, l1)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	h = 1
	be = Fn9949(m, 9121963, 10, h, h, l1)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = Fn9949(m, 9123516, 10, 2, 1, l1)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = Fn9949(m, 9123351, 10, 3, 1, l1)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = Fn9949(m, 9123306, 11, 4, 1, l1)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = Fn9949(m, 9123269, 11, 5, 1, l1)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = Fn9949(m, 9121603, 13, 6, 1, l1)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = Fn9949(m, 9052498, 11, 27, 1, l1)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	i = 12
	bs = Fn9949(m, 9119780, i, i, 1, l1)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = Fn9949(m, 9082791, 12, 28, 1, l1)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = Fn9949(m, 9073390, 12, 6, 1, l1)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = Fn9949(m, 9092870, 11, 71, 1, l1)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = Fn9949(m, 9050548, 12, 2, 1, l1)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = Fn9949(m, 9076167, 11, 63, 1, l1)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = Fn9949(m, 9076954, 12, 48, 1, l1)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	j = 1
	bG = Fn9949(m, 9097913, 11, j, j, l1)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = Fn9949(m, 9025301, 12, 21, 1, l1)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = Fn9949(m, 9066728, 9, 29, 1, l1)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = Fn9949(m, 9057230, 12, 31, 1, l1)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = Fn9949(m, 9064108, 11, 32, 1, l1)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = Fn9949(m, 9112182, 12, 33, 1, l1)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = Fn9949(m, 9094274, 18, 37, 1, l1)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = Fn9949(m, 9112169, 12, 41, 1, l1)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = Fn9949(m, 9023197, 12, 44, 1, l1)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = Fn9949(m, 9127565, 13, 45, 1, l1)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = Fn9949(m, 9057216, 13, 54, 1, l1)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = Fn9949(m, 9007315, 13, 74, 1, l1)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = Fn9949(m, 9126056, 12, 51, 1, l1)
	a = m.M
	b5 = m.ExcPending
	if b5 == 0 {
		b6 = 25646880
		b7 = *(*int32)(unsafe.Add(a, _consts[59]))
		*(*int32)(unsafe.Add(a, _consts[60])) = b7
		*(*int32)(unsafe.Add(a, _consts[59])) = 3207
		return 0
	}
a:
	return 0
}
func Fn4348(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, a6, b, d, Z, aa, C, a7, a8, a9, ba, bb, bc, D, ab, ac int32
	var bd, ad, ae, be, bf, E, af, c, F, bg, ag, r, ah, bh, bi, bj int32
	var bk, bl, ai, i, aj, ak, G, bm, bn, bo, bp, bq, br, H, bs, I int32
	var J, bt, al, v, bu, bv, bw, bx, by, K, am, L, N, O, bz, bA int32
	var bB, an, w, ao, ap, bC, bD, bE, bF, bG, g, l, x, aq, y, j int32
	var ar, z, A, as, at, bH, au, av, aw, bI, ax, P, Q, ay, R, bJ int32
	var k, bK, az, s, aA, aB, S, aC, aD, aE, aF, aG, aH, aI, T, U int32
	var n, aJ, aK, aL, aM, aN, aO, bL, t, B, bM, aP, V, W, bN, bO int32
	var aQ, aR, bP, aS, aT, X, bQ, bR, bS, bT, bU, bV, Y, bW, aU, bX int32
	var e, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, f, aV, ca int32
	var cb, cc, aW, o, cd, aX, ce, aY, cf, aZ, u, cg, a0, ch, ci, cj int32
	var ck, cl, cm, a1, h, a2, cn, co, cp, cq, cr, cs, a3, a4, p int32
	var a5 int64
	q = 0
	a6 = m.G0
	b = a6 - 112
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == q {
		p = q
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if Z == 0 {
		p = q
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+48))
	if aa == 0 {
		p = q
		goto c
	}
	C = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, d, l1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if C == 0 {
		p = q
		goto c
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if a8&1 != 0 {
		goto i
	}
	bb = Fn9462(m)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	D = bb
j:
	ab = d + l1<<2 + 52
	*(*int32)(unsafe.Add(a, uint32(ab))) = D
	ac = 1
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	ad = bd & ac
	if ad != 0 {
		goto k
	}
	ae = 3241
l:
	Fn11252(m, D, 8, ae, ad)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	base.MemoryFill(m, b+4, int32(0), int32(92))
	bf = *(*int32)(unsafe.Add(a, _consts[61]))
	E = bf << 2
	af = *(*int32)(unsafe.Add(a, uint32(C)))
	if af == 0 {
		p = ac
		goto c
	}
	c = C
	F = af
m:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bg
	ag = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(ag)
	r = Fn27955(m, F)
	a = m.M
	ah = r&-8 + 24
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if bh&ag != 0 {
		goto n
	}
	bk = Fn9485(m, ah)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	ai = 22
	i = bk
o:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = r
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	ak = i + 16
	if r != 0 {
		goto p
	}
q:
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(r+ak))) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = G
	bm = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bm
	if E == G {
		H = aj
		goto e
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if bn&1 != 0 {
		goto r
	}
	bq = Fn9493(m, E, 1)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	H = bq
e:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	bs = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = base.B2i32(bs != -1)
	a5 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if a5 == 0 {
		goto s
	}
	I = base.I32_wrap_i64(a5) | 524288
t:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = I | 2048
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if J != 0 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
f:
	g = b + 4
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+3)) = uint8(l)
	*(*uint16)(unsafe.Add(a, uint32(g)+1)) = uint16(l)
	x = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if x == l {
		goto d
	}
	aq = 12
	y = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(aq) <= uint32(y) {
		goto v
	}
	j = y
w:
	if y == 0 {
		k = l
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if y != 1 {
		goto x
	}
	ay = ar
	R = l
y:
	bJ = *(*int32)(unsafe.Add(a, uint32(x+R*20)+8))
	*(*int32)(unsafe.Add(a, uint32(g))) = int32(int64(int32(uint32(bJ)>>19)&192<<(uint(R<<1+2)%32)) | int64(ay))
	k = j
g:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	if bK&64 == 0 {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(x+k*20)+8))
	if az&100663296 == 0 {
		goto d
	}
	if 11 < uint32(k) {
		goto d
	}
	s = int32(uint32(az)>>19) & 192
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	aB = (0 - j) & 3
	if aB != 0 {
		goto z
	}
	T = k
	U = aA
A:
	if 3 <= uint32(j-9) {
		goto B
	}
	aO = U
C:
	*(*int32)(unsafe.Add(a, uint32(g))) = aO
d:
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	t = Fn27955(m, bL)
	a = m.M
	B = Fn9485(m, t+1)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if t != 0 {
		goto D
	}
E:
	bP = 0
	*(*uint8)(unsafe.Add(a, uint32(B+t))) = uint8(bP)
	aS = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 13
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aT
	X = Fn11290(m, aS, B, t, b+96)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if X != 0 {
		goto F
	}
	aU = aT
G:
	Fn9438(m, B)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	bY = Fn27948(m, 8414724, e)
	a = m.M
	if bY == 0 {
		f = 22753664
		goto b
	}
	bZ = Fn27948(m, 8833405, e)
	a = m.M
	if bZ == 0 {
		f = 22753672
		goto b
	}
	b0 = Fn27948(m, 8414672, e)
	a = m.M
	if b0 == 0 {
		f = 22753680
		goto b
	}
	b1 = Fn27948(m, 8833356, e)
	a = m.M
	if b1 == 0 {
		f = 22753688
		goto b
	}
	b2 = Fn27948(m, 8404222, e)
	a = m.M
	if b2 == 0 {
		f = 22753696
		goto b
	}
	b3 = Fn27948(m, 8892956, e)
	a = m.M
	if b3 == 0 {
		f = 22753704
		goto b
	}
	b4 = Fn27948(m, 8791669, e)
	a = m.M
	if b4 == 0 {
		f = 22753712
		goto b
	}
	b5 = Fn27948(m, 8685384, e)
	a = m.M
	if b5 == 0 {
		f = 22753720
		goto b
	}
	b6 = Fn27948(m, 8721304, e)
	a = m.M
	if b6 == 0 {
		f = 22753728
		goto b
	}
	b7 = Fn27948(m, 8791256, e)
	a = m.M
	if b7 == 0 {
		f = 22753736
		goto b
	}
	b8 = Fn27948(m, 8662007, e)
	a = m.M
	if b8 == 0 {
		f = 22753744
		goto b
	}
	b9 = Fn27948(m, 8652786, e)
	a = m.M
	if b9 != 0 {
		goto h
	}
	f = 22753752
b:
	aV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aV == 0 {
		goto h
	}
	ca = *(*int32)(unsafe.Add(a, _consts[64]))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+336))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	aW = 0
	o = Fn9722(m, aU+32, cb, 2, cc&1, aW, aW)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, _consts[64]))
	ce = *(*int32)(unsafe.Add(a, uint32(aX)+340))
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = ce
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+376))
	*(*int32)(unsafe.Add(a, uint32(o)+40)) = aY
	cf = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	if cf&64 != 0 {
		goto H
	}
	aZ = 262
I:
	*(*int32)(unsafe.Add(a, uint32(o)+48)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b))) = aV
	u = Fn11843(m, b+96, 0, 8945493, b)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	a0 = u&-8 + 24
	ch = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if ci&1 != 0 {
		goto J
	}
	cl = Fn9485(m, a0)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	a1 = 22
	h = cl
K:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	a2 = h + 16
	if u != 0 {
		goto L
	}
M:
	cn = 0
	*(*uint8)(unsafe.Add(a, uint32(u+a2))) = uint8(cn)
	co = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn9438(m, co)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, _consts[64]))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+112))
	*(*int32)(unsafe.Add(a, uint32(o)+64)) = h
	*(*int32)(unsafe.Add(a, uint32(o)+56)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if cs&64 != 0 {
		goto N
	}
	a3 = 262
O:
	*(*int32)(unsafe.Add(a, uint32(o)+72)) = a3
h:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if a4 != 0 {
		c = c + 32
		F = a4
		goto m
	}
	p = 1
c:
	m.G0 = b + 112
	return p
a:
	return 0
i:
	a9 = Fn9436(m, 44)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	D = a9
	goto j
k:
	ae = 3240
	goto l
n:
	bi = Fn9436(m, ah)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	ai = 150
	i = bi
	goto o
p:
	base.MemoryCopy(m, ak, F, r)
	goto q
r:
	bo = Fn9514(m, E, 1)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	H = bo
	goto e
s:
	I = 524289
	goto t
u:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if I&16384 != 0 {
		goto P
	}
	al = 1
Q:
	v = bt + al
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if bu&1 != 0 {
		goto R
	}
	bx = Fn9488(m, v, 20, 0)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	K = bx
S:
	if v != 0 {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 20
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	ao = *(*int32)(unsafe.Add(a, uint32(J)))
	if ao == -1 {
		goto V
	}
	ap = ao
W:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ap
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(J)+11)))
	if bC&6 != 0 {
		goto X
	}
Y:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(bE+w<<4)+11)))
	if bF&8 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w - 1
	bG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bG | 16384
	goto f
P:
	al = 2
	goto Q
R:
	bv = Fn9489(m, v, 20, 0)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	K = bv
	goto S
T:
	am = 0
	L = am
	N = am
	O = K
Z:
	bz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	Fn9605(m, O, bz+L, base.B2i32(N == 0), bA&1)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	an = N + 1
	if v != an {
		L = L + 16
		N = an
		O = O + 20
		goto Z
	}
	goto U
V:
	ap = w
	goto W
X:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bD | 4096
	goto Y
v:
	j = aq
	goto w
x:
	z = x + 28
	A = 2
	as = ar
	at = l
aa:
	bH = *(*int32)(unsafe.Add(a, uint32(z-20)))
	au = 19
	av = 192
	aw = int32(int64(int32(uint32(bH)>>(uint(au)%32))&av<<(uint(A)%32)) | int64(as))
	*(*int32)(unsafe.Add(a, uint32(g))) = aw
	bI = *(*int32)(unsafe.Add(a, uint32(z)))
	ax = 2
	P = int32(int64(int32(uint32(bI)>>(uint(au)%32))&av<<(uint(A+ax)%32)) | int64(aw))
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	Q = at + ax
	if j&14 != Q {
		z = z + 40
		A = A + 4
		as = P
		at = Q
		goto aa
	}
	if j&1 == 0 {
		k = j
		goto g
	}
	ay = P
	R = Q
	goto y
z:
	S = k<<1 + 2
	aC = k
	aD = aA
	aE = aB
ab:
	aF = 1
	aG = aC + aF
	aH = int32(int64(aD) | int64(s<<(uint(S)%32)))
	aI = aE - aF
	if aI != 0 {
		S = S + 2
		aC = aG
		aD = aH
		aE = aI
		goto ab
	}
	T = aG
	U = aH
	goto A
B:
	n = T<<1 + 8
	aJ = U
	aK = T - 12
ac:
	aL = 4
	aM = int32(int64(int32(int64(int32(int64(int32(int64(aJ)|int64(s<<(uint(n-6)%32))))|int64(s<<(uint(n-aL)%32))))|int64(s<<(uint(n-2)%32)))) | int64(s<<(uint(n)%32)))
	aN = aK + aL
	if aN != 0 {
		n = n + 8
		aJ = aM
		aK = aN
		goto ac
	}
	aO = aM
	goto C
D:
	V = aP
	W = B
ad:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+uint32(_consts[65]))))
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(bO)
	aQ = 1
	aR = V + aQ
	if uint32(aR) < uint32(aP+t) {
		V = aR
		W = W + aQ
		goto ad
	}
	goto E
F:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+4)))
	if bR&128 != 0 {
		goto ae
	}
	bU = Fn9466(m)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	Y = bU
af:
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	base.MemoryCopy(m, Y, b+4, int32(92))
	bW = *(*int32)(unsafe.Add(a, uint32(X)))
	aU = bW
	goto G
ae:
	bS = Fn9436(m, 92)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	Y = bS
	goto af
H:
	aZ = 6
	goto I
J:
	cj = Fn9436(m, a0)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	a1 = 150
	h = cj
	goto K
L:
	base.MemoryCopy(m, a2, ch, u)
	goto M
N:
	a3 = 6
	goto O
}
func Fn4450(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, ah, ai, aj, G, q, ak, H, I, al, J, K, L, N, f int32
	var aG, am, an, ao, r, aH, aI, ap, O, s, aJ, P, aK, aq, Q, ar int32
	var R, t, aL, as, u, aM, S, aN, v, T, w, aO, U, i, at, V int32
	var au, av, W, aP, aQ, aw, X, ax, j, k, x, y, g, aR, z, aS int32
	var Y, Z, aa, A, ay, aT, aU, az, aA, ab, B, aV, ac, ad, aB, l int32
	var n, C, D, h, aC, aW, E, aX, ae, af, ag, F, aD, aY, o, p int32
	var aE, b, c, aF int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ah = e - d
	if ah <= 2 {
		goto k
	}
l:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch ai - 34 {
	case 0:
		goto m
	case 1:
		goto n
	case 2, 3, 4, 6, 7, 8, 9, 10, 12, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 25, 26, 27, 28, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61:
		goto o
	case 5:
		goto p
	case 11:
		goto q
	case 13:
		goto r
	case 24:
		goto s
	case 29:
		goto t
	case 62:
		goto u
	default:
	}
	if ai == 0 {
		goto b
	}
o:
	aj = 6
	G = d + 1
	if uint32(e) <= uint32(G) {
		b = G
		c = aj
		goto a
	}
	q = G
v:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	switch ak - 34 {
	case 0, 1, 5, 11, 13, 24, 29, 62:
		goto f
	case 2, 3, 4, 6, 7, 8, 9, 10, 12, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 25, 26, 27, 28, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61:
		goto w
	default:
	}
	if ak == 0 {
		goto f
	}
w:
	H = q + 1
	if uint32(H) < uint32(e) {
		q = H
		goto v
	}
	b = H
	c = aj
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	aF = c
x:
	return aF
k:
	if uint32(e-1) <= uint32(d) {
		aF = 6
		goto x
	}
	goto l
b:
	aE = 1
	b = d + aE
	c = aE
	goto a
c:
	if p == 0 {
		goto b
	}
	b = o
	c = 1
	goto a
m:
	ad = d + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ad
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if aB == 0 {
		goto b
	}
	l = ad
	n = 0
	C = ad
	D = aB
y:
	if D != 34 {
		goto z
	}
	h = C + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	if uint32(h) < uint32(e) {
		goto A
	}
	b = h
	c = 6
	goto a
g:
	aA = 6
	ab = az + 1
	if uint32(e) <= uint32(ab) {
		b = ab
		c = aA
		goto a
	}
	B = ab
B:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if aV != 10 {
		goto C
	}
	b = B
	c = 1
	goto a
n:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if aU == 10 {
		goto b
	}
	az = d + 1
	goto g
p:
	X = d + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = X
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if ax == 0 {
		goto b
	}
	j = X
	k = 0
	x = X
	y = ax
D:
	if y != 39 {
		goto E
	}
	g = x + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	if uint32(e) <= uint32(g) {
		goto F
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aR == 39 {
		goto G
	}
	b = g
	c = 1
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d + 1
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if aP != 45 {
		goto b
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	aw = aQ - 9
	if 23 < uint32(aw) {
		goto b
	}
	if int32(1)<<(uint(aw)%32)&8388637 == 0 {
		goto b
	}
	az = d + 2
	goto g
r:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if aN != 42 {
		goto b
	}
	v = 6
	T = d + 2
	if uint32(e) <= uint32(T) {
		b = T
		c = v
		goto a
	}
	w = T
H:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aO != 42 {
		av = w
		goto h
	}
	U = w + 1
	if uint32(e) <= uint32(U) {
		b = U
		c = v
		goto a
	}
	i = U
I:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if at == 42 {
		goto J
	}
	if at != 47 {
		av = i
		goto h
	}
	au = 1
	b = i + au
	c = au
	goto a
s:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	switch aK - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 47, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74:
		goto K
	case 10:
		goto L
	default:
		goto b
	}
t:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if aI != 63 {
		goto M
	}
	ap = 6
	O = d + 2
	if uint32(e) <= uint32(O) {
		b = O
		c = ap
		goto a
	}
	s = O
N:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aJ == 63 {
		goto O
	}
	b = s
	c = 1
	goto a
u:
	I = d + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = I
	al = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if al == 0 {
		goto b
	}
	J = I
	K = 0
	L = I
	N = al
P:
	if N != 96 {
		goto Q
	}
	f = L + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	if uint32(e) <= uint32(f) {
		goto R
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aG != 96 {
		goto S
	}
	am = f
	an = 3
	ao = f
T:
	r = ao + 1
	if uint32(e) <= uint32(r) {
		goto U
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	J = am
	K = an
	L = r
	N = aH
	goto P
V:
	b = q
	c = 1
	goto a
f:
	goto V
S:
	b = f
	c = 1
	goto a
Q:
	if N == 0 {
		o = J
		p = K
		goto c
	}
	am = J
	an = K
	ao = L
	goto T
R:
	b = f
	c = 6
	goto a
U:
	b = r
	c = 6
	goto a
M:
	b = d + 1
	c = 3
	goto a
O:
	P = s + 1
	if uint32(P) < uint32(e) {
		s = P
		goto N
	}
	b = P
	c = ap
	goto a
W:
	b = t
	c = 2
	goto a
X:
	u = Q
Y:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aM == 58 {
		goto Z
	}
	b = u
	c = 1
	goto a
K:
	ar = 6
	R = d + 2
	if uint32(e) <= uint32(R) {
		b = R
		c = ar
		goto a
	}
	t = R
aa:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	switch aL - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 47, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74:
		goto ab
	default:
		goto W
	}
L:
	aq = 6
	Q = d + 2
	if uint32(e) <= uint32(Q) {
		b = Q
		c = aq
		goto a
	}
	goto X
ac:
	b = d + ah
	c = ar
	goto a
ab:
	as = t + 1
	if as != e {
		t = as
		goto aa
	}
	goto ac
Z:
	S = u + 1
	if uint32(S) < uint32(e) {
		u = S
		goto Y
	}
	b = S
	c = aq
	goto a
ad:
	b = W
	c = v
	goto a
h:
	W = av + 1
	if uint32(W) < uint32(e) {
		w = W
		goto H
	}
	goto ad
J:
	V = i + 1
	if uint32(V) < uint32(e) {
		i = V
		goto I
	}
	b = V
	c = v
	goto a
ae:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	j = Y
	k = Z
	x = A
	y = aT
	goto D
i:
	b = ay
	c = 6
	goto a
d:
	A = aa + 1
	if uint32(A) < uint32(e) {
		goto ae
	}
	ay = A
	goto i
af:
	z = x + 1
	if uint32(e) <= uint32(z) {
		ay = z
		goto i
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aS == 0 {
		o = j
		p = k
		goto c
	}
	Y = j
	Z = k
	aa = z
	goto d
E:
	if y == 92 {
		goto af
	}
	if y == 0 {
		o = j
		p = k
		goto c
	}
	Y = j
	Z = k
	aa = x
	goto d
F:
	b = g
	c = 6
	goto a
G:
	Y = g
	Z = 2
	aa = g
	goto d
C:
	ac = B + 1
	if uint32(ac) < uint32(e) {
		B = ac
		goto B
	}
	b = ac
	c = aA
	goto a
ag:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	l = ae
	n = af
	C = F
	D = aY
	goto y
j:
	b = aD
	c = 6
	goto a
e:
	F = ag + 1
	if uint32(F) < uint32(e) {
		goto ag
	}
	aD = F
	goto j
ah:
	E = C + 1
	if uint32(e) <= uint32(E) {
		aD = E
		goto j
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if aX == 0 {
		o = l
		p = n
		goto c
	}
	ae = l
	af = n
	ag = E
	goto e
z:
	if D == 92 {
		goto ah
	}
	if D == 0 {
		o = l
		p = n
		goto c
	}
	ae = l
	af = n
	ag = C
	goto e
A:
	aC = 1
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if aW != 34 {
		b = h
		c = aC
		goto a
	}
	ae = h
	af = aC
	ag = h
	goto e
}
func Fn4676(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aB, c, L, aC, l, aD, n, e, aE, aF, o, aG, N, aH, w, x int32
	var O, P, Q, p, R, q, S, aI, y, aJ, aK, aL, r, aM, T, aN int32
	var aO, U, s, aP, aQ, aR, k, t, aS, aT, u, aU, aV, z, aW, aX int32
	var aY, aZ, V, a0, a1, a2, a3, a4, a5, f, W, a6, a7, a8, X, a9 int32
	var g, ba, b, Y, bb, bc, bd, be, A, bf, bg, Z, aa, bh, bi, bj int32
	var bk, bl, bm, ab, ac, bn, bo, ad, bp, ae, bq, br, bs, B, bt, bu int32
	var C, af, D, bv, E, bw, bx, ag, by, ah, ai, aj, ak, bz, bA, bB int32
	var al, bC, bD, bE, F, am, G, bF, H, bG, bH, an, bI, ao, ap, aq int32
	var ar, bJ, bK, bL, as, bM, bN, bO, I, bP, J, bQ, K, bR, bS, bT int32
	var at, v, bU, au, av, bV, bW, aw, ax, d, h, bX, bY, j, bZ, b0 int32
	var ay, b1, i, b2, az, b3, aA int32
	_, _, _, _ = bn, bw, bG, bR
	aB = m.G0
	c = aB - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 512
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	L = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(L-6) <= 4294967293 {
		goto j
	}
	n = l0 + 48
	e = *(*int32)(unsafe.Add(a, _consts[66]))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aE == 8 {
		goto k
	}
	y = e
l:
	if y == 0 {
		goto m
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)+4))
	Fn9525(m, 3, 1, aK+16, 0, n)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
j:
	Fn9524(m, 4, 5)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	l = 0
	Fn9525(m, 1, l, l, l, l)
	a = m.M
	aD = m.ExcPending
	if aD == 0 {
		goto b
	}
a:
	return
e:
	r = l0 - -64
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aM != 6 {
		goto n
	}
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	if U != 0 {
		s = U
		goto h
	}
	k = 0
o:
	t = l0 + 80
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aS != 7 {
		goto p
	}
	u = l0 + 96
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if aU != 7 {
		goto q
	}
	if L == 4 {
		goto f
	}
	z = l0 + 112
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if aW == 4 {
		goto r
	}
	aY = Fn9548(m, z, c+12, 5)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY != 0 {
		goto f
	}
	V = 0
	Fn9525(m, 9, 5, V, V, z)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto b
k:
	if e == 0 {
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	if o == e {
		goto e
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aG&1 != 0 {
		goto s
	}
	Q = o
t:
	p = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	R = base.B2i32(p == e)
	if p == e {
		q = R
		goto g
	}
	if p != 0 {
		Q = p
		goto t
	}
	q = R
g:
	S = q
u:
	if S != 0 {
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, _consts[66]))
	y = aI
	goto l
s:
	N = *(*int32)(unsafe.Add(a, uint32(o)+272))
	if N == 0 {
		goto v
	}
	aH = *(*int32)(unsafe.Add(a, uint32(o)+288))
	w = aH
	x = N - 1
w:
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	P = base.B2i32(O == e)
	if O == e {
		q = P
		goto g
	}
	if x != 0 {
		w = w + 4
		x = x - 1
		goto w
	}
	q = P
	goto g
v:
	S = 0
	goto u
m:
	Fn9525(m, 9, 1, 0, 18, n)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
h:
	aP = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aQ = Fn27955(m, s+16)
	a = m.M
	if aP == aQ {
		k = s
		goto o
	}
	Fn9525(m, 9, 2, 0, 16, r)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto b
n:
	T = Fn9542(m, r, 2)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if T != 0 {
		s = T
		goto h
	}
	Fn9525(m, 9, 2, 0, 16, r)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
p:
	Fn9525(m, 9, 3, 0, 6, t)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
q:
	Fn9525(m, 9, 4, 0, 6, u)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto b
f:
	a1 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if a1 == 0 {
		goto x
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if a3&-6927 != 0 {
		goto y
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(n)))
	f = *(*int32)(unsafe.Add(a, uint32(a5-16)))
	if f == 0 {
		goto z
	}
	a7 = Fn4670(m, f)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 != 0 {
		goto A
	}
B:
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ba = m.G0
	b = ba - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	Y = -1
	bb = *(*int32)(unsafe.Add(a, uint32(t)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+24))
	if bc == 0 {
		i = Y
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(u)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+24))
	if be == 0 {
		i = Y
		goto c
	}
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	if g&4352 == A {
		goto C
	}
	ab = t
	ac = u
D:
	bn = Fn11736(m, b+8, 7, 0)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	ae = ad + bp
	bq = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = bq
	br = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(ae)+19)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = 7
	B = -1
	bt = Fn4672(m, b+8, f, k)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt == -1 {
		goto E
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if C == 0 {
		goto F
	}
	af = *(*int32)(unsafe.Add(a, uint32(C)+12))
	D = af + 5
	bv = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(D) < uint32(bv) {
		ah = C
		ai = D
		aj = af
		goto G
	}
	E = D
H:
	bw = Fn11736(m, b+8, E, 0)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	by = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	ah = ag
	ai = E
	aj = by
G:
	ak = ah + aj
	bz = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	*(*uint8)(unsafe.Add(a, uint32(ak)+20)) = uint8(bz)
	bA = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(bB)+12)) = ai
	al = 1
	bC = *(*int32)(unsafe.Add(a, uint32(ab)))
	bD = Fn4675(m, f, b+8, bC, 0, 9225967, al, g)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bD != 0 {
		d = B
		h = al
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if F == 0 {
		goto I
	}
	am = *(*int32)(unsafe.Add(a, uint32(F)+12))
	G = am + 7
	bF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(G) < uint32(bF) {
		ao = F
		ap = G
		aq = am
		goto J
	}
	H = G
K:
	bG = Fn11736(m, b+8, H, 0)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(an)+12))
	ao = an
	ap = H
	aq = bI
J:
	ar = ao + aq
	bJ = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(ar)+19)) = bJ
	bK = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(bL)+12)) = ap
	as = 1
	bM = *(*int32)(unsafe.Add(a, uint32(ac)))
	bN = Fn4675(m, f, b+8, bM, as, 9294935, 5, g)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if bN != 0 {
		d = B
		h = as
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if I == 0 {
		goto L
	}
	bP = *(*int32)(unsafe.Add(a, uint32(I)+12))
	J = bP + 1
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(J) < uint32(bQ) {
		at = I
		v = J
		goto M
	}
	K = J
N:
	bR = Fn11736(m, b+8, K, 0)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	at = bT
	v = K
M:
	bU = 59
	*(*uint8)(unsafe.Add(a, uint32(at+v+15))) = uint8(bU)
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = v
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(au+v)+16)) = uint8(av)
	if g&512 != 0 {
		goto O
	}
P:
	aw = g & 2048
	if aw != 0 {
		goto Q
	}
	ax = -1
R:
	d = ax
	h = base.B2i32(aw == 0)
d:
	Fn11796(m, b+32)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	Fn11796(m, b+16)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g&2048 == 0 {
		goto i
	}
	if h != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c+8))) = j
	i = d
c:
	m.G0 = b + 48
	if i == -1 {
		goto S
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	if b2&8 != 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
r:
	aX = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aX
	goto f
x:
	Fn9538(m, 2)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto b
y:
	Fn9533(m, 5, 9095168, 0)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto b
z:
	W = 0
	Fn11869(m, W, 8915501, W)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto b
A:
	X = 0
	Fn8924(m, X, 8, 8653862, X)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto B
C:
	bf = Fn11253(m)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bf
	Z = 1
	aa = g & 14
	bh = Fn4667(m, f, k, t, b+32, aa)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh == -1 {
		d = -1
		h = Z
		goto d
	}
	bj = Fn11253(m)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bj
	bl = Fn4667(m, f, k, u, b+16, aa)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl == -1 {
		d = -1
		h = Z
		goto d
	}
	ab = b + 32
	ac = b + 16
	goto D
E:
	d = B
	h = 1
	goto d
F:
	E = 5
	goto H
I:
	H = 7
	goto K
L:
	K = 1
	goto N
O:
	bV = Fn4673(m, b+8, f, g)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if bV != 0 {
		d = 0
		h = av
		goto d
	}
	goto P
Q:
	ax = 0
	goto R
i:
	if j == 0 {
		i = d
		goto c
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if bZ&64 != 0 {
		i = d
		goto c
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(j)))
	ay = b0 - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = ay
	if ay != 0 {
		i = d
		goto c
	}
	Fn9438(m, j)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	i = d
	goto c
S:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
T:
	az = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = az
	b3 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	if b3&64 != 0 {
		goto U
	}
	aA = 262
V:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aA
	goto b
U:
	aA = 6
	goto V
}
func Fn4879(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	bd = Fn11843(m, l4, 4096, 8391932, b+160)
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
	bb = Fn11843(m, l4, 4096, 8478121, 0)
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
	aB = Fn11250(m, y, bz, aA)
	a = m.M
	if aB != 0 {
		goto K
	}
	if k == 0 {
		goto r
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b)+332))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+328))
	bI = Fn11250(m, l0+80, bG, bH)
	a = m.M
	if bI == 0 {
		goto r
	}
	r = Fn9493(m, 1, 112)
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
	t = Fn9485(m, s&-8+24)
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
	*(*int32)(unsafe.Add(a, uint32(i))) = 8870195
	j = 3
	goto e
B:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if bf != 46 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 8870167
	j = 4
	goto e
N:
	*(*int32)(unsafe.Add(a, uint32(i))) = 8601491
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
	at = 8870167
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
	av = 8870195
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
	*(*int32)(unsafe.Add(a, uint32(i))) = 8739445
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
	aq = 8601491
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
	am = 8601491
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
		n = 8619935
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
	*(*int32)(unsafe.Add(a, uint32(i))) = 8739434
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
	bw = Fn11843(m, l4, 4096, 8563898, b)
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
	bE = Fn11843(m, l4, 4096, 8396159, b+128)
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
	bB = Fn11843(m, l4, 4096, 8396227, b+144)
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
	b0 = Fn27942(m, D+16, f+16, aV)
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
	b4 = Fn11843(m, l4, 4096, 8738298, b+32)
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
	Fn9438(m, cO)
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
	bV = Fn11765(m, f)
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
	b1 = Fn11843(m, l4, 4096, 8445652, b+16)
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
	b8 = Fn11843(m, b+320, 4096, 8559507, b+112)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto b
	}
	o = 0
	ca = *(*int32)(unsafe.Add(a, uint32(b)+320))
	cb = Fn9261(m, ca, o, b+176, o)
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
	ac = Fn9495(m, cq, cr)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto b
	}
	ct = *(*int32)(unsafe.Add(a, uint32(b)+320))
	cu = *(*int32)(unsafe.Add(a, uint32(b)+328))
	cv = Fn4875(m, l0, ct, b8, ac, cu)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto b
	}
	if cv != 0 {
		goto aE
	}
	Fn9438(m, ac)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, uint32(b)+332))
	cG = *(*int32)(unsafe.Add(a, uint32(b)+328))
	a3 = Fn11250(m, y, cF, cG)
	a = m.M
	if a3 != 0 {
		goto az
	}
	if l4 != 0 {
		goto aF
	}
w:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+320))
	Fn9438(m, cL)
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
	Fn9438(m, cd)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto b
	}
	c = o
	goto a
aC:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+320))
	Fn9438(m, cg)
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
	cj = Fn11843(m, l4, 4096, 8396227, b+96)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto b
	}
	c = o
	goto a
aD:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+320))
	Fn9438(m, cl)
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
	co = Fn11843(m, l4, 4096, 8396159, b+48)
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
	Fn9438(m, ac)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto b
	}
	cC = *(*int32)(unsafe.Add(a, uint32(b)+320))
	Fn9438(m, cC)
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
	cz = Fn11843(m, l4, 4096, 8903570, b+80)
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
	cJ = Fn11843(m, l4, 4096, 8903481, b - -64)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto b
	}
	goto w
	goto w
}
func Fn5221(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, bq, e, br, bs, b, bt, bu, bv, bw, bx, by, w, bz, d, x int32
	var ak, bA, y, bB, bC, al, am, bD, an, ao, ap, aq, bE, c, ar, as int32
	var at, z, A, au, bF, av, bG, aw, B, ax, C, ay, bH, D, az, aA int32
	var E, F, aB, bI, aC, bJ, aD, G, aE, H, bK, I, aF, aG, J, K int32
	var aH, bL, aI, bM, aJ, L, aK, N, O, bN, aL, bO, k, bP, bQ, g int32
	var p, aM, aN, P, bR, Q, aO, aP, R, S, aQ, bS, aR, bT, aS, T int32
	var aT, U, bU, aU, aV, aW, V, W, aX, bV, aY, bW, aZ, X, a0, Y int32
	var a1, bX, a2, bY, bZ, Z, a3, a4, a5, b0, a6, a7, f, aa, l, ab int32
	var ac, ad, b1, b2, b3, a8, b4, a9, b5, ba, b6, b7, bb, q, b8, b9 int32
	var bc, ca, cb, n, h, r, cc, bd, cd, be, ce, cf, cg, ae, bf, ch int32
	var ci, cj, ck, bg, cl, cm, cn, s, co, bh, bi, af, i, ag, o, bj int32
	var ah, bk, bl, t, u, bm, bn, cp, cq, cr, ai, cs, ct, j, cu, cv int32
	var bo, cw, aj, cx, bp, cy int32
	_, _ = bu, cm
	v = 0
	bq = m.G0
	e = bq - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = v
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if br == 8 {
		goto s
	}
t:
	bt = *(*int32)(unsafe.Add(a, _consts[73]))
	bu = Fn9980(m, bt, 8413189, 0)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = e + 16
	return
v:
	w = e + 8
	bz = m.G0
	d = bz - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(x-3) <= 4294967293 {
		goto w
	}
	y = l0 + 48
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bB == 6 {
		goto x
	}
	al = 1
	am = Fn9542(m, y, al)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if am != 0 {
		c = am
		goto g
	}
	an = 9
	ao = y
	ap = al
	aq = 4
y:
	Fn9525(m, an, ap, 0, aq, ao)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	n = -1
d:
	m.G0 = d + 32
	if n == -1 {
		goto z
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if cc&2 != 0 {
		goto A
	}
	ch = Fn5446(m, b, r, h)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if 0 <= ch {
		goto h
	}
	Fn9438(m, r)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
B:
	bw = Fn5545(m, b)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if 0 <= bw {
		goto v
	}
	Fn5012(m, b)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto u
s:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(bs-8)))
	if b != 0 {
		goto B
	}
	goto t
a:
	return
g:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ar == 6 {
		goto C
	}
	D = ar
D:
	if D == 8 {
		goto E
	}
	I = D
F:
	if I != 13 {
		Q = I
		goto i
	}
	aF = c + 16
	aG = 9043858
	if aF == aG {
		goto G
	}
	J = aF
	K = aG
	aH = 13
H:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+uint32(_consts[65]))))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+uint32(_consts[65]))))
	if aI == aJ {
		goto I
	}
	N = aI - aJ
j:
	if N != 0 {
		goto J
	}
K:
	O = -559038242
	if x == 1 {
		goto L
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bN != 6 {
		goto M
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if bP&64 != 0 {
		g = k
		p = O
		goto e
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = bQ + 1
	g = k
	p = O
e:
	*(*int32)(unsafe.Add(a, uint32(w))) = p
	aM = 1
	if g != 0 {
		goto N
	}
	aN = aM
O:
	P = 0
	f = g
	aa = aN
	l = P
	ab = P
	ac = aM
	ad = base.B2i32(g == P)
k:
	Fn5440(m, d+16, aa+ab, 9129505, 6)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	Fn5479(m, d+16, c)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if ad == 0 {
		goto P
	}
	if ac != 0 {
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if ba == 0 {
		goto c
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bb = ba
	q = b7
Q:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(q+8))))
	if b8 != 0 {
		goto R
	}
S:
	bc = bb - 1
	if bc != 0 {
		bb = bc
		q = q + (b6<<1&8 ^ 24)
		goto Q
	}
c:
	ca = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(e))) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(e+4))) = cb
	n = 0
	goto d
w:
	ak = 1
	Fn9524(m, ak, 2)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	an = ak
	ao = v
	ap = v
	aq = 0
	goto y
x:
	bC = *(*int32)(unsafe.Add(a, uint32(y)))
	c = bC
	goto g
i:
	if Q == 6 {
		goto T
	}
	aU = Q
U:
	if aU != 11 {
		goto l
	}
	aV = c + 16
	aW = 9129493
	if aV == aW {
		goto V
	}
	V = aV
	W = aW
	aX = 11
W:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+uint32(_consts[65]))))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+uint32(_consts[65]))))
	if aY == aZ {
		goto X
	}
	Y = aY - aZ
m:
	if Y != 0 {
		goto l
	}
Y:
	a1 = 1
	if x == a1 {
		goto Z
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bX == 7 {
		goto aa
	}
	a2 = 0
	Fn8924(m, a2, 2, 8781206, a2)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	n = -1
	goto d
J:
	bR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Q = bR
	goto i
C:
	as = c + 16
	at = 9029341
	if as == at {
		goto ab
	}
	z = as
	A = at
	au = 6
ac:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+uint32(_consts[65]))))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+uint32(_consts[65]))))
	if av == aw {
		goto ad
	}
	C = av - aw
n:
	if C == 0 {
		goto ae
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = bH
	goto D
ab:
	C = 0
	goto n
af:
	C = 0
	goto n
ad:
	B = 1
	ax = au - B
	if ax != 0 {
		z = z + B
		A = A + B
		au = ax
		goto ac
	}
	goto af
ae:
	ay = 0
	g = ay
	p = ay
	goto e
E:
	az = c + 16
	aA = 9043863
	if az == aA {
		goto ag
	}
	E = az
	F = aA
	aB = 8
ah:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+uint32(_consts[65]))))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+uint32(_consts[65]))))
	if aC == aD {
		goto ai
	}
	H = aC - aD
o:
	if H == 0 {
		goto K
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = bK
	goto F
ag:
	H = 0
	goto o
aj:
	H = 0
	goto o
ai:
	G = 1
	aE = aB - G
	if aE != 0 {
		E = E + G
		F = F + G
		aB = aE
		goto ah
	}
	goto aj
G:
	N = 0
	goto j
ak:
	N = 0
	goto j
I:
	L = 1
	aK = aH - L
	if aK != 0 {
		J = J + L
		K = K + L
		aH = aK
		goto H
	}
	goto ak
L:
	g = 0
	p = O
	goto e
M:
	aL = 0
	Fn8924(m, aL, 2, 8781724, aL)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	n = -1
	goto d
N:
	aN = 2
	goto O
al:
	b0 = *(*int32)(unsafe.Add(a, uint32(Z)+24))
	a6 = 0
	a7 = 1
	f = a6
	aa = a7
	l = Z
	ab = b0
	ac = a6
	ad = a7
	goto k
p:
	a4 = 1
	a5 = 0
	f = a5
	aa = a4
	l = a3
	ab = a5
	ac = a1
	ad = a4
	goto k
aa:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(w))) = -559038241
	if Z != 0 {
		goto al
	}
	a3 = 0
	goto p
l:
	*(*int32)(unsafe.Add(a, uint32(d))) = c + 16
	Fn8924(m, 0, 2, 9263003, d)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	n = -1
	goto d
T:
	aO = c + 16
	aP = 9129498
	if aO == aP {
		goto am
	}
	R = aO
	S = aP
	aQ = 6
an:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(bS)+uint32(_consts[65]))))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+uint32(_consts[65]))))
	if aR == aS {
		goto ao
	}
	U = aR - aS
q:
	if U == 0 {
		goto Y
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aU = bU
	goto U
am:
	U = 0
	goto q
ap:
	U = 0
	goto q
ao:
	T = 1
	aT = aQ - T
	if aT != 0 {
		R = R + T
		S = S + T
		aQ = aT
		goto an
	}
	goto ap
V:
	Y = 0
	goto m
aq:
	Y = 0
	goto m
X:
	X = 1
	a0 = aX - X
	if a0 != 0 {
		V = V + X
		W = W + X
		aX = a0
		goto W
	}
	goto aq
Z:
	*(*int32)(unsafe.Add(a, uint32(w))) = -559038241
	a3 = 0
	goto p
P:
	Fn5479(m, d+16, f)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if a8&64 != 0 {
		goto c
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(f)))
	a9 = b4 - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = a9
	if a9 != 0 {
		goto c
	}
	if a8&128 != 0 {
		goto ar
	}
	Fn9438(m, f)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto c
ar:
	Fn27978(m, f)
	a = m.M
	goto c
R:
	Fn5482(m, d+16, q, b, 0)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto S
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
h:
	Fn9438(m, r)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if bg == 0 {
		goto as
	}
	if bg&2 != 0 {
		goto r
	}
	s = Fn5458(m, b, e+12)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if s != 0 {
		goto at
	}
au:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
A:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bd != 0 {
		goto av
	}
aw:
	Fn11741(m, b+136, h)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(b)+136))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ae = cg
	bf = cf
ax:
	if h != 0 {
		goto ay
	}
az:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = h + ae
	goto h
av:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+144))
	be = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(h) < uint32(cd-be) {
		ae = be
		bf = bd
		goto ax
	}
	goto aw
ay:
	base.MemoryCopy(m, ae+bf, r, h)
	goto az
as:
	cl = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cm = Fn5462(m, l0, l1, b, 0, cl)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	goto b
r:
	cr = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ai = Fn5549(m, b)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = cr
	*(*int32)(unsafe.Add(a, uint32(ai))) = 3857
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(ai)+4)) = uint8(ct)
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if cu != 10 {
		goto aA
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cx
	*(*int32)(unsafe.Add(a, uint32(l1))) = aj
	if bp&65280 == 0 {
		goto b
	}
	cy = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = cy + 1
	goto b
at:
	bh = 9121617
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if bi == 0 {
		goto aB
	}
	af = s + 1
	i = bh
	ag = 6
	o = bi
aC:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if o != bj {
		t = i
		u = o
		goto f
	}
	if bj == 0 {
		t = i
		u = o
		goto f
	}
	if ag == 0 {
		t = i
		u = o
		goto f
	}
	ah = 1
	bk = i + ah
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if bl != 0 {
		af = af + ah
		i = bk
		ag = ag - ah
		o = bl
		goto aC
	}
	t = bk
	u = 0
f:
	bm = t
	bn = u
aD:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	Fn9438(m, s)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if bn-cp == 0 {
		goto r
	}
	goto au
aB:
	bm = bh
	bn = 0
	goto aD
aA:
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cv
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	if bo&65280 == 0 {
		goto b
	}
	cw = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = cw + 1
	goto b
}
func Fn5590(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var u, a0, b, c, d, U, i, a1, a2, a3, V, a4, W, a5, X, Y int32
	var v, a6, a7, Z, C, j, a8, aa, a9, ab, ac, ad, ae, ba, af, bb int32
	var e, D, E, k, bc, ag, bd, f, be, ah, bf, bg, l, w, ai, aj int32
	var ak, g, n, bh, al, am, bi, an, F, bj, ao, ap, aq, bk, bl, bm int32
	var ar, bn, as, bo, bp, bq, at, br, au, bs, bt, o, av, bu, aw, bv int32
	var ax, bw, bx, ay, by, h, bz, bA, az, bB, G, bC, aA, bD, x, bE int32
	var aB, H, I, J, aC, K, aD, bF, bG, aE, bH, bI, bJ, bK, bL, bM int32
	var bN, aF, bO, aG, bP, bQ, bR, bS, bT, bU, L, bV, bW, bX, bY, aH int32
	var N, aI, O, p, q, P, bZ, b0, aJ, aK, aL, y, z, b1, b2, b3 int32
	var b4, aM, b5, aN, b6, b7, b8, Q, aO, b9, ca, cb, cc, cd, ce, aP int32
	var R, aQ, S, r, s, T, cf, cg, aR, aS, aT, A, B, ch, ci, cj int32
	var ck, cl, aU, cm, aV, cn, co, t, aW, cp, aX, cq, aY, cr, cs, aZ int32
	var ct int32
	_, _, _ = bk, bL, bT
	u = 0
	a0 = m.G0
	b = a0 - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l5)))
	d = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if d == u {
		goto y
	}
	U = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if U != 0 {
		e = U
		D = u
		E = u
		goto j
	}
	i = 0
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if a1&4 != 0 {
		goto z
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	X = *(*int32)(unsafe.Add(a, uint32(W+(a5|i)<<2)))
	if X == -1 {
		C = i
		goto e
	}
	Y = X
A:
	v = Y + W
	a6 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if a6 != i {
		goto k
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if a7 != 0 {
		goto k
	}
	j = v
l:
	if j != 0 {
		goto B
	}
C:
	aa = 0
	Fn8924(m, aa, 1, 8409353, aa)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
j:
	k = Fn9485(m, l4&-8+24)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	ag = k + 16
	if l4 != 0 {
		goto D
	}
E:
	bd = 0
	*(*uint8)(unsafe.Add(a, uint32(l4+ag))) = uint8(bd)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	f = Fn9493(m, d, 16)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if ah != 0 {
		goto F
	}
G:
	aq = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if aq != 0 {
		goto H
	}
	x = Fn9485(m, l4+1)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if 0 < l4 {
		goto I
	}
J:
	bF = 0
	*(*uint8)(unsafe.Add(a, uint32(l4+x))) = uint8(bF)
	bG = *(*int32)(unsafe.Add(a, uint32(l2)+60))
	aE = Fn11250(m, bG, x, l4)
	a = m.M
	Fn9438(m, x)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = base.B2i32(aE == 0)
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if bJ != 1 {
		goto m
	}
	if bI == 0 {
		goto m
	}
	Fn5628(m, e, 1)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = Fn10029(m, e, b, l1, d, f)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if bN == 0 {
		goto n
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	bO = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = bO - 1
	*(*int32)(unsafe.Add(a, uint32(aF))) = aG
	if aG != 0 {
		goto n
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11795(m, bP)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
n:
	Fn5630(m, D, E, e)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	Fn5631(m, e, l1, 0)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
c:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if cl == 0 {
		goto o
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)))
	cm = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = cm - 1
	*(*int32)(unsafe.Add(a, uint32(aU))) = aV
	if aV != 0 {
		goto o
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11795(m, cn)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
o:
	if 0 < d {
		goto K
	}
p:
	Fn9438(m, f)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto b
L:
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	ac = ab + 16
	ad = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	ae = Fn5626(m, l2, ac, ad, 0)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if ae != 0 {
		e = ae
		D = ac
		E = ad
		goto j
	}
	af = 0
	Fn8924(m, af, 1, 9215578, af)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
e:
	j = C
	goto l
z:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(i) < uint32(a2) {
		goto M
	}
N:
	j = 0
	goto l
M:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	V = a3 + 0
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+8)))
	if a4 != 0 {
		C = V
		goto e
	}
	goto N
O:
	C = i
	goto e
k:
	Z = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if Z != -1 {
		Y = Z
		goto A
	}
	goto O
B:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if a8 == 6 {
		goto L
	}
	goto C
a:
	return
D:
	base.MemoryCopy(m, ag, l3, l4)
	goto E
F:
	bf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = bg
	w = u
	ai = ah
P:
	aj = l + 8
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if ak != 0 {
		goto Q
	}
	ao = w
R:
	ap = ai - 1
	if ap != 0 {
		l = l + (bf<<1&8 ^ 24)
		w = ao
		ai = ap
		goto P
	}
	goto G
Q:
	g = f + w<<4
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if ak != 10 {
		goto S
	}
	am = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(n)+12))
	an = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	if an&65280 == 0 {
		goto q
	}
	F = am
T:
	bj = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = bj + 1
q:
	ao = w + 1
	goto R
S:
	bh = *(*int32)(unsafe.Add(a, uint32(l+4)))
	al = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	if al&65280 != 0 {
		F = n
		goto T
	}
	goto q
H:
	bk = Fn10029(m, aq, b, l1, d, f)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if bm == 0 {
		goto r
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	bn = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = bn - 1
	*(*int32)(unsafe.Add(a, uint32(ar))) = as
	if as != 0 {
		goto r
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11795(m, bo)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
r:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if bq == 0 {
		goto s
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	br = *(*int32)(unsafe.Add(a, uint32(at)))
	au = br - 1
	*(*int32)(unsafe.Add(a, uint32(at))) = au
	if au != 0 {
		goto s
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11795(m, bs)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
s:
	if 0 < d {
		goto U
	}
V:
	Fn9438(m, f)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if bz != 10 {
		goto W
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bC
	*(*int32)(unsafe.Add(a, uint32(l1))) = G
	if aA&65280 == 0 {
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = bD + 1
	goto b
U:
	o = f
	av = d
X:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(o+9))))
	if bu == 0 {
		goto t
	}
	aw = *(*int32)(unsafe.Add(a, uint32(o)))
	bv = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = bv - 1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ax
	if ax != 0 {
		goto t
	}
	bw = *(*int32)(unsafe.Add(a, uint32(o)))
	Fn11795(m, bw)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
t:
	ay = av - 1
	if ay != 0 {
		o = o + 16
		av = ay
		goto X
	}
	goto V
W:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	az = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bA
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	if az&65280 == 0 {
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = bB + 1
	goto b
I:
	aB = l4
	H = x
	I = l3
Y:
	J = int32(*(*int8)(unsafe.Add(a, uint32(I))))
	if uint32(J-97) < 26 {
		goto Z
	}
	aC = J
aa:
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(aC)
	K = 1
	aD = aB - K
	if aD != 0 {
		aB = aD
		H = H + K
		I = I + K
		goto Y
	}
	goto J
Z:
	aC = J & 95
	goto aa
m:
	bT = Fn10029(m, e, b, l1, d, f)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if aE == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	if L == 0 {
		goto d
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch bV - 2 {
	case 0:
		goto f
	default:
	case 2:
		goto ab
	case 5:
		goto ac
	}
d:
	if l6 == 0 {
		goto c
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+17)))
	if ca&1 == 0 {
		goto c
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch cb - 2 {
	case 0:
		goto c
	default:
	case 2:
		goto ad
	case 5:
		goto ae
	}
g:
	Fn5632(m, D, E, e, l6)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto c
f:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if b4 == 0 {
		Q = L
		goto u
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	b5 = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = b5 - 1
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN
	if aN != 0 {
		Q = L
		goto u
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11795(m, b6)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	Q = b8
u:
	if l6 != 0 {
		goto af
	}
	aO = e
ag:
	Fn5590(m, l0, l1, Q, l3, l4, l5, aO)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto d
ab:
	bY = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bY != 0 {
		goto d
	}
	aH = 9107955
	N = 0
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if aI == N {
		y = aH
		z = N
		goto h
	}
	O = l3 + 1
	p = aH
	q = aI
ah:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if P == 0 {
		goto ai
	}
	if q == P {
		goto v
	}
	bZ = Fn27806(m, q)
	a = m.M
	b0 = Fn27806(m, P)
	a = m.M
	if bZ == b0 {
		goto v
	}
	y = p
	z = q
h:
	b1 = Fn27806(m, z)
	a = m.M
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	b3 = Fn27806(m, b2)
	a = m.M
	if b1-b3 != 0 {
		goto d
	}
	goto f
ac:
	bW = *(*int32)(unsafe.Add(a, uint32(l1)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+24))
	if bX == 0 {
		goto f
	}
	goto d
aj:
	y = aK
	z = N
	goto h
ai:
	y = p
	z = q
	goto h
v:
	aJ = 1
	aK = p + aJ
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if aL != 0 {
		O = O + aJ
		p = aK
		q = aL
		goto ah
	}
	goto aj
af:
	aO = l6
	goto ag
ad:
	ce = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ce != 0 {
		goto g
	}
	aP = 9107955
	R = 0
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if aQ == R {
		A = aP
		B = R
		goto i
	}
	S = l3 + 1
	r = aP
	s = aQ
ak:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if T == 0 {
		goto al
	}
	if s == T {
		goto w
	}
	cf = Fn27806(m, s)
	a = m.M
	cg = Fn27806(m, T)
	a = m.M
	if cf == cg {
		goto w
	}
	A = r
	B = s
i:
	ch = Fn27806(m, B)
	a = m.M
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	cj = Fn27806(m, ci)
	a = m.M
	if ch-cj == 0 {
		goto c
	}
	goto g
ae:
	cc = *(*int32)(unsafe.Add(a, uint32(l1)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+24))
	if cd != 0 {
		goto g
	}
	goto c
am:
	A = aS
	B = R
	goto i
al:
	A = r
	B = s
	goto i
w:
	aR = 1
	aS = r + aR
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if aT != 0 {
		S = S + aR
		r = aS
		s = aT
		goto ak
	}
	goto am
K:
	t = f
	aW = d
an:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(t+9))))
	if cp == 0 {
		goto x
	}
	aX = *(*int32)(unsafe.Add(a, uint32(t)))
	cq = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = cq - 1
	*(*int32)(unsafe.Add(a, uint32(aX))) = aY
	if aY != 0 {
		goto x
	}
	cr = *(*int32)(unsafe.Add(a, uint32(t)))
	Fn11795(m, cr)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
x:
	aZ = aW - 1
	if aZ != 0 {
		t = t + 16
		aW = aZ
		goto an
	}
	goto p
	goto p
}
func Fn6330(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aq, b, ar, as, at, v, i, au, G, w, x, H, av, aw, I, ax int32
	var ay, az, aA, aB, aC, e, aD, aE, J, aF, aG, aH, aI, aJ, aK, K int32
	var aL, aM, aN, f, aO, aP, L, aQ, aR, aS, aT, aU, aV, N, aW, aX int32
	var aY, g, aZ, a0, O, a1, a2, a3, a4, a5, a6, P, a7, a8, a9, ba int32
	var q, j, bb, y, Q, R, r, l, z, A, S, s, bc, T, U, V int32
	var W, bd, X, Y, Z, be, aa, bf, bg, c, t, B, ab, C, bh, D int32
	var bi, bj, ac, bk, ad, ae, af, ag, E, bl, bm, ah, bn, ai, u, F int32
	var bo, d, h, bp, bq, br, n, bs, bt, o, bu, aj, ak, al, am, bv int32
	var bw, bx, k, by, an, p, bz, bA, ao, bB, bC, ap, bD int32
	_, _ = av, bi
	aq = m.G0
	b = aq - 304
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 44
	as = Fn9560(m, ar, 9062974, b+16)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == -1 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if v == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if i == 0 {
		goto f
	}
	if 257 <= uint32(i) {
		goto n
	}
	G = v + 16
	w = 0
o:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w+G))))
	if uint32((x&223-65)&255) < 26 {
		goto g
	}
	if uint32((x-48)&255) < 10 {
		goto g
	}
	if x&254 != 44 {
		goto p
	}
g:
	H = w + 1
	if i != H {
		w = H
		goto o
	}
	av = Fn11736(m, b+32, i, 0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if i != 0 {
		goto q
	}
r:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = i
f:
	az = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	if az != 0 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, _consts[75]))
	if aA != 2 {
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, _consts[76]))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+28))
	e = m.T0[aC].(func(*base.Module, int32) int32)(m, 25549620)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, _consts[76]))
	J = *(*int32)(unsafe.Add(a, uint32(aE)+32))
	if J == 0 {
		c = e
		goto b
	}
	aF = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	if aF == 1 {
		goto s
	}
t:
	aH = m.T0[J].(func(*base.Module, int32, int32) int32)(m, 25549620, e)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != 0 {
		c = e
		goto b
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aJ&64 != 0 {
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	K = aK - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto i
	}
	Fn9438(m, e)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
i:
	aM = *(*int32)(unsafe.Add(a, _consts[76]))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+28))
	f = m.T0[aN].(func(*base.Module, int32) int32)(m, 25549620)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, _consts[76]))
	L = *(*int32)(unsafe.Add(a, uint32(aP)+32))
	if L == 0 {
		c = f
		goto b
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	if aQ == 1 {
		goto u
	}
v:
	aS = m.T0[L].(func(*base.Module, int32, int32) int32)(m, 25549620, f)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS != 0 {
		c = f
		goto b
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if aU&64 != 0 {
		goto j
	}
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	N = aV - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N != 0 {
		goto j
	}
	Fn9438(m, f)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
j:
	aX = *(*int32)(unsafe.Add(a, _consts[76]))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+28))
	g = m.T0[aY].(func(*base.Module, int32) int32)(m, 25549620)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if g == 0 {
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[76]))
	O = *(*int32)(unsafe.Add(a, uint32(a0)+32))
	if O == 0 {
		c = g
		goto b
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	if a1 == 1 {
		goto w
	}
x:
	a3 = m.T0[O].(func(*base.Module, int32, int32) int32)(m, 25549620, g)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 != 0 {
		c = g
		goto b
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if a5&64 != 0 {
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	P = a6 - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		goto c
	}
	Fn9438(m, g)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if p != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	bC = *(*int32)(unsafe.Add(a, _consts[78]))
	if bC != 0 {
		goto d
	}
	ap = 0
	Fn8924(m, ap, 2, 9121018, ap)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
d:
	m.G0 = b + 304
	return
a:
	return
b:
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	B = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if B != 0 {
		goto A
	}
	D = t
B:
	bi = Fn11736(m, b+32, D, 0)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bk = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ad = ac
	ae = D
	af = bk
C:
	if t != 0 {
		goto D
	}
E:
	E = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = ae
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bl&64 != 0 {
		u = E
		goto k
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	ah = bm - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		u = E
		goto k
	}
	Fn9438(m, c)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ai == 0 {
		goto F
	}
	u = ai
k:
	F = 0
	bo = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*uint8)(unsafe.Add(a, uint32(u+bo)+16)) = uint8(F)
	d = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if d == F {
		k = F
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(bp) <= uint32(h) {
		goto G
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bq&64 != 0 {
		goto l
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	if br != 1 {
		goto l
	}
	n = Fn9490(m, d, 1, h, 24)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = h
	bt = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = bt & -513
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	k = n
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	by = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if by&64 != 0 {
		goto H
	}
	an = 262
I:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = an
	goto d
J:
	bg = 0
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(bg)
	c = j
	goto b
p:
	aa = 0
	Fn8924(m, aa, 2, 8896446, aa)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
n:
	*(*int32)(unsafe.Add(a, uint32(b))) = 256
	Fn9533(m, 1, 8518069, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto d
q:
	I = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ax = *(*int32)(unsafe.Add(a, uint32(I)+12))
	base.MemoryCopy(m, I+ax+16, G, i)
	goto r
h:
	a8 = *(*int32)(unsafe.Add(a, _consts[79]))
	a9 = Fn4936(m, b+48, a8, 1)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 == -1 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[79]))
	j = Fn9485(m, q&-8+24)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = q
	y = 0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	Q = j + 16
	if q == y {
		goto J
	}
	R = -1
	r = int32(*(*int8)(unsafe.Add(a, _consts[80])))
	l = y
	z = Q
	A = 0
	S = q
	s = b + 48
K:
	if l < r {
		goto L
	}
	T = l
	U = A
	V = s
M:
	W = U & 65535
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(W&int32(int64(R<<(uint(r)%32))^int64(R)))+uint32(_consts[81]))))
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(bd)
	X = 1
	Y = z + X
	Z = S - X
	if Z != 0 {
		l = T - r
		z = Y
		A = int32(uint32(W) >> (uint(r) % 32))
		S = Z
		s = V
		goto K
	}
	be = 0
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(be)
	c = j
	goto b
s:
	aG = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	if aG == 0 {
		c = e
		goto b
	}
	goto t
u:
	aR = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	if aR == 0 {
		c = f
		goto b
	}
	goto v
w:
	a2 = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	if a2 == 0 {
		c = g
		goto b
	}
	goto x
L:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	T = l + 8
	U = int32(int64(A) | int64(bc<<(uint(l)%32)))
	V = s + 1
	goto M
A:
	ab = *(*int32)(unsafe.Add(a, uint32(B)+12))
	C = ab + t
	bh = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(C) < uint32(bh) {
		ad = B
		ae = C
		af = ab
		goto C
	}
	D = C
	goto B
D:
	ag = 16
	base.MemoryCopy(m, ad+af+ag, c+ag, t)
	goto E
F:
	bx = *(*int32)(unsafe.Add(a, _consts[83]))
	k = bx
	goto e
G:
	k = d
	goto e
l:
	o = Fn9485(m, h&-8+24)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = h
	*(*int64)(unsafe.Add(a, uint32(o))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(h) < uint32(aj) {
		goto N
	}
	ak = aj
O:
	al = ak + 1
	if al != 0 {
		goto P
	}
Q:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bv&64 == 0 {
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	k = o
	goto e
N:
	ak = h
	goto O
P:
	am = 16
	base.MemoryCopy(m, o+am, d+am, al)
	goto Q
R:
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bw - 1
	goto S
H:
	an = 6
	goto I
y:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if bz&64 != 0 {
		goto m
	}
	bA = *(*int32)(unsafe.Add(a, uint32(p)))
	ao = bA - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = ao
	if ao != 0 {
		goto m
	}
	Fn9438(m, p)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	goto z
}
func Fn7517(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, al, b, j, K, am, z, an, ao, L, N, ap, A, c, B, aq int32
	var ar, O, as, at, P, Q, R, k, v, C, S, T, au, D, E, F int32
	var G, av, l, n, aw, g, h, H, w, o, ax, ay, az, aA, aB, aC int32
	var U, aD, V, e, aE, x, aF, aG, W, y, aH, aI, X, aJ, aK, aL int32
	var p, aM, aN, aO, aP, Y, Z, aQ, aa, aR, q, aS, aT, aU, aV, aW int32
	var f, r, aX, aY, aZ, ab, a0, ac, ad, a1, ae, a2, s, a3, a4, a5 int32
	var t, a6, a7, a8, a9, u, ba, bb, af, bc, bd, be, bf, ag, bg, ah int32
	var bh int32
	var I, bi, i float64
	var J, ai, aj, ak int64
	_ = az
	d = 0
	al = m.G0
	b = al - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(j-6) <= 4294967290 {
		goto r
	}
	z = l0 + 48
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if an == 6 {
		goto s
	}
	L = 1
	N = Fn9542(m, z, L)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if N != 0 {
		A = N
		goto i
	}
	D = 9
	E = z
	F = L
	G = 4
j:
	Fn9525(m, D, F, 0, G, E)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
d:
	m.G0 = b + 144
	return
t:
	ah = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = -4294967295
	Fn11865(m, ah, 9228203, b+16)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	ag = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	Fn11865(m, ag, 9228203, b)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	w = A + 16
	if l2 == 0 {
		goto f
	}
	o = Fn9227(m, w, c)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = o
	ay = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ay
	az = Fn11843(m, b+104, 0, 8952237, b+80)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if aB&64 != 0 {
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	U = aC - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = U
	if U != 0 {
		goto f
	}
	Fn9438(m, o)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
f:
	V = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if V <= 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	e = Fn9111(m, b+112, 32, 8952277, b - -64)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	J = base.I64_extend_i32_u(e) + base.I64_extend_i32_u(c)
	if 4294967296 <= uint64(J) {
		goto u
	}
	if J == 4294967295 {
		goto t
	}
	x = Fn9485(m, base.I32_wrap_i64(J)+1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if c == 0 {
		goto k
	}
	if c == 0 {
		goto k
	}
	base.MemoryCopy(m, x, w, c)
k:
	if e == 0 {
		goto l
	}
	if e == 0 {
		goto l
	}
	base.MemoryCopy(m, c+x, b+112, e)
l:
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(c+x+e))) = uint8(aG)
	W = e + c
	y = x
w:
	if base.F64_eq(i, float64(-1)) != 0 {
		goto m
	}
	if base.F64_le(i, float64(1.844674407370955e+13))&base.F64_ge(i, float64(0)) != 0 {
		goto m
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if 0 < aH {
		goto x
	}
y:
	X = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if X != 0 {
		goto z
	}
A:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 18446744073709
	Fn9533(m, 5, 8429284, b+48)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	aw = *(*int32)(unsafe.Add(a, _consts[84]))
	i = base.F64_convert_i32_s(aw)
	g = l
	h = n
	H = l1 + 8
	goto e
B:
	bi = *(*float64)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	i = bi
	g = k
	h = v
	H = l1 + 8
	goto e
C:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	i = I
	g = k
	h = v
	H = l1 + 8
	goto e
n:
	if uint32(j) < 3 {
		l = d
		n = d
		goto c
	}
	k = l0 + 80
	if j == 3 {
		l = k
		n = d
		goto c
	}
	v = l0 + 96
	if j != 5 {
		l = k
		n = v
		goto c
	}
	C = l0 + 112
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if S == 5 {
		goto B
	}
	if S == 1 {
		l = k
		n = v
		goto c
	}
	T = 5
	I = Fn9551(m, C, T)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if base.F64_eq(I, I) != 0 {
		goto C
	}
	D = 9
	E = C
	F = T
	G = 21
	goto j
o:
	D = P
	E = Q
	F = R
	G = 0
	goto j
r:
	K = 1
	Fn9524(m, K, 5)
	a = m.M
	am = m.ExcPending
	if am == 0 {
		P = K
		Q = d
		R = d
		goto o
	}
a:
	return
i:
	c = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if j == 1 {
		l = d
		n = d
		goto c
	}
	B = l0 - -64
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aq == 4 {
		goto D
	}
	O = 2
	as = Fn9548(m, B, b+108, O)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as != 0 {
		goto n
	}
	P = 9
	Q = B
	R = O
	goto o
s:
	ao = *(*int32)(unsafe.Add(a, uint32(z)))
	A = ao
	goto i
D:
	ar = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ar
	goto n
v:
	W = c
	y = w
	goto w
m:
	ai = base.I64_trunc_sat_f64_s(base.F64_mul(i, float64(1e+06)))
	aj = 1000000
	ak = base.I64_div_s(ai, aj)
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ai - ak*aj
	aL = *(*int32)(unsafe.Add(a, uint32(b)+104))
	p = Fn9276(m, y, W, 8, 2, aL, b+112, 0, b+96, b+100)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if 0 < aN {
		goto E
	}
F:
	if p == 0 {
		goto G
	}
H:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aa != 0 {
		goto I
	}
J:
	if p == 0 {
		goto K
	}
	if g == 0 {
		goto p
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	a3 = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if a3 != 0 {
		goto L
	}
	Fn11797(m, s+8)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 0
p:
	if h == 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	a6 = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if a6 != 0 {
		goto M
	}
	Fn11797(m, t+8)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = 6
	a9 = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = a9
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if u == 0 {
		goto h
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if ba&64 != 0 {
		goto h
	}
	bb = *(*int32)(unsafe.Add(a, uint32(u)))
	af = bb - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = af
	if af != 0 {
		goto h
	}
	Fn9438(m, u)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
h:
	bd = *(*int32)(unsafe.Add(a, uint32(p)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(l1))) = bd
	be = int32(*(*uint16)(unsafe.Add(a, uint32(p)+64)))
	bf = be | 16
	*(*uint16)(unsafe.Add(a, uint32(p)+64)) = uint16(bf)
	goto d
x:
	Fn9438(m, y)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto y
z:
	Fn9438(m, X)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto A
E:
	Fn9438(m, y)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	aP = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aP
	Y = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if Y != 0 {
		goto N
	}
	Z = 8589576
O:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Z
	Fn8924(m, 0, 2, 9233029, b+32)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto H
N:
	Z = Y + 16
	goto O
I:
	Fn9438(m, aa)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto J
K:
	if g == 0 {
		goto q
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	aS = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if aS != 0 {
		goto P
	}
	Fn11797(m, q+8)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 4
	aW = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aW
q:
	f = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if f == 0 {
		goto b
	}
	if h != 0 {
		goto Q
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ad&64 != 0 {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(f)))
	ae = a1 - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	if ae != 0 {
		goto b
	}
	if ad&128 != 0 {
		goto R
	}
	Fn9438(m, f)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(H))) = 2
	goto d
P:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn9634(m, q, aT)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto q
Q:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	aX = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if aX != 0 {
		goto S
	}
	Fn11797(m, r+8)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = ab
	a0 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if a0&64 != 0 {
		goto T
	}
	ac = 262
U:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = ac
	goto b
S:
	Fn9637(m, r, f)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto b
T:
	ac = 6
	goto U
R:
	Fn27978(m, f)
	a = m.M
	goto b
L:
	Fn9634(m, s, 0)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto p
M:
	Fn9636(m, t)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn8547(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int64 {
	a := m.M
	var c, x, G, H, t, I, u, at, J, K, au, L, av, aw, ax, i int64
	var y, ay, N, O, az, aA, P, aB, aC, aD, j, z, aE, b int64
	var e, f, aF, Q, A, R, k, S, aG, T, aH, l, U, aI, V, aJ int32
	var aK, aL, W, aM, X, B, aN, C, aO, Y, aP, aQ, aR, aS, n, Z int32
	var aT, aa, aU, aV, ab, D, d, g, aW, aX, o, aY, aZ, h, a0, ac int32
	var ad, ae, af, a1, a2, v, a3, ag, ah, E, a4, ai, a5, a6, p, aj int32
	var a7, ak, a8, a9, ba, al, q, am, bb, an, bc, w, bd, be, bf, r int32
	var ao, bg, ap, bh, bi, bj, bk, s, aq, bl, ar, bm, bn, as, F int32
	c = 0
	e = m.G0
	f = e + -64
	m.G0 = f
	switch l3 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		b = c
		goto a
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
	case 8:
		goto x
	case 9:
		goto y
	case 10:
		goto z
	case 11:
		goto A
	case 12:
		goto B
	case 13:
		goto C
	case 14:
		goto D
	case 15:
		goto E
	default:
	}
	as = 28
	F = l0 + as
	if F != 0 {
		goto F
	}
c:
	b = -1
a:
	m.G0 = f - -64
	return b
E:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	aq = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if aq&64 != 0 {
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, uint32(s)))
	ar = bl - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = ar
	if ar != 0 {
		goto d
	}
	if aq&128 != 0 {
		goto G
	}
	Fn9438(m, s)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	bn = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = bn
	b = c
	goto a
C:
	aE = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+20)))
	b = aE
	goto a
B:
	aA = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+20)))
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	P = int64(*(*uint32)(unsafe.Add(a, uint32(bj)+12)))
	if uint64(l2) < 16 {
		goto e
	}
	if l1 == 0 {
		goto H
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch bk {
	case 0:
		goto I
	case 1:
		goto J
	case 2:
		goto K
	default:
	}
e:
	Fn27552(m, l0+28, 18, 0)
	a = m.M
H:
	z = -1
L:
	if z < 0 {
		goto c
	}
	*(*uint32)(unsafe.Add(a, uint32(l0)+20)) = uint32(z)
	b = c
	goto a
z:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if ao&64 != 0 {
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(r)))
	ap = bg - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = ap
	if ap != 0 {
		goto f
	}
	if ao&128 != 0 {
		goto M
	}
	Fn9438(m, r)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
f:
	bi = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bi
	b = c
	goto a
y:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	a6 = 0
	*(*uint8)(unsafe.Add(a, uint32(ai+a5)+16)) = uint8(a6)
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	aj = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if aj&64 != 0 {
		goto g
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(p)))
	ak = a7 - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = ak
	if ak != 0 {
		goto g
	}
	if aj&128 != 0 {
		goto N
	}
	Fn9438(m, p)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
g:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0))) = a9
	ba = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ba
	al = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if al == 0 {
		b = c
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if am&64 != 0 {
		goto h
	}
	bb = *(*int32)(unsafe.Add(a, uint32(q)))
	an = bb - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	if an != 0 {
		goto h
	}
	if am&128 != 0 {
		goto O
	}
	Fn9438(m, q)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
h:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if bd&64 == 0 {
		goto P
	}
Q:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(bf))) = w
	b = c
	goto a
A:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	N = base.I64_extend_i32_u(ab)
	if uint64(4294967295-l2) < uint64(N) {
		goto R
	}
	O = l2 + N
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	az = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	if uint64(O) <= uint64(az) {
		goto S
	}
	g = base.I32_wrap_i64(O)
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aW&64 != 0 {
		goto n
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if aX != 1 {
		goto n
	}
	o = Fn9490(m, d, 1, g, 24)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = g
	aZ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aZ & -513
	v = o
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = v
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ag = v
	ah = a3
T:
	E = base.I32_wrap_i64(l2)
	if E != 0 {
		goto U
	}
V:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = a4 + E
	b = l2
	goto a
x:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if Z&64 != 0 {
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, uint32(n)))
	aa = aT - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = aa
	if aa != 0 {
		goto i
	}
	if Z&128 != 0 {
		goto W
	}
	Fn9438(m, n)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
i:
	aV = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aV
	b = c
	goto a
w:
	ay = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+4)))
	b = ay
	goto a
v:
	au = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+4)))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = int64(*(*uint32)(unsafe.Add(a, uint32(aR)+12)))
	if uint64(l2) < 16 {
		goto j
	}
	if l1 == 0 {
		goto X
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch aS {
	case 0:
		goto Y
	case 1:
		goto Z
	case 2:
		goto aa
	default:
	}
j:
	Fn27552(m, l0+28, 18, 0)
	a = m.M
X:
	y = -1
ab:
	if y < 0 {
		goto c
	}
	*(*uint32)(unsafe.Add(a, uint32(l0)+4)) = uint32(y)
	b = c
	goto a
t:
	Y = l0 + 28
	if 8 <= uint64(l2) {
		goto ac
	}
	K = -1
ad:
	b = K
	goto a
s:
	if uint64(l2) <= 63 {
		goto ae
	}
	I = -1
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	u = 0
	*(*int64)(unsafe.Add(a, uint32(l1))) = u
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = u
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = I
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = 0
	*(*int64)(unsafe.Add(a, uint32(l1))) = 220
	at = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = at
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = int64(*(*uint32)(unsafe.Add(a, uint32(aO)+12)))
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = J
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = J
	b = 64
	goto a
r:
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	aM = *(*int32)(unsafe.Add(a, uint32(W)+12))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = base.I64_extend_i32_u(aM - X)
	if uint64(l2) < uint64(H) {
		goto af
	}
	t = H
ag:
	if t == 0 {
		b = c
		goto a
	}
	B = base.I32_wrap_i64(t)
	if B != 0 {
		goto ah
	}
ai:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aN + B
	b = t
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	b = c
	goto a
u:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	S = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if S&64 != 0 {
		goto k
	}
	aG = *(*int32)(unsafe.Add(a, uint32(k)))
	T = aG - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	if T != 0 {
		goto k
	}
	if S&128 != 0 {
		goto aj
	}
	Fn9438(m, k)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if U&64 != 0 {
		goto p
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l)))
	V = aI - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		goto p
	}
	if U&128 != 0 {
		goto ak
	}
	Fn9438(m, l)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
p:
	Fn9438(m, l0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	b = c
	goto a
D:
	*(*int64)(unsafe.Add(a, uint32(e+-8))) = -4294967281
	*(*int64)(unsafe.Add(a, uint32(e+-16))) = 55834574860
	*(*int64)(unsafe.Add(a, uint32(e+-24))) = 42949672969
	*(*int64)(unsafe.Add(a, uint32(e+-32))) = 47244640264
	*(*int64)(unsafe.Add(a, uint32(e+-40))) = 30064771078
	*(*int64)(unsafe.Add(a, uint32(e+-48))) = 17179869187
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 8589934593
	*(*int64)(unsafe.Add(a, uint32(f))) = 20
	aF = m.G0
	Q = aF - 16
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = f
	A = f
	x = int64(1) << (uint(base.I64_extend_i32_u(int32(5))) % 64)
al:
	R = A + 4
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = R
	G = int64(*(*int32)(unsafe.Add(a, uint32(A))))
	if 0 <= G {
		A = R
		x = x | int64(1)<<(uint(G)%64)
		goto al
	}
	b = x
	goto a
aj:
	Fn27978(m, k)
	a = m.M
	goto k
b:
	return 0
ak:
	Fn27978(m, l)
	a = m.M
	Fn9438(m, l0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	b = c
	goto a
af:
	t = l2
	goto ag
ah:
	base.MemoryCopy(m, l1, W+X+16, B)
	goto ai
ae:
	C = l0 + 28
	if C != 0 {
		goto am
	}
an:
	goto c
am:
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = 18
	goto an
ac:
	aP = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aQ
	K = 8
	goto ad
l:
	if i < 0 {
		goto j
	}
	if uint64(i) <= uint64(L) {
		y = i
		goto ab
	}
	goto j
Y:
	ax = *(*int64)(unsafe.Add(a, uint32(l1)))
	i = ax
	goto l
aa:
	aw = *(*int64)(unsafe.Add(a, uint32(l1)))
	i = aw + L
	goto l
Z:
	av = *(*int64)(unsafe.Add(a, uint32(l1)))
	i = av + au
	goto l
W:
	Fn27978(m, n)
	a = m.M
	goto i
R:
	D = l0 + 28
	if D != 0 {
		goto ao
	}
ap:
	goto c
ao:
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(D))) = 14
	goto ap
S:
	ag = d
	ah = ab
	goto T
n:
	h = Fn9485(m, g&-8+24)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(ac) < uint32(g) {
		goto aq
	}
	ad = g
ar:
	ae = ad + 1
	if ae != 0 {
		goto as
	}
at:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if a1&64 != 0 {
		v = h
		goto o
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = a2 - 1
	v = h
	goto o
aq:
	ad = ac
	goto ar
as:
	af = 16
	base.MemoryCopy(m, h+af, d+af, ae)
	goto at
U:
	base.MemoryCopy(m, ag+ah+16, l1, E)
	goto V
N:
	Fn27978(m, p)
	a = m.M
	goto g
O:
	Fn27978(m, q)
	a = m.M
	goto h
P:
	be = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = be + 1
	goto Q
M:
	Fn27978(m, r)
	a = m.M
	goto f
m:
	if j < 0 {
		goto e
	}
	if uint64(j) <= uint64(P) {
		z = j
		goto L
	}
	goto e
I:
	aD = *(*int64)(unsafe.Add(a, uint32(l1)))
	j = aD
	goto m
K:
	aC = *(*int64)(unsafe.Add(a, uint32(l1)))
	j = aC + P
	goto m
J:
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	j = aB + aA
	goto m
G:
	Fn27978(m, s)
	a = m.M
	goto d
F:
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = as
	goto c
}
func Fn9392(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var an, b, E, F, G, ao, H, I, ap, x, h, n, J, e, aq, f int32
	var g, K, ar, as, at, au, av, L, aw, ax, d, ay, az, N, aA, O int32
	var aB, P, aC, y, Q, aD, aE, aF, aG, aH, i, aI, R, aJ, z, aK int32
	var S, t, r, j, T, aL, U, aM, A, V, aN, aO, aP, aQ, aR, o int32
	var aS, W, aT, B, aU, aV, k, u, X, v, Y, aW, Z, C, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, a5, l, a6, a7, a8, a9, q, s, D, ba int32
	var bb, aa, ab, ac, ad, p, ae, bc, af, bd, be, bf, bg, bh, bi, ag int32
	var bj, ah, w, bk, ai, bl, bm, aj, ak, c int32
	var bn, bo, al, bp, bq, am, br float64
	_, _ = aZ, a2
	an = m.G0
	b = an - 96
	m.G0 = b
	E = 1
	F = l4 + int32(uint32(l2)>>3)&536870908
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if int32(uint32(G)>>(uint(l2)%32))&E != 0 {
		c = E
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(F))) = int32(int64(G) | int64(int32(1)<<(uint(l2)%32)))
	H = ao + l2<<5
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if 0 <= I {
		goto m
	}
n:
	ad = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if ad == 0 {
		goto e
	}
	p = ad
o:
	ae = 0
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	af = *(*int32)(unsafe.Add(a, uint32(p)+44))
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(bc+af*24))))
	if bd&974 != 0 {
		c = ae
		goto a
	}
	be = Fn9392(m, l0, l1, af, l3, l4)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto c
	}
	if be == 0 {
		c = ae
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if bg < 0 {
		goto p
	}
	bm = *(*int32)(unsafe.Add(a, uint32(p)+56))
	aj = bm
q:
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if ak != 0 {
		p = ak
		goto o
	}
e:
	c = 1
a:
	m.G0 = b + 96
	return c
m:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	x = I
	h = ap
	n = 0
r:
	J = x * 36
	e = h + J
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	f = aq + x*28
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	if uint32(g) <= 152 {
		goto s
	}
	switch g - 168 {
	case 0, 15:
		goto j
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto g
	default:
	}
	if g != 153 {
		goto g
	}
j:
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if at != l2 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if au == l2 {
		goto d
	}
	q = h
	s = n
f:
	D = q + J
	ba = *(*int32)(unsafe.Add(a, uint32(D)))
	if l2 != ba {
		goto t
	}
	ab = 24
u:
	ac = *(*int32)(unsafe.Add(a, uint32(ab+D)))
	if 0 <= ac {
		x = ac
		h = q
		n = s
		goto r
	}
	goto n
d:
	d = 0
	if 3 < uint32((g-1)&255) {
		c = d
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	az = *(*int32)(unsafe.Add(a, uint32(e)+20))
	N = *(*int32)(unsafe.Add(a, uint32(ay+az*24)))
	if N&1022 == 32 {
		q = h
		s = n
		goto f
	}
	if N&974 != 0 {
		c = d
		goto a
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	if aA == 0 {
		c = d
		goto a
	}
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = O
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if l2 == aB {
		goto v
	}
	Q = 0
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(f)+25)))
	if aD != 1 {
		t = Q
		r = h
		j = n
		goto h
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if aE&2 != 0 {
		goto w
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	aH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	i = aG + aH<<4
x:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if aI&254 != 4 {
		t = Q
		r = i
		j = n
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	z = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = R
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	S = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aK
	t = z
	r = S
	j = R
h:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T
	aL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if l2 == aL {
		goto y
	}
	V = 0
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+26)))
	if aN != 1 {
		k = r
		u = V
		goto i
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if aO&2 != 0 {
		goto z
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	aR = *(*int32)(unsafe.Add(a, uint32(f)+8))
	o = aQ + aR<<4
A:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if aS&254 != 4 {
		k = r
		u = V
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	aT = *(*int32)(unsafe.Add(a, uint32(o)+4))
	B = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	aU = *(*int32)(unsafe.Add(a, uint32(o)))
	aV = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aU
	k = W
	u = B
i:
	if t&255 == 0 {
		goto B
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	Y = u & 255
	if Y == 0 {
		goto C
	}
	if v == 26 {
		goto D
	}
	Z = v
E:
	C = Z & 255
	if C == 4 {
		goto F
	}
G:
	aY = *(*int32)(unsafe.Add(a, uint32(C<<2)+uint32(_consts[85])))
	aZ = m.T0[aY].(func(*base.Module, int32, int32, int32) int32)(m, b+48, b+80, b - -64)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(C<<2)+uint32(_consts[85])))
	a2 = m.T0[a1].(func(*base.Module, int32, int32, int32) int32)(m, b, b+32, b+16)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto c
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if a4 == 5 {
		goto H
	}
	bq = Fn11645(m, b+48)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto c
	}
	am = bq
I:
	br = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_eq(am, br) != 0 {
		goto k
	}
	c = d
	goto a
g:
	av = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if av != l2 {
		goto d
	}
	L = 0
	if g == 72 {
		c = L
		goto a
	}
	if g == 147 {
		c = L
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if aw == l2 {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ax != l2 {
		q = h
		s = n
		goto f
	}
	goto d
s:
	if g == 22 {
		goto j
	}
	if base.B2i32(g != 78)&base.B2i32(g != 126) != 0 {
		goto g
	}
	K = 0
	ar = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ar != l2 {
		c = K
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if as != l2 {
		q = h
		s = n
		goto f
	}
	c = K
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 5
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	aC = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aC
	y = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_s(y)
	t = P
	r = h
	j = y
	goto h
w:
	aF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	i = aF
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 5
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = U
	aM = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aM
	A = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = base.F64_convert_i32_s(A)
	k = A
	u = U
	goto i
z:
	aP = *(*int32)(unsafe.Add(a, uint32(f)+8))
	o = aP
	goto A
k:
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a7 = Fn9392(m, l0, l1, a6, b+48, l4)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto c
	}
	if a7 == 0 {
		c = d
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	q = a9
	s = j
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	l = 4
	goto b
B:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	if base.B2i32(k == 0)&base.B2i32(X == 3) != 0 {
		goto l
	}
	switch X - 1 {
	case 0:
		goto J
	case 1:
		goto K
	case 2:
		goto L
	case 3:
	default:
		c = d
		goto a
	}
	if k != 1 {
		c = d
		goto a
	}
	l = 0
	goto b
L:
	if k != 1 {
		c = d
		goto a
	}
	l = 0
	goto b
K:
	if k != 0 {
		c = d
		goto a
	}
	l = 0
	goto b
J:
	if k != 0 {
		c = d
		goto a
	}
	l = 0
	goto b
C:
	if base.B2i32(j == 0)&base.B2i32(v == 3) != 0 {
		goto l
	}
	switch v - 1 {
	case 0:
		goto M
	case 1:
		goto N
	case 2:
	default:
		c = d
		goto a
	}
	if j != 1 {
		c = d
		goto a
	}
	l = 0
	goto b
N:
	if j != 0 {
		c = d
		goto a
	}
	l = 0
	goto b
M:
	if j != 0 {
		c = d
		goto a
	}
	l = 0
	goto b
D:
	aW = *(*int32)(unsafe.Add(a, uint32(f)+16))
	Z = aW
	goto E
F:
	if Y == 5 {
		goto O
	}
	bo = Fn11645(m, b - -64)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto c
	}
	al = bo
P:
	if base.F64_eq(al, float64(0)) != 0 {
		c = d
		goto a
	}
	goto G
O:
	bn = *(*float64)(unsafe.Add(a, uint32(b)+64))
	al = bn
	goto P
c:
	return 0
H:
	bp = *(*float64)(unsafe.Add(a, uint32(b)+48))
	am = bp
	goto I
t:
	bb = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if bb == l2 {
		goto Q
	}
	aa = 32
R:
	ab = aa
	goto u
Q:
	aa = 28
	goto R
p:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(p)+48))
	ag = *(*int32)(unsafe.Add(a, uint32(bh+bi*56)+20))
	if ag == 0 {
		goto e
	}
	bj = *(*int32)(unsafe.Add(a, uint32(p)+64))
	ah = ag
	w = 0
S:
	bk = *(*int32)(unsafe.Add(a, uint32(bj+w)))
	if l2 == bk {
		bl = *(*int32)(unsafe.Add(a, uint32(p)+56))
		aj = bl + w
		goto q
	}
	ai = ah - 1
	if ai != 0 {
		ah = ai
		w = w + 4
		goto S
	}
	goto e
	goto e
}
func Fn9660(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ai, d, c, e, aj, ak, al, am, an, E, F, l, ao, G, H, g int32
	var ap, r, I, J, k, aq, K, ar, s, n, as, L, at, o, N, au int32
	var t, u, i, O, v, P, w, Q, x, R, S, T, y, av, U, z int32
	var V, W, p, aw, h, ax, X, ay, f, az, aA, aB, b, aC, aD, Y int32
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, j, aV, aW, aX, Z, aY, aZ, A, aa, a0, ab, q, a1, a2, a3 int32
	var B, a4, ac, a5, ad, a6, ae, a7, a8, a9, ba, bb, af, bc, bd, be int32
	var bf, bg, C, ag, bh, D int32
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, ah, br, bs, bt, bu, bv int64
	_, _, _, _, _, _, _, _, _ = aE, aH, aI, aJ, aL, aM, aO, a8, bb
	ai = m.G0
	d = ai - 80
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c == 0 {
		D = -1
		goto g
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	switch e - 4 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	if 1 < uint32(e) {
		goto e
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	o = an
h:
	N = base.I32_extend8_s(o)
	if 57 < N {
		goto d
	}
	if N <= 47 {
		goto m
	}
n:
	t = c + 16
	u = d + 4
	i = 0
	O = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	v = base.B2i32(O == 45)
	P = t + v
	w = int32(*(*int8)(unsafe.Add(a, uint32(P))))
	if base.B2i32(w == 48)&base.B2i32(2 <= uint32(e)) != 0 {
		h = i
		goto b
	}
	Q = e - v
	if 10 < Q {
		h = i
		goto b
	}
	if base.B2i32(Q == 10)&base.B2i32(51 <= w) != 0 {
		h = i
		goto b
	}
	x = w - 48
	*(*int32)(unsafe.Add(a, uint32(u))) = x
	if O == 45 {
		goto o
	}
	R = 1
p:
	if e != R {
		goto q
	}
	p = x
r:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aw == 45 {
		goto s
	}
	if p < 0 {
		h = i
		goto b
	}
t:
	h = 1
b:
	if h == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	ax = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ax
c:
	D = 0
g:
	m.G0 = d + 80
	return D
d:
	X = c + 16
	ay = Fn27955(m, X)
	a = m.M
	f = Fn11779(m, 9291585, 6, X, ay, 9156674, 1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, _consts[83]))
	aB = m.G0
	b = aB - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = f
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if aC&64 == 0 {
		goto u
	}
	Y = 6
v:
	aE = 25635629
	aF = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	aG = 1
	*(*uint8)(unsafe.Add(a, _consts[86])) = uint8(aG)
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = Y
	bi = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bi
	bj = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bj
	bk = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bk
	aH = 25640724
	bl = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = bl
	bm = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = bm
	*(*int32)(unsafe.Add(a, _consts[92])) = 0
	*(*int64)(unsafe.Add(a, _consts[93])) = 0
	*(*int32)(unsafe.Add(a, _consts[90])) = 4
	bn = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bn
	aI = 25640760
	bo = *(*int64)(unsafe.Add(a, _consts[95]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bo
	*(*int32)(unsafe.Add(a, _consts[96])) = 0
	*(*int64)(unsafe.Add(a, _consts[97])) = 0
	*(*int32)(unsafe.Add(a, _consts[95])) = 8
	aJ = 25640756
	aK = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aK
	aL = 25640748
	bp = *(*int64)(unsafe.Add(a, _consts[99]))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = bp
	aM = 25640740
	bq = *(*int64)(unsafe.Add(a, _consts[100]))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = bq
	aN = 0
	*(*uint8)(unsafe.Add(a, _consts[98])) = uint8(aN)
	ah = 0
	*(*int64)(unsafe.Add(a, _consts[99])) = ah
	*(*int64)(unsafe.Add(a, _consts[100])) = ah
	aO = 25635604
	br = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = 0
	aP = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aP
	aQ = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aQ
	aR = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aR
	bs = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bs
	bt = *(*int64)(unsafe.Add(a, _consts[106]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bt
	bu = *(*int64)(unsafe.Add(a, _consts[107]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bu
	bv = *(*int64)(unsafe.Add(a, _consts[108]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bv
	aS = *(*int32)(unsafe.Add(a, _consts[109]))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = base.I64_rotl(br, int64(32))
	aT = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aT
	Fn11478(m, b+144, aA)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[109])) = 0
	j = Fn9477(m, 32768)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int32)(unsafe.Add(a, _consts[110])) = j
	*(*int32)(unsafe.Add(a, _consts[103])) = 8
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = j + 32768
	*(*int32)(unsafe.Add(a, uint32(j))) = j + 16
	aW = Fn11463(m)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, _consts[109]))
	if aW != 0 {
		goto w
	}
	q = Z
x:
	a1 = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, uint32(d+76))) = a1
	Fn11468(m, b+8)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, _consts[86])) = uint8(aF)
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+153)))
	if a3 == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+144))
	a4 = *(*int32)(unsafe.Add(a, uint32(B)))
	ac = a4 - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = ac
	if ac != 0 {
		goto i
	}
	Fn9438(m, B)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
i:
	m.G0 = b + 160
	ad = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ad&64 != 0 {
		goto f
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	ae = a6 - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	if ae != 0 {
		goto f
	}
	if ad&128 != 0 {
		goto y
	}
	Fn9438(m, f)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
f:
	if q == 0 {
		D = -1
		goto g
	}
	a8 = 25635872
	a9 = *(*int32)(unsafe.Add(a, _consts[110]))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+76))
	*(*int32)(unsafe.Add(a, _consts[110])) = ba
	bb = 25635680
	af = *(*int32)(unsafe.Add(a, _consts[111]))
	*(*int32)(unsafe.Add(a, _consts[111])) = af | 320
	Fn9832(m, d+8)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	Fn9865(m, l0, q+12, 1)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[111])) = af
	*(*int32)(unsafe.Add(a, _consts[110])) = a9
	Fn9833(m, d+8)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	Fn9684(m, q)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d)+76))
	C = bg
z:
	ag = *(*int32)(unsafe.Add(a, uint32(C)+8))
	Fn9438(m, C)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if ag != 0 {
		C = ag
		goto z
	}
	goto c
e:
	E = c + 16
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	l = base.I32_extend8_s(F)
	switch F - 34 {
	case 0, 5:
		goto A
	default:
	}
B:
	if e != 2 {
		o = l
		goto h
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	if at != 23899 {
		o = l
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23159960
	goto c
l:
	al = *(*int32)(unsafe.Add(a, uint32(c)+16))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c+20))))
	if al^1936482662|(am^101) != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	goto c
k:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aj == 1819047278 {
		goto C
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ak != 1702195828 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 3
	goto c
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	goto c
A:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(E+e-1))))
	if ao != l&255 {
		goto B
	}
	G = c + 17
	H = 0
	g = e - 2
	if g != 0 {
		goto D
	}
	ap = *(*int32)(unsafe.Add(a, _consts[83]))
	n = ap
E:
	if n == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	as = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if as&64 != 0 {
		goto F
	}
	L = 262
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = L
	goto c
D:
	r = 0
H:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(r+G))))
	if I == 92 {
		s = H
		goto j
	}
	if l&255 == I {
		s = H
		goto j
	}
	J = r + 1
	if g != J {
		r = J
		goto H
	}
	k = Fn9485(m, g&-8+24)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	K = k + 16
	if g != 0 {
		goto I
	}
J:
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(g+K))) = uint8(ar)
	s = k
j:
	n = s
	goto E
a:
	return 0
I:
	base.MemoryCopy(m, K, G, g)
	goto J
F:
	L = 6
	goto G
m:
	if o&255 != 45 {
		goto d
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if uint32((au-58)&255) < 246 {
		goto d
	}
	goto n
o:
	R = 2
	goto p
q:
	S = v ^ -1 + e
	T = x
	y = P + 1
K:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	U = (av - 48) & 255
	if 9 < uint32(U) {
		h = i
		goto b
	}
	z = T*10 + U
	*(*int32)(unsafe.Add(a, uint32(u))) = z
	V = 1
	W = S - V
	if W != 0 {
		S = W
		T = z
		y = y + V
		goto K
	}
	p = z
	goto r
s:
	if p-1 < 0 {
		h = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = 0 - p
	goto t
u:
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aD + 1
	Y = 262
	goto v
w:
	Fn9684(m, Z)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[110]))
	A = aZ
L:
	aa = *(*int32)(unsafe.Add(a, uint32(A)+8))
	Fn9438(m, A)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aa != 0 {
		A = aa
		goto L
	}
	ab = 0
	*(*int32)(unsafe.Add(a, _consts[109])) = ab
	q = ab
	goto x
y:
	Fn27978(m, f)
	a = m.M
	goto f
}
func Fn10832(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aq, l, ar, o, A, B, as, b, p, C, at, e, D, E, F, G int32
	var au, H, I, av, aw, ax, J, c, ay, az, K, aA, aB, q, aC, L int32
	var aD, N, aE, aF, aG, aH, O, aI, f, aJ, aK, P, i, Q, aL, R int32
	var aM, h, aN, S, aO, aP, aQ, aR, r, aS, aT, aU, aV, s, aW, T int32
	var aX, U, aY, aZ, t, a0, a1, a2, a3, a4, a5, a6, a7, a8, u, a9 int32
	var V, ba, W, bb, bc, bd, X, be, g, bf, bg, Y, j, Z, bh, aa int32
	var bi, v, k, ab, bj, bk, bl, ac, bm, bn, bo, bp, n, bq, br, ad int32
	var bs, bt, bu, bv, w, bw, ae, bx, af, by, bz, bA, bB, bC, bD, ag int32
	var ah, bE, bF, bG, bH, bI, x, bJ, ai, bK, aj, bL, bM, bN, bO, bP int32
	var bQ, y, bR, ak, bS, al, bT, bU, bV, bW, bX, bY, am, an, bZ, b0 int32
	var b1, ao, ap, b2, z, b3, b4, d int32
	var b5, b6, b7, b8 int64
	_, _, _, _ = a3, bC, bX, b0
	aq = m.G0
	l = aq - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + ar
	A = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if A == 12 {
		goto n
	}
	b = o
	p = A
o:
	if p&255 == 10 {
		goto p
	}
	e = b
	D = p
q:
	E = D & 255
	if E != 7 {
		goto r
	}
	if b != e {
		goto s
	}
	f = Fn9460(m)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 111669149697
	b5 = *(*int64)(unsafe.Add(a, uint32(b)))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aK
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	P = f
	i = f + 8
	Q = 2
t:
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	b6 = *(*int64)(unsafe.Add(a, uint32(b)))
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	R = l0 + aL
	aM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = aM
	*(*int64)(unsafe.Add(a, uint32(R))) = b6
	h = *(*int32)(unsafe.Add(a, uint32(i)))
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(aN) < 2 {
		goto u
	}
	S = Fn11278(m, h)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(i))) = S
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if aP&64 != 0 {
		r = S
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aQ - 1
	aR = *(*int32)(unsafe.Add(a, uint32(i)))
	r = aR
e:
	aS = Fn11274(m, r, 0)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aU)+12)) = aS
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = l0 + aV
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if aW == 0 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(s)))
	aX = *(*int32)(unsafe.Add(a, uint32(T)))
	U = aX - 1
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	if U != 0 {
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(s)))
	Fn11795(m, aY)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
f:
	d = l1 + 28
c:
	m.G0 = l + 16
	return d
n:
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	b = B
	p = as
	goto o
d:
	b3 = Fn10119(m, l0, z)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	d = b3
	goto c
v:
	b0 = 25491588
	b1 = *(*int32)(unsafe.Add(a, _consts[112]))
	ao = b1 - 1
	*(*int32)(unsafe.Add(a, _consts[112])) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ao == 0 {
		goto w
	}
x:
	b2 = int32(*(*uint8)(unsafe.Add(a, _consts[113])))
	if b2 != 1 {
		d = ap
		goto c
	}
	z = ap
	goto d
y:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	a0 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+256))
	if a1 == 0 {
		goto z
	}
	bO = Fn10569(m, e, 1, l1, l0)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = l0 + bQ
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(y)+9)))
	if bR == 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(y)))
	bS = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = bS - 1
	*(*int32)(unsafe.Add(a, uint32(ak))) = al
	if al != 0 {
		goto g
	}
	bT = *(*int32)(unsafe.Add(a, uint32(y)))
	Fn11795(m, bT)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
g:
	bV = *(*int32)(unsafe.Add(a, _consts[78]))
	if bV != 0 {
		goto A
	}
	if bO != 0 {
		goto B
	}
	d = l1 + 28
	goto c
p:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(C)+16)))
	e = C + 8
	D = at
	goto q
r:
	if E == 8 {
		goto y
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if F == 10 {
		goto C
	}
	H = e
	I = F
D:
	switch I&255 - 2 {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto H
	case 4:
		goto I
	case 5:
		goto J
	case 6:
		goto K
	case 7:
		goto L
	case 8, 9, 13, 15:
		goto M
	case 10:
		goto N
	case 11:
		goto O
	case 12:
		goto P
	case 14:
		goto Q
	case 16:
		goto R
	case 17:
		goto S
	default:
		J = 8710061
	}
T:
	c = J
b:
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	Fn11863(m, 2, 8678870, l)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	K = 0
	*(*int32)(unsafe.Add(a, uint32(l0+az)+8)) = K
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aA)+12)) = -1
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = l0 + aB
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if aC == K {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(q)))
	aD = *(*int32)(unsafe.Add(a, uint32(L)))
	N = aD - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	if N != 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	Fn11795(m, aE)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
h:
	aG = *(*int32)(unsafe.Add(a, _consts[78]))
	if aG == 0 {
		goto v
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = aH
	goto c
R:
	J = 8704188
	goto T
F:
	c = 8779819
	goto b
E:
	c = 8799752
	goto b
M:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	c = 8493834
	goto b
Q:
	c = 8894789
	goto b
P:
	c = 8890053
	goto b
J:
	c = 8414624
	goto b
O:
	c = 8837936
	goto b
N:
	c = 8838188
	goto b
L:
	c = 8868385
	goto b
I:
	c = 8757634
	goto b
H:
	c = 8493975
	goto b
G:
	c = 8459706
	goto b
K:
	av = *(*int32)(unsafe.Add(a, uint32(H)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	c = ax + 16
	goto b
C:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(G)+16)))
	H = G + 8
	I = au
	goto D
a:
	return 0
s:
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	aI = *(*int32)(unsafe.Add(a, uint32(O)))
	P = O
	i = e
	Q = aI + 1
	goto t
u:
	r = h
	goto e
z:
	a2 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if uint32(a2) < 1073741824 {
		goto i
	}
	a3 = Fn11492(m, t)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[78]))
	if a5 == 0 {
		goto i
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a6&6 != 0 {
		goto U
	}
V:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = l0 + a8
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if a9 == 0 {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(u)))
	ba = *(*int32)(unsafe.Add(a, uint32(V)))
	W = ba - 1
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	if W != 0 {
		goto j
	}
	bb = *(*int32)(unsafe.Add(a, uint32(u)))
	Fn11795(m, bb)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
j:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = bd
	goto c
i:
	if b != e {
		goto W
	}
	g = Fn9460(m)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(g))) = 111669149697
	b7 = *(*int64)(unsafe.Add(a, uint32(b)))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = bg
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	Y = g
	j = g + 8
	Z = 2
X:
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z
	b8 = *(*int64)(unsafe.Add(a, uint32(b)))
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aa = l0 + bh
	bi = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = bi
	*(*int64)(unsafe.Add(a, uint32(aa))) = b8
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	k = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if k == 0 {
		n = v
		goto k
	}
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(ab) < 2 {
		n = v
		goto k
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if bj&64 != 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ab - 1
	bk = *(*int32)(unsafe.Add(a, uint32(j)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+24))
	ac = bl
Z:
	bm = Fn11278(m, ac)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(bo)+24)) = bm
	bp = *(*int32)(unsafe.Add(a, uint32(j)))
	n = bp
k:
	bq = *(*int32)(unsafe.Add(a, uint32(n)+20))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+56))
	ad = m.T0[br].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(ad)+24))
	if bt == 0 {
		goto aa
	}
	bF = Fn11274(m, ad, 0)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bH)+12)) = bF
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = l0 + bI
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(x)+9)))
	if bJ == 0 {
		goto l
	}
	ai = *(*int32)(unsafe.Add(a, uint32(x)))
	bK = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = bK - 1
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	if aj != 0 {
		goto l
	}
	bL = *(*int32)(unsafe.Add(a, uint32(x)))
	Fn11795(m, bL)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
l:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = bN + 28
	goto c
U:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+a7)+8)) = 0
	goto V
W:
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	be = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = X
	j = e
	Z = be + 1
	goto X
Y:
	ac = k
	goto Z
aa:
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bu)+12)) = -1
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = l0 + bv
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(w)+9)))
	if bw == 0 {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(w)))
	bx = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = bx - 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = af
	if af != 0 {
		goto m
	}
	by = *(*int32)(unsafe.Add(a, uint32(w)))
	Fn11795(m, by)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
m:
	bA = *(*int32)(unsafe.Add(a, _consts[78]))
	if bA != 0 {
		goto ab
	}
	bC = 25491588
	bD = *(*int32)(unsafe.Add(a, _consts[112]))
	ag = bD - 1
	*(*int32)(unsafe.Add(a, _consts[112])) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ag == 0 {
		goto ac
	}
ad:
	bE = int32(*(*uint8)(unsafe.Add(a, _consts[113])))
	if bE == 1 {
		z = ah
		goto d
	}
	d = ah
	goto c
ab:
	bB = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = bB
	goto c
ac:
	*(*int32)(unsafe.Add(a, _consts[112])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto ad
A:
	bW = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = bW
	goto c
B:
	bX = 25491588
	bY = *(*int32)(unsafe.Add(a, _consts[112]))
	am = bY - 1
	*(*int32)(unsafe.Add(a, _consts[112])) = am
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if am == 0 {
		goto ae
	}
af:
	bZ = int32(*(*uint8)(unsafe.Add(a, _consts[113])))
	if bZ == 1 {
		z = an
		goto d
	}
	d = an
	goto c
ae:
	*(*int32)(unsafe.Add(a, _consts[112])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto af
w:
	*(*int32)(unsafe.Add(a, _consts[112])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto x
}
func Fn11285(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var J, K, L, N, O, q, P, Q, g, r, R, s, h, t, d, e int32
	var S, i, T, j, k, l, u, v, w, n, x, o, y, p, z, b int32
	var A, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, B, C int32
	var ah, D, E, c, F, ai, G, aj, ak, al, am, H, I, f, an int32
	_, _, _ = P, Y, ac
	J = m.G0
	m.G0 = J - 32
	K = m.G0
	if K < 0 {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if L == 0 {
		goto h
	}
i:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q&12 != 0 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = *(*int32)(unsafe.Add(a, uint32(g+(r|R)<<2)))
	if s == -1 {
		goto a
	}
	h = s + g
	t = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if t == l1 {
		b = h
		goto e
	}
	d = h
	e = t
k:
	S = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if S != r {
		goto b
	}
	if e == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i != T {
		goto b
	}
	j = 0
	if i == j {
		o = j
		goto f
	}
	k = e + 16
	l = l1 + 16
	u = i
l:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if v == w {
		goto m
	}
	o = v - w
f:
	if o == 0 {
		b = d
		goto e
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if y == -1 {
		goto a
	}
	p = y + g
	z = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if z != l1 {
		d = p
		e = z
		goto k
	}
	b = p
e:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if A != 0 {
		goto n
	}
o:
	V = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	W = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	X = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	H = V
	I = W
	f = b
p:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = H
	an = m.G0
	m.G0 = an + 32
	return f
g:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	O = Fn11766(m, l1+16, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = O
	goto i
c:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if ae&64 == 0 {
		goto q
	}
r:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	C = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = B + C
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ah + C
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = B * 24
	c = D + E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = F
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = D + (F|ai)<<2
	aj = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(G))) = E
	ak = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	al = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	am = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	H = ak
	I = al
	f = c
	goto p
a:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(aa) < uint32(ab) {
		goto c
	}
	ac = Fn11287(m, l0, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto d
	}
	goto c
s:
	Y = Fn11266(m, l0, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto d
	}
	goto a
j:
	if q&8 == 0 {
		goto s
	}
	P = Fn11265(m, l0, 0)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		goto c
	}
d:
	return 0
m:
	n = 1
	x = u - n
	if x != 0 {
		k = k + n
		l = l + n
		u = x
		goto l
	}
	o = j
	goto f
n:
	m.T0[A].(func(*base.Module, int32))(m, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto d
	}
	goto o
q:
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = af + 1
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ag & -17
	goto r
}
func Fn11565(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aO, c, b, d, J, aP, aQ, aR, aS, ag, ah, aT, aU, K, L, aV int32
	var ai, N, aj, y, z, aW, ak, aX, aY, al, O, am, P, A, aZ, a0 int32
	var an, a1, n, o, ao, ap, Q, R, S, a2, aq, T, f, a3, B, ar int32
	var C, as, U, a4, a5, h, V, a6, a7, W, at, au, D, av, E, X int32
	var aw, i, Y, ax, a8, a9, ba, bb, F, Z, j, e, g, p, G, bc int32
	var bd, be, bf, aa, bg, bh, bi, s, t, bj, bk, bl, bm, u, bn, bo int32
	var ay, bp, ab, bq, br, bs, bt, bu, ac, bv, v, bw, az, bx, by, bz int32
	var bA, ad, bB, aA, aB, bC, aC, bD, aD, bE, bF, bG, aE, bH, aF, w int32
	var q, aG, bI, aH, bJ, aI, bK, bL, r, bM, x, ae, bN, bO, bP, bQ int32
	var bR, bS, H, bT, bU, bV, bW, bX, bY, bZ, b0, b1, k, b2, b3, b4 int32
	var b5, aJ, aK, b6, af, b7, b8, b9, aL, ca, cb, cc, cd, ce, aM, cf int32
	var l, cg, ch, ci, I, cj, aN, ck, cl int32
	var cm int64
	_ = aT
	aO = m.G0
	c = aO - 48
	m.G0 = c
	b = l0
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+16))
	J = *(*int32)(unsafe.Add(a, uint32(d)+208))
	if l2 == 0 {
		goto o
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l2)))
	if d != aP {
		goto o
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	j = aQ
	e = aR
p:
	if 16 <= j {
		goto C
	}
	if j < 0 {
		goto D
	}
	aD = 0
	if j == aD {
		r = aD
		goto c
	}
q:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = bF
	Fn11869(m, 0, 9031698, c)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	return
E:
	*(*int32)(unsafe.Add(a, uint32(I))) = aN | 4
	Fn11565(m, l, l1, l2)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = cl & -5
	goto b
h:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bN&-1073741824 != 1073741824 {
		goto r
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	if bO&64 != 0 {
		goto F
	}
	H = b
G:
	bT = *(*int32)(unsafe.Add(a, uint32(H)+16))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+19)))
	if bU&64 == 0 {
		goto r
	}
	bV = Fn11547(m, H, l1)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	if bX&4 != 0 {
		b = H
		goto d
	}
r:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+208))
	if bZ == 0 {
		aM = x
		goto s
	}
	if x == 0 {
		goto H
	}
	k = x
I:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if b2&4 == 0 {
		goto J
	}
	if ae != 0 {
		aM = k
		goto s
	}
	cd = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn11553(m, cd, l1)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto b
c:
	bM = *(*int32)(unsafe.Add(a, _consts[78]))
	if bM != 0 {
		goto b
	}
	x = 0
	ae = r
	goto h
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if q == 0 {
		r = w
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 2 <= uint32(aG) {
		goto K
	}
	aI = q
L:
	bK = Fn11308(m, aI, l1)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if bK != -1 {
		goto b
	}
	x = 0
	ae = 1
	goto h
i:
	aF = -1
	if l2 == 0 {
		w = aF
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+4)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	w = aF
	goto e
t:
	aE = 0
	if J != 0 {
		r = aE
		goto c
	}
	Fn11544(m, n, d, l1)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	r = aE
	goto c
u:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	goto b
o:
	aS = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if aS != 0 {
		goto M
	}
N:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if aZ != 0 {
		goto i
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if a0 == 0 {
		goto i
	}
	an = 0
	if J != 0 {
		r = an
		goto c
	}
	Fn11541(m)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	r = an
	goto c
O:
	n = *(*int32)(unsafe.Add(a, uint32(A)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if o&14 == 0 {
		goto j
	}
	ao = *(*int32)(unsafe.Add(a, _consts[114]))
	if ao == 0 {
		goto P
	}
	f = ao
Q:
	a3 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if a3 == f {
		goto j
	}
	if o&8 != 0 {
		goto R
	}
S:
	if o&4 != 0 {
		goto T
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(n)+32))
	W = *(*int32)(unsafe.Add(a, uint32(a7)+20))
	if f == 0 {
		goto U
	}
	at = 1
	if W == f {
		X = at
		goto v
	}
	au = W
V:
	D = *(*int32)(unsafe.Add(a, uint32(au)+8))
	if D != 0 {
		goto W
	}
X:
	if D != 0 {
		X = at
		goto v
	}
	av = f
Y:
	E = *(*int32)(unsafe.Add(a, uint32(av)+8))
	if W != E {
		goto Z
	}
aa:
	X = base.B2i32(E != 0)
v:
	aw = X
ab:
	if aw == 0 {
		goto t
	}
j:
	i = n
	Y = o
w:
	if Y&16 != 0 {
		goto ac
	}
	ba = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if ba != 0 {
		goto ad
	}
	bb = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if bb&33554431 != 0 {
		goto ae
	}
	F = 0
af:
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	if l2 == 0 {
		j = Z
		e = F
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	j = Z
	e = F
	goto p
M:
	ag = d + 88
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ah == 0 {
		goto ag
	}
	K = ah
ah:
	L = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(L+(aV|K)<<2)))
	if ai == -1 {
		goto ai
	}
	N = ai + L
	aj = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if aj == l1 {
		P = N
		goto x
	}
	y = N
	z = aj
aj:
	aW = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if aW != K {
		goto k
	}
	if z == 0 {
		goto k
	}
	ak = *(*int32)(unsafe.Add(a, uint32(z)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ak != aX {
		goto k
	}
	aY = Fn27942(m, z+16, l1+16, ak)
	a = m.M
	if aY == 0 {
		P = y
		goto x
	}
k:
	al = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if al == -1 {
		goto ak
	}
	O = al + L
	am = *(*int32)(unsafe.Add(a, uint32(O)+20))
	if am != l1 {
		y = O
		z = am
		goto aj
	}
	P = O
x:
	A = P
y:
	if A != 0 {
		goto O
	}
	goto N
ag:
	aT = Fn11765(m, l1)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = aU
	goto ah
ai:
	A = 0
	goto y
ak:
	A = 0
	goto y
a:
	return
P:
	ap = *(*int32)(unsafe.Add(a, _consts[115]))
	if ap != 0 {
		goto al
	}
am:
	T = 0
z:
	f = T
	goto Q
al:
	Q = ap
an:
	R = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if R != 0 {
		goto ao
	}
ap:
	aq = *(*int32)(unsafe.Add(a, uint32(Q)+32))
	if aq != 0 {
		Q = aq
		goto an
	}
	goto am
ao:
	S = *(*int32)(unsafe.Add(a, uint32(R)+12))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if a2 != 1 {
		T = S
		goto z
	}
	if S != 0 {
		T = S
		goto z
	}
	goto ap
R:
	B = 0
	if f == B {
		h = B
		goto g
	}
	if f == d {
		h = B
		goto g
	}
	ar = d
aq:
	C = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	if C != 0 {
		goto ar
	}
as:
	if C == 0 {
		h = B
		goto g
	}
	as = Fn11323(m, f+88, l1)
	a = m.M
	if as == 0 {
		goto A
	}
	U = *(*int32)(unsafe.Add(a, uint32(as)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(U)+4)))
	if a4&4 == 0 {
		goto A
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(U)+20))
	if a5 == f {
		h = U
		goto g
	}
A:
	h = 0
g:
	if h != 0 {
		goto at
	}
au:
	if o&1 != 0 {
		goto j
	}
	goto S
ar:
	if f != C {
		ar = C
		goto aq
	}
	goto as
at:
	V = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if o&16 != 0 {
		i = h
		Y = V
		goto w
	}
	if V&16 == 0 {
		i = h
		Y = V
		goto w
	}
	goto au
T:
	a6 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if a6 != d {
		goto i
	}
	goto t
U:
	aw = 0
	goto ab
W:
	if f != D {
		au = D
		goto V
	}
	goto X
Z:
	if E != 0 {
		av = E
		goto Y
	}
	goto aa
ac:
	ax = -1
	if J != 0 {
		w = ax
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a8
	Fn11863(m, 8, 8968118, c+16)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	w = ax
	goto e
ad:
	if l2 == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	goto q
ae:
	F = i
	goto af
C:
	g = b + j
	p = 0
	if e == p {
		v = p
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if G&7296 == 0 {
		v = p
		goto f
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if bc != 0 {
		s = p
		t = G
		goto l
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	if bd&1 != 0 {
		s = p
		t = G
		goto l
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+208))
	if bf == 0 {
		s = p
		t = G
		goto l
	}
	aa = Fn11547(m, b, l1)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if bh&4 == 0 {
		v = aa
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)+4))
	s = aa
	t = bi
l:
	if t&128 == 0 {
		goto m
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if bj == 0 {
		goto m
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	if bk&2 != 0 {
		goto m
	}
	bl = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bm = m.G0
	u = bm - 16
	m.G0 = u
	bn = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(u))) = bn
	Fn11869(m, 0, 9031126, u)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	m.G0 = u + 16
	goto b
f:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch bw {
	case 0:
		goto av
	default:
	case 10:
		goto aw
	}
n:
	cm = *(*int64)(unsafe.Add(a, uint32(g)))
	bz = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bz
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cm
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	Fn11796(m, c+32)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ad == 0 {
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = bB | 32
	goto b
m:
	if t&7168 == 0 {
		v = s
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, _consts[114]))
	if ay == 0 {
		goto ax
	}
	ab = ay
ay:
	bq = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if ab == bq {
		goto az
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if br&8 == 0 {
		goto aA
	}
	bs = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+20))
	bu = Fn11543(m, bt, ab)
	a = m.M
	ac = bu
B:
	if ac != 0 {
		v = s
		goto f
	}
	Fn10064(m, e, 8480048)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto b
ax:
	bp = Fn10026(m)
	a = m.M
	ab = bp
	goto ay
az:
	ac = 1
	goto B
aA:
	ac = 0
	goto B
av:
	aA = 1
	aB = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aB&aA == 0 {
		x = v
		ae = aA
		goto h
	}
	if aB&4 == 0 {
		goto u
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(bC) < 1073741824 {
		goto u
	}
	aC = Fn11492(m, b)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if aC != 0 {
		b = aC
		goto d
	}
	goto b
aw:
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	bx = *(*int32)(unsafe.Add(a, uint32(az)+24))
	if bx == 0 {
		goto n
	}
	if e == 0 {
		goto n
	}
	Fn10104(m, az+24, e)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto n
D:
	w = j
	goto e
K:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if bI&64 == 0 {
		goto aB
	}
aC:
	aH = Fn11278(m, q)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aH
	aI = aH
	goto L
aB:
	*(*int32)(unsafe.Add(a, uint32(q))) = aG - 1
	goto aC
F:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bQ = Fn11325(m, 25636660, bP)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	H = bS
	goto G
s:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(cf) < 1073741824 {
		goto b
	}
	l = Fn11492(m, b)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	if aM == 0 {
		b = l
		goto d
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(ch)+19)))
	if ci&64 == 0 {
		b = l
		goto d
	}
	I = Fn11547(m, l, l1)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(I)))
	if aN&4 != 0 {
		b = l
		goto d
	}
	goto E
H:
	b0 = Fn11547(m, b, l1)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	k = b0
	goto I
J:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = b3 + 1
	b4 = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = b4 | 4
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l1
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if b5&64 != 0 {
		goto aD
	}
	aJ = 262
aE:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(aK)+208))
	af = 0
	Fn10032(m, b6, b, aK, af, 1, c+32, af, af)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = b8 & -5
	b9 = *(*int32)(unsafe.Add(a, uint32(b)))
	aL = b9 - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = aL
	if aL == 0 {
		goto aF
	}
	cb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cb&-1008 != 0 {
		goto b
	}
	Fn11207(m, b)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto b
aD:
	aJ = 6
	goto aE
aF:
	Fn11591(m, b)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn11693(m *base.Module, l0 int32) {
	a := m.M
	var Z, d, b, s, t, u, n, aa, ab, o, ac, ad, ae, v, af, w int32
	var ag, ah, x, ai, y, aj, z, ak, al, c, am, an, ao, ap, aq, A int32
	var ar, B, as, at, au, C, D, g, av, aw, i, ax, E, ay, az, j int32
	var aA, F, aB, aC, aD, aE, p, l, f, aF, G, aG, H, I, J, q int32
	var K, aH, aI, L, h, aJ, k, r, aK, aL, N, aM, aN, aO, aP, aQ int32
	var O, P, aR, Q, aS, aT, aU, aV, aW, R, aX, S, T, aY, aZ, a0 int32
	var a1, a2, U, V, a3, W, X, a4, a5, a6, Y, e, a7 int32
	var a8, a9 float64
	var ba, bb int64
	_ = aG
	Z = m.G0
	d = Z - 32
	m.G0 = d
	b = l0
e:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if s != 8 {
		goto l
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+20))
	aR = *(*int32)(unsafe.Add(a, uint32(P)+92))
	if aR != 0 {
		goto m
	}
	S = O
	T = P
n:
	aY = *(*int32)(unsafe.Add(a, uint32(T)+72))
	aZ = m.T0[aY].(func(*base.Module, int32, int32, int32) int32)(m, S, d+8, 19)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ != 0 {
		goto f
	}
	Fn11796(m, b)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a2
	bb = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b))) = bb
	goto e
c:
	m.G0 = d + 32
	return
o:
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	goto c
p:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if U == 10 {
		goto r
	}
	W = b
	X = U
s:
	switch X&255 - 2 {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	case 4:
		goto x
	case 5:
		goto y
	case 6:
		goto z
	case 7:
		goto A
	case 8, 9, 13, 15:
		goto B
	case 10:
		goto C
	case 11:
		goto D
	case 12:
		goto E
	case 14:
		goto F
	case 16:
		goto G
	case 17:
		goto H
	default:
		Y = 8710061
	}
I:
	e = Y
b:
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	Fn11871(m, 8563453, d)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto c
f:
	goto q
l:
	switch s - 2 {
	case 0, 1:
		goto J
	case 2:
		goto K
	case 3:
		goto L
	case 4:
		goto M
	case 5, 7:
		goto f
	case 6:
		goto p
	case 8:
		goto N
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	goto c
N:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)))
	b = aQ + 8
	goto e
J:
	ba = *(*int64)(unsafe.Add(a, uint32(b)))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn11863(m, 2, 9065325, 0)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	Fn11796(m, b)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aN
	*(*int64)(unsafe.Add(a, uint32(b))) = ba
	goto c
M:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	aa = int32(*(*int8)(unsafe.Add(a, uint32(n)+16)))
	if 57 < aa {
		goto O
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)+12))
	o = 0
	ac = Fn11629(m, n+16, ab, d+28, d+8, o, o, o)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	switch ac - 4 {
	case 0:
		goto P
	case 1:
		goto Q
	default:
	}
O:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if am&64 == 0 {
		goto R
	}
S:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn11863(m, 8192, 8943512, 0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, _consts[78]))
	if aq != 0 {
		goto T
	}
	Fn11796(m, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = au & 64
	if C != 0 {
		goto U
	}
	D = 262
V:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g == 0 {
		goto W
	}
	if C != 0 {
		goto X
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 2 <= uint32(az) {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aD & -513
g:
	aE = *(*int32)(unsafe.Add(a, uint32(b)))
	p = ao
Z:
	l = aE + 15 + p
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if uint32((f-97)&255) <= 25 {
		goto aa
	}
	if uint32((f-65)&255) <= 25 {
		goto ab
	}
	if 9 < uint32((f-48)&255) {
		goto d
	}
	I = f & 255
	if I == 57 {
		goto ac
	}
	J = f + 1
ad:
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(J)
	if I != 57 {
		goto d
	}
	q = 2
h:
	K = p - 1
	if K != 0 {
		p = K
		goto Z
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	L = aI + 1
	h = Fn9485(m, L&-8+24)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = L
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	r = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if r != 0 {
		goto ae
	}
af:
	aK = 0
	*(*uint8)(unsafe.Add(a, uint32(h+r+17))) = uint8(aK)
	aL = int32(base.Ui32(int32(3228001)) >> (uint(q<<3) % 32))
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(aL)
	N = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if N&64 != 0 {
		goto i
	}
	if N&128 != 0 {
		goto ag
	}
	Fn9438(m, k)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(b))) = h
d:
	goto c
L:
	a8 = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_add(a8, float64(1))
	goto c
K:
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = t + 1
	if t <= u {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	*(*int64)(unsafe.Add(a, uint32(b))) = 4746794007248502784
	goto c
ah:
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	goto c
Q:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if ai == 0 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	aj = *(*int32)(unsafe.Add(a, uint32(y)))
	z = aj - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	if z != 0 {
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
j:
	a9 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_add(a9, float64(1))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	goto c
P:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if ae == 0 {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	af = *(*int32)(unsafe.Add(a, uint32(v)))
	w = af - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
k:
	x = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if x != 2147483647 {
		goto ah
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = 4746794007248502784
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	goto c
a:
	return
R:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = an + 1
	goto S
T:
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if A&64 != 0 {
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	B = ar - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		goto d
	}
	if A&128 != 0 {
		goto ai
	}
	Fn9438(m, c)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto d
ai:
	Fn27978(m, c)
	a = m.M
	goto d
U:
	D = 6
	goto V
W:
	Fn11796(m, b)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	goto d
X:
	i = Fn9485(m, g&-8+24)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	E = i + 16
	if g != 0 {
		goto aj
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(g+E))) = uint8(ay)
	goto g
aj:
	base.MemoryCopy(m, E, c+16, g)
	goto ak
Y:
	j = Fn9485(m, g&-8+24)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	F = j + 16
	if g != 0 {
		goto al
	}
am:
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(g+F))) = uint8(aB)
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aC - 1
	goto g
al:
	base.MemoryCopy(m, F, c+16, g)
	goto am
aa:
	aF = base.B2i32(f&255 == 122)
	if f&255 == 122 {
		goto an
	}
	G = f + 1
ao:
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(G)
	if aF == 0 {
		goto d
	}
	q = 0
	goto h
an:
	G = 97
	goto ao
ab:
	aG = base.B2i32(f&255 == 90)
	if f&255 == 90 {
		goto ap
	}
	H = f + 1
aq:
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(H)
	if f&255 == 90 {
		q = 1
		goto h
	}
	goto d
ap:
	H = 65
	goto aq
ac:
	J = 48
	goto ad
ae:
	base.MemoryCopy(m, h+17, k+16, r)
	goto af
ag:
	Fn27978(m, k)
	a = m.M
	goto i
m:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 4
	Q = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Q
	aS = *(*int32)(unsafe.Add(a, uint32(b)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+92))
	aV = m.T0[aU].(func(*base.Module, int32, int32, int32, int32) int32)(m, Q, b, b, d+8)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV == 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	aX = *(*int32)(unsafe.Add(a, uint32(R)+20))
	S = R
	T = aX
	goto n
G:
	Y = 8704188
	goto I
u:
	e = 8779819
	goto b
t:
	e = 8799752
	goto b
B:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	e = 8493834
	goto b
F:
	e = 8894789
	goto b
E:
	e = 8890053
	goto b
y:
	e = 8414624
	goto b
D:
	e = 8837936
	goto b
C:
	e = 8838188
	goto b
A:
	e = 8868385
	goto b
x:
	e = 8757634
	goto b
w:
	e = 8493975
	goto b
v:
	e = 8459706
	goto b
z:
	a4 = *(*int32)(unsafe.Add(a, uint32(W)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	e = a6 + 16
	goto b
r:
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+16)))
	W = V + 8
	X = a3
	goto s
}
func Fn12044(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var bc, b, w, q, ae, C, af, bd, be, ag, D, x, bf, E, ah, d int32
	var bg, h, bh, ai, aj, ak, F, al, am, an, ao, bi, bj, bk, bl, G int32
	var bm, ap, bn, H, bo, bp, bq, br, aq, ar, bs, bt, i, as, bu, j int32
	var at, I, J, y, k, K, bv, au, av, aw, bw, L, c, e, r, bx int32
	var by, ax, bz, bA, ay, z, l, az, bB, aA, aB, aC, bC, s, aD, aE int32
	var aF, bD, t, A, aG, aH, aI, aJ, aK, bE, aL, aM, N, aN, B, aO int32
	var aP, aQ, O, bF, aR, aS, p, aT, aU, n, P, aV, Q, R, S, bG int32
	var T, aW, U, V, bH, o, aX, aY, aZ, W, bI, a0, a1, u, a2, a3 int32
	var v, a4, X, Y, Z, bJ, aa, a5, a6, bK, a7, bL, ab, bM, f, g int32
	var ac, a8, bN, bO, a9, bP, ad int32
	var ba, bb int64
	_, _, _, _ = bp, bs, bB, bO
	bc = m.G0
	b = bc - 6208
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = 4294967296
	w = -224
q:
	q = b + 5936 + w
	*(*int32)(unsafe.Add(a, uint32(q+252))) = -1
	ba = -1
	*(*int64)(unsafe.Add(a, uint32(q+244))) = ba
	*(*int64)(unsafe.Add(a, uint32(q+236))) = ba
	if w != 0 {
		goto r
	}
	ae = b + 1584
	C = *(*int32)(unsafe.Add(a, _consts[119]))
	if ae == 0 {
		goto s
	}
	bd = Fn27955(m, C)
	a = m.M
	if 4096 < uint32(bd+1) {
		goto t
	}
	be = Fn27949(m, ae, C)
	a = m.M
	ag = be
u:
	D = ag
h:
	if D != 0 {
		goto v
	}
	bP = *(*int32)(unsafe.Add(a, _consts[120]))
	ad = bP
i:
	m.G0 = b + 6208
	return ad
r:
	*(*int32)(unsafe.Add(a, uint32(q+264))) = -1
	*(*int64)(unsafe.Add(a, uint32(q+256))) = -1
	w = w + 32
	goto q
s:
	af = Fn27951(m, C)
	a = m.M
	if af != 0 {
		ag = af
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[120])) = 48
	D = 0
	goto h
t:
	*(*int32)(unsafe.Add(a, _consts[120])) = 68
	D = 0
	goto h
v:
	x = 0
	if l3 == x {
		j = x
		goto j
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bf <= 0 {
		j = x
		goto j
	}
	E = 0
	ah = 0
	d = x
w:
	bg = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	h = bg + E
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	switch bh {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto A
	default:
		i = d
	}
b:
	as = ah + 1
	bu = *(*int32)(unsafe.Add(a, uint32(l3)))
	if as < bu {
		E = E + 24
		ah = as
		d = i
		goto w
	}
	j = i
j:
	at = 0
	I = at
	J = b + 5936
	y = at
B:
	k = *(*int32)(unsafe.Add(a, uint32(J)))
	if 0 <= k {
		goto C
	}
	N = y
D:
	aN = I + 1
	if aN != 64 {
		I = aN
		J = J + 4
		y = N
		goto B
	}
	B = 0
	if l4 == B {
		p = B
		goto k
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l4)))
	if aO == 0 {
		p = B
		goto k
	}
	aP = B
	aQ = aO
	O = l4 + 4
E:
	bF = Fn27955(m, aQ)
	a = m.M
	aR = bF + aP + 1
	aS = *(*int32)(unsafe.Add(a, uint32(O)))
	if aS != 0 {
		aP = aR
		aQ = aS
		O = O + 4
		goto E
	}
	p = aR
k:
	aT = 1
	if uint32(p) <= uint32(aT) {
		goto F
	}
	aU = p
G:
	n = Fn27977(m, aU)
	a = m.M
	if n != 0 {
		goto H
	}
	P = 0
I:
	if l4 == 0 {
		U = P
		goto l
	}
	if n == 0 {
		U = P
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l4)))
	if aV != 0 {
		goto J
	}
K:
	U = p
l:
	V = 0
	bH = *(*int32)(unsafe.Add(a, _consts[121]))
	if l5 != 0 {
		goto L
	}
	o = bH
M:
	if o == 0 {
		u = V
		goto m
	}
	aX = *(*int32)(unsafe.Add(a, uint32(o)))
	if aX == 0 {
		u = V
		goto m
	}
	aY = V
	aZ = aX
	W = o + 4
N:
	bI = Fn27955(m, aZ)
	a = m.M
	a0 = bI + aY + 1
	a1 = *(*int32)(unsafe.Add(a, uint32(W)))
	if a1 != 0 {
		aY = a0
		aZ = a1
		W = W + 4
		goto N
	}
	u = a0
m:
	a2 = 1
	if uint32(u) <= uint32(a2) {
		goto O
	}
	a3 = u
P:
	v = Fn27977(m, a3)
	a = m.M
	if v != 0 {
		goto Q
	}
R:
	Fn27978(m, n)
	a = m.M
	Fn27978(m, v)
	a = m.M
	f = 48
	g = j
a:
	if g <= 0 {
		ad = f
		goto i
	}
	ac = b + 5680
	a8 = g
S:
	bN = *(*int32)(unsafe.Add(a, uint32(ac)))
	bO = Fn12021(m, bN)
	a = m.M
	a9 = a8 - 1
	if a9 != 0 {
		ac = ac + 4
		a8 = a9
		goto S
	}
	ad = f
	goto i
T:
	aq = b + 1584
	ar = Fn27955(m, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H
	bs = Fn27917(m, ar+aq, 4096-ar, 8561992, b+32)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto e
	}
	i = d
	goto b
U:
	br = *(*int32)(unsafe.Add(a, _consts[120]))
	f = br
	g = d
	goto a
A:
	H = *(*int32)(unsafe.Add(a, uint32(h+12)))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if bo != 47 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H
	bp = Fn27917(m, b+1584, 4096, 8580213, b+16)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto e
	}
	i = d
	goto b
z:
	an = 8
	ao = h + 4
	bi = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 63 < bi {
		f = an
		g = d
		goto a
	}
	if d == 64 {
		f = an
		g = d
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(h+16)))
	bk = *(*int32)(unsafe.Add(a, uint32(h+12)))
	bl = *(*int32)(unsafe.Add(a, uint32(h+20)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bl
	G = Fn12033(m, bk, bj, b)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto e
	}
	if G < 0 {
		goto U
	}
	ap = 2
	*(*int32)(unsafe.Add(a, uint32(b+5680+d<<(uint(ap)%32)))) = G
	bn = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(b+5936+bn<<(uint(ap)%32)))) = G
	i = d + 1
	goto b
y:
	aj = 8
	ak = *(*int32)(unsafe.Add(a, uint32(h+aj)))
	if 63 < ak {
		f = aj
		g = d
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if F <= 63 {
		goto V
	}
W:
	am = F
X:
	*(*int32)(unsafe.Add(a, uint32(b+5936+ak<<2))) = am
	i = d
	goto b
x:
	ai = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if 63 < ai {
		i = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+5936+ai<<2))) = -1
	i = d
	goto b
V:
	al = *(*int32)(unsafe.Add(a, uint32(b+5936+F<<2)))
	if 0 <= al {
		am = al
		goto X
	}
	goto W
e:
	return 0
C:
	K = 8
	if k < 0 {
		goto Y
	}
	bv = *(*int32)(unsafe.Add(a, _consts[122]))
	if bv <= k {
		goto Z
	}
	au = *(*int32)(unsafe.Add(a, _consts[123]))
	if au == 0 {
		goto aa
	}
	av = au + k*20
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if 0 <= aw {
		L = aw
		goto n
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(av)+8)))
	if bw != 1 {
		L = k
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[120])) = 8
	L = -1
n:
	c = L
f:
	if c < 0 {
		f = K
		g = j
		goto a
	}
	e = b + 48 + y*24
	r = 0
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = r
	bb = 0
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = bb
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	if c < r {
		z = r
		goto g
	}
	bx = *(*int32)(unsafe.Add(a, _consts[124]))
	if bx <= c {
		z = r
		goto g
	}
	by = *(*int32)(unsafe.Add(a, _consts[125]))
	ax = by + c*12
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if bz != 1 {
		z = r
		goto g
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+2)))
	if bA != 0 {
		goto ab
	}
	ay = 1
ac:
	z = ay
g:
	if z != 0 {
		goto ad
	}
	l = 0
	az = *(*int32)(unsafe.Add(a, _consts[122]))
	bB = base.B2i32(c < l)
	if c < l {
		goto o
	}
	if az <= c {
		goto o
	}
	aA = *(*int32)(unsafe.Add(a, _consts[123]))
	if aA == 0 {
		goto ae
	}
	aB = aA + c*20
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 0 <= aC {
		s = aC
		goto d
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+8)))
	if bC != 1 {
		s = c
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[120])) = 8
	A = 0
af:
	if A != 0 {
		goto ag
	}
	if 2 < uint32(c) {
		f = K
		g = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 2
	aL = c
	aM = K
ah:
	*(*int32)(unsafe.Add(a, uint32(e+aM))) = aL
ai:
	N = y + 1
	goto D
Y:
	c = k
	goto f
Z:
	c = k
	goto f
aa:
	c = k
	goto f
ab:
	ay = 2
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 1
	goto ai
c:
	A = t
	goto af
d:
	if az <= s {
		t = l
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, _consts[123]))
	if aD == 0 {
		t = l
		goto c
	}
	aE = aD + s*20
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	if aF == 0 {
		t = l
		goto c
	}
	bD = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = bD
	t = aF
	goto c
o:
	if c < l {
		t = l
		goto c
	}
	s = c
	goto d
ae:
	s = c
	goto d
ag:
	aG = 3
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = A
	aH = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	aI = aH & 503316480
	if aI == 268435456 {
		goto aj
	}
	aJ = aG
ak:
	if aI == 67108864 {
		goto al
	}
	aK = aJ
am:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aK | aH<<2&4
	bE = Fn27955(m, A)
	a = m.M
	aL = bE
	aM = 20
	goto ah
aj:
	aJ = 2
	goto ak
al:
	aK = 1
	goto am
F:
	aU = aT
	goto G
H:
	P = p
	goto I
J:
	Q = aV
	R = l4 + 4
	S = n
an:
	bG = Fn27955(m, Q)
	a = m.M
	T = bG + 1
	if T != 0 {
		goto ao
	}
ap:
	aW = *(*int32)(unsafe.Add(a, uint32(R)))
	if aW != 0 {
		Q = aW
		R = R + 4
		S = S + T
		goto an
	}
	goto K
ao:
	base.MemoryCopy(m, S, Q, T)
	goto ap
L:
	o = l5
	goto M
aq:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a6
	bK = Fn27955(m, l1)
	a = m.M
	a7 = b + 1584
	bL = Fn27955(m, a7)
	a = m.M
	ab = m.Gophper.Proc_spawn(m, l1, bK, l2, n, U, v, u, a7, bL, b+48, N, b+44)
	a = m.M
	Fn27978(m, n)
	a = m.M
	Fn27978(m, v)
	a = m.M
	if l0 == a6 {
		f = ab
		g = j
		goto a
	}
	if ab != 0 {
		f = ab
		g = j
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0))) = bM
	f = 0
	g = j
	goto a
O:
	a3 = a2
	goto P
Q:
	if o == 0 {
		goto p
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(o)))
	if a4 == 0 {
		goto p
	}
	X = a4
	Y = o + 4
	Z = v
ar:
	bJ = Fn27955(m, X)
	a = m.M
	aa = bJ + 1
	if aa != 0 {
		goto as
	}
at:
	a5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if a5 != 0 {
		X = a5
		Y = Y + 4
		Z = Z + aa
		goto ar
	}
p:
	if n != 0 {
		goto aq
	}
	goto R
as:
	base.MemoryCopy(m, Z, X, aa)
	goto at
}
func Fn12893(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cc, cd, ce, cf, I, aR, J, K, aS, cg, aT, k, aU, L, aV, N int32
	var O, aW, ch, aX, l, ci, aY, cj, P, aZ, Q, R, a0, ck, a1, n int32
	var a2, S, a3, T, U, a4, cl, a5, o, cm, a6, cn, V, a7, W, X int32
	var a8, co, a9, p, cp, Y, ba, Z, aa, bb, cq, bc, q, cr, r, cs int32
	var ct, bd, b, cu, cv, ab, be, ac, ad, bf, cw, bg, s, bh, ae, bi int32
	var af, ag, bj, cx, bk, t, cy, bl, cz, ah, bm, ai, aj, bn, cA, bo int32
	var u, bp, ak, bq, al, am, br, cB, bs, v, cC, bt, cD, an, bu, ao int32
	var ap, bv, cE, bw, w, bx, aq, by, ar, as, bz, cF, bA, x, cG, bB int32
	var cH, at, bC, au, av, bD, cI, bE, y, cJ, aw, bF, ax, ay, bG, cK int32
	var bH, z, cL, A, cM, d, cN, bI, B, bJ, cO, bK, f, bL, bM, az int32
	var bN, cP, g, C, aA, aB, aC, bO, cQ, bP, bQ, bR, aD, cR, aE, aF int32
	var cS, aG, bS, bT, cT, cU, cV, e, cW, cX, bU, aH, aI, bV, cY, bW int32
	var D, cZ, c0, c1, aJ, bX, aK, aL, bY, c2, bZ, E, c3, b0, c4, c5 int32
	var c6, b1, c7, b2, c8, c9, F, b3, aM, aN, b4, da, b5, G, db, dc int32
	var b6, dd, de, df, h, b7, aO, i, H, dg, aP, b8, dh, di, b9, dj int32
	var c, ca, aQ, cb, j, dk int32
	cc = m.G0
	m.G0 = cc - 32
	cd = m.G0
	if cd < 0 {
		goto H
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if ce == 0 {
		goto b
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if cf != 1 {
		b = l2
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aR = 8826753
	if I == aR {
		goto I
	}
	if I == 0 {
		goto J
	}
	J = I
	K = aR
K:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if aS != cg {
		goto L
	}
	aT = 1
	if aS != 0 {
		J = J + aT
		K = K + aT
		goto K
	}
	k = 1
f:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if k != 0 {
		goto M
	}
	aY = aU
N:
	if aY == 0 {
		goto b
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if cj != 1 {
		b = l2
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aZ = 8826922
	if P == aZ {
		goto O
	}
	if P == 0 {
		goto P
	}
	Q = P
	R = aZ
Q:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if a0 != ck {
		goto R
	}
	a1 = 1
	if a0 != 0 {
		Q = Q + a1
		R = R + a1
		goto Q
	}
	n = 1
g:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if n != 0 {
		goto S
	}
	a6 = a2
T:
	if a6 == 0 {
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if cn != 1 {
		b = l2
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a7 = 8827197
	if V == a7 {
		goto U
	}
	if V == 0 {
		goto V
	}
	W = V
	X = a7
W:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if a8 != co {
		goto X
	}
	a9 = 1
	if a8 != 0 {
		W = W + a9
		X = X + a9
		goto W
	}
	p = 1
h:
	if p == 0 {
		b = l2
		goto d
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	Y = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	ba = 9210462
	if Y == ba {
		goto Y
	}
	if Y == 0 {
		goto Z
	}
	Z = Y
	aa = ba
aa:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if bb != cq {
		goto ab
	}
	bc = 1
	if bb != 0 {
		Z = Z + bc
		aa = aa + bc
		goto aa
	}
	q = 1
i:
	if q == 0 {
		b = l2
		goto d
	}
A:
	cr = *(*int32)(unsafe.Add(a, uint32(l2)))
	switch cr - 4 {
	case 0, 5:
		b = l2
		goto d
	default:
	}
	r = Fn12850(m, l0, l1)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if r == 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = l2
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if ct&1 != 0 {
		goto ad
	}
	bd = 4
ae:
	*(*int32)(unsafe.Add(a, uint32(r))) = bd
	b = r
d:
	cu = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if cu == 0 {
		goto b
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if cv != 1 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	be = 8826753
	if ab == be {
		goto af
	}
	if ab == 0 {
		goto ag
	}
	ac = ab
	ad = be
ah:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if bf != cw {
		goto ai
	}
	bg = 1
	if bf != 0 {
		ac = ac + bg
		ad = ad + bg
		goto ah
	}
	s = 1
j:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if s != 0 {
		goto aj
	}
	bl = bh
ak:
	if bl == 0 {
		goto b
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if cz != 1 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bm = 8826922
	if ah == bm {
		goto al
	}
	if ah == 0 {
		goto am
	}
	ai = ah
	aj = bm
an:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if bn != cA {
		goto ao
	}
	bo = 1
	if bn != 0 {
		ai = ai + bo
		aj = aj + bo
		goto an
	}
	u = 1
k:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if u != 0 {
		goto ap
	}
	bt = bp
aq:
	if bt == 0 {
		goto b
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if cD != 1 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bu = 8827197
	if an == bu {
		goto ar
	}
	if an == 0 {
		goto as
	}
	ao = an
	ap = bu
at:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if bv != cE {
		goto au
	}
	bw = 1
	if bv != 0 {
		ao = ao + bw
		ap = ap + bw
		goto at
	}
	w = 1
l:
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if w != 0 {
		goto av
	}
	bB = bx
aw:
	if bB == 0 {
		goto b
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if cH != 1 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bC = 8873102
	if at == bC {
		goto ax
	}
	if at == 0 {
		goto ay
	}
	au = at
	av = bC
az:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if bD != cI {
		goto aA
	}
	bE = 1
	if bD != 0 {
		au = au + bE
		av = av + bE
		goto az
	}
	y = 1
m:
	if y == 0 {
		goto b
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aw = *(*int32)(unsafe.Add(a, uint32(cJ)+8))
	bF = 9210462
	if aw == bF {
		goto aB
	}
	if aw == 0 {
		goto aC
	}
	ax = aw
	ay = bF
aD:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if bG != cK {
		goto aE
	}
	bH = 1
	if bG != 0 {
		ax = ax + bH
		ay = ay + bH
		goto aD
	}
	z = 1
n:
	if z == 0 {
		goto b
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cL == 17 {
		h = l2
		goto B
	}
	A = Fn12850(m, l0, l1)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if A != 0 {
		goto aF
	}
	j = 0
e:
	dk = m.G0
	m.G0 = dk + 32
	return j
H:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if l2 != c {
		goto aG
	}
aH:
	j = c
	goto e
aI:
	b9 = 0
	Fn12845(m, l0, l1, 1007, 9300862, b9, b9)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	c = h
	goto c
b:
	dh = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn12845(m, l0, l1, 1006, 9309096, dh, 0)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	j = 0
	goto e
I:
	k = 1
	goto f
J:
	k = 0
	goto f
L:
	k = 0
	goto f
M:
	L = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	aV = 9210462
	if L == aV {
		goto aJ
	}
	if L == 0 {
		goto aK
	}
	N = L
	O = aV
aL:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if aW != ch {
		goto aM
	}
	aX = 1
	if aW != 0 {
		N = N + aX
		O = O + aX
		goto aL
	}
	l = 1
o:
	if l != 0 {
		goto A
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aY = ci
	goto N
aJ:
	l = 1
	goto o
aK:
	l = 0
	goto o
aM:
	l = 0
	goto o
O:
	n = 1
	goto g
P:
	n = 0
	goto g
R:
	n = 0
	goto g
S:
	S = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	a3 = 9210462
	if S == a3 {
		goto aN
	}
	if S == 0 {
		goto aO
	}
	T = S
	U = a3
aP:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if a4 != cl {
		goto aQ
	}
	a5 = 1
	if a4 != 0 {
		T = T + a5
		U = U + a5
		goto aP
	}
	o = 1
p:
	if o != 0 {
		goto A
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	a6 = cm
	goto T
aN:
	o = 1
	goto p
aO:
	o = 0
	goto p
aQ:
	o = 0
	goto p
U:
	p = 1
	goto h
V:
	p = 0
	goto h
X:
	p = 0
	goto h
Y:
	q = 1
	goto i
Z:
	q = 0
	goto i
ab:
	q = 0
	goto i
a:
	return 0
ac:
	j = 0
	goto e
ad:
	bd = 9
	goto ae
af:
	s = 1
	goto j
ag:
	s = 0
	goto j
ai:
	s = 0
	goto j
B:
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b7 == 0 {
		goto aI
	}
	aO = b7
	i = 0
aR:
	H = Fn12893(m, l0, aO, h)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	if H == 0 {
		aP = i
		goto C
	}
	if i != 0 {
		goto aS
	}
aT:
	aP = H
C:
	b8 = *(*int32)(unsafe.Add(a, uint32(aO)+24))
	if b8 != 0 {
		aO = b8
		i = aP
		goto aR
	}
	c = h
	goto c
aF:
	*(*int32)(unsafe.Add(a, uint32(A))) = 17
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = l2
	h = A
	goto B
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	b1 = Fn12484(m, l1, 8527937)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b1
	if b1 == 0 {
		goto aV
	}
aW:
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if c9&1 == 0 {
		goto q
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if F == 0 {
		goto q
	}
	b3 = 8527428
	if F == b3 {
		goto aX
	}
	if F == 0 {
		goto aY
	}
	aM = F
	aN = b3
aZ:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if b4 != da {
		goto a0
	}
	b5 = 1
	if b4 != 0 {
		aM = aM + b5
		aN = aN + b5
		goto aZ
	}
	G = 1
r:
	if G == 0 {
		goto q
	}
	db = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn12845(m, l0, l1, 1122, 9322821, db, 0)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
q:
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b6 == 0 {
		c = b
		goto c
	}
	dd = *(*int32)(unsafe.Add(a, uint32(l2)))
	de = Fn12896(m, l0, b6, base.B2i32(dd == 9))
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = de
	c = b
	goto c
a1:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b0 == 0 {
		c = b
		goto c
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	c5 = Fn12896(m, l0, b0, base.B2i32(c4 == 9))
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c5
	c = b
	goto c
a2:
	d = Fn12456(m, l1)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	bI = 0
	if d == bI {
		goto s
	}
	B = bI
a3:
	bJ = d + B
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	bK = cO - 9
	if 23 < uint32(bK) {
		goto D
	}
	if int32(1)<<(uint(bK)%32)&8388627 == 0 {
		goto D
	}
	B = B + 1
	goto a3
aj:
	ae = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	bi = 9210462
	if ae == bi {
		goto a4
	}
	if ae == 0 {
		goto a5
	}
	af = ae
	ag = bi
a6:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if bj != cx {
		goto a7
	}
	bk = 1
	if bj != 0 {
		af = af + bk
		ag = ag + bk
		goto a6
	}
	t = 1
t:
	if t != 0 {
		goto a2
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bl = cy
	goto ak
a4:
	t = 1
	goto t
a5:
	t = 0
	goto t
a7:
	t = 0
	goto t
al:
	u = 1
	goto k
am:
	u = 0
	goto k
ao:
	u = 0
	goto k
ap:
	ak = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	bq = 9210462
	if ak == bq {
		goto a8
	}
	if ak == 0 {
		goto a9
	}
	al = ak
	am = bq
ba:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if br != cB {
		goto bb
	}
	bs = 1
	if br != 0 {
		al = al + bs
		am = am + bs
		goto ba
	}
	v = 1
u:
	if v != 0 {
		goto a1
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bt = cC
	goto aq
a8:
	v = 1
	goto u
a9:
	v = 0
	goto u
bb:
	v = 0
	goto u
ar:
	w = 1
	goto l
as:
	w = 0
	goto l
au:
	w = 0
	goto l
av:
	aq = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	by = 9210462
	if aq == by {
		goto bc
	}
	if aq == 0 {
		goto bd
	}
	ar = aq
	as = by
be:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if bz != cF {
		goto bf
	}
	bA = 1
	if bz != 0 {
		ar = ar + bA
		as = as + bA
		goto be
	}
	x = 1
v:
	if x != 0 {
		goto aU
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bB = cG
	goto aw
bc:
	x = 1
	goto v
bd:
	x = 0
	goto v
bf:
	x = 0
	goto v
ax:
	y = 1
	goto m
ay:
	y = 0
	goto m
aA:
	y = 0
	goto m
aB:
	z = 1
	goto n
aC:
	z = 0
	goto n
aE:
	z = 0
	goto n
bg:
	if d == 0 {
		goto bh
	}
	aE = 1
	aF = Fn12257(m, d, -1, aE)
	a = m.M
	if aF == 0 {
		aG = aE
		goto E
	}
	if d == aF {
		aG = aE
		goto E
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	aG = base.B2i32(cS&255 != 0)
E:
	bS = aG
bi:
	if bS == 0 {
		goto F
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if bT != 0 {
		goto bj
	}
	Fn12845(m, l0, l1, 1019, 9321002, d, 0)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	e = Fn12484(m, l1, 8527937)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if cX&1 == 0 {
		goto w
	}
	if e == 0 {
		goto w
	}
	bU = 8527428
	if e == bU {
		goto bk
	}
	if e == 0 {
		goto bl
	}
	aH = e
	aI = bU
bm:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if bV != cY {
		goto bn
	}
	bW = 1
	if bV != 0 {
		aH = aH + bW
		aI = aI + bW
		goto bm
	}
	D = 1
x:
	if D == 0 {
		goto w
	}
	Fn12845(m, l0, l1, 1122, 9322821, e, 0)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
w:
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if c0&1 == 0 {
		c = b
		goto c
	}
	if e == 0 {
		c = b
		goto c
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if c1 != 0 {
		c = b
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bX = 8527451
	if aJ == bX {
		goto bo
	}
	if aJ == 0 {
		goto bp
	}
	aK = aJ
	aL = bX
bq:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if bY != c2 {
		goto br
	}
	bZ = 1
	if bY != 0 {
		aK = aK + bZ
		aL = aL + bZ
		goto bq
	}
	E = 1
y:
	if E == 0 {
		c = b
		goto c
	}
	Fn12845(m, l0, l1, 1121, 9322776, e, 0)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	c = b
	goto c
s:
	goto bg
bs:
	if B == 0 {
		goto bt
	}
	g = d
	C = bJ
bu:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	switch aA {
	case 0:
		aD = g
		goto z
	default:
		bP = aA
		bQ = C
	case 9, 10, 13, 32:
		goto bv
	}
bw:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(bP)
	bR = 1
	g = g + bR
	C = bQ + bR
	goto bu
D:
	goto bs
z:
	cR = 0
	*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(cR)
	goto s
bt:
	f = d
G:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch bL {
	case 0:
		goto s
	default:
	case 9, 10, 13, 32:
		goto bx
	}
	f = f + 1
	goto G
bx:
	bM = bL
	az = f
by:
	switch bM & 255 {
	case 0:
		aD = f
		goto z
	default:
	case 9, 10, 13, 32:
		goto bz
	}
	f = az
	goto G
bz:
	bN = az + 1
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	bM = cP
	az = bN
	goto by
bv:
	aB = aA
	aC = C
bA:
	switch aB & 255 {
	case 0:
		aD = g
		goto z
	default:
		bP = aB
		bQ = aC
		goto bw
	case 9, 10, 13, 32:
	}
	bO = aC + 1
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	aB = cQ
	aC = bO
	goto bA
bh:
	bS = -1
	goto bi
bj:
	cT = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	Fn12845(m, l0, l1, 1019, 9320886, cT, d)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	goto F
bk:
	D = 1
	goto x
bl:
	D = 0
	goto x
bn:
	D = 0
	goto x
bo:
	E = 1
	goto y
bp:
	E = 0
	goto y
br:
	E = 0
	goto y
aV:
	b2 = 0
	Fn12845(m, l0, l1, 1057, 9319169, b2, b2)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto aW
aX:
	G = 1
	goto r
aY:
	G = 0
	goto r
a0:
	G = 0
	goto r
aS:
	if H == h {
		aP = i
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = H
	goto aT
aG:
	ca = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	if ca == 0 {
		goto bB
	}
	aQ = ca
bC:
	cb = *(*int32)(unsafe.Add(a, uint32(aQ)+32))
	if cb != 0 {
		aQ = cb
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(aQ)+32)) = c
	goto aH
bB:
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = c
	j = c
	goto e
}
func Fn12896(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, C, h, o, i, j, p, D, q, c, E, k, r, l, n, s int32
	var F, t, d, u, G, H, v, I, J, w, K, e, L, x, y, f int32
	var g, b, N, O, P, z, A int32
	B = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if B == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if C != 1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = 8453784
	if h == o {
		goto f
	}
	if h == 0 {
		goto g
	}
	i = h
	j = o
h:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if p != D {
		goto i
	}
	q = 1
	if p != 0 {
		i = i + q
		j = j + q
		goto h
	}
	c = 1
c:
	if c == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	k = *(*int32)(unsafe.Add(a, uint32(E)+8))
	r = 9210462
	if k == r {
		goto j
	}
	if k == 0 {
		goto k
	}
	l = k
	n = r
l:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if s != F {
		goto m
	}
	t = 1
	if s != 0 {
		l = l + t
		n = n + t
		goto l
	}
	d = 1
d:
	if d != 0 {
		goto n
	}
b:
	u = 0
	Fn12845(m, l0, l1, 1028, 9321409, u, u)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return 0
n:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if H != 0 {
		goto o
	}
p:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if J == 0 {
		goto q
	}
	e = Fn12850(m, l0, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if e == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 2
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if x == 0 {
		goto e
	}
	if l2 != 0 {
		goto s
	}
	y = 4
t:
	f = 0
	g = x
u:
	b = Fn12850(m, l0, g)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if b == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	O = Fn12893(m, l0, g, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto v
	}
	z = f
w:
	A = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if A != 0 {
		f = z
		g = A
		goto u
	}
e:
	return e
f:
	c = 1
	goto c
g:
	c = 0
	goto c
i:
	c = 0
	goto c
j:
	d = 1
	goto d
k:
	d = 0
	goto d
m:
	d = 0
	goto d
a:
	return 0
o:
	v = 0
	Fn12845(m, l0, l1, 1029, 9321435, v, v)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto p
q:
	w = 0
	Fn12845(m, l0, l1, 1027, 9303707, w, w)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	return 0
r:
	return 0
s:
	y = 9
	goto t
v:
	if f == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = b
y:
	z = b
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = b
	goto y
}
func Fn12926(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, k, aJ, aK, R, aL, l, S, aM, c, aN, aO, T, U, V, aP int32
	var aQ, aR, aS, W, aT, X, Y, aU, n, Z, aa, ab, ac, aV, aW, aX int32
	var aY, aZ, ad, a0, a1, a2, a3, a4, a5, a6, a7, y, a8, a9, ae, j int32
	var ba, af, bb, bc, ag, bd, o, be, b, bf, p, bg, bh, bi, bj, q int32
	var bk, ah, bl, z, r, bm, A, bn, bo, B, ai, bp, aj, ak, al, am int32
	var an, ao, g, bq, br, s, bs, ap, bt, bu, aq, bv, bw, bx, by, t int32
	var bz, i, C, bA, bB, D, bC, ar, bD, bE, bF, E, as, bG, bH, bI int32
	var bJ, at, au, bK, av, aw, bL, F, ax, G, H, ay, bM, az, u, I int32
	var aA, J, K, aB, bN, aC, v, L, aD, N, O, aE, bO, aF, w, bP int32
	var bQ, P, bR, bS, Q, aG, bT, bU, x, aH, aI, bV, bW, bX, h, e int32
	var f, bY int32
	d = 0
	k = -1
	if l0 == d {
		h = k
		goto b
	}
	if l1 == 0 {
		h = k
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch aJ - 1000 {
	case 0, 1, 2, 3, 7:
		goto q
	case 4:
		ar = 34
		goto j
	case 5, 9, 10, 11:
		goto r
	case 6:
		goto s
	case 8:
		goto t
	default:
		e = d
		f = l2
	}
c:
	if l2 != 0 {
		goto u
	}
	if f == 0 {
		goto v
	}
	Fn12921(m, f)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	return e
b:
	return h
k:
	aH = 1717
	aI = 0
	Fn12929(m, c, aH, aa, l0, 9263907, Z, x, aI, aI)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if x == 0 {
		h = aH
		goto b
	}
	bW = *(*int32)(unsafe.Add(a, _consts[127]))
	m.T0[bW].(func(*base.Module, int32))(m, x)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	return 1717
l:
	bT = Fn12636(m, aG, 9245950)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	x = bT
	goto k
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = Q
	e = d
	f = l2
	goto c
m:
	h = -1
	goto b
w:
	Fn12921(m, c)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto m
t:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ax = 8775033
	if F == ax {
		goto x
	}
	if F == 0 {
		goto y
	}
	G = F
	H = ax
z:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if ay != bM {
		goto A
	}
	az = 1
	if ay != 0 {
		G = G + az
		H = H + az
		goto z
	}
	u = 1
e:
	if u != 0 {
		goto B
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aA = 8874730
	if I == aA {
		goto C
	}
	if I == 0 {
		goto D
	}
	J = I
	K = aA
E:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if aB != bN {
		goto F
	}
	aC = 1
	if aB != 0 {
		J = J + aC
		K = K + aC
		goto E
	}
	v = 1
f:
	if v != 0 {
		goto G
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aD = 8797404
	if L == aD {
		goto H
	}
	if L == 0 {
		goto I
	}
	N = L
	O = aD
J:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if aE != bO {
		goto K
	}
	aF = 1
	if aE != 0 {
		N = N + aF
		O = O + aF
		goto J
	}
	w = 1
g:
	if w != 0 {
		goto L
	}
	if l2 == 0 {
		goto M
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	P = 0
	Fn12929(m, l2, 1717, bP, l1, 8891677, bQ, P, P, P)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	return 1717
j:
	bD = Fn13090(m, ar)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	E = 0
	as = Fn13099(m, bD, bF, l0+32, E, E, 1, E)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if as == 0 {
		e = d
		f = l2
		goto c
	}
	if as < 0 {
		goto N
	}
	if l2 == 0 {
		goto O
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	au = at - 1000
	if uint32(au) <= 11 {
		goto P
	}
	av = 8592920
Q:
	if at == 1004 {
		goto R
	}
	aw = 8608549
S:
	Fn12929(m, l2, 1717, bI, l1, 9264443, bJ, av, aw, 0)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	return 1717
r:
	ar = 33
	goto j
s:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bd = m.G0
	o = bd - 16
	m.G0 = o
	if ag == 0 {
		i = d
		goto h
	}
	be = *(*int32)(unsafe.Add(a, _consts[128]))
	b = m.T0[be].(func(*base.Module, int32) int32)(m, 88)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if b == 0 {
		i = d
		goto h
	}
	base.MemoryFill(m, b, int32(0), int32(88))
	p = Fn12622(m, ag)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p == 0 {
		goto T
	}
	bj = Fn27955(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 4294967295
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	q = Fn12782(m, b)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	if q == 0 {
		t = d
		goto i
	}
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	Fn12783(m, b, ah)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(z))) = 2
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if bm == 124 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	aj = r
	ak = bp
V:
	if ak == 0 {
		goto n
	}
	al = aj
W:
	am = 1450
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	ao = 8518297
	*(*int32)(unsafe.Add(a, uint32(o))) = ao
	g = 0
	bq = Fn12213(m, g, g, g, g, g, 14, am, 3, g, ao, an, g, al-an, 9312576, o)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if 0 <= bq {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2
	s = 0
	Fn12202(m, s, s, s, 14, s)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
n:
	ap = 0
	bt = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bt != 0 {
		t = ap
		goto i
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(bu))) = 1
	aq = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aq
	*(*int32)(unsafe.Add(a, uint32(aq))) = 2
	Fn12784(m, b)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bw != 0 {
		t = ap
		goto i
	}
	bx = Fn12785(m, b)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	t = bx
i:
	Fn12786(m, b)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	i = t
h:
	m.G0 = o + 16
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = i
	if i != 0 {
		goto X
	}
	C = 1756
Y:
	if l2 == 0 {
		e = C
		f = l2
		goto c
	}
	if i != 0 {
		e = C
		f = l2
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	D = 0
	Fn12929(m, l2, 1756, bA, l1, 8666272, bB, D, D, D)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	return 1756
q:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aK == 1 {
		l = l1
		goto o
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if R != 0 {
		l = R
		goto o
	}
	Fn12927(m, l2, 8486515, 8812141)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	return -1
o:
	if l2 == 0 {
		goto Z
	}
	c = l2
aa:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	T = l0 + 32
	U = 1
	V = Fn12928(m, c, aN, l, aO, T, U, U, 0)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if V != 0 {
		goto ab
	}
	if l2 == 0 {
		e = d
		f = c
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(T)))
	if a3 != 0 {
		e = d
		f = c
		goto c
	}
	a4 = Fn12622(m, 9297755)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = Fn12636(m, a4, 8897734)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	y = Fn12636(m, a6, 9343065)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	switch a9 - 1 {
	case 0:
		goto ac
	case 1:
		ae = 1818
		goto p
	default:
	}
ad:
	af = 0
	if y == af {
		h = af
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, _consts[127]))
	m.T0[bb].(func(*base.Module, int32))(m, y)
	a = m.M
	bc = m.ExcPending
	if bc == 0 {
		return 0
	}
a:
	return 0
Z:
	S = Fn12920(m, 9226329)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if S == 0 {
		h = k
		goto b
	}
	c = S
	goto aa
ab:
	if V < 0 {
		goto ae
	}
	if l2 == 0 {
		goto af
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(l)+112))
	if ab == 0 {
		goto ag
	}
	aW = Fn12622(m, 8389264)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = Fn12636(m, aW, ab)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	ad = Fn12636(m, aY, 8389010)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if n == 0 {
		aG = ad
		goto l
	}
	a1 = Fn12636(m, ad, n)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	x = a1
	goto k
ae:
	if l2 == 0 {
		goto w
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = aS - 1000
	if uint32(W) <= 11 {
		goto ah
	}
	X = 8592920
ai:
	Y = 0
	Fn12929(m, c, 3069, aQ, 0, 8812229, aR, X, Y, Y)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto m
ah:
	aT = *(*int32)(unsafe.Add(a, uint32(W<<2)+uint32(_consts[129])))
	X = aT
	goto ai
af:
	e = 1717
	f = c
	goto c
ag:
	if n == 0 {
		goto aj
	}
	ac = 0
	Fn12929(m, c, 1717, aa, l0, 9263907, Z, n, ac, ac)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	return 1717
aj:
	aG = 0
	goto l
p:
	j = 0
	Fn12930(m, c, 2, ae, j, j, y, 8486515, j, j, j)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto ad
ac:
	ae = 3069
	goto p
T:
	bh = *(*int32)(unsafe.Add(a, _consts[127]))
	m.T0[bh].(func(*base.Module, int32))(m, b)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	i = d
	goto h
U:
	A = r
ak:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bn != 0 {
		al = A
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 1
	Fn12783(m, b, z)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if ai == 124 {
		A = B
		goto ak
	}
	aj = B
	ak = ai
	goto V
X:
	C = 0
	goto Y
N:
	if l2 == 0 {
		h = k
		goto b
	}
	Fn12927(m, l2, 8486515, 8781077)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	return -1
O:
	return 1717
P:
	bK = *(*int32)(unsafe.Add(a, uint32(au<<2)+uint32(_consts[129])))
	av = bK
	goto Q
R:
	aw = 8608495
	goto S
x:
	u = 1
	goto e
y:
	u = 0
	goto e
A:
	u = 0
	goto e
B:
	Q = 1
	goto d
C:
	v = 1
	goto f
D:
	v = 0
	goto f
F:
	v = 0
	goto f
G:
	Q = 2
	goto d
H:
	w = 1
	goto g
I:
	w = 0
	goto g
K:
	w = 0
	goto g
L:
	Q = 3
	goto d
M:
	return 1717
u:
	return e
v:
	return e
}
func Fn13665(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var a7, ah, h, ai, aj, ak, a8, al, i, z, am, a9, p, b, q, j int32
	var ba, bb, bc, an, bd, be, ao, L, N, ap, aq, ar, bf, O, e, P int32
	var bg, bh, Q, A, as, bi, bj, R, bk, bl, at, au, av, aw, S, bm int32
	var ax, ay, T, U, bn, bo, k, az, bp, aA, bq, br, bs, aB, g, aC int32
	var bt, bu, aD, bv, bw, aE, bx, by, aF, V, aG, bz, aH, r, B, bA int32
	var bB, bC, C, bD, bE, aI, bF, aJ, l, n, bG, bH, W, bI, D, bJ int32
	var aK, s, t, bK, bL, bM, E, bN, bO, X, aL, bP, aM, f, bQ, aN int32
	var bR, bS, bT, bU, bV, bW, Y, aO, bX, Z, aP, bY, aQ, aR, u, v int32
	var c, bZ, aS, b0, aT, b1, aU, w, F, b2, b3, b4, G, b5, b6, aV int32
	var b7, aW, aa, b8, aX, x, H, b9, ca, cb, I, cc, cd, aY, y, J int32
	var ce, cf, cg, K, ch, ci, aZ, cj, a0, a1, ck, a2, a3, o, a4, d int32
	var a5, ab, cl, cm, ac, ad, cn, co, ae, cp, af, a6, cq, ag int32
	a7 = m.G0
	ah = a7 - 16
	m.G0 = ah
	h = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	ai = *(*int32)(unsafe.Add(a, uint32(h)+16))
	switch l1 + 2 {
	case 0:
		goto G
	case 1:
		goto p
	default:
	}
	al = *(*int32)(unsafe.Add(a, uint32(h)+20))
	i = l1
	z = al + l1*20
	am = al
H:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+744))
	p = a9 + i<<2
	b = *(*int32)(unsafe.Add(a, uint32(z)+8))
	q = *(*int32)(unsafe.Add(a, uint32(z)+4))
	j = *(*int32)(unsafe.Add(a, uint32(z)))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if ba != 0 {
		goto I
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2280)))
	if bc != 2 {
		goto e
	}
J:
	an = am + i*20
	bd = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if bd == 0 {
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(an)))
	if be != 0 {
		goto e
	}
	ao = 4096
	*(*int32)(unsafe.Add(a, uint32(p))) = ao
	ag = ao
q:
	m.G0 = ah + 16
	return ag
p:
	ag = 0
	goto q
G:
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+20))
	a8 = base.I32_div_s(aj-ak, int32(20))
	i = a8
	z = aj
	am = ak
	goto H
e:
	L = 0
	if j == L {
		goto r
	}
	if q == 0 {
		goto r
	}
	N = ai & 196609
	ap = ai & 196608
	if ap == 0 {
		goto K
	}
	aq = 0
	ar = Fn16837(m, aq, j, b, ap)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if ar != 0 {
		goto L
	}
	O = 2048
M:
	if ar == 0 {
		e = O
		goto s
	}
	d = O
b:
	a5 = 258
	ab = 0
	if l0 == ab {
		ac = ab
		goto t
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cl != 0 {
		ac = ab
		goto t
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ac = cm
t:
	if ac&-256 != 768 {
		af = a5
		goto u
	}
	ad = 0
	if l0 == ad {
		ae = ad
		goto v
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cn != 0 {
		ae = ad
		goto v
	}
	co = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ae = co
v:
	if ae < 771 {
		af = a5
		goto u
	}
	cp = *(*int32)(unsafe.Add(a, uint32(p)))
	af = cp & 258
u:
	a6 = d | af
	if d&1 != 0 {
		goto N
	}
	cq = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = cq & 258
	goto p
I:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2282)))
	if bb == 2 {
		goto J
	}
	goto e
r:
	d = 0
	goto b
s:
	P = 0
	if l0 == P {
		Q = P
		goto w
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bg != 0 {
		Q = P
		goto w
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Q = bh
w:
	if Q&-256 != 768 {
		goto O
	}
	A = 0
	as = base.B2i32(N != A)
	if l0 == A {
		R = A
		goto x
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bi != 0 {
		R = A
		goto x
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	R = bj
x:
	if R < 771 {
		l = e
		n = as
		goto d
	}
	if N == 0 {
		l = e
		n = as
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+728))
	if bk != 0 {
		g = L
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+724))
	if bl != 0 {
		g = L
		goto c
	}
	at = -1
	if 6 < uint32(i) {
		g = at
		goto c
	}
	if int32(base.Ui32(int32(125))>>(uint(i)%32))&1 == 0 {
		g = at
		goto c
	}
	au = i << 1
	av = int32(*(*uint16)(unsafe.Add(a, uint32(au)+uint32(_consts[130]))))
	aw = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if aw == 0 {
		g = av
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if S == 0 {
		goto y
	}
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(au)+uint32(_consts[131]))))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+960))
	T = aw
	U = 0
P:
	if ay == 0 {
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(ax)+968))
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	k = bn + 20
	az = ay
Q:
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(k-12))))
	if bo != bp {
		goto R
	}
	bq = *(*int32)(unsafe.Add(a, uint32(k+16)))
	if bq == 0 {
		goto f
	}
	br = *(*int32)(unsafe.Add(a, uint32(k-8)))
	if br != 64 {
		goto f
	}
	bs = *(*int32)(unsafe.Add(a, uint32(k)))
	if bs == bm {
		goto S
	}
f:
	aB = U + 1
	if aB != S {
		T = T + 2
		U = aB
		goto P
	}
y:
	d = e
	goto b
K:
	e = 0
	goto s
a:
	return 0
L:
	O = aq
	goto M
d:
	bG = Fn13668(m, l0, j, 1)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG != 0 {
		goto T
	}
	d = l
	goto b
O:
	l = e
	n = base.B2i32(N != 0)
	goto d
c:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(aC)+116))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+40)))
	if bu&8 != 0 {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aD < 772 {
		goto h
	}
	if aD == 65536 {
		goto h
	}
	bv = Fn13666(m, l0, j, q)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv != 0 {
		goto U
	}
	aE = e
V:
	aF = aE
W:
	V = aF | 32
	aG = 1
	if b == 0 {
		goto X
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b)))
	aH = bz
Y:
	if aH <= 0 {
		l = V
		n = aG
		goto d
	}
	r = 0
Z:
	B = 0
	if b == B {
		C = B
		goto i
	}
	if r < 0 {
		C = B
		goto i
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)))
	if bA <= r {
		C = B
		goto i
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(bB+r<<2)))
	C = bC
i:
	bD = Fn13667(m, l0, C, g)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bD == 0 {
		goto aa
	}
	aI = r + 1
	if b == 0 {
		goto ab
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)))
	aJ = bF
ac:
	if aI < aJ {
		r = aI
		goto Z
	}
	l = V
	n = aG
	goto d
S:
	if S == U {
		goto y
	}
	g = av
	goto c
R:
	aA = az - 1
	if aA != 0 {
		k = k + 60
		az = aA
		goto Q
	}
	goto f
h:
	bx = Fn13667(m, l0, j, g)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if bx == 0 {
		d = e
		goto b
	}
	aF = e | 16
	goto W
U:
	aE = e | 16
	goto V
X:
	aH = -1
	goto Y
aa:
	d = V
	goto b
ab:
	aJ = -1
	goto ac
ad:
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if bI == 0 {
		goto ae
	}
	if n == 0 {
		a3 = W
		goto z
	}
	D = W | 128
	if b == 0 {
		goto af
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b)))
	aK = bJ
ag:
	if aK <= 0 {
		f = D
		goto j
	}
	s = 0
ah:
	t = 0
	if b == t {
		E = t
		goto k
	}
	if s < 0 {
		E = t
		goto k
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)))
	if bK <= s {
		E = t
		goto k
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(bL+s<<2)))
	E = bM
k:
	bN = Fn13668(m, l0, E, 0)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if bN != 0 {
		goto ai
	}
	X = 2
aj:
	if X != 0 {
		goto ak
	}
	aL = s + 1
	if b == 0 {
		goto al
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)))
	aM = bP
am:
	if aL < aM {
		s = aL
		goto ah
	}
	f = D
j:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	aN = 0
	if base.B2i32(bQ == aN)&n == aN {
		a3 = f
		goto z
	}
	bR = Fn15612(m, q, 9132780)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR != 0 {
		Y = 1
		goto A
	}
	bT = Fn15612(m, q, 9132865)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bT != 0 {
		goto an
	}
	bV = Fn15612(m, q, 9127648)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if bV == 0 {
		goto ao
	}
	Y = 64
A:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+652))
	if aO == 0 {
		u = f
		goto B
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+648))
	Z = bX
	aP = aO
ap:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if bY == Y {
		goto aq
	}
	aQ = 1
	aR = aP - aQ
	if aR != 0 {
		Z = Z + aQ
		aP = aR
		goto ap
	}
	u = f
B:
	if u&1024 != 0 {
		v = u
		goto C
	}
	d = u
	goto b
T:
	W = l | 64
	goto ad
D:
	d = a4 | 1
	goto b
g:
	if o&512 != 0 {
		a4 = o
		goto D
	}
	d = o
	goto b
ar:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	o = v | 512
	goto g
z:
	a4 = a3 | 1536
	goto D
ae:
	f = W | 128
	goto j
af:
	aK = -1
	goto ag
ai:
	X = t
	goto aj
ak:
	switch X - 3 {
	case 0, 1, 2, 3, 4, 5, 6, 7:
		goto ar
	case 8:
		f = D
		goto j
	default:
		d = D
		goto b
	}
al:
	aM = -1
	goto am
C:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+656))
	if c == 0 {
		goto l
	}
	if c == 0 {
		goto as
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	aS = bZ
at:
	if aS == 0 {
		goto l
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(j)+28))
	aT = 0
	if c == aT {
		goto au
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	aU = b1
av:
	if aU <= 0 {
		aa = aT
		goto E
	}
	w = 0
aw:
	F = 0
	if c == F {
		G = F
		goto m
	}
	if w < 0 {
		G = F
		goto m
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b2 <= w {
		G = F
		goto m
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3+w<<2)))
	G = b4
m:
	b5 = Fn16823(m, b0, G)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if b5 == 0 {
		goto ax
	}
	aV = w + 1
	if c == 0 {
		goto ay
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)))
	aW = b7
az:
	if aV < aW {
		w = aV
		goto aw
	}
	aa = 0
E:
	if aa != 0 {
		goto l
	}
	if b == 0 {
		goto aA
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b)))
	aX = b8
aB:
	if aX <= 0 {
		o = v
		goto g
	}
	x = 0
aC:
	H = 0
	if b == H {
		I = H
		goto n
	}
	if x < 0 {
		I = H
		goto n
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)))
	if b9 <= x {
		I = H
		goto n
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(ca+x<<2)))
	I = cb
n:
	cc = *(*int32)(unsafe.Add(a, uint32(I)+28))
	if c == 0 {
		goto aD
	}
	cd = *(*int32)(unsafe.Add(a, uint32(c)))
	aY = cd
aE:
	if aY <= 0 {
		goto F
	}
	y = 0
aF:
	J = 0
	if c == J {
		K = J
		goto o
	}
	if y < 0 {
		K = J
		goto o
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	if ce <= y {
		K = J
		goto o
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(cf+y<<2)))
	K = cg
o:
	ch = Fn16823(m, cc, K)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if ch != 0 {
		goto aG
	}
	o = v | 512
	goto g
ao:
	v = f | 1024
	goto C
an:
	Y = 2
	goto A
aq:
	u = f | 1024
	goto B
as:
	aS = -1
	goto at
au:
	aU = -1
	goto av
ax:
	aa = 1
	goto E
ay:
	aW = -1
	goto az
aA:
	aX = -1
	goto aB
aH:
	o = v
	goto g
F:
	a1 = x + 1
	if b == 0 {
		goto aI
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)))
	a2 = ck
aJ:
	if a1 < a2 {
		x = a1
		goto aC
	}
	goto aH
aD:
	aY = -1
	goto aE
aG:
	aZ = y + 1
	if c == 0 {
		goto aK
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	a0 = cj
aL:
	if aZ < a0 {
		y = aZ
		goto aF
	}
	goto F
aK:
	a0 = -1
	goto aL
aI:
	a2 = -1
	goto aJ
N:
	*(*int32)(unsafe.Add(a, uint32(p))) = a6
	ag = a6
	goto q
}
func Fn13726(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var Y, b, Z, aa, ab, d, g, e, ac, ad, ae, af, ag, u, ah, ai int32
	var aj, v, ak, al, w, am, an, ao, ap, f, x, y, aq, ar, as, l int32
	var at, au, av, z, aw, ax, ay, A, az, aA, aB, B, aC, aD, aE, C int32
	var aF, aG, aH, D, aI, aJ, aK, E, aL, aM, aN, F, aO, aP, aQ, aR int32
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, G, a3, H, a4, a5 int32
	var a6, a7, a8, a9, ba, I, h, bb, bc, bd, be, bf, bg, bh, bi, bj int32
	var bk, bl, bm, bn, bo, bp, bq, br, bs, p, i, bt, bu, j, J, n int32
	var K, L, bv, N, bw, O, bx, by, q, r, s, P, bz, bA, Q, R int32
	var S, bB, bC, o, bD, bE, bF, k, bG, T, U, bH, bI, bJ, bK, bL int32
	var bM, bN, bO, bP, bQ, V, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0 int32
	var b1, b2, b3, b4, b5, b6, t, W, X, b7, b8, b9, ca, cb, cc, cd int32
	var ce, cf, c int32
	var cg, ch int64
	Y = m.G0
	b = Y - 128
	m.G0 = b
	if l2 != 1 {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+2600))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+2596))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+2476))
	if e != 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+2480))
	if ac != 0 {
		goto e
	}
	Fn14959(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn14960(m, 8982545, 116, 8607198)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn13731(m, l0, 80, 786691)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	c = 0
b:
	m.G0 = b + 128
	return c
i:
	Fn14959(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn14960(m, 8982545, 107, 8607198)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn13731(m, l0, 80, 786691)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		c = 0
		goto b
	}
a:
	return 0
e:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ag == 21 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+2480))
	if v != 0 {
		goto k
	}
	w = Fn15099(m, e)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if 0 <= w {
		f = w
		goto f
	}
	Fn14959(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn14960(m, 8982545, 140, 8607198)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn13731(m, l0, 80, 786691)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	c = 0
	goto b
g:
	c = 1
	goto b
j:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if u != 0 {
		goto l
	}
m:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = aj
	goto g
l:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	base.MemoryCopy(m, ah, ai, u)
	goto m
f:
	if l3 == 0 {
		goto n
	}
o:
	if uint32(f) <= 7 {
		goto p
	}
	l = f - 8
	if l != 0 {
		goto q
	}
r:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2452)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(g+l))))
	av = at ^ au
	*(*uint8)(unsafe.Add(a, uint32(l+d))) = uint8(av)
	z = f - 7
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2453)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(g+z))))
	ay = aw ^ ax
	*(*uint8)(unsafe.Add(a, uint32(d+z))) = uint8(ay)
	A = f - 6
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2454)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(g+A))))
	aB = az ^ aA
	*(*uint8)(unsafe.Add(a, uint32(d+A))) = uint8(aB)
	B = f - 5
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2455)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(g+B))))
	aE = aC ^ aD
	*(*uint8)(unsafe.Add(a, uint32(d+B))) = uint8(aE)
	C = f - 4
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2456)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(g+C))))
	aH = aF ^ aG
	*(*uint8)(unsafe.Add(a, uint32(d+C))) = uint8(aH)
	D = f - 3
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2457)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(g+D))))
	aK = aI ^ aJ
	*(*uint8)(unsafe.Add(a, uint32(d+D))) = uint8(aK)
	E = f - 2
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2458)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(g+E))))
	aN = aL ^ aM
	*(*uint8)(unsafe.Add(a, uint32(d+E))) = uint8(aN)
	F = f - 1
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2459)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(g+F))))
	aQ = aO ^ aP
	*(*uint8)(unsafe.Add(a, uint32(d+F))) = uint8(aQ)
	aR = Fn13768(m, l0)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR == 0 {
		goto s
	}
	aT = Fn15874(m, b+12, b+123, 5)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT == 0 {
		goto c
	}
	cg = int64(*(*int32)(unsafe.Add(a, uint32(l1)+4)))
	aV = Fn15882(m, b+12, cg, 1)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV == 0 {
		goto c
	}
	ch = int64(*(*int32)(unsafe.Add(a, uint32(l1))))
	aX = Fn15882(m, b+12, ch, 2)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 0 {
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+2612))
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a1 = Fn15882(m, b+12, base.I64_extend_i32_u(aZ+a0), 2)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 == 0 {
		goto c
	}
	G = b + 44
	if G == 0 {
		goto t
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b+12)+12))
	*(*int32)(unsafe.Add(a, uint32(G))) = a3
	H = 1
u:
	if H == 0 {
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if a4 != 5 {
		goto c
	}
	a5 = Fn15880(m, b+12)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 != 0 {
		goto v
	}
c:
	Fn14959(m)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	Fn14960(m, 8982545, 180, 8607198)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Fn13731(m, l0, 80, 786691)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	Fn15888(m, b+12)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	c = 0
	goto b
k:
	ak = Fn15489(m, v)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	f = ak
	goto f
n:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+2612))
	if !(uint32(x) < uint32(y+1)) {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x - y
		goto o
	}
	c = 0
	goto b
p:
	Fn14959(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Fn14960(m, 8982545, 159, 8607198)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn13731(m, l0, 80, 786691)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	c = 0
	goto b
q:
	base.MemoryCopy(m, d, g, l)
	goto r
s:
	c = 0
	goto b
v:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+2480))
	if I != 0 {
		goto w
	}
	if e == 0 {
		goto x
	}
	bC = *(*int32)(unsafe.Add(a, uint32(e)))
	o = bC
y:
	if o == 0 {
		goto z
	}
	k = 0
	if o == k {
		goto A
	}
	bG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	T = bG & 983047
B:
	U = 0
	bH = Fn15060(m, e, U, U, d, l3)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if 0 < bH {
		goto C
	}
D:
	Fn14959(m)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	Fn14960(m, 8982545, 220, 8607198)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	Fn13731(m, l0, 80, 786691)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	c = k
	goto b
t:
	H = 0
	goto u
w:
	h = Fn15488(m, I)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if h == 0 {
		goto d
	}
	bc = Fn15491(m, h, d, f)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc == 0 {
		goto d
	}
	be = Fn15491(m, h, b+123, 5)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be == 0 {
		goto d
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bi = Fn15491(m, h, bg, bh)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi == 0 {
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+2612))
	bl = Fn15492(m, h, b+48, b+40, bk)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl != 0 {
		goto E
	}
d:
	Fn14959(m)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	Fn14960(m, 8982545, 193, 8607198)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	Fn13731(m, l0, 80, 786691)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	Fn15487(m, h)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	c = 0
	goto b
E:
	br = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = br + bs
	i = *(*int32)(unsafe.Add(a, uint32(l0)+2612))
	if l3 != 0 {
		goto F
	}
	j = 0
	J = b + 48
	if i == j {
		goto G
	}
	if i != 1 {
		goto H
	}
	s = j
	P = j
I:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(J+s))))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(p+s))))
	Q = P | (bz ^ bA)
J:
	R = Q
K:
	if R != 0 {
		S = j
		goto L
	}
M:
	S = 1
L:
	Fn15487(m, h)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	c = S
	goto b
F:
	if i != 0 {
		goto N
	}
O:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+2612))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bt + bu
	goto M
N:
	base.MemoryCopy(m, p, b+48, i)
	goto O
G:
	R = 0
	goto K
H:
	n = j
	K = j
P:
	L = J + n
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	N = p + n
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	O = 1
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(L+O))))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(N+O))))
	q = K | (bv ^ bw) | (bx ^ by)
	r = n + 2
	if i&-2 != r {
		n = r
		K = q
		goto P
	}
	if i&1 == 0 {
		Q = q
		goto J
	}
	s = r
	P = q
	goto I
x:
	o = 0
	goto y
z:
	Fn14959(m)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	Fn14960(m, 8982545, 213, 8607198)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	Fn13731(m, l0, 80, 786691)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	c = 0
	goto b
A:
	T = 0
	goto B
h:
	if T == 7 {
		goto Q
	}
R:
	bU = Fn15064(m, e, 0, b+48, b+123, 5)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if bU <= 0 {
		c = k
		goto b
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bZ = Fn15064(m, e, bW, b+48, bX, bY)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if bZ <= 0 {
		c = k
		goto b
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	b3 = Fn15067(m, e, b1+b2, b+40)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if b3 <= 0 {
		c = k
		goto b
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	t = b5 + b6
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = base.B2i32(t == W)
	if l3 == 0 {
		c = X
		goto b
	}
	if W != t {
		c = X
		goto b
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+2612))
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	b9 = Fn15074(m, e, 16, b7, b8+t)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if b9 <= 0 {
		goto S
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+2612))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ce + cf
	goto g
C:
	if l3 != 0 {
		goto h
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+2612))
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bM = Fn15074(m, e, 17, bJ, bK+bL)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if 0 < bM {
		goto h
	}
	goto D
Q:
	V = 0
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bS = Fn15064(m, e, V, b+48, V, bR)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if bS <= 0 {
		c = k
		goto b
	}
	goto R
S:
	Fn14959(m)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	Fn14960(m, 8982545, 247, 8607198)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	Fn13731(m, l0, 80, 786691)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	c = 0
	goto b
}
func Fn14633(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, be, d, ag, l, ah, bf, ai, n, v, b, bg, w, o, bh, bi int32
	var aj, x, ak, bj, bk, bl, bm, al, J, bn, am, K, an, ao, y, bo int32
	var bp, bq, ap, br, bs, bt, aq, bu, L, bv, bw, bx, ar, by, bz, bA int32
	var as, bB, bC, bD, bE, N, bF, bG, at, bH, O, bI, bJ, au, bK, av int32
	var z, bL, aw, ax, ay, P, Q, bM, bN, az, bO, aA, R, aB, A, aC int32
	var bP, S, bQ, bR, aD, bS, aE, T, aF, B, aG, bT, U, bU, bV, aH int32
	var bW, aI, V, aJ, C, aK, bX, W, bY, bZ, aL, b0, aM, aN, aO, b1 int32
	var aP, aQ, f, g, c, h, b2, b3, aR, b4, aS, aT, X, i, Y, p int32
	var aU, Z, aV, aW, D, E, aX, aY, b5, aZ, a0, aa, j, ab, q, a1 int32
	var ac, a2, a3, F, G, a4, a5, b6, b7, b8, b9, a6, a7, ad, k, ae int32
	var r, a8, af, a9, ba, H, I, bb, bc, ca, cb, cc, bd, cd, s, t int32
	var e int32
	u = 0
	be = m.G0
	d = be - 16
	m.G0 = d
	if l0 == u {
		goto b
	}
	ag = 0
	if l1 <= ag {
		n = l1
		v = u
		b = ag
		goto k
	}
	l = u
n:
	ah = l0 + l
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if bf == 58 {
		goto o
	}
	ai = l + 1
	if l1 != ai {
		l = ai
		goto n
	}
	n = l1
	v = u
	b = 0
k:
	if n == -1 {
		goto p
	}
	w = n
q:
	o = -588
r:
	bh = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[132])))
	if bh == w {
		goto s
	}
t:
	ao = o + 12
	if ao != 0 {
		o = ao
		goto r
	}
u:
	Fn14959(m)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	Fn14960(m, 8979801, 275, 8993134)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	Fn14961(m, 13, 194, 8560137, d)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
b:
	e = -1
c:
	m.G0 = d + 16
	return e
f:
	e = 1
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = t
	goto f
o:
	n = l
	v = l ^ -1 + l1
	b = ah + 1
	goto k
p:
	bg = Fn27955(m, l0)
	a = m.M
	w = bg
	goto q
v:
	if y&65536 == 0 {
		goto w
	}
	switch y - 65537 {
	case 0:
		goto x
	case 1:
		goto y
	default:
		goto f
	case 3:
		goto z
	case 4:
		goto A
	case 5:
		goto B
	case 6:
		goto C
	case 7:
		goto D
	}
E:
	y = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[133])))
	if y != -1 {
		goto v
	}
	goto u
s:
	bi = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[134])))
	aj = 0
	if w == aj {
		goto F
	}
	x = aj
G:
	ak = bi + x
	bj = int32(*(*int8)(unsafe.Add(a, uint32(ak))))
	bk = Fn15801(m, bj)
	a = m.M
	bl = int32(*(*int8)(unsafe.Add(a, uint32(l0+x))))
	bm = Fn15801(m, bl)
	a = m.M
	al = bk - bm
	if al != 0 {
		K = al
		goto l
	}
	J = 0
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if bn == J {
		K = J
		goto l
	}
	am = x + 1
	if uint32(am) < uint32(w) {
		x = am
		goto G
	}
	K = J
l:
	an = K
H:
	if an == 0 {
		goto E
	}
	goto t
F:
	an = 0
	goto H
a:
	return 0
w:
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = y
	ap = 0
	if b != 0 {
		e = ap
		goto c
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l0+n))))
	if br == 0 {
		e = ap
		goto c
	}
	Fn14959(m)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	Fn14960(m, 8979801, 285, 8993134)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	aq = 0
	Fn14961(m, 13, 189, aq, aq)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto b
D:
	if b == 0 {
		goto I
	}
	aS = 9088660
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aT == 0 {
		goto J
	}
	X = b + 1
	i = aS
	Y = 4
	p = aT
K:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if p != aU {
		D = i
		E = p
		goto g
	}
	if aU == 0 {
		D = i
		E = p
		goto g
	}
	if Y == 0 {
		D = i
		E = p
		goto g
	}
	Z = 1
	aV = i + Z
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if aW != 0 {
		X = X + Z
		i = aV
		Y = Y - Z
		p = aW
		goto K
	}
	D = aV
	E = 0
g:
	aX = D
	aY = E
L:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if aY-b5 == 0 {
		goto M
	}
	aZ = 9161529
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if a0 == 0 {
		goto N
	}
	aa = b + 1
	j = aZ
	ab = 3
	q = a0
O:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if q != a1 {
		F = j
		G = q
		goto h
	}
	if a1 == 0 {
		F = j
		G = q
		goto h
	}
	if ab == 0 {
		F = j
		G = q
		goto h
	}
	ac = 1
	a2 = j + ac
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if a3 != 0 {
		aa = aa + ac
		j = a2
		ab = ab - ac
		q = a3
		goto O
	}
	F = a2
	G = 0
h:
	a4 = F
	a5 = G
P:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if a5-b6 == 0 {
		goto Q
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if b7 != 72 {
		goto i
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if b8 != 69 {
		goto i
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if b9 != 88 {
		goto i
	}
	s = l2
	t = 3
	goto e
d:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	s = c
	t = h
	goto e
A:
	W = *(*int32)(unsafe.Add(a, uint32(l2)+420))
	if W == 20 {
		goto R
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2)+420)) = W + 1
	aN = 20
	aO = l2 + W*aN + aN
	if aM == -1 {
		goto S
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int64)(unsafe.Add(a, uint32(l2))) = -1
	aP = b1
	aQ = aM
T:
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ
	f = 0
	g = aP
	c = aO
	h = 0
	goto d
z:
	U = *(*int32)(unsafe.Add(a, uint32(l2)+420))
	if U == 20 {
		goto U
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l2)))
	V = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+420)) = U + V
	aJ = 20
	C = l2 + U*aJ + aJ
	aK = 0
	if aI == -1 {
		goto V
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int64)(unsafe.Add(a, uint32(l2))) = -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aI
	f = aK
	g = bX
	c = C
	h = V
	goto d
C:
	S = *(*int32)(unsafe.Add(a, uint32(l2)+420))
	if S == 20 {
		goto W
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l2)))
	T = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+420)) = S + T
	aF = 20
	B = l2 + S*aF + aF
	aG = 0
	if aE == -1 {
		goto X
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int64)(unsafe.Add(a, uint32(l2))) = -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aE
	f = T
	g = bT
	c = B
	h = aG
	goto d
B:
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+420))
	if Q == 20 {
		goto Y
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l2)))
	R = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+420)) = Q + R
	aB = 20
	A = l2 + Q*aB + aB
	aC = 0
	if aA == -1 {
		goto Z
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int64)(unsafe.Add(a, uint32(l2))) = -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aA
	f = R
	g = bP
	c = A
	h = aC
	goto d
y:
	as = -1
	bB = Fn14636(m, b, v, d+12, d+8)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB == 0 {
		e = as
		goto c
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	if N != -1 {
		goto aa
	}
	O = *(*int32)(unsafe.Add(a, uint32(l2)+420))
	if O == 20 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+420)) = O + 1
	av = 20
	z = l2 + O*av + av
	if N != -1 {
		goto ac
	}
	aw = bD
	ax = bE
ad:
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = 0
	ay = 1
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(z))) = aw
	P = ay
m:
	if P != 0 {
		goto f
	}
	e = as
	goto c
x:
	L = -1
	bv = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bv != L {
		goto ae
	}
	bz = Fn14636(m, b, v, l2, l2+4)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if bz != 0 {
		goto f
	}
	e = L
	goto c
ae:
	Fn14959(m)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	Fn14960(m, 8979801, 296, 8993134)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	ar = 0
	Fn14961(m, 13, 181, ar, ar)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	e = L
	goto c
aa:
	Fn14959(m)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	Fn14960(m, 8979801, 475, 8623695)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	at = 0
	Fn14961(m, 13, 179, at, at)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	P = 0
	goto m
ab:
	Fn14959(m)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	Fn14960(m, 8979801, 480, 8623695)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	au = 0
	Fn14961(m, 13, 174, au, au)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	P = 0
	goto m
ac:
	bL = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int64)(unsafe.Add(a, uint32(l2))) = -1
	aw = N
	ax = bL
	goto ad
Y:
	Fn14959(m)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	Fn14960(m, 8979801, 480, 8623695)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	az = 0
	Fn14961(m, 13, 174, az, az)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto b
Z:
	*(*int32)(unsafe.Add(a, uint32(A))) = 16
	f = R
	g = 0
	c = A
	h = aC
	goto d
W:
	Fn14959(m)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	Fn14960(m, 8979801, 480, 8623695)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	aD = 0
	Fn14961(m, 13, 174, aD, aD)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto b
X:
	*(*int32)(unsafe.Add(a, uint32(B))) = 17
	f = T
	g = 0
	c = B
	h = aG
	goto d
U:
	Fn14959(m)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	Fn14960(m, 8979801, 480, 8623695)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	aH = 0
	Fn14961(m, 13, 174, aH, aH)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto b
V:
	*(*int32)(unsafe.Add(a, uint32(C))) = 3
	f = aK
	g = 0
	c = C
	h = V
	goto d
R:
	Fn14959(m)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	Fn14960(m, 8979801, 480, 8623695)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	aL = 0
	Fn14961(m, 13, 174, aL, aL)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto b
S:
	aP = 0
	aQ = 4
	goto T
I:
	Fn14959(m)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	Fn14960(m, 8979801, 333, 8993134)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	aR = 0
	Fn14961(m, 13, 160, aR, aR)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto b
J:
	aX = aS
	aY = 0
	goto L
M:
	s = l2
	t = 1
	goto e
N:
	a4 = aZ
	a5 = 0
	goto P
Q:
	s = l2
	t = 2
	goto e
i:
	a6 = 9019502
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if a7 == 0 {
		goto af
	}
	ad = b + 1
	k = a6
	ae = 6
	r = a7
ag:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if r != a8 {
		H = k
		I = r
		goto j
	}
	if a8 == 0 {
		H = k
		I = r
		goto j
	}
	if ae == 0 {
		H = k
		I = r
		goto j
	}
	af = 1
	a9 = k + af
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if ba != 0 {
		ad = ad + af
		k = a9
		ae = ae - af
		r = ba
		goto ag
	}
	H = a9
	I = 0
j:
	bb = H
	bc = I
ah:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if bc-ca == 0 {
		goto ai
	}
	Fn14959(m)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	Fn14960(m, 8979801, 345, 8993134)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	bd = 0
	Fn14961(m, 13, 160, bd, bd)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto b
af:
	bb = a6
	bc = 0
	goto ah
ai:
	s = l2
	t = 4
	goto e
}
func Fn14990(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var R, cr, A, b, cs, ag, ct, cu, bn, bo, aM, ah, cv, cw, bp, cx int32
	var bq, p, cy, cz, br, cA, cB, bs, bt, bu, cC, aN, ai, aj, bv, bw int32
	var S, T, U, B, q, aO, cD, bx, w, cE, aP, cF, cG, cH, aQ, ak int32
	var aR, by, bz, bA, bB, aS, bC, cI, bD, bE, aT, aU, aV, bF, al, am int32
	var an, d, cJ, cK, cL, bG, V, C, ao, cM, bH, cN, D, aW, E, ap int32
	var F, bI, cO, bJ, bK, cP, bL, W, cQ, bM, x, X, aX, bN, j, aq int32
	var k, ar, Y, aY, G, bO, bP, aZ, as, at, bQ, a0, a1, a2, bR, bS int32
	var a3, r, Z, s, au, bT, a4, av, a5, bU, e, f, g, bV, cR, H int32
	var bW, bX, bY, aw, ax, ay, cS, cT, cU, cV, a6, a7, a8, a9, bZ, cW int32
	var ba, b0, o, b1, cX, I, J, b2, b3, b4, az, aA, aB, cY, cZ, c0 int32
	var c1, bb, b5, aC, b6, c2, b7, b8, aa, ab, K, L, aD, N, b9, c3 int32
	var ca, cb, c4, cc, ac, c5, cd, y, ad, bc, ce, l, aE, n, aF, ae int32
	var bd, O, cf, cg, be, aG, aH, ch, bf, bg, bh, ci, cj, bi, t, af int32
	var u, aI, ck, bj, aJ, bk, cl, h, i, c, cm, c6, cn, co, v, c7 int32
	var bl, aK, aL, z, P, cp, c8, c9, da, cq, Q int32
	var bm int64
	R = 0
	cr = m.G0
	A = cr - 16
	m.G0 = A
	if l1 == R {
		Q = R
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if l0 == 0 {
		goto w
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ag = cs
x:
	if b == 0 {
		Q = R
		goto d
	}
	if ag == 0 {
		Q = R
		goto d
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = ct & -16
	cu = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if cu != 2 {
		goto y
	}
z:
	aM = *(*int32)(unsafe.Add(a, uint32(b)))
	if aM <= 0 {
		aN = l1
		ai = l2
		aj = R
		goto l
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aM < ah {
		goto A
	}
	bq = aM - ah
	if bq < l2 {
		goto B
	}
	p = l2
C:
	if 1502 <= p+ah {
		goto D
	}
	if p != 0 {
		goto E
	}
F:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bs = cB + p
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bs
	bt = l2 - p
	bu = l1 + p
	cC = *(*int32)(unsafe.Add(a, uint32(b)))
	if cC != bs {
		aN = bu
		ai = bt
		aj = p
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	aN = bu
	ai = bt
	aj = p
l:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bw = bv & (bv >> 31)
	if ai <= 0 {
		z = aj
		P = bw
		goto e
	}
	S = b + 1534
	T = b + 32
	U = aN
	B = ai
	q = aj
	aO = bw
G:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if cD <= 0 {
		z = q
		P = aO
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+8))
	w = Fn14239(m, ag, S+bx, 1024-bx)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto c
	}
	aP = 0
	cF = base.B2i32(w <= aP)
	if cF == aP {
		goto H
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ag)+28))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if cH&8 != 0 {
		goto I
	}
	if aQ == 0 {
		goto J
	}
	bE = aQ
	aT = w
K:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aT
	aU = bE
	aV = aT
L:
	bF = 0
	if aU == bF {
		z = q
		P = aV
		goto e
	}
	al = aU
	am = aV
	an = bF
M:
	d = al + an
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if cJ == 0 {
		goto m
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if cK&-1&256 != 0 {
		I = d
		goto f
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if cL == 0 {
		goto m
	}
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = bG
	if d <= bG {
		goto h
	}
	V = 0
	C = 1534
	ao = S
N:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(V+S))))
	if cM != 10 {
		o = C
		goto i
	}
	bH = V + 1535
	cN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if cN != 0 {
		goto O
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aW = V - C + 1535
	E = 0
	ap = D + 4
	F = *(*int32)(unsafe.Add(a, uint32(D)))
	if F <= E {
		W = E
		goto j
	}
	bI = F + ap
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(bI-1))))
	if cO != 61 {
		W = 0
		goto j
	}
	bJ = 1
	if F == bJ {
		W = bJ
		goto j
	}
	bK = 2
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(bI-bK))))
	if cP == 61 {
		goto P
	}
	bL = 1
Q:
	W = bL
j:
	if aW == 0 {
		goto R
	}
	if aW <= 0 {
		goto S
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(D)+88)))
	if cQ&2 != 0 {
		goto T
	}
	bM = 23375472
U:
	x = -1
	X = T
	aX = ao
	bN = aW
	j = F
	aq = W
	k = E
V:
	ar = int32(*(*int8)(unsafe.Add(a, uint32(aX))))
	if ar < 0 {
		e = j
		f = k
		g = x
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(ar+bM))))
	if Y == 255 {
		e = j
		f = k
		g = x
		goto a
	}
	if ar == 61 {
		goto W
	}
	if aq <= 0 {
		goto X
	}
	if Y&236 != 224 {
		e = j
		f = k
		g = x
		goto a
	}
	aY = aq
Y:
	if 2 < aY {
		e = j
		f = k
		g = x
		goto a
	}
	G = aY
Z:
	bO = 242
	bP = base.B2i32(Y != bO)
	if Y == bO {
		a3 = X
		r = j
		Z = G
		s = k
		au = bP
		goto n
	}
	if Y&236 != 224 {
		goto aa
	}
	aZ = j
ab:
	if aZ == 64 {
		goto ac
	}
	a0 = X
	a1 = aZ
	a2 = k
ad:
	bR = 1
	bS = bN - bR
	if bS != 0 {
		X = a0
		aX = aX + bR
		bN = bS
		j = a1
		aq = G
		k = a2
		goto V
	}
	a3 = a0
	r = a1
	Z = G
	s = a2
	au = bP
n:
	if r <= 0 {
		av = r
		a5 = s
		goto o
	}
	if r&3 == 0 {
		goto ae
	}
	if au == 0 {
		e = r
		f = s
		g = -1
		goto a
	}
	av = r
	a5 = s
o:
	bU = 0
	e = av
	f = a5
	g = au & (base.B2i32(Z == bU) | base.B2i32(av != bU))
a:
	*(*int32)(unsafe.Add(a, uint32(A+12))) = f
	*(*int32)(unsafe.Add(a, uint32(D))) = e
	bV = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(bV)+84)) = 0
	*(*int32)(unsafe.Add(a, uint32(bV))) = 0
	if g <= 0 {
		goto af
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	if C == 1534 {
		I = d
		goto f
	}
	H = d - C + 1534
	if H <= 0 {
		I = H
		goto f
	}
	bW = 3
	bX = H & bW
	bY = 0
	if uint32(bW) <= uint32(al+an-C+1533) {
		goto ah
	}
	a7 = bY
ai:
	a8 = a7 + ao
	a9 = a7 + S
	bZ = bX
aj:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(cW)
	ba = 1
	b0 = bZ - ba
	if b0 != 0 {
		a8 = a8 + ba
		a9 = a9 + ba
		bZ = b0
		goto aj
	}
	I = H
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	ab = I
p:
	K = *(*int32)(unsafe.Add(a, uint32(b)+28))
	L = 0
	aD = K + 4
	N = *(*int32)(unsafe.Add(a, uint32(K)))
	if N <= L {
		ac = L
		goto k
	}
	b9 = N + aD
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(b9-1))))
	if c3 != 61 {
		ac = 0
		goto k
	}
	ca = 1
	if N == ca {
		ac = ca
		goto k
	}
	cb = 2
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(b9-cb))))
	if c4 == 61 {
		goto ak
	}
	cc = 1
al:
	ac = cc
k:
	if ab == 0 {
		goto am
	}
	if ab <= 0 {
		goto an
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+88)))
	if c5&2 != 0 {
		goto ao
	}
	cd = 23375472
ap:
	y = -1
	ad = T
	bc = S
	ce = ab
	l = N
	aE = ac
	n = L
aq:
	aF = int32(*(*int8)(unsafe.Add(a, uint32(bc))))
	if aF < 0 {
		h = l
		i = n
		c = y
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(aF+cd))))
	if ae == 255 {
		h = l
		i = n
		c = y
		goto b
	}
	if aF == 61 {
		goto ar
	}
	if aE <= 0 {
		goto as
	}
	if ae&236 != 224 {
		h = l
		i = n
		c = y
		goto b
	}
	bd = aE
at:
	if 2 < bd {
		h = l
		i = n
		c = y
		goto b
	}
	O = bd
au:
	cf = 242
	cg = base.B2i32(ae != cf)
	if ae == cf {
		bi = ad
		t = l
		af = O
		u = n
		aI = cg
		goto q
	}
	if ae&236 != 224 {
		goto av
	}
	be = l
aw:
	if be == 64 {
		goto ax
	}
	bf = ad
	bg = be
	bh = n
ay:
	ci = 1
	cj = ce - ci
	if cj != 0 {
		ad = bf
		bc = bc + ci
		ce = cj
		l = bg
		aE = O
		n = bh
		goto aq
	}
	bi = bf
	t = bg
	af = O
	u = bh
	aI = cg
q:
	if t <= 0 {
		aJ = t
		bk = u
		goto r
	}
	if t&3 == 0 {
		goto az
	}
	if aI == 0 {
		h = t
		i = u
		c = -1
		goto b
	}
	aJ = t
	bk = u
r:
	cl = 0
	h = aJ
	i = bk
	c = aI & (base.B2i32(af == cl) | base.B2i32(aJ != cl))
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	*(*int32)(unsafe.Add(a, uint32(K))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	if c < 0 {
		goto aA
	}
	co = *(*int32)(unsafe.Add(a, uint32(b)))
	if co < B {
		goto aB
	}
	v = B
aC:
	if v != 0 {
		goto aD
	}
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	c7 = *(*int32)(unsafe.Add(a, uint32(b)))
	if c7 == v {
		goto aF
	}
aG:
	bl = U + v
	aK = B - v
	aL = v + q
s:
	if 0 < aK {
		U = bl
		B = aK
		q = aL
		aO = am
		goto G
	}
	z = aL
	P = am
e:
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	c8 = *(*int32)(unsafe.Add(a, uint32(cp)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	da = *(*int32)(unsafe.Add(a, uint32(cp)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c9 | da&15
	if z != 0 {
		goto aH
	}
	cq = P
aI:
	Q = cq
d:
	m.G0 = A + 16
	return Q
w:
	ag = 0
	goto x
y:
	bm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = bm
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bn
	*(*int64)(unsafe.Add(a, uint32(b))) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	bo = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(bo)+84)) = bm
	*(*int32)(unsafe.Add(a, uint32(bo))) = bn
	goto z
A:
	Fn14959(m)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto c
	}
	Fn14960(m, 8988253, 220, 8947791)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto c
	}
	bp = 0
	Fn14961(m, 32, 786691, bp, bp)
	a = m.M
	cx = m.ExcPending
	if cx == 0 {
		Q = -1
		goto d
	}
c:
	return 0
B:
	p = bq
	goto C
D:
	Fn14959(m)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto c
	}
	Fn14960(m, 8988253, 227, 8947791)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto c
	}
	br = 0
	Fn14961(m, 32, 786691, br, br)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto c
	}
	Q = -1
	goto d
E:
	base.MemoryCopy(m, l1, b+ah+32, p)
	goto F
H:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	al = cG
	am = aO
	an = w
	goto M
I:
	aU = aQ
	aV = w
	goto L
J:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aR = 0
	by = A + 12
	*(*int32)(unsafe.Add(a, uint32(by))) = aR
	bz = *(*int32)(unsafe.Add(a, uint32(ak)))
	if bz == aR {
		aS = 1
		goto t
	}
	bA = -1
	bB = Fn15053(m, ak, aR, ak+4, bz, bA)
	a = m.M
	if bB < 0 {
		aS = bA
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = 0
	*(*int32)(unsafe.Add(a, uint32(by))) = bB
	aS = 1
t:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(bC)+84)) = 0
	*(*int32)(unsafe.Add(a, uint32(bC))) = 0
	cI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aS < 0 {
		goto aJ
	}
	bD = w
aK:
	bE = cI
	aT = bD
	goto K
aJ:
	bD = -1
	goto aK
m:
	if w <= aP {
		ab = d
		goto p
	}
	if d < 1024 {
		bl = U
		aK = B
		aL = q
		goto s
	}
	ab = d
	goto p
h:
	if 0 < w {
		bl = U
		aK = B
		aL = q
		goto s
	}
	z = q
	P = am
	goto e
aL:
	if o == 1534 {
		goto aM
	}
	if o == d+1534 {
		aa = 0
		goto g
	}
	J = d - o + 1534
	if J <= 0 {
		aa = J
		goto g
	}
	b2 = 3
	b3 = J & b2
	b4 = 0
	if uint32(b2) <= uint32(al+an-o+1533) {
		goto aN
	}
	b5 = b4
aO:
	aC = b5 + b
	b6 = b3
aP:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(aC+o))))
	*(*uint8)(unsafe.Add(a, uint32(aC+1534))) = uint8(c2)
	b7 = 1
	b8 = b6 - b7
	if b8 != 0 {
		aC = aC + b7
		b6 = b8
		goto aP
	}
	aa = J
g:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aa
	goto h
aQ:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if cX != 0 {
		goto aL
	}
	I = d
	goto f
i:
	b1 = V + 1
	if d != b1 {
		V = b1
		C = o
		ao = b + o
		goto N
	}
	goto aQ
O:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	o = bH
	goto i
P:
	bL = bK
	goto Q
R:
	e = F
	f = E
	g = E
	goto a
S:
	a3 = T
	r = F
	Z = W
	s = E
	au = 1
	goto n
T:
	bM = 23375344
	goto U
W:
	aY = aq + 1
	goto Y
X:
	G = 0
	goto Z
aa:
	if 63 < j {
		e = j
		f = k
		g = x
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(j+ap))) = uint8(ar)
	aZ = j + 1
	goto ab
ac:
	as = 0
	at = Fn15053(m, D, X, ap, 64, G)
	a = m.M
	if at < as {
		e = as
		f = k
		g = x
		goto a
	}
	bQ = 0
	if base.B2i32(at == bQ)&base.B2i32(bQ < G) != 0 {
		e = as
		f = k
		g = x
		goto a
	}
	a0 = X + at
	a1 = as
	a2 = at + k
	goto ad
ae:
	bT = -1
	a4 = Fn15053(m, D, a3, ap, r, Z)
	a = m.M
	if a4 < 0 {
		goto aR
	}
	if Z <= 0 {
		goto u
	}
	if a4 != 0 {
		goto u
	}
	e = 0
	f = s
	g = bT
	goto a
aR:
	e = 0
	f = s
	g = bT
	goto a
u:
	av = 0
	a5 = a4 + s
	goto o
af:
	cR = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if cR == 0 {
		o = bH
		goto i
	}
	goto ag
ah:
	aw = bY
aS:
	ax = b + aw
	ay = aw + ao
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	*(*uint8)(unsafe.Add(a, uint32(ax+1534))) = uint8(cS)
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(ay+1))))
	*(*uint8)(unsafe.Add(a, uint32(ax+1535))) = uint8(cT)
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(ay+2))))
	*(*uint8)(unsafe.Add(a, uint32(ax+1536))) = uint8(cU)
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(ay+3))))
	*(*uint8)(unsafe.Add(a, uint32(ax+1537))) = uint8(cV)
	a6 = aw + 4
	if H&2147483644 != a6 {
		aw = a6
		goto aS
	}
	if bX == 0 {
		I = H
		goto f
	}
	a7 = a6
	goto ai
aM:
	if d != 1024 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1
	aa = 0
	goto g
aN:
	az = b4
aT:
	aA = az + b
	aB = az + (b + o)
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	*(*uint8)(unsafe.Add(a, uint32(aA+1534))) = uint8(cY)
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(aB+1))))
	*(*uint8)(unsafe.Add(a, uint32(aA+1535))) = uint8(cZ)
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(aB+2))))
	*(*uint8)(unsafe.Add(a, uint32(aA+1536))) = uint8(c0)
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(aB+3))))
	*(*uint8)(unsafe.Add(a, uint32(aA+1537))) = uint8(c1)
	bb = az + 4
	if J&2147483644 != bb {
		az = bb
		goto aT
	}
	if b3 == 0 {
		aa = J
		goto g
	}
	b5 = bb
	goto aO
ak:
	cc = cb
	goto al
am:
	h = N
	i = L
	c = L
	goto b
an:
	bi = T
	t = N
	af = ac
	u = L
	aI = 1
	goto q
ao:
	cd = 23375344
	goto ap
ar:
	bd = aE + 1
	goto at
as:
	O = 0
	goto au
av:
	if 63 < l {
		h = l
		i = n
		c = y
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(l+aD))) = uint8(aF)
	be = l + 1
	goto aw
ax:
	aG = 0
	aH = Fn15053(m, K, ad, aD, 64, O)
	a = m.M
	if aH < aG {
		h = aG
		i = n
		c = y
		goto b
	}
	ch = 0
	if base.B2i32(aH == ch)&base.B2i32(ch < O) != 0 {
		h = aG
		i = n
		c = y
		goto b
	}
	bf = ad + aH
	bg = aG
	bh = aH + n
	goto ay
az:
	ck = -1
	bj = Fn15053(m, K, bi, aD, t, af)
	a = m.M
	if bj < 0 {
		goto aU
	}
	if af <= 0 {
		goto v
	}
	if bj != 0 {
		goto v
	}
	h = 0
	i = u
	c = ck
	goto b
aU:
	h = 0
	i = u
	c = ck
	goto b
v:
	aJ = 0
	bk = bj + u
	goto r
aA:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = cm
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if c6 != 0 {
		goto aV
	}
	cn = c
aW:
	z = q
	P = cn
	goto e
aV:
	cn = cm
	goto aW
aB:
	v = co
	goto aC
aD:
	base.MemoryCopy(m, U, T, v)
	goto aE
aF:
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	goto aG
aH:
	cq = z
	goto aI
}
func Fn16967(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, b, f, x, y, z, A, B, C, D, E, F, G, H, I, g int32
	var J, K, L, N, O, P, h, Q, R, S, T, U, V, i, W, X int32
	var Y, Z, aa, ab, j, ac, ad, k, ae, af, ag, ah, l, ai, aj, ak int32
	var al, am, n, o, an, ao, ap, aq, p, ar, as, at, au, av, aw, d int32
	var q, ax, e, ay, az, aA, aB, aC, aD, aE, aF, aG, r, aH, aI, aJ int32
	var aK, s, aL, aM, aN, aO, t, aP, aQ, aR, aS, u, aT, aU, aV, aW int32
	var v, aX, aY, aZ, a0, a1, a2, c int32
	var a3 int64
	_ = az
	w = m.G0
	b = w - 368
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	switch f - 1 {
	case 0:
		goto d
	case 1, 9:
		goto e
	case 2:
		goto f
	case 3, 20:
		goto g
	case 4:
		goto h
	case 5:
		goto i
	case 6, 24, 26:
		goto j
	default:
	case 8:
		goto k
	case 11:
		goto l
	case 15:
		goto m
	case 16:
		goto n
	case 17, 22, 23, 25:
		goto o
	case 18:
		goto p
	case 19:
		goto q
	case 21:
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b))) = l3
	a1 = Fn14268(m, l0, 9139917, b)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	c = int32(uint32(a1^-1) >> 31)
b:
	m.G0 = b + 368
	return c
r:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(v)))
	aY = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = l3
	aZ = Fn14268(m, l0, 8557551, b+272)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	c = int32(uint32(aZ^-1) >> 31)
	goto b
q:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(u)))
	aU = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = l3
	aV = Fn14268(m, l0, 8557551, b+256)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	c = int32(uint32(aV^-1) >> 31)
	goto b
p:
	t = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(t)))
	aQ = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = l3
	aR = Fn14268(m, l0, 8557551, b+240)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	c = int32(uint32(aR^-1) >> 31)
	goto b
o:
	s = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(s)))
	aM = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = l3
	aN = Fn14268(m, l0, 8557551, b+224)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	c = int32(uint32(aN^-1) >> 31)
	goto b
n:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(r)))
	aJ = Fn14090(m, l0, aH, aI, l3, 1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	c = base.B2i32(0 < aJ)
	goto b
m:
	d = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch l1 - 467 {
	case 0, 4, 7, 18, 33:
		goto s
	case 1, 2, 3, 5, 6, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32:
		goto c
	default:
	}
	if 4 <= uint32(l1-875) {
		goto c
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = q
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	e = Fn16985(m, b+288, ax)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if e == 0 {
		goto t
	}
	aB = Fn14057(m, l0, e, l3, 131072)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Fn16987(m, e)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	c = base.B2i32(0 < aB)
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = l3
	av = Fn14268(m, l0, 9084250, b+208)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	c = base.B2i32(3 < av)
	goto b
l:
	p = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	as = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = l3
	at = Fn14268(m, l0, 8557551, b+192)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	c = int32(uint32(at^-1) >> 31)
	goto b
j:
	o = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	ao = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = l3
	ap = Fn14268(m, l0, 8557551, b+176)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	c = int32(uint32(ap^-1) >> 31)
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = l3
	j = 0
	ac = Fn14268(m, l0, 8558177, b+160)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac < 0 {
		c = j
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ae = Fn16076(m, b+288, 80, k, 1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae <= 0 {
		c = j
		goto b
	}
	ag = Fn16077(m, k)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	l = Fn16070(m, ag)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if l != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 288
	al = Fn14268(m, l0, 8580213, b+128)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	n = al
v:
	c = int32(uint32(n^-1) >> 31)
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l3
	aa = Fn14268(m, l0, 9080335, b+112)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	c = base.B2i32(3 < aa)
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l3
	U = Fn14268(m, l0, 8558177, b+96)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U < 0 {
		c = 0
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	W = *(*int32)(unsafe.Add(a, uint32(i)+8))
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	Y = Fn16810(m, l0, W, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	c = Y
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l3
	O = Fn14268(m, l0, 8558177, b+80)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O < 0 {
		c = 0
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(h)+8))
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	S = Fn16810(m, l0, Q, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	c = S
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l3
	C = Fn14268(m, l0, 8558177, b - -64)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C < 0 {
		c = 0
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	F = Fn14037(m, b+288, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if 0 < F {
		goto w
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	J = *(*int32)(unsafe.Add(a, uint32(g)+8))
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	L = Fn16810(m, l0, J, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	c = L
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if x != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	A = Fn14268(m, l0, 9105904, b+16)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	c = base.B2i32(4 < A)
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l3
	y = Fn14268(m, l0, 9102814, b+32)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		c = base.B2i32(3 < y)
		goto b
	}
a:
	return 0
w:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a3
	H = Fn14268(m, l0, 8886096, b+48)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	c = base.B2i32(0 < H)
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b + 288
	aj = Fn14268(m, l0, 9232606, b+144)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	n = aj
	goto v
c:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	aF = Fn14090(m, l0, q, aE, l3, 1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	c = base.B2i32(0 < aF)
	goto b
t:
	az = Fn14245(m, l0, 9344641)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	c = 0
	goto b
}
func Fn17211(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ba, e, q, F, b, G, ag, H, c, I, bb, bc, bd, be, ah, bf int32
	var bg, bh, ai, bi, bj, bk, aj, bl, bm, bn, ak, bo, bp, bq, al, br int32
	var bs, bt, am, bu, bv, bw, an, bx, by, bz, ao, bA, bB, bC, ap, bD int32
	var bE, bF, aq, bG, bH, bI, ar, bJ, bK, bL, as, bM, bN, bO, at, bP int32
	var bQ, bR, au, bS, bT, bU, av, aw, bV, bW, bX, J, ax, K, L, r int32
	var N, g, O, ay, P, n, Q, bY, bZ, b0, az, b1, b2, aA, b3, b4 int32
	var aB, b5, b6, R, aC, S, T, U, V, W, s, t, X, aD, b7, i int32
	var aE, u, b8, aF, aG, aH, b9, aI, ca, cb, v, cc, aJ, cd, ce, cf int32
	var aK, Y, aL, aM, Z, h, j, aN, cg, ch, ci, cj, aO, ck, cl, cm int32
	var aP, cn, co, cp, aQ, cq, cr, cs, aa, aR, aS, ab, w, x, o, f int32
	var k, d, ct, l, aT, cu, aU, ac, cv, aV, cw, cx, y, cy, aW, cz int32
	var cA, cB, z, aX, p, aY, cC, aZ, cD, cE, cF, A, a0, a1, B, cG int32
	var a2, a3, a4, C, ad, ae, a5, D, E, cH, a6, cI, a7, cJ, a8, cK int32
	var af, a9 int32
	var cL, cM int64
	ba = m.G0
	e = ba - 16
	m.G0 = e
	if l2 == 0 {
		goto c
	}
	if l0 != l1 {
		goto e
	}
	if (l0|l4)&3 != 0 {
		goto f
	}
	if uint32(l2) < 16 {
		f = l0
		k = l1
		d = l2
		goto b
	}
	h = l0
	j = l1
	aN = l2
g:
	m.T0[l5].(func(*base.Module, int32, int32, int32))(m, h, e, l3)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(h)))
	ci = *(*int32)(unsafe.Add(a, uint32(l4)))
	cj = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ci ^ cj
	*(*int32)(unsafe.Add(a, uint32(l4))) = ch
	aO = 4
	ck = *(*int32)(unsafe.Add(a, uint32(h+aO)))
	cl = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(j+aO))) = cl ^ cm
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = ck
	aP = 8
	cn = *(*int32)(unsafe.Add(a, uint32(h+aP)))
	co = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(j+aP))) = co ^ cp
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = cn
	aQ = 12
	cq = *(*int32)(unsafe.Add(a, uint32(h+aQ)))
	cr = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(j+aQ))) = cr ^ cs
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = cq
	aa = 16
	aR = j + aa
	aS = h + aa
	ab = aN - aa
	if 15 < uint32(ab) {
		h = aS
		j = aR
		aN = ab
		goto g
	}
	w = aS
	x = aR
	o = ab
d:
	if o == 0 {
		goto c
	}
	f = w
	k = x
	d = o
b:
	m.T0[l5].(func(*base.Module, int32, int32, int32))(m, f, e, l3)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if d == 1 {
		goto h
	}
	l = 0
i:
	aT = f + l
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	aU = k + l
	ac = l4 + l
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	aV = l + e
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	cx = cv ^ cw
	*(*uint8)(unsafe.Add(a, uint32(aU))) = uint8(cx)
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(cu)
	y = 1
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(aT+y))))
	aW = ac + y
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(aV+y))))
	cB = cz ^ cA
	*(*uint8)(unsafe.Add(a, uint32(aU+y))) = uint8(cB)
	*(*uint8)(unsafe.Add(a, uint32(aW))) = uint8(cy)
	z = l + 2
	if d&-2 != z {
		l = z
		goto i
	}
	aX = z - d
	if d&1 == 0 {
		goto j
	}
	p = z
	aY = aX + 17
k:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(f+p))))
	aZ = l4 + p
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(p+e))))
	cF = cD ^ cE
	*(*uint8)(unsafe.Add(a, uint32(k+p))) = uint8(cF)
	*(*uint8)(unsafe.Add(a, uint32(aZ))) = uint8(cC)
	A = aY
l:
	a0 = (A - d) & 3
	if a0 != 0 {
		goto m
	}
	C = d
n:
	if 4294967292 < uint32(d-A) {
		goto c
	}
	ad = f
	ae = l4
	a5 = A
o:
	D = ae + C
	E = ad + C
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(cH)
	a6 = 1
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(E+a6))))
	*(*uint8)(unsafe.Add(a, uint32(D+a6))) = uint8(cI)
	a7 = 2
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(E+a7))))
	*(*uint8)(unsafe.Add(a, uint32(D+a7))) = uint8(cJ)
	a8 = 3
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(E+a8))))
	*(*uint8)(unsafe.Add(a, uint32(D+a8))) = uint8(cK)
	af = 4
	a9 = a5 - af
	if C != a9 {
		ad = ad + af
		ae = ae + af
		a5 = a9
		goto o
	}
c:
	m.G0 = e + 16
	return
e:
	if (l1|l4|l0)&3 != 0 {
		goto p
	}
	if uint32(l2) < 16 {
		f = l0
		k = l1
		d = l2
		goto b
	}
	N = l0
	O = l1
	P = l2
	Q = l4
	r = N
	g = O
	ay = P
	n = Q
q:
	m.T0[l5].(func(*base.Module, int32, int32, int32))(m, r, g, l3)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(g)))
	b0 = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(g))) = bZ ^ b0
	az = g + 4
	b1 = *(*int32)(unsafe.Add(a, uint32(az)))
	b2 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(az))) = b1 ^ b2
	aA = g + 8
	b3 = *(*int32)(unsafe.Add(a, uint32(aA)))
	b4 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(aA))) = b3 ^ b4
	aB = g + 12
	b5 = *(*int32)(unsafe.Add(a, uint32(aB)))
	b6 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(aB))) = b5 ^ b6
	R = 16
	aC = g + R
	S = r + R
	T = ay - R
	if 15 < uint32(T) {
		N = S
		O = aC
		P = T
		Q = r
		r = N
		g = O
		ay = P
		n = Q
		goto q
	}
	U = S
	V = aC
	W = T
	s = S - 16
r:
	if s == l4 {
		w = U
		x = V
		o = W
		goto d
	}
	cL = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(l4))) = cM
	w = U
	x = V
	o = W
	goto d
p:
	if uint32(l2) < 16 {
		f = l0
		k = l1
		d = l2
		goto b
	}
	F = l0
	G = l1
	H = l2
	I = l4
	q = F
	b = G
	ag = H
	c = I
s:
	m.T0[l5].(func(*base.Module, int32, int32, int32))(m, q, b, l3)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	be = bc ^ bd
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(be)
	ah = b + 1
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	bh = bf ^ bg
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(bh)
	ai = b + 2
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	bk = bi ^ bj
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(bk)
	aj = b + 3
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	bn = bl ^ bm
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(bn)
	ak = b + 4
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	bq = bo ^ bp
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(bq)
	al = b + 5
	br = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	bt = br ^ bs
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(bt)
	am = b + 6
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	bw = bu ^ bv
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(bw)
	an = b + 7
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	bz = bx ^ by
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(bz)
	ao = b + 8
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	bC = bA ^ bB
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(bC)
	ap = b + 9
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	bF = bD ^ bE
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(bF)
	aq = b + 10
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	bI = bG ^ bH
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(bI)
	ar = b + 11
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	bL = bJ ^ bK
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(bL)
	as = b + 12
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	bO = bM ^ bN
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(bO)
	at = b + 13
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	bR = bP ^ bQ
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(bR)
	au = b + 14
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	bU = bS ^ bT
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(bU)
	av = 15
	aw = b + av
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	bX = bV ^ bW
	*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(bX)
	J = 16
	ax = b + J
	K = q + J
	L = ag - J
	if uint32(av) < uint32(L) {
		F = K
		G = ax
		H = L
		I = q
		q = F
		b = G
		ag = H
		c = I
		goto s
	}
	U = K
	V = ax
	W = L
	s = K - 16
	goto r
a:
	return
f:
	if uint32(l2) < 16 {
		f = l0
		k = l1
		d = l2
		goto b
	}
	t = l0
	X = l1
	aD = l2
t:
	m.T0[l5].(func(*base.Module, int32, int32, int32))(m, t, e, l3)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	i = -16
u:
	aE = t + i
	u = 16
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(aE+u))))
	aF = X + i
	aG = l4 + i
	aH = aG + u
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	aI = i + e
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(aI+u))))
	cb = b9 ^ ca
	*(*uint8)(unsafe.Add(a, uint32(aF+u))) = uint8(cb)
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(b8)
	v = 17
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(aE+v))))
	aJ = aG + v
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(aI+v))))
	cf = cd ^ ce
	*(*uint8)(unsafe.Add(a, uint32(aF+v))) = uint8(cf)
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(cc)
	aK = i + 2
	if aK != 0 {
		i = aK
		goto u
	}
	Y = 16
	aL = X + Y
	aM = t + Y
	Z = aD - Y
	if 15 < uint32(Z) {
		t = aM
		X = aL
		aD = Z
		goto t
	}
	w = aM
	x = aL
	o = Z
	goto d
j:
	A = aX + 16
	goto l
h:
	p = 0
	aY = 17 - d
	goto k
m:
	a1 = a0
	B = d
v:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(f+B))))
	*(*uint8)(unsafe.Add(a, uint32(l4+B))) = uint8(cG)
	a2 = 1
	a3 = B + a2
	a4 = a1 - a2
	if a4 != 0 {
		a1 = a4
		B = a3
		goto v
	}
	C = a3
	goto n
}
func Fn17782(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var W, X, aG, aH, aI, aJ, k, Y, aK, aL, aM, aN, l, b, e, Z int64
	var n, aa, aO, aP, aQ, aR, o, f, ab, ac, p, aS, aT, aU, aV, q int64
	var aW, aX, aY, aZ, r, g, s, c, h, ad, t, i, ae, u, a0, a1 int64
	var a2, a3, af, v, a4, ag, w, a5, ah, x, ai, y, aj, z, a6, a7 int64
	var a8, ak, A, a9, al, B, ba, am, C, an, D, ao, E, bb, bc, bd int64
	var ap, F, be, aq, G, bf, ar, H, as, I, at, J, bg, bh, bi, au int64
	var K, bj, av, L, bk, aw, N, ax, O, ay, P int64
	var d, Q, j, az, R, S, T, U, aA, aB, aC, V, aD, aE, aF int32
	W = *(*int64)(unsafe.Add(a, uint32(l1)+192))
	X = *(*int64)(unsafe.Add(a, uint32(l1)+144))
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+184))
	aH = *(*int64)(unsafe.Add(a, uint32(l1)+104))
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	k = X ^ (aG ^ (aH ^ (aI ^ aJ)))
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+160))
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+120))
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+80))
	l = Y ^ (aK ^ (aL ^ (aM ^ aN)))
	b = 32
	d = 1
	e = k ^ (l<<(uint(b)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(l)>>(uint(b)%64))), d)))
	Z = W ^ e
	Q = 7
	n = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Z)>>(uint(b)%64))), Q))<<(uint(b)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Z), Q))
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+176))
	aP = *(*int64)(unsafe.Add(a, uint32(l1)+136))
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	aR = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	o = aa ^ (aO ^ (aP ^ (aQ ^ aR)))
	f = o<<(uint(b)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(o)>>(uint(b)%64))), d)) ^ l
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	ac = f ^ ab
	j = 22
	p = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(ac)>>(uint(b)%64))), j))<<(uint(b)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(ac), j))
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+152))
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+112))
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	q = aS ^ (aT ^ (aU ^ aV)) ^ W
	aW = *(*int64)(unsafe.Add(a, uint32(l1)+168))
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+128))
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	r = aW ^ (aX ^ (aY ^ aZ)) ^ ab
	g = q ^ (r<<(uint(b)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(r)>>(uint(b)%64))), d)))
	s = g ^ Y
	c = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = n ^ p&(s^c)
	h = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(k)>>(uint(b)%64))), d)) | k<<(uint(b)%64) ^ r
	ad = aa ^ h
	az = 21
	t = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(ad), az))<<(uint(b)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(ad)>>(uint(b)%64))), j))
	i = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(q)>>(uint(b)%64))), d)) | q<<(uint(b)%64) ^ o
	ae = X ^ i
	R = 10
	u = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(ae), R))<<(uint(b)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(ae)>>(uint(b)%64))), int32(11)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = t ^ n&(u^c)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u&(t^c) ^ p
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = u ^ s&(n^c)
	S = 3
	a0 = *(*int64)(unsafe.Add(a, uint32(l2<<(uint(S)%32))+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a0 ^ t&(p^c) ^ s
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)+80))
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)+128))
	af = a3 ^ f
	v = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(af), j))<<(uint(b)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(af)>>(uint(b)%64))), int32(23)))
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	ag = a4 ^ i
	T = 14
	w = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(ag)>>(uint(b)%64))), T))<<(uint(b)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(ag), T))
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)+176))
	ah = a5 ^ h
	U = 31
	x = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(ah), int32(30)))<<(uint(b)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(ah)>>(uint(b)%64))), U))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = v ^ w&(x^c)
	ai = a2 ^ g
	y = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(ai), d))<<(uint(b)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(ai)>>(uint(b)%64))), int32(2)))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = y ^ x&(v^c)
	aj = a1 ^ e
	z = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(aj)>>(uint(b)%64))), R))<<(uint(b)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(aj), R))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = v&(y^c) ^ z
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = x ^ z&(w^c)
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = y&(z^c) ^ w
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)+152))
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)+104))
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+160))
	ak = a8 ^ g
	aA = 9
	A = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(ak)>>(uint(b)%64))), aA))<<(uint(b)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(ak), aA))
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	al = a9 ^ h
	B = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(al)>>(uint(b)%64))), S))<<(uint(b)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(al), S))
	ba = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	am = ba ^ f
	C = am<<(uint(b)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(am)>>(uint(b)%64))), d))
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = A ^ B&(C^c)
	an = a6 ^ e
	aB = 4
	D = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(an)>>(uint(b)%64))), aB))<<(uint(b)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(an), aB))
	ao = a7 ^ i
	aC = 13
	E = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(ao), int32(12)))<<(uint(b)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(ao)>>(uint(b)%64))), aC))
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = D&(E^c) ^ B
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = C&(A^c) ^ D
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = A&(D^c) ^ E
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = E&(B^c) ^ C
	bb = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	bc = *(*int64)(unsafe.Add(a, uint32(l1)+136))
	bd = *(*int64)(unsafe.Add(a, uint32(l1)+184))
	ap = bd ^ i
	V = 28
	F = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(ap)>>(uint(b)%64))), V))<<(uint(b)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(ap), V))
	be = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	aq = be ^ g
	aD = 18
	G = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(aq)>>(uint(b)%64))), aD))<<(uint(b)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(aq), aD))
	bf = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	ar = bf ^ e
	H = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(ar), aC))<<(uint(b)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(ar)>>(uint(b)%64))), T))
	*(*int64)(unsafe.Add(a, uint32(l0)+152)) = F ^ G&(H^c)
	as = bb ^ f
	aE = 5
	I = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(as)>>(uint(b)%64))), aE))<<(uint(b)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(as), aE))
	at = bc ^ h
	J = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(at), Q))<<(uint(b)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(at)>>(uint(b)%64))), int32(8)))
	*(*int64)(unsafe.Add(a, uint32(l0)+136)) = I ^ F&(J^c)
	*(*int64)(unsafe.Add(a, uint32(l0)+144)) = H&(F^c) ^ J
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = J&(I^c) ^ G
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = I&(G^c) ^ H
	bg = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	bh = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	bi = *(*int64)(unsafe.Add(a, uint32(l1)+112))
	au = bi ^ e
	aF = 20
	K = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(au), int32(19)))<<(uint(b)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(au)>>(uint(b)%64))), aF))
	bj = *(*int64)(unsafe.Add(a, uint32(l1)+168))
	av = bj ^ f
	L = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(av)>>(uint(b)%64))), d))<<(uint(b)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(av), d))
	bk = *(*int64)(unsafe.Add(a, uint32(l1)+120))
	aw = bk ^ g
	N = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(aw), aF))<<(uint(b)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(aw)>>(uint(b)%64))), az))
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = K ^ L&(N^c)
	ax = bh ^ i
	O = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(ax), int32(27)))<<(uint(b)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(ax)>>(uint(b)%64))), V))
	*(*int64)(unsafe.Add(a, uint32(l0)+168)) = O ^ N&(K^c)
	ay = bg ^ h
	P = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(ay)>>(uint(b)%64))), U))<<(uint(b)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(ay), U))
	*(*int64)(unsafe.Add(a, uint32(l0)+160)) = K&(O^c) ^ P
	*(*int64)(unsafe.Add(a, uint32(l0)+192)) = L ^ O&(P^c)
	*(*int64)(unsafe.Add(a, uint32(l0)+184)) = P&(L^c) ^ N
	return
}
func Fn18581(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, aR, g, aS, aT, j, aU, aV, D, aW, w, aX, aY, E, aZ, p int32
	var a0, a1, F, a2, i, k, a3, G, a4, a5, H, a6, d, a7, I, a8 int32
	var a9, ba, bb, bc, bd, J, be, bf, bg, bh, x, K, bi, h, bj, bk int32
	var L, bl, bm, bn, N, bo, O, y, q, z, P, bp, Q, R, n, bq int32
	var S, br, bs, T, U, bt, bu, V, W, bv, bw, X, Y, Z, aa, r int32
	var ab, bx, A, ac, by, bz, s, o, ad, bA, bB, bC, bD, bE, ae, bF int32
	var af, t, ag, bG, bH, ah, bI, bJ, bK, bL, bM, bN, ai, bO, bP, bQ int32
	var bR, aj, B, bS, bT, ak, bU, al, bV, am, an, bW, bX, bY, ao, ap int32
	var bZ, b0, aq, b1, b2, f, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc int32
	var cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, ar, co, as, cp, at int32
	var cq, cr, cs, e, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE int32
	var cF, cG, cH, cI, au, av, aw, ax, ay, az, aA, aB, aC, cJ, cK, cL int32
	var cM, cN, cO, cP, cQ, cR, cS, aD, u, aE, aF, cT, aG, cU, aH, cV int32
	var cW, aI, aJ, aK, v, aL, aM, cX, aN, cY, aO, cZ, c0, aP, aQ, c1 int32
	var c2, C, c3, c, c4, c5, l int32
	b = 0
	aR = m.G0
	g = aR - 80
	m.G0 = g
	aS = Fn18582(m, l0, l3)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		l = b
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if j == 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if w == 0 {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if p == 0 {
		goto l
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == l2 {
		goto e
	}
	if j == 0 {
		goto m
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(j)))
	G = a3
n:
	if l2 != 21 {
		goto f
	}
	if k != 24 {
		goto f
	}
	if G == 44 {
		goto e
	}
f:
	Fn14959(m)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	Fn14960(m, 8984290, 395, 9100196)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	H = 0
	Fn14961(m, 57, 139, H, H)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	l = b
c:
	m.G0 = g + 80
	return l
a:
	return 0
j:
	Fn14959(m)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	Fn14960(m, 8984290, 137, 8777981)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	D = 0
	Fn14961(m, 57, 155, D, D)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	l = b
	goto c
k:
	Fn14959(m)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	Fn14960(m, 8984290, 141, 8777981)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	E = 0
	Fn14961(m, 57, 128, E, E)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	l = b
	goto c
l:
	Fn14959(m)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Fn14960(m, 8984290, 145, 8777981)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	F = 0
	Fn14961(m, 57, 156, F, F)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	l = b
	goto c
e:
	d = Fn15058(m)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if d == 0 {
		l = b
		goto c
	}
	I = 0
	a8 = Fn15070(m, d, j, I, I)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 == 0 {
		c = b
		goto b
	}
	ba = Fn15107(m, d)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba != k {
		goto o
	}
p:
	J = 0
	be = Fn15070(m, d, J, w, J)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be == 0 {
		c = b
		goto b
	}
	bg = Fn15073(m, d)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg == 0 {
		c = b
		goto b
	}
	x = 0
	if d == x {
		h = x
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if K == 0 {
		h = x
		goto g
	}
	bi = *(*int32)(unsafe.Add(a, uint32(K)+4))
	h = bi
g:
	if h == 0 {
		goto q
	}
	if uint32(h) <= uint32(i-1) {
		goto r
	}
	if i != h {
		goto s
	}
	if i == 0 {
		goto d
	}
	base.MemoryCopy(m, g+16, p, i)
d:
	if l2 == 0 {
		goto h
	}
	ac = g + 48
	by = Fn15065(m, d, ac, g+12, g+16, h)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if by == 0 {
		c = b
		goto b
	}
	s = 0
	o = ac
t:
	ad = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bA = Fn15068(m, d, o, g+12)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if bA == 0 {
		c = b
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if bC != 0 {
		goto u
	}
	af = l2 - s
	if uint32(ad) < uint32(af) {
		goto v
	}
	t = af
w:
	if t != 0 {
		goto x
	}
y:
	ag = s + t
	if uint32(l2) <= uint32(ag) {
		goto h
	}
	bG = Fn15056(m, d)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG == 0 {
		c = b
		goto b
	}
	ah = 0
	bI = Fn15070(m, d, j, ah, ah)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if bI == 0 {
		c = b
		goto b
	}
	bK = Fn15107(m, d)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if bK != k {
		goto z
	}
A:
	ai = 0
	bO = Fn15070(m, d, ai, w, ai)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if bO == 0 {
		c = b
		goto b
	}
	bQ = Fn15073(m, d)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if bQ == 0 {
		c = b
		goto b
	}
	aj = g + 16
	if o == aj {
		goto B
	}
	B = aj
C:
	bS = Fn15065(m, d, B, g+12, o, h)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if bS != 0 {
		s = ag
		o = B
		goto t
	}
	c = b
b:
	Fn15059(m, d)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	Fn15844(m, g+16, 64)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	l = c
	goto c
m:
	G = 0
	goto n
o:
	bc = Fn15072(m, d, k)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc <= 0 {
		c = b
		goto b
	}
	goto p
q:
	Fn14959(m)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	Fn14960(m, 8984290, 414, 9100196)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	L = 0
	Fn14961(m, 57, 155, L, L)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	c = b
	goto b
r:
	Fn14959(m)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	Fn14960(m, 8984290, 420, 9100196)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	N = 0
	Fn14961(m, 57, 157, N, N)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	c = b
	goto b
s:
	y = h
	z = i
	O = y
	q = z
D:
	P = base.I32_rem_u_s(O, q)
	if P != 0 {
		y = q
		z = P
		O = y
		q = z
		goto D
	}
	if h != 0 {
		goto E
	}
F:
	bp = base.I32_div_u_s(i*h, q)
	Q = bp - 1
	if Q < 0 {
		goto d
	}
	R = 0
	n = Q
G:
	bq = base.I32_rem_u_s(n, h)
	S = g + 16 + bq
	br = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	bs = base.I32_div_u_s(n, i)
	T = bs * 13
	U = n - int32(uint32(T)>>3)
	bt = base.I32_rem_u_s(U, i)
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(p+bt))))
	V = T & 7
	W = 1
	bv = base.I32_rem_u_s(U-W, i)
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(p+bv))))
	X = 8
	Y = R + br + (int32(uint32(bu)>>(uint(V)%32)) | bw<<(uint(X-V)%32)&254)
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(Y)
	Z = int32(uint32(Y) >> (uint(X) % 32))
	if n != 0 {
		R = Z
		n = n - W
		goto G
	}
	aa = h - 1
	if aa < 0 {
		goto d
	}
	if Z == 0 {
		goto d
	}
	r = aa
H:
	ab = g + 16 + r
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	A = bx + 1
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(A)
	if r == 0 {
		goto d
	}
	if A&255 != A {
		r = r - 1
		goto H
	}
	goto d
E:
	base.MemoryFill(m, g+16, int32(0), h)
	goto F
h:
	ak = 1
	if j == 0 {
		goto I
	}
	bU = *(*int32)(unsafe.Add(a, uint32(j)))
	al = bU
J:
	if l2 != k {
		c = ak
		goto b
	}
	if al != 44 {
		c = ak
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+17))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+14))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = am
	*(*int32)(unsafe.Add(a, uint32(l1)+19)) = bV
	an = 1
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+21)))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+20)))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+19)))
	ao = 4
	ap = 16
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+18)))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+17)))
	aq = 2
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+22)))
	b2 = bW<<6&64 | (bX<<5&32 | (bY<<(uint(ao)%32)&ap | (bZ<<3&8 | (b0<<(uint(aq)%32)&ao | am<<(uint(an)%32)&aq)))) | b1<<7
	*(*uint8)(unsafe.Add(a, uint32(l1)+23)) = uint8(b2)
	f = l1 + ap
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+uint32(_consts[136]))))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(b4)
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+uint32(_consts[136]))))
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(b6)
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b7)+uint32(_consts[136]))))
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(b8)
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+uint32(_consts[136]))))
	*(*uint8)(unsafe.Add(a, uint32(f)+3)) = uint8(ca)
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+uint32(_consts[136]))))
	*(*uint8)(unsafe.Add(a, uint32(f)+4)) = uint8(cc)
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(cd)+uint32(_consts[136]))))
	*(*uint8)(unsafe.Add(a, uint32(f)+5)) = uint8(ce)
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(cf)+uint32(_consts[136]))))
	*(*uint8)(unsafe.Add(a, uint32(f)+6)) = uint8(cg)
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(f)+7)))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(ch)+uint32(_consts[136]))))
	*(*uint8)(unsafe.Add(a, uint32(f)+7)) = uint8(ci)
	cj = *(*int32)(unsafe.Add(a, uint32(l1)+10))
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+7))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ck
	*(*int32)(unsafe.Add(a, uint32(l1)+11)) = cj
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	ar = 4
	co = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	as = 8
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	at = 2
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	cs = cl<<6&64 | (cm<<5&32 | (cn<<(uint(ar)%32)&16 | (co<<3&as | (cp<<(uint(at)%32)&ar | cq<<1&at)))) | cr<<7
	*(*uint8)(unsafe.Add(a, uint32(l1)+15)) = uint8(cs)
	e = l1 + as
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+uint32(_consts[136]))))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(cu)
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(cv)+uint32(_consts[136]))))
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(cw)
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(cx)+uint32(_consts[136]))))
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(cy)
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(cz)+uint32(_consts[136]))))
	*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(cA)
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(cB)+uint32(_consts[136]))))
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(cC)
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(cD)+uint32(_consts[136]))))
	*(*uint8)(unsafe.Add(a, uint32(e)+5)) = uint8(cE)
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(cF)+uint32(_consts[136]))))
	*(*uint8)(unsafe.Add(a, uint32(e)+6)) = uint8(cG)
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(cH)+uint32(_consts[136]))))
	*(*uint8)(unsafe.Add(a, uint32(e)+7)) = uint8(cI)
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	ax = 4
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	aA = 2
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	cJ = au<<6&64 | (av<<5&32 | (aw<<(uint(ax)%32)&16 | (ay<<3&8 | (az<<(uint(aA)%32)&ax | aB<<1&aA)))) | aC<<7
	*(*uint8)(unsafe.Add(a, uint32(l1)+7)) = uint8(cJ)
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[136]))))
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(cK)
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(az)+uint32(_consts[136]))))
	*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(cL)
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+uint32(_consts[136]))))
	*(*uint8)(unsafe.Add(a, uint32(l1)+2)) = uint8(cM)
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+uint32(_consts[136]))))
	*(*uint8)(unsafe.Add(a, uint32(l1)+3)) = uint8(cN)
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[136]))))
	*(*uint8)(unsafe.Add(a, uint32(l1)+4)) = uint8(cO)
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(au)+uint32(_consts[136]))))
	*(*uint8)(unsafe.Add(a, uint32(l1)+5)) = uint8(cP)
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+uint32(_consts[136]))))
	*(*uint8)(unsafe.Add(a, uint32(l1)+6)) = uint8(cQ)
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(cR)+uint32(_consts[136]))))
	*(*uint8)(unsafe.Add(a, uint32(l1)+7)) = uint8(cS)
	aD = 0
	u = aD
	aE = aD
K:
	aF = l1 + u
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	aG = e + u
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	aH = 1
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(aF+aH))))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(aG+aH))))
	aI = aE | (cT ^ cU) | (cV ^ cW)
	aJ = u + 2
	if 8 != aJ {
		u = aJ
		aE = aI
		goto K
	}
	if aI != 0 {
		goto L
	}
i:
	Fn14959(m)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	Fn14960(m, 8984290, 475, 9100196)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	C = 0
	Fn14961(m, 57, 121, C, C)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	c = C
	goto b
u:
	Fn14959(m)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	Fn14960(m, 8984290, 441, 9100196)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	ae = 0
	Fn14961(m, 57, 107, ae, ae)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	c = b
	goto b
v:
	t = ad
	goto w
x:
	base.MemoryCopy(m, l1+s, o, t)
	goto y
z:
	bM = Fn15072(m, d, k)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if bM <= 0 {
		c = b
		goto b
	}
	goto A
B:
	B = o + 32
	goto C
I:
	al = 0
	goto J
L:
	aK = 0
	v = aK
	aL = aK
M:
	aM = e + v
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	aN = f + v
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	aO = 1
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(aM+aO))))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(aN+aO))))
	aP = aL | (cX ^ cY) | (cZ ^ c0)
	aQ = v + 2
	if 8 != aQ {
		v = aQ
		aL = aP
		goto M
	}
	if aP != 0 {
		c = an
		goto b
	}
	goto i
	goto i
}
func Fn20371(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, aN, l, aO, aP, aQ, p, aR, aS, t, Q, R, aT, aU, aV, aW int32
	var aX, n, q, B, aY, aZ, S, a0, a1, a2, a3, w, o, T, a4, a5 int32
	var H, U, I, V, a6, J, b, e, W, a7, a8, C, X, Y, a9, ba int32
	var bb, bc, bd, be, Z, aa, ab, bf, bg, bh, bi, x, K, D, bj, ac int32
	var ad, ae, af, bk, bl, bm, bn, bo, L, bp, bq, br, bs, bt, bu, bv int32
	var bw, bx, by, bz, bA, bB, bC, bD, bE, ag, y, ah, ai, bF, bG, bH int32
	var bI, h, bJ, bK, N, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV int32
	var bW, bX, bY, bZ, b0, aj, b1, b2, ak, al, E, b3, b4, b5, b6, b7 int32
	var b8, b9, ca, cb, cc, cd, am, an, ce, cf, O, F, z, cg, ch, G int32
	var ci, cj, ck, c, ao, i, r, ap, A, f, aq, ar, as, at, cl, au int32
	var av, cm, cn, aw, ax, co, cp, cq, cr, ay, az, cs, aA, ct, aB, cu int32
	var aC, cv, aD, cw, cx, cy, cz, u, v, cA, aE, aF, j, aG, cB, cC int32
	var aH, cD, cE, cF, cG, aI, cH, cI, cJ, cK, k, cL, cM, d int32
	var s, cN, aJ, aK, cO, cP, aL, cQ, aM, P int64
	_, _, _, _ = bt, bv, bP, bR
	g = 0
	aN = m.G0
	l = aN - 32
	m.G0 = l
	Fn20370(m, l0)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if l1 == 0 {
		d = g
		goto c
	}
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+192)) = s
	*(*int64)(unsafe.Add(a, uint32(l0)+184)) = s
	*(*int64)(unsafe.Add(a, uint32(l0)+216)) = s
	*(*int64)(unsafe.Add(a, uint32(l0)+208)) = s
	*(*int64)(unsafe.Add(a, uint32(l0)+200)) = s
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = s
	*(*int64)(unsafe.Add(a, uint32(l0)+168)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = 1
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l4)))
	p = l0 + 168
	aR = Fn20372(m, aQ, p)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR != 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(l4)))
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(t)+16)))
	R = 514
	if Q&R != R {
		goto l
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(t)+18)))
	if aT != 1 {
		goto l
	}
	aU = *(*int32)(unsafe.Add(a, uint32(t)+8))
	n = t
	q = aU
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = q
	B = int32(*(*uint16)(unsafe.Add(a, uint32(n)+16)))
	if B&2 == 0 {
		goto n
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(n)+18)))
	if aY != 1 {
		goto n
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	w = aZ
	o = q
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = w
	if o == 0 {
		goto q
	}
	T = Fn20373(m, p, 0)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+203)))
	if a5 != 0 {
		goto j
	}
	if T <= 0 {
		goto j
	}
	H = T - 1
r:
	U = 1
	I = H + U
	V = int32(*(*uint8)(unsafe.Add(a, uint32(H+o+U))))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[137]))))
	if a6 != 0 {
		H = I
		goto r
	}
	if V == 0 {
		goto i
	}
	J = o + I
	b = 0
d:
	e = J + b
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch W - 9 {
	case 0, 1, 2, 3, 4, 23:
		goto s
	case 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37:
		goto b
	case 38:
		goto t
	default:
	}
	switch W - 194 {
	case 0:
		goto u
	default:
	case 31:
		goto v
	case 32:
		goto w
	case 33:
		goto x
	case 45:
		goto y
	}
b:
	af = b + I
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(af+o))))
	if bk != 0 {
		goto j
	}
	bl = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+205)) = uint8(bl)
	if 0 < af {
		goto i
	}
j:
	Fn20375(m, p)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+203)))
	if bn != 0 {
		d = 7
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	if L != 0 {
		goto z
	}
A:
	bz = Fn19881(m, 9068794, 0)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bB)+8)) = bz
	Fn20370(m, l0)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	if bE != 0 {
		goto B
	}
	ag = 7
C:
	d = ag
c:
	m.G0 = l + 32
	return d
a:
	return 0
i:
	if l1 == 3 {
		goto D
	}
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	cP = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	aL = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	if uint64(cP) <= uint64(aL+1) {
		goto E
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ck = 36
	*(*uint8)(unsafe.Add(a, uint32(cj+base.I32_wrap_i64(aL)))) = uint8(ck)
	cQ = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = cQ + 1
	c = G
g:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ao
	i = l + 28
	r = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if uint32(r) <= uint32(c) {
		goto F
	}
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	f = A + c
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	ar = int32(uint32(aq) >> 4)
	if uint32(aq) <= 191 {
		u = ar
		v = 1
		goto h
	}
	switch ar - 12 {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto I
	default:
	}
	ay = c + 8
	if uint32(r) <= uint32(ay) {
		goto J
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	if cs != 0 {
		goto K
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	if ct != 0 {
		goto L
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	if cu != 0 {
		goto M
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(f+4))))
	if cv != 0 {
		goto N
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(ay+A))))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(f+6))))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(f+5))))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(f+7))))
	u = cw | (cx<<16 | cy<<24 | cz<<8)
	v = 9
h:
	aM = base.I64_extend_i32_u(v) + (base.I64_extend_i32_u(u) + base.I64_extend_i32_u(c))
	if uint64(base.I64_extend_i32_u(r)) < uint64(aM) {
		goto O
	}
P:
	aE = u
	aF = v
Q:
	*(*int32)(unsafe.Add(a, uint32(i))) = aE
	j = aF
e:
	aG = j + c
	cB = *(*int32)(unsafe.Add(a, uint32(l)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aG + cB
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	aH = cC + c
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if uint32(cD&15) < 11 {
		d = g
		goto c
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if cE != 0 {
		d = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aG
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	cG = cF & 15
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(cG)
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if aI != 0 {
		goto R
	}
	cJ = Fn19863(m, 24)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	k = cJ
S:
	if k == 0 {
		goto T
	}
	P = 0
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(k))) = P
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = P
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = c
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(k))) = cM
	d = g
	goto c
l:
	if Q&1 != 0 {
		n = t
		q = g
		goto m
	}
	aV = Fn19870(m, t, 1)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l4)))
	n = aX
	q = aV
	goto m
n:
	if B&16 != 0 {
		goto U
	}
	if B&1 != 0 {
		w = 0
		o = q
		goto f
	}
	a1 = Fn19987(m, n, 1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	w = a1
	o = a3
	goto f
U:
	S = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if B&1024 == 0 {
		w = S
		o = q
		goto f
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(n)))
	w = a0 + S
	o = q
	goto f
q:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	d = g
	goto c
V:
	x = b + 2
W:
	K = J + x
	D = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if D != 226 {
		goto X
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(K+1))))
	if bj != 128 {
		goto k
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(K+2))))
	if ac&254 == 168 {
		goto Y
	}
k:
	x = x + 1
	goto W
u:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	if bi != 160 {
		goto b
	}
	b = b + 2
	goto d
v:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	if bg != 154 {
		goto b
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	if bh != 128 {
		goto b
	}
	b = b + 3
	goto d
w:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	switch be - 128 {
	case 0:
		goto Z
	case 1:
		goto aa
	default:
		goto b
	}
x:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	if bc != 128 {
		goto b
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	if bd != 128 {
		goto b
	}
	b = b + 3
	goto d
y:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	if ba != 187 {
		goto b
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	if bb != 191 {
		goto b
	}
	b = b + 3
	goto d
t:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	switch a7 - 42 {
	case 0:
		goto ab
	default:
		goto b
	case 5:
		goto V
	}
s:
	b = b + 1
	goto d
ab:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	if a8 == 0 {
		goto b
	}
	C = b + 4
ac:
	X = J + C
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X-1))))
	if Y != 47 {
		goto ad
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(X-2))))
	if a9 == 42 {
		b = C
		goto d
	}
ae:
	C = C + 1
	goto ac
ad:
	if Y == 0 {
		goto b
	}
	goto ae
aa:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	if bf != 159 {
		goto b
	}
	b = b + 3
	goto d
Z:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	if 0 <= base.I32_extend8_s(Z) {
		goto b
	}
	aa = Z & 255
	if 139 <= uint32(aa) {
		goto af
	}
ag:
	b = b + 3
	goto d
af:
	ab = aa - 168
	if 7 < uint32(ab) {
		goto b
	}
	if int32(1)<<(uint(ab)%32)&131 == 0 {
		goto b
	}
	goto ag
o:
	b = ad + base.B2i32(ae != 0)
	goto d
Y:
	ad = x + 2
	ae = ac
	goto o
X:
	if 13 < uint32(D) {
		goto k
	}
	if int32(1)<<(uint(D)%32)&9217 == 0 {
		goto k
	}
	ad = x
	ae = D
	goto o
z:
	bp = *(*int32)(unsafe.Add(a, _consts[138]))
	if bp != 0 {
		goto ah
	}
ai:
	bx = *(*int32)(unsafe.Add(a, _consts[139]))
	m.T0[bx].(func(*base.Module, int32))(m, L)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto A
ah:
	bq = *(*int32)(unsafe.Add(a, _consts[140]))
	br = m.T0[bq].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = 25702016
	bu = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, _consts[141])) = bu - br
	bv = 25702052
	bw = *(*int32)(unsafe.Add(a, _consts[142]))
	*(*int32)(unsafe.Add(a, _consts[142])) = bw - 1
	goto ai
B:
	ag = 1
	goto C
D:
	y = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if y == 0 {
		d = g
		goto c
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(y)+16)))
	ai = 514
	if ah&ai != ai {
		goto p
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(y)+18)))
	if bF != 1 {
		goto p
	}
	bG = *(*int32)(unsafe.Add(a, uint32(y)+8))
	h = bG
aj:
	if h == 0 {
		d = g
		goto c
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if bJ != 36 {
		goto ak
	}
	b1 = Fn27955(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b1 & 1073741823
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if b2 == 0 {
		goto al
	}
	al = 0
	E = Fn20376(m, p, al, h+1, al)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if 4294967291 <= uint32(E) {
		goto am
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	if an != 0 {
		goto an
	}
	cf = 11
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(cf)
	O = E
ao:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = O
	F = O
ap:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if z == 0 {
		c = F
		goto g
	}
	cN = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	aJ = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	aK = base.I64_extend_i32_u(z)
	if uint64(cN) <= uint64(aJ+aK) {
		goto aq
	}
	if z != 0 {
		goto ar
	}
as:
	cO = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = cO + aK
	c = F
	goto g
p:
	if ah&1 != 0 {
		d = g
		goto c
	}
	bH = Fn19870(m, y, 1)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	h = bH
	goto aj
ak:
	bK = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	if N != 0 {
		goto at
	}
au:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = h
	bV = Fn19881(m, 9062918, l+16)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bX)+8)) = bV
	Fn20370(m, l0)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	if b0 != 0 {
		goto av
	}
	aj = 7
aw:
	d = aj
	goto c
at:
	bL = *(*int32)(unsafe.Add(a, _consts[138]))
	if bL != 0 {
		goto ax
	}
ay:
	bT = *(*int32)(unsafe.Add(a, _consts[139]))
	m.T0[bT].(func(*base.Module, int32))(m, N)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto au
ax:
	bM = *(*int32)(unsafe.Add(a, _consts[140]))
	bN = m.T0[bM].(func(*base.Module, int32) int32)(m, N)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = 25702016
	bQ = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, _consts[141])) = bQ - bN
	bR = 25702052
	bS = *(*int32)(unsafe.Add(a, _consts[142]))
	*(*int32)(unsafe.Add(a, _consts[142])) = bS - 1
	goto ay
av:
	aj = 1
	goto aw
al:
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(ak)
	O = ak
	goto ao
am:
	if E == -2 {
		goto az
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	Fn19864(m, b6)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = h
	b8 = Fn19881(m, 9062918, l)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ca)+8)) = b8
	Fn20370(m, l0)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l0)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+8))
	if cd != 0 {
		goto aA
	}
	am = 7
aB:
	d = am
	goto c
az:
	b4 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(b4)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	d = g
	goto c
aA:
	am = 1
	goto aB
an:
	ce = 12
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(ce)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = an
	F = E
	goto ap
aq:
	Fn20377(m, l0+40, h, z)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	c = F
	goto g
ar:
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	base.MemoryCopy(m, ch+base.I32_wrap_i64(aJ), h, z)
	goto as
E:
	Fn20377(m, l0+40, 9272390, 1)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	c = G
	goto g
F:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = ap
	j = ap
	goto e
I:
	aw = c + 4
	if uint32(r) <= uint32(aw) {
		goto aC
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(aw+A))))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	u = co | (cp<<16 | cq<<24 | cr<<8)
	v = 5
	goto h
H:
	au = c + 2
	if uint32(r) <= uint32(au) {
		goto aD
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(au+A))))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	u = cm | cn<<8
	v = 3
	goto h
G:
	as = c + 1
	if !(uint32(r) <= uint32(as)) {
		cl = int32(*(*uint8)(unsafe.Add(a, uint32(as+A))))
		u = cl
		v = 2
		goto h
	}
	at = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = at
	j = at
	goto e
aD:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = av
	j = av
	goto e
aC:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	j = ax
	goto e
J:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = az
	j = az
	goto e
K:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = aA
	j = aA
	goto e
L:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = aB
	j = aB
	goto e
M:
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = aC
	j = aC
	goto e
N:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = aD
	j = aD
	goto e
O:
	cA = *(*int32)(unsafe.Add(a, uint32(p)+40))
	if uint64(base.I64_extend_i32_u(r-cA)) < uint64(aM) {
		aE = ao
		aF = 0
		goto Q
	}
	goto P
R:
	cH = Fn19876(m, aI, 24)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	k = cH
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	d = 7
	goto c
}
func Fn20719(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, h, A, Y, Z, aa, ab, ac, ad, ae, b, c, af, ag, ah, ai int32
	var B, t, aj, C, ak, al, am, o, D, E, u, an, F, ao, ap, aq int32
	var p, G, H, v, ar, as, at, au, i, I, J, av, aw, ax, K, ay int32
	var az, L, aA, j, q, w, aB, aC, aD, aE, k, N, d, f, aF, aG int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, O, a0, P, Q, x, a1, a2, a3, a4, l, R, S, y int32
	var a5, T, a6, a7, a8, r, U, V, z, a9, ba, bb, bc, n, e, g int32
	var bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs int32
	var bt, bu, bv, bw, bx, W, by, X int32
	_, _, _, _, _, _, _, _, _, _, _ = ak, ao, as, aC, aS, aU, a2, a6, ba, bq, bs
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if A == 0 {
		goto f
	}
	b = A
g:
	if s != 0 {
		goto h
	}
i:
	return
f:
	Y = *(*int32)(unsafe.Add(a, uint32(h)+120))
	if Y != 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+80)))
	if aa&8 != 0 {
		goto e
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(h)+27)))
	ac = ab | 128
	*(*uint16)(unsafe.Add(a, uint32(h)+27)) = uint16(ac)
e:
	ad = Fn20048(m, h)
	a = m.M
	ae = m.ExcPending
	if ae == 0 {
		b = ad
		goto g
	}
a:
	return
h:
	c = s
j:
	af = *(*int32)(unsafe.Add(a, uint32(s)+88))
	if af != 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+5)))
	if ah&16 == 0 {
		goto d
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if ai == 91 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+56))
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aj <= t {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = t + 1
	am = *(*int32)(unsafe.Add(a, uint32(b)+104))
	o = am + t*20
	D = 0
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(o))) = 77
l:
	E = *(*int32)(unsafe.Add(a, uint32(c)+60))
	u = *(*int32)(unsafe.Add(a, uint32(b)+108))
	an = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if an <= u {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u + 1
	aq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	p = aq + u*20
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(p))) = 32
n:
	G = *(*int32)(unsafe.Add(a, uint32(c)+56))
	H = *(*int32)(unsafe.Add(a, uint32(c)+60))
	v = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ar <= v {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+104))
	i = au + v*20
	I = 0
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(i))) = 96
p:
	J = *(*int32)(unsafe.Add(a, uint32(b)+108))
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av)+87)))
	if aw != 0 {
		goto q
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+104))
	K = ax + J*20 - 40
r:
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = J
b:
	X = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if X != 0 {
		c = X
		goto j
	}
	goto i
d:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if ay != 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+72))
	L = *(*int32)(unsafe.Add(a, uint32(az)+20))
	if L != 0 {
		goto s
	}
	j = 0
t:
	q = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if l1 != 0 {
		goto u
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+56))
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a9 <= z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = z + 1
	bc = *(*int32)(unsafe.Add(a, uint32(b)+104))
	n = bc + z*20
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(n))) = 166
w:
	e = *(*int32)(unsafe.Add(a, uint32(c)+44))
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if bd != 0 {
		goto x
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+108))
	W = bw + bx*20
	*(*int32)(unsafe.Add(a, uint32(W-4))) = e
	by = 248
	*(*uint8)(unsafe.Add(a, uint32(W-19))) = uint8(by)
	goto b
k:
	C = 0
	ak = Fn20060(m, b, 77, C, B, C)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto l
m:
	F = 0
	ao = Fn20060(m, b, 32, E, F, F)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto n
o:
	as = Fn20060(m, b, 96, H, 0, G)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto p
q:
	K = 25702520
	goto r
s:
	aA = *(*int32)(unsafe.Add(a, uint32(L)))
	j = aA
	goto t
u:
	w = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aB <= w {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w + 1
	aE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	k = aE + w*20
	N = 0
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(k))) = 167
z:
	d = *(*int32)(unsafe.Add(a, uint32(c)+44))
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aF != 0 {
		goto A
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	O = aY + aZ*20
	*(*int32)(unsafe.Add(a, uint32(O-4))) = d
	a0 = 248
	*(*uint8)(unsafe.Add(a, uint32(O-19))) = uint8(a0)
c:
	P = *(*int32)(unsafe.Add(a, uint32(c)+56))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+52))
	x = *(*int32)(unsafe.Add(a, uint32(b)+108))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a1 <= x {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x + 1
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	l = a4 + x*20
	R = 0
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(l))) = 82
C:
	S = *(*int32)(unsafe.Add(a, uint32(c)+52))
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a5 <= y {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y + 1
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	r = a8 + y*20
	U = 0
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(r))) = 77
	goto b
y:
	aC = Fn20060(m, b, 167, q, j, 0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto z
A:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aG&16 == 0 {
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f)+356))
	if uint32(aH) <= uint32(d) {
		goto E
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f)+348))
	if uint32(aI) <= uint32(d) {
		goto F
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f)+352))
	if !(uint32(d) < uint32(aK)) {
		aL = *(*int32)(unsafe.Add(a, uint32(f)+336))
		*(*int32)(unsafe.Add(a, uint32(d))) = aL
		*(*int32)(unsafe.Add(a, uint32(f)+336)) = d
		goto c
	}
E:
	aM = *(*int32)(unsafe.Add(a, uint32(f)+528))
	if aM != 0 {
		goto G
	}
	aO = *(*int32)(unsafe.Add(a, _consts[138]))
	if aO != 0 {
		goto H
	}
I:
	aW = *(*int32)(unsafe.Add(a, _consts[139]))
	m.T0[aW].(func(*base.Module, int32))(m, d)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto c
F:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+344))
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	*(*int32)(unsafe.Add(a, uint32(f)+344)) = d
	goto c
G:
	Fn19856(m, f, d)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto c
H:
	aP = *(*int32)(unsafe.Add(a, _consts[140]))
	aQ = m.T0[aP].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = 25702016
	aT = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, _consts[141])) = aT - aQ
	aU = 25702052
	aV = *(*int32)(unsafe.Add(a, _consts[142]))
	*(*int32)(unsafe.Add(a, _consts[142])) = aV - 1
	goto I
B:
	a2 = Fn20060(m, b, 82, Q, P, 0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto C
D:
	T = 0
	a6 = Fn20060(m, b, 77, T, S, T)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto b
v:
	ba = Fn20060(m, b, 166, q, j, V)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto w
x:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if be&16 == 0 {
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(g)+356))
	if uint32(bf) <= uint32(e) {
		goto J
	}
	bg = *(*int32)(unsafe.Add(a, uint32(g)+348))
	if uint32(bg) <= uint32(e) {
		goto K
	}
	bi = *(*int32)(unsafe.Add(a, uint32(g)+352))
	if !(uint32(e) < uint32(bi)) {
		bj = *(*int32)(unsafe.Add(a, uint32(g)+336))
		*(*int32)(unsafe.Add(a, uint32(e))) = bj
		*(*int32)(unsafe.Add(a, uint32(g)+336)) = e
		goto b
	}
J:
	bk = *(*int32)(unsafe.Add(a, uint32(g)+528))
	if bk != 0 {
		goto L
	}
	bm = *(*int32)(unsafe.Add(a, _consts[138]))
	if bm != 0 {
		goto M
	}
N:
	bu = *(*int32)(unsafe.Add(a, _consts[139]))
	m.T0[bu].(func(*base.Module, int32))(m, e)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto b
K:
	bh = *(*int32)(unsafe.Add(a, uint32(g)+344))
	*(*int32)(unsafe.Add(a, uint32(e))) = bh
	*(*int32)(unsafe.Add(a, uint32(g)+344)) = e
	goto b
L:
	Fn19856(m, g, e)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto b
M:
	bn = *(*int32)(unsafe.Add(a, _consts[140]))
	bo = m.T0[bn].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = 25702016
	br = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, _consts[141])) = br - bo
	bs = 25702052
	bt = *(*int32)(unsafe.Add(a, _consts[142]))
	*(*int32)(unsafe.Add(a, _consts[142])) = bt - 1
	goto N
}
func Fn20756(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, ak, al, bB, N, bC, d, am, bD, bE, b, bF, bG, w, bH, bI int32
	var bJ, bK, bL, bM, bN, bO, bP, bQ, an, ao, O, y, bR, P, ap, aq int32
	var bS, Q, ar, bT, as, bU, bV, q, at, au, av, aw, ax, ay, az, x int32
	var bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, aA, aB, R, z, b6, S int32
	var aC, aD, b7, T, aE, b8, aF, b9, ca, r, aG, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, k, cb, A, U, B, l, aP, s, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, aY, h, V, W, X, C, Y, D, aZ, Z, E, aa, ab int32
	var a0, a1, a2, F, a3, a4, a5, a6, a7, a8, G, a9, ac, ad, ba, ae int32
	var bb, af, cc, cd, bc, t, ce, ag, bd, cf, ah, e, cg, ch, ci, cj int32
	var ck, cl, be, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, bf, bg, H int32
	var I, n, i, cw, cx, ai, cy, J, bh, cz, aj, f, cA, cB, cC, cD int32
	var cE, cF, bi, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, bj, bk, K int32
	var u, g, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3 int32
	var c4, c5, c6, c7, c8, c9, c, da, bl, db, dc, dd, de, bm, df, dg int32
	var bn, dh, di, bo, bp, o, dj, bq, dk, br, j int32
	var L, dl, bs, bt, dm, bu, bv, bw, bx, dn, by, bz, bA, v, do, dp int64
	var dq, dr, ds, dt int64
	_, _ = c3, c5
	p = 0
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ak == p {
		goto E
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	bC = *(*int32)(unsafe.Add(a, uint32(N)))
	d = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ak - 1
	am = *(*int32)(unsafe.Add(a, uint32(N)+60))
	if am == 0 {
		goto s
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if bD&512 == 0 {
		goto s
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	b = am
F:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if bF != bE {
		goto l
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if bG&2 == 0 {
		goto l
	}
	w = 0
	bH = int32(*(*int16)(unsafe.Add(a, uint32(b)+20)))
	bI = int32(*(*int16)(unsafe.Add(a, uint32(l1)+20)))
	if bH <= bI {
		goto t
	}
	bJ = int32(*(*int16)(unsafe.Add(a, uint32(b)+22)))
	bK = int32(*(*int16)(unsafe.Add(a, uint32(l1)+22)))
	if bJ <= bK {
		goto t
	}
	at = 0
G:
	if at != 0 {
		goto H
	}
	x = 0
	bW = int32(*(*int16)(unsafe.Add(a, uint32(l1)+20)))
	bX = int32(*(*int16)(unsafe.Add(a, uint32(b)+20)))
	if bW <= bX {
		goto u
	}
	bY = int32(*(*int16)(unsafe.Add(a, uint32(l1)+22)))
	bZ = int32(*(*int16)(unsafe.Add(a, uint32(b)+22)))
	if bY <= bZ {
		goto u
	}
	aG = 0
I:
	if aG == 0 {
		goto l
	}
	aH = int32(*(*int16)(unsafe.Add(a, uint32(b)+20)))
	aI = int32(*(*int16)(unsafe.Add(a, uint32(l1)+20)))
	if aI < aH {
		goto J
	}
	aJ = aI
K:
	*(*uint16)(unsafe.Add(a, uint32(l1)+20)) = uint16(aJ)
	aK = int32(*(*int16)(unsafe.Add(a, uint32(l1)+22)))
	aL = int32(*(*int16)(unsafe.Add(a, uint32(b)+22)))
	if aL < aK {
		goto L
	}
	aM = aL + 1
M:
	aN = aM
N:
	*(*uint16)(unsafe.Add(a, uint32(l1)+22)) = uint16(aN)
l:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aO != 0 {
		b = aO
		goto F
	}
s:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if k != 0 {
		goto O
	}
	ag = N + 60
	bd = *(*int32)(unsafe.Add(a, uint32(ag)))
	if bd == 0 {
		H = ag
		goto g
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	ah = ag
	e = bd
P:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if cg != cf {
		goto c
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+17)))
	if ch != ci {
		goto c
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+41)))
	if cj&64 == 0 {
		goto m
	}
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+46)))
	if ck != 0 {
		goto m
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	be = 513
	if cl&be != be {
		goto m
	}
	bt = *(*int64)(unsafe.Add(a, uint32(l1)))
	dm = *(*int64)(unsafe.Add(a, uint32(e)))
	if bt&dm == bt {
		H = ah
		goto g
	}
m:
	bu = *(*int64)(unsafe.Add(a, uint32(l1)))
	bv = *(*int64)(unsafe.Add(a, uint32(e)))
	bw = bu & bv
	if bw != bv {
		goto h
	}
	cm = int32(*(*int16)(unsafe.Add(a, uint32(e)+18)))
	cn = int32(*(*int16)(unsafe.Add(a, uint32(l1)+18)))
	if cn < cm {
		goto h
	}
	co = int32(*(*int16)(unsafe.Add(a, uint32(e)+20)))
	cp = int32(*(*int16)(unsafe.Add(a, uint32(l1)+20)))
	if cp < co {
		goto h
	}
	cq = int32(*(*int16)(unsafe.Add(a, uint32(e)+22)))
	cr = int32(*(*int16)(unsafe.Add(a, uint32(l1)+22)))
	if cr < cq {
		goto h
	}
	I = 0
Q:
	if I == 0 {
		goto R
	}
	n = *(*int32)(unsafe.Add(a, uint32(I)))
	if n == 0 {
		goto S
	}
	cy = *(*int32)(unsafe.Add(a, uint32(n)+56))
	if cy == 0 {
		c = n
		goto i
	}
	J = n + 56
T:
	bh = *(*int32)(unsafe.Add(a, uint32(J)))
	if bh == 0 {
		K = J
		goto j
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	aj = J
	f = bh
U:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if cA != cz {
		goto d
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+17)))
	if cB != cC {
		goto d
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(f)+41)))
	if cD&64 == 0 {
		goto n
	}
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+46)))
	if cE != 0 {
		goto n
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	bi = 513
	if cF&bi != bi {
		goto n
	}
	bx = *(*int64)(unsafe.Add(a, uint32(l1)))
	dn = *(*int64)(unsafe.Add(a, uint32(f)))
	if bx&dn == bx {
		K = aj
		goto j
	}
n:
	by = *(*int64)(unsafe.Add(a, uint32(l1)))
	bz = *(*int64)(unsafe.Add(a, uint32(f)))
	bA = by & bz
	if bA != bz {
		goto k
	}
	cG = int32(*(*int16)(unsafe.Add(a, uint32(f)+18)))
	cH = int32(*(*int16)(unsafe.Add(a, uint32(l1)+18)))
	if cH < cG {
		goto k
	}
	cI = int32(*(*int16)(unsafe.Add(a, uint32(f)+20)))
	cJ = int32(*(*int16)(unsafe.Add(a, uint32(l1)+20)))
	if cJ < cI {
		goto k
	}
	cK = int32(*(*int16)(unsafe.Add(a, uint32(f)+22)))
	cL = int32(*(*int16)(unsafe.Add(a, uint32(l1)+22)))
	if cL < cK {
		goto k
	}
	u = 0
V:
	if u == 0 {
		c = n
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(u)))
	if g == 0 {
		c = n
		goto i
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(g)+56))
	*(*int32)(unsafe.Add(a, uint32(u))) = cQ
	Fn20713(m, d, g)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto b
	}
	cS = *(*int32)(unsafe.Add(a, uint32(d)+356))
	if uint32(cS) <= uint32(g) {
		goto v
	}
	cT = *(*int32)(unsafe.Add(a, uint32(d)+348))
	if uint32(cT) <= uint32(g) {
		goto W
	}
	cV = *(*int32)(unsafe.Add(a, uint32(d)+352))
	if uint32(g) < uint32(cV) {
		goto v
	}
	cW = *(*int32)(unsafe.Add(a, uint32(d)+336))
	*(*int32)(unsafe.Add(a, uint32(g))) = cW
	*(*int32)(unsafe.Add(a, uint32(d)+336)) = g
o:
	c9 = *(*int32)(unsafe.Add(a, uint32(u)))
	if c9 != 0 {
		J = u
		goto T
	}
	c = n
i:
	Fn20760(m, d, c)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto b
	}
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+44)))
	db = int32(*(*uint16)(unsafe.Add(a, uint32(c)+48)))
	if uint32(bl) <= uint32(db) {
		goto w
	}
	dc = Fn20740(m, d, c, bl)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto b
	}
	if dc == 0 {
		goto w
	}
	v = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(c))) = v
	o = 7
p:
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	if dj&4 != 0 {
		j = o
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if bq == 0 {
		j = o
		goto a
	}
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(bq)+55)))
	br = 3
	if dk&br != br {
		j = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	j = o
a:
	return j
E:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if al == 0 {
		j = 101
		goto a
	}
	bB = 0
	*(*uint16)(unsafe.Add(a, uint32(al))) = uint16(bB)
	return 101
t:
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+24)))
	if uint32(bM) <= uint32(bL) {
		goto q
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if bN != bO {
		goto q
	}
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(b)+46)))
	if bP != 0 {
		goto q
	}
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+46)))
	if bQ == 0 {
		goto x
	}
q:
	an = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+46)))
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(b)+46)))
	if uint32(ao) < uint32(an) {
		q = w
		goto e
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(b)+44)))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+44)))
	if y-an <= O-ao {
		q = w
		goto e
	}
	if O != 0 {
		goto X
	}
Y:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if bU&64 == 0 {
		goto x
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	if bV&64 == 0 {
		q = w
		goto e
	}
x:
	q = 1
e:
	at = q
	goto G
X:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	P = O
Z:
	ap = P - 1
	aq = *(*int32)(unsafe.Add(a, uint32(bR+ap<<2)))
	if aq == 0 {
		goto y
	}
	if y == 0 {
		q = w
		goto e
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	Q = bS + (y<<2 - 4)
	ar = y + 1
aa:
	bT = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bT == aq {
		goto y
	}
	as = ar - 1
	if 2 <= as {
		Q = Q - 4
		ar = as
		goto aa
	}
	q = w
	goto e
y:
	if 1 < P {
		P = ap
		goto Z
	}
	goto Y
H:
	au = int32(*(*int16)(unsafe.Add(a, uint32(b)+20)))
	av = int32(*(*int16)(unsafe.Add(a, uint32(l1)+20)))
	if au < av {
		goto ab
	}
	aw = av
ac:
	*(*uint16)(unsafe.Add(a, uint32(l1)+20)) = uint16(aw)
	ax = int32(*(*int16)(unsafe.Add(a, uint32(l1)+22)))
	ay = int32(*(*int16)(unsafe.Add(a, uint32(b)+22)))
	if ax < ay {
		goto ad
	}
	az = ay - 1
ae:
	aN = az
	goto N
ab:
	aw = au
	goto ac
ad:
	az = ax
	goto ae
u:
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+24)))
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	if uint32(b1) <= uint32(b0) {
		goto r
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if b2 != b3 {
		goto r
	}
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+46)))
	if b4 != 0 {
		goto r
	}
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+46)))
	if b5 == 0 {
		goto z
	}
r:
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(b)+46)))
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+46)))
	if uint32(aB) < uint32(aA) {
		r = x
		goto f
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+44)))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(b)+44)))
	if z-aA <= R-aB {
		r = x
		goto f
	}
	if R != 0 {
		goto af
	}
ag:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	if b9&64 == 0 {
		goto z
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if ca&64 == 0 {
		r = x
		goto f
	}
z:
	r = 1
f:
	aG = r
	goto I
af:
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	S = R
ah:
	aC = S - 1
	aD = *(*int32)(unsafe.Add(a, uint32(b6+aC<<2)))
	if aD == 0 {
		goto A
	}
	if z == 0 {
		r = x
		goto f
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	T = b7 + (z<<2 - 4)
	aE = z + 1
ai:
	b8 = *(*int32)(unsafe.Add(a, uint32(T)))
	if b8 == aD {
		goto A
	}
	aF = aE - 1
	if 2 <= aF {
		T = T - 4
		aE = aF
		goto ai
	}
	r = x
	goto f
A:
	if 1 < S {
		S = aC
		goto ah
	}
	goto ag
J:
	aJ = aH
	goto K
L:
	aM = aK
	goto M
O:
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+44)))
	if cb == 0 {
		j = p
		goto a
	}
	A = k + 8
	U = int32(*(*int16)(unsafe.Add(a, uint32(l1)+22)))
	B = int32(*(*int16)(unsafe.Add(a, uint32(l1)+20)))
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if l == 0 {
		goto B
	}
	aP = l
	s = A
aj:
	aQ = int32(*(*int16)(unsafe.Add(a, uint32(s+8))))
	if aQ < B {
		goto C
	}
	dl = *(*int64)(unsafe.Add(a, uint32(s)))
	if dl&L != L {
		goto C
	}
	t = s
D:
	*(*uint16)(unsafe.Add(a, uint32(t)+8)) = uint16(B)
	*(*int64)(unsafe.Add(a, uint32(t))) = L
	ce = int32(*(*int16)(unsafe.Add(a, uint32(t)+10)))
	if ce <= U {
		j = p
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(t)+10)) = uint16(U)
	return 0
B:
	cd = l + 1
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(cd)
	bc = A + l<<4
	*(*uint16)(unsafe.Add(a, uint32(bc)+10)) = uint16(U)
	t = bc
	goto D
ak:
	if uint32(l) < 3 {
		goto B
	}
	aS = 1
	aT = l - aS
	aU = 3
	aV = aT & aU
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(k)+16)))
	if uint32(aU) <= uint32((l-2)&65535) {
		goto al
	}
	a4 = A
	a5 = aW
	a6 = aS
am:
	a7 = a4
	a8 = a5
	G = k + a6<<4 + 8
	a9 = aV
an:
	ac = base.I32_extend16_s(a8)
	ad = int32(*(*int16)(unsafe.Add(a, uint32(G+8))))
	if ac < ad {
		goto ao
	}
	ba = ad
ap:
	if ad < ac {
		goto aq
	}
	ae = a7
ar:
	bb = a9 - 1
	if bb != 0 {
		a7 = ae
		a8 = ba
		G = G + 16
		a9 = bb
		goto an
	}
	af = ae
as:
	cc = int32(*(*int16)(unsafe.Add(a, uint32(af)+8)))
	if B < cc {
		t = af
		goto D
	}
	j = p
	goto a
C:
	if aQ <= B {
		goto at
	}
au:
	aR = aP - 1
	if aR&65535 != 0 {
		aP = aR
		s = s + 16
		goto aj
	}
	goto ak
at:
	bs = *(*int64)(unsafe.Add(a, uint32(s)))
	if bs&L == bs {
		j = p
		goto a
	}
	goto au
al:
	aX = A
	aY = aW
	h = k
	V = p
av:
	W = base.I32_extend16_s(aY)
	X = int32(*(*int16)(unsafe.Add(a, uint32(h+32))))
	if W < X {
		goto aw
	}
	C = X
ax:
	Y = int32(*(*int16)(unsafe.Add(a, uint32(h+48))))
	if C < Y {
		goto ay
	}
	D = Y
az:
	aZ = h - -64
	Z = int32(*(*int16)(unsafe.Add(a, uint32(aZ))))
	if D < Z {
		goto aA
	}
	E = Z
aB:
	aa = int32(*(*int16)(unsafe.Add(a, uint32(h+80))))
	if E < aa {
		goto aC
	}
	ab = aa
aD:
	if X < W {
		goto aE
	}
	a0 = aX
aF:
	if Y < C {
		goto aG
	}
	a1 = a0
aH:
	if Z < D {
		goto aI
	}
	a2 = a1
aJ:
	if aa < E {
		goto aK
	}
	F = a2
aL:
	a3 = V + 4
	if aT&-4 != a3 {
		aX = F
		aY = ab
		h = aZ
		V = a3
		goto av
	}
	if aV == 0 {
		af = F
		goto as
	}
	a4 = F
	a5 = ab
	a6 = V + 5
	goto am
aw:
	C = W
	goto ax
ay:
	D = C
	goto az
aA:
	E = D
	goto aB
aC:
	ab = E
	goto aD
aE:
	a0 = h + 24
	goto aF
aG:
	a1 = h + 40
	goto aH
aI:
	a2 = h + 56
	goto aJ
aK:
	F = h + 72
	goto aL
ao:
	ba = ac
	goto ap
aq:
	ae = G
	goto ar
g:
	I = H
	goto Q
aM:
	H = bf
	goto g
c:
	bf = e + 56
	bg = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if bg != 0 {
		ah = bf
		e = bg
		goto P
	}
	goto aM
h:
	if bu != bw {
		goto c
	}
	cs = int32(*(*int16)(unsafe.Add(a, uint32(e)+20)))
	ct = int32(*(*int16)(unsafe.Add(a, uint32(l1)+20)))
	if cs < ct {
		goto c
	}
	cu = int32(*(*int16)(unsafe.Add(a, uint32(e)+22)))
	cv = int32(*(*int16)(unsafe.Add(a, uint32(l1)+22)))
	if cv <= cu {
		H = ah
		goto g
	}
	goto c
R:
	return 0
S:
	i = Fn19876(m, d, 72)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = i
	if i == 0 {
		goto aN
	}
	cx = 3
	*(*uint16)(unsafe.Add(a, uint32(i)+48)) = uint16(cx)
	ai = 0
	*(*uint16)(unsafe.Add(a, uint32(i)+44)) = uint16(ai)
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = ai
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = ai
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = i + 60
	c = i
	goto i
b:
	return 0
aN:
	return 7
j:
	u = K
	goto V
aO:
	K = bj
	goto j
d:
	bj = f + 56
	bk = *(*int32)(unsafe.Add(a, uint32(f)+56))
	if bk != 0 {
		aj = bj
		f = bk
		goto U
	}
	goto aO
k:
	if by != bA {
		goto d
	}
	cM = int32(*(*int16)(unsafe.Add(a, uint32(f)+20)))
	cN = int32(*(*int16)(unsafe.Add(a, uint32(l1)+20)))
	if cM < cN {
		goto d
	}
	cO = int32(*(*int16)(unsafe.Add(a, uint32(f)+22)))
	cP = int32(*(*int16)(unsafe.Add(a, uint32(l1)+22)))
	if cP <= cO {
		K = aj
		goto j
	}
	goto d
v:
	cX = *(*int32)(unsafe.Add(a, uint32(d)+528))
	if cX != 0 {
		goto aP
	}
	cZ = *(*int32)(unsafe.Add(a, _consts[138]))
	if cZ != 0 {
		goto aQ
	}
aR:
	c7 = *(*int32)(unsafe.Add(a, _consts[139]))
	m.T0[c7].(func(*base.Module, int32))(m, g)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto b
	}
	goto o
W:
	cU = *(*int32)(unsafe.Add(a, uint32(d)+344))
	*(*int32)(unsafe.Add(a, uint32(g))) = cU
	*(*int32)(unsafe.Add(a, uint32(d)+344)) = g
	goto o
aP:
	Fn19856(m, d, g)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto b
	}
	goto o
aQ:
	c0 = *(*int32)(unsafe.Add(a, _consts[140]))
	c1 = m.T0[c0].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto b
	}
	c3 = 25702016
	c4 = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, _consts[141])) = c4 - c1
	c5 = 25702052
	c6 = *(*int32)(unsafe.Add(a, _consts[142]))
	*(*int32)(unsafe.Add(a, _consts[142])) = c6 - 1
	goto aR
w:
	do = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c))) = dt
	de = int32(*(*uint16)(unsafe.Add(a, uint32(c)+44)))
	bm = de << 2
	if bm != 0 {
		goto aS
	}
aT:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if bn&1024 != 0 {
		goto aU
	}
	bo = 0
	if bn&16384 == bo {
		o = bo
		goto p
	}
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = bp
	o = bp
	goto p
aS:
	df = *(*int32)(unsafe.Add(a, uint32(c)+52))
	dg = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	base.MemoryCopy(m, df, dg, bm)
	goto aT
aU:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	di = dh & 254
	*(*uint8)(unsafe.Add(a, uint32(l1)+28)) = uint8(di)
	o = 0
	goto p
}
func Fn20866(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, al, b, am, c, l, N, O, an, ao, ap, aq, n, o, P, Q int32
	var ar, as, at, au, h, av, R, p, S, q, T, x, aw, ax, y, ay int32
	var az, z, U, A, aA, aB, V, aC, W, i, aD, r, aE, X, aF, aG int32
	var aH, B, aI, aJ, C, Y, D, s, Z, aK, aL, t, E, aa, u, F int32
	var ab, aM, aN, ac, aO, aP, aQ, aR, G, ad, aS, aT, aU, v, aV, e int32
	var H, ae, aW, I, aX, J, aY, af, aZ, a0, a1, f, ag, a2, ah, a3 int32
	var a4, w, ai, d, aj, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, bh, bi, bj, bk, bl, j, bm, bn, bo, bp, ak, K, bq, k, br int32
	var bs int32
	var L, bt int64
	_, _, _, _, _ = aI, aS, aZ, bg, bi
	g = 0
	al = m.G0
	b = al - 336
	m.G0 = b
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(am)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l == g {
		n = g
		goto e
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(l)+16)))
	O = 514
	if N&O != O {
		goto n
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l)+18)))
	if an != 1 {
		goto n
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l)+8))
	n = ao
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if o == 0 {
		h = g
		goto f
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(o)+16)))
	Q = 514
	if P&Q != Q {
		goto o
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(o)+18)))
	if ar != 1 {
		goto o
	}
	as = *(*int32)(unsafe.Add(a, uint32(o)+8))
	h = as
f:
	av = *(*int32)(unsafe.Add(a, uint32(c)+364))
	R = 0
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = R
	p = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if p <= R {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if p != 1 {
		goto u
	}
	U = g
v:
	A = *(*int32)(unsafe.Add(a, uint32(S+U<<4)+4))
	if A == 0 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = aB
g:
	if n == 0 {
		goto p
	}
	if h == 0 {
		goto p
	}
	V = Fn20853(m, b+52, n, c, h, 0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if V == 0 {
		goto w
	}
	j = V
x:
	if j != 1 {
		goto q
	}
	bt = *(*int64)(unsafe.Add(a, uint32(c)+32))
	if bt&268435457 != 1 {
		goto q
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn20006(m, l0, bm)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
h:
	Fn20860(m, b+52)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
p:
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = av
	m.G0 = b + 336
	return
n:
	if N&1 != 0 {
		n = 0
		goto e
	}
	ap = Fn19870(m, l, 1)
	a = m.M
	aq = m.ExcPending
	if aq == 0 {
		n = ap
		goto e
	}
a:
	return
o:
	if P&1 != 0 {
		h = g
		goto f
	}
	at = Fn19870(m, o, 1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	h = at
	goto f
u:
	q = S + 20
	T = g
y:
	x = *(*int32)(unsafe.Add(a, uint32(q-16)))
	if x != 0 {
		goto z
	}
A:
	y = *(*int32)(unsafe.Add(a, uint32(q)))
	if y != 0 {
		goto B
	}
C:
	z = T + 2
	if p&2147483646 != z {
		q = q + 32
		T = z
		goto y
	}
	if p&1 == 0 {
		goto g
	}
	U = z
	goto v
z:
	aw = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = ax
	goto A
B:
	ay = *(*int32)(unsafe.Add(a, uint32(y)+4))
	az = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = az
	goto C
w:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 14145
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 14149
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 52
	i = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if i != 0 {
		goto D
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if t != 0 {
		goto E
	}
	ac = Fn20856(m, b+52)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if ac != 0 {
		w = ac
		goto r
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+308))
	Fn20857(m, b+4, aP)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
b:
	ah = 0
	a3 = Fn20858(m, l0, b+32, h, ah, ah)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	w = a3
r:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ai != 0 {
		goto F
	}
G:
	if w == 0 {
		goto h
	}
	j = w
	goto x
i:
	aV = int32(*(*int16)(unsafe.Add(a, uint32(v)+34)))
	if aV <= 0 {
		goto b
	}
	e = v
	H = 8
	ae = 0
H:
	aW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(aW+H))))
	if I == 0 {
		f = e
		goto c
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(e)+43)))
	if aX != 0 {
		f = e
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if J == 0 {
		f = e
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(J)))
	if aY < I {
		f = e
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(J+I<<4-8)))
	if af == 0 {
		f = e
		goto c
	}
	aZ = Fn20461(m, b+4, af)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	f = a1
c:
	ag = ae + 1
	a2 = int32(*(*int16)(unsafe.Add(a, uint32(f)+34)))
	if ag < a2 {
		e = f
		H = H + 12
		ae = ag
		goto H
	}
	goto b
j:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+300))
	v = aU
	goto i
D:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(i)+43)))
	if aD == 2 {
		goto I
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if C == 0 {
		v = i
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(C)))
	if Y <= 0 {
		v = i
		goto i
	}
	D = C + 8
	s = Y
J:
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	if Z != 0 {
		goto K
	}
	if s < 2 {
		goto j
	}
L:
	D = D + 16
	s = s - 1
	goto J
I:
	r = *(*int32)(unsafe.Add(a, uint32(i)+44))
	aE = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aE & -2097153
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	Fn20516(m, b+52, r, X)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if aH != 0 {
		goto M
	}
	B = aG
N:
	if B != 0 {
		w = B
		goto r
	}
	aI = Fn20504(m, b+4, r)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
M:
	B = 7
	goto N
K:
	aK = Fn20461(m, b+4, Z)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK != 0 {
		goto j
	}
	if 1 < s {
		goto L
	}
	goto j
k:
	ad = *(*int32)(unsafe.Add(a, uint32(G)+36))
	if ad == 0 {
		goto b
	}
	aS = Fn20461(m, b+4, ad)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
l:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+304))
	G = aR
	goto k
E:
	E = *(*int32)(unsafe.Add(a, uint32(t)+40))
	if E == 0 {
		G = t
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(E)))
	if aa <= 0 {
		G = t
		goto k
	}
	u = aa
	F = E + 8
O:
	ab = *(*int32)(unsafe.Add(a, uint32(F)))
	if ab != 0 {
		goto P
	}
	if u < 2 {
		goto l
	}
Q:
	u = u - 1
	F = F + 16
	goto O
P:
	aM = Fn20461(m, b+4, ab)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM != 0 {
		goto l
	}
	if 1 < u {
		goto Q
	}
	goto l
F:
	d = ai
R:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if c == 0 {
		goto s
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if uint32(a5) <= uint32(d) {
		goto t
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+348))
	if uint32(a6) <= uint32(d) {
		goto S
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+352))
	if uint32(d) < uint32(a8) {
		goto t
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+336))
	*(*int32)(unsafe.Add(a, uint32(d))) = a9
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = d
m:
	if aj != 0 {
		d = aj
		goto R
	}
	goto G
s:
	bc = *(*int32)(unsafe.Add(a, _consts[138]))
	if bc != 0 {
		goto T
	}
U:
	bk = *(*int32)(unsafe.Add(a, _consts[139]))
	m.T0[bk].(func(*base.Module, int32))(m, d)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto m
t:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+528))
	if ba == 0 {
		goto s
	}
	Fn19856(m, c, d)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto m
S:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = d
	goto m
T:
	bd = *(*int32)(unsafe.Add(a, _consts[140]))
	be = m.T0[bd].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = 25702016
	bh = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, _consts[141])) = bh - be
	bi = 25702052
	bj = *(*int32)(unsafe.Add(a, _consts[142]))
	*(*int32)(unsafe.Add(a, _consts[142])) = bj - 1
	goto U
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = j
	bo = *(*int32)(unsafe.Add(a, uint32(l0)))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+16)))
	if bp&1 == 0 {
		goto h
	}
	switch j - 100 {
	case 0:
		goto V
	case 1:
		goto W
	default:
	}
	if j == 516 {
		k = 9086583
		goto d
	}
	ak = 8589549
	K = j & 255
	if 28 < uint32(K) {
		k = ak
		goto d
	}
	if int32(1)<<(uint(K)%32)&21037060 != 0 {
		k = ak
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(K<<2)+uint32(_consts[143])))
	k = bq
d:
	Fn19995(m, l0, k, -1, 1, 0)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto h
W:
	k = 8838729
	goto d
V:
	k = 8838418
	goto d
}
func Fn21390(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a5, b, ab, a6, a7, a8, ac, c, a9, ba, ad, j, bb, v, ae, bc int32
	var bd, be, F, bf, bg, bh, k, bi, bj, af, bk, bl, bm, bn, bo, bp int32
	var G, bq, br, bs, H, ag, ah, I, bt, J, K, ai, l, bu, bv, bw int32
	var bx, by, bz, aj, L, w, bA, d, bB, ak, bC, al, bD, x, bE, am int32
	var bF, bG, an, y, ao, ap, aq, bH, z, bI, bJ, bK, g, bL, bM, ar int32
	var as, f, N, bN, n, bO, bP, at, bQ, au, bR, bS, bT, bU, A, bV int32
	var bW, bX, bY, O, av, bZ, b0, aw, b1, b2, b3, b4, b5, b6, b7, P int32
	var o, b8, b9, ca, cb, ax, cc, cd, ce, ay, cf, cg, ch, ci, p, Q int32
	var cj, ck, R, az, aA, aB, S, cl, aC, cm, cn, aD, co, aE, cp, B int32
	var q, T, aF, cq, aG, r, C, aH, cr, aI, D, aJ, cs, aK, ct, cu int32
	var aL, aM, E, cv, aN, cw, cx, cy, cz, e, cA, cB, s int32
	var aO, cC, cD, U, aP, V, aQ, aR, aS, aT, aU, W, aV, X, aW, aX int64
	var Y, aY, aZ, t, u, a0, a1, Z, h, aa, i, a2, a3, a4 int64
	a5 = m.G0
	b = a5 - 144
	m.G0 = b
	if 1 < uint32(l1) {
		goto z
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(ab)+36))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+24)))
	if a7&16 != 0 {
		goto A
	}
	ac = 2
	c = *(*int32)(unsafe.Add(a, uint32(ab+l1<<(uint(ac)%32))+192))
	if c == 0 {
		goto B
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	ad = ba & 1
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(ad)
	if ad != 0 {
		goto C
	}
	j = b + 68
	bb = 0
	*(*uint16)(unsafe.Add(a, uint32(j)+24)) = uint16(bb)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 8589934592
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = b + 92
	*(*int32)(unsafe.Add(a, uint32(j))) = b + 84
	v = b + 52
	ae = b + 96
	aO = 0
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = aO
	*(*int64)(unsafe.Add(a, uint32(v))) = aO
	if ae == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 5
	*(*int32)(unsafe.Add(a, uint32(v))) = ae
o:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if bc != 0 {
		goto D
	}
	bd = Fn21323(m, l0, l1)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd == 0 {
		goto p
	}
	F = Fn21327(m, l0, l1)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if F == 81 {
		goto p
	}
	if F != 0 {
		e = F
		goto b
	}
p:
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+16))
	k = m.T0[bh].(func(*base.Module, int32, int32, int32) int32)(m, c, l0, l3)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if bj&8 == 0 {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if af != 0 {
		goto E
	}
F:
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	if bm <= 0 {
		goto g
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l2
	Fn21452(m, l0, c, 8950882, b+32)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
g:
	if k == 0 {
		goto G
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if b0&8 == 0 {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if aw != 0 {
		goto H
	}
I:
	b2 = *(*int32)(unsafe.Add(a, uint32(c)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	if b3 <= 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	Fn21452(m, l0, c, 8958488, b+16)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
h:
	Fn21293(m, l0, l1, 8489364)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if l1 != 0 {
		e = k
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn21309(m, l0, b6)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	e = k
b:
	Fn21797(m, b+68)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	Fn21792(m, b+52)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	s = e
d:
	m.G0 = b + 144
	return s
z:
	s = 43
	goto d
A:
	a8 = 1
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(a8)
	s = 0
	goto d
B:
	a9 = 0
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(a9)
	s = ac
	goto d
C:
	s = 0
	goto d
J:
	e = 7
	goto b
D:
	e = 0
	goto b
a:
	return 0
E:
	bk = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if bk <= 0 {
		goto g
	}
	goto F
K:
	if l2 == 0 {
		goto L
	}
	P = l0 + 1056
	Fn22133(m, P)
	a = m.M
	U = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 0 {
		goto q
	}
	aP = *(*int64)(unsafe.Add(a, uint32(o)+224))
	if 0 < aP {
		goto r
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(o)+232))
	if b8 <= 0 {
		goto q
	}
	if aP != 0 {
		goto r
	}
	h = 0
e:
	ax = Fn21326(m, c, l0)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if h < 0 {
		goto M
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if ce&8 == 0 {
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if ay != 0 {
		goto N
	}
O:
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	if ch <= 0 {
		goto i
	}
	Fn21452(m, l0, c, 8710402, 0)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
i:
	p = b + 68
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = Q
	cj = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if cj != 0 {
		goto P
	}
	S = Q
Q:
	if S != 0 {
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+52)+4)) = 0
	if ax != -1 {
		goto T
	}
U:
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aD = Fn21325(m, l0, cn, b+68)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if aD != 0 {
		e = aD
		goto b
	}
	aE = Fn21793(m, b+52, b+68)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if aE != 0 {
		e = aE
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+52))
	q = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if q != 0 {
		goto V
	}
	aa = 10
W:
	if uint64(h) < uint64(aa) {
		goto X
	}
	i = aa
Y:
	if B == 0 {
		goto j
	}
	if q == 0 {
		goto j
	}
	T = B
	aF = q
Z:
	cq = *(*int32)(unsafe.Add(a, uint32(T)))
	if cq == -1 {
		goto aa
	}
	a2 = 2147483647
	if uint64(a2) <= uint64(i) {
		goto ab
	}
	a3 = i
ac:
	if 0 < i {
		goto ad
	}
	a4 = i >> 63
ae:
	r = Fn12023(m, B, q, base.I32_wrap_i64(a4))
	a = m.M
	if r <= 0 {
		goto af
	}
	C = B
	aH = q
ag:
	cr = *(*int32)(unsafe.Add(a, uint32(C)))
	if cr == -1 {
		goto s
	}
	aI = C + 6
	D = int32(*(*uint16)(unsafe.Add(a, uint32(aI))))
	if D&12288 == 0 {
		goto s
	}
	if D&4096 != 0 {
		goto ah
	}
	aJ = int32(uint32(D)>>13) & 1
ai:
	cs = D | aJ
	*(*uint16)(unsafe.Add(a, uint32(aI))) = uint16(cs)
s:
	aK = aH - 1
	if aK != 0 {
		C = C + 8
		aH = aK
		goto ag
	}
	E = r
t:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if cv&8 == 0 {
		goto k
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if aN != 0 {
		goto aj
	}
u:
	cx = *(*int32)(unsafe.Add(a, uint32(c)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	if cy <= 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	Fn21452(m, l0, c, 8960035, b)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
k:
	if 0 <= E {
		goto o
	}
	goto J
G:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if bp != 1 {
		goto K
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l1 != 0 {
		goto v
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+1540))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+24))
	if bs&1 == 0 {
		goto v
	}
	H = 0
	if G == H {
		l = H
		goto f
	}
	ag = 0
	ah = *(*int32)(unsafe.Add(a, uint32(G+ag)+192))
	if ah == ag {
		l = H
		goto f
	}
	I = ah
ak:
	bt = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	K = base.B2i32(J&10 == 2)
	if J&10 == 2 {
		l = K
		goto f
	}
	if J&1 != 0 {
		l = K
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if ai != 0 {
		I = ai
		goto ak
	}
	l = K
f:
	if l != 0 {
		goto al
	}
	Fn21447(m, l0, 9078496, 0)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	e = 2
	goto b
w:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = l0 + 1056
	Fn22133(m, L)
	a = m.M
	cC = *(*int64)(unsafe.Add(a, uint32(L)+8))
	*(*int64)(unsafe.Add(a, uint32(aj)+160)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(aj)+152)) = cD
	w = 0
	bA = m.G0
	d = bA - 128
	m.G0 = d
	if l0 == w {
		g = w
		goto c
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if bB&8 == 0 {
		g = w
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if ak != 0 {
		goto am
	}
an:
	al = Fn21316(m, c, l0, d+29, d+30)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if al != 0 {
		g = al
		goto c
	}
	x = 0
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if bE&8 == x {
		g = x
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if am != 0 {
		goto ao
	}
ap:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if bG == 1 {
		goto aq
	}
	an = 9355702
ar:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(y)+168))
	if ao != 0 {
		z = ao
		goto l
	}
	ap = *(*int32)(unsafe.Add(a, uint32(y)+180))
	if ap != 0 {
		z = ap
		goto l
	}
	aq = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if aq != 0 {
		z = aq
		goto l
	}
	bH = *(*int32)(unsafe.Add(a, uint32(y)+12))
	z = bH
l:
	*(*int32)(unsafe.Add(a, uint32(d+16))) = d + 76
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(d)+124)))
	*(*int32)(unsafe.Add(a, uint32(d+20))) = bI
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(d)+122)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bJ
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = z + 23
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 30
	Fn21450(m, l0, 9290513, d)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	g = x
c:
	m.G0 = d + 128
	Fn21293(m, l0, l1, 8907373)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ar = bM + l1<<2 + 192
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if as != 0 {
		goto as
	}
at:
	Fn21293(m, l0, l1, 8632303)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	e = g
	goto b
x:
	by = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn21309(m, l0, by)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto w
v:
	Fn21307(m, l0, G)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if l1 != 0 {
		goto w
	}
	goto x
al:
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn21307(m, l0, bu)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto x
am:
	bC = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if bC <= 0 {
		g = w
		goto c
	}
	goto an
ao:
	bF = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if bF <= 0 {
		g = x
		goto c
	}
	goto ap
aq:
	an = 9293117
	goto ar
as:
	f = as
	N = ar
au:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if bN&1 == 0 {
		goto y
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if bO&32 == 0 {
		goto y
	}
	bP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(N))) = bP
	at = 0
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = at
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if bQ&8 == at {
		A = n
		goto m
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if au != 0 {
		goto av
	}
aw:
	bS = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if bS <= 0 {
		A = n
		goto m
	}
	Fn21452(m, l0, f, 8599304, 0)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(f)))
	A = bU
m:
	bV = *(*int32)(unsafe.Add(a, uint32(A)+12))
	m.T0[bV].(func(*base.Module, int32, int32))(m, f, l0)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, _consts[144]))
	m.T0[bX].(func(*base.Module, int32))(m, f)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	O = N
ax:
	av = *(*int32)(unsafe.Add(a, uint32(O)))
	if av != 0 {
		f = av
		N = O
		goto au
	}
	goto at
y:
	O = f + 4
	goto ax
av:
	bR = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if bR <= 0 {
		A = n
		goto m
	}
	goto aw
H:
	b1 = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if b1 <= 0 {
		goto h
	}
	goto I
L:
	e = 0
	goto b
n:
	h = Z
	goto e
q:
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 7 <= uint32(ca) {
		goto ay
	}
	aT = 0
	aU = *(*int64)(unsafe.Add(a, uint32(l0)+928))
	if aU <= aT {
		goto az
	}
	W = aU
aA:
	aV = Fn21709(m, l0, P, 2)
	a = m.M
	if W == aV {
		goto aB
	}
	X = W - aV
aC:
	aW = *(*int64)(unsafe.Add(a, uint32(l0)+920))
	if aW == 0 {
		t = aT
		u = X
		goto aD
	}
	aX = X
	Y = aW
aE:
	aY = Fn21709(m, l0, P, 1)
	a = m.M
	if aY == Y {
		goto aF
	}
	aZ = Y - aY
aG:
	t = aZ
	u = aX
aD:
	if u == 0 {
		goto aH
	}
	if u < t {
		goto aI
	}
	a0 = t
aJ:
	if t == 0 {
		goto aK
	}
	a1 = a0
aL:
	Z = a1
	goto n
r:
	V = *(*int64)(unsafe.Add(a, uint32(o)+256))
	if V <= 0 {
		Z = U
		goto n
	}
	b9 = Fn21693(m, l0)
	a = m.M
	aQ = Fn22134(m, b9, o+224)
	a = m.M
	if V == aQ {
		goto aM
	}
	aR = V - aQ
aN:
	h = aR
	goto e
aM:
	aR = -1
	goto aN
ay:
	aS = *(*int64)(unsafe.Add(a, uint32(l0)+920))
	if aS == 0 {
		goto aO
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1029)))
	if cb&1 == 0 {
		aX = U
		Y = aS
		goto aE
	}
	Z = U
	goto n
aO:
	h = 0
	goto e
az:
	W = 300000
	goto aA
aB:
	X = -1
	goto aC
aF:
	aZ = -1
	goto aG
aH:
	h = t
	goto e
aI:
	a0 = u
	goto aJ
aK:
	a1 = u
	goto aL
M:
	Fn21447(m, l0, 8437422, 0)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	e = 28
	goto b
N:
	cf = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if cf <= 0 {
		goto i
	}
	goto O
P:
	ck = *(*int32)(unsafe.Add(a, uint32(p)))
	R = ck
	az = Q
aP:
	*(*int32)(unsafe.Add(a, uint32(R))) = -1
	aA = az + 1
	aB = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if uint32(aA) < uint32(aB) {
		R = R + 4
		az = aA
		goto aP
	}
	S = aB
	goto Q
R:
	cl = *(*int32)(unsafe.Add(a, uint32(p)+4))
	base.MemoryFill(m, cl, int32(0), S)
	goto S
T:
	aC = Fn21798(m, l0, b+68, ax, 2, 1)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if aC != 0 {
		e = aC
		goto b
	}
	goto U
V:
	aa = 1000
	goto W
X:
	i = h
	goto Y
af:
	cu = *(*int32)(unsafe.Add(a, _consts[120]))
	if cu != 27 {
		goto aQ
	}
	aL = 0
aR:
	if r == -1 {
		goto aS
	}
	aM = r
aT:
	E = aM
	goto t
j:
	ct = Fn22137(m, i)
	a = m.M
	E = ct
	goto t
aa:
	aG = aF - 1
	if aG != 0 {
		T = T + 8
		aF = aG
		goto Z
	}
	goto j
ab:
	a3 = a2
	goto ac
ad:
	a4 = a3
	goto ae
ah:
	aJ = 3
	goto ai
aQ:
	aL = r
	goto aR
aS:
	aM = aL
	goto aT
aj:
	cw = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	if cw <= 0 {
		goto k
	}
	goto u
	goto u
}
func Fn22795(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aC, b, aD, aE, aF, aG, d, aH, v, n, o, aI, aJ, aK, J, K int32
	var w, aL, x, p, y, aM, z, aN, L, N, aO, aP, aQ, aR, aS, aT int32
	var aU, aV, aW, i, aX, aY, O, P, aZ, a0, Q, R, a1, a2, S, T int32
	var a3, g, a4, a5, a6, U, V, a7, W, X, Y, Z, a8, a9, ba, bb int32
	var bc, bd, be, bf, bg, aa, ab, ac, ad, A, bh, ae, B, af, j, bi int32
	var bj, bk, q, bl, bm, r, bn, bo, bp, ag, s, C, bq, br, bs, bt int32
	var e, ah, bu, bv, bw, bx, by, t, D, ai, bz, bA, bB, bC, bD, aj int32
	var bE, bF, bG, bH, bI, u, E, ak, bJ, bK, bL, bM, bN, bO, bP, al int32
	var am, an, ao, bQ, k, bR, bS, bT, bU, ap, bV, F, aq, bW, bX, bY int32
	var G, l, ar, as, bZ, b0, at, au, b1, H, b2, av, I, aw, c, b3 int32
	var b4, ax, b5, b6, b7, b8, ay, b9, ca, az, cb, cc, cd, ce, aA, aB int32
	var cf, cg, ch, f, h, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs int32
	var ct, cu int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aR, a9, bb, bd, bj, bo, br, bA, bC, bK, bM, bS, cf, cr, ct
	aC = m.G0
	b = aC - 304
	m.G0 = b
	aD = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aD <= 0 {
		goto E
	}
F:
	m.G0 = b + 304
	return
E:
	aE = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+143)) = uint8(aE)
	*(*int64)(unsafe.Add(a, uint32(l0)+144)) = 371085174374400000
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+141)))
	aG = aF&32775 | 2952
	*(*uint16)(unsafe.Add(a, uint32(l0)+141)) = uint16(aG)
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	d = Fn25528(m, b+264, l1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	v = m.G0
	n = v + -64
	m.G0 = n
	o = b + 300
	aI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 0 < aI {
		goto h
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	switch aJ {
	case 0:
		w = 9355702
		goto i
	case 1:
		goto G
	case 2:
		goto H
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	m.G0 = n - -64
	i = Fn25525(m, b+228)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	switch aY {
	case 0:
		O = 9355702
		goto l
	case 1:
		goto I
	case 2:
		goto J
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aL = m.G0
	x = aL - 16
	m.G0 = x
	p = v + -56
	y = 0
	*(*int32)(unsafe.Add(a, uint32(p)+52)) = y
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 40
	*(*uint16)(unsafe.Add(a, uint32(p)+8)) = uint16(y)
	*(*int32)(unsafe.Add(a, uint32(p))) = v + -47
	aM = *(*int32)(unsafe.Add(a, uint32(o)))
	if aM <= y {
		goto K
	}
L:
	m.G0 = x + 16
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	if 0 < L {
		goto M
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aR = Fn25516(m, d, aQ, 0)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aT != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
j:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if aU == 0 {
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(n)+8))
	Fn25407(m, aV)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto h
G:
	w = d + 19
	goto i
H:
	aK = *(*int32)(unsafe.Add(a, uint32(d)+28))
	J = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	if J != 0 {
		goto N
	}
	K = 9355702
O:
	w = K
	goto i
N:
	K = J
	goto O
K:
	z = x + 8
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(z))) = 23948564
	Fn25571(m, w, z, o)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto L
M:
	if L != 7 {
		goto j
	}
	N = d + 4
	Fn25521(m, N)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(aP)
	goto j
m:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	switch bg {
	case 0:
		B = 9355702
		goto k
	case 1:
		goto P
	case 2:
		goto Q
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn25530(m, i, l1)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto m
o:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if aZ != 0 {
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	g = Fn25528(m, b, l1)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	Fn25537(m, g, b+300)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	switch a6 {
	case 0:
		U = 9355702
		goto p
	case 1:
		goto T
	case 2:
		goto U
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	P = O
	goto o
I:
	O = l1 + 14
	goto l
J:
	P = l1 + 23
	goto o
R:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	switch a0 {
	case 0:
		Q = 9355702
		goto q
	case 1:
		goto V
	case 2:
		goto W
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if a1 == 0 {
		goto n
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	switch a2 {
	case 0:
		S = 9355702
		goto s
	case 1:
		goto X
	case 2:
		goto Y
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	R = Q
	goto r
V:
	Q = l1 + 9
	goto q
W:
	R = l1 + 17
	goto r
t:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if a3 != 0 {
		goto n
	}
	goto S
s:
	T = S
	goto t
X:
	S = d + 9
	goto s
Y:
	T = d + 17
	goto t
u:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	switch a7 {
	case 0:
		W = 9355702
		goto v
	case 1:
		goto Z
	case 2:
		goto aa
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	V = U
	goto u
T:
	U = g + 5
	goto p
U:
	V = g + 5
	goto u
w:
	Y = 0
	Z = Fn25527(m, b+172, V, X, Y, Y)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = Fn25531(m, i, Z)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = Fn25523(m, Z)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = Fn25523(m, g)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto m
v:
	X = W
	goto w
Z:
	W = g + 14
	goto v
aa:
	X = g + 23
	goto w
x:
	j = Fn26784(m, 0, af, l3)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = Fn26792(m, j, 23883003, j, l3)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	q = 0
	if l2 == q {
		s = q
		goto e
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if bl == 0 {
		s = q
		goto e
	}
	bm = Fn27948(m, l2, 23886636)
	a = m.M
	if bm == 0 {
		s = q
		goto e
	}
	r = Fn26786(m, j, l2, 0, l3)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = Fn26786(m, r, 23886160, r, l3)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if r == 0 {
		s = q
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ag != 2 {
		e = r
		ah = ag
		goto ab
	}
	s = r
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	C = Fn26786(m, j, 23886636, s, l3)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = Fn26786(m, C, 23886160, C, l3)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l3)))
	e = C
	ah = bt
ab:
	if ah <= 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = -128
y:
	if e != 0 {
		goto ad
	}
ae:
	if j != 0 {
		goto af
	}
z:
	cr = Fn25523(m, i)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ct = Fn25523(m, d)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto F
k:
	af = B
	goto x
P:
	B = i + 19
	goto k
Q:
	aa = *(*int32)(unsafe.Add(a, uint32(i)+28))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if ab != 0 {
		B = ab
		goto k
	}
	ac = 9355702
	ad = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if ad != 0 {
		goto ag
	}
	A = ac
ah:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if bh == 64 {
		goto ai
	}
	ae = A
aj:
	af = ae
	goto x
ag:
	A = ad
	goto ah
ai:
	ae = ac
	goto aj
ac:
	if l3 == 0 {
		goto ak
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bu <= 0 {
		goto al
	}
am:
	t = 0
f:
	D = 0
	ai = Fn25527(m, b, t, D, D, D)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = Fn25531(m, l0+160, ai)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = Fn25523(m, ai)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	aj = 0
	if l3 == aj {
		goto an
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bE <= 0 {
		goto ao
	}
ap:
	u = 0
g:
	E = 0
	ak = Fn25527(m, b, u, E, E, E)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = Fn25531(m, l0+196, ak)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = Fn25523(m, ak)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	switch bO {
	case 0:
		an = 9355702
		goto A
	case 1:
		goto aq
	case 2:
		goto ar
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	t = 0
	goto f
al:
	if e == 0 {
		goto as
	}
	switch int32(1) {
	case 0:
		goto at
	case 1:
		goto au
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto am
as:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	t = 0
	goto f
au:
	bx = *(*int32)(unsafe.Add(a, uint32(e)+12))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	t = by
	goto f
at:
	bv = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	t = bw
	goto f
an:
	u = 0
	goto g
ao:
	if e == 0 {
		goto av
	}
	switch aj {
	case 0:
		goto aw
	case 1:
		goto ax
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto ap
av:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	u = 0
	goto g
ax:
	bH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	u = bI
	goto g
aw:
	bF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	u = bG
	goto g
B:
	Fn25572(m, b+172, ao, 1, l3)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	k = Fn26805(m, 0, 8998691, l3)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = Fn26792(m, k, 8998743, k, l3)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b)+172))
	ap = Fn26792(m, k, bU, 0, l3)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)))
	if k == 0 {
		G = F
		l = ap
		goto C
	}
	if F != 2 {
		G = F
		l = ap
		goto C
	}
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = aq
	bW = Fn26792(m, k, 9204158, aq, l3)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l3)))
	G = bY
	l = bW
C:
	if 0 < G {
		goto ay
	}
	ar = b + 168
	as = 0
	if l3 != 0 {
		goto az
	}
aA:
	c = 0
D:
	b3 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < b3 {
		goto b
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if b4 != 6 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 6 < uint32(ax-1) {
		goto b
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 6 < uint32(b5-1) {
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 6 < uint32(b6-1) {
		goto b
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if 6 < uint32(b7-1) {
		goto b
	}
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+141)))
	ay = b8&-121 | ax<<3
	*(*uint16)(unsafe.Add(a, uint32(l0)+141)) = uint16(ay)
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(c)+8)))
	az = ca<<7&1920 | ay&-1985
	*(*uint16)(unsafe.Add(a, uint32(l0)+141)) = uint16(az)
	cb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = cb
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	cd = cc<<11&30720 | az&34751
	*(*uint16)(unsafe.Add(a, uint32(l0)+141)) = uint16(cd)
	*(*uint8)(unsafe.Add(a, uint32(l0)+143)) = uint8(b9)
	ce = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = ce
aB:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aA
	aB = 157
	base.MemoryFill(m, b, aA, aB)
	cf = Fn25546(m, l1, 8424744, b, aB, b+164)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if 0 < ch {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if f <= 7237484 {
		goto aC
	}
	if f <= 7627122 {
		goto aD
	}
	if f == 7627123 {
		goto aE
	}
	if f != 7694452 {
		goto d
	}
	h = 40
c:
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+141)))
	cj = h | ci&65415
	*(*uint16)(unsafe.Add(a, uint32(l0)+141)) = uint16(cj)
d:
	Fn26767(m, l)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	Fn26767(m, k)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+180)))
	if cm == 0 {
		goto y
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn25407(m, cn)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto y
A:
	ao = an
	goto B
aq:
	an = l1 + 19
	goto A
ar:
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	al = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	if al != 0 {
		goto aF
	}
	am = 9355702
aG:
	ao = am
	goto B
aF:
	am = al
	goto aG
ay:
	*(*int32)(unsafe.Add(a, uint32(l3))) = -128
	goto d
az:
	bZ = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bZ {
		c = as
		goto D
	}
	if l != 0 {
		goto aH
	}
	aw = 1
aI:
	*(*int32)(unsafe.Add(a, uint32(l3))) = aw
	goto aA
aH:
	b0 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	at = *(*int32)(unsafe.Add(a, uint32(l)+88))
	if at&-268435456 == -536870912 {
		goto aJ
	}
	av = 0
	I = as
aK:
	if ar != 0 {
		goto aL
	}
aM:
	if I != 0 {
		c = I
		goto D
	}
	aw = 17
	goto aI
aJ:
	au = at & 268435455
	if au != 0 {
		goto aN
	}
	H = 24325656
aO:
	b2 = *(*int32)(unsafe.Add(a, uint32(H)))
	av = b2
	I = H + 4
	goto aK
aN:
	b1 = *(*int32)(unsafe.Add(a, uint32(b0+20)+4))
	H = b1 + au<<2
	goto aO
aL:
	*(*int32)(unsafe.Add(a, uint32(ar))) = av
	goto aM
b:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 3
	goto aB
aE:
	h = 56
	goto c
aP:
	h = 32
	goto c
aQ:
	h = 24
	goto c
aC:
	if f == 6579575 {
		goto aP
	}
	if f == 6649204 {
		goto aQ
	}
	if f != 6910566 {
		goto d
	}
	h = 48
	goto c
aR:
	h = 16
	goto c
aD:
	if f == 7237485 {
		goto aR
	}
	if f == 7239027 {
		h = 8
		goto c
	}
	goto d
ad:
	Fn26767(m, e)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto ae
af:
	Fn26767(m, j)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto z
	goto z
}
func Fn23051(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, L, N, p, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, au, av, aw, ax, y, ay, f, b, z, az, c, aA int32
	var q, r, aB, aC, g, d, aD, A, aE, aF, h, e, aG, B, aH, aI int32
	var aJ, aK, aL, i, s, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, C, a4, j, t, a5, D, a6, a7, a8 int32
	var a9, ba, bb, k, u, bc, bd, E, be, l, v, bf, F, bg, G, bh int32
	var n, w, bi, H, bj, I, bk, o, x, bl, J, bm, bn int32
	K = m.G0
	m.G0 = K - 32
	L = m.G0
	if L < 0 {
		goto o
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < N {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if p == 0 {
		goto p
	}
	switch l1 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	case 4:
		goto u
	case 5:
		goto v
	case 6:
		goto w
	case 7:
		goto x
	case 8:
		goto y
	case 9:
		goto z
	case 10:
		goto A
	case 11:
		goto B
	case 12:
		goto C
	case 13:
		goto D
	case 14:
		goto E
	case 15:
		goto F
	case 16:
		goto G
	case 17:
		goto H
	case 18:
		goto I
	case 19:
		goto J
	case 20:
		goto K
	case 21:
		goto L
	case 22:
		goto M
	case 23:
		goto N
	default:
	}
	switch l1 - 4096 {
	case 0:
		goto O
	case 1:
		goto P
	case 2:
		goto Q
	case 3:
		goto R
	case 4:
		goto S
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 16
a:
	bn = m.G0
	m.G0 = bn + 32
	return l0
o:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto a
O:
	I = base.I32_extend8_s(l2)
	bk = m.G0
	o = bk - 16
	m.G0 = o
	x = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if x == 0 {
		goto d
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(x)+56)))
	if bl == I&255 {
		goto d
	}
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+56)) = uint8(base.B2i32(I != J))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = J
	Fn23046(m, l0, o+12)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
d:
	m.G0 = o + 16
	goto a
S:
	G = base.I32_extend8_s(l2)
	bh = m.G0
	n = bh - 16
	m.G0 = n
	w = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if w == 0 {
		goto e
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(w)+740)))
	if bi == G&255 {
		goto e
	}
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(w)+740)) = uint8(base.B2i32(G != H))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = H
	Fn23046(m, l0, n+12)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
e:
	m.G0 = n + 16
	goto a
R:
	E = base.I32_extend8_s(l2)
	be = m.G0
	l = be - 16
	m.G0 = l
	v = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if v == 0 {
		goto f
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(v)+444)))
	if bf == E&255 {
		goto f
	}
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+444)) = uint8(base.B2i32(E != F))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = F
	Fn23046(m, l0, l+12)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
f:
	m.G0 = l + 16
	goto a
M:
	bb = m.G0
	k = bb - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if u == 0 {
		goto g
	}
	bc = *(*int32)(unsafe.Add(a, uint32(u)+96))
	if l2 == bc {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(u)+96)) = l2
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
	Fn23046(m, l0, k+12)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
g:
	m.G0 = k + 16
	goto a
N:
	Fn23052(m, l0, l2, l3)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	goto a
Q:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+268))
	m.T0[a8].(func(*base.Module, int32, int32))(m, l0, base.I32_extend8_s(l2))
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	goto a
P:
	C = base.I32_extend8_s(l2)
	a4 = m.G0
	j = a4 - 16
	m.G0 = j
	t = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if t == 0 {
		goto h
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+456)))
	if a5 == C&255 {
		goto h
	}
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+456)) = uint8(base.B2i32(C != D))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = D
	Fn23046(m, l0, j+12)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
h:
	m.G0 = j + 16
	goto a
K:
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+460))
	if l2 == a3 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+460)) = l2
	goto a
F:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+260))
	m.T0[a1].(func(*base.Module, int32, int32))(m, l0, l2)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	goto a
E:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+228))
	m.T0[aY].(func(*base.Module, int32, int32))(m, l0, l2)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	goto a
D:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+212))
	m.T0[aV].(func(*base.Module, int32, int32))(m, l0, l2)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	goto a
B:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+140))
	m.T0[aS].(func(*base.Module, int32, int32))(m, l0, l2)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	goto a
A:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+256))
	m.T0[aP].(func(*base.Module, int32, int32))(m, l0, l2)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	goto a
L:
	aL = m.G0
	i = aL - 16
	m.G0 = i
	s = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if s == 0 {
		goto i
	}
	aM = *(*int32)(unsafe.Add(a, uint32(s)+112))
	if l2 == aM {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(s)+112)) = l2
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 0
	Fn23046(m, l0, i+12)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
i:
	m.G0 = i + 16
	goto a
z:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+196))
	m.T0[aJ].(func(*base.Module, int32, int32))(m, l0, l2)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	goto a
H:
	aF = m.G0
	h = aF - 16
	m.G0 = h
	e = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if e == 0 {
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)+104))
	if l2 == aG {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+84))
	if B < 0 {
		goto k
	}
	if l2 <= B {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = l2
k:
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = l2
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	Fn23046(m, l0, h+12)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
j:
	m.G0 = h + 16
	goto a
I:
	aC = m.G0
	g = aC - 16
	m.G0 = g
	d = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if d == 0 {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if l2 == aD {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if A < 0 {
		goto m
	}
	if A <= l2 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = l2
m:
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = l2
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	Fn23046(m, l0, g+12)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
l:
	m.G0 = g + 16
	goto a
G:
	y = 0
	ay = m.G0
	f = ay - 16
	m.G0 = f
	b = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if b == y {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if l2 != y {
		goto T
	}
	c = -1
	if z != c {
		q = c
		r = c
		goto n
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aA == -1 {
		goto c
	}
	q = c
	r = c
n:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	Fn23046(m, l0, f+12)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
c:
	m.G0 = f + 16
	goto a
y:
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	at = *(*int32)(unsafe.Add(a, uint32(as)+120))
	m.T0[at].(func(*base.Module, int32, int32))(m, l0, l2)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+116))
	m.T0[aw].(func(*base.Module, int32, int32))(m, l0, l2)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	goto a
x:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+120))
	m.T0[aq].(func(*base.Module, int32, int32))(m, l0, l2)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	goto a
w:
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	an = *(*int32)(unsafe.Add(a, uint32(am)+116))
	m.T0[an].(func(*base.Module, int32, int32))(m, l0, l2)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	goto a
v:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+112))
	m.T0[ah].(func(*base.Module, int32, int32))(m, l0, l2)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+108))
	m.T0[ak].(func(*base.Module, int32, int32))(m, l0, l2)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	goto a
u:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+112))
	m.T0[ae].(func(*base.Module, int32, int32))(m, l0, l2)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	goto a
t:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+108))
	m.T0[ab].(func(*base.Module, int32, int32))(m, l0, l2)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	goto a
s:
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+264))
	m.T0[Y].(func(*base.Module, int32, int32))(m, l0, base.B2i32(l2 != 0))
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	goto a
r:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+104))
	m.T0[V].(func(*base.Module, int32, int32))(m, l0, base.B2i32(l2 != 0))
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	goto a
q:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+92))
	m.T0[S].(func(*base.Module, int32, int32))(m, l0, base.B2i32(l2 != 0))
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	goto a
J:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+96))
	m.T0[P].(func(*base.Module, int32, int32))(m, l0, base.B2i32(l2 != 0))
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		goto a
	}
b:
	return 0
T:
	if z != -1 {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if az != -1 {
		goto c
	}
	q = 1
	r = 6
	goto n
}
func Fn23142(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var z, aY, b, aZ, i, u, a0, a1, a2, a3, a4, V, a5, W, a6, a7 int32
	var a8, a9, ba, bb, X, Y, bc, Z, q, c, bd, be, r, d, bf, A int32
	var s, bg, bh, bi, aa, bj, ab, ac, bk, bl, bm, bn, bo, bp, B, bq int32
	var C, D, br, ad, E, k, ae, bs, bt, F, af, bu, ag, bv, ah, G int32
	var bw, H, bx, I, J, by, ai, K, l, aj, bz, bA, L, ak, bB, al int32
	var bC, am, N, bD, bE, O, an, bF, ao, v, j, e, bG, ap, bH, bI int32
	var bJ, bK, P, aq, ar, bL, as, at, bM, bN, au, av, bO, aw, bP, bQ int32
	var ax, ay, w, az, aA, Q, aB, n, x, o, aC, aD, R, S, bR, aE int32
	var bS, T, aF, aG, bT, aH, p, t, aI, g, h, aJ, aK, aL, aM, aN int32
	var aO, aP, f, aQ, aR, bU, bV, aS, aT, aU, bW, aV, aW, bX, bY, y int32
	var bZ, b0, U, aX, b1 int32
	_, _, _, _, _, _, _, _, _, _, _, _, _ = a6, a8, bk, bm, bD, bJ, bM, bP, bR, bS, bU, bX, bZ
	z = 0
	aY = m.G0
	b = aY - 144
	m.G0 = b
	aZ = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(aZ)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24307284
	i = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(i)+3204)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	u = z
m:
	a0 = *(*int32)(unsafe.Add(a, uint32(i)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	a2 = m.T0[a1].(func(*base.Module, int32, int32, int32, int32) int32)(m, i, l2, u, b+12)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 == 1 {
		goto n
	}
o:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	bc = *(*int32)(unsafe.Add(a, uint32(Y)+3204))
	if X < bc {
		goto p
	}
q:
	m.G0 = b + 144
	return
a:
	return
n:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	V = Fn26645(m, b+80, l2, u, a4)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)+3204))
	*(*int32)(unsafe.Add(a, uint32(i)+3204)) = W + 1
	a6 = Fn26655(m, i+4+W<<6, V)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = Fn26647(m, V)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(i)+3204))
	if bb < 50 {
		u = ba + u
		goto m
	}
	goto o
p:
	Z = Y
	q = 0
r:
	c = Fn26640(m, b+80, Z+q<<6+4)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+88))
	r = int32(*(*int16)(unsafe.Add(a, uint32(b)+84)))
	if r < 0 {
		goto s
	}
	d = r >> 5
t:
	if d != 0 {
		goto u
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	B = 0
	bq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if C < B {
		goto v
	}
	D = C >> 5
w:
	if 0 < D {
		goto x
	}
y:
	G = 1
h:
	if G != 0 {
		goto i
	}
c:
	bJ = Fn26686(m, l0, c, 0, d)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	y = q
e:
	bZ = Fn26647(m, c)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	U = y + 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	b1 = *(*int32)(unsafe.Add(a, uint32(aX)+3204))
	if U < b1 {
		Z = aX
		q = U
		goto r
	}
	goto q
z:
	P = *(*int32)(unsafe.Add(a, uint32(j+4)))
	aq = e & 2147483646
	if aq != 64 {
		goto j
	}
	if l4&1 == 0 {
		goto j
	}
	ar = 0
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[145])))
	as = int32(*(*int16)(unsafe.Add(a, uint32(l1)+uint32(_consts[146]))))
	if as < ar {
		goto A
	}
	at = as >> 5
B:
	bM = Fn26686(m, c, l1+4408, ar, at)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	av = int32(*(*int8)(unsafe.Add(a, uint32(au)+102)))
	if av <= 0 {
		goto d
	}
	bO = int32(*(*int8)(unsafe.Add(a, uint32(au)+86)))
	aw = av
C:
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(bO)
	bP = Fn26628(m, c, b+12, 0, 1)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	ax = aw - 1
	if ax != 0 {
		aw = ax
		goto C
	}
d:
	aU = 0
	bW = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aV = int32(*(*int16)(unsafe.Add(a, uint32(b)+84)))
	if aV < aU {
		goto D
	}
	aW = aV >> 5
E:
	bX = Fn26686(m, l0, c, aU, aW)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	y = q
	goto e
F:
	if 2 <= d {
		goto G
	}
H:
	v = 0
I:
	if v == 86 {
		goto c
	}
	j = v<<4 + 23892608
	e = v
J:
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if s != bG {
		goto K
	}
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(j+16))))
	if bH == s {
		goto L
	}
M:
	if 0 <= e {
		goto z
	}
	goto c
i:
	bD = Fn26686(m, l0, c, 0, d)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	y = q
	goto e
N:
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	H = 0
	bx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if I < H {
		goto O
	}
	J = I >> 5
P:
	if 0 < J {
		goto Q
	}
R:
	N = 1
k:
	if N == 0 {
		goto F
	}
	goto i
s:
	d = be
	goto t
u:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if r&2 != 0 {
		goto S
	}
	A = bf
T:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	if s != 39 {
		goto N
	}
	bg = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(bg)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 24307284
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	Fn23134(m, bh, b+12, b+76)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	aa = 0
	bj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ab = int32(*(*int16)(unsafe.Add(a, uint32(b)+16)))
	if ab < aa {
		goto U
	}
	ac = ab >> 5
V:
	bk = Fn26686(m, l0, b+12, aa, ac)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = Fn26647(m, b+12)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+76))
	y = bo
	goto e
S:
	A = b + 86
	goto T
U:
	ac = bj
	goto V
v:
	D = bq
	goto w
x:
	br = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if C&2 != 0 {
		goto W
	}
	ad = br
X:
	E = ad
	k = bp + 20
	ae = D
Y:
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	switch bs - 32 {
	case 0, 2, 7, 12, 13, 26, 60:
		goto Z
	default:
	}
	bt = *(*int32)(unsafe.Add(a, uint32(k-8)))
	F = int32(*(*int16)(unsafe.Add(a, uint32(k-12))))
	if F < 0 {
		goto aa
	}
	af = F >> 5
ab:
	if af == 0 {
		G = B
		goto h
	}
	bu = *(*int32)(unsafe.Add(a, uint32(k)))
	if F&2 != 0 {
		goto ac
	}
	ag = bu
ad:
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(ag))))
	if bv != 46 {
		G = B
		goto h
	}
Z:
	ah = ae - 1
	if ah != 0 {
		E = E + 2
		k = k - -64
		ae = ah
		goto Y
	}
	goto y
W:
	ad = c + 6
	goto X
aa:
	af = bt
	goto ab
ac:
	ag = k - 10
	goto ad
O:
	J = bx
	goto P
Q:
	by = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if I&2 != 0 {
		goto ae
	}
	ai = by
af:
	K = ai
	l = bw + 20
	aj = J
ag:
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	switch bz - 32 {
	case 0, 2, 7, 12, 13, 26, 60:
		goto ah
	default:
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l-8)))
	L = int32(*(*int16)(unsafe.Add(a, uint32(l-12))))
	if L < 0 {
		goto ai
	}
	ak = L >> 5
aj:
	if ak == 0 {
		N = H
		goto k
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l)))
	if L&2 != 0 {
		goto ak
	}
	al = bB
al:
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	if bC != 46 {
		N = H
		goto k
	}
ah:
	am = aj - 1
	if am != 0 {
		K = K + 2
		l = l - -64
		aj = am
		goto ag
	}
	goto R
ae:
	ai = c + 6
	goto af
ai:
	ak = bA
	goto aj
ak:
	al = l - 10
	goto al
G:
	O = A + 2
	an = d - 1
am:
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	if s != bF {
		goto c
	}
	ao = an - 1
	if ao != 0 {
		O = O + 2
		an = ao
		goto am
	}
	goto H
K:
	ap = e + 1
	if ap != 86 {
		j = j + 16
		e = ap
		goto J
	}
	goto c
L:
	bI = int32(*(*int16)(unsafe.Add(a, uint32(j+26))))
	if bI <= d {
		v = e + 1
		goto I
	}
	goto M
j:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	w = *(*int32)(unsafe.Add(a, uint32(ay+P<<2+8)))
	if w == 0 {
		goto d
	}
	az = 3
	aA = P + ay
	Q = int32(*(*int8)(unsafe.Add(a, uint32(aA+88))))
	if Q <= az {
		goto an
	}
	aB = Q
ao:
	n = int32(*(*int8)(unsafe.Add(a, uint32(aA+72))))
	x = n & 255
	if x == 69 {
		goto ap
	}
	o = Q
aq:
	aC = e - 56
	aD = base.B2i32(e == 63) | base.B2i32(uint32(aC) < 7) | base.B2i32(aq == 64)
	if aD != 0 {
		goto ar
	}
	R = o
as:
	if aD != 0 {
		p = R
		goto f
	}
	if l3 == 0 {
		p = R
		goto f
	}
	switch x - 99 {
	case 0, 2:
		p = o
		goto f
	default:
	}
	S = int32(*(*int16)(unsafe.Add(a, uint32(j+8))))
	bR = base.B2i32(S <= 0)
	if S <= 0 {
		goto at
	}
	aE = o
au:
	bS = base.B2i32(0 < w)
	if 0 < w {
		goto av
	}
	T = o
aw:
	if S <= 0 {
		goto ax
	}
	aF = d
ay:
	if 0 < w {
		goto az
	}
	aG = aF
aA:
	bT = int32(*(*int8)(unsafe.Add(a, uint32(P+(l3+84)))))
	if o != bT {
		goto aB
	}
	aH = d
aC:
	p = aH
f:
	if 4294967288 < uint32(e-63) {
		goto g
	}
	if 4294967286 < uint32(e-27) {
		goto g
	}
	if 4294967281 < uint32(e-43) {
		goto g
	}
	if uint32(e-10) < 4294967289 {
		goto aD
	}
	if n == 89 {
		t = n
		goto l
	}
g:
	t = s
l:
	if t&65535 == 69 {
		goto aE
	}
	aI = t
aF:
	if p < 3 {
		goto aG
	}
	g = t
aH:
	if 6 < uint32(aC) {
		goto aI
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+uint32(_consts[147]))))
	if h == 0 {
		goto aJ
	}
	if l4&2 != 0 {
		goto aK
	}
	if n&65535 == h {
		goto aL
	}
	if n == 104 {
		goto aM
	}
aN:
	switch x - 72 {
	case 0:
		goto aO
	case 1, 2:
		f = g
		goto b
	case 3:
		goto aP
	default:
	}
	if x == 107 {
		goto aQ
	}
	f = g
b:
	if r&1 != 0 {
		goto aR
	}
	aQ = r & 30
aS:
	*(*uint16)(unsafe.Add(a, uint32(b)+84)) = uint16(aQ)
	if p <= 0 {
		goto d
	}
	aR = p + 1
aT:
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(f)
	bU = Fn26628(m, c, b+12, 0, 1)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	aS = 1
	aT = aR - aS
	if uint32(aS) < uint32(aT) {
		aR = aT
		goto aT
	}
	goto d
A:
	at = bL
	goto B
an:
	aB = az
	goto ao
ap:
	o = aB
	goto aq
ar:
	R = d
	goto as
at:
	aE = d
	goto au
av:
	T = aE
	goto aw
ax:
	aF = T
	goto ay
az:
	aG = T
	goto aA
aB:
	aH = aG
	goto aC
aD:
	t = n
	goto l
aE:
	aI = 101
	goto aF
aG:
	g = aI
	goto aH
aI:
	f = g
	goto b
aJ:
	f = g
	goto b
aK:
	f = h
	goto b
aL:
	f = h
	goto b
aM:
	aJ = 75
	if h == aJ {
		f = aJ
		goto b
	}
	goto aN
aP:
	aO = 104
	if h == aO {
		goto aU
	}
	aP = g
aV:
	f = aP
	goto b
aQ:
	aM = 72
	if h == aM {
		goto aW
	}
	aN = g
aX:
	f = aN
	goto b
aO:
	aK = 107
	if h == aK {
		goto aY
	}
	aL = g
aZ:
	f = aL
	goto b
aY:
	aL = aK
	goto aZ
aW:
	aN = aM
	goto aX
aU:
	aP = aO
	goto aV
aR:
	aQ = 2
	goto aS
D:
	aW = bW
	goto E
}
func Fn24784(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var d, aL, g, aM, b, aN, aO, aP, V, W, X, aQ, aR, f, aS, aT int32
	var aU, aV, Y, aW, Z, x, y, j, z, aX, aa, aY, o, aZ, a0, a1 int32
	var a2, ab, ac, ad, a3, a4, a5, a6, a7, ae, a8, A, a9, B, af, ag int32
	var ah, C, D, E, ai, aj, ba, ak, al, am, an, r, F, ao, bb, bc int32
	var bd, be, bf, ap, aq, bg, bh, ar, bi, bj, bk, bl, p, q, bm, c int32
	var bn, as, bo, bp, at, bq, br, k, bs, au, av, bt, G, bu, bv, bw int32
	var bx, by, bz, bA, bB, bC, aw, i, bD, bE, bF, bG, ax, bH, ay, bI int32
	var bJ, bK, bL, az, bM, bN, bO, bP, bQ, bR, bS, aA, bT, bU, bV, bW int32
	var bX, s, aB, aC, H, bY, bZ, b0, b1, l, I, b2, b3, b4, h, b5 int32
	var aD, t, e, n, J, b6, K, b7, b8, b9, u, ca, aE, aF, L, cb int32
	var cc, cd, v, ce, aG, aH, N, cf, cg, ch, w, ci, aI, cj, ck, cl int32
	var O, P, aJ, cm, cn, co, Q, R, cp, S, aK, cq, cr, T, cs, ct int32
	var U int32
	_, _, _, _, _, _ = a5, bg, bi, bk, cq, cs
	d = 0
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = m.G0
	b = aM - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l5))) = d
	Fn26629(m, l4)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < aO {
		U = d
		goto f
	}
	if l3 == 0 {
		goto p
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)+40))
	W = l3 << 30 >> 31 & 3
	if l3&4 != 0 {
		goto q
	}
	X = W
r:
	aQ = *(*int32)(unsafe.Add(a, uint32(V)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+60))
	f = m.T0[aR].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, V, l1, l2, X, l6)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < aT {
		U = d
		goto f
	}
	aU = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+84)) = uint16(aU)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 24307284
	if f == 0 {
		p = d
		q = d
		goto c
	}
	aV = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(aV)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24307284
	Y = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if Y == 0 {
		goto s
	}
	aW = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	Z = aW
t:
	if Z <= 0 {
		goto u
	}
	x = d
	y = d
	j = 0
	z = d
v:
	aX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aa = Fn27009(m, aX, j)
	a = m.M
	if aa == 0 {
		goto w
	}
	aY = *(*int32)(unsafe.Add(a, uint32(aa)+68))
	o = aY
x:
	if x < o {
		goto y
	}
	ag = x
	ah = z
z:
	C = ag
	D = y
	E = ah
A:
	ai = j + 1
	aj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aj == 0 {
		goto B
	}
	ba = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	ak = ba
C:
	if ai < ak {
		x = C
		y = D
		j = ai
		z = E
		goto v
	}
	al = C
	am = D
	an = E
D:
	r = al
	F = an
	ao = base.B2i32(am&255 != 0)
E:
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	m.T0[bc].(func(*base.Module, int32))(m, f)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(l6)))
	if be <= 0 {
		goto F
	}
	ar = d
G:
	bi = Fn26647(m, b+16)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	T = ar
g:
	cs = Fn26647(m, b+80)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	U = T
f:
	m.G0 = b + 144
	return U
a:
	return 0
c:
	bm = m.G0
	c = bm - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(c))) = 23939332
	Fn26494(m, 25704980)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	as = g + 200
	Fn24820(m, as, l1, l2, c, l6)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, _consts[148]))
	Fn27779(m, bp)
	a = m.M
	at = 0
	bq = *(*int32)(unsafe.Add(a, uint32(l6)))
	if at < bq {
		l = at
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	if k != 0 {
		goto H
	}
I:
	Fn26494(m, 25704980)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+232)))
	if bC != 0 {
		goto d
	}
	aw = 0
	i = Fn24708(m, 1, aw, aw, l6)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l6)))
	if bE <= 0 {
		goto J
	}
	if i == 0 {
		goto d
	}
e:
	bN = *(*int32)(unsafe.Add(a, uint32(i)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	m.T0[bO].(func(*base.Module, int32))(m, i)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < bQ {
		goto d
	}
	bR = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+232)) = uint8(bR)
d:
	bS = *(*int32)(unsafe.Add(a, _consts[148]))
	Fn27779(m, bS)
	a = m.M
	aA = 0
	bT = *(*int32)(unsafe.Add(a, uint32(l6)))
	if aA < bT {
		l = aA
		goto b
	}
	Fn26494(m, 25704980)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	Fn24820(m, as, l1, l2, c, l6)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, _consts[148]))
	Fn27779(m, bW)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	aB = 0
	if aB < bX {
		goto K
	}
	aC = aB
L:
	if aC == 0 {
		goto M
	}
	H = Fn25405(m, 4)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if H != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = 7
	bZ = *(*int32)(unsafe.Add(a, uint32(s)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	m.T0[b0].(func(*base.Module, int32))(m, s)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
O:
	l = 0
b:
	*(*int32)(unsafe.Add(a, uint32(c))) = 23939332
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if I == 0 {
		h = l
		goto h
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(I)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	m.T0[b3].(func(*base.Module, int32))(m, I)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	h = l
h:
	m.G0 = c + 16
	b5 = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < b5 {
		T = d
		goto g
	}
	if h != 0 {
		goto P
	}
	S = p
	aK = q
Q:
	if 0 < S {
		goto R
	}
i:
	T = S
	goto g
p:
	aP = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+84)) = uint16(aP)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 24307284
	p = d
	q = d
	goto c
q:
	X = W | 24
	goto r
s:
	Z = 0
	goto t
u:
	r = d
	F = d
	ao = 0
	goto E
w:
	o = 0
	goto x
y:
	aZ = Fn24812(m, f, j, b+80)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ != 0 {
		goto j
	}
	a1 = Fn24813(m, f, j, b+16)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 == 0 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g)+40))
	ac = *(*int32)(unsafe.Add(a, uint32(g)+236))
	if ac != 0 {
		goto S
	}
	ad = 9355702
T:
	a3 = *(*int32)(unsafe.Add(a, uint32(ab)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+32))
	a5 = m.T0[a4].(func(*base.Module, int32, int32, int32, int32) int32)(m, ab, b+16, ad, b+80)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
j:
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ae = Fn27009(m, a7, j)
	a = m.M
	if ae == 0 {
		goto U
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(ae)))
	A = a8
V:
	a9 = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < a9 {
		goto W
	}
	if base.I32_popcnt(A) != 1 {
		goto X
	}
	B = 1
	switch base.I32_ctz(A) - B {
	case 0, 3:
		C = o
		D = B
		E = B
		goto A
	case 1, 4:
		goto Y
	default:
	}
X:
	af = 0
Z:
	ag = o
	ah = af
	goto z
S:
	ad = ac
	goto T
U:
	A = 0
	goto V
W:
	al = o
	am = y
	an = z
	goto D
Y:
	af = 2
	goto Z
B:
	ak = 0
	goto C
aa:
	bk = Fn26647(m, b+16)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	p = r
	q = F
	goto c
F:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ap = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if ap < 0 {
		goto ab
	}
	aq = ap >> 5
ac:
	if (base.B2i32(r != aq-l2)|ao)&1 != 0 {
		goto aa
	}
	bg = Fn26641(m, l4, b+80, 0)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = F
	ar = r
	goto G
ab:
	aq = bf
	goto ac
H:
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	au = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if au < 0 {
		goto ad
	}
	av = au >> 5
ae:
	if br != av-l2 {
		goto af
	}
ag:
	G = Fn25405(m, 4)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if G != 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = 7
	bv = *(*int32)(unsafe.Add(a, uint32(k)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	m.T0[bw].(func(*base.Module, int32))(m, k)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto O
ai:
	by = *(*int32)(unsafe.Add(a, uint32(k)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+4))
	m.T0[bz].(func(*base.Module, int32))(m, k)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto I
ad:
	av = bs
	goto ae
af:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(g)+232)))
	if bt == 0 {
		goto ai
	}
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(G))) = k
	l = G
	goto b
J:
	bF = *(*int32)(unsafe.Add(a, uint32(i)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+28))
	ax = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, i, l6)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if ax == 0 {
		goto e
	}
	ay = ax
aj:
	bI = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < bI {
		goto e
	}
	Fn24769(m, g, ay)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(i)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+28))
	az = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, i, l6)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if az != 0 {
		ay = az
		goto aj
	}
	goto e
K:
	aC = s
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(c))) = 23939332
	h = 0
	goto h
N:
	*(*int32)(unsafe.Add(a, uint32(H))) = s
	l = H
	goto b
P:
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	if aD == 0 {
		Q = p
		R = q
		goto k
	}
	t = p
	e = 0
	n = aD
	J = q
ak:
	b6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if e < b6 {
		goto al
	}
	cm = *(*int32)(unsafe.Add(a, uint32(n)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	m.T0[cn].(func(*base.Module, int32))(m, n)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	Q = t
	R = J
k:
	Fn24872(m, h)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	S = Q
	aK = R
	goto Q
al:
	K = 0
	if e < K {
		u = K
		goto l
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if b7 <= e {
		u = K
		goto l
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8+e<<2)))
	u = b9
l:
	if u != 0 {
		goto am
	}
	aE = -1
an:
	if t <= aE {
		goto ao
	}
	O = t
	P = J
ap:
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if aJ != 0 {
		t = O
		e = e + 1
		n = aJ
		J = P
		goto ak
	}
	Q = O
	R = P
	goto k
am:
	ca = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aE = ca
	goto an
ao:
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	L = 0
	if e < L {
		v = L
		goto m
	}
	cb = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if cb <= e {
		v = L
		goto m
	}
	cc = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(cc+e<<2)))
	v = cd
m:
	if v != 0 {
		goto aq
	}
	aG = -1
ar:
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	N = 0
	if e < N {
		w = N
		goto n
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if cf <= e {
		w = N
		goto n
	}
	cg = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(cg+e<<2)))
	w = ch
n:
	if w == 0 {
		goto o
	}
	ci = *(*int32)(unsafe.Add(a, uint32(w)))
	aI = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	if aI == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aI
	Fn26639(m, b+80, 1, b+16, -1)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ck
as:
	O = aG
	P = 0
	goto ap
aq:
	ce = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aG = ce
	goto ar
o:
	Fn26629(m, b+80)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto as
R:
	*(*int32)(unsafe.Add(a, uint32(l5))) = aK
	cq = Fn26641(m, l4, b+80, 0)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn25086(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var cx, W, b, aG, a0, X, P, a1, a2, a3, A, Y, Z, j, a4, a5 int32
	var a6, cy, a7, aa, r, a8, cz, cA, a9, ba, cB, bb, aH, ab, c, ac int32
	var bc, cC, aI, ad, bd, B, Q, ae, af, k, be, bf, bg, cD, bh, ag int32
	var s, bi, cE, cF, bj, bk, cG, bl, aJ, C, bm, ah, bn, cH, bo, R int32
	var cI, aK, cJ, l, cK, ai, cL, d, aj, bp, bq, ak, br, D, al, am int32
	var n, bs, bt, bu, cM, bv, an, t, bw, cN, cO, bx, by, cP, bz, aL int32
	var ao, e, aM, f, cQ, cR, bA, E, cS, cT, cU, cV, cW, cX, cY, ap int32
	var S, cZ, aN, c0, F, c1, c2, bB, G, c3, c4, H, c5, c6, c7, c8 int32
	var c9, da, aq, db, u, bC, bD, dc, dd, de, df, bE, bF, bG, bH, bI int32
	var dg, T, aO, v, aP, dh, di, bJ, bK, aQ, bL, ar, bM, I, as, at int32
	var o, bN, bO, bP, dj, bQ, au, w, bR, dk, dl, bS, bT, dm, bU, aR int32
	var av, g, h, dn, do, bV, J, dp, dq, dr, ds, dt, du, dv, aw, U int32
	var dw, aS, dx, K, dy, dz, bW, L, dA, dB, N, dC, dD, dE, dF, dG int32
	var dH, ax, dI, x, bX, bY, dJ, dK, dL, dM, bZ, b0, b1, b2, b3, dN int32
	var V, ay, dO, dP, b4, dQ, b5, b6, dR, dS, dT, dU, dV, dW, b7, b8 int32
	var az, b9, aT, ca, dX, dY, cb, cc, dZ, cd, aA, ce, O, aB, aC, p int32
	var cf, cg, ch, d0, ci, aD, y, cj, d1, d2, ck, cl, d3, cm, aU, aE int32
	var cn, aV, aF, d4, aW, aX, d5, aY, co, q, cp, cq, cr, z, aZ, cs int32
	var d6, ct, d7, cu, cv, cw, i int32
	_, _, _ = dh, dO, dX
	cx = m.G0
	W = cx - 16
	m.G0 = W
	b = l0 + 380
n:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	switch aG - 1 {
	case 0:
		goto N
	case 1:
		goto O
	default:
	}
	if 3 <= aG {
		goto P
	}
	if aG != 0 {
		goto B
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = ct
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	if ct == d7 {
		goto Q
	}
	cu = 2
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = cu
	goto n
S:
	m.G0 = W + 16
	return i
a:
	goto S
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = cw
	goto n
O:
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	if cc == dZ {
		cw = 1
		goto C
	}
	cd = cc - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = cd
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	ce = int32(*(*int8)(unsafe.Add(a, uint32(aA+cd))))
	O = ce & 255
	if 0 <= ce {
		i = O
		goto a
	}
	if O&192 != 128 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)))
	if aB <= 0 {
		goto b
	}
	aC = aB - 1
	p = int32(*(*uint8)(unsafe.Add(a, uint32(aA+aC))))
	if uint32((p+62)&255) <= 50 {
		goto T
	}
	if aC <= 0 {
		goto b
	}
	if -65 < base.I32_extend8_s(p) {
		goto b
	}
	ci = O & 63
	aD = aB - 2
	y = int32(*(*uint8)(unsafe.Add(a, uint32(aA+aD))))
	if uint32((y+32)&255) <= 20 {
		goto U
	}
	if aD <= 0 {
		goto b
	}
	if -65 < base.I32_extend8_s(y) {
		goto b
	}
	ck = aB - 3
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(aA+ck))))
	if 4 < uint32((cl+16)&255) {
		goto b
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(y)>>4))+uint32(_consts[149]))))
	cm = cl & 7
	if int32(uint32(d3)>>(uint(cm)%32))&1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ck
	aU = y<<12&258048 | cm<<18 | (p<<6&4032 | ci)
D:
	aE = aU
o:
	i = aE
	goto a
N:
	a0 = -1
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	if X == 0 {
		i = a0
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	a1 = int32(*(*int8)(unsafe.Add(a, uint32(P+X-1))))
	if 0 <= a1 {
		goto V
	}
	a2 = X - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = a2
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(P+a2))))
	A = a3 & 255
	if a3 < 0 {
		goto W
	}
	c = A
X:
	if c < 65536 {
		goto Y
	}
	ac = (int32(uint32(c)>>10) + 55232) & 65535
Z:
	if ac < 768 {
		goto aa
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ac)>>5))+uint32(_consts[150]))))
	if bc == 0 {
		goto ab
	}
	cC = *(*int32)(unsafe.Add(a, uint32(bc<<2)+uint32(_consts[151])))
	if int32(uint32(cC)>>(uint(ac)%32))&1 == 0 {
		goto ac
	}
	if c&2096897 == 3841 {
		goto E
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)))
	if aI == 0 {
		goto ad
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	bd = int32(*(*int8)(unsafe.Add(a, uint32(ad+aI-1))))
	if 0 <= bd {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = aI - 1
	B = W + 12
	Q = bd & 255
	if Q&192 != 128 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(B)))
	if ae <= 0 {
		goto c
	}
	af = ae - 1
	k = int32(*(*uint8)(unsafe.Add(a, uint32(ad+af))))
	if uint32((k+62)&255) <= 50 {
		goto af
	}
	if af <= 0 {
		goto c
	}
	if -65 < base.I32_extend8_s(k) {
		goto c
	}
	bh = Q & 63
	ag = ae - 2
	s = int32(*(*uint8)(unsafe.Add(a, uint32(ad+ag))))
	if uint32((s+32)&255) <= 20 {
		goto ag
	}
	if ag <= 0 {
		goto c
	}
	if -65 < base.I32_extend8_s(s) {
		goto c
	}
	bj = ae - 3
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(ad+bj))))
	if 4 < uint32((bk+16)&255) {
		goto c
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(s)>>4))+uint32(_consts[149]))))
	bl = bk & 7
	if int32(uint32(cG)>>(uint(bl)%32))&1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bj
	aJ = s<<12&258048 | bl<<18 | (k<<6&4032 | bh)
F:
	C = aJ
p:
	bm = 65535
	if bm < C {
		goto ah
	}
	ah = C
ai:
	if 192 <= ah {
		goto aj
	}
ak:
	i = c
	goto a
V:
	*(*int32)(unsafe.Add(a, uint32(b))) = X - 1
	i = a1
	goto a
W:
	if A&192 != 128 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	if Y <= 0 {
		goto d
	}
	Z = Y - 1
	j = int32(*(*uint8)(unsafe.Add(a, uint32(P+Z))))
	if uint32((j+62)&255) <= 50 {
		goto al
	}
	if Z <= 0 {
		goto d
	}
	if -65 < base.I32_extend8_s(j) {
		goto d
	}
	a7 = A & 63
	aa = Y - 2
	r = int32(*(*uint8)(unsafe.Add(a, uint32(P+aa))))
	if uint32((r+32)&255) <= 20 {
		goto am
	}
	if aa <= 0 {
		goto d
	}
	if -65 < base.I32_extend8_s(r) {
		goto d
	}
	a9 = Y - 3
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(P+a9))))
	if 4 < uint32((ba+16)&255) {
		goto d
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(r)>>4))+uint32(_consts[149]))))
	bb = ba & 7
	if int32(uint32(cB)>>(uint(bb)%32))&1 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = a9
	aH = r<<12&258048 | bb<<18 | (j<<6&4032 | a7)
G:
	ab = aH
q:
	c = ab
	goto X
an:
	aH = 65533
	goto G
d:
	goto an
al:
	if uint32(j) <= 223 {
		goto ao
	}
	if uint32(j) <= 239 {
		goto ap
	}
	a5 = j & 7
	a6 = int32(uint32(A)>>4)&11 + 24328617
aq:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if int32(uint32(cy)>>(uint(a5)%32))&1 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	ab = 65533
	goto q
ao:
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	ab = A&63 | j<<6 - 12288
	goto q
ap:
	a4 = 5
	a5 = int32(uint32(A)>>(uint(a4)%32)) & a4
	a6 = j&15 + 9209741
	goto aq
am:
	if uint32(r) <= 239 {
		goto ar
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>4))+uint32(_consts[149]))))
	if int32(uint32(cA)>>(uint(r&7)%32))&1 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	ab = 65533
	goto q
ar:
	a8 = r & 15
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+uint32(_consts[152]))))
	if int32(uint32(cz)>>(uint(int32(uint32(j)>>5))%32))&1 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	aH = j<<6&4032 | a8<<12 | a7
	goto G
Y:
	ac = c
	goto Z
aa:
	i = c
	goto a
ab:
	i = c
	goto a
ac:
	i = c
	goto a
h:
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = R + cI
	aK = 0
	cJ = m.G0
	l = cJ + -64
	m.G0 = l
	cK = *(*int32)(unsafe.Add(a, uint32(l1)))
	if cK <= aK {
		goto as
	}
	cb = aK
at:
	m.G0 = l - -64
	if cb != 0 {
		goto n
	}
	i = a0
	goto a
E:
	if uint32(c) < 55296 {
		R = 3
		goto h
	}
	if uint32(c-1114112) < 4293910528 {
		R = 0
		goto h
	}
	if uint32(c) < 65536 {
		goto au
	}
	bo = 4
av:
	R = bo
	goto h
ad:
	i = c
	goto a
ae:
	i = c
	goto a
aw:
	cH = *(*int32)(unsafe.Add(a, uint32(bn<<2)+uint32(_consts[153])))
	if int32(uint32(cH)>>(uint(ah)%32))&1 == 0 {
		goto ax
	}
	if uint32(c) < 128 {
		R = 1
		goto h
	}
	if 2048 <= uint32(c) {
		goto E
	}
	R = 2
	goto h
ay:
	aJ = 65533
	goto F
c:
	goto ay
af:
	if uint32(k) <= 223 {
		goto az
	}
	if uint32(k) <= 239 {
		goto aA
	}
	bf = k & 7
	bg = int32(uint32(Q)>>4)&11 + 24328617
aB:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if int32(uint32(cD)>>(uint(bf)%32))&1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = af
	C = 65533
	goto p
az:
	*(*int32)(unsafe.Add(a, uint32(B))) = af
	C = Q&63 | k<<6 - 12288
	goto p
aA:
	be = 5
	bf = int32(uint32(Q)>>(uint(be)%32)) & be
	bg = k&15 + 9209741
	goto aB
ag:
	if uint32(s) <= 239 {
		goto aC
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>4))+uint32(_consts[149]))))
	if int32(uint32(cF)>>(uint(s&7)%32))&1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ag
	C = 65533
	goto p
aC:
	bi = s & 15
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+uint32(_consts[152]))))
	if int32(uint32(cE)>>(uint(int32(uint32(k)>>5))%32))&1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ag
	aJ = k<<6&4032 | bi<<12 | bh
	goto F
ah:
	ah = (int32(uint32(C)>>10) + 55232) & bm
	goto ai
aj:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ah)>>5))+uint32(_consts[154]))))
	if bn != 0 {
		goto aw
	}
	goto ak
ax:
	i = c
	goto a
au:
	bo = 3
	goto av
as:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	cL = 2
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(cL)
	*(*int32)(unsafe.Add(a, uint32(l))) = 24307284
	d = l0 + 380
	aj = ai
	bp = aK
aD:
	bq = aj - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = bq
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	br = int32(*(*int8)(unsafe.Add(a, uint32(ak+bq))))
	D = br & 255
	if br < 0 {
		goto aE
	}
	e = D
aF:
	aM = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if e < cQ {
		v = aM
		goto r
	}
	if uint32(e) <= 65535 {
		goto aG
	}
aH:
	if e&-1024 != 55296 {
		goto aI
	}
	aN = 1
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+22)))
	if uint32(aN) < uint32(c0) {
		u = aN
		goto l
	}
	F = aN
aJ:
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+30)))
	if uint32(c1) <= uint32(F) {
		T = 0
		goto i
	}
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+26)))
	if uint32(c2) <= uint32(F) {
		u = F
		goto l
	}
	bB = F & 6
	if 3 <= uint32(bB) {
		goto aK
	}
	aO = int32(uint32(bB) >> 1)
H:
	v = aO
r:
	aP = v & 255
	if base.B2i32(aP == 0)&base.B2i32(aj != ai) != 0 {
		aT = aj
		goto s
	}
	dh = Fn26658(m, l, e)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto j
	}
	if aP == 0 {
		goto I
	}
	bJ = bp & 255
	if uint32(bJ) < uint32(aP) {
		goto aL
	}
	bK = 0
aM:
	if bK == 0 {
		goto aN
	}
	if uint32(v) < 256 {
		goto t
	}
J:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if aQ == 0 {
		goto t
	}
	bL = aQ - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = bL
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	bM = int32(*(*int8)(unsafe.Add(a, uint32(ar+bL))))
	I = bM & 255
	if bM < 0 {
		goto aO
	}
	g = I
aP:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	dn = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	if g < dn {
		goto u
	}
	if uint32(g) <= 65535 {
		goto aQ
	}
aR:
	if g&-1024 != 55296 {
		goto aS
	}
	aS = 1
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(h)+22)))
	if uint32(aS) < uint32(dx) {
		x = aS
		goto m
	}
	K = aS
aT:
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(h)+30)))
	if uint32(dy) <= uint32(K) {
		V = 0
		goto k
	}
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(h)+26)))
	if uint32(dz) <= uint32(K) {
		x = K
		goto m
	}
	bW = K & 6
	if 3 <= uint32(bW) {
		goto aU
	}
	ay = int32(uint32(bW) >> 1)
K:
	if ay != 0 {
		goto aV
	}
u:
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
t:
	b4 = 0
	dQ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	b5 = int32(*(*int16)(unsafe.Add(a, uint32(l)+4)))
	if b5 < b4 {
		goto aW
	}
	b6 = b5 >> 5
aX:
	Fn26690(m, l, b6)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto j
	}
	dS = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	Fn25685(m, dS, l, l0+404, l1)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto j
	}
	dU = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < dU {
		ca = b4
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = ai
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = 3
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	*(*int32)(unsafe.Add(a, uint32(l0)+392)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(l0)+412))
	b7 = int32(*(*int16)(unsafe.Add(a, uint32(l0)+408)))
	if b7 < 0 {
		goto aZ
	}
	b8 = b7 >> 5
a0:
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = b8
a1:
	ca = 1
aY:
	dX = Fn26647(m, l)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto j
	}
	cb = ca
	goto at
a2:
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = ai
	*(*int32)(unsafe.Add(a, uint32(l0)+392)) = aT
	goto a1
aE:
	if D&192 != 128 {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if al <= 0 {
		goto e
	}
	am = al - 1
	n = int32(*(*uint8)(unsafe.Add(a, uint32(ak+am))))
	if uint32((n+62)&255) <= 50 {
		goto a3
	}
	if am <= 0 {
		goto e
	}
	if -65 < base.I32_extend8_s(n) {
		goto e
	}
	bv = D & 63
	an = al - 2
	t = int32(*(*uint8)(unsafe.Add(a, uint32(ak+an))))
	if uint32((t+32)&255) <= 20 {
		goto a4
	}
	if an <= 0 {
		goto e
	}
	if -65 < base.I32_extend8_s(t) {
		goto e
	}
	bx = al - 3
	by = int32(*(*uint8)(unsafe.Add(a, uint32(ak+bx))))
	if 4 < uint32((by+16)&255) {
		goto e
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(t)>>4))+uint32(_consts[149]))))
	bz = by & 7
	if int32(uint32(cP)>>(uint(bz)%32))&1 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bx
	aL = t<<12&258048 | bz<<18 | (n<<6&4032 | bv)
L:
	ao = aL
v:
	e = ao
	goto aF
a5:
	aL = 65533
	goto L
e:
	goto a5
a3:
	if uint32(n) <= 223 {
		goto a6
	}
	if uint32(n) <= 239 {
		goto a7
	}
	bt = n & 7
	bu = int32(uint32(D)>>4)&11 + 24328617
a8:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	if int32(uint32(cM)>>(uint(bt)%32))&1 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	ao = 65533
	goto v
a6:
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	ao = D&63 | n<<6 - 12288
	goto v
a7:
	bs = 5
	bt = int32(uint32(D)>>(uint(bs)%32)) & bs
	bu = n&15 + 9209741
	goto a8
a4:
	if uint32(t) <= 239 {
		goto a9
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n)>>4))+uint32(_consts[149]))))
	if int32(uint32(cO)>>(uint(t&7)%32))&1 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	ao = 65533
	goto v
a9:
	bw = t & 15
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+uint32(_consts[152]))))
	if int32(uint32(cN)>>(uint(int32(uint32(n)>>5))%32))&1 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	aL = n<<6&4032 | bw<<12 | bv
	goto L
aG:
	cR = *(*int32)(unsafe.Add(a, uint32(f)+40))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(cR+int32(uint32(e)>>8)))))
	if bA == 0 {
		v = aM
		goto r
	}
	if int32(1)<<(uint(int32(uint32(e)>>5)&7)%32)&bA == 0 {
		v = aM
		goto r
	}
	goto aH
i:
	aO = T
	goto H
l:
	bC = 0
	bD = u & 65535
	dc = int32(*(*uint16)(unsafe.Add(a, uint32(f)+10)))
	if uint32(bD) <= uint32(dc) {
		T = bC
		goto i
	}
	dd = int32(*(*uint16)(unsafe.Add(a, uint32(f)+12)))
	if bD == dd|1 {
		T = bC
		goto i
	}
	de = *(*int32)(unsafe.Add(a, uint32(f)+36))
	df = int32(*(*uint16)(unsafe.Add(a, uint32(f)+22)))
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(f)+26)))
	if uint32(u&65535) < uint32(bE) {
		goto ba
	}
	bF = df + (u - bE)
bb:
	bG = de + bF&65534
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(bG))))
	bI = int32(uint32(bH) >> 8)
	if bH&128 == 0 {
		T = bI
		goto i
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(bG-1))))
	T = dg<<8 | bI
	goto i
aI:
	E = *(*int32)(unsafe.Add(a, uint32(f)+32))
	cS = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if uint32(e) <= 65535 {
		goto bc
	}
	if uint32(e) <= 1114111 {
		goto bd
	}
	cY = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ap = cY - 1
w:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(cS+ap<<1))))
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(f)+22)))
	if uint32(S) < uint32(cZ) {
		u = S
		goto l
	}
	if uint32(S) < 64512 {
		F = S
		goto aJ
	}
	aO = int32(uint32(S)>>1) & 255 * 257
	goto H
bc:
	cT = *(*int32)(unsafe.Add(a, uint32(E)))
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(cT+int32(uint32(e)>>5)&134217726))))
	ap = cU + e&63
	goto w
bd:
	cV = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if !(cV <= e) {
		cX = Fn26316(m, E, e)
		a = m.M
		ap = cX
		goto w
	}
	cW = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ap = cW - 2
	goto w
aK:
	G = *(*int32)(unsafe.Add(a, uint32(f)+32))
	c3 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	c4 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+24)))
	H = e + int32(uint32(F)>>3) - c4
	if uint32(H) <= 65535 {
		goto be
	}
	if uint32(H) <= 1114111 {
		goto bf
	}
	da = *(*int32)(unsafe.Add(a, uint32(G)+12))
	aq = da - 1
x:
	db = int32(*(*uint16)(unsafe.Add(a, uint32(c3+aq<<1))))
	u = db
	goto l
be:
	c5 = *(*int32)(unsafe.Add(a, uint32(G)))
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(c5+int32(uint32(H)>>5)&134217726))))
	aq = c6 + H&63
	goto x
bf:
	c7 = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if !(c7 <= H) {
		c9 = Fn26316(m, G, H)
		a = m.M
		aq = c9
		goto x
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	aq = c8 - 2
	goto x
ba:
	bF = u
	goto bb
s:
	goto a2
j:
	return 0
I:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	b9 = int32(uint32(v) >> 8)
	if b9 == 0 {
		aT = az
		goto s
	}
	if az != 0 {
		aj = az
		bp = b9
		goto aD
	}
	aT = az
	goto s
aL:
	bK = bJ
	goto aM
aN:
	switch v - 33154 {
	case 0, 2:
		goto J
	default:
		goto I
	}
bg:
	goto t
aO:
	if I&192 != 128 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if as <= 0 {
		goto f
	}
	at = as - 1
	o = int32(*(*uint8)(unsafe.Add(a, uint32(ar+at))))
	if uint32((o+62)&255) <= 50 {
		goto bh
	}
	if at <= 0 {
		goto f
	}
	if -65 < base.I32_extend8_s(o) {
		goto f
	}
	bQ = I & 63
	au = as - 2
	w = int32(*(*uint8)(unsafe.Add(a, uint32(ar+au))))
	if uint32((w+32)&255) <= 20 {
		goto bi
	}
	if au <= 0 {
		goto f
	}
	if -65 < base.I32_extend8_s(w) {
		goto f
	}
	bS = as - 3
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(ar+bS))))
	if 4 < uint32((bT+16)&255) {
		goto f
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(w)>>4))+uint32(_consts[149]))))
	bU = bT & 7
	if int32(uint32(dm)>>(uint(bU)%32))&1 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bS
	aR = w<<12&258048 | bU<<18 | (o<<6&4032 | bQ)
M:
	av = aR
y:
	g = av
	goto aP
bj:
	aR = 65533
	goto M
f:
	goto bj
bh:
	if uint32(o) <= 223 {
		goto bk
	}
	if uint32(o) <= 239 {
		goto bl
	}
	bO = o & 7
	bP = int32(uint32(I)>>4)&11 + 24328617
bm:
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	if int32(uint32(dj)>>(uint(bO)%32))&1 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	av = 65533
	goto y
bk:
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	av = I&63 | o<<6 - 12288
	goto y
bl:
	bN = 5
	bO = int32(uint32(I)>>(uint(bN)%32)) & bN
	bP = o&15 + 9209741
	goto bm
bi:
	if uint32(w) <= 239 {
		goto bn
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o)>>4))+uint32(_consts[149]))))
	if int32(uint32(dl)>>(uint(w&7)%32))&1 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	av = 65533
	goto y
bn:
	bR = w & 15
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(bR)+uint32(_consts[152]))))
	if int32(uint32(dk)>>(uint(int32(uint32(o)>>5))%32))&1 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	aR = o<<6&4032 | bR<<12 | bQ
	goto M
aV:
	dO = Fn26658(m, l, g)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto j
	}
	if 255 < uint32(ay) {
		goto J
	}
	goto bg
aQ:
	do = *(*int32)(unsafe.Add(a, uint32(h)+40))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(do+int32(uint32(g)>>8)))))
	if bV == 0 {
		goto u
	}
	if int32(1)<<(uint(int32(uint32(g)>>5)&7)%32)&bV == 0 {
		goto u
	}
	goto aR
k:
	ay = V
	goto K
m:
	bX = 0
	bY = x & 65535
	dJ = int32(*(*uint16)(unsafe.Add(a, uint32(h)+10)))
	if uint32(bY) <= uint32(dJ) {
		V = bX
		goto k
	}
	dK = int32(*(*uint16)(unsafe.Add(a, uint32(h)+12)))
	if bY == dK|1 {
		V = bX
		goto k
	}
	dL = *(*int32)(unsafe.Add(a, uint32(h)+36))
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(h)+22)))
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(h)+26)))
	if uint32(x&65535) < uint32(bZ) {
		goto bo
	}
	b0 = dM + (x - bZ)
bp:
	b1 = dL + b0&65534
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(b1))))
	b3 = int32(uint32(b2) >> 8)
	if b2&128 == 0 {
		V = b3
		goto k
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(b1-1))))
	V = dN<<8 | b3
	goto k
aS:
	J = *(*int32)(unsafe.Add(a, uint32(h)+32))
	dp = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if uint32(g) <= 65535 {
		goto bq
	}
	if uint32(g) <= 1114111 {
		goto br
	}
	dv = *(*int32)(unsafe.Add(a, uint32(J)+12))
	aw = dv - 1
z:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(dp+aw<<1))))
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(h)+22)))
	if uint32(U) < uint32(dw) {
		x = U
		goto m
	}
	if uint32(U) < 64512 {
		K = U
		goto aT
	}
	ay = int32(uint32(U)>>1) & 255 * 257
	goto K
bq:
	dq = *(*int32)(unsafe.Add(a, uint32(J)))
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(dq+int32(uint32(g)>>5)&134217726))))
	aw = dr + g&63
	goto z
br:
	ds = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if !(ds <= g) {
		du = Fn26316(m, J, g)
		a = m.M
		aw = du
		goto z
	}
	dt = *(*int32)(unsafe.Add(a, uint32(J)+12))
	aw = dt - 2
	goto z
aU:
	L = *(*int32)(unsafe.Add(a, uint32(h)+32))
	dA = *(*int32)(unsafe.Add(a, uint32(L)+4))
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(h)+24)))
	N = g + int32(uint32(K)>>3) - dB
	if uint32(N) <= 65535 {
		goto bs
	}
	if uint32(N) <= 1114111 {
		goto bt
	}
	dH = *(*int32)(unsafe.Add(a, uint32(L)+12))
	ax = dH - 1
A:
	dI = int32(*(*uint16)(unsafe.Add(a, uint32(dA+ax<<1))))
	x = dI
	goto m
bs:
	dC = *(*int32)(unsafe.Add(a, uint32(L)))
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(dC+int32(uint32(N)>>5)&134217726))))
	ax = dD + N&63
	goto A
bt:
	dE = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if !(dE <= N) {
		dG = Fn26316(m, L, N)
		a = m.M
		ax = dG
		goto A
	}
	dF = *(*int32)(unsafe.Add(a, uint32(L)+12))
	ax = dF - 2
	goto A
bo:
	b0 = x
	goto bp
aW:
	b6 = dQ
	goto aX
aZ:
	b8 = dW
	goto a0
bu:
	aU = 65533
	goto D
b:
	goto bu
T:
	if uint32(p) <= 223 {
		goto bv
	}
	if uint32(p) <= 239 {
		goto bw
	}
	cg = p & 7
	ch = int32(uint32(O)>>4)&11 + 24328617
bx:
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(ch))))
	if int32(uint32(d0)>>(uint(cg)%32))&1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aC
	aE = 65533
	goto o
bv:
	*(*int32)(unsafe.Add(a, uint32(b))) = aC
	aE = O&63 | p<<6 - 12288
	goto o
bw:
	cf = 5
	cg = int32(uint32(O)>>(uint(cf)%32)) & cf
	ch = p&15 + 9209741
	goto bx
U:
	if uint32(y) <= 239 {
		goto by
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(p)>>4))+uint32(_consts[149]))))
	if int32(uint32(d2)>>(uint(y&7)%32))&1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aD
	aE = 65533
	goto o
by:
	cj = y & 15
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(cj)+uint32(_consts[152]))))
	if int32(uint32(d1)>>(uint(int32(uint32(p)>>5))%32))&1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aD
	aU = p<<6&4032 | cj<<12 | ci
	goto D
B:
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = cv
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = cv
	cw = 1
	goto C
P:
	cn = *(*int32)(unsafe.Add(a, uint32(b)))
	if cn == 0 {
		goto B
	}
	aV = l0 + 404
	aF = cn - 1
	d4 = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	aW = int32(*(*int16)(unsafe.Add(a, uint32(aV)+4)))
	if aW < 0 {
		goto bz
	}
	aX = aW >> 5
bA:
	if uint32(aX) <= uint32(aF) {
		z = 65535
		goto g
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	if aW&2 != 0 {
		goto bB
	}
	aY = d5
bC:
	co = aY + aF<<1
	q = int32(*(*uint16)(unsafe.Add(a, uint32(co))))
	if q&63488 != 55296 {
		z = q
		goto g
	}
	if q&1024 == 0 {
		goto bD
	}
	if aF <= 0 {
		z = q
		goto g
	}
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(co-2))))
	if cr&64512 != 55296 {
		z = q
		goto g
	}
	z = q + cr<<10 - 56613888
g:
	aZ = z
bE:
	if uint32(aZ) < 65536 {
		goto bF
	}
	cs = -2
bG:
	d6 = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = cs + d6
	i = aZ
	goto a
bz:
	aX = d4
	goto bA
bB:
	aY = l0 + 410
	goto bC
bD:
	cp = aF + 1
	if cp == aX {
		z = q
		goto g
	}
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(aY+cp<<1))))
	if cq&64512 != 56320 {
		z = q
		goto g
	}
	aZ = q<<10 + cq - 56613888
	goto bE
bF:
	cs = -1
	goto bG
Q:
	cu = 1
	goto R
}
func Fn25578(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var K, bt, d, bu, L, as, at, au, w, av, N, O, aw, P, bv, bw int32
	var ax, Q, ay, R, S, az, bx, T, U, V, x, W, by, bz, aA, aB int32
	var X, Y, Z, aa, aC, ab, aD, bA, aE, bB, bC, aF, p, bD, bE, bF int32
	var bG, bH, ac, ad, bI, bJ, bK, aG, ae, n, q, r, aH, e, aI, bL int32
	var g, bM, af, bN, y, aJ, aK, bO, bP, ag, bQ, z, aL, aM, bR, A int32
	var ah, aN, bS, aO, bT, bU, bV, bW, aP, bX, bY, aQ, bZ, b0, b1, b2 int32
	var aR, b3, aS, b4, b5, b6, b7, b8, s, b9, ca, c, aT, cb, h, cc int32
	var ai, cd, B, aU, aV, ce, cf, aj, cg, C, aW, aX, ch, aY, ak, D int32
	var ci, cj, aZ, t, ck, al, cl, E, a0, a1, cm, cn, co, a2, cp, cq int32
	var cr, cs, a3, ct, a4, cu, cv, cw, cx, cy, u, cz, cA, a5, cB, i int32
	var cC, am, cD, F, a6, a7, cE, a8, a9, j, b, cF, f, cG, cH, an int32
	var cI, G, ba, bb, cJ, ao, cK, bc, ap, bd, be, cL, bf, cM, cN, bg int32
	var aq, cO, cP, cQ, cR, k, cS, H, cT, cU, cV, cW, cX, o, I, bh int32
	var cY, cZ, ar, c0, J, bi, bj, c1, bk, bl, bm, c2, c3, c4, c5, bn int32
	var c6, c7, c8, c9, bo, da, bp, db, dc, dd, de, df, v, dg, dh, di int32
	var bq, br, bs, l int32
	_, _, _, _, _, _ = bX, b9, cn, cz, c4, dg
	K = 0
	bt = m.G0
	d = bt - 208
	m.G0 = d
	bu = *(*int32)(unsafe.Add(a, uint32(l7)))
	if K < bu {
		l = K
		goto b
	}
	L = 1
	as = 0
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	if at != 0 {
		goto s
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if az <= 0 {
		goto t
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	U = az
	V = as
u:
	x = int32(uint32(U+V) >> 1)
	W = *(*int32)(unsafe.Add(a, uint32(bx+x<<2)))
	if 0 <= W {
		goto v
	}
	bz = *(*int32)(unsafe.Add(a, uint32(T)+12))
	aA = bz + W&2147483647
w:
	aB = Fn27948(m, l2, aA)
	a = m.M
	if aB < 0 {
		goto x
	}
	if aB == 0 {
		Z = x
		aa = T
		goto j
	}
	X = U
	Y = x + 1
y:
	if Y < X {
		U = X
		V = Y
		goto u
	}
	p = 0
c:
	if p == 0 {
		l = L
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l3)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+32))
	bF = m.T0[bE].(func(*base.Module, int32, int32, int32) int32)(m, l3, l6, l7)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < bH {
		goto z
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l6)))
	if ac == 0 {
		l = L
		goto b
	}
	if ac <= 0 {
		goto k
	}
	ad = Fn25405(m, ac*12)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if ad == 0 {
		goto k
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l5)))
	Fn25407(m, bJ)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = ad
	aG = *(*int32)(unsafe.Add(a, uint32(l6)))
	if aG <= 0 {
		bs = aG
		goto l
	}
	ae = l0 + 60
	n = l0 + 4
	q = ad
	r = bF
	aH = K
A:
	e = d + 140
	aI = *(*int32)(unsafe.Add(a, uint32(r)))
	bL = m.G0
	g = bL - 32
	m.G0 = g
	switch aI {
	case 0:
		goto B
	case 1:
		goto C
	default:
	}
	A = base.I32_rem_u_s(aI&16777215, int32(19683))
	ah = 27
	aN = base.I32_div_u_s(A, ah)
	bS = base.I32_rem_u_s(aN, ah)
	aO = 96
	bT = bS | aO
	*(*uint8)(unsafe.Add(a, uint32(g)+22)) = uint8(bT)
	bU = A - aN*ah | aO
	*(*uint8)(unsafe.Add(a, uint32(g)+21)) = uint8(bU)
	if 729 <= uint32(A) {
		goto D
	}
	aP = 2
E:
	bX = Fn26638(m, e, g+21, aP)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
m:
	m.G0 = g + 32
	aQ = -1
	bZ = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < bZ {
		s = aQ
		goto d
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+108)))
	if b0 == 1 {
		goto F
	}
	b1 = Fn26680(m, d+140)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	aR = Fn26376(m, n, b1)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if aR != 0 {
		s = aR
		goto d
	}
	aS = Fn25585(m, ae, d+140)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if aS == 0 {
		goto G
	}
	b5 = Fn26680(m, aS)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = Fn25561(m, n, b5, l7)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	s = b7
d:
	*(*int32)(unsafe.Add(a, uint32(q))) = s
	b9 = Fn26647(m, d+140)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	c = d + 76
	aT = *(*int32)(unsafe.Add(a, uint32(r)))
	cb = m.G0
	h = cb - 32
	m.G0 = h
	switch aT {
	case 0:
		goto H
	case 1:
		goto I
	default:
	}
	aY = int32(uint32(aT) >> 24)
	ak = 0
	if 212 < uint32(aY) {
		t = ak
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(aY<<2)+uint32(_consts[155])))
	if D == 0 {
		t = ak
		goto g
	}
	ci = int32(*(*int8)(unsafe.Add(a, uint32(D)+uint32(_consts[156]))))
	if ci <= 0 {
		t = ak
		goto g
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[157]))))
	if cj != 0 {
		goto J
	}
	aZ = 0
K:
	t = aZ
g:
	if t == 0 {
		goto L
	}
	cn = Fn26638(m, c, t, 4)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
h:
	m.G0 = h + 32
	a2 = -1
	cp = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < cp {
		u = a2
		goto e
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+108)))
	if cq == 1 {
		goto M
	}
	cr = Fn26680(m, d+76)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	a3 = Fn26376(m, n, cr)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if a3 != 0 {
		u = a3
		goto e
	}
	a4 = Fn25585(m, ae, d+76)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if a4 == 0 {
		goto N
	}
	cv = Fn26680(m, a4)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	cx = Fn25561(m, n, cv, l7)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	u = cx
e:
	*(*int32)(unsafe.Add(a, uint32(q+4))) = u
	cz = Fn26647(m, d+76)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 2 <= uint32(a5) {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(d)+204)) = 23951410
	i = d + 12
	cC = 8
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(cC)
	*(*int32)(unsafe.Add(a, uint32(i))) = 24307284
	am = *(*int32)(unsafe.Add(a, uint32(d+204)))
	if am == 0 {
		goto Q
	}
	F = Fn26892(m, am)
	a = m.M
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	if F <= 1023 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = F
	a7 = a6 | -32
S:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = am
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(a7)
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = F + 1
T:
	cE = *(*int32)(unsafe.Add(a, uint32(d)+204))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cE
n:
	bn = -1
	c6 = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < c6 {
		v = bn
		goto f
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+108)))
	if c7 == 1 {
		goto U
	}
	c8 = Fn26680(m, d+12)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	bo = Fn26376(m, n, c8)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	if bo != 0 {
		v = bo
		goto f
	}
	bp = Fn25585(m, ae, d+12)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	if bp == 0 {
		goto V
	}
	dc = Fn26680(m, bp)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	de = Fn25561(m, n, dc, l7)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	v = de
f:
	*(*int32)(unsafe.Add(a, uint32(q+8))) = v
	dg = Fn26647(m, d+12)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	di = *(*int32)(unsafe.Add(a, uint32(l7)))
	if di <= 0 {
		goto W
	}
	l = 0
b:
	m.G0 = d + 208
	return l
j:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aC != 0 {
		goto X
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(bB+Z<<2)))
	aF = bC
Y:
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = aF
	p = 1
	goto c
s:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if au <= 0 {
		goto Z
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	av = *(*int32)(unsafe.Add(a, uint32(w)+20))
	N = au
	O = as
aa:
	aw = N + O
	P = int32(*(*uint16)(unsafe.Add(a, uint32(at+aw&-2))))
	if P < av {
		goto ab
	}
	bw = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ax = bw + P + (0 - av)
ac:
	Q = int32(uint32(aw) >> 1)
	ay = Fn27948(m, l2, ax)
	a = m.M
	if ay < 0 {
		goto ad
	}
	if ay == 0 {
		Z = Q
		aa = w
		goto j
	}
	R = N
	S = Q + 1
ae:
	if S < R {
		N = R
		O = S
		goto aa
	}
	p = 0
	goto c
Z:
	p = 0
	goto c
ab:
	bv = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ax = bv + P
	goto ac
ad:
	R = Q
	S = O
	goto ae
t:
	p = 0
	goto c
v:
	by = *(*int32)(unsafe.Add(a, uint32(T)+4))
	aA = by + W
	goto w
x:
	X = x
	Y = V
	goto y
X:
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(aC+Z<<1))))
	aD = *(*int32)(unsafe.Add(a, uint32(aa)+32))
	if aD <= ab {
		goto af
	}
	aE = ab
ag:
	aF = aE | 1610612736
	goto Y
af:
	bA = *(*int32)(unsafe.Add(a, uint32(aa)+28))
	aE = bA + (ab - aD)
	goto ag
a:
	return 0
z:
	l = 0
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(l6))) = bs * 3
	l = L
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 7
	l = 0
	goto b
C:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 23951412
	bP = 8
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(bP)
	*(*int32)(unsafe.Add(a, uint32(e))) = 24307284
	ag = *(*int32)(unsafe.Add(a, uint32(g+24)))
	if ag == 0 {
		goto ah
	}
	z = Fn26892(m, ag)
	a = m.M
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if z <= 1023 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = z
	aM = aL | -32
aj:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ag
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(aM)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = z + 1
ak:
	bR = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = bR
	goto m
B:
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = 23951410
	bM = 8
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(bM)
	*(*int32)(unsafe.Add(a, uint32(e))) = 24307284
	af = *(*int32)(unsafe.Add(a, uint32(g+28)))
	if af == 0 {
		goto al
	}
	y = Fn26892(m, af)
	a = m.M
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if y <= 1023 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = y
	aK = aJ | -32
an:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = af
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(aK)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = y + 1
ao:
	bO = *(*int32)(unsafe.Add(a, uint32(g)+28))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bO
	goto m
al:
	bN = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(bN)
	goto ao
am:
	aK = aJ&31 | y<<5
	goto an
ah:
	bQ = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(bQ)
	goto ak
ai:
	aM = aL&31 | z<<5
	goto aj
D:
	bV = base.I32_div_u_s(A, int32(729))
	bW = bV + 96
	*(*uint8)(unsafe.Add(a, uint32(g)+23)) = uint8(bW)
	aP = 3
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 30
	s = aQ
	goto d
G:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 7
	s = -1
	goto d
I:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 23951422
	cf = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(cf)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24307284
	aj = *(*int32)(unsafe.Add(a, uint32(h+24)))
	if aj == 0 {
		goto ap
	}
	C = Fn26892(m, aj)
	a = m.M
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if C <= 1023 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	aX = aW | -32
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aj
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(aX)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C + 1
as:
	ch = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ch
	goto h
H:
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = 23951410
	cc = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(cc)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24307284
	ai = *(*int32)(unsafe.Add(a, uint32(h+28)))
	if ai == 0 {
		goto at
	}
	B = Fn26892(m, ai)
	a = m.M
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if B <= 1023 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	aV = aU | -32
av:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ai
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(aV)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B + 1
aw:
	ce = *(*int32)(unsafe.Add(a, uint32(h)+28))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ce
	goto h
at:
	cd = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(cd)
	goto aw
au:
	aV = aU&31 | B<<5
	goto av
ap:
	cg = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(cg)
	goto as
aq:
	aX = aW&31 | C<<5
	goto ar
J:
	aZ = D + 24011729
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = 23951410
	ck = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(ck)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24307284
	al = *(*int32)(unsafe.Add(a, uint32(h+20)))
	if al == 0 {
		goto ax
	}
	E = Fn26892(m, al)
	a = m.M
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if E <= 1023 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E
	a1 = a0 | -32
az:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = al
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(a1)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E + 1
aA:
	cm = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = cm
	goto h
ax:
	cl = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(cl)
	goto aA
ay:
	a1 = a0&31 | E<<5
	goto az
M:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 30
	u = a2
	goto e
N:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 7
	u = -1
	goto e
aB:
	a8 = a5 & 16777215
	a9 = base.I32_div_u_s(a8, int32(19683))
	if uint32(a8) < 14348907 {
		goto aC
	}
	j = a9 - 729
aD:
	if uint32(j) <= 26 {
		goto aE
	}
	bk = 27
	bl = base.I32_div_u_s(j&65535, bk)
	bm = 64
	c2 = bl | bm
	*(*uint8)(unsafe.Add(a, uint32(d)+205)) = uint8(c2)
	c3 = j - bl*bk | bm
	*(*uint8)(unsafe.Add(a, uint32(d)+204)) = uint8(c3)
	c4 = Fn26638(m, d+12, d+204, 2)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto n
O:
	cB = *(*int32)(unsafe.Add(a, uint32(l7)))
	if cB <= 0 {
		goto aB
	}
	goto P
Q:
	cD = 2
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(cD)
	goto T
R:
	a7 = a6&31 | F<<5
	goto S
aC:
	j = a9
	goto aD
aE:
	b = d + 12
	cF = m.G0
	f = cF - 32
	m.G0 = f
	cG = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < cG {
		goto aF
	}
	ao = 0
	if j < ao {
		aq = ao
		goto o
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if cK <= j {
		aq = ao
		goto o
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l4)))
	if bc != 0 {
		goto aG
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(cM+j<<2)))
	bg = cN
aH:
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = bg
	aq = 1
o:
	if aq != 0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 23951410
	cZ = 8
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(cZ)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24307284
	ar = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if ar == 0 {
		goto aJ
	}
	J = Fn26892(m, ar)
	a = m.M
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if J <= 1023 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = J
	bj = bi | -32
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ar
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(bj)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 1
aM:
	c1 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c1
p:
	m.G0 = f + 32
	goto n
aF:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 23951410
	cH = 8
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(cH)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24307284
	an = *(*int32)(unsafe.Add(a, uint32(f+20)))
	if an == 0 {
		goto aN
	}
	G = Fn26892(m, an)
	a = m.M
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if G <= 1023 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	bb = ba | -32
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = an
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(bb)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 1
aQ:
	cJ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = cJ
	goto p
aN:
	cI = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(cI)
	goto aQ
aO:
	bb = ba&31 | G<<5
	goto aP
aG:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(bc+j<<1))))
	bd = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+32))
	if be <= ap {
		goto aR
	}
	bf = ap
aS:
	bg = bf | 1610612736
	goto aH
aR:
	cL = *(*int32)(unsafe.Add(a, uint32(bd)+28))
	bf = cL + (ap - be)
	goto aS
aI:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = 0
	cO = *(*int32)(unsafe.Add(a, uint32(l3)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+16))
	cQ = m.T0[cP].(func(*base.Module, int32, int32, int32) int32)(m, l3, f+28, l7)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = cQ
	k = *(*int32)(unsafe.Add(a, uint32(f)+28))
	cS = 8
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(cS)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24307284
	H = *(*int32)(unsafe.Add(a, uint32(f+24)))
	if H == 0 {
		goto aT
	}
	if k < -1 {
		goto i
	}
	if 0&base.B2i32(k == -1) != 0 {
		goto i
	}
	if k == -1 {
		goto aU
	}
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(H+k<<1))))
	if cU != 0 {
		goto i
	}
	o = k
	I = 8
q:
	if o <= 1023 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	bh = I | -32
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(bh)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 1
r:
	cY = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cY
	goto p
aT:
	cT = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(cT)
	goto r
aU:
	if k != -1 {
		o = k
		I = 8
		goto q
	}
	cW = Fn26892(m, H)
	a = m.M
	cX = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	o = cW
	I = cX
	goto q
i:
	cV = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(cV)
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	goto r
aV:
	bh = I&31 | o<<5
	goto aW
aJ:
	c0 = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(c0)
	goto aM
aK:
	bj = bi&31 | J<<5
	goto aL
U:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 30
	v = bn
	goto f
V:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 7
	v = -1
	goto f
W:
	bq = aH + 1
	br = *(*int32)(unsafe.Add(a, uint32(l6)))
	if br <= bq {
		bs = br
		goto l
	}
	q = q + 12
	r = r + 4
	aH = bq
	goto A
}
func Fn26297(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ai, aj, b, aZ, i, a0, p, H, a1, a2, ak, a3, x, a4, I, q int32
	var a5, a6, al, am, a7, an, ao, t, a8, u, h, ap, J, K, aq, L int32
	var y, r, l, k, N, ar, a9, d, O, as, ba, P, at, Q, au, c int32
	var av, aw, ax, v, R, S, T, ay, az, U, V, W, X, bb, z, Y int32
	var aA, aB, bc, bd, A, aC, Z, aD, n, aE, be, bf, bg, B, aF, aG int32
	var C, bh, o, s, j, aa, aH, aI, aJ, bi, bj, aK, bk, aL, ab, w int32
	var D, aM, ac, bl, bm, E, aN, aO, ad, aP, aQ, aR, aS, ae, aT, bn int32
	var aU, aV, bo, aW, af, aX, ag, F, G, aY, e, f, g, ah int32
	_ = bb
	ai = 0
	aj = -9
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(b)+254)))
	if ai < aZ {
		ah = aj
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+201)))
	if a0&2 != 0 {
		ah = aj
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+28)))
	if a1 == 1 {
		goto p
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if a6&16 != 0 {
		goto q
	}
	al = 36
r:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if am == 0 {
		goto s
	}
	an = am
t:
	ao = i + 28
	t = *(*int32)(unsafe.Add(a, uint32(i+al)))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	u = *(*int32)(unsafe.Add(a, uint32(i)+44))
	h = H
	ap = a8
	J = an
	K = -1
u:
	if uint32(p) <= uint32(h) {
		o = J
		s = K
		j = ai
		goto b
	}
	aq = p - h
	L = J
	y = ap
	r = 0
	l = K
v:
	k = r + h
	N = k + 1
	ar = L & 255
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	d = *(*int32)(unsafe.Add(a, uint32(t+ar<<10+a9<<2)))
	if 0 <= d {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ar
	au = int32(uint32(d) >> 24)
	c = au & 127
	av = int32(uint32(d)>>20) & 15
	switch av {
	case 0:
		goto x
	default:
	case 4:
		goto y
	case 5:
		goto z
	}
	if d&13631488 == 1048576 {
		goto A
	}
	switch av - 2 {
	case 0:
		goto B
	default:
		h = N
		ap = 0
		J = c
		K = l
		goto u
	case 4:
		C = l
		goto d
	case 5:
		goto C
	case 6:
		goto D
	}
e:
	return ah
p:
	if uint32(p) <= uint32(H) {
		goto f
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if a2&16 != 0 {
		goto E
	}
	ak = 36
F:
	a3 = *(*int32)(unsafe.Add(a, uint32(i+ak)))
	x = H
G:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	I = x + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = I
	q = *(*int32)(unsafe.Add(a, uint32(a3+a4<<2)))
	if q <= -2146435073 {
		goto H
	}
	if q&13631488 == 1048576 {
		goto I
	}
	switch int32(uint32(q)>>20)&15 - 2 {
	case 0:
		goto J
	default:
	case 4:
		goto K
	case 5:
		goto f
	}
	if !(uint32(p) <= uint32(I)) {
		x = I
		goto G
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 8
	return 65535
E:
	ak = 40
	goto F
K:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < a5 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = x
	return -9
J:
	return q & 65535
H:
	return q & 65535
I:
	return q&1048575 + 65536
q:
	al = 40
	goto r
s:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+29)))
	an = a7
	goto t
a:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g & 255
	ah = e
	goto e
b:
	aa = j + h
	if 0 <= s {
		goto L
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < aH {
		goto g
	}
	if aa != p {
		goto g
	}
	if j == 0 {
		goto g
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(j)
	aI = base.I32_extend8_s(j)
	if aI != 0 {
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 11
j:
	aY = 65535
O:
	e = aY
	f = aa
	g = o
	goto a
d:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < bh {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = au & 127
	return -9
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	o = aG
	s = l
	j = r + 1
	goto b
C:
	aG = c
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	e = 65535
	f = k + 1
	g = c
	goto a
Q:
	if n != 65535 {
		C = n
		goto d
	}
	goto l
R:
	o = O
	s = B
	j = aq
	goto b
h:
	aF = r + 1
	if aq != aF {
		L = O
		y = as
		r = aF
		l = B
		goto v
	}
	goto R
w:
	O = int32(uint32(d) >> 24)
	as = d&16777215 + y
	if uint32(p) <= uint32(N) {
		B = l
		goto h
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	P = *(*int32)(unsafe.Add(a, uint32(t+O<<10+ba<<2)))
	if P&-2131755008 != -2143289344 {
		B = l
		goto h
	}
	at = 1
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(u+as<<(uint(at)%32)+P&65535<<(uint(at)%32)))))
	if 65533 < uint32(Q) {
		B = Q
		goto h
	}
	e = Q
	f = k + 2
	g = int32(uint32(P)>>24) & 127
	goto a
z:
	aC = 1
	Z = k + aC
	aD = d&65535 + y
	n = int32(*(*uint16)(unsafe.Add(a, uint32(u+aD<<(uint(aC)%32)))))
	if uint32(n) < 55296 {
		goto S
	}
	aE = aD + 1
	if uint32(n) <= 57343 {
		goto T
	}
	if n&65534 != 57344 {
		goto Q
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(u+aE<<1))))
	e = bf
	f = Z
	g = c
	goto a
y:
	aw = 1
	ax = r + aw
	v = d&65535 + y
	R = int32(*(*uint16)(unsafe.Add(a, uint32(u+v<<(uint(aw)%32)))))
	if uint32(R) < 65534 {
		goto U
	}
	if R != 65534 {
		goto l
	}
	S = 65534
	T = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if T == 0 {
		A = S
		goto m
	}
	ay = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	az = 0
	if T != 1 {
		goto V
	}
	aA = az
W:
	aB = ay + aA<<3
	bc = *(*int32)(unsafe.Add(a, uint32(aB)))
	if v != bc {
		A = S
		goto m
	}
	bd = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	A = bd
m:
	if A == 65534 {
		C = S
		goto d
	}
	o = c
	s = A
	j = ax
	goto b
x:
	e = d & 65535
	f = k + 1
	g = c
	goto a
U:
	e = R
	f = ax + h
	g = c
	goto a
V:
	U = az
	V = T
X:
	W = int32(uint32(U+V) >> 1)
	X = *(*int32)(unsafe.Add(a, uint32(ay+W<<3)))
	bb = base.B2i32(uint32(v) < uint32(X))
	if uint32(v) < uint32(X) {
		goto Y
	}
	z = W
Z:
	if uint32(v) < uint32(X) {
		goto aa
	}
	Y = V
ab:
	if uint32(z) < uint32(Y-1) {
		U = z
		V = Y
		goto X
	}
	aA = z
	goto W
Y:
	z = U
	goto Z
aa:
	Y = W
	goto ab
S:
	e = n
	f = Z
	g = c
	goto a
T:
	be = int32(*(*uint16)(unsafe.Add(a, uint32(u+aE<<1))))
	e = be + n<<10&1047552 + 9216
	f = Z
	g = c
	goto a
A:
	e = d&1048575 + 65536
	f = k + 1
	g = c
	goto a
B:
	e = d & 65535
	f = k + 1
	g = c
	goto a
D:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(i)+29)))
	if bg != 0 {
		aG = L
		goto k
	}
	C = l
	goto d
P:
	o = c
	s = C
	j = r + 1
	goto b
L:
	aY = s
	goto O
g:
	aJ = 1
	if 0 < aH {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 8
	goto j
M:
	base.MemoryCopy(m, b+37, h, aI)
	goto N
ac:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(i)+29)))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*uint8)(unsafe.Add(a, uint32(b)+37)) = uint8(bj)
	aK = h + 1
	switch j {
	case 0:
		F = aK
		G = aJ
		goto i
	case 1:
		goto ad
	default:
	}
	aL = 255
	ab = b + 38
	w = aK
	D = aJ
ae:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	ac = *(*int32)(unsafe.Add(a, uint32(t+o&aL<<10+aM<<2)))
	if 0 <= ac {
		goto af
	}
	aW = int32(uint32(ac)>>20) & 15
	if aW == 7 {
		goto n
	}
	if base.B2i32(bi&aL != 0)&base.B2i32(aW == 8) == 0 {
		F = w
		G = D
		goto i
	}
n:
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(aM)
	af = 1
	aX = D + af
	ag = w + af
	if uint32(ag) < uint32(aa) {
		ab = ab + af
		w = ag
		D = aX
		goto ae
	}
	F = ag
	G = aX
i:
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(G)
	e = 65535
	f = F
	g = o
	goto a
ad:
	bk = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(bk)
	goto j
af:
	bl = m.G0
	m.G0 = bl - 32
	bm = m.G0
	if bm < 0 {
		goto ag
	}
	E = t + int32(uint32(ac)>>24)<<10
	aN = *(*int32)(unsafe.Add(a, uint32(E)+644))
	if base.B2i32(aN < 0)&base.B2i32(aN&15728640 != 7340032) != 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(E)+260))
	if base.B2i32(aO < 0)&base.B2i32(aO&15728640 != 7340032) != 0 {
		goto c
	}
	ad = 0
ah:
	aP = ad + E
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if base.B2i32(aQ < 0)&base.B2i32(aQ&15728640 != 7340032) != 0 {
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(aP+4)))
	if base.B2i32(aR < 0)&base.B2i32(aR&15728640 != 7340032) != 0 {
		goto c
	}
	aS = ad + 8
	if aS != 1024 {
		ad = aS
		goto ah
	}
	ae = 0
ai:
	aT = *(*int32)(unsafe.Add(a, uint32(ae+E)))
	if 0 <= aT {
		goto aj
	}
o:
	aU = ae + 4
	if aU != 1024 {
		ae = aU
		goto ai
	}
	aV = 0
ak:
	bo = m.G0
	m.G0 = bo + 32
	if aV == 0 {
		goto n
	}
	F = w
	G = D
	goto i
ag:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aV = 1
	goto ak
aj:
	bn = Fn26286(m, t, int32(uint32(aT)>>24))
	a = m.M
	if bn != 0 {
		goto c
	}
	goto o
	goto o
}
func Fn27455(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) {
	a := m.M
	var bw, d, J, K, bx, by, L, N, O, P, Q, R, S, T, U, V int32
	var W, X, p, q, k, l, Y, n, bz, Z, c, b, r, s, t, u int32
	var v, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, e int32
	var ao, ap, f, aq, ar, g, as, at, h, au, av, aw, ax, ay, az, aA int32
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var w, x, y, aR, aS, aT, aU, aV, aW, aX, aY, z, A, B, aZ, a0 int32
	var a1, a2, a3, a4, a5, C, D, E, a6, a7, a8, a9, ba, bb, F, G int32
	var H, bc, bd, be, bA, bf, bB, bg, bC, bh, bD, bi, bE, bj, bF, bk int32
	var bG, bl, bH, bm, bI, bn, bJ, bo, bK, bp, bL, bq, bM, br, bN, bs int32
	var bO, bP, I, bt, o, bQ, bu, bv int32
	var j, i int64
	bw = m.G0
	d = bw + -64
	J = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	K = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	bx = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	by = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	L = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	N = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	O = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	P = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	Q = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	R = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	S = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	T = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	U = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	V = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	W = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = l1
	q = l2
	j = l3
	k = bx
	l = by
	Y = 0
	for {
		if 63 < uint64(j) {
			c = p
			b = q
			r = Y
		} else {
			i = 0
			*(*int64)(unsafe.Add(a, uint32(d)+56)) = i
			*(*int64)(unsafe.Add(a, uint32(d)+48)) = i
			*(*int64)(unsafe.Add(a, uint32(d)+40)) = i
			*(*int64)(unsafe.Add(a, uint32(d)+32)) = i
			*(*int64)(unsafe.Add(a, uint32(d)+24)) = i
			*(*int64)(unsafe.Add(a, uint32(d)+16)) = i
			*(*int64)(unsafe.Add(a, uint32(d)+8)) = i
			*(*int64)(unsafe.Add(a, uint32(d))) = i
			n = 0
			for {
				bz = int32(*(*uint8)(unsafe.Add(a, uint32(p+n))))
				*(*uint8)(unsafe.Add(a, uint32(n+d))) = uint8(bz)
				Z = n + 1
				if uint64(base.I64_extend_i32_u(Z)) < uint64(j) {
					n = Z
					continue
				}
				break
				break
			}
			c = d
			b = d
			r = q
		}
		s = S
		t = T
		u = R
		v = Q
		aa = X
		ab = W
		ac = V
		ad = P
		ae = N
		af = J
		ag = k
		ah = l
		ai = L
		aj = U
		ak = O
		al = K
		am = -20
		for {
			an = t + aa
			e = 16
			ao = base.I32_rotl(an^ah, e)
			ap = ao + ad
			f = 12
			aq = base.I32_rotl(ap^t, f)
			ar = aq + an
			g = 8
			as = base.I32_rotl(ar^ao, g)
			at = as + ap
			h = 7
			au = base.I32_rotl(at^aq, h)
			av = v + aj
			aw = base.I32_rotl(av^af, e)
			ax = aw + ai
			ay = base.I32_rotl(ax^v, f)
			az = ay + av
			aA = au + az
			aB = u + ac
			aC = base.I32_rotl(aB^al, e)
			aD = aC + ae
			aE = base.I32_rotl(aD^u, f)
			aF = aE + aB
			aG = base.I32_rotl(aF^aC, g)
			aH = base.I32_rotl(aA^aG, e)
			aI = s + ab
			aJ = base.I32_rotl(aI^ag, e)
			aK = aJ + ak
			aL = base.I32_rotl(aK^s, f)
			aM = aL + aI
			aN = base.I32_rotl(aM^aJ, g)
			aO = aN + aK
			aP = aH + aO
			aQ = base.I32_rotl(aP^au, f)
			w = aQ + aA
			x = base.I32_rotl(w^aH, g)
			y = x + aP
			aR = base.I32_rotl(y^aQ, h)
			aS = base.I32_rotl(aw^az, g)
			aT = aS + ax
			aU = base.I32_rotl(aT^ay, h)
			aV = aU + aF
			aW = base.I32_rotl(aV^aN, e)
			aX = aW + at
			aY = base.I32_rotl(aX^aU, f)
			z = aY + aV
			A = base.I32_rotl(z^aW, g)
			B = A + aX
			aZ = base.I32_rotl(B^aY, h)
			a0 = aD + aG
			a1 = base.I32_rotl(a0^aE, h)
			a2 = a1 + aM
			a3 = base.I32_rotl(a2^as, e)
			a4 = a3 + aT
			a5 = base.I32_rotl(a4^a1, f)
			C = a5 + a2
			D = base.I32_rotl(C^a3, g)
			E = D + a4
			a6 = base.I32_rotl(E^a5, h)
			a7 = base.I32_rotl(aL^aO, h)
			a8 = a7 + ar
			a9 = base.I32_rotl(a8^aS, e)
			ba = a9 + a0
			bb = base.I32_rotl(ba^a7, f)
			F = bb + a8
			G = base.I32_rotl(F^a9, g)
			H = G + ba
			bc = base.I32_rotl(H^bb, h)
			bd = am + 2
			if bd != 0 {
				s = bc
				t = aR
				u = a6
				v = aZ
				aa = F
				ab = C
				ac = z
				ad = B
				ae = H
				af = G
				ag = A
				ah = D
				ai = E
				aj = w
				ak = y
				al = x
				am = bd
				continue
			}
			break
			break
		}
		be = 4
		bA = *(*int32)(unsafe.Add(a, uint32(c+be)))
		bf = 8
		bB = *(*int32)(unsafe.Add(a, uint32(c+bf)))
		bg = 12
		bC = *(*int32)(unsafe.Add(a, uint32(c+bg)))
		bh = 16
		bD = *(*int32)(unsafe.Add(a, uint32(c+bh)))
		bi = 20
		bE = *(*int32)(unsafe.Add(a, uint32(c+bi)))
		bj = 24
		bF = *(*int32)(unsafe.Add(a, uint32(c+bj)))
		bk = 28
		bG = *(*int32)(unsafe.Add(a, uint32(c+bk)))
		bl = 32
		bH = *(*int32)(unsafe.Add(a, uint32(c+bl)))
		bm = 36
		bI = *(*int32)(unsafe.Add(a, uint32(c+bm)))
		bn = 40
		bJ = *(*int32)(unsafe.Add(a, uint32(c+bn)))
		bo = 44
		bK = *(*int32)(unsafe.Add(a, uint32(c+bo)))
		bp = 48
		bL = *(*int32)(unsafe.Add(a, uint32(c+bp)))
		bq = 52
		bM = *(*int32)(unsafe.Add(a, uint32(c+bq)))
		br = 56
		bN = *(*int32)(unsafe.Add(a, uint32(c+br)))
		bs = 60
		bO = *(*int32)(unsafe.Add(a, uint32(c+bs)))
		bP = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(b))) = bP ^ (F + X)
		*(*int32)(unsafe.Add(a, uint32(b+bs))) = bO ^ (G + J)
		*(*int32)(unsafe.Add(a, uint32(b+br))) = bN ^ (x + K)
		*(*int32)(unsafe.Add(a, uint32(b+bq))) = bM ^ (A + k)
		*(*int32)(unsafe.Add(a, uint32(b+bp))) = bL ^ (D + l)
		*(*int32)(unsafe.Add(a, uint32(b+bo))) = bK ^ (E + L)
		*(*int32)(unsafe.Add(a, uint32(b+bn))) = bJ ^ (H + N)
		*(*int32)(unsafe.Add(a, uint32(b+bm))) = bI ^ (y + O)
		*(*int32)(unsafe.Add(a, uint32(b+bl))) = bH ^ (B + P)
		*(*int32)(unsafe.Add(a, uint32(b+bk))) = bG ^ (aZ + Q)
		*(*int32)(unsafe.Add(a, uint32(b+bj))) = bF ^ (a6 + R)
		*(*int32)(unsafe.Add(a, uint32(b+bi))) = bE ^ (bc + S)
		*(*int32)(unsafe.Add(a, uint32(b+bh))) = bD ^ (aR + T)
		*(*int32)(unsafe.Add(a, uint32(b+bg))) = bC ^ (w + U)
		*(*int32)(unsafe.Add(a, uint32(b+bf))) = bB ^ (z + V)
		*(*int32)(unsafe.Add(a, uint32(b+be))) = bA ^ (C + W)
		I = l + 1
		bt = k + base.B2i32(I == 0)
		if uint64(j) <= 64 {
			break
		}
		bv = -64
		p = c - bv
		q = b - bv
		j = j + -64
		k = bt
		l = I
		Y = r
		continue
		break
	}
	if uint64(j) <= 63 {
		o = 0
		for {
			bQ = int32(*(*uint8)(unsafe.Add(a, uint32(o+b))))
			*(*uint8)(unsafe.Add(a, uint32(o+r))) = uint8(bQ)
			bu = o + 1
			if uint32(bu) < uint32(base.I32_wrap_i64(j)) {
				o = bu
				continue
			}
			break
			break
		}
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0+52))) = bt
	*(*int32)(unsafe.Add(a, uint32(l0+48))) = I
	return
}
func Fn27749(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, aP, i, w, x, Z, aQ, aa, ab, ac, l, n, aR, ad, ae, af int32
	var o, p, J, y, z, ag, ah, aS, ai, aj, ak, A, B, al, am, an int32
	var c, ao, g, K, ap, L, aq, aT, ar, aU, q, as, j, at, r, C int32
	var N, O, au, e, P, av, s, f, Q, aV, t, aw, D, k, E, R int32
	var ax, ay, h, az, aA, aB, b, aC, aW, aX, aY, aZ, F, aD, a0, a1 int32
	var a2, a3, a4, a5, a6, a7, aE, G, aF, aG, u, aH, S, a8, aI, T int32
	var a9, aJ, U, V, aK, aL, aM, W, ba, aN, aO, H int32
	var bb, I, X, Y, v, bc, bd int64
	d = 0
	if l2 == d {
		goto e
	}
	bb = *(*int64)(unsafe.Add(a, uint32(l2)))
	if 0 <= bb {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, _consts[120])) = 28
	return -1
e:
	if l1 == 0 {
		goto f
	}
	if l1 != 1 {
		goto k
	}
	y = d
	z = d
	ag = d
l:
	ah = l0 + ag<<3
	aS = *(*int32)(unsafe.Add(a, uint32(ah)))
	if aS < 0 {
		A = y
		B = z
		goto c
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(ah)+4)))
	if ai == 0 {
		A = y
		B = z
		goto c
	}
	aj = ai & 65023
	ak = 0
	A = base.B2i32(aj == ak) | y
	B = base.B2i32(aj != ak) | z
c:
	al = 1
	if base.B2i32(B&al == 0)&(A&al) != 0 {
		goto m
	}
	am = l1 & 7
	an = 0
	if 8 <= uint32(l1) {
		goto n
	}
	ap = an
o:
	L = ap<<3 + l0 + 6
	aq = am
p:
	aT = 0
	*(*uint16)(unsafe.Add(a, uint32(L))) = uint16(aT)
	ar = aq - 1
	if ar != 0 {
		L = L + 8
		aq = ar
		goto p
	}
f:
	aU = m.G0
	q = aU - 16
	m.G0 = q
	as = 1
	j = q - (l1<<(uint(as)%32)|as)*48
	m.G0 = j
	if l1 != 0 {
		goto q
	}
	D = d
r:
	if l2 != 0 {
		goto s
	}
	E = D
t:
	R = j - E<<5
	m.G0 = R
	ax = Fn27719(m, j, R, E, q+12)
	a = m.M
	if ax == 0 {
		goto u
	}
	if E != 0 {
		goto v
	}
	aO = 58
w:
	*(*int32)(unsafe.Add(a, _consts[120])) = aO
x:
	H = -1
d:
	m.G0 = q + 16
	return H
i:
	aP = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(aP) < 1000000000 {
		goto e
	}
	goto j
m:
	*(*int32)(unsafe.Add(a, _consts[120])) = 52
	return -1
k:
	i = l0
	w = d
	x = d
	Z = d
y:
	aQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if aQ < 0 {
		l = w
		n = x
		goto g
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(i+4))))
	if aa == 0 {
		l = w
		n = x
		goto g
	}
	ab = aa & 65023
	ac = 0
	l = base.B2i32(ab == ac) | w
	n = base.B2i32(ab != ac) | x
g:
	aR = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aR < 0 {
		o = l
		p = n
		goto h
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(i+12))))
	if ad == 0 {
		o = l
		p = n
		goto h
	}
	ae = ad & 65023
	af = 0
	o = base.B2i32(ae == af) | l
	p = base.B2i32(ae != af) | n
h:
	J = Z + 2
	if l1&-2 != J {
		i = i + 16
		w = o
		x = p
		Z = J
		goto y
	}
	if l1&1 == 0 {
		A = o
		B = p
		goto c
	}
	y = o
	z = p
	ag = J
	goto l
n:
	c = l0
	ao = an
z:
	g = 0
	*(*uint16)(unsafe.Add(a, uint32(c+62))) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(c+54))) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(c+46))) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(c+38))) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(c+30))) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(c+22))) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(c+14))) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(c+6))) = uint16(g)
	K = ao + 8
	if l1&-8 != K {
		c = c - -64
		ao = K
		goto z
	}
	if am == 0 {
		goto f
	}
	ap = K
	goto o
q:
	at = l1
	r = d
	C = l0
	I = base.I64_extend_i32_u(l0)
A:
	N = *(*int32)(unsafe.Add(a, uint32(C)))
	if N < 0 {
		t = r
		goto b
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(C+4))))
	au = O & 1
	if au != 0 {
		goto B
	}
	s = r
C:
	if O&2 != 0 {
		goto D
	}
	if O&65023 == 0 {
		t = s
		goto b
	}
	if au != 0 {
		t = s
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[120])) = 52
	goto x
E:
	D = t
	goto r
b:
	aw = at - 1
	if aw != 0 {
		at = aw
		r = t
		C = C + 8
		I = I + 8
		goto A
	}
	goto E
B:
	e = j + r*48
	P = 0
	*(*int32)(unsafe.Add(a, uint32(e)+9)) = P
	av = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(av)
	*(*int64)(unsafe.Add(a, uint32(e))) = I
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = P
	X = 0
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = X
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = N
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = X
	*(*int64)(unsafe.Add(a, uint32(e)+36)) = X
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = P
	s = r + av
	goto C
D:
	f = j + s*48
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(f)+9)) = Q
	aV = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(aV)
	*(*int64)(unsafe.Add(a, uint32(f))) = I
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Q
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = Y
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = N
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = Y
	*(*int64)(unsafe.Add(a, uint32(f)+36)) = Y
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = Q
	t = s + 1
	goto b
s:
	k = j + D*48
	v = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = v
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = v
	bc = int64(*(*int32)(unsafe.Add(a, uint32(l2)+8)))
	bd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = bc + bd*1000000000
	E = D + 1
	goto t
u:
	ay = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if ay != 0 {
		goto F
	}
G:
	if l1 == 0 {
		goto H
	}
	G = 0
	if l1 != 1 {
		goto I
	}
	aK = G
	aL = G
J:
	aM = l0 + aK<<3
	W = int32(*(*uint16)(unsafe.Add(a, uint32(aM)+6)))
	if W&8192 != 0 {
		goto K
	}
	aN = W
L:
	H = aL + base.B2i32(aN != 0)
	goto d
F:
	h = R
	az = ay
M:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(h+10))))
	aB = 1
	if uint32(aB) < uint32((aA-aB)&255) {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(h)))
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(h+8))))
	switch aC {
	case 0:
		goto N
	case 1, 2, 3, 4, 5, 6, 7:
		goto O
	case 8:
		goto P
	default:
	}
	if aC == 64 {
		goto Q
	}
O:
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	aZ = aY | 4096
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(aZ)
a:
	aE = az - 1
	if aE != 0 {
		h = h + 32
		az = aE
		goto M
	}
	goto G
Q:
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	a7 = a6 | 8192
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(a7)
	goto a
N:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	if aA&255 == 1 {
		goto R
	}
	a3 = F | 2
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(a3)
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(h+24))))
	if a4&1 == 0 {
		goto a
	}
	a5 = F | 8194
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(a5)
	goto a
P:
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	aX = aW | 16384
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(aX)
	goto a
R:
	aD = 1
	a0 = F | aD
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(a0)
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(h+24))))
	if a1&aD == 0 {
		goto a
	}
	a2 = F | 8193
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(a2)
	goto a
H:
	H = 0
	goto d
I:
	aF = G
	aG = G
	u = l0 + 14
S:
	aH = u - 8
	S = int32(*(*uint16)(unsafe.Add(a, uint32(aH))))
	if S&8192 != 0 {
		goto T
	}
	aI = S
U:
	T = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if T&8192 != 0 {
		goto V
	}
	aJ = T
W:
	U = aG + base.B2i32(aI != 0) + base.B2i32(aJ != 0)
	V = aF + 2
	if l1&-2 != V {
		aF = V
		aG = U
		u = u + 16
		goto S
	}
	if l1&1 == 0 {
		H = U
		goto d
	}
	aK = V
	aL = U
	goto J
T:
	a8 = S & 65533
	*(*uint16)(unsafe.Add(a, uint32(aH))) = uint16(a8)
	aI = 1
	goto U
V:
	a9 = T & 65533
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(a9)
	aJ = 1
	goto W
K:
	ba = W & 65533
	*(*uint16)(unsafe.Add(a, uint32(aM)+6)) = uint16(ba)
	aN = 1
	goto L
v:
	aO = ax
	goto w
}
