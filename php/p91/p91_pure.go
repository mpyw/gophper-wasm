//go:build !arm64 && !amd64

package p91

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p90"
	"unsafe"
)

func Fn817(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var g, bN, c, ak, al, bO, am, bP, an, Z, o, aa, p, ab, bQ, bR int32
	var ac, ao, ap, aq, F, G, bS, bT, bU, ar, ad, q, ae, r, af, bV int32
	var bW, ag, as, at, au, H, I, bX, bY, bZ, av, aw, h, b0, b1, b2 int32
	var i, b3, b4, b5, b6, ax, b7, ay, az, b8, b9, aA, ca, cb, cc, s int32
	var cd, J, ce, cf, aB, aC, cg, aD, aE, ch, ci, cj, aF, f, ck, K int32
	var d, cl, cm, cn, co, L, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy int32
	var cz, j, cA, cB, b, cC, ah, t, cD, cE, aG, cF, cG, cH, cI, cJ int32
	var cK, cL, cM, cN, aH, cO, w, aI, cP, aJ, e, aK, aL, aM, N, aN int32
	var aO, aP, aQ, aR, aS, k, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6, a7, a8, a9, ba, cQ, bb, bc, bd, be, O, bf, bg int32
	var bh, bi, bj, bk, l, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv int32
	var bw, bx, by, bz, bA, bB, cR, ai, bC, cS, P, cT, cU, cV, cW, u int32
	var x, Q, R, S, T, y, U, V, aj, cX, z, A, B, C, n, D int32
	var v, E, W, cY, cZ, c0, c1, bD, bE, bF, bG, bH, bI, bJ, c2, c3 int32
	var bK, bL, bM, c4, c5, c6, X, Y int32
	var c7 int64
	_, _ = c0, c4
	g = 0
	bN = m.G0
	c = bN - 16
	m.G0 = c
	ak = 43
	al = Fn28014(m, l2, ak)
	a = m.M
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if bO == ak {
		goto n
	}
	am = g
o:
	if am != 0 {
		goto p
	}
	an = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	if an != 0 {
		goto q
	}
	aq = l1
r:
	F = aq
	G = 0
f:
	bS = Fn27873(m, G)
	a = m.M
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	bU = Fn27873(m, bT)
	a = m.M
	if bS-bU != 0 {
		goto s
	}
	aw = 16
t:
	h = Fn9269(m, aw+l1, l2, l3|48, l4, l5)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if h == 0 {
		X = c
		Y = g
		goto g
	}
	b1 = Fn9143(m, h, 1, c+12, 8)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if b1 == 0 {
		goto u
	}
	bK = h
	bL = c
	bM = g
v:
	c4 = Fn9235(m, bK, 3)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	X = bL
	Y = bM
g:
	m.G0 = X + 16
	return Y
n:
	am = al
	goto o
p:
	Fn9222(m, l0, l5, 8, 36, 9289678, 0)
	a = m.M
	bP = m.ExcPending
	if bP == 0 {
		X = c
		Y = g
		goto g
	}
a:
	return 0
q:
	Z = 9215641
	o = l1
	aa = 15
	p = an
w:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ab == 0 {
		F = o
		G = p
		goto f
	}
	if aa == 0 {
		F = o
		G = p
		goto f
	}
	if p != ab {
		goto x
	}
y:
	ac = 1
	ao = o + ac
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if ap != 0 {
		Z = Z + ac
		o = ao
		aa = aa - ac
		p = ap
		goto w
	}
	aq = ao
	goto r
x:
	bQ = Fn27873(m, p)
	a = m.M
	bR = Fn27873(m, ab)
	a = m.M
	if bQ != bR {
		F = o
		G = p
		goto f
	}
	goto y
s:
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	if ar != 0 {
		goto z
	}
	au = l1
A:
	H = au
	I = 0
h:
	bX = Fn27873(m, I)
	a = m.M
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	bZ = Fn27873(m, bY)
	a = m.M
	if bX-bZ != 0 {
		goto B
	}
	av = 5
C:
	aw = av
	goto t
z:
	ad = 9159481
	q = l1
	ae = 4
	r = ar
D:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if af == 0 {
		H = q
		I = r
		goto h
	}
	if ae == 0 {
		H = q
		I = r
		goto h
	}
	if r != af {
		goto E
	}
F:
	ag = 1
	as = q + ag
	at = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if at != 0 {
		ad = ad + ag
		q = as
		ae = ae - ag
		r = at
		goto D
	}
	au = as
	goto A
E:
	bV = Fn27873(m, r)
	a = m.M
	bW = Fn27873(m, af)
	a = m.M
	if bV != bW {
		H = q
		I = r
		goto h
	}
	goto F
B:
	av = 0
	goto C
G:
	c6 = *(*int32)(unsafe.Add(a, uint32(W)+84))
	*(*int32)(unsafe.Add(a, uint32(W)+84)) = c6 | 2
	X = v
	Y = W
	goto g
u:
	i = Fn9462(m)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = h
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b5 = Fn12043(m, b4)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	ax = Fn13374(m, b5, l2)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	if ax != 0 {
		goto H
	}
	bD = l0
	bE = h
	bF = l3
	bG = i
	bH = l5
	bI = c
	bJ = g
I:
	Fn9443(m, bG)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	Fn9222(m, bD, bH, bF, 21, 8926292, 0)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	bK = bE
	bL = bI
	bM = bJ
	goto v
H:
	if l5 == 0 {
		z = l0
		A = h
		B = l2
		C = l3
		n = i
		D = l5
		v = c
		E = g
		goto e
	}
	ay = 8993153
	az = 8714586
	b8 = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	b9 = Fn28022(m, ay)
	a = m.M
	aA = Fn11258(m, b8, ay, b9)
	a = m.M
	if aA == 0 {
		goto J
	}
	ca = *(*int32)(unsafe.Add(a, uint32(aA)))
	cb = Fn28022(m, az)
	a = m.M
	cc = Fn11258(m, ca, az, cb)
	a = m.M
	s = cc
K:
	if s == 0 {
		z = l0
		A = h
		B = l2
		C = l3
		n = i
		D = l5
		v = c
		E = g
		goto e
	}
	cd = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(cd)
	J = Fn11639(m, s, c+11)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	if cf == 1 {
		goto L
	}
	K = -2
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	if d == 0 {
		u = K
		goto d
	}
	cl = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if cl != 31153 {
		u = K
		goto d
	}
	cm = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if cm != 0 {
		goto M
	}
N:
	co = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if co != 0 {
		u = K
		goto d
	}
	L = 0
	Fn13375(m, d, L, L)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if cq == J {
		goto O
	}
P:
	c7 = *(*int64)(unsafe.Add(a, uint32(d)+96))
	if c7 == 0 {
		goto i
	}
	cs = Fn13383(m, d)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if cs != -1 {
		goto i
	}
	cu = *(*int32)(unsafe.Add(a, uint32(d)+104))
	x = l0
	Q = h
	R = l2
	S = l3
	T = i
	y = l5
	U = c
	V = g
	aj = cu
j:
	if aj == 0 {
		z = x
		A = Q
		B = R
		C = S
		n = T
		D = y
		v = U
		E = V
		goto e
	}
	Fn9222(m, x, y, 8, 2, 8714559, 0)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	z = x
	A = Q
	B = R
	C = S
	n = T
	D = y
	v = U
	E = V
e:
	W = Fn9233(m, 9898448, n, 0, B)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	if W != 0 {
		goto G
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(n)))
	c0 = Fn13373(m, cZ)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	bD = z
	bE = A
	bF = C
	bG = n
	bH = D
	bI = v
	bJ = E
	goto I
J:
	s = 0
	goto K
L:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if aB == 10 {
		goto Q
	}
	aD = s
	aE = aB
R:
	switch aE&255 - 2 {
	case 0, 1, 16:
		goto S
	case 2:
		goto T
	case 3:
		goto U
	case 4:
		goto V
	case 5:
		goto W
	case 6:
		goto X
	case 7:
		goto Y
	case 8, 9, 13, 15:
		goto Z
	case 10:
		goto aa
	case 11:
		goto ab
	case 12:
		goto ac
	case 14:
		goto ad
	case 17:
		goto ae
	default:
		aF = 8710982
	}
af:
	f = aF
b:
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	Fn9222(m, l0, l5, 8, 64, 8679103, c)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	z = l0
	A = h
	B = l2
	C = l3
	n = i
	D = l5
	v = c
	E = g
	goto e
S:
	aF = 8705109
	goto af
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	f = 8493992
	goto b
ad:
	f = 8896023
	goto b
ac:
	f = 8891287
	goto b
W:
	f = 8414685
	goto b
ab:
	f = 8839066
	goto b
aa:
	f = 8839331
	goto b
Y:
	f = 8869551
	goto b
V:
	f = 8758555
	goto b
U:
	f = 8494133
	goto b
T:
	f = 8459864
	goto b
X:
	ch = *(*int32)(unsafe.Add(a, uint32(aD)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+16))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	f = cj + 16
	goto b
Q:
	aC = *(*int32)(unsafe.Add(a, uint32(s)))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+16)))
	aD = aC + 8
	aE = cg
	goto R
d:
	x = l0
	Q = h
	R = l2
	S = l3
	T = i
	y = l5
	U = c
	V = g
	aj = u
	goto j
M:
	cn = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if cn == 0 {
		u = K
		goto d
	}
	goto N
O:
	cr = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if cr == 0 {
		u = L
		goto d
	}
	goto P
i:
	cv = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if cv != 0 {
		goto ag
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = J
	u = L
	goto d
ag:
	cw = *(*int32)(unsafe.Add(a, uint32(d)+116))
	if cw == 0 {
		goto ai
	}
	cx = Fn13384(m, d, 5)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	if cx == -1 {
		cz = *(*int32)(unsafe.Add(a, uint32(d)+104))
		x = l0
		Q = h
		R = l2
		S = l3
		T = i
		y = l5
		U = c
		V = g
		aj = cz
		goto j
	}
ai:
	j = d + 112
	if j == 0 {
		goto c
	}
	cA = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if cA == 0 {
		goto c
	}
	cB = *(*int32)(unsafe.Add(a, uint32(j)+36))
	if cB == 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if b == 0 {
		goto c
	}
	cC = *(*int32)(unsafe.Add(a, uint32(b)))
	if cC != j {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch ah - 57 {
	case 0, 12, 16, 34, 46, 56:
		goto k
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 47, 48, 49, 50, 51, 52, 53, 54, 55:
		goto c
	default:
	}
	if ah == 666 {
		goto k
	}
	if ah != 42 {
		goto c
	}
k:
	if J == -1 {
		goto aj
	}
	t = J
ak:
	if 9 < uint32(t) {
		goto c
	}
	cD = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if cD == 0 {
		goto al
	}
am:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if cH == -2 {
		goto l
	}
	cI = Fn13348(m, j, 5)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if cI == -2 {
		goto c
	}
	cK = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if cK != 0 {
		goto c
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cM = *(*int32)(unsafe.Add(a, uint32(b)+92))
	cN = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cL-cM != 0-cN {
		goto c
	}
l:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if t != aH {
		goto an
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
c:
	goto ah
aj:
	t = 6
	goto ak
al:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+132))
	aG = 12
	cF = *(*int32)(unsafe.Add(a, uint32(cE*aG)+uint32(_consts[2])))
	cG = *(*int32)(unsafe.Add(a, uint32(t*aG)+uint32(_consts[2])))
	if cF == cG {
		goto l
	}
	goto am
an:
	if aH != 0 {
		goto m
	}
	cO = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	switch cO {
	case 0:
		goto m
	case 1:
		goto ap
	default:
	}
	cR = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ai = cR<<1 - 2
	bC = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cS = 0
	*(*uint16)(unsafe.Add(a, uint32(ai+bC))) = uint16(cS)
	if ai != 0 {
		goto aq
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 0
as:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 0
m:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = t
	P = t * 12
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(P)+uint32(_consts[5]))))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cT
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(P)+uint32(_consts[6]))))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cU
	cV = int32(*(*uint16)(unsafe.Add(a, uint32(P)+uint32(_consts[7]))))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cV
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(P)+uint32(_consts[8]))))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cW
	goto ao
ap:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aI = 1
	cP = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aJ = cP + w<<(uint(aI)%32)
	e = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aK = w & 3
	if aK != 0 {
		goto at
	}
	aR = aJ
	aS = w
au:
	if 3 <= uint32(w-aI) {
		goto av
	}
aw:
	ba = 1
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bb = cQ + e<<(uint(ba)%32)
	bc = e & 3
	if bc == 0 {
		goto ax
	}
	bd = bc
	be = bb
ay:
	O = be - 2
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	bg = bf - e
	if uint32(bg) <= uint32(bf) {
		goto az
	}
	bh = 0
aA:
	*(*uint16)(unsafe.Add(a, uint32(O))) = uint16(bh)
	bi = bd - 1
	if bi != 0 {
		bd = bi
		be = O
		goto ay
	}
	bj = O
	bk = e & -4
aB:
	if 3 <= uint32(e-ba) {
		goto aC
	}
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 1
	goto as
at:
	aL = aK
	aM = aJ
aE:
	N = aM - 2
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	aO = aN - e
	if uint32(aO) <= uint32(aN) {
		goto aF
	}
	aP = 0
aG:
	*(*uint16)(unsafe.Add(a, uint32(N))) = uint16(aP)
	aQ = aL - 1
	if aQ != 0 {
		aL = aQ
		aM = N
		goto aE
	}
	aR = N
	aS = w & -4
	goto au
aF:
	aP = aO
	goto aG
av:
	k = aR - 8
	aT = aS
aH:
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	aV = aU - e
	if uint32(aV) <= uint32(aU) {
		goto aI
	}
	aW = 0
aJ:
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(aW)
	aX = k + 6
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(aX))))
	aZ = aY - e
	if uint32(aZ) <= uint32(aY) {
		goto aK
	}
	a0 = 0
aL:
	*(*uint16)(unsafe.Add(a, uint32(aX))) = uint16(a0)
	a1 = k + 4
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(a1))))
	a3 = a2 - e
	if uint32(a3) <= uint32(a2) {
		goto aM
	}
	a4 = 0
aN:
	*(*uint16)(unsafe.Add(a, uint32(a1))) = uint16(a4)
	a5 = k + 2
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(a5))))
	a7 = a6 - e
	if uint32(a7) <= uint32(a6) {
		goto aO
	}
	a8 = 0
aP:
	*(*uint16)(unsafe.Add(a, uint32(a5))) = uint16(a8)
	a9 = aT - 4
	if a9 != 0 {
		k = k - 8
		aT = a9
		goto aH
	}
	goto aw
aI:
	aW = aV
	goto aJ
aK:
	a0 = aZ
	goto aL
aM:
	a4 = a3
	goto aN
aO:
	a8 = a7
	goto aP
ax:
	bj = bb
	bk = e
	goto aB
az:
	bh = bg
	goto aA
aC:
	l = bj - 8
	bl = bk
aQ:
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	bn = bm - e
	if uint32(bn) <= uint32(bm) {
		goto aR
	}
	bo = 0
aS:
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(bo)
	bp = l + 6
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(bp))))
	br = bq - e
	if uint32(br) <= uint32(bq) {
		goto aT
	}
	bs = 0
aU:
	*(*uint16)(unsafe.Add(a, uint32(bp))) = uint16(bs)
	bt = l + 4
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(bt))))
	bv = bu - e
	if uint32(bv) <= uint32(bu) {
		goto aV
	}
	bw = 0
aW:
	*(*uint16)(unsafe.Add(a, uint32(bt))) = uint16(bw)
	bx = l + 2
	by = int32(*(*uint16)(unsafe.Add(a, uint32(bx))))
	bz = by - e
	if uint32(bz) <= uint32(by) {
		goto aX
	}
	bA = 0
aY:
	*(*uint16)(unsafe.Add(a, uint32(bx))) = uint16(bA)
	bB = bl - 4
	if bB != 0 {
		l = l - 8
		bl = bB
		goto aQ
	}
	goto aD
aR:
	bo = bn
	goto aS
aT:
	bs = br
	goto aU
aV:
	bw = bv
	goto aW
aX:
	bA = bz
	goto aY
aq:
	base.MemoryFill(m, bC, int32(0), ai)
	goto ar
}
func Fn862(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, b5, b, ay, az, b6, g, aA, X, k, A, b7, aB, b8, Y, Z int32
	var aC, aD, aE, B, aF, C, aG, b9, ca, aH, aI, aJ, cb, aK, cc, cd int32
	var ce, cf, aL, aM, cg, aN, aO, ch, ci, cj, aP, c, ck, cl, h, aQ int32
	var aa, aR, aS, cm, aT, cn, co, d, aU, ab, cp, cq, aV, cr, cs, aW int32
	var ct, cu, cv, cw, cx, ac, cy, i, l, cz, n, r, s, aX, ad, D int32
	var o, cA, aY, aZ, a0, cB, cC, cD, a1, cE, ae, af, a2, a3, a4, E int32
	var x, ag, cF, cG, a5, cH, F, a6, cI, a7, ah, G, p, cJ, a8, a9 int32
	var ba, cK, cL, cM, bb, cN, ai, aj, bc, bd, be, H, y, ak, cO, cP int32
	var bf, cQ, I, bg, cR, bh, J, cS, K, q, cT, bi, bj, bk, cU, cV int32
	var cW, bl, cX, al, am, bm, bn, bo, L, z, an, cY, cZ, bp, c0, N int32
	var bq, c1, br, bs, c2, O, c3, c4, c5, bt, c6, c7, P, ao, c8, c9 int32
	var bu, da, Q, bv, db, bw, dc, dd, bx, by, bz, ap, bA, de, df, dg int32
	var bB, dh, di, R, aq, dj, dk, bC, dl, S, bD, dm, dn, do, dp, dq int32
	var dr, ds, dt, j, du, dv, t, dw, ar, dx, bE, T, as, dy, bF, dz int32
	var dA, bG, U, bH, dB, u, v, bI, dC, at, bJ, bK, dD, bL, dE, bM int32
	var bN, bO, V, bP, W, bQ, bR, bS, bT, bU, bV, e, f, bW, bX, bY int32
	var bZ, b0, b1, b2, b3, au, av, aw, ax, dF int32
	var b4, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP int64
	_, _ = c6, dh
	w = 0
	b5 = m.G0
	b = b5 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(ay-3) <= 4294967293 {
		goto w
	}
	g = l0 + 48
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aA == 8 {
		goto x
	}
	aH = aA
y:
	aI = aH & 255
	if aI != 6 {
		goto z
	}
	cl = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cl
A:
	h = 0
e:
	aQ = 1
	if ay == aQ {
		d = aQ
		goto f
	}
	aa = l0 - -64
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aR != 4 {
		goto B
	}
	cm = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cm
	d = 0
f:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aU
	ab = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cp = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aU
	if h != 0 {
		goto C
	}
	if ab == 0 {
		goto D
	}
	aW = ab + 16
	ct = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	cu = Fn910(m, b+60, aW, aW+ct, 0, b+76, 1)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	if cu == 0 {
		goto E
	}
	cx = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ac = cx
F:
	if 0 <= ac {
		i = ac
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2147483647
	Fn9538(m, 1, 8959838, b+16)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
c:
	if h != 0 {
		goto g
	}
	Fn895(m, b+60)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
g:
	m.G0 = b + 80
	return
h:
	Fn9530(m, ax, av, 0, aw, au)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	goto g
w:
	az = 1
	Fn9529(m, az, 2)
	a = m.M
	b6 = m.ExcPending
	if b6 == 0 {
		au = w
		av = w
		aw = 0
		ax = az
		goto h
	}
a:
	return
x:
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	k = *(*int32)(unsafe.Add(a, _consts[9]))
	if k == 0 {
		h = X
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(X)+16))
	if A == k {
		h = X
		goto e
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if b7&1 != 0 {
		goto G
	}
	aE = A
H:
	B = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	aF = base.B2i32(B == k)
	if B == k {
		C = aF
		goto i
	}
	if B != 0 {
		aE = B
		goto H
	}
	C = aF
i:
	aG = C
I:
	if aG != 0 {
		goto J
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	aH = ca
	goto y
G:
	aB = *(*int32)(unsafe.Add(a, uint32(A)+272))
	if aB == 0 {
		goto K
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(A)+288))
	Y = b8
	Z = aB - 1
L:
	aC = *(*int32)(unsafe.Add(a, uint32(Y)))
	aD = base.B2i32(aC == k)
	if aC == k {
		C = aD
		goto i
	}
	if Z != 0 {
		Y = Y + 4
		Z = Z - 1
		goto L
	}
	C = aD
	goto i
K:
	aG = 0
	goto I
J:
	b9 = *(*int32)(unsafe.Add(a, uint32(g)))
	h = b9
	goto e
z:
	if aI == 4 {
		goto M
	}
	aK = 1
	cc = Fn9560(m, g, b+72, b+68, aK)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if cc != 0 {
		goto A
	}
	ce = *(*int32)(unsafe.Add(a, _consts[9]))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if aL == 10 {
		goto N
	}
	aN = g
	aO = aL
O:
	switch aO&255 - 2 {
	case 0:
		goto P
	case 1:
		goto Q
	case 2:
		goto R
	case 3:
		goto S
	case 4:
		goto T
	case 5:
		goto U
	case 6:
		goto V
	case 7:
		goto W
	case 8, 9, 13, 15:
		goto X
	case 10:
		goto Y
	case 11:
		goto Z
	case 12:
		goto aa
	case 14:
		goto ab
	case 16:
		goto ac
	case 17:
		goto ad
	default:
		aP = 8710982
	}
ae:
	c = aP
b:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cf
	Fn9537(m, 1, 8682040, b+32)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	au = g
	av = 1
	aw = 0
	ax = aK
	goto h
M:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aJ
	cb = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cb
	h = aJ
	goto e
ac:
	aP = 8705109
	goto ae
Q:
	c = 8780740
	goto b
P:
	c = 8800673
	goto b
X:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	c = 8493992
	goto b
ab:
	c = 8896023
	goto b
aa:
	c = 8891287
	goto b
U:
	c = 8414685
	goto b
Z:
	c = 8839066
	goto b
Y:
	c = 8839331
	goto b
W:
	c = 8869551
	goto b
T:
	c = 8758555
	goto b
S:
	c = 8494133
	goto b
R:
	c = 8459864
	goto b
V:
	ch = *(*int32)(unsafe.Add(a, uint32(aN)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+16))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	c = cj + 16
	goto b
N:
	aM = *(*int32)(unsafe.Add(a, uint32(g)))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+16)))
	aN = aM + 8
	aO = cg
	goto O
af:
	aT = 2
	cn = Fn9553(m, aa, b - -64, aT)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if cn == 0 {
		au = aa
		av = aT
		aw = aS
		ax = 9
		goto h
	}
	d = 0
	goto f
B:
	aS = 1
	if aR != aS {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	d = 1
	goto f
d:
	if h == 0 {
		goto ag
	}
ah:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dt = *(*int32)(unsafe.Add(a, uint32(b)+52))
	j = *(*int32)(unsafe.Add(a, _consts[9]))
	du = *(*int32)(unsafe.Add(a, uint32(j)+24))
	dv = *(*int32)(unsafe.Add(a, uint32(j)+16))
	t = Fn9490(m, (du-int32(uint32(dv^-1)>>30)&1)<<4 - -64)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	b4 = 0
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = b4
	*(*int64)(unsafe.Add(a, uint32(t))) = b4
	ar = t + 16
	Fn11602(m, ar, j)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(ar)+24)) = bE
	T = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if T == bE {
		goto j
	}
	as = t + 48
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(j)+19)))
	if dy&2 == 0 {
		goto t
	}
	bF = *(*int32)(unsafe.Add(a, uint32(j)+176))
	if bF == 0 {
		goto t
	}
	dz = *(*int32)(unsafe.Add(a, _consts[10]))
	dA = *(*int32)(unsafe.Add(a, uint32(dz+bF)))
	bG = dA
ai:
	U = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = U + T<<4
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if dB != 1 {
		goto aj
	}
	bO = T & 3
	if bO != 0 {
		goto ak
	}
	bU = as
	bV = U
al:
	if uint32((T-1)&268435455) < 3 {
		goto j
	}
	e = bU
	f = bV
am:
	dI = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(e))) = dJ
	bW = 24
	dK = *(*int64)(unsafe.Add(a, uint32(f+bW)))
	*(*int64)(unsafe.Add(a, uint32(e+bW))) = dK
	bX = 16
	dL = *(*int64)(unsafe.Add(a, uint32(f+bX)))
	*(*int64)(unsafe.Add(a, uint32(e+bX))) = dL
	bY = 40
	dM = *(*int64)(unsafe.Add(a, uint32(f+bY)))
	*(*int64)(unsafe.Add(a, uint32(e+bY))) = dM
	bZ = 32
	dN = *(*int64)(unsafe.Add(a, uint32(f+bZ)))
	*(*int64)(unsafe.Add(a, uint32(e+bZ))) = dN
	b0 = 48
	dO = *(*int64)(unsafe.Add(a, uint32(f+b0)))
	*(*int64)(unsafe.Add(a, uint32(e+b0))) = dO
	b1 = 56
	dP = *(*int64)(unsafe.Add(a, uint32(f+b1)))
	*(*int64)(unsafe.Add(a, uint32(e+b1))) = dP
	b2 = -64
	b3 = f - b2
	if b3 != bH {
		e = e - b2
		f = b3
		goto am
	}
j:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = dt
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = ds
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = ar
	goto g
s:
	l = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if l < 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(n-8)))
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	switch l2 - 2 {
	case 0:
		goto ao
	case 1:
		goto ap
	case 2:
		goto aq
	case 3:
		goto ar
	case 4, 5, 6, 7, 8, 9:
		goto as
	case 10:
		goto at
	default:
	}
	if d != 0 {
		goto au
	}
	D = l
av:
	o = Fn880(m, r, s, D)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if uint32(D) < uint32(aY) {
		goto aw
	}
	aZ = aY
ax:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	a0 = 1
	cB = *(*int32)(unsafe.Add(a, _consts[11]))
	if o == cB {
		E = a0
		goto k
	}
	cC = *(*int32)(unsafe.Add(a, uint32(o)))
	cD = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a1 = cC + cD
	if a1 == 0 {
		E = a0
		goto k
	}
	cE = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ae = cE
	af = a1 - 1
ay:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	a3 = base.B2i32(a2 == 0)
	if a2 != 0 {
		E = a3
		goto k
	}
	a4 = 1
	if af != 0 {
		ae = ae + a4
		af = af - a4
		goto ay
	}
	E = a3
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if E != 0 {
		goto az
	}
aA:
	ag = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if ag == 0 {
		goto l
	}
	cF = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(x)))
	a5 = cF + cG
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(a5+ag-1))))
	if cH != 0 {
		goto l
	}
	F = ag - 1
aB:
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = F
	a6 = F - 1
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(a6+a5))))
	if cI != 0 {
		goto l
	}
	if F != 0 {
		F = a6
		goto aB
	}
l:
	goto d
C:
	cq = *(*int32)(unsafe.Add(a, uint32(h-8)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cq
	aV = *(*int32)(unsafe.Add(a, uint32(h-12)))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aV
	ac = aV
	goto F
D:
	cr = Fn892(m, cp)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cr
	i = 0
	goto s
E:
	Fn9538(m, 1, 8923640, 0)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto c
an:
	*(*int32)(unsafe.Add(a, uint32(b))) = 2147483647
	Fn9538(m, 2, 8959838, b)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto c
at:
	dn = *(*int32)(unsafe.Add(a, uint32(n-12)))
	do = Fn863(m, r, s, b+56, dn, b+52, d, 0)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	if do != -1 {
		goto d
	}
	goto c
aC:
	R = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aq = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if aq == 0 {
		goto m
	}
	dj = *(*int32)(unsafe.Add(a, uint32(R)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(R)))
	bC = dj + dk
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(bC+aq-1))))
	if dl != 0 {
		goto m
	}
	S = aq - 1
aD:
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = S
	bD = S - 1
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(bD+bC))))
	if dm != 0 {
		goto m
	}
	if S != 0 {
		S = bD
		goto aD
	}
m:
	goto d
as:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	if d != 0 {
		goto aE
	}
	bA = l
aF:
	de = Fn888(m, r, s, b+56, bA)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	if de != 0 {
		goto aC
	}
	dg = *(*int32)(unsafe.Add(a, _consts[12]))
	bB = 0
	dh = Fn10008(m, dg, bB, 8633448, bB)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto c
aq:
	if d == 0 {
		O = l
		goto u
	}
	br = *(*int32)(unsafe.Add(a, uint32(n-12)))
	bs = br + 10
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bs
	if uint32(br) < 2147483638 {
		O = bs
		goto u
	}
	Fn11882(m, 8844718, 0)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto c
ap:
	if d == 0 {
		K = l
		goto v
	}
	bh = *(*int32)(unsafe.Add(a, uint32(n-12)))
	J = bh + i
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	if base.B2i32(0 <= J)&base.B2i32(uint32(bh) <= uint32(J)) != 0 {
		K = J
		goto v
	}
	Fn11882(m, 8844718, 0)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto c
ao:
	if d != 0 {
		goto aG
	}
	G = l
aH:
	p = Fn911(m, r, s, G)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if uint32(G) < uint32(a8) {
		goto aI
	}
	a9 = a8
aJ:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	ba = 1
	cK = *(*int32)(unsafe.Add(a, _consts[11]))
	if p == cK {
		H = ba
		goto n
	}
	cL = *(*int32)(unsafe.Add(a, uint32(p)))
	cM = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bb = cL + cM
	if bb == 0 {
		H = ba
		goto n
	}
	cN = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ai = cN
	aj = bb - 1
aK:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	bd = base.B2i32(bc == 0)
	if bc != 0 {
		H = bd
		goto n
	}
	be = 1
	if aj != 0 {
		ai = ai + be
		aj = aj - be
		goto aK
	}
	H = bd
n:
	y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if H != 0 {
		goto aL
	}
aM:
	ak = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if ak == 0 {
		goto o
	}
	cO = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(y)))
	bf = cO + cP
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(bf+ak-1))))
	if cQ != 0 {
		goto o
	}
	I = ak - 1
aN:
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = I
	bg = I - 1
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(bg+bf))))
	if cR != 0 {
		goto o
	}
	if I != 0 {
		I = bg
		goto aN
	}
o:
	goto d
au:
	aX = *(*int32)(unsafe.Add(a, uint32(n-12)))
	if uint32(i) < uint32(aX) {
		goto aO
	}
	ad = i
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad
	D = ad
	goto av
aO:
	ad = aX
	goto aP
aw:
	aZ = D
	goto ax
az:
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = 0
	goto aA
aG:
	a7 = *(*int32)(unsafe.Add(a, uint32(n-12)))
	if uint32(i) < uint32(a7) {
		goto aQ
	}
	ah = i
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah
	G = ah
	goto aH
aQ:
	ah = a7
	goto aR
aI:
	a9 = G
	goto aJ
aL:
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = 0
	goto aM
v:
	q = Fn904(m, r, s, K)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if uint32(K) < uint32(bi) {
		goto aS
	}
	bj = bi
aT:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	bk = 1
	cU = *(*int32)(unsafe.Add(a, _consts[11]))
	if q == cU {
		L = bk
		goto p
	}
	cV = *(*int32)(unsafe.Add(a, uint32(q)))
	cW = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bl = cV + cW
	if bl == 0 {
		L = bk
		goto p
	}
	cX = *(*int32)(unsafe.Add(a, uint32(q)+8))
	al = cX
	am = bl - 1
aU:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	bn = base.B2i32(bm == 0)
	if bm != 0 {
		L = bn
		goto p
	}
	bo = 1
	if am != 0 {
		al = al + bo
		am = am - bo
		goto aU
	}
	L = bn
p:
	z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if L != 0 {
		goto aV
	}
aW:
	an = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if an == 0 {
		goto q
	}
	cY = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(z)))
	bp = cY + cZ
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(bp+an-1))))
	if c0 != 0 {
		goto q
	}
	N = an - 1
aX:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = N
	bq = N - 1
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(bq+bp))))
	if c1 != 0 {
		goto q
	}
	if N != 0 {
		N = bq
		goto aX
	}
q:
	goto d
aS:
	bj = K
	goto aT
aV:
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = 0
	goto aW
u:
	c3 = Fn886(m, r, s, b+56, O)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	if c3 == 0 {
		goto aY
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ao = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if ao == 0 {
		goto r
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(P)))
	bu = c8 + c9
	da = int32(*(*uint8)(unsafe.Add(a, uint32(bu+ao-1))))
	if da != 0 {
		goto r
	}
	Q = ao - 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = Q
	bv = Q - 1
	db = int32(*(*uint8)(unsafe.Add(a, uint32(bv+bu))))
	if db != 0 {
		goto r
	}
	if Q != 0 {
		Q = bv
		goto aZ
	}
r:
	if d == 0 {
		goto d
	}
	bw = 10
	dc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	bx = O - dd
	if uint32(bw) <= uint32(bx) {
		goto a0
	}
	by = bx
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = O - by
	goto d
aY:
	c5 = *(*int32)(unsafe.Add(a, _consts[12]))
	bt = 0
	c6 = Fn10008(m, c5, bt, 8633463, bt)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	goto c
a0:
	by = bw
	goto a1
aE:
	bz = *(*int32)(unsafe.Add(a, uint32(n-12)))
	if uint32(i) < uint32(bz) {
		goto a2
	}
	ap = i
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ap
	bA = ap
	goto aF
a2:
	ap = bz
	goto a3
ag:
	Fn895(m, b+60)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto ah
t:
	bG = j + 32
	goto ai
aj:
	u = as
	v = U
a4:
	bI = 4
	dC = *(*int32)(unsafe.Add(a, uint32(v+bI)))
	at = *(*int32)(unsafe.Add(a, uint32(v)))
	bJ = 8
	bK = *(*int32)(unsafe.Add(a, uint32(v+bJ)))
	*(*int32)(unsafe.Add(a, uint32(u+bJ))) = bK
	*(*int32)(unsafe.Add(a, uint32(u+bI))) = dC
	*(*int32)(unsafe.Add(a, uint32(u))) = at
	if bK&65280 != 0 {
		goto a5
	}
a6:
	bL = 12
	dE = *(*int32)(unsafe.Add(a, uint32(v+bL)))
	*(*int32)(unsafe.Add(a, uint32(u+bL))) = dE
	bM = 16
	bN = v + bM
	if bN != bH {
		u = u + bM
		v = bN
		goto a4
	}
	goto j
a5:
	dD = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = dD + 1
	goto a6
ak:
	V = as
	bP = bO
	W = U
a7:
	dG = *(*int64)(unsafe.Add(a, uint32(W)+8))
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(V))) = dH
	bQ = 16
	bR = V + bQ
	bS = W + bQ
	bT = bP - 1
	if bT != 0 {
		V = bR
		bP = bT
		W = bS
		goto a7
	}
	bU = bR
	bV = bS
	goto al
}
func Fn1994(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, a9, b, ba, bb, bc, bd, be, bf, bg, c, bh, bi, bj, ag, ah int32
	var bk, p, ai, aj, ak, C, al, j, am, an, ao, ap, D, E, F, q int32
	var G, aq, ar, H, I, as, at, J, au, av, aw, K, bl, ax, L, N int32
	var bm, ay, bn, bo, bp, az, aA, e, g, aB, r, aC, bq, br, aD, aE int32
	var O, aF, aG, aH, P, aI, aJ, aK, Q, aL, s, aM, R, bs, S, k int32
	var aN, t, aO, aP, u, aQ, l, T, v, w, U, bt, aR, bu, aS, bv int32
	var bw, bx, by, aT, bz, aU, V, aV, bA, bB, bC, bD, bE, bF, bG, bH int32
	var bI, bJ, W, aW, X, h, Y, aX, i, f, Z, aY, bK, bL, bM, aZ int32
	var bN, a0, aa, a1, bO, x, y, ab, bP, bQ, a2, bR, bS, bT, bU, bV int32
	var a3, ac, a4, ad, a5, bW, bX, bY, bZ, a6, a7, b0, ae, af, b1, n int32
	var o, z, a8, b2, A, B int32
	_ = bC
	d = 0
	a9 = m.G0
	b = a9 - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	if l3 <= d {
		A = b
		B = d
		goto d
	}
	if l4 <= 0 {
		A = b
		B = d
		goto d
	}
	ba = Fn1993(m, l0, b+44, b+40, b+28, b+20, b+16, b+36, b+32, b+12)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba == 0 {
		n = b
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if uint32(bc-3) <= 1 {
		goto l
	}
	bf = Fn2111(m, l3, l4)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	c = bf
m:
	if c == 0 {
		n = b
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bi = Fn1986(m, l0, c, base.B2i32(bh == 2))
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi == 0 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+16))
	switch bk - 2 {
	case 0, 2:
		goto n
	default:
		az = ah
		aA = ag
		e = d
		g = d
		aB = d
	}
o:
	r = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aC = base.I32_div_s(l1, r)
	bq = Fn2060(m, l0)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	aD = base.I32_div_s(l2, r)
	aE = 0
	if aE < aD {
		goto p
	}
	O = aE
q:
	aF = l2 + l4
	aG = base.I32_div_s(aF, r)
	aH = az - 1
	if aG < aH {
		goto r
	}
	P = aH
s:
	if O <= P {
		goto t
	}
u:
	if e != 0 {
		goto v
	}
g:
	if g == 0 {
		o = b
		z = c
		goto h
	}
	Fn9443(m, g)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	o = b
	z = c
h:
	a8 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if a8 == 0 {
		A = o
		B = z
		goto d
	}
	Fn9443(m, a8)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	A = o
	B = z
d:
	m.G0 = A + 48
	return B
c:
	o = n
	z = 0
	goto h
a:
	return 0
l:
	bd = Fn2112(m, l3, l4)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	c = bd
	goto m
i:
	if af == 0 {
		n = ae
		goto c
	}
	Fn9443(m, af)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	n = ae
	goto c
j:
	Fn9443(m, a6)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	ae = b
	af = a7
	goto i
w:
	Fn2113(m, c)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	a6 = N
	a7 = 0
	goto j
e:
	Fn2113(m, c)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	n = b
	goto c
n:
	p = ah * ag
	if 0 < p {
		goto x
	}
	aw = 1
y:
	K = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[13])))
	if bl != 0 {
		goto z
	}
	ax = K
A:
	L = ax * K
	if L <= 0 {
		goto e
	}
	N = Fn9503(m, L, 1)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if N == 0 {
		goto e
	}
	ay = Fn9503(m, aw, 1)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if ay == 0 {
		goto w
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+36))
	az = bo
	aA = bp
	e = N
	g = ay
	aB = L
	goto o
x:
	ai = p & 3
	aj = 0
	ak = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 4 <= uint32(p) {
		goto B
	}
	aq = aj
	ar = d
C:
	H = aq
	I = ar<<3 + ak + 4
	as = ai
D:
	at = *(*int32)(unsafe.Add(a, uint32(I)))
	if H < at {
		goto E
	}
	J = H
F:
	au = as - 1
	if au != 0 {
		H = J
		I = I + 8
		as = au
		goto D
	}
	av = J
G:
	aw = av + 1
	goto y
B:
	C = aj
	al = d
	j = ak + 28
H:
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	an = *(*int32)(unsafe.Add(a, uint32(j-8)))
	ao = *(*int32)(unsafe.Add(a, uint32(j-16)))
	ap = *(*int32)(unsafe.Add(a, uint32(j-24)))
	if C < ap {
		goto I
	}
	D = C
J:
	if D < ao {
		goto K
	}
	E = D
L:
	if E < an {
		goto M
	}
	F = E
N:
	if F < am {
		goto O
	}
	q = F
P:
	G = al + 4
	if p&2147483644 != G {
		C = q
		al = G
		j = j + 32
		goto H
	}
	if ai == 0 {
		av = q
		goto G
	}
	aq = q
	ar = G
	goto C
I:
	D = ap
	goto J
K:
	E = ao
	goto L
M:
	F = an
	goto N
O:
	q = am
	goto P
E:
	J = at
	goto F
z:
	ax = K << 2
	goto A
p:
	O = aD
	goto q
r:
	P = aG
	goto s
t:
	aI = l1 + l3
	aJ = base.I32_div_s(aI, r)
	aK = aA - 1
	if aJ < aK {
		goto Q
	}
	Q = aK
R:
	aL = 0
	if aL < aC {
		goto S
	}
	s = aL
T:
	aM = 2
	R = 0
	bs = *(*int32)(unsafe.Add(a, uint32(b)+12))
	S = R
	k = O
U:
	if s <= Q {
		goto V
	}
	a5 = S
W:
	if k != P {
		S = a5
		k = k + 1
		goto U
	}
	goto u
Q:
	Q = aJ
	goto R
S:
	s = aC
	goto T
V:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+28))
	t = aN * k
	aO = t + aN
	aP = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aO < aP {
		goto X
	}
	u = aP
Y:
	aQ = S
	l = s
	T = s << (uint(aM) % 32)
Z:
	v = *(*int32)(unsafe.Add(a, uint32(b)+28))
	w = v * l
	U = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+16))
	switch bt - 2 {
	case 0, 2:
		goto aa
	default:
	}
	aR = v*k*U + w*(u-t)
	bu = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[13])))
	if bu != 0 {
		goto ab
	}
	aS = aR
ac:
	bv = Fn2059(m, l0, aS+bq)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv != 0 {
		W = aQ
		goto k
	}
	bx = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(b))) = bx
	Fn2109(m, 2, 8962150, b)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
ad:
	Fn2113(m, c)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if e != 0 {
		a6 = e
		a7 = g
		goto j
	}
	ae = b
	af = g
	goto i
X:
	u = aO
	goto Y
ae:
	a5 = ad
	goto W
k:
	if t < u {
		goto af
	}
	ad = W
ag:
	if l != Q {
		aQ = ad
		l = l + 1
		T = T + 4
		goto Z
	}
	goto ae
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aB
	aT = 3
	bz = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aU = bs + l<<(uint(aT)%32) + bz*k<<(uint(aT)%32)
	V = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	bA = Fn2060(m, l0)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if aV != bA {
		goto ah
	}
ai:
	bE = Fn2058(m, g, V, l0)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE == V {
		goto aj
	}
ak:
	Fn2108(m, 8721800, 0)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto ad
ab:
	aS = aR << 2
	goto ac
ah:
	bC = Fn2059(m, l0, aV)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto ai
aj:
	bG = Fn13372(m, e, b+8, g, V)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG == 0 {
		W = 0
		goto k
	}
	goto ak
af:
	aW = v + w
	if aW < U {
		goto al
	}
	X = U
am:
	h = t
	Y = W
an:
	if w < X {
		goto ao
	}
	ac = Y
ap:
	a4 = h + 1
	if a4 < u {
		h = a4
		Y = ac
		goto an
	}
	ad = ac
	goto ag
al:
	X = aW
	goto am
ao:
	aX = h - l2
	i = w
	f = Y
	Z = R - l1<<(uint(aM)%32) + v*T
aq:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[13])))
	bK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	switch bK - 2 {
	case 0, 2:
		goto ar
	default:
	}
	if aY != 0 {
		goto as
	}
	aZ = Fn2051(m, l0)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if aZ != -1 {
		goto at
	}
	a0 = 0
au:
	x = a0
	y = f
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	ab = y
av:
	if i < l1 {
		goto b
	}
	if aI <= i {
		goto b
	}
	if h < l2 {
		goto b
	}
	if i < 0 {
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bP <= i {
		goto b
	}
	if aF <= h {
		goto b
	}
	if h < 0 {
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bQ <= h {
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[13])))
	if bR != 0 {
		goto aw
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU+aX<<2)))
	*(*uint8)(unsafe.Add(a, uint32(bV+(R-l1)+i))) = uint8(a2)
b:
	a3 = i + 1
	if a3 < X {
		i = a3
		f = ab
		Z = Z + 4
		goto aq
	}
	ac = ab
	goto ap
ar:
	if aY != 0 {
		goto ax
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(f+e))))
	x = bO
	y = f + 1
	goto f
as:
	bL = Fn2055(m, b+24, l0)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if bL != 0 {
		ab = f
		goto av
	}
	x = 0
	y = f
	goto f
at:
	a0 = aZ
	goto au
ax:
	aa = *(*int32)(unsafe.Add(a, uint32(f+e)))
	a1 = 8
	x = int32(uint32((aa^base.I32_rotr(aa, int32(16)))&-16711936)>>(uint(a1)%32)) ^ base.I32_rotr(aa, a1)
	y = f + 4
	goto f
aw:
	bS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[15])))
	bT = *(*int32)(unsafe.Add(a, uint32(bS+aX<<2)))
	*(*int32)(unsafe.Add(a, uint32(bT+Z))) = a2
	goto b
v:
	Fn9443(m, e)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn2240(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var cn, b, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, co, cp, j, P int32
	var g, Q, k, R, l, S, n, T, U, V, o, W, X, Y, bf, Z int32
	var bg, aa, p, ab, cq, bh, cr, bi, bj, bk, bl, cs, ct, bm, bn, bo int32
	var bp, bq, br, bs, q, ac, c, ad, r, ae, h, af, s, ag, t, ah int32
	var u, ai, aj, ak, bt, al, bu, am, v, an, cu, ao, cv, bv, cw, bw int32
	var bx, ap, by, cx, cy, cz, bz, bA, bB, bC, bD, bE, bF, w, aq, d int32
	var ar, x, as, y, at, z, au, A, av, aw, ax, ay, az, bG, aA, bH int32
	var aB, B, aC, cA, aD, cB, bI, bJ, cC, bK, bL, bM, bN, cD, cE, cF int32
	var bO, bP, bQ, bR, bS, bT, bU, C, aE, e, aF, D, aG, i, aH, E int32
	var aI, F, aJ, G, aK, aL, aM, bV, aN, bW, aO, H, aP, cG, aQ, cH int32
	var bX, cI, bY, bZ, b0, b1, cJ, cK, cL, b2, b3, b4, b5, b6, b7, b8 int32
	var I, aR, f, aS, J, aT, K, aU, L, aV, aW, aX, aY, aZ, N, a0 int32
	var b9, a1, ca, a2, O, a3, cM, a4, cN, cb, cO, cc, cd, ce, cf, cP int32
	var cQ, cR, cg, ch, ci, cj, ck, cl, cm int32
	var cS, cT, cU, cV, cW, cX, cY int64
	cn = m.G0
	b = cn + -64
	m.G0 = b
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	be = *(*int32)(unsafe.Add(a, uint32(l0)))
	co = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b))) = co
	cS = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l1)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l1)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l1)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l1)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l1)+44))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l1)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = cY
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cp
	P = a6
	Q = -16
	R = a8
	S = bb
	T = bd
	V = bc
	W = a5
	Y = a7
	Z = a9
	aa = be
	ab = ba
	j = P
	g = Q
	k = R
	l = S
	n = T
	U = V
	o = W
	X = Y
	bf = Z
	bg = aa
	p = ab
	for {
		cq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[16]))))
		bh = 2
		cr = *(*int32)(unsafe.Add(a, uint32(b+cq<<(uint(bh)%32))))
		bi = cr + (l ^ (U ^ n) + bg)
		bj = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[17]))))
		bk = 32
		bl = int32(int64(bi<<(uint(bj)%32))+int64(p)) + int32(uint32(bi)>>(uint(bk-bj)%32))
		cs = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[18]))))
		ct = *(*int32)(unsafe.Add(a, uint32(b+cs<<(uint(bh)%32))))
		bm = ct + (bf + (k ^ (X | (j ^ -1)))) + 1352829926
		bn = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[19]))))
		bo = int32(int64(bm<<(uint(bn)%32))+int64(o)) + int32(uint32(bm)>>(uint(bk-bn)%32))
		bp = 10
		bq = base.I32_rotl(X, bp)
		br = base.I32_rotl(U, bp)
		bs = g + 1
		if bs != 0 {
			P = bq
			Q = bs
			R = bo
			S = br
			T = bl
			V = n
			W = j
			Y = k
			Z = o
			aa = p
			ab = l
			j = P
			g = Q
			k = R
			l = S
			n = T
			U = V
			o = W
			X = Y
			bf = Z
			bg = aa
			p = ab
			continue
		}
		break
		break
	}
	ac = bq
	ad = 16
	ae = bo
	af = br
	ag = bl
	ah = k
	ai = l
	ak = n
	al = o
	am = p
	an = j
	q = ac
	c = ad
	r = ae
	h = af
	s = ag
	t = ah
	u = ai
	aj = ak
	bt = al
	bu = am
	v = an
	for {
		cu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[20]))))
		ao = 2
		cv = *(*int32)(unsafe.Add(a, uint32(b+cu<<(uint(ao)%32))))
		bv = int32(uint32(c)>>(uint(ao)%32)) & 1073741820
		cw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[21])))
		bw = cv + (q&(s^t) ^ t + bt) + cw
		bx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[22]))))
		ap = 32
		by = int32(int64(bw<<(uint(bx)%32))+int64(v)) + int32(uint32(bw)>>(uint(ap-bx)%32))
		cx = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[23])))
		cy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))))
		cz = *(*int32)(unsafe.Add(a, uint32(b+cy<<(uint(ao)%32))))
		bz = cx + (cz + (h ^ r&(aj^h) + bu))
		bA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[25]))))
		bB = int32(int64(bz<<(uint(bA)%32))+int64(u)) + int32(uint32(bz)>>(uint(ap-bA)%32))
		bC = 10
		bD = base.I32_rotl(t, bC)
		bE = base.I32_rotl(aj, bC)
		bF = c + 1
		if bF != ap {
			ac = bD
			ad = bF
			ae = bB
			af = bE
			ag = by
			ah = s
			ai = h
			ak = r
			al = v
			am = u
			an = q
			q = ac
			c = ad
			r = ae
			h = af
			s = ag
			t = ah
			u = ai
			aj = ak
			bt = al
			bu = am
			v = an
			continue
		}
		break
		break
	}
	aq = bD
	ar = 32
	as = bB
	at = bE
	au = by
	av = h
	ax = r
	az = s
	aA = v
	aB = u
	aC = q
	w = aq
	d = ar
	x = as
	y = at
	z = au
	A = av
	aw = ax
	ay = az
	bG = aA
	bH = aB
	B = aC
	for {
		cA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[20]))))
		aD = 2
		cB = *(*int32)(unsafe.Add(a, uint32(b+cA<<(uint(aD)%32))))
		bI = -1
		bJ = int32(uint32(d)>>(uint(aD)%32)) & 1073741820
		cC = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[21])))
		bK = cB + (y ^ (z | (ay ^ bI)) + bG) + cC
		bL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[22]))))
		bM = 32
		bN = int32(int64(bK<<(uint(bL)%32))+int64(B)) + int32(uint32(bK)>>(uint(bM-bL)%32))
		cD = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[23])))
		cE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[24]))))
		cF = *(*int32)(unsafe.Add(a, uint32(b+cE<<(uint(aD)%32))))
		bO = cD + (cF + (w ^ (x | (aw ^ bI)) + bH))
		bP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[25]))))
		bQ = int32(int64(bO<<(uint(bP)%32))+int64(A)) + int32(uint32(bO)>>(uint(bM-bP)%32))
		bR = 10
		bS = base.I32_rotl(ay, bR)
		bT = base.I32_rotl(aw, bR)
		bU = d + 1
		if bU != 48 {
			aq = bT
			ar = bU
			as = bQ
			at = bS
			au = bN
			av = w
			ax = x
			az = z
			aA = B
			aB = A
			aC = y
			w = aq
			d = ar
			x = as
			y = at
			z = au
			A = av
			aw = ax
			ay = az
			bG = aA
			bH = aB
			B = aC
			continue
		}
		break
		break
	}
	aE = bT
	aF = 48
	aG = bQ
	aH = bS
	aI = bN
	aJ = x
	aK = y
	aM = z
	aN = B
	aO = A
	aP = w
	C = aE
	e = aF
	D = aG
	i = aH
	E = aI
	F = aJ
	G = aK
	aL = aM
	bV = aN
	bW = aO
	H = aP
	for {
		cG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[20]))))
		aQ = 2
		cH = *(*int32)(unsafe.Add(a, uint32(b+cG<<(uint(aQ)%32))))
		bX = int32(uint32(e)>>(uint(aQ)%32)) & 1073741820
		cI = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[21])))
		bY = cH + (i ^ E&(aL^i) + bW) + cI
		bZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[22]))))
		b0 = 32
		b1 = int32(int64(bY<<(uint(bZ)%32))+int64(G)) + int32(uint32(bY)>>(uint(b0-bZ)%32))
		cJ = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[23])))
		cK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[24]))))
		cL = *(*int32)(unsafe.Add(a, uint32(b+cK<<(uint(aQ)%32))))
		b2 = cJ + (cL + (C&(D^F) ^ F + bV))
		b3 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[25]))))
		b4 = int32(int64(b2<<(uint(b3)%32))+int64(H)) + int32(uint32(b2)>>(uint(b0-b3)%32))
		b5 = 10
		b6 = base.I32_rotl(aL, b5)
		b7 = base.I32_rotl(F, b5)
		b8 = e + 1
		if b8 != 64 {
			aE = b7
			aF = b8
			aG = b4
			aH = b6
			aI = b1
			aJ = D
			aK = i
			aM = E
			aN = H
			aO = G
			aP = C
			C = aE
			e = aF
			D = aG
			i = aH
			E = aI
			F = aJ
			G = aK
			aL = aM
			bV = aN
			bW = aO
			H = aP
			continue
		}
		break
		break
	}
	aR = b7
	aS = 64
	aT = b4
	aU = b6
	aV = b1
	aX = E
	aZ = D
	a0 = i
	a1 = H
	a2 = G
	a3 = C
	I = aR
	f = aS
	J = aT
	K = aU
	L = aV
	aW = aX
	aY = aZ
	N = a0
	b9 = a1
	ca = a2
	O = a3
	for {
		cM = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[20]))))
		a4 = 2
		cN = *(*int32)(unsafe.Add(a, uint32(b+cM<<(uint(a4)%32))))
		cb = int32(uint32(f)>>(uint(a4)%32)) & 1073741820
		cO = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[21])))
		cc = cN + (K ^ (aY ^ L) + ca) + cO
		cd = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[22]))))
		ce = 32
		cf = int32(int64(cc<<(uint(cd)%32))+int64(N)) + int32(uint32(cc)>>(uint(ce-cd)%32))
		cP = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[23])))
		cQ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[24]))))
		cR = *(*int32)(unsafe.Add(a, uint32(b+cQ<<(uint(a4)%32))))
		cg = cP + (cR + (J ^ (aW | (I ^ -1)) + b9))
		ch = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[25]))))
		ci = int32(int64(cg<<(uint(ch)%32))+int64(O)) + int32(uint32(cg)>>(uint(ce-ch)%32))
		cj = 10
		ck = base.I32_rotl(aY, cj)
		cl = base.I32_rotl(aW, cj)
		cm = f + 1
		if cm != 80 {
			aR = cl
			aS = cm
			aT = ci
			aU = ck
			aV = cf
			aX = J
			aZ = L
			a0 = K
			a1 = O
			a2 = N
			a3 = I
			I = aR
			f = aS
			J = aT
			K = aU
			L = aV
			aW = aX
			aY = aZ
			N = a0
			b9 = a1
			ca = a2
			O = a3
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = I + a5
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ck + a6
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = L + a7
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = cf + a8
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = N + a9
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = K + ba
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cl + bb
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = J + bc
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ci + bd
	*(*int32)(unsafe.Add(a, uint32(l0))) = O + be
	base.MemoryFill(m, b, int32(0), int32(64))
	m.G0 = b - -64
	return
}
func Fn2301(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) {
	a := m.M
	var at, au, dG, t, av, dH, u, c, aw, ax, v, ay, az, aA, aB, aC int64
	var aD, dI, w, aE, aF, dJ, x, d, aG, aH, y, aI, aJ, aK, aL, aM int64
	var aN, dK, z, aO, aP, dL, A, e, aQ, aR, B, aS, aT, aU, aV, aW int64
	var aX, dM, C, aY, aZ, dN, D, f, a0, a1, E, a2, a3, a4, a5, a6 int64
	var a7, dO, F, a8, a9, dP, G, g, ba, bb, H, bc, bd, be, bf, bg int64
	var bh, dQ, I, bi, bj, dR, J, h, bk, bl, K, bm, bn, bo, bp, bq int64
	var br, dS, L, bs, bt, dT, N, i, bu, bv, O, bw, bx, by, bz, bA int64
	var bB, dU, P, bC, bD, dV, Q, j, bE, bF, R, bG, bH, bI, bJ, bK int64
	var dW, dX, dY, dZ, bL, bM, bN, bO, bP, bQ, d0, d1, d2, bR, d3, bS int64
	var bT, bU, bV, d4, S, bW, bX, d5, T, k, bY, bZ, U, b0, b1, b2 int64
	var b3, b4, b5, d6, V, b6, b7, d7, W, l, b8, b9, X, ca, cb, cc int64
	var cd, ce, d8, cf, d9, cg, ch, ea, Y, ci, cj, eb, Z, n, ck, cl int64
	var aa, cm, cn, co, cp, cq, cr, ec, ab, cs, ct, ed, ac, o, cu, cv int64
	var ad, cw, cx, cy, cz, cA, ee, cB, ef, cC, cD, eg, ae, cE, cF, eh int64
	var af, p, cG, cH, ag, cI, cJ, cK, cL, cM, cN, ei, ah, cO, cP, ej int64
	var ai, q, cQ, cR, aj, cS, cT, cU, cV, cW, ek, el, ak, al, cX, em int64
	var am, cY, cZ, en, an, r, c0, c1, ao, c2, c3, c4, c5, c6, c7, eo int64
	var ap, c8, c9, ep, aq, s, da, db, ar, dc, dd, de, df, dg, eq, dh int64
	var er, di, dj, dk, dl, dm, dn, do, dp int64
	var es, b, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD int32
	var dE, dF, as int32
	at = 0
	es = m.G0
	b = es - 256
	m.G0 = b
	dq = b + 240
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	dG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	t = au ^ (dG - l4)
	av = *(*int64)(unsafe.Add(a, uint32(l1)))
	dH = *(*int64)(unsafe.Add(a, uint32(l3)))
	u = av ^ (dH + l4)
	c = 32
	aw = int64(uint64(u) >> (uint(c) % 64))
	ax = int64(uint64(t) >> (uint(c) % 64))
	v = 4294967295
	ay = u & v
	az = t & v
	aA = ay * az
	aB = int64(uint64(aA)>>(uint(c)%64)) + ay*ax
	aC = az*aw + aB&v
	*(*int64)(unsafe.Add(a, uint32(dq)+8)) = t*at + at*u + aw*ax + int64(uint64(aB)>>(uint(c)%64)) + int64(uint64(aC)>>(uint(c)%64))
	*(*int64)(unsafe.Add(a, uint32(dq))) = aA&v | aC<<(uint(c)%64)
	dr = b + 224
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	dI = *(*int64)(unsafe.Add(a, uint32(l3)+24))
	w = aD ^ (dI - l4)
	aE = 0
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	dJ = *(*int64)(unsafe.Add(a, uint32(l3)+16))
	x = aF ^ (dJ + l4)
	d = 32
	aG = int64(uint64(x) >> (uint(d) % 64))
	aH = int64(uint64(w) >> (uint(d) % 64))
	y = 4294967295
	aI = x & y
	aJ = w & y
	aK = aI * aJ
	aL = int64(uint64(aK)>>(uint(d)%64)) + aI*aH
	aM = aJ*aG + aL&y
	*(*int64)(unsafe.Add(a, uint32(dr)+8)) = w*aE + aE*x + aG*aH + int64(uint64(aL)>>(uint(d)%64)) + int64(uint64(aM)>>(uint(d)%64))
	*(*int64)(unsafe.Add(a, uint32(dr))) = aK&y | aM<<(uint(d)%64)
	ds = b + 208
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	dK = *(*int64)(unsafe.Add(a, uint32(l3)+40))
	z = aN ^ (dK - l4)
	aO = 0
	aP = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	dL = *(*int64)(unsafe.Add(a, uint32(l3)+32))
	A = aP ^ (dL + l4)
	e = 32
	aQ = int64(uint64(A) >> (uint(e) % 64))
	aR = int64(uint64(z) >> (uint(e) % 64))
	B = 4294967295
	aS = A & B
	aT = z & B
	aU = aS * aT
	aV = int64(uint64(aU)>>(uint(e)%64)) + aS*aR
	aW = aT*aQ + aV&B
	*(*int64)(unsafe.Add(a, uint32(ds)+8)) = z*aO + aO*A + aQ*aR + int64(uint64(aV)>>(uint(e)%64)) + int64(uint64(aW)>>(uint(e)%64))
	*(*int64)(unsafe.Add(a, uint32(ds))) = aU&B | aW<<(uint(e)%64)
	dt = b + 192
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	dM = *(*int64)(unsafe.Add(a, uint32(l3)+56))
	C = aX ^ (dM - l4)
	aY = 0
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	dN = *(*int64)(unsafe.Add(a, uint32(l3)+48))
	D = aZ ^ (dN + l4)
	f = 32
	a0 = int64(uint64(D) >> (uint(f) % 64))
	a1 = int64(uint64(C) >> (uint(f) % 64))
	E = 4294967295
	a2 = D & E
	a3 = C & E
	a4 = a2 * a3
	a5 = int64(uint64(a4)>>(uint(f)%64)) + a2*a1
	a6 = a3*a0 + a5&E
	*(*int64)(unsafe.Add(a, uint32(dt)+8)) = C*aY + aY*D + a0*a1 + int64(uint64(a5)>>(uint(f)%64)) + int64(uint64(a6)>>(uint(f)%64))
	*(*int64)(unsafe.Add(a, uint32(dt))) = a4&E | a6<<(uint(f)%64)
	du = b + 176
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	dO = *(*int64)(unsafe.Add(a, uint32(l3)+72))
	F = a7 ^ (dO - l4)
	a8 = 0
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	dP = *(*int64)(unsafe.Add(a, uint32(l3)+64))
	G = a9 ^ (dP + l4)
	g = 32
	ba = int64(uint64(G) >> (uint(g) % 64))
	bb = int64(uint64(F) >> (uint(g) % 64))
	H = 4294967295
	bc = G & H
	bd = F & H
	be = bc * bd
	bf = int64(uint64(be)>>(uint(g)%64)) + bc*bb
	bg = bd*ba + bf&H
	*(*int64)(unsafe.Add(a, uint32(du)+8)) = F*a8 + a8*G + ba*bb + int64(uint64(bf)>>(uint(g)%64)) + int64(uint64(bg)>>(uint(g)%64))
	*(*int64)(unsafe.Add(a, uint32(du))) = be&H | bg<<(uint(g)%64)
	dv = b + 160
	bh = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	dQ = *(*int64)(unsafe.Add(a, uint32(l3)+88))
	I = bh ^ (dQ - l4)
	bi = 0
	bj = *(*int64)(unsafe.Add(a, uint32(l1)+80))
	dR = *(*int64)(unsafe.Add(a, uint32(l3)+80))
	J = bj ^ (dR + l4)
	h = 32
	bk = int64(uint64(J) >> (uint(h) % 64))
	bl = int64(uint64(I) >> (uint(h) % 64))
	K = 4294967295
	bm = J & K
	bn = I & K
	bo = bm * bn
	bp = int64(uint64(bo)>>(uint(h)%64)) + bm*bl
	bq = bn*bk + bp&K
	*(*int64)(unsafe.Add(a, uint32(dv)+8)) = I*bi + bi*J + bk*bl + int64(uint64(bp)>>(uint(h)%64)) + int64(uint64(bq)>>(uint(h)%64))
	*(*int64)(unsafe.Add(a, uint32(dv))) = bo&K | bq<<(uint(h)%64)
	dw = b + 144
	br = *(*int64)(unsafe.Add(a, uint32(l1)+104))
	dS = *(*int64)(unsafe.Add(a, uint32(l3)+104))
	L = br ^ (dS - l4)
	bs = 0
	bt = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	dT = *(*int64)(unsafe.Add(a, uint32(l3)+96))
	N = bt ^ (dT + l4)
	i = 32
	bu = int64(uint64(N) >> (uint(i) % 64))
	bv = int64(uint64(L) >> (uint(i) % 64))
	O = 4294967295
	bw = N & O
	bx = L & O
	by = bw * bx
	bz = int64(uint64(by)>>(uint(i)%64)) + bw*bv
	bA = bx*bu + bz&O
	*(*int64)(unsafe.Add(a, uint32(dw)+8)) = L*bs + bs*N + bu*bv + int64(uint64(bz)>>(uint(i)%64)) + int64(uint64(bA)>>(uint(i)%64))
	*(*int64)(unsafe.Add(a, uint32(dw))) = by&O | bA<<(uint(i)%64)
	dx = b + 128
	bB = *(*int64)(unsafe.Add(a, uint32(l1)+120))
	dU = *(*int64)(unsafe.Add(a, uint32(l3)+120))
	P = bB ^ (dU - l4)
	bC = 0
	bD = *(*int64)(unsafe.Add(a, uint32(l1)+112))
	dV = *(*int64)(unsafe.Add(a, uint32(l3)+112))
	Q = bD ^ (dV + l4)
	j = 32
	bE = int64(uint64(Q) >> (uint(j) % 64))
	bF = int64(uint64(P) >> (uint(j) % 64))
	R = 4294967295
	bG = Q & R
	bH = P & R
	bI = bG * bH
	bJ = int64(uint64(bI)>>(uint(j)%64)) + bG*bF
	bK = bH*bE + bJ&R
	*(*int64)(unsafe.Add(a, uint32(dx)+8)) = P*bC + bC*Q + bE*bF + int64(uint64(bJ)>>(uint(j)%64)) + int64(uint64(bK)>>(uint(j)%64))
	*(*int64)(unsafe.Add(a, uint32(dx))) = bI&R | bK<<(uint(j)%64)
	dW = *(*int64)(unsafe.Add(a, uint32(b)+136))
	dX = *(*int64)(unsafe.Add(a, uint32(b)+168))
	dY = *(*int64)(unsafe.Add(a, uint32(b)+200))
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+232))
	bL = dW ^ P*Q + (dX ^ I*J + (dY ^ C*D + (au + av ^ (dZ ^ w*x)) ^ (aN + aP)) ^ (a7 + a9)) ^ (br + bt)
	bM = 37
	bN = 1609587791953885689
	bO = (int64(uint64(bL)>>(uint(bM)%64)) ^ bL) * bN
	bP = 32
	bQ = int64(uint64(bO)>>(uint(bP)%64)) ^ bO
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+216))
	bR = base.I64_extend_i32_u(l2)
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	bS = d0 ^ L*N + (d1 ^ F*G + (d2 ^ z*A + (bR*-7046029288634856825 + (d3 ^ t*u) ^ (aD + aF)) ^ (aX + aZ)) ^ (bh + bj)) ^ (bB + bD)
	bT = (int64(uint64(bS)>>(uint(bM)%64)) ^ bS) * bN
	bU = int64(uint64(bT)>>(uint(bP)%64)) ^ bT
	if uint32(l2) < 160 {
		ak = bQ
		al = bU
	} else {
		dy = b + 112
		bV = *(*int64)(unsafe.Add(a, uint32(l1)+136))
		d4 = *(*int64)(unsafe.Add(a, uint32(l3)+11))
		S = bV ^ (d4 - l4)
		bW = 0
		bX = *(*int64)(unsafe.Add(a, uint32(l1)+128))
		d5 = *(*int64)(unsafe.Add(a, uint32(l3)+3))
		T = bX ^ (d5 + l4)
		k = 32
		bY = int64(uint64(T) >> (uint(k) % 64))
		bZ = int64(uint64(S) >> (uint(k) % 64))
		U = 4294967295
		b0 = T & U
		b1 = S & U
		b2 = b0 * b1
		b3 = int64(uint64(b2)>>(uint(k)%64)) + b0*bZ
		b4 = b1*bY + b3&U
		*(*int64)(unsafe.Add(a, uint32(dy)+8)) = S*bW + bW*T + bY*bZ + int64(uint64(b3)>>(uint(k)%64)) + int64(uint64(b4)>>(uint(k)%64))
		*(*int64)(unsafe.Add(a, uint32(dy))) = b2&U | b4<<(uint(k)%64)
		dz = b + 96
		b5 = *(*int64)(unsafe.Add(a, uint32(l1)+152))
		d6 = *(*int64)(unsafe.Add(a, uint32(l3)+27))
		V = b5 ^ (d6 - l4)
		b6 = 0
		b7 = *(*int64)(unsafe.Add(a, uint32(l1)+144))
		d7 = *(*int64)(unsafe.Add(a, uint32(l3)+19))
		W = b7 ^ (d7 + l4)
		l = 32
		b8 = int64(uint64(W) >> (uint(l) % 64))
		b9 = int64(uint64(V) >> (uint(l) % 64))
		X = 4294967295
		ca = W & X
		cb = V & X
		cc = ca * cb
		cd = int64(uint64(cc)>>(uint(l)%64)) + ca*b9
		ce = cb*b8 + cd&X
		*(*int64)(unsafe.Add(a, uint32(dz)+8)) = V*b6 + b6*W + b8*b9 + int64(uint64(cd)>>(uint(l)%64)) + int64(uint64(ce)>>(uint(l)%64))
		*(*int64)(unsafe.Add(a, uint32(dz))) = cc&X | ce<<(uint(l)%64)
		d8 = *(*int64)(unsafe.Add(a, uint32(b)+104))
		cf = d8 ^ V*W + bQ ^ (bV + bX)
		d9 = *(*int64)(unsafe.Add(a, uint32(b)+120))
		cg = d9 ^ S*T + bU ^ (b5 + b7)
		if uint32(l2) < 192 {
			ak = cf
			al = cg
		} else {
			dA = b + 80
			ch = *(*int64)(unsafe.Add(a, uint32(l1)+168))
			ea = *(*int64)(unsafe.Add(a, uint32(l3)+43))
			Y = ch ^ (ea - l4)
			ci = 0
			cj = *(*int64)(unsafe.Add(a, uint32(l1)+160))
			eb = *(*int64)(unsafe.Add(a, uint32(l3)+35))
			Z = cj ^ (eb + l4)
			n = 32
			ck = int64(uint64(Z) >> (uint(n) % 64))
			cl = int64(uint64(Y) >> (uint(n) % 64))
			aa = 4294967295
			cm = Z & aa
			cn = Y & aa
			co = cm * cn
			cp = int64(uint64(co)>>(uint(n)%64)) + cm*cl
			cq = cn*ck + cp&aa
			*(*int64)(unsafe.Add(a, uint32(dA)+8)) = Y*ci + ci*Z + ck*cl + int64(uint64(cp)>>(uint(n)%64)) + int64(uint64(cq)>>(uint(n)%64))
			*(*int64)(unsafe.Add(a, uint32(dA))) = co&aa | cq<<(uint(n)%64)
			dB = b - -64
			cr = *(*int64)(unsafe.Add(a, uint32(l1)+184))
			ec = *(*int64)(unsafe.Add(a, uint32(l3)+59))
			ab = cr ^ (ec - l4)
			cs = 0
			ct = *(*int64)(unsafe.Add(a, uint32(l1)+176))
			ed = *(*int64)(unsafe.Add(a, uint32(l3)+51))
			ac = ct ^ (ed + l4)
			o = 32
			cu = int64(uint64(ac) >> (uint(o) % 64))
			cv = int64(uint64(ab) >> (uint(o) % 64))
			ad = 4294967295
			cw = ac & ad
			cx = ab & ad
			cy = cw * cx
			cz = int64(uint64(cy)>>(uint(o)%64)) + cw*cv
			cA = cx*cu + cz&ad
			*(*int64)(unsafe.Add(a, uint32(dB)+8)) = ab*cs + cs*ac + cu*cv + int64(uint64(cz)>>(uint(o)%64)) + int64(uint64(cA)>>(uint(o)%64))
			*(*int64)(unsafe.Add(a, uint32(dB))) = cy&ad | cA<<(uint(o)%64)
			ee = *(*int64)(unsafe.Add(a, uint32(b)+72))
			cB = ee ^ ab*ac + cf ^ (ch + cj)
			ef = *(*int64)(unsafe.Add(a, uint32(b)+88))
			cC = ef ^ Y*Z + cg ^ (cr + ct)
			if uint32(l2) < 224 {
				ak = cB
				al = cC
			} else {
				dC = b + 48
				cD = *(*int64)(unsafe.Add(a, uint32(l1)+200))
				eg = *(*int64)(unsafe.Add(a, uint32(l3)+75))
				ae = cD ^ (eg - l4)
				cE = 0
				cF = *(*int64)(unsafe.Add(a, uint32(l1)+192))
				eh = *(*int64)(unsafe.Add(a, uint32(l3)+67))
				af = cF ^ (eh + l4)
				p = 32
				cG = int64(uint64(af) >> (uint(p) % 64))
				cH = int64(uint64(ae) >> (uint(p) % 64))
				ag = 4294967295
				cI = af & ag
				cJ = ae & ag
				cK = cI * cJ
				cL = int64(uint64(cK)>>(uint(p)%64)) + cI*cH
				cM = cJ*cG + cL&ag
				*(*int64)(unsafe.Add(a, uint32(dC)+8)) = ae*cE + cE*af + cG*cH + int64(uint64(cL)>>(uint(p)%64)) + int64(uint64(cM)>>(uint(p)%64))
				*(*int64)(unsafe.Add(a, uint32(dC))) = cK&ag | cM<<(uint(p)%64)
				dD = b + 32
				cN = *(*int64)(unsafe.Add(a, uint32(l1)+216))
				ei = *(*int64)(unsafe.Add(a, uint32(l3)+91))
				ah = cN ^ (ei - l4)
				cO = 0
				cP = *(*int64)(unsafe.Add(a, uint32(l1)+208))
				ej = *(*int64)(unsafe.Add(a, uint32(l3)+83))
				ai = cP ^ (ej + l4)
				q = 32
				cQ = int64(uint64(ai) >> (uint(q) % 64))
				cR = int64(uint64(ah) >> (uint(q) % 64))
				aj = 4294967295
				cS = ai & aj
				cT = ah & aj
				cU = cS * cT
				cV = int64(uint64(cU)>>(uint(q)%64)) + cS*cR
				cW = cT*cQ + cV&aj
				*(*int64)(unsafe.Add(a, uint32(dD)+8)) = ah*cO + cO*ai + cQ*cR + int64(uint64(cV)>>(uint(q)%64)) + int64(uint64(cW)>>(uint(q)%64))
				*(*int64)(unsafe.Add(a, uint32(dD))) = cU&aj | cW<<(uint(q)%64)
				ek = *(*int64)(unsafe.Add(a, uint32(b)+40))
				el = *(*int64)(unsafe.Add(a, uint32(b)+56))
				ak = ek ^ ah*ai + cB ^ (cD + cF)
				al = el ^ ae*af + cC ^ (cN + cP)
			}
		}
	}
	dE = 16
	dF = b + dE
	as = l1 + l2
	cX = *(*int64)(unsafe.Add(a, uint32(as-8)))
	em = *(*int64)(unsafe.Add(a, uint32(l3)+111))
	am = cX ^ (em + l4)
	cY = 0
	cZ = *(*int64)(unsafe.Add(a, uint32(as-dE)))
	en = *(*int64)(unsafe.Add(a, uint32(l3)+103))
	an = cZ ^ (en - l4)
	r = 32
	c0 = int64(uint64(an) >> (uint(r) % 64))
	c1 = int64(uint64(am) >> (uint(r) % 64))
	ao = 4294967295
	c2 = an & ao
	c3 = am & ao
	c4 = c2 * c3
	c5 = int64(uint64(c4)>>(uint(r)%64)) + c2*c1
	c6 = c3*c0 + c5&ao
	*(*int64)(unsafe.Add(a, uint32(dF)+8)) = am*cY + cY*an + c0*c1 + int64(uint64(c5)>>(uint(r)%64)) + int64(uint64(c6)>>(uint(r)%64))
	*(*int64)(unsafe.Add(a, uint32(dF))) = c4&ao | c6<<(uint(r)%64)
	c7 = *(*int64)(unsafe.Add(a, uint32(as-24)))
	eo = *(*int64)(unsafe.Add(a, uint32(l3)+127))
	ap = c7 ^ (eo + l4)
	c8 = 0
	c9 = *(*int64)(unsafe.Add(a, uint32(as-32)))
	ep = *(*int64)(unsafe.Add(a, uint32(l3)+119))
	aq = c9 ^ (ep - l4)
	s = 32
	da = int64(uint64(aq) >> (uint(s) % 64))
	db = int64(uint64(ap) >> (uint(s) % 64))
	ar = 4294967295
	dc = aq & ar
	dd = ap & ar
	de = dc * dd
	df = int64(uint64(de)>>(uint(s)%64)) + dc*db
	dg = dd*da + df&ar
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ap*c8 + c8*aq + da*db + int64(uint64(df)>>(uint(s)%64)) + int64(uint64(dg)>>(uint(s)%64))
	*(*int64)(unsafe.Add(a, uint32(b))) = de&ar | dg<<(uint(s)%64)
	eq = *(*int64)(unsafe.Add(a, uint32(b)+8))
	dh = eq ^ ap*aq + ak ^ (cX + cZ)
	er = *(*int64)(unsafe.Add(a, uint32(b)+24))
	di = er ^ am*an + al ^ (c7 + c9)
	dj = dh + di
	dk = 37
	dl = 1609587791953885689
	dm = (int64(uint64(dj)>>(uint(dk)%64)) ^ dj) * dl
	dn = 32
	*(*int64)(unsafe.Add(a, uint32(l0))) = int64(uint64(dm)>>(uint(dn)%64)) ^ dm
	do = di*-7046029288634856825 + (bR-l4)*-4417276706812531889 + dh*-8796714831421723037
	dp = (int64(uint64(do)>>(uint(dk)%64)) ^ do) * dl
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0 - (int64(uint64(dp)>>(uint(dn)%64)) ^ dp)
	m.G0 = b + 256
	return
}
func Fn2347(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var i, ba, b, ar, O, y, P, z, j, A, Q, as, at, bb, c, au int32
	var F, bc, av, t, R, bd, aw, ax, ay, az, S, T, aA, aB, aC, be int32
	var aD, U, bf, aE, G, u, k, aF, aG, aH, aI, r, aJ, aK, aL, aM int32
	var V, B, W, X, bg, Y, bh, bi, bj, Z, aa, aN, ab, ac, bk, aO int32
	var ad, bl, aP, H, v, bm, aQ, aR, bn, bo, aS, aT, e, d, g, f int32
	var h, l, ae, aU, aV, C, af, w, I, bp, ag, ah, aW, aX, bq, br int32
	var ai, aj, bs, aY, ak, bt, aZ, J, n, K, L, bu, bv, al, am, a0 int32
	var D, E, bw, a1, a2, o, a3, s, an, a4, bx, by, ao, a5, bz, x int32
	var p, q, bA, bB, a6, a7, ap, a8, a9, bC, aq, bD, bE, bF, bG, bH int32
	var bI, bJ, bK, N int32
	var bL int64
	_, _, _, _, _, _ = bd, be, bh, bn, bq, bx
	i = 0
	ba = m.G0
	b = ba - 240
	m.G0 = b
	ar = -1
	O = i
	y = i
	P = i
	z = i
	j = i
	A = i
	Q = i
	as = i
m:
	if ar != 1 {
		goto n
	}
	e = O
	d = y
	g = P
	f = z
	h = A
	l = Q
	ae = as
o:
	if ae != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = l1
	aU = 0
	if l2 == aU {
		goto q
	}
	if e <= 0 {
		goto r
	}
	aV = 0
	C = aV
	af = aV
	w = j
	I = e
s:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = l
	bp = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = b + 208
	ag = 0
	ah = base.B2i32(bp != ag) & base.B2i32(ag < I)
	if ah != 0 {
		goto t
	}
	aW = ag
u:
	if ah != 0 {
		goto v
	}
	aX = 0
w:
	bq = Fn27878(m, d, aW, aX, b+196, b+192)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if br == 4 {
		D = C
		E = w
		goto b
	}
	if g <= af {
		goto x
	}
	al = C
	am = w
	a0 = I
y:
	if ah != 0 {
		C = al
		af = af + 1
		w = am
		I = a0
		goto s
	}
	D = al
	E = am
b:
	bw = *(*int32)(unsafe.Add(a, uint32(f)))
	o = D
	a3 = bw
	s = E
	an = aU
z:
	switch a3 - 25 {
	case 0:
		goto A
	default:
	case 3:
		x = 5
		p = o
		q = s
		goto a
	}
	if an != 0 {
		goto B
	}
	if o != 0 {
		goto C
	}
D:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ao == 0 {
		goto E
	}
	a5 = 0
	bz = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	*(*uint8)(unsafe.Add(a, uint32(ao+bz)+16)) = uint8(a5)
	x = a5
	p = o
	q = s
a:
	*(*int32)(unsafe.Add(a, _consts[26])) = h
	if d != 0 {
		goto F
	}
G:
	if p != 0 {
		goto H
	}
I:
	if ae == 0 {
		N = x
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = l
	Fn11862(m)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 240
	return N
d:
	bB = int32(m.ExcTag)
	bL = int64(m.ExcVals[0])
	m.ExcPending = 0
	if bB == 0 {
		goto J
	}
	m.ExcPending = 1
K:
	return 0
n:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = Q
	at = b + 188
	bb = m.G0
	c = bb - 32
	m.G0 = c
	au = -1
	*(*int32)(unsafe.Add(a, uint32(at))) = au
	F = Fn27876(m, 20813664, l5)
	a = m.M
	if F == au {
		goto L
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	*(*int32)(unsafe.Add(a, _consts[14])) = t
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l2
	if l2 == t {
		aE = t
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 24
	R = 8
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = R
	bd = Fn27878(m, F, c+20, c+16, c+12, c+R)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aw == R {
		U = t
		goto i
	}
	ax = 0
	ay = aw
	az = t
M:
	S = int32(uint32(8-ay)>>2) + az
	if ax&1 != 0 {
		U = S
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8
	if T != 0 {
		goto N
	}
	aA = 0
O:
	if T != 0 {
		goto P
	}
	aB = 0
Q:
	aC = 8
	be = Fn27878(m, F, aA, aB, c+12, c+aC)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aD != aC {
		ax = base.B2i32(T == 0)
		ay = aD
		az = S
		goto M
	}
	U = S
i:
	bf = *(*int32)(unsafe.Add(a, _consts[14]))
	switch bf {
	case 0, 1:
		aE = U
		goto h
	default:
	case 25:
		goto R
	case 28:
		G = 5
		goto g
	}
	G = 6
g:
	Fn27880(m, F)
	a = m.M
	u = G
S:
	m.G0 = c + 32
	if u != 0 {
		goto T
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if l3 < 0 {
		goto U
	}
	if uint32(l3) < uint32(k) {
		goto V
	}
	aI = k
W:
	r = aI
X:
	if l4 < 0 {
		goto Y
	}
	if uint32(l4) < uint32(k) {
		goto Z
	}
	aM = k
aa:
	V = aM
ab:
	if uint32(k) < uint32(V+r) {
		goto ac
	}
	B = V
ad:
	if B == 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = u
	ab = Fn27877(m, 20813664)
	a = m.M
	if ab == -1 {
		goto j
	}
	ac = Fn27877(m, l5)
	a = m.M
	if ac == -1 {
		goto j
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[27]))))
	if uint32(bk) < 216 {
		goto af
	}
j:
	*(*int32)(unsafe.Add(a, _consts[14])) = 28
	v = -1
e:
	if v == -1 {
		goto ag
	}
	aR = 0
	*(*int32)(unsafe.Add(a, _consts[14])) = aR
	bn = 25638312
	bo = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = b + 16
	aS = b + 16
	aT = b + 12
	if aT == 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aS))) = aT
	e = B
	d = v
	g = r
	f = 25711524
	h = bo
	l = u
	ae = aR
	goto o
L:
	bc = *(*int32)(unsafe.Add(a, _consts[14]))
	if bc == 28 {
		goto ai
	}
	av = 1
aj:
	u = av
	goto S
ai:
	av = 2
	goto aj
h:
	*(*int32)(unsafe.Add(a, uint32(at))) = aE
	G = 0
	goto g
N:
	aA = c + 20
	goto O
P:
	aB = c + 16
	goto Q
R:
	G = 4
	goto g
T:
	N = u
	goto c
U:
	aF = l3 + k
	aG = 0
	if aG < aF {
		goto ak
	}
	aH = aG
al:
	r = aH
	goto X
ak:
	aH = aF
	goto al
V:
	aI = l3
	goto W
Y:
	aJ = l4 - r + k
	aK = 0
	if aK < aJ {
		goto am
	}
	aL = aK
an:
	V = aL
	goto ab
am:
	aL = aJ
	goto an
Z:
	aM = l4
	goto aa
ac:
	B = k - r
	goto ad
ae:
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	if W == 0 {
		goto ao
	}
	X = *(*int32)(unsafe.Add(a, uint32(W)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(X) < uint32(bg) {
		Z = X
		aa = W
		goto ap
	}
	Y = X
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = u
	bh = Fn11745(m, l0, Y, 0)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)))
	Z = Y
	aa = bj
ap:
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = Z
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(Z+aa)+16)) = uint8(aN)
	N = aN
	goto c
ao:
	Y = 0
	goto aq
af:
	aO = 1
	ad = ab<<(uint(aO)%32) | ac<<16 | aO
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[27]))))
	aP = bl - 202
	if 8 < uint32(aP) {
		goto ar
	}
	if int32(1)<<(uint(aP)%32)&263 == 0 {
		goto as
	}
	H = Fn28044(m, 8)
	a = m.M
	if H == 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = ad
	v = H
	goto e
ar:
	v = ad
	goto e
as:
	v = ad
	goto e
at:
	v = -1
	goto e
ag:
	bm = *(*int32)(unsafe.Add(a, _consts[14]))
	if bm == 28 {
		goto au
	}
	aQ = 1
av:
	N = aQ
	goto c
au:
	aQ = 2
	goto av
ah:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	x = 0
	p = 0
	q = j
	goto a
aw:
	a1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a1 == 28 {
		goto ax
	}
	a2 = 1
ay:
	o = 0
	a3 = a1
	s = n
	an = a2
	goto z
q:
	D = 0
	E = j
	goto b
r:
	D = 0
	E = j
	goto b
t:
	aW = b + 204
	goto u
v:
	aX = b + 200
	goto w
x:
	if C == 0 {
		goto az
	}
	K = C
	L = w
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = l
	bu = Fn2348(m, l0, b+208, 4, K)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto d
	}
	if bu != 0 {
		D = K
		E = L
		goto b
	}
	al = K
	am = L
	a0 = I - 1
	goto y
az:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = l
	ai = Fn27877(m, l5)
	a = m.M
	if ai == -1 {
		goto k
	}
	aj = Fn27877(m, 20813664)
	a = m.M
	if aj == -1 {
		goto k
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[27]))))
	if uint32(bs) < 216 {
		goto aB
	}
k:
	*(*int32)(unsafe.Add(a, _consts[14])) = 28
	n = -1
f:
	if n == -1 {
		goto aw
	}
	K = n
	L = n
	goto aA
aB:
	aY = 1
	ak = ai<<(uint(aY)%32) | aj<<16 | aY
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[27]))))
	aZ = bt - 202
	if 8 < uint32(aZ) {
		goto aC
	}
	if int32(1)<<(uint(aZ)%32)&263 == 0 {
		goto aD
	}
	J = Fn28044(m, 8)
	a = m.M
	if J == 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(J))) = ak
	n = J
	goto f
aC:
	n = ak
	goto f
aD:
	n = ak
	goto f
aE:
	n = -1
	goto f
ax:
	a2 = 2
	goto ay
A:
	x = 4
	p = o
	q = s
	goto a
B:
	x = an
	p = o
	q = s
	goto a
C:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = l
	a4 = 0
	bx = Fn2348(m, l0, a4, a4, o)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto d
	}
	goto D
E:
	x = 0
	p = o
	q = s
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = l
	if d&1 == 0 {
		goto aF
	}
aG:
	goto G
aF:
	Fn28045(m, d)
	a = m.M
	goto aG
H:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = l
	if p&1 == 0 {
		goto aH
	}
aI:
	goto I
aH:
	Fn28045(m, p)
	a = m.M
	goto aI
J:
	a6 = int32(bL)
	m.G0 = b
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+4)))
	ap = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = b + 12
	a9 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if a9 == 0 {
		goto l
	}
	if a8 == 0 {
		goto l
	}
	bC = *(*int32)(unsafe.Add(a, uint32(ap)))
	if bC == a8 {
		goto aJ
	}
	aq = 0
aK:
	if aq != 0 {
		goto aL
	}
	Fn12165(m, ap, a7)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	aq = a9
	goto aK
aL:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+236))
	bE = *(*int32)(unsafe.Add(a, uint32(b)+232))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+228))
	bG = *(*int32)(unsafe.Add(a, uint32(b)+224))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+220))
	bI = *(*int32)(unsafe.Add(a, uint32(b)+216))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+212))
	ar = aq
	O = bF
	y = bG
	P = bE
	z = bH
	j = bJ
	A = bI
	Q = bD
	as = a7
	goto m
}
func Fn2532(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, aC, b, r, aD, s, aE, aF, E, F, aG, t, u, c, aH, aI int32
	var G, aJ, aK, aL, v, H, I, aM, J, aN, aO, w, n, aP, K, L int32
	var aQ, N, x, O, aR, aS, h, i, j, P, Q, R, S, aT, T, U int32
	var e, y, V, z, W, X, aU, Y, A, o, Z, aa, ab, ac, ad, ae int32
	var p, af, ag, ah, ai, aj, ak, al, aV, k, l, aW, am, aX, B, aY int32
	var an, aZ, ao, a0, d, a1, a2, a3, a4, a5, a6, a7, ap, aq, C, ar int32
	var a8, as, at, a9, ba, bb, bc, g, D, bd, be, au, bf, av, bg, bh int32
	var bi, bj, aw, bk, bl, bm, bn, bo, bp, ax, ay, az, bq, br, aA, bs int32
	var bt, bu, bv, bw, bx, by, bz, q, bA, bB, bC, bD, aB, bE, bF, bG int32
	var bH, bI int32
	_, _ = a6, bn
	f = 0
	aC = m.G0
	b = aC - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(r-5) <= 4294967292 {
		goto n
	}
	s = l0 + 48
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aE == 6 {
		goto o
	}
	E = 1
	F = Fn9547(m, s, E)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if F != 0 {
		t = F
		goto e
	}
	h = s
	i = E
	j = 4
c:
	P = h
	Q = i
	R = j
	S = 9
p:
	Fn9530(m, S, Q, 0, R, P)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
f:
	y = t + 16
	V = 0
	if c == V {
		goto q
	}
	z = V
r:
	W = y + z
	X = int32(*(*int8)(unsafe.Add(a, uint32(W))))
	if X < 0 {
		goto g
	}
	if X == 13 {
		goto s
	}
t:
	Y = z + 1
	if c != Y {
		z = Y
		goto r
	}
	A = c
h:
	if 0 <= A {
		goto u
	}
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	Fn2368(m, b+28, b+24, y, c, b+12)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < an {
		goto v
	}
	d = Fn2546(m, b+12)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < a2 {
		goto w
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn26087(m, d, a3, a4, b+12)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if e < 0 {
		goto x
	}
	if e == 0 {
		goto y
	}
	ap = 1872
	aq = -1
z:
	C = e
A:
	ar = m.T0[ap].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if ar != -1 {
		goto B
	}
	if 0 < C {
		goto C
	}
	Fn26091(m, d)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
y:
	g = 0
D:
	D = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if c <= D {
		goto E
	}
	if D == 0 {
		goto F
	}
	if 0 <= D {
		goto G
	}
	bn = Fn26092(m, d)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bp == 0 {
		goto H
	}
	ax = 1871
	ay = 1
i:
	az = m.T0[ax].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if az == -1 {
		goto I
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aA = br + ay
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aA
	if aA != 0 {
		goto i
	}
	Fn23998(m, d)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	q = az
j:
	if q < g {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	bD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aB = Fn2370(m, bD+g<<1, q-g, b+12)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn9443(m, bF)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if aB == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = aB
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	e = U
	goto f
d:
	T = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if w == 0 {
		e = T
		goto f
	}
	U = T
	goto k
n:
	Fn9529(m, 2, 4)
	a = m.M
	aD = m.ExcPending
	if aD == 0 {
		P = f
		Q = f
		R = f
		S = 1
		goto p
	}
a:
	return
e:
	u = l0 - -64
	c = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aH == 4 {
		goto L
	}
	G = 2
	aJ = Fn9553(m, u, b+20, G)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != 0 {
		goto l
	}
	h = u
	i = G
	j = f
	goto c
o:
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	t = aF
	goto e
l:
	if r == 2 {
		goto M
	}
	v = l0 + 80
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if H != 4 {
		goto N
	}
	aM = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aM
	w = 0
m:
	if r != 4 {
		goto d
	}
	n = l0 + 96
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if aP != 6 {
		goto O
	}
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	if N == 0 {
		goto d
	}
	x = N
P:
	O = 16
	aR = *(*int32)(unsafe.Add(a, uint32(x)+12))
	aS = Fn28022(m, x+O)
	a = m.M
	if aR == aS {
		goto d
	}
	h = n
	i = 4
	j = O
	goto c
L:
	aI = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aI
	goto l
M:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	U = aL
	goto k
Q:
	J = 3
	aN = Fn9553(m, v, b+16, J)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN == 0 {
		h = v
		i = J
		j = I
		goto c
	}
	w = 0
	goto m
N:
	I = 1
	if H != I {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	w = 1
	goto m
O:
	K = 4
	L = Fn9547(m, n, K)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if L != 0 {
		x = L
		goto P
	}
	h = n
	i = K
	j = 16
	goto c
q:
	A = c
	goto h
g:
	A = -1
	goto h
s:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(W+1))))
	if aU == 10 {
		goto g
	}
	goto t
u:
	o = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Z = b + 24
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	if aa <= c {
		goto R
	}
S:
	al = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if al == 0 {
		goto T
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+28))
	l = Fn9490(m, k&-8+24)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	am = l + 16
	if k != 0 {
		goto U
	}
V:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(k+am))) = uint8(aX)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	goto b
R:
	if e < 0 {
		goto W
	}
	if uint32(e) < uint32(c) {
		goto X
	}
	ae = c
Y:
	p = ae
Z:
	if o < 0 {
		goto aa
	}
	ai = c - p
	if o < ai {
		goto ab
	}
	aj = ai
ac:
	ak = aj
ad:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = ak
	*(*int32)(unsafe.Add(a, uint32(Z))) = p + y
	goto S
W:
	ab = e + c
	ac = 0
	if ac < ab {
		goto ae
	}
	ad = ac
af:
	p = ad
	goto Z
ae:
	ad = ab
	goto af
X:
	ae = e
	goto Y
aa:
	af = c + o - p
	ag = 0
	if ag < af {
		goto ag
	}
	ah = ag
ah:
	ak = ah
	goto ad
ag:
	ah = af
	goto ah
ab:
	aj = o
	goto ac
T:
	Fn2381(m, 1, 8517227)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
U:
	base.MemoryCopy(m, am, al, k)
	goto V
v:
	*(*int32)(unsafe.Add(a, _consts[28])) = an
	Fn2377(m, 0, 9174582)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ao != 0 {
		goto ai
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
ai:
	Fn9443(m, ao)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto aj
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
x:
	a6 = Fn26092(m, d)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	ap = 1871
	aq = 1
	goto z
B:
	as = C + aq
	if as != 0 {
		C = as
		goto A
	}
	g = ar
	goto D
C:
	at = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if at != 0 {
		goto ak
	}
al:
	Fn23998(m, d)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	bb = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bb
	goto b
ak:
	Fn9443(m, at)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto al
E:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	bd = *(*int32)(unsafe.Add(a, uint32(b)+28))
	be = *(*int32)(unsafe.Add(a, uint32(b)+24))
	au = Fn2370(m, bd+g<<1, be-g, b+12)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if av != 0 {
		goto am
	}
an:
	Fn23998(m, d)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if au == 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = au
	goto b
am:
	Fn9443(m, av)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto an
ao:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[28])) = bi
	Fn2377(m, 0, 9165493)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
F:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aw != 0 {
		goto ap
	}
aq:
	Fn23998(m, d)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	bm = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bm
	goto b
ap:
	Fn9443(m, aw)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto aq
H:
	Fn23998(m, d)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	q = 0
	goto j
G:
	ax = 1872
	ay = -1
	goto i
I:
	Fn23998(m, d)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if !(bu < 0) {
		by = *(*int32)(unsafe.Add(a, uint32(b)+24))
		q = by
		goto j
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn9443(m, bv)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	bx = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bx
	goto b
J:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn9443(m, bA)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	bC = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bC
	goto b
K:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[28])) = bH
	Fn2377(m, 0, 9165493)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn3406(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aK, aL, b, C, ab, D, ac, ad, i, E, ae, q, aM, af, aN, ag int32
	var F, aO, ah, G, ai, aj, j, H, ak, r, aP, al, aQ, I, am, s int32
	var f, t, k, l, J, an, u, aR, ao, aS, K, ap, n, L, aq, v int32
	var aT, ar, aU, N, as, at, w, au, O, aV, av, aw, ax, P, ay, o int32
	var Q, az, x, aW, aA, aX, R, aB, g, aY, d, aZ, a0, aC, a1, a2 int32
	var a3, S, a4, a5, a6, aD, a7, a8, T, a9, ba, e, bb, aE, U, aF int32
	var y, bc, z, bd, be, bf, bg, A, V, bh, W, X, aG, Y, p, Z int32
	var aH, B, bi, aI, bj, aa, aJ, c, bk int32
	var h int64
	_ = aV
	aK = m.G0
	m.G0 = aK - 32
	aL = m.G0
	if aL < 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = l1
	if l1 == l2 {
		goto f
	}
	b = l1
g:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch C {
	case 0:
		goto h
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		A = b
		goto c
	case 13:
		goto i
	default:
	}
	if C != 38 {
		goto j
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ai = b + 1
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	j = ai - aj
	if uint32(ah) < uint32(G+j) {
		goto k
	}
	I = G
	am = aj
l:
	if j != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 2549
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2551
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = j + I
	c = ai
a:
	bk = m.G0
	m.G0 = bk + 32
	return c
e:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
f:
	W = l1
	X = l1
v:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	p = W - X
	if uint32(aG) < uint32(Y+p) {
		goto w
	}
	aa = Y
	aJ = X
x:
	if p != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = p + aa
	c = W
	goto a
A:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	W = V
	X = bh
	goto v
c:
	V = A + 1
	if V != l2 {
		b = V
		goto g
	}
	goto A
h:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	o = b - ay
	if uint32(ax) < uint32(P+o) {
		goto B
	}
	R = P
	aB = ay
C:
	if o != 0 {
		goto D
	}
E:
	g = o + R
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = g
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if aY == 1 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = b + 1
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(aE) < uint32(g+3) {
		goto G
	}
	z = g
H:
	bd = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	*(*uint8)(unsafe.Add(a, uint32(z)+2)) = uint8(bd)
	be = int32(*(*uint16)(unsafe.Add(a, _consts[31])))
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(be)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = z + 3
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3119(m, bf, b, 45)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	A = b
	goto c
i:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	k = b + 1
	if uint32(l2) <= uint32(k) {
		goto I
	}
	n = k - t
	if uint32(s) < uint32(f+n) {
		goto J
	}
	N = f
	as = t
K:
	if n != 0 {
		goto L
	}
M:
	at = N + n
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = at
	w = 10
	*(*uint8)(unsafe.Add(a, uint32(at-1))) = uint8(w)
	au = b + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = au
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	aV = base.B2i32(O == w)
	if O == w {
		goto N
	}
	av = k
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = av
	if O == w {
		goto P
	}
	aw = b
Q:
	A = aw
	goto c
j:
	if C != 60 {
		A = b
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ac = b + 1
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	i = ac - ad
	if uint32(ab) < uint32(D+i) {
		goto R
	}
	ag = ad
	F = D
S:
	if i != 0 {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = i + F
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2550
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = b
	c = ac
	goto a
R:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ae = i + ab - E + 4096
	q = Fn3535(m, E, ae)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = q
	if q == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = q + ae
	af = q + (D - E)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = af
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	ag = aN
	F = af
	goto S
b:
	return 0
T:
	base.MemoryCopy(m, F, ag, i)
	goto U
k:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ak = j + ah - H + 4096
	r = Fn3535(m, H, ak)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = r
	if r == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = ak + r
	al = r + (G - H)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = al
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	I = al
	am = aQ
	goto l
m:
	base.MemoryCopy(m, I, am, j)
	goto n
I:
	l = b - t
	if uint32(s) < uint32(f+l) {
		goto V
	}
	K = f
	ap = t
W:
	if l != 0 {
		goto X
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 2549
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2521
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = l + K
	c = k
	goto a
V:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	an = l + s - J + 4096
	u = Fn3535(m, J, an)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = u
	if u == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = u + an
	ao = u + (f - J)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ao
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	K = ao
	ap = aS
	goto W
X:
	base.MemoryCopy(m, K, ap, l)
	goto Y
J:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aq = n + s - L + 4096
	v = Fn3535(m, L, aq)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = v
	if v == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = v + aq
	ar = v + (f - L)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ar
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	N = ar
	as = aU
	goto K
L:
	base.MemoryCopy(m, N, as, n)
	goto M
N:
	av = au
	goto O
P:
	aw = k
	goto Q
B:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	az = o + ax - Q + 4096
	x = Fn3535(m, Q, az)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = x
	if x == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = az + x
	aA = x + (P - Q)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aA
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	R = aA
	aB = aX
	goto C
D:
	base.MemoryCopy(m, R, aB, o)
	goto E
F:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if aZ != 0 {
		goto Z
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 2
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = g
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aC
	if g == aC {
		e = d
		goto d
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if a1&16 == 0 {
		goto ab
	}
	S = d
ac:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(S)+44)))
	if a4&1 != 0 {
		goto ad
	}
	aD = S
ae:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	T = m.T0[a8].(func(*base.Module, int32, int32, int32) int32)(m, l0, aD, a7)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = T
	if T != 0 {
		e = T
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if ba != 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	c = l2
	goto a
Z:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a0
	goto aa
d:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(e))) = h
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bb
	c = l2
	goto a
ab:
	Fn3370(m, l0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	S = a3
	goto ac
ad:
	Fn3371(m, l0)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aD = a6
	goto ae
af:
	c = l2
	goto a
G:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aF = aE - U + 4099
	y = Fn3535(m, U, aF)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = y
	if y == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = aF + y
	z = y + (g - U)
	goto H
w:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aH = p + aG - Z + 4096
	B = Fn3535(m, Z, aH)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = B
	if B == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = aH + B
	aI = B + (Y - Z)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aI
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aa = aI
	aJ = bj
	goto x
y:
	base.MemoryCopy(m, aa, aJ, p)
	goto z
}
func Fn3424(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aL, aM, b, aa, ab, C, ac, ad, h, D, ae, p, aN, af, aO, E int32
	var ag, ah, F, ai, aj, i, G, ak, q, aP, al, aQ, H, am, r, e int32
	var s, j, k, I, an, t, aR, ao, aS, J, ap, l, K, aq, u, aT int32
	var ar, aU, L, as, at, v, au, N, aV, av, aw, ax, O, ay, n, P int32
	var az, w, aW, aA, aX, aB, Q, x, aY, aZ, a0, a1, f, aC, aD, a2 int32
	var a3, a4, a5, R, a6, a7, a8, aE, a9, ba, S, bb, bc, d, bd, aF int32
	var T, aG, y, be, z, bf, bg, bh, bi, A, U, bj, V, W, aH, X int32
	var o, Y, aI, B, bk, aJ, bl, Z, aK, c, bm int32
	var g int64
	_ = aV
	aL = m.G0
	m.G0 = aL - 32
	aM = m.G0
	if aM < 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = l1
	if l1 == l2 {
		goto f
	}
	b = l1
g:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch aa {
	case 0:
		goto h
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		A = b
		goto c
	case 13:
		goto i
	default:
	}
	switch aa - 45 {
	case 0:
		goto j
	default:
		A = b
	case 15:
		goto k
	}
c:
	U = A + 1
	if U != l2 {
		b = U
		goto g
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	V = U
	W = bj
l:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	o = V - W
	if uint32(aH) < uint32(X+o) {
		goto m
	}
	Z = X
	aK = W
n:
	if o != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = o + Z
	c = V
a:
	bm = m.G0
	m.G0 = bm + 32
	return c
e:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
f:
	V = l1
	W = l1
	goto l
h:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	n = b - ay
	if uint32(ax) < uint32(O+n) {
		goto x
	}
	aB = ay
	Q = O
y:
	if n != 0 {
		goto z
	}
A:
	x = n + Q
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = x
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if aY == 1 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = b + 1
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(aF) < uint32(x+3) {
		goto C
	}
	z = x
D:
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	*(*uint8)(unsafe.Add(a, uint32(z)+2)) = uint8(bf)
	bg = int32(*(*uint16)(unsafe.Add(a, _consts[31])))
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(bg)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = z + 3
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3119(m, bh, b, 45)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	A = b
	goto c
i:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	j = b + 1
	if uint32(l2) <= uint32(j) {
		goto E
	}
	l = j - s
	if uint32(r) < uint32(e+l) {
		goto F
	}
	L = e
	as = s
G:
	if l != 0 {
		goto H
	}
I:
	at = L + l
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = at
	v = 10
	*(*uint8)(unsafe.Add(a, uint32(at-1))) = uint8(v)
	au = b + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = au
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	aV = base.B2i32(N == v)
	if N == v {
		goto J
	}
	av = j
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = av
	if N == v {
		goto L
	}
	aw = b
M:
	A = aw
	goto c
k:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ai = b + 1
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	i = ai - aj
	if uint32(ah) < uint32(F+i) {
		goto N
	}
	H = F
	am = aj
O:
	if i != 0 {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2569
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = i + H
	c = ai
	goto a
j:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ac = b + 1
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	h = ac - ad
	if uint32(ab) < uint32(C+h) {
		goto R
	}
	E = C
	ag = ad
S:
	if h != 0 {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2568
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = h + E
	c = ac
	goto a
R:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ae = h + ab - D + 4096
	p = Fn3535(m, D, ae)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = p
	if p == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = p + ae
	af = p + (C - D)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = af
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	E = af
	ag = aO
	goto S
b:
	return 0
T:
	base.MemoryCopy(m, E, ag, h)
	goto U
N:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ak = i + ah - G + 4096
	q = Fn3535(m, G, ak)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = q
	if q == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = q + ak
	al = q + (F - G)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = al
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	H = al
	am = aQ
	goto O
P:
	base.MemoryCopy(m, H, am, i)
	goto Q
E:
	k = b - s
	if uint32(r) < uint32(e+k) {
		goto V
	}
	J = e
	ap = s
W:
	if k != 0 {
		goto X
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 2567
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2521
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = k + J
	c = j
	goto a
V:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	an = k + r - I + 4096
	t = Fn3535(m, I, an)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = t
	if t == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = t + an
	ao = t + (e - I)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ao
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	J = ao
	ap = aS
	goto W
X:
	base.MemoryCopy(m, J, ap, k)
	goto Y
F:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aq = l + r - K + 4096
	u = Fn3535(m, K, aq)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = u
	if u == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = u + aq
	ar = u + (e - K)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ar
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	L = ar
	as = aU
	goto G
H:
	base.MemoryCopy(m, L, as, l)
	goto I
J:
	av = au
	goto K
L:
	aw = j
	goto M
x:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	az = n + ax - P + 4096
	w = Fn3535(m, P, az)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = w
	if w == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = w + az
	aA = w + (O - P)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aA
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aB = aX
	Q = aA
	goto y
z:
	base.MemoryCopy(m, Q, aB, n)
	goto A
B:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	Fn3119(m, aZ, a0, 15)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = 2
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aD
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = a2
	if aC == aD {
		d = f
		goto d
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if a3&16 == 0 {
		goto Z
	}
	R = f
aa:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(R)+44)))
	if a6&1 != 0 {
		goto ab
	}
	aE = R
ac:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	S = m.T0[ba].(func(*base.Module, int32, int32, int32) int32)(m, l0, aE, a9)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = S
	if S != 0 {
		d = S
		goto d
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if bc != 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	c = l2
	goto a
d:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(d))) = g
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bd
	c = l2
	goto a
Z:
	Fn3370(m, l0)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	R = a5
	goto aa
ab:
	Fn3371(m, l0)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aE = a8
	goto ac
ad:
	c = l2
	goto a
C:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aG = aF - T + 4099
	y = Fn3535(m, T, aG)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = y
	if y == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = aG + y
	z = y + (x - T)
	goto D
m:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aI = o + aH - Y + 4096
	B = Fn3535(m, Y, aI)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = B
	if B == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = aI + B
	aJ = B + (X - Y)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aJ
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	Z = aJ
	aK = bl
	goto n
o:
	base.MemoryCopy(m, Z, aK, o)
	goto p
}
func Fn4882(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aX, b, aY, d, X, aZ, l, n, o, Y, Z, aa, p, ab, q, r int32
	var a0, a1, s, t, u, ac, ad, ae, v, af, w, a2, ag, a3, a4, ah int32
	var ai, a5, a6, aj, a7, a8, a9, ba, bb, bc, x, y, bd, be, z, A int32
	var B, ak, al, am, C, an, D, ao, bf, ap, aq, bg, g, j, bh, E int32
	var F, G, ar, as, at, H, au, I, bi, bj, bk, bl, bm, J, bn, bo int32
	var av, bp, bq, aw, e, K, br, bs, L, N, O, ax, ay, az, P, aA int32
	var Q, aB, bt, aC, bu, bv, aD, aE, bw, bx, by, bz, bA, bB, bC, bD int32
	var bE, bF, aF, f, bG, bH, bI, bJ, aG, R, S, T, aH, aI, aJ, U int32
	var aK, V, aL, bK, aM, aN, bL, bM, aO, bN, aP, aQ, k, bO, W, h int32
	var bP, aR, aS, bQ, aT, aU, i, bR, bS, bT, bU, bV, aV, aW, bW, c int32
	var bX, bY, bZ int64
	_, _, _, _, _, _, _, _, _ = a3, a9, bb, bi, bu, bA, bC, bL, bS
	aX = m.G0
	b = aX - 80
	m.G0 = b
	Fn4834(m)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	if l4 != 0 {
		goto s
	}
t:
	d = *(*int32)(unsafe.Add(a, _consts[32]))
	if d == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, _consts[33]))
	aZ = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if aZ != l1 {
		goto c
	}
	l = 0
	if l1 == l {
		q = l
		goto e
	}
	n = X + 16
	o = l0
	Y = l1
u:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if Z == aa {
		goto v
	}
	q = Z - aa
e:
	if q != 0 {
		goto c
	}
	if l2 == 0 {
		c = d
		goto a
	}
	if l3 == 0 {
		c = d
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+228)))
	if a0&1 == 0 {
		goto w
	}
	if r == 0 {
		goto f
	}
	ah = r
x:
	ai = 25547412
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a6 = Fn11258(m, ai, a5, ah)
	a = m.M
	if a6 == 0 {
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, _consts[32]))
	a7 = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	a9 = Fn11318(m, ai, a7, a8)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bb = Fn11298(m, 25547412, l2, l3, b - -64)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = l2
	*(*int32)(unsafe.Add(a, _consts[35])) = l3
	c = d
a:
	m.G0 = b + 80
	return c
b:
	return 0
s:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	goto t
c:
	x = 0
	y = base.B2i32(l2 != x) & base.B2i32(l3 != x)
	if y == x {
		goto d
	}
	if d == 0 {
		goto g
	}
	bd = *(*int32)(unsafe.Add(a, _consts[35]))
	if l3 != bd {
		goto g
	}
	be = *(*int32)(unsafe.Add(a, _consts[34]))
	z = 0
	if l3 == z {
		D = z
		goto h
	}
	A = l2
	B = be
	ak = l3
y:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if al == am {
		goto z
	}
	D = al - am
h:
	if D == 0 {
		g = d
		goto A
	}
g:
	ao = Fn11258(m, 25547412, l2, l3)
	a = m.M
	if ao == 0 {
		goto B
	}
	aq = ao
C:
	bg = *(*int32)(unsafe.Add(a, uint32(aq)))
	g = bg
A:
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	bh = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if l1 == bh {
		goto D
	}
E:
	if l4 != 0 {
		goto F
	}
G:
	bk = *(*int32)(unsafe.Add(a, uint32(g)+176))
	if bk != 0 {
		goto H
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(g)+229)))
	if bl&1 != 0 {
		goto I
	}
	bm = *(*int32)(unsafe.Add(a, uint32(g)))
	J = 0
	bn = Fn11316(m, 25547364, bm)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto b
	}
	if bn != 0 {
		c = J
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[34])) = 0
	av = 0
	*(*int32)(unsafe.Add(a, _consts[33])) = av
	if l4 == av {
		c = J
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l4)))
	Fn9443(m, bp)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	c = J
	goto a
v:
	p = 1
	ab = Y - p
	if ab != 0 {
		n = n + p
		o = o + p
		Y = ab
		goto u
	}
	q = l
	goto e
w:
	if r == l3 {
		goto J
	}
K:
	if l4 == 0 {
		goto L
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a2 + 16
	ag = 0
	a3 = Fn11852(m, l4, ag, 9280433, b+48)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	c = ag
	goto a
J:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	s = 0
	if l3 == s {
		w = s
		goto i
	}
	t = a1
	u = l2
	ac = l3
M:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if ad == ae {
		goto N
	}
	w = ad - ae
i:
	if w == 0 {
		ah = l3
		goto x
	}
	goto K
N:
	v = 1
	af = ac - v
	if af != 0 {
		t = t + v
		u = u + v
		ac = af
		goto M
	}
	w = s
	goto i
L:
	c = 0
	goto a
d:
	if l0 == 0 {
		goto O
	}
	if l1 == 0 {
		goto P
	}
	aw = Fn11258(m, 25547364, l0, l1)
	a = m.M
	if aw != 0 {
		goto Q
	}
	bF = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	if bF != 1 {
		goto j
	}
	aF = Fn11258(m, 25547688, l0, l1)
	a = m.M
	if aF == 0 {
		goto j
	}
	f = *(*int32)(unsafe.Add(a, uint32(aF)))
	if l3 == 0 {
		goto k
	}
	if l2 == 0 {
		goto k
	}
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(f)+228)))
	if bG&1 == 0 {
		goto R
	}
k:
	bH = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aV = bH
	aW = bI
S:
	*(*int32)(unsafe.Add(a, _consts[32])) = f
	*(*int32)(unsafe.Add(a, _consts[34])) = aW
	*(*int32)(unsafe.Add(a, _consts[35])) = aV
	bW = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, _consts[33])) = bW
	c = f
	goto a
z:
	C = 1
	an = ak - C
	if an != 0 {
		A = A + C
		B = B + C
		ak = an
		goto y
	}
	D = z
	goto h
B:
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	if bf != 1 {
		goto d
	}
	ap = Fn11258(m, 25547644, l2, l3)
	a = m.M
	if ap == 0 {
		goto d
	}
	aq = ap
	goto C
T:
	*(*int32)(unsafe.Add(a, _consts[34])) = l2
	*(*int32)(unsafe.Add(a, _consts[33])) = j
	*(*int32)(unsafe.Add(a, _consts[32])) = g
	*(*int32)(unsafe.Add(a, _consts[35])) = l3
	c = g
	goto a
D:
	E = 0
	if l1 == E {
		I = E
		goto l
	}
	F = j + 16
	G = l0
	ar = l1
U:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if as == at {
		goto V
	}
	I = as - at
l:
	if I == 0 {
		goto T
	}
	goto E
V:
	H = 1
	au = ar - H
	if au != 0 {
		F = F + H
		G = G + H
		ar = au
		goto U
	}
	I = E
	goto l
F:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 16
	bi = Fn11852(m, l4, 0, 9280433, b)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
	goto G
H:
	c = 0
	goto a
I:
	c = 0
	goto a
O:
	c = 0
	goto a
P:
	c = 0
	goto a
Q:
	e = *(*int32)(unsafe.Add(a, uint32(aw)))
	if y != 0 {
		goto W
	}
X:
	*(*int32)(unsafe.Add(a, _consts[32])) = e
	bE = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, _consts[33])) = bE
	bX = *(*int64)(unsafe.Add(a, uint32(e)+12))
	*(*int64)(unsafe.Add(a, _consts[35])) = base.I64_rotl(bX, int64(32))
	c = e
	goto a
W:
	K = *(*int32)(unsafe.Add(a, uint32(e)+16))
	br = int32(*(*uint16)(unsafe.Add(a, uint32(e)+228)))
	if br&1 == 0 {
		goto Y
	}
	if K == 0 {
		goto m
	}
	aD = K
Z:
	aE = 25547412
	bw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bx = Fn11258(m, aE, bw, aD)
	a = m.M
	if bx == 0 {
		goto m
	}
	by = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bA = Fn11318(m, aE, by, bz)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto b
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	bC = Fn11298(m, 25547412, l2, l3, b - -64)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto b
	}
	goto X
Y:
	if l3 == K {
		goto aa
	}
ab:
	aB = 0
	if l4 == aB {
		c = aB
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bt + 16
	aC = 0
	bu = Fn11852(m, l4, aC, 9280433, b+32)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto b
	}
	c = aC
	goto a
aa:
	bs = *(*int32)(unsafe.Add(a, uint32(e)+12))
	L = 0
	if l3 == L {
		Q = L
		goto n
	}
	N = bs
	O = l2
	ax = l3
ac:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if ay == az {
		goto ad
	}
	Q = ay - az
n:
	if Q == 0 {
		aD = l3
		goto Z
	}
	goto ab
ad:
	P = 1
	aA = ax - P
	if aA != 0 {
		N = N + P
		O = O + P
		ax = aA
		goto ac
	}
	Q = L
	goto n
j:
	aO = Fn11258(m, 25547412, l0, l1)
	a = m.M
	if aO == 0 {
		goto ae
	}
	aQ = aO
af:
	k = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, _consts[32])) = k
	bO = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, _consts[33])) = bO
	bY = *(*int64)(unsafe.Add(a, uint32(k)+12))
	*(*int64)(unsafe.Add(a, _consts[35])) = base.I64_rotl(bY, int64(32))
	c = k
	goto a
R:
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if bJ == l3 {
		goto ag
	}
ah:
	aL = 0
	if l4 == aL {
		c = aL
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	aM = 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bK + aM
	aN = 0
	bL = Fn11852(m, l4, aN, 9280433, b+aM)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto b
	}
	c = aN
	goto a
ag:
	aG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	R = 0
	if l3 == R {
		V = R
		goto o
	}
	S = aG
	T = l2
	aH = l3
ai:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if aI == aJ {
		goto aj
	}
	V = aI - aJ
o:
	if V == 0 {
		aV = l3
		aW = aG
		goto S
	}
	goto ah
aj:
	U = 1
	aK = aH - U
	if aK != 0 {
		S = S + U
		T = T + U
		aH = aK
		goto ai
	}
	V = R
	goto o
p:
	W = 0
	h = Fn8910(m, l0, W)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto b
	}
	if h == 0 {
		c = W
		goto a
	}
	aR = Fn28022(m, h)
	a = m.M
	aS = Fn11258(m, 25547364, h, aR)
	a = m.M
	if aS == 0 {
		goto ak
	}
	aU = aS
al:
	i = *(*int32)(unsafe.Add(a, uint32(aU)))
	Fn9443(m, h)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto b
	}
	if y != 0 {
		goto am
	}
q:
	*(*int32)(unsafe.Add(a, _consts[32])) = i
	bU = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, _consts[33])) = bU
	bZ = *(*int64)(unsafe.Add(a, uint32(i)+12))
	*(*int64)(unsafe.Add(a, _consts[35])) = base.I64_rotl(bZ, int64(32))
	c = i
	goto a
ae:
	bN = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	if bN != 1 {
		goto p
	}
	aP = Fn11258(m, 25547644, l0, l1)
	a = m.M
	if aP == 0 {
		goto p
	}
	aQ = aP
	goto af
r:
	Fn9443(m, h)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto b
	}
	c = W
	goto a
ak:
	bQ = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	if bQ != 1 {
		goto r
	}
	aT = Fn11258(m, 25547688, h, aR)
	a = m.M
	if aT == 0 {
		goto r
	}
	aU = aT
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	bS = Fn11298(m, 25547412, l2, l3, b - -64)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto b
	}
	goto q
	goto q
}
func Fn5631(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, aK, f, aL, U, V, aM, u, W, X, Y, aN, E, k, aO, Z int32
	var aP, l, n, aQ, aa, aR, aS, c, ab, o, aT, aU, ac, aV, p, aW int32
	var ad, ae, aX, aY, aZ, q, a0, a1, r, a2, af, a3, ag, a4, a5, a6 int32
	var ah, a7, ai, a8, a9, s, b, ba, v, aj, g, bb, bc, w, bd, be int32
	var F, bf, bg, bh, bi, bj, bk, bl, bm, ak, al, G, am, bn, bo, an int32
	var x, H, I, ao, bp, bq, ap, J, br, aq, ar, bs, y, K, as, L int32
	var bt, bu, at, h, N, au, z, O, P, av, Q, R, bv, S, A, T int32
	var aw, bw, e, bx, d, ax, by, bz, ay, bA, t, bB, az, aA, bC, bD int32
	var bE, bF, bG, aB, bH, aC, bI, bJ, B, bK, aD, bL, aE, bM, bN, i int32
	var bO, aF, bP, aG, bQ, bR, aH, C, aI, bS, aJ, bT, bU, j int32
	_, _, _ = aX, bv, bC
	D = 0
	aK = m.G0
	f = aK - 16
	m.G0 = f
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if aL == 1 {
		goto m
	}
	aS = m.G0
	c = aS - 32
	m.G0 = c
	ab = l0 + 24
	o = 0
	aT = Fn9632(m, ab, o, o, o, o, o)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1
	p = Fn9490(m, l2&-8+24)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(p))) = 94489280513
	ad = p + 16
	if l2 != 0 {
		goto o
	}
p:
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(ad+l2))) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	aX = Fn10036(m, ae, ab, c+16, 1, c)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if aZ != 6 {
		r = D
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if a0&64 != 0 {
		r = q
		goto i
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = a1 + 1
	r = q
i:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if a2 == 0 {
		goto j
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	a3 = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = a3 - 1
	*(*int32)(unsafe.Add(a, uint32(af))) = ag
	if ag != 0 {
		goto j
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn11804(m, a4)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
j:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if a6 == 0 {
		s = r
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = a7 - 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	if ai != 0 {
		s = r
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Fn11804(m, a8)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	s = r
c:
	m.G0 = c + 32
	if s != 0 {
		b = s
		goto d
	}
	j = D
b:
	m.G0 = f + 16
	return j
d:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	if ba == 1 {
		goto q
	}
	e = 0
	bx = m.G0
	d = bx - 32
	m.G0 = d
	ax = l0 + 40
	by = Fn9632(m, ax, e, e, e, e, e)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if by == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 1
	t = Fn9490(m, l2&-8+24)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(t))) = 94489280513
	az = t + 16
	if l2 != 0 {
		goto s
	}
t:
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+az))) = uint8(aA)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	bC = Fn10036(m, aA, ax, d+16, 1, d)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	bF = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if bG == 0 {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	bH = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = bH - 1
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC
	if aC != 0 {
		goto k
	}
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn11804(m, bI)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
k:
	if bE == 4 {
		goto u
	}
	B = -1
v:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+25)))
	if bK == 0 {
		i = B
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = bL - 1
	*(*int32)(unsafe.Add(a, uint32(aD))) = aE
	if aE != 0 {
		i = B
		goto e
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Fn11804(m, bM)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	i = B
e:
	m.G0 = d + 32
	if 0 <= i {
		goto w
	}
x:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aF&64 != 0 {
		j = e
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)))
	aG = bP - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = aG
	if aG != 0 {
		j = e
		goto b
	}
	if aF&128 != 0 {
		goto y
	}
	Fn9443(m, b)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	j = e
	goto b
m:
	U = 123
	V = Fn28014(m, l1, U)
	a = m.M
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if aM == U {
		goto z
	}
	u = 0
A:
	if u != 0 {
		goto B
	}
C:
	k = Fn9490(m, l2&-8+24)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	Z = k + 16
	if l2 != 0 {
		goto D
	}
E:
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+Z))) = uint8(aP)
	b = k
	goto d
F:
	l = E + (u ^ -1)
	n = Fn9490(m, l&-8+24)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	aa = n + 16
	if l != 0 {
		goto G
	}
H:
	aR = 0
	*(*uint8)(unsafe.Add(a, uint32(aa+l))) = uint8(aR)
	b = n
	goto d
z:
	u = V
	goto A
B:
	W = u + 1
	X = 125
	Y = Fn28014(m, W, X)
	a = m.M
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if aN == X {
		goto I
	}
	E = 0
J:
	if E != 0 {
		goto F
	}
	goto C
I:
	E = Y
	goto J
a:
	return 0
D:
	base.MemoryCopy(m, Z, l1, l2)
	goto E
G:
	base.MemoryCopy(m, aa, W, l)
	goto H
n:
	ac = 0
	Fn8929(m, ac, 1, 8652557, ac)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	s = D
	goto c
o:
	base.MemoryCopy(m, ad, l1, l2)
	goto p
f:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aI&64 != 0 {
		goto g
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)))
	aJ = bS - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ
	if aJ != 0 {
		goto g
	}
	if aI&128 != 0 {
		goto K
	}
	Fn9443(m, b)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
g:
	if l3 != 0 {
		goto L
	}
M:
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = bU + C<<4
	goto b
N:
	bR = *(*int32)(unsafe.Add(a, uint32(l0)))
	aH = -1
	C = base.B2i32(bR*(h^aH) == aH)
	goto f
q:
	v = -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = v
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if aj == 0 {
		goto l
	}
	g = Fn2302(m, aj)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if g == 0 {
		goto l
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g)+40))
	w = Fn9490(m, bc)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(g)+32))
	F = Fn9490(m, be)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.T0[bg].(func(*base.Module, int32, int32))(m, w, 0)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.T0[bj].(func(*base.Module, int32, int32, int32))(m, w, b+16, bi)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.T0[bl].(func(*base.Module, int32, int32))(m, F, w)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	ak = 4
	al = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if uint32(ak) <= uint32(al) {
		goto O
	}
	G = al
P:
	if G != 0 {
		goto Q
	}
R:
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn9443(m, F)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	Fn9443(m, w)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if am != -1 {
		goto S
	}
	an = 0
T:
	h = an
h:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if N == 0 {
		goto N
	}
	au = *(*int32)(unsafe.Add(a, uint32(N)+4))
	z = *(*int32)(unsafe.Add(a, uint32(N)))
	if 0 < z {
		goto U
	}
	T = z
V:
	if T != z {
		goto W
	}
	aw = 0
X:
	bw = *(*int32)(unsafe.Add(a, uint32(au+aw<<3)+4))
	C = bw
	goto f
l:
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if x == 0 {
		h = v
		goto h
	}
	if x == 1 {
		goto Y
	}
	H = 0
	I = v
Z:
	ao = H + b
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(ao+17))))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(ao+16))))
	ap = 255
	J = 2
	br = *(*int32)(unsafe.Add(a, uint32((bq^I)&ap<<(uint(J)%32))+uint32(_consts[37])))
	aq = 8
	ar = br ^ int32(uint32(I)>>(uint(aq)%32))
	bs = *(*int32)(unsafe.Add(a, uint32((bp^ar)&ap<<(uint(J)%32))+uint32(_consts[37])))
	y = bs ^ int32(uint32(ar)>>(uint(aq)%32))
	K = H + J
	if x&-2 != K {
		H = K
		I = y
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = y
	if x&1 == 0 {
		h = y
		goto h
	}
	as = K
	L = y
aa:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(b+16+as))))
	bu = *(*int32)(unsafe.Add(a, uint32((bt^L)&255<<2)+uint32(_consts[37])))
	at = bu ^ int32(uint32(L)>>8)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = at
	h = at
	goto h
O:
	G = ak
	goto P
Q:
	base.MemoryCopy(m, f+12, F, G)
	goto R
S:
	an = am
	goto T
Y:
	as = 0
	L = v
	goto aa
U:
	O = 0
	P = z
ab:
	av = 1
	Q = int32(uint32(O+P) >> (uint(av) % 32))
	R = *(*int32)(unsafe.Add(a, uint32(au+Q<<3)))
	bv = base.B2i32(uint32(R) < uint32(h))
	if uint32(R) < uint32(h) {
		goto ac
	}
	S = O
ad:
	if uint32(R) < uint32(h) {
		goto ae
	}
	A = Q
af:
	if S < A {
		O = S
		P = A
		goto ab
	}
	T = A
	goto V
ac:
	S = Q + av
	goto ad
ae:
	A = P
	goto af
W:
	aw = T
	goto X
r:
	ay = 0
	Fn8929(m, ay, 1, 8652521, ay)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	i = -1
	goto e
s:
	base.MemoryCopy(m, az, l1, l2)
	goto t
u:
	B = bF
	goto v
w:
	bO = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i < bO {
		C = i
		goto f
	}
	goto x
y:
	Fn28045(m, b)
	a = m.M
	j = e
	goto b
K:
	Fn28045(m, b)
	a = m.M
	goto g
L:
	*(*int32)(unsafe.Add(a, uint32(l3))) = C
	goto M
}
func Fn6081(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, aI, d, B, aJ, aK, aL, C, R, aM, s, S, aN, T, U, aO int32
	var aP, e, h, D, V, W, X, aQ, E, F, G, H, aR, Y, Z, aS int32
	var aa, I, aT, aU, ab, ac, aV, ad, ae, af, ag, aW, aX, f, aY, aZ int32
	var a0, a1, a2, i, ah, t, ai, u, n, a3, j, o, a4, aj, a5, ak int32
	var a6, b, J, K, L, a7, a8, a9, ba, bb, al, bc, am, bd, an, be int32
	var ao, bf, N, ap, aq, ar, as, at, bg, au, bh, bi, k, c, l, p int32
	var O, q, P, v, bj, bk, av, bl, bm, bn, aw, bo, ax, Q, bp, bq int32
	var ay, g, az, aA, br, bs, bt, bu, bv, bw, bx, w, aB, by, aC, x int32
	var bz, y, bA, bB, aD, bC, bD, bE, bF, bG, bH, aE, z, bI, bJ, aF int32
	var aG, bK, A, bL, bM, aH, bN, bO, bP int32
	var bQ int64
	_, _ = ba, bt
	r = 0
	aI = m.G0
	d = aI - 32
	m.G0 = d
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l2 != 0 {
		goto p
	}
	Y = 1
	if B != Y {
		goto q
	}
	I = l0 + 48
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aT == 6 {
		goto r
	}
	ab = 1
	ac = Fn9547(m, I, ab)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if ac != 0 {
		i = ac
		goto d
	}
	ad = I
	ae = 9
	af = ab
	ag = 4
s:
	Fn9530(m, ae, af, 0, ag, ad)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
b:
	m.G0 = d + 32
	return
g:
	Fn9538(m, 2, 8491352, 0)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto b
e:
	bN = *(*int32)(unsafe.Add(a, _consts[38]))
	Fn9541(m, bN, 1, 8827598, 0)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto b
h:
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	P = q - 32
	v = Fn11708(m, O, c)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if c != 8 {
		goto c
	}
	if l == 0 {
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, _consts[39]))
	if p != bk {
		goto c
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(v)))
	if bQ != 7308057374787985247 {
		goto c
	}
	av = Fn9822(m, l)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if av == 0 {
		goto c
	}
	Fn11805(m, P)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = bn + 1
	*(*int32)(unsafe.Add(a, uint32(P))) = l
	w = av
	aB = 776
t:
	*(*int32)(unsafe.Add(a, uint32(q-24))) = aB
	Fn9443(m, v)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	aC = q - 16
	x = *(*int32)(unsafe.Add(a, uint32(aC)))
	if x != 0 {
		goto u
	}
v:
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	z = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(aE)+32)) = z
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if bI&64 != 0 {
		goto w
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = bJ + 1
	aF = 262
x:
	*(*int32)(unsafe.Add(a, uint32(aE)+40)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(k)))
	bK = *(*int32)(unsafe.Add(a, uint32(w)+12))
	A = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	*(*int32)(unsafe.Add(a, uint32(aG)+48)) = A
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if bL&64 != 0 {
		goto y
	}
	bM = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = bM + 1
	aH = 262
z:
	*(*int32)(unsafe.Add(a, uint32(aG)+56)) = aH
	*(*int32)(unsafe.Add(a, uint32(q-8))) = 1
	*(*int32)(unsafe.Add(a, uint32(aC))) = w
	*(*int32)(unsafe.Add(a, uint32(q-12))) = p
	goto b
A:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bg = *(*int32)(unsafe.Add(a, _consts[40]))
	if at != 0 {
		goto B
	}
	au = bg
C:
	bh = Fn9574(m, l1, au)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh != 0 {
		goto b
	}
	k = l1
	c = J
	l = N
	p = L
	O = K
	goto h
i:
	k = l0 + 16
	c = ap
	l = aq
	p = ar
	O = as
	goto h
j:
	L = Fn10044(m, b)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if L == 0 {
		goto D
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if an&64 != 0 {
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)))
	ao = be - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	if ao != 0 {
		goto f
	}
	if an&128 != 0 {
		goto E
	}
	Fn9443(m, b)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
f:
	N = 0
	if l2 == N {
		goto A
	}
	ap = J
	aq = N
	ar = L
	as = K
	goto i
d:
	ah = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if uint32(ah) < 2 {
		goto e
	}
	t = i + 16
	ai = t + ah
	u = t
F:
	if uint32(ai-2) < uint32(u) {
		goto e
	}
	n = Fn28008(m, u, 58, ai-1-u)
	a = m.M
	if n == 0 {
		goto e
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if a3 != 58 {
		u = n + 1
		goto F
	}
	j = n - t
	o = Fn9490(m, j&-8+24)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(o))) = 94489280513
	aj = o + 16
	if j != 0 {
		goto G
	}
H:
	a5 = 0
	*(*uint8)(unsafe.Add(a, uint32(j+aj))) = uint8(a5)
	ak = 2
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b = o
	J = a6 - j - ak
	K = n + ak
	goto j
k:
	if h != 0 {
		goto g
	}
	i = e
	goto d
l:
	if h != 0 {
		goto I
	}
	if f == 0 {
		i = e
		goto d
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if a0&64 == 0 {
		goto J
	}
K:
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b = e
	J = a2
	K = f + 16
	goto j
L:
	aX = *(*int32)(unsafe.Add(a, uint32(D)))
	f = aX
	goto l
p:
	if B == 1 {
		goto M
	}
	C = B
N:
	if uint32(C-3) <= 4294967293 {
		goto O
	}
	s = l0 + 48
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if S != 8 {
		goto P
	}
	aP = *(*int32)(unsafe.Add(a, uint32(s)))
	e = r
	h = aP
m:
	if C == 1 {
		goto k
	}
	D = l0 - -64
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if V == 6 {
		goto L
	}
	if V == 1 {
		goto k
	}
	W = 2
	X = Fn9547(m, D, W)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if X != 0 {
		f = X
		goto l
	}
	E = 9
	F = D
	G = W
	H = 5
n:
	Fn9530(m, E, G, 0, H, F)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto b
M:
	Fn11872(m, 8192, 8948604, 0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, _consts[41]))
	if aK != 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	C = aL
	goto N
a:
	return
O:
	R = 1
	Fn9529(m, R, 2)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	E = R
	F = r
	G = r
	H = 0
	goto n
P:
	if S == 6 {
		goto Q
	}
	T = 1
	U = Fn9547(m, s, T)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if U != 0 {
		e = U
		h = 0
		goto m
	}
	E = 9
	F = s
	G = T
	H = 34
	goto n
Q:
	aN = *(*int32)(unsafe.Add(a, uint32(s)))
	e = aN
	h = 0
	goto m
q:
	Z = 1
	Fn9529(m, Z, Z)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aa = 0
	ad = aa
	ae = Y
	af = r
	ag = aa
	goto s
r:
	aU = *(*int32)(unsafe.Add(a, uint32(I)))
	i = aU
	goto d
I:
	if f == 0 {
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ap = aY
	aq = h
	ar = aZ
	as = f + 16
	goto i
J:
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = a1 + 1
	goto K
G:
	base.MemoryCopy(m, aj, t, j)
	goto H
D:
	a8 = *(*int32)(unsafe.Add(a, _consts[41]))
	if a8 == 0 {
		goto R
	}
S:
	al = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if al&64 != 0 {
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)))
	am = bc - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	if am != 0 {
		goto b
	}
	if al&128 != 0 {
		goto T
	}
	Fn9443(m, b)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto b
R:
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	a9 = *(*int32)(unsafe.Add(a, _consts[38]))
	ba = Fn10008(m, a9, 0, 8440695, d)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto S
T:
	Fn28045(m, b)
	a = m.M
	goto b
E:
	Fn28045(m, b)
	a = m.M
	goto f
B:
	au = at
	goto C
c:
	aw = Fn11258(m, p+44, v, c)
	a = m.M
	if aw == 0 {
		goto U
	}
	bw = *(*int32)(unsafe.Add(a, uint32(aw)))
	Fn11805(m, P)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	w = bw
	aB = 0
	goto t
U:
	Fn9443(m, v)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	ax = c & -8
	Q = ax + 24
	if 32769 <= uint32(Q) {
		goto V
	}
	ay = d - (ax+39)&-16
	m.G0 = ay
	g = ay
W:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	az = g + 16
	if c != 0 {
		goto X
	}
Y:
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(az+c))) = uint8(aA)
	br = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = br
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = g
	bs = *(*int32)(unsafe.Add(a, _consts[38]))
	bt = Fn10008(m, bs, aA, 8440602, d+16)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if uint32(Q) < 32769 {
		goto b
	}
	Fn9443(m, g)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto b
V:
	bp = Fn9490(m, Q)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	g = bp
	goto W
X:
	base.MemoryCopy(m, az, O, c)
	goto Y
u:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(x)+6)))
	if bz&4 != 0 {
		goto Z
	}
aa:
	bE = *(*int32)(unsafe.Add(a, uint32(k)))
	Fn11805(m, bE+32)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(k)))
	Fn11805(m, bG+48)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto v
Z:
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if bA&64 != 0 {
		goto o
	}
	bB = *(*int32)(unsafe.Add(a, uint32(y)))
	aD = bB - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = aD
	if aD != 0 {
		goto o
	}
	Fn9443(m, y)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
o:
	Fn11577(m, x)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto aa
w:
	aF = 6
	goto x
y:
	aH = 6
	goto z
}
func Fn7222(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, aH, d, V, W, aI, h, X, aJ, I, aK, aL, Y, aM, aN, J int32
	var K, L, N, aO, f, Z, aP, aa, aQ, w, O, aR, aS, aT, P, ab int32
	var aU, x, ac, ad, b, aV, aW, aX, ae, af, y, ag, aY, aZ, a0, a1 int32
	var i, a2, z, a3, a4, a5, ah, a6, n, a7, ai, a8, j, a9, aj, ba int32
	var ak, bb, bc, bd, be, al, bf, am, an, k, bg, bh, ao, bi, bj, bk int32
	var ap, aq, ar, bl, as, bm, bn, bo, bp, bq, c, A, l, br, bs, at int32
	var o, B, Q, au, bt, bu, p, R, av, aw, ax, q, e, ay, bv, C int32
	var r, az, bw, D, E, aA, aB, s, t, bx, F, g, by, bz, bA, u int32
	var v, G, bB, bC, S, T, bD, aC, aD, U, aE, bE, bF, bG, bH, bI int32
	var aF, bJ, bK, bL, bM, aG, bN int32
	var bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX int64
	_, _, _, _, _ = bb, bd, bD, bF, bH
	H = 0
	aH = m.G0
	d = aH - 48
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 2
	V = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(V-3) <= 4294967293 {
		goto l
	}
	h = l0 + 48
	X = 9
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aJ != 7 {
		goto m
	}
	if V == 1 {
		goto f
	}
	I = l0 - -64
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aK == 4 {
		goto n
	}
	Y = 2
	aM = Fn9553(m, I, d+44, Y)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM != 0 {
		goto f
	}
	J = X
	K = Y
	L = I
	N = 0
h:
	Fn9530(m, J, K, 0, N, L)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
b:
	m.G0 = d + 48
	return
f:
	f = *(*int32)(unsafe.Add(a, uint32(h)))
	Z = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if uint32(Z) <= 1 {
		goto o
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if w == 2 {
		goto p
	}
	switch w&-9 - 1 {
	case 0:
		k = 5637
		goto d
	case 1:
		goto q
	default:
	case 4:
		goto r
	case 5:
		goto s
	}
	k = 5643
d:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+57)))
	if bg == 0 {
		goto i
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bh&192 != 0 {
		goto i
	}
	ao = 1
	bi = *(*int32)(unsafe.Add(a, uint32(f)))
	if bi == ao {
		ap = f
		aq = ao
		goto t
	}
i:
	bj = Fn11286(m, f)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	ap = bj
	aq = 0
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ap
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	bl = *(*int32)(unsafe.Add(a, uint32(ar)+24))
	as = bl<<5 + 32
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+4)))
	if bm&128 != 0 {
		goto u
	}
	bp = Fn9490(m, as)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	c = bp
v:
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	l = *(*int32)(unsafe.Add(a, uint32(A)+20))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if br&4 != 0 {
		goto w
	}
	if l == 0 {
		goto x
	}
	aw = *(*int32)(unsafe.Add(a, uint32(A)+16))
	ax = 0
	if l != 1 {
		goto y
	}
	s = ax
	t = aw
z:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if bx == 0 {
		g = s
		goto c
	}
	F = c + s<<5
	bV = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(F))) = bX
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = s
	g = s + 1
c:
	*(*int32)(unsafe.Add(a, uint32(c+g<<5)+8)) = 0
	Fn11753(m, c, g, 32, k, 5644)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, _consts[41]))
	if bz != 0 {
		goto j
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if bA == 0 {
		goto j
	}
	u = c
	v = c + 72
A:
	G = v - 40
	bB = m.T0[k].(func(*base.Module, int32, int32) int32)(m, u, G)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB != 0 {
		goto B
	}
	S = *(*int32)(unsafe.Add(a, uint32(u)+24))
	T = *(*int32)(unsafe.Add(a, uint32(v-16)))
	bD = base.B2i32(uint32(T) < uint32(S))
	if uint32(T) < uint32(S) {
		goto C
	}
	aC = u
D:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(T) < uint32(S) {
		goto E
	}
	U = G
F:
	aE = *(*int32)(unsafe.Add(a, uint32(U)+20))
	if aE == 0 {
		goto G
	}
	bH = Fn11316(m, aD, aE)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
H:
	aF = aC
I:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if bJ != 0 {
		u = aF
		v = v + 32
		goto A
	}
j:
	bK = *(*int32)(unsafe.Add(a, uint32(h)))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+4)))
	if bL&128 != 0 {
		goto J
	}
	Fn9443(m, c)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
K:
	if aq == 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	bN = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = bN + 1
	goto b
l:
	W = 1
	Fn9529(m, W, 2)
	a = m.M
	aI = m.ExcPending
	if aI == 0 {
		J = W
		K = H
		L = H
		N = 0
		goto h
	}
a:
	return
m:
	J = X
	K = 1
	L = h
	N = 6
	goto h
n:
	aL = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aL
	goto f
o:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if aa&65280 == 0 {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ + 1
	goto b
p:
	O = 0
	Fn11260(m, d, Z, O, O)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = Fn11261(m)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aS
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	ab = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if ab != 0 {
		goto L
	}
M:
	Fn11320(m, d)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto b
L:
	aU = *(*int32)(unsafe.Add(a, uint32(P)+16))
	x = O
	ac = ab
	ad = H
	b = aU
N:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(P)+8)))
	if aV&4 != 0 {
		goto O
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ae = aX
	af = x
	y = aW
	ag = b + 24
P:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch aY {
	case 0:
		goto g
	default:
	case 6:
		goto Q
	}
	i = Fn11655(m, b)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	z = Fn11305(m, d, i)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if i == 0 {
		n = z
		goto e
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if a4&64 != 0 {
		n = z
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(i)))
	ah = a5 - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	if ah != 0 {
		n = z
		goto e
	}
	Fn9443(m, i)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	n = z
e:
	if n == 0 {
		goto g
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if a7 != 10 {
		j = b
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	a8 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if a8 != 1 {
		j = b
		goto k
	}
	j = ai + 8
k:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if a9 != 0 {
		goto R
	}
S:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	if y != 0 {
		goto T
	}
	bd = Fn11307(m, ak, ae, j)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
g:
	al = ac - 1
	if al != 0 {
		x = af
		ac = al
		ad = y
		b = ag
		goto N
	}
	goto M
O:
	ae = x
	af = x + 1
	y = ad
	ag = b + 16
	goto P
Q:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)))
	a0 = Fn11305(m, d, aZ)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	n = a0
	goto e
R:
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	ba = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ba + 1
	goto S
T:
	bb = Fn11292(m, ak, y, j)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto g
r:
	k = 5642
	goto d
s:
	if w&8 != 0 {
		goto U
	}
	an = 5641
V:
	k = an
	goto d
q:
	if w&8 != 0 {
		goto W
	}
	am = 5639
X:
	k = am
	goto d
W:
	am = 5638
	goto X
U:
	an = 5640
	goto V
u:
	bn = Fn9441(m, as)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	c = bn
	goto v
w:
	if l == 0 {
		goto Y
	}
	bs = *(*int32)(unsafe.Add(a, uint32(A)+16))
	at = 0
	o = at
	B = bs
	Q = at
Z:
	au = B + 8
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if bt != 0 {
		goto aa
	}
	R = o
ab:
	av = Q + 1
	if uint32(av) < uint32(l) {
		o = R
		B = B + 16
		Q = av
		goto Z
	}
	g = R
	goto c
Y:
	g = 0
	goto c
aa:
	bu = *(*int32)(unsafe.Add(a, uint32(au)))
	bO = *(*int64)(unsafe.Add(a, uint32(B)))
	p = c + o<<5
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = bu
	*(*int64)(unsafe.Add(a, uint32(p))) = bO
	R = o + 1
	goto ab
x:
	g = 0
	goto c
y:
	q = ax
	e = aw
	ay = l & -2
ac:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if bv != 0 {
		goto ad
	}
	r = q
ae:
	az = e + 32
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if bw != 0 {
		goto af
	}
	E = r
ag:
	aA = e + 48
	aB = ay - 2
	if aB != 0 {
		q = E
		e = aA
		ay = aB
		goto ac
	}
	if l&1 == 0 {
		g = E
		goto c
	}
	s = E
	t = aA
	goto z
ad:
	C = c + q<<5
	bP = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(C))) = bR
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = q
	r = q + 1
	goto ae
af:
	D = c + r<<5
	bS = *(*int64)(unsafe.Add(a, uint32(e+40)))
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(az)))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(e+24)))
	*(*int64)(unsafe.Add(a, uint32(D))) = bU
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = r
	E = r + 1
	goto ag
B:
	aF = G
	goto I
C:
	aC = G
	goto D
E:
	U = u
	goto F
G:
	bE = *(*int32)(unsafe.Add(a, uint32(U)+16))
	bF = Fn11319(m, aD, bE)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto H
J:
	Fn28045(m, c)
	a = m.M
	goto K
}
func Fn7795(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, aI, b, F, aJ, V, G, o, aK, aL, u, W, c, X, aM, aN int32
	var v, Y, d, Z, aO, aP, w, aa, e, H, ab, ac, aQ, ad, aR, aS int32
	var x, I, ae, af, aT, ag, aU, aV, r, ah, ai, aj, ak, i, j, k int32
	var l, aW, s, y, J, aX, aY, aZ, a0, al, am, a1, f, a2, a3, a4 int32
	var K, a5, a6, a7, L, a8, a9, ba, an, bb, bc, z, bd, be, A, ao int32
	var bf, bg, ap, bh, bi, bj, bk, aq, ar, as, bl, bm, B, bn, N, at int32
	var bo, au, g, av, aw, C, t, bp, bq, br, ax, D, ay, az, bs, bt int32
	var E, bu, bv, O, bw, bx, by, bz, bA, bB, bC, n, bD, p, P, bE int32
	var Q, bF, aA, bG, R, S, q, aB, bH, aC, bI, T, aD, bJ, U, aE int32
	var aF, aG, aH, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU int32
	h = 0
	aI = m.G0
	b = aI - 12352
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(F-7) <= 4294967292 {
		goto m
	}
	V = l0 + 48
	G = 7
	o = 9
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aK == 10 {
		goto n
	}
	u = V
o:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if W == 7 {
		c = u
		goto p
	}
	if W != 1 {
		goto q
	}
	c = 0
p:
	X = l0 - -64
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aM == 10 {
		goto r
	}
	v = X
s:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if Y == 7 {
		d = v
		goto t
	}
	if Y != 1 {
		goto u
	}
	d = 0
t:
	Z = l0 + 80
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aO == 10 {
		goto v
	}
	w = Z
w:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if aa == 7 {
		e = w
		goto x
	}
	if aa != 1 {
		goto y
	}
	e = 0
x:
	H = l0 + 96
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if ab != 4 {
		goto z
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aQ
	x = 0
f:
	if F == 4 {
		goto A
	}
	I = l0 + 112
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if ae != 4 {
		goto B
	}
	aT = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aT
	r = 0
g:
	ah = 6
	ai = 0
	if F != ah {
		s = ai
		y = r
		goto d
	}
	aj = l0 + 128
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if ak == 9 {
		goto C
	}
	if ak == 1 {
		s = ai
		y = r
		goto d
	}
	i = aj
	j = ah
	k = 15
	l = o
c:
	Fn9530(m, l, j, 0, k, i)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
b:
	m.G0 = b + 12352
	return
d:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J
	Fn9213(m)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if s != 0 {
		goto D
	}
	al = *(*int32)(unsafe.Add(a, _consts[44]))
	if al != 0 {
		f = al
		goto h
	}
	am = Fn9271(m)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[44])) = am
	f = am
h:
	if c != 0 {
		goto E
	}
	K = 0
F:
	if d != 0 {
		goto G
	}
	L = K
H:
	if e != 0 {
		goto I
	}
	an = L
J:
	if an == 0 {
		goto K
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if 1024 <= z {
		goto L
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ao = 1
	if x&(y^ao) != ao {
		goto i
	}
	if A == 0 {
		goto i
	}
	Fn9214(m, f)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	Fn9538(m, 5, 8710594, 0)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto b
m:
	Fn9529(m, 4, 6)
	a = m.M
	aJ = m.ExcPending
	if aJ == 0 {
		i = h
		j = h
		k = h
		l = 1
		goto c
	}
a:
	return
n:
	aL = *(*int32)(unsafe.Add(a, uint32(V)))
	u = aL + 8
	goto o
q:
	i = u
	j = 1
	k = G
	l = o
	goto c
r:
	aN = *(*int32)(unsafe.Add(a, uint32(X)))
	v = aN + 8
	goto s
u:
	i = v
	j = 2
	k = G
	l = o
	goto c
v:
	aP = *(*int32)(unsafe.Add(a, uint32(Z)))
	w = aP + 8
	goto w
y:
	i = w
	j = 3
	k = G
	l = o
	goto c
M:
	ad = 4
	aR = Fn9553(m, H, b+28, ad)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR == 0 {
		i = H
		j = ad
		k = ac
		l = o
		goto c
	}
	x = 0
	goto f
z:
	ac = 1
	if ab != ac {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	x = 1
	goto f
A:
	s = 0
	y = 1
	goto d
N:
	ag = 5
	aU = Fn9553(m, I, b+24, ag)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		i = I
		j = ag
		k = af
		l = o
		goto c
	}
	r = 0
	goto g
B:
	af = 1
	if ae != af {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	r = 1
	goto g
C:
	s = aj
	y = r
	goto d
D:
	aY = *(*int32)(unsafe.Add(a, _consts[45]))
	aZ = Fn11511(m, s, 8435396, aY)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	f = aZ
	goto h
E:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	a3 = Fn7796(m, a2, b+8236, b+32)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	K = a3
	goto F
G:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	a6 = Fn7796(m, a5, b+4136, b+32)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	L = a6 + K
	goto H
I:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	a9 = Fn7796(m, a8, b+36, b+32)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	an = a9 + L
	goto J
K:
	Fn9214(m, f)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	Fn11882(m, 8915490, 0)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto b
L:
	Fn8980(m, z)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	Fn9214(m, f)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	if x == 0 {
		goto O
	}
	as = h
P:
	if c != 0 {
		goto Q
	}
	T = z
R:
	aD = Fn12034(m, T+1, b+8236, b+4136, b+36, as)
	a = m.M
	Fn9214(m, f)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if aD != -1 {
		goto S
	}
	U = *(*int32)(unsafe.Add(a, _consts[14]))
	aE = *(*int32)(unsafe.Add(a, _consts[46]))
	if aE == 0 {
		goto T
	}
	aG = aE
U:
	if uint32(U) <= 76 {
		goto V
	}
	aH = 0
W:
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(aH<<1)+uint32(_consts[47]))))
	bL = *(*int32)(unsafe.Add(a, uint32(aG)+20))
	bM = Fn27883(m, bK+24459168, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	Fn8929(m, 0, 2, 9241637, b)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
O:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ap < 0 {
		goto X
	}
	if A < 0 {
		goto Y
	}
	aq = 1000000
	ar = base.I32_div_u_s(A, aq)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = base.I64_extend_i32_u(ap + ar)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = base.I64_extend_i32_u(A - ar*aq)
	as = b + 12336
	goto P
X:
	Fn9214(m, f)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	Fn9538(m, 4, 9212670, 0)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto b
Y:
	Fn9214(m, f)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	Fn9538(m, 5, 9212670, 0)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto b
S:
	if c != 0 {
		goto Z
	}
aa:
	if d != 0 {
		goto ab
	}
ac:
	if e != 0 {
		goto ad
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = aD
	goto b
ae:
	Fn11805(m, c)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	Fn9214(m, f)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if d != 0 {
		goto af
	}
ag:
	if e != 0 {
		goto ah
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	goto b
Q:
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+24))
	B = Fn11264(m, bm)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	at = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if at != 0 {
		goto aj
	}
	aC = z
ak:
	Fn11322(m, B)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	T = aC
	goto R
aj:
	bo = *(*int32)(unsafe.Add(a, uint32(N)+16))
	au = 0
	g = bo
	av = at
	aw = au
	C = au
	t = h
al:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(N)+8)))
	if bp&4 != 0 {
		goto am
	}
	bq = *(*int32)(unsafe.Add(a, uint32(g)+20))
	br = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ax = br
	D = bq
	ay = C
	az = g + 24
an:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch bs {
	case 0:
		q = t
		goto e
	default:
		E = g
	case 10:
		goto ao
	}
ap:
	bu = *(*int32)(unsafe.Add(a, _consts[50]))
	bv = *(*int32)(unsafe.Add(a, _consts[51]))
	O = Fn11512(m, E, 8702188, bu, bv)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if O == 0 {
		q = t
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(O)+120))
	by = *(*int32)(unsafe.Add(a, uint32(O)+116))
	if bx <= by {
		q = t
		goto e
	}
	if D == 0 {
		goto aq
	}
	bB = Fn11293(m, B, D, E)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	n = bB
ar:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if bD == 0 {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(n)))
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if bE != 10 {
		goto as
	}
	if P != 1 {
		goto at
	}
	Q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = bF
	*(*int32)(unsafe.Add(a, uint32(n))) = Q
	if aA&65280 == 0 {
		goto k
	}
	bG = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = bG
	S = Q
l:
	*(*int32)(unsafe.Add(a, uint32(S))) = R + 1
k:
	q = t + 1
e:
	aB = av - 1
	if aB != 0 {
		g = az
		av = aB
		aw = D
		C = ay
		t = q
		goto al
	}
	if 0 < q {
		goto ae
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aC = bH
	goto ak
am:
	ax = C
	D = aw
	ay = C + 1
	az = g + 16
	goto an
ao:
	bt = *(*int32)(unsafe.Add(a, uint32(g)))
	E = bt + 8
	goto ap
aq:
	bz = Fn11310(m, B, ax, E)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	n = bz
	goto ar
as:
	R = P
	S = p
	goto l
at:
	R = P
	S = p
	goto l
T:
	aF = 25711880
	*(*int32)(unsafe.Add(a, _consts[46])) = aF
	aG = aF
	goto U
V:
	aH = U
	goto W
af:
	Fn11805(m, d)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(d))) = 23161624
	goto ag
ah:
	Fn11805(m, e)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(e))) = 23161624
	goto ai
Z:
	Fn7797(m, c, b+8236)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto aa
ab:
	Fn7797(m, d, b+4136)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto ac
ad:
	Fn7797(m, e, b+36)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn7988(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, T, b, x, y, U, s, V, W, z, A, X, t, Y, u, Z int32
	var aa, B, ab, ac, C, D, E, F, G, H, I, ad, c, ae, v, d int32
	var af, ag, e, ah, ai, aj, ak, f, al, am, g, an, ao, h, ap, aq int32
	var i, ar, as, j, at, au, av, J, aw, k, ax, ay, az, K, L, aA int32
	var aB, aC, aD, l, aE, aF, N, aG, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var aP, aQ, aR, n, aS, aT, O, aU, aV, aW, aX, aY, o, aZ, a0, P int32
	var a1, a2, a3, a4, a5, p, a6, a7, Q, a8, a9, ba, bb, bc, q, bd int32
	var be, R, bf, bg, bh, bi, bj, r, bk, bl, S, bm, bn, bo, bp, bq int32
	var br int32
	_, _, _, _, _, _, _, _ = aC, aJ, aQ, aX, a4, bb, bi, bp
	w = 0
	T = m.G0
	b = T - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = -1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(x-3) <= 4294967293 {
		goto g
	}
	s = l0 + 48
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if V == 6 {
		goto h
	}
	z = 1
	A = Fn9547(m, s, z)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if A != 0 {
		t = A
		goto d
	}
	F = 9
	G = s
	H = z
	I = 4
i:
	Fn9530(m, F, H, 0, I, G)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
e:
	m.G0 = b + 32
	return
c:
	c = Fn7986(m, t+16, Y, b+7)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	if c == 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if 0 <= v {
		goto k
	}
	J = Fn11261(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k != 0 {
		goto l
	}
m:
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l != 0 {
		goto n
	}
o:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if aL == 1 {
		goto p
	}
q:
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if n != 0 {
		goto r
	}
s:
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if o != 0 {
		goto t
	}
u:
	p = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if p != 0 {
		goto v
	}
w:
	q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if q != 0 {
		goto x
	}
y:
	r = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if r == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if bk&64 != 0 {
		goto z
	}
	bl = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = bl + 1
	S = 262
A:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = S
	bm = *(*int32)(unsafe.Add(a, uint32(l1)))
	bn = *(*int32)(unsafe.Add(a, _consts[52]))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+164))
	bp = Fn11292(m, bm, bo, b+8)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto b
	}
a:
	Fn7985(m, c)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto b
	}
	goto e
f:
	F = C
	G = D
	H = E
	I = 0
	goto i
g:
	y = 1
	Fn9529(m, y, 2)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		C = y
		D = w
		E = w
		goto f
	}
b:
	return
d:
	Y = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if x == 1 {
		goto c
	}
	u = l0 - -64
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if Z == 4 {
		goto B
	}
	B = 2
	ab = Fn9553(m, u, b+28, B)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	if ab != 0 {
		goto c
	}
	C = 9
	D = u
	E = B
	goto f
h:
	W = *(*int32)(unsafe.Add(a, uint32(s)))
	t = W
	goto d
B:
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aa
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto e
k:
	switch v {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto F
	case 4:
		goto G
	case 5:
		goto H
	case 6:
		goto I
	case 7:
		goto J
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	Fn9538(m, 2, 8682971, b)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	goto a
J:
	j = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if j == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	at = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if at&64 != 0 {
		goto K
	}
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = au + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	goto a
I:
	i = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if i == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if ar&64 != 0 {
		goto L
	}
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = as + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	goto a
H:
	h = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if h == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ap&64 != 0 {
		goto M
	}
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aq + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	goto a
G:
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	an = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if an&64 != 0 {
		goto N
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ao + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	goto a
F:
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	al = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if al&64 != 0 {
		goto O
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = am + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	goto a
E:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if aj != 1 {
		goto a
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = ak
	goto a
D:
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ah&64 != 0 {
		goto P
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ai + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	goto a
C:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if af&64 == 0 {
		ag = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = ag + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto a
P:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto a
O:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto a
N:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto a
K:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if ax&64 == 0 {
		goto Q
	}
	K = J
	L = 6
R:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	aA = *(*int32)(unsafe.Add(a, _consts[52]))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+128))
	aC = Fn11292(m, K, aB, b+8)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	goto m
Q:
	ay = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ay + 1
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = az
	L = 262
	goto R
n:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if aE&64 != 0 {
		goto S
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aF + 1
	N = 262
T:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = N
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, _consts[52]))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+132))
	aJ = Fn11292(m, aG, aI, b+8)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	goto o
S:
	N = 6
	goto T
p:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, _consts[52]))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+136))
	aQ = Fn11292(m, aN, aP, b+8)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if aS&64 != 0 {
		goto U
	}
	aT = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aT + 1
	O = 262
V:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, _consts[52]))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+140))
	aX = Fn11292(m, aU, aW, b+8)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	goto s
U:
	O = 6
	goto V
t:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if aZ&64 != 0 {
		goto W
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = a0 + 1
	P = 262
X:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = P
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, _consts[52]))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+148))
	a4 = Fn11292(m, a1, a3, b+8)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	goto u
W:
	P = 6
	goto X
v:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if a6&64 != 0 {
		goto Y
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = a7 + 1
	Q = 262
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, _consts[52]))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+156))
	bb = Fn11292(m, a8, ba, b+8)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	goto w
Y:
	Q = 6
	goto Z
x:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if bd&64 != 0 {
		goto aa
	}
	be = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = be + 1
	R = 262
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = R
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	bg = *(*int32)(unsafe.Add(a, _consts[52]))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+160))
	bi = Fn11292(m, bf, bh, b+8)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
	goto y
aa:
	R = 6
	goto ab
z:
	S = 6
	goto A
}
func Fn8947(m *base.Module) {
	a := m.M
	var U, V, W, y, X, Y, Z, aa, ab, ac, ad, ae, f, z, A, g int32
	var B, C, af, ag, ah, ai, aj, c, ak, al, am, an, ao, ap, aq, ar int32
	var as, at, au, av, aw, ax, ay, h, az, i, aA, j, aB, k, aC, l int32
	var aD, n, aE, o, aF, p, aG, q, aH, aI, D, E, aJ, F, G, r int32
	var aK, s, aL, t, d, e, H, u, aM, v, I, w, x, aN, J, aO int32
	var K, b, L, aP, aQ, N, aR, aS, aT, aU, aV, aW, aX, aY, O, P int32
	var aZ, Q, a0, a1, a2, a3, a4, a5, a6, a7, a8, R, a9, ba, S, bb int32
	var T, bc, bd, be, bf, bg, bh, bi int32
	_, _, _, _, _ = Y, ab, ak, am, a7
	U = 1
	*(*uint8)(unsafe.Add(a, _consts[53])) = uint8(U)
	V = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if V != 0 {
		goto c
	}
d:
	return
c:
	*(*int32)(unsafe.Add(a, _consts[55])) = 8595
	*(*int32)(unsafe.Add(a, _consts[56])) = 8594
	*(*int32)(unsafe.Add(a, _consts[57])) = 8596
	Fn9106(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, _consts[58]))
	if y != 0 {
		goto e
	}
f:
	Fn11324(m, 25638516)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = 25637296
	ac = *(*int32)(unsafe.Add(a, _consts[59]))
	Fn28045(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[59])) = 0
	Fn11324(m, 25637252)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn11812(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	f = 0
g:
	z = f << 2
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[60])))
	if A != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[60]))) = 0
	C = f + 1
	if C != 1024 {
		f = C
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[61])) = 0
	af = *(*int32)(unsafe.Add(a, _consts[62]))
	Fn28045(m, af)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, _consts[63]))
	Fn11320(m, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, _consts[64]))
	Fn11324(m, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	c = 0
	*(*int32)(unsafe.Add(a, _consts[65])) = c
	*(*int32)(unsafe.Add(a, _consts[66])) = c
	ak = 25641964
	al = *(*int32)(unsafe.Add(a, _consts[67]))
	Fn28045(m, al)
	a = m.M
	am = 25641960
	an = *(*int32)(unsafe.Add(a, _consts[68]))
	Fn28045(m, an)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[68])) = c
	*(*int32)(unsafe.Add(a, _consts[67])) = c
	ao = *(*int32)(unsafe.Add(a, _consts[69]))
	Fn11320(m, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, _consts[69]))
	Fn28045(m, aq)
	a = m.M
	Fn11526(m, 25641804, 8446)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn11524(m, 25641804)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, _consts[70]))
	Fn28045(m, at)
	a = m.M
	au = *(*int32)(unsafe.Add(a, _consts[63]))
	Fn28045(m, au)
	a = m.M
	av = *(*int32)(unsafe.Add(a, _consts[64]))
	Fn28045(m, av)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, _consts[71]))
	Fn11320(m, aw)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, _consts[71]))
	Fn28045(m, ay)
	a = m.M
j:
	h = *(*int32)(unsafe.Add(a, _consts[72]))
	if h != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 0
l:
	i = *(*int32)(unsafe.Add(a, _consts[73]))
	if i != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[73])) = 0
n:
	j = *(*int32)(unsafe.Add(a, _consts[74]))
	if j != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[74])) = 0
p:
	k = *(*int32)(unsafe.Add(a, _consts[75]))
	if k != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[75])) = 0
r:
	l = *(*int32)(unsafe.Add(a, _consts[76]))
	if l != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[76])) = 0
t:
	n = *(*int32)(unsafe.Add(a, _consts[77]))
	if n != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[77])) = 0
v:
	o = *(*int32)(unsafe.Add(a, _consts[78]))
	if o != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[78])) = 0
x:
	p = *(*int32)(unsafe.Add(a, _consts[79]))
	if p != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[79])) = 0
z:
	q = *(*int32)(unsafe.Add(a, _consts[80]))
	if q != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[80])) = 0
	Fn11320(m, 25637332)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[81]))
	if D != 0 {
		goto B
	}
C:
	F = *(*int32)(unsafe.Add(a, _consts[82]))
	if F != 0 {
		goto D
	}
E:
	G = *(*int32)(unsafe.Add(a, _consts[83]))
	if G != 0 {
		goto F
	}
G:
	r = 0
	*(*int32)(unsafe.Add(a, _consts[84])) = r
	*(*int32)(unsafe.Add(a, _consts[85])) = r
	*(*int32)(unsafe.Add(a, _consts[86])) = r
	Fn11320(m, 25642860)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[87]))
	aL = *(*int32)(unsafe.Add(a, uint32(s)))
	if aL != 0 {
		goto H
	}
	N = s
I:
	Fn28045(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[87])) = 0
	aR = *(*int32)(unsafe.Add(a, _consts[88]))
	if aR != -1 {
		goto J
	}
K:
	aT = 0
	*(*uint8)(unsafe.Add(a, _consts[89])) = uint8(aT)
	Fn11320(m, 25636976)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	Fn11320(m, 25636912)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Fn11320(m, 25637020)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	Fn11414(m, 0, 1)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	Fn11320(m, 25636068)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[90]))
	if O != 0 {
		goto L
	}
M:
	P = *(*int32)(unsafe.Add(a, _consts[91]))
	if P != 0 {
		goto N
	}
O:
	Fn8937(m)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, _consts[92]))
	Fn11320(m, Q)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Fn28045(m, Q)
	a = m.M
	a1 = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	Fn9511(m, a1, 1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[94])) = 7145
	Fn11320(m, 25635924)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	Fn11320(m, 25635968)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	Fn11320(m, 25636012)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	Fn11320(m, 25643212)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = 25643208
	a8 = *(*int32)(unsafe.Add(a, _consts[52]))
	Fn28045(m, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[52])) = 0
	R = *(*int32)(unsafe.Add(a, _consts[95]))
	if R != 0 {
		goto P
	}
Q:
	ba = 0
	*(*uint8)(unsafe.Add(a, _consts[54])) = uint8(ba)
	S = *(*int32)(unsafe.Add(a, _consts[96]))
	if S != 0 {
		goto R
	}
S:
	Fn11524(m, 25635644)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, _consts[97]))
	if T != 0 {
		goto T
	}
U:
	Fn11524(m, 25642996)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	Fn11524(m, 25643024)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	Fn11524(m, 25643052)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	Fn11524(m, 25643080)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	Fn11524(m, 25643108)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	Fn11524(m, 25643136)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	Fn11524(m, 25643164)
	a = m.M
	bi = m.ExcPending
	if bi == 0 {
		goto d
	}
a:
	return
e:
	Fn11320(m, y)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = 25640752
	Z = *(*int32)(unsafe.Add(a, _consts[58]))
	Fn28045(m, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[58])) = 0
	goto f
h:
	g = A
V:
	B = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn28045(m, g)
	a = m.M
	if B != 0 {
		g = B
		goto V
	}
	goto i
k:
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, _consts[72])) = az
	Fn28045(m, h)
	a = m.M
	goto j
m:
	aA = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, _consts[73])) = aA
	Fn28045(m, i)
	a = m.M
	goto l
o:
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, _consts[74])) = aB
	Fn28045(m, j)
	a = m.M
	goto n
q:
	aC = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, _consts[75])) = aC
	Fn28045(m, k)
	a = m.M
	goto p
s:
	aD = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, _consts[76])) = aD
	Fn28045(m, l)
	a = m.M
	goto r
u:
	aE = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, _consts[77])) = aE
	Fn28045(m, n)
	a = m.M
	goto t
w:
	aF = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, _consts[78])) = aF
	Fn28045(m, o)
	a = m.M
	goto v
y:
	aG = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, _consts[79])) = aG
	Fn28045(m, p)
	a = m.M
	goto x
A:
	aH = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, _consts[80])) = aH
	Fn28045(m, q)
	a = m.M
	goto z
B:
	Fn28045(m, D)
	a = m.M
	E = 0
	*(*int32)(unsafe.Add(a, _consts[81])) = E
	*(*int32)(unsafe.Add(a, _consts[98])) = E
	aJ = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, _consts[10])) = aJ<<2 - 1
	goto C
D:
	Fn28045(m, F)
	a = m.M
	*(*int64)(unsafe.Add(a, _consts[82])) = 0
	goto E
F:
	Fn28045(m, G)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[83])) = 0
	goto G
H:
	t = s + 4
W:
	d = 9051290
	e = 0
	Fn27800(m)
	a = m.M
	H = Fn28014(m, d, 61)
	a = m.M
	if d == H {
		goto X
	}
	u = H - d
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[99]))))
	if aM != 0 {
		b = e
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[100]))
	if v == 0 {
		b = e
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if I == 0 {
		b = e
		goto b
	}
	w = I
	x = v + 4
Y:
	aN = Fn28025(m, d, w, u)
	a = m.M
	if aN == 0 {
		goto Z
	}
aa:
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if K != 0 {
		w = K
		x = x + 4
		goto Y
	}
	b = e
b:
	L = b
ab:
	if L != 0 {
	}
	aP = *(*int32)(unsafe.Add(a, uint32(t)))
	if aP != 0 {
		t = t + 4
		goto W
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[87]))
	N = aQ
	goto I
X:
	L = 0
	goto ab
ac:
	b = J + 1
	goto b
Z:
	J = w + u
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if aO == 61 {
		goto ac
	}
	goto aa
J:
	Fn11320(m, 25637068)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[88])) = -1
	goto K
L:
	Fn28045(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[90])) = 0
	goto M
N:
	Fn28045(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[91])) = 0
	goto O
P:
	*(*int32)(unsafe.Add(a, _consts[95])) = 0
	m.T0[R].(func(*base.Module))(m)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto Q
R:
	Fn28045(m, S)
	a = m.M
	goto S
T:
	Fn28045(m, T)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[97])) = 0
	goto U
}
func Fn9573(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, aE, b, U, aF, V, W, c, t, aG, aH, aI, u, e, X, Y int32
	var aJ, aK, aL, aM, aN, p, f, aO, Z, aa, aP, v, aQ, q, h, aR int32
	var ab, aS, aT, aU, aV, aW, ac, aX, w, aY, ad, aZ, ae, af, a0, a1 int32
	var r, x, ag, a2, y, a3, ah, a4, a5, a6, a7, i, a8, a9, ai, ba int32
	var z, bb, aj, bc, ak, al, bd, be, s, A, am, bf, B, bg, an, bh int32
	var bi, bj, bk, j, d, E, bl, bm, bn, bo, bp, bq, br, bs, g, bt int32
	var ao, bu, bv, bw, bx, C, by, ap, bz, bA, aq, bB, bC, bD, bE, F int32
	var bF, ar, bG, bH, bI, bJ, G, bK, as, bL, H, at, bM, bN, bO, bP int32
	var au, bQ, bR, bS, bT, bU, av, bV, bW, bX, bY, aw, bZ, b0, I, k int32
	var b1, b2, l, J, b3, K, b4, ax, b5, L, N, O, ay, b6, b7, b8 int32
	var b9, ca, cb, cc, az, cd, ce, P, n, cf, cg, o, Q, ch, R, ci int32
	var aA, cj, S, T, ck, aB, cl, cm, cn, co, cp, aC, cq, cr, aD int32
	var cs int64
	_, _, _, _ = bo, bN, bS, cq
	D = 0
	aE = m.G0
	b = aE - 128
	m.G0 = b
	U = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if U == D {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	V = D
	W = U
	c = aF
	t = D
v:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aG&4 != 0 {
		goto w
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	u = aI
	e = aH
	X = t
	Y = c + 24
x:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aJ == 0 {
		goto c
	}
	if e != 0 {
		goto y
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(O)+16))
	if ay&8192 != 0 {
		goto z
	}
	if ay&32768 == 0 {
		goto A
	}
B:
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 1073741824 <= uint32(ca) {
		goto C
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if az != 0 {
		P = az
		goto k
	}
	cd = Fn11542(m, l0)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	P = cd
k:
	n = Fn11310(m, P, u, c)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if cg == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if ch != 10 {
		goto D
	}
	if Q != 1 {
		goto E
	}
	R = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = ci
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if aA&65280 == 0 {
		goto c
	}
	cj = *(*int32)(unsafe.Add(a, uint32(R)))
	S = cj
	T = R
l:
	*(*int32)(unsafe.Add(a, uint32(T))) = S + 1
c:
	aD = W - 1
	if aD != 0 {
		V = e
		W = aD
		c = Y
		t = X
		goto v
	}
b:
	m.G0 = b + 128
	return
w:
	u = t
	e = V
	X = t + 1
	Y = c + 16
	goto x
f:
	cn = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = cn & -3
	Fn11805(m, g)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = cp
	cs = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(g))) = cs
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aC == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 12
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	cq = Fn11293(m, aC, e, b+104)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto c
m:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ck != 10 {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	cl = *(*int32)(unsafe.Add(a, uint32(aB)+24))
	if cl == 0 {
		goto f
	}
	Fn10112(m, aB+24, d)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto f
y:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aK == 0 {
		goto F
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bb = m.G0
	aj = bb - 16
	m.G0 = aj
	bc = *(*int32)(unsafe.Add(a, uint32(z)+112))
	if bc != 0 {
		goto G
	}
H:
	al = 0
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if bd != 0 {
		j = al
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if be == 0 {
		j = al
		goto d
	}
	j = -1
d:
	m.G0 = aj + 16
	d = j
n:
	if 4294967293 < uint32(d-1) {
		goto o
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if E&16 != 0 {
		goto o
	}
	if E&512 != 0 {
		goto I
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	g = l0 + bs
	bt = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if bt&33554431 != 0 {
		goto J
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	bK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	if as&65280 == 0 {
		goto f
	}
	bL = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = bL + 1
	goto f
F:
	aL = Fn9858(m, e, b+80, b+124, b+100)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL != 0 {
		d = -1
		goto n
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+124))
	p = *(*int32)(unsafe.Add(a, uint32(b)+100))
	f = Fn9490(m, p&-8+24)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	Z = f + 16
	if p != 0 {
		goto K
	}
L:
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(p+Z))) = uint8(aa)
	aP = *(*int32)(unsafe.Add(a, _consts[101]))
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == aa {
		goto g
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aQ == 42 {
		goto g
	}
	q = Fn28022(m, v)
	a = m.M
	h = Fn9490(m, q&-8+24)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	ab = h + 16
	if q != 0 {
		goto M
	}
N:
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(q+ab))) = uint8(aS)
	aT = Fn10044(m, h)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[101])) = aT
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if aV&64 != 0 {
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(h)))
	ac = aW - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		goto g
	}
	Fn9443(m, h)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
g:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aY = m.G0
	ad = aY - 16
	m.G0 = ad
	aZ = *(*int32)(unsafe.Add(a, uint32(w)+112))
	if aZ != 0 {
		goto O
	}
P:
	af = 0
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if a0 != 0 {
		i = af
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if a1 == 0 {
		i = af
		goto e
	}
	i = -1
e:
	m.G0 = ad + 16
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if a8&64 != 0 {
		goto p
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(f)))
	ai = a9 - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai != 0 {
		goto p
	}
	Fn9443(m, f)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
p:
	*(*int32)(unsafe.Add(a, _consts[101])) = aP
	d = i
	goto n
a:
	return
K:
	base.MemoryCopy(m, Z, aN, p)
	goto L
M:
	base.MemoryCopy(m, ab, v, q)
	goto N
Q:
	r = *(*int32)(unsafe.Add(a, uint32(ae)))
	x = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if x&14 == 0 {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, _consts[101]))
	if ag == 0 {
		goto R
	}
	y = ag
S:
	a3 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if a3 == y {
		goto h
	}
	if x&8 != 0 {
		goto T
	}
U:
	if x&4 != 0 {
		goto V
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+32))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+20))
	a7 = Fn11551(m, a6, y)
	a = m.M
	if a7 == 0 {
		goto q
	}
h:
	i = r
	goto e
O:
	ae = Fn11331(m, w+88, f)
	a = m.M
	if ae != 0 {
		goto Q
	}
	goto P
q:
	i = -1
	goto e
R:
	a2 = Fn10033(m)
	a = m.M
	y = a2
	goto S
T:
	ah = Fn11550(m, y, w, f)
	a = m.M
	if ah != 0 {
		goto W
	}
	if x&1 != 0 {
		goto h
	}
	goto U
W:
	i = ah
	goto e
V:
	a4 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if a4 != w {
		i = 0
		goto e
	}
	goto q
X:
	s = *(*int32)(unsafe.Add(a, uint32(ak)))
	A = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if A&14 == 0 {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, _consts[101]))
	if am == 0 {
		goto Y
	}
	B = am
Z:
	bg = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if bg == B {
		goto i
	}
	if A&8 != 0 {
		goto aa
	}
ab:
	if A&4 != 0 {
		goto ac
	}
	bi = *(*int32)(unsafe.Add(a, uint32(s)+32))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+20))
	bk = Fn11551(m, bj, B)
	a = m.M
	if bk == 0 {
		goto r
	}
i:
	j = s
	goto d
G:
	ak = Fn11331(m, z+88, e)
	a = m.M
	if ak != 0 {
		goto X
	}
	goto H
r:
	j = -1
	goto d
Y:
	bf = Fn10033(m)
	a = m.M
	B = bf
	goto Z
aa:
	an = Fn11550(m, B, z, e)
	a = m.M
	if an != 0 {
		goto ad
	}
	if A&1 != 0 {
		goto i
	}
	goto ab
ad:
	j = an
	goto d
ac:
	bh = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if bh != z {
		j = 0
		goto d
	}
	goto r
o:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	at = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if at&8192 != 0 {
		goto ae
	}
	if at&32768 == 0 {
		goto af
	}
ag:
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 1073741824 <= uint32(bW) {
		goto ah
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aw != 0 {
		I = aw
		goto s
	}
	bZ = Fn11542(m, l0)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	I = bZ
s:
	k = Fn11293(m, I, e, c)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if b2 == 0 {
		goto t
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if b3 != 10 {
		goto ai
	}
	if J != 1 {
		goto aj
	}
	K = *(*int32)(unsafe.Add(a, uint32(l)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = b4
	*(*int32)(unsafe.Add(a, uint32(k))) = K
	if ax&65280 == 0 {
		goto t
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(K)))
	L = b5
	N = K
u:
	*(*int32)(unsafe.Add(a, uint32(N))) = L + 1
t:
	goto c
I:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bo = Fn9858(m, bn, b+80, b+124, 0)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bm + 16
	bq = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bq
	Fn11878(m, 0, 8562993, b+32)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto b
J:
	ao = E & 128
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bu == 10 {
		goto ak
	}
	if ao == 0 {
		goto j
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if bC == 0 {
		goto j
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	if bD&2 != 0 {
		goto j
	}
	Fn10067(m, d)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto b
ak:
	if ao != 0 {
		goto al
	}
	bw = Fn10110(m, d, c)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if bw == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	by = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	if ap&65280 != 0 {
		goto am
	}
	aq = C
an:
	Fn10111(m, aq+24, d)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto m
al:
	Fn10069(m, d)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto b
am:
	bz = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = bz + 1
	bA = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aq = bA
	goto an
j:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	bF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	if ar&65280 != 0 {
		goto ao
	}
ap:
	bH = Fn10072(m, d, b+80, 1)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH != 0 {
		goto m
	}
	Fn11805(m, b+80)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto b
ao:
	bG = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = bG + 1
	goto ap
ae:
	bM = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if d != -1 {
		goto aq
	}
	au = 9357320
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bM
	Fn11878(m, 0, 8563256, b - -64)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto b
aq:
	bN = Fn9858(m, e, b+80, b+124, 0)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)+124))
	au = bP
	goto ar
af:
	bR = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if d != -1 {
		goto as
	}
	av = 9357320
at:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bR
	Fn11872(m, 8192, 8911142, b+48)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto ag
as:
	bS = Fn9858(m, e, b+80, b+124, 0)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b)+124))
	av = bU
	goto at
ah:
	bX = Fn11503(m, l0)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	I = bX
	goto s
ai:
	L = J
	N = l
	goto u
aj:
	L = J
	N = l
	goto u
z:
	b6 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b6
	Fn11878(m, 0, 8954168, b+16)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto b
A:
	b8 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(b))) = b8
	Fn11872(m, 8192, 8913729, b)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto B
C:
	cb = Fn11503(m, l0)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	P = cb
	goto k
D:
	S = Q
	T = o
	goto l
E:
	S = Q
	T = o
	goto l
}
func Fn9711(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bn, b, af, ag, bo, e, ah, q, ai, r, bp, s, bq, br, aj, bs int32
	var ak, al, am, bt, t, an, u, bu, v, bv, bw, ao, bx, ap, aq, ar int32
	var as, by, bz, bA, w, at, x, bB, y, bC, bD, au, bE, av, aw, ax int32
	var bF, ay, z, az, f, A, aA, aB, bG, B, bH, bI, g, aC, C, aD int32
	var aE, bJ, D, h, E, aF, F, bK, G, bL, bM, aG, bN, aH, aI, aJ int32
	var bO, bP, bQ, H, bR, I, bS, J, bT, bU, bV, K, aK, bW, aL, L int32
	var aM, aN, bX, N, i, d, aO, aP, bY, bZ, b0, j, k, aQ, aR, b1 int32
	var O, aS, P, b2, Q, b3, b4, aT, b5, aU, aV, aW, b6, b7, aX, R int32
	var l, aY, aZ, b8, S, b9, ca, a0, n, T, a1, a2, cb, U, o, V int32
	var a3, W, cc, X, cd, ce, a4, cf, a5, a6, a7, a8, cg, a9, Y, ba int32
	var Z, ch, aa, ci, cj, bb, ck, bc, bd, be, cl, bf, cm, bg, bh, bi int32
	var ab, cn, ac, co, p, ad, bj, cp, cq, cr, bk, ae, bl, bm, cs, ct int32
	var cu, cv, cw, cx, c int32
	var cy float64
	_, _, _, _, _, _, _, _, _ = bq, bv, bC, bL, bT, b3, cd, ci, cp
	bn = m.G0
	b = bn - 32
	m.G0 = b
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if af == 10 {
		goto e
	}
	e = l1
	ah = af
f:
	switch ah&255 - 2 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	case 3:
		goto j
	case 4:
		goto k
	case 5:
		goto l
	case 6, 7, 8:
		goto m
	case 9:
		goto n
	default:
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if q == 0 {
		goto o
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)+12))
	r = ai + 4
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(r) < uint32(bp) {
		ak = q
		al = ai
		am = r
		goto p
	}
	s = r
q:
	bq = Fn11745(m, l0, s, 0)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	bs = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	ak = aj
	al = bs
	am = s
p:
	*(*int32)(unsafe.Add(a, uint32(ak+al)+16)) = 1819047278
	bt = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = am
	c = b
b:
	m.G0 = c + 32
	return
n:
	cw = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn9694(m, l0, cw+8, l2, l3)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	c = b
	goto b
m:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cy = *(*float64)(unsafe.Add(a, uint32(e)))
	cu = *(*int32)(unsafe.Add(a, _consts[102]))
	Fn11748(m, l0, cy, cu, 1)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	c = b
	goto b
l:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	if H == 0 {
		goto r
	}
	bR = *(*int32)(unsafe.Add(a, uint32(H)+12))
	I = bR + 1
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(I) < uint32(bS) {
		K = I
		aK = H
		goto s
	}
	J = I
t:
	bT = Fn11745(m, l0, J, 0)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = J
	aK = bV
s:
	bW = 91
	*(*uint8)(unsafe.Add(a, uint32(K+aK+15))) = uint8(bW)
	aL = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = K
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	aM = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if aM == 0 {
		ab = aL
		goto c
	}
	aN = b + 31
	bX = *(*int32)(unsafe.Add(a, uint32(L)+16))
	N = 1
	i = 0
	d = bX
	aO = 0
	aP = aM
u:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(L)+8)))
	if bY&4 != 0 {
		goto v
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	j = b0
	k = bZ
	aQ = i
	aR = d + 24
w:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if b1 != 0 {
		goto x
	}
	bg = N
y:
	bh = aP - 1
	if bh != 0 {
		N = bg
		i = aQ
		d = aR
		aO = k
		aP = bh
		goto u
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bi != 0 {
		ab = bi
		goto c
	}
	p = l0
	ad = 1
	bj = b
z:
	cp = Fn11745(m, p, ad, 0)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(p)))
	bk = p
	ae = ad
	bl = cr
	bm = bj
A:
	cs = 93
	*(*uint8)(unsafe.Add(a, uint32(ae+bl+15))) = uint8(cs)
	ct = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(ct)+12)) = ae
	c = bm
	goto b
k:
	bP = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn9714(m, l0, bP)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	c = b
	goto b
i:
	ay = b + 31
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if z < 0 {
		goto B
	}
	bI = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(bI)
	g = z
	aC = ay
C:
	C = aC - 1
	aD = 10
	aE = base.I32_div_u_s(g, aD)
	bJ = g - aE*aD | 48
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(bJ)
	if 9 < uint32(g) {
		g = aE
		aC = C
		goto C
	}
	D = C
D:
	h = ay - D
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	if E != 0 {
		goto E
	}
	G = h
F:
	bL = Fn11745(m, l0, G, 0)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	bN = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	aH = G
	aI = aG
	aJ = bN
G:
	if h != 0 {
		goto H
	}
I:
	bO = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bO)+12)) = aH
	c = b
	goto b
h:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w == 0 {
		goto J
	}
	at = *(*int32)(unsafe.Add(a, uint32(w)+12))
	x = at + 4
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(x) < uint32(bB) {
		av = w
		aw = at
		ax = x
		goto K
	}
	y = x
L:
	bC = Fn11745(m, l0, y, 0)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	bE = *(*int32)(unsafe.Add(a, uint32(au)+12))
	av = au
	aw = bE
	ax = y
K:
	*(*int32)(unsafe.Add(a, uint32(av+aw)+16)) = 1702195828
	bF = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bF)+12)) = ax
	c = b
	goto b
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if t == 0 {
		goto M
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)+12))
	u = an + 5
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(u) < uint32(bu) {
		ap = t
		aq = an
		ar = u
		goto N
	}
	v = u
O:
	bv = Fn11745(m, l0, v, 0)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	bx = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	ap = ao
	aq = bx
	ar = v
N:
	as = ap + aq
	by = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	*(*uint8)(unsafe.Add(a, uint32(as)+20)) = uint8(by)
	bz = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = ar
	c = b
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+16)))
	e = ag + 8
	ah = bo
	goto f
o:
	s = 4
	goto q
a:
	return
M:
	v = 5
	goto O
J:
	y = 4
	goto L
B:
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(az)
	f = az - z
	A = b + 30
P:
	aA = 10
	aB = base.I32_div_u_s(f, aA)
	bG = f - aB*aA | 48
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(bG)
	B = A - 1
	if 9 < uint32(f) {
		f = aB
		A = B
		goto P
	}
	bH = 45
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(bH)
	D = B
	goto D
E:
	aF = *(*int32)(unsafe.Add(a, uint32(E)+12))
	F = aF + h
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(F) < uint32(bK) {
		aH = F
		aI = E
		aJ = aF
		goto G
	}
	G = F
	goto F
H:
	base.MemoryCopy(m, aI+aJ+16, D, h)
	goto I
r:
	J = 1
	goto t
c:
	cn = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	ac = cn + 1
	co = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ac) < uint32(co) {
		bk = l0
		ae = ac
		bl = ab
		bm = b
		goto A
	}
	p = l0
	ad = ac
	bj = b
	goto z
v:
	j = i
	k = aO
	aQ = i + 1
	aR = d + 16
	goto w
x:
	if N&1 == 0 {
		goto Q
	}
R:
	if k == 0 {
		goto S
	}
	Fn9714(m, l0, k)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if a9 != 0 {
		Y = a9
		goto d
	}
	aa = 4
T:
	ci = Fn11745(m, l0, aa, 0)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)))
	ck = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	bc = bb
	bd = ck
	be = aa
U:
	*(*int32)(unsafe.Add(a, uint32(bc+bd)+16)) = 540949792
	cl = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cl)+12)) = be
	bf = 0
	Fn9711(m, l0, d, bf, l3)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	bg = bf
	goto y
Q:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	if O == 0 {
		goto V
	}
	aS = *(*int32)(unsafe.Add(a, uint32(O)+12))
	P = aS + 2
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(P) < uint32(b2) {
		aU = O
		aV = P
		aW = aS
		goto W
	}
	Q = P
X:
	b3 = Fn11745(m, l0, Q, 0)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)))
	b5 = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	aU = aT
	aV = Q
	aW = b5
W:
	b6 = 8236
	*(*uint16)(unsafe.Add(a, uint32(aU+aW)+16)) = uint16(b6)
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b7)+12)) = aV
	goto R
V:
	Q = 2
	goto X
d:
	ba = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	Z = ba + 4
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(Z) < uint32(ch) {
		bc = Y
		bd = ba
		be = Z
		goto U
	}
	aa = Z
	goto T
S:
	if j < 0 {
		goto Y
	}
	ca = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(ca)
	a0 = aN
	n = j
Z:
	T = a0 - 1
	a1 = 10
	a2 = base.I32_div_u_s(n, a1)
	cb = n - a2*a1 | 48
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(cb)
	if 9 < uint32(n) {
		a0 = T
		n = a2
		goto Z
	}
	U = T
aa:
	o = aN - U
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	if V != 0 {
		goto ab
	}
	X = o
ac:
	cd = Fn11745(m, l0, X, 0)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	cf = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	a5 = X
	a6 = a4
	a7 = cf
ad:
	if o != 0 {
		goto ae
	}
af:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = a5
	Y = a8
	goto d
Y:
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(aX)
	R = b + 30
	l = aX - j
ag:
	aY = 10
	aZ = base.I32_div_u_s(l, aY)
	b8 = l - aZ*aY | 48
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(b8)
	S = R - 1
	if 9 < uint32(l) {
		R = S
		l = aZ
		goto ag
	}
	b9 = 45
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(b9)
	U = S
	goto aa
ab:
	a3 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	W = a3 + o
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(W) < uint32(cc) {
		a5 = W
		a6 = V
		a7 = a3
		goto ad
	}
	X = W
	goto ac
ae:
	base.MemoryCopy(m, a6+a7+16, U, o)
	goto af
}
func Fn11384(m *base.Module, l0 int32) {
	a := m.M
	var w, aU, b, x, J, K, aV, r, L, f, aW, N, O, P, n, Q int32
	var R, s, S, aX, aY, t, e, T, aZ, a0, y, z, a1, g, A, a2 int32
	var j, U, c, B, o, V, d, p, a3, W, a4, X, Y, Z, h, a5 int32
	var aa, a6, ab, ac, ad, u, k, ae, a7, af, a8, ag, ah, ai, aj, ak int32
	var C, al, a9, D, am, an, ao, E, ap, aq, ar, F, ba, as, at, bb int32
	var q, bc, au, bd, av, aw, ax, i, be, ay, bf, az, aA, aB, v, l int32
	var aC, bg, aD, bh, aE, aF, aG, aH, aI, aJ, bi, G, aK, aL, aM, H int32
	var aN, aO, aP, I, bj, aQ, aR, aS, bk int32
	var aT int64
	_, _ = a9, bi
	w = 0
	aU = m.G0
	b = aU - 176
	m.G0 = b
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	J = x & 64
	K = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if K != 0 {
		goto g
	}
	s = w
h:
	if J != 0 {
		c = s
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if S == 0 {
		c = s
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	t = aY
	e = s
	T = S
i:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(t+8))))
	if aZ == 0 {
		j = e
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(t)))
	y = *(*int32)(unsafe.Add(a, uint32(a0)+36))
	if y == 0 {
		j = e
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z == 0 {
		g = e
		goto e
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if a1&64 == 0 {
		g = e
		goto e
	}
	if e <= 2 {
		goto j
	}
k:
	g = e + 1
e:
	A = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if A == 0 {
		j = g
		goto a
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if a2&64 == 0 {
		j = g
		goto a
	}
	if g <= 2 {
		goto l
	}
m:
	j = g + 1
a:
	U = T - 1
	if U != 0 {
		t = t + (aX<<1&8 ^ 24)
		e = j
		T = U
		goto i
	}
	c = j
d:
	if c != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = x & -17
	m.G0 = b + 176
	return
g:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	r = aV
	L = K * 24
	f = w
o:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(r+8))))
	if aW == 0 {
		n = f
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if O&64 == 0 {
		n = f
		goto b
	}
	if O&4 != 0 {
		goto p
	}
	P = J
q:
	if P != 0 {
		n = f
		goto b
	}
	if f <= 2 {
		goto r
	}
s:
	n = f + 1
b:
	Q = 24
	R = L - Q
	if R != 0 {
		r = r + Q
		L = R
		f = n
		goto o
	}
	s = n
	goto h
p:
	P = 0
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(b+152+f<<2))) = N
	goto s
j:
	*(*int32)(unsafe.Add(a, uint32(b+152+e<<2))) = z
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(b+152+g<<2))) = A
	goto m
n:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if B&2 != 0 {
		goto t
	}
	if B&1 != 0 {
		goto u
	}
	if B&268435456 != 0 {
		goto v
	}
	o = 8514493
c:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if x&268435524 == 0 {
		goto w
	}
	q = 9357320
	if d != 0 {
		goto x
	}
	aw = q
	ax = q
y:
	i = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if i != 0 {
		goto z
	}
	aA = q
	aB = 9357320
A:
	v = 9357320
	l = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if l != 0 {
		goto B
	}
	aE = v
	aF = v
	aG = v
C:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = aw
	if d != 0 {
		goto D
	}
	aH = 9357320
E:
	*(*int32)(unsafe.Add(a, uint32(b+100))) = aH
	*(*int32)(unsafe.Add(a, uint32(b+104))) = ax
	*(*int32)(unsafe.Add(a, uint32(b+112))) = aA
	if i != 0 {
		goto F
	}
	aI = 9357320
G:
	*(*int32)(unsafe.Add(a, uint32(b+116))) = aI
	*(*int32)(unsafe.Add(a, uint32(b+120))) = aB
	*(*int32)(unsafe.Add(a, uint32(b+128))) = aF
	*(*int32)(unsafe.Add(a, uint32(b+132))) = aE
	*(*int32)(unsafe.Add(a, uint32(b+136))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	if d != 0 {
		goto H
	}
	aJ = 9357320
I:
	bi = base.B2i32(3 < c)
	if 3 < c {
		goto J
	}
	G = 9357320
K:
	if i != 0 {
		goto L
	}
	aK = G
M:
	if d != 0 {
		goto N
	}
	aL = G
O:
	*(*int32)(unsafe.Add(a, uint32(b+108))) = aL
	if i != 0 {
		goto P
	}
	aM = 9357320
Q:
	if 3 < c {
		goto R
	}
	H = 9357320
S:
	if l != 0 {
		goto T
	}
	aN = H
U:
	if i != 0 {
		goto V
	}
	aO = H
W:
	*(*int32)(unsafe.Add(a, uint32(b+124))) = aO
	if l != 0 {
		goto X
	}
	aP = 9357320
Y:
	if 3 < c {
		goto Z
	}
	I = 9357320
aa:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bj != 0 {
		goto ab
	}
	aQ = I
ac:
	if l != 0 {
		goto ad
	}
	aR = I
ae:
	*(*int32)(unsafe.Add(a, uint32(b+140))) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = V
	if 1 < c {
		goto af
	}
	aS = 9357320
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aS
	Fn11874(m, 1, 9233230, b+80)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	o = 8477682
	goto c
u:
	o = 8876335
	goto c
v:
	o = 8693426
	goto c
w:
	p = 9357320
	if d != 0 {
		goto ah
	}
	Y = p
	Z = p
ai:
	h = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if h != 0 {
		goto aj
	}
	ac = p
	ad = 9357320
ak:
	u = 9357320
	k = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if k != 0 {
		goto al
	}
	ag = u
	ah = u
	ai = u
am:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = Y
	if d != 0 {
		goto an
	}
	aj = 9357320
ao:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = aj
	*(*int32)(unsafe.Add(a, uint32(b+28))) = Z
	*(*int32)(unsafe.Add(a, uint32(b+36))) = ac
	if h != 0 {
		goto ap
	}
	ak = 9357320
aq:
	*(*int32)(unsafe.Add(a, uint32(b+40))) = ak
	*(*int32)(unsafe.Add(a, uint32(b+44))) = ad
	*(*int32)(unsafe.Add(a, uint32(b+52))) = ah
	*(*int32)(unsafe.Add(a, uint32(b+56))) = ag
	*(*int32)(unsafe.Add(a, uint32(b+60))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if 1 < c {
		goto ar
	}
	C = 9357320
as:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = C
	if d != 0 {
		goto at
	}
	al = 9357320
au:
	a9 = base.B2i32(3 < c)
	if 3 < c {
		goto av
	}
	D = 9357320
aw:
	if h != 0 {
		goto ax
	}
	am = D
ay:
	if d != 0 {
		goto az
	}
	an = D
aA:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = an
	if h != 0 {
		goto aB
	}
	ao = 9357320
aC:
	if 3 < c {
		goto aD
	}
	E = 9357320
aE:
	if k != 0 {
		goto aF
	}
	ap = E
aG:
	if h != 0 {
		goto aH
	}
	aq = E
aI:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aq
	if k != 0 {
		goto aJ
	}
	ar = 9357320
aK:
	if 3 < c {
		goto aL
	}
	F = 9357320
aM:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ba != 0 {
		goto aN
	}
	as = F
aO:
	if k != 0 {
		goto aP
	}
	at = F
aQ:
	*(*int32)(unsafe.Add(a, uint32(b - -64))) = at
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	Fn11874(m, 1, 9233300, b)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if W != 0 {
		goto aR
	}
	X = p
aS:
	Y = X
	Z = a3 + 16
	goto ai
aR:
	a4 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	X = a4 + 16
	goto aS
aj:
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if aa != 0 {
		goto aT
	}
	ab = p
aU:
	ac = ab
	ad = a5 + 16
	goto ak
aT:
	a6 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ab = a6 + 16
	goto aU
al:
	ae = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if ae != 0 {
		goto aV
	}
	af = u
aW:
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ag = 9159636
	ah = af
	ai = a8 + 16
	goto am
aV:
	a7 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	af = a7 + 16
	goto aW
an:
	aj = 9159636
	goto ao
ap:
	ak = 9159636
	goto aq
ar:
	C = 8580701
	goto as
at:
	al = 9226454
	goto au
av:
	D = al
	goto aw
ax:
	am = 9299655
	goto ay
az:
	an = am
	goto aA
aB:
	ao = 9226454
	goto aC
aD:
	E = ao
	goto aE
aF:
	ap = 9299655
	goto aG
aH:
	aq = ap
	goto aI
aJ:
	ar = 9226454
	goto aK
aL:
	F = ar
	goto aM
aN:
	as = 9299655
	goto aO
aP:
	at = as
	goto aQ
f:
	return
x:
	bc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	au = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if au != 0 {
		goto aX
	}
	av = q
aY:
	aw = av
	ax = bc + 16
	goto y
aX:
	bd = *(*int32)(unsafe.Add(a, uint32(au)+4))
	av = bd + 16
	goto aY
z:
	be = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if ay != 0 {
		goto aZ
	}
	az = q
a0:
	aA = az
	aB = be + 16
	goto A
aZ:
	bf = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	az = bf + 16
	goto a0
B:
	aC = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if aC != 0 {
		goto a1
	}
	aD = v
a2:
	bh = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aE = 9159636
	aF = aD
	aG = bh + 16
	goto C
a1:
	bg = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	aD = bg + 16
	goto a2
D:
	aH = 9159636
	goto E
F:
	aI = 9159636
	goto G
H:
	aJ = 9226454
	goto I
J:
	G = aJ
	goto K
L:
	aK = 9299655
	goto M
N:
	aL = aK
	goto O
P:
	aM = 9226454
	goto Q
R:
	H = aM
	goto S
T:
	aN = 9299655
	goto U
V:
	aO = aN
	goto W
X:
	aP = 9226454
	goto Y
Z:
	I = aP
	goto aa
ab:
	aQ = 9299655
	goto ac
ad:
	aR = aQ
	goto ae
af:
	aS = 8580701
	goto ag
}
func Fn13369(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, o, J, K, L, p, d, q, r, b, s, N, O, e, j, P int32
	var aZ, Q, k, a0, R, S, t, T, U, a1, V, a2, a3, W, X, a4 int32
	var u, Y, c, a5, Z, aa, ab, v, ac, ad, a6, ae, a7, a8, af, ag int32
	var a9, w, l, ah, ba, ai, x, y, aj, ak, bb, al, bc, bd, am, an int32
	var f, z, A, ao, ap, aq, be, ar, bf, bg, as, bh, bi, at, au, B int32
	var C, av, aw, bj, ax, bk, bl, ay, az, g, D, E, aA, aB, aC, bm int32
	var aD, bn, bo, aE, bp, bq, aF, F, G, aG, aH, br, aI, bs, bt, aJ int32
	var aK, h, H, I, aL, aM, aN, bu, aO, bv, bw, aP, bx, by, i, aQ int32
	var bz, aR, aS, aT, aU, aV, aW, aX, aY int32
	_ = bz
	n = 0
	if n <= l2 {
		goto c
	}
d:
	return
c:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	if o != 0 {
		goto e
	}
	J = 3
f:
	if o != 0 {
		goto g
	}
	K = 138
h:
	L = l0 + 2684
	p = K
	d = n
	q = J
	r = -1
	b = o
	s = n
i:
	N = 1
	O = s + N
	e = int32(*(*uint16)(unsafe.Add(a, uint32(l1+O<<2)+2)))
	j = d + N
	if p <= j {
		goto b
	}
	if b != e {
		goto b
	}
	aV = p
	aW = j
	aX = q
	aY = r
j:
	if l2 != s {
		p = aV
		d = aW
		q = aX
		r = aY
		b = e
		s = O
		goto i
	}
	goto d
e:
	J = 4
	goto f
g:
	K = 7
	goto h
b:
	if j < q {
		goto k
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[105])))
	if b != 0 {
		goto l
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[106]))))
	if d <= 9 {
		goto m
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2756)))
	F = int32(int64(at) | int64(aF<<(uint(c)%32)))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2758)))
	if 16-G < c {
		goto n
	}
	h = G + c
	H = F
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[105]))) = h
	I = d + 65526
	if 10 <= h {
		goto p
	}
	by = int32(int64(H) | int64(I<<(uint(h)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[106]))) = uint16(by)
	i = h + 7
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[105]))) = i
q:
	aQ = 0
	if e == aQ {
		goto r
	}
	bz = base.B2i32(b == e)
	if b == e {
		goto s
	}
	aR = 7
t:
	if b == e {
		goto u
	}
	aS = 4
v:
	aT = aR
	aU = aS
w:
	aV = aT
	aW = aQ
	aX = aU
	aY = b
	goto j
k:
	P = L + b<<2
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[105])))
	Q = j
	k = aZ
x:
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[106]))))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	S = int32(int64(a0) | int64(R<<(uint(k)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[106]))) = uint16(S)
	t = int32(*(*uint16)(unsafe.Add(a, uint32(P)+2)))
	if 16-t < k {
		goto y
	}
	u = k + t
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[105]))) = u
	Y = Q - 1
	if Y != 0 {
		Q = Y
		k = u
		goto x
	}
	goto q
y:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	U = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = T + U
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(T+a1))) = uint8(S)
	V = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = V + U
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[107]))))
	*(*uint8)(unsafe.Add(a, uint32(V+a2))) = uint8(a3)
	W = 16
	X = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[105])))
	a4 = int32(uint32(R) >> (uint(W-X) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[106]))) = uint16(a4)
	u = X + t - W
	goto z
l:
	if r == b {
		goto A
	}
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[106]))))
	Z = L + b<<2
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	ab = int32(int64(a5) | int64(aa<<(uint(c)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[106]))) = uint16(ab)
	v = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+2)))
	if 16-v < c {
		goto B
	}
	w = v + c
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[105]))) = w
	l = w
	ah = d
D:
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[106]))))
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2748)))
	x = int32(int64(ba) | int64(ai<<(uint(l)%32)))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2750)))
	if 16-y < l {
		goto E
	}
	f = y + l
	z = x
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[105]))) = f
	A = ah + 65533
	if 15 <= f {
		goto G
	}
	bi = int32(int64(z) | int64(A<<(uint(f)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[106]))) = uint16(bi)
	i = f + 2
	goto a
A:
	l = c
	ah = j
	goto D
B:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ad = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ac + ad
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(ac+a6))) = uint8(ab)
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ae + ad
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[107]))))
	*(*uint8)(unsafe.Add(a, uint32(ae+a7))) = uint8(a8)
	af = 16
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[105])))
	a9 = int32(uint32(aa) >> (uint(af-ag) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[106]))) = uint16(a9)
	w = v + ag - af
	goto C
E:
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[106]))) = uint16(x)
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ak = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aj + ak
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aj+bb))) = uint8(x)
	al = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = al + ak
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[107]))))
	*(*uint8)(unsafe.Add(a, uint32(al+bc))) = uint8(bd)
	am = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[105])))
	an = 16
	f = y + am - an
	z = int32(uint32(ai) >> (uint(an-am) % 32))
	goto F
G:
	ao = int32(int64(z) | int64(A<<(uint(f)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[106]))) = uint16(ao)
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aq = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ap + aq
	be = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(ap+be))) = uint8(ao)
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ar + aq
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[107]))))
	*(*uint8)(unsafe.Add(a, uint32(ar+bf))) = uint8(bg)
	as = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[105])))
	bh = int32(uint32(A&65535) >> (uint(16-as) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[106]))) = uint16(bh)
	i = as - 14
	goto a
m:
	au = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2752)))
	B = int32(int64(at) | int64(au<<(uint(c)%32)))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2754)))
	if 16-C < c {
		goto H
	}
	g = C + c
	D = B
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[105]))) = g
	E = d + 65534
	if 14 <= g {
		goto J
	}
	bq = int32(int64(D) | int64(E<<(uint(g)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[106]))) = uint16(bq)
	i = g + 3
	goto a
H:
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[106]))) = uint16(B)
	av = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aw = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = av + aw
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(av+bj))) = uint8(B)
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ax + aw
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[107]))))
	*(*uint8)(unsafe.Add(a, uint32(ax+bk))) = uint8(bl)
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[105])))
	az = 16
	g = C + ay - az
	D = int32(uint32(au) >> (uint(az-ay) % 32))
	goto I
J:
	aA = int32(int64(D) | int64(E<<(uint(g)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[106]))) = uint16(aA)
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aC = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aB + aC
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aB+bm))) = uint8(aA)
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aD + aC
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[107]))))
	*(*uint8)(unsafe.Add(a, uint32(aD+bn))) = uint8(bo)
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[105])))
	bp = int32(uint32(E&65535) >> (uint(16-aE) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[106]))) = uint16(bp)
	i = aE - 13
	goto a
n:
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[106]))) = uint16(F)
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aH = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aG + aH
	br = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aG+br))) = uint8(F)
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aI + aH
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[107]))))
	*(*uint8)(unsafe.Add(a, uint32(aI+bs))) = uint8(bt)
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[105])))
	aK = 16
	h = G + aJ - aK
	H = int32(uint32(aF) >> (uint(aK-aJ) % 32))
	goto o
p:
	aL = int32(int64(H) | int64(I<<(uint(h)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[106]))) = uint16(aL)
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aN = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aM + aN
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aM+bu))) = uint8(aL)
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aO + aN
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[107]))))
	*(*uint8)(unsafe.Add(a, uint32(aO+bv))) = uint8(bw)
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[105])))
	bx = int32(uint32(I&65535) >> (uint(16-aP) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[106]))) = uint16(bx)
	i = aP - 9
	goto a
r:
	aT = 138
	aU = 3
	goto w
s:
	aR = 6
	goto t
u:
	aS = 3
	goto v
}
func Fn14607(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, aj, b, e, ak, w, al, F, n, u, am, an, ao, G, ap, aq int32
	var ar, as, at, H, au, av, aw, ax, ay, az, aA, aB, r, aC, aD, c int32
	var aE, aF, aG, aH, o, x, I, aI, aJ, aK, aL, J, aM, y, aN, K int32
	var aO, aP, z, aQ, aR, aS, aT, L, aU, aV, v, aW, aX, aY, N, aZ int32
	var O, a0, a1, a2, a3, a4, a5, a6, P, a7, a8, Q, a9, ba, R, bb int32
	var S, bc, bd, be, bf, bg, bh, A, bi, T, p, s, bj, d, bk, bl int32
	var t, bm, U, bn, bo, bp, B, bq, br, V, W, q, C, D, X, bs int32
	var bt, bu, bv, bw, bx, Y, by, bz, bA, bB, bC, i, bD, bE, bF, bG int32
	var bH, bI, Z, bJ, aa, bK, bL, bM, ab, bN, bO, ac, bP, ad, bQ, bR int32
	var bS, bT, bU, bV, bW, bX, bY, ae, bZ, b0, b1, af, b2, b3, b4, b5 int32
	var b6, b7, b8, b9, ag, ca, cb, cc, cd, ce, cf, cg, ah, ch, f, g int32
	var j, k, l, ci, cj, ck, cl, ai, cm, cn, co, E int32
	_, _, _, _, _ = aq, as, aF, b6, cn
	h = 0
	aj = m.G0
	b = aj - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l1 == h {
		goto n
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = ak
o:
	if l1 == 0 {
		goto p
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = al
q:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = Fn14296(m, 23373956)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if u == 0 {
		goto r
	}
	aq = Fn14304(m, u, 129, 0, b+44)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = Fn15030(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if n != 0 {
		goto s
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	aw = Fn16144(m, av)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = Fn16136(m, aw)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = Fn15569(m, ay)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	r = aA
g:
	if r != 0 {
		goto t
	}
	b6 = Fn15033(m)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	Fn15027(m, 8987806, 73, 8635208)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ag = 0
	Fn15028(m, 46, 148, ag, ag)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	f = h
	g = 0
b:
	j = f
	k = 0
	l = g
c:
	Fn15124(m, l)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn15910(m, cj, ck, 8987806, 206)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ai
	Fn15910(m, j, k, 8987806, 209)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	cn = Fn14297(m, u)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	E = ai
h:
	m.G0 = b + 48
	return E
n:
	w = 0
	goto o
p:
	F = 0
	goto q
a:
	return 0
r:
	Fn15026(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn15027(m, 8987806, 48, 8635208)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	G = 0
	Fn15028(m, 46, 524320, G, G)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	E = 0
	goto h
s:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if au == 0 {
		r = H
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	r = H
	goto g
u:
	Fn15026(m)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	Fn15027(m, 8987806, 119, 8635208)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ah = 0
	Fn15028(m, 46, 194, ah, ah)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	f = h
	g = c
	goto b
i:
	E = u
	goto h
v:
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn15910(m, cb, cc, 8987806, 206)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	Fn15910(m, i, d, 8987806, 209)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto i
t:
	aC = Fn15175(m, r)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	c = Fn15145(m, w, aC, F)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = Fn15031(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if c != 0 {
		goto w
	}
	o = r
x:
	x = 0
	I = base.B2i32(n != x)
	aI = Fn15127(m, aH, o, x, x, I)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI <= 0 {
		goto y
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if n != 0 {
		goto z
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a3 = Fn15165(m, y, a2, b+20)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 <= 0 {
		goto A
	}
	if o == 0 {
		goto B
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	Q = a8
C:
	if Q&2097152 != 0 {
		goto D
	}
	if l2 != 0 {
		goto u
	}
	T = 0
	p = T
	s = T
d:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	d = Fn15174(m, bj)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if d <= 0 {
		goto E
	}
	if n == 0 {
		goto j
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bl == 0 {
		goto j
	}
	V = 1
	W = l0 + 16
F:
	q = 0
	C = V
	D = W
k:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if X == d {
		i = q
		goto e
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bt = Fn15139(m, bs, X)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if 0 < bt {
		i = q
		goto e
	}
	if n == 0 {
		goto G
	}
H:
	Fn15026(m)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	Fn15027(m, 8987806, 155, 8635208)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	Y = 0
	Fn15028(m, 46, 118, Y, Y)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	j = q
	k = d
	l = c
	goto c
w:
	o = c
	goto x
y:
	Fn15026(m)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Fn15027(m, 8987806, 79, 8635208)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	J = 0
	Fn15028(m, 46, 101, J, J)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	f = h
	g = c
	goto b
z:
	if y == 0 {
		goto I
	}
	aN = *(*int32)(unsafe.Add(a, uint32(y)))
	K = aN
J:
	aO = Fn15169(m, K)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	z = Fn16134(m, aO)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto K
	}
L:
	Fn15026(m)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Fn15027(m, 8987806, 86, 8635208)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	L = 0
	Fn15028(m, 46, 194, L, L)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	f = h
	g = c
	goto b
I:
	K = 0
	goto J
M:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+44))
	v = Fn15166(m, aV)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if v < 0 {
		goto N
	}
	if v == 0 {
		goto O
	}
	a0 = Fn16360(m, w, b, v, 0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 <= 0 {
		f = h
		g = c
		goto b
	}
	p = v
	s = b
	goto d
K:
	aR = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if aR != 0 {
		goto M
	}
	goto L
N:
	Fn15026(m)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	Fn15027(m, 8987806, 92, 8635208)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	N = 0
	Fn15028(m, 46, 524294, N, N)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	f = h
	g = c
	goto b
O:
	O = 0
	p = O
	s = O
	goto d
A:
	Fn15026(m)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	Fn15027(m, 8987806, 103, 8635208)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	P = 0
	Fn15028(m, 46, 102, P, P)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	f = h
	g = c
	goto b
B:
	Q = 0
	goto C
D:
	if l2 == 0 {
		goto P
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(S-17) < 4294967283 {
		goto l
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	be = Fn15141(m, bc, 17, S, bd)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be <= 0 {
		goto l
	}
	p = 0
	s = b + 20
	goto d
P:
	Fn15026(m)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	Fn15027(m, 8987806, 108, 8635208)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	R = 0
	Fn15028(m, 46, 200, R, R)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	f = h
	g = c
	goto b
l:
	Fn15026(m)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	Fn15027(m, 8987806, 115, 8635208)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	A = 0
	Fn15028(m, 46, 184, A, A)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	f = A
	g = c
	goto b
E:
	f = 0
	g = c
	goto b
j:
	t = Fn15905(m, d, 8987806, 130)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if t == 0 {
		goto Q
	}
	U = 1
	bn = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bo = Fn15143(m, bn, t)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo <= 0 {
		j = t
		k = d
		l = c
		goto c
	}
	B = l0 + 16
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bq != 0 {
		q = t
		C = U
		D = B
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = t
	if n != 0 {
		goto R
	}
	Fn15013(m)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	V = U
	W = B
	goto F
Q:
	j = 0
	k = d
	l = c
	goto c
R:
	q = 0
	C = 0
	D = B
	goto k
e:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bE = *(*int32)(unsafe.Add(a, uint32(D)))
	bF = Fn15127(m, bD, 0, bE, s, I)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if bF <= 0 {
		goto S
	}
	if n == 0 {
		goto f
	}
	aa = Fn14198(m, 23330376)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aa
	if aa == 0 {
		goto T
	}
	if o == 0 {
		goto U
	}
	bO = *(*int32)(unsafe.Add(a, uint32(o)+16))
	ac = bO
V:
	if ac&2097152 == 0 {
		goto m
	}
	if p != 0 {
		goto W
	}
X:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	bP = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ad = Fn15173(m, bP)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ad
	if ad != 0 {
		goto m
	}
	bR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Fn14223(m, bR)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	j = i
	k = d
	l = c
	goto c
Y:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn15910(m, bz, bA, 8987806, 159)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = q
	Fn15013(m)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	i = 0
	goto e
G:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if bv == 0 {
		goto Y
	}
	goto H
S:
	Fn15026(m)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	Fn15027(m, 8987806, 169, 8635208)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	Z = 0
	Fn15028(m, 46, 101, Z, Z)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	j = i
	k = d
	l = c
	goto c
f:
	Fn15124(m, c)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if C != 0 {
		goto v
	}
	Fn15910(m, i, d, 8987806, 209)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto i
T:
	Fn15026(m)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	Fn15027(m, 8987806, 175, 8635208)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	ab = 0
	Fn15028(m, 46, 524301, ab, ab)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	j = i
	k = d
	l = c
	goto c
m:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bV = Fn15163(m, bT, bU, b+20)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if bV <= 0 {
		goto Z
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(af)))
	if b2 != -1 {
		goto f
	}
	Fn14223(m, af)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	goto f
U:
	ac = 0
	goto V
W:
	base.MemoryCopy(m, b+20, s, p)
	goto X
Z:
	Fn15026(m)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	Fn15027(m, 8987806, 190, 8635208)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	ae = 0
	Fn15028(m, 46, 102, ae, ae)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Fn14223(m, b0)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	j = i
	k = d
	l = c
	goto c
}
func Fn14757(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, eQ, p, eR, ac, ad, ae, eS, cj, eT, af, y, ck, cl, cm, ag int32
	var cn, co, ah, ai, cp, cq, aj, ak, cr, al, am, cs, an, ao, ct, cu int32
	var cv, cw, cx, cy, cz, cA, eU, ap, cB, cC, aq, cD, ar, as, cE, at int32
	var au, cF, av, aw, cG, cH, z, eV, eW, eX, eY, eZ, e0, A, e1, B int32
	var e2, c, e3, e, e4, e5, f, e6, e7, e8, cI, ax, e9, ay, az, C int32
	var cJ, aA, q, D, E, r, aB, cK, cL, h, fa, F, cM, fb, fc, aC int32
	var fd, fe, ff, cN, fg, fh, fi, aD, aE, aF, fj, cO, fk, aG, G, cP int32
	var cQ, cR, aH, cS, cT, aI, aJ, cU, cV, aK, aL, cW, aM, aN, cX, aO int32
	var aP, cY, cZ, c0, c1, c2, c3, c4, c5, fl, aQ, c6, c7, aR, c8, aS int32
	var aT, c9, aU, aV, da, aW, aX, db, dc, aY, aZ, a0, a1, fm, dd, fn int32
	var a2, H, de, df, dg, a3, dh, di, a4, a5, dj, dk, a6, a7, dl, a8 int32
	var a9, dm, ba, bb, dn, do, dp, dq, dr, ds, dt, du, fo, bc, dv, dw int32
	var bd, dx, be, bf, dy, bg, bh, dz, bi, bj, dA, dB, bk, b, fp, fq int32
	var dC, bl, dD, fr, fs, bm, dE, ft, fu, dF, fv, dG, dH, bn, fw, g int32
	var I, i, j, s, d, J, K, L, N, t, O, dI, dJ, dK, fx, dL int32
	var bo, bp, bq, dM, dN, dO, br, bs, dP, bt, dQ, dR, fy, fz, bu, dS int32
	var dT, dU, dV, dW, bv, dX, fA, dY, dZ, u, fB, fC, k, bw, v, bx int32
	var by, bz, bA, w, x, bB, d0, l, d1, bC, fD, d2, fE, bD, fF, d3 int32
	var fG, P, d4, fH, fI, d5, fJ, fK, bE, d6, Q, d7, fL, fM, d8, fN int32
	var fO, bF, bG, bH, d9, ea, R, eb, ec, bI, ed, bJ, bK, ee, bL, bM int32
	var ef, bN, bO, eg, eh, ei, fP, ej, bP, fQ, S, ek, T, bQ, bR, el int32
	var em, fR, fS, bS, bT, bU, en, fT, fU, bV, fV, fW, eo, ep, eq, fX int32
	var er, bW, fY, U, es, V, bX, bY, et, eu, fZ, f0, bZ, b0, b1, ev int32
	var f1, f2, b2, f3, f4, ew, ex, W, f5, X, b3, f6, ey, b4, ez, f7 int32
	var f8, eA, f9, eB, b5, ga, Y, eC, Z, b6, b7, eD, eE, gb, gc, b8 int32
	var b9, ca, eF, gd, ge, cb, gf, gg, eG, eH, gh, gi, n, eI, gj, eJ int32
	var cc, gk, aa, eK, ab, cd, ce, eL, eM, gl, gm, cf, cg, ch, eN, gn int32
	var gp, ci, gq, gr, eO, eP int32
	_ = fv
	o = 0
	Fn14384(m, l3)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	p = Fn14386(m, l3)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	if p == 0 {
		n = o
		goto c
	}
	ac = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ae = ad - 1
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if eS&4 != 0 {
		goto A
	}
	if ad == 0 {
		goto B
	}
	eU = *(*int32)(unsafe.Add(a, uint32(l2)))
	ap = *(*int32)(unsafe.Add(a, uint32(eU+ae<<2)))
	cB = 0
	cC = 16
	aq = int32(uint32(ap) >> (uint(cC) % 32))
	if aq != 0 {
		goto C
	}
	cD = cB
D:
	if aq != 0 {
		goto E
	}
	ar = ap
F:
	as = int32(uint32(ar) >> 8)
	if as != 0 {
		goto G
	}
	cE = 0
H:
	if as != 0 {
		goto I
	}
	at = ar
J:
	au = int32(uint32(at) >> 4)
	if au != 0 {
		goto K
	}
	cF = 0
L:
	if au != 0 {
		goto M
	}
	av = at
N:
	aw = int32(uint32(av) >> 2)
	if aw != 0 {
		goto O
	}
	cG = 0
P:
	if aw != 0 {
		goto Q
	}
	cH = av
R:
	z = ae<<5 | base.B2i32(ap != cB) | cD | cE | cF | cG + base.B2i32(1 < uint32(cH))
e:
	if z < 2 {
		n = o
		goto c
	}
S:
	eV = Fn14747(m, p, z-1, -1, 0, l3)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	if eV == 0 {
		n = o
		goto c
	}
	eX = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if eX == 0 {
		goto S
	}
	eY = Fn14756(m, l0, l1, p, l2, l3)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	if eY == 0 {
		n = o
		goto c
	}
	Fn14384(m, l3)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	A = Fn14386(m, l3)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	B = Fn14386(m, l3)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	c = Fn14386(m, l3)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	e = Fn14386(m, l3)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	e5 = m.G0
	f = e5 - 32
	m.G0 = f
	e6 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if e6 <= 0 {
		goto T
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	cI = e8 & 1
U:
	if cI == 0 {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if ax <= 0 {
		goto V
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	ay = 0
	az = ax
	C = ax << 5
W:
	cJ = az - 1
	aA = *(*int32)(unsafe.Add(a, uint32(e9+cJ<<2)))
	if aA != 0 {
		goto X
	}
	h = ay
Y:
	if 1 < az {
		ay = h
		az = cJ
		C = C - 32
		goto W
	}
	if h <= 0 {
		F = h
		goto f
	}
	fa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 661 < fa {
		goto d
	}
	if 5 < uint32(h) {
		goto d
	}
	F = h
f:
	cM = -1
	*(*int32)(unsafe.Add(a, uint32(f+F<<2))) = cM
	if F != cM {
		goto Z
	}
d:
	Fn15026(m)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	Fn15027(m, 8982210, 389, 8879758)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	aC = 0
	Fn15028(m, 3, 106, aC, aC)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	cN = aC
aa:
	m.G0 = f + 32
	if cN == 0 {
		goto b
	}
	fg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if fg == 0 {
		goto b
	}
	fh = Fn14411(m, e, l2)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	if fh == 0 {
		goto b
	}
	aD = 0
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = aE - 1
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if fj&4 != 0 {
		goto ab
	}
	if aE == 0 {
		goto ac
	}
	fl = *(*int32)(unsafe.Add(a, uint32(c)))
	aQ = *(*int32)(unsafe.Add(a, uint32(fl+aF<<2)))
	c6 = 0
	c7 = 16
	aR = int32(uint32(aQ) >> (uint(c7) % 32))
	if aR != 0 {
		goto ad
	}
	c8 = c6
ae:
	if aR != 0 {
		goto af
	}
	aS = aQ
ag:
	aT = int32(uint32(aS) >> 8)
	if aT != 0 {
		goto ah
	}
	c9 = 0
ai:
	if aT != 0 {
		goto aj
	}
	aU = aS
ak:
	aV = int32(uint32(aU) >> 4)
	if aV != 0 {
		goto al
	}
	da = 0
am:
	if aV != 0 {
		goto an
	}
	aW = aU
ao:
	aX = int32(uint32(aW) >> 2)
	if aX != 0 {
		goto ap
	}
	db = 0
aq:
	if aX != 0 {
		goto ar
	}
	dc = aW
as:
	aY = aF<<5 | base.B2i32(aQ != c6) | c8 | c9 | da | db + base.B2i32(1 < uint32(dc))
g:
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a1 = a0 - 1
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if fm&4 != 0 {
		goto at
	}
	if a0 == 0 {
		goto au
	}
	fo = *(*int32)(unsafe.Add(a, uint32(e)))
	bc = *(*int32)(unsafe.Add(a, uint32(fo+a1<<2)))
	dv = 0
	dw = 16
	bd = int32(uint32(bc) >> (uint(dw) % 32))
	if bd != 0 {
		goto av
	}
	dx = dv
aw:
	if bd != 0 {
		goto ax
	}
	be = bc
ay:
	bf = int32(uint32(be) >> 8)
	if bf != 0 {
		goto az
	}
	dy = 0
aA:
	if bf != 0 {
		goto aB
	}
	bg = be
aC:
	bh = int32(uint32(bg) >> 4)
	if bh != 0 {
		goto aD
	}
	dz = 0
aE:
	if bh != 0 {
		goto aF
	}
	bi = bg
aG:
	bj = int32(uint32(bi) >> 2)
	if bj != 0 {
		goto aH
	}
	dA = 0
aI:
	if bj != 0 {
		goto aJ
	}
	dB = bi
aK:
	bk = a1<<5 | base.B2i32(bc != dv) | dx | dy | dz | dA + base.B2i32(1 < uint32(dB))
h:
	b = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	fp = Fn14412(m, c, b)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	if fp == 0 {
		goto b
	}
	dC = *(*int32)(unsafe.Add(a, uint32(c)))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if b <= bl {
		goto i
	}
	dD = (b - bl) << 2
	if dD == 0 {
		goto i
	}
	base.MemoryFill(m, dC+bl<<2, int32(0), dD)
i:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	fr = Fn14412(m, A, b)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	if fr == 0 {
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = 1
	if b < 2 {
		goto j
	}
	dE = b<<2 - 4
	if dE == 0 {
		goto j
	}
	base.MemoryFill(m, bm+4, int32(0), dE)
j:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = b
	ft = Fn14412(m, B, b)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	if ft == 0 {
		goto b
	}
	dF = *(*int32)(unsafe.Add(a, uint32(B)))
	fv = base.B2i32(b <= 0)
	if b <= 0 {
		goto k
	}
	dG = b << 2
	if dG == 0 {
		goto k
	}
	base.MemoryFill(m, dF, int32(0), dG)
k:
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = b
	dH = 1
	bn = b - dH
	fw = *(*int32)(unsafe.Add(a, uint32(e)))
	g = dC
	I = aY
	i = bm
	j = bk
	s = c
	d = A
	J = B
	K = e
	L = dF
	N = fw
l:
	if I == 0 {
		goto m
	}
	t = I
aL:
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if O&1 == 0 {
		goto aM
	}
	if 32 < t {
		u = t
		goto aN
	}
	dY = O
	dZ = t
aO:
	switch dY {
	case 0:
		goto b
	case 1:
		goto aP
	default:
		u = dZ
	}
aN:
	if j <= u {
		goto aQ
	}
	fB = *(*int32)(unsafe.Add(a, uint32(s)))
	fC = *(*int32)(unsafe.Add(a, uint32(d)))
	k = N
	bw = j
	v = L
	bx = K
	by = J
	bz = d
	bA = s
	w = fC
	x = fB
	bB = u
aR:
	if b <= 0 {
		goto n
	}
	if bn == 0 {
		goto aS
	}
	d0 = 0
	l = d0
	d1 = d0
aT:
	bC = l + k
	fD = *(*int32)(unsafe.Add(a, uint32(bC)))
	d2 = l + x
	fE = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = fD ^ fE
	bD = l + v
	fF = *(*int32)(unsafe.Add(a, uint32(bD)))
	d3 = l + w
	fG = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = fF ^ fG
	P = 4
	d4 = bC + P
	fH = *(*int32)(unsafe.Add(a, uint32(d4)))
	fI = *(*int32)(unsafe.Add(a, uint32(d2+P)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = fH ^ fI
	d5 = bD + P
	fJ = *(*int32)(unsafe.Add(a, uint32(d5)))
	fK = *(*int32)(unsafe.Add(a, uint32(d3+P)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = fJ ^ fK
	bE = d1 + 2
	if b&2147483646 != bE {
		l = l + 8
		d1 = bE
		goto aT
	}
	if b&dH == 0 {
		goto n
	}
	d6 = bE
aU:
	Q = d6 << 2
	d7 = k + Q
	fL = *(*int32)(unsafe.Add(a, uint32(d7)))
	fM = *(*int32)(unsafe.Add(a, uint32(Q+x)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = fL ^ fM
	d8 = Q + v
	fN = *(*int32)(unsafe.Add(a, uint32(d8)))
	fO = *(*int32)(unsafe.Add(a, uint32(Q+w)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = fN ^ fO
n:
	if j != u {
		g = k
		I = bw
		i = v
		j = bB
		s = bx
		d = by
		J = bz
		K = bA
		L = w
		N = x
		goto l
	}
	bF = base.I32_div_s(bw-1, int32(32))
	bG = k + bF<<2
	bH = bF
	d9 = (bF ^ -1) << 5
aV:
	ea = d9 + 32
	R = *(*int32)(unsafe.Add(a, uint32(bG)))
	if bH == 0 {
		goto aW
	}
	if R == 0 {
		bG = bG - 4
		bH = bH - 1
		d9 = ea
		goto aV
	}
aW:
	eb = 0
	ec = 16
	bI = int32(uint32(R) >> (uint(ec) % 32))
	if bI != 0 {
		goto aX
	}
	ed = eb
aY:
	if bI != 0 {
		goto aZ
	}
	bJ = R
a0:
	bK = int32(uint32(bJ) >> 8)
	if bK != 0 {
		goto a1
	}
	ee = 0
a2:
	if bK != 0 {
		goto a3
	}
	bL = bJ
a4:
	bM = int32(uint32(bL) >> 4)
	if bM != 0 {
		goto a5
	}
	ef = 0
a6:
	if bM != 0 {
		goto a7
	}
	bN = bL
a8:
	bO = int32(uint32(bN) >> 2)
	if bO != 0 {
		goto a9
	}
	eg = 0
ba:
	if bO != 0 {
		goto bb
	}
	eh = bN
bc:
	g = k
	I = base.B2i32(R != eb) | ed | ee | ef | eg + base.B2i32(1 < uint32(eh)) - ea
	i = v
	j = bB
	s = bx
	d = by
	J = bz
	K = bA
	L = w
	N = x
	goto l
a:
	return 0
c:
	if l3 != 0 {
		goto bd
	}
o:
	return n
A:
	cj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 0 < cj {
		goto be
	}
	cz = ac
bf:
	if ad != 0 {
		goto bg
	}
	cA = 0
bh:
	z = cA
	goto e
be:
	eT = *(*int32)(unsafe.Add(a, uint32(l2)))
	af = eT
	y = ae
	ck = ac
	cl = cj
	cm = ac
bi:
	if y != 0 {
		goto bj
	}
	ag = -1
bk:
	cn = 0
	co = 16
	ah = *(*int32)(unsafe.Add(a, uint32(af)))
	ai = int32(uint32(ah) >> (uint(co) % 32))
	if ai != 0 {
		goto bl
	}
	cp = cn
bm:
	cq = 0
	if ai != 0 {
		goto bn
	}
	aj = ah
bo:
	ak = int32(uint32(aj) >> 8)
	if ak != 0 {
		goto bp
	}
	cr = cq
bq:
	if ak != 0 {
		goto br
	}
	al = aj
bs:
	am = int32(uint32(al) >> 4)
	if am != 0 {
		goto bt
	}
	cs = 0
bu:
	if am != 0 {
		goto bv
	}
	an = al
bw:
	ao = int32(uint32(an) >> 2)
	if ao != 0 {
		goto bx
	}
	ct = 0
by:
	if ao != 0 {
		goto bz
	}
	cu = an
bA:
	if y != 0 {
		goto bB
	}
	cv = cp | base.B2i32(ah != cq) | cr | cs | ct + base.B2i32(1 < uint32(cu))
bC:
	cw = (ag^-1)&32 + ck + cv
	cx = 1
	cy = cl - cx
	if cy != 0 {
		af = af + 4
		y = y - cx
		ck = cw
		cl = cy
		cm = ag
		goto bi
	}
	cz = cw
	goto bf
bj:
	ag = cm
	goto bk
bl:
	cp = co
	goto bm
bn:
	aj = ai
	goto bo
bp:
	cr = 8
	goto bq
br:
	al = ak
	goto bs
bt:
	cs = 4
	goto bu
bv:
	an = am
	goto bw
bx:
	ct = 2
	goto by
bz:
	cu = ao
	goto bA
bB:
	cv = cn
	goto bC
bg:
	cA = cz
	goto bh
B:
	z = 0
	goto e
C:
	cD = cC
	goto D
E:
	ar = aq
	goto F
G:
	cE = 8
	goto H
I:
	at = as
	goto J
K:
	cF = 4
	goto L
M:
	av = au
	goto N
O:
	cG = 2
	goto P
Q:
	cH = aw
	goto R
aP:
	W = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if 0 < W {
		goto bD
	}
	ez = W
bE:
	if ez == 0 {
		goto bF
	}
bG:
	f7 = Fn14411(m, l0, d)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	if l3 != 0 {
		goto bH
	}
p:
	if f7 == 0 {
		n = o
		goto c
	}
	gh = Fn14756(m, l0, l0, p, l2, l3)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	n = base.B2i32(gh != 0)
	goto c
b:
	if l3 != 0 {
		goto bI
	}
q:
	if l3 != 0 {
		goto bJ
	}
r:
	return 0
Z:
	fe = Fn14752(m, c, l0, f)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	cN = fe
	goto aa
T:
	cI = 0
	goto U
V:
	F = 0
	goto f
X:
	q = ay
	D = -2147483648
	E = 32
bK:
	if D&aA != 0 {
		goto bL
	}
	r = q
bM:
	if int32(uint32(D)>>1)&aA != 0 {
		goto bN
	}
	aB = r
bO:
	cK = 2
	cL = E - cK
	if cL != 0 {
		q = aB
		D = int32(uint32(D) >> (uint(cK) % 32))
		E = cL
		goto bK
	}
	h = aB
	goto Y
bL:
	if q <= 5 {
		goto bP
	}
bQ:
	r = q + 1
	goto bM
bP:
	*(*int32)(unsafe.Add(a, uint32(f+q<<2))) = C + E - 33
	goto bQ
bN:
	if r <= 5 {
		goto bR
	}
bS:
	aB = r + 1
	goto bO
bR:
	*(*int32)(unsafe.Add(a, uint32(f+r<<2))) = C + E - 34
	goto bS
ab:
	cO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 < cO {
		goto bT
	}
	c4 = aD
bU:
	if aE != 0 {
		goto bV
	}
	c5 = 0
bW:
	aY = c5
	goto g
bT:
	fk = *(*int32)(unsafe.Add(a, uint32(c)))
	aG = fk
	G = aF
	cP = aD
	cQ = cO
	cR = aD
bX:
	if G != 0 {
		goto bY
	}
	aH = -1
bZ:
	cS = 0
	cT = 16
	aI = *(*int32)(unsafe.Add(a, uint32(aG)))
	aJ = int32(uint32(aI) >> (uint(cT) % 32))
	if aJ != 0 {
		goto b0
	}
	cU = cS
b1:
	cV = 0
	if aJ != 0 {
		goto b2
	}
	aK = aI
b3:
	aL = int32(uint32(aK) >> 8)
	if aL != 0 {
		goto b4
	}
	cW = cV
b5:
	if aL != 0 {
		goto b6
	}
	aM = aK
b7:
	aN = int32(uint32(aM) >> 4)
	if aN != 0 {
		goto b8
	}
	cX = 0
b9:
	if aN != 0 {
		goto ca
	}
	aO = aM
cb:
	aP = int32(uint32(aO) >> 2)
	if aP != 0 {
		goto cc
	}
	cY = 0
cd:
	if aP != 0 {
		goto ce
	}
	cZ = aO
cf:
	if G != 0 {
		goto cg
	}
	c0 = cU | base.B2i32(aI != cV) | cW | cX | cY + base.B2i32(1 < uint32(cZ))
ch:
	c1 = (aH^-1)&32 + cP + c0
	c2 = 1
	c3 = cQ - c2
	if c3 != 0 {
		aG = aG + 4
		G = G - c2
		cP = c1
		cQ = c3
		cR = aH
		goto bX
	}
	c4 = c1
	goto bU
bY:
	aH = cR
	goto bZ
b0:
	cU = cT
	goto b1
b2:
	aK = aJ
	goto b3
b4:
	cW = 8
	goto b5
b6:
	aM = aL
	goto b7
b8:
	cX = 4
	goto b9
ca:
	aO = aN
	goto cb
cc:
	cY = 2
	goto cd
ce:
	cZ = aP
	goto cf
cg:
	c0 = cS
	goto ch
bV:
	c5 = c4
	goto bW
ac:
	aY = 0
	goto g
ad:
	c8 = c7
	goto ae
af:
	aS = aR
	goto ag
ah:
	c9 = 8
	goto ai
aj:
	aU = aT
	goto ak
al:
	da = 4
	goto am
an:
	aW = aV
	goto ao
ap:
	db = 2
	goto aq
ar:
	dc = aX
	goto as
at:
	dd = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 0 < dd {
		goto ci
	}
	dt = aZ
cj:
	if a0 != 0 {
		goto ck
	}
	du = 0
cl:
	bk = du
	goto h
ci:
	fn = *(*int32)(unsafe.Add(a, uint32(e)))
	a2 = fn
	H = a1
	de = aZ
	df = dd
	dg = aZ
cm:
	if H != 0 {
		goto cn
	}
	a3 = -1
co:
	dh = 0
	di = 16
	a4 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a5 = int32(uint32(a4) >> (uint(di) % 32))
	if a5 != 0 {
		goto cp
	}
	dj = dh
cq:
	dk = 0
	if a5 != 0 {
		goto cr
	}
	a6 = a4
cs:
	a7 = int32(uint32(a6) >> 8)
	if a7 != 0 {
		goto ct
	}
	dl = dk
cu:
	if a7 != 0 {
		goto cv
	}
	a8 = a6
cw:
	a9 = int32(uint32(a8) >> 4)
	if a9 != 0 {
		goto cx
	}
	dm = 0
cy:
	if a9 != 0 {
		goto cz
	}
	ba = a8
cA:
	bb = int32(uint32(ba) >> 2)
	if bb != 0 {
		goto cB
	}
	dn = 0
cC:
	if bb != 0 {
		goto cD
	}
	do = ba
cE:
	if H != 0 {
		goto cF
	}
	dp = dj | base.B2i32(a4 != dk) | dl | dm | dn + base.B2i32(1 < uint32(do))
cG:
	dq = (a3^-1)&32 + de + dp
	dr = 1
	ds = df - dr
	if ds != 0 {
		a2 = a2 + 4
		H = H - dr
		de = dq
		df = ds
		dg = a3
		goto cm
	}
	dt = dq
	goto cj
cn:
	a3 = dg
	goto co
cp:
	dj = di
	goto cq
cr:
	a6 = a5
	goto cs
ct:
	dl = 8
	goto cu
cv:
	a8 = a7
	goto cw
cx:
	dm = 4
	goto cy
cz:
	ba = a9
	goto cA
cB:
	dn = 2
	goto cC
cD:
	do = bb
	goto cE
cF:
	dp = dh
	goto cG
ck:
	du = dt
	goto cl
au:
	bk = 0
	goto h
av:
	dx = dw
	goto aw
ax:
	be = bd
	goto ay
az:
	dy = 8
	goto aA
aB:
	bg = bf
	goto aC
aD:
	dz = 4
	goto aE
aF:
	bi = bh
	goto aG
aH:
	dA = 2
	goto aI
aJ:
	dB = bj
	goto aK
m:
	fA = *(*int32)(unsafe.Add(a, uint32(g)))
	dY = fA
	dZ = 0
	goto aO
aM:
	dI = *(*int32)(unsafe.Add(a, uint32(i)))
	dJ = 0 - dI&1
	dK = *(*int32)(unsafe.Add(a, uint32(l2)))
	fx = *(*int32)(unsafe.Add(a, uint32(dK)))
	dL = dJ&fx ^ dI
	if 2 <= b {
		goto cH
	}
	dT = O
	dU = dL
	dV = 0
cI:
	dW = dV << 2
	bv = 1
	*(*int32)(unsafe.Add(a, uint32(g+dW))) = int32(uint32(dT) >> (uint(bv) % 32))
	*(*int32)(unsafe.Add(a, uint32(dW+i))) = int32(uint32(dU) >> (uint(bv) % 32))
	dX = t - bv
	if dX != 0 {
		t = dX
		goto aL
	}
	goto m
cH:
	bo = g
	bp = dK + 4
	bq = i
	dM = O
	dN = dL
	dO = bn
cJ:
	br = 1
	bs = 4
	dP = bo + bs
	bt = *(*int32)(unsafe.Add(a, uint32(dP)))
	dQ = 31
	*(*int32)(unsafe.Add(a, uint32(bo))) = int32(uint32(dM)>>(uint(br)%32)) | bt<<(uint(dQ)%32)
	dR = bq + bs
	fy = *(*int32)(unsafe.Add(a, uint32(dR)))
	fz = *(*int32)(unsafe.Add(a, uint32(bp)))
	bu = fy ^ fz&dJ
	*(*int32)(unsafe.Add(a, uint32(bq))) = bu<<(uint(dQ)%32) | int32(uint32(dN)>>(uint(br)%32))
	dS = dO - br
	if dS != 0 {
		bo = dP
		bp = bp + bs
		bq = dR
		dM = bt
		dN = bu
		dO = dS
		goto cJ
	}
	dT = bt
	dU = bu
	dV = bn
	goto cI
aQ:
	k = g
	bw = u
	v = i
	bx = s
	by = d
	bz = J
	bA = K
	w = L
	x = N
	bB = j
	goto aR
aS:
	d6 = 0
	goto aU
aX:
	ed = ec
	goto aY
aZ:
	bJ = bI
	goto a0
a1:
	ee = 8
	goto a2
a3:
	bL = bK
	goto a4
a5:
	ef = 4
	goto a6
a7:
	bN = bM
	goto a8
a9:
	eg = 2
	goto ba
bb:
	eh = bO
	goto bc
bI:
	ei = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	if ei != 0 {
		goto cK
	}
	fP = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	ej = fP - 1
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = ej
	bP = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	fQ = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	S = *(*int32)(unsafe.Add(a, uint32(fQ+ej<<2)))
	if uint32(bP) <= uint32(S) {
		goto s
	}
	ek = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	T = bP - S
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = ek - T
	bQ = 1
	bR = (ek - bQ) & 15
	if T&bQ == 0 {
		bS = T
		bT = bR
		goto t
	}
	el = 1
	em = T - el
	if bR != 0 {
		bS = em
		bT = bR - el
		goto t
	}
	fR = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = fS
	bS = em
	bT = 15
t:
	if bP == S+bQ {
		goto s
	}
	bU = bT
	en = bS
cL:
	if bU == 0 {
		goto cM
	}
	bV = bU - 1
cN:
	if bV != 0 {
		goto cO
	}
	fV = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = fW
	eo = 15
cP:
	ep = en - 2
	if ep != 0 {
		bU = eo
		en = ep
		goto cL
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l3)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = S
	goto q
cK:
	*(*int32)(unsafe.Add(a, uint32(l3)+36)) = ei - 1
	goto q
cM:
	fT = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = fU
	bV = 15
	goto cN
cO:
	eo = bV - 1
	goto cP
bJ:
	eq = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	if eq != 0 {
		goto cQ
	}
	fX = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	er = fX - 1
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = er
	bW = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	fY = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	U = *(*int32)(unsafe.Add(a, uint32(fY+er<<2)))
	if uint32(bW) <= uint32(U) {
		goto u
	}
	es = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	V = bW - U
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = es - V
	bX = 1
	bY = (es - bX) & 15
	if V&bX == 0 {
		bZ = V
		b0 = bY
		goto v
	}
	et = 1
	eu = V - et
	if bY != 0 {
		bZ = eu
		b0 = bY - et
		goto v
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = f0
	bZ = eu
	b0 = 15
v:
	if bW == U+bX {
		goto u
	}
	b1 = b0
	ev = bZ
cR:
	if b1 == 0 {
		goto cS
	}
	b2 = b1 - 1
cT:
	if b2 != 0 {
		goto cU
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = f4
	ew = 15
cV:
	ex = ev - 2
	if ex != 0 {
		b1 = ew
		ev = ex
		goto cR
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l3)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = U
	goto r
cQ:
	*(*int32)(unsafe.Add(a, uint32(l3)+36)) = eq - 1
	goto r
cS:
	f1 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = f2
	b2 = 15
	goto cT
cU:
	ew = b2 - 1
	goto cV
bD:
	f5 = *(*int32)(unsafe.Add(a, uint32(d)))
	X = W
	b3 = f5 + W<<2 - 4
cW:
	f6 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if f6 != 0 {
		b4 = X
		goto cX
	}
	ey = 1
	if ey < X {
		X = X - ey
		b3 = b3 - 4
		goto cW
	}
	b4 = 0
cX:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b4
	ez = b4
	goto bE
bF:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	goto bG
bH:
	eA = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	if eA != 0 {
		goto cY
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	eB = f9 - 1
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = eB
	b5 = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	ga = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(ga+eB<<2)))
	if uint32(b5) <= uint32(Y) {
		goto w
	}
	eC = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	Z = b5 - Y
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = eC - Z
	b6 = 1
	b7 = (eC - b6) & 15
	if Z&b6 == 0 {
		b8 = Z
		b9 = b7
		goto x
	}
	eD = 1
	eE = Z - eD
	if b7 != 0 {
		b8 = eE
		b9 = b7 - eD
		goto x
	}
	gb = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = gc
	b8 = eE
	b9 = 15
x:
	if b5 == Y+b6 {
		goto w
	}
	ca = b9
	eF = b8
cZ:
	if ca == 0 {
		goto c0
	}
	cb = ca - 1
c1:
	if cb != 0 {
		goto c2
	}
	gf = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = gg
	eG = 15
c3:
	eH = eF - 2
	if eH != 0 {
		ca = eG
		eF = eH
		goto cZ
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l3)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = Y
	goto p
cY:
	*(*int32)(unsafe.Add(a, uint32(l3)+36)) = eA - 1
	goto p
c0:
	gd = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = ge
	cb = 15
	goto c1
c2:
	eG = cb - 1
	goto c3
bd:
	eI = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	if eI != 0 {
		goto c4
	}
	gj = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	eJ = gj - 1
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = eJ
	cc = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	gk = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	aa = *(*int32)(unsafe.Add(a, uint32(gk+eJ<<2)))
	if uint32(cc) <= uint32(aa) {
		goto y
	}
	eK = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	ab = cc - aa
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = eK - ab
	cd = 1
	ce = (eK - cd) & 15
	if ab&cd == 0 {
		cf = ab
		cg = ce
		goto z
	}
	eL = 1
	eM = ab - eL
	if ce != 0 {
		cf = eM
		cg = ce - eL
		goto z
	}
	gl = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = gm
	cf = eM
	cg = 15
z:
	if cc == aa+cd {
		goto y
	}
	ch = cg
	eN = cf
c5:
	if ch == 0 {
		goto c6
	}
	ci = ch - 1
c7:
	if ci != 0 {
		goto c8
	}
	gq = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(gq)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = gr
	eO = 15
c9:
	eP = eN - 2
	if eP != 0 {
		ch = eO
		eN = eP
		goto c5
	}
y:
	*(*int32)(unsafe.Add(a, uint32(l3)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = aa
	goto o
c4:
	*(*int32)(unsafe.Add(a, uint32(l3)+36)) = eI - 1
	goto o
c6:
	gn = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = gp
	ci = 15
	goto c7
c8:
	eO = ci - 1
	goto c9
}
func Fn14888(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var am, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, bN, fI, fJ, fK, fL int32
	var fM, bO, fN, fO, G, bP, i, fP, b, fQ, fR, fS, fT, fU, fV, bQ int32
	var fW, bR, fX, bS, fY, bT, fZ, bU, f0, bV, f1, bW, f2, bX, f3, bY int32
	var f4, r, f5, h, f6, g, f7, f8, f9, ga, gb, an, ao, ap, gc, bZ int32
	var gd, aq, ag, b0, b1, b2, ar, b3, b4, as, at, b5, b6, au, av, b7 int32
	var aw, ax, b8, ay, az, b9, ca, cb, cc, cd, ce, cf, cg, ge, aA, ch int32
	var ci, aB, cj, aC, aD, ck, aE, aF, cl, aG, aH, cm, cn, z, co, aI int32
	var H, gf, gg, gh, gi, gj, gk, gl, aJ, aK, aL, gm, cp, gn, aM, ah int32
	var cq, cr, cs, aN, ct, cu, aO, aP, cv, cw, aQ, aR, cx, aS, aT, cy int32
	var aU, aV, cz, cA, cB, cC, cD, cE, cF, cG, gp, aW, cH, cI, aX, cJ int32
	var aY, aZ, cK, a0, a1, cL, a2, a3, cM, cN, a4, gq, gr, gs, gt, gu int32
	var gv, gw, gx, gy, gz, gA, gB, a5, cO, gC, gD, gE, a6, a7, gF, cP int32
	var gG, I, j, cQ, gH, cR, gI, cS, gJ, cT, gK, cU, gL, cV, cW, X int32
	var J, cX, gM, cY, cZ, gN, c0, a8, gO, c1, c2, c3, gP, c4, a9, c5 int32
	var c6, ba, gQ, c7, c8, c9, gR, y, gS, gT, c, gU, gV, gW, gX, gY int32
	var gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he int32
	var hf, hg, hh, hi, hj, hk, da, hl, db, hm, hn, ho, dc, hp, hq, hr int32
	var hs, ht, hu, bb, dd, de, bc, bd, be, df, hv, hw, hx, Y, ai, A int32
	var s, bf, hy, dg, hz, K, k, dh, hA, di, hB, dj, hC, dk, hD, dl int32
	var hE, dm, dn, Z, L, do, hF, dp, dq, hG, dr, bg, hH, ds, dt, du int32
	var hI, dv, bh, dw, dx, bi, hJ, dy, dz, dA, hK, B, t, bj, hL, dB int32
	var hM, N, l, dC, hN, dD, hO, dE, hP, dF, hQ, dG, hR, dH, dI, aa int32
	var O, dJ, hS, dK, dL, hT, dM, bk, hU, dN, dO, dP, hV, dQ, bl, dR int32
	var dS, bm, hW, dT, dU, dV, hX, C, u, bn, hY, dW, hZ, P, n, dX int32
	var h0, dY, h1, dZ, h2, d0, h3, d1, h4, d2, d3, ab, Q, d4, h5, d5 int32
	var d6, h6, d7, bo, h7, d8, d9, ea, h8, eb, bp, ec, ed, bq, h9, ee int32
	var ef, eg, ia, eh, ib, ei, ic, id, ej, ie, ig, ih, ii, ij, ik, br int32
	var ek, ac, D, v, bs, il, el, im, R, o, em, in, en, io, eo, ip int32
	var ep, iq, eq, ir, er, es, ad, S, et, is, eu, ev, it, ew, bt, iu int32
	var ex, ey, ez, iv, eA, bu, eB, eC, bv, iw, eD, eE, eF, ix, E, w int32
	var bw, iy, eG, iz, T, p, eH, iA, eI, iB, eJ, iC, eK, iD, eL, iE int32
	var eM, eN, ae, U, eO, iF, eP, eQ, iG, eR, bx, iH, eS, eT, eU, iI int32
	var eV, by, eW, eX, bz, iJ, eY, eZ, e0, iK, F, x, bA, iL, e1, iM int32
	var V, q, e2, iN, e3, iO, e4, iP, e5, iQ, e6, iR, e7, e8, af, W int32
	var e9, iS, fa, fb, iT, fc, bB, iU, fd, fe, ff, iV, fg, bC, fh, fi int32
	var bD, iW, fj, fk, fl, iX, fm, iY, fn, iZ, i0, fo, i1, i2, d, e int32
	var f, i3, i4, fp, i5, bE, bF, i6, i7, fq, i8, fr, bG, i9, aj, fs int32
	var ak, bH, bI, ft, fu, ja, jb, bJ, bK, bL, fv, jc, jd, bM, je, jf int32
	var fw, fx, al, jg int32
	am = 0
	fy = m.G0
	m.G0 = fy - 32
	fz = m.G0
	if fz < am {
		goto x
	}
	if l3 == 0 {
		goto d
	}
	fA = Fn14875(m, l0, l3)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	if fA == 0 {
		goto d
	}
	fC = Fn14871(m, l0, l1)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	al = fC
c:
	jg = m.G0
	m.G0 = jg + 32
	return al
x:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	fE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+4))
	if fF == 0 {
		goto y
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+4))
	if fK == 0 {
		goto z
	}
	Fn14384(m, l4)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	G = 524304
	bP = 169
	i = Fn14857(m, l0)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	if i == 0 {
		d = G
		e = am
		f = bP
		goto b
	}
	b = Fn14857(m, l0)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	if b == 0 {
		goto A
	}
	if l3 == 0 {
		goto B
	}
	fU = Fn14858(m, i, l3)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	if fU != 0 {
		goto e
	}
	d = G
	e = b
	f = 180
b:
	Fn15026(m)
	a = m.M
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	Fn15027(m, 8977750, f, 8615975)
	a = m.M
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	fp = 0
	Fn15028(m, 16, d, fp, fp)
	a = m.M
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	bE = e
	bF = am
f:
	Fn14854(m, i)
	a = m.M
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	Fn14855(m, bE)
	a = m.M
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	if l4 != 0 {
		goto C
	}
g:
	al = bF
	goto c
a:
	return 0
y:
	Fn15026(m)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	Fn15027(m, 8977750, 157, 8615975)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	bN = 0
	Fn15028(m, 16, 114, bN, bN)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	al = 0
	goto c
z:
	Fn15026(m)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	Fn15027(m, 8977750, 161, 8615975)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	bO = 0
	Fn15028(m, 16, 164, bO, bO)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	al = 0
	goto c
A:
	d = G
	e = 0
	f = bP
	goto b
e:
	bQ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	fW = *(*int32)(unsafe.Add(a, uint32(bQ)+16))
	*(*int32)(unsafe.Add(a, uint32(bQ)+16)) = fW | 4
	bR = *(*int32)(unsafe.Add(a, uint32(i)+12))
	fX = *(*int32)(unsafe.Add(a, uint32(bR)+16))
	*(*int32)(unsafe.Add(a, uint32(bR)+16)) = fX | 4
	bS = *(*int32)(unsafe.Add(a, uint32(i)+16))
	fY = *(*int32)(unsafe.Add(a, uint32(bS)+16))
	*(*int32)(unsafe.Add(a, uint32(bS)+16)) = fY | 4
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fZ = *(*int32)(unsafe.Add(a, uint32(bT)+16))
	*(*int32)(unsafe.Add(a, uint32(bT)+16)) = fZ | 4
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f0 = *(*int32)(unsafe.Add(a, uint32(bU)+16))
	*(*int32)(unsafe.Add(a, uint32(bU)+16)) = f0 | 4
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	f1 = *(*int32)(unsafe.Add(a, uint32(bV)+16))
	*(*int32)(unsafe.Add(a, uint32(bV)+16)) = f1 | 4
	bW = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f2 = *(*int32)(unsafe.Add(a, uint32(bW)+16))
	*(*int32)(unsafe.Add(a, uint32(bW)+16)) = f2 | 4
	bX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f3 = *(*int32)(unsafe.Add(a, uint32(bX)+16))
	*(*int32)(unsafe.Add(a, uint32(bX)+16)) = f3 | 4
	bY = *(*int32)(unsafe.Add(a, uint32(b)+16))
	f4 = *(*int32)(unsafe.Add(a, uint32(bY)+16))
	*(*int32)(unsafe.Add(a, uint32(bY)+16)) = f4 | 4
	r = Fn14386(m, l4)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	h = Fn14386(m, l4)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	g = Fn14386(m, l4)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	if g == 0 {
		goto D
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f9 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ga = Fn14480(m, r, f8, f9, l4)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	if ga == 0 {
		goto E
	}
	an = 0
	ao = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ap = ao - 1
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if gc&4 != 0 {
		goto F
	}
	if ao == 0 {
		goto G
	}
	ge = *(*int32)(unsafe.Add(a, uint32(r)))
	aA = *(*int32)(unsafe.Add(a, uint32(ge+ap<<2)))
	ch = 0
	ci = 16
	aB = int32(uint32(aA) >> (uint(ci) % 32))
	if aB != 0 {
		goto H
	}
	cj = ch
I:
	if aB != 0 {
		goto J
	}
	aC = aA
K:
	aD = int32(uint32(aC) >> 8)
	if aD != 0 {
		goto L
	}
	ck = 0
M:
	if aD != 0 {
		goto N
	}
	aE = aC
O:
	aF = int32(uint32(aE) >> 4)
	if aF != 0 {
		goto P
	}
	cl = 0
Q:
	if aF != 0 {
		goto R
	}
	aG = aE
S:
	aH = int32(uint32(aG) >> 2)
	if aH != 0 {
		goto T
	}
	cm = 0
U:
	if aH != 0 {
		goto V
	}
	cn = aG
W:
	z = ap<<5 | base.B2i32(aA != ch) | cj | ck | cl | cm + base.B2i32(1 < uint32(cn))
h:
	co = 212
	aI = *(*int32)(unsafe.Add(a, uint32(r)+4))
	H = aI + 2
	gf = Fn14412(m, g, H)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	if gf == 0 {
		goto X
	}
	gh = Fn14412(m, h, H)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	if gh == 0 {
		goto Y
	}
	gj = Fn14411(m, g, l2)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	if gj == 0 {
		goto Z
	}
	gl = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = gl | 4
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aL = aK - 1
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if gm&4 != 0 {
		goto aa
	}
	if aK == 0 {
		goto ab
	}
	gp = *(*int32)(unsafe.Add(a, uint32(g)))
	aW = *(*int32)(unsafe.Add(a, uint32(gp+aL<<2)))
	cH = 0
	cI = 16
	aX = int32(uint32(aW) >> (uint(cI) % 32))
	if aX != 0 {
		goto ac
	}
	cJ = cH
ad:
	if aX != 0 {
		goto ae
	}
	aY = aW
af:
	aZ = int32(uint32(aY) >> 8)
	if aZ != 0 {
		goto ag
	}
	cK = 0
ah:
	if aZ != 0 {
		goto ai
	}
	a0 = aY
aj:
	a1 = int32(uint32(a0) >> 4)
	if a1 != 0 {
		goto ak
	}
	cL = 0
al:
	if a1 != 0 {
		goto am
	}
	a2 = a0
an:
	a3 = int32(uint32(a2) >> 2)
	if a3 != 0 {
		goto ao
	}
	cM = 0
ap:
	if a3 != 0 {
		goto aq
	}
	cN = a2
ar:
	a4 = aL<<5 | base.B2i32(aW != cH) | cJ | cK | cL | cM + base.B2i32(1 < uint32(cN))
i:
	if a4 <= z {
		goto as
	}
at:
	gr = Fn14451(m, g, g, r, l4)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	if gr != 0 {
		goto j
	}
	d = 524291
	e = b
	f = 240
	goto b
B:
	fR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fS = Fn14858(m, i, fR)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	if fS != 0 {
		goto e
	}
	d = G
	e = b
	f = 175
	goto b
D:
	d = 524291
	e = b
	f = 193
	goto b
E:
	d = 524291
	e = b
	f = 198
	goto b
F:
	bZ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if 0 < bZ {
		goto au
	}
	cf = an
av:
	if ao != 0 {
		goto aw
	}
	cg = 0
ax:
	z = cg
	goto h
au:
	gd = *(*int32)(unsafe.Add(a, uint32(r)))
	aq = gd
	ag = ap
	b0 = an
	b1 = bZ
	b2 = an
ay:
	if ag != 0 {
		goto az
	}
	ar = -1
aA:
	b3 = 0
	b4 = 16
	as = *(*int32)(unsafe.Add(a, uint32(aq)))
	at = int32(uint32(as) >> (uint(b4) % 32))
	if at != 0 {
		goto aB
	}
	b5 = b3
aC:
	b6 = 0
	if at != 0 {
		goto aD
	}
	au = as
aE:
	av = int32(uint32(au) >> 8)
	if av != 0 {
		goto aF
	}
	b7 = b6
aG:
	if av != 0 {
		goto aH
	}
	aw = au
aI:
	ax = int32(uint32(aw) >> 4)
	if ax != 0 {
		goto aJ
	}
	b8 = 0
aK:
	if ax != 0 {
		goto aL
	}
	ay = aw
aM:
	az = int32(uint32(ay) >> 2)
	if az != 0 {
		goto aN
	}
	b9 = 0
aO:
	if az != 0 {
		goto aP
	}
	ca = ay
aQ:
	if ag != 0 {
		goto aR
	}
	cb = b5 | base.B2i32(as != b6) | b7 | b8 | b9 + base.B2i32(1 < uint32(ca))
aS:
	cc = (ar^-1)&32 + b0 + cb
	cd = 1
	ce = b1 - cd
	if ce != 0 {
		aq = aq + 4
		ag = ag - cd
		b0 = cc
		b1 = ce
		b2 = ar
		goto ay
	}
	cf = cc
	goto av
az:
	ar = b2
	goto aA
aB:
	b5 = b4
	goto aC
aD:
	au = at
	goto aE
aF:
	b7 = 8
	goto aG
aH:
	aw = av
	goto aI
aJ:
	b8 = 4
	goto aK
aL:
	ay = ax
	goto aM
aN:
	b9 = 2
	goto aO
aP:
	ca = az
	goto aQ
aR:
	cb = b3
	goto aS
aw:
	cg = cf
	goto ax
G:
	z = 0
	goto h
H:
	cj = ci
	goto I
J:
	aC = aB
	goto K
L:
	ck = 8
	goto M
N:
	aE = aD
	goto O
P:
	cl = 4
	goto Q
R:
	aG = aF
	goto S
T:
	cm = 2
	goto U
V:
	cn = aH
	goto W
X:
	d = 524291
	e = b
	f = co
	goto b
Y:
	d = 524291
	e = b
	f = co
	goto b
Z:
	d = 524291
	e = b
	f = 228
	goto b
j:
	gt = Fn14744(m, g, aI)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	if gt == 0 {
		goto aT
	}
	gv = Fn14447(m, h, g, r)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	if gv == 0 {
		goto aU
	}
	gx = Fn14744(m, h, aI+1)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	if gx == 0 {
		goto aV
	}
	gz = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = gz | 4
	gA = Fn14447(m, g, h, r)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	if gA == 0 {
		goto aW
	}
	a5 = 0
	if z < a5 {
		a6 = a5
		goto k
	}
	cO = int32(uint32(z) >> 5)
	gC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if gC <= cO {
		a6 = a5
		goto k
	}
	gD = *(*int32)(unsafe.Add(a, uint32(h)))
	gE = *(*int32)(unsafe.Add(a, uint32(gD+cO<<2)))
	a6 = int32(uint32(gE)>>(uint(z)%32)) & 1
k:
	a7 = 0
	gF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gG = m.G0
	I = gG - 16
	if a6 != 0 {
		goto aX
	}
	j = a7
aY:
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = j
	cQ = j & (cP ^ gF)
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = cP ^ cQ
	gH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = gH ^ cQ
	cR = *(*int32)(unsafe.Add(a, uint32(g)+12))
	gI = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = j
	cS = j & (cR ^ gI)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = cR ^ cS
	gJ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = gJ ^ cS
	cT = *(*int32)(unsafe.Add(a, uint32(g)+16))
	gK = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = j
	cU = j & (cT ^ gK) & 4
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = cT ^ cU
	gL = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = gL ^ cU
	if H <= 0 {
		goto l
	}
	cV = *(*int32)(unsafe.Add(a, uint32(h)))
	cW = *(*int32)(unsafe.Add(a, uint32(g)))
	if H != 1 {
		goto aZ
	}
	c5 = a7
a0:
	c6 = c5 << 2
	ba = cV + c6
	gQ = *(*int32)(unsafe.Add(a, uint32(ba)))
	c7 = c6 + cW
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = j
	c9 = j & (c8 ^ gQ)
	*(*int32)(unsafe.Add(a, uint32(c7))) = c8 ^ c9
	gR = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = gR ^ c9
l:
	y = 297
	gS = *(*int32)(unsafe.Add(a, uint32(b)+8))
	gT = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	c = *(*int32)(unsafe.Add(a, uint32(gT)+4))
	gU = Fn14412(m, gS, c)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	if gU == 0 {
		goto a1
	}
	gW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	gX = Fn14412(m, gW, c)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	if gX == 0 {
		goto a2
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	g0 = Fn14412(m, gZ, c)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	if g0 == 0 {
		goto a3
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g3 = Fn14412(m, g2, c)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	if g3 == 0 {
		goto a4
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g6 = Fn14412(m, g5, c)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	if g6 == 0 {
		goto a5
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	g9 = Fn14412(m, g8, c)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	if g9 == 0 {
		goto a6
	}
	hb = *(*int32)(unsafe.Add(a, uint32(i)+8))
	hc = Fn14412(m, hb, c)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	if hc == 0 {
		goto a7
	}
	he = *(*int32)(unsafe.Add(a, uint32(i)+12))
	hf = Fn14412(m, he, c)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	if hf == 0 {
		goto a8
	}
	hh = *(*int32)(unsafe.Add(a, uint32(i)+16))
	hi = Fn14412(m, hh, c)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	if hi == 0 {
		goto a9
	}
	hk = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if hk == 0 {
		goto ba
	}
bb:
	ho = *(*int32)(unsafe.Add(a, uint32(l0)))
	dc = *(*int32)(unsafe.Add(a, uint32(ho)+212))
	if dc != 0 {
		goto bc
	}
	hr = Fn14858(m, b, i)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	if hr == 0 {
		bb = 0
		goto m
	}
	ht = Fn14877(m, l0, l1, b, l4)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	bb = base.B2i32(ht != 0)
m:
	if bb == 0 {
		goto bd
	}
	if z <= 0 {
		ac = 1
		goto be
	}
	dd = 1
	de = dd
	bc = z + dd
bf:
	bd = bc - 2
	be = 0
	if bd < be {
		Y = be
		goto n
	}
	df = int32(uint32(bd) >> 5)
	hv = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if hv <= df {
		Y = be
		goto n
	}
	hw = *(*int32)(unsafe.Add(a, uint32(g)))
	hx = *(*int32)(unsafe.Add(a, uint32(hw+df<<2)))
	Y = int32(uint32(hx)>>(uint(bd)%32)) & 1
n:
	ai = Y ^ de
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bf = 0
	hy = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(A)+4))
	hz = m.G0
	K = hz - 16
	if ai != 0 {
		goto bg
	}
	k = bf
bh:
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = k
	dh = k & (dg ^ hy)
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = dg ^ dh
	hA = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = hA ^ dh
	di = *(*int32)(unsafe.Add(a, uint32(A)+12))
	hB = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = k
	dj = k & (di ^ hB)
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = di ^ dj
	hC = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = hC ^ dj
	dk = *(*int32)(unsafe.Add(a, uint32(A)+16))
	hD = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = k
	dl = k & (dk ^ hD) & 4
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = dk ^ dl
	hE = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = hE ^ dl
	if c <= 0 {
		goto o
	}
	dm = *(*int32)(unsafe.Add(a, uint32(s)))
	dn = *(*int32)(unsafe.Add(a, uint32(A)))
	if c != 1 {
		goto bi
	}
	dw = bf
bj:
	dx = dw << 2
	bi = dm + dx
	hJ = *(*int32)(unsafe.Add(a, uint32(bi)))
	dy = dx + dn
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = k
	dA = k & (dz ^ hJ)
	*(*int32)(unsafe.Add(a, uint32(dy))) = dz ^ dA
	hK = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = hK ^ dA
o:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bj = 0
	hL = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(B)+4))
	hM = m.G0
	N = hM - 16
	if ai != 0 {
		goto bk
	}
	l = bj
bl:
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = l
	dC = l & (dB ^ hL)
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = dB ^ dC
	hN = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = hN ^ dC
	dD = *(*int32)(unsafe.Add(a, uint32(B)+12))
	hO = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = l
	dE = l & (dD ^ hO)
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = dD ^ dE
	hP = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = hP ^ dE
	dF = *(*int32)(unsafe.Add(a, uint32(B)+16))
	hQ = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = l
	dG = l & (dF ^ hQ) & 4
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = dF ^ dG
	hR = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = hR ^ dG
	if c <= 0 {
		goto p
	}
	dH = *(*int32)(unsafe.Add(a, uint32(t)))
	dI = *(*int32)(unsafe.Add(a, uint32(B)))
	if c != 1 {
		goto bm
	}
	dR = bj
bn:
	dS = dR << 2
	bm = dH + dS
	hW = *(*int32)(unsafe.Add(a, uint32(bm)))
	dT = dS + dI
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = l
	dV = l & (dU ^ hW)
	*(*int32)(unsafe.Add(a, uint32(dT))) = dU ^ dV
	hX = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = hX ^ dV
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	u = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bn = 0
	hY = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(C)+4))
	hZ = m.G0
	P = hZ - 16
	if ai != 0 {
		goto bo
	}
	n = bn
bp:
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = n
	dX = n & (dW ^ hY)
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = dW ^ dX
	h0 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = h0 ^ dX
	dY = *(*int32)(unsafe.Add(a, uint32(C)+12))
	h1 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = n
	dZ = n & (dY ^ h1)
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = dY ^ dZ
	h2 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = h2 ^ dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(C)+16))
	h3 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = n
	d1 = n & (d0 ^ h3) & 4
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = d0 ^ d1
	h4 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = h4 ^ d1
	if c <= 0 {
		goto q
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(u)))
	d3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if c != 1 {
		goto bq
	}
	ec = bn
br:
	ed = ec << 2
	bq = d2 + ed
	h9 = *(*int32)(unsafe.Add(a, uint32(bq)))
	ee = ed + d3
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = n
	eg = n & (ef ^ h9)
	*(*int32)(unsafe.Add(a, uint32(ee))) = ef ^ eg
	ia = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = ia ^ eg
q:
	eh = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ib = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ei = (eh ^ ib) & ai
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = ei ^ eh
	ic = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ic ^ ei
	id = *(*int32)(unsafe.Add(a, uint32(l0)))
	ej = *(*int32)(unsafe.Add(a, uint32(id)+216))
	if ej != 0 {
		goto bs
	}
	ih = Fn14876(m, l0, b, l1, b, l4)
	a = m.M
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	if ih == 0 {
		br = 0
		goto r
	}
	ij = Fn14877(m, l0, l1, l1, l4)
	a = m.M
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	br = base.B2i32(ij != 0)
r:
	if br == 0 {
		goto bt
	}
	ek = bc - 1
	if 2 <= ek {
		de = Y
		bc = ek
		goto bf
	}
	ac = Y
be:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bs = 0
	il = *(*int32)(unsafe.Add(a, uint32(v)+4))
	el = *(*int32)(unsafe.Add(a, uint32(D)+4))
	im = m.G0
	R = im - 16
	if ac != 0 {
		goto bu
	}
	o = bs
bv:
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = o
	em = o & (el ^ il)
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = el ^ em
	in = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = in ^ em
	en = *(*int32)(unsafe.Add(a, uint32(D)+12))
	io = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = o
	eo = o & (en ^ io)
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = en ^ eo
	ip = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = ip ^ eo
	ep = *(*int32)(unsafe.Add(a, uint32(D)+16))
	iq = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = o
	eq = o & (ep ^ iq) & 4
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = ep ^ eq
	ir = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = ir ^ eq
	if c <= 0 {
		goto s
	}
	er = *(*int32)(unsafe.Add(a, uint32(v)))
	es = *(*int32)(unsafe.Add(a, uint32(D)))
	if c != 1 {
		goto bw
	}
	eB = bs
bx:
	eC = eB << 2
	bv = er + eC
	iw = *(*int32)(unsafe.Add(a, uint32(bv)))
	eD = eC + es
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = o
	eF = o & (eE ^ iw)
	*(*int32)(unsafe.Add(a, uint32(eD))) = eE ^ eF
	ix = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = ix ^ eF
s:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bw = 0
	iy = *(*int32)(unsafe.Add(a, uint32(w)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(E)+4))
	iz = m.G0
	T = iz - 16
	if ac != 0 {
		goto by
	}
	p = bw
bz:
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = p
	eH = p & (eG ^ iy)
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = eG ^ eH
	iA = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = iA ^ eH
	eI = *(*int32)(unsafe.Add(a, uint32(E)+12))
	iB = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = p
	eJ = p & (eI ^ iB)
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = eI ^ eJ
	iC = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = iC ^ eJ
	eK = *(*int32)(unsafe.Add(a, uint32(E)+16))
	iD = *(*int32)(unsafe.Add(a, uint32(w)+16))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = p
	eL = p & (eK ^ iD) & 4
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = eK ^ eL
	iE = *(*int32)(unsafe.Add(a, uint32(w)+16))
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = iE ^ eL
	if c <= 0 {
		goto t
	}
	eM = *(*int32)(unsafe.Add(a, uint32(w)))
	eN = *(*int32)(unsafe.Add(a, uint32(E)))
	if c != 1 {
		goto bA
	}
	eW = bw
bB:
	eX = eW << 2
	bz = eM + eX
	iJ = *(*int32)(unsafe.Add(a, uint32(bz)))
	eY = eX + eN
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = p
	e0 = p & (eZ ^ iJ)
	*(*int32)(unsafe.Add(a, uint32(eY))) = eZ ^ e0
	iK = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = iK ^ e0
t:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bA = 0
	iL = *(*int32)(unsafe.Add(a, uint32(x)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	iM = m.G0
	V = iM - 16
	if ac != 0 {
		goto bC
	}
	q = bA
bD:
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = q
	e2 = q & (e1 ^ iL)
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = e1 ^ e2
	iN = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = iN ^ e2
	e3 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	iO = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = q
	e4 = q & (e3 ^ iO)
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = e3 ^ e4
	iP = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = iP ^ e4
	e5 = *(*int32)(unsafe.Add(a, uint32(F)+16))
	iQ = *(*int32)(unsafe.Add(a, uint32(x)+16))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = q
	e6 = q & (e5 ^ iQ) & 4
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = e5 ^ e6
	iR = *(*int32)(unsafe.Add(a, uint32(x)+16))
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = iR ^ e6
	if c <= 0 {
		goto u
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(x)))
	e8 = *(*int32)(unsafe.Add(a, uint32(F)))
	if c != 1 {
		goto bE
	}
	fh = bA
bF:
	fi = fh << 2
	bD = e7 + fi
	iW = *(*int32)(unsafe.Add(a, uint32(bD)))
	fj = fi + e8
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = q
	fl = q & (fk ^ iW)
	*(*int32)(unsafe.Add(a, uint32(fj))) = fk ^ fl
	iX = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = iX ^ fl
u:
	fm = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	iY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fn = (fm ^ iY) & ac
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = fn ^ fm
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iZ ^ fn
	i0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	fo = *(*int32)(unsafe.Add(a, uint32(i0)+220))
	if fo == 0 {
		goto bG
	}
	i1 = m.T0[fo].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, b, i, l4)
	a = m.M
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	if i1 != 0 {
		goto bH
	}
	d = 136
	e = b
	f = 405
	goto b
aa:
	cp = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 0 < cp {
		goto bI
	}
	cF = aJ
bJ:
	if aK != 0 {
		goto bK
	}
	cG = 0
bL:
	a4 = cG
	goto i
bI:
	gn = *(*int32)(unsafe.Add(a, uint32(g)))
	aM = gn
	ah = aL
	cq = aJ
	cr = cp
	cs = aJ
bM:
	if ah != 0 {
		goto bN
	}
	aN = -1
bO:
	ct = 0
	cu = 16
	aO = *(*int32)(unsafe.Add(a, uint32(aM)))
	aP = int32(uint32(aO) >> (uint(cu) % 32))
	if aP != 0 {
		goto bP
	}
	cv = ct
bQ:
	cw = 0
	if aP != 0 {
		goto bR
	}
	aQ = aO
bS:
	aR = int32(uint32(aQ) >> 8)
	if aR != 0 {
		goto bT
	}
	cx = cw
bU:
	if aR != 0 {
		goto bV
	}
	aS = aQ
bW:
	aT = int32(uint32(aS) >> 4)
	if aT != 0 {
		goto bX
	}
	cy = 0
bY:
	if aT != 0 {
		goto bZ
	}
	aU = aS
b0:
	aV = int32(uint32(aU) >> 2)
	if aV != 0 {
		goto b1
	}
	cz = 0
b2:
	if aV != 0 {
		goto b3
	}
	cA = aU
b4:
	if ah != 0 {
		goto b5
	}
	cB = cv | base.B2i32(aO != cw) | cx | cy | cz + base.B2i32(1 < uint32(cA))
b6:
	cC = (aN^-1)&32 + cq + cB
	cD = 1
	cE = cr - cD
	if cE != 0 {
		aM = aM + 4
		ah = ah - cD
		cq = cC
		cr = cE
		cs = aN
		goto bM
	}
	cF = cC
	goto bJ
bN:
	aN = cs
	goto bO
bP:
	cv = cu
	goto bQ
bR:
	aQ = aP
	goto bS
bT:
	cx = 8
	goto bU
bV:
	aS = aR
	goto bW
bX:
	cy = 4
	goto bY
bZ:
	aU = aT
	goto b0
b1:
	cz = 2
	goto b2
b3:
	cA = aV
	goto b4
b5:
	cB = ct
	goto b6
bK:
	cG = cF
	goto bL
ab:
	a4 = 0
	goto i
ac:
	cJ = cI
	goto ad
ae:
	aY = aX
	goto af
ag:
	cK = 8
	goto ah
ai:
	a0 = aZ
	goto aj
ak:
	cL = 4
	goto al
am:
	a2 = a1
	goto an
ao:
	cM = 2
	goto ap
aq:
	cN = a3
	goto ar
as:
	gq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if base.B2i32(gq != 0) == 0 {
		goto j
	}
	goto at
aT:
	d = 524291
	e = b
	f = 256
	goto b
aU:
	d = 524291
	e = b
	f = 261
	goto b
aV:
	d = 524291
	e = b
	f = 272
	goto b
aW:
	d = 524291
	e = b
	f = 277
	goto b
aX:
	j = -1
	goto aY
aZ:
	X = cW
	J = cV
	cX = a7
b7:
	gM = *(*int32)(unsafe.Add(a, uint32(J)))
	cY = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = j
	cZ = j & (cY ^ gM)
	*(*int32)(unsafe.Add(a, uint32(X))) = cY ^ cZ
	gN = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = gN ^ cZ
	c0 = 4
	a8 = J + c0
	gO = *(*int32)(unsafe.Add(a, uint32(a8)))
	c1 = X + c0
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = j
	c3 = j & (c2 ^ gO)
	*(*int32)(unsafe.Add(a, uint32(c1))) = c2 ^ c3
	gP = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = gP ^ c3
	c4 = 8
	a9 = cX + 2
	if H&2147483646 != a9 {
		X = X + c4
		J = J + c4
		cX = a9
		goto b7
	}
	if H&1 == 0 {
		goto l
	}
	c5 = a9
	goto a0
a1:
	d = 524291
	e = b
	f = y
	goto b
a2:
	d = 524291
	e = b
	f = y
	goto b
a3:
	d = 524291
	e = b
	f = y
	goto b
a4:
	d = 524291
	e = b
	f = y
	goto b
a5:
	d = 524291
	e = b
	f = y
	goto b
a6:
	d = 524291
	e = b
	f = y
	goto b
a7:
	d = 524291
	e = b
	f = y
	goto b
a8:
	d = 524291
	e = b
	f = y
	goto b
a9:
	d = 524291
	e = b
	f = y
	goto b
ba:
	da = 303
	hl = *(*int32)(unsafe.Add(a, uint32(l0)))
	db = *(*int32)(unsafe.Add(a, uint32(hl)+108))
	if db == 0 {
		d = G
		e = b
		f = da
		goto b
	}
	hm = m.T0[db].(func(*base.Module, int32, int32, int32) int32)(m, l0, i, l4)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	if hm == 0 {
		d = G
		e = b
		f = da
		goto b
	}
	goto bb
bc:
	hp = m.T0[dc].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, b, i, l4)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	bb = hp
	goto m
bd:
	d = 153
	e = b
	f = 309
	goto b
bt:
	d = 162
	e = b
	f = 390
	goto b
bg:
	k = -1
	goto bh
bi:
	Z = dn
	L = dm
	do = bf
b8:
	hF = *(*int32)(unsafe.Add(a, uint32(L)))
	dp = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = k
	dq = k & (dp ^ hF)
	*(*int32)(unsafe.Add(a, uint32(Z))) = dp ^ dq
	hG = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = hG ^ dq
	dr = 4
	bg = L + dr
	hH = *(*int32)(unsafe.Add(a, uint32(bg)))
	ds = Z + dr
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = k
	du = k & (dt ^ hH)
	*(*int32)(unsafe.Add(a, uint32(ds))) = dt ^ du
	hI = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = hI ^ du
	dv = 8
	bh = do + 2
	if c&2147483646 != bh {
		Z = Z + dv
		L = L + dv
		do = bh
		goto b8
	}
	if c&1 == 0 {
		goto o
	}
	dw = bh
	goto bj
bk:
	l = -1
	goto bl
bm:
	aa = dI
	O = dH
	dJ = bj
b9:
	hS = *(*int32)(unsafe.Add(a, uint32(O)))
	dK = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = l
	dL = l & (dK ^ hS)
	*(*int32)(unsafe.Add(a, uint32(aa))) = dK ^ dL
	hT = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = hT ^ dL
	dM = 4
	bk = O + dM
	hU = *(*int32)(unsafe.Add(a, uint32(bk)))
	dN = aa + dM
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = l
	dP = l & (dO ^ hU)
	*(*int32)(unsafe.Add(a, uint32(dN))) = dO ^ dP
	hV = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = hV ^ dP
	dQ = 8
	bl = dJ + 2
	if c&2147483646 != bl {
		aa = aa + dQ
		O = O + dQ
		dJ = bl
		goto b9
	}
	if c&1 == 0 {
		goto p
	}
	dR = bl
	goto bn
bo:
	n = -1
	goto bp
bq:
	ab = d3
	Q = d2
	d4 = bn
ca:
	h5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	d5 = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = n
	d6 = n & (d5 ^ h5)
	*(*int32)(unsafe.Add(a, uint32(ab))) = d5 ^ d6
	h6 = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = h6 ^ d6
	d7 = 4
	bo = Q + d7
	h7 = *(*int32)(unsafe.Add(a, uint32(bo)))
	d8 = ab + d7
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = n
	ea = n & (d9 ^ h7)
	*(*int32)(unsafe.Add(a, uint32(d8))) = d9 ^ ea
	h8 = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = h8 ^ ea
	eb = 8
	bp = d4 + 2
	if c&2147483646 != bp {
		ab = ab + eb
		Q = Q + eb
		d4 = bp
		goto ca
	}
	if c&1 == 0 {
		goto q
	}
	ec = bp
	goto br
bs:
	ie = m.T0[ej].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, b, i, l4)
	a = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	br = ie
	goto r
bu:
	o = -1
	goto bv
bw:
	ad = es
	S = er
	et = bs
cb:
	is = *(*int32)(unsafe.Add(a, uint32(S)))
	eu = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = o
	ev = o & (eu ^ is)
	*(*int32)(unsafe.Add(a, uint32(ad))) = eu ^ ev
	it = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = it ^ ev
	ew = 4
	bt = S + ew
	iu = *(*int32)(unsafe.Add(a, uint32(bt)))
	ex = ad + ew
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = o
	ez = o & (ey ^ iu)
	*(*int32)(unsafe.Add(a, uint32(ex))) = ey ^ ez
	iv = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = iv ^ ez
	eA = 8
	bu = et + 2
	if c&2147483646 != bu {
		ad = ad + eA
		S = S + eA
		et = bu
		goto cb
	}
	if c&1 == 0 {
		goto s
	}
	eB = bu
	goto bx
by:
	p = -1
	goto bz
bA:
	ae = eN
	U = eM
	eO = bw
cc:
	iF = *(*int32)(unsafe.Add(a, uint32(U)))
	eP = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = p
	eQ = p & (eP ^ iF)
	*(*int32)(unsafe.Add(a, uint32(ae))) = eP ^ eQ
	iG = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = iG ^ eQ
	eR = 4
	bx = U + eR
	iH = *(*int32)(unsafe.Add(a, uint32(bx)))
	eS = ae + eR
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = p
	eU = p & (eT ^ iH)
	*(*int32)(unsafe.Add(a, uint32(eS))) = eT ^ eU
	iI = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = iI ^ eU
	eV = 8
	by = eO + 2
	if c&2147483646 != by {
		ae = ae + eV
		U = U + eV
		eO = by
		goto cc
	}
	if c&1 == 0 {
		goto t
	}
	eW = by
	goto bB
bC:
	q = -1
	goto bD
bE:
	af = e8
	W = e7
	e9 = bA
cd:
	iS = *(*int32)(unsafe.Add(a, uint32(W)))
	fa = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = q
	fb = q & (fa ^ iS)
	*(*int32)(unsafe.Add(a, uint32(af))) = fa ^ fb
	iT = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = iT ^ fb
	fc = 4
	bB = W + fc
	iU = *(*int32)(unsafe.Add(a, uint32(bB)))
	fd = af + fc
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = q
	ff = q & (fe ^ iU)
	*(*int32)(unsafe.Add(a, uint32(fd))) = fe ^ ff
	iV = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = iV ^ ff
	fg = 8
	bC = e9 + 2
	if c&2147483646 != bC {
		af = af + fg
		W = W + fg
		e9 = bC
		goto cd
	}
	if c&1 == 0 {
		goto u
	}
	fh = bC
	goto bF
bG:
	bE = b
	bF = 1
	goto f
bH:
	bE = b
	bF = 1
	goto f
C:
	fq = *(*int32)(unsafe.Add(a, uint32(l4)+36))
	if fq != 0 {
		goto ce
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	fr = i8 - 1
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = fr
	bG = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	i9 = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(i9+fr<<2)))
	if uint32(bG) <= uint32(aj) {
		goto v
	}
	fs = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	ak = bG - aj
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = fs - ak
	bH = 1
	bI = (fs - bH) & 15
	if ak&bH == 0 {
		bJ = ak
		bK = bI
		goto w
	}
	ft = 1
	fu = ak - ft
	if bI != 0 {
		bJ = fu
		bK = bI - ft
		goto w
	}
	ja = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	jb = *(*int32)(unsafe.Add(a, uint32(ja)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = jb
	bJ = fu
	bK = 15
w:
	if bG == aj+bH {
		goto v
	}
	bL = bK
	fv = bJ
cf:
	if bL == 0 {
		goto cg
	}
	bM = bL - 1
ch:
	if bM != 0 {
		goto ci
	}
	je = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	jf = *(*int32)(unsafe.Add(a, uint32(je)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = jf
	fw = 15
cj:
	fx = fv - 2
	if fx != 0 {
		bL = fw
		fv = fx
		goto cf
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l4)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l4)+32)) = aj
	goto g
ce:
	*(*int32)(unsafe.Add(a, uint32(l4)+36)) = fq - 1
	goto g
cg:
	jc = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	jd = *(*int32)(unsafe.Add(a, uint32(jc)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = jd
	bM = 15
	goto ch
ci:
	fw = bM - 1
	goto cj
}
func Fn15543(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var h, ax, b, ay, az, G, H, aA, aB, c, aC, aD, aE, I, aF, J int32
	var K, L, aG, e, i, aH, v, aI, aJ, aK, aL, aM, N, aN, aO, O int32
	var aP, P, aQ, aR, aS, aT, Q, aU, p, aV, q, aW, aX, w, aY, aZ int32
	var a0, a1, r, a2, a3, x, a4, a5, a6, a7, a8, y, a9, ba, bb, bc int32
	var R, bd, be, S, bf, T, z, A, bg, bh, bi, U, bj, V, bk, W int32
	var bl, bm, bn, bo, B, bp, bq, br, bs, X, bt, bu, Y, bv, C, j int32
	var Z, aa, bw, bx, by, bz, bA, ab, bB, bC, bD, ac, bE, ad, bF, ae int32
	var af, bG, bH, bI, ag, bJ, bK, bL, bM, bN, bO, bP, ah, ai, bQ, l int32
	var aj, bR, ak, D, bS, E, al, bT, bU, bV, bW, bX, am, bY, f, d int32
	var k, s, bZ, b0, n, b1, b2, b3, b4, b5, F, b6, b7, t, b8, g int32
	var an, u, ao, b9, ca, cb, cc, ap, cd, ce, cf, cg, aq, ch, ar, ci int32
	var as, cj, ck, at, cl, cm, cn, co, au, cp, cq, cr, cs, av, ct, cu int32
	var aw, cv, cw, o int32
	_, _, _, _, _, _, _ = aC, aJ, aQ, bx, bC, bK, bU
	h = 0
	ax = m.G0
	b = ax - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = h
	base.MemoryFill(m, b - -64, h, int32(80))
	ay = Fn15084(m, l0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		o = h
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if G == 0 {
		goto k
	}
l:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aB & -2049
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aC = Fn15030(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aE == 0 {
		goto g
	}
	if l6 != 0 {
		e = h
		i = 0
		goto e
	}
	I = 0
	if G == I {
		e = h
		i = I
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if l7 != 0 {
		goto m
	}
	J = 128
n:
	if aF != J {
		e = h
		i = 0
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if K == 0 {
		goto o
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+24))
	e = K
	i = base.B2i32(aG != 0)
e:
	if l5 == 0 {
		goto p
	}
	v = l5
q:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if aI == 0 {
		goto r
	}
	if i == 0 {
		goto s
	}
	p = 0
	if l2|l3 != 0 {
		f = l3
		d = e
		k = p
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = Fn15176(m, aV)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if q == 0 {
		f = q
		d = e
		k = p
		goto f
	}
	aX = Fn28015(m, q, 9101669)
	a = m.M
	if aX != 0 {
		f = q
		d = e
		k = p
		goto f
	}
	f = 0
	d = e
	k = p
f:
	if l1 != 0 {
		goto t
	}
u:
	if l2 != 0 {
		goto v
	}
	n = 0
	if i|base.B2i32(f != n) == n {
		goto w
	}
	if f == 0 {
		g = n
		goto b
	}
	F = f
x:
	Fn15078(m, l0, 1)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = Fn15101(m, b7, F, v)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = t
	if t != 0 {
		goto y
	}
z:
	g = F
b:
	an = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if an != 0 {
		goto A
	}
	u = 9357320
B:
	if l7 != 0 {
		goto C
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if ap != 0 {
		aq = ap
		goto h
	}
	Fn15026(m)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	Fn15027(m, 8979676, 251, 8474131)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cf
	Fn15028(m, 6, 237, 8560816, b+16)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
c:
	Fn15714(m, c)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	cv = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn15528(m, cv)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	o = aw
d:
	m.G0 = b + 160
	return o
a:
	return 0
k:
	H = Fn15713(m, l4, l6, l5)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = H
	if H == 0 {
		o = h
		goto d
	}
	goto l
D:
	bU = Fn15033(m)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	Fn15027(m, 8979676, 104, 8474131)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	am = 0
	Fn15028(m, 6, 134, am, am)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto c
g:
	bK = Fn15031(m)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn15528(m, bM)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	Fn15027(m, 8979676, 286, 8474131)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+64))
	ai = 0
	bQ = m.G0
	l = bQ - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(ah)+48))
	if aj != 0 {
		goto E
	}
	ak = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if ak == 0 {
		E = ai
		goto i
	}
	D = 0
	Fn15481(m, D, D, D, l+12, ak)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(l)+12))
	E = bS
i:
	m.G0 = l + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	if l7 != 0 {
		goto F
	}
	al = 8474278
G:
	Fn15028(m, 6, 150, al, b)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	o = h
	goto d
m:
	J = 256
	goto n
o:
	L = 0
	e = L
	i = L
	goto e
p:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = aH
	goto q
r:
	aJ = Fn15033(m)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Fn15027(m, 8979676, 79, 8474131)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	N = 0
	Fn15028(m, 6, 154, N, N)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto c
j:
	w = Fn15524(m, O, 12)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if w == 0 {
		goto D
	}
	Fn15733(m, e)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn15528(m, a0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = r
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = Fn15734(m, a2, w, a3)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if x != 0 {
		goto H
	}
	z = r
	A = r
I:
	if A != 0 {
		goto J
	}
	Fn15733(m, z)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn15528(m, bh)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = U
	bj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	V = *(*int32)(unsafe.Add(a, uint32(bj)+20))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	W = Fn15149(m, V, 12, w, bk, 10078, 10079, 10080)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if W == 0 {
		goto g
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = Fn15525(m, V, bn, bo)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = B
	if B != 0 {
		goto K
	}
	Y = U
L:
	Fn15528(m, B)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	C = Y
M:
	j = W
	Z = C
	aa = base.B2i32(C == 0)
N:
	if aa != 0 {
		goto O
	}
	bC = Fn15031(m)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j
	if l7 != 0 {
		goto P
	}
	ac = 128
Q:
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	bE = *(*int32)(unsafe.Add(a, uint32(j)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if ad == 0 {
		goto R
	}
	bF = *(*int32)(unsafe.Add(a, uint32(ad)+108))
	ae = bF
S:
	af = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, ae, v)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = af
	if af != 0 {
		f = l3
		d = j
		k = Z
		goto f
	}
	Fn15026(m)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	Fn15027(m, 8979676, 193, 8474131)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	ag = 0
	Fn15028(m, 6, 134, ag, ag)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto c
s:
	Fn15714(m, c)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+64))
	P = *(*int32)(unsafe.Add(a, uint32(aP)+48))
	if P == 0 {
		goto j
	}
	if O == P {
		goto j
	}
	aQ = Fn15033(m)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Fn15027(m, 8979676, 97, 8474131)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	Q = 0
	Fn15028(m, 6, 786691, Q, Q)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto c
H:
	a5 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = Fn15525(m, a5, a7, a8)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = y
	if y != 0 {
		goto T
	}
	S = r
U:
	Fn15528(m, y)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	T = S
V:
	z = x
	A = T
	goto I
T:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	R = Fn15659(m, ba, bb, b+156, bc)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if be != 0 {
		T = R
		goto V
	}
	S = R
	goto U
J:
	j = z
	Z = A
	aa = 0
	goto N
K:
	bq = *(*int32)(unsafe.Add(a, uint32(c)+64))
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+8))
	X = Fn15659(m, bq, br, b+156, bs)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bu != 0 {
		C = X
		goto M
	}
	Y = X
	goto L
O:
	Fn15733(m, j)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = Fn15033(m)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	Fn15027(m, 8979676, 179, 8474131)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	ab = 0
	Fn15028(m, 6, 134, ab, ab)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto c
P:
	ac = 256
	goto Q
R:
	ae = 0
	goto S
E:
	bR = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	E = bR
	goto i
F:
	al = 8473891
	goto G
t:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l2
	if f != 0 {
		g = f
		goto b
	}
	s = Fn15176(m, l2)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if s == 0 {
		g = s
		goto b
	}
	b0 = Fn28015(m, s, 9101669)
	a = m.M
	if b0 != 0 {
		g = s
		goto b
	}
	g = 0
	goto b
w:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	b2 = Fn15523(m, b1, k, b - -64, 80)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if b2 <= 0 {
		g = n
		goto b
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+68)))
	if b4^1162104405|(b5^70) != 0 {
		F = b - -64
		goto x
	}
	g = n
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	goto z
A:
	u = an
	goto B
h:
	ch = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ar = m.T0[aq].(func(*base.Module, int32, int32, int32, int32) int32)(m, ch, g, k, l8)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	as = 0
	if base.B2i32(g == 0)&base.B2i32(ar <= as) == as {
		goto W
	}
	if l2 == 0 {
		goto X
	}
Y:
	Fn15026(m)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	Fn15027(m, 8979676, 272, 8474131)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cs
	if l7 != 0 {
		goto Z
	}
	av = 8560816
aa:
	Fn15028(m, 6, 234, av, b+32)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto c
C:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if ao != 0 {
		aq = ao
		goto h
	}
	Fn15026(m)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	Fn15027(m, 8979676, 243, 8474131)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cb
	Fn15028(m, 6, 237, 8560701, b+48)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto c
W:
	if ar <= 0 {
		goto ab
	}
	cj = Fn15730(m, c)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	at = base.B2i32(0 < cj)
ac:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn15528(m, cl)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	o = at
	goto d
ab:
	at = 0
	goto ac
X:
	Fn15026(m)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	Fn15027(m, 8979676, 271, 8474131)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	au = 0
	Fn15028(m, 6, 158, au, au)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto Y
Z:
	av = 8560701
	goto aa
}
func Fn16478(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, f4, f5, B, aA, aB, aC, f6, cx, f7, aD, Q, cy, cz, cA, aE int32
	var cB, cC, aF, aG, cD, cE, aH, aI, cF, aJ, aK, cG, aL, aM, cH, cI int32
	var cJ, cK, cL, cM, cN, cO, f8, aN, cP, cQ, aO, cR, aP, aQ, cS, aR int32
	var aS, cT, aT, aU, cU, cV, aV, f9, ga, cW, gb, r, s, aW, gc, c int32
	var cX, cY, R, S, gd, ge, t, u, g, aX, cZ, aY, c0, C, D, c1 int32
	var c2, aZ, c3, c4, a0, c5, c6, c7, c8, c9, T, gf, da, a1, db, a2 int32
	var dc, a3, dd, de, df, dg, dh, U, di, gg, V, dj, dk, a4, a5, W int32
	var dl, dm, gh, X, dn, do, gi, Y, dp, dq, dr, ds, E, dt, gj, Z int32
	var du, a6, a7, aa, dv, dw, gk, ab, dx, dy, gl, ac, dz, dA, dB, n int32
	var dC, gm, gn, dD, gp, F, a8, a9, ba, gq, dE, gr, bb, ad, dF, dG int32
	var dH, bc, dI, dJ, bd, be, dK, dL, bf, bg, dM, bh, bi, dN, bj, bk int32
	var dO, dP, dQ, dR, dS, dT, dU, dV, gs, bl, dW, dX, bm, dY, bn, bo int32
	var dZ, bp, bq, d0, br, bs, d1, d2, bt, G, bu, bv, bw, gt, d3, gu int32
	var bx, ae, d4, d5, d6, by, d7, d8, bz, bA, d9, ea, bB, bC, eb, bD int32
	var bE, ec, bF, bG, ed, ee, ef, eg, eh, ei, ej, ek, gv, bH, el, em int32
	var bI, en, bJ, bK, eo, bL, bM, ep, bN, bO, eq, er, bP, gw, gx, es int32
	var gy, h, gz, b, gA, gB, l, gC, v, gD, gE, gF, et, gG, H, bQ int32
	var bR, bS, gH, eu, gI, bT, af, ev, ew, ex, bU, ey, ez, bV, bW, eA int32
	var eB, bX, bY, eC, bZ, b0, eD, b1, b2, eE, eF, eG, eH, eI, eJ, eK int32
	var eL, gJ, b3, eM, eN, b4, eO, b5, b6, eP, b7, b8, eQ, b9, ca, eR int32
	var eS, cb, d, i, gK, gL, gM, eT, gN, gO, gP, w, cc, gQ, e, eU int32
	var eV, ag, ah, gR, gS, x, y, j, cd, eW, ce, eX, I, J, eY, eZ int32
	var cf, e0, e1, cg, e2, e3, e4, e5, e6, ai, gT, e7, ch, e8, ci, e9 int32
	var cj, fa, fb, fc, fd, fe, aj, ff, gU, ak, fg, fh, ck, cl, al, fi int32
	var fj, gV, am, fk, fl, gW, an, fm, fn, fo, fp, K, fq, gX, ao, fr int32
	var cm, cn, ap, fs, ft, gY, aq, fu, fv, gZ, ar, fw, fx, fy, o, fz int32
	var g0, g1, fA, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he int32
	var hf, hg, hh, hi, hj, hk, k, fB, hl, hm, fC, hn, fD, L, fE, fF int32
	var ho, hp, fG, hq, fH, hr, hs, fI, ht, as, z, hu, hv, hw, fJ, hx int32
	var N, hy, hz, fK, hA, hB, hC, hD, fL, hE, fM, co, O, hF, hG, hH int32
	var fN, hI, A, fO, fP, hJ, hK, fQ, hL, fR, hM, hN, fS, hO, hP, hQ int32
	var fT, hR, P, hS, hT, fU, hU, cp, p, at, hV, hW, fV, hX, f, au int32
	var av, aw, fW, hY, fX, cq, hZ, ax, fY, ay, cr, cs, fZ, f0, h0, h1 int32
	var ct, cu, cv, f1, h2, h3, cw, h4, h5, f2, f3, h6, h7, az, h8 int32
	q = 0
	f4 = m.G0
	m.G0 = f4 - 32
	f5 = m.G0
	if f5 < q {
		goto x
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	aA = 0
	aB = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aC = aB - 1
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	if f6&4 != 0 {
		goto y
	}
	if aB == 0 {
		goto z
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(B)))
	aN = *(*int32)(unsafe.Add(a, uint32(f8+aC<<2)))
	cP = 0
	cQ = 16
	aO = int32(uint32(aN) >> (uint(cQ) % 32))
	if aO != 0 {
		goto A
	}
	cR = cP
B:
	if aO != 0 {
		goto C
	}
	aP = aN
D:
	aQ = int32(uint32(aP) >> 8)
	if aQ != 0 {
		goto E
	}
	cS = 0
F:
	if aQ != 0 {
		goto G
	}
	aR = aP
H:
	aS = int32(uint32(aR) >> 4)
	if aS != 0 {
		goto I
	}
	cT = 0
J:
	if aS != 0 {
		goto K
	}
	aT = aR
L:
	aU = int32(uint32(aT) >> 2)
	if aU != 0 {
		goto M
	}
	cU = 0
N:
	if aU != 0 {
		goto O
	}
	cV = aT
P:
	aV = aC<<5 | base.B2i32(aN != cP) | cR | cS | cT | cU + base.B2i32(1 < uint32(cV))
j:
	if 16385 <= aV {
		goto Q
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	s = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	aW = 0
	gc = m.G0
	c = gc - 16
	if s != 0 {
		goto R
	}
	cX = aW
S:
	if cX == 0 {
		goto T
	}
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if gd&4 == 0 {
		goto U
	}
V:
	t = *(*int32)(unsafe.Add(a, uint32(r)+4))
	u = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if t < u {
		goto W
	}
	g = u
X:
	if g <= 0 {
		U = aW
		goto Y
	}
	aX = S
	cZ = aW
	aY = R
	c0 = g
Z:
	C = *(*int32)(unsafe.Add(a, uint32(aX)))
	D = *(*int32)(unsafe.Add(a, uint32(aY)))
	c1 = C ^ D
	c2 = 31
	aZ = (C - D ^ D | c1 ^ C) >> (uint(c2) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aZ
	c3 = -1
	c4 = aZ ^ c3
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c4
	a0 = (D ^ (C ^ (D - C) | c1)) >> (uint(c2) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a0
	c5 = a0 ^ c3
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c5
	c6 = 1
	c7 = c5&(aZ|cZ&c4) | a0&c6
	c8 = 4
	c9 = c0 - c6
	if c9 != 0 {
		aX = aX + c8
		cZ = c7
		aY = aY + c8
		c0 = c9
		goto Z
	}
	U = c7
Y:
	if t <= u {
		E = U
		goto k
	}
	di = t - g
	if di&1 != 0 {
		goto aa
	}
	a4 = U
	a5 = g
ab:
	if di == 1 {
		E = a4
		goto k
	}
	W = S + a5<<2
	dl = t - a5
	dm = a4
ac:
	gh = *(*int32)(unsafe.Add(a, uint32(W)))
	if gh != 0 {
		goto ad
	}
	X = -1
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = X
	dn = -1
	do = X ^ dn
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = do
	gi = *(*int32)(unsafe.Add(a, uint32(W+4)))
	if gi != 0 {
		goto af
	}
	Y = dn
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Y
	dp = Y ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dp
	dq = 1
	dr = dp&dq | Y&(do&dq|dm&X)
	ds = dl - 2
	if ds != 0 {
		W = W + 8
		dl = ds
		dm = dr
		goto ac
	}
	E = dr
k:
	if u <= t {
		n = E
		goto c
	}
	dt = u - g
	if dt&1 != 0 {
		goto ah
	}
	a6 = E
	a7 = g
ai:
	if dt == 1 {
		n = a6
		goto c
	}
	aa = R + a7<<2
	dv = u - a7
	dw = a6
aj:
	gk = *(*int32)(unsafe.Add(a, uint32(aa)))
	if gk != 0 {
		goto ak
	}
	ab = -1
al:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ab
	dx = -1
	dy = ab ^ dx
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dy
	gl = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	if gl != 0 {
		goto am
	}
	ac = dx
an:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ac
	dz = ac ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dz
	dA = dz | ac&(dy|dw&ab)
	dB = dv - 2
	if dB != 0 {
		aa = aa + 8
		dv = dB
		dw = dA
		goto aj
	}
	n = dA
c:
	dC = n
ao:
	if dC <= 0 {
		goto ap
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	a8 = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ba = a9 - 1
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(F)+16)))
	if gq&4 != 0 {
		goto aq
	}
	if a9 == 0 {
		goto ar
	}
	gs = *(*int32)(unsafe.Add(a, uint32(F)))
	bl = *(*int32)(unsafe.Add(a, uint32(gs+ba<<2)))
	dW = 0
	dX = 16
	bm = int32(uint32(bl) >> (uint(dX) % 32))
	if bm != 0 {
		goto as
	}
	dY = dW
at:
	if bm != 0 {
		goto au
	}
	bn = bl
av:
	bo = int32(uint32(bn) >> 8)
	if bo != 0 {
		goto aw
	}
	dZ = 0
ax:
	if bo != 0 {
		goto ay
	}
	bp = bn
az:
	bq = int32(uint32(bp) >> 4)
	if bq != 0 {
		goto aA
	}
	d0 = 0
aB:
	if bq != 0 {
		goto aC
	}
	br = bp
aD:
	bs = int32(uint32(br) >> 2)
	if bs != 0 {
		goto aE
	}
	d1 = 0
aF:
	if bs != 0 {
		goto aG
	}
	d2 = br
aH:
	bt = ba<<5 | base.B2i32(bl != dW) | dY | dZ | d0 | d1 + base.B2i32(1 < uint32(d2))
l:
	if bt < 3073 {
		goto m
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	bu = 0
	bv = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bw = bv - 1
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(G)+16)))
	if gt&4 != 0 {
		goto aI
	}
	if bv == 0 {
		goto aJ
	}
	gv = *(*int32)(unsafe.Add(a, uint32(G)))
	bH = *(*int32)(unsafe.Add(a, uint32(gv+bw<<2)))
	el = 0
	em = 16
	bI = int32(uint32(bH) >> (uint(em) % 32))
	if bI != 0 {
		goto aK
	}
	en = el
aL:
	if bI != 0 {
		goto aM
	}
	bJ = bH
aN:
	bK = int32(uint32(bJ) >> 8)
	if bK != 0 {
		goto aO
	}
	eo = 0
aP:
	if bK != 0 {
		goto aQ
	}
	bL = bJ
aR:
	bM = int32(uint32(bL) >> 4)
	if bM != 0 {
		goto aS
	}
	ep = 0
aT:
	if bM != 0 {
		goto aU
	}
	bN = bL
aV:
	bO = int32(uint32(bN) >> 2)
	if bO != 0 {
		goto aW
	}
	eq = 0
aX:
	if bO != 0 {
		goto aY
	}
	er = bN
aZ:
	bP = bw<<5 | base.B2i32(bH != el) | en | eo | ep | eq + base.B2i32(1 < uint32(er))
n:
	if bP < 65 {
		goto m
	}
	Fn15026(m)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	Fn15027(m, 8982345, 724, 8452536)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	es = 0
	Fn15028(m, 4, 101, es, es)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	az = -1
g:
	h8 = m.G0
	m.G0 = h8 + 32
	return az
x:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	cx = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if 0 < cx {
		goto a0
	}
	cN = aA
a1:
	if aB != 0 {
		goto a2
	}
	cO = 0
a3:
	aV = cO
	goto j
a0:
	f7 = *(*int32)(unsafe.Add(a, uint32(B)))
	aD = f7
	Q = aC
	cy = aA
	cz = cx
	cA = aA
a4:
	if Q != 0 {
		goto a5
	}
	aE = -1
a6:
	cB = 0
	cC = 16
	aF = *(*int32)(unsafe.Add(a, uint32(aD)))
	aG = int32(uint32(aF) >> (uint(cC) % 32))
	if aG != 0 {
		goto a7
	}
	cD = cB
a8:
	cE = 0
	if aG != 0 {
		goto a9
	}
	aH = aF
ba:
	aI = int32(uint32(aH) >> 8)
	if aI != 0 {
		goto bb
	}
	cF = cE
bc:
	if aI != 0 {
		goto bd
	}
	aJ = aH
be:
	aK = int32(uint32(aJ) >> 4)
	if aK != 0 {
		goto bf
	}
	cG = 0
bg:
	if aK != 0 {
		goto bh
	}
	aL = aJ
bi:
	aM = int32(uint32(aL) >> 2)
	if aM != 0 {
		goto bj
	}
	cH = 0
bk:
	if aM != 0 {
		goto bl
	}
	cI = aL
bm:
	if Q != 0 {
		goto bn
	}
	cJ = cD | base.B2i32(aF != cE) | cF | cG | cH + base.B2i32(1 < uint32(cI))
bo:
	cK = (aE^-1)&32 + cy + cJ
	cL = 1
	cM = cz - cL
	if cM != 0 {
		aD = aD + 4
		Q = Q - cL
		cy = cK
		cz = cM
		cA = aE
		goto a4
	}
	cN = cK
	goto a1
a5:
	aE = cA
	goto a6
a7:
	cD = cC
	goto a8
a9:
	aH = aG
	goto ba
bb:
	cF = 8
	goto bc
bd:
	aJ = aI
	goto be
bf:
	cG = 4
	goto bg
bh:
	aL = aK
	goto bi
bj:
	cH = 2
	goto bk
bl:
	cI = aM
	goto bm
bn:
	cJ = cB
	goto bo
a2:
	cO = cN
	goto a3
z:
	aV = 0
	goto j
A:
	cR = cQ
	goto B
C:
	aP = aO
	goto D
E:
	cS = 8
	goto F
G:
	aR = aQ
	goto H
I:
	cT = 4
	goto J
K:
	aT = aS
	goto L
M:
	cU = 2
	goto N
O:
	cV = aU
	goto P
Q:
	Fn15026(m)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	Fn15027(m, 8982345, 712, 8452536)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	cW = 0
	Fn15028(m, 4, 105, cW, cW)
	a = m.M
	gb = m.ExcPending
	if gb == 0 {
		az = -1
		goto g
	}
a:
	return 0
R:
	cX = r
	goto S
T:
	cY = 0
	dC = base.B2i32(s == cY) - base.B2i32(r == cY)
	goto ao
bp:
	T = *(*int32)(unsafe.Add(a, uint32(r)+4))
	gf = *(*int32)(unsafe.Add(a, uint32(s)+4))
	da = T - gf
	if da != 0 {
		n = da
		goto c
	}
	a1 = 0
	if T <= a1 {
		n = a1
		goto c
	}
	db = T<<2 - 4
	a2 = db + R
	dc = T + 1
	a3 = S + db
bq:
	dd = *(*int32)(unsafe.Add(a, uint32(a3)))
	de = *(*int32)(unsafe.Add(a, uint32(a2)))
	if dd == de {
		goto br
	}
	if uint32(de) < uint32(dd) {
		goto bs
	}
	dh = -1
bt:
	n = dh
	goto c
U:
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if ge&4 == 0 {
		goto bp
	}
	goto V
W:
	g = t
	goto X
br:
	df = 4
	dg = dc - 1
	if 2 <= dg {
		a2 = a2 - df
		dc = dg
		a3 = a3 - df
		goto bq
	}
	n = a1
	goto c
bs:
	dh = 1
	goto bt
aa:
	gg = *(*int32)(unsafe.Add(a, uint32(S+g<<2)))
	if gg != 0 {
		goto bu
	}
	V = -1
bv:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = V
	dj = V ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dj
	dk = 1
	a4 = dj&dk | V&U
	a5 = g + dk
	goto ab
bu:
	V = 0
	goto bv
ad:
	X = 0
	goto ae
af:
	Y = 0
	goto ag
ah:
	gj = *(*int32)(unsafe.Add(a, uint32(R+g<<2)))
	if gj != 0 {
		goto bw
	}
	Z = -1
bx:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Z
	du = Z ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = du
	a6 = du | Z&E
	a7 = g + 1
	goto ai
bw:
	Z = 0
	goto bx
ak:
	ab = 0
	goto al
am:
	ac = 0
	goto an
ap:
	Fn15026(m)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	Fn15027(m, 8982345, 717, 8452536)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	dD = 0
	Fn15028(m, 4, 101, dD, dD)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	az = -1
	goto g
m:
	h = -1
	gz = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	b = Fn14379(m, gz)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	if b == 0 {
		au = h
		av = q
		aw = q
		goto h
	}
	Fn14384(m, b)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	l = Fn14386(m, b)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	v = Fn14386(m, b)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	if v == 0 {
		goto by
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	bQ = 0
	bR = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bS = bR - 1
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	if gH&4 != 0 {
		goto bz
	}
	if bR == 0 {
		goto bA
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(H)))
	b3 = *(*int32)(unsafe.Add(a, uint32(gJ+bS<<2)))
	eM = 0
	eN = 16
	b4 = int32(uint32(b3) >> (uint(eN) % 32))
	if b4 != 0 {
		goto bB
	}
	eO = eM
bC:
	if b4 != 0 {
		goto bD
	}
	b5 = b3
bE:
	b6 = int32(uint32(b5) >> 8)
	if b6 != 0 {
		goto bF
	}
	eP = 0
bG:
	if b6 != 0 {
		goto bH
	}
	b7 = b5
bI:
	b8 = int32(uint32(b7) >> 4)
	if b8 != 0 {
		goto bJ
	}
	eQ = 0
bK:
	if b8 != 0 {
		goto bL
	}
	b9 = b7
bM:
	ca = int32(uint32(b9) >> 2)
	if ca != 0 {
		goto bN
	}
	eR = 0
bO:
	if ca != 0 {
		goto bP
	}
	eS = b9
bQ:
	cb = bS<<5 | base.B2i32(b3 != eM) | eO | eP | eQ | eR + base.B2i32(1 < uint32(eS))
o:
	d = base.I32_div_s(cb+7, int32(8))
	i = Fn15905(m, d, 8982345, 739)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	if i == 0 {
		au = h
		av = d
		aw = q
		goto h
	}
	if d < l0 {
		goto bR
	}
	gO = Fn14416(m, l1, l0, l)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	if gO == 0 {
		f = h
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	cc = 0
	gQ = m.G0
	e = gQ - 16
	if w != 0 {
		goto bS
	}
	eU = cc
bT:
	if eU == 0 {
		goto bU
	}
	ag = *(*int32)(unsafe.Add(a, uint32(w)))
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if gR&4 == 0 {
		goto bV
	}
bW:
	x = *(*int32)(unsafe.Add(a, uint32(l)+4))
	y = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if x < y {
		goto bX
	}
	j = y
bY:
	if j <= 0 {
		aj = cc
		goto bZ
	}
	cd = ah
	eW = cc
	ce = ag
	eX = j
b0:
	I = *(*int32)(unsafe.Add(a, uint32(cd)))
	J = *(*int32)(unsafe.Add(a, uint32(ce)))
	eY = I ^ J
	eZ = 31
	cf = (I - J ^ J | eY ^ I) >> (uint(eZ) % 32)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cf
	e0 = -1
	e1 = cf ^ e0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = e1
	cg = (J ^ (I ^ (J - I) | eY)) >> (uint(eZ) % 32)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cg
	e2 = cg ^ e0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = e2
	e3 = 1
	e4 = e2&(cf|eW&e1) | cg&e3
	e5 = 4
	e6 = eX - e3
	if e6 != 0 {
		cd = cd + e5
		eW = e4
		ce = ce + e5
		eX = e6
		goto b0
	}
	aj = e4
bZ:
	if x <= y {
		K = aj
		goto p
	}
	ff = x - j
	if ff&1 != 0 {
		goto b1
	}
	ck = aj
	cl = j
b2:
	if ff == 1 {
		K = ck
		goto p
	}
	al = ah + cl<<2
	fi = x - cl
	fj = ck
b3:
	gV = *(*int32)(unsafe.Add(a, uint32(al)))
	if gV != 0 {
		goto b4
	}
	am = -1
b5:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = am
	fk = -1
	fl = am ^ fk
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = fl
	gW = *(*int32)(unsafe.Add(a, uint32(al+4)))
	if gW != 0 {
		goto b6
	}
	an = fk
b7:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = an
	fm = an ^ -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = fm
	fn = 1
	fo = fm&fn | an&(fl&fn|fj&am)
	fp = fi - 2
	if fp != 0 {
		al = al + 8
		fi = fp
		fj = fo
		goto b3
	}
	K = fo
p:
	if y <= x {
		o = K
		goto d
	}
	fq = y - j
	if fq&1 != 0 {
		goto b8
	}
	cm = K
	cn = j
b9:
	if fq == 1 {
		o = cm
		goto d
	}
	ap = ag + cn<<2
	fs = y - cn
	ft = cm
ca:
	gY = *(*int32)(unsafe.Add(a, uint32(ap)))
	if gY != 0 {
		goto cb
	}
	aq = -1
cc:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aq
	fu = -1
	fv = aq ^ fu
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = fv
	gZ = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	if gZ != 0 {
		goto cd
	}
	ar = fu
ce:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ar
	fw = ar ^ -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = fw
	fx = fw | ar&(fv|ft&aq)
	fy = fs - 2
	if fy != 0 {
		ap = ap + 8
		fs = fy
		ft = fx
		goto ca
	}
	o = fx
d:
	fz = o
cf:
	if 0 <= fz {
		goto cg
	}
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+88)))
	if g3&2 != 0 {
		goto ch
	}
ci:
	g8 = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	g9 = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	ha = *(*int32)(unsafe.Add(a, uint32(l3)+92))
	hb = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	hc = *(*int32)(unsafe.Add(a, uint32(hb)+24))
	hd = m.T0[hc].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v, l, g8, g9, b, ha)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	if hd == 0 {
		f = h
		goto b
	}
	if l4 != 5 {
		goto q
	}
	hf = *(*int32)(unsafe.Add(a, uint32(v)))
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	if hg&15 == 12 {
		goto q
	}
	hh = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	hi = Fn14450(m, v, hh, v)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	if hi == 0 {
		f = h
		goto b
	}
q:
	if d < 0 {
		goto cj
	}
	hk = Fn14419(m, v, i, d, 0, 1)
	a = m.M
	k = hk
ck:
	if k < 0 {
		f = h
		goto b
	}
	switch l4 - 1 {
	case 0:
		goto cl
	default:
	case 2:
		goto cm
	case 4:
		goto cn
	}
	Fn15026(m)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	Fn15027(m, 8982345, 789, 8452536)
	a = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	fK = 0
	Fn15028(m, 4, 118, fK, fK)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	f = h
b:
	au = f
	av = d
	aw = i
h:
	if b != 0 {
		goto co
	}
r:
	Fn14383(m, b)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	Fn15910(m, aw, av, 8982345, 798)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	az = au
	goto g
aq:
	dE = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if 0 < dE {
		goto cp
	}
	dU = a8
cq:
	if a9 != 0 {
		goto cr
	}
	dV = 0
cs:
	bt = dV
	goto l
cp:
	gr = *(*int32)(unsafe.Add(a, uint32(F)))
	bb = gr
	ad = ba
	dF = a8
	dG = dE
	dH = a8
ct:
	if ad != 0 {
		goto cu
	}
	bc = -1
cv:
	dI = 0
	dJ = 16
	bd = *(*int32)(unsafe.Add(a, uint32(bb)))
	be = int32(uint32(bd) >> (uint(dJ) % 32))
	if be != 0 {
		goto cw
	}
	dK = dI
cx:
	dL = 0
	if be != 0 {
		goto cy
	}
	bf = bd
cz:
	bg = int32(uint32(bf) >> 8)
	if bg != 0 {
		goto cA
	}
	dM = dL
cB:
	if bg != 0 {
		goto cC
	}
	bh = bf
cD:
	bi = int32(uint32(bh) >> 4)
	if bi != 0 {
		goto cE
	}
	dN = 0
cF:
	if bi != 0 {
		goto cG
	}
	bj = bh
cH:
	bk = int32(uint32(bj) >> 2)
	if bk != 0 {
		goto cI
	}
	dO = 0
cJ:
	if bk != 0 {
		goto cK
	}
	dP = bj
cL:
	if ad != 0 {
		goto cM
	}
	dQ = dK | base.B2i32(bd != dL) | dM | dN | dO + base.B2i32(1 < uint32(dP))
cN:
	dR = (bc^-1)&32 + dF + dQ
	dS = 1
	dT = dG - dS
	if dT != 0 {
		bb = bb + 4
		ad = ad - dS
		dF = dR
		dG = dT
		dH = bc
		goto ct
	}
	dU = dR
	goto cq
cu:
	bc = dH
	goto cv
cw:
	dK = dJ
	goto cx
cy:
	bf = be
	goto cz
cA:
	dM = 8
	goto cB
cC:
	bh = bg
	goto cD
cE:
	dN = 4
	goto cF
cG:
	bj = bi
	goto cH
cI:
	dO = 2
	goto cJ
cK:
	dP = bk
	goto cL
cM:
	dQ = dI
	goto cN
cr:
	dV = dU
	goto cs
ar:
	bt = 0
	goto l
as:
	dY = dX
	goto at
au:
	bn = bm
	goto av
aw:
	dZ = 8
	goto ax
ay:
	bp = bo
	goto az
aA:
	d0 = 4
	goto aB
aC:
	br = bq
	goto aD
aE:
	d1 = 2
	goto aF
aG:
	d2 = bs
	goto aH
aI:
	d3 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if 0 < d3 {
		goto cO
	}
	ej = bu
cP:
	if bv != 0 {
		goto cQ
	}
	ek = 0
cR:
	bP = ek
	goto n
cO:
	gu = *(*int32)(unsafe.Add(a, uint32(G)))
	bx = gu
	ae = bw
	d4 = bu
	d5 = d3
	d6 = bu
cS:
	if ae != 0 {
		goto cT
	}
	by = -1
cU:
	d7 = 0
	d8 = 16
	bz = *(*int32)(unsafe.Add(a, uint32(bx)))
	bA = int32(uint32(bz) >> (uint(d8) % 32))
	if bA != 0 {
		goto cV
	}
	d9 = d7
cW:
	ea = 0
	if bA != 0 {
		goto cX
	}
	bB = bz
cY:
	bC = int32(uint32(bB) >> 8)
	if bC != 0 {
		goto cZ
	}
	eb = ea
c0:
	if bC != 0 {
		goto c1
	}
	bD = bB
c2:
	bE = int32(uint32(bD) >> 4)
	if bE != 0 {
		goto c3
	}
	ec = 0
c4:
	if bE != 0 {
		goto c5
	}
	bF = bD
c6:
	bG = int32(uint32(bF) >> 2)
	if bG != 0 {
		goto c7
	}
	ed = 0
c8:
	if bG != 0 {
		goto c9
	}
	ee = bF
da:
	if ae != 0 {
		goto db
	}
	ef = d9 | base.B2i32(bz != ea) | eb | ec | ed + base.B2i32(1 < uint32(ee))
dc:
	eg = (by^-1)&32 + d4 + ef
	eh = 1
	ei = d5 - eh
	if ei != 0 {
		bx = bx + 4
		ae = ae - eh
		d4 = eg
		d5 = ei
		d6 = by
		goto cS
	}
	ej = eg
	goto cP
cT:
	by = d6
	goto cU
cV:
	d9 = d8
	goto cW
cX:
	bB = bA
	goto cY
cZ:
	eb = 8
	goto c0
c1:
	bD = bC
	goto c2
c3:
	ec = 4
	goto c4
c5:
	bF = bE
	goto c6
c7:
	ed = 2
	goto c8
c9:
	ee = bG
	goto da
db:
	ef = d7
	goto dc
cQ:
	ek = ej
	goto cR
aJ:
	bP = 0
	goto n
aK:
	en = em
	goto aL
aM:
	bJ = bI
	goto aN
aO:
	eo = 8
	goto aP
aQ:
	bL = bK
	goto aR
aS:
	ep = 4
	goto aT
aU:
	bN = bM
	goto aV
aW:
	eq = 2
	goto aX
aY:
	er = bO
	goto aZ
by:
	Fn15026(m)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	Fn15027(m, 8982345, 735, 8452536)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	et = 0
	Fn15028(m, 4, 524291, et, et)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	au = h
	av = q
	aw = q
	goto h
bz:
	eu = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if 0 < eu {
		goto dd
	}
	eK = bQ
de:
	if bR != 0 {
		goto df
	}
	eL = 0
dg:
	cb = eL
	goto o
dd:
	gI = *(*int32)(unsafe.Add(a, uint32(H)))
	bT = gI
	af = bS
	ev = bQ
	ew = eu
	ex = bQ
dh:
	if af != 0 {
		goto di
	}
	bU = -1
dj:
	ey = 0
	ez = 16
	bV = *(*int32)(unsafe.Add(a, uint32(bT)))
	bW = int32(uint32(bV) >> (uint(ez) % 32))
	if bW != 0 {
		goto dk
	}
	eA = ey
dl:
	eB = 0
	if bW != 0 {
		goto dm
	}
	bX = bV
dn:
	bY = int32(uint32(bX) >> 8)
	if bY != 0 {
		goto do
	}
	eC = eB
dp:
	if bY != 0 {
		goto dq
	}
	bZ = bX
dr:
	b0 = int32(uint32(bZ) >> 4)
	if b0 != 0 {
		goto ds
	}
	eD = 0
dt:
	if b0 != 0 {
		goto du
	}
	b1 = bZ
dv:
	b2 = int32(uint32(b1) >> 2)
	if b2 != 0 {
		goto dw
	}
	eE = 0
dx:
	if b2 != 0 {
		goto dy
	}
	eF = b1
dz:
	if af != 0 {
		goto dA
	}
	eG = eA | base.B2i32(bV != eB) | eC | eD | eE + base.B2i32(1 < uint32(eF))
dB:
	eH = (bU^-1)&32 + ev + eG
	eI = 1
	eJ = ew - eI
	if eJ != 0 {
		bT = bT + 4
		af = af - eI
		ev = eH
		ew = eJ
		ex = bU
		goto dh
	}
	eK = eH
	goto de
di:
	bU = ex
	goto dj
dk:
	eA = ez
	goto dl
dm:
	bX = bW
	goto dn
do:
	eC = 8
	goto dp
dq:
	bZ = bY
	goto dr
ds:
	eD = 4
	goto dt
du:
	b1 = b0
	goto dv
dw:
	eE = 2
	goto dx
dy:
	eF = b2
	goto dz
dA:
	eG = ey
	goto dB
df:
	eL = eK
	goto dg
bA:
	cb = 0
	goto o
bB:
	eO = eN
	goto bC
bD:
	b5 = b4
	goto bE
bF:
	eP = 8
	goto bG
bH:
	b7 = b6
	goto bI
bJ:
	eQ = 4
	goto bK
bL:
	b9 = b8
	goto bM
bN:
	eR = 2
	goto bO
bP:
	eS = ca
	goto bQ
bR:
	Fn15026(m)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	Fn15027(m, 8982345, 748, 8452536)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	eT = 0
	Fn15028(m, 4, 108, eT, eT)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	f = h
	goto b
bS:
	eU = l
	goto bT
bU:
	eV = 0
	fz = base.B2i32(w == eV) - base.B2i32(l == eV)
	goto cf
dC:
	ai = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(w)+4))
	e7 = ai - gT
	if e7 != 0 {
		o = e7
		goto d
	}
	ch = 0
	if ai <= ch {
		o = ch
		goto d
	}
	e8 = ai<<2 - 4
	ci = e8 + ag
	e9 = ai + 1
	cj = ah + e8
dD:
	fa = *(*int32)(unsafe.Add(a, uint32(cj)))
	fb = *(*int32)(unsafe.Add(a, uint32(ci)))
	if fa == fb {
		goto dE
	}
	if uint32(fb) < uint32(fa) {
		goto dF
	}
	fe = -1
dG:
	o = fe
	goto d
bV:
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	if gS&4 == 0 {
		goto dC
	}
	goto bW
bX:
	j = x
	goto bY
dE:
	fc = 4
	fd = e9 - 1
	if 2 <= fd {
		ci = ci - fc
		e9 = fd
		cj = cj - fc
		goto dD
	}
	o = ch
	goto d
dF:
	fe = 1
	goto dG
b1:
	gU = *(*int32)(unsafe.Add(a, uint32(ah+j<<2)))
	if gU != 0 {
		goto dH
	}
	ak = -1
dI:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ak
	fg = ak ^ -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = fg
	fh = 1
	ck = fg&fh | ak&aj
	cl = j + fh
	goto b2
dH:
	ak = 0
	goto dI
b4:
	am = 0
	goto b5
b6:
	an = 0
	goto b7
b8:
	gX = *(*int32)(unsafe.Add(a, uint32(ag+j<<2)))
	if gX != 0 {
		goto dJ
	}
	ao = -1
dK:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ao
	fr = ao ^ -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = fr
	cm = fr | ao&K
	cn = j + 1
	goto b9
dJ:
	ao = 0
	goto dK
cb:
	aq = 0
	goto cc
cd:
	ar = 0
	goto ce
cg:
	Fn15026(m)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	Fn15027(m, 8982345, 756, 8452536)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	fA = 0
	Fn15028(m, 4, 132, fA, fA)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	f = h
	goto b
ch:
	g4 = *(*int32)(unsafe.Add(a, uint32(l3)+108))
	g5 = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	g6 = Fn14475(m, l3+92, g4, g5, b)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	if g6 == 0 {
		f = h
		goto b
	}
	goto ci
cj:
	k = -1
	goto ck
s:
	if 0 <= at {
		f = at
		goto b
	}
	Fn15026(m)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	Fn15027(m, 8982345, 793, 8452536)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	fV = 0
	Fn15028(m, 4, 114, fV, fV)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	f = at
	goto b
cl:
	if d < 11 {
		cp = -1
		goto i
	}
	if d == k {
		goto dL
	}
	co = i
	O = k
dM:
	if O+1 == d {
		goto dN
	}
dO:
	Fn15026(m)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	Fn15027(m, 8990324, 85, 9202542)
	a = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	fN = 0
	Fn15028(m, 4, 106, fN, fN)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	p = -1
e:
	at = p
	goto s
cm:
	if k == 0 {
		goto dP
	}
	base.MemoryCopy(m, l2, i, k)
	f = k
	goto b
cn:
	if d == k {
		goto dQ
	}
dR:
	Fn15026(m)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	Fn15027(m, 8990411, 87, 9204493)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	fC = 0
	Fn15028(m, 4, 137, fC, fC)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	N = -1
f:
	at = N
	goto s
dS:
	if fB == 107 {
		goto dT
	}
	as = i + 1
	z = d - 2
t:
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(z+as))))
	if hu != 204 {
		goto dU
	}
	if z != 0 {
		goto dV
	}
dW:
	N = z
	goto f
dQ:
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if fB&254 == 106 {
		goto dS
	}
	goto dR
dT:
	if d < 4 {
		goto u
	}
	fD = d - 3
	L = 0
dX:
	fE = L + i
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(fE+1))))
	if fF != 187 {
		goto dY
	}
	fH = L + 1
	if fD != fH {
		L = fH
		goto dX
	}
	as = d + i - 2
	z = 0
	goto t
u:
	Fn15026(m)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	Fn15027(m, 8990411, 106, 9204493)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	fI = 0
	Fn15028(m, 4, 138, fI, fI)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	N = -1
	goto f
dZ:
	if L == 0 {
		goto u
	}
	as = fE + 2
	z = fD - L
	goto t
dY:
	if fF == 186 {
		goto dZ
	}
	Fn15026(m)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	Fn15027(m, 8990411, 98, 9204493)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	fG = 0
	Fn15028(m, 4, 138, fG, fG)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	N = -1
	goto f
dU:
	Fn15026(m)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	Fn15027(m, 8990411, 115, 9204493)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	fJ = 0
	Fn15028(m, 4, 139, fJ, fJ)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	N = -1
	goto f
dV:
	base.MemoryCopy(m, l2, as, z)
	goto dW
dP:
	f = k
	goto b
i:
	p = cp
	goto e
dL:
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if hB == 0 {
		fM = 1
		co = i + fM
		O = d - fM
		goto dM
	}
	Fn15026(m)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	Fn15027(m, 8990324, 78, 9202542)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	fL = 0
	Fn15028(m, 4, 138, fL, fL)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	p = -1
	goto e
d0:
	A = 0
d1:
	fO = A + co
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(fO+1))))
	if fP != 255 {
		goto d2
	}
	fR = A + 1
	if O-1 != fR {
		A = fR
		goto d1
	}
d3:
	Fn15026(m)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	Fn15027(m, 8990324, 105, 9202542)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	fS = 0
	Fn15028(m, 4, 113, fS, fS)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	p = -1
	goto e
dN:
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	if hF == 1 {
		goto d0
	}
	goto dO
d4:
	if uint32(A) <= 7 {
		goto d5
	}
	P = O - A - 2
	if d < P {
		goto d6
	}
	if P == 0 {
		cp = P
		goto i
	}
	base.MemoryCopy(m, l2, fO+2, P)
	cp = P
	goto i
d7:
	if O-1 != A {
		goto d4
	}
	goto d3
d2:
	if fP == 0 {
		goto d7
	}
	Fn15026(m)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	Fn15027(m, 8990324, 97, 9202542)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	fQ = 0
	Fn15028(m, 4, 102, fQ, fQ)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	p = -1
	goto e
d5:
	Fn15026(m)
	a = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	Fn15027(m, 8990324, 110, 9202542)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	fT = 0
	Fn15028(m, 4, 103, fT, fT)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	p = -1
	goto e
d6:
	Fn15026(m)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	Fn15027(m, 8990324, 116, 9202542)
	a = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	fU = 0
	Fn15028(m, 4, 109, fU, fU)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	p = -1
	goto e
co:
	fW = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if fW != 0 {
		goto d8
	}
	hY = *(*int32)(unsafe.Add(a, uint32(b)+24))
	fX = hY - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fX
	cq = *(*int32)(unsafe.Add(a, uint32(b)+32))
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(hZ+fX<<2)))
	if uint32(cq) <= uint32(ax) {
		goto v
	}
	fY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ay = cq - ax
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fY - ay
	cr = 1
	cs = (fY - cr) & 15
	if ay&cr == 0 {
		ct = ay
		cu = cs
		goto w
	}
	fZ = 1
	f0 = ay - fZ
	if cs != 0 {
		ct = f0
		cu = cs - fZ
		goto w
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h1
	ct = f0
	cu = 15
w:
	if cq == ax+cr {
		goto v
	}
	cv = cu
	f1 = ct
d9:
	if cv == 0 {
		goto ea
	}
	cw = cv - 1
eb:
	if cw != 0 {
		goto ec
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h5
	f2 = 15
ed:
	f3 = f1 - 2
	if f3 != 0 {
		cv = f2
		f1 = f3
		goto d9
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ax
	goto r
d8:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fW - 1
	goto r
ea:
	h2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h3
	cw = 15
	goto eb
ec:
	f2 = cw - 1
	goto ed
}
func Fn19221(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, aN, l, b, aO, P, aP, c, Q, aQ, R, aR, S, aS, T, aT int32
	var U, aU, V, aV, W, aW, X, aX, Y, aY, Z, aZ, aa, a0, ab, a1 int32
	var ac, a2, ad, a3, a4, n, a5, a6, ae, af, ag, o, p, a7, w, a8 int32
	var d, x, a9, y, ba, z, bb, A, bc, B, bd, C, be, D, bf, E int32
	var bg, F, bh, G, bi, H, bj, I, bk, J, bl, K, bm, ah, e, ai int32
	var f, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, bn int32
	var q, bo, bp, r, s, i, bq, br, bs, L, ax, N, ay, t, O, bt int32
	var az, bu, g, aA, bv, aB, bw, aC, bx, aD, by, aE, bz, aF, bA, aG int32
	var bB, aH, bC, aI, bD, aJ, bE, bF, aK, j, u, aL, bG, bH, bI, bJ int32
	var aM, v, bK, bL, h int32
	k = 0
	aN = m.G0
	l = aN - 16
	m.G0 = l
	b = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if l3 == k {
		o = l3
		p = k
		goto c
	}
	if l4 == 0 {
		o = l3
		p = k
		goto c
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+75)))
	P = aO + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+75)) = uint8(P)
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+74)))
	c = 8
	Q = aP + int32(uint32(P)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+74)) = uint8(Q)
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+73)))
	R = aQ + int32(uint32(Q)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+73)) = uint8(R)
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	S = aR + int32(uint32(R)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(S)
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+71)))
	T = aS + int32(uint32(S)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+71)) = uint8(T)
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+70)))
	U = aT + int32(uint32(T)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+70)) = uint8(U)
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+69)))
	V = aU + int32(uint32(U)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(V)
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	W = aV + int32(uint32(V)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(W)
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+67)))
	X = aW + int32(uint32(W)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+67)) = uint8(X)
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+66)))
	Y = aX + int32(uint32(X)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+66)) = uint8(Y)
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	Z = aY + int32(uint32(Y)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+65)) = uint8(Z)
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	aa = aZ + int32(uint32(Z)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(aa)
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+63)))
	ab = a0 + int32(uint32(aa)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+63)) = uint8(ab)
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+62)))
	ac = a1 + int32(uint32(ab)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+62)) = uint8(ac)
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+61)))
	ad = a2 + int32(uint32(ac)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+61)) = uint8(ad)
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	a4 = a3 + int32(uint32(ad)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(a4)
	n = 0
	a5 = Fn19233(m, l0, l3, l4, n, n, n, n)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 == 0 {
		h = k
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ae != 0 {
		goto d
	}
	af = l4
e:
	if ae != 0 {
		goto f
	}
	ag = l3
g:
	o = ag
	p = af
c:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+75)))
	w = a7 + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+75)) = uint8(w)
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+74)))
	d = 8
	x = a8 + int32(uint32(w)>>(uint(d)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+74)) = uint8(x)
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+73)))
	y = a9 + int32(uint32(x)>>(uint(d)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+73)) = uint8(y)
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	z = ba + int32(uint32(y)>>(uint(d)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(z)
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+71)))
	A = bb + int32(uint32(z)>>(uint(d)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+71)) = uint8(A)
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+70)))
	B = bc + int32(uint32(A)>>(uint(d)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+70)) = uint8(B)
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+69)))
	C = bd + int32(uint32(B)>>(uint(d)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(C)
	be = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	D = be + int32(uint32(C)>>(uint(d)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(D)
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+67)))
	E = bf + int32(uint32(D)>>(uint(d)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+67)) = uint8(E)
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+66)))
	F = bg + int32(uint32(E)>>(uint(d)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+66)) = uint8(F)
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	G = bh + int32(uint32(F)>>(uint(d)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+65)) = uint8(G)
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	H = bi + int32(uint32(G)>>(uint(d)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(H)
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+63)))
	I = bj + int32(uint32(H)>>(uint(d)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+63)) = uint8(I)
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+62)))
	J = bk + int32(uint32(I)>>(uint(d)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+62)) = uint8(J)
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+61)))
	K = bl + int32(uint32(J)>>(uint(d)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+61)) = uint8(K)
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	ah = bm + int32(uint32(K)>>(uint(d)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(ah)
	if l2 == 0 {
		goto h
	}
	if l2 != 0 {
		goto i
	}
j:
	r = l1
	s = l2
k:
	i = 0
	bq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	br = Fn15127(m, bq, i, i, b+60, -1)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br == 0 {
		h = i
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ax = 8
	N = int32(uint32((L^base.I32_rotr(L, int32(16)))&-16711936)>>(uint(ax)%32)) ^ base.I32_rotr(L, ax)
	ay = 1073741824
	if uint32(ay) <= uint32(s) {
		goto l
	}
	t = s
m:
	O = N + int32(uint32(t+15)>>4)
	if uint32(N) <= uint32(O) {
		goto n
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+71)))
	az = bt + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+71)) = uint8(az)
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+70)))
	g = 8
	aA = bu + int32(uint32(az)>>(uint(g)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+70)) = uint8(aA)
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+69)))
	aB = bv + int32(uint32(aA)>>(uint(g)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(aB)
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	aC = bw + int32(uint32(aB)>>(uint(g)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(aC)
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+67)))
	aD = bx + int32(uint32(aC)>>(uint(g)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+67)) = uint8(aD)
	by = int32(*(*uint8)(unsafe.Add(a, uint32(b)+66)))
	aE = by + int32(uint32(aD)>>(uint(g)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+66)) = uint8(aE)
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	aF = bz + int32(uint32(aE)>>(uint(g)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+65)) = uint8(aF)
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	aG = bA + int32(uint32(aF)>>(uint(g)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(aG)
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+63)))
	aH = bB + int32(uint32(aG)>>(uint(g)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+63)) = uint8(aH)
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+62)))
	aI = bC + int32(uint32(aH)>>(uint(g)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+62)) = uint8(aI)
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+61)))
	aJ = bD + int32(uint32(aI)>>(uint(g)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+61)) = uint8(aJ)
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	bF = bE + int32(uint32(aJ)>>(uint(g)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(bF)
	if O != 0 {
		goto o
	}
	aK = t
p:
	j = aK
	u = 0
q:
	aL = 8
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = int32(uint32((base.I32_rotr(u, int32(16))^u)&-16711936)>>(uint(aL)%32)) ^ base.I32_rotr(u, aL)
	bG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bH = Fn15131(m, bG, r, l+12, r, j)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH == 0 {
		h = i
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if bJ != j {
		h = i
		goto b
	}
	aM = s - j
	if aM != 0 {
		r = r + j
		s = aM
		goto k
	}
	v = 0
	bK = Fn19233(m, l0, o, p, v, v, v, v)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	h = bK
b:
	m.G0 = l + 16
	return h
a:
	return 0
d:
	af = 1
	goto e
f:
	ag = 0
	goto g
h:
	e = 255
	ai = w&e + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+75)) = uint8(ai)
	f = 8
	aj = x&e + int32(uint32(ai)>>(uint(f)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+74)) = uint8(aj)
	ak = y&e + int32(uint32(aj)>>(uint(f)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+73)) = uint8(ak)
	al = z&e + int32(uint32(ak)>>(uint(f)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(al)
	am = A&e + int32(uint32(al)>>(uint(f)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+71)) = uint8(am)
	an = B&e + int32(uint32(am)>>(uint(f)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+70)) = uint8(an)
	ao = C&e + int32(uint32(an)>>(uint(f)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(ao)
	ap = D&e + int32(uint32(ao)>>(uint(f)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(ap)
	aq = E&e + int32(uint32(ap)>>(uint(f)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+67)) = uint8(aq)
	ar = F&e + int32(uint32(aq)>>(uint(f)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+66)) = uint8(ar)
	as = G&e + int32(uint32(ar)>>(uint(f)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+65)) = uint8(as)
	at = H&e + int32(uint32(as)>>(uint(f)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(at)
	au = I&e + int32(uint32(at)>>(uint(f)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+63)) = uint8(au)
	av = J&e + int32(uint32(au)>>(uint(f)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+62)) = uint8(av)
	aw = K&e + int32(uint32(av)>>(uint(f)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+61)) = uint8(aw)
	bn = ah + int32(uint32(aw)>>(uint(f)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(bn)
	q = 0
	bo = Fn19233(m, l0, o, p, q, q, q, q)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	h = bo
	goto b
i:
	base.MemoryFill(m, l1, int32(0), l2)
	goto j
l:
	t = ay
	goto m
n:
	j = t
	u = O
	goto q
o:
	aK = 0 - N<<4
	goto p
}
func Fn19839(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aK, aL, aM, aN, b, aC, h, ai, i, z, aj, ak, al, am, an, e int32
	var A, Q, B, f, C, R, D, E, ao, ap, aq, ar, F, G, H, I int32
	var as, at, au, av, J, K, L, N, aw, ax, ay, O, j, k, c, l int32
	var S, n, g, o, T, p, q, r, s, t, u, v, w, x, y, P int32
	var az, aA, aD, d, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af int32
	var ag, ah, aE, aB, aF, aG, aH, aI, aJ int32
	if l2 != 0 {
		aK = *(*int32)(unsafe.Add(a, uint32(l0)))
		aL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		aM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		aN = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		b = l1
		aC = l2
		h = aL
		ai = aK
		i = aM
		z = aN
		for {
			aj = *(*int32)(unsafe.Add(a, uint32(b+12)))
			ak = *(*int32)(unsafe.Add(a, uint32(b+4)))
			al = *(*int32)(unsafe.Add(a, uint32(b+8)))
			am = *(*int32)(unsafe.Add(a, uint32(b)))
			an = *(*int32)(unsafe.Add(a, uint32(b+16)))
			e = 3
			A = base.I32_rotl(am+((i^z)&h^z+ai), e)
			Q = 7
			B = base.I32_rotl(z+ak+(A&(h^i)^i), Q)
			f = 11
			C = base.I32_rotl(i+al+(B&(A^h)^h), f)
			R = 19
			D = base.I32_rotl(h+aj+(C&(A^B)^A), R)
			E = base.I32_rotl(an+A+(D&(C^B)^B), e)
			ao = *(*int32)(unsafe.Add(a, uint32(b+32)))
			ap = *(*int32)(unsafe.Add(a, uint32(b+28)))
			aq = *(*int32)(unsafe.Add(a, uint32(b+24)))
			ar = *(*int32)(unsafe.Add(a, uint32(b+20)))
			F = base.I32_rotl(B+ar+(E&(D^C)^C), Q)
			G = base.I32_rotl(C+aq+(F&(D^E)^D), f)
			H = base.I32_rotl(D+ap+(G&(F^E)^E), R)
			I = base.I32_rotl(E+ao+(H&(G^F)^F), e)
			as = *(*int32)(unsafe.Add(a, uint32(b+48)))
			at = *(*int32)(unsafe.Add(a, uint32(b+44)))
			au = *(*int32)(unsafe.Add(a, uint32(b+40)))
			av = *(*int32)(unsafe.Add(a, uint32(b+36)))
			J = base.I32_rotl(F+av+(I&(G^H)^G), Q)
			K = base.I32_rotl(G+au+(J&(H^I)^H), f)
			L = base.I32_rotl(H+at+(K&(J^I)^I), R)
			N = base.I32_rotl(I+as+(L&(J^K)^J), e)
			aw = *(*int32)(unsafe.Add(a, uint32(b+60)))
			ax = *(*int32)(unsafe.Add(a, uint32(b+56)))
			ay = *(*int32)(unsafe.Add(a, uint32(b+52)))
			O = base.I32_rotl(J+ay+(N&(L^K)^K), Q)
			j = base.I32_rotl(K+ax+(O&(L^N)^L), f)
			k = base.I32_rotl(L+aw+(j&(N^O)^N), R)
			c = 1518500249
			l = base.I32_rotl(am+N+(k&(j|O)|j&O)+c, e)
			S = 5
			n = base.I32_rotl(O+an+(l&(j|k)|j&k)+c, S)
			g = 9
			o = base.I32_rotl(j+ao+(n&(l|k)|l&k)+c, g)
			T = 13
			p = base.I32_rotl(k+as+(o&(n|l)|n&l)+c, T)
			q = base.I32_rotl(ak+l+(p&(n|o)|n&o)+c, e)
			r = base.I32_rotl(n+ar+(q&(p|o)|p&o)+c, S)
			s = base.I32_rotl(o+av+(r&(p|q)|p&q)+c, g)
			t = base.I32_rotl(p+ay+(s&(r|q)|r&q)+c, T)
			u = base.I32_rotl(al+q+(t&(r|s)|r&s)+c, e)
			v = base.I32_rotl(r+aq+(u&(t|s)|t&s)+c, S)
			w = base.I32_rotl(s+au+(v&(t|u)|t&u)+c, g)
			x = base.I32_rotl(t+ax+(w&(v|u)|v&u)+c, T)
			y = base.I32_rotl(aj+u+(x&(v|w)|v&w)+c, e)
			P = base.I32_rotl(v+ap+(y&(x|w)|x&w)+c, S)
			az = base.I32_rotl(w+at+(P&(x|y)|x&y)+c, g)
			aA = base.I32_rotl(x+aw+(az&(P|y)|P&y)+c, T)
			aD = aA ^ az
			d = 1859775393
			U = base.I32_rotl(am+y+(aD^P)+d, e)
			V = base.I32_rotl(P+ao+(U^aD)+d, g)
			W = base.I32_rotl(az+an+(V^(U^aA))+d, f)
			X = 15
			Y = base.I32_rotl(aA+as+(V^U^W)+d, X)
			Z = base.I32_rotl(al+U+(W^V^Y)+d, e)
			aa = base.I32_rotl(V+au+(W^Y^Z)+d, g)
			ab = base.I32_rotl(W+aq+(aa^(Y^Z))+d, f)
			ac = base.I32_rotl(Y+ax+(aa^Z^ab)+d, X)
			ad = base.I32_rotl(ak+Z+(ab^aa^ac)+d, e)
			ae = base.I32_rotl(aa+av+(ab^ac^ad)+d, g)
			af = base.I32_rotl(ab+ar+(ae^(ac^ad))+d, f)
			ag = base.I32_rotl(ac+ay+(ae^ad^af)+d, X)
			ah = base.I32_rotl(aj+ad+(af^ae^ag)+d, e)
			aE = ai + ah
			*(*int32)(unsafe.Add(a, uint32(l0))) = aE
			aB = base.I32_rotl(ae+at+(af^ag^ah)+d, g)
			aF = aB + z
			*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aF
			aG = base.I32_rotl(af+ap+(ag^ah^aB)+d, f)
			aH = aG + i
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aH
			aI = base.I32_rotl(ag+aw+(aB^ah^aG)+d, X) + h
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aI
			aJ = aC - 1
			if aJ != 0 {
				b = b - -64
				aC = aJ
				h = aI
				ai = aE
				i = aH
				z = aF
				continue
			}
			break
			break
		}
	} else {
	}
	return
}
func Fn19950(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bn, bo, bp, bq, L, N, br, bs, bt, bu, l, O, P, bv, bw, bx int32
	var by, n, o, p, q, r, i, s, Q, R, j, t, bz, bA, u, S int32
	var T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, v, w int32
	var x, y, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au int32
	var b, av, aw, c, ax, ay, az, aA, aB, aC, aD, d, aE, aF, e, aG int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, z, A, B, aY, aZ, a0, a1, a2, a3, a4, a5, C, D, E, a6 int32
	var a7, a8, a9, ba, bb, bc, F, G, H, bd, be, bf, bg, bh, bi, I int32
	var J, K, bj, bk, k, f, bl, bm, bB, bC, bD, bE int32
	var bF, bG, bH, bI, g, h int64
	_, _, _ = bw, bz, bB
	bn = m.G0
	m.G0 = bn - 32
	bo = m.G0
	if bo < 0 {
		goto d
	}
	bp = Fn19928(m)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp == 0 {
		goto e
	}
b:
	bE = m.G0
	m.G0 = bE + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	br = *(*int32)(unsafe.Add(a, _consts[108]))
	if br != 0 {
		goto g
	}
	bt = Fn19928(m)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt != 0 {
		goto h
	}
	bH = *(*int64)(unsafe.Add(a, _consts[141]))
	*(*int64)(unsafe.Add(a, _consts[108])) = bH
	bI = *(*int64)(unsafe.Add(a, _consts[142]))
	*(*int64)(unsafe.Add(a, _consts[118])) = bI
	l = *(*int32)(unsafe.Add(a, _consts[143]))
	if l != 0 {
		goto i
	}
j:
	g = 0
	*(*int64)(unsafe.Add(a, _consts[110])) = g
	*(*int64)(unsafe.Add(a, _consts[120])) = g
	*(*int64)(unsafe.Add(a, _consts[112])) = g
	*(*int64)(unsafe.Add(a, _consts[117])) = g
	*(*int64)(unsafe.Add(a, _consts[111])) = g
	O = 0
	*(*int32)(unsafe.Add(a, _consts[119])) = O
	n = O
c:
	*(*int32)(unsafe.Add(a, _consts[123])) = n
	o = 0
	*(*uint8)(unsafe.Add(a, _consts[109])) = uint8(o)
	*(*int32)(unsafe.Add(a, _consts[110])) = o
	p = o
k:
	q = p & 255
	if uint32(q) < uint32(l0) {
		goto l
	}
	f = l0
	bl = l1
	bm = q
m:
	if f != 0 {
		goto n
	}
o:
	bB = 25704628
	bC = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	bD = bC - f
	*(*uint8)(unsafe.Add(a, _consts[109])) = uint8(bD)
	goto b
a:
	return
e:
	L = 0
	if l1 != 0 {
		goto p
	}
	N = L
q:
	if N != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[108])) = 0
	goto b
p:
	N = base.B2i32(L < l0)
	goto q
g:
	bs = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	p = bs
	goto k
i:
	P = *(*int32)(unsafe.Add(a, _consts[144]))
	if P != 0 {
		goto r
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l)+56))
	bw = m.T0[bv].(func(*base.Module, int32, int32, int32) int32)(m, l, 44, 25704516)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, _consts[110]))
	n = by
	goto c
h:
	bF = *(*int64)(unsafe.Add(a, _consts[142]))
	*(*int64)(unsafe.Add(a, _consts[118])) = bF
	bG = *(*int64)(unsafe.Add(a, _consts[141]))
	*(*int64)(unsafe.Add(a, _consts[108])) = bG
	goto j
r:
	h = 0
	*(*int64)(unsafe.Add(a, _consts[115])) = h
	*(*int64)(unsafe.Add(a, _consts[124])) = h
	*(*int64)(unsafe.Add(a, _consts[116])) = h
	*(*int64)(unsafe.Add(a, _consts[121])) = h
	*(*int64)(unsafe.Add(a, _consts[113])) = h
	*(*int32)(unsafe.Add(a, _consts[111])) = P
	n = 0
	goto c
l:
	r = l0
	i = l1
	s = q
	Q = base.B2i32(p&255 == 0)
s:
	if Q&1 == 0 {
		goto t
	}
	j = r
	t = i
u:
	bz = 25704548
	bA = *(*int32)(unsafe.Add(a, _consts[110]))
	u = bA + 1
	*(*int32)(unsafe.Add(a, _consts[110])) = u
	S = *(*int32)(unsafe.Add(a, _consts[111]))
	T = *(*int32)(unsafe.Add(a, _consts[108]))
	U = *(*int32)(unsafe.Add(a, _consts[112]))
	V = *(*int32)(unsafe.Add(a, _consts[113]))
	W = *(*int32)(unsafe.Add(a, _consts[114]))
	X = *(*int32)(unsafe.Add(a, _consts[115]))
	Y = *(*int32)(unsafe.Add(a, _consts[116]))
	Z = *(*int32)(unsafe.Add(a, _consts[117]))
	aa = *(*int32)(unsafe.Add(a, _consts[118]))
	ab = *(*int32)(unsafe.Add(a, _consts[119]))
	ac = *(*int32)(unsafe.Add(a, _consts[120]))
	ad = *(*int32)(unsafe.Add(a, _consts[121]))
	ae = *(*int32)(unsafe.Add(a, _consts[122]))
	af = *(*int32)(unsafe.Add(a, _consts[123]))
	ag = *(*int32)(unsafe.Add(a, _consts[124]))
	v = S
	w = Z
	x = V
	y = ad
	ah = T
	ai = u
	aj = U
	ak = W
	al = X
	am = aa
	an = ac
	ao = af
	ap = ag
	aq = Y
	ar = ab
	as = ae
	at = 10
v:
	au = y + as
	b = 16
	av = base.I32_rotl(ao^au, b)
	aw = av + ap
	c = 12
	ax = base.I32_rotl(aw^y, c)
	ay = ax + au
	az = v + ah
	aA = base.I32_rotl(ai^az, b)
	aB = aA + aj
	aC = base.I32_rotl(aB^v, c)
	aD = aC + az
	d = 8
	aE = base.I32_rotl(aD^aA, d)
	aF = aE + aB
	e = 7
	aG = base.I32_rotl(aF^aC, e)
	aH = ay + aG
	aI = w + am
	aJ = base.I32_rotl(ar^aI, b)
	aK = aJ + an
	aL = base.I32_rotl(aK^w, c)
	aM = aL + aI
	aN = base.I32_rotl(aM^aJ, d)
	aO = base.I32_rotl(aH^aN, b)
	aP = x + ak
	aQ = base.I32_rotl(al^aP, b)
	aR = aQ + aq
	aS = base.I32_rotl(aR^x, c)
	aT = aS + aP
	aU = base.I32_rotl(aT^aQ, d)
	aV = aU + aR
	aW = aO + aV
	aX = base.I32_rotl(aW^aG, c)
	z = aX + aH
	A = base.I32_rotl(z^aO, d)
	B = A + aW
	aY = base.I32_rotl(B^aX, e)
	aZ = base.I32_rotl(av^ay, d)
	a0 = aZ + aw
	a1 = base.I32_rotl(a0^ax, e)
	a2 = a1 + aM
	a3 = base.I32_rotl(a2^aU, b)
	a4 = a3 + aF
	a5 = base.I32_rotl(a4^a1, c)
	C = a5 + a2
	D = base.I32_rotl(C^a3, d)
	E = D + a4
	a6 = base.I32_rotl(E^a5, e)
	a7 = aK + aN
	a8 = base.I32_rotl(a7^aL, e)
	a9 = a8 + aT
	ba = base.I32_rotl(a9^aE, b)
	bb = ba + a0
	bc = base.I32_rotl(bb^a8, c)
	F = bc + a9
	G = base.I32_rotl(F^ba, d)
	H = G + bb
	bd = base.I32_rotl(H^bc, e)
	be = base.I32_rotl(aS^aV, e)
	bf = be + aD
	bg = base.I32_rotl(aZ^bf, b)
	bh = bg + a7
	bi = base.I32_rotl(bh^be, c)
	I = bi + bf
	J = base.I32_rotl(I^bg, d)
	K = J + bh
	bj = base.I32_rotl(K^bi, e)
	bk = at - 1
	if bk != 0 {
		v = aY
		w = bd
		x = bj
		y = a6
		ah = I
		ai = G
		aj = E
		ak = F
		al = D
		am = C
		an = K
		ao = J
		ap = H
		aq = B
		ar = A
		as = z
		at = bk
		goto v
	}
	k = 64
	*(*uint8)(unsafe.Add(a, _consts[109])) = uint8(k)
	*(*int32)(unsafe.Add(a, _consts[125])) = J + af
	*(*int32)(unsafe.Add(a, _consts[126])) = A + ab
	*(*int32)(unsafe.Add(a, _consts[127])) = D + X
	*(*int32)(unsafe.Add(a, _consts[128])) = G + u
	*(*int32)(unsafe.Add(a, _consts[129])) = H + ag
	*(*int32)(unsafe.Add(a, _consts[130])) = K + ac
	*(*int32)(unsafe.Add(a, _consts[131])) = B + Y
	*(*int32)(unsafe.Add(a, _consts[132])) = E + U
	*(*int32)(unsafe.Add(a, _consts[133])) = a6 + ad
	*(*int32)(unsafe.Add(a, _consts[134])) = bd + Z
	*(*int32)(unsafe.Add(a, _consts[135])) = bj + V
	*(*int32)(unsafe.Add(a, _consts[136])) = aY + S
	*(*int32)(unsafe.Add(a, _consts[137])) = z + ae
	*(*int32)(unsafe.Add(a, _consts[138])) = C + aa
	*(*int32)(unsafe.Add(a, _consts[139])) = F + W
	*(*int32)(unsafe.Add(a, _consts[140])) = I + T
	if k < j {
		r = j
		i = t
		s = k
		Q = 0
		goto s
	}
	f = j
	bl = t
	bm = k
	goto m
t:
	if s != 0 {
		goto w
	}
x:
	R = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	j = r - R
	t = i + R
	goto u
w:
	base.MemoryCopy(m, i, int32(25704564), s)
	goto x
n:
	base.MemoryCopy(m, bl, bm-f+25704564, f)
	goto o
}
func Fn20016(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bb, cO, w, bc, bd, cP, cQ, cR, cS, cT, cU, E, T, cV, cW, U int32
	var be, bf, bg, bh, V, bi, cX, cY, cZ, b, W, X, Y, F, bj, bk int32
	var Z, aa, ab, bl, p, ac, bm, ad, bn, ae, c0, af, ag, h, ah, c1 int32
	var bo, bp, bq, br, bs, bt, c2, q, ai, bu, aj, bv, ak, c3, al, am int32
	var i, an, c4, bw, bx, by, bz, c5, c6, bA, bB, G, ao, ap, r, aq int32
	var bC, ar, bD, as, c7, at, au, j, av, c8, bE, bF, bG, bH, c9, B int32
	var bI, da, db, dc, bJ, bK, dd, aw, de, x, df, H, dg, dh, di, dj int32
	var dk, dl, C, dm, dn, do, bL, dp, f, D, dq, dr, ds, dt, du, dv int32
	var bM, dw, dx, dy, dz, dA, dB, I, ax, y, dC, dD, ay, bN, bO, J int32
	var az, bP, dE, dF, bQ, dG, K, L, aA, z, dH, N, dI, dJ, dK, A int32
	var k, dL, e, dM, bR, bS, dN, bT, aB, bU, bV, bW, bX, bY, s, O int32
	var dO, aC, aD, dP, bZ, dQ, b0, dR, dS, b1, dT, b2, aE, dU, dV, b3 int32
	var dW, b4, aF, dX, dY, b5, dZ, b6, d0, d1, b7, d2, b8, d3, d4, b9 int32
	var d5, ca, d6, d7, d8, d9, d, cb, ea, eb, ec, c, aG, aH, aI, P int32
	var cc, cd, aJ, aK, aL, ce, t, aM, cf, aN, cg, aO, ed, aP, aQ, l int32
	var aR, ee, ch, ci, cj, ck, cl, cm, ef, u, aS, cn, aT, co, aU, eg int32
	var aV, aW, n, aX, eh, cp, cq, cr, cs, ei, ej, ct, cu, Q, aY, aZ int32
	var v, a0, cv, a1, cw, a2, ek, a3, a4, o, a5, el, cx, cy, cz, cA int32
	var em, R, cB, cC, en, eo, ep, a6, eq, er, cD, es, et, eu, S, ev int32
	var ew, g int32
	var cE, cF, cG, cH, cI, cJ, ex, a7, cK, cL, ey, a8, a9, cM, ba, ez int64
	var cN, eA int64
	_ = db
	bb = 0
	cO = m.G0
	w = cO - 16
	m.G0 = w
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if bc != 0 {
		g = bc
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, _consts[145]))
	if bd != 0 {
		goto r
	}
s:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if uint32(cR) < 3 {
		goto f
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if cS == 0 {
		goto g
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	if cU == 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	T = *(*int32)(unsafe.Add(a, uint32(E)+24))
	if T < 0 {
		goto t
	}
	U = T
u:
	be = *(*int32)(unsafe.Add(a, uint32(E)))
	if be == 0 {
		goto v
	}
	bf = be
	cH = 0
w:
	cI = cH + 100
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+40))
	if bg != 0 {
		bf = bg
		cH = cI
		goto w
	}
	cJ = cI
x:
	if U == 0 {
		goto h
	}
	ex = base.I64_div_s(cJ, base.I64_extend_i32_s(U))
	if 24 < base.I32_wrap_i64(ex) {
		goto g
	}
h:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if bh == 0 {
		goto e
	}
	V = bh
y:
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = 1
	bi = *(*int32)(unsafe.Add(a, uint32(V)+48))
	if bi != 0 {
		V = bi
		goto y
	}
e:
	ev = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	if ev != 0 {
		goto f
	}
	ew = 5
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(ew)
f:
	g = 0
c:
	m.G0 = w + 16
	return g
r:
	cP = m.T0[bd].(func(*base.Module, int32) int32)(m, 400)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	if cP != 0 {
		g = 10
		goto c
	}
	goto s
a:
	return 0
g:
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	if cX != 0 {
		goto z
	}
	dl = m.G0
	C = dl - 16
	m.G0 = C
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if dm != 0 {
		A = bb
		goto d
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if dn == 0 {
		A = bb
		goto d
	}
	do = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	bL = m.T0[do].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, 1, C+12, 0)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if bL != 0 {
		K = bL
		L = f
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)+20))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(f)+28)))
	if dq&4 == 0 {
		goto j
	}
	dr = *(*int32)(unsafe.Add(a, uint32(D)+28))
	ds = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if uint32(dr) < uint32(ds) {
		goto j
	}
	dt = *(*int32)(unsafe.Add(a, uint32(D)+104))
	if dt == 0 {
		y = f
		goto k
	}
	du = Fn20013(m, f)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	I = du
l:
	ax = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if I != 0 {
		K = I
		L = ax
		goto i
	}
	if ax != 0 {
		y = ax
		goto k
	}
	bQ = 0
A:
	dG = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(dG)
	K = 0
	L = bQ
i:
	if L == 0 {
		A = K
		goto d
	}
	aA = K
	z = L
B:
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(z)+28)))
	if dH&32 != 0 {
		goto C
	}
	Fn19977(m, z)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	A = aA
d:
	m.G0 = C + 16
	if A != 0 {
		g = A
		goto c
	}
	k = 0
	dL = m.G0
	e = dL - 16
	m.G0 = e
	if l1 == k {
		d = k
		goto b
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if dM == 4 {
		d = k
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	if bS == 0 {
		d = k
		goto b
	}
	dN = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(dN)
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if bT != 0 {
		goto D
	}
	s = k
	O = k
E:
	a7 = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if dO != 0 {
		goto F
	}
	a9 = a7
G:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	aD = 8
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = int32(uint32((aC^base.I32_rotr(aC, int32(16)))&-16711936)>>(uint(aD)%32)) ^ base.I32_rotr(aC, aD)
	dP = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	bZ = m.T0[dP].(func(*base.Module, int32, int32, int32, int64) int32)(m, bR, e+aD, 4, a9)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	if bZ != 0 {
		d = bZ
		goto b
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	cM = a9 + 4
	dR = *(*int32)(unsafe.Add(a, uint32(b0)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+12))
	b1 = m.T0[dS].(func(*base.Module, int32, int32, int32, int64) int32)(m, b0, l1, s, cM)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	if b1 != 0 {
		d = b1
		goto b
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aE = 8
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = int32(uint32((s^base.I32_rotr(s, int32(16)))&-16711936)>>(uint(aE)%32)) ^ base.I32_rotr(s, aE)
	ba = cM + base.I64_extend_i32_u(s)
	dU = *(*int32)(unsafe.Add(a, uint32(b2)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+12))
	b3 = m.T0[dV].(func(*base.Module, int32, int32, int32, int64) int32)(m, b2, e+aE, 4, ba)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	if b3 != 0 {
		d = b3
		goto b
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aF = 8
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = int32(uint32((O^base.I32_rotr(O, int32(16)))&-16711936)>>(uint(aF)%32)) ^ base.I32_rotr(O, aF)
	dX = *(*int32)(unsafe.Add(a, uint32(b4)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+12))
	b5 = m.T0[dY].(func(*base.Module, int32, int32, int32, int64) int32)(m, b4, e+aF, 4, ba+4)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	if b5 != 0 {
		d = b5
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	d0 = *(*int32)(unsafe.Add(a, uint32(b6)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+12))
	b7 = m.T0[d1].(func(*base.Module, int32, int32, int32, int64) int32)(m, b6, 23767424, 8, ba+8)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	if b7 != 0 {
		d = b7
		goto b
	}
	ez = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = ez + base.I64_extend_i32_u(s+20)
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	d3 = *(*int32)(unsafe.Add(a, uint32(b8)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+24))
	b9 = m.T0[d4].(func(*base.Module, int32, int32) int32)(m, b8, e+8)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	if b9 != 0 {
		d = b9
		goto b
	}
	cN = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	eA = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if eA <= cN {
		d = 0
		goto b
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	d6 = *(*int32)(unsafe.Add(a, uint32(ca)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+16))
	d8 = m.T0[d7].(func(*base.Module, int32, int64) int32)(m, ca, cN)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	d = d8
b:
	m.G0 = e + 16
	if d != 0 {
		g = d
		goto c
	}
	cb = Fn20027(m, l0, 0)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	if cb != 0 {
		g = cb
		goto c
	}
	eb = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	ec = m.G0
	c = ec - 176
	m.G0 = c
	aG = *(*int32)(unsafe.Add(a, uint32(eb)))
	if aG != 0 {
		goto H
	}
	ct = 0
	base.MemoryFill(m, c, ct, int32(128))
	cu = ct
I:
	Q = cu
	aY = 1
J:
	aZ = *(*int32)(unsafe.Add(a, uint32(c+aY<<2)))
	if aZ == 0 {
		R = Q
		goto m
	}
	if Q == 0 {
		goto K
	}
	a0 = Q
	a1 = c + 128
	a2 = aZ
	v = a0
	cv = a1
	cw = a2
L:
	ek = *(*int32)(unsafe.Add(a, uint32(v)+24))
	a4 = cv
	a5 = cw
	a3 = a4
	o = a5
M:
	el = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if uint32(ek) < uint32(el) {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(a3)+16)) = o
	cy = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if cy != 0 {
		a4 = o
		a5 = cy
		a3 = a4
		o = a5
		goto M
	}
	cz = v
	cA = o
O:
	*(*int32)(unsafe.Add(a, uint32(cA)+16)) = cz
	em = *(*int32)(unsafe.Add(a, uint32(c)+144))
	R = em
m:
	cB = aY + 1
	if cB != 32 {
		Q = R
		aY = cB
		goto J
	}
	m.G0 = c + 176
	cC = Fn20028(m, l0, R)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	if cC != 0 {
		g = cC
		goto c
	}
	eo = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	Fn20026(m, eo)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	eq = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(eq) < uint32(a6) {
		goto P
	}
n:
	if l2 != 0 {
		goto e
	}
	et = Fn20017(m, l0, l1)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	S = et
o:
	if S != 0 {
		g = S
		goto c
	}
	goto e
t:
	cE = 1000000000
	cV = *(*int32)(unsafe.Add(a, uint32(E)+36))
	cW = *(*int32)(unsafe.Add(a, uint32(E)+32))
	cF = base.I64_div_s(0-base.I64_extend_i32_s(T)<<10, base.I64_extend_i32_s(cV+cW))
	if cE <= cF {
		goto Q
	}
	cG = cF
R:
	U = base.I32_wrap_i64(cG)
	goto u
Q:
	cG = cE
	goto R
v:
	cJ = 0
	goto x
z:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 0
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	cZ = m.G0
	b = cZ - 176
	m.G0 = b
	W = *(*int32)(unsafe.Add(a, uint32(cY)))
	if W != 0 {
		goto S
	}
	bA = 0
	base.MemoryFill(m, b, bA, int32(128))
	bB = bA
T:
	G = bB
	ao = 1
U:
	ap = *(*int32)(unsafe.Add(a, uint32(b+ao<<2)))
	if ap == 0 {
		B = G
		goto p
	}
	if G == 0 {
		goto V
	}
	aq = G
	ar = b + 128
	as = ap
	r = aq
	bC = ar
	bD = as
W:
	c7 = *(*int32)(unsafe.Add(a, uint32(r)+24))
	au = bC
	av = bD
	at = au
	j = av
X:
	c8 = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if uint32(c7) < uint32(c8) {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = j
	bF = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if bF != 0 {
		au = j
		av = bF
		at = au
		j = av
		goto X
	}
	bG = r
	bH = j
Z:
	*(*int32)(unsafe.Add(a, uint32(bH)+16)) = bG
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	B = c9
p:
	bI = ao + 1
	if bI != 32 {
		G = B
		ao = bI
		goto U
	}
	m.G0 = b + 176
	if B == 0 {
		goto aa
	}
	bK = B
ab:
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aw = Fn20025(m, l0, bK, dd, 1)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if x == 0 {
		goto q
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(x)+28)))
	if df&32 != 0 {
		goto ac
	}
	Fn19977(m, x)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
q:
	if aw != 0 {
		S = aw
		goto o
	}
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	Fn20026(m, dj)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	S = aw
	goto o
S:
	X = W
ad:
	Y = *(*int32)(unsafe.Add(a, uint32(X)+40))
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = Y
	if Y != 0 {
		X = Y
		goto ad
	}
	base.MemoryFill(m, b, int32(0), int32(128))
	F = W
ae:
	bj = *(*int32)(unsafe.Add(a, uint32(F)+16))
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = bk
	Z = F
	aa = bk
af:
	ab = b + aa<<2
	bl = *(*int32)(unsafe.Add(a, uint32(ab)))
	if bl == 0 {
		goto ag
	}
	ac = bl
	ad = b + 128
	ae = Z
	p = ac
	bm = ad
	bn = ae
ah:
	c0 = *(*int32)(unsafe.Add(a, uint32(p)+24))
	ag = bm
	ah = bn
	af = ag
	h = ah
ai:
	c1 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if uint32(c0) < uint32(c1) {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = h
	bp = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if bp != 0 {
		ag = h
		ah = bp
		af = ag
		h = ah
		goto ai
	}
	bq = p
	br = h
ak:
	*(*int32)(unsafe.Add(a, uint32(br)+16)) = bq
	bs = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0
	bt = aa + 1
	if bt != 31 {
		Z = bs
		aa = bt
		goto af
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ai = c2
	aj = b + 128
	ak = bs
	q = ai
	bu = aj
	bv = ak
al:
	c3 = *(*int32)(unsafe.Add(a, uint32(q)+24))
	am = bu
	an = bv
	al = am
	i = an
am:
	c4 = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if uint32(c3) < uint32(c4) {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = i
	bx = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if bx != 0 {
		am = i
		an = bx
		al = am
		i = an
		goto am
	}
	by = q
	bz = i
ao:
	*(*int32)(unsafe.Add(a, uint32(bz)+16)) = by
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c5
ap:
	if bj != 0 {
		F = bj
		goto ae
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(b)))
	bB = c6
	goto T
ag:
	*(*int32)(unsafe.Add(a, uint32(ab))) = Z
	goto ap
aj:
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = p
	bo = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if bo != 0 {
		ac = bo
		ad = p
		ae = h
		p = ac
		bm = ad
		bn = ae
		goto ah
	}
	bq = h
	br = p
	goto ak
an:
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = q
	bw = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if bw != 0 {
		ai = bw
		aj = q
		ak = i
		q = ai
		bu = aj
		bv = ak
		goto al
	}
	by = i
	bz = q
	goto ao
V:
	B = ap
	goto p
Y:
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = r
	bE = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if bE != 0 {
		aq = bE
		ar = r
		as = j
		r = aq
		bC = ar
		bD = as
		goto W
	}
	bG = j
	bH = r
	goto Z
aa:
	da = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	db = m.T0[da].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, 1, w+12, 0)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(bJ)+16)) = 0
	bK = bJ
	goto ab
ac:
	H = *(*int32)(unsafe.Add(a, uint32(x)+20))
	dg = *(*int32)(unsafe.Add(a, uint32(H)+144))
	*(*int32)(unsafe.Add(a, uint32(H)+144)) = x
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(H)+128))
	*(*int32)(unsafe.Add(a, uint32(H)+128)) = dh - 1
	goto q
k:
	dC = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(y)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(dD)+112))
	bN = 16
	bO = -16711936
	J = 8
	az = int32(uint32((ay^base.I32_rotr(ay, bN))&bO)>>(uint(J)%32)) ^ base.I32_rotr(ay, J) + 1
	bP = int32(uint32((az^base.I32_rotr(az, bN))&bO)>>(uint(J)%32)) ^ base.I32_rotr(az, J)
	*(*int32)(unsafe.Add(a, uint32(dC)+24)) = bP
	dE = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(dE)+92)) = bP
	dF = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(dF)+96)) = -862638592
	bQ = y
	goto A
j:
	bM = *(*int32)(unsafe.Add(a, uint32(D)+44))
	if bM != 0 {
		aA = bM
		z = f
		goto B
	}
	dw = *(*int32)(unsafe.Add(a, uint32(D)+156))
	dx = *(*int32)(unsafe.Add(a, uint32(D)+168))
	if uint32(dx) < uint32(dw) {
		goto aq
	}
	dA = Fn20015(m, f)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	I = dA
	goto l
aq:
	dy = Fn20014(m, f)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	I = dy
	goto l
C:
	N = *(*int32)(unsafe.Add(a, uint32(z)+20))
	dI = *(*int32)(unsafe.Add(a, uint32(N)+144))
	*(*int32)(unsafe.Add(a, uint32(N)+144)) = z
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(N)+128))
	*(*int32)(unsafe.Add(a, uint32(N)+128)) = dJ - 1
	A = aA
	goto d
D:
	aB = k
	bU = bT
	bV = k
ar:
	bW = aB + 1
	bX = bV + base.I32_extend8_s(bU)
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(aB+(l1+1)))))
	if bY != 0 {
		aB = bW
		bU = bY
		bV = bX
		goto ar
	}
	s = bW
	O = bX
	goto E
F:
	if a7 == 0 {
		goto as
	}
	cK = 1
	cL = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+156)))
	ey = base.I64_div_s(a7-cK, cL)
	a8 = (ey + cK) * cL
at:
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = a8
	a9 = a8
	goto G
as:
	a8 = 0
	goto at
H:
	aH = aG
au:
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+40))
	*(*int32)(unsafe.Add(a, uint32(aH)+16)) = aI
	if aI != 0 {
		aH = aI
		goto au
	}
	base.MemoryFill(m, c, int32(0), int32(128))
	P = aG
av:
	cc = *(*int32)(unsafe.Add(a, uint32(P)+16))
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = cd
	aJ = P
	aK = cd
aw:
	aL = c + aK<<2
	ce = *(*int32)(unsafe.Add(a, uint32(aL)))
	if ce == 0 {
		goto ax
	}
	aM = ce
	aN = c + 128
	aO = aJ
	t = aM
	cf = aN
	cg = aO
ay:
	ed = *(*int32)(unsafe.Add(a, uint32(t)+24))
	aQ = cf
	aR = cg
	aP = aQ
	l = aR
az:
	ee = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if uint32(ed) < uint32(ee) {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aP)+16)) = l
	ci = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if ci != 0 {
		aQ = l
		aR = ci
		aP = aQ
		l = aR
		goto az
	}
	cj = t
	ck = l
aB:
	*(*int32)(unsafe.Add(a, uint32(ck)+16)) = cj
	cl = *(*int32)(unsafe.Add(a, uint32(c)+144))
	*(*int32)(unsafe.Add(a, uint32(aL))) = 0
	cm = aK + 1
	if cm != 31 {
		aJ = cl
		aK = cm
		goto aw
	}
	ef = *(*int32)(unsafe.Add(a, uint32(c)+124))
	aS = ef
	aT = c + 128
	aU = cl
	u = aS
	cn = aT
	co = aU
aC:
	eg = *(*int32)(unsafe.Add(a, uint32(u)+24))
	aW = cn
	aX = co
	aV = aW
	n = aX
aD:
	eh = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if uint32(eg) < uint32(eh) {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aV)+16)) = n
	cq = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if cq != 0 {
		aW = n
		aX = cq
		aV = aW
		n = aX
		goto aD
	}
	cr = u
	cs = n
aF:
	*(*int32)(unsafe.Add(a, uint32(cs)+16)) = cr
	ei = *(*int32)(unsafe.Add(a, uint32(c)+144))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = ei
aG:
	if cc != 0 {
		P = cc
		goto av
	}
	ej = *(*int32)(unsafe.Add(a, uint32(c)))
	cu = ej
	goto I
ax:
	*(*int32)(unsafe.Add(a, uint32(aL))) = aJ
	goto aG
aA:
	*(*int32)(unsafe.Add(a, uint32(aP)+16)) = t
	ch = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if ch != 0 {
		aM = ch
		aN = t
		aO = l
		t = aM
		cf = aN
		cg = aO
		goto ay
	}
	cj = l
	ck = t
	goto aB
aE:
	*(*int32)(unsafe.Add(a, uint32(aV)+16)) = u
	cp = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if cp != 0 {
		aS = cp
		aT = u
		aU = n
		u = aS
		cn = aT
		co = aU
		goto aC
	}
	cr = n
	cs = u
	goto aF
K:
	R = aZ
	goto m
N:
	*(*int32)(unsafe.Add(a, uint32(a3)+16)) = v
	cx = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if cx != 0 {
		a0 = cx
		a1 = v
		a2 = o
		v = a0
		cv = a1
		cw = a2
		goto L
	}
	cz = o
	cA = v
	goto O
P:
	er = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	cD = Fn20029(m, l0, a6-base.B2i32(a6 == er))
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	if cD != 0 {
		g = cD
		goto c
	}
	goto n
	goto n
}
func Fn20131(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, g, h, i, j, k, l, n, o, p, q, r, s, t, u, v int32
	var w, x, y, z, A, B, C, D, E, F, G, H, I, J, K, L int32
	var N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac int32
	var ad, ae, af, ag, ah, ai, aj, e, d, ak, al, am, an, ao, ap, aq int32
	var ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, f, a0, c, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba int32
	var bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq int32
	var br, bs, bt, bu, bv, bw, bx, by int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = t, v, K, N, ac, ae, av, ax, aN, aP, bc, be, bt, bv
	switch l1 + 18 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	case 3, 4, 5, 11:
		goto r
	case 6:
		goto s
	case 7:
		goto t
	default:
	case 9:
		goto u
	case 10:
		goto v
	}
b:
	return
o:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if c != 0 {
		goto w
	}
x:
	if l0 == 0 {
		goto f
	}
d:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(bi) <= uint32(l2) {
		goto g
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(bj) <= uint32(l2) {
		goto y
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(l2) < uint32(bl) {
		goto g
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bm
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = l2
	return
p:
	if l2 == 0 {
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if aY != 0 {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	f = aZ - 1
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = f
	if f != 0 {
		goto b
	}
	Fn19920(m, l0, l2)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	return
s:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if aW != 0 {
		goto b
	}
	Fn20021(m, l2)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	return
t:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if aT == 0 {
		goto z
	}
	Fn20290(m, l0, l2)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	return
v:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if aB&16 == 0 {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(aC) <= uint32(l2) {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(aD) <= uint32(l2) {
		goto A
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(l2) < uint32(aF) {
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aG
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = l2
	return
u:
	if l2 == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if ai != 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l2)))
	e = aj - 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	if e != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+356))
	if uint32(ak) <= uint32(l2) {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+348))
	if uint32(al) <= uint32(l2) {
		goto B
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)+352))
	if uint32(l2) < uint32(an) {
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)+336))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ao
	*(*int32)(unsafe.Add(a, uint32(d)+336)) = l2
	return
r:
	if l2 == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(R) <= uint32(l2) {
		goto j
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(S) <= uint32(l2) {
		goto C
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(l2) < uint32(U) {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(l2))) = V
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = l2
	return
q:
	b = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if g&16 == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(h) <= uint32(b) {
		goto k
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(i) <= uint32(b) {
		goto D
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(b) < uint32(k) {
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = b
c:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(z) <= uint32(l2) {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(A) <= uint32(l2) {
		goto E
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(l2) < uint32(C) {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(l2))) = D
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = l2
e:
	return
k:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if n != 0 {
		goto F
	}
	p = *(*int32)(unsafe.Add(a, _consts[146]))
	if p != 0 {
		goto G
	}
H:
	x = *(*int32)(unsafe.Add(a, _consts[150]))
	m.T0[x].(func(*base.Module, int32))(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto c
D:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = b
	goto c
F:
	Fn19923(m, l0, b)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto c
	}
a:
	return
G:
	q = *(*int32)(unsafe.Add(a, _consts[147]))
	r = m.T0[q].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 25704416
	u = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, _consts[148])) = u - r
	v = 25704452
	w = *(*int32)(unsafe.Add(a, _consts[149]))
	*(*int32)(unsafe.Add(a, _consts[149])) = w - 1
	goto H
l:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if E != 0 {
		goto I
	}
	G = *(*int32)(unsafe.Add(a, _consts[146]))
	if G != 0 {
		goto J
	}
K:
	P = *(*int32)(unsafe.Add(a, _consts[150]))
	m.T0[P].(func(*base.Module, int32))(m, l2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto e
E:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(l2))) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = l2
	goto e
I:
	Fn19923(m, l0, l2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto e
J:
	H = *(*int32)(unsafe.Add(a, _consts[147]))
	I = m.T0[H].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = 25704416
	L = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, _consts[148])) = L - I
	N = 25704452
	O = *(*int32)(unsafe.Add(a, _consts[149]))
	*(*int32)(unsafe.Add(a, _consts[149])) = O - 1
	goto K
j:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if W != 0 {
		goto L
	}
	Y = *(*int32)(unsafe.Add(a, _consts[146]))
	if Y != 0 {
		goto M
	}
N:
	ag = *(*int32)(unsafe.Add(a, _consts[150]))
	m.T0[ag].(func(*base.Module, int32))(m, l2)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	return
C:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(l2))) = T
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = l2
	return
L:
	Fn19923(m, l0, l2)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	return
M:
	Z = *(*int32)(unsafe.Add(a, _consts[147]))
	aa = m.T0[Z].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = 25704416
	ad = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, _consts[148])) = ad - aa
	ae = 25704452
	af = *(*int32)(unsafe.Add(a, _consts[149]))
	*(*int32)(unsafe.Add(a, _consts[149])) = af - 1
	goto N
i:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+528))
	if ap != 0 {
		goto O
	}
	ar = *(*int32)(unsafe.Add(a, _consts[146]))
	if ar != 0 {
		goto P
	}
Q:
	az = *(*int32)(unsafe.Add(a, _consts[150]))
	m.T0[az].(func(*base.Module, int32))(m, l2)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	return
B:
	am = *(*int32)(unsafe.Add(a, uint32(d)+344))
	*(*int32)(unsafe.Add(a, uint32(l2))) = am
	*(*int32)(unsafe.Add(a, uint32(d)+344)) = l2
	return
O:
	Fn19923(m, d, l2)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	return
P:
	as = *(*int32)(unsafe.Add(a, _consts[147]))
	at = m.T0[as].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = 25704416
	aw = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, _consts[148])) = aw - at
	ax = 25704452
	ay = *(*int32)(unsafe.Add(a, _consts[149]))
	*(*int32)(unsafe.Add(a, _consts[149])) = ay - 1
	goto Q
h:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if aH != 0 {
		goto R
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[146]))
	if aJ != 0 {
		goto S
	}
T:
	aR = *(*int32)(unsafe.Add(a, _consts[150]))
	m.T0[aR].(func(*base.Module, int32))(m, l2)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	return
A:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aE
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = l2
	return
R:
	Fn19923(m, l0, l2)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	return
S:
	aK = *(*int32)(unsafe.Add(a, _consts[147]))
	aL = m.T0[aK].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = 25704416
	aO = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, _consts[148])) = aO - aL
	aP = 25704452
	aQ = *(*int32)(unsafe.Add(a, _consts[149]))
	*(*int32)(unsafe.Add(a, _consts[149])) = aQ - 1
	goto T
z:
	Fn20047(m, l2)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	return
f:
	bp = *(*int32)(unsafe.Add(a, _consts[146]))
	if bp != 0 {
		goto U
	}
V:
	bx = *(*int32)(unsafe.Add(a, _consts[150]))
	m.T0[bx].(func(*base.Module, int32))(m, l2)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto b
w:
	if l0 == 0 {
		goto m
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(a1) <= uint32(c) {
		goto n
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(a2) <= uint32(c) {
		goto W
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(c) < uint32(a4) {
		goto n
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = c
	goto d
m:
	a8 = *(*int32)(unsafe.Add(a, _consts[146]))
	if a8 != 0 {
		goto X
	}
Y:
	bg = *(*int32)(unsafe.Add(a, _consts[150]))
	m.T0[bg].(func(*base.Module, int32))(m, c)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto x
n:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if a6 == 0 {
		goto m
	}
	Fn19923(m, l0, c)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto d
W:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = a3
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = c
	goto d
X:
	a9 = *(*int32)(unsafe.Add(a, _consts[147]))
	ba = m.T0[a9].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = 25704416
	bd = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, _consts[148])) = bd - ba
	be = 25704452
	bf = *(*int32)(unsafe.Add(a, _consts[149]))
	*(*int32)(unsafe.Add(a, _consts[149])) = bf - 1
	goto Y
g:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if bn == 0 {
		goto f
	}
	Fn19923(m, l0, l2)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	return
y:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bk
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = l2
	return
U:
	bq = *(*int32)(unsafe.Add(a, _consts[147]))
	br = m.T0[bq].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = 25704416
	bu = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, _consts[148])) = bu - br
	bv = 25704452
	bw = *(*int32)(unsafe.Add(a, _consts[149]))
	*(*int32)(unsafe.Add(a, _consts[149])) = bw - 1
	goto V
}
func Fn21280(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) {
	a := m.M
	var s, ak, b, al, G, H, am, an, t, ao, ap, j, aq, ar, as, at int32
	var au, av, aw, h, ax, f, I, ay, J, K, az, L, aA, aB, N, O int32
	var P, aC, aD, aE, Q, aF, aG, R, aH, aI, k, aJ, S, g, c, d int32
	var u, aK, T, aL, v, aM, aN, aO, aP, aQ, l, aR, aS, aT, aU, aV int32
	var w, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, x, a7, a8, U int32
	var n, a9, i, V, W, e, X, o, p, Y, y, z, Z, q, A, B int32
	var C, ba, bb, aa, D, ab, ac, r, ad, E, ae, bc, bd, af, be, bf int32
	var bg, bh, bi, bj, ag, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu int32
	var bv, bw, ah, bx, by, bz, bA, bB, bC, bD, bE, F int64
	var ai, aj float32
	_, _, _, _ = a1, a3, bp, br
	s = 0
	ak = m.G0
	b = ak - 112
	m.G0 = b
	al = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if al != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if G == 0 {
		goto l
	}
	t = G
m:
	ao = Fn20092(m, t, 0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(t)+100))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if aq&144 != 0 {
		goto n
	}
	as = 4
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(as)
	*(*int64)(unsafe.Add(a, uint32(j))) = l3
h:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	au = Fn19972(m, at)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != 100 {
		g = s
		c = s
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = Fn20088(m, aw, 0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f != 0 {
		goto o
	}
	aF = Fn20050(m, 23768744)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	R = aF
p:
	aH = Fn19928(m)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH == 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 7
	S = 0
	g = S
	c = S
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d == 0 {
		goto s
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	bw = *(*int64)(unsafe.Add(a, uint32(d)+136))
	if 0 < bw {
		goto t
	}
u:
	T = Fn19982(m, d)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = v
	aM = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+151)) = uint8(aM)
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = ah
	aN = 65282
	*(*uint16)(unsafe.Add(a, uint32(d)+148)) = uint16(aN)
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = v
	if T == v {
		goto v
	}
w:
	aP = Fn19983(m, u, T)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	l = aP
i:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if aR != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l
	if c != 0 {
		goto e
	}
	if l != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = l3
	Fn21279(m, l0, 8802147, b)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
b:
	m.G0 = b + 112
	return
l:
	bv = *(*int64)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bv
	H = Fn21278(m, l0, 9139192, b+96)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = H
	an = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if an != 0 {
		goto b
	}
	t = H
	goto m
a:
	return
n:
	Fn19987(m, j, l3)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto h
o:
	I = *(*int32)(unsafe.Add(a, uint32(f)+120))
	if I != 0 {
		goto x
	}
y:
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	K = 25
	*(*int32)(unsafe.Add(a, uint32(J)+64)) = K
	Fn19992(m, J, K)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	L = 23768744
z:
	aA = Fn20050(m, L)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	O = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if O == 0 {
		goto A
	}
B:
	aD = Fn19983(m, N, O)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Q = aD
C:
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = Q
	R = aA
	goto p
x:
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(f)+144)))
	if ay != 0 {
		L = I
		goto z
	}
	goto y
A:
	P = 0
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(N)+87)))
	if aC == P {
		Q = P
		goto C
	}
	goto B
D:
	if h == 0 {
		g = h
		c = k
		goto d
	}
	base.MemoryCopy(m, k, R, h)
	g = h
	c = k
	goto d
q:
	k = Fn19930(m, base.I64_extend_i32_s(h))
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if k != 0 {
		goto D
	}
	goto r
s:
	l = 0
	goto i
t:
	Fn19981(m, u, d)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto u
v:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(u)+87)))
	if aO == 0 {
		l = 0
		goto i
	}
	goto w
e:
	if c == 0 {
		goto b
	}
	if g <= 3 {
		goto E
	}
	if l2 != 0 {
		x = l1
		goto j
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	w = aU | aV<<8
	if uint32(w) < 41 {
		x = w
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	Fn21279(m, l0, 9243796, b+32)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, _consts[146]))
	if aX != 0 {
		goto F
	}
G:
	a5 = *(*int32)(unsafe.Add(a, _consts[150]))
	m.T0[a5].(func(*base.Module, int32))(m, c)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto b
c:
	bl = *(*int32)(unsafe.Add(a, _consts[146]))
	if bl != 0 {
		goto H
	}
I:
	bt = *(*int32)(unsafe.Add(a, _consts[150]))
	m.T0[bt].(func(*base.Module, int32))(m, c)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto b
E:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l3
	Fn21279(m, l0, 9232513, b+16)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto c
j:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	U = 8
	n = a7 | a8<<(uint(U)%32)
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n*(a9<<3+U)|4 <= g {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l3
	Fn21279(m, l0, 9232547, b+48)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto c
F:
	aY = *(*int32)(unsafe.Add(a, _consts[147]))
	aZ = m.T0[aY].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = 25704416
	a2 = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, _consts[148])) = a2 - aZ
	a3 = 25704452
	a4 = *(*int32)(unsafe.Add(a, _consts[149]))
	*(*int32)(unsafe.Add(a, _consts[149])) = a4 - 1
	goto G
J:
	if n == 0 {
		goto c
	}
	i = s
K:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	W = 8
	e = c + (V<<3+W)*i
	bx = int64(*(*uint8)(unsafe.Add(a, uint32(e+5))))
	by = int64(*(*uint8)(unsafe.Add(a, uint32(e+4))))
	bz = int64(*(*uint8)(unsafe.Add(a, uint32(e+6))))
	bA = int64(*(*uint8)(unsafe.Add(a, uint32(e+7))))
	bB = int64(*(*uint8)(unsafe.Add(a, uint32(e+W))))
	bC = int64(*(*uint8)(unsafe.Add(a, uint32(e+9))))
	bD = int64(*(*uint8)(unsafe.Add(a, uint32(e+10))))
	bE = int64(*(*uint8)(unsafe.Add(a, uint32(e+11))))
	if 0 < V {
		goto L
	}
M:
	F = bx<<48 | by<<56 | bz<<40 | bA<<32 | bB<<24 | bC<<16 | bD<<8 + bE
	if x != 0 {
		goto N
	}
	Fn21282(m, l0, 1, F, l3)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bj + 1
O:
	ag = i + 1
	if ag != n {
		i = ag
		goto K
	}
	goto c
L:
	X = 0
	o = X
	p = X
P:
	Y = o + e
	y = 16
	z = *(*int32)(unsafe.Add(a, uint32(Y+y)))
	Z = -16711936
	q = 8
	A = int32(uint32((z^base.I32_rotr(z, y))&Z)>>(uint(q)%32)) ^ base.I32_rotr(z, q)
	ai = base.F32_reinterpret_i32(A)
	B = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	C = int32(uint32((B^base.I32_rotr(B, y))&Z)>>(uint(q)%32)) ^ base.I32_rotr(B, q)
	aj = base.F32_reinterpret_i32(C)
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ba != 0 {
		goto Q
	}
	if base.F32_lt(ai, aj) == 0 {
		goto k
	}
R:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	Fn21279(m, l0, 8452906, b+80)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
k:
	if l2 == 0 {
		goto f
	}
	aa = l2 + o
	D = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = 16
	ac = -16711936
	r = 8
	ad = int32(uint32((D^base.I32_rotr(D, ab))&ac)>>(uint(r)%32)) ^ base.I32_rotr(D, r)
	E = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	ae = int32(uint32((E^base.I32_rotr(E, ab))&ac)>>(uint(r)%32)) ^ base.I32_rotr(E, r)
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bc != 0 {
		goto S
	}
	if base.F32_lt(aj, base.F32_reinterpret_i32(ad)) != 0 {
		goto g
	}
	if base.F32_gt(ai, base.F32_reinterpret_i32(ae)) == 0 {
		goto f
	}
g:
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	Fn21279(m, l0, 8462764, b - -64)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
f:
	af = p + 1
	be = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if af < be {
		o = o + 8
		p = af
		goto P
	}
	goto M
Q:
	if A < C {
		goto R
	}
	goto k
S:
	if C < ad {
		goto g
	}
	if ae < A {
		goto g
	}
	goto f
N:
	Fn21282(m, l0, 0, F, l3)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	Fn21280(m, l0, x-1, e+12, F)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bh + 1
	goto O
H:
	bm = *(*int32)(unsafe.Add(a, _consts[147]))
	bn = m.T0[bm].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = 25704416
	bq = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, _consts[148])) = bq - bn
	br = 25704452
	bs = *(*int32)(unsafe.Add(a, _consts[149]))
	*(*int32)(unsafe.Add(a, _consts[149])) = bs - 1
	goto I
}
func Fn22698(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, bi, b, B, k, c, ax, bj, bk, R, bl, bm, bn, bo, bp, bq int32
	var S, ay, az, br, T, bs, C, bt, q, bu, g, U, V, W, X, aA int32
	var D, h, Y, d, bv, bw, aB, Z, E, F, aa, aC, ab, aD, aE, aF int32
	var aG, bx, by, bz, ac, i, f, j, aH, bA, bB, bC, bD, bE, bF, aI int32
	var ad, aJ, aK, aL, bG, bH, bI, bJ, aM, ae, aN, aO, aP, aQ, aR, af int32
	var aS, aT, ag, l, ah, r, n, bK, ai, bL, bM, bN, bO, bP, aU, s int32
	var aV, G, aj, aW, bQ, t, u, H, aX, ak, al, I, aY, aZ, a0, a1 int32
	var a2, J, v, K, am, an, ao, w, a3, L, bR, ap, bS, bT, bU, bV int32
	var bW, a4, x, a5, N, aq, a6, bX, y, z, a7, a8, a9, ar, as, at int32
	var bY, bZ, ba, bb, b0, e, O, bc, au, bd, b1, be, b2, bf, av, o int32
	var bg, b3, P, Q, b4, aw, b5, b6, bh, p int32
	var b7, b8 int64
	A = 0
	bi = m.G0
	b = bi - 288
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(l0)+412))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+404))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	if ax == A {
		goto k
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if bj != 0 {
		C = ax
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	R = *(*int32)(unsafe.Add(a, uint32(l0)+440))
	bl = *(*int32)(unsafe.Add(a, uint32(R)+24))
	bm = base.I32_div_s(bk, int32(8))
	*(*int32)(unsafe.Add(a, uint32(R)+24)) = bl + bm
	bn = *(*int32)(unsafe.Add(a, uint32(R)+8))
	bo = m.T0[bn].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo == 0 {
		p = A
		goto c
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if 0 < bq {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	T = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = T
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	if bs != 0 {
		C = T
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	C = T
d:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if bt == 0 {
		goto n
	}
	ba = C
o:
	bb = 1
	if ba == 0 {
		p = bb
		goto c
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = b0 - 1
	p = bb
c:
	m.G0 = b + 288
	return p
k:
	C = 0
	goto d
a:
	return 0
l:
	S = c + 32
	ay = 0
p:
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	az = ay + 1
	br = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if az < br {
		S = S + 4
		ay = az
		goto p
	}
	goto m
b:
	O = 0
	if e <= O {
		p = O
		goto c
	}
	bc = e & 3
	if bc != 0 {
		goto q
	}
	av = e
r:
	if uint32(e) < 4 {
		p = O
		goto c
	}
	o = av<<2 + b - 16
	bg = av + 4
s:
	b3 = *(*int32)(unsafe.Add(a, uint32(o+12)))
	P = 1
	Q = 0
	*(*uint16)(unsafe.Add(a, uint32(g+b3<<(uint(P)%32)))) = uint16(Q)
	b4 = *(*int32)(unsafe.Add(a, uint32(o+8)))
	*(*uint16)(unsafe.Add(a, uint32(g+b4<<(uint(P)%32)))) = uint16(Q)
	aw = 4
	b5 = *(*int32)(unsafe.Add(a, uint32(o+aw)))
	*(*uint16)(unsafe.Add(a, uint32(g+b5<<(uint(P)%32)))) = uint16(Q)
	b6 = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*uint16)(unsafe.Add(a, uint32(g+b6<<(uint(P)%32)))) = uint16(Q)
	bh = bg - aw
	if aw < bh {
		o = o - 16
		bg = bh
		goto s
	}
	p = O
	goto c
n:
	q = int32(1) << (uint(B) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = l0
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	b7 = *(*int64)(unsafe.Add(a, uint32(bu)))
	*(*int64)(unsafe.Add(a, uint32(b)+268)) = b7
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(c)+24))
	V = *(*int32)(unsafe.Add(a, uint32(c)+20))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	X = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if X != 0 {
		goto h
	}
	if k < W {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+68))
	D = U
	h = W
	Y = V
	d = A
t:
	if D <= 7 {
		goto u
	}
	E = D
	F = Y
v:
	aa = 8
	aC = *(*int32)(unsafe.Add(a, uint32(aA+148+int32(uint32(F)>>(uint(E-aa)%32))&255<<2)))
	ab = aC >> (uint(aa) % 32)
	if aa < ab {
		aD = E
		aE = F
		aF = ab
		goto i
	}
	ac = aC & 255
	i = F
	f = E - ab
w:
	j = int32(uint32(ac) >> 4)
	switch ac & 15 {
	case 0:
		goto x
	case 1:
		goto y
	default:
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aH)+20)) = 118
	bA = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	m.T0[bA].(func(*base.Module, int32, int32))(m, l0, -1)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
y:
	if f <= 0 {
		goto z
	}
	aI = f
	ad = i
A:
	aJ = 1
	aK = aI - aJ
	if int32(uint32(ad)>>(uint(aK)%32))&aJ != 0 {
		goto B
	}
	aL = int32(-1) << (uint(B) % 32)
C:
	aQ = aK
	aR = ad
	af = aL
D:
	if k < h {
		goto E
	}
	aS = k
F:
	aT = aS + 1
	ag = h<<2 + 23883680
	l = aQ
	ah = h
	r = aR
	n = j
G:
	bK = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = g + bK<<1
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(ai))))
	if bL != 0 {
		goto H
	}
	if n <= 0 {
		goto I
	}
	t = l
	u = r
	H = n - 1
e:
	aX = ah + 1
	if aT != aX {
		ag = ag + 4
		l = t
		ah = aX
		r = u
		n = H
		goto G
	}
	ak = t
	al = u
	I = aT
J:
	if af != 0 {
		goto K
	}
	a1 = d
L:
	if I < k {
		D = ak
		h = I + 1
		Y = al
		d = a1
		goto t
	}
	ar = ak
	as = al
	at = 0
j:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = at
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ar
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = as
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+268))
	*(*int64)(unsafe.Add(a, uint32(bY))) = b8
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	ba = bZ
	goto o
f:
	if v <= k {
		goto M
	}
	a8 = J
	a9 = K
N:
	ar = a8
	as = a9
	at = an - 1
	goto j
h:
	a2 = 0
	if X == a2 {
		ar = U
		as = V
		at = a2
		goto j
	}
	J = U
	v = W
	K = V
	am = A
	an = X
	goto f
i:
	aG = Fn22621(m, b+268, aE, aD, aA, aF)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if aG < 0 {
		e = d
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+276))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+280))
	ac = aG
	i = by
	f = bz
	goto w
u:
	bv = Fn22620(m, b+268, Y, D, 0)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv == 0 {
		e = d
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+276))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if Z < 8 {
		aD = Z
		aE = aB
		aF = 1
		goto i
	}
	E = Z
	F = aB
	goto v
x:
	if j == 15 {
		aQ = f
		aR = i
		af = 0
		goto D
	}
	if j == 0 {
		J = f
		v = h
		K = i
		am = d
		an = 1
		goto f
	}
	if f < j {
		goto O
	}
	aM = f
	ae = i
P:
	aN = 1
	aO = aN << (uint(j) % 32)
	aP = aM - j
	J = aP
	v = h
	K = ae
	am = d
	an = int32(int64((aO-aN)&int32(uint32(ae)>>(uint(aP)%32))) + int64(aO))
	goto f
z:
	bC = Fn22620(m, b+268, i, f, 1)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if bC == 0 {
		e = d
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+276))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+280))
	aI = bF
	ad = bE
	goto A
B:
	aL = q
	goto C
O:
	bG = Fn22620(m, b+268, i, f, j)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG == 0 {
		e = d
		goto b
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+276))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+280))
	aM = bJ
	ae = bI
	goto P
E:
	aS = h
	goto F
H:
	if l <= 0 {
		goto Q
	}
	aU = l
	s = r
R:
	aV = 1
	G = aU - aV
	if int32(uint32(s)>>(uint(G)%32))&aV == 0 {
		t = G
		u = s
		H = n
		goto e
	}
	aj = int32(*(*int16)(unsafe.Add(a, uint32(ai))))
	if q&aj != 0 {
		t = G
		u = s
		H = n
		goto e
	}
	if aj < 0 {
		goto S
	}
	aW = q
T:
	bQ = aj + aW
	*(*uint16)(unsafe.Add(a, uint32(ai))) = uint16(bQ)
	t = G
	u = s
	H = n
	goto e
Q:
	bM = Fn22620(m, b+268, r, l, 1)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if bM == 0 {
		e = d
		goto b
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+276))
	bP = *(*int32)(unsafe.Add(a, uint32(b)+280))
	aU = bP
	s = bO
	goto R
S:
	aW = int32(65535) << (uint(B) % 32)
	goto T
I:
	ak = l
	al = r
	I = ah
	goto J
K:
	aY = 2
	aZ = *(*int32)(unsafe.Add(a, uint32(I<<(uint(aY)%32))+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b+d<<(uint(aY)%32)))) = aZ
	a0 = 1
	*(*uint16)(unsafe.Add(a, uint32(g+aZ<<(uint(a0)%32)))) = uint16(af)
	a1 = d + a0
	goto L
M:
	ao = v<<2 + 23883680
	w = J
	a3 = k - v + 1
	L = K
U:
	bR = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = g + bR<<1
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(ap))))
	if bS == 0 {
		y = w
		z = L
		goto g
	}
	if w <= 0 {
		goto V
	}
	a4 = w
	x = L
W:
	a5 = 1
	N = a4 - a5
	if int32(uint32(x)>>(uint(N)%32))&a5 == 0 {
		y = N
		z = x
		goto g
	}
	aq = int32(*(*int16)(unsafe.Add(a, uint32(ap))))
	if q&aq != 0 {
		y = N
		z = x
		goto g
	}
	if aq < 0 {
		goto X
	}
	a6 = q
Y:
	bX = aq + a6
	*(*uint16)(unsafe.Add(a, uint32(ap))) = uint16(bX)
	y = N
	z = x
g:
	a7 = a3 - 1
	if a7 != 0 {
		ao = ao + 4
		w = y
		a3 = a7
		L = z
		goto U
	}
	a8 = y
	a9 = z
	goto N
V:
	bT = Fn22620(m, b+268, L, w, 1)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bT == 0 {
		e = am
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b)+276))
	bW = *(*int32)(unsafe.Add(a, uint32(b)+280))
	a4 = bW
	x = bV
	goto W
X:
	a6 = int32(65535) << (uint(B) % 32)
	goto Y
q:
	au = e<<2 + b - 4
	bd = bc
Z:
	b1 = *(*int32)(unsafe.Add(a, uint32(au)))
	be = 1
	b2 = 0
	*(*uint16)(unsafe.Add(a, uint32(g+b1<<(uint(be)%32)))) = uint16(b2)
	bf = bd - be
	if bf != 0 {
		au = au - 4
		bd = bf
		goto Z
	}
	av = e & -4
	goto r
}
func Fn22756(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var a0, r, a1, a2, h, s, b, j, I, a3, A, a4, B, C, a5, t int32
	var a6, D, J, K, a7, a8, L, u, N, a9, ba, v, O, P, bb, bc int32
	var k, bd, be, p, Q, R, bf, bg, l, S, T, U, bh, bi, V, w int32
	var W, g, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	var al, am, an, ao, ap, aq, ar, as, at, c, i, E, bj, d, au, F int32
	var x, n, av, q, aw, o, ax, ay, az, G, H, aA, aB, bk, y, z int32
	var aC, aD, e, f, bl, bm, aE, aF, aG, aH, aI, bn, bo, aJ, aK, aL int32
	var aM, bp, bq, aN, aO, aP, br, bs, aQ, aR, aS, aT, bt, bu, aU, aV int32
	var aW, bv, bw, aX, aY, bx, by, aZ int32
	a0 = m.G0
	r = a0 - 448
	m.G0 = r
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	h = l2
	s = 0
	for {
		b = s + r
		j = s + a2
		I = 192
		a3 = *(*int32)(unsafe.Add(a, uint32(j+I)))
		A = 96
		a4 = int32(*(*int16)(unsafe.Add(a, uint32(h+A))))
		B = a3 * a4
		C = -64
		a5 = *(*int32)(unsafe.Add(a, uint32(j-C)))
		t = 32
		a6 = int32(*(*int16)(unsafe.Add(a, uint32(h+t))))
		D = a5 * a6
		J = (B + D) * 9058
		K = J + D*2237
		a7 = int32(*(*int16)(unsafe.Add(a, uint32(h))))
		a8 = *(*int32)(unsafe.Add(a, uint32(j)))
		L = 13
		u = a7*a8<<(uint(L)%32) | 1024
		N = 128
		a9 = *(*int32)(unsafe.Add(a, uint32(j+N)))
		ba = int32(*(*int16)(unsafe.Add(a, uint32(h-C))))
		v = a9 * ba
		O = u + v*10438
		P = K + O
		bb = *(*int32)(unsafe.Add(a, uint32(j+A)))
		bc = int32(*(*int16)(unsafe.Add(a, uint32(h+48))))
		k = bb * bc
		bd = *(*int32)(unsafe.Add(a, uint32(j+t)))
		be = int32(*(*int16)(unsafe.Add(a, uint32(h+16))))
		p = bd * be
		Q = (k + p) * 10935
		R = 160
		bf = *(*int32)(unsafe.Add(a, uint32(j+R)))
		bg = int32(*(*int16)(unsafe.Add(a, uint32(h+80))))
		l = bf * bg
		S = l + p
		T = S * 9810
		U = 224
		bh = *(*int32)(unsafe.Add(a, uint32(j+U)))
		bi = int32(*(*int16)(unsafe.Add(a, uint32(h+112))))
		V = bh * bi
		w = V << (uint(L) % 32)
		W = Q + p*-9232 + T + w
		g = 11
		*(*int32)(unsafe.Add(a, uint32(b+416))) = (P - W) >> (uint(g) % 32)
		*(*int32)(unsafe.Add(a, uint32(b))) = (P + W) >> (uint(g) % 32)
		X = J + B*-14084
		Y = v*2578 + u
		Z = X + Y
		aa = (k+l)*-1297 - w
		ab = Q + k*-3474 + aa
		*(*int32)(unsafe.Add(a, uint32(b+384))) = (Z - ab) >> (uint(g) % 32)
		*(*int32)(unsafe.Add(a, uint32(b+t))) = (Z + ab) >> (uint(g) % 32)
		ac = T + l*-19447 + aa
		ad = B*-11295 + D*5027
		ae = v*-7223 + u
		af = ad + ae
		*(*int32)(unsafe.Add(a, uint32(b-C))) = (ac + af) >> (uint(g) % 32)
		*(*int32)(unsafe.Add(a, uint32(b+352))) = (af - ac) >> (uint(g) % 32)
		ag = p - k
		ah = 2
		ai = (ag - l + V) << (uint(ah) % 32)
		aj = (v*-11586 + u) >> (uint(g) % 32)
		*(*int32)(unsafe.Add(a, uint32(b+A))) = ai + aj
		*(*int32)(unsafe.Add(a, uint32(b+320))) = aj - ai
		ak = (l - k) * 11512
		al = S * 6164
		am = ak + l*-13850 + al + w
		an = ae - ad
		*(*int32)(unsafe.Add(a, uint32(b+N))) = (am + an) >> (uint(g) % 32)
		*(*int32)(unsafe.Add(a, uint32(b+288))) = (an - am) >> (uint(g) % 32)
		ao = ag*3826 - w
		ap = ao + (ak + k*5529)
		aq = Y - X
		*(*int32)(unsafe.Add(a, uint32(b+R))) = (ap + aq) >> (uint(g) % 32)
		*(*int32)(unsafe.Add(a, uint32(b+256))) = (aq - ap) >> (uint(g) % 32)
		ar = al + p*-8693 + ao
		as = O - K
		*(*int32)(unsafe.Add(a, uint32(b+I))) = (ar + as) >> (uint(g) % 32)
		*(*int32)(unsafe.Add(a, uint32(b+U))) = (as - ar) >> (uint(g) % 32)
		at = s + 4
		if at != t {
			h = h + ah
			s = at
			continue
		}
		break
		break
	}
	c = a1 + 128
	i = r
	E = 0
	for {
		bj = *(*int32)(unsafe.Add(a, uint32(l3+E)))
		d = bj + l4
		au = *(*int32)(unsafe.Add(a, uint32(i+28)))
		F = 13
		x = au << (uint(F) % 32)
		n = *(*int32)(unsafe.Add(a, uint32(i+12)))
		av = 4
		q = *(*int32)(unsafe.Add(a, uint32(i+av)))
		aw = (n + q) * 10935
		o = *(*int32)(unsafe.Add(a, uint32(i+20)))
		ax = o + q
		ay = ax * 9810
		az = x + (aw + q*-9232 + ay)
		G = *(*int32)(unsafe.Add(a, uint32(i+24)))
		H = *(*int32)(unsafe.Add(a, uint32(i+8)))
		aA = (G + H) * 9058
		aB = aA + H*2237
		bk = *(*int32)(unsafe.Add(a, uint32(i)))
		y = bk<<(uint(F)%32) + 131072
		z = *(*int32)(unsafe.Add(a, uint32(i+16)))
		aC = y + z*10438
		aD = aB + aC
		e = 18
		f = 1023
		bl = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(az+aD)>>(uint(e)%32))&f))))
		*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bl)
		bm = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(aD-az)>>(uint(e)%32))&f))))
		*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(bm)
		aE = (n+o)*-1297 - x
		aF = aw + n*-3474 + aE
		aG = aA + G*-14084
		aH = y + z*2578
		aI = aG + aH
		bn = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(aF+aI)>>(uint(e)%32))&f))))
		*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(bn)
		bo = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(aI-aF)>>(uint(e)%32))&f))))
		*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(bo)
		aJ = ay + o*-19447 + aE
		aK = G*-11295 + H*5027
		aL = z*-7223 + y
		aM = aK + aL
		bp = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(aJ+aM)>>(uint(e)%32))&f))))
		*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(bp)
		bq = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(aM-aJ)>>(uint(e)%32))&f))))
		*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(bq)
		aN = q - n
		aO = (au + (aN - o)) << (uint(F) % 32)
		aP = z*-11586 + y
		br = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(aO+aP)>>(uint(e)%32))&f))))
		*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(br)
		bs = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(aP-aO)>>(uint(e)%32))&f))))
		*(*uint8)(unsafe.Add(a, uint32(d)+10)) = uint8(bs)
		aQ = ax * 6164
		aR = (o - n) * 11512
		aS = aQ + (x + o*-13850 + aR)
		aT = aL - aK
		bt = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(aS+aT)>>(uint(e)%32))&f))))
		*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(bt)
		bu = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(aT-aS)>>(uint(e)%32))&f))))
		*(*uint8)(unsafe.Add(a, uint32(d)+9)) = uint8(bu)
		aU = aN*3826 - x
		aV = aR + n*5529 + aU
		aW = aH - aG
		bv = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(aV+aW)>>(uint(e)%32))&f))))
		*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(bv)
		bw = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(aW-aV)>>(uint(e)%32))&f))))
		*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(bw)
		aX = aQ + q*-8693 + aU
		aY = aC - aB
		bx = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(aX+aY)>>(uint(e)%32))&f))))
		*(*uint8)(unsafe.Add(a, uint32(d)+6)) = uint8(bx)
		by = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(aY-aX)>>(uint(e)%32))&f))))
		*(*uint8)(unsafe.Add(a, uint32(d)+7)) = uint8(by)
		aZ = E + av
		if aZ != 56 {
			i = i + 32
			E = aZ
			continue
		}
		break
		break
	}
	m.G0 = r + 448
	return
}
func Fn22759(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aX, q, aY, g, aZ, a0, a1, I, f, a2, b, r, J, h, d, K int32
	var L, s, a3, a4, a5, a6, a7, a8, a9, j, p, N, ba, x, bb, O int32
	var bc, bd, P, Q, R, S, be, y, bf, T, bg, U, V, W, u, X int32
	var Y, bh, z, Z, bi, bj, A, aa, ab, bk, bl, B, ac, bm, bn, C int32
	var ad, ae, af, ag, k, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int32
	var as, at, au, D, E, bo, c, e, v, av, t, bp, bq, br, bs, bt int32
	var bu, l, o, i, aw, ax, ay, az, aA, aB, aC, w, aD, F, aE, G int32
	var aF, H, aG, aH, aI, aJ, n, bv, bw, aK, aL, aM, aN, aO, aP, bx int32
	var by, aQ, aR, bz, bA, aS, aT, bB, bC, aU, aV, aW int32
	aX = m.G0
	q = aX - 256
	m.G0 = q
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	g = aY + 4096
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+124))
	if a0 == 8 {
		goto c
	}
	f = 1
d:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	b = l2
	r = 0
	J = 9
e:
	h = r + a2
	d = r + q
	K = int32(*(*int16)(unsafe.Add(a, uint32(b+16))))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(b+32))))
	if (K|L)&65535 != 0 {
		p = L
		goto a
	}
	s = 0
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(b+48))))
	if a3 != 0 {
		p = s
		goto a
	}
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(b - -64))))
	if a4 != 0 {
		p = s
		goto a
	}
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(b+80))))
	if a5 != 0 {
		p = s
		goto a
	}
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(b+96))))
	if a6 != 0 {
		p = s
		goto a
	}
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(b+112))))
	if a7 != 0 {
		p = s
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	a9 = int32(*(*int16)(unsafe.Add(a, uint32(b))))
	j = a8 * (f << 1 * a9)
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	*(*int32)(unsafe.Add(a, uint32(d+192))) = j
	*(*int32)(unsafe.Add(a, uint32(d+160))) = j
	*(*int32)(unsafe.Add(a, uint32(d+128))) = j
	*(*int32)(unsafe.Add(a, uint32(d+96))) = j
	*(*int32)(unsafe.Add(a, uint32(d - -64))) = j
	*(*int32)(unsafe.Add(a, uint32(d+32))) = j
	ar = j
	as = 224
f:
	*(*int32)(unsafe.Add(a, uint32(q+(as+r)))) = ar
	at = 1
	au = J - at
	if uint32(at) < uint32(au) {
		b = b + 2
		r = r + 4
		J = au
		goto e
	}
	D = l3
	E = 0
g:
	bo = *(*int32)(unsafe.Add(a, uint32(D)))
	c = bo + l4<<1
	e = E + q
	v = *(*int32)(unsafe.Add(a, uint32(e+4)))
	av = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if v|av != 0 {
		o = av
		goto b
	}
	t = 0
	bp = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if bp != 0 {
		o = t
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if bq != 0 {
		o = t
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(e+20)))
	if br != 0 {
		o = t
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(e+24)))
	if bs != 0 {
		o = t
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(e+28)))
	if bt != 0 {
		o = t
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(e)))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(g+int32(uint32(bu+8)>>3)&32766))))
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(l)
	*(*uint16)(unsafe.Add(a, uint32(c)+10)) = uint16(l)
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(l)
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(l)
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(l)
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(l)
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(l)
	aU = l
	aV = 14
h:
	*(*uint16)(unsafe.Add(a, uint32(c+aV))) = uint16(aU)
	aW = E + 32
	if aW != 256 {
		D = D + 4
		E = aW
		goto g
	}
	m.G0 = q + 256
	return
c:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if a1 == 12 {
		goto i
	}
	I = 1
j:
	f = I
	goto d
i:
	I = 16
	goto j
a:
	N = 128
	ba = *(*int32)(unsafe.Add(a, uint32(h+N)))
	x = -64
	bb = int32(*(*int16)(unsafe.Add(a, uint32(b-x))))
	O = ba * (f * bb)
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	bd = int32(*(*int16)(unsafe.Add(a, uint32(b))))
	P = bc * (f * bd)
	Q = 13
	R = (O + P) << (uint(Q) % 32)
	S = 192
	be = *(*int32)(unsafe.Add(a, uint32(h+S)))
	y = 96
	bf = int32(*(*int16)(unsafe.Add(a, uint32(b+y))))
	T = be * (f * bf)
	bg = *(*int32)(unsafe.Add(a, uint32(h-x)))
	U = bg * (f * base.I32_extend16_s(p))
	V = (T + U) * 4433
	W = V + U*6270
	u = 2048
	X = R + W + u
	Y = 32
	bh = *(*int32)(unsafe.Add(a, uint32(h+Y)))
	z = bh * (f * K)
	Z = 224
	bi = *(*int32)(unsafe.Add(a, uint32(h+Z)))
	bj = int32(*(*int16)(unsafe.Add(a, uint32(b+112))))
	A = bi * (f * bj)
	aa = (z + A) * -7373
	ab = 160
	bk = *(*int32)(unsafe.Add(a, uint32(h+ab)))
	bl = int32(*(*int16)(unsafe.Add(a, uint32(b+80))))
	B = bk * (f * bl)
	ac = z + B
	bm = *(*int32)(unsafe.Add(a, uint32(h+y)))
	bn = int32(*(*int16)(unsafe.Add(a, uint32(b+48))))
	C = bm * (f * bn)
	ad = C + A
	ae = (ac + ad) * 9633
	af = ae + ac*-3196
	ag = aa + z*12299 + af
	k = 12
	*(*int32)(unsafe.Add(a, uint32(d))) = (X + ag) >> (uint(k) % 32)
	*(*int32)(unsafe.Add(a, uint32(d+Z))) = (X - ag) >> (uint(k) % 32)
	ah = (P - O) << (uint(Q) % 32)
	ai = V + T*-15137
	aj = ah + ai + u
	ak = (C + B) * -20995
	al = ae + ad*-16069
	am = ak + C*25172 + al
	*(*int32)(unsafe.Add(a, uint32(d+S))) = (aj - am) >> (uint(k) % 32)
	*(*int32)(unsafe.Add(a, uint32(d+Y))) = (aj + am) >> (uint(k) % 32)
	an = ah - ai + u
	ao = ak + B*16819 + af
	*(*int32)(unsafe.Add(a, uint32(d+ab))) = (an - ao) >> (uint(k) % 32)
	*(*int32)(unsafe.Add(a, uint32(d-x))) = (ao + an) >> (uint(k) % 32)
	ap = R - W + u
	aq = aa + A*2446 + al
	*(*int32)(unsafe.Add(a, uint32(d+y))) = (ap + aq) >> (uint(k) % 32)
	ar = (ap - aq) >> (uint(k) % 32)
	as = N
	goto f
b:
	i = 16
	aw = *(*int32)(unsafe.Add(a, uint32(e+i)))
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	ay = 13
	az = (aw + ax) << (uint(ay) % 32)
	aA = *(*int32)(unsafe.Add(a, uint32(e+24)))
	aB = (aA + o) * 4433
	aC = aB + o*6270
	w = 65536
	aD = az + aC + w
	F = *(*int32)(unsafe.Add(a, uint32(e+28)))
	aE = (F + v) * -7373
	G = *(*int32)(unsafe.Add(a, uint32(e+12)))
	aF = G + F
	H = *(*int32)(unsafe.Add(a, uint32(e+20)))
	aG = H + v
	aH = (aF + aG) * 9633
	aI = aH + aG*-3196
	aJ = aE + v*12299 + aI
	n = 32766
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(g+int32(uint32(aD+aJ)>>(uint(i)%32))&n))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bv)
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(g+int32(uint32(aD-aJ)>>(uint(i)%32))&n))))
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(bw)
	aK = (ax - aw) << (uint(ay) % 32)
	aL = aB + aA*-15137
	aM = aK + aL + w
	aN = (H + G) * -20995
	aO = aH + aF*-16069
	aP = aN + G*25172 + aO
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(g+int32(uint32(aM+aP)>>(uint(i)%32))&n))))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(bx)
	by = int32(*(*uint16)(unsafe.Add(a, uint32(g+int32(uint32(aM-aP)>>(uint(i)%32))&n))))
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(by)
	aQ = aK - aL + w
	aR = aN + H*16819 + aI
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(g+int32(uint32(aQ+aR)>>(uint(i)%32))&n))))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(bz)
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(g+int32(uint32(aQ-aR)>>(uint(i)%32))&n))))
	*(*uint16)(unsafe.Add(a, uint32(c)+10)) = uint16(bA)
	aS = az - aC + w
	aT = aE + F*2446 + aO
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(g+int32(uint32(aS+aT)>>(uint(i)%32))&n))))
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(bB)
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(g+int32(uint32(aS-aT)>>(uint(i)%32))&n))))
	aU = bC
	aV = 8
	goto h
}
func Fn22766(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aL, u, aM, aN, aO, aP, K, j, c, aQ, h, v, d, k, L, aR int32
	var D, aS, w, E, aT, x, aU, y, N, O, aV, aW, l, P, aX, aY int32
	var Q, F, R, S, aZ, a0, n, a1, a2, z, T, U, V, a3, a4, o int32
	var W, X, a5, a6, p, G, Y, Z, e, aa, ab, ac, ad, ae, af, ag int32
	var ah, ai, aj, ak, al, am, i, H, a7, f, q, an, A, ao, ap, r int32
	var aq, s, I, ar, as, a8, at, B, C, au, b, t, av, J, aw, ax int32
	var g, a9, ba, ay, az, aA, aB, aC, bb, bc, aD, aE, aF, bd, be, aG int32
	var aH, bf, bg, aI, aJ, bh, bi, bj, aK int32
	aL = m.G0
	u = aL - 352
	m.G0 = u
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+124))
	if aO == 8 {
		aP = *(*int32)(unsafe.Add(a, uint32(l0)+212))
		if aP == 12 {
			K = 16
		} else {
			K = 1
		}
		j = K
	} else {
		j = 1
	}
	c = aM + 4096
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	h = l2
	v = 0
	for {
		d = v + u
		k = v + aQ
		L = 192
		aR = *(*int32)(unsafe.Add(a, uint32(k+L)))
		D = 96
		aS = int32(*(*int16)(unsafe.Add(a, uint32(h+D))))
		w = aR * (j * aS)
		E = -64
		aT = *(*int32)(unsafe.Add(a, uint32(k-E)))
		x = 32
		aU = int32(*(*int16)(unsafe.Add(a, uint32(h+x))))
		y = aT * (j * aU)
		N = w + y
		O = 128
		aV = *(*int32)(unsafe.Add(a, uint32(k+O)))
		aW = int32(*(*int16)(unsafe.Add(a, uint32(h-E))))
		l = aV * (j * aW)
		P = N - l
		aX = *(*int32)(unsafe.Add(a, uint32(k)))
		aY = int32(*(*int16)(unsafe.Add(a, uint32(h))))
		Q = aX*(j<<13*aY) | 2048
		F = P*11116 + Q
		R = (l - w) * 20862
		S = F + R + w*17333
		aZ = *(*int32)(unsafe.Add(a, uint32(k+D)))
		a0 = int32(*(*int16)(unsafe.Add(a, uint32(h+48))))
		n = aZ * (j * a0)
		a1 = *(*int32)(unsafe.Add(a, uint32(k+x)))
		a2 = int32(*(*int16)(unsafe.Add(a, uint32(h+16))))
		z = a1 * (j * a2)
		T = n + z
		U = T * 7274
		V = 160
		a3 = *(*int32)(unsafe.Add(a, uint32(k+V)))
		a4 = int32(*(*int16)(unsafe.Add(a, uint32(h+80))))
		o = a3 * (j * a4)
		W = (o + z) * 5492
		X = 224
		a5 = *(*int32)(unsafe.Add(a, uint32(k+X)))
		a6 = int32(*(*int16)(unsafe.Add(a, uint32(h+112))))
		p = a5 * (j * a6)
		G = (p + (o + T)) * 3264
		Y = G + (p+z)*3000
		Z = U + z*-7562 + W + Y
		e = 12
		*(*int32)(unsafe.Add(a, uint32(d+320))) = (S - Z) >> (uint(e) % 32)
		*(*int32)(unsafe.Add(a, uint32(d))) = (S + Z) >> (uint(e) % 32)
		aa = F + (l-y)*3529
		ab = aa + l*-14924 + R
		ac = G + (n+o)*-9527
		ad = (p + n) * -14731
		ae = ac + (U + n*16984 + ad)
		*(*int32)(unsafe.Add(a, uint32(d+288))) = (ab - ae) >> (uint(e) % 32)
		*(*int32)(unsafe.Add(a, uint32(d+x))) = (ab + ae) >> (uint(e) % 32)
		af = W + o*-9766 + ac
		ag = F + N*-9467
		ah = ag + w*-6461
		*(*int32)(unsafe.Add(a, uint32(d-E))) = (af + ah) >> (uint(e) % 32)
		*(*int32)(unsafe.Add(a, uint32(d+256))) = (ah - af) >> (uint(e) % 32)
		ai = ad + p*17223 + Y
		aj = aa + y*-12399
		*(*int32)(unsafe.Add(a, uint32(d+D))) = (ai + aj) >> (uint(e) % 32)
		*(*int32)(unsafe.Add(a, uint32(d+X))) = (aj - ai) >> (uint(e) % 32)
		ak = o*8203 + n*-12019 + p*-13802 + G
		al = l*15929 + y*-11395 + ag
		*(*int32)(unsafe.Add(a, uint32(d+O))) = (ak + al) >> (uint(e) % 32)
		*(*int32)(unsafe.Add(a, uint32(d+L))) = (al - ak) >> (uint(e) % 32)
		*(*int32)(unsafe.Add(a, uint32(d+V))) = (P*-11585 + Q) >> (uint(e) % 32)
		am = v + 4
		if am != x {
			h = h + 2
			v = am
			continue
		}
		break
		break
	}
	i = u
	H = 0
	for {
		a7 = *(*int32)(unsafe.Add(a, uint32(l3+H)))
		f = a7 + l4<<1
		q = *(*int32)(unsafe.Add(a, uint32(i+12)))
		an = 4
		A = *(*int32)(unsafe.Add(a, uint32(i+an)))
		ao = q + A
		ap = ao * 7274
		r = *(*int32)(unsafe.Add(a, uint32(i+20)))
		aq = (r + A) * 5492
		s = *(*int32)(unsafe.Add(a, uint32(i+28)))
		I = (r + ao + s) * 3264
		ar = I + (s+A)*3000
		as = ap + A*-7562 + aq + ar
		a8 = *(*int32)(unsafe.Add(a, uint32(i)))
		at = a8<<13 + 65536
		B = *(*int32)(unsafe.Add(a, uint32(i+24)))
		C = *(*int32)(unsafe.Add(a, uint32(i+8)))
		au = B + C
		b = 16
		t = *(*int32)(unsafe.Add(a, uint32(i+b)))
		av = au - t
		J = at + av*11116
		aw = (t - B) * 20862
		ax = J + aw + B*17333
		g = 32766
		a9 = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(as+ax)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(a9)
		ba = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(ax-as)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+20)) = uint16(ba)
		ay = I + (q+r)*-9527
		az = (q + s) * -14731
		aA = ay + (ap + q*16984 + az)
		aB = J + (t-C)*3529
		aC = aB + t*-14924 + aw
		bb = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aA+aC)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(bb)
		bc = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aC-aA)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+18)) = uint16(bc)
		aD = aq + r*-9766 + ay
		aE = J + au*-9467
		aF = aE + B*-6461
		bd = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aD+aF)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(bd)
		be = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aF-aD)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(be)
		aG = az + s*17223 + ar
		aH = aB + C*-12399
		bf = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aG+aH)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(bf)
		bg = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aH-aG)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+14)) = uint16(bg)
		aI = r*8203 + q*-12019 + s*-13802 + I
		aJ = t*15929 + C*-11395 + aE
		bh = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aI+aJ)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+8)) = uint16(bh)
		bi = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aJ-aI)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+12)) = uint16(bi)
		bj = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(av*2147472063+at)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+10)) = uint16(bj)
		aK = H + an
		if aK != 44 {
			i = i + 32
			H = aK
			continue
		}
		break
		break
	}
	m.G0 = u + 352
	return
}
func Fn22875(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var t, bs, d, bt, ap, b, c, bu, j, bv, aq, bw, bx, ar, by, u int32
	var bz, as, o, at, bA, bB, au, av, bC, bD, bE, bF, R, aw, ax, bG int32
	var E, S, ay, bH, bI, bJ, bK, az, bL, bM, v, bN, bO, F, bP, aA int32
	var bQ, T, bR, bS, bT, bU, bV, bW, k, bX, h, U, G, aB, aC, bY int32
	var bZ, b0, aD, aE, aF, aG, V, aH, W, X, aI, w, aJ, Y, b1, b2 int32
	var b3, b4, aK, b5, H, b6, b7, x, e, b8, b9, i, ca, cb, aL, p int32
	var aM, cc, cd, aN, aO, ce, cf, q, aP, cg, I, aQ, Z, ch, ci, aR int32
	var cj, aS, ck, cl, cm, cn, co, cp, y, cq, cr, J, cs, ct, aa, cu int32
	var cv, cw, cx, cy, cz, f, ab, cA, cB, g, ac, aT, l, aU, aV, aW int32
	var ad, aX, K, aY, r, L, ae, af, aZ, cC, a0, N, ag, z, a1, a2 int32
	var A, ah, O, a3, B, a4, a5, a6, a7, a8, C, a9, cD, ba, s, bb int32
	var cE, cF, cG, ai, bc, bd, cH, P, be, cI, aj, Q, bf, bg, cJ, cK int32
	var cL, bh, bi, bj, bk, ak, bl, al, am, bm, D, bn, an, cM, bo, cN int32
	var n, cO, ao, cP, cQ, cR, cS, bp, bq, br int32
	t = 0
	bs = m.G0
	d = bs - 16
	m.G0 = d
	bt = *(*int32)(unsafe.Add(a, uint32(l4)))
	if t < bt {
		goto j
	}
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ap
	b = d + 8
	c = d + 12
	bu = m.G0
	j = bu - 16
	m.G0 = j
	bv = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+12)) = uint8(bv)
	aq = *(*int32)(unsafe.Add(a, _consts[152]))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aq
	Fn26557(m, aq)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ar = Fn26456(m, bx, l1)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if ar != 0 {
		goto y
	}
z:
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < bM {
		k = t
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bN = *(*int32)(unsafe.Add(a, uint32(l1)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+16))
	F = m.T0[bO].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if F == 0 {
		goto A
	}
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = aA
	bQ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if bQ == aA {
		goto B
	}
C:
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn26445(m, bT, F, v, c)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < bV {
		k = t
		goto b
	}
	bW = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = bW + 1
	k = t
b:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	if bX == 1 {
		goto D
	}
E:
	m.G0 = j + 16
	if k != 0 {
		goto F
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < b2 {
		goto c
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+20))
	aK = m.T0[b4].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, c)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aK
	if aK != 0 {
		goto G
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if H != 0 {
		*(*int32)(unsafe.Add(a, uint32(b))) = H
		b6 = *(*int32)(unsafe.Add(a, uint32(H)+8))
		*(*int32)(unsafe.Add(a, uint32(H)+8)) = b6 + 1
	}
G:
	b7 = m.G0
	x = b7 - 16
	m.G0 = x
	e = *(*int32)(unsafe.Add(a, _consts[152]))
	Fn26557(m, e)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = Fn26456(m, b9, l1)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if i != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 0
	cp = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	cq = *(*int32)(unsafe.Add(a, uint32(l1)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+16))
	J = m.T0[cr].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if J == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = cp
	ct = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if ct == 0 {
		goto I
	}
J:
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn26445(m, cw, J, y, x+12)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if 0 < cy {
		goto d
	}
	cz = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = cz + 1
d:
	Fn26587(m, l0)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
e:
	aj = 0
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	bf = Q & 128
	bg = Q & 15
	if bg == aj {
		al = aj
		am = aj
		goto f
	}
	cJ = 25711912
	cK = *(*int32)(unsafe.Add(a, _consts[153]))
	if cK != cJ {
		goto K
	}
L:
	cL = *(*int32)(unsafe.Add(a, _consts[154]))
	bh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if cL != bh&1073741823 {
		goto k
	}
	if Q&3 != 1 {
		goto l
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if bi == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bi - 1
M:
	m.G0 = x + 16
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	if an == 0 {
		goto c
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if an != cM {
		goto c
	}
	bo = an
N:
	Fn26018(m, bo)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
c:
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 0 < cO {
		goto m
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l3)))
	if n == ao {
		goto m
	}
	if ao != 0 {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(l3))) = n
	if n == 0 {
		goto n
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = cQ + 1
Q:
	Fn26018(m, n)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
n:
	cS = *(*int32)(unsafe.Add(a, uint32(l4)))
	bp = 0
	bq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bq <= bp {
		goto R
	}
	br = bp
S:
	if br != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = bq
j:
	m.G0 = d + 16
	return
a:
	return
y:
	u = ar
T:
	bz = *(*int32)(unsafe.Add(a, uint32(u)+8))
	as = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	o = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if o != 0 {
		goto U
	}
	if as != 0 {
		goto o
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if bD == 0 {
		goto p
	}
o:
	bE = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = bF
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	if R == 0 {
		goto q
	}
	aw = *(*int32)(unsafe.Add(a, uint32(R)+8))
	ax = 1
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = aw - ax
	if aw != ax {
		goto q
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bG - 1
q:
	E = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	if E == 0 {
		goto V
	}
	S = 1
	ay = *(*int32)(unsafe.Add(a, uint32(E)+8))
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = ay + S
	if ay != 0 {
		k = S
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bH + 1
	k = S
	goto b
p:
	bI = *(*int32)(unsafe.Add(a, _consts[155]))
	Fn26556(m, bI, j+8)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	az = Fn26456(m, bK, l1)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if az != 0 {
		u = az
		goto T
	}
	goto z
U:
	at = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = at + 1
	if at == 0 {
		goto W
	}
X:
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	au = *(*int32)(unsafe.Add(a, uint32(o)+8))
	av = 1
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = au - av
	if au == av {
		goto Y
	}
Z:
	if base.B2i32(as == 0)&base.B2i32(o == bB) == 0 {
		goto o
	}
	goto p
W:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bA + 1
	goto X
Y:
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bC - 1
	goto Z
V:
	k = 1
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(c))) = 7
	k = t
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = l0
	T = 1
	*(*uint8)(unsafe.Add(a, uint32(F)+8)) = uint8(T)
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bR + T
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bS + T
	goto C
D:
	h = *(*int32)(unsafe.Add(a, uint32(j)+8))
	U = 0
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	aB = G & 128
	aC = G & 15
	if aC == U {
		W = U
		X = U
		goto g
	}
	bY = 25711912
	bZ = *(*int32)(unsafe.Add(a, _consts[153]))
	if bZ != bY {
		goto aa
	}
ab:
	b0 = *(*int32)(unsafe.Add(a, _consts[154]))
	aD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if b0 != aD&1073741823 {
		goto r
	}
	if G&3 != 1 {
		goto s
	}
	aE = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if aE == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aE - 1
ac:
	goto E
r:
	goto ac
g:
	aI = h + 4
ad:
	w = *(*int32)(unsafe.Add(a, uint32(aI)))
	if w == w {
		goto ae
	}
	aJ = w
af:
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ
	if w != w {
		goto ad
	}
	if aC == 0 {
		goto t
	}
	if aB == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(X)+80)) = 0
t:
	goto r
aa:
	Fn27835(m)
	a = m.M
	goto ab
s:
	if aB != 0 {
		goto ag
	}
ah:
	aF = aD << 1 & (G << 29) >> 31 & 2147483647
	aG = *(*int32)(unsafe.Add(a, uint32(h)+12))
	V = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(aG))) = V
	aH = 25711912
	if V == 25711984 {
		W = aF
		X = aH
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(V-4))) = aG
	W = aF
	X = aH
	goto g
ag:
	*(*int32)(unsafe.Add(a, _consts[156])) = h + 16
	goto ah
ae:
	aJ = W
	goto af
F:
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	if Y == 0 {
		goto c
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if Y == b1 {
		bo = Y
		goto N
	}
	goto c
h:
	cF = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = cG
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	if ai == 0 {
		goto u
	}
	bc = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	bd = 1
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = bc - bd
	if bc != bd {
		goto u
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cH - 1
u:
	P = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	if P == 0 {
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(P)+8))
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = be + 1
	if be != 0 {
		goto e
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cI + 1
	goto e
i:
	f = *(*int32)(unsafe.Add(a, _consts[155]))
	ab = 0
	cA = *(*int32)(unsafe.Add(a, uint32(f)))
	if cA == ab {
		goto ai
	}
	cD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if cD == 0 {
		goto v
	}
	ba = f + 8
aj:
	s = *(*int32)(unsafe.Add(a, uint32(ba)))
	if s == s {
		goto ak
	}
	bb = s
al:
	*(*int32)(unsafe.Add(a, uint32(ba))) = bb
	if s != s {
		goto aj
	}
v:
	goto d
am:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 0
	goto i
H:
	cb = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	p = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if p != 0 {
		goto an
	}
	if aL != 0 {
		goto h
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if cf != 0 {
		goto h
	}
ao:
	q = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = cg
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	aQ = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if aQ == 0 {
		goto ap
	}
aq:
	aR = 1
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = aQ + aR
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = I
	cj = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aS = cj - aR
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = aS
	if aS != 0 {
		goto i
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ck - 1
	cl = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if cl != 0 {
		goto am
	}
	cm = *(*int32)(unsafe.Add(a, uint32(q)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	m.T0[cn].(func(*base.Module, int32))(m, q)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto i
an:
	aM = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aM + 1
	if aM == 0 {
		goto ar
	}
as:
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aN = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aO = 1
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aN - aO
	if aN == aO {
		goto at
	}
au:
	if base.B2i32(aL == 0)&base.B2i32(p == cd) != 0 {
		goto ao
	}
	goto h
ar:
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cc + 1
	goto as
at:
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ce - 1
	goto au
ap:
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = l0
	Z = 1
	*(*uint8)(unsafe.Add(a, uint32(aP)+8)) = uint8(Z)
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ch + Z
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ci + Z
	goto aq
I:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = l0
	aa = 1
	*(*uint8)(unsafe.Add(a, uint32(J)+8)) = uint8(aa)
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cu + aa
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cv + aa
	goto J
ai:
	cB = m.G0
	g = cB - 16
	m.G0 = g
	ac = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if ac != 0 {
		goto av
	}
	aT = 1
aw:
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aT
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	l = f + 32
	if ac != 0 {
		goto ax
	}
ay:
	K = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aY = 0
	if K == aY {
		A = K
		ah = base.B2i32(K != aY)
		O = ab
		goto w
	}
	r = K
	L = ab
	ae = -1
az:
	af = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if af != 0 {
		goto aA
	}
	aZ = 1
aB:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aZ
	if af != 0 {
		goto aC
	}
	if L != 0 {
		goto aD
	}
	a0 = r
aE:
	N = a0
	ag = ae - 1
aF:
	z = *(*int32)(unsafe.Add(a, uint32(r)))
	a1 = 0
	a2 = base.B2i32(z != a1)
	if ag == a1 {
		A = z
		ah = a2
		O = N
		goto w
	}
	if z != 0 {
		r = z
		L = N
		ae = ag
		goto az
	}
	A = z
	ah = a2
	O = N
w:
	if ah != 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 0
aH:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = A
aI:
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	if B != B {
		goto aJ
	}
	a4 = 0
aK:
	*(*int32)(unsafe.Add(a, uint32(l))) = a4
	if B != B {
		goto aI
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if a5 != 0 {
		goto aL
	}
aM:
	if O == 0 {
		goto aN
	}
	a8 = O + 12
aO:
	C = *(*int32)(unsafe.Add(a, uint32(a8)))
	if C != C {
		goto aP
	}
	a9 = 0
aQ:
	*(*int32)(unsafe.Add(a, uint32(a8))) = a9
	if C != C {
		goto aO
	}
aN:
	m.G0 = g + 16
	goto v
av:
	aT = ac
	goto aw
ax:
	aU = *(*int32)(unsafe.Add(a, uint32(l)))
	if aU == 1 {
		goto aR
	}
	aV = aU
aS:
	*(*int32)(unsafe.Add(a, uint32(l))) = aV
aT:
	aW = 2
	Fn27839(m, l, aW)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	if ad != 0 {
		goto aU
	}
	aX = aW
aV:
	*(*int32)(unsafe.Add(a, uint32(l))) = aX
	if ad != 0 {
		goto aT
	}
	goto ay
aR:
	aV = 2
	goto aS
aU:
	aX = ad
	goto aV
aA:
	aZ = af
	goto aB
aC:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = g + 12
	cC = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = cC + 1
	N = L
	ag = ae
	goto aF
aD:
	a0 = L
	goto aE
aG:
	a3 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if a3 != 0 {
		goto aW
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 0
	goto aH
aW:
	*(*int32)(unsafe.Add(a, uint32(a3))) = 0
	goto aX
aJ:
	a4 = B
	goto aK
aL:
	a6 = a5
aY:
	Fn27839(m, g+12, a6)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if a7 != 0 {
		a6 = a7
		goto aY
	}
	goto aM
aP:
	a9 = C
	goto aQ
ak:
	bb = s + 1
	goto al
k:
	goto M
f:
	bm = e + 4
aZ:
	D = *(*int32)(unsafe.Add(a, uint32(bm)))
	if D == D {
		goto a0
	}
	bn = D
a1:
	*(*int32)(unsafe.Add(a, uint32(bm))) = bn
	if D != D {
		goto aZ
	}
	if bg == 0 {
		goto x
	}
	if bf == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(am)+80)) = 0
x:
	goto k
K:
	Fn27835(m)
	a = m.M
	goto L
l:
	if bf != 0 {
		goto a2
	}
a3:
	bj = bh << 1 & (Q << 29) >> 31 & 2147483647
	bk = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(bk))) = ak
	bl = 25711912
	if ak == 25711984 {
		al = bj
		am = bl
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(ak-4))) = bk
	al = bj
	am = bl
	goto f
a2:
	*(*int32)(unsafe.Add(a, _consts[156])) = e + 16
	goto a3
a0:
	bn = al
	goto a1
m:
	if n == 0 {
		goto n
	}
	goto Q
O:
	Fn26018(m, ao)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	goto P
R:
	br = cS
	goto S
}
func Fn22894(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var bw, l, bx, by, bz, bA, ak, bB, al, g, b, t, am, u, v, w int32
	var x, an, y, ao, z, ap, aq, ar, as, n, at, au, av, aw, bC, ax int32
	var A, bD, ay, o, az, bE, aA, h, c, B, aB, C, D, E, F, aC int32
	var G, aD, H, aE, aF, aG, aH, p, aI, aJ, aK, aL, bF, aM, bG, I int32
	var J, aN, bH, aO, i, d, K, aP, L, N, O, P, aQ, Q, aR, R int32
	var aS, aT, aU, aV, q, aW, aX, aY, aZ, bI, a0, bJ, a1, S, a2, a3 int32
	var bK, a4, j, e, T, a5, U, V, W, X, a6, Y, a7, Z, a8, a9 int32
	var ba, bb, r, bc, bd, be, bf, bL, bg, bM, aa, ab, bh, bN, bi, k int32
	var f, ac, bj, ad, ae, af, ag, bk, ah, bl, ai, bm, bn, bo, bp, s int32
	var bq, br, bs, bt, bO, bu, bP, bv, aj, bQ, bR int32
	bw = m.G0
	l = bw - 16
	m.G0 = l
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if bx&8 != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	if ak == 127 {
		goto c
	}
	A = ak
d:
	*(*uint8)(unsafe.Add(a, uint32(l0)+101)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	ay = bD & -12
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(ay)
	o = l0 + 100
	az = A + 1
	if az&255 == 127 {
		goto e
	}
	I = ay
	J = az
f:
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(l0)+102)) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l3
	aN = J + 1
	if aN&255 == 127 {
		goto g
	}
	a1 = I
	S = aN
h:
	*(*uint8)(unsafe.Add(a, uint32(l0)+105)) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = l4
	a2 = a1 & 244
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(a2)
	a3 = S + 1
	if a3&255 == 127 {
		goto i
	}
	aa = a2
	ab = a3
j:
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(aa)
	*(*uint8)(unsafe.Add(a, uint32(l0)+111)) = uint8(ab)
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = l5
	bh = ab + 1
	if bh&255 == 127 {
		goto k
	}
	bv = aa
	aj = bh
l:
	*(*uint8)(unsafe.Add(a, uint32(l0)+112)) = uint8(aj)
	bQ = bv & 244
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(bQ)
	bR = aj + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(bR)
	m.G0 = l + 16
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 0
	by = *(*int32)(unsafe.Add(a, uint32(l0)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+128))
	m.T0[bz].(func(*base.Module, int32, int32))(m, l0, l+12)
	a = m.M
	bA = m.ExcPending
	if bA == 0 {
		goto b
	}
	return
c:
	bB = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(bB)
	al = 0
m:
	g = int32(*(*int8)(unsafe.Add(a, uint32(l0)+124)))
	b = 0
	t = 127
	am = -1
n:
	u = l0 + b
	v = int32(*(*int8)(unsafe.Add(a, uint32(u+102))))
	w = int32(*(*int8)(unsafe.Add(a, uint32(u+101))))
	x = int32(*(*int8)(unsafe.Add(a, uint32(u+100))))
	an = base.B2i32(g < x) & base.B2i32(x < t)
	if an != 0 {
		goto o
	}
	y = t
p:
	ao = base.B2i32(g < w) & base.B2i32(w < y)
	if ao != 0 {
		goto q
	}
	z = y
r:
	ap = base.B2i32(g < v) & base.B2i32(v < z)
	if ap != 0 {
		goto s
	}
	aq = z
t:
	if an != 0 {
		goto u
	}
	ar = am
v:
	if ao != 0 {
		goto w
	}
	as = ar
x:
	if ap != 0 {
		goto y
	}
	n = as
z:
	at = b + 3
	if at != 24 {
		b = at
		t = aq
		am = n
		goto n
	}
	if n < 0 {
		ax = g
		goto A
	}
	au = 1
	av = g + au
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(av)
	*(*uint8)(unsafe.Add(a, uint32(n+(l0+100)))) = uint8(av)
	aw = al + au
	if aw != 24 {
		al = aw
		goto m
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	ax = bC
A:
	A = ax + 1
	goto d
o:
	y = x
	goto p
q:
	z = w
	goto r
s:
	aq = v
	goto t
u:
	ar = b
	goto v
w:
	as = b + 1
	goto x
y:
	n = b + 2
	goto z
e:
	bE = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(bE)
	aA = 0
B:
	h = int32(*(*int8)(unsafe.Add(a, uint32(l0)+124)))
	c = 0
	B = 127
	aB = -1
C:
	C = l0 + c
	D = int32(*(*int8)(unsafe.Add(a, uint32(C+102))))
	E = int32(*(*int8)(unsafe.Add(a, uint32(C+101))))
	F = int32(*(*int8)(unsafe.Add(a, uint32(C+100))))
	aC = base.B2i32(h < F) & base.B2i32(F < B)
	if aC != 0 {
		goto D
	}
	G = B
E:
	aD = base.B2i32(h < E) & base.B2i32(E < G)
	if aD != 0 {
		goto F
	}
	H = G
G:
	aE = base.B2i32(h < D) & base.B2i32(D < H)
	if aE != 0 {
		goto H
	}
	aF = H
I:
	if aC != 0 {
		goto J
	}
	aG = aB
K:
	if aD != 0 {
		goto L
	}
	aH = aG
M:
	if aE != 0 {
		goto N
	}
	p = aH
O:
	aI = c + 3
	if aI != 24 {
		c = aI
		B = aF
		aB = p
		goto C
	}
	if p < 0 {
		aM = h
		goto P
	}
	aJ = 1
	aK = h + aJ
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(aK)
	*(*uint8)(unsafe.Add(a, uint32(p+o))) = uint8(aK)
	aL = aA + aJ
	if aL != 24 {
		aA = aL
		goto B
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	aM = bF
P:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	I = bG & -12
	J = aM + 1
	goto f
D:
	G = F
	goto E
F:
	H = E
	goto G
H:
	aF = D
	goto I
J:
	aG = c
	goto K
L:
	aH = c + 1
	goto M
N:
	p = c + 2
	goto O
g:
	bH = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(bH)
	aO = 0
Q:
	i = int32(*(*int8)(unsafe.Add(a, uint32(l0)+124)))
	d = 0
	K = 127
	aP = -1
R:
	L = l0 + d
	N = int32(*(*int8)(unsafe.Add(a, uint32(L+102))))
	O = int32(*(*int8)(unsafe.Add(a, uint32(L+101))))
	P = int32(*(*int8)(unsafe.Add(a, uint32(L+100))))
	aQ = base.B2i32(i < P) & base.B2i32(P < K)
	if aQ != 0 {
		goto S
	}
	Q = K
T:
	aR = base.B2i32(i < O) & base.B2i32(O < Q)
	if aR != 0 {
		goto U
	}
	R = Q
V:
	aS = base.B2i32(i < N) & base.B2i32(N < R)
	if aS != 0 {
		goto W
	}
	aT = R
X:
	if aQ != 0 {
		goto Y
	}
	aU = aP
Z:
	if aR != 0 {
		goto aa
	}
	aV = aU
ab:
	if aS != 0 {
		goto ac
	}
	q = aV
ad:
	aW = d + 3
	if aW != 24 {
		d = aW
		K = aT
		aP = q
		goto R
	}
	if q < 0 {
		a0 = i
		goto ae
	}
	aX = 1
	aY = i + aX
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(aY)
	*(*uint8)(unsafe.Add(a, uint32(q+o))) = uint8(aY)
	aZ = aO + aX
	if aZ != 24 {
		aO = aZ
		goto Q
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	a0 = bI
ae:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	a1 = bJ
	S = a0 + 1
	goto h
S:
	Q = P
	goto T
U:
	R = O
	goto V
W:
	aT = N
	goto X
Y:
	aU = d
	goto Z
aa:
	aV = d + 1
	goto ab
ac:
	q = d + 2
	goto ad
i:
	bK = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(bK)
	a4 = 0
af:
	j = int32(*(*int8)(unsafe.Add(a, uint32(l0)+124)))
	e = 0
	T = 127
	a5 = -1
ag:
	U = l0 + e
	V = int32(*(*int8)(unsafe.Add(a, uint32(U+102))))
	W = int32(*(*int8)(unsafe.Add(a, uint32(U+101))))
	X = int32(*(*int8)(unsafe.Add(a, uint32(U+100))))
	a6 = base.B2i32(j < X) & base.B2i32(X < T)
	if a6 != 0 {
		goto ah
	}
	Y = T
ai:
	a7 = base.B2i32(j < W) & base.B2i32(W < Y)
	if a7 != 0 {
		goto aj
	}
	Z = Y
ak:
	a8 = base.B2i32(j < V) & base.B2i32(V < Z)
	if a8 != 0 {
		goto al
	}
	a9 = Z
am:
	if a6 != 0 {
		goto an
	}
	ba = a5
ao:
	if a7 != 0 {
		goto ap
	}
	bb = ba
aq:
	if a8 != 0 {
		goto ar
	}
	r = bb
as:
	bc = e + 3
	if bc != 24 {
		e = bc
		T = a9
		a5 = r
		goto ag
	}
	if r < 0 {
		bg = j
		goto at
	}
	bd = 1
	be = j + bd
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(be)
	*(*uint8)(unsafe.Add(a, uint32(r+o))) = uint8(be)
	bf = a4 + bd
	if bf != 24 {
		a4 = bf
		goto af
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	bg = bL
at:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	aa = bM & -12
	ab = bg + 1
	goto j
ah:
	Y = X
	goto ai
aj:
	Z = W
	goto ak
al:
	a9 = V
	goto am
an:
	ba = e
	goto ao
ap:
	bb = e + 1
	goto aq
ar:
	r = e + 2
	goto as
k:
	bN = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(bN)
	bi = 0
au:
	k = int32(*(*int8)(unsafe.Add(a, uint32(l0)+124)))
	f = 0
	ac = 127
	bj = -1
av:
	ad = l0 + f
	ae = int32(*(*int8)(unsafe.Add(a, uint32(ad+102))))
	af = int32(*(*int8)(unsafe.Add(a, uint32(ad+101))))
	ag = int32(*(*int8)(unsafe.Add(a, uint32(ad+100))))
	bk = base.B2i32(k < ag) & base.B2i32(ag < ac)
	if bk != 0 {
		goto aw
	}
	ah = ac
ax:
	bl = base.B2i32(k < af) & base.B2i32(af < ah)
	if bl != 0 {
		goto ay
	}
	ai = ah
az:
	bm = base.B2i32(k < ae) & base.B2i32(ae < ai)
	if bm != 0 {
		goto aA
	}
	bn = ai
aB:
	if bk != 0 {
		goto aC
	}
	bo = bj
aD:
	if bl != 0 {
		goto aE
	}
	bp = bo
aF:
	if bm != 0 {
		goto aG
	}
	s = bp
aH:
	bq = f + 3
	if bq != 24 {
		f = bq
		ac = bn
		bj = s
		goto av
	}
	if s < 0 {
		bu = k
		goto aI
	}
	br = 1
	bs = k + br
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(bs)
	*(*uint8)(unsafe.Add(a, uint32(s+o))) = uint8(bs)
	bt = bi + br
	if bt != 24 {
		bi = bt
		goto au
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	bu = bO
aI:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	bv = bP
	aj = bu + 1
	goto l
aw:
	ah = ag
	goto ax
ay:
	ai = af
	goto az
aA:
	bn = ae
	goto aB
aC:
	bo = f
	goto aD
aE:
	bp = f + 1
	goto aF
aG:
	s = f + 2
	goto aH
}
func Fn23112(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, B, x, C, d, D, E, F, G, H, s, q, I, r, J, y int32
	var l, K, L, N, O, i, e, f, j, c, P, z, b, Q, g, h int32
	var R, S, T, U, V, W, n, o, t, X, Y, Z, aa, ab, ac, u int32
	var ad, ae, af, ag, v, ah, ai, aj, ak, al, am, an, A, ao, ap, aq int32
	var p, w int64
	_, _, _ = N, T, V
	k = Fn23959(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(k)+112)) = x
	*(*int32)(unsafe.Add(a, uint32(k))) = 23894068
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	if C <= x {
		goto f
	}
g:
	if l1 == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	m.T0[F].(func(*base.Module, int32))(m, l1)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		return k
	}
a:
	return 0
b:
	return k
h:
	Fn23642(m, d+8)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+760)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+756)) = 2
	s = 0
	*(*int32)(unsafe.Add(a, uint32(d)+744)) = s
	q = d + 768
	I = 17
	*(*uint8)(unsafe.Add(a, uint32(q)+10)) = uint8(I)
	*(*uint16)(unsafe.Add(a, uint32(q)+8)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(q))) = 23905156
	r = d + 780
	J = 17
	*(*uint8)(unsafe.Add(a, uint32(r)+10)) = uint8(J)
	y = 0
	*(*uint16)(unsafe.Add(a, uint32(r)+8)) = uint16(y)
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(r))) = 23905156
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+860)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(d)+840)) = -2
	K = 65533
	*(*uint16)(unsafe.Add(a, uint32(d)+828)) = uint16(K)
	*(*int32)(unsafe.Add(a, uint32(d)+824)) = 4
	*(*int32)(unsafe.Add(a, uint32(d)+816)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+792)) = l
	p = 0
	*(*int64)(unsafe.Add(a, uint32(d)+920)) = p
	*(*uint16)(unsafe.Add(a, uint32(d)+916)) = uint16(l)
	*(*int64)(unsafe.Add(a, uint32(d)+908)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+884)) = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+880)) = uint8(l)
	*(*int64)(unsafe.Add(a, uint32(d)+872)) = 38654705671
	*(*int64)(unsafe.Add(a, uint32(d)+864)) = p
	L = 65535
	*(*uint16)(unsafe.Add(a, uint32(d)+852)) = uint16(L)
	*(*int64)(unsafe.Add(a, uint32(d)+888)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+896)) = p
	*(*uint16)(unsafe.Add(a, uint32(d)+904)) = uint16(l)
	*(*int64)(unsafe.Add(a, uint32(d)+928)) = 12884901888
	N = Fn25592(m, d+936)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	w = 0
	*(*int64)(unsafe.Add(a, uint32(d)+992)) = w
	*(*int64)(unsafe.Add(a, uint32(d)+984)) = w
	*(*int64)(unsafe.Add(a, uint32(d)+976)) = w
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+1266)) = uint8(i)
	e = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+1204)) = uint16(e)
	f = 24309316
	*(*int32)(unsafe.Add(a, uint32(d)+1200)) = f
	*(*uint16)(unsafe.Add(a, uint32(d)+1140)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(d)+1136)) = f
	*(*uint16)(unsafe.Add(a, uint32(d)+1076)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(d)+1072)) = f
	*(*uint16)(unsafe.Add(a, uint32(d)+1012)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(d)+1008)) = f
	j = 23912400
	*(*int32)(unsafe.Add(a, uint32(d)+1004)) = j
	c = d + 1268
	*(*uint8)(unsafe.Add(a, uint32(c)+2116)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(c)+2114)) = uint8(i)
	*(*uint16)(unsafe.Add(a, uint32(c)+2052)) = uint16(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+1988)) = uint16(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+1924)) = uint16(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+1860)) = uint16(e)
	*(*uint8)(unsafe.Add(a, uint32(c)+1850)) = uint8(i)
	*(*uint16)(unsafe.Add(a, uint32(c)+1788)) = uint16(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+1724)) = uint16(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+1660)) = uint16(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+1596)) = uint16(e)
	*(*uint8)(unsafe.Add(a, uint32(c)+1586)) = uint8(i)
	*(*uint16)(unsafe.Add(a, uint32(c)+1524)) = uint16(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+1460)) = uint16(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+1396)) = uint16(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+1332)) = uint16(e)
	*(*uint8)(unsafe.Add(a, uint32(c)+1322)) = uint8(i)
	*(*uint16)(unsafe.Add(a, uint32(c)+1260)) = uint16(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+1196)) = uint16(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+1132)) = uint16(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+1068)) = uint16(e)
	*(*uint8)(unsafe.Add(a, uint32(c)+1058)) = uint8(i)
	*(*uint16)(unsafe.Add(a, uint32(c)+996)) = uint16(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+932)) = uint16(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+868)) = uint16(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+804)) = uint16(e)
	*(*uint8)(unsafe.Add(a, uint32(c)+794)) = uint8(i)
	*(*uint16)(unsafe.Add(a, uint32(c)+732)) = uint16(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+668)) = uint16(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+604)) = uint16(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+540)) = uint16(e)
	*(*uint8)(unsafe.Add(a, uint32(c)+530)) = uint8(i)
	*(*uint16)(unsafe.Add(a, uint32(c)+468)) = uint16(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+404)) = uint16(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+340)) = uint16(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+276)) = uint16(e)
	*(*uint8)(unsafe.Add(a, uint32(c)+266)) = uint8(i)
	*(*uint16)(unsafe.Add(a, uint32(c)+204)) = uint16(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+140)) = uint16(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+76)) = uint16(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(c)+2048)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+1984)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+1920)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+1856)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+1852)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+1784)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+1720)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+1656)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+1592)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+1588)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+1520)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+1456)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+1392)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+1328)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+1324)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+1256)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+1192)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+1128)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+1064)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+1060)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+992)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+928)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+864)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+800)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+796)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+728)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+664)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+600)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+536)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+464)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(c))) = 23912544
	*(*int32)(unsafe.Add(a, uint32(d)+3388)) = 0
	Fn23642(m, d+3392)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[157]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(k)+112)) = d
	if l1 == z {
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ag <= 0 {
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	m.T0[al].(func(*base.Module, int32))(m, l1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
c:
	an = *(*int32)(unsafe.Add(a, uint32(l2)))
	if an <= 0 {
		goto b
	}
d:
	A = *(*int32)(unsafe.Add(a, uint32(k)+112))
	if A != 0 {
		goto k
	}
e:
	*(*int32)(unsafe.Add(a, uint32(k)+112)) = 0
	goto b
f:
	d = Fn25472(m, 4144)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if d != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	*(*int32)(unsafe.Add(a, uint32(k)+112)) = 0
	goto g
i:
	b = Fn25472(m, 2436)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if b != 0 {
		goto l
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < ac {
		goto d
	}
m:
	u = *(*int32)(unsafe.Add(a, uint32(d)+744))
	if u != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(d)+744)) = b
	if b != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto d
l:
	g = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+1864)) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(b)+1800)) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(b)+1736)) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(b)+1672)) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(b)+1608)) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(b)+1544)) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(b)+1480)) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(b)+1416)) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(b)+1352)) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(b)+1288)) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(b)+1224)) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(b)+1160)) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(b)+1096)) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(b)+1032)) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(b)+968)) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(b)+904)) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(b)+840)) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(b)+776)) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(b)+712)) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(b)+648)) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(b)+584)) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(b)+520)) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(b)+456)) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(b)+392)) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(b)+328)) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(b)+264)) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(b)+200)) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(b)+136)) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(b)+72)) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(g)
	h = 24309316
	*(*int32)(unsafe.Add(a, uint32(b)+1860)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1796)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1732)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1668)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1540)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1476)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1412)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1348)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1284)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1220)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1156)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1092)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1028)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+964)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+900)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+836)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+772)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(b))) = 23893360
	R = Fn25592(m, b+1928)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = Fn25592(m, b+1964)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = Fn25592(m, b+2000)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2426)) = 0
	n = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+2364)) = uint16(n)
	o = 24309316
	*(*int32)(unsafe.Add(a, uint32(b)+2360)) = o
	*(*uint16)(unsafe.Add(a, uint32(b)+2300)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(b)+2296)) = o
	*(*uint16)(unsafe.Add(a, uint32(b)+2236)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(b)+2232)) = o
	*(*uint16)(unsafe.Add(a, uint32(b)+2172)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = o
	*(*uint16)(unsafe.Add(a, uint32(b)+2108)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(b)+2104)) = o
	*(*uint16)(unsafe.Add(a, uint32(b)+2044)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(b)+2040)) = o
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+2036)) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+2434)) = uint8(t)
	Fn23091(m, b, R, l2, 1, t)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l2)))
	if Y <= 0 {
		goto m
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	m.T0[aa].(func(*base.Module, int32))(m, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto c
n:
	ad = *(*int32)(unsafe.Add(a, uint32(u)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	m.T0[ae].(func(*base.Module, int32))(m, u)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto o
j:
	v = *(*int32)(unsafe.Add(a, uint32(d)+744))
	if v != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(d)+744)) = l1
	goto c
p:
	ah = *(*int32)(unsafe.Add(a, uint32(v)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	m.T0[ai].(func(*base.Module, int32))(m, v)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto q
k:
	ao = Fn23114(m, A)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Fn24939(m, ao)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn24432(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Q, R, S, d, T, c, U, b, V, j, W, X, Y, Z, q, B int32
	var C, r, e, f, D, s, g, E, t, h, i, F, u, v, G, w int32
	var l, H, x, n, I, J, y, aa, ab, K, ac, ad, L, N, ae, z int32
	var af, ag, O, ah, ai, aj, ak int32
	var k, P, A, o, p int64
	Q = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < Q {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if R != 0 {
		goto e
	}
	if l1 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+609)))
	if S != 0 {
		goto g
	}
	d = -195323
h:
	T = *(*int32)(unsafe.Add(a, uint32(l2)))
	if T <= 0 {
		goto i
	}
	L = 0
j:
	N = L
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = N
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+609)))
	if ae != 0 {
		goto c
	}
	z = 192
l:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn27044(m, af, z, 192, l2)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	O = z + 1
	if O != 256 {
		z = O
		goto l
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn27045(m, ah, 44032, 55203, 204, l2)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	Fn26627(m, l0+304, aj)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
c:
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 27
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	return
g:
	d = 192
	goto h
i:
	c = Fn25472(m, 56)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	b = Fn25472(m, 283580)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	j = Fn25472(m, 65536)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	if b == 0 {
		goto d
	}
	if j != 0 {
		goto m
	}
d:
	Fn25474(m, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn25474(m, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn25474(m, j)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		*(*int32)(unsafe.Add(a, uint32(l2))) = 7
		N = 0
		goto k
	}
a:
	return
m:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = k
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(c))) = k
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = 16384
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = j
	B = 1114112
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = d
	C = 192
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = C
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = q
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = C
	r = -512
n:
	e = r + j
	f = 192
	*(*int32)(unsafe.Add(a, uint32(e+540))) = f
	*(*int32)(unsafe.Add(a, uint32(e+536))) = f
	*(*int32)(unsafe.Add(a, uint32(e+532))) = f
	*(*int32)(unsafe.Add(a, uint32(e+528))) = f
	*(*int32)(unsafe.Add(a, uint32(e+524))) = f
	*(*int32)(unsafe.Add(a, uint32(e+520))) = f
	*(*int32)(unsafe.Add(a, uint32(e+516))) = f
	*(*int32)(unsafe.Add(a, uint32(e+512))) = f
	D = r + 32
	if D != 0 {
		r = D
		goto n
	}
	s = -256
o:
	g = s + j
	*(*int32)(unsafe.Add(a, uint32(g+796))) = d
	*(*int32)(unsafe.Add(a, uint32(g+792))) = d
	*(*int32)(unsafe.Add(a, uint32(g+788))) = d
	*(*int32)(unsafe.Add(a, uint32(g+784))) = d
	*(*int32)(unsafe.Add(a, uint32(g+780))) = d
	*(*int32)(unsafe.Add(a, uint32(g+776))) = d
	*(*int32)(unsafe.Add(a, uint32(g+772))) = d
	*(*int32)(unsafe.Add(a, uint32(g+768))) = d
	E = s + 32
	if E != 0 {
		s = E
		goto o
	}
	t = -256
p:
	h = t + j
	i = 192
	*(*int32)(unsafe.Add(a, uint32(h+1052))) = i
	*(*int32)(unsafe.Add(a, uint32(h+1048))) = i
	*(*int32)(unsafe.Add(a, uint32(h+1044))) = i
	*(*int32)(unsafe.Add(a, uint32(h+1040))) = i
	*(*int32)(unsafe.Add(a, uint32(h+1036))) = i
	*(*int32)(unsafe.Add(a, uint32(h+1032))) = i
	*(*int32)(unsafe.Add(a, uint32(h+1028))) = i
	*(*int32)(unsafe.Add(a, uint32(h+1024))) = i
	F = t + 32
	if F != 0 {
		t = F
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = 256
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = 192
	P = 4294967297
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = 137438953472
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = 34845
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = 412316860480
	u = 0
q:
	v = b + u
	A = 824633721024
	*(*int64)(unsafe.Add(a, uint32(v+2208))) = A
	*(*int64)(unsafe.Add(a, uint32(v+2200))) = A
	*(*int64)(unsafe.Add(a, uint32(v+2192))) = A
	G = u + 24
	if G != 8304 {
		u = G
		goto q
	}
	base.MemoryFill(m, b+10496, int32(255), int32(2304))
	w = 0
r:
	l = b + w
	o = 824633721024
	*(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[171]))) = o
	*(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[172]))) = o
	*(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[173]))) = o
	*(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[174]))) = o
	H = w + 32
	if H != 256 {
		w = H
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = 2720
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = 2656
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 8521215117184
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 7971459303168
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 7421703489152
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 6871947675136
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 6322191861120
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 5772436047104
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 5222680233088
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 4672924419072
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 4123168605056
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 3573412791040
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 3023656977024
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 2473901163008
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1924145348992
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 1374389534976
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 824633720960
	*(*int64)(unsafe.Add(a, uint32(b))) = 274877906944
	x = 0
s:
	n = b + x
	p = 11407433140832
	*(*int64)(unsafe.Add(a, uint32(n+152))) = p
	*(*int64)(unsafe.Add(a, uint32(n+144))) = p
	*(*int64)(unsafe.Add(a, uint32(n+136))) = p
	*(*int64)(unsafe.Add(a, uint32(n+128))) = p
	I = x + 32
	if I != 2048 {
		x = I
		goto s
	}
	J = 96
t:
	y = J + 32
	aa = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < aa {
		goto b
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))))
	if ab != 0 {
		goto u
	}
	K = Fn27043(m, b, y, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if K < 0 {
		goto v
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(ad+K<<2))) = 192
b:
	if uint32(y) < 2016 {
		J = y
		goto t
	}
	L = c
	goto j
u:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 30
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto b
}
func Fn25881(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bq, i, z, t, p, br, d, bs, bt, bu, j, aj, ak, bv, bw, bx int32
	var by, A, al, bz, am, an, H, ao, ap, bA, I, aq, ar, bB, as, bC int32
	var at, bD, q, J, bE, bF, bG, bH, au, K, bI, bJ, bK, bL, L, u int32
	var B, av, bM, bN, bO, bP, N, bQ, bR, bS, e, bT, bU, bV, k, aw int32
	var ax, bW, bX, bY, bZ, C, ay, b0, az, aA, O, aB, aC, b1, P, aD int32
	var aE, b2, aF, b3, aG, b4, r, Q, b5, b6, b7, b8, aH, R, b, b9 int32
	var aI, ca, cb, aJ, aK, aL, aM, S, aN, cc, c, aO, aP, cd, v, ce int32
	var cf, cg, ch, ci, aQ, aR, T, aS, U, V, cj, ck, cl, w, cm, cn int32
	var co, cp, aT, aU, g, cq, cr, cs, ct, aV, cu, cv, cw, cx, l, cy int32
	var cz, aW, cA, W, cB, cC, cD, cE, cF, cG, cH, cI, cJ, aX, cK, cL int32
	var aY, X, aZ, Y, Z, cM, cN, cO, D, cP, cQ, x, cR, a0, aa, cS int32
	var cT, cU, a1, y, cV, ab, cW, cX, cY, E, cZ, c0, c1, c2, a2, ac int32
	var c3, c4, c5, c6, h, c7, c8, c9, da, db, dc, ad, f, dd, de, df int32
	var n, a3, a4, dg, dh, di, dj, F, a5, dk, a6, a7, ae, a8, a9, dl int32
	var af, ba, bb, dm, bc, dn, bd, do, s, ag, dp, dq, dr, ds, be, ah int32
	var dt, bf, bg, du, dv, bh, dw, dx, o, dy, dz, bi, dA, dB, dC, bj int32
	var bk, dD, dE, bl, G, ai, bm, dF, dG, bn int32
	var bo, dH, dI, bp int64
	_ = bR
	bq = m.G0
	i = bq - 16
	m.G0 = i
	if l2-l1 < 2 {
		goto g
	}
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bo
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = bo
	z = l0 + 4
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l3
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = t + 112
	Fn26986(m, p, base.I64_extend_i32_s(l1))
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	d = Fn26988(m, p)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+224))
	j = *(*int32)(unsafe.Add(a, uint32(bu)+24))
	if uint32(d) < 128 {
		q = d
		goto d
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(j)+22)))
	if aj != 0 {
		goto w
	}
	ak = 65535
x:
	if uint32(d) <= uint32(ak) {
		goto y
	}
	if uint32(d) <= 1114111 {
		goto z
	}
	bD = *(*int32)(unsafe.Add(a, uint32(j)+12))
	q = bD - 1
d:
	J = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(j)+23)))
	switch bE {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	default:
		au = -1
	}
D:
	K = au
j:
	bI = *(*int32)(unsafe.Add(a, uint32(l0)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+224))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	L = K
	u = d
	B = 0
k:
	av = *(*int32)(unsafe.Add(a, uint32(t)+152))
	bM = *(*int32)(unsafe.Add(a, uint32(t)+140))
	if av <= bM {
		goto E
	}
	bN = *(*int32)(unsafe.Add(a, uint32(t)+164))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+40))
	dI = m.T0[bO].(func(*base.Module, int32) int64)(m, p)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bp = dI
F:
	N = base.I32_wrap_i64(bp)
	bQ = base.B2i32(l2 <= N)
	if l2 <= N {
		goto l
	}
	if uint32(bL) <= uint32(L&65535) {
		goto l
	}
	bR = Fn26982(m, p)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	e = Fn26988(m, p)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+224))
	k = *(*int32)(unsafe.Add(a, uint32(bV)+24))
	if uint32(e) < 128 {
		r = e
		goto e
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(k)+22)))
	if aw != 0 {
		goto G
	}
	ax = 65535
H:
	if uint32(e) <= uint32(ax) {
		goto I
	}
	if uint32(e) <= 1114111 {
		goto J
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	r = b4 - 1
e:
	Q = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+23)))
	switch b5 {
	case 0:
		goto K
	case 1:
		goto L
	case 2:
		goto M
	default:
		aH = -1
	}
N:
	R = aH
m:
	L = R
	u = e
	goto k
g:
	m.G0 = i + 16
	return
a:
	return
w:
	ak = 4095
	goto x
y:
	bv = *(*int32)(unsafe.Add(a, uint32(j)))
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(bv+int32(uint32(d)>>5)&134217726))))
	q = bw + d&63
	goto d
z:
	bx = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if bx <= d {
		goto O
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	if aj != 0 {
		goto P
	}
	al = 2040
Q:
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(A+int32(uint32(d)>>13)&524286+al))))
	am = int32(*(*int16)(unsafe.Add(a, uint32(A+int32(uint32(d)>>8)&62+bz<<1))))
	an = am & 65535
	H = int32(uint32(d) >> 4)
	ao = H & 31
	if 0 <= am {
		goto R
	}
	I = 1
	aq = 2
	ar = A + an&32767<<(uint(I)%32) + H&24<<(uint(I)%32) + int32(uint32(ao)>>(uint(aq)%32))&6
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(ar))))
	as = H & 7 << (uint(I) % 32)
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(ar+as)+2)))
	at = bB<<(uint(as+aq)%32)&196608 | bC
S:
	q = at + d&15
	goto d
O:
	by = *(*int32)(unsafe.Add(a, uint32(j)+12))
	q = by - 2
	goto d
P:
	al = 128
	goto Q
R:
	ap = 1
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(A+ao<<(uint(ap)%32)+an<<(uint(ap)%32)))))
	at = bA
	goto S
C:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(q+J))))
	au = bH
	goto D
B:
	bG = *(*int32)(unsafe.Add(a, uint32(J+q<<2)))
	K = bG
	goto j
A:
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(J+q<<1))))
	K = bF
	goto j
T:
	if bf <= 0 {
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bg <= 0 {
		goto U
	}
	du = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	bh = dv
V:
	if l1 < bh {
		goto W
	}
	o = bg
X:
	if o <= 0 {
		goto Y
	}
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dz = *(*int32)(unsafe.Add(a, uint32(dy+o<<2-4)))
	bi = dz
Z:
	if l2 <= bi {
		G = o
		goto n
	}
	if -1 <= o {
		goto aa
	}
ab:
	dB = Fn27095(m, z, o+1, i+12)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if dB == 0 {
		G = bj
		goto n
	}
	bk = bj
ac:
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(dD+bk<<2))) = l2
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bl = dE + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bl
	G = bl
n:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ai
	if G <= ai {
		goto ad
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dF = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(bm+G<<2-4)))
	bn = dG
ae:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bn
	goto g
l:
	if bQ == 0 {
		goto af
	}
	bf = B
ag:
	goto T
E:
	dH = *(*int64)(unsafe.Add(a, uint32(t)+144))
	bp = dH + base.I64_extend_i32_u(av)
	goto F
G:
	ax = 4095
	goto H
I:
	bW = *(*int32)(unsafe.Add(a, uint32(k)))
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(bW+int32(uint32(e)>>5)&134217726))))
	r = bX + e&63
	goto e
J:
	bY = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if bY <= e {
		goto ah
	}
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	if aw != 0 {
		goto ai
	}
	ay = 2040
aj:
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(C+int32(uint32(e)>>13)&524286+ay))))
	az = int32(*(*int16)(unsafe.Add(a, uint32(C+int32(uint32(e)>>8)&62+b0<<1))))
	aA = az & 65535
	O = int32(uint32(e) >> 4)
	aB = O & 31
	if 0 <= az {
		goto ak
	}
	P = 1
	aD = 2
	aE = C + aA&32767<<(uint(P)%32) + O&24<<(uint(P)%32) + int32(uint32(aB)>>(uint(aD)%32))&6
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
	aF = O & 7 << (uint(P) % 32)
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(aE+aF)+2)))
	aG = b2<<(uint(aF+aD)%32)&196608 | b3
al:
	r = aG + e&15
	goto e
ah:
	bZ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	r = bZ - 2
	goto e
ai:
	ay = 128
	goto aj
ak:
	aC = 1
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(C+aB<<(uint(aC)%32)+aA<<(uint(aC)%32)))))
	aG = b1
	goto al
M:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(r+Q))))
	aH = b8
	goto N
L:
	b7 = *(*int32)(unsafe.Add(a, uint32(Q+r<<2)))
	R = b7
	goto m
K:
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(Q+r<<1))))
	R = b6
	goto m
af:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	b9 = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if b9 <= 0 {
		goto am
	}
	S = 0
an:
	aN = 0
	cc = m.G0
	c = cc - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if aO != 0 {
		aQ = aO
		goto o
	}
	aP = Fn25472(m, 24)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if aP != 0 {
		goto ao
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	h = aN
b:
	m.G0 = c + 16
	if h != 0 {
		goto aq
	}
	ad = B
ar:
	f = Fn26988(m, p)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	de = *(*int32)(unsafe.Add(a, uint32(l0)))
	df = *(*int32)(unsafe.Add(a, uint32(de)+224))
	n = *(*int32)(unsafe.Add(a, uint32(df)+24))
	if uint32(f) < 128 {
		s = f
		goto f
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+22)))
	if a3 != 0 {
		goto as
	}
	a4 = 65535
at:
	if uint32(f) <= uint32(a4) {
		goto au
	}
	if uint32(f) <= 1114111 {
		goto av
	}
	do = *(*int32)(unsafe.Add(a, uint32(n)+12))
	s = do - 1
f:
	ag = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(n)+23)))
	switch dp {
	case 0:
		goto aw
	case 1:
		goto ax
	case 2:
		goto ay
	default:
		be = -1
	}
az:
	ah = be
p:
	dt = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if dt <= 0 {
		L = ah
		u = f
		B = ad
		goto k
	}
	bf = ad
	goto ag
am:
	aI = b + 76
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+4)))
	switch ca {
	case 0:
		aL = 9357320
		goto q
	case 1:
		goto aA
	case 2:
		goto aB
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	S = aM
	goto an
q:
	aM = aL
	goto r
aA:
	aL = b + 95
	goto q
aB:
	cb = *(*int32)(unsafe.Add(a, uint32(aI)+28))
	aJ = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	if aJ != 0 {
		goto aC
	}
	aK = 9357320
aD:
	aM = aK
	goto r
aC:
	aK = aJ
	goto aD
o:
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	if 0 < aR {
		goto aE
	}
aF:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aU
	g = c + 12
	cq = *(*int32)(unsafe.Add(a, uint32(g)))
	if aU < cq {
		goto h
	}
	cr = *(*int32)(unsafe.Add(a, _consts[177]))
	if cr == 2 {
		goto s
	}
	cs = Fn26563(m, 25708760)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if cs == 0 {
		goto s
	}
	aV = Fn25472(m, 24)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if aV == 0 {
		goto aG
	}
	cv = Fn26922(m, aV, 17701, g)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[178])) = cv
	cx = *(*int32)(unsafe.Add(a, uint32(g)))
	if 0 < cx {
		goto c
	}
	l = Fn25472(m, 8)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	if l == 0 {
		goto aH
	}
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(l))) = 24040668
	cA = *(*int32)(unsafe.Add(a, uint32(g)))
	if cA <= aW {
		goto aI
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	m.T0[cF].(func(*base.Module, int32))(m, l)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
c:
	Fn26192(m, 3, 17702)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	cI = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, _consts[179])) = cI
	Fn26564(m, 25708760)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
h:
	cK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < cK {
		goto i
	}
	cL = *(*int32)(unsafe.Add(a, _consts[178]))
	aY = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	if aY <= 0 {
		goto i
	}
	X = aY + 1
aJ:
	aZ = *(*int32)(unsafe.Add(a, _consts[178]))
	Y = X - 2
	Z = 0
	if Y < Z {
		D = Z
		goto t
	}
	cM = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	if cM <= Y {
		D = Z
		goto t
	}
	cN = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(cN+Y<<2)))
	D = cO
t:
	cP = *(*int32)(unsafe.Add(a, uint32(D)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+8))
	x = m.T0[cQ].(func(*base.Module, int32, int32, int32) int32)(m, D, u, S)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	if x == 0 {
		goto aK
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+248))
	cS = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	if cS != 0 {
		goto aL
	}
	Fn27071(m, aa, x, c+8)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	h = x
	goto b
ao:
	v = Fn27063(m, aP, c+8)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 24328744
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = v
	cf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cf <= 0 {
		aQ = v
		goto o
	}
	cg = *(*int32)(unsafe.Add(a, uint32(v)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	m.T0[ch].(func(*base.Module, int32))(m, v)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto ap
aE:
	T = aR + 1
aM:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+248))
	U = T - 2
	V = 0
	if U < V {
		w = V
		goto u
	}
	cj = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if cj <= U {
		w = V
		goto u
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(ck+U<<2)))
	w = cl
u:
	cm = *(*int32)(unsafe.Add(a, uint32(w)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	co = m.T0[cn].(func(*base.Module, int32, int32, int32) int32)(m, w, u, S)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if co != 0 {
		h = w
		goto b
	}
	aT = T - 1
	if 2 <= aT {
		T = aT
		goto aM
	}
	goto aF
s:
	aX = *(*int32)(unsafe.Add(a, _consts[179]))
	if aX <= 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aX
	goto h
aG:
	*(*int32)(unsafe.Add(a, _consts[178])) = 0
	goto c
aH:
	cz = *(*int32)(unsafe.Add(a, uint32(g)))
	if 0 < cz {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 7
	goto c
aI:
	*(*int32)(unsafe.Add(a, _consts[180])) = l
	W = *(*int32)(unsafe.Add(a, _consts[178]))
	cB = *(*int32)(unsafe.Add(a, uint32(W)+16))
	if cB != 0 {
		goto aN
	}
	Fn27071(m, W, l, g)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	goto c
aN:
	Fn27072(m, W, l, g)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto c
i:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if a1 != 0 {
		ac = a1
		goto v
	}
	y = Fn25472(m, 8)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	if y != 0 {
		goto aO
	}
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ab
	cW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cW <= ab {
		h = ab
		goto b
	}
aP:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+248))
	Fn27075(m, cX, y, 0, c+8)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+252))
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cZ <= 0 {
		ac = E
		goto v
	}
	if E != 0 {
		goto aQ
	}
aR:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = a2
	h = a2
	goto b
aK:
	a0 = X - 1
	if 2 <= a0 {
		X = a0
		goto aJ
	}
	goto i
aL:
	Fn27072(m, aa, x, c+8)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	h = x
	goto b
v:
	c3 = *(*int32)(unsafe.Add(a, uint32(ac)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+20))
	m.T0[c4].(func(*base.Module, int32, int32))(m, ac, u)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	h = c6
	goto b
aO:
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = 24040636
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = y
	goto aP
aQ:
	c0 = *(*int32)(unsafe.Add(a, uint32(E)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	m.T0[c1].(func(*base.Module, int32))(m, E)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto aR
aq:
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	c8 = int32(*(*int8)(unsafe.Add(a, uint32(c7)+296)))
	c9 = *(*int32)(unsafe.Add(a, uint32(h)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)+16))
	db = m.T0[da].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, h, p, N, l2, z, c8, i+12)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	ad = db + B
	goto ar
as:
	a4 = 4095
	goto at
au:
	dg = *(*int32)(unsafe.Add(a, uint32(n)))
	dh = int32(*(*uint16)(unsafe.Add(a, uint32(dg+int32(uint32(f)>>5)&134217726))))
	s = dh + f&63
	goto f
av:
	di = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if di <= f {
		goto aS
	}
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	if a3 != 0 {
		goto aT
	}
	a5 = 2040
aU:
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(F+int32(uint32(f)>>13)&524286+a5))))
	a6 = int32(*(*int16)(unsafe.Add(a, uint32(F+int32(uint32(f)>>8)&62+dk<<1))))
	a7 = a6 & 65535
	ae = int32(uint32(f) >> 4)
	a8 = ae & 31
	if 0 <= a6 {
		goto aV
	}
	af = 1
	ba = 2
	bb = F + a7&32767<<(uint(af)%32) + ae&24<<(uint(af)%32) + int32(uint32(a8)>>(uint(ba)%32))&6
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(bb))))
	bc = ae & 7 << (uint(af) % 32)
	dn = int32(*(*uint16)(unsafe.Add(a, uint32(bb+bc)+2)))
	bd = dm<<(uint(bc+ba)%32)&196608 | dn
aW:
	s = bd + f&15
	goto f
aS:
	dj = *(*int32)(unsafe.Add(a, uint32(n)+12))
	s = dj - 2
	goto f
aT:
	a5 = 128
	goto aU
aV:
	a9 = 1
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(F+a8<<(uint(a9)%32)+a7<<(uint(a9)%32)))))
	bd = dl
	goto aW
ay:
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(s+ag))))
	be = ds
	goto az
ax:
	dr = *(*int32)(unsafe.Add(a, uint32(ag+s<<2)))
	ah = dr
	goto p
aw:
	dq = int32(*(*uint16)(unsafe.Add(a, uint32(ag+s<<1))))
	ah = dq
	goto p
U:
	bh = 0
	goto V
W:
	Fn27093(m, z, l1, 0, i+12)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = dx
	goto X
Y:
	bi = 0
	goto Z
aa:
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if o < dA {
		bk = o
		goto ac
	}
	goto ab
ad:
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = 0
	bn = ai
	goto ae
}
func Fn26330(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, a5, e, a6, r, g, a7, an, G, a8, P, h, Q, ao, R, ap int32
	var aq, n, c, f, d, S, b, a9, ba, bb, s, T, U, ar, bc, bd int32
	var be, bf, bg, as, at, V, au, bh, p, W, bi, X, bj, H, bk, bl int32
	var I, bm, bn, Y, bo, av, aw, bp, ax, ay, Z, az, aA, aB, aC, aD int32
	var J, aa, ab, K, L, bq, br, bs, aE, t, ac, ad, aF, bt, bu, bv int32
	var bw, bx, aG, aH, aI, by, u, ae, af, aJ, aK, bz, bA, bB, bC, bD int32
	var aL, bE, i, j, ag, aM, v, aN, aO, ah, aP, aQ, bF, aR, ai, aS int32
	var bG, bH, aj, aT, aU, aV, ak, aW, bI, w, x, aX, aY, al, aZ, bJ int32
	var o, k, a0, a1, N, a2, q, O, am, bK, a3, a4, y, z, A, B int32
	var C, bL, D, E, F, bM, bN int32
	l = 0
	a5 = m.G0
	e = a5 - 16
	m.G0 = e
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = a6 - r
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	G = (a7 - an) >> 1
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(P)+8))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+14)))
	ao = *(*int32)(unsafe.Add(a, uint32(P)+56))
	if ao == l {
		goto g
	}
	if g <= 0 {
		goto g
	}
	a1 = ao
	N = l
	a2 = P
	q = l
	O = Q
	am = l
l:
	if G <= q {
		goto m
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(bK+q<<1))))
	if a3&64512 != 56320 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(a2)+56)) = 0
	a4 = 10
	y = a3 + a1<<(uint(a4)%32) - 56613888
	z = N
	A = q + 1
	B = O
	C = a4
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bL)+56)) = y
	D = z
	E = A
	F = B
d:
	*(*uint8)(unsafe.Add(a, uint32(h)+14)) = uint8(F)
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bM + D
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bN + E<<1
	m.G0 = e + 16
	return
g:
	if G <= 0 {
		goto o
	}
	R = 0
	ap = a8
	aq = l
	n = Q
p:
	c = R
	f = ap
	d = aq
	S = an + R<<1
q:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 65535
	if g <= d {
		goto r
	}
	b = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	if b != 126 {
		goto s
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ba = 126
	*(*uint8)(unsafe.Add(a, uint32(a9+d))) = uint8(ba)
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bb != 0 {
		goto t
	}
	s = f
u:
	T = d + 1
	if g <= T {
		goto v
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bf = 126
	*(*uint8)(unsafe.Add(a, uint32(be+T))) = uint8(bf)
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bg != 0 {
		goto w
	}
	as = s
x:
	at = as
	V = d + 2
y:
	au = c + 1
	if au < G {
		c = au
		f = at
		d = V
		S = S + 2
		goto q
	}
	D = V
	E = c + 1
	F = n
	goto d
o:
	D = l
	E = l
	F = Q
	goto d
z:
	D = k
	E = c + 1
	F = L
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 65535
	a0 = c + 1
	if a0 < G {
		R = a0
		ap = o
		aq = k
		n = L
		goto p
	}
	goto z
h:
	aX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if x < g {
		goto A
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(al)+63)))
	bJ = aZ + 1
	*(*uint8)(unsafe.Add(a, uint32(al)+63)) = uint8(bJ)
	*(*uint8)(unsafe.Add(a, uint32(al+aZ+76))) = uint8(aX)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	o = w
	k = x
	goto a
i:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aW = int32(*(*int8)(unsafe.Add(a, uint32(ak)+63)))
	bI = aW + 1
	*(*uint8)(unsafe.Add(a, uint32(ak)+63)) = uint8(bI)
	*(*uint8)(unsafe.Add(a, uint32(ak+aW+76))) = uint8(aV)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	o = aU
	k = v
	goto a
B:
	*(*uint8)(unsafe.Add(a, uint32(v+r))) = uint8(aN)
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	o = i + 8
	k = j + 2
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	D = d
	E = c
	F = n
	goto d
s:
	if uint32(b) <= 127 {
		goto C
	}
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	p = *(*int32)(unsafe.Add(a, uint32(bh)+24))
	W = e + 12
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	X = int32(*(*int8)(unsafe.Add(a, uint32(bi)+35)))
	if 65536 <= b {
		goto D
	}
E:
	H = *(*int32)(unsafe.Add(a, uint32(p)+52))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(p)+200)))
	switch bk {
	case 0:
		goto F
	case 1:
		goto G
	default:
		aD = -1
	}
H:
	J = aD
f:
	if J != 2 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 23645 < uint32((aa+24159)&65534) {
		goto e
	}
	if 93 < uint32((aa+95)&254) {
		goto e
	}
	ab = aa - 32896
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ab
	if ab == 65535 {
		goto e
	}
	K = ab
I:
	L = base.B2i32(255 < uint32(K))
	*(*uint8)(unsafe.Add(a, uint32(h)+14)) = uint8(L)
	if L == base.I32_extend8_s(n) {
		goto J
	}
K:
	br = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bs = 126
	*(*uint8)(unsafe.Add(a, uint32(br+d))) = uint8(bs)
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(K) <= 255 {
		goto L
	}
	if aE != 0 {
		goto M
	}
	u = f
N:
	ae = d + 1
	if g <= ae {
		goto O
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bC = 123
	*(*uint8)(unsafe.Add(a, uint32(bB+ae))) = uint8(bC)
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bD != 0 {
		goto P
	}
	aL = u
Q:
	bE = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(bE)
	i = aL
	j = d + 2
j:
	ag = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aM = int32(uint32(ag) >> 8)
	if j < g {
		goto R
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aP = int32(*(*int8)(unsafe.Add(a, uint32(ah)+63)))
	aQ = 1
	bF = aP + aQ
	*(*uint8)(unsafe.Add(a, uint32(ah)+63)) = uint8(bF)
	aR = 76
	*(*uint8)(unsafe.Add(a, uint32(ah+aP+aR))) = uint8(aM)
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aS = int32(*(*int8)(unsafe.Add(a, uint32(ai)+63)))
	bG = aS + aQ
	*(*uint8)(unsafe.Add(a, uint32(ai)+63)) = uint8(bG)
	bH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*uint8)(unsafe.Add(a, uint32(ai+aS+aR))) = uint8(bH)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	o = i
	k = j
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	s = f + 4
	goto u
v:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ar = int32(*(*int8)(unsafe.Add(a, uint32(U)+63)))
	bc = ar + 1
	*(*uint8)(unsafe.Add(a, uint32(U)+63)) = uint8(bc)
	bd = 126
	*(*uint8)(unsafe.Add(a, uint32(U+ar+76))) = uint8(bd)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	at = s
	V = T
	goto y
w:
	*(*int32)(unsafe.Add(a, uint32(s))) = c
	as = s + 4
	goto x
e:
	aj = c + 1
	if b&63488 != 55296 {
		y = b
		z = d
		A = aj
		B = n
		C = 10
		goto c
	}
	if b&1024 != 0 {
		y = b
		z = d
		A = aj
		B = n
		C = 12
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aT)+56)) = b
	a1 = b
	N = d
	a2 = aT
	q = aj
	O = n
	am = b
	goto l
C:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	K = b
	goto I
b:
	aA = *(*int32)(unsafe.Add(a, uint32(p)+224))
	if aA == 0 {
		goto S
	}
	aB = Fn26249(m, aA, b, W, X)
	a = m.M
	aC = aB >> 31
	aD = aB ^ aC - aC
	goto H
D:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(p)+201)))
	if bj&1 == 0 {
		goto b
	}
	goto E
G:
	bo = *(*int32)(unsafe.Add(a, uint32(p)+188))
	av = 2
	aw = 1
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(H+b>>10<<(uint(aw)%32)))))
	ax = *(*int32)(unsafe.Add(a, uint32(H+int32(uint32(b)>>(uint(av)%32))&252+bp<<(uint(av)%32))))
	ay = b & 15
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(bo+ax<<5&2097120+ay<<(uint(aw)%32)))))
	if int32(uint32(ax)>>(uint(ay)%32))&65536 == 0 {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, uint32(W))) = Z
	if uint32(Z) < 256 {
		goto V
	}
	az = 2
W:
	J = az
	goto f
F:
	bl = *(*int32)(unsafe.Add(a, uint32(p)+188))
	I = 1
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(H+b>>10<<(uint(I)%32)))))
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(H+int32(uint32(b)>>3)&126+bm<<(uint(I)%32)))))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(bl+b&15<<(uint(I)%32)+bn<<(uint(I)%32)))))
	if X != 0 {
		goto X
	}
	if uint32(Y&65535) < 3072 {
		goto b
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(W))) = Y & 255
	J = 1
	goto f
X:
	if 2047 < uint32(Y&65535) {
		goto Y
	}
	goto b
T:
	if X != 0 {
		goto k
	}
	if uint32(b-57344) < 6400 {
		goto k
	}
	if 131071 < uint32(b-983040) {
		goto b
	}
k:
	if Z == 0 {
		goto b
	}
	goto U
V:
	az = 1
	goto W
S:
	J = 0
	goto f
Z:
	if uint32(K) < 256 {
		w = f
		x = d
		goto h
	}
	i = f
	j = d
	goto j
J:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	if bq != 0 {
		goto Z
	}
	goto K
L:
	if aE != 0 {
		goto aa
	}
	t = f
ab:
	ac = d + 1
	if g <= ac {
		goto ac
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bw = 125
	*(*uint8)(unsafe.Add(a, uint32(bv+ac))) = uint8(bw)
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bx != 0 {
		goto ad
	}
	aG = t
ae:
	aH = aG
	aI = d + 2
af:
	by = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(by)
	w = aH
	x = aI
	goto h
aa:
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	t = f + 4
	goto ab
ac:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aF = int32(*(*int8)(unsafe.Add(a, uint32(ad)+63)))
	bt = aF + 1
	*(*uint8)(unsafe.Add(a, uint32(ad)+63)) = uint8(bt)
	bu = 125
	*(*uint8)(unsafe.Add(a, uint32(ad+aF+76))) = uint8(bu)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	aH = t
	aI = ac
	goto af
ad:
	*(*int32)(unsafe.Add(a, uint32(t))) = c
	aG = t + 4
	goto ae
M:
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	u = f + 4
	goto N
O:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(af)+63)))
	aK = 1
	bz = aJ + aK
	*(*uint8)(unsafe.Add(a, uint32(af)+63)) = uint8(bz)
	bA = 123
	*(*uint8)(unsafe.Add(a, uint32(af+aJ+76))) = uint8(bA)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(aK)
	i = u
	j = ae
	goto j
P:
	*(*int32)(unsafe.Add(a, uint32(u))) = c
	aL = u + 4
	goto Q
R:
	*(*uint8)(unsafe.Add(a, uint32(j+r))) = uint8(aM)
	v = j + 1
	if i != 0 {
		goto ag
	}
	aO = 0
	if g <= v {
		aU = aO
		aV = ag
		goto i
	}
	*(*uint8)(unsafe.Add(a, uint32(v+r))) = uint8(ag)
	o = aO
	k = j + 2
	goto a
ag:
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	aN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if v < g {
		goto B
	}
	aU = i + 4
	aV = aN
	goto i
A:
	*(*uint8)(unsafe.Add(a, uint32(x+r))) = uint8(aX)
	aY = x + 1
	if w != 0 {
		*(*int32)(unsafe.Add(a, uint32(w))) = c
		o = w + 4
		k = aY
		goto a
	}
	o = 0
	k = aY
	goto a
m:
	y = am
	z = N
	A = q
	B = O
	C = 0
	goto c
n:
	y = am
	z = N
	A = q
	B = O
	C = 12
	goto c
}
func Fn26792(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, c, G, p, H, I, J, d, q, K, L, r, N, O, P, e int32
	var Q, R, s, S, T, U, f, j, V, t, W, u, X, Y, Z, g int32
	var k, aa, v, ab, w, ac, ad, ae, h, af, ag, x, ah, ai, aj, i int32
	var y, ak, z, al, am, A, B, an, ao, l, ap, aq, n, C, ar, as int32
	var D, E, at, au, o, av, aw, b int32
	F = m.G0
	c = F - 16
	m.G0 = c
	switch l2 - 22 {
	case 0:
		goto i
	default:
		b = 0
	case 5:
		goto j
	case 8:
		goto k
	case 12:
		goto l
	case 27:
		goto m
	case 28:
		goto n
	case 29:
		goto o
	case 30:
		goto p
	case 31:
		goto q
	case 33:
		goto r
	}
a:
	m.G0 = c + 16
	return base.I32_extend8_s(b)
r:
	n = 1
	C = 0
	ar = Fn26101(m, l1, C, C, c+12, n)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	if 0 <= ar {
		b = n
		goto a
	}
	D = 0
	E = 1
	at = Fn26104(m, l1, D, D, c+12, E, E)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	if 0 <= at {
		b = n
		goto a
	}
	o = 0
	av = Fn26104(m, l1, o, o, c+12, 1, o)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	b = int32(uint32(av^-1) >> 31)
	goto a
q:
	l = 0
	ap = Fn26104(m, l1, l, l, c+12, 1, l)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	b = int32(uint32(ap^-1) >> 31)
	goto a
p:
	A = 0
	B = 1
	an = Fn26104(m, l1, A, A, c+12, B, B)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	b = int32(uint32(an^-1) >> 31)
	goto a
o:
	z = 0
	al = Fn26101(m, l1, z, z, c+12, 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	b = int32(uint32(al^-1) >> 31)
	goto a
n:
	if uint32(l1) <= 55295 {
		goto s
	}
	if uint32(l1) <= 65535 {
		goto t
	}
	if 1114111 < uint32(l1) {
		i = 3596
		goto c
	}
	if 919551 < uint32(l1) {
		i = 13540
		goto c
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>10)&4194302)+uint32(_consts[182]))))
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&126+ai<<1)+uint32(_consts[181]))))
	i = l1&31 + aj<<2
c:
	y = 1
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(i<<(uint(y)%32))+uint32(_consts[181]))))
	b = int32(uint32(ak)>>2) & y
	goto a
m:
	if uint32(l1) <= 55295 {
		goto u
	}
	if uint32(l1) <= 65535 {
		goto v
	}
	if 1114111 < uint32(l1) {
		h = 3596
		goto d
	}
	if 919551 < uint32(l1) {
		h = 13540
		goto d
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>10)&4194302)+uint32(_consts[182]))))
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&126+ad<<1)+uint32(_consts[181]))))
	h = l1&31 + ae<<2
d:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[181]))))
	b = base.B2i32(af&3 != 0)
	goto a
l:
	if uint32(l1) <= 55295 {
		goto w
	}
	if uint32(l1) <= 65535 {
		goto x
	}
	if 1114111 < uint32(l1) {
		g = 3596
		goto e
	}
	if 919551 < uint32(l1) {
		g = 13540
		goto e
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>10)&4194302)+uint32(_consts[182]))))
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&126+Y<<1)+uint32(_consts[181]))))
	g = l1&31 + Z<<2
e:
	k = int32(*(*uint16)(unsafe.Add(a, uint32(g<<1)+uint32(_consts[181]))))
	if k&8 == 0 {
		goto y
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(k)>>3)&8190)+uint32(_consts[183]))))
	v = int32(uint32(aa) >> 11)
z:
	b = v & 1
	goto a
j:
	if uint32(l1) <= 55295 {
		goto A
	}
	if uint32(l1) <= 65535 {
		goto B
	}
	if 1114111 < uint32(l1) {
		f = 3596
		goto f
	}
	if 919551 < uint32(l1) {
		f = 13540
		goto f
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>10)&4194302)+uint32(_consts[182]))))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&126+T<<1)+uint32(_consts[181]))))
	f = l1&31 + U<<2
f:
	j = int32(*(*uint16)(unsafe.Add(a, uint32(f<<1)+uint32(_consts[181]))))
	if j&8 == 0 {
		goto C
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(j)>>3)&8190)+uint32(_consts[183]))))
	t = int32(uint32(V)>>7) & 96
D:
	b = base.B2i32(t == 32)
	goto a
k:
	if uint32(l1) <= 55295 {
		goto E
	}
	if uint32(l1) <= 65535 {
		goto F
	}
	if 1114111 < uint32(l1) {
		e = 3596
		goto g
	}
	if 919551 < uint32(l1) {
		e = 13540
		goto g
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>10)&4194302)+uint32(_consts[182]))))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&126+O<<1)+uint32(_consts[181]))))
	e = l1&31 + P<<2
g:
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(e<<1)+uint32(_consts[181]))))
	b = base.B2i32(Q&3 == 2)
	goto a
i:
	if uint32(l1) <= 55295 {
		goto G
	}
	if uint32(l1) <= 65535 {
		goto H
	}
	if 1114111 < uint32(l1) {
		d = 3596
		goto h
	}
	if 919551 < uint32(l1) {
		d = 13540
		goto h
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>10)&4194302)+uint32(_consts[182]))))
	J = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&126+I<<1)+uint32(_consts[181]))))
	d = l1&31 + J<<2
h:
	q = 1
	K = int32(*(*uint16)(unsafe.Add(a, uint32(d<<(uint(q)%32))+uint32(_consts[181]))))
	b = base.B2i32(K&3 == q)
	goto a
G:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454)+uint32(_consts[181]))))
	d = l1&31 + G<<2
	goto h
H:
	if uint32(l1) < 56320 {
		goto I
	}
	p = 0
J:
	H = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454+p)+uint32(_consts[181]))))
	d = l1&31 + H<<2
	goto h
I:
	p = 640
	goto J
E:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454)+uint32(_consts[181]))))
	e = l1&31 + L<<2
	goto g
F:
	if uint32(l1) < 56320 {
		goto K
	}
	r = 0
L:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454+r)+uint32(_consts[181]))))
	e = l1&31 + N<<2
	goto g
K:
	r = 640
	goto L
A:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454)+uint32(_consts[181]))))
	f = l1&31 + R<<2
	goto f
B:
	if uint32(l1) < 56320 {
		goto M
	}
	s = 0
N:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454+s)+uint32(_consts[181]))))
	f = l1&31 + S<<2
	goto f
M:
	s = 640
	goto N
C:
	t = j & 96
	goto D
w:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454)+uint32(_consts[181]))))
	g = l1&31 + W<<2
	goto e
x:
	if uint32(l1) < 56320 {
		goto O
	}
	u = 0
P:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454+u)+uint32(_consts[181]))))
	g = l1&31 + X<<2
	goto e
O:
	u = 640
	goto P
y:
	v = int32(uint32(k&240) >> 4)
	goto z
u:
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454)+uint32(_consts[181]))))
	h = l1&31 + ab<<2
	goto d
v:
	if uint32(l1) < 56320 {
		goto Q
	}
	w = 0
R:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454+w)+uint32(_consts[181]))))
	h = l1&31 + ac<<2
	goto d
Q:
	w = 640
	goto R
s:
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454)+uint32(_consts[181]))))
	i = l1&31 + ag<<2
	goto c
t:
	if uint32(l1) < 56320 {
		goto S
	}
	x = 0
T:
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454+x)+uint32(_consts[181]))))
	i = l1&31 + ah<<2
	goto c
S:
	x = 640
	goto T
b:
	return 0
}
func Fn27389(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bG, b, bh, n, bH, o, bI, bl, bm, bi, bJ, bK, bn, bo, bj, p int32
	var bL, q, bM, bp, bq, bk, bN, bO, r, br, bs, s, bP, t, bQ, u int32
	var bt, bu, bv, bR, bS, bw, v, bx, by, w, bT, x, bU, y, bz, bA int32
	var bB, bV, bC, bW, bD, z, A, B, bX, C, D, c, bY, E, F, bZ int32
	var G, H, b0, I, J, K, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca int32
	var cb, cc, cd, ce, cf, cg, L, N, O, ch, P, Q, d, ci, R, S int32
	var cj, T, U, ck, V, W, X, cl, cm, cn, co, cp, cq, cr, cs, ct int32
	var cu, cv, cw, cx, cy, cz, cA, k, l, Y, Z, aa, cB, ab, ac, e int32
	var cC, ad, ae, cD, af, ag, cE, ah, ai, aj, cF, cG, cH, cI, cJ, cK int32
	var cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, ak, al, am, cV, an, ao int32
	var f, cW, ap, aq, cX, ar, as, cY, at, au, av, cZ, c0, c1, c2, c3 int32
	var c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, aw, ax, ay, df, az int32
	var aA, g, dg, aB, aC, dh, aD, aE, di, aF, aG, aH, dj, dk, dl, dm int32
	var dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, aI, aJ, aK, dz int32
	var aL, aM, h, dA, aN, aO, dB, aP, aQ, dC, aR, aS, aT, dD, dE, dF int32
	var dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, aU, aV, aW int32
	var dT, aX, aY, i, dU, aZ, a0, dV, a1, a2, dW, a3, a4, a5, dX, dY int32
	var dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, a6, a7 int32
	var ed, a8, a9, j, ee, ba, bb, ef, bc, bd, eg, be, bf, bg, eh, ei int32
	var ej, ek, el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey int32
	var ez, eA, eB, bE, eC, eD, bF, eE int32
	var eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU int64
	var eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa int64
	var fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq int64
	var fr, fs int64
	bG = m.G0
	b = bG - 288
	m.G0 = b
	bh = 16
	n = l2 + bh
	bH = *(*int32)(unsafe.Add(a, uint32(n)))
	o = l2 + 48
	bI = *(*int32)(unsafe.Add(a, uint32(o)))
	bl = 4
	bm = *(*int32)(unsafe.Add(a, uint32(l1+bl)))
	bi = 20
	bJ = *(*int32)(unsafe.Add(a, uint32(l2+bi)))
	bK = *(*int32)(unsafe.Add(a, uint32(l2+52)))
	bn = 8
	bo = *(*int32)(unsafe.Add(a, uint32(l1+bn)))
	bj = 24
	p = l2 + bj
	bL = *(*int32)(unsafe.Add(a, uint32(p)))
	q = l2 + 56
	bM = *(*int32)(unsafe.Add(a, uint32(q)))
	bp = 12
	bq = *(*int32)(unsafe.Add(a, uint32(l1+bp)))
	bk = 28
	bN = *(*int32)(unsafe.Add(a, uint32(l2+bk)))
	bO = *(*int32)(unsafe.Add(a, uint32(l2+60)))
	r = l2 + 32
	br = *(*int32)(unsafe.Add(a, uint32(r)))
	bs = *(*int32)(unsafe.Add(a, uint32(l1+bh)))
	s = l2 + 80
	bP = *(*int32)(unsafe.Add(a, uint32(s)))
	t = l2 + 112
	bQ = *(*int32)(unsafe.Add(a, uint32(t)))
	u = l2 + 96
	bt = *(*int32)(unsafe.Add(a, uint32(u)))
	bu = *(*int32)(unsafe.Add(a, uint32(l2+36)))
	bv = *(*int32)(unsafe.Add(a, uint32(l1+bi)))
	bR = *(*int32)(unsafe.Add(a, uint32(l2+84)))
	bS = *(*int32)(unsafe.Add(a, uint32(l2+116)))
	bw = *(*int32)(unsafe.Add(a, uint32(l2+100)))
	v = l2 + 40
	bx = *(*int32)(unsafe.Add(a, uint32(v)))
	by = *(*int32)(unsafe.Add(a, uint32(l1+bj)))
	w = l2 + 88
	bT = *(*int32)(unsafe.Add(a, uint32(w)))
	x = l2 + 120
	bU = *(*int32)(unsafe.Add(a, uint32(x)))
	y = l2 + 104
	bz = *(*int32)(unsafe.Add(a, uint32(y)))
	bA = *(*int32)(unsafe.Add(a, uint32(l1)))
	bB = *(*int32)(unsafe.Add(a, uint32(l1+bk)))
	bV = *(*int32)(unsafe.Add(a, uint32(l2+92)))
	bC = *(*int32)(unsafe.Add(a, uint32(l2+108)))
	bW = *(*int32)(unsafe.Add(a, uint32(l2+124)))
	bD = *(*int32)(unsafe.Add(a, uint32(l2+44)))
	*(*int32)(unsafe.Add(a, uint32(l0+bk))) = bB ^ (bV ^ bC&bW) ^ bD
	*(*int32)(unsafe.Add(a, uint32(l0+bj))) = bx ^ (by ^ (bT ^ bz&bU))
	*(*int32)(unsafe.Add(a, uint32(l0+bi))) = bu ^ (bv ^ (bR ^ bw&bS))
	*(*int32)(unsafe.Add(a, uint32(l0+bh))) = br ^ (bs ^ (bP ^ bt&bQ))
	*(*int32)(unsafe.Add(a, uint32(l0+bp))) = bC ^ (bq ^ (bN ^ bD&bO))
	*(*int32)(unsafe.Add(a, uint32(l0+bn))) = bz ^ (bo ^ (bL ^ bx&bM))
	*(*int32)(unsafe.Add(a, uint32(l0+bl))) = bw ^ (bm ^ (bJ ^ bu&bK))
	*(*int32)(unsafe.Add(a, uint32(l0))) = bt ^ (bA ^ (bH ^ br&bI))
	eF = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eK
	z = b + 256
	A = b + 240
	B = b + 224
	bX = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(A)+12))
	D = 22
	c = 1020
	bY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(D)%32))&c)+uint32(_consts[184])))
	E = *(*int32)(unsafe.Add(a, uint32(A)+8))
	F = 14
	bZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(F)%32))&c)+uint32(_consts[185])))
	G = *(*int32)(unsafe.Add(a, uint32(A)+4))
	H = 6
	b0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(H)%32))&c)+uint32(_consts[186])))
	I = *(*int32)(unsafe.Add(a, uint32(A)))
	J = 255
	K = 2
	b1 = *(*int32)(unsafe.Add(a, uint32(I&J<<(uint(K)%32))+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(z))) = bX ^ (bY ^ (bZ ^ (b0 ^ b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(D)%32))&c)+uint32(_consts[184])))
	b4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(F)%32))&c)+uint32(_consts[185])))
	b5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(H)%32))&c)+uint32(_consts[186])))
	b6 = *(*int32)(unsafe.Add(a, uint32(G&J<<(uint(K)%32))+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = b2 ^ (b3 ^ (b4 ^ (b5 ^ b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(D)%32))&c)+uint32(_consts[184])))
	b9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(F)%32))&c)+uint32(_consts[185])))
	ca = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(H)%32))&c)+uint32(_consts[186])))
	cb = *(*int32)(unsafe.Add(a, uint32(E&J<<(uint(K)%32))+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = b7 ^ (b8 ^ (b9 ^ (ca ^ cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(B)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(D)%32))&c)+uint32(_consts[184])))
	ce = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(F)%32))&c)+uint32(_consts[185])))
	cf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(H)%32))&c)+uint32(_consts[186])))
	cg = *(*int32)(unsafe.Add(a, uint32(C&J<<(uint(K)%32))+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = cc ^ (cd ^ (ce ^ (cf ^ cg)))
	eL = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(x))) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(t))) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eQ
	L = b + 256
	N = b + 208
	O = b + 192
	ch = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(N)+12))
	Q = 22
	d = 1020
	ci = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(Q)%32))&d)+uint32(_consts[184])))
	R = *(*int32)(unsafe.Add(a, uint32(N)+8))
	S = 14
	cj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(S)%32))&d)+uint32(_consts[185])))
	T = *(*int32)(unsafe.Add(a, uint32(N)+4))
	U = 6
	ck = *(*int32)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(U)%32))&d)+uint32(_consts[186])))
	V = *(*int32)(unsafe.Add(a, uint32(N)))
	W = 255
	X = 2
	cl = *(*int32)(unsafe.Add(a, uint32(V&W<<(uint(X)%32))+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(L))) = ch ^ (ci ^ (cj ^ (ck ^ cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(Q)%32))&d)+uint32(_consts[184])))
	co = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(S)%32))&d)+uint32(_consts[185])))
	cp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(U)%32))&d)+uint32(_consts[186])))
	cq = *(*int32)(unsafe.Add(a, uint32(T&W<<(uint(X)%32))+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = cm ^ (cn ^ (co ^ (cp ^ cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(O)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(Q)%32))&d)+uint32(_consts[184])))
	ct = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(S)%32))&d)+uint32(_consts[185])))
	cu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(U)%32))&d)+uint32(_consts[186])))
	cv = *(*int32)(unsafe.Add(a, uint32(R&W<<(uint(X)%32))+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = cr ^ (cs ^ (ct ^ (cu ^ cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(O)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(Q)%32))&d)+uint32(_consts[184])))
	cy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(S)%32))&d)+uint32(_consts[185])))
	cz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(U)%32))&d)+uint32(_consts[186])))
	cA = *(*int32)(unsafe.Add(a, uint32(P&W<<(uint(X)%32))+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = cw ^ (cx ^ (cy ^ (cz ^ cA)))
	eR = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(y))) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(u))) = eS
	k = l2 - -64
	eT = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eT
	l = l2 + 72
	eU = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eW
	Y = b + 256
	Z = b + 176
	aa = b + 160
	cB = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	ac = 22
	e = 1020
	cC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(ac)%32))&e)+uint32(_consts[184])))
	ad = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	ae = 14
	cD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(ae)%32))&e)+uint32(_consts[185])))
	af = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	ag = 6
	cE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(ag)%32))&e)+uint32(_consts[186])))
	ah = *(*int32)(unsafe.Add(a, uint32(Z)))
	ai = 255
	aj = 2
	cF = *(*int32)(unsafe.Add(a, uint32(ah&ai<<(uint(aj)%32))+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(Y))) = cB ^ (cC ^ (cD ^ (cE ^ cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(ac)%32))&e)+uint32(_consts[184])))
	cI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(ae)%32))&e)+uint32(_consts[185])))
	cJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(ag)%32))&e)+uint32(_consts[186])))
	cK = *(*int32)(unsafe.Add(a, uint32(af&ai<<(uint(aj)%32))+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = cG ^ (cH ^ (cI ^ (cJ ^ cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(ac)%32))&e)+uint32(_consts[184])))
	cN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(ae)%32))&e)+uint32(_consts[185])))
	cO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(ag)%32))&e)+uint32(_consts[186])))
	cP = *(*int32)(unsafe.Add(a, uint32(ad&ai<<(uint(aj)%32))+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = cL ^ (cM ^ (cN ^ (cO ^ cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(ac)%32))&e)+uint32(_consts[184])))
	cS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(ae)%32))&e)+uint32(_consts[185])))
	cT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(ag)%32))&e)+uint32(_consts[186])))
	cU = *(*int32)(unsafe.Add(a, uint32(ab&ai<<(uint(aj)%32))+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = cQ ^ (cR ^ (cS ^ (cT ^ cU)))
	eX = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(w))) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(s))) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e2
	ak = b + 256
	al = b + 144
	am = b + 128
	cV = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(al)+12))
	ao = 22
	f = 1020
	cW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(ao)%32))&f)+uint32(_consts[184])))
	ap = *(*int32)(unsafe.Add(a, uint32(al)+8))
	aq = 14
	cX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ap)>>(uint(aq)%32))&f)+uint32(_consts[185])))
	ar = *(*int32)(unsafe.Add(a, uint32(al)+4))
	as = 6
	cY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ar)>>(uint(as)%32))&f)+uint32(_consts[186])))
	at = *(*int32)(unsafe.Add(a, uint32(al)))
	au = 255
	av = 2
	cZ = *(*int32)(unsafe.Add(a, uint32(at&au<<(uint(av)%32))+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(ak))) = cV ^ (cW ^ (cX ^ (cY ^ cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(at)>>(uint(ao)%32))&f)+uint32(_consts[184])))
	c2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(aq)%32))&f)+uint32(_consts[185])))
	c3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ap)>>(uint(as)%32))&f)+uint32(_consts[186])))
	c4 = *(*int32)(unsafe.Add(a, uint32(ar&au<<(uint(av)%32))+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = c0 ^ (c1 ^ (c2 ^ (c3 ^ c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(am)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ar)>>(uint(ao)%32))&f)+uint32(_consts[184])))
	c7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(at)>>(uint(aq)%32))&f)+uint32(_consts[185])))
	c8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(as)%32))&f)+uint32(_consts[186])))
	c9 = *(*int32)(unsafe.Add(a, uint32(ap&au<<(uint(av)%32))+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = c5 ^ (c6 ^ (c7 ^ (c8 ^ c9)))
	da = *(*int32)(unsafe.Add(a, uint32(am)+12))
	db = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ap)>>(uint(ao)%32))&f)+uint32(_consts[184])))
	dc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ar)>>(uint(aq)%32))&f)+uint32(_consts[185])))
	dd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(at)>>(uint(as)%32))&f)+uint32(_consts[186])))
	de = *(*int32)(unsafe.Add(a, uint32(an&au<<(uint(av)%32))+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = da ^ (db ^ (dc ^ (dd ^ de)))
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l))) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(k))) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e8
	aw = b + 256
	ax = b + 112
	ay = b + 96
	df = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	aA = 22
	g = 1020
	dg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(az)>>(uint(aA)%32))&g)+uint32(_consts[184])))
	aB = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	aC = 14
	dh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aB)>>(uint(aC)%32))&g)+uint32(_consts[185])))
	aD = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	aE = 6
	di = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aD)>>(uint(aE)%32))&g)+uint32(_consts[186])))
	aF = *(*int32)(unsafe.Add(a, uint32(ax)))
	aG = 255
	aH = 2
	dj = *(*int32)(unsafe.Add(a, uint32(aF&aG<<(uint(aH)%32))+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(aw))) = df ^ (dg ^ (dh ^ (di ^ dj)))
	dk = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aF)>>(uint(aA)%32))&g)+uint32(_consts[184])))
	dm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(az)>>(uint(aC)%32))&g)+uint32(_consts[185])))
	dn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aB)>>(uint(aE)%32))&g)+uint32(_consts[186])))
	do = *(*int32)(unsafe.Add(a, uint32(aD&aG<<(uint(aH)%32))+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = dk ^ (dl ^ (dm ^ (dn ^ do)))
	dp = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aD)>>(uint(aA)%32))&g)+uint32(_consts[184])))
	dr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aF)>>(uint(aC)%32))&g)+uint32(_consts[185])))
	ds = *(*int32)(unsafe.Add(a, uint32(int32(uint32(az)>>(uint(aE)%32))&g)+uint32(_consts[186])))
	dt = *(*int32)(unsafe.Add(a, uint32(aB&aG<<(uint(aH)%32))+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = dp ^ (dq ^ (dr ^ (ds ^ dt)))
	du = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	dv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aB)>>(uint(aA)%32))&g)+uint32(_consts[184])))
	dw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aD)>>(uint(aC)%32))&g)+uint32(_consts[185])))
	dx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aF)>>(uint(aE)%32))&g)+uint32(_consts[186])))
	dy = *(*int32)(unsafe.Add(a, uint32(az&aG<<(uint(aH)%32))+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = du ^ (dv ^ (dw ^ (dx ^ dy)))
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(q))) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(o))) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fe
	aI = b + 256
	aJ = b + 80
	aK = b - -64
	dz = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	aM = 22
	h = 1020
	dA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aL)>>(uint(aM)%32))&h)+uint32(_consts[184])))
	aN = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	aO = 14
	dB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aN)>>(uint(aO)%32))&h)+uint32(_consts[185])))
	aP = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	aQ = 6
	dC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aP)>>(uint(aQ)%32))&h)+uint32(_consts[186])))
	aR = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aS = 255
	aT = 2
	dD = *(*int32)(unsafe.Add(a, uint32(aR&aS<<(uint(aT)%32))+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(aI))) = dz ^ (dA ^ (dB ^ (dC ^ dD)))
	dE = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aR)>>(uint(aM)%32))&h)+uint32(_consts[184])))
	dG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aL)>>(uint(aO)%32))&h)+uint32(_consts[185])))
	dH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aN)>>(uint(aQ)%32))&h)+uint32(_consts[186])))
	dI = *(*int32)(unsafe.Add(a, uint32(aP&aS<<(uint(aT)%32))+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = dE ^ (dF ^ (dG ^ (dH ^ dI)))
	dJ = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aP)>>(uint(aM)%32))&h)+uint32(_consts[184])))
	dL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aR)>>(uint(aO)%32))&h)+uint32(_consts[185])))
	dM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aL)>>(uint(aQ)%32))&h)+uint32(_consts[186])))
	dN = *(*int32)(unsafe.Add(a, uint32(aN&aS<<(uint(aT)%32))+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = dJ ^ (dK ^ (dL ^ (dM ^ dN)))
	dO = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	dP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aN)>>(uint(aM)%32))&h)+uint32(_consts[184])))
	dQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aP)>>(uint(aO)%32))&h)+uint32(_consts[185])))
	dR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aR)>>(uint(aQ)%32))&h)+uint32(_consts[186])))
	dS = *(*int32)(unsafe.Add(a, uint32(aL&aS<<(uint(aT)%32))+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = dO ^ (dP ^ (dQ ^ (dR ^ dS)))
	ff = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(v))) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(r))) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fk
	aU = b + 256
	aV = b + 48
	aW = b + 32
	dT = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	aY = 22
	i = 1020
	dU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aX)>>(uint(aY)%32))&i)+uint32(_consts[184])))
	aZ = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	a0 = 14
	dV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aZ)>>(uint(a0)%32))&i)+uint32(_consts[185])))
	a1 = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	a2 = 6
	dW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a1)>>(uint(a2)%32))&i)+uint32(_consts[186])))
	a3 = *(*int32)(unsafe.Add(a, uint32(aV)))
	a4 = 255
	a5 = 2
	dX = *(*int32)(unsafe.Add(a, uint32(a3&a4<<(uint(a5)%32))+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(aU))) = dT ^ (dU ^ (dV ^ (dW ^ dX)))
	dY = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a3)>>(uint(aY)%32))&i)+uint32(_consts[184])))
	d0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aX)>>(uint(a0)%32))&i)+uint32(_consts[185])))
	d1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aZ)>>(uint(a2)%32))&i)+uint32(_consts[186])))
	d2 = *(*int32)(unsafe.Add(a, uint32(a1&a4<<(uint(a5)%32))+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = dY ^ (dZ ^ (d0 ^ (d1 ^ d2)))
	d3 = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	d4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a1)>>(uint(aY)%32))&i)+uint32(_consts[184])))
	d5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a3)>>(uint(a0)%32))&i)+uint32(_consts[185])))
	d6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aX)>>(uint(a2)%32))&i)+uint32(_consts[186])))
	d7 = *(*int32)(unsafe.Add(a, uint32(aZ&a4<<(uint(a5)%32))+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = d3 ^ (d4 ^ (d5 ^ (d6 ^ d7)))
	d8 = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	d9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aZ)>>(uint(aY)%32))&i)+uint32(_consts[184])))
	ea = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a1)>>(uint(a0)%32))&i)+uint32(_consts[185])))
	eb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a3)>>(uint(a2)%32))&i)+uint32(_consts[186])))
	ec = *(*int32)(unsafe.Add(a, uint32(aX&a4<<(uint(a5)%32))+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = d8 ^ (d9 ^ (ea ^ (eb ^ ec)))
	fl = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(p))) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(n))) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fq
	a6 = b + 256
	a7 = b + 16
	ed = *(*int32)(unsafe.Add(a, uint32(b)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	a9 = 22
	j = 1020
	ee = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a8)>>(uint(a9)%32))&j)+uint32(_consts[184])))
	ba = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	bb = 14
	ef = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ba)>>(uint(bb)%32))&j)+uint32(_consts[185])))
	bc = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	bd = 6
	eg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bc)>>(uint(bd)%32))&j)+uint32(_consts[186])))
	be = *(*int32)(unsafe.Add(a, uint32(a7)))
	bf = 255
	bg = 2
	eh = *(*int32)(unsafe.Add(a, uint32(be&bf<<(uint(bg)%32))+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(a6))) = ed ^ (ee ^ (ef ^ (eg ^ eh)))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(int32(uint32(be)>>(uint(a9)%32))&j)+uint32(_consts[184])))
	ek = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a8)>>(uint(bb)%32))&j)+uint32(_consts[185])))
	el = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ba)>>(uint(bd)%32))&j)+uint32(_consts[186])))
	em = *(*int32)(unsafe.Add(a, uint32(bc&bf<<(uint(bg)%32))+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = ei ^ (ej ^ (ek ^ (el ^ em)))
	en = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bc)>>(uint(a9)%32))&j)+uint32(_consts[184])))
	ep = *(*int32)(unsafe.Add(a, uint32(int32(uint32(be)>>(uint(bb)%32))&j)+uint32(_consts[185])))
	eq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a8)>>(uint(bd)%32))&j)+uint32(_consts[186])))
	er = *(*int32)(unsafe.Add(a, uint32(ba&bf<<(uint(bg)%32))+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = en ^ (eo ^ (ep ^ (eq ^ er)))
	es = *(*int32)(unsafe.Add(a, uint32(b)+12))
	et = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ba)>>(uint(a9)%32))&j)+uint32(_consts[184])))
	eu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bc)>>(uint(bb)%32))&j)+uint32(_consts[185])))
	ev = *(*int32)(unsafe.Add(a, uint32(int32(uint32(be)>>(uint(bd)%32))&j)+uint32(_consts[186])))
	ew = *(*int32)(unsafe.Add(a, uint32(a8&bf<<(uint(bg)%32))+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = es ^ (et ^ (eu ^ (ev ^ ew)))
	fr = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l2))) = fs
	ex = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = bq ^ ex
	ey = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = bo ^ ey
	ez = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = bm ^ ez
	eA = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bA ^ eA
	eB = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = bs ^ eB
	bE = l2 + 68
	eC = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bv ^ eC
	eD = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = by ^ eD
	bF = l2 + 76
	eE = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bB ^ eE
	m.G0 = b + 288
	return
}
func Fn27392(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bG, b, bh, n, bH, o, bI, bi, bJ, bl, bK, bL, bj, p, bM, bm int32
	var bN, q, bO, bk, bP, bn, bQ, bR, r, bo, s, bS, bT, t, bU, u int32
	var bp, bq, bV, bW, bX, br, v, bs, w, bY, bZ, x, b0, y, bt, b1 int32
	var bu, b2, b3, bv, b4, bw, bx, by, bz, bA, bB, bC, bD, z, A, B int32
	var b5, C, D, c, b6, E, F, b7, G, H, b8, I, J, K, b9, ca int32
	var cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, L, N int32
	var O, cp, P, Q, d, cq, R, S, cr, T, U, cs, V, W, X, ct int32
	var cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, k int32
	var l, Y, Z, aa, cJ, ab, ac, e, cK, ad, ae, cL, af, ag, cM, ah int32
	var ai, aj, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0 int32
	var c1, c2, ak, al, am, c3, an, ao, f, c4, ap, aq, c5, ar, as, c6 int32
	var at, au, av, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj int32
	var dk, dl, dm, aw, ax, ay, dn, az, aA, g, do, aB, aC, dp, aD, aE int32
	var dq, aF, aG, aH, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC int32
	var dD, dE, dF, dG, aI, aJ, aK, dH, aL, aM, h, dI, aN, aO, dJ, aP int32
	var aQ, dK, aR, aS, aT, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV int32
	var dW, dX, dY, dZ, d0, aU, aV, aW, d1, aX, aY, i, d2, aZ, a0, d3 int32
	var a1, a2, d4, a3, a4, a5, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee int32
	var ef, eg, eh, ei, ej, ek, a6, a7, el, a8, a9, j, em, ba, bb, en int32
	var bc, bd, eo, be, bf, bg, ep, eq, er, es, et, eu, ev, ew, ex, ey int32
	var ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, bE, eK, eL, bF, eM int32
	var eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2 int64
	var e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi int64
	var fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy int64
	var fz, fA int64
	bG = m.G0
	b = bG - 288
	m.G0 = b
	bh = 16
	n = l2 + bh
	bH = *(*int32)(unsafe.Add(a, uint32(n)))
	o = l2 + 48
	bI = *(*int32)(unsafe.Add(a, uint32(o)))
	bi = 20
	bJ = *(*int32)(unsafe.Add(a, uint32(l2+bi)))
	bl = 4
	bK = *(*int32)(unsafe.Add(a, uint32(l1+bl)))
	bL = *(*int32)(unsafe.Add(a, uint32(l2+52)))
	bj = 24
	p = l2 + bj
	bM = *(*int32)(unsafe.Add(a, uint32(p)))
	bm = 8
	bN = *(*int32)(unsafe.Add(a, uint32(l1+bm)))
	q = l2 + 56
	bO = *(*int32)(unsafe.Add(a, uint32(q)))
	bk = 28
	bP = *(*int32)(unsafe.Add(a, uint32(l2+bk)))
	bn = 12
	bQ = *(*int32)(unsafe.Add(a, uint32(l1+bn)))
	bR = *(*int32)(unsafe.Add(a, uint32(l2+60)))
	r = l2 + 32
	bo = *(*int32)(unsafe.Add(a, uint32(r)))
	s = l2 + 80
	bS = *(*int32)(unsafe.Add(a, uint32(s)))
	bT = *(*int32)(unsafe.Add(a, uint32(l1+bh)))
	t = l2 + 112
	bU = *(*int32)(unsafe.Add(a, uint32(t)))
	u = l2 + 96
	bp = *(*int32)(unsafe.Add(a, uint32(u)))
	bq = *(*int32)(unsafe.Add(a, uint32(l2+36)))
	bV = *(*int32)(unsafe.Add(a, uint32(l2+84)))
	bW = *(*int32)(unsafe.Add(a, uint32(l1+bi)))
	bX = *(*int32)(unsafe.Add(a, uint32(l2+116)))
	br = *(*int32)(unsafe.Add(a, uint32(l2+100)))
	v = l2 + 40
	bs = *(*int32)(unsafe.Add(a, uint32(v)))
	w = l2 + 88
	bY = *(*int32)(unsafe.Add(a, uint32(w)))
	bZ = *(*int32)(unsafe.Add(a, uint32(l1+bj)))
	x = l2 + 120
	b0 = *(*int32)(unsafe.Add(a, uint32(x)))
	y = l2 + 104
	bt = *(*int32)(unsafe.Add(a, uint32(y)))
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bu = *(*int32)(unsafe.Add(a, uint32(l2+44)))
	b2 = *(*int32)(unsafe.Add(a, uint32(l2+92)))
	b3 = *(*int32)(unsafe.Add(a, uint32(l1+bk)))
	bv = *(*int32)(unsafe.Add(a, uint32(l2+108)))
	b4 = *(*int32)(unsafe.Add(a, uint32(l2+124)))
	bw = bu ^ (b2 ^ b3 ^ bv&b4)
	*(*int32)(unsafe.Add(a, uint32(l0+bk))) = bw
	bx = bs ^ (bt&b0 ^ (bY ^ bZ))
	*(*int32)(unsafe.Add(a, uint32(l0+bj))) = bx
	by = bq ^ (br&bX ^ (bV ^ bW))
	*(*int32)(unsafe.Add(a, uint32(l0+bi))) = by
	bz = bo ^ (bp&bU ^ (bS ^ bT))
	*(*int32)(unsafe.Add(a, uint32(l0+bh))) = bz
	bA = bv ^ (bR&bu ^ (bP ^ bQ))
	*(*int32)(unsafe.Add(a, uint32(l0+bn))) = bA
	bB = bt ^ (bs&bO ^ (bM ^ bN))
	*(*int32)(unsafe.Add(a, uint32(l0+bm))) = bB
	bC = br ^ (bq&bL ^ (bJ ^ bK))
	*(*int32)(unsafe.Add(a, uint32(l0+bl))) = bC
	bD = bp ^ (bo&bI ^ (bH ^ b1))
	*(*int32)(unsafe.Add(a, uint32(l0))) = bD
	eN = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eS
	z = b + 256
	A = b + 240
	B = b + 224
	b5 = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(A)+12))
	D = 22
	c = 1020
	b6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(D)%32))&c)+uint32(_consts[184])))
	E = *(*int32)(unsafe.Add(a, uint32(A)+8))
	F = 14
	b7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(F)%32))&c)+uint32(_consts[185])))
	G = *(*int32)(unsafe.Add(a, uint32(A)+4))
	H = 6
	b8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(H)%32))&c)+uint32(_consts[186])))
	I = *(*int32)(unsafe.Add(a, uint32(A)))
	J = 255
	K = 2
	b9 = *(*int32)(unsafe.Add(a, uint32(I&J<<(uint(K)%32))+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(z))) = b5 ^ (b6 ^ (b7 ^ (b8 ^ b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(D)%32))&c)+uint32(_consts[184])))
	cc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(F)%32))&c)+uint32(_consts[185])))
	cd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(H)%32))&c)+uint32(_consts[186])))
	ce = *(*int32)(unsafe.Add(a, uint32(G&J<<(uint(K)%32))+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = ca ^ (cb ^ (cc ^ (cd ^ ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(D)%32))&c)+uint32(_consts[184])))
	ch = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(F)%32))&c)+uint32(_consts[185])))
	ci = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(H)%32))&c)+uint32(_consts[186])))
	cj = *(*int32)(unsafe.Add(a, uint32(E&J<<(uint(K)%32))+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = cf ^ (cg ^ (ch ^ (ci ^ cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(B)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(D)%32))&c)+uint32(_consts[184])))
	cm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(F)%32))&c)+uint32(_consts[185])))
	cn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(H)%32))&c)+uint32(_consts[186])))
	co = *(*int32)(unsafe.Add(a, uint32(C&J<<(uint(K)%32))+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = ck ^ (cl ^ (cm ^ (cn ^ co)))
	eT = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(x))) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(t))) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eY
	L = b + 256
	N = b + 208
	O = b + 192
	cp = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(N)+12))
	Q = 22
	d = 1020
	cq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(Q)%32))&d)+uint32(_consts[184])))
	R = *(*int32)(unsafe.Add(a, uint32(N)+8))
	S = 14
	cr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(S)%32))&d)+uint32(_consts[185])))
	T = *(*int32)(unsafe.Add(a, uint32(N)+4))
	U = 6
	cs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(U)%32))&d)+uint32(_consts[186])))
	V = *(*int32)(unsafe.Add(a, uint32(N)))
	W = 255
	X = 2
	ct = *(*int32)(unsafe.Add(a, uint32(V&W<<(uint(X)%32))+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(L))) = cp ^ (cq ^ (cr ^ (cs ^ ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(Q)%32))&d)+uint32(_consts[184])))
	cw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(S)%32))&d)+uint32(_consts[185])))
	cx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(U)%32))&d)+uint32(_consts[186])))
	cy = *(*int32)(unsafe.Add(a, uint32(T&W<<(uint(X)%32))+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = cu ^ (cv ^ (cw ^ (cx ^ cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(O)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(Q)%32))&d)+uint32(_consts[184])))
	cB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(S)%32))&d)+uint32(_consts[185])))
	cC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(U)%32))&d)+uint32(_consts[186])))
	cD = *(*int32)(unsafe.Add(a, uint32(R&W<<(uint(X)%32))+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = cz ^ (cA ^ (cB ^ (cC ^ cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(O)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(Q)%32))&d)+uint32(_consts[184])))
	cG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(S)%32))&d)+uint32(_consts[185])))
	cH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(U)%32))&d)+uint32(_consts[186])))
	cI = *(*int32)(unsafe.Add(a, uint32(P&W<<(uint(X)%32))+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = cE ^ (cF ^ (cG ^ (cH ^ cI)))
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(y))) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(u))) = e0
	k = l2 - -64
	e1 = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e1
	l = l2 + 72
	e2 = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e4
	Y = b + 256
	Z = b + 176
	aa = b + 160
	cJ = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	ac = 22
	e = 1020
	cK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(ac)%32))&e)+uint32(_consts[184])))
	ad = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	ae = 14
	cL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(ae)%32))&e)+uint32(_consts[185])))
	af = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	ag = 6
	cM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(ag)%32))&e)+uint32(_consts[186])))
	ah = *(*int32)(unsafe.Add(a, uint32(Z)))
	ai = 255
	aj = 2
	cN = *(*int32)(unsafe.Add(a, uint32(ah&ai<<(uint(aj)%32))+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(Y))) = cJ ^ (cK ^ (cL ^ (cM ^ cN)))
	cO = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(ac)%32))&e)+uint32(_consts[184])))
	cQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(ae)%32))&e)+uint32(_consts[185])))
	cR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(ag)%32))&e)+uint32(_consts[186])))
	cS = *(*int32)(unsafe.Add(a, uint32(af&ai<<(uint(aj)%32))+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = cO ^ (cP ^ (cQ ^ (cR ^ cS)))
	cT = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(ac)%32))&e)+uint32(_consts[184])))
	cV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(ae)%32))&e)+uint32(_consts[185])))
	cW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(ag)%32))&e)+uint32(_consts[186])))
	cX = *(*int32)(unsafe.Add(a, uint32(ad&ai<<(uint(aj)%32))+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = cT ^ (cU ^ (cV ^ (cW ^ cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(ac)%32))&e)+uint32(_consts[184])))
	c0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(ae)%32))&e)+uint32(_consts[185])))
	c1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(ag)%32))&e)+uint32(_consts[186])))
	c2 = *(*int32)(unsafe.Add(a, uint32(ab&ai<<(uint(aj)%32))+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = cY ^ (cZ ^ (c0 ^ (c1 ^ c2)))
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(w))) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(s))) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fa
	ak = b + 256
	al = b + 144
	am = b + 128
	c3 = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(al)+12))
	ao = 22
	f = 1020
	c4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(ao)%32))&f)+uint32(_consts[184])))
	ap = *(*int32)(unsafe.Add(a, uint32(al)+8))
	aq = 14
	c5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ap)>>(uint(aq)%32))&f)+uint32(_consts[185])))
	ar = *(*int32)(unsafe.Add(a, uint32(al)+4))
	as = 6
	c6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ar)>>(uint(as)%32))&f)+uint32(_consts[186])))
	at = *(*int32)(unsafe.Add(a, uint32(al)))
	au = 255
	av = 2
	c7 = *(*int32)(unsafe.Add(a, uint32(at&au<<(uint(av)%32))+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(ak))) = c3 ^ (c4 ^ (c5 ^ (c6 ^ c7)))
	c8 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(at)>>(uint(ao)%32))&f)+uint32(_consts[184])))
	da = *(*int32)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(aq)%32))&f)+uint32(_consts[185])))
	db = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ap)>>(uint(as)%32))&f)+uint32(_consts[186])))
	dc = *(*int32)(unsafe.Add(a, uint32(ar&au<<(uint(av)%32))+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = c8 ^ (c9 ^ (da ^ (db ^ dc)))
	dd = *(*int32)(unsafe.Add(a, uint32(am)+8))
	de = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ar)>>(uint(ao)%32))&f)+uint32(_consts[184])))
	df = *(*int32)(unsafe.Add(a, uint32(int32(uint32(at)>>(uint(aq)%32))&f)+uint32(_consts[185])))
	dg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(as)%32))&f)+uint32(_consts[186])))
	dh = *(*int32)(unsafe.Add(a, uint32(ap&au<<(uint(av)%32))+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = dd ^ (de ^ (df ^ (dg ^ dh)))
	di = *(*int32)(unsafe.Add(a, uint32(am)+12))
	dj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ap)>>(uint(ao)%32))&f)+uint32(_consts[184])))
	dk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ar)>>(uint(aq)%32))&f)+uint32(_consts[185])))
	dl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(at)>>(uint(as)%32))&f)+uint32(_consts[186])))
	dm = *(*int32)(unsafe.Add(a, uint32(an&au<<(uint(av)%32))+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = di ^ (dj ^ (dk ^ (dl ^ dm)))
	fb = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l))) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(k))) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fg
	aw = b + 256
	ax = b + 112
	ay = b + 96
	dn = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	aA = 22
	g = 1020
	do = *(*int32)(unsafe.Add(a, uint32(int32(uint32(az)>>(uint(aA)%32))&g)+uint32(_consts[184])))
	aB = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	aC = 14
	dp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aB)>>(uint(aC)%32))&g)+uint32(_consts[185])))
	aD = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	aE = 6
	dq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aD)>>(uint(aE)%32))&g)+uint32(_consts[186])))
	aF = *(*int32)(unsafe.Add(a, uint32(ax)))
	aG = 255
	aH = 2
	dr = *(*int32)(unsafe.Add(a, uint32(aF&aG<<(uint(aH)%32))+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(aw))) = dn ^ (do ^ (dp ^ (dq ^ dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aF)>>(uint(aA)%32))&g)+uint32(_consts[184])))
	du = *(*int32)(unsafe.Add(a, uint32(int32(uint32(az)>>(uint(aC)%32))&g)+uint32(_consts[185])))
	dv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aB)>>(uint(aE)%32))&g)+uint32(_consts[186])))
	dw = *(*int32)(unsafe.Add(a, uint32(aD&aG<<(uint(aH)%32))+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = ds ^ (dt ^ (du ^ (dv ^ dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aD)>>(uint(aA)%32))&g)+uint32(_consts[184])))
	dz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aF)>>(uint(aC)%32))&g)+uint32(_consts[185])))
	dA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(az)>>(uint(aE)%32))&g)+uint32(_consts[186])))
	dB = *(*int32)(unsafe.Add(a, uint32(aB&aG<<(uint(aH)%32))+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = dx ^ (dy ^ (dz ^ (dA ^ dB)))
	dC = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	dD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aB)>>(uint(aA)%32))&g)+uint32(_consts[184])))
	dE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aD)>>(uint(aC)%32))&g)+uint32(_consts[185])))
	dF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aF)>>(uint(aE)%32))&g)+uint32(_consts[186])))
	dG = *(*int32)(unsafe.Add(a, uint32(az&aG<<(uint(aH)%32))+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = dC ^ (dD ^ (dE ^ (dF ^ dG)))
	fh = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(q))) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(o))) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fm
	aI = b + 256
	aJ = b + 80
	aK = b - -64
	dH = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	aM = 22
	h = 1020
	dI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aL)>>(uint(aM)%32))&h)+uint32(_consts[184])))
	aN = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	aO = 14
	dJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aN)>>(uint(aO)%32))&h)+uint32(_consts[185])))
	aP = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	aQ = 6
	dK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aP)>>(uint(aQ)%32))&h)+uint32(_consts[186])))
	aR = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aS = 255
	aT = 2
	dL = *(*int32)(unsafe.Add(a, uint32(aR&aS<<(uint(aT)%32))+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(aI))) = dH ^ (dI ^ (dJ ^ (dK ^ dL)))
	dM = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aR)>>(uint(aM)%32))&h)+uint32(_consts[184])))
	dO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aL)>>(uint(aO)%32))&h)+uint32(_consts[185])))
	dP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aN)>>(uint(aQ)%32))&h)+uint32(_consts[186])))
	dQ = *(*int32)(unsafe.Add(a, uint32(aP&aS<<(uint(aT)%32))+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = dM ^ (dN ^ (dO ^ (dP ^ dQ)))
	dR = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	dS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aP)>>(uint(aM)%32))&h)+uint32(_consts[184])))
	dT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aR)>>(uint(aO)%32))&h)+uint32(_consts[185])))
	dU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aL)>>(uint(aQ)%32))&h)+uint32(_consts[186])))
	dV = *(*int32)(unsafe.Add(a, uint32(aN&aS<<(uint(aT)%32))+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = dR ^ (dS ^ (dT ^ (dU ^ dV)))
	dW = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	dX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aN)>>(uint(aM)%32))&h)+uint32(_consts[184])))
	dY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aP)>>(uint(aO)%32))&h)+uint32(_consts[185])))
	dZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aR)>>(uint(aQ)%32))&h)+uint32(_consts[186])))
	d0 = *(*int32)(unsafe.Add(a, uint32(aL&aS<<(uint(aT)%32))+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = dW ^ (dX ^ (dY ^ (dZ ^ d0)))
	fn = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(v))) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(r))) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fs
	aU = b + 256
	aV = b + 48
	aW = b + 32
	d1 = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	aY = 22
	i = 1020
	d2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aX)>>(uint(aY)%32))&i)+uint32(_consts[184])))
	aZ = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	a0 = 14
	d3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aZ)>>(uint(a0)%32))&i)+uint32(_consts[185])))
	a1 = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	a2 = 6
	d4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a1)>>(uint(a2)%32))&i)+uint32(_consts[186])))
	a3 = *(*int32)(unsafe.Add(a, uint32(aV)))
	a4 = 255
	a5 = 2
	d5 = *(*int32)(unsafe.Add(a, uint32(a3&a4<<(uint(a5)%32))+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(aU))) = d1 ^ (d2 ^ (d3 ^ (d4 ^ d5)))
	d6 = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a3)>>(uint(aY)%32))&i)+uint32(_consts[184])))
	d8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aX)>>(uint(a0)%32))&i)+uint32(_consts[185])))
	d9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aZ)>>(uint(a2)%32))&i)+uint32(_consts[186])))
	ea = *(*int32)(unsafe.Add(a, uint32(a1&a4<<(uint(a5)%32))+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = d6 ^ (d7 ^ (d8 ^ (d9 ^ ea)))
	eb = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	ec = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a1)>>(uint(aY)%32))&i)+uint32(_consts[184])))
	ed = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a3)>>(uint(a0)%32))&i)+uint32(_consts[185])))
	ee = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aX)>>(uint(a2)%32))&i)+uint32(_consts[186])))
	ef = *(*int32)(unsafe.Add(a, uint32(aZ&a4<<(uint(a5)%32))+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = eb ^ (ec ^ (ed ^ (ee ^ ef)))
	eg = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	eh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aZ)>>(uint(aY)%32))&i)+uint32(_consts[184])))
	ei = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a1)>>(uint(a0)%32))&i)+uint32(_consts[185])))
	ej = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a3)>>(uint(a2)%32))&i)+uint32(_consts[186])))
	ek = *(*int32)(unsafe.Add(a, uint32(aX&a4<<(uint(a5)%32))+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = eg ^ (eh ^ (ei ^ (ej ^ ek)))
	ft = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(p))) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(n))) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fy
	a6 = b + 256
	a7 = b + 16
	el = *(*int32)(unsafe.Add(a, uint32(b)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	a9 = 22
	j = 1020
	em = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a8)>>(uint(a9)%32))&j)+uint32(_consts[184])))
	ba = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	bb = 14
	en = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ba)>>(uint(bb)%32))&j)+uint32(_consts[185])))
	bc = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	bd = 6
	eo = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bc)>>(uint(bd)%32))&j)+uint32(_consts[186])))
	be = *(*int32)(unsafe.Add(a, uint32(a7)))
	bf = 255
	bg = 2
	ep = *(*int32)(unsafe.Add(a, uint32(be&bf<<(uint(bg)%32))+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(a6))) = el ^ (em ^ (en ^ (eo ^ ep)))
	eq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	er = *(*int32)(unsafe.Add(a, uint32(int32(uint32(be)>>(uint(a9)%32))&j)+uint32(_consts[184])))
	es = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a8)>>(uint(bb)%32))&j)+uint32(_consts[185])))
	et = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ba)>>(uint(bd)%32))&j)+uint32(_consts[186])))
	eu = *(*int32)(unsafe.Add(a, uint32(bc&bf<<(uint(bg)%32))+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = eq ^ (er ^ (es ^ (et ^ eu)))
	ev = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ew = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bc)>>(uint(a9)%32))&j)+uint32(_consts[184])))
	ex = *(*int32)(unsafe.Add(a, uint32(int32(uint32(be)>>(uint(bb)%32))&j)+uint32(_consts[185])))
	ey = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a8)>>(uint(bd)%32))&j)+uint32(_consts[186])))
	ez = *(*int32)(unsafe.Add(a, uint32(ba&bf<<(uint(bg)%32))+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = ev ^ (ew ^ (ex ^ (ey ^ ez)))
	eA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ba)>>(uint(a9)%32))&j)+uint32(_consts[184])))
	eC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bc)>>(uint(bb)%32))&j)+uint32(_consts[185])))
	eD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(be)>>(uint(bd)%32))&j)+uint32(_consts[186])))
	eE = *(*int32)(unsafe.Add(a, uint32(a8&bf<<(uint(bg)%32))+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = eA ^ (eB ^ (eC ^ (eD ^ eE)))
	fz = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l2))) = fA
	eF = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = eF ^ bA
	eG = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = eG ^ bB
	eH = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = eH ^ bC
	eI = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = eI ^ bD
	eJ = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = eJ ^ bz
	bE = l2 + 68
	eK = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = eK ^ by
	eL = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = eL ^ bx
	bF = l2 + 76
	eM = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = eM ^ bw
	m.G0 = b + 288
	return
}
func Fn28003(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int64 {
	a := m.M
	var ae, aU, l, E, aV, aW, aX, aY, n, F, G, aZ, a0, a1, a2, o int32
	var g, H, a3, a4, a5, a6, s, I, a7, a8, a9, ba, J, af, bb, ag int32
	var bc, bd, be, K, bf, bg, bh, bi, bj, L, N, O, ah, ai, P, bk int32
	var bl, bm, bn, aj, Q, R, S, T, bo, bp, bq, br, t, U, b, h int32
	var ak, al, am, an, ao, V, bs, bt, bu, bv, u, ap, aq, v, bw, ar int32
	var W, bx, by, bz, bA, w, as, at, au, X, bB, bC, bD, bE, x, Y int32
	var y, bF, av, aw, Z, bG, bH, bI, bJ, p, ax, c, d, bK, aa, bL int32
	var bM, bN, bO, ay, bP, az, q, bQ int32
	var ab, z, bR, aA, bS, ac, aB, aC, r, aD, aE, A, aF, aG, aH, B int64
	var aI, C, ad, aJ, aK, i, aL, j, aM, aN, D, aO, aP, aQ, aR, aS int64
	var bT, e, k, bU, aT, f int64
	ae = 0
	ab = 0
	aU = m.G0
	l = aU - 16
	m.G0 = l
	if 36 < uint32(l1) {
		goto e
	}
	if l1 == 1 {
		goto e
	}
f:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if E != aV {
		goto m
	}
	aX = Fn28002(m, l0)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	n = aX
n:
	if uint32(n-9) < 5 {
		goto f
	}
	switch n - 32 {
	case 0:
		goto f
	default:
	case 11, 13:
		goto o
	}
	o = n
	g = ae
g:
	if base.B2i32(l1 != 0)&base.B2i32(l1 != 16) != 0 {
		goto h
	}
	if o != 48 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if H != a3 {
		goto p
	}
	a5 = Fn28002(m, l0)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	s = a5
q:
	if s&-33 == 88 {
		goto r
	}
	if l1 != 0 {
		L = l1
		N = s
		goto i
	}
	b = 8
	h = s
j:
	if b&(b-1) != 0 {
		goto s
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[188]))))
	if uint32(b) <= uint32(al) {
		goto t
	}
	am = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(b*23)>>5)&7)+uint32(_consts[189]))))
	an = al
	ao = ae
u:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if V != bs {
		goto v
	}
	bu = Fn28002(m, l0)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	u = bu
w:
	ap = ao << (uint(am) % 32)
	aq = int32(int64(an) | int64(ap))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[188]))))
	bw = base.B2i32(uint32(b) <= uint32(v))
	if base.B2i32(bw == 0)&base.B2i32(uint32(ap) < 134217728) != 0 {
		an = v
		ao = aq
		goto u
	}
	A = base.I64_extend_i32_u(aq)
	if uint32(b) <= uint32(v) {
		c = b
		d = u
		e = A
		goto b
	}
	aF = base.I64_extend_i32_u(am)
	aG = int64(base.Ui64(int64(-1)) >> (uint(aF) % 64))
	if uint64(aG) < uint64(A) {
		c = b
		d = u
		e = A
		goto b
	}
	ar = v
	aH = A
x:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if W != bx {
		goto y
	}
	bz = Fn28002(m, l0)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	w = bz
z:
	B = aH<<(uint(aF)%64) | base.I64_extend_i32_u(ar)&255
	as = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[188]))))
	if uint32(b) <= uint32(as) {
		c = b
		d = w
		e = B
		goto b
	}
	if uint64(B) <= uint64(aG) {
		ar = as
		aH = B
		goto x
	}
	c = b
	d = w
	e = B
b:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[188]))))
	if uint32(c) <= uint32(bK) {
		k = e
		q = g
		goto d
	}
A:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if aa != bL {
		goto B
	}
	bN = Fn28002(m, l0)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	ay = bN
C:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+uint32(_consts[188]))))
	if uint32(bP) < uint32(c) {
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 68
	if l3&1 == 0 {
		goto D
	}
	az = 0
E:
	k = l3
	q = az
d:
	bU = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if 0 <= bU {
		goto F
	}
G:
	if uint64(k) < uint64(l3) {
		goto k
	}
	if q != 0 {
		goto l
	}
	if base.I32_wrap_i64(l3)&1 != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 68
	f = l3 - 1
c:
	m.G0 = l + 16
	return f
e:
	*(*int32)(unsafe.Add(a, _consts[14])) = 28
	f = 0
	goto c
o:
	if n == 45 {
		goto H
	}
	F = 0
I:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if G != aZ {
		goto J
	}
	a1 = Fn28002(m, l0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	o = a1
	g = F
	goto g
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = E + 1
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	n = aW
	goto n
a:
	return 0
H:
	F = -1
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = G + 1
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	o = a0
	g = F
	goto g
i:
	if L != 10 {
		b = L
		h = N
		goto j
	}
	O = N - 48
	if uint32(O) <= 9 {
		goto K
	}
	S = O
	ac = ab
L:
	if 9 < uint32(S) {
		k = ac
		q = g
		goto d
	}
	aB = ac * 10
	aC = base.I64_extend_i32_u(S)
M:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if T != bo {
		goto N
	}
	bq = Fn28002(m, l0)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	t = bq
O:
	U = t - 48
	r = aB + aC
	if base.B2i32(uint32(U) <= 9)&base.B2i32(uint64(r) < 1844674407370955162) == 0 {
		goto P
	}
	aD = r * 10
	aE = base.I64_extend_i32_u(U)
	if uint64(aD) <= uint64(aE^-1) {
		aB = aD
		aC = aE
		goto M
	}
	c = 10
	d = t
	e = r
	goto b
h:
	if l1 != 0 {
		goto Q
	}
	K = 10
R:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[188]))))
	if uint32(bf) < uint32(K) {
		L = K
		N = o
		goto i
	}
	aA = 0
	bS = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if aA <= bS {
		goto S
	}
T:
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = 0
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = base.I64_extend_i32_s(bh - bi)
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = bj
	*(*int32)(unsafe.Add(a, _consts[14])) = 28
	f = aA
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = H + 1
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	s = a4
	goto q
r:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if I != a7 {
		goto U
	}
	a9 = Fn28002(m, l0)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	J = a9
V:
	af = 16
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[188]))))
	if uint32(bb) < uint32(af) {
		b = af
		h = J
		goto j
	}
	z = 0
	bR = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if z <= bR {
		goto W
	}
	if l2 != 0 {
		f = z
		goto c
	}
X:
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = 0
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = base.I64_extend_i32_s(bc - bd)
	be = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = be
	f = z
	goto c
U:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = I + 1
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	J = a8
	goto V
W:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ag - 1
	if l2 == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ag - 2
	f = z
	goto c
Q:
	K = l1
	goto R
S:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bg - 1
	goto T
K:
	ah = O
	ai = 0
Y:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if P != bk {
		goto Z
	}
	bm = Fn28002(m, l0)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	aj = bm
aa:
	Q = ai*10 + ah
	R = aj - 48
	if base.B2i32(uint32(Q) < 429496729)&base.B2i32(uint32(R) <= 9) != 0 {
		ah = R
		ai = Q
		goto Y
	}
	S = R
	ac = base.I64_extend_i32_u(Q)
	goto L
Z:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = P + 1
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	aj = bl
	goto aa
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = T + 1
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	t = bp
	goto O
P:
	if 9 < uint32(U) {
		k = r
		q = g
		goto d
	}
	c = 10
	d = t
	e = r
	goto b
ab:
	at = 0
	au = ak
ac:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if X != bB {
		goto ad
	}
	bD = Fn28002(m, l0)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	x = bD
ae:
	Y = au + b*at
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[188]))))
	bF = base.B2i32(uint32(b) <= uint32(y))
	if base.B2i32(bF == 0)&base.B2i32(uint32(Y) < 119304647) != 0 {
		at = Y
		au = y
		goto ac
	}
	aI = base.I64_extend_i32_u(Y)
	if uint32(b) <= uint32(y) {
		c = b
		d = x
		e = aI
		goto b
	}
	C = base.I64_extend_i32_u(b)
	av = x
	ad = aI
	aw = y
af:
	aJ = ad * C
	aK = base.I64_extend_i32_u(aw) & 255
	if uint64(aK^-1) < uint64(aJ) {
		c = b
		d = av
		e = ad
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if Z != bG {
		goto ag
	}
	bI = Fn28002(m, l0)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	p = bI
ah:
	i = aJ + aK
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[188]))))
	if uint32(b) <= uint32(ax) {
		c = b
		d = p
		e = i
		goto b
	}
	aL = 0
	j = 32
	aM = int64(uint64(i) >> (uint(j) % 64))
	aN = int64(uint64(C) >> (uint(j) % 64))
	D = 4294967295
	aO = i & D
	aP = C & D
	aQ = aO * aP
	aR = int64(uint64(aQ)>>(uint(j)%64)) + aO*aN
	aS = aP*aM + aR&D
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = C*aL + aL*i + aM*aN + int64(uint64(aR)>>(uint(j)%64)) + int64(uint64(aS)>>(uint(j)%64))
	*(*int64)(unsafe.Add(a, uint32(l))) = aQ&D | aS<<(uint(j)%64)
	bT = *(*int64)(unsafe.Add(a, uint32(l)+8))
	if bT == 0 {
		av = p
		ad = i
		aw = ax
		goto af
	}
	c = b
	d = p
	e = i
	goto b
s:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[188]))))
	if uint32(ak) < uint32(b) {
		goto ab
	}
	c = b
	d = h
	e = ab
	goto b
t:
	c = b
	d = h
	e = ab
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = V + 1
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	u = bt
	goto w
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = W + 1
	by = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	w = by
	goto z
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = X + 1
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	x = bC
	goto ae
ag:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Z + 1
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	p = bH
	goto ah
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aa + 1
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	ay = bM
	goto C
D:
	az = g
	goto E
F:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bQ - 1
	goto G
k:
	aT = base.I64_extend_i32_s(q)
	f = k ^ aT - aT
	goto c
l:
	if uint64(k) <= uint64(l3) {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 68
	f = l3
	goto c
}
