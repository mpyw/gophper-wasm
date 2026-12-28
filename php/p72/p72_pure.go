//go:build !arm64 && !amd64

package p72

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p71"
	"unsafe"
)

func Fn646(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var h, a7, b, o, ai, a8, a9, D, ba, x, bb, bc, bd, f, aj, ak int32
	var Q, al, am, an, be, y, R, S, ao, ap, r, aq, ar, as, bf, s int32
	var d, at, bg, bh, bi, bj, au, bk, e, T, bl, av, U, bm, bn, aw int32
	var c, k, l, bo, V, bp, bq, br, E, bs, bt, bu, bv, bw, t, F int32
	var G, ax, bx, ay, i, g, W, p, by, bz, X, az, bA, bB, aA, bC int32
	var bD, bE, bF, aB, bG, Y, H, aC, bH, bI, bJ, bK, bL, aD, aE, aF int32
	var bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, Z, I, aG, J, bX int32
	var aH, aI, u, z, bY, aJ, bZ, b0, b1, b2, K, b3, aK, aa, b4, b5 int32
	var b6, b7, aL, ab, b8, b9, ac, A, B, ca, aM, cb, cc, cd, L, aN int32
	var C, ce, aO, aP, cf, cg, ch, ci, cj, ck, cl, cm, cn, aQ, j, v int32
	var co, cp, cq, N, cr, cs, ad, aR, ct, aS, aT, cu, cv, cw, cx, cy int32
	var n, cz, cA, ae, aU, cB, cC, aV, cD, cE, cF, cG, af, aW, aX, aY int32
	var O, q, w, cH, cI, P, aZ, ag, cJ, a0, cK, cL, cM, a1, cN, cO int32
	var cP, cQ, a2, a3, ah, a4, cR, cS, cT, cU, a5, cV, cW, cX, cY, cZ int32
	var c0, a6 int32
	_, _, _, _, _, _, _, _, _ = bQ, b5, cc, ch, cl, cL, cP, cT, cX
	h = 0
	a7 = m.G0
	b = a7 - 32
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l3 == h {
		f = h
		goto l
	}
	ai = Fn11253(m)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	if a9 != 10 {
		goto u
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)))
	ba = *(*int32)(unsafe.Add(a, uint32(D)+24))
	if ba != 0 {
		goto v
	}
	x = D + 8
w:
	Fn11797(m, x)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(x))) = ai
	f = x
l:
	if l5 != 0 {
		goto x
	}
	al = h
	am = h
y:
	y = al
	R = l4
	S = am
z:
	ao = 0
	if uint32(ao-l6) <= uint32(o) {
		goto A
	}
	ap = ao
B:
	if l6 < 0 {
		goto C
	}
	r = l6
D:
	if uint32(o) < uint32(r) {
		goto E
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f == 0 {
		s = h
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ar == 0 {
		s = h
		goto h
	}
	as = Fn647(m, ar, l0)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if as != 0 {
		s = as
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
b:
	m.G0 = b + 32
	return
a:
	return
v:
	bc = Fn9640(m, D, ai)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc == -1 {
		goto b
	}
	f = D + 8
	goto l
u:
	x = l3
	goto w
F:
	if l4 != 0 {
		goto G
	}
	an = 1
H:
	if an == 0 {
		y = aj
		R = Q
		S = ak
		goto z
	}
	Fn9533(m, 4, 8470245, 0)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto b
x:
	aj = l5 & 512
	ak = l5 & 256
	Q = l5 & 255
	if Q != 0 {
		goto F
	}
	al = aj
	am = ak
	goto y
G:
	an = l4 & base.B2i32(2 < uint32(Q))
	goto H
A:
	ap = l6 + o
	goto B
C:
	r = ap
	goto D
E:
	*(*int32)(unsafe.Add(a, _consts[0])) = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	goto b
h:
	d = aq + 1
	*(*int32)(unsafe.Add(a, _consts[0])) = 0
	at = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	if at != 0 {
		goto m
	}
	if 32 < uint32(d) {
		goto m
	}
	bg = 1
	*(*uint8)(unsafe.Add(a, _consts[1])) = uint8(bg)
	bh = *(*int32)(unsafe.Add(a, _consts[2]))
	e = bh
I:
	if l4 == 0 {
		c = h
		goto e
	}
	if f == 0 {
		c = h
		goto e
	}
	if R != 1 {
		c = h
		goto e
	}
	T = Fn9488(m, d, 4, 0)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if d == 0 {
		c = T
		goto e
	}
	av = d
	U = T
J:
	bm = Fn11253(m)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bm
	aw = av - 1
	if aw != 0 {
		av = aw
		U = U + 4
		goto J
	}
	c = T
e:
	k = l1 + 16
	l = e + 56
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	if bo&8 == 0 {
		E = 1073741824
		goto i
	}
	V = 0
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if bp&2 == V {
		E = V
		goto i
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if bq != r {
		goto K
	}
L:
	E = 1073741824
i:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)))
	bt = *(*int32)(unsafe.Add(a, _consts[3]))
	bu = Fn624(m, bs, k, o, r, E, e, bt)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, _consts[4]))
	if bw != 0 {
		n = h
		goto c
	}
	t = bu
	F = h
	G = h
M:
	if t < 0 {
		goto N
	}
	if t == 0 {
		goto O
	}
	ay = t
P:
	i = ay
	g = F
	W = G
Q:
	p = W + 1
	if f == 0 {
		j = g
		goto f
	}
	by = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(by) < uint32(bz) {
		goto R
	}
	if l4 != 0 {
		goto S
	}
	bS = *(*int32)(unsafe.Add(a, uint32(f)))
	bT = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bU = Fn649(m, bS, k, l, s, d, i, bT, l5)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if bU == -1 {
		n = g
		goto c
	}
	q = g
	w = p
d:
	cH = *(*int32)(unsafe.Add(a, _consts[2]))
	if cH != e {
		goto T
	}
U:
	*(*uint8)(unsafe.Add(a, _consts[1])) = uint8(at)
	if c == 0 {
		goto n
	}
	if s != 0 {
		goto V
	}
	if d == 0 {
		goto j
	}
	ah = c
	a4 = d
W:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	cR = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(b))) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(f)))
	cT = Fn11301(m, cS, b)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	a5 = a4 - 1
	if a5 != 0 {
		ah = ah + 4
		a4 = a5
		goto W
	}
j:
	Fn9438(m, c)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	if q == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	cW = *(*int32)(unsafe.Add(a, uint32(f)))
	cX = Fn11292(m, cW, 9085182, 4, b)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
n:
	cZ = *(*int32)(unsafe.Add(a, _consts[0]))
	if cZ == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	goto b
m:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)))
	bj = *(*int32)(unsafe.Add(a, _consts[5]))
	au = Fn621(m, bi, bj)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if au != 0 {
		e = au
		goto I
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	goto b
K:
	br = int32(*(*int8)(unsafe.Add(a, uint32(k+r))))
	if br < -64 {
		E = V
		goto i
	}
	goto L
o:
	switch af + 53 {
	case 0:
		goto Y
	default:
	case 6:
		O = 2
		goto k
	case 17:
		goto Z
	}
	if uint32(af+23) < 21 {
		goto aa
	}
	aY = 1
ab:
	O = aY
k:
	*(*int32)(unsafe.Add(a, _consts[0])) = O
	q = aW
	w = aX
	goto d
N:
	if t == -1 {
		q = F
		w = G
		goto d
	}
	af = t
	aW = F
	aX = G
	goto o
c:
	cz = *(*int32)(unsafe.Add(a, _consts[2]))
	if cz != e {
		goto ac
	}
ad:
	if c != 0 {
		goto ae
	}
af:
	if n != 0 {
		goto ag
	}
ah:
	if f == 0 {
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn11315(m, cF)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	goto b
ai:
	n = j
	goto c
O:
	ax = 0
	Fn8924(m, ax, 8, 8535820, ax)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	ay = d
	goto P
p:
	if l4 == 0 {
		q = j
		w = p
		goto d
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l0)))
	cv = *(*int32)(unsafe.Add(a, _consts[3]))
	cw = Fn624(m, cu, k, o, aT, 1073741824, e, cv)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, _consts[4]))
	if cy == 0 {
		t = cw
		F = j
		G = p
		goto M
	}
	goto ai
aj:
	if N != -1 {
		goto ak
	}
	if uint32(o) <= uint32(v) {
		q = j
		w = p
		goto d
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	if cs&8 != 0 {
		goto al
	}
	aS = 1
am:
	aT = aS + v
	goto p
f:
	v = *(*int32)(unsafe.Add(a, uint32(l)+4))
	co = *(*int32)(unsafe.Add(a, uint32(l)))
	if v != co {
		aT = v
		goto p
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l0)))
	cq = *(*int32)(unsafe.Add(a, _consts[3]))
	N = Fn624(m, cp, k, o, v, -1073741816, e, cq)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if 0 <= N {
		goto an
	}
	goto aj
R:
	if c != 0 {
		goto ao
	}
ap:
	if g != 0 {
		goto aq
	}
ar:
	bE = *(*int32)(unsafe.Add(a, _consts[2]))
	if bE != e {
		goto as
	}
at:
	aB = 0
	Fn8924(m, aB, 2, 8922710, aB)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	goto b
ao:
	if d != 0 {
		goto au
	}
av:
	Fn9438(m, c)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto ap
au:
	X = c
	az = d
aw:
	bA = *(*int32)(unsafe.Add(a, uint32(X)))
	Fn11314(m, bA)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	aA = az - 1
	if aA != 0 {
		X = X + 4
		az = aA
		goto aw
	}
	goto av
aq:
	Fn11314(m, g)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto ar
as:
	Fn622(m, e)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto at
g:
	ab = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if ab != 0 {
		goto ax
	}
	L = g
ay:
	if uint32(d) <= uint32(i) {
		j = L
		goto f
	}
	aN = aq + 1 - i
	C = c + i<<2
az:
	if S != 0 {
		goto aA
	}
	if y != 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 6
	cj = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(b))) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(C)))
	cl = Fn11301(m, ck, b)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
q:
	cn = *(*int32)(unsafe.Add(a, _consts[4]))
	if cn != 0 {
		n = L
		goto c
	}
	aQ = aN - 1
	if aQ != 0 {
		aN = aQ
		C = C + 4
		goto az
	}
	j = L
	goto f
aC:
	Z = c
	I = l
	aG = i
aD:
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if J == -1 {
		goto aE
	}
	aH = J + k
	aI = *(*int32)(unsafe.Add(a, uint32(I+4)))
	u = aI - J
	if 2 <= uint32(u) {
		goto aF
	}
	if J == aI {
		goto aG
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1<<2)+uint32(_consts[7])))
	K = b2
r:
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+4)))
	if b3&64 != 0 {
		goto aH
	}
	aK = 262
aI:
	aa = aK
s:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aa
	b4 = *(*int32)(unsafe.Add(a, uint32(Z)))
	b5 = Fn11301(m, b4, b)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, _consts[4]))
	if b7 != 0 {
		n = g
		goto c
	}
	aL = aG - 1
	if aL != 0 {
		Z = Z + 4
		I = I + 8
		aG = aL
		goto aD
	}
	goto g
aJ:
	Fn11796(m, b+16)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	n = g
	goto c
S:
	if R == 1 {
		goto aK
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aF = Fn11256(m, i+base.B2i32(aE != 0))
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aF
	bN = Fn649(m, aF, k, l, s, d, i, aE, l5)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if bN == -1 {
		goto aJ
	}
	bP = *(*int32)(unsafe.Add(a, uint32(f)))
	bQ = Fn11301(m, bP, b+16)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	j = g
	goto f
aK:
	if S != 0 {
		goto aL
	}
	if i != 0 {
		goto aC
	}
	goto g
aL:
	if i == 0 {
		goto g
	}
	Y = c
	H = l
	aC = i
aM:
	bH = *(*int32)(unsafe.Add(a, uint32(Y)))
	bI = *(*int32)(unsafe.Add(a, uint32(H)))
	bJ = *(*int32)(unsafe.Add(a, uint32(H+4)))
	Fn648(m, bH, k, bI, bJ, 0, y)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, _consts[4]))
	if bL != 0 {
		n = g
		goto c
	}
	aD = aC - 1
	if aD != 0 {
		Y = Y + 4
		H = H + 8
		aC = aD
		goto aM
	}
	goto g
aE:
	if y != 0 {
		aa = 1
		goto s
	}
	bX = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(b))) = bX
	aa = 6
	goto s
aF:
	z = Fn9488(m, u, 1, 24)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(z))) = 94489280513
	aJ = z + 16
	if u != 0 {
		goto aN
	}
aO:
	bZ = 0
	*(*uint8)(unsafe.Add(a, uint32(u+aJ))) = uint8(bZ)
	K = z
	goto r
aN:
	base.MemoryCopy(m, aJ, aH, u)
	goto aO
aG:
	b0 = *(*int32)(unsafe.Add(a, _consts[6]))
	K = b0
	goto r
aH:
	aK = 6
	goto aI
ax:
	if g == 0 {
		goto aP
	}
	ac = g
aQ:
	A = Fn27955(m, ab)
	a = m.M
	B = Fn9485(m, A&-8+24)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(B))) = 94489280513
	aM = B + 16
	if A != 0 {
		goto aR
	}
aS:
	cb = 0
	*(*uint8)(unsafe.Add(a, uint32(A+aM))) = uint8(cb)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	cc = Fn11299(m, ac, W, b)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	L = ac
	goto ay
aP:
	b8 = Fn11253(m)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ac = b8
	goto aQ
aR:
	base.MemoryCopy(m, aM, ab, A)
	goto aS
aA:
	ce = *(*int32)(unsafe.Add(a, uint32(C)))
	aO = 0
	aP = -1
	Fn648(m, ce, aO, aP, aP, aO, y)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto q
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	cg = *(*int32)(unsafe.Add(a, uint32(C)))
	ch = Fn11301(m, cg, b)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto q
an:
	if l4 != 0 {
		i = N
		g = j
		W = p
		goto Q
	}
	q = j
	w = p
	goto d
ak:
	af = N
	aW = j
	aX = p
	goto o
al:
	ad = 0
aT:
	aR = ad + 1
	ct = int32(*(*int8)(unsafe.Add(a, uint32(ad+(v+(l1+17))))))
	if ct < -64 {
		ad = aR
		goto aT
	}
	aS = aR
	goto am
ac:
	Fn622(m, e)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto ad
ae:
	if d != 0 {
		goto aU
	}
aV:
	Fn9438(m, c)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	goto af
aU:
	ae = c
	aU = d
aW:
	cB = *(*int32)(unsafe.Add(a, uint32(ae)))
	Fn11314(m, cB)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	aV = aU - 1
	if aV != 0 {
		ae = ae + 4
		aU = aV
		goto aW
	}
	goto aV
ag:
	Fn11314(m, n)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	goto ah
Z:
	O = 5
	goto k
Y:
	O = 3
	goto k
aa:
	aY = 4
	goto ab
T:
	Fn622(m, e)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto U
V:
	if d == 0 {
		goto j
	}
	P = c
	aZ = d
	ag = s
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	cJ = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(b))) = cJ
	a0 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if a0 != 0 {
		goto aY
	}
aZ:
	cO = *(*int32)(unsafe.Add(a, uint32(f)))
	cP = Fn11301(m, cO, b)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	a2 = 4
	a3 = aZ - 1
	if a3 != 0 {
		P = P + a2
		aZ = a3
		ag = ag + a2
		goto aX
	}
	goto j
aY:
	cK = *(*int32)(unsafe.Add(a, uint32(f)))
	cL = Fn11285(m, cK, a0, b)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(P)))
	cN = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = cN + 1
	goto aZ
X:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	if c0&8 == 0 {
		goto t
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if a6&64|r != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = a6 | 512
t:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l2))) = w
	goto b
}
func Fn994(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aU, b, aa, q, aV, ab, aW, ac, aX, aY, aZ, ad, r, a0, ae, a1 int32
	var af, a2, a3, a4, s, t, a5, u, a6, ag, a7, v, a8, ah, a9, ba int32
	var bb, bc, c, f, bd, be, bf, bg, bh, bi, bj, ai, bk, aj, w, bl int32
	var x, bm, o, bn, d, bo, ak, bp, al, y, bq, z, br, p, bs, e int32
	var bt, am, bu, an, A, bv, B, bw, bx, by, bz, bA, bB, bC, bD, bE int32
	var bF, bG, bH, bI, bJ, ao, g, C, bK, ap, bL, aq, D, bM, E, bN int32
	var bO, bP, bQ, bR, ar, h, F, bS, as, bT, at, G, bU, H, bV, bW int32
	var bX, bY, bZ, au, i, I, b0, av, b1, aw, J, b2, K, b3, b4, b5 int32
	var b6, b7, ax, j, L, b8, ay, b9, az, N, ca, O, cb, cc, cd, ce int32
	var cf, aA, k, P, cg, aB, ch, aC, Q, ci, R, cj, ck, cl, cm, cn int32
	var aD, l, S, co, aE, cp, aF, T, cq, U, cr, cs, ct, cu, cv, aG int32
	var n, V, cw, aH, cx, aI, W, cy, X, cz, cA, cB, cC, Y, cD, aJ int32
	var cE, cF, cG, cH, cI, cJ, Z, cK int32
	var cL, cM, cN, cO, cP, cQ, cR, cS, cT, aK, cU, aL, cV, aM, cW, aN int64
	var cX, aO, cY, aP, cZ, aQ, c0, aR, c1, aS, c2, aT int64
	_, _, _, _, _, _, _, _, _, _, _ = by, bB, bE, bH, bP, bX, b5, cd, cl, ct, cB
	aU = m.G0
	b = aU - 176
	m.G0 = b
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = aa + 40
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+48)))
	if aV != 0 {
		goto l
	}
m:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cL = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(ac)+48)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(ac)+40)) = cM
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+32))
	*(*int32)(unsafe.Add(a, uint32(aX)+32)) = aZ
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	r = ad + 32
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+40)))
	if a0 != 0 {
		goto n
	}
o:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cN = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(af)+40)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(af)+32)) = cO
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+28))
	*(*int32)(unsafe.Add(a, uint32(a2)+28)) = a4
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(t)+32))
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = a5
	u = t + 40
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+48)))
	if a6 != 0 {
		goto p
	}
q:
	cP = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(s)+48)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(s)+40)) = cQ
	v = l1 + 24
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if a8 != 0 {
		goto r
	}
s:
	cR = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cS
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+20))
	*(*int32)(unsafe.Add(a, uint32(ba)+20)) = bc
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+20))
	*(*int32)(unsafe.Add(a, uint32(bf)+20)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(f)))
	if bi == 0 {
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bj
	cT = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cT
	aK = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aK
	if base.I32_wrap_i64(aK) == 25637016 {
		goto t
	}
u:
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if w != 0 {
		goto v
	}
w:
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if x == 0 {
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = bm + 1
b:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(o)))
	if bn == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bo
	cU = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cU
	aL = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(d))) = aL
	if base.I32_wrap_i64(aL) == 25637016 {
		goto x
	}
y:
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if y != 0 {
		goto z
	}
A:
	z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if z == 0 {
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = br + 1
c:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(p)))
	if bs == 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bt
	cV = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = cV
	aM = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(e))) = aM
	if base.I32_wrap_i64(aM) == 25637016 {
		goto B
	}
C:
	A = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if A != 0 {
		goto D
	}
E:
	B = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if B == 0 {
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = bw + 1
d:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = l0 + 192
	by = Fn21860(m, bx, 10010, b+160)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l0
	bB = Fn21860(m, bA, 10001, b+144)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l0
	bE = Fn21860(m, bD, 10009, b+128)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l0
	bH = Fn21860(m, bG, 10029, b+112)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if bJ == 0 {
		goto e
	}
	ao = 40
	g = l0 + ao
	C = l1 + ao
	bK = *(*int32)(unsafe.Add(a, uint32(C)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = bK
	cW = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = cW
	aN = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(g))) = aN
	if base.I32_wrap_i64(aN) == 25637016 {
		goto F
	}
G:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if D != 0 {
		goto H
	}
I:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if E == 0 {
		goto e
	}
	bN = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = bN + 1
e:
	bO = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l0
	bP = Fn21860(m, bO, 10168, b+96)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if bR == 0 {
		goto f
	}
	ar = 60
	h = l0 + ar
	F = l1 + ar
	bS = *(*int32)(unsafe.Add(a, uint32(F)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = bS
	cX = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = cX
	aO = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(h))) = aO
	if base.I32_wrap_i64(aO) == 25637016 {
		goto J
	}
K:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if G != 0 {
		goto L
	}
M:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if H == 0 {
		goto f
	}
	bV = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = bV + 1
f:
	bW = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l0
	bX = Fn21860(m, bW, 10057, b+80)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	if bZ == 0 {
		goto g
	}
	au = 80
	i = l0 + au
	I = l1 + au
	b0 = *(*int32)(unsafe.Add(a, uint32(I)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = b0
	cY = *(*int64)(unsafe.Add(a, uint32(I)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = cY
	aP = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(i))) = aP
	if base.I32_wrap_i64(aP) == 25637016 {
		goto N
	}
O:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if J != 0 {
		goto P
	}
Q:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if K == 0 {
		goto g
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = b3 + 1
g:
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l0
	b5 = Fn21860(m, b4, 10057, b - -64)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	if b7 == 0 {
		goto h
	}
	ax = 100
	j = l0 + ax
	L = l1 + ax
	b8 = *(*int32)(unsafe.Add(a, uint32(L)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = b8
	cZ = *(*int64)(unsafe.Add(a, uint32(L)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = cZ
	aQ = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(j))) = aQ
	if base.I32_wrap_i64(aQ) == 25637016 {
		goto R
	}
S:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if N != 0 {
		goto T
	}
U:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if O == 0 {
		goto h
	}
	cb = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = cb + 1
h:
	cc = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	cd = Fn21860(m, cc, 10202, b+48)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	if cf == 0 {
		goto i
	}
	aA = 120
	k = l0 + aA
	P = l1 + aA
	cg = *(*int32)(unsafe.Add(a, uint32(P)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = cg
	c0 = *(*int64)(unsafe.Add(a, uint32(P)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = c0
	aR = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(k))) = aR
	if base.I32_wrap_i64(aR) == 25637016 {
		goto V
	}
W:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if Q != 0 {
		goto X
	}
Y:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if R == 0 {
		goto i
	}
	cj = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = cj + 1
i:
	ck = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	cl = Fn21860(m, ck, 10095, b+32)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if cn == 0 {
		goto j
	}
	aD = 140
	l = l0 + aD
	S = l1 + aD
	co = *(*int32)(unsafe.Add(a, uint32(S)+16))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = co
	c1 = *(*int64)(unsafe.Add(a, uint32(S)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = c1
	aS = *(*int64)(unsafe.Add(a, uint32(S)))
	*(*int64)(unsafe.Add(a, uint32(l))) = aS
	if base.I32_wrap_i64(aS) == 25637016 {
		goto Z
	}
aa:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if T != 0 {
		goto ab
	}
ac:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if U == 0 {
		goto j
	}
	cr = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = cr + 1
j:
	cs = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	ct = Fn21860(m, cs, 10313, b+16)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	if cv == 0 {
		goto k
	}
	aG = 160
	n = l0 + aG
	V = l1 + aG
	cw = *(*int32)(unsafe.Add(a, uint32(V)+16))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = cw
	c2 = *(*int64)(unsafe.Add(a, uint32(V)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = c2
	aT = *(*int64)(unsafe.Add(a, uint32(V)))
	*(*int64)(unsafe.Add(a, uint32(n))) = aT
	if base.I32_wrap_i64(aT) == 25637016 {
		goto ad
	}
ae:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if W != 0 {
		goto af
	}
ag:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if X == 0 {
		goto k
	}
	cz = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = cz + 1
k:
	cA = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	cB = Fn21860(m, cA, 10317, b)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+480))
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+484))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+488))
	*(*int32)(unsafe.Add(a, uint32(l0)+488)) = aJ
	*(*int32)(unsafe.Add(a, uint32(l0)+484)) = cD
	*(*int32)(unsafe.Add(a, uint32(l0)+480)) = Y
	if aJ&65280 != 0 {
		goto ah
	}
ai:
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	Fn9438(m, cF)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l1)+184))
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+460))
	Fn9438(m, cI)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+460))
	*(*int32)(unsafe.Add(a, uint32(l0)+460)) = Z
	cK = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = cK + 1
	m.G0 = b + 176
	return
l:
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	aW = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aW + 1
	goto m
n:
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	a1 = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = a1 + 1
	goto o
p:
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	a7 = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = a7 + 1
	goto q
r:
	ah = *(*int32)(unsafe.Add(a, uint32(v)))
	a9 = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = a9 + 1
	goto s
t:
	ai = Fn9469(m)
	a = m.M
	bk = m.ExcPending
	if bk == 0 {
		aj = *(*int32)(unsafe.Add(a, uint32(c)))
		base.MemoryCopy(m, ai, aj, int32(156))
		*(*int32)(unsafe.Add(a, uint32(aj)+8)) = 0
		*(*int32)(unsafe.Add(a, uint32(c))) = ai
		goto u
	}
a:
	return
v:
	bl = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = bl + 1
	goto w
x:
	ak = Fn9469(m)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryCopy(m, ak, al, int32(156))
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	goto y
z:
	bq = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = bq + 1
	goto A
B:
	am = Fn9469(m)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	base.MemoryCopy(m, am, an, int32(156))
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	goto C
D:
	bv = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = bv + 1
	goto E
F:
	ap = Fn9469(m)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	base.MemoryCopy(m, ap, aq, int32(156))
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = ap
	goto G
H:
	bM = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = bM + 1
	goto I
J:
	as = Fn9469(m)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	base.MemoryCopy(m, as, at, int32(156))
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = as
	goto K
L:
	bU = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = bU + 1
	goto M
N:
	av = Fn9469(m)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	base.MemoryCopy(m, av, aw, int32(156))
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = av
	goto O
P:
	b2 = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = b2 + 1
	goto Q
R:
	ay = Fn9469(m)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	base.MemoryCopy(m, ay, az, int32(156))
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = ay
	goto S
T:
	ca = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = ca + 1
	goto U
V:
	aB = Fn9469(m)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(k)))
	base.MemoryCopy(m, aB, aC, int32(156))
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = aB
	goto W
X:
	ci = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = ci + 1
	goto Y
Z:
	aE = Fn9469(m)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l)))
	base.MemoryCopy(m, aE, aF, int32(156))
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = aE
	goto aa
ab:
	cq = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = cq + 1
	goto ac
ad:
	aH = Fn9469(m)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(n)))
	base.MemoryCopy(m, aH, aI, int32(156))
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = aH
	goto ae
af:
	cy = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = cy + 1
	goto ag
ah:
	cE = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = cE + 1
	goto ai
}
func Fn1299(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var cb, eb, q, g, aF, cc, ec, ed, ee, cd, ef, eg, ce, eh, ei, ej int32
	var cf, cg, ek, a4, ch, ci, cj, v, w, x, y, a5, b, c, e, z int32
	var aG, G, A, j, a6, el, em, ck, cl, aH, cm, B, en, eo, cn, co int32
	var aI, ep, cp, cq, a7, a8, a9, eq, cr, er, cs, ba, ct, es, et, bb int32
	var Q, cu, P, R, cv, aJ, af, cw, cx, ag, eu, cy, aK, Z, H, ev int32
	var cz, bc, bd, S, cA, cB, cC, cD, cE, I, be, cF, cG, aL, ah, ew int32
	var bf, bg, ai, ex, bh, cH, T, C, h, U, cI, aj, cJ, bi, cK, ey int32
	var ez, cL, eA, cM, bj, bk, bl, eB, cN, eC, cO, bm, cP, eD, bn, cQ int32
	var bo, eE, ak, bp, bq, br, eF, cR, eG, cS, bs, eH, bt, bu, bv, eI int32
	var cT, eJ, cU, bw, bx, by, bz, bA, eK, cV, eL, cW, bB, r, aM, aN int32
	var cX, bC, bD, bE, eM, cY, eN, cZ, bF, aO, c0, bG, bH, bI, eO, c1 int32
	var eP, c2, bJ, c3, aa, c4, c5, c6, c7, D, c8, c9, da, bK, eQ, aP int32
	var eR, db, aQ, eS, dc, dd, al, de, bL, eT, eU, df, bM, dg, bN, bO int32
	var bP, eV, dh, eW, di, bQ, bR, eX, eY, bS, am, an, eZ, dj, dk, aR int32
	var ao, dl, dm, ap, e0, dn, aS, ab, J, e1, do, bT, bU, V, dp, dq int32
	var dr, ds, dt, K, bV, du, dv, aT, aq, e2, bW, bX, ar, e3, bY, dw int32
	var W, E, aU, ac, dx, dy, ad, dz, aV, as, dA, at, e4, dB, aW, ae int32
	var L, e5, dC, bZ, b0, X, dD, dE, dF, dG, dH, N, b1, dI, dJ, aX int32
	var au, e6, b2, b3, av, e7, b4, dK, Y, s, e8, i, k, l, n, o int32
	var t, f, p, u, e9, b5, b6, aY, fa, dL, aZ, aw, fb, dM, b7, F int32
	var a0, b8, fc, dN, ax, fd, ay, fe, ff, fg, dO, fh, fi, dP, dQ, a1 int32
	var dR, dS, fj, fk, dT, dU, b9, fl, az, fm, fn, dV, dW, dX, dY, dZ int32
	var d0, d1, d2, d3, d4, d5, d6, d7, aA, aB, d, aC, aD, O, a2, a3 int32
	var fo, fp, d8, fq, fr, ca, fs, d9, ea int32
	var aE int64
	cb = 0
	eb = m.G0
	q = eb - 32
	m.G0 = q
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 3 <= uint32(aF) {
		goto O
	}
	if aF != 2 {
		goto k
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	cd = ee
P:
	switch cd&255 - 254 {
	case 0:
		goto Q
	case 1:
		goto R
	default:
	}
k:
	if q != 0 {
		goto S
	}
	cg = 9
T:
	if cg == 0 {
		goto U
	}
	dV = l0
	dW = l1
	dX = l2
	dY = l3
	dZ = q
	d0 = g
V:
	d1 = dV
	d2 = dW
	d3 = dX
	d4 = dY
	d5 = 20864392
	d6 = dZ
	d7 = d0
W:
	aA = d1
	aB = d2
	d = d3
	aC = d4
	aD = 0
	O = d5
	a2 = d6
	a3 = d7
o:
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = O
	fo = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = fo + aD
	fp = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = fp - aD
	d8 = d + 4192
	if O != 0 {
		goto X
	}
	fq = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if fq == 0 {
		goto v
	}
	fr = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if fr == 0 {
		goto v
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 9905792
v:
	ca = *(*int32)(unsafe.Add(a, uint32(d)+88))
	fs = base.B2i32(O == ca)
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(fs)
	if O == ca {
		goto Z
	}
	d9 = 0
aa:
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = d9
	if O == ca {
		goto ab
	}
	ea = d8
ac:
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = ea
	m.G0 = a2 + 32
	return
O:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if cc != 239 {
		cd = cc
		goto P
	}
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if ec != 187 {
		goto k
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if ed != 191 {
		goto k
	}
	aA = l0
	aB = l1
	d = l2
	aC = l3
	aD = 3
	O = 20864392
	a2 = q
	a3 = g
	goto o
R:
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if eg != 254 {
		goto k
	}
	aA = l0
	aB = l1
	d = l2
	aC = l3
	aD = 2
	O = 20864368
	a2 = q
	a3 = g
	goto o
Q:
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if ef != 255 {
		goto k
	}
	aA = l0
	aB = l1
	d = l2
	aC = l3
	aD = 2
	O = 20864344
	a2 = q
	a3 = g
	goto o
S:
	ce = Fn2943(m, q, 12, 8)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto g
	}
	if ce != 0 {
		goto ad
	}
	ei = Fn2943(m, q+16, 12, 8)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto g
	}
	cf = ei
ae:
	cg = cf
	goto T
g:
	return
ad:
	cf = ce
	goto ae
U:
	ek = m.G0
	a4 = ek - 32
	m.G0 = a4
	ch = 1024
	if uint32(ch) <= uint32(aF) {
		goto af
	}
	ci = aF
ag:
	cj = g + ci
	if uint32(cj) <= uint32(g) {
		k = l0
		l = l1
		n = l2
		o = l3
		t = a4
		f = q
		p = g
		u = cb
		goto b
	}
	v = l0
	w = l1
	x = l2
	y = l3
	a5 = g
	b = cj
	c = a4
	e = q
	z = g
	aG = q + 16
	G = cb
ah:
	A = Fn27941(m, a5, 60, b-a5)
	a = m.M
	if A == 0 {
		k = v
		l = w
		n = x
		o = y
		t = c
		f = e
		p = z
		u = G
		goto b
	}
	j = A + 1
	if j == b {
		k = v
		l = w
		n = x
		o = y
		t = c
		f = e
		p = z
		u = G
		goto b
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	switch a6 - 47 {
	case 0:
		goto ai
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		goto w
	case 16:
		goto aj
	default:
	}
	if a6 != 33 {
		goto w
	}
	if uint32(b) < uint32(A+6) {
		k = v
		l = w
		n = x
		o = y
		t = c
		f = e
		p = z
		u = G
		goto b
	}
	el = int32(*(*uint8)(unsafe.Add(a, uint32(A)+2)))
	if el != 45 {
		goto x
	}
	em = int32(*(*uint8)(unsafe.Add(a, uint32(A)+3)))
	if em != 45 {
		goto x
	}
	if uint32(b) <= uint32(j) {
		i = j
		goto a
	}
	aH = j
y:
	cm = Fn27941(m, aH, 62, b-aH)
	a = m.M
	if cm != 0 {
		goto ak
	}
	B = b
al:
	en = int32(*(*uint8)(unsafe.Add(a, uint32(B-3))))
	if en != 45 {
		goto am
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(B-2))))
	if eo == 45 {
		i = B
		goto a
	}
	if uint32(B) < uint32(b) {
		aH = B
		goto y
	}
	i = B
a:
	if uint32(i) < uint32(b) {
		a5 = i
		goto ah
	}
	k = v
	l = w
	n = x
	o = y
	t = c
	f = e
	p = z
	u = G
b:
	m.G0 = t + 32
	if u != 0 {
		goto l
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if e9 == 0 {
		goto l
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if b5 == 0 {
		goto l
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	aY = 0
	fa = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	dL = fa - b6
	if dL == aY {
		az = aY
		goto p
	}
	aZ = dL + b6
	aw = b6
an:
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	dM = fb - 9
	if 23 < uint32(dM) {
		F = aw
		goto z
	}
	if int32(1)<<(uint(dM)%32)&8388635 == 0 {
		F = aw
		goto z
	}
	b7 = aw + 1
	if uint32(b7) < uint32(aZ) {
		aw = b7
		goto an
	}
	F = b7
z:
	if uint32(aZ) <= uint32(F) {
		ax = aZ
		goto q
	}
	a0 = aZ
ao:
	b8 = a0 - 1
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	dN = fc - 9
	if 23 < uint32(dN) {
		ax = a0
		goto q
	}
	if int32(1)<<(uint(dN)%32)&8388635 == 0 {
		ax = a0
		goto q
	}
	if uint32(F) < uint32(b8) {
		a0 = b8
		goto ao
	}
	ax = F
q:
	if ax == F {
		az = aY
		goto p
	}
	fd = 20864784
	ay = ax - F
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(F+ay-1))))
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(fe)+uint32(_consts[8]))))
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(fg)+uint32(_consts[8]))))
	fh = *(*int32)(unsafe.Add(a, _consts[9]))
	fi = base.I32_rem_u_s(ff*(dO*dO)+ay, fh)
	dP = fi << 4
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[10])))
	if dQ == 0 {
		goto A
	}
	a1 = dP + 20864800
	dR = dQ
ap:
	dS = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	if ay == dS {
		goto aq
	}
	if uint32(ay) < uint32(dS) {
		goto A
	}
ar:
	fk = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	dT = fk << 4
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[11])))
	if dU != 0 {
		a1 = fd + dT
		dR = dU
		goto ap
	}
A:
	b9 = 0
as:
	if b9 == 0 {
		az = aY
		goto p
	}
	fl = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	az = fl
p:
	if az == 0 {
		goto l
	}
	Fn3315(m, f)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto g
	}
	d1 = k
	d2 = l
	d3 = n
	d4 = o
	d5 = az
	d6 = f
	d7 = p
	goto W
af:
	ci = ch
	goto ag
r:
	if uint32(b) <= uint32(aU) {
		k = v
		l = w
		n = x
		o = y
		t = c
		f = e
		p = z
		u = G
		goto b
	}
	ac = aU
at:
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	switch dx - 9 {
	case 0, 1, 3, 4, 23, 53:
		goto au
	default:
	}
	dy = ac + 1
	if b != dy {
		ac = dy
		goto at
	}
	k = v
	l = w
	n = x
	o = y
	t = c
	f = e
	p = z
	u = G
	goto b
w:
	if uint32((a6&223-91)&255) < 230 {
		i = j
		goto a
	}
	if uint32(b) < uint32(A+7) {
		k = v
		l = w
		n = x
		o = y
		t = c
		f = e
		p = z
		u = G
		goto b
	}
	a7 = j
	a8 = 8994063
	a9 = 3
av:
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(eq)+uint32(_consts[8]))))
	er = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(er)+uint32(_consts[8]))))
	if cr != cs {
		goto aw
	}
	ba = 1
	if a9 != 0 {
		a7 = a7 + ba
		a8 = a8 + ba
		a9 = a9 - ba
		goto av
	}
aw:
	if base.B2i32(cr == cs) == 0 {
		aU = j
		goto r
	}
	ct = A + 6
	es = int32(*(*uint8)(unsafe.Add(a, uint32(A)+5)))
	switch es - 9 {
	case 0, 1, 3, 4, 23, 38:
		goto ax
	default:
		aU = ct
		goto r
	}
ai:
	if uint32(b) < uint32(A+5) {
		k = v
		l = w
		n = x
		o = y
		t = c
		f = e
		p = z
		u = G
		goto b
	}
	aI = A + 2
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if uint32((ep&223-65)&255) < 26 {
		aU = aI
		goto r
	}
	cp = Fn27941(m, aI, 62, b-aI)
	a = m.M
	if cp != 0 {
		goto ay
	}
	cq = b
az:
	i = cq
	goto a
aj:
	cn = Fn27941(m, j, 62, b-j)
	a = m.M
	if cn != 0 {
		goto aA
	}
	co = b
aB:
	i = co
	goto a
x:
	ck = Fn27941(m, j, 62, b-j)
	a = m.M
	if ck != 0 {
		goto aC
	}
	cl = b
aD:
	i = cl
	goto a
aC:
	cl = ck + 1
	goto aD
ak:
	B = cm + 1
	goto al
am:
	if uint32(b) <= uint32(B) {
		i = B
		goto a
	}
	aH = B
	goto y
aA:
	co = cn + 1
	goto aB
ay:
	cq = cp + 1
	goto az
ax:
	et = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if e != 0 {
		goto aE
	}
aF:
	bb = 0
	Q = ct
	cu = bb
	P = bb
	R = bb
m:
	cv = c + 28
	aJ = c + 24
	af = c + 20
	cw = c + 16
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx
	*(*int32)(unsafe.Add(a, uint32(af))) = cx
	if uint32(Q) < uint32(b) {
		goto aG
	}
	aK = Q
aH:
	if aK == b {
		T = aK
		goto h
	}
	Z = aK
aI:
	*(*int32)(unsafe.Add(a, uint32(cv))) = Z
	if uint32(Z) < uint32(b) {
		goto aJ
	}
	bc = Z
aK:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bc
	bd = bc
aL:
	if uint32(b) <= uint32(bd) {
		goto aM
	}
	S = bd
aN:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	cB = cA - 9
	if 23 < uint32(cB) {
		goto B
	}
	if int32(1)<<(uint(cB)%32)&8388635 == 0 {
		goto B
	}
	cC = S + 1
	if cC != b {
		S = cC
		goto aN
	}
	C = b
c:
	h = C
aO:
	U = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if U == 0 {
		am = P
		an = R
		goto n
	}
	cI = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aj = cI - U
	if uint32(aj) < 7 {
		goto s
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cJ != 0 {
		goto aP
	}
aQ:
	bo = Fn2946(m, e)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto g
	}
	if bo == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = cI
	*(*int32)(unsafe.Add(a, uint32(bo))) = U
	ak = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if ak == 0 {
		goto s
	}
	if aj == 10 {
		goto aR
	}
	by = 8460308
	bz = U
	bA = 6
aS:
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(eK)+uint32(_consts[8]))))
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(eL)+uint32(_consts[8]))))
	if cV != cW {
		goto aT
	}
	bB = 1
	if bA != 0 {
		by = by + bB
		bz = bz + bB
		bA = bA - bB
		goto aS
	}
aT:
	if cV == cW {
		goto aU
	}
	bN = 8479954
	bO = U
	bP = 6
aV:
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(eV)+uint32(_consts[8]))))
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(eW)+uint32(_consts[8]))))
	if dh != di {
		goto aW
	}
	bQ = 1
	if bP != 0 {
		bN = bN + bQ
		bO = bO + bQ
		bP = bP - bQ
		goto aV
	}
aW:
	if dh == di {
		goto aX
	}
	bS = P
aY:
	if uint32(h) < uint32(b) {
		Q = h
		P = bS
		goto m
	}
	am = bS
	an = R
n:
	switch am {
	case 0:
		goto C
	default:
	case 2:
		goto aZ
	}
u:
	if h != 0 {
		i = h
		goto a
	}
t:
	k = v
	l = w
	n = x
	o = y
	t = c
	f = e
	p = z
	u = 2
	goto b
aE:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	goto aF
h:
	C = T
	goto c
aG:
	ag = Q
a0:
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	switch eu - 9 {
	case 0, 1, 3, 4, 23, 38:
		goto a1
	default:
		Z = ag
		goto aI
	case 53:
		goto a2
	}
a3:
	aK = b
	goto aH
a1:
	cy = ag + 1
	if cy != b {
		ag = cy
		goto a0
	}
	goto a3
a2:
	C = ag + 1
	goto c
D:
	cE = cD + 1
	if uint32(b) <= uint32(cE) {
		goto a4
	}
	I = cE
a5:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	cF = be - 9
	if 23 < uint32(cF) {
		goto E
	}
	if int32(1)<<(uint(cF)%32)&8388635 == 0 {
		goto E
	}
	cG = I + 1
	if cG != b {
		I = cG
		goto a5
	}
	C = b
	goto c
aJ:
	H = Z
a6:
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	switch ev - 9 {
	case 0, 1, 3, 4, 23:
		goto a7
	default:
	case 38, 53:
		goto a8
	case 52:
		goto a9
	}
ba:
	cz = H + 1
	if cz != b {
		H = cz
		goto a6
	}
	bc = b
	goto aK
a9:
	if Z == 0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = H
	cD = H
	goto D
a8:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = H
	C = H
	goto c
a7:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = H
	bd = H + 1
	goto aL
aM:
	C = b
	goto c
B:
	if S == b {
		T = S
		goto h
	}
	if cA != 61 {
		T = S
		goto h
	}
	cD = S
	goto D
a4:
	C = b
	goto c
E:
	if I == b {
		T = I
		goto h
	}
	switch be - 34 {
	case 0, 5:
		goto bb
	default:
	case 28:
		T = I
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = I
	bg = I + 1
	if uint32(b) <= uint32(bg) {
		cH = bg
		goto bc
	}
	ai = bg
bd:
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	switch ex - 9 {
	case 0, 1, 3, 4, 23, 53:
		goto be
	default:
	}
	bh = ai + 1
	if uint32(bh) < uint32(b) {
		ai = bh
		goto bd
	}
	cH = bh
bc:
	*(*int32)(unsafe.Add(a, uint32(af))) = 0
	T = cH
	goto h
bb:
	aL = I + 1
	if aL == b {
		T = aL
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aL
	ah = aL
bf:
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if be == ew {
		goto bg
	}
	bf = ah + 1
	if uint32(bf) < uint32(b) {
		ah = bf
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = 0
	C = bf
	goto c
bg:
	*(*int32)(unsafe.Add(a, uint32(cw))) = ah
	C = ah + 1
	goto c
be:
	*(*int32)(unsafe.Add(a, uint32(cw))) = ai
	C = ai
	goto c
bh:
	dk = c + 28
	aR = c + 24
	ao = c + 20
	dl = c + 16
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm
	*(*int32)(unsafe.Add(a, uint32(ao))) = dm
	if uint32(h) < uint32(b) {
		goto bi
	}
	aS = h
bj:
	if aS == b {
		W = aS
		goto i
	}
	ab = aS
bk:
	*(*int32)(unsafe.Add(a, uint32(dk))) = ab
	if uint32(ab) < uint32(b) {
		goto bl
	}
	bT = ab
bm:
	*(*int32)(unsafe.Add(a, uint32(aR))) = bT
	bU = bT
bn:
	if uint32(b) <= uint32(bU) {
		goto bo
	}
	V = bU
bp:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	dq = dp - 9
	if 23 < uint32(dq) {
		goto F
	}
	if int32(1)<<(uint(dq)%32)&8388635 == 0 {
		goto F
	}
	dr = V + 1
	if dr != b {
		V = dr
		goto bp
	}
	E = b
d:
	h = E
	goto aO
s:
	if uint32(h) < uint32(b) {
		Q = h
		goto m
	}
	am = P
	an = R
	goto n
aP:
	bi = 0
	cK = cJ
bq:
	ey = *(*int32)(unsafe.Add(a, uint32(e)))
	ez = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cL = ey + ez*bi
	eA = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	if aj == eA-cM {
		goto br
	}
	bn = cK
bs:
	cQ = bi + 1
	if uint32(cQ) < uint32(bn) {
		bi = cQ
		cK = bn
		goto bq
	}
	goto aQ
br:
	if aj == 0 {
		goto bt
	}
	bj = cM
	bk = U
	bl = aj - 1
bu:
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(eB)+uint32(_consts[8]))))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(eC)+uint32(_consts[8]))))
	if cN != cO {
		goto bv
	}
	bm = 1
	if bl != 0 {
		bj = bj + bm
		bk = bk + bm
		bl = bl - bm
		goto bu
	}
bv:
	cP = base.B2i32(cN == cO)
bw:
	if cP != 0 {
		goto bh
	}
	eD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bn = eD
	goto bs
bt:
	cP = 1
	goto bw
aR:
	bp = 8426594
	bq = U
	br = 9
bx:
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(eF)+uint32(_consts[8]))))
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(eG)+uint32(_consts[8]))))
	if cR != cS {
		goto by
	}
	bs = 1
	if br != 0 {
		bp = bp + bs
		bq = bq + bs
		br = br - bs
		goto bx
	}
by:
	if base.B2i32(cR == cS) == 0 {
		goto s
	}
	eH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if eH-ak == 12 {
		goto bz
	}
	bx = R
bA:
	if uint32(h) < uint32(b) {
		Q = h
		R = bx
		goto m
	}
	am = P
	an = bx
	goto n
bz:
	bt = 8808652
	bu = ak
	bv = 11
bB:
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(eI)+uint32(_consts[8]))))
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(eJ)+uint32(_consts[8]))))
	if cT != cU {
		goto bC
	}
	bw = 1
	if bv != 0 {
		bt = bt + bw
		bu = bu + bw
		bv = bv - bw
		goto bB
	}
bC:
	bx = base.B2i32(cT == cU) | R
	goto bA
aU:
	if cu == 0 {
		goto bD
	}
	df = P
bE:
	bM = df
	dg = 1
bF:
	if uint32(h) < uint32(b) {
		Q = h
		cu = dg
		P = bM
		goto m
	}
	am = bM
	an = R
	goto n
bD:
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aM = c + 24
	aN = ak
bG:
	cX = aN + 7
	if uint32(r) <= uint32(cX) {
		goto e
	}
	bC = 8479954
	bD = aN
	bE = 6
bH:
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(eM)+uint32(_consts[8]))))
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(eN)+uint32(_consts[8]))))
	if cY != cZ {
		goto bI
	}
	bF = 1
	if bE != 0 {
		bC = bC + bF
		bD = bD + bF
		bE = bE - bF
		goto bH
	}
bI:
	if base.B2i32(cY == cZ) == 0 {
		goto bJ
	}
	c3 = cX
bK:
	aa = c3
bL:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	c5 = c4 - 9
	if 23 < uint32(c5) {
		goto G
	}
	if int32(1)<<(uint(c5)%32)&8388635 == 0 {
		goto G
	}
	c6 = aa + 1
	if c6 != r {
		aa = c6
		goto bL
	}
e:
	al = 0
H:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = al
	de = 0
	if al == de {
		bM = P
		dg = de
		goto bF
	}
	bL = Fn2946(m, aG)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto g
	}
	if bL == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = al
	eU = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = eU
	df = 2
	goto bE
bM:
	c7 = aa + 1
	if uint32(r) <= uint32(c7) {
		goto e
	}
	D = c7
bN:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	c9 = c8 - 9
	if 23 < uint32(c9) {
		goto I
	}
	if int32(1)<<(uint(c9)%32)&8388635 == 0 {
		goto I
	}
	da = D + 1
	if r != da {
		D = da
		goto bN
	}
	goto e
bJ:
	aO = aN
bO:
	if uint32(r) <= uint32(aO+8) {
		goto e
	}
	c0 = aO + 1
	bG = 8479954
	bH = c0
	bI = 6
bP:
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(eO)+uint32(_consts[8]))))
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(eP)+uint32(_consts[8]))))
	if c1 != c2 {
		goto bQ
	}
	bJ = 1
	if bI != 0 {
		bG = bG + bJ
		bH = bH + bJ
		bI = bI - bJ
		goto bP
	}
bQ:
	if base.B2i32(c1 == c2) == 0 {
		aO = c0
		goto bO
	}
	c3 = aO + 8
	goto bK
bR:
	if uint32(r) <= uint32(aa) {
		goto e
	}
	if c4 != 61 {
		aN = aa
		goto bG
	}
	goto bM
G:
	goto bR
bS:
	if uint32(r) <= uint32(D) {
		goto e
	}
	switch c8 - 34 {
	case 0, 5:
		goto bT
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = D
	aQ = D
bU:
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	switch eS - 9 {
	case 0, 1, 3, 4, 23, 50:
		dd = aQ
		goto bV
	default:
	case 25, 30:
		goto e
	}
	dc = aQ + 1
	if uint32(dc) < uint32(r) {
		aQ = dc
		goto bU
	}
	dd = r
bV:
	*(*int32)(unsafe.Add(a, uint32(aM))) = dd
	al = D
	goto H
I:
	goto bS
bT:
	*(*int32)(unsafe.Add(a, uint32(aM))) = D
	bK = D + 1
	if uint32(r) <= uint32(bK) {
		goto e
	}
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	aP = bK
bW:
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if eQ == eR {
		goto bX
	}
	db = aP + 1
	if uint32(db) < uint32(r) {
		aP = db
		goto bW
	}
	goto e
bX:
	*(*int32)(unsafe.Add(a, uint32(aM))) = aP
	al = bK
	goto H
aX:
	bR = Fn2946(m, aG)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto g
	}
	if bR == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = ak
	eY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = eY
	bS = 1
	goto aY
C:
	eZ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if et == eZ {
		goto u
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	if dj == 0 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = dj - 1
bY:
	goto u
aZ:
	if an&1 != 0 {
		goto u
	}
	goto C
i:
	E = W
	goto d
bi:
	ap = h
bZ:
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	switch e0 - 9 {
	case 0, 1, 3, 4, 23, 38:
		goto b0
	default:
		ab = ap
		goto bk
	case 53:
		goto b1
	}
b2:
	aS = b
	goto bj
b0:
	dn = ap + 1
	if dn != b {
		ap = dn
		goto bZ
	}
	goto b2
b1:
	E = ap + 1
	goto d
J:
	dt = ds + 1
	if uint32(b) <= uint32(dt) {
		goto b3
	}
	K = dt
b4:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	du = bV - 9
	if 23 < uint32(du) {
		goto K
	}
	if int32(1)<<(uint(du)%32)&8388635 == 0 {
		goto K
	}
	dv = K + 1
	if dv != b {
		K = dv
		goto b4
	}
	E = b
	goto d
bl:
	J = ab
b5:
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	switch e1 - 9 {
	case 0, 1, 3, 4, 23:
		goto b6
	default:
	case 38, 53:
		goto b7
	case 52:
		goto b8
	}
b9:
	do = J + 1
	if do != b {
		J = do
		goto b5
	}
	bT = b
	goto bm
b8:
	if ab == 0 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = J
	ds = J
	goto J
b7:
	*(*int32)(unsafe.Add(a, uint32(aR))) = J
	E = J
	goto d
b6:
	*(*int32)(unsafe.Add(a, uint32(aR))) = J
	bU = J + 1
	goto bn
bo:
	E = b
	goto d
F:
	if V == b {
		W = V
		goto i
	}
	if dp != 61 {
		W = V
		goto i
	}
	ds = V
	goto J
b3:
	E = b
	goto d
K:
	if K == b {
		W = K
		goto i
	}
	switch bV - 34 {
	case 0, 5:
		goto ca
	default:
	case 28:
		W = K
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = K
	bX = K + 1
	if uint32(b) <= uint32(bX) {
		dw = bX
		goto cb
	}
	ar = bX
cc:
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	switch e3 - 9 {
	case 0, 1, 3, 4, 23, 53:
		goto cd
	default:
	}
	bY = ar + 1
	if uint32(bY) < uint32(b) {
		ar = bY
		goto cc
	}
	dw = bY
cb:
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	W = dw
	goto i
ca:
	aT = K + 1
	if aT == b {
		W = aT
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aT
	aq = aT
ce:
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if bV == e2 {
		goto cf
	}
	bW = aq + 1
	if uint32(bW) < uint32(b) {
		aq = bW
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	E = bW
	goto d
cf:
	*(*int32)(unsafe.Add(a, uint32(dl))) = aq
	E = aq + 1
	goto d
cd:
	*(*int32)(unsafe.Add(a, uint32(dl))) = ar
	E = ar
	goto d
au:
	if uint32(b) <= uint32(ac) {
		k = v
		l = w
		n = x
		o = y
		t = c
		f = e
		p = z
		u = G
		goto b
	}
	if dx == 62 {
		goto cg
	}
	ad = ac
ch:
	if uint32(b) <= uint32(ad) {
		i = ad
		goto a
	}
	dz = c + 12
	aV = c + 8
	as = c + 4
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(dz))) = dA
	*(*int32)(unsafe.Add(a, uint32(as))) = dA
	if uint32(ad) < uint32(b) {
		goto ci
	}
	aW = ad
cj:
	if aW == b {
		Y = aW
		goto j
	}
	ae = aW
ck:
	*(*int32)(unsafe.Add(a, uint32(dz))) = ae
	if uint32(ae) < uint32(b) {
		goto cl
	}
	bZ = ae
cm:
	*(*int32)(unsafe.Add(a, uint32(aV))) = bZ
	b0 = bZ
cn:
	if uint32(b) <= uint32(b0) {
		goto co
	}
	X = b0
cp:
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	dE = dD - 9
	if 23 < uint32(dE) {
		goto L
	}
	if int32(1)<<(uint(dE)%32)&8388635 == 0 {
		goto L
	}
	dF = X + 1
	if dF != b {
		X = dF
		goto cp
	}
	s = b
f:
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e8 != 0 {
		ad = s
		goto ch
	}
	i = s
	goto a
cg:
	i = ac + 1
	goto a
j:
	s = Y
	goto f
ci:
	at = ad
cq:
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	switch e4 - 9 {
	case 0, 1, 3, 4, 23, 38:
		goto cr
	default:
		ae = at
		goto ck
	case 53:
		goto cs
	}
ct:
	aW = b
	goto cj
cr:
	dB = at + 1
	if dB != b {
		at = dB
		goto cq
	}
	goto ct
cs:
	s = at + 1
	goto f
M:
	dH = dG + 1
	if uint32(b) <= uint32(dH) {
		goto cu
	}
	N = dH
cv:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	dI = b1 - 9
	if 23 < uint32(dI) {
		goto N
	}
	if int32(1)<<(uint(dI)%32)&8388635 == 0 {
		goto N
	}
	dJ = N + 1
	if dJ != b {
		N = dJ
		goto cv
	}
	s = b
	goto f
cl:
	L = ae
cw:
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	switch e5 - 9 {
	case 0, 1, 3, 4, 23:
		goto cx
	default:
	case 38, 53:
		goto cy
	case 52:
		goto cz
	}
cA:
	dC = L + 1
	if dC != b {
		L = dC
		goto cw
	}
	bZ = b
	goto cm
cz:
	if ae == 0 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = L
	dG = L
	goto M
cy:
	*(*int32)(unsafe.Add(a, uint32(aV))) = L
	s = L
	goto f
cx:
	*(*int32)(unsafe.Add(a, uint32(aV))) = L
	b0 = L + 1
	goto cn
co:
	s = b
	goto f
L:
	if X == b {
		Y = X
		goto j
	}
	if dD != 61 {
		Y = X
		goto j
	}
	dG = X
	goto M
cu:
	s = b
	goto f
N:
	if N == b {
		Y = N
		goto j
	}
	switch b1 - 34 {
	case 0, 5:
		goto cB
	default:
	case 28:
		Y = N
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = N
	b3 = N + 1
	if uint32(b) <= uint32(b3) {
		dK = b3
		goto cC
	}
	av = b3
cD:
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	switch e7 - 9 {
	case 0, 1, 3, 4, 23, 53:
		goto cE
	default:
	}
	b4 = av + 1
	if uint32(b4) < uint32(b) {
		av = b4
		goto cD
	}
	dK = b4
cC:
	*(*int32)(unsafe.Add(a, uint32(as))) = 0
	Y = dK
	goto j
cB:
	aX = N + 1
	if aX == b {
		Y = aX
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aX
	au = aX
cF:
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if b1 == e6 {
		goto cG
	}
	b2 = au + 1
	if uint32(b2) < uint32(b) {
		au = b2
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = 0
	s = b2
	goto f
cG:
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	s = au + 1
	goto f
cE:
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	s = av
	goto f
l:
	Fn3315(m, f)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto g
	}
	dV = k
	dW = l
	dX = n
	dY = o
	dZ = f
	d0 = p
	goto V
aq:
	fj = Fn3001(m, dR, F, ay)
	a = m.M
	if fj == 0 {
		goto ar
	}
	b9 = a1
	goto as
X:
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = 0
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(d)+76)) = aE
	*(*int64)(unsafe.Add(a, uint32(d)+68)) = aE
	*(*int64)(unsafe.Add(a, uint32(d)+60)) = aE
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = aE
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = aE
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 4096
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = d8
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = O
	goto Y
Z:
	d9 = a3
	goto aa
ab:
	ea = 0
	goto ac
}
func Fn1868(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b3, b, b4, aL, b5, w, b6, x, d, b7, b8, y, b9, aM, ca, ad int32
	var ae, aN, aO, aP, z, aQ, A, aR, aS, af, cb, e, j, cc, cd, B int32
	var ce, aT, cf, ag, ah, aU, aV, aW, C, aX, D, aY, cg, ai, aZ, ch int32
	var a0, a1, ci, cj, ck, E, aj, cl, cm, cn, co, a2, cp, cq, cr, ak int32
	var cs, ct, cu, cv, a3, cw, al, cx, cy, cz, cA, a4, cB, am, cC, cD int32
	var cE, cF, a5, cG, an, cH, cI, cJ, cK, a6, cL, ao, cM, cN, cO, cP int32
	var a7, cQ, ap, cR, cS, cT, cU, a8, a9, cV, aq, cW, ba, cX, cY, bb int32
	var cZ, c0, k, c1, bc, c, l, n, ar, as, f, o, t, c2, u, c3 int32
	var c4, F, G, bd, be, bf, bg, c5, c6, at, g, H, bh, bi, bj, au int32
	var p, I, bk, bl, c7, J, bm, bn, c8, K, bo, L, bp, N, av, bq int32
	var c9, O, da, P, db, dc, dd, br, de, df, dg, dh, di, bs, Q, dj int32
	var dk, bt, aw, dl, dm, dn, q, bu, bv, ax, bw int32
	var bx, by, bz, bA, R, ay, bB, bC, S, az, bD, bE, h, r, bF, bG float32
	var bH, bI, bJ, bK, bL, aA, bM, bN, T, aB, s, bO, bP, bQ, bR, bS float32
	var bT, bU, aC, bV, bW, U, aD, V, W, X, Y, Z, i, aa, ab, v float32
	var bX, bY, aE, aF, aG, aH, ac, aI, aJ, aK, bZ, b0, b1, b2 float32
	b3 = m.G0
	b = b3 - 32
	m.G0 = b
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b4 != 10 {
		goto t
	}
	x = l0 + 48
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if b7 == 8 {
		goto u
	}
	af = d
v:
	if af != 0 {
		goto w
	}
	Fn9525(m, 9, 1, 0, 18, x)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
t:
	aL = 10
	Fn9524(m, aL, aL)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	w = 0
	Fn9525(m, 1, w, w, w, w)
	a = m.M
	b6 = m.ExcPending
	if b6 == 0 {
		goto b
	}
a:
	return
h:
	ak = l0 + 96
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if cs == 4 {
		goto x
	}
	cu = Fn9548(m, ak, b+8, 4)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	if cu != 0 {
		goto i
	}
	a3 = 0
	Fn9525(m, 9, 4, a3, a3, ak)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto b
w:
	cq = *(*int32)(unsafe.Add(a, uint32(af)+4))
	Fn9525(m, 3, 1, cq+16, 0, x)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto b
d:
	aj = l0 + 80
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if cl == 4 {
		goto y
	}
	cn = Fn9548(m, aj, b+12, 3)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if cn != 0 {
		goto h
	}
	a2 = 0
	Fn9525(m, 9, 3, a2, a2, aj)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto b
z:
	cj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	Fn9525(m, 3, 2, cj+16, 0, j)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto b
j:
	Fn9525(m, 9, 2, 0, a1, a0)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto b
A:
	aZ = l0 - -64
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ch == 8 {
		E = aZ
		goto d
	}
	a0 = aZ
	a1 = 18
	goto j
k:
	j = l0 - -64
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if cc == 8 {
		goto B
	}
	ai = e
C:
	if ai != 0 {
		goto z
	}
	a0 = j
	a1 = 18
	goto j
u:
	if d == 0 {
		goto A
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(b8)+16))
	if y == d {
		e = d
		goto k
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if b9&1 != 0 {
		goto D
	}
	aP = y
E:
	z = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	aQ = base.B2i32(z == d)
	if z == d {
		A = aQ
		goto f
	}
	if z != 0 {
		aP = z
		goto E
	}
	A = aQ
f:
	aR = A
F:
	aS = *(*int32)(unsafe.Add(a, _consts[12]))
	if aR != 0 {
		e = aS
		goto k
	}
	af = aS
	goto v
D:
	aM = *(*int32)(unsafe.Add(a, uint32(y)+272))
	if aM == 0 {
		goto G
	}
	ca = *(*int32)(unsafe.Add(a, uint32(y)+288))
	ad = ca
	ae = aM - 1
H:
	aN = *(*int32)(unsafe.Add(a, uint32(ad)))
	aO = base.B2i32(aN == d)
	if aN == d {
		A = aO
		goto f
	}
	if ae != 0 {
		ad = ad + 4
		ae = ae - 1
		goto H
	}
	A = aO
	goto f
G:
	aR = 0
	goto F
B:
	if e == 0 {
		E = j
		goto d
	}
	cd = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(cd)+16))
	if B == e {
		E = j
		goto d
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if ce&1 != 0 {
		goto I
	}
	aW = B
J:
	C = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	aX = base.B2i32(C == e)
	if C == e {
		D = aX
		goto g
	}
	if C != 0 {
		aW = C
		goto J
	}
	D = aX
g:
	aY = D
K:
	if aY != 0 {
		E = j
		goto d
	}
	cg = *(*int32)(unsafe.Add(a, _consts[12]))
	ai = cg
	goto C
I:
	aT = *(*int32)(unsafe.Add(a, uint32(B)+272))
	if aT == 0 {
		goto L
	}
	cf = *(*int32)(unsafe.Add(a, uint32(B)+288))
	ag = cf
	ah = aT - 1
M:
	aU = *(*int32)(unsafe.Add(a, uint32(ag)))
	aV = base.B2i32(aU == e)
	if aU == e {
		D = aV
		goto g
	}
	if ah != 0 {
		ag = ag + 4
		ah = ah - 1
		goto M
	}
	D = aV
	goto g
L:
	aY = 0
	goto K
y:
	cm = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cm
	goto h
i:
	al = l0 + 112
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if cx == 4 {
		goto N
	}
	cz = Fn9548(m, al, b+28, 5)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if cz != 0 {
		goto l
	}
	a4 = 0
	Fn9525(m, 9, 5, a4, a4, al)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto b
x:
	ct = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ct
	goto i
l:
	am = l0 + 128
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if cC == 4 {
		goto O
	}
	cE = Fn9548(m, am, b+24, 6)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	if cE != 0 {
		goto m
	}
	a5 = 0
	Fn9525(m, 9, 6, a5, a5, am)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	goto b
N:
	cy = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cy
	goto l
m:
	an = l0 + 144
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+152)))
	if cH == 4 {
		goto P
	}
	cJ = Fn9548(m, an, b+4, 7)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	if cJ != 0 {
		goto n
	}
	a6 = 0
	Fn9525(m, 9, 7, a6, a6, an)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	goto b
O:
	cD = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cD
	goto m
n:
	ao = l0 + 160
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+168)))
	if cM == 4 {
		goto Q
	}
	cO = Fn9548(m, ao, b, 8)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	if cO != 0 {
		goto o
	}
	a7 = 0
	Fn9525(m, 9, 8, a7, a7, ao)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto b
P:
	cI = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cI
	goto n
o:
	ap = l0 + 176
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+184)))
	if cR == 4 {
		goto R
	}
	cT = Fn9548(m, ap, b+20, 9)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	if cT != 0 {
		goto p
	}
	a8 = 9
	a9 = 0
	Fn9525(m, a8, a8, a9, a9, ap)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto b
Q:
	cN = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(b))) = cN
	goto o
p:
	aq = l0 + 192
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+200)))
	if cW == 4 {
		goto S
	}
	cX = Fn9548(m, aq, b+16, 10)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	if cX == 0 {
		goto T
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	k = c0
U:
	c1 = *(*int32)(unsafe.Add(a, uint32(E)))
	bc = 8
	c = *(*int32)(unsafe.Add(a, uint32(c1-bc)))
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+28))
	as = *(*int32)(unsafe.Add(a, uint32(b)+24))
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c2 = *(*int32)(unsafe.Add(a, uint32(x)))
	u = *(*int32)(unsafe.Add(a, uint32(c2-bc)))
	c3 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[13])))
	if c3 == 0 {
		goto V
	}
	if f <= 0 {
		goto c
	}
	if o <= 0 {
		goto c
	}
	if t <= 0 {
		goto c
	}
	if k <= 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if F <= l {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if G <= n {
		goto c
	}
	bd = f + l
	if bd <= 0 {
		goto c
	}
	be = o + n
	if be <= 0 {
		goto c
	}
	if 0 <= l {
		goto W
	}
	bf = 0
	bg = bf - l*t
	c5 = base.I32_div_s(bg, f)
	c6 = base.I32_div_u_s(bg, f)
	at = bd
	g = bf
	H = t - c5
	bh = c6 + ar
X:
	if 0 <= n {
		goto Y
	}
	bi = 0
	bj = base.I32_div_s(bi-n*k, o)
	au = be
	p = bi
	I = k - bj
	bk = bj + as
Z:
	bl = at + g
	if F < bl {
		goto aa
	}
	J = at
	bm = H
ab:
	bn = au + p
	if G < bn {
		goto ac
	}
	K = au
	bo = I
ad:
	if J <= 0 {
		goto c
	}
	if K <= 0 {
		goto c
	}
	bx = base.F32_convert_i32_u(J)
	by = base.F32_convert_i32_s(bm)
	bz = base.F32_convert_i32_u(K)
	bA = base.F32_convert_i32_s(bo)
	L = p
ae:
	bp = L - p
	R = base.F32_div(base.F32_mul(bA, base.F32_convert_i32_s(bp+1)), bz)
	ay = base.F32_div(base.F32_mul(bA, base.F32_convert_i32_u(bp)), bz)
	bB = base.F32_sub(R, ay)
	bC = base.F32_floor(R)
	N = g
af:
	av = N + 1
	S = base.F32_div(base.F32_mul(by, base.F32_convert_i32_s(av-g)), bx)
	az = base.F32_div(base.F32_mul(by, base.F32_convert_i32_u(N-g)), bx)
	bD = base.F32_sub(S, az)
	bE = base.F32_floor(S)
	bq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[13])))
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14])))
	h = float32(0)
	r = ay
	bF = h
	bG = h
	bH = h
	bI = h
	bJ = h
	bK = h
	bL = h
ag:
	aA = base.F32_floor(r)
	if base.F32_eq(base.F32_floor(ay), aA) != 0 {
		goto ah
	}
	if base.F32_ne(r, bC) != 0 {
		goto ai
	}
	T = r
	aB = base.F32_sub(R, bC)
q:
	O = bk + base.I32_trunc_sat_f32_s(T)
	s = az
	bO = bF
	bP = bG
	bQ = bH
	bR = bI
	bS = bJ
	bT = bK
	bU = bL
aj:
	aC = base.F32_floor(s)
	if base.F32_eq(base.F32_floor(az), aC) != 0 {
		goto ak
	}
	if base.F32_ne(s, bE) != 0 {
		goto al
	}
	U = s
	aD = base.F32_sub(S, bE)
r:
	V = base.F32_mul(aB, aD)
	if O < c9 {
		goto e
	}
	da = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[15])))
	if da < O {
		goto e
	}
	P = bh + base.I32_trunc_sat_f32_s(U)
	db = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[16])))
	if P < db {
		goto e
	}
	dc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[17])))
	if dc < P {
		goto e
	}
	if bq != 0 {
		goto am
	}
	dg = *(*int32)(unsafe.Add(a, uint32(c)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg+O<<2)))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(dh+P))))
	Q = di
an:
	dj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[18])))
	if Q != dj {
		goto ao
	}
	bt = 2130706432
ap:
	aw = Q << 2
	dl = *(*int32)(unsafe.Add(a, uint32(c+16+aw)))
	dm = *(*int32)(unsafe.Add(a, uint32(aw+(c+1040))))
	dn = *(*int32)(unsafe.Add(a, uint32(aw+(c+2064))))
	q = bt + dl<<16 + dm<<8 + dn
s:
	bu = 127
	bv = int32(uint32(q)>>24) & bu
	W = base.F32_mul(V, base.F32_convert_i32_u(bv^bu))
	ax = 255
	X = base.F32_add(bQ, base.F32_mul(W, base.F32_convert_i32_u(q&ax)))
	Y = base.F32_add(bO, base.F32_mul(W, base.F32_convert_i32_u(int32(uint32(q)>>8)&ax)))
	Z = base.F32_add(bP, base.F32_mul(W, base.F32_convert_i32_u(int32(uint32(q)>>16)&ax)))
	i = base.F32_add(bR, V)
	aa = base.F32_add(bU, V)
	ab = base.F32_add(bS, base.F32_mul(V, base.F32_convert_i32_u(bv)))
	v = base.F32_add(bT, W)
	bX = base.F32_add(U, float32(1))
	if base.F32_lt(bX, S) != 0 {
		s = bX
		bO = Y
		bP = Z
		bQ = X
		bR = i
		bS = ab
		bT = v
		bU = aa
		goto aj
	}
	bY = base.F32_add(T, float32(1))
	if base.F32_lt(bY, R) != 0 {
		r = bY
		bF = Y
		bG = Z
		bH = X
		bI = i
		bJ = ab
		bK = v
		bL = aa
		goto ag
	}
	if base.F32_ne(i, float32(0)) != 0 {
		goto aq
	}
	aE = Y
	aF = Z
	aG = X
	aH = ab
ar:
	if base.F32_ne(v, float32(0)) != 0 {
		goto as
	}
	aI = aE
	aJ = aF
	aK = aG
at:
	if base.F32_ge(aK, float32(255.5)) != 0 {
		goto au
	}
	bZ = base.F32_add(aK, float32(0.5))
av:
	if base.F32_ge(aJ, float32(255.5)) != 0 {
		goto aw
	}
	b0 = base.F32_add(aJ, float32(0.5))
ax:
	if base.F32_ge(aH, float32(127.5)) != 0 {
		goto ay
	}
	b1 = base.F32_add(aH, float32(0.5))
az:
	if base.F32_ge(aI, float32(255.5)) != 0 {
		goto aA
	}
	b2 = base.F32_add(aI, float32(0.5))
aB:
	Fn2115(m, u, N, L, base.I32_trunc_sat_f32_s(bZ)+(base.I32_trunc_sat_f32_s(b0)<<16+base.I32_trunc_sat_f32_s(b1)<<24+base.I32_trunc_sat_f32_s(b2)<<8))
	a = m.M
	if av < J+g {
		N = av
		goto af
	}
	bw = L + 1
	if bw < K+p {
		L = bw
		goto ae
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
R:
	cS = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cS
	goto p
S:
	ba = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ba
	k = ba
	goto U
T:
	bb = 0
	Fn9525(m, 9, 10, bb, bb, aq)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto b
V:
	Fn2134(m, u, c, l, n, ar, as, f, o, t, k)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto c
W:
	at = f
	g = l
	H = t
	bh = ar
	goto X
Y:
	au = o
	p = n
	I = k
	bk = as
	goto Z
aa:
	c7 = base.I32_div_s((bl-F)*H, f)
	J = F - g
	bm = H - c7
	goto ab
ac:
	c8 = base.I32_div_s((bn-G)*I, o)
	K = G - p
	bo = I - c8
	goto ad
ah:
	bM = base.F32_add(base.F32_sub(aA, r), float32(1))
	if base.F32_gt(bM, bB) != 0 {
		goto aC
	}
	bN = bM
aD:
	T = aA
	aB = bN
	goto q
aC:
	bN = bB
	goto aD
ai:
	T = r
	aB = float32(1)
	goto q
ak:
	bV = base.F32_add(base.F32_sub(aC, s), float32(1))
	if base.F32_gt(bV, bD) != 0 {
		goto aE
	}
	bW = bV
aF:
	U = aC
	aD = bW
	goto r
aE:
	bW = bD
	goto aF
al:
	U = s
	aD = float32(1)
	goto r
e:
	bs = 0
	if bq != 0 {
		q = bs
		goto s
	}
	Q = bs
	goto an
am:
	dd = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[19])))
	br = 2
	de = *(*int32)(unsafe.Add(a, uint32(dd+O<<(uint(br)%32))))
	df = *(*int32)(unsafe.Add(a, uint32(de+P<<(uint(br)%32))))
	q = df
	goto s
ao:
	dk = *(*int32)(unsafe.Add(a, uint32(c+6200+Q<<2)))
	bt = dk << 24
	goto ap
aq:
	aE = base.F32_div(Y, i)
	aF = base.F32_div(Z, i)
	aG = base.F32_div(X, i)
	aH = base.F32_div(ab, i)
	goto ar
as:
	if base.F32_ne(aa, float32(0)) != 0 {
		goto aG
	}
	ac = v
aH:
	aI = base.F32_div(aE, ac)
	aJ = base.F32_div(aF, ac)
	aK = base.F32_div(aG, ac)
	goto at
aG:
	ac = base.F32_div(v, aa)
	goto aH
au:
	bZ = float32(255)
	goto av
aw:
	b0 = float32(255)
	goto ax
ay:
	b1 = float32(127)
	goto az
aA:
	b2 = float32(255)
	goto aB
}
func Fn1941(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bQ, b, bR, aD, bS, D, bT, E, f, bU, bV, F, bW, aE, bX, W int32
	var X, aF, aG, aH, G, aI, H, aJ, aK, Y, bY, g, u, bZ, b0, I int32
	var b1, aL, b2, Z, aa, aM, aN, aO, J, aP, K, aQ, b3, ab, aR, b4 int32
	var aS, aT, b5, b6, b7, L, ac, b8, b9, ca, cb, aU, cc, cd, ce, ad int32
	var cf, cg, ch, ci, aV, cj, ae, ck, cl, cm, cn, aW, co, af, cp, cq int32
	var cr, cs, aX, ct, ag, cu, cv, cw, cx, aY, cy, ah, cz, cA, cB, cC int32
	var aZ, cD, ai, cE, a0, cF, cG, a1, a2, cH, cI, N, cJ, a3, h, cK int32
	var y, i, j, cL, cM, O, P, aj, ak, a4, a5, a6, a7, a8, Q, al int32
	var am, a9, R, an, ao, ba, bb, bc, bd, be, bf, bg, cN, cO, c, k int32
	var ap, v, p, cP, cQ, bh, bi, bj, bk, cR, cS, cT, cU, cV, cW, w int32
	var q, S, cX, cY, cZ, c0, c1, c2, bl, c3, c4, c5, c6, c7, e, c8 int32
	var T, c9, da, db, dc, dd, de, bm, df, dg, dh, di, dj, l, bn, aq int32
	var ar, dk, dl, dm, bo, dn, as, at, do, dp, dq, bp, z, A, B, x int32
	var r, au, dr, ds, dt, du, dv, bq, av, aw, dw, br, U, C, bs, bt int32
	var dx, bu, bv, bw, ax, s, ay, V, az, dy, dz, bx, dA, by, dB, bz int32
	var bA, bB, bC, bD, bE, aA, bF, bG, bH, t, bI, bJ, bK, bL, n, o int32
	var d int32
	var bM, aB, dC, bN, aC, bO, bP float64
	bQ = m.G0
	b = bQ - 32
	m.G0 = b
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if bR != 9 {
		goto s
	}
	E = l0 + 48
	f = *(*int32)(unsafe.Add(a, _consts[12]))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bU == 8 {
		goto t
	}
	Y = f
u:
	if Y != 0 {
		goto v
	}
	Fn9525(m, 9, 1, 0, 18, E)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	d = b
b:
	m.G0 = d + 32
	return
s:
	aD = 9
	Fn9524(m, aD, aD)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	D = 0
	Fn9525(m, 1, D, D, D, D)
	a = m.M
	bT = m.ExcPending
	if bT == 0 {
		d = b
		goto b
	}
a:
	return
k:
	ad = l0 + 96
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if cf == 4 {
		goto w
	}
	ch = Fn9548(m, ad, b+8, 4)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if ch != 0 {
		goto l
	}
	aV = 0
	Fn9525(m, 9, 4, aV, aV, ad)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	d = b
	goto b
v:
	cd = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	Fn9525(m, 3, 1, cd+16, 0, E)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	d = b
	goto b
h:
	ac = l0 + 80
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if b8 == 4 {
		goto x
	}
	ca = Fn9548(m, ac, b+12, 3)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if ca != 0 {
		goto k
	}
	aU = 0
	Fn9525(m, 9, 3, aU, aU, ac)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	d = b
	goto b
y:
	b6 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	Fn9525(m, 3, 2, b6+16, 0, u)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	d = b
	goto b
m:
	Fn9525(m, 9, 2, 0, aT, aS)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	d = b
	goto b
z:
	aR = l0 - -64
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if b4 == 8 {
		L = aR
		goto h
	}
	aS = aR
	aT = 18
	goto m
n:
	u = l0 - -64
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bZ == 8 {
		goto A
	}
	ab = g
B:
	if ab != 0 {
		goto y
	}
	aS = u
	aT = 18
	goto m
t:
	if f == 0 {
		goto z
	}
	bV = *(*int32)(unsafe.Add(a, uint32(E)))
	F = *(*int32)(unsafe.Add(a, uint32(bV)+16))
	if F == f {
		g = f
		goto n
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if bW&1 != 0 {
		goto C
	}
	aH = F
D:
	G = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	aI = base.B2i32(G == f)
	if G == f {
		H = aI
		goto i
	}
	if G != 0 {
		aH = G
		goto D
	}
	H = aI
i:
	aJ = H
E:
	aK = *(*int32)(unsafe.Add(a, _consts[12]))
	if aJ != 0 {
		g = aK
		goto n
	}
	Y = aK
	goto u
C:
	aE = *(*int32)(unsafe.Add(a, uint32(F)+272))
	if aE == 0 {
		goto F
	}
	bX = *(*int32)(unsafe.Add(a, uint32(F)+288))
	W = bX
	X = aE - 1
G:
	aF = *(*int32)(unsafe.Add(a, uint32(W)))
	aG = base.B2i32(aF == f)
	if aF == f {
		H = aG
		goto i
	}
	if X != 0 {
		W = W + 4
		X = X - 1
		goto G
	}
	H = aG
	goto i
F:
	aJ = 0
	goto E
A:
	if g == 0 {
		L = u
		goto h
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(u)))
	I = *(*int32)(unsafe.Add(a, uint32(b0)+16))
	if I == g {
		L = u
		goto h
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if b1&1 != 0 {
		goto H
	}
	aO = I
I:
	J = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	aP = base.B2i32(J == g)
	if J == g {
		K = aP
		goto j
	}
	if J != 0 {
		aO = J
		goto I
	}
	K = aP
j:
	aQ = K
J:
	if aQ != 0 {
		L = u
		goto h
	}
	b3 = *(*int32)(unsafe.Add(a, _consts[12]))
	ab = b3
	goto B
H:
	aL = *(*int32)(unsafe.Add(a, uint32(I)+272))
	if aL == 0 {
		goto K
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(I)+288))
	Z = b2
	aa = aL - 1
L:
	aM = *(*int32)(unsafe.Add(a, uint32(Z)))
	aN = base.B2i32(aM == g)
	if aM == g {
		K = aN
		goto j
	}
	if aa != 0 {
		Z = Z + 4
		aa = aa - 1
		goto L
	}
	K = aN
	goto j
K:
	aQ = 0
	goto J
x:
	b9 = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b9
	goto k
l:
	ae = l0 + 112
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if ck == 4 {
		goto M
	}
	cm = Fn9548(m, ae, b+28, 5)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if cm != 0 {
		goto o
	}
	aW = 0
	Fn9525(m, 9, 5, aW, aW, ae)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	d = b
	goto b
w:
	cg = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cg
	goto l
o:
	af = l0 + 128
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if cp == 4 {
		goto N
	}
	cr = Fn9548(m, af, b+24, 6)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if cr != 0 {
		goto p
	}
	aX = 0
	Fn9525(m, 9, 6, aX, aX, af)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	d = b
	goto b
M:
	cl = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cl
	goto o
p:
	ag = l0 + 144
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+152)))
	if cu == 4 {
		goto O
	}
	cw = Fn9548(m, ag, b+20, 7)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	if cw != 0 {
		goto q
	}
	aY = 0
	Fn9525(m, 9, 7, aY, aY, ag)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	d = b
	goto b
N:
	cq = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cq
	goto p
q:
	ah = l0 + 160
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+168)))
	if cz == 4 {
		goto P
	}
	cB = Fn9548(m, ah, b+16, 8)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	if cB != 0 {
		goto r
	}
	aZ = 0
	Fn9525(m, 9, 8, aZ, aZ, ah)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	d = b
	goto b
O:
	cv = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cv
	goto q
r:
	ai = l0 + 176
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+184)))
	if cE == 4 {
		goto Q
	}
	cF = Fn9548(m, ai, b+4, 9)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if cF == 0 {
		goto R
	}
	cI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	N = cI
S:
	cJ = *(*int32)(unsafe.Add(a, uint32(E)))
	a3 = 8
	h = *(*int32)(unsafe.Add(a, uint32(cJ-a3)))
	cK = *(*int32)(unsafe.Add(a, uint32(L)))
	y = *(*int32)(unsafe.Add(a, uint32(cK-a3)))
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cM = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = *(*int32)(unsafe.Add(a, uint32(b)+16))
	P = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if P <= 0 {
		n = l1
		o = b
		goto c
	}
	if O <= 0 {
		n = l1
		o = b
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aj <= i {
		n = l1
		o = b
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ak <= j {
		n = l1
		o = b
		goto c
	}
	a4 = 0
	a5 = i + P
	if (base.B2i32(i <= a4)|base.B2i32(uint32(P) <= uint32(i^2147483647)))&base.B2i32(a5 <= a4) != 0 {
		n = l1
		o = b
		goto c
	}
	a6 = 0
	a7 = O + j
	if (base.B2i32(j <= a6)|base.B2i32(uint32(O) <= uint32(j^2147483647)))&base.B2i32(a7 <= a6) != 0 {
		n = l1
		o = b
		goto c
	}
	a8 = 0
	if a8 < i {
		goto T
	}
	Q = a8
U:
	if i < 0 {
		goto V
	}
	al = P
W:
	if aj < al+Q {
		goto X
	}
	am = al
Y:
	if am <= 0 {
		n = l1
		o = b
		goto c
	}
	a9 = 0
	if a9 < j {
		goto Z
	}
	R = a9
aa:
	if j < 0 {
		goto ab
	}
	an = O
ac:
	if ak < an+R {
		goto ad
	}
	ao = an
ae:
	if ao <= 0 {
		n = l1
		o = b
		goto c
	}
	ba = 100
	bb = 2064
	bc = 1040
	bd = 16
	be = 31
	bf = cL - i&(i>>(uint(be)%32))
	bM = float64(100)
	bg = cM - j&(j>>(uint(be)%32))
	cN = l1
	cO = b
	c = h
	k = y
	ap = h + 6200
	v = bg
	p = R
	cP = am + bf
	aB = base.F64_div(base.F64_convert_i32_s(N), bM)
	cQ = Q
	bh = h + 3088
	bi = h + bb
	bj = h + bc
	bk = h + bd
	cR = base.B2i32(h == y) & base.B2i32(N == ba)
	cS = y + bb
	cT = y + bc
	cU = y + bd
	cV = bf
	dC = base.F64_div(base.F64_convert_i32_s(ba-N), bM)
	cW = ao + bg
af:
	w = cV
	q = cQ
ag:
	S = 0
	cX = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[14])))
	if v < cX {
		e = S
		goto e
	}
	cY = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[15])))
	if cY < v {
		e = S
		goto e
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[16])))
	if w < cZ {
		e = S
		goto e
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[17])))
	if c0 < w {
		e = S
		goto e
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[13])))
	if c1 != 0 {
		goto ah
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(k)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5+v<<2)))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(c6+w))))
	e = c7
e:
	c8 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[18])))
	if e != c8 {
		goto ai
	}
aj:
	bI = 1
	bJ = w + bI
	if bJ < cP {
		w = bJ
		q = q + bI
		goto ag
	}
	bK = 1
	bL = v + bK
	if bL < cW {
		v = bL
		p = p + bK
		goto af
	}
	n = cN
	o = cO
c:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 3
	d = o
	goto b
P:
	cA = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cA
	goto r
Q:
	a0 = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a0
	N = a0
	goto S
R:
	a1 = 9
	a2 = 0
	Fn9525(m, a1, a1, a2, a2, ai)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	d = b
	goto b
T:
	Q = i
	goto U
V:
	al = a5
	goto W
X:
	am = aj - Q
	goto Y
Z:
	R = j
	goto aa
ab:
	an = a7
	goto ac
ad:
	ao = ak - R
	goto ae
ah:
	c2 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[19])))
	bl = 2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2+v<<(uint(bl)%32))))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3+w<<(uint(bl)%32))))
	e = c4
	goto e
ai:
	if cR != 0 {
		t = e
		goto d
	}
	T = 0
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14])))
	if p < c9 {
		l = T
		goto f
	}
	da = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[15])))
	if da < p {
		l = T
		goto f
	}
	db = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[16])))
	if q < db {
		l = T
		goto f
	}
	dc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[17])))
	if dc < q {
		l = T
		goto f
	}
	dd = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[13])))
	if dd != 0 {
		goto ak
	}
	dh = *(*int32)(unsafe.Add(a, uint32(c)))
	di = *(*int32)(unsafe.Add(a, uint32(dh+p<<2)))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(di+q))))
	l = dj
f:
	bn = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[13])))
	if bn != 0 {
		goto al
	}
	ar = l << 2
	dk = *(*int32)(unsafe.Add(a, uint32(bk+ar)))
	dl = *(*int32)(unsafe.Add(a, uint32(ar+bj)))
	dm = *(*int32)(unsafe.Add(a, uint32(ar+bi)))
	bN = base.F64_add(base.F64_mul(base.F64_convert_i32_s(dk), float64(0.299)), base.F64_mul(base.F64_convert_i32_s(dl), float64(0.587)))
	bo = dm
am:
	aC = base.F64_mul(dC, base.F64_promote_f32(base.F32_demote_f64(base.F64_add(bN, base.F64_mul(base.F64_convert_i32_s(bo), float64(0.114))))))
	dn = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[13])))
	if dn != 0 {
		goto an
	}
	at = e << 2
	do = *(*int32)(unsafe.Add(a, uint32(cS+at)))
	dp = *(*int32)(unsafe.Add(a, uint32(at+cU)))
	dq = *(*int32)(unsafe.Add(a, uint32(at+cT)))
	bp = do
	bO = base.F64_convert_i32_s(dp)
	bP = base.F64_convert_i32_s(dq)
ao:
	z = base.I32_trunc_sat_f64_s(base.F64_add(aC, base.F64_mul(aB, bP)))
	A = base.I32_trunc_sat_f64_s(base.F64_add(aC, base.F64_mul(aB, bO)))
	B = base.I32_trunc_sat_f64_s(base.F64_add(aC, base.F64_mul(aB, base.F64_convert_i32_s(bp))))
	if bn == 0 {
		goto ap
	}
	bt = z<<8 + A<<16 + B
	if bt != -1 {
		t = bt
		goto d
	}
aq:
	dx = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[13])))
	if dx != 0 {
		goto ar
	}
as:
	bu = -1
	bv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bv <= 0 {
		t = bu
		goto d
	}
	bw = 0
	ax = bu
	s = ap
	ay = bw
	V = bw
	az = 1
at:
	dy = *(*int32)(unsafe.Add(a, uint32(s-3112)))
	if dy == 0 {
		goto au
	}
	aA = ax
	bF = V
	bG = az
av:
	bH = ay + 1
	if bv != bH {
		ax = aA
		s = s + 4
		ay = bH
		V = bF
		az = bG
		goto at
	}
	t = aA
d:
	Fn2115(m, c, q, p, t)
	a = m.M
	goto aj
ak:
	de = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[19])))
	bm = 2
	df = *(*int32)(unsafe.Add(a, uint32(de+p<<(uint(bm)%32))))
	dg = *(*int32)(unsafe.Add(a, uint32(df+q<<(uint(bm)%32))))
	l = dg
	goto f
al:
	aq = 255
	bN = base.F64_add(base.F64_mul(base.F64_convert_i32_u(int32(uint32(l)>>16)&aq), float64(0.299)), base.F64_mul(base.F64_convert_i32_u(int32(uint32(l)>>8)&aq), float64(0.587)))
	bo = l & aq
	goto am
an:
	as = 255
	bp = e & as
	bO = base.F64_convert_i32_u(int32(uint32(e)>>16) & as)
	bP = base.F64_convert_i32_u(int32(uint32(e)>>8) & as)
	goto ao
ar:
	t = z<<8 + A<<16 + B
	goto d
ap:
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < x {
		goto aw
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x + 1
	U = x
ay:
	C = U << 2
	*(*int32)(unsafe.Add(a, uint32(bj+C))) = z
	*(*int32)(unsafe.Add(a, uint32(C+bk))) = A
	*(*int32)(unsafe.Add(a, uint32(C+bi))) = B
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(C+ap))) = bs
	*(*int32)(unsafe.Add(a, uint32(C+bh))) = bs
	if U != -1 {
		t = U
		goto d
	}
	goto aq
aw:
	r = ap
	au = 0
az:
	dr = *(*int32)(unsafe.Add(a, uint32(r-3112)))
	if dr != 0 {
		goto g
	}
	ds = *(*int32)(unsafe.Add(a, uint32(r-6184)))
	if ds != A {
		goto g
	}
	dt = *(*int32)(unsafe.Add(a, uint32(r-5160)))
	if dt != z {
		goto g
	}
	du = *(*int32)(unsafe.Add(a, uint32(r-4136)))
	if du != B {
		goto g
	}
	dv = *(*int32)(unsafe.Add(a, uint32(r)))
	if dv != 0 {
		goto g
	}
	t = au
	goto d
aA:
	av = bh
	aw = 0
aB:
	dw = *(*int32)(unsafe.Add(a, uint32(av)))
	if dw != 0 {
		goto aC
	}
	br = aw + 1
	if x != br {
		av = av + 4
		aw = br
		goto aB
	}
	if x == 256 {
		goto as
	}
	goto ax
g:
	bq = au + 1
	if x != bq {
		r = r + 4
		au = bq
		goto az
	}
	goto aA
aC:
	U = aw
	goto ay
au:
	dz = *(*int32)(unsafe.Add(a, uint32(s-5160)))
	bx = dz - z
	dA = *(*int32)(unsafe.Add(a, uint32(s-6184)))
	by = dA - A
	dB = *(*int32)(unsafe.Add(a, uint32(s-4136)))
	bz = dB - B
	bA = *(*int32)(unsafe.Add(a, uint32(s)))
	bB = bx*bx + by*by + bz*bz + bA*bA
	bC = az | base.B2i32(bB < V)
	if bC != 0 {
		goto aD
	}
	bD = V
aE:
	if bC != 0 {
		goto aF
	}
	bE = ax
aG:
	aA = bE
	bF = bD
	bG = 0
	goto av
aD:
	bD = bB
	goto aE
aF:
	bE = ay
	goto aG
}
func Fn3159(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, q, aQ, r, s, aR, t, u, aS, v, aT, aU, aV, w, x, y int32
	var z, aW, aX, A, B, C, i, j, k, l, D, E, F, aY, b, d int32
	var e, G, H, aZ, I, J, a0, a1, K, L, a2, N, a3, a4, a5, O int32
	var a6, h, P, Q, a7, a8, a9, R, S, ba, bb, T, bc, U, bd, be int32
	var V, W, X, bf, Y, bg, bh, bi, Z, bj, aa, bk, ab, ac, bl, bm int32
	var ad, ae, bn, af, bo, bp, bq, ag, br, bs, bt, bu, ah, ai, bv, aj int32
	var bw, bx, by, ak, bz, al, am, an, bA, ao, bB, bC, bD, ap, bE, bF int32
	var aq, n, ar, bG, bH, as, at, au, av, bI, bJ, bK, aw, bL, bM, bN int32
	var ax, bO, ay, az, aA, aB, bP, bQ, bR, aC, aD, aE, bS, bT, aF, aG int32
	var bU, bV, aH, bW, bX, bY, o, aI, aJ, bZ, b0, g, b1, aK, b2, aL int32
	var aM, b3, aN, b4, b5, b6, aO, b7, b8, b9, c, aP, f int32
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = p
	q = 1
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+33)))
	if aQ == q {
		goto k
	}
l:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	if x != 0 {
		goto m
	}
	if uint32(l2) <= uint32(w) {
		goto n
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = aX
	B = p
	C = 0
o:
	i = C
	j = A
	k = x
	l = B
e:
	if i == 0 {
		goto p
	}
	b = j
	d = k
	e = l
q:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if G != 6 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 7
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	switch aD - 36 {
	case 0:
		goto s
	default:
	case 4:
		goto t
	}
f:
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(aE)
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bT - 1
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aF == aE {
		goto u
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(e) < uint32(aG+b) {
		goto v
	}
	aH = aG << 2
	if aH != 0 {
		goto w
	}
x:
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = bX + bY
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(aJ) <= uint32(o) {
		goto y
	}
	b0 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(b0)
	b = o
	d = aI
	e = aJ
	goto q
c:
	return f
k:
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(r)
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if s == r {
		f = q
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(aR) < uint32(t+u) {
		goto z
	}
	v = t << 2
	if v != 0 {
		goto A
	}
B:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aU + aV
	goto l
z:
	aS = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(aS)
	return 15
A:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, aT+u<<2, s, v)
	goto B
b:
	aP = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aP
	f = aP
	goto c
C:
	A = y
	B = z
	C = 1
	goto o
m:
	if uint32(l2) <= uint32(w) {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if !(uint32(z) <= uint32(y)) {
		aW = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(aW)
		goto C
	}
	return 15
n:
	return 0
p:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if !(uint32(D) <= uint32(j)) {
		E = *(*int32)(unsafe.Add(a, uint32(l1)))
		F = 1
		*(*int32)(unsafe.Add(a, uint32(l1))) = E + F
		aY = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
		i = F
		k = aY
		l = D
		goto e
	}
	return 15
a:
	i = 0
	j = c
	k = d
	l = e
	goto e
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = g
	b1 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(b1)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = g
	aK = 1
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if b2 == aK {
		goto D
	}
	b8 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(b8)
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(b9) {
		goto b
	}
	c = b
	goto a
E:
	g = 1
	goto d
F:
	g = 0
	goto d
r:
	switch G {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto I
	case 3:
		goto J
	case 4:
		goto K
	case 5:
	default:
		c = b
		goto a
	}
	switch d&255 - 36 {
	case 0, 4:
		goto L
	default:
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bN - 1
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(ax)
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = bO
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ay == ax {
		goto M
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(e) < uint32(az+b) {
		goto N
	}
	aB = az << 2
	if aB != 0 {
		goto O
	}
P:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aC = bQ + bR
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aC
	c = aC
	goto a
K:
	al = d & 255
	if al == 27 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 3
	if 93 < uint32((d-33)&255) {
		goto g
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	aq = al + bF*94 - 3135
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aq
	n = *(*int32)(unsafe.Add(a, uint32(aq<<2)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = n
	if n == 2097151 {
		goto g
	}
	ar = b + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ar
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bG+b<<2))) = n
	bH = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(bH) < uint32(l2) {
		c = ar
		goto a
	}
	return 0
J:
	if d&255 == 27 {
		goto R
	}
	bt = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(bt)
	if uint32((d-33)&255) <= 93 {
		goto S
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ah == 0 {
		goto T
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(e) < uint32(ai+b) {
		goto U
	}
	aj = ai << 2
	if aj != 0 {
		goto V
	}
W:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	by = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ak = bx + by
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ak
	bz = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(bz) < uint32(l2) {
		c = ak
		goto a
	}
	return 0
I:
	aa = d & 255
	if aa == 27 {
		goto X
	}
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(ab)
	if uint32((d-33)&255) <= 62 {
		goto Y
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ad == 0 {
		goto Z
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(e) < uint32(ae+b) {
		goto aa
	}
	af = ae << 2
	if af != 0 {
		goto ab
	}
ac:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ag = bp + bq
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ag
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(br) < uint32(l2) {
		c = ag
		goto a
	}
	return 0
H:
	h = d & 255
	switch h - 14 {
	case 0, 1:
		goto h
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		goto i
	case 13:
		goto ad
	default:
	}
	if h == 92 {
		goto ae
	}
	if h != 126 {
		goto i
	}
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(P)
	Q = b + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = Q
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(a7+b<<2))) = 8254
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(a8) < uint32(l2) {
		c = Q
		goto a
	}
	f = P
	goto c
G:
	H = d & 255
	if H == 27 {
		goto af
	}
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(I)
	if base.I32_extend8_s(d) < I {
		goto j
	}
	if 253 < uint32((d-16)&255) {
		goto j
	}
	J = b + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = J
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(a0+b<<2))) = H
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(a1) < uint32(l2) {
		c = J
		goto a
	}
	return 0
af:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 5
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(aZ) < uint32(l2) {
		c = b
		goto a
	}
	goto b
j:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if K == 0 {
		goto ag
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(e) < uint32(L+b) {
		goto ah
	}
	N = L << 2
	if N != 0 {
		goto ai
	}
aj:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	O = a4 + a5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = O
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(a6) < uint32(l2) {
		c = O
		goto a
	}
	return 0
ag:
	return 1
ah:
	a2 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(a2)
	return 15
ai:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, a3+b<<2, K, N)
	goto aj
h:
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(V)
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if W == V {
		goto ak
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(e) < uint32(X+b) {
		goto al
	}
	Y = X << 2
	if Y != 0 {
		goto am
	}
an:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Z = bh + bi
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = Z
	bj = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(bj) < uint32(l2) {
		c = Z
		goto a
	}
	return 0
i:
	T = 0
	if base.I32_extend8_s(d) < T {
		goto h
	}
	bc = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(bc)
	U = b + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = U
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bd+b<<2))) = h
	be = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(be) < uint32(l2) {
		c = U
		goto a
	}
	f = T
	goto c
ae:
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(R)
	S = b + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = S
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(ba+b<<2))) = 165
	bb = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(bb) < uint32(l2) {
		c = S
		goto a
	}
	f = R
	goto c
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 5
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(a9) < uint32(l2) {
		c = b
		goto a
	}
	goto b
ak:
	return 1
al:
	bf = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(bf)
	return 15
am:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bg+b<<2, W, Y)
	goto an
X:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 5
	bk = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(bk) < uint32(l2) {
		c = b
		goto a
	}
	goto b
Y:
	ac = b + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ac
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bl+b<<2))) = aa + 65344
	bm = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(bm) < uint32(l2) {
		c = ac
		goto a
	}
	f = ab
	goto c
Z:
	return 1
aa:
	bn = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(bn)
	return 15
ab:
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bo+b<<2, ad, af)
	goto ac
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 5
	bs = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(bs) < uint32(l2) {
		c = b
		goto a
	}
	goto b
S:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(d)
	bu = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(bu) < uint32(l2) {
		c = b
		goto a
	}
	goto b
T:
	return 1
U:
	bv = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(bv)
	return 15
V:
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bw+b<<2, ah, aj)
	goto W
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 5
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if am == 0 {
		goto ao
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(e) < uint32(an+b) {
		goto ap
	}
	ao = an << 2
	if ao != 0 {
		goto aq
	}
ar:
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ap = bC + bD
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ap
	bE = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(bE) < uint32(l2) {
		c = ap
		goto a
	}
	return 0
ao:
	return 1
ap:
	bA = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(bA)
	return 15
aq:
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bB+b<<2, am, ao)
	goto ar
g:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if as == 0 {
		goto as
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(e) < uint32(at+b) {
		goto at
	}
	av = at << 2
	if av != 0 {
		goto au
	}
av:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aw = bJ + bK
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aw
	bL = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(bL) < uint32(l2) {
		c = aw
		goto a
	}
	return 0
as:
	return 1
at:
	au = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(au)
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(au)
	return 15
au:
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bI+b<<2, as, av)
	goto av
L:
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 6
	bM = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(bM) < uint32(l2) {
		c = b
		goto a
	}
	goto b
M:
	return 1
N:
	aA = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(aA)
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(aA)
	return 15
O:
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bP+b<<2, ay, aB)
	goto P
s:
	if d&253 != 64 {
		goto f
	}
	g = 3
	goto d
t:
	switch d&255 - 66 {
	case 0:
		goto F
	default:
		goto f
	case 7:
		g = 2
		goto d
	case 8:
		goto E
	}
u:
	return 1
v:
	bU = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(bU)
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(aD)
	bV = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(bV)
	return 15
w:
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bW+b<<2, aF, aH)
	goto x
y:
	bZ = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(bZ)
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(aI)
	return 15
D:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aL == 0 {
		f = aK
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(e) < uint32(aM+b) {
		goto aw
	}
	aN = aM << 2
	if aN != 0 {
		goto ax
	}
ay:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aO = b5 + b6
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aO
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(b7) < uint32(l2) {
		c = aO
		goto a
	}
	return 0
aw:
	b3 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(b3)
	return 15
ax:
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, b4+b<<2, aL, aN)
	goto ay
}
func Fn3785(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aP, aQ, e, ag, j, g, aR, aS, aT, aU, B, C, D, E, F, aV int32
	var h, aW, aX, G, ah, ai, aj, r, aY, aZ, a0, a1, a2, a3, a4, a5 int32
	var a6, a7, a8, a9, ba, bb, bc, bd, ak, s, t, al, be, bf, bg, bh int32
	var bi, bj, bk, bl, bm, k, am, l, n, bn, an, bo, o, H, I, J int32
	var ao, p, bp, bq, K, L, ap, br, bs, i, aq, ar, N, O, as, P int32
	var at, Q, R, bt, f, S, T, U, au, V, av, W, X, bu, Y, aw int32
	var Z, c, q, bv, ax, ay, bw, bx, by, bz, bA, bB, bC, bD, bE, bF int32
	var bG, bH, bI, bJ, d, aa, bK, bL, az, aA, aB, ab, aC, u, bM, bN int32
	var bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, v, w int32
	var aD, b2, b3, b4, b5, b6, b7, b8, b9, ca, aE, aF, aG, aH, aI, ac int32
	var aJ, cb, ad, aK, cc, cd, ce, cf, aL, x, cg, ch, ci, cj, ck, cl int32
	var cm, cn, co, cp, cq, cr, cs, ct, cu, cv, y, z, aM, cw, cx, cy int32
	var cz, cA, cB, cC, cD, aN, aO, cE, cF, ae, cG, cH, cI, cJ, cK, cL int32
	var cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, b, A, af, cY int32
	aP = m.G0
	m.G0 = aP - 32
	aQ = m.G0
	if aQ < 0 {
		goto w
	}
x:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ag = e & 15
	if ag != 1 {
		goto y
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if 24 < uint32(B) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = 0
	C = e & -16
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = C
	D = 2
	E = int32(*(*uint16)(unsafe.Add(a, uint32(B<<(uint(D)%32))+uint32(_consts[21]))))
	F = B + base.B2i32(l0 == 769)&(base.B2i32(E == 596)|base.B2i32(E == 652)|base.B2i32(uint32((E-601)&65535) < uint32(D)))
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(F<<(uint(D)%32))+uint32(_consts[22]))))
	if aV != l0 {
		goto z
	}
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[23]))))
	c = bm
	q = C
m:
	if uint32(c) <= 127 {
		aN = c
		aO = q
		goto n
	}
	if uint32(c) <= 255 {
		goto A
	}
	if 32511 < uint32(c) {
		goto B
	}
	d = c
	aa = q
o:
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	switch bL - 30 {
	case 0:
		goto C
	default:
	case 7:
		goto D
	}
	if aa&65280 != 512 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 512
	v = int32(uint32(d) >> 8)
	w = d & 255
i:
	aD = -1
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b4 = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, v, b2)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if b4 < 0 {
		b = aD
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b8 = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, w, b6)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if 0 <= b8 {
		goto c
	}
	b = aD
b:
	af = b
p:
	cY = m.G0
	m.G0 = cY + 32
	return af
w:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = e + 1
	af = 0
	goto p
G:
	A = g - 2
	goto g
H:
	A = g - 1
	goto g
c:
	af = 0
	goto p
d:
	b = -1
	goto b
q:
	cW = Fn3927(m, l0, l1)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	if 0 <= cW {
		goto c
	}
	goto d
n:
	cE = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	if cF != 43 {
		goto r
	}
	if aO&65280 == 0 {
		goto r
	}
	ae = -1
	cG = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	cH = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cI = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, 27, cG)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if cI < 0 {
		b = ae
		goto b
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	cL = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cM = m.T0[cL].(func(*base.Module, int32, int32) int32)(m, 40, cK)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if cM < 0 {
		b = ae
		goto b
	}
	cO = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	cP = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cQ = m.T0[cP].(func(*base.Module, int32, int32) int32)(m, 66, cO)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	if cQ < 0 {
		b = ae
		goto b
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	cS = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	cT = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cU = m.T0[cT].(func(*base.Module, int32, int32) int32)(m, aN, cS)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	if 0 <= cU {
		goto c
	}
	goto d
I:
	if l0 != 0 {
		goto q
	}
	aN = 0
	aO = e
	goto n
B:
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	aE = *(*int32)(unsafe.Add(a, uint32(ca)))
	if aE == 37 {
		goto J
	}
	aJ = int32(uint32(c)>>8) & 255
	if uint32(aJ-127) <= 25 {
		goto K
	}
	ad = c
L:
	aK = c & 255
	if aE == 30 {
		goto M
	}
	if q&65280 != 512 {
		goto N
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 512
	y = ad
	z = aK
j:
	aM = -1
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	cx = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cy = m.T0[cx].(func(*base.Module, int32, int32) int32)(m, y, cw)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if cy < 0 {
		b = aM
		goto b
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cC = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, z, cA)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if cC < 0 {
		b = aM
		goto b
	}
	goto c
f:
	k = 0
	if l0 < k {
		S = k
		goto t
	}
	if uint32(l0) <= 1119 {
		goto O
	}
	if uint32(l0) < 12288 {
		o = k
		goto u
	}
	if uint32(l0) < 12544 {
		goto P
	}
	if uint32(l0) < 19968 {
		o = k
		goto u
	}
	if uint32(l0) < 40960 {
		goto Q
	}
	if 65280 <= uint32(l0) {
		goto R
	}
	if uint32(l0-64107) < 4294967204 {
		S = k
		goto t
	}
	l = -64015
	n = 4
h:
	bn = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[24])))
	an = 1
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(bn+l<<(uint(an)%32)+l0<<(uint(an)%32)))))
	o = bo
u:
	if 12287 < uint32(l0-7680) {
		f = o
		goto e
	}
	if o != 0 {
		f = o
		goto e
	}
	H = 408
	I = 0
S:
	J = H + I
	ao = 1
	p = J >> (uint(ao) % 32)
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(J&2147483646<<(uint(ao)%32))+uint32(_consts[25]))))
	if uint32(l0) < uint32(bp) {
		goto T
	}
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(J<<1|2)+uint32(_consts[25]))))
	if uint32(l0&65535) <= uint32(bq) {
		goto U
	}
	K = H
	L = p + 1
V:
	if L <= K {
		H = K
		I = L
		goto S
	}
	i = 0
k:
	if 42663 < uint32(l0-131083) {
		f = i
		goto e
	}
	aq = 0
	if aq < i {
		f = i
		goto e
	}
	ar = l0 - 131072
	N = aq
	O = 302
W:
	as = N + O
	P = int32(uint32(as) >> 1)
	at = int32(*(*uint16)(unsafe.Add(a, uint32(as&-2)+uint32(_consts[26]))))
	if ar < at {
		goto X
	}
	if uint32(ar) <= uint32(at) {
		goto Y
	}
	Q = P + 1
	R = O
Z:
	if Q <= R {
		N = Q
		O = R
		goto W
	}
	f = i
e:
	if 0 < f {
		c = f
		q = e
		goto m
	}
	S = f
t:
	switch l0 - 65093 {
	case 0:
		d = 9022
		aa = e
		goto o
	case 1:
		goto aa
	default:
	}
	if 191 < uint32(l0-63773) {
		goto I
	}
	T = 6
	U = 0
ab:
	au = T + U
	V = int32(uint32(au) >> 1)
	av = int32(*(*uint16)(unsafe.Add(a, uint32(au&-2)+uint32(_consts[27]))))
	if l0 < av {
		goto ac
	}
	if uint32(l0) <= uint32(av) {
		goto ad
	}
	W = T
	X = V + 1
ae:
	if X <= W {
		T = W
		U = X
		goto ab
	}
	Y = S
af:
	if l0 != 0 {
		goto ag
	}
	aw = 0
ah:
	if Y <= 0 {
		goto ai
	}
	Z = Y
aj:
	if Z < 0 {
		goto q
	}
	c = Z
	q = e
	goto m
y:
	if ag != 0 {
		goto f
	}
	if base.B2i32(l0 == 12791)|base.B2i32(uint32(l0-12459) < 30)|(base.B2i32(uint32(l0-596) < 150)|base.B2i32(uint32(l0-12363) < 9)|base.B2i32(l0 == 230)) != 1 {
		goto f
	}
	j = 22409136
	g = 3
ak:
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if aR == l0 {
		goto al
	}
	if g == 27 {
		goto f
	}
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(j+4))))
	if l0 == aS {
		goto G
	}
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(j+8))))
	if l0 == aT {
		goto H
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(j+12))))
	if l0 == aU {
		A = g
		goto g
	}
	j = j + 16
	g = g + 4
	goto ak
al:
	A = g - 3
	goto g
z:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[28]))))
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	switch aX - 30 {
	case 0:
		goto am
	default:
	case 7:
		goto an
	}
	if C != 512 {
		goto ao
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 512
	ak = 127
	s = int32(uint32(h)>>8) & ak
	t = h & ak
l:
	al = -1
	be = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bg = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, s, be)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg < 0 {
		b = al
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bk = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, t, bi)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if 0 <= bk {
		goto x
	}
	b = al
	goto b
am:
	aj = 128
	s = int32(uint32(h)>>8) + aj
	t = h&255 + aj
	goto l
an:
	G = h & 255
	ah = 1
	ai = (int32(uint32(h)>>8)-ah)>>(uint(ah)%32) + 113
	if h&256 != 0 {
		s = ai
		t = G - base.B2i32(uint32(G) < 96) + 32
		goto l
	}
	s = ai
	t = G + 126
	goto l
ao:
	r = -1
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a0 = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, 27, aY)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 < 0 {
		b = r
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a4 = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, 36, a2)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 < 0 {
		b = r
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a8 = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, 40, a6)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 < 0 {
		b = r
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bc = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, 81, ba)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc < 0 {
		b = r
		goto b
	}
	goto ap
a:
	return 0
O:
	am = 0
	l = am
	n = am
	goto h
P:
	l = -12288
	n = 1
	goto h
Q:
	l = -19968
	n = 2
	goto h
R:
	if 65509 < uint32(l0) {
		i = 0
		goto k
	}
	l = -65280
	n = 3
	goto h
U:
	ap = 0
	if p < ap {
		i = ap
		goto k
	}
	br = int32(*(*uint16)(unsafe.Add(a, uint32(p<<1)+uint32(_consts[29]))))
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(p<<2)+uint32(_consts[25]))))
	i = l0 + br - bs
	goto k
T:
	K = p - 1
	L = I
	goto V
Y:
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(P<<1)+uint32(_consts[30]))))
	f = bt
	goto e
X:
	Q = N
	R = P - 1
	goto Z
aa:
	d = 9021
	aa = e
	goto o
ad:
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(V<<1)+uint32(_consts[31]))))
	Y = bu
	goto af
ac:
	W = V - 1
	X = U
	goto ae
ag:
	aw = -1
	goto ah
ai:
	Z = aw
	goto aj
A:
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	ax = *(*int32)(unsafe.Add(a, uint32(bv)))
	if ax == 30 {
		goto aq
	}
	if 62 < uint32(c-161) {
		goto v
	}
	if ax != 37 {
		goto v
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bG = m.T0[bF].(func(*base.Module, int32, int32) int32)(m, c, bE)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if 0 <= bG {
		goto c
	}
	goto d
aq:
	ay = -1
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	by = m.T0[bx].(func(*base.Module, int32, int32) int32)(m, 142, bw)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if by < 0 {
		b = ay
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bC = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, c, bA)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if 0 <= bC {
		goto c
	}
	b = ay
	goto b
v:
	bI = Fn3927(m, l0, l1)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if 0 <= bI {
		goto c
	}
	goto d
C:
	aC = 128
	v = int32(uint32(d)>>8) | aC
	w = d&255 + aC
	goto i
D:
	az = 1
	if uint32(d) < 24320 {
		goto ar
	}
	aA = 177
as:
	aB = int32(uint32(int32(uint32(d)>>8)-az)>>(uint(az)%32)) + aA
	ab = d & 255
	if d&256 != 0 {
		v = aB
		w = ab - base.B2i32(uint32(ab) < 96) + 32
		goto i
	}
	v = aB
	w = ab + 126
	goto i
ar:
	aA = 113
	goto as
E:
	u = -1
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bO = m.T0[bN].(func(*base.Module, int32, int32) int32)(m, 27, bM)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if bO < 0 {
		b = u
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bS = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, 36, bQ)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if bS < 0 {
		b = u
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bW = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, 40, bU)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if bW < 0 {
		b = u
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b0 = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, 81, bY)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if b0 < 0 {
		b = u
		goto b
	}
	goto F
J:
	aF = int32(uint32(c)>>8) & 255
	aG = 1
	if uint32(aF) < 95 {
		goto at
	}
	aH = 177
au:
	aI = (aF-aG)>>(uint(aG)%32) + aH
	ac = c & 255
	if c&256 != 0 {
		goto av
	}
	y = aI
	z = ac + 126
	goto j
at:
	aH = 113
	goto au
av:
	y = aI
	z = ac - base.B2i32(uint32(ac) < 96) + 32
	goto j
K:
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(aJ<<1)+uint32(_consts[32]))))
	ad = cb + 33
	goto L
M:
	cc = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ce = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, 143, cc)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if ce < 0 {
		goto d
	}
	aL = 128
	y = ad | aL
	z = aK | aL
	goto j
N:
	x = -1
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ci = m.T0[ch].(func(*base.Module, int32, int32) int32)(m, 27, cg)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if ci < 0 {
		b = x
		goto b
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	cl = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cm = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, 36, ck)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if cm < 0 {
		b = x
		goto b
	}
	co = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cq = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, 40, co)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if cq < 0 {
		b = x
		goto b
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cu = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, 80, cs)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	if cu < 0 {
		b = x
		goto b
	}
	goto s
	goto s
}
func Fn4172(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ah, e, B, cR, cS, a5, cT, cU, cV, ai, cW, d, cX, a6, a7, cY int32
	var cZ, aj, ak, c0, a8, al, a9, C, D, c1, ba, c2, c3, bb, am, bc int32
	var an, ao, c4, c5, bd, c6, c7, c8, c9, be, da, db, b, dc, dd, de int32
	var df, bf, dg, k, bg, bh, l, ap, bi, dh, bj, aq, bk, E, F, di int32
	var bl, dj, dk, bm, ar, bn, as, G, dl, bo, bp, bq, at, br, dm, n int32
	var bs, dn, bt, do, dp, dq, dr, bu, H, I, ds, J, dt, du, dv, dw int32
	var dx, dy, dz, dA, f, au, dB, dC, dD, bv, dE, g, bw, av, o, aw int32
	var bx, dF, by, ax, bz, K, L, dG, bA, dH, dI, bB, ay, bC, az, N int32
	var dJ, bD, bE, bF, bG, dK, p, bH, dL, bI, dM, dN, dO, dP, bJ, dQ int32
	var dR, dS, bK, bL, O, P, dT, Q, dU, dV, dW, dX, dY, dZ, d0, d1 int32
	var d2, d3, aA, d4, d5, c, d6, d7, d8, d9, bM, ea, q, bN, R, r int32
	var aB, bO, eb, bP, aC, bQ, S, T, ec, bR, ed, ee, bS, aD, bT, aE int32
	var U, bU, ef, eg, eh, aF, ei, ej, V, ek, el, em, en, eo, s, bV int32
	var bW, bX, bY, ep, t, bZ, eq, b0, er, es, et, eu, ev, ew, ex, ey int32
	var ez, eA, eB, eC, b1, b2, aG, eD, eE, eF, b3, eG, u, b4, v, w int32
	var aH, b5, eH, b6, aI, b7, W, X, eI, b8, eJ, eK, b9, aJ, ca, aK int32
	var Y, cb, eL, eM, eN, aL, eO, eP, Z, eQ, eR, eS, eT, eU, h, cc int32
	var cd, ce, cf, eV, x, cg, eW, ch, eX, eY, eZ, e0, e1, e2, e3, e4 int32
	var e5, e6, e7, e8, e9, fa, ci, cj, fb, aM, aN, fc, fd, fe, ff, fg int32
	var fh, fi, fj, aO, ck, cl, fk, i, aP, y, aQ, cm, fl, cn, aR, co int32
	var aa, ab, fm, cp, fn, fo, cq, aS, cr, aT, aU, cs, ct, z, aV, cu int32
	var fp, cv, aW, cw, ac, ad, fq, cx, fr, fs, cy, aX, cz, aY, j, aZ int32
	var cA, cB, A, a0, cC, ft, cD, a1, cE, ae, af, fu, cF, fv, fw, cG int32
	var a2, cH, a3, ag, fx, cI, fy, fz, cJ, fA, cK, cL, fB, cM, fC, fD int32
	var fE, fF, cN, fG, fH, fI, a4, cO, cP, fJ, fK, fL, fM, fN, cQ, fO int32
	_, _, _, _ = cY, c6, fd, fg
	ah = m.G0
	e = ah + -64
	m.G0 = e
	B = Fn9469(m)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	base.MemoryCopy(m, B, l0+4, int32(156))
	if l1 == 0 {
		goto c
	}
	cS = *(*int32)(unsafe.Add(a, _consts[33]))
	a5 = *(*int32)(unsafe.Add(a, uint32(cS)+44))
	cT = *(*int32)(unsafe.Add(a, _consts[34]))
	if uint32(cT) < uint32(a5) {
		goto H
	}
I:
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if cV == 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ai == 0 {
		goto c
	}
	cW = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	d = Fn9851(m, 22752064, 24, ai+16, cW, 0)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[35]))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a7 == 0 {
		goto J
	}
	aj = a7
K:
	ak = *(*int32)(unsafe.Add(a, uint32(a6)+16))
	c0 = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(ak+(c0|aj)<<2)))
	if a8 == -1 {
		goto L
	}
	al = a8 + ak
	a9 = *(*int32)(unsafe.Add(a, uint32(al)+20))
	if a9 == d {
		an = al
		goto o
	}
	C = al
	D = a9
M:
	c1 = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if c1 != aj {
		goto g
	}
	if D == 0 {
		goto g
	}
	ba = *(*int32)(unsafe.Add(a, uint32(D)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ba != c2 {
		goto g
	}
	c3 = Fn27942(m, D+16, d+16, ba)
	a = m.M
	if c3 == 0 {
		an = C
		goto o
	}
g:
	bb = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if bb == -1 {
		goto N
	}
	am = bb + ak
	bc = *(*int32)(unsafe.Add(a, uint32(am)+20))
	if bc != d {
		C = am
		D = bc
		goto M
	}
	an = am
o:
	ao = an
p:
	if ao == 0 {
		goto O
	}
P:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if c8&64 != 0 {
		goto c
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(d)))
	be = c9 - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = be
	if be != 0 {
		goto c
	}
	Fn9438(m, d)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
c:
	db = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if db == 0 {
		goto q
	}
	b = *(*int32)(unsafe.Add(a, _consts[36]))
	dc = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	if dc == 0 {
		goto Q
	}
	dA = m.G0
	f = dA - 32
	m.G0 = f
	au = l0 + 160
	dB = *(*int32)(unsafe.Add(a, uint32(au)+20))
	dC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn11269(m, b, dB+dC, 0)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(au)+20))
	if bv != 0 {
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	m.G0 = f + 32
q:
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	if d5 == 0 {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, _consts[38]))
	d6 = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if d6 == 0 {
		goto T
	}
	aG = l0 + 204
	eD = *(*int32)(unsafe.Add(a, uint32(aG)+20))
	eE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Fn11269(m, c, eD+eE, 0)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aG)+20))
	if b3 != 0 {
		goto U
	}
V:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
f:
	fb = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	if fb != 0 {
		goto W
	}
X:
	if l1 == 0 {
		goto Y
	}
r:
	m.G0 = e - -64
	return B
a:
	return 0
H:
	Fn11878(m, a5)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	goto I
J:
	cY = Fn11765(m, d)
	a = m.M
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aj = cZ
	goto K
L:
	ao = 0
	goto p
N:
	ao = 0
	goto p
O:
	c4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	bd = 0
	c6 = Fn9949(m, d+16, c4, c5, bd, bd)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	goto P
Z:
	fL = *(*int32)(unsafe.Add(a, uint32(I)+8))
	fM = *(*int32)(unsafe.Add(a, uint32(H)+104))
	fN = *(*int32)(unsafe.Add(a, uint32(H)+108))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = fN
	cQ = 16
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = fM + cQ
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = fL + cQ
	Fn11865(m, 1, 9240325, ah+-48)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	de = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn11269(m, b, dd+de, 0)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if bf != 0 {
		goto aa
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	goto q
ac:
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	ds = 1
	*(*uint8)(unsafe.Add(a, _consts[40])) = uint8(ds)
	J = *(*int32)(unsafe.Add(a, uint32(I)+104))
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(J)+4)))
	if dt&64 == 0 {
		goto ad
	}
ae:
	*(*int32)(unsafe.Add(a, _consts[41])) = J
	dv = *(*int32)(unsafe.Add(a, uint32(I)+108))
	*(*int32)(unsafe.Add(a, _consts[42])) = dv
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if dw == 2 {
		goto af
	}
ag:
	dy = *(*int32)(unsafe.Add(a, uint32(I)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = dy + 16
	Fn11865(m, 1, 9252298, e)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	k = dg
	bg = bf * 24
ah:
	bh = k + 20
	l = *(*int32)(unsafe.Add(a, uint32(bh)))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(l)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(ap+(bi|dh)<<2)))
	if bj == -1 {
		goto ai
	}
	aq = bj + ap
	bk = *(*int32)(unsafe.Add(a, uint32(aq)+20))
	if bk == l {
		as = aq
		goto s
	}
	E = aq
	F = bk
aj:
	di = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if di != bi {
		goto h
	}
	if F == 0 {
		goto h
	}
	bl = *(*int32)(unsafe.Add(a, uint32(F)+12))
	dj = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if bl != dj {
		goto h
	}
	dk = Fn27942(m, F+16, l+16, bl)
	a = m.M
	if dk == 0 {
		as = E
		goto s
	}
h:
	bm = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if bm == -1 {
		goto ak
	}
	ar = bm + ap
	bn = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	if bn != l {
		E = ar
		F = bn
		goto aj
	}
	as = ar
s:
	G = as
t:
	if G != 0 {
		goto ac
	}
	dl = *(*int32)(unsafe.Add(a, uint32(k)))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bp = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bo + bp
	bq = *(*int32)(unsafe.Add(a, uint32(bh)))
	at = 24
	br = bo * at
	dm = *(*int32)(unsafe.Add(a, uint32(b)+16))
	n = br + dm
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(n))) = dl
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = bq
	bs = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = bs
	dn = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bt = (bs | dn) << 2
	do = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dp = *(*int32)(unsafe.Add(a, uint32(bt+do)))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(dq+bt))) = br
	dr = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dr + bp
	bu = bg - at
	if bu != 0 {
		k = k + at
		bg = bu
		goto ah
	}
	goto ab
ai:
	G = 0
	goto t
ak:
	G = 0
	goto t
ad:
	du = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = du + 1
	goto ae
af:
	dx = *(*int32)(unsafe.Add(a, uint32(H)+64))
	if dx != 0 {
		goto Z
	}
	goto ag
al:
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	dT = 1
	*(*uint8)(unsafe.Add(a, _consts[40])) = uint8(dT)
	Q = *(*int32)(unsafe.Add(a, uint32(P)+104))
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+4)))
	if dU&64 == 0 {
		goto am
	}
an:
	*(*int32)(unsafe.Add(a, _consts[41])) = Q
	dW = *(*int32)(unsafe.Add(a, uint32(P)+108))
	*(*int32)(unsafe.Add(a, _consts[42])) = dW
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if dX == 2 {
		goto ao
	}
ap:
	dZ = *(*int32)(unsafe.Add(a, uint32(P)+8))
	*(*int32)(unsafe.Add(a, uint32(f))) = dZ + 16
	Fn11865(m, 1, 9252298, f)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	dE = *(*int32)(unsafe.Add(a, uint32(au)+16))
	g = dE
	bw = bv * 24
aq:
	av = g + 20
	o = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(o)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	by = *(*int32)(unsafe.Add(a, uint32(aw+(bx|dF)<<2)))
	if by == -1 {
		goto ar
	}
	ax = by + aw
	bz = *(*int32)(unsafe.Add(a, uint32(ax)+20))
	if bz == o {
		az = ax
		goto u
	}
	K = ax
	L = bz
as:
	dG = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if dG != bx {
		goto i
	}
	if L == 0 {
		goto i
	}
	bA = *(*int32)(unsafe.Add(a, uint32(L)+12))
	dH = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if bA != dH {
		goto i
	}
	dI = Fn27942(m, L+16, o+16, bA)
	a = m.M
	if dI == 0 {
		az = K
		goto u
	}
i:
	bB = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if bB == -1 {
		goto at
	}
	ay = bB + aw
	bC = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	if bC != o {
		K = ay
		L = bC
		goto as
	}
	az = ay
u:
	N = az
v:
	if N != 0 {
		goto al
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(g)))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bE = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bD + bE
	bF = *(*int32)(unsafe.Add(a, uint32(av)))
	bG = bD * 24
	dK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	p = bG + dK
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(p))) = dJ
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = bF
	bH = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = bH
	dL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bI = (bH | dL) << 2
	dM = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dN = *(*int32)(unsafe.Add(a, uint32(bI+dM)))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(dO+bI))) = bG
	dP = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dP + bE
	bJ = *(*int32)(unsafe.Add(a, uint32(av)))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+16)))
	if dQ != 0 {
		goto au
	}
av:
	bK = 24
	bL = bw - bK
	if bL != 0 {
		g = g + bK
		bw = bL
		goto aq
	}
	goto S
ar:
	N = 0
	goto v
at:
	N = 0
	goto v
au:
	dR = *(*int32)(unsafe.Add(a, uint32(g)))
	Fn11606(m, dR, bJ)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	goto av
am:
	dV = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = dV + 1
	goto an
aw:
	d1 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	d2 = *(*int32)(unsafe.Add(a, uint32(O)+104))
	d3 = *(*int32)(unsafe.Add(a, uint32(O)+108))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = d3
	aA = 16
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = d2 + aA
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = d1 + aA
	Fn11865(m, 1, 9240325, f+aA)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	dY = *(*int32)(unsafe.Add(a, uint32(O)+64))
	if dY != 0 {
		goto aw
	}
	goto ap
T:
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Fn11269(m, c, d7+d8, 0)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if bM != 0 {
		goto ax
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	goto f
ax:
	ea = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	q = ea
	bN = bM * 24
az:
	R = q + 20
	r = *(*int32)(unsafe.Add(a, uint32(R)))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(r)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(aB+(bO|eb)<<2)))
	if bP == -1 {
		goto aA
	}
	aC = bP + aB
	bQ = *(*int32)(unsafe.Add(a, uint32(aC)+20))
	if bQ == r {
		aE = aC
		goto w
	}
	S = aC
	T = bQ
aB:
	ec = *(*int32)(unsafe.Add(a, uint32(S)+16))
	if ec != bO {
		goto j
	}
	if T == 0 {
		goto j
	}
	bR = *(*int32)(unsafe.Add(a, uint32(T)+12))
	ed = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if bR != ed {
		goto j
	}
	ee = Fn27942(m, T+16, r+16, bR)
	a = m.M
	if ee == 0 {
		aE = S
		goto w
	}
j:
	bS = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if bS == -1 {
		goto aC
	}
	aD = bS + aB
	bT = *(*int32)(unsafe.Add(a, uint32(aD)+20))
	if bT != r {
		S = aD
		T = bT
		goto aB
	}
	aE = aD
w:
	U = aE
x:
	if U != 0 {
		goto aD
	}
	s = *(*int32)(unsafe.Add(a, uint32(q)))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bW = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bV + bW
	bX = *(*int32)(unsafe.Add(a, uint32(R)))
	bY = bV * 24
	ep = *(*int32)(unsafe.Add(a, uint32(c)+16))
	t = bY + ep
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(t))) = s
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = bX
	bZ = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = bZ
	eq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b0 = (bZ | eq) << 2
	er = *(*int32)(unsafe.Add(a, uint32(c)+16))
	es = *(*int32)(unsafe.Add(a, uint32(b0+er)))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = es
	et = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(et+b0))) = bY
	eu = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = eu + bW
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if ev&8 == 0 {
		goto b
	}
	ew = *(*int32)(unsafe.Add(a, uint32(R)))
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(ew)+16)))
	if ex == 0 {
		goto b
	}
	ey = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(ey)+4)))
	if ez&32 == 0 {
		goto b
	}
	eA = *(*int32)(unsafe.Add(a, _consts[43]))
	eB = *(*int32)(unsafe.Add(a, uint32(s)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA+eC))) = s
b:
	b1 = 24
	b2 = bN - b1
	if b2 != 0 {
		q = q + b1
		bN = b2
		goto az
	}
	goto ay
aA:
	U = 0
	goto x
aC:
	U = 0
	goto x
aD:
	bU = *(*int32)(unsafe.Add(a, uint32(R)))
	ef = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	if ef != 0 {
		goto aE
	}
aF:
	eh = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	if eh != 0 {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(q)))
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+16)))
	if ei&4 != 0 {
		goto b
	}
	ej = 1
	*(*uint8)(unsafe.Add(a, _consts[40])) = uint8(ej)
	V = *(*int32)(unsafe.Add(a, uint32(aF)+320))
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(V)+4)))
	if ek&64 == 0 {
		goto aG
	}
aH:
	*(*int32)(unsafe.Add(a, _consts[41])) = V
	em = *(*int32)(unsafe.Add(a, uint32(aF)+324))
	*(*int32)(unsafe.Add(a, _consts[42])) = em
	en = *(*int32)(unsafe.Add(a, uint32(U)))
	Fn9540(m, 1, en)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	goto f
aE:
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+16)))
	if eg == 0 {
		goto b
	}
	goto aF
aG:
	el = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = el + 1
	goto aH
U:
	eG = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	u = eG
	b4 = b3 * 24
aI:
	v = u + 20
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b5 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	eH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(aH+(b5|eH)<<2)))
	if b6 == -1 {
		goto aJ
	}
	aI = b6 + aH
	b7 = *(*int32)(unsafe.Add(a, uint32(aI)+20))
	if b7 == w {
		aK = aI
		goto y
	}
	W = aI
	X = b7
aK:
	eI = *(*int32)(unsafe.Add(a, uint32(W)+16))
	if eI != b5 {
		goto k
	}
	if X == 0 {
		goto k
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	eJ = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if b8 != eJ {
		goto k
	}
	eK = Fn27942(m, X+16, w+16, b8)
	a = m.M
	if eK == 0 {
		aK = W
		goto y
	}
k:
	b9 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if b9 == -1 {
		goto aL
	}
	aJ = b9 + aH
	ca = *(*int32)(unsafe.Add(a, uint32(aJ)+20))
	if ca != w {
		W = aJ
		X = ca
		goto aK
	}
	aK = aJ
y:
	Y = aK
z:
	if Y != 0 {
		goto aM
	}
	h = *(*int32)(unsafe.Add(a, uint32(u)))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cd = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cc + cd
	ce = *(*int32)(unsafe.Add(a, uint32(v)))
	cf = cc * 24
	eV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	x = cf + eV
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(x))) = h
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = ce
	cg = *(*int32)(unsafe.Add(a, uint32(ce)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = cg
	eW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ch = (cg | eW) << 2
	eX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eY = *(*int32)(unsafe.Add(a, uint32(ch+eX)))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(eZ+ch))) = cf
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e0 + cd
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if e1&8 == 0 {
		goto d
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(v)))
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(e2)+16)))
	if e3 == 0 {
		goto d
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(e4)+4)))
	if e5&32 != 0 {
		goto aN
	}
aO:
	e9 = *(*int32)(unsafe.Add(a, uint32(v)))
	Fn11607(m, h, e9)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
d:
	ci = 24
	cj = b4 - ci
	if cj != 0 {
		u = u + ci
		b4 = cj
		goto aI
	}
	goto V
aJ:
	Y = 0
	goto z
aL:
	Y = 0
	goto z
aM:
	cb = *(*int32)(unsafe.Add(a, uint32(v)))
	eL = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	if eL != 0 {
		goto aP
	}
aQ:
	eN = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	if eN != 0 {
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(u)))
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+16)))
	if eO&4 != 0 {
		goto d
	}
	eP = 1
	*(*uint8)(unsafe.Add(a, _consts[40])) = uint8(eP)
	Z = *(*int32)(unsafe.Add(a, uint32(aL)+320))
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+4)))
	if eQ&64 == 0 {
		goto aR
	}
aS:
	*(*int32)(unsafe.Add(a, _consts[41])) = Z
	eS = *(*int32)(unsafe.Add(a, uint32(aL)+324))
	*(*int32)(unsafe.Add(a, _consts[42])) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(Y)))
	Fn9540(m, 1, eT)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	goto f
aP:
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+16)))
	if eM == 0 {
		goto d
	}
	goto aQ
aR:
	eR = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = eR + 1
	goto aS
aN:
	e6 = *(*int32)(unsafe.Add(a, _consts[43]))
	e7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6+e8))) = h
	goto aO
W:
	aM = *(*int32)(unsafe.Add(a, uint32(B)+56))
	aN = Fn9485(m, aM)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(B)+36)) = aN
	if aM != 0 {
		goto aT
	}
aU:
	fd = 25635629
	fe = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	ff = 1
	*(*uint8)(unsafe.Add(a, _consts[40])) = uint8(ff)
	fg = 25635604
	fh = *(*int32)(unsafe.Add(a, _consts[41]))
	fi = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, _consts[41])) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	if fj != 0 {
		goto aV
	}
aW:
	*(*uint8)(unsafe.Add(a, _consts[40])) = uint8(fe)
	*(*int32)(unsafe.Add(a, _consts[41])) = fh
	goto X
aT:
	base.MemoryFill(m, aN, int32(0), aM)
	goto aU
aV:
	aO = 8
	ck = 0
aX:
	cl = *(*int32)(unsafe.Add(a, _consts[45]))
	fk = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	i = fk + aO
	aP = i - 8
	y = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(cl)+16))
	cm = *(*int32)(unsafe.Add(a, uint32(y)+8))
	fl = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(aQ+(cm|fl)<<2)))
	if cn == -1 {
		goto aY
	}
	aR = cn + aQ
	co = *(*int32)(unsafe.Add(a, uint32(aR)+20))
	if co == y {
		aT = aR
		goto A
	}
	aa = aR
	ab = co
aZ:
	fm = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	if fm != cm {
		goto l
	}
	if ab == 0 {
		goto l
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	fn = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if cp != fn {
		goto l
	}
	fo = Fn27942(m, ab+16, y+16, cp)
	a = m.M
	if fo == 0 {
		aT = aa
		goto A
	}
l:
	cq = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if cq == -1 {
		goto a0
	}
	aS = cq + aQ
	cr = *(*int32)(unsafe.Add(a, uint32(aS)+20))
	if cr != y {
		aa = aS
		ab = cr
		goto aZ
	}
	aT = aS
A:
	aU = aT
B:
	if aU != 0 {
		goto e
	}
	cs = *(*int32)(unsafe.Add(a, _consts[45]))
	ct = i - 4
	z = *(*int32)(unsafe.Add(a, uint32(ct)))
	aV = *(*int32)(unsafe.Add(a, uint32(cs)+16))
	cu = *(*int32)(unsafe.Add(a, uint32(z)+8))
	fp = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(aV+(cu|fp)<<2)))
	if cv == -1 {
		goto a1
	}
	aW = cv + aV
	cw = *(*int32)(unsafe.Add(a, uint32(aW)+20))
	if cw == z {
		aY = aW
		goto C
	}
	ac = aW
	ad = cw
a2:
	fq = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	if fq != cu {
		goto m
	}
	if ad == 0 {
		goto m
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	fr = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if cx != fr {
		goto m
	}
	fs = Fn27942(m, ad+16, z+16, cx)
	a = m.M
	if fs == 0 {
		aY = ac
		goto C
	}
m:
	cy = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if cy == -1 {
		goto a3
	}
	aX = cy + aV
	cz = *(*int32)(unsafe.Add(a, uint32(aX)+20))
	if cz != z {
		ac = aX
		ad = cz
		goto a2
	}
	aY = aX
C:
	j = aY
D:
	if j == 0 {
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(j)))
	cA = *(*int32)(unsafe.Add(a, uint32(aZ)+16))
	if cA&8 != 0 {
		goto a4
	}
	cB = *(*int32)(unsafe.Add(a, _consts[45]))
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	a0 = *(*int32)(unsafe.Add(a, uint32(cB)+16))
	cC = *(*int32)(unsafe.Add(a, uint32(A)+8))
	ft = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(a0+(cC|ft)<<2)))
	if cD == -1 {
		goto a5
	}
	a1 = cD + a0
	cE = *(*int32)(unsafe.Add(a, uint32(a1)+20))
	if cE == A {
		a3 = a1
		goto E
	}
	ae = a1
	af = cE
a6:
	fu = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	if fu != cC {
		goto n
	}
	if af == 0 {
		goto n
	}
	cF = *(*int32)(unsafe.Add(a, uint32(af)+12))
	fv = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if cF != fv {
		goto n
	}
	fw = Fn27942(m, af+16, A+16, cF)
	a = m.M
	if fw == 0 {
		a3 = ae
		goto E
	}
n:
	cG = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if cG == -1 {
		goto a7
	}
	a2 = cG + a0
	cH = *(*int32)(unsafe.Add(a, uint32(a2)+20))
	if cH != A {
		ae = a2
		af = cH
		goto a6
	}
	a3 = a2
E:
	ag = a3
F:
	if ag != 0 {
		goto a8
	}
	fx = *(*int32)(unsafe.Add(a, uint32(aZ)+16))
	cI = fx
a9:
	if cI&8 != 0 {
		cN = 0
		goto G
	}
	fy = *(*int32)(unsafe.Add(a, uint32(i)))
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+12))
	if fz != 0 {
		goto e
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = cJ
	fA = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	if fA&64 != 0 {
		goto ba
	}
	cK = 262
bb:
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = cL
	fB = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	if fB&64 != 0 {
		goto bc
	}
	cM = 262
bd:
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = cM
	fC = *(*int32)(unsafe.Add(a, uint32(i)))
	fD = Fn9846(m, j, ah+-32, fC)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	a4 = fD
be:
	if a4 == 0 {
		goto e
	}
	cO = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if cO == -1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(cO+aN))) = a4
e:
	cP = ck + 1
	fJ = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	if uint32(cP) < uint32(fJ) {
		aO = aO + 16
		ck = cP
		goto aX
	}
	goto aW
aY:
	aU = 0
	goto B
a0:
	aU = 0
	goto B
a1:
	j = 0
	goto D
a3:
	j = 0
	goto D
G:
	fG = *(*int32)(unsafe.Add(a, uint32(aP)))
	fH = Fn11382(m, aZ, cN, fG, j)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	a4 = fH
	goto be
a8:
	fF = *(*int32)(unsafe.Add(a, uint32(ag)))
	cN = fF
	goto G
a4:
	cI = cA
	goto a9
a5:
	ag = 0
	goto F
a7:
	ag = 0
	goto F
ba:
	cK = 6
	goto bb
bc:
	cM = 6
	goto bd
Y:
	Fn4168(m, l0, 0)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	goto r
	goto r
}
func Fn6629(m *base.Module, l0 int32) {
	a := m.M
	var z, d, A, B, b, C, D, E, F, G, H, I, J, K, L, N int32
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv int32
	var bw, bx, by, bz, n, bA, o, bB, e, f, p, bC, bD, bE, bF, bG int32
	var bH, i, q, r, j, bI, s, bJ, bK, c, bL, bM, bN, bO, bP, bQ int32
	var bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6 int32
	var b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm int32
	var cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC int32
	var cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS int32
	var cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8 int32
	var c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do int32
	var dp, dq, dr, ds, dt, du, dv, dw, dx, t, dy, u, dz, g, h, v int32
	var dA, dB, dC, dD, dE, dF, k, w, x, l, dG, y, dH, dI, dJ int32
	_, _ = bE, dC
	z = m.G0
	d = z - 80
	m.G0 = d
	Fn7596(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = 8928772
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = 8447015
	Fn7598(m, 2, d - -64)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	b = Fn11253(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[46]))
	Fn6620(m, b, D, 0, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, _consts[47]))
	Fn6620(m, b, F, 0, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, _consts[48]))
	Fn6620(m, b, H, 0, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, _consts[49]))
	Fn6620(m, b, J, 0, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, _consts[50]))
	Fn6620(m, b, L, 0, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[51]))
	Fn6620(m, b, O, 0, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, _consts[52]))
	Fn6620(m, b, Q, 0, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, _consts[53]))
	Fn6620(m, b, S, 0, 1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, _consts[54]))
	Fn6620(m, b, U, 0, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, _consts[55]))
	Fn6620(m, b, W, 0, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, _consts[56]))
	Fn6620(m, b, Y, 0, 1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, _consts[57]))
	Fn6620(m, b, aa, 0, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, _consts[58]))
	Fn6620(m, b, ac, 0, 1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, _consts[59]))
	Fn6620(m, b, ae, 0, 1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, _consts[60]))
	Fn6620(m, b, ag, 0, 1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, _consts[61]))
	Fn6620(m, b, ai, 0, 1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, _consts[62]))
	Fn6620(m, b, ak, 0, 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, _consts[63]))
	Fn6620(m, b, am, 0, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, _consts[64]))
	Fn6620(m, b, ao, 0, 1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, _consts[65]))
	Fn6620(m, b, aq, 0, 1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, _consts[66]))
	Fn6620(m, b, as, 0, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, _consts[67]))
	Fn6620(m, b, au, 0, 1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, _consts[68]))
	Fn6620(m, b, aw, 0, 1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, _consts[69]))
	Fn6620(m, b, ay, 0, 1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, _consts[70]))
	Fn6620(m, b, aA, 0, 1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, _consts[71]))
	Fn6620(m, b, aC, 0, 1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, _consts[72]))
	Fn6620(m, b, aE, 0, 1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn6620(m, b, aG, 0, 1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, _consts[74]))
	Fn6620(m, b, aI, 0, 1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, _consts[75]))
	Fn6620(m, b, aK, 0, 1)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, _consts[76]))
	Fn6620(m, b, aM, 0, 1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, _consts[77]))
	Fn6620(m, b, aO, 0, 1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[78]))
	Fn6620(m, b, aQ, 0, 1)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, _consts[79]))
	Fn6620(m, b, aS, 0, 1)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, _consts[80]))
	Fn6620(m, b, aU, 0, 1)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, _consts[81]))
	Fn6620(m, b, aW, 0, 1)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, _consts[82]))
	Fn6620(m, b, aY, 0, 1)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[83]))
	Fn6620(m, b, a0, 0, 1)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[84]))
	Fn6620(m, b, a2, 0, 1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[85]))
	Fn6620(m, b, a4, 0, 1)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[86]))
	Fn6620(m, b, a6, 0, 1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[87]))
	Fn6620(m, b, a8, 0, 1)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, _consts[88]))
	Fn6620(m, b, ba, 0, 1)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, _consts[89]))
	Fn6620(m, b, bc, 0, 1)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, _consts[90]))
	Fn6620(m, b, be, 0, 1)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, _consts[91]))
	Fn6620(m, b, bg, 0, 1)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, _consts[92]))
	Fn6620(m, b, bi, 0, 1)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, _consts[93]))
	Fn6620(m, b, bk, 0, 1)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, _consts[94]))
	Fn6620(m, b, bm, 0, 1)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, _consts[95]))
	Fn6620(m, b, bo, 0, 1)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, _consts[96]))
	Fn6620(m, b, bq, 0, 1)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, _consts[97]))
	Fn6620(m, b, bs, 0, 1)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, _consts[98]))
	Fn6620(m, b, bu, 0, 1)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, _consts[99]))
	Fn6620(m, b, bw, 0, 1)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, _consts[100]))
	Fn6620(m, b, by, 0, 1)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	n = Fn9494(m, 9355702)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if o != 0 {
		goto b
	}
	j = n
c:
	Fn11314(m, b)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	s = 2
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = j + s
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 8552732
	Fn7598(m, s, d+32)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	Fn9438(m, j)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	c = Fn11253(m)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, _consts[46]))
	Fn6620(m, c, bM, 1, 0)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, _consts[47]))
	Fn6620(m, c, bO, 1, 0)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[48]))
	Fn6620(m, c, bQ, 1, 0)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, _consts[49]))
	Fn6620(m, c, bS, 1, 0)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, _consts[50]))
	Fn6620(m, c, bU, 1, 0)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, _consts[51]))
	Fn6620(m, c, bW, 1, 0)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, _consts[52]))
	Fn6620(m, c, bY, 1, 0)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, _consts[53]))
	Fn6620(m, c, b0, 1, 0)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[54]))
	Fn6620(m, c, b2, 1, 0)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[55]))
	Fn6620(m, c, b4, 1, 0)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, _consts[56]))
	Fn6620(m, c, b6, 1, 0)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, _consts[57]))
	Fn6620(m, c, b8, 1, 0)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, _consts[58]))
	Fn6620(m, c, ca, 1, 0)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, _consts[59]))
	Fn6620(m, c, cc, 1, 0)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, _consts[60]))
	Fn6620(m, c, ce, 1, 0)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, _consts[61]))
	Fn6620(m, c, cg, 1, 0)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, _consts[62]))
	Fn6620(m, c, ci, 1, 0)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, _consts[63]))
	Fn6620(m, c, ck, 1, 0)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, _consts[64]))
	Fn6620(m, c, cm, 1, 0)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	co = *(*int32)(unsafe.Add(a, _consts[65]))
	Fn6620(m, c, co, 1, 0)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, _consts[66]))
	Fn6620(m, c, cq, 1, 0)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, _consts[67]))
	Fn6620(m, c, cs, 1, 0)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, _consts[68]))
	Fn6620(m, c, cu, 1, 0)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, _consts[69]))
	Fn6620(m, c, cw, 1, 0)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, _consts[70]))
	Fn6620(m, c, cy, 1, 0)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	cA = *(*int32)(unsafe.Add(a, _consts[71]))
	Fn6620(m, c, cA, 1, 0)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, _consts[72]))
	Fn6620(m, c, cC, 1, 0)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn6620(m, c, cE, 1, 0)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, _consts[74]))
	Fn6620(m, c, cG, 1, 0)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	cI = *(*int32)(unsafe.Add(a, _consts[75]))
	Fn6620(m, c, cI, 1, 0)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, _consts[76]))
	Fn6620(m, c, cK, 1, 0)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, _consts[77]))
	Fn6620(m, c, cM, 1, 0)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, _consts[78]))
	Fn6620(m, c, cO, 1, 0)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, _consts[79]))
	Fn6620(m, c, cQ, 1, 0)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, _consts[80]))
	Fn6620(m, c, cS, 1, 0)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, _consts[81]))
	Fn6620(m, c, cU, 1, 0)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, _consts[82]))
	Fn6620(m, c, cW, 1, 0)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, _consts[83]))
	Fn6620(m, c, cY, 1, 0)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, _consts[84]))
	Fn6620(m, c, c0, 1, 0)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, _consts[85]))
	Fn6620(m, c, c2, 1, 0)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, _consts[86]))
	Fn6620(m, c, c4, 1, 0)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, _consts[87]))
	Fn6620(m, c, c6, 1, 0)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	c8 = *(*int32)(unsafe.Add(a, _consts[88]))
	Fn6620(m, c, c8, 1, 0)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	da = *(*int32)(unsafe.Add(a, _consts[89]))
	Fn6620(m, c, da, 1, 0)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, _consts[90]))
	Fn6620(m, c, dc, 1, 0)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	de = *(*int32)(unsafe.Add(a, _consts[91]))
	Fn6620(m, c, de, 1, 0)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, _consts[92]))
	Fn6620(m, c, dg, 1, 0)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	di = *(*int32)(unsafe.Add(a, _consts[93]))
	Fn6620(m, c, di, 1, 0)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, _consts[94]))
	Fn6620(m, c, dk, 1, 0)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	dm = *(*int32)(unsafe.Add(a, _consts[95]))
	Fn6620(m, c, dm, 1, 0)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	do = *(*int32)(unsafe.Add(a, _consts[96]))
	Fn6620(m, c, do, 1, 0)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	dq = *(*int32)(unsafe.Add(a, _consts[97]))
	Fn6620(m, c, dq, 1, 0)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	ds = *(*int32)(unsafe.Add(a, _consts[98]))
	Fn6620(m, c, ds, 1, 0)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	du = *(*int32)(unsafe.Add(a, _consts[99]))
	Fn6620(m, c, du, 1, 0)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	dw = *(*int32)(unsafe.Add(a, _consts[100]))
	Fn6620(m, c, dw, 1, 0)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	t = Fn9494(m, 9355702)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if u != 0 {
		goto d
	}
	l = t
e:
	Fn11314(m, c)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	y = 2
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l + y
	*(*int32)(unsafe.Add(a, uint32(d))) = 8544036
	Fn7598(m, y, d)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	Fn9438(m, l)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	Fn7599(m)
	a = m.M
	dJ = m.ExcPending
	if dJ == 0 {
		m.G0 = d + 80
		return
	}
a:
	return
b:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	e = n
	f = bB
	p = o * 24
f:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if bC != 0 {
		goto g
	}
	i = e
h:
	q = 24
	r = p - q
	if r != 0 {
		e = i
		f = f + q
		p = r
		goto f
	}
	j = i
	goto c
g:
	bD = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = bD
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = e
	bE = Fn11843(m, d+76, 0, 9036593, d+48)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	Fn9438(m, e)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d)+76))
	i = bH
	goto h
d:
	dz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	g = t
	h = dz
	v = u * 24
i:
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(h+8))))
	if dA != 0 {
		goto j
	}
	k = g
k:
	w = 24
	x = v - w
	if x != 0 {
		g = k
		h = h + w
		v = x
		goto i
	}
	l = k
	goto e
j:
	dB = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dB
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = g
	dC = Fn11843(m, d+76, 0, 9036593, d+16)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	Fn9438(m, g)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	dF = *(*int32)(unsafe.Add(a, uint32(d)+76))
	k = dF
	goto k
}
func Fn7967(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bP, b, J, as, at, au, i, c, K, L, av, N, O, aw, bQ, bR int32
	var bS, ax, bT, ay, az, aA, bU, j, bV, u, bW, bX, aB, bY, aC, bZ int32
	var aD, b0, k, b1, v, P, aE, Q, b2, R, b3, b4, aF, b5, aG, aH int32
	var aI, aJ, b6, aK, b7, S, l, b8, w, T, aL, U, b9, V, ca, cb int32
	var aM, cc, aN, aO, aP, aQ, cd, aR, ce, W, n, cf, x, X, aS, Y int32
	var cg, Z, ch, ci, aT, cj, aU, aV, aW, aX, ck, aY, cl, aa, o, ab int32
	var aZ, ac, a0, cm, ad, cn, co, a1, cp, a2, ae, a3, a4, a5, af, cq int32
	var a6, a7, a8, ag, a9, cr, ah, cs, ct, cu, p, ba, cv, bb, ai, y int32
	var aj, bc, cw, cx, cy, bd, cz, be, bf, bg, cA, g, d, ak, bh, al int32
	var bi, cB, am, cC, cD, bj, cE, bk, bl, h, z, cF, A, an, B, C int32
	var bm, cG, cH, cI, bn, cJ, bo, bp, bq, br, ao, D, e, bs, cK, cL int32
	var cM, bt, cN, bu, bv, bw, cO, E, ap, F, G, bx, cP, cQ, cR, by int32
	var cS, bz, bA, bB, bC, aq, H, ar, bD, cT, cU, cV, bE, cW, bF, bG int32
	var cX, q, cY, cZ, bH, c0, r, c1, c2, bI, c3, s, c4, c5, bJ, c6 int32
	var t, c7, c8, bK, c9, bL, bM, f, da, bN, bO, db, dc, dd, de, df int32
	var I, dg, dh, di, dj int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = bR, bW, b3, ca, ch, cn, cs, cx, cC, cH, cL, cQ, cU
	bP = m.G0
	b = bP - 32
	m.G0 = b
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	if l4 != 0 {
		goto q
	}
	J = 25552864
r:
	as = *(*int32)(unsafe.Add(a, uint32(J)))
	if as == 0 {
		goto s
	}
t:
	if l4 != 0 {
		goto u
	}
	i = 25552856
v:
	if l4 != 0 {
		goto w
	}
	c = 960
x:
	K = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[101])))
	if K == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if L == 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, _consts[102]))
	N = *(*int32)(unsafe.Add(a, uint32(av)+12))
	O = N + L
	if l4&1 != 0 {
		goto y
	}
	aw = 964
z:
	bQ = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[101])))
	if uint32(bQ) <= uint32(O) {
		goto A
	}
	ay = K
	az = L
B:
	if N != 0 {
		goto C
	}
D:
	bU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(bU)+12)) = O
b:
	j = Fn7988(m, l0, l1)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bW = Fn11736(m, b+24, u, 0)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if u != 0 {
		goto E
	}
F:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(bZ)+12)) = u
	aD = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aD&64 != 0 {
		goto c
	}
	if aD&128 != 0 {
		goto G
	}
	Fn9438(m, j)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
c:
	k = Fn7988(m, l2, l3)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(k)+12))
	P = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if P != 0 {
		goto H
	}
	R = v
I:
	b3 = Fn11736(m, b+16, R, 0)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	b5 = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	aG = R
	aH = aF
	aI = b5
J:
	if v != 0 {
		goto K
	}
L:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b6)+12)) = aG
	aK = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aK&64 != 0 {
		goto d
	}
	if aK&128 != 0 {
		goto M
	}
	Fn9438(m, k)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
d:
	S = 0
	l = Fn7548(m, l0, l1, S, 11, S, S, 1)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+12))
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if T != 0 {
		goto N
	}
	V = w
O:
	ca = Fn11736(m, b+8, V, 0)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	aN = V
	aO = aM
	aP = cc
P:
	if w != 0 {
		goto Q
	}
R:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(cd)+12)) = aN
	aR = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if aR&64 != 0 {
		goto e
	}
	if aR&128 != 0 {
		goto S
	}
	Fn9438(m, l)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
e:
	W = 0
	n = Fn7548(m, l2, l3, W, 11, W, W, 1)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)+12))
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	if X != 0 {
		goto T
	}
	Z = x
U:
	ch = Fn11736(m, b, Z, 0)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)))
	cj = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	aU = aT
	aV = Z
	aW = cj
V:
	if x != 0 {
		goto W
	}
X:
	ck = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(ck)+12)) = aV
	aY = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if aY&64 != 0 {
		goto f
	}
	if aY&128 != 0 {
		goto Y
	}
	Fn9438(m, n)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
f:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aa == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if o == 0 {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[101])))
	if ab != 0 {
		goto Z
	}
	ad = o
aa:
	cn = Fn11736(m, i, ad, 0)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[101])))
	cp = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	a2 = a1
	ae = ad
	a3 = cp
ab:
	if o != 0 {
		goto ac
	}
ad:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = ae
	a6 = ae
	a7 = a5
ae:
	a8 = 1
	ag = a6 + a8
	if l4&a8 != 0 {
		goto af
	}
	a9 = 964
ag:
	cr = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[101])))
	if uint32(ag) < uint32(cr) {
		p = ag
		ba = a7
		goto ah
	}
	ah = ag
ai:
	cs = Fn11736(m, i, ah, 0)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[101])))
	p = ah
	ba = cu
ah:
	cv = 61
	*(*uint8)(unsafe.Add(a, uint32(p+ba+15))) = uint8(cv)
	bb = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = p
	ai = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ai == 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if y == 0 {
		goto h
	}
	aj = p + y
	if l4&1 != 0 {
		goto aj
	}
	bc = 964
ak:
	cw = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[101])))
	if uint32(cw) <= uint32(aj) {
		goto al
	}
	be = bb
	bf = p
am:
	if y != 0 {
		goto an
	}
ao:
	cA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(cA)+12)) = aj
h:
	if l4 != 0 {
		goto ap
	}
	g = 25552848
aq:
	if l4 != 0 {
		goto ar
	}
	d = 952
as:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[101])))
	if ak == 0 {
		goto at
	}
	bh = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	al = bh + 27
	if l4&1 != 0 {
		goto au
	}
	bi = 956
av:
	cB = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[101])))
	if uint32(al) < uint32(cB) {
		bk = bh
		bl = ak
		h = al
		goto aw
	}
	am = al
ax:
	cC = Fn11736(m, g, am, 0)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[101])))
	cE = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	bk = cE
	bl = bj
	h = am
aw:
	z = bk + bl
	cF = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, uint32(z)+39)) = cF
	dg = *(*int64)(unsafe.Add(a, _consts[104]))
	*(*int64)(unsafe.Add(a, uint32(z)+32)) = dg
	dh = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = dh
	di = *(*int64)(unsafe.Add(a, _consts[106]))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = di
	A = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = h
	an = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if an == 0 {
		goto ay
	}
	B = *(*int32)(unsafe.Add(a, uint32(an)+12))
	if B == 0 {
		goto az
	}
	C = B + h
	if l4&1 != 0 {
		goto aA
	}
	bm = 956
aB:
	cG = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[101])))
	if uint32(cG) <= uint32(C) {
		goto aC
	}
	bo = A
	bp = h
aD:
	if B != 0 {
		goto aE
	}
aF:
	br = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = C
	ao = br
	D = C
i:
	e = D + 9
	if l4&1 != 0 {
		goto aG
	}
	bs = 956
aH:
	cK = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[101])))
	if uint32(cK) <= uint32(e) {
		goto aI
	}
	bu = ao
	bv = D
aJ:
	bw = bu + bv
	cO = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	*(*uint8)(unsafe.Add(a, uint32(bw)+24)) = uint8(cO)
	dj = *(*int64)(unsafe.Add(a, _consts[108]))
	*(*int64)(unsafe.Add(a, uint32(bw)+16)) = dj
	E = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = e
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	if ap == 0 {
		goto aK
	}
	F = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	if F == 0 {
		goto aL
	}
	G = F + e
	if l4&1 != 0 {
		goto aM
	}
	bx = 956
aN:
	cP = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[101])))
	if uint32(cP) <= uint32(G) {
		goto aO
	}
	bz = E
	bA = e
aP:
	if F != 0 {
		goto aQ
	}
aR:
	bC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = G
	aq = bC
	H = G
j:
	ar = H + 4
	if l4&1 != 0 {
		goto aS
	}
	bD = 956
aT:
	cT = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[101])))
	if uint32(cT) <= uint32(ar) {
		goto aU
	}
	bF = aq
	bG = H
aV:
	*(*int32)(unsafe.Add(a, uint32(bF+bG)+16)) = 1043275810
	cX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(cX)+12)) = ar
	q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if q != 0 {
		goto aW
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if r != 0 {
		goto aY
	}
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if s != 0 {
		goto a0
	}
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if t != 0 {
		goto a2
	}
a3:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bL
	if as == bL {
		goto a4
	}
a5:
	m.G0 = b + 32
	return
q:
	J = 25552728
	goto r
s:
	if l4 != 0 {
		goto a6
	}
	at = 25552808
a7:
	base.MemoryFill(m, at, int32(0), int32(88))
	if l4 != 0 {
		goto a8
	}
	au = 25552876
a9:
	*(*int32)(unsafe.Add(a, uint32(au))) = l4
	*(*int32)(unsafe.Add(a, uint32(J))) = 1
	goto t
a6:
	at = 25552672
	goto a7
a8:
	au = 25552740
	goto a9
u:
	i = 25552720
	goto v
w:
	c = 824
	goto x
y:
	aw = 828
	goto z
A:
	bR = Fn11736(m, i, O, 0)
	a = m.M
	bS = m.ExcPending
	if bS == 0 {
		ax = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[101])))
		bT = *(*int32)(unsafe.Add(a, uint32(ax)+12))
		ay = ax
		az = bT
		goto B
	}
a:
	return
C:
	aA = 16
	base.MemoryCopy(m, ay+az+aA, av+aA, N)
	goto D
E:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bY = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	aC = 16
	base.MemoryCopy(m, aB+bY+aC, j+aC, u)
	goto F
G:
	Fn27978(m, j)
	a = m.M
	goto c
H:
	aE = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Q = aE + v
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(Q) < uint32(b2) {
		aG = Q
		aH = P
		aI = aE
		goto J
	}
	R = Q
	goto I
K:
	aJ = 16
	base.MemoryCopy(m, aH+aI+aJ, k+aJ, v)
	goto L
M:
	Fn27978(m, k)
	a = m.M
	goto d
N:
	aL = *(*int32)(unsafe.Add(a, uint32(T)+12))
	U = aL + w
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(U) < uint32(b9) {
		aN = U
		aO = T
		aP = aL
		goto P
	}
	V = U
	goto O
Q:
	aQ = 16
	base.MemoryCopy(m, aO+aP+aQ, l+aQ, w)
	goto R
S:
	Fn27978(m, l)
	a = m.M
	goto e
T:
	aS = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Y = aS + x
	cg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(Y) < uint32(cg) {
		aU = X
		aV = Y
		aW = aS
		goto V
	}
	Z = Y
	goto U
W:
	aX = 16
	base.MemoryCopy(m, aU+aW+aX, n+aX, x)
	goto X
Y:
	Fn27978(m, n)
	a = m.M
	goto f
g:
	af = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[101])))
	if af == 0 {
		goto ba
	}
	cq = *(*int32)(unsafe.Add(a, uint32(af)+12))
	a6 = cq
	a7 = af
	goto ae
Z:
	aZ = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	ac = aZ + o
	if l4&1 != 0 {
		goto bb
	}
	a0 = 964
bc:
	cm = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[101])))
	if uint32(ac) < uint32(cm) {
		a2 = ab
		ae = ac
		a3 = aZ
		goto ab
	}
	ad = ac
	goto aa
bb:
	a0 = 828
	goto bc
ac:
	a4 = 16
	base.MemoryCopy(m, a2+a3+a4, aa+a4, o)
	goto ad
ba:
	ah = 1
	goto ai
af:
	a9 = 828
	goto ag
aj:
	bc = 828
	goto ak
al:
	cx = Fn11736(m, i, aj, 0)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[101])))
	cz = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	be = bd
	bf = cz
	goto am
an:
	bg = 16
	base.MemoryCopy(m, be+bf+bg, ai+bg, y)
	goto ao
ap:
	g = 25552712
	goto aq
ar:
	d = 816
	goto as
at:
	am = 27
	goto ax
au:
	bi = 820
	goto av
ay:
	ao = A
	D = h
	goto i
az:
	ao = A
	D = h
	goto i
aA:
	bm = 820
	goto aB
aC:
	cH = Fn11736(m, g, C, 0)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[101])))
	cJ = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	bo = bn
	bp = cJ
	goto aD
aE:
	bq = 16
	base.MemoryCopy(m, bo+bp+bq, an+bq, B)
	goto aF
aG:
	bs = 820
	goto aH
aI:
	cL = Fn11736(m, g, e, 0)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[101])))
	cN = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	bu = bt
	bv = cN
	goto aJ
aK:
	aq = E
	H = e
	goto j
aL:
	aq = E
	H = e
	goto j
aM:
	bx = 820
	goto aN
aO:
	cQ = Fn11736(m, g, G, 0)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[101])))
	cS = *(*int32)(unsafe.Add(a, uint32(by)+12))
	bz = by
	bA = cS
	goto aP
aQ:
	bB = 16
	base.MemoryCopy(m, bz+bA+bB, ap+bB, F)
	goto aR
aS:
	bD = 820
	goto aT
aU:
	cU = Fn11736(m, g, ar, 0)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[101])))
	cW = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	bF = bE
	bG = cW
	goto aV
aW:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if cY&64 != 0 {
		goto k
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(q)))
	bH = cZ - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = bH
	if bH != 0 {
		goto k
	}
	Fn9438(m, q)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	goto aX
aY:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if c1&64 != 0 {
		goto l
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(r)))
	bI = c2 - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = bI
	if bI != 0 {
		goto l
	}
	Fn9438(m, r)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	goto aZ
a0:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if c4&64 != 0 {
		goto m
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(s)))
	bJ = c5 - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = bJ
	if bJ != 0 {
		goto m
	}
	Fn9438(m, s)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a1
a2:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if c7&64 != 0 {
		goto n
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(t)))
	bK = c8 - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = bK
	if bK != 0 {
		goto n
	}
	Fn9438(m, t)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	goto a3
a4:
	if l4 != 0 {
		goto bd
	}
	bM = 6340
be:
	f = Fn8997(m, 8599561, 12, 7148, 0, 112)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if bN == 0 {
		goto o
	}
	bO = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if bO == 0 {
		goto o
	}
	m.T0[bN].(func(*base.Module, int32))(m, bO)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
o:
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = bM
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = 0
	dc = Fn8998(m, f)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	if dc != 0 {
		goto bf
	}
p:
	goto a5
bd:
	bM = 6339
	goto be
bf:
	Fn8981(m, f)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	Fn9438(m, f)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	goto p
	goto p
}
func Fn9366(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, d, b, E, F, G, H, I, J, K, L, N, O, P, Q, R int32
	var S, e, T, U, V, W, t, X, Y, Z, aa, c, ab, ac, ad, ae int32
	var u, v, af, ag, ah, ai, w, aj, ak, al, am, an, ao, ap, aq, x int32
	var y, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, f, aD, aE int32
	var aF, aG, aH, aI, aJ, aK, g, aL, aM, aN, aO, aP, aQ, aR, aS, n int32
	var aT, aU, aV, aW, k, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int32
	var a8, a9, ba, bb, bc, bd, be, z, o, A, bf, bg, bh, bi, bj, bk int32
	var bl, bm, bn, bo, p, bp, bq, B, br, bs, bt, bu, bv, bw, bx, by int32
	var bz, bA, bB, bC, l, bD, bE, bF, bG, bH, bI, bJ, bK, h, bL, bM int32
	var bN, bO, bP, bQ, bR, bS, i, bT, bU, bV, bW, bX, bY, bZ, b0, q int32
	var b1, b2, b3, b4, b5, b6, j, b7, b8, b9, ca, r, cb, C, cc, cd int32
	var s, ce, cf, cg, ch, ci, cj int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = E, G, I, K, N, P, R, T, V, X, Z, ab, ad, af, ah, aj
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = al, an, ap, ar, at, av, ax, az, aB, aD, aF, aH, aJ, aL, aN, aP
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aR, aT, aV, aX, aZ, a1, a3, a5, a7, a9, bb, bd, bf, bh, bj, bl
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bn, bp, br, bt, bv, bx, bz, bB, bD, bF, bH, bJ, bL, bN, bP, bR
	_, _, _, _, _, _, _, _, _, _, _, _, _ = bT, bV, bX, bZ, b1, b3, b5, b7, b9, cc, ce, cg, ci
	D = m.G0
	d = D - 48
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, _consts[109]))
	E = Fn27911(m, 9006303, 2, 1, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if l0&268435456 != 0 {
		goto B
	}
C:
	if l0&1 == 0 {
		goto D
	}
	I = Fn27911(m, 8770870, 5, 1, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if l0&33554432 == 0 {
		goto E
	}
	K = Fn27911(m, 9298037, 2, 1, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
F:
	N = Fn27911(m, 8883154, 3, 1, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if l0&1024 != 0 {
		goto g
	}
h:
	e = 0
G:
	if l3&2 == 0 {
		c = e
		goto d
	}
	if l0&1073741824 != 0 {
		goto H
	}
	if 0 <= l0 {
		c = e
		goto d
	}
	if e != 0 {
		goto I
	}
J:
	X = Fn27911(m, 9298037, 2, 1, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
I:
	Z = Fn27911(m, 8687651, 3, 1, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	c = 0
d:
	if l0&16777216 != 0 {
		goto K
	}
	w = 1022
	if l0&w == w {
		goto L
	}
	if l0&2 != 0 {
		goto M
	}
	y = 12
	if l0&y == y {
		goto N
	}
	if l0&4 == 0 {
		goto O
	}
	if c != 0 {
		goto P
	}
Q:
	ar = Fn27911(m, 9298037, 2, 1, b)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
P:
	at = Fn27911(m, 8799752, 5, 1, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
i:
	f = 0
j:
	if l0&16 != 0 {
		goto R
	}
	if l0&32 == 0 {
		g = f
		goto k
	}
	if f != 0 {
		goto S
	}
T:
	aH = Fn27911(m, 9298037, 2, 1, b)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
S:
	aJ = Fn27911(m, 8835340, 6, 1, b)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	g = 0
k:
	if l0&64 != 0 {
		goto U
	}
	if l0&128 == 0 {
		j = g
		goto e
	}
	if g != 0 {
		goto V
	}
W:
	aP = Fn27911(m, 9298037, 2, 1, b)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
V:
	if l0&134217728 != 0 {
		goto X
	}
Y:
	n = l0 & 551550976
	if n != 2097152 {
		goto Z
	}
	aV = Fn27911(m, 9293183, 7, 1, b)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
c:
	bd = Fn27911(m, 8414624, 5, 1, b)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if l0&14680064 == 0 {
		goto l
	}
	z = l0 & 6291456
	o = l0 & 8388608
	if o != 0 {
		goto aa
	}
	A = 0
ab:
	if A != 0 {
		goto l
	}
	bf = Fn27911(m, 9006303, 2, 1, b)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if z == 0 {
		goto ac
	}
	bh = Fn27911(m, 8750993, 4, 1, b)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if o == 0 {
		goto m
	}
	bj = Fn27911(m, 9298037, 2, 1, b)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
ad:
	bl = Fn27911(m, 8757634, 6, 1, b)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
m:
	bn = Fn27903(m, 93, b)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
l:
	p = 0
	if l0&2095104 == p {
		j = p
		goto e
	}
	bp = Fn27911(m, 9006278, 5, 1, b)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	B = 1046528
	if l0&B == B {
		goto ae
	}
	if l0&2048 == 0 {
		goto af
	}
	bt = Fn27911(m, 8710061, 4, 1, b)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if l0&4096 == 0 {
		goto ag
	}
	bv = Fn27911(m, 9298037, 2, 1, b)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
ah:
	bx = Fn27911(m, 8799752, 5, 1, b)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if l0&8192 != 0 {
		goto n
	}
o:
	l = 0
ai:
	if l0&16384 != 0 {
		goto aj
	}
	if l0&32768 == 0 {
		h = l
		goto p
	}
	if l != 0 {
		goto ak
	}
al:
	bH = Fn27911(m, 9298037, 2, 1, b)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
ak:
	bJ = Fn27911(m, 8835340, 6, 1, b)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	h = 0
p:
	if l0&65536 != 0 {
		goto am
	}
	if l0&131072 == 0 {
		i = h
		goto q
	}
	if h != 0 {
		goto an
	}
ao:
	bP = Fn27911(m, 9298037, 2, 1, b)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
an:
	bR = Fn27911(m, 8414624, 5, 1, b)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	i = 0
q:
	if l0&262144 != 0 {
		goto ap
	}
	if l0&524288 == 0 {
		q = i
		goto r
	}
	if i != 0 {
		goto aq
	}
ar:
	bX = Fn27911(m, 9298037, 2, 1, b)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
aq:
	bZ = Fn27911(m, 8868385, 8, 1, b)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
as:
	q = 0
r:
	if l0&1048576 != 0 {
		goto at
	}
au:
	b5 = Fn27903(m, 93, b)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	j = p
e:
	if l0&256 == 0 {
		s = j
		goto s
	}
	if j == 0 {
		goto av
	}
aw:
	b9 = Fn27911(m, 8492164, 6, 1, b)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	r = 0
	if l1 == r {
		s = r
		goto s
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = cb + 16
	if l2 != 0 {
		goto ax
	}
	C = 9233376
ay:
	cc = Fn27900(m, b, C, d)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	s = r
s:
	if l0&512 == 0 {
		goto b
	}
	if s == 0 {
		goto az
	}
t:
	cg = Fn27911(m, 8868385, 8, 1, b)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
b:
	ci = Fn27903(m, 93, b)
	a = m.M
	cj = m.ExcPending
	if cj == 0 {
		m.G0 = d + 48
		return
	}
a:
	return
B:
	G = Fn27903(m, 33, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto C
u:
	R = Fn27911(m, 8770851, 3, 1, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto h
g:
	P = Fn27911(m, 9298037, 2, 1, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto u
E:
	if l0&1024 == 0 {
		goto h
	}
	goto g
D:
	if l0&33554432 != 0 {
		goto F
	}
	if l0&1024 != 0 {
		goto u
	}
	e = 1
	goto G
H:
	if e == 0 {
		goto aA
	}
aB:
	V = Fn27911(m, 9200661, 3, 1, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	t = 0
	if l0 < t {
		goto J
	}
	c = t
	goto d
aA:
	T = Fn27911(m, 9298037, 2, 1, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto aB
K:
	if c == 0 {
		goto aC
	}
aD:
	ad = Fn27911(m, 8513853, 5, 1, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if l1 == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l2 != 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = u + 16
	ah = Fn27900(m, b, 9233376, d+32)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
aC:
	ab = Fn27911(m, 9298037, 2, 1, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto aD
aE:
	v = 16
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = u + v
	af = Fn27900(m, b, 9233574, d+v)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
L:
	if c == 0 {
		goto aF
	}
aG:
	al = Fn27911(m, 8400885, 3, 1, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
aF:
	aj = Fn27911(m, 9298037, 2, 1, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto aG
v:
	aB = Fn27911(m, 8704188, 4, 1, b)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto i
w:
	az = Fn27911(m, 9298037, 2, 1, b)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto v
N:
	if c != 0 {
		goto v
	}
	goto w
x:
	ax = Fn27911(m, 8779819, 4, 1, b)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto i
y:
	av = Fn27911(m, 9298037, 2, 1, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto x
O:
	if l0&8 == 0 {
		f = c
		goto j
	}
	if c != 0 {
		goto x
	}
	goto y
M:
	if c == 0 {
		goto aH
	}
aI:
	ap = Fn27911(m, 8710061, 4, 1, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	x = 12
	if l0&x == x {
		goto w
	}
	if l0&4 != 0 {
		goto Q
	}
	if l0&8 != 0 {
		goto y
	}
	f = 0
	goto j
aH:
	an = Fn27911(m, 9298037, 2, 1, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto aI
R:
	if f == 0 {
		goto aJ
	}
aK:
	aF = Fn27911(m, 8750993, 4, 1, b)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if l0&32 != 0 {
		goto T
	}
	g = 0
	goto k
aJ:
	aD = Fn27911(m, 9298037, 2, 1, b)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto aK
U:
	if g == 0 {
		goto aL
	}
aM:
	aN = Fn27911(m, 8757634, 6, 1, b)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if l0&128 != 0 {
		goto W
	}
	j = 0
	goto e
aL:
	aL = Fn27911(m, 9298037, 2, 1, b)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto aM
X:
	aR = Fn27903(m, 33, b)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto Y
aN:
	k = l0 & 12582912
	if k == 0 {
		goto z
	}
	if l0&538968064 != 0 {
		goto z
	}
	aX = Fn27911(m, 9292218, 5, 1, b)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto c
Z:
	if n != 536870912 {
		goto aN
	}
	aT = Fn27911(m, 9290141, 6, 1, b)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto c
z:
	if 551550974 < uint32(n-1) {
		goto c
	}
	aZ = Fn27903(m, 91, b)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if l0&536870912 == 0 {
		goto aO
	}
	a1 = Fn27911(m, 8392099, 5, 1, b)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if l0&2097152 == 0 {
		goto aP
	}
	a3 = Fn27911(m, 9298037, 2, 1, b)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
aQ:
	a5 = Fn27911(m, 8929419, 6, 1, b)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if k == 0 {
		goto f
	}
aR:
	a7 = Fn27911(m, 9298037, 2, 1, b)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
aS:
	a9 = Fn27911(m, 8740220, 4, 1, b)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
f:
	bb = Fn27911(m, 9293444, 2, 1, b)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto c
aP:
	if k == 0 {
		goto f
	}
	goto aR
aO:
	if l0&2097152 != 0 {
		goto aQ
	}
	if k != 0 {
		goto aS
	}
	goto f
aa:
	A = z
	goto ab
ac:
	if o != 0 {
		goto ad
	}
	goto m
ae:
	br = Fn27911(m, 8400885, 3, 1, b)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto as
A:
	bB = Fn27911(m, 8779819, 4, 1, b)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto o
n:
	bz = Fn27911(m, 9298037, 2, 1, b)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto A
ag:
	if l0&8192 == 0 {
		goto o
	}
	goto n
af:
	if l0&4096 != 0 {
		goto ah
	}
	if l0&8192 != 0 {
		goto A
	}
	l = 1
	goto ai
aj:
	if l == 0 {
		goto aT
	}
aU:
	bF = Fn27911(m, 8750993, 4, 1, b)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if l0&32768 != 0 {
		goto al
	}
	h = 0
	goto p
aT:
	bD = Fn27911(m, 9298037, 2, 1, b)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto aU
am:
	if h == 0 {
		goto aV
	}
aW:
	bN = Fn27911(m, 8757634, 6, 1, b)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if l0&131072 != 0 {
		goto ao
	}
	i = 0
	goto q
aV:
	bL = Fn27911(m, 9298037, 2, 1, b)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto aW
ap:
	if i == 0 {
		goto aX
	}
aY:
	bV = Fn27911(m, 8492164, 6, 1, b)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if l0&524288 != 0 {
		goto ar
	}
	q = 0
	goto r
aX:
	bT = Fn27911(m, 9298037, 2, 1, b)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto aY
at:
	if q == 0 {
		goto aZ
	}
a0:
	b3 = Fn27911(m, 8770851, 3, 1, b)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto au
aZ:
	b1 = Fn27911(m, 9298037, 2, 1, b)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto a0
av:
	b7 = Fn27911(m, 9298037, 2, 1, b)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto aw
ax:
	C = 9233574
	goto ay
az:
	ce = Fn27911(m, 9298037, 2, 1, b)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto t
	goto t
}
func Fn9603(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, cL, c, aZ, cM, o, cN, J, cO, cP, cQ, ab, e, ac, cR, ad int32
	var ae, cS, cT, cU, cV, cW, a0, a1, cX, K, cY, a2, cZ, a3, c0, c1 int32
	var af, L, A, a4, ag, a5, a6, ah, p, c2, a7, N, ai, a8, c3, c4 int32
	var c5, B, q, aj, c6, a9, ak, ba, bb, bc, al, bd, be, C, bf, am int32
	var bg, an, D, E, ao, c7, c8, bh, bi, bj, O, P, c9, da, db, bk int32
	var ap, bl, aq, F, G, ar, dc, dd, bm, bn, bo, Q, R, de, df, dg int32
	var bp, dh, bq, br, di, dj, as, g, h, i, j, dk, bs, bt, at, au int32
	var bu, dl, bv, dm, bw, av, bx, aw, dn, do, by, r, s, t, u, ax int32
	var bz, dp, dq, bA, bB, bC, bD, bE, bF, bG, dr, ds, dt, du, dv, bH int32
	var dw, bI, bJ, dx, dy, dz, v, w, f, x, dA, dB, dC, d, dD, b int32
	var dE, ay, dF, dG, dH, bK, dI, bL, dJ, bM, az, aA, dK, dL, dM, bN int32
	var dN, bO, bP, dO, dP, bQ, bR, dQ, aB, bS, bT, dR, bU, aC, aD, H int32
	var aE, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, bV, aF, bW int32
	var bX, d4, aG, d5, bY, bZ, b0, b1, d6, b2, d7, aH, b3, b4, S, aI int32
	var b5, aJ, T, d8, b6, aK, d9, b7, aL, aM, b8, b9, ea, aN, ca, eb int32
	var aO, aP, aQ, ec, cb, y, U, cc, V, k, cd, W, X, ce, cf, ed int32
	var cg, ch, ci, ee, cj, aR, aS, ck, aT, ef, l, eg, cl, I, cm, cn int32
	var aU, co, cp, cq, cr, cs, ct, cu, aV, aW, z, cv, cw, cx, cy, cz int32
	var cA, eh, ei, ej, ek, el, cB, em, cC, en, cD, eo, cE, ep, eq, er int32
	var es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, cF, eD, cG, eE, cH int32
	var cI, Y int32
	var aX, n, eF, Z, aY, cJ, cK, eG, eH, eI, eJ, eK, eL, eM, eN, eO int64
	var eP, eQ, eR, eS, eT, eU, eV, eW, eX int64
	_, _ = dS, dW
	aa = 0
	aX = 0
	cL = m.G0
	c = cL - 160
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = aX
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = aX
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = aX
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aZ == aa {
		Y = aa
		goto e
	}
	cM = base.B2i32(l3 == 1)
	if l3 == 1 {
		goto z
	}
	o = 2
A:
	cN = *(*int32)(unsafe.Add(a, _consts[36]))
	if l2 != 0 {
		goto B
	}
	J = cN
C:
	cO = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	cP = *(*int32)(unsafe.Add(a, _consts[111]))
	cQ = *(*int32)(unsafe.Add(a, _consts[112]))
	ab = aZ
	e = l1
	ac = aa
D:
	cR = Fn27955(m, ab)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if ae != 0 {
		goto E
	}
	a0 = ab
	a1 = 0
F:
	cX = *(*int32)(unsafe.Add(a, _consts[113]))
	K = m.T0[cX].(func(*base.Module, int32, int32, int32) int32)(m, a0, cR, 1)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	a2 = 0
	if base.B2i32(l3 == 2) == a2 {
		goto G
	}
	a3 = a2
H:
	c0 = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	if c0 != 1 {
		ai = 0
		goto k
	}
	c1 = *(*int32)(unsafe.Add(a, _consts[114]))
	af = c1 << 2
	L = (af + 7) & -8
	A = *(*int32)(unsafe.Add(a, _consts[115]))
	a4 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(L) <= uint32(a4-ag) {
		goto I
	}
	a5 = L + 16
	a6 = a4 - A
	if uint32(a6) < uint32(a5) {
		goto J
	}
	ah = a6
K:
	p = Fn9485(m, ah)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = A
	*(*int32)(unsafe.Add(a, _consts[115])) = p
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = ah + p
	a7 = p + 16
	*(*int32)(unsafe.Add(a, uint32(p))) = a7 + L
	N = a7
L:
	if af == 0 {
		ai = N
		goto k
	}
	base.MemoryFill(m, N, int32(0), af)
	ai = N
k:
	n = *(*int64)(unsafe.Add(a, uint32(e)+16))
	a8 = base.I32_wrap_i64(n)
	if a8 == 0 {
		goto M
	}
	if n&7 != 0 {
		B = a8
		aY = n
		goto l
	}
	if l0 == 0 {
		Z = n
		goto m
	}
	if n == 2048 {
		Z = n
		goto m
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = c4
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = c3
	Fn11863(m, o, 8787825, c+112)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	eF = *(*int64)(unsafe.Add(a, uint32(e)+16))
	Z = eF
m:
	B = base.I32_wrap_i64(Z) | 1
	aY = Z
l:
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if q != 0 {
		goto N
	}
	bp = 9355702
	if l0 != 0 {
		goto O
	}
	bq = bp
	br = bp
P:
	di = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = di
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = bq
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = br
	Fn11863(m, 32, 9252158, c+80)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	as = 0
	g = B
	h = as
	i = as
	j = as
n:
	if l0 != 0 {
		goto Q
	}
	cK = *(*int64)(unsafe.Add(a, uint32(e)+16))
	if cK&64 == 0 {
		goto R
	}
	if cK&16 == 0 {
		v = g
		w = h
		f = i
		x = j
		goto c
	}
	bA = 9355702
	bB = g
	bC = bA
	bD = h
	bE = i
	bF = j
	bG = bA
S:
	dr = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = dr
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bC
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bG
	Fn11863(m, o, 8493257, c+32)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	v = bB
	w = bD
	f = bE
	x = bF
c:
	dA = Fn11703(m, K, cM)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	dC = *(*int32)(unsafe.Add(a, _consts[116]))
	d = m.T0[dC].(func(*base.Module, int32) int32)(m, dA)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	b = Fn9436(m, 92)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ad
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ay
	eG = int64(uint64(aY) >> 32)
	*(*uint32)(unsafe.Add(a, uint32(b)+48)) = uint32(eG)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cO & base.B2i32(cP != -1)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	dF = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(dF)
	eH = *(*int64)(unsafe.Add(a, uint32(c)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(c)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(c)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = eJ
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = b
	dG = Fn11283(m, J, d, c+144)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	if dG != 0 {
		goto T
	}
	Fn27978(m, b)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bK&64 != 0 {
		goto f
	}
	dI = *(*int32)(unsafe.Add(a, uint32(d)))
	bL = dI - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bL
	if bL != 0 {
		goto f
	}
	if bK&128 != 0 {
		goto U
	}
	Fn9438(m, d)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
f:
	bM = *(*int32)(unsafe.Add(a, uint32(e)))
	if bM == 0 {
		goto o
	}
	az = bM
	aA = e
V:
	dK = Fn27955(m, az)
	a = m.M
	dL = Fn11249(m, J, az, dK)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	if dL != 0 {
		goto W
	}
X:
	bQ = aA + 32
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if bR != 0 {
		az = bR
		aA = bQ
		goto V
	}
o:
	Fn9604(m, l1, ac, J)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	Y = -1
e:
	m.G0 = c + 160
	return Y
z:
	o = 32
	goto A
B:
	J = l2
	goto C
Y:
	Y = 0
	goto e
E:
	cS = Fn27955(m, ae)
	a = m.M
	cT = *(*int32)(unsafe.Add(a, _consts[113]))
	cU = m.T0[cT].(func(*base.Module, int32, int32, int32) int32)(m, ae, cS, 1)
	a = m.M
	cV = m.ExcPending
	if cV == 0 {
		cW = *(*int32)(unsafe.Add(a, uint32(e)))
		a0 = cW
		a1 = cU
		goto F
	}
a:
	return 0
G:
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	a3 = cZ
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(A))) = ag + L
	N = ag
	goto L
J:
	ah = a5
	goto K
M:
	B = 1
	aY = n
	goto l
T:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aB != 0 {
		goto Z
	}
aa:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b3 = int32(uint32(aH)>>14) & 1
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	S = b3 + b4
	if f == 0 {
		goto p
	}
	if S == 0 {
		goto p
	}
	aI = 0
	if b4-1 != aI-b3 {
		goto ab
	}
	b8 = aI
	b9 = aH
ac:
	ea = *(*int32)(unsafe.Add(a, uint32(f+b8<<4)+8))
	if ea&33554431 == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b9 | 256
g:
	aN = S + 1
	ca = Fn9436(m, aN*20)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ca + 20
	if aN == 0 {
		goto q
	}
	aO = 0
	aP = f - 16
	aQ = ca
ad:
	Fn9605(m, aQ, aP, base.B2i32(aO == 0), 1)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	cb = aO + 1
	if aN != cb {
		aO = cb
		aP = aP + 16
		aQ = aQ + 20
		goto ad
	}
q:
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(y)
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(y)
	U = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if U == y {
		goto d
	}
	cc = 12
	V = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(cc) <= uint32(V) {
		goto ae
	}
	k = V
af:
	if V == 0 {
		l = y
		goto r
	}
	cd = *(*int32)(unsafe.Add(a, uint32(b)))
	if V != 1 {
		goto ag
	}
	ck = cd
	aT = y
ah:
	ef = *(*int32)(unsafe.Add(a, uint32(U+aT*20)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = int32(int64(int32(uint32(ef)>>19)&192<<(uint(aT<<1+2)%32)) | int64(ck))
	l = k
r:
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if eg&64 == 0 {
		goto d
	}
	cl = *(*int32)(unsafe.Add(a, uint32(U+l*20)+8))
	if cl&100663296 == 0 {
		goto d
	}
	if 11 < uint32(l) {
		goto d
	}
	I = int32(uint32(cl)>>19) & 192
	cm = *(*int32)(unsafe.Add(a, uint32(b)))
	cn = (0 - k) & 3
	if cn != 0 {
		goto ai
	}
	aV = l
	aW = cm
aj:
	if 3 <= uint32(k-9) {
		goto ak
	}
	cA = aW
al:
	*(*int32)(unsafe.Add(a, uint32(b))) = cA
d:
	if l0 != 0 {
		goto am
	}
an:
	cF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if cF&64 != 0 {
		goto h
	}
	eD = *(*int32)(unsafe.Add(a, uint32(d)))
	cG = eD - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = cG
	if cG != 0 {
		goto h
	}
	if cF&128 != 0 {
		goto ao
	}
	Fn9438(m, d)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
h:
	cH = e + 32
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	if cI != 0 {
		ab = cI
		e = cH
		ac = ac + 1
		goto D
	}
	goto Y
s:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = C
	Fn11865(m, 16, 8815710, c+96)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c6 = *(*int32)(unsafe.Add(a, uint32(q+aj<<4)+8))
	a9 = c6 & 134217728
	ak = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if ak&100663296 != 0 {
		goto ap
	}
	ba = B
aq:
	bb = int32(uint32(a9)>>13) | ba
	bc = *(*int32)(unsafe.Add(a, uint32(q)))
	if bc == -1 {
		goto ar
	}
	al = bc
as:
	bd = q + 16
	be = a9<<4>>31 + aj
	if ak&33554431 == 0 {
		g = bb
		h = be
		i = bd
		j = al
		goto n
	}
	if ak&16777216 == 0 {
		goto t
	}
	if l0 != 0 {
		goto t
	}
	C = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bf = 8770095
	am = 0
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if bg == am {
		O = bf
		P = am
		goto i
	}
	an = C + 1
	D = bf
	E = bg
at:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if ao == 0 {
		goto au
	}
	if E == ao {
		goto u
	}
	c7 = Fn27806(m, E)
	a = m.M
	c8 = Fn27806(m, ao)
	a = m.M
	if c7 == c8 {
		goto u
	}
	O = D
	P = E
i:
	c9 = Fn27806(m, P)
	a = m.M
	da = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	db = Fn27806(m, da)
	a = m.M
	if c9-db == 0 {
		goto s
	}
	bk = 8462977
	ap = 0
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if bl == ap {
		Q = bk
		R = ap
		goto j
	}
	aq = C + 1
	F = bk
	G = bl
av:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if ar == 0 {
		goto aw
	}
	if G == ar {
		goto v
	}
	dc = Fn27806(m, G)
	a = m.M
	dd = Fn27806(m, ar)
	a = m.M
	if dc == dd {
		goto v
	}
	Q = F
	R = G
j:
	de = Fn27806(m, R)
	a = m.M
	df = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	dg = Fn27806(m, df)
	a = m.M
	if de-dg == 0 {
		goto s
	}
t:
	g = bb | 8192
	h = be
	i = bd
	j = al
	goto n
ap:
	ba = B | 4096
	goto aq
ar:
	al = aj
	goto as
ax:
	O = bi
	P = am
	goto i
au:
	O = D
	P = E
	goto i
u:
	bh = 1
	bi = D + bh
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if bj != 0 {
		an = an + bh
		D = bi
		E = bj
		goto at
	}
	goto ax
ay:
	Q = bn
	R = ap
	goto j
aw:
	Q = F
	R = G
	goto j
v:
	bm = 1
	bn = F + bm
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if bo != 0 {
		aq = aq + bm
		F = bn
		G = bo
		goto av
	}
	goto ay
O:
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bq = 9158084
	br = dh + 16
	goto P
w:
	dx = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dx
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(c))) = bJ
	Fn11863(m, o, 8652506, c)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto o
az:
	if ad != 0 {
		v = r
		w = s
		f = t
		x = u
		goto c
	}
	dw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bI = 9158084
	bJ = dw + 16
	goto w
R:
	if ad != 0 {
		v = g
		w = h
		f = i
		x = j
		goto c
	}
	bH = 9355702
	bI = bH
	bJ = bH
	goto w
aA:
	if ax&1 == 0 {
		goto az
	}
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	du = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = du
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dt
	Fn11863(m, o, 9252358, c+48)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	Y = -1
	goto e
Q:
	dk = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if dk != 10 {
		r = g
		s = h
		t = i
		u = j
		goto x
	}
	bs = K + 16
	bt = 8754002
	if bs == bt {
		goto aB
	}
	at = bs
	au = bt
	bu = 10
aC:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(dl)+uint32(_consts[117]))))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(dm)+uint32(_consts[117]))))
	if bv == bw {
		goto aD
	}
	aw = bv - bw
y:
	if aw|g&8192 != 0 {
		r = g
		s = h
		t = i
		u = j
		goto x
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = dn
	Fn11863(m, 32, 8811021, c - -64)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	by = 0
	r = g | 8192
	s = by
	t = 23136000
	u = by
x:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cJ = *(*int64)(unsafe.Add(a, uint32(e)+16))
	if cJ&64 == 0 {
		goto aA
	}
	if ax&1 != 0 {
		goto aE
	}
	bz = 80
aF:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ax | bz
	if cJ&16 == 0 {
		v = r
		w = s
		f = t
		x = u
		goto c
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if dp&1 != 0 {
		v = r
		w = s
		f = t
		x = u
		goto c
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bB = r
	bC = 9158084
	bD = s
	bE = t
	bF = u
	bG = dq + 16
	goto S
aB:
	aw = 0
	goto y
aG:
	aw = 0
	goto y
aD:
	av = 1
	bx = bu - av
	if bx != 0 {
		at = at + av
		au = au + av
		bu = bx
		goto aC
	}
	goto aG
aE:
	bz = 16
	goto aF
U:
	Fn27978(m, d)
	a = m.M
	goto f
W:
	bN = 9355702
	if l0 != 0 {
		goto aH
	}
	bO = bN
	bP = bN
aI:
	dO = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = dO
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bP
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bO
	Fn11863(m, o, 8558732, c+16)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	goto X
aH:
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bO = dN + 16
	bP = 9158084
	goto aI
Z:
	bS = *(*int32)(unsafe.Add(a, _consts[118]))
	bT = *(*int32)(unsafe.Add(a, uint32(aB)))
	if bT != 0 {
		goto aJ
	}
	b0 = bS
aK:
	b1 = b0 << 2
	d6 = *(*int32)(unsafe.Add(a, _consts[119]))
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b1+d6))) = b2
	d7 = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*int32)(unsafe.Add(a, uint32(d7+b1))) = b2
	goto aa
aJ:
	dR = *(*int32)(unsafe.Add(a, _consts[121]))
	bU = bT
	aC = aB
	aD = bS
	H = dR
aL:
	if aD == H {
		goto aM
	}
	bV = bU
	aF = aD
	bW = H
aN:
	bX = aF << 2
	d4 = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, uint32(bX+d4))) = bV
	aG = aF + 1
	*(*int32)(unsafe.Add(a, _consts[118])) = aG
	d5 = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*int32)(unsafe.Add(a, uint32(bX+d5))) = b
	bY = aC + 8
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	if bZ != 0 {
		bU = bZ
		aC = bY
		aD = aG
		H = bW
		goto aL
	}
	b0 = aG
	goto aK
aM:
	if H != 0 {
		goto aO
	}
	aE = 8
aP:
	*(*int32)(unsafe.Add(a, _consts[121])) = aE
	dS = 25639928
	dT = *(*int32)(unsafe.Add(a, _consts[119]))
	dU = Fn9492(m, dT, aE<<2|4)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[119])) = dU
	dW = 25639932
	dX = *(*int32)(unsafe.Add(a, _consts[120]))
	dY = *(*int32)(unsafe.Add(a, _consts[121]))
	dZ = Fn9492(m, dX, dY<<2+4)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[120])) = dZ
	d1 = *(*int32)(unsafe.Add(a, _consts[118]))
	d2 = *(*int32)(unsafe.Add(a, _consts[121]))
	d3 = *(*int32)(unsafe.Add(a, uint32(aC)))
	bV = d3
	aF = d1
	bW = d2
	goto aN
aO:
	aE = H << 1
	goto aP
p:
	if f == 0 {
		goto q
	}
	goto g
ab:
	b5 = aI
	aJ = aH
	T = f + 24
aQ:
	d8 = *(*int32)(unsafe.Add(a, uint32(T-16)))
	if d8&33554431 != 0 {
		goto aR
	}
	aK = aJ
aS:
	d9 = *(*int32)(unsafe.Add(a, uint32(T)))
	if d9&33554431 != 0 {
		goto aT
	}
	aL = aK
aU:
	aM = b5 + 2
	if S&-2 != aM {
		b5 = aM
		aJ = aL
		T = T + 32
		goto aQ
	}
	if S&1 == 0 {
		goto g
	}
	b8 = aM
	b9 = aL
	goto ac
aR:
	b6 = aJ | 256
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b6
	aK = b6
	goto aS
aT:
	b7 = aK | 256
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b7
	aL = b7
	goto aU
ae:
	k = cc
	goto af
ag:
	W = U + 28
	X = 2
	ce = cd
	cf = y
aV:
	ed = *(*int32)(unsafe.Add(a, uint32(W-20)))
	cg = 19
	ch = 192
	ci = int32(int64(int32(uint32(ed)>>(uint(cg)%32))&ch<<(uint(X)%32)) | int64(ce))
	*(*int32)(unsafe.Add(a, uint32(b))) = ci
	ee = *(*int32)(unsafe.Add(a, uint32(W)))
	cj = 2
	aR = int32(int64(int32(uint32(ee)>>(uint(cg)%32))&ch<<(uint(X+cj)%32)) | int64(ci))
	*(*int32)(unsafe.Add(a, uint32(b))) = aR
	aS = cf + cj
	if k&14 != aS {
		W = W + 40
		X = X + 4
		ce = aR
		cf = aS
		goto aV
	}
	if k&1 == 0 {
		l = k
		goto r
	}
	ck = aR
	aT = aS
	goto ah
ai:
	aU = l<<1 + 2
	co = l
	cp = cm
	cq = cn
aW:
	cr = 1
	cs = co + cr
	ct = int32(int64(cp) | int64(I<<(uint(aU)%32)))
	cu = cq - cr
	if cu != 0 {
		aU = aU + 2
		co = cs
		cp = ct
		cq = cu
		goto aW
	}
	aV = cs
	aW = ct
	goto aj
ak:
	z = aV<<1 + 8
	cv = aW
	cw = aV - 12
aX:
	cx = 4
	cy = int32(int64(int32(int64(int32(int64(int32(int64(cv)|int64(I<<(uint(z-6)%32))))|int64(I<<(uint(z-cx)%32))))|int64(I<<(uint(z-2)%32)))) | int64(I<<(uint(z)%32)))
	cz = cw + cx
	if cz != 0 {
		z = z + 8
		cv = cy
		cw = cz
		goto aX
	}
	cA = cy
	goto al
am:
	Fn9606(m, l0, b, d, 16)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if ei != 95 {
		goto b
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if ej != 95 {
		goto b
	}
	ek = *(*int32)(unsafe.Add(a, uint32(d)+12))
	switch ek - 5 {
	case 0:
		goto aY
	case 1:
		goto aZ
	case 2:
		goto a0
	default:
	case 5:
		goto a1
	case 6:
		goto a2
	case 7:
		goto a3
	case 8:
		goto a4
	}
b:
	goto an
a4:
	eW = *(*int64)(unsafe.Add(a, uint32(d)+16))
	eX = *(*int64)(unsafe.Add(a, uint32(d+21)))
	if eW^7598247067776278367|(eX^7312272859201106533) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = b
	goto b
a5:
	eS = *(*int64)(unsafe.Add(a, uint32(d)+16))
	eT = *(*int64)(unsafe.Add(a, uint32(cC)))
	if eS^7595168362051952479|(eT^8027224784820855397) == 0 {
		goto a6
	}
	eU = *(*int64)(unsafe.Add(a, uint32(d)+16))
	eV = *(*int64)(unsafe.Add(a, uint32(d+19)))
	if eU^7809639168886398815|(eV^7312272859201106533) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = b
	goto b
a7:
	eQ = *(*int64)(unsafe.Add(a, uint32(d)+16))
	eR = int64(*(*uint16)(unsafe.Add(a, uint32(cD))))
	if eQ^7598263560467406687|(eR^26478) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = b
	goto b
a3:
	eO = *(*int64)(unsafe.Add(a, uint32(d)+16))
	eP = int64(*(*uint32)(unsafe.Add(a, uint32(d+24))))
	if eO^8391169743467536223|(eP^1667855457) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = b
	goto b
a8:
	ew = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ex = *(*int32)(unsafe.Add(a, uint32(cB)))
	if ew^1853185887|(ex^1952805742) == 0 {
		goto a9
	}
	ez = *(*int32)(unsafe.Add(a, uint32(d)+16))
	eA = *(*int32)(unsafe.Add(a, uint32(d+19)))
	if ez^1936285535|(eA^1952805747) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = b
	eB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = eB | 1073741824
	goto b
aZ:
	eu = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ev = int32(*(*uint16)(unsafe.Add(a, uint32(d+20))))
	if eu^1633902431|(ev^27756) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+216)) = b
	goto b
aY:
	eo = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cE = d + 20
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	if eo^1701273439|(ep^116) == 0 {
		goto ba
	}
	er = *(*int32)(unsafe.Add(a, uint32(d)+16))
	es = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	if er^1702059871|(es^116) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = b
	et = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = et | 1073741824
	goto b
a1:
	eM = *(*int64)(unsafe.Add(a, uint32(d)+16))
	cD = d + 24
	eN = int64(*(*uint16)(unsafe.Add(a, uint32(cD))))
	if eM^8462954688753721183|(eN^29795) != 0 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = b
	goto b
a2:
	eK = *(*int64)(unsafe.Add(a, uint32(d)+16))
	cC = d + 19
	eL = *(*int64)(unsafe.Add(a, uint32(cC)))
	if eK^8247343735774601055|(eL^8386676065534439023) != 0 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = b
	en = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = en | 2097152
	goto b
a0:
	el = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cB = d + 19
	em = *(*int32)(unsafe.Add(a, uint32(cB)))
	if el^1818451807|(em^1701736300) != 0 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = b
	goto b
ba:
	*(*int32)(unsafe.Add(a, uint32(l0)+200)) = b
	eq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = eq | 1073741824
	goto b
a9:
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = b
	ey = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ey | 1073741824
	goto b
a6:
	*(*int32)(unsafe.Add(a, uint32(l0)+228)) = b
	eC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = eC | 1073741824
	goto b
ao:
	Fn27978(m, d)
	a = m.M
	goto h
}
func Fn9931(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var bl, b, D, ae, E, af, bm, F, G, H, bn, bo, bp, bq, ag, br int32
	var bs, ah, ai, bt, k, y, I, bu, bv, aj, bw, ak, e, bx, al, am int32
	var an, by, ao, ap, aq, z, bz, ar, bA, J, bB, bC, as, bD, bE, at int32
	var au, av, bF, h, bG, K, L, bH, bI, aw, bJ, ax, c, ay, az, aA int32
	var aB, bK, bL, aC, i, aD, g, aE, l, bM, bN, N, aF, aG, bO, bP int32
	var n, o, p, q, aH, bQ, bR, r, s, O, aI, aJ, aK, P, bS, aL int32
	var bT, Q, A, bU, bV, t, R, S, bW, bX, aM, bY, aN, B, bZ, b0 int32
	var b1, T, j, b2, aO, b3, b4, aP, aQ, aR, aS, aT, b5, aU, b6, aV int32
	var aW, b7, aX, aY, b8, b9, aZ, a0, a1, f, u, U, V, ca, cb, a2 int32
	var cc, a3, d, a4, a5, a6, a7, cd, ce, a8, cf, cg, v, W, X, ch int32
	var ci, a9, cj, ba, C, ck, cl, cm, bb, cn, bc, co, cp, Y, bd, cq int32
	var be, w, x, Z, bf, bg, bh, aa, cr, bi, cs, ct, bj, bk, cu, ab int32
	var cv, cw, cx, ac, ad, cy int32
	var cz int64
	bl = m.G0
	b = bl - 48
	m.G0 = b
	D = *(*int32)(unsafe.Add(a, _consts[122]))
	ae = *(*int32)(unsafe.Add(a, uint32(D)+64))
	E = ae - 1
	af = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if af == 3 {
		goto m
	}
	Q = 0
	A = Fn9938(m, l1, l2, b+24, Q, Q, Q)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if bV&2 != 0 {
		goto n
	}
o:
	b0 = *(*int32)(unsafe.Add(a, _consts[122]))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+68))
	T = b1 + E*28
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = A
	j = int32(*(*uint8)(unsafe.Add(a, uint32(T)+24)))
	if j == 61 {
		goto p
	}
	if l2 == 0 {
		goto f
	}
	if j == 68 {
		goto f
	}
q:
	aS = *(*int32)(unsafe.Add(a, _consts[123]))
	aT = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if b5 != 1 {
		goto g
	}
	if aS&8 != 0 {
		goto g
	}
	aU = 60
	if j != 61 {
		f = aU
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, _consts[124]))
	if b6 != 0 {
		f = aU
		goto b
	}
	if aT&536872960 != 0 {
		goto r
	}
	aV = -127
s:
	f = aV
b:
	u = *(*int32)(unsafe.Add(a, _consts[122]))
	U = *(*int32)(unsafe.Add(a, uint32(u)+64))
	*(*int32)(unsafe.Add(a, uint32(u)+64)) = U + 1
	V = *(*int32)(unsafe.Add(a, _consts[125]))
	if uint32(U) < uint32(V) {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[125])) = V << 2
	cb = *(*int32)(unsafe.Add(a, uint32(u)+68))
	a2 = Fn9486(m, cb, V*112)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u)+68)) = a2
	a3 = a2
u:
	d = a3 + U*28
	a4 = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+25)) = uint16(a4)
	*(*uint8)(unsafe.Add(a, uint32(d)+27)) = uint8(a4)
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = -1
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(f)
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 4294967295
	if l0 != 0 {
		goto v
	}
w:
	if base.B2i32(l4 != 0)&base.B2i32(l4 != 3) != 0 {
		goto e
	}
	if j == 68 {
		goto e
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(d)+27)))
	if ce != 4 {
		goto e
	}
	a8 = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(a8)
	*(*uint8)(unsafe.Add(a, uint32(d)+27)) = uint8(a8)
e:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if cf == 1 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l3
	cg = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if cg&2 == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, _consts[122]))
	W = *(*int32)(unsafe.Add(a, uint32(v)+64))
	*(*int32)(unsafe.Add(a, uint32(v)+64)) = W + 1
	X = *(*int32)(unsafe.Add(a, _consts[125]))
	if uint32(W) < uint32(X) {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[125])) = X << 2
	ci = *(*int32)(unsafe.Add(a, uint32(v)+68))
	a9 = Fn9486(m, ci, X*112)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v)+68)) = a9
	ba = a9
A:
	C = ba + W*28
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = 103
	*(*int64)(unsafe.Add(a, uint32(C)+4)) = -1
	*(*int64)(unsafe.Add(a, uint32(C)+12)) = 4294967295
	ck = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = ck
c:
	m.G0 = b + 48
	return base.B2i32(af == 3)
h:
	cn = *(*int32)(unsafe.Add(a, _consts[116]))
	bc = m.T0[cn].(func(*base.Module, int32) int32)(m, aH)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	Y = bb + s<<4
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(Y))) = bc
	if (bR|cp)&64 != 0 {
		goto B
	}
	bd = 262
C:
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = bd
	cq = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+25)) = uint8(cq)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s
	be = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if be != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto c
E:
	cm = *(*int32)(unsafe.Add(a, uint32(r)+124))
	bb = cm
	goto h
F:
	Fn11865(m, 64, 8665786, 0)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bm = *(*int32)(unsafe.Add(a, uint32(D)+68))
	F = bm + E*28
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F)+24)))
	if G == 68 {
		goto F
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if bn != 1 {
		goto i
	}
	bo = *(*int32)(unsafe.Add(a, uint32(H)+12))
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(bo)+2)))
	if bp != 1 {
		goto i
	}
	if G == 61 {
		goto G
	}
	k = D
	y = ae
H:
	*(*int32)(unsafe.Add(a, uint32(k)+64)) = y + 1
	I = *(*int32)(unsafe.Add(a, _consts[125]))
	if uint32(y) < uint32(I) {
		goto I
	}
	*(*int32)(unsafe.Add(a, _consts[125])) = I << 2
	bv = *(*int32)(unsafe.Add(a, uint32(k)+68))
	aj = Fn9486(m, bv, I*112)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+68)) = aj
	ak = aj
J:
	e = ak + y*28
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 202
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = -1
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 4294967295
	bx = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bx
	if l0 != 0 {
		goto K
	}
L:
	ao = G - 59
	if 10 < uint32(ao) {
		goto j
	}
	if int32(1)<<(uint(ao)%32)&1029 == 0 {
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, _consts[122]))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+56))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(ap)+56)) = aq + 4
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	z = Fn9938(m, H, l2, b+47, 1, b+46, b+24)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, _consts[122]))
	bA = *(*int32)(unsafe.Add(a, uint32(ar)+68))
	J = bA + E*28
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = z
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(J)+24)))
	if bB == 61 {
		goto M
	}
	h = ar
N:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+46)))
	K = *(*int32)(unsafe.Add(a, uint32(h)+64))
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = K + 1
	L = *(*int32)(unsafe.Add(a, _consts[125]))
	if uint32(K) < uint32(L) {
		goto O
	}
	*(*int32)(unsafe.Add(a, _consts[125])) = L << 2
	bI = *(*int32)(unsafe.Add(a, uint32(h)+68))
	aw = Fn9486(m, bI, L*112)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = aw
	ax = aw
P:
	c = ax + K*28
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 212
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = -1
	ay = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ay
	if l0 != 0 {
		goto Q
	}
	aC = ay
R:
	i = *(*int32)(unsafe.Add(a, _consts[122]))
	aD = *(*int32)(unsafe.Add(a, uint32(i)+56))
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = aD + 8
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aD | bG
	g = *(*int32)(unsafe.Add(a, _consts[6]))
	aE = 9355702
	l = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if l == 0 {
		goto S
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(i)+6)))
	if bN&64 != 0 {
		goto T
	}
	N = 9256452
	aF = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if aF == 0 {
		goto U
	}
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if aG == 0 {
		goto V
	}
	bO = *(*int32)(unsafe.Add(a, _consts[126]))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+28))
	n = bP
	o = aG
	p = l
	q = N
d:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	aH = Fn11845(m, 0, 8388816, b)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	r = *(*int32)(unsafe.Add(a, _consts[122]))
	s = *(*int32)(unsafe.Add(a, uint32(r)+116))
	*(*int32)(unsafe.Add(a, uint32(r)+116)) = s + 1
	O = *(*int32)(unsafe.Add(a, _consts[127]))
	if uint32(s) < uint32(O) {
		goto E
	}
	aI = O << 4
	aJ = O
W:
	aK = aI + 256
	P = aJ + 16
	if uint32(P) <= uint32(s) {
		aI = aK
		aJ = P
		goto W
	}
	*(*int32)(unsafe.Add(a, _consts[127])) = P
	bS = *(*int32)(unsafe.Add(a, uint32(r)+124))
	aL = Fn9486(m, bS, aK)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+124)) = aL
	bb = aL
	goto h
G:
	bq = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	ag = bq + 3
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if br != 1 {
		goto X
	}
	ah = ag
Y:
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = ah << 4
	ai = *(*int32)(unsafe.Add(a, _consts[122]))
	bt = *(*int32)(unsafe.Add(a, uint32(ai)+64))
	k = ai
	y = bt
	goto H
X:
	bs = *(*int32)(unsafe.Add(a, uint32(l2)+60))
	ah = bs + ag
	goto Y
I:
	bu = *(*int32)(unsafe.Add(a, uint32(k)+68))
	ak = bu
	goto J
a:
	return 0
K:
	al = *(*int32)(unsafe.Add(a, _consts[122]))
	am = *(*int32)(unsafe.Add(a, uint32(al)+44))
	*(*int32)(unsafe.Add(a, uint32(al)+44)) = am + 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = am
	an = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(an)
	*(*uint8)(unsafe.Add(a, uint32(e)+27)) = uint8(an)
	by = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = by
	goto L
j:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -1
	goto c
M:
	bC = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	as = z + bC + 3
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if bD != 1 {
		goto Z
	}
	av = as
aa:
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = av << 4
	bF = *(*int32)(unsafe.Add(a, _consts[122]))
	h = bF
	goto N
Z:
	bE = *(*int32)(unsafe.Add(a, uint32(l2)+60))
	at = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if uint32(at) < uint32(z) {
		goto ab
	}
	au = z
ac:
	av = bE + as - au
	goto aa
ab:
	au = at
	goto ac
O:
	bH = *(*int32)(unsafe.Add(a, uint32(h)+68))
	ax = bH
	goto P
Q:
	az = *(*int32)(unsafe.Add(a, _consts[122]))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+44))
	*(*int32)(unsafe.Add(a, uint32(az)+44)) = aA + 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aA
	aB = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aB)
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(aB)
	bK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aC = bL
	goto R
S:
	bM = *(*int32)(unsafe.Add(a, uint32(i)+104))
	n = g
	o = g
	p = bM
	q = aE
	goto d
T:
	n = g
	o = g
	p = l
	q = aE
	goto d
U:
	n = g
	o = g
	p = l
	q = N
	goto d
V:
	n = g
	o = g
	p = l
	q = N
	goto d
n:
	t = *(*int32)(unsafe.Add(a, _consts[122]))
	R = *(*int32)(unsafe.Add(a, uint32(t)+64))
	*(*int32)(unsafe.Add(a, uint32(t)+64)) = R + 1
	S = *(*int32)(unsafe.Add(a, _consts[125]))
	if uint32(R) < uint32(S) {
		goto ad
	}
	*(*int32)(unsafe.Add(a, _consts[125])) = S << 2
	bX = *(*int32)(unsafe.Add(a, uint32(t)+68))
	aM = Fn9486(m, bX, S*112)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t)+68)) = aM
	aN = aM
ae:
	B = aN + R*28
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = 102
	*(*int64)(unsafe.Add(a, uint32(B)+4)) = -1
	*(*int64)(unsafe.Add(a, uint32(B)+12)) = 4294967295
	bZ = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = bZ
	goto o
ad:
	bW = *(*int32)(unsafe.Add(a, uint32(t)+68))
	aN = bW
	goto ae
f:
	aY = 60
	b8 = *(*int32)(unsafe.Add(a, _consts[128]))
	if b8 != 7408 {
		f = aY
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, _consts[124]))
	if b9 != 0 {
		f = aY
		goto b
	}
	aZ = -125
	if j == 69 {
		goto af
	}
	a0 = 60
ag:
	if j == 59 {
		goto ah
	}
	a1 = a0
ai:
	f = a1
	goto b
p:
	b2 = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	aO = A + b2 + 3
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if b3 != 1 {
		goto aj
	}
	aR = aO
ak:
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = aR << 4
	goto q
aj:
	b4 = *(*int32)(unsafe.Add(a, uint32(l2)+60))
	aP = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if uint32(aP) < uint32(A) {
		goto al
	}
	aQ = A
am:
	aR = b4 + aO - aQ
	goto ak
al:
	aQ = aP
	goto am
g:
	aW = 60
	if aS&512 != 0 {
		f = aW
		goto b
	}
	b7 = *(*int32)(unsafe.Add(a, _consts[128]))
	if b7 != 7408 {
		f = aW
		goto b
	}
	if aT&536872960 != 0 {
		goto an
	}
	aX = -126
ao:
	f = aX
	goto b
r:
	aV = -125
	goto s
an:
	aX = -125
	goto ao
af:
	a0 = aZ
	goto ag
ah:
	a1 = aZ
	goto ai
t:
	ca = *(*int32)(unsafe.Add(a, uint32(u)+68))
	a3 = ca
	goto u
v:
	a5 = *(*int32)(unsafe.Add(a, _consts[122]))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+44))
	*(*int32)(unsafe.Add(a, uint32(a5)+44)) = a6 + 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a6
	a7 = 4
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(a7)
	*(*uint8)(unsafe.Add(a, uint32(d)+27)) = uint8(a7)
	cd = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cd
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 1
	goto y
z:
	ch = *(*int32)(unsafe.Add(a, uint32(v)+68))
	ba = ch
	goto A
B:
	bd = 6
	goto C
k:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if be != 6 {
		ac = bk
		goto l
	}
	cu = *(*int32)(unsafe.Add(a, _consts[116]))
	ab = m.T0[cu].(func(*base.Module, int32) int32)(m, bk)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+4)))
	if cw&64 == 0 {
		ac = ab
		goto l
	}
	cx = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(cx)
	ac = ab
l:
	ad = bj + x<<4
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = 0
	cz = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(ad)+4)) = cz
	*(*int32)(unsafe.Add(a, uint32(ad))) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x
	cy = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+26)) = uint8(cy)
	goto c
ap:
	ct = *(*int32)(unsafe.Add(a, uint32(w)+124))
	bj = ct
	goto k
D:
	w = *(*int32)(unsafe.Add(a, _consts[122]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+116))
	*(*int32)(unsafe.Add(a, uint32(w)+116)) = x + 1
	Z = *(*int32)(unsafe.Add(a, _consts[127]))
	if uint32(x) < uint32(Z) {
		goto ap
	}
	bf = Z << 4
	bg = Z
aq:
	bh = bf + 256
	aa = bg + 16
	if uint32(aa) <= uint32(x) {
		bf = bh
		bg = aa
		goto aq
	}
	*(*int32)(unsafe.Add(a, _consts[127])) = aa
	cr = *(*int32)(unsafe.Add(a, uint32(w)+124))
	bi = Fn9486(m, cr, bh)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w)+124)) = bi
	bj = bi
	goto k
}
func Fn10814(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ai, bv, b, A, aj, ak, bw, bx, i, al, by, am, an, bz, r, ao int32
	var ap, bA, aq, ar, bB, bC, bD, as, d, bE, bF, bG, J, bH, at, bI int32
	var au, bJ, bK, bL, bM, K, bN, av, bO, aw, bP, bQ, bR, ax, j, B int32
	var s, L, bS, bT, N, bU, bV, bW, f, C, t, ay, az, bX, bY, bZ int32
	var b0, aA, aB, b1, aC, aD, b2, b3, b4, aE, e, b5, b6, b7, O, b8 int32
	var aF, b9, aG, ca, cb, cc, cd, P, ce, aH, cf, aI, cg, ch, ci, cj int32
	var aJ, o, Q, ck, aK, cl, cm, aL, cn, aM, aN, co, R, S, aO, c int32
	var aP, cp, cq, u, aQ, cr, aR, cs, ct, cu, T, cv, aS, cw, aT, cx int32
	var cy, cz, aU, cA, cB, cC, U, cD, aV, cE, aW, cF, cG, cH, k, aX int32
	var D, cI, p, E, cJ, aY, cK, V, aZ, a0, cL, cM, a1, cN, cO, cP int32
	var a2, cQ, v, cR, cS, a3, cT, cU, l, W, cV, a4, cW, a5, cX, a6 int32
	var cY, X, Y, a7, a8, w, a9, F, Z, G, cZ, ba, c0, c1, bb, c2 int32
	var bc, bd, c3, be, c4, g, H, bf, h, x, bg, aa, I, c5, c6, q int32
	var ab, bh, c7, bi, bj, c8, c9, bk, da, db, dc, bl, dd, y, de, df int32
	var dg, dh, n, ac, di, bm, dj, bn, dk, bo, dl, bp, ad, ae, af, bq int32
	var dm, dn, ag, do, br, dp, bs, dq, dr, ds, dt, ah, du, bt, dv, bu int32
	var dw, dx, dy, z int32
	var dz, dA int64
	ai = 0
	bv = m.G0
	b = bv - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if aj&6 != 0 {
		goto B
	}
	if aj == 1 {
		goto C
	}
	ak = l0 + A
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+8)))
	if bw != 0 {
		i = ak
		goto j
	}
	Fn10097(m, A, l0)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	i = 25636024
j:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if al == 7 {
		ax = i
		goto t
	}
	if al != 10 {
		r = i
		goto u
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if by&12 == 0 {
		r = i
		goto u
	}
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	an = am + 8
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(am)+16)))
	if bz == 7 {
		ax = an
		goto t
	}
	r = an
u:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if ao == 10 {
		goto D
	}
	aq = r
	ar = ao
E:
	switch ar&255 - 2 {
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
		as = 8710061
	}
U:
	d = as
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	Fn11871(m, 8677725, b+16)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if bF&6 == 0 {
		goto k
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = l0 + bG
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(J)+9)))
	if bH == 0 {
		goto k
	}
	at = *(*int32)(unsafe.Add(a, uint32(J)))
	bI = *(*int32)(unsafe.Add(a, uint32(at)))
	au = bI - 1
	*(*int32)(unsafe.Add(a, uint32(at))) = au
	if au != 0 {
		goto k
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(J)))
	Fn11795(m, bJ)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
k:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if bL&6 == 0 {
		goto l
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = l0 + bM
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(K)+9)))
	if bN == 0 {
		goto l
	}
	av = *(*int32)(unsafe.Add(a, uint32(K)))
	bO = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = bO - 1
	*(*int32)(unsafe.Add(a, uint32(av))) = aw
	if aw != 0 {
		goto l
	}
	bP = *(*int32)(unsafe.Add(a, uint32(K)))
	Fn11795(m, bP)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
l:
	bR = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = bR
h:
	m.G0 = b + 48
	return z
B:
	i = l0 + A
	goto j
C:
	i = A
	goto j
a:
	return 0
t:
	j = *(*int32)(unsafe.Add(a, uint32(ax)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if B != 0 {
		goto V
	}
	aJ = 4
	o = l0 + aJ
	Q = *(*int32)(unsafe.Add(a, uint32(j)+24))
	ck = *(*int32)(unsafe.Add(a, _consts[129]))
	aK = *(*int32)(unsafe.Add(a, _consts[130]))
	if uint32(Q) < uint32((ck-aK)>>(uint(aJ)%32)) {
		goto W
	}
	cm = *(*int32)(unsafe.Add(a, uint32(o)))
	aL = Fn10111(m, cm, 0, Q)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aL
	aM = aL
X:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 1
	aN = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if aN == 0 {
		goto d
	}
	co = *(*int32)(unsafe.Add(a, uint32(j)+16))
	R = aM + 48
	S = ai
	aO = ai
	c = co
	aP = aN
Y:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if cp&4 != 0 {
		goto Z
	}
	cq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	u = cq
	aQ = c + 24
aa:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if cr == 0 {
		X = R
		Y = S
		goto m
	}
	if u != 0 {
		goto ab
	}
	if S&1 == 0 {
		k = R
		goto v
	}
	aU = 0
	Fn11869(m, aU, 8464208, aU)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if cB&6 == 0 {
		goto n
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = l0 + cC
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(U)+9)))
	if cD == 0 {
		goto n
	}
	aV = *(*int32)(unsafe.Add(a, uint32(U)))
	cE = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = cE - 1
	*(*int32)(unsafe.Add(a, uint32(aV))) = aW
	if aW != 0 {
		goto n
	}
	cF = *(*int32)(unsafe.Add(a, uint32(U)))
	Fn11795(m, cF)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
n:
	cH = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = cH
	goto h
S:
	as = 8704188
	goto U
G:
	d = 8779819
	goto b
F:
	d = 8799752
	goto b
N:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	d = 8493834
	goto b
R:
	d = 8894789
	goto b
Q:
	d = 8890053
	goto b
K:
	d = 8414624
	goto b
P:
	d = 8837936
	goto b
O:
	d = 8838188
	goto b
M:
	d = 8868385
	goto b
J:
	d = 8757634
	goto b
I:
	d = 8493975
	goto b
H:
	d = 8459706
	goto b
L:
	bB = *(*int32)(unsafe.Add(a, uint32(aq)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+16))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	d = bD + 16
	goto b
D:
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+16)))
	aq = ap + 8
	ar = bA
	goto E
d:
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if ds&6 == 0 {
		goto o
	}
	dt = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = l0 + dt
	du = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+9)))
	if du == 0 {
		goto o
	}
	bt = *(*int32)(unsafe.Add(a, uint32(ah)))
	dv = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = dv - 1
	*(*int32)(unsafe.Add(a, uint32(bt))) = bu
	if bu != 0 {
		goto o
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ah)))
	Fn11795(m, dw)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
o:
	dy = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = dy + 28
	goto h
p:
	if w < 0 {
		goto ac
	}
	F = w
ad:
	if uint32(C) <= uint32(t) {
		goto i
	}
	if F <= 0 {
		goto i
	}
	Z = C - t
	if Z < F {
		goto ae
	}
	G = F
af:
	cZ = *(*int32)(unsafe.Add(a, _consts[129]))
	ba = *(*int32)(unsafe.Add(a, _consts[130]))
	if uint32(G) < uint32((cZ-ba)>>4) {
		goto ag
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bb = Fn10111(m, c1, 0, G)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bb
	bc = bb
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 1
	bd = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if bd == 0 {
		goto i
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	be = 1
	c4 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	g = c4
	H = t
	bf = bd
	h = bc + 48
	x = be
ai:
	bg = g + 8
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if aa == 0 {
		ad = H
		ae = h
		af = x
		goto w
	}
	if H != 0 {
		goto aj
	}
	I = x - 1
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if c5 <= I {
		goto i
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(c6)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(q)+20))
	bh = base.B2i32(uint32(I) < uint32(ab))
	if bh == 0 {
		goto ak
	}
	bi = I
al:
	bj = *(*int32)(unsafe.Add(a, uint32(q)+28))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(bj+bi*20)+11)))
	if c8&6 == 0 {
		goto x
	}
	if aa == 10 {
		n = g
		goto f
	}
	if bh == 0 {
		goto am
	}
	bk = I
an:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(bj+bk*20)+11)))
	if da&4 != 0 {
		n = g
		goto f
	}
ao:
	Fn10085(m, q, x)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(g+9))))
	if dc != 0 {
		goto ap
	}
aq:
	y = Fn9460(m)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(y))) = 111669149697
	df = *(*int32)(unsafe.Add(a, uint32(bg)))
	dA = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = df
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = dA
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(h))) = y
y:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(bn)+28))
	bo = 1
	*(*int32)(unsafe.Add(a, uint32(bn)+28)) = dk + bo
	dl = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bp = dl + bo
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bp
	ad = 0
	ae = h + 16
	af = bp
w:
	bq = bf - 1
	if bq != 0 {
		g = g + (c3<<(uint(be)%32)&8 ^ 24)
		H = ad
		bf = bq
		h = ae
		x = af
		goto ai
	}
i:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if dm&6 == 0 {
		goto d
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = l0 + dn
	do = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+9)))
	if do == 0 {
		goto d
	}
	br = *(*int32)(unsafe.Add(a, uint32(ag)))
	dp = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = dp - 1
	*(*int32)(unsafe.Add(a, uint32(br))) = bs
	if bs != 0 {
		goto d
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ag)))
	Fn11795(m, dq)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto d
ar:
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a8
	w = a8
	goto p
V:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if B&6 != 0 {
		goto as
	}
	if B == 1 {
		goto at
	}
	N = l0 + s
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(N)+8)))
	switch bU {
	case 0:
		goto au
	default:
		f = N
	case 10:
		goto av
	}
e:
	C = *(*int32)(unsafe.Add(a, uint32(j)+24))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ay == 4 {
		goto ar
	}
	if ay == 1 {
		goto aw
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	if 0 <= bY {
		goto ax
	}
ay:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aA == 10 {
		goto az
	}
	aC = f
	aD = aA
aA:
	switch aD&255 - 2 {
	case 0:
		goto aB
	case 1:
		goto aC
	case 2:
		goto aD
	case 3:
		goto aE
	case 4:
		goto aF
	case 5:
		goto aG
	case 6:
		goto aH
	case 7:
		goto aI
	case 8, 9, 13, 15:
		goto aJ
	case 10:
		goto aK
	case 11:
		goto aL
	case 12:
		goto aM
	case 14:
		goto aN
	case 16:
		goto aO
	case 17:
		goto aP
	default:
		aE = 8710061
	}
aQ:
	e = aE
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn11871(m, 8677973, b)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if b6&6 == 0 {
		goto q
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = l0 + b7
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(O)+9)))
	if b8 == 0 {
		goto q
	}
	aF = *(*int32)(unsafe.Add(a, uint32(O)))
	b9 = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = b9 - 1
	*(*int32)(unsafe.Add(a, uint32(aF))) = aG
	if aG != 0 {
		goto q
	}
	ca = *(*int32)(unsafe.Add(a, uint32(O)))
	Fn11795(m, ca)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
q:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if cc&6 == 0 {
		goto r
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = l0 + cd
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(P)+9)))
	if ce == 0 {
		goto r
	}
	aH = *(*int32)(unsafe.Add(a, uint32(P)))
	cf = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = cf - 1
	*(*int32)(unsafe.Add(a, uint32(aH))) = aI
	if aI != 0 {
		goto r
	}
	cg = *(*int32)(unsafe.Add(a, uint32(P)))
	Fn11795(m, cg)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
r:
	ci = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = ci
	goto h
as:
	if B == 2 {
		goto aR
	}
	L = l0 + s
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(L)+8)))
	if bS != 10 {
		f = L
		goto e
	}
	bT = *(*int32)(unsafe.Add(a, uint32(L)))
	f = bT + 8
	goto e
aR:
	f = l0 + s
	goto e
at:
	f = s
	goto e
av:
	bW = *(*int32)(unsafe.Add(a, uint32(N)))
	f = bW + 8
	goto e
au:
	Fn10097(m, s, l0)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	f = 25636024
	goto e
aw:
	az = C - t
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = az
	w = az
	goto p
aS:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+32))
	w = cj
	goto p
ax:
	bZ = Fn9547(m, f, b+32, 3)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if bZ != 0 {
		goto aS
	}
	goto ay
aO:
	aE = 8704188
	goto aQ
aC:
	e = 8779819
	goto c
aB:
	e = 8799752
	goto c
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	e = 8493834
	goto c
aN:
	e = 8894789
	goto c
aM:
	e = 8890053
	goto c
aG:
	e = 8414624
	goto c
aL:
	e = 8837936
	goto c
aK:
	e = 8838188
	goto c
aI:
	e = 8868385
	goto c
aF:
	e = 8757634
	goto c
aE:
	e = 8493975
	goto c
aD:
	e = 8459706
	goto c
aH:
	b2 = *(*int32)(unsafe.Add(a, uint32(aC)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	e = b4 + 16
	goto c
az:
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+16)))
	aC = aB + 8
	aD = b1
	goto aA
W:
	*(*int32)(unsafe.Add(a, _consts[130])) = aK + Q<<4
	cl = *(*int32)(unsafe.Add(a, uint32(o)))
	aM = cl
	goto X
Z:
	u = aO
	aQ = c + 16
	goto aa
m:
	a7 = aP - 1
	if a7 != 0 {
		R = X
		S = Y
		aO = u
		c = aQ
		aP = a7
		goto Y
	}
	goto d
v:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+44))
	D = aX - 1
	cI = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	E = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if uint32(D) < uint32(E) {
		goto aT
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(p)+5)))
	if cK&64 == 0 {
		a3 = aY
		goto z
	}
	V = aY
	aZ = E
aU:
	a0 = *(*int32)(unsafe.Add(a, uint32(p)+28))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(a0+aZ*20)+11)))
	if cL&6 == 0 {
		a3 = V
		goto z
	}
	if V&255 == 10 {
		l = c
		goto g
	}
	if uint32(E) <= uint32(D) {
		goto aV
	}
	a1 = D
aW:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(a0+a1*20)+11)))
	if cN&4 != 0 {
		l = c
		goto g
	}
aX:
	Fn10085(m, p, aX)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if cP != 0 {
		goto aY
	}
aZ:
	v = Fn9460(m)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(v))) = 111669149697
	dz = *(*int64)(unsafe.Add(a, uint32(c)))
	cS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = cS
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = dz
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(k))) = v
A:
	if u != 0 {
		X = k
		Y = 1
		goto m
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(o)))
	cX = *(*int32)(unsafe.Add(a, uint32(a5)+28))
	a6 = 1
	*(*int32)(unsafe.Add(a, uint32(a5)+28)) = cX + a6
	cY = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cY + a6
	X = k + 16
	Y = 0
	goto m
ab:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	aR = Fn10116(m, o, u, b+44, b+32)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if aR != 0 {
		k = aR
		goto v
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if ct&6 == 0 {
		goto s
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = l0 + cu
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(T)+9)))
	if cv == 0 {
		goto s
	}
	aS = *(*int32)(unsafe.Add(a, uint32(T)))
	cw = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = cw - 1
	*(*int32)(unsafe.Add(a, uint32(aS))) = aT
	if aT != 0 {
		goto s
	}
	cx = *(*int32)(unsafe.Add(a, uint32(T)))
	Fn11795(m, cx)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
s:
	cz = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = cz
	goto h
g:
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	cV = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = cV
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	if a4&65280 == 0 {
		goto A
	}
	cW = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = cW + 1
	goto A
z:
	if a3&255 != 10 {
		l = c
		goto g
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(p)+6)))
	if cT&4 != 0 {
		l = c
		goto g
	}
	cU = *(*int32)(unsafe.Add(a, uint32(c)))
	l = cU + 8
	goto g
aT:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	V = cJ
	aZ = D
	goto aU
aV:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(p)+5)))
	if cM&64 == 0 {
		goto aX
	}
	a1 = E
	goto aW
aY:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	cQ = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = cQ + 1
	goto aZ
ac:
	a9 = C - t + w
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a9
	F = a9
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z
	G = Z
	goto af
ag:
	*(*int32)(unsafe.Add(a, _consts[130])) = ba + G<<4
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bc = c0
	goto ah
aj:
	ad = H - 1
	ae = h
	af = x
	goto w
f:
	ac = *(*int32)(unsafe.Add(a, uint32(n)))
	di = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = di
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if bm&65280 == 0 {
		goto y
	}
	dj = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = dj + 1
	goto y
x:
	if aa != 10 {
		n = g
		goto f
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(q)+6)))
	if dg&4 != 0 {
		n = g
		goto f
	}
	dh = *(*int32)(unsafe.Add(a, uint32(g)))
	n = dh + 8
	goto f
ak:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+5)))
	if c7&64 == 0 {
		goto x
	}
	bi = ab
	goto al
am:
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+5)))
	if c9&64 == 0 {
		goto ao
	}
	bk = ab
	goto an
ap:
	bl = *(*int32)(unsafe.Add(a, uint32(g)))
	dd = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = dd + 1
	goto aq
}
func Fn10951(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, cx, b, B, aP, cy, cz, aQ, cA, cB, aR, cC, ae, cD, aS, c int32
	var cE, af, aT, q, cF, C, aU, aV, D, aW, aX, aY, cG, cH, aZ, cI int32
	var cJ, ag, a0, a1, ah, cK, d, t, u, ai, E, a2, aj, cL, g, ak int32
	var a3, a4, cM, al, a5, a6, v, cN, cO, cP, cQ, cR, cS, F, cT, cU int32
	var a7, cV, a8, a9, cW, ba, cX, i, cY, G, cZ, bb, c0, am, an, bc int32
	var bd, be, H, bf, I, bg, bh, J, c1, c2, bi, c3, bj, bk, c4, bl int32
	var c5, j, c6, K, c7, bm, c8, ao, ap, bn, bo, bp, L, bq, N, br int32
	var aq, w, c9, da, db, bs, x, ar, dc, dd, as, de, df, bt, bu, k int32
	var dg, O, dh, bv, di, at, au, bw, bx, by, P, bz, Q, bA, dj, av int32
	var dk, bB, bC, dl, aw, dm, dn, do, dp, dq, dr, ax, bD, ds, dt, du int32
	var bE, bF, dv, bG, bH, bI, ay, R, bJ, dw, dx, bK, dy, e, bL, dz int32
	var dA, r, dB, dC, dD, dE, dF, dG, bM, bN, bO, f, az, dH, S, aA int32
	var dI, h, aB, bP, bQ, dJ, aC, bR, bS, y, dK, dL, dM, dN, dO, dP int32
	var T, dQ, dR, bT, dS, bU, bV, dT, bW, dU, l, dV, U, dW, bX, dX int32
	var aD, aE, bY, bZ, b0, V, b1, W, b2, b3, X, dY, dZ, b4, d0, b5 int32
	var b6, d1, b7, d2, n, d3, Y, d4, b8, d5, aF, aG, b9, ca, cb, Z int32
	var cc, aa, cd, aH, z, d6, d7, d8, ce, A, aI, d9, ea, aJ, eb, ec int32
	var cf, cg, o, ed, ab, ee, ch, ef, aK, aL, ci, cj, ck, ac, cl, ad int32
	var cm, eg, aM, eh, cn, co, ei, aN, ej, ek, el, em, en, eo, ep, cp int32
	var eq, er, es, et, cq, eu, aO, ev, ew, ex, ey, ez, eA, cr, cs, eB int32
	var p, ct, eC, eD, eE, cu, eF, eG, eH, eI, cv, cw, eJ, eK, eL, eM int32
	var eN, eO, eP int32
	_, _ = es, eH
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	cx = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = l0 + cx
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(s) <= uint32(B) {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(b))) = 23159960
	bK = s
E:
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if dy&8 == 0 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(bL)+28))
	dA = *(*int32)(unsafe.Add(a, uint32(bL)+20))
	r = dz + dA*20
	dB = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if dB&33554431 != 0 {
		goto F
	}
	eu = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if eu == 0 {
		goto G
	}
	ew = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(ew) < 2 {
		goto u
	}
	ex = Fn11278(m, e)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = ex
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ez&64 != 0 {
		goto u
	}
	eA = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = eA - 1
u:
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+20))
	if cs == 0 {
		goto f
	}
	eB = *(*int32)(unsafe.Add(a, uint32(cr)+16))
	p = eB
	ct = cs * 24
H:
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(p+8))))
	if eC != 0 {
		goto I
	}
J:
	cv = 24
	cw = ct - cv
	if cw != 0 {
		p = p + cv
		ct = cw
		goto H
	}
f:
	eJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	return eJ + 28
g:
	Fn10055(m, cM, q, ai, d)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	eN = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = u
	eO = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = eO + (u - eN)
	eP = *(*int32)(unsafe.Add(a, uint32(l0)))
	return eP
D:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(aP)+28))
	cz = *(*int32)(unsafe.Add(a, uint32(aP)+20))
	aQ = Fn11256(m, B-s+1)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = aQ
	Fn11262(m, aQ)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(aR)+60))
	ae = 4
	cD = *(*int32)(unsafe.Add(a, uint32(aR)+44))
	aS = l0 + cC<<(uint(ae)%32) + cD<<(uint(ae)%32)
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	cE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	af = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aT = cE + af<<(uint(ae)%32)
	q = cy + cz*20
	cF = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if cF&33554431 == 0 {
		goto K
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = cK | 524288
	d = aS + 48
	t = aT
	u = af
	ai = s
L:
	E = *(*int32)(unsafe.Add(a, uint32(q)+8))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if a2 == 10 {
		goto M
	}
	g = d
	ak = 0
	a3 = a2
N:
	a4 = a3 & 255
	if int32(uint32(E)>>(uint(a4)%32))&1 != 0 {
		goto b
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if E&29360128 == 0 {
		goto d
	}
	if a4 != 8 {
		goto d
	}
	if E&4194304 != 0 {
		goto O
	}
	J = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(J)+4)))
	if c1&32 != 0 {
		goto P
	}
	bl = Fn10044(m, J, 388)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	if bl == 0 {
		goto d
	}
	j = bl
v:
	c6 = *(*int32)(unsafe.Add(a, uint32(g)))
	K = *(*int32)(unsafe.Add(a, uint32(c6)+16))
	if K == j {
		goto b
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if c7&1 != 0 {
		goto Q
	}
	bp = K
R:
	L = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	bq = base.B2i32(L == j)
	if L == j {
		N = bq
		goto h
	}
	if L != 0 {
		bp = L
		goto R
	}
	N = bq
h:
	br = N
S:
	if br != 0 {
		goto b
	}
d:
	aq = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if aq&4096 != 0 {
		goto T
	}
U:
	if aq&32768 == 0 {
		goto i
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if db != 8 {
		goto i
	}
	bs = *(*int32)(unsafe.Add(a, _consts[131]))
	if bs == 0 {
		goto j
	}
	x = bs
V:
	ar = *(*int32)(unsafe.Add(a, uint32(x)+16))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(x)+24)))
	if dc == 8 {
		goto W
	}
	if ar != 0 {
		bu = ar
		goto X
	}
	as = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if as != 0 {
		goto Y
	}
Z:
	bt = *(*int32)(unsafe.Add(a, uint32(x)+32))
	if bt != 0 {
		x = bt
		goto V
	}
j:
	bu = 0
X:
	k = bu
aa:
	if k == 0 {
		goto i
	}
	dg = *(*int32)(unsafe.Add(a, uint32(g)))
	O = *(*int32)(unsafe.Add(a, uint32(dg)+16))
	if O == k {
		goto b
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if dh&1 != 0 {
		goto ab
	}
	by = O
ac:
	P = *(*int32)(unsafe.Add(a, uint32(by)+8))
	bz = base.B2i32(P == k)
	if P == k {
		Q = bz
		goto k
	}
	if P != 0 {
		by = P
		goto ac
	}
	Q = bz
k:
	bA = Q
ad:
	if bA != 0 {
		goto b
	}
i:
	if ak != 0 {
		goto ae
	}
af:
	av = 0
	dk = *(*int32)(unsafe.Add(a, _consts[131]))
	bB = *(*int32)(unsafe.Add(a, uint32(dk)+32))
	if bB == av {
		aw = av
		goto w
	}
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	if bC == 0 {
		aw = av
		goto w
	}
	dl = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	aw = int32(uint32(dl) >> 31)
w:
	dm = Fn10057(m, aq, g, aw, 0)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	if dm != 0 {
		goto b
	}
	goto g
a:
	return 0
x:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	dw = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = R
	dx = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = dx + (R - dw)
	bK = bJ
	goto E
K:
	C = 0
	aU = af
	aV = s
ag:
	D = C + aS
	aW = D + 56
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if aX&65280 != 0 {
		goto ah
	}
	aZ = aX
ai:
	cI = *(*int32)(unsafe.Add(a, uint32(D+48)))
	cJ = *(*int32)(unsafe.Add(a, uint32(D+52)))
	ag = C + aT
	*(*int32)(unsafe.Add(a, uint32(ag+8))) = aZ
	*(*int32)(unsafe.Add(a, uint32(ag+4))) = cJ
	*(*int32)(unsafe.Add(a, uint32(ag))) = cI
	a0 = 1
	a1 = aU + a0
	ah = aV + a0
	if uint32(ah) <= uint32(B) {
		C = C + 16
		aU = a1
		aV = ah
		goto ag
	}
	R = a1
	bJ = ah
	goto x
ah:
	aY = *(*int32)(unsafe.Add(a, uint32(D+48)))
	cG = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = cG + 1
	cH = *(*int32)(unsafe.Add(a, uint32(aW)))
	aZ = cH
	goto ai
aj:
	R = bI
	bJ = ay
	goto x
b:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	bD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bD&65280 != 0 {
		goto ak
	}
	bE = ax
	bF = bD
al:
	dv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = dv
	*(*int32)(unsafe.Add(a, uint32(t))) = bE
	bG = 16
	bH = 1
	bI = u + bH
	ay = ai + bH
	if uint32(ay) <= uint32(B) {
		d = d + bG
		t = t + bG
		u = bI
		ai = ay
		goto L
	}
	goto aj
M:
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+16)))
	g = aj + 8
	ak = aj
	a3 = cL
	goto N
am:
	do = *(*int32)(unsafe.Add(a, uint32(g)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)+16))
	dq = Fn10069(m, al, dp)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	if dq == 0 {
		goto g
	}
	goto b
O:
	al = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if E&524288 != 0 {
		goto am
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(al)))
	if a5 == 0 {
		goto d
	}
	a6 = al + 4
	v = a6
an:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(v+6))))
	if cN&8 != 0 {
		goto ao
	}
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(F)+4)))
	if cT&32 != 0 {
		goto ap
	}
	ba = Fn10044(m, F, 388)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	if ba == 0 {
		goto l
	}
	i = ba
y:
	cY = *(*int32)(unsafe.Add(a, uint32(g)))
	G = *(*int32)(unsafe.Add(a, uint32(cY)+16))
	if G == i {
		goto b
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if cZ&1 != 0 {
		goto aq
	}
	be = G
ar:
	H = *(*int32)(unsafe.Add(a, uint32(be)+8))
	bf = base.B2i32(H == i)
	if H == i {
		I = bf
		goto m
	}
	if H != 0 {
		be = H
		goto ar
	}
	I = bf
m:
	bg = I
as:
	if bg != 0 {
		goto b
	}
l:
	bh = v + 8
	if uint32(bh) < uint32(a6+a5<<3) {
		v = bh
		goto an
	}
	goto d
ao:
	cO = *(*int32)(unsafe.Add(a, uint32(v)))
	cP = *(*int32)(unsafe.Add(a, uint32(g)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+16))
	cR = Fn10069(m, cO, cQ)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	if cR == 0 {
		goto l
	}
	goto b
ap:
	cU = *(*int32)(unsafe.Add(a, _consts[34]))
	a7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(int32(uint32(a7-1)>>2)) < uint32(cU) {
		goto at
	}
au:
	a9 = Fn10036(m, F, 0, 128)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	if a9 != 0 {
		i = a9
		goto y
	}
	goto l
at:
	cV = *(*int32)(unsafe.Add(a, _consts[43]))
	a8 = *(*int32)(unsafe.Add(a, uint32(cV+a7)))
	if a8 != 0 {
		i = a8
		goto y
	}
	goto au
aq:
	bb = *(*int32)(unsafe.Add(a, uint32(G)+272))
	if bb == 0 {
		goto av
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(G)+288))
	am = c0
	an = bb - 1
aw:
	bc = *(*int32)(unsafe.Add(a, uint32(am)))
	bd = base.B2i32(bc == i)
	if bc == i {
		I = bd
		goto m
	}
	if an != 0 {
		am = am + 4
		an = an - 1
		goto aw
	}
	I = bd
	goto m
av:
	bg = 0
	goto as
P:
	c2 = *(*int32)(unsafe.Add(a, _consts[34]))
	bi = *(*int32)(unsafe.Add(a, uint32(J)))
	if uint32(int32(uint32(bi-1)>>2)) < uint32(c2) {
		goto ax
	}
ay:
	bk = Fn10036(m, J, 0, 128)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	if bk != 0 {
		j = bk
		goto v
	}
	goto d
ax:
	c3 = *(*int32)(unsafe.Add(a, _consts[43]))
	bj = *(*int32)(unsafe.Add(a, uint32(c3+bi)))
	if bj != 0 {
		j = bj
		goto v
	}
	goto ay
Q:
	bm = *(*int32)(unsafe.Add(a, uint32(K)+272))
	if bm == 0 {
		goto az
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(K)+288))
	ao = c8
	ap = bm - 1
aA:
	bn = *(*int32)(unsafe.Add(a, uint32(ao)))
	bo = base.B2i32(bn == j)
	if bn == j {
		N = bo
		goto h
	}
	if ap != 0 {
		ao = ao + 4
		ap = ap - 1
		goto aA
	}
	N = bo
	goto h
az:
	br = 0
	goto S
T:
	w = 0
	c9 = Fn9626(m, g, w, w, w, w, w)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	if c9 != 0 {
		goto b
	}
	goto U
W:
	dd = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	k = dd
	goto aa
Y:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if de != 1 {
		goto j
	}
	df = *(*int32)(unsafe.Add(a, uint32(as)+12))
	if df != 0 {
		goto j
	}
	goto Z
ab:
	bv = *(*int32)(unsafe.Add(a, uint32(O)+272))
	if bv == 0 {
		goto aB
	}
	di = *(*int32)(unsafe.Add(a, uint32(O)+288))
	at = di
	au = bv - 1
aC:
	bw = *(*int32)(unsafe.Add(a, uint32(at)))
	bx = base.B2i32(bw == k)
	if bw == k {
		Q = bx
		goto k
	}
	if au != 0 {
		at = at + 4
		au = au - 1
		goto aC
	}
	Q = bx
	goto k
aB:
	bA = 0
	goto ad
ae:
	dj = *(*int32)(unsafe.Add(a, uint32(ak)+24))
	if dj != 0 {
		goto g
	}
	goto af
ak:
	ds = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = ds + 1
	dt = *(*int32)(unsafe.Add(a, uint32(d)))
	du = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bE = dt
	bF = du
	goto al
n:
	Fn10055(m, dJ, r, bK, f)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	eL = *(*int32)(unsafe.Add(a, uint32(l0)))
	return eL
F:
	dC = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(dC) < 2 {
		goto z
	}
	dD = Fn11278(m, e)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = dD
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if dF&64 != 0 {
		goto z
	}
	dG = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = dG - 1
z:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+20))
	if bN == 0 {
		goto f
	}
	bO = *(*int32)(unsafe.Add(a, uint32(bM)+16))
	f = bO
aD:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if az != 0 {
		goto aE
	}
aF:
	cq = f + 24
	if cq != bO+bN*24 {
		f = cq
		goto aD
	}
	goto f
aE:
	dH = *(*int32)(unsafe.Add(a, uint32(f)+20))
	S = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if az == 10 {
		goto aG
	}
	h = f
	aB = 0
	bP = az
aH:
	bQ = bP & 255
	if int32(uint32(S)>>(uint(bQ)%32))&1 != 0 {
		goto c
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if S&29360128 == 0 {
		goto e
	}
	if bQ != 8 {
		goto e
	}
	if S&4194304 != 0 {
		goto aI
	}
	X = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(X)+4)))
	if dY&32 != 0 {
		goto aJ
	}
	b7 = Fn10044(m, X, 388)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	if b7 == 0 {
		goto e
	}
	n = b7
A:
	d3 = *(*int32)(unsafe.Add(a, uint32(h)))
	Y = *(*int32)(unsafe.Add(a, uint32(d3)+16))
	if Y == n {
		goto c
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if d4&1 != 0 {
		goto aK
	}
	cb = Y
aL:
	Z = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	cc = base.B2i32(Z == n)
	if Z == n {
		aa = cc
		goto o
	}
	if Z != 0 {
		cb = Z
		goto aL
	}
	aa = cc
o:
	cd = aa
aM:
	if cd != 0 {
		goto c
	}
e:
	aH = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if aH&4096 != 0 {
		goto aN
	}
aO:
	if aH&32768 == 0 {
		goto p
	}
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if d8 != 8 {
		goto p
	}
	ce = *(*int32)(unsafe.Add(a, _consts[131]))
	if ce == 0 {
		goto q
	}
	A = ce
aP:
	aI = *(*int32)(unsafe.Add(a, uint32(A)+16))
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+24)))
	if d9 == 8 {
		goto aQ
	}
	if aI != 0 {
		cg = aI
		goto aR
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if aJ != 0 {
		goto aS
	}
aT:
	cf = *(*int32)(unsafe.Add(a, uint32(A)+32))
	if cf != 0 {
		A = cf
		goto aP
	}
q:
	cg = 0
aR:
	o = cg
aU:
	if o == 0 {
		goto p
	}
	ed = *(*int32)(unsafe.Add(a, uint32(h)))
	ab = *(*int32)(unsafe.Add(a, uint32(ed)+16))
	if ab == o {
		goto c
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if ee&1 != 0 {
		goto aV
	}
	ck = ab
aW:
	ac = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	cl = base.B2i32(ac == o)
	if ac == o {
		ad = cl
		goto r
	}
	if ac != 0 {
		ck = ac
		goto aW
	}
	ad = cl
r:
	cm = ad
aX:
	if cm != 0 {
		goto c
	}
p:
	if aB != 0 {
		goto aY
	}
aZ:
	aM = 0
	eh = *(*int32)(unsafe.Add(a, _consts[131]))
	cn = *(*int32)(unsafe.Add(a, uint32(eh)+32))
	if cn == aM {
		aN = aM
		goto B
	}
	co = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	if co == 0 {
		aN = aM
		goto B
	}
	ei = *(*int32)(unsafe.Add(a, uint32(co)+4))
	aN = int32(uint32(ei) >> 31)
B:
	ej = Fn10057(m, aH, h, aN, 0)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	if ej == 0 {
		goto n
	}
c:
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if ep != 0 {
		goto a0
	}
a1:
	er = *(*int32)(unsafe.Add(a, uint32(b)))
	es = Fn11284(m, er, dH, f)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	goto aF
aG:
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+16)))
	h = aA + 8
	aB = aA
	bP = dI
	goto aH
a2:
	el = *(*int32)(unsafe.Add(a, uint32(h)))
	em = *(*int32)(unsafe.Add(a, uint32(el)+16))
	en = Fn10069(m, aC, em)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	if en == 0 {
		goto n
	}
	goto c
aI:
	aC = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if S&524288 != 0 {
		goto a2
	}
	bR = *(*int32)(unsafe.Add(a, uint32(aC)))
	if bR == 0 {
		goto e
	}
	bS = aC + 4
	y = bS
a3:
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(y+6))))
	if dK&8 != 0 {
		goto a4
	}
	T = *(*int32)(unsafe.Add(a, uint32(y)))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(T)+4)))
	if dQ&32 != 0 {
		goto a5
	}
	bW = Fn10044(m, T, 388)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	if bW == 0 {
		goto s
	}
	l = bW
C:
	dV = *(*int32)(unsafe.Add(a, uint32(h)))
	U = *(*int32)(unsafe.Add(a, uint32(dV)+16))
	if U == l {
		goto c
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if dW&1 != 0 {
		goto a6
	}
	b0 = U
a7:
	V = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	b1 = base.B2i32(V == l)
	if V == l {
		W = b1
		goto t
	}
	if V != 0 {
		b0 = V
		goto a7
	}
	W = b1
t:
	b2 = W
a8:
	if b2 != 0 {
		goto c
	}
s:
	b3 = y + 8
	if uint32(b3) < uint32(bS+bR<<3) {
		y = b3
		goto a3
	}
	goto e
a4:
	dL = *(*int32)(unsafe.Add(a, uint32(y)))
	dM = *(*int32)(unsafe.Add(a, uint32(h)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+16))
	dO = Fn10069(m, dL, dN)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	if dO == 0 {
		goto s
	}
	goto c
a5:
	dR = *(*int32)(unsafe.Add(a, _consts[34]))
	bT = *(*int32)(unsafe.Add(a, uint32(T)))
	if uint32(int32(uint32(bT-1)>>2)) < uint32(dR) {
		goto a9
	}
ba:
	bV = Fn10036(m, T, 0, 128)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	if bV != 0 {
		l = bV
		goto C
	}
	goto s
a9:
	dS = *(*int32)(unsafe.Add(a, _consts[43]))
	bU = *(*int32)(unsafe.Add(a, uint32(dS+bT)))
	if bU != 0 {
		l = bU
		goto C
	}
	goto ba
a6:
	bX = *(*int32)(unsafe.Add(a, uint32(U)+272))
	if bX == 0 {
		goto bb
	}
	dX = *(*int32)(unsafe.Add(a, uint32(U)+288))
	aD = dX
	aE = bX - 1
bc:
	bY = *(*int32)(unsafe.Add(a, uint32(aD)))
	bZ = base.B2i32(bY == l)
	if bY == l {
		W = bZ
		goto t
	}
	if aE != 0 {
		aD = aD + 4
		aE = aE - 1
		goto bc
	}
	W = bZ
	goto t
bb:
	b2 = 0
	goto a8
aJ:
	dZ = *(*int32)(unsafe.Add(a, _consts[34]))
	b4 = *(*int32)(unsafe.Add(a, uint32(X)))
	if uint32(int32(uint32(b4-1)>>2)) < uint32(dZ) {
		goto bd
	}
be:
	b6 = Fn10036(m, X, 0, 128)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	if b6 != 0 {
		n = b6
		goto A
	}
	goto e
bd:
	d0 = *(*int32)(unsafe.Add(a, _consts[43]))
	b5 = *(*int32)(unsafe.Add(a, uint32(d0+b4)))
	if b5 != 0 {
		n = b5
		goto A
	}
	goto be
aK:
	b8 = *(*int32)(unsafe.Add(a, uint32(Y)+272))
	if b8 == 0 {
		goto bf
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(Y)+288))
	aF = d5
	aG = b8 - 1
bg:
	b9 = *(*int32)(unsafe.Add(a, uint32(aF)))
	ca = base.B2i32(b9 == n)
	if b9 == n {
		aa = ca
		goto o
	}
	if aG != 0 {
		aF = aF + 4
		aG = aG - 1
		goto bg
	}
	aa = ca
	goto o
bf:
	cd = 0
	goto aM
aN:
	z = 0
	d6 = Fn9626(m, h, z, z, z, z, z)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	if d6 != 0 {
		goto c
	}
	goto aO
aQ:
	ea = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	o = ea
	goto aU
aS:
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if eb != 1 {
		goto q
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	if ec != 0 {
		goto q
	}
	goto aT
aV:
	ch = *(*int32)(unsafe.Add(a, uint32(ab)+272))
	if ch == 0 {
		goto bh
	}
	ef = *(*int32)(unsafe.Add(a, uint32(ab)+288))
	aK = ef
	aL = ch - 1
bi:
	ci = *(*int32)(unsafe.Add(a, uint32(aK)))
	cj = base.B2i32(ci == o)
	if ci == o {
		ad = cj
		goto r
	}
	if aL != 0 {
		aK = aK + 4
		aL = aL - 1
		goto bi
	}
	ad = cj
	goto r
bh:
	cm = 0
	goto aX
aY:
	eg = *(*int32)(unsafe.Add(a, uint32(aB)+24))
	if eg != 0 {
		goto n
	}
	goto aZ
a0:
	cp = *(*int32)(unsafe.Add(a, uint32(f)))
	eq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = eq + 1
	goto a1
G:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ev = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = ev + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = aO
	goto f
I:
	eD = *(*int32)(unsafe.Add(a, uint32(p+20)))
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(p+9))))
	if eE != 0 {
		goto bj
	}
bk:
	eG = *(*int32)(unsafe.Add(a, uint32(b)))
	eH = Fn11284(m, eG, eD, p)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	goto J
bj:
	cu = *(*int32)(unsafe.Add(a, uint32(p)))
	eF = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = eF + 1
	goto bk
}
func Fn11624(m *base.Module, l0 int32) {
	a := m.M
	var bc, O, P, Q, R, d, bd, S, be, bf, bg, bh, p, bi, bj, T int32
	var bk, bl, bm, bn, bo, U, V, bp, bq, br, W, X, Y, bs, bt, bu int32
	var bv, bw, bx, w, by, bz, bA, Z, b, aa, bB, bC, bD, ab, bE, bF int32
	var bG, bH, bI, ac, bJ, x, e, j, ad, ae, af, ag, ah, ai, aj, ak int32
	var al, y, am, an, f, bK, bL, bM, bN, bO, bP, bQ, ao, ap, z, aq int32
	var A, bR, bS, bT, bU, bV, bW, bX, q, bY, bZ, h, b0, ar, B, as int32
	var g, at, b1, b2, C, D, b3, au, E, av, r, s, b4, aw, b5, b6 int32
	var ax, F, ay, G, t, H, b7, az, b8, aA, b9, ca, aB, aC, cb, I int32
	var aD, aE, cc, aF, aG, J, aH, cd, aI, k, l, aJ, aK, aL, ce, u int32
	var aM, v, cf, c, aN, aO, aP, cg, aQ, ch, aR, aS, ci, aT, cj, ck int32
	var cl, aU, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz int32
	var cA, cB, cC, cD, K, cE, aV, cF, cG, cH, cI, cJ, cK, cL, cM, cN int32
	var cO, cP, cQ, L, n, cR, aW, aX, N, o, cS, cT, cU, aY, aZ, i int32
	var a0, cV, cW, cX, a1, cY, a2, cZ, c0, a3, c1, c2, a4, c3, c4, c5 int32
	var c6, a5, c7, c8, c9, da, db, dc, dd, a6, de, a7, df, a8, a9, dg int32
	var ba, dh, di, dj, bb, dk int32
	var dl, dm int64
	_ = b1
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bc != 1 {
		goto t
	}
u:
	return
t:
	O = *(*int32)(unsafe.Add(a, _consts[123]))
	if O&1 == 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if P == 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	R = Q + P*28
	d = Q
v:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if bd == 101 {
		goto w
	}
x:
	p = d + 28
f:
	if uint32(p) < uint32(R) {
		d = p
		goto v
	}
e:
	if O&4 == 0 {
		goto g
	}
	bi = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if bi&4 == 0 {
		goto g
	}
	Fn11520(m, 25639772, 8567, l0)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
g:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	bk = *(*int32)(unsafe.Add(a, _consts[133]))
	if T != bk {
		goto y
	}
z:
	U = *(*int32)(unsafe.Add(a, _consts[125]))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if U != V {
		goto A
	}
	X = U
B:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	bs = *(*int32)(unsafe.Add(a, _consts[127]))
	if Y != bs {
		goto C
	}
	w = X
D:
	by = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = by | 33554432
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	bA = *(*int32)(unsafe.Add(a, _consts[111]))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = bz + base.B2i32(bA != -1)
	if w != 0 {
		goto E
	}
F:
	Fn11619(m, l0, 0)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto b
	}
	goto u
w:
	S = d + 28
	if !(uint32(S) < uint32(R)) {
		bh = 0
		*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(bh)
		goto x
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(d)+52)))
	if be != 101 {
		bg = *(*int32)(unsafe.Add(a, uint32(d)+48))
		*(*int32)(unsafe.Add(a, uint32(d)+20)) = bg
		p = d + 28
		goto f
	}
	bf = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(bf)
	p = S
	goto f
b:
	return
y:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bm = Fn9486(m, bl, T<<2)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = bm
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, _consts[133])) = bo
	goto z
A:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bq = Fn9486(m, bp, V*28)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bq
	W = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, _consts[125])) = W
	X = W
	goto B
C:
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	bu = Fn9486(m, bt, Y<<4)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = bu
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, _consts[127])) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	w = bx
	goto D
E:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	b = Z
G:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	switch aa - 42 {
	case 0:
		goto c
	case 1, 2, 4, 5, 35, 83, 110, 127, 156, 161, 166:
		goto H
	default:
	case 20, 69:
		goto I
	case 22:
		goto J
	case 36, 84:
		goto K
	case 65:
		goto L
	case 109:
		goto M
	case 120:
		goto N
	case 145, 146, 153:
		goto O
	case 211:
		goto P
	case 212, 213:
		goto Q
	}
a:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if a4 == 1 {
		goto R
	}
	if a4&6 == 0 {
		goto h
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = (c5+c6)<<4 + 48
h:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	if a5 == 1 {
		goto S
	}
	if a5&6 == 0 {
		goto i
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	da = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = (c9+da)<<4 + 48
i:
	db = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	if db&6 != 0 {
		goto T
	}
U:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+uint32(_consts[134]))))
	a7 = *(*int32)(unsafe.Add(a, _consts[135]))
	df = int32(*(*uint8)(unsafe.Add(a, uint32(a7+a6<<2)+2)))
	if df&128 == 0 {
		goto j
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	if uint32(a9) <= uint32(a8) {
		goto j
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(a9)
	*(*uint8)(unsafe.Add(a, uint32(b)+26)) = uint8(a8)
	dm = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = base.I64_rotl(dm, int64(32))
j:
	dg = *(*int32)(unsafe.Add(a, _consts[136]))
	ba = 2
	dh = *(*int32)(unsafe.Add(a, uint32(a7+de<<(uint(ba)%32))))
	di = Fn10905(m, dh, b)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, uint32(dg+di<<(uint(ba)%32))))
	*(*int32)(unsafe.Add(a, uint32(b))) = dj
	bb = b + 28
	if uint32(bb) < uint32(Z+w*28) {
		b = bb
		goto G
	}
	goto F
O:
	cO = *(*int32)(unsafe.Add(a, _consts[122]))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+124))
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	L = *(*int32)(unsafe.Add(a, uint32(cP+cQ<<4)))
	n = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if n == 0 {
		goto k
	}
	cR = *(*int32)(unsafe.Add(a, uint32(L)+8))
	aW = 1
	aX = cR << (uint(aW) % 32) & 8
	N = aX ^ 24
	o = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if n&aW != 0 {
		goto V
	}
	aY = o
	aZ = n
W:
	if n == 1 {
		goto k
	}
	i = aY
	a0 = aZ
X:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	if cV != 0 {
		goto Y
	}
Z:
	a1 = i + (0 - aX)
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(a1+32))))
	if cY != 0 {
		goto aa
	}
ab:
	a3 = a0 - 2
	if a3 != 0 {
		i = i + N + N
		a0 = a3
		goto X
	}
k:
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c1 + c2*28 - b
	goto a
I:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if cM&1 == 0 {
		goto a
	}
	cN = 161
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(cN)
	goto a
L:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if cJ&1 != 0 {
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	cL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cK + cL*28
	goto a
K:
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	cI = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cH + cI*28 - b
	goto a
M:
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	cD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	K = cC + cD*28
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(K-4))))
	if cE == 103 {
		goto ac
	}
	aV = -1
ad:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(K+aV))))
	if cF == 0 {
		goto ae
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	goto a
H:
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	cB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cA + cB*28
	goto a
c:
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	cz = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cy + cz*28
	goto a
P:
	bX = m.G0
	q = bX - 16
	m.G0 = q
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	h = bY + bZ<<4
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ar = base.I32_div_s(b-b0, int32(28))
	B = *(*int32)(unsafe.Add(a, _consts[137]))
	if B == 0 {
		goto l
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g = *(*int32)(unsafe.Add(a, uint32(h)))
	at = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if at == 0 {
		goto ag
	}
	C = at
ah:
	D = *(*int32)(unsafe.Add(a, uint32(B)+16))
	b3 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	au = *(*int32)(unsafe.Add(a, uint32(D+(b3|C)<<2)))
	if au == -1 {
		goto ai
	}
	E = au + D
	av = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if av == g {
		G = E
		goto m
	}
	r = E
	s = av
aj:
	b4 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if b4 != C {
		goto d
	}
	if s == 0 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(s)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aw != b5 {
		goto d
	}
	b6 = Fn27942(m, s+16, g+16, aw)
	a = m.M
	if b6 == 0 {
		G = r
		goto m
	}
d:
	ax = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if ax == -1 {
		goto ak
	}
	F = ax + D
	ay = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if ay != g {
		r = F
		s = ay
		goto aj
	}
	G = F
m:
	t = G
n:
	if t == 0 {
		goto l
	}
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if b7 == 0 {
		goto o
	}
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	b8 = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = b8 - 1
	*(*int32)(unsafe.Add(a, uint32(az))) = aA
	if aA != 0 {
		goto o
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn9438(m, b9)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto b
	}
o:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 1
	aB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(H)))
	if aB != aC {
		goto al
	}
	J = as
am:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if aH == 0 {
		v = J
		goto p
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	aI = aH
	k = cd
	l = J
an:
	aJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(ar) < uint32(aJ) {
		v = l
		goto p
	}
	aK = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if aK == 0 {
		u = l
		goto q
	}
	if uint32(aK-1) <= uint32(ar) {
		u = l
		goto q
	}
	aL = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(k+12)))
	u = l - (base.B2i32(uint32(aL) < uint32(aJ)) | base.B2i32(uint32(ce) < uint32(aL)))
q:
	aM = aI - 1
	if aM != 0 {
		aI = aM
		k = k + 16
		l = u
		goto an
	}
	v = u
p:
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = -1
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 42
	cf = *(*int32)(unsafe.Add(a, uint32(H)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cf
	if v != 0 {
		goto ao
	}
ap:
	m.G0 = q + 16
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if ct&128 == 0 {
		goto c
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	cv = base.I32_div_s(b-cu, int32(28))
	cw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn11626(m, l0, cv, cw)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto b
	}
	goto c
Q:
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e = *(*int32)(unsafe.Add(a, _consts[138]))
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j < 2 {
		z = x
		goto r
	}
	ad = (j - 1) & 7
	if ad != 0 {
		goto aq
	}
	al = j
	y = x
ar:
	if uint32(j-2) < 7 {
		z = y
		goto r
	}
	am = al + 8
	an = y
as:
	f = 20
	bK = *(*int32)(unsafe.Add(a, uint32(e+an*f)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(e+bK*f)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(e+bL*f)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(e+bM*f)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(e+bN*f)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(e+bO*f)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(e+bP*f)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(e+bQ*f)+12))
	ap = am - 8
	if 9 < ap {
		am = ap
		an = ao
		goto as
	}
	z = ao
r:
	if aa == 254 {
		goto at
	}
	aq = 4
au:
	A = *(*int32)(unsafe.Add(a, uint32(e+z*20+aq)))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if bR&128 != 0 {
		goto av
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	bV = 42
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(bV)
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bW + A*28
	goto a
N:
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	bI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(bH+bI<<4)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bJ + ac*28
	goto a
J:
	bB = *(*int32)(unsafe.Add(a, _consts[122]))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+124))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ab = bC + bD<<4
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+8)))
	if bE != 11 {
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = (bF + 7) & -8
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = bG + 16
	goto a
aq:
	ae = ad
	af = j
	ag = x
ax:
	ah = 1
	ai = af - ah
	aj = *(*int32)(unsafe.Add(a, uint32(e+ag*20)+12))
	ak = ae - ah
	if ak != 0 {
		ae = ak
		af = ai
		ag = aj
		goto ax
	}
	al = ai
	y = aj
	goto ar
at:
	aq = 8
	goto au
av:
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bT = base.I32_div_s(b-bS, int32(28))
	Fn11626(m, l0, bT, A)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto b
	}
	goto aw
ay:
	*(*int32)(unsafe.Add(a, _consts[122])) = l0
	cq = 1
	*(*uint8)(unsafe.Add(a, _consts[40])) = uint8(cq)
	cr = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, _consts[42])) = cr
	Fn11865(m, 64, 8895138, 0)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, _consts[122])) = l0
	cm = 1
	*(*uint8)(unsafe.Add(a, _consts[40])) = uint8(cm)
	cn = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, _consts[42])) = cn
	co = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(q))) = co
	Fn11865(m, 64, 9268210, q)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	b1 = Fn11765(m, g)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	C = b2
	goto ah
ai:
	t = 0
	goto n
ak:
	t = 0
	goto n
al:
	cb = *(*int32)(unsafe.Add(a, _consts[138]))
	I = aB
	aD = as
az:
	if I == -1 {
		goto ay
	}
	aE = cb + I*20
	cc = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = aD + (cc^-1)>>31
	aG = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	if aG != aC {
		I = aG
		aD = aF
		goto az
	}
	J = aF
	goto am
ao:
	c = b - 28
	aN = v
aA:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = -1
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(c+24))) = aO
	*(*int64)(unsafe.Add(a, uint32(c+8))) = -1
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+uint32(_consts[134]))))
	aQ = *(*int32)(unsafe.Add(a, _consts[135]))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+aP<<2)+2)))
	if ch&128 == aO {
		goto s
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if uint32(aS) <= uint32(aR) {
		goto s
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+25)) = uint8(aS)
	*(*uint8)(unsafe.Add(a, uint32(c)+26)) = uint8(aR)
	dl = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = base.I64_rotl(dl, int64(32))
s:
	ci = *(*int32)(unsafe.Add(a, _consts[136]))
	aT = 2
	cj = *(*int32)(unsafe.Add(a, uint32(aQ+cg<<(uint(aT)%32))))
	ck = Fn10905(m, cj, c)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(ci+ck<<(uint(aT)%32))))
	*(*int32)(unsafe.Add(a, uint32(c))) = cl
	aU = aN - 1
	if aU != 0 {
		c = c - 28
		aN = aU
		goto aA
	}
	goto ap
ac:
	aV = -29
	goto ad
ae:
	cG = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(cG)
	goto af
V:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if cS != 0 {
		goto aB
	}
aC:
	aY = o + N
	aZ = n - 1
	goto W
aB:
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	cU = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = cT + cU*28 - b
	goto aC
Y:
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	cX = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = cW + cX*28 - b
	goto Z
aa:
	a2 = a1 + 24
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	c0 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = cZ + c0*28 - b
	goto ab
R:
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c3 + c4<<4
	goto h
S:
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c7 + c8<<4
	goto i
T:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = (dc+dd)<<4 + 48
	goto U
}
func Fn12290(m *base.Module, l0 int32) int32 {
	a := m.M
	var bi, cz, i, K, ar, cA, cB, cC, bj, cD, cE, cF, cG, q, cH, bk int32
	var e, bl, L, N, as, O, bm, cI, cJ, cK, cL, cM, cN, t, cO, cP int32
	var cQ, cR, cS, f, d, j, cT, bn, P, cU, cV, bo, Q, l, bp, at int32
	var cW, cX, cY, cZ, c0, c, c1, bq, g, br, R, S, au, T, bs, c2 int32
	var c3, c4, c5, c6, c7, U, c8, c9, da, bt, h, bu, V, W, av, X int32
	var bv, db, dc, dd, de, df, dg, Y, Z, dh, di, b, dj, bw, aw, ax int32
	var bx, dk, by, aa, bz, dl, dm, dn, do, ay, bA, az, z, ab, aA, A int32
	var ac, aB, bB, aC, bC, p, u, bD, bE, dp, aD, bF, B, ad, bG, C int32
	var aE, dq, aF, bH, ae, aG, v, dr, ds, dt, af, D, aH, bI, bJ, E int32
	var w, ag, ah, bK, du, bL, aI, aJ, bM, dv, bN, ai, bO, aK, aL, bP int32
	var dw, bQ, aj, dx, bR, aM, aN, bS, dy, bT, ak, dz, al, bU, dA, dB int32
	var bV, aO, bW, aP, dC, dD, dE, aQ, dF, dG, bX, aR, bY, aS, dH, dI int32
	var dJ, am, dK, bZ, aT, b0, aU, aV, aW, b1, dL, b2, F, b3, aX, dM int32
	var b4, b5, b6, b7, aY, dN, aZ, dO, b8, an, b9, a0, a1, dP, ca, a2 int32
	var dQ, dR, dS, r, s, G, H, dT, dU, dV, dW, dX, dY, ao, a3, cb int32
	var dZ, cc, cd, k, a4, I, a5, a6, a7, a8, ce, d0, d1, d2, d3, d4 int32
	var ap, d5, cf, cg, x, a9, d6, d7, aq, d8, ba, ch, ci, cj, ck, d9 int32
	var cl, ea, bb, cm, eb, ec, ed, ee, ef, cn, bc, co, bd, cp, eg, eh int32
	var cq, cr, ei, n, o, cs, be, ej, ct, ek, bf, cu, cv, el, em, cw int32
	var en, eo, cx, bg, cy, bh, ep, eq, er, J, es, y int32
	_, _, _, _, _, _, _, _, _, _, _, _, _ = cF, cL, cR, cZ, c5, de, dD, dI, dW, d3, ed, eg, eq
	bi = 0
	cz = m.G0
	i = cz - 48
	m.G0 = i
	K = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ar = *(*int32)(unsafe.Add(a, uint32(K)+16))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if cA != 60 {
		y = bi
		goto e
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	bj = 1
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = ar + bj
	cD = *(*int32)(unsafe.Add(a, uint32(K)+32))
	*(*int32)(unsafe.Add(a, uint32(K)+32)) = cD + bj
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+1)))
	if cE == 0 {
		goto L
	}
M:
	q = Fn12252(m, l0)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if q != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 9320434
	J = 0
	Fn12326(m, l0, 1, 68, 3, J, J, J, J, 8580213, i)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	y = J
e:
	m.G0 = i + 48
	return y
L:
	cF = Fn12331(m, l0)
	a = m.M
	cG = m.ExcPending
	if cG == 0 {
		goto M
	}
a:
	return 0
N:
	bk = 0
O:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bl = *(*int32)(unsafe.Add(a, uint32(e)+16))
	L = bl
	N = bk
	as = bl
P:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if O == 32 {
		goto j
	}
	if 2 <= uint32((O-9)&255) {
		goto Q
	}
	if O != 10 {
		goto j
	}
	bm = 1
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = bm
	cI = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = cI + bm
R:
	cx = N + 1
	if cx < N {
		goto S
	}
	bg = cx
T:
	cy = 1
	bh = L + cy
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	if ep != 0 {
		L = bh
		N = bg
		as = as + cy
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bh
	eq = Fn12331(m, l0)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	bk = bg
	goto O
j:
	eo = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = eo + 1
	goto R
U:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = L
	if N < 5 {
		t = e
		goto k
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+52)))
	if cJ&64 != 0 {
		t = e
		goto k
	}
	cK = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if 249 < cK-as {
		t = e
		goto k
	}
	cL = Fn12331(m, l0)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	t = cN
k:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(t)+52)))
	if cO&64 != 0 {
		goto D
	}
	cP = *(*int32)(unsafe.Add(a, uint32(t)+20))
	cQ = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if 249 < cP-cQ {
		goto D
	}
	cR = Fn12331(m, l0)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
D:
	f = cC
	d = bi
	j = cB
l:
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bn = *(*int32)(unsafe.Add(a, uint32(cT)+16))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	switch P - 47 {
	case 0:
		goto V
	default:
	case 15:
		n = f
		o = d
		goto c
	}
	if uint32((P-9)&255) < 2 {
		goto m
	}
	if P == 13 {
		goto m
	}
	if uint32(P) < 32 {
		n = f
		o = d
		goto c
	}
m:
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if 1 < cV {
		n = f
		o = d
		goto c
	}
	bo = 0
	Q = m.G0
	l = Q + -64
	m.G0 = l
	bp = i + 44
	*(*int32)(unsafe.Add(a, uint32(bp))) = bo
	at = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(at)+52)))
	if cW&64 != 0 {
		goto E
	}
	cX = *(*int32)(unsafe.Add(a, uint32(at)+20))
	cY = *(*int32)(unsafe.Add(a, uint32(at)+16))
	if 249 < cX-cY {
		goto E
	}
	cZ = Fn12331(m, l0)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
E:
	c = Fn12252(m, l0)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	if c != 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 9320702
	am = 0
	Fn12326(m, l0, 1, 68, 3, am, am, am, am, 8580213, l)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
F:
	m.G0 = l - -64
	if c == 0 {
		n = f
		o = d
		goto c
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(i)+44))
	if bZ == 0 {
		r = f
		s = d
		G = j
		goto G
	}
	if d <= 0 {
		goto H
	}
	aT = f
	b0 = 0
X:
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if aU == c {
		goto Y
	}
	if aU == 0 {
		goto Z
	}
	if c == 0 {
		goto aa
	}
	aV = aU
	aW = c
ab:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if b1 != dL {
		goto ac
	}
	b2 = 1
	if b1 != 0 {
		aV = aV + b2
		aW = aW + b2
		goto ab
	}
	F = 1
g:
	if F == 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = c
	aX = 0
	Fn12326(m, l0, 1, 42, 3, c, aX, aX, aX, 9323669, i+32)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
ae:
	dR = *(*int32)(unsafe.Add(a, _consts[139]))
	m.T0[dR].(func(*base.Module, int32))(m, bZ)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	r = f
	s = d
	G = j
G:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(H)+52)))
	if dT&64 != 0 {
		ao = H
		goto I
	}
	dU = *(*int32)(unsafe.Add(a, uint32(H)+20))
	dV = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if 249 < dU-dV {
		ao = H
		goto I
	}
	dW = Fn12331(m, l0)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ao = dY
I:
	a3 = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	switch cb - 47 {
	case 0:
		goto af
	default:
	case 15:
		n = r
		o = s
		goto c
	}
ag:
	cc = 0
	cd = cb
	k = ao
	a4 = a3
ah:
	I = cc
	a5 = cd
	a6 = a4
	a7 = a4
ai:
	a8 = a5 & 255
	if a8 == 32 {
		goto n
	}
	if 2 <= uint32((a5-9)&255) {
		goto aj
	}
	if a8 != 10 {
		goto n
	}
	ce = 1
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = ce
	d0 = *(*int32)(unsafe.Add(a, uint32(k)+28))
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = d0 + ce
ak:
	cn = I + 1
	if cn < I {
		goto al
	}
	bc = cn
am:
	co = 1
	bd = a6 + co
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if cp != 0 {
		I = bc
		a5 = cp
		a6 = bd
		a7 = a7 + co
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = bd
	eg = Fn12331(m, l0)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+16))
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	cc = bc
	cd = ei
	k = cq
	a4 = cr
	goto ah
Q:
	if O != 13 {
		goto U
	}
	goto j
an:
	cs = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cs == 0 {
		goto o
	}
	be = *(*int32)(unsafe.Add(a, uint32(cs)+56))
	if be == 0 {
		goto o
	}
	ej = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if ej != 0 {
		goto o
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if o <= 0 {
		goto ao
	}
	m.T0[be].(func(*base.Module, int32, int32, int32))(m, ct, q, n)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
o:
	if n == 0 {
		y = q
		goto e
	}
	if o < 2 {
		y = q
		goto e
	}
	bf = n + 4
	cu = 1
ap:
	cv = *(*int32)(unsafe.Add(a, uint32(bf)))
	if cv != 0 {
		goto aq
	}
ar:
	cw = cu + 2
	if cw < o {
		bf = bf + 8
		cu = cw
		goto ap
	}
	y = q
	goto e
c:
	goto an
V:
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+1)))
	if cU != 62 {
		goto m
	}
	n = f
	o = d
	goto c
W:
	bq = bo
as:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	br = *(*int32)(unsafe.Add(a, uint32(g)+16))
	R = br
	S = bq
	au = br
at:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if T == 32 {
		goto p
	}
	if 2 <= uint32((T-9)&255) {
		goto au
	}
	if T != 10 {
		goto p
	}
	bs = 1
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = bs
	c2 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = c2 + bs
av:
	bX = S + 1
	if bX < S {
		goto aw
	}
	aR = bX
ax:
	bY = 1
	aS = R + bY
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if dH != 0 {
		R = aS
		S = aR
		au = au + bY
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aS
	dI = Fn12331(m, l0)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	bq = aR
	goto as
p:
	dG = *(*int32)(unsafe.Add(a, uint32(g)+32))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = dG + 1
	goto av
ay:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = R
	if S < 5 {
		U = g
		goto q
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+52)))
	if c3&64 != 0 {
		U = g
		goto q
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if 249 < c4-au {
		U = g
		goto q
	}
	c5 = Fn12331(m, l0)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	U = c7
q:
	c8 = *(*int32)(unsafe.Add(a, uint32(U)+16))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(c8))))
	if c9 == 61 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = c
	aQ = 0
	Fn12326(m, l0, 1, 41, 3, c, aQ, aQ, aQ, 9311123, Q+-16)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	goto F
au:
	if T != 13 {
		goto ay
	}
	goto p
az:
	Fn12334(m, l0)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	bt = 0
aA:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bu = *(*int32)(unsafe.Add(a, uint32(h)+16))
	V = bu
	W = bt
	av = bu
aB:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if X == 32 {
		goto r
	}
	if 2 <= uint32((X-9)&255) {
		goto aC
	}
	if X != 10 {
		goto r
	}
	bv = 1
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = bv
	db = *(*int32)(unsafe.Add(a, uint32(h)+28))
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = db + bv
aD:
	bV = W + 1
	if bV < W {
		goto aE
	}
	aO = bV
aF:
	bW = 1
	aP = V + bW
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if dC != 0 {
		V = aP
		W = aO
		av = av + bW
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aP
	dD = Fn12331(m, l0)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	bt = aO
	goto aA
r:
	dB = *(*int32)(unsafe.Add(a, uint32(h)+32))
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = dB + 1
	goto aD
aG:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = V
	if W < 5 {
		Y = h
		goto s
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(h)+52)))
	if dc&64 != 0 {
		Y = h
		goto s
	}
	dd = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if 249 < dd-av {
		Y = h
		goto s
	}
	de = Fn12331(m, l0)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Y = dg
s:
	if Y != 0 {
		goto aH
	}
	b = 0
aI:
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	if dj == 0 {
		goto t
	}
	bw = 8764586
	if c == bw {
		goto aJ
	}
	if c == 0 {
		goto aK
	}
	aw = c
	ax = bw
aL:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if bx != dk {
		goto aM
	}
	by = 1
	if bx != 0 {
		aw = aw + by
		ax = ax + by
		goto aL
	}
	aa = 1
u:
	if aa == 0 {
		goto t
	}
	if b == 0 {
		goto b
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch bz - 73 {
	case 0:
		goto aN
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto f
	case 15:
		goto aO
	default:
	}
	switch bz - 105 {
	case 0:
		goto aP
	default:
	case 15:
		goto aQ
	}
f:
	az = 0
aR:
	z = az + 1
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b+az))))
	if uint32((ab&223-65)&255) < 26 {
		az = z
		goto aR
	}
	aA = z - 1
	if 4 <= aA {
		goto aS
	}
	if aA < 2 {
		goto b
	}
	A = 1
	if ab == 0 {
		w = A
		goto d
	}
	if ab != 45 {
		goto b
	}
	ac = b + z
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if uint32((aB-48)&255) < 10 {
		goto aT
	}
	if uint32((aB&223-65)&255) <= 25 {
		goto aU
	}
	p = ac
	u = aB
aV:
	bD = p - b
	bE = bD - z
	switch bE - 2 {
	case 0:
		af = p
		D = u
		goto v
	default:
	case 2:
		C = p
		aE = u
		goto aW
	}
	if uint32(bE-5) < 4 {
		E = u
		goto w
	}
	if bD-3 != z {
		goto b
	}
	if u == 0 {
		w = A
		goto d
	}
	if u != 45 {
		goto b
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if uint32((dp-48)&255) < 10 {
		goto aX
	}
	aD = 0
aY:
	bF = 1
	B = aD + bF
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(aD+p+bF))))
	if uint32((ad&223-65)&255) < 26 {
		aD = B
		goto aY
	}
	bG = p + B
	if B == 3 {
		af = bG
		D = ad
		goto v
	}
	if uint32(B-6) < 4 {
		E = ad
		goto w
	}
	if B != 5 {
		goto b
	}
	C = bG
	aE = ad
aW:
	if aE == 0 {
		w = A
		goto d
	}
	if aE != 45 {
		goto b
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	if uint32((dq-48)&255) < 10 {
		goto aZ
	}
	aF = 0
a0:
	bH = 1
	ae = aF + bH
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF+C+bH))))
	if uint32((aG&223-65)&255) < 26 {
		aF = ae
		goto a0
	}
	if uint32(ae-6) < 4 {
		E = aG
		goto w
	}
	if ae != 3 {
		goto b
	}
	af = C + ae
	D = aG
v:
	if D == 0 {
		w = A
		goto d
	}
	if D != 45 {
		goto b
	}
	aH = A
a1:
	bI = aH + 1
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(af+aH))))
	if uint32((bJ&223-65)&255) < 26 {
		aH = bI
		goto a1
	}
	if uint32(bI-11) < 4294967292 {
		w = 0
		goto d
	}
	E = bJ
w:
	ag = base.B2i32(E == 0) | base.B2i32(E == 45)
x:
	if ag != 0 {
		goto t
	}
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = ah
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = b
	bK = 1
	Fn12326(m, l0, bK, 98, bK, b, ah, ah, ah, 9313262, Q+-32)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
t:
	bL = 8874195
	if c == bL {
		goto a2
	}
	if c == 0 {
		goto a3
	}
	aI = c
	aJ = bL
a4:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if bM != dv {
		goto a5
	}
	bN = 1
	if bM != 0 {
		aI = aI + bN
		aJ = aJ + bN
		goto a4
	}
	ai = 1
y:
	if ai == 0 {
		goto z
	}
	bO = 8472682
	if b == bO {
		goto a6
	}
	if b == 0 {
		goto a7
	}
	aK = b
	aL = bO
a8:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if bP != dw {
		goto a9
	}
	bQ = 1
	if bP != 0 {
		aK = aK + bQ
		aL = aL + bQ
		goto a8
	}
	aj = 1
A:
	if aj != 0 {
		goto ba
	}
	bR = 8775033
	if b == bR {
		goto bb
	}
	if b == 0 {
		goto bc
	}
	aM = b
	aN = bR
bd:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if bS != dy {
		goto be
	}
	bT = 1
	if bS != 0 {
		aM = aM + bT
		aN = aN + bT
		goto bd
	}
	ak = 1
B:
	if ak != 0 {
		goto bf
	}
	al = 0
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = al
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = b
	bU = 1
	Fn12326(m, l0, bU, 102, bU, b, al, al, al, 9323237, Q+-48)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
z:
	*(*int32)(unsafe.Add(a, uint32(bp))) = b
	goto F
aC:
	if X != 13 {
		goto aG
	}
	goto r
aH:
	Z = 0
	dh = Fn12267(m, l0, Z, Z, Z, Z)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	b = dh
	goto aI
aJ:
	aa = 1
	goto u
aK:
	aa = 0
	goto u
aM:
	aa = 0
	goto u
d:
	ag = w
	goto x
b:
	w = 0
	goto d
h:
	ay = b + 2
bg:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if uint32((bA&223-65)&255) < 26 {
		ay = ay + 1
		goto bg
	}
	ag = base.B2i32(bA == 0)
	goto x
aP:
	do = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if do != 45 {
		goto f
	}
	goto h
aO:
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if dn == 45 {
		goto h
	}
	goto f
aQ:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if dm != 45 {
		goto f
	}
	goto h
aN:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if dl != 45 {
		goto f
	}
	goto h
aS:
	ag = base.B2i32(ab == 0) & base.B2i32(uint32(aA) < 9)
	goto x
C:
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if 9 < uint32((dr-48)&255) {
		goto b
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	if 9 < uint32((ds-48)&255) {
		goto b
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(v)+3)))
	af = v + 3
	D = dt
	goto v
aT:
	v = ac
	goto C
aU:
	bB = ac
bh:
	aC = bB + 1
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if uint32((bC&223-65)&255) < 26 {
		bB = aC
		goto bh
	}
	p = aC
	u = bC
	goto aV
aX:
	v = p + 1
	goto C
aZ:
	v = C + 1
	goto C
a2:
	ai = 1
	goto y
a3:
	ai = 0
	goto y
a5:
	ai = 0
	goto y
a6:
	aj = 1
	goto A
a7:
	aj = 0
	goto A
a9:
	aj = 0
	goto A
ba:
	dx = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	*(*int32)(unsafe.Add(a, uint32(dx))) = 0
	goto z
bb:
	ak = 1
	goto B
bc:
	ak = 0
	goto B
be:
	ak = 0
	goto B
bf:
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	*(*int32)(unsafe.Add(a, uint32(dz))) = 1
	goto z
aE:
	aO = 2147483647
	goto aF
aw:
	aR = 2147483647
	goto ax
H:
	if j < d+4 {
		goto bi
	}
	an = f
	b9 = j
bj:
	a0 = 2
	a1 = an + d<<(uint(a0)%32)
	*(*int32)(unsafe.Add(a, uint32(a1))) = c
	dP = *(*int32)(unsafe.Add(a, uint32(i)+44))
	ca = d + a0
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(an+ca<<(uint(a0)%32)))) = a2
	*(*int32)(unsafe.Add(a, uint32(a1+4))) = dP
	*(*int32)(unsafe.Add(a, uint32(a1+12))) = a2
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = a2
	r = an
	s = ca
	G = b9
	goto G
Y:
	F = 1
	goto g
Z:
	F = 0
	goto g
aa:
	F = 0
	goto g
ac:
	F = 0
	goto g
ad:
	b3 = b0 + 2
	if b3 < d {
		aT = aT + 8
		b0 = b3
		goto X
	}
	goto H
J:
	Fn12324(m, l0)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	goto ae
bi:
	if j <= 0 {
		goto bk
	}
	if 99999999 < uint32(j) {
		goto J
	}
	b4 = 100000000
	b5 = 1
	b6 = int32(uint32(j+b5) >> (uint(b5) % 32))
	if uint32(b4-b6) < uint32(j) {
		goto bl
	}
	b7 = b6 + j
bm:
	aY = b7
bn:
	dN = *(*int32)(unsafe.Add(a, _consts[140]))
	aZ = m.T0[dN].(func(*base.Module, int32, int32) int32)(m, f, aY<<3)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	if aZ == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = aZ
	b8 = aY << 1
	*(*int32)(unsafe.Add(a, uint32(l0)+304)) = b8
	an = aZ
	b9 = b8
	goto bj
bk:
	aY = 11
	goto bn
bl:
	b7 = b4
	goto bm
af:
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+1)))
	if dZ == 62 {
		n = r
		o = s
		goto c
	}
	goto ag
n:
	ef = *(*int32)(unsafe.Add(a, uint32(k)+32))
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = ef + 1
	goto ak
bo:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = a6
	if 5 <= I {
		goto bp
	}
	if I != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 9313921
	ap = 0
	Fn12326(m, l0, 1, 65, 3, ap, ap, ap, ap, 8580213, i+16)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
i:
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+52))
	if cg&64 != 0 {
		goto bq
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	a9 = *(*int32)(unsafe.Add(a, uint32(x)))
	if a9 == 0 {
		goto K
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	d7 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	aq = d6 - d7
	if uint32(aq) < 81 {
		goto K
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(a9)+16))
	ba = Fn12136(m, d8, aq-80)
	a = m.M
	if ba != 0 {
		goto br
	}
	ck = aq
bs:
	d9 = *(*int32)(unsafe.Add(a, uint32(a9)+16))
	Fn12148(m, d9, x, ck)
	a = m.M
K:
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ea = *(*int32)(unsafe.Add(a, uint32(cl)+52))
	bb = cl
	cm = ea
bt:
	if cm&64 != 0 {
		f = r
		d = s
		j = G
		goto l
	}
	eb = *(*int32)(unsafe.Add(a, uint32(bb)+20))
	ec = *(*int32)(unsafe.Add(a, uint32(bb)+16))
	if 249 < eb-ec {
		f = r
		d = s
		j = G
		goto l
	}
	ed = Fn12331(m, l0)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	f = r
	d = s
	j = G
	goto l
aj:
	if a8 != 13 {
		goto bo
	}
	goto n
bp:
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+52)))
	if d1&64 != 0 {
		goto i
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if 249 < d2-a7 {
		goto i
	}
	d3 = Fn12331(m, l0)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	goto i
bq:
	bb = cf
	cm = cg
	goto bt
br:
	ch = *(*int32)(unsafe.Add(a, uint32(x)+36))
	ci = ch + ba
	if uint32(ci) < uint32(ch) {
		goto bu
	}
	cj = ci
bv:
	*(*int32)(unsafe.Add(a, uint32(x)+36)) = cj
	ck = aq - ba
	goto bs
bu:
	cj = -1
	goto bv
al:
	bc = 2147483647
	goto am
ao:
	m.T0[be].(func(*base.Module, int32, int32, int32))(m, ct, q, 0)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	y = q
	goto e
aq:
	el = *(*int32)(unsafe.Add(a, _consts[139]))
	m.T0[el].(func(*base.Module, int32))(m, cv)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	goto ar
S:
	bg = 2147483647
	goto T
}
func Fn12296(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, e, b, bC, O, ak, P, bD, bE, s, bF, bG, bH, bI, k, bJ int32
	var bK, bL, bM, Q, bN, bO, bP, R, al, am, an, c, bQ, ao, bR, ap int32
	var S, bS, bT, T, bU, bV, bW, aq, U, ar, as, bX, at, V, bY, bZ int32
	var W, b0, b1, b2, au, X, av, aw, b3, b4, Y, b5, b6, b7, b8, b9 int32
	var f, t, ax, ay, az, Z, aA, aB, aC, aD, l, ca, i, cb, cc, aa int32
	var cd, ce, cf, cg, g, j, ch, ci, aE, cj, ck, cl, cm, u, cn, aF int32
	var co, cp, cq, aG, cr, cs, ct, v, aH, aI, aJ, cu, aK, w, aL, aM int32
	var ab, aN, aO, ac, aP, aQ, aR, x, cv, aS, y, ad, aT, cw, aU, aV int32
	var z, aW, ae, aX, n, aY, aZ, o, a0, a1, cx, A, B, cy, a2, C int32
	var a3, a4, af, a5, a6, cz, cA, D, cB, cC, cD, cE, cF, a7, cG, cH int32
	var cI, cJ, cK, cL, p, cM, E, a8, a9, ba, cN, bb, F, bc, bd, be int32
	var cO, bf, G, bg, bh, ag, bi, bj, bk, bl, bm, H, cP, bn, I, ah int32
	var bo, cQ, bp, bq, J, br, ai, bs, q, bt, bu, r, bv, bw, cR, K int32
	var L, cS, bx, N, by, bz, aj, bA, bB, cT, d int32
	_, _, _, _ = cl, cy, cI, cS
	h = 0
	e = m.G0
	b = e + -64
	m.G0 = b
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	O = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if bC&524288 != 0 {
		goto j
	}
	ak = 256
k:
	if ak < O {
		goto l
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if bE != 0 {
		goto m
	}
n:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if k == 0 {
		goto o
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	ao = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if ao == -2 {
		goto p
	}
	if k < c {
		goto q
	}
	if c <= 0 {
		goto r
	}
	if 536870911 < uint32(c) {
		goto g
	}
	at = 1
	V = int32(uint32(c+at)>>(uint(at)%32)) + c
s:
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	bZ = *(*int32)(unsafe.Add(a, _consts[140]))
	W = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, bY, V<<2)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if W == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = V
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = W
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	au = b2
	X = W
u:
	av = 2
	*(*int32)(unsafe.Add(a, uint32(X+au<<(uint(av)%32)))) = ao
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = aw + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = X + aw<<(uint(av)%32)
d:
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Y = *(*int32)(unsafe.Add(a, uint32(b4)+28))
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	if b5 != 0 {
		goto v
	}
	b8 = Fn12290(m, l0)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	f = b8
w:
	if f == 0 {
		goto x
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	l = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn12298(m, l0, f, aC, aD, Y, l)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if cb == 0 {
		goto e
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if cc == 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aa == 0 {
		goto e
	}
	if i == 0 {
		goto e
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if i != cd {
		goto e
	}
	ce = Fn12577(m, l0+108, aa)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = ce & cg
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	j = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	switch ch - 47 {
	case 0:
		goto y
	default:
	case 15:
		goto z
	}
A:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	Fn12326(m, l0, 1, 73, 3, f, p, p, Y, 9325201, e+-48)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if 0 < E {
		goto B
	}
C:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if 0 < F {
		goto D
	}
E:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if 0 < G {
		goto F
	}
G:
	if l <= 0 {
		goto f
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	bl = bk - l
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	cP = *(*int32)(unsafe.Add(a, uint32(H)))
	bn = bk
H:
	I = bn - 1
	ah = cP + I*20
	bo = *(*int32)(unsafe.Add(a, uint32(bm+I<<3)))
	if bo == 0 {
		goto I
	}
	bp = *(*int32)(unsafe.Add(a, uint32(H)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	J = *(*int32)(unsafe.Add(a, uint32(H)+4))
	br = bq & (J - 1)
	ai = bp + br<<3
	bs = *(*int32)(unsafe.Add(a, uint32(ai)))
	if bs == 0 {
		goto J
	}
	q = ai
	bt = br
	bu = bs
	r = 0
K:
	bv = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if bv == 2147483647 {
		goto L
	}
	if bu != bq {
		K = r
		goto h
	}
	cR = *(*int32)(unsafe.Add(a, uint32(bm+bv<<3)))
	if cR == bo {
		bB = q
		goto M
	}
	K = r
h:
	L = bt + 1
	cS = base.B2i32(L == J)
	if L == J {
		goto N
	}
	bx = L
O:
	if L == J {
		goto P
	}
	N = q + 8
Q:
	by = *(*int32)(unsafe.Add(a, uint32(N)))
	if by != 0 {
		q = N
		bt = bx
		bu = by
		r = K
		goto K
	}
	bz = N
	aj = K
R:
	if aj != 0 {
		goto S
	}
	bA = bz
T:
	bB = bA
M:
	cT = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = cT
U:
	if bl < I {
		bn = I
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+328)) = bl
f:
	d = -1
b:
	m.G0 = b - -64
	return d
j:
	ak = 2048
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	P = 0
	Fn12326(m, l0, 1, 114, 3, P, P, P, O, 9314837, b)
	a = m.M
	bD = m.ExcPending
	if bD == 0 {
		goto f
	}
a:
	return 0
m:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bF = *(*int32)(unsafe.Add(a, uint32(s)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(s)+36))
	bH = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bG + bH - bI
	goto n
o:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	if 0 < bJ {
		goto V
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	bM = *(*int32)(unsafe.Add(a, _consts[140]))
	Q = m.T0[bM].(func(*base.Module, int32, int32) int32)(m, bL, 40)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if Q == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = 10
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = Q
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	R = Q
	al = bP
X:
	am = 2
	*(*int32)(unsafe.Add(a, uint32(al<<(uint(am)%32)+R))) = -1
	an = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = an + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = R + an<<(uint(am)%32)
	goto d
V:
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	R = bK
	al = 0
	goto X
W:
	Fn12324(m, l0)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto d
g:
	Fn12324(m, l0)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto d
p:
	if k < c {
		goto Y
	}
	if c <= 0 {
		goto Z
	}
	if 536870911 < uint32(c) {
		goto g
	}
	ap = 1
	S = int32(uint32(c+ap)>>(uint(ap)%32)) + c
aa:
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	bT = *(*int32)(unsafe.Add(a, _consts[140]))
	T = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, bS, S<<2)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if T == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = S
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = T
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	aq = bW
	U = T
ac:
	ar = 2
	*(*int32)(unsafe.Add(a, uint32(U+aq<<(uint(ar)%32)))) = -1
	as = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = as + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = U + as<<(uint(ar)%32)
	goto d
Y:
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	aq = k
	U = bR
	goto ac
Z:
	S = 10
	goto aa
ab:
	Fn12324(m, l0)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto d
q:
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	au = k
	X = bX
	goto u
r:
	V = 10
	goto s
t:
	Fn12324(m, l0)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto d
v:
	b6 = Fn12297(m, l0, e+-4, e+-8, e+-32)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	f = b6
	goto w
x:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if t <= 0 {
		goto f
	}
	ax = -1
	ay = 1
	az = t - ay
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = az
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	aA = 2
	*(*int32)(unsafe.Add(a, uint32(Z+az<<(uint(aA)%32)))) = ax
	if t == ay {
		goto ad
	}
	aB = Z + t<<(uint(aA)%32) - 8
ae:
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = aB
	d = ax
	goto b
ad:
	aB = Z
	goto ae
z:
	a7 = 1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = j + a7
	cG = *(*int32)(unsafe.Add(a, uint32(g)+32))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = cG + a7
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if cH == 0 {
		goto af
	}
ag:
	if i == 0 {
		d = h
		goto b
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if cK == 0 {
		d = h
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	Fn12359(m, l0, e+-28)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	d = h
	goto b
y:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if ci != 62 {
		goto A
	}
	aE = 2
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = j + aE
	cj = *(*int32)(unsafe.Add(a, uint32(g)+32))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = cj + aE
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if ck == 0 {
		goto ah
	}
ai:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	if cn != 0 {
		goto aj
	}
	if u == 0 {
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(u)+60))
	if aG == 0 {
		goto c
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if cr != 0 {
		goto c
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.T0[aG].(func(*base.Module, int32, int32))(m, cs, f)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
c:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if 0 < v {
		goto ak
	}
al:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if 0 < w {
		goto am
	}
an:
	ac = 1
	if 0 < l {
		goto ao
	}
ap:
	if i == 0 {
		d = ac
		goto b
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if cA == 0 {
		d = ac
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	D = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cB = *(*int32)(unsafe.Add(a, uint32(D)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(D)+36))
	cD = *(*int32)(unsafe.Add(a, uint32(D)+16))
	cE = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cC + cD - cE
	Fn12359(m, l0, e+-28)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	d = ac
	goto b
ah:
	cl = Fn12331(m, l0)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto ai
aj:
	if u == 0 {
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(u)+120))
	if aF == 0 {
		goto c
	}
	co = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if co != 0 {
		goto c
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.T0[aF].(func(*base.Module, int32, int32, int32, int32))(m, cp, f, aC, aD)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto c
ak:
	aH = 1
	aI = v - aH
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	if v != aH {
		goto aq
	}
	aK = 0
ar:
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = aK
	*(*int32)(unsafe.Add(a, uint32(aJ+aI<<2))) = 0
	goto al
aq:
	cu = *(*int32)(unsafe.Add(a, uint32(aJ+v<<2-8)))
	aK = cu
	goto ar
am:
	aL = 1
	aM = w - aL
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = aM
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	aN = 2
	*(*int32)(unsafe.Add(a, uint32(ab+aM<<(uint(aN)%32)))) = -1
	if w == aL {
		goto as
	}
	aO = ab + w<<(uint(aN)%32) - 8
at:
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = aO
	goto an
as:
	aO = ab
	goto at
ao:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	aQ = aP - l
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	cv = *(*int32)(unsafe.Add(a, uint32(x)))
	aS = aP
au:
	y = aS - 1
	ad = cv + y*20
	aT = *(*int32)(unsafe.Add(a, uint32(aR+y<<3)))
	if aT == 0 {
		goto av
	}
	aU = *(*int32)(unsafe.Add(a, uint32(x)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	z = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aW = aV & (z - 1)
	ae = aU + aW<<3
	aX = *(*int32)(unsafe.Add(a, uint32(ae)))
	if aX == 0 {
		goto aw
	}
	n = ae
	aY = aW
	aZ = aX
	o = 0
ax:
	a0 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if a0 == 2147483647 {
		goto ay
	}
	if aZ != aV {
		A = o
		goto i
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aR+a0<<3)))
	if cx == aT {
		a6 = n
		goto az
	}
	A = o
i:
	B = aY + 1
	cy = base.B2i32(B == z)
	if B == z {
		goto aA
	}
	a2 = B
aB:
	if B == z {
		goto aC
	}
	C = n + 8
aD:
	a3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if a3 != 0 {
		n = C
		aY = a2
		aZ = a3
		o = A
		goto ax
	}
	a4 = C
	af = A
aE:
	if af != 0 {
		goto aF
	}
	a5 = a4
aG:
	a6 = a5
az:
	cz = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = cz
aH:
	if aQ < y {
		aS = y
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+328)) = aQ
	goto ap
av:
	cw = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = cw
	goto aH
aw:
	a4 = ae
	af = 0
	goto aE
ay:
	if o != 0 {
		goto aI
	}
	a1 = n
aJ:
	A = a1
	goto i
aI:
	a1 = o
	goto aJ
aA:
	a2 = 0
	goto aB
aC:
	C = aU
	goto aD
aF:
	a5 = af
	goto aG
af:
	cI = Fn12331(m, l0)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto ag
B:
	a8 = 1
	a9 = E - a8
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if E != a8 {
		goto aK
	}
	bb = p
aL:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = bb
	*(*int32)(unsafe.Add(a, uint32(ba+a9<<2))) = 0
	goto C
aK:
	cN = *(*int32)(unsafe.Add(a, uint32(ba+E<<2-8)))
	bb = cN
	goto aL
D:
	bc = 1
	bd = F - bc
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	if F != bc {
		goto aM
	}
	bf = p
aN:
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = bf
	*(*int32)(unsafe.Add(a, uint32(be+bd<<2))) = 0
	goto E
aM:
	cO = *(*int32)(unsafe.Add(a, uint32(be+F<<2-8)))
	bf = cO
	goto aN
F:
	bg = 1
	bh = G - bg
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = bh
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	bi = 2
	*(*int32)(unsafe.Add(a, uint32(ag+bh<<(uint(bi)%32)))) = -1
	if G == bg {
		goto aO
	}
	bj = ag + G<<(uint(bi)%32) - 8
aP:
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = bj
	goto G
aO:
	bj = ag
	goto aP
I:
	cQ = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = cQ
	goto U
J:
	bz = ai
	aj = 0
	goto R
L:
	if r != 0 {
		goto aQ
	}
	bw = q
aR:
	K = bw
	goto h
aQ:
	bw = r
	goto aR
N:
	bx = 0
	goto O
P:
	N = bp
	goto Q
S:
	bA = aj
	goto T
}
func Fn12855(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var al, aK, aL, b, f, am, aM, aN, aO, y, h, j, aP, aQ, aR, aS int32
	var aT, aU, r, C, D, E, aV, aW, aX, aY, aZ, a0, s, F, G, H int32
	var a1, an, i, k, a2, a3, a4, a5, a6, a7, t, I, J, K, a8, a9 int32
	var ba, bb, bc, bd, u, L, N, O, be, ao, bf, ap, aq, ar, as, P int32
	var bg, l, o, Q, at, R, S, au, T, av, U, V, bh, bi, bj, bk int32
	var bl, z, aw, bm, n, ax, ay, p, W, az, X, Y, aA, Z, aB, aa int32
	var bn, bo, A, aC, q, bp, bq, br, aD, bs, aE, aF, aG, e, bt, aH int32
	var bu, bv, bw, bx, by, bz, v, ab, ac, ad, bA, ae, bB, bC, bD, bE int32
	var bF, w, af, ag, ah, bG, bH, bI, B, g, aI, bJ, bK, bL, bM, bN int32
	var x, ai, aj, ak, bO, bP, c, d, aJ, bQ int32
	al = 0
	aK = m.G0
	m.G0 = aK - 32
	aL = m.G0
	if aL < al {
		goto r
	}
	if l1 != 0 {
		goto s
	}
b:
	bQ = m.G0
	m.G0 = bQ + 32
	return
r:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto b
s:
	b = l1
	f = al
t:
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	switch am {
	case 0:
		goto u
	case 1:
		goto v
	default:
	case 11, 13:
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	ao = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ao != 0 {
		goto x
	}
	ap = am
y:
	if ap == 7 {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aq == 0 {
		goto h
	}
	Fn12855(m, l0, aq, b)
	a = m.M
h:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ar != 0 {
		goto z
	}
A:
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	if as != 4 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if P == 0 {
		goto B
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	l = P
C:
	if bg != 0 {
		goto D
	}
	o = l
i:
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	at = 10
	if uint32(at) <= uint32(Q-at) {
		goto E
	}
	R = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if R == 0 {
		goto d
	}
	S = R
F:
	*(*int32)(unsafe.Add(a, uint32(S)+28)) = o
	au = *(*int32)(unsafe.Add(a, uint32(S)+32))
	if au != 0 {
		S = au
		goto F
	}
	o = R
	goto i
a:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if aJ != 0 {
		b = aJ
		f = d
		goto t
	}
	goto b
c:
	if as&-2 != 18 {
		e = b
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if q == 0 {
		goto G
	}
	bp = *(*int32)(unsafe.Add(a, uint32(q)+32))
	if bp != 0 {
		e = b
		goto e
	}
	if l2|f == 0 {
		B = b
		goto j
	}
	if f == 0 {
		goto H
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = bs
	aE = q
	aF = f
	aG = q
I:
	*(*int32)(unsafe.Add(a, uint32(aF)+32)) = aE
	e = aG
e:
	bt = *(*int32)(unsafe.Add(a, uint32(e)))
	switch bt {
	case 0:
		g = e
		goto k
	case 1:
		goto J
	case 2:
		goto K
	default:
		c = e
		d = e
		goto a
	}
l:
	aw = *(*int32)(unsafe.Add(a, uint32(z)+32))
	if aw == 0 {
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	n = aw
	ax = z
	ay = z + 32
L:
	if bm != 0 {
		goto m
	}
	p = n
n:
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	az = 10
	if uint32(az) <= uint32(W-az) {
		goto M
	}
	X = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if X == 0 {
		goto f
	}
	Y = X
N:
	*(*int32)(unsafe.Add(a, uint32(Y)+28)) = p
	aA = *(*int32)(unsafe.Add(a, uint32(Y)+32))
	if aA != 0 {
		Y = aA
		goto N
	}
	p = X
	goto n
O:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = bl
	c = b
	d = r
	goto a
P:
	bk = *(*int32)(unsafe.Add(a, uint32(h)+32))
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = bk
	c = b
	d = s
	goto a
Q:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = bj
	c = b
	d = t
	goto a
R:
	bi = *(*int32)(unsafe.Add(a, uint32(i)+32))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = bi
	c = b
	d = u
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	if l2 == 0 {
		goto S
	}
	an = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(an-15) < 2 {
		goto T
	}
	switch an - 10 {
	case 0:
		goto U
	default:
		c = b
		d = b
		goto a
	case 8, 9:
		goto V
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	if l2 == 0 {
		goto W
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 19 < uint32(y) {
		goto X
	}
	if y != 10 {
		goto Y
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if h == 0 {
		goto Z
	}
	j = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if j == 0 {
		goto aa
	}
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	if aP == 17 {
		goto ab
	}
	c = b
	d = b
	goto a
w:
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(b)+48)))
	if aM != 65533 {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b
		aN = 65533
		*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(aN)
		aO = *(*int32)(unsafe.Add(a, uint32(b)+24))
		Fn12855(m, l0, aO, b)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		c = b
		d = f
		goto a
	}
	c = b
	d = f
	goto a
W:
	c = b
	d = b
	goto a
X:
	c = b
	d = b
	goto a
ab:
	if f != 0 {
		goto ac
	}
	aX = *(*int32)(unsafe.Add(a, uint32(j)+36))
	if h == aX {
		goto ad
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+40))
	if h == aZ {
		goto ae
	}
	s = 0
	F = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if F == s {
		c = b
		d = s
		goto a
	}
	if h == F {
		goto P
	}
	G = F
af:
	H = *(*int32)(unsafe.Add(a, uint32(G)+32))
	if H == 0 {
		c = b
		d = s
		goto a
	}
	if h != H {
		G = H
		goto af
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	*(*int32)(unsafe.Add(a, uint32(G)+32)) = a1
	c = b
	d = s
	goto a
ag:
	if f != 0 {
		goto ah
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if b == aR {
		goto ai
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	if b == aT {
		goto aj
	}
	r = 0
	C = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if C == r {
		c = b
		d = r
		goto a
	}
	if b == C {
		goto O
	}
	D = C
ak:
	E = *(*int32)(unsafe.Add(a, uint32(D)+32))
	if E == 0 {
		c = b
		d = r
		goto a
	}
	if b != E {
		D = E
		goto ak
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(D)+32)) = aV
	c = b
	d = r
	goto a
Y:
	if y == 17 {
		goto ag
	}
	if int32(1)<<(uint(y)%32)&885504 == 0 {
		c = b
		d = b
		goto a
	}
	goto g
Z:
	c = b
	d = b
	goto a
aa:
	c = b
	d = b
	goto a
ah:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aQ
	c = b
	d = f
	goto a
ai:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = aS
	c = b
	d = 0
	goto a
aj:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = aU
	c = b
	d = 0
	goto a
ac:
	aW = *(*int32)(unsafe.Add(a, uint32(h)+32))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aW
	c = b
	d = f
	goto a
ad:
	aY = *(*int32)(unsafe.Add(a, uint32(h)+32))
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = aY
	c = b
	d = 0
	goto a
ae:
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = a0
	c = b
	d = 0
	goto a
S:
	c = b
	d = b
	goto a
T:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto b
al:
	if f != 0 {
		goto am
	}
	ba = *(*int32)(unsafe.Add(a, uint32(k)+36))
	if i == ba {
		goto an
	}
	bc = *(*int32)(unsafe.Add(a, uint32(k)+40))
	if i == bc {
		goto ao
	}
	u = 0
	L = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if L == u {
		c = b
		d = u
		goto a
	}
	if i == L {
		goto R
	}
	N = L
ap:
	O = *(*int32)(unsafe.Add(a, uint32(N)+32))
	if O == 0 {
		c = b
		d = u
		goto a
	}
	if i != O {
		N = O
		goto ap
	}
	be = *(*int32)(unsafe.Add(a, uint32(i)+32))
	*(*int32)(unsafe.Add(a, uint32(N)+32)) = be
	c = b
	d = u
	goto a
V:
	if f != 0 {
		goto aq
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if b == a4 {
		goto ar
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	if b == a6 {
		goto as
	}
	t = 0
	I = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if I == t {
		c = b
		d = t
		goto a
	}
	if b == I {
		goto Q
	}
	J = I
at:
	K = *(*int32)(unsafe.Add(a, uint32(J)+32))
	if K == 0 {
		c = b
		d = t
		goto a
	}
	if b != K {
		J = K
		goto at
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(J)+32)) = a8
	c = b
	d = t
	goto a
U:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if i == 0 {
		goto au
	}
	k = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if k == 0 {
		goto av
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if a2&-2 == 18 {
		goto al
	}
	c = b
	d = b
	goto a
au:
	c = b
	d = b
	goto a
av:
	c = b
	d = b
	goto a
aq:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = a3
	c = b
	d = f
	goto a
ar:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = a5
	c = b
	d = 0
	goto a
as:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = a7
	c = b
	d = 0
	goto a
am:
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+32))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = a9
	c = b
	d = f
	goto a
an:
	bb = *(*int32)(unsafe.Add(a, uint32(i)+32))
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = bb
	c = b
	d = 0
	goto a
ao:
	bd = *(*int32)(unsafe.Add(a, uint32(i)+32))
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = bd
	c = b
	d = 0
	goto a
x:
	Fn12855(m, l0, ao, b)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(b)))
	ap = bf
	goto y
z:
	Fn12855(m, l0, ar, b)
	a = m.M
	goto A
B:
	c = b
	d = b
	goto a
D:
	z = P
	goto l
aw:
	V = *(*int32)(unsafe.Add(a, uint32(l)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = V
	bh = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = bh
	if V != 0 {
		l = V
		goto C
	}
	goto c
d:
	if o == l {
		goto o
	}
	T = o
ax:
	av = *(*int32)(unsafe.Add(a, uint32(T)+32))
	if av != 0 {
		o = av
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(T)+28))
	if U == 0 {
		goto o
	}
	if U != l {
		T = U
		goto ax
	}
o:
	goto aw
E:
	if 8 < uint32(Q) {
		goto d
	}
	if int32(1)<<(uint(Q)%32)&505 != 0 {
		z = l
		goto l
	}
	goto d
p:
	aC = *(*int32)(unsafe.Add(a, uint32(A)+32))
	if aC != 0 {
		n = aC
		ax = A
		ay = A + 32
		goto L
	}
	goto c
m:
	A = n
	goto p
ay:
	bn = *(*int32)(unsafe.Add(a, uint32(n)+32))
	*(*int32)(unsafe.Add(a, uint32(ay))) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = bo
	A = ax
	goto p
f:
	if p == n {
		goto q
	}
	Z = p
az:
	aB = *(*int32)(unsafe.Add(a, uint32(Z)+32))
	if aB != 0 {
		p = aB
		goto n
	}
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	if aa == 0 {
		goto q
	}
	if aa != n {
		Z = aa
		goto az
	}
q:
	goto ay
M:
	if 8 < uint32(W) {
		goto f
	}
	if int32(1)<<(uint(W)%32)&505 != 0 {
		goto m
	}
	goto f
k:
	if l2 == 0 {
		goto aA
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(aI-15) < 2 {
		goto aB
	}
	if 2 < uint32(aI-17) {
		goto aC
	}
	if f != 0 {
		goto aD
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if g == bK {
		goto aE
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	if g == bM {
		goto aF
	}
	x = 0
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if ai == x {
		c = g
		d = x
		goto a
	}
	if g != ai {
		goto aG
	}
	bP = *(*int32)(unsafe.Add(a, uint32(g)+32))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = bP
	c = g
	d = x
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(B))) = -1
	c = B
	d = B
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	g = b
	goto k
H:
	bq = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if bq == q {
		e = b
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = q
	br = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aE = br
	aF = aD
	aG = aD
	goto I
aH:
	bI = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = bI
	c = e
	d = w
	goto a
aI:
	bH = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = bH
	c = e
	d = v
	goto a
J:
	if l2 == 0 {
		goto aJ
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 19 < uint32(ae) {
		goto aK
	}
	if ae != 17 {
		goto aL
	}
	if f != 0 {
		goto aM
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if e == bC {
		goto aN
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	if e == bE {
		goto aO
	}
	w = 0
	af = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if af == w {
		c = e
		d = w
		goto a
	}
	if e == af {
		goto aH
	}
	ag = af
aP:
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+32))
	if ah == 0 {
		c = e
		d = w
		goto a
	}
	if e != ah {
		ag = ah
		goto aP
	}
	bG = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(ag)+32)) = bG
	c = e
	d = w
	goto a
K:
	aH = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if aH == 0 {
		goto aQ
	}
	bu = *(*int32)(unsafe.Add(a, uint32(aH)))
	if bu != 1 {
		goto aR
	}
	if f != 0 {
		goto aS
	}
	if l2 == 0 {
		B = e
		goto j
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if e == bw {
		goto aT
	}
	by = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	if e == by {
		goto aU
	}
	v = 0
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if ab == v {
		c = e
		d = v
		goto a
	}
	if e == ab {
		goto aI
	}
	ac = ab
aV:
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+32))
	if ad == 0 {
		c = e
		d = v
		goto a
	}
	if e != ad {
		ac = ad
		goto aV
	}
	bA = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(ac)+32)) = bA
	c = e
	d = v
	goto a
aQ:
	c = e
	d = e
	goto a
aR:
	c = e
	d = e
	goto a
aS:
	bv = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = bv
	c = e
	d = f
	goto a
aT:
	bx = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = bx
	c = e
	d = 0
	goto a
aU:
	bz = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = bz
	c = e
	d = 0
	goto a
aJ:
	c = e
	d = e
	goto a
aK:
	c = e
	d = e
	goto a
aL:
	if int32(1)<<(uint(ae)%32)&885504 != 0 {
		goto g
	}
	c = e
	d = e
	goto a
aM:
	bB = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = bB
	c = e
	d = f
	goto a
aN:
	bD = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = bD
	c = e
	d = 0
	goto a
aO:
	bF = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = bF
	c = e
	d = 0
	goto a
aA:
	c = g
	d = g
	goto a
aB:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto b
aC:
	c = g
	d = g
	goto a
aD:
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+32))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = bJ
	c = g
	d = f
	goto a
aE:
	bL = *(*int32)(unsafe.Add(a, uint32(g)+32))
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = bL
	c = g
	d = 0
	goto a
aF:
	bN = *(*int32)(unsafe.Add(a, uint32(g)+32))
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = bN
	c = g
	d = 0
	goto a
aG:
	aj = ai
aW:
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+32))
	if ak == 0 {
		c = g
		d = x
		goto a
	}
	if g != ak {
		aj = ak
		goto aW
	}
	bO = *(*int32)(unsafe.Add(a, uint32(g)+32))
	*(*int32)(unsafe.Add(a, uint32(aj)+32)) = bO
	c = g
	d = x
	goto a
}
func Fn17930(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var dd, b, de, P, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq int32
	var dr, ds, y, d, z, c, aZ, a0, r, e, Q, R, S, T, s, g int32
	var t, A, U, h, a1, a2, dt, du, V, B, W, X, Y, Z, aa, dv int32
	var a3, a4, dw, a5, dx, a6, dy, a7, a8, C, ab, ac, a9, ba, dz, ad int32
	var ae, bb, bc, bd, dA, be, bf, af, bg, bh, bi, bj, ag, bk, bl, dB int32
	var bm, ah, bn, bo, dC, bp, ai, bq, br, bs, dD, bt, bu, aj, ak, al int32
	var u, i, v, D, am, j, bv, bw, dE, dF, an, E, ao, ap, aq, bx int32
	var by, ar, as, dG, bz, bA, dH, bB, dI, bC, dJ, bD, bE, bF, n, at int32
	var bG, au, bH, bI, bJ, bK, bL, bM, bN, bO, av, bP, bQ, dK, dL, bR int32
	var bS, aw, bT, bU, bV, bW, ax, bX, bY, dM, ay, az, aA, aB, o, aC int32
	var bZ, b0, dN, b1, b2, b3, b4, b5, b6, b7, b8, b9, aD, ca, cb, dO int32
	var cc, dP, dQ, cd, ce, aE, cf, cg, ch, ci, aF, cj, ck, dR, w, cl int32
	var cm, x, aG, aH, cn, dS, F, co, cp, cq, cr, cs, ct, cu, aI, cv int32
	var cw, dT, cx, aJ, cy, cz, dU, aK, cA, G, cB, dV, cC, cD, aL, cE int32
	var cF, dW, H, aM, dX, cG, dY, cH, aN, cI, cJ, dZ, cK, cL, d0, d1 int32
	var cM, aO, cN, cO, d2, cP, aP, cQ, cR, cS, cT, I, cU, d3, cV, aQ int32
	var aR, f, d4, aS, cW, d5, d6, cX, d7, d8, cY, d9, ea, eb, ec, cZ int32
	var ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, p int32
	var J, K, c0, c1, es, c2, et, c3, eu, ev, aT, aU, aV, c4, ew, ex int32
	var c5, c6, q, L, N, O, c7, ey, ez, c8, eA, c9, eB, eC, eD, da int32
	var aW, eE int32
	var db, eF, k, aX, dc, eG, l, aY, eH, eI, eJ, eK int64
	dd = m.G0
	b = dd - 1168
	m.G0 = b
	de = *(*int32)(unsafe.Add(a, uint32(l5)+44))
	P = *(*int32)(unsafe.Add(a, uint32(l5)))
	df = *(*int32)(unsafe.Add(a, uint32(P)+20))
	dg = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	dh = Fn15022(m, l4, dg)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	if dh == 0 {
		goto c
	}
	dj = Fn15023(m, l4, de, 32)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	if dj == 0 {
		goto c
	}
	dl = Fn15023(m, l4, l1, df)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	if dl == 0 {
		goto c
	}
	dn = Fn15026(m, l4, b+16, 32)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	if dn != 0 {
		goto i
	}
c:
	Fn14959(m)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	Fn14960(m, 8980122, 1549, 8631044)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	dr = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(b))) = dr
	Fn14961(m, 15, 786691, 8661384, b)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	aW = 0
d:
	Fn15844(m, b+16, 128)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	m.G0 = b + 1168
	return aW
i:
	y = *(*int32)(unsafe.Add(a, uint32(l5)))
	d = *(*int32)(unsafe.Add(a, uint32(y)+48))
	z = *(*int32)(unsafe.Add(a, uint32(y)+40))
	if 0 < z {
		goto j
	}
k:
	bs = b + 112
	dD = *(*int32)(unsafe.Add(a, uint32(y)+28))
	bt = -1
	bu = bt << (uint(d) % 32)
	aj = int32(int64(bu) ^ int64(bt))
	ak = 0
	al = ak
	u = ak
	i = d
	v = aj
	D = l1 + dD
	dc = 0
	am = ak
l:
	if al == 0 {
		goto m
	}
	j = al
	bv = D
	l = dc
n:
	bw = b + 656 + u
	if i != d {
		goto e
	}
	if j < d {
		goto e
	}
	dE = v & base.I32_wrap_i64(l)
	*(*uint16)(unsafe.Add(a, uint32(bw))) = uint16(dE)
	an = j - d
	E = u + 2
	ao = d
	ap = v
	aY = int64(uint64(l) >> (uint(base.I64_extend_i32_u(d)) % 64))
	aq = am
f:
	if E < 512 {
		al = an
		u = E
		i = ao
		v = ap
		D = bv
		dc = aY
		am = aq
		goto l
	}
	bx = d - 1
	by = int32(int64(bu) ^ int64(int32(-1)))
	ar = 0
o:
	as = b + 656 + ar
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(as))))
	bz = 3329
	bA = dG * bz
	dH = int32(uint32(bA&by)>>(uint(bx)%32)) + int32(uint32(bA)>>(uint(d)%32))
	*(*uint16)(unsafe.Add(a, uint32(as))) = uint16(dH)
	bB = as + 2
	dI = int32(*(*uint16)(unsafe.Add(a, uint32(bB))))
	bC = dI * bz
	dJ = int32(uint32(bC&by)>>(uint(bx)%32)) + int32(uint32(bC)>>(uint(d)%32))
	*(*uint16)(unsafe.Add(a, uint32(bB))) = uint16(dJ)
	bD = ar + 4
	if bD != 512 {
		ar = bD
		goto o
	}
	bE = b + 144
	bF = *(*int32)(unsafe.Add(a, uint32(l5)+40))
	n = 0
	at = 23647792
p:
	bG = bE + n
	au = 2
	bH = l3 + n
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(bH+au))))
	bJ = bF + n
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(bJ))))
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(bJ+au))))
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(bH))))
	bN = bI*bK + bL*bM
	bO = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(bN)*5039)>>24))*62207 + bN
	av = base.I32_extend16_s(bO - 3329)
	bP = 0
	if bP < av {
		goto q
	}
	bQ = bP
r:
	dK = int32(uint32(av)>>15)&bO | bQ
	*(*uint16)(unsafe.Add(a, uint32(bG+au))) = uint16(dK)
	dL = int32(*(*uint16)(unsafe.Add(a, uint32(at))))
	bR = bI * bL
	bS = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(bR)*5039)>>24))*62207 + bR
	aw = base.I32_extend16_s(bS - 3329)
	bT = 0
	if bT < aw {
		goto s
	}
	bU = bT
t:
	bV = dL*((int32(uint32(aw)>>15)&bS|bU)&65535) + bK*bM
	bW = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(bV)*5039)>>24))*62207 + bV
	ax = base.I32_extend16_s(bW - 3329)
	bX = 0
	if bX < ax {
		goto u
	}
	bY = bX
v:
	dM = int32(uint32(ax)>>15)&bW | bY
	*(*uint16)(unsafe.Add(a, uint32(bG))) = uint16(dM)
	if uint32(n) < 508 {
		n = n + 4
		at = at + 2
		goto p
	}
	if 2 <= z {
		goto w
	}
x:
	w = b + 144
	cl = 23648048
	cm = 2
y:
	x = cm << 1
	aG = cl
	aH = 0
z:
	cn = aG + 2
	dS = int32(*(*uint16)(unsafe.Add(a, uint32(aG)+2)))
	F = aH
A:
	co = F + (w + x)
	cp = w + F
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(cp))))
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(co))))
	cs = 3329
	ct = (cq - cr + cs) * dS
	cu = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(ct)*5039)>>24))*62207 + ct
	aI = base.I32_extend16_s(cu - cs)
	cv = 0
	if cv < aI {
		goto B
	}
	cw = cv
C:
	dT = int32(uint32(aI)>>15)&cu | cw
	*(*uint16)(unsafe.Add(a, uint32(co))) = uint16(dT)
	cx = cq + cr
	aJ = base.I32_extend16_s(cx - 3329)
	cy = 0
	if cy < aJ {
		goto D
	}
	cz = cy
E:
	dU = int32(uint32(aJ)>>15)&cx | cz
	*(*uint16)(unsafe.Add(a, uint32(cp))) = uint16(dU)
	aK = F + 2
	if uint32(w+aK) < uint32(w+(aH+x)) {
		F = aK
		goto A
	}
	cA = aK + x
	if cA-2 < 510 {
		aG = cn
		aH = cA
		goto z
	}
	if x < 256 {
		cl = cn
		cm = x
		goto y
	}
	G = 0
F:
	cB = w + G
	dV = int32(*(*uint16)(unsafe.Add(a, uint32(cB))))
	cC = dV * 3303
	cD = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(cC)*5039)>>24))*62207 + cC
	aL = base.I32_extend16_s(cD - 3329)
	cE = 0
	if cE < aL {
		goto G
	}
	cF = cE
H:
	dW = int32(uint32(aL)>>15)&cD | cF
	*(*uint16)(unsafe.Add(a, uint32(cB))) = uint16(dW)
	if uint32(G) < 510 {
		G = G + 2
		goto F
	}
	H = 0
I:
	aM = b + 656 + H
	dX = int32(*(*uint16)(unsafe.Add(a, uint32(aM))))
	cG = b + 144 + H
	dY = int32(*(*uint16)(unsafe.Add(a, uint32(cG))))
	cH = dX - dY
	aN = base.I32_extend16_s(cH)
	cI = 0
	if cI < aN {
		goto J
	}
	cJ = cI
K:
	dZ = int32(uint32(aN)>>15)&(cH+3329) | cJ
	*(*uint16)(unsafe.Add(a, uint32(aM))) = uint16(dZ)
	cK = 2
	cL = aM + cK
	d0 = int32(*(*uint16)(unsafe.Add(a, uint32(cL))))
	d1 = int32(*(*uint16)(unsafe.Add(a, uint32(cG+cK))))
	cM = d0 - d1
	aO = base.I32_extend16_s(cM)
	cN = 0
	if cN < aO {
		goto L
	}
	cO = cN
M:
	d2 = int32(uint32(aO)>>15)&(cM+3329) | cO
	*(*uint16)(unsafe.Add(a, uint32(cL))) = uint16(d2)
	cP = H + 4
	if cP != 512 {
		H = cP
		goto I
	}
	aP = 0
N:
	cQ = b + 656 + aP
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(cQ))))
	cS = int32(uint32(cR*10078) >> 24)
	cT = 1
	I = cS*-3329 + cR<<(uint(cT)%32)
	cU = 31
	d3 = (int32(uint32(1664-I|I)>>(uint(cU)%32)) + cS + int32(uint32(4993-I|I)>>(uint(cU)%32))) & cT
	*(*uint16)(unsafe.Add(a, uint32(cQ))) = uint16(d3)
	cV = aP + 2
	if cV != 512 {
		aP = cV
		goto N
	}
	aQ = b + 112
	aR = -512
O:
	f = b + 656 + aR
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(f+514))))
	aS = 1
	cW = 2
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(f+512))))
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(f+516))))
	cX = 4
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(f+518))))
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(f+520))))
	cY = 16
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(f+522))))
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(f+524))))
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(f+526))))
	ec = d4<<(uint(aS)%32)&cW | d5&aS | d6<<(uint(cW)%32)&cX | d7<<3&8 | d8<<(uint(cX)%32)&cY | d9<<5&32 | ea<<6&64 | eb<<7
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(ec)
	cZ = aR + cY
	if cZ != 0 {
		aQ = aQ + aS
		aR = cZ
		goto O
	}
	Fn15844(m, b+656, 512)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	Fn15844(m, b+144, 512)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	ef = *(*int32)(unsafe.Add(a, uint32(l5)+20))
	eg = Fn15022(m, l4, ef)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	if eg == 0 {
		goto b
	}
	ei = Fn15023(m, l4, bs, 32)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	if ei == 0 {
		goto b
	}
	ek = *(*int32)(unsafe.Add(a, uint32(l5)+28))
	el = Fn15023(m, l4, ek, 32)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	if el == 0 {
		goto b
	}
	en = Fn15025(m, l4, b+48, b+656)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	if en == 0 {
		goto b
	}
	ep = *(*int32)(unsafe.Add(a, uint32(b)+656))
	if ep != 64 {
		goto b
	}
	eq = Fn17927(m, l2, bs, b+80, l3, l4, l5)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	if eq != 0 {
		goto P
	}
b:
	eH = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eK
	aW = 1
	goto d
a:
	return 0
j:
	c = *(*int32)(unsafe.Add(a, uint32(y)+44))
	aZ = c - 1
	a0 = -1
	r = int32(int64(a0<<(uint(c)%32)) ^ int64(a0))
	e = l3
	Q = z
	R = l1
Q:
	S = 0
	T = S
	s = S
	g = c
	t = r
	db = 0
	A = R
	U = S
R:
	if T == 0 {
		goto S
	}
	h = T
	k = db
	a1 = A
T:
	a2 = s + e
	if g != c {
		goto g
	}
	if h < c {
		goto g
	}
	dt = t & base.I32_wrap_i64(k)
	*(*uint16)(unsafe.Add(a, uint32(a2))) = uint16(dt)
	V = h - c
	B = s + 2
	W = c
	X = t
	aX = int64(uint64(k) >> (uint(base.I64_extend_i32_u(c)) % 64))
	Y = U
h:
	if B < 512 {
		T = V
		s = B
		g = W
		t = X
		db = aX
		A = a1
		U = Y
		goto R
	}
	Z = 0
U:
	aa = Z + e
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	a3 = 3329
	a4 = dv * a3
	dw = int32(uint32(a4&r)>>(uint(aZ)%32)) + int32(uint32(a4)>>(uint(c)%32))
	*(*uint16)(unsafe.Add(a, uint32(aa))) = uint16(dw)
	a5 = aa + 2
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(a5))))
	a6 = dx * a3
	dy = int32(uint32(a6&r)>>(uint(aZ)%32)) + int32(uint32(a6)>>(uint(c)%32))
	*(*uint16)(unsafe.Add(a, uint32(a5))) = uint16(dy)
	a7 = Z + 4
	if a7 != 512 {
		Z = a7
		goto U
	}
	a8 = 23647536
	C = 128
V:
	ab = 0
	ac = a8
W:
	a9 = ac + 2
	ba = ab + C<<1
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(ac)+2)))
	ad = ba
	ae = ab
X:
	bb = ad + e
	bc = ae + e
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(bc))))
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(bb))))
	be = dA * dz
	bf = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(be)*5039)>>24))*62207 + be
	af = base.I32_extend16_s(bf - 3329)
	bg = 0
	if bg < af {
		goto Y
	}
	bh = bg
Z:
	bi = af>>15&bf | bh
	bj = bd - bi
	ag = base.I32_extend16_s(bj)
	bk = 0
	if bk < ag {
		goto aa
	}
	bl = bk
ab:
	dB = int32(uint32(ag)>>15)&(bj+3329) | bl
	*(*uint16)(unsafe.Add(a, uint32(bb))) = uint16(dB)
	bm = bd + bi
	ah = base.I32_extend16_s(bm - 3329)
	bn = 0
	if bn < ah {
		goto ac
	}
	bo = bn
ad:
	dC = int32(uint32(ah)>>15)&bm | bo
	*(*uint16)(unsafe.Add(a, uint32(bc))) = uint16(dC)
	bp = 2
	ai = ad + bp
	bq = ae + bp
	if uint32(e+bq) < uint32(e+ba) {
		ad = ai
		ae = bq
		goto X
	}
	if ai-2 < 510 {
		ab = ai
		ac = a9
		goto W
	}
	if 3 < uint32(C) {
		a8 = a9
		C = int32(uint32(C) >> 1)
		goto V
	}
	br = 1
	if br < Q {
		e = e + 512
		Q = Q - br
		R = R + c<<5
		goto Q
	}
	goto k
S:
	eF = *(*int64)(unsafe.Add(a, uint32(A)))
	h = 64
	k = eF
	a1 = A + 8
	goto T
g:
	if !(g <= h) {
		V = 0
		B = s
		W = g - h
		X = int32(uint32(r&65535) >> (uint(h) % 32))
		aX = k
		Y = t & base.I32_wrap_i64(k)
		goto h
	}
	du = int32(int64(U) | int64(base.I32_wrap_i64(k)&t<<(uint(c-g)%32)))
	*(*uint16)(unsafe.Add(a, uint32(a2))) = uint16(du)
	V = h - g
	B = s + 2
	W = c
	X = r
	aX = int64(uint64(k) >> (uint(base.I64_extend_i32_u(g)) % 64))
	Y = 0
	goto h
Y:
	bh = af
	goto Z
aa:
	bl = ag
	goto ab
ac:
	bo = ah
	goto ad
m:
	eG = *(*int64)(unsafe.Add(a, uint32(D)))
	j = 64
	bv = D + 8
	l = eG
	goto n
e:
	if !(i <= j) {
		an = 0
		E = u
		ao = i - j
		ap = int32(uint32(aj&65535) >> (uint(j) % 32))
		aY = l
		aq = v & base.I32_wrap_i64(l)
		goto f
	}
	dF = int32(int64(am) | int64(base.I32_wrap_i64(l)&v<<(uint(d-i)%32)))
	*(*uint16)(unsafe.Add(a, uint32(bw))) = uint16(dF)
	an = j - i
	E = u + 2
	ao = d
	ap = aj
	aY = int64(uint64(l) >> (uint(base.I64_extend_i32_u(i)) % 64))
	aq = 0
	goto f
q:
	bQ = av
	goto r
s:
	bU = aw
	goto t
u:
	bY = ax
	goto v
w:
	ay = bF
	az = l3
	aA = z
ae:
	aB = 512
	o = aB
	aC = 23647792
af:
	bZ = bE + o
	b0 = bZ - 510
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(b0))))
	b1 = az + o
	b2 = 2
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(b1+b2))))
	b4 = ay + o
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(b4))))
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(b4+b2))))
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(b1))))
	b8 = dN + (b3*b5 + b6*b7)
	b9 = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(b8)*5039)>>24))*62207 + b8
	aD = base.I32_extend16_s(b9 - 3329)
	ca = 0
	if ca < aD {
		goto ag
	}
	cb = ca
ah:
	dO = int32(uint32(aD)>>15)&b9 | cb
	*(*uint16)(unsafe.Add(a, uint32(b0))) = uint16(dO)
	cc = bZ - 512
	dP = int32(*(*uint16)(unsafe.Add(a, uint32(cc))))
	dQ = int32(*(*uint16)(unsafe.Add(a, uint32(aC))))
	cd = b3 * b6
	ce = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(cd)*5039)>>24))*62207 + cd
	aE = base.I32_extend16_s(ce - 3329)
	cf = 0
	if cf < aE {
		goto ai
	}
	cg = cf
aj:
	ch = dP + b7*b5 + dQ*((int32(uint32(aE)>>15)&ce|cg)&65535)
	ci = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(ch)*5039)>>24))*62207 + ch
	aF = base.I32_extend16_s(ci - 3329)
	cj = 0
	if cj < aF {
		goto ak
	}
	ck = cj
al:
	dR = int32(uint32(aF)>>15)&ci | ck
	*(*uint16)(unsafe.Add(a, uint32(cc))) = uint16(dR)
	if uint32(o-512) < 508 {
		o = o + 4
		aC = aC + 2
		goto af
	}
	if 2 < aA {
		ay = ay + aB
		az = az + aB
		aA = aA - 1
		goto ae
	}
	goto x
ag:
	cb = aD
	goto ah
ai:
	cg = aE
	goto aj
ak:
	ck = aF
	goto al
B:
	cw = aI
	goto C
D:
	cz = aJ
	goto E
G:
	cF = aL
	goto H
J:
	cJ = aN
	goto K
L:
	cO = aO
	goto M
P:
	p = 0
	J = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if J == p {
		goto am
	}
	if J != 1 {
		goto an
	}
	aV = p
	c4 = p
ao:
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aV))))
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(l2+aV))))
	c5 = c4 | (ew ^ ex)
ap:
	c6 = c5
aq:
	if c6 != 0 {
		goto ar
	}
	q = 255
as:
	L = q ^ -1
	N = -32
at:
	O = b + 16 + N
	c7 = 32
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(O+c7))))
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(O - -64))))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = L
	c8 = l0 + N
	eA = ey&L | ez&q
	*(*uint8)(unsafe.Add(a, uint32(c8+c7))) = uint8(eA)
	c9 = 33
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(O+c9))))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(O+65))))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = L
	eD = eB&L | eC&q
	*(*uint8)(unsafe.Add(a, uint32(c8+c9))) = uint8(eD)
	da = N + 2
	if da != 0 {
		N = da
		goto at
	}
	aW = 1
	goto d
am:
	c6 = 0
	goto aq
an:
	K = p
	c0 = p
au:
	c1 = l1 + K
	es = int32(*(*uint8)(unsafe.Add(a, uint32(c1))))
	c2 = l2 + K
	et = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	c3 = 1
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(c1+c3))))
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(c2+c3))))
	aT = c0 | (es ^ et) | (eu ^ ev)
	aU = K + 2
	if J&-2 != aU {
		K = aU
		c0 = aT
		goto au
	}
	if J&1 == 0 {
		c5 = aT
		goto ap
	}
	aV = aU
	c4 = aT
	goto ao
ar:
	q = p
	goto as
}
func Fn18573(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, aD, b, E, F, g, c, d, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, aS, G, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var H, a1, I, a2, a3, a4, a5, J, K, a6, q, a7, a8, a9, ba, bb int32
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, L, N, bm, r, bn, bo int32
	var bp, bq, O, P, br, s, bs, bt, bu, bv, bw, bx, by, bz, bA, bB int32
	var bC, bD, bE, bF, bG, bH, bI, bJ, e, Q, R, bK, bL, bM, bN, S int32
	var T, U, V, W, X, i, t, Y, bO, Z, bP, bQ, aa, bR, bS, bT int32
	var bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, u, b8 int32
	var o, b9, ca, cb, ab, ac, k, cc, cd, ce, cf, ad, v, cg, ae, w int32
	var af, ch, ag, ah, l, ci, cj, ck, cl, ai, x, cm, aj, y, ak, al int32
	var cn, am, z, co, cp, cq, an, ao, cr, cs, ct, cu, cv, cw, cx, ap int32
	var cy, cz, aq, p, cA, cB, ar, as, at, cC, cD, A, au, cE, av, aw int32
	var ax, cF, h, ay, n, B, cG, cH, cI, C, cJ, cK, az, aA, aB, cL int32
	var cM, cN, cO, cP, D, cQ, f int32
	var aC, cR, cS int64
	j = 0
	aD = m.G0
	b = aD - 256
	m.G0 = b
	if l0 == j {
		f = j
		goto c
	}
	E = 0
	base.MemoryFill(m, b+188, E, int32(68))
	if l1 == E {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	if F == 0 {
		goto e
	}
	g = l1
	c = F
	d = j
o:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch aE - 99 {
	case 0:
		goto p
	case 1:
		goto q
	default:
		e = d
	case 6:
		goto r
	case 8:
		goto s
	case 10:
		goto t
	case 13:
		goto u
	case 15:
		goto v
	case 16:
		goto w
	case 18:
		goto x
	}
b:
	Q = g + 20
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if R != 0 {
		g = Q
		c = R
		d = e
		goto o
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+232))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+188))
	bM = *(*int32)(unsafe.Add(a, uint32(b)+224))
	bN = *(*int32)(unsafe.Add(a, uint32(b)+192))
	T = bK
	U = bM
	V = e
	W = bL
	X = bN
y:
	i = l0 + 8
	t = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Y == t {
		goto z
	}
	bO = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	Z = bO
A:
	bP = Fn17077(m, i, U, W, X, T, t, t, Z)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if bP == 0 {
		goto B
	}
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	if aa == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	bR = *(*int32)(unsafe.Add(a, uint32(aa)))
	bS = Fn15494(m, bR, 9162860)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if bS == 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 1
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if o != 0 {
		goto E
	}
F:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+220))
	am = l0 + 16
	z = l0 + 20
	co = Fn15938(m, cn, am, z)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if co == 0 {
		goto G
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)+240))
	an = l0 + 24
	ao = l0 + 28
	cr = Fn15938(m, cq, an, ao)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if cr == 0 {
		goto H
	}
	ct = Fn15939(m, V, b+196, l0+32, l0+36)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if ct == 0 {
		goto I
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b)+244))
	cw = Fn15938(m, cv, l0+40, l0+44)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	if cw == 0 {
		goto J
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if ap == 0 {
		goto f
	}
	cy = Fn15907(m, ap, l0+48)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if cy != 0 {
		goto f
	}
	f = 0
c:
	m.G0 = b + 256
	return f
e:
	S = 0
	T = S
	U = j
	V = j
	W = j
	X = S
	goto y
x:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bw != 115 {
		e = d
		goto b
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if bx != 101 {
		e = d
		goto b
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if by != 45 {
		e = d
		goto b
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	switch bz - 108 {
	case 0:
		goto K
	default:
		e = d
		goto b
	case 7:
		goto L
	}
w:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	switch bl - 97 {
	case 0:
		goto M
	default:
		e = d
		goto b
	case 4:
		goto N
	}
v:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bg != 0 {
		e = d
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if bh != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = g
	e = d
	goto b
u:
	bb = Fn27948(m, 8549525, c+1)
	a = m.M
	if bb != 0 {
		e = d
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if bc != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = g
	e = d
	goto b
t:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	switch a0 - 97 {
	case 0:
		goto Q
	default:
		e = d
		goto b
	case 14:
		goto R
	}
s:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aT != 101 {
		e = d
		goto b
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if aU != 121 {
		e = d
		goto b
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if aV != 0 {
		e = d
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if aW != 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = g
	e = d
	goto b
r:
	aP = Fn27948(m, 8639589, c+1)
	a = m.M
	if aP != 0 {
		e = d
		goto b
	}
	if 5 <= d {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b+196+d<<2))) = g
	G = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = G
	e = G
	goto b
q:
	aK = Fn27948(m, 8445567, c+1)
	a = m.M
	if aK != 0 {
		e = d
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if aL != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = g
	e = d
	goto b
p:
	aF = Fn27948(m, 8607484, c+1)
	a = m.M
	if aF != 0 {
		e = d
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if aG == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+188)) = g
		e = d
		goto b
	}
	Fn14959(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Fn14960(m, 8966629, 71, 8611861)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	Fn14961(m, 57, 252, 8908320, b)
	a = m.M
	aJ = m.ExcPending
	if aJ == 0 {
		f = 0
		goto c
	}
a:
	return 0
U:
	Fn14959(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Fn14960(m, 8966629, 82, 8611861)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	Fn14961(m, 57, 252, 8908320, b+16)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	f = 0
	goto c
T:
	Fn14959(m)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	Fn14960(m, 8966629, 93, 8611861)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	Fn14961(m, 57, 126, 8546408, b+32)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	f = 0
	goto c
S:
	Fn14959(m)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	Fn14960(m, 8966629, 127, 8611861)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	Fn14961(m, 57, 252, 8908320, b+48)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	f = 0
	goto c
R:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if J != 100 {
		goto V
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if K != 101 {
		goto W
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	q = a6
g:
	if q != 0 {
		e = d
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if a7 != 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = g
	e = d
	goto b
Q:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if H != 99 {
		goto Y
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	I = a1
Z:
	if I != 0 {
		e = d
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if a2 != 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = g
	e = d
	goto b
Y:
	I = 99 - H
	goto Z
aa:
	Fn14959(m)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	Fn14960(m, 8966629, 144, 8611861)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	Fn14961(m, 57, 252, 8908320, b - -64)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	f = 0
	goto c
V:
	q = 100 - J
	goto g
W:
	q = 101 - K
	goto g
X:
	Fn14959(m)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Fn14960(m, 8966629, 155, 8611861)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	Fn14961(m, 57, 252, 8908320, b+80)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	f = 0
	goto c
P:
	Fn14959(m)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	Fn14960(m, 8966629, 167, 8611861)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	Fn14961(m, 57, 252, 8908320, b+96)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	f = 0
	goto c
O:
	Fn14959(m)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	Fn14960(m, 8966629, 180, 8611861)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	Fn14961(m, 57, 252, 8908320, b+112)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	f = 0
	goto c
N:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if O != 101 {
		goto ab
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if P != 100 {
		goto ac
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	s = br
h:
	if s != 0 {
		e = d
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if bs != 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = g
	e = d
	goto b
M:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if L != 108 {
		goto ae
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if N != 116 {
		goto af
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	r = bm
i:
	if r != 0 {
		e = d
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if bn != 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = g
	e = d
	goto b
ae:
	r = 108 - L
	goto i
af:
	r = 116 - N
	goto i
ag:
	Fn14959(m)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	Fn14960(m, 8966629, 195, 8611861)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	Fn14961(m, 57, 252, 8908320, b+128)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	f = 0
	goto c
ab:
	s = 101 - O
	goto h
ac:
	s = 100 - P
	goto h
ad:
	Fn14959(m)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	Fn14960(m, 8966629, 206, 8611861)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	Fn14961(m, 57, 252, 8908320, b+144)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	f = 0
	goto c
L:
	bF = Fn27948(m, 8587464, c+5)
	a = m.M
	if bF != 0 {
		e = d
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if bG != 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = g
	e = d
	goto b
K:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if bA != 0 {
		e = d
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if bB == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+252)) = g
		e = d
		goto b
	}
	Fn14959(m)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	Fn14960(m, 8966629, 236, 8611861)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c
	Fn14961(m, 57, 252, 8908320, b+160)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	f = 0
	goto c
ah:
	Fn14959(m)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	Fn14960(m, 8966629, 247, 8611861)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c
	Fn14961(m, 57, 252, 8908320, b+176)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	f = 0
	goto c
z:
	Z = 0
	goto A
B:
	f = 0
	goto c
ai:
	bY = *(*int32)(unsafe.Add(a, uint32(i)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = Fn15494(m, bZ, 9128487)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if b0 != 0 {
		goto d
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(i)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = Fn15494(m, b3, 9128546)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if b4 != 0 {
		goto d
	}
	Fn14959(m)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	Fn14960(m, 8984205, 407, 8529646)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	u = 0
	Fn14961(m, 57, 151, u, u)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	f = u
	goto c
C:
	bU = *(*int32)(unsafe.Add(a, uint32(i)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = Fn15494(m, bV, 9167850)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if bW == 0 {
		goto ai
	}
	goto D
aj:
	Fn14959(m)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	Fn14960(m, 8984205, 420, 8529646)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	D = 0
	Fn14961(m, 57, 125, D, D)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	f = D
	goto c
E:
	b9 = Fn15941(m, o, b+184)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if b9 == 0 {
		goto ak
	}
	cb = *(*int32)(unsafe.Add(a, uint32(b)+184))
	ab = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ac = 0
	if ab == ac {
		goto al
	}
	k = ac
am:
	cc = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[141]))))
	cd = Fn15801(m, cc)
	a = m.M
	ce = int32(*(*int8)(unsafe.Add(a, uint32(cb+k))))
	cf = Fn15801(m, ce)
	a = m.M
	ad = cd - cf
	if ad != 0 {
		w = ad
		goto j
	}
	v = 0
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[141]))))
	if cg == v {
		w = v
		goto j
	}
	ae = k + 1
	if uint32(ae) < uint32(ab) {
		k = ae
		goto am
	}
	w = v
j:
	af = w
an:
	if af != 0 {
		goto ao
	}
	al = 0
ap:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = al
	goto F
ak:
	f = 0
	goto c
al:
	af = 0
	goto an
ao:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+184))
	ag = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ah = 0
	if ag == ah {
		goto aq
	}
	l = ah
ar:
	ci = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[142]))))
	cj = Fn15801(m, ci)
	a = m.M
	ck = int32(*(*int8)(unsafe.Add(a, uint32(ch+l))))
	cl = Fn15801(m, ck)
	a = m.M
	ai = cj - cl
	if ai != 0 {
		y = ai
		goto k
	}
	x = 0
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[142]))))
	if cm == x {
		y = x
		goto k
	}
	aj = l + 1
	if uint32(aj) < uint32(ag) {
		l = aj
		goto ar
	}
	y = x
k:
	ak = y
as:
	if ak != 0 {
		goto aj
	}
	al = 1
	goto ap
aq:
	ak = 0
	goto as
G:
	f = 0
	goto c
H:
	f = 0
	goto c
I:
	f = 0
	goto c
J:
	f = 0
	goto c
f:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if aq != 0 {
		goto at
	}
au:
	at = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if at == 0 {
		goto l
	}
	cC = Fn15907(m, at, l0+56)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if cC != 0 {
		goto l
	}
	f = 0
	goto c
at:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = p
	cA = Fn15907(m, aq, b+180)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if cA == 0 {
		f = p
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+180))
	as = ar - 8
	if 24 < uint32(as) {
		f = p
		goto c
	}
	if int32(1)<<(uint(as)%32)&16843009 == 0 {
		f = p
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ar
	goto au
l:
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	if A == 0 {
		goto m
	}
	au = *(*int32)(unsafe.Add(a, uint32(z)))
	if au == 0 {
		goto m
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if cE != 0 {
		goto av
	}
	az = A
	aA = au
aw:
	aB = 0
	cL = *(*int32)(unsafe.Add(a, uint32(am)))
	cM = Fn15490(m, az, cL, aA, aB)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if cM == 0 {
		f = aB
		goto c
	}
m:
	f = 1
	goto c
av:
	av = 0
	aw = *(*int32)(unsafe.Add(a, uint32(an)))
	ax = *(*int32)(unsafe.Add(a, uint32(ao)))
	cF = m.G0
	h = cF - 80
	m.G0 = h
	ay = 1
	if aw == av {
		C = ay
		goto n
	}
	if ax == 0 {
		C = ay
		goto n
	}
	n = h + 32
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(n))) = 8694025
	B = h + 12
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = 0
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = aC
	*(*int64)(unsafe.Add(a, uint32(B))) = aC
	cG = *(*int32)(unsafe.Add(a, uint32(h)+28))
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = cG
	cR = *(*int64)(unsafe.Add(a, uint32(h)+20))
	*(*int64)(unsafe.Add(a, uint32(h)+60)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(h)+12))
	*(*int64)(unsafe.Add(a, uint32(h)+52)) = cS
	cH = Fn15493(m, A, h+32)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	C = base.B2i32(0 < cH)
n:
	m.G0 = h + 80
	if C == 0 {
		f = av
		goto c
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(z)))
	cK = *(*int32)(unsafe.Add(a, uint32(i)))
	az = cK
	aA = cJ
	goto aw
}
func Fn20507(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aN, s, e, t, ab, ac, K, ad, ae, aO, f, L, af, aP, aQ, aR int32
	var aS, aT, aU, N, aV, ag, ah, aW, aX, aY, aZ, a0, a1, a2, a3, ai int32
	var a4, a5, a6, a7, a8, aj, a9, b, ba, u, i, bb, c, bc, bd, be int32
	var bf, bg, v, bh, ak, bi, bj, bk, w, O, al, bl, am, an, bm, d int32
	var ao, ap, bn, P, bo, bp, Q, bq, br, bs, bt, j, aq, ar, as, R int32
	var x, bu, bv, bw, bx, by, at, S, bz, bA, bB, bC, k, au, y, bD int32
	var bE, bF, av, g, bG, bH, bI, bJ, l, aw, bK, bL, h, bM, ax, bN int32
	var ay, bO, bP, bQ, z, az, bR, A, bS, aA, bT, bU, bV, T, B, aB int32
	var C, bW, bX, bY, bZ, n, b0, aC, b1, b2, b3, aD, aE, U, b4, b5 int32
	var aF, V, D, b6, b7, b8, b9, o, ca, W, cb, aG, cc, cd, ce, E int32
	var X, cf, cg, ch, ci, p, aH, F, cj, ck, Y, cl, cm, q, cn, co int32
	var cp, cq, r, aI, G, cr, cs, ct, aJ, cu, aK, cv, cw, cx, H, Z int32
	var cy, aL, cz, cA, cB, I, aa, cC, aM, cD, cE, cF, J int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = be, bo, br, bA, bH, bK, bX, b7, cc, cg, co, cv, cz, cD
	aN = m.G0
	s = aN - 16
	m.G0 = s
	e = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = e + 2
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	ab = *(*int32)(unsafe.Add(a, uint32(t)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if ac == 0 {
		goto j
	}
	K = ab + 12
	ad = -1
k:
	ae = ad + 1
	aO = *(*int32)(unsafe.Add(a, uint32(K)))
	if ac != aO {
		K = K + 16
		ad = ae
		goto k
	}
	f = ae
l:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	af = *(*int32)(unsafe.Add(a, uint32(t)+364))
	if af == 0 {
		goto c
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(t)+181)))
	if aP != 0 {
		goto c
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+220)))
	if aQ != 0 {
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(t)+368))
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(ab+f<<4)))
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	N = m.T0[af].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, aR, 27, aS, 0, aT, aU)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if N == 1 {
		goto m
	}
	if N&-3 == 0 {
		goto n
	}
	ag = 1
	ah = 8651362
o:
	Fn19917(m, l0, ah, 0)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ag
b:
	m.G0 = s + 16
	return
j:
	f = -32768
	goto l
c:
	if f == 1 {
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY+f<<4)+4))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+9)))
	if a0 == 0 {
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(L)+20))
	a2 = *(*int32)(unsafe.Add(a, uint32(L)))
	Fn20637(m, l0, f, a1, 1, a2)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
d:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ai == 0 {
		goto p
	}
	b = ai
q:
	if l2 < 0 {
		goto r
	}
	u = l2
s:
	i = Fn20558(m, l0, l1)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c + 1
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+50)))
	if i != 0 {
		goto t
	}
u:
	be = Fn20477(m, b, 121, c, 0, bc, i, -9)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	Fn20478(m, l0, e, f, L, 114)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bh <= v {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v + 1
	bk = *(*int32)(unsafe.Add(a, uint32(b)+104))
	w = bk + v*20
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(w))) = 36
	O = v
w:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if al == 0 {
		goto x
	}
	an = al - 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(an)
	bm = *(*int32)(unsafe.Add(a, uint32(l0+an&255<<2)+136))
	d = bm
y:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if ao != 0 {
		goto z
	}
	ap = l0
A:
	bn = 1
	*(*uint8)(unsafe.Add(a, uint32(ap)+20)) = uint8(bn)
	P = 0
	bo = Fn20619(m, l0, l1, e, d, P, s+12, P, P)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bq <= Q {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Q + 1
	bt = *(*int32)(unsafe.Add(a, uint32(b)+104))
	j = bt + Q*20
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(j))) = 141
C:
	ar = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if ar == 0 {
		goto e
	}
	as = ar ^ -1
	R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x = *(*int32)(unsafe.Add(a, uint32(R)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(x)+64))
	bv = *(*int32)(unsafe.Add(a, uint32(x)+68))
	if bu+bv < 0 {
		goto D
	}
	bx = *(*int32)(unsafe.Add(a, uint32(x)+72))
	by = *(*int32)(unsafe.Add(a, uint32(R)+108))
	*(*int32)(unsafe.Add(a, uint32(bx+as<<2))) = by
e:
	at = O + 1
	S = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bz <= S {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S + 1
	bC = *(*int32)(unsafe.Add(a, uint32(b)+104))
	k = bC + S*20
	au = 0
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = au
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(k))) = 40
F:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bD = *(*int32)(unsafe.Add(a, uint32(b)))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+87)))
	if bE == 0 {
		goto G
	}
	av = 25702520
H:
	g = e + 1
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = y
	if 0 <= l2 {
		goto f
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bG <= y {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y + 1
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	l = bJ + y*20
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = aw
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(l))) = 147
f:
	bK = Fn20477(m, b, 116, g, u, f, i, -9)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if 0 < h {
		goto J
	}
K:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bN <= h {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = h + 1
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	z = bQ + h*20
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(z))) = 34
	az = h
M:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+54)))
	if bR != 0 {
		goto N
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if aE != 0 {
		goto O
	}
	U = l0
P:
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(U)+27)))
	b5 = b4 | 2
	*(*uint16)(unsafe.Add(a, uint32(U)+27)) = uint16(b5)
	aF = *(*int32)(unsafe.Add(a, uint32(b)+108))
	V = aF
	D = aF
Q:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if b6 <= D {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D + 1
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	o = b9 + D*20
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(o))) = 135
S:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+56)))
	if ca&2 != 0 {
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cb = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cb <= W {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = W + 1
	ce = *(*int32)(unsafe.Add(a, uint32(b)+104))
	E = ce + W*20
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(E))) = 139
g:
	X = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cf = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cf <= X {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = X + 1
	ci = *(*int32)(unsafe.Add(a, uint32(b)+104))
	p = ci + X*20
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = aH
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(p))) = 140
V:
	F = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if 0 < F {
		goto W
	}
X:
	if d == 0 {
		q = F
		goto h
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if 7 < uint32(Y) {
		q = F
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0+Y<<2)+136)) = d
	cl = Y + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(cl)
	cm = *(*int32)(unsafe.Add(a, uint32(b)+108))
	q = cm
h:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cn <= q {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q + 1
	cq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	r = cq + q*20
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = aI
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(r))) = 38
Z:
	G = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cr = *(*int32)(unsafe.Add(a, uint32(b)))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(cr)+87)))
	if cs != 0 {
		goto aa
	}
	ct = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aJ = ct + az*20
ab:
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = G
	cu = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cu <= G {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = G + 1
	cx = *(*int32)(unsafe.Add(a, uint32(b)+104))
	H = cx + G*20
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(H))) = 124
ad:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cy = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cy <= Z {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Z + 1
	cB = *(*int32)(unsafe.Add(a, uint32(b)+104))
	I = cB + Z*20
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(I))) = 124
af:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cC = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cC <= aa {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aa + 1
	cF = *(*int32)(unsafe.Add(a, uint32(b)+104))
	J = cF + aa*20
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(J))) = 124
	goto b
n:
	if N != 0 {
		goto b
	}
	goto c
a:
	return
m:
	ag = 23
	ah = 8893576
	goto o
p:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if a4 != 0 {
		goto i
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+80)))
	if a6&8 != 0 {
		goto i
	}
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	a8 = a7 | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(a8)
i:
	aj = Fn20048(m, l0)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if aj == 0 {
		goto b
	}
	b = aj
	goto q
r:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	u = ba
	goto s
t:
	bd = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = bd + 1
	goto u
v:
	ak = 0
	bi = Fn20060(m, b, 36, e, ak, ak)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	O = bi
	goto w
x:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	am = bl + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = am
	d = am
	goto y
z:
	ap = ao
	goto A
B:
	br = Fn20060(m, b, 141, c, d, 0)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto C
D:
	Fn20617(m, x, R, as)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto e
E:
	bA = Fn20060(m, b, 40, e, at, 0)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto F
G:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+104))
	av = bF + O*20
	goto H
I:
	bH = Fn20060(m, b, 147, u, f, 0)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto f
J:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if 0 <= l2 {
		goto ah
	}
	ax = 1
ai:
	*(*uint16)(unsafe.Add(a, uint32(bM+h*20-18))) = uint16(ax)
	goto K
ah:
	ax = 17
	goto ai
L:
	ay = 0
	bO = Fn20060(m, b, 34, c, ay, ay)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	az = bO
	goto M
N:
	A = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bS <= A {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A + 1
	bV = *(*int32)(unsafe.Add(a, uint32(b)+104))
	T = bV + A*20
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(T))) = 9
	B = A
ak:
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+50)))
	C = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bW = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bW <= C {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C + 1
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	n = bZ + C*20
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = aB
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(n))) = 64902
am:
	Fn20699(m, l0, 2, l1)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+108))
	b1 = *(*int32)(unsafe.Add(a, uint32(b)))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+87)))
	if b2 != 0 {
		goto an
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aD = b3 + B*20
ao:
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = aC
	V = C
	D = aC
	goto Q
aj:
	aA = 0
	bT = Fn20060(m, b, 9, aA, 1, aA)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	B = bT
	goto ak
al:
	bX = Fn20049(m, b, 134, c, B, d, aB)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto am
an:
	aD = 25702520
	goto ao
O:
	U = aE
	goto P
R:
	b7 = Fn20060(m, b, 135, c, d, g)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto S
T:
	aG = 0
	cc = Fn20060(m, b, 139, g, aG, aG)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto g
U:
	cg = Fn20060(m, b, 140, g, d, 0)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto V
W:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ck = 16
	*(*uint16)(unsafe.Add(a, uint32(cj+F*20-18))) = uint16(ck)
	goto X
Y:
	co = Fn20060(m, b, 38, c, V, 0)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto Z
aa:
	aJ = 25702520
	goto ab
ac:
	aK = 0
	cv = Fn20060(m, b, 124, e, aK, aK)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto ad
ae:
	aL = 0
	cz = Fn20060(m, b, 124, g, aL, aL)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto af
ag:
	aM = 0
	cD = Fn20060(m, b, 124, c, aM, aM)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn20922(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ab, b, ac, e, ad, ae, f, af, i, ag, ah, C, t, D, h, E int32
	var F, ai, aj, ak, al, d, am, an, G, ao, ap, c, aq, ar, as, at int32
	var au, av, aw, ax, ay, j, H, az, I, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, k, aK, J, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, K, a4, a5, a6, a7, a8, l int32
	var a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, g, bk, bl, bm, bn int32
	var L, bo, bp, bq, n, br, bs, bt, bu, bv, bw, bx, by, bz, bA, u int32
	var bB, bC, bD, bE, bF, bG, bH, v, bI, bJ, bK, bL, N, bM, bN, bO int32
	var bP, bQ, bR, O, bS, bT, bU, bV, bW, bX, P, bY, bZ, b0, Q, b1 int32
	var w, b2, b3, b4, b5, b6, o, b7, b8, b9, ca, cb, cc, cd, ce, cf int32
	var cg, ch, ci int32
	var R, cj, S, T, p, U, x, ck, cl, q, y, cm, cn, co, V, z int64
	var W, cp, A, cq, cr, X, Y, r, cs, s, ct, cu, Z, cv, B, cw int64
	var aa int64
	_, _, _, _, _, _, _, _, _, _, _ = aM, aS, aU, bd, bf, bm, bv, bx, bP, cb, cd
	ab = m.G0
	b = ab - 144
	m.G0 = b
	if l1 < 2 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l2)))
	e = Fn20914(m, l0, ac, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if e == 0 {
		goto h
	}
	ae = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+40)) = uint16(ae)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 100
	f = b + 42
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(af)+8))
	ag = base.B2i32(l1 == 2)
	if ag == 0 {
		goto o
	}
p:
	C = 1
	t = C
q:
	D = l2 + t<<2
	h = *(*int32)(unsafe.Add(a, uint32(D)))
	if h == 0 {
		goto b
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(h)+16)))
	F = 514
	if E&F != F {
		goto i
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+18)))
	if ai != 1 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(h)+8))
	d = aj
r:
	if d == 0 {
		goto b
	}
	am = Fn27955(m, d)
	a = m.M
	an = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if an == 36 {
		goto s
	}
	if i&3 != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	k = Fn19881(m, 9062918, b)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if l0 == 0 {
		goto b
	}
	if k != 0 {
		goto u
	}
	Fn19997(m, l0)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
b:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if b5 != 0 {
		goto j
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	o = b6 - 8
	aa = *(*int64)(unsafe.Add(a, uint32(o)))
	if 2 <= uint64(aa) {
		goto v
	}
	b7 = *(*int32)(unsafe.Add(a, _consts[143]))
	if b7 != 0 {
		goto w
	}
x:
	cf = *(*int32)(unsafe.Add(a, _consts[144]))
	m.T0[cf].(func(*base.Module, int32))(m, o)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
j:
	ch = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(ch)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 100
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	Fn20410(m, e)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
h:
	m.G0 = b + 144
	return
a:
	return
o:
	ah = 91
	*(*uint8)(unsafe.Add(a, uint32(b)+42)) = uint8(ah)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 1
	goto p
y:
	if l1 == 2 {
		goto b
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+32))
	cw = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if uint64(cw) <= uint64(B) {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B + 1
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	b0 = 93
	*(*uint8)(unsafe.Add(a, uint32(bZ+base.I32_wrap_i64(B)))) = uint8(b0)
A:
	Q = 0
	Fn20402(m, b+16, Q, Q)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if i&16 != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	b2 = 74
	*(*uint8)(unsafe.Add(a, uint32(w)+19)) = uint8(b2)
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(w)+16)))
	b4 = b3 | 2048
	*(*uint16)(unsafe.Add(a, uint32(w)+16)) = uint16(b4)
	goto b
i:
	if E&1 != 0 {
		goto b
	}
	ak = Fn19870(m, h, 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	d = ak
	goto r
k:
	bk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(g) < uint32(bk) {
		goto B
	}
	if g == -2 {
		goto C
	}
	Fn20387(m, l0, d, g)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto b
s:
	G = 0
	ao = Fn20376(m, e, G, d+1, G)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	g = ao
	goto k
c:
	A = *(*int64)(unsafe.Add(a, uint32(b)+32))
	cq = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if uint64(cq) <= uint64(A) {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A + 1
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a2 = 0
	*(*uint8)(unsafe.Add(a, uint32(a1+base.I32_wrap_i64(A)))) = uint8(a2)
E:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if a3 == 0 {
		goto F
	}
G:
	K = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a5 = Fn20376(m, e, K, a4, K)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if a7 != 0 {
		goto l
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	l = a8 - 8
	X = *(*int64)(unsafe.Add(a, uint32(l)))
	if 2 <= uint64(X) {
		goto H
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[143]))
	if a9 != 0 {
		goto I
	}
J:
	bh = *(*int32)(unsafe.Add(a, _consts[144]))
	m.T0[bh].(func(*base.Module, int32))(m, l)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
l:
	bj = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(bj)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 100
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	g = a5
	goto k
K:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 1
	aZ = 46
	*(*uint8)(unsafe.Add(a, uint32(b)+42)) = uint8(aZ)
	goto c
t:
	c = am & 1073741823
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	aq = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+40)) = uint16(aq)
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 100
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	ar = *(*int32)(unsafe.Add(a, uint32(D)))
	cj = int64(*(*uint16)(unsafe.Add(a, uint32(ar)+16)))
	if int64(1)<<(uint(cj)%64)&1347440720 != R {
		goto L
	}
	if c == 0 {
		goto K
	}
	j = 0
M:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d+j))))
	if H != 95 {
		goto N
	}
O:
	I = j + 1
	if c != I {
		j = I
		goto M
	}
P:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 1
	aA = 46
	*(*uint8)(unsafe.Add(a, uint32(b)+42)) = uint8(aA)
	if 99 <= uint32(c) {
		goto Q
	}
	if c != 0 {
		goto R
	}
S:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_extend_i32_u(c + 1)
	goto c
L:
	S = 1
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	as = 91
	*(*uint8)(unsafe.Add(a, uint32(b)+42)) = uint8(as)
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if at == 45 {
		goto T
	}
	p = S
U:
	U = 100
	if c == 0 {
		goto V
	}
	x = p + base.I64_extend_i32_u(c)
	if 100 <= uint64(x) {
		goto W
	}
	if c != 0 {
		goto X
	}
Y:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	q = x
	y = U
m:
	if uint64(y) <= uint64(q+2) {
		goto Z
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ay = 93
	*(*uint16)(unsafe.Add(a, uint32(ax+base.I32_wrap_i64(q)))) = uint16(ay)
	cm = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cm + 2
	goto c
T:
	T = 2
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = T
	au = 35
	*(*uint8)(unsafe.Add(a, uint32(b)+43)) = uint8(au)
	p = T
	goto U
V:
	q = p
	y = U
	goto m
W:
	Fn20377(m, b+16, d, c)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+24))
	cl = *(*int64)(unsafe.Add(a, uint32(b)+32))
	q = cl
	y = ck
	goto m
X:
	base.MemoryCopy(m, f+base.I32_wrap_i64(p), d, c)
	goto Y
Z:
	Fn20377(m, b+16, 9006167, 2)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto c
aa:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aC != 91 {
		goto e
	}
	if uint32(c) < 3 {
		goto e
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(d+c-1))))
	if aD != 93 {
		goto e
	}
	if 100 <= uint32(c) {
		goto ab
	}
	if c != 0 {
		goto ac
	}
ad:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_extend_i32_u(c)
	goto c
ae:
	if c != j {
		goto aa
	}
	goto P
N:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[145]))))
	if az&6 == 0 {
		goto ae
	}
	goto O
Q:
	Fn20377(m, b+16, d, c)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto c
R:
	base.MemoryCopy(m, b+43, d, c)
	goto S
e:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 2
	aF = 8750
	*(*uint16)(unsafe.Add(a, uint32(b)+42)) = uint16(aF)
	if 98 <= uint32(c) {
		goto af
	}
	if c != 0 {
		goto ag
	}
ah:
	V = base.I64_extend_i32_u(c + 2)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	z = V
	W = 100
ai:
	if uint64(W) <= uint64(z+1) {
		goto aj
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aJ = 34
	*(*uint8)(unsafe.Add(a, uint32(aI+base.I32_wrap_i64(z)))) = uint8(aJ)
	cp = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cp + 1
	goto c
ab:
	Fn20377(m, b+16, d, c)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto c
ac:
	base.MemoryCopy(m, f, d, c)
	goto ad
af:
	Fn20377(m, b+16, d, c)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+32))
	co = *(*int64)(unsafe.Add(a, uint32(b)+24))
	z = cn
	W = co
	goto ai
ag:
	base.MemoryCopy(m, b+44, d, c)
	goto ah
aj:
	Fn20377(m, b+16, 9286291, 1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto c
u:
	J = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = J
	aL = *(*int32)(unsafe.Add(a, uint32(l0)))
	aM = Fn19921(m, aL, k, -1, J, -1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, _consts[143]))
	if aO != 0 {
		goto ak
	}
al:
	aW = *(*int32)(unsafe.Add(a, _consts[144]))
	m.T0[aW].(func(*base.Module, int32))(m, k)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto b
ak:
	aP = *(*int32)(unsafe.Add(a, _consts[146]))
	aQ = m.T0[aP].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = 25702016
	aT = *(*int32)(unsafe.Add(a, _consts[147]))
	*(*int32)(unsafe.Add(a, _consts[147])) = aT - aQ
	aU = 25702052
	aV = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, _consts[148])) = aV - 1
	goto al
D:
	Fn20404(m, b+16, 0)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto E
F:
	cr = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cr - 1
	goto G
H:
	*(*int64)(unsafe.Add(a, uint32(l))) = X - 1
	goto l
I:
	ba = *(*int32)(unsafe.Add(a, _consts[146]))
	bb = m.T0[ba].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = 25702016
	be = *(*int32)(unsafe.Add(a, _consts[147]))
	*(*int32)(unsafe.Add(a, _consts[147])) = be - bb
	bf = 25702052
	bg = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, _consts[148])) = bg - 1
	goto J
d:
	P = t + 1
	if P != l1 {
		t = P
		goto q
	}
	goto y
B:
	if l1 == 2 {
		goto am
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if r == 0 {
		goto f
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	N = bL + base.I32_wrap_i64(r)
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(N-1))))
	if bM&223 == 91 {
		goto f
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if uint64(cs) <= uint64(r) {
		goto an
	}
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r + 1
	bO = 44
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(bO)
f:
	bP = Fn20401(m, e, g, b+16)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto d
am:
	if i&C != 0 {
		goto ao
	}
	Fn20383(m, e, g, l0, 0)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if i&18 != 0 {
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(e)))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(bG+g))))
	if uint32(bH&15) < 11 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	bI = 74
	*(*uint8)(unsafe.Add(a, uint32(v)+19)) = uint8(bI)
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(v)+16)))
	bK = bJ | 2048
	*(*uint16)(unsafe.Add(a, uint32(v)+16)) = uint16(bK)
	goto d
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	bl = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+40)) = uint16(bl)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 100
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	bm = Fn20401(m, e, g, b+16)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	L = 0
	Fn20402(m, b+16, L, L)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if bp != 0 {
		goto n
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	n = bq - 8
	Y = *(*int64)(unsafe.Add(a, uint32(n)))
	if 2 <= uint64(Y) {
		goto ap
	}
	br = *(*int32)(unsafe.Add(a, _consts[143]))
	if br != 0 {
		goto aq
	}
ar:
	bz = *(*int32)(unsafe.Add(a, _consts[144]))
	m.T0[bz].(func(*base.Module, int32))(m, n)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
n:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	bB = 74
	*(*uint8)(unsafe.Add(a, uint32(u)+19)) = uint8(bB)
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(u)+16)))
	bD = bC | 2048
	*(*uint16)(unsafe.Add(a, uint32(u)+16)) = uint16(bD)
	bE = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(bE)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 100
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	goto d
ap:
	*(*int64)(unsafe.Add(a, uint32(n))) = Y - 1
	goto n
aq:
	bs = *(*int32)(unsafe.Add(a, _consts[146]))
	bt = m.T0[bs].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = 25702016
	bw = *(*int32)(unsafe.Add(a, _consts[147]))
	*(*int32)(unsafe.Add(a, _consts[147])) = bw - bt
	bx = 25702052
	by = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, _consts[148])) = by - 1
	goto ar
an:
	Fn20404(m, b+16, 44)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto f
as:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(bX+base.I32_wrap_i64(Z)))) = 1819047278
	cv = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cv + 4
	goto d
C:
	if l1 == 2 {
		goto b
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if s == 0 {
		goto g
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	O = bR + base.I32_wrap_i64(s)
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(O-1))))
	if bS&223 == 91 {
		goto g
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if uint64(ct) <= uint64(s) {
		goto at
	}
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s + 1
	bU = 44
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(bU)
g:
	cu = *(*int64)(unsafe.Add(a, uint32(b)+24))
	Z = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if uint64(Z+4) < uint64(cu) {
		goto as
	}
	Fn20377(m, b+16, 8710061, 4)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto d
at:
	Fn20404(m, b+16, 44)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto g
z:
	Fn20404(m, b+16, 93)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto A
v:
	*(*int64)(unsafe.Add(a, uint32(o))) = aa - 1
	goto j
w:
	b8 = *(*int32)(unsafe.Add(a, _consts[146]))
	b9 = m.T0[b8].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = 25702016
	cc = *(*int32)(unsafe.Add(a, _consts[147]))
	*(*int32)(unsafe.Add(a, _consts[147])) = cc - b9
	cd = 25702052
	ce = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, _consts[148])) = ce - 1
	goto x
}
func Fn21237(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, t, d, a6, U, a7, v, as, at, w, a8, F, G, V, H, W int32
	var a9, I, X, ba, au, av, bb, bc, J, K, Y, h, Z, bd, be, aw int32
	var x, bf, bg, bh, bi, ax, i, aa, bj, bk, ay, y, bl, bm, bn, bo int32
	var az, aA, aB, bp, bq, j, L, br, bs, aC, z, bt, bu, bv, bw, k int32
	var N, bx, by, aD, A, bz, bA, bB, bC, aE, bD, bE, O, bF, bG, bH int32
	var bI, bJ, bK, e, ab, bL, aF, bM, ac, bN, bO, bP, bQ, bR, ad, aG int32
	var bS, bT, bU, bV, bW, B, C, l, P, bX, bY, aH, D, bZ, b0, b1 int32
	var b2, b3, b4, Q, b5, b6, b7, b8, b9, ca, cb, cc, cd, f, ae, ce int32
	var aI, cf, aJ, cg, ch, ci, cj, ck, cl, aK, cm, cn, aL, co, aM, aN int32
	var cp, cq, cr, af, cs, b, ct, cu, R, cv, cw, cx, cy, ag, ah, aO int32
	var cz, cA, cB, cC, aP, cD, cE, cF, ai, cG, aQ, cH, aj, cI, cJ, cK int32
	var cL, cM, g, cN, aR int32
	var ak, u, cO, cP, cQ, aS, cR, n, cS, aT, cT, o, S, cU, cV, c int64
	var cW, cX, p, cY, aU, E, cZ, aV, c0, q, c1, aW, aX, aY, aZ, a0 int64
	var c2, a1 int64
	var c3, c4, r, a2, c5, c6, s, a3, al, am, an, ao, ap float64
	var a4, aq, a5, ar float32
	_, _, _, _, _, _, _, _, _, _ = bi, bo, bw, bC, b2, b6, b9, cc, cB, cE
	T = 0
	ak = 0
	t = m.G0
	d = t + -64
	m.G0 = d
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if a6 == T {
		goto s
	}
	aR = 518
t:
	m.G0 = d - -64
	return aR
s:
	U = 1
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = a7 + U
	u = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = u
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = u
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = u
	v = 0
	if l1 < 2 {
		goto u
	}
	as = l1 - 4
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if as < at {
		goto v
	}
	w = at
w:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	if a8 != 0 {
		goto x
	}
	if w <= 0 {
		goto i
	}
	F = l2 + 16
	G = t + -40
	V = T
y:
	H = *(*int32)(unsafe.Add(a, uint32(F-4)))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(H)+16)))
	if W&8 != 0 {
		goto z
	}
	if W&36 != 0 {
		goto A
	}
	if W&18 == 0 {
		r = float64(0)
		goto j
	}
	c4 = Fn19869(m, H)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	r = c4
j:
	if base.F64_lt(r, float64(0)) != 0 {
		goto B
	}
	a2 = float64(0.9999998807907104)
C:
	a4 = base.F32_demote_f64(r)
	if base.F64_lt(r, base.F64_promote_f32(a4)) != 0 {
		goto D
	}
	aq = a4
E:
	*(*float32)(unsafe.Add(a, uint32(G))) = aq
	I = *(*int32)(unsafe.Add(a, uint32(F)))
	X = int32(*(*uint16)(unsafe.Add(a, uint32(I)+16)))
	if X&8 != 0 {
		goto F
	}
	if X&36 != 0 {
		goto G
	}
	if X&18 == 0 {
		s = float64(0)
		goto k
	}
	c6 = Fn19869(m, I)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	s = c6
k:
	if base.F64_lt(s, float64(0)) != 0 {
		goto H
	}
	a3 = float64(1.0000001192092896)
I:
	a5 = base.F32_demote_f64(s)
	if base.F64_gt(s, base.F64_promote_f32(a5)) != 0 {
		goto J
	}
	ar = a5
K:
	*(*float32)(unsafe.Add(a, uint32(G+4))) = ar
	if base.F32_gt(aq, ar) == 0 {
		goto L
	}
	bb = Fn21238(m, l0, V+1)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	g = bb
b:
	Fn21221(m, l0)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	aR = g
	goto t
l:
	aL = Fn21240(m, l0, t+-48, 0, t+-52)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if aL != 0 {
		g = aL
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aN = Fn21241(m, l0, aM, t+-48, 0)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = Fn21231(m, l0, aM)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if aN != 0 {
		goto M
	}
	af = cq
N:
	if af != 0 {
		g = af
		goto b
	}
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if cs == 0 {
		goto O
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	ct = Fn20025(m, b, 0)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if ct != 0 {
		goto m
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(R)+17)))
	if cv&144 != 0 {
		goto P
	}
	cx = 4
	*(*uint16)(unsafe.Add(a, uint32(R)+16)) = uint16(cx)
	*(*int64)(unsafe.Add(a, uint32(R))) = a0
m:
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if cy != 0 {
		goto Q
	}
R:
	cE = Fn19905(m, b)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	if b == 0 {
		goto S
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if 0 < c2 {
		goto T
	}
U:
	aQ = Fn19915(m, b)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aj
	cI = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+151)) = uint8(cI)
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a1
	cJ = 65282
	*(*uint16)(unsafe.Add(a, uint32(b)+148)) = uint16(cJ)
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aj
	if aQ == aj {
		goto V
	}
n:
	cL = Fn19916(m, ai, aQ)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	g = cL
	goto b
o:
	aK = Fn19916(m, ae, aI)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aZ = *(*int64)(unsafe.Add(a, uint32(cn)+40))
	*(*int64)(unsafe.Add(a, uint32(l3))) = aZ
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aZ
	if aK != 0 {
		g = aK
		goto b
	}
	goto l
W:
	ck = Fn21238(m, l0, 0)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	g = ck
	goto b
h:
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(l)+16)))
	if int64(1)<<(uint(base.I64_extend_i32_u(P))%64)&-6148914691236517206 == 0 {
		goto X
	}
	Q = B
Y:
	if l1 < 2 {
		g = Q
		goto b
	}
	if Q != 0 {
		g = Q
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	if C != 0 {
		goto Z
	}
	aY = E
aa:
	*(*int64)(unsafe.Add(a, uint32(l3))) = aY
	goto l
u:
	E = ak
	B = v
	C = U
	goto h
v:
	w = as
	goto w
i:
	S = 0
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(j)+16)))
	if int64(1)<<(uint(base.I64_extend_i32_u(L))%64)&-6148914691236517206 != S {
		E = S
		B = v
		C = U
		goto h
	}
	if L&36 != 0 {
		goto ab
	}
	if L&8 != 0 {
		goto ac
	}
	if L&18 == 0 {
		c = S
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if br == 0 {
		c = S
		goto c
	}
	bs = m.G0
	aC = 16
	z = bs - aC
	m.G0 = z
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 0
	bt = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(j)+18)))
	bw = Fn20042(m, bt, z+8, bu, bv)
	a = m.M
	cV = *(*int64)(unsafe.Add(a, uint32(z)+8))
	m.G0 = z + aC
	c = cV
c:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = c
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	N = int32(*(*uint16)(unsafe.Add(a, uint32(k)+16)))
	if int64(1)<<(uint(base.I64_extend_i32_u(N))%64)&-6148914691236517206 != 0 {
		goto p
	}
	if N&36 != 0 {
		goto ad
	}
	if N&8 != 0 {
		goto ae
	}
	if N&18 == 0 {
		p = ak
		goto d
	}
	bx = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if bx == 0 {
		p = ak
		goto d
	}
	by = m.G0
	aD = 16
	A = by - aD
	m.G0 = A
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 0
	bz = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(k)+18)))
	bC = Fn20042(m, bz, A+8, bA, bB)
	a = m.M
	cX = *(*int64)(unsafe.Add(a, uint32(A)+8))
	m.G0 = A + aD
	p = cX
d:
	if c != p {
		goto p
	}
	E = c
	B = v
	C = 0
	goto h
af:
	J = l2 + 16
	K = t + -40
	Y = T
ag:
	h = *(*int32)(unsafe.Add(a, uint32(J-4)))
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(h)+16)))
	if Z&36 != 0 {
		goto ah
	}
	if Z&8 != 0 {
		goto ai
	}
	aS = 0
	if Z&18 == 0 {
		n = aS
		goto e
	}
	bd = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if bd == 0 {
		n = aS
		goto e
	}
	be = m.G0
	aw = 16
	x = be - aw
	m.G0 = x
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 0
	bf = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(h)+18)))
	bi = Fn20042(m, bf, x+8, bg, bh)
	a = m.M
	cR = *(*int64)(unsafe.Add(a, uint32(x)+8))
	m.G0 = x + aw
	n = cR
e:
	ax = base.I32_wrap_i64(n)
	*(*int32)(unsafe.Add(a, uint32(K))) = ax
	i = *(*int32)(unsafe.Add(a, uint32(J)))
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(i)+16)))
	if aa&36 != 0 {
		goto aj
	}
	if aa&8 != 0 {
		goto ak
	}
	aT = 0
	if aa&18 == 0 {
		o = aT
		goto f
	}
	bj = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if bj == 0 {
		o = aT
		goto f
	}
	bk = m.G0
	ay = 16
	y = bk - ay
	m.G0 = y
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 0
	bl = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(i)+18)))
	bo = Fn20042(m, bl, y+8, bm, bn)
	a = m.M
	cT = *(*int64)(unsafe.Add(a, uint32(y)+8))
	m.G0 = y + ay
	o = cT
f:
	az = base.I32_wrap_i64(o)
	*(*int32)(unsafe.Add(a, uint32(K+4))) = az
	if ax <= az {
		goto al
	}
	bp = Fn21238(m, l0, Y+1)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	g = bp
	goto b
x:
	if w <= 0 {
		goto i
	}
	goto af
z:
	c3 = *(*float64)(unsafe.Add(a, uint32(H)))
	r = c3
	goto j
A:
	cO = *(*int64)(unsafe.Add(a, uint32(H)))
	r = base.F64_convert_i64_s(cO)
	goto j
a:
	return 0
B:
	a2 = float64(1.0000001192092896)
	goto C
D:
	aq = base.F32_demote_f64(base.F64_mul(r, a2))
	goto E
F:
	c5 = *(*float64)(unsafe.Add(a, uint32(I)))
	s = c5
	goto k
G:
	cP = *(*int64)(unsafe.Add(a, uint32(I)))
	s = base.F64_convert_i64_s(cP)
	goto k
H:
	a3 = float64(0.9999998807907104)
	goto I
J:
	ar = base.F32_demote_f64(base.F64_mul(s, a3))
	goto K
L:
	au = 8
	av = V + 2
	if w <= av {
		goto i
	}
	F = F + au
	G = G + au
	V = av
	goto y
ah:
	cQ = *(*int64)(unsafe.Add(a, uint32(h)))
	n = cQ
	goto e
ai:
	al = *(*float64)(unsafe.Add(a, uint32(h)))
	if base.F64_lt(al, float64(-9.223372036854775e+18)) != 0 {
		goto am
	}
	if base.F64_gt(al, float64(9.223372036854775e+18)) != 0 {
		goto an
	}
	n = base.I64_trunc_sat_f64_s(al)
	goto e
am:
	n = int64(-9223372036854775807 - 1)
	goto e
an:
	n = 9223372036854775807
	goto e
aj:
	cS = *(*int64)(unsafe.Add(a, uint32(i)))
	o = cS
	goto f
ak:
	am = *(*float64)(unsafe.Add(a, uint32(i)))
	if base.F64_lt(am, float64(-9.223372036854775e+18)) != 0 {
		goto ao
	}
	if base.F64_gt(am, float64(9.223372036854775e+18)) != 0 {
		goto ap
	}
	o = base.I64_trunc_sat_f64_s(am)
	goto f
ao:
	o = int64(-9223372036854775807 - 1)
	goto f
ap:
	o = 9223372036854775807
	goto f
al:
	aA = 8
	aB = Y + 2
	if w <= aB {
		goto i
	}
	J = J + aA
	K = K + aA
	Y = aB
	goto ag
ab:
	cU = *(*int64)(unsafe.Add(a, uint32(j)))
	c = cU
	goto c
ac:
	an = *(*float64)(unsafe.Add(a, uint32(j)))
	if base.F64_lt(an, float64(-9.223372036854775e+18)) != 0 {
		goto aq
	}
	if base.F64_gt(an, float64(9.223372036854775e+18)) != 0 {
		goto ar
	}
	c = base.I64_trunc_sat_f64_s(an)
	goto c
aq:
	c = int64(-9223372036854775807 - 1)
	goto c
ar:
	c = 9223372036854775807
	goto c
p:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	bD = Fn20025(m, aE, 0)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bD != 0 {
		goto q
	}
	O = *(*int32)(unsafe.Add(a, uint32(aE)+100))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(O)+17)))
	if bF&144 != 0 {
		goto as
	}
	bH = 4
	*(*uint16)(unsafe.Add(a, uint32(O)+16)) = uint16(bH)
	*(*int64)(unsafe.Add(a, uint32(O))) = c
q:
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	bJ = Fn19905(m, bI)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if e == 0 {
		ad = v
		goto r
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	cY = *(*int64)(unsafe.Add(a, uint32(e)+136))
	if 0 < cY {
		goto at
	}
au:
	aF = Fn19915(m, e)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = ac
	bN = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+151)) = uint8(bN)
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = aU
	bO = 65282
	*(*uint16)(unsafe.Add(a, uint32(e)+148)) = uint16(bO)
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = aU
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = ac
	if aF == ac {
		goto av
	}
aw:
	bQ = Fn19916(m, ab, aF)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	ad = bQ
r:
	aG = 0
	if bJ != 100 {
		E = c
		B = ad
		C = aG
		goto h
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(bS)+92)))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+uint32(_consts[149]))))
	if bU != 5 {
		goto W
	}
	bV = Fn21239(m, l0, c)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	E = c
	B = bV
	C = aG
	goto h
ad:
	cW = *(*int64)(unsafe.Add(a, uint32(k)))
	p = cW
	goto d
ae:
	ao = *(*float64)(unsafe.Add(a, uint32(k)))
	if base.F64_lt(ao, float64(-9.223372036854775e+18)) != 0 {
		goto ax
	}
	if base.F64_gt(ao, float64(9.223372036854775e+18)) != 0 {
		goto ay
	}
	p = base.I64_trunc_sat_f64_s(ao)
	goto d
ax:
	p = int64(-9223372036854775807 - 1)
	goto d
ay:
	p = 9223372036854775807
	goto d
as:
	Fn19920(m, O, c)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto q
at:
	Fn19914(m, ab, e)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto au
av:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+87)))
	if bP == 0 {
		ad = v
		goto r
	}
	goto aw
X:
	if P&36 != 0 {
		goto az
	}
	if P&8 != 0 {
		goto aA
	}
	aV = 0
	if P&18 == 0 {
		q = aV
		goto g
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if bX == 0 {
		q = aV
		goto g
	}
	bY = m.G0
	aH = 16
	D = bY - aH
	m.G0 = D
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 0
	bZ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+18)))
	b2 = Fn20042(m, bZ, D+8, b0, b1)
	a = m.M
	c0 = *(*int64)(unsafe.Add(a, uint32(D)+8))
	m.G0 = D + aH
	q = c0
g:
	b3 = Fn21239(m, l0, q)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	Q = b3
	goto Y
az:
	cZ = *(*int64)(unsafe.Add(a, uint32(l)))
	q = cZ
	goto g
aA:
	ap = *(*float64)(unsafe.Add(a, uint32(l)))
	if base.F64_lt(ap, float64(-9.223372036854775e+18)) != 0 {
		goto aB
	}
	if base.F64_gt(ap, float64(9.223372036854775e+18)) != 0 {
		goto aC
	}
	q = base.I64_trunc_sat_f64_s(ap)
	goto g
aB:
	q = int64(-9223372036854775807 - 1)
	goto g
aC:
	q = 9223372036854775807
	goto g
Z:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	b6 = Fn20025(m, b5, 0)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	b9 = Fn20025(m, b8, 1)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cc = Fn19905(m, cb)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if f != 0 {
		goto aD
	}
aE:
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aX = *(*int64)(unsafe.Add(a, uint32(cj)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aX
	aY = aX
	goto aa
aD:
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	c1 = *(*int64)(unsafe.Add(a, uint32(f)+136))
	if 0 < c1 {
		goto aF
	}
aG:
	aI = Fn19915(m, f)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = aJ
	cg = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+151)) = uint8(cg)
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = aW
	ch = 65282
	*(*uint16)(unsafe.Add(a, uint32(f)+148)) = uint16(ch)
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(f)+64)) = aW
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = aJ
	if aI != 0 {
		goto o
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+87)))
	if ci != 0 {
		goto o
	}
	goto aE
aF:
	Fn19914(m, ae, f)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto aG
M:
	af = aN
	goto N
O:
	g = 0
	goto b
P:
	Fn19920(m, R, a0)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto m
Q:
	ag = l2 + 12
	ah = 0
aH:
	aO = 2
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	cA = *(*int32)(unsafe.Add(a, uint32(ag+cz<<(uint(aO)%32))))
	cB = Fn20031(m, b, ah+aO, cA)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	aP = ah + 1
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(aP) < uint32(cD) {
		ag = ag + 4
		ah = aP
		goto aH
	}
	goto R
S:
	g = 0
	goto b
T:
	Fn19914(m, ai, b)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	goto U
V:
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+87)))
	if cK == 0 {
		g = 0
		goto b
	}
	goto n
	goto n
}
func Fn23594(m *base.Module, l0 int32) {
	a := m.M
	var y, bN, b, bO, f, bP, h, bQ, bR, aD, z, A, bS, B, bT, bU int32
	var bV, bW, bX, C, D, bY, bZ, c, b0, b1, n, o, E, b2, b3, b4 int32
	var aE, b5, F, aF, b6, b7, G, aG, b8, b9, H, aH, ca, cb, I, aI int32
	var cc, cd, J, aJ, ce, cf, K, aK, cg, ch, L, aL, ci, cj, N, aM int32
	var ck, cl, O, aN, cm, cn, P, aO, co, cp, Q, aP, cq, cr, R, aQ int32
	var cs, ct, S, aR, cu, cv, T, aS, cw, cx, U, aT, cy, cz, V, aU int32
	var cA, cB, W, aV, cC, cD, X, aW, cE, cF, Y, aX, cG, cH, Z, aY int32
	var cI, cJ, cK, aa, cL, cM, aZ, k, ab, cN, a0, a1, p, cO, cP, cQ int32
	var ac, cR, cS, q, a2, cT, cU, cV, a3, ad, ae, r, cW, cX, af, cY int32
	var cZ, c0, a4, c1, s, t, a5, a6, i, a7, a8, c2, c3, c4, c5, ag int32
	var c6, c7, c8, c9, ah, ai, a9, ba, aj, bb, bc, da, db, bd, be, bf int32
	var ak, dc, dd, de, al, df, bg, bh, bi, dg, bj, l, d, bk, bl, dh int32
	var e, di, bm, bn, bo, am, bp, bq, br, an, bs, ao, bt, ap, bu, bv int32
	var g, j, u, bw, bx, by, aq, bz, bA, ar, v, bB, as, w, x, at int32
	var bC, bD, bE, bF, bG, dj, dk, bH, bI, dl, dm, dn, au, av, do, dp int32
	var dq, dr, ds, dt, du, dv, aw, ax, ay, dw, dx, az, aA, aB, bJ, bK int32
	var bL, dy, bM, aC, dz int32
	var dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP int64
	var dQ, dR, dS, dT, dU, dV, dW int64
	_, _ = du, dw
	y = 0
	bN = m.G0
	b = bN - 608
	m.G0 = b
	Fn24923(m, y, 16112)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	f = Fn26805(m, 0, 8507061, l0)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	h = Fn26792(m, f, 8549562, 0, l0)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bR <= 0 {
		goto l
	}
	az = b
	aA = f
	aB = h
m:
	if aB == 0 {
		bM = az
		aC = aA
		goto n
	}
	bJ = az
	bK = aA
	bL = aB
o:
	Fn26767(m, bL)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	bM = bJ
	aC = bK
n:
	if aC != 0 {
		goto p
	}
f:
	m.G0 = bM + 608
	return
a:
	return
l:
	aD = *(*int32)(unsafe.Add(a, uint32(h)+108))
	*(*int32)(unsafe.Add(a, _consts[150])) = aD
	z = aD << 2
	A = Fn25405(m, z)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[151])) = A
	if A == 0 {
		goto q
	}
	if z != 0 {
		goto r
	}
s:
	B = Fn25361(m, b+572, l0)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = 25704020
	bU = *(*int32)(unsafe.Add(a, _consts[151]))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = 23909128
	Fn26790(m, f, 8549562, b+552, l0)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	Fn25366(m, b+544, B, l0)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < bX {
		aw = b
		ax = f
		ay = h
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+548))
	D = Fn25405(m, C)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[152])) = D
	if D == 0 {
		goto t
	}
	if C != 0 {
		goto u
	}
v:
	c = Fn25361(m, b+508, l0)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < b1 {
		goto d
	}
	n = -256
w:
	o = b + 500
	E = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(o))) = E
	if E == 0 {
		goto x
	}
	b2 = Fn27955(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = b2
y:
	dA = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dA
	b3 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[154])))
	Fn25364(m, c, b+168, b3 - -64, l0)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	aE = n + 8
	if aE != 0 {
		n = aE
		goto w
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < b5 {
		goto d
	}
	F = b + 492
	aF = 9225414
	*(*int32)(unsafe.Add(a, uint32(F))) = aF
	b6 = Fn27955(m, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = b6
	dB = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dB
	Fn25364(m, c, b+160, 128, l0)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	G = b + 484
	aG = 9225772
	*(*int32)(unsafe.Add(a, uint32(G))) = aG
	b8 = Fn27955(m, aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = b8
	dC = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dC
	Fn25364(m, c, b+152, 129, l0)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	H = b + 476
	aH = 9225479
	*(*int32)(unsafe.Add(a, uint32(H))) = aH
	ca = Fn27955(m, aH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = ca
	dD = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dD
	Fn25364(m, c, b+144, 130, l0)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	I = b + 468
	aI = 9225415
	*(*int32)(unsafe.Add(a, uint32(I))) = aI
	cc = Fn27955(m, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = cc
	dE = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dE
	Fn25364(m, c, b+136, 192, l0)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	J = b + 460
	aJ = 9225471
	*(*int32)(unsafe.Add(a, uint32(J))) = aJ
	ce = Fn27955(m, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ce
	dF = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dF
	Fn25364(m, c, b+128, 258, l0)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	K = b + 452
	aK = 9225491
	*(*int32)(unsafe.Add(a, uint32(K))) = aK
	cg = Fn27955(m, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = cg
	dG = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dG
	Fn25364(m, c, b+120, 259, l0)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	L = b + 444
	aL = 9225642
	*(*int32)(unsafe.Add(a, uint32(L))) = aL
	ci = Fn27955(m, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = ci
	dH = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dH
	Fn25364(m, c, b+112, 258, l0)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	N = b + 436
	aM = 9225629
	*(*int32)(unsafe.Add(a, uint32(N))) = aM
	ck = Fn27955(m, aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = ck
	dI = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dI
	Fn25364(m, c, b+104, 259, l0)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	O = b + 428
	aN = 9225616
	*(*int32)(unsafe.Add(a, uint32(O))) = aN
	cm = Fn27955(m, aN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = cm
	dJ = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dJ
	Fn25364(m, c, b+96, 260, l0)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	P = b + 420
	aO = 9225596
	*(*int32)(unsafe.Add(a, uint32(P))) = aO
	co = Fn27955(m, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = co
	dK = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dK
	Fn25364(m, c, b+88, 261, l0)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	Q = b + 412
	aP = 9225590
	*(*int32)(unsafe.Add(a, uint32(Q))) = aP
	cq = Fn27955(m, aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = cq
	dL = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dL
	Fn25364(m, c, b+80, 262, l0)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	R = b + 404
	aQ = 9225544
	*(*int32)(unsafe.Add(a, uint32(R))) = aQ
	cs = Fn27955(m, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = cs
	dM = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dM
	Fn25364(m, c, b+72, 263, l0)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	S = b + 396
	aR = 9225538
	*(*int32)(unsafe.Add(a, uint32(S))) = aR
	cu = Fn27955(m, aR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = cu
	dN = *(*int64)(unsafe.Add(a, uint32(S)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dN
	Fn25364(m, c, b - -64, 264, l0)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	T = b + 388
	aS = 9225532
	*(*int32)(unsafe.Add(a, uint32(T))) = aS
	cw = Fn27955(m, aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = cw
	dO = *(*int64)(unsafe.Add(a, uint32(T)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dO
	Fn25364(m, c, b+56, 265, l0)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	U = b + 380
	aT = 9225662
	*(*int32)(unsafe.Add(a, uint32(U))) = aT
	cy = Fn27955(m, aT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = cy
	dP = *(*int64)(unsafe.Add(a, uint32(U)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dP
	Fn25364(m, c, b+48, 266, l0)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	V = b + 372
	aU = 9225655
	*(*int32)(unsafe.Add(a, uint32(V))) = aU
	cA = Fn27955(m, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = cA
	dQ = *(*int64)(unsafe.Add(a, uint32(V)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dQ
	Fn25364(m, c, b+40, 267, l0)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	W = b + 364
	aV = 9225648
	*(*int32)(unsafe.Add(a, uint32(W))) = aV
	cC = Fn27955(m, aV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = cC
	dR = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dR
	Fn25364(m, c, b+32, 268, l0)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	X = b + 356
	aW = 9225635
	*(*int32)(unsafe.Add(a, uint32(X))) = aW
	cE = Fn27955(m, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = cE
	dS = *(*int64)(unsafe.Add(a, uint32(X)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dS
	Fn25364(m, c, b+24, 269, l0)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	Y = b + 348
	aX = 9225622
	*(*int32)(unsafe.Add(a, uint32(Y))) = aX
	cG = Fn27955(m, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = cG
	dT = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dT
	Fn25364(m, c, b+16, 270, l0)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	Z = b + 340
	aY = 9225602
	*(*int32)(unsafe.Add(a, uint32(Z))) = aY
	cI = Fn27955(m, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = cI
	dU = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dU
	Fn25364(m, c, b+8, 271, l0)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < cK {
		goto d
	}
	aa = Fn26792(m, f, 8507067, 0, l0)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cM <= 0 {
		goto z
	}
A:
	if aa != 0 {
		goto h
	}
d:
	du = Fn25362(m, c)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	aw = b
	ax = f
	ay = h
g:
	dw = Fn25362(m, B)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	az = aw
	aA = ax
	aB = ay
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	bJ = b
	bK = f
	bL = h
	goto o
r:
	base.MemoryFill(m, A, int32(0), z)
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	aw = b
	ax = f
	ay = h
	goto g
u:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+544))
	base.MemoryCopy(m, D, bZ, C)
	goto v
x:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 0
	goto y
h:
	Fn26767(m, aa)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	goto h
z:
	aZ = *(*int32)(unsafe.Add(a, uint32(aa)+108))
	k = aZ << 2
	ab = Fn25405(m, k)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[155])) = ab
	if ab == 0 {
		goto i
	}
	a0 = 0
	a1 = base.B2i32(k == a0)
	if a1 == a0 {
		goto B
	}
C:
	p = Fn25405(m, k)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[156])) = p
	if p == 0 {
		goto i
	}
	if a1 == 0 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = 0
	dV = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dV
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 512
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = p
	cP = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 23909204
	Fn26790(m, f, 8507067, b+304, l0)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	ac = Fn26784(m, 9132303, 8994915, l0)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cS <= 0 {
		goto F
	}
G:
	if ac != 0 {
		goto H
	}
I:
	goto A
B:
	base.MemoryFill(m, ab, int32(0), k)
	goto C
D:
	base.MemoryFill(m, p, int32(0), k)
	goto E
F:
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+268)) = uint8(q)
	a2 = 8
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = b + 272
	*(*uint8)(unsafe.Add(a, uint32(b)+220)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = b + 224
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 23909292
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = b + 208
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = b + 256
	Fn26788(m, ac, 8473379, b+196, l0)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < cU {
		goto b
	}
	cV = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if 0 < cV {
		goto J
	}
K:
	s = 0
	t = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if t <= s {
		ak = s
		goto j
	}
	a5 = t & 3
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if 4 <= uint32(t) {
		goto L
	}
	a9 = s
	ba = y
M:
	aj = a6 + ba<<2
	bb = a9
	bc = a5
N:
	da = *(*int32)(unsafe.Add(a, uint32(aj)))
	db = *(*int32)(unsafe.Add(a, uint32(da)+52))
	bd = 1
	be = bb + db + bd
	bf = bc - bd
	if bf != 0 {
		aj = aj + 4
		bb = be
		bc = bf
		goto N
	}
	ak = be
j:
	dc = Fn25405(m, ak)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[157])) = dc
	de = *(*int32)(unsafe.Add(a, uint32(b)+208))
	al = Fn25405(m, de<<2)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[158])) = al
	bg = *(*int32)(unsafe.Add(a, _consts[157]))
	if al != 0 {
		goto O
	}
	bh = 0
P:
	if bh == 0 {
		goto Q
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, _consts[159])) = bi
	if 0 < bi {
		goto R
	}
S:
	Fn25366(m, b+180, c, l0)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < dn {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+184))
	av = Fn25405(m, au)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[160])) = av
	if av == 0 {
		goto T
	}
	if au == 0 {
		goto b
	}
	dp = *(*int32)(unsafe.Add(a, uint32(b)+180))
	base.MemoryCopy(m, av, dp, au)
b:
	Fn23597(m, b+208)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	Fn23597(m, b+256)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto G
J:
	a3 = 0
	ad = a3
	ae = a3
U:
	r = b + 188
	cW = *(*int32)(unsafe.Add(a, uint32(b)+260))
	cX = *(*int32)(unsafe.Add(a, uint32(cW+ad)))
	af = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(r))) = af
	if af == 0 {
		goto V
	}
	cY = Fn27955(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = cY
W:
	dW = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dW
	Fn25364(m, c, b, ae+51200, l0)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < c0 {
		goto b
	}
	a4 = ae + 1
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if a4 < c1 {
		ad = ad + 4
		ae = a4
		goto U
	}
	goto K
V:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 0
	goto W
L:
	i = a6
	a7 = s
	a8 = y
X:
	c2 = *(*int32)(unsafe.Add(a, uint32(i+12)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+52))
	c4 = *(*int32)(unsafe.Add(a, uint32(i+8)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+52))
	ag = 4
	c6 = *(*int32)(unsafe.Add(a, uint32(i+ag)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+52))
	c8 = *(*int32)(unsafe.Add(a, uint32(i)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+52))
	ah = c3 + (c5 + (c7 + (a7 + c9))) + ag
	ai = a8 + ag
	if t&2147483644 != ai {
		i = i + 16
		a7 = ah
		a8 = ai
		goto X
	}
	if a5 == 0 {
		ak = ah
		goto j
	}
	a9 = ah
	ba = ai
	goto M
O:
	bh = bg
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	goto b
R:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+212))
	bj = 0
	l = bj
	d = bg
	bk = dg
	bl = bj
Y:
	*(*int32)(unsafe.Add(a, uint32(l+al))) = d
	dh = *(*int32)(unsafe.Add(a, uint32(l+bk)))
	e = *(*int32)(unsafe.Add(a, uint32(dh)))
	if (e^d)&3 != 0 {
		goto Z
	}
	if e&3 == 0 {
		g = e
		j = d
		goto e
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bm)
	if bm == 0 {
		goto c
	}
	bn = 1
	bo = d + bn
	am = e + bn
	if am&3 == 0 {
		goto aa
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	*(*uint8)(unsafe.Add(a, uint32(bo))) = uint8(bp)
	if bp == 0 {
		goto c
	}
	bq = 2
	br = d + bq
	an = e + bq
	if an&3 == 0 {
		goto ab
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	*(*uint8)(unsafe.Add(a, uint32(br))) = uint8(bs)
	if bs == 0 {
		goto c
	}
	ao = 3
	bt = d + ao
	ap = e + ao
	if ap&ao == 0 {
		goto ac
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	*(*uint8)(unsafe.Add(a, uint32(bt))) = uint8(bu)
	if bu == 0 {
		goto c
	}
	bv = 4
	g = e + bv
	j = d + bv
e:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	bw = -2139062144
	if (16843008-u|u)&bw != bw {
		as = g
		w = u
		x = j
		goto k
	}
	bx = g
	by = u
	aq = j
ad:
	*(*int32)(unsafe.Add(a, uint32(aq))) = by
	bz = 4
	bA = aq + bz
	ar = bx + bz
	v = *(*int32)(unsafe.Add(a, uint32(ar)))
	bB = -2139062144
	if (16843008-v|v)&bB == bB {
		bx = ar
		by = v
		aq = bA
		goto ad
	}
	as = ar
	w = v
	x = bA
k:
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(w)
	if w&255 == 0 {
		goto c
	}
	at = as + 1
	bC = x
ae:
	bD = 1
	bE = bC + bD
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	*(*uint8)(unsafe.Add(a, uint32(bE))) = uint8(bF)
	if bF != 0 {
		at = at + bD
		bC = bE
		goto ae
	}
c:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+212))
	dj = *(*int32)(unsafe.Add(a, uint32(bG+l)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+52))
	bH = 1
	bI = bl + bH
	dl = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if bI < dl {
		l = l + 4
		d = d + dk + bH
		bk = bG
		bl = bI
		goto Y
	}
	goto S
Z:
	di = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	as = e
	w = di
	x = d
	goto k
aa:
	g = am
	j = bo
	goto e
ab:
	g = an
	j = br
	goto e
ac:
	g = ap
	j = bt
	goto e
T:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	goto b
H:
	Fn26767(m, ac)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto I
p:
	Fn26767(m, aC)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn24038(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, bB, b, bC, ak, bD, bE, bF, bG, J, bH, bI, bJ, bK, q, al int32
	var bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, am, bY, bZ int32
	var b0, b1, an, j, k, l, K, d, e, ao, v, b2, T, ap, aq, U int32
	var b3, V, ar, b4, as, at, L, au, b5, b6, av, b7, w, N, W, X int32
	var x, aw, ax, ay, b8, az, aA, Y, aB, aC, aD, b9, ca, aE, cb, y int32
	var O, Z, aF, aG, aH, aa, cc, aI, cd, P, aJ, ce, cf, aK, aL, aM int32
	var cg, ch, ci, aN, cj, ck, cl, cm, ab, aO, cn, co, cp, cq, ac, Q int32
	var aP, cr, cs, ct, cu, cv, cw, aQ, cx, aR, cy, z, ad, cz, ae, aS int32
	var cA, cB, cC, A, cD, cE, cF, aT, cG, aU, B, af, cH, ag, aV, cI int32
	var cJ, cK, f, cL, R, cM, C, cN, cO, cP, aW, cQ, S, cR, r, aX int32
	var g, cS, cT, cU, cV, cW, cX, cY, cZ, c0, aY, c1, aZ, a0, c2, D int32
	var a1, c3, c4, a2, c5, ah, a3, c6, c7, c8, c9, da, n, a4, db, dc int32
	var dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, a5, dr int32
	var ds, dt, du, a6, dv, a7, a8, dw, dx, dy, dz, dA, E, F, s, a9 int32
	var h, dB, dC, dD, dE, dF, dG, dH, dI, dJ, ba, dK, bb, bc, dL, G int32
	var bd, dM, dN, be, dO, ai, bf, dP, dQ, dR, dS, dT, o, bg, dU, dV int32
	var dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, bh, ea int32
	var eb, ec, ed, bi, ee, bj, bk, ef, eg, eh, ei, ej, t, H, u, bl int32
	var i, ek, el, em, en, eo, ep, eq, er, es, bm, et, bn, bo, eu, I int32
	var bp, ev, ew, bq, ex, aj, br, ey, ez, eA, eB, eC, p, bs, eD, eE int32
	var eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, bt, eT int32
	var eU, eV, eW, bu, bv, bw, eX, bx, eY, eZ, e0, e1, e2, by, bz, bA int32
	var e3, e4, e5, e6, e7 int32
	_, _, _, _ = b5, b9, ce, cO
	c = 0
	bB = m.G0
	b = bB - 160
	m.G0 = b
	bC = *(*int32)(unsafe.Add(a, uint32(l4)))
	if c < bC {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	if 3 < uint32(ak) {
		j = c
		k = c
		l = c
		goto b
	}
	if ak == 1 {
		j = c
		k = c
		l = c
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l2)+180))
	bE = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	bF = Fn23710(m, bD, bE)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if bF == 0 {
		j = c
		k = c
		l = c
		goto b
	}
	J = 1
	bH = *(*int32)(unsafe.Add(a, uint32(l2)+184))
	bI = *(*int32)(unsafe.Add(a, uint32(l3)+184))
	bJ = Fn23710(m, bH, bI)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ == 0 {
		j = c
		k = c
		l = J
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+184))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	switch al {
	case 0:
		goto p
	default:
		am = al
	case 2:
		goto q
	}
r:
	if am == 3 {
		goto s
	}
	an = c
t:
	j = an
	k = 1
	l = J
b:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = K
	d = l1 + 4
	e = l0 + 948
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(e)+8)))
	v = base.I32_extend16_s(ao)
	if ao&17 != 0 {
		T = K
		goto f
	}
	if v&2 != 0 {
		T = l0 + 958
		goto f
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	T = b2
f:
	ap = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aq = v >> 5
	if v < 0 {
		goto u
	}
	U = aq
v:
	if U != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 5
	aM = 0
y:
	cg = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < cg {
		goto e
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ci = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if j == 0 {
		goto z
	}
	ab = K
A:
	if k == 0 {
		goto B
	}
	ac = ab
C:
	Q = aM - (ci + ch)
	if l == 0 {
		goto D
	}
	if ac == 0 {
		f = Q
		goto c
	}
E:
	cv = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aQ = l1 + 8
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if cx != 0 {
		goto F
	}
	aR = aQ
G:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+144))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(cv<<1+aR+cy<<1))))
	ad = 0
	if z < ad {
		ae = ad
		goto g
	}
	if uint32(z) <= 255 {
		goto H
	}
	if 27 < uint32(z-8206) {
		ae = ad
		goto g
	}
	ae = base.B2i32(uint32(z-8232) < 4294967272)
g:
	aS = ae
I:
	if aS == 0 {
		goto J
	}
	A = Q
K:
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	cE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if cF != 0 {
		goto L
	}
	aT = aQ
M:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+144))
	aU = 1
	B = int32(*(*uint16)(unsafe.Add(a, uint32(cD<<1+aT+cG<<(uint(aU)%32)+A<<(uint(aU)%32)-2))))
	af = 0
	if B < af {
		ag = af
		goto h
	}
	if uint32(B) <= 255 {
		goto N
	}
	if 27 < uint32(B-8206) {
		ag = af
		goto h
	}
	ag = base.B2i32(uint32(B-8232) < 4294967272)
h:
	aV = ag
O:
	if aV != 0 {
		f = A
		goto c
	}
	cI = *(*int32)(unsafe.Add(a, uint32(b)+144))
	cJ = Fn23212(m, d, cI+A, 32, 0, l4)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	f = cJ + A
c:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+144))
	R = Fn23631(m, l2+4, l1+288, d, cL, l4)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	C = b + 8
	*(*int64)(unsafe.Add(a, uint32(C)+124)) = 20
	cN = 0
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(cN)
	cO = Fn23631(m, l3+4, l1+352, C, 0, l4)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	aW = f + R
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	S = Fn23217(m, d, aW+cQ, C, l4)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)+188))
	if j != 0 {
		goto P
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	dr = *(*int32)(unsafe.Add(a, uint32(r)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+8))
	dt = m.T0[ds].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, r, d, a5, a5+R, l4)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l3)+188))
	dv = *(*int32)(unsafe.Add(a, uint32(b)+144))
	a7 = dt + R
	a8 = dv + (a7 + f)
	dw = *(*int32)(unsafe.Add(a, uint32(b)+140))
	dx = *(*int32)(unsafe.Add(a, uint32(a6)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+8))
	dz = m.T0[dy].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, a6, d, a8, a8+(dw+S), l4)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	E = a7
	F = dz + S
Q:
	s = *(*int32)(unsafe.Add(a, uint32(l2)+184))
	if k != 0 {
		goto R
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+144))
	ea = *(*int32)(unsafe.Add(a, uint32(s)))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+8))
	ec = m.T0[eb].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, s, d, bh, bh+E, l4)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l3)+184))
	ee = *(*int32)(unsafe.Add(a, uint32(b)+144))
	bj = ec + E
	bk = ee + (bj + f)
	ef = *(*int32)(unsafe.Add(a, uint32(b)+140))
	eg = *(*int32)(unsafe.Add(a, uint32(bi)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+8))
	ei = m.T0[eh].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, bi, d, bk, bk+(ef+F), l4)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	t = bj
	H = ei + F
S:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+180))
	if l != 0 {
		goto T
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+144))
	eT = *(*int32)(unsafe.Add(a, uint32(u)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+8))
	eV = m.T0[eU].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, u, d, bt, bt+t, l4)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	bv = eV + t
	bw = bv + f
	eX = *(*int32)(unsafe.Add(a, uint32(b)+144))
	bx = bw + eX
	eY = *(*int32)(unsafe.Add(a, uint32(b)+140))
	eZ = *(*int32)(unsafe.Add(a, uint32(bu)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+8))
	e1 = m.T0[e0].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, bu, d, bx, bx+(eY+H), l4)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	by = bw
	bz = bv
	bA = e1 + H
U:
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn23233(m, l1, 4098, 0, e3, bz, l4)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn23233(m, l1, 4098, 1, by+e5, bA, l4)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	Fn23206(m, C)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
e:
	m.G0 = b + 160
	return
a:
	return
d:
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	am = bX
	goto r
p:
	bT = *(*int32)(unsafe.Add(a, uint32(q)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+16))
	bV = m.T0[bU].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if 2 <= bV {
		goto d
	}
	j = c
	k = c
	l = J
	goto b
q:
	bL = *(*int32)(unsafe.Add(a, uint32(q)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+24))
	bN = m.T0[bM].(func(*base.Module, int32, int32) int32)(m, q, 39)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if bN != 0 {
		goto d
	}
	bP = *(*int32)(unsafe.Add(a, uint32(q)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+24))
	bR = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, q, 40)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR != 0 {
		goto d
	}
	j = c
	k = c
	l = J
	goto b
s:
	bY = *(*int32)(unsafe.Add(a, uint32(l2)+188))
	bZ = *(*int32)(unsafe.Add(a, uint32(l3)+188))
	b0 = Fn23710(m, bY, bZ)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	an = b0
	goto t
V:
	V = l0 + 952
	if U != 1 {
		goto W
	}
	L = 65535
X:
	au = 0
	b5 = Fn23215(m, d, au, V, 2, L-254, au, l4)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	av = int32(*(*int16)(unsafe.Add(a, uint32(e)+8)))
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	w = L - 253
	N = av
	W = b7
	X = av >> 5
	x = L - 256
Y:
	if N < 0 {
		goto Z
	}
	aw = X
aa:
	if uint32(aw) <= uint32(w) {
		goto ab
	}
	ax = 1
	ay = w + ax
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if N&2 != 0 {
		goto ac
	}
	az = b8
ad:
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(w<<(uint(ax)%32)+az))))
	if uint32(aA) < 256 {
		y = ay
		O = x
		Z = N
		aF = W
		aG = X
		goto ae
	}
	Y = ay
	aB = aA
af:
	aC = aB - 256
	aD = aC + Y
	b9 = Fn23215(m, d, x, V, Y, aD, 0, l4)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	aE = int32(*(*int16)(unsafe.Add(a, uint32(e)+8)))
	cb = *(*int32)(unsafe.Add(a, uint32(e)+12))
	y = aD + 1
	O = x + aC
	Z = aE
	aF = cb
	aG = aE >> 5
ae:
	aH = 0
	if Z < aH {
		goto ag
	}
	aa = aG
ah:
	if aa != y {
		goto ai
	}
	aK = O
	aL = aH
aj:
	*(*int32)(unsafe.Add(a, uint32(b+144))) = x
	*(*int32)(unsafe.Add(a, uint32(b+140))) = aL
	aM = aK
	goto y
u:
	U = ap
	goto v
w:
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	if b3 == 2 {
		goto V
	}
	goto x
W:
	ar = 2
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if v&ar != 0 {
		goto ak
	}
	as = b4
al:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(as)+2)))
	if uint32(at) < 256 {
		w = ar
		N = v
		W = ap
		X = aq
		x = 0
		goto Y
	}
	L = at
	goto X
ak:
	as = l0 + 958
	goto al
Z:
	aw = W
	goto aa
ab:
	Y = w + 1
	aB = 65535
	goto af
ac:
	az = l0 + 958
	goto ad
ag:
	aa = aF
	goto ah
ai:
	if uint32(y) < uint32(aa) {
		goto am
	}
	P = 65279
an:
	aJ = y + 1
	ce = Fn23215(m, d, O, V, aJ, aJ+P, 0, l4)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	aK = O + P
	aL = P
	goto aj
am:
	cc = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if Z&2 != 0 {
		goto ao
	}
	aI = cc
ap:
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1+aI))))
	P = cd - 256
	goto an
ao:
	aI = l0 + 958
	goto ap
z:
	aN = *(*int32)(unsafe.Add(a, uint32(l2)+188))
	cj = *(*int32)(unsafe.Add(a, uint32(aN)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+16))
	cl = m.T0[ck].(func(*base.Module, int32) int32)(m, aN)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	ab = base.B2i32(0 < cl)
	goto A
B:
	aO = *(*int32)(unsafe.Add(a, uint32(l2)+184))
	cn = *(*int32)(unsafe.Add(a, uint32(aO)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+16))
	cp = m.T0[co].(func(*base.Module, int32) int32)(m, aO)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	ac = ab | base.B2i32(0 < cp)
	goto C
D:
	aP = *(*int32)(unsafe.Add(a, uint32(l2)+180))
	cr = *(*int32)(unsafe.Add(a, uint32(aP)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+16))
	ct = m.T0[cs].(func(*base.Module, int32) int32)(m, aP)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if ac|base.B2i32(0 < ct) != 0 {
		goto E
	}
	f = Q
	goto c
F:
	aR = cw
	goto G
H:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[161]))))
	aS = int32(uint32(cz)>>2) & 1
	goto I
J:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+144))
	cB = Fn23212(m, d, cA, 32, 0, l4)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	A = cB + Q
	goto K
L:
	aT = cE
	goto M
N:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[161]))))
	aV = int32(uint32(cH)>>2) & 1
	goto O
P:
	aX = *(*int32)(unsafe.Add(a, uint32(l3)+188))
	g = b + 148
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	cS = *(*int32)(unsafe.Add(a, uint32(r)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+28))
	m.T0[cT].(func(*base.Module, int32, int32))(m, r, g)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(g)))
	if cV == 0 {
		n = r
		goto i
	}
	cW = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(aX)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+28))
	m.T0[cY].(func(*base.Module, int32, int32))(m, aX, g)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if c0 == 0 {
		n = r
		goto i
	}
	aY = l0 + 1480
	c1 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aZ = 5
	a0 = *(*int32)(unsafe.Add(a, uint32(aY)+48))
	if a0 <= 0 {
		ah = aZ
		goto j
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(aY)))
	D = c2
	a1 = a0
aq:
	c3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if cW == c3 {
		goto ar
	}
as:
	a2 = a1 - 1
	if a2 != 0 {
		D = D + 12
		a1 = a2
		goto aq
	}
	ah = aZ
j:
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	c6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(a3)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+8))
	c9 = m.T0[c8].(func(*base.Module, int32, int32, int32) int32)(m, a3, c6, ah)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	n = c9
i:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	db = *(*int32)(unsafe.Add(a, uint32(b)+140))
	dc = *(*int32)(unsafe.Add(a, uint32(n)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+8))
	de = m.T0[dd].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, n, d, a4, db+(a4+(S+aW)), l4)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = de + dg
	dh = *(*int32)(unsafe.Add(a, uint32(n)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	dj = m.T0[di].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	dl = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dj + dl
	dm = *(*int32)(unsafe.Add(a, uint32(n)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+12))
	do = m.T0[dn].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	dq = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dq - do
	E = R
	F = S
	goto Q
at:
	c5 = *(*int32)(unsafe.Add(a, uint32(D+8)))
	ah = c5
	goto j
ar:
	c4 = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if c4 == c1 {
		goto at
	}
	goto as
R:
	a9 = *(*int32)(unsafe.Add(a, uint32(l3)+184))
	h = b + 148
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	dB = *(*int32)(unsafe.Add(a, uint32(s)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+28))
	m.T0[dC].(func(*base.Module, int32, int32))(m, s, h)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	dE = *(*int32)(unsafe.Add(a, uint32(h)))
	if dE == 0 {
		o = s
		goto k
	}
	dF = *(*int32)(unsafe.Add(a, uint32(h)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(a9)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+28))
	m.T0[dH].(func(*base.Module, int32, int32))(m, a9, h)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if dJ == 0 {
		o = s
		goto k
	}
	ba = l0 + 1480
	dK = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bb = 5
	bc = *(*int32)(unsafe.Add(a, uint32(ba)+48))
	if bc <= 0 {
		ai = bb
		goto l
	}
	dL = *(*int32)(unsafe.Add(a, uint32(ba)))
	G = dL
	bd = bc
au:
	dM = *(*int32)(unsafe.Add(a, uint32(G)))
	if dF == dM {
		goto av
	}
aw:
	be = bd - 1
	if be != 0 {
		G = G + 12
		bd = be
		goto au
	}
	ai = bb
l:
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	dP = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(bf)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+8))
	dS = m.T0[dR].(func(*base.Module, int32, int32, int32) int32)(m, bf, dP, ai)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	o = dS
k:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+144))
	dU = *(*int32)(unsafe.Add(a, uint32(b)+140))
	dV = *(*int32)(unsafe.Add(a, uint32(o)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+8))
	dX = m.T0[dW].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, o, d, bg, dU+(bg+(f+F+E)), l4)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dX + dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(o)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+12))
	d2 = m.T0[d1].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d2 + d4
	d5 = *(*int32)(unsafe.Add(a, uint32(o)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+12))
	d7 = m.T0[d6].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d9 - d7
	t = E
	H = F
	goto S
ax:
	dO = *(*int32)(unsafe.Add(a, uint32(G+8)))
	ai = dO
	goto l
av:
	dN = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if dN == dK {
		goto ax
	}
	goto aw
T:
	bl = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	i = b + 148
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	ek = *(*int32)(unsafe.Add(a, uint32(u)))
	el = *(*int32)(unsafe.Add(a, uint32(ek)+28))
	m.T0[el].(func(*base.Module, int32, int32))(m, u, i)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	en = *(*int32)(unsafe.Add(a, uint32(i)))
	if en == 0 {
		p = u
		goto m
	}
	eo = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ep = *(*int32)(unsafe.Add(a, uint32(bl)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+28))
	m.T0[eq].(func(*base.Module, int32, int32))(m, bl, i)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	es = *(*int32)(unsafe.Add(a, uint32(i)))
	if es == 0 {
		p = u
		goto m
	}
	bm = l0 + 1480
	et = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bn = 5
	bo = *(*int32)(unsafe.Add(a, uint32(bm)+48))
	if bo <= 0 {
		aj = bn
		goto n
	}
	eu = *(*int32)(unsafe.Add(a, uint32(bm)))
	I = eu
	bp = bo
ay:
	ev = *(*int32)(unsafe.Add(a, uint32(I)))
	if eo == ev {
		goto az
	}
o:
	bq = bp - 1
	if bq != 0 {
		I = I + 12
		bp = bq
		goto ay
	}
	aj = bn
n:
	br = *(*int32)(unsafe.Add(a, uint32(i)))
	ey = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(br)))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+8))
	eB = m.T0[eA].(func(*base.Module, int32, int32, int32) int32)(m, br, ey, aj)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	p = eB
m:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+144))
	eD = *(*int32)(unsafe.Add(a, uint32(b)+140))
	eE = *(*int32)(unsafe.Add(a, uint32(p)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+8))
	eG = m.T0[eF].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, p, d, bs, eD+(bs+(f+H+t)), l4)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	eI = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eG + eI
	eJ = *(*int32)(unsafe.Add(a, uint32(p)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+12))
	eL = m.T0[eK].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	eN = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eL + eN
	eO = *(*int32)(unsafe.Add(a, uint32(p)))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+12))
	eQ = m.T0[eP].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	eS = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eS - eQ
	by = f + t
	bz = t
	bA = H
	goto U
aA:
	ex = *(*int32)(unsafe.Add(a, uint32(I+8)))
	aj = ex
	goto n
az:
	ew = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if ew == et {
		goto aA
	}
	goto o
	goto o
}
func Fn25493(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var E, h0, d, h1, cE, ej, ek, cF, cG, el, l, em, aZ, a0, cH, a1 int32
	var cI, cJ, en, F, a2, a3, a4, h2, eo, ep, eq, er, G, es, cK, et int32
	var eu, h3, ev, aq, ar, ew, ex, h4, h5, h6, ey, n, a5, a6, cL, a7 int32
	var cM, cN, ez, H, a8, a9, ba, h7, eA, eB, eC, eD, I, eE, cO, eF int32
	var eG, h8, eH, as, at, bb, bc, eI, eJ, eK, e, i, f, o, g, h9 int32
	var eL, eM, cP, cQ, eN, p, eO, bd, be, cR, bf, cS, cT, eP, J, bg int32
	var bh, bi, ia, eQ, eR, eS, eT, K, eU, cU, eV, eW, ib, eX, au, L int32
	var eY, eZ, s, ic, t, id, ie, ig, e0, e1, e2, ih, N, e3, e4, q int32
	var bj, bk, cV, bl, cW, cX, e5, O, bm, bn, bo, ii, e6, e7, e8, e9 int32
	var P, fa, cY, fb, fc, ij, fd, av, aw, bp, cZ, fe, ik, il, im, in int32
	var bq, ax, c0, c1, c2, ff, fg, fh, io, ip, iq, ir, c, is, it, iu int32
	var c3, c4, fi, c5, c6, fj, fk, br, bs, c7, bt, c8, c9, fl, Q, bu int32
	var bv, bw, iv, fm, fn, fo, fp, R, fq, da, fr, fs, iw, ft, ay, az int32
	var fu, db, dc, fv, fw, bx, by, dd, bz, de, df, fx, S, bA, bB, bC int32
	var ix, fy, fz, fA, fB, T, fC, dg, fD, fE, iy, fF, aA, U, fG, fH int32
	var u, iz, v, iA, iB, iC, fI, fJ, fK, iD, V, dh, fL, bD, bE, di int32
	var bF, dj, dk, fM, W, bG, bH, bI, iE, fN, fO, fP, fQ, X, fR, dl int32
	var fS, fT, iF, fU, aB, aC, fV, bJ, bK, dm, bL, dn, do, fW, Y, bM int32
	var bN, bO, iG, fX, fY, fZ, f0, Z, f1, dp, f2, f3, iH, f4, aD, aE int32
	var iI, aF, bP, dq, bQ, dr, ds, f5, aa, bR, bS, bT, iJ, f6, f7, f8 int32
	var f9, ab, ga, dt, gb, gc, iK, gd, aG, aH, iL, ge, gf, w, iM, x int32
	var iN, iO, iP, gg, gh, gi, iQ, aI, du, gj, dv, dw, dx, aJ, iR, iS int32
	var iT, gk, iU, dy, iV, b, iW, iX, iY, dz, gl, gm, iZ, i0, dA, i1 int32
	var i2, bU, gn, gp, gq, i3, gr, dB, dC, gs, bV, bW, dD, bX, dE, dF int32
	var gt, ac, bY, bZ, b0, i4, gu, gv, gw, gx, ad, gy, dG, gz, gA, i5 int32
	var gB, aK, aL, gC, b1, b2, dH, b3, dI, dJ, gD, ae, b4, b5, b6, i6 int32
	var gE, gF, gG, gH, af, gI, dK, gJ, gK, i7, gL, aM, aN, dL, gM, gN int32
	var aO, dM, gO, b7, b8, dN, b9, dO, dP, gP, ag, ca, cb, cc, i8, gQ int32
	var gR, gS, gT, ah, gU, dQ, gV, gW, i9, gX, aP, aQ, ja, jb, jc, dR int32
	var gY, dS, dT, gZ, cd, ce, dU, cf, dV, dW, g0, ai, cg, ch, ci, jd int32
	var g1, g2, g3, g4, aj, g5, dX, g6, g7, je, g8, aR, aS, g9, jf, aT int32
	var cj, dY, ck, dZ, jg, ak, cl, cm, cn, jh, ha, ji, hb, al, hc, d0 int32
	var hd, he, jj, hf, hg, hh, y, jk, z, jl, jm, jn, hi, hj, hk, jo int32
	var aU, d1, aV, d2, hl, jp, jq, aW, co, d3, cp, d4, jr, am, cq, cr int32
	var cs, js, hm, jt, hn, an, ho, d5, hp, hq, ju, d6, hr, A, jv, B int32
	var jw, jx, jy, hs, ht, hu, jz, r, hv, d7, ct, hw, jA, jB, jC, aX int32
	var cu, d8, cv, d9, jD, ao, cw, cx, cy, jE, hx, jF, hy, ap, hz, ea int32
	var hA, hB, jG, hC, hD, hE, C, jH, D, jI, jJ, jK, hF, hG, hH, jL int32
	var aY, eb, hI, ec, cz, hJ, hK, hL, jM, jN, jO, jP, jQ, jR, cA, ed int32
	var ee, jS, jT, hM, jU, jV, hN, jW, jX, hO, hP, ef, jY, jZ, j0, hQ int32
	var eg, j1, j2, hR, j3, hS, j4, hT, hU, hV, j5, j6, j7, hW, cB, hX int32
	var j, h, k, hY, cC, j8, j9 int32
	var ka, eh, hZ, cD, ei int64
	_, _, _, _ = jj, ju, jG, j8
	E = 0
	h0 = m.G0
	d = h0 - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = E
	h1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = h1
	ka = *(*int64)(unsafe.Add(a, uint32(l0)+12))
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = ka
	cE = -1
	ej = *(*int32)(unsafe.Add(a, uint32(l1)))
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(ej))))
	if ek == E {
		bb = cE
		bc = E
		goto P
	}
	cF = ej + 1
	cG = ek
aH:
	el = int32(*(*uint8)(unsafe.Add(a, uint32(cF))))
	if el == 0 {
		goto aI
	}
	ey = cG & 255
	n = d + 12
	a5 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if a5 == 0 {
		goto aJ
	}
	a6 = a5 + 1
	cL = int32(uint32(ey)>>23)&256 + ey
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	cM = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if 0 <= cM {
		goto aK
	}
	if 16 <= uint32(a7) {
		goto aL
	}
	eF = a7
	eG = a6
aM:
	h8 = Fn25358(m, n, eG, eF, cL)
	a = m.M
	at = h8
t:
	if at&1 != 0 {
		cF = cF + 1
		cG = el
		goto aH
	}
	bb = cE
	bc = E
P:
	if 0 < l3 {
		eh = 0
		eI = bb
		eJ = bc
		goto ay
	}
	cC = -224
Q:
	j8 = Fn23371(m, d+12)
	a = m.M
	j9 = m.ExcPending
	if j9 != 0 {
		goto b
	}
	m.G0 = d + 32
	return cC
ay:
	eK = -1
	e = l4
	i = eK
	f = eK
	o = E
aN:
	g = *(*int32)(unsafe.Add(a, uint32(l2+o<<2)))
	if eJ == 0 {
		bp = eI
		goto az
	}
	if o != 0 {
		goto aO
	}
aP:
	eL = *(*int32)(unsafe.Add(a, uint32(g)))
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(eL))))
	if eM == 0 {
		goto R
	}
	cP = eL + 1
	cQ = eM
aQ:
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(cP))))
	if eN == 0 {
		goto aR
	}
	e4 = cQ & 255
	q = d + 12
	bj = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if bj == 0 {
		goto aS
	}
	bk = bj + 1
	cV = int32(uint32(e4)>>23)&256 + e4
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	cW = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if 0 <= cW {
		goto aT
	}
	if 16 <= uint32(bl) {
		goto aU
	}
	fb = bl
	fc = bk
aV:
	ij = Fn25358(m, q, fc, fb, cV)
	a = m.M
	aw = ij
u:
	if aw&1 != 0 {
		cP = cP + 1
		cQ = eN
		goto aQ
	}
R:
	cZ = 0
	fe = 1
	ik = *(*int32)(unsafe.Add(a, uint32(l1)))
	il = *(*int32)(unsafe.Add(a, uint32(g)))
	im = Fn27948(m, ik, il)
	a = m.M
	if im == cZ {
		goto aW
	}
	in = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bq = in
	ax = cZ
	c0 = fe
aA:
	if l5 == 1 {
		goto aX
	}
	c1 = bq
aY:
	c2 = (e + 7) >> 3
	if c2 < c1 {
		j = e
		h = i
		k = f
		goto a
	}
	ff = c0 ^ -1
	fg = 0
	if ff&base.B2i32(ax == fg) == fg {
		goto aZ
	}
	c = d + 12
	is = *(*int32)(unsafe.Add(a, uint32(d)+20))
	it = *(*int32)(unsafe.Add(a, uint32(d)+16))
	iu = *(*int32)(unsafe.Add(a, uint32(d)+24))
	hZ = base.I64_extend_i32_s(is-it) | base.I64_extend_i32_u(iu+2)<<59
	c3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(c4))))
	if fi == 0 {
		goto c
	}
	c5 = fi
	c6 = c4 + 1
a0:
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(c6))))
	if fj == 0 {
		goto a1
	}
	fV = c5 & 255
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bJ == 0 {
		goto a2
	}
	bK = bJ + 1
	dm = int32(uint32(fV)>>23)&256 + fV
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	dn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 <= dn {
		goto a3
	}
	if 16 <= uint32(bL) {
		goto a4
	}
	f2 = bL
	f3 = bK
a5:
	iH = Fn25358(m, c, f3, f2, dm)
	a = m.M
	aE = iH
v:
	if aE&1 != 0 {
		c5 = fj
		c6 = c6 + 1
		goto a0
	}
c:
	iI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = iI + base.I32_wrap_i64(hZ)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = base.I32_wrap_i64(int64(uint64(hZ)>>59)) - 2
	if aF == 0 {
		goto a6
	}
	bP = aF + 1
	dq = 42
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	dr = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 <= dr {
		goto a7
	}
	if 16 <= uint32(bQ) {
		goto a8
	}
	gb = bQ
	gc = bP
a9:
	iK = Fn25358(m, c, gc, gb, dq)
	a = m.M
	aH = iK
w:
	iL = Fn27948(m, c4, c3)
	a = m.M
	if iL != 0 {
		goto ba
	}
	du = 0
bb:
	if aH == 2 {
		goto bc
	}
	gj = du
bd:
	dv = gj
be:
	dw = dv
	dx = dv & -257
aB:
	aJ = dx + c1
	if c2 < aJ {
		j = e
		h = i
		k = f
		goto a
	}
	iR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	iS = *(*int32)(unsafe.Add(a, uint32(g)+8))
	iT = Fn27948(m, iR, iS)
	a = m.M
	if iT == 0 {
		ec = aJ
		goto aC
	}
	gk = 0
	if ff&base.B2i32(dw&256 == gk) == gk {
		goto bf
	}
	dy = c2 - aJ
	iV = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if dy < iV {
		j = e
		h = i
		k = f
		goto a
	}
	b = d + 12
	iW = *(*int32)(unsafe.Add(a, uint32(d)+20))
	iX = *(*int32)(unsafe.Add(a, uint32(d)+16))
	iY = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dz = 2
	cD = base.I64_extend_i32_s(iW-iX) | base.I64_extend_i32_u(iY+dz)<<59
	gl = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	gm = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	iZ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(gm+iZ))))
	dA = *(*int32)(unsafe.Add(a, uint32(gl+i0<<(uint(dz)%32))))
	i1 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(gm+i1))))
	bU = *(*int32)(unsafe.Add(a, uint32(gl+i2<<(uint(dz)%32))))
	gn = int32(*(*int8)(unsafe.Add(a, uint32(bU))))
	gp = int32(*(*int8)(unsafe.Add(a, uint32(dA))))
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+1)))
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(dA)+1)))
	if gq|i3 != 0 {
		goto bg
	}
	gs = gp | 128
	bV = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bV == 0 {
		goto bh
	}
	bW = bV + 1
	dD = int32(uint32(gs)>>23)&256 + gs
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	dE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 <= dE {
		goto bi
	}
	if 16 <= uint32(bX) {
		goto bj
	}
	gz = bX
	gA = bW
bk:
	i5 = Fn25358(m, b, gA, gz, dD)
	a = m.M
	aL = i5
x:
	if aL&1 == 0 {
		goto aD
	}
	gC = gn | 128
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if b1 == 0 {
		goto bl
	}
	b2 = b1 + 1
	dH = int32(uint32(gC)>>23)&256 + gC
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	dI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 <= dI {
		goto bm
	}
	if 16 <= uint32(b3) {
		goto bn
	}
	gJ = b3
	gK = b2
bo:
	i7 = Fn25358(m, b, gK, gJ, dH)
	a = m.M
	aN = i7
y:
	if aN < 2 {
		goto aD
	}
	hC = d + 20
bp:
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	hE = 1
	C = hD + hE
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(hD))))
	D = int32(uint32(jH) >> (uint(hE) % 32))
	if D <= 80 {
		goto bq
	}
	if uint32(D) <= 107 {
		goto br
	}
	if uint32(D) <= 125 {
		goto bs
	}
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(C)+2)))
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if D == 126 {
		goto bt
	}
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(C)+3)))
	aY = jL | (hG<<16 | hH<<24 | hF<<8)
z:
	eb = aY
aE:
	hI = eb
bu:
	ec = hI + aJ
aC:
	cz = ec << 3
	if cz == 0 {
		goto bv
	}
	if cz < e {
		goto bw
	}
	if e != cz {
		j = e
		h = i
		k = f
		goto a
	}
	if i < 0 {
		j = e
		h = i
		k = f
		goto a
	}
	if l6 == 1 {
		goto bx
	}
by:
	cA = *(*int32)(unsafe.Add(a, uint32(l0)))
	ed = *(*int32)(unsafe.Add(a, uint32(g)))
	ee = *(*int32)(unsafe.Add(a, uint32(l2+i<<2)))
	jS = *(*int32)(unsafe.Add(a, uint32(ee)))
	jT = Fn27948(m, ed, jS)
	a = m.M
	if jT != 0 {
		goto bz
	}
	hM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	jU = *(*int32)(unsafe.Add(a, uint32(ee)+4))
	jV = Fn27948(m, hM, jU)
	a = m.M
	if jV != 0 {
		goto bA
	}
	eg = *(*int32)(unsafe.Add(a, uint32(g)+8))
	j1 = *(*int32)(unsafe.Add(a, uint32(ee)+8))
	j2 = Fn27948(m, eg, j1)
	a = m.M
	if j2 != 0 {
		goto bB
	}
	hW = f & -2
bC:
	cB = hW
aF:
	if cB&1 != 0 {
		goto bD
	}
	hX = i
bE:
	j = e
	h = hX
	k = cB
a:
	hY = o + 1
	if hY != l3 {
		e = j
		i = h
		f = k
		o = hY
		goto aN
	}
	if h < 0 {
		cC = -224
		goto Q
	}
	cC = h<<10 | j
	goto Q
aI:
	l = d + 12
	em = (cG | 128) & 255
	aZ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if aZ == 0 {
		goto bF
	}
	a0 = aZ + 1
	cH = int32(uint32(em)>>23)&256 + em
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	cI = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if 0 <= cI {
		goto bG
	}
	if 16 <= uint32(a1) {
		goto bH
	}
	et = a1
	eu = a0
bI:
	h3 = Fn25358(m, l, eu, et, cH)
	a = m.M
	ar = h3
A:
	if ar&1 == 0 {
		bb = cE
		bc = E
		goto P
	}
	ew = 0
	ex = 1
	if l3 < 2 {
		bb = ew
		bc = ex
		goto P
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	h5 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	h6 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	eh = base.I64_extend_i32_s(h4-h5) | base.I64_extend_i32_u(h6+2)<<59
	eI = ew
	eJ = ex
	goto ay
bF:
	ar = 0
	goto A
d:
	ar = aq
	goto A
S:
	ev = 0
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ev
	aq = ev
	goto d
bG:
	if a1 != cH {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = a0
	cJ = 1
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = cI - cJ
	if cI != 0 {
		aq = cJ
		goto d
	}
	en = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if uint32(en) < 32 {
		aq = cJ
		goto d
	}
	ar = en&1 ^ 3
	goto A
bH:
	F = a1
	a2 = aZ
	a3 = a0
bJ:
	a4 = F & 255
	if uint32(a4) <= 31 {
		goto bK
	}
	if F&1 != 0 {
		goto S
	}
	if uint32(a4) < 162 {
		G = a3
		goto T
	}
	if uint32(a4) <= 215 {
		G = a2 + 2
		goto T
	}
	if uint32(a4) <= 251 {
		G = a2 + 3
		goto T
	}
	er = 1
	G = a3 + int32(uint32(F)>>(uint(er)%32))&er + 3
T:
	es = G + 1
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if 16 <= uint32(cK) {
		F = cK
		a2 = G
		a3 = es
		goto bJ
	}
	et = cK
	eu = es
	goto bI
bK:
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if cH != h2 {
		goto S
	}
	eo = a2 + 2
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = eo
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = F - 17
	ep = 1
	if F&255 != 16 {
		aq = ep
		goto d
	}
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(eo))))
	if uint32(eq) < 32 {
		aq = ep
		goto d
	}
	ar = eq&1 ^ 3
	goto A
aJ:
	at = 0
	goto t
e:
	at = as
	goto t
U:
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = eH
	as = eH
	goto e
aK:
	if a7 != cL {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = a6
	cN = 1
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = cM - cN
	if cM != 0 {
		as = cN
		goto e
	}
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if uint32(ez) < 32 {
		as = cN
		goto e
	}
	at = ez&1 ^ 3
	goto t
aL:
	H = a7
	a8 = a5
	a9 = a6
bL:
	ba = H & 255
	if uint32(ba) <= 31 {
		goto bM
	}
	if H&1 != 0 {
		goto U
	}
	if uint32(ba) < 162 {
		I = a9
		goto V
	}
	if uint32(ba) <= 215 {
		I = a8 + 2
		goto V
	}
	if uint32(ba) <= 251 {
		I = a8 + 3
		goto V
	}
	eD = 1
	I = a9 + int32(uint32(H)>>(uint(eD)%32))&eD + 3
V:
	eE = I + 1
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if 16 <= uint32(cO) {
		H = cO
		a8 = I
		a9 = eE
		goto bL
	}
	eF = cO
	eG = eE
	goto aM
bM:
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if cL != h7 {
		goto U
	}
	eA = a8 + 2
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = eA
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = H - 17
	eB = 1
	if H&255 != 16 {
		as = eB
		goto e
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(eA))))
	if uint32(eC) < 32 {
		as = eB
		goto e
	}
	at = eC&1 ^ 3
	goto t
az:
	if bp < 0 {
		goto R
	}
	bq = bp & 2147483263
	ax = bp & 384
	c0 = 0
	goto aA
aO:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = base.I32_wrap_i64(int64(uint64(eh)>>59)) - 2
	h9 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = h9 + base.I32_wrap_i64(eh)
	goto aP
aR:
	p = d + 12
	eO = (cQ | 128) & 255
	bd = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if bd == 0 {
		goto bN
	}
	be = bd + 1
	cR = int32(uint32(eO)>>23)&256 + eO
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	cS = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if 0 <= cS {
		goto bO
	}
	if 16 <= uint32(bf) {
		goto bP
	}
	eV = bf
	eW = be
bQ:
	ib = Fn25358(m, p, eW, eV, cR)
	a = m.M
	L = ib
B:
	if L < 2 {
		goto R
	}
	eY = *(*int32)(unsafe.Add(a, uint32(d)+20))
	eZ = 1
	s = eY + eZ
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(eY))))
	t = int32(uint32(ic) >> (uint(eZ) % 32))
	if t <= 80 {
		goto bR
	}
	if uint32(t) <= 107 {
		goto bS
	}
	if uint32(t) <= 125 {
		goto bT
	}
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if t == 126 {
		goto bU
	}
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(s)+3)))
	N = ih | (e1<<16 | e2<<24 | e0<<8)
C:
	if L == 2 {
		goto bV
	}
	e3 = N
bW:
	bp = e3
	goto az
bN:
	L = 0
	goto B
f:
	L = au
	goto B
W:
	eX = 0
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = eX
	au = eX
	goto f
bO:
	if bf != cR {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = be
	cT = 1
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = cS - cT
	if cS != 0 {
		au = cT
		goto f
	}
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	if uint32(eP) < 32 {
		au = cT
		goto f
	}
	L = eP&1 ^ 3
	goto B
bP:
	J = bf
	bg = bd
	bh = be
bX:
	bi = J & 255
	if uint32(bi) <= 31 {
		goto bY
	}
	if J&1 != 0 {
		goto W
	}
	if uint32(bi) < 162 {
		K = bh
		goto X
	}
	if uint32(bi) <= 215 {
		K = bg + 2
		goto X
	}
	if uint32(bi) <= 251 {
		K = bg + 3
		goto X
	}
	eT = 1
	K = bh + int32(uint32(J)>>(uint(eT)%32))&eT + 3
X:
	eU = K + 1
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if 16 <= uint32(cU) {
		J = cU
		bg = K
		bh = eU
		goto bX
	}
	eV = cU
	eW = eU
	goto bQ
bY:
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	if cR != ia {
		goto W
	}
	eQ = bg + 2
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = eQ
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = J - 17
	eR = 1
	if J&255 != 16 {
		au = eR
		goto f
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(eQ))))
	if uint32(eS) < 32 {
		au = eR
		goto f
	}
	L = eS&1 ^ 3
	goto B
bR:
	N = t - 16
	goto C
bS:
	id = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	N = id | t<<8 - 20736
	goto C
bT:
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	N = ie | (t<<16 | ig<<8) - 7077888
	goto C
bU:
	N = e1<<8 | e2<<16 | e0
	goto C
bV:
	e3 = N | 256
	goto bW
aS:
	aw = 0
	goto u
g:
	aw = av
	goto u
Y:
	fd = 0
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = fd
	av = fd
	goto g
aT:
	if bl != cV {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = bk
	cX = 1
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = cW - cX
	if cW != 0 {
		av = cX
		goto g
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if uint32(e5) < 32 {
		av = cX
		goto g
	}
	aw = e5&1 ^ 3
	goto u
aU:
	O = bl
	bm = bj
	bn = bk
bZ:
	bo = O & 255
	if uint32(bo) <= 31 {
		goto b0
	}
	if O&1 != 0 {
		goto Y
	}
	if uint32(bo) < 162 {
		P = bn
		goto Z
	}
	if uint32(bo) <= 215 {
		P = bm + 2
		goto Z
	}
	if uint32(bo) <= 251 {
		P = bm + 3
		goto Z
	}
	e9 = 1
	P = bn + int32(uint32(O)>>(uint(e9)%32))&e9 + 3
Z:
	fa = P + 1
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if 16 <= uint32(cY) {
		O = cY
		bm = P
		bn = fa
		goto bZ
	}
	fb = cY
	fc = fa
	goto aV
b0:
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	if cV != ii {
		goto Y
	}
	e6 = bm + 2
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = e6
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = O - 17
	e7 = 1
	if O&255 != 16 {
		av = e7
		goto g
	}
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(e6))))
	if uint32(e8) < 32 {
		av = e7
		goto g
	}
	aw = e8&1 ^ 3
	goto u
aW:
	bq = 0
	ax = cZ
	c0 = fe
	goto aA
aX:
	c1 = bq >> 2
	goto aY
aZ:
	fh = 0
	io = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ip = *(*int32)(unsafe.Add(a, uint32(g)+4))
	iq = Fn27948(m, io, ip)
	a = m.M
	if iq == fh {
		dw = ax
		dx = fh
		goto aB
	}
	ir = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	dw = ax
	dx = ir
	goto aB
a1:
	fk = (c5 | 128) & 255
	br = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if br == 0 {
		goto b1
	}
	bs = br + 1
	c7 = int32(uint32(fk)>>23)&256 + fk
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 <= c8 {
		goto b2
	}
	if 16 <= uint32(bt) {
		goto b3
	}
	fr = bt
	fs = bs
b4:
	iw = Fn25358(m, c, fs, fr, c7)
	a = m.M
	az = iw
D:
	if az&1 == 0 {
		goto c
	}
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(c3))))
	if fu == 0 {
		goto c
	}
	db = fu
	dc = c3 + 1
b5:
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(dc))))
	if fv == 0 {
		goto b6
	}
	fL = db & 255
	bD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bD == 0 {
		goto b7
	}
	bE = bD + 1
	di = int32(uint32(fL)>>23)&256 + fL
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	dj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 <= dj {
		goto b8
	}
	if 16 <= uint32(bF) {
		goto b9
	}
	fS = bF
	fT = bE
ca:
	iF = Fn25358(m, c, fT, fS, di)
	a = m.M
	aC = iF
E:
	if aC&1 != 0 {
		db = fv
		dc = dc + 1
		goto b5
	}
	goto c
b1:
	az = 0
	goto D
h:
	az = ay
	goto D
aa:
	ft = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ft
	ay = ft
	goto h
b2:
	if bt != c7 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bs
	c9 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c8 - c9
	if c8 != 0 {
		ay = c9
		goto h
	}
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	if uint32(fl) < 32 {
		ay = c9
		goto h
	}
	az = fl&1 ^ 3
	goto D
b3:
	Q = bt
	bu = br
	bv = bs
cb:
	bw = Q & 255
	if uint32(bw) <= 31 {
		goto cc
	}
	if Q&1 != 0 {
		goto aa
	}
	if uint32(bw) < 162 {
		R = bv
		goto ab
	}
	if uint32(bw) <= 215 {
		R = bu + 2
		goto ab
	}
	if uint32(bw) <= 251 {
		R = bu + 3
		goto ab
	}
	fp = 1
	R = bv + int32(uint32(Q)>>(uint(fp)%32))&fp + 3
ab:
	fq = R + 1
	da = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if 16 <= uint32(da) {
		Q = da
		bu = R
		bv = fq
		goto cb
	}
	fr = da
	fs = fq
	goto b4
cc:
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	if c7 != iv {
		goto aa
	}
	fm = bu + 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = fm
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Q - 17
	fn = 1
	if Q&255 != 16 {
		ay = fn
		goto h
	}
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(fm))))
	if uint32(fo) < 32 {
		ay = fn
		goto h
	}
	az = fo&1 ^ 3
	goto D
b6:
	fw = (db | 128) & 255
	bx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bx == 0 {
		goto cd
	}
	by = bx + 1
	dd = int32(uint32(fw)>>23)&256 + fw
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	de = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 <= de {
		goto ce
	}
	if 16 <= uint32(bz) {
		goto cf
	}
	fD = bz
	fE = by
cg:
	iy = Fn25358(m, c, fE, fD, dd)
	a = m.M
	U = iy
F:
	if U <= 1 {
		goto c
	}
	fG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fH = 1
	u = fG + fH
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(fG))))
	v = int32(uint32(iz) >> (uint(fH) % 32))
	if v <= 80 {
		goto ch
	}
	if uint32(v) <= 107 {
		goto ci
	}
	if uint32(v) <= 125 {
		goto cj
	}
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if v == 126 {
		goto ck
	}
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(u)+3)))
	V = iD | (fJ<<16 | fK<<24 | fI<<8)
G:
	if U == 2 {
		goto cl
	}
	dh = V
cm:
	if 0 <= dh {
		dv = dh
		goto be
	}
	goto c
cd:
	U = 0
	goto F
i:
	U = aA
	goto F
ac:
	fF = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = fF
	aA = fF
	goto i
ce:
	if bz != dd {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = by
	df = 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = de - df
	if de != 0 {
		aA = df
		goto i
	}
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if uint32(fx) < 32 {
		aA = df
		goto i
	}
	U = fx&1 ^ 3
	goto F
cf:
	S = bz
	bA = bx
	bB = by
cn:
	bC = S & 255
	if uint32(bC) <= 31 {
		goto co
	}
	if S&1 != 0 {
		goto ac
	}
	if uint32(bC) < 162 {
		T = bB
		goto ad
	}
	if uint32(bC) <= 215 {
		T = bA + 2
		goto ad
	}
	if uint32(bC) <= 251 {
		T = bA + 3
		goto ad
	}
	fB = 1
	T = bB + int32(uint32(S)>>(uint(fB)%32))&fB + 3
ad:
	fC = T + 1
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if 16 <= uint32(dg) {
		S = dg
		bA = T
		bB = fC
		goto cn
	}
	fD = dg
	fE = fC
	goto cg
co:
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if dd != ix {
		goto ac
	}
	fy = bA + 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = fy
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = S - 17
	fz = 1
	if S&255 != 16 {
		aA = fz
		goto i
	}
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(fy))))
	if uint32(fA) < 32 {
		aA = fz
		goto i
	}
	U = fA&1 ^ 3
	goto F
ch:
	V = v - 16
	goto G
ci:
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	V = iA | v<<8 - 20736
	goto G
cj:
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	V = iB | (v<<16 | iC<<8) - 7077888
	goto G
ck:
	V = fJ<<8 | fK<<16 | fI
	goto G
cl:
	dh = V | 256
	goto cm
b7:
	aC = 0
	goto E
j:
	aC = aB
	goto E
ae:
	fU = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = fU
	aB = fU
	goto j
b8:
	if bF != di {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bE
	dk = 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dj - dk
	if dj != 0 {
		aB = dk
		goto j
	}
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	if uint32(fM) < 32 {
		aB = dk
		goto j
	}
	aC = fM&1 ^ 3
	goto E
b9:
	W = bF
	bG = bD
	bH = bE
cp:
	bI = W & 255
	if uint32(bI) <= 31 {
		goto cq
	}
	if W&1 != 0 {
		goto ae
	}
	if uint32(bI) < 162 {
		X = bH
		goto af
	}
	if uint32(bI) <= 215 {
		X = bG + 2
		goto af
	}
	if uint32(bI) <= 251 {
		X = bG + 3
		goto af
	}
	fQ = 1
	X = bH + int32(uint32(W)>>(uint(fQ)%32))&fQ + 3
af:
	fR = X + 1
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if 16 <= uint32(dl) {
		W = dl
		bG = X
		bH = fR
		goto cp
	}
	fS = dl
	fT = fR
	goto ca
cq:
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	if di != iE {
		goto ae
	}
	fN = bG + 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = fN
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = W - 17
	fO = 1
	if W&255 != 16 {
		aB = fO
		goto j
	}
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(fN))))
	if uint32(fP) < 32 {
		aB = fO
		goto j
	}
	aC = fP&1 ^ 3
	goto E
a2:
	aE = 0
	goto v
k:
	aE = aD
	goto v
ag:
	f4 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f4
	aD = f4
	goto k
a3:
	if bL != dm {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bK
	do = 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dn - do
	if dn != 0 {
		aD = do
		goto k
	}
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	if uint32(fW) < 32 {
		aD = do
		goto k
	}
	aE = fW&1 ^ 3
	goto v
a4:
	Y = bL
	bM = bJ
	bN = bK
cr:
	bO = Y & 255
	if uint32(bO) <= 31 {
		goto cs
	}
	if Y&1 != 0 {
		goto ag
	}
	if uint32(bO) < 162 {
		Z = bN
		goto ah
	}
	if uint32(bO) <= 215 {
		Z = bM + 2
		goto ah
	}
	if uint32(bO) <= 251 {
		Z = bM + 3
		goto ah
	}
	f0 = 1
	Z = bN + int32(uint32(Y)>>(uint(f0)%32))&f0 + 3
ah:
	f1 = Z + 1
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if 16 <= uint32(dp) {
		Y = dp
		bM = Z
		bN = f1
		goto cr
	}
	f2 = dp
	f3 = f1
	goto a5
cs:
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	if dm != iG {
		goto ag
	}
	fX = bM + 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = fX
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Y - 17
	fY = 1
	if Y&255 != 16 {
		aD = fY
		goto k
	}
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(fX))))
	if uint32(fZ) < 32 {
		aD = fY
		goto k
	}
	aE = fZ&1 ^ 3
	goto v
a6:
	aH = 0
	goto w
l:
	aH = aG
	goto w
ai:
	gd = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = gd
	aG = gd
	goto l
a7:
	if bQ != dq {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bP
	ds = 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dr - ds
	if dr != 0 {
		aG = ds
		goto l
	}
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	if uint32(f5) < 32 {
		aG = ds
		goto l
	}
	aH = f5&1 ^ 3
	goto w
a8:
	aa = bQ
	bR = aF
	bS = bP
ct:
	bT = aa & 255
	if uint32(bT) <= 31 {
		goto cu
	}
	if aa&1 != 0 {
		goto ai
	}
	if uint32(bT) < 162 {
		ab = bS
		goto aj
	}
	if uint32(bT) <= 215 {
		ab = bR + 2
		goto aj
	}
	if uint32(bT) <= 251 {
		ab = bR + 3
		goto aj
	}
	f9 = 1
	ab = bS + int32(uint32(aa)>>(uint(f9)%32))&f9 + 3
aj:
	ga = ab + 1
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if 16 <= uint32(dt) {
		aa = dt
		bR = ab
		bS = ga
		goto ct
	}
	gb = dt
	gc = ga
	goto a9
cu:
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	if dq != iJ {
		goto ai
	}
	f6 = bR + 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f6
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aa - 17
	f7 = 1
	if aa&255 != 16 {
		aG = f7
		goto l
	}
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(f6))))
	if uint32(f8) < 32 {
		aG = f7
		goto l
	}
	aH = f8&1 ^ 3
	goto w
ba:
	ge = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gf = 1
	w = ge + gf
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(ge))))
	x = int32(uint32(iM) >> (uint(gf) % 32))
	if x <= 80 {
		goto cv
	}
	if uint32(x) <= 107 {
		goto cw
	}
	if uint32(x) <= 125 {
		goto cx
	}
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if x == 126 {
		goto cy
	}
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(w)+3)))
	aI = iQ | (gh<<16 | gi<<24 | gg<<8)
H:
	du = aI
	goto bb
cv:
	aI = x - 16
	goto H
cw:
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	aI = iN | x<<8 - 20736
	goto H
cx:
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	aI = iO | (x<<16 | iP<<8) - 7077888
	goto H
cy:
	aI = gh<<8 | gi<<16 | gg
	goto H
bc:
	gj = du | 256
	goto bd
bf:
	iU = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ec = iU + aJ
	goto aC
aD:
	jC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aX = jC + base.I32_wrap_i64(cD)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = base.I32_wrap_i64(int64(uint64(cD)>>59)) - 2
	if aX == 0 {
		goto I
	}
	cu = aX + 1
	d8 = 42
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 <= d9 {
		goto cz
	}
	if 16 <= uint32(cv) {
		goto cA
	}
	hA = cv
	hB = cu
cB:
	jG = Fn25358(m, b, hB, hA, d8)
	a = m.M
I:
	hC = d + 20
	goto bp
cC:
	dL = 0
	gM = gn
	gN = gp
	aO = 0
	dM = dA + gr
cD:
	gO = base.I32_extend8_s(gN) | 128
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if b7 == 0 {
		goto cE
	}
	b8 = b7 + 1
	dN = int32(uint32(gO)>>23)&256 + gO
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	dO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 <= dO {
		goto cF
	}
	if 16 <= uint32(b9) {
		goto cG
	}
	gV = b9
	gW = b8
cH:
	i9 = Fn25358(m, b, gW, gV, dN)
	a = m.M
	aQ = i9
J:
	if aQ&1 != 0 {
		goto cI
	}
	if dL&1 != 0 {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dB
	jq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aW = jq + dC
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aW
	if aW == 0 {
		goto K
	}
	co = aW + 1
	d3 = 42
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 <= d4 {
		goto cK
	}
	if 16 <= uint32(cp) {
		goto cL
	}
	hp = cp
	hq = co
cM:
	ju = Fn25358(m, b, hq, hp, d3)
	a = m.M
K:
	d6 = 1
	hr = *(*int32)(unsafe.Add(a, uint32(b)+8))
	A = hr + d6
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(hr))))
	B = int32(uint32(jv) >> (uint(d6) % 32))
	if B <= 80 {
		goto cN
	}
	if uint32(B) <= 107 {
		goto cO
	}
	if uint32(B) <= 125 {
		goto cP
	}
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(A)+2)))
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if B == 126 {
		goto cQ
	}
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(A)+3)))
	r = jz | (ht<<16 | hu<<24 | hs<<8)
L:
	if dy < r {
		eb = r
		goto aE
	}
	if r < aO {
		goto cR
	}
	hv = r
cS:
	d7 = d6
	ct = hv
aG:
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(dM))))
	if hw != 0 {
		goto cT
	}
	hI = ct
	goto bu
bg:
	gr = 1
	dB = base.I32_wrap_i64(int64(uint64(cD)>>59)) - 2
	dC = base.I32_wrap_i64(cD)
	goto cC
bh:
	aL = 0
	goto x
m:
	aL = aK
	goto x
ak:
	gB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gB
	aK = gB
	goto m
bi:
	if bX != dD {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bW
	dF = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dE - dF
	if dE != 0 {
		aK = dF
		goto m
	}
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	if uint32(gt) < 32 {
		aK = dF
		goto m
	}
	aL = gt&1 ^ 3
	goto x
bj:
	ac = bX
	bY = bV
	bZ = bW
cU:
	b0 = ac & 255
	if uint32(b0) <= 31 {
		goto cV
	}
	if ac&1 != 0 {
		goto ak
	}
	if uint32(b0) < 162 {
		ad = bZ
		goto al
	}
	if uint32(b0) <= 215 {
		ad = bY + 2
		goto al
	}
	if uint32(b0) <= 251 {
		ad = bY + 3
		goto al
	}
	gx = 1
	ad = bZ + int32(uint32(ac)>>(uint(gx)%32))&gx + 3
al:
	gy = ad + 1
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if 16 <= uint32(dG) {
		ac = dG
		bY = ad
		bZ = gy
		goto cU
	}
	gz = dG
	gA = gy
	goto bk
cV:
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	if dD != i4 {
		goto ak
	}
	gu = bY + 2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gu
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac - 17
	gv = 1
	if ac&255 != 16 {
		aK = gv
		goto m
	}
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(gu))))
	if uint32(gw) < 32 {
		aK = gv
		goto m
	}
	aL = gw&1 ^ 3
	goto x
bl:
	aN = 0
	goto y
n:
	aN = aM
	goto y
am:
	gL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gL
	aM = gL
	goto n
bm:
	if b3 != dH {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b2
	dJ = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dI - dJ
	if dI != 0 {
		aM = dJ
		goto n
	}
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	if uint32(gD) < 32 {
		aM = dJ
		goto n
	}
	aN = gD&1 ^ 3
	goto y
bn:
	ae = b3
	b4 = b1
	b5 = b2
cW:
	b6 = ae & 255
	if uint32(b6) <= 31 {
		goto cX
	}
	if ae&1 != 0 {
		goto am
	}
	if uint32(b6) < 162 {
		af = b5
		goto an
	}
	if uint32(b6) <= 215 {
		af = b4 + 2
		goto an
	}
	if uint32(b6) <= 251 {
		af = b4 + 3
		goto an
	}
	gH = 1
	af = b5 + int32(uint32(ae)>>(uint(gH)%32))&gH + 3
an:
	gI = af + 1
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if 16 <= uint32(dK) {
		ae = dK
		b4 = af
		b5 = gI
		goto cW
	}
	gJ = dK
	gK = gI
	goto bo
cX:
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	if dH != i6 {
		goto am
	}
	gE = b4 + 2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gE
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ae - 17
	gF = 1
	if ae&255 != 16 {
		aM = gF
		goto n
	}
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(gE))))
	if uint32(gG) < 32 {
		aM = gF
		goto n
	}
	aN = gG&1 ^ 3
	goto y
cE:
	aQ = 0
	goto J
o:
	aQ = aP
	goto J
ao:
	gX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gX
	aP = gX
	goto o
cF:
	if b9 != dN {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b8
	dP = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dO - dP
	if dO != 0 {
		aP = dP
		goto o
	}
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	if uint32(gP) < 32 {
		aP = dP
		goto o
	}
	aQ = gP&1 ^ 3
	goto J
cG:
	ag = b9
	ca = b7
	cb = b8
cY:
	cc = ag & 255
	if uint32(cc) <= 31 {
		goto cZ
	}
	if ag&1 != 0 {
		goto ao
	}
	if uint32(cc) < 162 {
		ah = cb
		goto ap
	}
	if uint32(cc) <= 215 {
		ah = ca + 2
		goto ap
	}
	if uint32(cc) <= 251 {
		ah = ca + 3
		goto ap
	}
	gT = 1
	ah = cb + int32(uint32(ag)>>(uint(gT)%32))&gT + 3
ap:
	gU = ah + 1
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if 16 <= uint32(dQ) {
		ag = dQ
		ca = ah
		cb = gU
		goto cY
	}
	gV = dQ
	gW = gU
	goto cH
cZ:
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	if dN != i8 {
		goto ao
	}
	gQ = ca + 2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gQ
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ag - 17
	gR = 1
	if ag&255 != 16 {
		aP = gR
		goto o
	}
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(gQ))))
	if uint32(gS) < 32 {
		aP = gR
		goto o
	}
	aQ = gS&1 ^ 3
	goto J
cI:
	if gq&255 != 0 {
		goto c0
	}
	ei = 0
c1:
	dR = dL
	gY = gM
	dS = bU + gr
	dT = aO
c2:
	gZ = base.I32_extend8_s(gY) | 128
	cd = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if cd == 0 {
		goto c3
	}
	ce = cd + 1
	dU = int32(uint32(gZ)>>23)&256 + gZ
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	dV = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 <= dV {
		goto c4
	}
	if 16 <= uint32(cf) {
		goto c5
	}
	g6 = cf
	g7 = ce
c6:
	je = Fn25358(m, b, g7, g6, dU)
	a = m.M
	aS = je
M:
	if 1 < aS {
		goto c7
	}
	g9 = 1
	if dR&g9 != 0 {
		d1 = g9
		aV = 0
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dB
	jf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aT = jf + dC
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aT
	if aT == 0 {
		goto N
	}
	cj = aT + 1
	dY = 42
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 <= dZ {
		goto c9
	}
	if 16 <= uint32(ck) {
		goto da
	}
	hd = ck
	he = cj
db:
	jj = Fn25358(m, b, he, hd, dY)
	a = m.M
N:
	hf = 1
dc:
	hg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	hh = 1
	y = hg + hh
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(hg))))
	z = int32(uint32(jk) >> (uint(hh) % 32))
	if z <= 80 {
		goto dd
	}
	if uint32(z) <= 107 {
		goto de
	}
	if uint32(z) <= 125 {
		goto df
	}
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(y)+2)))
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if z == 126 {
		goto dg
	}
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(y)+3)))
	aU = jo | (hj<<16 | hk<<24 | hi<<8)
O:
	d1 = hf
	aV = aU
c8:
	if dy < aV {
		eb = aV
		goto aE
	}
	if aV < dT {
		goto dh
	}
	d2 = aV
di:
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(dS))))
	if hl != 0 {
		goto dj
	}
	d7 = d1
	ct = d2
	goto aG
c0:
	ja = *(*int32)(unsafe.Add(a, uint32(b)+8))
	jb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jc = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ei = base.I64_extend_i32_s(ja-jb) | base.I64_extend_i32_u(jc+2)<<59
	goto c1
c3:
	aS = 0
	goto M
p:
	aS = aR
	goto M
aq:
	g8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g8
	aR = g8
	goto p
c4:
	if cf != dU {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ce
	dW = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dV - dW
	if dV != 0 {
		aR = dW
		goto p
	}
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(ce))))
	if uint32(g0) < 32 {
		aR = dW
		goto p
	}
	aS = g0&1 ^ 3
	goto M
c5:
	ai = cf
	cg = cd
	ch = ce
dk:
	ci = ai & 255
	if uint32(ci) <= 31 {
		goto dl
	}
	if ai&1 != 0 {
		goto aq
	}
	if uint32(ci) < 162 {
		aj = ch
		goto ar
	}
	if uint32(ci) <= 215 {
		aj = cg + 2
		goto ar
	}
	if uint32(ci) <= 251 {
		aj = cg + 3
		goto ar
	}
	g4 = 1
	aj = ch + int32(uint32(ai)>>(uint(g4)%32))&g4 + 3
ar:
	g5 = aj + 1
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if 16 <= uint32(dX) {
		ai = dX
		cg = aj
		ch = g5
		goto dk
	}
	g6 = dX
	g7 = g5
	goto c6
dl:
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(ch))))
	if dU != jd {
		goto aq
	}
	g1 = cg + 2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai - 17
	g2 = 1
	if ai&255 != 16 {
		aR = g2
		goto p
	}
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(g1))))
	if uint32(g3) < 32 {
		aR = g2
		goto p
	}
	aS = g3&1 ^ 3
	goto M
c7:
	hf = dR
	goto dc
q:
	goto N
as:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto q
c9:
	if ck != dY {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dZ - 1
	if dZ != 0 {
		goto q
	}
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	if uint32(jg) < 32 {
		goto q
	}
	goto N
da:
	ak = ck
	cl = aT
	cm = cj
dm:
	cn = ak & 255
	if uint32(cn) <= 31 {
		goto dn
	}
	if ak&1 != 0 {
		goto as
	}
	if uint32(cn) < 162 {
		al = cm
		goto at
	}
	if uint32(cn) <= 215 {
		al = cl + 2
		goto at
	}
	if uint32(cn) <= 251 {
		al = cl + 3
		goto at
	}
	hb = 1
	al = cm + int32(uint32(ak)>>(uint(hb)%32))&hb + 3
at:
	hc = al + 1
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if 16 <= uint32(d0) {
		ak = d0
		cl = al
		cm = hc
		goto dm
	}
	hd = d0
	he = hc
	goto db
dn:
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(cm))))
	if dY != jh {
		goto as
	}
	ha = cl + 2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ha
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ak - 17
	if ak&255 != 16 {
		goto q
	}
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(ha))))
	if uint32(ji) < 32 {
		goto q
	}
	goto N
dd:
	aU = z - 16
	goto O
de:
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	aU = jl | z<<8 - 20736
	goto O
df:
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	aU = jm | (z<<16 | jn<<8) - 7077888
	goto O
dg:
	aU = hj<<8 | hk<<16 | hi
	goto O
dh:
	d2 = dT
	goto di
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = base.I32_wrap_i64(int64(uint64(ei)>>59)) - 2
	jp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jp + base.I32_wrap_i64(ei)
	dR = d1
	gY = hl
	dS = dS + 1
	dT = d2
	goto c2
cJ:
	d7 = 1
	ct = aO
	goto aG
r:
	goto K
au:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto r
cK:
	if cp != d3 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d4 - 1
	if d4 != 0 {
		goto r
	}
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	if uint32(jr) < 32 {
		goto r
	}
	goto K
cL:
	am = cp
	cq = aW
	cr = co
do:
	cs = am & 255
	if uint32(cs) <= 31 {
		goto dp
	}
	if am&1 != 0 {
		goto au
	}
	if uint32(cs) < 162 {
		an = cr
		goto av
	}
	if uint32(cs) <= 215 {
		an = cq + 2
		goto av
	}
	if uint32(cs) <= 251 {
		an = cq + 3
		goto av
	}
	hn = 1
	an = cr + int32(uint32(am)>>(uint(hn)%32))&hn + 3
av:
	ho = an + 1
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if 16 <= uint32(d5) {
		am = d5
		cq = an
		cr = ho
		goto do
	}
	hp = d5
	hq = ho
	goto cM
dp:
	js = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	if d3 != js {
		goto au
	}
	hm = cq + 2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hm
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am - 17
	if am&255 != 16 {
		goto r
	}
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(hm))))
	if uint32(jt) < 32 {
		goto r
	}
	goto K
cN:
	r = B - 16
	goto L
cO:
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	r = jw | B<<8 - 20736
	goto L
cP:
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	r = jx | (B<<16 | jy<<8) - 7077888
	goto L
cQ:
	r = ht<<8 | hu<<16 | hs
	goto L
cR:
	hv = aO
	goto cS
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dB
	jA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jA + dC
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	dL = d7
	gM = jB
	gN = hw
	aO = ct
	dM = dM + 1
	goto cD
s:
	goto I
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto s
cz:
	if cv != d8 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d9 - 1
	if d9 != 0 {
		goto s
	}
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	if uint32(jD) < 32 {
		goto s
	}
	goto I
cA:
	ao = cv
	cw = aX
	cx = cu
dq:
	cy = ao & 255
	if uint32(cy) <= 31 {
		goto dr
	}
	if ao&1 != 0 {
		goto aw
	}
	if uint32(cy) < 162 {
		ap = cx
		goto ax
	}
	if uint32(cy) <= 215 {
		ap = cw + 2
		goto ax
	}
	if uint32(cy) <= 251 {
		ap = cw + 3
		goto ax
	}
	hy = 1
	ap = cx + int32(uint32(ao)>>(uint(hy)%32))&hy + 3
ax:
	hz = ap + 1
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if 16 <= uint32(ea) {
		ao = ea
		cw = ap
		cx = hz
		goto dq
	}
	hA = ea
	hB = hz
	goto cB
dr:
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(cx))))
	if d8 != jE {
		goto aw
	}
	hx = cw + 2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hx
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao - 17
	if ao&255 != 16 {
		goto s
	}
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(hx))))
	if uint32(jF) < 32 {
		goto s
	}
	goto I
bq:
	aY = D - 16
	goto z
br:
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	aY = jI | D<<8 - 20736
	goto z
bs:
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	aY = jJ | (D<<16 | jK<<8) - 7077888
	goto z
bt:
	aY = hG<<8 | hH<<16 | hF
	goto z
bv:
	hJ = *(*int32)(unsafe.Add(a, uint32(g)+20))
	hK = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	hL = hJ ^ hK
	if e <= hL {
		j = e
		h = i
		k = f
		goto a
	}
	if l6 == 1 {
		goto ds
	}
dt:
	if hJ != hK {
		j = hL
		h = o
		k = -1
		goto a
	}
	cC = o << 10
	goto Q
ds:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = l1
	jM = Fn25493(m, l0, g, d+28, 1, e, l5, 0)
	a = m.M
	jN = m.ExcPending
	if jN != 0 {
		goto b
	}
	if jM < 0 {
		j = e
		h = i
		k = f
		goto a
	}
	goto dt
b:
	return 0
bw:
	if l6 == 1 {
		goto du
	}
dv:
	j = cz
	h = o
	k = -1
	goto a
du:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = l1
	jO = Fn25493(m, l0, g, d+28, 1, e, l5, 0)
	a = m.M
	jP = m.ExcPending
	if jP != 0 {
		goto b
	}
	if jO < 0 {
		j = e
		h = i
		k = f
		goto a
	}
	goto dv
bx:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = l1
	jQ = Fn25493(m, l0, g, d+28, 1, e, l5, 0)
	a = m.M
	jR = m.ExcPending
	if jR != 0 {
		goto b
	}
	if jQ < 0 {
		j = e
		h = i
		k = f
		goto a
	}
	goto by
bz:
	hW = -4
	goto bC
bA:
	if f&-2147483646 == 0 {
		goto dw
	}
	hN = Fn25584(m, cA, ed, 9355702)
	a = m.M
	jW = m.ExcPending
	if jW != 0 {
		goto b
	}
	jX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hO = hN
	hP = jX
	ef = hN << 2
dx:
	jY = *(*int32)(unsafe.Add(a, uint32(cA)+264))
	jZ = *(*int32)(unsafe.Add(a, uint32(jY+hO*28)+4))
	j0 = Fn27948(m, hP, jZ)
	a = m.M
	if j0 != 0 {
		goto dy
	}
	hQ = ef | 1
dz:
	cB = hQ
	goto aF
dw:
	hO = int32(uint32(f) >> 2)
	hP = hM
	ef = f
	goto dx
dy:
	hQ = ef & -4
	goto dz
bB:
	if f&-2147483646 == 2 {
		goto dA
	}
	hR = Fn25584(m, cA, ed, eg)
	a = m.M
	j3 = m.ExcPending
	if j3 != 0 {
		goto b
	}
	hS = 2
	j4 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	hT = hR<<(uint(hS)%32) | hS
	hU = j4
	hV = hR
dB:
	j5 = *(*int32)(unsafe.Add(a, uint32(cA)+264))
	j6 = *(*int32)(unsafe.Add(a, uint32(j5+hV*28)+8))
	j7 = Fn27948(m, hU, j6)
	a = m.M
	cB = hT | base.B2i32(j7 == 0)
	goto aF
dA:
	hT = f & 2147483646
	hU = eg
	hV = int32(uint32(f) >> 2)
	goto dB
bD:
	hX = o
	goto bE
}
func Fn25752(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var i, bd, b, be, bf, bg, bh, bi, bj, bk, z, bl, p, bm, bn, ae int32
	var bo, bp, bq, af, br, j, ag, bs, bt, c, A, q, bu, r, bv, s int32
	var bw, bx, k, by, bz, B, e, bA, bB, C, f, bC, D, bD, ah, d int32
	var t, E, F, bE, bF, bG, ai, bH, bI, bJ, bK, bL, aj, bM, l, ak int32
	var bN, al, bO, am, an, bP, bQ, bR, bS, G, ao, ap, aq, bT, ar, bU int32
	var n, o, as, at, bV, au, bW, bX, bY, bZ, b0, b1, av, H, I, b2 int32
	var b3, b4, aw, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, ax, ay int32
	var J, K, cg, ch, ci, az, cj, ck, cl, cm, cn, co, cp, cq, cr, aA int32
	var u, cs, ct, cu, cv, v, aB, cw, cx, cy, cz, cA, aC, aD, cB, cC int32
	var cD, cE, aE, cF, cG, cH, cI, L, aF, aG, aH, N, g, aI, h, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, w, aR, O, aS, P, aT, aU, Q, aV int32
	var R, aW, aX, x, aY, cJ, y, cK, cL, cM, cN, aZ, cO, cP, a0, cQ int32
	var a1, cR, a2, cS, cT, cU, cV, cW, S, T, cX, cY, cZ, c0, c1, c2 int32
	var c3, c4, U, V, c5, c6, c7, c8, W, X int32
	var a3, c9, a4 int64
	var da, db, dc, dd, de, df, a5, Y, a6, a7, a8, a9, Z, aa, ab, ac float32
	var ba, ad, bb, bc float32
	_, _, _ = bh, c5, c7
	i = 0
	bd = m.G0
	b = bd - 160
	m.G0 = b
	be = *(*int32)(unsafe.Add(a, uint32(l6)))
	if i < be {
		W = b
		X = i
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	a3 = base.I64_extend_i32_s(l2)
	Fn26919(m, l1, a3)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = Fn26914(m, l1, 4)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	c9 = Fn26918(m, l1)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if base.I64_extend_i32_s(l3) <= c9 {
		W = b
		X = i
		goto e
	}
	Fn26919(m, l1, a3)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	z = Fn27020(m, b+140, l6)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	p = Fn27020(m, b+120, l6)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < bn {
		U = b
		V = i
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	bo = *(*int32)(unsafe.Add(a, uint32(ae)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	m.T0[bp].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, ae, l1, l2, l3, z, p, l6)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	af = 0
	br = *(*int32)(unsafe.Add(a, uint32(l6)))
	if af < br {
		U = b
		V = af
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(z)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	c = *(*int32)(unsafe.Add(a, uint32(bt)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 24037724
	A = c << 4
	q = Fn25405(m, A)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	r = c << 2
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	bv = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < bv {
		goto b
	}
	if q == 0 {
		goto l
	}
	if A == 0 {
		goto b
	}
	base.MemoryFill(m, q, int32(0), A)
b:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 24037724
	s = Fn25405(m, r)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s
	bx = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < bx {
		goto c
	}
	if s == 0 {
		goto m
	}
	if r == 0 {
		goto c
	}
	base.MemoryFill(m, s, int32(0), r)
c:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 24037724
	k = Fn25405(m, 16)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	bz = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < bz {
		goto g
	}
	if k == 0 {
		goto n
	}
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = a4
	*(*int64)(unsafe.Add(a, uint32(k))) = a4
g:
	B = c * j << 2
	e = Fn25405(m, B)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < bB {
		goto d
	}
	if e == 0 {
		goto o
	}
	if B == 0 {
		goto d
	}
	base.MemoryFill(m, e, int32(0), B)
d:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 24037724
	C = c << 3
	f = Fn25405(m, C)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c << 1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	D = 0
	bD = *(*int32)(unsafe.Add(a, uint32(l6)))
	if D < bD {
		S = f
		T = D
		goto h
	}
	if f == 0 {
		goto p
	}
	if C != 0 {
		goto q
	}
r:
	if 0 < j {
		goto s
	}
	G = f
t:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ao
	ap = 24037724
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	aq = 2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + c<<(uint(aq)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ap
	bT = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ar = bT << (uint(aq) % 32)
	if ar != 0 {
		goto u
	}
v:
	if 0 < j {
		goto w
	}
x:
	cR = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	a2 = cR - bf
y:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 24037724
	cS = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn25407(m, cS)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 24037724
	cU = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn25407(m, cU)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, uint32(b)+60))
	S = cW
	T = a2
h:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 24037724
	Fn25407(m, S)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	Fn25407(m, e)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 24037724
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn25407(m, cZ)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 24037724
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn25407(m, c1)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 24037724
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn25407(m, c3)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	U = b
	V = T
f:
	c5 = Fn27022(m, p)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	c7 = Fn27022(m, z)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	W = U
	X = V
e:
	m.G0 = W + 160
	return X
a:
	return 0
l:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 7
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 7
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 7
	goto g
o:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 7
	goto d
p:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 7
	S = 0
	T = D
	goto h
q:
	base.MemoryFill(m, f, int32(0), C)
	goto r
s:
	ah = j - 1
	d = ah
z:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 24037724
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e + d*c<<2
	if d != ah {
		goto A
	}
B:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 24038008
	ak = 2
	bN = *(*int32)(unsafe.Add(a, uint32(ag+d<<(uint(ak)%32))))
	al = *(*int32)(unsafe.Add(a, uint32(l)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = al
	bO = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bO + al*bN<<(uint(ak)%32)
	am = 88
	an = 104
	Fn25751(m, c, l+72, l+am, l+an, b+24, b+40, b+am, b+an)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 24037724
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn25407(m, bQ)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if 0 < d {
		d = d - 1
		goto z
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)+64))
	G = bS
	goto t
A:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 24037724
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + (d+1)*c<<2
	if t < c {
		goto C
	}
	aj = t
D:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 24037724
	Fn25407(m, aj)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto B
C:
	E = t
	F = 0
E:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	da = m.T0[bF].(func(*base.Module, int32, int32) float32)(m, b+24, F)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*float32)(unsafe.Add(a, uint32(bG+E))) = da
	ai = F + 1
	bH = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	bJ = m.T0[bI].(func(*base.Module, int32) int32)(m, b+40)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if ai < bJ {
		E = E + 4
		F = ai
		goto E
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aj = bL
	goto D
u:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+96))
	base.MemoryFill(m, bU, int32(0), ar)
	goto v
w:
	n = i
F:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 24038008
	as = 2
	at = n << (uint(as) % 32)
	bV = *(*int32)(unsafe.Add(a, uint32(ag+at)))
	au = *(*int32)(unsafe.Add(a, uint32(o)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = au
	bW = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bW + au*bV<<(uint(as)%32)
	Fn25751(m, c, o+28, o+44, o+60, b+8, b+40, b+88, b+104)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e + c*n<<2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 24037724
	bY = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	b0 = m.T0[bZ].(func(*base.Module, int32) int32)(m, b+24)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if 0 < b0 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 24037724
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn25407(m, b9)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+8))
	ce = m.T0[cd].(func(*base.Module, int32) int32)(m, b+72)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if 0 < ce {
		goto I
	}
J:
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	co = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cp = *(*int32)(unsafe.Add(a, uint32(co)+8))
	cq = m.T0[cp].(func(*base.Module, int32) int32)(m, b+72)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if 0 < cq {
		goto K
	}
L:
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if L < 2 {
		x = 0
		goto i
	}
	aF = L - 1
	aG = 3
	aH = aF & aG
	N = *(*int32)(unsafe.Add(a, uint32(b)+80))
	a5 = *(*float32)(unsafe.Add(a, uint32(N)))
	if uint32(L-2) < uint32(aG) {
		goto M
	}
	g = 1
	aI = 0
	h = N + 16
	Y = a5
N:
	a6 = *(*float32)(unsafe.Add(a, uint32(h)))
	a7 = *(*float32)(unsafe.Add(a, uint32(h-4)))
	a8 = *(*float32)(unsafe.Add(a, uint32(h-8)))
	a9 = *(*float32)(unsafe.Add(a, uint32(h-12)))
	aJ = base.F32_lt(Y, a9)
	if aJ != 0 {
		goto O
	}
	Z = Y
P:
	aK = base.F32_lt(Z, a8)
	if aK != 0 {
		goto Q
	}
	aa = Z
R:
	aL = base.F32_lt(aa, a7)
	if aL != 0 {
		goto S
	}
	ab = aa
T:
	aM = base.F32_lt(ab, a6)
	if aM != 0 {
		goto U
	}
	ac = ab
V:
	aN = g + 3
	if aJ != 0 {
		goto W
	}
	aO = aI
X:
	if aK != 0 {
		goto Y
	}
	aP = aO
Z:
	if aL != 0 {
		goto aa
	}
	aQ = aP
ab:
	if aM != 0 {
		goto ac
	}
	w = aQ
ad:
	aR = g + 4
	if aF&-4 != aN {
		g = aR
		aI = w
		h = h + 16
		Y = ac
		goto N
	}
	if aH == 0 {
		x = w
		goto i
	}
	O = aR
	aS = w
	ba = ac
ae:
	P = O
	aT = aH
	aU = aS
	Q = N + O<<2
	ad = ba
af:
	bb = *(*float32)(unsafe.Add(a, uint32(Q)))
	aV = base.F32_lt(ad, bb)
	if aV != 0 {
		goto ag
	}
	bc = ad
ah:
	if aV != 0 {
		goto ai
	}
	R = aU
aj:
	aW = 1
	aX = aT - aW
	if aX != 0 {
		P = P + aW
		aT = aX
		aU = R
		Q = Q + 4
		ad = bc
		goto af
	}
	x = R
i:
	if n == 0 {
		goto j
	}
	aY = 0
	if base.B2i32(x == aY)|base.B2i32(x == 3) == aY {
		goto j
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(bs+at)))
	y = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if -1 <= y {
		goto ak
	}
k:
	cL = Fn27028(m, l4, y+1, l6)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if cL == 0 {
		goto al
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	aZ = cN
am:
	cO = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	*(*int32)(unsafe.Add(a, uint32(cO+aZ<<2))) = cJ
	cP = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = cP + 1
al:
	a0 = 0
	cQ = *(*int32)(unsafe.Add(a, uint32(l6)))
	if a0 < cQ {
		a2 = a0
		goto y
	}
j:
	a1 = n + 1
	if a1 != j {
		n = a1
		goto F
	}
	goto x
G:
	av = 0
	H = av
	I = av
an:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	db = m.T0[b3].(func(*base.Module, int32, int32) float32)(m, b+8, I)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*float32)(unsafe.Add(a, uint32(b4+H))) = db
	aw = I + 1
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	b7 = m.T0[b6].(func(*base.Module, int32) int32)(m, b+24)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if aw < b7 {
		H = H + 4
		I = aw
		goto an
	}
	goto H
I:
	ax = cb + 132
	ay = 0
	J = ay
	K = ay
ao:
	cg = *(*int32)(unsafe.Add(a, uint32(ax)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	dc = m.T0[ch].(func(*base.Module, int32, int32) float32)(m, ax, K)
	a = m.M
	ci = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*float32)(unsafe.Add(a, uint32(ci+J))) = dc
	az = K + 1
	cj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+8))
	cl = m.T0[ck].(func(*base.Module, int32) int32)(m, b+72)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if az < cl {
		J = J + 4
		K = az
		goto ao
	}
	goto J
K:
	aA = cn + 116
	u = 0
ap:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	cu = m.T0[ct].(func(*base.Module, int32) int32)(m, b+56)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	if 0 < cu {
		goto aq
	}
ar:
	aE = u + 1
	cF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+8))
	cH = m.T0[cG].(func(*base.Module, int32) int32)(m, b+72)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	if aE < cH {
		u = aE
		goto ap
	}
	goto L
aq:
	v = 0
as:
	aB = b + 56
	cw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	dd = m.T0[cx].(func(*base.Module, int32, int32) float32)(m, aB, v)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(aA)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+16))
	de = m.T0[cz].(func(*base.Module, int32, int32, int32) float32)(m, aA, v, u)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aC = cA + u<<2
	df = *(*float32)(unsafe.Add(a, uint32(aC)))
	*(*float32)(unsafe.Add(a, uint32(aC))) = base.F32_add(base.F32_mul(dd, de), df)
	aD = v + 1
	cB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+8))
	cD = m.T0[cC].(func(*base.Module, int32) int32)(m, aB)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if aD < cD {
		v = aD
		goto as
	}
	goto ar
M:
	O = 1
	aS = 0
	ba = a5
	goto ae
O:
	Z = a9
	goto P
Q:
	aa = a8
	goto R
S:
	ab = a7
	goto T
U:
	ac = a6
	goto V
W:
	aO = g
	goto X
Y:
	aP = g + 1
	goto Z
aa:
	aQ = g + 2
	goto ab
ac:
	w = aN
	goto ad
ag:
	bc = bb
	goto ah
ai:
	R = P
	goto aj
ak:
	cK = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if y < cK {
		aZ = y
		goto am
	}
	goto k
	goto k
}
func Fn26303(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aj, co, aX, c, aY, i, P, cp, aZ, s, ak, d, a0, a1, cq, cr int32
	var al, V, am, cs, ct, a2, a3, W, a4, a5, cu, a6, a7, z, a8, X int32
	var cv, an, a9, ao, ba, bb, bc, Q, ap, Y, n, b, u, e, R, Z int32
	var cw, A, o, B, bd, aq, be, bf, cx, cy, ar, as, bg, bh, bi, at int32
	var bj, bk, aa, cz, au, bl, cA, j, S, av, f, cB, g, bm, bn, cC int32
	var cD, aw, bo, T, cE, U, bp, bq, br, bs, ab, bt, cF, bu, ax, bv int32
	var ay, ac, ad, ae, af, cG, cH, cI, cJ, az, aA, cK, k, l, p, q int32
	var bw, aB, aC, C, v, bx, cL, by, cM, aD, bz, bA, aE, cN, bB, aF int32
	var cO, aG, bC, bD, aH, cP, bE, bF, bG, bH, bI, aI, bJ, cQ, bK, w int32
	var r, D, x, E, F, G, bL, bM, cR, bN, bO, cS, t, y, H, I int32
	var J, K, bP, cT, cU, bQ, cV, cW, cX, cY, cZ, c0, bR, bS, bT, bU int32
	var bV, bW, h, c1, c2, ag, L, bX, bY, aJ, aK, ah, aL, bZ, b0, b1 int32
	var N, ai, b2, b3, aM, b4, b5, b6, b7, b8, b9, ca, cb, cc, aN, aO int32
	var aP, aQ, cd, ce, cf, cg, aR, aS, ch, ci, cj, aT, ck, cl, cm, cn int32
	var aU, aV, aW, O, c3 int32
	aj = 0
	co = m.G0
	aX = 16
	c = co - aX
	m.G0 = c
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aY
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	P = *(*int32)(unsafe.Add(a, uint32(i)+24))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(i)+28)))
	if cp&aX != 0 {
		goto s
	}
	aZ = 188
t:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(d)+36)))
	if a0 <= 0 {
		goto u
	}
	cq = int32(*(*int8)(unsafe.Add(a, uint32(d)+48)))
	cr = *(*int32)(unsafe.Add(a, uint32(d)+44))
	al = cq
	V = a0
	am = cr
v:
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(P)+201)))
	a2 = V - al + (s - ak)
	if a2 <= 0 {
		z = s
		goto d
	}
	a3 = s - 1
	W = int32(*(*int8)(unsafe.Add(a, uint32(a3))))
	if 0 <= W {
		z = s
		goto d
	}
	if a2 == 1 {
		goto i
	}
	if 4294967231 < uint32(W) {
		goto i
	}
	a4 = s - 2
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if a5&240 != 224 {
		z = s
		goto d
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(a5&15)+uint32(_consts[162]))))
	if int32(uint32(cu)>>(uint(int32(uint32(W&224)>>5))%32))&1 != 0 {
		goto w
	}
	a6 = s
x:
	z = a6
d:
	a8 = cs - aY
	X = *(*int32)(unsafe.Add(a, uint32(P+aZ)))
	cv = *(*int32)(unsafe.Add(a, uint32(P)+208))
	an = *(*int32)(unsafe.Add(a, uint32(P)+56))
	a9 = *(*int32)(unsafe.Add(a, uint32(P)+52))
	if am == 0 {
		goto j
	}
	if a8 <= 0 {
		goto j
	}
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(ao)
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = ao
	ba = aj
	bb = V
	bc = ao
y:
	Q = ba
	ap = bc
	Y = am
	n = a8
	b = al
	u = V
	e = ak
	R = bb
k:
	if ap == 0 {
		goto z
	}
	if uint32(z) <= uint32(Q) {
		h = Q
		goto e
	}
	k = Q
	l = n
A:
	if l <= 0 {
		goto B
	}
	p = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	q = p & 255
	if 0 <= p {
		goto C
	}
	C = 1
	v = k + C
	if 4294967264 <= uint32(p) {
		goto D
	}
	aF = 0
	if uint32(p) < 4294967234 {
		bG = aF
		goto l
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	aG = cO ^ 128
	if 63 < uint32(aG) {
		goto f
	}
	bC = k + 2
	bD = q & 31
	aH = 1
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(an+bD<<(uint(aH)%32)))))
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(X+cP<<(uint(aH)%32)+aG<<(uint(aH)%32)))))
	if bE != 0 {
		w = bC
		r = bE
		D = q
		x = l
		E = aF
		F = C
		G = v
		goto a
	}
	t = bC
	y = bD<<6 | aG
	H = l
	I = aF
	J = C
	K = v
c:
	bP = 24296632
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bP
	cT = *(*int32)(unsafe.Add(a, uint32(i)+24))
	cU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bQ = 0
	cV = int32(*(*int8)(unsafe.Add(a, uint32(l0)+2)))
	cW = Fn26290(m, i, cT, y, c+8, bP, c+12, cU+H, bQ, -1, cV, l2)
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bQ < cX {
		goto E
	}
	cY = *(*int32)(unsafe.Add(a, uint32(i)+180))
	if 0 <= cY {
		goto F
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bR = t
	bS = y
	bT = I
	bU = J
	bV = K
	bW = cZ - c0
G:
	Q = bR
	ap = 1
	Y = bS
	n = bW
	b = bT
	u = bU
	e = bV
	goto k
s:
	aZ = 192
	goto t
u:
	a1 = 0
	al = aj
	V = a1
	am = a1
	goto v
i:
	if uint32((W+62)&255) < 46 {
		goto H
	}
	a7 = s
I:
	z = a7
	goto d
w:
	a6 = a4
	goto x
H:
	a7 = a3
	goto I
j:
	ba = ak
	bb = aj
	bc = 1
	goto y
g:
	m.G0 = c + 16
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = O
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c3
	goto g
e:
	c1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < c1 {
		O = h
		goto b
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(i)+180))
	if 0 <= c2 {
		O = h
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(ag) <= uint32(h) {
		O = h
		goto b
	}
	L = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	*(*uint8)(unsafe.Add(a, uint32(d)+37)) = uint8(L)
	bX = 1
	if 0 <= L {
		aJ = bX
		goto m
	}
	if 50 < uint32((L+62)&255) {
		aJ = 0
		goto m
	}
	if 4294967279 < uint32(L) {
		goto J
	}
	bY = 2
K:
	aJ = base.B2i32(4294967263 < uint32(L)) + bY
m:
	aK = L & 255
	ah = h + 1
	if uint32(ag) <= uint32(ah) {
		goto L
	}
	aL = d + 37
	bZ = h ^ -1 + ag
	b0 = 3
	b1 = bZ & b0
	if uint32(ag-h-2) < uint32(b0) {
		goto M
	}
	N = ah
	ai = 1
	b2 = aK
	b3 = bZ & -4
N:
	aM = aL + base.I32_extend8_s(ai)
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	*(*uint8)(unsafe.Add(a, uint32(aM))) = uint8(b4)
	b5 = 1
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(N+b5))))
	*(*uint8)(unsafe.Add(a, uint32(aM+b5))) = uint8(b6)
	b7 = 2
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(N+b7))))
	*(*uint8)(unsafe.Add(a, uint32(aM+b7))) = uint8(b8)
	b9 = 3
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(N+b9))))
	*(*uint8)(unsafe.Add(a, uint32(aL+base.I32_extend8_s(ai+b9)))) = uint8(ca)
	cb = 12
	cc = 6
	aN = ca + ((b6+(b2<<(uint(cb)%32)+b4<<(uint(cc)%32)))<<(uint(cb)%32) + b8<<(uint(cc)%32))
	aO = 4
	aP = N + aO
	aQ = ai + aO
	cd = b3 - aO
	if cd != 0 {
		N = aP
		ai = aQ
		b2 = aN
		b3 = cd
		goto N
	}
	if b1 == 0 {
		aU = aP
		aV = aQ
		aW = aN
		goto n
	}
	ce = aP
	cf = aQ
	cg = aN
O:
	aR = ce
	aS = cf
	ch = cg
	ci = b1
P:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	*(*uint8)(unsafe.Add(a, uint32(aL+base.I32_extend8_s(aS)))) = uint8(cj)
	aT = 1
	ck = aR + aT
	cl = aS + aT
	cm = cj + ch<<6
	cn = ci - aT
	if cn != 0 {
		aR = ck
		aS = cl
		ch = cm
		ci = cn
		goto P
	}
	aU = ck
	aV = cl
	aW = cm
n:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aJ
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(aV)
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aW
	O = aU
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 15
	O = k
	goto b
a:
	if uint32(r&65535) <= 255 {
		goto Q
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bM = 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bL + bM
	cR = int32(uint32(r) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(bL))) = uint8(cR)
	if x <= bM {
		goto R
	}
	bN = -2
S:
	bO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bO + 1
	*(*uint8)(unsafe.Add(a, uint32(bO))) = uint8(r)
	bR = w
	bS = D
	bT = E
	bU = F
	bV = G
	bW = x + bN
	goto G
z:
	Z = u & 255
	if b <= Z {
		goto T
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	A = e
	o = Z
	B = Y
	bd = u
U:
	if uint32(A) < uint32(cw) {
		goto V
	}
	bj = R & 255
	if base.I32_extend8_s(o) <= base.I32_extend8_s(R) {
		goto W
	}
	bk = e - Z
	aa = bj
X:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(bk+aa))))
	*(*uint8)(unsafe.Add(a, uint32(aa+(d+37)))) = uint8(cz)
	au = aa + 1
	if uint32(au) < uint32(o) {
		aa = au
		goto X
	}
	bl = bk + au
Y:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = b
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = B
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bl
	cA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cA
	goto g
h:
	if S == b {
		goto Z
	}
	U = R & 255
	bp = j + (U - S)
	if base.I32_extend8_s(f) <= base.I32_extend8_s(R) {
		aA = bp
		goto o
	}
	bq = f & 255
	br = (f - U) & 3
	if br == 0 {
		goto aa
	}
	bs = j - S
	ab = U
	bt = br
ab:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(ab+bs))))
	*(*uint8)(unsafe.Add(a, uint32(ab+(d+37)))) = uint8(cF)
	bu = 1
	ax = ab + bu
	bv = bt - bu
	if bv != 0 {
		ab = ax
		bt = bv
		goto ab
	}
	ay = ax
	ac = ax + bs
ac:
	if 4294967292 < uint32(U-bq) {
		aA = ac
		goto o
	}
	ad = 0
ad:
	ae = ad + (ay + d)
	af = ad + ac
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	*(*uint8)(unsafe.Add(a, uint32(ae+37))) = uint8(cG)
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(af+1))))
	*(*uint8)(unsafe.Add(a, uint32(ae+38))) = uint8(cH)
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(af+2))))
	*(*uint8)(unsafe.Add(a, uint32(ae+39))) = uint8(cI)
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(af+3))))
	*(*uint8)(unsafe.Add(a, uint32(ae+40))) = uint8(cJ)
	az = ad + 4
	if bq-ay != az {
		ad = az
		goto ad
	}
	aA = az + ac
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aA
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(f)
	cK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cK
	*(*int32)(unsafe.Add(a, uint32(l2))) = 12
	goto g
T:
	j = e
	S = Z
	av = Y
	f = u
	goto h
ae:
	j = A
	S = o
	av = B
	f = o
	goto h
V:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	be = base.I32_extend8_s(aq)
	bf = 0
	if base.B2i32(base.B2i32(uint32(b) < 3) == bf)&base.B2i32(uint32(o) < 2) == bf {
		ar = base.B2i32(be < -64)
		goto p
	}
	if b == 3 {
		goto af
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aq)>>4))+uint32(_consts[163]))))
	ar = cy & (int32(1) << (uint(B&7) % 32))
p:
	if ar == 0 {
		goto ae
	}
	as = 1
	bg = bd + as
	bh = A + as
	bi = B<<6 + aq
	at = o + as
	if at < b {
		A = bh
		o = at
		B = bi
		bd = bg
		goto U
	}
	j = bh
	S = at
	av = bi
	f = bg
	goto h
af:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(B&15)+uint32(_consts[162]))))
	ar = cx & (int32(1) << (uint(int32(uint32(be&224)>>5)) % 32))
	goto p
W:
	bl = A + (bj - o)
	goto Y
q:
	if T&65535 == 0 {
		t = j
		y = g
		H = n
		I = b
		J = f
		K = e
		goto c
	}
	w = j
	r = T
	D = g
	x = n
	E = b
	F = f
	G = e
	goto a
Z:
	cB = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[164])))
	g = av - cB
	if 4 <= base.I32_extend8_s(f) {
		goto ag
	}
ah:
	bn = 2
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(a9+g>>10<<1))))
	cD = *(*int32)(unsafe.Add(a, uint32(a9+int32(uint32(g)>>(uint(bn)%32))&252+cC<<(uint(bn)%32))))
	aw = cD
ai:
	bo = g & 15
	T = int32(*(*uint16)(unsafe.Add(a, uint32(X+aw<<5&2097120+bo<<1))))
	if int32(uint32(aw)>>(uint(bo)%32))&65536 != 0 {
		w = j
		r = T
		D = g
		x = n
		E = b
		F = f
		G = e
		goto a
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(i)+35)))
	if cE != 0 {
		goto q
	}
	if uint32(g-57344) < 6400 {
		goto q
	}
	if 131071 < uint32(g-983040) {
		t = j
		y = g
		H = n
		I = b
		J = f
		K = e
		goto c
	}
	if T&65535 != 0 {
		w = j
		r = T
		D = g
		x = n
		E = b
		F = f
		G = e
		goto a
	}
	t = j
	y = g
	H = n
	I = b
	J = f
	K = e
	goto c
ag:
	bm = 0
	if ct&1 == bm {
		aw = bm
		goto ai
	}
	goto ah
aa:
	ay = U
	ac = bp
	goto ac
aj:
	aI = 1
	bJ = k + aI
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(X+cQ<<(uint(aI)%32)+q<<(uint(aI)%32)))))
	if bK == 0 {
		t = bJ
		y = q
		H = l
		I = b
		J = u
		K = e
		goto c
	}
	w = bJ
	r = bK
	D = q
	x = l
	E = b
	F = u
	G = e
	goto a
C:
	if int32(uint32(cv)>>(uint(int32(uint32(q)>>2))%32))&1 == 0 {
		goto aj
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aB = 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bw + aB
	*(*uint8)(unsafe.Add(a, uint32(bw))) = uint8(p)
	aC = k + aB
	if aC != z {
		k = aC
		l = l - aB
		goto A
	}
	h = aC
	goto e
r:
	Q = k
	ap = 0
	Y = q
	n = l
	b = bH
	u = C
	e = v
	R = bI
	goto k
l:
	bH = bG
	bI = 0
	goto r
f:
	if 4294967279 < uint32(p) {
		goto ak
	}
	bF = 2
al:
	bG = base.B2i32(4294967263 < uint32(p)) + bF
	goto l
am:
	if uint32(p) <= 4294967284 {
		goto f
	}
	bH = 0
	bI = 0
	goto r
D:
	if 4294967277 < uint32(p) {
		goto am
	}
	bx = q & 15
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+uint32(_consts[162]))))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if int32(uint32(cL)>>(uint(int32(uint32(by)>>5))%32))&1 == 0 {
		goto f
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(k+2))))
	aD = cM ^ 128
	if 63 < uint32(aD) {
		goto f
	}
	bz = k + 3
	bA = by&63 | bx<<6
	aE = 1
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(an+bA<<(uint(aE)%32)))))
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(X+cN<<(uint(aE)%32)+aD<<(uint(aE)%32)))))
	if bB != 0 {
		w = bz
		r = bB
		D = q
		x = l
		E = b
		F = C
		G = v
		goto a
	}
	t = bz
	y = bA<<6 | aD
	H = l
	I = b
	J = C
	K = v
	goto c
ak:
	bF = 3
	goto al
R:
	*(*uint8)(unsafe.Add(a, uint32(i)+76)) = uint8(r)
	cS = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+63)) = uint8(cS)
	*(*int32)(unsafe.Add(a, uint32(l2))) = 15
	O = w
	goto b
Q:
	bN = -1
	goto S
E:
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = cW
	h = t
	goto e
F:
	*(*int32)(unsafe.Add(a, uint32(l2))) = -127
	h = t
	goto e
J:
	bY = 3
	goto K
L:
	aU = ah
	aV = bX
	aW = aK
	goto n
M:
	ce = ah
	cf = 1
	cg = aK
	goto O
}
