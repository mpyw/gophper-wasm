//go:build !arm64 && !amd64

package p63

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p62"
	"unsafe"
)

func Fn1694(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, bw, b, ak, al, bx, O, am, f, by, bz, bA, an, P, ao, bB int32
	var ap, aq, q, Q, ar, bC, bD, bE, as, bF, bG, bH, at, bI, au, R int32
	var bJ, S, bK, av, T, bL, aw, U, ax, ay, az, aA, B, aB, i, bM int32
	var bN, V, bO, bP, aC, W, bQ, x, aD, bR, X, aE, t, aF, bS, C int32
	var aG, aH, bT, bU, bV, bW, bX, Y, u, Z, h, aa, bY, bZ, c, aI int32
	var b0, aJ, b1, r, aK, b2, aL, b3, ab, y, b4, aM, b5, b6, b7, aN int32
	var b8, aO, b9, aP, aQ, D, ca, cb, aR, ac, E, cc, ad, aS, cd, ce int32
	var k, ae, cf, cg, ch, aT, ci, cj, aU, ck, aV, aW, aX, aY, cl, aZ int32
	var cm, a0, a1, a2, cn, a3, co, cp, cq, cr, cs, ct, cu, cv, cw, cx int32
	var cy, e, a4, cz, cA, cB, cC, cD, F, a5, a6, a7, a8, cE, l, o int32
	var a9, cF, p, ba, v, af, cG, cH, G, cI, cJ, bb, cK, cL, bc, cM int32
	var cN, bd, ag, cO, cP, cQ, cR, cS, be, ah, H, bf, cT, I, w, ai int32
	var bg, aj, bh, cU, bi, cV, n, bj, J, K, cW, g, bk, cX, cY, cZ int32
	var c0, c1, bl, c2, c3, c4, c5, c6, c7, c8, c9, da, bm, db, bn, dc int32
	var dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, bo, dr int32
	var bp, ds, dt, bq, du, dv, dw, L, j, br, s, dx, dy, dz, dA, dB int32
	var dC, dD, dE, bs, dF, bt, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP int32
	var dQ, dR, dS, dT, dU, bu, bv, dV, dW, dX, d, dY, N int32
	var dZ, z int64
	_, _, _, _, _, _ = bG, cR, c2, df, dx, dJ
	A = 0
	bw = m.G0
	b = bw - 160
	m.G0 = b
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	*(*int32)(unsafe.Add(a, uint32(l0)+360)) = ak + 1
	if 1000 < ak {
		N = A
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if 10 < al {
		N = A
		goto f
	}
	bx = *(*int32)(unsafe.Add(a, _consts[0]))
	if bx != 0 {
		N = A
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+356)) = al + 1
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(O) < 2 {
		goto k
	}
	if uint32(O-2) < uint32(l1) {
		goto k
	}
	am = *(*int32)(unsafe.Add(a, uint32(l2<<2)+uint32(_consts[1])))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+368))
	by = *(*int32)(unsafe.Add(a, uint32(l0)+372))
	if f != by {
		goto v
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	an = 1
	if f != 0 {
		goto w
	}
	P = an
x:
	ao = Fn9490(m, bA, P, 12, 0)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+372)) = P
	*(*int32)(unsafe.Add(a, uint32(l0)+376)) = ao
	ap = ao
y:
	aq = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+368)) = f + aq
	q = 0
	Q = f * 12
	ar = ap + Q
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(ar))) = 65535
	bC = Fn9488(m, 2, aq, q)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	as = bE + Q
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = bC
	*(*int64)(unsafe.Add(a, uint32(as))) = 8589934883
	bF = *(*int32)(unsafe.Add(a, uint32(l0)))
	bG = Fn9248(m, bF, l1, 0)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	au = *(*int32)(unsafe.Add(a, uint32(bI+Q)+8))
	R = Fn9235(m, at, au, 2)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if 4294967293 < uint32(R-1) {
		d = q
		goto b
	}
	if uint32(R) <= 1 {
		goto l
	}
	av = R
z:
	if av != 2 {
		d = q
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	aw = 12
	U = *(*int32)(unsafe.Add(a, uint32(bL+f*aw)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	ay = 0
	az = int32(*(*uint8)(unsafe.Add(a, uint32(U+base.B2i32(ax == ay)))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(U+base.B2i32(ax != ay)))))
	B = az<<8 | aA
	aB = B * aw
	i = aB + 6
	if uint32(T) < uint32(i) {
		goto m
	}
	if uint32(T-i) < uint32(l1) {
		goto m
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+368))
	if bM <= f {
		goto A
	}
	V = Fn9502(m, U, 1, i, 0)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if V == 0 {
		d = q
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	aC = bP + f*12
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = i
	W = aB + 4
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = 0
B:
	aD = Fn9235(m, bQ, x+(V+2), W-x)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	switch aD + 1 {
	case 0:
		goto C
	case 1:
		aE = x
		goto D
	default:
	}
	X = x + aD
	if uint32(X) < uint32(W) {
		x = X
		goto B
	}
	aE = X
D:
	t = 0
	if aE != W {
		d = t
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	bS = *(*int32)(unsafe.Add(a, uint32(aF+f*12)+8))
	C = bS + i
	aG = C - 4
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if aH != 0 {
		goto E
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aG)))
	Y = bX
F:
	if B != 0 {
		goto G
	}
	p = i
	ba = aF
H:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	af = *(*int32)(unsafe.Add(a, uint32(ba+f*12)+4))
	if uint32(v) < uint32(af) {
		goto n
	}
	if uint32(v-af) < uint32(l1) {
		goto n
	}
	if uint32(i) < uint32(p) {
		goto I
	}
J:
	if B != 0 {
		goto K
	}
L:
	s = 1
	if l2 == 4 {
		d = s
		goto b
	}
	if Y == 0 {
		d = s
		goto b
	}
	dx = Fn1694(m, l0, Y, 4)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if dz != 0 {
		d = s
		goto b
	}
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if dA == 0 {
		d = s
		goto b
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if dB == 0 {
		d = s
		goto b
	}
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if dC == 0 {
		d = s
		goto b
	}
	dD = Fn1699(m, l0)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	if dD == 0 {
		d = s
		goto b
	}
	bs = 0
	dF = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	bt = Fn9499(m, dF, 1, bs)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = bt
	if bt == 0 {
		d = bs
		goto b
	}
	dH = *(*int32)(unsafe.Add(a, uint32(l0)))
	dI = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	dJ = Fn9248(m, dH, dI, 0)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	dL = *(*int32)(unsafe.Add(a, uint32(l0)))
	dM = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	dO = Fn1692(m, dL, dM, dN)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if dO != dQ {
		goto M
	}
	Fn1700(m, l0)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	d = 1
b:
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	*(*int32)(unsafe.Add(a, uint32(l0)+356)) = dY - 1
	N = d
f:
	m.G0 = b + 160
	return N
n:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1 + af
	Fn1686(m, 0, l0, 2, 9243555, b+32)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	d = t
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1 + i
	Fn1686(m, 0, l0, 2, 9243489, b+16)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	d = q
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	bu = 2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1 + bu
	bv = 0
	Fn1686(m, bv, l0, bu, 9243422, b)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	d = bv
	goto b
v:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	ap = bz
	goto y
w:
	P = f << (uint(an) % 32)
	goto x
a:
	return 0
l:
	S = Fn9235(m, at, au+1, 1)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if 4294967293 < uint32(S-1) {
		d = q
		goto b
	}
	if S == 0 {
		goto l
	}
	av = S + 1
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 8653426
	Fn1686(m, 0, l0, 2, 8580213, b+144)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	d = q
	goto b
C:
	d = 0
	goto b
E:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(C-1))))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(C-3))))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(C-2))))
	Y = bT | (bU<<16 | bV<<24 | bW<<8)
	goto F
G:
	u = aH
	Z = 0
	h = i
	aa = A
N:
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY+f*12)+8))
	c = bZ + Z
	if u != 0 {
		goto O
	}
	aI = 3
P:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(c+aI))))
	if u != 0 {
		goto Q
	}
	aJ = 2
R:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(c+aJ))))
	r = b0<<8 | b1
	if u != 0 {
		goto S
	}
	aK = 4
T:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(c+aK))))
	if u != 0 {
		goto U
	}
	aL = 5
V:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(c+aL))))
	ab = b2 | b3<<8
	if 14 <= uint32(ab) {
		goto W
	}
	k = u
	ae = ab
X:
	if k != 0 {
		goto Y
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c+6)))
	aU = cj
Z:
	dZ = int64(*(*int32)(unsafe.Add(a, uint32(ae<<2)+uint32(_consts[2]))))
	z = dZ * base.I64_extend_i32_u(aU)
	if 2147483648 <= z {
		goto aa
	}
	aV = base.I32_wrap_i64(z)
	if uint32(aV) <= 4 {
		goto ab
	}
	if k != 0 {
		goto ac
	}
	cD = *(*int32)(unsafe.Add(a, uint32(c+10)))
	F = cD
ad:
	if z+base.I64_extend_i32_u(F) <= 2147483647 {
		goto ae
	}
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = z
	Fn1686(m, 0, l0, 2, 8480230, b+112)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	d = t
	goto b
af:
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	p = l
	ba = cF
	goto H
O:
	aI = 2
	goto P
Q:
	aJ = 3
	goto R
S:
	aK = 5
	goto T
U:
	aL = 4
	goto V
W:
	y = Fn1683(m, am)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	aM = 0
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if b5&4 != 0 {
		goto ag
	}
	aO = *(*int32)(unsafe.Add(a, uint32(y)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(aO+(b9|r)<<2)))
	if aP == -1 {
		ac = aM
		goto g
	}
	aQ = aP
ah:
	D = aQ + aO
	ca = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if ca != r {
		goto o
	}
	cb = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if cb != 0 {
		goto o
	}
	E = D
p:
	if E != 0 {
		goto ai
	}
	ad = 0
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = r
	if ad != 0 {
		goto ak
	}
	aS = 8767397
al:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aS
	Fn1686(m, 0, l0, 8, 9103352, b+128)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	k = ce
	ae = 1
	goto X
g:
	E = ac
	goto p
ag:
	b6 = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if uint32(r) < uint32(b6) {
		goto am
	}
an:
	E = 0
	goto p
am:
	b7 = *(*int32)(unsafe.Add(a, uint32(y)+16))
	aN = b7 + r<<4
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+8)))
	if b8 != 0 {
		ac = aN
		goto g
	}
	goto an
ao:
	ac = aM
	goto g
o:
	aR = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if aR != -1 {
		aQ = aR
		goto ah
	}
	goto ao
ai:
	cc = *(*int32)(unsafe.Add(a, uint32(E)))
	ad = cc
	goto aj
ak:
	aS = ad
	goto al
Y:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(c+9))))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(c+7))))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(c+6))))
	aT = 8
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(c+aT))))
	aU = cf | (cg<<16 | ch<<24 | ci<<(uint(aT)%32))
	goto Z
aa:
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = z
	Fn1686(m, 0, l0, 2, 9014452, b+96)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	d = t
	goto b
d:
	a9 = Z + 12
	if az*3072+aA*12 != a9 {
		u = k
		Z = a9
		h = l
		aa = o
		goto N
	}
	goto af
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = e
	l = h
	o = e
	goto d
ab:
	switch ae - 3 {
	case 0:
		goto ap
	case 1:
		goto aq
	default:
		e = aa
	case 5:
		goto ar
	case 6:
		goto as
	}
e:
	switch r - 256 {
	case 0:
		goto q
	case 1:
		goto r
	case 2, 3, 4, 5:
		l = h
		o = e
		goto d
	case 6:
		goto at
	default:
	}
	switch r - 40962 {
	case 0:
		goto q
	case 1:
		goto r
	default:
		l = h
		o = e
		goto d
	}
as:
	if k != 0 {
		goto au
	}
	cy = *(*int32)(unsafe.Add(a, uint32(c+10)))
	e = cy
	goto e
aq:
	if k != 0 {
		goto av
	}
	ct = *(*int32)(unsafe.Add(a, uint32(c+10)))
	e = ct
	goto e
ar:
	a0 = c + 10
	a1 = c + 11
	if k != 0 {
		goto aw
	}
	a2 = a1
ax:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if k != 0 {
		goto ay
	}
	a3 = a0
az:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	e = base.I32_extend16_s(cn<<8 | co)
	goto e
ap:
	aW = c + 10
	aX = c + 11
	if k != 0 {
		goto aA
	}
	aY = aX
aB:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if k != 0 {
		goto aC
	}
	aZ = aW
aD:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	e = cl<<8 | cm
	goto e
aA:
	aY = aW
	goto aB
aC:
	aZ = aX
	goto aD
aw:
	a2 = a0
	goto ax
ay:
	a3 = a1
	goto az
av:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(c+13))))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(c+11))))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(c+10))))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(c+12))))
	e = cp | (cq<<16 | cr<<24 | cs<<8)
	goto e
au:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(c+13))))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(c+11))))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(c+10))))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(c+12))))
	e = cu | (cv<<16 | cw<<24 | cx<<8)
	goto e
at:
	if 8 < uint32(e) {
		l = h
		o = e
		goto d
	}
	a4 = int32(1) << (uint(e) % 32)
	if a4&364 == 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 1
	l = h
	o = e
	goto d
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e
	l = h
	o = e
	goto d
aE:
	if a4&19 == 0 {
		l = h
		o = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	l = h
	o = e
	goto d
ac:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(c+13))))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(c+11))))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(c+10))))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(c+12))))
	F = cz | (cA<<16 | cB<<24 | cC<<8)
	goto ad
ae:
	a5 = F + aV
	a6 = l1 + h
	if uint32(a6) < uint32(a5) {
		goto aF
	}
	a7 = h
aG:
	if F == a6 {
		goto aH
	}
	a8 = h
aI:
	l = a8
	o = aa
	goto d
aF:
	a7 = a5 - l1
	goto aG
aH:
	a8 = a7
	goto aI
I:
	if base.B2i32(uint32(l1) <= uint32(v-p))&base.B2i32(uint32(p) <= uint32(v)) == 0 {
		goto aJ
	}
	cH = m.G0
	G = cH - 16
	m.G0 = G
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+368))
	if cI <= f {
		goto aK
	}
	bb = f * 12
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	cL = *(*int32)(unsafe.Add(a, uint32(bb+cK)+8))
	bc = Fn9502(m, cL, 1, p, 0)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if bc == 0 {
		goto aL
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	bd = cN + bb
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = p
	ag = 0
s:
	m.G0 = G + 16
	if ag != 0 {
		d = t
		goto b
	}
	cO = *(*int32)(unsafe.Add(a, uint32(l0)))
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP+f*12)+8))
	cR = Fn1692(m, cO, cQ+i, p-i)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto J
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v
	Fn1686(m, 0, l0, 2, 9243698, b+48)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	d = t
	goto b
aK:
	*(*int32)(unsafe.Add(a, uint32(G))) = 8653426
	Fn1686(m, 0, l0, 2, 8580213, G)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	ag = -1
	goto s
aL:
	ag = -1
	goto s
K:
	be = 0
	ah = 13
	H = be
	bf = B
aM:
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	I = *(*int32)(unsafe.Add(a, uint32(cT+f*12)+8))
	w = I + ah
	ai = w - 11
	bg = w - 10
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if aj != 0 {
		goto aN
	}
	bh = bg
aO:
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	if aj != 0 {
		goto aP
	}
	bi = ai
aQ:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	n = cU<<8 | cV
	bj = base.B2i32(34852 < uint32(n))
	if bj == 0 {
		goto aR
	}
	if n == 40965 {
		goto h
	}
	if n != 34853 {
		goto t
	}
h:
	if bj == 0 {
		goto aS
	}
	if n != 40965 {
		goto aT
	}
	J = 10
	K = 1024
i:
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = K | cW
	g = J
u:
	bk = w - 3
	if aj != 0 {
		goto aU
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = c1
aV:
	c2 = Fn1694(m, l0, bl, g)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	if l2 == 4 {
		j = g
		goto c
	}
	if n != 330 {
		j = g
		goto c
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if c4 == 0 {
		j = g
		goto c
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if c5 == 0 {
		j = g
		goto c
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if c6 == 0 {
		j = g
		goto c
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if c7 == 0 {
		j = g
		goto c
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if c8 != 0 {
		j = g
		goto c
	}
	c9 = Fn1699(m, l0)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	if c9 == 0 {
		j = g
		goto c
	}
	bm = 0
	db = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	bn = Fn9499(m, db, 1, bm)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = bn
	if bn == 0 {
		d = bm
		goto b
	}
	dd = *(*int32)(unsafe.Add(a, uint32(l0)))
	de = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	df = Fn9248(m, dd, de, 0)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l0)))
	di = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	dk = Fn1692(m, dh, di, dj)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if dk != dm {
		goto aW
	}
	Fn1700(m, l0)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	j = g
c:
	br = bf - 1
	if br != 0 {
		ah = ah + 12
		H = j
		bf = br
		goto aM
	}
	goto L
t:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = I + p
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = I + (be - l1)
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	*(*int32)(unsafe.Add(a, uint32(l0)+360)) = bo + 1
	if 1001 <= bo {
		goto aX
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if 11 <= bp {
		goto aY
	}
	dt = *(*int32)(unsafe.Add(a, _consts[0]))
	if dt != 0 {
		L = 0
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+356)) = bp + 1
	bq = 0
	du = Fn1702(m, l0, ai, b+148, bq, l2, bq, am)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	dw = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	*(*int32)(unsafe.Add(a, uint32(l0)+356)) = dw - 1
	L = du
j:
	if L == 0 {
		d = 0
		goto b
	}
	j = H
	goto c
aN:
	bh = ai
	goto aO
aP:
	bi = bg
	goto aQ
aR:
	if n == 330 {
		goto h
	}
	if n == 34665 {
		goto h
	}
	goto t
aZ:
	J = 4
	K = 16
	goto i
aS:
	if n == 330 {
		goto aZ
	}
	if n != 34665 {
		g = H
		goto u
	}
	J = 7
	K = 128
	goto i
aT:
	if n != 34853 {
		g = H
		goto u
	}
	J = 9
	K = 512
	goto i
aU:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(w-2))))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(w-1))))
	bl = cX | (cY<<16 | cZ<<24 | c0<<8)
	goto aV
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 8932236
	Fn1686(m, 0, l0, 2, 8580213, b+80)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	do = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	Fn9438(m, do)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = 0
	j = g
	goto c
aX:
	Fn1686(m, 8893361, l0, 2, 8932012, 0)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	L = 0
	goto j
aY:
	Fn1686(m, 8893361, l0, 2, 8932175, 0)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	L = 0
	goto j
M:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 8932236
	Fn1686(m, 0, l0, 2, 8580213, b - -64)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	dS = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	Fn9438(m, dS)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = 0
	d = 1
	goto b
}
func Fn1967(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var dj, c, bq, dk, R, dl, S, o, dm, dn, T, do, br, dp, ay, az int32
	var bs, bt, bu, U, bv, V, bw, dq, aA, dr, ds, dt, aB, du, dv, bx int32
	var by, dw, v, dx, dy, dz, e, p, aC, H, bz, dA, dB, dC, bA, dD int32
	var bB, dE, bC, bD, W, dF, dG, bE, aD, w, bF, bG, dH, aE, aF, dI int32
	var dJ, dK, bH, l, dL, X, dM, dN, dO, dP, bI, dQ, Y, dR, dS, dT int32
	var dU, bJ, dV, Z, dW, dX, dY, dZ, bK, d0, aa, d1, d2, d3, d4, bL int32
	var aG, s, bM, d5, f, d, d6, bN, bO, ab, d7, n, i, ac, I, J int32
	var bP, aH, bQ, aI, aJ, d8, bR, aK, aL, bS, aM, aN, d9, bT, aO, ad int32
	var aP, bU, ea, eb, ec, x, bV, ed, ee, k, g, bW, j, ef, b, eg int32
	var eh, ei, ej, ae, af, ag, bX, ah, ai, aj, ak, bY, al, ek, aQ, bZ int32
	var b0, b1, b2, el, aR, b3, b4, b5, aS, em, en, eo, ep, eq, er, es int32
	var aT, aU, et, b6, b7, eu, b8, b9, aV, ev, am, ca, cb, aW, ew, an int32
	var cc, cd, aX, ce, cf, aY, cg, ex, aZ, y, ey, z, ez, A, ch, a0 int32
	var ci, cj, ao, ck, ap, cl, cm, eA, K, aq, cn, co, B, cp, eB, cq int32
	var eC, a1, cr, cs, ct, q, eD, eE, eF, eG, eH, eI, cu, cv, r, cw int32
	var cx, C, eJ, cy, eK, cz, eL, a2, D, eM, a3, cA, cB, cC, cD, t int32
	var E, a4, eN, eO, eP, eQ, cE, L, cF, cG, cH, a5, a6, u, a7, a8 int32
	var a9, ba, cI, cJ, cK, cL, cM, bb, eR, ar, cN, cO, bc, eS, as, cP int32
	var cQ, bd, cR, cS, be, cT, N, O, at, au, P, Q, av, eT, eU, cU int32
	var cV, cW, cX, cY, bf, F, G, bg, cZ, eV, eW, eX, eY, eZ, e0, e1 int32
	var e2, e3, h int32
	var e4, e5, aw, e6, e7, c0, c1, c2, c3, bh, bi, bj, c4, bk, c5, e8 float64
	var c6, e9, fa, c7, ax, c8, fb, c9, fc, da, fd, db, fe, ff, fg, fh float64
	var fi, dc, fj, dd, fk, fl, fm, fn, fo, bl, fp, bm, fq, de, fr, df float64
	var fs, ft, fu, fv, fw, bn, fx, bo float64
	var fy, dg, dh, bp, di int64
	_, _ = eb, eW
	dj = m.G0
	c = dj - 112
	m.G0 = c
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if bq&-2 != 2 {
		goto w
	}
	S = l0 + 48
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if dm == 8 {
		goto x
	}
	aA = o
y:
	if aA == 0 {
		goto z
	}
	ds = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	Fn9525(m, 3, 1, ds+16, 0, S)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	h = c
b:
	m.G0 = h + 112
	return
w:
	Fn9524(m, 2, 3)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	R = 0
	Fn9525(m, 1, R, R, R, R)
	a = m.M
	dl = m.ExcPending
	if dl == 0 {
		h = c
		goto b
	}
a:
	return
h:
	aB = l0 - -64
	du = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if du != 7 {
		goto A
	}
	if bq == 2 {
		goto n
	}
	bx = l0 + 80
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if by == 7 {
		v = bx
		goto o
	}
	if by == 1 {
		goto n
	}
	Fn9525(m, 9, 3, 0, 7, bx)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	h = c
	goto b
x:
	if o == 0 {
		goto h
	}
	dn = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(dn)+16))
	if T == o {
		goto h
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if do&1 != 0 {
		goto B
	}
	bu = T
C:
	U = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	bv = base.B2i32(U == o)
	if U == o {
		V = bv
		goto i
	}
	if U != 0 {
		bu = U
		goto C
	}
	V = bv
i:
	bw = V
D:
	if bw != 0 {
		goto h
	}
	dq = *(*int32)(unsafe.Add(a, _consts[3]))
	aA = dq
	goto y
B:
	br = *(*int32)(unsafe.Add(a, uint32(T)+272))
	if br == 0 {
		goto E
	}
	dp = *(*int32)(unsafe.Add(a, uint32(T)+288))
	ay = dp
	az = br - 1
F:
	bs = *(*int32)(unsafe.Add(a, uint32(ay)))
	bt = base.B2i32(bs == o)
	if bs == o {
		V = bt
		goto i
	}
	if az != 0 {
		ay = ay + 4
		az = az - 1
		goto F
	}
	V = bt
	goto i
E:
	bw = 0
	goto D
z:
	Fn9525(m, 9, 1, 0, 18, S)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	h = c
	goto b
A:
	Fn9525(m, 9, 2, 0, 6, aB)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	h = c
	goto b
o:
	dx = *(*int32)(unsafe.Add(a, uint32(aB)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+24))
	if dy == 6 {
		goto G
	}
	Fn9533(m, 2, 8505105, 0)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	h = c
	goto b
n:
	v = 0
	goto o
H:
	Fn9533(m, 3, 8410719, 0)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	h = c
	goto b
I:
	Fn9533(m, 3, 8410768, 0)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	h = c
	goto b
J:
	Fn9533(m, 3, 8410678, 0)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	h = c
	goto b
K:
	Fn9533(m, 3, 8410698, 0)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	h = c
	goto b
G:
	dz = *(*int32)(unsafe.Add(a, uint32(S)))
	e = *(*int32)(unsafe.Add(a, uint32(dz-8)))
	p = 0
	aC = c + 32
L:
	H = *(*int32)(unsafe.Add(a, uint32(aB)))
	bz = 0
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if dA&4 != 0 {
		goto M
	}
	bB = *(*int32)(unsafe.Add(a, uint32(H)+16))
	dE = *(*int32)(unsafe.Add(a, uint32(H)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(bB+(dE|p)<<2)))
	if bC == -1 {
		aD = bz
		goto j
	}
	bD = bC
N:
	W = bD + bB
	dF = *(*int32)(unsafe.Add(a, uint32(W)+16))
	if dF != p {
		goto p
	}
	dG = *(*int32)(unsafe.Add(a, uint32(W)+20))
	if dG != 0 {
		goto p
	}
	w = W
q:
	if w == 0 {
		goto r
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if bF == 10 {
		goto O
	}
	aE = w
	aF = bF
P:
	if uint32((aF-4)&255) <= 2 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = p
	Fn9532(m, 3, 8733312, c+16)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	h = c
	goto b
R:
	l = c + 108
	if v != 0 {
		goto S
	}
	aG = 0
T:
	s = c + 32
	bM = 0
	d5 = m.G0
	f = d5 - 80
	m.G0 = f
	if aG == bM {
		goto U
	}
	d = aG
V:
	d6 = Fn1999(m, d, s, f+16)
	a = m.M
	if d6 != 0 {
		goto W
	}
	cU = f
	cV = l1
	cW = l
	cX = c
X:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY
	bf = cU
	F = cV
	G = cX
	bg = cY
s:
	m.G0 = bf + 80
	if bg == 0 {
		goto Y
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(G)+108))
	if cZ == 0 {
		goto Z
	}
	eV = *(*int32)(unsafe.Add(a, _consts[3]))
	eW = Fn9569(m, F, eV)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	eY = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(eY-8))) = cZ
	h = G
	goto b
r:
	bH = p + 1
	if bH != 6 {
		p = bH
		aC = aC + 8
		goto L
	}
	goto R
j:
	w = aD
	goto q
M:
	dB = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if uint32(p) < uint32(dB) {
		goto aa
	}
ab:
	w = 0
	goto q
aa:
	dC = *(*int32)(unsafe.Add(a, uint32(H)+16))
	bA = dC + p<<4
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+8)))
	if dD != 0 {
		aD = bA
		goto j
	}
	goto ab
ac:
	aD = bz
	goto j
p:
	bE = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if bE != -1 {
		bD = bE
		goto N
	}
	goto ac
O:
	bG = *(*int32)(unsafe.Add(a, uint32(w)))
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+16)))
	aE = bG + 8
	aF = dH
	goto P
Q:
	if aF&255 == 5 {
		goto ad
	}
	e5 = Fn11645(m, aE)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	aw = e5
ae:
	*(*float64)(unsafe.Add(a, uint32(aC))) = aw
	if base.F64_lt(aw, float64(-2.147483648e+09))|base.F64_gt(aw, float64(2.147483647e+09)) == 0 {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 9223372034707292160
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	Fn9533(m, 2, 8957662, c)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	h = c
	goto b
ad:
	e4 = *(*float64)(unsafe.Add(a, uint32(aE)))
	aw = e4
	goto ae
S:
	dL = *(*int32)(unsafe.Add(a, uint32(v)))
	X = Fn11250(m, dL, 8422345, 1)
	a = m.M
	if X == 0 {
		goto K
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(X)+8)))
	if dM == 4 {
		goto af
	}
	dO = Fn11633(m, X, 0)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	bI = dO
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = bI
	dQ = *(*int32)(unsafe.Add(a, uint32(v)))
	Y = Fn11250(m, dQ, 8415594, 1)
	a = m.M
	if Y == 0 {
		goto J
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+8)))
	if dR == 4 {
		goto ah
	}
	dT = Fn11633(m, Y, 0)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	bJ = dT
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = bJ
	dV = *(*int32)(unsafe.Add(a, uint32(v)))
	Z = Fn11250(m, dV, 8737465, 5)
	a = m.M
	if Z == 0 {
		goto I
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+8)))
	if dW == 4 {
		goto aj
	}
	dY = Fn11633(m, Z, 0)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	bK = dY
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = bK
	d0 = *(*int32)(unsafe.Add(a, uint32(v)))
	aa = Fn11250(m, d0, 8478678, 6)
	a = m.M
	if aa == 0 {
		goto H
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+8)))
	if d1 == 4 {
		goto al
	}
	d3 = Fn11633(m, aa, 0)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	bL = d3
am:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = bL
	aG = c + 92
	goto T
af:
	dN = *(*int32)(unsafe.Add(a, uint32(X)))
	bI = dN
	goto ag
ah:
	dS = *(*int32)(unsafe.Add(a, uint32(Y)))
	bJ = dS
	goto ai
aj:
	dX = *(*int32)(unsafe.Add(a, uint32(Z)))
	bK = dX
	goto ak
al:
	d2 = *(*int32)(unsafe.Add(a, uint32(aa)))
	bL = d2
	goto am
U:
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	fy = *(*int64)(unsafe.Add(a, uint32(e)+4))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = fy
	d = f
	goto V
W:
	bN = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bO = *(*int32)(unsafe.Add(a, uint32(f)+28))
	ab = Fn2107(m, bN, bO)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ab
	if ab == 0 {
		bf = f
		F = l1
		G = c
		bg = bM
		goto s
	}
	n = 1
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[4]))) = n
	i = 0
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[5]))) = i
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	I = bN - n
	J = bO - n
	bP = 2130706432
	if i != I {
		goto t
	}
	if i != J {
		goto t
	}
	Fn2115(m, ac, i, i, bP)
	a = m.M
an:
	ea = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[6])))
	if ea == 0 {
		goto ao
	}
ap:
	x = f + 32
	bV = 0
	ed = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ee = *(*int32)(unsafe.Add(a, uint32(f)+20))
	dg = 0
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = dg
	dh = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(x))) = dh
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = dg
	*(*float64)(unsafe.Add(a, uint32(x)+40)) = base.F64_convert_i32_s(bV - ee)
	*(*float64)(unsafe.Add(a, uint32(x)+32)) = base.F64_convert_i32_s(bV - ed)
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = dh
	k = f + 32
	e6 = *(*float64)(unsafe.Add(a, uint32(k)+32))
	e7 = *(*float64)(unsafe.Add(a, uint32(k)+40))
	c0 = *(*float64)(unsafe.Add(a, uint32(s)+32))
	c1 = *(*float64)(unsafe.Add(a, uint32(s)+40))
	c2 = *(*float64)(unsafe.Add(a, uint32(s)))
	c3 = *(*float64)(unsafe.Add(a, uint32(s)+8))
	bh = *(*float64)(unsafe.Add(a, uint32(k)))
	bi = *(*float64)(unsafe.Add(a, uint32(k)+16))
	bj = *(*float64)(unsafe.Add(a, uint32(k)+8))
	c4 = *(*float64)(unsafe.Add(a, uint32(s)+16))
	bk = *(*float64)(unsafe.Add(a, uint32(k)+24))
	c5 = *(*float64)(unsafe.Add(a, uint32(s)+24))
	*(*float64)(unsafe.Add(a, uint32(k)+24)) = base.F64_add(base.F64_mul(bj, c4), base.F64_mul(bk, c5))
	*(*float64)(unsafe.Add(a, uint32(k)+16)) = base.F64_add(base.F64_mul(bh, c4), base.F64_mul(bi, c5))
	*(*float64)(unsafe.Add(a, uint32(k)+8)) = base.F64_add(base.F64_mul(c2, bj), base.F64_mul(c3, bk))
	*(*float64)(unsafe.Add(a, uint32(k))) = base.F64_add(base.F64_mul(c2, bh), base.F64_mul(c3, bi))
	*(*float64)(unsafe.Add(a, uint32(k)+40)) = base.F64_add(e7, base.F64_add(base.F64_mul(bj, c0), base.F64_mul(bk, c1)))
	*(*float64)(unsafe.Add(a, uint32(k)+32)) = base.F64_add(e6, base.F64_add(base.F64_mul(bh, c0), base.F64_mul(bi, c1)))
	g = *(*int32)(unsafe.Add(a, uint32(l)))
	bW = 32
	j = f + bW
	ef = m.G0
	b = ef - 112
	m.G0 = b
	eg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b+48))) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b+bW))) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ej
	ae = *(*int32)(unsafe.Add(a, uint32(b)+16))
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ag < af {
		goto aq
	}
	bX = ag
ar:
	if ae < af {
		goto as
	}
	ah = bX
at:
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ak < aj {
		goto au
	}
	bY = ak
av:
	if ai < aj {
		goto aw
	}
	al = bY
ax:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = al
	ek = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aQ = aj + ek - 1
	if ak < aQ {
		goto ay
	}
	bZ = ak
az:
	if ai < aQ {
		goto aA
	}
	b0 = bZ
aB:
	b1 = 1
	b2 = b0 - al + b1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b2
	el = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aR = af + el - b1
	if ag < aR {
		goto aC
	}
	b3 = ag
aD:
	if ae < aR {
		goto aE
	}
	b4 = b3
aF:
	b5 = b4 - ah + 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b5
	aS = 0
	if aS < ah {
		goto f
	}
	if 0 < al {
		goto f
	}
	em = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if b5 < em {
		goto f
	}
	en = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if b2 < en {
		goto f
	}
	eo = Fn1999(m, d, j, b)
	a = m.M
	if eo != 0 {
		aZ = 1
		goto u
	}
	N = f
	O = l1
	at = b
	au = aS
	P = l
	Q = c
	av = n
k:
	m.G0 = at + 112
	if au != 0 {
		bf = N
		F = O
		G = Q
		bg = av
		goto s
	}
	eT = *(*int32)(unsafe.Add(a, uint32(P)))
	Fn2108(m, eT)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	cU = N
	cV = O
	cW = P
	cX = Q
	goto X
t:
	if i < J {
		goto aG
	}
	aH = J
aH:
	bQ = 0
	if bQ < aH {
		goto aI
	}
	aI = bQ
aJ:
	if J < i {
		goto aK
	}
	aJ = J
aL:
	d8 = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	bR = d8 - 1
	if aJ < bR {
		goto aM
	}
	aK = bR
aN:
	if aK < aI {
		goto v
	}
	if i < I {
		goto aO
	}
	aL = I
aP:
	bS = 0
	if bS < aL {
		goto aQ
	}
	aM = bS
aR:
	if I < i {
		goto aS
	}
	aN = I
aT:
	d9 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	bT = d9 - 1
	if aN < bT {
		goto aU
	}
	aO = bT
aV:
	if aO < aM {
		goto v
	}
	ad = aI
aW:
	aP = aM
aX:
	Fn2115(m, ac, aP, ad, bP)
	a = m.M
	bU = aP + 1
	if aO+1 != bU {
		aP = bU
		goto aX
	}
	if ad < aK {
		ad = ad + 1
		goto aW
	}
v:
	goto an
aG:
	aH = i
	goto aH
aI:
	aI = aH
	goto aJ
aK:
	aJ = i
	goto aL
aM:
	aK = aJ
	goto aN
aO:
	aL = i
	goto aP
aQ:
	aM = aL
	goto aR
aS:
	aN = i
	goto aT
aU:
	aO = aN
	goto aV
ao:
	eb = Fn2139(m, e)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	goto ap
aq:
	bX = af
	goto ar
as:
	ah = ae
	goto at
au:
	bY = aj
	goto av
aw:
	al = ai
	goto ax
ay:
	bZ = aQ
	goto az
aA:
	b0 = ai
	goto aB
aC:
	b3 = aR
	goto aD
aE:
	b4 = ae
	goto aF
l:
	cI = *(*int32)(unsafe.Add(a, uint32(u)+108))
	cJ = *(*int32)(unsafe.Add(a, uint32(u)+104))
	cK = *(*int32)(unsafe.Add(a, uint32(u)+100))
	cL = *(*int32)(unsafe.Add(a, uint32(u)+96))
	cM = 0
	if cM < cL {
		goto aY
	}
	bb = cM
aZ:
	eR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ar = eR - 1
	if bb < ar {
		goto a0
	}
	cN = ar
a1:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[10]))) = cN
	cO = 0
	if cO < cK {
		goto a2
	}
	bc = cO
a3:
	eS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	as = eS - 1
	if bc < as {
		goto a4
	}
	cP = as
a5:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[9]))) = cP
	cQ = 0
	if cQ < cJ {
		goto a6
	}
	bd = cQ
a7:
	if bd < ar {
		goto a8
	}
	cR = ar
a9:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[8]))) = cR
	cS = 0
	if cS < cI {
		goto ba
	}
	be = cS
bb:
	if be < as {
		goto bc
	}
	cT = as
bd:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[7]))) = cT
	N = a5
	O = a6
	at = u
	au = a7
	P = a8
	Q = a9
	av = ba
	goto k
u:
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(b)+12))
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	ez = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e8 = *(*float64)(unsafe.Add(a, uint32(j)))
	c6 = *(*float64)(unsafe.Add(a, uint32(j)+24))
	e9 = *(*float64)(unsafe.Add(a, uint32(j)+8))
	fa = *(*float64)(unsafe.Add(a, uint32(j)+16))
	c7 = base.F64_sub(base.F64_mul(e8, c6), base.F64_mul(e9, fa))
	bp = base.I64_reinterpret_f64(c7) & 9223372036854775807
	di = 9218868437227405312
	if base.B2i32(bp == 0)|base.B2i32(bp == di)|base.B2i32(uint64(di) < uint64(bp)) != 0 {
		goto be
	}
	A = b + 48
	ax = base.F64_div(float64(1), c7)
	c8 = base.F64_mul(c6, ax)
	*(*float64)(unsafe.Add(a, uint32(A))) = c8
	fb = *(*float64)(unsafe.Add(a, uint32(j)+8))
	c9 = base.F64_mul(ax, base.F64_neg(fb))
	*(*float64)(unsafe.Add(a, uint32(A)+8)) = c9
	fc = *(*float64)(unsafe.Add(a, uint32(j)+16))
	da = base.F64_mul(ax, base.F64_neg(fc))
	*(*float64)(unsafe.Add(a, uint32(A)+16)) = da
	fd = *(*float64)(unsafe.Add(a, uint32(j)))
	db = base.F64_mul(ax, fd)
	*(*float64)(unsafe.Add(a, uint32(A)+24)) = db
	fe = *(*float64)(unsafe.Add(a, uint32(j)+32))
	ff = *(*float64)(unsafe.Add(a, uint32(j)+40))
	*(*float64)(unsafe.Add(a, uint32(A)+32)) = base.F64_sub(base.F64_mul(c8, base.F64_neg(fe)), base.F64_mul(da, ff))
	fg = *(*float64)(unsafe.Add(a, uint32(j)+32))
	fh = *(*float64)(unsafe.Add(a, uint32(j)+40))
	*(*float64)(unsafe.Add(a, uint32(A)+40)) = base.F64_sub(base.F64_mul(c9, base.F64_neg(fg)), base.F64_mul(db, fh))
	ch = 1
bf:
	if ch == 0 {
		goto bg
	}
	ci = 31
	cj = y >> (uint(ci) % 32)
	ao = y ^ cj - cj + ey
	ck = z >> (uint(ci) % 32)
	ap = z ^ ck - ck + ez
	cl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(d)))
	eA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[5])))
	if eA != 0 {
		goto bh
	}
	if ao < y {
		goto m
	}
	ct = g + 6200
	q = y
bi:
	*(*float64)(unsafe.Add(a, uint32(b)+40)) = base.F64_add(base.F64_convert_i32_s(q), float64(0.5))
	if q < 0 {
		goto d
	}
	eD = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if eD <= q {
		goto d
	}
	eE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[6])))
	if eE != 0 {
		goto bj
	}
	eH = *(*int32)(unsafe.Add(a, uint32(g)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH+q<<2)))
	cu = eI
	cv = 0
bk:
	if ap < z {
		goto d
	}
	r = z
bl:
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_add(base.F64_convert_i32_s(r), float64(0.5))
	cw = b + 16
	cx = b + 32
	C = b + 48
	fq = *(*float64)(unsafe.Add(a, uint32(C)+32))
	de = *(*float64)(unsafe.Add(a, uint32(cx)))
	fr = *(*float64)(unsafe.Add(a, uint32(C)))
	df = *(*float64)(unsafe.Add(a, uint32(cx)+8))
	fs = *(*float64)(unsafe.Add(a, uint32(C)+16))
	*(*float64)(unsafe.Add(a, uint32(cw))) = base.F64_add(fq, base.F64_add(base.F64_mul(de, fr), base.F64_mul(df, fs)))
	ft = *(*float64)(unsafe.Add(a, uint32(C)+40))
	fu = *(*float64)(unsafe.Add(a, uint32(C)+8))
	fv = *(*float64)(unsafe.Add(a, uint32(C)+24))
	*(*float64)(unsafe.Add(a, uint32(cw)+8)) = base.F64_add(ft, base.F64_add(base.F64_mul(de, fu), base.F64_mul(df, fv)))
	if r < 0 {
		goto d
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if eJ <= r {
		goto d
	}
	fw = *(*float64)(unsafe.Add(a, uint32(b)+16))
	bn = base.F64_add(fw, base.F64_convert_i32_s(cm))
	cy = *(*int32)(unsafe.Add(a, uint32(d)))
	if base.F64_ge(bn, base.F64_add(base.F64_convert_i32_s(cy), float64(-2))) == 0 {
		goto c
	}
	eK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if base.F64_le(bn, base.F64_add(base.F64_convert_i32_s(cy+eK-1), float64(2))) == 0 {
		goto c
	}
	fx = *(*float64)(unsafe.Add(a, uint32(b)+24))
	bo = base.F64_add(fx, base.F64_convert_i32_s(cl))
	cz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if base.F64_ge(bo, base.F64_add(base.F64_convert_i32_s(cz), float64(-2))) == 0 {
		goto c
	}
	eL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.F64_le(bo, base.F64_add(base.F64_convert_i32_s(cz+eL-1), float64(2))) == 0 {
		goto c
	}
	a2 = 2130706432
	D = Fn2000(m, e, bn, bo, a2, d)
	a = m.M
	if D&a2 == a2 {
		goto c
	}
	eM = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[6])))
	if eM != 0 {
		goto bm
	}
	a3 = 255
	cA = D & a3
	cB = int32(uint32(D) >> 24)
	cC = int32(uint32(D)>>8) & a3
	cD = int32(uint32(D)>>16) & a3
	t = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if 0 < t {
		goto bn
	}
bo:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = t + 1
	L = t << 2
	*(*int32)(unsafe.Add(a, uint32(g+1040+L))) = cC
	*(*int32)(unsafe.Add(a, uint32(L+(g+16)))) = cD
	*(*int32)(unsafe.Add(a, uint32(L+(g+2064)))) = cA
	*(*int32)(unsafe.Add(a, uint32(L+ct))) = cB
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(L+(g+3088)))) = cF
	if t < cF {
		goto c
	}
	cG = t
bp:
	*(*uint8)(unsafe.Add(a, uint32(r+cu))) = uint8(cG)
c:
	if r != ap {
		r = r + 1
		goto bl
	}
d:
	if q != ao {
		q = q + 1
		goto bi
	}
m:
	cH = 1
	if aZ != 0 {
		N = f
		O = l1
		at = b
		au = cH
		P = l
		Q = c
		av = n
		goto k
	}
	a5 = f
	a6 = l1
	u = b
	a7 = cH
	a8 = l
	a9 = c
	ba = n
	goto l
f:
	ep = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b+108))) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b+104))) = eq
	er = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b+100))) = er
	es = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b+96))) = es
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	et = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b6 = 1
	b7 = aT + et - b6
	eu = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b8 = aU + eu - b6
	b9 = 0
	if b9 < b8 {
		goto bq
	}
	aV = b9
br:
	ev = *(*int32)(unsafe.Add(a, uint32(e)+8))
	am = ev - 1
	if aV < am {
		goto bs
	}
	ca = am
bt:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[10]))) = ca
	cb = 0
	if cb < b7 {
		goto bu
	}
	aW = cb
bv:
	ew = *(*int32)(unsafe.Add(a, uint32(e)+4))
	an = ew - 1
	if aW < an {
		goto bw
	}
	cc = an
bx:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[9]))) = cc
	cd = 0
	if cd < aU {
		goto by
	}
	aX = cd
bz:
	if aX < am {
		goto bA
	}
	ce = am
bB:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[8]))) = ce
	cf = 0
	if cf < aT {
		goto bC
	}
	aY = cf
bD:
	if aY < an {
		goto bE
	}
	cg = an
bF:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[7]))) = cg
	ex = Fn1999(m, d, j, b)
	a = m.M
	if ex == 0 {
		a5 = f
		a6 = l1
		u = b
		a7 = aS
		a8 = l
		a9 = c
		ba = n
		goto l
	}
	aZ = 0
	goto u
bq:
	aV = b8
	goto br
bs:
	ca = aV
	goto bt
bu:
	aW = b7
	goto bv
bw:
	cc = aW
	goto bx
by:
	aX = aU
	goto bz
bA:
	ce = aX
	goto bB
bC:
	aY = aT
	goto bD
bE:
	cg = aY
	goto bF
be:
	ch = 0
	goto bf
bg:
	a0 = 0
	if aZ == a0 {
		a5 = f
		a6 = l1
		u = b
		a7 = a0
		a8 = l
		a9 = c
		ba = n
		goto l
	}
	N = f
	O = l1
	at = b
	au = a0
	P = l
	Q = c
	av = n
	goto k
bh:
	if ao < y {
		goto m
	}
	K = y
bG:
	*(*float64)(unsafe.Add(a, uint32(b)+40)) = base.F64_add(base.F64_convert_i32_s(K), float64(0.5))
	if z <= ap {
		goto bH
	}
bI:
	if base.B2i32(K == ao) == 0 {
		K = K + 1
		goto bG
	}
	goto m
bH:
	aq = z
bJ:
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_add(base.F64_convert_i32_s(aq), float64(0.5))
	cn = b + 16
	co = b + 32
	B = b + 48
	fi = *(*float64)(unsafe.Add(a, uint32(B)+32))
	dc = *(*float64)(unsafe.Add(a, uint32(co)))
	fj = *(*float64)(unsafe.Add(a, uint32(B)))
	dd = *(*float64)(unsafe.Add(a, uint32(co)+8))
	fk = *(*float64)(unsafe.Add(a, uint32(B)+16))
	*(*float64)(unsafe.Add(a, uint32(cn))) = base.F64_add(fi, base.F64_add(base.F64_mul(dc, fj), base.F64_mul(dd, fk)))
	fl = *(*float64)(unsafe.Add(a, uint32(B)+40))
	fm = *(*float64)(unsafe.Add(a, uint32(B)+8))
	fn = *(*float64)(unsafe.Add(a, uint32(B)+24))
	*(*float64)(unsafe.Add(a, uint32(cn)+8)) = base.F64_add(fl, base.F64_add(base.F64_mul(dc, fm), base.F64_mul(dd, fn)))
	fo = *(*float64)(unsafe.Add(a, uint32(b)+16))
	bl = base.F64_add(fo, base.F64_convert_i32_s(cm))
	cp = *(*int32)(unsafe.Add(a, uint32(d)))
	if base.F64_ge(bl, base.F64_add(base.F64_convert_i32_s(cp), float64(-2))) == 0 {
		goto e
	}
	eB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if base.F64_le(bl, base.F64_add(base.F64_convert_i32_s(cp+eB-1), float64(2))) == 0 {
		goto e
	}
	fp = *(*float64)(unsafe.Add(a, uint32(b)+24))
	bm = base.F64_add(fp, base.F64_convert_i32_s(cl))
	cq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if base.F64_ge(bm, base.F64_add(base.F64_convert_i32_s(cq), float64(-2))) == 0 {
		goto e
	}
	eC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.F64_le(bm, base.F64_add(base.F64_convert_i32_s(cq+eC-1), float64(2))) == 0 {
		goto e
	}
	a1 = 2130706432
	cr = Fn2000(m, e, bl, bm, a1, d)
	a = m.M
	if cr&a1 == a1 {
		goto e
	}
	Fn2115(m, g, aq, K, cr)
	a = m.M
e:
	cs = aq + 1
	if ap+1 != cs {
		aq = cs
		goto bJ
	}
	goto bI
bj:
	eF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[11])))
	eG = *(*int32)(unsafe.Add(a, uint32(eF+q<<2)))
	cu = 0
	cv = eG
	goto bk
bm:
	*(*int32)(unsafe.Add(a, uint32(cv+r<<2))) = D
	goto c
bn:
	E = ct
	a4 = 0
bK:
	eN = *(*int32)(unsafe.Add(a, uint32(E-6184)))
	if eN != cD {
		goto g
	}
	eO = *(*int32)(unsafe.Add(a, uint32(E-5160)))
	if eO != cC {
		goto g
	}
	eP = *(*int32)(unsafe.Add(a, uint32(E-4136)))
	if eP != cA {
		goto g
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if eQ != cB {
		goto g
	}
	cG = a4
	goto bp
bL:
	if t == 256 {
		goto c
	}
	goto bo
g:
	cE = a4 + 1
	if t != cE {
		E = E + 4
		a4 = cE
		goto bK
	}
	goto bL
aY:
	bb = cL
	goto aZ
a0:
	cN = bb
	goto a1
a2:
	bc = cK
	goto a3
a4:
	cP = bc
	goto a5
a6:
	bd = cJ
	goto a7
a8:
	cR = bd
	goto a9
ba:
	be = cI
	goto bb
bc:
	cT = be
	goto bd
Y:
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 2
	h = G
	goto b
Z:
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 2
	h = G
	goto b
}
func Fn2511(m *base.Module, l0 int32) int32 {
	a := m.M
	var W, aU, aV, aW, aX, aY, H, aZ, a0, e, b, a1, a2, a3, j, k int32
	var I, n, q, r, X, Y, s, t, w, a4, J, o, x, y, Z, z int32
	var a5, K, a6, u, a7, a8, a9, ba, bb, bc, L, bd, be, aa, ab, ac int32
	var A, bf, bg, ad, f, g, bh, bi, bj, ae, af, bk, bl, ag, ah, bm int32
	var bn, ai, aj, bo, bp, ak, al, bq, br, am, an, bs, bt, bu, bv, bw int32
	var bx, by, bz, bA, bB, bC, bD, N, bE, bF, bG, ao, bH, d, bI, h int32
	var bJ, ap, B, C, aq, bK, bL, bM, bN, O, ar, as, P, bO, bP, bQ int32
	var bR, at, au, bS, bT, bU, bV, av, aw, bW, bX, bY, bZ, ax, ay, az int32
	var b0, b1, aA, Q, aB, aC, aD, D, v, l, b2, b3, aE, b4, b5, aF int32
	var b6, b7, aG, b8, c, b9, i, ca, cb, cc, cd, R, ce, cf, cg, ch int32
	var ci, cj, ck, cl, cm, S, cn, co, cp, aH, aI, aJ, cq, E, cr, T int32
	var aK, cs, ct, cu, cv, aL, aM, aN, aO, aP, cw, aQ, F, U, cx, aR int32
	var G, cy, cz, cA, V, cB, cC, cD, cE, cF, aS, cG, aT, cH, cI int32
	var cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY int64
	var cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de int64
	var df, dg, p, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt int64
	var du, dv, dw int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = a2, bf, bk, bm, bo, bq, bs, bu, bw, by, bA, bC, bK, bM, bO, bQ
	_, _, _, _, _, _, _ = bS, bU, bW, bY, b4, b6, cC
	W = 0
	aU = m.G0
	m.G0 = aU - 32
	aV = m.G0
	if aV < W {
		goto i
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aX = *(*int32)(unsafe.Add(a, _consts[12]))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+252))
	H = m.T0[aY].(func(*base.Module, int32) int32)(m, aW)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Fn11599(m, H, l0)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	if e != 0 {
		goto j
	}
	aT = 0
	Fn11869(m, aT, 8587092, aT)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
d:
	cI = m.G0
	m.G0 = cI + 32
	return H
i:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
j:
	b = Fn25405(m, 4580)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if b != 0 {
		goto k
	}
l:
	if b == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(H-8))) = b
	goto d
k:
	*(*int32)(unsafe.Add(a, uint32(b))) = 23892388
	a2 = Fn25525(m, b+4)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	j = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+1020)) = uint16(j)
	k = 24307284
	*(*int32)(unsafe.Add(a, uint32(b)+1016)) = k
	*(*uint16)(unsafe.Add(a, uint32(b)+956)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(b)+952)) = k
	*(*uint16)(unsafe.Add(a, uint32(b)+892)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = k
	*(*uint16)(unsafe.Add(a, uint32(b)+828)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(b)+824)) = k
	*(*uint16)(unsafe.Add(a, uint32(b)+764)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = k
	*(*uint16)(unsafe.Add(a, uint32(b)+700)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = k
	*(*uint16)(unsafe.Add(a, uint32(b)+636)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(b)+632)) = k
	*(*uint16)(unsafe.Add(a, uint32(b)+572)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = k
	*(*uint16)(unsafe.Add(a, uint32(b)+508)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = k
	*(*uint16)(unsafe.Add(a, uint32(b)+444)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = k
	*(*uint16)(unsafe.Add(a, uint32(b)+380)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = k
	*(*uint16)(unsafe.Add(a, uint32(b)+316)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = k
	*(*uint16)(unsafe.Add(a, uint32(b)+252)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = k
	*(*uint16)(unsafe.Add(a, uint32(b)+188)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = k
	*(*uint16)(unsafe.Add(a, uint32(b)+124)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = k
	*(*uint16)(unsafe.Add(a, uint32(b)+60)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	I = -3072
n:
	n = b + I
	q = 2
	*(*uint16)(unsafe.Add(a, uint32(n)+uint32(_consts[13]))) = uint16(q)
	r = 24307284
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[14]))) = r
	*(*uint16)(unsafe.Add(a, uint32(n)+uint32(_consts[15]))) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[16]))) = r
	*(*uint16)(unsafe.Add(a, uint32(n)+uint32(_consts[17]))) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[18]))) = r
	*(*uint16)(unsafe.Add(a, uint32(n)+uint32(_consts[19]))) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[20]))) = r
	*(*uint16)(unsafe.Add(a, uint32(n)+uint32(_consts[21]))) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[22]))) = r
	*(*uint16)(unsafe.Add(a, uint32(n)+uint32(_consts[23]))) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[24]))) = r
	X = I + 384
	if X != 0 {
		I = X
		goto n
	}
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = Y
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = uint16(Y)
	s = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint16(s)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint16(s)
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = uint16(s)
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint16(s)
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uint16(s)
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint16(s)
	t = 24307284
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = t
	w = Fn25405(m, 3212)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if w != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w
	z = Fn25405(m, 140)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if z != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z
	K = Fn25405(m, 12)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if K != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K
	u = Fn25405(m, 216)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if u != 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if a9 == 0 {
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ba == 0 {
		goto e
	}
	if u == 0 {
		goto e
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bb != 0 {
		goto w
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = 7
w:
	if e != b {
		goto x
	}
y:
	goto l
o:
	*(*int32)(unsafe.Add(a, uint32(w))) = 23894040
	J = -3200
z:
	o = w + J
	x = 2
	*(*uint16)(unsafe.Add(a, uint32(o+3464))) = uint16(x)
	y = 24307284
	*(*int32)(unsafe.Add(a, uint32(o+3460))) = y
	*(*uint16)(unsafe.Add(a, uint32(o+3400))) = uint16(x)
	*(*int32)(unsafe.Add(a, uint32(o+3396))) = y
	*(*uint16)(unsafe.Add(a, uint32(o+3336))) = uint16(x)
	*(*int32)(unsafe.Add(a, uint32(o+3332))) = y
	*(*uint16)(unsafe.Add(a, uint32(o+3272))) = uint16(x)
	*(*int32)(unsafe.Add(a, uint32(o+3268))) = y
	*(*uint16)(unsafe.Add(a, uint32(o+3208))) = uint16(x)
	*(*int32)(unsafe.Add(a, uint32(o+3204))) = y
	Z = J + 320
	if Z != 0 {
		J = Z
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(w)+3204)) = 0
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = 23894060
	*(*int32)(unsafe.Add(a, uint32(z))) = 23894024
	base.MemoryFill(m, z+72, int32(0), int32(65))
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(K))) = 23894092
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(u))) = 23894008
	base.MemoryFill(m, u+4, int32(0), int32(208))
	a8 = 1
	*(*uint8)(unsafe.Add(a, uint32(u)+212)) = uint8(a8)
	goto v
x:
	bc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bc
	L = 4
	Fn25530(m, b+L, e+L)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = int32(*(*uint16)(unsafe.Add(a, uint32(e)+uint32(_consts[26]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = uint16(be)
	aa = b + 4576
	ab = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+40))
	A = L
A:
	bf = Fn26653(m, ab+A, ac+A)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ad = A - -64
	if ad != 3204 {
		A = ad
		goto A
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(ac)+3204))
	*(*int64)(unsafe.Add(a, uint32(ab)+3204)) = cJ
	f = *(*int32)(unsafe.Add(a, uint32(b)+44))
	g = *(*int32)(unsafe.Add(a, uint32(e)+44))
	cK = *(*int64)(unsafe.Add(a, uint32(g)+64))
	*(*int64)(unsafe.Add(a, uint32(f)+64)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(g)+56))
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(g)+48))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(g)+80))
	*(*int64)(unsafe.Add(a, uint32(f)+80)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(g)+72))
	*(*int64)(unsafe.Add(a, uint32(f)+72)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(g)+96))
	*(*int64)(unsafe.Add(a, uint32(f)+96)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(g)+88))
	*(*int64)(unsafe.Add(a, uint32(f)+88)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(g)+104))
	*(*int64)(unsafe.Add(a, uint32(f)+104)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(g)+112))
	*(*int64)(unsafe.Add(a, uint32(f)+112)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(g)+120))
	*(*int64)(unsafe.Add(a, uint32(f)+120)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(g)+128))
	*(*int64)(unsafe.Add(a, uint32(f)+128)) = cZ
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(g)+136)))
	*(*uint8)(unsafe.Add(a, uint32(f)+136)) = uint8(bh)
	bi = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+48))
	c0 = *(*int64)(unsafe.Add(a, uint32(bj)+4))
	*(*int64)(unsafe.Add(a, uint32(bi)+4)) = c0
	ae = 4152
	af = b + ae
	bk = Fn26653(m, af, e+ae)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	ag = 4216
	ah = b + ag
	bm = Fn26653(m, ah, e+ag)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	ai = 4280
	aj = b + ai
	bo = Fn26653(m, aj, e+ai)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	ak = 4344
	al = b + ak
	bq = Fn26653(m, al, e+ak)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	am = 4408
	an = b + am
	bs = Fn26653(m, an, e+am)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = Fn26680(m, af)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = Fn26680(m, ah)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = Fn26680(m, aj)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = Fn26680(m, al)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = Fn26680(m, an)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	if N != 0 {
		goto B
	}
C:
	ao = 0
	bH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[14])))
	if bH != 0 {
		goto D
	}
	ap = ao
E:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ap
	B = 56
	C = ao
F:
	aq = B + b
	bK = Fn26653(m, aq, e+B)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = Fn26680(m, aq)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	O = b + C
	ar = 1080
	as = O + ar
	P = e + C
	bO = Fn26653(m, as, P+ar)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = Fn26680(m, as)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	at = 1144
	au = O + at
	bS = Fn26653(m, au, P+at)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = Fn26680(m, au)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	av = 1208
	aw = O + av
	bW = Fn26653(m, aw, P+av)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = Fn26680(m, aw)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	ax = C + 192
	if ax != 3072 {
		B = B - -64
		C = ax
		goto F
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+52))
	az = *(*int32)(unsafe.Add(a, uint32(e)+52))
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	if 0 < b0 {
		goto b
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(az)+212)))
	*(*uint8)(unsafe.Add(a, uint32(ay)+212)) = uint8(b1)
	aA = 4
	Q = W
G:
	aB = Q << 2
	aC = *(*int32)(unsafe.Add(a, uint32(az+aA+aB)))
	if aC != 0 {
		goto H
	}
I:
	aI = Q + 1
	if aI != 52 {
		Q = aI
		goto G
	}
b:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[13])))
	cq = m.G0
	E = cq - 16
	m.G0 = E
	if aJ == 0 {
		goto c
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	if 0 < cr {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	if T != 0 {
		goto J
	}
K:
	Fn23125(m, b, aa)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	if 0 < cv {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = -1
L:
	aL = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aM = E + 12
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = aN + 1
	aP = *(*int32)(unsafe.Add(a, uint32(aL)+28))
	if aP <= aO {
		goto M
	}
	cw = *(*int32)(unsafe.Add(a, uint32(aL)))
	aQ = 12
	F = cw + aN*aQ + aQ
	U = aO
N:
	cx = *(*int32)(unsafe.Add(a, uint32(F)))
	if 0 <= cx {
		goto O
	}
	aR = U + 1
	if aR < aP {
		F = F + 12
		U = aR
		goto N
	}
	G = 0
g:
	if G == 0 {
		goto c
	}
	cy = *(*int32)(unsafe.Add(a, uint32(G)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	V = Fn25405(m, 64)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if V != 0 {
		goto P
	}
Q:
	Fn26382(m, cA, V, 1, aa)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	if cF <= 0 {
		goto L
	}
c:
	m.G0 = E + 16
R:
	goto y
B:
	bE = *(*int32)(unsafe.Add(a, uint32(N)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	m.T0[bF].(func(*base.Module, int32))(m, N)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto C
S:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = 0
	goto R
D:
	d = Fn25405(m, 140)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if d == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 23894060
	*(*int32)(unsafe.Add(a, uint32(d))) = 23894024
	h = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[14])))
	base.MemoryFill(m, d+72, int32(0), int32(65))
	c1 = *(*int64)(unsafe.Add(a, uint32(h)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(h)+56))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(h)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(h)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(h)+80))
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(h)+72))
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = da
	db = *(*int64)(unsafe.Add(a, uint32(h)+96))
	*(*int64)(unsafe.Add(a, uint32(d)+96)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(h)+88))
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(h)+112))
	*(*int64)(unsafe.Add(a, uint32(d)+112)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(h)+104))
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = de
	df = *(*int64)(unsafe.Add(a, uint32(h)+120))
	*(*int64)(unsafe.Add(a, uint32(d)+120)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(h)+128))
	*(*int64)(unsafe.Add(a, uint32(d)+128)) = dg
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+136)))
	*(*uint8)(unsafe.Add(a, uint32(d)+136)) = uint8(bJ)
	ap = d
	goto E
T:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	goto T
H:
	aD = aB + (ay + aA)
	D = 0
	v = aC
V:
	l = Fn25405(m, 144)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if l == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 23894076
	aE = 4
	b4 = Fn26640(m, l+aE, v+aE)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+68)) = 0
	aF = 72
	b6 = Fn26640(m, l+aF, v+aF)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(l)+140)) = aG
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	if aG < b8 {
		goto f
	}
	c = Fn25405(m, 136)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if c != 0 {
		goto X
	}
	cd = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	if 0 < cd {
		goto f
	}
Y:
	R = *(*int32)(unsafe.Add(a, uint32(l)+68))
	if R != 0 {
		goto Z
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(l)+68)) = c
	if c != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = 7
f:
	ci = *(*int32)(unsafe.Add(a, uint32(l)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	m.T0[cj].(func(*base.Module, int32))(m, l)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto b
W:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	if 0 < b3 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = 7
	goto b
ab:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(v)+136)))
	*(*uint8)(unsafe.Add(a, uint32(l)+136)) = uint8(cl)
	cm = *(*int32)(unsafe.Add(a, uint32(aD)))
	if cm == 0 {
		goto ac
	}
	if D == 0 {
		goto U
	}
	S = *(*int32)(unsafe.Add(a, uint32(D)+140))
	if S != 0 {
		goto ad
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(D)+140)) = l
af:
	aH = *(*int32)(unsafe.Add(a, uint32(v)+140))
	if aH != 0 {
		D = l
		v = aH
		goto V
	}
	goto I
h:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	if ch <= 0 {
		goto ab
	}
	goto f
X:
	*(*int32)(unsafe.Add(a, uint32(c))) = 23894060
	i = *(*int32)(unsafe.Add(a, uint32(v)+68))
	p = 0
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+92)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+108)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+116)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+124)) = p
	dh = *(*int64)(unsafe.Add(a, uint32(i)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(i)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(i)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(i)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(i)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(i)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(i)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(i)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(i)+76))
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(i)+68))
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(i)+92))
	*(*int64)(unsafe.Add(a, uint32(c)+92)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(i)+84))
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(i)+108))
	*(*int64)(unsafe.Add(a, uint32(c)+108)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(i)+100))
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(i)+124))
	*(*int64)(unsafe.Add(a, uint32(c)+124)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(i)+116))
	*(*int64)(unsafe.Add(a, uint32(c)+116)) = dw
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(i)+132)))
	*(*uint8)(unsafe.Add(a, uint32(c)+132)) = uint8(ca)
	cb = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	if cb <= 0 {
		goto Y
	}
	Fn24872(m, c)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto h
Z:
	ce = *(*int32)(unsafe.Add(a, uint32(R)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	m.T0[cf].(func(*base.Module, int32))(m, R)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto aa
ac:
	*(*int32)(unsafe.Add(a, uint32(aD))) = l
	goto af
ad:
	cn = *(*int32)(unsafe.Add(a, uint32(S)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	m.T0[co].(func(*base.Module, int32))(m, S)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto ae
J:
	aK = *(*int32)(unsafe.Add(a, uint32(T)))
	if aK != 0 {
		goto ag
	}
ah:
	Fn24872(m, T)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = 0
	goto K
ag:
	Fn26371(m, aK)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto ah
M:
	G = 0
	goto g
O:
	*(*int32)(unsafe.Add(a, uint32(aM))) = U
	G = F
	goto g
P:
	cC = Fn26640(m, V, cy)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	goto Q
m:
	aS = 0
	Fn11869(m, aS, 8587051, aS)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn4451(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aZ, b, D, a0, E, a1, a2, a3, a4, a5, a6, a7, F, a8, G, e int32
	var a9, ba, bb, bc, H, bd, I, be, bf, bg, bh, J, K, bi, L, bj int32
	var bk, bl, bm, bn, bo, bp, bq, N, w, br, bs, bt, bu, O, P, bv int32
	var Q, R, bw, bx, by, bz, bA, bB, bC, bD, S, x, bE, bF, bG, bH int32
	var T, U, bI, V, bJ, bK, bL, bM, bN, bO, bP, bQ, W, y, bR, bS int32
	var bT, bU, X, Y, bV, Z, bW, bX, bY, bZ, b0, b1, b2, b3, aa, z int32
	var b4, b5, b6, b7, ab, ac, b8, ad, ae, b9, ca, cb, cc, cd, ce, cf int32
	var cg, af, A, ch, ci, cj, ck, ag, cl, cm, cn, co, d, cp, cq, k int32
	var cr, cs, ct, cu, cv, ah, cw, l, cx, cy, cz, cA, cB, ai, cC, n int32
	var cD, cE, cF, cG, cH, aj, cI, o, cJ, cK, cL, cM, cN, ak, al, cO int32
	var p, cP, cQ, cR, cS, cT, am, cU, q, cV, cW, cX, cY, cZ, an, c0 int32
	var r, c1, c2, c3, c4, c5, ao, ap, c6, s, c7, c8, c9, da, db, aq int32
	var dc, dd, ar, de, as, f, df, at, au, dg, av, dh, c, di, B, dj int32
	var aw, dk, dl, ax, dm, g, dn, t, ay, do, az, dp, dq, dr, aA, ds int32
	var dt, aB, du, aC, h, dv, u, aD, dw, aE, dx, dy, dz, aF, dA, dB int32
	var aG, dC, aH, i, dD, v, aI, dE, aJ, dF, dG, dH, aK, dI, dJ, aL int32
	var dK, aM, j, dL, C, aN, dM, aO, dN, dO, dP, aP, dQ, dR, dS, dT int32
	var dU, dV, aQ int32
	var aR, aS, aT, aU, aV, aW, aX, aY, dW, dX int64
	_, _, _ = cs, cy, cE
	aZ = m.G0
	b = aZ - 592
	m.G0 = b
	D = *(*int32)(unsafe.Add(a, _consts[29]))
	a0 = *(*int32)(unsafe.Add(a, _consts[30]))
	E = *(*int32)(unsafe.Add(a, uint32(a0)+376))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 1000
	a1 = *(*int32)(unsafe.Add(a, _consts[31]))
	a2 = m.T0[a1].(func(*base.Module, int32, int32, int32) int32)(m, 9049413, 27, 1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = Fn9643(m, D, a2, b+256, 2049, 0)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[30]))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+336))
	F = 2
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	G = 0
	e = Fn9722(m, a4+20, a7, F, base.B2i32(a8 != F), G, G)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, _consts[30]))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+340))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if bc&64 != 0 {
		goto j
	}
	H = 262
k:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = H
	bd = *(*int32)(unsafe.Add(a, _consts[31]))
	I = m.T0[bd].(func(*base.Module, int32, int32, int32) int32)(m, 8942102, 44, 1)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, _consts[30]))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+112))
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if bh&64 != 0 {
		goto l
	}
	J = 262
m:
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = J
	K = *(*int32)(unsafe.Add(a, _consts[29]))
	bi = *(*int32)(unsafe.Add(a, _consts[30]))
	L = *(*int32)(unsafe.Add(a, uint32(bi)+376))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	bj = *(*int32)(unsafe.Add(a, _consts[31]))
	bk = m.T0[bj].(func(*base.Module, int32, int32, int32) int32)(m, 9112422, 22, 1)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = Fn9643(m, K, bk, b+256, 2049, 0)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, _consts[30]))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+336))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	N = 0
	w = Fn9722(m, bm+20, bp, 1, base.B2i32(bq != 2), N, N)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, _consts[30]))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+340))
	*(*int32)(unsafe.Add(a, uint32(w)+40)) = L
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if bu&64 != 0 {
		goto n
	}
	O = 262
o:
	*(*int32)(unsafe.Add(a, uint32(w)+48)) = O
	P = *(*int32)(unsafe.Add(a, _consts[29]))
	bv = *(*int32)(unsafe.Add(a, _consts[30]))
	Q = *(*int32)(unsafe.Add(a, uint32(bv)+376))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 4
	R = 1
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = R
	bw = *(*int32)(unsafe.Add(a, _consts[31]))
	bx = m.T0[bw].(func(*base.Module, int32, int32, int32) int32)(m, 9102070, 24, R)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = Fn9643(m, P, bx, b+256, 2049, 0)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, _consts[30]))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+336))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	S = 0
	x = Fn9722(m, bz+20, bC, 1, base.B2i32(bD != 2), S, S)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, _consts[30]))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+340))
	*(*int32)(unsafe.Add(a, uint32(x)+40)) = Q
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if bH&64 != 0 {
		goto p
	}
	T = 262
q:
	*(*int32)(unsafe.Add(a, uint32(x)+48)) = T
	U = *(*int32)(unsafe.Add(a, _consts[29]))
	bI = *(*int32)(unsafe.Add(a, _consts[30]))
	V = *(*int32)(unsafe.Add(a, uint32(bI)+376))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 2
	bJ = *(*int32)(unsafe.Add(a, _consts[31]))
	bK = m.T0[bJ].(func(*base.Module, int32, int32, int32) int32)(m, 9042243, 25, 1)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = Fn9643(m, U, bK, b+256, 2049, 0)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, _consts[30]))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+336))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	W = 0
	y = Fn9722(m, bM+20, bP, 1, base.B2i32(bQ != 2), W, W)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, _consts[30]))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+340))
	*(*int32)(unsafe.Add(a, uint32(y)+40)) = V
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if bU&64 != 0 {
		goto r
	}
	X = 262
s:
	*(*int32)(unsafe.Add(a, uint32(y)+48)) = X
	Y = *(*int32)(unsafe.Add(a, _consts[29]))
	bV = *(*int32)(unsafe.Add(a, _consts[30]))
	Z = *(*int32)(unsafe.Add(a, uint32(bV)+376))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 3
	bW = *(*int32)(unsafe.Add(a, _consts[31]))
	bX = m.T0[bW].(func(*base.Module, int32, int32, int32) int32)(m, 9056726, 25, 1)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = Fn9643(m, Y, bX, b+256, 2049, 0)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, _consts[30]))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+336))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	aa = 0
	z = Fn9722(m, bZ+20, b2, 1, base.B2i32(b3 != 2), aa, aa)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, _consts[30]))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+340))
	*(*int32)(unsafe.Add(a, uint32(z)+40)) = Z
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if b7&64 != 0 {
		goto t
	}
	ab = 262
u:
	*(*int32)(unsafe.Add(a, uint32(z)+48)) = ab
	ac = *(*int32)(unsafe.Add(a, _consts[29]))
	b8 = *(*int32)(unsafe.Add(a, _consts[30]))
	ad = *(*int32)(unsafe.Add(a, uint32(b8)+376))
	ae = 4
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ae
	b9 = *(*int32)(unsafe.Add(a, _consts[31]))
	ca = m.T0[b9].(func(*base.Module, int32, int32, int32) int32)(m, 9067884, 25, 1)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	cc = Fn9643(m, ac, ca, b+256, 2049, 0)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, _consts[30]))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+336))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	af = 0
	A = Fn9722(m, cc+20, cf, 1, base.B2i32(cg != 2), af, af)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, _consts[30]))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+340))
	*(*int32)(unsafe.Add(a, uint32(A)+40)) = ad
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if ck&64 != 0 {
		goto v
	}
	ag = 262
w:
	*(*int32)(unsafe.Add(a, uint32(A)+48)) = ag
	cl = *(*int32)(unsafe.Add(a, _consts[29]))
	base.MemoryFill(m, b+256, int32(0), int32(332))
	cm = *(*int32)(unsafe.Add(a, _consts[31]))
	cn = m.T0[cm].(func(*base.Module, int32, int32, int32) int32)(m, 8703535, 9, 1)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = 22759872
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = 23221520
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cn
	d = Fn9617(m, b+256, cl, 536879104)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 1000
	cq = *(*int32)(unsafe.Add(a, _consts[31]))
	k = m.T0[cq].(func(*base.Module, int32, int32, int32) int32)(m, 9049419, 21, 1)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	aR = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aR
	cs = Fn9642(m, d, k, b+240, 1, 0, b+56)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if cu&64 != 0 {
		goto b
	}
	cv = *(*int32)(unsafe.Add(a, uint32(k)))
	ah = cv - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = ah
	if ah != 0 {
		goto b
	}
	Fn27978(m, k)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 1001
	cw = *(*int32)(unsafe.Add(a, _consts[31]))
	l = m.T0[cw].(func(*base.Module, int32, int32, int32) int32)(m, 9100740, 23, 1)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	aS = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aS
	cy = Fn9642(m, d, l, b+216, 1, 0, b+48)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if cA&64 != 0 {
		goto c
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l)))
	ai = cB - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = ai
	if ai != 0 {
		goto c
	}
	Fn27978(m, l)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 1002
	cC = *(*int32)(unsafe.Add(a, _consts[31]))
	n = m.T0[cC].(func(*base.Module, int32, int32, int32) int32)(m, 9100951, 15, 1)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	aT = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aT
	cE = Fn9642(m, d, n, b+192, 1, 0, b+40)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if cG&64 != 0 {
		goto d
	}
	cH = *(*int32)(unsafe.Add(a, uint32(n)))
	aj = cH - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = aj
	if aj != 0 {
		goto d
	}
	Fn27978(m, n)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	cI = *(*int32)(unsafe.Add(a, _consts[31]))
	o = m.T0[cI].(func(*base.Module, int32, int32, int32) int32)(m, 9112428, 16, 1)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	aU = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aU
	cK = Fn9642(m, d, o, b+168, 2049, 0, b+32)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if cM&64 != 0 {
		goto e
	}
	cN = *(*int32)(unsafe.Add(a, uint32(o)))
	ak = cN - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = ak
	if ak != 0 {
		goto e
	}
	Fn27978(m, o)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 4
	al = 1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = al
	cO = *(*int32)(unsafe.Add(a, _consts[31]))
	p = m.T0[cO].(func(*base.Module, int32, int32, int32) int32)(m, 9102076, 18, al)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	aV = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aV
	cQ = Fn9642(m, d, p, b+144, 2049, 0, b+24)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if cS&64 != 0 {
		goto f
	}
	cT = *(*int32)(unsafe.Add(a, uint32(p)))
	am = cT - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = am
	if am != 0 {
		goto f
	}
	Fn27978(m, p)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 2
	cU = *(*int32)(unsafe.Add(a, _consts[31]))
	q = m.T0[cU].(func(*base.Module, int32, int32, int32) int32)(m, 9042249, 19, 1)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	aW = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aW
	cW = Fn9642(m, d, q, b+120, 2049, 0, b+16)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if cY&64 != 0 {
		goto g
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(q)))
	an = cZ - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	if an != 0 {
		goto g
	}
	Fn27978(m, q)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 3
	c0 = *(*int32)(unsafe.Add(a, _consts[31]))
	r = m.T0[c0].(func(*base.Module, int32, int32, int32) int32)(m, 9056732, 19, 1)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	aX = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aX
	c2 = Fn9642(m, d, r, b+96, 2049, 0, b+8)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if c4&64 != 0 {
		goto h
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(r)))
	ao = c5 - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = ao
	if ao != 0 {
		goto h
	}
	Fn27978(m, r)
	a = m.M
h:
	ap = 4
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ap
	c6 = *(*int32)(unsafe.Add(a, _consts[31]))
	s = m.T0[c6].(func(*base.Module, int32, int32, int32) int32)(m, 9067890, 19, 1)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	aY = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b))) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aY
	c8 = Fn9642(m, d, s, b+72, 2049, 0, b)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if da&64 != 0 {
		goto i
	}
	db = *(*int32)(unsafe.Add(a, uint32(s)))
	aq = db - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = aq
	if aq != 0 {
		goto i
	}
	Fn27978(m, s)
	a = m.M
i:
	dc = *(*int32)(unsafe.Add(a, _consts[30]))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+336))
	ar = 2
	de = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	as = 0
	f = Fn9722(m, cK+20, dd, ar, base.B2i32(de != ar), as, as)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, _consts[30]))
	au = *(*int32)(unsafe.Add(a, uint32(at)+376))
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = au
	dg = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if dg&64 != 0 {
		goto x
	}
	av = 262
y:
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = av
	dh = *(*int32)(unsafe.Add(a, uint32(at)+340))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = dh
	c = Fn9436(m, 40)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 81604378624
	*(*int64)(unsafe.Add(a, uint32(c))) = 644245094401
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+35)) = uint8(B)
	dW = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dW
	dX = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = dX
	dj = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(c)+31)) = dj
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = 262
	aw = *(*int32)(unsafe.Add(a, _consts[30]))
	dk = *(*int32)(unsafe.Add(a, uint32(aw)+112))
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(aw)+336))
	ax = 2
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	g = Fn9722(m, cQ+20, dl, ax, base.B2i32(dm != ax), B, B)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[30]))
	ay = *(*int32)(unsafe.Add(a, uint32(t)+376))
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = ay
	do = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if do&64 != 0 {
		goto z
	}
	az = 262
A:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = az
	dp = *(*int32)(unsafe.Add(a, uint32(t)+340))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = dp
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = c
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if dq&64 != 0 {
		goto B
	}
	dr = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = dr + 1
	aA = 262
C:
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = aA
	ds = *(*int32)(unsafe.Add(a, uint32(t)+112))
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(t)+336))
	aB = 2
	du = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aC = 0
	h = Fn9722(m, cW+20, dt, aB, base.B2i32(du != aB), aC, aC)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[30]))
	aD = *(*int32)(unsafe.Add(a, uint32(u)+376))
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = aD
	dw = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if dw&64 != 0 {
		goto D
	}
	aE = 262
E:
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = aE
	dx = *(*int32)(unsafe.Add(a, uint32(u)+340))
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = dx
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = c
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if dy&64 != 0 {
		goto F
	}
	dz = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = dz + 1
	aF = 262
G:
	*(*int32)(unsafe.Add(a, uint32(h)+72)) = aF
	dA = *(*int32)(unsafe.Add(a, uint32(u)+112))
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(u)+336))
	aG = 2
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aH = 0
	i = Fn9722(m, c2+20, dB, aG, base.B2i32(dC != aG), aH, aH)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[30]))
	aI = *(*int32)(unsafe.Add(a, uint32(v)+376))
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = aI
	dE = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	if dE&64 != 0 {
		goto H
	}
	aJ = 262
I:
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = aJ
	dF = *(*int32)(unsafe.Add(a, uint32(v)+340))
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = dF
	*(*int32)(unsafe.Add(a, uint32(i)+64)) = c
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if dG&64 != 0 {
		goto J
	}
	dH = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = dH + 1
	aK = 262
K:
	*(*int32)(unsafe.Add(a, uint32(i)+72)) = aK
	dI = *(*int32)(unsafe.Add(a, uint32(v)+112))
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(v)+336))
	aL = 2
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aM = 0
	j = Fn9722(m, c8+20, dJ, aL, base.B2i32(dK != aL), aM, aM)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, _consts[30]))
	aN = *(*int32)(unsafe.Add(a, uint32(C)+376))
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = aN
	dM = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	if dM&64 != 0 {
		goto L
	}
	aO = 262
M:
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = aO
	dN = *(*int32)(unsafe.Add(a, uint32(C)+340))
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = dN
	*(*int32)(unsafe.Add(a, uint32(j)+64)) = c
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if dO&64 != 0 {
		goto N
	}
	dP = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = dP + 1
	aP = 262
O:
	*(*int32)(unsafe.Add(a, uint32(j)+72)) = aP
	dQ = *(*int32)(unsafe.Add(a, uint32(C)+112))
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = dQ
	*(*int32)(unsafe.Add(a, uint32(d)+252)) = 3242
	*(*int32)(unsafe.Add(a, _consts[35])) = d
	dR = Fn4321(m, 22760788)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	if dR != -1 {
		goto P
	}
	aQ = -1
Q:
	m.G0 = b + 592
	return aQ
a:
	return 0
j:
	H = 6
	goto k
l:
	J = 6
	goto m
n:
	O = 6
	goto o
p:
	T = 6
	goto q
r:
	X = 6
	goto s
t:
	ab = 6
	goto u
v:
	ag = 6
	goto w
x:
	av = 6
	goto y
z:
	az = 6
	goto A
B:
	aA = 6
	goto C
D:
	aE = 6
	goto E
F:
	aF = 6
	goto G
H:
	aJ = 6
	goto I
J:
	aK = 6
	goto K
L:
	aO = 6
	goto M
N:
	aP = 6
	goto O
P:
	dT = *(*int32)(unsafe.Add(a, _consts[35]))
	dU = Fn4323(m, 22760788, dT)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	aQ = dU
	goto Q
}
func Fn4703(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var bC, e, bD, bE, av, I, aw, J, K, bF, ax, bG, i, L, ay, az int32
	var aA, N, l, O, n, P, bH, bI, Q, aB, aC, aD, x, y, bJ, bK int32
	var bL, aE, aF, R, S, T, U, aG, aH, aI, V, aJ, W, aK, k, bM int32
	var bN, X, aL, bO, bP, bQ, aM, bR, j, Y, c, bS, bT, bU, aN, Z int32
	var bV, bW, aO, aP, bX, bY, aa, ab, bZ, aQ, ac, aR, z, A, b0, aS int32
	var b1, b2, aT, ad, aU, ae, B, af, b3, b4, aV, aW, b5, aX, aY, b6 int32
	var b7, ag, ah, b8, aZ, ai, a0, C, D, b9, a1, ca, cb, a2, aj, a3 int32
	var ak, al, cc, cd, a4, ce, a5, cf, cg, a6, ch, ci, a7, cj, a8, g int32
	var ck, a9, cl, ba, cm, cn, co, bb, cp, cq, cr, cs, bc, ct, bd, cu int32
	var be, cv, bf, cw, bg, bh, bi, cx, cy, f, cz, cA, cB, bj, bk, cC int32
	var bl, bm, cD, bn, bo, q, E, F, cE, d, cF, b, r, G, cG, cH int32
	var cI, cJ, am, an, ao, ap, cK, bp, cL, aq, bq, cM, br, ar, as, at int32
	var cN, s, t, u, cO, cP, cQ, cR, H, v, cS, cT, o, cU, cV, cW int32
	var cX, w, cY, cZ, c0, p, c1, c2, c3, c4, c5, bs, c6, bt, bu, bv int32
	var bw, c7, bx, c8, by, c9, bz, bA, da, h, db, dc, dd, de, df, dg int32
	var dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw int32
	var dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM int32
	var dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2 int32
	var d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei int32
	var ej, ek, el, em, en, eo, ep, eq, er, es, et, bB, eu int32
	var ev, au, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ int64
	var eK int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bX, b6, ci, cj, df, di, dl, do, dr, du, dx, dA, dD, dG, dJ, dM
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = dP, dS, dV, dY, d1, d4, d7, ea, ed, eg, ej, em, ep, es
	bC = m.G0
	e = bC - 160
	m.G0 = e
	if l1 == 0 {
		goto z
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bD == 47 {
		goto c
	}
	bE = Fn27963(m, l0, 9214126)
	a = m.M
	if bE != 0 {
		goto c
	}
	base.MemoryFill(m, e+16, int32(0), int32(144))
	av = *(*int32)(unsafe.Add(a, _consts[36]))
	if av != 0 {
		i = av
		goto g
	}
	I = 0
	aw = *(*int32)(unsafe.Add(a, _consts[37]))
	if aw == I {
		i = I
		goto g
	}
	J = aw
A:
	K = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if K != 0 {
		goto B
	}
C:
	ax = *(*int32)(unsafe.Add(a, uint32(J)+32))
	if ax != 0 {
		J = ax
		goto A
	}
	i = I
g:
	if i == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if uint32(L) < 7 {
		goto c
	}
	ay = i + 16
	az = 9214035
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if aA != 0 {
		goto D
	}
	aD = az
E:
	x = aD
	y = 0
h:
	bJ = Fn27806(m, y)
	a = m.M
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	bL = Fn27806(m, bK)
	a = m.M
	if bJ-bL != 0 {
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, _consts[38]))
	if aE == 0 {
		goto l
	}
	aF = *(*int32)(unsafe.Add(a, _consts[39]))
	R = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	if uint32(L-7) < uint32(R) {
		goto l
	}
	S = 0
	if R == S {
		W = S
		goto m
	}
	T = i + 23
	U = aF + 16
	aG = R
F:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if aH == aI {
		goto G
	}
	W = aH - aI
m:
	if W == 0 {
		j = aE
		goto H
	}
l:
	aK = 0
	k = Fn4836(m, ay, L, aK, 2, aK)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if k == 0 {
		goto c
	}
	bN = *(*int32)(unsafe.Add(a, uint32(k)+12))
	X = 0
	aL = Fn4877(m, k+16, bN, X, X, X)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if bP&64 != 0 {
		goto n
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(k)))
	aM = bQ - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = aM
	if aM != 0 {
		goto n
	}
	Fn9438(m, k)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
n:
	if aL == 0 {
		goto c
	}
	j = aL
H:
	Y = j + 36
	c = Fn4834(m, l0, l1, 1)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if bT == 47 {
		goto I
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aP == 0 {
		goto J
	}
	aa = aP
K:
	ab = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	bZ = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(ab+(bZ|aa)<<2)))
	if aQ == -1 {
		goto L
	}
	ac = aQ + ab
	aR = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	if aR == c {
		ae = ac
		goto o
	}
	z = ac
	A = aR
M:
	b0 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if b0 != aa {
		goto i
	}
	if A == 0 {
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, uint32(A)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aS != b1 {
		goto i
	}
	b2 = Fn27942(m, A+16, c+16, aS)
	a = m.M
	if b2 == 0 {
		ae = z
		goto o
	}
i:
	aT = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if aT == -1 {
		goto N
	}
	ad = aT + ab
	aU = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	if aU != c {
		z = ad
		A = aU
		goto M
	}
	ae = ad
o:
	B = ae
p:
	if B == 0 {
		goto O
	}
	af = *(*int32)(unsafe.Add(a, uint32(B)))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if b3&64 != 0 {
		f = af
		goto e
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)))
	aV = b4 - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		f = af
		goto e
	}
	aW = af
P:
	Fn9438(m, c)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	f = aW
e:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(f)+106)))
	if cz&8 == 0 {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = 0
	cC = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bl = cC & 511
	bm = bl | 16384
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = bm
	cD = *(*int32)(unsafe.Add(a, uint32(f)+92))
	if cD != 0 {
		goto R
	}
	bo = bm
S:
	q = f
	E = bo
	F = f + 4
j:
	au = int64(*(*uint32)(unsafe.Add(a, uint32(F))))
	*(*int64)(unsafe.Add(a, uint32(e)+104)) = au
	*(*int64)(unsafe.Add(a, uint32(e)+120)) = au
	*(*int64)(unsafe.Add(a, uint32(e)+88)) = au
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(j)+228)))
	if cE&4 == 0 {
		goto T
	}
U:
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = -1
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 12
	if q != 0 {
		goto V
	}
W:
	*(*int64)(unsafe.Add(a, uint32(e)+80)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = -1
	d = e + 16
	cF = m.G0
	b = cF - 224
	m.G0 = b
	r = 2
	G = 4
	if uint32(r) < uint32(l2-9) {
		goto X
	}
	cG = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cH = Fn12051(m)
	a = m.M
	if cG == cH {
		goto Y
	}
	cI = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cJ = Fn12052(m)
	a = m.M
	if cI == cJ {
		goto Z
	}
	am = 1
	an = 0
	ao = Fn12053(m, an, an)
	a = m.M
	if ao <= an {
		s = am
		t = r
		u = G
		goto f
	}
	ap = Fn9488(m, ao, 4, 0)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	bp = Fn12053(m, ao, ap)
	a = m.M
	if bp <= 0 {
		ar = am
		as = r
		at = G
		goto q
	}
	cL = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aq = ap
	bq = bp
aa:
	cM = *(*int32)(unsafe.Add(a, uint32(aq)))
	if cM != cL {
		goto ab
	}
	ar = 8
	as = 16
	at = 32
q:
	Fn9438(m, ap)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	s = ar
	t = as
	u = at
f:
	switch l2 {
	case 0:
		goto ac
	case 1:
		goto ad
	case 2:
		goto ae
	case 3:
		goto af
	case 4:
		goto ag
	case 5:
		goto ah
	case 6:
		goto ai
	case 7:
		goto aj
	case 8:
		goto ak
	case 9:
		goto al
	case 10:
		goto am
	case 11:
		goto an
	case 12:
		goto ao
	case 13:
		goto ap
	case 14:
		goto aq
	case 15:
		goto ar
	case 16, 17:
		goto as
	default:
	}
	bB = 0
	Fn8924(m, bB, 2, 8711772, bB)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = 2
b:
	m.G0 = b + 224
d:
	m.G0 = e + 160
	return
z:
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = 2
	goto d
c:
	m.T0[l3].(func(*base.Module, int32, int32))(m, l4, l5)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	goto d
at:
	bG = *(*int32)(unsafe.Add(a, uint32(K)+104))
	i = bG
	goto g
B:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bF != 1 {
		goto at
	}
	goto C
D:
	N = i + 17
	l = az
	O = 6
	n = aA
au:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if P == 0 {
		x = l
		y = n
		goto h
	}
	if O == 0 {
		x = l
		y = n
		goto h
	}
	if n != P {
		goto av
	}
aw:
	Q = 1
	aB = l + Q
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if aC != 0 {
		N = N + Q
		l = aB
		O = O - Q
		n = aC
		goto au
	}
	aD = aB
	goto E
av:
	bH = Fn27806(m, n)
	a = m.M
	bI = Fn27806(m, P)
	a = m.M
	if bH != bI {
		x = l
		y = n
		goto h
	}
	goto aw
G:
	V = 1
	aJ = aG - V
	if aJ != 0 {
		T = T + V
		U = U + V
		aG = aJ
		goto F
	}
	W = S
	goto m
a:
	return
r:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if cf&64 != 0 {
		goto s
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	a6 = cg - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	if a6 != 0 {
		goto s
	}
	Fn9438(m, c)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
s:
	ci = 25545536
	a7 = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, _consts[40])) = 0
	cj = 25545532
	a8 = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, _consts[41])) = 9215187
	g = Fn4834(m, l0, l1, 1)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	a9 = g + 17
	cl = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ba = Fn11250(m, j+36, a9, cl-1)
	a = m.M
	if ba != 0 {
		goto ax
	}
	cq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cr = Fn11250(m, j+80, a9, cq-1)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[40])) = a7
	*(*int32)(unsafe.Add(a, _consts[41])) = a8
	cs = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bc = cs & 64
	if cr != 0 {
		goto ay
	}
	if bc != 0 {
		goto t
	}
	cv = *(*int32)(unsafe.Add(a, uint32(g)))
	bf = cv - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bf
	if bf != 0 {
		goto t
	}
	Fn9438(m, g)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
t:
	if 7 <= uint32(l2-9) {
		goto az
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = 2
	goto d
O:
	aX = j + 80
	aY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aY == 0 {
		goto aB
	}
	ag = aY
aC:
	ah = *(*int32)(unsafe.Add(a, uint32(aX)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(ah+(b8|ag)<<2)))
	if aZ == -1 {
		goto aD
	}
	ai = aZ + ah
	a0 = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	if a0 == c {
		ak = ai
		goto u
	}
	C = ai
	D = a0
aE:
	b9 = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if b9 != ag {
		goto k
	}
	if D == 0 {
		goto k
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if a1 != ca {
		goto k
	}
	cb = Fn27942(m, D+16, c+16, a1)
	a = m.M
	if cb == 0 {
		ak = C
		goto u
	}
k:
	a2 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if a2 == -1 {
		goto aF
	}
	aj = a2 + ah
	a3 = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	if a3 != c {
		C = aj
		D = a3
		goto aE
	}
	ak = aj
u:
	al = ak
v:
	if al == 0 {
		goto r
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if cc&64 != 0 {
		goto w
	}
	cd = *(*int32)(unsafe.Add(a, uint32(c)))
	a4 = cd - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = a4
	if a4 != 0 {
		goto w
	}
	Fn9438(m, c)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
w:
	if uint32(l2-9) <= 6 {
		goto aG
	}
	a5 = 16895
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = a5
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = 0
	q = 0
	E = a5
	F = j + 172
	goto j
I:
	bU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aN = Fn11250(m, Y, c+17, bU-1)
	a = m.M
	if aN == 0 {
		goto r
	}
	Z = *(*int32)(unsafe.Add(a, uint32(aN)))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bV&64 != 0 {
		f = Z
		goto e
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	aO = bW - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO == 0 {
		aW = Z
		goto P
	}
	f = Z
	goto e
J:
	bX = Fn11765(m, c)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aa = bY
	goto K
L:
	B = 0
	goto p
N:
	B = 0
	goto p
aB:
	b6 = Fn11765(m, c)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ag = b7
	goto aC
aD:
	al = 0
	goto v
aF:
	al = 0
	goto v
aG:
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = 3
	goto d
ax:
	cm = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, _consts[40])) = a7
	*(*int32)(unsafe.Add(a, _consts[41])) = a8
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if cn&64 != 0 {
		goto x
	}
	co = *(*int32)(unsafe.Add(a, uint32(g)))
	bb = co - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bb
	if bb != 0 {
		goto x
	}
	Fn9438(m, g)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
x:
	if 6 < uint32(l2-9) {
		f = cm
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = 3
	goto d
ay:
	if bc != 0 {
		goto y
	}
	ct = *(*int32)(unsafe.Add(a, uint32(g)))
	bd = ct - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bd
	if bd != 0 {
		goto y
	}
	Fn9438(m, g)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
y:
	if !(uint32(l2-9) <= 6) {
		be = 16895
		*(*int32)(unsafe.Add(a, uint32(e)+40)) = be
		*(*int64)(unsafe.Add(a, uint32(e)+64)) = 0
		q = 0
		E = be
		F = j + 172
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = 3
	goto d
az:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l0
	bg = 9084663
	if l2 == 16 {
		goto aH
	}
	bh = 9355702
aI:
	if l2 == 8 {
		goto aJ
	}
	bi = bh
aK:
	*(*int32)(unsafe.Add(a, uint32(e))) = bi
	Fn8924(m, 0, 2, 8564876, e)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto aA
aH:
	bh = bg
	goto aI
aJ:
	bi = bg
	goto aK
Q:
	ev = int64(*(*uint32)(unsafe.Add(a, uint32(f))))
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = ev
	cA = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cB = *(*int32)(unsafe.Add(a, uint32(f)+92))
	if cB != 0 {
		goto aL
	}
	bj = 32768
aM:
	bk = cA&511 | bj
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = bk
	q = f
	E = bk
	F = f + 4
	goto j
aL:
	bj = 40960
	goto aM
R:
	bn = bl | 57344
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = bn
	bo = bn
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = E & 65389
	goto U
V:
	ew = int64(*(*uint16)(unsafe.Add(a, uint32(q)+104)))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ew
	goto W
X:
	s = 1
	t = r
	u = G
	goto f
Y:
	s = 64
	t = 128
	u = 256
	goto f
Z:
	s = 8
	t = 16
	u = 32
	goto f
ab:
	br = bq - 1
	if br != 0 {
		aq = aq + 4
		bq = br
		goto aa
	}
	ar = am
	as = r
	at = G
	goto q
as:
	bA = Fn11253(m)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l5))) = bA
	h = 4
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = h
	eC = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*uint32)(unsafe.Add(a, uint32(b)+208)) = uint32(eC)
	eD = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*uint32)(unsafe.Add(a, uint32(b)+192)) = uint32(eD)
	db = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = db
	eE = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*uint32)(unsafe.Add(a, uint32(b)+160)) = uint32(eE)
	dc = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dd
	eF = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h
	*(*uint32)(unsafe.Add(a, uint32(b)+112)) = uint32(eF)
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	eG = *(*int64)(unsafe.Add(a, uint32(d)+48))
	*(*uint32)(unsafe.Add(a, uint32(b)+96)) = uint32(eG)
	eH = *(*int64)(unsafe.Add(a, uint32(d)+72))
	*(*uint32)(unsafe.Add(a, uint32(b)+80)) = uint32(eH)
	eI = *(*int64)(unsafe.Add(a, uint32(d)+88))
	*(*uint32)(unsafe.Add(a, uint32(b)+64)) = uint32(eI)
	eJ = *(*int64)(unsafe.Add(a, uint32(d)+104))
	*(*uint32)(unsafe.Add(a, uint32(b)+48)) = uint32(eJ)
	de = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = de
	eK = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*uint32)(unsafe.Add(a, uint32(b)+16)) = uint32(eK)
	df = Fn11300(m, bA, b+208)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l5)))
	di = Fn11300(m, dh, b+192)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l5)))
	dl = Fn11300(m, dk, b+176)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l5)))
	do = Fn11300(m, dn, b+160)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l5)))
	dr = Fn11300(m, dq, b+144)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	dt = *(*int32)(unsafe.Add(a, uint32(l5)))
	du = Fn11300(m, dt, b+128)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	dw = *(*int32)(unsafe.Add(a, uint32(l5)))
	dx = Fn11300(m, dw, b+112)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	dz = *(*int32)(unsafe.Add(a, uint32(l5)))
	dA = Fn11300(m, dz, b+96)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	dC = *(*int32)(unsafe.Add(a, uint32(l5)))
	dD = Fn11300(m, dC, b+80)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	dF = *(*int32)(unsafe.Add(a, uint32(l5)))
	dG = Fn11300(m, dF, b - -64)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	dI = *(*int32)(unsafe.Add(a, uint32(l5)))
	dJ = Fn11300(m, dI, b+48)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	dL = *(*int32)(unsafe.Add(a, uint32(l5)))
	dM = Fn11300(m, dL, b+32)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	dO = *(*int32)(unsafe.Add(a, uint32(l5)))
	dP = Fn11300(m, dO, b+16)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	dR = *(*int32)(unsafe.Add(a, uint32(l5)))
	dS = Fn11292(m, dR, 8427016, 3, b+208)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	dU = *(*int32)(unsafe.Add(a, uint32(l5)))
	dV = Fn11292(m, dU, 8633540, 3, b+192)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	dX = *(*int32)(unsafe.Add(a, uint32(l5)))
	dY = Fn11292(m, dX, 8854400, 4, b+176)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(l5)))
	d1 = Fn11292(m, d0, 8721313, 5, b+160)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(l5)))
	d4 = Fn11292(m, d3, 8889756, 3, b+144)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	d7 = Fn11292(m, d6, 8892088, 3, b+128)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(l5)))
	ea = Fn11292(m, d9, 8427015, 4, b+112)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	ec = *(*int32)(unsafe.Add(a, uint32(l5)))
	ed = Fn11292(m, ec, 8773817, 4, b+96)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	ef = *(*int32)(unsafe.Add(a, uint32(l5)))
	eg = Fn11292(m, ef, 8819549, 5, b+80)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	ei = *(*int32)(unsafe.Add(a, uint32(l5)))
	ej = Fn11292(m, ei, 8819286, 5, b - -64)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	el = *(*int32)(unsafe.Add(a, uint32(l5)))
	em = Fn11292(m, el, 8819539, 5, b+48)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	eo = *(*int32)(unsafe.Add(a, uint32(l5)))
	ep = Fn11292(m, eo, 8772147, 7, b+32)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	er = *(*int32)(unsafe.Add(a, uint32(l5)))
	es = Fn11292(m, er, 8533826, 6, b+16)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	goto b
ar:
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = 3
	goto b
aq:
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if c9&61440 == 40960 {
		goto aN
	}
	bz = 2
aO:
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = bz
	goto b
ap:
	c8 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if c8&61440 == 16384 {
		goto aP
	}
	by = 2
aQ:
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = by
	goto b
ao:
	c7 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if c7&61440 == 32768 {
		goto aR
	}
	bx = 2
aS:
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = bx
	goto b
an:
	bu = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if bu&61440 == 16384 {
		goto aT
	}
	bv = 3
aU:
	if bu&s != 0 {
		goto aV
	}
	bw = 2
aW:
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = bw
	goto b
am:
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if c6&u != 0 {
		goto aX
	}
	bt = 2
aY:
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = bt
	goto b
al:
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if c5&t != 0 {
		goto aZ
	}
	bs = 2
a0:
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = bs
	goto b
ak:
	cR = *(*int32)(unsafe.Add(a, uint32(d)+24))
	H = cR & 61440
	if H == 40960 {
		goto a1
	}
	if H != 32768 {
		goto a2
	}
	w = Fn9459(m)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	cZ = 0
	*(*uint8)(unsafe.Add(a, uint32(w)+20)) = uint8(cZ)
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = 1701603686
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 17179869184
	*(*int64)(unsafe.Add(a, uint32(w))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l5))) = w
	goto b
aj:
	eB = *(*int64)(unsafe.Add(a, uint32(d)+104))
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = 4
	*(*uint32)(unsafe.Add(a, uint32(l5))) = uint32(eB)
	goto b
ai:
	eA = *(*int64)(unsafe.Add(a, uint32(d)+88))
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = 4
	*(*uint32)(unsafe.Add(a, uint32(l5))) = uint32(eA)
	goto b
ah:
	ez = *(*int64)(unsafe.Add(a, uint32(d)+72))
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = 4
	*(*uint32)(unsafe.Add(a, uint32(l5))) = uint32(ez)
	goto b
ag:
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l5))) = cQ
	goto b
af:
	cP = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l5))) = cP
	goto b
ae:
	ey = *(*int64)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = 4
	*(*uint32)(unsafe.Add(a, uint32(l5))) = uint32(ey)
	goto b
ad:
	ex = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = 4
	*(*uint32)(unsafe.Add(a, uint32(l5))) = uint32(ex)
	goto b
ac:
	cO = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l5))) = cO
	goto b
a1:
	v = Fn9459(m)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	cT = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+20)) = uint8(cT)
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = 1802398060
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 17179869184
	*(*int64)(unsafe.Add(a, uint32(v))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l5))) = v
	goto b
a3:
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	Fn8924(m, 0, 8, 9228835, b)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	p = Fn9459(m)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 30064771072
	*(*int64)(unsafe.Add(a, uint32(p))) = 94489280513
	c2 = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+23)) = uint8(c2)
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l5))) = p
	c3 = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = c3
	c4 = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(p)+19)) = c4
	goto b
a2:
	if H != 16384 {
		goto a3
	}
	o = Fn9459(m)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 12884901888
	*(*int64)(unsafe.Add(a, uint32(o))) = 94489280513
	cV = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+19)) = uint8(cV)
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l5))) = o
	cW = int32(*(*uint16)(unsafe.Add(a, _consts[44])))
	*(*uint16)(unsafe.Add(a, uint32(o)+16)) = uint16(cW)
	cX = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	*(*uint8)(unsafe.Add(a, uint32(o)+18)) = uint8(cX)
	goto b
aZ:
	bs = 3
	goto a0
aX:
	bt = 3
	goto aY
aT:
	bv = 2
	goto aU
aV:
	bw = bv
	goto aW
aR:
	bx = 3
	goto aS
aP:
	by = 3
	goto aQ
aN:
	bz = 3
	goto aO
}
func Fn4723(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, ck, b, cl, cm, cn, co, cp, cq, cr, cs, ct, aV, cu, cv, cw int32
	var cx, cy, g, cz, cA, cB, cC, cD, cE, cF, cG, aW, ah, aX, ai, aj int32
	var cH, aY, cI, o, c, f, ak, E, cJ, aZ, F, h, G, a0, a1, al int32
	var p, am, x, a2, an, a3, a4, H, I, a5, a6, cK, a7, a8, ao, q int32
	var ap, y, a9, aq, ba, bb, J, K, bc, bd, cL, ar, cM, cN, cO, be int32
	var bf, bg, as, r, at, z, bh, au, bi, bj, L, N, bk, bl, cP, cQ int32
	var bm, s, cR, cS, cT, av, cU, bn, i, aw, cV, bo, n, O, cW, bp int32
	var bq, cX, cY, br, bs, bt, bu, bv, cZ, c0, c1, j, c2, bw, c3, t int32
	var c4, c5, c6, c7, c8, c9, bx, da, by, bz, db, dc, dd, bA, de, bB int32
	var df, P, bC, ax, dg, bD, bE, dh, bF, di, dj, A, k, Q, R, ay int32
	var dk, B, dl, bG, dm, dn, do, dp, bH, bI, dq, bJ, dr, ds, dt, du int32
	var bK, dv, dw, bL, dx, bM, dy, dz, dA, dB, bN, dC, S, dD, dE, dF int32
	var az, dG, bO, dH, bP, dI, dJ, C, u, dK, D, dL, dM, dN, dO, dP int32
	var dQ, dR, dS, dT, dU, bQ, dV, dW, bR, bS, bT, T, bU, dX, bV, bW int32
	var dY, bX, dZ, U, aA, V, bY, d0, l, d1, d2, aB, bZ, b0, W, b1 int32
	var d3, d4, b2, d5, d6, d7, b3, X, b4, v, e, d8, aC, Y, d9, aD int32
	var aE, ea, eb, ec, b5, aF, aG, aH, aI, ed, ee, ef, eg, eh, ei, ej int32
	var ek, aJ, el, em, aK, en, eo, b6, b7, aL, ep, eq, er, es, et, eu int32
	var ev, ew, ex, ey, ez, aM, eA, eB, Z, aa, eC, b8, eD, eE, eF, b9 int32
	var ca, eG, aN, ab, eH, cb, ac, cc, eI, ad, eJ, cd, ce, aO, eK, eL int32
	var eM, eN, cf, aP, eO, eP, eQ, aQ, eR, cg, ch, eS, ci, cj, eT, eU int32
	var aR, eV, aS, aT, eW, eX, ae, eY, af, ag, eZ, e0, e1, e2, e3, e4 int32
	var w, aU int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = cv, c6, dv, dL, dN, dP, dR, dV, eb, ej, eu, ew, eL, eP
	d = 0
	w = 0
	ck = m.G0
	b = ck - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d
	cl = *(*int32)(unsafe.Add(a, _consts[46]))
	cm = Fn27955(m, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+112))) = b + 268
	*(*int32)(unsafe.Add(a, uint32(b+116))) = b + 216
	*(*int32)(unsafe.Add(a, uint32(b+120))) = b + 196
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b + 164
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b + 188
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b + 168
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b + 184
	co = Fn9560(m, cn, 9287839, b+96)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if co == -1 {
		goto b
	}
	Fn4829(m)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b)+164))
	cs = Fn4837(m, cr, b+192)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if cs != 0 {
		goto E
	}
	g = *(*int32)(unsafe.Add(a, _consts[47]))
	if g == 0 {
		goto b
	}
	cz = *(*int32)(unsafe.Add(a, _consts[48]))
	if cz == 0 {
		goto b
	}
	cA = Fn27948(m, g, 9028331)
	a = m.M
	if cA == 0 {
		goto c
	}
	cB = Fn27948(m, g, 9018969)
	a = m.M
	if cB == 0 {
		goto c
	}
	cC = Fn27948(m, g, 9104188)
	a = m.M
	if cC == 0 {
		goto c
	}
	cD = Fn27948(m, g, 9125114)
	a = m.M
	if cD == 0 {
		goto c
	}
	cE = Fn27948(m, g, 9041736)
	a = m.M
	if cE == 0 {
		goto c
	}
	cF = Fn27948(m, g, 9092454)
	a = m.M
	if cF == 0 {
		goto c
	}
	cG = Fn27948(m, g, 9018220)
	a = m.M
	if cG != 0 {
		goto b
	}
c:
	aW = *(*int32)(unsafe.Add(a, _consts[36]))
	if aW != 0 {
		o = aW
		goto h
	}
	ah = 0
	aX = *(*int32)(unsafe.Add(a, _consts[37]))
	if aX == ah {
		o = ah
		goto h
	}
	ai = aX
F:
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if aj != 0 {
		goto G
	}
H:
	aY = *(*int32)(unsafe.Add(a, uint32(ai)+32))
	if aY != 0 {
		ai = aY
		goto F
	}
	o = ah
h:
	if o == 0 {
		goto b
	}
	c = o + 16
	f = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ak = 0
	if f == ak {
		F = ak
		goto q
	}
	E = f
I:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(E+(c-1)))))
	if 47 != cJ {
		goto J
	}
	F = c + E - 1
q:
	if F != 0 {
		goto K
	}
	h = c
L:
	switch cm - 3 {
	case 0:
		goto M
	default:
	case 5:
		goto N
	case 6:
		goto O
	}
d:
	P = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = P
	bC = Fn27963(m, P, h)
	a = m.M
	if bC == 0 {
		goto b
	}
	ax = c - h + f + bC
	dg = Fn27955(m, P)
	a = m.M
	bD = dg + (P - ax)
	bE = Fn9495(m, ax, bD)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(b)+180))
	di = Fn9495(m, bF, ax-bF)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	A = bE
	k = bD
	Q = di
	R = d
	ay = 1
r:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if dk == 0 {
		C = A
		u = k
		goto e
	}
	B = Fn9485(m, k&-8+24)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(B))) = 94489280513
	bG = B + 16
	if k != 0 {
		goto P
	}
Q:
	dm = 0
	*(*uint8)(unsafe.Add(a, uint32(bG+k))) = uint8(dm)
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = B
	Fn9438(m, A)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = b + 144
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = b + 128
	do = Fn10030(m, b+216, b+196)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+153)))
	if do == -1 {
		goto R
	}
	if bH&255 == 0 {
		goto s
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b)+144))
	dx = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = dx - 1
	*(*int32)(unsafe.Add(a, uint32(bL))) = bM
	if bM != 0 {
		goto s
	}
	dy = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn9438(m, dy)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
s:
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+136)))
	switch dA - 2 {
	case 0, 1:
		goto S
	default:
	case 4:
		goto T
	}
	Fn11796(m, b+128)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	dU = *(*int32)(unsafe.Add(a, _consts[49]))
	bQ = 0
	dV = Fn10001(m, dU, bQ, 8799699, bQ)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
i:
	bR = 0
	af = bR
	ag = bR
j:
	if ay == 0 {
		goto U
	}
t:
	Fn9438(m, Q)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	Fn9438(m, af)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	e3 = *(*int32)(unsafe.Add(a, _consts[50]))
	if ag|e3 != 0 {
		goto b
	}
	Fn10005(m)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
b:
	m.G0 = b + 272
	return
a:
	return
E:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if aV == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aV
	cu = *(*int32)(unsafe.Add(a, _consts[49]))
	cv = Fn10001(m, cu, 0, 8580213, b+80)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn9438(m, cx)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	goto b
V:
	cI = *(*int32)(unsafe.Add(a, uint32(aj)+104))
	o = cI
	goto h
G:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if cH != 1 {
		goto V
	}
	goto H
J:
	aZ = E - 1
	if aZ != 0 {
		E = aZ
		goto I
	}
	F = ak
	goto q
K:
	h = F + 1
	goto L
f:
	cQ = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if cQ != 0 {
		goto W
	}
	j = Fn9103(m, 9110428, 11)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	bw = Fn27963(m, j, h)
	a = m.M
	if bw == 0 {
		goto X
	}
	t = Fn9103(m, 9067148, 9)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = t
	if t != 0 {
		goto Y
	}
	c8 = Fn9494(m, j)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c8
	bx = Fn9495(m, 9355702, 0)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bx
	by = bx
	bz = d
Z:
	db = Fn9495(m, j, c+f-(j+h)+bw)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	Fn9438(m, j)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	A = by
	k = bz
	Q = db
	R = 1
	ay = d
	goto r
O:
	be = *(*int32)(unsafe.Add(a, _consts[46]))
	bf = 8933151
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	if bg == 0 {
		goto aa
	}
	as = be + 1
	r = bf
	at = 8
	z = bg
ab:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if z != bh {
		L = r
		N = z
		goto k
	}
	if bh == 0 {
		L = r
		N = z
		goto k
	}
	if at == 0 {
		L = r
		N = z
		goto k
	}
	au = 1
	bi = r + au
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if bj != 0 {
		as = as + au
		r = bi
		at = at - au
		z = bj
		goto ab
	}
	L = bi
	N = 0
k:
	bk = L
	bl = N
ac:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if bl-cP != 0 {
		goto d
	}
	goto f
M:
	ar = *(*int32)(unsafe.Add(a, _consts[46]))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if cM != 99 {
		goto d
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+1)))
	if cN != 103 {
		goto d
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+2)))
	if cO == 105 {
		goto f
	}
	goto d
N:
	G = *(*int32)(unsafe.Add(a, _consts[46]))
	a0 = 8729589
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if a1 == 0 {
		goto ad
	}
	al = G + 1
	p = a0
	am = 7
	x = a1
ae:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if x != a2 {
		H = p
		I = x
		goto l
	}
	if a2 == 0 {
		H = p
		I = x
		goto l
	}
	if am == 0 {
		H = p
		I = x
		goto l
	}
	an = 1
	a3 = p + an
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if a4 != 0 {
		al = al + an
		p = a3
		am = am - an
		x = a4
		goto ae
	}
	H = a3
	I = 0
l:
	a5 = H
	a6 = I
af:
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if a6-cK == 0 {
		goto f
	}
	a7 = 8729580
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if a8 == 0 {
		goto ag
	}
	ao = G + 1
	q = a7
	ap = 7
	y = a8
ah:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if y != a9 {
		J = q
		K = y
		goto m
	}
	if a9 == 0 {
		J = q
		K = y
		goto m
	}
	if ap == 0 {
		J = q
		K = y
		goto m
	}
	aq = 1
	ba = q + aq
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if bb != 0 {
		ao = ao + aq
		q = ba
		ap = ap - aq
		y = bb
		goto ah
	}
	J = ba
	K = 0
m:
	bc = J
	bd = K
ai:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	if bd-cL != 0 {
		goto d
	}
	goto f
ad:
	a5 = a0
	a6 = 0
	goto af
ag:
	bc = a7
	bd = 0
	goto ai
aa:
	bk = bf
	bl = 0
	goto ac
aj:
	bB = 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = -4294967295
	Fn11865(m, bB, 9228203, b - -64)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	bA = 1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bA
	Fn11865(m, bA, 9228203, b+48)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	bm = *(*int32)(unsafe.Add(a, _consts[52]))
	s = Fn11250(m, bm, 9110428, 11)
	a = m.M
	if s == 0 {
		goto b
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if cR != 6 {
		goto b
	}
	cS = *(*int32)(unsafe.Add(a, uint32(s)))
	cT = Fn27963(m, cS+16, h)
	a = m.M
	if cT == 0 {
		goto b
	}
	av = Fn11250(m, bm, 9067148, 9)
	a = m.M
	if av == 0 {
		goto u
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(av)+8)))
	if cU != 6 {
		goto u
	}
	bn = *(*int32)(unsafe.Add(a, uint32(av)))
	i = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	aw = Fn9495(m, bn+16, i)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aw
	bo = *(*int32)(unsafe.Add(a, uint32(s)))
	n = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	aU = base.I64_extend_i32_u(n) + base.I64_extend_i32_u(i)
	if 4294967296 <= uint64(aU) {
		goto ak
	}
	if aU == 4294967295 {
		goto aj
	}
	O = Fn9485(m, base.I32_wrap_i64(aU)+1)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	if n == 0 {
		goto v
	}
	if n == 0 {
		goto v
	}
	base.MemoryCopy(m, O, bo+16, n)
v:
	if i == 0 {
		goto w
	}
	if i == 0 {
		goto w
	}
	base.MemoryCopy(m, O+n, aw, i)
w:
	bp = 0
	*(*uint8)(unsafe.Add(a, uint32(O+n+i))) = uint8(bp)
	br = aw
	bs = O
	bt = i
	bu = bp
al:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bs
	bv = *(*int32)(unsafe.Add(a, uint32(s)))
	cZ = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	c0 = Fn9495(m, bv+16, cZ)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	A = br
	k = bt
	Q = c0
	R = 1
	ay = bu
	goto r
u:
	bq = Fn9495(m, 9355702, 0)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bq
	cY = *(*int32)(unsafe.Add(a, uint32(s)))
	br = bq
	bs = cY + 16
	bt = d
	bu = 1
	goto al
X:
	Fn9438(m, j)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto b
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = t
	c5 = Fn27955(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	c6 = Fn11843(m, b+180, 0, 8559507, b+32)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	by = t
	bz = c5
	goto Z
x:
	Z = 0
	aa = Fn4877(m, c, f, Z, Z, Z)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	if aa != 0 {
		goto am
	}
an:
	eE = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn4724(m, aa, c, eE)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	ae = Z
n:
	Fn9438(m, e)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	af = X
	ag = ae
	goto j
o:
	Fn9438(m, aC)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aD != 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 8629321
	aF = 10
	aG = 0
y:
	aH = 0
	aI = Fn4877(m, c, f, aH, aH, aH)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	if aI != 0 {
		goto ap
	}
aq:
	eh = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn4724(m, aI, c, eh)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
ar:
	aM = 0
	if aG == aM {
		af = Y
		ag = aM
		goto j
	}
	eA = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn9438(m, eA)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	af = Y
	ag = aM
	goto j
as:
	bS = 1
	bT = u - bS
	T = C + bS
	bU = Fn11250(m, 25545332, c, f)
	a = m.M
	if bU == 0 {
		goto at
	}
	bV = bU
au:
	bW = 0
	dY = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = dY + 36
	dZ = Fn11250(m, bX, T, bT)
	a = m.M
	if dZ != 0 {
		b3 = bW
		goto av
	}
	U = bW
	aA = bT
	V = d
	bY = d
aw:
	d0 = Fn27955(m, T)
	a = m.M
	l = Fn27943(m, T, 47, d0+1)
	a = m.M
	if U != 0 {
		goto ax
	}
	if l != 0 {
		goto ay
	}
	if V == 0 {
		goto z
	}
	d2 = 47
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(d2)
z:
	b3 = 0
av:
	X = b3
	b4 = 0
	v = u
az:
	e = *(*int32)(unsafe.Add(a, uint32(b)+172))
	switch v {
	case 0:
		aC = e
		Y = X
		goto o
	case 1:
		goto aA
	default:
		goto x
	}
S:
	dK = m.G0
	D = dK - 16
	m.G0 = D
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 1730871820314
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = 8929678
	dL = Fn9096(m, 0, D+4)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	dN = Fn9097(m)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	dP = Fn8985(m, 9292811, 80)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	dR = Fn8985(m, 9139290, 35)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	m.G0 = D + 16
	goto i
e:
	if u != 0 {
		goto as
	}
	aC = C
	Y = 0
	goto o
P:
	base.MemoryCopy(m, bG, A, k)
	goto Q
R:
	if bH&255 == 0 {
		goto A
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+144))
	dq = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = dq - 1
	*(*int32)(unsafe.Add(a, uint32(bI))) = bJ
	if bJ != 0 {
		goto A
	}
	dr = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn9438(m, dr)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
A:
	dt = *(*int32)(unsafe.Add(a, _consts[50]))
	if dt != 0 {
		goto i
	}
	du = *(*int32)(unsafe.Add(a, _consts[49]))
	bK = 0
	dv = Fn10001(m, du, bK, 8724791, bK)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	goto i
T:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+240))
	bN = *(*int32)(unsafe.Add(a, uint32(dB)))
	dC = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	S = Fn9495(m, bN+16, dC)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = S
	dE = *(*int32)(unsafe.Add(a, uint32(b)+240))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	az = *(*int32)(unsafe.Add(a, uint32(dF)+12))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+137)))
	if dG == 0 {
		C = S
		u = az
		goto e
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+128))
	dH = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = dH - 1
	*(*int32)(unsafe.Add(a, uint32(bO))) = bP
	if bP != 0 {
		C = S
		u = az
		goto e
	}
	dI = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Fn9438(m, dI)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	C = S
	u = az
	goto e
at:
	dX = Fn11250(m, 25545656, c, f)
	a = m.M
	bV = dX
	goto au
aB:
	d4 = 47
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(d4)
	b2 = W + 1
	d5 = Fn9495(m, l, b2)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	d7 = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(d7)
	X = d5
	b4 = b2
	v = aB - W
	goto az
B:
	b0 = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(b0)
	W = Fn27955(m, l+1)
	a = m.M
	b1 = aB + (W ^ -1)
	d3 = Fn11250(m, bX, T, b1)
	a = m.M
	if d3 == b0 {
		U = l
		aA = b1
		V = bZ
		bY = W
		goto aw
	}
	goto aB
ax:
	d1 = 47
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(d1)
	if l == 0 {
		goto z
	}
	aB = aA + bY + 1
	bZ = U
	goto B
ay:
	aB = aA
	bZ = V
	goto B
aA:
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if d8 != 47 {
		goto x
	}
	aC = e
	Y = X
	goto o
ao:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aE
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if ea == 47 {
		aF = aD
		aG = 0
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aE
	eb = Fn11843(m, b+172, 0, 8561992, b+16)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	b5 = 1
	aF = aD + b5
	aG = b5
	goto y
aC:
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = 1292785156126
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 8400962
	ej = Fn9096(m, 0, b+144)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	aJ = 0
	if R == aJ {
		goto aD
	}
	b6 = aJ
	b7 = aJ
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	aL = *(*int32)(unsafe.Add(a, uint32(b)+180))
	ep = Fn27955(m, aL)
	a = m.M
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(ep+aL-1))))
	*(*int32)(unsafe.Add(a, uint32(b))) = aL
	er = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = er + base.B2i32(eq == 47)
	es = Fn11843(m, b+144, 4096, 8559446, b)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = es
	if R == 0 {
		goto aF
	}
aG:
	eu = Fn9096(m, 0, b+144)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	ew = Fn9097(m)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	ey = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn9438(m, ey)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	goto ar
ap:
	ee = *(*int32)(unsafe.Add(a, uint32(b)+172))
	ef = Fn4883(m, aI, ee, aF, 0)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	if ef != 0 {
		goto aC
	}
	goto aq
aD:
	el = *(*int32)(unsafe.Add(a, uint32(b)+180))
	em = Fn27963(m, el, h)
	a = m.M
	aK = em + (c - h) + f
	en = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	eo = 0
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(eo)
	b6 = aK
	b7 = en
	goto aE
aF:
	*(*uint8)(unsafe.Add(a, uint32(b6))) = uint8(b7)
	goto aG
aH:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if b9 == 0 {
		goto g
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	eG = *(*int32)(unsafe.Add(a, uint32(ca)+24))
	if eG == 0 {
		goto g
	}
	aN = 0
	if v == aN {
		ac = aN
		goto C
	}
	ab = v
aI:
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(ab+(e-1)))))
	if 46 != eH {
		goto aJ
	}
	ac = e + ab - 1
C:
	if ac == 0 {
		goto g
	}
	cc = ac + 1
	eI = Fn27955(m, cc)
	a = m.M
	ad = Fn11250(m, ca, cc, eI)
	a = m.M
	if ad == 0 {
		goto g
	}
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+8)))
	switch eJ - 4 {
	case 0:
		goto aK
	default:
	case 2:
		goto aL
	}
	aP = 0
	eO = *(*int32)(unsafe.Add(a, _consts[49]))
	eP = Fn10001(m, eO, aP, 8896759, aP)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	ae = aP
	goto n
am:
	b8 = Fn4883(m, aa, e, v, 0)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	if b8 != 0 {
		goto aH
	}
	goto an
p:
	eW = Fn4725(m, aa, b8, aT, aS, e, v, c, Q, b4)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	ae = eW
	goto n
g:
	aQ = b + 176
	eR = Fn27955(m, e)
	a = m.M
	cg = Fn27943(m, e, 46, eR+1)
	a = m.M
	if cg == 0 {
		goto aM
	}
	ch = cg + 1
	eS = Fn27955(m, ch)
	a = m.M
	ci = Fn11250(m, 25545568, ch, eS)
	a = m.M
	if ci == 0 {
		goto aN
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	eT = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eT
	eU = int32(*(*int8)(unsafe.Add(a, uint32(cj)+8)))
	aR = eU
D:
	eV = *(*int32)(unsafe.Add(a, uint32(b)+176))
	aS = aR
	aT = eV
	goto p
aJ:
	cb = ab - 1
	if cb != 0 {
		ab = cb
		goto aI
	}
	ac = aN
	goto C
aL:
	eN = *(*int32)(unsafe.Add(a, uint32(ad)))
	cf = eN + 16
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cf
	aS = 2
	aT = cf
	goto p
aK:
	cd = *(*int32)(unsafe.Add(a, uint32(ad)))
	if uint32(cd) <= 1 {
		goto aO
	}
	aO = 0
	eK = *(*int32)(unsafe.Add(a, _consts[49]))
	eL = Fn10001(m, eK, aO, 8896663, aO)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	ae = aO
	goto n
aO:
	ce = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ce
	aS = cd
	aT = ce
	goto p
aM:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 8675506
	aR = 2
	goto D
aN:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 8700277
	aR = 2
	goto D
U:
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Fn9438(m, eZ)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	goto t
	goto t
}
func Fn8502(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, cX, b, a0, a1, cY, cZ, c0, c1, c2, c3, c4, a2, al, am, p int32
	var c5, c6, D, a3, a4, a5, c7, a6, a7, c8, c9, da, a8, d, db, an int32
	var E, P, dc, dd, a9, ba, de, bb, bc, df, dg, dh, bd, e, di, dj int32
	var F, ao, dk, dl, be, bf, dm, bg, bh, dn, do, dp, bi, f, dq, dr int32
	var G, H, u, ds, bj, bk, dt, bl, bm, du, dv, dw, bn, g, dx, bo int32
	var bp, dy, dz, ap, v, dA, bq, br, dB, bs, bt, dC, dD, dE, bu, h int32
	var dF, bv, bw, dG, dH, aq, I, dI, dJ, dK, bx, by, dL, bz, bA, dM int32
	var dN, dO, bB, i, dP, q, s, w, Q, R, S, dQ, bC, dR, bD, dS int32
	var ar, dT, dU, as, bE, dV, dW, dX, dY, bF, at, bG, dZ, au, bH, d0 int32
	var bI, d1, bJ, bK, d2, bL, av, bM, d3, d4, bN, d5, d6, bO, d7, d8 int32
	var d9, aw, bP, ea, ax, bQ, eb, bR, ec, bS, bT, ed, bU, ay, bV, ee int32
	var ef, bW, eg, eh, bX, ei, ej, ek, el, bY, T, bZ, b0, em, en, eo int32
	var ep, eq, er, es, et, b1, b2, eu, b3, ev, az, ew, ex, t, ey, U int32
	var ez, eA, aA, V, b4, W, eB, eC, b5, eD, eE, X, b6, eF, b7, eG int32
	var eH, eI, eJ, n, Y, Z, r, b8, eK, eL, eM, b9, eN, ca, aB, cb int32
	var aa, ab, eO, eP, cc, eQ, eR, ac, cd, eS, aC, eT, aD, x, eU, eV int32
	var ce, eW, cf, eX, eY, eZ, aE, J, e0, e1, cg, e2, e3, e4, e5, e6 int32
	var aF, ad, e7, e8, ch, e9, aG, ae, fa, fb, ci, fc, aH, af, fd, fe int32
	var cj, ff, fg, ck, y, fh, fi, j, cl, aI, fj, cm, aJ, cn, fk, aK int32
	var co, fl, cp, fm, cq, cr, fn, cs, aL, ct, fo, fp, cu, fq, fr, cv int32
	var k, cw, cx, cy, fs, o, aM, z, K, cz, ft, fu, fv, cA, fw, cB int32
	var fx, cC, cD, ag, fy, fz, cE, aN, L, N, fA, cF, aO, fB, fC, ah int32
	var A, cG, aP, aQ, aR, cH, cI, cJ, aS, cK, aT, aU, fD, aV, aW, l int32
	var ai, aX, cL, aj, fE, fF, cM, fG, fH, ak, fI, fJ, fK, cN, fL, B int32
	var cO, fM, fN, fO, fP, fQ, cP, fR, fS, fT, cQ, fU, fV, fW, cR, cS int32
	var fX, aY, cT, fY, aZ, O, fZ, C, f0, f1, cU int32
	var cV, cW, f2 int64
	_ = e2
	c = 0
	cX = m.G0
	b = cX - 4560
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 9225378
	a0 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = c
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l2 == a0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = b + 288
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = b + 296
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = b + 300
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = b + 284
	c0 = Fn9560(m, a1, 8738752, b+256)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	if c0 == -1 {
		goto b
	}
K:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+284))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+12))
	if c3 == 0 {
		goto L
	}
	a2 = 1
	al = 8192
	am = -1
	p = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if p == 0 {
		q = am
		s = c
		w = c
		Q = a2
		R = al
		S = c
		goto m
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if c5 == 0 {
		q = am
		s = c
		w = c
		Q = a2
		R = al
		S = c
		goto m
	}
	c6 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+304)) = uint8(c6)
	D = Fn11250(m, p, 8737780, 15)
	a = m.M
	if D != 0 {
		goto M
	}
	an = 1
N:
	E = Fn11250(m, p, 8878781, 11)
	a = m.M
	if E == 0 {
		G = am
		H = c
		goto n
	}
	P = Fn11630(m, E, b+304)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+304)))
	if dd == 1 {
		goto O
	}
	if P < 0 {
		goto P
	}
Q:
	F = Fn11250(m, p, 8537084, 10)
	a = m.M
	if F == 0 {
		G = P
		H = c
		goto n
	}
	ao = Fn11630(m, F, b+304)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+304)))
	if dl == 1 {
		goto R
	}
	if uint32(ao) < 65536 {
		G = P
		H = ao
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 65535
	Fn8924(m, 0, 2, 8432813, b+192)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	G = P
	H = ao
n:
	u = Fn11250(m, p, 8737810, 11)
	a = m.M
	if u == 0 {
		ap = c
		goto v
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if ds != 6 {
		goto S
	}
	bo = *(*int32)(unsafe.Add(a, uint32(u)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	if bp == 0 {
		goto T
	}
	if uint32(bp) < 4096 {
		ap = bo
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 4095
	Fn11873(m, 8541375, b+128)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
b:
	m.G0 = b + 4560
	return
J:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b + 288
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = b + 292
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = b + 284
	cY = Fn9560(m, a1, 8740645, b+240)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	if cY != -1 {
		goto K
	}
	goto b
a:
	return
L:
	Fn9538(m, 1)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto b
m:
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(dQ-32)))
	if bC == 0 {
		goto w
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+14)))
	if dR != 1 {
		goto w
	}
	bD = 0
	Fn11869(m, bD, 8915667, bD)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	goto b
M:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if a3&254 == 2 {
		an = base.B2i32(a3 != 3)
		goto N
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if a4 == 10 {
		goto U
	}
	a6 = D
	a7 = a4
V:
	switch a7&255 - 2 {
	case 0:
		goto W
	case 1:
		goto X
	case 2:
		goto Y
	case 3:
		goto Z
	case 4:
		goto aa
	case 5:
		goto ab
	case 6:
		goto ac
	case 7:
		goto ad
	case 8, 9, 13, 15:
		goto ae
	case 10:
		goto af
	case 11:
		goto ag
	case 12:
		goto ah
	case 14:
		goto ai
	case 16:
		goto aj
	case 17:
		goto ak
	default:
		a8 = 8710061
	}
al:
	d = a8
c:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = d
	Fn11871(m, 8680024, b+224)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	goto b
aj:
	a8 = 8704188
	goto al
X:
	d = 8779819
	goto c
W:
	d = 8799752
	goto c
ae:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	d = 8493834
	goto c
ai:
	d = 8894789
	goto c
ah:
	d = 8890053
	goto c
ab:
	d = 8414624
	goto c
ag:
	d = 8837936
	goto c
af:
	d = 8838188
	goto c
ad:
	d = 8868385
	goto c
aa:
	d = 8757634
	goto c
Z:
	d = 8493975
	goto c
Y:
	d = 8459706
	goto c
ac:
	c8 = *(*int32)(unsafe.Add(a, uint32(a6)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+16))
	da = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	d = da + 16
	goto c
U:
	a5 = *(*int32)(unsafe.Add(a, uint32(D)))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+16)))
	a6 = a5 + 8
	a7 = c7
	goto V
O:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	if a9 == 10 {
		goto am
	}
	bb = E
	bc = a9
an:
	switch bc&255 - 2 {
	case 0:
		goto ao
	case 1:
		goto ap
	case 2:
		goto aq
	case 3:
		goto ar
	case 4:
		goto as
	case 5:
		goto at
	case 6:
		goto au
	case 7:
		goto av
	case 8, 9, 13, 15:
		goto aw
	case 10:
		goto ax
	case 11:
		goto ay
	case 12:
		goto az
	case 14:
		goto aA
	case 16:
		goto aB
	case 17:
		goto aC
	default:
		bd = 8710061
	}
aD:
	e = bd
d:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = e
	Fn11871(m, 8678708, b+160)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto b
aB:
	bd = 8704188
	goto aD
ap:
	e = 8779819
	goto d
ao:
	e = 8799752
	goto d
aw:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	e = 8493834
	goto d
aA:
	e = 8894789
	goto d
az:
	e = 8890053
	goto d
at:
	e = 8414624
	goto d
ay:
	e = 8837936
	goto d
ax:
	e = 8838188
	goto d
av:
	e = 8868385
	goto d
as:
	e = 8757634
	goto d
ar:
	e = 8493975
	goto d
aq:
	e = 8459706
	goto d
au:
	df = *(*int32)(unsafe.Add(a, uint32(bb)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)+16))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	e = dh + 16
	goto d
am:
	ba = *(*int32)(unsafe.Add(a, uint32(E)))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+16)))
	bb = ba + 8
	bc = de
	goto an
P:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 2147483647
	Fn8924(m, 0, 2, 8958291, b+208)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	goto Q
R:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	if be == 10 {
		goto aE
	}
	bg = F
	bh = be
aF:
	switch bh&255 - 2 {
	case 0:
		goto aG
	case 1:
		goto aH
	case 2:
		goto aI
	case 3:
		goto aJ
	case 4:
		goto aK
	case 5:
		goto aL
	case 6:
		goto aM
	case 7:
		goto aN
	case 8, 9, 13, 15:
		goto aO
	case 10:
		goto aP
	case 11:
		goto aQ
	case 12:
		goto aR
	case 14:
		goto aS
	case 16:
		goto aT
	case 17:
		goto aU
	default:
		bi = 8710061
	}
aV:
	f = bi
e:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = f
	Fn11871(m, 8678500, b+176)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto b
aT:
	bi = 8704188
	goto aV
aH:
	f = 8779819
	goto e
aG:
	f = 8799752
	goto e
aO:
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	f = 8493834
	goto e
aS:
	f = 8894789
	goto e
aR:
	f = 8890053
	goto e
aL:
	f = 8414624
	goto e
aQ:
	f = 8837936
	goto e
aP:
	f = 8838188
	goto e
aN:
	f = 8868385
	goto e
aK:
	f = 8757634
	goto e
aJ:
	f = 8493975
	goto e
aI:
	f = 8459706
	goto e
aM:
	dn = *(*int32)(unsafe.Add(a, uint32(bg)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)+16))
	dp = *(*int32)(unsafe.Add(a, uint32(do)+4))
	f = dp + 16
	goto e
aE:
	bf = *(*int32)(unsafe.Add(a, uint32(F)))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+16)))
	bg = bf + 8
	bh = dm
	goto aF
v:
	v = Fn11250(m, p, 8738034, 8)
	a = m.M
	if v == 0 {
		aq = c
		goto x
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if dA != 6 {
		goto aW
	}
	bv = *(*int32)(unsafe.Add(a, uint32(v)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	if bw == 0 {
		goto aX
	}
	if uint32(bw) < 4096 {
		aq = bv
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 4095
	Fn11873(m, 8541423, b+96)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	goto b
S:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if bj == 10 {
		goto aY
	}
	bl = u
	bm = bj
aZ:
	switch bm&255 - 2 {
	case 0:
		goto a0
	case 1:
		goto a1
	case 2:
		goto a2
	case 3:
		goto a3
	case 4:
		goto a4
	case 5:
		goto a5
	case 6:
		goto a6
	case 7:
		goto a7
	case 8, 9, 13, 15:
		goto a8
	case 10:
		goto a9
	case 11:
		goto ba
	case 12:
		goto bb
	case 14:
		goto bc
	case 16:
		goto bd
	case 17:
		goto be
	default:
		bn = 8710061
	}
bf:
	g = bn
f:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = g
	Fn11871(m, 8680747, b+144)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	goto b
bd:
	bn = 8704188
	goto bf
a1:
	g = 8779819
	goto f
a0:
	g = 8799752
	goto f
a8:
	base.Wasm_trap_unreachable()
	for {
	}
be:
	g = 8493834
	goto f
bc:
	g = 8894789
	goto f
bb:
	g = 8890053
	goto f
a5:
	g = 8414624
	goto f
ba:
	g = 8837936
	goto f
a9:
	g = 8838188
	goto f
a7:
	g = 8868385
	goto f
a4:
	g = 8757634
	goto f
a3:
	g = 8493975
	goto f
a2:
	g = 8459706
	goto f
a6:
	du = *(*int32)(unsafe.Add(a, uint32(bl)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)+16))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+4))
	g = dw + 16
	goto f
aY:
	bk = *(*int32)(unsafe.Add(a, uint32(u)))
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+16)))
	bl = bk + 8
	bm = dt
	goto aZ
T:
	Fn11873(m, 8391980, 0)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto b
x:
	I = Fn11250(m, p, 8537363, 5)
	a = m.M
	if I == 0 {
		q = G
		s = aq
		w = ap
		Q = an
		R = al
		S = H
		goto m
	}
	dI = Fn11630(m, I, b+304)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+304)))
	if dK != 1 {
		q = G
		s = aq
		w = ap
		Q = an
		R = dI
		S = H
		goto m
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(I)+8)))
	if bx == 10 {
		goto bg
	}
	bz = I
	bA = bx
bh:
	switch bA&255 - 2 {
	case 0:
		goto bi
	case 1:
		goto bj
	case 2:
		goto bk
	case 3:
		goto bl
	case 4:
		goto bm
	case 5:
		goto bn
	case 6:
		goto bo
	case 7:
		goto bp
	case 8, 9, 13, 15:
		goto bq
	case 10:
		goto br
	case 11:
		goto bs
	case 12:
		goto bt
	case 14:
		goto bu
	case 16:
		goto bv
	case 17:
		goto bw
	default:
		bB = 8710061
	}
bx:
	i = bB
g:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	Fn11871(m, 8678550, b+80)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	goto b
aW:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if bq == 10 {
		goto by
	}
	bs = v
	bt = bq
bz:
	switch bt&255 - 2 {
	case 0:
		goto bA
	case 1:
		goto bB
	case 2:
		goto bC
	case 3:
		goto bD
	case 4:
		goto bE
	case 5:
		goto bF
	case 6:
		goto bG
	case 7:
		goto bH
	case 8, 9, 13, 15:
		goto bI
	case 10:
		goto bJ
	case 11:
		goto bK
	case 12:
		goto bL
	case 14:
		goto bM
	case 16:
		goto bN
	case 17:
		goto bO
	default:
		bu = 8710061
	}
bP:
	h = bu
h:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h
	Fn11871(m, 8680801, b+112)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	goto b
bN:
	bu = 8704188
	goto bP
bB:
	h = 8779819
	goto h
bA:
	h = 8799752
	goto h
bI:
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	h = 8493834
	goto h
bM:
	h = 8894789
	goto h
bL:
	h = 8890053
	goto h
bF:
	h = 8414624
	goto h
bK:
	h = 8837936
	goto h
bJ:
	h = 8838188
	goto h
bH:
	h = 8868385
	goto h
bE:
	h = 8757634
	goto h
bD:
	h = 8493975
	goto h
bC:
	h = 8459706
	goto h
bG:
	dC = *(*int32)(unsafe.Add(a, uint32(bs)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+16))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+4))
	h = dE + 16
	goto h
by:
	br = *(*int32)(unsafe.Add(a, uint32(v)))
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(br)+16)))
	bs = br + 8
	bt = dB
	goto bz
aX:
	Fn11873(m, 8392019, 0)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	goto b
bv:
	bB = 8704188
	goto bx
bj:
	i = 8779819
	goto g
bi:
	i = 8799752
	goto g
bq:
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	i = 8493834
	goto g
bu:
	i = 8894789
	goto g
bt:
	i = 8890053
	goto g
bn:
	i = 8414624
	goto g
bs:
	i = 8837936
	goto g
br:
	i = 8838188
	goto g
bp:
	i = 8868385
	goto g
bm:
	i = 8757634
	goto g
bl:
	i = 8493975
	goto g
bk:
	i = 8459706
	goto g
bo:
	dM = *(*int32)(unsafe.Add(a, uint32(bz)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+16))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+4))
	i = dO + 16
	goto g
bg:
	by = *(*int32)(unsafe.Add(a, uint32(I)))
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(by)+16)))
	bz = by + 8
	bA = dL
	goto bh
w:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if l2 == 1 {
		goto bQ
	}
	eu = *(*int32)(unsafe.Add(a, uint32(b)+296))
	b3 = -1
	ev = *(*int32)(unsafe.Add(a, _consts[53]))
	az = *(*int32)(unsafe.Add(a, uint32(b)+300))
	ew = Fn8907(m, az)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	if ew != 0 {
		k = b3
		goto j
	}
	t = Fn9273(m, az, b+4556, 0, 6228)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	if 0 < t {
		goto bR
	}
bS:
	k = t
j:
	if 0 < k {
		goto bT
	}
	if k == 0 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
y:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	if aJ != 0 {
		goto bV
	}
bW:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	if cr != 0 {
		goto bX
	}
bY:
	k = cm
	goto j
bQ:
	dT = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	if 4096 <= uint32(dT) {
		goto bZ
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if as&-1073746109 != 0 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = 0
	dW = Fn9039(m, ar+16, as&4284, b+4408)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	if dW != 0 {
		k = c
		goto j
	}
	dY = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if dY != 0 {
		goto b1
	}
b2:
	at = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	if at != 0 {
		goto b3
	}
b4:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	if bK != 0 {
		goto b5
	}
b6:
	k = c
	goto j
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4096
	Fn8924(m, 0, 2, 8518176, b+16)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	k = -1
	goto j
b0:
	bE = 0
	Fn8924(m, bE, 2, 8693467, bE)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	k = -1
	goto j
b7:
	d7 = *(*int32)(unsafe.Add(a, uint32(bF)))
	d8 = Fn8907(m, d7)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	if d8 != 0 {
		goto b8
	}
	ei = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	ej = Fn11256(m, ei)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ej
	el = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if el == 0 {
		cm = c
		goto y
	}
	bY = 0
	T = bY
	bZ = bY
b9:
	if base.B2i32(uint32(as) < 1073741824) == 0 {
		goto ca
	}
cb:
	er = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	es = *(*int32)(unsafe.Add(a, uint32(er+T)))
	Fn9592(m, l1, es)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
z:
	b1 = bZ + 1
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if uint32(b1) < uint32(b2) {
		T = T + 4
		bZ = b1
		goto b9
	}
	cm = b2
	goto y
b1:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	if bF != 0 {
		goto b7
	}
	goto b2
b3:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if bG != 0 {
		goto cc
	}
	bJ = at
cd:
	Fn27978(m, bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = 0
	goto b4
cc:
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	au = at + dZ<<2
	bH = bG
ce:
	d0 = *(*int32)(unsafe.Add(a, uint32(au)))
	Fn27978(m, d0)
	a = m.M
	bI = bH - 1
	if bI != 0 {
		au = au + 4
		bH = bI
		goto ce
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	bJ = d1
	goto cd
b5:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if d2 != 0 {
		goto cf
	}
	bO = bK
cg:
	Fn27978(m, bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = 0
	goto b6
cf:
	bL = 0
	av = bL
	bM = bL
ch:
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3+av)))
	Fn27978(m, d4)
	a = m.M
	bN = bM + 1
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if uint32(bN) < uint32(d5) {
		av = av + 4
		bM = bN
		goto ch
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	bO = d6
	goto cg
b8:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	if aw != 0 {
		goto ci
	}
cj:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	if bT != 0 {
		goto ck
	}
cl:
	k = -1
	goto j
ci:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if bP != 0 {
		goto cm
	}
	bS = aw
cn:
	Fn27978(m, bS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = 0
	goto cj
cm:
	ea = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	ax = aw + ea<<2
	bQ = bP
co:
	eb = *(*int32)(unsafe.Add(a, uint32(ax)))
	Fn27978(m, eb)
	a = m.M
	bR = bQ - 1
	if bR != 0 {
		ax = ax + 4
		bQ = bR
		goto co
	}
	ec = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	bS = ec
	goto cn
ck:
	ed = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if ed != 0 {
		goto cp
	}
	bX = bT
cq:
	Fn27978(m, bX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = 0
	goto cl
cp:
	bU = 0
	ay = bU
	bV = bU
cr:
	ee = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	ef = *(*int32)(unsafe.Add(a, uint32(ee+ay)))
	Fn27978(m, ef)
	a = m.M
	bW = bV + 1
	eg = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if uint32(bW) < uint32(eg) {
		ay = ay + 4
		bV = bW
		goto cr
	}
	eh = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	bX = eh
	goto cq
ca:
	b0 = b + 304
	base.MemoryFill(m, b0, int32(0), int32(144))
	em = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	en = *(*int32)(unsafe.Add(a, uint32(em+T)))
	eo = Fn12064(m, en, b0)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	if eo != 0 {
		goto z
	}
	eq = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if eq&61440 != 16384 {
		goto z
	}
	goto cb
bR:
	U = Fn643(m, ar, b+4552)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	if U == 0 {
		goto cs
	}
	eH = Fn11256(m, t)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = eH
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	n = 0
	Y = eJ
	Z = c
ct:
	base.MemoryFill(m, b+4408, int32(0), int32(144))
	r = *(*int32)(unsafe.Add(a, uint32(n+Y)))
	b8 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	switch b8 - 1 {
	case 0:
		goto cu
	case 1:
		goto cv
	default:
	}
o:
	b9 = b8 + (eu + 1)
	if 4096 <= uint32(b9) {
		goto cw
	}
	eS = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	aC = Fn644(m, eS, U)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	x = *(*int32)(unsafe.Add(a, uint32(aD+n)))
	if aC == 0 {
		goto cx
	}
	eW = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cf = 0
	eX = Fn624(m, U, x+16, eW, cf, cf, aC, ev)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	Fn645(m, aC)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	J = *(*int32)(unsafe.Add(a, uint32(aE+n)))
	if eX < 0 {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 47
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J + 16
	e2 = Fn9111(m, b+304, 4096, 8559674, b - -64)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	e4 = Fn12064(m, b+304, b+4408)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	if e4 != 0 {
		goto cz
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	if e9&61440 == 16384 {
		goto cA
	}
	Fn9592(m, l1, b+304)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	af = *(*int32)(unsafe.Add(a, uint32(aH+n)))
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(af)+4)))
	if fd&64 != 0 {
		j = aH
		goto i
	}
	fe = *(*int32)(unsafe.Add(a, uint32(af)))
	cj = fe - 1
	*(*int32)(unsafe.Add(a, uint32(af))) = cj
	if cj != 0 {
		j = aH
		goto i
	}
	y = af
k:
	Fn9438(m, y)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	fi = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	j = fi
i:
	cl = Z + 1
	if t != cl {
		n = n + 4
		Y = j
		Z = cl
		goto ct
	}
	aI = j
A:
	Fn9438(m, aI)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
cB:
	if U == 0 {
		k = b3
		goto j
	}
	goto bS
cs:
	eA = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	aA = 0
	V = eA
	b4 = t
cC:
	W = *(*int32)(unsafe.Add(a, uint32(aA+V)))
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(W)+4)))
	if eB&64 != 0 {
		X = V
		goto B
	}
	eC = *(*int32)(unsafe.Add(a, uint32(W)))
	b5 = eC - 1
	*(*int32)(unsafe.Add(a, uint32(W))) = b5
	if b5 != 0 {
		X = V
		goto B
	}
	Fn9438(m, W)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	eE = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	X = eE
B:
	b6 = b4 - 1
	if b6 != 0 {
		aA = aA + 4
		V = X
		b4 = b6
		goto cC
	}
	Fn9438(m, X)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	b7 = 0
	Fn8924(m, b7, 2, 8666655, b7)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	goto cB
C:
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if ff&64 != 0 {
		j = Y
		goto i
	}
	fg = *(*int32)(unsafe.Add(a, uint32(r)))
	ck = fg - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = ck
	if ck != 0 {
		j = Y
		goto i
	}
	y = r
	goto k
cu:
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if eM == 46 {
		goto C
	}
	goto o
cv:
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if eK != 46 {
		goto o
	}
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(r)+17)))
	if eL != 46 {
		goto o
	}
	goto C
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 4095
	Fn8924(m, 0, 2, 9235287, b+32)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	if uint32(t) <= uint32(Z) {
		aI = ca
		goto A
	}
	aB = n
	cb = t - Z
	aa = ca
cD:
	ab = *(*int32)(unsafe.Add(a, uint32(aB+aa)))
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+4)))
	if eO&64 != 0 {
		ac = aa
		goto D
	}
	eP = *(*int32)(unsafe.Add(a, uint32(ab)))
	cc = eP - 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cc
	if cc != 0 {
		ac = aa
		goto D
	}
	Fn9438(m, ab)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	eR = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	ac = eR
D:
	cd = cb - 1
	if cd != 0 {
		aB = aB + 4
		cb = cd
		aa = ac
		goto cD
	}
	aI = ac
	goto A
cx:
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if eU&64 != 0 {
		j = aD
		goto i
	}
	eV = *(*int32)(unsafe.Add(a, uint32(x)))
	ce = eV - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = ce
	if ce == 0 {
		y = x
		goto k
	}
	j = aD
	goto i
cy:
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(J)+4)))
	if e0&64 != 0 {
		j = aE
		goto i
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(J)))
	cg = e1 - 1
	*(*int32)(unsafe.Add(a, uint32(J))) = cg
	if cg == 0 {
		y = J
		goto k
	}
	j = aE
	goto i
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 304
	Fn8924(m, 0, 2, 9138408, b+48)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	ad = *(*int32)(unsafe.Add(a, uint32(aF+n)))
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+4)))
	if e7&64 != 0 {
		j = aF
		goto i
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(ad)))
	ch = e8 - 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ch
	if ch == 0 {
		y = ad
		goto k
	}
	j = aF
	goto i
cA:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	ae = *(*int32)(unsafe.Add(a, uint32(aG+n)))
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+4)))
	if fa&64 != 0 {
		j = aG
		goto i
	}
	fb = *(*int32)(unsafe.Add(a, uint32(ae)))
	ci = fb - 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ci
	if ci == 0 {
		y = ae
		goto k
	}
	j = aG
	goto i
bV:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if cn != 0 {
		goto cE
	}
	cq = aJ
cF:
	Fn27978(m, cq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = 0
	goto bW
cE:
	fk = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	aK = aJ + fk<<2
	co = cn
cG:
	fl = *(*int32)(unsafe.Add(a, uint32(aK)))
	Fn27978(m, fl)
	a = m.M
	cp = co - 1
	if cp != 0 {
		aK = aK + 4
		co = cp
		goto cG
	}
	fm = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	cq = fm
	goto cF
bX:
	fn = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if fn != 0 {
		goto cH
	}
	cv = cr
cI:
	Fn27978(m, cv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = 0
	goto bY
cH:
	cs = 0
	aL = cs
	ct = cs
cJ:
	fo = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	fp = *(*int32)(unsafe.Add(a, uint32(fo+aL)))
	Fn27978(m, fp)
	a = m.M
	cu = ct + 1
	fq = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if uint32(cu) < uint32(fq) {
		aL = aL + 4
		ct = cu
		goto cJ
	}
	fr = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	cv = fr
	goto cI
bT:
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cx = cw - 32
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	if cy != 0 {
		goto cK
	}
	o = 0
cL:
	aM = 16
	z = 0
cM:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	cz = 0
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(K)+8)))
	if ft&4 != 0 {
		goto cN
	}
	cB = *(*int32)(unsafe.Add(a, uint32(K)+16))
	fx = *(*int32)(unsafe.Add(a, uint32(K)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(cB+(fx|z)<<2)))
	if cC == -1 {
		aN = cz
		goto p
	}
	cD = cC
cO:
	ag = cD + cB
	fy = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	if fy != z {
		goto E
	}
	fz = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	if fz != 0 {
		goto E
	}
	L = ag
F:
	if L == 0 {
		goto q
	}
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if Q == 0 {
		goto cP
	}
	ah = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if w == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if uint32(ah) <= uint32(A) {
		goto r
	}
	cG = N + 16
	aP = 0
	if A == aP {
		aT = aP
		goto G
	}
	aQ = cG
	aR = w + aM
	cH = A
cQ:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if cI == cJ {
		goto cR
	}
	aT = cI - cJ
G:
	if aT != 0 {
		goto r
	}
	aU = A + cG
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if fD == 47 {
		goto cS
	}
	aV = ah - A
	aW = aU
H:
	l = 0
	ai = aV
	aX = aW
cT:
	if s == 0 {
		goto cU
	}
	cL = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aj = cL + ai
	if 4097 <= uint32(aj) {
		goto cV
	}
	cN = Fn11778(m, s+aM, cL, aX, ai)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	B = cN
	cO = cN + 16
cW:
	fM = *(*int32)(unsafe.Add(a, uint32(L)))
	cV = 0
	fN = Fn8503(m, cx, fM+16, cO, cV, cV, -1, R)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	if l == 0 {
		goto s
	}
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if fP&64 != 0 {
		goto s
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(l)))
	cP = fQ - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = cP
	if cP != 0 {
		goto s
	}
	Fn9438(m, l)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
s:
	if B == 0 {
		goto t
	}
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if fS&64 != 0 {
		goto t
	}
	fT = *(*int32)(unsafe.Add(a, uint32(B)))
	cQ = fT - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = cQ
	if cQ != 0 {
		goto t
	}
	Fn9438(m, B)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
t:
	if fN == -1 {
		goto cX
	}
	if q < 0 {
		goto q
	}
	cW = *(*int64)(unsafe.Add(a, uint32(cw-aM)))
	f2 = *(*int64)(unsafe.Add(a, uint32(o)+48))
	if uint64(f2) <= uint64(cW) {
		goto cY
	}
	cR = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if cR&2 != 0 {
		goto cZ
	}
	if cR&8 != 0 {
		goto c0
	}
	if q != 0 {
		goto c1
	}
	cS = 1
c2:
	if cS == 0 {
		goto c3
	}
	fX = *(*int32)(unsafe.Add(a, uint32(o)+64))
	aY = fX + base.I32_wrap_i64(cW)<<4
	cT = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	if cT != 0 {
		O = cT
		goto I
	}
	fY = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = Fn27535(m, fY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = aZ
	if aZ != 0 {
		O = aZ
		goto I
	}
	Fn27552(m, o+8, 14, 0)
	a = m.M
	C = -1
l:
	if C == 0 {
		goto q
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11314(m, f0)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
cK:
	fs = *(*int32)(unsafe.Add(a, uint32(cy)))
	o = fs
	goto cL
q:
	cU = z + 1
	if k != cU {
		z = cU
		goto cM
	}
	goto b
p:
	L = aN
	goto F
cN:
	fu = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if uint32(z) < uint32(fu) {
		goto c4
	}
c5:
	L = 0
	goto F
c4:
	fv = *(*int32)(unsafe.Add(a, uint32(K)+16))
	cA = fv + z<<4
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(cA)+8)))
	if fw != 0 {
		aN = cA
		goto p
	}
	goto c5
c6:
	aN = cz
	goto p
E:
	cE = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	if cE != -1 {
		cD = cE
		goto cO
	}
	goto c6
cP:
	fA = *(*int32)(unsafe.Add(a, uint32(N)+12))
	cF = 0
	aO = Fn7854(m, N+16, fA, cF, cF)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	fC = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	l = aO
	ai = fC
	aX = aO + 16
	goto cT
r:
	aV = ah
	aW = N + 16
	goto H
cR:
	aS = 1
	cK = cH - aS
	if cK != 0 {
		aQ = aQ + aS
		aR = aR + aS
		cH = cK
		goto cQ
	}
	aT = aP
	goto G
cS:
	aV = ah + (A ^ -1)
	aW = aU + 1
	goto H
cU:
	B = 0
	cO = aX
	goto cW
cV:
	if l == 0 {
		ak = aj
		goto u
	}
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if fE&64 != 0 {
		ak = aj
		goto u
	}
	fF = *(*int32)(unsafe.Add(a, uint32(l)))
	cM = fF - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = cM
	if cM != 0 {
		ak = aj
		goto u
	}
	Fn9438(m, l)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	fH = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ak = fH + ai
u:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(b))) = 4095
	Fn8924(m, 0, 2, 9235333, b)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11314(m, fJ)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
cX:
	fV = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11314(m, fV)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
cY:
	Fn27552(m, o+8, 18, 0)
	a = m.M
	C = -1
	goto l
cZ:
	Fn27552(m, o+8, 25, 0)
	a = m.M
	C = -1
	goto l
c0:
	Fn27552(m, o+8, 34, 0)
	a = m.M
	C = -1
	goto l
c1:
	cS = base.B2i32(q&65535 == 8) | base.B2i32(4294967293 < uint32(q))
	goto c2
c3:
	Fn27552(m, o+8, 16, 0)
	a = m.M
	C = -1
	goto l
I:
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(O)+80)) = S & 65535
	fZ = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = fZ | 1
	C = 0
	goto l
bU:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23159960
	goto b
}
func Fn9884(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var K, cB, b, p, w, cC, cD, cE, aa, a7, cF, cG, a8, c, a9, cH int32
	var ab, L, d, ac, ad, ae, cI, af, ba, cJ, bb, ag, g, bc, ah, ai int32
	var aj, N, x, q, r, cK, O, P, ak, bd, be, bf, al, Q, bg, am int32
	var bh, h, bi, cL, bj, bk, bl, an, ao, bm, cM, bn, cN, bo, ap, bp int32
	var aq, bq, R, br, cO, cP, cQ, cR, cS, cT, cU, cV, cW, ar, as, cX int32
	var cY, cZ, at, c0, bs, bt, bu, au, i, bv, c1, bw, av, aw, bx, c2 int32
	var by, c3, bz, ax, bA, ay, bB, az, bC, c4, c5, S, y, bD, bE, bF int32
	var z, bG, aA, bH, bI, bJ, bK, aB, bL, c6, A, j, k, bM, c7, bN int32
	var aC, aD, B, bO, aE, bP, bQ, aF, s, c8, bR, c9, aG, bS, bT, bU int32
	var l, aH, da, db, dc, dd, de, bV, aI, C, bW, aJ, bX, bY, aK, t int32
	var df, bZ, e, aL, b0, dg, dh, b1, u, b2, b3, b4, b5, n, b6, b7 int32
	var b8, aM, aN, b9, di, ca, dj, cb, aO, cc, aP, dk, dl, f, cd, ce int32
	var dm, cf, cg, ch, aQ, aR, ci, dn, cj, do, ck, aS, cl, aT, cm, dp int32
	var cn, dq, D, co, aU, cp, cq, aV, o, dr, E, cr, aW, ds, T, U int32
	var V, W, X, F, G, Y, aX, aY, aZ, Z, a0, a1, a2, H, I, a3 int32
	var cs, ct, dt, a4, J, a5, du, dv, dw, dx, dy, dz, dA, dB, cu, dC int32
	var dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP int32
	var cv, v, dQ, dR, dS, dT, a6, cw, dU, dV, cx, dW, dX, cy, dY, dZ int64
	var cz, cA int64
	_ = cK
	K = 0
	cB = m.G0
	b = cB - 192
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	w = p & 256
	if w != 0 {
		goto v
	}
w:
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	switch cD - 144 {
	case 0:
		goto x
	case 1:
		goto y
	default:
	}
	Fn9901(m, b+184, l1)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cy
	T = l0
	U = l1
	V = l2
	W = l3
	X = b
	F = base.I32_wrap_i64(int64(uint64(cy) >> 32))
	G = w
	Y = p
d:
	aX = F & 262143
	if G == 0 {
		aY = T
		aZ = U
		Z = V
		a0 = W
		a1 = X
		a2 = aX
		H = F
		I = G
		a3 = Y
		goto e
	}
	if aX == 1022 {
		goto z
	}
	aY = T
	aZ = U
	Z = V
	a0 = W
	a1 = X
	a2 = aX
	H = F
	I = G
	a3 = Y
e:
	cs = H & 2
	if cs != 0 {
		goto A
	}
	ct = 0
B:
	if ct != 0 {
		goto C
	}
	if I != 0 {
		goto c
	}
	if Z == 0 {
		goto c
	}
	if cs != 0 {
		goto c
	}
	dt = 1
	*(*uint8)(unsafe.Add(a, uint32(a0))) = uint8(dt)
c:
	if Z|I != 0 {
		goto D
	}
	J = a2
	a5 = H
E:
	if J&16384 != 0 {
		goto F
	}
	if uint32(J) < 131072 {
		goto f
	}
	if J != 131072 {
		goto g
	}
	if a5&29360128 != 0 {
		goto g
	}
f:
	*(*uint16)(unsafe.Add(a, uint32(aZ)+2)) = uint16(a3)
	m.G0 = a1 + 192
	return
v:
	cC = p & 65279
	*(*uint16)(unsafe.Add(a, uint32(l1)+2)) = uint16(cC)
	goto w
g:
	Fn11865(m, 64, 8812598, 0)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn11865(m, 64, 8838024, 0)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn11865(m, 64, 8709722, 0)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = u
	Fn11865(m, 64, 8811153, b+144)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cA
	dJ = Fn9847(m, b+136, 0)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dJ
	Fn11865(m, 64, 8811153, b+128)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cz
	dG = Fn9847(m, b+168, 0)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dG
	Fn11865(m, 64, 8811153, b+160)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn11865(m, 64, 8941203, 0)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bD
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cu
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dZ
	dC = Fn9847(m, b+120, cu)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dC
	Fn11865(m, 64, 8470906, b+112)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn11865(m, 64, 8812685, 0)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = at
	dY = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dY
	dw = Fn9847(m, b+40, 0)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = v
	dy = Fn9847(m, b+32, 0)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dy
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dw
	Fn11865(m, 64, 9034809, b+16)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ar
	Fn11865(m, 64, 9034871, b+48)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	de = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bV = de << 3
	aI = bV + 8
	C = *(*int32)(unsafe.Add(a, _consts[60]))
	bW = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(aI) <= uint32(bW-aJ) {
		goto M
	}
	bX = bV + 24
	bY = bW - C
	if uint32(bY) < uint32(bX) {
		goto N
	}
	aK = bY
O:
	t = Fn9485(m, aK)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = C
	*(*int32)(unsafe.Add(a, _consts[60])) = t
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = aK + t
	bZ = t + 16
	*(*int32)(unsafe.Add(a, uint32(t))) = bZ + aI
	e = bZ
P:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	aL = l1 + 12
	b0 = K
Q:
	dg = *(*int32)(unsafe.Add(a, uint32(aL)))
	Fn9901(m, b+176, dg)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if b1&2097152 != 0 {
		goto H
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if u != 0 {
		goto R
	}
	b2 = b1 & 31457279
S:
	if b2 != 0 {
		goto G
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	b4 = *(*int32)(unsafe.Add(a, _consts[30]))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+260))
	n = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	if b3 == n {
		goto T
	}
	f = b3
	cd = b4
U:
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+264))
	dm = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	if dm == f {
		goto V
	}
W:
	cm = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = cm + 1
	dW = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(e+4+cm<<3))) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dX
	Fn9902(m, e, b+152)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	cn = b0 + 1
	dq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(cn) < uint32(dq) {
		aL = aL + 4
		b0 = cn
		goto Q
	}
	if l2 == 0 {
		goto X
	}
	D = *(*int32)(unsafe.Add(a, _consts[60]))
	co = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 16 <= uint32(co-aU) {
		goto Y
	}
	cp = 32
	cq = co - D
	if uint32(cq) <= uint32(cp) {
		goto Z
	}
	aV = cq
aa:
	o = Fn9485(m, aV)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = D
	*(*int32)(unsafe.Add(a, _consts[60])) = o
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = o + aV
	*(*int32)(unsafe.Add(a, uint32(o))) = o + 32
	E = o + 16
ab:
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 5767168
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(E))) = 1
	cr = E
	aW = 5505024
ac:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(l0))) = cr
	aY = l0
	aZ = l1
	Z = l2
	a0 = l3
	a1 = b
	a2 = 0
	H = aW
	I = w
	a3 = p
	goto e
x:
	cE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = cE << 3
	a7 = aa | 4
	if 32768 <= uint32(aa) {
		goto ad
	}
	a8 = b - (a7+15)&-16
	m.G0 = a8
	c = a8
ae:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	cH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cH == a9 {
		goto af
	}
	ab = c + 4
	L = 0
	d = K
	ac = 1
	ad = K
ag:
	ae = *(*int32)(unsafe.Add(a, uint32(l1+12+ad<<2)))
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	if cI == 145 {
		goto ah
	}
	Fn9901(m, b+184, ae)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a6
	S = base.I32_wrap_i64(int64(uint64(a6) >> 32))
	y = S & 262143
	if y == 1022 {
		goto J
	}
	bD = y & d
	if bD != 0 {
		goto I
	}
	if y == 4 {
		goto ai
	}
	bE = 0
aj:
	if bE != 0 {
		goto i
	}
	if y == 8 {
		goto ak
	}
	bF = 0
al:
	if bF != 0 {
		goto i
	}
	z = y | d
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = S & -262144
	bG = S & 29360128
	if bG == 0 {
		goto am
	}
	aA = 0
	bH = (base.B2i32(bG == aA) | int32(uint32(S&2097152)>>21)) & ac
	if (base.B2i32(d&29360128 != aA)|L)&1 == aA {
		goto an
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if bJ != 0 {
		goto ao
	}
	cw = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = cw
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	bK = z&-29360129 | 4194304
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bK
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.I32_wrap_i64(int64(uint64(cw)>>32)) & -262144
	aB = 1
	bL = bK
ap:
	*(*int32)(unsafe.Add(a, uint32(c))) = aB + 1
	dU = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(ab+aB<<3))) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dV
	Fn9902(m, c, b+104)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	A = L
	j = bL
	k = bH
b:
	bM = ad + 1
	c7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(bM) < uint32(c7) {
		L = A
		d = j
		ac = k
		ad = bM
		goto ag
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	if bN == 0 {
		l = j
		aH = k
		goto j
	}
	aC = bN << 3
	aD = aC + 8
	B = *(*int32)(unsafe.Add(a, _consts[60]))
	bO = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(aD) <= uint32(bO-aE) {
		goto aq
	}
	bP = aC + 24
	bQ = bO - B
	if uint32(bQ) < uint32(bP) {
		goto ar
	}
	aF = bQ
as:
	s = Fn9485(m, aF)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = B
	*(*int32)(unsafe.Add(a, _consts[60])) = s
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = aF + s
	bR = s + 16
	*(*int32)(unsafe.Add(a, uint32(s))) = bR + aD
	c9 = *(*int32)(unsafe.Add(a, uint32(c)))
	aG = bR
	bS = c9 << 3
at:
	bT = bS | 4
	if bT != 0 {
		goto au
	}
av:
	bU = j&-30670849 | 5505024
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bU
	*(*int32)(unsafe.Add(a, uint32(l0))) = aG
	l = bU
	aH = k
j:
	if 32768 <= uint32(aa) {
		goto aw
	}
ax:
	if l&256 == 0 {
		T = l0
		U = l1
		V = l2
		W = l3
		X = b
		F = l
		G = w
		Y = p
		goto d
	}
	if l&32768 == 0 {
		goto ay
	}
az:
	cx = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cx
	db = Fn9847(m, b+8, 0)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = db
	Fn11865(m, 64, 8470839, b)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	cF = Fn9485(m, a7)
	a = m.M
	cG = m.ExcPending
	if cG == 0 {
		c = cF
		goto ae
	}
a:
	return
af:
	l = K
	aH = 1
	goto j
ah:
	if d&29360128 == 0 {
		goto k
	}
	if d&4194304 != 0 {
		goto k
	}
	cv = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = cv
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.I32_wrap_i64(int64(uint64(cv)>>32)) & -262144
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	af = d&-29360129 | 4194304
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = af
	ba = 0
	Fn9884(m, b+184, ae, ba, b+176)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+184))
	bb = 1
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ag + bb
	*(*int64)(unsafe.Add(a, uint32(ab+ag<<3))) = v
	if ag == 0 {
		A = bb
		j = af
		k = ba
		goto b
	}
	g = base.I32_wrap_i64(v)
	bc = g + 4
	ah = base.I32_wrap_i64(int64(uint64(v) >> 32))
	ai = 0
aA:
	aj = ab + ai<<3
	N = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if N&524288 != 0 {
		goto aB
	}
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = v
	at = *(*int32)(unsafe.Add(a, uint32(aj)))
	if ah&4194304 != 0 {
		goto aC
	}
	bs = b + 176
	bt = b + 184
aD:
	bu = at + 16
	au = bs
aE:
	i = *(*int32)(unsafe.Add(a, uint32(at)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(au)))
	c1 = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	if i == c1 {
		goto aF
	}
aG:
	bB = au + 8
	if uint32(bB) < uint32(bt) {
		au = bB
		goto aE
	}
aH:
	az = 1
	bC = ai + az
	c4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(bC) < uint32(c4-az) {
		ai = bC
		goto aA
	}
	A = az
	j = af
	k = 0
	goto b
aB:
	x = *(*int32)(unsafe.Add(a, uint32(aj)))
	q = *(*int32)(unsafe.Add(a, uint32(x)))
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	cK = base.B2i32(uint32(q) < uint32(r))
	if uint32(q) < uint32(r) {
		goto aI
	}
	O = g
aJ:
	if uint32(q) < uint32(r) {
		goto aK
	}
	P = x
aL:
	if uint32(q) < uint32(r) {
		goto aM
	}
	ak = r
aN:
	if ak != 0 {
		goto aO
	}
aP:
	if uint32(q) < uint32(r) {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = g
	dS = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dS
	cT = Fn9847(m, b+96, 0)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = x
	dT = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dT
	cV = Fn9847(m, b+88, 0)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	ar = cT
	as = cV
aR:
	cX = *(*int32)(unsafe.Add(a, uint32(O)))
	cY = *(*int32)(unsafe.Add(a, uint32(P)))
	if cX == cY {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	Fn11865(m, 64, 9034809, b - -64)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	O = x
	goto aJ
aK:
	P = g
	goto aL
aM:
	ak = q
	goto aN
aO:
	bd = 4
	be = O + bd
	bf = P + bd
	al = be
	Q = 0
aS:
	bg = *(*int32)(unsafe.Add(a, uint32(P)))
	if bg == 0 {
		R = Q
		goto l
	}
	am = bf
aT:
	bh = *(*int32)(unsafe.Add(a, uint32(al)))
	h = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(am)))
	cL = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	if h != cL {
		goto m
	}
	bj = 16
	bk = bi + bj
	bl = bh + bj
	if bk == bl {
		goto aU
	}
	if h == 0 {
		goto n
	}
	an = bk
	ao = bl
	bm = h
aV:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(cM)+uint32(_consts[61]))))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(cN)+uint32(_consts[61]))))
	if bn == bo {
		goto aW
	}
	aq = bn - bo
o:
	if aq != 0 {
		goto m
	}
	R = Q + 1
l:
	br = al + 8
	if uint32(br) < uint32(be+ak<<3) {
		al = br
		Q = R
		goto aS
	}
	cO = *(*int32)(unsafe.Add(a, uint32(O)))
	if R != cO {
		goto aH
	}
	goto aP
aX:
	R = Q
	goto l
m:
	bq = am + 8
	if uint32(bq) < uint32(bf+bg<<3) {
		am = bq
		goto aT
	}
	goto aX
aU:
	aq = 0
	goto o
n:
	aq = base.B2i32(uint32(h) < uint32(h)) - base.B2i32(uint32(h) < uint32(h))
	goto o
aW:
	ap = 1
	bp = bm - ap
	if bp != 0 {
		an = an + ap
		ao = ao + ap
		bm = bp
		goto aV
	}
	goto n
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = x
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dQ
	cP = Fn9847(m, b+80, 0)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = g
	dR = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dR
	cR = Fn9847(m, b+72, 0)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	ar = cP
	as = cR
	goto aR
aC:
	c0 = *(*int32)(unsafe.Add(a, uint32(g)))
	bs = bc
	bt = bc + c0<<3
	goto aD
aF:
	bw = bv + 16
	if bw == bu {
		goto aY
	}
	if i == 0 {
		goto p
	}
	av = bw
	aw = bu
	bx = i
aZ:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(c2)+uint32(_consts[61]))))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(c3)+uint32(_consts[61]))))
	if by == bz {
		goto a0
	}
	ay = by - bz
q:
	if ay == 0 {
		goto K
	}
	goto aG
aY:
	ay = 0
	goto q
p:
	ay = base.B2i32(uint32(i) < uint32(i)) - base.B2i32(uint32(i) < uint32(i))
	goto q
a0:
	ax = 1
	bA = bx - ax
	if bA != 0 {
		av = av + ax
		aw = aw + ax
		bx = bA
		goto aZ
	}
	goto p
ai:
	bE = d & 8
	goto aj
ak:
	bF = d & 4
	goto al
am:
	A = L
	j = z
	k = ac
	goto b
an:
	*(*uint32)(unsafe.Add(a, uint32(l0))) = uint32(a6)
	bI = z | 16777216
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bI
	A = 0
	j = bI
	k = bH
	goto b
ao:
	aB = bJ
	bL = z
	goto ap
aq:
	*(*int32)(unsafe.Add(a, uint32(B))) = aE + aD
	aG = aE
	bS = aC
	goto at
ar:
	aF = bP
	goto as
au:
	base.MemoryCopy(m, aG, c, bT)
	goto av
aw:
	Fn9438(m, c)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	goto ax
ay:
	if (aH|base.B2i32(l&29360128 == 0))&1 != 0 {
		T = l0
		U = l1
		V = l2
		W = l3
		X = b
		F = l
		G = w
		Y = p
		goto d
	}
	goto az
M:
	*(*int32)(unsafe.Add(a, uint32(C))) = aI + aJ
	e = aJ
	goto P
N:
	aK = bX
	goto O
R:
	b2 = 0
	goto S
T:
	b6 = 16
	b7 = u + b6
	b8 = b5 + b6
	if b7 == b8 {
		goto a1
	}
	if n == 0 {
		goto r
	}
	aM = b7
	aN = b8
	b9 = n
a2:
	di = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(di)+uint32(_consts[61]))))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(dj)+uint32(_consts[61]))))
	if ca == cb {
		goto a3
	}
	aP = ca - cb
s:
	if aP == 0 {
		goto h
	}
	dk = *(*int32)(unsafe.Add(a, _consts[30]))
	dl = *(*int32)(unsafe.Add(a, uint32(u)+12))
	f = dl
	cd = dk
	goto U
a1:
	aP = 0
	goto s
r:
	aP = base.B2i32(uint32(n) < uint32(n)) - base.B2i32(uint32(n) < uint32(n))
	goto s
a3:
	aO = 1
	cc = b9 - aO
	if cc != 0 {
		aM = aM + aO
		aN = aN + aO
		b9 = cc
		goto a2
	}
	goto r
V:
	cf = 16
	cg = u + cf
	ch = ce + cf
	if cg == ch {
		goto a4
	}
	if f == 0 {
		goto t
	}
	aQ = cg
	aR = ch
	ci = f
a5:
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(dn)+uint32(_consts[61]))))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(do)+uint32(_consts[61]))))
	if cj == ck {
		goto a6
	}
	aT = cj - ck
u:
	if aT == 0 {
		goto h
	}
	goto W
a4:
	aT = 0
	goto u
t:
	aT = base.B2i32(uint32(f) < uint32(f)) - base.B2i32(uint32(f) < uint32(f))
	goto u
a6:
	aS = 1
	cl = ci - aS
	if cl != 0 {
		aQ = aQ + aS
		aR = aR + aS
		ci = cl
		goto a5
	}
	goto t
X:
	cr = e
	aW = 5767168
	goto ac
Y:
	*(*int32)(unsafe.Add(a, uint32(D))) = aU + 16
	E = aU
	goto ab
Z:
	aV = cp
	goto aa
A:
	ct = I
	goto B
D:
	a4 = H | 2
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = a4
	J = a4 & 262143
	a5 = a4
	goto E
F:
	if base.B2i32(a5&29360128 == 0)&base.B2i32(J == 16384) != 0 {
		goto f
	}
	Fn11865(m, 64, 8812642, 0)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9995(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, ej, b, bN, bO, x, ek, d, bP, h, y, el, em, bQ, bR, bS int32
	var bT, en, c, ae, eo, af, ep, ag, eq, er, es, ah, bU, et, ai, bV int32
	var z, aj, bW, bX, eu, ak, ev, ew, A, bY, al, bZ, b0, ex, am, an int32
	var b1, B, ey, ez, eA, b2, eB, b3, b4, b5, C, eC, eD, eE, eF, b6 int32
	var eG, eH, eI, j, ao, b7, eJ, b8, ap, b9, D, E, eK, ca, eL, eM int32
	var cb, aq, cc, ar, k, eN, eO, as, cd, at, eP, au, eQ, eR, ce, eS int32
	var av, cf, cg, ch, ci, eT, l, aw, cj, eU, ck, ax, cl, F, G, eV int32
	var cm, eW, eX, cn, ay, co, az, n, eY, eZ, e0, o, cp, H, aA, cq int32
	var aB, e1, aC, e2, e3, cr, e4, aD, cs, ct, cu, cv, I, e5, e6, e7 int32
	var e8, cw, e9, aE, cx, J, aF, cy, cz, fa, aG, fb, fc, K, cA, aH int32
	var cB, cC, fd, aI, aJ, cD, p, fe, ff, fg, cE, fh, cF, cG, cH, aK int32
	var fi, fj, fk, cI, fl, cJ, cK, cL, fm, fn, fo, aL, cM, aM, fp, aN int32
	var fq, fr, cN, fs, aO, cO, cP, aP, aQ, aR, ft, e, cQ, fu, fv, aS int32
	var aT, fw, cR, aU, cS, L, N, fx, cT, fy, fz, cU, aV, cV, aW, q int32
	var fA, fB, aX, cW, aY, fC, aZ, fD, fE, cX, fF, a0, cY, cZ, c0, fG int32
	var fH, c1, O, a1, c2, a2, fI, a3, fJ, fK, c3, fL, c4, c5, c6, fM int32
	var c7, c8, fN, f, c9, fO, fP, a4, a5, fQ, da, a6, db, P, Q, fR int32
	var dc, fS, fT, dd, a7, de, a8, r, fU, fV, fW, fX, a9, df, ba, fY int32
	var bb, fZ, f0, dg, f1, bc, dh, di, dj, f2, dk, R, bd, dl, be, f3 int32
	var bf, f4, f5, dm, f6, dn, do, dp, dq, f7, dr, ds, f8, g, dt, f9 int32
	var ga, bg, bh, gb, du, bi, dv, S, T, gc, dw, gd, ge, dx, bj, dy int32
	var bk, s, gf, gg, gh, gi, bl, dz, bm, gj, bn, gk, gl, dA, gm, bo int32
	var U, dB, dC, gn, dD, V, bp, dE, bq, gp, br, gq, gr, dF, gs, bs int32
	var dG, dH, dI, dJ, bt, gt, bu, bv, bw, gu, bx, gv, gw, gx, by, dK int32
	var gy, gz, gA, t, bz, dL, gB, dM, bA, dN, W, X, gC, dO, gD, gE int32
	var dP, bB, dQ, bC, Y, gF, bD, dR, bE, gG, bF, gH, gI, dS, gJ, dT int32
	var dU, dV, gK, gL, Z, dW, aa, i, gM, bG, gN, bH, gO, gP, gQ, dX int32
	var u, gR, dY, dZ, d0, bI, ab, d1, d2, gS, bJ, gT, gU, d3, ac, bK int32
	var d4, d5, gV, bL, bM, v, gW, gX, gY, d6, gZ, d7, d8, d9, ad, g0 int32
	var g1, g2, ea, g3, eb, ec, ed, g4, g5, ee, g6, ef, eg, g7, eh, g8 int32
	var ei int32
	var g9, ha, hb, hc, hd, he, hf, hg int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = eq, ez, eD, eQ, e2, e6, ff, fj, fq, fu, fD, fJ, fO, fZ, f4, f9
	_, _, _, _, _, _, _ = gk, gq, gv, gH, gO, gX, g1
	w = 0
	ej = m.G0
	b = ej - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if bN == w {
		goto x
	}
	bO = b + 78
	x = b + 79
	ek = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = w
	bP = bN
	h = ek
	y = w
y:
	el = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if el&4 != 0 {
		goto z
	}
	em = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bQ = em
	bR = y
	bS = h + 24
A:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if bT != 7 {
		goto B
	}
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ae != 0 {
		goto C
	}
	ag = 1
D:
	eq = Fn11736(m, b+40, ag, 0)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	es = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ah = ag
	bU = es
E:
	et = 35
	*(*uint8)(unsafe.Add(a, uint32(ah+bU+15))) = uint8(et)
	ai = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = ah
	if d < 0 {
		goto F
	}
	ew = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+79)) = uint8(ew)
	A = d
	bY = x
G:
	al = bY - 1
	bZ = 10
	b0 = base.I32_div_u_s(A, bZ)
	ex = A - b0*bZ | 48
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(ex)
	if 9 < uint32(A) {
		A = b0
		bY = al
		goto G
	}
	am = al
H:
	an = x - am
	b1 = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	B = an + b1
	ey = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(ey) <= uint32(B) {
		goto I
	}
	b3 = b1
	b4 = ai
J:
	if an != 0 {
		goto K
	}
L:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b5)+12)) = B
	C = B + 1
	eC = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(eC) <= uint32(C) {
		goto M
	}
	b6 = b5
N:
	eG = 32
	*(*uint8)(unsafe.Add(a, uint32(b6+C+15))) = uint8(eG)
	eH = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(eH)+12)) = C
	eI = *(*int32)(unsafe.Add(a, _consts[30]))
	j = *(*int32)(unsafe.Add(a, uint32(eI)))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b7 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(ao+(b7|eJ)<<2)))
	if b8 == -1 {
		goto O
	}
	ap = b8 + ao
	b9 = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	if b9 == j {
		ar = ap
		goto h
	}
	D = ap
	E = b9
P:
	eK = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if eK != b7 {
		goto b
	}
	if E == 0 {
		goto b
	}
	ca = *(*int32)(unsafe.Add(a, uint32(E)+12))
	eL = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if ca != eL {
		goto b
	}
	eM = Fn27942(m, E+16, j+16, ca)
	a = m.M
	if eM == 0 {
		ar = D
		goto h
	}
b:
	cb = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if cb == -1 {
		goto Q
	}
	aq = cb + ao
	cc = *(*int32)(unsafe.Add(a, uint32(aq)+20))
	if cc != j {
		D = aq
		E = cc
		goto P
	}
	ar = aq
h:
	k = ar
i:
	if k != 0 {
		goto R
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aL == 0 {
		goto S
	}
	cM = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	aM = cM + 21
	fp = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(aM) < uint32(fp) {
		aO = aL
		cO = aM
		cP = cM
		goto T
	}
	aN = aM
U:
	fq = Fn11736(m, b+40, aN, 0)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(b)+40))
	fs = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	aO = cN
	cO = aN
	cP = fs
T:
	aP = aO + cP
	hb = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(aP)+29)) = hb
	hc = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(aP)+24)) = hc
	hd = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(aP)+16)) = hd
	aQ = aO
	aR = cO
j:
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = aR
	ft = *(*int32)(unsafe.Add(a, _consts[30]))
	e = *(*int32)(unsafe.Add(a, uint32(ft)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cQ == 0 {
		goto V
	}
	aS = cQ
W:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(aT+(fw|aS)<<2)))
	if cR == -1 {
		goto X
	}
	aU = cR + aT
	cS = *(*int32)(unsafe.Add(a, uint32(aU)+20))
	if cS == e {
		aW = aU
		goto k
	}
	L = aU
	N = cS
Y:
	fx = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if fx != aS {
		goto c
	}
	if N == 0 {
		goto c
	}
	cT = *(*int32)(unsafe.Add(a, uint32(N)+12))
	fy = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if cT != fy {
		goto c
	}
	fz = Fn27942(m, N+16, e+16, cT)
	a = m.M
	if fz == 0 {
		aW = L
		goto k
	}
c:
	cU = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if cU == -1 {
		goto Z
	}
	aV = cU + aT
	cV = *(*int32)(unsafe.Add(a, uint32(aV)+20))
	if cV != e {
		L = aV
		N = cV
		goto Y
	}
	aW = aV
k:
	q = aW
l:
	if q != 0 {
		goto aa
	}
ab:
	fN = *(*int32)(unsafe.Add(a, _consts[30]))
	f = *(*int32)(unsafe.Add(a, uint32(fN)+20))
	c9 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if c9 == 0 {
		goto ac
	}
	a4 = c9
ad:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	da = *(*int32)(unsafe.Add(a, uint32(a5+(fQ|a4)<<2)))
	if da == -1 {
		goto ae
	}
	a6 = da + a5
	db = *(*int32)(unsafe.Add(a, uint32(a6)+20))
	if db == f {
		a8 = a6
		goto m
	}
	P = a6
	Q = db
af:
	fR = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if fR != a4 {
		goto d
	}
	if Q == 0 {
		goto d
	}
	dc = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	fS = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if dc != fS {
		goto d
	}
	fT = Fn27942(m, Q+16, f+16, dc)
	a = m.M
	if fT == 0 {
		a8 = P
		goto m
	}
d:
	dd = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if dd == -1 {
		goto ag
	}
	a7 = dd + a5
	de = *(*int32)(unsafe.Add(a, uint32(a7)+20))
	if de != f {
		P = a7
		Q = de
		goto af
	}
	a8 = a7
m:
	r = a8
n:
	if r != 0 {
		goto ah
	}
ai:
	f8 = *(*int32)(unsafe.Add(a, _consts[30]))
	g = *(*int32)(unsafe.Add(a, uint32(f8)+8))
	dt = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dt == 0 {
		goto aj
	}
	bg = dt
ak:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	du = *(*int32)(unsafe.Add(a, uint32(bh+(gb|bg)<<2)))
	if du == -1 {
		goto al
	}
	bi = du + bh
	dv = *(*int32)(unsafe.Add(a, uint32(bi)+20))
	if dv == g {
		bk = bi
		goto o
	}
	S = bi
	T = dv
am:
	gc = *(*int32)(unsafe.Add(a, uint32(S)+16))
	if gc != bg {
		goto e
	}
	if T == 0 {
		goto e
	}
	dw = *(*int32)(unsafe.Add(a, uint32(T)+12))
	gd = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if dw != gd {
		goto e
	}
	ge = Fn27942(m, T+16, g+16, dw)
	a = m.M
	if ge == 0 {
		bk = S
		goto o
	}
e:
	dx = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if dx == -1 {
		goto an
	}
	bj = dx + bh
	dy = *(*int32)(unsafe.Add(a, uint32(bj)+20))
	if dy != g {
		S = bj
		T = dy
		goto am
	}
	bk = bj
o:
	s = bk
p:
	if s != 0 {
		goto ao
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bt == 0 {
		goto ap
	}
	gt = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	bu = gt
	bv = bt
q:
	bw = bu + 1
	gu = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(bw) < uint32(gu) {
		by = bw
		dK = bv
		goto aq
	}
	bx = bw
ar:
	gv = Fn11736(m, b+40, bx, 0)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	gx = *(*int32)(unsafe.Add(a, uint32(b)+40))
	by = bx
	dK = gx
aq:
	gy = 40
	*(*uint8)(unsafe.Add(a, uint32(by+dK+15))) = uint8(gy)
	gz = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(gz)+12)) = by
	gA = *(*int32)(unsafe.Add(a, _consts[30]))
	t = *(*int32)(unsafe.Add(a, uint32(gA)+32))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dL = *(*int32)(unsafe.Add(a, uint32(t)+8))
	gB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(bz+(dL|gB)<<2)))
	if dM == -1 {
		goto as
	}
	bA = dM + bz
	dN = *(*int32)(unsafe.Add(a, uint32(bA)+20))
	if dN == t {
		bC = bA
		goto r
	}
	W = bA
	X = dN
at:
	gC = *(*int32)(unsafe.Add(a, uint32(W)+16))
	if gC != dL {
		goto f
	}
	if X == 0 {
		goto f
	}
	dO = *(*int32)(unsafe.Add(a, uint32(X)+12))
	gD = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if dO != gD {
		goto f
	}
	gE = Fn27942(m, X+16, t+16, dO)
	a = m.M
	if gE == 0 {
		bC = W
		goto r
	}
f:
	dP = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if dP == -1 {
		goto au
	}
	bB = dP + bz
	dQ = *(*int32)(unsafe.Add(a, uint32(bB)+20))
	if dQ != t {
		W = bB
		X = dQ
		goto at
	}
	bC = bB
r:
	Y = bC
s:
	if Y != 0 {
		goto av
	}
aw:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bD == 0 {
		goto ax
	}
	dR = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	bE = dR + 2
	gG = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(bE) < uint32(gG) {
		dT = bD
		dU = bE
		dV = dR
		goto ay
	}
	bF = bE
az:
	gH = Fn11736(m, b+40, bF, 0)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	dS = *(*int32)(unsafe.Add(a, uint32(b)+40))
	gJ = *(*int32)(unsafe.Add(a, uint32(dS)+12))
	dT = dS
	dU = bF
	dV = gJ
ay:
	gK = 2601
	*(*uint16)(unsafe.Add(a, uint32(dT+dV)+16)) = uint16(gK)
	gL = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(gL)+12)) = dU
	Z = d + 1
t:
	dW = bP - 1
	if dW != 0 {
		d = Z
		bP = dW
		h = bS
		y = bR
		goto y
	}
	aa = Z
aA:
	i = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if l1 != 0 {
		goto aB
	}
	if i == 0 {
		goto aC
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ef = i
	eg = g6
aD:
	g7 = 0
	*(*uint8)(unsafe.Add(a, uint32(ef+eg)+16)) = uint8(g7)
	eh = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if eh != 0 {
		ei = eh
		goto aE
	}
aC:
	g8 = *(*int32)(unsafe.Add(a, _consts[65]))
	ei = g8
aE:
	m.G0 = b + 80
	return ei
x:
	aa = w
	goto aA
z:
	bQ = y
	bR = y + 1
	bS = h + 16
	goto A
B:
	if bT == 0 {
		Z = d
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bQ
	Fn11863(m, 2, 8432458, b)
	a = m.M
	en = m.ExcPending
	if en == 0 {
		Z = d
		goto t
	}
a:
	return 0
C:
	eo = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	af = eo + 1
	ep = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(af) < uint32(ep) {
		ah = af
		bU = ae
		goto E
	}
	ag = af
	goto D
F:
	bV = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+79)) = uint8(bV)
	z = bV - d
	aj = bO
aF:
	bW = 10
	bX = base.I32_div_u_s(z, bW)
	eu = z - bX*bW | 48
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(eu)
	ak = aj - 1
	if 9 < uint32(z) {
		z = bX
		aj = ak
		goto aF
	}
	ev = 45
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(ev)
	am = ak
	goto H
I:
	ez = Fn11736(m, b+40, B, 0)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	eB = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	b3 = eB
	b4 = b2
	goto J
K:
	base.MemoryCopy(m, b3+b4+16, am, an)
	goto L
M:
	eD = Fn11736(m, b+40, C, 0)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	eF = *(*int32)(unsafe.Add(a, uint32(b)+40))
	b6 = eF
	goto N
O:
	k = 0
	goto i
Q:
	k = 0
	goto i
R:
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if eN != 6 {
		goto aG
	}
	ci = 0
	eT = *(*int32)(unsafe.Add(a, _consts[30]))
	l = *(*int32)(unsafe.Add(a, uint32(eT)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cj = *(*int32)(unsafe.Add(a, uint32(l)+8))
	eU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(aw+(cj|eU)<<2)))
	if ck == -1 {
		goto aH
	}
	ax = ck + aw
	cl = *(*int32)(unsafe.Add(a, uint32(ax)+20))
	if cl == l {
		az = ax
		goto u
	}
	F = ax
	G = cl
aI:
	eV = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if eV != cj {
		goto g
	}
	if G == 0 {
		goto g
	}
	cm = *(*int32)(unsafe.Add(a, uint32(G)+12))
	eW = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if cm != eW {
		goto g
	}
	eX = Fn27942(m, G+16, l+16, cm)
	a = m.M
	if eX == 0 {
		az = F
		goto u
	}
g:
	cn = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if cn == -1 {
		goto aJ
	}
	ay = cn + aw
	co = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	if co != l {
		F = ay
		G = co
		goto aI
	}
	az = ay
u:
	n = az
v:
	if n == 0 {
		o = ci
		goto w
	}
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if eY == 4 {
		goto aK
	}
	Fn11863(m, 2, 8459396, 0)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	o = ci
w:
	cp = *(*int32)(unsafe.Add(a, uint32(k)))
	H = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aA != 0 {
		goto aL
	}
	aC = H
aM:
	e2 = Fn11736(m, b+40, aC, 0)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b)+40))
	e4 = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	aD = aC
	cs = cr
	ct = e4
aN:
	if H != 0 {
		goto aO
	}
aP:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(cv)+12)) = aD
	I = aD + 1
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(e5) <= uint32(I) {
		goto aQ
	}
	cw = cv
aR:
	e9 = 40
	*(*uint8)(unsafe.Add(a, uint32(cw+I+15))) = uint8(e9)
	aE = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = I
	if o < 0 {
		goto aS
	}
	fc = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+79)) = uint8(fc)
	K = o
	cA = x
aT:
	aH = cA - 1
	cB = 10
	cC = base.I32_div_u_s(K, cB)
	fd = K - cC*cB | 48
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(fd)
	if 9 < uint32(K) {
		K = cC
		cA = aH
		goto aT
	}
	aI = aH
aU:
	aJ = x - aI
	cD = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	p = aJ + cD
	fe = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(fe) <= uint32(p) {
		goto aV
	}
	cF = cD
	cG = aE
aW:
	if aJ != 0 {
		goto aX
	}
aY:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(cH)+12)) = p
	aK = p + 3
	fi = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(fi) <= uint32(aK) {
		goto aZ
	}
	cJ = cH
	cK = p
a0:
	cL = cJ + cK
	fm = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	*(*uint8)(unsafe.Add(a, uint32(cL)+18)) = uint8(fm)
	fn = int32(*(*uint16)(unsafe.Add(a, _consts[67])))
	*(*uint16)(unsafe.Add(a, uint32(cL)+16)) = uint16(fn)
	fo = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aQ = fo
	aR = aK
	goto j
aG:
	Fn11863(m, 2, 8756651, 0)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if as == 0 {
		goto a1
	}
	cd = *(*int32)(unsafe.Add(a, uint32(as)+12))
	at = cd + 16
	eP = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(at) < uint32(eP) {
		av = as
		cf = at
		cg = cd
		goto a2
	}
	au = at
a3:
	eQ = Fn11736(m, b+40, au, 0)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(b)+40))
	eS = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	av = ce
	cf = au
	cg = eS
a2:
	ch = av + cg
	g9 = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(ch)+24)) = g9
	ha = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(ch)+16)) = ha
	aQ = av
	aR = cf
	goto j
a1:
	au = 16
	goto a3
aH:
	n = 0
	goto v
aJ:
	n = 0
	goto v
aK:
	eZ = *(*int32)(unsafe.Add(a, uint32(n)))
	o = eZ
	goto w
aL:
	cq = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	aB = cq + H
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(aB) < uint32(e1) {
		aD = aB
		cs = aA
		ct = cq
		goto aN
	}
	aC = aB
	goto aM
aO:
	cu = 16
	base.MemoryCopy(m, cs+ct+cu, cp+cu, H)
	goto aP
aQ:
	e6 = Fn11736(m, b+40, I, 0)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cw = e8
	goto aR
aS:
	cx = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+79)) = uint8(cx)
	J = cx - o
	aF = bO
a4:
	cy = 10
	cz = base.I32_div_u_s(J, cy)
	fa = J - cz*cy | 48
	*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(fa)
	aG = aF - 1
	if 9 < uint32(J) {
		J = cz
		aF = aG
		goto a4
	}
	fb = 45
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(fb)
	aI = aG
	goto aU
aV:
	ff = Fn11736(m, b+40, p, 0)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b)+40))
	fh = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	cF = fh
	cG = cE
	goto aW
aX:
	base.MemoryCopy(m, cF+cG+16, aI, aJ)
	goto aY
aZ:
	fj = Fn11736(m, b+40, aK, 0)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	cI = *(*int32)(unsafe.Add(a, uint32(b)+40))
	fl = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	cJ = cI
	cK = fl
	goto a0
S:
	aN = 21
	goto U
V:
	fu = Fn11765(m, e)
	a = m.M
	fv = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aS = fv
	goto W
X:
	q = 0
	goto l
Z:
	q = 0
	goto l
aa:
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if fA != 6 {
		goto a5
	}
	fH = *(*int32)(unsafe.Add(a, uint32(q)))
	c1 = fH + 16
	O = Fn27955(m, c1)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if a1 != 0 {
		goto a6
	}
	a3 = O
a7:
	fJ = Fn11736(m, b+40, a3, 0)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	fL = *(*int32)(unsafe.Add(a, uint32(c3)+12))
	c4 = a3
	c5 = c3
	c6 = fL
a8:
	if O != 0 {
		goto a9
	}
ba:
	fM = *(*int32)(unsafe.Add(a, uint32(b)+40))
	c7 = fM
	c8 = c4
bb:
	*(*int32)(unsafe.Add(a, uint32(c7)+12)) = c8
	goto ab
a5:
	Fn11863(m, 2, 8756619, 0)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aX == 0 {
		goto bc
	}
	cW = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	aY = cW + 9
	fC = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(aY) < uint32(fC) {
		a0 = aX
		cY = aY
		cZ = cW
		goto bd
	}
	aZ = aY
be:
	fD = Fn11736(m, b+40, aZ, 0)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, uint32(b)+40))
	fF = *(*int32)(unsafe.Add(a, uint32(cX)+12))
	a0 = cX
	cY = aZ
	cZ = fF
bd:
	c0 = a0 + cZ
	fG = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	*(*uint8)(unsafe.Add(a, uint32(c0)+24)) = uint8(fG)
	he = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(c0)+16)) = he
	c7 = a0
	c8 = cY
	goto bb
bc:
	aZ = 9
	goto be
a6:
	c2 = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	a2 = c2 + O
	fI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(a2) < uint32(fI) {
		c4 = a2
		c5 = a1
		c6 = c2
		goto a8
	}
	a3 = a2
	goto a7
a9:
	base.MemoryCopy(m, c5+c6+16, c1, O)
	goto ba
ac:
	fO = Fn11765(m, f)
	a = m.M
	fP = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a4 = fP
	goto ad
ae:
	r = 0
	goto n
ag:
	r = 0
	goto n
ah:
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if fU != 6 {
		goto bf
	}
	dk = *(*int32)(unsafe.Add(a, uint32(r)))
	R = *(*int32)(unsafe.Add(a, uint32(dk)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bd != 0 {
		goto bg
	}
	bf = R
bh:
	f4 = Fn11736(m, b+40, bf, 0)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	dm = *(*int32)(unsafe.Add(a, uint32(b)+40))
	f6 = *(*int32)(unsafe.Add(a, uint32(dm)+12))
	dn = bf
	do = dm
	dp = f6
bi:
	if R != 0 {
		goto bj
	}
bk:
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dr = f7
	ds = dn
bl:
	*(*int32)(unsafe.Add(a, uint32(dr)+12)) = ds
	goto ai
bf:
	fV = *(*int32)(unsafe.Add(a, _consts[30]))
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fW
	Fn11863(m, 2, 8756677, b+32)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if a9 == 0 {
		goto bm
	}
	df = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	ba = df + 9
	fY = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(ba) < uint32(fY) {
		bc = a9
		dh = ba
		di = df
		goto bn
	}
	bb = ba
bo:
	fZ = Fn11736(m, b+40, bb, 0)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, uint32(b)+40))
	f1 = *(*int32)(unsafe.Add(a, uint32(dg)+12))
	bc = dg
	dh = bb
	di = f1
bn:
	dj = bc + di
	f2 = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	*(*uint8)(unsafe.Add(a, uint32(dj)+24)) = uint8(f2)
	hf = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(dj)+16)) = hf
	dr = bc
	ds = dh
	goto bl
bm:
	bb = 9
	goto bo
bg:
	dl = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	be = dl + R
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(be) < uint32(f3) {
		dn = be
		do = bd
		dp = dl
		goto bi
	}
	bf = be
	goto bh
bj:
	dq = 16
	base.MemoryCopy(m, do+dp+dq, dk+dq, R)
	goto bk
aj:
	f9 = Fn11765(m, g)
	a = m.M
	ga = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bg = ga
	goto ak
al:
	s = 0
	goto p
an:
	s = 0
	goto p
ao:
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if gf != 6 {
		goto bp
	}
	dD = *(*int32)(unsafe.Add(a, uint32(s)))
	V = *(*int32)(unsafe.Add(a, uint32(dD)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bp != 0 {
		goto bq
	}
	br = V
br:
	gq = Fn11736(m, b+40, br, 0)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	dF = *(*int32)(unsafe.Add(a, uint32(b)+40))
	gs = *(*int32)(unsafe.Add(a, uint32(dF)+12))
	bs = br
	dG = dF
	dH = gs
bs:
	if V != 0 {
		goto bt
	}
bu:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(dJ)+12)) = bs
	bu = bs
	bv = dJ
	goto q
bp:
	gg = *(*int32)(unsafe.Add(a, _consts[30]))
	gh = *(*int32)(unsafe.Add(a, uint32(gg)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gh
	Fn11863(m, 2, 8756677, b+16)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bl == 0 {
		goto bv
	}
	dz = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	bm = dz + 9
	gj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(bm) < uint32(gj) {
		bo = bm
		U = bl
		dB = dz
		goto bw
	}
	bn = bm
bx:
	gk = Fn11736(m, b+40, bn, 0)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	dA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	gm = *(*int32)(unsafe.Add(a, uint32(dA)+12))
	bo = bn
	U = dA
	dB = gm
bw:
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = bo
	dC = U + dB
	gn = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	*(*uint8)(unsafe.Add(a, uint32(dC)+24)) = uint8(gn)
	hg = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(dC)+16)) = hg
	bu = bo
	bv = U
	goto q
bv:
	bn = 9
	goto bx
bq:
	dE = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	bq = dE + V
	gp = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(bq) < uint32(gp) {
		bs = bq
		dG = bp
		dH = dE
		goto bs
	}
	br = bq
	goto br
bt:
	dI = 16
	base.MemoryCopy(m, dG+dH+dI, dD+dI, V)
	goto bu
ap:
	bx = 1
	goto ar
as:
	Y = 0
	goto s
au:
	Y = 0
	goto s
av:
	Fn9993(m, Y, b+40)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	goto aw
ax:
	bF = 2
	goto az
aB:
	if i == 0 {
		goto by
	}
	gM = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bG = gM + 1
	gN = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(bG) < uint32(gN) {
		dX = i
		u = bG
		goto bz
	}
	bH = bG
bA:
	gO = Fn11736(m, b+40, bH, 0)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dX = gQ
	u = bH
bz:
	gR = 35
	*(*uint8)(unsafe.Add(a, uint32(dX+u+15))) = uint8(gR)
	dY = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(dY)+12)) = u
	dZ = b + 79
	if aa < 0 {
		goto bB
	}
	gU = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+79)) = uint8(gU)
	d3 = dZ
	ac = aa
bC:
	bK = d3 - 1
	d4 = 10
	d5 = base.I32_div_u_s(ac, d4)
	gV = ac - d5*d4 | 48
	*(*uint8)(unsafe.Add(a, uint32(bK))) = uint8(gV)
	if 9 < uint32(ac) {
		d3 = bK
		ac = d5
		goto bC
	}
	bL = bK
bD:
	bM = dZ - bL
	v = bM + u
	gW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(gW) <= uint32(v) {
		goto bE
	}
	d7 = u
	d8 = dY
bF:
	if bM != 0 {
		goto bG
	}
bH:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(d9)+12)) = v
	ad = v + 7
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(g0) <= uint32(ad) {
		goto bI
	}
	eb = d9
	ec = v
bJ:
	ed = eb + ec
	g4 = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(ed)+19)) = g4
	g5 = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(ed)+16)) = g5
	ee = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(ee)+12)) = ad
	ef = ee
	eg = ad
	goto aD
by:
	bH = 1
	goto bA
bB:
	d0 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+79)) = uint8(d0)
	bI = b + 78
	ab = d0 - aa
bK:
	d1 = 10
	d2 = base.I32_div_u_s(ab, d1)
	gS = ab - d2*d1 | 48
	*(*uint8)(unsafe.Add(a, uint32(bI))) = uint8(gS)
	bJ = bI - 1
	if 9 < uint32(ab) {
		bI = bJ
		ab = d2
		goto bK
	}
	gT = 45
	*(*uint8)(unsafe.Add(a, uint32(bJ))) = uint8(gT)
	bL = bJ
	goto bD
bE:
	gX = Fn11736(m, b+40, v, 0)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	gZ = *(*int32)(unsafe.Add(a, uint32(d6)+12))
	d7 = gZ
	d8 = d6
	goto bF
bG:
	base.MemoryCopy(m, d7+d8+16, bL, bM)
	goto bH
bI:
	g1 = Fn11736(m, b+40, ad, 0)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	ea = *(*int32)(unsafe.Add(a, uint32(b)+40))
	g3 = *(*int32)(unsafe.Add(a, uint32(ea)+12))
	eb = ea
	ec = g3
	goto bJ
}
func Fn11550(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var cl, c, d, cm, G, cn, co, cp, cq, a3, a4, cr, cs, ab, ac, ct int32
	var a5, ad, a6, H, I, cu, a7, cv, cw, a8, ae, a9, af, J, cx, cy int32
	var ag, cz, t, u, ba, bb, ah, ai, aj, cA, bc, ak, g, cB, K, bd int32
	var L, be, al, cC, cD, l, am, cE, cF, an, bf, bg, N, bh, O, ao int32
	var bi, i, ap, cG, cH, cI, cJ, aq, bj, h, n, bk, P, ar, bl, cK int32
	var cL, Q, R, cM, cN, as, cO, bm, at, au, av, bn, bo, bp, aw, bq int32
	var ax, cP, e, cQ, br, cR, cS, cT, cU, cV, cW, o, bs, cX, cY, cZ int32
	var ay, c0, bt, c1, az, c2, c3, c4, c5, aA, c6, c7, c8, aB, bu, c9 int32
	var da, db, dc, dd, bv, bw, bx, de, df, dg, dh, di, dj, by, dk, dl int32
	var j, f, y, bz, bA, dm, aC, dn, do, dp, dq, dr, aD, bB, aE, ds int32
	var bC, dt, aF, du, dv, dw, bD, bE, p, v, z, dx, bF, dy, aG, dz int32
	var A, bG, dA, bH, aH, bI, S, aI, aJ, aK, bJ, dB, dC, aL, aM, dD int32
	var bK, aN, bL, T, U, dE, bM, dF, dG, bN, aO, bO, aP, w, dH, dI int32
	var q, r, dJ, dK, bP, bQ, dL, dM, dN, dO, dP, dQ, V, dR, dS, dT int32
	var dU, dV, bR, dW, bS, dX, s, dY, bT, bU, dZ, d0, d1, B, d2, bV int32
	var bW, d3, bX, d4, d5, d6, d7, d8, bY, d9, ea, eb, ec, ed, W, ee int32
	var aQ, ef, bZ, eg, eh, b0, ei, aR, b1, ej, ek, aS, aT, el, b2, aU int32
	var b3, X, Y, em, b4, en, eo, b5, aV, b6, aW, x, aX, ep, b7, eq int32
	var er, b8, es, et, eu, ev, ew, ex, ey, aY, ez, b9, eA, eB, ca, eC int32
	var C, eD, eE, eF, cb, eG, eH, eI, D, eJ, eK, eL, eM, eN, eO, cc int32
	var eP, eQ, cd, ce, eR, eS, eT, cf, cg, aZ, E, a0, a1, eU, eV, F int32
	var eW, eX, eY, eZ, e0, ch, Z, aa, e1, ci, e2, e3, e4, e5, e6, a2 int32
	var e7, e8, e9, fa, fb, fc, k, fd, cj, fe, ff, ck, fg, b int32
	_, _, _, _ = cr, dB, ej, eM
	cl = m.G0
	c = cl - 128
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 != 3 {
		goto Z
	}
	G = 0
aa:
	if l3 == 0 {
		goto z
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l3)))
	if d != cn {
		goto z
	}
	co = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	h = co
	n = cp
ab:
	if 16 <= h {
		goto ac
	}
	if h < 0 {
		goto ad
	}
	if h == 0 {
		A = n
		goto e
	}
	e = n
A:
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+36))
	br = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if br == 0 {
		goto ae
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c2 = Fn11551(m, e, l1, br, l0, l4)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	if c2 == 0 {
		goto af
	}
	if l3 == 0 {
		goto d
	}
	da = *(*int32)(unsafe.Add(a, _consts[74]))
	if da != 7408 {
		goto d
	}
	db = *(*int32)(unsafe.Add(a, uint32(az)+240))
	dc = *(*int32)(unsafe.Add(a, uint32(db)+20))
	if dc != 7283 {
		goto d
	}
	dd = *(*int32)(unsafe.Add(a, uint32(az)+252))
	if dd != 0 {
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, _consts[37]))
	if bv == 0 {
		goto o
	}
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	if bw == 0 {
		goto o
	}
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+52))
	if bx == 0 {
		goto o
	}
	de = *(*int32)(unsafe.Add(a, uint32(e)+32))
	df = *(*int32)(unsafe.Add(a, uint32(bx)+32))
	if de == df {
		goto d
	}
o:
	dg = *(*int32)(unsafe.Add(a, uint32(e)+36))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(dh)+5)))
	if di&16 != 0 {
		goto d
	}
	dj = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = dj | 8
d:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+8)))
	switch by {
	case 0:
		b = 25636024
		goto b
	default:
	case 10:
		goto c
	}
	if 5 < uint32(l2) {
		goto c
	}
	if int32(1)<<(uint(l2)%32)&38 == 0 {
		goto c
	}
	if by == 8 {
		goto c
	}
	dk = *(*int32)(unsafe.Add(a, uint32(az)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = dk
	Fn11869(m, 0, 8895512, c+80)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	b = l4
b:
	m.G0 = c + 128
	return b
Z:
	cm = *(*int32)(unsafe.Add(a, uint32(d)+200))
	G = base.B2i32(cm == 0)
	goto aa
B:
	Fn11207(m, l0)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	b = ck
	goto b
p:
	eU = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(eU) < 1073741824 {
		goto C
	}
	if E != 0 {
		goto ag
	}
ah:
	F = Fn11492(m, l0)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	if F == 0 {
		goto ai
	}
	if a0 != 0 {
		goto q
	}
	eX = *(*int32)(unsafe.Add(a, uint32(F)+16))
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(eX)+19)))
	if eY&64 == 0 {
		goto q
	}
	if l2 == 3 {
		goto aj
	}
	Z = 1
ak:
	aa = Fn11547(m, F, l1)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ci&Z != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ci | Z
	e2 = Fn11550(m, F, l1, l2, l3, l4)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = e4 & (Z ^ -1)
	k = e2
f:
	if a1 == 0 {
		b = k
		goto b
	}
	fd = *(*int32)(unsafe.Add(a, uint32(l0)))
	cj = fd - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = cj
	if cj == 0 {
		goto al
	}
	ff = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ff&-1008 != 0 {
		b = k
		goto b
	}
	ck = k
	goto B
D:
	aZ = cf
	E = cg
	a0 = 1
	a1 = 0
	goto p
r:
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 != 3 {
		goto E
	}
	dX = *(*int32)(unsafe.Add(a, uint32(bS)+212))
	if dX == 0 {
		goto E
	}
	s = Fn11547(m, l0, l1)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(s)))
	bU = bT & 8
	if bU == 0 {
		goto am
	}
	if bT&1 != 0 {
		goto s
	}
	ew = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+200))
	if ex != 0 {
		ca = s
		goto F
	}
s:
	cd = 25636024
	ce = base.B2i32(bU == 0)
an:
	aZ = cd
	E = q
	a0 = 0
	a1 = ce
	goto p
c:
	b = l4
	goto b
g:
	if l2 == 3 {
		goto ao
	}
	bQ = 1
ap:
	dL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if dL&-1073741824 != 1073741824 {
		goto r
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	if dM&64 != 0 {
		goto aq
	}
	V = l0
ar:
	dR = *(*int32)(unsafe.Add(a, uint32(V)+16))
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(dR)+19)))
	if dS&64 == 0 {
		goto r
	}
	dT = Fn11547(m, V, l1)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	dV = *(*int32)(unsafe.Add(a, uint32(dT)))
	if dV&bQ == 0 {
		goto r
	}
	bR = Fn11550(m, V, l1, l2, l3, l4)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	if bR != 25636024 {
		b = bR
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 1
	goto c
t:
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bJ == 0 {
		goto as
	}
	aL = bJ
at:
	aM = *(*int32)(unsafe.Add(a, uint32(S)+16))
	dD = *(*int32)(unsafe.Add(a, uint32(S)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(aM+(dD|aL)<<2)))
	if bK == -1 {
		goto au
	}
	aN = bK + aM
	bL = *(*int32)(unsafe.Add(a, uint32(aN)+20))
	if bL == l1 {
		aP = aN
		goto G
	}
	T = aN
	U = bL
av:
	dE = *(*int32)(unsafe.Add(a, uint32(T)+16))
	if dE != aL {
		goto u
	}
	if U == 0 {
		goto u
	}
	bM = *(*int32)(unsafe.Add(a, uint32(U)+12))
	dF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if bM != dF {
		goto u
	}
	dG = Fn27942(m, U+16, l1+16, bM)
	a = m.M
	if dG == 0 {
		aP = T
		goto G
	}
u:
	bN = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if bN == -1 {
		goto aw
	}
	aO = bN + aM
	bO = *(*int32)(unsafe.Add(a, uint32(aO)+20))
	if bO != l1 {
		T = aO
		U = bO
		goto av
	}
	aP = aO
G:
	w = aP
H:
	if w == 0 {
		q = aI
		r = aK
		goto g
	}
	if l3 == 0 {
		b = w
		goto b
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aJ)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+16))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = dI - w - 2
	b = w
	goto b
i:
	bH = -1
	aH = 0
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bI == aH {
		q = aH
		r = bH
		goto g
	}
	S = bI
	aI = aH
	aJ = l0 + 24
	aK = bH
	goto t
v:
	if l3 == 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+4)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(l3))) = d
	goto i
e:
	bG = 0
	dA = *(*int32)(unsafe.Add(a, _consts[50]))
	if dA == bG {
		q = A
		r = bG
		goto g
	}
	b = 25636024
	goto b
I:
	aG = 0
	if G == aG {
		A = aG
		goto e
	}
	Fn11544(m, t, d, l1)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	A = aG
	goto e
h:
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if dx != 0 {
		b = p
		goto b
	}
	bF = 1
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(p)+12)))
	if dy&bF == 0 {
		q = v
		r = z
		goto g
	}
	aZ = p
	E = v
	a0 = bF
	a1 = 0
	goto p
J:
	p = bD
	v = 0
	z = bE
	goto h
K:
	bz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bz&7296 == 0 {
		p = j
		v = f
		z = y
		goto h
	}
	if 5 < uint32(l2) {
		p = j
		v = f
		z = y
		goto h
	}
	if int32(1)<<(uint(l2)%32)&38 == 0 {
		p = j
		v = f
		z = y
		goto h
	}
	if bz&128 == 0 {
		goto ax
	}
ay:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if bB == 8 {
		goto az
	}
	aF = 25636024
	if base.B2i32(bB == 0)&base.B2i32(l2 == 5) != 0 {
		b = aF
		goto b
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if du&128 != 0 {
		goto aA
	}
	Fn10064(m, f, 8405026)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	b = aF
	goto b
z:
	cq = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if cq != 0 {
		goto aB
	}
aC:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if cx != 0 {
		goto v
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if cy == 0 {
		goto v
	}
	ag = 0
	if G == ag {
		A = ag
		goto e
	}
	Fn11541(m)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	A = ag
	goto e
aD:
	t = *(*int32)(unsafe.Add(a, uint32(J)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if u&14 == 0 {
		goto w
	}
	ba = *(*int32)(unsafe.Add(a, _consts[75]))
	if ba == 0 {
		goto aE
	}
	g = ba
aF:
	cB = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if cB == g {
		goto w
	}
	if u&8 != 0 {
		goto aG
	}
aH:
	if u&4 != 0 {
		goto aI
	}
	cF = *(*int32)(unsafe.Add(a, uint32(t)+32))
	an = *(*int32)(unsafe.Add(a, uint32(cF)+20))
	if g == 0 {
		goto aJ
	}
	bf = 1
	if an == g {
		ao = bf
		goto L
	}
	bg = an
aK:
	N = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	if N != 0 {
		goto aL
	}
aM:
	if N != 0 {
		ao = bf
		goto L
	}
	bh = g
aN:
	O = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	if an != O {
		goto aO
	}
aP:
	ao = base.B2i32(O != 0)
L:
	bi = ao
aQ:
	if bi == 0 {
		goto I
	}
w:
	i = t
	ap = u
M:
	if ap&16 != 0 {
		goto aR
	}
	cI = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if cI != 0 {
		goto aS
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if cJ&33554431 != 0 {
		goto aT
	}
	aq = 0
aU:
	bj = *(*int32)(unsafe.Add(a, uint32(i)))
	if l3 != 0 {
		goto aV
	}
aW:
	h = bj
	n = aq
	goto ab
aB:
	a3 = d + 88
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a4 == 0 {
		goto aX
	}
	ab = a4
aY:
	ac = *(*int32)(unsafe.Add(a, uint32(a3)+16))
	ct = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(ac+(ct|ab)<<2)))
	if a5 == -1 {
		goto aZ
	}
	ad = a5 + ac
	a6 = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	if a6 == l1 {
		af = ad
		goto N
	}
	H = ad
	I = a6
a0:
	cu = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if cu != ab {
		goto x
	}
	if I == 0 {
		goto x
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if a7 != cv {
		goto x
	}
	cw = Fn27942(m, I+16, l1+16, a7)
	a = m.M
	if cw == 0 {
		af = H
		goto N
	}
x:
	a8 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if a8 == -1 {
		goto a1
	}
	ae = a8 + ac
	a9 = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	if a9 != l1 {
		H = ae
		I = a9
		goto a0
	}
	af = ae
N:
	J = af
O:
	if J != 0 {
		goto aD
	}
	goto aC
aX:
	cr = Fn11765(m, l1)
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ab = cs
	goto aY
aZ:
	J = 0
	goto O
a1:
	J = 0
	goto O
a:
	return 0
aE:
	bb = *(*int32)(unsafe.Add(a, _consts[37]))
	if bb != 0 {
		goto a2
	}
a3:
	ak = 0
P:
	g = ak
	goto aF
a2:
	ah = bb
a4:
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	if ai != 0 {
		goto a5
	}
a6:
	bc = *(*int32)(unsafe.Add(a, uint32(ah)+32))
	if bc != 0 {
		ah = bc
		goto a4
	}
	goto a3
a5:
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if cA != 1 {
		ak = aj
		goto P
	}
	if aj != 0 {
		ak = aj
		goto P
	}
	goto a6
aG:
	K = 0
	if g == K {
		l = K
		goto j
	}
	if g == d {
		l = K
		goto j
	}
	bd = d
a7:
	L = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	if L != 0 {
		goto a8
	}
a9:
	if L == 0 {
		l = K
		goto j
	}
	be = Fn11323(m, g+88, l1)
	a = m.M
	if be == 0 {
		goto Q
	}
	al = *(*int32)(unsafe.Add(a, uint32(be)))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(al)+4)))
	if cC&4 == 0 {
		goto Q
	}
	cD = *(*int32)(unsafe.Add(a, uint32(al)+20))
	if cD == g {
		l = al
		goto j
	}
Q:
	l = 0
j:
	if l != 0 {
		goto ba
	}
bb:
	if u&1 != 0 {
		goto w
	}
	goto aH
a8:
	if g != L {
		bd = L
		goto a7
	}
	goto a9
ba:
	am = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if u&16 != 0 {
		i = l
		ap = am
		goto M
	}
	if am&16 == 0 {
		i = l
		ap = am
		goto M
	}
	goto bb
aI:
	cE = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if cE != d {
		goto v
	}
	goto I
aJ:
	bi = 0
	goto aQ
aL:
	if g != N {
		bg = N
		goto aK
	}
	goto aM
aO:
	if O != 0 {
		bh = O
		goto aN
	}
	goto aP
aR:
	if G == 0 {
		goto i
	}
	cG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = cG
	Fn11863(m, 8, 8968118, c+96)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto i
aS:
	if l3 == 0 {
		e = i
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = d
	e = i
	goto A
aT:
	aq = i
	goto aU
aV:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(l3))) = d
	goto aW
ac:
	bk = l0 + h
	if n != 0 {
		j = bk
		f = n
		y = h
		goto K
	}
	bD = bk
	bE = h
	goto J
ad:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if P == 0 {
		q = n
		r = h
		goto g
	}
	ar = l0 + 24
	if h == -1 {
		goto bc
	}
	bl = -2 - h
	cK = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if uint32(cK*24) <= uint32(bl) {
		goto k
	}
	cL = *(*int32)(unsafe.Add(a, uint32(P)+16))
	Q = cL + bl
	R = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	if R == l1 {
		b = Q
		goto b
	}
	if R == 0 {
		goto k
	}
	cM = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	cN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cM != cN {
		goto k
	}
	as = *(*int32)(unsafe.Add(a, uint32(R)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if as != cO {
		goto k
	}
	bm = 16
	at = 0
	if as == at {
		ax = at
		goto R
	}
	au = R + bm
	av = l1 + bm
	bn = as
bd:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if bo == bp {
		goto be
	}
	ax = bo - bp
R:
	if ax == 0 {
		b = Q
		goto b
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = -1
	cP = *(*int32)(unsafe.Add(a, uint32(ar)))
	S = cP
	aI = n
	aJ = ar
	aK = h
	goto t
bc:
	S = P
	aI = n
	aJ = ar
	aK = -1
	goto t
be:
	aw = 1
	bq = bn - aw
	if bq != 0 {
		au = au + aw
		av = av + aw
		bn = bq
		goto bd
	}
	ax = at
	goto R
ae:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if cR&2 != 0 {
		goto bf
	}
	if l3 != 0 {
		goto bg
	}
bh:
	cW = *(*int32)(unsafe.Add(a, uint32(e)))
	o = l0 + cW
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if bs == 0 {
		cf = o
		cg = e
		goto D
	}
	if 5 < uint32(l2) {
		b = o
		goto b
	}
	if int32(1)<<(uint(l2)%32)&38 == 0 {
		b = o
		goto b
	}
	if bs != 8 {
		goto bi
	}
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	c0 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = c0
	*(*int32)(unsafe.Add(a, uint32(l4))) = ay
	if bt&65280 == 0 {
		goto c
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = c1 + 1
	b = l4
	goto b
bf:
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cT
	Fn11869(m, 0, 9031341, c - -64)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	b = 25636024
	goto b
bg:
	cV = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = cV | 2
	goto bh
bi:
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cY
	Fn11869(m, 0, 8895512, c+48)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	b = o
	goto b
af:
	c4 = *(*int32)(unsafe.Add(a, _consts[50]))
	if c4 != 0 {
		goto bj
	}
	if l3 == 0 {
		goto l
	}
	c5 = *(*int32)(unsafe.Add(a, _consts[37]))
	aA = *(*int32)(unsafe.Add(a, uint32(c5)))
	if aA == 0 {
		goto l
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+24)))
	if c6 != 82 {
		goto l
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+25)))
	if c7 != 0 {
		goto l
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = c8 | 2
l:
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	bu = l0 + aB
	c9 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if c9&33554431 == 0 {
		bD = bu
		bE = aB
		goto J
	}
	j = bu
	f = e
	y = aB
	goto K
bj:
	b = 25636024
	goto b
ax:
	bA = *(*int32)(unsafe.Add(a, _consts[75]))
	if bA == 0 {
		goto bk
	}
	aC = bA
bl:
	dn = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if aC == dn {
		goto bm
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	if do&8 == 0 {
		goto bn
	}
	dp = *(*int32)(unsafe.Add(a, uint32(f)+32))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+20))
	dr = Fn11543(m, dq, aC)
	a = m.M
	aD = dr
S:
	if aD != 0 {
		p = j
		v = f
		z = y
		goto h
	}
	goto ay
bk:
	dm = Fn10026(m)
	a = m.M
	aC = dm
	goto bl
bm:
	aD = 1
	goto S
bn:
	aD = 0
	goto S
az:
	aE = *(*int32)(unsafe.Add(a, uint32(j)))
	ds = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = bC
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = ds
	*(*int32)(unsafe.Add(a, uint32(l4))) = aE
	if bC&65280 == 0 {
		goto c
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = dt + 1
	b = l4
	goto b
aA:
	Fn10062(m, f)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	b = aF
	goto b
as:
	dB = Fn11765(m, l1)
	a = m.M
	dC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aL = dC
	goto at
au:
	w = 0
	goto H
aw:
	w = 0
	goto H
ao:
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+212))
	if dK != 0 {
		goto bo
	}
	bP = 1
bp:
	bQ = bP
	goto ap
bo:
	bP = 8
	goto bp
aq:
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dO = Fn11325(m, 25636660, dN)
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	V = dQ
	goto ar
T:
	Fn11591(m, l0)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	b = l4
	goto b
bq:
	eR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn11553(m, eR, l1)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	b = aY
	goto b
br:
	if r == 0 {
		goto bq
	}
	cd = aY
	ce = 0
	goto an
U:
	eD = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = eD | 1
	Fn11552(m, l0, l1, l4)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	eF = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = eF & -2
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+8)))
	switch cb {
	case 0:
		D = 25636024
		goto bs
	default:
	case 10:
		goto m
	}
	if 5 < uint32(l2) {
		goto m
	}
	if int32(1)<<(uint(l2)%32)&38 == 0 {
		goto m
	}
	if cb == 8 {
		goto m
	}
	eG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = eH
	Fn11863(m, 8, 8492601, c+32)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
m:
	D = l4
bs:
	if q != 0 {
		goto bt
	}
bu:
	eO = *(*int32)(unsafe.Add(a, uint32(l0)))
	cc = eO - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = cc
	if cc == 0 {
		goto bv
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if eQ&-1008 == 0 {
		ck = D
		goto B
	}
	b = D
	goto b
F:
	eC = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = eC + 1
	C = ca
	goto U
E:
	aY = 25636024
	ez = *(*int32)(unsafe.Add(a, uint32(bS)+200))
	if ez == 0 {
		cf = aY
		cg = q
		goto D
	}
	b9 = Fn11547(m, l0, l1)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	if eB&1 != 0 {
		goto br
	}
	ca = b9
	goto F
V:
	Fn11207(m, l0)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	b = l4
	goto b
am:
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = dZ + 1
	d0 = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = d0 | 8
	d1 = m.G0
	B = d1 - 16
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B))) = l1
	d2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if d2&64 != 0 {
		goto bw
	}
	bV = 262
bx:
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d3 = *(*int32)(unsafe.Add(a, uint32(bW)+212))
	bX = 0
	Fn10032(m, d3, l0, bW, c+112, 1, B, bX, bX)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	m.G0 = B + 16
	d5 = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = d5 & -9
	d6 = Fn11659(m, c+112)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	if d6 == 0 {
		goto by
	}
	Fn11796(m, c+112)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	if 16 <= r {
		goto bz
	}
	if 0 <= r {
		goto n
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aR == 0 {
		goto n
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b1 == 0 {
		goto bA
	}
	aS = b1
bB:
	aT = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	el = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(aT+(el|aS)<<2)))
	if b2 == -1 {
		goto bC
	}
	aU = b2 + aT
	b3 = *(*int32)(unsafe.Add(a, uint32(aU)+20))
	if b3 == l1 {
		aW = aU
		goto W
	}
	X = aU
	Y = b3
bD:
	em = *(*int32)(unsafe.Add(a, uint32(X)+16))
	if em != aS {
		goto y
	}
	if Y == 0 {
		goto y
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	en = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b4 != en {
		goto y
	}
	eo = Fn27942(m, Y+16, l1+16, b4)
	a = m.M
	if eo == 0 {
		aW = X
		goto W
	}
y:
	b5 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if b5 == -1 {
		goto bE
	}
	aV = b5 + aT
	b6 = *(*int32)(unsafe.Add(a, uint32(aV)+20))
	if b6 != l1 {
		X = aV
		Y = b6
		goto bD
	}
	aW = aV
W:
	x = aW
X:
	if x == 0 {
		goto n
	}
	aX = *(*int32)(unsafe.Add(a, uint32(x)))
	ep = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = b7
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = ep
	*(*int32)(unsafe.Add(a, uint32(l4))) = aX
	if b7&65280 != 0 {
		goto bF
	}
bG:
	er = *(*int32)(unsafe.Add(a, uint32(l0)))
	b8 = er - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = b8
	if b8 == 0 {
		goto T
	}
	es = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if es&-1008 == 0 {
		goto V
	}
	b = l4
	goto b
bw:
	bV = 6
	goto bx
by:
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	bY = d8 - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = bY
	if bY == 0 {
		goto bH
	}
	ea = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ea&-1008 != 0 {
		goto Y
	}
	Fn11207(m, l0)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
Y:
	Fn11796(m, c+112)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	b = 25636024
	goto b
bH:
	Fn11591(m, l0)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	goto Y
n:
	et = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	eu = *(*int32)(unsafe.Add(a, uint32(et)+200))
	if eu == 0 {
		goto s
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ev&1 != 0 {
		goto s
	}
	C = s
	goto U
bz:
	W = l0 + r
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(W)+8)))
	if ee == 0 {
		goto n
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(W)))
	ef = *(*int32)(unsafe.Add(a, uint32(W)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(W)+8))
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = bZ
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = ef
	*(*int32)(unsafe.Add(a, uint32(l4))) = aQ
	if bZ&65280 != 0 {
		goto bI
	}
bJ:
	eh = *(*int32)(unsafe.Add(a, uint32(l0)))
	b0 = eh - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = b0
	if b0 == 0 {
		goto T
	}
	ei = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ei&-1008 == 0 {
		goto V
	}
	b = l4
	goto b
bI:
	eg = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eg + 1
	goto bJ
bA:
	ej = Fn11765(m, l1)
	a = m.M
	ek = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aS = ek
	goto bB
bC:
	x = 0
	goto X
bE:
	x = 0
	goto X
bF:
	eq = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = eq + 1
	goto bG
bt:
	eJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+200))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+4))
	eM = Fn10101(m, q, D, int32(uint32(eL)>>31), 1)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	goto bu
bv:
	Fn11591(m, l0)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	b = D
	goto b
C:
	a2 = 25636024
	if l2 == 3 {
		k = a2
		goto f
	}
	if E != 0 {
		goto bK
	}
	fa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = fb
	Fn11863(m, 2, 9032131, c)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	k = a2
	goto f
ag:
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+12)))
	if eV&4 == 0 {
		goto C
	}
	goto ah
ai:
	k = 25636024
	goto f
q:
	e5 = Fn11550(m, F, l1, l2, l3, l4)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	k = e5
	goto f
aj:
	eZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+212))
	if e0 != 0 {
		goto bL
	}
	ch = 1
bM:
	Z = ch
	goto ak
bL:
	ch = 8
	goto bM
bK:
	e7 = *(*int32)(unsafe.Add(a, uint32(E)+20))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e8
	Fn11869(m, 0, 8656385, c+16)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	k = a2
	goto f
al:
	Fn11591(m, l0)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	b = k
	goto b
}
func Fn11923(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bG, b, bH, bI, u, bJ, bK, bL, ao, bM, bN, bO, bP, bQ, bR, bS int32
	var bT, bU, bV, bW, bX, bY, bZ, b0, d, K, ap, aq, v, b1, b2, ar int32
	var b3, as, at, w, j, au, L, b4, av, aw, N, b5, ax, x, b6, O int32
	var b7, b8, b9, ca, cb, ay, P, cc, cd, az, ce, cf, cg, ch, ci, aA int32
	var aB, cj, aC, aD, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, Q, aE int32
	var cu, cv, cw, cx, cy, cz, cA, cB, cC, R, cD, cE, cF, cG, cH, cI int32
	var cJ, cK, cL, cM, cN, cO, S, cP, cQ, cR, cS, cT, aF, cU, cV, aG int32
	var aH, T, cW, cX, U, cY, cZ, c0, c1, c2, c3, k, c4, c5, c6, c7 int32
	var c8, e, aI, V, aJ, W, c9, aK, da, db, y, aL, z, aM, aN, X int32
	var f, dc, aO, dd, aP, aQ, Y, Z, aR, aS, aa, g, ab, l, aT, ac int32
	var aU, aV, A, B, aW, aX, de, C, df, dg, aY, dh, aZ, D, a0, a1 int32
	var ad, a2, a3, E, di, a4, dj, a5, a6, dk, a7, dl, ae, a8, af, dm int32
	var ag, dn, a9, do, ba, bb, n, bc, bd, dp, F, be, bf, bg, ah, bh int32
	var bi, dq, G, bj, h, dr, ds, bk, dt, bl, bm, bn, H, du, dv, bo int32
	var dw, bp, bq, dx, br, I, dy, dz, bs, dA, bt, bu, dB, ai, i, dC int32
	var aj, bv, bw, bx, dD, o, by, ak, bz, al, dE, bA, dF, dG, p, bB int32
	var am, bC, an, dH, bD, bE, dI, J, dJ, dK, dL, dM, dN, dO, dP, bF int32
	var c int32
	var q, r, s, t, dQ, dR, dS, dT, dU, dV int64
	_, _, _, _, _, _, _ = bT, cs, cB, cN, cR, c1, dO
	bG = m.G0
	b = bG - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bH = Fn11927(m, l1, b+100)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	switch bH {
	case 0:
		goto r
	case 1:
		goto s
	default:
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if u != 0 {
		goto t
	}
u:
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b))) = bQ + 16
	Fn11919(m, 3, 8753829, b)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bT = Fn11311(m, l0+16444, bS)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	c = -1
b:
	m.G0 = b + 144
	return c
c:
	bF = 0
	*(*int32)(unsafe.Add(a, _consts[76])) = bF
	c = bF
	goto b
j:
	dL = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dL + 16
	Fn11919(m, 3, 8753829, b+48)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	dN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dO = Fn11311(m, l0+16444, dN)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	goto c
e:
	dJ = Fn11928(m, l0, l1, J)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	if dJ != -1 {
		goto c
	}
	goto j
r:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 1023 < p {
		goto k
	}
	bB = l0 + 8
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bC = bB + am<<2
	if am != 0 {
		goto v
	}
l:
	*(*int32)(unsafe.Add(a, uint32(bC))) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = am + 1
k:
	bE = 0
	dI = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[77])))
	if p <= dI {
		c = bE
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[77]))) = p
	c = bE
	goto b
s:
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if bV == 27 {
		goto w
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+45)))
	if bY == 1 {
		goto x
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 1023 < d {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if K == 0 {
		goto f
	}
	ap = l0 + 8
	aq = ap + K<<2
	v = ap
y:
	b1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if d == b1 {
		goto z
	}
	ar = v + 4
	if uint32(ar) < uint32(aq) {
		v = ar
		goto y
	}
f:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[77])))
	if b3 == d {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, _consts[76])) = l1
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+208))
	if b6 != 3 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+204))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if b7|32 != 112 {
		goto d
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(O)+1)))
	if b8|32 != 104 {
		goto d
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(O)+2)))
	if b9|32 != 112 {
		goto d
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if ca == 0 {
		goto d
	}
	ay = 0
	P = l0 + 16432
C:
	cc = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	cd = *(*int32)(unsafe.Add(a, uint32(cc<<2)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, _consts[47])) = cd
	az = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = az
	*(*int64)(unsafe.Add(a, _consts[80])) = 0
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	*(*int32)(unsafe.Add(a, _consts[81])) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	*(*int32)(unsafe.Add(a, _consts[82])) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	*(*int32)(unsafe.Add(a, _consts[83])) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	*(*int32)(unsafe.Add(a, _consts[84])) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	*(*int32)(unsafe.Add(a, _consts[48])) = ci + 16
	aA = l1 + 108
	aB = Fn11250(m, aA, 8808652, 12)
	a = m.M
	if aB != 0 {
		goto D
	}
	aC = az
E:
	*(*int32)(unsafe.Add(a, _consts[85])) = aC
	aD = Fn11250(m, aA, 8655674, 13)
	a = m.M
	if aD != 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, _consts[86])) = 200
	cm = Fn8930(m)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if cm == -1 {
		goto H
	}
	aE = 0
	*(*uint8)(unsafe.Add(a, _consts[87])) = uint8(aE)
	cu = *(*int32)(unsafe.Add(a, uint32(P)))
	if cu == aE {
		goto m
	}
	cv = Fn11929(m, l0)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if cv != 0 {
		goto m
	}
	Fn8931(m)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cy + 16
	Fn11919(m, 3, 8753829, b+96)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cB = Fn11311(m, l0+16444, cA)
	a = m.M
	cC = m.ExcPending
	if cC == 0 {
		r = 0
		*(*int64)(unsafe.Add(a, _consts[88])) = r
		R = 0
		*(*uint8)(unsafe.Add(a, _consts[89])) = uint8(R)
		*(*int32)(unsafe.Add(a, _consts[90])) = R
		*(*int64)(unsafe.Add(a, _consts[91])) = r
		*(*int64)(unsafe.Add(a, _consts[92])) = r
		*(*int64)(unsafe.Add(a, _consts[93])) = r
		*(*int64)(unsafe.Add(a, _consts[94])) = r
		*(*int32)(unsafe.Add(a, _consts[76])) = R
		c = 0
		goto b
	}
a:
	return 0
t:
	bJ = Fn27948(m, u, 23238640)
	a = m.M
	if bJ != 0 {
		goto n
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+21)))
	if bK != 17 {
		goto n
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ao = 16
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bL + ao
	Fn11919(m, 3, 8653691, b+ao)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
I:
	Fn9438(m, u)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto u
n:
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bN + 16
	Fn11919(m, 2, 9232192, b+32)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto I
w:
	bW = Fn11928(m, l0, l1, 501)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	c = bW
	goto b
x:
	bZ = Fn11928(m, l0, l1, 413)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	c = bZ
	goto b
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = K - 1
	b2 = *(*int32)(unsafe.Add(a, uint32(aq-4)))
	*(*int32)(unsafe.Add(a, uint32(v))) = b2
	goto f
A:
	if d <= 0 {
		x = d
		goto g
	}
	as = l0 + 4108
	at = l0 + 8
	w = d
J:
	j = w - 1
	if 1024 < uint32(w) {
		goto o
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if au != 0 {
		goto K
	}
L:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[95])))
	if aw == 0 {
		goto o
	}
	N = as
M:
	b5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if b5 == j {
		x = j
		goto g
	}
	ax = N + 4
	if uint32(ax) < uint32(as+aw<<2) {
		N = ax
		goto M
	}
o:
	if 1 < w {
		w = j
		goto J
	}
	x = 0
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[77]))) = x
	goto B
K:
	L = at
N:
	b4 = *(*int32)(unsafe.Add(a, uint32(L)))
	if b4 == j {
		x = j
		goto g
	}
	av = L + 4
	if uint32(av) < uint32(at+au<<2) {
		L = av
		goto N
	}
	goto L
h:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if 5 < uint32(aG) {
		goto p
	}
	if int32(1)<<(uint(aG)%32)&49 == 0 {
		goto p
	}
	J = 405
	goto e
d:
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[96])))
	if cb == 0 {
		goto h
	}
	ay = 1
	P = l0 + 16432
	goto C
D:
	cj = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = cj + 16
	goto E
F:
	ck = *(*int32)(unsafe.Add(a, uint32(aD)))
	Fn8946(m, ck+16)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto G
H:
	Fn8931(m)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cp + 16
	Fn11919(m, 3, 8753829, b - -64)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cs = Fn11311(m, l0+16444, cr)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	q = 0
	*(*int64)(unsafe.Add(a, _consts[88])) = q
	Q = 0
	*(*uint8)(unsafe.Add(a, _consts[89])) = uint8(Q)
	*(*int32)(unsafe.Add(a, _consts[90])) = Q
	*(*int64)(unsafe.Add(a, _consts[91])) = q
	*(*int64)(unsafe.Add(a, _consts[92])) = q
	*(*int64)(unsafe.Add(a, _consts[93])) = q
	*(*int64)(unsafe.Add(a, _consts[94])) = q
	*(*int32)(unsafe.Add(a, _consts[76])) = Q
	c = -1
	goto b
m:
	if ay == 0 {
		goto O
	}
	cP = *(*int32)(unsafe.Add(a, uint32(P)))
	if cP == 0 {
		goto h
	}
	cQ = 0
	*(*uint8)(unsafe.Add(a, _consts[97])) = uint8(cQ)
	cR = 25634204
	cS = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, _consts[99])) = cS
	*(*int32)(unsafe.Add(a, _consts[98])) = 8678
	Fn8931(m)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	t = 0
	*(*int64)(unsafe.Add(a, _consts[88])) = t
	aF = 0
	*(*uint8)(unsafe.Add(a, _consts[89])) = uint8(aF)
	*(*int32)(unsafe.Add(a, _consts[90])) = aF
	cU = 1
	*(*uint8)(unsafe.Add(a, _consts[97])) = uint8(cU)
	*(*int64)(unsafe.Add(a, _consts[91])) = t
	*(*int64)(unsafe.Add(a, _consts[92])) = t
	*(*int64)(unsafe.Add(a, _consts[93])) = t
	*(*int64)(unsafe.Add(a, _consts[94])) = t
	cV = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[98])) = cV
	goto h
O:
	cD = Fn11930(m, l0, l1)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if cD != 0 {
		goto P
	}
Q:
	cH = *(*int32)(unsafe.Add(a, _consts[86]))
	if cH == 304 {
		goto R
	}
S:
	Fn8931(m)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cK + 16
	Fn11919(m, 3, 8753829, b+80)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cN = Fn11311(m, l0+16444, cM)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	s = 0
	*(*int64)(unsafe.Add(a, _consts[88])) = s
	S = 0
	*(*uint8)(unsafe.Add(a, _consts[89])) = uint8(S)
	*(*int32)(unsafe.Add(a, _consts[90])) = S
	*(*int64)(unsafe.Add(a, _consts[91])) = s
	*(*int64)(unsafe.Add(a, _consts[92])) = s
	*(*int64)(unsafe.Add(a, _consts[93])) = s
	*(*int64)(unsafe.Add(a, _consts[94])) = s
	*(*int32)(unsafe.Add(a, _consts[76])) = S
	c = 0
	goto b
P:
	cF = Fn11928(m, l0, l1, 500)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if cF != -1 {
		goto c
	}
	goto Q
R:
	cI = 0
	*(*uint8)(unsafe.Add(a, _consts[97])) = uint8(cI)
	goto S
p:
	aH = 404
	T = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if T == 0 {
		J = aH
		goto e
	}
	cW = Fn27955(m, T)
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cW != cX {
		goto T
	}
	U = Fn12033(m, T, 67108864, 0)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	if U < 0 {
		J = aH
		goto e
	}
	cZ = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+360)) = uint8(cZ)
	*(*int64)(unsafe.Add(a, uint32(l1)+364)) = 0
	c0 = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if c0 != 2 {
		goto U
	}
	c1 = Fn12021(m, U)
	a = m.M
V:
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	c2 = *(*int32)(unsafe.Add(a, uint32(l1)+204))
	c3 = *(*int32)(unsafe.Add(a, uint32(l1)+208))
	k = Fn11249(m, l0+16488, c2, c3)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	Fn11911(m, b+104, c5, 200, 1)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if c7 != 0 {
		goto W
	}
	Fn11931(m, l1, 500, 0)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	goto j
T:
	J = 400
	goto e
U:
	*(*int32)(unsafe.Add(a, uint32(l1)+372)) = U
	goto V
W:
	Fn11912(m, b+104, 1, 0)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if k != 0 {
		goto X
	}
	if e == 0 {
		goto Y
	}
	dl = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ae = dl
	a8 = e
Z:
	af = ae + 16
	dm = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if uint32(af) < uint32(dm) {
		ba = ae
		bb = af
		n = a8
		goto aa
	}
	ag = af
ab:
	Fn11737(m, b+104, ag)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	do = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	ba = do
	bb = ag
	n = a9
aa:
	bc = 0
	bd = ba + n
	dU = *(*int64)(unsafe.Add(a, _consts[100]))
	*(*int64)(unsafe.Add(a, uint32(bd)+24)) = dU
	dV = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(bd)+16)) = dV
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bb
	dp = *(*int32)(unsafe.Add(a, uint32(l1)+264))
	*(*uint8)(unsafe.Add(a, uint32(b)+143)) = uint8(bc)
	F = dp
	be = bc
	bf = b + 143
ac:
	bg = 1
	ah = bf - bg
	bh = 10
	bi = base.I32_div_u_s(F, bh)
	dq = F - bi*bh | 48
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(dq)
	G = be + bg
	if 9 < uint32(F) {
		F = bi
		be = G
		bf = ah
		goto ac
	}
	bj = *(*int32)(unsafe.Add(a, uint32(n)+12))
	h = bj + G
	dr = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if uint32(dr) <= uint32(h) {
		goto ad
	}
	bl = bj
	bm = n
ae:
	if G != 0 {
		goto af
	}
ag:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = h
	H = h + 2
	du = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if uint32(du) <= uint32(H) {
		goto ah
	}
	bp = bn
	bq = h
ai:
	dx = 2573
	*(*uint16)(unsafe.Add(a, uint32(bp+bq)+16)) = uint16(dx)
	br = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = H
	I = h + 4
	dy = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if uint32(dy) <= uint32(I) {
		goto aj
	}
	bt = H
	bu = br
ak:
	dB = 2573
	*(*uint16)(unsafe.Add(a, uint32(bt+bu)+16)) = uint16(dB)
	ai = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = I
	i = Fn9436(m, 20)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ai + 16
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	aj = i
al:
	bv = *(*int32)(unsafe.Add(a, uint32(aj)))
	if bv != 0 {
		aj = bv
		goto al
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+368))
	if bw != 0 {
		goto am
	}
	bx = l1 + 364
an:
	*(*int32)(unsafe.Add(a, uint32(bx))) = i
	*(*int32)(unsafe.Add(a, uint32(l1)+368)) = aj
	Fn11931(m, l1, 200, 0)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 1023 < o {
		goto q
	}
	by = l0 + 4108
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[95])))
	bz = by + ak<<2
	if ak != 0 {
		goto ao
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(bz))) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[95]))) = ak + 1
q:
	dF = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[77])))
	if o <= dF {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[77]))) = o
	goto c
X:
	if e == 0 {
		goto aq
	}
	aI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	V = aI + 14
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if uint32(V) < uint32(aJ) {
		y = V
		aL = aI
		z = e
		aM = aJ
		goto ar
	}
	W = V
as:
	Fn11737(m, b+104, W)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+104))
	da = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	db = *(*int32)(unsafe.Add(a, uint32(b)+108))
	y = W
	aL = da
	z = aK
	aM = db
ar:
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = y
	aN = aL + z
	dQ = *(*int64)(unsafe.Add(a, _consts[102]))
	*(*int64)(unsafe.Add(a, uint32(aN)+22)) = dQ
	dR = *(*int64)(unsafe.Add(a, _consts[103]))
	*(*int64)(unsafe.Add(a, uint32(aN)+16)) = dR
	X = Fn27955(m, k)
	a = m.M
	f = X + y
	if uint32(aM) <= uint32(f) {
		goto at
	}
	aP = y
	aQ = z
au:
	if X != 0 {
		goto av
	}
aw:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = f
	Z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aR = 9212259
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if aS == 0 {
		goto ax
	}
	aa = k + 1
	g = aR
	ab = 4
	l = aS
ay:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if l != aT {
		A = g
		B = l
		goto i
	}
	if aT == 0 {
		A = g
		B = l
		goto i
	}
	if ab == 0 {
		A = g
		B = l
		goto i
	}
	ac = 1
	aU = g + ac
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if aV != 0 {
		aa = aa + ac
		g = aU
		ab = ab - ac
		l = aV
		goto ay
	}
	A = aU
	B = 0
i:
	aW = A
	aX = B
az:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if aX-de != 0 {
		goto aA
	}
	C = f + 15
	if uint32(Z) <= uint32(C) {
		goto aB
	}
	aZ = f
	D = Y
	a0 = Z
aC:
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = C
	a1 = aZ + D
	dS = *(*int64)(unsafe.Add(a, _consts[104]))
	*(*int64)(unsafe.Add(a, uint32(a1)+23)) = dS
	dT = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, uint32(a1)+16)) = dT
	ad = C
	a2 = D
	a3 = a0
aD:
	E = ad + 2
	if uint32(a3) <= uint32(E) {
		goto aE
	}
	a5 = a2
	a6 = ad
aF:
	dk = 2573
	*(*uint16)(unsafe.Add(a, uint32(a6+a5)+16)) = uint16(dk)
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = E
	ae = E
	a8 = a7
	goto Z
aq:
	W = 14
	goto as
at:
	Fn11737(m, b+104, f)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+104))
	dd = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	aP = dd
	aQ = aO
	goto au
av:
	base.MemoryCopy(m, aP+aQ+16, k, X)
	goto aw
ax:
	aW = aR
	aX = 0
	goto az
aA:
	ad = f
	a2 = Y
	a3 = Z
	goto aD
aB:
	Fn11737(m, b+104, C)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+104))
	dh = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	aZ = dh
	D = aY
	a0 = dg
	goto aC
aE:
	Fn11737(m, b+104, E)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	dj = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	a5 = a4
	a6 = dj
	goto aF
Y:
	ag = 16
	goto ab
ad:
	Fn11737(m, b+104, h)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+104))
	dt = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	bl = dt
	bm = bk
	goto ae
af:
	base.MemoryCopy(m, bl+bm+16, ah, G)
	goto ag
ah:
	Fn11737(m, b+104, H)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+104))
	dw = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	bp = bo
	bq = dw
	goto ai
aj:
	Fn11737(m, b+104, I)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+104))
	dA = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	bt = dA
	bu = bs
	goto ak
am:
	bx = bw
	goto an
ao:
	al = by
aG:
	dE = *(*int32)(unsafe.Add(a, uint32(al)))
	if dE == o {
		goto q
	}
	bA = al + 4
	if uint32(bA) < uint32(bz) {
		al = bA
		goto aG
	}
	goto ap
v:
	an = bB
aH:
	dH = *(*int32)(unsafe.Add(a, uint32(an)))
	if dH == p {
		goto k
	}
	bD = an + 4
	if uint32(bD) < uint32(bC) {
		an = bD
		goto aH
	}
	goto l
	goto l
}
func Fn12256(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var s, w, g, bL, aC, Q, bM, bN, bO, bP, R, S, bQ, bR, aD, Y int32
	var aE, aF, aG, Z, aH, E, aI, bS, aJ, bT, bU, aK, aa, aL, aM, T int32
	var bV, bW, aN, b, e, t, F, aO, ab, bX, bY, x, bZ, G, ac, b0 int32
	var b1, b2, ad, b3, aP, b4, aQ, aR, ae, b5, af, b6, b7, aS, aT, b8 int32
	var i, b9, aU, ca, cb, cc, aV, cd, ce, aW, aX, ag, cf, ah, cg, ch int32
	var ci, aY, aZ, cj, a0, a1, j, k, ck, a2, cl, cm, cn, a3, co, cp int32
	var a4, a5, ai, cq, aj, cr, cs, a6, a7, ct, a8, cu, a9, cv, cw, H int32
	var ba, cx, cy, cz, bb, cA, cB, bc, bd, ak, cC, al, cD, cE, be, bf int32
	var cF, y, d, cG, cH, cI, bg, cJ, I, cK, bh, cL, cM, cN, bi, cO int32
	var cP, bj, bk, am, cQ, an, cR, cS, bl, bm, cT, bn, cU, cV, J, ao int32
	var cW, cX, cY, ap, cZ, c0, bo, bp, aq, c1, ar, c2, c3, bq, br, f int32
	var z, c4, as, at, au, K, c5, c6, c7, c8, U, V, bs, c9, da, L int32
	var bt, db, dc, dd, bu, de, df, bv, bw, av, dg, aw, dh, di, bx, by int32
	var dj, l, ax, dk, dl, dm, A, dn, do, dp, N, dq, bz, W, dr, o int32
	var ds, O, dt, du, dv, dw, bA, bB, ay, dx, bC, dy, dz, az, dA, dB int32
	var bD, dC, dD, dE, dF, dG, dH, X, p, bE, bF, bG, u, v, B, C int32
	var D, q, r, dI, h, n, dJ, P, dK, dL, dM, dN, dO, dP, bH, bI int32
	var aA, dQ, aB, dR, dS, bJ, bK, dT, c int32
	_ = c4
	s = 0
	w = m.G0
	g = w + -64
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = l2
	if l2 == s {
		c = s
		goto b
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+362)))
	if bL&8 != 0 {
		goto x
	}
	aC = 20
y:
	if aC <= l6 {
		goto z
	}
	if l3 == 0 {
		goto e
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+72)))
	if bN&8 != 0 {
		goto A
	}
	if l7 == 0 {
		goto e
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	S = *(*int32)(unsafe.Add(a, uint32(R)+64))
	if S != 0 {
		goto B
	}
C:
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	aD = *(*int32)(unsafe.Add(a, uint32(R)+36))
	if S != 0 {
		goto D
	}
	Y = l0 + 468
E:
	aE = -1
	aF = *(*int32)(unsafe.Add(a, uint32(Y)))
	aG = aF + bP
	if uint32(aG) < uint32(aF) {
		goto F
	}
	Z = aG
G:
	aH = Z + 20
	if uint32(aH) < uint32(Z) {
		goto H
	}
	E = aH
I:
	*(*int32)(unsafe.Add(a, uint32(Y))) = E
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+480))
	if aI == 0 {
		goto e
	}
	if uint32(E) < 1000001 {
		goto e
	}
	if E != -1 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 9340168
	T = 0
	Fn12326(m, l0, 1, 114, 3, T, T, T, T, 8580213, w+-32)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	c = s
b:
	m.G0 = g - -64
	return c
x:
	aC = 40
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = 8935055
	Q = 0
	Fn12326(m, l0, 1, 114, 3, Q, Q, Q, Q, 8580213, w+-16)
	a = m.M
	bM = m.ExcPending
	if bM == 0 {
		c = s
		goto b
	}
a:
	return 0
e:
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if 1 < bW {
		c = s
		goto b
	}
	aN = l6 + 1
	b = 0
	e = s
L:
	t = *(*int32)(unsafe.Add(a, uint32(g)+60))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if F != 38 {
		goto M
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if cv == 35 {
		goto N
	}
	if b <= 0 {
		l = b
		goto h
	}
	da = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(da-L) < uint32(b) {
		goto O
	}
	dc = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(b) < uint32(dc-L) {
		goto P
	}
	if uint32(L^2147483647) <= uint32(b) {
		goto Q
	}
	df = *(*int32)(unsafe.Add(a, uint32(l1)))
	bv = 240
	bw = (b + L) << 1
	if uint32(bw) <= uint32(bv) {
		goto R
	}
	av = bw
S:
	dg = *(*int32)(unsafe.Add(a, _consts[106]))
	aw = m.T0[dg].(func(*base.Module, int32, int32) int32)(m, df, av)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	if aw == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(l1))) = aw
	di = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bx = di
	by = aw
U:
	if b != 0 {
		goto V
	}
W:
	dj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dj + b
X:
	l = 0
h:
	ax = Fn12265(m, l0, w+-4)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	if ax == 0 {
		goto Y
	}
	A = Fn12266(m, l0, ax, 1)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	do = *(*int32)(unsafe.Add(a, _consts[107]))
	m.T0[do].(func(*base.Module, int32))(m, ax)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	if A == 0 {
		goto Z
	}
	N = *(*int32)(unsafe.Add(a, uint32(A)+40))
	dq = *(*int32)(unsafe.Add(a, uint32(A)+48))
	if dq == 6 {
		goto aa
	}
	if N == 0 {
		goto ab
	}
	if l3 == 0 {
		goto ac
	}
	dE = *(*int32)(unsafe.Add(a, uint32(l3)+72))
	*(*int32)(unsafe.Add(a, uint32(l3)+72)) = dE | 8
	dF = Fn12256(m, l0, l1, N, A, l4, l5, aN, l7)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	dH = *(*int32)(unsafe.Add(a, uint32(l3)+72))
	*(*int32)(unsafe.Add(a, uint32(l3)+72)) = dH & -9
	q = l
	r = dF | e
f:
	dI = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if dI < 2 {
		b = q
		e = r
		goto L
	}
	h = q
	n = r
o:
	if h <= 0 {
		c = n
		goto b
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(dJ-P) < uint32(h) {
		goto ad
	}
	dL = *(*int32)(unsafe.Add(a, uint32(g)+60))
	dM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(h) < uint32(dM-P) {
		goto ae
	}
	if uint32(P^2147483647) <= uint32(h) {
		goto af
	}
	dP = *(*int32)(unsafe.Add(a, uint32(l1)))
	bH = 240
	bI = (P + h) << 1
	if uint32(bI) <= uint32(bH) {
		goto ag
	}
	aA = bI
ah:
	dQ = *(*int32)(unsafe.Add(a, _consts[106]))
	aB = m.T0[dQ].(func(*base.Module, int32, int32) int32)(m, dP, aA)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	if aB == 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(l1))) = aB
	dS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bJ = dS
	bK = aB
aj:
	if h != 0 {
		goto ak
	}
al:
	dT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dT + h
	c = n
	goto b
A:
	Fn12329(m, l0, 89, 0)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	c = s
	goto b
B:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(S)+72)))
	if bQ&2 != 0 {
		goto e
	}
	goto C
D:
	Y = S + 76
	goto E
F:
	Z = aE
	goto G
H:
	E = aE
	goto I
J:
	bS = base.I32_div_u_s(E, aI)
	aJ = -1
	bT = *(*int32)(unsafe.Add(a, uint32(R)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(R)+12))
	aK = aD + (bT - bU)
	if uint32(aK) < uint32(aD) {
		goto am
	}
	aa = aK
an:
	aL = aa + bR
	if uint32(aL) < uint32(aa) {
		goto ao
	}
	aM = aL
ap:
	if uint32(bS) <= uint32(aM) {
		goto e
	}
	goto K
am:
	aa = aJ
	goto an
ao:
	aM = aJ
	goto ap
g:
	*(*int32)(unsafe.Add(a, uint32(l5))) = C
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = t + 1
	q = B
	r = D
	goto f
p:
	B = 0
	C = x
	D = 1
	goto g
d:
	B = u
	C = v
	D = e
	goto g
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 114
	u = j
	v = bG
	goto d
M:
	if F == 0 {
		goto aq
	}
	if l3 == 0 {
		goto r
	}
	if F != 60 {
		goto r
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(g))) = aO
	ab = 0
	Fn12326(m, l0, 1, 38, 3, aO, ab, ab, ab, 9307154, g)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	h = b
	n = e
	goto o
aq:
	h = b
	n = e
	goto o
r:
	if !(uint32(F) <= 32) {
		u = b + 1
		v = 0
		goto d
	}
	if l4 == 0 {
		goto s
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l5)))
	if bY == 0 {
		goto s
	}
	x = 1
	if b <= 0 {
		B = b
		C = x
		D = x
		goto g
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(bZ-G) < uint32(b) {
		goto ar
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(b) < uint32(b1-G) {
		goto as
	}
	if uint32(b) < uint32(G^2147483647) {
		goto at
	}
	ad = 0
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if b3 == ad {
		aP = ad
		goto t
	}
	B = ad
	C = x
	D = 1
	goto g
s:
	if F != 32 {
		goto au
	}
	a9 = 1
	u = b + a9
	v = a9
	goto d
u:
	if b != 0 {
		goto av
	}
aw:
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = b8 + b
	goto p
at:
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = 240
	aR = (b + G) << 1
	if uint32(aR) <= uint32(aQ) {
		goto ax
	}
	ae = aR
ay:
	b5 = *(*int32)(unsafe.Add(a, _consts[106]))
	af = m.T0[b5].(func(*base.Module, int32, int32) int32)(m, b4, ae)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if af == 0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(l1))) = af
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aS = b7
	aT = af
	goto u
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 114
	B = aP
	C = x
	D = 1
	goto g
ar:
	ac = 0
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if b0 == ac {
		aP = ac
		goto t
	}
	B = ac
	C = x
	D = 1
	goto g
as:
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = G
	aT = b2
	goto u
ax:
	ae = aQ
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 2
	goto p
av:
	base.MemoryCopy(m, aS+aT, t-b, b)
	goto aw
au:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if b <= 0 {
		j = b
		k = i
		goto i
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(b9-i) < uint32(b) {
		goto aA
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(b) < uint32(cb-i) {
		goto aB
	}
	if uint32(i^2147483647) <= uint32(b) {
		goto aC
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = 240
	aX = (b + i) << 1
	if uint32(aX) <= uint32(aW) {
		goto aD
	}
	ag = aX
aE:
	cf = *(*int32)(unsafe.Add(a, _consts[106]))
	ah = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, ce, ag)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if ah == 0 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	ci = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aY = ci
	aZ = ah
aG:
	if b != 0 {
		goto aH
	}
aI:
	cj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a0 = cj + b
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = a0
	a1 = a0
aJ:
	j = 0
	k = a1
i:
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if k == ck {
		goto aK
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 2 <= uint32(cm-k) {
		goto aL
	}
	if k&-2 == 2147483646 {
		goto aM
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = 240
	a5 = k<<1 + 2
	if uint32(a5) <= uint32(a4) {
		goto aN
	}
	ai = a5
aO:
	cq = *(*int32)(unsafe.Add(a, _consts[106]))
	aj = m.T0[cq].(func(*base.Module, int32, int32) int32)(m, cp, ai)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if aj == 0 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(l1))) = aj
	cs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a6 = cs
	a7 = aj
aQ:
	ct = 32
	*(*uint8)(unsafe.Add(a, uint32(a6+a7))) = uint8(ct)
	a8 = 1
	cu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cu + a8
	u = j
	v = a8
	goto d
aA:
	aU = 0
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ca != 0 {
		j = aU
		k = i
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 114
	j = aU
	k = i
	goto i
aB:
	cc = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = i
	aZ = cc
	goto aG
aC:
	aV = 0
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if cd != 0 {
		j = aV
		k = i
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 114
	j = aV
	k = i
	goto i
aD:
	ag = aW
	goto aE
aF:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 2
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a1 = ch
	goto aJ
aH:
	base.MemoryCopy(m, aY+aZ, t-b, b)
	goto aI
aK:
	a2 = 1
	cl = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if cl != 0 {
		u = j
		v = a2
		goto d
	}
	bG = a2
	goto q
aL:
	cn = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = k
	a7 = cn
	goto aQ
aM:
	a3 = 1
	co = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if co == 0 {
		bG = a3
		goto q
	}
	u = j
	v = a3
	goto d
aN:
	ai = a4
	goto aO
aP:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 2
	u = j
	v = 1
	goto d
v:
	*(*int32)(unsafe.Add(a, uint32(l5))) = bE
	q = y
	r = bF
	goto f
c:
	bE = p
	bF = e
	goto v
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 114
	p = X
	goto c
N:
	if b <= 0 {
		y = b
		goto j
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(cw-H) < uint32(b) {
		goto aR
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(b) < uint32(cy-H) {
		goto aS
	}
	if uint32(H^2147483647) <= uint32(b) {
		goto aT
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l1)))
	bc = 240
	bd = (b + H) << 1
	if uint32(bd) <= uint32(bc) {
		goto aU
	}
	ak = bd
aV:
	cC = *(*int32)(unsafe.Add(a, _consts[106]))
	al = m.T0[cC].(func(*base.Module, int32, int32) int32)(m, cB, ak)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if al == 0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = al
	cE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	be = cE
	bf = al
aX:
	if b != 0 {
		goto aY
	}
aZ:
	cF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cF + b
a0:
	y = 0
j:
	d = Fn12264(m, l0, w+-4)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if d != 32 {
		goto a1
	}
	if l4 != 0 {
		goto a2
	}
a3:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if I == cK {
		goto a4
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 2 <= uint32(cM-I) {
		goto a5
	}
	if I&-2 == 2147483646 {
		goto a6
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l1)))
	bj = 240
	bk = I<<1 + 2
	if uint32(bk) <= uint32(bj) {
		goto a7
	}
	am = bk
a8:
	cQ = *(*int32)(unsafe.Add(a, _consts[106]))
	an = m.T0[cQ].(func(*base.Module, int32, int32) int32)(m, cP, am)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	if an == 0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = an
	cS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bl = an
	bm = cS
ba:
	cT = 32
	*(*uint8)(unsafe.Add(a, uint32(bl+bm))) = uint8(cT)
	bn = 1
	cU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cU + bn
	p = bn
	goto c
aR:
	ba = 0
	cx = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if cx != 0 {
		y = ba
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 114
	y = ba
	goto j
aS:
	cz = *(*int32)(unsafe.Add(a, uint32(l1)))
	be = H
	bf = cz
	goto aX
aT:
	bb = 0
	cA = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if cA != 0 {
		y = bb
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 114
	y = bb
	goto j
aU:
	ak = bc
	goto aV
aW:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 2
	goto a0
aY:
	base.MemoryCopy(m, be+bf, t-b, b)
	goto aZ
bb:
	cV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(cV-J) <= 3 {
		goto bc
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 5 <= uint32(cX-J) {
		goto bd
	}
	if 2147483643 <= J {
		goto be
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bo = 240
	bp = J<<1 + 8
	if uint32(bp) <= uint32(bo) {
		goto bf
	}
	aq = bp
bg:
	c1 = *(*int32)(unsafe.Add(a, _consts[106]))
	ar = m.T0[c1].(func(*base.Module, int32, int32) int32)(m, c0, aq)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	if ar == 0 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(l1))) = ar
	c3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bq = c3
	br = ar
bi:
	f = bq + br
	if uint32(d) <= 127 {
		goto bj
	}
	z = 0
	if f == z {
		U = z
		goto m
	}
	if d < 0 {
		U = z
		goto m
	}
	if 128 <= uint32(d) {
		goto bk
	}
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(d)
	U = 1
m:
	V = U
n:
	bs = V
bl:
	c9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bs + c9
bm:
	p = 0
	goto c
a1:
	if d != 0 {
		goto bb
	}
	if l3 != 0 {
		cH = *(*int32)(unsafe.Add(a, uint32(l3)+40))
		cI = 0
		*(*uint8)(unsafe.Add(a, uint32(cH))) = uint8(cI)
		c = e
		goto b
	}
	c = e
	goto b
a2:
	bg = 1
	cJ = *(*int32)(unsafe.Add(a, uint32(l5)))
	if cJ != 0 {
		bE = bg
		bF = bg
		goto v
	}
	goto a3
a4:
	bh = 1
	cL = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if cL != 0 {
		p = bh
		goto c
	}
	X = bh
	goto l
a5:
	cN = *(*int32)(unsafe.Add(a, uint32(l1)))
	bl = cN
	bm = I
	goto ba
a6:
	bi = 1
	cO = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if cO == 0 {
		X = bi
		goto l
	}
	p = bi
	goto c
a7:
	am = bj
	goto a8
a9:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 2
	p = 1
	goto c
bc:
	ao = 0
	cW = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if cW == ao {
		X = ao
		goto l
	}
	p = ao
	goto c
bd:
	cY = *(*int32)(unsafe.Add(a, uint32(l1)))
	bq = J
	br = cY
	goto bi
be:
	ap = 0
	cZ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if cZ == ap {
		X = ap
		goto l
	}
	p = ap
	goto c
bf:
	aq = bo
	goto bg
bh:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 2
	goto bm
bj:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(d)
	bs = 1
	goto bl
bk:
	c4 = base.B2i32(uint32(d) < 2048)
	if uint32(d) < 2048 {
		goto bn
	}
	if uint32(d) < 65536 {
		goto bo
	}
	if 1114111 < uint32(d) {
		U = z
		goto m
	}
	as = 1
	at = 240
	au = 18
	K = 12
w:
	c5 = at | int32(uint32(d)>>(uint(au)%32))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(c5)
	c6 = int32(uint32(d)>>(uint(K)%32))&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(c6)
	if uint32(d) < 2048 {
		goto bp
	}
	c7 = int32(uint32(d)>>(uint(K-6)%32))&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(c7)
	if as == 0 {
		goto bq
	}
	c8 = int32(uint32(d)>>(uint(K-12)%32))&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(f)+3)) = uint8(c8)
	V = f + 4 - f
	goto n
bn:
	as = z
	at = 192
	au = 6
	K = 0
	goto w
bo:
	as = z
	at = 224
	au = 12
	K = 6
	goto w
bp:
	V = f + 2 - f
	goto n
bq:
	V = f + 3 - f
	goto n
O:
	bt = 0
	db = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if db != 0 {
		l = bt
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 114
	l = bt
	goto h
P:
	dd = *(*int32)(unsafe.Add(a, uint32(l1)))
	bx = L
	by = dd
	goto U
Q:
	bu = 0
	de = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if de != 0 {
		l = bu
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 114
	l = bu
	goto h
R:
	av = bv
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 2
	goto X
V:
	base.MemoryCopy(m, bx+by, t-b, b)
	goto W
Y:
	if l3 != 0 {
		dl = *(*int32)(unsafe.Add(a, uint32(l3)+40))
		dm = 0
		*(*uint8)(unsafe.Add(a, uint32(dl))) = uint8(dm)
		c = e
		goto b
	}
	c = e
	goto b
Z:
	q = l
	r = e
	goto f
aa:
	if N == 0 {
		goto br
	}
	o = *(*int32)(unsafe.Add(a, uint32(A)+44))
	ds = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(ds-O) < uint32(o) {
		goto bs
	}
	du = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(du-O) <= uint32(o) {
		goto bt
	}
	az = O
bu:
	if o != 0 {
		goto bv
	}
	bD = az
bw:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bD + o
k:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 0
	q = l
	r = e
	goto f
br:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 9303673
	bz = 1
	W = 0
	Fn12326(m, l0, bz, bz, 3, W, W, W, W, 8580213, w+-48)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	c = e
	goto b
bs:
	dt = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if dt != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 114
	goto k
bt:
	if uint32(O^2147483647) <= uint32(o) {
		goto bx
	}
	dw = *(*int32)(unsafe.Add(a, uint32(l1)))
	bA = 240
	bB = (o + O) << 1
	if uint32(bB) <= uint32(bA) {
		goto by
	}
	ay = bB
bz:
	dx = *(*int32)(unsafe.Add(a, _consts[106]))
	bC = m.T0[dx].(func(*base.Module, int32, int32) int32)(m, dw, ay)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	if bC == 0 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(l1))) = bC
	dz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = dz
	goto bu
bx:
	dv = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if dv != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 114
	goto k
by:
	ay = bA
	goto bz
bA:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 2
	goto k
bv:
	if o != 0 {
		goto bB
	}
bC:
	dB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bD = dB
	goto bw
bB:
	dA = *(*int32)(unsafe.Add(a, uint32(l1)))
	base.MemoryCopy(m, dA+az, N, o)
	goto bC
ab:
	q = l
	r = e
	goto f
ac:
	dC = Fn12256(m, l0, l1, N, A, l4, l5, aN, l7)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	q = l
	r = dC | e
	goto f
ad:
	dK = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if dK != 0 {
		c = n
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 114
	c = n
	goto b
ae:
	dN = *(*int32)(unsafe.Add(a, uint32(l1)))
	bJ = P
	bK = dN
	goto aj
af:
	dO = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if dO != 0 {
		c = n
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 114
	c = n
	goto b
ag:
	aA = bH
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 2
	c = n
	goto b
ak:
	base.MemoryCopy(m, bJ+bK, dL-h, h)
	goto al
}
func Fn12452(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, N, c, O, w, x, i, P, j, Q, b, R, y, S, T, U int32
	var z, k, V, W, X, Y, l, A, n, e, o, B, Z, C, aa, ab int32
	var D, ac, p, q, r, s, E, ad, F, f, ae, G, af, H, ag, t int32
	var ah, h, I, ai, u, aj, J, K, ak, L, al, v, am, an, ao, ap int32
	var aq, ar, g int32
	d = 0
	N = m.G0
	c = N - 16
	m.G0 = c
	if l2 == d {
		g = d
		goto d
	}
	if l1 != 0 {
		goto j
	}
	if l0 != 0 {
		j = l0
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if w != 0 {
		i = w
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if x != 0 {
		i = x
		goto g
	}
	j = 0
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	b = Fn12426(m, j, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if b == 0 {
		g = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	if l1 == 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if y == 0 {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(y)+12))
	T = Fn12453(m, l1, S, c+12)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T < 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if k == 0 {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(k)+8))
	q = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if p == q {
		goto l
	}
	if p == 0 {
		goto m
	}
	if q == 0 {
		goto n
	}
	r = p
	s = q
o:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if E != ad {
		goto p
	}
	F = 1
	if E != 0 {
		r = r + F
		s = s + F
		goto o
	}
	f = 1
e:
	if f != 0 {
		goto q
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	G = Fn12454(m, l1, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G
	if G == 0 {
		goto b
	}
f:
	H = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if H != 0 {
		goto r
	}
s:
	if l1 == 0 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if aj == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if J == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if K == 0 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if ak == 0 {
		goto c
	}
	L = Fn12554(m, J, K, l2)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if L < 0 {
		goto b
	}
	if L == 0 {
		goto c
	}
	v = Fn12456(m, l2)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if v == 0 {
		goto b
	}
	an = Fn12549(m, b, v)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, _consts[107]))
	m.T0[ap].(func(*base.Module, int32))(m, v)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if an < 0 {
		goto b
	}
c:
	g = b
d:
	m.G0 = c + 16
	return g
g:
	P = *(*int32)(unsafe.Add(a, uint32(i)+32))
	j = P
	goto h
j:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if O != 1 {
		g = d
		goto d
	}
	i = l1
	goto g
a:
	return 0
b:
	Fn12414(m, b)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	g = d
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	goto f
k:
	V = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	W = *(*int32)(unsafe.Add(a, uint32(z)+12))
	X = Fn12453(m, V, W, c+12)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X < 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l == 0 {
		goto f
	}
	n = 0
	o = l1
	A = n
	e = o
t:
	B = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if B != 0 {
		n = e
		o = B
		A = n
		e = o
		goto t
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if e == Z {
		goto u
	}
	C = e
v:
	aa = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(l)+12))
	D = Fn12404(m, C, aa, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D
	if D != 0 {
		goto f
	}
	goto b
u:
	C = A
	goto v
l:
	f = 1
	goto e
m:
	f = 0
	goto e
n:
	f = 0
	goto e
p:
	f = 0
	goto e
q:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	goto f
r:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+32))
	t = Fn12455(m, H, ag, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	if t == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	h = t
w:
	I = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if I == 0 {
		goto x
	}
	u = I
y:
	if u != 0 {
		h = u
		goto w
	}
	goto s
x:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	ai = *(*int32)(unsafe.Add(a, uint32(h)+24))
	u = ai
	goto y
}
func Fn12455(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, i, c, d, j, f, w, D, b, k, E, F, G, H, n, s int32
	var x, y, o, z, A, I, e, p, q, B, C, l, g, t, u, J int32
	var K, v, L, r int32
	_ = G
	h = 0
	if l0 == h {
		goto h
	}
	i = l0
	c = h
	d = h
	j = h
	f = h
i:
	w = *(*int32)(unsafe.Add(a, uint32(i)+24))
	D = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if D == 14 {
		goto j
	}
	A = Fn12457(m, i, l1, l2, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if A == 0 {
		goto k
	}
	e = A
	p = c
	q = j
d:
	if d == 0 {
		goto l
	}
	if e == f {
		l = p
		g = d
		t = q
		u = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = e
	B = d
	C = f
m:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = C
	l = p
	g = B
	t = q
	u = e
e:
	if w != 0 {
		i = w
		c = l
		d = g
		j = t
		f = u
		goto i
	}
	if l1 == 0 {
		r = g
		goto b
	}
	if l == 0 {
		r = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = l
	return g
h:
	return 0
b:
	return r
c:
	v = 0
	if j == v {
		r = v
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = 0
	r = v
	goto b
k:
	Fn12415(m, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	Fn12409(m, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto c
j:
	if l1 == 0 {
		l = c
		g = d
		t = j
		u = f
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if b|c == 0 {
		goto n
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if n == 0 {
		goto o
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = y
	o = y
f:
	if o == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = n
g:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	e = b
	p = c
	q = 1
	goto d
n:
	k = Fn12458(m, i)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if k == 0 {
		goto q
	}
	G = Fn12438(m, k, l1)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		*(*int32)(unsafe.Add(a, uint32(k)+20)) = l2
		e = k
		p = k
		q = j
		goto d
	}
a:
	return 0
q:
	Fn12415(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto c
o:
	s = *(*int32)(unsafe.Add(a, uint32(b)+24))
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if x == 0 {
		o = s
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = s
	o = s
	goto f
p:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = n
	goto g
l:
	B = e
	C = 0
	goto m
}
func Fn12457(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, aj, d, ak, al, am, an, ao, ap, aq, ar, as, at, b, au, i int32
	var h, J, av, aw, ax, ay, t, az, e, K, L, N, aA, aB, u, O int32
	var P, aC, aD, n, Q, aE, aF, aG, R, aH, aI, aJ, aK, v, w, S int32
	var aL, aM, aN, aO, aP, aQ, aR, x, T, U, aS, V, o, p, y, j int32
	var aT, z, W, aU, q, X, aV, A, aW, B, Y, Z, aa, aX, ab, ac int32
	var ad, aY, C, aZ, D, E, ae, a0, f, k, r, s, a1, af, F, G int32
	var ag, a2, ah, H, I, ai, a3, a4, a5, a6, a7, a8, c int32
	var g int64
	l = 0
	aj = m.G0
	d = aj - 16
	m.G0 = d
	if l0 == l {
		c = l
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch ak - 1 {
	case 0, 2, 3, 4, 6, 7, 10, 18, 19:
		goto q
	case 1:
		goto r
	default:
		c = l
	case 8, 12:
		goto s
	case 13:
		goto t
	case 17:
		goto u
	}
c:
	m.G0 = d + 16
	return c
q:
	at = *(*int32)(unsafe.Add(a, _consts[108]))
	b = m.T0[at].(func(*base.Module, int32) int32)(m, 60)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if b == 0 {
		c = l
		goto c
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h == 23247712 {
		goto v
	}
	if h == 23247717 {
		goto w
	}
	if h == 23247727 {
		goto x
	}
	if h == 0 {
		e = i
		goto d
	}
	if l1 == 0 {
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	if J == 0 {
		goto i
	}
	av = Fn12158(m, J, h, -1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	t = av
y:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	if t == 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = az
d:
	if e != 1 {
		goto z
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+56)))
	*(*uint16)(unsafe.Add(a, uint32(b)+56)) = uint16(aB)
g:
	if l3 == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch u - 1 {
	case 0, 18:
		goto A
	default:
		n = u
	}
j:
	if n != 1 {
		A = n
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if Q != 0 {
		goto B
	}
C:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if U == 0 {
		goto l
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aS != 1 {
		goto h
	}
	V = 0
	o = V
	p = V
	y = U
D:
	j = Fn12452(m, 0, b, y)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if j == 0 {
		goto E
	}
	if p != 0 {
		goto F
	}
	q = j
G:
	X = *(*int32)(unsafe.Add(a, uint32(y)+24))
	if X != 0 {
		o = q
		p = j
		y = X
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q
	if q == 0 {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = aV
k:
	if A != 5 {
		goto l
	}
	if l1 != 0 {
		goto H
	}
I:
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if l1 == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if Y == 0 {
		goto m
	}
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+48))
	if Z == 0 {
		goto m
	}
	aa = Fn12230(m, Z, B)
	a = m.M
	if aa != 0 {
		C = aa
		goto n
	}
m:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if aX == 1 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if ab == 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+48))
	if ac == 0 {
		goto f
	}
	ad = Fn12230(m, ac, B)
	a = m.M
	if ad != 0 {
		C = ad
		goto n
	}
f:
	aY = Fn12167(m, B)
	a = m.M
	C = aY
n:
	D = C
J:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
e:
	a4 = *(*int32)(unsafe.Add(a, _consts[109]))
	if a4 == 0 {
		goto o
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[110]))
	if a5 == 0 {
		goto o
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[110]))
	m.T0[a6].(func(*base.Module, int32))(m, b)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
o:
	c = b
	goto c
s:
	ar = Fn12459(m, l0, l3)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	c = ar
	goto c
t:
	ap = Fn12458(m, l0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	c = ap
	goto c
u:
	an = Fn12451(m, l0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	c = an
	goto c
r:
	al = Fn12452(m, l1, l2, l0)
	a = m.M
	am = m.ExcPending
	if am == 0 {
		c = al
		goto c
	}
a:
	return 0
b:
	Fn12410(m, b)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	c = 0
	goto c
v:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 23247712
	e = i
	goto d
w:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 23247717
	e = i
	goto d
x:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 23247727
	e = i
	goto d
i:
	ax = Fn12622(m, h)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	t = ax
	goto y
z:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if K == 0 {
		goto g
	}
	if int32(1)<<(uint(e)%32)&1572896 != 0 {
		goto K
	}
	L = 0
L:
	if L != 0 {
		goto g
	}
	N = Fn12622(m, K)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = N
	if N != 0 {
		goto g
	}
	goto b
K:
	L = base.B2i32(uint32(e) <= 20)
	goto L
h:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	goto b
A:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if O == 0 {
		n = u
		goto j
	}
	P = Fn12451(m, O)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P
	if P == 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = aD
	goto j
l:
	if l3 == 2 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if E == 0 {
		goto e
	}
	ae = Fn12457(m, E, l1, b, 2)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if ae == 0 {
		goto b
	}
	f = ae
	k = b
	r = E
M:
	s = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if f != s {
		goto N
	}
O:
	a1 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if a1 != 5 {
		goto P
	}
Q:
	F = k
	G = r
R:
	ag = *(*int32)(unsafe.Add(a, uint32(G)+24))
	if ag != 0 {
		goto S
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(F)+20))
	ah = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if ah != l0 {
		F = a2
		G = ah
		goto R
	}
	goto e
B:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	aE = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	aF = Fn12453(m, b, aE, d+12)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF < 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if R == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R
U:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if T != 1 {
		A = T
		goto k
	}
	goto C
T:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	aJ = Fn12453(m, l0, aI, d+12)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ < 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if v != 0 {
		goto V
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aQ = Fn12454(m, b, aP)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	x = aQ
W:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x
	if x == 0 {
		goto b
	}
	goto U
V:
	w = b
X:
	S = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if S != 0 {
		w = S
		goto X
	}
	aL = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aN = Fn12404(m, w, aL, aM)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	x = aN
	goto W
E:
	if o == 0 {
		goto h
	}
	z = o
Y:
	W = *(*int32)(unsafe.Add(a, uint32(z)+24))
	Fn12414(m, z)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if W != 0 {
		z = W
		goto Y
	}
	goto h
F:
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = j
	q = o
	goto G
Z:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = aZ
	goto J
H:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if aW == l1 {
		goto Z
	}
	goto I
N:
	if s == 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = s
ab:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = f
	goto O
aa:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = f
	goto ab
p:
	ai = Fn12457(m, H, l1, I, 2)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if ai != 0 {
		f = ai
		k = I
		r = H
		goto M
	}
	goto b
P:
	af = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if af != 0 {
		H = af
		I = f
		goto p
	}
	goto Q
S:
	H = ag
	I = F
	goto p
}
func Fn12458(m *base.Module, l0 int32) int32 {
	a := m.M
	var a4, a5, a6, b, a7, T, U, a8, V, W, a9, X, Y, ba, Z, aa int32
	var bb, ab, ac, bc, ad, ae, q, c, bd, be, k, n, g, af, ag, ah int32
	var ai, aj, ak, r, al, am, s, an, ao, t, ap, aq, ar, as, u, v int32
	var w, x, at, au, y, av, aw, ax, d, ay, z, az, bf, bg, bh, bi int32
	var bj, bk, aA, A, B, aB, bl, h, l, o, i, aC, aD, aE, aF, aG int32
	var aH, C, aI, aJ, D, aK, aL, E, aM, aN, aO, aP, F, G, H, I int32
	var aQ, aR, J, aS, aT, aU, e, aV, K, aW, bm, bn, bo, bp, bq, br int32
	var aX, L, N, aY, bs, j, bt, bu, bv, O, aZ, bw, P, bx, by, Q int32
	var a0, bz, R, p, a1, S, a2, bA, f, a3, bB int32
	if l0 == 0 {
		goto p
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	b = Fn12408(m, 0, a4, a5, a6)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if b != 0 {
		goto q
	}
r:
	return 0
p:
	return 0
a:
	return 0
q:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if T != 0 {
		goto s
	}
t:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if V != 0 {
		goto u
	}
v:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if X != 0 {
		goto w
	}
x:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if Z != 0 {
		goto y
	}
z:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if ab != 0 {
		goto A
	}
B:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ad == 0 {
		goto C
	}
	ae = ad
	q = 0
D:
	c = ae
E:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch bd - 8 {
	case 0:
		goto F
	default:
	case 7:
		goto G
	case 8:
		goto H
	case 9:
		goto I
	}
e:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if a1 != 0 {
		c = a1
		goto E
	}
	return b
b:
	Fn12409(m, b)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto r
s:
	U = Fn12171(m, T)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U
	if U == 0 {
		goto b
	}
	goto t
u:
	W = Fn12236(m, V, 8822, 8821)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W
	if W == 0 {
		goto b
	}
	goto v
w:
	Y = Fn12236(m, X, 8818, 8817)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Y
	if Y == 0 {
		goto b
	}
	goto x
y:
	aa = Fn12236(m, Z, 8820, 8819)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aa
	if aa == 0 {
		goto b
	}
	goto z
A:
	ac = Fn12171(m, ab)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	if ac == 0 {
		goto b
	}
	goto B
C:
	return b
J:
	return b
k:
	if q == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = f
L:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if a3 != 0 {
		ae = a3
		q = f
		goto D
	}
	goto J
F:
	S = 0
	a2 = Fn12457(m, c, S, S, S)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if a2 == 0 {
		goto b
	}
	f = a2
	goto k
f:
	if p != 0 {
		f = p
		goto k
	}
	goto e
G:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	by = *(*int32)(unsafe.Add(a, uint32(c)+48))
	Q = 0
	if b == Q {
		R = Q
		goto l
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if a0 == 0 {
		R = Q
		goto l
	}
	bz = Fn12232(m, a0, bx, by)
	a = m.M
	R = bz
l:
	p = R
	goto f
H:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+56))
	O = 0
	if b == O {
		P = O
		goto m
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aZ == 0 {
		P = O
		goto m
	}
	bw = Fn12231(m, aZ, bu, bv, bt)
	a = m.M
	P = bw
m:
	p = P
	goto f
I:
	be = *(*int32)(unsafe.Add(a, uint32(c)+48))
	switch be - 1 {
	case 0, 1, 2:
		goto M
	case 3, 4:
	default:
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if l == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = 0
	if l == i {
		j = i
		goto c
	}
	if o == 0 {
		j = i
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if aC == 0 {
		j = i
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aE = base.I32_rotl(aD, int32(15))
	aF = aD ^ 15104
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aG != 0 {
		goto N
	}
	E = aF
	aM = aE
O:
	aN = *(*int32)(unsafe.Add(a, uint32(l)))
	aO = E * 81
	aP = 7
	F = 5
	G = base.I32_rotl(aO+base.I32_rotl(aM+E*9, aP)*F, aP) * F
	H = G ^ aO + base.I32_rotl(G, int32(14))
	I = H ^ G + base.I32_rotl(H, int32(26))
	aQ = I ^ H + base.I32_rotl(I, F)
	aR = aQ ^ I + base.I32_rotl(aQ, int32(24))
	J = aC - 1
	aS = aR & J
	aT = aN + aS*20
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if aU == 0 {
		j = i
		goto c
	}
	e = aT
	aV = aU
	K = 0
P:
	if aV != aR|-2147483648 {
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if bm == 0 {
		goto h
	}
	if o != aW {
		goto h
	}
	bn = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bn != 0 {
		goto h
	}
	bo = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bo == 0 {
		goto n
	}
h:
	bp = Fn27948(m, aW, o)
	a = m.M
	if bp != 0 {
		goto g
	}
	bq = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bq != 0 {
		goto g
	}
	br = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if br == 0 {
		goto n
	}
g:
	aX = K + (aS + 1)
	if aX&J != 0 {
		goto Q
	}
	L = aN
R:
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if N == 0 {
		j = i
		goto c
	}
	aY = K + 1
	if uint32(aY) <= uint32((aX-N)&J) {
		e = L
		aV = N
		K = aY
		goto P
	}
	j = i
c:
	p = j
	goto f
M:
	k = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if k == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = 0
	if k == g {
		h = g
		goto d
	}
	if n == 0 {
		h = g
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if af == 0 {
		h = g
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ah = base.I32_rotl(ag, int32(15))
	ai = ag ^ 15104
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aj != 0 {
		goto S
	}
	t = ai
	ap = ah
T:
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	ar = t * 81
	as = 7
	u = 5
	v = base.I32_rotl(ar+base.I32_rotl(ap+t*9, as)*u, as) * u
	w = v ^ ar + base.I32_rotl(v, int32(14))
	x = w ^ v + base.I32_rotl(w, int32(26))
	at = x ^ w + base.I32_rotl(x, u)
	au = at ^ x + base.I32_rotl(at, int32(24))
	y = af - 1
	av = au & y
	aw = aq + av*20
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if ax == 0 {
		h = g
		goto d
	}
	d = aw
	ay = ax
	z = 0
U:
	if ay != au|-2147483648 {
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if bf == 0 {
		goto j
	}
	if n != az {
		goto j
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bg != 0 {
		goto j
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bh == 0 {
		goto o
	}
j:
	bi = Fn27948(m, az, n)
	a = m.M
	if bi != 0 {
		goto i
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bj != 0 {
		goto i
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bk == 0 {
		goto o
	}
i:
	aA = z + (av + 1)
	if aA&y != 0 {
		goto V
	}
	A = aq
W:
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 0 {
		h = g
		goto d
	}
	aB = z + 1
	if uint32(aB) <= uint32((aA-B)&y) {
		d = A
		ay = B
		z = aB
		goto U
	}
	h = g
d:
	p = h
	goto f
S:
	ak = aj
	r = n + 1
	al = ai
	am = ah
X:
	s = (al + ak&255) * 9
	an = base.I32_rotl(s+am, int32(7)) * 5
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if ao != 0 {
		ak = ao
		r = r + 1
		al = s
		am = an
		goto X
	}
	t = s
	ap = an
	goto T
Y:
	bl = *(*int32)(unsafe.Add(a, uint32(d)+16))
	h = bl
	goto d
o:
	goto Y
V:
	A = d + 20
	goto W
N:
	aH = aG
	C = o + 1
	aI = aF
	aJ = aE
Z:
	D = (aI + aH&255) * 9
	aK = base.I32_rotl(D+aJ, int32(7)) * 5
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if aL != 0 {
		aH = aL
		C = C + 1
		aI = D
		aJ = aK
		goto Z
	}
	E = D
	aM = aK
	goto O
aa:
	bs = *(*int32)(unsafe.Add(a, uint32(e)+16))
	j = bs
	goto c
n:
	goto aa
Q:
	L = e + 20
	goto R
K:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	goto L
}
func Fn12459(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, v, b, w, h, i, x, y, z, A, B, C, D, E, j, F int32
	var k, G, l, n, H, o, p, I, J, q, d, K, L, N, r, s int32
	var O, t, e, P, c, u, Q, f, R int32
	var S int64
	_ = L
	if l0 != 0 {
		goto e
	}
f:
	return 0
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	v = *(*int32)(unsafe.Add(a, _consts[108]))
	b = m.T0[v].(func(*base.Module, int32) int32)(m, 96)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	base.MemoryFill(m, b, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9
	if g != 0 {
		goto g
	}
	h = 9210684
h:
	i = Fn12622(m, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	if i == 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = -1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 137438953472
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b
	A = *(*int32)(unsafe.Add(a, _consts[109]))
	if A == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, _consts[110]))
	if B == 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, _consts[110]))
	m.T0[C].(func(*base.Module, int32))(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
d:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j != 0 {
		goto j
	}
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l != 0 {
		goto l
	}
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if o != 0 {
		goto n
	}
o:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	S = *(*int64)(unsafe.Add(a, uint32(l0)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = S
	if l1 == 0 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if q != 0 {
		goto q
	}
r:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if r != 0 {
		goto s
	}
t:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if t == 0 {
		goto u
	}
	e = Fn12455(m, t, b, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	c = e
v:
	u = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if u != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	f = Q
x:
	if f != 0 {
		c = f
		goto v
	}
	return b
c:
	goto f
a:
	return 0
g:
	h = g
	goto h
i:
	y = *(*int32)(unsafe.Add(a, _consts[107]))
	m.T0[y].(func(*base.Module, int32))(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return 0
b:
	Fn12417(m, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto c
j:
	F = *(*int32)(unsafe.Add(a, _consts[111]))
	k = m.T0[F].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	if k == 0 {
		goto b
	}
	goto k
l:
	n = Fn12622(m, l)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	if n == 0 {
		goto b
	}
	goto m
n:
	p = Fn12622(m, o)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	if p == 0 {
		goto b
	}
	goto o
p:
	return b
q:
	d = Fn12458(m, q)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	if d == 0 {
		goto b
	}
	L = Fn12438(m, d, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto r
s:
	s = Fn12451(m, r)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	if s == 0 {
		goto b
	}
	goto t
u:
	return b
w:
	f = u
	goto x
}
func Fn12777(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aX, af, aY, cN, cO, cP, cQ, cR, cS, F, cT, aZ, ag, cU, cV, a0 int32
	var cW, a1, a2, a3, cX, a4, a5, ah, ai, a6, a7, a8, cY, cZ, a9, c0 int32
	var c1, aj, ak, b, f, R, h, S, al, c2, ba, c3, c4, c5, c6, am int32
	var an, bb, e, G, ao, c, H, bc, n, bd, g, T, ap, aq, be, ar int32
	var c7, bf, c8, c9, bg, da, db, bh, bi, bj, as, bk, bl, dc, U, at int32
	var dd, au, de, df, av, dg, bm, aw, ax, ay, bn, dh, bo, I, di, dj int32
	var bp, az, aA, aB, bq, dk, br, J, bs, bt, dl, dm, bu, dn, do, bv int32
	var dp, dq, aC, V, dr, K, bw, L, W, ds, dt, aD, bx, X, du, aE int32
	var by, bz, bA, bB, dv, aF, bC, bD, bE, bF, dw, s, bG, dx, bH, aG int32
	var dy, dz, dA, dB, dC, dD, bI, dE, dF, dG, bJ, bK, dH, aH, dI, bL int32
	var dJ, bM, dK, bN, bO, bP, bQ, dL, dM, bR, N, aI, bS, bT, bU, bV int32
	var Y, p, dN, dO, dP, bW, bX, aJ, dQ, bY, dR, bZ, dS, b0, b1, b2 int32
	var b3, dT, aK, aL, aM, b4, dU, b5, t, dV, b6, O, dW, u, P, Z int32
	var v, dX, aN, b7, aO, l, i, b8, dY, dZ, d0, d1, d2, d3, d4, b9 int32
	var ca, d5, aP, d6, cb, d7, cc, cd, ce, d8, cf, cg, aQ, aR, ch, ci int32
	var d9, cj, ea, ck, eb, cl, ec, ed, ee, ef, aS, eg, cm, eh, ei, cn int32
	var ej, ek, el, em, en, co, eo, ep, eq, er, es, et, aT, cp, aa, eu int32
	var aU, cq, ev, aV, ew, j, k, ex, ab, cr, cs, w, ac, x, ey, ez int32
	var d, y, Q, z, q, ct, cu, eA, cv, eB, eC, cw, eD, cx, eE, eF int32
	var cy, cz, eG, eH, ad, eI, cA, cB, eJ, ae, eK, eL, eM, eN, cC, cD int32
	var cE, cF, cG, cH, eO, cI, cJ, cK, cL, aW, eP, eQ, r, A, B, C int32
	var D, E, cM, o int32
	_ = dt
	aX = -1
	if l0 == 0 {
		o = aX
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if af == 0 {
		o = aX
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aY != 0 {
		o = aY
		goto c
	}
	cN = *(*int32)(unsafe.Add(a, uint32(af)+40))
	if cN != 0 {
		goto H
	}
	if l1 == 0 {
		goto I
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if cS <= 0 {
		aj = l2
		ak = l1
		goto v
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if F <= cT+1 {
		goto J
	}
K:
	if l1 == 0 {
		goto L
	}
	a3 = Fn12622(m, l1)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(a4+a5<<3))) = a3
	if a3 != 0 {
		ah = a4
		ai = a5
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -5
n:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if a8 != 0 {
		o = a8
		goto c
	}
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a9 = cY + cZ<<3
	c0 = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(a9)))
	aj = c0
	ak = c1
v:
	b = l0
	f = l1
	R = aj
	h = l3
	S = ak
	al = 1
M:
	if S != 0 {
		goto N
	}
	if f != 0 {
		goto x
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c3 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if c3 == 2 {
		goto x
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if c4 != 0 {
		am = ba
		goto y
	}
	d = b
	y = f
	Q = R
	z = h
	q = 0
h:
	if al == 0 {
		goto i
	}
	ct = 1
	cu = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if cu == 0 {
		ad = ct
		goto o
	}
	eA = *(*int32)(unsafe.Add(a, uint32(cu)))
	if eA == 4 {
		ad = ct
		goto o
	}
	cv = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if cv != 0 {
		goto O
	}
P:
	if q == 0 {
		goto Q
	}
	cw = Fn12622(m, q)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = cw
	if cw != 0 {
		goto z
	}
	cx = -5
	*(*int32)(unsafe.Add(a, uint32(d))) = cx
	return cx
c:
	return o
H:
	cO = Fn12778(m, l0, af, l1, l2)
	a = m.M
	cP = m.ExcPending
	if cP == 0 {
		return cO
	}
a:
	return 0
I:
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if cR != 2 {
		aj = l2
		ak = 0
		goto v
	}
	o = 1
	goto c
w:
	a6 = ai + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = a6
	a7 = 3
	*(*int32)(unsafe.Add(a, uint32(ah+ai<<(uint(a7)%32))+4)) = l2
	*(*int64)(unsafe.Add(a, uint32(ah+a6<<(uint(a7)%32)))) = 0
	goto n
R:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -5
	goto n
J:
	if F <= 0 {
		goto S
	}
	if 268435455 < uint32(F) {
		goto R
	}
	aZ = 1
	ag = int32(uint32(F+aZ)>>(uint(aZ)%32)) + F
T:
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	cV = *(*int32)(unsafe.Add(a, _consts[106]))
	a0 = m.T0[cV].(func(*base.Module, int32, int32) int32)(m, cU, ag<<3)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	if a0 == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ag
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = a0
	goto K
S:
	ag = 4
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -5
	goto n
L:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(a1+a2<<3))) = 0
	ah = a1
	ai = a2
	goto w
V:
	o = cM
	goto c
d:
	cM = *(*int32)(unsafe.Add(a, uint32(r)))
	if cM == 0 {
		b = r
		f = A
		R = B
		h = C
		S = D
		al = E
		goto M
	}
	goto V
A:
	eP = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(aW)))
	r = cI
	A = cJ
	B = eP
	C = cK
	D = eQ
	E = cL
	goto d
y:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	an = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bb = *(*int32)(unsafe.Add(a, uint32(am)+24))
	if bb <= an {
		w = R
		ac = an
		x = S
		goto p
	}
	e = R
	G = an
	ao = am
	c = S
	H = bb
W:
	bc = *(*int32)(unsafe.Add(a, uint32(ao)+28))
	n = bc + G*20
	bd = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if bd < 0 {
		j = e
		k = c
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(n)))
	T = *(*int32)(unsafe.Add(a, uint32(n)+12))
	switch T - 1193046 {
	case 0:
		goto X
	case 1:
		goto Y
	default:
	}
	if 0 <= T {
		goto Z
	}
	if g == 0 {
		goto aa
	}
	if c == 0 {
		goto B
	}
	aC = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if c == aC {
		goto ab
	}
	V = 0
	if aC == V {
		s = V
		goto j
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	K = c
	bw = dr
	L = aC
ac:
	W = bw & 255
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if W != ds {
		goto ad
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(K)+1)))
	aF = dv
	bC = L
	bD = K + 1
ae:
	bE = bC + 1
	if aF&255 != 0 {
		K = bD
		bw = aF
		L = bE
		goto ac
	}
	bF = bE
af:
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	s = base.B2i32(dw == 0)
j:
	if h != 0 {
		goto ag
	}
	bG = 1
ah:
	dx = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if dx != 0 {
		goto ai
	}
	bH = s
aj:
	if bH == 0 {
		j = e
		k = c
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if 0 <= aG {
		goto ak
	}
al:
	dD = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if dD <= 0 {
		l = e
		i = c
		goto e
	}
	bI = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if bI <= 0 {
		l = e
		i = c
		goto e
	}
	dE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(dF+bd<<2)))
	if G+1 < H {
		goto am
	}
	bR = bI
an:
	N = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = N
	if bR == N {
		u = e
		P = N
		Z = N
		v = c
		goto q
	}
	aI = N
ao:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bT = bS + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bV = bU + bT<<3
	Y = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	p = *(*int32)(unsafe.Add(a, uint32(bV)))
	if p == 0 {
		goto ap
	}
	dN = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if dN <= aI {
		goto aq
	}
ar:
	aK = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if p == aK {
		goto as
	}
	if p == 0 {
		goto at
	}
	if aK == 0 {
		goto au
	}
	aL = p
	aM = aK
av:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if b4 != dU {
		goto aw
	}
	b5 = 1
	if b4 != 0 {
		aL = aL + b5
		aM = aM + b5
		goto av
	}
	t = 1
k:
	dV = *(*int32)(unsafe.Add(a, uint32(b)+28))
	b6 = 1
	O = dV + b6
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = O
	if t != b6 {
		u = Y
		P = t
		Z = O
		v = p
		goto q
	}
	dW = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if O != dW {
		aI = O
		goto ao
	}
	u = Y
	P = 1
	Z = O
	v = p
q:
	dX = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if Z < dX {
		d = b
		y = f
		Q = u
		z = h
		q = v
		goto h
	}
	if P <= 0 {
		d = b
		y = f
		Q = u
		z = h
		q = v
		goto h
	}
	aN = u
	b7 = P
	aO = v
ax:
	if b7 != 1 {
		j = aN
		k = aO
		goto b
	}
	l = aN
	i = aO
e:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if b8 == 0 {
		goto r
	}
	if g == 0 {
		goto r
	}
	if l == 0 {
		goto r
	}
	dY = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dZ = *(*int32)(unsafe.Add(a, uint32(g)+20))
	d0 = *(*int32)(unsafe.Add(a, uint32(g)+60))
	m.T0[b8].(func(*base.Module, int32, int32, int32, int32))(m, dY, dZ, d0, l)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
r:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+24))
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if d4+1 < d3 {
		goto ay
	}
az:
	cj = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if 0 <= cj {
		goto aA
	}
aB:
	cl = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if uint32(cl) <= 1193045 {
		goto aC
	}
aD:
	ed = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+8))
	ef = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(ee+ef<<2)))
	if aS == 0 {
		goto aE
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aS)))
	if eg != 4 {
		aT = aS
		goto s
	}
	cm = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cm != 0 {
		goto aF
	}
aG:
	if i == 0 {
		goto aH
	}
	cn = Fn12622(m, i)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cn
	if cn != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = -5
	ek = *(*int32)(unsafe.Add(a, uint32(b)+24))
	w = l
	ac = ek
	x = i
p:
	if ac != 0 {
		d = b
		y = f
		Q = w
		z = h
		q = x
		goto h
	}
	ey = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+24))
	if ez != 0 {
		r = b
		A = f
		B = w
		C = h
		D = x
		E = al
		goto d
	}
	d = b
	y = f
	Q = w
	z = h
	q = x
	goto h
N:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	am = c2
	goto y
x:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	o = base.B2i32(c6 == 2)
	goto c
aI:
	w = j
	ac = ab
	x = k
	goto p
b:
	ex = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ab = ex + 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ab
	cr = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+24))
	if ab < cs {
		e = j
		G = ab
		ao = cr
		c = k
		H = cs
		goto W
	}
	goto aI
B:
	j = e
	k = 0
	goto b
Y:
	if f|c == 0 {
		goto aJ
	}
	if c == 0 {
		goto B
	}
	if H <= 0 {
		j = e
		k = c
		goto b
	}
	bj = 0
	as = bj
	bk = ao
	bl = bj
aK:
	dc = *(*int32)(unsafe.Add(a, uint32(bk)+28))
	U = dc + as
	at = *(*int32)(unsafe.Add(a, uint32(U+8)))
	if at < 0 {
		goto g
	}
	if U == n {
		goto g
	}
	dd = *(*int32)(unsafe.Add(a, uint32(b)+44))
	au = *(*int32)(unsafe.Add(a, uint32(dd+at<<2)))
	de = *(*int32)(unsafe.Add(a, uint32(b)+8))
	df = *(*int32)(unsafe.Add(a, uint32(de)+24))
	av = df + at<<3
	dg = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if dg <= au {
		goto D
	}
	bm = *(*int32)(unsafe.Add(a, uint32(U)))
	if bm == 0 {
		goto D
	}
	aw = *(*int32)(unsafe.Add(a, uint32(bm)+20))
	if c == aw {
		goto aL
	}
	if c == 0 {
		goto aM
	}
	if aw == 0 {
		goto aN
	}
	ax = c
	ay = aw
aO:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if bn != dh {
		goto aP
	}
	bo = 1
	if bn != 0 {
		ax = ax + bo
		ay = ay + bo
		goto aO
	}
	I = 1
l:
	if I != 0 {
		j = e
		k = c
		goto b
	}
D:
	di = *(*int32)(unsafe.Add(a, uint32(av)))
	if au < di {
		goto g
	}
	dj = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if dj <= au {
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(U)))
	if bp == 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(bp)+20))
	if c == az {
		goto aQ
	}
	if c == 0 {
		goto aR
	}
	if az == 0 {
		goto aS
	}
	aA = c
	aB = az
aT:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if bq != dk {
		goto aU
	}
	br = 1
	if bq != 0 {
		aA = aA + br
		aB = aB + br
		goto aT
	}
	J = 1
m:
	if J != 0 {
		l = e
		i = c
		goto e
	}
g:
	bs = bl + 1
	bt = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dl = *(*int32)(unsafe.Add(a, uint32(bt)+24))
	if bs < dl {
		as = as + 20
		bk = bt
		bl = bs
		goto aK
	}
	j = e
	k = c
	goto b
X:
	if H <= 0 {
		l = e
		i = c
		goto e
	}
	ap = G
	aq = bc + 8
	be = H
aV:
	if ap == 0 {
		goto E
	}
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if ar < 0 {
		goto E
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bf = *(*int32)(unsafe.Add(a, uint32(c7+ar<<2)))
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+24))
	bg = c9 + ar<<3
	da = *(*int32)(unsafe.Add(a, uint32(bg)))
	if bf < da {
		j = e
		k = c
		goto b
	}
	db = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	if db < bf {
		j = e
		k = c
		goto b
	}
E:
	bh = 1
	bi = be - bh
	if bi != 0 {
		ap = ap - bh
		aq = aq + 20
		be = bi
		goto aV
	}
	l = e
	i = c
	goto e
aJ:
	l = e
	i = 0
	goto e
aL:
	I = 1
	goto l
aM:
	I = 0
	goto l
aN:
	I = 0
	goto l
aP:
	I = 0
	goto l
aQ:
	J = 1
	goto m
aR:
	J = 0
	goto m
aS:
	J = 0
	goto m
aU:
	J = 0
	goto m
Z:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bu = *(*int32)(unsafe.Add(a, uint32(dm+T<<2)))
	dn = *(*int32)(unsafe.Add(a, uint32(b)+8))
	do = *(*int32)(unsafe.Add(a, uint32(dn)+24))
	bv = do + T<<3
	dp = *(*int32)(unsafe.Add(a, uint32(bv)))
	if bu < dp {
		j = e
		k = c
		goto b
	}
	dq = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	aN = e
	b7 = base.B2i32(bu <= dq)
	aO = c
	goto ax
aa:
	*(*int32)(unsafe.Add(a, uint32(b))) = -4
	w = e
	ac = G
	x = c
	goto p
ab:
	s = 1
	goto j
ad:
	dt = base.B2i32(W == 42)
	if W == 42 {
		goto aW
	}
	aD = K
aX:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if bx == 0 {
		s = V
		goto j
	}
	if W == 42 {
		goto aY
	}
	X = L
aZ:
	du = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if du != 42 {
		s = V
		goto j
	}
	aE = aD
	by = bx
a0:
	bz = 124
	if by&255 == bz {
		aF = bz
		bC = X
		bD = aE
		goto ae
	}
	bA = aE + 1
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	if bB != 0 {
		aE = bA
		by = bB
		goto a0
	}
	bF = X + 1
	goto af
aW:
	aD = L
	goto aX
aY:
	X = K
	goto aZ
ag:
	bG = s
	goto ah
ai:
	bH = base.B2i32(bG == 0)
	goto aj
ak:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+44))
	dz = *(*int32)(unsafe.Add(a, uint32(dy+aG<<2)))
	dA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+24))
	dC = *(*int32)(unsafe.Add(a, uint32(dB+aG<<3)+4))
	if dC <= dz {
		j = e
		k = c
		goto b
	}
	goto al
am:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if 0 < bJ {
		goto t
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bK <= bJ+1 {
		goto a1
	}
a2:
	bM = Fn12622(m, c)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bP = bN + bO<<3
	*(*int32)(unsafe.Add(a, uint32(bP))) = bM
	if bM == 0 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bP)+4)) = e
	bQ = bO + 1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bQ
	*(*int64)(unsafe.Add(a, uint32(bN+bQ<<3))) = 0
t:
	Fn12779(m, b)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	dM = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bR = dM
	goto an
a1:
	dH = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bK <= 0 {
		goto a4
	}
	aH = 2
a5:
	dI = *(*int32)(unsafe.Add(a, _consts[106]))
	bL = m.T0[dI].(func(*base.Module, int32, int32) int32)(m, dH, aH<<3)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	if bL == 0 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bL
	goto a2
a4:
	aH = 4
	goto a5
a6:
	*(*int32)(unsafe.Add(a, uint32(b))) = -5
	goto t
a3:
	*(*int32)(unsafe.Add(a, uint32(b))) = -5
	goto t
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bS
	u = Y
	P = 1
	Z = aI
	v = 0
	goto q
aq:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = -1
	dP = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dG
	bW = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if 0 < bW {
		goto u
	}
	bX = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bX <= bW+1 {
		goto a7
	}
a8:
	bZ = Fn12622(m, p)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	b2 = b0 + b1<<3
	*(*int32)(unsafe.Add(a, uint32(b2))) = bZ
	if bZ == 0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = Y
	b3 = b1 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b3
	*(*int64)(unsafe.Add(a, uint32(b0+b3<<3))) = 0
u:
	Fn12779(m, b)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dP
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dO
	goto ar
a7:
	if bX <= 0 {
		goto ba
	}
	aJ = 2
bb:
	dQ = *(*int32)(unsafe.Add(a, _consts[106]))
	bY = m.T0[dQ].(func(*base.Module, int32, int32) int32)(m, bU, aJ<<3)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	if bY == 0 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bY
	goto a8
ba:
	aJ = 4
	goto bb
bc:
	*(*int32)(unsafe.Add(a, uint32(b))) = -5
	goto u
a9:
	*(*int32)(unsafe.Add(a, uint32(b))) = -5
	goto u
as:
	t = 1
	goto k
at:
	t = 0
	goto k
au:
	t = 0
	goto k
aw:
	t = 0
	goto k
ay:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if 0 < b9 {
		goto F
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ca <= b9+1 {
		goto bd
	}
be:
	if i == 0 {
		goto bf
	}
	ce = Fn12622(m, i)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(cf+cg<<3))) = ce
	if ce != 0 {
		aQ = cf
		aR = cg
		goto G
	}
bg:
	*(*int32)(unsafe.Add(a, uint32(b))) = -5
F:
	Fn12779(m, b)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	goto az
G:
	ch = aR + 1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ch
	ci = 3
	*(*int32)(unsafe.Add(a, uint32(aQ+aR<<(uint(ci)%32))+4)) = l
	*(*int64)(unsafe.Add(a, uint32(aQ+ch<<(uint(ci)%32)))) = 0
	goto F
bd:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ca <= 0 {
		goto bh
	}
	aP = 2
bi:
	d6 = *(*int32)(unsafe.Add(a, _consts[106]))
	cb = m.T0[d6].(func(*base.Module, int32, int32) int32)(m, d5, aP<<3)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	if cb == 0 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cb
	goto be
bh:
	aP = 4
	goto bi
bf:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(cc+cd<<3))) = 0
	aQ = cc
	aR = cd
	goto G
aA:
	ea = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ck = ea + cj<<2
	eb = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = eb + 1
	goto aB
aC:
	ec = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(ec+cl<<2))) = 0
	goto aD
s:
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aT
	aa = 1
	eu = *(*int32)(unsafe.Add(a, uint32(n)))
	if eu == cp {
		r = b
		A = f
		B = l
		C = h
		D = i
		E = aa
		goto d
	}
	aU = 0
	cq = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cq == aU {
		goto bj
	}
	ev = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aV = ev + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aV
	ew = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ew <= aV {
		r = b
		A = f
		B = aU
		C = h
		D = 0
		E = aa
		goto d
	}
	cI = b
	cJ = f
	cK = h
	cL = aa
	aW = cq + aV<<3
	goto A
aE:
	aT = 0
	goto s
aF:
	eh = *(*int32)(unsafe.Add(a, _consts[107]))
	m.T0[eh].(func(*base.Module, int32))(m, cm)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	goto aG
C:
	el = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = el
	em = *(*int32)(unsafe.Add(a, uint32(b)+8))
	en = *(*int32)(unsafe.Add(a, uint32(em)+20))
	co = en << 2
	if co != 0 {
		goto bk
	}
bl:
	eq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	er = *(*int32)(unsafe.Add(a, uint32(eq)+8))
	es = *(*int32)(unsafe.Add(a, uint32(n)+4))
	et = *(*int32)(unsafe.Add(a, uint32(er+es<<2)))
	aT = et
	goto s
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	goto C
bk:
	eo = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ep = *(*int32)(unsafe.Add(a, uint32(b)+44))
	base.MemoryCopy(m, eo, ep, co)
	goto bl
bj:
	r = b
	A = f
	B = aU
	C = h
	D = 0
	E = aa
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	eI = *(*int32)(unsafe.Add(a, uint32(d)))
	if eI != 0 {
		goto f
	}
	cA = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if cA <= 0 {
		goto bm
	}
	cB = cA - 1
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = cB
	eJ = *(*int32)(unsafe.Add(a, uint32(d)+40))
	ae = eJ + cB<<4
	eK = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(eN)+20))
	if cC <= 0 {
		goto f
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if cD == 0 {
		goto bn
	}
	cE = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if cE == 0 {
		goto f
	}
	cF = cC << 2
	if cF == 0 {
		goto f
	}
	base.MemoryCopy(m, cE, cD, cF)
f:
	cG = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if cG == 0 {
		r = d
		A = y
		B = Q
		C = z
		D = q
		E = ad
		goto d
	}
	cH = *(*int32)(unsafe.Add(a, uint32(d)))
	if cH != 0 {
		o = cH
		goto c
	}
	eO = *(*int32)(unsafe.Add(a, uint32(d)+56))
	cI = d
	cJ = y
	cK = z
	cL = ad
	aW = cG + eO<<3
	goto A
i:
	ad = 0
	goto o
O:
	eB = *(*int32)(unsafe.Add(a, _consts[107]))
	m.T0[eB].(func(*base.Module, int32))(m, cv)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	goto P
z:
	eE = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(eF)+20))
	if cy == 0 {
		goto i
	}
	cz = cy << 2
	if cz == 0 {
		goto i
	}
	eG = *(*int32)(unsafe.Add(a, uint32(d)+84))
	eH = *(*int32)(unsafe.Add(a, uint32(d)+44))
	base.MemoryCopy(m, eG, eH, cz)
	goto i
Q:
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = 0
	goto z
bm:
	*(*int32)(unsafe.Add(a, uint32(d))) = -1
	goto f
bn:
	*(*int32)(unsafe.Add(a, uint32(d))) = -4
	goto f
}
func Fn14014(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, bD, t, d3, bE, V, bF, d4, bG, d5, d6, bH, d7, d8 int32
	var d9, bI, ea, eb, l, ec, F, ed, ee, W, ef, eg, eh, X, ei, bJ int32
	var ej, ek, u, bK, el, em, bL, en, eo, bM, bN, bO, ep, eq, er, G int32
	var Y, es, et, eu, H, bP, Z, bQ, bR, v, ev, ew, ex, ey, ez, eA int32
	var eB, eC, eD, eE, q, eF, eG, j, eH, eI, eJ, k, eK, eL, eM, eN int32
	var I, eO, eP, aa, eQ, eR, eS, bS, ab, eT, eU, eV, ac, w, x, y int32
	var eW, eX, eY, eZ, e0, J, e1, e2, ad, e3, bT, bU, bV, e4, e5, e6 int32
	var ae, e7, e8, e9, bW, fa, fb, fc, af, fd, r, z, bX, fe, ff, fg int32
	var fh, fi, fj, bY, fk, fl, fm, fn, bZ, fo, b0, fp, fq, fr, ag, fs int32
	var ft, fu, b1, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, ah, fF, fG int32
	var fH, fI, b2, fJ, K, fK, fL, fM, b3, fN, fO, ai, fP, b4, fQ, fR int32
	var fS, b5, fT, b6, b7, b8, b9, fU, fV, aj, fW, fX, fY, ak, fZ, L int32
	var N, i, ca, f0, f1, f2, f3, al, f4, n, f5, am, cb, cc, f6, f7 int32
	var f8, f9, an, ga, s, ao, gb, gc, cd, ce, gd, ge, A, ap, aq, ar int32
	var gf, cf, gg, as, O, cg, ch, ci, at, cj, ck, au, av, cl, cm, aw int32
	var ax, cn, ay, az, co, aA, aB, cp, cq, cr, cs, ct, cu, cv, cw, gh int32
	var aC, cx, cy, aD, cz, aE, aF, cA, aG, aH, cB, aI, aJ, cC, cD, aK int32
	var B, aL, aM, aN, gi, cE, gj, aO, P, cF, cG, cH, aP, cI, cJ, aQ int32
	var aR, cK, cL, aS, aT, cM, aU, aV, cN, aW, aX, cO, cP, cQ, cR, cS int32
	var cT, cU, cV, gk, aY, cW, cX, aZ, cY, a0, a1, cZ, a2, a3, c0, a4 int32
	var a5, c1, c2, a6, c3, gl, gm, Q, gn, gp, gq, c4, C, a7, a8, a9 int32
	var gr, c5, gs, ba, R, c6, c7, c8, bb, c9, da, bc, bd, db, dc, be int32
	var bf, dd, bg, bh, de, bi, bj, df, dg, dh, di, dj, dk, dl, dm, gt int32
	var bk, dn, do, bl, dp, bm, bn, dq, bo, bp, dr, bq, br, ds, dt, bs int32
	var gu, gv, gw, gx, gy, S, gz, gA, bt, gB, T, du, dv, bu, bv, dw int32
	var dx, dy, gC, dz, bw, D, bx, dA, dB, gD, gE, dC, dD, dE, dF, dG int32
	var dH, gF, gG, gH, gI, gJ, gK, gL, gM, gN, by, gO, gP, gQ, gR, dI int32
	var dJ, E, dK, dL, gS, gT, dM, dN, dO, dP, dQ, bz, dR, gU, gV, bA int32
	var gW, gX, gY, gZ, g0, dS, g1, g2, dT, g3, g4, g5, g6, g7, dU, dV int32
	var g8, g9, ha, hb, hc, hd, he, hf, hg, hh, bB, hi, hj, hk, hl, hm int32
	var bC, dW, hn, ho, hp, dX, dY, U, hq, hr, hs, ht, hu, hv, hw, hx int32
	var hy, hz, hA, o, p, hB, hC, dZ, hD, e, d0, hE, hF, f, g, h int32
	var hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR int32
	var d1, d2, hS int64
	_, _ = eU, gc
	c = 0
	d = m.G0
	b = d + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	t = Fn15015(m)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bE
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bF = d + -44
	if bF == bE {
		goto F
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(bF))) = d4
	bG = 1
G:
	if bG == 0 {
		goto H
	}
	if t == 0 {
		goto I
	}
	d1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d1
	eb = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	l = *(*int32)(unsafe.Add(a, uint32(eb)+16))
	if l&72 != 0 {
		L = c
		N = c
		i = 0
		goto e
	}
	if l&258 != 0 {
		goto J
	}
	if l&132 != 0 {
		goto K
	}
	if l&32 != 0 {
		goto L
	}
	Fn14959(m)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	Fn14960(m, 8977723, 3011, 8845868)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	ak = 0
	Fn13931(m, l0, 80, 250, ak, ak)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	f = ak
	g = c
	h = c
c:
	Fn15598(m, g)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	hH = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn15841(m, hH, 8977723, 3162)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	Fn15016(m, t)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	if h != 0 {
		goto M
	}
r:
	m.G0 = b - -64
	return f
a:
	return 0
s:
	f = 1
	g = 0
	h = i
	goto c
N:
	hE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn15841(m, hE, 8977723, 3156)
	a = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	goto s
b:
	d0 = 0
	f = d0
	g = d0
	h = e
	goto c
F:
	bG = 0
	goto G
H:
	Fn14959(m)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	Fn14960(m, 8977723, 2866, 8845868)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	bH = 0
	Fn13931(m, l0, 80, 786691, bH, bH)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	e = c
	goto b
I:
	Fn14959(m)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	Fn14960(m, 8977723, 2871, 8845868)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	bI = 0
	Fn13931(m, l0, 80, 524294, bI, bI)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	e = c
	goto b
e:
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(ca)+20)))
	if f0&68 != 0 {
		n = c
		goto k
	}
	f1 = int32(*(*uint16)(unsafe.Add(a, uint32(ca)+16)))
	if f1&456 != 0 {
		n = c
		goto k
	}
	if bD != 0 {
		n = bD
		goto k
	}
	Fn14959(m)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	Fn14960(m, 8977723, 3019, 8845868)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	al = 0
	Fn13931(m, l0, 50, 786691, al, al)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	f = al
	g = 0
	h = i
	goto c
J:
	ec = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	F = Fn13631(m, l0, -2, 0)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	if F != 0 {
		goto O
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	ej = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	if ej != 0 {
		goto P
	}
	bT = *(*int32)(unsafe.Add(a, uint32(ec)+4))
	if bT != 0 {
		r = c
		z = bT
		goto l
	}
	bU = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	if bU != 0 {
		goto Q
	}
	Fn14959(m)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	Fn14960(m, 8977723, 2923, 8845868)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	af = 0
	Fn13931(m, l0, 80, 171, af, af)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	e = af
	goto b
t:
	fv = Fn15624(m, b1, 8631466, d+-32)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	if fv == 0 {
		goto m
	}
	fx = *(*int32)(unsafe.Add(a, uint32(l0)+612))
	fy = Fn15624(m, fx, 8767588, d+-32|4)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	if fy == 0 {
		goto m
	}
	fA = *(*int32)(unsafe.Add(a, uint32(l0)+612))
	fB = Fn15624(m, fA, 8990353, d+-32|8)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	if fB == 0 {
		goto m
	}
	L = F
	N = c
	i = 1
	goto e
O:
	ee = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	*(*int32)(unsafe.Add(a, uint32(ee)+724)) = F
	W = Fn13386(m, l0, F)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+612)) = W
	if W != 0 {
		b1 = W
		goto t
	}
	Fn14959(m)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	Fn14960(m, 8977723, 2896, 8845868)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	X = 0
	Fn13931(m, l0, 80, 786691, X, X)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	e = X
	goto b
l:
	bX = 0
	fe = Fn15586(m, z)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	fg = Fn13422(m, l0, 262151, fe, 0, z)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	if fg == 0 {
		goto R
	}
	fl = *(*int32)(unsafe.Add(a, uint32(l0)+612))
	if fl != 0 {
		goto S
	}
	b0 = Fn13385(m, l0, z)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+612)) = b0
	if b0 == 0 {
		goto T
	}
	Fn15598(m, r)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	fu = *(*int32)(unsafe.Add(a, uint32(l0)+612))
	b1 = fu
	goto t
P:
	ek = m.G0
	u = ek - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 0
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	el = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	em = *(*int32)(unsafe.Add(a, uint32(el)+12))
	if em == 2 {
		G = 80
		goto u
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	en = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+20)))
	if en&20 != 0 {
		goto U
	}
	bN = 0
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+720))
	if bO == bN {
		J = bN
		goto V
	}
	ep = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	eq = Fn15586(m, ep)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	G = eq
u:
	Y = 0
	if l0 == Y {
		H = Y
		goto v
	}
	es = *(*int32)(unsafe.Add(a, uint32(l0)))
	if es != 0 {
		H = Y
		goto v
	}
	et = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	eu = *(*int32)(unsafe.Add(a, uint32(et)+80))
	H = eu
v:
	bP = 0
	if bP < H {
		goto W
	}
	Z = bP
X:
	if 5 <= Z {
		goto Y
	}
	bQ = Z
Z:
	bR = *(*int32)(unsafe.Add(a, uint32(bQ<<2)+uint32(_consts[112])))
	if bR < G {
		goto aa
	}
	v = bR
ab:
	if 192 <= v {
		goto ac
	}
	if 152 <= v {
		goto ad
	}
	if 128 <= v {
		goto ae
	}
	if 112 <= v {
		goto af
	}
	eD = Fn14349(m, 23329600, 128, 0)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	q = eD
f:
	if q == 0 {
		goto w
	}
	eF = *(*int32)(unsafe.Add(a, uint32(bK)))
	eG = *(*int32)(unsafe.Add(a, uint32(bK)+672))
	j = Fn15643(m, eF, 9092375, eG)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	if j == 0 {
		goto w
	}
	eI = Fn15639(m, j)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	if eI != 1 {
		ac = j
		goto n
	}
	k = Fn15889(m)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	if k == 0 {
		ac = j
		goto n
	}
	eL = Fn15894(m, k, 8631466, q)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	if eL == 0 {
		w = k
		x = j
		y = c
		goto g
	}
	eN = m.G0
	I = eN - 16
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = 2
	if k == 0 {
		goto ag
	}
	eR = Fn15892(m, k, 8767588, I+12, 2)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	bS = eR
ah:
	m.G0 = I + 16
	if bS == 0 {
		w = k
		x = j
		y = c
		goto g
	}
	ab = Fn15899(m, k)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	if ab == 0 {
		goto ai
	}
	eU = Fn15640(m, j, u+12, 132, ab)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	w = k
	x = j
	y = ab
g:
	Fn15947(m, y)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	Fn15890(m, w)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	Fn15645(m, x)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	Fn14339(m, q)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	J = e0
V:
	m.G0 = u + 16
	if J != 0 {
		r = J
		z = J
		goto l
	}
	Fn14959(m)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	Fn14960(m, 8977723, 2904, 8845868)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	ad = 0
	Fn13931(m, l0, 80, 786691, ad, ad)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	e = ad
	goto b
n:
	w = 0
	x = ac
	y = c
	goto g
w:
	ac = 0
	goto n
U:
	eo = *(*int32)(unsafe.Add(a, uint32(bL)+56))
	if eo == 256 {
		goto aj
	}
	bM = 80
ak:
	G = bM
	goto u
aj:
	bM = 128
	goto ak
W:
	Z = H
	goto X
Y:
	bQ = 5
	goto Z
aa:
	v = G
	goto ab
ac:
	ev = Fn14343(m, 23343168)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	q = ev
	goto f
ad:
	ex = Fn14343(m, 23339968)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	q = ex
	goto f
ae:
	ez = Fn14343(m, 23339008)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	q = ez
	goto f
af:
	eB = Fn14343(m, 23338304)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	q = eB
	goto f
ag:
	Fn14959(m)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	Fn14960(m, 8985780, 136, 8456868)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	aa = 0
	Fn14961(m, 15, 786690, aa, aa)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	bS = aa
	goto ah
ai:
	w = k
	x = j
	y = 0
	goto g
Q:
	bV = 0
	e4 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	e5 = m.T0[bU].(func(*base.Module, int32, int32, int32) int32)(m, e4, bV, 1024)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	ae = Fn13689(m, e5)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	if ae != 0 {
		r = ae
		z = ae
		goto l
	}
	Fn14959(m)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	Fn14960(m, 8977723, 2916, 8845868)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	bW = 0
	Fn13931(m, l0, 80, 786691, bW, bW)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	e = bV
	goto b
R:
	Fn14959(m)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	Fn14960(m, 8977723, 2928, 8845868)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	bY = 0
	Fn13931(m, l0, 40, 394, bY, bY)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	f = 0
	g = r
	h = bX
	goto c
S:
	Fn14959(m)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	Fn14960(m, 8977723, 2932, 8845868)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	bZ = 0
	Fn13931(m, l0, 80, 786691, bZ, bZ)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	f = 0
	g = r
	h = bX
	goto c
T:
	Fn14959(m)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	Fn14960(m, 8977723, 2938, 8845868)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	ag = 0
	Fn13931(m, l0, 80, 786691, ag, ag)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	f = 0
	g = r
	h = ag
	goto c
m:
	Fn14959(m)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	Fn14960(m, 8977723, 2954, 8845868)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	ah = 0
	Fn13931(m, l0, 80, 786691, ah, ah)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	f = ah
	g = 0
	h = 1
	goto c
al:
	d2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d2
	L = K
	N = b4
	i = 0
	goto e
K:
	fG = *(*int32)(unsafe.Add(a, uint32(l0)+612))
	if fG != 0 {
		goto am
	}
	K = Fn13631(m, l0, -2, 1)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	if K == 0 {
		goto an
	}
	fO = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	*(*int32)(unsafe.Add(a, uint32(fO)+724)) = K
	ai = Fn13386(m, l0, K)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+612)) = ai
	if ai == 0 {
		e = c
		goto b
	}
	b4 = Fn15619(m, ai, d+-4)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	if b4 != 0 {
		goto al
	}
	Fn14959(m)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	Fn14960(m, 8977723, 2985, 8845868)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	b5 = 0
	Fn13931(m, l0, 80, 524304, b5, b5)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	e = c
	goto b
am:
	Fn14959(m)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	Fn14960(m, 8977723, 2960, 8845868)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	b2 = 0
	Fn13931(m, l0, 80, 786691, b2, b2)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	e = c
	goto b
an:
	Fn14959(m)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	Fn14960(m, 8977723, 2969, 8845868)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	b3 = 0
	Fn13931(m, l0, 40, 315, b3, b3)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	e = c
	goto b
L:
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+2660))
	if b6 == 0 {
		goto o
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+2664))
	if b7 == 0 {
		goto o
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+2668))
	if b8 == 0 {
		goto o
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+2672))
	if b9 != 0 {
		goto ao
	}
o:
	Fn14959(m)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	Fn14960(m, 8977723, 3001, 8845868)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	aj = 0
	Fn13931(m, l0, 80, 358, aj, aj)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	e = aj
	goto b
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b6
	L = c
	N = c
	i = 0
	goto e
k:
	if l&456 == 0 {
		goto x
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	am = *(*int32)(unsafe.Add(a, uint32(f5)+88))
	if am == 0 {
		goto ap
	}
	cb = Fn27955(m, am)
	a = m.M
	if 256 < uint32(cb) {
		goto aq
	}
	cc = cb
ar:
	f6 = Fn15885(m, l1, am, cc, 2)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	if f6 != 0 {
		goto x
	}
aq:
	Fn14959(m)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	Fn14960(m, 8977723, 3036, 8845868)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	an = 0
	Fn13931(m, l0, 80, 786691, an, an)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	f = an
	g = 0
	h = i
	goto c
x:
	s = 0
as:
	ao = d + -32 + s
	gb = *(*int32)(unsafe.Add(a, uint32(ao)))
	if gb != 0 {
		goto at
	}
au:
	if l&132 != 0 {
		goto av
	}
aw:
	if n == 0 {
		goto s
	}
	gR = *(*int32)(unsafe.Add(a, uint32(l0)+720))
	dI = *(*int32)(unsafe.Add(a, uint32(gR)+4))
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = dJ
	E = 786691
	dK = 3110
	if dI == dJ {
		o = dK
		p = E
		goto d
	}
	dL = d + -48
	if n != 0 {
		goto ax
	}
ay:
	dO = 0
az:
	dP = dO
aA:
	if dP == 0 {
		o = dK
		p = E
		goto d
	}
	dQ = d + -40
	bz = 0
	if dQ == bz {
		bA = bz
		goto y
	}
	dR = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if dR == 0 {
		bA = bz
		goto y
	}
	gU = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	gV = *(*int32)(unsafe.Add(a, uint32(dR)+12))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = gU - gV
	bA = 1
y:
	if bA == 0 {
		goto aB
	}
	gW = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+116))
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(gX)+40)))
	if gY&2 == 0 {
		goto z
	}
	hS = int64(*(*uint16)(unsafe.Add(a, uint32(n)+8)))
	gZ = Fn15882(m, l1, hS, 2)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	if gZ != 0 {
		goto z
	}
	o = 3120
	p = E
d:
	Fn14959(m)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	Fn14960(m, 8977723, o, 8845868)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	dZ = 0
	Fn13931(m, l0, 80, p, dZ, dZ)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	e = i
	goto b
ap:
	cc = 0
	goto ar
at:
	gc = base.B2i32(s != 8)
	if s != 8 {
		goto aC
	}
	cd = 1
aD:
	if l&32 != 0 {
		goto aE
	}
	ce = 2
aF:
	gd = Fn15871(m, l1, ce)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	if gd == 0 {
		goto aG
	}
	if l&258 == 0 {
		goto h
	}
	if s != 8 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ap = 0
	aq = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ar = aq - 1
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	if gf&4 != 0 {
		goto aH
	}
	if aq == 0 {
		goto aI
	}
	gh = *(*int32)(unsafe.Add(a, uint32(A)))
	aC = *(*int32)(unsafe.Add(a, uint32(gh+ar<<2)))
	cx = 0
	cy = 16
	aD = int32(uint32(aC) >> (uint(cy) % 32))
	if aD != 0 {
		goto aJ
	}
	cz = cx
aK:
	if aD != 0 {
		goto aL
	}
	aE = aC
aM:
	aF = int32(uint32(aE) >> 8)
	if aF != 0 {
		goto aN
	}
	cA = 0
aO:
	if aF != 0 {
		goto aP
	}
	aG = aE
aQ:
	aH = int32(uint32(aG) >> 4)
	if aH != 0 {
		goto aR
	}
	cB = 0
aS:
	if aH != 0 {
		goto aT
	}
	aI = aG
aU:
	aJ = int32(uint32(aI) >> 2)
	if aJ != 0 {
		goto aV
	}
	cC = 0
aW:
	if aJ != 0 {
		goto aX
	}
	cD = aI
aY:
	aK = ar<<5 | base.B2i32(aC != cx) | cz | cA | cB | cC + base.B2i32(1 < uint32(cD))
A:
	B = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aL = 0
	aM = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aN = aM - 1
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	if gi&4 != 0 {
		goto aZ
	}
	if aM == 0 {
		goto a0
	}
	gk = *(*int32)(unsafe.Add(a, uint32(B)))
	aY = *(*int32)(unsafe.Add(a, uint32(gk+aN<<2)))
	cW = 0
	cX = 16
	aZ = int32(uint32(aY) >> (uint(cX) % 32))
	if aZ != 0 {
		goto a1
	}
	cY = cW
a2:
	if aZ != 0 {
		goto a3
	}
	a0 = aY
a4:
	a1 = int32(uint32(a0) >> 8)
	if a1 != 0 {
		goto a5
	}
	cZ = 0
a6:
	if a1 != 0 {
		goto a7
	}
	a2 = a0
a8:
	a3 = int32(uint32(a2) >> 4)
	if a3 != 0 {
		goto a9
	}
	c0 = 0
ba:
	if a3 != 0 {
		goto bb
	}
	a4 = a2
bc:
	a5 = int32(uint32(a4) >> 2)
	if a5 != 0 {
		goto bd
	}
	c1 = 0
be:
	if a5 != 0 {
		goto bf
	}
	c2 = a4
bg:
	a6 = aN<<5 | base.B2i32(aY != cW) | cY | cZ | c0 | c1 + base.B2i32(1 < uint32(c2))
B:
	c3 = 7
	gl = base.I32_div_s(a6+c3, int32(-8))
	gm = base.I32_div_s(aK+c3, int32(8))
	Q = gl + gm
	if Q == 0 {
		goto h
	}
	gn = Fn15867(m, l1, Q, d+-40)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	if gn == 0 {
		goto bh
	}
	if Q == 0 {
		goto h
	}
	gq = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryFill(m, gq, int32(0), Q)
h:
	c4 = 3077
	C = *(*int32)(unsafe.Add(a, uint32(ao)))
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	a9 = a8 - 1
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(C)+16)))
	if gr&4 != 0 {
		goto bi
	}
	if a8 == 0 {
		goto bj
	}
	gt = *(*int32)(unsafe.Add(a, uint32(C)))
	bk = *(*int32)(unsafe.Add(a, uint32(gt+a9<<2)))
	dn = 0
	do = 16
	bl = int32(uint32(bk) >> (uint(do) % 32))
	if bl != 0 {
		goto bk
	}
	dp = dn
bl:
	if bl != 0 {
		goto bm
	}
	bm = bk
bn:
	bn = int32(uint32(bm) >> 8)
	if bn != 0 {
		goto bo
	}
	dq = 0
bp:
	if bn != 0 {
		goto bq
	}
	bo = bm
br:
	bp = int32(uint32(bo) >> 4)
	if bp != 0 {
		goto bs
	}
	dr = 0
bt:
	if bp != 0 {
		goto bu
	}
	bq = bo
bv:
	br = int32(uint32(bq) >> 2)
	if br != 0 {
		goto bw
	}
	ds = 0
bx:
	if br != 0 {
		goto by
	}
	dt = bq
bz:
	bs = a9<<5 | base.B2i32(bk != dn) | dp | dq | dr | ds + base.B2i32(1 < uint32(dt))
C:
	gu = base.I32_div_s(bs+7, int32(8))
	gv = Fn15867(m, l1, gu, d+-40)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	if gv == 0 {
		S = c4
		goto p
	}
	gx = Fn15872(m, l1)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	if gx != 0 {
		goto bA
	}
	S = c4
p:
	Fn14959(m)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	Fn14960(m, 8977723, S, 8845868)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	bt = 0
	Fn13931(m, l0, 80, 786691, bt, bt)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	f = bt
	g = 0
	h = i
	goto c
bA:
	T = *(*int32)(unsafe.Add(a, uint32(ao)))
	du = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dv = 0
	bu = Fn14336(m, T)
	a = m.M
	bv = base.I32_div_s(bu+7, int32(8))
	dw = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if dw == dv {
		goto bB
	}
	if uint32(bu+14) < 15 {
		goto i
	}
	dx = 1
	dy = 0
	gC = *(*int32)(unsafe.Add(a, uint32(T)+4))
	dz = 2
	bw = dy - gC<<(uint(dz)%32)
	D = dy
	bx = bv
	dA = dv
bC:
	dB = 31
	gD = *(*int32)(unsafe.Add(a, uint32(T)))
	gE = *(*int32)(unsafe.Add(a, uint32(gD+D&-4)))
	dC = 255
	dD = bw >> (uint(dB) % 32) & int32(uint32(gE)>>(uint(D<<3)%32)) & dC
	dE = dD + dA
	*(*uint8)(unsafe.Add(a, uint32(bx+(du-dx)))) = uint8(dE)
	dF = 1
	dG = bx - dF
	if dG != 0 {
		bw = bw + dF
		D = int32(uint32(D+(dx-dw<<(uint(dz)%32)))>>(uint(dB)%32)) + D
		bx = dG
		dA = base.B2i32(uint32(dE&dC) < uint32(dD))
		goto bC
	}
i:
	dH = s + 4
	if dH != 16 {
		s = dH
		goto as
	}
	goto au
aC:
	cd = 2
	goto aD
aE:
	ce = cd
	goto aF
aG:
	S = 3054
	goto p
aH:
	cf = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if 0 < cf {
		goto bD
	}
	cv = ap
bE:
	if aq != 0 {
		goto bF
	}
	cw = 0
bG:
	aK = cw
	goto A
bD:
	gg = *(*int32)(unsafe.Add(a, uint32(A)))
	as = gg
	O = ar
	cg = ap
	ch = cf
	ci = ap
bH:
	if O != 0 {
		goto bI
	}
	at = -1
bJ:
	cj = 0
	ck = 16
	au = *(*int32)(unsafe.Add(a, uint32(as)))
	av = int32(uint32(au) >> (uint(ck) % 32))
	if av != 0 {
		goto bK
	}
	cl = cj
bL:
	cm = 0
	if av != 0 {
		goto bM
	}
	aw = au
bN:
	ax = int32(uint32(aw) >> 8)
	if ax != 0 {
		goto bO
	}
	cn = cm
bP:
	if ax != 0 {
		goto bQ
	}
	ay = aw
bR:
	az = int32(uint32(ay) >> 4)
	if az != 0 {
		goto bS
	}
	co = 0
bT:
	if az != 0 {
		goto bU
	}
	aA = ay
bV:
	aB = int32(uint32(aA) >> 2)
	if aB != 0 {
		goto bW
	}
	cp = 0
bX:
	if aB != 0 {
		goto bY
	}
	cq = aA
bZ:
	if O != 0 {
		goto b0
	}
	cr = cl | base.B2i32(au != cm) | cn | co | cp + base.B2i32(1 < uint32(cq))
b1:
	cs = (at^-1)&32 + cg + cr
	ct = 1
	cu = ch - ct
	if cu != 0 {
		as = as + 4
		O = O - ct
		cg = cs
		ch = cu
		ci = at
		goto bH
	}
	cv = cs
	goto bE
bI:
	at = ci
	goto bJ
bK:
	cl = ck
	goto bL
bM:
	aw = av
	goto bN
bO:
	cn = 8
	goto bP
bQ:
	ay = ax
	goto bR
bS:
	co = 4
	goto bT
bU:
	aA = az
	goto bV
bW:
	cp = 2
	goto bX
bY:
	cq = aB
	goto bZ
b0:
	cr = cj
	goto b1
bF:
	cw = cv
	goto bG
aI:
	aK = 0
	goto A
aJ:
	cz = cy
	goto aK
aL:
	aE = aD
	goto aM
aN:
	cA = 8
	goto aO
aP:
	aG = aF
	goto aQ
aR:
	cB = 4
	goto aS
aT:
	aI = aH
	goto aU
aV:
	cC = 2
	goto aW
aX:
	cD = aJ
	goto aY
aZ:
	cE = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if 0 < cE {
		goto b2
	}
	cU = aL
b3:
	if aM != 0 {
		goto b4
	}
	cV = 0
b5:
	a6 = cV
	goto B
b2:
	gj = *(*int32)(unsafe.Add(a, uint32(B)))
	aO = gj
	P = aN
	cF = aL
	cG = cE
	cH = aL
b6:
	if P != 0 {
		goto b7
	}
	aP = -1
b8:
	cI = 0
	cJ = 16
	aQ = *(*int32)(unsafe.Add(a, uint32(aO)))
	aR = int32(uint32(aQ) >> (uint(cJ) % 32))
	if aR != 0 {
		goto b9
	}
	cK = cI
ca:
	cL = 0
	if aR != 0 {
		goto cb
	}
	aS = aQ
cc:
	aT = int32(uint32(aS) >> 8)
	if aT != 0 {
		goto cd
	}
	cM = cL
ce:
	if aT != 0 {
		goto cf
	}
	aU = aS
cg:
	aV = int32(uint32(aU) >> 4)
	if aV != 0 {
		goto ch
	}
	cN = 0
ci:
	if aV != 0 {
		goto cj
	}
	aW = aU
ck:
	aX = int32(uint32(aW) >> 2)
	if aX != 0 {
		goto cl
	}
	cO = 0
cm:
	if aX != 0 {
		goto cn
	}
	cP = aW
co:
	if P != 0 {
		goto cp
	}
	cQ = cK | base.B2i32(aQ != cL) | cM | cN | cO + base.B2i32(1 < uint32(cP))
cq:
	cR = (aP^-1)&32 + cF + cQ
	cS = 1
	cT = cG - cS
	if cT != 0 {
		aO = aO + 4
		P = P - cS
		cF = cR
		cG = cT
		cH = aP
		goto b6
	}
	cU = cR
	goto b3
b7:
	aP = cH
	goto b8
b9:
	cK = cJ
	goto ca
cb:
	aS = aR
	goto cc
cd:
	cM = 8
	goto ce
cf:
	aU = aT
	goto cg
ch:
	cN = 4
	goto ci
cj:
	aW = aV
	goto ck
cl:
	cO = 2
	goto cm
cn:
	cP = aX
	goto co
cp:
	cQ = cI
	goto cq
b4:
	cV = cU
	goto b5
a0:
	a6 = 0
	goto B
a1:
	cY = cX
	goto a2
a3:
	a0 = aZ
	goto a4
a5:
	cZ = 8
	goto a6
a7:
	a2 = a1
	goto a8
a9:
	c0 = 4
	goto ba
bb:
	a4 = a3
	goto bc
bd:
	c1 = 2
	goto be
bf:
	c2 = a5
	goto bg
bh:
	S = 3068
	goto p
bi:
	c5 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if 0 < c5 {
		goto cr
	}
	dl = a7
cs:
	if a8 != 0 {
		goto ct
	}
	dm = 0
cu:
	bs = dm
	goto C
cr:
	gs = *(*int32)(unsafe.Add(a, uint32(C)))
	ba = gs
	R = a9
	c6 = a7
	c7 = c5
	c8 = a7
cv:
	if R != 0 {
		goto cw
	}
	bb = -1
cx:
	c9 = 0
	da = 16
	bc = *(*int32)(unsafe.Add(a, uint32(ba)))
	bd = int32(uint32(bc) >> (uint(da) % 32))
	if bd != 0 {
		goto cy
	}
	db = c9
cz:
	dc = 0
	if bd != 0 {
		goto cA
	}
	be = bc
cB:
	bf = int32(uint32(be) >> 8)
	if bf != 0 {
		goto cC
	}
	dd = dc
cD:
	if bf != 0 {
		goto cE
	}
	bg = be
cF:
	bh = int32(uint32(bg) >> 4)
	if bh != 0 {
		goto cG
	}
	de = 0
cH:
	if bh != 0 {
		goto cI
	}
	bi = bg
cJ:
	bj = int32(uint32(bi) >> 2)
	if bj != 0 {
		goto cK
	}
	df = 0
cL:
	if bj != 0 {
		goto cM
	}
	dg = bi
cN:
	if R != 0 {
		goto cO
	}
	dh = db | base.B2i32(bc != dc) | dd | de | df + base.B2i32(1 < uint32(dg))
cP:
	di = (bb^-1)&32 + c6 + dh
	dj = 1
	dk = c7 - dj
	if dk != 0 {
		ba = ba + 4
		R = R - dj
		c6 = di
		c7 = dk
		c8 = bb
		goto cv
	}
	dl = di
	goto cs
cw:
	bb = c8
	goto cx
cy:
	db = da
	goto cz
cA:
	be = bd
	goto cB
cC:
	dd = 8
	goto cD
cE:
	bg = bf
	goto cF
cG:
	de = 4
	goto cH
cI:
	bi = bh
	goto cJ
cK:
	df = 2
	goto cL
cM:
	dg = bj
	goto cN
cO:
	dh = c9
	goto cP
ct:
	dm = dl
	goto cu
bj:
	bs = 0
	goto C
bk:
	dp = do
	goto bl
bm:
	bm = bl
	goto bn
bo:
	dq = 8
	goto bp
bq:
	bo = bn
	goto br
bs:
	dr = 4
	goto bt
bu:
	bq = bp
	goto bv
bw:
	ds = 2
	goto bx
by:
	dt = br
	goto bz
bB:
	if uint32(bu+14) < 15 {
		goto i
	}
	if bv == 0 {
		goto i
	}
	base.MemoryFill(m, du, int32(0), bv)
	goto i
av:
	gF = Fn15882(m, l1, 3, 1)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	if gF == 0 {
		goto D
	}
	gH = Fn15882(m, l1, base.I64_extend_i32_u(L), 2)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	if gH == 0 {
		goto D
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	gK = Fn15885(m, l1, gJ, N, 1)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	if gK != 0 {
		goto cQ
	}
D:
	Fn14959(m)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	Fn14960(m, 8977723, 3094, 8845868)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	by = 0
	Fn13931(m, l0, 80, 786691, by, by)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	f = by
	g = 0
	h = i
	goto c
cQ:
	gP = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn15841(m, gP, 8977723, 3097)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	goto aw
E:
	if dL == 0 {
		dO = 1
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN
	dP = 1
	goto aA
ax:
	gS = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if gS == 0 {
		goto cR
	}
	gT = *(*int32)(unsafe.Add(a, uint32(n)+16))
	dM = Fn13430(m, V, gT)
	a = m.M
	if dM != 0 {
		dN = dM
		goto E
	}
	goto ay
cR:
	dN = 0
	goto E
aB:
	o = 3115
	p = E
	goto d
z:
	dS = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if dS != 0 {
		goto cS
	}
	dT = 0
cT:
	g3 = *(*int32)(unsafe.Add(a, uint32(V)))
	g4 = *(*int32)(unsafe.Add(a, uint32(V)+672))
	g5 = Fn15475(m, t, d+-36, dT, g3, g4, dI, 0)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	if g5 <= 0 {
		goto cU
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if g7 == 912 {
		goto cV
	}
cW:
	he = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	hf = *(*int32)(unsafe.Add(a, uint32(he)+4))
	hg = *(*int32)(unsafe.Add(a, uint32(b)+20))
	hh = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bB = Fn14002(m, l0, d+-60, hf+hg, hh)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	if bB == 0 {
		e = i
		goto b
	}
	hj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hk = Fn15483(m, t, 0, b, hj, bB)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	if hk <= 0 {
		goto j
	}
	hm = *(*int32)(unsafe.Add(a, uint32(b)))
	bC = d + -52
	dW = 0
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if hn&1 != 0 {
		U = dW
		goto q
	}
	ho = Fn15868(m, l1, hm+2, bC)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	if ho == 0 {
		U = dW
		goto q
	}
	dX = 1
	dY = *(*int32)(unsafe.Add(a, uint32(bC)))
	if dY == 0 {
		U = dX
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = dY + 2
	U = dX
q:
	if U == 0 {
		goto j
	}
	hq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	hr = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hs = Fn15483(m, t, hq, b, hr, bB)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	if hs <= 0 {
		goto j
	}
	hu = *(*int32)(unsafe.Add(a, uint32(b)))
	hv = Fn15869(m, l1, hu, d+-56, 2)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	if hv == 0 {
		goto j
	}
	hx = *(*int32)(unsafe.Add(a, uint32(b)+12))
	hy = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if hx == hy {
		goto N
	}
j:
	hz = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn15841(m, hz, 8977723, 3152)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	o = 3153
	p = 786691
	goto d
cS:
	g1 = Fn15109(m, dS)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	dT = g1
	goto cT
cU:
	o = 3129
	p = E
	goto d
cV:
	dU = 524294
	dV = 3135
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	g9 = Fn16395(m, g8, 6)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	if g9 <= 0 {
		o = dV
		p = dU
		goto d
	}
	hb = *(*int32)(unsafe.Add(a, uint32(b)+28))
	hc = Fn16400(m, hb, -1)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	if hc <= 0 {
		o = dV
		p = dU
		goto d
	}
	goto cW
M:
	hK = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn14339(m, hK)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	hM = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn14339(m, hM)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	hO = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn14339(m, hO)
	a = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn14339(m, hQ)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	goto r
	goto r
}
func Fn19886(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var t, bO, b, u, aA, n, bP, bQ, bR, bS, bT, bU, bV, bW, aB, o int32
	var aC, C, aD, bX, W, D, bY, E, aE, bZ, b0, aF, b1, aG, b2, F int32
	var b3, b4, b5, b6, aH, b7, b8, b9, G, ca, cb, cc, cd, ce, X, cf int32
	var cg, ch, Y, aI, ci, cj, aJ, ck, H, I, J, c, Z, aa, cl, ab int32
	var j, cm, aK, aL, cn, co, cp, cq, cr, ac, h, cs, ct, cu, cv, cw int32
	var aM, cx, K, cy, cz, ad, cA, aN, cB, ae, cC, cD, cE, cF, g, aO int32
	var aP, aQ, aR, aS, cG, aT, cH, cI, cJ, cK, aU, af, aV, v, cL, w int32
	var cM, cN, cO, cP, aW, p, aX, L, aY, cQ, ag, N, cR, ah, aZ, cS int32
	var e, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, ai, O int32
	var c6, aj, a0, a1, a2, a3, c7, c8, c9, a4, da, x, q, ak, al, db int32
	var dc, dd, a5, a6, am, an, ao, P, a7, i, de, df, dg, dh, di, a8 int32
	var dj, Q, dk, dl, ap, dm, a9, dn, r, do, y, dp, dq, dr, ds, aq int32
	var k, dt, du, R, ar, ba, bb, bc, dv, bd, S, be, dw, dx, bf, bg int32
	var dy, bh, as, bi, bj, dz, dA, dB, dC, dD, at, dE, dF, dG, dH, dI int32
	var dJ, bk, l, bl, T, dK, dL, dM, dN, bm, dO, dP, dQ, U, dR, dS int32
	var dT, dU, dV, au, dW, dX, dY, av, dZ, d0, bn, d1, d, bo, d2, aw int32
	var d3, bp, d4, d5, d6, bq, br, d7, d8, d9, V, bs, ea, bt, eb, ec int32
	var ed, bu, ax, bv, bw, bx, by, ee, ef, eg, bz, eh, z, ei, ej, ek int32
	var bA, ay, bB, bC, bD, bE, el, em, en, bF, eo, A, az, ep, eq, er int32
	var es, et, eu, ev, ew, ex, ey, f int32
	var s, ez, eA, eB, eC, bG, bH, bI, bJ, eD, eE, eF, eG, eH, eI, eJ int64
	var eK, eL, eM, bK, bL, bM, bN, eN, eO, B int64
	_, _, _, _, _, _, _, _ = cg, cY, c0, dc, dq, dX, et, ev
	t = 0
	bO = m.G0
	b = bO - 1328
	m.G0 = b
	u = l3 & 1048320
	aA = l3 & 4
	if aA == t {
		n = t
		goto g
	}
	if u == 2048 {
		n = 1
		goto g
	}
	if u == 16384 {
		n = 1
		goto g
	}
	if u == 524288 {
		n = 1
		goto g
	}
	n = 0
g:
	bP = int32(*(*uint8)(unsafe.Add(a, _consts[113])))
	if bP != 0 {
		goto t
	}
	bQ = 1
	*(*uint8)(unsafe.Add(a, _consts[113])) = uint8(bQ)
	bR = Fn19861(m)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[114])) = 0
t:
	*(*int32)(unsafe.Add(a, uint32(l2)+48)) = 0
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l2)+40)) = s
	*(*int64)(unsafe.Add(a, uint32(l2)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l2))) = s
	if u == 256 {
		goto D
	}
	aF = -1
	if l1 != 0 {
		J = aF
		c = l1
		goto u
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aG = Fn19887(m, b1, b+128)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if aG != 0 {
		f = aG
		goto b
	}
	J = aF
	c = b + 128
u:
	Z = l3 & 1
	aa = l3 & 8
	if 0 <= J {
		x = l3
		q = J
		ak = Z
		goto j
	}
	if l3&526336 != 0 {
		goto E
	}
	if aa != 0 {
		g = 384
		goto c
	}
	ac = 0
	if l3&64 == ac {
		g = ac
		goto c
	}
	if c == 0 {
		goto k
	}
	h = c + 1
F:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(h-2))))
	if cs != 0 {
		goto l
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(h-3))))
	if ct != 0 {
		goto l
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(h-4))))
	if cu != 0 {
		goto l
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(h-5))))
	if cv == 0 {
		goto G
	}
l:
	h = h - 1
	goto F
a:
	return 0
b:
	m.G0 = b + 1328
	return f
h:
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = I
	J = H
	c = l1
	goto u
d:
	F = 7
	b3 = Fn19861(m)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if b3 != 0 {
		f = F
		goto b
	}
	b5 = *(*int32)(unsafe.Add(a, _consts[115]))
	if b5 != 0 {
		goto H
	}
	cj = *(*int32)(unsafe.Add(a, _consts[116]))
	aJ = m.T0[cj].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if aJ == 0 {
		f = F
		goto b
	}
	H = -1
	I = aJ
	goto h
D:
	bT = *(*int32)(unsafe.Add(a, _consts[117]))
	if bT == 0 {
		goto d
	}
	bU = *(*int32)(unsafe.Add(a, _consts[118]))
	bV = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, l1, b+128)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if bV != 0 {
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, _consts[117]))
	if aB == 0 {
		goto d
	}
	ez = *(*int64)(unsafe.Add(a, uint32(b)+136))
	eA = *(*int64)(unsafe.Add(a, uint32(b)+128))
	o = aB
I:
	eB = *(*int64)(unsafe.Add(a, uint32(o)))
	if eA == eB {
		goto J
	}
K:
	aC = *(*int32)(unsafe.Add(a, uint32(o)+44))
	if aC != 0 {
		o = aC
		goto I
	}
	goto d
L:
	C = *(*int32)(unsafe.Add(a, uint32(o)+32))
	if C == 0 {
		goto d
	}
	aD = l3 & 3
	bX = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if aD == bX {
		goto M
	}
	W = C
N:
	D = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if D == 0 {
		goto d
	}
	bY = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if bY != aD {
		W = D
		goto N
	}
	E = D
	aE = W + 8
O:
	bZ = *(*int32)(unsafe.Add(a, uint32(E)+8))
	*(*int32)(unsafe.Add(a, uint32(aE))) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(E)))
	H = b0
	I = E
	goto h
J:
	eC = *(*int64)(unsafe.Add(a, uint32(o)+8))
	if eC == ez {
		goto L
	}
	goto K
M:
	E = C
	aE = o + 32
	goto O
H:
	b6 = *(*int32)(unsafe.Add(a, _consts[119]))
	aH = m.T0[b6].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, _consts[120]))
	if uint32(b8) <= 11 {
		goto P
	}
Q:
	bG = *(*int64)(unsafe.Add(a, _consts[121]))
	if bG <= 0 {
		goto m
	}
	bH = base.I64_extend_i32_s(aH)
	bI = int64(*(*uint32)(unsafe.Add(a, _consts[122])))
	if bG-bH <= bI {
		goto R
	}
	*(*int32)(unsafe.Add(a, _consts[123])) = 0
m:
	b9 = *(*int32)(unsafe.Add(a, _consts[116]))
	G = m.T0[b9].(func(*base.Module, int32) int32)(m, aH)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if G == 0 {
		f = F
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, _consts[124]))
	cc = m.T0[cb].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, _consts[122]))
	X = cc + ce
	*(*int32)(unsafe.Add(a, _consts[122])) = X
	cf = *(*int32)(unsafe.Add(a, _consts[125]))
	if uint32(cf) < uint32(X) {
		goto S
	}
T:
	cg = 25702052
	ch = *(*int32)(unsafe.Add(a, _consts[126]))
	Y = ch + 1
	*(*int32)(unsafe.Add(a, _consts[126])) = Y
	aI = -1
	ci = *(*int32)(unsafe.Add(a, _consts[127]))
	if uint32(Y) <= uint32(ci) {
		H = aI
		I = G
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[127])) = Y
	H = aI
	I = G
	goto h
P:
	*(*int32)(unsafe.Add(a, _consts[120])) = 12
	goto Q
R:
	*(*int32)(unsafe.Add(a, _consts[123])) = 1
	bJ = *(*int64)(unsafe.Add(a, _consts[128]))
	if bJ == 0 {
		goto m
	}
	if bI < bJ-bH {
		goto m
	}
	f = F
	goto b
S:
	*(*int32)(unsafe.Add(a, _consts[125])) = X
	goto T
i:
	az = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	if az == 0 {
		f = A
		goto b
	}
	ep = *(*int32)(unsafe.Add(a, _consts[115]))
	if ep != 0 {
		goto U
	}
V:
	ex = *(*int32)(unsafe.Add(a, _consts[129]))
	m.T0[ex].(func(*base.Module, int32))(m, az)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	f = A
	goto b
f:
	ei = *(*int32)(unsafe.Add(a, _consts[130]))
	ej = m.T0[ei].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	if ej != 0 {
		goto W
	}
X:
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = 0
	A = z
	goto i
Y:
	f = 1802
	goto b
j:
	if l4 != 0 {
		goto Z
	}
aa:
	al = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	if al != 0 {
		goto ab
	}
ac:
	if aa != 0 {
		goto ad
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = l1
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = q
	a5 = 2
	a6 = aa << (uint(a5) % 32)
	if ak != 0 {
		goto af
	}
	am = a6
ag:
	if u == 256 {
		goto ah
	}
	an = am | 128
ai:
	if n != 0 {
		goto aj
	}
	ao = an
ak:
	P = ao | x&64
	*(*uint16)(unsafe.Add(a, uint32(l2)+18)) = uint16(P)
	a7 = P << 25 >> 31 & l1
	if a7 == 0 {
		goto n
	}
	i = a7 + 1
al:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(i-2))))
	if de != 0 {
		goto o
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(i-3))))
	if df != 0 {
		goto o
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(i-4))))
	if dg != 0 {
		goto o
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(i-5))))
	if dh == 0 {
		goto am
	}
o:
	i = i - 1
	goto al
c:
	aO = 10
	aP = l3 & 2
	if aP != 0 {
		goto an
	}
	aQ = Z << 26
ao:
	aR = l3<<(uint(aO)%32)&16384 | (aA<<(uint(aO)%32) | aQ) | 16777216
	aS = Fn19889(m, c, aR, g)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if 0 <= aS {
		x = l3
		q = aS
		ak = Z
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, _consts[131]))
	if base.B2i32(aT == 2)&n != 0 {
		goto ap
	}
	aU = aT
aq:
	af = 14
	if aP == 0 {
		O = af
		goto p
	}
	if aU == 31 {
		O = af
		goto p
	}
	aV = l3&-8 | 1
	v = 0
	cL = m.G0
	w = cL - 144
	m.G0 = w
	cM = *(*int32)(unsafe.Add(a, _consts[117]))
	if cM == v {
		e = v
		goto e
	}
	cN = *(*int32)(unsafe.Add(a, _consts[118]))
	cO = m.T0[cN].(func(*base.Module, int32, int32) int32)(m, c, w)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	if cO != 0 {
		e = v
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, _consts[117]))
	if aW == 0 {
		e = v
		goto e
	}
	eD = *(*int64)(unsafe.Add(a, uint32(w)+8))
	eE = *(*int64)(unsafe.Add(a, uint32(w)))
	p = aW
ar:
	eF = *(*int64)(unsafe.Add(a, uint32(p)))
	if eE == eF {
		goto as
	}
at:
	aX = *(*int32)(unsafe.Add(a, uint32(p)+44))
	if aX != 0 {
		p = aX
		goto ar
	}
	e = v
e:
	m.G0 = w + 144
	if e != 0 {
		goto au
	}
	c4 = Fn19889(m, c, aR&151011328|67108864, g)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	ai = c4
av:
	if 0 <= ai {
		x = aV
		q = ai
		ak = 1
		goto j
	}
	O = af
p:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 46904
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8831612
	Fn19851(m, 14, 9005116, b+32)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, _consts[131]))
	a0 = *(*int32)(unsafe.Add(a, _consts[132]))
	if a0 == 0 {
		goto aw
	}
	a2 = a0
ax:
	if uint32(aj) <= 76 {
		goto ay
	}
	a3 = 0
az:
	c7 = int32(*(*uint16)(unsafe.Add(a, uint32(a3<<1)+uint32(_consts[133]))))
	c8 = *(*int32)(unsafe.Add(a, uint32(a2)+20))
	c9 = Fn27816(m, c7+24457136, c8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+16))) = c9
	if c != 0 {
		goto aA
	}
	a4 = 9355702
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8685288
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(b))) = 46904
	Fn19851(m, 14, 8578844, b)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	A = O
	goto i
E:
	if c != 0 {
		goto aC
	}
	ab = 0
aD:
	if uint32(ab) < 2 {
		g = t
		goto c
	}
	j = ab - 1
aE:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(j+c))))
	switch cm - 45 {
	case 0:
		goto aF
	case 1:
		g = t
		goto c
	default:
	}
	aK = 1
	if 3 <= j+aK {
		j = j - aK
		goto aE
	}
	g = t
	goto c
aC:
	cl = Fn27955(m, c)
	a = m.M
	ab = cl & 1073741823
	goto aD
aF:
	if j != 0 {
		goto aG
	}
aH:
	aL = b + 656
	cn = 0
	*(*uint8)(unsafe.Add(a, uint32(aL+j))) = uint8(cn)
	co = *(*int32)(unsafe.Add(a, _consts[118]))
	cp = m.T0[co].(func(*base.Module, int32, int32) int32)(m, aL, b+1184)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if cp != 0 {
		goto Y
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b)+1208))
	g = cr & 511
	goto c
aG:
	base.MemoryCopy(m, b+656, c, j)
	goto aH
v:
	if ae == 0 {
		g = ac
		goto c
	}
	cC = *(*int32)(unsafe.Add(a, _consts[118]))
	cD = m.T0[cC].(func(*base.Module, int32, int32) int32)(m, ae, b+656)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if cD != 0 {
		f = 1802
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, uint32(b)+680))
	g = cF & 511
	goto c
k:
	ae = 0
	goto v
G:
	cw = Fn27955(m, h-1)
	a = m.M
	aM = h + cw&1073741823
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if cx == 0 {
		goto k
	}
	K = aM
aI:
	cy = Fn27948(m, K, 8768710)
	a = m.M
	cz = Fn27955(m, K)
	a = m.M
	ad = K + cz&1073741823 + 1
	if cy == 0 {
		goto aJ
	}
	cA = Fn27955(m, ad)
	a = m.M
	aN = ad + cA&1073741823
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+1)))
	if cB != 0 {
		K = aN + 1
		goto aI
	}
	goto k
aJ:
	ae = ad
	goto v
an:
	aQ = 335544320
	goto ao
ap:
	cH = *(*int32)(unsafe.Add(a, _consts[134]))
	cI = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, c, 0)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if cI != 0 {
		O = 1544
		goto p
	}
	cK = *(*int32)(unsafe.Add(a, _consts[131]))
	aU = cK
	goto aq
aK:
	L = *(*int32)(unsafe.Add(a, uint32(p)+32))
	if L == 0 {
		goto aL
	}
	aY = aV & 3
	cQ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if aY == cQ {
		goto aM
	}
	ag = L
aN:
	N = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if N != 0 {
		goto aO
	}
	e = 0
	goto e
as:
	eG = *(*int64)(unsafe.Add(a, uint32(p)+8))
	if eG == eD {
		goto aK
	}
	goto at
aL:
	e = 0
	goto e
aM:
	ah = L
	aZ = p + 32
aP:
	cS = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cS
	e = ah
	goto e
aQ:
	ah = N
	aZ = ag + 8
	goto aP
aO:
	cR = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if aY != cR {
		ag = N
		goto aN
	}
	goto aQ
au:
	cT = *(*int32)(unsafe.Add(a, uint32(e)))
	cU = *(*int32)(unsafe.Add(a, _consts[115]))
	if cU != 0 {
		goto aR
	}
aS:
	c2 = *(*int32)(unsafe.Add(a, _consts[129]))
	m.T0[c2].(func(*base.Module, int32))(m, e)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	ai = cT
	goto av
aR:
	cV = *(*int32)(unsafe.Add(a, _consts[124]))
	cW = m.T0[cV].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	cY = 25702016
	cZ = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int32)(unsafe.Add(a, _consts[122])) = cZ - cW
	c0 = 25702052
	c1 = *(*int32)(unsafe.Add(a, _consts[126]))
	*(*int32)(unsafe.Add(a, _consts[126])) = c1 - 1
	goto aS
aw:
	a1 = 25709480
	*(*int32)(unsafe.Add(a, _consts[132])) = a1
	a2 = a1
	goto ax
ay:
	a3 = aj
	goto az
aA:
	a4 = c
	goto aB
Z:
	*(*int32)(unsafe.Add(a, uint32(l4))) = x
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(al))) = q
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = x & 3
	goto ac
ad:
	db = *(*int32)(unsafe.Add(a, _consts[135]))
	dc = m.T0[db].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto ae
af:
	am = a6 | a5
	goto ag
ah:
	an = am
	goto ai
aj:
	ao = an | 8
	goto ak
w:
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dA = Fn27948(m, dz, 8714899)
	a = m.M
	if dA == 0 {
		goto aT
	}
aU:
	if 127 < uint32(ao) {
		V = 23765136
		goto q
	}
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	at = m.T0[dD].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	if at == 23765060 {
		goto aV
	}
	if at != 23765212 {
		V = at
		goto q
	}
	d4 = Fn27955(m, l1)
	a = m.M
	d5 = Fn19861(m)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	if d5 != 0 {
		goto x
	}
	bq = d4 + 6
	br = Fn19863(m, base.I64_extend_i32_s(bq))
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	if br == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l1
	d8 = Fn19882(m, bq, br, 8722917, b+112)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = d8
	V = 23765212
q:
	*(*int32)(unsafe.Add(a, uint32(l2))) = V
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = bs
	Fn19891(m, l2)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	f = bs
	goto b
y:
	if r != 0 {
		goto aW
	}
aX:
	bi = P | 16
	*(*uint16)(unsafe.Add(a, uint32(l2)+18)) = uint16(bi)
	bj = bi
	goto w
n:
	r = 0
	goto y
am:
	di = Fn27955(m, i-1)
	a = m.M
	a8 = i + di&1073741823
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	if dj == 0 {
		goto n
	}
	Q = a8
aY:
	dk = Fn27948(m, Q, 8422473)
	a = m.M
	dl = Fn27955(m, Q)
	a = m.M
	ap = Q + dl&1073741823 + 1
	if dk == 0 {
		goto aZ
	}
	dm = Fn27955(m, ap)
	a = m.M
	a9 = ap + dm&1073741823
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+1)))
	if dn != 0 {
		Q = a9 + 1
		goto aY
	}
	goto n
aZ:
	r = ap
	goto y
aW:
	do = m.G0
	y = do - 16
	m.G0 = y
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if 246 <= uint32((dp-58)&255) {
		goto a0
	}
	ds = Fn27955(m, r)
	a = m.M
	aq = ds & 1073741823
	k = 0
a1:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[136]))))
	if aq != dt {
		goto r
	}
	if aq != 0 {
		goto a2
	}
a3:
	if uint32(k) <= 5 {
		goto z
	}
r:
	bh = k + 1
	if bh != 8 {
		k = bh
		goto a1
	}
	as = 1
A:
	m.G0 = y + 16
	if as&255 == 0 {
		bj = P
		goto w
	}
	goto aX
a0:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = 0
	dq = Fn20039(m, r, y+12)
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(y)+12))
	as = dr
	goto A
z:
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[137]))))
	as = dy
	goto A
B:
	if bf != bg {
		goto r
	}
	if 0|base.B2i32(uint32(k) < 6) == 0 {
		goto r
	}
	goto z
a4:
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(dw)+uint32(_consts[138]))))
	bf = 0
	bg = dx
	goto B
a2:
	du = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[139]))))
	R = r
	ar = du + 23784816
	ba = aq + 1
a5:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if bb == 0 {
		goto a4
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+uint32(_consts[138]))))
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(dv)+uint32(_consts[138]))))
	if bc != bd {
		bf = bc
		bg = bd
		goto B
	}
	S = 1
	be = ba - S
	if uint32(S) < uint32(be) {
		R = R + S
		ar = ar + S
		ba = be
		goto a5
	}
	goto a3
aT:
	dB = bj | 1
	*(*uint16)(unsafe.Add(a, uint32(l2)+18)) = uint16(dB)
	goto aU
x:
	*(*int64)(unsafe.Add(a, uint32(l2)+20)) = 0
	bt = 7
	eb = *(*int32)(unsafe.Add(a, _consts[130]))
	ec = m.T0[eb].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	if ec == 0 {
		A = bt
		goto i
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	ax = *(*int32)(unsafe.Add(a, _consts[131]))
	bv = *(*int32)(unsafe.Add(a, _consts[132]))
	if bv == 0 {
		goto a6
	}
	bx = bv
a7:
	if uint32(ax) <= 76 {
		goto a8
	}
	by = 0
a9:
	ee = int32(*(*uint16)(unsafe.Add(a, uint32(by<<1)+uint32(_consts[133]))))
	ef = *(*int32)(unsafe.Add(a, uint32(bx)+20))
	eg = Fn27816(m, ee+24457136, ef)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+96))) = eg
	if bu != 0 {
		goto ba
	}
	bz = 9355702
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 8798107
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 46447
	Fn19851(m, 4106, 8578844, b+80)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	A = bt
	goto i
aV:
	dF = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	dG = *(*int32)(unsafe.Add(a, _consts[140]))
	dH = m.T0[dG].(func(*base.Module, int32, int32) int32)(m, dF, b+656)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	if dH != 0 {
		goto bc
	}
	eH = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = eI
	bk = *(*int32)(unsafe.Add(a, _consts[117]))
	if bk != 0 {
		goto bd
	}
be:
	T = 7
	dK = Fn19861(m)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	if dK != 0 {
		z = T
		goto f
	}
	dM = *(*int32)(unsafe.Add(a, _consts[115]))
	if dM != 0 {
		goto bf
	}
	d0 = *(*int32)(unsafe.Add(a, _consts[116]))
	bn = m.T0[d0].(func(*base.Module, int32) int32)(m, 56)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	if bn == 0 {
		z = T
		goto f
	}
	d = bn
C:
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(d))) = eO
	B = 0
	*(*int64)(unsafe.Add(a, uint32(d+48))) = B
	*(*int64)(unsafe.Add(a, uint32(d+40))) = B
	*(*int64)(unsafe.Add(a, uint32(d+32))) = B
	*(*int64)(unsafe.Add(a, uint32(d+24))) = B
	bo = d + 16
	*(*int64)(unsafe.Add(a, uint32(bo))) = B
	d2 = int32(*(*uint8)(unsafe.Add(a, _consts[141])))
	if d2 != 0 {
		goto bg
	}
bh:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	aw = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aw
	if aw != 0 {
		goto bi
	}
bj:
	*(*int32)(unsafe.Add(a, _consts[117])) = d
	bp = d
bk:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = bp
	V = 23765060
	goto q
bc:
	dJ = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = dJ
	z = 10
	goto f
bl:
	d3 = *(*int32)(unsafe.Add(a, uint32(l)+36))
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = d3 + 1
	bp = l
	goto bk
bd:
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	l = bk
bm:
	eK = *(*int64)(unsafe.Add(a, uint32(l)))
	eL = *(*int64)(unsafe.Add(a, uint32(b+1192)))
	eM = *(*int64)(unsafe.Add(a, uint32(l+8)))
	if eJ^eK|(eL^eM) == 0 {
		goto bl
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l)+44))
	if bl != 0 {
		l = bl
		goto bm
	}
	goto be
bf:
	dN = *(*int32)(unsafe.Add(a, _consts[119]))
	bm = m.T0[dN].(func(*base.Module, int32) int32)(m, 56)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	dP = *(*int32)(unsafe.Add(a, _consts[120]))
	if uint32(dP) <= 55 {
		goto bn
	}
bo:
	bK = *(*int64)(unsafe.Add(a, _consts[121]))
	if bK <= 0 {
		goto s
	}
	bL = base.I64_extend_i32_s(bm)
	bM = int64(*(*uint32)(unsafe.Add(a, _consts[122])))
	if bK-bL <= bM {
		goto bp
	}
	*(*int32)(unsafe.Add(a, _consts[123])) = 0
s:
	dQ = *(*int32)(unsafe.Add(a, _consts[116]))
	U = m.T0[dQ].(func(*base.Module, int32) int32)(m, bm)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	if U == 0 {
		z = T
		goto f
	}
	dS = *(*int32)(unsafe.Add(a, _consts[124]))
	dT = m.T0[dS].(func(*base.Module, int32) int32)(m, U)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	dV = *(*int32)(unsafe.Add(a, _consts[122]))
	au = dT + dV
	*(*int32)(unsafe.Add(a, _consts[122])) = au
	dW = *(*int32)(unsafe.Add(a, _consts[125]))
	if uint32(dW) < uint32(au) {
		goto bq
	}
br:
	dX = 25702052
	dY = *(*int32)(unsafe.Add(a, _consts[126]))
	av = dY + 1
	*(*int32)(unsafe.Add(a, _consts[126])) = av
	dZ = *(*int32)(unsafe.Add(a, _consts[127]))
	if uint32(av) <= uint32(dZ) {
		d = U
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[127])) = av
	d = U
	goto C
bn:
	*(*int32)(unsafe.Add(a, _consts[120])) = 56
	goto bo
bp:
	*(*int32)(unsafe.Add(a, _consts[123])) = 1
	bN = *(*int64)(unsafe.Add(a, _consts[128]))
	if bN == 0 {
		goto s
	}
	if bN-bL <= bM {
		z = T
		goto f
	}
	goto s
bq:
	*(*int32)(unsafe.Add(a, _consts[125])) = au
	goto br
bg:
	*(*int32)(unsafe.Add(a, uint32(bo))) = 8
	goto bh
bi:
	*(*int32)(unsafe.Add(a, uint32(aw)+48)) = d
	goto bj
a6:
	bw = 25709480
	*(*int32)(unsafe.Add(a, _consts[132])) = bw
	bx = bw
	goto a7
a8:
	by = ax
	goto a9
ba:
	bz = bu
	goto bb
W:
	bA = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	ay = *(*int32)(unsafe.Add(a, _consts[131]))
	bB = *(*int32)(unsafe.Add(a, _consts[132]))
	if bB == 0 {
		goto bs
	}
	bD = bB
bt:
	if uint32(ay) <= 76 {
		goto bu
	}
	bE = 0
bv:
	el = int32(*(*uint16)(unsafe.Add(a, uint32(bE<<1)+uint32(_consts[133]))))
	em = *(*int32)(unsafe.Add(a, uint32(bD)+20))
	en = Fn27816(m, el+24457136, em)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b - -64))) = en
	if bA != 0 {
		goto bw
	}
	bF = 9355702
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8798107
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 46355
	Fn19851(m, 4106, 8578844, b+48)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	goto X
bs:
	bC = 25709480
	*(*int32)(unsafe.Add(a, _consts[132])) = bC
	bD = bC
	goto bt
bu:
	bE = ay
	goto bv
bw:
	bF = bA
	goto bx
U:
	eq = *(*int32)(unsafe.Add(a, _consts[124]))
	er = m.T0[eq].(func(*base.Module, int32) int32)(m, az)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	et = 25702016
	eu = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int32)(unsafe.Add(a, _consts[122])) = eu - er
	ev = 25702052
	ew = *(*int32)(unsafe.Add(a, _consts[126]))
	*(*int32)(unsafe.Add(a, _consts[126])) = ew - 1
	goto V
}
func Fn19938(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bh, g, b, W, c, X, bi, bj, bk, bl, s, bm, Y, bn, G, Z int32
	var aa, ab, bo, bp, ac, bq, ad, v, br, bs, bt, ae, bu, bv, bw, af int32
	var ag, bx, by, ah, bz, ai, bA, aj, bB, H, h, bC, bD, bE, ak, d int32
	var i, I, J, al, am, bF, bG, y, bH, bI, an, bJ, o, bK, bL, bM int32
	var ao, bN, bO, bP, K, bQ, bR, bS, ap, bT, bU, L, aq, bV, bW, bX int32
	var ar, bY, as, bZ, w, N, b0, b1, b2, b3, b4, b5, p, at, z, b6 int32
	var b7, au, b8, av, b9, ca, cb, cc, cd, ce, aw, cf, cg, ch, ci, A int32
	var ax, cj, ay, ck, az, aA, cl, aB, aC, aD, aE, j, aF, aG, cm, cn int32
	var co, cp, cq, cr, aH, k, cs, ct, cu, cv, cw, cx, aI, cy, cz, aJ int32
	var cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP int32
	var cQ, aK, cR, cS, B, aL, cT, aM, cU, cV, cW, q, cX, cY, aN, aO int32
	var cZ, c0, aP, c1, c2, aQ, c3, c4, C, aR, c5, O, D, aS, c6, c7 int32
	var c8, c9, da, db, aT, aU, dc, e, dd, de, aV, df, dg, aW, dh, di int32
	var dj, t, dk, aX, dl, dm, dn, do, dp, P, dq, aY, dr, ds, aZ, dt int32
	var du, a0, dv, a1, dw, a2, dx, dy, Q, dz, dA, dB, dC, dD, dE, r int32
	var dF, R, dG, dH, x, l, dI, dJ, dK, dL, dM, dN, E, dO, dP, a3 int32
	var dQ, dR, S, dS, T, a4, dT, a5, dU, dV, U, a6, a7, a8, a9, n int32
	var ba, bb, bc, dW, dX, dY, dZ, u, bd, be, d0, d1, d2, d3, d4, d5 int32
	var V, bf, F, d6, bg, d7, d8, d9, ea, f int32
	var eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq int64
	var er int64
	_, _, _, _, _, _, _, _, _ = bW, cu, cw, cy, cE, cK, cM, c9, dn
	bh = m.G0
	g = bh - 16
	m.G0 = g
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if X == 2 {
		goto e
	}
	if base.B2i32(l1 == 0)&base.B2i32(X == 1) != 0 {
		goto e
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(W)+35)))
	if bi&2 == 0 {
		goto n
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	if bj != 0 {
		goto n
	}
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	bl = bk & 65534
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(bl)
n:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	if l1 == 0 {
		goto o
	}
	if s&1 == 0 {
		goto o
	}
	f = 8
b:
	m.G0 = g + 16
	return f
e:
	if l2 != 0 {
		goto C
	}
D:
	F = 0
	if l1 == F {
		f = F
		goto b
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	bg = *(*int32)(unsafe.Add(a, uint32(d6)+504))
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if bg <= d7 {
		f = F
		goto b
	}
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if d8 == 0 {
		f = F
		goto b
	}
	d9 = Fn19940(m, c, bg)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	f = d9
	goto b
o:
	if l1 != 0 {
		goto E
	}
	if s&128 == 0 {
		goto h
	}
p:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ab = bn
F:
	bo = *(*int32)(unsafe.Add(a, uint32(ab)))
	if bo != 0 {
		f = 262
		goto b
	}
h:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if bp == 0 {
		goto q
	}
	ac = 262
	if s&64 != 0 {
		goto G
	}
H:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ad == 0 {
		goto q
	}
	v = ad
I:
	br = *(*int32)(unsafe.Add(a, uint32(v)))
	if br == l0 {
		goto r
	}
	bs = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if bs != 1 {
		goto r
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if bt != 1 {
		f = ac
		goto b
	}
r:
	ae = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if ae != 0 {
		v = ae
		goto I
	}
q:
	bu = s & 65519
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(bu)
	bv = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bv == 0 {
		goto J
	}
K:
	af = b + 36
	ag = 0
L:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bx == 0 {
		goto s
	}
	B = ag
M:
	if l1 == 0 {
		x = B
		goto i
	}
	if B != 0 {
		x = B
		goto i
	}
	aL = 8
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if cT&1 != 0 {
		l = aL
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aM != 0 {
		r = aM
		goto f
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l0)))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(cU)+86)))
	*(*uint8)(unsafe.Add(a, uint32(c)+22)) = uint8(base.B2i32(cV == 2))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if cW != 1 {
		goto t
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+232))
	if q != 0 {
		goto N
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if 5 < uint32(P) {
		goto j
	}
	if int32(1)<<(uint(P)%32)&35 == 0 {
		goto j
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	if dq != 0 {
		goto O
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+64))
	dr = *(*int32)(unsafe.Add(a, uint32(aY)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+28))
	aZ = m.T0[ds].(func(*base.Module, int32, int32) int32)(m, aY, 2)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	if aZ != 0 {
		r = aZ
		goto f
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	a0 = du
P:
	if a0&255 == 5 {
		goto j
	}
	dv = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(dv)
j:
	if l1 < 2 {
		goto k
	}
Q:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if base.B2i32(4 <= uint32(a1))&base.B2i32(a1 != 5) != 0 {
		goto k
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	if dw == 0 {
		goto R
	}
S:
	dA = 4
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(dA)
k:
	dF = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(dF)
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 0
	R = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = R
t:
	dG = Fn19942(m, b)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	x = dG
i:
	if x == 0 {
		goto T
	}
	l = x
d:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	a9 = dI
	n = l
U:
	if a9&255 != 0 {
		goto l
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ba == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+72))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+20))
	Fn19910(m, bb)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	dX = *(*int32)(unsafe.Add(a, uint32(bc)+228))
	er = *(*int64)(unsafe.Add(a, uint32(dX)+16))
	if er != 0 {
		goto l
	}
	Fn19974(m, bc)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
l:
	if n&255 != 5 {
		f = n
		goto b
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if dZ != 0 {
		f = n
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(u)+448))
	if bd == 0 {
		f = n
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(u)+456))
	if be < 0 {
		f = n
		goto b
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(u)+452))
	d1 = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, d0, be)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	if d1 != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(u)+456)) = -1
	f = n
	goto b
W:
	G = Y
X:
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if Z != l0 {
		ab = Z
		goto F
	}
	aa = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if aa != 0 {
		G = aa
		goto X
	}
	goto h
E:
	if s&128 != 0 {
		goto p
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if bm == 2 {
		goto p
	}
	if l1 < 2 {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y != 0 {
		goto W
	}
	goto h
G:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bq != l0 {
		f = ac
		goto b
	}
	goto H
J:
	bw = s | 16
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(bw)
	goto K
u:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if a7 != 0 {
		goto Y
	}
	a8 = 5
Z:
	a9 = a7
	n = a8
	goto U
T:
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if dJ != 0 {
		goto v
	}
	dK = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dK + 1
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if dL == 0 {
		goto v
	}
	dM = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(dM)
	dN = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l0 + 32
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = dN
v:
	if l1 != 0 {
		goto aa
	}
	E = 1
ab:
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(E)
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if uint32(dO) < uint32(E) {
		goto ac
	}
ad:
	if l1 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l0
	dP = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	if 1 < l1 {
		goto ae
	}
	a3 = 0
af:
	dQ = dP&65471 | a3
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(dQ)
	dR = *(*int32)(unsafe.Add(a, uint32(b)+48))
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dS = *(*int32)(unsafe.Add(a, uint32(S)+56))
	T = *(*int32)(unsafe.Add(a, uint32(dS)+28))
	a4 = 8
	if dR == int32(uint32((T^base.I32_rotr(T, int32(16)))&-16711936)>>(uint(a4)%32))^base.I32_rotr(T, a4) {
		goto e
	}
	dT = *(*int32)(unsafe.Add(a, uint32(S)+72))
	a5 = Fn19956(m, dT)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	if a5 != 0 {
		f = a5
		goto b
	}
	dV = *(*int32)(unsafe.Add(a, uint32(S)+56))
	U = *(*int32)(unsafe.Add(a, uint32(b)+48))
	a6 = 8
	*(*int32)(unsafe.Add(a, uint32(dV)+28)) = int32(uint32((U^base.I32_rotr(U, int32(16)))&-16711936)>>(uint(a6)%32)) ^ base.I32_rotr(U, a6)
	goto e
s:
	by = *(*int32)(unsafe.Add(a, uint32(b)))
	ah = Fn20164(m, by)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if ah != 0 {
		l = ah
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	bA = *(*int32)(unsafe.Add(a, uint32(ai)+220))
	aj = m.T0[bA].(func(*base.Module, int32, int32, int32, int32) int32)(m, ai, 1, g+12, 0)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if aj != 0 {
		l = aj
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)+12))
	h = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bC == 1 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(h)+72)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = b
	bE = 100
	*(*uint8)(unsafe.Add(a, uint32(h)+9)) = uint8(bE)
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 1
	ak = *(*int32)(unsafe.Add(a, uint32(H)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = ak
	d = ak
ah:
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	I = *(*int32)(unsafe.Add(a, uint32(i)+28))
	J = *(*int32)(unsafe.Add(a, uint32(d)+28))
	al = 8
	am = int32(uint32((J^base.I32_rotr(J, int32(16)))&-16711936)>>(uint(al)%32)) ^ base.I32_rotr(J, al)
	if am != 0 {
		goto ai
	}
aj:
	y = I
ak:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+35)))
	if y != 0 {
		goto al
	}
	an = 1
am:
	if an != 0 {
		goto an
	}
	o = 26
	eb = *(*int64)(unsafe.Add(a, uint32(d)))
	ec = *(*int64)(unsafe.Add(a, uint32(d+8)))
	if eb^7358993341780611411|(ec^14390908035101295) != 0 {
		j = o
		goto c
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	if 3 <= uint32(bK) {
		goto ao
	}
ap:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if 2 < uint32(ao) {
		j = o
		goto c
	}
	if ao != 2 {
		goto m
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if bN&32 != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	if bO != 0 {
		goto w
	}
	bP = *(*int32)(unsafe.Add(a, uint32(i)+232))
	if bP != 0 {
		goto w
	}
	K = 14
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+13)))
	if bQ != 0 {
		w = K
		goto g
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if bR == 0 {
		goto aq
	}
ar:
	L = *(*int32)(unsafe.Add(a, uint32(i)+68))
	aq = *(*int32)(unsafe.Add(a, uint32(L)))
	if aq != 0 {
		goto as
	}
at:
	ar = Fn20174(m, i)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if ar != 0 {
		w = ar
		goto g
	}
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(as)
	bZ = 5
	*(*uint8)(unsafe.Add(a, uint32(i)+5)) = uint8(bZ)
	N = as
au:
	if N != 0 {
		goto av
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if b0 != 0 {
		goto m
	}
	Fn20165(m, h)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
aw:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if cS == 0 {
		goto s
	}
ax:
	B = 0
	goto M
a:
	return 0
ag:
	bD = *(*int32)(unsafe.Add(a, uint32(h)+56))
	d = bD
	goto ah
ai:
	bF = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bG = *(*int32)(unsafe.Add(a, uint32(d)+92))
	if bF == bG {
		y = am
		goto ak
	}
	goto aj
ay:
	Fn20165(m, h)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	cr = cq | 2
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(cr)
	aH = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aH != 0 {
		goto az
	}
aA:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)))
	aK = Fn20117(m, cQ, af, at)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	if aK != 0 {
		l = aK
		goto d
	}
	goto aw
c:
	aF = *(*int32)(unsafe.Add(a, uint32(h)+72))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+20))
	Fn19910(m, aF)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(aG)+228))
	ee = *(*int64)(unsafe.Add(a, uint32(cn)+16))
	if ee == 0 {
		goto aB
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	l = j
	goto d
av:
	j = N
	goto c
x:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	cj = A - 35
	*(*uint16)(unsafe.Add(a, uint32(b)+30)) = uint16(cj)
	ay = 255
	ck = base.I32_div_u_s(A<<5-384, ay)
	az = 23
	aA = ck - az
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(aA)
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(aA)
	cl = base.I32_div_u_s(A<<6-768, ay)
	aB = cl - az
	*(*uint16)(unsafe.Add(a, uint32(b)+26)) = uint16(aB)
	aC = 127
	aD = aB & 65535
	if uint32(aC) <= uint32(aD) {
		goto aD
	}
	aE = aD
aE:
	*(*uint8)(unsafe.Add(a, uint32(b)+21)) = uint8(aE)
	goto ax
al:
	an = bI & 2
	goto am
an:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	A = bJ
	ax = 0
	goto x
ao:
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	bM = bL | 1
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(bM)
	goto ap
m:
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+21)))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(d+23))))
	if b2^8256|(b3^32) != 0 {
		j = o
		goto c
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	p = b4<<16 | b5<<8
	if (p+16776960)&p != 0 {
		j = o
		goto c
	}
	if 65536 < uint32(p) {
		j = o
		goto c
	}
	if uint32(p) < 257 {
		j = o
		goto c
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	z = p - at
	b6 = *(*int32)(unsafe.Add(a, uint32(af)))
	if p != b6 {
		goto ay
	}
	if uint32(y) <= uint32(I) {
		av = y
		goto y
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ed = *(*int64)(unsafe.Add(a, uint32(b7)+32))
	if ed&268435457 == 1 {
		av = I
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 76632
	*(*int32)(unsafe.Add(a, uint32(g))) = 8645452
	au = 11
	Fn19851(m, au, 9005116, g)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	j = au
	goto c
g:
	N = w
	goto au
w:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = 1
	w = 0
	goto g
aq:
	bS = *(*int32)(unsafe.Add(a, uint32(i)+64))
	ap = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(ap)))
	if bT < 2 {
		w = K
		goto g
	}
	bU = *(*int32)(unsafe.Add(a, uint32(ap)+52))
	if bU == 0 {
		w = K
		goto g
	}
	goto ar
as:
	bV = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	bW = m.T0[bV].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	goto at
y:
	if uint32(z) < 480 {
		j = o
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	ca = b9 | 2
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(ca)
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+55)))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+54)))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+53)))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(d)+52)))
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(base.B2i32(cb|(cc|(cd|ce)) != aw))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+67)))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+66)))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(d)+65)))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(base.B2i32(cf|(cg|(ch|ci)) != aw))
	A = z
	ax = av
	goto x
aD:
	aE = aC
	goto aE
aB:
	Fn19974(m, aG)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto aC
az:
	k = aH - 4
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	cs = *(*int32)(unsafe.Add(a, _consts[142]))
	if uint32(k) < uint32(cs) {
		goto z
	}
	ct = *(*int32)(unsafe.Add(a, _consts[143]))
	if uint32(ct) <= uint32(k) {
		goto z
	}
	cu = 25702472
	cv = *(*int32)(unsafe.Add(a, _consts[144]))
	*(*int32)(unsafe.Add(a, uint32(k))) = cv
	*(*int32)(unsafe.Add(a, _consts[144])) = k
	cw = 25702020
	cx = *(*int32)(unsafe.Add(a, _consts[145]))
	aI = 1
	*(*int32)(unsafe.Add(a, _consts[145])) = cx - aI
	cy = 25702476
	cz = *(*int32)(unsafe.Add(a, _consts[146]))
	aJ = cz + aI
	*(*int32)(unsafe.Add(a, _consts[146])) = aJ
	cA = *(*int32)(unsafe.Add(a, _consts[147]))
	*(*int32)(unsafe.Add(a, _consts[148])) = base.B2i32(aJ < cA)
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	goto aA
z:
	cB = *(*int32)(unsafe.Add(a, _consts[124]))
	cC = m.T0[cB].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	cE = 25702024
	cF = *(*int32)(unsafe.Add(a, _consts[149]))
	*(*int32)(unsafe.Add(a, _consts[149])) = cF - cC
	cG = *(*int32)(unsafe.Add(a, _consts[115]))
	if cG != 0 {
		goto aG
	}
aH:
	cO = *(*int32)(unsafe.Add(a, _consts[129]))
	m.T0[cO].(func(*base.Module, int32))(m, k)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	goto aF
aG:
	cH = *(*int32)(unsafe.Add(a, _consts[124]))
	cI = m.T0[cH].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	cK = 25702016
	cL = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int32)(unsafe.Add(a, _consts[122])) = cL - cI
	cM = 25702052
	cN = *(*int32)(unsafe.Add(a, _consts[126]))
	*(*int32)(unsafe.Add(a, _consts[126])) = cN - 1
	goto aH
f:
	if r == 517 {
		goto u
	}
	if r != 0 {
		x = r
		goto i
	}
	goto t
N:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if cX == 0 {
		e = q
		goto A
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(q)+43)))
	if cY != 0 {
		e = q
		goto A
	}
	aN = q + 43
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if base.B2i32(4 <= uint32(aO))&base.B2i32(aO != 5) != 0 {
		O = aN
		D = q
		goto B
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	if cZ != 0 {
		goto aI
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+64))
	c1 = *(*int32)(unsafe.Add(a, uint32(aP)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+28))
	aQ = m.T0[c2].(func(*base.Module, int32, int32) int32)(m, aP, 4)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	if aQ != 0 {
		r = aQ
		goto f
	}
	c4 = 4
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(c4)
	C = *(*int32)(unsafe.Add(a, uint32(c)+232))
	aR = C + 43
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+43)))
	if c5 != 0 {
		aT = aR
		aU = C
		goto aJ
	}
	O = aR
	D = C
B:
	aS = *(*int32)(unsafe.Add(a, uint32(D)+4))
	c6 = int32(*(*int16)(unsafe.Add(a, uint32(D)+40)))
	c7 = *(*int32)(unsafe.Add(a, uint32(aS)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+56))
	c9 = m.T0[c8].(func(*base.Module, int32, int32, int32, int32) int32)(m, aS, c6+3, 1, 5)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	db = *(*int32)(unsafe.Add(a, uint32(c)+232))
	aT = O
	aU = db
aJ:
	dc = 1
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(dc)
	e = aU
A:
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(e)+46)))
	if dd != 0 {
		l = aL
		goto d
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(e)+43)))
	if de == 0 {
		goto aK
	}
aL:
	di = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+44)) = uint8(di)
	ef = *(*int64)(unsafe.Add(a, uint32(e)+52))
	dj = *(*int32)(unsafe.Add(a, uint32(e)+32))
	t = *(*int32)(unsafe.Add(a, uint32(dj)))
	eg = *(*int64)(unsafe.Add(a, uint32(t)))
	eh = *(*int64)(unsafe.Add(a, uint32(e+60)))
	ei = *(*int64)(unsafe.Add(a, uint32(t+8)))
	ej = *(*int64)(unsafe.Add(a, uint32(e+68)))
	ek = *(*int64)(unsafe.Add(a, uint32(t+16)))
	el = *(*int64)(unsafe.Add(a, uint32(e+76)))
	em = *(*int64)(unsafe.Add(a, uint32(t+24)))
	en = *(*int64)(unsafe.Add(a, uint32(e+84)))
	eo = *(*int64)(unsafe.Add(a, uint32(t+32)))
	ep = *(*int64)(unsafe.Add(a, uint32(e+92)))
	eq = *(*int64)(unsafe.Add(a, uint32(t+40)))
	if ef^eg|(eh^ei)|(ej^ek|(el^em))|(en^eo|(ep^eq)) == 0 {
		goto k
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(e)+43)))
	if dk == 0 {
		goto aM
	}
aN:
	dp = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+44)) = uint8(dp)
	goto u
aI:
	c0 = 4
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(c0)
	O = aN
	D = q
	goto B
aK:
	aV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	df = *(*int32)(unsafe.Add(a, uint32(aV)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)+56))
	aW = m.T0[dg].(func(*base.Module, int32, int32, int32, int32) int32)(m, aV, 0, 1, 10)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	if aW != 0 {
		r = aW
		goto f
	}
	goto aL
aM:
	aX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(aX)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+56))
	dn = m.T0[dm].(func(*base.Module, int32, int32, int32, int32) int32)(m, aX, 0, 1, 9)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	goto aN
O:
	a0 = P
	goto P
aO:
	l = 5
	goto d
aP:
	dB = *(*int32)(unsafe.Add(a, uint32(c)+196))
	dC = *(*int32)(unsafe.Add(a, uint32(c)+192))
	dD = m.T0[dC].(func(*base.Module, int32) int32)(m, dB)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	if dD != 0 {
		goto Q
	}
	goto aO
R:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	dx = *(*int32)(unsafe.Add(a, uint32(a2)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+28))
	Q = m.T0[dy].(func(*base.Module, int32, int32) int32)(m, a2, 4)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	if Q == 5 {
		goto aP
	}
	if Q != 0 {
		r = Q
		goto f
	}
	goto S
aa:
	E = 2
	goto ab
ac:
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(E)
	goto ad
ae:
	a3 = 64
	goto af
Y:
	a8 = 517
	goto Z
V:
	d3 = *(*int32)(unsafe.Add(a, uint32(u)+456))
	*(*int32)(unsafe.Add(a, uint32(u)+456)) = d3 + 1
	ag = n
	goto L
C:
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+56))
	V = *(*int32)(unsafe.Add(a, uint32(d5)+40))
	bf = 8
	*(*int32)(unsafe.Add(a, uint32(l2))) = int32(uint32((V^base.I32_rotr(V, int32(16)))&-16711936)>>(uint(bf)%32)) ^ base.I32_rotr(V, bf)
	goto D
}
func Fn20767(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, an, bh, bi, bj, bk, bl, bm, bn, b, T, ao, A, ap, d, e int32
	var aq, bo, bp, ar, B, n, bq, C, br, D, as, bs, at, bt, bu, bv int32
	var bw, o, bx, au, av, by, bz, bA, bB, p, aw, q, bC, ax, bD, ay int32
	var az, bE, k, bF, aA, U, bG, bH, bI, bJ, r, E, bK, bL, bM, bN int32
	var F, G, V, bO, s, bP, bQ, bR, H, bS, aB, bT, bU, bV, I, aC int32
	var bW, aD, W, bX, bY, bZ, b0, J, aE, X, b1, b2, b3, b4, t, aF int32
	var Y, aG, Z, b5, b6, b7, b8, u, b9, aH, aI, aa, ca, cb, cc, cd int32
	var v, aJ, aK, ab, ce, cf, cg, aL, ch, w, aM, ac, ci, aN, cj, ck int32
	var cl, K, aO, cm, cn, co, aP, cp, cq, cr, cs, aQ, aR, aS, ad, ct int32
	var cu, cv, cw, L, cx, cy, x, aT, cz, g, aU, cA, aV, aW, cB, aX int32
	var aY, aZ, i, a0, a1, y, ae, af, cC, N, ag, cD, ah, cE, cF, cG int32
	var cH, z, a2, a3, O, a4, a5, cI, a6, cJ, P, cK, cL, cM, ai, Q int32
	var a7, a8, cN, R, cO, cP, cQ, cR, S, cS, cT, cU, a9, j, h, cV int32
	var aj, cW, cX, cY, ba, cZ, c0, c1, bb, c2, c3, bc, ak, c4, c5, c6 int32
	var c7, l, al, f, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj int32
	var dk, dl, dm, dn, do, dp, dq, dr, ds, bd, dt, be, du, dv, am, dw int32
	var dx, dy, dz, dA, bf, dB, bg int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bu, bz, bH, bY, b2, b6, cb, cf, cj, cu, cF, c2, c5, dl, dn
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if an == 0 {
		goto p
	}
	b = an
q:
	if l1 != 0 {
		goto r
	}
s:
	return
p:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if bh != 0 {
		goto j
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+80)))
	if bj&8 != 0 {
		goto j
	}
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(c)+27)))
	bl = bk | 128
	*(*uint16)(unsafe.Add(a, uint32(c)+27)) = uint16(bl)
j:
	bm = Fn20048(m, c)
	a = m.M
	bn = m.ExcPending
	if bn == 0 {
		b = bm
		goto q
	}
a:
	return
r:
	if l3 != 0 {
		goto t
	}
	T = 164
u:
	ao = 1
	A = c + 136
	ap = l4 + ao
	d = l1
v:
	e = *(*int32)(unsafe.Add(a, uint32(d)+44))
	aq = 0
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(d)+96)))
	if bo != 0 {
		q = aq
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)+72))
	ar = *(*int32)(unsafe.Add(a, uint32(bp)+20))
	if ar == 0 {
		q = aq
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(ar)))
	if B <= 0 {
		q = B
		goto e
	}
	n = 0
w:
	if n != 1 {
		goto x
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+108))
	br = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if br == 23784352 {
		goto y
	}
	D = C
z:
	as = l4 + n
	bs = *(*int32)(unsafe.Add(a, uint32(d)+80))
	at = n + bs
	bt = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bt <= D {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D + 1
	bw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	o = bw + D*20
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(o))) = 96
f:
	aw = n + 1
	if B != aw {
		n = aw
		goto w
	}
	q = B
e:
	bC = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if bC == 0 {
		goto B
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if ax == 0 {
		goto C
	}
	az = ax - 1
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(az)
	bE = *(*int32)(unsafe.Add(a, uint32(A+az&255<<2)))
	k = bE
D:
	bF = *(*int32)(unsafe.Add(a, uint32(d)+80))
	aA = bF + q
	U = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bG = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bG <= U {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = U + 1
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	r = bJ + U*20
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(r))) = 96
F:
	E = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bK = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bK <= E {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E + 1
	bN = *(*int32)(unsafe.Add(a, uint32(b)+104))
	F = bN + E*20
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(F))) = 17
	G = E
H:
	if k == 0 {
		s = G
		goto g
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if 7 < uint32(V) {
		s = G
		goto g
	}
	bO = V + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(bO)
	*(*int32)(unsafe.Add(a, uint32(A+V<<2))) = k
	s = G
g:
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bP != 0 {
		goto h
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if bQ&16 == 0 {
		goto h
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if bR == 91 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bS <= H {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H + 1
	bV = *(*int32)(unsafe.Add(a, uint32(b)+104))
	I = bV + H*20
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = l4
	*(*int32)(unsafe.Add(a, uint32(I))) = 51
	aC = H
J:
	if l3 == 0 {
		goto K
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)+60))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ce = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ce <= ab {
		goto L
	}
	aL = 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ab + aL
	ch = *(*int32)(unsafe.Add(a, uint32(b)+104))
	w = ch + ab*20
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = aL
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(w))) = 64791
M:
	aM = *(*int32)(unsafe.Add(a, uint32(d)+60))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ci = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ci <= ac {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ac + 1
	cl = *(*int32)(unsafe.Add(a, uint32(b)+104))
	K = cl + ac*20
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(K))) = 132
O:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cm = *(*int32)(unsafe.Add(a, uint32(b)))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(cm)+87)))
	if cn != 0 {
		goto P
	}
	co = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aP = co + aO*20 - 40
Q:
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = aO
k:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cq = *(*int32)(unsafe.Add(a, uint32(b)))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+87)))
	if cr != 0 {
		goto R
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aQ = cs + aC*20
S:
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = cp
b:
	if s != 0 {
		goto T
	}
U:
	bg = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if bg != 0 {
		d = bg
		goto v
	}
	goto s
t:
	T = 163
	goto u
y:
	bx = *(*int32)(unsafe.Add(a, uint32(d)+80))
	au = bx + 1
	av = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	by = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if by <= C {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C + 1
	bB = *(*int32)(unsafe.Add(a, uint32(b)+104))
	p = bB + C*20
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(p))) = 96
	goto f
x:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+108))
	D = bq
	goto z
A:
	bu = Fn20060(m, b, 96, l2, at, as)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto f
V:
	bz = Fn20060(m, b, 96, av, au, ap)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto f
B:
	s = 0
	goto g
C:
	bD = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ay = bD + 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ay
	k = ay
	goto D
E:
	bH = Fn20060(m, b, 96, l2, aA, k)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto F
G:
	bL = Fn20060(m, b, 17, k, 0, 1)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	G = bL
	goto H
h:
	aR = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if aR != 0 {
		goto W
	}
	cx = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if cx == 14141 {
		goto b
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(d)+96)))
	if cy == 0 {
		j = q
		h = l4
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+72))
	cz = *(*int32)(unsafe.Add(a, uint32(aT)+20))
	g = *(*int32)(unsafe.Add(a, uint32(cz)))
	if g == 1 {
		goto X
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if g <= aX {
		goto Y
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aZ + g
	i = aZ + 1
i:
	a0 = *(*int32)(unsafe.Add(a, uint32(aT)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if a1 <= 0 {
		j = g
		h = i
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ae = a0 + 8
	af = 0
Z:
	cC = *(*int32)(unsafe.Add(a, uint32(ae)))
	N = af + i
	ag = Fn20600(m, c, cC, N)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if ag == N {
		goto l
	}
	ah = *(*int32)(unsafe.Add(a, uint32(y)+108))
	cE = *(*int32)(unsafe.Add(a, uint32(y)+112))
	if cE <= ah {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(y)+108)) = ah + 1
	cH = *(*int32)(unsafe.Add(a, uint32(y)+104))
	z = cH + ah*20
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = a2
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = a2
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(z))) = 83
l:
	a3 = af + 1
	if a1 != a3 {
		ae = ae + 16
		af = a3
		goto Z
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if O <= x {
		j = g
		h = i
		goto d
	}
	a4 = 1
	a5 = x + a4
	cI = *(*int32)(unsafe.Add(a, uint32(b)))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(cI)+87)))
	if (O-x)&a4 != 0 {
		goto ab
	}
	ai = x
ac:
	if a5 == O {
		j = g
		h = i
		goto d
	}
	Q = ai * 20
	a7 = O - ai
ad:
	a8 = a6 & 255
	if a8 == 0 {
		goto ae
	}
	R = 25702520
af:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if cO != 96 {
		goto m
	}
	cP = *(*int32)(unsafe.Add(a, uint32(R)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if cP != cQ {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = l2
m:
	if a8 == 0 {
		goto ag
	}
	S = 25702520
ah:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if cS != 96 {
		goto n
	}
	cT = *(*int32)(unsafe.Add(a, uint32(S)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if cT != cU {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = l2
n:
	a9 = a7 - 2
	if a9 != 0 {
		Q = Q + 40
		a7 = a9
		goto ad
	}
	j = g
	h = i
d:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if cV&32 != 0 {
		goto ai
	}
aj:
	bc = *(*int32)(unsafe.Add(a, uint32(d)+52))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+108))
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if c4 <= ak {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ak + 1
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	l = c7 + ak*20
	al = 0
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = al
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bc
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = l3
	*(*uint16)(unsafe.Add(a, uint32(l)+2)) = uint16(al)
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(T)
	*(*uint8)(unsafe.Add(a, uint32(l)+1)) = uint8(al)
al:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if c8 != 0 {
		goto am
	}
	dr = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ds = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bd = dr + ds*20
	*(*int32)(unsafe.Add(a, uint32(bd-4))) = e
	dt = 248
	*(*uint8)(unsafe.Add(a, uint32(bd-19))) = uint8(dt)
c:
	be = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if 0 < be {
		goto an
	}
ao:
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+96)))
	if dv == 0 {
		goto b
	}
	if j == 1 {
		goto ap
	}
	dx = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if j <= dx {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = j
	goto b
I:
	aB = 0
	bT = Fn20060(m, b, 51, l4, aB, aB)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	aC = bT
	goto J
K:
	bW = *(*int32)(unsafe.Add(a, uint32(d)+64))
	aD = bW + 1
	W = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bX = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bX <= W {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = W + 1
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	J = b0 + W*20
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(J))) = 88
ar:
	aE = *(*int32)(unsafe.Add(a, uint32(d)+64))
	X = *(*int32)(unsafe.Add(a, uint32(b)+108))
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if b1 <= X {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = X + 1
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	t = b4 + X*20
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = aF
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = l4
	*(*int32)(unsafe.Add(a, uint32(t))) = 83
at:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+64))
	aG = Y + 2
	Z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if b5 <= Z {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Z + 1
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	u = b8 + Z*20
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(u))) = 99
av:
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+64))
	aH = b9 + 2
	aI = *(*int32)(unsafe.Add(a, uint32(d)+60))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ca <= aa {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aa + 1
	cd = *(*int32)(unsafe.Add(a, uint32(b)+104))
	v = cd + aa*20
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = aJ
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aJ
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(v))) = 140
	goto k
aq:
	bY = Fn20060(m, b, 88, aD, 1, 0)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto ar
as:
	b2 = Fn20060(m, b, 83, l4, aE, 0)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto at
au:
	b6 = Fn20060(m, b, 99, Y, 2, aG)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto av
aw:
	cb = Fn20060(m, b, 140, aI, aH, 0)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto k
L:
	cf = Fn20049(m, b, 23, aK, 0, l4, 1)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto M
N:
	aN = 0
	cj = Fn20060(m, b, 132, aM, aN, aN)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto O
P:
	aP = 25702520
	goto Q
R:
	aQ = 25702520
	goto S
W:
	aS = aR + (l3 ^ ao)
	ad = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ct = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if !(ct <= ad) {
		*(*int32)(unsafe.Add(a, uint32(b)+108)) = ad + 1
		cw = *(*int32)(unsafe.Add(a, uint32(b)+104))
		L = cw + ad*20
		*(*int32)(unsafe.Add(a, uint32(L)+16)) = 0
		*(*int64)(unsafe.Add(a, uint32(L)+8)) = 1
		*(*int32)(unsafe.Add(a, uint32(L)+4)) = aS
		*(*int32)(unsafe.Add(a, uint32(L))) = 88
		goto b
	}
	cu = Fn20060(m, b, 88, aS, 1, 0)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	goto b
X:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if aU != 0 {
		aW = aU - 1
		*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(aW)
		cB = *(*int32)(unsafe.Add(a, uint32(A+aW&255<<2)))
		i = cB
		goto i
	}
	cA = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aV = cA + 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aV
	i = aV
	goto i
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aX - g
	aY = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aY + g
	i = aY
	goto i
aa:
	cF = Fn20060(m, y, 83, ag, N, 0)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	goto l
ab:
	if a6&255 == 0 {
		goto ax
	}
	P = 25702520
ay:
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if cK != 96 {
		goto o
	}
	cL = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if cL != cM {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = l2
o:
	ai = a5
	goto ac
ax:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	P = cJ + x*20
	goto ay
ae:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+104))
	R = cN + Q
	goto af
ag:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	S = cR + Q + 20
	goto ah
ai:
	aj = 0
	cW = *(*int32)(unsafe.Add(a, uint32(d)+72))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+20))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+8))
	ba = Fn20086(m, c, cY)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	if ba != 0 {
		goto az
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(c)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+8))
	bb = c1
aA:
	c2 = Fn20477(m, b, 87, aj, aj, aj, bb, -2)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto aj
az:
	bb = ba
	goto aA
ak:
	c5 = Fn20060(m, b, T, l3, h, bc)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto al
am:
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if c9&16 == 0 {
		goto c
	}
	da = *(*int32)(unsafe.Add(a, uint32(f)+356))
	if uint32(da) <= uint32(e) {
		goto aB
	}
	db = *(*int32)(unsafe.Add(a, uint32(f)+348))
	if uint32(db) <= uint32(e) {
		goto aC
	}
	dd = *(*int32)(unsafe.Add(a, uint32(f)+352))
	if !(uint32(e) < uint32(dd)) {
		de = *(*int32)(unsafe.Add(a, uint32(f)+336))
		*(*int32)(unsafe.Add(a, uint32(e))) = de
		*(*int32)(unsafe.Add(a, uint32(f)+336)) = e
		goto c
	}
aB:
	df = *(*int32)(unsafe.Add(a, uint32(f)+528))
	if df != 0 {
		goto aD
	}
	dh = *(*int32)(unsafe.Add(a, _consts[115]))
	if dh != 0 {
		goto aE
	}
aF:
	dp = *(*int32)(unsafe.Add(a, _consts[129]))
	m.T0[dp].(func(*base.Module, int32))(m, e)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto c
aC:
	dc = *(*int32)(unsafe.Add(a, uint32(f)+344))
	*(*int32)(unsafe.Add(a, uint32(e))) = dc
	*(*int32)(unsafe.Add(a, uint32(f)+344)) = e
	goto c
aD:
	Fn19856(m, f, e)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	goto c
aE:
	di = *(*int32)(unsafe.Add(a, _consts[124]))
	dj = m.T0[di].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	dl = 25702016
	dm = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int32)(unsafe.Add(a, _consts[122])) = dm - dj
	dn = 25702052
	do = *(*int32)(unsafe.Add(a, _consts[126]))
	*(*int32)(unsafe.Add(a, _consts[126])) = do - 1
	goto aF
an:
	du = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*uint16)(unsafe.Add(a, uint32(du+be*20-18))) = uint16(j)
	goto ao
ap:
	if h == 0 {
		goto b
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if 7 < uint32(am) {
		goto b
	}
	dw = am + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(dw)
	*(*int32)(unsafe.Add(a, uint32(A+am<<2))) = h
	goto b
T:
	dy = *(*int32)(unsafe.Add(a, uint32(b)))
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(dy)+87)))
	if dz != 0 {
		goto aG
	}
	dA = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bf = dA + s*20
aH:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = dB
	goto U
aG:
	bf = 25702520
	goto aH
}
func Fn21014(m *base.Module, l0 int32) int32 {
	a := m.M
	var cz, hc, c, hd, he, hf, bj, ab, hg, hh, hi, hj, bk, e, bl, bm int32
	var bn, g, cA, bo, cB, cC, cD, cE, s, bp, cF, cG, cH, bq, cI, ad int32
	var cJ, aw, cK, br, cL, cM, bs, ax, cN, cO, cP, cQ, cR, cS, hk, cT int32
	var t, hl, ay, u, cU, h, cV, bt, cW, cX, cY, v, bu, cZ, c0, c1 int32
	var bv, c2, ae, c3, az, c4, bw, c5, c6, bx, aA, c7, c8, c9, da, db int32
	var dc, hm, dd, w, hn, aB, Y, ho, hp, by, d, hq, de, hr, df, x int32
	var y, bz, dg, dh, di, bA, dj, af, dk, aC, dl, bB, dm, dn, bC, aD int32
	var do, dp, dq, dr, ds, dt, hs, du, z, aE, aF, ag, q, i, dv, aG int32
	var dw, dx, dy, dz, dA, A, bD, dB, dC, dD, bE, dE, ah, dF, aH, dG int32
	var bF, dH, dI, bG, aI, dJ, dK, dL, dM, dN, dO, ht, dP, B, hu, dQ int32
	var aJ, aK, dR, j, dS, bH, dT, dU, dV, C, bI, dW, dX, dY, bJ, dZ int32
	var ai, d0, aL, d1, bK, d2, d3, bL, aM, d4, d5, d6, d7, d8, d9, hv int32
	var ea, D, hw, aN, k, bM, hx, hy, bN, hz, eb, ec, ed, aj, bO, ee int32
	var ef, hA, b, l, eg, bP, eh, ei, ej, E, bQ, ek, el, em, bR, en int32
	var ak, eo, aO, ep, bS, eq, er, bT, aP, es, et, eu, ev, ew, ex, hB int32
	var ey, F, hC, aQ, ez, n, eA, aR, eB, eC, eD, eE, eF, G, bU, eG int32
	var eH, eI, bV, eJ, al, eK, aS, eL, bW, eM, eN, bX, aT, eO, eP, eQ int32
	var eR, eS, eT, hD, eU, H, hE, eV, aU, aV, eW, o, eX, aW, eY, eZ int32
	var e0, e1, e2, I, bY, e3, e4, e5, bZ, e6, am, e7, aX, e8, b0, e9 int32
	var fa, b1, aY, fb, fc, fd, fe, ff, fg, hF, fh, J, hG, fi, aZ, a0 int32
	var b2, K, L, b3, fj, fk, fl, b4, fm, an, fn, a1, fo, b5, fp, fq int32
	var b6, a2, fr, fs, ft, fu, fv, fw, hH, fx, N, fy, O, r, b7, fz int32
	var fA, fB, b8, fC, ao, fD, a3, fE, b9, fF, fG, ca, a4, fH, fI, fJ int32
	var fK, fL, fM, hI, fN, P, fO, p, fP, cb, fQ, fR, fS, Q, cc, fT int32
	var fU, fV, cd, fW, ap, fX, a5, fY, ce, fZ, f0, cf, a6, f1, f2, f3 int32
	var f4, f5, f6, hJ, f7, R, hK, a7, f8, S, T, cg, f9, ga, gb, ch int32
	var gc, aq, gd, a8, ge, ci, gf, gg, cj, a9, gh, gi, gj, gk, gl, gm int32
	var hL, gn, U, gp, V, W, ck, gq, gr, gs, cl, gt, ar, gu, ba, gv int32
	var cm, gw, gx, cn, bb, gy, gz, gA, gB, gC, gD, hM, gE, X, hN, hO int32
	var bc, gF, gG, gH, as, Z, hP, gI, gJ, co, cp, hQ, gK, at, gL, gM int32
	var bd, be, bf, gN, cq, gO, gP, bg, gQ, gR, gS, gT, gU, cr, cs, hR int32
	var hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1, ct, gV, h2, h3, h4, h5 int32
	var h6, h7, h8, h9, ia, ib, gW, ic, id, gX, gY, ie, ig, ih, ii, f int32
	var ij, ik, il, im, in, io, ip, iq, ir, is, it, cu, gZ, g0, g1, g2 int32
	var cv, g3, cw, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, cx, g4 int32
	var iF, iG, iH, iI, iJ, iK, iL, iM, iN, iO, au, g5, iP, cy, iQ, g6 int32
	var iR, g7, ac, g8, av, g9, ha, bh, aa, bi, hb int64
	_, _, _, _, _, _, _, _, _, _ = hV, hX, h6, h8, in, ip, iy, iA, iJ, iL
	cz = 0
	hc = m.G0
	c = hc - 16
	m.G0 = c
	hd = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if hd != 0 {
		goto A
	}
	iR = Fn21057(m, l0)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = iR
	hf = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if hf != 0 {
		goto A
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)))
	ab = Fn21093(m, l0, 10)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	hh = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if hh != 0 {
		au = cz
		goto p
	}
	hi = *(*int32)(unsafe.Add(a, uint32(ab)))
	hj = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	bk = hi + hj
	*(*int32)(unsafe.Add(a, uint32(bk)+16)) = 0
	g7 = 0
	*(*int64)(unsafe.Add(a, uint32(bk)+8)) = g7
	*(*int64)(unsafe.Add(a, uint32(bk))) = g7
	e = *(*int32)(unsafe.Add(a, uint32(ab)))
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	bm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bm == 16777471 {
		goto C
	}
	bn = 4
D:
	g = e + bn
	cA = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	bo = cA & 255
	cB = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if 0 <= cA {
		goto E
	}
	cC = int32(*(*int8)(unsafe.Add(a, uint32(g)+1)))
	cD = cC & 255
	if 0 <= cC {
		goto F
	}
	cE = int32(*(*int8)(unsafe.Add(a, uint32(g)+2)))
	if 0 <= cE {
		goto G
	}
	s = c + 8
	bp = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	if 0 <= bp {
		goto H
	}
	cF = 255
	cG = bp & cF
	cH = int32(*(*int8)(unsafe.Add(a, uint32(g)+1)))
	bq = cH & cF
	if 0 <= cH {
		goto I
	}
	cI = int32(*(*int8)(unsafe.Add(a, uint32(g)+2)))
	ad = (cI&127 | cG<<14) & 2080895
	if 0 <= cI {
		goto J
	}
	cJ = int32(*(*int8)(unsafe.Add(a, uint32(g)+3)))
	aw = (bq<<14 | cJ&127) & 2080895
	if 0 <= cJ {
		goto K
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	br = cK | ad<<14
	cL = base.I32_extend8_s(cK)
	if 0 <= cL {
		goto L
	}
	cM = int32(*(*int8)(unsafe.Add(a, uint32(g)+5)))
	bs = cM&255 | aw<<14
	ax = aw | ad<<7
	if 0 <= cM {
		goto M
	}
	cN = int32(*(*int8)(unsafe.Add(a, uint32(g)+6)))
	cO = cN&255 | br<<14
	if 0 <= cN {
		goto N
	}
	cQ = int32(*(*int8)(unsafe.Add(a, uint32(g)+7)))
	cR = cQ&255 | bs<<14
	cS = cO & 2080895
	if 0 <= cQ {
		goto O
	}
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	cT = 15
	*(*int64)(unsafe.Add(a, uint32(s))) = base.I64_extend_i32_u(cR<<8&532709120|(hk|cS<<(uint(cT)%32))) | base.I64_extend_i32_u(int32(uint32(cL)>>3)&cT|ax<<4)<<32
	t = 9
b:
	hl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ay = t
	u = hl & 2147483647
r:
	cU = bn + ay
	h = e + cU
	cV = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	bt = cV & 255
	if 0 <= cV {
		aB = 1
		Y = bt
		goto s
	}
	cW = int32(*(*int8)(unsafe.Add(a, uint32(h)+1)))
	cX = cW & 255
	if 0 <= cW {
		goto P
	}
	cY = int32(*(*int8)(unsafe.Add(a, uint32(h)+2)))
	if 0 <= cY {
		goto Q
	}
	v = c + 8
	bu = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	if 0 <= bu {
		goto R
	}
	cZ = 255
	c0 = bu & cZ
	c1 = int32(*(*int8)(unsafe.Add(a, uint32(h)+1)))
	bv = c1 & cZ
	if 0 <= c1 {
		goto S
	}
	c2 = int32(*(*int8)(unsafe.Add(a, uint32(h)+2)))
	ae = (c2&127 | c0<<14) & 2080895
	if 0 <= c2 {
		goto T
	}
	c3 = int32(*(*int8)(unsafe.Add(a, uint32(h)+3)))
	az = (bv<<14 | c3&127) & 2080895
	if 0 <= c3 {
		goto U
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	bw = c4 | ae<<14
	c5 = base.I32_extend8_s(c4)
	if 0 <= c5 {
		goto V
	}
	c6 = int32(*(*int8)(unsafe.Add(a, uint32(h)+5)))
	bx = c6&255 | az<<14
	aA = az | ae<<7
	if 0 <= c6 {
		goto W
	}
	c7 = int32(*(*int8)(unsafe.Add(a, uint32(h)+6)))
	c8 = c7&255 | bw<<14
	if 0 <= c7 {
		goto X
	}
	da = int32(*(*int8)(unsafe.Add(a, uint32(h)+7)))
	db = da&255 | bx<<14
	dc = c8 & 2080895
	if 0 <= da {
		goto Y
	}
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	dd = 15
	*(*int64)(unsafe.Add(a, uint32(v))) = base.I64_extend_i32_u(db<<8&532709120|(hm|dc<<(uint(dd)%32))) | base.I64_extend_i32_u(int32(uint32(c5)>>3)&dd|aA<<4)<<32
	w = 9
c:
	hn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aB = w
	Y = hn & 2147483647
s:
	if base.B2i32(uint32(Y) < 2001)&base.B2i32(uint32(u) <= 2000) == 0 {
		goto Z
	}
	ho = Fn19861(m)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	if ho != 0 {
		goto B
	}
	by = u*12 + 32
	d = Fn19863(m, base.I64_extend_i32_u(by))
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	if d == 0 {
		goto B
	}
	de = cU + aB
	if by != 0 {
		goto aa
	}
ab:
	hr = base.B2i32(bm != 16777471)
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = u
	df = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = df
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Y
	x = e + de
	y = d + 8
	bz = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	if 0 <= bz {
		goto ac
	}
	dg = 255
	dh = bz & dg
	di = int32(*(*int8)(unsafe.Add(a, uint32(x)+1)))
	bA = di & dg
	if 0 <= di {
		goto ad
	}
	dj = int32(*(*int8)(unsafe.Add(a, uint32(x)+2)))
	af = (dj&127 | dh<<14) & 2080895
	if 0 <= dj {
		goto ae
	}
	dk = int32(*(*int8)(unsafe.Add(a, uint32(x)+3)))
	aC = (bA<<14 | dk&127) & 2080895
	if 0 <= dk {
		goto af
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	bB = dl | af<<14
	dm = base.I32_extend8_s(dl)
	if 0 <= dm {
		goto ag
	}
	dn = int32(*(*int8)(unsafe.Add(a, uint32(x)+5)))
	bC = dn&255 | aC<<14
	aD = aC | af<<7
	if 0 <= dn {
		goto ah
	}
	do = int32(*(*int8)(unsafe.Add(a, uint32(x)+6)))
	dp = do&255 | bB<<14
	if 0 <= do {
		goto ai
	}
	dr = int32(*(*int8)(unsafe.Add(a, uint32(x)+7)))
	ds = dr&255 | bC<<14
	dt = dp & 2080895
	if 0 <= dr {
		goto aj
	}
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	du = 15
	*(*int64)(unsafe.Add(a, uint32(y))) = base.I64_extend_i32_u(ds<<8&532709120|(hs|dt<<(uint(du)%32))) | base.I64_extend_i32_u(int32(uint32(dm)>>3)&du|aD<<4)<<32
	z = 9
d:
	if u != 0 {
		goto ak
	}
	gN = df
	cq = 0
	gO = Y
	hb = 1
al:
	if gN != 0 {
		goto am
	}
	gP = cq
an:
	if gO != 0 {
		goto ao
	}
	bg = cq
ap:
	if hr == 0 {
		goto aq
	}
ar:
	if bg == 0 {
		goto as
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(d)))
	gR = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = gQ - gR
	if gQ <= gR {
		goto at
	}
au:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = bg
	if bg != 267 {
		f = 0
		goto q
	}
av:
	gW = *(*int32)(unsafe.Add(a, uint32(l0)))
	ic = *(*int32)(unsafe.Add(a, uint32(gW)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = ic
	Fn21031(m, gW, 9280528, c)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	f = 0
q:
	ij = *(*int32)(unsafe.Add(a, _consts[115]))
	if ij != 0 {
		goto aw
	}
ax:
	ir = *(*int32)(unsafe.Add(a, _consts[129]))
	m.T0[ir].(func(*base.Module, int32))(m, ab)
	a = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	it = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if it == 0 {
		goto ay
	}
	cu = 0
	if f == cu {
		au = cu
		goto p
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(f)))
	g0 = 1
	*(*int32)(unsafe.Add(a, uint32(f))) = gZ - g0
	if g0 < gZ {
		au = cu
		goto p
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if 0 < g1 {
		goto az
	}
aA:
	iF = *(*int32)(unsafe.Add(a, _consts[115]))
	if iF != 0 {
		goto aB
	}
aC:
	iN = *(*int32)(unsafe.Add(a, _consts[129]))
	m.T0[iN].(func(*base.Module, int32))(m, f)
	a = m.M
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	au = 0
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = au
A:
	g5 = 0
	iP = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if iP == g5 {
		goto aD
	}
	g6 = g5
aE:
	m.G0 = c + 16
	return g6
a:
	return 0
C:
	bn = 8
	goto D
E:
	ay = 1
	u = bo
	goto r
F:
	ay = 2
	u = bo<<7&16256 | cD
	goto r
G:
	ay = 3
	u = cD<<7&16256 | bo<<14&2080768 | cE
	goto r
H:
	*(*int64)(unsafe.Add(a, uint32(s))) = base.I64_extend_i32_u(bp) & 255
	t = 1
	goto b
I:
	*(*int64)(unsafe.Add(a, uint32(s))) = base.I64_extend_i32_u(cG<<7&16256 | bq)
	t = 2
	goto b
J:
	*(*int64)(unsafe.Add(a, uint32(s))) = base.I64_extend_i32_u(ad | bq<<7&16256)
	t = 3
	goto b
K:
	*(*int64)(unsafe.Add(a, uint32(s))) = base.I64_extend_i32_u(aw | ad<<7)
	t = 4
	goto b
L:
	*(*int64)(unsafe.Add(a, uint32(s))) = base.I64_extend_i32_u(br|aw<<7) | base.I64_extend_i32_u(int32(uint32(ad)>>18))<<32
	t = 5
	goto b
M:
	*(*int64)(unsafe.Add(a, uint32(s))) = base.I64_extend_i32_u(bs|br<<7&266354560) | base.I64_extend_i32_u(int32(uint32(ax)>>18))<<32
	t = 6
	goto b
N:
	cP = 7
	*(*int64)(unsafe.Add(a, uint32(s))) = base.I64_extend_i32_u(cO&-266354561|bs<<(uint(cP)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(ax)>>11))<<32
	t = cP
	goto b
O:
	*(*int64)(unsafe.Add(a, uint32(s))) = base.I64_extend_i32_u(cR&-266354561|cS<<7) | base.I64_extend_i32_u(int32(uint32(ax)>>4))<<32
	t = 8
	goto b
P:
	aB = 2
	Y = bt<<7&16256 | cX
	goto s
Q:
	aB = 3
	Y = cX<<7&16256 | bt<<14&2080768 | cY
	goto s
R:
	*(*int64)(unsafe.Add(a, uint32(v))) = base.I64_extend_i32_u(bu) & 255
	w = 1
	goto c
S:
	*(*int64)(unsafe.Add(a, uint32(v))) = base.I64_extend_i32_u(c0<<7&16256 | bv)
	w = 2
	goto c
T:
	*(*int64)(unsafe.Add(a, uint32(v))) = base.I64_extend_i32_u(ae | bv<<7&16256)
	w = 3
	goto c
U:
	*(*int64)(unsafe.Add(a, uint32(v))) = base.I64_extend_i32_u(az | ae<<7)
	w = 4
	goto c
V:
	*(*int64)(unsafe.Add(a, uint32(v))) = base.I64_extend_i32_u(bw|az<<7) | base.I64_extend_i32_u(int32(uint32(ae)>>18))<<32
	w = 5
	goto c
W:
	*(*int64)(unsafe.Add(a, uint32(v))) = base.I64_extend_i32_u(bx|bw<<7&266354560) | base.I64_extend_i32_u(int32(uint32(aA)>>18))<<32
	w = 6
	goto c
X:
	c9 = 7
	*(*int64)(unsafe.Add(a, uint32(v))) = base.I64_extend_i32_u(c8&-266354561|bx<<(uint(c9)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(aA)>>11))<<32
	w = c9
	goto c
Y:
	*(*int64)(unsafe.Add(a, uint32(v))) = base.I64_extend_i32_u(db&-266354561|dc<<7) | base.I64_extend_i32_u(int32(uint32(aA)>>4))<<32
	w = 8
	goto c
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 7
	f = 0
	goto q
as:
	gX = 8
	gY = int32(uint32((bl^base.I32_rotr(bl, int32(16)))&-16711936)>>(uint(gX)%32)) ^ base.I32_rotr(bl, gX)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	ie = *(*int32)(unsafe.Add(a, uint32(bj)+120))
	if ie != 0 {
		goto aF
	}
aG:
	ih = Fn21010(m, bj, gY)
	a = m.M
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ih
	f = d
	goto q
Z:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 267
	goto av
aa:
	base.MemoryFill(m, d, int32(0), by)
	goto ab
ac:
	*(*int64)(unsafe.Add(a, uint32(y))) = base.I64_extend_i32_u(bz) & 255
	z = 1
	goto d
ad:
	*(*int64)(unsafe.Add(a, uint32(y))) = base.I64_extend_i32_u(dh<<7&16256 | bA)
	z = 2
	goto d
ae:
	*(*int64)(unsafe.Add(a, uint32(y))) = base.I64_extend_i32_u(af | bA<<7&16256)
	z = 3
	goto d
af:
	*(*int64)(unsafe.Add(a, uint32(y))) = base.I64_extend_i32_u(aC | af<<7)
	z = 4
	goto d
ag:
	*(*int64)(unsafe.Add(a, uint32(y))) = base.I64_extend_i32_u(bB|aC<<7) | base.I64_extend_i32_u(int32(uint32(af)>>18))<<32
	z = 5
	goto d
ah:
	*(*int64)(unsafe.Add(a, uint32(y))) = base.I64_extend_i32_u(bC|bB<<7&266354560) | base.I64_extend_i32_u(int32(uint32(aD)>>18))<<32
	z = 6
	goto d
ai:
	dq = 7
	*(*int64)(unsafe.Add(a, uint32(y))) = base.I64_extend_i32_u(dp&-266354561|bC<<(uint(dq)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(aD)>>11))<<32
	z = dq
	goto d
aj:
	*(*int64)(unsafe.Add(a, uint32(y))) = base.I64_extend_i32_u(ds&-266354561|dt<<7) | base.I64_extend_i32_u(int32(uint32(aD)>>4))<<32
	z = 8
	goto d
ak:
	aE = z + de
	aF = Y
	ac = 0
	ag = cz
aH:
	if cB <= aE {
		goto aI
	}
	q = d + 32 + ag*12
	i = aE + e
	dv = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	aG = dv & 255
	if 0 <= dv {
		goto aJ
	}
	dw = int32(*(*int8)(unsafe.Add(a, uint32(i)+1)))
	dx = dw & 255
	if 0 <= dw {
		goto aK
	}
	dz = int32(*(*int8)(unsafe.Add(a, uint32(i)+2)))
	if 0 <= dz {
		goto aL
	}
	A = c + 8
	bD = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	if 0 <= bD {
		goto aM
	}
	dB = 255
	dC = bD & dB
	dD = int32(*(*int8)(unsafe.Add(a, uint32(i)+1)))
	bE = dD & dB
	if 0 <= dD {
		goto aN
	}
	dE = int32(*(*int8)(unsafe.Add(a, uint32(i)+2)))
	ah = (dE&127 | dC<<14) & 2080895
	if 0 <= dE {
		goto aO
	}
	dF = int32(*(*int8)(unsafe.Add(a, uint32(i)+3)))
	aH = (bE<<14 | dF&127) & 2080895
	if 0 <= dF {
		goto aP
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	bF = dG | ah<<14
	dH = base.I32_extend8_s(dG)
	if 0 <= dH {
		goto aQ
	}
	dI = int32(*(*int8)(unsafe.Add(a, uint32(i)+5)))
	bG = dI&255 | aH<<14
	aI = aH | ah<<7
	if 0 <= dI {
		goto aR
	}
	dJ = int32(*(*int8)(unsafe.Add(a, uint32(i)+6)))
	dK = dJ&255 | bF<<14
	if 0 <= dJ {
		goto aS
	}
	dM = int32(*(*int8)(unsafe.Add(a, uint32(i)+7)))
	dN = dM&255 | bG<<14
	dO = dK & 2080895
	if 0 <= dM {
		goto aT
	}
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	dP = 15
	*(*int64)(unsafe.Add(a, uint32(A))) = base.I64_extend_i32_u(dN<<8&532709120|(ht|dO<<(uint(dP)%32))) | base.I64_extend_i32_u(int32(uint32(dH)>>3)&dP|aI<<4)<<32
	B = 9
e:
	hu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dQ = hu & 2147483647
	*(*int32)(unsafe.Add(a, uint32(q))) = dQ
	aJ = dQ
	aK = B
t:
	dR = aE + aK
	j = e + dR
	dS = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	bH = dS & 255
	if 0 <= dS {
		aN = 1
		k = bH
		goto u
	}
	dT = int32(*(*int8)(unsafe.Add(a, uint32(j)+1)))
	dU = dT & 255
	if 0 <= dT {
		goto aU
	}
	dV = int32(*(*int8)(unsafe.Add(a, uint32(j)+2)))
	if 0 <= dV {
		goto aV
	}
	C = c + 8
	bI = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	if 0 <= bI {
		goto aW
	}
	dW = 255
	dX = bI & dW
	dY = int32(*(*int8)(unsafe.Add(a, uint32(j)+1)))
	bJ = dY & dW
	if 0 <= dY {
		goto aX
	}
	dZ = int32(*(*int8)(unsafe.Add(a, uint32(j)+2)))
	ai = (dZ&127 | dX<<14) & 2080895
	if 0 <= dZ {
		goto aY
	}
	d0 = int32(*(*int8)(unsafe.Add(a, uint32(j)+3)))
	aL = (bJ<<14 | d0&127) & 2080895
	if 0 <= d0 {
		goto aZ
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	bK = d1 | ai<<14
	d2 = base.I32_extend8_s(d1)
	if 0 <= d2 {
		goto a0
	}
	d3 = int32(*(*int8)(unsafe.Add(a, uint32(j)+5)))
	bL = d3&255 | aL<<14
	aM = aL | ai<<7
	if 0 <= d3 {
		goto a1
	}
	d4 = int32(*(*int8)(unsafe.Add(a, uint32(j)+6)))
	d5 = d4&255 | bK<<14
	if 0 <= d4 {
		goto a2
	}
	d7 = int32(*(*int8)(unsafe.Add(a, uint32(j)+7)))
	d8 = d7&255 | bL<<14
	d9 = d5 & 2080895
	if 0 <= d7 {
		goto a3
	}
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	ea = 15
	*(*int64)(unsafe.Add(a, uint32(C))) = base.I64_extend_i32_u(d8<<8&532709120|(hv|d9<<(uint(ea)%32))) | base.I64_extend_i32_u(int32(uint32(d2)>>3)&ea|aM<<4)<<32
	D = 9
f:
	hw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aN = D
	k = hw & 2147483647
u:
	if uint32(k) < uint32(aJ) {
		goto a4
	}
	bM = aN + dR
	hx = Fn19861(m)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	if hx == 0 {
		goto a5
	}
a6:
	if k == 0 {
		goto a7
	}
	eb = 7
a8:
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ec
	bd = ec
	be = eb
	bf = aF - k
	bi = ac
v:
	gN = bd
	cq = be
	gO = bf
	hb = bi + 1
	goto al
aI:
	bd = 0
	be = 267
	bf = aF
	bi = ac
	goto v
aJ:
	*(*int32)(unsafe.Add(a, uint32(q))) = aG
	aJ = aG
	aK = 1
	goto t
aK:
	dy = aG<<7&16256 | dx
	*(*int32)(unsafe.Add(a, uint32(q))) = dy
	aJ = dy
	aK = 2
	goto t
aL:
	dA = dx<<7&16256 | aG<<14&2080768 | dz
	*(*int32)(unsafe.Add(a, uint32(q))) = dA
	aJ = dA
	aK = 3
	goto t
aM:
	*(*int64)(unsafe.Add(a, uint32(A))) = base.I64_extend_i32_u(bD) & 255
	B = 1
	goto e
aN:
	*(*int64)(unsafe.Add(a, uint32(A))) = base.I64_extend_i32_u(dC<<7&16256 | bE)
	B = 2
	goto e
aO:
	*(*int64)(unsafe.Add(a, uint32(A))) = base.I64_extend_i32_u(ah | bE<<7&16256)
	B = 3
	goto e
aP:
	*(*int64)(unsafe.Add(a, uint32(A))) = base.I64_extend_i32_u(aH | ah<<7)
	B = 4
	goto e
aQ:
	*(*int64)(unsafe.Add(a, uint32(A))) = base.I64_extend_i32_u(bF|aH<<7) | base.I64_extend_i32_u(int32(uint32(ah)>>18))<<32
	B = 5
	goto e
aR:
	*(*int64)(unsafe.Add(a, uint32(A))) = base.I64_extend_i32_u(bG|bF<<7&266354560) | base.I64_extend_i32_u(int32(uint32(aI)>>18))<<32
	B = 6
	goto e
aS:
	dL = 7
	*(*int64)(unsafe.Add(a, uint32(A))) = base.I64_extend_i32_u(dK&-266354561|bG<<(uint(dL)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(aI)>>11))<<32
	B = dL
	goto e
aT:
	*(*int64)(unsafe.Add(a, uint32(A))) = base.I64_extend_i32_u(dN&-266354561|dO<<7) | base.I64_extend_i32_u(int32(uint32(aI)>>4))<<32
	B = 8
	goto e
aU:
	aN = 2
	k = bH<<7&16256 | dU
	goto u
aV:
	aN = 3
	k = dU<<7&16256 | bH<<14&2080768 | dV
	goto u
aW:
	*(*int64)(unsafe.Add(a, uint32(C))) = base.I64_extend_i32_u(bI) & 255
	D = 1
	goto f
aX:
	*(*int64)(unsafe.Add(a, uint32(C))) = base.I64_extend_i32_u(dX<<7&16256 | bJ)
	D = 2
	goto f
aY:
	*(*int64)(unsafe.Add(a, uint32(C))) = base.I64_extend_i32_u(ai | bJ<<7&16256)
	D = 3
	goto f
aZ:
	*(*int64)(unsafe.Add(a, uint32(C))) = base.I64_extend_i32_u(aL | ai<<7)
	D = 4
	goto f
a0:
	*(*int64)(unsafe.Add(a, uint32(C))) = base.I64_extend_i32_u(bK|aL<<7) | base.I64_extend_i32_u(int32(uint32(ai)>>18))<<32
	D = 5
	goto f
a1:
	*(*int64)(unsafe.Add(a, uint32(C))) = base.I64_extend_i32_u(bL|bK<<7&266354560) | base.I64_extend_i32_u(int32(uint32(aM)>>18))<<32
	D = 6
	goto f
a2:
	d6 = 7
	*(*int64)(unsafe.Add(a, uint32(C))) = base.I64_extend_i32_u(d5&-266354561|bL<<(uint(d6)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(aM)>>11))<<32
	D = d6
	goto f
a3:
	*(*int64)(unsafe.Add(a, uint32(C))) = base.I64_extend_i32_u(d8&-266354561|d9<<7) | base.I64_extend_i32_u(int32(uint32(aM)>>4))<<32
	D = 8
	goto f
o:
	if ag != 0 {
		goto a9
	}
	co = Z
ba:
	cp = aF - k
	if ag == u-1 {
		goto bb
	}
	at = co
bc:
	gL = base.B2i32(at == 0)
	if at != 0 {
		bd = gL
		be = at
		bf = cp
		bi = aa
		goto v
	}
	gM = ag + 1
	if gM < u {
		aE = as
		aF = cp
		ac = aa
		ag = gM
		goto aH
	}
	bd = gL
	be = at
	bf = cp
	bi = aa
	goto v
a7:
	*(*int64)(unsafe.Add(a, uint32(q)+4)) = 0
	as = bM
	Z = 0
	aa = ac
	goto o
bd:
	ed = base.I32_wrap_i64(g8)
	if ed != 0 {
		goto be
	}
bf:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = bN
	if k == 0 {
		as = bM
		Z = 0
		aa = ac
		goto o
	}
	aj = bM
	av = ac
	bO = 0
	ee = k
bg:
	ef = 267
	if cB <= aj {
		as = aj
		Z = ef
		aa = av
		goto o
	}
	hA = *(*int32)(unsafe.Add(a, uint32(q)+8))
	b = hA + bO
	l = aj + e
	eg = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	bP = eg & 255
	if 0 <= eg {
		goto bh
	}
	eh = int32(*(*int8)(unsafe.Add(a, uint32(l)+1)))
	ei = eh & 255
	if 0 <= eh {
		goto bi
	}
	ej = int32(*(*int8)(unsafe.Add(a, uint32(l)+2)))
	if 0 <= ej {
		goto bj
	}
	E = c + 8
	bQ = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	if 0 <= bQ {
		goto bk
	}
	ek = 255
	el = bQ & ek
	em = int32(*(*int8)(unsafe.Add(a, uint32(l)+1)))
	bR = em & ek
	if 0 <= em {
		goto bl
	}
	en = int32(*(*int8)(unsafe.Add(a, uint32(l)+2)))
	ak = (en&127 | el<<14) & 2080895
	if 0 <= en {
		goto bm
	}
	eo = int32(*(*int8)(unsafe.Add(a, uint32(l)+3)))
	aO = (bR<<14 | eo&127) & 2080895
	if 0 <= eo {
		goto bn
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	bS = ep | ak<<14
	eq = base.I32_extend8_s(ep)
	if 0 <= eq {
		goto bo
	}
	er = int32(*(*int8)(unsafe.Add(a, uint32(l)+5)))
	bT = er&255 | aO<<14
	aP = aO | ak<<7
	if 0 <= er {
		goto bp
	}
	es = int32(*(*int8)(unsafe.Add(a, uint32(l)+6)))
	et = es&255 | bS<<14
	if 0 <= es {
		goto bq
	}
	ev = int32(*(*int8)(unsafe.Add(a, uint32(l)+7)))
	ew = ev&255 | bT<<14
	ex = et & 2080895
	if 0 <= ev {
		goto br
	}
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	ey = 15
	*(*int64)(unsafe.Add(a, uint32(E))) = base.I64_extend_i32_u(ew<<8&532709120|(hB|ex<<(uint(ey)%32))) | base.I64_extend_i32_u(int32(uint32(eq)>>3)&ey|aP<<4)<<32
	F = 9
g:
	hC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = hC & 2147483647
	aQ = F
w:
	ez = aj + aQ
	n = e + ez
	eA = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	aR = eA & 255
	if 0 <= eA {
		goto bs
	}
	eB = int32(*(*int8)(unsafe.Add(a, uint32(n)+1)))
	eC = eB & 255
	if 0 <= eB {
		goto bt
	}
	eE = int32(*(*int8)(unsafe.Add(a, uint32(n)+2)))
	if 0 <= eE {
		goto bu
	}
	G = c + 8
	bU = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	if 0 <= bU {
		goto bv
	}
	eG = 255
	eH = bU & eG
	eI = int32(*(*int8)(unsafe.Add(a, uint32(n)+1)))
	bV = eI & eG
	if 0 <= eI {
		goto bw
	}
	eJ = int32(*(*int8)(unsafe.Add(a, uint32(n)+2)))
	al = (eJ&127 | eH<<14) & 2080895
	if 0 <= eJ {
		goto bx
	}
	eK = int32(*(*int8)(unsafe.Add(a, uint32(n)+3)))
	aS = (bV<<14 | eK&127) & 2080895
	if 0 <= eK {
		goto by
	}
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	bW = eL | al<<14
	eM = base.I32_extend8_s(eL)
	if 0 <= eM {
		goto bz
	}
	eN = int32(*(*int8)(unsafe.Add(a, uint32(n)+5)))
	bX = eN&255 | aS<<14
	aT = aS | al<<7
	if 0 <= eN {
		goto bA
	}
	eO = int32(*(*int8)(unsafe.Add(a, uint32(n)+6)))
	eP = eO&255 | bW<<14
	if 0 <= eO {
		goto bB
	}
	eR = int32(*(*int8)(unsafe.Add(a, uint32(n)+7)))
	eS = eR&255 | bX<<14
	eT = eP & 2080895
	if 0 <= eR {
		goto bC
	}
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	eU = 15
	*(*int64)(unsafe.Add(a, uint32(G))) = base.I64_extend_i32_u(eS<<8&532709120|(hD|eT<<(uint(eU)%32))) | base.I64_extend_i32_u(int32(uint32(eM)>>3)&eU|aT<<4)<<32
	H = 9
h:
	hE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eV = hE & 2147483647
	*(*int32)(unsafe.Add(a, uint32(b+4))) = eV
	aU = H
	aV = eV
x:
	eW = ez + aU
	o = e + eW
	eX = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	aW = eX & 255
	if 0 <= eX {
		goto bD
	}
	eY = int32(*(*int8)(unsafe.Add(a, uint32(o)+1)))
	eZ = eY & 255
	if 0 <= eY {
		goto bE
	}
	e1 = int32(*(*int8)(unsafe.Add(a, uint32(o)+2)))
	if 0 <= e1 {
		goto bF
	}
	I = c + 8
	bY = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	if 0 <= bY {
		goto bG
	}
	e3 = 255
	e4 = bY & e3
	e5 = int32(*(*int8)(unsafe.Add(a, uint32(o)+1)))
	bZ = e5 & e3
	if 0 <= e5 {
		goto bH
	}
	e6 = int32(*(*int8)(unsafe.Add(a, uint32(o)+2)))
	am = (e6&127 | e4<<14) & 2080895
	if 0 <= e6 {
		goto bI
	}
	e7 = int32(*(*int8)(unsafe.Add(a, uint32(o)+3)))
	aX = (bZ<<14 | e7&127) & 2080895
	if 0 <= e7 {
		goto bJ
	}
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	b0 = e8 | am<<14
	e9 = base.I32_extend8_s(e8)
	if 0 <= e9 {
		goto bK
	}
	fa = int32(*(*int8)(unsafe.Add(a, uint32(o)+5)))
	b1 = fa&255 | aX<<14
	aY = aX | am<<7
	if 0 <= fa {
		goto bL
	}
	fb = int32(*(*int8)(unsafe.Add(a, uint32(o)+6)))
	fc = fb&255 | b0<<14
	if 0 <= fb {
		goto bM
	}
	fe = int32(*(*int8)(unsafe.Add(a, uint32(o)+7)))
	ff = fe&255 | b1<<14
	fg = fc & 2080895
	if 0 <= fe {
		goto bN
	}
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	fh = 15
	*(*int64)(unsafe.Add(a, uint32(I))) = base.I64_extend_i32_u(ff<<8&532709120|(hF|fg<<(uint(fh)%32))) | base.I64_extend_i32_u(int32(uint32(e9)>>3)&fh|aY<<4)<<32
	J = 9
i:
	hG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fi = hG & 2147483647
	*(*int32)(unsafe.Add(a, uint32(b+8))) = fi
	aZ = fi
	a0 = J
y:
	b2 = eW + a0
	if bm != 16777471 {
		goto bO
	}
	K = b2 + e
	L = b + 16
	b3 = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	if 0 <= b3 {
		goto bP
	}
	fj = 255
	fk = b3 & fj
	fl = int32(*(*int8)(unsafe.Add(a, uint32(K)+1)))
	b4 = fl & fj
	if 0 <= fl {
		goto bQ
	}
	fm = int32(*(*int8)(unsafe.Add(a, uint32(K)+2)))
	an = (fm&127 | fk<<14) & 2080895
	if 0 <= fm {
		goto bR
	}
	fn = int32(*(*int8)(unsafe.Add(a, uint32(K)+3)))
	a1 = (b4<<14 | fn&127) & 2080895
	if 0 <= fn {
		goto bS
	}
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(K)+4)))
	b5 = fo | an<<14
	fp = base.I32_extend8_s(fo)
	if 0 <= fp {
		goto bT
	}
	fq = int32(*(*int8)(unsafe.Add(a, uint32(K)+5)))
	b6 = fq&255 | a1<<14
	a2 = a1 | an<<7
	if 0 <= fq {
		goto bU
	}
	fr = int32(*(*int8)(unsafe.Add(a, uint32(K)+6)))
	fs = fr&255 | b5<<14
	if 0 <= fr {
		goto bV
	}
	fu = int32(*(*int8)(unsafe.Add(a, uint32(K)+7)))
	fv = fu&255 | b6<<14
	fw = fs & 2080895
	if 0 <= fu {
		goto bW
	}
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(K)+8)))
	fx = 15
	*(*int64)(unsafe.Add(a, uint32(L))) = base.I64_extend_i32_u(fv<<8&532709120|(hH|fw<<(uint(fx)%32))) | base.I64_extend_i32_u(int32(uint32(fp)>>3)&fx|a2<<4)<<32
	N = 9
j:
	fy = N + b2
	O = fy + e
	r = b + 24
	b7 = int32(*(*int8)(unsafe.Add(a, uint32(O))))
	if 0 <= b7 {
		goto bX
	}
	fz = 255
	fA = b7 & fz
	fB = int32(*(*int8)(unsafe.Add(a, uint32(O)+1)))
	b8 = fB & fz
	if 0 <= fB {
		goto bY
	}
	fC = int32(*(*int8)(unsafe.Add(a, uint32(O)+2)))
	ao = (fC&127 | fA<<14) & 2080895
	if 0 <= fC {
		goto bZ
	}
	fD = int32(*(*int8)(unsafe.Add(a, uint32(O)+3)))
	a3 = (b8<<14 | fD&127) & 2080895
	if 0 <= fD {
		goto b0
	}
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(O)+4)))
	b9 = fE | ao<<14
	fF = base.I32_extend8_s(fE)
	if 0 <= fF {
		goto b1
	}
	fG = int32(*(*int8)(unsafe.Add(a, uint32(O)+5)))
	ca = fG&255 | a3<<14
	a4 = a3 | ao<<7
	if 0 <= fG {
		goto b2
	}
	fH = int32(*(*int8)(unsafe.Add(a, uint32(O)+6)))
	fI = fH&255 | b9<<14
	if 0 <= fH {
		goto b3
	}
	fK = int32(*(*int8)(unsafe.Add(a, uint32(O)+7)))
	fL = fK&255 | ca<<14
	fM = fI & 2080895
	if 0 <= fK {
		goto b4
	}
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(O)+8)))
	fN = 15
	*(*int64)(unsafe.Add(a, uint32(r))) = base.I64_extend_i32_u(fL<<8&532709120|(hI|fM<<(uint(fN)%32))) | base.I64_extend_i32_u(int32(uint32(fF)>>3)&fN|a4<<4)<<32
	P = 9
k:
	fO = P + fy
	p = e + fO
	fP = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	cb = fP & 255
	if 0 <= fP {
		goto b5
	}
	fQ = int32(*(*int8)(unsafe.Add(a, uint32(p)+1)))
	fR = fQ & 255
	if 0 <= fQ {
		goto b6
	}
	fS = int32(*(*int8)(unsafe.Add(a, uint32(p)+2)))
	if 0 <= fS {
		goto b7
	}
	Q = c + 8
	cc = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	if 0 <= cc {
		goto b8
	}
	fT = 255
	fU = cc & fT
	fV = int32(*(*int8)(unsafe.Add(a, uint32(p)+1)))
	cd = fV & fT
	if 0 <= fV {
		goto b9
	}
	fW = int32(*(*int8)(unsafe.Add(a, uint32(p)+2)))
	ap = (fW&127 | fU<<14) & 2080895
	if 0 <= fW {
		goto ca
	}
	fX = int32(*(*int8)(unsafe.Add(a, uint32(p)+3)))
	a5 = (cd<<14 | fX&127) & 2080895
	if 0 <= fX {
		goto cb
	}
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	ce = fY | ap<<14
	fZ = base.I32_extend8_s(fY)
	if 0 <= fZ {
		goto cc
	}
	f0 = int32(*(*int8)(unsafe.Add(a, uint32(p)+5)))
	cf = f0&255 | a5<<14
	a6 = a5 | ap<<7
	if 0 <= f0 {
		goto cd
	}
	f1 = int32(*(*int8)(unsafe.Add(a, uint32(p)+6)))
	f2 = f1&255 | ce<<14
	if 0 <= f1 {
		goto ce
	}
	f4 = int32(*(*int8)(unsafe.Add(a, uint32(p)+7)))
	f5 = f4&255 | cf<<14
	f6 = f2 & 2080895
	if 0 <= f4 {
		goto cf
	}
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	f7 = 15
	*(*int64)(unsafe.Add(a, uint32(Q))) = base.I64_extend_i32_u(f5<<8&532709120|(hJ|f6<<(uint(f7)%32))) | base.I64_extend_i32_u(int32(uint32(fZ)>>3)&f7|a6<<4)<<32
	R = 9
l:
	hK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b+32))) = hK & 2147483647
	a7 = R
z:
	f8 = fO + a7
	S = f8 + e
	T = b + 40
	cg = int32(*(*int8)(unsafe.Add(a, uint32(S))))
	if 0 <= cg {
		goto cg
	}
	f9 = 255
	ga = cg & f9
	gb = int32(*(*int8)(unsafe.Add(a, uint32(S)+1)))
	ch = gb & f9
	if 0 <= gb {
		goto ch
	}
	gc = int32(*(*int8)(unsafe.Add(a, uint32(S)+2)))
	aq = (gc&127 | ga<<14) & 2080895
	if 0 <= gc {
		goto ci
	}
	gd = int32(*(*int8)(unsafe.Add(a, uint32(S)+3)))
	a8 = (ch<<14 | gd&127) & 2080895
	if 0 <= gd {
		goto cj
	}
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(S)+4)))
	ci = ge | aq<<14
	gf = base.I32_extend8_s(ge)
	if 0 <= gf {
		goto ck
	}
	gg = int32(*(*int8)(unsafe.Add(a, uint32(S)+5)))
	cj = gg&255 | a8<<14
	a9 = a8 | aq<<7
	if 0 <= gg {
		goto cl
	}
	gh = int32(*(*int8)(unsafe.Add(a, uint32(S)+6)))
	gi = gh&255 | ci<<14
	if 0 <= gh {
		goto cm
	}
	gk = int32(*(*int8)(unsafe.Add(a, uint32(S)+7)))
	gl = gk&255 | cj<<14
	gm = gi & 2080895
	if 0 <= gk {
		goto cn
	}
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(S)+8)))
	gn = 15
	*(*int64)(unsafe.Add(a, uint32(T))) = base.I64_extend_i32_u(gl<<8&532709120|(hL|gm<<(uint(gn)%32))) | base.I64_extend_i32_u(int32(uint32(gf)>>3)&gn|a9<<4)<<32
	U = 9
m:
	gp = U + f8
	V = gp + e
	W = b + 48
	ck = int32(*(*int8)(unsafe.Add(a, uint32(V))))
	if 0 <= ck {
		goto co
	}
	gq = 255
	gr = ck & gq
	gs = int32(*(*int8)(unsafe.Add(a, uint32(V)+1)))
	cl = gs & gq
	if 0 <= gs {
		goto cp
	}
	gt = int32(*(*int8)(unsafe.Add(a, uint32(V)+2)))
	ar = (gt&127 | gr<<14) & 2080895
	if 0 <= gt {
		goto cq
	}
	gu = int32(*(*int8)(unsafe.Add(a, uint32(V)+3)))
	ba = (cl<<14 | gu&127) & 2080895
	if 0 <= gu {
		goto cr
	}
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(V)+4)))
	cm = gv | ar<<14
	gw = base.I32_extend8_s(gv)
	if 0 <= gw {
		goto cs
	}
	gx = int32(*(*int8)(unsafe.Add(a, uint32(V)+5)))
	cn = gx&255 | ba<<14
	bb = ba | ar<<7
	if 0 <= gx {
		goto ct
	}
	gy = int32(*(*int8)(unsafe.Add(a, uint32(V)+6)))
	gz = gy&255 | cm<<14
	if 0 <= gy {
		goto cu
	}
	gB = int32(*(*int8)(unsafe.Add(a, uint32(V)+7)))
	gC = gB&255 | cn<<14
	gD = gz & 2080895
	if 0 <= gB {
		goto cv
	}
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(V)+8)))
	gE = 15
	*(*int64)(unsafe.Add(a, uint32(W))) = base.I64_extend_i32_u(gC<<8&532709120|(hM|gD<<(uint(gE)%32))) | base.I64_extend_i32_u(int32(uint32(gw)>>3)&gE|bb<<4)<<32
	X = 9
n:
	g9 = *(*int64)(unsafe.Add(a, uint32(r)))
	if uint64(g9) < uint64(av) {
		goto cw
	}
	ha = g9
cx:
	hN = *(*int32)(unsafe.Add(a, uint32(b+8)))
	hO = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bc = X + gp
	gF = hN
	bh = ha
	gG = hO
cy:
	if gF < gG {
		as = bc
		Z = ef
		aa = bh
		goto o
	}
	gH = ee - 1
	if gH != 0 {
		aj = bc
		av = bh
		bO = bO + 56
		ee = gH
		goto bg
	}
	as = bc
	Z = 0
	aa = bh
	goto o
a4:
	eb = 267
	goto a8
a5:
	g8 = base.I64_extend_i32_u(k) * 56
	bN = Fn19863(m, g8)
	a = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	if bN != 0 {
		goto bd
	}
	goto a6
be:
	base.MemoryFill(m, bN, int32(0), ed)
	goto bf
bh:
	*(*int32)(unsafe.Add(a, uint32(b))) = bP
	aQ = 1
	goto w
bi:
	*(*int32)(unsafe.Add(a, uint32(b))) = bP<<7&16256 | ei
	aQ = 2
	goto w
bj:
	*(*int32)(unsafe.Add(a, uint32(b))) = ei<<7&16256 | bP<<14&2080768 | ej
	aQ = 3
	goto w
bk:
	*(*int64)(unsafe.Add(a, uint32(E))) = base.I64_extend_i32_u(bQ) & 255
	F = 1
	goto g
bl:
	*(*int64)(unsafe.Add(a, uint32(E))) = base.I64_extend_i32_u(el<<7&16256 | bR)
	F = 2
	goto g
bm:
	*(*int64)(unsafe.Add(a, uint32(E))) = base.I64_extend_i32_u(ak | bR<<7&16256)
	F = 3
	goto g
bn:
	*(*int64)(unsafe.Add(a, uint32(E))) = base.I64_extend_i32_u(aO | ak<<7)
	F = 4
	goto g
bo:
	*(*int64)(unsafe.Add(a, uint32(E))) = base.I64_extend_i32_u(bS|aO<<7) | base.I64_extend_i32_u(int32(uint32(ak)>>18))<<32
	F = 5
	goto g
bp:
	*(*int64)(unsafe.Add(a, uint32(E))) = base.I64_extend_i32_u(bT|bS<<7&266354560) | base.I64_extend_i32_u(int32(uint32(aP)>>18))<<32
	F = 6
	goto g
bq:
	eu = 7
	*(*int64)(unsafe.Add(a, uint32(E))) = base.I64_extend_i32_u(et&-266354561|bT<<(uint(eu)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(aP)>>11))<<32
	F = eu
	goto g
br:
	*(*int64)(unsafe.Add(a, uint32(E))) = base.I64_extend_i32_u(ew&-266354561|ex<<7) | base.I64_extend_i32_u(int32(uint32(aP)>>4))<<32
	F = 8
	goto g
bs:
	*(*int32)(unsafe.Add(a, uint32(b+4))) = aR
	aU = 1
	aV = aR
	goto x
bt:
	eD = aR<<7&16256 | eC
	*(*int32)(unsafe.Add(a, uint32(b+4))) = eD
	aU = 2
	aV = eD
	goto x
bu:
	eF = eC<<7&16256 | aR<<14&2080768 | eE
	*(*int32)(unsafe.Add(a, uint32(b+4))) = eF
	aU = 3
	aV = eF
	goto x
bv:
	*(*int64)(unsafe.Add(a, uint32(G))) = base.I64_extend_i32_u(bU) & 255
	H = 1
	goto h
bw:
	*(*int64)(unsafe.Add(a, uint32(G))) = base.I64_extend_i32_u(eH<<7&16256 | bV)
	H = 2
	goto h
bx:
	*(*int64)(unsafe.Add(a, uint32(G))) = base.I64_extend_i32_u(al | bV<<7&16256)
	H = 3
	goto h
by:
	*(*int64)(unsafe.Add(a, uint32(G))) = base.I64_extend_i32_u(aS | al<<7)
	H = 4
	goto h
bz:
	*(*int64)(unsafe.Add(a, uint32(G))) = base.I64_extend_i32_u(bW|aS<<7) | base.I64_extend_i32_u(int32(uint32(al)>>18))<<32
	H = 5
	goto h
bA:
	*(*int64)(unsafe.Add(a, uint32(G))) = base.I64_extend_i32_u(bX|bW<<7&266354560) | base.I64_extend_i32_u(int32(uint32(aT)>>18))<<32
	H = 6
	goto h
bB:
	eQ = 7
	*(*int64)(unsafe.Add(a, uint32(G))) = base.I64_extend_i32_u(eP&-266354561|bX<<(uint(eQ)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(aT)>>11))<<32
	H = eQ
	goto h
bC:
	*(*int64)(unsafe.Add(a, uint32(G))) = base.I64_extend_i32_u(eS&-266354561|eT<<7) | base.I64_extend_i32_u(int32(uint32(aT)>>4))<<32
	H = 8
	goto h
bD:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = aW
	aZ = aW
	a0 = 1
	goto y
bE:
	e0 = aW<<7&16256 | eZ
	*(*int32)(unsafe.Add(a, uint32(b+8))) = e0
	aZ = e0
	a0 = 2
	goto y
bF:
	e2 = eZ<<7&16256 | aW<<14&2080768 | e1
	*(*int32)(unsafe.Add(a, uint32(b+8))) = e2
	aZ = e2
	a0 = 3
	goto y
bG:
	*(*int64)(unsafe.Add(a, uint32(I))) = base.I64_extend_i32_u(bY) & 255
	J = 1
	goto i
bH:
	*(*int64)(unsafe.Add(a, uint32(I))) = base.I64_extend_i32_u(e4<<7&16256 | bZ)
	J = 2
	goto i
bI:
	*(*int64)(unsafe.Add(a, uint32(I))) = base.I64_extend_i32_u(am | bZ<<7&16256)
	J = 3
	goto i
bJ:
	*(*int64)(unsafe.Add(a, uint32(I))) = base.I64_extend_i32_u(aX | am<<7)
	J = 4
	goto i
bK:
	*(*int64)(unsafe.Add(a, uint32(I))) = base.I64_extend_i32_u(b0|aX<<7) | base.I64_extend_i32_u(int32(uint32(am)>>18))<<32
	J = 5
	goto i
bL:
	*(*int64)(unsafe.Add(a, uint32(I))) = base.I64_extend_i32_u(b1|b0<<7&266354560) | base.I64_extend_i32_u(int32(uint32(aY)>>18))<<32
	J = 6
	goto i
bM:
	fd = 7
	*(*int64)(unsafe.Add(a, uint32(I))) = base.I64_extend_i32_u(fc&-266354561|b1<<(uint(fd)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(aY)>>11))<<32
	J = fd
	goto i
bN:
	*(*int64)(unsafe.Add(a, uint32(I))) = base.I64_extend_i32_u(ff&-266354561|fg<<7) | base.I64_extend_i32_u(int32(uint32(aY)>>4))<<32
	J = 8
	goto i
bO:
	bc = b2
	gF = aZ
	bh = av
	gG = aV
	goto cy
bP:
	*(*int64)(unsafe.Add(a, uint32(L))) = base.I64_extend_i32_u(b3) & 255
	N = 1
	goto j
bQ:
	*(*int64)(unsafe.Add(a, uint32(L))) = base.I64_extend_i32_u(fk<<7&16256 | b4)
	N = 2
	goto j
bR:
	*(*int64)(unsafe.Add(a, uint32(L))) = base.I64_extend_i32_u(an | b4<<7&16256)
	N = 3
	goto j
bS:
	*(*int64)(unsafe.Add(a, uint32(L))) = base.I64_extend_i32_u(a1 | an<<7)
	N = 4
	goto j
bT:
	*(*int64)(unsafe.Add(a, uint32(L))) = base.I64_extend_i32_u(b5|a1<<7) | base.I64_extend_i32_u(int32(uint32(an)>>18))<<32
	N = 5
	goto j
bU:
	*(*int64)(unsafe.Add(a, uint32(L))) = base.I64_extend_i32_u(b6|b5<<7&266354560) | base.I64_extend_i32_u(int32(uint32(a2)>>18))<<32
	N = 6
	goto j
bV:
	ft = 7
	*(*int64)(unsafe.Add(a, uint32(L))) = base.I64_extend_i32_u(fs&-266354561|b6<<(uint(ft)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(a2)>>11))<<32
	N = ft
	goto j
bW:
	*(*int64)(unsafe.Add(a, uint32(L))) = base.I64_extend_i32_u(fv&-266354561|fw<<7) | base.I64_extend_i32_u(int32(uint32(a2)>>4))<<32
	N = 8
	goto j
bX:
	*(*int64)(unsafe.Add(a, uint32(r))) = base.I64_extend_i32_u(b7) & 255
	P = 1
	goto k
bY:
	*(*int64)(unsafe.Add(a, uint32(r))) = base.I64_extend_i32_u(fA<<7&16256 | b8)
	P = 2
	goto k
bZ:
	*(*int64)(unsafe.Add(a, uint32(r))) = base.I64_extend_i32_u(ao | b8<<7&16256)
	P = 3
	goto k
b0:
	*(*int64)(unsafe.Add(a, uint32(r))) = base.I64_extend_i32_u(a3 | ao<<7)
	P = 4
	goto k
b1:
	*(*int64)(unsafe.Add(a, uint32(r))) = base.I64_extend_i32_u(b9|a3<<7) | base.I64_extend_i32_u(int32(uint32(ao)>>18))<<32
	P = 5
	goto k
b2:
	*(*int64)(unsafe.Add(a, uint32(r))) = base.I64_extend_i32_u(ca|b9<<7&266354560) | base.I64_extend_i32_u(int32(uint32(a4)>>18))<<32
	P = 6
	goto k
b3:
	fJ = 7
	*(*int64)(unsafe.Add(a, uint32(r))) = base.I64_extend_i32_u(fI&-266354561|ca<<(uint(fJ)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(a4)>>11))<<32
	P = fJ
	goto k
b4:
	*(*int64)(unsafe.Add(a, uint32(r))) = base.I64_extend_i32_u(fL&-266354561|fM<<7) | base.I64_extend_i32_u(int32(uint32(a4)>>4))<<32
	P = 8
	goto k
b5:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = cb
	a7 = 1
	goto z
b6:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = cb<<7&16256 | fR
	a7 = 2
	goto z
b7:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = fR<<7&16256 | cb<<14&2080768 | fS
	a7 = 3
	goto z
b8:
	*(*int64)(unsafe.Add(a, uint32(Q))) = base.I64_extend_i32_u(cc) & 255
	R = 1
	goto l
b9:
	*(*int64)(unsafe.Add(a, uint32(Q))) = base.I64_extend_i32_u(fU<<7&16256 | cd)
	R = 2
	goto l
ca:
	*(*int64)(unsafe.Add(a, uint32(Q))) = base.I64_extend_i32_u(ap | cd<<7&16256)
	R = 3
	goto l
cb:
	*(*int64)(unsafe.Add(a, uint32(Q))) = base.I64_extend_i32_u(a5 | ap<<7)
	R = 4
	goto l
cc:
	*(*int64)(unsafe.Add(a, uint32(Q))) = base.I64_extend_i32_u(ce|a5<<7) | base.I64_extend_i32_u(int32(uint32(ap)>>18))<<32
	R = 5
	goto l
cd:
	*(*int64)(unsafe.Add(a, uint32(Q))) = base.I64_extend_i32_u(cf|ce<<7&266354560) | base.I64_extend_i32_u(int32(uint32(a6)>>18))<<32
	R = 6
	goto l
ce:
	f3 = 7
	*(*int64)(unsafe.Add(a, uint32(Q))) = base.I64_extend_i32_u(f2&-266354561|cf<<(uint(f3)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(a6)>>11))<<32
	R = f3
	goto l
cf:
	*(*int64)(unsafe.Add(a, uint32(Q))) = base.I64_extend_i32_u(f5&-266354561|f6<<7) | base.I64_extend_i32_u(int32(uint32(a6)>>4))<<32
	R = 8
	goto l
cg:
	*(*int64)(unsafe.Add(a, uint32(T))) = base.I64_extend_i32_u(cg) & 255
	U = 1
	goto m
ch:
	*(*int64)(unsafe.Add(a, uint32(T))) = base.I64_extend_i32_u(ga<<7&16256 | ch)
	U = 2
	goto m
ci:
	*(*int64)(unsafe.Add(a, uint32(T))) = base.I64_extend_i32_u(aq | ch<<7&16256)
	U = 3
	goto m
cj:
	*(*int64)(unsafe.Add(a, uint32(T))) = base.I64_extend_i32_u(a8 | aq<<7)
	U = 4
	goto m
ck:
	*(*int64)(unsafe.Add(a, uint32(T))) = base.I64_extend_i32_u(ci|a8<<7) | base.I64_extend_i32_u(int32(uint32(aq)>>18))<<32
	U = 5
	goto m
cl:
	*(*int64)(unsafe.Add(a, uint32(T))) = base.I64_extend_i32_u(cj|ci<<7&266354560) | base.I64_extend_i32_u(int32(uint32(a9)>>18))<<32
	U = 6
	goto m
cm:
	gj = 7
	*(*int64)(unsafe.Add(a, uint32(T))) = base.I64_extend_i32_u(gi&-266354561|cj<<(uint(gj)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(a9)>>11))<<32
	U = gj
	goto m
cn:
	*(*int64)(unsafe.Add(a, uint32(T))) = base.I64_extend_i32_u(gl&-266354561|gm<<7) | base.I64_extend_i32_u(int32(uint32(a9)>>4))<<32
	U = 8
	goto m
co:
	*(*int64)(unsafe.Add(a, uint32(W))) = base.I64_extend_i32_u(ck) & 255
	X = 1
	goto n
cp:
	*(*int64)(unsafe.Add(a, uint32(W))) = base.I64_extend_i32_u(gr<<7&16256 | cl)
	X = 2
	goto n
cq:
	*(*int64)(unsafe.Add(a, uint32(W))) = base.I64_extend_i32_u(ar | cl<<7&16256)
	X = 3
	goto n
cr:
	*(*int64)(unsafe.Add(a, uint32(W))) = base.I64_extend_i32_u(ba | ar<<7)
	X = 4
	goto n
cs:
	*(*int64)(unsafe.Add(a, uint32(W))) = base.I64_extend_i32_u(cm|ba<<7) | base.I64_extend_i32_u(int32(uint32(ar)>>18))<<32
	X = 5
	goto n
ct:
	*(*int64)(unsafe.Add(a, uint32(W))) = base.I64_extend_i32_u(cn|cm<<7&266354560) | base.I64_extend_i32_u(int32(uint32(bb)>>18))<<32
	X = 6
	goto n
cu:
	gA = 7
	*(*int64)(unsafe.Add(a, uint32(W))) = base.I64_extend_i32_u(gz&-266354561|cn<<(uint(gA)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(bb)>>11))<<32
	X = gA
	goto n
cv:
	*(*int64)(unsafe.Add(a, uint32(W))) = base.I64_extend_i32_u(gC&-266354561|gD<<7) | base.I64_extend_i32_u(int32(uint32(bb)>>4))<<32
	X = 8
	goto n
cw:
	ha = av
	goto cx
a9:
	hP = *(*int32)(unsafe.Add(a, uint32(q-12)))
	if hP != 0 {
		goto cz
	}
	gI = Z
cA:
	if k != 0 {
		goto cB
	}
	gJ = gI
cC:
	co = gJ
	goto ba
cz:
	gI = 267
	goto cA
cB:
	gJ = Z
	goto cC
bb:
	hQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if hQ != 0 {
		goto cD
	}
	gK = co
cE:
	at = gK
	goto bc
cD:
	gK = 267
	goto cE
am:
	gP = 267
	goto an
ao:
	bg = gP
	goto ap
aq:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = hb
	goto ar
at:
	gS = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if 0 < gS {
		goto cF
	}
cG:
	h2 = *(*int32)(unsafe.Add(a, _consts[115]))
	if h2 != 0 {
		goto cH
	}
cI:
	ia = *(*int32)(unsafe.Add(a, _consts[129]))
	m.T0[ia].(func(*base.Module, int32))(m, d)
	a = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	goto au
cF:
	gT = 0
	gU = gS
	cr = d + 40
cJ:
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	if cs != 0 {
		goto cK
	}
	ct = gU
cL:
	gV = gT + 1
	if gV < ct {
		gT = gV
		gU = ct
		cr = cr + 12
		goto cJ
	}
	goto cG
cK:
	hR = *(*int32)(unsafe.Add(a, _consts[115]))
	if hR != 0 {
		goto cM
	}
cN:
	hZ = *(*int32)(unsafe.Add(a, _consts[129]))
	m.T0[hZ].(func(*base.Module, int32))(m, cs)
	a = m.M
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ct = h1
	goto cL
cM:
	hS = *(*int32)(unsafe.Add(a, _consts[124]))
	hT = m.T0[hS].(func(*base.Module, int32) int32)(m, cs)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	hV = 25702016
	hW = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int32)(unsafe.Add(a, _consts[122])) = hW - hT
	hX = 25702052
	hY = *(*int32)(unsafe.Add(a, _consts[126]))
	*(*int32)(unsafe.Add(a, _consts[126])) = hY - 1
	goto cN
cH:
	h3 = *(*int32)(unsafe.Add(a, _consts[124]))
	h4 = m.T0[h3].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	h6 = 25702016
	h7 = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int32)(unsafe.Add(a, _consts[122])) = h7 - h4
	h8 = 25702052
	h9 = *(*int32)(unsafe.Add(a, _consts[126]))
	*(*int32)(unsafe.Add(a, _consts[126])) = h9 - 1
	goto cI
aF:
	ig = *(*int32)(unsafe.Add(a, uint32(bj)+116))
	if ig == gY {
		f = d
		goto q
	}
	goto aG
aw:
	ik = *(*int32)(unsafe.Add(a, _consts[124]))
	il = m.T0[ik].(func(*base.Module, int32) int32)(m, ab)
	a = m.M
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	in = 25702016
	io = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int32)(unsafe.Add(a, _consts[122])) = io - il
	ip = 25702052
	iq = *(*int32)(unsafe.Add(a, _consts[126]))
	*(*int32)(unsafe.Add(a, _consts[126])) = iq - 1
	goto ax
ay:
	au = f
	goto p
az:
	g2 = g1
	cv = f + 40
	g3 = 0
cO:
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	if cw != 0 {
		goto cP
	}
	cx = g2
cQ:
	g4 = g3 + 1
	if g4 < cx {
		g2 = cx
		cv = cv + 12
		g3 = g4
		goto cO
	}
	goto aA
cP:
	iu = *(*int32)(unsafe.Add(a, _consts[115]))
	if iu != 0 {
		goto cR
	}
cS:
	iC = *(*int32)(unsafe.Add(a, _consts[129]))
	m.T0[iC].(func(*base.Module, int32))(m, cw)
	a = m.M
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	iE = *(*int32)(unsafe.Add(a, uint32(f)+28))
	cx = iE
	goto cQ
cR:
	iv = *(*int32)(unsafe.Add(a, _consts[124]))
	iw = m.T0[iv].(func(*base.Module, int32) int32)(m, cw)
	a = m.M
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	iy = 25702016
	iz = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int32)(unsafe.Add(a, _consts[122])) = iz - iw
	iA = 25702052
	iB = *(*int32)(unsafe.Add(a, _consts[126]))
	*(*int32)(unsafe.Add(a, _consts[126])) = iB - 1
	goto cS
aB:
	iG = *(*int32)(unsafe.Add(a, _consts[124]))
	iH = m.T0[iG].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	iJ = 25702016
	iK = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int32)(unsafe.Add(a, _consts[122])) = iK - iH
	iL = 25702052
	iM = *(*int32)(unsafe.Add(a, _consts[126]))
	*(*int32)(unsafe.Add(a, _consts[126])) = iM - 1
	goto aC
aD:
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	iQ = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = iQ + 1
	g6 = cy
	goto aE
}
func Fn22702(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var a0, s, a1, a2, a3, a4, J, j, c, a5, h, t, d, k, K, a6 int32
	var B, a7, C, D, a8, u, a9, E, L, N, ba, bb, v, O, bc, bd int32
	var w, P, Q, be, bf, l, bg, bh, q, R, S, bi, bj, n, T, U int32
	var V, bk, bl, W, x, X, g, Y, Z, aa, ab, ac, ad, ae, af, ag int32
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, i, F, bm int32
	var e, au, G, y, o, av, r, aw, p, ax, ay, az, H, I, aA, aB int32
	var bn, z, b, A, aC, aD, f, bo, bp, aE, aF, aG, aH, aI, bq, br int32
	var aJ, aK, aL, aM, bs, bt, aN, aO, aP, bu, bv, aQ, aR, aS, aT, bw int32
	var bx, aU, aV, aW, by, bz, aX, aY, bA, bB, aZ int32
	a0 = m.G0
	s = a0 - 448
	m.G0 = s
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+124))
	if a3 == 8 {
		a4 = *(*int32)(unsafe.Add(a, uint32(l0)+212))
		if a4 == 12 {
			J = 16
		} else {
			J = 1
		}
		j = J
	} else {
		j = 1
	}
	c = a1 + 4096
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	h = l2
	t = 0
	for {
		d = t + s
		k = t + a5
		K = 192
		a6 = *(*int32)(unsafe.Add(a, uint32(k+K)))
		B = 96
		a7 = int32(*(*int16)(unsafe.Add(a, uint32(h+B))))
		C = a6 * (j * a7)
		D = -64
		a8 = *(*int32)(unsafe.Add(a, uint32(k-D)))
		u = 32
		a9 = int32(*(*int16)(unsafe.Add(a, uint32(h+u))))
		E = a8 * (j * a9)
		L = (C + E) * 9058
		N = L + E*2237
		ba = *(*int32)(unsafe.Add(a, uint32(k)))
		bb = int32(*(*int16)(unsafe.Add(a, uint32(h))))
		v = ba*(j<<13*bb) | 2048
		O = 128
		bc = *(*int32)(unsafe.Add(a, uint32(k+O)))
		bd = int32(*(*int16)(unsafe.Add(a, uint32(h-D))))
		w = bc * (j * bd)
		P = v + w*10438
		Q = N + P
		be = *(*int32)(unsafe.Add(a, uint32(k+B)))
		bf = int32(*(*int16)(unsafe.Add(a, uint32(h+48))))
		l = be * (j * bf)
		bg = *(*int32)(unsafe.Add(a, uint32(k+u)))
		bh = int32(*(*int16)(unsafe.Add(a, uint32(h+16))))
		q = bg * (j * bh)
		R = (l + q) * 10935
		S = 160
		bi = *(*int32)(unsafe.Add(a, uint32(k+S)))
		bj = int32(*(*int16)(unsafe.Add(a, uint32(h+80))))
		n = bi * (j * bj)
		T = n + q
		U = T * 9810
		V = 224
		bk = *(*int32)(unsafe.Add(a, uint32(k+V)))
		bl = int32(*(*int16)(unsafe.Add(a, uint32(h+112))))
		W = bk * (j * bl)
		x = W << 13
		X = R + q*-9232 + U + x
		g = 12
		*(*int32)(unsafe.Add(a, uint32(d+416))) = (Q - X) >> (uint(g) % 32)
		*(*int32)(unsafe.Add(a, uint32(d))) = (Q + X) >> (uint(g) % 32)
		Y = L + C*-14084
		Z = w*2578 + v
		aa = Y + Z
		ab = (l+n)*-1297 - x
		ac = R + l*-3474 + ab
		*(*int32)(unsafe.Add(a, uint32(d+384))) = (aa - ac) >> (uint(g) % 32)
		*(*int32)(unsafe.Add(a, uint32(d+u))) = (aa + ac) >> (uint(g) % 32)
		ad = U + n*-19447 + ab
		ae = C*-11295 + E*5027
		af = w*-7223 + v
		ag = ae + af
		*(*int32)(unsafe.Add(a, uint32(d-D))) = (ad + ag) >> (uint(g) % 32)
		*(*int32)(unsafe.Add(a, uint32(d+352))) = (ag - ad) >> (uint(g) % 32)
		ah = q - l
		ai = (ah - n + W) << 1
		aj = (w*-11586 + v) >> (uint(g) % 32)
		*(*int32)(unsafe.Add(a, uint32(d+B))) = ai + aj
		*(*int32)(unsafe.Add(a, uint32(d+320))) = aj - ai
		ak = (n - l) * 11512
		al = T * 6164
		am = ak + n*-13850 + al + x
		an = af - ae
		*(*int32)(unsafe.Add(a, uint32(d+O))) = (am + an) >> (uint(g) % 32)
		*(*int32)(unsafe.Add(a, uint32(d+288))) = (an - am) >> (uint(g) % 32)
		ao = ah*3826 - x
		ap = ao + (ak + l*5529)
		aq = Z - Y
		*(*int32)(unsafe.Add(a, uint32(d+S))) = (ap + aq) >> (uint(g) % 32)
		*(*int32)(unsafe.Add(a, uint32(d+256))) = (aq - ap) >> (uint(g) % 32)
		ar = al + q*-8693 + ao
		as = P - N
		*(*int32)(unsafe.Add(a, uint32(d+K))) = (ar + as) >> (uint(g) % 32)
		*(*int32)(unsafe.Add(a, uint32(d+V))) = (as - ar) >> (uint(g) % 32)
		at = t + 4
		if at != u {
			h = h + 2
			t = at
			continue
		}
		break
		break
	}
	i = s
	F = 0
	for {
		bm = *(*int32)(unsafe.Add(a, uint32(l3+F)))
		e = bm + l4<<1
		au = *(*int32)(unsafe.Add(a, uint32(i+28)))
		G = 13
		y = au << (uint(G) % 32)
		o = *(*int32)(unsafe.Add(a, uint32(i+12)))
		av = 4
		r = *(*int32)(unsafe.Add(a, uint32(i+av)))
		aw = (o + r) * 10935
		p = *(*int32)(unsafe.Add(a, uint32(i+20)))
		ax = p + r
		ay = ax * 9810
		az = y + (aw + r*-9232 + ay)
		H = *(*int32)(unsafe.Add(a, uint32(i+24)))
		I = *(*int32)(unsafe.Add(a, uint32(i+8)))
		aA = (H + I) * 9058
		aB = aA + I*2237
		bn = *(*int32)(unsafe.Add(a, uint32(i)))
		z = bn<<(uint(G)%32) + 65536
		b = 16
		A = *(*int32)(unsafe.Add(a, uint32(i+b)))
		aC = z + A*10438
		aD = aB + aC
		f = 32766
		bo = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(az+aD)>>(uint(b)%32))&f))))
		*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(bo)
		bp = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aD-az)>>(uint(b)%32))&f))))
		*(*uint16)(unsafe.Add(a, uint32(e)+26)) = uint16(bp)
		aE = (o+p)*-1297 - y
		aF = aw + o*-3474 + aE
		aG = aA + H*-14084
		aH = z + A*2578
		aI = aG + aH
		bq = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aF+aI)>>(uint(b)%32))&f))))
		*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(bq)
		br = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aI-aF)>>(uint(b)%32))&f))))
		*(*uint16)(unsafe.Add(a, uint32(e)+24)) = uint16(br)
		aJ = ay + p*-19447 + aE
		aK = H*-11295 + I*5027
		aL = A*-7223 + z
		aM = aK + aL
		bs = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aJ+aM)>>(uint(b)%32))&f))))
		*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(bs)
		bt = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aM-aJ)>>(uint(b)%32))&f))))
		*(*uint16)(unsafe.Add(a, uint32(e)+22)) = uint16(bt)
		aN = r - o
		aO = (au + (aN - p)) << (uint(G) % 32)
		aP = A*-11586 + z
		bu = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aO+aP)>>(uint(b)%32))&f))))
		*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(bu)
		bv = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aP-aO)>>(uint(b)%32))&f))))
		*(*uint16)(unsafe.Add(a, uint32(e)+20)) = uint16(bv)
		aQ = ax * 6164
		aR = (p - o) * 11512
		aS = aQ + (y + p*-13850 + aR)
		aT = aL - aK
		bw = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aS+aT)>>(uint(b)%32))&f))))
		*(*uint16)(unsafe.Add(a, uint32(e)+8)) = uint16(bw)
		bx = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aT-aS)>>(uint(b)%32))&f))))
		*(*uint16)(unsafe.Add(a, uint32(e)+18)) = uint16(bx)
		aU = aN*3826 - y
		aV = aR + o*5529 + aU
		aW = aH - aG
		by = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aV+aW)>>(uint(b)%32))&f))))
		*(*uint16)(unsafe.Add(a, uint32(e)+10)) = uint16(by)
		bz = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aW-aV)>>(uint(b)%32))&f))))
		*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(bz)
		aX = aQ + r*-8693 + aU
		aY = aC - aB
		bA = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aX+aY)>>(uint(b)%32))&f))))
		*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(bA)
		bB = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aY-aX)>>(uint(b)%32))&f))))
		*(*uint16)(unsafe.Add(a, uint32(e)+14)) = uint16(bB)
		aZ = F + av
		if aZ != 56 {
			i = i + 32
			F = aZ
			continue
		}
		break
		break
	}
	m.G0 = s + 448
	return
}
func Fn23457(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var db, dc, dd, g, de, bm, df, dg, aj, T, dh, di, bn, dj, bo, dk int32
	var U, dl, e, dm, bp, dn, bq, do, br, r, bs, s, V, bt, dp, bu int32
	var bv, E, dq, bw, bx, F, ak, W, by, bz, dr, bA, bB, h, bC, ds int32
	var bD, bE, al, bF, dt, du, G, bG, bH, bI, t, bJ, bK, am, bL, an int32
	var bM, bN, dv, u, l, dw, dx, v, dy, dz, dA, dB, ao, ap, aq, dC int32
	var w, dD, bO, ar, X, bP, bQ, as, bR, bS, bT, at, bU, au, av, dE int32
	var dF, dG, dH, bV, aw, dI, ax, ay, dJ, x, dK, bW, az, Y, bX, bY int32
	var aA, bZ, b0, b1, aB, b2, aC, aD, dL, dM, b3, dN, dO, dP, dQ, b4 int32
	var b, n, o, dR, c, dS, b5, dT, dU, dV, dW, dX, dY, dZ, d0, d1 int32
	var aE, d2, p, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, aF, ed, aG int32
	var y, b6, ee, b7, aH, H, Z, ef, aI, j, z, b8, eg, aJ, aa, b9 int32
	var ca, aK, cb, I, eh, cc, ei, aL, aM, cd, ce, aN, cf, aO, cg, ch int32
	var ci, cj, ck, J, aP, cl, ej, A, ek, cm, aQ, ab, cn, co, aR, cp int32
	var aS, cq, aT, aU, el, em, en, eo, ep, aV, eq, aW, ac, er, es, et int32
	var eu, ev, ew, cr, cs, ct, aX, ex, ey, cu, ez, eA, eB, eC, eD, eE int32
	var eF, eG, eH, eI, eJ, eK, eL, ad, eM, aY, eN, eO, eP, eQ, ae, eR int32
	var aZ, B, cv, eS, cw, a0, K, af, eT, a1, k, C, cx, eU, a2, ag int32
	var cy, cz, a3, cA, L, eV, cB, eW, a4, a5, cC, cD, a6, cE, a7, cF int32
	var cG, cH, cI, cJ, N, a8, cK, eX, D, eY, cL, a9, ah, cM, cN, ba int32
	var cO, bb, cP, bc, bd, eZ, e0, cQ, O, e1, i, e2, cR, e3, e4, e5 int32
	var f, e6, e7, e8, e9, cS, fa, fb, cT, fc, cU, fd, fe, ff, fg, fh int32
	var fi, fj, fk, fl, fm, fn, fo, be, fp, fq, fr, fs, ft, fu, fv, P int32
	var fw, fx, bf, fy, fz, bg, cV, fA, fB, fC, fD, q, bh, fE, fF, fG int32
	var fH, cW, fI, Q, fJ, fK, fL, cX, cY, fM, fN, fO, cZ, fP, R, fQ int32
	var fR, fS, c0, c1, fT, fU, fV, c2, fW, S, fX, fY, fZ, c3, c4, f0 int32
	var f1, f2, d, f3, f4, f5, f6, f7, bi, c5, f8, c6, c7, f9, bj, c8 int32
	var ga, bk, c9, da, gb, gc, gd, ge, bl, gf int32
	var ai int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = df, dh, dE, dL, dN, dP, el, et, eA, eG, eI, eK, eZ, fh, fl, fn
	_, _, _, _ = fq, fw, f4, f6
	db = m.G0
	m.G0 = db - 32
	dc = m.G0
	if dc < 0 {
		goto x
	}
	dd = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < dd {
		goto j
	}
	g = l0 + 112
	de = *(*int32)(unsafe.Add(a, uint32(l3)))
	if de <= 0 {
		goto y
	}
z:
	T = 0
	dh = Fn25599(m, g, T, T, T, T, l2, l3)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(g)+72))
	if bn != 0 {
		goto A
	}
B:
	bo = *(*int32)(unsafe.Add(a, uint32(g)+84))
	if bo != 0 {
		goto C
	}
D:
	U = 0
	dl = m.G0
	e = dl - 208
	m.G0 = e
	dm = *(*int32)(unsafe.Add(a, uint32(l3)))
	if U < dm {
		goto c
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if bp != 0 {
		goto E
	}
F:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if bq != 0 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = 0
	br = *(*int32)(unsafe.Add(a, uint32(l3)))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if r < 5 {
		h = U
		goto d
	}
	if 0 < br {
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if r != 5 {
		goto I
	}
	W = U
	by = 2
J:
	bz = bs + by<<4
	dr = *(*int32)(unsafe.Add(a, uint32(bz)))
	if dr != 7 {
		h = W
		goto d
	}
	bA = int32(*(*int16)(unsafe.Add(a, uint32(bz)+10)))
	if bA < W {
		h = W
		goto d
	}
	bB = bA + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = bB
	h = bB
d:
	if 0 < br {
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	if bC < h {
		goto K
	}
	G = h
L:
	if G <= 0 {
		goto k
	}
	bG = G & 7
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	bI = 0
	if 8 <= uint32(G) {
		goto M
	}
	bL = bI
N:
	an = bH + bL<<2
	bM = bG
O:
	*(*int32)(unsafe.Add(a, uint32(an))) = 6
	bN = bM - 1
	if bN != 0 {
		an = an + 4
		bM = bN
		goto O
	}
k:
	dv = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+232)) = uint8(dv)
	if r < 4 {
		goto c
	}
	u = l0 + 120
	l = 1
P:
	dw = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < dw {
		goto c
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	v = dx + l<<4
	dy = *(*int32)(unsafe.Add(a, uint32(v)))
	if dy != 5 {
		goto Q
	}
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(v)+10)))
	dA = *(*int32)(unsafe.Add(a, uint32(v+16)))
	if dA == 7 {
		goto R
	}
	ao = -1
S:
	switch dz {
	case 0, 4:
		goto T
	case 1:
		goto U
	case 2, 3, 5:
		goto V
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
T:
	*(*int32)(unsafe.Add(a, uint32(e)+204)) = 3
W:
	bi = l
X:
	if ao == -1 {
		bj = bi
		goto l
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(e)+204))
	f8 = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	c6 = f8 + ao<<2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if c7 == 6 {
		goto m
	}
	if c5 == c7 {
		goto m
	}
	f9 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+232)) = uint8(f9)
m:
	*(*int32)(unsafe.Add(a, uint32(c6))) = c5
	bj = bi
l:
	c8 = bj + 1
	if c8 < r-2 {
		l = c8
		goto P
	}
c:
	m.G0 = e + 208
	ga = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ga <= 0 {
		goto j
	}
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(g)+92)) = bk
	*(*int32)(unsafe.Add(a, uint32(g)+80)) = bk
	*(*int32)(unsafe.Add(a, uint32(g)+95)) = bk
	c9 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+12)))
	if c9&1 != 0 {
		goto Y
	}
	da = c9 & 30
Z:
	*(*uint16)(unsafe.Add(a, uint32(g)+12)) = uint16(da)
	gb = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	Fn26371(m, gb)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = 0
	gd = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	Fn26371(m, gd)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	bl = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+232)) = uint8(bl)
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = bl
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = bl
j:
	gf = m.G0
	m.G0 = gf + 32
	return
x:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	if l2 != 0 {
		goto aa
	}
ab:
	df = Fn26653(m, l0+120, l1)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(g)+92)) = aj
	*(*int32)(unsafe.Add(a, uint32(g)+80)) = aj
	*(*int32)(unsafe.Add(a, uint32(g)+95)) = aj
	goto z
aa:
	bm = 0
	*(*uint16)(unsafe.Add(a, uint32(l2)+40)) = uint16(bm)
	*(*uint16)(unsafe.Add(a, uint32(l2)+8)) = uint16(bm)
	*(*int64)(unsafe.Add(a, uint32(l2))) = 0
	goto ab
a:
	return
A:
	dj = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(g)+76)) = dj
	goto B
C:
	dk = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = dk
	goto D
E:
	Fn26386(m, bp)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	goto F
G:
	Fn26386(m, bq)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	goto H
I:
	s = bs + 58
	V = U
	bt = 4
ac:
	dp = *(*int32)(unsafe.Add(a, uint32(s-26)))
	if dp != 7 {
		E = V
		goto n
	}
	bu = int32(*(*int16)(unsafe.Add(a, uint32(s-16))))
	if bu < V {
		E = V
		goto n
	}
	bv = bu + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = bv
	E = bv
n:
	dq = *(*int32)(unsafe.Add(a, uint32(s-10)))
	if dq != 7 {
		F = E
		goto o
	}
	bw = int32(*(*int16)(unsafe.Add(a, uint32(s))))
	if bw < E {
		F = E
		goto o
	}
	bx = bw + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = bx
	F = bx
o:
	ak = bt + 2
	if r&2147483646 != ak {
		s = s + 32
		V = F
		bt = ak
		goto ac
	}
	if r&1 == 0 {
		h = F
		goto d
	}
	W = F
	by = ak - 2
	goto J
K:
	ds = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	bD = bC << 1
	if bD < h {
		goto ad
	}
	bE = bD
ae:
	if h < 10 {
		goto af
	}
	al = bE
ag:
	bF = Fn25406(m, ds, al<<2)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	if bF == 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+228)) = al
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = bF
	du = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	G = du
	goto L
ad:
	bE = h
	goto ae
af:
	al = 10
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto c
M:
	t = bH
	bJ = bI
ai:
	ai = 25769803782
	*(*int64)(unsafe.Add(a, uint32(t))) = ai
	*(*int64)(unsafe.Add(a, uint32(t+24))) = ai
	*(*int64)(unsafe.Add(a, uint32(t+16))) = ai
	bK = 8
	*(*int64)(unsafe.Add(a, uint32(t+bK))) = ai
	am = bJ + bK
	if G&2147483640 != am {
		t = t + 32
		bJ = am
		goto ai
	}
	if bG == 0 {
		goto k
	}
	bL = am
	goto N
Q:
	bj = l
	goto l
R:
	dB = int32(*(*int16)(unsafe.Add(a, uint32(v+26))))
	ao = dB
	goto S
V:
	*(*int32)(unsafe.Add(a, uint32(e)+204)) = 1
	goto W
U:
	ap = *(*int32)(unsafe.Add(a, uint32(v+36)))
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(v+40))))
	dC = m.G0
	w = dC - 16
	m.G0 = w
	dD = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(u)+4)))
	ar = base.I32_extend16_s(bO)
	if ar < 0 {
		goto aj
	}
	X = ar >> 5
ak:
	if ap < X {
		goto al
	}
	bP = X
am:
	bQ = 0
	if bQ <= ap {
		goto an
	}
	as = bQ
ao:
	if bO&17 == 0 {
		goto ap
	}
aq:
	au = -2
	av = l0 + 126
p:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = av + as<<1
	dE = Fn26636(m, e+140, 0, w+12, au)
	a = m.M
	dF = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = dF
	m.G0 = w + 16
	dG = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+80)) = uint16(dG)
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = 24307284
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	bV = l + 3
	aw = dH + bV<<4
	dI = *(*int32)(unsafe.Add(a, uint32(aw)))
	if dI == 10 {
		goto ar
	}
	b4 = bV
as:
	b = e + 76
	n = e + 204
	o = 0
	dR = m.G0
	c = dR - 544
	m.G0 = c
	dS = *(*int32)(unsafe.Add(a, uint32(l3)))
	if o < dS {
		d = o
		goto b
	}
	b5 = Fn23478(m, e+140, 23905824)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	switch b5 {
	case 0:
		goto at
	case 1, 2:
		goto au
	case 3:
		goto av
	case 4:
		goto aw
	case 5:
		goto ax
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	*(*int32)(unsafe.Add(a, uint32(n))) = 3
	d = o
b:
	m.G0 = c + 544
	Fn23458(m, l0, l, d, l3)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	f4 = Fn26647(m, e+76)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	f6 = Fn26647(m, e+140)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	bi = b4
	goto X
aj:
	X = dD
	goto ak
al:
	bP = ap
	goto am
an:
	as = bP
	goto ao
ap:
	bR = X - as
	if aq < bR {
		goto ay
	}
	bS = bR
az:
	bT = 0
	if bT <= aq {
		goto aA
	}
	at = bT
aB:
	if ar&2 != 0 {
		goto aC
	}
	bU = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if bU != 0 {
		au = at
		av = bU
		goto p
	}
	goto aq
ay:
	bS = aq
	goto az
aA:
	at = bS
	goto aB
aC:
	au = at
	av = l0 + 126
	goto p
ar:
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(aw)+8)))
	dJ = m.G0
	x = dJ - 16
	m.G0 = x
	dK = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(u)+4)))
	az = base.I32_extend16_s(bW)
	if az < 0 {
		goto aD
	}
	Y = az >> 5
aE:
	if ax < Y {
		goto aF
	}
	bX = Y
aG:
	bY = 0
	if bY <= ax {
		goto aH
	}
	aA = bY
aI:
	if bW&17 == 0 {
		goto aJ
	}
aK:
	aC = -2
	aD = l0 + 126
q:
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aD + aA<<1
	dL = Fn26636(m, e+4, 0, x+12, aC)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = dM
	m.G0 = x + 16
	b3 = 4
	dN = Fn26655(m, e+76, e+b3)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	dP = Fn26647(m, e+4)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	b4 = l + b3
	goto as
aD:
	Y = dK
	goto aE
aF:
	bX = ax
	goto aG
aH:
	aA = bX
	goto aI
aJ:
	bZ = Y - aA
	if ay < bZ {
		goto aL
	}
	b0 = bZ
aM:
	b1 = 0
	if b1 <= ay {
		goto aN
	}
	aB = b1
aO:
	if az&2 != 0 {
		goto aP
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if b2 != 0 {
		aC = aB
		aD = b2
		goto q
	}
	goto aK
aL:
	b0 = ay
	goto aM
aN:
	aB = b0
	goto aO
aP:
	aC = aB
	aD = l0 + 126
	goto q
ax:
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	c2 = Fn25405(m, 268)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	if c2 == 0 {
		goto aQ
	}
	S = Fn24411(m, c2, 2, l0+76, l3)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	fY = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < fY {
		d = S
		goto b
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c3 = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if c3 < 0 {
		goto aR
	}
	c4 = c3 >> 5
aS:
	if c4 <= 0 {
		d = S
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = 0
	f0 = *(*int32)(unsafe.Add(a, uint32(S)))
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)+188))
	m.T0[f1].(func(*base.Module, int32, int32, int32))(m, S, b, c+240)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	d = S
	goto b
aw:
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	cZ = Fn25405(m, 268)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	if cZ == 0 {
		goto aT
	}
	R = Fn24411(m, cZ, 1, l0+76, l3)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	fR = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < fR {
		d = R
		goto b
	}
	fS = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c0 = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if c0 < 0 {
		goto aU
	}
	c1 = c0 >> 5
aV:
	if c1 <= 0 {
		d = R
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = 0
	fT = *(*int32)(unsafe.Add(a, uint32(R)))
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+188))
	m.T0[fU].(func(*base.Module, int32, int32, int32))(m, R, b, c+240)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	d = R
	goto b
av:
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	cW = Fn25405(m, 268)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	if cW == 0 {
		goto aW
	}
	Q = Fn24411(m, cW, 0, l0+76, l3)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	fK = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < fK {
		d = Q
		goto b
	}
	fL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cX = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if cX < 0 {
		goto aX
	}
	cY = cX >> 5
aY:
	if cY <= 0 {
		d = Q
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = 0
	fM = *(*int32)(unsafe.Add(a, uint32(Q)))
	fN = *(*int32)(unsafe.Add(a, uint32(fM)+188))
	m.T0[fN].(func(*base.Module, int32, int32, int32))(m, Q, b, c+240)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	d = Q
	goto b
au:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = ae
	eR = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aZ = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if aZ < ae {
		goto aZ
	}
	B = aZ >> 5
a0:
	cv = 0
	if base.B2i32(B <= cv)|base.B2i32(B == cv) != 0 {
		k = ae
		goto e
	}
	eS = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aZ&2 != 0 {
		goto a1
	}
	cw = eS
a2:
	a0 = cw
	K = ae
a3:
	af = int32(*(*uint16)(unsafe.Add(a, uint32(a0))))
	if 256 <= uint32(af) {
		goto a4
	}
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(af)+uint32(_consts[150]))))
	if eT&4 == 0 {
		k = K
		goto e
	}
a5:
	a1 = K + 1
	if base.B2i32(a1 < B)&base.B2i32(uint32(a1) < uint32(B)) != 0 {
		a0 = a0 + 2
		K = a1
		goto a3
	}
	k = B
e:
	C = 2
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if cx&1 != 0 {
		N = 255
		goto f
	}
	eU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a2 = base.I32_extend16_s(cx)
	if a2 < 0 {
		goto a6
	}
	ag = a2 >> 5
a7:
	if k < ag {
		goto a8
	}
	cy = ag
a9:
	cz = 0
	if cz <= k {
		goto ba
	}
	a3 = cz
bb:
	cA = ag - a3
	if C < cA {
		goto bc
	}
	L = cA
bd:
	eV = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cB = 23905876
	eW = base.B2i32(L < C)
	a4 = base.B2i32(C < L) - eW
	if L < C {
		goto be
	}
	a5 = C
bf:
	if a5 <= 0 {
		N = a4
		goto f
	}
	if a2&2 != 0 {
		goto bg
	}
	cC = eV
bh:
	cD = a3<<1 + cC
	if cD == cB {
		N = a4
		goto f
	}
	a6 = cD
	cE = a5 + 1
	a7 = cB
bi:
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(a6))))
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(a7))))
	if cF == cG {
		goto bj
	}
	N = int32(uint32(cF-cG)>>15) | 1
f:
	if base.I32_extend8_s(N) == 0 {
		goto bk
	}
	bf = Fn23478(m, b, 23905888)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	if 0 <= bf {
		goto bl
	}
	bg = 2
bm:
	cV = l0 + 76
	if b5 == 1 {
		goto bn
	}
	fC = Fn22994(m, bg, cV)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	q = fC
bo:
	if 0 <= bf {
		d = q
		goto b
	}
	if q == 0 {
		d = q
		goto b
	}
	bh = Fn12103(m, q, 23895640, 23937848, 0)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	if bh == 0 {
		d = q
		goto b
	}
	fF = *(*int32)(unsafe.Add(a, uint32(bh)))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+128))
	m.T0[fG].(func(*base.Module, int32, int32))(m, bh, b)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	d = q
	goto b
at:
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	dU = Fn23478(m, b, 23905856)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	switch dU {
	case 0:
		goto bp
	case 1:
		goto bq
	case 2:
		goto br
	case 3:
		goto bs
	default:
	}
	aF = 0
	ed = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aG = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if aG < aF {
		goto bt
	}
	y = aG >> 5
bu:
	b6 = 0
	if base.B2i32(y <= b6)|base.B2i32(y == b6) != 0 {
		j = aF
		goto g
	}
	ee = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aG&2 != 0 {
		goto bv
	}
	b7 = ee
bw:
	aH = b7
	H = aF
bx:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(aH))))
	if 256 <= uint32(Z) {
		goto by
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[150]))))
	if ef&4 == 0 {
		j = H
		goto g
	}
bz:
	aI = H + 1
	if base.B2i32(aI < y)&base.B2i32(uint32(aI) < uint32(y)) != 0 {
		aH = aH + 2
		H = aI
		goto bx
	}
	j = y
g:
	z = 2
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if b8&1 != 0 {
		J = 255
		goto h
	}
	eg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aJ = base.I32_extend16_s(b8)
	if aJ < 0 {
		goto bA
	}
	aa = aJ >> 5
bB:
	if j < aa {
		goto bC
	}
	b9 = aa
bD:
	ca = 0
	if ca <= j {
		goto bE
	}
	aK = ca
bF:
	cb = aa - aK
	if z < cb {
		goto bG
	}
	I = cb
bH:
	eh = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cc = 23905876
	ei = base.B2i32(I < z)
	aL = base.B2i32(z < I) - ei
	if I < z {
		goto bI
	}
	aM = z
bJ:
	if aM <= 0 {
		J = aL
		goto h
	}
	if aJ&2 != 0 {
		goto bK
	}
	cd = eh
bL:
	ce = aK<<1 + cd
	if ce == cc {
		J = aL
		goto h
	}
	aN = ce
	cf = aM + 1
	aO = cc
bM:
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(aN))))
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(aO))))
	if cg == ch {
		goto bN
	}
	J = int32(uint32(cg-ch)>>15) | 1
h:
	if base.I32_extend8_s(J) == 0 {
		goto bO
	}
	ad = Fn23918(m, l0+76, l3)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	if ad == 0 {
		d = o
		goto b
	}
	aY = Fn12103(m, ad, 23895640, 23892336, 0)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	if aY == 0 {
		goto bP
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aY)))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+280))
	m.T0[eP].(func(*base.Module, int32, int32, int32, int32))(m, aY, b, e+4, l3)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	d = ad
	goto b
bs:
	*(*int32)(unsafe.Add(a, uint32(n))) = 2
	aE = Fn23918(m, l0+76, l3)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	if aE == 0 {
		goto r
	}
	p = Fn12103(m, aE, 23915624, 23892336, 0)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	if p == 0 {
		goto r
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(p)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+116))
	m.T0[d5].(func(*base.Module, int32, int32))(m, p, 0)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(p)))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+264))
	m.T0[d8].(func(*base.Module, int32, int32))(m, p, 0)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	ea = *(*int32)(unsafe.Add(a, uint32(p)))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+92))
	m.T0[eb].(func(*base.Module, int32, int32))(m, p, 1)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
r:
	d = aE
	goto b
br:
	d0 = Fn23917(m, l0+76, 3, l3)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	d = d0
	goto b
bq:
	dY = Fn23917(m, l0+76, 2, l3)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	d = dY
	goto b
bp:
	dW = Fn23918(m, l0+76, l3)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	d = dW
	goto b
bt:
	y = ed
	goto bu
bv:
	b7 = e + 82
	goto bw
by:
	if uint32((Z-8234)&65535) < 65508 {
		j = H
		goto g
	}
	if 24 <= uint32((Z-8208)&65535) {
		goto bz
	}
	j = H
	goto g
bA:
	aa = eg
	goto bB
bC:
	b9 = j
	goto bD
bE:
	aK = b9
	goto bF
bG:
	I = z
	goto bH
bI:
	aM = I
	goto bJ
bK:
	cd = e + 82
	goto bL
bN:
	ci = 2
	cj = 1
	ck = cf - cj
	if cj < ck {
		aN = aN + ci
		cf = ck
		aO = aO + ci
		goto bM
	}
	J = aL
	goto h
bO:
	aP = j + 2
	cl = 2147483647
	ej = m.G0
	A = ej - 16
	m.G0 = A
	ek = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	aQ = base.I32_extend16_s(cm)
	if aQ < 0 {
		goto bQ
	}
	ab = aQ >> 5
bR:
	if aP < ab {
		goto bS
	}
	cn = ab
bT:
	co = 0
	if co <= aP {
		goto bU
	}
	aR = co
bV:
	if cm&17 == 0 {
		goto bW
	}
bX:
	aT = -2
	aU = e + 82
s:
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = aU + aR<<1
	el = Fn26636(m, c+480, 0, A+12, aT)
	a = m.M
	em = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = em
	m.G0 = A + 16
	Fn23844(m, c+8, c+480, l3)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	Fn23586(m, c+240, c+8, l0+76)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	ep = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < ep {
		goto t
	}
	aV = Fn25405(m, 360)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	if aV != 0 {
		goto bY
	}
	ey = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < ey {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
t:
	cu = 0
bZ:
	Fn23585(m, c+240)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	eA = Fn25523(m, c+192)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	Fn23861(m, c+168)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	Fn23861(m, c+156)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	Fn23744(m, c+144)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	Fn23854(m, c+120)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	eG = Fn23435(m, c+36)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	eI = Fn23435(m, c+24)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	eK = Fn26647(m, c+480)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	d = cu
	goto b
bQ:
	ab = ek
	goto bR
bS:
	cn = aP
	goto bT
bU:
	aR = cn
	goto bV
bW:
	cp = ab - aR
	if cl < cp {
		goto b0
	}
	aS = cp
b1:
	if aQ&2 != 0 {
		goto b2
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if cq != 0 {
		aT = aS
		aU = cq
		goto s
	}
	goto bX
b0:
	aS = cl
	goto b1
b2:
	aT = aS
	aU = e + 82
	goto s
bY:
	aW = c + 424
	ac = Fn23197(m, aV)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = 23906556
	Fn23582(m, ac+80, c+240)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	et = Fn25528(m, ac+320, aW)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+4)))
	switch ev {
	case 0:
		ct = 9355702
		goto u
	case 1:
		goto b3
	case 2:
		goto b4
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn23204(m, ac, aX, aX)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	cu = aV
	goto bZ
u:
	aX = ct
	goto v
b3:
	ct = c + 443
	goto u
b4:
	ew = *(*int32)(unsafe.Add(a, uint32(aW)+28))
	cr = *(*int32)(unsafe.Add(a, uint32(ew)+4))
	if cr != 0 {
		goto b5
	}
	cs = 9355702
b6:
	aX = cs
	goto v
b5:
	cs = cr
	goto b6
bP:
	d = ad
	goto b
aZ:
	B = eR
	goto a0
a1:
	cw = e + 82
	goto a2
a4:
	if uint32((af-8234)&65535) < 65508 {
		k = K
		goto e
	}
	if 24 <= uint32((af-8208)&65535) {
		goto a5
	}
	k = K
	goto e
a6:
	ag = eU
	goto a7
a8:
	cy = k
	goto a9
ba:
	a3 = cy
	goto bb
bc:
	L = C
	goto bd
be:
	a5 = L
	goto bf
bg:
	cC = e + 82
	goto bh
bj:
	cH = 2
	cI = 1
	cJ = cE - cI
	if cI < cJ {
		a6 = a6 + cH
		cE = cJ
		a7 = a7 + cH
		goto bi
	}
	N = a4
	goto f
bk:
	a8 = k + 2
	cK = 2147483647
	eX = m.G0
	D = eX - 16
	m.G0 = D
	eY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	a9 = base.I32_extend16_s(cL)
	if a9 < 0 {
		goto b7
	}
	ah = a9 >> 5
b8:
	if a8 < ah {
		goto b9
	}
	cM = ah
ca:
	cN = 0
	if cN <= a8 {
		goto cb
	}
	ba = cN
cc:
	if cL&17 == 0 {
		goto cd
	}
ce:
	bc = -2
	bd = e + 82
w:
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = bd + ba<<1
	eZ = Fn26636(m, c+240, 0, D+12, bc)
	a = m.M
	e0 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = e0
	m.G0 = D + 16
	cQ = l0 + 76
	O = 0
	e1 = m.G0
	i = e1 + -64
	m.G0 = i
	e2 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if O < e2 {
		P = O
		goto i
	}
	cR = Fn25405(m, 360)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	if cR == 0 {
		goto cf
	}
	e5 = m.G0
	f = e5 - 128
	m.G0 = f
	e6 = Fn26516(m, l3)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < e8 {
		goto cg
	}
	cS = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+24)) = uint8(cS)
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = cS
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 23891288
	fa = Fn25528(m, f+28, cQ)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 23890872
	cT = f - -64
	Fn23135(m, cT, c+240)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = cU
	Fn22808(m, e6, f+16, cU, f+12, l3)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	fe = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < fe {
		goto ch
	}
	fg = *(*int32)(unsafe.Add(a, uint32(f)+12))
	fh = Fn26640(m, i, fg+16)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	fj = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn25951(m, fj)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
ci:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 23890872
	fl = Fn26647(m, cT)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 23891288
	fn = Fn25523(m, fa)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
cj:
	m.G0 = f + 128
	be = Fn24622(m, cR, i, cQ, l3)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	fq = Fn26647(m, i)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	fs = *(*int32)(unsafe.Add(a, uint32(l3)))
	if fs <= 0 {
		goto ck
	}
	ft = *(*int32)(unsafe.Add(a, uint32(be)))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+4))
	m.T0[fu].(func(*base.Module, int32))(m, be)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	P = O
i:
	m.G0 = i - -64
	fw = Fn26647(m, c+240)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	d = P
	goto b
b7:
	ah = eY
	goto b8
b9:
	cM = a8
	goto ca
cb:
	ba = cM
	goto cc
cd:
	cO = ah - ba
	if cK < cO {
		goto cl
	}
	bb = cO
cm:
	if a9&2 != 0 {
		goto cn
	}
	cP = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if cP != 0 {
		bc = bb
		bd = cP
		goto w
	}
	goto ce
cl:
	bb = cK
	goto cm
cn:
	bc = bb
	bd = e + 82
	goto w
cf:
	e4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < e4 {
		P = O
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	P = O
	goto i
cg:
	e9 = 2
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(e9)
	*(*int32)(unsafe.Add(a, uint32(i))) = 24307284
	goto cj
ch:
	ff = 2
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(ff)
	*(*int32)(unsafe.Add(a, uint32(i))) = 24307284
	goto ci
ck:
	P = be
	goto i
bl:
	fz = *(*int32)(unsafe.Add(a, uint32(bf<<2)+uint32(_consts[151])))
	bg = fz
	goto bm
bn:
	fA = Fn22997(m, bg, cV)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	q = fA
	goto bo
aW:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	d = o
	goto b
aX:
	cY = fL
	goto aY
aT:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	d = o
	goto b
aU:
	c1 = fS
	goto aV
aQ:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	d = o
	goto b
aR:
	c4 = fZ
	goto aS
Y:
	da = 2
	goto Z
}
func Fn26004(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ao, b3, ap, aq, ar, as, w, c, b4, b5, b6, at, b7, b8, b9, k int32
	var au, av, aw, ax, ay, ca, cb, cc, l, az, aA, aB, aC, aD, aE, cd int32
	var x, ce, aF, y, n, aG, z, cf, cg, ch, aH, aI, aJ, aK, ci, A int32
	var aL, cj, ck, aM, aN, B, cl, C, cm, aO, o, D, aP, E, cn, co int32
	var cp, aQ, aR, aS, aT, cq, cr, F, G, aU, H, aV, aW, cs, ct, aX int32
	var aY, aZ, I, d, a0, cu, p, g, cv, a1, cw, cx, a2, cy, cz, a3 int32
	var cA, cB, a4, a5, cC, a6, cD, cE, cF, cG, cH, cI, cJ, J, cK, cL int32
	var cM, h, cN, a7, a8, cO, K, cP, a9, L, q, ba, N, cQ, cR, cS int32
	var bb, bc, bd, cT, cU, be, cV, O, cW, bf, i, P, bg, Q, cX, cY int32
	var cZ, R, bh, bi, bj, c0, S, bk, T, c1, bl, r, U, bm, V, c2 int32
	var c3, c4, bn, bo, bp, c5, bq, br, c6, W, c7, bs, c8, X, s, Y int32
	var Z, c9, da, db, bt, bu, bv, dc, dd, j, de, e, bw, aa, bx, by int32
	var df, bz, bA, bB, ab, t, f, bC, dg, bD, dh, bE, di, bF, dj, bG int32
	var bH, dk, dl, u, bI, ac, ad, ae, af, bJ, ag, bK, ah, bL, dm, bM int32
	var ai, bN, bO, bP, v, dn, do, bQ, bR, dp, aj, bS, bT, bU, dq, dr int32
	var ak, bV, b, ds, bW, dt, bX, du, dv, al, am, bY, bZ, b0, b1, an int32
	var b2 int32
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+20)))
	ap = 3
	aq = ao + b3<<(uint(ap)%32)
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq+l2))))
	as = ar & 15
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = as
	w = int32(*(*uint8)(unsafe.Add(a, uint32(ao+as<<(uint(ap)%32))+7)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(b4+int32(uint32(ar)>>4)))))
	switch b5 {
	case 0:
		goto a
	case 1:
		goto d
	case 2:
		goto m
	case 3:
		goto n
	case 4:
		goto o
	case 5:
		goto p
	case 6:
		goto q
	case 7:
		goto r
	case 8:
		goto s
	case 9:
		goto t
	case 10:
		goto u
	case 11:
		goto v
	case 12:
		goto w
	case 13:
		goto x
	case 14:
		goto y
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if base.B2i32(w == 0)&base.B2i32(l3 <= b) != 0 {
		goto e
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	bW = ds + w
	dt = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if dt <= b {
		goto z
	}
	if l4 <= b {
		goto e
	}
	du = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	al = du + b
	am = dv + b
	bY = l4 - b
	bZ = 0
A:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	b1 = bZ - base.B2i32(b0 == 22)
	if b1 == 0 {
		goto B
	}
C:
	an = 1
	b2 = bY - an
	if b2 != 0 {
		al = al + an
		am = am + an
		bY = b2
		bZ = b1 + base.B2i32(b0&254 == 20)
		goto A
	}
e:
	return
a:
	b = l3
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = l4 - 1
	goto a
y:
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l3 <= bQ {
		b = l3
		goto c
	}
	bR = 1
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	aj = l3
	bS = bQ
D:
	bT = aj + (c - bR)
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	if uint32((dp+bR)&255) < uint32(bU) {
		goto E
	}
	ak = bS
F:
	bV = aj - 1
	if ak < bV {
		aj = bV
		bS = ak
		goto D
	}
	goto a
x:
	dl = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l3 <= dl {
		b = l3
		goto c
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	bI = u + 3
	ac = l3
G:
	ad = ac - 1
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c+ad))))
	if ae != bI {
		goto H
	}
	af = ac
	bJ = ae
	ag = ad
I:
	bK = af + c
	ah = 1
	bL = 2
	dm = bJ - bL
	*(*uint8)(unsafe.Add(a, uint32(bK-ah))) = uint8(dm)
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(bK-bL))))
	if bI == bM {
		af = af - ah
		bJ = bM
		ag = ag - ah
		goto I
	}
	ai = ag
J:
	bN = ai - 1
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(ai+(c-1)))))
	if bO == u {
		ai = bN
		goto J
	}
	bP = bO
	v = bN
K:
	dn = u + base.B2i32(bP != u+2)
	*(*uint8)(unsafe.Add(a, uint32(c+v))) = uint8(dn)
	do = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if do < v {
		ac = v
		goto G
	}
	goto a
w:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l3 <= j {
		goto h
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	e = de + w
	bw = (l3 - j) & 3
	if bw != 0 {
		goto L
	}
	ab = j
M:
	if 4294967292 < uint32(j-l3) {
		goto h
	}
	t = e & 255
	f = ab + c
	bC = l3 - ab
N:
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if uint32(dg) < uint32(t) {
		goto O
	}
P:
	bD = f + 1
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if uint32(dh) < uint32(t) {
		goto Q
	}
R:
	bE = f + 2
	di = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	if uint32(di) < uint32(t) {
		goto S
	}
T:
	bF = f + 3
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	if uint32(dj) < uint32(t) {
		goto U
	}
V:
	bG = 4
	bH = bC - bG
	if bH != 0 {
		f = f + bG
		bC = bH
		goto N
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l3
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = dk
	goto a
v:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(l0)+332)) = bq
	if l2 != 5 {
		b = l3
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if br != 0 {
		goto W
	}
	W = Fn25405(m, 80)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = W
	if W == 0 {
		goto X
	}
	bs = 10
	*(*int32)(unsafe.Add(a, uint32(l0)+328)) = bs
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	X = bs
	s = W
	Y = c8
Y:
	if Y < X {
		goto Z
	}
	Z = Fn25406(m, s, X<<4)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = Z
	if Z == 0 {
		goto aa
	}
	da = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	*(*int32)(unsafe.Add(a, uint32(l0)+328)) = da << 1
	db = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	bt = Z
	bu = db
ab:
	bv = bt + bu<<3
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(bv))) = l3
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	*(*int32)(unsafe.Add(a, uint32(l0)+332)) = dc + 1
i:
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = dd
	goto a
u:
	be = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if be != 0 {
		goto ac
	}
	O = Fn25405(m, 80)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = O
	if O == 0 {
		goto ad
	}
	bf = 10
	*(*int32)(unsafe.Add(a, uint32(l0)+328)) = bf
	i = O
	P = bf
ae:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	if P <= bg {
		goto af
	}
	R = i
	bh = bg
ag:
	bi = R + bh<<3
	bj = 1
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(bi))) = l3
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	*(*int32)(unsafe.Add(a, uint32(l0)+332)) = c0 + bj
	S = R
j:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if bk == 0 {
		goto ah
	}
	r = S
	U = bk
ai:
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	if bm < U {
		goto aj
	}
	V = Fn25406(m, r, U<<4)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = V
	if V == 0 {
		goto ak
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	*(*int32)(unsafe.Add(a, uint32(l0)+328)) = c3 << 1
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	bn = V
	bo = c4
al:
	bp = bn + bo<<3
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(bp))) = l3
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	*(*int32)(unsafe.Add(a, uint32(l0)+332)) = c5 + 1
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l3
	goto a
am:
	h = l3 - 1
an:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(h+c))))
	if cN&1 == 0 {
		goto ao
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if a8 != 0 {
		goto ap
	}
	K = Fn25405(m, 80)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = K
	if K == 0 {
		goto aq
	}
	a9 = 10
	*(*int32)(unsafe.Add(a, uint32(l0)+328)) = a9
	L = a9
	q = K
ar:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	if ba < L {
		goto as
	}
	N = Fn25406(m, q, L<<4)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = N
	if N == 0 {
		goto at
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	*(*int32)(unsafe.Add(a, uint32(l0)+328)) = cR << 1
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	bb = N
	bc = cS
au:
	bd = bb + bc<<3
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(bd))) = h
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	*(*int32)(unsafe.Add(a, uint32(l0)+332)) = cT + 1
k:
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = cU
	goto d
r:
	if l2 != 3 {
		goto f
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(cH+l3))))
	if cI != 5 {
		goto f
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if cJ == 6 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if J == -1 {
		goto av
	}
	if 0 <= J {
		goto aw
	}
ax:
	Fn26001(m, l0, l3, 1)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto b
	}
	goto a
q:
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if 0 < cF {
		goto ay
	}
az:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = l4 - 1
	goto a
p:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aD < 0 {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if aE != 0 {
		goto aA
	}
	x = Fn25405(m, 80)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = x
	if x == 0 {
		goto aB
	}
	aF = 10
	*(*int32)(unsafe.Add(a, uint32(l0)+328)) = aF
	y = aF
	n = x
aC:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	if aG < y {
		goto aD
	}
	z = Fn25406(m, n, y<<4)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = z
	if z == 0 {
		goto aE
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	*(*int32)(unsafe.Add(a, uint32(l0)+328)) = cg << 1
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	aH = z
	aI = ch
aF:
	aJ = aH + aI<<3
	aK = 1
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aD
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	*(*int32)(unsafe.Add(a, uint32(l0)+332)) = ci + aK
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = -1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if A != 0 {
		goto aG
	}
aH:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = -1
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+7)))
	if ck&1 != 0 {
		goto aI
	}
	B = l3
aJ:
	if l2 != 5 {
		b = B
		goto c
	}
	if A != 0 {
		goto aK
	}
	C = Fn25405(m, 80)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = C
	if C == 0 {
		goto aL
	}
	aO = 10
	*(*int32)(unsafe.Add(a, uint32(l0)+328)) = aO
	o = C
	D = aO
aM:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	if aP < D {
		goto aN
	}
	E = Fn25406(m, o, D<<4)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = E
	if E == 0 {
		goto aO
	}
	co = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	*(*int32)(unsafe.Add(a, uint32(l0)+328)) = co << 1
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	aQ = E
	aR = cp
aP:
	aS = aQ + aR<<3
	aT = 1
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(aS))) = l3
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	*(*int32)(unsafe.Add(a, uint32(l0)+332)) = cq + aT
l:
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = cr
	b = B
	goto c
o:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l3 <= ay {
		b = l3
		goto c
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	cb = ca + 2
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	l = ay
	az = 0
aQ:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l+cc))))
	aB = az - base.B2i32(aA == 22)
	if aB == 0 {
		goto aR
	}
aS:
	aC = l + 1
	if l3 != aC {
		l = aC
		az = aB + base.B2i32(aA&254 == 20)
		goto aQ
	}
	goto a
n:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l3 <= at {
		b = l3
		goto c
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	b8 = b7 + 1
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	k = at
	au = 0
aT:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(k+b9))))
	aw = au - base.B2i32(av == 22)
	if aw == 0 {
		goto aU
	}
aV:
	ax = k + 1
	if l3 != ax {
		k = ax
		au = aw + base.B2i32(av&254 == 20)
		goto aT
	}
	goto a
m:
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = b6
	goto c
t:
	if l3 <= 0 {
		goto d
	}
	goto am
aU:
	*(*uint8)(unsafe.Add(a, uint32(k+c))) = uint8(b8)
	goto aV
aR:
	*(*uint8)(unsafe.Add(a, uint32(l+c))) = uint8(cb)
	goto aS
aA:
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	y = aE
	n = cd
	goto aC
b:
	return
aB:
	*(*int32)(unsafe.Add(a, uint32(l0)+340)) = 7
	goto g
aD:
	aH = n
	aI = aG
	goto aF
aE:
	*(*int32)(unsafe.Add(a, uint32(l0)+340)) = 7
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = n
	goto g
aW:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	G = F + 1
	if G < l3 {
		goto aX
	}
	a6 = aL
aY:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = a6
	if l2 != 5 {
		b = l3
		goto c
	}
	Fn26001(m, l0, l3, 1)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto b
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = cE
	goto a
aG:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	if cj < aL {
		goto aW
	}
	goto aH
aI:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 0 < aM {
		goto aZ
	}
	aN = l3
a0:
	B = aN
	goto aJ
aZ:
	aN = aM
	goto a0
aK:
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	o = cl
	D = A
	goto aM
aL:
	*(*int32)(unsafe.Add(a, uint32(l0)+340)) = 7
	goto l
aN:
	aQ = o
	aR = aP
	goto aP
aO:
	*(*int32)(unsafe.Add(a, uint32(l0)+340)) = 7
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = o
	goto l
aX:
	aU = (l3 + (F ^ -1)) & 3
	if aU != 0 {
		goto a1
	}
	I = G
a2:
	if 3 <= uint32(l3-F-2) {
		goto a3
	}
a4:
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	a6 = cC
	goto aY
a1:
	H = G
	aV = aU
a5:
	aW = H + c
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	ct = cs&254 - 2
	*(*uint8)(unsafe.Add(a, uint32(aW))) = uint8(ct)
	aX = 1
	aY = H + aX
	aZ = aV - aX
	if aZ != 0 {
		H = aY
		aV = aZ
		goto a5
	}
	I = aY
	goto a2
a3:
	d = I + c
	a0 = l3 - I
a6:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	p = 254
	g = 2
	cv = cu&p - g
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(cv)
	a1 = d + 1
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	cx = cw&p - g
	*(*uint8)(unsafe.Add(a, uint32(a1))) = uint8(cx)
	a2 = d + g
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	cz = cy&p - g
	*(*uint8)(unsafe.Add(a, uint32(a2))) = uint8(cz)
	a3 = d + 3
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	cB = cA&p - g
	*(*uint8)(unsafe.Add(a, uint32(a3))) = uint8(cB)
	a4 = 4
	a5 = a0 - a4
	if a5 != 0 {
		d = d + a4
		a0 = a5
		goto a6
	}
	goto a4
ay:
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(l0)+332)) = cG
	goto az
f:
	cM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if cM != -1 {
		b = l3
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = l3
	goto a
av:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = l4 - 1
	goto a
aw:
	Fn26001(m, l0, J, 1)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = -2
	goto ax
ao:
	a7 = 1
	if 2 <= h+a7 {
		h = h - a7
		goto an
	}
	goto d
ap:
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	L = a8
	q = cO
	goto ar
aq:
	*(*int32)(unsafe.Add(a, uint32(l0)+340)) = 7
	goto k
as:
	bb = q
	bc = ba
	goto au
at:
	*(*int32)(unsafe.Add(a, uint32(l0)+340)) = 7
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = q
	goto k
ac:
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	i = cV
	P = be
	goto ae
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+340)) = 7
	S = 0
	goto j
af:
	Q = Fn25406(m, i, P<<4)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = Q
	if Q != 0 {
		cY = *(*int32)(unsafe.Add(a, uint32(l0)+328))
		*(*int32)(unsafe.Add(a, uint32(l0)+328)) = cY << 1
		cZ = *(*int32)(unsafe.Add(a, uint32(l0)+332))
		R = Q
		bh = cZ
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+340)) = 7
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = i
	S = i
	goto j
ah:
	T = Fn25405(m, 80)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = T
	if T != 0 {
		bl = 10
		*(*int32)(unsafe.Add(a, uint32(l0)+328)) = bl
		r = T
		U = bl
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+340)) = 7
	goto a
aj:
	bn = r
	bo = bm
	goto al
ak:
	*(*int32)(unsafe.Add(a, uint32(l0)+340)) = 7
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = r
	goto a
W:
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	X = br
	s = c6
	Y = bq
	goto Y
X:
	*(*int32)(unsafe.Add(a, uint32(l0)+340)) = 7
	goto i
Z:
	bt = s
	bu = Y
	goto ab
aa:
	*(*int32)(unsafe.Add(a, uint32(l0)+340)) = 7
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = s
	goto i
L:
	aa = j
	bx = bw
a7:
	by = aa + c
	df = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if uint32(df) < uint32(e&255) {
		goto a8
	}
a9:
	bz = 1
	bA = aa + bz
	bB = bx - bz
	if bB != 0 {
		aa = bA
		bx = bB
		goto a7
	}
	ab = bA
	goto M
a8:
	*(*uint8)(unsafe.Add(a, uint32(by))) = uint8(e)
	goto a9
O:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(e)
	goto P
Q:
	*(*uint8)(unsafe.Add(a, uint32(bD))) = uint8(e)
	goto R
S:
	*(*uint8)(unsafe.Add(a, uint32(bE))) = uint8(e)
	goto T
U:
	*(*uint8)(unsafe.Add(a, uint32(bF))) = uint8(e)
	goto V
H:
	bP = ae
	v = ad
	goto K
E:
	dq = bU - 2
	*(*uint8)(unsafe.Add(a, uint32(bT))) = uint8(dq)
	dr = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ak = dr
	goto F
z:
	if l4 <= b {
		goto e
	}
	bX = l4 - b
	if bX == 0 {
		goto e
	}
	base.MemoryFill(m, b+c, bW, bX)
	return
B:
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(bW)
	goto C
}
func Fn27327(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var eT, b, eu, eU, eH, eV, eI, eW, ev, eX, ew, eY, ex, eZ, ey, e0 int32
	var ez, eA, eB, eC, eD, eE, eF, e1, c, eG, d, e, eJ, f, eK, eL int32
	var eM, g, eN, eO, eP, eQ, eR, G, H, I, e2, J, K, h, e3, L int32
	var N, e4, O, P, e5, Q, R, S, e6, e7, e8, e9, fa, fb, fc, fd int32
	var fe, ff, fg, fh, fi, fj, fk, fl, T, U, V, fm, W, X, i, fn int32
	var Y, Z, fo, aa, ab, fp, ac, ad, ae, fq, fr, fs, ft, fu, fv, fw int32
	var fx, fy, fz, fA, fB, fC, fD, fE, fF, af, ag, ah, fG, ai, aj, j int32
	var fH, ak, al, fI, am, an, fJ, ao, ap, aq, fK, fL, fM, fN, fO, fP int32
	var fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, ar, as, at, f0, au, av int32
	var k, f1, aw, ax, f2, ay, az, f3, aA, aB, aC, f4, f5, f6, f7, f8 int32
	var f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, aD, aE, aF, gk, aG int32
	var aH, l, gl, aI, aJ, gm, aK, aL, gn, aM, aN, aO, gp, gq, gr, gs int32
	var gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, aP, aQ, aR, gF int32
	var aS, aT, n, gG, aU, aV, gH, aW, aX, gI, aY, aZ, a0, gJ, gK, gL int32
	var gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1 int32
	var g2, a1, a2, a3, g3, a4, a5, o, g4, a6, a7, g5, a8, a9, g6, ba int32
	var bb, bc, g7, g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, hk int32
	var hl, hm, bd, be, bf, hn, bg, bh, p, ho, bi, bj, hp, bk, bl, hq int32
	var bm, bn, bo, hr, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD int32
	var hE, hF, hG, bp, bq, br, hH, bs, bt, q, hI, bu, bv, hJ, bw, bx int32
	var hK, by, bz, bA, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW int32
	var hX, hY, hZ, h0, bB, bC, bD, h1, bE, bF, r, h2, bG, bH, h3, bI int32
	var bJ, h4, bK, bL, bM, h5, h6, h7, h8, h9, ia, ib, ic, id, ie, ig int32
	var ih, ii, ij, ik, il, bN, bO, bP, im, bQ, bR, s, in, bS, bT, io int32
	var bU, bV, ip, bW, bX, bY, iq, ir, is, it, iu, iv, iw, ix, iy, iz int32
	var iA, iB, iC, iD, iE, iF, bZ, b0, b1, iG, b2, b3, t, iH, b4, b5 int32
	var iI, b6, b7, iJ, b8, b9, ca, iK, iL, iM, iN, iO, iP, iQ, iR, iS int32
	var iT, iU, iV, iW, iX, iY, iZ, i0, i1, i2, i3, cb, cc, cd, i4, ce int32
	var cf, u, i5, cg, ch, i6, ci, cj, i7, ck, cl, cm, i8, i9, ja, jb int32
	var jc, jd, je, jf, jg, jh, ji, jj, jk, jl, jm, jn, cn, co, cp, jo int32
	var cq, cr, v, jp, cs, ct, jq, cu, cv, jr, cw, cx, cy, js, jt, ju int32
	var jv, jw, jx, jy, jz, jA, jB, jC, jD, jE, jF, jG, jH, cz, cA, cB int32
	var jI, cC, cD, w, jJ, cE, cF, jK, cG, cH, jL, cI, cJ, cK, jM, jN int32
	var jO, jP, jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ, j0, j1, cL, cM int32
	var cN, j2, cO, cP, x, j3, cQ, cR, j4, cS, cT, j5, cU, cV, cW, j6 int32
	var j7, j8, j9, ka, kb, kc, kd, ke, kf, kg, kh, ki, kj, kk, kl, cX int32
	var cY, cZ, km, c0, c1, y, kn, c2, c3, ko, c4, c5, kp, c6, c7, c8 int32
	var kq, kr, ks, kt, ku, kv, kw, kx, ky, kz, kA, kB, kC, kD, kE, kF int32
	var c9, da, db, kG, dc, dd, z, kH, de, df, kI, dg, dh, kJ, di, dj int32
	var dk, kK, kL, kM, kN, kO, kP, kQ, kR, kS, kT, kU, kV, kW, kX, kY int32
	var kZ, k0, k1, k2, k3, dl, dm, dn, k4, do, dp, A, k5, dq, dr, k6 int32
	var ds, dt, k7, du, dv, dw, k8, k9, la, lb, lc, ld, le, lf, lg, lh int32
	var li, lj, lk, ll, lm, ln, dx, dy, dz, lo, dA, dB, B, lp, dC, dD int32
	var lq, dE, dF, lr, dG, dH, dI, ls, lt, lu, lv, lw, lx, ly, lz, lA int32
	var lB, lC, lD, lE, lF, lG, lH, dJ, dK, dL, lI, dM, dN, C, lJ, dO int32
	var dP, lK, dQ, dR, lL, dS, dT, dU, lM, lN, lO, lP, lQ, lR, lS, lT int32
	var lU, lV, lW, lX, lY, lZ, l3, l4, dV, dW, dX, l5, dY, dZ, D, l6 int32
	var d0, d1, l7, d2, d3, l8, d4, d5, d6, l9, ma, mb, mc, md, me, mf int32
	var mg, mh, mi, mj, mk, ml, mm, mn, mo, d7, d8, d9, mp, ea, eb, E int32
	var mq, ec, ed, mr, ee, ef, ms, eg, eh, ei, mt, mu, mv, mw, mx, my int32
	var mz, mA, mB, mC, mD, mE, mF, mG, mH, mI, ej, ek, mJ, el, em, F int32
	var mK, en, eo, mL, ep, eq, mM, er, es, et, mN, mO, mP, mQ, mR, mS int32
	var mT, mU, mV, mW, mX, mY, mZ, m0, m1, m2, m3, m4, m5, m6, eS int32
	var m7, m8, m9, na, nb, nc, nd, ne, nf, ng, nh, ni, nj, nk, nl, nm int64
	var nn, no, np, nq, nr, ns, nt, nu, nv, nw, nx, ny, nz, nA, nB, nC int64
	var nD, nE, nF, nG, nH, nI, nJ, nK, nL, nM, nN, nO, nP, nQ, nR, nS int64
	var nT, nU, nV, nW, nX, nY, nZ, n0, n1, n2, n3, n4, n5, n6, n7, n8 int64
	var n9, oa, ob, oc, od, oe, of, og, oh, oi, oj, ok, ol, om, on, oo int64
	var op, oq, or, os, ot, ou, ov, ow, ox, oy, oz, oA, oB, oC, oD, oE int64
	var oF, oG, oH, oI, oJ, oK, oL, oM, oN, oO, oP, oQ, oR, oS, oT, oU int64
	var oV, oW, oX, oY, oZ, o0, o1, o2, o3, o4, o5, o6, o7, o8, o9, pa int64
	var pb, pc, pd, pe, pf, pg, ph, pi, pj, pk, pl, pm, pn, po, pp, pq int64
	eT = m.G0
	b = eT - 800
	m.G0 = b
	eu = 4
	eU = *(*int32)(unsafe.Add(a, uint32(l1+eu)))
	eH = 8
	eV = *(*int32)(unsafe.Add(a, uint32(l1+eH)))
	eI = 12
	eW = *(*int32)(unsafe.Add(a, uint32(l1+eI)))
	ev = 16
	eX = *(*int32)(unsafe.Add(a, uint32(l1+ev)))
	ew = 20
	eY = *(*int32)(unsafe.Add(a, uint32(l1+ew)))
	ex = 24
	eZ = *(*int32)(unsafe.Add(a, uint32(l1+ex)))
	ey = 28
	e0 = *(*int32)(unsafe.Add(a, uint32(l1+ey)))
	ez = *(*int32)(unsafe.Add(a, uint32(l0+eu)))
	eA = *(*int32)(unsafe.Add(a, uint32(l0+eH)))
	eB = *(*int32)(unsafe.Add(a, uint32(l0+eI)))
	eC = *(*int32)(unsafe.Add(a, uint32(l0+ev)))
	eD = *(*int32)(unsafe.Add(a, uint32(l0+ew)))
	eE = *(*int32)(unsafe.Add(a, uint32(l0+ex)))
	eF = *(*int32)(unsafe.Add(a, uint32(l0+ey)))
	e1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = l2 - -64
	eG = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c))) = eG ^ 33620224
	*(*int64)(unsafe.Add(a, uint32(l2+56))) = 7095959494080274965
	d = l2 + 48
	*(*int64)(unsafe.Add(a, uint32(d))) = 939006032783409408
	*(*int64)(unsafe.Add(a, uint32(l2+40))) = -2510557285622673120
	e = l2 + 32
	*(*int64)(unsafe.Add(a, uint32(e))) = -1067420811828642341
	eJ = e1 ^ eG
	*(*int32)(unsafe.Add(a, uint32(l2))) = eJ
	*(*int32)(unsafe.Add(a, uint32(l2+92))) = eF ^ -584534669
	*(*int32)(unsafe.Add(a, uint32(l2+88))) = eE ^ 1110511904
	*(*int32)(unsafe.Add(a, uint32(l2+84))) = eD ^ -248528275
	f = l2 + 80
	*(*int32)(unsafe.Add(a, uint32(f))) = eC ^ 1427652059
	*(*int32)(unsafe.Add(a, uint32(l2+76))) = eB ^ 1652156816
	*(*int32)(unsafe.Add(a, uint32(l2+72))) = eA ^ 1496785429
	*(*int32)(unsafe.Add(a, uint32(l2+68))) = ez ^ 218629379
	eK = e0 ^ eF
	*(*int32)(unsafe.Add(a, uint32(l2+ey))) = eK
	eL = eZ ^ eE
	*(*int32)(unsafe.Add(a, uint32(l2+ex))) = eL
	eM = eY ^ eD
	*(*int32)(unsafe.Add(a, uint32(l2+ew))) = eM
	g = l2 + ev
	eN = eX ^ eC
	*(*int32)(unsafe.Add(a, uint32(g))) = eN
	eO = eW ^ eB
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = eO
	eP = eV ^ eA
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = eP
	eQ = eU ^ ez
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = eQ
	eR = eu
	for {
		m7 = *(*int64)(unsafe.Add(a, uint32(f)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+792)) = m7
		m8 = *(*int64)(unsafe.Add(a, uint32(f)))
		*(*int64)(unsafe.Add(a, uint32(b)+784)) = m8
		m9 = *(*int64)(unsafe.Add(a, uint32(c)))
		*(*int64)(unsafe.Add(a, uint32(b)+752)) = m9
		na = *(*int64)(unsafe.Add(a, uint32(c)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+760)) = na
		nb = *(*int64)(unsafe.Add(a, uint32(f)))
		*(*int64)(unsafe.Add(a, uint32(b)+736)) = nb
		nc = *(*int64)(unsafe.Add(a, uint32(f)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+744)) = nc
		G = b + 768
		H = b + 752
		I = b + 736
		e2 = *(*int32)(unsafe.Add(a, uint32(I)))
		J = *(*int32)(unsafe.Add(a, uint32(H)+12))
		K = 22
		h = 1020
		e3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(K)%32))&h)+uint32(_consts[152])))
		L = *(*int32)(unsafe.Add(a, uint32(H)+8))
		N = 14
		e4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(N)%32))&h)+uint32(_consts[153])))
		O = *(*int32)(unsafe.Add(a, uint32(H)+4))
		P = 6
		e5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(P)%32))&h)+uint32(_consts[154])))
		Q = *(*int32)(unsafe.Add(a, uint32(H)))
		R = 255
		S = 2
		e6 = *(*int32)(unsafe.Add(a, uint32(Q&R<<(uint(S)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(G))) = e2 ^ (e3 ^ (e4 ^ (e5 ^ e6)))
		e7 = *(*int32)(unsafe.Add(a, uint32(I)+4))
		e8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(K)%32))&h)+uint32(_consts[152])))
		e9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(N)%32))&h)+uint32(_consts[153])))
		fa = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(P)%32))&h)+uint32(_consts[154])))
		fb = *(*int32)(unsafe.Add(a, uint32(O&R<<(uint(S)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(G)+4)) = e7 ^ (e8 ^ (e9 ^ (fa ^ fb)))
		fc = *(*int32)(unsafe.Add(a, uint32(I)+8))
		fd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(K)%32))&h)+uint32(_consts[152])))
		fe = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(N)%32))&h)+uint32(_consts[153])))
		ff = *(*int32)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(P)%32))&h)+uint32(_consts[154])))
		fg = *(*int32)(unsafe.Add(a, uint32(L&R<<(uint(S)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(G)+8)) = fc ^ (fd ^ (fe ^ (ff ^ fg)))
		fh = *(*int32)(unsafe.Add(a, uint32(I)+12))
		fi = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(K)%32))&h)+uint32(_consts[152])))
		fj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(N)%32))&h)+uint32(_consts[153])))
		fk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(P)%32))&h)+uint32(_consts[154])))
		fl = *(*int32)(unsafe.Add(a, uint32(J&R<<(uint(S)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(G)+12)) = fh ^ (fi ^ (fj ^ (fk ^ fl)))
		nd = *(*int64)(unsafe.Add(a, uint32(b)+776))
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = nd
		ne = *(*int64)(unsafe.Add(a, uint32(b)+768))
		*(*int64)(unsafe.Add(a, uint32(f))) = ne
		nf = *(*int64)(unsafe.Add(a, uint32(d)))
		*(*int64)(unsafe.Add(a, uint32(b)+720)) = nf
		ng = *(*int64)(unsafe.Add(a, uint32(d)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+728)) = ng
		nh = *(*int64)(unsafe.Add(a, uint32(c)))
		*(*int64)(unsafe.Add(a, uint32(b)+704)) = nh
		ni = *(*int64)(unsafe.Add(a, uint32(c)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+712)) = ni
		T = b + 768
		U = b + 720
		V = b + 704
		fm = *(*int32)(unsafe.Add(a, uint32(V)))
		W = *(*int32)(unsafe.Add(a, uint32(U)+12))
		X = 22
		i = 1020
		fn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(X)%32))&i)+uint32(_consts[152])))
		Y = *(*int32)(unsafe.Add(a, uint32(U)+8))
		Z = 14
		fo = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(Z)%32))&i)+uint32(_consts[153])))
		aa = *(*int32)(unsafe.Add(a, uint32(U)+4))
		ab = 6
		fp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(ab)%32))&i)+uint32(_consts[154])))
		ac = *(*int32)(unsafe.Add(a, uint32(U)))
		ad = 255
		ae = 2
		fq = *(*int32)(unsafe.Add(a, uint32(ac&ad<<(uint(ae)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(T))) = fm ^ (fn ^ (fo ^ (fp ^ fq)))
		fr = *(*int32)(unsafe.Add(a, uint32(V)+4))
		fs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(X)%32))&i)+uint32(_consts[152])))
		ft = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(Z)%32))&i)+uint32(_consts[153])))
		fu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(ab)%32))&i)+uint32(_consts[154])))
		fv = *(*int32)(unsafe.Add(a, uint32(aa&ad<<(uint(ae)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(T)+4)) = fr ^ (fs ^ (ft ^ (fu ^ fv)))
		fw = *(*int32)(unsafe.Add(a, uint32(V)+8))
		fx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(X)%32))&i)+uint32(_consts[152])))
		fy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(Z)%32))&i)+uint32(_consts[153])))
		fz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(ab)%32))&i)+uint32(_consts[154])))
		fA = *(*int32)(unsafe.Add(a, uint32(Y&ad<<(uint(ae)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(T)+8)) = fw ^ (fx ^ (fy ^ (fz ^ fA)))
		fB = *(*int32)(unsafe.Add(a, uint32(V)+12))
		fC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(X)%32))&i)+uint32(_consts[152])))
		fD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(Z)%32))&i)+uint32(_consts[153])))
		fE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(ab)%32))&i)+uint32(_consts[154])))
		fF = *(*int32)(unsafe.Add(a, uint32(W&ad<<(uint(ae)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(T)+12)) = fB ^ (fC ^ (fD ^ (fE ^ fF)))
		nj = *(*int64)(unsafe.Add(a, uint32(b)+776))
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = nj
		nk = *(*int64)(unsafe.Add(a, uint32(b)+768))
		*(*int64)(unsafe.Add(a, uint32(c))) = nk
		nl = *(*int64)(unsafe.Add(a, uint32(e)))
		*(*int64)(unsafe.Add(a, uint32(b)+688)) = nl
		nm = *(*int64)(unsafe.Add(a, uint32(e)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+696)) = nm
		nn = *(*int64)(unsafe.Add(a, uint32(d)))
		*(*int64)(unsafe.Add(a, uint32(b)+672)) = nn
		no = *(*int64)(unsafe.Add(a, uint32(d)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+680)) = no
		af = b + 768
		ag = b + 688
		ah = b + 672
		fG = *(*int32)(unsafe.Add(a, uint32(ah)))
		ai = *(*int32)(unsafe.Add(a, uint32(ag)+12))
		aj = 22
		j = 1020
		fH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(aj)%32))&j)+uint32(_consts[152])))
		ak = *(*int32)(unsafe.Add(a, uint32(ag)+8))
		al = 14
		fI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(al)%32))&j)+uint32(_consts[153])))
		am = *(*int32)(unsafe.Add(a, uint32(ag)+4))
		an = 6
		fJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(an)%32))&j)+uint32(_consts[154])))
		ao = *(*int32)(unsafe.Add(a, uint32(ag)))
		ap = 255
		aq = 2
		fK = *(*int32)(unsafe.Add(a, uint32(ao&ap<<(uint(aq)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(af))) = fG ^ (fH ^ (fI ^ (fJ ^ fK)))
		fL = *(*int32)(unsafe.Add(a, uint32(ah)+4))
		fM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ao)>>(uint(aj)%32))&j)+uint32(_consts[152])))
		fN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(al)%32))&j)+uint32(_consts[153])))
		fO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(an)%32))&j)+uint32(_consts[154])))
		fP = *(*int32)(unsafe.Add(a, uint32(am&ap<<(uint(aq)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(af)+4)) = fL ^ (fM ^ (fN ^ (fO ^ fP)))
		fQ = *(*int32)(unsafe.Add(a, uint32(ah)+8))
		fR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(aj)%32))&j)+uint32(_consts[152])))
		fS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ao)>>(uint(al)%32))&j)+uint32(_consts[153])))
		fT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(an)%32))&j)+uint32(_consts[154])))
		fU = *(*int32)(unsafe.Add(a, uint32(ak&ap<<(uint(aq)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(af)+8)) = fQ ^ (fR ^ (fS ^ (fT ^ fU)))
		fV = *(*int32)(unsafe.Add(a, uint32(ah)+12))
		fW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(aj)%32))&j)+uint32(_consts[152])))
		fX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(al)%32))&j)+uint32(_consts[153])))
		fY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ao)>>(uint(an)%32))&j)+uint32(_consts[154])))
		fZ = *(*int32)(unsafe.Add(a, uint32(ai&ap<<(uint(aq)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(af)+12)) = fV ^ (fW ^ (fX ^ (fY ^ fZ)))
		np = *(*int64)(unsafe.Add(a, uint32(b)+776))
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = np
		nq = *(*int64)(unsafe.Add(a, uint32(b)+768))
		*(*int64)(unsafe.Add(a, uint32(d))) = nq
		nr = *(*int64)(unsafe.Add(a, uint32(g)))
		*(*int64)(unsafe.Add(a, uint32(b)+656)) = nr
		ns = *(*int64)(unsafe.Add(a, uint32(g)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+664)) = ns
		nt = *(*int64)(unsafe.Add(a, uint32(e)))
		*(*int64)(unsafe.Add(a, uint32(b)+640)) = nt
		nu = *(*int64)(unsafe.Add(a, uint32(e)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+648)) = nu
		ar = b + 768
		as = b + 656
		at = b + 640
		f0 = *(*int32)(unsafe.Add(a, uint32(at)))
		au = *(*int32)(unsafe.Add(a, uint32(as)+12))
		av = 22
		k = 1020
		f1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(au)>>(uint(av)%32))&k)+uint32(_consts[152])))
		aw = *(*int32)(unsafe.Add(a, uint32(as)+8))
		ax = 14
		f2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aw)>>(uint(ax)%32))&k)+uint32(_consts[153])))
		ay = *(*int32)(unsafe.Add(a, uint32(as)+4))
		az = 6
		f3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ay)>>(uint(az)%32))&k)+uint32(_consts[154])))
		aA = *(*int32)(unsafe.Add(a, uint32(as)))
		aB = 255
		aC = 2
		f4 = *(*int32)(unsafe.Add(a, uint32(aA&aB<<(uint(aC)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(ar))) = f0 ^ (f1 ^ (f2 ^ (f3 ^ f4)))
		f5 = *(*int32)(unsafe.Add(a, uint32(at)+4))
		f6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aA)>>(uint(av)%32))&k)+uint32(_consts[152])))
		f7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(au)>>(uint(ax)%32))&k)+uint32(_consts[153])))
		f8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aw)>>(uint(az)%32))&k)+uint32(_consts[154])))
		f9 = *(*int32)(unsafe.Add(a, uint32(ay&aB<<(uint(aC)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(ar)+4)) = f5 ^ (f6 ^ (f7 ^ (f8 ^ f9)))
		ga = *(*int32)(unsafe.Add(a, uint32(at)+8))
		gb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ay)>>(uint(av)%32))&k)+uint32(_consts[152])))
		gc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aA)>>(uint(ax)%32))&k)+uint32(_consts[153])))
		gd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(au)>>(uint(az)%32))&k)+uint32(_consts[154])))
		ge = *(*int32)(unsafe.Add(a, uint32(aw&aB<<(uint(aC)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(ar)+8)) = ga ^ (gb ^ (gc ^ (gd ^ ge)))
		gf = *(*int32)(unsafe.Add(a, uint32(at)+12))
		gg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aw)>>(uint(av)%32))&k)+uint32(_consts[152])))
		gh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ay)>>(uint(ax)%32))&k)+uint32(_consts[153])))
		gi = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aA)>>(uint(az)%32))&k)+uint32(_consts[154])))
		gj = *(*int32)(unsafe.Add(a, uint32(au&aB<<(uint(aC)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(ar)+12)) = gf ^ (gg ^ (gh ^ (gi ^ gj)))
		nv = *(*int64)(unsafe.Add(a, uint32(b)+776))
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = nv
		nw = *(*int64)(unsafe.Add(a, uint32(b)+768))
		*(*int64)(unsafe.Add(a, uint32(e))) = nw
		nx = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(b)+624)) = nx
		ny = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+632)) = ny
		nz = *(*int64)(unsafe.Add(a, uint32(g)))
		*(*int64)(unsafe.Add(a, uint32(b)+608)) = nz
		nA = *(*int64)(unsafe.Add(a, uint32(g)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+616)) = nA
		aD = b + 768
		aE = b + 624
		aF = b + 608
		gk = *(*int32)(unsafe.Add(a, uint32(aF)))
		aG = *(*int32)(unsafe.Add(a, uint32(aE)+12))
		aH = 22
		l = 1020
		gl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aG)>>(uint(aH)%32))&l)+uint32(_consts[152])))
		aI = *(*int32)(unsafe.Add(a, uint32(aE)+8))
		aJ = 14
		gm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aI)>>(uint(aJ)%32))&l)+uint32(_consts[153])))
		aK = *(*int32)(unsafe.Add(a, uint32(aE)+4))
		aL = 6
		gn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aK)>>(uint(aL)%32))&l)+uint32(_consts[154])))
		aM = *(*int32)(unsafe.Add(a, uint32(aE)))
		aN = 255
		aO = 2
		gp = *(*int32)(unsafe.Add(a, uint32(aM&aN<<(uint(aO)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(aD))) = gk ^ (gl ^ (gm ^ (gn ^ gp)))
		gq = *(*int32)(unsafe.Add(a, uint32(aF)+4))
		gr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aM)>>(uint(aH)%32))&l)+uint32(_consts[152])))
		gs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aG)>>(uint(aJ)%32))&l)+uint32(_consts[153])))
		gt = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aI)>>(uint(aL)%32))&l)+uint32(_consts[154])))
		gu = *(*int32)(unsafe.Add(a, uint32(aK&aN<<(uint(aO)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(aD)+4)) = gq ^ (gr ^ (gs ^ (gt ^ gu)))
		gv = *(*int32)(unsafe.Add(a, uint32(aF)+8))
		gw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aK)>>(uint(aH)%32))&l)+uint32(_consts[152])))
		gx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aM)>>(uint(aJ)%32))&l)+uint32(_consts[153])))
		gy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aG)>>(uint(aL)%32))&l)+uint32(_consts[154])))
		gz = *(*int32)(unsafe.Add(a, uint32(aI&aN<<(uint(aO)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(aD)+8)) = gv ^ (gw ^ (gx ^ (gy ^ gz)))
		gA = *(*int32)(unsafe.Add(a, uint32(aF)+12))
		gB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aI)>>(uint(aH)%32))&l)+uint32(_consts[152])))
		gC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aK)>>(uint(aJ)%32))&l)+uint32(_consts[153])))
		gD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aM)>>(uint(aL)%32))&l)+uint32(_consts[154])))
		gE = *(*int32)(unsafe.Add(a, uint32(aG&aN<<(uint(aO)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(aD)+12)) = gA ^ (gB ^ (gC ^ (gD ^ gE)))
		nB = *(*int64)(unsafe.Add(a, uint32(b)+776))
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = nB
		nC = *(*int64)(unsafe.Add(a, uint32(b)+768))
		*(*int64)(unsafe.Add(a, uint32(g))) = nC
		nD = *(*int64)(unsafe.Add(a, uint32(b)+784))
		*(*int64)(unsafe.Add(a, uint32(b)+592)) = nD
		nE = *(*int64)(unsafe.Add(a, uint32(b)+792))
		*(*int64)(unsafe.Add(a, uint32(b)+600)) = nE
		nF = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(b)+576)) = nF
		nG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+584)) = nG
		aP = b + 768
		aQ = b + 592
		aR = b + 576
		gF = *(*int32)(unsafe.Add(a, uint32(aR)))
		aS = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
		aT = 22
		n = 1020
		gG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aS)>>(uint(aT)%32))&n)+uint32(_consts[152])))
		aU = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
		aV = 14
		gH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aU)>>(uint(aV)%32))&n)+uint32(_consts[153])))
		aW = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
		aX = 6
		gI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aW)>>(uint(aX)%32))&n)+uint32(_consts[154])))
		aY = *(*int32)(unsafe.Add(a, uint32(aQ)))
		aZ = 255
		a0 = 2
		gJ = *(*int32)(unsafe.Add(a, uint32(aY&aZ<<(uint(a0)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(aP))) = gF ^ (gG ^ (gH ^ (gI ^ gJ)))
		gK = *(*int32)(unsafe.Add(a, uint32(aR)+4))
		gL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aY)>>(uint(aT)%32))&n)+uint32(_consts[152])))
		gM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aS)>>(uint(aV)%32))&n)+uint32(_consts[153])))
		gN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aU)>>(uint(aX)%32))&n)+uint32(_consts[154])))
		gO = *(*int32)(unsafe.Add(a, uint32(aW&aZ<<(uint(a0)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(aP)+4)) = gK ^ (gL ^ (gM ^ (gN ^ gO)))
		gP = *(*int32)(unsafe.Add(a, uint32(aR)+8))
		gQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aW)>>(uint(aT)%32))&n)+uint32(_consts[152])))
		gR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aY)>>(uint(aV)%32))&n)+uint32(_consts[153])))
		gS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aS)>>(uint(aX)%32))&n)+uint32(_consts[154])))
		gT = *(*int32)(unsafe.Add(a, uint32(aU&aZ<<(uint(a0)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(aP)+8)) = gP ^ (gQ ^ (gR ^ (gS ^ gT)))
		gU = *(*int32)(unsafe.Add(a, uint32(aR)+12))
		gV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aU)>>(uint(aT)%32))&n)+uint32(_consts[152])))
		gW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aW)>>(uint(aV)%32))&n)+uint32(_consts[153])))
		gX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aY)>>(uint(aX)%32))&n)+uint32(_consts[154])))
		gY = *(*int32)(unsafe.Add(a, uint32(aS&aZ<<(uint(a0)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(aP)+12)) = gU ^ (gV ^ (gW ^ (gX ^ gY)))
		gZ = *(*int32)(unsafe.Add(a, uint32(b)+780))
		*(*int32)(unsafe.Add(a, uint32(l2)+12)) = gZ ^ eB
		g0 = *(*int32)(unsafe.Add(a, uint32(b)+776))
		*(*int32)(unsafe.Add(a, uint32(l2)+8)) = g0 ^ eA
		g1 = *(*int32)(unsafe.Add(a, uint32(b)+772))
		*(*int32)(unsafe.Add(a, uint32(l2)+4)) = g1 ^ ez
		g2 = *(*int32)(unsafe.Add(a, uint32(b)+768))
		*(*int32)(unsafe.Add(a, uint32(l2))) = g2 ^ eG
		nH = *(*int64)(unsafe.Add(a, uint32(f)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+792)) = nH
		nI = *(*int64)(unsafe.Add(a, uint32(f)))
		*(*int64)(unsafe.Add(a, uint32(b)+784)) = nI
		nJ = *(*int64)(unsafe.Add(a, uint32(c)))
		*(*int64)(unsafe.Add(a, uint32(b)+560)) = nJ
		nK = *(*int64)(unsafe.Add(a, uint32(c)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+568)) = nK
		nL = *(*int64)(unsafe.Add(a, uint32(f)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+552)) = nL
		nM = *(*int64)(unsafe.Add(a, uint32(f)))
		*(*int64)(unsafe.Add(a, uint32(b)+544)) = nM
		a1 = b + 768
		a2 = b + 560
		a3 = b + 544
		g3 = *(*int32)(unsafe.Add(a, uint32(a3)))
		a4 = *(*int32)(unsafe.Add(a, uint32(a2)+12))
		a5 = 22
		o = 1020
		g4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a4)>>(uint(a5)%32))&o)+uint32(_consts[152])))
		a6 = *(*int32)(unsafe.Add(a, uint32(a2)+8))
		a7 = 14
		g5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a6)>>(uint(a7)%32))&o)+uint32(_consts[153])))
		a8 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
		a9 = 6
		g6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a8)>>(uint(a9)%32))&o)+uint32(_consts[154])))
		ba = *(*int32)(unsafe.Add(a, uint32(a2)))
		bb = 255
		bc = 2
		g7 = *(*int32)(unsafe.Add(a, uint32(ba&bb<<(uint(bc)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(a1))) = g3 ^ (g4 ^ (g5 ^ (g6 ^ g7)))
		g8 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
		g9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ba)>>(uint(a5)%32))&o)+uint32(_consts[152])))
		ha = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a4)>>(uint(a7)%32))&o)+uint32(_consts[153])))
		hb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a6)>>(uint(a9)%32))&o)+uint32(_consts[154])))
		hc = *(*int32)(unsafe.Add(a, uint32(a8&bb<<(uint(bc)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(a1)+4)) = g8 ^ (g9 ^ (ha ^ (hb ^ hc)))
		hd = *(*int32)(unsafe.Add(a, uint32(a3)+8))
		he = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a8)>>(uint(a5)%32))&o)+uint32(_consts[152])))
		hf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ba)>>(uint(a7)%32))&o)+uint32(_consts[153])))
		hg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a4)>>(uint(a9)%32))&o)+uint32(_consts[154])))
		hh = *(*int32)(unsafe.Add(a, uint32(a6&bb<<(uint(bc)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(a1)+8)) = hd ^ (he ^ (hf ^ (hg ^ hh)))
		hi = *(*int32)(unsafe.Add(a, uint32(a3)+12))
		hj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a6)>>(uint(a5)%32))&o)+uint32(_consts[152])))
		hk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a8)>>(uint(a7)%32))&o)+uint32(_consts[153])))
		hl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ba)>>(uint(a9)%32))&o)+uint32(_consts[154])))
		hm = *(*int32)(unsafe.Add(a, uint32(a4&bb<<(uint(bc)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(a1)+12)) = hi ^ (hj ^ (hk ^ (hl ^ hm)))
		nN = *(*int64)(unsafe.Add(a, uint32(b)+776))
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = nN
		nO = *(*int64)(unsafe.Add(a, uint32(b)+768))
		*(*int64)(unsafe.Add(a, uint32(f))) = nO
		nP = *(*int64)(unsafe.Add(a, uint32(d)))
		*(*int64)(unsafe.Add(a, uint32(b)+528)) = nP
		nQ = *(*int64)(unsafe.Add(a, uint32(d)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+536)) = nQ
		nR = *(*int64)(unsafe.Add(a, uint32(c)))
		*(*int64)(unsafe.Add(a, uint32(b)+512)) = nR
		nS = *(*int64)(unsafe.Add(a, uint32(c)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+520)) = nS
		bd = b + 768
		be = b + 528
		bf = b + 512
		hn = *(*int32)(unsafe.Add(a, uint32(bf)))
		bg = *(*int32)(unsafe.Add(a, uint32(be)+12))
		bh = 22
		p = 1020
		ho = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bg)>>(uint(bh)%32))&p)+uint32(_consts[152])))
		bi = *(*int32)(unsafe.Add(a, uint32(be)+8))
		bj = 14
		hp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bi)>>(uint(bj)%32))&p)+uint32(_consts[153])))
		bk = *(*int32)(unsafe.Add(a, uint32(be)+4))
		bl = 6
		hq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(bl)%32))&p)+uint32(_consts[154])))
		bm = *(*int32)(unsafe.Add(a, uint32(be)))
		bn = 255
		bo = 2
		hr = *(*int32)(unsafe.Add(a, uint32(bm&bn<<(uint(bo)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(bd))) = hn ^ (ho ^ (hp ^ (hq ^ hr)))
		hs = *(*int32)(unsafe.Add(a, uint32(bf)+4))
		ht = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bm)>>(uint(bh)%32))&p)+uint32(_consts[152])))
		hu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bg)>>(uint(bj)%32))&p)+uint32(_consts[153])))
		hv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bi)>>(uint(bl)%32))&p)+uint32(_consts[154])))
		hw = *(*int32)(unsafe.Add(a, uint32(bk&bn<<(uint(bo)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(bd)+4)) = hs ^ (ht ^ (hu ^ (hv ^ hw)))
		hx = *(*int32)(unsafe.Add(a, uint32(bf)+8))
		hy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(bh)%32))&p)+uint32(_consts[152])))
		hz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bm)>>(uint(bj)%32))&p)+uint32(_consts[153])))
		hA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bg)>>(uint(bl)%32))&p)+uint32(_consts[154])))
		hB = *(*int32)(unsafe.Add(a, uint32(bi&bn<<(uint(bo)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(bd)+8)) = hx ^ (hy ^ (hz ^ (hA ^ hB)))
		hC = *(*int32)(unsafe.Add(a, uint32(bf)+12))
		hD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bi)>>(uint(bh)%32))&p)+uint32(_consts[152])))
		hE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(bj)%32))&p)+uint32(_consts[153])))
		hF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bm)>>(uint(bl)%32))&p)+uint32(_consts[154])))
		hG = *(*int32)(unsafe.Add(a, uint32(bg&bn<<(uint(bo)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(bd)+12)) = hC ^ (hD ^ (hE ^ (hF ^ hG)))
		nT = *(*int64)(unsafe.Add(a, uint32(b)+776))
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = nT
		nU = *(*int64)(unsafe.Add(a, uint32(b)+768))
		*(*int64)(unsafe.Add(a, uint32(c))) = nU
		nV = *(*int64)(unsafe.Add(a, uint32(e)))
		*(*int64)(unsafe.Add(a, uint32(b)+496)) = nV
		nW = *(*int64)(unsafe.Add(a, uint32(e)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+504)) = nW
		nX = *(*int64)(unsafe.Add(a, uint32(d)))
		*(*int64)(unsafe.Add(a, uint32(b)+480)) = nX
		nY = *(*int64)(unsafe.Add(a, uint32(d)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+488)) = nY
		bp = b + 768
		bq = b + 496
		br = b + 480
		hH = *(*int32)(unsafe.Add(a, uint32(br)))
		bs = *(*int32)(unsafe.Add(a, uint32(bq)+12))
		bt = 22
		q = 1020
		hI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bs)>>(uint(bt)%32))&q)+uint32(_consts[152])))
		bu = *(*int32)(unsafe.Add(a, uint32(bq)+8))
		bv = 14
		hJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bu)>>(uint(bv)%32))&q)+uint32(_consts[153])))
		bw = *(*int32)(unsafe.Add(a, uint32(bq)+4))
		bx = 6
		hK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bw)>>(uint(bx)%32))&q)+uint32(_consts[154])))
		by = *(*int32)(unsafe.Add(a, uint32(bq)))
		bz = 255
		bA = 2
		hL = *(*int32)(unsafe.Add(a, uint32(by&bz<<(uint(bA)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(bp))) = hH ^ (hI ^ (hJ ^ (hK ^ hL)))
		hM = *(*int32)(unsafe.Add(a, uint32(br)+4))
		hN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(by)>>(uint(bt)%32))&q)+uint32(_consts[152])))
		hO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bs)>>(uint(bv)%32))&q)+uint32(_consts[153])))
		hP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bu)>>(uint(bx)%32))&q)+uint32(_consts[154])))
		hQ = *(*int32)(unsafe.Add(a, uint32(bw&bz<<(uint(bA)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(bp)+4)) = hM ^ (hN ^ (hO ^ (hP ^ hQ)))
		hR = *(*int32)(unsafe.Add(a, uint32(br)+8))
		hS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bw)>>(uint(bt)%32))&q)+uint32(_consts[152])))
		hT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(by)>>(uint(bv)%32))&q)+uint32(_consts[153])))
		hU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bs)>>(uint(bx)%32))&q)+uint32(_consts[154])))
		hV = *(*int32)(unsafe.Add(a, uint32(bu&bz<<(uint(bA)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(bp)+8)) = hR ^ (hS ^ (hT ^ (hU ^ hV)))
		hW = *(*int32)(unsafe.Add(a, uint32(br)+12))
		hX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bu)>>(uint(bt)%32))&q)+uint32(_consts[152])))
		hY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bw)>>(uint(bv)%32))&q)+uint32(_consts[153])))
		hZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(by)>>(uint(bx)%32))&q)+uint32(_consts[154])))
		h0 = *(*int32)(unsafe.Add(a, uint32(bs&bz<<(uint(bA)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(bp)+12)) = hW ^ (hX ^ (hY ^ (hZ ^ h0)))
		nZ = *(*int64)(unsafe.Add(a, uint32(b)+776))
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = nZ
		n0 = *(*int64)(unsafe.Add(a, uint32(b)+768))
		*(*int64)(unsafe.Add(a, uint32(d))) = n0
		n1 = *(*int64)(unsafe.Add(a, uint32(g)))
		*(*int64)(unsafe.Add(a, uint32(b)+464)) = n1
		n2 = *(*int64)(unsafe.Add(a, uint32(g)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+472)) = n2
		n3 = *(*int64)(unsafe.Add(a, uint32(e)))
		*(*int64)(unsafe.Add(a, uint32(b)+448)) = n3
		n4 = *(*int64)(unsafe.Add(a, uint32(e)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+456)) = n4
		bB = b + 768
		bC = b + 464
		bD = b + 448
		h1 = *(*int32)(unsafe.Add(a, uint32(bD)))
		bE = *(*int32)(unsafe.Add(a, uint32(bC)+12))
		bF = 22
		r = 1020
		h2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bE)>>(uint(bF)%32))&r)+uint32(_consts[152])))
		bG = *(*int32)(unsafe.Add(a, uint32(bC)+8))
		bH = 14
		h3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bG)>>(uint(bH)%32))&r)+uint32(_consts[153])))
		bI = *(*int32)(unsafe.Add(a, uint32(bC)+4))
		bJ = 6
		h4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bI)>>(uint(bJ)%32))&r)+uint32(_consts[154])))
		bK = *(*int32)(unsafe.Add(a, uint32(bC)))
		bL = 255
		bM = 2
		h5 = *(*int32)(unsafe.Add(a, uint32(bK&bL<<(uint(bM)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(bB))) = h1 ^ (h2 ^ (h3 ^ (h4 ^ h5)))
		h6 = *(*int32)(unsafe.Add(a, uint32(bD)+4))
		h7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bK)>>(uint(bF)%32))&r)+uint32(_consts[152])))
		h8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bE)>>(uint(bH)%32))&r)+uint32(_consts[153])))
		h9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bG)>>(uint(bJ)%32))&r)+uint32(_consts[154])))
		ia = *(*int32)(unsafe.Add(a, uint32(bI&bL<<(uint(bM)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(bB)+4)) = h6 ^ (h7 ^ (h8 ^ (h9 ^ ia)))
		ib = *(*int32)(unsafe.Add(a, uint32(bD)+8))
		ic = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bI)>>(uint(bF)%32))&r)+uint32(_consts[152])))
		id = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bK)>>(uint(bH)%32))&r)+uint32(_consts[153])))
		ie = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bE)>>(uint(bJ)%32))&r)+uint32(_consts[154])))
		ig = *(*int32)(unsafe.Add(a, uint32(bG&bL<<(uint(bM)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(bB)+8)) = ib ^ (ic ^ (id ^ (ie ^ ig)))
		ih = *(*int32)(unsafe.Add(a, uint32(bD)+12))
		ii = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bG)>>(uint(bF)%32))&r)+uint32(_consts[152])))
		ij = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bI)>>(uint(bH)%32))&r)+uint32(_consts[153])))
		ik = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bK)>>(uint(bJ)%32))&r)+uint32(_consts[154])))
		il = *(*int32)(unsafe.Add(a, uint32(bE&bL<<(uint(bM)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(bB)+12)) = ih ^ (ii ^ (ij ^ (ik ^ il)))
		n5 = *(*int64)(unsafe.Add(a, uint32(b)+776))
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = n5
		n6 = *(*int64)(unsafe.Add(a, uint32(b)+768))
		*(*int64)(unsafe.Add(a, uint32(e))) = n6
		n7 = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(b)+432)) = n7
		n8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+440)) = n8
		n9 = *(*int64)(unsafe.Add(a, uint32(g)))
		*(*int64)(unsafe.Add(a, uint32(b)+416)) = n9
		oa = *(*int64)(unsafe.Add(a, uint32(g)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+424)) = oa
		bN = b + 768
		bO = b + 432
		bP = b + 416
		im = *(*int32)(unsafe.Add(a, uint32(bP)))
		bQ = *(*int32)(unsafe.Add(a, uint32(bO)+12))
		bR = 22
		s = 1020
		in = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bQ)>>(uint(bR)%32))&s)+uint32(_consts[152])))
		bS = *(*int32)(unsafe.Add(a, uint32(bO)+8))
		bT = 14
		io = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bS)>>(uint(bT)%32))&s)+uint32(_consts[153])))
		bU = *(*int32)(unsafe.Add(a, uint32(bO)+4))
		bV = 6
		ip = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bU)>>(uint(bV)%32))&s)+uint32(_consts[154])))
		bW = *(*int32)(unsafe.Add(a, uint32(bO)))
		bX = 255
		bY = 2
		iq = *(*int32)(unsafe.Add(a, uint32(bW&bX<<(uint(bY)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(bN))) = im ^ (in ^ (io ^ (ip ^ iq)))
		ir = *(*int32)(unsafe.Add(a, uint32(bP)+4))
		is = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bW)>>(uint(bR)%32))&s)+uint32(_consts[152])))
		it = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bQ)>>(uint(bT)%32))&s)+uint32(_consts[153])))
		iu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bS)>>(uint(bV)%32))&s)+uint32(_consts[154])))
		iv = *(*int32)(unsafe.Add(a, uint32(bU&bX<<(uint(bY)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(bN)+4)) = ir ^ (is ^ (it ^ (iu ^ iv)))
		iw = *(*int32)(unsafe.Add(a, uint32(bP)+8))
		ix = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bU)>>(uint(bR)%32))&s)+uint32(_consts[152])))
		iy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bW)>>(uint(bT)%32))&s)+uint32(_consts[153])))
		iz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bQ)>>(uint(bV)%32))&s)+uint32(_consts[154])))
		iA = *(*int32)(unsafe.Add(a, uint32(bS&bX<<(uint(bY)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(bN)+8)) = iw ^ (ix ^ (iy ^ (iz ^ iA)))
		iB = *(*int32)(unsafe.Add(a, uint32(bP)+12))
		iC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bS)>>(uint(bR)%32))&s)+uint32(_consts[152])))
		iD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bU)>>(uint(bT)%32))&s)+uint32(_consts[153])))
		iE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bW)>>(uint(bV)%32))&s)+uint32(_consts[154])))
		iF = *(*int32)(unsafe.Add(a, uint32(bQ&bX<<(uint(bY)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(bN)+12)) = iB ^ (iC ^ (iD ^ (iE ^ iF)))
		ob = *(*int64)(unsafe.Add(a, uint32(b)+776))
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = ob
		oc = *(*int64)(unsafe.Add(a, uint32(b)+768))
		*(*int64)(unsafe.Add(a, uint32(g))) = oc
		od = *(*int64)(unsafe.Add(a, uint32(b)+784))
		*(*int64)(unsafe.Add(a, uint32(b)+400)) = od
		oe = *(*int64)(unsafe.Add(a, uint32(b)+792))
		*(*int64)(unsafe.Add(a, uint32(b)+408)) = oe
		of = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(b)+384)) = of
		og = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+392)) = og
		bZ = b + 768
		b0 = b + 400
		b1 = b + 384
		iG = *(*int32)(unsafe.Add(a, uint32(b1)))
		b2 = *(*int32)(unsafe.Add(a, uint32(b0)+12))
		b3 = 22
		t = 1020
		iH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(b2)>>(uint(b3)%32))&t)+uint32(_consts[152])))
		b4 = *(*int32)(unsafe.Add(a, uint32(b0)+8))
		b5 = 14
		iI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(b4)>>(uint(b5)%32))&t)+uint32(_consts[153])))
		b6 = *(*int32)(unsafe.Add(a, uint32(b0)+4))
		b7 = 6
		iJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(b6)>>(uint(b7)%32))&t)+uint32(_consts[154])))
		b8 = *(*int32)(unsafe.Add(a, uint32(b0)))
		b9 = 255
		ca = 2
		iK = *(*int32)(unsafe.Add(a, uint32(b8&b9<<(uint(ca)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(bZ))) = iG ^ (iH ^ (iI ^ (iJ ^ iK)))
		iL = *(*int32)(unsafe.Add(a, uint32(b1)+4))
		iM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(b8)>>(uint(b3)%32))&t)+uint32(_consts[152])))
		iN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(b2)>>(uint(b5)%32))&t)+uint32(_consts[153])))
		iO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(b4)>>(uint(b7)%32))&t)+uint32(_consts[154])))
		iP = *(*int32)(unsafe.Add(a, uint32(b6&b9<<(uint(ca)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = iL ^ (iM ^ (iN ^ (iO ^ iP)))
		iQ = *(*int32)(unsafe.Add(a, uint32(b1)+8))
		iR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(b6)>>(uint(b3)%32))&t)+uint32(_consts[152])))
		iS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(b8)>>(uint(b5)%32))&t)+uint32(_consts[153])))
		iT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(b2)>>(uint(b7)%32))&t)+uint32(_consts[154])))
		iU = *(*int32)(unsafe.Add(a, uint32(b4&b9<<(uint(ca)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(bZ)+8)) = iQ ^ (iR ^ (iS ^ (iT ^ iU)))
		iV = *(*int32)(unsafe.Add(a, uint32(b1)+12))
		iW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(b4)>>(uint(b3)%32))&t)+uint32(_consts[152])))
		iX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(b6)>>(uint(b5)%32))&t)+uint32(_consts[153])))
		iY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(b8)>>(uint(b7)%32))&t)+uint32(_consts[154])))
		iZ = *(*int32)(unsafe.Add(a, uint32(b2&b9<<(uint(ca)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(bZ)+12)) = iV ^ (iW ^ (iX ^ (iY ^ iZ)))
		i0 = *(*int32)(unsafe.Add(a, uint32(b)+780))
		*(*int32)(unsafe.Add(a, uint32(l2)+12)) = i0 ^ eF
		i1 = *(*int32)(unsafe.Add(a, uint32(b)+776))
		*(*int32)(unsafe.Add(a, uint32(l2)+8)) = i1 ^ eE
		i2 = *(*int32)(unsafe.Add(a, uint32(b)+772))
		*(*int32)(unsafe.Add(a, uint32(l2)+4)) = i2 ^ eD
		i3 = *(*int32)(unsafe.Add(a, uint32(b)+768))
		*(*int32)(unsafe.Add(a, uint32(l2))) = i3 ^ eC
		oh = *(*int64)(unsafe.Add(a, uint32(f)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+792)) = oh
		oi = *(*int64)(unsafe.Add(a, uint32(f)))
		*(*int64)(unsafe.Add(a, uint32(b)+784)) = oi
		oj = *(*int64)(unsafe.Add(a, uint32(c)))
		*(*int64)(unsafe.Add(a, uint32(b)+368)) = oj
		ok = *(*int64)(unsafe.Add(a, uint32(c)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+376)) = ok
		ol = *(*int64)(unsafe.Add(a, uint32(f)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+360)) = ol
		om = *(*int64)(unsafe.Add(a, uint32(f)))
		*(*int64)(unsafe.Add(a, uint32(b)+352)) = om
		cb = b + 768
		cc = b + 368
		cd = b + 352
		i4 = *(*int32)(unsafe.Add(a, uint32(cd)))
		ce = *(*int32)(unsafe.Add(a, uint32(cc)+12))
		cf = 22
		u = 1020
		i5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ce)>>(uint(cf)%32))&u)+uint32(_consts[152])))
		cg = *(*int32)(unsafe.Add(a, uint32(cc)+8))
		ch = 14
		i6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cg)>>(uint(ch)%32))&u)+uint32(_consts[153])))
		ci = *(*int32)(unsafe.Add(a, uint32(cc)+4))
		cj = 6
		i7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ci)>>(uint(cj)%32))&u)+uint32(_consts[154])))
		ck = *(*int32)(unsafe.Add(a, uint32(cc)))
		cl = 255
		cm = 2
		i8 = *(*int32)(unsafe.Add(a, uint32(ck&cl<<(uint(cm)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(cb))) = i4 ^ (i5 ^ (i6 ^ (i7 ^ i8)))
		i9 = *(*int32)(unsafe.Add(a, uint32(cd)+4))
		ja = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ck)>>(uint(cf)%32))&u)+uint32(_consts[152])))
		jb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ce)>>(uint(ch)%32))&u)+uint32(_consts[153])))
		jc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cg)>>(uint(cj)%32))&u)+uint32(_consts[154])))
		jd = *(*int32)(unsafe.Add(a, uint32(ci&cl<<(uint(cm)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(cb)+4)) = i9 ^ (ja ^ (jb ^ (jc ^ jd)))
		je = *(*int32)(unsafe.Add(a, uint32(cd)+8))
		jf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ci)>>(uint(cf)%32))&u)+uint32(_consts[152])))
		jg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ck)>>(uint(ch)%32))&u)+uint32(_consts[153])))
		jh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ce)>>(uint(cj)%32))&u)+uint32(_consts[154])))
		ji = *(*int32)(unsafe.Add(a, uint32(cg&cl<<(uint(cm)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(cb)+8)) = je ^ (jf ^ (jg ^ (jh ^ ji)))
		jj = *(*int32)(unsafe.Add(a, uint32(cd)+12))
		jk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cg)>>(uint(cf)%32))&u)+uint32(_consts[152])))
		jl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ci)>>(uint(ch)%32))&u)+uint32(_consts[153])))
		jm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ck)>>(uint(cj)%32))&u)+uint32(_consts[154])))
		jn = *(*int32)(unsafe.Add(a, uint32(ce&cl<<(uint(cm)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(cb)+12)) = jj ^ (jk ^ (jl ^ (jm ^ jn)))
		on = *(*int64)(unsafe.Add(a, uint32(b)+776))
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = on
		oo = *(*int64)(unsafe.Add(a, uint32(b)+768))
		*(*int64)(unsafe.Add(a, uint32(f))) = oo
		op = *(*int64)(unsafe.Add(a, uint32(d)))
		*(*int64)(unsafe.Add(a, uint32(b)+336)) = op
		oq = *(*int64)(unsafe.Add(a, uint32(d)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+344)) = oq
		or = *(*int64)(unsafe.Add(a, uint32(c)))
		*(*int64)(unsafe.Add(a, uint32(b)+320)) = or
		os = *(*int64)(unsafe.Add(a, uint32(c)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+328)) = os
		cn = b + 768
		co = b + 336
		cp = b + 320
		jo = *(*int32)(unsafe.Add(a, uint32(cp)))
		cq = *(*int32)(unsafe.Add(a, uint32(co)+12))
		cr = 22
		v = 1020
		jp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cq)>>(uint(cr)%32))&v)+uint32(_consts[152])))
		cs = *(*int32)(unsafe.Add(a, uint32(co)+8))
		ct = 14
		jq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cs)>>(uint(ct)%32))&v)+uint32(_consts[153])))
		cu = *(*int32)(unsafe.Add(a, uint32(co)+4))
		cv = 6
		jr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cu)>>(uint(cv)%32))&v)+uint32(_consts[154])))
		cw = *(*int32)(unsafe.Add(a, uint32(co)))
		cx = 255
		cy = 2
		js = *(*int32)(unsafe.Add(a, uint32(cw&cx<<(uint(cy)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(cn))) = jo ^ (jp ^ (jq ^ (jr ^ js)))
		jt = *(*int32)(unsafe.Add(a, uint32(cp)+4))
		ju = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cw)>>(uint(cr)%32))&v)+uint32(_consts[152])))
		jv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cq)>>(uint(ct)%32))&v)+uint32(_consts[153])))
		jw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cs)>>(uint(cv)%32))&v)+uint32(_consts[154])))
		jx = *(*int32)(unsafe.Add(a, uint32(cu&cx<<(uint(cy)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(cn)+4)) = jt ^ (ju ^ (jv ^ (jw ^ jx)))
		jy = *(*int32)(unsafe.Add(a, uint32(cp)+8))
		jz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cu)>>(uint(cr)%32))&v)+uint32(_consts[152])))
		jA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cw)>>(uint(ct)%32))&v)+uint32(_consts[153])))
		jB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cq)>>(uint(cv)%32))&v)+uint32(_consts[154])))
		jC = *(*int32)(unsafe.Add(a, uint32(cs&cx<<(uint(cy)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(cn)+8)) = jy ^ (jz ^ (jA ^ (jB ^ jC)))
		jD = *(*int32)(unsafe.Add(a, uint32(cp)+12))
		jE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cs)>>(uint(cr)%32))&v)+uint32(_consts[152])))
		jF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cu)>>(uint(ct)%32))&v)+uint32(_consts[153])))
		jG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cw)>>(uint(cv)%32))&v)+uint32(_consts[154])))
		jH = *(*int32)(unsafe.Add(a, uint32(cq&cx<<(uint(cy)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(cn)+12)) = jD ^ (jE ^ (jF ^ (jG ^ jH)))
		ot = *(*int64)(unsafe.Add(a, uint32(b)+776))
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = ot
		ou = *(*int64)(unsafe.Add(a, uint32(b)+768))
		*(*int64)(unsafe.Add(a, uint32(c))) = ou
		ov = *(*int64)(unsafe.Add(a, uint32(e)))
		*(*int64)(unsafe.Add(a, uint32(b)+304)) = ov
		ow = *(*int64)(unsafe.Add(a, uint32(e)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+312)) = ow
		ox = *(*int64)(unsafe.Add(a, uint32(d)))
		*(*int64)(unsafe.Add(a, uint32(b)+288)) = ox
		oy = *(*int64)(unsafe.Add(a, uint32(d)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+296)) = oy
		cz = b + 768
		cA = b + 304
		cB = b + 288
		jI = *(*int32)(unsafe.Add(a, uint32(cB)))
		cC = *(*int32)(unsafe.Add(a, uint32(cA)+12))
		cD = 22
		w = 1020
		jJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cC)>>(uint(cD)%32))&w)+uint32(_consts[152])))
		cE = *(*int32)(unsafe.Add(a, uint32(cA)+8))
		cF = 14
		jK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cE)>>(uint(cF)%32))&w)+uint32(_consts[153])))
		cG = *(*int32)(unsafe.Add(a, uint32(cA)+4))
		cH = 6
		jL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cG)>>(uint(cH)%32))&w)+uint32(_consts[154])))
		cI = *(*int32)(unsafe.Add(a, uint32(cA)))
		cJ = 255
		cK = 2
		jM = *(*int32)(unsafe.Add(a, uint32(cI&cJ<<(uint(cK)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(cz))) = jI ^ (jJ ^ (jK ^ (jL ^ jM)))
		jN = *(*int32)(unsafe.Add(a, uint32(cB)+4))
		jO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cI)>>(uint(cD)%32))&w)+uint32(_consts[152])))
		jP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cC)>>(uint(cF)%32))&w)+uint32(_consts[153])))
		jQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cE)>>(uint(cH)%32))&w)+uint32(_consts[154])))
		jR = *(*int32)(unsafe.Add(a, uint32(cG&cJ<<(uint(cK)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(cz)+4)) = jN ^ (jO ^ (jP ^ (jQ ^ jR)))
		jS = *(*int32)(unsafe.Add(a, uint32(cB)+8))
		jT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cG)>>(uint(cD)%32))&w)+uint32(_consts[152])))
		jU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cI)>>(uint(cF)%32))&w)+uint32(_consts[153])))
		jV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cC)>>(uint(cH)%32))&w)+uint32(_consts[154])))
		jW = *(*int32)(unsafe.Add(a, uint32(cE&cJ<<(uint(cK)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(cz)+8)) = jS ^ (jT ^ (jU ^ (jV ^ jW)))
		jX = *(*int32)(unsafe.Add(a, uint32(cB)+12))
		jY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cE)>>(uint(cD)%32))&w)+uint32(_consts[152])))
		jZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cG)>>(uint(cF)%32))&w)+uint32(_consts[153])))
		j0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cI)>>(uint(cH)%32))&w)+uint32(_consts[154])))
		j1 = *(*int32)(unsafe.Add(a, uint32(cC&cJ<<(uint(cK)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(cz)+12)) = jX ^ (jY ^ (jZ ^ (j0 ^ j1)))
		oz = *(*int64)(unsafe.Add(a, uint32(b)+776))
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = oz
		oA = *(*int64)(unsafe.Add(a, uint32(b)+768))
		*(*int64)(unsafe.Add(a, uint32(d))) = oA
		oB = *(*int64)(unsafe.Add(a, uint32(g)))
		*(*int64)(unsafe.Add(a, uint32(b)+272)) = oB
		oC = *(*int64)(unsafe.Add(a, uint32(g)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+280)) = oC
		oD = *(*int64)(unsafe.Add(a, uint32(e)))
		*(*int64)(unsafe.Add(a, uint32(b)+256)) = oD
		oE = *(*int64)(unsafe.Add(a, uint32(e)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+264)) = oE
		cL = b + 768
		cM = b + 272
		cN = b + 256
		j2 = *(*int32)(unsafe.Add(a, uint32(cN)))
		cO = *(*int32)(unsafe.Add(a, uint32(cM)+12))
		cP = 22
		x = 1020
		j3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cO)>>(uint(cP)%32))&x)+uint32(_consts[152])))
		cQ = *(*int32)(unsafe.Add(a, uint32(cM)+8))
		cR = 14
		j4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cQ)>>(uint(cR)%32))&x)+uint32(_consts[153])))
		cS = *(*int32)(unsafe.Add(a, uint32(cM)+4))
		cT = 6
		j5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cS)>>(uint(cT)%32))&x)+uint32(_consts[154])))
		cU = *(*int32)(unsafe.Add(a, uint32(cM)))
		cV = 255
		cW = 2
		j6 = *(*int32)(unsafe.Add(a, uint32(cU&cV<<(uint(cW)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(cL))) = j2 ^ (j3 ^ (j4 ^ (j5 ^ j6)))
		j7 = *(*int32)(unsafe.Add(a, uint32(cN)+4))
		j8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cU)>>(uint(cP)%32))&x)+uint32(_consts[152])))
		j9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cO)>>(uint(cR)%32))&x)+uint32(_consts[153])))
		ka = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cQ)>>(uint(cT)%32))&x)+uint32(_consts[154])))
		kb = *(*int32)(unsafe.Add(a, uint32(cS&cV<<(uint(cW)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(cL)+4)) = j7 ^ (j8 ^ (j9 ^ (ka ^ kb)))
		kc = *(*int32)(unsafe.Add(a, uint32(cN)+8))
		kd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cS)>>(uint(cP)%32))&x)+uint32(_consts[152])))
		ke = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cU)>>(uint(cR)%32))&x)+uint32(_consts[153])))
		kf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cO)>>(uint(cT)%32))&x)+uint32(_consts[154])))
		kg = *(*int32)(unsafe.Add(a, uint32(cQ&cV<<(uint(cW)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(cL)+8)) = kc ^ (kd ^ (ke ^ (kf ^ kg)))
		kh = *(*int32)(unsafe.Add(a, uint32(cN)+12))
		ki = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cQ)>>(uint(cP)%32))&x)+uint32(_consts[152])))
		kj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cS)>>(uint(cR)%32))&x)+uint32(_consts[153])))
		kk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cU)>>(uint(cT)%32))&x)+uint32(_consts[154])))
		kl = *(*int32)(unsafe.Add(a, uint32(cO&cV<<(uint(cW)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(cL)+12)) = kh ^ (ki ^ (kj ^ (kk ^ kl)))
		oF = *(*int64)(unsafe.Add(a, uint32(b)+776))
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = oF
		oG = *(*int64)(unsafe.Add(a, uint32(b)+768))
		*(*int64)(unsafe.Add(a, uint32(e))) = oG
		oH = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(b)+240)) = oH
		oI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+248)) = oI
		oJ = *(*int64)(unsafe.Add(a, uint32(g)))
		*(*int64)(unsafe.Add(a, uint32(b)+224)) = oJ
		oK = *(*int64)(unsafe.Add(a, uint32(g)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+232)) = oK
		cX = b + 768
		cY = b + 240
		cZ = b + 224
		km = *(*int32)(unsafe.Add(a, uint32(cZ)))
		c0 = *(*int32)(unsafe.Add(a, uint32(cY)+12))
		c1 = 22
		y = 1020
		kn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(c0)>>(uint(c1)%32))&y)+uint32(_consts[152])))
		c2 = *(*int32)(unsafe.Add(a, uint32(cY)+8))
		c3 = 14
		ko = *(*int32)(unsafe.Add(a, uint32(int32(uint32(c2)>>(uint(c3)%32))&y)+uint32(_consts[153])))
		c4 = *(*int32)(unsafe.Add(a, uint32(cY)+4))
		c5 = 6
		kp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(c4)>>(uint(c5)%32))&y)+uint32(_consts[154])))
		c6 = *(*int32)(unsafe.Add(a, uint32(cY)))
		c7 = 255
		c8 = 2
		kq = *(*int32)(unsafe.Add(a, uint32(c6&c7<<(uint(c8)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(cX))) = km ^ (kn ^ (ko ^ (kp ^ kq)))
		kr = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
		ks = *(*int32)(unsafe.Add(a, uint32(int32(uint32(c6)>>(uint(c1)%32))&y)+uint32(_consts[152])))
		kt = *(*int32)(unsafe.Add(a, uint32(int32(uint32(c0)>>(uint(c3)%32))&y)+uint32(_consts[153])))
		ku = *(*int32)(unsafe.Add(a, uint32(int32(uint32(c2)>>(uint(c5)%32))&y)+uint32(_consts[154])))
		kv = *(*int32)(unsafe.Add(a, uint32(c4&c7<<(uint(c8)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(cX)+4)) = kr ^ (ks ^ (kt ^ (ku ^ kv)))
		kw = *(*int32)(unsafe.Add(a, uint32(cZ)+8))
		kx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(c4)>>(uint(c1)%32))&y)+uint32(_consts[152])))
		ky = *(*int32)(unsafe.Add(a, uint32(int32(uint32(c6)>>(uint(c3)%32))&y)+uint32(_consts[153])))
		kz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(c0)>>(uint(c5)%32))&y)+uint32(_consts[154])))
		kA = *(*int32)(unsafe.Add(a, uint32(c2&c7<<(uint(c8)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(cX)+8)) = kw ^ (kx ^ (ky ^ (kz ^ kA)))
		kB = *(*int32)(unsafe.Add(a, uint32(cZ)+12))
		kC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(c2)>>(uint(c1)%32))&y)+uint32(_consts[152])))
		kD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(c4)>>(uint(c3)%32))&y)+uint32(_consts[153])))
		kE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(c6)>>(uint(c5)%32))&y)+uint32(_consts[154])))
		kF = *(*int32)(unsafe.Add(a, uint32(c0&c7<<(uint(c8)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(cX)+12)) = kB ^ (kC ^ (kD ^ (kE ^ kF)))
		oL = *(*int64)(unsafe.Add(a, uint32(b)+776))
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = oL
		oM = *(*int64)(unsafe.Add(a, uint32(b)+768))
		*(*int64)(unsafe.Add(a, uint32(g))) = oM
		oN = *(*int64)(unsafe.Add(a, uint32(b)+784))
		*(*int64)(unsafe.Add(a, uint32(b)+208)) = oN
		oO = *(*int64)(unsafe.Add(a, uint32(b)+792))
		*(*int64)(unsafe.Add(a, uint32(b)+216)) = oO
		oP = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(b)+192)) = oP
		oQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+200)) = oQ
		c9 = b + 768
		da = b + 208
		db = b + 192
		kG = *(*int32)(unsafe.Add(a, uint32(db)))
		dc = *(*int32)(unsafe.Add(a, uint32(da)+12))
		dd = 22
		z = 1020
		kH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dc)>>(uint(dd)%32))&z)+uint32(_consts[152])))
		de = *(*int32)(unsafe.Add(a, uint32(da)+8))
		df = 14
		kI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(de)>>(uint(df)%32))&z)+uint32(_consts[153])))
		dg = *(*int32)(unsafe.Add(a, uint32(da)+4))
		dh = 6
		kJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dg)>>(uint(dh)%32))&z)+uint32(_consts[154])))
		di = *(*int32)(unsafe.Add(a, uint32(da)))
		dj = 255
		dk = 2
		kK = *(*int32)(unsafe.Add(a, uint32(di&dj<<(uint(dk)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(c9))) = kG ^ (kH ^ (kI ^ (kJ ^ kK)))
		kL = *(*int32)(unsafe.Add(a, uint32(db)+4))
		kM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(di)>>(uint(dd)%32))&z)+uint32(_consts[152])))
		kN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dc)>>(uint(df)%32))&z)+uint32(_consts[153])))
		kO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(de)>>(uint(dh)%32))&z)+uint32(_consts[154])))
		kP = *(*int32)(unsafe.Add(a, uint32(dg&dj<<(uint(dk)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(c9)+4)) = kL ^ (kM ^ (kN ^ (kO ^ kP)))
		kQ = *(*int32)(unsafe.Add(a, uint32(db)+8))
		kR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dg)>>(uint(dd)%32))&z)+uint32(_consts[152])))
		kS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(di)>>(uint(df)%32))&z)+uint32(_consts[153])))
		kT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dc)>>(uint(dh)%32))&z)+uint32(_consts[154])))
		kU = *(*int32)(unsafe.Add(a, uint32(de&dj<<(uint(dk)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(c9)+8)) = kQ ^ (kR ^ (kS ^ (kT ^ kU)))
		kV = *(*int32)(unsafe.Add(a, uint32(db)+12))
		kW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(de)>>(uint(dd)%32))&z)+uint32(_consts[152])))
		kX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dg)>>(uint(df)%32))&z)+uint32(_consts[153])))
		kY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(di)>>(uint(dh)%32))&z)+uint32(_consts[154])))
		kZ = *(*int32)(unsafe.Add(a, uint32(dc&dj<<(uint(dk)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(c9)+12)) = kV ^ (kW ^ (kX ^ (kY ^ kZ)))
		k0 = *(*int32)(unsafe.Add(a, uint32(b)+780))
		*(*int32)(unsafe.Add(a, uint32(l2)+12)) = k0 ^ eO
		k1 = *(*int32)(unsafe.Add(a, uint32(b)+776))
		*(*int32)(unsafe.Add(a, uint32(l2)+8)) = k1 ^ eP
		k2 = *(*int32)(unsafe.Add(a, uint32(b)+772))
		*(*int32)(unsafe.Add(a, uint32(l2)+4)) = k2 ^ eQ
		k3 = *(*int32)(unsafe.Add(a, uint32(b)+768))
		*(*int32)(unsafe.Add(a, uint32(l2))) = k3 ^ eJ
		oR = *(*int64)(unsafe.Add(a, uint32(f)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+792)) = oR
		oS = *(*int64)(unsafe.Add(a, uint32(f)))
		*(*int64)(unsafe.Add(a, uint32(b)+784)) = oS
		oT = *(*int64)(unsafe.Add(a, uint32(c)))
		*(*int64)(unsafe.Add(a, uint32(b)+176)) = oT
		oU = *(*int64)(unsafe.Add(a, uint32(c)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+184)) = oU
		oV = *(*int64)(unsafe.Add(a, uint32(f)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+168)) = oV
		oW = *(*int64)(unsafe.Add(a, uint32(f)))
		*(*int64)(unsafe.Add(a, uint32(b)+160)) = oW
		dl = b + 768
		dm = b + 176
		dn = b + 160
		k4 = *(*int32)(unsafe.Add(a, uint32(dn)))
		do = *(*int32)(unsafe.Add(a, uint32(dm)+12))
		dp = 22
		A = 1020
		k5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(do)>>(uint(dp)%32))&A)+uint32(_consts[152])))
		dq = *(*int32)(unsafe.Add(a, uint32(dm)+8))
		dr = 14
		k6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dq)>>(uint(dr)%32))&A)+uint32(_consts[153])))
		ds = *(*int32)(unsafe.Add(a, uint32(dm)+4))
		dt = 6
		k7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ds)>>(uint(dt)%32))&A)+uint32(_consts[154])))
		du = *(*int32)(unsafe.Add(a, uint32(dm)))
		dv = 255
		dw = 2
		k8 = *(*int32)(unsafe.Add(a, uint32(du&dv<<(uint(dw)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(dl))) = k4 ^ (k5 ^ (k6 ^ (k7 ^ k8)))
		k9 = *(*int32)(unsafe.Add(a, uint32(dn)+4))
		la = *(*int32)(unsafe.Add(a, uint32(int32(uint32(du)>>(uint(dp)%32))&A)+uint32(_consts[152])))
		lb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(do)>>(uint(dr)%32))&A)+uint32(_consts[153])))
		lc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dq)>>(uint(dt)%32))&A)+uint32(_consts[154])))
		ld = *(*int32)(unsafe.Add(a, uint32(ds&dv<<(uint(dw)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(dl)+4)) = k9 ^ (la ^ (lb ^ (lc ^ ld)))
		le = *(*int32)(unsafe.Add(a, uint32(dn)+8))
		lf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ds)>>(uint(dp)%32))&A)+uint32(_consts[152])))
		lg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(du)>>(uint(dr)%32))&A)+uint32(_consts[153])))
		lh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(do)>>(uint(dt)%32))&A)+uint32(_consts[154])))
		li = *(*int32)(unsafe.Add(a, uint32(dq&dv<<(uint(dw)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(dl)+8)) = le ^ (lf ^ (lg ^ (lh ^ li)))
		lj = *(*int32)(unsafe.Add(a, uint32(dn)+12))
		lk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dq)>>(uint(dp)%32))&A)+uint32(_consts[152])))
		ll = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ds)>>(uint(dr)%32))&A)+uint32(_consts[153])))
		lm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(du)>>(uint(dt)%32))&A)+uint32(_consts[154])))
		ln = *(*int32)(unsafe.Add(a, uint32(do&dv<<(uint(dw)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(dl)+12)) = lj ^ (lk ^ (ll ^ (lm ^ ln)))
		oX = *(*int64)(unsafe.Add(a, uint32(b)+776))
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = oX
		oY = *(*int64)(unsafe.Add(a, uint32(b)+768))
		*(*int64)(unsafe.Add(a, uint32(f))) = oY
		oZ = *(*int64)(unsafe.Add(a, uint32(d)))
		*(*int64)(unsafe.Add(a, uint32(b)+144)) = oZ
		o0 = *(*int64)(unsafe.Add(a, uint32(d)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = o0
		o1 = *(*int64)(unsafe.Add(a, uint32(c)))
		*(*int64)(unsafe.Add(a, uint32(b)+128)) = o1
		o2 = *(*int64)(unsafe.Add(a, uint32(c)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+136)) = o2
		dx = b + 768
		dy = b + 144
		dz = b + 128
		lo = *(*int32)(unsafe.Add(a, uint32(dz)))
		dA = *(*int32)(unsafe.Add(a, uint32(dy)+12))
		dB = 22
		B = 1020
		lp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dA)>>(uint(dB)%32))&B)+uint32(_consts[152])))
		dC = *(*int32)(unsafe.Add(a, uint32(dy)+8))
		dD = 14
		lq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dC)>>(uint(dD)%32))&B)+uint32(_consts[153])))
		dE = *(*int32)(unsafe.Add(a, uint32(dy)+4))
		dF = 6
		lr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dE)>>(uint(dF)%32))&B)+uint32(_consts[154])))
		dG = *(*int32)(unsafe.Add(a, uint32(dy)))
		dH = 255
		dI = 2
		ls = *(*int32)(unsafe.Add(a, uint32(dG&dH<<(uint(dI)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(dx))) = lo ^ (lp ^ (lq ^ (lr ^ ls)))
		lt = *(*int32)(unsafe.Add(a, uint32(dz)+4))
		lu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dG)>>(uint(dB)%32))&B)+uint32(_consts[152])))
		lv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dA)>>(uint(dD)%32))&B)+uint32(_consts[153])))
		lw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dC)>>(uint(dF)%32))&B)+uint32(_consts[154])))
		lx = *(*int32)(unsafe.Add(a, uint32(dE&dH<<(uint(dI)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(dx)+4)) = lt ^ (lu ^ (lv ^ (lw ^ lx)))
		ly = *(*int32)(unsafe.Add(a, uint32(dz)+8))
		lz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dE)>>(uint(dB)%32))&B)+uint32(_consts[152])))
		lA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dG)>>(uint(dD)%32))&B)+uint32(_consts[153])))
		lB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dA)>>(uint(dF)%32))&B)+uint32(_consts[154])))
		lC = *(*int32)(unsafe.Add(a, uint32(dC&dH<<(uint(dI)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(dx)+8)) = ly ^ (lz ^ (lA ^ (lB ^ lC)))
		lD = *(*int32)(unsafe.Add(a, uint32(dz)+12))
		lE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dC)>>(uint(dB)%32))&B)+uint32(_consts[152])))
		lF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dE)>>(uint(dD)%32))&B)+uint32(_consts[153])))
		lG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dG)>>(uint(dF)%32))&B)+uint32(_consts[154])))
		lH = *(*int32)(unsafe.Add(a, uint32(dA&dH<<(uint(dI)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(dx)+12)) = lD ^ (lE ^ (lF ^ (lG ^ lH)))
		o3 = *(*int64)(unsafe.Add(a, uint32(b)+776))
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = o3
		o4 = *(*int64)(unsafe.Add(a, uint32(b)+768))
		*(*int64)(unsafe.Add(a, uint32(c))) = o4
		o5 = *(*int64)(unsafe.Add(a, uint32(e)))
		*(*int64)(unsafe.Add(a, uint32(b)+112)) = o5
		o6 = *(*int64)(unsafe.Add(a, uint32(e)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+120)) = o6
		o7 = *(*int64)(unsafe.Add(a, uint32(d)))
		*(*int64)(unsafe.Add(a, uint32(b)+96)) = o7
		o8 = *(*int64)(unsafe.Add(a, uint32(d)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+104)) = o8
		dJ = b + 768
		dK = b + 112
		dL = b + 96
		lI = *(*int32)(unsafe.Add(a, uint32(dL)))
		dM = *(*int32)(unsafe.Add(a, uint32(dK)+12))
		dN = 22
		C = 1020
		lJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dM)>>(uint(dN)%32))&C)+uint32(_consts[152])))
		dO = *(*int32)(unsafe.Add(a, uint32(dK)+8))
		dP = 14
		lK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dO)>>(uint(dP)%32))&C)+uint32(_consts[153])))
		dQ = *(*int32)(unsafe.Add(a, uint32(dK)+4))
		dR = 6
		lL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dQ)>>(uint(dR)%32))&C)+uint32(_consts[154])))
		dS = *(*int32)(unsafe.Add(a, uint32(dK)))
		dT = 255
		dU = 2
		lM = *(*int32)(unsafe.Add(a, uint32(dS&dT<<(uint(dU)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(dJ))) = lI ^ (lJ ^ (lK ^ (lL ^ lM)))
		lN = *(*int32)(unsafe.Add(a, uint32(dL)+4))
		lO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dS)>>(uint(dN)%32))&C)+uint32(_consts[152])))
		lP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dM)>>(uint(dP)%32))&C)+uint32(_consts[153])))
		lQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dO)>>(uint(dR)%32))&C)+uint32(_consts[154])))
		lR = *(*int32)(unsafe.Add(a, uint32(dQ&dT<<(uint(dU)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(dJ)+4)) = lN ^ (lO ^ (lP ^ (lQ ^ lR)))
		lS = *(*int32)(unsafe.Add(a, uint32(dL)+8))
		lT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dQ)>>(uint(dN)%32))&C)+uint32(_consts[152])))
		lU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dS)>>(uint(dP)%32))&C)+uint32(_consts[153])))
		lV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dM)>>(uint(dR)%32))&C)+uint32(_consts[154])))
		lW = *(*int32)(unsafe.Add(a, uint32(dO&dT<<(uint(dU)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(dJ)+8)) = lS ^ (lT ^ (lU ^ (lV ^ lW)))
		lX = *(*int32)(unsafe.Add(a, uint32(dL)+12))
		lY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dO)>>(uint(dN)%32))&C)+uint32(_consts[152])))
		lZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dQ)>>(uint(dP)%32))&C)+uint32(_consts[153])))
		l3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dS)>>(uint(dR)%32))&C)+uint32(_consts[154])))
		l4 = *(*int32)(unsafe.Add(a, uint32(dM&dT<<(uint(dU)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(dJ)+12)) = lX ^ (lY ^ (lZ ^ (l3 ^ l4)))
		o9 = *(*int64)(unsafe.Add(a, uint32(b)+776))
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = o9
		pa = *(*int64)(unsafe.Add(a, uint32(b)+768))
		*(*int64)(unsafe.Add(a, uint32(d))) = pa
		pb = *(*int64)(unsafe.Add(a, uint32(g)))
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = pb
		pc = *(*int64)(unsafe.Add(a, uint32(g)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = pc
		pd = *(*int64)(unsafe.Add(a, uint32(e)))
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = pd
		pe = *(*int64)(unsafe.Add(a, uint32(e)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+72)) = pe
		dV = b + 768
		dW = b + 80
		dX = b - -64
		l5 = *(*int32)(unsafe.Add(a, uint32(dX)))
		dY = *(*int32)(unsafe.Add(a, uint32(dW)+12))
		dZ = 22
		D = 1020
		l6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dY)>>(uint(dZ)%32))&D)+uint32(_consts[152])))
		d0 = *(*int32)(unsafe.Add(a, uint32(dW)+8))
		d1 = 14
		l7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d0)>>(uint(d1)%32))&D)+uint32(_consts[153])))
		d2 = *(*int32)(unsafe.Add(a, uint32(dW)+4))
		d3 = 6
		l8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d2)>>(uint(d3)%32))&D)+uint32(_consts[154])))
		d4 = *(*int32)(unsafe.Add(a, uint32(dW)))
		d5 = 255
		d6 = 2
		l9 = *(*int32)(unsafe.Add(a, uint32(d4&d5<<(uint(d6)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(dV))) = l5 ^ (l6 ^ (l7 ^ (l8 ^ l9)))
		ma = *(*int32)(unsafe.Add(a, uint32(dX)+4))
		mb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d4)>>(uint(dZ)%32))&D)+uint32(_consts[152])))
		mc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dY)>>(uint(d1)%32))&D)+uint32(_consts[153])))
		md = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d0)>>(uint(d3)%32))&D)+uint32(_consts[154])))
		me = *(*int32)(unsafe.Add(a, uint32(d2&d5<<(uint(d6)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(dV)+4)) = ma ^ (mb ^ (mc ^ (md ^ me)))
		mf = *(*int32)(unsafe.Add(a, uint32(dX)+8))
		mg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d2)>>(uint(dZ)%32))&D)+uint32(_consts[152])))
		mh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d4)>>(uint(d1)%32))&D)+uint32(_consts[153])))
		mi = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dY)>>(uint(d3)%32))&D)+uint32(_consts[154])))
		mj = *(*int32)(unsafe.Add(a, uint32(d0&d5<<(uint(d6)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(dV)+8)) = mf ^ (mg ^ (mh ^ (mi ^ mj)))
		mk = *(*int32)(unsafe.Add(a, uint32(dX)+12))
		ml = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d0)>>(uint(dZ)%32))&D)+uint32(_consts[152])))
		mm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d2)>>(uint(d1)%32))&D)+uint32(_consts[153])))
		mn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d4)>>(uint(d3)%32))&D)+uint32(_consts[154])))
		mo = *(*int32)(unsafe.Add(a, uint32(dY&d5<<(uint(d6)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(dV)+12)) = mk ^ (ml ^ (mm ^ (mn ^ mo)))
		pf = *(*int64)(unsafe.Add(a, uint32(b)+776))
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = pf
		pg = *(*int64)(unsafe.Add(a, uint32(b)+768))
		*(*int64)(unsafe.Add(a, uint32(e))) = pg
		ph = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = ph
		pi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = pi
		pj = *(*int64)(unsafe.Add(a, uint32(g)))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = pj
		pk = *(*int64)(unsafe.Add(a, uint32(g)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = pk
		d7 = b + 768
		d8 = b + 48
		d9 = b + 32
		mp = *(*int32)(unsafe.Add(a, uint32(d9)))
		ea = *(*int32)(unsafe.Add(a, uint32(d8)+12))
		eb = 22
		E = 1020
		mq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ea)>>(uint(eb)%32))&E)+uint32(_consts[152])))
		ec = *(*int32)(unsafe.Add(a, uint32(d8)+8))
		ed = 14
		mr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ec)>>(uint(ed)%32))&E)+uint32(_consts[153])))
		ee = *(*int32)(unsafe.Add(a, uint32(d8)+4))
		ef = 6
		ms = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ee)>>(uint(ef)%32))&E)+uint32(_consts[154])))
		eg = *(*int32)(unsafe.Add(a, uint32(d8)))
		eh = 255
		ei = 2
		mt = *(*int32)(unsafe.Add(a, uint32(eg&eh<<(uint(ei)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(d7))) = mp ^ (mq ^ (mr ^ (ms ^ mt)))
		mu = *(*int32)(unsafe.Add(a, uint32(d9)+4))
		mv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eg)>>(uint(eb)%32))&E)+uint32(_consts[152])))
		mw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ea)>>(uint(ed)%32))&E)+uint32(_consts[153])))
		mx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ec)>>(uint(ef)%32))&E)+uint32(_consts[154])))
		my = *(*int32)(unsafe.Add(a, uint32(ee&eh<<(uint(ei)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(d7)+4)) = mu ^ (mv ^ (mw ^ (mx ^ my)))
		mz = *(*int32)(unsafe.Add(a, uint32(d9)+8))
		mA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ee)>>(uint(eb)%32))&E)+uint32(_consts[152])))
		mB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eg)>>(uint(ed)%32))&E)+uint32(_consts[153])))
		mC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ea)>>(uint(ef)%32))&E)+uint32(_consts[154])))
		mD = *(*int32)(unsafe.Add(a, uint32(ec&eh<<(uint(ei)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(d7)+8)) = mz ^ (mA ^ (mB ^ (mC ^ mD)))
		mE = *(*int32)(unsafe.Add(a, uint32(d9)+12))
		mF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ec)>>(uint(eb)%32))&E)+uint32(_consts[152])))
		mG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ee)>>(uint(ed)%32))&E)+uint32(_consts[153])))
		mH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eg)>>(uint(ef)%32))&E)+uint32(_consts[154])))
		mI = *(*int32)(unsafe.Add(a, uint32(ea&eh<<(uint(ei)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(d7)+12)) = mE ^ (mF ^ (mG ^ (mH ^ mI)))
		pl = *(*int64)(unsafe.Add(a, uint32(b)+776))
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = pl
		pm = *(*int64)(unsafe.Add(a, uint32(b)+768))
		*(*int64)(unsafe.Add(a, uint32(g))) = pm
		pn = *(*int64)(unsafe.Add(a, uint32(b)+784))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = pn
		po = *(*int64)(unsafe.Add(a, uint32(b)+792))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = po
		pp = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(b))) = pp
		pq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = pq
		ej = b + 768
		ek = b + 16
		mJ = *(*int32)(unsafe.Add(a, uint32(b)))
		el = *(*int32)(unsafe.Add(a, uint32(ek)+12))
		em = 22
		F = 1020
		mK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(el)>>(uint(em)%32))&F)+uint32(_consts[152])))
		en = *(*int32)(unsafe.Add(a, uint32(ek)+8))
		eo = 14
		mL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(en)>>(uint(eo)%32))&F)+uint32(_consts[153])))
		ep = *(*int32)(unsafe.Add(a, uint32(ek)+4))
		eq = 6
		mM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ep)>>(uint(eq)%32))&F)+uint32(_consts[154])))
		er = *(*int32)(unsafe.Add(a, uint32(ek)))
		es = 255
		et = 2
		mN = *(*int32)(unsafe.Add(a, uint32(er&es<<(uint(et)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(ej))) = mJ ^ (mK ^ (mL ^ (mM ^ mN)))
		mO = *(*int32)(unsafe.Add(a, uint32(b)+4))
		mP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(er)>>(uint(em)%32))&F)+uint32(_consts[152])))
		mQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(el)>>(uint(eo)%32))&F)+uint32(_consts[153])))
		mR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(en)>>(uint(eq)%32))&F)+uint32(_consts[154])))
		mS = *(*int32)(unsafe.Add(a, uint32(ep&es<<(uint(et)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(ej)+4)) = mO ^ (mP ^ (mQ ^ (mR ^ mS)))
		mT = *(*int32)(unsafe.Add(a, uint32(b)+8))
		mU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ep)>>(uint(em)%32))&F)+uint32(_consts[152])))
		mV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(er)>>(uint(eo)%32))&F)+uint32(_consts[153])))
		mW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(el)>>(uint(eq)%32))&F)+uint32(_consts[154])))
		mX = *(*int32)(unsafe.Add(a, uint32(en&es<<(uint(et)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(ej)+8)) = mT ^ (mU ^ (mV ^ (mW ^ mX)))
		mY = *(*int32)(unsafe.Add(a, uint32(b)+12))
		mZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(en)>>(uint(em)%32))&F)+uint32(_consts[152])))
		m0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ep)>>(uint(eo)%32))&F)+uint32(_consts[153])))
		m1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(er)>>(uint(eq)%32))&F)+uint32(_consts[154])))
		m2 = *(*int32)(unsafe.Add(a, uint32(el&es<<(uint(et)%32))+uint32(_consts[155])))
		*(*int32)(unsafe.Add(a, uint32(ej)+12)) = mY ^ (mZ ^ (m0 ^ (m1 ^ m2)))
		m3 = *(*int32)(unsafe.Add(a, uint32(b)+780))
		*(*int32)(unsafe.Add(a, uint32(l2)+12)) = m3 ^ eK
		m4 = *(*int32)(unsafe.Add(a, uint32(b)+776))
		*(*int32)(unsafe.Add(a, uint32(l2)+8)) = m4 ^ eL
		m5 = *(*int32)(unsafe.Add(a, uint32(b)+772))
		*(*int32)(unsafe.Add(a, uint32(l2)+4)) = m5 ^ eM
		m6 = *(*int32)(unsafe.Add(a, uint32(b)+768))
		*(*int32)(unsafe.Add(a, uint32(l2))) = m6 ^ eN
		eS = eR - 1
		if eS != 0 {
			eR = eS
			continue
		}
		break
		break
	}
	m.G0 = b + 800
	return
}
