//go:build !arm64 && !amd64

package p76

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p75"
	"unsafe"
)

func Fn3076(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bM, g, X, bN, k, e, c, b, q, Y, Z, aB, aC, aD, aE, bO int32
	var bP, bQ, aF, aG, aH, bR, bS, r, s, aI, aa, aJ, ab, aK, t, bT int32
	var aL, aM, bU, aN, aO, aP, bV, ac, bW, aQ, ad, u, v, aR, ae, aS int32
	var af, aT, w, bX, aU, aV, bY, aW, aX, aY, aZ, bZ, a0, x, y, z int32
	var a1, ag, a2, A, b0, a3, a4, b1, a5, B, a6, ah, a7, C, b2, a8 int32
	var ai, b3, b4, b5, a9, ba, i, h, aj, bb, bc, D, bd, ak, be, bf int32
	var j, bg, E, bh, bi, bj, bk, al, am, an, d, o, F, l, bl, ao int32
	var bm, G, b6, bn, bo, b7, bp, H, bq, ap, br, I, b8, bs, aq, b9 int32
	var ca, cb, bt, J, ar, K, bu, as, bv, L, cc, bw, bx, cd, by, N int32
	var bz, at, bA, O, ce, bB, au, cf, cg, ch, av, P, Q, bC, p, R int32
	var S, T, n, bD, aw, ax, bE, U, ci, bF, bG, cj, V, ck, cl, bH int32
	var ay, bI, az, bJ, W, cm, bK, bL, cn, aA, co, f int32
	bM = m.G0
	g = bM - 16
	m.G0 = g
	X = l2 + 1
	if uint32(X) < uint32(l3) {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 47
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 12
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 1
	f = X
b:
	m.G0 = g + 16
	return f
n:
	k = l2 + 2
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = k
	if uint32(l3) <= uint32(k) {
		goto o
	}
	e = k
	c = k
p:
	b = 0
q:
	q = b + e
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if Y != 42 {
		goto r
	}
	Z = b + e
	aB = Z + 1
	if uint32(l3) <= uint32(aB) {
		goto s
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if bQ != 47 {
		goto t
	}
	aH = e - c + b
	if aH <= 0 {
		goto h
	}
	bR = Fn3077(m, l0, c, aH)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto c
	}
	if bR == 0 {
		goto h
	}
	f = 0
	goto b
l:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if bN == 42 {
		goto n
	}
	goto m
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	f = 0
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	f = 0
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 9
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint32(bI) <= uint32(ay) {
		goto w
	}
	bL = ay
x:
	cn = 0
	*(*uint8)(unsafe.Add(a, uint32(bL))) = uint8(cn)
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = aA
	co = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aA
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = co - aA
	f = bH
	goto b
e:
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn3114(m, ck, V, 1)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto c
	}
	bH = V
	goto i
f:
	n = S - T
	if 0 < n {
		goto y
	}
z:
	V = S
	goto e
o:
	S = k
	T = k
	goto f
A:
	S = p
	T = R
	goto f
g:
	if uint32(p) < uint32(l3) {
		e = p
		c = R
		goto p
	}
	goto A
d:
	bC = P + 1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bC
	p = bC
	R = Q
	goto g
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	f = 0
	goto b
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	f = 0
	goto b
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	f = 0
	goto b
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	f = 0
	goto b
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	f = 0
	goto b
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	f = 0
	goto b
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	f = 0
	goto b
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	f = 0
	goto b
J:
	S = aG
	T = c
	goto f
K:
	a9 = b + e
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = a9
	if 0 <= base.I32_extend8_s(Y) {
		P = a9
		Q = c
		goto d
	}
	ba = g + 12
	i = *(*int32)(unsafe.Add(a, uint32(ba)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if uint32(h) <= 223 {
		goto L
	}
	if uint32(h) <= 239 {
		goto M
	}
	j = 2097151
	if 244 < uint32(h) {
		d = j
		goto a
	}
	bg = i + 3
	if uint32(l3) <= uint32(bg) {
		d = j
		goto a
	}
	E = int32(*(*int8)(unsafe.Add(a, uint32(i)+1)))
	switch h - 240 {
	case 0:
		goto N
	default:
	case 4:
		goto O
	}
	if -65 < E {
		d = j
		goto a
	}
j:
	bh = int32(*(*int8)(unsafe.Add(a, uint32(i)+2)))
	if -65 < bh {
		d = j
		goto a
	}
	bi = int32(*(*int8)(unsafe.Add(a, uint32(bg))))
	if -65 < bi {
		d = j
		goto a
	}
	bj = 6
	bk = 63
	al = bi
	am = 4
	an = (h<<(uint(bj)%32)&448|E&bk)<<12 | bh&bk<<(uint(bj)%32)
k:
	*(*int32)(unsafe.Add(a, uint32(ba))) = am + i
	d = an | al&63
a:
	o = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if d == 2097151 {
		goto P
	}
	if d&2095104 != 55296 {
		p = o
		R = c
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ar = o - c
	if 4 <= ar {
		goto Q
	}
	N = J
R:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint32(bz-N) <= 3 {
		goto S
	}
	au = N
T:
	cf = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	*(*uint8)(unsafe.Add(a, uint32(au)+2)) = uint8(cf)
	cg = int32(*(*uint16)(unsafe.Add(a, _consts[1])))
	*(*uint16)(unsafe.Add(a, uint32(au))) = uint16(cg)
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ch + 3
	av = o
U:
	p = av
	R = av
	goto g
V:
	a0 = b + e
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = a0
	x = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	y = e - c
	z = y + b
	if 0 < z {
		goto W
	}
	B = x
X:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint32(a6-B) <= 3 {
		goto Y
	}
	ai = B
Z:
	b3 = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	*(*uint8)(unsafe.Add(a, uint32(ai)+2)) = uint8(b3)
	b4 = int32(*(*uint16)(unsafe.Add(a, _consts[1])))
	*(*uint16)(unsafe.Add(a, uint32(ai))) = uint16(b4)
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = b5 + 3
	P = a0
	Q = b + e + 1
	goto d
aa:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	v = e - c
	aR = v + b
	if 0 <= aR {
		goto ab
	}
	aX = u
ac:
	aY = b + e
	aZ = 1
	bZ = 10
	*(*uint8)(unsafe.Add(a, uint32(aX-aZ))) = uint8(bZ)
	P = aY
	Q = aY + aZ
	goto d
ad:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	s = e - c
	aI = s + b
	if 0 <= aI {
		goto ae
	}
	aO = r
af:
	aP = 1
	bV = 10
	*(*uint8)(unsafe.Add(a, uint32(aO-aP))) = uint8(bV)
	ac = b + e + aP
	if uint32(ac) < uint32(l3) {
		goto ag
	}
	ad = q
ah:
	P = ad
	Q = ad + 1
	goto d
r:
	switch Y {
	case 0:
		goto V
	default:
		goto K
	case 12:
		goto aa
	case 13:
		goto ad
	}
s:
	aC = 1
	aD = Z + aC
	aE = e - c + b + aC
	if aE <= 0 {
		V = aD
		goto e
	}
	bO = Fn3077(m, l0, c, aE)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto c
	}
	if bO == 0 {
		V = aD
		goto e
	}
	f = 0
	goto b
c:
	return 0
t:
	aF = b + 1
	aG = e + aF
	if uint32(l3) <= uint32(aG) {
		goto J
	}
	b = aF
	goto q
h:
	bH = Z + 2
	goto i
ae:
	aa = aI + 1
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint32(aJ-r) <= uint32(aa) {
		goto ai
	}
	aM = r
aj:
	if aa != 0 {
		goto ak
	}
al:
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aN = bU + s + b + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aN
	aO = aN
	goto af
ai:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aK = aJ - ab
	t = Fn3530(m, ab, s+aK+b+1025)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto c
	}
	if t == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = t
	aL = t + (r - ab)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aL
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = t + aK + s + b + 1025
	aM = aL
	goto aj
ak:
	base.MemoryCopy(m, aM, c, aa)
	goto al
ag:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if bW == 10 {
		goto am
	}
	aQ = q
an:
	ad = aQ
	goto ah
am:
	aQ = ac
	goto an
ab:
	ae = aR + 1
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint32(aS-u) <= uint32(ae) {
		goto ao
	}
	aV = u
ap:
	if ae != 0 {
		goto aq
	}
ar:
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aW = bY + v + b + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aW
	aX = aW
	goto ac
ao:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aT = aS - af
	w = Fn3530(m, af, v+aT+b+1025)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto c
	}
	if w == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = w
	aU = w + (u - af)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aU
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = w + aT + v + b + 1025
	aV = aU
	goto ap
aq:
	base.MemoryCopy(m, aV, c, ae)
	goto ar
W:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint32(a1-x) <= uint32(z) {
		goto as
	}
	a4 = x
at:
	if z != 0 {
		goto au
	}
av:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	a5 = b1 + y + b
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = a5
	B = a5
	goto X
as:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	a2 = a1 - ag
	A = Fn3530(m, ag, y+a2+b+1024)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto c
	}
	if A == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = A
	a3 = A + (x - ag)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = a3
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = A + a2 + y + b + 1024
	a4 = a3
	goto at
au:
	base.MemoryCopy(m, a4, c, z)
	goto av
Y:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	a7 = a6 - ah + 1027
	C = Fn3530(m, ah, a7)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto c
	}
	if C == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = C + a7
	a8 = C + (B - ah)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = a8
	ai = a8
	goto Z
L:
	aj = 2097151
	if uint32(h) < 194 {
		d = aj
		goto a
	}
	bb = i + 1
	if uint32(l3) <= uint32(bb) {
		d = aj
		goto a
	}
	bc = int32(*(*int8)(unsafe.Add(a, uint32(bb))))
	if -65 < bc {
		d = aj
		goto a
	}
	al = bc
	am = 2
	an = h << 6 & 1984
	goto k
M:
	D = 2097151
	bd = i + 2
	if uint32(l3) <= uint32(bd) {
		d = D
		goto a
	}
	ak = int32(*(*int8)(unsafe.Add(a, uint32(i)+1)))
	if h == 224 {
		goto aw
	}
	if -65 < ak {
		d = D
		goto a
	}
ax:
	be = int32(*(*int8)(unsafe.Add(a, uint32(bd))))
	if -65 < be {
		d = D
		goto a
	}
	bf = 6
	al = be
	am = 3
	an = (h<<(uint(bf)%32)&960 | ak&63) << (uint(bf) % 32)
	goto k
aw:
	if 224 <= uint32((ak - -64)&255) {
		goto ax
	}
	d = D
	goto a
O:
	if E <= -113 {
		goto j
	}
	d = j
	goto a
N:
	if 208 <= uint32((E - -64)&255) {
		goto j
	}
	d = j
	goto a
P:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	l = o - c
	if 0 < l {
		goto ay
	}
	H = F
az:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint32(bq-H) <= 3 {
		goto aA
	}
	aq = H
aB:
	b9 = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	*(*uint8)(unsafe.Add(a, uint32(aq)+2)) = uint8(b9)
	ca = int32(*(*uint16)(unsafe.Add(a, _consts[1])))
	*(*uint16)(unsafe.Add(a, uint32(aq))) = uint16(ca)
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cb + 3
	bt = o + 1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bt
	av = bt
	goto U
ay:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint32(bl-F) <= uint32(l) {
		goto aC
	}
	bo = F
aD:
	if l != 0 {
		goto aE
	}
aF:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bp = b7 + l
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bp
	H = bp
	goto az
aC:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bm = l + (bl - ao) + 1024
	G = Fn3530(m, ao, bm)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto c
	}
	if G == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = G + bm
	bn = G + (F - ao)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bn
	bo = bn
	goto aD
aE:
	base.MemoryCopy(m, bo, c, l)
	goto aF
aA:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	br = bq - ap + 1027
	I = Fn3530(m, ap, br)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto c
	}
	if I == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = I
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = I + br
	bs = I + (H - ap)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bs
	aq = bs
	goto aB
Q:
	K = ar - 3
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint32(bu-J) <= uint32(K) {
		goto aG
	}
	bx = J
aH:
	if K != 0 {
		goto aI
	}
aJ:
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	by = cd + K
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = by
	N = by
	goto R
aG:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bv = ar + (bu - as) + 1021
	L = Fn3530(m, as, bv)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto c
	}
	if L == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = L
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = L + bv
	bw = L + (J - as)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bw
	bx = bw
	goto aH
aI:
	base.MemoryCopy(m, bx, c, K)
	goto aJ
S:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bA = bz - at + 1027
	O = Fn3530(m, at, bA)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto c
	}
	if O == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = O
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = O + bA
	bB = O + (N - at)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bB
	au = bB
	goto T
y:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(bD-aw) <= uint32(n) {
		goto aK
	}
	bG = aw
aL:
	if n != 0 {
		goto aM
	}
aN:
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cj + n
	goto z
aK:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bE = n + (bD - ax) + 1024
	U = Fn3530(m, ax, bE)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto c
	}
	if U == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = U
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = U + bE
	bF = U + (aw - ax)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bF
	bG = bF
	goto aL
aM:
	base.MemoryCopy(m, bG, T, n)
	goto aN
w:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bJ = bI - az + 1024
	W = Fn3530(m, az, bJ)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto c
	}
	if W == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = W
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = bJ + W
	bK = W + (ay - az)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bK
	bL = bK
	goto x
}
func Fn3387(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a6, a7, a8, ak, a9, ba, bb, b, G, al, H, am, i, I, an, t int32
	var bc, ao, bd, J, ap, aq, be, j, bf, ar, bg, K, bh, as, bi, bj int32
	var bk, bl, bm, bn, at, bo, bp, bq, au, L, av, k, N, aw, u, br int32
	var ax, bs, O, ay, az, bt, l, bu, aA, bv, P, bw, aB, bx, by, bz int32
	var aC, aD, bA, bB, bC, bD, Q, bE, bF, bG, aE, bH, bI, d, bJ, bK int32
	var bL, v, f, w, n, o, R, aF, x, bM, aG, bN, S, aH, p, T int32
	var aI, y, bO, aJ, bP, U, aK, aL, z, aM, V, bQ, aN, aO, aP, W int32
	var aQ, q, X, aR, A, bR, aS, bS, Y, aT, B, bT, bU, Z, aa, bV int32
	var bW, bX, bY, ab, r, bZ, b0, aU, b1, b2, ac, b3, aV, b4, b5, b6 int32
	var aW, b7, b8, aX, b9, ca, cb, aY, cc, cd, e, ce, cf, cg, aZ, ad int32
	var a0, C, ch, D, ci, cj, ck, cl, cm, a1, cn, E, ae, co, af, ag int32
	var a2, ah, s, ai, a3, F, cp, a4, cq, aj, a5, c, cr int32
	var g, h int64
	_ = bQ
	a6 = m.G0
	m.G0 = a6 - 32
	a7 = m.G0
	if a7 < 0 {
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ak = *(*int32)(unsafe.Add(a, uint32(a8)+28))
	a9 = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if a9 != 0 {
		goto d
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if ba != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = l1
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bb
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = l1
	if l1 == l2 {
		goto f
	}
	b = l1
g:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch G {
	case 0:
		goto h
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		E = b
		goto c
	case 13:
		goto i
	default:
	}
	if G != 62 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2511
	at = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bo = *(*int32)(unsafe.Add(a, uint32(at)+44))
	*(*int32)(unsafe.Add(a, uint32(at)+44)) = bo | 4
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3114(m, bp, b, 1)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	k = b - av
	if uint32(au) < uint32(L+k) {
		goto k
	}
	O = L
	ay = av
l:
	if k != 0 {
		goto m
	}
n:
	az = k + O
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = az
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	l = *(*int32)(unsafe.Add(a, uint32(bt)+28))
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aA = az - bu
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = aA
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	P = Fn2981(m, bv, aA+1)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = P
	if P == 0 {
		goto o
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if aB != 0 {
		goto p
	}
q:
	by = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bz = *(*int32)(unsafe.Add(a, uint32(l)+24))
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(by+bz))) = uint8(aC)
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bA = *(*int32)(unsafe.Add(a, uint32(aD)+28))
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = b
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if bB&16 == aC {
		goto r
	}
	Q = aD
s:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+44)))
	if bE&1 != 0 {
		goto t
	}
	aE = Q
u:
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = m.T0[bI].(func(*base.Module, int32, int32, int32) int32)(m, l0, aE, bH)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	if d == 0 {
		goto v
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(d))) = g
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bL
	c = b + 1
b:
	cr = m.G0
	m.G0 = cr + 32
	return c
e:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto b
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto b
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto b
f:
	af = l1
	ag = l1
D:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	s = af - ag
	if uint32(a2) < uint32(ah+s) {
		goto E
	}
	aj = ah
	a5 = ag
F:
	if s != 0 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = s + aj
	c = af
	goto b
I:
	co = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	af = ae
	ag = co
	goto D
c:
	ae = E + 1
	if ae != l2 {
		b = ae
		goto g
	}
	goto I
h:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	q = b - aQ
	if uint32(aP) < uint32(W+q) {
		goto J
	}
	Y = W
	aT = aQ
K:
	if q != 0 {
		goto L
	}
M:
	B = q + Y
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = B
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if bT == 1 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = b + 1
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(aZ) < uint32(B+3) {
		goto O
	}
	D = B
P:
	ci = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	*(*uint8)(unsafe.Add(a, uint32(D)+2)) = uint8(ci)
	cj = int32(*(*uint16)(unsafe.Add(a, _consts[3])))
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(cj)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = D + 3
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3114(m, ck, b, 45)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	a1 = *(*int32)(unsafe.Add(a, uint32(cm)+28))
	cn = *(*int32)(unsafe.Add(a, uint32(a1)+36))
	*(*int32)(unsafe.Add(a, uint32(a1)+36)) = cn | 2
	E = b
	goto c
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	n = b + 1
	if uint32(l2) <= uint32(n) {
		goto Q
	}
	p = n - w
	if uint32(v) < uint32(f+p) {
		goto R
	}
	U = f
	aK = w
S:
	if p != 0 {
		goto T
	}
U:
	aL = U + p
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aL
	z = 10
	*(*uint8)(unsafe.Add(a, uint32(aL-1))) = uint8(z)
	aM = b + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = aM
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	bQ = base.B2i32(V == z)
	if V == z {
		goto V
	}
	aN = n
W:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = aN
	if V == z {
		goto X
	}
	aO = b
Y:
	E = aO
	goto c
j:
	if G != 34 {
		E = b
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	i = b - am
	if uint32(al) < uint32(H+i) {
		goto Z
	}
	J = H
	ap = am
aa:
	if i != 0 {
		goto ab
	}
ac:
	aq = i + J
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aq
	be = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	j = *(*int32)(unsafe.Add(a, uint32(be)+28))
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ar = aq - bf
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = ar
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	K = Fn2981(m, bg, ar+1)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = K
	if K == 0 {
		goto ad
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if as != 0 {
		goto ae
	}
af:
	bj = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bk = *(*int32)(unsafe.Add(a, uint32(j)+24))
	bl = 0
	*(*uint8)(unsafe.Add(a, uint32(bj+bk))) = uint8(bl)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2540
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+28))
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = b
	c = b + 1
	goto b
Z:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	an = i + al - I + 4096
	t = Fn3530(m, I, an)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = t
	if t == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = t + an
	ao = t + (H - I)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ao
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	J = ao
	ap = bd
	goto aa
a:
	return 0
ab:
	base.MemoryCopy(m, J, ap, i)
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto b
ae:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	base.MemoryCopy(m, K, bi, as)
	goto af
k:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aw = k + au - N + 4096
	u = Fn3530(m, N, aw)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = u
	if u == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = u + aw
	ax = u + (L - N)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ax
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	O = ax
	ay = bs
	goto l
m:
	base.MemoryCopy(m, O, ay, k)
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto b
p:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	base.MemoryCopy(m, P, bx, aB)
	goto q
r:
	Fn3365(m, l0)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Q = bD
	goto s
t:
	Fn3366(m, l0)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aE = bG
	goto u
v:
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if bK == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
		c = l2
		goto b
	}
	c = l2
	goto b
Q:
	o = b - w
	if uint32(v) < uint32(f+o) {
		goto ag
	}
	S = f
	aH = w
ah:
	if o != 0 {
		goto ai
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 2535
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2521
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = o + S
	c = n
	goto b
ag:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aF = o + v - R + 4096
	x = Fn3530(m, R, aF)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = x
	if x == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = x + aF
	aG = x + (f - R)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aG
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	S = aG
	aH = bN
	goto ah
ai:
	base.MemoryCopy(m, S, aH, o)
	goto aj
R:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aI = p + v - T + 4096
	y = Fn3530(m, T, aI)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = y
	if y == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = y + aI
	aJ = y + (f - T)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aJ
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	U = aJ
	aK = bP
	goto S
T:
	base.MemoryCopy(m, U, aK, p)
	goto U
V:
	aN = aM
	goto W
X:
	aO = n
	goto Y
J:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aR = q + aP - X + 4096
	A = Fn3530(m, X, aR)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = A
	if A == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = A + aR
	aS = A + (W - X)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aS
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	Y = aS
	aT = bS
	goto K
L:
	base.MemoryCopy(m, Y, aT, q)
	goto M
N:
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Z = *(*int32)(unsafe.Add(a, uint32(bU)+28))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = aa
	bV = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if bV == 0 {
		goto ak
	}
al:
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3114(m, bX, aa, 14)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	r = *(*int32)(unsafe.Add(a, uint32(ab)+28))
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aU = bZ - b0
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = aU
	b1 = *(*int32)(unsafe.Add(a, uint32(ab)+44))
	*(*int32)(unsafe.Add(a, uint32(ab)+44)) = b1 | 4
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ac = Fn2981(m, b2, aU+1)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = ac
	if ac == 0 {
		goto am
	}
	aV = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if aV != 0 {
		goto an
	}
ao:
	b5 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	b6 = *(*int32)(unsafe.Add(a, uint32(r)+24))
	aW = 0
	*(*uint8)(unsafe.Add(a, uint32(b5+b6))) = uint8(aW)
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if b7&16 == aW {
		goto ap
	}
aq:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+44)))
	if b9&1 != 0 {
		goto ar
	}
	aY = aX
as:
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = m.T0[cd].(func(*base.Module, int32, int32, int32) int32)(m, l0, aY, cc)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	if e == 0 {
		goto at
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(e))) = h
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = cg
	c = l2
	goto b
ak:
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = aa
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bW
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto b
an:
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	base.MemoryCopy(m, ac, b4, aV)
	goto ao
ap:
	Fn3365(m, l0)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto aq
ar:
	Fn3366(m, l0)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aY = cb
	goto as
at:
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if cf == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
		c = l2
		goto b
	}
	c = l2
	goto b
O:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	a0 = aZ - ad + 4099
	C = Fn3530(m, ad, a0)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = C
	if C == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = C + a0
	D = C + (B - ad)
	goto P
E:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	a3 = s + a2 - ai + 4096
	F = Fn3530(m, ai, a3)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = F
	if F == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = F + a3
	a4 = F + (ah - ai)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = a4
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aj = a4
	a5 = cq
	goto F
G:
	base.MemoryCopy(m, aj, a5, s)
	goto H
}
func Fn3517(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bm, c, t, bn, ao, ap, bo, bp, bq, br, bs, bt, aq, u, bu, v int32
	var ar, w, as, at, bv, au, x, av, bw, j, y, bx, z, A, by, B int32
	var aw, C, bz, d, D, E, ax, F, bA, bB, ay, az, G, aA, bC, bD int32
	var bE, bF, bG, bH, bI, bJ, aB, bK, bL, aC, aD, bM, bN, aE, H, bO int32
	var bP, aF, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, k, b2 int32
	var b3, aG, aH, b4, aI, b5, aJ, b6, b7, b8, b9, ca, cb, cc, cd, l int32
	var ce, cf, aK, aL, cg, aM, ch, ci, cj, ck, n, cl, cm, aN, aO, cn int32
	var aP, co, cp, cq, cr, o, cs, ct, aQ, aR, cu, aS, cv, cw, cx, cy int32
	var p, cz, cA, aT, aU, cB, aV, cC, cD, cE, cF, aW, cG, aX, I, cH int32
	var J, aY, K, aZ, a0, cI, a1, L, q, N, cJ, O, P, cK, Q, a2 int32
	var R, cL, e, S, T, a3, U, cM, cN, a4, a5, V, a6, cO, cP, cQ int32
	var cR, cS, cT, cU, a7, h, a8, cV, cW, cX, W, X, Y, cY, a9, cZ int32
	var ba, Z, bb, bc, c0, c1, c2, c3, c4, c5, c6, c7, bd, c8, c9, da int32
	var i, r, aa, db, ab, ac, dc, ad, dd, ae, be, de, af, df, bf, ag int32
	var dg, ah, bg, ai, dh, di, bh, bi, bj, aj, dj, dk, dl, s, ak, dm int32
	var al, am, dn, an, do, dp, bk, dq, dr, ds, dt, du, dv, dw, bl, dx int32
	var b int32
	var f, g int64
	_, _, _, _ = bo, bQ, c0, dq
	bm = m.G0
	c = bm - 48
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if bn&1 != 0 {
		goto C
	}
	switch t - 1 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	case 3:
		goto F
	case 4:
		goto G
	case 34:
		goto h
	case 39:
		goto H
	case 40:
		goto i
	case 86:
		goto I
	case 105:
		goto J
	case 160, 172, 180:
		goto K
	case 177:
		goto L
	case 178, 183, 185:
		goto j
	case 179, 184, 188:
		goto M
	}
	bk = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(bk)
	dq = Fn3505(m, l0, l1)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto b
	}
	ds = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if ds != 0 {
		goto N
	}
	dw = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(dw)
	b = bk
a:
	m.G0 = c + 48
	return b
C:
	switch t - 101 {
	case 0, 78, 79, 83, 84, 85, 88:
		goto e
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 81, 82, 86, 87:
		goto k
	case 77:
		goto O
	case 80:
		goto P
	default:
	}
	ao = t - 31
	if 10 < uint32(ao) {
		goto k
	}
	if int32(1)<<(uint(ao)%32)&1553 != 0 {
		goto e
	}
k:
	ap = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(ap)
	bo = Fn3505(m, l0, l1)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if bq == 0 {
		goto Q
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if br == 0 {
		goto R
	}
S:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = 0
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bt)+144)) = 3
	b = 1
	goto a
Q:
	bJ = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(bJ)
	b = ap
	goto a
P:
	bH = Fn3513(m, l0, l1)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto b
	}
	b = bH
	goto a
T:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if y != 0 {
		goto U
	}
l:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	if C == 0 {
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(aw)))
	d = C - 1
	D = bz + C<<2 - 4
V:
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if d == 0 {
		goto W
	}
	bB = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if bB != 2 {
		goto m
	}
	ay = E
X:
	az = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	switch az - 89 {
	case 0:
		goto Y
	case 1, 2, 3, 4, 5, 6, 7, 9, 10, 11, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 93, 94, 98, 99:
		goto Z
	case 8:
		goto aa
	case 12:
		goto ab
	case 89:
		goto ac
	case 90, 95, 97:
		goto ad
	case 91, 96:
		goto ae
	case 92:
		goto af
	case 100:
		goto ag
	default:
	}
	switch az - 31 {
	case 0:
		goto ah
	default:
	case 4:
		goto ai
	case 10:
		goto aj
	}
Z:
	if d != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2608
c:
	b = 1
	goto a
e:
	av = 1
	Fn3467(m, l0, l1, av)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto b
	}
	b = av
	goto a
O:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	if u == 0 {
		goto o
	}
	bu = *(*int32)(unsafe.Add(a, uint32(aq)))
	v = bu + u<<2 - 4
	ar = u
ak:
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	as = *(*int32)(unsafe.Add(a, uint32(w)+12))
	at = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if base.B2i32(178 == at)&base.B2i32(as == 2) != 0 {
		x = w
		goto al
	}
	bv = Fn3350(m, at, as, 64)
	a = m.M
	if bv != 0 {
		goto o
	}
	au = ar - 1
	if au != 0 {
		v = v - 4
		ar = au
		goto ak
	}
o:
	x = 0
al:
	if x != 0 {
		goto T
	}
	goto e
b:
	return 0
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 16
	goto S
U:
	bx = *(*int32)(unsafe.Add(a, uint32(j)))
	z = bx + y<<2 - 4
	A = y
am:
	by = *(*int32)(unsafe.Add(a, uint32(z)))
	if x != by {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = A - 1
	goto l
ao:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = B
	goto l
an:
	B = A - 1
	if B != 0 {
		z = z - 4
		A = B
		goto am
	}
	goto ao
m:
	d = d - 1
	D = D - 4
	goto V
W:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ax != 0 {
		goto ap
	}
	F = E
aq:
	bA = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if bA == 2 {
		ay = F
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2608
	goto c
ap:
	F = ax
	goto aq
ab:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+128))
	if bG == 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2618
	goto c
Y:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2616
	goto c
ah:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2608
	goto c
aa:
	if d == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2615
	goto c
af:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aA = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if aA == 0 {
		goto as
	}
	bC = *(*int32)(unsafe.Add(a, uint32(G)))
	bD = *(*int32)(unsafe.Add(a, uint32(G)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(bC+bD*(aA-1))))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = bE
	goto c
ac:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2614
	goto c
aj:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2613
	goto c
ai:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2612
	goto c
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2611
	goto c
ag:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2610
	goto c
ae:
	if d == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2609
	goto c
as:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	goto c
ar:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2617
	goto c
f:
	Fn3467(m, l0, l1, 11)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto b
	}
	b = i
	goto a
p:
	bl = ae - 168
	if 28 < uint32(bl) {
		goto f
	}
	if int32(1)<<(uint(bl)%32)&272629761 != 0 {
		b = i
		goto a
	}
	goto f
D:
	do = Fn3505(m, l0, l1)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto b
	}
	b = do
	goto a
I:
	Fn3467(m, l0, l1, 0)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto b
	}
	af = 1
	df = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if df != 0 {
		b = af
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	if ag != 0 {
		goto at
	}
au:
	bj = 0
av:
	if bj != 0 {
		b = af
		goto a
	}
	aj = Fn3470(m, l0, l1, 2)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto b
	}
	if aj == 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aj
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if ak != 0 {
		goto ax
	}
q:
	b = af
	goto a
J:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if a7 != 0 {
		goto ay
	}
az:
	bc = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(bc)
	c0 = Fn3505(m, l0, l1)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto b
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if c2 != 0 {
		goto aA
	}
	c6 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(c6)
	b = bc
	goto a
K:
	cT = Fn3513(m, l0, l1)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto b
	}
	b = cT
	goto a
L:
	aW = 0
	Fn3467(m, l0, l1, aW)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	I = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	if I == 0 {
		goto r
	}
	cH = *(*int32)(unsafe.Add(a, uint32(aX)))
	J = cH + I<<2 - 4
	aY = I
aB:
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	aZ = *(*int32)(unsafe.Add(a, uint32(K)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if base.B2i32(178 == a0)&base.B2i32(aZ == 2) != 0 {
		L = K
		goto aC
	}
	cI = Fn3350(m, a0, aZ, 64)
	a = m.M
	if cI != 0 {
		goto r
	}
	a1 = aY - 1
	if a1 != 0 {
		J = J - 4
		aY = a1
		goto aB
	}
r:
	L = 0
aC:
	if L == 0 {
		goto aD
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	N = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if N != 0 {
		goto aE
	}
s:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	R = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	if R == 0 {
		goto d
	}
	cL = *(*int32)(unsafe.Add(a, uint32(a2)))
	e = R - 1
	S = cL + R<<2 - 4
aF:
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if e == 0 {
		goto aG
	}
	cN = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if cN != 2 {
		goto t
	}
	a4 = T
aH:
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	switch a5 - 89 {
	case 0:
		goto aI
	case 1, 2, 3, 4, 5, 6, 7, 9, 10, 11, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 93, 94, 98, 99:
		goto aJ
	case 8:
		goto aK
	case 12:
		goto aL
	case 89:
		goto aM
	case 90, 95, 97:
		goto aN
	case 91, 96:
		goto aO
	case 92:
		goto aP
	case 100:
		goto aQ
	default:
	}
	switch a5 - 31 {
	case 0:
		goto aR
	default:
	case 4:
		goto aS
	case 10:
		goto aT
	}
aJ:
	if e != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2608
d:
	b = aW
	goto a
M:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(c))) = g
aU:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cz = *(*int32)(unsafe.Add(a, uint32(p)))
	cA = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(cz+cA<<2-4)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	switch aU - 178 {
	case 0, 3:
		goto aV
	case 1, 2:
		goto v
	default:
	}
	if aU != 101 {
		goto v
	}
aV:
	cB = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	if cB == 2 {
		goto aW
	}
v:
	aV = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if aV == 0 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aV - 1
aX:
	goto aU
j:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cs = *(*int32)(unsafe.Add(a, uint32(o)))
	ct = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(cs+ct<<2-4)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	switch aR - 178 {
	case 0, 3:
		goto aY
	case 1, 2:
		goto w
	default:
	}
	if aR != 101 {
		goto w
	}
aY:
	cu = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	if cu == 2 {
		goto aZ
	}
w:
	aS = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if aS == 0 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aS - 1
a0:
	goto j
H:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(c))) = f
a1:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cl = *(*int32)(unsafe.Add(a, uint32(n)))
	cm = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(cl+cm<<2-4)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	switch aO - 178 {
	case 0, 3:
		goto a2
	case 1, 2:
		goto x
	default:
	}
	if aO != 101 {
		goto x
	}
a2:
	cn = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	if cn == 2 {
		goto a3
	}
x:
	aP = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if aP == 0 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aP - 1
a4:
	goto a1
i:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(l)))
	cf = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(ce+cf<<2-4)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	switch aL - 178 {
	case 0, 3:
		goto a5
	case 1, 2:
		goto y
	default:
	}
	if aL != 101 {
		goto y
	}
a5:
	cg = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	if cg == 2 {
		goto a6
	}
y:
	aM = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if aM == 0 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aM - 1
a7:
	goto i
h:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b2 = *(*int32)(unsafe.Add(a, uint32(k)))
	b3 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(b2+b3<<2-4)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	switch aH - 178 {
	case 0, 3:
		goto a8
	case 1, 2:
		goto z
	default:
	}
	if aH != 101 {
		goto z
	}
a8:
	b4 = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	if b4 == 2 {
		goto a9
	}
z:
	aI = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if aI == 0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aI - 1
ba:
	goto h
G:
	Fn3467(m, l0, l1, 30)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto b
	}
	b = 1
	goto a
F:
	bX = Fn3476(m, l0, l1, 0)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto b
	}
	if bX != 0 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(bZ)+8)) = 0
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b0)+144)) = 3
	b = 1
	goto a
E:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(aB)))
	bL = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	aC = 2
	aD = *(*int32)(unsafe.Add(a, uint32(bK+bL<<(uint(aC)%32)-4)))
	bM = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	if bM != aC {
		goto A
	}
	bN = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	aE = bN - 178
	if 11 < uint32(aE) {
		goto A
	}
	if int32(1)<<(uint(aE)%32)&2371 != 0 {
		H = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(H)
		bO = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		*(*int32)(unsafe.Add(a, uint32(bO)+8)) = H
		bP = *(*int32)(unsafe.Add(a, uint32(l0)+48))
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2628
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = bP
		b = H
		goto a
	}
A:
	aF = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(aF)
	bQ = Fn3505(m, l0, l1)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if bS == 0 {
		bW = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(bW)
		b = aF
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if bT == 0 {
		goto bc
	}
bd:
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(bU)+8)) = 0
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bV)+144)) = 3
	b = 1
	goto a
bc:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 16
	goto bd
bb:
	b = 1
	goto a
a9:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aJ = Fn2951(m, b5, 25538056)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = aJ
	if aJ != 0 {
		goto be
	}
	ca = Fn3470(m, l0, l1, 2)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto b
	}
	if ca == 0 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2612
	b = 1
	goto a
be:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if b7 == 0 {
		goto bg
	}
bh:
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b8)+8)) = 0
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b9)+144)) = 3
	b = 1
	goto a
bg:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 16
	goto bh
bf:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(cc)+8)) = 0
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(cd)+144)) = 3
	b = 1
	goto a
a6:
	ch = Fn3470(m, l0, l1, 2)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto b
	}
	if ch != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2613
		b = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(cj)+8)) = 0
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(ck)+144)) = 3
	b = 1
	goto a
a3:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 41
	co = Fn3470(m, l0, c, 2)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto b
	}
	if co != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2613
		b = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(cq)+8)) = 0
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(cr)+144)) = 3
	b = 1
	goto a
aZ:
	cv = Fn3470(m, l0, l1, 2)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto b
	}
	if cv != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2611
		b = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(cx)+8)) = 0
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(cy)+144)) = 3
	b = 1
	goto a
aW:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 179
	cC = Fn3470(m, l0, c, 2)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto b
	}
	if cC != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2611
		b = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(cE)+8)) = 0
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(cF)+144)) = 3
	b = 1
	goto a
aD:
	b = 1
	goto a
aE:
	cJ = *(*int32)(unsafe.Add(a, uint32(q)))
	O = cJ + N<<2 - 4
	P = N
bi:
	cK = *(*int32)(unsafe.Add(a, uint32(O)))
	if L != cK {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = P - 1
	goto s
bk:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = Q
	goto s
bj:
	Q = P - 1
	if Q != 0 {
		O = O - 4
		P = Q
		goto bi
	}
	goto bk
t:
	e = e - 1
	S = S - 4
	goto aF
aG:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if a3 != 0 {
		goto bl
	}
	U = T
bm:
	cM = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if cM == 2 {
		a4 = U
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2608
	goto d
bl:
	U = a3
	goto bm
aL:
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+128))
	if cS == 0 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2618
	goto d
aI:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2616
	goto d
aR:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2608
	goto d
aK:
	if e == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2615
	goto d
aP:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	a6 = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if a6 == 0 {
		goto bo
	}
	cO = *(*int32)(unsafe.Add(a, uint32(V)))
	cP = *(*int32)(unsafe.Add(a, uint32(V)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(cO+cP*(a6-1))))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = cQ
	goto d
aM:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2614
	goto d
aT:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2613
	goto d
aS:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2612
	goto d
aN:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2611
	goto d
aQ:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2610
	goto d
aO:
	if e == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2609
	goto d
bo:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	goto d
bn:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2617
	goto d
bp:
	Fn3467(m, l0, l1, 0)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto b
	}
	bd = Fn3470(m, l0, l1, 2)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto b
	}
	if bd == 0 {
		goto bq
	}
	i = 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if aa != 0 {
		goto br
	}
B:
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if dd&2 == 0 {
		b = i
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	switch ae - 18 {
	case 0, 5, 14, 22, 37:
		b = i
		goto a
	case 1, 2, 3, 4, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36:
		goto f
	default:
	}
	be = ae - 100
	if 24 < uint32(be) {
		goto p
	}
	if int32(1)<<(uint(be)%32)&16810081 == 0 {
		goto p
	}
	b = i
	goto a
ay:
	h = a7
bs:
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if a8 == 0 {
		goto g
	}
	cV = *(*int32)(unsafe.Add(a, uint32(a8)+28))
	if cV != 35 {
		goto g
	}
	cW = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if cW != 6 {
		goto g
	}
	cX = *(*int32)(unsafe.Add(a, uint32(h)+20))
	W = cX
	X = 8687520
	Y = 5
bt:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(cY)+uint32(_consts[4]))))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(cZ)+uint32(_consts[4]))))
	if a9 != ba {
		goto bu
	}
	Z = 1
	if Y != 0 {
		W = W + Z
		X = X + Z
		Y = Y - Z
		goto bt
	}
bu:
	if a9 == ba {
		goto bp
	}
g:
	bb = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if bb != 0 {
		h = bb
		goto bs
	}
	goto az
aA:
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if c3 == 0 {
		goto bv
	}
bw:
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c4)+8)) = 0
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c5)+144)) = 3
	b = 1
	goto a
bv:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 16
	goto bw
bq:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c9)+8)) = 0
	da = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(da)+144)) = 3
	b = 1
	goto a
br:
	db = *(*int32)(unsafe.Add(a, uint32(r)))
	ab = db + aa<<2 - 4
	ac = aa
bx:
	dc = *(*int32)(unsafe.Add(a, uint32(ab)))
	if bd != dc {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = ac - 1
	goto B
bz:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = ad
	goto B
by:
	ad = ac - 1
	if ad != 0 {
		ab = ab - 4
		ac = ad
		goto bx
	}
	goto bz
bA:
	bj = ai
	goto av
at:
	dg = *(*int32)(unsafe.Add(a, uint32(bf)))
	ah = dg + ag<<2 - 4
	bg = 1 - ag
bB:
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	dh = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if dh != 181 {
		goto bC
	}
	di = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if di == 2 {
		goto bA
	}
bC:
	bh = 1
	bi = bg + bh
	if bi != bh {
		ah = ah - 4
		bg = bi
		goto bB
	}
	goto au
aw:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(dk)+8)) = 0
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(dl)+144)) = 3
	b = 1
	goto a
ax:
	dm = *(*int32)(unsafe.Add(a, uint32(s)))
	al = dm + ak<<2 - 4
	am = ak
bD:
	dn = *(*int32)(unsafe.Add(a, uint32(al)))
	if aj != dn {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = am - 1
	goto q
bF:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = an
	goto q
bE:
	an = am - 1
	if an != 0 {
		al = al - 4
		am = an
		goto bD
	}
	goto bF
N:
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if dt == 0 {
		goto bG
	}
bH:
	du = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(du)+8)) = 0
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(dv)+144)) = 3
	b = 1
	goto a
bG:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 16
	goto bH
}
func Fn4149(m *base.Module, l0 int32) {
	a := m.M
	var K, b, L, i, N, j, O, k, P, Q, l, R, n, S, o, T int32
	var U, p, V, W, q, X, Y, Z, r, s, aa, ab, ac, ad, t, u int32
	var ae, af, g, ag, ah, ai, aj, ak, al, am, an, ao, v, w, ap, aq int32
	var ar, x, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, c, aN, aO, aP, aQ, aR, aS, y, aT int32
	var aU, aV, aW, aX, aY, h, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo int32
	var bp, bq, br, z, bs, bt, d, bu, bv, A, bw, B, bx, by, C, bz int32
	var e, bA, bB, D, bC, E, bD, bE, bF, F, bG, f, bH, bI, G, bJ int32
	var H, bK, bL, bM, bN int32
	var bO, I, J int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = am, as, aA, aF, aK, aQ, aV, a0, a5, ba, bf, bk, bp
	K = m.G0
	b = K - 688
	m.G0 = b
	Fn7596(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = 8761212
	i = 8759226
	N = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	if N&1 != 0 {
		goto f
	}
	j = 8928129
g:
	O = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	if O != 0 {
		goto h
	}
	k = j
i:
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = k
	Fn7598(m, 2, b+640)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = 8655893
	Q = *(*int32)(unsafe.Add(a, _consts[7]))
	if Q != 0 {
		goto j
	}
	l = 8928129
k:
	R = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	if R&1 != 0 {
		goto l
	}
	n = 8928129
m:
	S = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if S != 0 {
		goto n
	}
	o = 8928129
o:
	*(*int32)(unsafe.Add(a, uint32(b)+628)) = o
	Fn7598(m, 2, b+624)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = 8843043
	U = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	if U != 0 {
		goto p
	}
	p = 8928780
q:
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = p
	Fn7598(m, 2, b+608)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = 8843032
	W = *(*int32)(unsafe.Add(a, _consts[10]))
	if W != 0 {
		goto r
	}
	q = 8928129
s:
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = q
	Fn7598(m, 2, b+592)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = 8839235
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = 9026715
	Fn7598(m, 2, b+576)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	if Z == 1 {
		goto t
	}
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if ad != 1 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[11]))
	u = 0
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	if base.B2i32(t == u)&base.B2i32(ae == 1) == u {
		goto u
	}
	g = Fn9954(m, 9203855, 12)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = 9085515
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = 8623906
	Fn7598(m, 2, b+544)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = 8714161
	Fn7598(m, 2, b+528)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, _consts[13]))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = al
	am = Fn9111(m, b+656, 32, 8433155, b+512)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = 8507283
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = b + 656
	Fn7598(m, 2, b+496)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[13]))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ap = *(*int32)(unsafe.Add(a, _consts[14]))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+16)))
	if aq != 0 {
		goto v
	}
	ar = *(*int32)(unsafe.Add(a, uint32(v)+8))
	x = w - ar
w:
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = x
	as = Fn9111(m, b+656, 32, 8433155, b+480)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = 8543472
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = b + 656
	Fn7598(m, 2, b+464)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, _consts[15]))
	aw = *(*int32)(unsafe.Add(a, _consts[14]))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	ay = *(*int32)(unsafe.Add(a, _consts[14]))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = av - (ax + az)
	aA = Fn9111(m, b+656, 32, 8961680, b+448)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = 8397502
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = b + 656
	Fn7598(m, 2, b+432)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, _consts[14]))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = aE
	aF = Fn9111(m, b+656, 32, 8428588, b+416)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = 8397459
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = b + 656
	Fn7598(m, 2, b+400)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, _consts[14]))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = aJ
	aK = Fn9111(m, b+656, 32, 8428588, b+384)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = 8397471
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = b + 656
	Fn7598(m, 2, b+368)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[13]))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if aN == 0 {
		h = c
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if aO == 0 {
		h = c
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = aP - c - 144
	aQ = Fn9111(m, b+656, 32, 8428588, b+352)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = 8397485
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = b + 656
	Fn7598(m, 2, b+336)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, _consts[13]))
	aT = *(*int32)(unsafe.Add(a, uint32(y)+136))
	aU = *(*int32)(unsafe.Add(a, uint32(y)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = aT - aU
	aV = Fn9111(m, b+656, 32, 8428588, b+320)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 8397442
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = b + 656
	Fn7598(m, 2, b+304)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, _consts[13]))
	h = aY
e:
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = aZ
	a0 = Fn9111(m, b+656, 32, 8433155, b+288)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 8501899
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = b + 656
	Fn7598(m, 2, b+272)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[13]))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = a4
	a5 = Fn9111(m, b+656, 32, 8433155, b+256)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 8496658
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = b + 656
	Fn7598(m, 2, b+240)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[13]))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = a9
	ba = Fn9111(m, b+656, 32, 8433155, b+224)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 8496395
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = b + 656
	Fn7598(m, 2, b+208)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, _consts[13]))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = be
	bf = Fn9111(m, b+656, 32, 8433155, b+192)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 8501671
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = b + 656
	Fn7598(m, 2, b+176)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, _consts[13]))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bj
	bk = Fn9111(m, b+656, 32, 8433155, b+160)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 8501636
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b + 656
	Fn7598(m, 2, b+144)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, _consts[13]))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bo
	bp = Fn9111(m, b+656, 32, 8433155, b+128)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 8501655
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b + 656
	Fn7598(m, 2, b+112)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	bs = *(*int32)(unsafe.Add(a, uint32(z)+12))
	bt = *(*int32)(unsafe.Add(a, _consts[13]))
	bO = *(*int64)(unsafe.Add(a, uint32(bt)+56))
	d = Fn121(m, z+16, bs, bO, 1)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 8820139
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d + 16
	Fn7598(m, 2, b+96)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if A&64 != 0 {
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	B = bw - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto d
	}
	if A&128 != 0 {
		goto x
	}
	Fn9438(m, d)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
d:
	by = *(*int32)(unsafe.Add(a, _consts[13]))
	I = *(*int64)(unsafe.Add(a, uint32(by)+64))
	if I != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 8817096
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 8820097
	Fn7598(m, 2, b - -64)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
c:
	bF = *(*int32)(unsafe.Add(a, _consts[13]))
	J = *(*int64)(unsafe.Add(a, uint32(bF)+72))
	if J != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 8817096
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8820115
	Fn7598(m, 2, b+32)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
b:
	Fn7599(m)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	Fn9028(m, l0)
	a = m.M
	bN = m.ExcPending
	if bN == 0 {
		m.G0 = b + 688
		return
	}
a:
	return
f:
	j = i
	goto g
h:
	k = i
	goto i
j:
	l = 8928780
	goto k
l:
	n = l
	goto m
n:
	o = n
	goto o
p:
	p = 8928129
	goto q
r:
	q = 8928780
	goto s
t:
	r = *(*int32)(unsafe.Add(a, _consts[11]))
	s = 0
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	if base.B2i32(r == s)&base.B2i32(aa == 1) == s {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9085515
	*(*int32)(unsafe.Add(a, uint32(b))) = 8623906
	Fn7598(m, 2, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8927585
	Fn7598(m, 2, b+16)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = 8927585
	Fn7598(m, 2, b+560)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
v:
	x = w
	goto w
x:
	Fn27978(m, d)
	a = m.M
	goto d
y:
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	bz = *(*int32)(unsafe.Add(a, uint32(C)+12))
	e = Fn121(m, C+16, bz, I, 1)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 8820097
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e + 16
	Fn7598(m, 2, b+80)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if D&64 != 0 {
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(e)))
	E = bC - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto c
	}
	if D&128 != 0 {
		goto B
	}
	Fn9438(m, e)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto c
B:
	Fn27978(m, e)
	a = m.M
	goto c
z:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	bG = *(*int32)(unsafe.Add(a, uint32(F)+12))
	f = Fn121(m, F+16, bG, J, 1)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8820115
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f + 16
	Fn7598(m, 2, b+48)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if G&64 != 0 {
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(f)))
	H = bJ - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	if H != 0 {
		goto b
	}
	if G&128 != 0 {
		goto C
	}
	Fn9438(m, f)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto b
C:
	Fn27978(m, f)
	a = m.M
	goto b
}
func Fn8058(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aP, i, ae, j, af, J, D, ag, ah, H, K, ai, aj int32
	var ak, al, aQ, am, an, ao, ap, aq, ar, as, at, L, N, O, P, Q int64
	var R, S, T, k, b, c, d, e, f, g, h, l, n, o, p, q int64
	var r, s, t, u, v, w, x, y, z, A, aR, aS, U, V, E, W int64
	var I, X, F, Y, au, Z, B, aa, av, ab, C, ac, G, ad, aT, aU int64
	var aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int64
	var aM, aN, aO int64
	aP = m.G0
	i = aP - 640
	m.G0 = i
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+64))
	al = ak + base.I64_extend_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(l2)+64)) = al
	ae = int32(uint32(l1) >> 3)
	if uint64(al) < uint64(ak) {
		aQ = *(*int64)(unsafe.Add(a, uint32(l2)+72))
		*(*int64)(unsafe.Add(a, uint32(l2)+72)) = aQ + 1
	} else {
	}
	am = *(*int64)(unsafe.Add(a, uint32(l2)+56))
	an = *(*int64)(unsafe.Add(a, uint32(l2)+48))
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+40))
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+32))
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	if ae != 0 {
		j = l0
		L = am
		N = an
		O = ao
		P = ap
		Q = aq
		R = ar
		S = as
		T = at
		af = ae
		for {
			k = *(*int64)(unsafe.Add(a, uint32(j)))
			b = 56
			c = 65280
			d = 40
			e = 16711680
			f = 24
			g = 4278190080
			h = 8
			*(*int64)(unsafe.Add(a, uint32(i))) = k<<(uint(b)%64) | k&c<<(uint(d)%64) | (k&e<<(uint(f)%64) | k&g<<(uint(h)%64)) | (int64(uint64(k)>>(uint(h)%64))&g | int64(uint64(k)>>(uint(f)%64))&e | (int64(uint64(k)>>(uint(d)%64))&c | int64(uint64(k)>>(uint(b)%64))))
			l = *(*int64)(unsafe.Add(a, uint32(j)+8))
			*(*int64)(unsafe.Add(a, uint32(i)+8)) = l<<(uint(b)%64) | l&c<<(uint(d)%64) | (l&e<<(uint(f)%64) | l&g<<(uint(h)%64)) | (int64(uint64(l)>>(uint(h)%64))&g | int64(uint64(l)>>(uint(f)%64))&e | (int64(uint64(l)>>(uint(d)%64))&c | int64(uint64(l)>>(uint(b)%64))))
			n = *(*int64)(unsafe.Add(a, uint32(j)+16))
			*(*int64)(unsafe.Add(a, uint32(i)+16)) = n<<(uint(b)%64) | n&c<<(uint(d)%64) | (n&e<<(uint(f)%64) | n&g<<(uint(h)%64)) | (int64(uint64(n)>>(uint(h)%64))&g | int64(uint64(n)>>(uint(f)%64))&e | (int64(uint64(n)>>(uint(d)%64))&c | int64(uint64(n)>>(uint(b)%64))))
			o = *(*int64)(unsafe.Add(a, uint32(j)+24))
			*(*int64)(unsafe.Add(a, uint32(i)+24)) = o<<(uint(b)%64) | o&c<<(uint(d)%64) | (o&e<<(uint(f)%64) | o&g<<(uint(h)%64)) | (int64(uint64(o)>>(uint(h)%64))&g | int64(uint64(o)>>(uint(f)%64))&e | (int64(uint64(o)>>(uint(d)%64))&c | int64(uint64(o)>>(uint(b)%64))))
			p = *(*int64)(unsafe.Add(a, uint32(j)+32))
			*(*int64)(unsafe.Add(a, uint32(i)+32)) = p<<(uint(b)%64) | p&c<<(uint(d)%64) | (p&e<<(uint(f)%64) | p&g<<(uint(h)%64)) | (int64(uint64(p)>>(uint(h)%64))&g | int64(uint64(p)>>(uint(f)%64))&e | (int64(uint64(p)>>(uint(d)%64))&c | int64(uint64(p)>>(uint(b)%64))))
			q = *(*int64)(unsafe.Add(a, uint32(j)+40))
			*(*int64)(unsafe.Add(a, uint32(i)+40)) = q<<(uint(b)%64) | q&c<<(uint(d)%64) | (q&e<<(uint(f)%64) | q&g<<(uint(h)%64)) | (int64(uint64(q)>>(uint(h)%64))&g | int64(uint64(q)>>(uint(f)%64))&e | (int64(uint64(q)>>(uint(d)%64))&c | int64(uint64(q)>>(uint(b)%64))))
			r = *(*int64)(unsafe.Add(a, uint32(j)+48))
			*(*int64)(unsafe.Add(a, uint32(i)+48)) = r<<(uint(b)%64) | r&c<<(uint(d)%64) | (r&e<<(uint(f)%64) | r&g<<(uint(h)%64)) | (int64(uint64(r)>>(uint(h)%64))&g | int64(uint64(r)>>(uint(f)%64))&e | (int64(uint64(r)>>(uint(d)%64))&c | int64(uint64(r)>>(uint(b)%64))))
			s = *(*int64)(unsafe.Add(a, uint32(j)+56))
			*(*int64)(unsafe.Add(a, uint32(i)+56)) = s<<(uint(b)%64) | s&c<<(uint(d)%64) | (s&e<<(uint(f)%64) | s&g<<(uint(h)%64)) | (int64(uint64(s)>>(uint(h)%64))&g | int64(uint64(s)>>(uint(f)%64))&e | (int64(uint64(s)>>(uint(d)%64))&c | int64(uint64(s)>>(uint(b)%64))))
			t = *(*int64)(unsafe.Add(a, uint32(j)+64))
			*(*int64)(unsafe.Add(a, uint32(i)+64)) = t<<(uint(b)%64) | t&c<<(uint(d)%64) | (t&e<<(uint(f)%64) | t&g<<(uint(h)%64)) | (int64(uint64(t)>>(uint(h)%64))&g | int64(uint64(t)>>(uint(f)%64))&e | (int64(uint64(t)>>(uint(d)%64))&c | int64(uint64(t)>>(uint(b)%64))))
			u = *(*int64)(unsafe.Add(a, uint32(j)+72))
			*(*int64)(unsafe.Add(a, uint32(i)+72)) = u<<(uint(b)%64) | u&c<<(uint(d)%64) | (u&e<<(uint(f)%64) | u&g<<(uint(h)%64)) | (int64(uint64(u)>>(uint(h)%64))&g | int64(uint64(u)>>(uint(f)%64))&e | (int64(uint64(u)>>(uint(d)%64))&c | int64(uint64(u)>>(uint(b)%64))))
			v = *(*int64)(unsafe.Add(a, uint32(j)+80))
			*(*int64)(unsafe.Add(a, uint32(i)+80)) = v<<(uint(b)%64) | v&c<<(uint(d)%64) | (v&e<<(uint(f)%64) | v&g<<(uint(h)%64)) | (int64(uint64(v)>>(uint(h)%64))&g | int64(uint64(v)>>(uint(f)%64))&e | (int64(uint64(v)>>(uint(d)%64))&c | int64(uint64(v)>>(uint(b)%64))))
			w = *(*int64)(unsafe.Add(a, uint32(j)+88))
			*(*int64)(unsafe.Add(a, uint32(i)+88)) = w<<(uint(b)%64) | w&c<<(uint(d)%64) | (w&e<<(uint(f)%64) | w&g<<(uint(h)%64)) | (int64(uint64(w)>>(uint(h)%64))&g | int64(uint64(w)>>(uint(f)%64))&e | (int64(uint64(w)>>(uint(d)%64))&c | int64(uint64(w)>>(uint(b)%64))))
			x = *(*int64)(unsafe.Add(a, uint32(j)+96))
			*(*int64)(unsafe.Add(a, uint32(i)+96)) = x<<(uint(b)%64) | x&c<<(uint(d)%64) | (x&e<<(uint(f)%64) | x&g<<(uint(h)%64)) | (int64(uint64(x)>>(uint(h)%64))&g | int64(uint64(x)>>(uint(f)%64))&e | (int64(uint64(x)>>(uint(d)%64))&c | int64(uint64(x)>>(uint(b)%64))))
			y = *(*int64)(unsafe.Add(a, uint32(j)+104))
			*(*int64)(unsafe.Add(a, uint32(i)+104)) = y<<(uint(b)%64) | y&c<<(uint(d)%64) | (y&e<<(uint(f)%64) | y&g<<(uint(h)%64)) | (int64(uint64(y)>>(uint(h)%64))&g | int64(uint64(y)>>(uint(f)%64))&e | (int64(uint64(y)>>(uint(d)%64))&c | int64(uint64(y)>>(uint(b)%64))))
			z = *(*int64)(unsafe.Add(a, uint32(j)+112))
			*(*int64)(unsafe.Add(a, uint32(i)+112)) = z<<(uint(b)%64) | z&c<<(uint(d)%64) | (z&e<<(uint(f)%64) | z&g<<(uint(h)%64)) | (int64(uint64(z)>>(uint(h)%64))&g | int64(uint64(z)>>(uint(f)%64))&e | (int64(uint64(z)>>(uint(d)%64))&c | int64(uint64(z)>>(uint(b)%64))))
			A = *(*int64)(unsafe.Add(a, uint32(j)+120))
			*(*int64)(unsafe.Add(a, uint32(i)+120)) = A<<(uint(b)%64) | A&c<<(uint(d)%64) | (A&e<<(uint(f)%64) | A&g<<(uint(h)%64)) | (int64(uint64(A)>>(uint(h)%64))&g | int64(uint64(A)>>(uint(f)%64))&e | (int64(uint64(A)>>(uint(d)%64))&c | int64(uint64(A)>>(uint(b)%64))))
			J = 0
			for {
				D = i + J
				aR = *(*int64)(unsafe.Add(a, uint32(D)))
				aS = *(*int64)(unsafe.Add(a, uint32(D+72)))
				U = *(*int64)(unsafe.Add(a, uint32(D+112)))
				ag = 8
				V = *(*int64)(unsafe.Add(a, uint32(D+ag)))
				*(*int64)(unsafe.Add(a, uint32(D+128))) = aR + (aS + (base.I64_rotl(U, int64(45)) ^ base.I64_rotl(U, int64(3)) ^ int64(uint64(U)>>6))) + (base.I64_rotl(V, int64(63)) ^ base.I64_rotl(V, int64(56)) ^ int64(uint64(V)>>7))
				ah = J + ag
				if ah != 512 {
					J = ah
					continue
				}
				break
				break
			}
			K = 0
			W = S
			X = O
			Y = R
			Z = Q
			aa = P
			ab = L
			ac = T
			ad = N
			H = K
			E = W
			I = X
			F = Y
			au = Z
			B = aa
			av = ab
			C = ac
			G = ad
			for {
				aT = *(*int64)(unsafe.Add(a, uint32(H+i)))
				aU = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[16])))
				aw = aT + (aU + (av + (G ^ (G^I)&B) + (base.I64_rotl(B, int64(50)) ^ base.I64_rotl(B, int64(46)) ^ base.I64_rotl(B, int64(23)))))
				ax = aw + (base.I64_rotl(C, int64(36)) ^ base.I64_rotl(C, int64(30)) ^ base.I64_rotl(C, int64(25)) + (C&(E^F) ^ E&F))
				ay = aw + au
				ai = H + 8
				if ai != 640 {
					K = ai
					W = C
					X = B
					Y = E
					Z = F
					aa = ay
					ab = G
					ac = ax
					ad = I
					H = K
					E = W
					I = X
					F = Y
					au = Z
					B = aa
					av = ab
					C = ac
					G = ad
					continue
				}
				break
				break
			}
			az = L + G
			aA = N + I
			aB = B + O
			aC = ay + P
			aD = F + Q
			aE = E + R
			aF = C + S
			aG = T + ax
			aj = af - 16
			if aj != 0 {
				j = j + 128
				L = az
				N = aA
				O = aB
				P = aC
				Q = aD
				R = aE
				S = aF
				T = aG
				af = aj
				continue
			}
			break
			break
		}
		aH = az
		aI = aA
		aJ = aB
		aK = aC
		aL = aD
		aM = aE
		aN = aF
		aO = aG
	} else {
		aH = am
		aI = an
		aJ = ao
		aK = ap
		aL = aq
		aM = ar
		aN = as
		aO = at
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+56)) = aH
	*(*int64)(unsafe.Add(a, uint32(l2)+48)) = aI
	*(*int64)(unsafe.Add(a, uint32(l2)+40)) = aJ
	*(*int64)(unsafe.Add(a, uint32(l2)+32)) = aK
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = aL
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = aM
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aN
	*(*int64)(unsafe.Add(a, uint32(l2))) = aO
	m.G0 = i + 640
	return
}
func Fn8299(m *base.Module, l0 int32) {
	a := m.M
	var P, aR, aS, aT, aU, b, aV, Q, aW, R, S, aX, T, U, aY, aZ int32
	var B, V, W, X, C, D, A, a0, y, a1, a2, Y, a3, a4, z, Z int32
	var a5, aa, a6, E, a7, c, a8, ab, a9, ba, bb, bc, d, bd, ac, be int32
	var bf, bg, ad, F, bh, e, bi, ae, bj, bk, bl, bm, f, bn, af, bo int32
	var bp, bq, ag, G, br, g, bs, ah, bt, bu, bv, bw, h, bx, ai, by int32
	var bz, bA, aj, H, bB, i, bC, ak, bD, bE, bF, bG, j, bH, al, bI int32
	var bJ, bK, am, I, bL, k, bM, an, bN, bO, bP, bQ, l, bR, ao, bS int32
	var bT, bU, ap, J, bV, n, bW, aq, bX, bY, bZ, b0, o, b1, ar, b2 int32
	var b3, b4, as, K, b5, p, b6, at, b7, b8, b9, ca, q, cb, au, cc int32
	var cd, ce, av, L, cf, r, cg, aw, ch, ci, cj, ck, s, cl, ax, cm int32
	var cn, co, ay, N, cp, t, cq, az, cr, cs, ct, cu, u, cv, aA, cw int32
	var cx, cy, aB, O, cz, v, cA, aC, cB, cC, cD, cE, w, cF, aD, cG int32
	var cH, cI, aE, aF, cJ, x, cK, aG, cL, cM, cN, cO, cP, cQ int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int64
	P = 0
	aR = m.G0
	m.G0 = aR - 32
	aS = m.G0
	if aS < P {
		goto z
	}
	Fn11796(m, l0-48)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	Fn11796(m, l0+-64)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0-280)))
	if b != 0 {
		goto A
	}
B:
	B = l0 - 16
	V = *(*int32)(unsafe.Add(a, uint32(B)))
	if V != 0 {
		goto C
	}
D:
	E = l0 - 268
	a7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if a7 != 0 {
		goto E
	}
F:
	F = l0 - 248
	bh = *(*int32)(unsafe.Add(a, uint32(F)))
	if bh != 0 {
		goto G
	}
H:
	G = l0 - 228
	br = *(*int32)(unsafe.Add(a, uint32(G)))
	if br != 0 {
		goto I
	}
J:
	H = l0 - 208
	bB = *(*int32)(unsafe.Add(a, uint32(H)))
	if bB != 0 {
		goto K
	}
L:
	I = l0 - 188
	bL = *(*int32)(unsafe.Add(a, uint32(I)))
	if bL != 0 {
		goto M
	}
N:
	J = l0 - 168
	bV = *(*int32)(unsafe.Add(a, uint32(J)))
	if bV != 0 {
		goto O
	}
P:
	K = l0 - 148
	b5 = *(*int32)(unsafe.Add(a, uint32(K)))
	if b5 != 0 {
		goto Q
	}
R:
	L = l0 - 128
	cf = *(*int32)(unsafe.Add(a, uint32(L)))
	if cf != 0 {
		goto S
	}
T:
	N = l0 - 108
	cp = *(*int32)(unsafe.Add(a, uint32(N)))
	if cp != 0 {
		goto U
	}
V:
	O = l0 - 88
	cz = *(*int32)(unsafe.Add(a, uint32(O)))
	if cz != 0 {
		goto W
	}
X:
	aF = *(*int32)(unsafe.Add(a, uint32(l0-4)))
	if aF != 0 {
		goto Y
	}
Z:
	x = *(*int32)(unsafe.Add(a, uint32(l0-272)))
	if x == 0 {
		goto w
	}
	cK = *(*int32)(unsafe.Add(a, uint32(x)))
	aG = cK - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = aG
	if aG == 0 {
		goto aa
	}
	cN = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if cN&-1008 != 0 {
		goto w
	}
	Fn11207(m, x)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
w:
	Fn11595(m, l0)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
x:
	cQ = m.G0
	m.G0 = cQ + 32
	return
z:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
A:
	aV = *(*int32)(unsafe.Add(a, uint32(b)))
	if aV == 0 {
		goto y
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if Q == 0 {
		goto y
	}
	Fn9438(m, Q)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
y:
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	S = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if S != 0 {
		goto ab
	}
	U = R
ac:
	Fn12355(m, U)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	Fn9438(m, b)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto B
ab:
	Fn12417(m, S)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = 0
	U = T
	goto ac
C:
	W = l0 - 32
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 0 < X {
		goto ad
	}
	aa = V
ae:
	Fn9438(m, aa)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto D
ad:
	C = P
	D = 0
	A = X
af:
	a0 = *(*int32)(unsafe.Add(a, uint32(B)))
	y = *(*int32)(unsafe.Add(a, uint32(a0+C)))
	if y == 0 {
		z = A
		goto b
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if a1&64 != 0 {
		z = A
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(y)))
	Y = a2 - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = Y
	if Y != 0 {
		z = A
		goto b
	}
	Fn9438(m, y)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(W)))
	z = a4
b:
	Z = D + 1
	if Z < z {
		goto ag
	}
ah:
	a5 = *(*int32)(unsafe.Add(a, uint32(B)))
	aa = a5
	goto ae
ag:
	if uint32(D) < 254 {
		C = C + 4
		D = Z
		A = z
		goto af
	}
	goto ah
E:
	c = *(*int32)(unsafe.Add(a, uint32(l0-256)))
	if c == 0 {
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	ab = a8 - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab == 0 {
		goto ai
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ba&-1008 != 0 {
		goto c
	}
	Fn11207(m, c)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
c:
	Fn9622(m, E)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0-252)))
	if d == 0 {
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	ac = bd - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac == 0 {
		goto aj
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bf&-1008 != 0 {
		goto d
	}
	Fn11207(m, d)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	ad = l0 - 264
	aH = 0
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = aH
	*(*int64)(unsafe.Add(a, uint32(ad))) = aH
	goto F
ai:
	Fn11591(m, c)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto c
aj:
	Fn11591(m, d)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto d
G:
	e = *(*int32)(unsafe.Add(a, uint32(l0-236)))
	if e == 0 {
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	ae = bi - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae == 0 {
		goto ak
	}
	bk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bk&-1008 != 0 {
		goto e
	}
	Fn11207(m, e)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
e:
	Fn9622(m, F)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0-232)))
	if f == 0 {
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(f)))
	af = bn - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af == 0 {
		goto al
	}
	bp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bp&-1008 != 0 {
		goto f
	}
	Fn11207(m, f)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	ag = l0 - 244
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = aI
	*(*int64)(unsafe.Add(a, uint32(ag))) = aI
	goto H
ak:
	Fn11591(m, e)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto e
al:
	Fn11591(m, f)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto f
I:
	g = *(*int32)(unsafe.Add(a, uint32(l0-216)))
	if g == 0 {
		goto g
	}
	bs = *(*int32)(unsafe.Add(a, uint32(g)))
	ah = bs - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = ah
	if ah == 0 {
		goto am
	}
	bu = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bu&-1008 != 0 {
		goto g
	}
	Fn11207(m, g)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
g:
	Fn9622(m, G)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0-212)))
	if h == 0 {
		goto h
	}
	bx = *(*int32)(unsafe.Add(a, uint32(h)))
	ai = bx - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = ai
	if ai == 0 {
		goto an
	}
	bz = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bz&-1008 != 0 {
		goto h
	}
	Fn11207(m, h)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
	aj = l0 - 224
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = aJ
	*(*int64)(unsafe.Add(a, uint32(aj))) = aJ
	goto J
am:
	Fn11591(m, g)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto g
an:
	Fn11591(m, h)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto h
K:
	i = *(*int32)(unsafe.Add(a, uint32(l0-196)))
	if i == 0 {
		goto i
	}
	bC = *(*int32)(unsafe.Add(a, uint32(i)))
	ak = bC - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = ak
	if ak == 0 {
		goto ao
	}
	bE = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bE&-1008 != 0 {
		goto i
	}
	Fn11207(m, i)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
i:
	Fn9622(m, H)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0-192)))
	if j == 0 {
		goto j
	}
	bH = *(*int32)(unsafe.Add(a, uint32(j)))
	al = bH - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = al
	if al == 0 {
		goto ap
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bJ&-1008 != 0 {
		goto j
	}
	Fn11207(m, j)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	am = l0 - 204
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(am)+8)) = aK
	*(*int64)(unsafe.Add(a, uint32(am))) = aK
	goto L
ao:
	Fn11591(m, i)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto i
ap:
	Fn11591(m, j)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto j
M:
	k = *(*int32)(unsafe.Add(a, uint32(l0-176)))
	if k == 0 {
		goto k
	}
	bM = *(*int32)(unsafe.Add(a, uint32(k)))
	an = bM - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = an
	if an == 0 {
		goto aq
	}
	bO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bO&-1008 != 0 {
		goto k
	}
	Fn11207(m, k)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
k:
	Fn9622(m, I)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0-172)))
	if l == 0 {
		goto l
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l)))
	ao = bR - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	if ao == 0 {
		goto ar
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bT&-1008 != 0 {
		goto l
	}
	Fn11207(m, l)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
l:
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	ap = l0 - 184
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(ap)+8)) = aL
	*(*int64)(unsafe.Add(a, uint32(ap))) = aL
	goto N
aq:
	Fn11591(m, k)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto k
ar:
	Fn11591(m, l)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto l
O:
	n = *(*int32)(unsafe.Add(a, uint32(l0-156)))
	if n == 0 {
		goto m
	}
	bW = *(*int32)(unsafe.Add(a, uint32(n)))
	aq = bW - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = aq
	if aq == 0 {
		goto as
	}
	bY = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if bY&-1008 != 0 {
		goto m
	}
	Fn11207(m, n)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
m:
	Fn9622(m, J)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0-152)))
	if o == 0 {
		goto n
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(o)))
	ar = b1 - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = ar
	if ar == 0 {
		goto at
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if b3&-1008 != 0 {
		goto n
	}
	Fn11207(m, o)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
n:
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
	as = l0 - 164
	aM = 0
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = aM
	*(*int64)(unsafe.Add(a, uint32(as))) = aM
	goto P
as:
	Fn11591(m, n)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto m
at:
	Fn11591(m, o)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto n
Q:
	p = *(*int32)(unsafe.Add(a, uint32(l0-136)))
	if p == 0 {
		goto o
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(p)))
	at = b6 - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = at
	if at == 0 {
		goto au
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if b8&-1008 != 0 {
		goto o
	}
	Fn11207(m, p)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
o:
	Fn9622(m, K)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0-132)))
	if q == 0 {
		goto p
	}
	cb = *(*int32)(unsafe.Add(a, uint32(q)))
	au = cb - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = au
	if au == 0 {
		goto av
	}
	cd = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if cd&-1008 != 0 {
		goto p
	}
	Fn11207(m, q)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
p:
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	av = l0 - 144
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = aN
	*(*int64)(unsafe.Add(a, uint32(av))) = aN
	goto R
au:
	Fn11591(m, p)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto o
av:
	Fn11591(m, q)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto p
S:
	r = *(*int32)(unsafe.Add(a, uint32(l0-116)))
	if r == 0 {
		goto q
	}
	cg = *(*int32)(unsafe.Add(a, uint32(r)))
	aw = cg - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = aw
	if aw == 0 {
		goto aw
	}
	ci = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if ci&-1008 != 0 {
		goto q
	}
	Fn11207(m, r)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
q:
	Fn9622(m, L)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0-112)))
	if s == 0 {
		goto r
	}
	cl = *(*int32)(unsafe.Add(a, uint32(s)))
	ax = cl - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = ax
	if ax == 0 {
		goto ax
	}
	cn = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if cn&-1008 != 0 {
		goto r
	}
	Fn11207(m, s)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
r:
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	ay = l0 - 124
	aO = 0
	*(*int64)(unsafe.Add(a, uint32(ay)+8)) = aO
	*(*int64)(unsafe.Add(a, uint32(ay))) = aO
	goto T
aw:
	Fn11591(m, r)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto q
ax:
	Fn11591(m, s)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto r
U:
	t = *(*int32)(unsafe.Add(a, uint32(l0-96)))
	if t == 0 {
		goto s
	}
	cq = *(*int32)(unsafe.Add(a, uint32(t)))
	az = cq - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = az
	if az == 0 {
		goto ay
	}
	cs = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if cs&-1008 != 0 {
		goto s
	}
	Fn11207(m, t)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
s:
	Fn9622(m, N)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0-92)))
	if u == 0 {
		goto t
	}
	cv = *(*int32)(unsafe.Add(a, uint32(u)))
	aA = cv - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = aA
	if aA == 0 {
		goto az
	}
	cx = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if cx&-1008 != 0 {
		goto t
	}
	Fn11207(m, u)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
t:
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	aB = l0 - 104
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(aB)+8)) = aP
	*(*int64)(unsafe.Add(a, uint32(aB))) = aP
	goto V
ay:
	Fn11591(m, t)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto s
az:
	Fn11591(m, u)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto t
W:
	v = *(*int32)(unsafe.Add(a, uint32(l0-76)))
	if v == 0 {
		goto u
	}
	cA = *(*int32)(unsafe.Add(a, uint32(v)))
	aC = cA - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = aC
	if aC == 0 {
		goto aA
	}
	cC = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if cC&-1008 != 0 {
		goto u
	}
	Fn11207(m, v)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
u:
	Fn9622(m, O)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0-72)))
	if w == 0 {
		goto v
	}
	cF = *(*int32)(unsafe.Add(a, uint32(w)))
	aD = cF - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = aD
	if aD == 0 {
		goto aB
	}
	cH = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if cH&-1008 != 0 {
		goto v
	}
	Fn11207(m, w)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
v:
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	aE = l0 - 84
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(aE)+8)) = aQ
	*(*int64)(unsafe.Add(a, uint32(aE))) = aQ
	goto X
aA:
	Fn11591(m, v)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto u
aB:
	Fn11591(m, w)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	goto v
Y:
	Fn9438(m, aF)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto Z
aa:
	Fn11591(m, x)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	Fn11595(m, l0)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto x
	goto x
}
func Fn10921(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, bE, t, L, N, u, p, b, bF, bG, O, bH, P, af, Q, v int32
	var w, ag, ah, bI, ai, aj, ak, al, am, an, R, c, d, ao, ap, bJ int32
	var aq, ar, bK, as, at, bL, au, av, bM, aw, ax, ay, x, bN, bO, y int32
	var bP, bQ, bR, az, bS, aA, bT, f, aB, aC, aD, bU, S, bV, bW, aE int32
	var bX, bY, bZ, b0, T, b1, b2, b3, g, b4, U, b5, b6, aF, b7, aG int32
	var j, b8, z, A, n, b9, ca, aH, cb, cc, aI, V, aJ, cd, aK, aL int32
	var aM, aN, k, aO, aP, B, aQ, aR, aS, aT, W, aU, aV, aW, aX, X int32
	var aY, aZ, a0, q, a1, a2, a3, ce, cf, C, a4, a5, Y, Z, a6, a7 int32
	var a8, a9, ba, e, bb, i, bc, bd, aa, cg, ch, be, D, ci, ab, cj int32
	var E, ck, cl, bf, cm, bg, cn, bh, co, cp, ac, cq, F, cr, cs, bi int32
	var ct, bj, cu, bk, cv, cw, cx, G, cy, cz, o, ad, cA, H, cB, cC int32
	var bl, cD, bm, cE, bn, cF, cG, bo, cH, bp, cI, cJ, cK, bq, cL, cM int32
	var br, r, bs, cN, bt, cO, bu, cP, cQ, bv, cR, cS, cT, I, J, bw int32
	var cU, s, cV, bx, cW, cX, cY, cZ, c0, h, by, c1, bz, bA, c2, c3 int32
	var c4, bB, c5, c6, c7, c8, K, c9, da, bC, bD, l int32
	var db, dc, dd, de, df, dg, dh, di, dj int64
	_, _, _ = c0, c2, c6
	ae = 0
	bE = m.G0
	t = bE - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	L = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p == ae {
		goto p
	}
	b = Fn11256(m, p)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	Fn11262(m, b)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	O = l0 + 48
	bH = *(*int32)(unsafe.Add(a, uint32(b)+16))
	P = *(*int32)(unsafe.Add(a, uint32(b)+20))
	af = bH + P<<4
	Q = p & 3
	if Q == 0 {
		goto q
	}
	v = af
	w = O
	ag = Q
r:
	db = *(*int64)(unsafe.Add(a, uint32(w)))
	ah = 8
	bI = *(*int32)(unsafe.Add(a, uint32(w+ah)))
	*(*int32)(unsafe.Add(a, uint32(v+ah))) = bI
	*(*int64)(unsafe.Add(a, uint32(v))) = db
	ai = 16
	aj = w + ai
	ak = v + ai
	al = ag - 1
	if al != 0 {
		v = ak
		w = aj
		ag = al
		goto r
	}
	am = ak
	an = aj
	R = Q + P
s:
	if 3 <= uint32((p-1)&268435455) {
		goto t
	}
	x = R
u:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	bN = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	bO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bO + (x - bN)
	y = b
v:
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[17])) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if bR&16 != 0 {
		goto w
	}
	az = 216
x:
	bS = *(*int32)(unsafe.Add(a, uint32(bQ+az)))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bS
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 2
	aA = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aA
	bT = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if y != 0 {
		goto y
	}
	f = 23159960
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = f
	if y != 0 {
		goto A
	}
	aB = 7
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = aB
	if bT&64 != 0 {
		goto C
	}
	aC = 262
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = aC
	aD = L & 134217728
	if aD == 0 {
		goto h
	}
	bU = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if bU == 0 {
		goto E
	}
	bW = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(bW) < 2 {
		goto F
	}
	aE = Fn11278(m, f)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = aE
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bY&64 != 0 {
		T = aE
		goto i
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = bZ - 1
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	T = b0
i:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn11320(m, T, b1, 1894)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
h:
	Fn11569(m, u)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if b4 == 2 {
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = l0
	if N != 0 {
		goto H
	}
	o = t
I:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 1
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(ad)+6)))
	if cA&260 != 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(ad)+36))
	if H == 0 {
		goto d
	}
	if H&1 != 0 {
		goto J
	}
	bl = H
K:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if cD == 1 {
		goto L
	}
	bm = 25641160
M:
	cE = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = bl + cE<<2
	cF = *(*int32)(unsafe.Add(a, uint32(bn)))
	if cF == 3 {
		goto d
	}
	Fn11602(m, l0, bn)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
d:
	bo = *(*int32)(unsafe.Add(a, _consts[18]))
	if bo != 0 {
		goto N
	}
	cH = *(*int32)(unsafe.Add(a, uint32(g)+56))
	bp = cH
O:
	m.T0[bp].(func(*base.Module, int32, int32))(m, l0, o)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, _consts[19]))
	if cJ == l0 {
		goto P
	}
Q:
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[17])) = cM
	br = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if br != 0 {
		goto R
	}
S:
	if aD != 0 {
		goto T
	}
U:
	if o != t {
		goto j
	}
	Fn11796(m, o)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
j:
	I = 1
	J = *(*int32)(unsafe.Add(a, _consts[17]))
	if J == 0 {
		l = I
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if bw == 0 {
		l = I
		goto b
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	if cU == 1 {
		l = I
		goto b
	}
	if L&131072 != 0 {
		l = I
		goto b
	}
	if L&2097152 == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cV = *(*int32)(unsafe.Add(a, uint32(s)))
	bx = cV - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = bx
	if bx == 0 {
		goto V
	}
	cX = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if cX&-1008 != 0 {
		goto e
	}
	Fn11207(m, s)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
e:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if cZ&4 != 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = l0
c:
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	c9 = *(*int32)(unsafe.Add(a, _consts[21]))
	if c9 != 0 {
		goto X
	}
	l = K + 28 | 1
b:
	m.G0 = t + 16
	return l
p:
	y = ae
	goto v
a:
	return 0
q:
	am = af
	an = O
	R = P
	goto s
t:
	c = am
	d = an
	ao = R
Y:
	dc = *(*int64)(unsafe.Add(a, uint32(d)))
	ap = 8
	bJ = *(*int32)(unsafe.Add(a, uint32(d+ap)))
	*(*int32)(unsafe.Add(a, uint32(c+ap))) = bJ
	*(*int64)(unsafe.Add(a, uint32(c))) = dc
	aq = 16
	dd = *(*int64)(unsafe.Add(a, uint32(d+aq)))
	ar = 24
	bK = *(*int32)(unsafe.Add(a, uint32(d+ar)))
	*(*int32)(unsafe.Add(a, uint32(c+ar))) = bK
	*(*int64)(unsafe.Add(a, uint32(c+aq))) = dd
	as = 32
	de = *(*int64)(unsafe.Add(a, uint32(d+as)))
	at = 40
	bL = *(*int32)(unsafe.Add(a, uint32(d+at)))
	*(*int32)(unsafe.Add(a, uint32(c+at))) = bL
	*(*int64)(unsafe.Add(a, uint32(c+as))) = de
	au = 48
	df = *(*int64)(unsafe.Add(a, uint32(d+au)))
	av = 56
	bM = *(*int32)(unsafe.Add(a, uint32(d+av)))
	*(*int32)(unsafe.Add(a, uint32(c+av))) = bM
	*(*int64)(unsafe.Add(a, uint32(c+au))) = df
	aw = ao + 4
	ax = -64
	ay = d - ax
	if ay != O+p<<4 {
		c = c - ax
		d = ay
		ao = aw
		goto Y
	}
	x = aw
	goto u
w:
	az = 220
	goto x
y:
	f = y
	goto z
A:
	aB = 775
	goto B
C:
	aC = 6
	goto D
E:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	bV = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = bV + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = S
	goto h
F:
	T = f
	goto i
G:
	U = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if U&1 != 0 {
		goto Z
	}
	aF = U
aa:
	if aF == 0 {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	aG = *(*int32)(unsafe.Add(a, uint32(g)+68))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aG
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(b8) < uint32(j) {
		goto ad
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	if cf&1 != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aG + j*28
k:
	C = *(*int32)(unsafe.Add(a, uint32(g)+60))
	if uint32(C) <= uint32(j) {
		goto l
	}
	a4 = l0 + j<<4 + 48
	a5 = C - j
	Y = a5 & 7
	if Y != 0 {
		goto ae
	}
	a9 = a4
	ba = a5
af:
	if 4294967288 < uint32(j-C) {
		goto l
	}
	e = a9
	bb = ba
ag:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(e+120))) = i
	*(*int32)(unsafe.Add(a, uint32(e+104))) = i
	*(*int32)(unsafe.Add(a, uint32(e+88))) = i
	*(*int32)(unsafe.Add(a, uint32(e+72))) = i
	*(*int32)(unsafe.Add(a, uint32(e+56))) = i
	*(*int32)(unsafe.Add(a, uint32(e+40))) = i
	*(*int32)(unsafe.Add(a, uint32(e+24))) = i
	bc = 8
	*(*int32)(unsafe.Add(a, uint32(e+bc))) = i
	bd = bb - bc
	if bd != 0 {
		e = e + 128
		bb = bd
		goto ag
	}
l:
	aa = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if aa&1 != 0 {
		goto ah
	}
	be = aa
ai:
	*(*int32)(unsafe.Add(a, _consts[17])) = l0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = be
	D = *(*int32)(unsafe.Add(a, _consts[22]))
	if D == 7408 {
		goto aj
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(ac)+6)))
	if cq&260 != 0 {
		G = D
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(ac)+36))
	if F == 0 {
		G = D
		goto f
	}
	if F&1 != 0 {
		goto ak
	}
	bi = F
al:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if ct == 1 {
		goto am
	}
	bj = 25641160
an:
	cu = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = bi + cu<<2
	cv = *(*int32)(unsafe.Add(a, uint32(bk)))
	if cv == 3 {
		G = D
		goto f
	}
	Fn11602(m, l0, bk)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, _consts[22]))
	G = cx
f:
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = cy | 131072
	m.T0[G].(func(*base.Module, int32))(m, l0)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto j
Z:
	b5 = *(*int32)(unsafe.Add(a, _consts[23]))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5+U)))
	aF = b6
	goto aa
ab:
	Fn10109(m, g)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto ac
ad:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(A)+20))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+5)))
	if b9&1 == 0 {
		goto ao
	}
ap:
	aH = z << 4
	cb = *(*int32)(unsafe.Add(a, uint32(A)+44))
	cc = *(*int32)(unsafe.Add(a, uint32(A)+60))
	aI = cb + cc
	if n == aI {
		goto aq
	}
	aL = l0 + aH
	aM = (aI - n) << 4
	if n+1 == z {
		goto ar
	}
	aN = z - n
	k = aL
	aO = 0
	aP = aN & -2
as:
	B = k + aM
	aQ = 40
	aR = k + aQ
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(B+aQ))) = aS
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT
	W = 32
	dg = *(*int64)(unsafe.Add(a, uint32(k+W)))
	*(*int64)(unsafe.Add(a, uint32(B+W))) = dg
	aU = 24
	aV = k + aU
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(B+aU))) = aW
	aX = 16
	dh = *(*int64)(unsafe.Add(a, uint32(k+aX)))
	*(*int64)(unsafe.Add(a, uint32(B+aX))) = dh
	*(*int32)(unsafe.Add(a, uint32(aV))) = aT
	X = aW | (aO | aS)
	aY = k - W
	aZ = aP - 2
	if aZ != 0 {
		k = aY
		aO = X
		aP = aZ
		goto as
	}
	if aN&1 == 0 {
		a3 = X
		goto at
	}
	a0 = X
	q = aY + 32
au:
	a1 = aM + q
	a2 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = a2
	di = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(a1))) = di
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	a3 = a0 | a2
at:
	if a3&65280 == 0 {
		goto m
	}
av:
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ce | 524288
m:
	goto k
ao:
	ca = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ca + n*28
	goto ap
aq:
	V = l0 + aH + 41
	aJ = n - z
aw:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if cd != 0 {
		goto av
	}
	aK = aJ + 1
	if aK != 0 {
		V = V - 16
		aJ = aK
		goto aw
	}
	goto m
ar:
	a0 = 0
	q = aL + 32
	goto au
ae:
	Z = a4
	a6 = Y
ax:
	*(*int32)(unsafe.Add(a, uint32(Z+8))) = 0
	a7 = Z + 16
	a8 = a6 - 1
	if a8 != 0 {
		Z = a7
		a6 = a8
		goto ax
	}
	a9 = a7
	ba = C - j - Y
	goto af
ah:
	cg = *(*int32)(unsafe.Add(a, _consts[23]))
	ch = *(*int32)(unsafe.Add(a, uint32(cg+aa)))
	be = ch
	goto ai
aj:
	ci = *(*int32)(unsafe.Add(a, uint32(l0)))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(ab)+6)))
	if cj&260 != 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(ab)+36))
	if E == 0 {
		goto g
	}
	if E&1 != 0 {
		goto ay
	}
	bf = E
az:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if cm == 1 {
		goto aA
	}
	bg = 25641160
aB:
	cn = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = bf + cn<<2
	co = *(*int32)(unsafe.Add(a, uint32(bh)))
	if co == 3 {
		goto g
	}
	Fn11602(m, l0, bh)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
g:
	l = ci | 1
	goto b
ay:
	ck = *(*int32)(unsafe.Add(a, _consts[23]))
	cl = *(*int32)(unsafe.Add(a, uint32(ck+E)))
	bf = cl
	goto az
aA:
	bg = 25641164
	goto aB
ak:
	cr = *(*int32)(unsafe.Add(a, _consts[23]))
	cs = *(*int32)(unsafe.Add(a, uint32(cr+F)))
	bi = cs
	goto al
am:
	bj = 25641164
	goto an
H:
	o = N
	goto I
J:
	cB = *(*int32)(unsafe.Add(a, _consts[23]))
	cC = *(*int32)(unsafe.Add(a, uint32(cB+H)))
	bl = cC
	goto K
L:
	bm = 25641164
	goto M
N:
	bp = bo
	goto O
P:
	cK = *(*int32)(unsafe.Add(a, _consts[21]))
	if cK != 0 {
		goto aC
	}
	bq = o
aD:
	Fn11604(m, l0, bq)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	goto Q
aC:
	bq = 0
	goto aD
R:
	r = l0 + 48
	bs = br
aE:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(r+9))))
	if cN == 0 {
		goto n
	}
	bt = *(*int32)(unsafe.Add(a, uint32(r)))
	cO = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = cO - 1
	*(*int32)(unsafe.Add(a, uint32(bt))) = bu
	if bu != 0 {
		goto n
	}
	cP = *(*int32)(unsafe.Add(a, uint32(r)))
	Fn11795(m, cP)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
n:
	bv = bs - 1
	if bv != 0 {
		r = r + 16
		bs = bv
		goto aE
	}
	goto S
T:
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn10114(m, cR)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto U
V:
	Fn11591(m, s)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	goto e
W:
	c0 = 25636336
	h = *(*int32)(unsafe.Add(a, _consts[24]))
	by = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, _consts[24])) = by
	dj = *(*int64)(unsafe.Add(a, uint32(by)))
	*(*int64)(unsafe.Add(a, _consts[20])) = dj
	c1 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bz = c1 - h
	if bz == 16384 {
		goto aF
	}
	bB = *(*int32)(unsafe.Add(a, _consts[25]))
	if 31 < uint32(bB) {
		goto o
	}
	c5 = *(*int32)(unsafe.Add(a, _consts[26]))
	if bz != c5 {
		goto o
	}
	c6 = 25637460
	c7 = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c7
	*(*int32)(unsafe.Add(a, _consts[25])) = bB + 1
	*(*int32)(unsafe.Add(a, _consts[27])) = h
	goto c
aF:
	bA = *(*int32)(unsafe.Add(a, _consts[28]))
	if uint32(bA) <= 31 {
		goto aG
	}
	Fn9438(m, h)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto c
aG:
	c2 = 25637468
	c3 = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c3
	*(*int32)(unsafe.Add(a, _consts[28])) = bA + 1
	*(*int32)(unsafe.Add(a, _consts[29])) = h
	goto c
o:
	Fn9438(m, h)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto c
X:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(K)+24)))
	if da != 149 {
		goto aH
	}
	bD = K
aI:
	l = bD | 1
	goto b
aH:
	*(*int32)(unsafe.Add(a, _consts[30])) = K
	bC = 25636712
	*(*int32)(unsafe.Add(a, uint32(J))) = bC
	bD = bC
	goto aI
}
func Fn10999(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bB, h, bC, c, bD, d, i, e, ab, bE, bF, E, F, bG, ac, G int32
	var ad, r, s, bH, ae, bI, bJ, af, H, ag, I, j, ah, bK, ai, bL int32
	var bM, aj, ak, bN, bO, bP, bQ, bR, al, am, bS, bT, bU, bV, t, an int32
	var bW, bX, bY, ao, bZ, ap, b0, aq, ar, u, b1, b2, as, J, k, at int32
	var b3, au, b4, b5, av, aw, b6, b7, b8, b9, ca, ax, ay, cb, cc, cd int32
	var ce, K, az, v, aA, cf, cg, ch, aB, ci, aC, cj, aD, aE, w, ck int32
	var cl, aF, L, l, aG, cm, aH, f, aI, cn, co, N, O, cp, aJ, P int32
	var aK, x, y, cq, aL, cr, cs, aM, Q, aN, R, n, aO, ct, aP, cu int32
	var cv, aQ, aR, cw, cx, cy, cz, cA, aS, aT, cB, cC, cD, cE, cF, aU int32
	var aV, cG, cH, cI, cJ, cK, aW, aX, cL, cM, cN, cO, cP, cQ, o, S int32
	var aY, cR, aZ, T, a0, z, A, cS, a1, cT, cU, a2, U, a3, V, p int32
	var a4, cV, a5, cW, cX, a6, a7, cY, cZ, c0, c1, c2, a8, a9, c3, c4 int32
	var c5, ba, bb, c6, g, bc, c7, c8, W, X, c9, bd, Y, be, B, C int32
	var da, bf, db, dc, bg, Z, bh, aa, q, bi, dd, bj, de, df, bk, bl int32
	var dg, dh, di, dj, dk, bm, bn, dl, dm, dn, bo, bp, do, D, bq, dp int32
	var br, dq, bs, dr, ds, dt, du, bt, dv, dw, bu, bv, dx, dy, dz, dA int32
	var bw, bx, dB, dC, dD, by, dE, dF, bz, bA, dG, dH, dI, dJ, b int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bE, bL, bQ, b4, b9, cn, cu, cz, cE, cJ, cW, c1, c7, de, dj, dv
	_ = dE
	bB = m.G0
	h = bB - 16
	m.G0 = h
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + bD
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if i == 6 {
		goto x
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if bV != 0 {
		goto y
	}
	if uint32(i) <= 2 {
		goto z
	}
	if i != 10 {
		bo = d
		goto j
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	bb = ba + 8
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+16)))
	if c6 != 6 {
		bo = bb
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bc == 0 {
		goto A
	}
	W = bc
B:
	X = *(*int32)(unsafe.Add(a, uint32(c)+16))
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(X+(c9|W)<<2)))
	if bd == -1 {
		goto C
	}
	Y = bd + X
	be = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	if be == g {
		aa = Y
		goto k
	}
	B = Y
	C = be
D:
	da = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if da != W {
		goto d
	}
	if C == 0 {
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, uint32(C)+12))
	db = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if bf != db {
		goto d
	}
	dc = Fn27942(m, C+16, g+16, bf)
	a = m.M
	if dc == 0 {
		aa = B
		goto k
	}
d:
	bg = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if bg == -1 {
		goto E
	}
	Z = bg + X
	bh = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	if bh != g {
		B = Z
		C = bh
		goto D
	}
	aa = Z
k:
	q = aa
l:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bi != 18 {
		goto F
	}
	if q != 0 {
		goto G
	}
	de = 25491588
	df = *(*int32)(unsafe.Add(a, _consts[31]))
	bk = df - 1
	*(*int32)(unsafe.Add(a, _consts[31])) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if bk == 0 {
		goto H
	}
I:
	dg = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	if dg != 1 {
		b = bl
		goto a
	}
	dh = Fn10119(m, l0, bl)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto b
	}
	b = dh
a:
	m.G0 = h + 16
	return b
x:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ab == 0 {
		goto J
	}
	E = ab
K:
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(F+(bG|E)<<2)))
	if ac == -1 {
		goto L
	}
	G = ac + F
	ad = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if ad == e {
		I = G
		goto m
	}
	r = G
	s = ad
M:
	bH = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if bH != E {
		goto e
	}
	if s == 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ae != bI {
		goto e
	}
	bJ = Fn27942(m, s+16, e+16, ae)
	a = m.M
	if bJ == 0 {
		I = r
		goto m
	}
e:
	af = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if af == -1 {
		goto N
	}
	H = af + F
	ag = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if ag != e {
		r = H
		s = ag
		goto M
	}
	I = H
m:
	j = I
n:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ah != 18 {
		goto O
	}
	if j != 0 {
		goto P
	}
	bL = 25491588
	bM = *(*int32)(unsafe.Add(a, _consts[31]))
	aj = bM - 1
	*(*int32)(unsafe.Add(a, _consts[31])) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aj == 0 {
		goto Q
	}
R:
	bN = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	if bN != 1 {
		b = ak
		goto a
	}
	bO = Fn10119(m, l0, ak)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto b
	}
	b = bO
	goto a
J:
	bE = Fn11765(m, e)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	E = bF
	goto K
L:
	j = 0
	goto n
N:
	j = 0
	goto n
S:
	if j == 0 {
		goto T
	}
	bQ = 25491588
	bR = *(*int32)(unsafe.Add(a, _consts[31]))
	al = bR - 1
	*(*int32)(unsafe.Add(a, _consts[31])) = al
	am = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if al == 0 {
		goto U
	}
V:
	bS = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	if bS != 1 {
		b = am
		goto a
	}
	bT = Fn10119(m, l0, am)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto b
	}
	b = bT
	goto a
O:
	if ah == 34 {
		goto S
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if j != 0 {
		goto W
	}
	ai = 2
X:
	*(*int32)(unsafe.Add(a, uint32(l0+bK)+8)) = ai
	b = l1 + 28
	goto a
W:
	ai = 3
	goto X
P:
	b = l1 + 56
	goto a
Q:
	*(*int32)(unsafe.Add(a, _consts[31])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto R
b:
	return 0
T:
	b = l1 + 56
	goto a
U:
	*(*int32)(unsafe.Add(a, _consts[31])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto V
c:
	dC = *(*int32)(unsafe.Add(a, _consts[21]))
	if dC != 0 {
		goto Y
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if by != 18 {
		goto Z
	}
	dE = 25491588
	dF = *(*int32)(unsafe.Add(a, _consts[31]))
	bz = dF - 1
	*(*int32)(unsafe.Add(a, _consts[31])) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if bz == 0 {
		goto aa
	}
ab:
	dG = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	if dG != 1 {
		b = bA
		goto a
	}
	dH = Fn10119(m, l0, bA)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto b
	}
	b = dH
	goto a
ac:
	Fn10091(m, l0)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto b
	}
	goto c
y:
	if i == 4 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch ce {
	case 0:
		goto ac
	default:
		goto c
	case 10:
		goto ae
	}
ad:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	an = 0
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bW&4 != 0 {
		goto af
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+(b0|t)<<2)))
	if aq == -1 {
		J = an
		goto f
	}
	ar = aq
ag:
	u = ar + ap
	b1 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if b1 != t {
		goto o
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if b2 != 0 {
		goto o
	}
	k = u
p:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if at != 18 {
		goto ah
	}
	if k != 0 {
		goto ai
	}
	b4 = 25491588
	b5 = *(*int32)(unsafe.Add(a, _consts[31]))
	av = b5 - 1
	*(*int32)(unsafe.Add(a, _consts[31])) = av
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if av == 0 {
		goto aj
	}
ak:
	b6 = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	if b6 != 1 {
		b = aw
		goto a
	}
	b7 = Fn10119(m, l0, aw)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto b
	}
	b = b7
	goto a
f:
	k = J
	goto p
af:
	bX = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(t) < uint32(bX) {
		goto al
	}
am:
	k = 0
	goto p
al:
	bY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ao = bY + t<<4
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+8)))
	if bZ != 0 {
		J = ao
		goto f
	}
	goto am
an:
	J = an
	goto f
o:
	as = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if as != -1 {
		ar = as
		goto ag
	}
	goto an
ao:
	if k == 0 {
		goto ap
	}
	b9 = 25491588
	ca = *(*int32)(unsafe.Add(a, _consts[31]))
	ax = ca - 1
	*(*int32)(unsafe.Add(a, _consts[31])) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if ax == 0 {
		goto aq
	}
ar:
	cb = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	if cb != 1 {
		b = ay
		goto a
	}
	cc = Fn10119(m, l0, ay)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto b
	}
	b = cc
	goto a
ah:
	if at == 34 {
		goto ao
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if k != 0 {
		goto as
	}
	au = 2
at:
	*(*int32)(unsafe.Add(a, uint32(l0+b3)+8)) = au
	b = l1 + 28
	goto a
as:
	au = 3
	goto at
ai:
	b = l1 + 56
	goto a
aj:
	*(*int32)(unsafe.Add(a, _consts[31])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto ak
ap:
	b = l1 + 56
	goto a
aq:
	*(*int32)(unsafe.Add(a, _consts[31])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto ar
ae:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(K)+16)))
	if az != 6 {
		goto au
	}
	f = *(*int32)(unsafe.Add(a, uint32(K)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aI == 0 {
		goto av
	}
	N = aI
aw:
	O = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(O+(cp|N)<<2)))
	if aJ == -1 {
		goto ax
	}
	P = aJ + O
	aK = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if aK == f {
		R = P
		goto q
	}
	x = P
	y = aK
ay:
	cq = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if cq != N {
		goto g
	}
	if y == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aL != cr {
		goto g
	}
	cs = Fn27942(m, y+16, f+16, aL)
	a = m.M
	if cs == 0 {
		R = x
		goto q
	}
g:
	aM = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if aM == -1 {
		goto az
	}
	Q = aM + O
	aN = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	if aN != f {
		x = Q
		y = aN
		goto ay
	}
	R = Q
q:
	n = R
r:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aO != 18 {
		goto aA
	}
	if n != 0 {
		goto aB
	}
	cu = 25491588
	cv = *(*int32)(unsafe.Add(a, _consts[31]))
	aQ = cv - 1
	*(*int32)(unsafe.Add(a, _consts[31])) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aQ == 0 {
		goto aC
	}
aD:
	cw = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	if cw != 1 {
		b = aR
		goto a
	}
	cx = Fn10119(m, l0, aR)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto b
	}
	b = cx
	goto a
aE:
	if l == 0 {
		goto aF
	}
	cJ = 25491588
	cK = *(*int32)(unsafe.Add(a, _consts[31]))
	aW = cK - 1
	*(*int32)(unsafe.Add(a, _consts[31])) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aW == 0 {
		goto aG
	}
aH:
	cL = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	if cL != 1 {
		b = aX
		goto a
	}
	cM = Fn10119(m, l0, aX)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto b
	}
	b = cM
	goto a
aI:
	if l != 0 {
		goto aJ
	}
	cE = 25491588
	cF = *(*int32)(unsafe.Add(a, _consts[31]))
	aU = cF - 1
	*(*int32)(unsafe.Add(a, _consts[31])) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aU == 0 {
		goto aK
	}
aL:
	cG = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	if cG != 1 {
		b = aV
		goto a
	}
	cH = Fn10119(m, l0, aV)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto b
	}
	b = cH
	goto a
au:
	if az != 4 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(K)+8))
	aA = 0
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if cf&4 != 0 {
		goto aM
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(aC+(cj|v)<<2)))
	if aD == -1 {
		L = aA
		goto h
	}
	aE = aD
aN:
	w = aE + aC
	ck = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if ck != v {
		goto s
	}
	cl = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if cl != 0 {
		goto s
	}
	l = w
t:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aG == 18 {
		goto aI
	}
	if aG == 34 {
		goto aE
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l != 0 {
		goto aO
	}
	aH = 2
aP:
	*(*int32)(unsafe.Add(a, uint32(l0+cm)+8)) = aH
	b = l1 + 28
	goto a
h:
	l = L
	goto t
aM:
	cg = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(v) < uint32(cg) {
		goto aQ
	}
aR:
	l = 0
	goto t
aQ:
	ch = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aB = ch + v<<4
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+8)))
	if ci != 0 {
		L = aB
		goto h
	}
	goto aR
aS:
	L = aA
	goto h
s:
	aF = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if aF != -1 {
		aE = aF
		goto aN
	}
	goto aS
aO:
	aH = 3
	goto aP
av:
	cn = Fn11765(m, f)
	a = m.M
	co = *(*int32)(unsafe.Add(a, uint32(f)+8))
	N = co
	goto aw
ax:
	n = 0
	goto r
az:
	n = 0
	goto r
aT:
	if n == 0 {
		goto aU
	}
	cz = 25491588
	cA = *(*int32)(unsafe.Add(a, _consts[31]))
	aS = cA - 1
	*(*int32)(unsafe.Add(a, _consts[31])) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aS == 0 {
		goto aV
	}
aW:
	cB = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	if cB != 1 {
		b = aT
		goto a
	}
	cC = Fn10119(m, l0, aT)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto b
	}
	b = cC
	goto a
aA:
	if aO == 34 {
		goto aT
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if n != 0 {
		goto aX
	}
	aP = 2
aY:
	*(*int32)(unsafe.Add(a, uint32(l0+ct)+8)) = aP
	b = l1 + 28
	goto a
aX:
	aP = 3
	goto aY
aB:
	b = l1 + 56
	goto a
aC:
	*(*int32)(unsafe.Add(a, _consts[31])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto aD
aU:
	b = l1 + 56
	goto a
aV:
	*(*int32)(unsafe.Add(a, _consts[31])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto aW
aJ:
	b = l1 + 56
	goto a
aK:
	*(*int32)(unsafe.Add(a, _consts[31])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto aL
aF:
	b = l1 + 56
	goto a
aG:
	*(*int32)(unsafe.Add(a, _consts[31])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto aH
z:
	if i != 0 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Fn10091(m, l0)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto b
	}
	cP = *(*int32)(unsafe.Add(a, _consts[21]))
	if cP != 0 {
		cQ = *(*int32)(unsafe.Add(a, uint32(l0)))
		b = cQ
		goto a
	}
aZ:
	o = *(*int32)(unsafe.Add(a, _consts[33]))
	S = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(S+(aY|cR)<<2)))
	if aZ == -1 {
		goto a0
	}
	T = aZ + S
	a0 = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if a0 == o {
		V = T
		goto u
	}
	z = T
	A = a0
a1:
	cS = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if cS != aY {
		goto i
	}
	if A == 0 {
		goto i
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if a1 != cT {
		goto i
	}
	cU = Fn27942(m, A+16, o+16, a1)
	a = m.M
	if cU == 0 {
		V = z
		goto u
	}
i:
	a2 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if a2 == -1 {
		goto a2
	}
	U = a2 + S
	a3 = *(*int32)(unsafe.Add(a, uint32(U)+20))
	if a3 != o {
		z = U
		A = a3
		goto a1
	}
	V = U
u:
	p = V
v:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a4 != 18 {
		goto a3
	}
	if p != 0 {
		goto a4
	}
	cW = 25491588
	cX = *(*int32)(unsafe.Add(a, _consts[31]))
	a6 = cX - 1
	*(*int32)(unsafe.Add(a, _consts[31])) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if a6 == 0 {
		goto a5
	}
a6:
	cY = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	if cY != 1 {
		b = a7
		goto a
	}
	cZ = Fn10119(m, l0, a7)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto b
	}
	b = cZ
	goto a
a0:
	p = 0
	goto v
a2:
	p = 0
	goto v
a7:
	if p == 0 {
		goto a8
	}
	c1 = 25491588
	c2 = *(*int32)(unsafe.Add(a, _consts[31]))
	a8 = c2 - 1
	*(*int32)(unsafe.Add(a, _consts[31])) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if a8 == 0 {
		goto a9
	}
ba:
	c3 = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	if c3 != 1 {
		b = a9
		goto a
	}
	c4 = Fn10119(m, l0, a9)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto b
	}
	b = c4
	goto a
a3:
	if a4 == 34 {
		goto a7
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if p != 0 {
		goto bb
	}
	a5 = 2
bc:
	*(*int32)(unsafe.Add(a, uint32(l0+cV)+8)) = a5
	b = l1 + 28
	goto a
bb:
	a5 = 3
	goto bc
a4:
	b = l1 + 56
	goto a
a5:
	*(*int32)(unsafe.Add(a, _consts[31])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto a6
a8:
	b = l1 + 56
	goto a
a9:
	*(*int32)(unsafe.Add(a, _consts[31])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto ba
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	bp = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bp == 0 {
		goto c
	}
	do = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = do + 20
	bq = bp * 24
bd:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(D-12))))
	if dp == 0 {
		goto w
	}
	br = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(h))) = br
	dq = *(*int32)(unsafe.Add(a, uint32(br)+4))
	if dq&64 != 0 {
		goto be
	}
	bs = 262
bf:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bs
	dr = Fn11676(m, bo, h)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto b
	}
	if dr != 0 {
		goto w
	}
	dt = *(*int32)(unsafe.Add(a, _consts[21]))
	if dt != 0 {
		goto bg
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bt == 18 {
		goto bh
	}
	if bt == 34 {
		goto bi
	}
	dA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+dA)+8)) = 3
	b = l1 + 28
	goto a
A:
	c7 = Fn11765(m, g)
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	W = c8
	goto B
C:
	q = 0
	goto l
E:
	q = 0
	goto l
bj:
	if q == 0 {
		goto bk
	}
	dj = 25491588
	dk = *(*int32)(unsafe.Add(a, _consts[31]))
	bm = dk - 1
	*(*int32)(unsafe.Add(a, _consts[31])) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if bm == 0 {
		goto bl
	}
bm:
	dl = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	if dl != 1 {
		b = bn
		goto a
	}
	dm = Fn10119(m, l0, bn)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto b
	}
	b = dm
	goto a
F:
	if bi == 34 {
		goto bj
	}
	dd = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if q != 0 {
		goto bn
	}
	bj = 2
bo:
	*(*int32)(unsafe.Add(a, uint32(l0+dd)+8)) = bj
	b = l1 + 28
	goto a
bn:
	bj = 3
	goto bo
G:
	b = l1 + 56
	goto a
H:
	*(*int32)(unsafe.Add(a, _consts[31])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto I
bk:
	b = l1 + 56
	goto a
bl:
	*(*int32)(unsafe.Add(a, _consts[31])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto bm
bh:
	b = l1 + 56
	goto a
w:
	bw = 24
	bx = bq - bw
	if bx != 0 {
		D = D + bw
		bq = bx
		goto bd
	}
	goto c
be:
	bs = 6
	goto bf
bg:
	du = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = du
	goto a
bi:
	dv = 25491588
	dw = *(*int32)(unsafe.Add(a, _consts[31]))
	bu = dw - 1
	*(*int32)(unsafe.Add(a, _consts[31])) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if bu == 0 {
		goto bp
	}
bq:
	dx = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	if dx != 1 {
		b = bv
		goto a
	}
	dy = Fn10119(m, l0, bv)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto b
	}
	b = dy
	goto a
bp:
	*(*int32)(unsafe.Add(a, _consts[31])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto bq
Y:
	dD = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = dD
	goto a
br:
	dJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+dJ)+8)) = 2
	b = l1 + 28
	goto a
Z:
	if by != 34 {
		goto br
	}
	b = l1 + 56
	goto a
aa:
	*(*int32)(unsafe.Add(a, _consts[31])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto ab
}
func Fn11365(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var a0, b, f, a1, a2, q, Q, F, R, S, G, h, a3, C, n, a4 int32
	var T, U, a5, a6, a7, V, W, X, a8, Y, a9, ba, D, Z, aa, ab int32
	var ac, bb, bc, ad, ae, af, bd, ag, be, ah, bf, ai, bg, aj, bh, bi int32
	var ak, al, am, bj, an, bk, ao, bl, ap, bm, aq, ar, bn, bo, bp, as int32
	var at, au, bq, av, br, aw, bs, ax, bt, bu, bv, r, ay, H, az, aA int32
	var I, i, bw, s, bx, aB, J, aC, d, e, aD, t, by, j, bz, bA int32
	var bB, u, aE, K, aF, aG, L, k, bC, E, v, o, g, c, aH, aI int32
	var bD, bE, bF, aJ, aK, aL, aM, bG, aN, bH, aO, bI, aP, aQ, aR, aS int32
	var aT, bJ, N, bK, bL, w, bM, bN, p, bO, aU, aV, bP, aW, bQ, bR int32
	var bS, bT, x, bU, bV, y, aX, O, aY, aZ, P, l, bW, z, bX, A int32
	var B int32
	_ = bR
	a0 = m.G0
	b = a0 - 96
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if f&2097220 == 4 {
		goto m
	}
	T = l6 & 4
	if T == 0 {
		goto h
	}
	if f&32 == 0 {
		goto h
	}
	if l6&2 != 0 {
		goto b
	}
	U = 0
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if a5 == 2 {
		goto n
	}
	V = U
	W = U
o:
	X = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if X != 0 {
		goto p
	}
	Y = 9355702
q:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Y
	Fn11864(m, V, W, 9256012, b+80)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 96
	return
m:
	if l6&16 == 0 {
		goto b
	}
	if l1 == l4 {
		goto r
	}
	if l6&1 == 0 {
		goto s
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if a1&2 != 0 {
		goto t
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if a2 != 2 {
		goto u
	}
	q = *(*int32)(unsafe.Add(a, _consts[34]))
	Q = *(*int32)(unsafe.Add(a, uint32(q)+4))
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	if 160 <= uint32(Q-F) {
		goto v
	}
	R = 176
	S = Q - q
	if uint32(S) <= uint32(R) {
		goto w
	}
	G = S
x:
	h = Fn9485(m, G)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = q
	*(*int32)(unsafe.Add(a, _consts[34])) = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = h + G
	*(*int32)(unsafe.Add(a, uint32(h))) = h + 176
	C = h + 16
y:
	base.MemoryCopy(m, C, l0, int32(156))
	*(*int32)(unsafe.Add(a, uint32(l5))) = C
	n = C
c:
	a4 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = a4 | 8
	goto b
r:
	n = l0
	goto c
s:
	n = l0
	goto c
t:
	n = l0
	goto c
u:
	n = l0
	goto c
v:
	*(*int32)(unsafe.Add(a, uint32(q))) = F + 160
	C = F
	goto y
w:
	G = R
	goto x
a:
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if T == 0 {
		goto i
	}
	Z = 16
	aa = D & Z
	if aa != f&Z {
		goto z
	}
	aq = 64
	if uint32(D&aq) <= uint32(f&aq) {
		goto i
	}
	if l6&2 != 0 {
		goto b
	}
	ar = 0
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bn == 2 {
		goto A
	}
	as = ar
	at = ar
B:
	au = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if au != 0 {
		goto C
	}
	av = 9355702
D:
	br = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aw != 0 {
		goto E
	}
	ax = 9355702
F:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = av
	Fn11864(m, as, at, 8563656, b+32)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	V = a7
	W = a6
	goto o
p:
	a8 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	Y = a8 + 16
	goto q
i:
	if l6&16 == 0 {
		goto G
	}
	if f&12 == 0 {
		goto H
	}
	if l1 == l4 {
		goto d
	}
	if l6&1 == 0 {
		goto d
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if bu&2 != 0 {
		goto d
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bv != 2 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, _consts[34]))
	ay = *(*int32)(unsafe.Add(a, uint32(r)+4))
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	if 160 <= uint32(ay-H) {
		goto I
	}
	az = 176
	aA = ay - r
	if uint32(aA) <= uint32(az) {
		goto J
	}
	I = aA
K:
	i = Fn9485(m, I)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = r
	*(*int32)(unsafe.Add(a, _consts[34])) = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = i + I
	*(*int32)(unsafe.Add(a, uint32(i))) = i + 176
	s = i + 16
L:
	base.MemoryCopy(m, s, l0, int32(156))
	*(*int32)(unsafe.Add(a, uint32(l5))) = s
	bx = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aB = l6 & 126
	J = s
	aC = bx
M:
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = aC | 8
	d = aB
	e = J
j:
	aD = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if aD != 0 {
		goto N
	}
	t = l2
O:
	if f&2097152 != 0 {
		goto P
	}
	j = l2
Q:
	if d&32 == 0 {
		goto R
	}
	bz = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if t == bz {
		goto S
	}
	if l1 == l4 {
		goto T
	}
	if d&1 == 0 {
		goto U
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if bA&2 != 0 {
		goto V
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bB != 2 {
		goto W
	}
	u = *(*int32)(unsafe.Add(a, _consts[34]))
	aE = *(*int32)(unsafe.Add(a, uint32(u)+4))
	K = *(*int32)(unsafe.Add(a, uint32(u)))
	if 160 <= uint32(aE-K) {
		goto X
	}
	aF = 176
	aG = aE - u
	if uint32(aG) <= uint32(aF) {
		goto Y
	}
	L = aG
Z:
	k = Fn9485(m, L)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = u
	*(*int32)(unsafe.Add(a, _consts[34])) = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = k + L
	*(*int32)(unsafe.Add(a, uint32(k))) = k + 176
	E = k + 16
aa:
	base.MemoryCopy(m, E, e, int32(156))
	*(*int32)(unsafe.Add(a, uint32(l5))) = E
	v = d & -2
	o = E
e:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = t
	g = v
	c = o
k:
	if g&8 == 0 {
		goto l
	}
	aH = 7
	if uint32(D&aH) <= uint32(f&aH) {
		goto l
	}
	if g&2 != 0 {
		goto b
	}
	aI = 0
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bD == 2 {
		goto ab
	}
	aJ = aI
	aK = aI
ac:
	aL = 9355702
	aM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aM != 0 {
		goto ad
	}
	aN = aL
ae:
	bH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if aO != 0 {
		goto af
	}
	aP = aL
ag:
	aQ = f & 1
	if aQ != 0 {
		goto ah
	}
	aR = 8604886
ai:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(b))) = aN
	if f&4 != 0 {
		goto aj
	}
	aS = 8905830
ak:
	if aQ != 0 {
		goto al
	}
	aT = aS
am:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aT
	Fn11864(m, aK, aJ, 8562498, b)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	if l6&2 != 0 {
		goto b
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aa != 0 {
		goto an
	}
	aj = 0
	if ab&255 == 2 {
		goto ao
	}
	ak = aj
	al = aj
ap:
	am = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if am != 0 {
		goto aq
	}
	an = 9355702
ar:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ao != 0 {
		goto as
	}
	ap = 9355702
at:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = an
	Fn11864(m, al, ak, 8563719, b+48)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	ac = 0
	if ab&255 == 2 {
		goto au
	}
	ad = ac
	ae = ac
av:
	af = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if af != 0 {
		goto aw
	}
	ag = 9355702
ax:
	be = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ah != 0 {
		goto ay
	}
	ai = 9355702
az:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	Fn11864(m, ae, ad, 8563778, b - -64)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
au:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	ad = bc
	ae = bb
	goto av
aw:
	bd = *(*int32)(unsafe.Add(a, uint32(af)+4))
	ag = bd + 16
	goto ax
ay:
	bf = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	ai = bf + 16
	goto az
ao:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	ak = bi
	al = bh
	goto ap
aq:
	bj = *(*int32)(unsafe.Add(a, uint32(am)+4))
	an = bj + 16
	goto ar
as:
	bl = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	ap = bl + 16
	goto at
A:
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	as = bp
	at = bo
	goto B
C:
	bq = *(*int32)(unsafe.Add(a, uint32(au)+4))
	av = bq + 16
	goto D
E:
	bs = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	ax = bs + 16
	goto F
G:
	d = l6
	e = l0
	goto j
H:
	d = l6
	e = l0
	goto j
d:
	aB = l6
	J = l0
	aC = D
	goto M
I:
	*(*int32)(unsafe.Add(a, uint32(r))) = H + 160
	s = H
	goto L
J:
	I = az
	goto K
N:
	t = aD
	goto O
P:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if by&64 == 0 {
		goto b
	}
	j = t
	goto Q
R:
	g = d
	c = e
	goto k
S:
	g = d
	c = e
	goto k
T:
	v = d
	o = e
	goto e
U:
	v = d
	o = e
	goto e
V:
	v = d
	o = e
	goto e
W:
	v = d
	o = e
	goto e
X:
	*(*int32)(unsafe.Add(a, uint32(u))) = K + 160
	E = K
	goto aa
Y:
	L = aF
	goto Z
l:
	if g&4 == 0 {
		goto g
	}
	N = Fn11380(m, c, l1, j, l3)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if g&2 != 0 {
		goto b
	}
	if N == 2 {
		goto g
	}
	if N == -1 {
		goto aA
	}
	Fn11381(m, c, l1, j, l3, N)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
g:
	if g&64 == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if x&268435456 == 0 {
		goto b
	}
	if l1 == l4 {
		goto aB
	}
	if g&1 == 0 {
		goto aC
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if bU&2 != 0 {
		goto aD
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bV != 2 {
		goto aE
	}
	y = *(*int32)(unsafe.Add(a, _consts[34]))
	aX = *(*int32)(unsafe.Add(a, uint32(y)+4))
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	if 160 <= uint32(aX-O) {
		goto aF
	}
	aY = 176
	aZ = aX - y
	if uint32(aZ) <= uint32(aY) {
		goto aG
	}
	P = aZ
aH:
	l = Fn9485(m, P)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = y
	*(*int32)(unsafe.Add(a, _consts[34])) = l
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = l + P
	*(*int32)(unsafe.Add(a, uint32(l))) = l + 176
	z = l + 16
aI:
	base.MemoryCopy(m, z, c, int32(156))
	*(*int32)(unsafe.Add(a, uint32(l5))) = z
	bX = *(*int32)(unsafe.Add(a, uint32(z)+4))
	A = bX
	B = z
f:
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = A & -268435457
	goto b
ab:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bF = *(*int32)(unsafe.Add(a, uint32(c)+108))
	aJ = bF
	aK = bE
	goto ac
ad:
	bG = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	aN = bG + 16
	goto ae
af:
	bI = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	aP = bI + 16
	goto ag
ah:
	aR = 9355702
	goto ai
aj:
	aS = 8788201
	goto ak
al:
	aT = 8968932
	goto am
aA:
	bL = m.G0
	w = bL - 16
	m.G0 = w
	bM = Fn11370(m, l4)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	p = Fn9474(m)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	aU = 1
	*(*int32)(unsafe.Add(a, uint32(p))) = aU
	aV = p + 160
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bP == aU {
		goto aJ
	}
	base.MemoryCopy(m, aV, c, int32(156))
aK:
	aW = p + 4
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if bQ == 1 {
		goto aL
	}
	base.MemoryCopy(m, aW, j, int32(156))
aM:
	*(*int32)(unsafe.Add(a, uint32(p)+320)) = l3
	*(*int32)(unsafe.Add(a, uint32(p)+316)) = l1
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(w))) = p
	bR = Fn11300(m, bM, w)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	m.G0 = w + 16
	goto g
aJ:
	base.MemoryCopy(m, aV, c, int32(92))
	goto aK
aL:
	base.MemoryCopy(m, aW, j, int32(92))
	goto aM
aB:
	A = x
	B = c
	goto f
aC:
	A = x
	B = c
	goto f
aD:
	A = x
	B = c
	goto f
aE:
	A = x
	B = c
	goto f
aF:
	*(*int32)(unsafe.Add(a, uint32(y))) = O + 160
	z = O
	goto aI
aG:
	P = aY
	goto aH
}
func Fn11485(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var am, c, an, H, ao, ap, aq, j, ar, n, o, as, p, I, at, J int32
	var v, K, L, q, i, N, au, O, k, P, av, Q, w, R, l, b int32
	var e, S, g, aw, x, ax, ay, az, aA, aB, aC, aD, aE, T, U, aF int32
	var A, V, aG, aH, aI, aJ, aK, aL, W, X, B, C, D, Y, r, Z int32
	var aM, aN, aO, aP, aa, h, aQ, aR, aS, aT, aU, aV, aW, aX, ab, ac int32
	var aY, aZ, a0, E, F, a1, a2, a3, a4, ad, ae, af, G, a5, a6, s int32
	var a7, a8, a9, ba, d, f, bb, bc, bd, be, ag, y, bf, ah, ai, aj int32
	var ak, bg, bh, bi, bj, bk, t, u, bl, al, bm, bn, bo, z int32
	_, _, _, _, _ = ao, aN, aT, bd, bh
	am = m.G0
	c = am - 16
	m.G0 = c
	if uint32(l2) <= 1 {
		goto t
	}
	j = Fn9485(m, l2&-8+24)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	n = j + 16
	if l2 != 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	o = l2 + n
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(as)
	p = *(*int32)(unsafe.Add(a, _consts[35]))
	if l2&1 != 0 {
		goto w
	}
	K = p
	L = n
x:
	q = K
	i = L
y:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	switch N - 10 {
	case 0:
		goto i
	case 1, 2:
		k = q
		goto c
	case 3:
		goto z
	default:
	}
	if N != 92 {
		k = q
		goto c
	}
	l = i
j:
	if uint32(o) <= uint32(l) {
		goto A
	}
	b = l
	e = l
B:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if S == 92 {
		goto C
	}
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(S)
	d = e
	f = b + 1
a:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch bb - 10 {
	case 0:
		goto k
	default:
	case 3:
		goto D
	}
l:
	ag = d + 1
	if uint32(ag) < uint32(o) {
		b = f
		e = ag
		goto B
	}
	y = f
m:
	bf = 0
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(bf)
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = y - ah - 16
g:
	ai = *(*int32)(unsafe.Add(a, _consts[36]))
	if ai == 0 {
		goto E
	}
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	bg = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	bh = m.T0[ai].(func(*base.Module, int32, int32, int32, int32) int32)(m, c+8, c+12, ak+16, bg)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	Fn11796(m, l0)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = Fn9485(m, t&-8+24)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(u))) = 94489280513
	al = u + 16
	if t != 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	bm = 0
	*(*uint8)(unsafe.Add(a, uint32(t+al))) = uint8(bm)
	bn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn9438(m, bn)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto b
	}
	z = aj
h:
	m.G0 = c + 16
	return z
t:
	if l2 == 0 {
		goto H
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch H - 10 {
	case 0, 3:
		goto I
	default:
	}
J:
	aq = *(*int32)(unsafe.Add(a, uint32(H<<2)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = aq
	goto g
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	an = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = an
	goto g
I:
	ao = 25635608
	ap = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, _consts[35])) = ap + 1
	goto J
b:
	return 0
u:
	base.MemoryCopy(m, n, l1, l2)
	goto v
w:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	switch I - 10 {
	case 0:
		goto n
	case 1, 2:
		v = p
		goto d
	case 3:
		goto K
	default:
	}
	if I != 92 {
		v = p
		goto d
	}
	l = n
	goto j
d:
	K = v
	L = j + 17
	goto x
n:
	J = p + 1
	*(*int32)(unsafe.Add(a, _consts[35])) = J
	v = J
	goto d
K:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if at == 10 {
		v = p
		goto d
	}
	goto n
c:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	switch P - 10 {
	case 0:
		goto o
	case 1, 2:
		w = k
		goto e
	case 3:
		goto L
	default:
	}
	if P != 92 {
		w = k
		goto e
	}
	l = i + 1
	goto j
i:
	O = q + 1
	*(*int32)(unsafe.Add(a, _consts[35])) = O
	k = O
	goto c
z:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	if au == 10 {
		k = q
		goto c
	}
	goto i
e:
	R = i + 2
	if R != o {
		q = w
		i = R
		goto y
	}
	goto g
o:
	Q = k + 1
	*(*int32)(unsafe.Add(a, _consts[35])) = Q
	w = Q
	goto e
L:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(i+2))))
	if av == 10 {
		w = k
		goto e
	}
	goto o
A:
	y = l
	goto m
C:
	g = e + 1
	if uint32(o) <= uint32(g) {
		goto M
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch x - 34 {
	case 0, 62:
		goto N
	default:
	case 2, 58:
		goto p
	case 54, 86:
		goto O
	case 67:
		goto P
	case 68:
		goto Q
	case 76:
		goto R
	case 80:
		goto S
	case 82:
		goto T
	case 83:
		goto U
	case 84:
		goto V
	}
	if x&248 == 48 {
		goto W
	}
	a9 = 92
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(a9)
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(ba)
	d = g
	f = b + 2
	goto a
M:
	aw = 92
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aw)
	y = b + 1
	goto m
U:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if aK != 123 {
		goto X
	}
	W = e + 3
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if X != 125 {
		goto Y
	}
	r = W
	Z = 0
Z:
	if Z != 0 {
		goto aa
	}
ab:
	aM = *(*int32)(unsafe.Add(a, _consts[38]))
	aN = Fn9980(m, aM, 8869440, 0)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	Fn11796(m, l0)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	z = -1
	goto h
O:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if uint32((T-48)&255) < 10 {
		goto q
	}
	switch T&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto q
	default:
	}
	aI = 92
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aI)
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(aJ)
	d = g
	f = b + 2
	goto a
p:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(x)
	d = g
	f = b + 1
	goto a
N:
	if x == l3&255 {
		goto p
	}
	aD = 92
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aD)
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(aE)
	d = g
	f = b + 2
	goto a
P:
	aC = 27
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aC)
	d = g
	f = b + 1
	goto a
V:
	aB = 11
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aB)
	d = g
	f = b + 1
	goto a
Q:
	aA = 12
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aA)
	d = g
	f = b + 1
	goto a
T:
	az = 9
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(az)
	d = g
	f = b + 1
	goto a
S:
	ay = 13
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ay)
	d = g
	f = b + 1
	goto a
R:
	ax = 10
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ax)
	d = g
	f = b + 1
	goto a
q:
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(U)
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(U)
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(aF)
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if uint32((A-48)&255) < 10 {
		goto r
	}
	switch A&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto r
	default:
		V = e + 2
	}
ac:
	aG = Fn27940(m, c+12, 0, 16)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aG)
	d = V
	f = b + 1
	goto a
r:
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(A)
	V = e + 3
	goto ac
X:
	aL = 30044
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(aL)
	d = g
	f = b + 2
	goto a
aa:
	aa = 0
	*(*int32)(unsafe.Add(a, _consts[39])) = aa
	h = Fn27939(m, W, aa, 16)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	if uint32(h) <= 1114111 {
		goto ad
	}
ae:
	aS = *(*int32)(unsafe.Add(a, _consts[38]))
	aT = Fn9980(m, aS, 8843378, 0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	Fn11796(m, l0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	z = -1
	goto h
Y:
	B = -1
	C = X
af:
	if uint32((C-48)&255) < 10 {
		goto s
	}
	switch C&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto s
	default:
		goto ab
	}
ag:
	r = D + e + 4
	Z = base.B2i32(uint32(D) < 4294967293)
	goto Z
s:
	D = B + 1
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(B+e+5))))
	if Y != 125 {
		B = D
		C = Y
		goto af
	}
	goto ag
ah:
	if uint32(h) <= 127 {
		goto ai
	}
	if uint32(h) <= 2047 {
		goto aj
	}
	if uint32(h) <= 65535 {
		goto ak
	}
	E = 63
	F = 128
	a1 = h&E | F
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(a1)
	a2 = int32(uint32(h)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(a2)
	a3 = int32(uint32(h)>>6)&E | F
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(a3)
	a4 = int32(uint32(h)>>12)&E | F
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(a4)
	d = r
	f = b + 4
	goto a
ad:
	aR = *(*int32)(unsafe.Add(a, _consts[39]))
	if aR == 0 {
		goto ah
	}
	goto ae
ai:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(h)
	d = r
	f = b + 1
	goto a
aj:
	aW = h&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(aW)
	aX = int32(uint32(h)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aX)
	d = r
	f = b + 2
	goto a
ak:
	ab = 63
	ac = 128
	aY = h&ab | ac
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(aY)
	aZ = int32(uint32(h)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aZ)
	a0 = int32(uint32(h)>>6)&ab | ac
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(a0)
	d = r
	f = b + 3
	goto a
W:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	ad = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(ad)
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if ae&248 != 48 {
		s = g
		goto f
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(ae)
	af = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if af&248 != 48 {
		goto al
	}
	G = e + 3
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(af)
	if ad < 52 {
		s = G
		goto f
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	if a5&1 != 0 {
		s = G
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	Fn11863(m, 128, 9165127, c)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	s = G
f:
	a7 = Fn27940(m, c+12, 0, 8)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(a7)
	d = s
	f = b + 1
	goto a
al:
	s = e + 2
	goto f
k:
	bd = 25635608
	be = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, _consts[35])) = be + 1
	goto l
D:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bc == 10 {
		goto l
	}
	goto k
E:
	z = 0
	goto h
F:
	base.MemoryCopy(m, al, bk, t)
	goto G
}
func Fn11584(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bI, b, i, bJ, bK, bL, bM, aK, aL, bN, bO, U, V, bP, aM, W int32
	var aN, w, x, bQ, aO, bR, bS, aP, X, aQ, Y, y, bT, bU, r, p int32
	var aR, aS, Z, aa, ab, bV, aT, ac, e, bW, z, aU, A, aV, ad, bX int32
	var bY, o, ae, bZ, b0, af, aW, aX, B, aY, C, ag, aZ, h, D, b1 int32
	var b2, ah, a0, j, a1, E, ai, a2, b3, b4, F, G, b5, b6, aj, b7 int32
	var a3, ak, al, am, a4, a5, a6, an, a7, ao, b8, k, b9, ca, cb, a8 int32
	var cc, cd, ce, a9, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, H int32
	var cq, t, u, cr, cs, ba, ct, bb, bc, I, ap, aq, bd, cu, cv, ar int32
	var as, cw, be, at, bf, J, K, cx, bg, cy, cz, bh, au, bi, av, s int32
	var cA, cB, q, bj, cC, cD, bk, cE, cF, bl, L, N, aw, cG, cH, cI int32
	var cJ, cK, cL, O, cM, cN, cO, cP, cQ, cR, cS, cT, cU, l, cV, cW int32
	var cX, cY, cZ, bm, bn, c0, bo, c1, ax, c2, c3, bp, c4, ay, bq, c5 int32
	var c6, az, aA, c7, br, aB, bs, P, Q, c8, bt, c9, da, bu, aC, bv int32
	var aD, R, bw, f, bx, db, dc, by, bz, aE, dd, de, df, dg, dh, di int32
	var dj, dk, dl, dm, dn, aF, do, dp, dq, bA, dr, ds, g, bB, dt, du int32
	var dv, bC, bD, aG, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, n, dG int32
	var d, dH, dI, bE, dJ, dK, dL, S, aH, dM, dN, v, dO, dP, dQ, T int32
	var dR, bF, dS, dT, dU, dV, dW, c int32
	var aI, dX, bG, aJ, dY, bH float64
	_, _, _ = bN, cu, c5
	bI = m.G0
	b = bI - 48
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l3 == 0 {
		goto y
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l3)))
	if i != bJ {
		goto y
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	j = bK
	a1 = bL
M:
	if 16 <= j {
		t = j
		goto f
	}
	if j < 0 {
		goto N
	}
	if j == 0 {
		goto g
	}
	k = a1
z:
	if l2 == 2 {
		goto O
	}
	cb = *(*int32)(unsafe.Add(a, uint32(k)+36))
	a8 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if a8 == 0 {
		goto P
	}
	ch = Fn11551(m, k, l1, a8, l0, b+32)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if ch == 0 {
		goto Q
	}
	if l2 == 1 {
		goto R
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	switch cn - 1 {
	case 0:
		H = 0
		goto n
	default:
	case 9:
		goto S
	}
	H = 1
n:
	Fn11796(m, b+32)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	c = H
b:
	m.G0 = b + 48
	return c
o:
	aH = 0
	dM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(dM) < 1073741824 {
		c = aH
		goto b
	}
	if S != 0 {
		goto T
	}
U:
	v = Fn11492(m, l0)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	if v == 0 {
		c = aH
		goto b
	}
	dP = *(*int32)(unsafe.Add(a, uint32(v)+16))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+212))
	if dQ == 0 {
		goto A
	}
	T = Fn11547(m, v, l1)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(T)))
	if bF&8 != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bF | 8
	dS = Fn11584(m, v, l1, l2, l3)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	dU = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = dU & -9
	c = dS
	goto b
B:
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if cG&-1073741824 != 1073741824 {
		goto p
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	if cH&64 != 0 {
		goto V
	}
	O = l0
W:
	cM = *(*int32)(unsafe.Add(a, uint32(O)+16))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(cM)+19)))
	if cN&64 == 0 {
		goto p
	}
	cO = Fn11547(m, O, l1)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(cO))))
	if cQ&8 == 0 {
		goto p
	}
	cR = Fn11584(m, O, l1, l2, l3)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	c = cR
	goto b
h:
	N = L
	aw = 0
	goto B
e:
	bj = 1
	if l2 == bj {
		goto X
	}
	if 0 < l2 {
		c = bj
		goto b
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if bk == 10 {
		goto Y
	}
	bl = bk
Z:
	c = base.B2i32(bl&255 != 1)
	goto b
q:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bd == 0 {
		goto aa
	}
	ar = bd
ab:
	as = *(*int32)(unsafe.Add(a, uint32(I)+16))
	cw = *(*int32)(unsafe.Add(a, uint32(I)+12))
	be = *(*int32)(unsafe.Add(a, uint32(as+(cw|ar)<<2)))
	if be == -1 {
		goto ac
	}
	at = be + as
	bf = *(*int32)(unsafe.Add(a, uint32(at)+20))
	if bf == l1 {
		av = at
		goto C
	}
	J = at
	K = bf
ad:
	cx = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if cx != ar {
		goto r
	}
	if K == 0 {
		goto r
	}
	bg = *(*int32)(unsafe.Add(a, uint32(K)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if bg != cy {
		goto r
	}
	cz = Fn27942(m, K+16, l1+16, bg)
	a = m.M
	if cz == 0 {
		av = J
		goto C
	}
r:
	bh = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if bh == -1 {
		goto ae
	}
	au = bh + as
	bi = *(*int32)(unsafe.Add(a, uint32(au)+20))
	if bi != l1 {
		J = au
		K = bi
		goto ad
	}
	av = au
C:
	s = av
D:
	if s == 0 {
		L = ap
		goto h
	}
	if l3 == 0 {
		q = s
		goto e
	}
	cA = *(*int32)(unsafe.Add(a, uint32(aq)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+16))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = cB - s - 2
	q = s
	goto e
s:
	bb = -1
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bc == 0 {
		L = bb
		goto h
	}
	I = bc
	ap = bb
	aq = l0 + 24
	goto q
t:
	if l3 == 0 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+4)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(l3))) = i
	goto s
g:
	ba = 0
	ct = *(*int32)(unsafe.Add(a, _consts[21]))
	if ct == ba {
		L = ba
		goto h
	}
	c = 0
	goto b
f:
	u = l0 + t
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if cr != 0 {
		q = u
		goto e
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(u)+12)))
	if cs&1 == 0 {
		N = t
		aw = u
		goto B
	}
	S = u
	goto o
y:
	bM = *(*int32)(unsafe.Add(a, uint32(i)+112))
	if bM != 0 {
		goto af
	}
ag:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if bT != 0 {
		goto t
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if bU != 0 {
		goto g
	}
	goto t
ah:
	r = *(*int32)(unsafe.Add(a, uint32(y)))
	p = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if p&14 == 0 {
		goto u
	}
	aR = *(*int32)(unsafe.Add(a, _consts[41]))
	if aR == 0 {
		goto ai
	}
	e = aR
aj:
	bW = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if bW == e {
		goto u
	}
	if p&8 != 0 {
		goto ak
	}
al:
	if p&4 != 0 {
		goto am
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(r)+32))
	af = *(*int32)(unsafe.Add(a, uint32(b0)+20))
	if e == 0 {
		goto an
	}
	aW = 1
	if af == e {
		ag = aW
		goto E
	}
	aX = af
ao:
	B = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	if B != 0 {
		goto ap
	}
aq:
	if B != 0 {
		ag = aW
		goto E
	}
	aY = e
ar:
	C = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	if af != C {
		goto as
	}
at:
	ag = base.B2i32(C != 0)
E:
	aZ = ag
au:
	if aZ == 0 {
		goto g
	}
	h = r
	D = p
v:
	if D&16 != 0 {
		goto s
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if b1 != 0 {
		goto av
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if b2&33554431 != 0 {
		goto aw
	}
	ah = 0
ax:
	a0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if l3 != 0 {
		goto ay
	}
az:
	j = a0
	a1 = ah
	goto M
af:
	aK = i + 88
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aL == 0 {
		goto aA
	}
	U = aL
aB:
	V = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(V+(bP|U)<<2)))
	if aM == -1 {
		goto aC
	}
	W = aM + V
	aN = *(*int32)(unsafe.Add(a, uint32(W)+20))
	if aN == l1 {
		Y = W
		goto F
	}
	w = W
	x = aN
aD:
	bQ = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if bQ != U {
		goto w
	}
	if x == 0 {
		goto w
	}
	aO = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aO != bR {
		goto w
	}
	bS = Fn27942(m, x+16, l1+16, aO)
	a = m.M
	if bS == 0 {
		Y = w
		goto F
	}
w:
	aP = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if aP == -1 {
		goto aE
	}
	X = aP + V
	aQ = *(*int32)(unsafe.Add(a, uint32(X)+20))
	if aQ != l1 {
		w = X
		x = aQ
		goto aD
	}
	Y = X
F:
	y = Y
G:
	if y != 0 {
		goto ah
	}
	goto ag
aA:
	bN = Fn11765(m, l1)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = bO
	goto aB
aC:
	y = 0
	goto G
aE:
	y = 0
	goto G
u:
	h = r
	D = p
	goto v
ai:
	aS = *(*int32)(unsafe.Add(a, _consts[17]))
	if aS != 0 {
		goto aF
	}
aG:
	ac = 0
H:
	e = ac
	goto aj
aF:
	Z = aS
aH:
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if aa != 0 {
		goto aI
	}
aJ:
	aT = *(*int32)(unsafe.Add(a, uint32(Z)+32))
	if aT != 0 {
		Z = aT
		goto aH
	}
	goto aG
aI:
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if bV != 1 {
		ac = ab
		goto H
	}
	if ab != 0 {
		ac = ab
		goto H
	}
	goto aJ
ak:
	z = 0
	if e == z {
		o = z
		goto i
	}
	if e == i {
		o = z
		goto i
	}
	aU = i
aK:
	A = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	if A != 0 {
		goto aL
	}
aM:
	if A == 0 {
		o = z
		goto i
	}
	aV = Fn11323(m, e+88, l1)
	a = m.M
	if aV == 0 {
		goto I
	}
	ad = *(*int32)(unsafe.Add(a, uint32(aV)))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+4)))
	if bX&4 == 0 {
		goto I
	}
	bY = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	if bY == e {
		o = ad
		goto i
	}
I:
	o = 0
i:
	if o != 0 {
		goto aN
	}
aO:
	if p&1 != 0 {
		goto u
	}
	goto al
aL:
	if e != A {
		aU = A
		goto aK
	}
	goto aM
aN:
	ae = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if p&16 != 0 {
		h = o
		D = ae
		goto v
	}
	if ae&16 == 0 {
		h = o
		D = ae
		goto v
	}
	goto aO
am:
	bZ = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if bZ != i {
		goto t
	}
	goto g
an:
	aZ = 0
	goto au
ap:
	if e != B {
		aX = B
		goto ao
	}
	goto aq
as:
	if C != 0 {
		aY = C
		goto ar
	}
	goto at
av:
	if l3 == 0 {
		k = h
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = i
	k = h
	goto z
aw:
	ah = h
	goto ax
ay:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(l3))) = i
	goto az
N:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if E == 0 {
		L = j
		goto h
	}
	ai = l0 + 24
	if j == -1 {
		goto aP
	}
	a2 = -2 - j
	b3 = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if uint32(b3*24) <= uint32(a2) {
		goto j
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(E)+16))
	F = b4 + a2
	G = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if G == l1 {
		q = F
		goto e
	}
	if G == 0 {
		goto j
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(F)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b5 != b6 {
		goto j
	}
	aj = *(*int32)(unsafe.Add(a, uint32(G)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aj != b7 {
		goto j
	}
	a3 = 16
	ak = 0
	if aj == ak {
		ao = ak
		goto J
	}
	al = G + a3
	am = l1 + a3
	a4 = aj
aQ:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if a5 == a6 {
		goto aR
	}
	ao = a5 - a6
J:
	if ao == 0 {
		q = F
		goto e
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = -1
	b8 = *(*int32)(unsafe.Add(a, uint32(ai)))
	I = b8
	ap = j
	aq = ai
	goto q
aP:
	I = E
	ap = -1
	aq = ai
	goto q
aR:
	an = 1
	a7 = a4 - an
	if a7 != 0 {
		al = al + an
		am = am + an
		a4 = a7
		goto aQ
	}
	ao = ak
	goto J
O:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+5)))
	if b9&2 != 0 {
		c = 1
		goto b
	}
	ca = *(*int32)(unsafe.Add(a, uint32(k)))
	t = ca
	goto f
P:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(k)+5)))
	if cc&2 == 0 {
		cg = *(*int32)(unsafe.Add(a, uint32(k)))
		t = cg
		goto f
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = ce
	a9 = 0
	Fn11869(m, a9, 9031341, b)
	a = m.M
	cf = m.ExcPending
	if cf == 0 {
		c = a9
		goto b
	}
a:
	return 0
Q:
	cj = *(*int32)(unsafe.Add(a, _consts[21]))
	if cj != 0 {
		c = 0
		goto b
	}
	ck = *(*int32)(unsafe.Add(a, uint32(k)))
	t = ck
	goto f
R:
	cl = Fn11659(m, b+32)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	H = cl
	goto n
S:
	co = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(co)+16)))
	H = base.B2i32(cp != 1)
	goto n
aa:
	cu = Fn11765(m, l1)
	a = m.M
	cv = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ar = cv
	goto ab
ac:
	s = 0
	goto D
ae:
	s = 0
	goto D
X:
	cC = Fn11659(m, q)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	c = cC
	goto b
Y:
	cE = *(*int32)(unsafe.Add(a, uint32(q)))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(cE)+16)))
	bl = cF
	goto Z
p:
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+212))
	if cU == 0 {
		S = aw
		goto o
	}
	if l2 == 2 {
		c = 0
		goto b
	}
	l = Fn11547(m, l0, l1)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if cW&8 != 0 {
		S = aw
		goto o
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = cX + 1
	cY = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = cY | 8
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	cZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if cZ&64 != 0 {
		goto aS
	}
	bm = 262
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c0 = *(*int32)(unsafe.Add(a, uint32(bn)+212))
	bo = 0
	Fn10032(m, c0, l0, bn, b+16, 1, b+32, bo, bo)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	ax = Fn11659(m, b+16)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	Fn11796(m, b+16)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	if l2 != 1 {
		d = ax
		goto c
	}
	if ax == 0 {
		d = ax
		goto c
	}
	if 16 <= N {
		goto aU
	}
	if 0 <= N {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ay == 0 {
		goto k
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bq == 0 {
		goto aV
	}
	az = bq
aW:
	aA = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	c7 = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	br = *(*int32)(unsafe.Add(a, uint32(aA+(c7|az)<<2)))
	if br == -1 {
		goto aX
	}
	aB = br + aA
	bs = *(*int32)(unsafe.Add(a, uint32(aB)+20))
	if bs == l1 {
		aD = aB
		goto K
	}
	P = aB
	Q = bs
aY:
	c8 = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if c8 != az {
		goto x
	}
	if Q == 0 {
		goto x
	}
	bt = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if bt != c9 {
		goto x
	}
	da = Fn27942(m, Q+16, l1+16, bt)
	a = m.M
	if da == 0 {
		aD = P
		goto K
	}
x:
	bu = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if bu == -1 {
		goto aZ
	}
	aC = bu + aA
	bv = *(*int32)(unsafe.Add(a, uint32(aC)+20))
	if bv != l1 {
		P = aC
		Q = bv
		goto aY
	}
	aD = aC
K:
	R = aD
L:
	if R == 0 {
		goto k
	}
	bw = R
a0:
	f = bw
a1:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if bx != 10 {
		goto a2
	}
	dn = *(*int32)(unsafe.Add(a, uint32(f)))
	f = dn + 8
	goto a1
V:
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cJ = Fn11325(m, 25636660, cI)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	O = cL
	goto W
aS:
	bm = 6
	goto aT
c:
	dH = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = dH & -9
	dI = *(*int32)(unsafe.Add(a, uint32(l0)))
	bE = dI - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = bE
	if bE == 0 {
		goto a3
	}
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if dK&-1008 != 0 {
		c = d
		goto b
	}
	Fn11207(m, l0)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	c = d
	goto b
k:
	aF = 0
	do = *(*int32)(unsafe.Add(a, _consts[21]))
	if do != 0 {
		d = aF
		goto c
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+200))
	if dq == 0 {
		d = aF
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l)))
	if bA&1 != 0 {
		d = aF
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bA | 1
	Fn11552(m, l0, l1, b+16)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	ds = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ds & -2
	g = b + 16
a4:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if base.B2i32(bB != 10) == 0 {
		goto a5
	}
	switch bB - 3 {
	case 0:
		goto l
	case 1:
		goto a6
	case 2:
		goto a7
	case 3:
		goto a8
	case 4:
		goto a9
	case 5:
		goto ba
	case 6:
		goto bb
	default:
	}
bc:
	n = 0
d:
	Fn11796(m, b+16)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	d = n
	goto c
aU:
	bp = l0 + N
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+8)))
	if c4 != 0 {
		bw = bp
		goto a0
	}
	goto k
aV:
	c5 = Fn11765(m, l1)
	a = m.M
	c6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	az = c6
	goto aW
aX:
	R = 0
	goto L
aZ:
	R = 0
	goto L
a2:
	switch bx - 3 {
	case 0:
		goto m
	case 1:
		goto bd
	case 2:
		goto be
	case 3:
		goto bf
	case 4:
		goto bg
	case 5:
		goto bh
	case 6:
		goto bi
	default:
	}
bj:
	d = 0
	goto c
bi:
	dl = *(*int32)(unsafe.Add(a, uint32(f)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+8))
	d = base.B2i32(dm != 0)
	goto c
bh:
	dg = *(*int32)(unsafe.Add(a, uint32(f)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+20))
	di = *(*int32)(unsafe.Add(a, uint32(dh)+72))
	if di == 3283 {
		goto bk
	}
	dj = Fn11660(m, f)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	d = dj
	goto c
bg:
	de = *(*int32)(unsafe.Add(a, uint32(f)))
	df = *(*int32)(unsafe.Add(a, uint32(de)+24))
	d = base.B2i32(df != 0)
	goto c
m:
	d = 1
	goto c
bf:
	by = *(*int32)(unsafe.Add(a, uint32(f)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+12))
	if 1 < uint32(bz) {
		goto m
	}
	aE = 0
	if bz == aE {
		d = aE
		goto c
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(by)+16)))
	if dd == 48 {
		d = aE
		goto c
	}
	goto m
be:
	aI = *(*float64)(unsafe.Add(a, uint32(f)))
	if base.F64_ne(aI, aI) != 0 {
		goto bl
	}
	bG = aI
bm:
	if base.F64_ne(bG, float64(0)) != 0 {
		goto m
	}
	goto bj
bd:
	db = *(*int32)(unsafe.Add(a, uint32(f)))
	d = base.B2i32(db != 0)
	goto c
bl:
	Fn11636(m, 18)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	dX = *(*float64)(unsafe.Add(a, uint32(f)))
	bG = dX
	goto bm
bk:
	d = 1
	goto c
a5:
	dt = *(*int32)(unsafe.Add(a, uint32(g)))
	g = dt + 8
	goto a4
bb:
	dE = *(*int32)(unsafe.Add(a, uint32(g)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+8))
	n = base.B2i32(dF != 0)
	goto d
ba:
	dz = *(*int32)(unsafe.Add(a, uint32(g)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+20))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+72))
	if dB == 3283 {
		goto bn
	}
	dC = Fn11660(m, g)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	n = dC
	goto d
a9:
	dx = *(*int32)(unsafe.Add(a, uint32(g)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+24))
	n = base.B2i32(dy != 0)
	goto d
l:
	n = 1
	goto d
a8:
	bC = *(*int32)(unsafe.Add(a, uint32(g)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	if 1 < uint32(bD) {
		goto l
	}
	aG = 0
	if bD == aG {
		n = aG
		goto d
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+16)))
	if dw == 48 {
		n = aG
		goto d
	}
	goto l
a7:
	aJ = *(*float64)(unsafe.Add(a, uint32(g)))
	if base.F64_ne(aJ, aJ) != 0 {
		goto bo
	}
	bH = aJ
bp:
	if base.F64_ne(bH, float64(0)) != 0 {
		goto l
	}
	goto bc
a6:
	du = *(*int32)(unsafe.Add(a, uint32(g)))
	n = base.B2i32(du != 0)
	goto d
bo:
	Fn11636(m, 18)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	dY = *(*float64)(unsafe.Add(a, uint32(g)))
	bH = dY
	goto bp
bn:
	n = 1
	goto d
a3:
	Fn11591(m, l0)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	c = d
	goto b
T:
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(S)+12)))
	if dN&4 == 0 {
		c = aH
		goto b
	}
	goto U
A:
	dV = Fn11584(m, v, l1, l2, l3)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	c = dV
	goto b
}
func Fn12682(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ay, cp, b, i, cq, ba, cr, cs, bb, ct, cu, az, aA, bc, bd, cv int32
	var v, H, be, I, bf, bg, Q, cw, aB, R, S, f, T, h, g, aC int32
	var ac, d, ad, cx, cy, aD, bh, cz, bi, c, j, A, ae, J, e, w int32
	var cA, U, bj, cB, bk, bl, cC, bm, bn, bo, bp, bq, br, bs, K, L int32
	var cD, bt, bu, bv, bw, aE, bx, cE, by, aF, aG, bz, bA, cF, cG, aH int32
	var cH, cI, cJ, cK, cL, cM, cN, cO, bB, cP, bC, bD, bE, bF, k, l int32
	var s, n, o, p, q, bG, cQ, aI, aJ, aK, aL, aM, aN, bH, bI, bJ int32
	var bK, bL, bM, bN, bO, af, ag, ah, ai, aj, ak, al, am, an, bP, aO int32
	var B, x, r, C, t, y, u, D, z, E, cR, cS, aP, N, F, cT int32
	var bQ, bR, bS, G, V, cU, bT, bU, bV, bW, bX, bY, bZ, ao, W, ap int32
	var b0, aQ, aq, ar, cV, cW, cX, cY, b1, b2, b3, aR, aS, b4, cZ, b5 int32
	var b6, as, aT, b7, b8, X, Y, aU, Z, c0, b9, ca, c1, cb, c2, aa int32
	var aV, cc, c3, at, cd, c4, aW, au, c5, ce, c6, c7, O, aX, c8, c9 int32
	var av, da, aY, cf, cg, ch, ci, db, dc, cj, aZ, a0, a1, a2, a3, ck int32
	var dd, P, ab, a4, aw, a5, de, ax, df, dg, cl, cm, dh, a6, a7, a8 int32
	var a9, cn, co int32
	_, _ = cx, cT
	ay = 0
	cp = m.G0
	b = cp - 32
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cq = *(*int32)(unsafe.Add(a, uint32(i)+52))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if ba != 0 {
		goto u
	}
	cs = *(*int32)(unsafe.Add(a, _consts[42]))
	bb = m.T0[cs].(func(*base.Module, int32) int32)(m, 501)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if bb != 0 {
		az = bb
		aA = 500
		goto i
	}
	Fn12324(m, l0)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	cn = ay
	co = b
v:
	m.G0 = co + 32
	return cn
i:
	bc = *(*int32)(unsafe.Add(a, uint32(i)+32))
	bd = *(*int32)(unsafe.Add(a, uint32(i)+28))
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if 1 < cv {
		goto w
	}
	v = ay
	H = az
	be = bc
	I = aA
	bf = bd
	bg = cq & 64
x:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Q
	cw = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(i)+16))
	R = aB
	S = cw - aB
	f = Q
	T = Q
	h = 9355702
	g = Q
	aC = be
	ac = aB
	d = bf
	ad = bg
y:
	if ad != 0 {
		goto z
	}
	if 64 < uint32(S) {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = R
	cx = Fn12331(m, l0)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bh = ac - R + aD
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = bh
	cz = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bi = cz - aD
	c = aD
	j = bi
	A = bh
	ae = base.B2i32(S == bi)
j:
	J = 1
	if j == 0 {
		bP = aC
		goto k
	}
	e = aC + 1
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if 63 < uint32(w) {
		goto d
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l1+int32(uint32(w)>>3)&28)))
	if int32(uint32(cA)>>(uint(w)%32))&1 == 0 {
		goto d
	}
	if l2 == 0 {
		bP = e
		goto k
	}
	U = 0
	if j == 1 {
		goto B
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cB != 45 {
		goto d
	}
	if uint32(j) < 3 {
		goto C
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if bk != 33 {
		goto D
	}
	bl = 3
	if j == bl {
		B = U
		x = c
		r = f
		C = h
		t = g
		y = bl
		u = e
		D = J
		z = d
		E = 1
		goto c
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if cC != 62 {
		goto d
	}
	B = U
	x = c
	r = f
	C = h
	t = g
	y = 4
	u = e
	D = J
	z = d
	E = 1
c:
	if t <= 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	if r&-32 == 128 {
		goto F
	}
	aP = 65533
	if r <= 0 {
		F = aP
		goto g
	}
	if 1114111 < uint32(r) {
		F = aP
		goto g
	}
	if r&2147481600 == 55296 {
		F = aP
		goto g
	}
	N = r
G:
	if N < 128 {
		goto H
	}
	if uint32(N) < 2048 {
		goto I
	}
	F = N
g:
	cT = base.B2i32(uint32(F) < 65536)
	if uint32(F) < 65536 {
		goto J
	}
	bQ = 240
K:
	if uint32(F) < 65536 {
		goto L
	}
	bR = 18
M:
	bS = bQ
	G = F
	V = bR
N:
	cU = int32(uint32(G)>>(uint(V)%32)) | bS
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(cU)
	bT = 2
	bU = V - bT
	bV = base.I32_div_u_s(bU&255, int32(6))
	bW = bV + bT
	bX = 1
	bY = bV + bX
	bZ = bY & 3
	if 18 <= uint32(bU) {
		goto O
	}
	b2 = bX
	b3 = V
P:
	aR = b + 28 + b2
	aS = b3 - 6
	b4 = bZ
Q:
	cZ = int32(uint32(G)>>(uint(aS)%32))&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(cZ)
	b5 = 1
	b6 = b4 - b5
	if b6 != 0 {
		aR = aR + b5
		aS = aS - 6
		b4 = b6
		goto Q
	}
	as = bW
l:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = as
	aT = x - t
	b7 = b + 28
	b8 = t
	X = as
R:
	Y = aT - A
	aU = Y + X
	if uint32(l4-v) < uint32(aU) {
		goto S
	}
	if uint32(aU) <= uint32(I-v) {
		goto T
	}
	b9 = 1
	ca = (aU + v) << (uint(b9) % 32)
	c1 = *(*int32)(unsafe.Add(a, _consts[43]))
	cb = m.T0[c1].(func(*base.Module, int32, int32) int32)(m, H, ca|b9)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	if cb == 0 {
		cl = H
		cm = I
		goto m
	}
	aa = cb
	aV = ca
U:
	cc = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if aT != A {
		goto V
	}
	at = v
	cd = cc
W:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = cd + b8
	if 0 < X {
		goto X
	}
	aW = at
Y:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(au)+52)))
	if c5&64 != 0 {
		goto e
	}
	ce = *(*int32)(unsafe.Add(a, uint32(au)+16))
	c6 = *(*int32)(unsafe.Add(a, uint32(au)+12))
	if ce-c6 < 501 {
		goto e
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(au)+20))
	if 499 < c7-ce {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aX = *(*int32)(unsafe.Add(a, uint32(O)))
	if aX == 0 {
		goto e
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(O)+16))
	c9 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	av = c8 - c9
	if uint32(av) < 81 {
		goto e
	}
	da = *(*int32)(unsafe.Add(a, uint32(aX)+16))
	aY = Fn12136(m, da, av-80)
	a = m.M
	if aY != 0 {
		goto Z
	}
	ci = av
aa:
	db = *(*int32)(unsafe.Add(a, uint32(aX)+16))
	Fn12148(m, db, O, ci)
	a = m.M
e:
	if D == 0 {
		goto ab
	}
	if E != 0 {
		goto ac
	}
	cj = u
ad:
	P = aW
	ab = aa
	a4 = cj
	aw = aV
	a5 = z
n:
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = a4
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = a5
	de = *(*int32)(unsafe.Add(a, _consts[42]))
	ax = m.T0[de].(func(*base.Module, int32) int32)(m, P+1)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	if ax == 0 {
		cl = ab
		cm = aw
		goto m
	}
	if P != 0 {
		goto ae
	}
af:
	dg = 0
	*(*uint8)(unsafe.Add(a, uint32(ax+P))) = uint8(dg)
	a6 = ax
	a7 = b
	a8 = ab
	a9 = aw
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = a9
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = a8
	cn = a6
	co = a7
	goto v
u:
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	az = ba
	aA = cr
	goto i
a:
	return 0
m:
	Fn12324(m, l0)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	a6 = 0
	a7 = b
	a8 = cl
	a9 = cm
	goto o
w:
	P = ay
	ab = az
	a4 = bc
	aw = aA
	a5 = bd
	goto n
ag:
	P = aZ
	ab = a0
	a4 = a1
	aw = a2
	a5 = a3
	goto n
p:
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if dd < 2 {
		v = aZ
		H = a0
		be = a1
		I = a2
		bf = a3
		bg = ck
		goto x
	}
	goto ag
k:
	aO = 0
	B = aO
	x = c
	r = f
	C = h
	t = g
	y = aO
	u = bP
	D = J
	z = d
	E = aO
	goto c
f:
	B = af
	x = ag
	r = ah
	C = ai
	t = aj
	y = ak
	u = al
	D = am
	z = an
	E = 0
	goto c
q:
	af = bH
	ag = bI
	ah = bJ
	ai = bK
	aj = bL
	ak = bO
	al = bM
	am = 0
	an = bN
	goto f
ah:
	bH = 0
	bI = aI
	bJ = aJ
	bK = aK
	bL = aL
	bM = aM
	bN = aN
	bO = -1
	goto q
z:
	c = R
	j = S
	A = ac
	ae = ad
	goto j
A:
	c = R
	j = S
	A = ac
	ae = ad
	goto j
d:
	if T != 0 {
		goto ai
	}
	switch w {
	case 0:
		goto aj
	default:
	case 10:
		goto ak
	case 13:
		goto al
	case 38:
		goto am
	}
	if 0 <= base.I32_extend8_s(w) {
		goto an
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(i)+52)))
	if cG&1 == 0 {
		goto ao
	}
	bB = Fn12689(m, l0, c, j)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	if 0 < bB {
		k = bB
		l = f
		s = 0
		n = h
		o = g
		p = e
		q = d
		goto b
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3
	bC = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bC
	af = bC
	ag = c
	ah = f
	ai = 8388673
	aj = g
	ak = -1
	al = e
	am = 0
	an = d
	goto f
B:
	bj = 1
	B = U
	x = c
	r = f
	C = h
	t = g
	y = bj
	u = e
	D = J
	z = d
	E = bj
	goto c
C:
	B = U
	x = c
	r = f
	C = h
	t = g
	y = 2
	u = e
	D = J
	z = d
	E = 1
	goto c
D:
	if bk != 62 {
		goto d
	}
	B = U
	x = c
	r = f
	C = h
	t = g
	y = 3
	u = e
	D = J
	z = d
	E = 1
	goto c
h:
	goto ah
b:
	bG = k + c
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if cQ < 2 {
		R = bG
		S = j - k
		f = l
		T = s
		h = n
		g = o
		aC = p
		ac = A
		d = q
		ad = ae
		goto y
	}
	aI = bG
	aJ = l
	aK = n
	aL = o
	aM = p
	aN = q
	goto h
ai:
	bm = w - 48
	if 9 < uint32(bm&255) {
		goto ap
	}
	bo = bm
aq:
	bp = bo + f*T
	if 1114112 <= bp {
		goto ar
	}
	bq = bp
as:
	br = 1
	k = br
	l = bq
	s = T
	n = h
	o = g + br
	p = e
	q = d
	goto b
r:
	bs = base.B2i32(w == 59)
	aI = c + bs
	aJ = f
	aK = h
	aL = g + bs
	aM = e
	aN = d
	goto h
ap:
	if T != 16 {
		goto r
	}
	bn = w | 32
	if 5 < uint32(bn-97) {
		goto r
	}
	bo = bn - 87
	goto aq
ar:
	bq = 1114112
	goto as
s:
	k = bE
	l = f
	s = 0
	n = bF
	o = g
	p = e
	q = d
	goto b
at:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bD
	bE = K
	bF = bD
	goto s
al:
	aG = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aG
	bz = -1
	bA = 0
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cF == 10 {
		af = aG
		ag = c
		ah = f
		ai = h
		aj = g
		ak = bz
		al = e
		am = bA
		an = d
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	af = aG
	ag = c
	ah = f
	ai = 9355080
	aj = g
	ak = bz
	al = e
	am = bA
	an = d
	goto f
ak:
	aF = 1
	k = aF
	l = f
	s = 0
	n = h
	o = g
	p = aF
	q = d + aF
	goto b
am:
	K = 1
	L = 0
	if l3 == L {
		k = K
		l = f
		s = L
		n = h
		o = g
		p = e
		q = d
		goto b
	}
	if j == 1 {
		goto t
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cD != 35 {
		goto t
	}
	if uint32(j) < 3 {
		k = K
		l = f
		s = L
		n = h
		o = g
		p = e
		q = d
		goto b
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if bt&223 == 88 {
		goto au
	}
	if 9 < uint32((bt-48)&255) {
		k = K
		l = f
		s = L
		n = h
		o = g
		p = e
		q = d
		goto b
	}
	bw = 2
	k = bw
	l = 0
	s = 10
	n = h
	o = bw
	p = e
	q = d
	goto b
t:
	aE = 1
	bx = Fn12690(m, c+aE, j-aE, aE, b+20, b+24)
	a = m.M
	if bx == 0 {
		goto at
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	by = cE + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = by
	bH = by
	bI = c
	bJ = f
	bK = bx
	bL = g
	bM = e
	bN = d
	bO = -1
	goto q
au:
	if j == 3 {
		k = K
		l = f
		s = L
		n = h
		o = g
		p = e
		q = d
		goto b
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if 10 <= uint32((bu-48)&255) {
		goto av
	}
aw:
	bv = 3
	k = bv
	l = 0
	s = 16
	n = h
	o = bv
	p = e
	q = d
	goto b
av:
	if 5 < uint32((bu|32-97)&255) {
		k = K
		l = f
		s = L
		n = h
		o = g
		p = e
		q = d
		goto b
	}
	goto aw
an:
	bE = 1
	bF = h
	goto s
ao:
	if uint32(A) < uint32(c) {
		aI = c
		aJ = f
		aK = h
		aL = g
		aM = e
		aN = d
		goto h
	}
	aH = Fn12691(m, l0)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if aH == 0 {
		goto ax
	}
	Fn12340(m, l0, aH)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, _consts[44]))
	m.T0[cK].(func(*base.Module, int32))(m, aH)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
ay:
	cM = *(*int32)(unsafe.Add(a, uint32(i)+52))
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = cM | 1
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+52))
	aZ = v
	a0 = H
	a1 = e
	a2 = I
	a3 = d
	ck = cO & 64
	goto p
ax:
	Fn12337(m, l0, 31)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto ay
E:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aT = x
	b7 = C
	b8 = B
	X = cR
	goto R
I:
	bS = 192
	G = N
	V = 6
	goto N
H:
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(N)
	as = 1
	goto l
F:
	cS = int32(*(*int16)(unsafe.Add(a, uint32(r<<1)+uint32(_consts[45]))))
	N = cS
	goto G
J:
	bQ = 224
	goto K
L:
	bR = 12
	goto M
O:
	ao = 0
	W = V
az:
	ap = b + 28 + ao
	b0 = 4
	aQ = W - 24
	aq = 63
	ar = 128
	cV = int32(uint32(G)>>(uint(aQ)%32))&aq | ar
	*(*uint8)(unsafe.Add(a, uint32(ap+b0))) = uint8(cV)
	cW = int32(uint32(G)>>(uint(W-18)%32))&aq | ar
	*(*uint8)(unsafe.Add(a, uint32(ap+3))) = uint8(cW)
	cX = int32(uint32(G)>>(uint(W-12)%32))&aq | ar
	*(*uint8)(unsafe.Add(a, uint32(ap+2))) = uint8(cX)
	cY = int32(uint32(G)>>(uint(W-6)%32))&aq | ar
	*(*uint8)(unsafe.Add(a, uint32(ap+1))) = uint8(cY)
	b1 = ao + b0
	if bY&124 != b1 {
		ao = b1
		W = aQ
		goto az
	}
	if bZ == 0 {
		as = bW
		goto l
	}
	b2 = ao + 5
	b3 = aQ
	goto P
S:
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	Z = 0
	Fn12326(m, l0, 5, 114, 2, Z, Z, Z, Z, 9317441, b)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	a6 = Z
	a7 = b
	a8 = H
	a9 = I
	goto o
T:
	aa = H
	aV = I
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = Y + cc
	if Y != 0 {
		goto aA
	}
aB:
	c3 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	at = Y + v
	cd = c3
	goto W
aA:
	base.MemoryCopy(m, aa+v, A, Y)
	goto aB
X:
	if X != 0 {
		goto aC
	}
aD:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aW = c4 + at
	goto Y
aC:
	base.MemoryCopy(m, aa+at, b7, X)
	goto aD
Z:
	cf = *(*int32)(unsafe.Add(a, uint32(O)+36))
	cg = cf + aY
	if uint32(cg) < uint32(cf) {
		goto aE
	}
	ch = cg
aF:
	*(*int32)(unsafe.Add(a, uint32(O)+36)) = ch
	ci = av - aY
	goto aa
aE:
	ch = -1
	goto aF
ab:
	aZ = aW
	a0 = aa
	a1 = u
	a2 = aV
	a3 = z
	ck = ae
	goto p
ac:
	dc = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = dc + y
	cj = y + u
	goto ad
ae:
	base.MemoryCopy(m, ax, ab, P)
	goto af
}
func Fn12783(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, d, j, y, z, A, k, B, l, n, b, C, D, e, E, F int32
	var G, g, o, H, I, J, K, L, h, N, p, q, O, P, Q, r int32
	var R, S, T, s, U, t, u, c, V, W, f, X, Y, Z, i, v int32
	var aa, ab, ac, ad, ae, w, af, ag int32
	x = m.G0
	d = x - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	y = Fn12816(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto g
	}
	if l1 == 0 {
		goto h
	}
	p = l1
i:
	q = -1
	Fn12788(m, l0, j, 0, p, q, q)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	m.G0 = d + 32
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if P != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	r = Q
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	R = Fn12816(m, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if T != 0 {
		goto c
	}
	s = 1450
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = s
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = 8907515
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	c = 0
	V = Fn12213(m, c, c, c, c, c, 14, s, 3, c, u, t, c, U-t, 9312576, d)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if 0 <= V {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	f = 0
	Fn12202(m, f, f, f, 14, f)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
c:
	Fn12817(m, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if i == 0 {
		goto d
	}
	if i == 124 {
		goto d
	}
	if i != 41 {
		v = 0
		goto l
	}
d:
	v = l1
l:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ab = Fn12806(m, l0, r, v, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab < 0 {
		goto m
	}
	w = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = w
	af = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ag == w {
		r = af
		goto k
	}
	goto b
a:
	return
g:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if A != 0 {
		goto e
	}
	k = 1450
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = 8907515
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	b = 0
	C = Fn12213(m, b, b, b, b, b, 14, k, 3, b, n, l, b, B-l, 9312576, d+16)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if 0 <= C {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	e = 0
	Fn12202(m, e, e, e, 14, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
e:
	Fn12817(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if g == 0 {
		goto f
	}
	if g == 124 {
		goto f
	}
	if g != 41 {
		o = 0
		goto n
	}
f:
	o = l1
n:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	I = Fn12806(m, l0, j, o, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if 0 <= I {
		goto j
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Fn12792(m, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	goto b
h:
	h = Fn12782(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = h
	p = h
	goto i
m:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Fn12792(m, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	goto b
}
func Fn12816(m *base.Module, l0 int32) int32 {
	a := m.M
	var aH, b, g, i, u, y, z, aI, aJ, aK, Z, aL, L, aM, aa, aN int32
	var aO, ab, aP, ac, aQ, N, j, ad, aR, ae, af, p, aS, aT, A, aU int32
	var ag, O, ah, aV, e, aW, B, aX, ai, aj, h, k, v, C, D, aY int32
	var aZ, a0, ak, a1, P, a2, al, a3, a4, am, a5, an, a6, Q, w, ao int32
	var a7, ap, aq, q, a8, a9, E, ba, bb, bc, bd, ar, be, as, at, au int32
	var av, r, bf, bg, F, bh, bi, R, bj, aw, bk, ax, S, bl, ay, bm int32
	var T, bn, bo, az, bp, U, V, bq, W, br, bs, X, bt, aA, G, bu int32
	var bv, aB, aC, aD, s, bw, bx, H, by, bz, c, bA, I, bB, bC, x int32
	var bD, f, bE, J, bF, bG, Y, bH, aE, aF, aG, t, bI, bJ, K, bK int32
	var bL, d int32
	var l, n, o int64
	aH = m.G0
	b = aH - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 4
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = b + 76
	if g == 0 {
		goto k
	}
	if i == 0 {
		goto k
	}
	u = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	y = u & 255
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 0 <= u {
		goto r
	}
	if z < 2 {
		goto b
	}
	aI = int32(*(*int8)(unsafe.Add(a, uint32(g)+1)))
	if -65 < aI {
		goto b
	}
	if uint32(u) <= 4294967263 {
		goto s
	}
	if z == 2 {
		goto b
	}
	aK = int32(*(*int8)(unsafe.Add(a, uint32(g)+2)))
	if -65 < aK {
		goto b
	}
	if uint32(u) <= 4294967279 {
		goto t
	}
	if uint32(z) < 4 {
		goto b
	}
	aN = int32(*(*int8)(unsafe.Add(a, uint32(g)+3)))
	if -65 < aN {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 4
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	ab = y<<18&1835008 | aO&63<<12
	if uint32(ab-1114112) < 4293918720 {
		goto b
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	ac = 63
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	j = aP&ac | aQ&ac<<6 | ab
f:
	if j < 0 {
		goto u
	}
	if j&2147483644 == 40 {
		goto e
	}
	switch j - 46 {
	case 0, 17, 45, 46, 47:
		goto e
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44:
		goto l
	default:
	}
	if j == 124 {
		goto e
	}
	if j != 0 {
		goto l
	}
e:
	ag = 0
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	switch ah - 40 {
	case 0:
		goto v
	case 1, 2, 3, 4, 5:
		d = ag
		goto c
	case 6:
		goto m
	default:
	}
	switch ah - 91 {
	case 0:
		goto w
	case 1:
		goto m
	default:
		d = ag
	}
c:
	m.G0 = b + 80
	return d
g:
	d = 1
	goto c
m:
	Fn12819(m, l0)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto g
w:
	x = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = O + x
	bD = *(*int32)(unsafe.Add(a, _consts[42]))
	f = m.T0[bD].(func(*base.Module, int32) int32)(m, 64)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if f == 0 {
		goto x
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(f))) = o
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = o
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = o
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = o
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 3
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = f
	Fn12818(m, l0)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if bH == 93 {
		goto y
	}
	aE = 1450
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	aG = 8906892
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aG
	t = 0
	bI = Fn12213(m, t, t, t, t, t, 14, aE, 3, t, aG, aF, t, Y-aF, 9312576, b+32)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if 0 <= bI {
		d = x
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	K = 0
	Fn12202(m, K, K, K, 14, K)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	d = x
	goto c
v:
	ar = O + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ar
	be = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if 50 <= be {
		goto z
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	R = Fn12782(m, l0)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if R != 0 {
		goto A
	}
B:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	S = Fn12782(m, l0)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if S != 0 {
		goto C
	}
D:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = T
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = T
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bo + 1
	az = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Fn12783(m, l0, T)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if bq == 124 {
		goto E
	}
	G = V
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = U
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bu - 1
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if bv == 41 {
		goto G
	}
	aB = 1450
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	aD = 9270800
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aD
	s = 0
	bw = Fn12213(m, s, s, s, s, s, 14, aB, 3, s, aD, aC, s, G-aC, 9312576, b+16)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if 0 <= bw {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	H = 0
	Fn12202(m, H, H, H, 14, H)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
n:
	bz = *(*int32)(unsafe.Add(a, _consts[42]))
	c = m.T0[bz].(func(*base.Module, int32) int32)(m, 64)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if c == 0 {
		goto H
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(c))) = n
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ax
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = az
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = bn
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bC
	goto g
l:
	aV = *(*int32)(unsafe.Add(a, _consts[42]))
	e = m.T0[aV].(func(*base.Module, int32) int32)(m, 64)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if e == 0 {
		goto I
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(e))) = l
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = l
	ai = 2
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 4
	aj = -1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = b + 76
	if h == 0 {
		goto o
	}
	if k == 0 {
		goto o
	}
	v = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	C = v & 255
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if 0 <= v {
		goto J
	}
	if D < 2 {
		goto d
	}
	aY = int32(*(*int8)(unsafe.Add(a, uint32(h)+1)))
	if -65 < aY {
		goto d
	}
	if uint32(v) <= 4294967263 {
		goto K
	}
	if D == 2 {
		goto d
	}
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(h)+2)))
	if -65 < a0 {
		goto d
	}
	if uint32(v) <= 4294967279 {
		goto L
	}
	if uint32(D) < 4 {
		goto d
	}
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(h)+3)))
	if -65 < a3 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 4
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	am = C<<18&1835008 | a4&63<<12
	if uint32(am-1114112) < 4293918720 {
		goto d
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+3)))
	an = 63
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	w = a5&an | a6&an<<6 | am
h:
	if w < 0 {
		goto M
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(bb)+32)) = w
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bc + bd
	goto g
i:
	j = N
	goto f
p:
	N = -1
	goto i
b:
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	goto p
k:
	if i == 0 {
		goto p
	}
	goto b
r:
	if z <= 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	j = y
	goto f
s:
	if uint32(u) < 4294967234 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 2
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	j = y<<6&1984 | aJ&63
	goto f
t:
	*(*int32)(unsafe.Add(a, uint32(i))) = 3
	Z = y << 12 & 61440
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	L = Z | aL&63<<6
	if uint32(L) < 2048 {
		goto b
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	aa = L | aM&63
	if uint32(L) < 55296 {
		N = aa
		goto i
	}
	if uint32(Z) < 57344 {
		goto b
	}
	N = aa
	goto i
u:
	ad = 1450
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ad
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	af = 9164257
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = af
	p = 0
	aS = Fn12213(m, p, p, p, p, p, 14, ad, 3, p, af, ae, p, aR-ae, 9312576, b+48)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if 0 <= aS {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	A = 0
	Fn12202(m, A, A, A, 14, A)
	a = m.M
	aU = m.ExcPending
	if aU == 0 {
		goto e
	}
a:
	return 0
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	B = 0
	Fn12202(m, B, B, B, 14, B)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	d = -1
	goto c
j:
	w = Q
	goto h
q:
	Q = -1
	goto j
d:
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	goto q
o:
	if k == 0 {
		goto q
	}
	goto d
J:
	if D <= 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	w = C
	goto h
K:
	if uint32(v) < 4294967234 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 2
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	w = C<<6&1984 | aZ&63
	goto h
L:
	*(*int32)(unsafe.Add(a, uint32(k))) = 3
	ak = C << 12 & 61440
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	P = ak | a1&63<<6
	if uint32(P) < 2048 {
		goto d
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	al = P | a2&63
	if uint32(P) < 55296 {
		Q = al
		goto j
	}
	if uint32(ak) < 57344 {
		goto d
	}
	Q = al
	goto j
M:
	ao = 1450
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ao
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	aq = 9164257
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aq
	q = 0
	a8 = Fn12213(m, q, q, q, q, q, 14, ao, 3, q, aq, ap, q, a7-ap, 9312576, b - -64)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if 0 <= a8 {
		d = aj
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	E = 0
	Fn12202(m, E, E, E, 14, E)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	d = aj
	goto c
z:
	as = 1450
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = as
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	au = 8935093
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	av = -1
	r = 0
	bf = Fn12213(m, r, r, r, r, r, 14, as, 3, r, au, at, r, ar-at, 9312576, b)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if 0 <= bf {
		d = av
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	F = 0
	Fn12202(m, F, F, F, 14, F)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	d = av
	goto c
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = R
	aw = -1
	Fn12788(m, l0, bi, 0, R, aw, aw)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = S
	ay = -1
	Fn12788(m, l0, ax, 0, S, ay, ay)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto D
E:
	W = V
N:
	br = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if br == 0 {
		goto O
	}
	aA = W
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = U
	G = aA
	goto F
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = az
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = W + 1
	Fn12783(m, l0, U)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if bt == 124 {
		W = X
		goto N
	}
	aA = X
	goto P
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = G + 1
	goto n
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	I = 0
	Fn12202(m, I, I, I, 14, I)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	d = -1
	goto c
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	J = 0
	Fn12202(m, J, J, J, 14, J)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	d = x
	goto c
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Y + 1
	d = x
	goto c
}
func Fn13438(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ai, aG, bC, n, aH, j, t, aI, k, h, u, v, w, I, J, K int32
	var L, N, o, g, O, aj, P, aJ, aK, bD, bE, aL, bF, aM, Q, aN int32
	var bG, aO, R, aP, bH, bI, bJ, bK, aQ, ak, bL, aR, al, aS, am, bM int32
	var bN, aT, aU, S, aV, bO, bP, bQ, bR, aW, an, bS, aX, ao, aY, aZ int32
	var bT, bU, a0, a1, i, ap, a2, x, aq, a3, y, ar, a4, z, as, a5 int32
	var A, at, a6, a7, p, bV, bW, T, U, q, B, a8, a9, V, C, D int32
	var ba, au, av, bb, bc, bd, be, c, b, d, bf, l, bX, bY, bZ, b0 int32
	var b1, b2, b3, b4, b5, W, aw, bg, b6, X, ax, bh, b7, Y, ay, bi int32
	var bj, b8, Z, az, bk, E, b9, bl, ca, bm, aA, e, f, aa, ab, cb int32
	var aB, ac, bn, cc, cd, ce, cf, bo, aC, cg, bp, aD, bq, ad, br, ch int32
	var ci, cj, ck, bs, aE, cl, bt, aF, ae, cm, cn, bu, co, cp, cq, af int32
	var F, ag, bv, bw, bx, by, G, ah, bz, bA, H, r, s, bB int32
	ai = l0
	aG = 1
y:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	n = ai
	aH = bC
	j = aG
z:
	t = 0
	switch aH & 255 {
	case 0:
		bB = j
		goto k
	default:
		k = n
		h = 1
		u = t
	case 32, 44, 58, 59:
		goto A
	case 33:
		goto B
	case 43:
		goto C
	case 45:
		goto D
	case 64:
		goto E
	}
e:
	v = 0
	w = v
	I = t
	J = v
	K = v
	L = v
	N = v
	o = k
F:
	g = 0
G:
	O = g + o
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if uint32((aj&223-65)&255) < 26 {
		goto f
	}
	if uint32((aj-48)&255) < 10 {
		goto f
	}
	P = aj & 255
	aJ = P - 45
	if int32(1)<<(uint(aJ)%32)&65539 != 0 {
		goto H
	}
	aK = 0
I:
	if aK != 0 {
		goto f
	}
	if P == 95 {
		goto f
	}
	if g != 0 {
		goto J
	}
	Fn14959(m)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto c
	}
	Fn14960(m, 8982751, 991, 8580812)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto c
	}
	aL = 0
	Fn14961(m, 20, 280, aL, aL)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto c
	}
	return 0
K:
	return bB
k:
	goto K
d:
	if r&255 != 0 {
		n = H
		aH = r
		j = s
		goto z
	}
	bB = s
	goto k
b:
	bx = g + o
	if P == 43 {
		goto L
	}
	by = bx
M:
	G = by
N:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	bz = ah - 32
	if int32(1)<<(uint(bz)%32)&201330689 != 0 {
		goto O
	}
	bA = 0
P:
	if bA != 0 {
		H = G
		r = ah
		s = j
		goto d
	}
	if ah == 0 {
		H = G
		r = ah
		s = j
		goto d
	}
	G = G + 1
	goto N
g:
	F = g + o
Q:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	bv = ag - 32
	if int32(1)<<(uint(bv)%32)&201330689 != 0 {
		goto R
	}
	bw = 0
S:
	if bw != 0 {
		H = F
		r = ag
		s = af
		goto d
	}
	if ag == 0 {
		H = F
		r = ag
		s = af
		goto d
	}
	F = F + 1
	goto Q
l:
	af = 0
	goto g
T:
	cp = Fn13437(m, l1, l2)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto c
	}
	if cp != 0 {
		af = j
		goto g
	}
	goto l
A:
	ai = n + 1
	aG = j
	goto y
E:
	aI = 1
	k = n + aI
	h = 5
	u = aI
	goto e
B:
	k = n + 1
	h = 2
	u = t
	goto e
C:
	k = n + 1
	h = 4
	u = t
	goto e
D:
	k = n + 1
	h = 3
	u = t
	goto e
U:
	aB = 1154
	switch g - 8 {
	case 0:
		goto V
	default:
		ae = aB
	case 2:
		goto W
	}
h:
	Fn14959(m)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto c
	}
	Fn14960(m, 8982751, ae, 8580812)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto c
	}
	bu = 0
	Fn14961(m, 20, 280, bu, bu)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto c
	}
	goto l
X:
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	ba = base.B2i32(h != 3) & base.B2i32(h != 6)
	if ba != 0 {
		goto Y
	}
	au = D
Z:
	if au == 0 {
		goto aa
	}
	if ba != 0 {
		goto ab
	}
	av = C
ac:
	if av == 0 {
		goto ad
	}
	bb = 16
	if h == 3 {
		goto ae
	}
	bc = 12
af:
	if h == 6 {
		goto ag
	}
	bd = bc
ah:
	be = V & 31
	c = D
	b = av
	d = C
ai:
	bf = *(*int32)(unsafe.Add(a, uint32(b+bd)))
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if B == 0 {
		goto m
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if B == bX {
		goto m
	}
	e = c
	f = d
a:
	if b == au {
		aa = e
		ab = f
		goto i
	}
	if bf != 0 {
		c = e
		b = bf
		d = f
		goto ai
	}
	aa = e
	ab = f
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = aa
	*(*int32)(unsafe.Add(a, uint32(l2))) = ab
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	H = O
	r = cb
	s = j
	goto d
J:
	if u != 0 {
		goto U
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aM == 0 {
		goto b
	}
	Q = l3
	aN = aM
aj:
	bG = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	aO = 0
	if g == aO {
		goto ak
	}
	R = aO
al:
	aP = o + R
	bH = int32(*(*int8)(unsafe.Add(a, uint32(aP))))
	bI = Fn15801(m, bH)
	a = m.M
	bJ = int32(*(*int8)(unsafe.Add(a, uint32(bG+R))))
	bK = Fn15801(m, bJ)
	a = m.M
	aQ = bI - bK
	if aQ != 0 {
		al = aQ
		goto n
	}
	ak = 0
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if bL == ak {
		al = ak
		goto n
	}
	aR = R + 1
	if uint32(aR) < uint32(g) {
		R = aR
		goto al
	}
	al = ak
n:
	aS = al
am:
	am = *(*int32)(unsafe.Add(a, uint32(Q)))
	if aS == 0 {
		goto an
	}
ao:
	aT = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if aT == 0 {
		goto o
	}
	aU = 0
	if g == aU {
		goto ap
	}
	S = aU
aq:
	aV = o + S
	bO = int32(*(*int8)(unsafe.Add(a, uint32(aV))))
	bP = Fn15801(m, bO)
	a = m.M
	bQ = int32(*(*int8)(unsafe.Add(a, uint32(aT+S))))
	bR = Fn15801(m, bQ)
	a = m.M
	aW = bP - bR
	if aW != 0 {
		ao = aW
		goto p
	}
	an = 0
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if bS == an {
		ao = an
		goto p
	}
	aX = S + 1
	if uint32(aX) < uint32(g) {
		S = aX
		goto aq
	}
	ao = an
p:
	aY = ao
ar:
	if aY != 0 {
		goto o
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(Q)))
	bT = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(bT+g))))
	if bU == 0 {
		i = aZ
		goto q
	}
o:
	a0 = Q + 4
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if a1 != 0 {
		Q = a0
		aN = a1
		goto aj
	}
	goto b
f:
	g = g + 1
	goto G
H:
	aK = base.B2i32(uint32(aJ) <= 16)
	goto I
c:
	return 0
as:
	ap = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if ap == 0 {
		x = I
		goto r
	}
	if I == 0 {
		goto at
	}
	a2 = ap & I
	if a2 == 0 {
		goto b
	}
	x = a2
r:
	aq = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if aq == 0 {
		y = K
		goto s
	}
	if K == 0 {
		goto au
	}
	a3 = aq & K
	if a3 == 0 {
		goto b
	}
	y = a3
s:
	ar = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if ar == 0 {
		z = L
		goto t
	}
	if L == 0 {
		goto av
	}
	a4 = ar & L
	if a4 == 0 {
		goto b
	}
	z = a4
t:
	as = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if as == 0 {
		A = N
		goto u
	}
	if N == 0 {
		goto aw
	}
	a5 = as & N
	if a5 == 0 {
		goto b
	}
	A = a5
u:
	at = *(*int32)(unsafe.Add(a, uint32(i)+48))
	a6 = at & 31
	if a6 == 0 {
		goto ax
	}
	if J&31 == 0 {
		p = a6
		goto v
	}
	a7 = (at | -32) & J
	if a7&31 == 0 {
		goto b
	}
	p = a7
v:
	bV = *(*int32)(unsafe.Add(a, uint32(i)))
	if bV != 0 {
		goto ay
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if U == T {
		q = w
		B = T
		goto j
	}
	if w == 0 {
		goto az
	}
	if w != U {
		goto b
	}
	q = U
	B = T
j:
	a8 = 32
	if p&a8 != 0 {
		goto aA
	}
	a9 = p | a8
aB:
	if int32(uint32(at&32)>>5) != 0 {
		goto aC
	}
	V = p
aD:
	if P == 43 {
		w = q
		I = x
		J = V
		K = y
		L = z
		N = A
		o = O + 1
		goto F
	}
	goto X
q:
	goto as
ak:
	aS = 0
	goto am
an:
	bM = *(*int32)(unsafe.Add(a, uint32(am)+4))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(bM+g))))
	if bN == 0 {
		i = am
		goto q
	}
	goto ao
ap:
	aY = 0
	goto ar
at:
	x = ap
	goto r
au:
	y = aq
	goto s
av:
	z = ar
	goto t
aw:
	A = as
	goto u
ax:
	p = J
	goto v
ay:
	bW = *(*int32)(unsafe.Add(a, uint32(i)+12))
	q = w
	B = bW
	goto j
az:
	q = U
	B = T
	goto j
aA:
	a9 = p
	goto aB
aC:
	V = a9
	goto aD
Y:
	au = C
	goto Z
aa:
	aa = D
	ab = C
	goto i
ab:
	av = D
	goto ac
ad:
	aa = D
	ab = C
	goto i
ae:
	bc = bb
	goto af
ag:
	bd = bb
	goto ah
m:
	if x == 0 {
		goto aE
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if bY&x == 0 {
		e = c
		f = d
		goto a
	}
aE:
	if y == 0 {
		goto aF
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if bZ&y == 0 {
		e = c
		f = d
		goto a
	}
aF:
	if z == 0 {
		goto aG
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if b0&z == 0 {
		e = c
		f = d
		goto a
	}
aG:
	if A == 0 {
		goto aH
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l)+28))
	if b1&A == 0 {
		e = c
		f = d
		goto a
	}
aH:
	if q == 0 {
		goto aI
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l)+32))
	if q != b2 {
		e = c
		f = d
		goto a
	}
aI:
	if be == 0 {
		goto aJ
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l)+48))
	if b3&be == 0 {
		e = c
		f = d
		goto a
	}
aJ:
	if uint32(V) < 32 {
		goto aK
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+48)))
	if b4&32 == 0 {
		e = c
		f = d
		goto a
	}
aK:
	switch h - 1 {
	case 0:
		goto aL
	default:
	case 3:
		goto aM
	}
	if h == 3 {
		goto aN
	}
	if h == 6 {
		goto aO
	}
	if h != 2 {
		goto aP
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != b {
		goto aQ
	}
	bl = E
aR:
	if b == d {
		goto aS
	}
	bm = d
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	aA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if E != 0 {
		goto aU
	}
aV:
	if aA != 0 {
		goto aW
	}
aX:
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	e = bl
	f = bm
	goto a
aM:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if b6 == 0 {
		goto aY
	}
	if b == d {
		goto aZ
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ax != 0 {
		goto a0
	}
a1:
	if X != 0 {
		goto a2
	}
a3:
	if c == b {
		goto a4
	}
	bh = c
a5:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	e = bh
	f = b
	goto a
aL:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if b5 != 0 {
		goto a6
	}
	if b == d {
		goto a7
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aw != 0 {
		goto a8
	}
a9:
	if W != 0 {
		goto ba
	}
bb:
	if c == b {
		goto bc
	}
	bg = c
bd:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1
	e = bg
	f = b
	goto a
a6:
	e = c
	f = d
	goto a
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1
	e = c
	f = d
	goto a
a8:
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = W
	goto a9
ba:
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = aw
	goto bb
bc:
	bg = W
	goto bd
aY:
	e = c
	f = d
	goto a
aZ:
	e = c
	f = d
	goto a
a0:
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = X
	goto a1
a2:
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = ax
	goto a3
a4:
	bh = X
	goto a5
aN:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if b7 == 0 {
		goto be
	}
	if c == b {
		goto bf
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ay != 0 {
		goto bg
	}
bh:
	if Y != 0 {
		goto bi
	}
bj:
	if b == d {
		goto bk
	}
	bi = d
bl:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bj
	e = b
	f = bi
	goto a
be:
	e = c
	f = d
	goto a
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	e = c
	f = d
	goto a
bg:
	*(*int32)(unsafe.Add(a, uint32(ay)+16)) = Y
	goto bh
bi:
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = ay
	goto bj
bk:
	bi = Y
	goto bl
aO:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if b8 == 0 {
		goto bm
	}
	if c == b {
		goto bn
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	az = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if az != 0 {
		goto bo
	}
bp:
	if Z != 0 {
		goto bq
	}
br:
	if b == d {
		goto bs
	}
	bk = d
bt:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	e = b
	f = bk
	goto a
bm:
	e = c
	f = d
	goto a
bn:
	e = c
	f = d
	goto a
bo:
	*(*int32)(unsafe.Add(a, uint32(az)+16)) = Z
	goto bp
bq:
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = az
	goto br
bs:
	bk = Z
	goto bt
aP:
	e = c
	f = d
	goto a
aQ:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b9)+12)) = E
	bl = c
	goto aR
aS:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bm = ca
	goto aT
aU:
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = aA
	goto aV
aW:
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = E
	goto aX
V:
	ad = 0
bu:
	br = k + ad
	ch = int32(*(*int8)(unsafe.Add(a, uint32(br))))
	ci = Fn15801(m, ch)
	a = m.M
	cj = int32(*(*int8)(unsafe.Add(a, uint32(ad)+uint32(_consts[46]))))
	ck = Fn15801(m, cj)
	a = m.M
	bs = ci - ck
	if bs != 0 {
		aF = bs
		goto w
	}
	aE = 0
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if cl == aE {
		aF = aE
		goto w
	}
	bt = ad + 1
	if uint32(bt) < 8 {
		ad = bt
		goto bu
	}
	aF = aE
w:
	if aF == 0 {
		goto T
	}
	ae = aB
	goto h
W:
	ac = 0
bv:
	bn = k + ac
	cc = int32(*(*int8)(unsafe.Add(a, uint32(bn))))
	cd = Fn15801(m, cc)
	a = m.M
	ce = int32(*(*int8)(unsafe.Add(a, uint32(ac)+uint32(_consts[47]))))
	cf = Fn15801(m, ce)
	a = m.M
	bo = cd - cf
	if bo != 0 {
		aD = bo
		goto x
	}
	aC = 0
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	if cg == aC {
		aD = aC
		goto x
	}
	bp = ac + 1
	if uint32(bp) < 9 {
		ac = bp
		goto bv
	}
	aD = aC
x:
	if aD != 0 {
		ae = aB
		goto h
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if uint32((bq-54)&255) < 250 {
		ae = 1148
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+80)) = bq - 48
	af = j
	goto g
R:
	bw = base.B2i32(uint32(bv) <= 27)
	goto S
L:
	by = bx + 1
	goto M
O:
	bA = base.B2i32(uint32(bz) <= 27)
	goto P
}
func Fn13683(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, aY, b, r, Y, Z, aZ, z, a0, a1, aa, a2, a3, ab, a4, a5 int32
	var ac, a6, a7, a8, ad, a9, ba, ae, bb, af, bc, bd, A, be, bf, bg int32
	var ag, bh, bi, j, bj, bk, ah, bl, bm, bn, bo, ai, bp, aj, ak, s int32
	var i, d, B, t, bq, br, al, bs, C, bt, l, bu, bv, bw, am, bx int32
	var by, an, bz, n, bA, bB, bC, bD, bE, bF, bG, bH, bI, ao, bJ, bK int32
	var u, bL, ap, aq, bM, bN, bO, bP, ar, bQ, bR, bS, bT, bU, as, bV int32
	var at, au, bW, bX, bY, D, bZ, b0, b1, av, b2, aw, ax, b3, b4, b5 int32
	var E, b6, F, G, H, I, J, K, L, N, v, O, o, P, Q, w int32
	var R, x, S, T, U, f, b7, b8, ay, b9, az, ca, cb, cc, aA, cd int32
	var ce, cf, cg, V, ch, ci, aB, cj, aC, aD, aE, ck, cl, aF, cm, cn int32
	var co, cp, aG, cq, k, aH, cr, cs, ct, cu, aI, cv, cw, aJ, cx, aK int32
	var aL, cy, cz, aM, aN, cA, cB, cC, cD, aO, cE, cF, cG, cH, cI, p int32
	var y, cJ, cK, cL, cM, aP, cN, aQ, aR, cO, cP, W, cQ, cR, cS, cT int32
	var aS, cU, cV, cW, cX, cY, cZ, c0, aT, aU, c1, c2, c3, c4, X, c5 int32
	var c6, c7, c8, c9, da, g, h, e, aV, db, aW, dc, dd, de, df, q int32
	var dg, dh, aX, di int32
	c = 0
	aY = m.G0
	b = aY - 256
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = b + 240
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16
	Y = 18
	Z = 33
	if base.B2i32(l1&Y != Y)&base.B2i32(l1&Z != Z) == c {
		goto t
	}
	if l1&128 != 0 {
		goto u
	}
	v = c
	O = c
	o = l0 + 1144
	P = 12
	Q = 23324192
	w = l0 + 1400
	R = 9206255
	x = c
	S = c
	T = 1
	U = 0
j:
	f = l1 & 64
	if f == 0 {
		goto v
	}
	V = O
w:
	if v == 0 {
		goto k
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ci = Fn13382(m, l0)
	a = m.M
	aB = ci & 255
	if uint32(aB) <= 14 {
		goto x
	}
	aC = 0
y:
	aD = 0
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(aE)))
	cl = *(*int32)(unsafe.Add(a, uint32(aE)+672))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cm = Fn13674(m, ck, cl, aC, o, 23324216, 10, b+32, aF, l0+1208, aF, aD)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if cm != 0 {
		goto k
	}
	Fn14959(m)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	Fn14960(m, 8986401, 117, 8884203)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	aG = 0
	Fn13931(m, l0, 80, 786691, aG, aG)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	g = aD
	h = f
d:
	if h == 0 {
		q = g
		goto e
	}
	e = g
c:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aV == 0 {
		goto z
	}
	db = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	aW = db
A:
	if aW&2097152 == 0 {
		goto B
	}
C:
	de = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn13508(m, de)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	q = e
e:
	Fn15844(m, b+160, 64)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	Fn15844(m, b+96, 64)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if aX != b+240 {
		goto D
	}
l:
	m.G0 = b + 256
	return q
g:
	v = F
	O = c
	o = G
	P = H
	Q = I
	w = J
	R = K
	x = L
	S = N
	T = c
	U = 0
	goto j
t:
	if l1&64 != 0 {
		goto E
	}
	if l1&128 != 0 {
		goto F
	}
	F = 1
	G = l0 + 1144
	H = 12
	I = 23324166
	J = l0 + 1400
	K = 9206231
	L = c
	N = c
	goto g
E:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	z = *(*int32)(unsafe.Add(a, uint32(aZ)+716))
	if l1&32 != 0 {
		goto G
	}
H:
	if l1&16 == 0 {
		goto m
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+2400))
	if a1 != 1 {
		goto m
	}
I:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+2320))
	if aa != 0 {
		goto J
	}
	Fn14959(m)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	Fn14960(m, 8986401, 537, 8788345)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	ab = 0
	Fn13931(m, l0, 80, 786691, ab, ab)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	e = 0
	goto c
n:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if bb != 2 {
		j = z
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[48])))
	if af == 0 {
		j = z
		goto f
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+756))
	if bd != 0 {
		j = z
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+1900))
	if A != 0 {
		goto K
	}
L:
	Fn14959(m)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	Fn14960(m, 8986401, 563, 8788345)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ag = 0
	Fn13931(m, l0, 80, 786691, ag, ag)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	e = 0
	goto c
J:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aa
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+2324))
	ae = ba
	goto n
m:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	ac = Fn14237(m, a5, 3, 0, b+160)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if 0 < ac {
		ae = ac
		goto n
	}
	Fn14959(m)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	Fn14960(m, 8986401, 548, 8788345)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	ad = 0
	Fn13931(m, l0, 80, 332, ad, ad)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	e = 0
	goto c
G:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+2424))
	if a0 == 1 {
		goto I
	}
	goto H
a:
	return 0
f:
	if j == 0 {
		goto M
	}
	bm = Fn13426(m, r, j, b+20)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm == 0 {
		goto N
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ai == 0 {
		goto O
	}
	bp = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	aj = bp
P:
	if aj&2097152 != 0 {
		goto o
	}
	ak = b + 24
	s = b + 16
	i = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if i <= 127 {
		goto Q
	}
	if i <= 511 {
		goto R
	}
	if i == 512 {
		goto S
	}
	if i == 1024 {
		goto T
	}
	if i == 2048 {
		goto U
	}
p:
	*(*int32)(unsafe.Add(a, uint32(ak))) = 0
	if s != 0 {
		goto V
	}
q:
	C = 1
r:
	if C != 0 {
		goto o
	}
	Fn13930(m, l0, 80)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	e = 0
	goto c
W:
	bi = *(*int32)(unsafe.Add(a, uint32(A)+716))
	j = bi
	goto f
K:
	be = *(*int32)(unsafe.Add(a, uint32(A)+756))
	if af == be {
		goto W
	}
	goto L
M:
	Fn14959(m)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	Fn14960(m, 8986401, 569, 8788345)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	ah = 0
	Fn13931(m, l0, 80, 219, ah, ah)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	e = 0
	goto c
N:
	Fn13930(m, l0, 80)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	e = 0
	goto c
o:
	l = Fn15015(m)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if l == 0 {
		goto X
	}
	by = *(*int32)(unsafe.Add(a, uint32(j)+52))
	an = by & 255
	if uint32(an) <= 14 {
		goto Y
	}
	n = 0
Z:
	if n == 0 {
		goto h
	}
	bA = Fn15022(m, l, n)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if bA == 0 {
		goto h
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+160))
	bD = Fn15023(m, l, bC, ae)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bD == 0 {
		goto h
	}
	bF = Fn15025(m, l, b+32, b+96)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if bF != 0 {
		goto aa
	}
h:
	Fn14959(m)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	Fn14960(m, 8986401, 605, 8788345)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	ao = 0
	Fn13931(m, l0, 80, 786691, ao, ao)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	Fn15016(m, l)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	e = 0
	goto c
O:
	aj = 0
	goto P
b:
	B = 0
	t = *(*int32)(unsafe.Add(a, uint32(r+d<<2)+840))
	if t == B {
		C = B
		goto r
	}
	bq = *(*int32)(unsafe.Add(a, uint32(t)+36))
	if bq != 0 {
		goto ab
	}
	al = 1
ac:
	if al == 0 {
		C = B
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = t
	if s != 0 {
		goto ad
	}
ae:
	goto q
U:
	d = 13
	goto b
T:
	d = 12
	goto b
af:
	d = 9
	goto b
S:
	d = 8
	goto b
ag:
	d = 6
	goto b
ah:
	d = 5
	goto b
ai:
	d = 4
	goto b
aj:
	d = 3
	goto b
ak:
	d = 2
	goto b
al:
	d = 1
	goto b
Q:
	switch i {
	case 0:
		goto af
	case 1:
		d = 0
		goto b
	case 2:
		goto al
	default:
		goto p
	case 4:
		goto ak
	case 8:
		goto aj
	case 16:
		goto ai
	case 32:
		goto ah
	}
R:
	if i == 128 {
		goto ag
	}
	if i != 256 {
		goto p
	}
	d = 7
	goto b
V:
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	goto q
ab:
	br = Fn15020(m, t)
	a = m.M
	al = br
	goto ac
ad:
	bs = *(*int32)(unsafe.Add(a, uint32(r+d<<2)+676))
	*(*int32)(unsafe.Add(a, uint32(s))) = bs
	goto ae
X:
	Fn14959(m)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	Fn14960(m, 8986401, 597, 8788345)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	am = 0
	Fn13931(m, l0, 80, 524294, am, am)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	e = 0
	goto c
aa:
	u = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	Fn15016(m, l)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	ap = l0 + 1016
	aq = l0 + 1720
	bM = Fn13675(m, l0, n, ap, 23324227, 12, b+32, u, aq, u)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if bM == 0 {
		goto am
	}
	bR = Fn13537(m, l0, 9027755, aq, u)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR == 0 {
		goto an
	}
	v = 0
	O = n
	o = ap
	P = 11
	Q = 23324141
	w = b + 32
	R = 9027777
	x = c
	S = c
	T = c
	U = 1
	goto j
Y:
	bz = *(*int32)(unsafe.Add(a, uint32(r+an<<2)+840))
	n = bz
	goto Z
am:
	Fn14959(m)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	Fn14960(m, 8986401, 618, 8788345)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	ar = 0
	Fn13931(m, l0, 80, 786691, ar, ar)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	e = 0
	goto c
an:
	e = 0
	goto c
F:
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bU = Fn13382(m, l0)
	a = m.M
	as = bU & 255
	if uint32(as) <= 14 {
		goto ao
	}
	at = 0
ap:
	au = Fn15111(m, at)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if au <= 0 {
		goto aq
	}
	F = c
	G = l0 + 1080
	H = 12
	I = 23324153
	J = l0 + 1464
	K = 9027805
	L = l0 + 1272
	N = au
	goto g
ao:
	bV = *(*int32)(unsafe.Add(a, uint32(bT+as<<2)+840))
	at = bV
	goto ap
aq:
	Fn14959(m)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	Fn14960(m, 8986401, 632, 8788345)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	D = 0
	Fn13931(m, l0, 80, 786691, D, D)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	q = D
	goto e
u:
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b1 = Fn13382(m, l0)
	a = m.M
	av = b1 & 255
	if uint32(av) <= 14 {
		goto ar
	}
	aw = 0
as:
	ax = Fn15111(m, aw)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if ax <= 0 {
		goto at
	}
	F = c
	G = l0 + 1080
	H = 12
	I = 23324179
	J = b + 32
	K = 9027837
	L = l0 + 1336
	N = ax
	goto g
ar:
	b2 = *(*int32)(unsafe.Add(a, uint32(b0+av<<2)+840))
	aw = b2
	goto as
at:
	Fn14959(m)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	Fn14960(m, 8986401, 668, 8788345)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	E = 0
	Fn13931(m, l0, 80, 786691, E, E)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	g = E
	h = l1 & 64
	goto d
v:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b8 = Fn13382(m, l0)
	a = m.M
	ay = b8 & 255
	if uint32(ay) <= 14 {
		goto au
	}
	az = 0
av:
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+672))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+676))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cc
	aA = 0
	cd = Fn13359(m, l0, 1)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if cd == 0 {
		q = aA
		goto e
	}
	cf = Fn13530(m, l0, b+32, 64, b+28)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if cf == 0 {
		q = aA
		goto e
	}
	V = az
	goto w
au:
	b9 = *(*int32)(unsafe.Add(a, uint32(b7+ay<<2)+840))
	az = b9
	goto av
k:
	k = 0
	aH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aH == k {
		g = k
		h = f
		goto d
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cs = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ct = Fn13684(m, l0, V, aH, cr, cs, o, w, Q, P, b+96, b+160, b+12, b+236, b+8, b+4)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if ct == 0 {
		g = k
		h = f
		goto d
	}
	if T != 0 {
		goto aw
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if v == 0 {
		y = p
		goto i
	}
	if p == 0 {
		y = p
		goto i
	}
	base.MemoryCopy(m, l0+1528, b+96, p)
	y = p
i:
	cJ = Fn13537(m, l0, R, b+96, y)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	if cJ == 0 {
		g = k
		h = f
		goto d
	}
	if x == 0 {
		goto s
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cM = Fn13382(m, l0)
	a = m.M
	aP = cM & 255
	if uint32(aP) <= 14 {
		goto ax
	}
	aQ = 0
ay:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(aR)))
	cP = *(*int32)(unsafe.Add(a, uint32(aR)+672))
	W = 0
	cQ = Fn13674(m, cO, cP, aQ, b+96, 23324124, 8, W, W, x, S, W)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	if cQ != 0 {
		goto s
	}
	Fn14959(m)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	Fn14960(m, 8986401, 117, 8884203)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	aS = 0
	Fn13931(m, l0, 80, 786691, aS, aS)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	g = k
	h = f
	goto d
x:
	cj = *(*int32)(unsafe.Add(a, uint32(ch+aB<<2)+840))
	aC = cj
	goto y
aw:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aI != 0 {
		goto az
	}
aA:
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cw = Fn13382(m, l0)
	a = m.M
	aJ = cw & 255
	if uint32(aJ) <= 14 {
		goto aB
	}
	aK = 0
aC:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(aL)))
	cz = *(*int32)(unsafe.Add(a, uint32(aL)+672))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aN = l0 + 1656
	cA = Fn13674(m, cy, cz, aK, o, 23324205, 10, w, aM, aN, aM, 0)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if cA == 0 {
		goto aD
	}
	cF = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cG = Fn13537(m, l0, 9027761, aN, cF)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if cG == 0 {
		g = k
		h = f
		goto d
	}
	cI = *(*int32)(unsafe.Add(a, uint32(b)+28))
	y = cI
	goto i
az:
	base.MemoryCopy(m, l0+1592, b+96, aI)
	goto aA
aB:
	cx = *(*int32)(unsafe.Add(a, uint32(cv+aJ<<2)+840))
	aK = cx
	goto aC
aD:
	Fn14959(m)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	Fn14960(m, 8986401, 117, 8884203)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	aO = 0
	Fn13931(m, l0, 80, 786691, aO, aO)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	g = k
	h = f
	goto d
s:
	if l1&2 != 0 {
		goto aE
	}
aF:
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if l1&128 != 0 {
		goto aG
	}
	aT = 3
aH:
	if f != 0 {
		goto aI
	}
	aU = aT
aJ:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	X = 0
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	c9 = Fn13700(m, l0, c0, (l1^-1)&1, aU, b+96, c1, b+160, c2, c3, c4, X, X, c5, c6, c7, c8, X, V)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	g = base.B2i32(c9 != 0)
	h = f
	goto d
ax:
	cN = *(*int32)(unsafe.Add(a, uint32(cL+aP<<2)+840))
	aQ = cN
	goto ay
aE:
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+2732))
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+2724))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+52))
	m.T0[cY].(func(*base.Module, int32, int32))(m, cV, U&base.B2i32(cW == 0))
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto aF
aG:
	aT = 2
	goto aH
aI:
	aU = 1
	goto aJ
z:
	aW = 0
	goto A
B:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn13507(m, dc)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto C
D:
	Fn15841(m, aX, 8986401, 786)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn13712(m *base.Module, l0 int32) int32 {
	a := m.M
	var bU, e, bV, bW, bX, b, C, aJ, bY, aK, bZ, b0, b1, b2, aL, b3 int32
	var b4, g, b5, b6, aM, D, aN, aO, b7, b8, b9, ca, cb, aP, cc, cd int32
	var ce, cf, ao, cg, ch, E, aQ, ap, ci, cj, v, aR, aS, ck, cl, cm int32
	var cn, co, cp, aT, aU, aV, i, aW, w, aX, aq, cq, F, aY, aZ, a0 int32
	var a1, a2, a3, d, cr, c, cs, a4, ct, cu, cv, cw, cx, a5, cy, a6 int32
	var cz, cA, cB, cC, cD, cE, cF, G, a7, H, a8, I, a9, ar, ba, x int32
	var cG, cH, cI, cJ, cK, bb, cL, cM, cN, as, at, cO, au, bc, cP, cQ int32
	var cR, cS, f, cT, cU, cV, cW, cX, cY, cZ, bd, c0, c1, c2, c3, c4 int32
	var be, bf, y, J, bg, bh, c5, bi, c6, bj, c7, c8, av, aw, ax, bk int32
	var c9, da, bl, bm, j, db, dc, dd, de, df, dg, dh, di, bn, dj, bo int32
	var dk, dl, dm, dn, bp, do, bq, dp, dq, dr, ds, ay, br, z, K, bs int32
	var bt, dt, bu, du, bv, dv, dw, az, aA, aB, bw, dx, dy, bx, by, bz int32
	var bA, dz, aC, dA, dB, dC, dD, bB, aD, dE, bC, dF, dG, dH, bD, dI int32
	var dJ, bE, bF, dK, bG, dL, dM, dN, dO, bH, u, aE, bI, dP, dQ, dR int32
	var dS, dT, dU, h, dV, dW, dX, dY, dZ, bJ, d0, d1, d2, bK, k int32
	var l, L, N, O, P, Q, R, S, aF, n, aG, A, bL, bM, d3, d4 int64
	var d5, d6, d7, d8, d9, o, T, U, V, W, X, Y, Z, bN, p, bO int64
	var q, aa, ab, ac, ad, ae, af, ag, bP, r, bQ, s, ah, ai, aj, ak int64
	var al, am, an, aH, t, aI, B, bR, bS, ea, bT, eb, ec int64
	_, _, _ = db, dh, dk
	bU = m.G0
	e = bU - 80
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0)+2436)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+2428)) = 0
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+992))
	if bV != 0 {
		goto m
	}
	bW = Fn13733(m, l0)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if bW != 0 {
		goto m
	}
	k = -2
d:
	m.G0 = e + 80
	return k
m:
	b = l0 + 1020
	C = l0 + 2452
	aJ = l0 + 2454
n:
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+2440))
	if bY != 241 {
		goto o
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+2448))
	if uint32(aK) < 13 {
		goto o
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+1028))
	v = bZ
	aR = aK
x:
	if uint32(v) <= uint32(aR-13) {
		goto p
	}
	aS = 1
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+2684))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+16))
	cm = m.T0[cl].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, v, v, aS, aS, e+4)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if 0 < cm {
		goto y
	}
z:
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+2460))
	if cp == -1 {
		goto b
	}
	k = -2
	goto d
a:
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+2448)) = 0
	goto n
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+1028)) = 0
	goto g
o:
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+1000))
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+2684))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+16))
	aL = m.T0[b2].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, 13, b0, 0, 1, e+4)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if aL <= 0 {
		k = aL
		goto d
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+2448))
	if b4 != 13 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2440)) = 241
	g = *(*int32)(unsafe.Add(a, uint32(l0)+2444))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*int32)(unsafe.Add(a, uint32(l0)+1024)) = b5
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	D = 8
	aN = b6 | aM<<(uint(D)%32)
	*(*int32)(unsafe.Add(a, uint32(l0)+1020)) = aN
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(g)+3)))
	b7 = aO<<(uint(D)%32) | int32(uint32(aO)>>(uint(D)%32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+1052)) = uint16(b7)
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+9)))
	*(*uint16)(unsafe.Add(a, uint32(aJ)+4)) = uint16(b8)
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+5))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = b9
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(g)+11)))
	*(*int32)(unsafe.Add(a, uint32(l0)+1028)) = ca | cb<<(uint(D)%32)
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+2668))
	if aP != 0 {
		goto A
	}
B:
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+2608))
	if ce != 0 {
		goto C
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+1024))
	if cg == 21 {
		E = ao
		goto q
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b)))
	if ch != ao {
		goto b
	}
	E = ao
q:
	if E == 131071 {
		goto D
	}
	aQ = E >> 8
E:
	if aQ != aM {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+1028))
	if 17728 < uint32(ap) {
		goto b
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+2500))
	if uint32(ci+320) < uint32(ap) {
		goto b
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+2448))
	v = ap
	aR = cj
	goto x
A:
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+2660))
	m.T0[aP].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, 0, aN, 256, g, 13, cc)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto B
C:
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	E = cf
	goto q
D:
	aQ = 254
	goto E
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+2440)) = 240
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+1052)))
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+32)))
	aV = base.B2i32(aT == aU)
	if aV == 0 {
		goto F
	}
	i = l0 + 2624
G:
	aW = i + 8
	l = *(*int64)(unsafe.Add(a, uint32(C)))
	L = 56
	N = 65280
	O = 40
	P = 16711680
	Q = 24
	R = 4278190080
	S = 8
	aF = l<<(uint(L)%64) | l&N<<(uint(O)%64) | (l&P<<(uint(Q)%64) | l&R<<(uint(S)%64)) | (int64(uint64(l)>>(uint(S)%64))&R | int64(uint64(l)>>(uint(Q)%64))&P | (int64(uint64(l)>>(uint(O)%64))&N | int64(uint64(l)>>(uint(L)%64))))
	n = *(*int64)(unsafe.Add(a, uint32(aW)))
	aG = n<<(uint(L)%64) | n&N<<(uint(O)%64) | (n&P<<(uint(Q)%64) | n&R<<(uint(S)%64)) | (int64(uint64(n)>>(uint(S)%64))&R | int64(uint64(n)>>(uint(Q)%64))&P | (int64(uint64(n)>>(uint(O)%64))&N | int64(uint64(n)>>(uint(L)%64))))
	A = aF - aG
	if base.B2i32(A < 0)&base.B2i32(uint64(aG) < uint64(aF)) != 0 {
		w = 128
		goto h
	}
	if uint64(aF) < uint64(aG) {
		goto H
	}
I:
	if 128 < A {
		w = 128
		goto h
	}
	bL = -128
	if A <= bL {
		goto J
	}
	bM = A
K:
	w = base.I32_wrap_i64(bM)
h:
	if w <= 0 {
		goto L
	}
M:
	d4 = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(b)+34)) = d4
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+1028))
	if aq == 0 {
		goto n
	}
	if aV == 0 {
		goto N
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+2444))
	bb = cK + 13
	*(*int32)(unsafe.Add(a, uint32(l0)+1044)) = bb
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	if 17729 <= uint32(aq) {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1032)) = aq
	*(*int32)(unsafe.Add(a, uint32(l0)+1040)) = bb
	as = 0
	at = *(*int32)(unsafe.Add(a, uint32(l0)+2488))
	if at == as {
		f = as
		goto i
	}
	if at == 0 {
		goto P
	}
	cO = *(*int32)(unsafe.Add(a, uint32(at)))
	au = cO
Q:
	if au == 0 {
		f = as
		goto i
	}
	bc = Fn15111(m, au)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	if uint32(bc-1) < 64 {
		f = bc
		goto i
	}
	Fn14959(m)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	Fn14960(m, 8982350, 155, 8877526)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	Fn13731(m, l0, 80, 524294)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
e:
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+2460))
	if dY == -1 {
		goto b
	}
	k = -2
	goto d
y:
	co = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if co == v {
		goto p
	}
	goto z
F:
	if aU+1 != aT {
		goto b
	}
	i = l0 + 2640
	goto G
H:
	if 0 < A {
		w = -128
		goto h
	}
	goto I
J:
	bM = bL
	goto K
L:
	aX = 0 - w
	if 63 < uint32(aX) {
		goto b
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(i)))
	if base.I32_wrap_i64(int64(uint64(d3)>>(uint(base.I64_extend_i32_u(aX))%64)))&1 != 0 {
		goto b
	}
	goto M
N:
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+2656))
	if cq == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+2616))
	aY = *(*int32)(unsafe.Add(a, uint32(F)))
	if aY == 0 {
		goto R
	}
	aZ = 0
	a0 = aY
S:
	a1 = aZ + 1
	a2 = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	if a2 != 0 {
		aZ = a1
		a0 = a2
		goto S
	}
	a3 = a1
T:
	if 15 < uint32(a3) {
		goto b
	}
	d = Fn15838(m, 52, 8982350, 293)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	c = Fn13346(m, l0+1054, d)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if c != 0 {
		goto U
	}
	a4 = 0
V:
	if a4 == 0 {
		goto W
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+2448))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a5
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+2444))
	a6 = Fn15855(m, cy, a5, 8982350, 308)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a6
	if a6 == 0 {
		goto X
	}
	cF = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cF
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = d9
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G != 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	x = c
f:
	if x != 0 {
		goto b
	}
	cG = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn15841(m, cG, 8982350, 321)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	Fn15841(m, d, 8982350, 322)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	Fn13347(m, c)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto b
R:
	a3 = 0
	goto T
U:
	a4 = d
	goto V
W:
	Fn15841(m, d, 8982350, 296)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	Fn13347(m, c)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	Fn14960(m, 8982350, 298, 8877565)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	Fn13731(m, l0, 80, 786691)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	k = -2
	goto d
X:
	Fn15841(m, d, 8982350, 310)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	Fn13347(m, c)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	Fn14960(m, 8982350, 312, 8877565)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	Fn13731(m, l0, 80, 524303)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	k = -2
	goto d
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = c
	x = c
	goto f
r:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ba
	if ar == 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = c
	x = c
	goto f
ab:
	H = G
	a8 = a7
ac:
	if a8 == 0 {
		goto ad
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if I == 0 {
		goto Z
	}
	q = *(*int64)(unsafe.Add(a, uint32(I)))
	aa = 56
	ab = 65280
	ac = 40
	ad = 16711680
	ae = 24
	af = 4278190080
	ag = 8
	bP = q<<(uint(aa)%64) | q&ab<<(uint(ac)%64) | (q&ad<<(uint(ae)%64) | q&af<<(uint(ag)%64)) | (int64(uint64(q)>>(uint(ag)%64))&af | int64(uint64(q)>>(uint(ae)%64))&ad | (int64(uint64(q)>>(uint(ac)%64))&ab | int64(uint64(q)>>(uint(aa)%64))))
	r = *(*int64)(unsafe.Add(a, uint32(c)))
	bQ = r<<(uint(aa)%64) | r&ab<<(uint(ac)%64) | (r&ad<<(uint(ae)%64) | r&af<<(uint(ag)%64)) | (int64(uint64(r)>>(uint(ag)%64))&af | int64(uint64(r)>>(uint(ae)%64))&ad | (int64(uint64(r)>>(uint(ac)%64))&ab | int64(uint64(r)>>(uint(aa)%64))))
	a9 = base.B2i32(uint64(bQ) < uint64(bP)) - base.B2i32(uint64(bP) < uint64(bQ))
	if a9 <= 0 {
		H = I
		a8 = a9
		goto ac
	}
	ar = H
	ba = I
	goto r
Y:
	o = *(*int64)(unsafe.Add(a, uint32(G)))
	T = 56
	U = 65280
	V = 40
	W = 16711680
	X = 24
	Y = 4278190080
	Z = 8
	bN = o<<(uint(T)%64) | o&U<<(uint(V)%64) | (o&W<<(uint(X)%64) | o&Y<<(uint(Z)%64)) | (int64(uint64(o)>>(uint(Z)%64))&Y | int64(uint64(o)>>(uint(X)%64))&W | (int64(uint64(o)>>(uint(V)%64))&U | int64(uint64(o)>>(uint(T)%64))))
	p = *(*int64)(unsafe.Add(a, uint32(c)))
	bO = p<<(uint(T)%64) | p&U<<(uint(V)%64) | (p&W<<(uint(X)%64) | p&Y<<(uint(Z)%64)) | (int64(uint64(p)>>(uint(Z)%64))&Y | int64(uint64(p)>>(uint(X)%64))&W | (int64(uint64(p)>>(uint(V)%64))&U | int64(uint64(p)>>(uint(T)%64))))
	a7 = base.B2i32(uint64(bO) < uint64(bN)) - base.B2i32(uint64(bN) < uint64(bO))
	if a7 <= 0 {
		goto ab
	}
	ar = 0
	ba = G
	goto r
ad:
	x = 0
	goto f
aa:
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	x = c
	goto f
ae:
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+2684))
	bJ = *(*int32)(unsafe.Add(a, uint32(dZ)+28))
	if bJ == 0 {
		goto s
	}
	d0 = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, l0, b)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	if d0 != 0 {
		goto s
	}
	k = -2
	goto d
O:
	Fn14959(m)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	Fn14960(m, 8982350, 141, 8877526)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	Fn13731(m, l0, 22, 150)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto e
i:
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+2584))
	if cT == 0 {
		j = f
		goto t
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+2488))
	if cU == 0 {
		j = f
		goto t
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+1032))
	if uint32(cV) < uint32(f) {
		goto af
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+1028))
	bd = cZ - f
	*(*int32)(unsafe.Add(a, uint32(l0)+1028)) = bd
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+1040))
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+2684))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+8))
	c3 = m.T0[c2].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, b, e+16, 0)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	if c3 == 0 {
		goto u
	}
	be = e + 16
	bf = bd + c0
	y = 0
	if f == y {
		goto ag
	}
	if f != 1 {
		goto ah
	}
	ax = y
	bk = y
ai:
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(be+ax))))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(bf+ax))))
	bl = bk | (c9 ^ da)
aj:
	bm = bl
ak:
	if bm != 0 {
		goto u
	}
	j = 0
t:
	db = Fn14963(m)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+2684))
	de = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	df = m.T0[de].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, b, 1, 0, e+8, j)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	if df == 0 {
		goto al
	}
	dk = Fn14966(m)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+2584))
	if dm != 0 {
		goto j
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+2476))
	if dn == 0 {
		goto j
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+2488))
	if bp == 0 {
		goto am
	}
	do = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = do
an:
	if bq == 0 {
		goto j
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+2684))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+8))
	dr = m.T0[dq].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, b, e+16, 0)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	if dr == 0 {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ay == 0 {
		goto k
	}
	br = e + 16
	z = 0
	if j == z {
		goto ao
	}
	if j != 1 {
		goto ap
	}
	aB = z
	bw = z
aq:
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(br+aB))))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(ay+aB))))
	bx = bw | (dx ^ dy)
ar:
	by = bx
as:
	if by != 0 {
		goto k
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+1028))
	if uint32(bz) <= uint32(j+17408) {
		aC = bz
		goto v
	}
k:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+2448)) = bA
	*(*int32)(unsafe.Add(a, uint32(l0)+1028)) = bA
	h = 1
c:
	dV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if dV != 0 {
		goto at
	}
au:
	if h == 0 {
		goto ae
	}
	goto e
P:
	au = 0
	goto Q
av:
	Fn14959(m)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	Fn14960(m, 8982350, 246, 8877526)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	Fn13731(m, l0, 30, 107)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	h = 1
	goto c
u:
	Fn14959(m)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	Fn14960(m, 8982350, 174, 8877526)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	Fn13731(m, l0, 20, 281)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	goto e
af:
	Fn14959(m)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	Fn14960(m, 8982350, 166, 8877526)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	Fn13731(m, l0, 50, 160)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	goto e
ag:
	bm = 0
	goto ak
ah:
	J = y
	bg = y
aw:
	bh = be + J
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	bi = bf + J
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	bj = 1
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(bh+bj))))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(bi+bj))))
	av = bg | (c5 ^ c6) | (c7 ^ c8)
	aw = J + 2
	if f&-2 != aw {
		J = aw
		bg = av
		goto aw
	}
	if f&1 == 0 {
		bl = av
		goto aj
	}
	ax = aw
	bk = av
	goto ai
al:
	dh = Fn14964(m)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	bn = 1
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+2460))
	if dj != -1 {
		h = bn
		goto c
	}
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+2448)) = bo
	*(*int32)(unsafe.Add(a, uint32(l0)+1028)) = bo
	h = bn
	goto c
v:
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+2492))
	if dA != 0 {
		goto ax
	}
	bG = aC
ay:
	dL = *(*int32)(unsafe.Add(a, uint32(l0)+2500))
	if uint32(dL) < uint32(bG) {
		goto az
	}
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+2448)) = bH
	*(*int32)(unsafe.Add(a, uint32(l0)+1036)) = bH
	s = *(*int64)(unsafe.Add(a, uint32(C)))
	ah = 56
	ai = 65280
	aj = 40
	ak = 16711680
	al = 24
	am = 4278190080
	an = 8
	aH = s<<(uint(ah)%64) | s&ai<<(uint(aj)%64) | (s&ak<<(uint(al)%64) | s&am<<(uint(an)%64)) | (int64(uint64(s)>>(uint(an)%64))&am | int64(uint64(s)>>(uint(al)%64))&ak | (int64(uint64(s)>>(uint(aj)%64))&ai | int64(uint64(s)>>(uint(ah)%64))))
	t = *(*int64)(unsafe.Add(a, uint32(aW)))
	aI = t<<(uint(ah)%64) | t&ai<<(uint(aj)%64) | (t&ak<<(uint(al)%64) | t&am<<(uint(an)%64)) | (int64(uint64(t)>>(uint(an)%64))&am | int64(uint64(t)>>(uint(al)%64))&ak | (int64(uint64(t)>>(uint(aj)%64))&ai | int64(uint64(t)>>(uint(ah)%64))))
	B = aH - aI
	if base.B2i32(B < 0)&base.B2i32(uint64(aI) < uint64(aH)) != 0 {
		u = 128
		goto l
	}
	if uint64(aH) < uint64(aI) {
		goto aA
	}
aB:
	if 128 < B {
		u = 128
		goto l
	}
	bR = -128
	if B <= bR {
		goto aC
	}
	bS = B
aD:
	u = base.I32_wrap_i64(bS)
l:
	if 0 < u {
		goto aE
	}
	aE = 0
	bI = aE - u
	if 63 < uint32(bI) {
		h = aE
		goto c
	}
	ec = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(i))) = ec | int64(1)<<(uint(base.I64_extend_i32_u(bI))%64)
	h = aE
	goto c
j:
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+1028))
	aC = dz
	goto v
am:
	bq = 0
	goto an
ao:
	by = 0
	goto as
ap:
	K = z
	bs = z
aF:
	bt = br + K
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	bu = ay + K
	du = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	bv = 1
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(bt+bv))))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(bu+bv))))
	az = bs | (dt ^ du) | (dv ^ dw)
	aA = K + 2
	if j&-2 != aA {
		K = aA
		bs = az
		goto aF
	}
	if j&1 == 0 {
		bx = az
		goto ar
	}
	aB = aA
	bw = az
	goto aq
ax:
	if 17409 <= uint32(aC) {
		goto aG
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bB != 0 {
		bC = bB
		goto w
	}
	aD = Fn15838(m, 17728, 8979225, 995)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aD
	if aD != 0 {
		bC = aD
		goto w
	}
	bF = 0
aH:
	if bF == 0 {
		goto av
	}
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+1028))
	bG = dK
	goto ay
aG:
	Fn14959(m)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	Fn14960(m, 8982350, 242, 8877526)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	Fn13731(m, l0, 22, 140)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	h = 1
	goto c
w:
	dF = *(*int32)(unsafe.Add(a, uint32(l0)+2492))
	dG = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bD = Fn14599(m, dF, bC, dG, dH)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	if 0 <= bD {
		goto aI
	}
	bE = 0
aJ:
	bF = bE
	goto aH
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bD
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dJ
	bE = 1
	goto aJ
az:
	Fn14959(m)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	Fn14960(m, 8982350, 256, 8877526)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	Fn13731(m, l0, 22, 146)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	h = 1
	goto c
aA:
	if 0 < B {
		u = -128
		goto l
	}
	goto aB
aC:
	bS = bR
	goto aD
aE:
	if uint32(u) <= 63 {
		goto aK
	}
	bT = 1
aL:
	*(*int64)(unsafe.Add(a, uint32(i))) = bT
	eb = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = eb
	h = 0
	goto c
aK:
	ea = *(*int64)(unsafe.Add(a, uint32(i)))
	bT = ea<<(uint(base.I64_extend_i32_u(u))%64) | 1
	goto aL
at:
	dW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Fn15841(m, dW, 8982350, 279)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	goto au
s:
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+1028))
	if d2 == 0 {
		goto g
	}
	bK = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+2428)) = bK
	k = bK
	goto d
}
func Fn15823(m *base.Module) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba int32
	var bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq int32
	var br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG int32
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW int32
	var bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc int32
	var cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs int32
	var ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI int32
	var cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY int32
	var cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de int32
	var df, dg, dh, di, dj, dk, dl int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = n, p, s, u, y, A, E, G, J, L, P, Y, aa, ag, ai, ap
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ar, az, aB, aD, aF, aH, aN, aP, aR, aX, aZ, a1, a3, bh, bk, bm
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bo, bB, bE, bG, bI, bW, bZ, b1, b3, ci, ck, cv, cx, cI, cK, cS
	_, _, _, _, _ = cU, c2, c4, dc, de
	Fn15500(m, 23454196)
	a = m.M
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	Fn15500(m, 23454568)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn15500(m, 23454692)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn15500(m, 23372292)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn15500(m, 23372788)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn15500(m, 23373160)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn15500(m, 23373284)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn15500(m, 23454320)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn15500(m, 23372416)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn15500(m, 23372912)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn15500(m, 23454816)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn16056(m, 9012590, 32770, 9127805)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = Fn16056(m, 8416105, 32770, 9127805)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn15500(m, 23454072)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn16056(m, 9050393, 32770, 9127936)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = Fn16056(m, 8551855, 32770, 9127936)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn15500(m, 23372168)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn15500(m, 23372664)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn16056(m, 9185966, 32770, 9128102)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn16056(m, 9183761, 32770, 9128102)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn15500(m, 23454444)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn15500(m, 23372540)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn16056(m, 9130788, 32770, 9116008)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn16056(m, 8992692, 32770, 9116008)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn15500(m, 23373036)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = Fn16056(m, 9130928, 32770, 9186136)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn16056(m, 8992853, 32770, 9186136)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn15500(m, 23373408)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn16056(m, 8630288, 32770, 8630098)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn15500(m, 23454940)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn15500(m, 23455064)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn15500(m, 23455188)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn15500(m, 23455684)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn15500(m, 23455436)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn15500(m, 23455560)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn15500(m, 23455312)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = Fn16056(m, 9135756, 32770, 9127972)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = Fn16056(m, 9003712, 32770, 9127972)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn15500(m, 23456180)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn15500(m, 23455932)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn15500(m, 23456056)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn15500(m, 23455808)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn16056(m, 9124153, 32770, 9127963)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn16056(m, 8933146, 32770, 9127963)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn15500(m, 23456428)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn15500(m, 23456304)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn15500(m, 23456676)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn15500(m, 23456552)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn15500(m, 23456800)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = Fn16056(m, 9177659, 32770, 9128083)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = Fn16056(m, 9177314, 32770, 9128083)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn15500(m, 23457296)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn15500(m, 23457048)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn15500(m, 23457172)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn15500(m, 23456924)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn15500(m, 23457544)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn15500(m, 23457420)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = Fn16056(m, 9190238, 32770, 9128226)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = Fn16056(m, 9189539, 32770, 9128226)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = Fn16056(m, 9162969, 32770, 9128226)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = Fn16056(m, 9180864, 32770, 9128091)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = Fn16056(m, 9207911, 32770, 9128276)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Fn15500(m, 23458040)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	Fn15500(m, 23457792)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Fn15500(m, 23457916)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Fn15500(m, 23457668)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = Fn16056(m, 9100301, 32770, 9127944)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = Fn16056(m, 8771432, 32770, 9127944)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = Fn16056(m, 8739300, 32770, 9127944)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Fn15500(m, 23458536)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	Fn15500(m, 23458288)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	Fn15500(m, 23458412)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Fn15500(m, 23458164)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = Fn16056(m, 9020165, 32770, 9128065)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = Fn16056(m, 8446201, 32770, 9128065)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = Fn16056(m, 8971435, 32770, 9128065)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = Fn16056(m, 8971356, 32770, 9128065)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	Fn15500(m, 23458784)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	Fn15500(m, 23458660)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	Fn15500(m, 23459032)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	Fn15500(m, 23459156)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Fn15500(m, 23459280)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	Fn15500(m, 23458908)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	Fn15500(m, 23459404)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	Fn15500(m, 23461264)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	Fn15500(m, 23463000)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	Fn15500(m, 23461636)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	Fn15500(m, 23461884)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	Fn15500(m, 23462256)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = Fn16056(m, 8630193, 32770, 8630190)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	Fn15500(m, 23462628)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = Fn16056(m, 8936707, 32770, 8936704)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = Fn16056(m, 9162725, 32770, 9127981)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = Fn16056(m, 9162500, 32770, 9127981)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	Fn15500(m, 23459652)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	Fn15500(m, 23459528)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	Fn15500(m, 23459900)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	Fn15500(m, 23460024)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	Fn15500(m, 23460148)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	Fn15500(m, 23459776)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	Fn15500(m, 23460272)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	Fn15500(m, 23461388)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	Fn15500(m, 23463124)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	Fn15500(m, 23462008)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	Fn15500(m, 23462380)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = Fn16056(m, 8630301, 32770, 8630298)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	Fn15500(m, 23462752)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = Fn16056(m, 8936745, 32770, 8936742)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = Fn16056(m, 9190603, 32770, 9128234)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = Fn16056(m, 9190576, 32770, 9128234)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	Fn15500(m, 23460520)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	Fn15500(m, 23460396)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	Fn15500(m, 23460768)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	Fn15500(m, 23460892)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	Fn15500(m, 23461016)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	Fn15500(m, 23460644)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	Fn15500(m, 23461140)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	Fn15500(m, 23461512)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	Fn15500(m, 23463248)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	Fn15500(m, 23461760)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	Fn15500(m, 23462132)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	Fn15500(m, 23462504)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = Fn16056(m, 8630243, 32770, 8630240)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	Fn15500(m, 23462876)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = Fn16056(m, 8936726, 32770, 8936723)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = Fn16056(m, 9167649, 32770, 9128023)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b3 = Fn16056(m, 9166879, 32770, 9128023)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	Fn15500(m, 0)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	Fn15500(m, 0)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	Fn15500(m, 0)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	Fn15500(m, 0)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	Fn15500(m, 23463744)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	Fn15500(m, 23463372)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	Fn15500(m, 23463496)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	Fn15500(m, 23464860)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	Fn15500(m, 23465232)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	Fn15500(m, 23465604)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	Fn15500(m, 23463620)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	Fn15500(m, 23465976)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	Fn15500(m, 23466348)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	ci = Fn16056(m, 9162878, 32770, 9127993)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = Fn16056(m, 9162682, 32770, 9127993)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	Fn15500(m, 23464240)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	Fn15500(m, 23463868)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	Fn15500(m, 23463992)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	Fn15500(m, 23464984)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	Fn15500(m, 23465356)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	Fn15500(m, 23465728)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	Fn15500(m, 23464116)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	Fn15500(m, 23466100)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	Fn15500(m, 23466472)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	cv = Fn16056(m, 9190620, 32770, 9128246)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	cx = Fn16056(m, 9190583, 32770, 9128246)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	Fn15500(m, 23464736)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	Fn15500(m, 23464364)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	Fn15500(m, 23464488)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	Fn15500(m, 23465108)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	Fn15500(m, 23465480)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	Fn15500(m, 23465852)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	Fn15500(m, 23464612)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	Fn15500(m, 23466224)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	Fn15500(m, 23466596)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	cI = Fn16056(m, 9167858, 32770, 9128035)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	cK = Fn16056(m, 9167149, 32770, 9128035)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	Fn15500(m, 23466844)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	Fn15500(m, 23466720)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	Fn15500(m, 23467092)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	Fn15500(m, 23467216)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	Fn15500(m, 23467340)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	Fn15500(m, 23466968)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	cS = Fn16056(m, 9162886, 32770, 9128006)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	cU = Fn16056(m, 9162690, 32770, 9128006)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	Fn15500(m, 23467712)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	Fn15500(m, 23467588)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	Fn15500(m, 23467960)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	Fn15500(m, 23468084)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	Fn15500(m, 23468208)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	Fn15500(m, 23467836)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	c2 = Fn16056(m, 9190628, 32770, 9128259)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	c4 = Fn16056(m, 9190591, 32770, 9128259)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	Fn15500(m, 23468580)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	Fn15500(m, 23468456)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	Fn15500(m, 23468828)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	Fn15500(m, 23468952)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	Fn15500(m, 23469076)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	Fn15500(m, 23468704)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	dc = Fn16056(m, 9167866, 32770, 9128048)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	de = Fn16056(m, 9167157, 32770, 9128048)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	Fn15500(m, 23467464)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	Fn15500(m, 23468332)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	Fn15500(m, 23469200)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	Fn15500(m, 23469324)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	Fn15500(m, 23469448)
	a = m.M
	dk = m.ExcPending
	if dk == 0 {
		dl = 1
		*(*uint8)(unsafe.Add(a, _consts[49])) = uint8(dl)
		return
	}
a:
	return
}
func Fn16976(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aO, c, b, l, aP, K, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, L, a2, s, a3, a4, a5, a6, a7, a8, a9, ba, N, bb, e int32
	var bc, O, bd, be, P, bf, Q, R, bg, S, z, A, bh, T, B, U int32
	var V, W, C, X, t, Y, bi, Z, aa, D, ab, bj, ac, E, bk, F int32
	var bl, o, bm, bn, bo, ad, bp, ae, af, bq, br, bs, ag, bt, bu, bv int32
	var ah, bw, bx, by, bz, ai, bA, G, bB, bC, bD, bE, aj, bF, bG, bH int32
	var h, bI, ak, p, u, bJ, bK, bL, i, bM, al, v, bN, bO, bP, am int32
	var bQ, an, bR, ao, bS, bT, bU, bV, ap, bW, j, bX, aq, ar, q, w int32
	var bY, bZ, b0, f, b1, b2, b3, b4, as, b5, n, b6, b7, at, b8, b9 int32
	var ca, cb, au, cc, cd, av, r, ce, aw, cf, cg, H, x, ch, ci, cj int32
	var ck, cl, ax, k, cm, ay, I, y, cn, co, cp, g, cq, az, aA, cr int32
	var aB, cs, ct, cu, cv, aC, cw, cx, cy, aD, cz, cA, aE, cB, aF, aG int32
	var cC, aH, cD, cE, aI, cF, cG, cH, aJ, aK, cI, cJ, cK, cL, cM, cN int32
	var cO, cP, cQ, cR, cS, cT, cU, cV, aL, cW, cX, cY, aM, aN, cZ, c0 int32
	var d int32
	var J, c1, c2 int64
	aO = m.G0
	c = aO - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = 1
	switch l0 - l {
	case 0:
		goto h
	default:
		d = l
	case 2:
		goto y
	case 3:
		goto z
	case 4:
		goto A
	case 14:
		goto B
	}
b:
	m.G0 = c + 16
	return d
i:
	Fn16557(m, n)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	d = 0
	goto b
B:
	if b == 0 {
		d = l
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l3)+140))
	cW = *(*int32)(unsafe.Add(a, uint32(l3)+136))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn15841(m, cX, 8981047, 595)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aM
	if aL == aM {
		d = l
		goto b
	}
	aN = Fn15852(m, aL, 8981047, 598)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aN
	d = base.B2i32(aN != 0)
	goto b
y:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aJ == 0 {
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	if aK == 0 {
		goto d
	}
	cI = m.T0[aK].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if cI != 0 {
		goto d
	}
	d = 0
	goto b
A:
	s = b + 104
	a3 = Fn15101(m, 23438188, 9201853)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 == 0 {
		goto j
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a5&1048832 != 256 {
		goto j
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = a6
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(s))) = c2
	N = 1
C:
	if N == 0 {
		goto D
	}
E:
	e = Fn16844(m, b, 770, c+8)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e != 0 {
		goto k
	}
	if O == -1 {
		goto k
	}
	Fn14959(m)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	Fn14960(m, 8981047, 252, 8992991)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	P = 0
	Fn14961(m, 13, 183, 8457526, P)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	d = P
	goto b
h:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 32895
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = J
	a2 = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a2
	d = l
	goto b
z:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+124))
	K = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	if K == 0 {
		goto F
	}
	aQ = m.T0[K].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == 0 {
		d = 0
		goto b
	}
F:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn16572(m, aS)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn16588(m, aU)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn14084(m, aW)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn14084(m, aY)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn16460(m, a0, 10728)
	a = m.M
	a1 = m.ExcPending
	if a1 == 0 {
		goto h
	}
a:
	return 0
j:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	a9 = Fn14596(m, 23564504, 23438188, b, s, 0, a7, a8)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	N = a9
	goto C
D:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bb | 1048576
	goto E
k:
	if e != 0 {
		goto G
	}
	if O == -1 {
		goto l
	}
H:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bs | 128
l:
	ag = Fn16844(m, b, 90, c+8)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ag
	if ag != 0 {
		goto m
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bu == -1 {
		goto m
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bv | 128
m:
	ah = Fn16844(m, b, 88, c+8)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ah
	if ah != 0 {
		goto n
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bx == -1 {
		goto n
	}
	Fn14959(m)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	Fn14960(m, 8981047, 271, 8992991)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	ai = 0
	Fn14961(m, 13, 183, 8671509, ai)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	d = ai
	goto b
G:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	R = Q | 1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R
	bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bg <= 0 {
		goto I
	}
	S = Q | 5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = S
	z = S
	A = 1
J:
	bh = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 0 < bh {
		goto K
	}
	B = z
	U = A
L:
	V = *(*int32)(unsafe.Add(a, uint32(e)+20))
	W = base.B2i32(0 < V)
	if 0 < V {
		goto M
	}
	C = B
N:
	X = U + W
	if 1 < uint32(X) {
		goto O
	}
	t = C
P:
	Y = 0
	if base.B2i32(W == Y)&base.B2i32(uint32(X) < 2) == Y {
		goto Q
	}
R:
	bi = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if 0 < bi {
		goto S
	}
	aa = t
T:
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if D != 0 {
		goto U
	}
V:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if o == 0 {
		af = 1
		goto W
	}
	bm = *(*int32)(unsafe.Add(a, uint32(o)))
	if bm == 1 {
		goto X
	}
	ae = 1
Y:
	af = ae
W:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bq != 1 {
		goto o
	}
	br = *(*int32)(unsafe.Add(a, uint32(e)))
	if br != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 3
o:
	if af == 0 {
		goto H
	}
	goto l
I:
	z = R
	A = 0
	goto J
K:
	T = z | 8
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = T
	B = T
	U = A + 1
	goto L
M:
	C = B | 16
	goto N
O:
	t = C | 2
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	goto R
S:
	Z = t | 32
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Z
	aa = Z
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aa | 64
	ab = *(*int32)(unsafe.Add(a, uint32(D)))
	if ab <= 0 {
		goto Z
	}
	ac = *(*int32)(unsafe.Add(a, uint32(D)+8))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	if ab == 1 {
		F = E
		goto p
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+1)))
	F = bk<<8 | E
p:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F & 32895
	goto V
Z:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	F = bj
	goto p
X:
	bn = *(*int32)(unsafe.Add(a, uint32(o)+8))
	Fn16987(m, bn)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	ad = Fn16593(m, o, bl)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ad
	ae = base.B2i32(ad != 0)
	goto Y
n:
	G = Fn16844(m, b, 140, c+8)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	if G != 0 {
		goto q
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bC == -1 {
		goto q
	}
	Fn14959(m)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	Fn14960(m, 8981047, 277, 8992991)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	aj = 0
	Fn14961(m, 13, 183, 8587641, aj)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	d = aj
	goto b
q:
	if G == 0 {
		goto r
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bG != 0 {
		goto r
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bH | 128
r:
	h = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if h == 0 {
		goto aa
	}
	bI = *(*int32)(unsafe.Add(a, uint32(h)))
	ak = bI
ab:
	if ak <= 0 {
		goto s
	}
	p = 0
ac:
	u = 0
	if h == u {
		i = u
		goto e
	}
	if p < 0 {
		i = u
		goto e
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if bJ <= p {
		i = u
		goto e
	}
	bK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(bK+p<<2)))
	i = bL
e:
	if i == 0 {
		goto ad
	}
	bM = *(*int32)(unsafe.Add(a, uint32(i)))
	al = bM
ae:
	v = Fn16077(m, al)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if v == 857 {
		goto af
	}
ag:
	if i == 0 {
		goto ah
	}
	bP = *(*int32)(unsafe.Add(a, uint32(i)+4))
	am = base.B2i32(0 < bP)
ai:
	if am == 0 {
		goto c
	}
	if v == 90 {
		goto c
	}
	if v == 140 {
		goto c
	}
	if v == 770 {
		goto c
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bQ | 512
s:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bS == 0 {
		goto aj
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if j == 0 {
		goto ak
	}
	bX = *(*int32)(unsafe.Add(a, uint32(j)))
	aq = bX
al:
	if aq <= 0 {
		goto t
	}
	ar = 0
	q = 0
am:
	w = 0
	if j == w {
		f = w
		goto f
	}
	if q < 0 {
		f = w
		goto f
	}
	bY = *(*int32)(unsafe.Add(a, uint32(j)))
	if bY <= q {
		f = w
		goto f
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ+q<<2)))
	f = b0
f:
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if b1 == 0 {
		goto an
	}
	n = Fn16849(m, f, 771, c+12)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if n == 0 {
		goto ao
	}
ap:
	if n != 0 {
		goto aq
	}
	H = ar
ar:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = H
	x = Fn16849(m, f, 141, c+12)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if x == 0 {
		goto as
	}
at:
	if x != 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = -1
av:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ax
	k = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if k == ax {
		goto aw
	}
	cm = *(*int32)(unsafe.Add(a, uint32(k)))
	ay = cm
ax:
	if 0 < ay {
		goto u
	}
ay:
	aG = q + 1
	if j == 0 {
		goto az
	}
	cC = *(*int32)(unsafe.Add(a, uint32(j)))
	aH = cC
aA:
	if aG < aH {
		ar = H
		q = aG
		goto am
	}
t:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aI = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	if aI == 0 {
		goto v
	}
	cF = m.T0[aI].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if cF != 0 {
		goto v
	}
	d = 0
	goto b
aa:
	ak = -1
	goto ab
ad:
	al = 0
	goto ae
af:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bO | 4096
	goto ag
c:
	an = p + 1
	if h == 0 {
		goto aB
	}
	bR = *(*int32)(unsafe.Add(a, uint32(h)))
	ao = bR
aC:
	if an < ao {
		p = an
		goto ac
	}
	goto s
ah:
	am = 0
	goto ai
aB:
	ao = -1
	goto aC
aj:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bT | 128
	Fn14959(m)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	Fn14960(m, 8981047, 92, 8516043)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	ap = 0
	Fn14961(m, 13, 184, 8922141, ap)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	d = ap
	goto b
ak:
	aq = -1
	goto al
aD:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cD | 128
	goto t
an:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b2 | 128
	Fn14959(m)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	Fn14960(m, 8981047, 124, 8516043)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	as = 0
	Fn14961(m, 13, 184, 8922219, as)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	d = as
	goto b
w:
	goto aD
ao:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if b7 != -1 {
		goto w
	}
	goto ap
aq:
	at = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if at != 0 {
		goto aE
	}
aF:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b9 | 128
	Fn14959(m)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	Fn14960(m, 8981047, 144, 8516043)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	au = 0
	Fn14961(m, 13, 219, 8483152, au)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	Fn16557(m, n)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	d = au
	goto b
aG:
	av = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if av == 0 {
		goto aH
	}
	aw = av
aI:
	cf = Fn16457(m, aw, n)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if cf == 0 {
		goto i
	}
	H = n
	goto ar
aE:
	b8 = *(*int32)(unsafe.Add(a, uint32(at)+16))
	if b8 != 0 {
		goto aG
	}
	goto aF
aH:
	r = Fn16444(m)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if r != 0 {
		goto aJ
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = r
	if r == 0 {
		goto i
	}
	aw = r
	goto aI
aJ:
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = 10729
	goto aK
as:
	ci = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ci != -1 {
		goto w
	}
	goto at
au:
	cj = Fn14038(m, x)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = cj
	Fn14084(m, x)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto av
aw:
	ay = -1
	goto ax
u:
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	y = 0
	if k == y {
		g = y
		goto g
	}
	if I < 0 {
		g = y
		goto g
	}
	cn = *(*int32)(unsafe.Add(a, uint32(k)))
	if cn <= I {
		g = y
		goto g
	}
	co = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(co+I<<2)))
	g = cp
g:
	if g == 0 {
		goto aL
	}
	cq = *(*int32)(unsafe.Add(a, uint32(g)))
	az = cq
aM:
	aA = Fn16077(m, az)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if aA == 142 {
		goto aN
	}
aO:
	if g == 0 {
		goto aP
	}
	cy = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aD = base.B2i32(0 < cy)
aQ:
	if aA == 771 {
		goto x
	}
	if aD == 0 {
		goto x
	}
	cz = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cz | 512
x:
	cA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aE = cA + 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aE
	if k == 0 {
		goto aR
	}
	cB = *(*int32)(unsafe.Add(a, uint32(k)))
	aF = cB
aS:
	if aE < aF {
		goto u
	}
	goto ay
aL:
	az = 0
	goto aM
aN:
	aB = Fn16688(m, g)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if aB == 0 {
		goto aT
	}
	Fn14084(m, aB)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto aO
aT:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ct | 128
	Fn14959(m)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	Fn14960(m, 8981047, 192, 8516043)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	aC = 0
	Fn14961(m, 13, 184, 8922178, aC)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	d = aC
	goto b
aP:
	aD = 0
	goto aQ
aR:
	aF = -1
	goto aS
az:
	aH = -1
	goto aA
v:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cH | 256
	d = 1
	goto b
d:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn16572(m, cK)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn16588(m, cM)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn14084(m, cO)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn14084(m, cQ)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn16460(m, cS, 10728)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn15841(m, cU, 8981047, 331)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	d = l
	goto b
}
func Fn17719(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Y, ai, ax, aj, am, ak, an, ao, ay, Z, ap, al int32
	var i, aa, ab, ac, ad, ae, af, ag, j, k, J, L, K, N, O, P int64
	var Q, l, n, ah, az, aA, aB, aC, o, b, c, d, e, f, g, h int64
	var p, q, r, s, t, u, v, w, x, y, z, A, B, C, D, E int64
	var F, R, S, T, U, V, W, X, G, H, I, aq, ar, as, at, au int64
	var av, aw int64
	Y = l1 + 80
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+208))
	ax = 128
	*(*uint8)(unsafe.Add(a, uint32(Y+ai))) = uint8(ax)
	aj = ai + 1
	if uint32(aj) < 113 {
		goto c
	}
	am = 127 - ai
	if am != 0 {
		goto d
	}
e:
	Fn17720(m, l1, Y, 1)
	a = m.M
	ak = 0
f:
	an = 0
	ao = 112 - ak
	if ao != 0 {
		goto g
	}
h:
	i = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	aa = 56
	ab = 65280
	ac = 40
	ad = 16711680
	ae = 24
	af = 4278190080
	ag = 8
	*(*int64)(unsafe.Add(a, uint32(l1)+192)) = i<<(uint(aa)%64) | i&ab<<(uint(ac)%64) | (i&ad<<(uint(ae)%64) | i&af<<(uint(ag)%64)) | (int64(uint64(i)>>(uint(ag)%64))&af | int64(uint64(i)>>(uint(ae)%64))&ad | (int64(uint64(i)>>(uint(ac)%64))&ab | int64(uint64(i)>>(uint(aa)%64))))
	j = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	*(*int64)(unsafe.Add(a, uint32(l1)+200)) = j<<(uint(aa)%64) | j&ab<<(uint(ac)%64) | (j&ad<<(uint(ae)%64) | j&af<<(uint(ag)%64)) | (int64(uint64(j)>>(uint(ag)%64))&af | int64(uint64(j)>>(uint(ae)%64))&ad | (int64(uint64(j)>>(uint(ac)%64))&ab | int64(uint64(j)>>(uint(aa)%64))))
	Fn17720(m, l1, Y, 1)
	a = m.M
	if l0 == 0 {
		al = an
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+212))
	switch ay - 24 {
	case 0:
		goto i
	default:
		al = an
	case 4:
		goto j
	case 8:
		goto k
	case 24:
		goto l
	case 40:
		goto m
	}
b:
	return al
c:
	ak = aj
	goto f
d:
	base.MemoryFill(m, Y+aj, int32(0), am)
	goto e
g:
	base.MemoryFill(m, Y+ak, int32(0), ao)
	goto h
a:
	al = 1
	goto b
m:
	Z = 0
n:
	I = *(*int64)(unsafe.Add(a, uint32(l1+Z)))
	aq = 56
	ar = 65280
	as = 40
	at = 16711680
	au = 24
	av = 4278190080
	aw = 8
	*(*int64)(unsafe.Add(a, uint32(l0+Z))) = I<<(uint(aq)%64) | I&ar<<(uint(as)%64) | (I&at<<(uint(au)%64) | I&av<<(uint(aw)%64)) | (int64(uint64(I)>>(uint(aw)%64))&av | int64(uint64(I)>>(uint(au)%64))&at | (int64(uint64(I)>>(uint(as)%64))&ar | int64(uint64(I)>>(uint(aq)%64))))
	ap = Z + 8
	if ap != 64 {
		Z = ap
		goto n
	}
	goto a
i:
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	R = 56
	S = 65280
	T = 40
	U = 16711680
	V = 24
	W = 4278190080
	X = 8
	*(*int64)(unsafe.Add(a, uint32(l0))) = F<<(uint(R)%64) | F&S<<(uint(T)%64) | (F&U<<(uint(V)%64) | F&W<<(uint(X)%64)) | (int64(uint64(F)>>(uint(X)%64))&W | int64(uint64(F)>>(uint(V)%64))&U | (int64(uint64(F)>>(uint(T)%64))&S | int64(uint64(F)>>(uint(R)%64))))
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G<<(uint(R)%64) | G&S<<(uint(T)%64) | (G&U<<(uint(V)%64) | G&W<<(uint(X)%64)) | (int64(uint64(G)>>(uint(X)%64))&W | int64(uint64(G)>>(uint(V)%64))&U | (int64(uint64(G)>>(uint(T)%64))&S | int64(uint64(G)>>(uint(R)%64))))
	H = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = H<<(uint(R)%64) | H&S<<(uint(T)%64) | (H&U<<(uint(V)%64) | H&W<<(uint(X)%64)) | (int64(uint64(H)>>(uint(X)%64))&W | int64(uint64(H)>>(uint(V)%64))&U | (int64(uint64(H)>>(uint(T)%64))&S | int64(uint64(H)>>(uint(R)%64))))
	goto a
k:
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	v = 56
	w = 65280
	x = 40
	y = 16711680
	z = 24
	A = 4278190080
	B = 8
	*(*int64)(unsafe.Add(a, uint32(l0))) = u<<(uint(v)%64) | u&w<<(uint(x)%64) | (u&y<<(uint(z)%64) | u&A<<(uint(B)%64)) | (int64(uint64(u)>>(uint(B)%64))&A | int64(uint64(u)>>(uint(z)%64))&y | (int64(uint64(u)>>(uint(x)%64))&w | int64(uint64(u)>>(uint(v)%64))))
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C<<(uint(v)%64) | C&w<<(uint(x)%64) | (C&y<<(uint(z)%64) | C&A<<(uint(B)%64)) | (int64(uint64(C)>>(uint(B)%64))&A | int64(uint64(C)>>(uint(z)%64))&y | (int64(uint64(C)>>(uint(x)%64))&w | int64(uint64(C)>>(uint(v)%64))))
	D = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = D<<(uint(v)%64) | D&w<<(uint(x)%64) | (D&y<<(uint(z)%64) | D&A<<(uint(B)%64)) | (int64(uint64(D)>>(uint(B)%64))&A | int64(uint64(D)>>(uint(z)%64))&y | (int64(uint64(D)>>(uint(x)%64))&w | int64(uint64(D)>>(uint(v)%64))))
	E = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = E<<(uint(v)%64) | E&w<<(uint(x)%64) | (E&y<<(uint(z)%64) | E&A<<(uint(B)%64)) | (int64(uint64(E)>>(uint(B)%64))&A | int64(uint64(E)>>(uint(z)%64))&y | (int64(uint64(E)>>(uint(x)%64))&w | int64(uint64(E)>>(uint(v)%64))))
	goto a
l:
	o = *(*int64)(unsafe.Add(a, uint32(l1)))
	b = 56
	c = 65280
	d = 40
	e = 16711680
	f = 24
	g = 4278190080
	h = 8
	*(*int64)(unsafe.Add(a, uint32(l0))) = o<<(uint(b)%64) | o&c<<(uint(d)%64) | (o&e<<(uint(f)%64) | o&g<<(uint(h)%64)) | (int64(uint64(o)>>(uint(h)%64))&g | int64(uint64(o)>>(uint(f)%64))&e | (int64(uint64(o)>>(uint(d)%64))&c | int64(uint64(o)>>(uint(b)%64))))
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p<<(uint(b)%64) | p&c<<(uint(d)%64) | (p&e<<(uint(f)%64) | p&g<<(uint(h)%64)) | (int64(uint64(p)>>(uint(h)%64))&g | int64(uint64(p)>>(uint(f)%64))&e | (int64(uint64(p)>>(uint(d)%64))&c | int64(uint64(p)>>(uint(b)%64))))
	q = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = q<<(uint(b)%64) | q&c<<(uint(d)%64) | (q&e<<(uint(f)%64) | q&g<<(uint(h)%64)) | (int64(uint64(q)>>(uint(h)%64))&g | int64(uint64(q)>>(uint(f)%64))&e | (int64(uint64(q)>>(uint(d)%64))&c | int64(uint64(q)>>(uint(b)%64))))
	r = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = r<<(uint(b)%64) | r&c<<(uint(d)%64) | (r&e<<(uint(f)%64) | r&g<<(uint(h)%64)) | (int64(uint64(r)>>(uint(h)%64))&g | int64(uint64(r)>>(uint(f)%64))&e | (int64(uint64(r)>>(uint(d)%64))&c | int64(uint64(r)>>(uint(b)%64))))
	s = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = s<<(uint(b)%64) | s&c<<(uint(d)%64) | (s&e<<(uint(f)%64) | s&g<<(uint(h)%64)) | (int64(uint64(s)>>(uint(h)%64))&g | int64(uint64(s)>>(uint(f)%64))&e | (int64(uint64(s)>>(uint(d)%64))&c | int64(uint64(s)>>(uint(b)%64))))
	t = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = t<<(uint(b)%64) | t&c<<(uint(d)%64) | (t&e<<(uint(f)%64) | t&g<<(uint(h)%64)) | (int64(uint64(t)>>(uint(h)%64))&g | int64(uint64(t)>>(uint(f)%64))&e | (int64(uint64(t)>>(uint(d)%64))&c | int64(uint64(t)>>(uint(b)%64))))
	goto a
j:
	k = *(*int64)(unsafe.Add(a, uint32(l1)))
	J = 56
	L = 65280
	K = 40
	N = 16711680
	O = 24
	P = 4278190080
	Q = 8
	*(*int64)(unsafe.Add(a, uint32(l0))) = k<<(uint(J)%64) | k&L<<(uint(K)%64) | (k&N<<(uint(O)%64) | k&P<<(uint(Q)%64)) | (int64(uint64(k)>>(uint(Q)%64))&P | int64(uint64(k)>>(uint(O)%64))&N | (int64(uint64(k)>>(uint(K)%64))&L | int64(uint64(k)>>(uint(J)%64))))
	l = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l<<(uint(J)%64) | l&L<<(uint(K)%64) | (l&N<<(uint(O)%64) | l&P<<(uint(Q)%64)) | (int64(uint64(l)>>(uint(Q)%64))&P | int64(uint64(l)>>(uint(O)%64))&N | (int64(uint64(l)>>(uint(K)%64))&L | int64(uint64(l)>>(uint(J)%64))))
	n = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = n<<(uint(J)%64) | n&L<<(uint(K)%64) | (n&N<<(uint(O)%64) | n&P<<(uint(Q)%64)) | (int64(uint64(n)>>(uint(Q)%64))&P | int64(uint64(n)>>(uint(O)%64))&N | (int64(uint64(n)>>(uint(K)%64))&L | int64(uint64(n)>>(uint(J)%64))))
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	az = int64(uint64(ah) >> 32)
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(az)
	aA = int64(uint64(ah) >> (uint(K) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(aA)
	aB = int64(uint64(ah) >> 48)
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(aB)
	aC = int64(uint64(ah) >> (uint(J) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(aC)
	goto a
}
func Fn20170(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, n, c, ab, ac, a0, a1, ad, a2, a3, a4, L, a5, b, a6, a7 int32
	var a8, t, a9, N, O, q, P, ba, Q, ae, af, z, ag, u, A, ah int32
	var bb, bc, ai, v, aj, bd, ak, R, al, be, bf, am, B, bg, C, an int32
	var D, E, d, ao, bh, bi, i, bj, ap, aq, bk, ar, bl, bm, as, at int32
	var bn, bo, au, bp, av, F, bq, br, l, k, bs, S, o, bt, aw, bu int32
	var bv, bw, bx, ax, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ int32
	var bK, bL, j, bM, ay, bN, az, bO, bP, bQ, bR, aA, bS, w, bT, x int32
	var bU, bV, bW, aB, bX, bY, aC, aD, bZ, y, s, aE, b0, b1, b2, T int32
	var b3, b4, b5, aF, b6, aG, b7, aH, b8, b9, ca, U, aI, cb, cc, cd int32
	var ce, cf, cg, ch, ci, cj, ck, cl, V, cm, aJ, aK, aL, cn, co, cp int32
	var aM, aN, cq, cr, aO, r, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB int32
	var G, aP, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, H int32
	var I, J, cP, g, e, f, h, cQ, cR, aQ, cS, cT, cU, cV, cW, cX int32
	var cY, cZ, c0, c1, aR, c2, aS, c3, c4, c5, c6, aT, c7, aU, W, c8 int32
	var aV, aW, K int32
	var c9, da, db, dc, dd, de, X, Y, df, dg, dh, di, Z, dj, dk, aX int64
	var dl, aY, aZ, dm, dn, aa int64
	_, _, _, _, _, _, _, _, _, _, _ = b9, cg, ci, co, cw, cy, cD, cJ, cL, cW, cY
	p = 0
	n = m.G0
	c = n + -64
	m.G0 = c
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = p
	c9 = *(*int64)(unsafe.Add(a, uint32(l0)+168))
	*(*uint32)(unsafe.Add(a, uint32(c)+20)) = uint32(c9)
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	a0 = *(*int32)(unsafe.Add(a, uint32(ac)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+24))
	ad = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, ac, n+-24)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if ad != 0 {
		H = ad
		I = p
		J = p
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	da = int64(*(*int32)(unsafe.Add(a, uint32(a4)+8)))
	L = Fn20175(m, a3, da+1, n+-40)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if L != 0 {
		t = L
		goto k
	}
	if b == 0 {
		t = L
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(ab)+32))
	a7 = m.T0[a6].(func(*base.Module, int32, int32, int32, int32) int32)(m, ab, b, 0, n+-36)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	t = a7
k:
	if t != 0 {
		D = t
		E = p
		goto f
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if a9 == 0 {
		D = t
		E = p
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = 0
	N = l0 + 80
	O = base.B2i32(l1 == 0)
	q = p
g:
	db = *(*int64)(unsafe.Add(a, uint32(c)+40))
	P = Fn20176(m, l0, l1, db, n+-28, n+-32)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if P != 0 {
		goto r
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if ae == -1 {
		goto s
	}
	z = ae
t:
	X = *(*int64)(unsafe.Add(a, uint32(N)))
	if l1|z != 0 {
		goto u
	}
	Y = base.I64_extend_i32_u(Q)
	df = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if Y+df != X {
		u = z
		Z = Y
		goto l
	}
	dg = *(*int64)(unsafe.Add(a, uint32(c)+40))
	dh = *(*int64)(unsafe.Add(a, uint32(l0)+168))
	di = base.I64_div_s(dg-X, dh+8)
	ag = base.I32_wrap_i64(di)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ag
	u = ag
	Z = Y
l:
	if X != Z {
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ah = Fn19962(m, l0, A)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ah != 0 {
		H = ah
		I = b
		J = q
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = A
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if uint32(A) <= uint32(bc) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = A
m:
	if u == 0 {
		goto g
	}
	ai = O
	v = q
	aj = 0
v:
	if ai&1 == 0 {
		goto w
	}
x:
	am = 0
	B = Fn20177(m, l0, N, am, 1, am)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if B != 0 {
		goto y
	}
	C = 1
	an = aj + C
	if an != u {
		ai = C
		v = v + C
		aj = an
		goto v
	}
	O = C
	q = u + q
	goto g
b:
	if l1 == 0 {
		goto n
	}
	if f == 0 {
		goto n
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cQ
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	Fn19851(m, 539, 8566726, c)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
n:
	if e != 0 {
		goto z
	}
A:
	aR = 512
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if c2 != 0 {
		K = aR
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	c3 = *(*int32)(unsafe.Add(a, uint32(aS)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+48))
	c5 = m.T0[c4].(func(*base.Module, int32) int32)(m, aS)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	if c5&4096 != 0 {
		K = aR
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	c7 = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(c7)+44))
	if aU == 0 {
		K = 4096
		goto h
	}
	W = m.T0[aU].(func(*base.Module, int32) int32)(m, aT)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	if 65536 <= uint32(W) {
		goto B
	}
	aV = W
C:
	if W < 32 {
		goto D
	}
	aW = aV
E:
	K = aW
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = K
	m.G0 = c - -64
	return g
d:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(cP)
	g = H
	e = I
	f = J
	h = l0 + 12
	goto b
a:
	return 0
i:
	ao = Fn20117(m, l0, n+-44, -1)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(bi)
	i = l0 + 12
	if ao != 0 {
		g = ao
		e = b
		f = d
		h = i
		goto b
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if 252 < uint32((bj-4)&255) {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if aq == 0 {
		goto o
	}
	bk = *(*int32)(unsafe.Add(a, uint32(aq)+40))
	ar = m.T0[bk].(func(*base.Module, int32, int32, int32) int32)(m, ap, 21, 0)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	switch ar {
	case 0, 12:
		goto o
	default:
		g = ar
		e = b
		f = d
		h = i
		goto b
	}
f:
	if D != 0 {
		H = D
		I = b
		J = E
		goto d
	}
	d = E
	goto i
r:
	if P == 101 {
		d = q
		goto i
	}
	H = P
	I = b
	J = q
	goto d
s:
	dc = *(*int64)(unsafe.Add(a, uint32(c)+40))
	dd = *(*int64)(unsafe.Add(a, uint32(l0)+168))
	de = base.I64_div_s(dc-base.I64_extend_i32_u(Q), dd+8)
	af = base.I32_wrap_i64(de)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = af
	z = af
	goto t
u:
	u = z
	Z = base.I64_extend_i32_u(Q)
	goto l
F:
	dj = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(N))) = dj
	O = 1
	q = v
	goto g
w:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = bd + 1
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if ak != 0 {
		goto G
	}
H:
	be = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	Fn20118(m, be, 0)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto x
G:
	R = ak
I:
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = 1
	al = *(*int32)(unsafe.Add(a, uint32(R)+48))
	if al != 0 {
		R = al
		goto I
	}
	goto H
y:
	if B == 101 {
		goto F
	}
	if B == 522 {
		d = v
		goto i
	}
	D = B
	E = v
	goto f
e:
	av = 0
	F = Fn19963(m, l0, base.B2i32(b != av), av)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if b == 0 {
		g = F
		e = b
		f = d
		h = i
		goto b
	}
	if F != 0 {
		g = F
		e = b
		f = d
		h = i
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if br == 0 {
		g = F
		e = b
		f = d
		h = i
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = 0
	bs = Fn27955(m, b)
	a = m.M
	S = bs & 1073741823
	if uint32(S) < 4 {
		g = k
		e = b
		f = d
		h = i
		goto b
	}
	o = S + b
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(o-3))))
	if bt != 57 {
		g = k
		e = b
		f = d
		h = i
		goto b
	}
	if uint32(S) < 12 {
		g = k
		e = b
		f = d
		h = i
		goto b
	}
	aw = o - 12
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(aw))))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(aw+2))))
	if bu^27949|(bv^106) != 0 {
		g = k
		e = b
		f = d
		h = i
		goto b
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(o-9))))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+uint32(_consts[51]))))
	if bx&8 == 0 {
		g = k
		e = b
		f = d
		h = i
		goto b
	}
	ax = 8
	by = int32(*(*uint8)(unsafe.Add(a, uint32(o-ax))))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(by)+uint32(_consts[51]))))
	if bz&ax == 0 {
		g = k
		e = b
		f = d
		h = i
		goto b
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(o-7))))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+uint32(_consts[51]))))
	if bB&8 == 0 {
		g = k
		e = b
		f = d
		h = i
		goto b
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(o-6))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+uint32(_consts[51]))))
	if bD&8 == 0 {
		g = k
		e = b
		f = d
		h = i
		goto b
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(o-5))))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+uint32(_consts[51]))))
	if bF&8 == 0 {
		g = k
		e = b
		f = d
		h = i
		goto b
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(o-4))))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+uint32(_consts[51]))))
	if bH&8 == 0 {
		g = k
		e = b
		f = d
		h = i
		goto b
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(o-2))))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+uint32(_consts[51]))))
	if bJ&8 == 0 {
		g = k
		e = b
		f = d
		h = i
		goto b
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(o-1))))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+uint32(_consts[51]))))
	if bL&8 == 0 {
		g = k
		e = b
		f = d
		h = i
		goto b
	}
	dk = int64(*(*int32)(unsafe.Add(a, uint32(l)+4)))
	aX = dk << 1
	j = Fn19863(m, aX)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if j == 0 {
		goto J
	}
	ay = base.I32_wrap_i64(aX)
	if ay != 0 {
		goto K
	}
L:
	bN = *(*int32)(unsafe.Add(a, uint32(l)+24))
	az = m.T0[bN].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l, b, j, 16385, 0)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if az != 0 {
		G = az
		goto j
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(j)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+24))
	aA = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, j, n+-8)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if aA != 0 {
		G = aA
		goto j
	}
	dl = *(*int64)(unsafe.Add(a, uint32(c)+56))
	w = Fn19863(m, dl+6)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if w == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	x = w + 4
	bU = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bV = *(*int32)(unsafe.Add(a, uint32(j)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	aB = m.T0[bW].(func(*base.Module, int32, int32, int32, int64) int32)(m, j, x, bU, 0)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if aB != 0 {
		r = aB
		goto c
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(x+bY))) = uint8(aC)
	aD = 1
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*uint8)(unsafe.Add(a, uint32(x+bZ+aD))) = uint8(aC)
	aY = *(*int64)(unsafe.Add(a, uint32(c)+56))
	if 0 < aY {
		goto N
	}
	aK = aD
O:
	aL = *(*int32)(unsafe.Add(a, uint32(j)))
	if aL != 0 {
		goto P
	}
Q:
	aM = 0
	if aK != 0 {
		r = aM
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l)+28))
	if aN == 0 {
		r = aM
		goto c
	}
	cq = m.T0[aN].(func(*base.Module, int32, int32, int32) int32)(m, l, b, 0)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	r = cq
c:
	cs = *(*int32)(unsafe.Add(a, _consts[52]))
	if cs != 0 {
		goto R
	}
S:
	cA = *(*int32)(unsafe.Add(a, _consts[53]))
	m.T0[cA].(func(*base.Module, int32))(m, w)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	G = r
j:
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	if aP != 0 {
		goto T
	}
U:
	cF = *(*int32)(unsafe.Add(a, _consts[52]))
	if cF != 0 {
		goto V
	}
W:
	cN = *(*int32)(unsafe.Add(a, _consts[53]))
	m.T0[cN].(func(*base.Module, int32))(m, j)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	g = G
	e = b
	f = d
	h = i
	goto b
o:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if bm != 0 {
		goto e
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if as == 0 {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bn = *(*int32)(unsafe.Add(a, uint32(at)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+20))
	au = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, at, as)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if au != 0 {
		g = au
		e = b
		f = d
		h = i
		goto b
	}
	goto e
J:
	g = 7
	e = b
	f = d
	h = i
	goto b
K:
	base.MemoryFill(m, j, int32(0), ay)
	goto L
M:
	G = 7
	goto j
p:
	r = aO
	goto c
N:
	y = j + bP
	s = x
	aZ = aY
	aE = p
X:
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	b1 = Fn27948(m, s, b0)
	a = m.M
	if b1 != 0 {
		goto Y
	}
	V = 1
	aa = aZ
Z:
	cm = Fn27955(m, s)
	a = m.M
	aJ = s + cm&1073741823 + 1
	if base.I64_extend_i32_s(aJ-x) < aa {
		s = aJ
		aZ = aa
		aE = V
		goto X
	}
	aK = base.B2i32(V == 0)
	goto O
Y:
	b2 = *(*int32)(unsafe.Add(a, uint32(l)+32))
	T = m.T0[b2].(func(*base.Module, int32, int32, int32, int32) int32)(m, l, s, 0, n+-12)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if T != 0 {
		r = T
		goto c
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if b4 == 0 {
		goto q
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l)+24))
	aF = m.T0[b5].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l, s, y, 16385, 0)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if aF != 0 {
		aO = aF
		goto p
	}
	dm = int64(*(*int32)(unsafe.Add(a, uint32(l)+8)))
	aG = Fn20175(m, y, dm+1, n+-16)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(y)))
	if aH != 0 {
		goto aa
	}
ab:
	if aG != 0 {
		aO = aG
		goto p
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if U == 0 {
		goto q
	}
	aI = U - 4
	cb = Fn27948(m, U, b)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, _consts[52]))
	if cc != 0 {
		goto ac
	}
ad:
	ck = *(*int32)(unsafe.Add(a, _consts[53]))
	m.T0[ck].(func(*base.Module, int32))(m, aI)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if cb == 0 {
		r = T
		goto c
	}
q:
	dn = *(*int64)(unsafe.Add(a, uint32(c)+56))
	V = aE
	aa = dn
	goto Z
aa:
	b8 = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	b9 = m.T0[b8].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	goto ab
ac:
	cd = *(*int32)(unsafe.Add(a, _consts[54]))
	ce = m.T0[cd].(func(*base.Module, int32) int32)(m, aI)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = 25702016
	ch = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = ch - ce
	ci = 25702052
	cj = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, _consts[56])) = cj - 1
	goto ad
P:
	cn = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	co = m.T0[cn].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	goto Q
R:
	ct = *(*int32)(unsafe.Add(a, _consts[54]))
	cu = m.T0[ct].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	cw = 25702016
	cx = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = cx - cu
	cy = 25702052
	cz = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, _consts[56])) = cz - 1
	goto S
T:
	cC = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	cD = m.T0[cC].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	goto U
V:
	cG = *(*int32)(unsafe.Add(a, _consts[54]))
	cH = m.T0[cG].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	cJ = 25702016
	cK = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = cK - cH
	cL = 25702052
	cM = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, _consts[56])) = cM - 1
	goto W
z:
	aQ = e - 4
	cS = *(*int32)(unsafe.Add(a, _consts[52]))
	if cS != 0 {
		goto ae
	}
af:
	c0 = *(*int32)(unsafe.Add(a, _consts[53]))
	m.T0[c0].(func(*base.Module, int32))(m, aQ)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto A
ae:
	cT = *(*int32)(unsafe.Add(a, _consts[54]))
	cU = m.T0[cT].(func(*base.Module, int32) int32)(m, aQ)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	cW = 25702016
	cX = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = cX - cU
	cY = 25702052
	cZ = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, _consts[56])) = cZ - 1
	goto af
B:
	aV = 65536
	goto C
D:
	aW = 512
	goto E
}
func Fn20582(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) {
	a := m.M
	var o, ap, d, bA, p, b, L, bB, bC, bD, bE, e, bF, bG, bH, bI int32
	var u, N, aq, ar, as, O, at, au, P, av, bJ, bK, aw, ax, ay, az int32
	var aA, aB, aC, v, bL, bM, Q, R, S, aD, bN, bO, aE, aF, T, bP int32
	var bQ, aG, aH, bR, f, q, bS, bT, bU, aI, aJ, aK, r, bV, bW, aL int32
	var aM, bX, bY, aN, bZ, k, aO, U, b0, b1, aP, g, b2, V, b3, b4 int32
	var b5, b6, s, aQ, aR, aS, W, c, X, w, b7, Y, x, l, aT, aU int32
	var b8, y, z, A, b9, ca, cb, Z, aa, aV, aW, ab, aX, aY, cc, aZ int32
	var a0, a1, B, cd, ce, C, cf, cg, D, a2, a3, ch, h, ci, cj, ck int32
	var cl, cm, cn, a4, E, co, cp, cq, cr, i, cs, ct, ac, ad, cu, n int32
	var F, cv, cw, ae, cx, cy, cz, cA, t, a5, cB, a6, G, af, a7, cC int32
	var cD, cE, cF, cG, cH, a8, cI, a9, cJ, cK, ag, cL, ba, cM, cN, cO int32
	var H, bb, cP, bc, bd, cQ, cR, I, ah, be, bf, ai, bg, bh, bi, aj int32
	var bj, cS, cT, bk, bl, bm, bn, bo, bp, bq, J, cU, cV, ak, al, am int32
	var br, cW, cX, bs, bt, an, bu, ao, bv, cY, cZ, bw, j, c0, c1, c2 int32
	var c3, c4, c5, bx, by, bz, K, c6, c7, c8, c9, da int32
	var db int64
	_, _, _, _, _ = bC, b4, cp, cy, cM
	o = 0
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	d = ap - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = d
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if bA&128 != 0 {
		goto y
	}
	p = 31
z:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l9 != 0 {
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bB <= L {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L + 1
	bE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	e = bE + L*20
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l6
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l5
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l3
	bF = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(bF)
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(p)
	bG = 253
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(bG)
m:
	bH = *(*int32)(unsafe.Add(a, uint32(l0)))
	db = *(*int64)(unsafe.Add(a, uint32(bH)+32))
	if db&16384 == 0 {
		goto f
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+43)))
	if bI != 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if aq == 0 {
		goto B
	}
	ar = aq
	as = 0
	O = N + 1
C:
	at = (as + ar&223) * -1640531535
	au = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if au != 0 {
		ar = au
		as = at
		O = O + 1
		goto C
	}
	P = at
D:
	av = *(*int32)(unsafe.Add(a, uint32(u)+68))
	if av != 0 {
		goto E
	}
	ax = u + 60
	ay = u - -64
F:
	az = 25702500
	aA = *(*int32)(unsafe.Add(a, uint32(ax)))
	if aA == 0 {
		T = az
		goto g
	}
	aB = ay
	aC = aA
G:
	v = *(*int32)(unsafe.Add(a, uint32(aB)))
	bL = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if P != bL {
		goto n
	}
	bM = *(*int32)(unsafe.Add(a, uint32(v)+12))
	Q = bM
	R = N
H:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if S == aD {
		goto I
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[57]))))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+uint32(_consts[57]))))
	if bN != bO {
		goto n
	}
J:
	aE = 1
	Q = Q + aE
	R = R + aE
	goto H
y:
	p = 28
	goto z
A:
	bC = Fn20049(m, b, p, l3, d, l5, l6)
	a = m.M
	bD = m.ExcPending
	if bD == 0 {
		goto m
	}
a:
	return
o:
	if l2|aH != 0 {
		goto K
	}
	n = l10
	F = o
L:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+43)))
	if cv == 2 {
		goto h
	}
	Fn20595(m, l0, l1, l3, l4, 0, n)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cx = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cx <= ae {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ae + 1
	cA = *(*int32)(unsafe.Add(a, uint32(b)+104))
	t = cA + ae*20
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = a5
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = a5
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = l7
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(t))) = 132
N:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if cB == 0 {
		goto p
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if a6 == 0 {
		goto b
	}
	G = 0
O:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(G+a6))))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[58]))))
	if af == a7 {
		goto P
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(af)+uint32(_consts[57]))))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+uint32(_consts[57]))))
	if cC != cD {
		goto b
	}
Q:
	G = G + 1
	goto O
q:
	aH = aG
	goto o
f:
	aG = 0
	goto q
R:
	if bQ != 0 {
		aG = 1
		goto q
	}
	goto f
B:
	P = 0
	goto D
E:
	bJ = *(*int32)(unsafe.Add(a, uint32(u)+56))
	bK = base.I32_rem_u_s(P, bJ)
	aw = av + bK<<3
	ax = aw
	ay = aw + 4
	goto F
g:
	bP = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if bP != 0 {
		goto S
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	goto R
T:
	T = az
	goto g
n:
	aF = aC - 1
	if aF != 0 {
		aB = v
		aC = aF
		goto G
	}
	goto T
I:
	if S != 0 {
		goto J
	}
	T = v
	goto g
S:
	aH = 1
	goto o
K:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+43)))
	if bR == 2 {
		goto U
	}
	if l2 == 0 {
		U = o
		goto r
	}
	f = l2
	q = o
V:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if bS != 129 {
		k = q
		goto c
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if bT&3 == 0 {
		k = q
		goto c
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
	if bU != 0 {
		k = -1
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if aI != 0 {
		goto W
	}
	aJ = l0
X:
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+128))
	if aK != 0 {
		goto Y
	}
Z:
	aM = Fn20769(m, l0, f, l1, l8)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bY)+68)) = -1
	if aM != 0 {
		aN = aM
		goto s
	}
	k = q
c:
	aO = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if aO != 0 {
		f = aO
		q = k
		goto V
	}
	U = k
r:
	b0 = Fn20589(m, l0, l1)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	g = aP + 1
	b2 = int32(*(*int16)(unsafe.Add(a, uint32(l1)+34)))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = g + b2
	V = *(*int32)(unsafe.Add(a, uint32(b)+108))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if b3 <= V {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = V + 1
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	s = b6 + V*20
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = aQ
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aQ
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = l5
	*(*int32)(unsafe.Add(a, uint32(s))) = 82
ab:
	aR = int32(*(*int16)(unsafe.Add(a, uint32(l1)+34)))
	if 0 < aR {
		goto ac
	}
ad:
	if l2 == 0 {
		ac = l10
		goto t
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b)+108))
	h = l2
ae:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if ci != 129 {
		goto d
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if cj != 1 {
		goto d
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(h)+10)))
	if ck == 0 {
		goto af
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if cm != 0 {
		goto d
	}
	Fn20771(m, l0, h, l1, g)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
d:
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if a4 != 0 {
		h = a4
		goto ae
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if E <= ch {
		ac = l10
		goto t
	}
	co = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if co <= E {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E + 1
	cr = *(*int32)(unsafe.Add(a, uint32(b)+104))
	i = cr + E*20
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = l6
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l5
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = l3
	cs = 0
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(cs)
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(p)
	ct = 253
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(ct)
ah:
	ac = -1
t:
	ad = 0
	Fn20594(m, l0, l1, g, ad, ad, ad)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	n = ac
	F = g
	goto L
U:
	U = -1
	goto r
s:
	bZ = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	k = bZ | q
	goto c
W:
	aJ = aI
	goto X
Y:
	r = aK
ai:
	bV = *(*int32)(unsafe.Add(a, uint32(r)))
	if f == bV {
		goto aj
	}
ak:
	aL = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if aL != 0 {
		r = aL
		goto ai
	}
	goto Z
aj:
	bW = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if bW == l8 {
		aN = r
		goto s
	}
	goto ak
aa:
	b4 = Fn20060(m, b, 82, l5, g, 0)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto ab
ac:
	aS = b0 | U
	W = aR
	c = o
	X = o
al:
	if aS != -1 {
		goto am
	}
an:
	w = base.I32_extend16_s(c)
	if w < 0 {
		C = w
		goto i
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if b7&32 == 0 {
		C = w
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if c&65535 == 0 {
		goto ao
	}
	x = 0
	if 3 <= uint32(c-1) {
		goto ap
	}
	aV = x
	aW = x
aq:
	ab = Y + aW*12 + 10
	aX = aV
	aY = X & 3
ar:
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	aZ = 1
	a0 = int32(uint32(cc^-1)>>5)&aZ + aX
	a1 = aY - aZ
	if a1 != 0 {
		ab = ab + 12
		aX = a0
		aY = a1
		goto ar
	}
	B = a0
u:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(Y+w*12)+10)))
	if cd&32 == 0 {
		goto as
	}
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+36)))
	C = ce + (c - B)
i:
	Fn20578(m, b, l1, l3, c, aP+2+base.I32_extend16_s(C))
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+34)))
	D = cg
v:
	a2 = 1
	a3 = c + a2
	if a3 < base.I32_extend16_s(D) {
		W = D
		c = a3
		X = X + a2
		goto al
	}
	goto ad
am:
	if 31 < uint32(c) {
		D = W
		goto v
	}
	if int32(uint32(aS)>>(uint(c)%32))&1 == 0 {
		D = W
		goto v
	}
	goto an
ao:
	B = 0
	goto u
ap:
	l = Y + 46
	aT = x
	aU = x
at:
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(l-36))))
	y = -1
	z = 5
	A = 1
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(l-24))))
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(l-12))))
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	Z = int32(uint32(b8^y)>>(uint(z)%32))&A + aT + int32(uint32(b9^y)>>(uint(z)%32))&A + int32(uint32(ca^y)>>(uint(z)%32))&A + int32(uint32(cb^y)>>(uint(z)%32))&A
	aa = aU + 4
	if c&2147450876 != aa {
		l = l + 48
		aT = Z
		aU = aa
		goto at
	}
	if c&3 == 0 {
		B = Z
		goto u
	}
	aV = Z
	aW = aa
	goto aq
as:
	C = B
	goto i
af:
	Fn20770(m, l0, h, l1, g, l8, d)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto d
ag:
	cp = Fn20049(m, b, p, l3, d, l5, l6)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto ah
h:
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(cQ)+33)))
	if cR&64 == 0 {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if be == 0 {
		goto au
	}
	bf = be
	ai = ah + 1
	bg = 0
av:
	bh = (bg + bf&223) * -1640531535
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if bi != 0 {
		bf = bi
		ai = ai + 1
		bg = bh
		goto av
	}
	aj = bh
aw:
	bj = *(*int32)(unsafe.Add(a, uint32(I)+68))
	if bj != 0 {
		goto ax
	}
	bl = I + 60
	bm = I - -64
ay:
	bn = 25702500
	bo = *(*int32)(unsafe.Add(a, uint32(bl)))
	if bo == 0 {
		an = bn
		goto k
	}
	bp = bm
	bq = bo
az:
	J = *(*int32)(unsafe.Add(a, uint32(bp)))
	cU = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if aj != cU {
		goto w
	}
	cV = *(*int32)(unsafe.Add(a, uint32(J)+12))
	ak = cV
	al = ah
aA:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if am == br {
		goto aB
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[57]))))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(br)+uint32(_consts[57]))))
	if cW != cX {
		goto w
	}
aC:
	bs = 1
	ak = ak + bs
	al = al + bs
	goto aA
M:
	cy = Fn20060(m, b, 132, l3, l7, 0)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto N
b:
	if l9 == 0 {
		goto x
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a9 <= 0 {
		goto x
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cK = 4
	*(*uint16)(unsafe.Add(a, uint32(cJ+a9*20-18))) = uint16(cK)
x:
	if n < 0 {
		goto l
	}
	if l3 == n {
		goto l
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cL = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cL <= ag {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ag + 1
	cO = *(*int32)(unsafe.Add(a, uint32(b)+104))
	H = cO + ag*20
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(H))) = 132
l:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bb <= 0 {
		goto h
	}
	cP = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bc = 2
	if l9 == bc {
		goto aE
	}
	bd = 0
aF:
	*(*uint16)(unsafe.Add(a, uint32(cP+bb*20-18))) = uint16(bd)
	goto h
p:
	cE = *(*int32)(unsafe.Add(a, uint32(b)))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(cE)+87)))
	if cF != 0 {
		goto b
	}
	cG = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cH = *(*int32)(unsafe.Add(a, uint32(b)+108))
	a8 = cG + cH*20
	*(*int32)(unsafe.Add(a, uint32(a8-4))) = l1
	cI = 251
	*(*uint8)(unsafe.Add(a, uint32(a8-19))) = uint8(cI)
	goto b
P:
	if af != 0 {
		goto Q
	}
	goto p
aD:
	ba = 0
	cM = Fn20060(m, b, 132, n, ba, ba)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto l
aE:
	bd = bc
	goto aF
j:
	if l2 != 0 {
		goto aG
	}
aH:
	by = 0
	bz = by - ap
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c6 = *(*int32)(unsafe.Add(a, uint32(K)+64))
	c7 = *(*int32)(unsafe.Add(a, uint32(K)+68))
	if c6+c7 < by {
		goto aI
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(K)+72))
	da = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(c9+bz<<2))) = da
	return
au:
	aj = 0
	goto aw
ax:
	cS = *(*int32)(unsafe.Add(a, uint32(I)+56))
	cT = base.I32_rem_u_s(aj, cS)
	bk = bj + cT<<3
	bl = bk
	bm = bk + 4
	goto ay
k:
	bu = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if bu == 0 {
		goto j
	}
	ao = bu
aJ:
	bv = Fn20772(m, l0, l1, ao, 0)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	if bv != 0 {
		goto aK
	}
aL:
	bw = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	if bw != 0 {
		ao = bw
		goto aJ
	}
	goto j
aM:
	an = bn
	goto k
w:
	bt = bq - 1
	if bt != 0 {
		bp = J
		bq = bt
		goto az
	}
	goto aM
aB:
	if am != 0 {
		goto aC
	}
	an = J
	goto k
aK:
	Fn20770(m, l0, bv, l1, F, 2, 0)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto aL
aG:
	j = l2
aN:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if c0 != 129 {
		goto e
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if c1 != 2 {
		goto e
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+10)))
	if c2 == 0 {
		goto aO
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if c4 != 0 {
		goto e
	}
	Fn20771(m, l0, j, l1, F)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
e:
	bx = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if bx != 0 {
		j = bx
		goto aN
	}
	goto aH
aO:
	Fn20770(m, l0, j, l1, F, l8, d)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto e
aI:
	Fn20617(m, K, b, bz)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	return
}
func Fn21177(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var e, E, aw, bN, bO, k, ax, bP, n, ay, bQ, o, az, bR int64
	var bS, bT, d6, W, bU, bV, aA, aB, bW, X, F, d7, bX, d8, bY, d9 int32
	var bZ, ea, aC, b0, b1, b2, b3, b4, aD, aE, b5, eb, b6, b7, b8, Y int32
	var aF, aG, G, aH, aI, b9, l, ec, ed, aJ, aK, aL, ca, cb, cc, aM int32
	var cd, aN, ce, ee, cf, ef, eg, aO, Z, eh, aP, cg, aQ, ch, v, ei int32
	var w, ci, cj, ck, aR, aS, aa, ej, ab, cl, ek, cm, el, cn, em, aT int32
	var aU, co, cp, aV, aW, cq, en, cr, cs, ct, aX, eo, cu, ep, cv, eq int32
	var er, es, et, eu, ev, ew, ex, ey, ez, cw, cx, aY, aZ, cy, ac, H int32
	var eA, cz, eB, cA, eC, cB, eD, a0, cC, cD, cE, cF, cG, a1, a2, cH int32
	var eE, cI, cJ, cK, ad, eF, cL, cM, eG, eH, cN, cO, a3, c, eI, cP int32
	var eJ, eK, cQ, eL, cR, eM, f, cS, eN, eO, eP, I, J, a4, ae, eQ int32
	var a5, a6, eR, eS, cT, cU, z, a7, af, cV, eT, cW, cX, eU, eV, eW int32
	var cY, ag, cZ, c0, a8, a9, c1, eX, ba, c2, bb, q, eY, eZ, e0, e1 int32
	var e2, e3, e4, e5, c3, bc, e6, ah, c4, c5, c6, c7, c8, c9, e7, e8 int32
	var da, K, e9, fa, bd, db, fb, b, be, bf, L, x, fc, fd, dc, dd int32
	var fe, ff, fg, N, r, de, bg, df, fh, fi, dg, fj, dh, fk, fl, di int32
	var O, dj, fm, g, dk, fn, fo, fp, P, Q, bh, ai, fq, bi, bj, fr int32
	var fs, dl, dm, A, bk, aj, dn, ft, do, dp, fu, fv, fw, dq, ak, dr int32
	var ds, bl, bm, dt, fx, bn, du, bo, s, fy, fz, fA, fB, fC, fD, fE int32
	var fF, dv, bp, fG, al, dw, dx, dy, dz, dA, dB, dC, dD, bq, dE, br int32
	var R, h, am, an, d, p, ao, dF, fH, fI, bs, fJ, i, fK, fL, fM int32
	var S, T, bt, ap, fN, bu, bv, fO, fP, dG, dH, B, bw, aq, dI, fQ int32
	var dJ, dK, fR, fS, fT, dL, ar, dM, dN, bx, by, dO, fU, bz, dP, bA int32
	var t, fV, fW, fX, fY, fZ, f0, f1, f2, dQ, bB, f3, dR, bC, f4, bD int32
	var dS, j, f5, C, f6, f7, f8, U, V, bE, as, f9, bF, bG, ga, gb int32
	var dT, dU, D, bH, at, dV, gc, dW, dX, gd, ge, gf, dY, au, dZ, d0 int32
	var bI, bJ, d1, gg, bK, d2, bL, u, gh, gi, gj, gk, gl, gm, gn, gp int32
	var d3, bM, gq, d4, av, d5, gr, y int32
	_, _, _ = eu, ew, fi
	e = l1
	bS = l4
	bT = 0
	d6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l6 <= bT {
		goto p
	}
	bU = l6 & 3
	bV = 13
	if 4 <= uint32(l6) {
		goto q
	}
	b3 = bV
	b4 = l6
r:
	aD = b3
	aE = l5 + b4 - 1
	b5 = bU
s:
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	b6 = eb ^ aD<<3 ^ aD
	b7 = 1
	b8 = b5 - b7
	if b8 != 0 {
		aD = b6
		aE = aE - b7
		b5 = b8
		goto s
	}
	Y = b6
f:
	aF = base.B2i32(d6 != 0)
	aG = l6 + 1
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aH = bS & 255
	aI = base.I32_rem_u_s(aH^Y<<3^Y, W)
	b9 = *(*int32)(unsafe.Add(a, uint32(G+aI<<2)))
	if b9 != 0 {
		goto t
	}
u:
	ee = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if W <= ee<<1 {
		goto v
	}
	cL = aI
w:
	cM = 7
	eG = Fn19861(m)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	if eG != 0 {
		y = cM
		goto b
	}
	cN = 128
	cO = l6 + 106
	if uint32(cO) <= uint32(cN) {
		goto x
	}
	a3 = cO
y:
	c = Fn19863(m, base.I64_extend_i32_u(a3))
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	if c == 0 {
		y = cM
		goto b
	}
	cP = l6 + 41
	E = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = E
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(c))) = E
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(bS)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a3
	if l6 != 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aG
	eJ = 0
	*(*uint8)(unsafe.Add(a, uint32(c+40+aG))) = uint8(eJ)
	eK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cQ = eK + cL<<2
	eL = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(c))) = eL
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cP
	cR = 1
	eM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = eM + cR
	*(*int32)(unsafe.Add(a, uint32(cQ))) = c
	f = cP + c
	if uint64(e) <= 127 {
		goto B
	}
	if uint64(e) <= 16383 {
		goto C
	}
	if uint64(e) <= 72057594037927935 {
		goto D
	}
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(e)
	bb = base.I32_wrap_i64(e)
	q = 128
	eY = int32(uint32(bb)>>8) | q
	*(*uint8)(unsafe.Add(a, uint32(f)+7)) = uint8(eY)
	eZ = int32(uint32(bb)>>15) | q
	*(*uint8)(unsafe.Add(a, uint32(f)+6)) = uint8(eZ)
	e0 = int32(uint32(bb)>>22) | q
	*(*uint8)(unsafe.Add(a, uint32(f)+5)) = uint8(e0)
	e1 = base.I32_wrap_i64(int64(uint64(e)>>29)) | q
	*(*uint8)(unsafe.Add(a, uint32(f)+4)) = uint8(e1)
	e2 = base.I32_wrap_i64(int64(uint64(e)>>36)) | q
	*(*uint8)(unsafe.Add(a, uint32(f)+3)) = uint8(e2)
	e3 = base.I32_wrap_i64(int64(uint64(e)>>43)) | q
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(e3)
	e4 = base.I32_wrap_i64(int64(uint64(e)>>50)) | q
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(e4)
	e5 = base.I32_wrap_i64(int64(uint64(e)>>57)) | q
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(e5)
	c3 = 9
E:
	bc = c3
g:
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ah = e6 + bc
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ah
	c4 = 0
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c5 == 1 {
		R = l0
		h = l2
		am = l3
		an = c4
		d = c
		p = ah
		ao = aF
		goto d
	}
	if c5 != 0 {
		goto F
	}
	c6 = 0
G:
	*(*uint16)(unsafe.Add(a, uint32(c)+26)) = uint16(c6)
	dA = l0
	dB = l2
	dC = l3
	dD = c4
	bq = c
	dE = aF
	br = ah + 1
H:
	*(*int32)(unsafe.Add(a, uint32(bq)+16)) = br
	R = dA
	h = dB
	am = dC
	an = dD
	d = bq
	p = br
	ao = dE
d:
	if 0 <= h {
		goto I
	}
	f4 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(f4)
	av = p
e:
	d5 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = gr + (an + av)
	y = 0
b:
	return y
p:
	Y = 13
	goto f
q:
	aA = bV
	aB = l6
	bW = l6 & 2147483644
J:
	X = aB + (l5 - 4)
	F = 3
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(X+F))))
	bX = d7 ^ aA<<(uint(F)%32) ^ aA
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(X+2))))
	bY = bX<<(uint(F)%32) ^ d8 ^ bX
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(X+1))))
	bZ = bY<<(uint(F)%32) ^ d9 ^ bY
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	aC = bZ<<(uint(F)%32) ^ ea ^ bZ
	b0 = 4
	b1 = aB - b0
	b2 = bW - b0
	if b2 != 0 {
		aA = aC
		aB = b1
		bW = b2
		goto J
	}
	if bU == 0 {
		Y = aC
		goto f
	}
	b3 = aC
	b4 = b1
	goto r
K:
	c7 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if 21 < c7-c8 {
		goto L
	}
	c9 = 7
	e7 = Fn19861(m)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	if e7 != 0 {
		y = c9
		goto b
	}
	da = c7 << 1
	K = Fn19865(m, l, base.I64_extend_i32_s(da))
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	if K == 0 {
		y = c9
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = da
	fa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bd = fa + aI<<2
M:
	db = *(*int32)(unsafe.Add(a, uint32(bd)))
	if db != l {
		bd = db
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = K
	fb = *(*int32)(unsafe.Add(a, uint32(K)+16))
	b = K
	be = fb
N:
	bf = 0 - be
	bO = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if e == bO {
		R = l0
		h = l2
		am = l3
		an = bf
		d = b
		p = be
		ao = aF
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if L == 0 {
		goto O
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fc = *(*int32)(unsafe.Add(a, uint32(l0)))
	if fc == 1 {
		goto P
	}
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	N = x + (L ^ -1)
	r = fg + N<<1
	if r <= 127 {
		goto Q
	}
	if 16384 <= uint32(r) {
		goto R
	}
	if N != 0 {
		goto S
	}
T:
	fj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dh = b + fj
	fk = r & 127
	*(*uint8)(unsafe.Add(a, uint32(dh)+1)) = uint8(fk)
	fl = int32(uint32(r)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(dh))) = uint8(fl)
	di = 2
U:
	O = x + di - 1
c:
	dj = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(dj)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dj
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O
O:
	fm = *(*int32)(unsafe.Add(a, uint32(b)+16))
	g = b + fm
	k = e - bO
	if uint64(k) <= 127 {
		goto V
	}
	if uint64(k) <= 16383 {
		goto W
	}
	if uint64(k) <= 72057594037927935 {
		goto X
	}
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(k)
	bo = base.I32_wrap_i64(k)
	s = 128
	fy = int32(uint32(bo)>>8) | s
	*(*uint8)(unsafe.Add(a, uint32(g)+7)) = uint8(fy)
	fz = int32(uint32(bo)>>15) | s
	*(*uint8)(unsafe.Add(a, uint32(g)+6)) = uint8(fz)
	fA = int32(uint32(bo)>>22) | s
	*(*uint8)(unsafe.Add(a, uint32(g)+5)) = uint8(fA)
	fB = base.I32_wrap_i64(int64(uint64(k)>>29)) | s
	*(*uint8)(unsafe.Add(a, uint32(g)+4)) = uint8(fB)
	fC = base.I32_wrap_i64(int64(uint64(k)>>36)) | s
	*(*uint8)(unsafe.Add(a, uint32(g)+3)) = uint8(fC)
	fD = base.I32_wrap_i64(int64(uint64(k)>>43)) | s
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(fD)
	fE = base.I32_wrap_i64(int64(uint64(k)>>50)) | s
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(fE)
	fF = base.I32_wrap_i64(int64(uint64(k)>>57)) | s
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(fF)
	dv = 9
Y:
	bp = dv
h:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	fG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	al = fG + bp
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al
	dw = 0
	dx = *(*int32)(unsafe.Add(a, uint32(l0)))
	if dx == 1 {
		R = l0
		h = l2
		am = l3
		an = bf
		d = b
		p = al
		ao = dw
		goto d
	}
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dy
	if dx != 0 {
		goto Z
	}
	dz = dy
aa:
	*(*uint16)(unsafe.Add(a, uint32(b)+26)) = uint16(dz)
	dA = l0
	dB = l2
	dC = l3
	dD = bf
	bq = b
	dE = dw
	br = al + 1
	goto H
t:
	l = b9
ab:
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(l)+40)))
	if ec != aH {
		goto i
	}
	ed = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if ed != aG {
		goto i
	}
	aJ = 0
	if l6 == aJ {
		aN = aJ
		goto j
	}
	aK = l + 41
	aL = l5
	ca = l6
ac:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if cb == cc {
		goto ad
	}
	aN = cb - cc
j:
	if aN == 0 {
		goto K
	}
i:
	ce = *(*int32)(unsafe.Add(a, uint32(l)))
	if ce != 0 {
		l = ce
		goto ab
	}
	goto u
ad:
	aM = 1
	cd = ca - aM
	if cd != 0 {
		aK = aK + aM
		aL = aL + aM
		ca = cd
		goto ac
	}
	aN = aJ
	goto j
v:
	cf = 7
	ef = Fn19861(m)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	if ef != 0 {
		y = cf
		goto b
	}
	aO = W << 3
	Z = Fn19863(m, base.I64_extend_i32_u(aO))
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	if Z == 0 {
		y = cf
		goto b
	}
	if aO != 0 {
		goto ae
	}
af:
	aP = W << 1
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 0 < cg {
		goto ag
	}
	if G == 0 {
		goto ah
	}
ai:
	eq = *(*int32)(unsafe.Add(a, _consts[52]))
	if eq != 0 {
		goto aj
	}
ak:
	ey = *(*int32)(unsafe.Add(a, _consts[53]))
	m.T0[ey].(func(*base.Module, int32))(m, G)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Z
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aP
	if l6 <= 0 {
		goto al
	}
	cw = l6 & 3
	cx = 13
	if 4 <= uint32(l6) {
		goto am
	}
	cF = cx
	cG = l6
an:
	a1 = cF
	a2 = l5 + cG - 1
	cH = cw
ao:
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	cI = eE ^ a1<<3 ^ a1
	cJ = 1
	cK = cH - cJ
	if cK != 0 {
		a1 = cI
		a2 = a2 - cJ
		cH = cK
		goto ao
	}
	ad = cI
k:
	eF = base.I32_rem_u_s(ad<<3^aH^ad, aP)
	cL = eF
	goto w
a:
	return 0
ae:
	base.MemoryFill(m, Z, int32(0), aO)
	goto af
ag:
	aQ = bT
ap:
	ch = G + aQ<<2
aq:
	v = *(*int32)(unsafe.Add(a, uint32(ch)))
	if v != 0 {
		goto ar
	}
	cv = aQ + 1
	if cv != cg {
		aQ = cv
		goto ap
	}
	goto ai
ar:
	ei = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = ei
	w = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if w <= 0 {
		goto as
	}
	ci = w & 3
	cj = 13
	if 4 <= uint32(w) {
		goto at
	}
	co = cj
	cp = w
au:
	aV = co
	aW = cp + v + 39
	cq = ci
av:
	en = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	cr = en ^ aV<<3 ^ aV
	cs = 1
	ct = cq - cs
	if ct != 0 {
		aV = cr
		aW = aW - cs
		cq = ct
		goto av
	}
	aX = cr
l:
	eo = base.I32_rem_u_s(aX, aP)
	cu = Z + eo<<2
	ep = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(v))) = ep
	*(*int32)(unsafe.Add(a, uint32(cu))) = v
	goto aq
as:
	aX = 13
	goto l
at:
	ck = 0
	aR = cj
	aS = ck
aw:
	aa = aS + (v + w)
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(aa+39))))
	ab = 3
	cl = ej ^ aR<<(uint(ab)%32) ^ aR
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(aa+38))))
	cm = cl<<(uint(ab)%32) ^ ek ^ cl
	el = int32(*(*uint8)(unsafe.Add(a, uint32(aa+37))))
	cn = cm<<(uint(ab)%32) ^ el ^ cm
	em = int32(*(*uint8)(unsafe.Add(a, uint32(aa+36))))
	aT = cn<<(uint(ab)%32) ^ em ^ cn
	aU = aS - 4
	if ck-w&2147483644 != aU {
		aR = aT
		aS = aU
		goto aw
	}
	if ci == 0 {
		aX = aT
		goto l
	}
	co = aT
	cp = aU + w
	goto au
aj:
	er = *(*int32)(unsafe.Add(a, _consts[54]))
	es = m.T0[er].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	eu = 25702016
	ev = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = ev - es
	ew = 25702052
	ex = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, _consts[56])) = ex - 1
	goto ak
al:
	ad = 13
	goto k
am:
	aY = cx
	aZ = l6
	cy = l6 & 2147483644
ax:
	ac = aZ + (l5 - 4)
	H = 3
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(ac+H))))
	cz = eA ^ aY<<(uint(H)%32) ^ aY
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(ac+2))))
	cA = cz<<(uint(H)%32) ^ eB ^ cz
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(ac+1))))
	cB = cA<<(uint(H)%32) ^ eC ^ cA
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	a0 = cB<<(uint(H)%32) ^ eD ^ cB
	cC = 4
	cD = aZ - cC
	cE = cy - cC
	if cE != 0 {
		aY = a0
		aZ = cD
		cy = cE
		goto ax
	}
	if cw == 0 {
		ad = a0
		goto k
	}
	cF = a0
	cG = cD
	goto an
x:
	a3 = cN
	goto y
z:
	base.MemoryCopy(m, c+41, l5, l6)
	goto A
B:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(e)
	bc = cR
	goto g
C:
	cS = base.I32_wrap_i64(e)
	eN = cS & 127
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(eN)
	eO = int32(uint32(cS)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(eO)
	bc = 2
	goto g
D:
	eP = m.G0
	I = eP - 16
	aw = e
	J = 1
	a4 = I + 3
	ae = 0
ay:
	eQ = base.I32_wrap_i64(aw) | 128
	*(*uint8)(unsafe.Add(a, uint32(ae+(I+6)))) = uint8(eQ)
	a5 = 1
	a6 = ae + a5
	bN = int64(uint64(aw) >> 7)
	if bN != 0 {
		aw = bN
		J = J + a5
		a4 = a4 + a5
		ae = a6
		goto ay
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(I)+6)))
	eS = eR & 127
	*(*uint8)(unsafe.Add(a, uint32(I)+6)) = uint8(eS)
	cT = J & 3
	cU = 0
	if 4 <= uint32(J) {
		goto az
	}
	cZ = ae
	c0 = cU
aA:
	a8 = f + c0
	a9 = I + 6 + cZ
	c1 = cT
aB:
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	*(*uint8)(unsafe.Add(a, uint32(a8))) = uint8(eX)
	ba = 1
	c2 = c1 - ba
	if c2 != 0 {
		a8 = a8 + ba
		a9 = a9 - ba
		c1 = c2
		goto aB
	}
aC:
	c3 = a6
	goto E
az:
	z = a4
	a7 = cU
aD:
	af = f + a7
	cV = 3
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(z+cV))))
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(eT)
	cW = 1
	cX = 2
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(z+cX))))
	*(*uint8)(unsafe.Add(a, uint32(af+cW))) = uint8(eU)
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(z+cW))))
	*(*uint8)(unsafe.Add(a, uint32(af+cX))) = uint8(eV)
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	*(*uint8)(unsafe.Add(a, uint32(af+cV))) = uint8(eW)
	cY = 4
	ag = a7 + cY
	if J&-4 != ag {
		z = z - cY
		a7 = ag
		goto aD
	}
	if cT == 0 {
		goto aC
	}
	cZ = ag ^ -1 + a6
	c0 = ag
	goto aA
F:
	c6 = -1
	goto G
L:
	b = l
	be = c8
	goto N
P:
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if fd == 0 {
		O = x
		goto c
	}
	dc = 0
	*(*uint8)(unsafe.Add(a, uint32(x+b))) = uint8(dc)
	dd = x + 1
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if fe != dc {
		ff = 0
		*(*uint8)(unsafe.Add(a, uint32(dd+b))) = uint8(ff)
		O = x + 2
		goto c
	}
	O = dd
	goto c
Q:
	*(*uint8)(unsafe.Add(a, uint32(L+b))) = uint8(r)
	O = x
	goto c
R:
	if uint32(r) < 268435456 {
		goto aE
	}
	de = 5
aF:
	if uint32(r) < 2097152 {
		goto aG
	}
	bg = de
aH:
	if N != 0 {
		goto aI
	}
aJ:
	fh = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fi = Fn20280(m, b+fh, base.I64_extend_i32_u(r))
	a = m.M
	di = bg
	goto U
aE:
	de = 4
	goto aF
aG:
	bg = 3
	goto aH
aI:
	df = L + b
	base.MemoryCopy(m, df+bg, df+1, N)
	goto aJ
S:
	dg = L + b
	base.MemoryCopy(m, dg+2, dg+1, N)
	goto T
V:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(k)
	bp = 1
	goto h
W:
	dk = base.I32_wrap_i64(k)
	fn = dk & 127
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(fn)
	fo = int32(uint32(dk)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(fo)
	bp = 2
	goto h
X:
	fp = m.G0
	P = fp - 16
	ax = k
	Q = 1
	bh = P + 3
	ai = 0
aK:
	fq = base.I32_wrap_i64(ax) | 128
	*(*uint8)(unsafe.Add(a, uint32(ai+(P+6)))) = uint8(fq)
	bi = 1
	bj = ai + bi
	bP = int64(uint64(ax) >> 7)
	if bP != 0 {
		ax = bP
		Q = Q + bi
		bh = bh + bi
		ai = bj
		goto aK
	}
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(P)+6)))
	fs = fr & 127
	*(*uint8)(unsafe.Add(a, uint32(P)+6)) = uint8(fs)
	dl = Q & 3
	dm = 0
	if 4 <= uint32(Q) {
		goto aL
	}
	dr = ai
	ds = dm
aM:
	bl = g + ds
	bm = P + 6 + dr
	dt = dl
aN:
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	*(*uint8)(unsafe.Add(a, uint32(bl))) = uint8(fx)
	bn = 1
	du = dt - bn
	if du != 0 {
		bl = bl + bn
		bm = bm - bn
		dt = du
		goto aN
	}
aO:
	dv = bj
	goto Y
aL:
	A = bh
	bk = dm
aP:
	aj = g + bk
	dn = 3
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(A+dn))))
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(ft)
	do = 1
	dp = 2
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(A+dp))))
	*(*uint8)(unsafe.Add(a, uint32(aj+do))) = uint8(fu)
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(A+do))))
	*(*uint8)(unsafe.Add(a, uint32(aj+dp))) = uint8(fv)
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	*(*uint8)(unsafe.Add(a, uint32(aj+dn))) = uint8(fw)
	dq = 4
	ak = bk + dq
	if Q&-4 != ak {
		A = A - dq
		bk = ak
		goto aP
	}
	if dl == 0 {
		goto aO
	}
	dr = ak ^ -1 + bj
	ds = ak
	goto aM
Z:
	dz = -1
	goto aa
m:
	j = d + dS
	f5 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	C = bD - f5 + 2
	if uint32(C) <= 127 {
		goto aQ
	}
	if uint32(C) <= 16383 {
		goto aR
	}
	o = base.I64_extend_i32_s(C)
	if uint64(o) <= 72057594037927935 {
		goto aS
	}
	*(*uint8)(unsafe.Add(a, uint32(j)+8)) = uint8(o)
	bL = base.I32_wrap_i64(o)
	u = 128
	gh = int32(uint32(bL)>>8) | u
	*(*uint8)(unsafe.Add(a, uint32(j)+7)) = uint8(gh)
	gi = int32(uint32(bL)>>15) | u
	*(*uint8)(unsafe.Add(a, uint32(j)+6)) = uint8(gi)
	gj = int32(uint32(bL)>>22) | u
	*(*uint8)(unsafe.Add(a, uint32(j)+5)) = uint8(gj)
	gk = base.I32_wrap_i64(int64(uint64(o)>>29)) | u
	*(*uint8)(unsafe.Add(a, uint32(j)+4)) = uint8(gk)
	gl = base.I32_wrap_i64(int64(uint64(o)>>36)) | u
	*(*uint8)(unsafe.Add(a, uint32(j)+3)) = uint8(gl)
	gm = base.I32_wrap_i64(int64(uint64(o)>>43)) | u
	*(*uint8)(unsafe.Add(a, uint32(j)+2)) = uint8(gm)
	gn = base.I32_wrap_i64(int64(uint64(o)>>50)) | u
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(gn)
	gp = base.I32_wrap_i64(int64(uint64(o)>>57)) | u
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(gp)
	d3 = 9
aT:
	bM = d3
n:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bD
	gq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	d4 = gq + bM
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = d4
	av = d4
	goto e
aU:
	*(*uint16)(unsafe.Add(a, uint32(d)+26)) = uint16(h)
	bD = h
	dS = p
	goto m
I:
	dF = *(*int32)(unsafe.Add(a, uint32(R)))
	if dF == 1 {
		goto aV
	}
	fI = int32(*(*int16)(unsafe.Add(a, uint32(d)+26)))
	if fI != h {
		goto aW
	}
	bC = p
aX:
	if ao != 0 {
		av = bC
		goto e
	}
	bD = am
	dS = bC
	goto m
aV:
	fH = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+25)) = uint8(fH)
	av = p
	goto e
aW:
	if dF != 0 {
		goto aU
	}
	bs = 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = p + bs
	*(*uint8)(unsafe.Add(a, uint32(d+p))) = uint8(bs)
	fJ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	i = d + fJ
	if uint32(h) <= 127 {
		goto aY
	}
	if uint32(h) <= 16383 {
		goto aZ
	}
	n = base.I64_extend_i32_u(h)
	if uint64(n) <= 72057594037927935 {
		goto a0
	}
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(n)
	bA = base.I32_wrap_i64(n)
	t = 128
	fV = int32(uint32(bA)>>8) | t
	*(*uint8)(unsafe.Add(a, uint32(i)+7)) = uint8(fV)
	fW = int32(uint32(bA)>>15) | t
	*(*uint8)(unsafe.Add(a, uint32(i)+6)) = uint8(fW)
	fX = int32(uint32(bA)>>22) | t
	*(*uint8)(unsafe.Add(a, uint32(i)+5)) = uint8(fX)
	fY = base.I32_wrap_i64(int64(uint64(n)>>29)) | t
	*(*uint8)(unsafe.Add(a, uint32(i)+4)) = uint8(fY)
	fZ = base.I32_wrap_i64(int64(uint64(n)>>36)) | t
	*(*uint8)(unsafe.Add(a, uint32(i)+3)) = uint8(fZ)
	f0 = base.I32_wrap_i64(int64(uint64(n)>>43)) | t
	*(*uint8)(unsafe.Add(a, uint32(i)+2)) = uint8(f0)
	f1 = base.I32_wrap_i64(int64(uint64(n)>>50)) | t
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(f1)
	f2 = base.I32_wrap_i64(int64(uint64(n)>>57)) | t
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(f2)
	dQ = 9
a1:
	bB = dQ
o:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+26)) = uint16(h)
	f3 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dR = f3 + bB
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = dR
	bC = dR
	goto aX
aY:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(h)
	bB = bs
	goto o
aZ:
	fK = h & 127
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(fK)
	fL = int32(uint32(h)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(fL)
	bB = 2
	goto o
a0:
	fM = m.G0
	S = fM - 16
	ay = n
	T = 1
	bt = S + 3
	ap = 0
a2:
	fN = base.I32_wrap_i64(ay) | 128
	*(*uint8)(unsafe.Add(a, uint32(ap+(S+6)))) = uint8(fN)
	bu = 1
	bv = ap + bu
	bQ = int64(uint64(ay) >> 7)
	if bQ != 0 {
		ay = bQ
		T = T + bu
		bt = bt + bu
		ap = bv
		goto a2
	}
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(S)+6)))
	fP = fO & 127
	*(*uint8)(unsafe.Add(a, uint32(S)+6)) = uint8(fP)
	dG = T & 3
	dH = 0
	if 4 <= uint32(T) {
		goto a3
	}
	dM = ap
	dN = dH
a4:
	bx = i + dN
	by = S + 6 + dM
	dO = dG
a5:
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	*(*uint8)(unsafe.Add(a, uint32(bx))) = uint8(fU)
	bz = 1
	dP = dO - bz
	if dP != 0 {
		bx = bx + bz
		by = by - bz
		dO = dP
		goto a5
	}
a6:
	dQ = bv
	goto a1
a3:
	B = bt
	bw = dH
a7:
	aq = i + bw
	dI = 3
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(B+dI))))
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(fQ)
	dJ = 1
	dK = 2
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(B+dK))))
	*(*uint8)(unsafe.Add(a, uint32(aq+dJ))) = uint8(fR)
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(B+dJ))))
	*(*uint8)(unsafe.Add(a, uint32(aq+dK))) = uint8(fS)
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	*(*uint8)(unsafe.Add(a, uint32(aq+dI))) = uint8(fT)
	dL = 4
	ar = bw + dL
	if T&-4 != ar {
		B = B - dL
		bw = ar
		goto a7
	}
	if dG == 0 {
		goto a6
	}
	dM = ar ^ -1 + bv
	dN = ar
	goto a4
aQ:
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(C)
	bM = 1
	goto n
aR:
	f6 = C & 127
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(f6)
	f7 = int32(uint32(C)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(f7)
	bM = 2
	goto n
aS:
	f8 = m.G0
	U = f8 - 16
	az = o
	V = 1
	bE = U + 3
	as = 0
a8:
	f9 = base.I32_wrap_i64(az) | 128
	*(*uint8)(unsafe.Add(a, uint32(as+(U+6)))) = uint8(f9)
	bF = 1
	bG = as + bF
	bR = int64(uint64(az) >> 7)
	if bR != 0 {
		az = bR
		V = V + bF
		bE = bE + bF
		as = bG
		goto a8
	}
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(U)+6)))
	gb = ga & 127
	*(*uint8)(unsafe.Add(a, uint32(U)+6)) = uint8(gb)
	dT = V & 3
	dU = 0
	if 4 <= uint32(V) {
		goto a9
	}
	dZ = as
	d0 = dU
ba:
	bI = j + d0
	bJ = U + 6 + dZ
	d1 = dT
bb:
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	*(*uint8)(unsafe.Add(a, uint32(bI))) = uint8(gg)
	bK = 1
	d2 = d1 - bK
	if d2 != 0 {
		bI = bI + bK
		bJ = bJ - bK
		d1 = d2
		goto bb
	}
bc:
	d3 = bG
	goto aT
a9:
	D = bE
	bH = dU
bd:
	at = j + bH
	dV = 3
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(D+dV))))
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(gc)
	dW = 1
	dX = 2
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(D+dX))))
	*(*uint8)(unsafe.Add(a, uint32(at+dW))) = uint8(gd)
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(D+dW))))
	*(*uint8)(unsafe.Add(a, uint32(at+dX))) = uint8(ge)
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	*(*uint8)(unsafe.Add(a, uint32(at+dV))) = uint8(gf)
	dY = 4
	au = bH + dY
	if V&-4 != au {
		D = D - dY
		bH = au
		goto bd
	}
	if dT == 0 {
		goto bc
	}
	dZ = au ^ -1 + bG
	d0 = au
	goto ba
}
func Fn21240(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, S, b, aj, bE, ak, t, g, o, T, bF, u, bG, bH, al, U int32
	var p, bI, am, an, V, h, c, v, w, ao, ap, W, aq, ar, i, X int32
	var as, at, x, y, au, av, bJ, bK, bL, bM, aw, ax, z, A, ay, az int32
	var aA, aB, aC, bN, aD, aE, j, aF, Y, bO, bP, bQ, B, C, d, D int32
	var E, aG, aH, Z, aI, aJ, k, aa, aK, aL, F, q, aM, aN, aO, aP int32
	var aQ, aR, G, r, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int32
	var a4, bR, bS, bT, a5, ab, ac int32
	var l, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8 int64
	var b9, ca, cb, a6, e, ad, cc, cd, ce, cf, cg, ch, ci, cj, a7, ck int64
	var cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA int64
	var cB, cC, cD, H, ae int64
	var f, I, a8, a9, ba, bb, J, bc, bd, be, bf, af, bg, n, K, s float64
	var L, bh, bi, bj, bk, N, O, bl, bm, bn, bo, P, bp, bq, br, bs float64
	var bt, bu, bv, bw, Q, bx, ag, ah, ai float64
	var cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT float32
	var cU, cV, cW, cX, cY, cZ, c0, c1, by, bz, bA, bB, bC, bD, c2, c3 float32
	var c4, c5, c6, c7, c8, c9, da, db float32
	_ = bS
	R = 0
	S = m.G0
	b = S + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	aj = Fn21229(m, l0, 1, R, S+-4)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aj != 0 {
		ab = aj
		ac = ak
		goto c
	}
	t = l1 + 12
	g = S + -44
	o = ak
	T = R
B:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if bF-l2 <= T {
		goto C
	}
	u = *(*int32)(unsafe.Add(a, uint32(o)+24))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(u)+3)))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = al
	U = bG | bH<<8
	if U == al {
		goto D
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+23)))
	am = 0
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	V = am
	h = am
	l = 0
	f = float64(0)
E:
	c = u + V*bI
	bU = int64(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	bV = int64(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	bW = int64(*(*uint8)(unsafe.Add(a, uint32(c+6))))
	bX = int64(*(*uint8)(unsafe.Add(a, uint32(c+7))))
	bY = int64(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	bZ = int64(*(*uint8)(unsafe.Add(a, uint32(c+9))))
	b0 = int64(*(*uint8)(unsafe.Add(a, uint32(c+10))))
	b1 = int64(*(*uint8)(unsafe.Add(a, uint32(c+11))))
	v = g
	w = c + 12
	ao = 0
F:
	ap = 4
	W = *(*int32)(unsafe.Add(a, uint32(w)))
	aq = 16
	ar = -16711936
	i = 8
	*(*int32)(unsafe.Add(a, uint32(v-ap))) = int32(uint32((W^base.I32_rotr(W, aq))&ar)>>(uint(i)%32)) ^ base.I32_rotr(W, i)
	X = *(*int32)(unsafe.Add(a, uint32(w+ap)))
	*(*int32)(unsafe.Add(a, uint32(v))) = int32(uint32((X^base.I32_rotr(X, aq))&ar)>>(uint(i)%32)) ^ base.I32_rotr(X, i)
	as = ao + 2
	if uint32(as) < uint32(p) {
		v = v + i
		w = w + i
		ao = as
		goto F
	}
	at = 0
	if base.B2i32(an == 1) == at {
		goto G
	}
	if p == 0 {
		goto H
	}
	x = t
	y = g
	au = 0
I:
	av = 4
	bJ = *(*int32)(unsafe.Add(a, uint32(x-av)))
	bK = *(*int32)(unsafe.Add(a, uint32(y-av)))
	if bJ < bK {
		j = h
		e = l
		n = f
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(x)))
	bM = *(*int32)(unsafe.Add(a, uint32(y)))
	if bM < bL {
		j = h
		e = l
		n = f
		goto a
	}
	aw = 8
	ax = au + 2
	if uint32(ax) < uint32(p) {
		x = x + aw
		y = y + aw
		au = ax
		goto I
	}
d:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if an != 0 {
		aD = aC
		goto e
	}
	I = float64(1)
	switch aC - 2 {
	case 0:
		ba = I
		goto f
	case 1:
		a9 = I
		goto g
	case 2:
		a8 = I
		goto h
	case 3:
		goto J
	default:
		bb = I
	}
K:
	cQ = *(*float32)(unsafe.Add(a, uint32(b)+20))
	cR = *(*float32)(unsafe.Add(a, uint32(b)+16))
	af = base.F64_mul(bb, base.F64_promote_f32(base.F32_sub(cQ, cR)))
L:
	aE = base.B2i32(h == at) | base.F64_lt(af, f)
	if aE != 0 {
		goto M
	}
	a6 = l
N:
	if aE != 0 {
		goto O
	}
	bg = f
P:
	j = 1
	e = a6
	n = bg
a:
	aF = V + 1
	if aF != U {
		V = aF
		h = j
		l = e
		f = n
		goto E
	}
	if j != 0 {
		ae = e
		goto i
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+23)))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	B = bQ - 2
	C = 0
	ad = e
	K = n
	s = float64(0)
Q:
	d = u + C*bO
	cc = int64(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	cd = int64(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	ce = int64(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	cf = int64(*(*uint8)(unsafe.Add(a, uint32(d+7))))
	cg = int64(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	ch = int64(*(*uint8)(unsafe.Add(a, uint32(d+9))))
	ci = int64(*(*uint8)(unsafe.Add(a, uint32(d+10))))
	cj = int64(*(*uint8)(unsafe.Add(a, uint32(d+11))))
	a7 = cc<<48 | cd<<56 | ce<<40 | cf<<32 | cg<<24 | ch<<16 | ci<<8 + cj
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a7
	D = g
	E = d + 12
	aG = 0
R:
	aH = 4
	Z = *(*int32)(unsafe.Add(a, uint32(E)))
	aI = 16
	aJ = -16711936
	k = 8
	*(*int32)(unsafe.Add(a, uint32(D-aH))) = int32(uint32((Z^base.I32_rotr(Z, aI))&aJ)>>(uint(k)%32)) ^ base.I32_rotr(Z, k)
	aa = *(*int32)(unsafe.Add(a, uint32(E+aH)))
	*(*int32)(unsafe.Add(a, uint32(D))) = int32(uint32((aa^base.I32_rotr(aa, aI))&aJ)>>(uint(k)%32)) ^ base.I32_rotr(aa, k)
	aK = aG + 2
	if uint32(aK) < uint32(Y) {
		D = D + k
		E = E + k
		aG = aK
		goto R
	}
	if bP == 0 {
		goto S
	}
	O = float64(1)
	switch B {
	case 0:
		bn = O
		goto j
	case 1:
		bm = O
		goto k
	case 2:
		bl = O
		goto l
	case 3:
		goto T
	default:
		bo = O
	}
U:
	aR = b + 20
	cs = int64(*(*int32)(unsafe.Add(a, uint32(aR))))
	ct = int64(*(*int32)(unsafe.Add(a, uint32(b)+16)))
	G = t
	r = g
	aS = 0
V:
	aT = *(*int32)(unsafe.Add(a, uint32(r)))
	aU = *(*int32)(unsafe.Add(a, uint32(G)))
	if aU < aT {
		goto W
	}
	aV = aU
X:
	*(*int32)(unsafe.Add(a, uint32(r))) = aV
	aW = 4
	aX = r - aW
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(G-aW)))
	if aY < aZ {
		goto Y
	}
	a0 = aZ
Z:
	*(*int32)(unsafe.Add(a, uint32(aX))) = a0
	a1 = 8
	a2 = aS + 2
	if uint32(a2) < uint32(Y) {
		G = G + a1
		r = r + a1
		aS = a2
		goto V
	}
	P = float64(1)
	switch B {
	case 0:
		bv = P
		goto m
	case 1:
		bu = P
		goto n
	case 2:
		bt = P
		goto o
	case 3:
		goto aa
	default:
		bw = P
	}
ab:
	cC = int64(*(*int32)(unsafe.Add(a, uint32(aR))))
	cD = int64(*(*int32)(unsafe.Add(a, uint32(b)+16)))
	Q = base.F64_mul(bo, base.F64_convert_i64_s(cs-ct))
	bx = base.F64_mul(bw, base.F64_convert_i64_s(cC-cD))
ac:
	ag = base.F64_sub(bx, Q)
	if C == 0 {
		goto p
	}
	if base.F64_lt(ag, s) != 0 {
		goto p
	}
	if base.F64_ne(ag, s) != 0 {
		H = ad
		ah = K
		ai = s
		goto q
	}
	if base.F64_gt(K, Q) == 0 {
		H = ad
		ah = K
		ai = s
		goto q
	}
p:
	H = a7
	ah = Q
	ai = ag
q:
	a3 = C + 1
	if a3 != U {
		C = a3
		ad = H
		K = ah
		s = ai
		goto Q
	}
	ae = H
i:
	a4 = Fn21229(m, l0, ae, o, b+56)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto b
	}
	bS = Fn21231(m, l0, o)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if a4 == 0 {
		o = a5
		T = T + 1
		goto B
	}
	ab = a4
	ac = a5
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = ac
	m.G0 = b - -64
	return ab
b:
	return 0
C:
	ab = 0
	ac = o
	goto c
D:
	ae = 0
	goto i
e:
	J = float64(1)
	switch aD&255 - 2 {
	case 0:
		be = J
		goto r
	case 1:
		bd = J
		goto s
	case 2:
		bc = J
		goto t
	case 3:
		goto ad
	default:
		bf = J
	}
ae:
	ca = int64(*(*int32)(unsafe.Add(a, uint32(b)+20)))
	cb = int64(*(*int32)(unsafe.Add(a, uint32(b)+16)))
	af = base.F64_mul(bf, base.F64_convert_i64_s(ca-cb))
	goto L
H:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	aD = bN
	goto e
af:
	z = t
	A = g
	ay = 0
ag:
	az = 4
	cE = *(*float32)(unsafe.Add(a, uint32(z-az)))
	cF = *(*float32)(unsafe.Add(a, uint32(A-az)))
	if base.F32_lt(cE, cF) != 0 {
		j = h
		e = l
		n = f
		goto a
	}
	cG = *(*float32)(unsafe.Add(a, uint32(z)))
	cH = *(*float32)(unsafe.Add(a, uint32(A)))
	if base.F32_gt(cG, cH) != 0 {
		j = h
		e = l
		n = f
		goto a
	}
	aA = 8
	aB = ay + 2
	if uint32(aB) < uint32(p) {
		z = z + aA
		A = A + aA
		ay = aB
		goto ag
	}
	goto d
G:
	if p == 0 {
		goto d
	}
	goto af
f:
	cO = *(*float32)(unsafe.Add(a, uint32(b)+28))
	cP = *(*float32)(unsafe.Add(a, uint32(b)+24))
	bb = base.F64_mul(ba, base.F64_promote_f32(base.F32_sub(cO, cP)))
	goto K
g:
	cM = *(*float32)(unsafe.Add(a, uint32(b)+36))
	cN = *(*float32)(unsafe.Add(a, uint32(b)+32))
	ba = base.F64_mul(a9, base.F64_promote_f32(base.F32_sub(cM, cN)))
	goto f
h:
	cK = *(*float32)(unsafe.Add(a, uint32(b)+44))
	cL = *(*float32)(unsafe.Add(a, uint32(b)+40))
	a9 = base.F64_mul(a8, base.F64_promote_f32(base.F32_sub(cK, cL)))
	goto g
J:
	cI = *(*float32)(unsafe.Add(a, uint32(b)+52))
	cJ = *(*float32)(unsafe.Add(a, uint32(b)+48))
	a8 = base.F64_promote_f32(base.F32_sub(cI, cJ))
	goto h
r:
	b8 = int64(*(*int32)(unsafe.Add(a, uint32(b)+28)))
	b9 = int64(*(*int32)(unsafe.Add(a, uint32(b)+24)))
	bf = base.F64_mul(be, base.F64_convert_i64_s(b8-b9))
	goto ae
s:
	b6 = int64(*(*int32)(unsafe.Add(a, uint32(b)+36)))
	b7 = int64(*(*int32)(unsafe.Add(a, uint32(b)+32)))
	be = base.F64_mul(bd, base.F64_convert_i64_s(b6-b7))
	goto r
t:
	b4 = int64(*(*int32)(unsafe.Add(a, uint32(b)+44)))
	b5 = int64(*(*int32)(unsafe.Add(a, uint32(b)+40)))
	bd = base.F64_mul(bc, base.F64_convert_i64_s(b4-b5))
	goto s
ad:
	b2 = int64(*(*int32)(unsafe.Add(a, uint32(b)+52)))
	b3 = int64(*(*int32)(unsafe.Add(a, uint32(b)+48)))
	bc = base.F64_convert_i64_s(b2 - b3)
	goto t
M:
	a6 = bU<<48 | bV<<56 | bW<<40 | bX<<32 | bY<<24 | bZ<<16 | b0<<8 + b1
	goto N
O:
	bg = af
	goto P
m:
	cA = int64(*(*int32)(unsafe.Add(a, uint32(b)+28)))
	cB = int64(*(*int32)(unsafe.Add(a, uint32(b)+24)))
	bw = base.F64_mul(bv, base.F64_convert_i64_s(cA-cB))
	goto ab
n:
	cy = int64(*(*int32)(unsafe.Add(a, uint32(b)+36)))
	cz = int64(*(*int32)(unsafe.Add(a, uint32(b)+32)))
	bv = base.F64_mul(bu, base.F64_convert_i64_s(cy-cz))
	goto m
o:
	cw = int64(*(*int32)(unsafe.Add(a, uint32(b)+44)))
	cx = int64(*(*int32)(unsafe.Add(a, uint32(b)+40)))
	bu = base.F64_mul(bt, base.F64_convert_i64_s(cw-cx))
	goto n
aa:
	cu = int64(*(*int32)(unsafe.Add(a, uint32(b)+52)))
	cv = int64(*(*int32)(unsafe.Add(a, uint32(b)+48)))
	bt = base.F64_convert_i64_s(cu - cv)
	goto o
u:
	da = *(*float32)(unsafe.Add(a, uint32(aL)))
	db = *(*float32)(unsafe.Add(a, uint32(b)+16))
	Q = base.F64_mul(bk, base.F64_promote_f32(base.F32_sub(c0, c1)))
	bx = base.F64_mul(bs, base.F64_promote_f32(base.F32_sub(da, db)))
	goto ac
v:
	c8 = *(*float32)(unsafe.Add(a, uint32(b)+28))
	c9 = *(*float32)(unsafe.Add(a, uint32(b)+24))
	bs = base.F64_mul(br, base.F64_promote_f32(base.F32_sub(c8, c9)))
	goto u
w:
	c6 = *(*float32)(unsafe.Add(a, uint32(b)+36))
	c7 = *(*float32)(unsafe.Add(a, uint32(b)+32))
	br = base.F64_mul(bq, base.F64_promote_f32(base.F32_sub(c6, c7)))
	goto v
x:
	c4 = *(*float32)(unsafe.Add(a, uint32(b)+44))
	c5 = *(*float32)(unsafe.Add(a, uint32(b)+40))
	bq = base.F64_mul(bp, base.F64_promote_f32(base.F32_sub(c4, c5)))
	goto w
ah:
	c2 = *(*float32)(unsafe.Add(a, uint32(b)+52))
	c3 = *(*float32)(unsafe.Add(a, uint32(b)+48))
	bp = base.F64_promote_f32(base.F32_sub(c2, c3))
	goto x
S:
	L = float64(1)
	switch B {
	case 0:
		bj = L
		goto y
	case 1:
		bi = L
		goto z
	case 2:
		bh = L
		goto A
	case 3:
		goto ai
	default:
		bk = L
	}
aj:
	aL = b + 20
	c0 = *(*float32)(unsafe.Add(a, uint32(aL)))
	c1 = *(*float32)(unsafe.Add(a, uint32(b)+16))
	F = t
	q = g
	aM = 0
ak:
	by = *(*float32)(unsafe.Add(a, uint32(q)))
	bz = *(*float32)(unsafe.Add(a, uint32(F)))
	if base.F32_gt(by, bz) != 0 {
		goto al
	}
	bA = bz
am:
	*(*float32)(unsafe.Add(a, uint32(q))) = bA
	aN = 4
	aO = q - aN
	bB = *(*float32)(unsafe.Add(a, uint32(aO)))
	bC = *(*float32)(unsafe.Add(a, uint32(F-aN)))
	if base.F32_lt(bB, bC) != 0 {
		goto an
	}
	bD = bC
ao:
	*(*float32)(unsafe.Add(a, uint32(aO))) = bD
	aP = 8
	aQ = aM + 2
	if uint32(aQ) < uint32(Y) {
		F = F + aP
		q = q + aP
		aM = aQ
		goto ak
	}
	N = float64(1)
	switch B {
	case 0:
		br = N
		goto v
	case 1:
		bq = N
		goto w
	case 2:
		bp = N
		goto x
	case 3:
		goto ah
	default:
		bs = N
		goto u
	}
y:
	cY = *(*float32)(unsafe.Add(a, uint32(b)+28))
	cZ = *(*float32)(unsafe.Add(a, uint32(b)+24))
	bk = base.F64_mul(bj, base.F64_promote_f32(base.F32_sub(cY, cZ)))
	goto aj
z:
	cW = *(*float32)(unsafe.Add(a, uint32(b)+36))
	cX = *(*float32)(unsafe.Add(a, uint32(b)+32))
	bj = base.F64_mul(bi, base.F64_promote_f32(base.F32_sub(cW, cX)))
	goto y
A:
	cU = *(*float32)(unsafe.Add(a, uint32(b)+44))
	cV = *(*float32)(unsafe.Add(a, uint32(b)+40))
	bi = base.F64_mul(bh, base.F64_promote_f32(base.F32_sub(cU, cV)))
	goto z
ai:
	cS = *(*float32)(unsafe.Add(a, uint32(b)+52))
	cT = *(*float32)(unsafe.Add(a, uint32(b)+48))
	bh = base.F64_promote_f32(base.F32_sub(cS, cT))
	goto A
al:
	bA = by
	goto am
an:
	bD = bB
	goto ao
j:
	cq = int64(*(*int32)(unsafe.Add(a, uint32(b)+28)))
	cr = int64(*(*int32)(unsafe.Add(a, uint32(b)+24)))
	bo = base.F64_mul(bn, base.F64_convert_i64_s(cq-cr))
	goto U
k:
	co = int64(*(*int32)(unsafe.Add(a, uint32(b)+36)))
	cp = int64(*(*int32)(unsafe.Add(a, uint32(b)+32)))
	bn = base.F64_mul(bm, base.F64_convert_i64_s(co-cp))
	goto j
l:
	cm = int64(*(*int32)(unsafe.Add(a, uint32(b)+44)))
	cn = int64(*(*int32)(unsafe.Add(a, uint32(b)+40)))
	bm = base.F64_mul(bl, base.F64_convert_i64_s(cm-cn))
	goto k
T:
	ck = int64(*(*int32)(unsafe.Add(a, uint32(b)+52)))
	cl = int64(*(*int32)(unsafe.Add(a, uint32(b)+48)))
	bl = base.F64_convert_i64_s(ck - cl)
	goto l
W:
	aV = aT
	goto X
Y:
	a0 = aY
	goto Z
}
func Fn21645(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, bR, b, bS, bT, B, al, am, an, C, bU, c, ao, bV, bW, s int32
	var D, t, bX, bY, bZ, b0, b1, b2, ap, b3, u, aq, b4, b5, b6, ar int32
	var as, b7, at, au, b8, b9, ca, av, aw, cb, ax, ay, cc, az, cd, ce int32
	var cf, aA, aB, cg, aC, aD, ch, aE, ci, cj, ck, aF, cl, cm, aG, cn int32
	var co, cp, E, aH, cq, aI, cr, cs, ct, aJ, aK, cu, cv, cw, F, cx int32
	var aL, cy, e, cz, h, cA, cB, cC, G, f, cD, i, cE, cF, cG, H int32
	var cH, n, aM, cI, I, J, cJ, aN, cK, cL, aO, aP, aQ, cM, aR, cN int32
	var K, L, cO, cP, cQ, aS, aT, aU, cR, cS, o, aV, cT, N, O, cU int32
	var aW, cV, cW, aX, aY, aZ, cX, a0, cY, P, Q, cZ, c0, c1, a1, a2 int32
	var a3, c2, v, k, c3, c4, a4, c5, R, S, c6, a5, c7, c8, a6, a7 int32
	var c9, da, db, dc, a8, dd, T, U, de, a9, df, dg, ba, bb, dh, di int32
	var dj, bc, dk, dl, dm, dn, bd, V, w, x, do, dp, be, dq, j, W int32
	var dr, ds, d, dt, X, du, g, dv, dw, dx, bf, bg, bh, bi, bj, p int32
	var bk, dy, dz, dA, dB, dC, dD, bl, dE, dF, bm, bn, dG, dH, bo, bp int32
	var bq, dI, dJ, br, bs, bt, bu, bv, dK, dL, dM, dN, bw, dO, dP, dQ int32
	var dR, y, dS, bx, dT, dU, dV, by, dW, bz, bA, bB, Y, dX, bC, dY int32
	var dZ, d0, d1, bD int32
	var d2, d3, d4, bE, d5, Z, aa, d6, d7, ab, bF, bG, d8, ac, bH, ad int64
	var z, ae, bI, bJ, d9, l, ea, eb, ec, bK, ed, af, ag, ee, ef, ah int64
	var bL, bM, eg, ai, bN, aj, A, ak, bO, bP, eh, q, bQ, ei, ej, ek int64
	r = 0
	bR = m.G0
	b = bR - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = r
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if bS != 0 {
		goto z
	}
	C = r
A:
	if C != 0 {
		goto B
	}
C:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	switch ao {
	case 0, 1, 2, 3, 12, 13, 14, 15:
		goto i
	case 4:
		goto D
	case 5, 6:
		goto E
	case 7, 8:
		goto F
	case 9:
		goto G
	case 10, 11:
		goto H
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ao
	Fn21447(m, l0, 8956832, b+80)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
i:
	X = 0
	du = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if du&8 == X {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if g != 0 {
		goto I
	}
	dx = *(*int32)(unsafe.Add(a, _consts[59]))
	if dx <= 0 {
		goto d
	}
J:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1868)))
	if uint32(bf) <= 11 {
		goto K
	}
	p = X
L:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch bk {
	case 0:
		goto M
	case 1:
		goto N
	case 2:
		goto O
	default:
	}
	if g != 0 {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(b))) = bk
	Fn21455(m, l0, 8427223, b)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
f:
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if dN&8 == 0 {
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if bw != 0 {
		goto R
	}
	dQ = *(*int32)(unsafe.Add(a, _consts[60]))
	if dQ <= 0 {
		goto d
	}
S:
	dR = m.G0
	y = dR - 16
	m.G0 = y
	if l0 == 0 {
		goto e
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if dS&8 == 0 {
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if bx != 0 {
		goto T
	}
	dV = *(*int32)(unsafe.Add(a, _consts[60]))
	if dV <= 0 {
		goto e
	}
U:
	by = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if by == 0 {
		goto e
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1868)))
	if 11 < uint32(dW) {
		goto e
	}
	bz = l0 + 1056
	Fn22133(m, bz)
	a = m.M
	ej = Fn22135(m, bz, by+216)
	a = m.M
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1868)))
	if 11 < uint32(bA) {
		goto e
	}
	bB = bA
V:
	Y = bB & 255
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if dX&8 == 0 {
		goto h
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if bC != 0 {
		goto W
	}
	d0 = *(*int32)(unsafe.Add(a, _consts[60]))
	if d0 <= 0 {
		goto h
	}
X:
	ek = *(*int64)(unsafe.Add(a, uint32(l0+1760+Y<<3)))
	*(*int64)(unsafe.Add(a, uint32(y))) = ek - ej
	Fn21453(m, l0, Y, 8498984, y)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
h:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(Y+(l0+1856)))))
	if uint32(bD) < 12 {
		bB = bD
		goto V
	}
e:
	m.G0 = y + 16
d:
	m.G0 = b + 112
	return
z:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = bT
	al = r
Y:
	*(*int32)(unsafe.Add(a, uint32(B))) = -1
	am = al + 1
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(am) < uint32(an) {
		B = B + 4
		al = am
		goto Y
	}
	C = an
	goto A
B:
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	base.MemoryFill(m, bU, int32(0), C)
	goto C
c:
	if d == 0 {
		goto i
	}
	if d == 27 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	Fn21447(m, l0, 8960358, b+96)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto d
o:
	dr = Fn21325(m, l0, c, l1)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	d = dr
	goto c
b:
	aL = 0
	cy = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cy == aL {
		W = aL
		goto Z
	}
	e = l0 + 1216
	cz = m.G0
	h = cz - 16
	m.G0 = h
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+72)))
	if cA&1 != 0 {
		l = 0
		goto p
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	if d2 == 0 {
		l = 9223372036854775807
		goto p
	}
	Fn22133(m, h)
	a = m.M
	d3 = *(*int64)(unsafe.Add(a, uint32(e)+56))
	d4 = *(*int64)(unsafe.Add(a, uint32(h)))
	if d3 == d4 {
		goto aa
	}
ab:
	G = l0 + 1272
	bE = Fn22135(m, h, G)
	a = m.M
	if bE < 0 {
		goto k
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(e)+48))
	Z = d5 + bE
	aa = *(*int64)(unsafe.Add(a, uint32(e)+32))
	if Z < aa {
		goto k
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(G))) = d7
	ab = base.I64_div_s(Z, aa)
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = Z - ab*aa
	bF = 9223372036854775807
	bG = *(*int64)(unsafe.Add(a, uint32(e)+16))
	d8 = base.I64_div_s(bF, ab)
	if d8 < bG {
		goto ac
	}
	ac = bG * ab
ad:
	bH = *(*int64)(unsafe.Add(a, uint32(e)+40))
	ad = ac + bH
	if base.B2i32(bH < 0)^base.B2i32(ad < ac) != 0 {
		goto ae
	}
	z = ad
af:
	ae = *(*int64)(unsafe.Add(a, uint32(e)+24))
	if z < ae {
		goto ag
	}
	bI = ae
ah:
	if ae == 0 {
		goto ai
	}
	bJ = bI
aj:
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = bJ
k:
	d9 = *(*int64)(unsafe.Add(a, uint32(e)+40))
	l = d9
p:
	m.G0 = h + 16
	f = l0 + 1112
	cD = m.G0
	i = cD - 16
	m.G0 = i
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(f)+72)))
	if cE&1 != 0 {
		q = 0
		goto q
	}
	ea = *(*int64)(unsafe.Add(a, uint32(f)+16))
	if ea == 0 {
		q = 9223372036854775807
		goto q
	}
	Fn22133(m, i)
	a = m.M
	eb = *(*int64)(unsafe.Add(a, uint32(f)+56))
	ec = *(*int64)(unsafe.Add(a, uint32(i)))
	if eb == ec {
		goto ak
	}
al:
	H = l0 + 1168
	bK = Fn22135(m, i, H)
	a = m.M
	if bK < 0 {
		goto l
	}
	ed = *(*int64)(unsafe.Add(a, uint32(f)+48))
	af = ed + bK
	ag = *(*int64)(unsafe.Add(a, uint32(f)+32))
	if af < ag {
		goto l
	}
	ee = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(H))) = ef
	ah = base.I64_div_s(af, ag)
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = af - ah*ag
	bL = 9223372036854775807
	bM = *(*int64)(unsafe.Add(a, uint32(f)+16))
	eg = base.I64_div_s(bL, ah)
	if eg < bM {
		goto am
	}
	ai = bM * ah
an:
	bN = *(*int64)(unsafe.Add(a, uint32(f)+40))
	aj = ai + bN
	if base.B2i32(bN < 0)^base.B2i32(aj < ai) != 0 {
		goto ao
	}
	A = aj
ap:
	ak = *(*int64)(unsafe.Add(a, uint32(f)+24))
	if A < ak {
		goto aq
	}
	bO = ak
ar:
	if ak == 0 {
		goto as
	}
	bP = bO
at:
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = bP
l:
	eh = *(*int64)(unsafe.Add(a, uint32(f)+40))
	q = eh
q:
	m.G0 = i + 16
	bQ = 0
	if base.B2i32(bQ < q)&base.B2i32(bQ < l) == 0 {
		goto au
	}
	k = r
av:
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+216))
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a4 != 0 {
		goto aw
	}
ax:
	a7 = 0
ay:
	if a7 != 0 {
		goto az
	}
aA:
	db = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dc = *(*int32)(unsafe.Add(a, uint32(db)+220))
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a8 != 0 {
		goto aB
	}
aC:
	bb = 0
aD:
	if bb == 0 {
		j = k
		goto g
	}
	dh = Fn21322(m, l0, 1)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	if dh == 0 {
		j = k
		goto g
	}
aE:
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if dj&8 == 0 {
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if bc != 0 {
		goto aF
	}
	dm = *(*int32)(unsafe.Add(a, _consts[59]))
	if dm <= 0 {
		goto j
	}
aG:
	Fn21455(m, l0, 8390399, 0)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
j:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if bd == 0 {
		j = k
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if V == -1 {
		j = k
		goto g
	}
	w = bd + 48
	x = int32(uint32(V) >> 6)
	do = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if uint32(do) <= uint32(x) {
		goto r
	}
	dp = *(*int32)(unsafe.Add(a, uint32(w)))
	be = dp + x<<3
	ei = *(*int64)(unsafe.Add(a, uint32(be)))
	*(*int64)(unsafe.Add(a, uint32(be))) = ei | int64(1)<<(uint(base.I64_extend_i32_u(V))%64)
	dq = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(dq) <= uint32(x) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = x
r:
	j = k
g:
	W = j
Z:
	if W != 0 {
		d = W
		goto c
	}
	goto o
H:
	cj = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(ck)+40))
	if aF != 0 {
		goto aH
	}
	aG = 0
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+277)))
	if cn&2 != 0 {
		E = aG
		goto s
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(l0+1216)+72)))
	if co&1 != 0 {
		E = aG
		goto s
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+199)))
	E = cp
s:
	if E&1 == 0 {
		goto t
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+452)))
	if 1 < uint32(aH) {
		goto t
	}
	cq = *(*int32)(unsafe.Add(a, uint32(c+aH<<2)+216))
	aI = Fn21798(m, l0, l1, cq, 1, 0)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if aI != 0 {
		d = aI
		goto c
	}
t:
	cs = Fn21785(m, l0)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if cs == 0 {
		goto b
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+453)))
	if 1 < uint32(aJ) {
		goto b
	}
	aK = 2
	cu = *(*int32)(unsafe.Add(a, uint32(c+aJ<<(uint(aK)%32))+216))
	cv = Fn21798(m, l0, l1, cu, aK, 0)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	F = cv
aI:
	if F == 0 {
		goto b
	}
	d = F
	goto c
G:
	ce = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(cf)+36))
	if aA != 0 {
		goto aJ
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+453)))
	if 1 < uint32(aC) {
		goto b
	}
	aD = 2
	ch = *(*int32)(unsafe.Add(a, uint32(c+aC<<(uint(aD)%32))+216))
	aE = Fn21798(m, l0, l1, ch, aD, 0)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if aE == 0 {
		goto b
	}
	d = aE
	goto c
F:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	av = *(*int32)(unsafe.Add(a, uint32(ca)+32))
	if av != 0 {
		goto aK
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+453)))
	if 1 < uint32(ax) {
		goto b
	}
	ay = 2
	cc = *(*int32)(unsafe.Add(a, uint32(c+ax<<(uint(ay)%32))+216))
	az = Fn21798(m, l0, l1, cc, ay, 0)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if az == 0 {
		goto b
	}
	d = az
	goto c
E:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(b6)+28))
	if ar != 0 {
		goto aL
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+216))
	if at == -1 {
		goto b
	}
	au = Fn21798(m, l0, l1, at, 1, 0)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if au == 0 {
		goto b
	}
	d = au
	goto c
D:
	bV = Fn21772(m, l0+1216)
	a = m.M
	if bV != 0 {
		goto i
	}
	bW = m.G0
	s = bW - 16
	m.G0 = s
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if D == 0 {
		u = -1
		goto u
	}
	t = *(*int32)(unsafe.Add(a, uint32(D)+192))
	if t == 0 {
		goto v
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(t)+17)))
	if bX&1 != 0 {
		goto v
	}
	bY = *(*int32)(unsafe.Add(a, uint32(t)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+52))
	b0 = m.T0[bZ].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, t, l0, 3, 0, s+12)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if b0 != 0 {
		goto aM
	}
	ap = b2
aN:
	u = ap
u:
	m.G0 = s + 16
	if u == -1 {
		goto o
	}
	aq = Fn21798(m, l0, l1, u, 1, 0)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if aq != 0 {
		d = aq
		goto c
	}
	goto b
v:
	b3 = *(*int32)(unsafe.Add(a, uint32(D)+216))
	u = b3
	goto u
a:
	return
aM:
	ap = -1
	goto aN
aL:
	as = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if as == 0 {
		goto b
	}
	d = as
	goto c
aK:
	aw = m.T0[av].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if aw == 0 {
		goto b
	}
	d = aw
	goto c
aJ:
	aB = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if aB == 0 {
		goto b
	}
	d = aB
	goto c
aH:
	cl = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	F = cl
	goto aI
aa:
	cB = *(*int32)(unsafe.Add(a, uint32(e)+64))
	cC = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if cB == cC {
		goto k
	}
	goto ab
ac:
	ac = bF
	goto ad
ae:
	z = ad>>63 ^ int64(-9223372036854775807-1)
	goto af
ag:
	bI = z
	goto ah
ai:
	bJ = z
	goto aj
ak:
	cF = *(*int32)(unsafe.Add(a, uint32(f)+64))
	cG = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if cF == cG {
		goto l
	}
	goto al
am:
	ai = bL
	goto an
ao:
	A = aj>>63 ^ int64(-9223372036854775807-1)
	goto ap
aq:
	bO = A
	goto ar
as:
	bP = A
	goto at
au:
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(a, uint32(cH)+216))
	if n == -1 {
		goto m
	}
	if 0 < l {
		goto w
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aM != 0 {
		goto aO
	}
aP:
	aP = 0
aQ:
	if aP == 0 {
		goto w
	}
	aQ = Fn21798(m, l0, l1, n, 0, 1)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if aQ != 0 {
		j = aQ
		goto g
	}
w:
	if 0 < q {
		goto m
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aR != 0 {
		goto aR
	}
aS:
	aT = 0
aT:
	if aT == 0 {
		goto m
	}
	aU = Fn21798(m, l0, l1, n, 0, 2)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	if aU != 0 {
		v = aU
		goto x
	}
m:
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(cS)+220))
	if o == -1 {
		goto n
	}
	if 0 < l {
		goto y
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aV != 0 {
		goto aU
	}
aV:
	aY = 0
aW:
	if aY == 0 {
		goto y
	}
	aZ = Fn21798(m, l0, l1, o, 0, 1)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	if aZ != 0 {
		j = aZ
		goto g
	}
y:
	if 0 < q {
		goto n
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a0 != 0 {
		goto aX
	}
aY:
	a2 = 0
aZ:
	if a2 == 0 {
		goto n
	}
	a3 = Fn21798(m, l0, l1, o, 0, 2)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	if a3 != 0 {
		v = a3
		goto x
	}
n:
	v = 0
x:
	if l <= 0 {
		j = v
		goto g
	}
	k = v
	goto av
aO:
	cI = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = cI
	J = 0
a0:
	cJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if n == cJ {
		goto a1
	}
a2:
	aO = J + 1
	if aM != aO {
		I = I + 4
		J = aO
		goto a0
	}
	goto aP
a1:
	aN = 1
	cK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(cK+J))))
	if cL&aN != 0 {
		aP = aN
		goto aQ
	}
	goto a2
aR:
	cN = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = cN
	L = 0
a3:
	cO = *(*int32)(unsafe.Add(a, uint32(K)))
	if cO != n {
		goto a4
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(cP+L))))
	if cQ&2 != 0 {
		aT = 1
		goto aT
	}
a4:
	aS = L + 1
	if aR != aS {
		K = K + 4
		L = aS
		goto a3
	}
	goto aS
aU:
	cT = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = cT
	O = 0
a5:
	cU = *(*int32)(unsafe.Add(a, uint32(N)))
	if o == cU {
		goto a6
	}
a7:
	aX = O + 1
	if aV != aX {
		N = N + 4
		O = aX
		goto a5
	}
	goto aV
a6:
	aW = 1
	cV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(cV+O))))
	if cW&aW != 0 {
		aY = aW
		goto aW
	}
	goto a7
aX:
	cY = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = cY
	Q = 0
a8:
	cZ = *(*int32)(unsafe.Add(a, uint32(P)))
	if cZ != o {
		goto a9
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(c0+Q))))
	if c1&2 != 0 {
		a2 = 1
		goto aZ
	}
a9:
	a1 = Q + 1
	if a0 != a1 {
		P = P + 4
		Q = a1
		goto a8
	}
	goto aY
aw:
	c5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = c5
	S = 0
ba:
	c6 = *(*int32)(unsafe.Add(a, uint32(R)))
	if c4 == c6 {
		goto bb
	}
bc:
	a6 = S + 1
	if a4 != a6 {
		R = R + 4
		S = a6
		goto ba
	}
	goto ax
bb:
	a5 = 1
	c7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(c7+S))))
	if c8&a5 != 0 {
		a7 = a5
		goto ay
	}
	goto bc
az:
	c9 = Fn21322(m, l0, 0)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	if c9 != 0 {
		goto aE
	}
	goto aA
aB:
	dd = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = dd
	U = 0
bd:
	de = *(*int32)(unsafe.Add(a, uint32(T)))
	if dc == de {
		goto be
	}
bf:
	ba = U + 1
	if a8 != ba {
		T = T + 4
		U = ba
		goto bd
	}
	goto aC
be:
	a9 = 1
	df = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(df+U))))
	if dg&a9 != 0 {
		bb = a9
		goto aD
	}
	goto bf
aF:
	dk = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	if dk <= 0 {
		goto j
	}
	dl = *(*int32)(unsafe.Add(a, _consts[59]))
	if 0 < dl {
		goto aG
	}
	goto j
I:
	dv = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if dv <= 0 {
		goto d
	}
	dw = *(*int32)(unsafe.Add(a, _consts[59]))
	if 0 < dw {
		goto J
	}
	goto d
K:
	bg = bf
	bh = X
bg:
	bi = bh + 1
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l0+1856+bg&255))))
	if uint32(bj) < 12 {
		bg = bj
		bh = bi
		goto bg
	}
	p = bi
	goto L
O:
	if g != 0 {
		goto bh
	}
bi:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	bq = *(*int32)(unsafe.Add(a, uint32(l1)))
	dI = *(*int32)(unsafe.Add(a, uint32(bq)))
	dJ = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+1)))
	*(*int32)(unsafe.Add(a, uint32(b+72))) = p
	if br&2 != 0 {
		goto bj
	}
	bs = 9355702
bk:
	*(*int32)(unsafe.Add(a, uint32(b+68))) = bs
	if br&1 != 0 {
		goto bl
	}
	bt = 9355702
bm:
	*(*int32)(unsafe.Add(a, uint32(b - -64))) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dJ
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dI
	if bp&2 != 0 {
		goto bn
	}
	bu = 9355702
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bu
	if bp&1 != 0 {
		goto bp
	}
	bv = 9355702
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bv
	Fn21455(m, l0, 8427287, b+48)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	goto f
N:
	if g != 0 {
		goto br
	}
bs:
	dD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(dD))))
	dE = *(*int32)(unsafe.Add(a, uint32(l1)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dF
	if bl&2 != 0 {
		goto bt
	}
	bm = 9355702
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bm
	if bl&1 != 0 {
		goto bv
	}
	bn = 9355702
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bn
	Fn21455(m, l0, 8427253, b+32)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	goto f
M:
	if g != 0 {
		goto bx
	}
by:
	dz = Fn21772(m, l0+1112)
	a = m.M
	dA = Fn21772(m, l0+1216)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dA
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dz
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	Fn21455(m, l0, 9227706, b+16)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	goto f
bx:
	dy = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if dy <= 0 {
		goto f
	}
	goto by
br:
	dC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if dC <= 0 {
		goto f
	}
	goto bs
bt:
	bm = 9018713
	goto bu
bv:
	bn = 9073400
	goto bw
bh:
	dH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if dH <= 0 {
		goto f
	}
	goto bi
bj:
	bs = 9018713
	goto bk
bl:
	bt = 9073400
	goto bm
bn:
	bu = 9018713
	goto bo
bp:
	bv = 9073400
	goto bq
P:
	dL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if dL <= 0 {
		goto f
	}
	goto Q
R:
	dO = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	if dO <= 0 {
		goto d
	}
	dP = *(*int32)(unsafe.Add(a, _consts[60]))
	if 0 < dP {
		goto S
	}
	goto d
T:
	dT = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	if dT <= 0 {
		goto e
	}
	dU = *(*int32)(unsafe.Add(a, _consts[60]))
	if 0 < dU {
		goto U
	}
	goto e
W:
	dY = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	if dY <= 0 {
		goto h
	}
	dZ = *(*int32)(unsafe.Add(a, _consts[60]))
	if 0 < dZ {
		goto X
	}
	goto h
	goto h
}
func Fn21937(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b8, S, b9, ca, aR, cb, af, aS, al, cc, cd, ce, aT, cf, p int32
	var aU, q, r, cg, ch, aV, aW, aX, aY, aZ, a0, ci, cj, a1, ck, cl int32
	var cm, cn, k, am, s, a2, a3, t, co, cp, u, cq, cr, a4, a5, a6 int32
	var a7, a8, a9, cs, ct, ba, cu, cv, cw, cx, l, an, bb, cy, cz, cA int32
	var bc, bd, be, cB, ag, cC, bf, cD, cE, cF, ao, cG, cH, cI, cJ, cK int32
	var cL, cM, cN, cO, ap, bg, bh, aq, cP, ar, as, bi, T, cQ, bj, cR int32
	var cS, cT, cU, d, cV, e, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5 int32
	var c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl int32
	var dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB int32
	var dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR int32
	var dS, dT, dU, bk, dV, ah, dW, dX, dY, z, A, v, dZ, d0, bl, bm int32
	var bn, bo, bp, bq, d1, d2, br, d3, d4, d5, d6, n, at, B, C, U int32
	var d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, D int32
	var bs, au, em, en, E, F, w, eo, ep, bt, bu, bv, bw, bx, by, eq int32
	var er, bz, es, et, eu, ev, o, av, G, H, V, ew, ex, ey, ez, eA int32
	var eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, I, bA, eL, bB, eM, f int32
	var eN, g, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1 int32
	var e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh int32
	var fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx int32
	var fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, bC int32
	var bD, fN, fO, fP, fQ, fR, h, fS, i, fT, fU, fV, fW, fX, fY, fZ int32
	var f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf int32
	var gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw int32
	var gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM int32
	var gN, gO, gP, gQ, gR, gS, bE, bF, aa, aw, J, gT, gU, gV, gW, gX int32
	var gY, bG, gZ, bH, g0, g1, g2, ax, g3, ai, bI, g4, g5, K, bJ, ay int32
	var g6, x, g7, L, N, g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi int32
	var hj, hk, hl, hm, O, bK, hn, ho, hp, P, Q, W, hq, hr, hs, ht int32
	var hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, R, bL, az, hF, hG int32
	var hH, hI, hJ, hK, hL, aA, bM, hM, hN, ab, hO, ac, hP, aB, aC, bN int32
	var aD, aE, bO, bP, bQ, aF, bR, aG, aH, aI, bS, aJ, aK, bT, bU, bV int32
	var aL, bW, aM, hQ, hR, hS, hT, X, ad, hU, hV, Y, bX, hW, hX, hY int32
	var hZ, ae, aj, h0, bY, h1, h2, h3, h4, ak, h5, h6, h7, y, h8, bZ int32
	var h9, ia, ib, ic, b0, id, ie, j, b1, b2, b3, ig, ih, ii, aN, b4 int32
	var ij, ik, b5, il, im, in, aO, Z, io, ip, b6, iq, ir, is, it, b7 int32
	var iu, b int32
	var iv, iw, ix, iy, iz, iA, iB, iC, aP, aQ, iD, iE int64
	c = 0
	b8 = m.G0
	S = b8 - 32
	m.G0 = S
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+440))
	if b9&1048581 != 0 {
		b = c
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(ca)+1026)))
	if aR != 0 {
		goto N
	}
O:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(af)+450)))
	al = *(*int32)(unsafe.Add(a, uint32(af)+436))
	if al|aS&65535 == 0 {
		goto w
	}
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+450)))
	if cc != aS&65535 {
		b = c
		goto a
	}
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+448)))
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(af)+448)))
	if cd != ce {
		b = c
		goto a
	}
	if al == 0 {
		goto w
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	if aT == 0 {
		b = c
		goto a
	}
	cf = Fn27948(m, aT, al)
	a = m.M
	if cf != 0 {
		b = c
		goto a
	}
w:
	p = *(*int32)(unsafe.Add(a, uint32(af)+16))
	aU = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if base.B2i32(p == aU) == base.B2i32(q != aU) {
		b = c
		goto a
	}
	r = 0
	if p == q {
		goto P
	}
	if p == 0 {
		k = r
		goto g
	}
	if q == 0 {
		k = r
		goto g
	}
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(p)+20)))
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(q)+20)))
	if cg != ch {
		k = r
		goto g
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(p)+22)))
	aW = 1
	aX = aV & aW
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(q)+22)))
	if aX != aY&aW {
		k = r
		goto g
	}
	if (aV^aY)&6 != 0 {
		k = r
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if aX == 0 {
		goto Q
	}
	cj = Fn27948(m, a0, aZ)
	a = m.M
	if cj != 0 {
		k = r
		goto g
	}
R:
	a1 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	ck = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if a1 != ck {
		k = r
		goto g
	}
	if a1 != 0 {
		goto S
	}
	cl = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cn = Fn21886(m, cl, cm)
	a = m.M
	k = base.B2i32(cn != 0)
g:
	am = k
x:
	if am == 0 {
		b = c
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(s)))
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	co = *(*int32)(unsafe.Add(a, uint32(t)))
	if a2 != co {
		goto T
	}
U:
	u = 0
	if t == s {
		goto V
	}
	if t == 0 {
		l = u
		goto h
	}
	if s == 0 {
		l = u
		goto h
	}
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(t)+20)))
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(s)+20)))
	if cq != cr {
		l = u
		goto h
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+22)))
	a5 = 1
	a6 = a4 & a5
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+22)))
	if a6 != a7&a5 {
		l = u
		goto h
	}
	if (a4^a7)&6 != 0 {
		l = u
		goto h
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if a6 == 0 {
		goto W
	}
	ct = Fn27948(m, a9, a8)
	a = m.M
	if ct != 0 {
		l = u
		goto h
	}
X:
	ba = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cu = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if ba != cu {
		l = u
		goto h
	}
	if ba != 0 {
		goto Y
	}
	cv = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cx = Fn21886(m, cv, cw)
	a = m.M
	l = base.B2i32(cx != 0)
h:
	an = l
y:
	if an == 0 {
		b = c
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0+0)+192))
	if bb != 0 {
		goto Z
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(cz)+24)))
	bc = int32(uint32(cA&16) >> 4)
aa:
	if bc != 0 {
		goto ab
	}
ac:
	be = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+32)))
	if be&1 == 0 {
		b = c
		goto a
	}
	cB = be | 512
	*(*uint16)(unsafe.Add(a, uint32(l1)+32)) = uint16(cB)
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ag == 0 {
		b = c
		goto a
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+1032)))
	if cC&8 == 0 {
		b = c
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(ag)+2024))
	if bf != 0 {
		goto ad
	}
ae:
	ix = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(S)+16)) = ix
	Fn21450(m, ag, 8796050, S+16)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto e
	}
	b = c
a:
	m.G0 = S + 32
	return b
N:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+455)))
	if aR != cb {
		b = c
		goto a
	}
	goto O
P:
	am = 1
	goto x
Q:
	ci = Fn21886(m, a0, aZ)
	a = m.M
	if ci != 0 {
		goto R
	}
	k = r
	goto g
S:
	am = 1
	goto x
T:
	iv = *(*int64)(unsafe.Add(a, uint32(a2)+16))
	cp = *(*int32)(unsafe.Add(a, uint32(a3)+36))
	iw = *(*int64)(unsafe.Add(a, uint32(cp)+8))
	if iv != iw {
		b = c
		goto a
	}
	goto U
V:
	an = 1
	goto y
W:
	cs = Fn21886(m, a9, a8)
	a = m.M
	if cs != 0 {
		goto X
	}
	l = u
	goto h
Y:
	an = 1
	goto y
af:
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	if cF == 0 {
		goto z
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+32)))
	if bd&16384 == 0 {
		goto ag
	}
	cH = ao | 2048
	*(*uint16)(unsafe.Add(a, uint32(l1)+32)) = uint16(cH)
	if ao&1 == 0 {
		b = c
		goto a
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	if cI == 0 {
		goto z
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+20))
	if cJ != cL {
		b = c
		goto a
	}
z:
	cM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+36))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+24))
	ap = 0
	if l0 == ap {
		T = ap
		goto q
	}
	bg = 0
	bh = *(*int32)(unsafe.Add(a, uint32(l0+bg)+192))
	if bh == bg {
		T = ap
		goto q
	}
	aq = bh
ah:
	cP = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	as = base.B2i32(ar&10 == 2)
	if ar&10 == 2 {
		T = as
		goto q
	}
	if ar&1 != 0 {
		T = as
		goto q
	}
	bi = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if bi != 0 {
		aq = bi
		goto ah
	}
	T = as
q:
	if cO&1 != 0 {
		goto ai
	}
	if T != 0 {
		goto aj
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if cT&64 == 0 {
		goto u
	}
	b = 0
	goto a
Z:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+17)))
	bc = cy & 1
	goto aa
ab:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+440))
	if bd&8192 == 0 {
		goto af
	}
	goto ac
ad:
	cD = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	if cD <= 0 {
		b = c
		goto a
	}
	goto ae
e:
	return 0
ag:
	cG = ao | 1024
	*(*uint16)(unsafe.Add(a, uint32(l1)+32)) = uint16(cG)
	b = c
	goto a
u:
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+440))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dW = *(*int32)(unsafe.Add(a, uint32(ah)+440))
	if (dV^dW)&2 != 0 {
		goto ak
	}
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+176)))
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+176)))
	if dX != dY {
		goto al
	}
	z = *(*int32)(unsafe.Add(a, uint32(ah)+168))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	v = 0
	if z == A {
		goto am
	}
	if z == 0 {
		n = v
		goto i
	}
	if A == 0 {
		n = v
		goto i
	}
	dZ = int32(*(*uint16)(unsafe.Add(a, uint32(z)+20)))
	d0 = int32(*(*uint16)(unsafe.Add(a, uint32(A)+20)))
	if dZ != d0 {
		n = v
		goto i
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(z)+22)))
	bm = 1
	bn = bl & bm
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(A)+22)))
	if bn != bo&bm {
		n = v
		goto i
	}
	if (bl^bo)&6 != 0 {
		n = v
		goto i
	}
	bp = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if bn == 0 {
		goto an
	}
	d2 = Fn27948(m, bq, bp)
	a = m.M
	if d2 != 0 {
		n = v
		goto i
	}
ao:
	br = *(*int32)(unsafe.Add(a, uint32(z)+16))
	d3 = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if br != d3 {
		n = v
		goto i
	}
	if br != 0 {
		goto ap
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	d5 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	d6 = Fn21886(m, d4, d5)
	a = m.M
	n = base.B2i32(d6 != 0)
i:
	at = n
A:
	if at == 0 {
		goto aq
	}
	B = *(*int32)(unsafe.Add(a, uint32(ah)+172))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	U = 0
	if B == C {
		goto ar
	}
	if B == 0 {
		D = U
		goto k
	}
	if C == 0 {
		D = U
		goto k
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(B)))
	d8 = *(*int32)(unsafe.Add(a, uint32(C)))
	d9 = Fn21885(m, d7, d8)
	a = m.M
	if d9 != 0 {
		D = U
		goto k
	}
	ea = *(*int32)(unsafe.Add(a, uint32(B)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ec = Fn21885(m, ea, eb)
	a = m.M
	if ec != 0 {
		D = U
		goto k
	}
	ed = *(*int32)(unsafe.Add(a, uint32(B)+8))
	ee = *(*int32)(unsafe.Add(a, uint32(C)+8))
	ef = Fn21885(m, ed, ee)
	a = m.M
	if ef != 0 {
		D = U
		goto k
	}
	eg = *(*int32)(unsafe.Add(a, uint32(B)+12))
	eh = *(*int32)(unsafe.Add(a, uint32(C)+12))
	ei = Fn21885(m, eg, eh)
	a = m.M
	if ei != 0 {
		D = U
		goto k
	}
	ej = *(*int32)(unsafe.Add(a, uint32(B)+16))
	ek = *(*int32)(unsafe.Add(a, uint32(C)+16))
	el = Fn21885(m, ej, ek)
	a = m.M
	D = base.B2i32(el == 0)
k:
	bs = D
as:
	if bs == 0 {
		goto at
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	em = int32(*(*uint8)(unsafe.Add(a, uint32(au)+188)))
	en = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+188)))
	if em != en {
		goto au
	}
	E = *(*int32)(unsafe.Add(a, uint32(au)+180))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	w = 0
	if E == F {
		goto av
	}
	if E == 0 {
		o = w
		goto j
	}
	if F == 0 {
		o = w
		goto j
	}
	eo = int32(*(*uint16)(unsafe.Add(a, uint32(E)+20)))
	ep = int32(*(*uint16)(unsafe.Add(a, uint32(F)+20)))
	if eo != ep {
		o = w
		goto j
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(E)+22)))
	bu = 1
	bv = bt & bu
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(F)+22)))
	if bv != bw&bu {
		o = w
		goto j
	}
	if (bt^bw)&6 != 0 {
		o = w
		goto j
	}
	bx = *(*int32)(unsafe.Add(a, uint32(F)+4))
	by = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if bv == 0 {
		goto aw
	}
	er = Fn27948(m, by, bx)
	a = m.M
	if er != 0 {
		o = w
		goto j
	}
ax:
	bz = *(*int32)(unsafe.Add(a, uint32(E)+16))
	es = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if bz != es {
		o = w
		goto j
	}
	if bz != 0 {
		goto ay
	}
	et = *(*int32)(unsafe.Add(a, uint32(E)+8))
	eu = *(*int32)(unsafe.Add(a, uint32(F)+8))
	ev = Fn21886(m, et, eu)
	a = m.M
	o = base.B2i32(ev != 0)
j:
	av = o
B:
	if av == 0 {
		goto az
	}
	G = *(*int32)(unsafe.Add(a, uint32(au)+184))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	V = 0
	if G == H {
		goto aA
	}
	if G == 0 {
		I = V
		goto l
	}
	if H == 0 {
		I = V
		goto l
	}
	ew = *(*int32)(unsafe.Add(a, uint32(G)))
	ex = *(*int32)(unsafe.Add(a, uint32(H)))
	ey = Fn21885(m, ew, ex)
	a = m.M
	if ey != 0 {
		I = V
		goto l
	}
	ez = *(*int32)(unsafe.Add(a, uint32(G)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(H)+4))
	eB = Fn21885(m, ez, eA)
	a = m.M
	if eB != 0 {
		I = V
		goto l
	}
	eC = *(*int32)(unsafe.Add(a, uint32(G)+8))
	eD = *(*int32)(unsafe.Add(a, uint32(H)+8))
	eE = Fn21885(m, eC, eD)
	a = m.M
	if eE != 0 {
		I = V
		goto l
	}
	eF = *(*int32)(unsafe.Add(a, uint32(G)+12))
	eG = *(*int32)(unsafe.Add(a, uint32(H)+12))
	eH = Fn21885(m, eF, eG)
	a = m.M
	if eH != 0 {
		I = V
		goto l
	}
	eI = *(*int32)(unsafe.Add(a, uint32(G)+16))
	eJ = *(*int32)(unsafe.Add(a, uint32(H)+16))
	eK = Fn21885(m, eI, eJ)
	a = m.M
	I = base.B2i32(eK == 0)
l:
	bA = I
aB:
	if bA == 0 {
		goto aC
	}
	eL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(eL)+188)))
	if 8 < uint32(bB) {
		goto v
	}
	if int32(1)<<(uint(bB)%32)&268 == 0 {
		goto v
	}
	eM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = eM + 616
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+77)))
	g = l0 + 352
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(g)+77)))
	if eN != eO {
		goto b
	}
	eP = *(*int32)(unsafe.Add(a, uint32(f)+72))
	eQ = *(*int32)(unsafe.Add(a, uint32(g)+72))
	if eP != eQ {
		goto b
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(f)+76)))
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(g)+76)))
	if eR != eS {
		goto b
	}
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(g)+78)))
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+78)))
	if (eT^eU)&15 != 0 {
		goto b
	}
	eV = *(*int32)(unsafe.Add(a, uint32(f)+52))
	eW = *(*int32)(unsafe.Add(a, uint32(g)+52))
	eX = Fn22082(m, eV, eW)
	a = m.M
	if eX == 0 {
		goto b
	}
	eY = *(*int32)(unsafe.Add(a, uint32(f)+56))
	eZ = *(*int32)(unsafe.Add(a, uint32(g)+56))
	e0 = Fn22082(m, eY, eZ)
	a = m.M
	if e0 == 0 {
		goto b
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(f)+60))
	e2 = *(*int32)(unsafe.Add(a, uint32(g)+60))
	e3 = Fn22082(m, e1, e2)
	a = m.M
	if e3 == 0 {
		goto b
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(f)+64))
	e5 = *(*int32)(unsafe.Add(a, uint32(g)+64))
	e6 = Fn22082(m, e4, e5)
	a = m.M
	if e6 == 0 {
		goto b
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(f)))
	e8 = *(*int32)(unsafe.Add(a, uint32(g)))
	e9 = Fn21884(m, e7, e8)
	a = m.M
	if e9 == 0 {
		goto b
	}
	fa = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fc = Fn21884(m, fa, fb)
	a = m.M
	if fc == 0 {
		goto b
	}
	fd = *(*int32)(unsafe.Add(a, uint32(f)+8))
	fe = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ff = Fn21884(m, fd, fe)
	a = m.M
	if ff == 0 {
		goto b
	}
	fg = *(*int32)(unsafe.Add(a, uint32(f)+12))
	fh = *(*int32)(unsafe.Add(a, uint32(g)+12))
	fi = Fn21884(m, fg, fh)
	a = m.M
	if fi == 0 {
		goto b
	}
	fj = *(*int32)(unsafe.Add(a, uint32(f)+16))
	fk = *(*int32)(unsafe.Add(a, uint32(g)+16))
	fl = Fn21886(m, fj, fk)
	a = m.M
	if fl == 0 {
		goto b
	}
	fm = *(*int32)(unsafe.Add(a, uint32(f)+20))
	fn = *(*int32)(unsafe.Add(a, uint32(g)+20))
	fo = Fn21886(m, fm, fn)
	a = m.M
	if fo == 0 {
		goto b
	}
	fp = *(*int32)(unsafe.Add(a, uint32(f)+68))
	fq = *(*int32)(unsafe.Add(a, uint32(g)+68))
	fr = Fn21886(m, fp, fq)
	a = m.M
	if fr == 0 {
		goto b
	}
	fs = *(*int32)(unsafe.Add(a, uint32(f)+24))
	ft = *(*int32)(unsafe.Add(a, uint32(g)+24))
	fu = Fn21886(m, fs, ft)
	a = m.M
	if fu == 0 {
		goto b
	}
	fv = *(*int32)(unsafe.Add(a, uint32(f)+32))
	fw = *(*int32)(unsafe.Add(a, uint32(g)+32))
	fx = Fn21884(m, fv, fw)
	a = m.M
	if fx == 0 {
		goto b
	}
	fy = *(*int32)(unsafe.Add(a, uint32(f)+28))
	fz = *(*int32)(unsafe.Add(a, uint32(g)+28))
	fA = Fn21884(m, fy, fz)
	a = m.M
	if fA == 0 {
		goto b
	}
	fB = *(*int32)(unsafe.Add(a, uint32(f)+36))
	fC = *(*int32)(unsafe.Add(a, uint32(g)+36))
	fD = Fn21886(m, fB, fC)
	a = m.M
	if fD == 0 {
		goto b
	}
	fE = *(*int32)(unsafe.Add(a, uint32(f)+40))
	fF = *(*int32)(unsafe.Add(a, uint32(g)+40))
	fG = Fn21884(m, fE, fF)
	a = m.M
	if fG == 0 {
		goto b
	}
	fH = *(*int32)(unsafe.Add(a, uint32(f)+44))
	fI = *(*int32)(unsafe.Add(a, uint32(g)+44))
	fJ = Fn21886(m, fH, fI)
	a = m.M
	if fJ == 0 {
		goto b
	}
	fK = *(*int32)(unsafe.Add(a, uint32(f)+48))
	fL = *(*int32)(unsafe.Add(a, uint32(g)+48))
	fM = Fn21885(m, fK, fL)
	a = m.M
	if fM != 0 {
		goto b
	}
	bC = 1
aD:
	if bC != 0 {
		goto v
	}
	b = 0
	goto a
ai:
	if T != 0 {
		goto u
	}
	b = 0
	goto a
aE:
	cU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = cU + 520
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+77)))
	e = l0 + 272
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+77)))
	if cV != cW {
		goto c
	}
	cX = *(*int32)(unsafe.Add(a, uint32(d)+72))
	cY = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if cX != cY {
		goto c
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+76)))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+76)))
	if cZ != c0 {
		goto c
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+78)))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+78)))
	if (c1^c2)&15 != 0 {
		goto c
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+52))
	c5 = Fn22082(m, c3, c4)
	a = m.M
	if c5 == 0 {
		goto c
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+56))
	c7 = *(*int32)(unsafe.Add(a, uint32(e)+56))
	c8 = Fn22082(m, c6, c7)
	a = m.M
	if c8 == 0 {
		goto c
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+60))
	da = *(*int32)(unsafe.Add(a, uint32(e)+60))
	db = Fn22082(m, c9, da)
	a = m.M
	if db == 0 {
		goto c
	}
	dc = *(*int32)(unsafe.Add(a, uint32(d)+64))
	dd = *(*int32)(unsafe.Add(a, uint32(e)+64))
	de = Fn22082(m, dc, dd)
	a = m.M
	if de == 0 {
		goto c
	}
	df = *(*int32)(unsafe.Add(a, uint32(d)))
	dg = *(*int32)(unsafe.Add(a, uint32(e)))
	dh = Fn21884(m, df, dg)
	a = m.M
	if dh == 0 {
		goto c
	}
	di = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dk = Fn21884(m, di, dj)
	a = m.M
	if dk == 0 {
		goto c
	}
	dl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dn = Fn21884(m, dl, dm)
	a = m.M
	if dn == 0 {
		goto c
	}
	do = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dp = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dq = Fn21884(m, do, dp)
	a = m.M
	if dq == 0 {
		goto c
	}
	dr = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ds = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dt = Fn21886(m, dr, ds)
	a = m.M
	if dt == 0 {
		goto c
	}
	du = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dv = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dw = Fn21886(m, du, dv)
	a = m.M
	if dw == 0 {
		goto c
	}
	dx = *(*int32)(unsafe.Add(a, uint32(d)+68))
	dy = *(*int32)(unsafe.Add(a, uint32(e)+68))
	dz = Fn21886(m, dx, dy)
	a = m.M
	if dz == 0 {
		goto c
	}
	dA = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dB = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dC = Fn21886(m, dA, dB)
	a = m.M
	if dC == 0 {
		goto c
	}
	dD = *(*int32)(unsafe.Add(a, uint32(d)+32))
	dE = *(*int32)(unsafe.Add(a, uint32(e)+32))
	dF = Fn21884(m, dD, dE)
	a = m.M
	if dF == 0 {
		goto c
	}
	dG = *(*int32)(unsafe.Add(a, uint32(d)+28))
	dH = *(*int32)(unsafe.Add(a, uint32(e)+28))
	dI = Fn21884(m, dG, dH)
	a = m.M
	if dI == 0 {
		goto c
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(d)+36))
	dK = *(*int32)(unsafe.Add(a, uint32(e)+36))
	dL = Fn21886(m, dJ, dK)
	a = m.M
	if dL == 0 {
		goto c
	}
	dM = *(*int32)(unsafe.Add(a, uint32(d)+40))
	dN = *(*int32)(unsafe.Add(a, uint32(e)+40))
	dO = Fn21884(m, dM, dN)
	a = m.M
	if dO == 0 {
		goto c
	}
	dP = *(*int32)(unsafe.Add(a, uint32(d)+44))
	dQ = *(*int32)(unsafe.Add(a, uint32(e)+44))
	dR = Fn21886(m, dP, dQ)
	a = m.M
	if dR == 0 {
		goto c
	}
	dS = *(*int32)(unsafe.Add(a, uint32(d)+48))
	dT = *(*int32)(unsafe.Add(a, uint32(e)+48))
	dU = Fn21885(m, dS, dT)
	a = m.M
	if dU != 0 {
		goto c
	}
	bk = 1
aF:
	if bk == 0 {
		b = 0
		goto a
	}
	goto u
aj:
	cQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(cQ)+36))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+25)))
	if cR&128 == 0 {
		goto aG
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	iy = *(*int64)(unsafe.Add(a, uint32(cS)+16))
	iz = *(*int64)(unsafe.Add(a, uint32(bj)+8))
	if iy == iz {
		goto aE
	}
	b = 0
	goto a
aG:
	b = 0
	goto a
c:
	bk = 0
	goto aF
ak:
	b = 0
	goto a
al:
	b = 0
	goto a
am:
	at = 1
	goto A
an:
	d1 = Fn21886(m, bq, bp)
	a = m.M
	if d1 != 0 {
		goto ao
	}
	n = v
	goto i
ap:
	at = 1
	goto A
aq:
	b = 0
	goto a
ar:
	bs = 1
	goto as
at:
	b = 0
	goto a
au:
	b = 0
	goto a
av:
	av = 1
	goto B
aw:
	eq = Fn21886(m, by, bx)
	a = m.M
	if eq != 0 {
		goto ax
	}
	o = w
	goto j
ay:
	av = 1
	goto B
az:
	b = 0
	goto a
aA:
	bA = 1
	goto aB
aC:
	b = 0
	goto a
v:
	bD = 0
	fN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+36))
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(fO)+24)))
	if fP&1 == bD {
		goto aH
	}
aI:
	fR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = fR + 520
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(h)+77)))
	i = l0 + 272
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(i)+77)))
	if fS != fT {
		goto d
	}
	fU = *(*int32)(unsafe.Add(a, uint32(h)+72))
	fV = *(*int32)(unsafe.Add(a, uint32(i)+72))
	if fU != fV {
		goto d
	}
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(h)+76)))
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(i)+76)))
	if fW != fX {
		goto d
	}
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(i)+78)))
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+78)))
	if (fY^fZ)&15 != 0 {
		goto d
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(h)+52))
	f1 = *(*int32)(unsafe.Add(a, uint32(i)+52))
	f2 = Fn22082(m, f0, f1)
	a = m.M
	if f2 == 0 {
		goto d
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(h)+56))
	f4 = *(*int32)(unsafe.Add(a, uint32(i)+56))
	f5 = Fn22082(m, f3, f4)
	a = m.M
	if f5 == 0 {
		goto d
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(h)+60))
	f7 = *(*int32)(unsafe.Add(a, uint32(i)+60))
	f8 = Fn22082(m, f6, f7)
	a = m.M
	if f8 == 0 {
		goto d
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(h)+64))
	ga = *(*int32)(unsafe.Add(a, uint32(i)+64))
	gb = Fn22082(m, f9, ga)
	a = m.M
	if gb == 0 {
		goto d
	}
	gc = *(*int32)(unsafe.Add(a, uint32(h)))
	gd = *(*int32)(unsafe.Add(a, uint32(i)))
	ge = Fn21884(m, gc, gd)
	a = m.M
	if ge == 0 {
		goto d
	}
	gf = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gg = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gh = Fn21884(m, gf, gg)
	a = m.M
	if gh == 0 {
		goto d
	}
	gi = *(*int32)(unsafe.Add(a, uint32(h)+8))
	gj = *(*int32)(unsafe.Add(a, uint32(i)+8))
	gk = Fn21884(m, gi, gj)
	a = m.M
	if gk == 0 {
		goto d
	}
	gl = *(*int32)(unsafe.Add(a, uint32(h)+12))
	gm = *(*int32)(unsafe.Add(a, uint32(i)+12))
	gn = Fn21884(m, gl, gm)
	a = m.M
	if gn == 0 {
		goto d
	}
	gp = *(*int32)(unsafe.Add(a, uint32(h)+16))
	gq = *(*int32)(unsafe.Add(a, uint32(i)+16))
	gr = Fn21886(m, gp, gq)
	a = m.M
	if gr == 0 {
		goto d
	}
	gs = *(*int32)(unsafe.Add(a, uint32(h)+20))
	gt = *(*int32)(unsafe.Add(a, uint32(i)+20))
	gu = Fn21886(m, gs, gt)
	a = m.M
	if gu == 0 {
		goto d
	}
	gv = *(*int32)(unsafe.Add(a, uint32(h)+68))
	gw = *(*int32)(unsafe.Add(a, uint32(i)+68))
	gx = Fn21886(m, gv, gw)
	a = m.M
	if gx == 0 {
		goto d
	}
	gy = *(*int32)(unsafe.Add(a, uint32(h)+24))
	gz = *(*int32)(unsafe.Add(a, uint32(i)+24))
	gA = Fn21886(m, gy, gz)
	a = m.M
	if gA == 0 {
		goto d
	}
	gB = *(*int32)(unsafe.Add(a, uint32(h)+32))
	gC = *(*int32)(unsafe.Add(a, uint32(i)+32))
	gD = Fn21884(m, gB, gC)
	a = m.M
	if gD == 0 {
		goto d
	}
	gE = *(*int32)(unsafe.Add(a, uint32(h)+28))
	gF = *(*int32)(unsafe.Add(a, uint32(i)+28))
	gG = Fn21884(m, gE, gF)
	a = m.M
	if gG == 0 {
		goto d
	}
	gH = *(*int32)(unsafe.Add(a, uint32(h)+36))
	gI = *(*int32)(unsafe.Add(a, uint32(i)+36))
	gJ = Fn21886(m, gH, gI)
	a = m.M
	if gJ == 0 {
		goto d
	}
	gK = *(*int32)(unsafe.Add(a, uint32(h)+40))
	gL = *(*int32)(unsafe.Add(a, uint32(i)+40))
	gM = Fn21884(m, gK, gL)
	a = m.M
	if gM == 0 {
		goto d
	}
	gN = *(*int32)(unsafe.Add(a, uint32(h)+44))
	gO = *(*int32)(unsafe.Add(a, uint32(i)+44))
	gP = Fn21886(m, gN, gO)
	a = m.M
	if gP == 0 {
		goto d
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(h)+48))
	gR = *(*int32)(unsafe.Add(a, uint32(i)+48))
	gS = Fn21885(m, gQ, gR)
	a = m.M
	if gS != 0 {
		goto d
	}
	bE = 1
aJ:
	if bE == 0 {
		bF = bD
		goto aK
	}
aL:
	bF = 1
aK:
	if bF == 0 {
		goto aM
	}
	aa = 1
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+32)))
	if aw&aa == 0 {
		K = aa
		goto m
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(J)+2066)))
	if gT&6 == 0 {
		K = aa
		goto m
	}
	gU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+36))
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(gV)+8)))
	if gW&1 == 0 {
		K = aa
		goto m
	}
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+456)))
	if gX != 0 {
		K = aa
		goto m
	}
	gY = *(*int32)(unsafe.Add(a, uint32(J)+1029))
	bG = gY & 134217728
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(J)+1034)))
	if gZ&2 != 0 {
		goto aN
	}
	ai = 0
	if bG == ai {
		K = ai
		goto m
	}
	bI = *(*int32)(unsafe.Add(a, uint32(J)+2024))
	if bI != 0 {
		goto aO
	}
aP:
	Fn21450(m, J, 8913327, 0)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto e
	}
	K = ai
m:
	bJ = K
aQ:
	if bJ == 0 {
		goto aR
	}
	ay = 1
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if g6&128 != 0 {
		b = ay
		goto a
	}
	x = 0
	g7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(g7)+28))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if L == N {
		goto aS
	}
	if L == 0 {
		O = x
		goto n
	}
	if N == 0 {
		O = x
		goto n
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(L)))
	g9 = *(*int32)(unsafe.Add(a, uint32(N)))
	ha = Fn21885(m, g8, g9)
	a = m.M
	if ha != 0 {
		O = x
		goto n
	}
	hb = *(*int32)(unsafe.Add(a, uint32(L)+4))
	hc = *(*int32)(unsafe.Add(a, uint32(N)+4))
	hd = Fn21885(m, hb, hc)
	a = m.M
	if hd != 0 {
		O = x
		goto n
	}
	he = *(*int32)(unsafe.Add(a, uint32(L)+8))
	hf = *(*int32)(unsafe.Add(a, uint32(N)+8))
	hg = Fn21885(m, he, hf)
	a = m.M
	if hg != 0 {
		O = x
		goto n
	}
	hh = *(*int32)(unsafe.Add(a, uint32(L)+12))
	hi = *(*int32)(unsafe.Add(a, uint32(N)+12))
	hj = Fn21885(m, hh, hi)
	a = m.M
	if hj != 0 {
		O = x
		goto n
	}
	hk = *(*int32)(unsafe.Add(a, uint32(L)+16))
	hl = *(*int32)(unsafe.Add(a, uint32(N)+16))
	hm = Fn21885(m, hk, hl)
	a = m.M
	O = base.B2i32(hm == 0)
n:
	bK = O
aT:
	if bK == 0 {
		goto aU
	}
aV:
	az = 1
C:
	if az == 0 {
		goto aW
	}
	hF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+36))
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+8))
	if hH&-1073741821 == 0 {
		goto r
	}
	hI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	hJ = Fn21321(m, hI, l0)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto e
	}
	hL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(hL)+2066)))
	switch hJ - 20 {
	case 0:
		goto aX
	default:
	case 10:
		goto aY
	}
	if aA&1 != 0 {
		goto r
	}
	ad = 0
s:
	if ad == 0 {
		goto aZ
	}
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+33)))
	if hU&1 != 0 {
		b = ay
		goto a
	}
	hV = m.G0
	Y = hV - 32
	m.G0 = Y
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	if bX == 0 {
		goto t
	}
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if hW&1 == 0 {
		goto t
	}
	hX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	hY = *(*int32)(unsafe.Add(a, uint32(hX)+20))
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+12))
	if uint32(hZ) <= uint32(bX) {
		goto a0
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	ak = 0
	h5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h6 = Fn21328(m, h5, l0)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(h6) <= uint32(h4) {
		goto a1
	}
	if y == 0 {
		goto t
	}
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1032)))
	if ic&8 == 0 {
		goto t
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(y)+2024))
	if b0 != 0 {
		goto a2
	}
a3:
	Fn21450(m, y, 8880914, 0)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto e
	}
t:
	j = 1
f:
	m.G0 = Y + 32
	if j == 0 {
		goto a4
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	iA = *(*int64)(unsafe.Add(a, uint32(b1)+440))
	if iA <= 0 {
		b5 = b1
		goto D
	}
	b2 = l1 + 16
	b3 = l0 + 104
	iB = *(*int64)(unsafe.Add(a, uint32(b2)))
	iC = *(*int64)(unsafe.Add(a, uint32(b3)))
	aP = iB - iC
	if 9223372036854774 < aP {
		goto a5
	}
	if aP < -9223372036854774 {
		goto a6
	}
	ig = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	ih = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	ii = base.I32_div_s(ig-ih, int32(1000))
	aQ = base.I64_extend_i32_s(ii) + aP*1000
E:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	iD = *(*int64)(unsafe.Add(a, uint32(aN)+440))
	if aQ <= iD {
		b5 = aN
		goto D
	}
	b4 = 0
	ij = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	if ij != 0 {
		b = b4
		goto a
	}
	Fn21405(m, aN, l0, 0)
	a = m.M
	ik = m.ExcPending
	if ik != 0 {
		goto e
	}
	b = b4
	goto a
b:
	bC = 0
	goto aD
aH:
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if fQ&32 == 0 {
		goto aL
	}
	goto aI
d:
	bE = 0
	goto aJ
aM:
	b = 0
	goto a
aN:
	if bG == 0 {
		ax = aw
		goto F
	}
	bH = *(*int32)(unsafe.Add(a, uint32(J)+2024))
	if bH != 0 {
		goto a7
	}
a8:
	Fn21450(m, J, 8476642, 0)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto e
	}
	g2 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+32)))
	ax = g2
F:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	g3 = ax | 128
	*(*uint16)(unsafe.Add(a, uint32(l1)+32)) = uint16(g3)
	bJ = 1
	goto aQ
a7:
	g0 = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	if g0 <= 0 {
		ax = aw
		goto F
	}
	goto a8
aO:
	g4 = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	if g4 <= 0 {
		K = ai
		goto m
	}
	goto aP
aR:
	b = 0
	goto a
aS:
	bK = 1
	goto aT
aU:
	hn = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+28))
	if ho != 0 {
		az = x
		goto C
	}
	hp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(hp)+2052))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	W = 0
	if P == Q {
		goto a9
	}
	if P == 0 {
		R = W
		goto o
	}
	if Q == 0 {
		R = W
		goto o
	}
	hq = *(*int32)(unsafe.Add(a, uint32(P)))
	hr = *(*int32)(unsafe.Add(a, uint32(Q)))
	hs = Fn21885(m, hq, hr)
	a = m.M
	if hs != 0 {
		R = W
		goto o
	}
	ht = *(*int32)(unsafe.Add(a, uint32(P)+4))
	hu = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	hv = Fn21885(m, ht, hu)
	a = m.M
	if hv != 0 {
		R = W
		goto o
	}
	hw = *(*int32)(unsafe.Add(a, uint32(P)+8))
	hx = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	hy = Fn21885(m, hw, hx)
	a = m.M
	if hy != 0 {
		R = W
		goto o
	}
	hz = *(*int32)(unsafe.Add(a, uint32(P)+12))
	hA = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	hB = Fn21885(m, hz, hA)
	a = m.M
	if hB != 0 {
		R = W
		goto o
	}
	hC = *(*int32)(unsafe.Add(a, uint32(P)+16))
	hD = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	hE = Fn21885(m, hC, hD)
	a = m.M
	R = base.B2i32(hE == 0)
o:
	bL = R
ba:
	if bL == 0 {
		az = x
		goto C
	}
	goto aV
a9:
	bL = 1
	goto ba
aW:
	b = 0
	goto a
r:
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	hM = *(*int32)(unsafe.Add(a, uint32(bM)+36))
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(hM)+16)))
	if hN&12 == 0 {
		goto G
	}
	ab = Fn21941(m, bM, 8673079)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto e
	}
	ac = Fn21941(m, l0, 8673079)
	a = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto e
	}
	if ab == 0 {
		X = c
		goto p
	}
	if ac == 0 {
		X = c
		goto p
	}
	aB = *(*int32)(unsafe.Add(a, uint32(ab)+88))
	aC = *(*int32)(unsafe.Add(a, uint32(ac)+88))
	bN = 0
	if aB == bN {
		goto H
	}
	if aC == 0 {
		goto H
	}
	aD = aB
	aE = aC
	bO = bN
bb:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	aF = bO | base.I32_extend8_s(bP^bQ)
	if bQ == 0 {
		aG = aF
		goto I
	}
	bR = 1
	if bP != 0 {
		aD = aD + bR
		aE = aE + bR
		bO = aF
		goto bb
	}
	aG = aF
I:
	if aG != 0 {
		X = c
		goto p
	}
	aH = *(*int32)(unsafe.Add(a, uint32(ab)+92))
	aI = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	bS = 0
	if aH == bS {
		goto J
	}
	if aI == 0 {
		goto J
	}
	aJ = aH
	aK = aI
	bT = bS
bc:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	aL = bT | base.I32_extend8_s(bU^bV)
	if bV == 0 {
		aM = aL
		goto K
	}
	bW = 1
	if bU != 0 {
		aJ = aJ + bW
		aK = aK + bW
		bT = aL
		goto bc
	}
	aM = aL
K:
	if aM != 0 {
		X = c
		goto p
	}
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+154)))
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+154)))
	if hQ != hR {
		X = c
		goto p
	}
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+153)))
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+153)))
	X = base.B2i32(uint32(hS) <= uint32(hT))
p:
	if X != 0 {
		goto G
	}
	ad = 0
	goto s
aX:
	if aA&2 != 0 {
		goto r
	}
	ad = 0
	goto s
aY:
	if aA&4 != 0 {
		goto r
	}
	ad = 0
	goto s
G:
	ad = 1
	goto s
H:
	aG = base.B2i32(aB|aC != 0)
	goto I
J:
	aM = base.B2i32(aH|aI != 0)
	goto K
aZ:
	b = 0
	goto a
a0:
	ae = 0
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aj == ae {
		j = ae
		goto f
	}
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+1032)))
	if h0&8 == 0 {
		j = ae
		goto f
	}
	bY = *(*int32)(unsafe.Add(a, uint32(aj)+2024))
	if bY != 0 {
		goto bd
	}
be:
	h2 = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = h2
	Fn21450(m, aj, 9228768, Y+16)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto e
	}
	j = ae
	goto f
bd:
	h1 = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	if h1 <= 0 {
		j = ae
		goto f
	}
	goto be
a1:
	if y == 0 {
		j = ak
		goto f
	}
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1032)))
	if h8&8 == 0 {
		j = ak
		goto f
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(y)+2024))
	if bZ != 0 {
		goto bf
	}
bg:
	ia = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	*(*int32)(unsafe.Add(a, uint32(Y))) = ia
	Fn21450(m, y, 9228780, Y)
	a = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto e
	}
	j = ak
	goto f
bf:
	h9 = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	if h9 <= 0 {
		j = ak
		goto f
	}
	goto bg
a2:
	id = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	if id <= 0 {
		j = 1
		goto f
	}
	goto a3
a4:
	b = 0
	goto a
D:
	il = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	if il != 0 {
		goto L
	}
	im = Fn21411(m, l0, b5, l1+16)
	a = m.M
	in = m.ExcPending
	if in != 0 {
		goto e
	}
	if im != 0 {
		goto L
	}
	aO = 0
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if Z != 0 {
		goto bh
	}
	b7 = 0
bi:
	Fn21405(m, b7, l0, 0)
	a = m.M
	iu = m.ExcPending
	if iu != 0 {
		goto e
	}
	b = aO
	goto a
a5:
	aQ = 9223372036854775807
	goto E
a6:
	aQ = int64(-9223372036854775807 - 1)
	goto E
L:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l0
	b = ay
	goto a
bh:
	io = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+1032)))
	if io&8 == 0 {
		goto bj
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(Z)+2024))
	if b6 == 0 {
		goto M
	}
	iq = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	if 0 < iq {
		goto M
	}
	Fn21405(m, Z, l0, 0)
	a = m.M
	ir = m.ExcPending
	if ir != 0 {
		goto e
	}
	b = aO
	goto a
bj:
	Fn21405(m, Z, l0, 0)
	a = m.M
	ip = m.ExcPending
	if ip != 0 {
		goto e
	}
	b = aO
	goto a
M:
	iE = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(S))) = iE
	Fn21450(m, Z, 8752500, S)
	a = m.M
	is = m.ExcPending
	if is != 0 {
		goto e
	}
	it = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b7 = it
	goto bi
}
func Fn22051(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var bj, cR, au, bk, cS, cT, bl, cU, s, cV, av, t, cW, g, aw, bm int32
	var L, bn, ax, N, v, w, E, bo, bp, O, bq, ay, az, aA, aB, P int32
	var aC, br, cX, Q, cY, bs, e, aD, o, h, bt, bu, k, i, cZ, aE int32
	var R, bv, c0, aF, S, bw, c1, aG, T, bx, c2, by, aH, aI, bz, U int32
	var F, c3, aJ, V, c4, aK, W, c5, aL, X, c6, bA, aM, bB, Y, Z int32
	var x, y, z, c7, bC, bD, l, n, p, G, c8, aN, bE, aO, bF, A int32
	var B, aa, ab, ac, bG, ad, bH, ae, aP, aQ, af, aR, aS, bI, c9, r int32
	var ag, C, H, da, u, D, aT, bJ, aU, ah, ai, aj, bK, bL, db, ak int32
	var bM, dc, bN, dd, bO, de, aV, aW, aX, bP, al, df, dg, aY, bQ, c int32
	var dh, aZ, a0, di, bR, I, bS, dj, a1, dk, dl, a2, am, a3, dm, dn int32
	var do, a4, dp, dq, dr, b, bT, a5, a6, bU, ds, dt, bV, du, bW, dv int32
	var dw, dx, dy, dz, dA, dB, dC, J, bX, bY, dD, dE, a7, bZ, dF, dG int32
	var a8, b0, dH, dI, b1, b2, K, an, a9, dJ, dK, dL, ao, b3, b4, dM int32
	var dN, b5, dO, b6, b7, b8, dP, b9, ca, dQ, cb, cc, dR, cd, ce, dS int32
	var cf, cg, dT, ch, ci, dU, dV, dW, cj, dX, dY, ck, dZ, d0, cl, d1 int32
	var d2, cm, d3, cn, co, d4, cp, cq, d5, cr, cs, d6, ba, d7, ct, d8 int32
	var q, cu, d9, f, ap, cv, bb, ea, eb, ec, ed, ee, bc, aq, cw, bd int32
	var ef, eg, eh, ei, ej, be, ar, ek, cx, el, em, en, cy, eo, bf, ep int32
	var cz, eq, cA, cB, er, cC, es, bg, et, cD, eu, cE, cF, ev, bh, cG int32
	var ew, cH, ex, bi, ey, cI, ez, cJ, cK, eA, j, cL, eB, cM, eC, eD int32
	var cN, cO, eE, as, eF, eG, d, eH, cP, eI, eJ, eK, eL, eM, eN, eO int32
	var eP, eQ, at int32
	var cQ, eR, eS int64
	bj = 0
	cR = m.G0
	au = cR - 16
	m.G0 = au
	bk = 2
	if l0 == bj {
		at = bk
		goto n
	}
	if l1 == 0 {
		at = bk
		goto n
	}
	cS = 3
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(cS)
	Fn21688(m, l0, l1)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	bl = l0 + 4
	Fn21688(m, bl, l2)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if cV != 0 {
		goto G
	}
	aZ = s
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a0 = Fn27955(m, aZ)
	a = m.M
	if a0 != 0 {
		goto I
	}
	I = bj
J:
	bS = 1
	dj = *(*int32)(unsafe.Add(a, _consts[61]))
	a1 = m.T0[dj].(func(*base.Module, int32, int32) int32)(m, bS, I+bS)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a1
	if a1 == 0 {
		goto K
	}
	dl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if I == 0 {
		goto s
	}
	a2 = a1
	am = dl
	a3 = I - 1
L:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(dm)+uint32(_consts[62]))))
	*(*uint8)(unsafe.Add(a, uint32(a2))) = uint8(dn)
	do = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if do == 0 {
		goto s
	}
	a4 = 1
	if a3 != 0 {
		a2 = a2 + a4
		am = am + a4
		a3 = a3 - a4
		goto L
	}
s:
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dq = 0
	*(*uint8)(unsafe.Add(a, uint32(dp+I))) = uint8(dq)
t:
	dr = m.G0
	b = dr - 192
	m.G0 = b
	bT = l0 + 12
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(bT))) = a5
	*(*uint8)(unsafe.Add(a, uint32(b)+171)) = uint8(a5)
	a6 = b + 176
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = 10240
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = a5
	*(*int64)(unsafe.Add(a, uint32(a6))) = 0
	bU = *(*int32)(unsafe.Add(a, uint32(l0)))
	ds = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(bU)+20)))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dt
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ds
	bV = Fn22104(m, b+176, 8952218, b+160)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	if bV != 0 {
		d = bV
		goto c
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	switch bW - 3 {
	case 0:
		goto M
	case 1:
		goto N
	case 2:
		goto O
	case 3:
		goto P
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bW
	dB = Fn22104(m, b+176, 8952618, b+144)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	J = dB
o:
	if J != 0 {
		d = J
		goto c
	}
M:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+78)))
	if bX&1 == 0 {
		goto Q
	}
	a7 = bX
R:
	if a7&2 == 0 {
		goto S
	}
	a8 = a7
T:
	if a8&4 != 0 {
		goto U
	}
	b1 = a8
V:
	b2 = 3
	if b1&b2 == b2 {
		goto p
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if K == 0 {
		goto p
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	a9 = 0
	if an == K {
		goto W
	}
	if an == 0 {
		ao = a9
		goto q
	}
	if K == 0 {
		ao = a9
		goto q
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(an)))
	dK = *(*int32)(unsafe.Add(a, uint32(K)))
	if dJ != dK {
		ao = a9
		goto q
	}
	dL = Fn21690(m, an, K)
	a = m.M
	ao = dL
q:
	b3 = ao
X:
	if b3 != 0 {
		goto p
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(b4)+20)))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dN
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dM
	b5 = Fn22104(m, b+176, 8431288, b+128)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	if b5 != 0 {
		d = b5
		goto c
	}
p:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+77)))
	b7 = *(*int32)(unsafe.Add(a, uint32(l3)+72))
	if b6|b7 != 0 {
		goto Y
	}
Z:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+76)))
	if b9 != 0 {
		goto aa
	}
ab:
	cb = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if cb != 0 {
		goto ac
	}
ad:
	cd = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if cd != 0 {
		goto ae
	}
af:
	cf = *(*int32)(unsafe.Add(a, uint32(l3)+68))
	if cf != 0 {
		goto ag
	}
ah:
	ch = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	if ch != 0 {
		goto ai
	}
aj:
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+78)))
	if dV&1 == 0 {
		goto u
	}
	dW = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	cj = Fn22085(m, b+176, 9136002, dW, b+171)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	if cj != 0 {
		d = cj
		goto c
	}
	dY = *(*int32)(unsafe.Add(a, uint32(l3)))
	ck = Fn22085(m, b+176, 8738069, dY, b+171)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	if ck != 0 {
		d = ck
		goto c
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	cl = Fn22085(m, b+176, 9079289, d0, b+171)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	if cl != 0 {
		d = cl
		goto c
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	cm = Fn22085(m, b+176, 8597126, d2, b+171)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	if cm != 0 {
		d = cm
		goto c
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l3)+56))
	if cn != 0 {
		goto ak
	}
al:
	cp = *(*int32)(unsafe.Add(a, uint32(l3)+60))
	if cp == 0 {
		goto u
	}
	cq = Fn22086(m, b+176, 8991206, cp)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	if cq != 0 {
		d = cq
		goto c
	}
u:
	cr = *(*int32)(unsafe.Add(a, uint32(l3)+52))
	if cr != 0 {
		goto am
	}
an:
	ba = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	if ba == 0 {
		goto v
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if d7 == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ba
	ct = Fn22104(m, b+176, 8562379, b+16)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	if ct != 0 {
		d = ct
		goto c
	}
v:
	q = b + 176
	cu = b + 171
	d9 = m.G0
	f = d9 - 128
	m.G0 = f
	ap = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if ap == 0 {
		goto w
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if cv == 0 {
		goto w
	}
	if cv != 47 {
		goto ao
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = ap
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = 9021288
	eb = Fn22104(m, q, 8562372, f - -64)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	bc = eb
aq:
	if bc != 0 {
		j = bc
		goto d
	}
w:
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	if aq == 0 {
		goto x
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if cw == 0 {
		goto x
	}
	if cw != 47 {
		goto ar
	}
as:
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = aq
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 9011550
	eg = Fn22104(m, q, 8562372, f+32)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	be = eg
at:
	if be != 0 {
		j = be
		goto d
	}
x:
	ar = *(*int32)(unsafe.Add(a, uint32(l3)+64))
	if ar == 0 {
		goto y
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if ek == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 8991248
	cx = Fn22104(m, q, 9225409, f+16)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	if cx != 0 {
		j = cx
		goto d
	}
	em = *(*int32)(unsafe.Add(a, uint32(ar)))
	en = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	cy = Fn21862(m, f+96, em, en)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	if cy != 0 {
		j = cy
		goto d
	}
	bf = 0
au:
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(f+96+bf))))
	*(*int32)(unsafe.Add(a, uint32(f))) = ep
	cz = Fn22104(m, q, 8421885, f)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	if cz != 0 {
		j = cz
		goto d
	}
	cA = bf + 1
	if cA != 32 {
		bf = cA
		goto au
	}
y:
	cB = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	if cB == 0 {
		goto r
	}
	er = int32(*(*uint8)(unsafe.Add(a, uint32(cB))))
	if er == 0 {
		goto r
	}
	cC = Fn22103(m, q, 9225503)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	if cC != 0 {
		j = cC
		goto d
	}
	bg = 0
av:
	et = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(et+bg))))
	if cD == 0 {
		goto r
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(cD)+uint32(_consts[63]))))
	*(*uint8)(unsafe.Add(a, uint32(f)+96)) = uint8(eu)
	cE = 1
	cF = Fn22102(m, q, f+96, cE)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	if cF == 0 {
		bg = bg + cE
		goto av
	}
	j = cF
d:
	m.G0 = f + 128
	if j != 0 {
		d = j
		goto c
	}
	cL = 2
	if l4 == 0 {
		d = cL
		goto c
	}
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	if eB == 0 {
		d = cL
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	cM = Fn22104(m, b+176, 8562424, b)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	if cM != 0 {
		d = cM
		goto c
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+171)))
	if eD != 0 {
		goto aw
	}
	cN = 9098750
ax:
	cO = Fn22104(m, b+176, cN, 0)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	if cO != 0 {
		d = cO
		goto c
	}
	as = b + 176
	eF = *(*int32)(unsafe.Add(a, uint32(as)+4))
	*(*int32)(unsafe.Add(a, uint32(b+172))) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = 0
	*(*int64)(unsafe.Add(a, uint32(as)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(bT))) = eG
	d = 0
c:
	Fn21905(m, b+176)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	m.G0 = b + 192
	if d != 0 {
		cP = d
		goto z
	}
	at = 0
n:
	m.G0 = au + 16
	return at
a:
	return 0
z:
	Fn21687(m, l0)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	Fn21687(m, bl)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	eK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eL = *(*int32)(unsafe.Add(a, _consts[64]))
	m.T0[eL].(func(*base.Module, int32))(m, eK)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	eN = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	eO = *(*int32)(unsafe.Add(a, _consts[64]))
	m.T0[eO].(func(*base.Module, int32))(m, eN)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	eQ = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(eQ)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	at = cP
	goto n
ay:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	goto t
G:
	av = au + 12
	t = 0
	cW = m.G0
	g = cW - 16
	m.G0 = g
	switch t {
	case 0:
		goto az
	case 1:
		goto aA
	default:
		c = -1
	}
b:
	m.G0 = g + 16
	if c != 0 {
		goto ay
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aZ = dh
	goto H
aA:
	cQ = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = cQ
	*(*int64)(unsafe.Add(a, uint32(g))) = cQ
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if Q == 0 {
		c = Q
		goto b
	}
	if Q == 58 {
		goto aB
	}
	bs = s
aC:
	e = bs
	aD = Q
	o = t
	h = t
aD:
	bt = 255
	bu = aD & bt
	k = o + g
	if uint32((aD-48)&bt) < 10 {
		goto A
	}
	i = 0
	switch bu - 46 {
	case 0:
		l = i
		n = e
		p = h
		goto e
	default:
		c = i
		goto b
	case 12:
		goto aE
	case 19, 20, 21, 22, 23, 24, 51, 52, 53, 54, 55, 56:
		goto A
	}
az:
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(aw)
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if bm == aw {
		c = aw
		goto b
	}
	L = bm
	bn = t
	ax = s + 1
	N = t
	v = g
	w = t
aF:
	if uint32((L-48)&255) <= 9 {
		goto aG
	}
	ay = 0
	if L&255 != 46 {
		c = ay
		goto b
	}
	if N == 0 {
		c = ay
		goto b
	}
	if w == 4 {
		c = ay
		goto b
	}
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+1)) = uint8(az)
	aA = az
	aB = v + 1
	P = w
	aC = az
B:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if br != 0 {
		L = br
		bn = aA
		ax = ax + 1
		N = aC
		v = aB
		w = P
		goto aF
	}
	if P < 4 {
		c = 0
		goto b
	}
	cX = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(av))) = cX
	c = 1
	goto b
aG:
	E = 0
	bo = bn & 255
	if base.B2i32(bo == E)&base.B2i32(N != E) != 0 {
		c = E
		goto b
	}
	bp = 255
	O = bo*10 + L&bp - 48
	if uint32(bp) < uint32(O) {
		c = E
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(O)
	if N != 0 {
		aA = O
		aB = v
		P = w
		aC = 1
		goto B
	}
	if 3 < w {
		c = E
		goto b
	}
	bq = 1
	aA = O
	aB = v
	P = w + bq
	aC = bq
	goto B
j:
	eR = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(av))) = eS
	c = 1
	goto b
g:
	c = 0
	goto b
aB:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if cY != 58 {
		goto g
	}
	bs = s + 1
	goto aC
k:
	if D != 0 {
		goto aH
	}
	if u == 16 {
		goto j
	}
	goto g
aI:
	u = o
	D = o + g
	goto k
h:
	if 14 < uint32(o) {
		goto g
	}
	da = int32(uint32(C) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(da)
	*(*uint8)(unsafe.Add(a, uint32(k+1))) = uint8(C)
	u = o + 2
	D = H
	goto k
l:
	C = ag
	H = k
	goto h
e:
	if 12 < uint32(o) {
		c = l
		goto b
	}
	G = 0
	c8 = m.G0
	aN = c8 - 16
	*(*uint8)(unsafe.Add(a, uint32(aN)+12)) = uint8(G)
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if bE == G {
		r = G
		goto f
	}
	aO = n + 1
	bF = G
	A = G
	B = aN + 12
	aa = t
	ab = bE
aJ:
	if uint32((ab-48)&255) <= 9 {
		goto aK
	}
	ae = 0
	if aa == ae {
		r = ae
		goto f
	}
	if ab != 46 {
		r = ae
		goto f
	}
	if A == 4 {
		r = ae
		goto f
	}
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(B)+1)) = uint8(aP)
	aQ = aP
	af = A
	aR = B + 1
	aS = aP
C:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if bI != 0 {
		aO = aO + 1
		bF = aQ
		A = af
		B = aR
		aa = aS
		ab = bI
		goto aJ
	}
	if af < 4 {
		r = 0
		goto f
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = c9
	r = 1
f:
	if r == 0 {
		c = l
		goto b
	}
	u = o + 4
	D = p
	goto k
aL:
	if bB != 46 {
		c = i
		goto b
	}
	l = i
	n = F
	p = k
	goto e
i:
	if 14 < uint32(o) {
		goto g
	}
	c7 = int32(uint32(x) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(c7)
	*(*uint8)(unsafe.Add(a, uint32(k+1))) = uint8(x)
	bC = o + 2
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bD != 0 {
		e = y
		aD = bD
		o = bC
		h = z
		goto aD
	}
	u = bC
	D = z
	goto k
aE:
	if h != 0 {
		c = i
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if U == 0 {
		goto aI
	}
	F = e + 1
	if uint32((U-48)&255) < 10 {
		goto D
	}
	switch U&255 - 46 {
	case 0:
		l = i
		n = F
		p = k
		goto e
	default:
		c = i
		goto b
	case 19, 20, 21, 22, 23, 24, 51, 52, 53, 54, 55, 56:
		goto D
	}
A:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+uint32(_consts[65]))))
	aE = cZ & 15
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if R == 0 {
		C = aE
		H = h
		goto h
	}
	if uint32((R-48)&255) < 10 {
		goto aM
	}
	bv = 0
	switch R&255 - 46 {
	case 0:
		l = bv
		n = e
		p = h
		goto e
	default:
		c = bv
		goto b
	case 12:
		x = aE
		y = e + 2
		z = h
		goto i
	case 19, 20, 21, 22, 23, 24, 51, 52, 53, 54, 55, 56:
	}
aM:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[65]))))
	aF = c0&15 | aE<<4
	S = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if S == 0 {
		C = aF
		H = h
		goto h
	}
	if uint32((S-48)&255) < 10 {
		goto aN
	}
	bw = 0
	switch S&255 - 46 {
	case 0:
		l = bw
		n = e
		p = h
		goto e
	default:
		c = bw
		goto b
	case 12:
		x = aF
		y = e + 3
		z = h
		goto i
	case 19, 20, 21, 22, 23, 24, 51, 52, 53, 54, 55, 56:
	}
aN:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[65]))))
	aG = c1&15 | aF<<4
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if T == 0 {
		C = aG
		H = h
		goto h
	}
	if uint32((T-48)&255) < 10 {
		goto aO
	}
	bx = 0
	switch T&255 - 46 {
	case 0:
		l = bx
		n = e
		p = h
		goto e
	default:
		c = bx
		goto b
	case 12:
		x = aG
		y = e + 4
		z = h
		goto i
	case 19, 20, 21, 22, 23, 24, 51, 52, 53, 54, 55, 56:
	}
aO:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[65]))))
	by = c2&15 | aG<<4
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aH == 0 {
		C = by
		H = h
		goto h
	}
	aI = 0
	if uint32((aH-48)&255) < 10 {
		c = aI
		goto b
	}
	bz = aH & 255
	if bz == 58 {
		goto aP
	}
	if bz == 46 {
		l = aI
		n = e
		p = h
		goto e
	}
	c = aI
	goto b
aP:
	x = by
	y = e + 5
	z = h
	goto i
D:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[65]))))
	aJ = c3 & 15
	V = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if V == 0 {
		ag = aJ
		goto l
	}
	if uint32((V-48)&255) < 10 {
		goto E
	}
	switch V&255 - 46 {
	case 0:
		l = i
		n = F
		p = k
		goto e
	default:
		c = i
		goto b
	case 12:
		goto aQ
	case 19, 20, 21, 22, 23, 24, 51, 52, 53, 54, 55, 56:
		goto E
	}
m:
	x = Y
	y = Z
	z = k
	goto i
aQ:
	Y = aJ
	Z = e + 3
	goto m
E:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[65]))))
	aK = c4&15 | aJ<<4
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if W == 0 {
		ag = aK
		goto l
	}
	if uint32((W-48)&255) < 10 {
		goto aR
	}
	switch W&255 - 46 {
	case 0:
		l = i
		n = F
		p = k
		goto e
	default:
		c = i
		goto b
	case 12:
		goto aS
	case 19, 20, 21, 22, 23, 24, 51, 52, 53, 54, 55, 56:
	}
aR:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[65]))))
	aL = c5&15 | aK<<4
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if X == 0 {
		ag = aL
		goto l
	}
	if uint32((X-48)&255) < 10 {
		goto F
	}
	switch X&255 - 46 {
	case 0:
		l = i
		n = F
		p = k
		goto e
	default:
		c = i
		goto b
	case 12:
		goto aT
	case 19, 20, 21, 22, 23, 24, 51, 52, 53, 54, 55, 56:
		goto F
	}
aS:
	Y = aK
	Z = e + 4
	goto m
F:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[65]))))
	bA = c6&15 | aL<<4
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if aM == 0 {
		ag = bA
		goto l
	}
	if uint32((aM-48)&255) < 10 {
		c = i
		goto b
	}
	bB = aM & 255
	if bB != 58 {
		goto aL
	}
	Y = bA
	Z = e + 6
	goto m
aT:
	Y = aL
	Z = e + 5
	goto m
aK:
	ac = 0
	bG = bF & 255
	if aa&base.B2i32(bG == ac) != 0 {
		r = ac
		goto f
	}
	ad = ab + bG*10 - 48
	if 255 < uint32(ad) {
		r = ac
		goto f
	}
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(ad)
	if aa != 0 {
		aQ = ad
		af = A
		aR = B
		aS = 1
		goto C
	}
	if 3 < A {
		r = ac
		goto f
	}
	bH = 1
	aQ = ad
	af = A + bH
	aR = B
	aS = bH
	goto C
aH:
	if u == 16 {
		goto g
	}
	aT = u + g - D
	if aT <= 0 {
		goto j
	}
	bJ = aT & 3
	aU = u + g
	if uint32(D-aU) <= 4294967292 {
		goto aU
	}
	aW = 1
aV:
	aX = g - aW + 16
	bP = bJ
	al = aU - aW
aW:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	*(*uint8)(unsafe.Add(a, uint32(aX))) = uint8(df)
	dg = 0
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(dg)
	aY = 1
	bQ = bP - aY
	if bQ != 0 {
		aX = aX - aY
		bP = bQ
		al = al - aY
		goto aW
	}
	goto j
aU:
	ah = -1
aX:
	ai = ah + g
	aj = ah + (aU - 4)
	bK = 4
	bL = aj + bK
	db = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	*(*uint8)(unsafe.Add(a, uint32(ai+16))) = uint8(db)
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(bL))) = uint8(ak)
	bM = aj + 3
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	*(*uint8)(unsafe.Add(a, uint32(ai+15))) = uint8(dc)
	*(*uint8)(unsafe.Add(a, uint32(bM))) = uint8(ak)
	bN = aj + 2
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	*(*uint8)(unsafe.Add(a, uint32(ai+14))) = uint8(dd)
	*(*uint8)(unsafe.Add(a, uint32(bN))) = uint8(ak)
	bO = aj + 1
	de = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	*(*uint8)(unsafe.Add(a, uint32(ai+13))) = uint8(de)
	*(*uint8)(unsafe.Add(a, uint32(bO))) = uint8(ak)
	aV = ah - bK
	if aT&2147483644+aV != -1 {
		ah = aV
		goto aX
	}
	if bJ == 0 {
		goto j
	}
	aW = 0 - aV
	goto aV
I:
	di = int32(*(*uint8)(unsafe.Add(a, uint32(a0+aZ-1))))
	bR = a0 - base.B2i32(di == 46)
	if 65534 < uint32(bR) {
		goto t
	}
	I = bR
	goto J
K:
	cP = 27
	goto z
P:
	dz = Fn22103(m, b+176, 9012840)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	J = dz
	goto o
O:
	dx = Fn22103(m, b+176, 9126490)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	J = dx
	goto o
N:
	dv = Fn22103(m, b+176, 9065771)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	J = dv
	goto o
Q:
	bY = Fn22103(m, b+176, 9060260)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	if bY != 0 {
		d = bY
		goto c
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+78)))
	a7 = dE
	goto R
S:
	bZ = Fn22103(m, b+176, 9019172)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	if bZ != 0 {
		d = bZ
		goto c
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+78)))
	a8 = dG
	goto T
U:
	b0 = Fn22103(m, b+176, 9037068)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	if b0 != 0 {
		d = b0
		goto c
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+78)))
	b1 = dI
	goto V
W:
	b3 = 1
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = int32(uint32(b7) >> 16)
	b8 = Fn22104(m, b+176, 8431274, b+112)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	if b8 != 0 {
		d = b8
		goto c
	}
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b9
	ca = Fn22104(m, b+176, 8422191, b+96)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	if ca != 0 {
		d = ca
		goto c
	}
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cb
	cc = Fn22104(m, b+176, 8562413, b+80)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	if cc != 0 {
		d = cc
		goto c
	}
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cd
	ce = Fn22104(m, b+176, 8562433, b - -64)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	if ce != 0 {
		d = ce
		goto c
	}
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cf
	cg = Fn22104(m, b+176, 8562402, b+48)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	if cg != 0 {
		d = cg
		goto c
	}
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ch
	ci = Fn22104(m, b+176, 8562390, b+32)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	if ci != 0 {
		d = ci
		goto c
	}
	goto aj
ak:
	co = Fn22086(m, b+176, 8991217, cn)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	if co != 0 {
		d = co
		goto c
	}
	goto al
am:
	cs = Fn22086(m, b+176, 8991197, cr)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	if cs != 0 {
		d = cs
		goto c
	}
	goto an
aY:
	*(*int32)(unsafe.Add(a, uint32(f)+84)) = bb
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = 9021288
	ed = Fn22104(m, q, 8562372, f+80)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	Fn27978(m, bb)
	a = m.M
	bc = ed
	goto aq
ao:
	bb = Fn27764(m, ap)
	a = m.M
	if bb != 0 {
		goto aY
	}
	ea = 1
	*(*uint8)(unsafe.Add(a, uint32(cu))) = uint8(ea)
	goto ap
aZ:
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = bd
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = 9011550
	ei = Fn22104(m, q, 8562372, f+48)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	Fn27978(m, bd)
	a = m.M
	be = ei
	goto at
ar:
	bd = Fn27764(m, aq)
	a = m.M
	if bd != 0 {
		goto aZ
	}
	ef = 1
	*(*uint8)(unsafe.Add(a, uint32(cu))) = uint8(ef)
	goto as
r:
	bh = 0
	cG = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	if cG == bh {
		j = bh
		goto d
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(cG))))
	if ew == 0 {
		j = bh
		goto d
	}
	cH = Fn22103(m, q, 9225498)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	if cH != 0 {
		j = cH
		goto d
	}
	bi = 0
a0:
	ey = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(ey+bi))))
	if cI == 0 {
		goto a1
	}
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(cI)+uint32(_consts[63]))))
	*(*uint8)(unsafe.Add(a, uint32(f)+96)) = uint8(ez)
	cJ = 1
	cK = Fn22102(m, q, f+96, cJ)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	if cK == 0 {
		bi = bi + cJ
		goto a0
	}
	j = cK
	goto d
a1:
	j = 0
	goto d
aw:
	cN = 9084602
	goto ax
}
func Fn22415(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, bv, c, bw, s, bx, b, by, Q, bz, bA, bB, bC, bD, bE, t int32
	var bF, bG, bH, u, bI, bJ, bK, bL, i, R, S, T, U, v, f, w int32
	var bM, bN, V, bO, W, bP, X, bQ, bR, x, Y, Z, bS, bT, bU, bV int32
	var aa, j, ab, k, y, ac, ad, bW, bX, ae, af, ag, bY, bZ, b0, ah int32
	var ai, b1, b2, aj, ak, al, b3, b4, am, an, ao, b5, b6, b7, ap, aq int32
	var b8, b9, ar, as, at, au, av, aw, z, ax, ca, cb, A, ay, cc, az int32
	var cd, aA, ce, aB, aC, cf, cg, ch, ci, aD, aE, l, B, aF, C, aG int32
	var aH, aI, aJ, aK, D, E, F, g, n, G, d, h, o, H, aL, I int32
	var J, aM, cj, ck, aN, cl, cm, aO, cn, aP, aQ, aR, aS, K, aT, aU int32
	var co, aV, cp, cq, L, aW, aX, cr, cs, ct, cu, aY, p, aZ, q, N int32
	var a0, a1, cv, cw, a2, a3, a4, cx, cy, cz, a5, a6, cA, cB, a7, a8 int32
	var a9, cC, cD, ba, bb, bc, cE, cF, cG, bd, be, cH, cI, bf, bg, bh int32
	var bi, bj, bk, cJ, r, O, bl, cK, cL, P, bm, cM, bn, cN, bo, cO int32
	var bp, bq, cP, cQ, cR, cS, cT, br, cU, cV, bs, bt, cW, bu int32
	var cX, cY, cZ, c0, c1, c2 int64
	e = 0
	bv = m.G0
	c = bv - 304
	m.G0 = c
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	by = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	cX = *(*int64)(unsafe.Add(a, uint32(by)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cX
	Q = bx - s + 1
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if bA == e {
		t = s
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bB != 0 {
		t = s
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn22422(m, b, bC)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	t = bE
b:
	bF = *(*int32)(unsafe.Add(a, uint32(l1)))
	bG = *(*int32)(unsafe.Add(a, uint32(b)+20))
	m.T0[bG].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, bF, t<<2+23881648, Q, bw, c+16, c+8)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if u|bI == 0 {
		i = u
		goto c
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bJ == 0 {
		i = u
		goto c
	}
	Fn22424(m, b)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = bL
c:
	R = bz + 2
	if i == 0 {
		goto k
	}
	S = b + 92
	T = b + 108
	U = c + 16
	v = i
l:
	f = base.I32_ctz(v)
	w = U + f<<1
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(w)+128)))
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	if 16 <= uint32(f) {
		goto m
	}
	aw = f
n:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+uint32(_consts[66]))))
	if R < z {
		goto o
	}
p:
	A = aw<<4 + z
	ay = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if cc != 0 {
		goto q
	}
	aB = 2
	aC = *(*int32)(unsafe.Add(a, uint32(S+ay<<(uint(aB)%32))))
	cf = *(*int32)(unsafe.Add(a, uint32(aC+A<<(uint(aB)%32))))
	cg = int32(*(*int8)(unsafe.Add(a, uint32(A+aC)+1024)))
	Fn22423(m, b, cf, cg)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
r:
	Fn22423(m, b, bM, z)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	aD = w + 2
	aE = int32(uint32(int32(uint32(v)>>(uint(f)%32))) >> 1)
	if aE != 0 {
		U = aD
		v = aE
		goto l
	}
	l = aD
s:
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if B == 0 {
		goto t
	}
	aF = base.I32_ctz(B)
	C = 1
	aG = aF + (c-l+80)>>(uint(C)%32)
	aH = aG
	aI = l + aG<<(uint(C)%32)
	aJ = int32(uint32(B) >> (uint(aF) % 32))
	aK = C
u:
	E = l
	g = aK
	G = e
	h = aH
	H = aI
	I = aJ
	D = E
	F = g
	n = G
	d = h
	o = H
	aL = I
d:
	if F == 0 {
		goto v
	}
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(o)+128)))
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if d < 16 {
		r = d
		goto e
	}
	aN = b + 108
	cl = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if cl == 0 {
		goto w
	}
	cm = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+cm<<2)))
	cn = *(*int32)(unsafe.Add(a, uint32(aO)+960))
	aP = d - 31
	if uint32(aP) <= uint32(d) {
		goto x
	}
	aQ = 0
y:
	aR = aQ + 15
	*(*int32)(unsafe.Add(a, uint32(aO)+960)) = cn + int32(uint32(aR)>>4) + 1
	r = d - aR&2147483632 - 16
e:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(ck)+uint32(_consts[66]))))
	if R < O {
		goto z
	}
A:
	P = r<<4 + O
	bm = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cM = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if cM != 0 {
		goto B
	}
	bp = 2
	bq = *(*int32)(unsafe.Add(a, uint32(b+bm<<(uint(bp)%32)+92)))
	cP = *(*int32)(unsafe.Add(a, uint32(bq+P<<(uint(bp)%32))))
	cQ = int32(*(*int8)(unsafe.Add(a, uint32(P+bq+1024))))
	Fn22423(m, b, cP, cQ)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
C:
	Fn22423(m, b, cj, O)
	a = m.M
	cS = m.ExcPending
	if cS == 0 {
		E = o + 2
		g = 0
		G = int32(uint32(aL) >> 1)
		h = r
		D = E
		F = g
		n = G
		d = h
		goto d
	}
a:
	return 0
k:
	l = c + 16
	goto s
m:
	V = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bO != 0 {
		goto D
	}
	X = *(*int32)(unsafe.Add(a, uint32(S+V<<2)))
	bQ = *(*int32)(unsafe.Add(a, uint32(X)+960))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+44))
	x = int32(*(*int8)(unsafe.Add(a, uint32(X)+1264)))
	if x == 0 {
		goto E
	}
F:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aa = -1
	j = x + bR
	ab = int32(int64(bV) | int64(bQ&int32(int64(aa<<(uint(x)%32))^int64(aa))<<(uint(24-j)%32)))
	if 8 <= j {
		goto G
	}
	au = ab
	av = j
H:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = au
f:
	aw = f - 16
	goto n
D:
	W = *(*int32)(unsafe.Add(a, uint32(T+V<<2)))
	bP = *(*int32)(unsafe.Add(a, uint32(W)+960))
	*(*int32)(unsafe.Add(a, uint32(W)+960)) = bP + 1
	goto f
E:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Z)+20)) = 40
	bS = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.T0[bS].(func(*base.Module, int32))(m, Y)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bU != 0 {
		goto f
	}
	goto F
G:
	k = ab
	y = j
I:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ad = 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac + ad
	bW = int32(uint32(k) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(bW)
	bX = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ae = bX - ad
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae
	if ae == 0 {
		goto J
	}
K:
	aj = 16711680
	if k&aj != aj {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+32))
	al = 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ak + al
	b3 = 0
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(b3)
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	am = b4 - al
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = am
	if am != 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+24))
	b5 = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	b6 = m.T0[b5].(func(*base.Module, int32) int32)(m, an)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if b6 == 0 {
		goto L
	}
M:
	cZ = *(*int64)(unsafe.Add(a, uint32(ao)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cZ
g:
	ar = 8
	as = y - ar
	at = k << (uint(ar) % 32)
	if 15 < y {
		k = at
		y = as
		goto I
	}
	au = at
	av = as
	goto H
J:
	af = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+24))
	bY = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	bZ = m.T0[bY].(func(*base.Module, int32) int32)(m, af)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if bZ == 0 {
		goto N
	}
O:
	cY = *(*int64)(unsafe.Add(a, uint32(ag)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cY
	goto K
N:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ai)+20)) = 24
	b1 = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.T0[b1].(func(*base.Module, int32))(m, ah)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto O
L:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq)+20)) = 24
	b8 = *(*int32)(unsafe.Add(a, uint32(aq)))
	m.T0[b8].(func(*base.Module, int32))(m, ap)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto M
o:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ax)+20)) = 6
	ca = *(*int32)(unsafe.Add(a, uint32(ax)))
	m.T0[ca].(func(*base.Module, int32))(m, l0)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto p
q:
	az = 2
	cd = *(*int32)(unsafe.Add(a, uint32(T+ay<<(uint(az)%32))))
	aA = cd + A<<(uint(az)%32)
	ce = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = ce + 1
	goto r
t:
	aH = e
	aI = e
	aJ = e
	aK = 0
	goto u
P:
	if uint32(c+16+Q<<1) <= uint32(D) {
		goto h
	}
	cT = *(*int32)(unsafe.Add(a, uint32(b)+72))
	br = cT + 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = br
	if br != 32767 {
		goto h
	}
	Fn22424(m, b)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
h:
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(cV))) = c2
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if bs != 0 {
		goto Q
	}
R:
	m.G0 = c + 304
	return 1
v:
	if n == 0 {
		goto P
	}
	J = base.I32_ctz(n)
	aM = 1
	g = aM
	h = J
	H = D + J<<(uint(aM)%32)
	I = int32(uint32(n) >> (uint(J) % 32))
	F = g
	d = h
	o = H
	aL = I
	goto d
w:
	aS = 0
	K = d
S:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aS != 0 {
		goto T
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b+92+aT<<2)))
	cp = *(*int32)(unsafe.Add(a, uint32(aV)+960))
	cq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	L = int32(*(*int8)(unsafe.Add(a, uint32(aV)+1264)))
	if L == 0 {
		goto U
	}
V:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aY = -1
	p = L + cq
	aZ = int32(int64(cu) | int64(cp&int32(int64(aY<<(uint(L)%32))^int64(aY))<<(uint(24-p)%32)))
	if 8 <= p {
		goto W
	}
	bi = aZ
	bj = p
X:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bi
i:
	bk = K - 16
	if 31 < K {
		goto Y
	}
	r = bk
	goto e
x:
	aQ = aP
	goto y
T:
	aU = *(*int32)(unsafe.Add(a, uint32(aN+aT<<2)))
	co = *(*int32)(unsafe.Add(a, uint32(aU)+960))
	*(*int32)(unsafe.Add(a, uint32(aU)+960)) = co + 1
	goto i
U:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX)+20)) = 40
	cr = *(*int32)(unsafe.Add(a, uint32(aX)))
	m.T0[cr].(func(*base.Module, int32))(m, aW)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ct != 0 {
		goto i
	}
	goto V
W:
	q = aZ
	N = p
Z:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	a1 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a0 + a1
	cv = int32(uint32(q) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(a0))) = uint8(cv)
	cw = *(*int32)(unsafe.Add(a, uint32(b)+36))
	a2 = cw - a1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a2
	if a2 == 0 {
		goto aa
	}
ab:
	a7 = 16711680
	if q&a7 != a7 {
		goto j
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	a9 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a8 + a9
	cC = 0
	*(*uint8)(unsafe.Add(a, uint32(a8))) = uint8(cC)
	cD = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ba = cD - a9
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ba
	if ba != 0 {
		goto j
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+24))
	cE = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	cF = m.T0[cE].(func(*base.Module, int32) int32)(m, bb)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if cF == 0 {
		goto ac
	}
ad:
	c1 = *(*int64)(unsafe.Add(a, uint32(bc)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c1
j:
	bf = 8
	bg = N - bf
	bh = q << (uint(bf) % 32)
	if 15 < N {
		q = bh
		N = bg
		goto Z
	}
	bi = bh
	bj = bg
	goto X
aa:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+24))
	cx = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	cy = m.T0[cx].(func(*base.Module, int32) int32)(m, a3)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if cy == 0 {
		goto ae
	}
af:
	c0 = *(*int64)(unsafe.Add(a, uint32(a4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c0
	goto ab
ae:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6)+20)) = 24
	cA = *(*int32)(unsafe.Add(a, uint32(a6)))
	m.T0[cA].(func(*base.Module, int32))(m, a5)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto af
ac:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+48))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be)+20)) = 24
	cH = *(*int32)(unsafe.Add(a, uint32(be)))
	m.T0[cH].(func(*base.Module, int32))(m, bd)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto ad
Y:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aS = cJ
	K = bk
	goto S
z:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bl)+20)) = 6
	cK = *(*int32)(unsafe.Add(a, uint32(bl)))
	m.T0[cK].(func(*base.Module, int32))(m, l0)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	goto A
B:
	bn = 2
	cN = *(*int32)(unsafe.Add(a, uint32(b+bm<<(uint(bn)%32)+108)))
	bo = cN + P<<(uint(bn)%32)
	cO = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = cO + 1
	goto C
Q:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bt != 0 {
		goto ag
	}
	cW = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = (cW + 1) & 7
	bu = bs
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bu - 1
	goto R
ag:
	bu = bt
	goto ah
}
func Fn23140(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var R, bm, b, bn, bo, S, bp, G, H, T, f, U, bq, c, br, V int32
	var k, W, X, Y, e, I, bs, u, J, bt, Z, aa, l, ab, ac, v int32
	var K, ad, bu, ae, bv, af, ag, w, ah, q, ai, aj, ak, al, bw, L int32
	var n, am, an, bx, o, r, ao, ap, by, bz, aq, ar, as, at, bA, bB int32
	var au, av, bC, aw, bD, bE, bF, ax, bG, bH, s, t, ay, h, x, az int32
	var bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX int32
	var bY, bZ, aA, b0, b1, b2, b3, b4, b5, b6, b7, b8, i, y, aB, b9 int32
	var ca, cb, cc, d, cd, aC, ce, aD, cf, aE, cg, aF, ch, aG, ci, aH int32
	var cj, aI, ck, aJ, cl, aK, cm, aL, cn, aM, co, aN, cp, aO, cq, aP int32
	var cr, aQ, cs, aR, aS, aT, ct, cu, cv, cw, z, cx, aU, aV, cy, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, g, A, a4, a5, cz, cA, cB, cC, a6 int32
	var a7, a8, a9, cD, cE, B, cF, p, cG, cH, cI, N, cJ, C, ba, bb int32
	var cK, cL, bc, bd, be, bf, D, cM, cN, bg, O, bh, cO, bi, cP, P int32
	var cQ, cR, Q, cS, cT, cU, cV, j, E, bj, cW, cX, cY, cZ, F, bk int32
	var bl, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = by, bA, bD, bG, bM, b5, b7, cH, cM, cQ, cU, c4, c6, c8, da, dc
	R = 0
	bm = m.G0
	b = bm - 464
	m.G0 = b
	bn = *(*int32)(unsafe.Add(a, uint32(l3)))
	if R < bn {
		goto r
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[67])))
	if 0 < S {
		goto s
	}
	G = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+268)) = uint16(G)
	H = 24307284
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = H
	*(*uint16)(unsafe.Add(a, uint32(b)+204)) = uint16(G)
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = H
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = T
	f = b + 132
	U = b + 196
	bq = m.G0
	c = bq - 80
	m.G0 = c
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(G)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = H
	br = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	V = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if V < T {
		goto t
	}
	k = V >> 5
u:
	if 0 < k {
		goto v
	}
w:
	h = c + 12
	*(*int32)(unsafe.Add(a, uint32(f))) = 24307284
	x = int32(*(*int16)(unsafe.Add(a, uint32(h)+4)))
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(x)
	if x&2 != 0 {
		goto x
	}
	bI = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bJ
	if x < 0 {
		goto y
	}
z:
	bL = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(bL)
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = 0
d:
	bM = Fn26647(m, c+12)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	m.G0 = c + 80
	bO = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bO {
		goto A
	}
	bQ = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+204)) = uint16(bQ)
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 23894060
	base.MemoryFill(m, b+396, int32(0), int32(65))
	Fn23133(m, bR, b+132, bS, b+328)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	bW = Fn23141(m, l1, bU, -1, bV, l3, b+128)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bY {
		goto B
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	b0 = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if b0 != 0 {
		goto i
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	if b1 != 0 {
		goto i
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn23142(m, b+328, l1, bW, b2, b3)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = Fn26655(m, b+200, b+328)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = Fn26647(m, b+328)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	i = b + 200
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24307284
	y = int32(*(*int16)(unsafe.Add(a, uint32(i)+4)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(y)
	if y&2 != 0 {
		goto C
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ca
	if y < 0 {
		goto D
	}
E:
	cc = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(cc)
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = 0
b:
	c8 = Fn26647(m, b+132)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	da = Fn26647(m, b+200)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	dc = Fn26647(m, b+264)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
j:
	m.G0 = b + 464
	return
r:
	bo = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(bo)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24307284
	goto j
s:
	bp = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(bp)
	*(*int32)(unsafe.Add(a, uint32(l3))) = S
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24307284
	goto j
t:
	k = br
	goto u
v:
	W = 1
	X = k - W
	Y = l2 + 6
	e = 0
	I = R
F:
	bs = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	u = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if u < 0 {
		goto G
	}
	J = u >> 5
H:
	if uint32(J) <= uint32(e) {
		l = 65535
		goto k
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if u&2 != 0 {
		goto I
	}
	Z = bt
J:
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(e<<1+Z))))
	if aa != 39 {
		l = aa
		goto k
	}
	s = e
	t = base.B2i32(I&255 == 0)
e:
	ay = s + 1
	if ay < k {
		e = ay
		I = t
		goto F
	}
	goto w
k:
	if I&255 != 0 {
		s = e
		t = 1
		goto e
	}
	switch l - 67 {
	case 0:
		goto K
	case 1, 2, 3, 4, 5, 6:
		goto l
	case 7:
		goto L
	default:
	}
	if l != 106 {
		goto l
	}
K:
	ab = 1
	if k <= e+ab {
		goto M
	}
	ac = 2
	v = 0
	K = e<<1 + ac
N:
	ad = e + v
	if uint32(ad+1) < uint32(J) {
		goto O
	}
	af = 65535
P:
	if af&65535 != l {
		w = v
		ah = ad
		goto Q
	}
	ag = v + 1
	if e+(W-k)+ag != 0 {
		v = ag
		K = K + 2
		goto N
	}
	w = X - e
	ah = X
Q:
	q = 1
	if uint32(w) <= uint32(q) {
		goto R
	}
	ai = int32(uint32(w)>>(uint(q)%32)) + 3
S:
	aj = ah
	ak = w&q + q
	al = ai
T:
	if l == 106 {
		goto U
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[68])))
	switch L + 1 {
	case 0:
		goto V
	default:
	case 2, 9, 10:
		n = 72
		goto m
	case 3, 7, 8:
		goto W
	case 4:
		an = 107
		goto X
	}
	n = 104
m:
	if 9 < uint32(L) {
		goto Y
	}
	am = int32(1) << (uint(L) % 32)
	if am&336 != 0 {
		goto Z
	}
	if am&672 != 0 {
		o = n
		r = 66
		goto f
	}
	an = n
X:
	o = an
	r = 97
f:
	ao = o & 65535
	if ao == 72 {
		goto n
	}
	if ao == 107 {
		goto n
	}
	ap = al + 1
aa:
	*(*uint16)(unsafe.Add(a, uint32(c)+78)) = uint16(r)
	by = Fn26628(m, c+12, c+78, 0, 1)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	aq = 1
	ar = ap - aq
	if uint32(aq) < uint32(ar) {
		ap = ar
		goto aa
	}
n:
	as = ak + 1
ab:
	*(*uint16)(unsafe.Add(a, uint32(c)+78)) = uint16(o)
	at = 0
	bA = Fn26628(m, c+12, c+78, at, 1)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	au = 1
	av = as - au
	if uint32(au) < uint32(av) {
		as = av
		goto ab
	}
	s = aj
	t = at
	goto e
G:
	J = bs
	goto H
I:
	Z = Y
	goto J
l:
	*(*uint16)(unsafe.Add(a, uint32(c)+78)) = uint16(l)
	ax = 0
	bG = Fn26628(m, c+12, c+78, ax, 1)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	s = e
	t = ax
	goto e
L:
	bC = 72
	*(*uint16)(unsafe.Add(a, uint32(c)+78)) = uint16(bC)
	aw = 0
	bD = Fn26628(m, c+12, c+78, aw, 1)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = bF | 2
	s = e
	t = aw
	goto e
M:
	aj = e
	ak = ab
	al = 1
	goto T
O:
	bu = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if u&ac != 0 {
		goto ac
	}
	ae = bu
ad:
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(ae+K))))
	af = bv
	goto P
ac:
	ae = Y
	goto ad
R:
	ai = q
	goto S
U:
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+uint32(_consts[69]))))
	o = bw
	r = 97
	goto f
Z:
	o = n
	r = 98
	goto f
V:
	bx = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(bx)
	*(*int32)(unsafe.Add(a, uint32(l3))) = 3
	*(*int32)(unsafe.Add(a, uint32(f))) = 24307284
	goto d
W:
	n = 75
	goto m
Y:
	o = n
	r = 97
	goto f
a:
	return
x:
	if f == h {
		goto d
	}
	az = x >> 5 << 1
	if az == 0 {
		goto d
	}
	base.MemoryCopy(m, b+138, c+18, az)
	goto d
y:
	bK = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bK
	goto z
A:
	bP = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(bP)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24307284
	goto b
B:
	bZ = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(bZ)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24307284
	goto b
i:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	cd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aC = 0
	ce = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ce != 0 {
		goto ae
	}
	aD = aC
af:
	cf = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if cf != 0 {
		goto ag
	}
	aE = 0
ah:
	cg = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if cg != 0 {
		goto ai
	}
	aF = 0
aj:
	ch = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if ch != 0 {
		goto ak
	}
	aG = 0
al:
	ci = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if ci != 0 {
		goto am
	}
	aH = 0
an:
	cj = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if cj != 0 {
		goto ao
	}
	aI = 0
ap:
	ck = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if ck != 0 {
		goto aq
	}
	aJ = 0
ar:
	cl = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if cl != 0 {
		goto as
	}
	aK = 0
at:
	cm = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if cm != 0 {
		goto au
	}
	aL = 0
av:
	cn = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if cn != 0 {
		goto aw
	}
	aM = 0
ax:
	co = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if co != 0 {
		goto ay
	}
	aN = 0
az:
	cp = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if cp != 0 {
		goto aA
	}
	aO = 0
aB:
	cq = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if cq != 0 {
		goto aC
	}
	aP = 0
aD:
	cr = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if cr != 0 {
		goto aE
	}
	aQ = 0
aF:
	cs = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if cs != 0 {
		goto aG
	}
	aR = 0
aH:
	aS = base.B2i32(cd != aC) | aD | aE | aF | aG | aH | aI | aJ | aK | aL | aM | aN | aO | aP | aQ | aR
	aT = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn23143(m, b - -64, l1, aS&1023, aT, l3)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	Fn23143(m, b, l1, aS&64512, aT, l3)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < cv {
		goto aI
	}
	z = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	cx = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aU = int32(*(*int16)(unsafe.Add(a, uint32(b)+68)))
	if aU < 0 {
		goto aJ
	}
	aV = aU >> 5
aK:
	if aV != 0 {
		goto aL
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aX = z >> 5
	if z < 0 {
		goto aM
	}
	aY = aX
aN:
	if aY != 0 {
		goto aO
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+204)))
	if aZ&1 != 0 {
		goto aP
	}
	a0 = aZ & 30
aQ:
	*(*uint16)(unsafe.Add(a, uint32(b)+204)) = uint16(a0)
	a1 = aW
	a2 = aX
aR:
	if z < 0 {
		goto aS
	}
	a3 = a2
aT:
	if a3 == 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+204)))
	if a6&1 != 0 {
		goto aV
	}
	a7 = a6 & 30
aW:
	*(*uint16)(unsafe.Add(a, uint32(b)+204)) = uint16(a7)
	a8 = 3
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+123)))
	switch cD - a8 {
	case 0:
		goto aX
	case 1:
		goto aY
	default:
		B = a8
	}
o:
	cF = m.G0
	p = cF - 16
	m.G0 = p
	cG = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	if cG == 0 {
		goto aZ
	}
a0:
	bi = 25703044
	cP = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < cP {
		P = bi
		goto p
	}
	if 4 <= uint32(B) {
		goto a1
	}
	P = l1 + B<<6 + 4152
p:
	m.G0 = p + 16
	cQ = Fn26653(m, b+264, P)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	Q = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+336)) = uint16(Q)
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = 24307284
	Fn25954(m, b+328, b+264, Q, Q, l3)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	Fn25957(m, b+328, b, b - -64, b+200, l3)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	cU = Fn25953(m, b+328)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	j = b + 200
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24307284
	E = int32(*(*int16)(unsafe.Add(a, uint32(j)+4)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(E)
	if E&2 != 0 {
		goto a2
	}
	cW = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cX
	if E < 0 {
		goto a3
	}
a4:
	cZ = 1
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(cZ)
	*(*int64)(unsafe.Add(a, uint32(j)+12)) = 0
c:
	c4 = Fn26647(m, b)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	c6 = Fn26647(m, b - -64)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	goto b
C:
	if l0 == i {
		goto b
	}
	aB = y >> 5 << 1
	if aB == 0 {
		goto b
	}
	base.MemoryCopy(m, l0+6, b+206, aB)
	goto b
D:
	cb = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cb
	goto E
ae:
	aD = 2
	goto af
ag:
	aE = 4
	goto ah
ai:
	aF = 8
	goto aj
ak:
	aG = 16
	goto al
am:
	aH = 32
	goto an
ao:
	aI = 64
	goto ap
aq:
	aJ = 128
	goto ar
as:
	aK = 256
	goto at
au:
	aL = 512
	goto av
aw:
	aM = 1024
	goto ax
ay:
	aN = 2048
	goto az
aA:
	aO = 4096
	goto aB
aC:
	aP = 8192
	goto aD
aE:
	aQ = 16384
	goto aF
aG:
	aR = 32768
	goto aH
aI:
	cw = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(cw)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24307284
	goto c
aO:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24307284
	F = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(F)
	if F&2 != 0 {
		goto a5
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c1
	if F < 0 {
		goto a6
	}
a7:
	c3 = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(c3)
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
g:
	goto c
aJ:
	aV = cx
	goto aK
aL:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a1 = cy
	a2 = z >> 5
	goto aR
aM:
	aY = aW
	goto aN
aP:
	a0 = 2
	goto aQ
aS:
	a3 = a1
	goto aT
aU:
	g = b - -64
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24307284
	A = int32(*(*int16)(unsafe.Add(a, uint32(g)+4)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(A)
	if A&2 != 0 {
		goto a8
	}
	cz = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cA
	if A < 0 {
		goto a9
	}
ba:
	cC = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(cC)
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = 0
h:
	goto c
a8:
	if l0 == g {
		goto h
	}
	a4 = A >> 5 << 1
	if a4 == 0 {
		goto h
	}
	a5 = 6
	base.MemoryCopy(m, l0+a5, g+a5, a4)
	goto h
a9:
	cB = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cB
	goto ba
aV:
	a7 = 2
	goto aW
aX:
	B = 2
	goto o
aY:
	cE = int32(*(*int8)(unsafe.Add(a, uint32(a9)+126)))
	B = base.B2i32(cE <= 0)
	goto o
aZ:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 23892562
	cH = 25703044
	cI = 8
	*(*uint16)(unsafe.Add(a, _consts[71])) = uint16(cI)
	*(*int32)(unsafe.Add(a, _consts[72])) = 24307284
	N = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if N == 0 {
		goto bb
	}
	C = Fn26892(m, N)
	a = m.M
	ba = int32(*(*uint16)(unsafe.Add(a, _consts[71])))
	if C <= 1023 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, _consts[73])) = C
	bb = ba | -32
bd:
	*(*int32)(unsafe.Add(a, _consts[74])) = N
	*(*uint16)(unsafe.Add(a, _consts[71])) = uint16(bb)
	*(*int32)(unsafe.Add(a, _consts[75])) = C + 1
be:
	cK = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = cK
	cL = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	if cL != 0 {
		goto q
	}
	bc = *(*int32)(unsafe.Add(a, _consts[77]))
	if bc == 0 {
		goto bf
	}
	be = bc
bg:
	bf = *(*int32)(unsafe.Add(a, _consts[78]))
	if bf == 32 {
		goto bh
	}
	bg = be
	O = bf
bi:
	*(*int32)(unsafe.Add(a, _consts[78])) = O + 1
	bh = bg + O<<2
	*(*int32)(unsafe.Add(a, uint32(bh+132))) = 0
	*(*int32)(unsafe.Add(a, uint32(bh+4))) = 15814
q:
	cO = 1
	*(*uint8)(unsafe.Add(a, _consts[70])) = uint8(cO)
	goto a0
bb:
	cJ = 2
	*(*uint16)(unsafe.Add(a, _consts[71])) = uint16(cJ)
	goto be
bc:
	bb = ba&31 | C<<5
	goto bd
bf:
	bd = 25709212
	*(*int32)(unsafe.Add(a, _consts[77])) = bd
	be = bd
	goto bg
bh:
	D = Fn27979(m, 260, 1)
	a = m.M
	if D == 0 {
		goto q
	}
	cM = 25709200
	cN = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, uint32(D))) = cN
	*(*int32)(unsafe.Add(a, _consts[77])) = D
	bg = D
	O = 0
	goto bi
a1:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	P = bi
	goto p
a2:
	if l0 == j {
		goto c
	}
	bj = E >> 5 << 1
	if bj == 0 {
		goto c
	}
	base.MemoryCopy(m, l0+6, b+206, bj)
	goto c
a3:
	cY = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cY
	goto a4
a5:
	if l0 == b {
		goto g
	}
	bk = F >> 5 << 1
	if bk == 0 {
		goto g
	}
	bl = 6
	base.MemoryCopy(m, l0+bl, b+bl, bk)
	goto g
a6:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c2
	goto a7
}
func Fn23974(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, ck, c, L, cl, aZ, ac, a0, a1, b, ad, cm, a2, a3, cn, co int32
	var cp, cq, ae, a4, a5, af, f, i, o, e, j, g, l, N, E, cr int32
	var ag, a6, cs, a7, ah, ct, cu, O, a8, d, cv, a9, cw, cx, cy, P int32
	var cz, ba, cA, cB, bb, cC, cD, cE, Q, bc, bd, be, F, bf, ai, bg int32
	var cF, bh, aj, ak, R, cG, al, bi, cH, cI, am, cJ, bj, bk, bl, cK int32
	var cL, S, bm, an, bn, cM, bo, bp, cN, cO, cP, cQ, cR, bq, T, br int32
	var cS, cT, cU, bs, cV, cW, ao, bt, cX, bu, bv, cY, cZ, U, A, bw int32
	var c0, bx, c1, c2, by, c3, ap, bz, bA, bB, aq, c4, c5, c6, c7, bC int32
	var c8, c9, ar, da, bD, bE, db, dc, G, V, dd, de, df, dg, dh, di int32
	var bF, bG, bH, dj, dk, dl, dm, B, w, h, dn, do, dp, dq, dr, ds int32
	var dt, du, bI, bJ, bK, dv, dw, dx, dy, W, dz, as, bL, dA, dB, X int32
	var dC, Y, at, au, bM, dD, dE, dF, bN, bO, dG, bP, bQ, dH, dI, bR int32
	var bS, dJ, bT, av, bU, aw, ax, ay, az, aA, aB, dK, dL, p, x, q int32
	var r, s, t, u, v, bV, z, H, C, n, aC, I, aD, aE, bW, dM int32
	var dN, dO, Z, dP, bX, aF, bY, bZ, aG, dQ, aH, dR, dS, dT, dU, dV int32
	var dW, dX, dY, aI, aa, aJ, dZ, b0, aK, d0, b1, d1, aL, b2, aM, aN int32
	var aO, d2, d3, b3, b4, d4, aP, d5, y, b5, d6, d7, d8, aQ, b6, b7 int32
	var d9, aR, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, b8, el, em int32
	var aS, ab, b9, en, D, aT, aU, eo, J, ep, ca, cb, eq, aV, er, es int32
	var et, eu, ev, ew, ex, ey, aW, ez, eA, eB, eC, eD, eE, eF, eG, eH int32
	var eI, cc, eJ, eK, eL, eM, eN, eO, cd int32
	var K, eP, ce, cf, cg, ch, ci, cj, aX, aY int64
	_, _, _, _, _, _, _, _, _, _, _, _ = cY, db, dj, dl, dv, dx, dY, eh, eC, eJ, eL, eN
	k = 0
	ck = m.G0
	c = ck - 256
	m.G0 = c
	L = 1
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if cl != L {
		ac = L
		goto n
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l2)+68))
	if aZ&64 != 0 {
		ac = L
		goto n
	}
	ac = int32(uint32(aZ&128) >> 7)
n:
	if ac != 0 {
		goto I
	}
	a0 = L
J:
	if a0 != 0 {
		goto K
	}
	cd = k
L:
	m.G0 = c + 256
	return cd & 1
I:
	a0 = l3
	goto J
K:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = c + 192
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(ad)
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(ad)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = K
	*(*uint16)(unsafe.Add(a, uint32(b)+56)) = uint16(ad)
	*(*int32)(unsafe.Add(a, uint32(b))) = 23908372
	cm = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(cm)
	a2 = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+132)) = uint16(a2)
	a3 = 24307284
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = a3
	*(*uint16)(unsafe.Add(a, uint32(c)+68)) = uint16(a2)
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = a3
	Fn26629(m, c+128)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	Fn26629(m, c - -64)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if cp-cq <= 0 {
		goto M
	}
	a4 = l0 + 12
	a5 = l0 + 76
	af = -1
	f = af
	i = af
	o = af
	e = k
	j = k
	g = k
	l = k
N:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	cr = *(*int32)(unsafe.Add(a, uint32(E)+8))
	ag = int32(*(*int16)(unsafe.Add(a, uint32(E)+4)))
	if ag < 0 {
		goto O
	}
	a6 = ag >> 5
P:
	if uint32(a6) <= uint32(N) {
		O = 65535
		goto i
	}
	cs = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if ag&2 != 0 {
		goto Q
	}
	a7 = cs
R:
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(N<<1+a7))))
	if ah&64512 != 55296 {
		O = ah
		goto i
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ct <= N+1 {
		O = ah
		goto i
	}
	cu = Fn26664(m, E, N)
	a = m.M
	d = cu
S:
	if uint32(d) <= 55295 {
		goto T
	}
	if uint32(d) <= 65535 {
		goto U
	}
	if 1114111 < uint32(d) {
		P = 4756
		goto j
	}
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>10)&4194302)+uint32(_consts[79]))))
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&126+cx<<1)+uint32(_consts[80]))))
	P = d&31 + cy<<2
j:
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(P<<1)+uint32(_consts[80]))))
	if cz&31 == 9 {
		goto V
	}
W:
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if cF == 0 {
		goto X
	}
	bh = 0
	aj = bh
	ak = 8
	R = bh
Y:
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	al = cG + ak
	bi = al - 4
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(bi))))
	if uint32(cH) < 32 {
		S = R
		goto o
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	am = Fn24681(m, l1, al-8, cI)
	a = m.M
	cJ = *(*int32)(unsafe.Add(a, uint32(al)))
	bj = int32(*(*int16)(unsafe.Add(a, uint32(bi))))
	if bj < 0 {
		goto Z
	}
	bk = bj >> 5
aa:
	if am == bk {
		goto ab
	}
	bl = 1
	if R&bl != 0 {
		S = bl
		goto o
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = base.B2i32(cK-cL == am)
o:
	bm = aj + 1
	if bm != 10 {
		aj = bm
		ak = ak - -64
		R = S
		goto Y
	}
	T = S
p:
	br = 0
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+68)))
	if cS&1 == br {
		goto q
	}
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+80)))
	if uint32(cT) < 32 {
		goto q
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	bs = Fn24681(m, l1, a5, cU)
	a = m.M
	if T&1 == 0 {
		goto ac
	}
	ao = 1
ad:
	bt = 0
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	bu = int32(*(*int16)(unsafe.Add(a, uint32(l0)+80)))
	if bu < bt {
		goto ae
	}
	bv = bu >> 5
af:
	if bs != bv {
		U = ao
		A = bt
		goto r
	}
	cY = Fn26653(m, c - -64, a5)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	U = ao
	A = 1
r:
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(c)+132)))
	if bw&1 != 0 {
		goto ag
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	bx = Fn24681(m, l1, c+128, c0)
	a = m.M
	if U&1 == 0 {
		goto ah
	}
	by = 1
ai:
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+136))
	ap = int32(*(*int16)(unsafe.Add(a, uint32(c)+132)))
	if ap < 0 {
		goto aj
	}
	bz = ap >> 5
ak:
	bA = ap
	bB = base.B2i32(bx == bz)
	aq = by
al:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if c4 != 0 {
		goto d
	}
	if bA&1 == 0 {
		goto d
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+68)))
	if c5&1 == 0 {
		goto d
	}
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	if uint32(c6) < 32 {
		goto d
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	bC = Fn24681(m, l1, a4, c7)
	a = m.M
	if aq&1 == 0 {
		goto am
	}
	ar = 1
an:
	da = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bD = int32(*(*int16)(unsafe.Add(a, uint32(l0)+16)))
	if bD < 0 {
		goto ao
	}
	bE = bD >> 5
ap:
	if bC != bE {
		G = ar
		goto s
	}
	db = Fn26653(m, c+128, a4)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	B = 1
	w = A
	h = ar
e:
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if dn != 0 {
		goto f
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(c)+132)))
	if do&1 == 0 {
		goto f
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+68)))
	if dp&1 == 0 {
		goto f
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	dr = Fn26551(m, dq, d)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	if dr == 0 {
		goto f
	}
	dt = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(dt)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24307284
	if uint32(d) <= 65535 {
		goto aq
	}
	if 1114111 < uint32(d) {
		goto ar
	}
	du = int32(uint32(d)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(du)
	bI = d&1023 | -9216
	bJ = 8
	bK = 66
as:
	*(*uint16)(unsafe.Add(a, uint32(c+bJ))) = uint16(bI)
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(bK)
ar:
	dv = Fn26655(m, c+128, c)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	dx = Fn26647(m, c)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	W = 1
at:
	if w != 0 {
		goto au
	}
av:
	if W&base.B2i32(g == 2) != 0 {
		goto aw
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if as == 1 {
		goto ax
	}
	Y = 1
	at = base.B2i32(f != Y) | base.B2i32(i != Y)
	au = base.B2i32(e != Y) | base.B2i32(g != Y)
t:
	if au|(w^1) != 0 {
		goto ay
	}
	bM = 0
az:
	if bM == 0 {
		goto aA
	}
	if as == 0 {
		goto k
	}
	if e != 0 {
		goto k
	}
	if g != 1 {
		goto k
	}
	p = f
	x = h
	q = i
	r = o
	s = 0
	t = j
	u = 1
	v = l
b:
	if u == 2 {
		goto u
	}
	if s != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = t
	bV = 1
	z = bV
	H = 0
	C = p
	n = bV
	aC = -1
	I = q
	aD = r
	aE = v
v:
	bW = 1
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if dM == bW {
		goto aB
	}
	bY = 1
	if base.B2i32(z == bY)&base.B2i32(H == bY) == 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aC
	if C == -1 {
		y = n
		goto c
	}
	bZ = n
	aG = C ^ -1
aD:
	dQ = m.G0
	aH = dQ - 16
	m.G0 = aH
	dR = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if dR == 0 {
		goto w
	}
	dS = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dT = Fn25721(m, dS, aG, c+200)
	a = m.M
	dU = *(*int32)(unsafe.Add(a, uint32(b)+32))
	dV = Fn25721(m, dU, aG, c+224)
	a = m.M
	if (dT|dV)&255 != 0 {
		goto w
	}
	dW = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dY = Fn25721(m, dW, dX, aH+12)
	a = m.M
w:
	m.G0 = aH + 16
	aI = 0
	aa = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aa < aI {
		goto aE
	}
aF:
	y = bZ
c:
	b5 = 1
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if d6 != b5 {
		goto aG
	}
	if y&1 != 0 {
		aQ = b5
		goto x
	}
aH:
	d7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aQ = base.B2i32(d7-d8 == 0)
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = a1
	cc = aQ
aI:
	eJ = Fn26647(m, c - -64)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	eL = Fn26647(m, c+128)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	eN = Fn23530(m, b)
	a = m.M
	eO = m.ExcPending
	if eO == 0 {
		cd = cc
		goto L
	}
a:
	return 0
M:
	ae = -1
	p = ae
	x = k
	q = ae
	r = ae
	s = k
	t = k
	u = k
	v = k
	goto b
aJ:
	p = av
	x = bU
	q = aw
	r = ax
	s = aB
	t = ay
	u = az
	v = aA
	goto b
y:
	dK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 0 < dK-dL {
		f = av
		i = aw
		o = ax
		e = aB
		j = ay
		g = az
		l = aA
		goto N
	}
	goto aJ
z:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if cN == 1 {
		goto aK
	}
aL:
	Fn23572(m, b, base.I32_extend8_s(bo), 0, 1)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(c)+68)))
	bq = 1
	av = f
	bU = bp
	aw = i
	ax = o
	ay = j
	az = g
	aA = l + (cR^-1)&bq
	aB = e + bq
	goto y
ab:
	cM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cM + am
	bo = aj
	bp = R
	goto z
aM:
	an = 0
	bn = base.I32_extend8_s(ai)
	if bn < an {
		T = an
		goto p
	}
	bo = bn
	bp = an
	goto z
i:
	if O&63488 == 55296 {
		goto aN
	}
	a8 = O
aO:
	d = a8
	goto S
O:
	a6 = cr
	goto P
Q:
	a7 = E + 6
	goto R
aN:
	a8 = -1
	goto aO
T:
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&268435454)+uint32(_consts[80]))))
	P = d&31 + cv<<2
	goto j
U:
	if uint32(d) < 56320 {
		goto aP
	}
	a9 = 0
aQ:
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&268435454+a9)+uint32(_consts[80]))))
	P = d&31 + cw<<2
	goto j
aP:
	a9 = 640
	goto aQ
V:
	if uint32(d) < 65536 {
		goto aR
	}
	ba = 2
aS:
	cA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cA + ba
	if uint32(d) <= 55295 {
		goto aT
	}
	if uint32(d) <= 65535 {
		goto aU
	}
	if 1114111 < uint32(d) {
		Q = 4756
		goto l
	}
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>10)&4194302)+uint32(_consts[79]))))
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&126+cD<<1)+uint32(_consts[80]))))
	Q = d&31 + cE<<2
l:
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(Q<<1)+uint32(_consts[80]))))
	if 703 < uint32(bc) {
		goto A
	}
	bd = int32(uint32(bc) >> 6)
	if bd == 0 {
		goto A
	}
	F = bd - 1
g:
	bf = base.I32_extend8_s(F)
	if 10 <= bf {
		goto aV
	}
	ai = bf
aW:
	bg = 255
	if ai&bg != bg {
		goto aM
	}
	goto W
aR:
	ba = 1
	goto aS
A:
	if uint32(d-97) <= 25 {
		F = d - 87
		goto g
	}
	if uint32(d-65) <= 25 {
		F = d - 55
		goto g
	}
	if uint32(d-65345) <= 25 {
		F = d - 55
		goto g
	}
	if 26 <= uint32(d-65313) {
		goto aX
	}
	be = d - 23
aY:
	F = be
	goto g
aT:
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&268435454)+uint32(_consts[80]))))
	Q = d&31 + cB<<2
	goto l
aU:
	if uint32(d) < 56320 {
		goto aZ
	}
	bb = 0
a0:
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&268435454+bb)+uint32(_consts[80]))))
	Q = d&31 + cC<<2
	goto l
aZ:
	bb = 640
	goto a0
aX:
	be = -1
	goto aY
aV:
	ai = -1
	goto aW
X:
	T = 0
	goto p
Z:
	bk = cJ
	goto aa
aK:
	cO = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(cO)
	Fn23534(m, b)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	goto aL
q:
	U = T
	A = 0
	goto r
ac:
	cV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = base.B2i32(cV-cW == bs)
	goto ad
ae:
	bv = cX
	goto af
ag:
	bA = bw
	bB = br
	aq = U
	goto al
ah:
	c1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	by = base.B2i32(c1-c2 == bx)
	goto ai
aj:
	bz = c3
	goto ak
s:
	if bB != 0 {
		B = 1
		w = A
		h = G
		goto e
	}
	V = 0
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+68)))
	if dd&1 == V {
		B = V
		w = A
		h = G
		goto e
	}
	de = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	df = Fn26551(m, de, d)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	if df == 0 {
		B = V
		w = A
		h = G
		goto e
	}
	dh = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(dh)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24307284
	if uint32(d) <= 65535 {
		goto a1
	}
	if 1114111 < uint32(d) {
		goto a2
	}
	di = int32(uint32(d)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(di)
	bF = d&1023 | -9216
	bG = 8
	bH = 66
a3:
	*(*uint16)(unsafe.Add(a, uint32(c+bG))) = uint16(bF)
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(bH)
a2:
	dj = Fn26655(m, c - -64, c)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	dl = Fn26647(m, c)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	B = V
	w = 1
	h = G
	goto e
d:
	G = aq
	goto s
am:
	c8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = base.B2i32(c8-c9 == bC)
	goto an
ao:
	bE = da
	goto ap
a1:
	bF = d
	bG = 6
	bH = 34
	goto a3
f:
	if B|w != 1 {
		p = f
		x = h
		q = i
		r = o
		s = e
		t = j
		u = g
		v = l
		goto b
	}
	W = B
	goto at
aq:
	bI = d
	bJ = 6
	bK = 34
	goto as
au:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if dz != 0 {
		p = f
		x = h
		q = i
		r = o
		s = e
		t = j
		u = g
		v = l
		goto b
	}
	goto av
aw:
	z = f
	H = i
	C = e
	n = h
	aC = o
	I = 2
	aD = j
	aE = l
	goto v
ax:
	bL = 1
	switch i {
	case 0:
		goto a4
	case 1:
		goto a5
	default:
		X = bL
	}
B:
	if g != 1 {
		at = X
		au = bL
		goto t
	}
	dC = int32(*(*int16)(unsafe.Add(a, uint32(l0)+8)))
	at = X
	au = base.B2i32(e == dC)
	goto t
a5:
	dB = int32(*(*int16)(unsafe.Add(a, uint32(l0)+10)))
	X = base.B2i32(f == dB)
	goto B
a4:
	dA = int32(*(*int16)(unsafe.Add(a, uint32(l0)+10)))
	X = base.B2i32(f != 0) & base.B2i32(f <= dA)
	goto B
ay:
	bM = at
	goto az
aA:
	if W&base.B2i32(e == 0) != 0 {
		p = f
		x = h
		q = i
		r = o
		s = e
		t = j
		u = g
		v = l
		goto b
	}
	if as == 0 {
		p = f
		x = h
		q = i
		r = o
		s = e
		t = j
		u = g
		v = l
		goto b
	}
	Fn23534(m, b)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	dE = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(dE)
	p = f
	x = h
	q = i
	r = o
	s = e
	t = j
	u = g
	v = l
	goto b
k:
	if e != 0 {
		goto a6
	}
	bN = j
a7:
	if w != 0 {
		goto a8
	}
	bO = g
a9:
	if W != 0 {
		goto ba
	}
	dI = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bR = int32(*(*int16)(unsafe.Add(a, uint32(c)+68)))
	if bR < 0 {
		goto bb
	}
	bS = bR >> 5
bc:
	dJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dJ + bS
	bT = 2
bd:
	av = e
	bU = h
	aw = bO
	ax = j
	ay = bN
	az = bT
	aA = l
	aB = 0
	goto y
a6:
	dF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bN = dF
	goto a7
a8:
	bO = -1
	goto a9
ba:
	dG = *(*int32)(unsafe.Add(a, uint32(c)+136))
	bP = int32(*(*int16)(unsafe.Add(a, uint32(c)+132)))
	if bP < 0 {
		goto be
	}
	bQ = bP >> 5
bf:
	dH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dH + bQ
	bT = 1
	goto bd
be:
	bQ = dG
	goto bf
bb:
	bS = dI
	goto bc
u:
	z = p
	H = q
	C = s
	n = x
	aC = r
	I = u
	aD = t
	aE = v
	goto v
aG:
	b6 = 0
	b7 = b6 - aE
	d9 = m.G0
	aR = d9 - 16
	m.G0 = aR
	ea = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ea == b6 {
		goto C
	}
	eb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ec = Fn25721(m, eb, b7, c+200)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ee = Fn25721(m, ed, b7, c+224)
	a = m.M
	if (ec|ee)&255 != 0 {
		goto C
	}
	ef = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eg = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eh = Fn25721(m, ef, eg, aR+12)
	a = m.M
C:
	m.G0 = aR + 16
	if l3 == 0 {
		goto D
	}
	ei = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if a1 == ei {
		goto D
	}
	ej = Fn23569(m, b, 0)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	if ej == 0 {
		goto E
	}
	ce = 0
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	el = *(*int32)(unsafe.Add(a, uint32(b)+8))
	em = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aS = el + em
	ab = b8 + aS - 1
	if 0 <= ab {
		goto bg
	}
	aX = ce
bh:
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if ep&1 != 0 {
		goto bi
	}
	aY = aX
bj:
	if 2147483647 < aY {
		goto E
	}
	ca = base.I32_wrap_i64(aY) * l3
	cb = 0
	eq = m.G0
	aV = eq - 16
	m.G0 = aV
	er = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if er == cb {
		goto bk
	}
	es = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	et = Fn25721(m, es, ca, l2+8)
	a = m.M
	eu = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	ev = Fn25721(m, eu, ca, l2+32)
	a = m.M
	if (et|ev)&255 != 0 {
		aW = 1
		goto F
	}
	ew = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ex = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	ey = Fn25721(m, ew, ex, aV+12)
	a = m.M
	aW = base.B2i32(ey != 0)
F:
	m.G0 = aV + 16
	if aW == 0 {
		goto m
	}
E:
	if l3 == -1 {
		goto bl
	}
	eA = 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+4)) = uint8(eA)
	eB = *(*int32)(unsafe.Add(a, uint32(l2)+68))
	*(*int32)(unsafe.Add(a, uint32(l2)+68)) = eB | 128
m:
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+68)))
	if eE&1 == 0 {
		goto bm
	}
bn:
	eG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+64)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cc = base.B2i32(eH-eI == 0) | y
	goto aI
aB:
	switch H {
	case 0:
		goto bo
	case 1:
		goto bp
	default:
		Z = bW
	}
G:
	if I == 1 {
		goto bq
	}
	bX = Z
br:
	if I == 2 {
		y = n
		goto c
	}
	if bX != 0 {
		y = n
		goto c
	}
	aF = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(aF)
	if n&aF == 0 {
		goto aH
	}
	aQ = aF
	goto x
bp:
	dO = int32(*(*int16)(unsafe.Add(a, uint32(l0)+10)))
	Z = base.B2i32(z == dO)
	goto G
bo:
	dN = int32(*(*int16)(unsafe.Add(a, uint32(l0)+10)))
	Z = base.B2i32(z != 0) & base.B2i32(z <= dN)
	goto G
bq:
	dP = int32(*(*int16)(unsafe.Add(a, uint32(l0)+8)))
	bX = Z & base.B2i32(C == dP)
	goto br
aC:
	if z|H == 0 {
		y = n
		goto c
	}
	if C != 1 {
		y = n
		goto c
	}
	if I != 1 {
		y = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aD
	bZ = 1
	aG = -1
	goto aD
aE:
	aJ = 0 - aa
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if dZ == 1 {
		goto bs
	}
	eP = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = int64(uint64(eP) >> (uint(base.I64_extend_i32_u(aJ<<2)) % 64))
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aP = d4
H:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aP + aa
	Fn23539(m, b)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	goto aF
bs:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aJ < b0 {
		goto bt
	}
	aM = b0
	aN = aI
bu:
	if aM <= aN {
		aP = aM
		goto H
	}
	aO = aN
bv:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	d3 = 0
	*(*uint8)(unsafe.Add(a, uint32(d2+aO))) = uint8(d3)
	b3 = aO + 1
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if b3 < b4 {
		aO = b3
		goto bv
	}
	aP = b4
	goto H
bt:
	aK = aI
bw:
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	b1 = d0 + aK
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(b1+aJ))))
	*(*uint8)(unsafe.Add(a, uint32(b1))) = uint8(d1)
	aL = aK + 1
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aL < b2+aa {
		aK = aL
		goto bw
	}
	aM = b2
	aN = aL
	goto bu
D:
	eC = Fn23533(m, l2, b)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	goto m
bg:
	b9 = 2
	cf = *(*int64)(unsafe.Add(a, uint32(b)+48))
	en = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	D = ab - aS
	cg = ce
	aT = ab<<(uint(b9)%32) - aS<<(uint(b9)%32)
	ch = base.I64_extend_i32_u(ab) + 1
bx:
	if en&1 != 0 {
		goto by
	}
	if 15 < uint32(D) {
		J = 0
		goto h
	}
	J = base.I32_wrap_i64(int64(uint64(cf)>>(uint(base.I64_extend_i32_u(aT))%64))) & 15
h:
	ci = base.I64_extend8_s(base.I64_extend_i32_u(J)) + cg*10
	cj = ch - 1
	if 0 < cj {
		D = D - 1
		cg = ci
		aT = aT - 4
		ch = cj
		goto bx
	}
	aX = ci
	goto bh
by:
	aU = 0
	if D < aU {
		J = aU
		goto h
	}
	if b8 <= D {
		J = aU
		goto h
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(D+base.I32_wrap_i64(cf)))))
	J = eo
	goto h
bi:
	aY = 0 - aX
	goto bj
bk:
	aW = cb
	goto F
bl:
	Fn23534(m, l2)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	goto m
bm:
	eF = *(*int32)(unsafe.Add(a, uint32(l2)+68))
	*(*int32)(unsafe.Add(a, uint32(l2)+68)) = eF | 32
	goto bn
}
func Fn25822(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var be, e, bf, A, bg, c, aq, ar, as, bh, b, bi, at, bj, bk, au int32
	var i, U, av, bl, aw, ax, bm, ay, bn, bo, f, bp, B, V, bq, C int32
	var az, br, aA, bs, D, W, aB, aC, bt, j, bu, aD, E, bv, bw, bx int32
	var by, bz, bA, bB, bC, X, bD, bE, Y, q, F, g, G, bF, bG, bH int32
	var aE, aF, bI, bJ, aG, r, bK, bL, bM, bN, aH, bO, bP, k, aI, aJ int32
	var H, bQ, Z, aa, bR, bS, bT, bU, I, aK, bV, bW, ab, ac, aL, ad int32
	var l, n, J, K, ae, bX, aM, af, bY, aN, bZ, aO, aP, ag, aQ, aR int32
	var ah, d, L, N, b0, b1, b2, aS, aT, b3, b4, aU, s, b5, b6, b7 int32
	var b8, aV, b9, ca, cb, O, aW, cc, cd, o, t, P, ce, cf, cg, aX int32
	var aY, ch, ci, aZ, u, cj, ck, cl, cm, a0, cn, co, h, p, v, a1 int32
	var ai, cp, a2, a3, a4, aj, cq, cr, Q, ak, R, a5, w, cs, ct, cu int32
	var x, al, S, a6, am, cv, a7, a8, a9, an, cw, cx, T, ao, ap, y int32
	var cy, ba, bb, cz, bc, bd, z, cA int32
	var cB int64
	be = m.G0
	e = be - 16
	m.G0 = e
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < bf {
		goto b
	}
	A = l0 + 24
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = *(*int32)(unsafe.Add(a, uint32(A+bg<<2)))
	if c == 0 {
		goto b
	}
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aq
	ar = e + 12
	as = e + 8
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(bh)+244))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bi < c {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = -1
	D = 0
d:
	if D == 0 {
		goto q
	}
	cz = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = (bd - 1) & 127
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if z == cA {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bc
	*(*uint16)(unsafe.Add(a, uint32(l0+z<<1)+536)) = uint16(cz)
	*(*int32)(unsafe.Add(a, uint32(A+z<<2))) = bc
b:
	m.G0 = e + 16
	return
t:
	if at != c {
		goto u
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+8))
	au = bk - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = au
	i = au
v:
	if 0 < i {
		goto w
	}
	if i == 0 {
		goto x
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f = bo
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f - 1
	if f <= 0 {
		goto f
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+20))
	B = f
	V = bp + f<<2 - 4
y:
	if B <= f {
		goto z
	}
	C = 0
A:
	if c <= C {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = C
	br = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if C == br {
		goto C
	}
	aA = 40
D:
	bs = *(*int32)(unsafe.Add(a, uint32(b+aA)))
	*(*int32)(unsafe.Add(a, uint32(as))) = bs
	D = 1
	goto d
o:
	at = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if c <= at {
		goto t
	}
	goto p
u:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	i = bj
	goto v
x:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = -1
	D = 0
	goto d
w:
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if U <= i {
		f = U
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(av+i<<2)))
	if bl != c {
		f = U
		goto e
	}
	aw = i - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(av+aw<<2)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = ax
	bm = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ax == bm {
		goto E
	}
	ay = 40
F:
	bn = *(*int32)(unsafe.Add(a, uint32(b+ay)))
	*(*int32)(unsafe.Add(a, uint32(as))) = bn
	D = 1
	goto d
E:
	ay = 36
	goto F
f:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bq = *(*int32)(unsafe.Add(a, uint32(V)))
	C = bq
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B - 2
	az = B - 1
	if az <= 0 {
		goto f
	}
	B = az
	V = V - 4
	goto y
C:
	aA = 36
	goto D
q:
	W = c
G:
	aB = 0
	if W < 31 {
		goto H
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = Fn25805(m, bt, W-30)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if uint32(j+1) < 2 {
		Y = j
		q = aB
		F = 0
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aD)+232)) = j
	E = Fn25804(m, aD)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if j+4 < E {
		X = E
		goto h
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn26919(m, bw+112, base.I64_extend_i32_s(E))
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cB = Fn26920(m, by+112)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if cB != base.I64_extend_i32_s(j) {
		X = E
		goto h
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bB = Fn25804(m, bA)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	X = bB
h:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+236))
	Y = j
	q = X
	F = bE
g:
	if c <= q {
		W = Y
		goto G
	}
	g = l0 + 792
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 0
	G = *(*int32)(unsafe.Add(a, uint32(l0)+796))
	if -1 <= G {
		goto I
	}
J:
	bG = Fn27028(m, g, G+1, l1)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+796))
	if bG == 0 {
		r = aE
		goto K
	}
	aF = aE
L:
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+808))
	*(*int32)(unsafe.Add(a, uint32(bI+aF<<2))) = q
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+796))
	aG = bJ + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+796)) = aG
	r = aG
K:
	if -1 <= r {
		goto M
	}
N:
	bL = Fn27028(m, g, r+1, l1)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if bL == 0 {
		goto O
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+796))
	aH = bN
P:
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+808))
	*(*int32)(unsafe.Add(a, uint32(bO+aH<<2))) = F
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+796))
	*(*int32)(unsafe.Add(a, uint32(l0)+796)) = bP + 1
O:
	k = q
	aI = F
Q:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aJ)+232)) = k
	H = Fn25804(m, aJ)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if H == -1 {
		goto R
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+236))
	bR = *(*int32)(unsafe.Add(a, uint32(Z)+256))
	if bR != 0 {
		goto S
	}
T:
	o = H
	t = aa
U:
	if c <= o {
		h = o
		p = t
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+796))
	if -1 <= P {
		goto V
	}
W:
	cf = Fn27028(m, g, P+1, l1)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+796))
	if cf == 0 {
		u = aX
		goto X
	}
	aY = aX
Y:
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+808))
	*(*int32)(unsafe.Add(a, uint32(ch+aY<<2))) = o
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+796))
	aZ = ci + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+796)) = aZ
	u = aZ
X:
	if -1 <= u {
		goto Z
	}
aa:
	ck = Fn27028(m, g, u+1, l1)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if ck == 0 {
		h = o
		p = t
		goto c
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+796))
	a0 = cm
ab:
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+808))
	*(*int32)(unsafe.Add(a, uint32(cn+a0<<2))) = t
	co = *(*int32)(unsafe.Add(a, uint32(l0)+796))
	*(*int32)(unsafe.Add(a, uint32(l0)+796)) = co + 1
	h = o
	p = t
c:
	if h < c {
		k = h
		aI = p
		goto Q
	}
R:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+796))
	if v == 0 {
		goto b
	}
	if v <= 0 {
		goto ac
	}
	ai = v - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+796)) = ai
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+808))
	a2 = *(*int32)(unsafe.Add(a, uint32(cp+ai<<2)))
	if ai == 0 {
		goto ad
	}
	a4 = 2
	aj = v - a4
	*(*int32)(unsafe.Add(a, uint32(l0)+796)) = aj
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+808))
	cr = *(*int32)(unsafe.Add(a, uint32(cq+aj<<(uint(a4)%32))))
	Q = aj
	ak = a2
	R = cr
i:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = (a5 - 1) & 127
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if w == cs {
		goto ae
	}
af:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = R
	*(*uint16)(unsafe.Add(a, uint32(l0+w<<1)+536)) = uint16(ak)
	*(*int32)(unsafe.Add(a, uint32(A+w<<2))) = R
	if Q == 0 {
		goto b
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x = Q
	al = cu
	S = ct
ag:
	if x <= 0 {
		goto ah
	}
	am = x - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+796)) = am
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+808))
	a7 = *(*int32)(unsafe.Add(a, uint32(cv+am<<2)))
	if am == 0 {
		goto ai
	}
	a9 = 2
	an = x - a9
	*(*int32)(unsafe.Add(a, uint32(l0)+796)) = an
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+808))
	cx = *(*int32)(unsafe.Add(a, uint32(cw+an<<(uint(a9)%32))))
	T = an
	ao = a7
	ap = cx
j:
	y = (al - 1) & 127
	if S == y {
		goto aj
	}
	bb = S
ak:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*uint16)(unsafe.Add(a, uint32(l0+536+y<<1))) = uint16(ao)
	*(*int32)(unsafe.Add(a, uint32(A+y<<2))) = ap
	if T != 0 {
		x = T
		al = y
		S = bb
		goto ag
	}
	goto b
H:
	aC = 0
	Y = aC
	q = aB
	F = aC
	goto g
a:
	return
I:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+800))
	if G < bF {
		aF = G
		goto L
	}
	goto J
M:
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+800))
	if r < bK {
		aH = r
		goto P
	}
	goto N
k:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	bS = *(*int32)(unsafe.Add(a, uint32(Z)+244))
	Fn25814(m, bS, k, H, aI, aa)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = *(*int32)(unsafe.Add(a, uint32(bU)+244))
	aK = I + 24
	bV = *(*int32)(unsafe.Add(a, uint32(I)+32))
	if bV <= k {
		goto l
	}
	bW = *(*int32)(unsafe.Add(a, uint32(I)+28))
	if k < bW {
		goto l
	}
	ab = H
	ac = aa
	aL = 1
	ad = k
	l = I
	n = aK
al:
	J = *(*int32)(unsafe.Add(a, uint32(l)+8))
	K = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if K < 0 {
		goto m
	}
	if J <= K {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bX = *(*int32)(unsafe.Add(a, uint32(ae+K<<2)))
	if ad != bX {
		goto am
	}
	af = K + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = af
	if uint32(J) <= uint32(af) {
		goto an
	}
	bY = *(*int32)(unsafe.Add(a, uint32(ae+af<<2)))
	d = bY
ao:
	L = *(*int32)(unsafe.Add(a, uint32(l)+40))
	if c <= d {
		h = d
		p = L
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+796))
	if -1 <= N {
		goto ap
	}
aq:
	b1 = Fn27028(m, g, N+1, l1)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+796))
	if b1 == 0 {
		s = aS
		goto ar
	}
	aT = aS
as:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+808))
	*(*int32)(unsafe.Add(a, uint32(b3+aT<<2))) = d
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+796))
	aU = b4 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+796)) = aU
	s = aU
ar:
	if -1 <= s {
		goto at
	}
au:
	b6 = Fn27028(m, g, s+1, l1)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if b6 == 0 {
		goto av
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+796))
	aV = b8
aw:
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+808))
	*(*int32)(unsafe.Add(a, uint32(b9+aV<<2))) = L
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+796))
	*(*int32)(unsafe.Add(a, uint32(l0)+796)) = ca + 1
av:
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = *(*int32)(unsafe.Add(a, uint32(cb)+244))
	aW = O + 24
	cc = *(*int32)(unsafe.Add(a, uint32(O)+32))
	if d < cc {
		goto ax
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(aW))) = -1
	h = d
	p = L
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(aK))) = -1
	goto T
an:
	*(*int32)(unsafe.Add(a, uint32(n))) = -1
	if aL != 0 {
		o = ab
		t = ac
		goto U
	}
	h = ab
	p = ac
	goto c
n:
	ag = aO
	aQ = aP
az:
	aR = *(*int32)(unsafe.Add(a, uint32(ag)))
	if ad < aR {
		d = aR
		goto ao
	}
	ah = aQ + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = ah
	if J != ah {
		ag = ag + 4
		aQ = ah
		goto az
	}
	goto k
m:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = aN
	if J <= aN {
		goto k
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l)+20))
	aO = bZ
	aP = 0
	goto n
am:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = aM
	aO = ae
	aP = aM
	goto n
ap:
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+800))
	if N < b0 {
		aT = N
		goto as
	}
	goto aq
at:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+800))
	if s < b5 {
		aV = s
		goto aw
	}
	goto au
ax:
	cd = *(*int32)(unsafe.Add(a, uint32(O)+28))
	if cd <= d {
		ab = d
		ac = L
		aL = 0
		ad = d
		l = O
		n = aW
		goto al
	}
	goto ay
V:
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+800))
	if P < ce {
		aY = P
		goto Y
	}
	goto W
Z:
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+800))
	if u < cj {
		a0 = u
		goto ab
	}
	goto aa
ac:
	a1 = 0
	Q = v
	ak = a1
	R = a1
	goto i
ad:
	a3 = 0
	Q = a3
	ak = a2
	R = a3
	goto i
ae:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = (a5 + 126) & 127
	goto af
ah:
	a6 = 0
	T = x
	ao = a6
	ap = a6
	goto j
ai:
	a8 = 0
	T = a8
	ao = a7
	ap = a8
	goto j
aj:
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if S == cy {
		goto b
	}
	ba = (al + 126) & 127
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ba
	bb = ba
	goto ak
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = (bd + 126) & 127
	goto s
}
func Fn27324(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var bA, bw, c, v, bB, w, x, bC, bD, q, bE, bF, r, bG, bH, y int32
	var bI, bJ, s, p, bK, f, cc, b, bL, bx, bM, bN, bO, bP, z, cd int32
	var A, ce, cf, cg, B, ch, C, ci, cj, ck, D, bQ, E, cl, F, cm int32
	var G, bR, bS, cn, co, bT, H, bU, I, cp, J, cq, K, bV, cr, cs int32
	var ct, cu, cv, cw, cx, bW, bX, cy, cz, cA, cB, cC, cD, cE, cF, cG int32
	var cH, cI, L, N, O, cJ, P, Q, g, cK, R, S, cL, T, U, cM int32
	var V, W, X, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ int32
	var c0, c1, c2, Y, Z, aa, c3, ab, ac, h, c4, ad, ae, c5, af, ag int32
	var c6, ah, ai, aj, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di int32
	var dj, dk, dl, dm, t, u, ak, al, am, dn, an, ao, i, do, ap, aq int32
	var dp, ar, as, dq, at, au, av, dr, ds, dt, du, dv, dw, dx, dy, dz int32
	var dA, dB, dC, dD, dE, dF, dG, aw, ax, ay, dH, az, aA, j, dI, aB int32
	var aC, dJ, aD, aE, dK, aF, aG, aH, dL, dM, dN, dO, dP, dQ, dR, dS int32
	var dT, dU, dV, dW, dX, dY, dZ, d0, aI, aJ, aK, d1, aL, aM, k, d2 int32
	var aN, aO, d3, aP, aQ, d4, aR, aS, aT, d5, d6, d7, d8, d9, ea, eb int32
	var ec, ed, ee, ef, eg, eh, ei, ej, ek, aU, aV, aW, el, aX, aY, l int32
	var em, aZ, a0, en, a1, a2, eo, a3, a4, a5, ep, eq, er, es, et, eu int32
	var ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, a6, a7, a8, eF, a9, ba int32
	var n, eG, bb, bc, eH, bd, be, eI, bf, bg, bh, eJ, eK, eL, eM, eN int32
	var eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, bi, bj, eZ, bk, bl int32
	var o, e0, bm, bn, e1, bo, bp, e2, bq, br, bs, e3, e4, e5, e6, e7 int32
	var e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn int32
	var bY, fo, fp, bZ, fq, b0, fr, d, bt, fs, ft, b1, fu, fv, b2, fw int32
	var fx, fy, b3, fz, fA, fB, b4, fC, fD, b5, fE, fF, fG, fH, fI, b6 int32
	var fJ, e, bu, fK, fL, b7, fM, fN, b8, fO, fP, fQ, b9, fR, fS, fT int32
	var ca, fU, fV, cb, fW, fX, fY, fZ, f0, by, bv, bz int32
	var f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg int64
	var gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx int64
	var gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN int64
	var gO, gP int64
	bA = 0
	bw = m.G0
	c = (bw - 224) & -32
	m.G0 = c
	Fn27319(m, l8, l7, c+96)
	a = m.M
	if 64 <= uint32(l6) {
		goto d
	}
	w = bA
e:
	if uint32(w|32) <= uint32(l6) {
		goto f
	}
	bD = w
g:
	q = l6 & 31
	if q != 0 {
		goto h
	}
i:
	if l0 != 0 {
		goto j
	}
	bH = 0
	if uint32(l2) < 32 {
		s = bH
		goto a
	}
	y = bH
k:
	bI = 32
	Fn27325(m, c+bI, l1+y, c+96)
	a = m.M
	bJ = y + bI
	if uint32(y - -64) <= uint32(l2) {
		y = bJ
		goto k
	}
	s = bJ
a:
	p = l2 & 31
	if p != 0 {
		goto l
	}
m:
	Fn27323(m, c, l4, base.I64_extend_i32_u(l6), base.I64_extend_i32_u(l2), c+96)
	a = m.M
	switch l4 - 16 {
	case 0:
		goto n
	default:
		bv = -1
	case 16:
		goto o
	}
p:
	if l0 == 0 {
		bz = bv
		goto b
	}
	if l2 == 0 {
		bz = bv
		goto b
	}
	base.MemoryFill(m, l0, int32(0), l2)
	m.G0 = bw
	return bv
d:
	v = bA
q:
	Fn27320(m, l5+v, c+96)
	a = m.M
	bB = v - -64
	if uint32(v+128) <= uint32(l6) {
		v = bB
		goto q
	}
	w = bB
	goto e
f:
	x = w
r:
	Fn27321(m, l5+x, c+96)
	a = m.M
	bC = x + 32
	if uint32(x - -64) <= uint32(l6) {
		x = bC
		goto r
	}
	bD = bC
	goto g
h:
	bE = 32 - q
	if bE != 0 {
		goto s
	}
t:
	if q != 0 {
		goto u
	}
v:
	Fn27321(m, c - -64, c+96)
	a = m.M
	goto i
s:
	base.MemoryFill(m, c - -64 | q, int32(0), bE)
	goto t
u:
	base.MemoryCopy(m, c - -64, l5+bD, q)
	goto v
j:
	bF = 0
	if uint32(l2) < 32 {
		s = bF
		goto a
	}
	r = bF
w:
	Fn27325(m, l0+r, l1+r, c+96)
	a = m.M
	bG = r + 32
	if uint32(r - -64) <= uint32(l2) {
		r = bG
		goto w
	}
	s = bG
	goto a
l:
	if l0 != 0 {
		goto x
	}
	bK = c + 32
y:
	f = c + 96
	cc = m.G0
	b = cc - 320
	m.G0 = b
	bL = b + 256 + p
	bx = 32 - p
	bM = 0
	bN = base.B2i32(bx == bM)
	if bN == bM {
		goto z
	}
A:
	bO = 0
	bP = base.B2i32(p == bO)
	if bP == bO {
		goto B
	}
C:
	z = c + 112
	cd = *(*int32)(unsafe.Add(a, uint32(z)))
	A = c + 144
	ce = *(*int32)(unsafe.Add(a, uint32(A)))
	cf = *(*int32)(unsafe.Add(a, uint32(c+116)))
	cg = *(*int32)(unsafe.Add(a, uint32(c+148)))
	B = c + 120
	ch = *(*int32)(unsafe.Add(a, uint32(B)))
	C = c + 152
	ci = *(*int32)(unsafe.Add(a, uint32(C)))
	cj = *(*int32)(unsafe.Add(a, uint32(c+124)))
	ck = *(*int32)(unsafe.Add(a, uint32(c+156)))
	D = c + 128
	bQ = *(*int32)(unsafe.Add(a, uint32(D)))
	E = c + 176
	cl = *(*int32)(unsafe.Add(a, uint32(E)))
	F = c + 208
	cm = *(*int32)(unsafe.Add(a, uint32(F)))
	G = c + 192
	bR = *(*int32)(unsafe.Add(a, uint32(G)))
	bS = *(*int32)(unsafe.Add(a, uint32(c+132)))
	cn = *(*int32)(unsafe.Add(a, uint32(c+180)))
	co = *(*int32)(unsafe.Add(a, uint32(c+212)))
	bT = *(*int32)(unsafe.Add(a, uint32(c+196)))
	H = c + 136
	bU = *(*int32)(unsafe.Add(a, uint32(H)))
	I = c + 184
	cp = *(*int32)(unsafe.Add(a, uint32(I)))
	J = c + 216
	cq = *(*int32)(unsafe.Add(a, uint32(J)))
	K = c + 200
	bV = *(*int32)(unsafe.Add(a, uint32(K)))
	cr = *(*int32)(unsafe.Add(a, uint32(b)+256))
	cs = *(*int32)(unsafe.Add(a, uint32(b)+260))
	ct = *(*int32)(unsafe.Add(a, uint32(b)+264))
	cu = *(*int32)(unsafe.Add(a, uint32(b)+268))
	cv = *(*int32)(unsafe.Add(a, uint32(b)+272))
	cw = *(*int32)(unsafe.Add(a, uint32(b)+276))
	cx = *(*int32)(unsafe.Add(a, uint32(b)+280))
	bW = *(*int32)(unsafe.Add(a, uint32(c+140)))
	bX = *(*int32)(unsafe.Add(a, uint32(c+204)))
	cy = *(*int32)(unsafe.Add(a, uint32(c+220)))
	cz = *(*int32)(unsafe.Add(a, uint32(c+188)))
	cA = *(*int32)(unsafe.Add(a, uint32(b)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = bW ^ (bX&cy ^ (cz ^ cA))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = bU ^ (bV&cq ^ (cp ^ cx))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bS ^ (bT&co ^ (cn ^ cw))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bQ ^ (bR&cm ^ (cl ^ cv))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bX ^ (ck&bW ^ (cj ^ cu))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bV ^ (bU&ci ^ (ch ^ ct))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bT ^ (bS&cg ^ (cf ^ cs))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bR ^ (bQ&ce ^ (cd ^ cr))
	if bN == 0 {
		goto D
	}
E:
	if bP == 0 {
		goto F
	}
G:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+284))
	cC = *(*int32)(unsafe.Add(a, uint32(b)+280))
	cD = *(*int32)(unsafe.Add(a, uint32(b)+276))
	cE = *(*int32)(unsafe.Add(a, uint32(b)+272))
	cF = *(*int32)(unsafe.Add(a, uint32(b)+256))
	cG = *(*int32)(unsafe.Add(a, uint32(b)+260))
	cH = *(*int32)(unsafe.Add(a, uint32(b)+264))
	cI = *(*int32)(unsafe.Add(a, uint32(b)+268))
	f1 = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f6
	L = b + 288
	N = b + 240
	O = b + 224
	cJ = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(N)+12))
	Q = 22
	g = 1020
	cK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(Q)%32))&g)+uint32(_consts[81])))
	R = *(*int32)(unsafe.Add(a, uint32(N)+8))
	S = 14
	cL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(S)%32))&g)+uint32(_consts[82])))
	T = *(*int32)(unsafe.Add(a, uint32(N)+4))
	U = 6
	cM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(U)%32))&g)+uint32(_consts[83])))
	V = *(*int32)(unsafe.Add(a, uint32(N)))
	W = 255
	X = 2
	cN = *(*int32)(unsafe.Add(a, uint32(V&W<<(uint(X)%32))+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(L))) = cJ ^ (cK ^ (cL ^ (cM ^ cN)))
	cO = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(Q)%32))&g)+uint32(_consts[81])))
	cQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(S)%32))&g)+uint32(_consts[82])))
	cR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(U)%32))&g)+uint32(_consts[83])))
	cS = *(*int32)(unsafe.Add(a, uint32(T&W<<(uint(X)%32))+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = cO ^ (cP ^ (cQ ^ (cR ^ cS)))
	cT = *(*int32)(unsafe.Add(a, uint32(O)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(Q)%32))&g)+uint32(_consts[81])))
	cV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(S)%32))&g)+uint32(_consts[82])))
	cW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(U)%32))&g)+uint32(_consts[83])))
	cX = *(*int32)(unsafe.Add(a, uint32(R&W<<(uint(X)%32))+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = cT ^ (cU ^ (cV ^ (cW ^ cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(O)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(Q)%32))&g)+uint32(_consts[81])))
	c0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(S)%32))&g)+uint32(_consts[82])))
	c1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(U)%32))&g)+uint32(_consts[83])))
	c2 = *(*int32)(unsafe.Add(a, uint32(P&W<<(uint(X)%32))+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = cY ^ (cZ ^ (c0 ^ (c1 ^ c2)))
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(J))) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(F))) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gc
	Y = b + 288
	Z = b + 208
	aa = b + 192
	c3 = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	ac = 22
	h = 1020
	c4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(ac)%32))&h)+uint32(_consts[81])))
	ad = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	ae = 14
	c5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(ae)%32))&h)+uint32(_consts[82])))
	af = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	ag = 6
	c6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(ag)%32))&h)+uint32(_consts[83])))
	ah = *(*int32)(unsafe.Add(a, uint32(Z)))
	ai = 255
	aj = 2
	c7 = *(*int32)(unsafe.Add(a, uint32(ah&ai<<(uint(aj)%32))+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(Y))) = c3 ^ (c4 ^ (c5 ^ (c6 ^ c7)))
	c8 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(ac)%32))&h)+uint32(_consts[81])))
	da = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(ae)%32))&h)+uint32(_consts[82])))
	db = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(ag)%32))&h)+uint32(_consts[83])))
	dc = *(*int32)(unsafe.Add(a, uint32(af&ai<<(uint(aj)%32))+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = c8 ^ (c9 ^ (da ^ (db ^ dc)))
	dd = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	de = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(ac)%32))&h)+uint32(_consts[81])))
	df = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(ae)%32))&h)+uint32(_consts[82])))
	dg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(ag)%32))&h)+uint32(_consts[83])))
	dh = *(*int32)(unsafe.Add(a, uint32(ad&ai<<(uint(aj)%32))+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = dd ^ (de ^ (df ^ (dg ^ dh)))
	di = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	dj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(ac)%32))&h)+uint32(_consts[81])))
	dk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(ae)%32))&h)+uint32(_consts[82])))
	dl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(ag)%32))&h)+uint32(_consts[83])))
	dm = *(*int32)(unsafe.Add(a, uint32(ab&ai<<(uint(aj)%32))+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = di ^ (dj ^ (dk ^ (dl ^ dm)))
	gd = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(K))) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(G))) = ge
	t = f - -64
	gf = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gf
	u = c + 168
	gg = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gi
	ak = b + 288
	al = b + 176
	am = b + 160
	dn = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(al)+12))
	ao = 22
	i = 1020
	do = *(*int32)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(ao)%32))&i)+uint32(_consts[81])))
	ap = *(*int32)(unsafe.Add(a, uint32(al)+8))
	aq = 14
	dp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ap)>>(uint(aq)%32))&i)+uint32(_consts[82])))
	ar = *(*int32)(unsafe.Add(a, uint32(al)+4))
	as = 6
	dq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ar)>>(uint(as)%32))&i)+uint32(_consts[83])))
	at = *(*int32)(unsafe.Add(a, uint32(al)))
	au = 255
	av = 2
	dr = *(*int32)(unsafe.Add(a, uint32(at&au<<(uint(av)%32))+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(ak))) = dn ^ (do ^ (dp ^ (dq ^ dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(am)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(int32(uint32(at)>>(uint(ao)%32))&i)+uint32(_consts[81])))
	du = *(*int32)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(aq)%32))&i)+uint32(_consts[82])))
	dv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ap)>>(uint(as)%32))&i)+uint32(_consts[83])))
	dw = *(*int32)(unsafe.Add(a, uint32(ar&au<<(uint(av)%32))+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = ds ^ (dt ^ (du ^ (dv ^ dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(am)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ar)>>(uint(ao)%32))&i)+uint32(_consts[81])))
	dz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(at)>>(uint(aq)%32))&i)+uint32(_consts[82])))
	dA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(as)%32))&i)+uint32(_consts[83])))
	dB = *(*int32)(unsafe.Add(a, uint32(ap&au<<(uint(av)%32))+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = dx ^ (dy ^ (dz ^ (dA ^ dB)))
	dC = *(*int32)(unsafe.Add(a, uint32(am)+12))
	dD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ap)>>(uint(ao)%32))&i)+uint32(_consts[81])))
	dE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ar)>>(uint(aq)%32))&i)+uint32(_consts[82])))
	dF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(at)>>(uint(as)%32))&i)+uint32(_consts[83])))
	dG = *(*int32)(unsafe.Add(a, uint32(an&au<<(uint(av)%32))+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = dC ^ (dD ^ (dE ^ (dF ^ dG)))
	gj = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(I))) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(E))) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gp
	aw = b + 288
	ax = b + 144
	ay = b + 128
	dH = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	aA = 22
	j = 1020
	dI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(az)>>(uint(aA)%32))&j)+uint32(_consts[81])))
	aB = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	aC = 14
	dJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aB)>>(uint(aC)%32))&j)+uint32(_consts[82])))
	aD = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	aE = 6
	dK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aD)>>(uint(aE)%32))&j)+uint32(_consts[83])))
	aF = *(*int32)(unsafe.Add(a, uint32(ax)))
	aG = 255
	aH = 2
	dL = *(*int32)(unsafe.Add(a, uint32(aF&aG<<(uint(aH)%32))+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(aw))) = dH ^ (dI ^ (dJ ^ (dK ^ dL)))
	dM = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aF)>>(uint(aA)%32))&j)+uint32(_consts[81])))
	dO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(az)>>(uint(aC)%32))&j)+uint32(_consts[82])))
	dP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aB)>>(uint(aE)%32))&j)+uint32(_consts[83])))
	dQ = *(*int32)(unsafe.Add(a, uint32(aD&aG<<(uint(aH)%32))+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = dM ^ (dN ^ (dO ^ (dP ^ dQ)))
	dR = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	dS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aD)>>(uint(aA)%32))&j)+uint32(_consts[81])))
	dT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aF)>>(uint(aC)%32))&j)+uint32(_consts[82])))
	dU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(az)>>(uint(aE)%32))&j)+uint32(_consts[83])))
	dV = *(*int32)(unsafe.Add(a, uint32(aB&aG<<(uint(aH)%32))+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = dR ^ (dS ^ (dT ^ (dU ^ dV)))
	dW = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	dX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aB)>>(uint(aA)%32))&j)+uint32(_consts[81])))
	dY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aD)>>(uint(aC)%32))&j)+uint32(_consts[82])))
	dZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aF)>>(uint(aE)%32))&j)+uint32(_consts[83])))
	d0 = *(*int32)(unsafe.Add(a, uint32(az&aG<<(uint(aH)%32))+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = dW ^ (dX ^ (dY ^ (dZ ^ d0)))
	gq = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(u))) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(t))) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gv
	aI = b + 288
	aJ = b + 112
	aK = b + 96
	d1 = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	aM = 22
	k = 1020
	d2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aL)>>(uint(aM)%32))&k)+uint32(_consts[81])))
	aN = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	aO = 14
	d3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aN)>>(uint(aO)%32))&k)+uint32(_consts[82])))
	aP = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	aQ = 6
	d4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aP)>>(uint(aQ)%32))&k)+uint32(_consts[83])))
	aR = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aS = 255
	aT = 2
	d5 = *(*int32)(unsafe.Add(a, uint32(aR&aS<<(uint(aT)%32))+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(aI))) = d1 ^ (d2 ^ (d3 ^ (d4 ^ d5)))
	d6 = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aR)>>(uint(aM)%32))&k)+uint32(_consts[81])))
	d8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aL)>>(uint(aO)%32))&k)+uint32(_consts[82])))
	d9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aN)>>(uint(aQ)%32))&k)+uint32(_consts[83])))
	ea = *(*int32)(unsafe.Add(a, uint32(aP&aS<<(uint(aT)%32))+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = d6 ^ (d7 ^ (d8 ^ (d9 ^ ea)))
	eb = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	ec = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aP)>>(uint(aM)%32))&k)+uint32(_consts[81])))
	ed = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aR)>>(uint(aO)%32))&k)+uint32(_consts[82])))
	ee = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aL)>>(uint(aQ)%32))&k)+uint32(_consts[83])))
	ef = *(*int32)(unsafe.Add(a, uint32(aN&aS<<(uint(aT)%32))+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = eb ^ (ec ^ (ed ^ (ee ^ ef)))
	eg = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	eh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aN)>>(uint(aM)%32))&k)+uint32(_consts[81])))
	ei = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aP)>>(uint(aO)%32))&k)+uint32(_consts[82])))
	ej = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aR)>>(uint(aQ)%32))&k)+uint32(_consts[83])))
	ek = *(*int32)(unsafe.Add(a, uint32(aL&aS<<(uint(aT)%32))+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = eg ^ (eh ^ (ei ^ (ej ^ ek)))
	gw = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(C))) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(A))) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gB
	aU = b + 288
	aV = b + 80
	aW = b - -64
	el = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	aY = 22
	l = 1020
	em = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aX)>>(uint(aY)%32))&l)+uint32(_consts[81])))
	aZ = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	a0 = 14
	en = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aZ)>>(uint(a0)%32))&l)+uint32(_consts[82])))
	a1 = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	a2 = 6
	eo = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a1)>>(uint(a2)%32))&l)+uint32(_consts[83])))
	a3 = *(*int32)(unsafe.Add(a, uint32(aV)))
	a4 = 255
	a5 = 2
	ep = *(*int32)(unsafe.Add(a, uint32(a3&a4<<(uint(a5)%32))+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(aU))) = el ^ (em ^ (en ^ (eo ^ ep)))
	eq = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	er = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a3)>>(uint(aY)%32))&l)+uint32(_consts[81])))
	es = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aX)>>(uint(a0)%32))&l)+uint32(_consts[82])))
	et = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aZ)>>(uint(a2)%32))&l)+uint32(_consts[83])))
	eu = *(*int32)(unsafe.Add(a, uint32(a1&a4<<(uint(a5)%32))+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = eq ^ (er ^ (es ^ (et ^ eu)))
	ev = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	ew = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a1)>>(uint(aY)%32))&l)+uint32(_consts[81])))
	ex = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a3)>>(uint(a0)%32))&l)+uint32(_consts[82])))
	ey = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aX)>>(uint(a2)%32))&l)+uint32(_consts[83])))
	ez = *(*int32)(unsafe.Add(a, uint32(aZ&a4<<(uint(a5)%32))+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = ev ^ (ew ^ (ex ^ (ey ^ ez)))
	eA = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	eB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aZ)>>(uint(aY)%32))&l)+uint32(_consts[81])))
	eC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a1)>>(uint(a0)%32))&l)+uint32(_consts[82])))
	eD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a3)>>(uint(a2)%32))&l)+uint32(_consts[83])))
	eE = *(*int32)(unsafe.Add(a, uint32(aX&a4<<(uint(a5)%32))+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = eA ^ (eB ^ (eC ^ (eD ^ eE)))
	gC = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(H))) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(D))) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gH
	a6 = b + 288
	a7 = b + 48
	a8 = b + 32
	eF = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	ba = 22
	n = 1020
	eG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a9)>>(uint(ba)%32))&n)+uint32(_consts[81])))
	bb = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	bc = 14
	eH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bb)>>(uint(bc)%32))&n)+uint32(_consts[82])))
	bd = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	be = 6
	eI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bd)>>(uint(be)%32))&n)+uint32(_consts[83])))
	bf = *(*int32)(unsafe.Add(a, uint32(a7)))
	bg = 255
	bh = 2
	eJ = *(*int32)(unsafe.Add(a, uint32(bf&bg<<(uint(bh)%32))+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(a6))) = eF ^ (eG ^ (eH ^ (eI ^ eJ)))
	eK = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bf)>>(uint(ba)%32))&n)+uint32(_consts[81])))
	eM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a9)>>(uint(bc)%32))&n)+uint32(_consts[82])))
	eN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bb)>>(uint(be)%32))&n)+uint32(_consts[83])))
	eO = *(*int32)(unsafe.Add(a, uint32(bd&bg<<(uint(bh)%32))+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = eK ^ (eL ^ (eM ^ (eN ^ eO)))
	eP = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	eQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bd)>>(uint(ba)%32))&n)+uint32(_consts[81])))
	eR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bf)>>(uint(bc)%32))&n)+uint32(_consts[82])))
	eS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a9)>>(uint(be)%32))&n)+uint32(_consts[83])))
	eT = *(*int32)(unsafe.Add(a, uint32(bb&bg<<(uint(bh)%32))+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = eP ^ (eQ ^ (eR ^ (eS ^ eT)))
	eU = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	eV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bb)>>(uint(ba)%32))&n)+uint32(_consts[81])))
	eW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bd)>>(uint(bc)%32))&n)+uint32(_consts[82])))
	eX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bf)>>(uint(be)%32))&n)+uint32(_consts[83])))
	eY = *(*int32)(unsafe.Add(a, uint32(a9&bg<<(uint(bh)%32))+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = eU ^ (eV ^ (eW ^ (eX ^ eY)))
	gI = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(B))) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(z))) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b))) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gN
	bi = b + 288
	bj = b + 16
	eZ = *(*int32)(unsafe.Add(a, uint32(b)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	bl = 22
	o = 1020
	e0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(bl)%32))&o)+uint32(_consts[81])))
	bm = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	bn = 14
	e1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bm)>>(uint(bn)%32))&o)+uint32(_consts[82])))
	bo = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	bp = 6
	e2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bo)>>(uint(bp)%32))&o)+uint32(_consts[83])))
	bq = *(*int32)(unsafe.Add(a, uint32(bj)))
	br = 255
	bs = 2
	e3 = *(*int32)(unsafe.Add(a, uint32(bq&br<<(uint(bs)%32))+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(bi))) = eZ ^ (e0 ^ (e1 ^ (e2 ^ e3)))
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bq)>>(uint(bl)%32))&o)+uint32(_consts[81])))
	e6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(bn)%32))&o)+uint32(_consts[82])))
	e7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bm)>>(uint(bp)%32))&o)+uint32(_consts[83])))
	e8 = *(*int32)(unsafe.Add(a, uint32(bo&br<<(uint(bs)%32))+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = e4 ^ (e5 ^ (e6 ^ (e7 ^ e8)))
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fa = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bo)>>(uint(bl)%32))&o)+uint32(_consts[81])))
	fb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bq)>>(uint(bn)%32))&o)+uint32(_consts[82])))
	fc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(bp)%32))&o)+uint32(_consts[83])))
	fd = *(*int32)(unsafe.Add(a, uint32(bm&br<<(uint(bs)%32))+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = e9 ^ (fa ^ (fb ^ (fc ^ fd)))
	fe = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ff = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bm)>>(uint(bl)%32))&o)+uint32(_consts[81])))
	fg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bo)>>(uint(bn)%32))&o)+uint32(_consts[82])))
	fh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bq)>>(uint(bp)%32))&o)+uint32(_consts[83])))
	fi = *(*int32)(unsafe.Add(a, uint32(bk&br<<(uint(bs)%32))+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = fe ^ (ff ^ (fg ^ (fh ^ fi)))
	gO = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(f))) = gP
	fj = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = cI ^ fj
	fk = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cH ^ fk
	fl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = cG ^ fl
	fm = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = cF ^ fm
	fn = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = cE ^ fn
	bY = c + 164
	fo = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = cD ^ fo
	fp = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = cC ^ fp
	bZ = c + 172
	fq = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = cB ^ fq
	m.G0 = b + 320
	goto m
x:
	bK = l0 + s
	goto y
z:
	base.MemoryFill(m, bL, int32(0), bx)
	goto A
B:
	base.MemoryCopy(m, b+256, l1+s, p)
	goto C
D:
	base.MemoryFill(m, bL, int32(0), bx)
	goto E
F:
	base.MemoryCopy(m, bK, b+256, p)
	goto G
b:
	m.G0 = bw
	return bz
H:
	bz = 0
	goto b
c:
	if by == 0 {
		goto H
	}
	bv = by
	goto p
o:
	b6 = 0
	fJ = m.G0
	e = fJ - 16
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l3
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(b6)
	bu = b6
I:
	fK = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	fL = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b7 = fL + bu
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	fN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b8 = fN + bu
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	fP = fK | (fM ^ fO)
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(fP)
	fQ = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	b9 = 1
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(b7+b9))))
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(b8+b9))))
	fT = fQ | (fR ^ fS)
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(fT)
	ca = bu + 2
	if ca != 32 {
		bu = ca
		goto I
	}
	fU = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(fU)
	fV = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	cb = 1
	fW = fV - cb
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(fW)
	fX = int32(*(*uint16)(unsafe.Add(a, _consts[85])))
	fY = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	fZ = int32(uint32(fX)>>2) ^ int32(uint32(fY)>>15)
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(fZ)
	f0 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	by = f0 - cb
	goto c
n:
	b0 = 0
	fr = m.G0
	d = fr - 16
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l3
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(b0)
	bt = b0
J:
	fs = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	ft = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b1 = ft + bt
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	fv = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b2 = fv + bt
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	fx = fs | (fu ^ fw)
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(fx)
	fy = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	b3 = 1
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(b1+b3))))
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(b2+b3))))
	fB = fy | (fz ^ fA)
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(fB)
	b4 = bt + 2
	if b4 != 16 {
		bt = b4
		goto J
	}
	fC = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(fC)
	fD = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	b5 = 1
	fE = fD - b5
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(fE)
	fF = int32(*(*uint16)(unsafe.Add(a, _consts[85])))
	fG = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	fH = int32(uint32(fF)>>2) ^ int32(uint32(fG)>>15)
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(fH)
	fI = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	by = fI - b5
	goto c
}
func Fn27790(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var bg, cZ, e, bh, B, h, an, bi, bj, J, c0, ao, U, ap, bk, K int32
	var c1, c2, c3, c4, aq, v, bl, ar, bm, C, c5, bn, bo, f, c6, d int32
	var c, g, bp, bq, br, bs, bt, bu, bv, V, bw, bx, W, c7, c8, as int32
	var c9, at, au, da, db, by, bz, dc, dd, de, av, aw, bA, df, dg, o int32
	var bB, X, bC, bD, Y, dh, di, ax, dj, ay, az, dk, dl, bE, bF, dm int32
	var dn, do, aA, aB, bG, dp, dq, p, bH, bI, aC, dr, ds, dt, bJ, aD int32
	var du, Z, bK, D, aa, aE, bL, ab, bM, aF, aG, aH, bN, bO, bP, aI int32
	var bQ, l, dv, bR, L, N, aJ, aK, bS, bT, bU, aL, bV, bW, aM, aN int32
	var aO, aP, dw, bX, bY, dx, bZ, b0, dy, dz, b1, dA, dB, dC, aQ, dD int32
	var dE, ac, b2, b3, ad, dF, dG, aR, dH, aS, aT, dI, dJ, b4, b5, dK int32
	var dL, dM, aU, aV, b6, dN, dO, q, b7, dP, dQ, dR, b8, b9, ca, cb int32
	var dS, dT, dU, dV, dW, i, r, w, aW, dX, dY, dZ, d0, d1, d2, x int32
	var d3, cc, O, cd, y, ce, cf, E, ae, aX, cg, d4, ch, ci, cj, aY int32
	var af, d5, d6, d7, s, aZ, z, d8, F, d9, ck, P, cl, A, cm, cn int32
	var G, ag, a0, co, ea, cp, cq, cr, a1, ah, eb, ec, ed, t, a2, Q int32
	var cs, ee, ct, b, ef, cu, eg, eh, cv, ei, a3, cw, a4, a5, a6, a7 int32
	var cx, cy, H, j, a8, cz, ej, R, ek, el, cA, cB, cC, ai, u, cD int32
	var cE, cF, a9, aj, I, S, cG, T, cH, ak, ba, cI, cJ, cK, cL, em int32
	var cM int32
	var en, eo, ep, bb, bc, cN, cO, al, eq, cP, cQ, er, cR, am, bd, cS int64
	var cT, be, cU, es, et, eu, ev, ew, ex, bf, ey, cV, cW, cX, cY, ez int64
	var k, n int64
	bg = 0
	cZ = m.G0
	e = cZ - 128
	m.G0 = e
	if l1 != 0 {
		goto N
	}
	cM = bg
O:
	m.G0 = e + 128
	return cM
N:
	bh = l1 - 1
	B = l2
	h = bg
P:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if an != 37 {
		goto Q
	}
	bi = 0
	bj = 1
	J = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	switch J - 45 {
	case 0, 3:
		goto R
	case 1, 2:
		ao = bj
		U = bi
		ap = J
		goto s
	default:
	}
	if J != 95 {
		ao = bj
		U = bi
		ap = J
		goto s
	}
R:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+2)))
	ao = 2
	U = J
	ap = c0
s:
	bk = ap & 255
	K = B + ao + base.B2i32(bk == 43)
	c1 = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	if uint32(c1-48) <= 9 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = K
	aq = 0
	v = K
T:
	bl = 0
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	bm = ar - 67
	if 22 < uint32(bm) {
		C = bl
		goto n
	}
	if int32(1)<<(uint(bm)%32)&4194329 == 0 {
		C = bl
		goto n
	}
	if aq != 0 {
		C = aq
		goto n
	}
	C = base.B2i32(K != v)
n:
	switch ar - 69 {
	case 0, 10:
		goto U
	default:
		bn = v
		bo = ar
	}
V:
	f = e + 16
	c6 = m.G0
	d = c6 - 80
	m.G0 = d
	c = 48
	g = e + 124
	bp = base.I32_extend8_s(bo)
	switch bp - 37 {
	case 0:
		goto W
	default:
		b = 0
	case 28:
		goto X
	case 29:
		goto Y
	case 30:
		goto Z
	case 31:
		Q = 8415587
		goto k
	case 33:
		goto aa
	case 34, 66:
		goto ab
	case 35:
		goto ac
	case 36:
		goto ad
	case 40:
		goto ae
	case 45:
		goto af
	case 46:
		goto ag
	case 47:
		goto ah
	case 48:
		goto ai
	case 49:
		goto aj
	case 50:
		goto ak
	case 51:
		goto al
	case 52:
		goto am
	case 53:
		goto an
	case 60:
		goto ao
	case 61, 67:
		goto ap
	case 62:
		F = 131112
		goto m
	case 63:
		bu = c
		goto t
	case 64:
		goto aq
	case 69:
		goto ar
	case 72:
		goto as
	case 73:
		goto at
	case 75:
		goto au
	case 77:
		goto av
	case 78:
		goto aw
	case 79:
		goto ax
	case 80:
		goto ay
	case 82:
		goto az
	case 83:
		goto aA
	case 84:
		goto aB
	case 85:
		goto aC
	}
a:
	m.G0 = d + 80
	if b == 0 {
		ba = h
		cI = bh
		goto aD
	}
	if C == 0 {
		goto aE
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch cu - 43 {
	case 0, 2:
		goto aF
	default:
	}
	eg = *(*int32)(unsafe.Add(a, uint32(e)+124))
	a3 = b
	cw = cu
	a4 = eg
aG:
	if cw&255 != 48 {
		H = a3
		j = a4
		goto u
	}
	a5 = a3
	a6 = a4
aH:
	a7 = a5 + 1
	cx = int32(*(*int8)(unsafe.Add(a, uint32(a7))))
	if 9 < uint32(cx-48) {
		goto aI
	}
	cy = a6 - 1
	if cx == 48 {
		a5 = a7
		a6 = cy
		goto aH
	}
	H = a7
	j = cy
u:
	*(*int32)(unsafe.Add(a, uint32(e)+124)) = j
	a8 = 0
aJ:
	cz = a8 + 1
	ej = int32(*(*int8)(unsafe.Add(a, uint32(H+a8))))
	if uint32(ej-48) < 10 {
		a8 = cz
		goto aJ
	}
	if uint32(j) < uint32(C) {
		goto aK
	}
	R = j
aL:
	ek = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if ek < -1900 {
		goto aM
	}
	if bk != 43 {
		ai = R
		u = h
		goto v
	}
	el = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if el == 67 {
		goto aN
	}
	cA = 5
aO:
	if uint32(j^-1+R+cz) < uint32(cA) {
		ai = R
		u = h
		goto v
	}
	cB = 43
aP:
	*(*uint8)(unsafe.Add(a, uint32(l0+h))) = uint8(cB)
	cC = 1
	ai = R - cC
	u = h + cC
v:
	if uint32(ai) <= uint32(j) {
		aj = H
		I = u
		S = j
		goto o
	}
	if uint32(l1) <= uint32(u) {
		aj = H
		I = u
		S = j
		goto o
	}
	cD = ai + (j ^ -1)
	cE = bh - u
	if uint32(cD) < uint32(cE) {
		goto aQ
	}
	cF = cE
aR:
	a9 = cF + 1
	if a9 != 0 {
		goto aS
	}
aT:
	aj = H
	I = a9 + u
	S = j
o:
	cG = l1 - I
	if uint32(S) < uint32(cG) {
		goto aU
	}
	T = cG
aV:
	*(*int32)(unsafe.Add(a, uint32(e)+124)) = T
	if T != 0 {
		goto aW
	}
aX:
	cH = bn
	ak = T + I
aY:
	if uint32(ak) < uint32(l1) {
		B = cH + 1
		h = ak
		goto P
	}
	ba = ak
	cI = l1 - 1
aD:
	if l1 == ba {
		goto aZ
	}
	cJ = ba
a0:
	cK = cJ
	cL = 0
a1:
	em = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+cK))) = uint8(em)
	cM = cL
	goto O
a2:
	cK = h
	cL = h
	goto a1
Q:
	if an == 0 {
		goto a2
	}
	*(*uint8)(unsafe.Add(a, uint32(l0+h))) = uint8(an)
	cH = B
	ak = h + 1
	goto aY
S:
	c2 = Fn27939(m, K, e+12, 10)
	a = m.M
	c3 = m.ExcPending
	if c3 == 0 {
		c4 = *(*int32)(unsafe.Add(a, uint32(e)+12))
		aq = c2
		v = c4
		goto T
	}
i:
	return 0
U:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	bn = v + 1
	bo = c5
	goto V
k:
	cs = Fn27790(m, f, 100, Q, l3, l4)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cs
	if cs != 0 {
		goto a3
	}
	ct = 0
a4:
	b = ct
	goto a
m:
	if F == 14 {
		goto a5
	}
	P = F >> 16
	cl = 65535
	A = F & cl
	if A != cl {
		goto w
	}
	if 5 < P {
		goto w
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l4+P<<2)))
	if cm != 0 {
		goto a6
	}
	cn = 9128942
a7:
	a2 = cn
x:
	Q = a2
	goto k
av:
	F = 131115
	goto m
j:
	d8 = Fn27955(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g))) = d8
	b = z
	goto a
l:
	if x == 14 {
		goto a8
	}
	O = x >> 16
	cd = 65535
	y = x & cd
	if y != cd {
		goto y
	}
	if 5 < O {
		goto y
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l4+O<<2)))
	if ce != 0 {
		goto a9
	}
	cf = 9128942
ba:
	aZ = cf
z:
	z = aZ
	goto j
bb:
	x = bq | 131072
	goto l
c:
	if U != 0 {
		goto bc
	}
	aW = w
bd:
	if aW != 95 {
		goto be
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = r
	dZ = Fn27917(m, f, 100, 8885476, d+32)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dZ
	b = f
	goto a
b:
	r = 2
	n = k
	w = i
	goto c
bf:
	ez = base.I64_rem_s(al, int64(100))
	i = c
	k = ez
	goto b
W:
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	b = 9272221
	goto a
an:
	dV = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	if dV < 0 {
		goto bg
	}
	dW = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	z = dW
	goto j
aC:
	dR = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	if dR < 0 {
		goto bh
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	b9 = 3600
	ca = base.I32_div_s(b8, b9)
	cb = 100
	dS = base.I32_div_s(base.I32_extend16_s(b8-ca*b9), int32(60))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = ca*cb + base.I32_extend16_s(dS)
	dT = Fn27917(m, f, cb, 8948826, d - -64)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dT
	b = f
	goto a
am:
	cX = int64(*(*int32)(unsafe.Add(a, uint32(l3)+20)))
	cY = cX + 1900
	if cX < 8100 {
		goto bi
	}
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = cY
	dP = Fn27917(m, f, 100, 8885488, d+48)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dP
	b = f
	goto a
aB:
	ey = int64(*(*int32)(unsafe.Add(a, uint32(l3)+20)))
	cV = base.I64_rem_s(ey+1900, int64(100))
	cW = cV >> 63
	i = c
	k = cV ^ cW - cW
	goto b
al:
	F = 131114
	goto m
aA:
	F = 131113
	goto m
p:
	r = 1
	n = bf
	w = c
	goto c
az:
	ex = int64(*(*int32)(unsafe.Add(a, uint32(l3)+24)))
	bf = ex
	goto p
aj:
	ac = 53
	b2 = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	b3 = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	ad = 7
	dF = base.I32_rem_u_s(b3+6, ad)
	dG = base.I32_div_u_s(b2-dF+ad, ad)
	aR = b3 - b2
	dH = base.I32_rem_u_s(aR+369, ad)
	aS = dG + base.B2i32(uint32(dH) < 3)
	if aS != ac {
		goto bj
	}
	dM = base.I32_rem_u_s(aR+371, int32(7))
	switch dM - 3 {
	case 0:
		goto bk
	case 1:
		q = ac
		goto d
	default:
	}
A:
	q = 1
d:
	b7 = q
bl:
	i = c
	k = base.I64_extend_i32_u(b7)
	goto b
ak:
	dB = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	dC = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	aQ = 7
	dD = base.I32_rem_u_s(dC+6, aQ)
	dE = base.I32_div_u_s(dB-dD+aQ, aQ)
	i = c
	k = base.I64_extend_i32_u(dE)
	goto b
ai:
	dy = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	dz = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	b1 = 7
	dA = base.I32_div_u_s(dy-dz+b1, b1)
	i = c
	k = base.I64_extend_i32_u(dA)
	goto b
ay:
	bZ = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	if bZ != 0 {
		goto bm
	}
	b0 = 7
bn:
	bf = base.I64_extend_i32_s(b0)
	goto p
ah:
	Q = 9051582
	goto k
ax:
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	b = 9355640
	goto a
ag:
	ew = int64(*(*int32)(unsafe.Add(a, uint32(l3))))
	i = c
	k = ew
	goto b
aw:
	aD = 0
	du = m.G0
	Z = du - 16
	m.G0 = Z
	cR = int64(*(*int32)(unsafe.Add(a, uint32(l3)+20)))
	bK = 12
	D = Z + bK
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if uint32(bK) <= uint32(aa) {
		goto bo
	}
	am = cR
	aF = aa
bp:
	if uint64(am-2) <= 136 {
		goto bq
	}
	bd = am - 100
	cS = 400
	cT = base.I64_div_s(bd, cS)
	be = bd - cT*cS
	bQ = base.I32_wrap_i64(be)
	if be < 0 {
		goto br
	}
	l = bQ
bs:
	if l != 0 {
		goto bt
	}
	aJ = aD
	aK = 1
bu:
	if D != 0 {
		aL = aK
		bV = aJ
		bW = aD
		goto B
	}
	aM = aK
	aN = aJ
	aO = aD
C:
	cU = bd*31536000 + base.I64_extend_i32_s(aO+(aN*24+(base.I32_wrap_i64(be>>63)+base.I32_wrap_i64(cT))*97)-aM)*86400 + 946771200
bv:
	aP = *(*int32)(unsafe.Add(a, uint32(aF<<2)+uint32(_consts[86])))
	dw = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if dw != 0 {
		goto bw
	}
	bX = aP
bx:
	if 1 < aF {
		goto by
	}
	bY = aP
bz:
	dx = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	es = int64(*(*int32)(unsafe.Add(a, uint32(l3)+8)))
	et = int64(*(*int32)(unsafe.Add(a, uint32(l3)+4)))
	eu = int64(*(*int32)(unsafe.Add(a, uint32(l3))))
	m.G0 = Z + 16
	ev = int64(*(*int32)(unsafe.Add(a, uint32(l3)+36)))
	bf = eu + (cU + base.I64_extend_i32_s(bY) + base.I64_extend_i32_s(dx-1)*86400 + es*3600 + et*60) - ev
	goto p
af:
	Q = 9078040
	goto k
au:
	dt = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 11 < dt {
		goto bA
	}
	bJ = 131110
bB:
	x = bJ
	goto l
at:
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	b = 9355080
	goto a
ae:
	er = int64(*(*int32)(unsafe.Add(a, uint32(l3)+4)))
	i = c
	k = er
	goto b
as:
	ds = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	i = c
	k = base.I64_extend_i32_s(ds + 1)
	goto b
ar:
	dr = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	r = 3
	n = base.I64_extend_i32_s(dr + 1)
	w = c
	goto c
ad:
	bI = 2
	aC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aC == 0 {
		goto bC
	}
	cP = base.I64_extend_i32_s(aC)
	if 12 < aC {
		goto bD
	}
	cQ = cP
bE:
	r = bI
	n = cQ
	w = c
	goto c
ac:
	eq = int64(*(*int32)(unsafe.Add(a, uint32(l3)+8)))
	i = c
	k = eq
	goto b
ab:
	bb = int64(*(*int32)(unsafe.Add(a, uint32(l3)+20)))
	bc = bb + 1900
	bv = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	if bv <= 2 {
		goto bF
	}
	if uint32(bv) < 361 {
		al = bc
		goto D
	}
	X = 53
	bC = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	bD = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	Y = 7
	dh = base.I32_rem_u_s(bD+6, Y)
	di = base.I32_div_u_s(bC-dh+Y, Y)
	ax = bD - bC
	dj = base.I32_rem_u_s(ax+369, Y)
	ay = di + base.B2i32(uint32(dj) < 3)
	if ay != X {
		goto bG
	}
	do = base.I32_rem_u_s(ax+371, int32(7))
	switch do - 3 {
	case 0:
		goto bH
	case 1:
		p = X
		goto e
	default:
	}
E:
	p = 1
e:
	bH = p
bI:
	if bH == 1 {
		goto bJ
	}
	cO = bc
bK:
	al = cO
D:
	if bp == 103 {
		goto bf
	}
	r = 4
	n = al
	w = c
	goto c
aa:
	Q = 8952609
	goto k
t:
	ep = int64(*(*int32)(unsafe.Add(a, uint32(l3)+12)))
	i = bu
	k = ep
	goto b
aq:
	bu = 95
	goto t
Z:
	en = int64(*(*int32)(unsafe.Add(a, uint32(l3)+20)))
	eo = base.I64_div_s(en+1900, int64(100))
	i = c
	k = eo
	goto b
Y:
	bt = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if 11 < uint32(bt) {
		z = 9225772
		goto j
	}
	x = bt + 131098
	goto l
ap:
	bs = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if 11 < uint32(bs) {
		z = 9225772
		goto j
	}
	x = bs + 131086
	goto l
X:
	br = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	if 6 < uint32(br) {
		z = 9225772
		goto j
	}
	x = br + 131079
	goto l
ao:
	bq = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	if uint32(bq) <= 6 {
		goto bb
	}
	z = 9225772
	goto j
bF:
	V = 53
	bw = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	bx = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	W = 7
	c7 = base.I32_rem_u_s(bx+6, W)
	c8 = base.I32_div_u_s(bw-c7+W, W)
	as = bx - bw
	c9 = base.I32_rem_u_s(as+369, W)
	at = c8 + base.B2i32(uint32(c9) < 3)
	if at != V {
		goto bL
	}
	de = base.I32_rem_u_s(as+371, int32(7))
	switch de - 3 {
	case 0:
		goto bM
	case 1:
		o = V
		goto f
	default:
	}
F:
	o = 1
f:
	bB = o
bN:
	if bB == 1 {
		goto bO
	}
	cN = bb + 1899
bP:
	al = cN
	goto D
bL:
	if at != 0 {
		o = at
		goto f
	}
	au = 52
	da = base.I32_rem_u_s(as+6, int32(7))
	switch da - 4 {
	case 0:
	case 1:
		goto bQ
	default:
		o = au
		goto f
	}
G:
	bB = 53
	goto bN
bQ:
	db = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	by = base.I32_rem_s(db, int32(400))
	if by&3 != 1 {
		o = au
		goto f
	}
	bz = (by + 1899) & 65535
	dc = base.I32_rem_u_s(bz, int32(400))
	dd = base.I32_rem_u_s(bz, int32(100))
	if dd != 0 {
		goto G
	}
	if dc != 0 {
		o = au
		goto f
	}
	goto G
bM:
	av = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if 2147481747 < av {
		goto bR
	}
	aw = av
bS:
	if aw&3 != 0 {
		goto F
	}
	bA = aw + 1900
	df = base.I32_rem_s(bA, int32(400))
	dg = base.I32_rem_s(bA, int32(100))
	if dg != 0 {
		o = V
		goto f
	}
	if df == 0 {
		o = V
		goto f
	}
	goto F
bR:
	aw = av - 2000
	goto bS
bO:
	cN = bc
	goto bP
bG:
	if ay != 0 {
		p = ay
		goto e
	}
	az = 52
	dk = base.I32_rem_u_s(ax+6, int32(7))
	switch dk - 4 {
	case 0:
	case 1:
		goto bT
	default:
		p = az
		goto e
	}
H:
	bH = 53
	goto bI
bT:
	dl = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	bE = base.I32_rem_s(dl, int32(400))
	if bE&3 != 1 {
		p = az
		goto e
	}
	bF = (bE + 1899) & 65535
	dm = base.I32_rem_u_s(bF, int32(400))
	dn = base.I32_rem_u_s(bF, int32(100))
	if dn != 0 {
		goto H
	}
	if dm != 0 {
		p = az
		goto e
	}
	goto H
bH:
	aA = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if 2147481747 < aA {
		goto bU
	}
	aB = aA
bV:
	if aB&3 != 0 {
		goto E
	}
	bG = aB + 1900
	dp = base.I32_rem_s(bG, int32(400))
	dq = base.I32_rem_s(bG, int32(100))
	if dq != 0 {
		p = X
		goto e
	}
	if dp == 0 {
		p = X
		goto e
	}
	goto E
bU:
	aB = aA - 2000
	goto bV
bJ:
	cO = bb + 1901
	goto bK
bC:
	r = bI
	n = 12
	w = c
	goto c
bD:
	cQ = cP - 12
	goto bE
bA:
	bJ = 131111
	goto bB
bo:
	aE = 12
	bL = base.I32_div_s(aa, aE)
	ab = aa - bL*aE
	if ab < 0 {
		goto bW
	}
	bM = ab
bX:
	am = base.I64_extend_i32_s(bL+ab>>31) + cR
	aF = bM
	goto bp
bW:
	bM = ab + aE
	goto bX
bq:
	aG = base.I32_wrap_i64(am)
	aH = (aG - 68) >> 2
	if aG&3 == 0 {
		goto bY
	}
	if D == 0 {
		aI = aH
		goto I
	}
	bO = aH
	bP = 0
bZ:
	*(*int32)(unsafe.Add(a, uint32(D))) = bP
	aI = bO
I:
	cU = base.I64_extend_i32_s(aG*31536000 + aI*86400 + 2087447296)
	goto bv
bY:
	bN = aH - 1
	if D == 0 {
		aI = bN
		goto I
	}
	bO = bN
	bP = 1
	goto bZ
B:
	*(*int32)(unsafe.Add(a, uint32(D))) = aL
	aM = aL
	aN = bV
	aO = bW
	goto C
b0:
	bS = int32(uint32(N) >> 2)
	bT = 0
	bU = base.B2i32(N&3 == bT)
	if D == bT {
		aM = bU
		aN = L
		aO = bS
		goto C
	}
	aL = bU
	bV = L
	bW = bS
	goto B
br:
	l = bQ + 400
	goto bs
bt:
	if 200 <= l {
		goto b1
	}
	dv = base.B2i32(99 < l)
	if 99 < l {
		goto b2
	}
	bR = l
b3:
	L = dv
	N = bR
J:
	if N != 0 {
		goto b0
	}
	aJ = L
	aK = 0
	goto bu
b1:
	if !(300 <= uint32(l)) {
		L = 2
		N = l - 200
		goto J
	}
	L = 3
	N = l - 300
	goto J
b2:
	bR = l - 100
	goto b3
bw:
	bX = aP + 86400
	goto bx
by:
	bY = bX
	goto bz
bm:
	b0 = bZ
	goto bn
bj:
	if aS != 0 {
		q = aS
		goto d
	}
	aT = 52
	dI = base.I32_rem_u_s(aR+6, int32(7))
	switch dI - 4 {
	case 0:
	case 1:
		goto b4
	default:
		q = aT
		goto d
	}
K:
	b7 = 53
	goto bl
b4:
	dJ = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	b4 = base.I32_rem_s(dJ, int32(400))
	if b4&3 != 1 {
		q = aT
		goto d
	}
	b5 = (b4 + 1899) & 65535
	dK = base.I32_rem_u_s(b5, int32(400))
	dL = base.I32_rem_u_s(b5, int32(100))
	if dL != 0 {
		goto K
	}
	if dK != 0 {
		q = aT
		goto d
	}
	goto K
bk:
	aU = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if 2147481747 < aU {
		goto b5
	}
	aV = aU
b6:
	if aV&3 != 0 {
		goto A
	}
	b6 = aV + 1900
	dN = base.I32_rem_s(b6, int32(400))
	dO = base.I32_rem_s(b6, int32(100))
	if dO != 0 {
		q = ac
		goto d
	}
	if dN == 0 {
		q = ac
		goto d
	}
	goto A
b5:
	aV = aU - 2000
	goto b6
bi:
	r = 4
	n = cY
	w = c
	goto c
bh:
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	b = 9355702
	goto a
bg:
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	b = 9355702
	goto a
b7:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	d1 = Fn27917(m, f, 100, 8885469, d)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = d1
	b = f
	goto a
bc:
	aW = U
	goto bd
be:
	if aW != 45 {
		goto b7
	}
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = n
	dX = Fn27917(m, f, 100, 8886096, d+16)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dX
	b = f
	goto a
a8:
	d3 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if d3 != 0 {
		goto b8
	}
	cc = 9088660
b9:
	aZ = cc
	goto z
b8:
	cc = 9164328
	goto b9
y:
	E = 9355702
	switch O - 1 {
	case 0:
		goto ca
	case 1:
		goto cb
	default:
		s = E
	case 3:
		goto cc
	case 4:
		goto cd
	}
g:
	aZ = s
	goto z
a9:
	cf = ce + 8
	goto ba
L:
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if d5 == 0 {
		s = af
		goto g
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(l4+O<<2)))
	d7 = Fn27816(m, af, d6)
	a = m.M
	s = d7
	goto g
q:
	if y != 0 {
		goto ce
	}
	aY = ae
cf:
	if O == 1 {
		s = aY
		goto g
	}
	af = aY
	goto L
cd:
	if 3 < uint32(y) {
		s = E
		goto g
	}
	ae = 24599504
	goto q
cc:
	if y == 0 {
		af = E
		goto L
	}
	s = E
	goto g
cb:
	if 49 < uint32(y) {
		s = E
		goto g
	}
	ae = 24599184
	goto q
ca:
	if 1 < uint32(y) {
		s = E
		goto g
	}
	ae = 24599172
	goto q
ce:
	aX = ae
	cg = y
cg:
	d4 = Fn27955(m, aX)
	a = m.M
	ch = 1
	ci = d4 + aX + ch
	cj = cg - ch
	if cj != 0 {
		aX = ci
		cg = cj
		goto cg
	}
	aY = ci
	goto cf
a5:
	d9 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if d9 != 0 {
		goto ch
	}
	ck = 9088660
ci:
	a2 = ck
	goto x
ch:
	ck = 9164328
	goto ci
w:
	G = 9355702
	switch P - 1 {
	case 0:
		goto cj
	case 1:
		goto ck
	default:
		t = G
	case 3:
		goto cl
	case 4:
		goto cm
	}
h:
	a2 = t
	goto x
a6:
	cn = cm + 8
	goto a7
M:
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if eb == 0 {
		t = ah
		goto h
	}
	ec = *(*int32)(unsafe.Add(a, uint32(l4+P<<2)))
	ed = Fn27816(m, ah, ec)
	a = m.M
	t = ed
	goto h
r:
	if A != 0 {
		goto cn
	}
	a1 = ag
co:
	if P == 1 {
		t = a1
		goto h
	}
	ah = a1
	goto M
cm:
	if 3 < uint32(A) {
		t = G
		goto h
	}
	ag = 24599504
	goto r
cl:
	if A == 0 {
		ah = G
		goto M
	}
	t = G
	goto h
ck:
	if 49 < uint32(A) {
		t = G
		goto h
	}
	ag = 24599184
	goto r
cj:
	if 1 < uint32(A) {
		t = G
		goto h
	}
	ag = 24599172
	goto r
cn:
	a0 = ag
	co = A
cp:
	ea = Fn27955(m, a0)
	a = m.M
	cp = 1
	cq = ea + a0 + cp
	cr = co - cp
	if cr != 0 {
		a0 = cq
		co = cr
		goto cp
	}
	a1 = cq
	goto co
a3:
	ct = f
	goto a4
aE:
	ef = *(*int32)(unsafe.Add(a, uint32(e)+124))
	aj = b
	I = h
	S = ef
	goto o
aF:
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	cv = 1
	ei = *(*int32)(unsafe.Add(a, uint32(e)+124))
	a3 = b + cv
	cw = eh
	a4 = ei - cv
	goto aG
aI:
	H = a5
	j = a6
	goto u
aK:
	R = C
	goto aL
aM:
	cB = 45
	goto aP
aN:
	cA = 3
	goto aO
aQ:
	cF = cD
	goto aR
aS:
	base.MemoryFill(m, l0+u, int32(48), a9)
	goto aT
aU:
	T = S
	goto aV
aW:
	base.MemoryCopy(m, l0+I, aj, T)
	goto aX
aZ:
	cJ = cI
	goto a0
}
