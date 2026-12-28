//go:build !arm64 && !amd64

package p103

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p102"
	"unsafe"
)

func Fn355(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var K, b, L, N, O, P, Q, R, f, g, S, s, T, t, h, i int32
	var U, u, V, v, W, X, c, w, Y, Z, x, aa, ab, y, ac, ad int32
	var z, ae, af, A, ag, k, ah, ai, o, aj, ak, p, al, am, B, an int32
	var ao, ap, aq, C, ar, as, at, l, au, av, d, aw, e, ax, D, ay int32
	var E, az, F, aA, G, aB, H, aC, aD, I, aE, j, aF, aG, aH, aI int32
	var aJ, q, aK, aL, aM, aN, aO, aP, aQ, aR, J, aS, aT, n, aU, aV int32
	var aW, aX, r int32
	_ = aG
	K = m.G0
	b = K - 128
	m.G0 = b
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	if L != 172 {
		goto f
	}
	N = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	if N&1 == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, _consts[3]))
	if O == 0 {
		goto i
	}
	if l1 != 0 {
		goto j
	}
	t = 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	if l0 != 0 {
		goto l
	}
	v = 1
m:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	W = Fn11253(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = W
	c = b + 96
	w = *(*int32)(unsafe.Add(a, uint32(l2)+180))
	if w == 0 {
		goto n
	}
	Fn9577(m, c, 8396814, 9, w)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
o:
	x = *(*int32)(unsafe.Add(a, uint32(l2)+220))
	if x == 0 {
		goto p
	}
	Fn9577(m, c, 8828023, 10, x)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
q:
	y = *(*int32)(unsafe.Add(a, uint32(l2)+224))
	if y == 0 {
		goto r
	}
	Fn9577(m, c, 9087482, 9, y)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
s:
	z = *(*int32)(unsafe.Add(a, uint32(l2)+228))
	if z == 0 {
		goto t
	}
	Fn9577(m, c, 8698139, 12, z)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
u:
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(A)+6)))
	if ag&4 == 0 {
		p = A
		goto g
	}
	k = Fn9469(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, k, ai, int32(156))
	o = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if aj&64 != 0 {
		p = k
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ak + 1
	p = k
g:
	al = *(*int32)(unsafe.Add(a, _consts[4]))
	am = *(*int32)(unsafe.Add(a, _consts[5]))
	B = 0
	Fn10032(m, p, al, am, b+112, 3, b - -64, B, B)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	switch ao {
	case 0:
		goto v
	case 1:
		goto b
	default:
	case 6:
		goto w
	case 9:
		goto x
	}
	aK = Fn11640(m, b+112)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		goto b
	}
w:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aN = Fn12350(m, l2, aM+16)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	n = aN
c:
	Fn11796(m, b - -64)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	Fn11796(m, b+80)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Fn11796(m, c)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	Fn11796(m, b+112)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	r = n
h:
	m.G0 = b + 128
	return r
b:
	if l1 == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	Fn374(m, l2, 9346871, b)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	n = 0
	goto c
f:
	aP = *(*int32)(unsafe.Add(a, _consts[1]))
	aQ = m.T0[aP].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	r = aQ
	goto h
i:
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		r = Q
		goto h
	}
a:
	return 0
j:
	f = Fn27955(m, l1)
	a = m.M
	g = Fn9485(m, f&-8+24)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	s = g + 16
	if f != 0 {
		goto z
	}
A:
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(f+s))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	t = 262
	goto k
z:
	base.MemoryCopy(m, s, l1, f)
	goto A
l:
	h = Fn27955(m, l0)
	a = m.M
	i = Fn9485(m, h&-8+24)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	u = i + 16
	if h != 0 {
		goto B
	}
C:
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(h+u))) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	v = 262
	goto m
B:
	base.MemoryCopy(m, u, l0, h)
	goto C
n:
	Fn9573(m, c, 8396814, 9)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto o
p:
	Fn9573(m, c, 8828023, 10)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto q
r:
	Fn9573(m, c, 9087482, 9)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto s
t:
	Fn9573(m, c, 8698139, 12)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto u
x:
	as = *(*int32)(unsafe.Add(a, _consts[6]))
	at = *(*int32)(unsafe.Add(a, _consts[7]))
	l = Fn11504(m, b+112, 0, as, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if l == 0 {
		goto D
	}
	I = *(*int32)(unsafe.Add(a, uint32(l)+88))
	aE = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = aE + 1
	j = Fn12593(m, 0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if j == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 176
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 175
	*(*int32)(unsafe.Add(a, uint32(j))) = l
	aI = Fn12347(m, j, 0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	q = aI
F:
	if q != 0 {
		n = q
		goto c
	}
	goto b
v:
	ap = *(*int32)(unsafe.Add(a, _consts[3]))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	C = 16
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aq + C
	Fn374(m, l2, 8923351, b+C)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
D:
	Fn9628(m, 25526252, b+48)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	d = Fn9623(m, b+48, 0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	e = Fn10019(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	D = 16
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d + D
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + D
	Fn11871(m, 8701116, b+32)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if E&64 != 0 {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	F = az - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		goto d
	}
	if E&128 != 0 {
		goto G
	}
	Fn9438(m, e)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
d:
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if G&64 != 0 {
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	H = aB - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
		goto e
	}
	if G&128 != 0 {
		goto H
	}
	Fn9438(m, d)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
e:
	Fn11796(m, b+48)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
G:
	Fn27978(m, e)
	a = m.M
	goto d
H:
	Fn27978(m, d)
	a = m.M
	goto e
E:
	aG = Fn377(m, l)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	q = 0
	goto F
y:
	J = 0
	Fn374(m, l2, 9316651, J)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	n = J
	goto c
}
func Fn885(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var W, v, w, b, x, y, z, c, l, X, d, bI, bJ, Y, n, Z int32
	var bK, bL, o, p, bM, bN, q, aN, aa, ab, aO, ac, bO, ad, aP, aQ int32
	var aR, aS, ae, af, aT, aU, e, f, bP, aV, bQ, aW, bR, aX, bS, ag int32
	var aY, aZ, a0, ah, a1, a2, A, B, ai, bT, aj, bU, a3, bV, a4, ak int32
	var bW, al, am, a5, bX, an, ao, ap, a6, a7, aq, ar, as, bY, at, bZ int32
	var a8, b0, a9, g, h, i, j, au, ba, av, aw, bb, ax, ay, az, aA int32
	var k, aB, aC, aD, bc, C, bd, be, bf, aE, D, r, E, s, F, bg int32
	var bh, b1, b2, G, bi, aF, bj, aG, aH, aI, bk, bl, H, bm, I, J int32
	var b3, b4, K, bn, aJ, b5, b6, L, bo, bp, N, bq, br, bs, t, O int32
	var u, P, bt, b7, Q, bu, aK, bv, bw, bx, by, bz, R, bA, S, b8 int32
	var T, bB, bC, b9, U, bD, aL, bE, bF, ca, bG, V, bH, aM, cb int32
	W = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(v) < uint32(w) {
		goto e
	}
	b = w
f:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(x) < uint32(y) {
		goto g
	}
	z = y
h:
	c = b + z
	if uint32(y) < uint32(x) {
		goto i
	}
	l = y
j:
	if uint32(w) < uint32(v) {
		goto k
	}
	X = w
l:
	d = Fn889(m, l, X)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto m
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Y = 1
	n = bJ + l + X - Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = Z + (bK + bL) - Y
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = p + (bM + bN) - Y
	if b != p {
		goto n
	}
	ah = Z - b
	if ah == 0 {
		g = q
		h = W
		i = n
		j = o
		goto a
	}
	if b+1 == Z {
		goto o
	}
	a1 = ah & -2
	a2 = W
	A = n
	B = o
p:
	ai = 0
	bT = int32(*(*int8)(unsafe.Add(a, uint32(B))))
	aj = a2 + bT
	bU = base.B2i32(ai < aj)
	if ai < aj {
		goto q
	}
	a3 = ai
r:
	bV = a3 - aj
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(bV)
	a4 = 1
	ak = 0
	bW = int32(*(*int8)(unsafe.Add(a, uint32(B-a4))))
	al = bU + bW
	am = base.B2i32(ak < al)
	if ak < al {
		goto s
	}
	a5 = ak
t:
	bX = a5 - al
	*(*uint8)(unsafe.Add(a, uint32(A-a4))) = uint8(bX)
	an = 2
	ao = A - an
	ap = B - an
	a6 = a1 - an
	if a6 != 0 {
		a1 = a6
		a2 = am
		A = ao
		B = ap
		goto p
	}
	if ah&1 == 0 {
		g = q
		h = am
		i = ao
		j = ap
		goto a
	}
	a7 = am
	aq = ao
	ar = ap
u:
	as = 0
	bY = int32(*(*int8)(unsafe.Add(a, uint32(ar))))
	at = a7 + bY
	bZ = base.B2i32(as < at)
	if as < at {
		goto v
	}
	a8 = as
w:
	b0 = a8 - at
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(b0)
	a9 = 1
	g = q
	h = bZ
	i = aq - a9
	j = ar - a9
a:
	if 4 <= uint32(c) {
		goto x
	}
	D = 0
	r = g
	E = h
	s = i
	F = j
y:
	if uint32(c) <= uint32(D) {
		t = r
		O = E
		u = s
		goto c
	}
	bg = 1
	bh = D | bg
	if c&bg != 0 {
		goto z
	}
	bj = D
	aG = r
	aH = E
	aI = s
	bk = F
A:
	if bh == c {
		t = aG
		O = aH
		u = aI
		goto c
	}
	bl = c - bj
	H = aG
	bm = aH
	I = aI
	J = bk
B:
	b3 = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	b4 = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	K = b3 - (bm + b4)
	if K < 0 {
		goto C
	}
	bn = K
D:
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(bn)
	aJ = 1
	b5 = int32(*(*int8)(unsafe.Add(a, uint32(H-aJ))))
	b6 = int32(*(*int8)(unsafe.Add(a, uint32(J-aJ))))
	L = b5 - (b6 + int32(uint32(K)>>31))
	if L < 0 {
		goto E
	}
	bo = L
F:
	*(*uint8)(unsafe.Add(a, uint32(I-aJ))) = uint8(bo)
	bp = int32(uint32(L) >> 31)
	N = 2
	bq = I - N
	br = H - N
	bs = bl - N
	if bs != 0 {
		bl = bs
		H = br
		bm = bp
		I = bq
		J = J - N
		goto B
	}
	t = br
	O = bp
	u = bq
c:
	P = l - z
	if P == 0 {
		goto d
	}
	bt = 1
	if P&bt != 0 {
		goto G
	}
	bv = P
	bw = t
	bx = O
	by = u
H:
	if z+bt == l {
		goto d
	}
	bz = bv
	R = bw
	bA = bx
	S = by
I:
	b8 = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	T = b8 - bA
	if T < 0 {
		goto J
	}
	bB = T
K:
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(bB)
	bC = 1
	b9 = int32(*(*int8)(unsafe.Add(a, uint32(R-bC))))
	U = b9 + T>>31
	if U < 0 {
		goto L
	}
	bD = U
M:
	*(*uint8)(unsafe.Add(a, uint32(S-bC))) = uint8(bD)
	aL = 2
	bE = bz - aL
	if bE != 0 {
		bz = bE
		R = R - aL
		bA = int32(uint32(U) >> 31)
		S = S - aL
		goto I
	}
d:
	bF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	if ca != 0 {
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(bG) < 2 {
		goto b
	}
	V = bF + 1
	bH = bG
N:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = V
	aM = bH - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aM
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if cb != 0 {
		goto b
	}
	if 2 <= uint32(aM) {
		V = V + 1
		bH = aM
		goto N
	}
b:
	return d
e:
	b = v
	goto f
g:
	z = x
	goto h
i:
	l = x
	goto j
k:
	X = v
	goto l
m:
	return 0
n:
	aN = p - b
	aa = aN & 3
	if aa != 0 {
		goto O
	}
	aS = aN
	ae = q
	af = n
P:
	aT = 0
	if 4294967292 < uint32(b-p) {
		g = ae
		h = aT
		i = af
		j = o
		goto a
	}
	aU = aS
	e = ae
	f = af
Q:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(bP)
	aV = 1
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(e-aV))))
	*(*uint8)(unsafe.Add(a, uint32(f-aV))) = uint8(bQ)
	aW = 2
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(e-aW))))
	*(*uint8)(unsafe.Add(a, uint32(f-aW))) = uint8(bR)
	aX = 3
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(e-aX))))
	*(*uint8)(unsafe.Add(a, uint32(f-aX))) = uint8(bS)
	ag = 4
	aY = f - ag
	aZ = e - ag
	a0 = aU - ag
	if a0 != 0 {
		aU = a0
		e = aZ
		f = aY
		goto Q
	}
	g = aZ
	h = aT
	i = aY
	j = o
	goto a
O:
	ab = q
	aO = aa
	ac = n
R:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(bO)
	ad = 1
	aP = ac - ad
	aQ = ab - ad
	aR = aO - ad
	if aR != 0 {
		ab = aQ
		aO = aR
		ac = aP
		goto R
	}
	aS = p - b - aa
	ae = aQ
	af = aP
	goto P
o:
	a7 = W
	aq = n
	ar = o
	goto u
q:
	a3 = 10
	goto r
s:
	a5 = 10
	goto t
v:
	a8 = 10
	goto w
x:
	au = g
	ba = h
	av = i
	aw = j
	bb = 4
S:
	ax = 3
	ay = *(*int32)(unsafe.Add(a, uint32(au-ax)))
	az = 16
	aA = -16711936
	k = 8
	aB = *(*int32)(unsafe.Add(a, uint32(aw-ax)))
	aC = int32(uint32((ay^base.I32_rotr(ay, az))&aA)>>(uint(k)%32)) ^ base.I32_rotr(ay, k) - (ba + (int32(uint32((aB^base.I32_rotr(aB, az))&aA)>>(uint(k)%32)) ^ base.I32_rotr(aB, k)))
	aD = int32(uint32(aC)>>7)&16843009*-6 + aC&252645135
	*(*int32)(unsafe.Add(a, uint32(av-ax))) = int32(uint32((aD^base.I32_rotr(aD, az))&aA)>>(uint(k)%32)) ^ base.I32_rotr(aD, k)
	bc = int32(uint32(aC) >> 31)
	C = 4
	bd = au - C
	be = aw - C
	bf = av - C
	aE = bb + C
	if uint32(aE) <= uint32(c) {
		au = bd
		ba = bc
		av = bf
		aw = be
		bb = aE
		goto S
	}
	D = aE - 4
	r = bd
	E = bc
	s = bf
	F = be
	goto y
z:
	b1 = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	b2 = int32(*(*int8)(unsafe.Add(a, uint32(F))))
	G = b1 - (E + b2)
	if G < 0 {
		goto T
	}
	bi = G
U:
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(bi)
	aF = 1
	bj = bh
	aG = r - aF
	aH = int32(uint32(G) >> 31)
	aI = s - aF
	bk = F - aF
	goto A
T:
	bi = G + 10
	goto U
C:
	bn = K + 10
	goto D
E:
	bo = L + 10
	goto F
G:
	b7 = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	Q = b7 - O
	if Q < 0 {
		goto V
	}
	bu = Q
W:
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(bu)
	aK = 1
	bv = P - aK
	bw = t - aK
	bx = int32(uint32(Q) >> 31)
	by = u - aK
	goto H
V:
	bu = Q + 10
	goto W
J:
	bB = T + 10
	goto K
L:
	bD = U + 10
	goto M
}
func Fn1235(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aa, d, b, a2, a3, a4, C, ab, ac, a5, a6, a7, c, D, o, a8 int32
	var a9, ba, ad, ae, af, bb, bc, bd, E, ag, ah, ai, aj, be, bf, bg int32
	var g, bh, bi, p, ak, al, bj, F, am, bk, bl, bm, bn, G, an, H int32
	var I, ao, bo, ap, q, bp, bq, br, bs, bt, bu, bv, r, bw, J, aq int32
	var ar, bx, s, as, at, au, h, av, by, t, aw, ax, bz, K, ay, u int32
	var e, L, bA, bB, bC, bD, N, az, O, P, aA, bE, aB, v, bF, Q int32
	var aC, R, S, aD, bG, aE, w, aF, T, U, aG, bH, aH, x, aI, bI int32
	var bJ, y, bK, aJ, i, bL, bM, aK, aL, z, aM, bN, aN, j, bO, bP int32
	var aO, bQ, bR, k, bS, bT, aP, l, bU, A, V, W, aQ, bV, aR, n int32
	var aS, bW, aT, bX, bY, bZ, b0, aU, b1, b2, b3, b4, aV, aW, X, b5 int32
	var Y, aX, b6, Z, b7, b8, b9, ca, cb, cc, cd, aY, aZ, ce, cf, cg int32
	var B, ch, ci, cj, f, ck, cl, cm, a0, cn, co, a1, cp int32
	_, _, _ = bQ, cc, ci
	aa = 0
	d = m.G0
	b = d + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d + -24
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d + -28
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d + -20
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d + -16
	a3 = Fn9560(m, a2, 8556640, d+-48)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 == -1 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ab = C - 16
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if ac == 0 {
		goto w
	}
	c = *(*int32)(unsafe.Add(a, uint32(ac)))
	D = C - 12
	o = *(*int32)(unsafe.Add(a, uint32(D)))
	if o == 0 {
		goto m
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+24)))
	if a8 != 2 {
		goto m
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ae
	af = Fn1549(m, ad, ba, d+-4, d+-8)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if af == 0 {
		goto x
	}
	Fn1201(m, af, 1)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
b:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+60))
	br = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[br].(func(*base.Module, int32))(m, bq)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bu = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[bu].(func(*base.Module, int32))(m, bt)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
d:
	m.G0 = b - -64
	return
a:
	return
w:
	a5 = *(*int32)(unsafe.Add(a, uint32(C)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = a6
	Fn11869(m, 0, 9034556, b)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto d
m:
	r = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if r != 0 {
		goto y
	}
	J = 0
z:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	if ar == 0 {
		goto A
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+44))
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = as
	if o != 0 {
		goto B
	}
C:
	au = 9908232
D:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(au)+9)))
	av = Fn1550(m, aq+16, d+-4, d+-8, J, ar)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = av
	if av != 0 {
		f = h
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(D)))
	if t != 0 {
		goto E
	}
F:
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if J != 0 {
		goto G
	}
	if u == 0 {
		goto H
	}
	aV = 1
	aW = 0
	X = Fn12257(m, u, -1, aW)
	a = m.M
	if X == aW {
		Y = aV
		goto n
	}
	if u == X {
		Y = aV
		goto n
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	Y = base.B2i32(b5&255 != 0)
n:
	aX = Y
I:
	if aX != 0 {
		goto J
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Z = Fn12482(m, c, b6)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if Z == 0 {
		goto o
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if b8 == 16 {
		goto o
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	Fn1538(m, b9)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
o:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cc = Fn12488(m, c, cb, s)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	f = h
c:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cl = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[cl].(func(*base.Module, int32))(m, ck)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if a0 != 0 {
		goto K
	}
p:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a1 == 0 {
		goto d
	}
	Fn1201(m, a1, f)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto d
x:
	bc = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	E = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if E == 0 {
		goto L
	}
	ag = Fn27955(m, E)
	a = m.M
	ah = 0
	if ah < ag {
		goto M
	}
	ai = ah
N:
	aj = ai
O:
	be = Fn1345(m, bd+8, E, aj, ad)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+60))
	g = Fn1556(m, c, be, bg, a9)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if g == 0 {
		goto P
	}
	p = *(*int32)(unsafe.Add(a, uint32(D)))
	if p != 0 {
		goto Q
	}
R:
	bk = *(*int32)(unsafe.Add(a, uint32(g)+40))
	if bk == 2 {
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(g)+32))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	if bm != 13 {
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if bn != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)+8))
	an = 8893217
	if G == an {
		goto S
	}
	if G == 0 {
		goto T
	}
	H = G
	I = an
U:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if ao != bo {
		goto V
	}
	ap = 1
	if ao != 0 {
		H = H + ap
		I = I + ap
		goto U
	}
	q = 1
h:
	if q == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = 2
	goto b
L:
	aj = 0
	goto O
M:
	ai = ag
	goto N
P:
	Fn1201(m, 11, 1)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto b
Q:
	ak = *(*int32)(unsafe.Add(a, uint32(p)+8))
	al = 2
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(p)+24)))
	if bj == al {
		goto W
	}
	F = 3
X:
	if uint32(F) < uint32(ak) {
		goto Y
	}
	am = F
Z:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = am
	goto R
W:
	F = al
	goto X
Y:
	am = ak
	goto Z
S:
	q = 1
	goto h
T:
	q = 0
	goto h
V:
	q = 0
	goto h
y:
	bw = *(*int32)(unsafe.Add(a, uint32(r)+12))
	J = bw
	goto z
A:
	Fn9538(m, 2)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto d
B:
	at = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if at != 0 {
		au = at
		goto D
	}
	goto C
E:
	aw = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ax = 2
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(t)+24)))
	if bz == ax {
		goto aa
	}
	K = 3
ab:
	if uint32(K) < uint32(aw) {
		goto ac
	}
	ay = K
ad:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = ay
	goto F
aa:
	K = ax
	goto ab
ac:
	ay = aw
	goto ad
f:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ci = Fn12467(m, c, B, ch, s)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	f = h
	goto c
q:
	ce = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Fn12481(m, ce, c)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if aY == 0 {
		f = h
		goto c
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cg != 0 {
		f = h
		goto c
	}
	B = aZ
	goto f
G:
	if r != 0 {
		goto ae
	}
	e = 0
af:
	L = Fn12483(m, c, u, e)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if L == 0 {
		goto r
	}
	bB = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if bB == 16 {
		goto r
	}
	bC = *(*int32)(unsafe.Add(a, uint32(L)+12))
	Fn1538(m, bC)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
r:
	N = *(*int32)(unsafe.Add(a, uint32(b)+56))
	az = 8527451
	if N == az {
		goto ag
	}
	if N == 0 {
		goto ah
	}
	O = N
	P = az
ai:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if aA != bE {
		goto aj
	}
	aB = 1
	if aA != 0 {
		O = O + aB
		P = P + aB
		goto ai
	}
	v = 1
i:
	if v == 0 {
		goto ak
	}
al:
	aF = 9212347
	if e == aF {
		goto am
	}
	if e == 0 {
		goto an
	}
	T = e
	U = aF
ao:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if aG != bH {
		goto ap
	}
	aH = 1
	if aG != 0 {
		T = T + aH
		U = U + aH
		goto ao
	}
	x = 1
j:
	if x == 0 {
		goto k
	}
	aI = 0
	bI = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bJ != 0 {
		goto aq
	}
	y = aI
ar:
	if c == 0 {
		goto e
	}
	if y != 0 {
		goto as
	}
at:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if aJ == 0 {
		goto e
	}
	i = aJ
au:
	bL = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if bL != 0 {
		goto s
	}
	bM = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if bM == 0 {
		goto s
	}
	j = i
t:
	if j != 0 {
		goto av
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bP != 0 {
		goto aw
	}
	aO = 0
ax:
	bQ = Fn12404(m, c, s, aO)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	aY = 0
	aZ = aI
	goto q
ae:
	e = r + 16
	goto af
av:
	aU = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if aU != 0 {
		goto ay
	}
az:
	b3 = Fn12622(m, s)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b3
	f = h
	goto c
k:
	k = Fn12480(m, c, e)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if k != 0 {
		goto aA
	}
aB:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bZ = Fn1552(m, c, e, d+-12, bY)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	aY = 1
	aZ = bZ
	goto q
ag:
	v = 1
	goto i
ah:
	v = 0
	goto i
aj:
	v = 0
	goto i
ak:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bF != 0 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aC = 8527451
	if Q == aC {
		goto aC
	}
	if Q == 0 {
		goto aD
	}
	R = Q
	S = aC
aE:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if aD != bG {
		goto aF
	}
	aE = 1
	if aD != 0 {
		R = R + aE
		S = S + aE
		goto aE
	}
	w = 1
l:
	if w == 0 {
		goto k
	}
	goto al
aC:
	w = 1
	goto l
aD:
	w = 0
	goto l
aF:
	w = 0
	goto l
am:
	x = 1
	goto j
an:
	x = 0
	goto j
ap:
	x = 0
	goto j
aq:
	y = bI
	goto ar
e:
	j = 0
	goto t
aG:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if aL == 0 {
		goto e
	}
	z = aL
aH:
	aM = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if aM == 0 {
		goto u
	}
	bN = Fn12625(m, y, aM)
	a = m.M
	if bN == 0 {
		goto u
	}
	j = z
	goto t
as:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bK != 0 {
		goto aG
	}
	goto at
s:
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	if aK != 0 {
		i = aK
		goto au
	}
	goto e
u:
	aN = *(*int32)(unsafe.Add(a, uint32(z)))
	if aN != 0 {
		z = aN
		goto aH
	}
	goto e
aw:
	aO = bO
	goto ax
aA:
	bT = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if bT != 0 {
		B = k
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(k)))
	if aP != 0 {
		goto aI
	}
aJ:
	bW = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aT = Fn1551(m, c, bW)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if aT != 0 {
		B = aT
		goto f
	}
	goto aB
aI:
	l = aP
aK:
	bU = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if bU == 0 {
		goto v
	}
	A = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if A == 0 {
		goto v
	}
	if A == e {
		goto aL
	}
	if A == 0 {
		goto aM
	}
	if e == 0 {
		goto aN
	}
	V = A
	W = e
aO:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if aQ != bV {
		goto aP
	}
	aR = 1
	if aQ != 0 {
		V = V + aR
		W = W + aR
		goto aO
	}
	n = 1
g:
	if n != 0 {
		B = l
		goto f
	}
v:
	aS = *(*int32)(unsafe.Add(a, uint32(l)))
	if aS != 0 {
		l = aS
		goto aK
	}
	goto aJ
aL:
	n = 1
	goto g
aM:
	n = 0
	goto g
aN:
	n = 0
	goto g
aP:
	n = 0
	goto g
ay:
	b1 = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[b1].(func(*base.Module, int32))(m, aU)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto az
H:
	aX = -1
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 5
	f = 1
	goto c
K:
	cn = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[cn].(func(*base.Module, int32))(m, a0)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto p
	goto p
}
func Fn1318(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aa, aU, bV, j, bW, aV, G, bX, aW, v, w, ab, H, x, ac, aX int32
	var bY, bZ, aY, b0, y, aZ, ad, a0, ae, af, a1, b1, a2, I, a3, k int32
	var b2, ag, J, z, ah, a4, b3, b4, a5, b5, A, a6, ai, a7, aj, ak int32
	var a8, b6, a9, K, ba, bb, e, b7, al, L, B, am, bc, b8, b9, bd int32
	var ca, C, be, an, bf, ao, ap, bg, cb, bh, N, cc, bi, aq, bj, bk int32
	var bl, bm, cd, f, bn, O, l, ce, ar, P, bo, as, cf, at, cg, ch int32
	var bp, ci, bq, br, bs, bt, n, bu, au, cj, c, i, ck, cl, cm, D int32
	var cn, co, o, cp, bv, bw, bx, by, cq, cr, cs, p, b, ct, d, Q int32
	var cu, q, av, cv, aw, ax, bz, cw, bA, bB, bC, ay, az, cx, aA, bD int32
	var aB, aC, bE, cy, R, bF, g, S, E, cz, h, aD, cA, cB, aE, aF int32
	var bG, cC, bH, bI, bJ, aG, aH, cD, aI, bK, T, U, cE, V, r, aJ int32
	var cF, s, aK, cG, aL, aM, bL, cH, bM, bN, bO, aN, aO, cI, aP, bP int32
	var aQ, aR, bQ, cJ, aS, bR, cK, cL, aT, cM, t, cN, cO, cP, F, cQ int32
	var cR, u, cS, bS, cT, cU, cV, bT, W, cW, bU int32
	var X, Y, Z int64
	_ = cg
	aa = 0
	if l0 == aa {
		j = aa
		goto k
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aU == 0 {
		j = aa
		goto k
	}
	bV = *(*int32)(unsafe.Add(a, uint32(aU)))
	j = bV
k:
	if j == 0 {
		goto B
	}
	if j == 0 {
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if aV == 0 {
		goto l
	}
	G = aV
C:
	bX = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if bX == 1 {
		goto D
	}
	aW = *(*int32)(unsafe.Add(a, uint32(G)+24))
	if aW != 0 {
		G = aW
		goto C
	}
l:
	v = 0
E:
	w = *(*int32)(unsafe.Add(a, _consts[9]))
	if v == 0 {
		goto F
	}
	ab = *(*int32)(unsafe.Add(a, _consts[10]))
	H = 0
	x = *(*int32)(unsafe.Add(a, uint32(v)+36))
	if x == H {
		y = H
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if ab == ac {
		goto G
	}
	if ac&1 != 0 {
		goto H
	}
	aX = ac
I:
	if aX != 0 {
		y = H
		goto c
	}
	bY = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bZ = Fn12625(m, bY, ab)
	a = m.M
	if bZ == 0 {
		y = H
		goto c
	}
	aY = 1
	b0 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if b0 != 0 {
		y = aY
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = ab
	y = aY
c:
	aZ = y
J:
	if aZ == 0 {
		goto m
	}
	ad = *(*int32)(unsafe.Add(a, uint32(v)+8))
	a0 = 8744767
	if ad == a0 {
		goto K
	}
	if ad == 0 {
		goto L
	}
	ae = ad
	af = a0
M:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if a1 != b1 {
		goto N
	}
	a2 = 1
	if a1 != 0 {
		ae = ae + a2
		af = af + a2
		goto M
	}
	I = 1
g:
	if I == 0 {
		goto m
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if a3 == 0 {
		b = w
		goto d
	}
	k = a3
O:
	b2 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if b2 != 1 {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, _consts[10]))
	J = 0
	z = *(*int32)(unsafe.Add(a, uint32(k)+36))
	if z == J {
		A = J
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if ag == ah {
		goto P
	}
	if ah&1 != 0 {
		goto Q
	}
	a4 = ah
R:
	if a4 != 0 {
		A = J
		goto e
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	b4 = Fn12625(m, b3, ag)
	a = m.M
	if b4 == 0 {
		A = J
		goto e
	}
	a5 = 1
	b5 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if b5 != 0 {
		A = a5
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = ag
	A = a5
e:
	a6 = A
S:
	if a6 == 0 {
		goto n
	}
	ai = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a7 = 8828907
	if ai == a7 {
		goto T
	}
	if ai == 0 {
		goto U
	}
	aj = ai
	ak = a7
V:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if a8 != b6 {
		goto W
	}
	a9 = 1
	if a8 != 0 {
		aj = aj + a9
		ak = ak + a9
		goto V
	}
	K = 1
h:
	if K != 0 {
		bl = k
		goto o
	}
n:
	ba = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if ba != 0 {
		k = ba
		goto O
	}
	b = w
d:
	ct = *(*int32)(unsafe.Add(a, _consts[9]))
	if b != ct {
		goto X
	}
Y:
	bT = b
Z:
	W = bT
p:
	*(*int32)(unsafe.Add(a, uint32(l1))) = W
	cW = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if cW&64 != 0 {
		goto aa
	}
	bU = 262
ab:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bU
	return 0
B:
	Fn1201(m, 11, 1)
	a = m.M
	bW = m.ExcPending
	if bW == 0 {
		return -1
	}
a:
	return 0
D:
	v = G
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	return 0
o:
	bm = 0
	cd = m.G0
	f = cd - 16
	m.G0 = f
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	bn = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	if bn == bm {
		goto q
	}
	O = bn
	l = bm
ac:
	ce = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if 1 < uint32(ce-3) {
		n = l
		goto r
	}
	ar = *(*int32)(unsafe.Add(a, uint32(O)+40))
	if ar == 0 {
		n = l
		goto r
	}
	P = Fn27955(m, ar)
	a = m.M
	if l != 0 {
		goto ad
	}
	at = P
ae:
	cg = Fn11736(m, f+8, at, 0)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	bq = bp
	br = at
	bs = ci
af:
	if P != 0 {
		goto ag
	}
ah:
	bt = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = br
	n = bt
r:
	bu = *(*int32)(unsafe.Add(a, uint32(O)+24))
	if bu != 0 {
		O = bu
		l = n
		goto ac
	}
	if n == 0 {
		goto q
	}
	au = 0
	cj = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*uint8)(unsafe.Add(a, uint32(n+cj)+16)) = uint8(au)
	c = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if c == au {
		p = au
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(ck) <= uint32(i) {
		goto ai
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if cl&64 != 0 {
		goto s
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c)))
	if cm != 1 {
		goto s
	}
	D = Fn9490(m, c, 1, i, 24)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = i
	co = *(*int32)(unsafe.Add(a, uint32(D)+4))
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = co & -513
	p = D
b:
	m.G0 = f + 16
	b = p
	goto d
m:
	bb = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if bb == 0 {
		b = w
		goto d
	}
	e = bb
t:
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if b7 != 1 {
		goto u
	}
	al = *(*int32)(unsafe.Add(a, _consts[11]))
	L = 0
	B = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if B == L {
		C = L
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if al == am {
		goto aj
	}
	if am&1 != 0 {
		goto ak
	}
	bc = am
al:
	if bc != 0 {
		C = L
		goto f
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	b9 = Fn12625(m, b8, al)
	a = m.M
	if b9 == 0 {
		C = L
		goto f
	}
	bd = 1
	ca = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if ca != 0 {
		C = bd
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = al
	C = bd
f:
	be = C
am:
	if be != 0 {
		goto an
	}
ao:
	cc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if cc != 1 {
		goto u
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bi != 0 {
		e = bi
		goto t
	}
u:
	aq = e
ap:
	bj = *(*int32)(unsafe.Add(a, uint32(aq)+24))
	if bj != 0 {
		e = bj
		goto t
	}
	bk = *(*int32)(unsafe.Add(a, uint32(aq)+20))
	if bk != 0 {
		aq = bk
		goto ap
	}
	b = w
	goto d
G:
	aZ = 1
	goto J
H:
	aX = 0
	goto I
K:
	I = 1
	goto g
L:
	I = 0
	goto g
N:
	I = 0
	goto g
P:
	a6 = 1
	goto S
Q:
	a4 = 0
	goto R
T:
	K = 1
	goto h
U:
	K = 0
	goto h
W:
	K = 0
	goto h
aj:
	be = 1
	goto am
ak:
	bc = 0
	goto al
an:
	an = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bf = 8828907
	if an == bf {
		goto aq
	}
	if an == 0 {
		goto ar
	}
	ao = an
	ap = bf
as:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if bg != cb {
		goto at
	}
	bh = 1
	if bg != 0 {
		ao = ao + bh
		ap = ap + bh
		goto as
	}
	N = 1
i:
	if N != 0 {
		bl = e
		goto o
	}
	goto ao
aq:
	N = 1
	goto i
ar:
	N = 0
	goto i
at:
	N = 0
	goto i
q:
	cs = *(*int32)(unsafe.Add(a, _consts[9]))
	p = cs
	goto b
ad:
	bo = *(*int32)(unsafe.Add(a, uint32(l)+12))
	as = bo + P
	cf = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(as) < uint32(cf) {
		bq = l
		br = as
		bs = bo
		goto af
	}
	at = as
	goto ae
ag:
	base.MemoryCopy(m, bq+bs+16, ar, P)
	goto ah
ai:
	p = c
	goto b
s:
	o = Fn9485(m, i&-8+24)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(o))) = 94489280513
	bv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(i) < uint32(bv) {
		goto au
	}
	bw = bv
av:
	bx = bw + 1
	if bx != 0 {
		goto aw
	}
ax:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if cq&64 != 0 {
		p = o
		goto b
	}
	cr = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = cr - 1
	p = o
	goto b
au:
	bw = i
	goto av
aw:
	by = 16
	base.MemoryCopy(m, o+by, c+by, bx)
	goto ax
X:
	d = b + 16
	Q = *(*int32)(unsafe.Add(a, _consts[12]))
	cu = m.G0
	q = cu - 32
	X = 0
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = X
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = X
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(q))) = X
	av = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if av == 0 {
		goto ay
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+1)))
	if cv != 0 {
		goto az
	}
	aC = 0
aA:
	bE = aC + 1
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(d+aC))))
	if cy == av {
		aC = bE
		goto aA
	}
	R = bE - 1
v:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(bF) <= uint32(R) {
		aT = d
		goto w
	}
	g = R + d
	S = d
	E = Q
aB:
	cz = m.G0
	h = cz - 32
	m.G0 = h
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if aD != 0 {
		goto aC
	}
aD:
	cB = Fn27947(m, g, base.I32_extend8_s(aD))
	a = m.M
	T = cB
j:
	m.G0 = h + 32
	U = T - g
	if g != S {
		goto aE
	}
	V = E
aF:
	r = g + U
	aJ = U + S
	cF = m.G0
	s = cF - 32
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = Z
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = Z
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(s))) = Z
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if aK == 0 {
		goto aG
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(V)+1)))
	if cG != 0 {
		goto aH
	}
	aR = 0
aI:
	bQ = aR + 1
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(r+aR))))
	if cJ == aK {
		aR = bQ
		goto aI
	}
	aS = bQ - 1
x:
	bR = aS + r
	if uint32(d+bF) <= uint32(bR) {
		aT = aJ
		goto w
	}
	cK = 32
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(cK)
	cL = *(*int32)(unsafe.Add(a, _consts[12]))
	g = bR
	S = aJ + 1
	E = cL
	goto aB
w:
	cM = 0
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(cM)
	t = aT - d
	cN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if t != cN {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	cV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cV & -513
	goto Y
ay:
	R = 0
	goto v
az:
	aw = Q + 1
	ax = av
aK:
	bz = q + int32(uint32(ax)>>3)&28
	cw = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = 1
	*(*int32)(unsafe.Add(a, uint32(bz))) = int32(int64(cw) | int64(bA<<(uint(ax)%32)))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if bB != 0 {
		aw = aw + bA
		ax = bB
		goto aK
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bC == 0 {
		aB = d
		goto y
	}
	ay = d
	az = bC
aL:
	cx = *(*int32)(unsafe.Add(a, uint32(q+int32(uint32(az)>>3)&28)))
	if int32(uint32(cx)>>(uint(az)%32))&1 == 0 {
		aB = ay
		goto y
	}
	aA = ay + 1
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if bD != 0 {
		ay = aA
		az = bD
		goto aL
	}
	aB = aA
y:
	R = aB - d
	goto v
aM:
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = Y
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = Y
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(h))) = Y
	aE = E + 1
	aF = aD
aN:
	bG = h + int32(uint32(aF)>>3)&28
	cC = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = 1
	*(*int32)(unsafe.Add(a, uint32(bG))) = int32(int64(cC) | int64(bH<<(uint(aF)%32)))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if bI != 0 {
		aE = aE + bH
		aF = bI
		goto aN
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if bJ == 0 {
		T = g
		goto j
	}
	aG = g
	aH = bJ
aO:
	cD = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aH)>>3)&28)))
	if int32(uint32(cD)>>(uint(aH)%32))&1 != 0 {
		T = aG
		goto j
	}
	aI = aG + 1
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if bK != 0 {
		aG = aI
		aH = bK
		goto aO
	}
	T = aI
	goto j
aC:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	if cA != 0 {
		goto aM
	}
	goto aD
aE:
	if U != 0 {
		goto aP
	}
aQ:
	cE = *(*int32)(unsafe.Add(a, _consts[12]))
	V = cE
	goto aF
aP:
	base.MemoryCopy(m, S, g, U)
	goto aQ
aG:
	aS = 0
	goto x
aH:
	aL = V + 1
	aM = aK
aR:
	bL = s + int32(uint32(aM)>>3)&28
	cH = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = 1
	*(*int32)(unsafe.Add(a, uint32(bL))) = int32(int64(cH) | int64(bM<<(uint(aM)%32)))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if bN != 0 {
		aL = aL + bM
		aM = bN
		goto aR
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if bO == 0 {
		aQ = r
		goto z
	}
	aN = r
	aO = bO
aS:
	cI = *(*int32)(unsafe.Add(a, uint32(s+int32(uint32(aO)>>3)&28)))
	if int32(uint32(cI)>>(uint(aO)%32))&1 == 0 {
		aQ = aN
		goto z
	}
	aP = aN + 1
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if bP != 0 {
		aN = aP
		aO = bP
		goto aS
	}
	aQ = aP
z:
	aS = aQ - r
	goto x
aJ:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if cO&64 != 0 {
		goto A
	}
	cP = *(*int32)(unsafe.Add(a, uint32(b)))
	if cP != 1 {
		goto A
	}
	F = Fn9490(m, b, 1, t, 24)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = t
	cR = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = cR & -513
	W = F
	goto p
A:
	u = Fn9485(m, t&-8+24)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(u))) = 94489280513
	bS = t + 1
	if bS != 0 {
		goto aT
	}
aU:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if cT&64 != 0 {
		bT = u
		goto Z
	}
	cU = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = cU - 1
	W = u
	goto p
aT:
	base.MemoryCopy(m, u+16, d, bS)
	goto aU
aa:
	bU = 6
	goto ab
}
func Fn1799(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, at, b, I, J, au, av, aw, K, L, ax, ay, az, aA, aB, aC int32
	var j, p, v, aD, w, k, N, x, O, y, P, z, Q, R, S, A int32
	var aE, T, B, U, V, s, aF, g, t, W, aG, aH, aI, X, aJ, Y int32
	var aK, Z, aa, u, aL, aM, ab, C, D, ac, ad, aN, aO, aP, ae, af int32
	var aQ, aR, aS, aT, ag, d, e, aU, l, aV, ah, ai, aW, aX, aY, aj int32
	var E, h, F, G, aZ, n, a0, ak, a1, al, am, a2, a3, a4, a5, a6 int32
	var a7, a8, an, a9, c, q, ba, bb, bc, ao, H, bd, be, bf, r, bg int32
	var bh, ap, bi, aq, bj, bk, bl, bm, ar, as, bn, i, bo, f int32
	o = 0
	at = m.G0
	b = at - 32
	m.G0 = b
	switch l0 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto r
	case 5:
		goto s
	default:
		E = 1
		h = o
		F = o
		G = o
	}
h:
	if l3 != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 6
	a5 = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a5
i:
	if F != 0 {
		goto u
	}
v:
	if E != 0 {
		goto w
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if a7 == 6 {
		goto x
	}
	an = Fn11646(m, b+16)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	c = an
	q = an
y:
	if l4 != 0 {
		goto z
	}
A:
	bb = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn9438(m, bb)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if ao != 0 {
		goto B
	}
	bj = Fn9494(m, 9355702)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bj
j:
	if c == 0 {
		goto C
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bl&64 != 0 {
		goto D
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	ar = bm - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		i = h
		goto d
	}
	as = h
E:
	Fn9438(m, c)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	i = as
d:
	Fn11796(m, b+16)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	f = i
c:
	m.G0 = b + 32
	return f
b:
	aU = *(*int32)(unsafe.Add(a, uint32(l2)))
	l = Fn9499(m, l3, 1, 24)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if l == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = l3
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	ai = l + 16
	if l3 != 0 {
		goto G
	}
H:
	aW = 0
	*(*uint8)(unsafe.Add(a, uint32(l3+ai))) = uint8(aW)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	Fn9058(m, l1, b, d)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, _consts[13]))
	if aY != 0 {
		goto I
	}
	aj = 1
	E = aj
	h = ah
	F = aj
	G = e
	goto h
k:
	d = 25535888
	e = ag
	goto b
f:
	aT = Fn11250(m, j, l1, p)
	a = m.M
	if aT != 0 {
		goto J
	}
	ag = 25633672
	goto k
K:
	ag = 25633672
	goto k
q:
	E = 0
	h = 1
	F = o
	G = o
	goto h
r:
	ae = 25633704
	af = 25535904
	aQ = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if aQ != 0 {
		d = af
		e = ae
		goto b
	}
	aR = Fn11253(m)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 775
	*(*int32)(unsafe.Add(a, _consts[15])) = aR
	d = af
	e = ae
	goto b
s:
	ac = 25633688
	ad = 25535920
	aN = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	if aN != 0 {
		d = ad
		e = ac
		goto b
	}
	aO = Fn11253(m)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = 775
	*(*int32)(unsafe.Add(a, _consts[17])) = aO
	d = ad
	e = ac
	goto b
p:
	aA = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if aA == 0 {
		goto L
	}
M:
	j = *(*int32)(unsafe.Add(a, _consts[19]))
	p = Fn27955(m, l1)
	a = m.M
	v = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if 57 < v {
		goto f
	}
	if v <= 47 {
		goto N
	}
O:
	w = b + 16
	k = 0
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	x = base.B2i32(N == 45)
	O = l1 + x
	y = int32(*(*int8)(unsafe.Add(a, uint32(O))))
	if base.B2i32(y == 48)&base.B2i32(2 <= uint32(p)) != 0 {
		g = k
		goto e
	}
	P = p - x
	if 10 < P {
		g = k
		goto e
	}
	if base.B2i32(P == 10)&base.B2i32(51 <= y) != 0 {
		g = k
		goto e
	}
	z = y - 48
	*(*int32)(unsafe.Add(a, uint32(w))) = z
	if N == 45 {
		goto P
	}
	Q = 1
Q:
	if p != Q {
		goto R
	}
	s = z
S:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aF == 45 {
		goto T
	}
	if s < 0 {
		g = k
		goto e
	}
U:
	g = 1
e:
	if g == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+16))
	W = 0
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if aG&4 != 0 {
		goto V
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+(aK|t)<<2)))
	if Z == -1 {
		C = W
		goto g
	}
	aa = Z
W:
	u = aa + Y
	aL = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if aL != t {
		goto l
	}
	aM = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if aM != 0 {
		goto l
	}
	D = u
m:
	if D == 0 {
		goto K
	}
	f = 0
	goto c
o:
	K = 25633656
	L = 25535872
	ax = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	if ax != 0 {
		d = L
		e = K
		goto b
	}
	ay = Fn11253(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = 775
	*(*int32)(unsafe.Add(a, _consts[21])) = ay
	d = L
	e = K
	goto b
n:
	I = 25633640
	J = 25535856
	au = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if au != 0 {
		d = J
		e = I
		goto b
	}
	av = Fn11253(m)
	a = m.M
	aw = m.ExcPending
	if aw == 0 {
		*(*int32)(unsafe.Add(a, _consts[22])) = 775
		*(*int32)(unsafe.Add(a, _consts[23])) = av
		d = J
		e = I
		goto b
	}
a:
	return 0
L:
	aB = Fn11253(m)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 775
	*(*int32)(unsafe.Add(a, _consts[24])) = aB
	goto M
N:
	if v != 45 {
		goto f
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32((aD-58)&255) < 246 {
		goto f
	}
	goto O
P:
	Q = 2
	goto Q
R:
	R = x ^ -1 + p
	S = z
	A = O + 1
X:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	T = (aE - 48) & 255
	if 9 < uint32(T) {
		g = k
		goto e
	}
	B = S*10 + T
	*(*int32)(unsafe.Add(a, uint32(w))) = B
	U = 1
	V = R - U
	if V != 0 {
		R = V
		S = B
		A = A + U
		goto X
	}
	s = B
	goto S
T:
	if s-1 < 0 {
		g = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 0 - s
	goto U
g:
	D = C
	goto m
V:
	aH = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if uint32(t) < uint32(aH) {
		goto Y
	}
Z:
	D = 0
	goto m
Y:
	aI = *(*int32)(unsafe.Add(a, uint32(j)+16))
	X = aI + t<<4
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(X)+8)))
	if aJ != 0 {
		C = X
		goto g
	}
	goto Z
aa:
	C = W
	goto g
l:
	ab = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if ab != -1 {
		aa = ab
		goto W
	}
	goto aa
J:
	f = 0
	goto c
F:
	f = 0
	goto c
G:
	base.MemoryCopy(m, ai, aU, l3)
	goto H
I:
	f = 0
	goto c
t:
	aZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	n = Fn9499(m, l3, 1, 24)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if n == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	ak = n + 16
	if l3 != 0 {
		goto ac
	}
ad:
	a1 = 0
	*(*uint8)(unsafe.Add(a, uint32(l3+ak))) = uint8(a1)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	al = *(*int32)(unsafe.Add(a, _consts[25]))
	if al == 516 {
		goto i
	}
	am = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[26]))
	Fn1803(m, b+16, al, a2, am)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[13]))
	if a4 == 0 {
		goto i
	}
	f = am
	goto c
ab:
	f = 0
	goto c
ac:
	base.MemoryCopy(m, ak, aZ, l3)
	goto ad
u:
	Fn9058(m, l1, b+16, G)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto v
w:
	f = h
	goto c
x:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	c = 0
	q = a8
	goto y
z:
	ba = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(l4))) = ba
	goto A
B:
	H = Fn9497(m, ao+1)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = H
	if H == 0 {
		goto ae
	}
	bi = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aq = bi + 1
	if aq == 0 {
		goto j
	}
	base.MemoryCopy(m, H, q+16, aq)
	goto j
ae:
	be = Fn9494(m, 9355702)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = be
	if l4 != 0 {
		goto af
	}
ag:
	r = 0
	if c == r {
		i = r
		goto d
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bg&64 != 0 {
		i = r
		goto d
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	ap = bh - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap == 0 {
		as = r
		goto E
	}
	i = r
	goto d
af:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	goto ag
C:
	i = h
	goto d
D:
	i = h
	goto d
}
func Fn1959(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bM, j, aQ, bN, P, bO, Q, i, bP, bQ, R, bR, aR, bS, af, ag int32
	var aS, aT, aU, S, aV, T, aW, bT, ah, bU, ai, bV, bW, bX, bY, aX int32
	var bZ, b0, b1, aj, b2, b3, b4, b5, aY, b6, aZ, a0, a1, b7, b8, U int32
	var b9, b, ak, f, a2, a3, ca, al, a4, g, C, h, r, a5, am, a6 int32
	var a7, a8, a9, s, an, t, u, v, w, x, cb, cc, y, cd, ce, V int32
	var cf, cg, ch, ci, cj, ck, ba, cl, cm, cn, co, cp, D, z, cq, ao int32
	var W, cr, cs, ct, cu, bb, bc, bd, be, e, k, l, n, o, bf, bg int32
	var E, ap, aq, ar, as, bh, cv, F, bi, p, A, X, Y, G, cw, cx int32
	var cy, bj, cz, bk, cA, bl, cB, bm, at, B, H, Z, bn, au, I, bo int32
	var aa, av, bp, aw, ax, cC, bq, ay, az, br, aA, aB, cD, bs, aC, ab int32
	var aD, bt, bu, bv, cE, bw, aE, bx, by, bz, cF, ac, bA, c, J, K int32
	var d, cG, cH, cI, cJ, L, ad, cK, cL, cM, cN, cO, cP, bB, cQ, cR int32
	var cS, cT, cU, N, aF, aG, bC, aH, aI, cV, bD, aJ, aK, bE, aL, aM int32
	var cW, bF, aN, ae, aO, bG, cX, q, bH, cY, bI, aP, bJ, O, bK, bL int32
	bM = m.G0
	j = bM - 16
	m.G0 = j
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(aQ-5) <= 4294967293 {
		goto u
	}
	Q = l0 + 48
	i = *(*int32)(unsafe.Add(a, _consts[27]))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bP == 8 {
		goto v
	}
	ah = i
w:
	if ah != 0 {
		goto x
	}
	Fn9525(m, 9, 1, 0, 18, Q)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
b:
	m.G0 = j + 16
	return
u:
	Fn9524(m, 3, 4)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	P = 0
	Fn9525(m, 1, P, P, P, P)
	a = m.M
	bO = m.ExcPending
	if bO == 0 {
		goto b
	}
a:
	return
l:
	aj = l0 + 80
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if b2 == 4 {
		goto y
	}
	b4 = Fn9548(m, aj, j+8, 3)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if b4 != 0 {
		goto m
	}
	aY = 0
	Fn9525(m, 9, 3, aY, aY, aj)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto b
x:
	b0 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	Fn9525(m, 3, 1, b0+16, 0, Q)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto b
i:
	ai = l0 - -64
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bV == 4 {
		goto z
	}
	bX = Fn9548(m, ai, j+12, 2)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if bX != 0 {
		goto l
	}
	aX = 0
	Fn9525(m, 9, 2, aX, aX, ai)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto b
v:
	if i == 0 {
		goto i
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(bQ)+16))
	if R == i {
		goto i
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if bR&1 != 0 {
		goto A
	}
	aU = R
B:
	S = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	aV = base.B2i32(S == i)
	if S == i {
		T = aV
		goto j
	}
	if S != 0 {
		aU = S
		goto B
	}
	T = aV
j:
	aW = T
C:
	if aW != 0 {
		goto i
	}
	bT = *(*int32)(unsafe.Add(a, _consts[27]))
	ah = bT
	goto w
A:
	aR = *(*int32)(unsafe.Add(a, uint32(R)+272))
	if aR == 0 {
		goto D
	}
	bS = *(*int32)(unsafe.Add(a, uint32(R)+288))
	af = bS
	ag = aR - 1
E:
	aS = *(*int32)(unsafe.Add(a, uint32(af)))
	aT = base.B2i32(aS == i)
	if aS == i {
		T = aT
		goto j
	}
	if ag != 0 {
		af = af + 4
		ag = ag - 1
		goto E
	}
	T = aT
	goto j
D:
	aW = 0
	goto C
z:
	bW = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bW
	goto l
m:
	if aQ == 3 {
		U = 0
		goto k
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if aZ == 3 {
		U = 1
		goto k
	}
	if aZ != 2 {
		goto F
	}
	U = 0
k:
	b9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	b = *(*int32)(unsafe.Add(a, uint32(b9-8)))
	ak = 0
	f = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if f <= ak {
		bK = ak
		goto G
	}
	if f == 1 {
		O = 1
		goto c
	}
	switch U {
	case 0:
		goto H
	case 1:
		goto I
	default:
		O = 0
	}
c:
	bK = O
G:
	if bK != 0 {
		goto J
	}
	bL = 2
K:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bL
	goto b
y:
	b3 = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b3
	goto m
F:
	a0 = l0 + 96
	a1 = Fn9545(m, a0, 4)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if a1 != 2 {
		U = base.B2i32(a1 != 0)
		goto k
	}
	Fn9525(m, 9, 4, 0, 2, a0)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto b
n:
	O = 1
	goto c
H:
	by = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if by <= 0 {
		O = 1
		goto c
	}
	bz = f - 1
	cF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ac = cF
	bA = by
	c = ak
L:
	if 0 < ac {
		goto M
	}
	bI = ac
	aP = bA
N:
	bJ = c + f
	if bJ < aP {
		ac = bI
		bA = aP
		c = bJ
		goto L
	}
	goto n
I:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if a2 <= 0 {
		O = 1
		goto c
	}
	a3 = f - 1
	ca = *(*int32)(unsafe.Add(a, uint32(b)+4))
	al = ca
	a4 = a2
	g = 0
O:
	if 0 < al {
		goto P
	}
	bw = al
	aE = a4
Q:
	bx = f + g
	if bx < aE {
		al = bw
		a4 = aE
		g = bx
		goto O
	}
	goto n
P:
	C = g + a3
	h = 0
R:
	r = 0
	a5 = r
	am = r
	a6 = r
	a7 = r
	a8 = r
	a9 = r
S:
	s = g + am
	an = 0
	t = a5
	u = a6
	v = a7
	w = a8
	x = a9
T:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	if s < cb {
		e = t
		k = u
		l = v
		n = w
		o = x
		goto d
	}
	cc = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	if cc < s {
		e = t
		k = u
		l = v
		n = w
		o = x
		goto d
	}
	y = an + h
	cd = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	if y < cd {
		e = t
		k = u
		l = v
		n = w
		o = x
		goto d
	}
	ce = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	if ce < y {
		e = t
		k = u
		l = v
		n = w
		o = x
		goto d
	}
	V = 0
	cf = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	if s < cf {
		D = V
		goto e
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	if cg < s {
		D = V
		goto e
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	if y < ch {
		D = V
		goto e
	}
	ci = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	if ci < y {
		D = V
		goto e
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	if cj != 0 {
		goto U
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b)))
	co = *(*int32)(unsafe.Add(a, uint32(cn+s<<2)))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(co+y))))
	D = cp
e:
	z = D
V:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	if cq != 0 {
		goto W
	}
	W = z << 2
	cr = *(*int32)(unsafe.Add(a, uint32(b+2064+W)))
	cs = *(*int32)(unsafe.Add(a, uint32(W+(b+1040))))
	ct = *(*int32)(unsafe.Add(a, uint32(W+(b+16))))
	cu = *(*int32)(unsafe.Add(a, uint32(W+(b+6200))))
	bb = cr
	bc = cs
	bd = ct
	be = cu
X:
	e = t + 1
	k = u + bb
	l = v + bc
	n = w + bd
	o = be + x
d:
	bf = an + 1
	if f != bf {
		an = bf
		t = e
		u = k
		v = l
		w = n
		x = o
		goto T
	}
	bg = am + 1
	if bg != f {
		a5 = e
		am = bg
		a6 = k
		a7 = l
		a8 = n
		a9 = o
		goto S
	}
	if 0 < e {
		goto Y
	}
Z:
	bu = h + f
	bv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if bu < bv {
		h = bu
		goto R
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bw = bv
	aE = cE
	goto Q
U:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	ba = 2
	cl = *(*int32)(unsafe.Add(a, uint32(ck+s<<(uint(ba)%32))))
	cm = *(*int32)(unsafe.Add(a, uint32(cl+y<<(uint(ba)%32))))
	z = cm
	goto V
W:
	ao = 255
	bb = z & ao
	bc = int32(uint32(z)>>8) & ao
	bd = int32(uint32(z)>>16) & ao
	be = int32(uint32(z)>>24) & 127
	goto X
Y:
	E = h + a3
	ap = base.I32_div_s(n, e)
	aq = base.I32_div_s(l, e)
	ar = base.I32_div_s(k, e)
	as = base.I32_div_s(o, e)
	bh = 0
	cv = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	if cv == bh {
		goto aa
	}
	aa = aq<<8 + ap<<16 + ar + as<<24
o:
	if h != E {
		goto p
	}
	if g != C {
		goto p
	}
	Fn2115(m, b, h, g, aa)
	a = m.M
ab:
	goto Z
aa:
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < F {
		goto ac
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F + 1
	au = F
ae:
	I = b + au<<2
	*(*int32)(unsafe.Add(a, uint32(I+1040))) = aq
	*(*int32)(unsafe.Add(a, uint32(I+16))) = ap
	*(*int32)(unsafe.Add(a, uint32(I+2064))) = ar
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[34]))) = as
	*(*int32)(unsafe.Add(a, uint32(I+3088))) = 0
	aa = au
	goto o
q:
	aa = bo
	goto o
ac:
	bi = -1
	p = b + 6200
	A = bh
	X = bi
	Y = bi
	G = 260100
af:
	cw = *(*int32)(unsafe.Add(a, uint32(p-3112)))
	if cw != 0 {
		goto ag
	}
	cx = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	if A == cx {
		B = X
		H = Y
		Z = G
		goto f
	}
	cy = *(*int32)(unsafe.Add(a, uint32(p-5160)))
	bj = cy - aq
	cz = *(*int32)(unsafe.Add(a, uint32(p-6184)))
	bk = cz - ap
	cA = *(*int32)(unsafe.Add(a, uint32(p-4136)))
	bl = cA - ar
	cB = *(*int32)(unsafe.Add(a, uint32(p)))
	bm = cB - as
	at = bj*bj + bk*bk + bl*bl + bm*bm
	if G <= at {
		B = X
		H = Y
		Z = G
		goto f
	}
	if at != 0 {
		B = X
		H = A
		Z = at
		goto f
	}
	bo = A
	goto q
ah:
	if B != -1 {
		au = B
		goto ae
	}
	if F == 256 {
		bo = H
		goto q
	}
	goto ad
f:
	bn = A + 1
	if F != bn {
		p = p + 4
		A = bn
		X = B
		Y = H
		G = Z
		goto af
	}
	goto ah
ag:
	B = A
	H = Y
	Z = G
	goto f
p:
	if g < C {
		goto ai
	}
	av = C
aj:
	bp = 0
	if bp < av {
		goto ak
	}
	aw = bp
al:
	if C < g {
		goto am
	}
	ax = C
an:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bq = cC - 1
	if ax < bq {
		goto ao
	}
	ay = bq
ap:
	if ay < aw {
		goto r
	}
	if h < E {
		goto aq
	}
	az = E
ar:
	br = 0
	if br < az {
		goto as
	}
	aA = br
at:
	if E < h {
		goto au
	}
	aB = E
av:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bs = cD - 1
	if aB < bs {
		goto aw
	}
	aC = bs
ax:
	if aC < aA {
		goto r
	}
	ab = aw
ay:
	aD = aA
az:
	Fn2115(m, b, aD, ab, aa)
	a = m.M
	bt = aD + 1
	if aC+1 != bt {
		aD = bt
		goto az
	}
	if ab < ay {
		ab = ab + 1
		goto ay
	}
r:
	goto ab
ai:
	av = g
	goto aj
ak:
	aw = av
	goto al
am:
	ax = g
	goto an
ao:
	ay = ax
	goto ap
aq:
	az = h
	goto ar
as:
	aA = az
	goto at
au:
	aB = h
	goto av
aw:
	aC = aB
	goto ax
M:
	J = c + bz
	K = ac
	d = 0
aA:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	if c < cG {
		q = K
		goto g
	}
	cH = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	if cH < c {
		q = K
		goto g
	}
	cI = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	if d < cI {
		q = K
		goto g
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	if cJ < d {
		q = K
		goto g
	}
	L = d + bz
	ad = 0
	cK = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	if c < cK {
		N = ad
		goto h
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	if cL < c {
		N = ad
		goto h
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	if d < cM {
		N = ad
		goto h
	}
	cN = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	if cN < d {
		N = ad
		goto h
	}
	cO = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	if cO != 0 {
		goto aB
	}
	cS = *(*int32)(unsafe.Add(a, uint32(b)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS+c<<2)))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(cT+d))))
	N = cU
h:
	aF = N
aC:
	if d != L {
		goto s
	}
	if c != J {
		goto s
	}
	Fn2115(m, b, d, c, aF)
	a = m.M
aD:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q = cX
g:
	bH = d + f
	if bH < q {
		K = q
		d = bH
		goto aA
	}
	cY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bI = q
	aP = cY
	goto N
aB:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	bB = 2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP+c<<(uint(bB)%32))))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ+d<<(uint(bB)%32))))
	aF = cR
	goto aC
s:
	if c < J {
		goto aE
	}
	aG = J
aF:
	bC = 0
	if bC < aG {
		goto aG
	}
	aH = bC
aH:
	if J < c {
		goto aI
	}
	aI = J
aJ:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bD = cV - 1
	if aI < bD {
		goto aK
	}
	aJ = bD
aL:
	if aJ < aH {
		goto t
	}
	if d < L {
		goto aM
	}
	aK = L
aN:
	bE = 0
	if bE < aK {
		goto aO
	}
	aL = bE
aP:
	if L < d {
		goto aQ
	}
	aM = L
aR:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bF = cW - 1
	if aM < bF {
		goto aS
	}
	aN = bF
aT:
	if aN < aL {
		goto t
	}
	ae = aH
aU:
	aO = aL
aV:
	Fn2115(m, b, aO, ae, aF)
	a = m.M
	bG = aO + 1
	if aN+1 != bG {
		aO = bG
		goto aV
	}
	if ae < aJ {
		ae = ae + 1
		goto aU
	}
t:
	goto aD
aE:
	aG = c
	goto aF
aG:
	aH = aG
	goto aH
aI:
	aI = c
	goto aJ
aK:
	aJ = aI
	goto aL
aM:
	aK = d
	goto aN
aO:
	aL = aK
	goto aP
aQ:
	aM = d
	goto aR
aS:
	aN = aM
	goto aT
J:
	bL = 3
	goto K
}
func Fn1980(m *base.Module, l0 int32, l1 int32, l2 float32, l3 float32) int32 {
	a := m.M
	var v, bc, bd, b, be, aj, d, bf, i, C, D, bg, ak, E, j, al int32
	var am, bh, k, bi, bj, an, bk, l, F, G, H, bl, ao, I, n, c int32
	var ap, bm, bn, bo, o, aq, J, w, p, K, ar, as, at, au, L, bp int32
	var av, x, y, bq, br, N, O, bs, bt, bu, aw, bv, ax, ay, z, bw int32
	var bx, P, Q, by, bz, bA, az, bB, aA, aB, A, bC, bD, R, S, bE int32
	var bF, bG, aC, aD, aE, e, aF, f, aG, g, aH, bH, q, T, U, bI int32
	var aI, V, r, aJ, W, X, bJ, aK, h, Y, Z, B, aa, bK, bL, aL int32
	var bM, aM, bN, aN, bO, aO, aP, aQ, aR, aS, aT, ab, aU, aV, ac, aW int32
	var aX, bP, ad, aY, aZ, bQ, ae int32
	var af, a0, a1, a2, ag, a3, a4, ah, a5, a6, ai, a7, a8, a9, ba, bb float32
	var s, t, u float32
	v = 0
	if l0 == v {
		ae = v
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = Fn2107(m, bc, bd)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if b == 0 {
		ae = v
		goto e
	}
	aj = 1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = aj
	d = 0
	bf = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	if bf == d {
		goto g
	}
	am = 2130706432
h:
	Fn2129(m, b, d, d, am)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	k = 0
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn2133(m, b, l0, k, k, k, k, bi, bj)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k < an {
		goto i
	}
j:
	Fn2108(m, b)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	ae = aj
e:
	return ae
a:
	return 0
g:
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < i {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 1
	E = i
m:
	j = b + E<<2
	*(*int32)(unsafe.Add(a, uint32(j+1040))) = d
	*(*int32)(unsafe.Add(a, uint32(j+16))) = d
	*(*int32)(unsafe.Add(a, uint32(j+2064))) = d
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[34]))) = 127
	*(*int32)(unsafe.Add(a, uint32(j+3088))) = 0
	al = E
n:
	am = al
	goto h
k:
	C = b + 3088
	D = d
o:
	bg = *(*int32)(unsafe.Add(a, uint32(C)))
	if bg != 0 {
		goto p
	}
	ak = D + 1
	if i != ak {
		C = C + 4
		D = ak
		goto o
	}
	if i == 256 {
		al = -1
		goto n
	}
	goto l
p:
	E = D
	goto m
i:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[32])))
	if bk != 0 {
		goto q
	}
	l = 1343
r:
	F = b + 2064
	G = b + 1040
	H = b + 16
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ao = an
	I = bl
	n = v
s:
	if 0 < I {
		goto t
	}
	ad = ao
	aY = I
u:
	aZ = n + 1
	if aZ < ad {
		ao = ad
		I = aY
		n = aZ
		goto s
	}
	goto j
q:
	l = 1342
	goto r
t:
	c = 0
v:
	ap = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, b, c, n)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	if bn != 0 {
		goto w
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b+6200+ap<<2)))
	o = bo
x:
	aq = 1
	if c <= aq {
		goto y
	}
	J = c
z:
	w = c + 1
	af = float32(0)
	a0 = af
	p = l1
	a1 = af
	a2 = af
	K = -1
A:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if J < ar {
		goto B
	}
	as = ar
C:
	at = K + n
	au = 0
	if au < at {
		goto D
	}
	L = au
E:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	av = bp - 1
	if L < av {
		goto F
	}
	x = av
G:
	y = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, b, as-1, x)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	ag = *(*float32)(unsafe.Add(a, uint32(p)))
	br = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	if br != 0 {
		goto H
	}
	O = y << 2
	bs = *(*int32)(unsafe.Add(a, uint32(F+O)))
	bt = *(*int32)(unsafe.Add(a, uint32(O+H)))
	bu = *(*int32)(unsafe.Add(a, uint32(O+G)))
	a3 = base.F32_convert_i32_s(bt)
	aw = bs
	a4 = base.F32_convert_i32_s(bu)
I:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ax = bv - 1
	if c < ax {
		goto J
	}
	ay = ax
K:
	z = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, b, ay, x)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	ah = *(*float32)(unsafe.Add(a, uint32(p+4)))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	if bx != 0 {
		goto L
	}
	Q = z << 2
	by = *(*int32)(unsafe.Add(a, uint32(F+Q)))
	bz = *(*int32)(unsafe.Add(a, uint32(Q+H)))
	bA = *(*int32)(unsafe.Add(a, uint32(Q+G)))
	a5 = base.F32_convert_i32_s(bz)
	az = by
	a6 = base.F32_convert_i32_s(bA)
M:
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aA = bB - 1
	if w < aA {
		goto N
	}
	aB = aA
O:
	A = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, b, aB, x)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	ai = *(*float32)(unsafe.Add(a, uint32(p+8)))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	if bD != 0 {
		goto P
	}
	S = A << 2
	bE = *(*int32)(unsafe.Add(a, uint32(F+S)))
	bF = *(*int32)(unsafe.Add(a, uint32(S+H)))
	bG = *(*int32)(unsafe.Add(a, uint32(S+G)))
	aC = bE
	a7 = base.F32_convert_i32_s(bF)
	a8 = base.F32_convert_i32_s(bG)
Q:
	a9 = base.F32_add(base.F32_add(base.F32_add(a2, base.F32_mul(ag, a4)), base.F32_mul(ah, a6)), base.F32_mul(ai, a8))
	ba = base.F32_add(base.F32_add(base.F32_add(a0, base.F32_mul(ag, a3)), base.F32_mul(ah, a5)), base.F32_mul(ai, a7))
	bb = base.F32_add(base.F32_add(base.F32_add(a1, base.F32_mul(ag, base.F32_convert_i32_s(aw))), base.F32_mul(ah, base.F32_convert_i32_s(az))), base.F32_mul(ai, base.F32_convert_i32_s(aC)))
	aD = K + 1
	if aD != 2 {
		a0 = ba
		p = p + 12
		a1 = bb
		a2 = a9
		K = aD
		goto A
	}
	s = base.F32_add(l3, base.F32_div(a9, l2))
	t = base.F32_add(l3, base.F32_div(ba, l2))
	if 4278190080 <= uint32(base.I32_reinterpret_f32(t)<<1) {
		goto R
	}
	if base.F32_gt(t, float32(255)) != 0 {
		e = 255
		goto b
	}
	if base.F32_lt(t, float32(0)) != 0 {
		e = 0
		goto b
	}
	e = base.I32_trunc_sat_f32_s(t)
b:
	u = base.F32_add(l3, base.F32_div(bb, l2))
	if base.F32_gt(s, float32(0)) != 0 {
		goto S
	}
	aF = 0
T:
	if 4278190080 <= uint32(base.I32_reinterpret_f32(s)<<1) {
		f = aF
		goto c
	}
	if base.F32_gt(s, float32(255)) != 0 {
		f = 255
		goto c
	}
	if base.F32_lt(s, float32(0)) != 0 {
		f = 0
		goto c
	}
	f = base.I32_trunc_sat_f32_s(s)
c:
	if base.F32_gt(u, float32(0)) != 0 {
		goto U
	}
	aG = 0
V:
	if 4278190080 <= uint32(base.I32_reinterpret_f32(u)<<1) {
		g = aG
		goto d
	}
	if base.F32_gt(u, float32(255)) != 0 {
		g = 255
		goto d
	}
	if base.F32_lt(u, float32(0)) != 0 {
		g = 0
		goto d
	}
	g = base.I32_trunc_sat_f32_s(u)
d:
	aH = 0
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[32])))
	if bH == aH {
		goto W
	}
	W = f<<8 + e<<16 + g + o<<24
X:
	if W == -1 {
		goto Y
	}
	aW = W
Z:
	Fn2115(m, l0, c, n, aW)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if w < aX {
		c = w
		goto v
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ad = bP
	aY = aX
	goto u
w:
	o = int32(uint32(ap)>>24) & 127
	goto x
y:
	J = aq
	goto z
B:
	as = J
	goto C
D:
	L = at
	goto E
F:
	x = L
	goto G
H:
	N = 255
	a3 = base.F32_convert_i32_u(int32(uint32(y)>>16) & N)
	aw = y & N
	a4 = base.F32_convert_i32_u(int32(uint32(y)>>8) & N)
	goto I
J:
	ay = c
	goto K
L:
	P = 255
	a5 = base.F32_convert_i32_u(int32(uint32(z)>>16) & P)
	az = z & P
	a6 = base.F32_convert_i32_u(int32(uint32(z)>>8) & P)
	goto M
N:
	aB = w
	goto O
P:
	R = 255
	aC = A & R
	a7 = base.F32_convert_i32_u(int32(uint32(A)>>16) & R)
	a8 = base.F32_convert_i32_u(int32(uint32(A)>>8) & R)
	goto Q
R:
	if base.F32_gt(t, float32(0)) != 0 {
		goto aa
	}
	aE = 0
ab:
	e = aE
	goto b
aa:
	aE = 255
	goto ab
S:
	aF = 255
	goto T
U:
	aG = 255
	goto V
W:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 0 < q {
		goto ac
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = q + 1
	V = q
ae:
	r = l0 + V<<2
	*(*int32)(unsafe.Add(a, uint32(r+1040))) = f
	*(*int32)(unsafe.Add(a, uint32(r+16))) = e
	*(*int32)(unsafe.Add(a, uint32(r+2064))) = g
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[34]))) = o
	*(*int32)(unsafe.Add(a, uint32(r+3088))) = 0
	aJ = V
af:
	W = aJ
	goto X
ac:
	T = l0 + 3088
	U = aH
ag:
	bI = *(*int32)(unsafe.Add(a, uint32(T)))
	if bI != 0 {
		goto ah
	}
	aI = U + 1
	if q != aI {
		T = T + 4
		U = aI
		goto ag
	}
	if q == 256 {
		aJ = -1
		goto af
	}
	goto ad
ah:
	V = U
	goto ae
Y:
	X = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[32])))
	if bJ == X {
		goto ai
	}
	ac = f<<8 + e<<16 + g + o<<24
f:
	aW = ac
	goto Z
aj:
	h = l0 + 6200
	Y = 1
	Z = -1
	B = X
	aa = X
ak:
	bK = *(*int32)(unsafe.Add(a, uint32(h-3112)))
	if bK == 0 {
		goto al
	}
	aT = Y
	ab = Z
	aU = B
am:
	aV = aa + 1
	if aK != aV {
		h = h + 4
		Y = aT
		Z = ab
		B = aU
		aa = aV
		goto ak
	}
	ac = ab
	goto f
ai:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 0 < aK {
		goto aj
	}
	ac = -1
	goto f
al:
	bL = *(*int32)(unsafe.Add(a, uint32(h-5160)))
	aL = bL - f
	bM = *(*int32)(unsafe.Add(a, uint32(h-6184)))
	aM = bM - e
	bN = *(*int32)(unsafe.Add(a, uint32(h-4136)))
	aN = bN - g
	bO = *(*int32)(unsafe.Add(a, uint32(h)))
	aO = bO - o
	aP = aL*aL + aM*aM + aN*aN + aO*aO
	aQ = Y | base.B2i32(aP < B)
	if aQ != 0 {
		goto an
	}
	aR = B
ao:
	if aQ != 0 {
		goto ap
	}
	aS = Z
aq:
	aT = 0
	ab = aS
	aU = aR
	goto am
an:
	aR = aP
	goto ao
ap:
	aS = aa
	goto aq
}
func Fn2360(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var ai, b, c, x, aj, ak, al, am, r, Q, y, d, f, an, ao, R int32
	var ap, z, S, A, B, aq, T, ar, h, as, s, U, at, au, av, aw int32
	var C, ax, ay, az, aA, D, aB, aC, E, F, G, aD, V, H, I, W int32
	var X, aE, Y, J, K, e, g, Z, aF, aa, aG, aH, ab, ac, L, o int32
	var aI, i, aJ, t, ad, aK, aL, aM, aN, N, aO, aP, aQ, aR, O, aS int32
	var aT, aU, P, u, v, aV, j, p, ae, k, aW, w, af, aX, aY, aZ int32
	var ag, l, n, a0, a1, a2, q, a3, ah int32
	ai = m.G0
	b = ai - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	if l3 != 0 {
		goto m
	}
	c = 64
n:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	if l3 != 0 {
		goto o
	}
	x = 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	if l6 != 0 {
		goto q
	}
	al = Fn9485(m, c)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	r = al
r:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if Q == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Q
	y = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	d = r
	f = c
t:
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	ao = Fn27811(m, an, b+20, b+8, b+24, b+16)
	a = m.M
	if ao != -1 {
		F = d
		G = f
		goto c
	}
	R = 8869337
	ap = *(*int32)(unsafe.Add(a, _consts[37]))
	switch ap - 1 {
	case 0:
		goto u
	default:
		ag = d
	case 24:
		l = d
		n = R
		goto b
	case 27:
		goto v
	}
w:
	l = ag
	n = 8589515
b:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(b))) = a0
	Fn8924(m, 0, 2, n, b)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	q = l
d:
	if l6 != 0 {
		goto x
	}
	Fn9438(m, q)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
y:
	ah = -1
z:
	m.G0 = b + 32
	return ah
m:
	c = l4
	goto n
o:
	x = l4
	goto p
q:
	aj = Fn9436(m, c)
	a = m.M
	ak = m.ExcPending
	if ak == 0 {
		r = aj
		goto r
	}
a:
	return 0
f:
	if Y == 0 {
		j = J
		p = K
		goto e
	}
	e = J
	g = K
A:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aF == 0 {
		goto B
	}
	aH = Fn27811(m, Z, b+28, b+12, b+24, b+16)
	a = m.M
	ab = aH
C:
	if ab == -1 {
		goto D
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aU == 0 {
		j = e
		p = g
		goto e
	}
	u = e
	v = g
g:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aV != 0 {
		e = u
		g = v
		goto A
	}
	j = u
	p = v
e:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if uint32(ae) < uint32(p) {
		goto E
	}
	if l6 != 0 {
		goto F
	}
	Fn9438(m, j)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
h:
	aY = *(*int32)(unsafe.Add(a, uint32(l5)))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l5))) = aY + (l4 - aZ)
	ah = 0
	goto z
s:
	Y = x
	J = r
	K = c
	goto f
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = 0
	aE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Y = aE
	J = W
	K = X
	goto f
i:
	goto G
j:
	if V != 0 {
		d = H
		f = I
		goto t
	}
	W = H
	X = I
	goto i
c:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	V = aD
	H = F
	I = G
	goto j
u:
	if f < 0 {
		goto H
	}
	C = f << 1
	if l6 != 0 {
		goto I
	}
	az = Fn9486(m, d, C)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	D = az
J:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aB + f
	aC = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = D + (aC - d)
	F = D
	G = C
	goto c
v:
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if z == 0 {
		l = d
		n = R
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if S == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		W = d
		X = f
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if !(127 < uint32(A)) {
		B = 1
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = z + B
		aq = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
		*(*int32)(unsafe.Add(a, uint32(l0)+152)) = A + B
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
		*(*uint8)(unsafe.Add(a, uint32(A+y))) = uint8(aq)
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = S - B
		T = *(*int32)(unsafe.Add(a, uint32(l0)+152))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = T
		V = T
		H = d
		I = f
		goto j
	}
	l = d
	n = 8609351
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = E
	F = E
	G = c
	goto c
H:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+16))
	h = Fn9144(m, l1, d, f-ar, 1, l6)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if h == 0 {
		q = d
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if h != s {
		goto K
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	if l6 != 0 {
		goto M
	}
	av = Fn9485(m, c)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	E = av
	goto k
K:
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = s
	if s != 0 {
		goto N
	}
	U = l2
O:
	*(*int32)(unsafe.Add(a, uint32(U))) = h
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = h
	goto L
N:
	U = s
	goto O
M:
	at = Fn9436(m, c)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	E = at
	goto k
I:
	ax = Fn9492(m, d, C)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	D = ax
	goto J
l:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = P
	u = P
	v = c
	goto g
P:
	l = e
	n = 8869337
	goto b
B:
	aa = 0
	aG = Fn27811(m, Z, aa, aa, b+24, b+16)
	a = m.M
	ab = aG
	goto C
D:
	ac = *(*int32)(unsafe.Add(a, _consts[37]))
	if ac != 1 {
		goto Q
	}
	if g < 0 {
		goto R
	}
	N = g << 1
	if l6 != 0 {
		goto S
	}
	aQ = Fn9486(m, e, N)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	O = aQ
T:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aS + g
	aT = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = O + (aT - e)
	u = O
	v = N
	goto g
Q:
	switch ac - 25 {
	case 0:
		goto P
	default:
		ag = e
		goto w
	case 3:
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if L == 0 {
		goto U
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 128 < uint32(o) {
		goto V
	}
	if o != 0 {
		goto W
	}
X:
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o + L
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	j = e
	p = g
	goto e
U:
	l = e
	n = 8538787
	goto b
V:
	l = e
	n = 8609351
	goto b
W:
	base.MemoryCopy(m, l0+24, L, o)
	goto X
R:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+16))
	i = Fn9144(m, l1, e, g-aI, 1, l6)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if i == 0 {
		q = e
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if i != t {
		goto Y
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	if l6 != 0 {
		goto aa
	}
	aM = Fn9485(m, c)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	P = aM
	goto l
Y:
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = t
	if t != 0 {
		goto ab
	}
	ad = l2
ac:
	*(*int32)(unsafe.Add(a, uint32(ad))) = i
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = i
	goto Z
ab:
	ad = t
	goto ac
aa:
	aK = Fn9436(m, c)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	P = aK
	goto l
S:
	aO = Fn9492(m, e, N)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	O = aO
	goto T
E:
	k = Fn9144(m, l1, j, p-ae, 1, l6)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if k == 0 {
		q = j
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if k != w {
		goto ad
	}
ae:
	goto h
ad:
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = w
	if w != 0 {
		goto af
	}
	af = l2
ag:
	*(*int32)(unsafe.Add(a, uint32(af))) = k
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = k
	goto ae
af:
	af = w
	goto ag
F:
	Fn27978(m, j)
	a = m.M
	goto h
x:
	Fn27978(m, q)
	a = m.M
	goto y
}
func Fn2409(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, aU, o, aa, p, y, b, ab, aV, ac, aW, aX, aY, q, aZ, z int32
	var ad, ae, a0, af, ag, ah, ai, a1, h, i, A, B, aj, ak, C, a2 int32
	var al, am, D, a3, an, ao, ap, aq, a4, ar, r, d, as, a5, at, a6 int32
	var a7, a8, s, a9, E, au, av, aw, ba, l, F, G, c, ax, bb, ay int32
	var bc, bd, be, t, bf, H, I, J, bg, K, L, az, N, aA, u, O int32
	var P, aB, aC, aD, Q, aE, f, R, v, aF, bh, aG, aH, aI, S, bi int32
	var k, T, U, aJ, bj, bk, aK, j, V, W, X, bl, aL, aM, aN, aO int32
	var bm, bn, aP, aQ, Y, e, aR, bo, aS, bp, bq, br, w, bs, Z, aT int32
	var g int32
	var bt, x float64
	n = 0
	aU = m.G0
	o = aU - 16
	m.G0 = o
	if l1 == n {
		g = n
		goto a
	}
	aa = 0
	*(*int32)(unsafe.Add(a, _consts[37])) = aa
	if l0 == aa {
		goto g
	}
	p = l0
v:
	y = p + 2
	b = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	ab = 1
	if uint32(b) <= 55295 {
		goto w
	}
	if uint32(b) <= 65535 {
		goto x
	}
	if 1114111 < uint32(b) {
		q = 4756
		goto c
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[38]))))
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&126+aX<<1)+uint32(_consts[39]))))
	q = b&31 + aY<<2
c:
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[39]))))
	if ab<<(uint(aZ)%32)&28672 != 0 {
		z = ab
		goto h
	}
	if 159 < b {
		z = 0
		goto h
	}
	z = base.B2i32(b&-4 == 28) | base.B2i32(b == 133) | base.B2i32(uint32(b-9) < 5)
h:
	if z != 0 {
		p = y
		goto v
	}
	if b == 45 {
		ae = -2147483648
		goto i
	}
	ad = 2147483647
	if b == 43 {
		ae = ad
		goto i
	}
	af = y
	ag = ad
	ah = b
y:
	ai = ah - 48
	if uint32(ai&65535) <= 9 {
		goto z
	}
	ap = l0
	aq = n
A:
	a4 = *(*int32)(unsafe.Add(a, _consts[37]))
	if a4 == 68 {
		goto b
	}
	ar = ap - 2
B:
	r = ar + 2
	d = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	as = 1
	if uint32(d) <= 55295 {
		goto C
	}
	if uint32(d) <= 65535 {
		goto D
	}
	if 1114111 < uint32(d) {
		s = 4756
		goto d
	}
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>10)&4194302)+uint32(_consts[38]))))
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&126+a7<<1)+uint32(_consts[39]))))
	s = d&31 + a8<<2
d:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[39]))))
	if as<<(uint(a9)%32)&28672 != 0 {
		E = as
		goto j
	}
	if 159 < d {
		E = 0
		goto j
	}
	E = base.B2i32(d&-4 == 28) | base.B2i32(d == 133) | base.B2i32(uint32(d-9) < 5)
j:
	if E != 0 {
		ar = r
		goto B
	}
	if l0+l1<<1 == r {
		goto E
	}
	if l0 != r {
		goto b
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if uint32(av-45) < 2 {
		goto b
	}
	if av == 0 {
		goto b
	}
	g = 0
a:
	m.G0 = o + 16
	return g
b:
	aw = o + 12
	ba = m.G0
	l = ba + -64
	m.G0 = l
	F = 0
F:
	G = F + 2
	c = int32(*(*uint16)(unsafe.Add(a, uint32(l0+F))))
	ax = 1
	if uint32(c) <= 55295 {
		goto G
	}
	if uint32(c) <= 65535 {
		goto H
	}
	if 1114111 < uint32(c) {
		t = 4756
		goto e
	}
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[38]))))
	be = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&126+bd<<1)+uint32(_consts[39]))))
	t = c&31 + be<<2
e:
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[39]))))
	if ax<<(uint(bf)%32)&28672 != 0 {
		H = ax
		goto k
	}
	if 159 < c {
		H = 0
		goto k
	}
	H = base.B2i32(c&-4 == 28) | base.B2i32(c == 133) | base.B2i32(uint32(c-9) < 5)
k:
	if H != 0 {
		F = G
		goto F
	}
	I = l0 + G
	J = I - 2
	switch c - 43 {
	case 0, 2:
		goto I
	default:
	}
	K = J
	L = c
J:
	if 9 < uint32((L-48)&65535) {
		goto K
	}
	az = K
L:
	N = az + 2
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	if uint32((aA-48)&65535) < 10 {
		az = N
		goto L
	}
	u = N
	O = aA
	P = 1
M:
	if O&65535 != 46 {
		goto N
	}
	aB = u + 2
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(u)+2)))
	if 9 < uint32((aC-48)&65535) {
		f = aB
		R = aC
		v = P
		goto l
	}
	aD = aB
O:
	Q = aD + 2
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	if uint32((aE-48)&65535) < 10 {
		aD = Q
		goto O
	}
	f = Q
	R = aE
	v = 1
l:
	if R&65503 != 69 {
		goto m
	}
	if v == 0 {
		goto m
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	switch aF - 43 {
	case 0, 2:
		goto P
	default:
		aG = f + 2
		aH = aF
	}
Q:
	if 9 < uint32((aH-48)&65535) {
		k = f
		goto n
	}
	aI = aG
R:
	S = aI + 2
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	if uint32((bi-48)&65535) < 10 {
		aI = S
		goto R
	}
	k = S
n:
	T = 1
	U = (k - l0 - G + 2) >> (uint(T) % 32)
	if uint32(U) < 64 {
		j = l
		V = T
		goto o
	}
	aJ = U + 1
	if 32769 <= uint32(aJ) {
		goto S
	}
	aK = l - (U+16)&-16
	m.G0 = aK
	j = aK
	V = T
o:
	if uint32(J) < uint32(k) {
		goto T
	}
	aN = j
U:
	aO = 0
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(aO)
	bt = Fn11780(m, j, aO)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto p
	}
	if base.B2i32(j == l)|V == 0 {
		goto V
	}
W:
	*(*int32)(unsafe.Add(a, uint32(aw))) = k
	x = bt
X:
	m.G0 = l - -64
	aP = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if base.B2i32(aP == l0)&base.F64_eq(x, float64(0)) != 0 {
		goto q
	}
	aQ = aP - 2
Y:
	Y = aQ + 2
	e = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	aR = 1
	if uint32(e) <= 55295 {
		goto Z
	}
	if uint32(e) <= 65535 {
		goto aa
	}
	if 1114111 < uint32(e) {
		w = 4756
		goto f
	}
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>10)&4194302)+uint32(_consts[38]))))
	br = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>4)&126+bq<<1)+uint32(_consts[39]))))
	w = e&31 + br<<2
f:
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[39]))))
	if aR<<(uint(bs)%32)&28672 != 0 {
		Z = aR
		goto r
	}
	if 159 < e {
		Z = 0
		goto r
	}
	Z = base.B2i32(e&-4 == 28) | base.B2i32(e == 133) | base.B2i32(uint32(e-9) < 5)
r:
	if Z != 0 {
		aQ = Y
		goto Y
	}
	if Y != l0+l1<<1 {
		goto q
	}
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(x)<<1) {
		goto ab
	}
	aT = 5
	if l3 == 0 {
		g = aT
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(l3))) = x
	g = aT
	goto a
g:
	*(*int32)(unsafe.Add(a, _consts[37])) = 68
	goto b
w:
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454)+uint32(_consts[39]))))
	q = b&31 + aV<<2
	goto c
x:
	if uint32(b) < 56320 {
		goto ac
	}
	ac = 0
ad:
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454+ac)+uint32(_consts[39]))))
	q = b&31 + aW<<2
	goto c
ac:
	ac = 640
	goto ad
i:
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	af = p + 4
	ag = ae
	ah = a0
	goto y
z:
	a1 = base.I32_rem_u_s(ag, int32(10))
	h = 0
	i = af
	A = n
	B = ai
s:
	if A&1 != 0 {
		goto ae
	}
	if 214748364 < uint32(h) {
		goto af
	}
	aj = B & 65535
	ak = 214748364
	if h != ak {
		goto t
	}
	if uint32(aj) <= uint32(a1) {
		goto t
	}
	C = ak
u:
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	al = a2 - 48
	if 9 < uint32(al&65535) {
		goto g
	}
	h = C
	i = i + 2
	A = 1
	B = al
	goto s
ag:
	if b == 45 {
		goto ah
	}
	ao = D
ai:
	ap = i
	aq = ao
	goto A
t:
	am = 10
	D = h*am + aj
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	an = a3 - 48
	if uint32(an&65535) < uint32(am) {
		goto aj
	}
	goto ag
ae:
	C = h
	goto u
af:
	C = h
	goto u
aj:
	h = D
	i = i + 2
	A = 0
	B = an
	goto s
ah:
	ao = 0 - D
	goto ai
C:
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&268435454)+uint32(_consts[39]))))
	s = d&31 + a5<<2
	goto d
D:
	if uint32(d) < 56320 {
		goto ak
	}
	at = 0
al:
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&268435454+at)+uint32(_consts[39]))))
	s = d&31 + a6<<2
	goto d
ak:
	at = 640
	goto al
E:
	au = 4
	if l2 == 0 {
		g = au
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aq
	g = au
	goto a
G:
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[39]))))
	t = c&31 + bb<<2
	goto e
H:
	if uint32(c) < 56320 {
		goto am
	}
	ay = 0
an:
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454+ay)+uint32(_consts[39]))))
	t = c&31 + bc<<2
	goto e
am:
	ay = 640
	goto an
I:
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	K = I
	L = bg
	goto J
K:
	u = K
	O = L
	P = 0
	goto M
N:
	f = u
	R = O
	v = P
	goto l
ao:
	*(*int32)(unsafe.Add(a, uint32(aw))) = l0
	x = float64(0)
	goto X
m:
	if v == 0 {
		goto ao
	}
	k = f
	goto n
P:
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	aG = f + 4
	aH = bh
	goto Q
S:
	bj = Fn9485(m, aJ)
	a = m.M
	bk = m.ExcPending
	if bk == 0 {
		j = bj
		V = 0
		goto o
	}
p:
	return 0
T:
	W = j
	X = J
ap:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(bl)
	aL = W + 1
	aM = X + 2
	if uint32(aM) < uint32(k) {
		W = aL
		X = aM
		goto ap
	}
	aN = aL
	goto U
V:
	Fn9438(m, j)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto p
	}
	goto W
q:
	g = 0
	goto a
Z:
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>4)&268435454)+uint32(_consts[39]))))
	w = e&31 + bo<<2
	goto f
aa:
	if uint32(e) < 56320 {
		goto aq
	}
	aS = 0
ar:
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>4)&268435454+aS)+uint32(_consts[39]))))
	w = e&31 + bp<<2
	goto f
aq:
	aS = 640
	goto ar
ab:
	g = 0
	goto a
}
func Fn2417(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, aA, b, aB, aC, aD, aE, I, aF, aG, aH, q, v, aI, w, aJ int32
	var aK, aL, J, aM, aN, j, r, K, L, N, O, x, P, aO, d, aP int32
	var aQ, aR, Q, aS, R, aT, e, k, s, l, i, f, S, T, U, V int32
	var aU, aV, W, aW, aX, aY, X, aZ, a0, a1, Y, y, Z, z, aa, a2 int32
	var A, t, a3, ab, B, C, ac, ad, a4, a5, a6, a7, a8, a9, ae, af int32
	var ag, ah, ai, aj, g, ak, c, al, am, an, ao, h, ap, ba, aq, bb int32
	var ar, bc, as, bd, D, at, u, au, be, av, n, E, F, bf, o, bg int32
	var bh, bi, bj, bk, bl, bm, bn, G, aw, H, bo, ax, bp, bq, br, bs int32
	var bt, ay, az, bu, bv, bw, bx int32
	_ = bs
	p = 0
	aA = m.G0
	b = aA - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	Fn2371(m, p)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	aE = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 44
	if aD == 8 {
		goto e
	}
	I = 0
f:
	aF = Fn9561(m, aC, I, 9004321, b)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == -1 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = *(*int32)(unsafe.Add(a, uint32(aH)))
	v = q - 16
	Fn2371(m, v)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	w = q - 8
	aJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if aJ == 0 {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+44))
	j = *(*int32)(unsafe.Add(a, uint32(aN)))
	if j != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = b + 48
	return
a:
	return
e:
	I = l0 + 16
	goto f
g:
	aK = *(*int32)(unsafe.Add(a, uint32(q-12)))
	*(*int32)(unsafe.Add(a, _consts[41])) = aK
	Fn2379(m, v, 8894106)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	J = 0
	Fn11869(m, J, 8894106, J)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto b
j:
	K = 0
	L = 4096
	N = r << 5
	if uint32(N) <= uint32(L) {
		goto k
	}
	O = N
l:
	if 32768 < uint32(r) {
		goto m
	}
	x = O
n:
	P = Fn9493(m, x, 1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	d = Fn9493(m, r, 8)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = Fn9488(m, 1024, 2, 0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aQ
	Q = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if Q == 0 {
		n = K
		E = P
		F = 1
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(j)+8))
	R = q - 12
	aT = *(*int32)(unsafe.Add(a, uint32(j)+16))
	e = 0
	k = aT
	s = K
	l = 1024
	i = P
	f = x
	S = Q
o:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(k+8))))
	if T != 0 {
		goto p
	}
	aj = e
	g = s
	ak = l
	c = i
	al = f
q:
	am = S - 1
	if am != 0 {
		e = aj
		k = k + (aS<<1&8 ^ 24)
		s = g
		l = ak
		i = c
		f = al
		S = am
		goto o
	}
	if g == 0 {
		goto r
	}
	an = g & 3
	ao = 0
	if 4 <= uint32(g) {
		goto s
	}
	at = ao
t:
	u = d + at<<3
	au = an
u:
	be = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = c + be
	av = au - 1
	if av != 0 {
		u = u + 8
		au = av
		goto u
	}
v:
	n = g
	E = c
	F = 0
c:
	Fn11744(m, d, n, 8, 1809, 1810)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bg = *(*int32)(unsafe.Add(a, uint32(o)))
	bh = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bg
	bj = Fn11256(m, n)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bj
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 775
	bl = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	Fn11262(m, bm)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if F == 0 {
		goto w
	}
x:
	az = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if az != 0 {
		goto y
	}
d:
	Fn11796(m, b+24)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	Fn9438(m, d)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	Fn9438(m, E)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
h:
	r = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if r != 0 {
		goto j
	}
	goto i
k:
	O = L
	goto l
m:
	x = 1048576
	goto n
p:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	if T == 6 {
		goto z
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	y = 0
	*(*uint16)(unsafe.Add(a, uint32(Y))) = uint16(y)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	Z = Y
	z = y
A:
	aa = z + 1
	a2 = *(*int32)(unsafe.Add(a, uint32(w)))
	A = f - e
	t = Fn24925(m, a2, Z, z, e+i, A)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if uint32(A) < uint32(t) {
		goto B
	}
	ae = t
	af = i
	ag = f
C:
	if aa < l {
		goto D
	}
	ah = aa
E:
	ai = d + s<<3
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(ai))) = e
	aj = e + ae
	g = s + 1
	ak = ah
	c = af
	al = ag
	goto q
z:
	U = 16
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	aU = *(*int32)(unsafe.Add(a, uint32(V)+12))
	Fn2363(m, b+20, b+U, V+U, aU, R)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(R)))
	if W <= 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = W
	Fn2379(m, v, 8922969)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if X != 0 {
		goto G
	}
H:
	Fn9438(m, d)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Fn9438(m, i)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
F:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Z = aW
	z = aX
	goto A
G:
	Fn9438(m, X)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto H
B:
	ab = 1048576
	if uint32(ab) <= uint32(f) {
		goto I
	}
	B = f
J:
	if uint32(t) < uint32(B) {
		goto K
	}
	C = t
L:
	ac = C + f
	ad = Fn9486(m, i, ac)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(w)))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a8 = Fn24925(m, a5, a6, a7, e+ad, C+A)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ae = a8
	af = ad
	ag = ac
	goto C
I:
	B = ab
	goto J
K:
	C = B
	goto L
D:
	ah = l
	goto E
r:
	n = 0
	E = c
	F = 1
	goto c
s:
	h = d
	ap = ao
M:
	ba = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c + ba
	aq = h + 8
	bb = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = c + bb
	ar = h + 16
	bc = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = c + bc
	as = h + 24
	bd = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = c + bd
	D = ap + 4
	if g&-4 != D {
		h = h + 32
		ap = D
		goto M
	}
	if an == 0 {
		goto v
	}
	at = D
	goto t
w:
	G = d + 4
	aw = n
N:
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(H)+9)))
	if bo != 0 {
		goto O
	}
P:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = Fn11300(m, br, H)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	ay = aw - 1
	if ay != 0 {
		G = G + 8
		aw = ay
		goto N
	}
	goto x
O:
	ax = *(*int32)(unsafe.Add(a, uint32(H)))
	bp = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = bp + 1
	goto P
y:
	Fn9438(m, az)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn2579(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, aF, c, aG, P, aH, Q, aI, v, aJ, aK, R, S, aL, T, U int32
	var V, W, aM, w, aN, aO, aP, aQ, aR, aS, X, e, aT, x, f, Y int32
	var Z, j, aU, y, aV, aa, k, l, ab, aW, z, n, A, ac, ad, ae int32
	var g, aX, af, aY, B, C, ag, ah, D, ai, E, aj, ak, al, am, an int32
	var h, aZ, a0, b, i, a1, a2, a3, F, a4, a5, G, ao, ap, a6, aq int32
	var a7, o, a8, p, a9, ba, ar, as, bb, at, au, bc, av, aw, bd, be int32
	var bf, bg, bh, H, I, bi, ax, q, J, ay, bj, r, bk, K, s, L int32
	var az, aA, aB, t, bl, aC, bm, d, bn, bo, bp, bq, br, bs, bt, bu int32
	var bv, bw, bx, by, bz, bA, bB, bC, bD, bE, aD, N, bF, O, bG, aE int32
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP int32
	var bQ int64
	_, _, _, _, _, _, _, _ = be, bg, bm, bo, bq, bA, bM, bO
	u = 0
	aF = m.G0
	c = aF - 144
	m.G0 = c
	Fn2371(m, u)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	P = 1
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aH != P {
		goto g
	}
	v = l0 + 48
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aJ == 6 {
		goto h
	}
	R = 1
	S = Fn9542(m, v, R)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if S != 0 {
		w = S
		goto c
	}
	T = v
	U = R
	V = 9
	W = 4
i:
	Fn9525(m, V, U, 0, W, T)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
j:
	m.G0 = c + 144
	return
a:
	return
c:
	aN = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = 0
	aO = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+80)) = uint16(aO)
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 24307284
	aP = Fn2390(m, c+76, w+16, aN, c+140)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == -1 {
		goto k
	}
	X = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(X)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 24307284
	e = c + 76
	aT = m.G0
	x = aT - 16
	m.G0 = x
	f = c + 12
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if Y&1 != 0 {
		goto l
	}
	Z = Y & 30
m:
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(Z)
	j = c + 140
	aU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 0 < aU {
		goto d
	}
	y = 0
	aV = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aa = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if aa < y {
		goto n
	}
	k = aa >> 5
o:
	l = 11
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if ab&1 != 0 {
		h = 255
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	z = base.I32_extend16_s(ab)
	if z < 0 {
		goto p
	}
	n = z >> 5
q:
	if y < n {
		goto r
	}
	A = n
s:
	ac = n - A
	if k < ac {
		goto t
	}
	ad = ac
u:
	ae = 0
	if ae <= k {
		goto v
	}
	g = ae
w:
	aX = *(*int32)(unsafe.Add(a, uint32(e)+16))
	af = 23938544
	aY = base.B2i32(g < l)
	B = base.B2i32(l < g) - aY
	if g < l {
		goto x
	}
	C = l
y:
	if C <= 0 {
		h = B
		goto b
	}
	if z&2 != 0 {
		goto z
	}
	ag = aX
A:
	ah = A<<1 + ag
	if ah == af {
		h = B
		goto b
	}
	D = ah
	ai = C + 1
	E = af
B:
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	if aj == ak {
		goto C
	}
	h = int32(uint32(aj-ak)>>15) | 1
b:
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 23938544
	if base.I32_extend8_s(h) == 0 {
		goto D
	}
	a0 = m.G0
	b = a0 - 352
	m.G0 = b
	i = Fn25321(m, e, j)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if i != 0 {
		goto E
	}
F:
	Fn26629(m, f)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
G:
	m.G0 = b + 352
d:
	m.G0 = x + 16
	bC = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, _consts[41])) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if 0 < bD {
		goto H
	}
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	N = base.I32_extend16_s(aD)
	if aD&17 != 0 {
		O = 0
		goto e
	}
	if N&2 != 0 {
		O = c + 18
		goto e
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)+28))
	O = bF
e:
	bG = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if N < 0 {
		goto I
	}
	aE = N >> 5
J:
	bH = Fn2365(m, O, aE, c+140)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, _consts[41])) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if 0 < bK {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = bH
f:
	bM = Fn26647(m, c+12)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
L:
	bO = Fn26647(m, c+76)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto j
g:
	Q = 1
	Fn9524(m, Q, Q)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	T = u
	U = u
	V = P
	W = 0
	goto i
h:
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	w = aK
	goto c
k:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+140))
	Fn2376(m, aR, 9173265)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto L
l:
	Z = X
	goto m
n:
	k = aV
	goto o
p:
	n = aW
	goto q
r:
	A = y
	goto s
t:
	ad = k
	goto u
v:
	g = ad
	goto w
x:
	C = g
	goto y
z:
	ag = c + 82
	goto A
C:
	al = 2
	am = 1
	an = ai - am
	if am < an {
		D = D + al
		ai = an
		E = E + al
		goto B
	}
	h = B
	goto b
D:
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	Fn26629(m, f)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto d
M:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = F
	a4 = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+288)) = uint16(a4)
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 24307284
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if a5 != 0 {
		goto N
	}
	aq = F
O:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = i
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bQ
	Fn26687(m, b+284, b+8)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	o = Fn26706(m, b+144, 9215187)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	p = Fn26706(m, b+32, 9158226)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+292))
	ar = int32(*(*int16)(unsafe.Add(a, uint32(b)+288)))
	if ar < 0 {
		goto P
	}
	as = ar >> 5
Q:
	bb = *(*int32)(unsafe.Add(a, uint32(o)+8))
	at = int32(*(*int16)(unsafe.Add(a, uint32(o)+4)))
	if at < 0 {
		goto R
	}
	au = at >> 5
S:
	bc = *(*int32)(unsafe.Add(a, uint32(p)+8))
	av = int32(*(*int16)(unsafe.Add(a, uint32(p)+4)))
	if av < 0 {
		goto T
	}
	aw = av >> 5
U:
	Fn26678(m, b+284, as, o, au, p, aw)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = Fn26647(m, p)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = Fn26647(m, o)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	H = b + 284
	I = 0
	bi = *(*int32)(unsafe.Add(a, uint32(b)+292))
	ax = int32(*(*int16)(unsafe.Add(a, uint32(b)+288)))
	if ax < I {
		goto V
	}
	q = ax >> 5
W:
	J = b + 144
	ay = 129
	bj = m.G0
	r = bj - 16
	m.G0 = r
	if J == 0 {
		goto X
	}
	bk = *(*int32)(unsafe.Add(a, uint32(H)+8))
	K = int32(*(*int16)(unsafe.Add(a, uint32(H)+4)))
	if K < 0 {
		goto Y
	}
	s = K >> 5
Z:
	if I < s {
		goto aa
	}
	L = s
ab:
	az = s - L
	if q < az {
		goto ac
	}
	aA = az
ad:
	aB = 0
	if aB <= q {
		goto ae
	}
	t = aB
af:
	if t <= ay {
		goto ag
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 0
	bm = Fn26907(m, J, ay, t, r+12)
	a = m.M
X:
	m.G0 = r + 16
	d = b + 32
	base.MemoryFill(m, d, int32(0), int32(112))
	Fn26806(m, d, 23947936, b+348)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = Fn26792(m, d, 23947975, d, b+348)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = Fn26792(m, d, 23947956, d, b+348)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	bs = Fn26794(m, d, b+144, b+28, b+348)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if bu <= 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	Fn26639(m, f, 1, b+20, -1)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b))) = by
aj:
	Fn26767(m, d)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = Fn26647(m, b+284)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto G
E:
	a2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a2 <= 0 {
		goto M
	}
	goto F
N:
	G = i + 2
	ao = F
ak:
	ap = ao + 1
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	if a6 != 0 {
		G = G + 2
		ao = ap
		goto ak
	}
	aq = ap
	goto O
P:
	as = ba
	goto Q
R:
	au = bb
	goto S
T:
	aw = bc
	goto U
V:
	q = bi
	goto W
Y:
	s = bk
	goto Z
aa:
	L = I
	goto ab
ac:
	aA = q
	goto ad
ae:
	t = aA
	goto af
ag:
	bl = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if K&2 != 0 {
		goto al
	}
	aC = bl
am:
	Fn26399(m, L<<1+aC, J, t)
	a = m.M
	goto ah
al:
	aC = b + 290
	goto am
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bs
	Fn26639(m, f, 1, b+24, -1)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bw
	goto aj
H:
	Fn2372(m, 0, 9121289)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto f
I:
	aE = bG
	goto J
K:
	Fn2372(m, 0, 9173265)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto f
}
func Fn3431(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var an, ao, b, ap, o, e, p, i, j, x, Q, q, aq, R, ar, y int32
	var S, k, z, T, r, as, U, at, A, V, W, s, X, B, au, Y int32
	var Z, aa, C, ab, l, D, ac, t, av, ad, aw, E, ae, f, ax, g int32
	var ay, az, af, aA, aB, aC, F, aD, aE, aF, ag, aG, aH, G, aI, aJ int32
	var d, aK, ah, H, ai, u, aL, v, aM, aN, aO, aP, I, J, aQ, K int32
	var L, aj, N, n, O, ak, w, aR, al, aS, P, am, c, aT int32
	var h int64
	_ = au
	an = m.G0
	m.G0 = an - 32
	ao = m.G0
	if ao < 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = l1
	if l1 == l2 {
		goto f
	}
	b = l1
g:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch ap {
	case 0:
		goto h
	default:
		I = b
	case 13:
		goto i
	}
c:
	J = I + 1
	if J != l2 {
		b = J
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	K = J
	L = aQ
j:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	n = K - L
	if uint32(aj) < uint32(N+n) {
		goto k
	}
	P = N
	am = L
l:
	if n != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = n + P
	c = K
a:
	aT = m.G0
	m.G0 = aT + 32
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
f:
	K = l1
	L = l1
	goto j
h:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	l = b - ab
	if uint32(aa) < uint32(C+l) {
		goto t
	}
	E = C
	ae = ab
u:
	if l != 0 {
		goto v
	}
w:
	f = l + E
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = f
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if ax == 1 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = b + 1
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(ah) < uint32(f+3) {
		goto y
	}
	v = f
z:
	aM = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	*(*uint8)(unsafe.Add(a, uint32(v)+2)) = uint8(aM)
	aN = int32(*(*uint16)(unsafe.Add(a, _consts[43])))
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(aN)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = v + 3
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3114(m, aO, b, 45)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	I = b
	goto c
i:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	i = b + 1
	if uint32(l2) <= uint32(i) {
		goto A
	}
	k = i - p
	if uint32(o) < uint32(e+k) {
		goto B
	}
	A = e
	V = p
C:
	if k != 0 {
		goto D
	}
E:
	W = A + k
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = W
	s = 10
	*(*uint8)(unsafe.Add(a, uint32(W-1))) = uint8(s)
	X = b + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = X
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	au = base.B2i32(B == s)
	if B == s {
		goto F
	}
	Y = i
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = Y
	if B == s {
		goto H
	}
	Z = b
I:
	I = Z
	goto c
A:
	j = b - p
	if uint32(o) < uint32(e+j) {
		goto J
	}
	y = e
	S = p
K:
	if j != 0 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 2581
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2521
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = j + y
	c = i
	goto a
J:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Q = j + o - x + 4096
	q = Fn3530(m, x, Q)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = q
	if q == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = q + Q
	R = q + (e - x)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = R
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	y = R
	S = ar
	goto K
b:
	return 0
L:
	base.MemoryCopy(m, y, S, j)
	goto M
B:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	T = k + o - z + 4096
	r = Fn3530(m, z, T)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = r
	if r == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = r + T
	U = r + (e - z)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = U
	at = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	A = U
	V = at
	goto C
D:
	base.MemoryCopy(m, A, V, k)
	goto E
F:
	Y = X
	goto G
H:
	Z = i
	goto I
t:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ac = l + aa - D + 4096
	t = Fn3530(m, D, ac)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = t
	if t == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = ac + t
	ad = t + (C - D)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ad
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	E = ad
	ae = aw
	goto u
v:
	base.MemoryCopy(m, E, ae, l)
	goto w
x:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	if ay != 0 {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = f
	af = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = af
	if f == af {
		d = g
		goto d
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if aA&16 == 0 {
		goto P
	}
	F = g
Q:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(F)+44)))
	if aD&1 != 0 {
		goto R
	}
	ag = F
S:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	G = m.T0[aH].(func(*base.Module, int32, int32, int32) int32)(m, l0, ag, aG)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = G
	if G != 0 {
		d = G
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if aJ != 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	c = l2
	goto a
N:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = az
	goto O
d:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(d))) = h
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aK
	c = l2
	goto a
P:
	Fn3365(m, l0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	F = aC
	goto Q
R:
	Fn3366(m, l0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ag = aF
	goto S
T:
	c = l2
	goto a
y:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ai = ah - H + 4099
	u = Fn3530(m, H, ai)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = u
	if u == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = u + ai
	v = u + (f - H)
	goto z
k:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ak = n + aj - O + 4096
	w = Fn3530(m, O, ak)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = w
	if w == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = w + ak
	al = w + (N - O)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = al
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	P = al
	am = aS
	goto l
m:
	base.MemoryCopy(m, P, am, n)
	goto n
}
func Fn4047(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, O, b, P, Q, R, j, S, T, U, V, k, W, f, X, l int32
	var Y, Z, d, g, aa, ab, ac, ad, ae, af, ag, c, n, ah, ai, aj int32
	var ak, o, al, am, an, ao, ap, p, aq, h, q, r, s, t, ar, as int32
	var at, au, av, u, aw, ax, ay, az, aA, v, aB, aC, aD, aE, aF, w int32
	var aG, aH, aI, aJ, aK, x, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, y, aW, aX, aY, aZ, a0, z, a1, a2, a3, a4, a5, A, a6, a7 int32
	var a8, a9, ba, B, bb, bc, bd, be, bf, bg, C, bh, bi, bj, bk, bl int32
	var bm, bn, D, bo, bp, bq, br, bs, bt, E, bu, F, bv, bw, G, bx int32
	var by, bz, H, bA, bB, bC, bD, bE, I, bF, bG, bH, bI, bJ, J, bK int32
	var bL, bM, bN, bO, K, bP, bQ, bR, bS, bT, bU, bV, bW, L, bX, bY int32
	var bZ, b0, b1, i, b2, b3, N, b4 int32
	_ = an
	e = 0
	O = m.G0
	b = O - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	P = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	R = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	*(*int32)(unsafe.Add(a, uint32(b - -64))) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 92
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b + 84
	if Q == 8 {
		goto i
	}
	j = e
j:
	S = Fn9561(m, P, j, 8701593, b+48)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == -1 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if U == 0 {
		goto k
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if f&-9 == 1 {
		goto c
	}
	if f&-25 == 0 {
		goto c
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if X == 8 {
		goto l
	}
	l = 3
m:
	Fn9533(m, l, 8767036, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
b:
	m.G0 = b + 96
	return
i:
	j = l0 + 16
	goto j
a:
	return
k:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if V == 8 {
		goto n
	}
	k = 2
o:
	Fn9538(m, k)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
n:
	k = 1
	goto o
c:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+92))
	d = *(*int32)(unsafe.Add(a, uint32(Z)))
	g = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if g == 0 {
		goto p
	}
	ad = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(ad) <= 1 {
		goto q
	}
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n == 0 {
		goto r
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ak != 0 {
		goto s
	}
	p = f
t:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(aq)))
	q = *(*int32)(unsafe.Add(a, uint32(h)+856))
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if p&8 != 0 {
		goto u
	}
	aR = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aS = m.T0[aR].(func(*base.Module, int32, int32, int32) int32)(m, h, s, r)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS != 0 {
		goto v
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(C)+856))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+132))
	bj = m.T0[bi].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj == 0 {
		goto w
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+80))
	switch bt & -25 {
	case 0:
		E = 28
		goto d
	case 1:
		goto x
	default:
	}
y:
	by = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	if by&1 == 0 {
		goto e
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(H)+856))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+68))
	bC = m.T0[bB].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if bC == 0 {
		goto e
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(I)+856))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+76))
	bH = m.T0[bG].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(J)+856))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+68))
	bM = m.T0[bL].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(K)+856))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+72))
	bR = m.T0[bQ].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	Fn4094(m, bH, bM, bR)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	l = 2
	goto m
p:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	Fn11869(m, 0, 8914978, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
q:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+16))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = af
	Fn11869(m, 0, 8893983, b+16)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
r:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ai
	Fn11869(m, 0, 8893983, b+32)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
s:
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	al = *(*int32)(unsafe.Add(a, uint32(o)+856))
	am = *(*int32)(unsafe.Add(a, uint32(al)+140))
	an = m.T0[am].(func(*base.Module, int32, int32) int32)(m, o, 1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	ap = *(*int32)(unsafe.Add(a, uint32(b)+80))
	p = ap
	goto t
u:
	t = 0
	ar = *(*int32)(unsafe.Add(a, uint32(q)+16))
	as = m.T0[ar].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, h, s, r, t, t)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		aQ = *(*int32)(unsafe.Add(a, uint32(b)+80))
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = aQ & -9
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
		goto b
	}
	au = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	if au&1 == 0 {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(u)+856))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+68))
	ay = m.T0[ax].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(v)+856))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+76))
	aD = m.T0[aC].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(w)+856))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+68))
	aI = m.T0[aH].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(x)+856))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+72))
	aN = m.T0[aM].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	Fn4094(m, aD, aI, aN)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
v:
	aU = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	if aU&1 == 0 {
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(y)+856))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+68))
	aY = m.T0[aX].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == 0 {
		goto g
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(z)+856))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+76))
	a3 = m.T0[a2].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(A)+856))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+68))
	a8 = m.T0[a7].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(B)+856))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+72))
	bd = m.T0[bc].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	Fn4094(m, a3, a8, bd)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
w:
	bl = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	if bl&4 != 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
z:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(D)+856))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+136))
	bq = m.T0[bp].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	Fn4095(m, bm, bq)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto A
B:
	bU = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	if bU&4 != 0 {
		goto C
	}
h:
	i = Fn9493(m, 1, 12)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(i))) = G
	b3 = *(*int32)(unsafe.Add(a, _consts[46]))
	N = Fn4117(m, b3)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = N
	*(*int32)(unsafe.Add(a, uint32(N-8))) = i
	goto b
d:
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(F)+856))
	bw = *(*int32)(unsafe.Add(a, uint32(bv+E)))
	G = m.T0[bw].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if G != 0 {
		goto B
	}
	goto y
x:
	E = 24
	goto d
C:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(L)+856))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+136))
	bZ = m.T0[bY].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	Fn4095(m, bV, bZ)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn4735(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, Z, b, s, aa, ab, l, g, ac, A, ad, t, u, B, C, D int32
	var n, E, o, F, ae, af, ag, ah, ai, aj, i, e, ak, al, G, am int32
	var an, H, ao, f, ap, aq, ar, as, at, au, v, av, aw, ax, I, ay int32
	var p, j, az, aA, J, aB, K, L, aC, aD, aE, aF, N, aG, aH, h int32
	var d, aI, O, k, P, aJ, Q, aK, aL, q, aM, aN, R, aO, w, aP int32
	var S, T, U, x, aQ, y, aR, r, aS, aT, V, aU, aV, aW, c, aX int32
	var aY, W, aZ, a0, a1, a2, a3, a4, X, a5, a6, a7, Y, a8, a9, ba int32
	var bb, bc, bd, be int32
	_, _, _, _, _ = am, aC, aG, aK, bc
	z = 0
	Z = m.G0
	b = Z - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 12288
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(s)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	l = *(*int32)(unsafe.Add(a, uint32(s)+16))
	g = *(*int32)(unsafe.Add(a, _consts[47]))
	if l != g {
		goto k
	}
l:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 92
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 96
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 108
	af = Fn9560(m, ae, 8719165, b+16)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == -1 {
		goto b
	}
	i = 1
m:
	e = s - ab
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if ak != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ao = *(*int32)(unsafe.Add(a, uint32(H)+12))
	f = Fn4836(m, H+16, ao, b+52, i^1, 2)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if f == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f
	au = *(*int32)(unsafe.Add(a, uint32(b)+104))
	v = Fn4825(m, f, au, i, 8, b+88, b+100)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if aw&64 != 0 {
		p = v
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	I = ax - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		p = v
		goto c
	}
	Fn9438(m, f)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	p = v
c:
	if p == -1 {
		goto p
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+88))
	d = int32(*(*uint16)(unsafe.Add(a, uint32(h)+228)))
	if i != 0 {
		goto q
	}
	if d&128 == 0 {
		w = d
		goto h
	}
	P = 8538328
r:
	aJ = *(*int32)(unsafe.Add(a, _consts[48]))
	Q = 0
	aK = Fn10001(m, aJ, Q, P, Q)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if aM&64 != 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(q)))
	R = aN - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = R
	if R != 0 {
		goto b
	}
	Fn9438(m, q)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
b:
	m.G0 = b + 128
	return
s:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 96
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 108
	ai = Fn9560(m, ah, 9289567, b+32)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == -1 {
		goto b
	}
	i = 0
	goto m
k:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if ac&1 != 0 {
		goto t
	}
	D = l
u:
	n = *(*int32)(unsafe.Add(a, uint32(D)+8))
	E = base.B2i32(n == g)
	if n == g {
		o = E
		goto d
	}
	if n != 0 {
		D = n
		goto u
	}
	o = E
d:
	F = o
v:
	if F == 0 {
		goto s
	}
	goto l
t:
	A = *(*int32)(unsafe.Add(a, uint32(l)+272))
	if A == 0 {
		goto w
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)+288))
	t = ad
	u = A - 1
x:
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	C = base.B2i32(B == g)
	if B == g {
		o = C
		goto d
	}
	if u != 0 {
		t = t + 4
		u = u - 1
		goto x
	}
	o = C
	goto d
w:
	F = 0
	goto v
a:
	return
n:
	al = *(*int32)(unsafe.Add(a, _consts[49]))
	G = 0
	am = Fn10001(m, al, G, 8872095, G)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
o:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+104))
	as = Fn4825(m, aq, ar, i, 8, b+88, b+100)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	p = as
	goto c
p:
	j = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if j == 0 {
		goto e
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if az&64 != 0 {
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(j)))
	J = aA - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = J
	if J != 0 {
		goto e
	}
	Fn9438(m, j)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
e:
	K = *(*int32)(unsafe.Add(a, _consts[48]))
	L = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if L != 0 {
		goto y
	}
	N = 0
	aG = Fn10001(m, K, N, 8925566, N)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	aC = Fn10001(m, K, 0, 8580213, b)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn9438(m, aE)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
h:
	if w&256 == 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 22771104
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	T = S + 16
	U = *(*int32)(unsafe.Add(a, uint32(S)+12))
	x = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if x != 0 {
		goto B
	}
	aV = Fn11778(m, 9214035, 7, T, U)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	c = aV
f:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 4
	if aY&64 != 0 {
		goto C
	}
	W = 262
D:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = W
	aZ = *(*int32)(unsafe.Add(a, _consts[50]))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+188))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn10033(m, a0, a1, b+72, b+56)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if a3&64 != 0 {
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	X = a4 - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto i
	}
	Fn9438(m, c)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
i:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+229)))
	if a7&1 == 0 {
		goto E
	}
	ba = *(*int32)(unsafe.Add(a, _consts[51]))
	if ba != 0 {
		goto j
	}
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	bc = Fn11290(m, 25545288, bb, 4, b+112)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
j:
	be = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = be
	goto b
q:
	if d&64 == 0 {
		k = d
		goto g
	}
	if d&8 == 0 {
		k = d
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aI != 3 {
		k = d
		goto g
	}
	O = d&-97 | 32
	*(*uint16)(unsafe.Add(a, uint32(h)+228)) = uint16(O)
	k = O
g:
	if k&128 != 0 {
		w = k
		goto h
	}
	P = 8538256
	goto r
z:
	aP = *(*int32)(unsafe.Add(a, uint32(h)+176))
	*(*int32)(unsafe.Add(a, uint32(h)+176)) = aP + 1
	goto A
B:
	aQ = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = Fn11779(m, 9214035, 7, T, U, x+16, aQ)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if aS&64 != 0 {
		c = y
		goto f
	}
	aT = *(*int32)(unsafe.Add(a, uint32(r)))
	V = aT - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = V
	if V != 0 {
		c = y
		goto f
	}
	Fn9438(m, r)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	c = y
	goto f
C:
	W = 6
	goto D
E:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(Y)+228)))
	a9 = a8&65407 | w&128
	*(*uint16)(unsafe.Add(a, uint32(Y)+228)) = uint16(a9)
	goto j
}
func Fn5202(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ac, c, ad, ae, af, u, ag, ah, v, ai, aj, b, ak, al, am, an int32
	var ao, ap, i, w, aq, x, ar, as, at, j, y, z, k, au, A, av int32
	var aw, ax, d, ay, az, B, aA, l, aB, C, aC, aD, aE, aF, aG, aH int32
	var f, e, n, D, E, F, aI, G, H, I, J, K, o, L, N, O int32
	var P, aJ, Q, p, R, aK, aL, aM, aN, S, aO, aP, aQ, aR, aS, T int32
	var aT, q, aU, aV, aW, U, r, aX, V, aY, W, aZ, a0, a1, s, g int32
	var X, a2, a3, a4, a5, a6, a7, a8, a9, Y, ba, Z, bb, bc, aa, bd int32
	var be, bf, bg, h, bh, t, bi, ab, bj, bk int32
	var bl, bm, bn int64
	_ = al
	ac = m.G0
	c = ac - 4128
	m.G0 = c
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	af = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 24
	if ae == 8 {
		goto k
	}
	u = 0
l:
	ag = Fn9561(m, ad, u, 9067766, c)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == -1 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if ai == 8 {
		goto m
	}
n:
	ak = *(*int32)(unsafe.Add(a, _consts[54]))
	al = Fn9980(m, ak, 8413189, 0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 4128
	return
o:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 2
	i = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if i&1 == 0 {
		g = i
		goto c
	}
	if i&2 != 0 {
		goto p
	}
	aD = Fn5446(m, b, 9350540, 14)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD < 0 {
		goto q
	}
	aF = Fn5444(m, b, c+32, 4095, c+28)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF < 0 {
		goto d
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if aH != 42 {
		goto d
	}
	f = c + 32 | 1
g:
	e = f + 1
	n = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	D = n & 255
	if D == 32 {
		f = e
		goto g
	}
	if 4294967290 < uint32(n-14) {
		f = e
		goto g
	}
	E = 1
	switch D - 43 {
	case 0:
		F = E
		goto h
	default:
	case 2:
		goto r
	}
	G = e - 1
	H = n
	I = E
s:
	J = 0
	K = H - 48
	if uint32(K) <= 9 {
		goto t
	}
	p = J
u:
	if I != 0 {
		goto v
	}
	R = p
w:
	if R < 0 {
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aK == 0 {
		goto x
	}
	aO = Fn11253(m)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aO
	aQ = Fn5201(m, l0, l1, b, c+8)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Fn5546(m, b)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(T)
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	q = aT & -2
	*(*uint16)(unsafe.Add(a, uint32(b)+120)) = uint16(q)
	if aQ < T {
		r = q
		goto i
	}
	g = q
c:
	if g&2 != 0 {
		goto y
	}
z:
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if bh != 10 {
		goto A
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	if ab&65280 != 0 {
		goto B
	}
C:
	Fn11796(m, c+8)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto b
k:
	u = l0 + 16
	goto l
a:
	return
D:
	an = Fn5545(m, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if 0 <= an {
		goto o
	}
	Fn5012(m, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto f
m:
	aj = *(*int32)(unsafe.Add(a, uint32(v)))
	b = *(*int32)(unsafe.Add(a, uint32(aj-8)))
	if b != 0 {
		goto D
	}
	goto n
p:
	w = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if w != 0 {
		goto E
	}
F:
	Fn11741(m, b+136, 14)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+136))
	at = *(*int32)(unsafe.Add(a, uint32(b)+140))
	j = at
	y = as
G:
	z = j + y
	bl = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(z)+6)) = bl
	bm = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(z))) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = j + 14
	k = Fn5549(m, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	A = 0
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(k))) = A
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(k)+4)) = uint8(av)
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	ax = aw & 65534
	*(*uint16)(unsafe.Add(a, uint32(b)+120)) = uint16(ax)
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if ay != 10 {
		goto H
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	C = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	if C&65280 == 0 {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aC + 1
	goto b
E:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+144))
	x = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if 14 < uint32(aq-x) {
		j = x
		y = w
		goto G
	}
	goto F
H:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	if B&65280 == 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aA + 1
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if aX == 0 {
		s = r
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(V)))
	W = aY - 1
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	if W != 0 {
		s = r
		goto j
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn11795(m, aZ)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	s = a1
j:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 2
	g = s
	goto c
d:
	Fn5546(m, b)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(aV)
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	U = aW & -2
	*(*uint16)(unsafe.Add(a, uint32(b)+120)) = uint16(U)
	r = U
	goto i
h:
	aI = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	G = e
	H = aI
	I = F
	goto s
r:
	F = 0
	goto h
t:
	o = G + 1
	L = K
	N = J
I:
	O = 10
	P = N*O - L
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	Q = aJ - 48
	if uint32(Q) < uint32(O) {
		o = o + 1
		L = Q
		N = P
		goto I
	}
	p = P
	goto u
v:
	R = 0 - p
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 7
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 23159960
	Fn5546(m, b)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(aM)
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	S = aN & -2
	*(*uint16)(unsafe.Add(a, uint32(b)+120)) = uint16(S)
	g = S
	goto c
y:
	X = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if X == 0 {
		goto J
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	a3 = Fn5446(m, b, a2, X)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 < 0 {
		goto e
	}
	a5 = Fn11253(m)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a5
	a7 = Fn5201(m, l0, l1, b, c+8)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 == 0 {
		goto K
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if a9 == 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = ba - 1
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z
	if Z != 0 {
		goto e
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn11795(m, bb)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 2
K:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aa != 0 {
		goto L
	}
M:
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = 0
N:
	Fn5546(m, b)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	bg = bf & 65533
	*(*uint16)(unsafe.Add(a, uint32(b)+120)) = uint16(bg)
	goto z
J:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 7
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 23159960
	goto N
L:
	Fn9438(m, aa)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	goto M
A:
	bn = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	goto b
B:
	bj = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = bj + 1
	goto C
}
func Fn5360(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var i, aV, b, P, aW, o, aX, aY, Q, R, aZ, p, q, a0, a1, S int32
	var a2, a3, r, a4, a5, T, U, a6, V, d, W, X, Y, a7, g, Z int32
	var a8, h, aa, a9, f, ab, ac, ba, bb, e, ad, bc, bd, c, ae, af int32
	var ag, s, t, ah, be, ai, bf, aj, u, ak, v, bg, bh, bi, bj, w int32
	var al, bk, bl, am, an, ao, x, y, ap, bm, aq, bn, ar, z, as, A int32
	var bo, bp, bq, br, B, at, bs, au, bt, bu, C, av, aw, ax, D, E int32
	var ay, bv, az, bw, aA, F, aB, G, aC, bx, H, aD, aE, aF, I, J int32
	var aG, by, aH, bz, aI, K, aJ, L, bA, aK, bB, bC, bD, aL, aM, aN int32
	var aO, N, aP, O, aQ, bE, aR, bF, bG, bH, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, bQ, bR, aS, aT, j, k, l, n, bS, aU int32
	i = 0
	aV = m.G0
	b = aV - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	P = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(P-5) <= 4294967293 {
		goto n
	}
	o = l0 + 48
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aX == 6 {
		goto o
	}
	Q = 1
	R = Fn9542(m, o, Q)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if R == 0 {
		aS = o
		aT = Q
		goto d
	}
	p = R
p:
	q = l0 - -64
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if a0 == 4 {
		goto q
	}
	S = 2
	a2 = Fn9548(m, q, b, S)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 != 0 {
		goto e
	}
	j = q
	k = 0
	l = S
	n = 9
c:
	Fn9525(m, n, l, 0, k, j)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	aU = -1
r:
	m.G0 = b + 32
	return aU
n:
	Fn9524(m, 3, 4)
	a = m.M
	aW = m.ExcPending
	if aW == 0 {
		j = i
		k = 0
		l = i
		n = 1
		goto c
	}
a:
	return 0
d:
	j = aS
	k = 4
	l = aT
	n = 9
	goto c
o:
	aY = *(*int32)(unsafe.Add(a, uint32(o)))
	p = aY
	goto p
e:
	r = l0 + 80
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if a4 == 6 {
		goto s
	}
	T = 3
	U = Fn9542(m, r, T)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if U == 0 {
		aS = r
		aT = T
		goto d
	}
	V = U
t:
	d = b + 4
	if P == 3 {
		g = 0
		goto f
	}
	W = l0 + 96
	X = 7
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if Y != X {
		goto u
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(W)))
	g = a7
f:
	Z = 0
	a8 = m.G0
	h = a8 - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = -1
	*(*int64)(unsafe.Add(a, uint32(d))) = -4294967296
	if g == Z {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if aa == 0 {
		goto g
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	f = a9
	ab = Z
	ac = aa
v:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ba&4 != 0 {
		goto w
	}
	bb = *(*int32)(unsafe.Add(a, uint32(f)+20))
	e = bb
	ad = f + 24
x:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch bc {
	case 0:
		goto b
	default:
		c = f
	case 10:
		goto y
	}
z:
	if e != 0 {
		goto A
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bu != 6 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	av = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if av == 7 {
		goto B
	}
	H = C
	aD = av
C:
	if aD == 6 {
		goto D
	}
	aK = H
E:
	*(*int32)(unsafe.Add(a, uint32(h))) = aK + 16
	Fn8924(m, 0, 2, 9262641, h)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
b:
	aL = ac - 1
	if aL != 0 {
		f = ad
		ab = e
		ac = aL
		goto v
	}
g:
	m.G0 = h + 32
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	aO = 0
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aO <= N {
		goto F
	}
	aP = aO
G:
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if O < 0 {
		goto H
	}
	aQ = 5
I:
	Fn5440(m, b+16, aM+(aN+(aP+aQ)), 9106699, 7)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	aR = 16
	bF = *(*int32)(unsafe.Add(a, uint32(p)+12))
	Fn5480(m, b+aR, p+aR, bF, l1, l4)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn5476(m, b+16, bH)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	Fn5479(m, b+16, V)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if aM == 1 {
		goto J
	}
K:
	if aN != 0 {
		goto L
	}
M:
	if 0 <= O {
		goto N
	}
O:
	if 0 <= N {
		goto P
	}
h:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l3))) = bR
	aU = 0
	goto r
q:
	a1 = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(b))) = a1
	goto e
s:
	a5 = *(*int32)(unsafe.Add(a, uint32(r)))
	V = a5
	goto t
u:
	if Y == 1 {
		g = 0
		goto f
	}
	j = W
	k = X
	l = 4
	n = 9
	goto c
w:
	e = ab
	ad = f + 16
	goto x
y:
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	c = bd + 8
	goto z
A:
	ae = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ae == 8 {
		goto Q
	}
	am = ae
R:
	if am != 4 {
		goto i
	}
	an = e + 16
	ao = 9062527
	if an == ao {
		goto S
	}
	x = an
	y = ao
	ap = 4
T:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+uint32(_consts[57]))))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+uint32(_consts[57]))))
	if aq == ar {
		goto U
	}
	A = aq - ar
j:
	if A != 0 {
		goto i
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bo == 4 {
		goto V
	}
	bq = Fn11633(m, c, 0)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	B = bq
W:
	if 256 <= uint32(B) {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = B
	goto b
i:
	au = 16
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = e + au
	Fn8924(m, 0, 2, 9262641, h+au)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto b
Q:
	af = e + 16
	ag = 9109511
	if af == ag {
		goto Y
	}
	s = af
	t = ag
	ah = 8
Z:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(be)+uint32(_consts[57]))))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+uint32(_consts[57]))))
	if ai == aj {
		goto aa
	}
	v = ai - aj
k:
	if v == 0 {
		goto ab
	}
	bl = *(*int32)(unsafe.Add(a, uint32(e)+12))
	am = bl
	goto R
Y:
	v = 0
	goto k
ac:
	v = 0
	goto k
aa:
	u = 1
	ak = ah - u
	if ak != 0 {
		s = s + u
		t = t + u
		ah = ak
		goto Z
	}
	goto ac
ab:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bg == 4 {
		goto ad
	}
	bi = Fn11633(m, c, 0)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	w = bi
ae:
	if w < 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = w
	goto b
ad:
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	w = bh
	goto ae
af:
	al = 0
	Fn8924(m, al, 2, 9212162, al)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto b
S:
	A = 0
	goto j
ag:
	A = 0
	goto j
U:
	z = 1
	as = ap - z
	if as != 0 {
		x = x + z
		y = y + z
		ap = as
		goto T
	}
	goto ag
V:
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	B = bp
	goto W
X:
	at = 0
	Fn8924(m, at, 2, 9175469, at)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto b
ah:
	bD = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(bD)
	goto b
ai:
	bC = 1
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bC)
	goto b
B:
	aw = C + 16
	ax = 9116945
	if aw == ax {
		goto aj
	}
	D = aw
	E = ax
	ay = 7
ak:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+uint32(_consts[57]))))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+uint32(_consts[57]))))
	if az == aA {
		goto al
	}
	G = az - aA
l:
	if G == 0 {
		goto ai
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	bx = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	H = aC
	aD = bx
	goto C
aj:
	G = 0
	goto l
am:
	G = 0
	goto l
al:
	F = 1
	aB = ay - F
	if aB != 0 {
		D = D + F
		E = E + F
		ay = aB
		goto ak
	}
	goto am
D:
	aE = H + 16
	aF = 9078167
	if aE == aF {
		goto an
	}
	I = aE
	J = aF
	aG = 6
ao:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(by)+uint32(_consts[57]))))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+uint32(_consts[57]))))
	if aH == aI {
		goto ap
	}
	L = aH - aI
m:
	if L == 0 {
		goto ah
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	aK = bA
	goto E
an:
	L = 0
	goto m
aq:
	L = 0
	goto m
ap:
	K = 1
	aJ = aG - K
	if aJ != 0 {
		I = I + K
		J = J + K
		aG = aJ
		goto ao
	}
	goto aq
F:
	aP = 2
	goto G
H:
	aQ = 3
	goto I
J:
	Fn5441(m, b+16, 9116945, 7)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto K
L:
	Fn5441(m, b+16, 9078167, 6)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto M
N:
	Fn5441(m, b+16, 9109511, 8)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	Fn5476(m, b+16, O)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto O
P:
	Fn5441(m, b+16, 9062527, 4)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	Fn5476(m, b+16, N)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn5471(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var a9, b, ba, bb, bc, ac, j, d, ad, k, ae, bd, be, af, ag, bf int32
	var bg, l, i, ah, x, bh, y, ai, z, bi, aj, A, e, c, bj, B int32
	var n, bk, ak, h, al, f, bl, am, an, o, ao, C, D, bm, bn, ap int32
	var p, aq, bo, E, ar, as, at, au, F, bp, av, bq, aw, q, ax, G int32
	var H, br, bs, ay, r, az, bt, I, aA, aB, aC, aD, J, bu, aE, bv int32
	var aF, aG, K, aH, L, N, bw, aI, s, aJ, aK, O, bx, by, P, aL int32
	var aM, Q, bz, aN, bA, g, bB, bC, aO, bD, bE, bF, aP, bG, bH, bI int32
	var bJ, aQ, bK, bL, aR, aS, bM, R, bN, bO, aT, S, aU, t, T, aV int32
	var aW, bP, U, bQ, bR, u, aX, V, aY, aZ, bS, W, bT, a0, X, a1 int32
	var v, Y, a2, a3, bU, Z, bV, bW, w, a4, aa, a5, a6, bX, ab, bY int32
	var a7, bZ, b0, b1, a8, b2 int32
	var b3 float64
	a9 = m.G0
	b = a9 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l5
	ba = Fn27955(m, l4)
	a = m.M
	bb = Fn27955(m, l3)
	a = m.M
	Fn5440(m, b+32, ba, l3, bb)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ac = b + 78
	j = b + 79
	d = l4
c:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch ad - 70 {
	case 0, 32:
		goto g
	case 1, 2, 3, 4, 5, 7, 8, 9, 10, 11, 12, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 31, 33, 34, 36, 39, 40, 41, 42, 43, 44, 46, 47:
		goto d
	case 6, 38:
		goto h
	case 13:
		goto i
	case 30, 35:
		goto j
	case 37:
		goto k
	case 45:
		goto l
	case 48:
		goto m
	default:
	}
	if ad != 0 {
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if a7 != 0 {
		goto n
	}
	a8 = 0
o:
	*(*int32)(unsafe.Add(a, uint32(l2))) = a8
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	m.G0 = b + 112
	return b2
a:
	return 0
d:
	d = d + 1
	goto c
h:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a0 + 4
	X = *(*int32)(unsafe.Add(a, uint32(a0)))
	if X < 0 {
		goto p
	}
	bW = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+79)) = uint8(bW)
	w = X
	a4 = j
q:
	aa = a4 - 1
	a5 = 10
	a6 = base.I32_div_u_s(w, a5)
	bX = w - a6*a5 | 48
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(bX)
	if 9 < uint32(w) {
		w = a6
		a4 = aa
		goto q
	}
	ab = aa
r:
	Fn5441(m, b+32, ab, j-ab)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto d
j:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aT + 4
	S = *(*int32)(unsafe.Add(a, uint32(aT)))
	if S < 0 {
		goto s
	}
	bR = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+79)) = uint8(bR)
	u = S
	aX = j
t:
	V = aX - 1
	aY = 10
	aZ = base.I32_div_u_s(u, aY)
	bS = u - aZ*aY | 48
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(bS)
	if 9 < uint32(u) {
		u = aZ
		aX = V
		goto t
	}
	W = V
u:
	Fn5441(m, b+32, W, j-W)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	d = d + 1
	goto c
g:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aQ = (bJ + 7) & -8
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aQ + 8
	b3 = *(*float64)(unsafe.Add(a, uint32(aQ)))
	*(*float64)(unsafe.Add(a, uint32(b))) = b3
	bK = Fn9111(m, b+48, 64, 8767494, b)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	aR = 44
	aS = Fn27947(m, b+48, aR)
	a = m.M
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if bM == aR {
		goto v
	}
	R = 0
w:
	if R != 0 {
		goto x
	}
y:
	Fn5441(m, b+32, b+48, bK)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	d = d + 1
	goto c
m:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aO + 4
	bD = *(*int32)(unsafe.Add(a, uint32(aO)))
	bE = Fn5472(m, l0, bD, b+24, b+20)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bG = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn5441(m, b+32, aP, bG)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bE == 0 {
		goto d
	}
	Fn9438(m, aP)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	d = d + 1
	goto c
k:
	l = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l + 4
	i = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l + 8
	x = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if x == 0 {
		goto z
	}
	bh = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = bh + i
	ai = 1
	z = Fn9493(m, y+ai, ai)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	A = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	if A != 0 {
		goto A
	}
B:
	if i != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	e = z
	c = y
E:
	Fn5441(m, b+32, e, c)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if l1 != 0 {
		goto F
	}
G:
	if x == 0 {
		goto d
	}
	Fn9438(m, e)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	d = d + 1
	goto c
i:
	af = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = af + 4
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	bf = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	Fn5441(m, b+32, ag+16, bf)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	d = d + 1
	goto c
l:
	k = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k + 4
	ae = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ae
	bd = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k + 8
	Fn5441(m, b+32, bd, ae)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	d = d + 1
	goto c
z:
	e = ah
	c = i
	goto E
A:
	base.MemoryCopy(m, z, aj+16, A)
	goto B
C:
	base.MemoryCopy(m, z+A, ah, i)
	goto D
F:
	B = 0
	if c <= B {
		h = B
		goto f
	}
	n = B
H:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(e+n))))
	if bk == 123 {
		h = n
		goto f
	}
	ak = n + 1
	if c != ak {
		n = ak
		goto H
	}
I:
	if c <= 0 {
		goto J
	}
	an = 0
	if c != 1 {
		goto K
	}
	au = e
	F = an
L:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	av = 8
	bq = int32(*(*uint16)(unsafe.Add(a, uint32((bp^int32(uint32(F&65280)>>(uint(av)%32)))<<1)+uint32(_consts[58]))))
	g = bq ^ F<<(uint(av)%32)
b:
	bB = g & 16383
	*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(bB)
	goto G
M:
	if f <= 0 {
		goto N
	}
	aF = e + h
	aG = 0
	if f != 1 {
		goto O
	}
	aM = aF
	Q = aG
P:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+1)))
	aN = 8
	bA = int32(*(*uint16)(unsafe.Add(a, uint32((bz^int32(uint32(Q&65280)>>(uint(aN)%32)))<<1)+uint32(_consts[58]))))
	g = bA ^ Q<<(uint(aN)%32)
	goto b
e:
	if c <= 0 {
		goto Q
	}
	aw = 0
	if c != 1 {
		goto R
	}
	aD = e
	J = aw
S:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	aE = 8
	bv = int32(*(*uint16)(unsafe.Add(a, uint32((bu^int32(uint32(J&65280)>>(uint(aE)%32)))<<1)+uint32(_consts[58]))))
	g = bv ^ J<<(uint(aE)%32)
	goto b
T:
	if h^-1+c == f {
		goto e
	}
	if f != 0 {
		goto M
	}
	goto e
f:
	if c == h {
		goto I
	}
	al = h + 1
	if c <= al {
		goto e
	}
	f = 0
U:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(f+(e+al)))))
	if bl == 125 {
		goto T
	}
	am = f + 1
	if h^-1+c != am {
		f = am
		goto U
	}
	goto e
J:
	g = 0
	goto b
K:
	o = e
	ao = c & 2147483646
	C = an
V:
	D = 1
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(o+D))))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	ap = 65280
	p = 8
	aq = int32(*(*uint16)(unsafe.Add(a, uint32((bn^int32(uint32(C&ap)>>(uint(p)%32)))<<(uint(D)%32))+uint32(_consts[58]))))
	bo = int32(*(*uint16)(unsafe.Add(a, uint32((bm^int32(uint32((aq^C<<(uint(p)%32))&ap)>>(uint(p)%32)))<<(uint(D)%32))+uint32(_consts[58]))))
	E = bo ^ aq<<(uint(p)%32)
	ar = 2
	as = o + ar
	at = ao - ar
	if at != 0 {
		o = as
		ao = at
		C = E
		goto V
	}
	if c&1 == 0 {
		g = E
		goto b
	}
	au = as
	F = E
	goto L
Q:
	g = 0
	goto b
R:
	q = e
	ax = c & 2147483646
	G = aw
W:
	H = 1
	br = int32(*(*uint8)(unsafe.Add(a, uint32(q+H))))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	ay = 65280
	r = 8
	az = int32(*(*uint16)(unsafe.Add(a, uint32((bs^int32(uint32(G&ay)>>(uint(r)%32)))<<(uint(H)%32))+uint32(_consts[58]))))
	bt = int32(*(*uint16)(unsafe.Add(a, uint32((br^int32(uint32((az^G<<(uint(r)%32))&ay)>>(uint(r)%32)))<<(uint(H)%32))+uint32(_consts[58]))))
	I = bt ^ az<<(uint(r)%32)
	aA = 2
	aB = q + aA
	aC = ax - aA
	if aC != 0 {
		q = aB
		ax = aC
		G = I
		goto W
	}
	if c&1 == 0 {
		g = I
		goto b
	}
	aD = aB
	J = I
	goto S
N:
	g = 0
	goto b
O:
	K = aF
	aH = f & 2147483646
	L = aG
X:
	N = 1
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(K+N))))
	aI = 65280
	s = 8
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32((bw^int32(uint32(L&aI)>>(uint(s)%32)))<<(uint(N)%32))+uint32(_consts[58]))))
	aK = 2
	O = K + aK
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	by = int32(*(*uint16)(unsafe.Add(a, uint32((int32(uint32((aJ^L<<(uint(s)%32))&aI)>>(uint(s)%32))^bx)<<(uint(N)%32))+uint32(_consts[58]))))
	P = by ^ aJ<<(uint(s)%32)
	aL = aH - aK
	if aL != 0 {
		K = O
		aH = aL
		L = P
		goto X
	}
	if f&1 == 0 {
		g = P
		goto b
	}
	aM = O
	Q = P
	goto P
v:
	R = aS
	goto w
x:
	bN = 46
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(bN)
	goto y
s:
	aU = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+79)) = uint8(aU)
	t = aU - S
	T = ac
Y:
	aV = 10
	aW = base.I32_div_u_s(t, aV)
	bP = t - aW*aV | 48
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(bP)
	U = T - 1
	if 9 < uint32(t) {
		t = aW
		T = U
		goto Y
	}
	bQ = 45
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(bQ)
	W = U
	goto u
p:
	a1 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+79)) = uint8(a1)
	v = a1 - X
	Y = ac
Z:
	a2 = 10
	a3 = base.I32_div_u_s(v, a2)
	bU = v - a3*a2 | 48
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(bU)
	Z = Y - 1
	if 9 < uint32(v) {
		v = a3
		Y = Z
		goto Z
	}
	bV = 45
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(bV)
	ab = Z
	goto r
n:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	b0 = 0
	*(*uint8)(unsafe.Add(a, uint32(a7+bZ))) = uint8(b0)
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	a8 = b1
	goto o
}
func Fn6081(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, ag, b, h, c, x, ah, ai, y, aj, z, ak, al, am, an, ao int32
	var ap, q, A, aq, B, C, D, E, F, ar, as, G, H, at, au, av int32
	var I, J, K, i, r, d, aw, ax, ay, az, aA, L, aB, N, aC, aD int32
	var aE, aF, aG, aH, aI, aJ, aK, f, e, aL, O, aM, s, t, P, Q int32
	var R, j, S, k, T, aN, aO, aP, aQ, aR, aS, U, aT, aU, l, aV int32
	var aW, n, aX, V, W, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var a9, u, ba, o, bb, bc, X, Y, bd, Z, be, bf, bg, bh, g, aa int32
	var bi, bj, v, w, ab, bk, bl, bm, ac, ad, ae, af, bn int32
	var bo, bp int64
	_, _, _, _ = ao, aI, aP, a7
	p = 0
	ag = m.G0
	b = ag - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(h-16)))
	if c == p {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if z&64 != 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l2 != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 76
	at = Fn9560(m, q, 8744693, b+32)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == -1 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = 0
	J = av
	K = I
	i = I
m:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if J&16 != 0 {
		goto n
	}
	if r == 0 {
		goto o
	}
	aK = *(*int32)(unsafe.Add(a, uint32(r)))
	f = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f == e {
		goto h
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aL&1 != 0 {
		goto p
	}
	R = f
q:
	j = *(*int32)(unsafe.Add(a, uint32(R)+8))
	S = base.B2i32(j == e)
	if j == e {
		k = S
		goto e
	}
	if j != 0 {
		R = j
		goto q
	}
	k = S
e:
	T = k
r:
	if T != 0 {
		goto h
	}
	if l2 == 0 {
		goto s
	}
t:
	aO = *(*int32)(unsafe.Add(a, _consts[59]))
	aP = Fn9980(m, aO, 8676124, 0)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	return
j:
	x = *(*int32)(unsafe.Add(a, _consts[51]))
	if x != 0 {
		goto u
	}
v:
	y = 0
	Fn11869(m, y, 8491073, y)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
u:
	ah = *(*int32)(unsafe.Add(a, uint32(x)+16))
	ai = *(*int32)(unsafe.Add(a, _consts[59]))
	if ah == ai {
		goto b
	}
	goto v
a:
	return
k:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	al = *(*int32)(unsafe.Add(a, uint32(c)+12))
	am = *(*int32)(unsafe.Add(a, uint32(al)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ak
	an = *(*int32)(unsafe.Add(a, _consts[59]))
	ao = Fn10001(m, an, 0, 9256165, b+48)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
i:
	Fn9525(m, ac, ad, 0, ae, af)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto b
l:
	if q == 0 {
		goto w
	}
	C = l0 + 48
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if D != 8 {
		goto x
	}
	E = C
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	F = q - 1
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if ar&8 != 0 {
		goto z
	}
	G = 0
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	if F != 0 {
		goto B
	}
	H = 0
C:
	J = z
	K = F
	i = H
	goto m
w:
	A = 1
	Fn9524(m, A, -1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	B = 0
	ac = A
	ad = B
	ae = B
	af = p
	goto i
x:
	if D == 1 {
		E = 0
		goto y
	}
	ac = 9
	ad = 1
	ae = 19
	af = C
	goto i
z:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	G = as
	goto A
B:
	H = l0 - -64
	goto C
c:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if a9&4 == 0 {
		goto D
	}
	u = Fn9469(m)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	base.MemoryCopy(m, u, c, int32(156))
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if bb&64 == 0 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = o
	X = u
G:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y != 0 {
		goto H
	}
	Z = 0
I:
	be = *(*int32)(unsafe.Add(a, uint32(h-12)))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn10032(m, X, Z, be, b+56, K, i, bf, 0)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if bh != 10 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if aa == 1 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aa - 1
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
	w = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	bk = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	if ab&65280 == 0 {
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = bl + 1
d:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bm
	bp = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l1))) = bp
	goto b
n:
	if r == 0 {
		goto c
	}
	d = Fn10019(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	az = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	Fn11863(m, 8192, 8600511, b+16)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if L&64 != 0 {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	N = aB - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		goto f
	}
	if L&128 != 0 {
		goto K
	}
	Fn9438(m, d)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
f:
	aD = *(*int32)(unsafe.Add(a, _consts[51]))
	if aD != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	goto c
K:
	Fn27978(m, d)
	a = m.M
	goto f
o:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aE
	aH = *(*int32)(unsafe.Add(a, _consts[59]))
	aI = Fn10001(m, aH, 0, 8491130, b)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
h:
	aR = *(*int32)(unsafe.Add(a, _consts[60]))
	if f != aR {
		goto c
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(h-24))))
	if aS == 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(h-32)))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if U == aU {
		goto c
	}
	l = U + 48
	aV = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	n = aW + 48
	aX = *(*int32)(unsafe.Add(a, uint32(l)+4))
	V = 8388608
	W = aX & V
	aY = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if W != aY&V {
		goto g
	}
	if W != 0 {
		goto L
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l)+68))
	a4 = *(*int32)(unsafe.Add(a, uint32(n)+68))
	if a3 == a4 {
		goto c
	}
g:
	if l2 == 0 {
		goto M
	}
N:
	a6 = *(*int32)(unsafe.Add(a, _consts[59]))
	a7 = Fn9980(m, a6, 8803677, 0)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
p:
	O = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if O == 0 {
		goto O
	}
	aM = *(*int32)(unsafe.Add(a, uint32(f)+288))
	s = aM
	t = O - 1
P:
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	Q = base.B2i32(P == e)
	if P == e {
		k = Q
		goto e
	}
	if t != 0 {
		s = s + 4
		t = t - 1
		goto P
	}
	k = Q
	goto e
O:
	T = 0
	goto r
s:
	Fn9438(m, i)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto t
L:
	aZ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if aZ != a0 {
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if a1 == a2 {
		goto c
	}
	goto g
M:
	Fn9438(m, i)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto N
D:
	X = c
	goto G
E:
	bc = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = bc + 1
	goto F
H:
	bd = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = bd
	goto I
J:
	bo = *(*int64)(unsafe.Add(a, uint32(g)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bo
	Fn9481(m, g)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn6206(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ab, b, s, k, z, ac, ad, A, ae, B, af, ag, ah, ai, aj, ak int32
	var al, am, an, f, ao, ap, C, aq, D, ar, as, g, at, au, E, av int32
	var F, aw, ax, n, ay, c, az, d, aA, aB, aC, aD, aE, e, aF, aG int32
	var G, aH, H, aI, aJ, I, aK, aL, aM, J, aN, h, aO, aP, t, aQ int32
	var aR, K, aS, o, aT, l, aU, L, aV, aW, aX, u, aY, aZ, N, a0 int32
	var v, a1, w, p, O, i, a2, P, a3, x, y, Q, R, S, q, T int32
	var r, U, j, a4, a5, V, a6, W, a7, a8, a9, ba, bb, bc, bd, be int32
	var bf, bg, X, Y, Z, aa, bh int32
	var bi, bj, bk int64
	_, _, _ = aD, a9, bf
	ab = m.G0
	b = ab - 80
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(s-16)))
	if k == 0 {
		goto p
	}
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	if B == 0 {
		goto h
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if af&16 == 0 {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 76
	ah = Fn9556(m, ag, 8389964, b - -64)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == -1 {
		goto q
	}
	g = Fn10019(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g
	Fn11863(m, 8192, 8909315, b+48)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if E&64 != 0 {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	F = av - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	if F != 0 {
		goto d
	}
	if E&128 != 0 {
		goto r
	}
	Fn9438(m, g)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
d:
	ax = *(*int32)(unsafe.Add(a, _consts[51]))
	if ax != 0 {
		goto b
	}
i:
	n = *(*int32)(unsafe.Add(a, uint32(s-12)))
	ay = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	az = m.G0
	d = az - 32
	m.G0 = d
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(n)+17)))
	if aA&16 != 0 {
		goto j
	}
	aB = Fn9565(m, n)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		goto j
	}
c:
	m.G0 = d + 32
b:
	m.G0 = b + 80
	return
p:
	z = *(*int32)(unsafe.Add(a, _consts[51]))
	if z != 0 {
		goto s
	}
t:
	A = 0
	Fn11869(m, A, 8491073, A)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
s:
	ac = *(*int32)(unsafe.Add(a, uint32(z)+16))
	ad = *(*int32)(unsafe.Add(a, _consts[59]))
	if ac == ad {
		goto b
	}
	goto t
a:
	return
h:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aZ != 2 {
		goto u
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if a1 != 8 {
		goto v
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	p = *(*int32)(unsafe.Add(a, uint32(w)+16))
	O = s - 12
	i = *(*int32)(unsafe.Add(a, uint32(O)))
	if p == i {
		goto k
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if a2&1 != 0 {
		goto w
	}
	S = p
x:
	q = *(*int32)(unsafe.Add(a, uint32(S)+8))
	T = base.B2i32(q == i)
	if q == i {
		r = T
		goto e
	}
	if q != 0 {
		S = q
		goto x
	}
	r = T
e:
	U = r
y:
	if U != 0 {
		goto k
	}
	j = Fn10019(m)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	Fn11863(m, 8192, 8910472, b)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if V&64 != 0 {
		goto f
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(j)))
	W = a6 - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = W
	if W != 0 {
		goto f
	}
	if V&128 != 0 {
		goto z
	}
	Fn9438(m, j)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
f:
	a8 = *(*int32)(unsafe.Add(a, _consts[51]))
	if a8 != 0 {
		goto b
	}
k:
	a9 = 25636348
	ba = *(*int32)(unsafe.Add(a, _consts[61]))
	bb = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, _consts[61])) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(w)+20))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+24))
	bf = m.T0[be].(func(*base.Module, int32, int32, int32, int32) int32)(m, w, bc, l0 - -64, k+8)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[61])) = ba
	goto b
q:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 72
	ak = Fn9560(m, aj, 8389319, b+32)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == -1 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+72))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am)+8)))
	switch an - 1 {
	case 0, 7:
		goto i
	default:
	}
	f = Fn10019(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	Fn11863(m, 8192, 8909366, b+16)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if C&64 != 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	D = aq - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D != 0 {
		goto g
	}
	if C&128 != 0 {
		goto A
	}
	Fn9438(m, f)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
g:
	as = *(*int32)(unsafe.Add(a, _consts[51]))
	if as == 0 {
		goto i
	}
	goto b
A:
	Fn27978(m, f)
	a = m.M
	goto g
r:
	Fn27978(m, g)
	a = m.M
	goto d
j:
	aD = 25636348
	aE = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = n
	e = Fn11578(m, n, ay, 1, d+12)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[61])) = aE
	if e == 0 {
		goto c
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if aG != 0 {
		goto B
	}
C:
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(H)+28))
	if aI&33554431 == 0 {
		goto D
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aJ
	bi = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bi
	I = d + 16
	aK = Fn10065(m, H, I, 0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK != 0 {
		h = I
		goto l
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if aM == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	aN = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = aN - 1
	goto c
B:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	aH = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = aH + 1
	goto C
l:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if aO == 0 {
		u = e
		goto m
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aP == 10 {
		goto E
	}
	o = e
F:
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	bj = *(*int64)(unsafe.Add(a, uint32(h)+4))
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = bj
	l = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(l)))
	L = aU - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = L
	if L == 0 {
		goto G
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if aW&-1008 != 0 {
		goto c
	}
	Fn11207(m, l)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto c
D:
	h = c
	goto l
n:
	goto c
m:
	bk = *(*int64)(unsafe.Add(a, uint32(h)))
	aY = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = aY
	*(*int64)(unsafe.Add(a, uint32(u))) = bk
	goto n
E:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	aQ = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if aQ != 0 {
		goto H
	}
	K = t + 8
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(t)+17)))
	if aS == 0 {
		u = K
		goto m
	}
	o = K
	goto F
H:
	Fn10100(m, e, h, 2, 0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto c
G:
	Fn11795(m, l)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto n
o:
	Fn9525(m, X, Y, 0, aa, Z)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto b
u:
	N = 2
	Fn9524(m, N, N)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	v = 0
	X = 1
	Y = v
	Z = v
	aa = v
	goto o
v:
	X = 9
	Y = 1
	Z = l0 + 48
	aa = 18
	goto o
w:
	P = *(*int32)(unsafe.Add(a, uint32(p)+272))
	if P == 0 {
		goto I
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+288))
	x = a3
	y = P - 1
J:
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	R = base.B2i32(Q == i)
	if Q == i {
		r = R
		goto e
	}
	if y != 0 {
		x = x + 4
		y = y - 1
		goto J
	}
	r = R
	goto e
I:
	U = 0
	goto y
z:
	Fn27978(m, j)
	a = m.M
	goto f
}
func Fn9703(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var V, q, W, r, aK, s, aL, aM, X, aN, t, Y, Z, aO, aa, h int32
	var aP, aQ, aR, aS, ab, aT, aU, i, aV, aW, u, v, f, aX, aY, c int32
	var aZ, ac, w, a0, x, a1, a2, ad, a3, ae, af, y, ag, a4, a5, ah int32
	var ai, a6, aj, ak, z, a7, al, j, A, B, C, a8, D, am, an, a9 int32
	var ba, ao, bb, ap, b, E, aq, ar, k, l, as, F, bc, at, bd, G int32
	var be, bf, au, bg, av, aw, bh, bi, bj, H, ax, bk, I, bl, J, bm int32
	var bn, ay, bo, az, aA, aB, bp, bq, br, bs, bt, K, aC, bu, L, bv int32
	var d, g, bw, bx, by, e, n, o, aD, aE, p, bz, bA, bB, bC, aF int32
	var bD, bE, bF, bG, aG, aH, N, bH, O, bI, P, bJ, bK, bL, Q, aI int32
	var bM, bN, bO, R, bP, S, bQ, T, bR, bS, bT, U, aJ, bU, bV int32
	_, _, _, _, _, _, _, _, _, _ = aL, aQ, a1, a9, be, bm, bw, bA, bJ, bR
	V = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if q == V {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(q)+12))
	r = W + 2
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(r) < uint32(aK) {
		t = r
		Y = q
		Z = W
		goto e
	}
	s = r
f:
	aL = Fn11736(m, l0, s, 0)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	aN = *(*int32)(unsafe.Add(a, uint32(X)+12))
	t = s
	Y = X
	Z = aN
e:
	aO = 31520
	*(*uint16)(unsafe.Add(a, uint32(Y+Z)+16)) = uint16(aO)
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = t
	h = t + 1
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aP) <= uint32(h) {
		goto g
	}
	ab = aa
h:
	aT = 10
	*(*uint8)(unsafe.Add(a, uint32(ab+h+15))) = uint8(aT)
	aU = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = h
	i = l2 + 1
	Fn9693(m, l0, i)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aW != 0 {
		goto i
	}
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	if N == 0 {
		goto k
	}
	bH = *(*int32)(unsafe.Add(a, uint32(N)+12))
	O = bH + 1
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(O) < uint32(bI) {
		Q = O
		aI = N
		goto l
	}
	P = O
m:
	bJ = Fn11736(m, l0, P, 0)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = P
	aI = bL
l:
	bM = 10
	*(*uint8)(unsafe.Add(a, uint32(Q+aI+15))) = uint8(bM)
	bN = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bN)+12)) = Q
	Fn9693(m, l0, l2)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	if R == 0 {
		goto n
	}
	bP = *(*int32)(unsafe.Add(a, uint32(R)+12))
	S = bP + 1
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(S) < uint32(bQ) {
		U = S
		aJ = R
		goto o
	}
	T = S
p:
	bR = Fn11736(m, l0, T, 0)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = T
	aJ = bT
o:
	bU = 125
	*(*uint8)(unsafe.Add(a, uint32(U+aJ+15))) = uint8(bU)
	bV = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bV)+12)) = U
	return
d:
	s = 2
	goto f
a:
	return
g:
	aQ = Fn11736(m, l0, h, 0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)))
	ab = aS
	goto h
i:
	u = l1 + 12
	v = V
q:
	f = *(*int32)(unsafe.Add(a, uint32(u)))
	aX = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn9690(m, l0, aX, 0)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	if aZ&32 != 0 {
		goto r
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ak = aj + 16
	z = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	if c == 0 {
		goto s
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	al = c
	j = z
	A = a7
	B = ak
t:
	C = j + A
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(C) < uint32(a8) {
		ap = al
		b = C
		E = j
		aq = A
		ar = B
		goto u
	}
	D = C
	am = j
	an = B
v:
	a9 = Fn11736(m, l0, D, 0)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	bb = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	ap = ao
	b = D
	E = am
	aq = bb
	ar = an
u:
	if E != 0 {
		goto w
	}
x:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = b
	l = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if l == 0 {
		goto y
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if bd == 287 {
		goto z
	}
	J = b + 3
	if uint32(at) <= uint32(J) {
		goto A
	}
	az = k
	aA = b
B:
	aB = aA + az
	bp = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	*(*uint8)(unsafe.Add(a, uint32(aB)+18)) = uint8(bp)
	bq = int32(*(*uint16)(unsafe.Add(a, _consts[63])))
	*(*uint16)(unsafe.Add(a, uint32(aB)+16)) = uint16(bq)
	br = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = J
	Fn9692(m, l0, l, l2+2)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	Fn9693(m, l0, i)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	if K == 0 {
		goto C
	}
	aC = 125
	bu = *(*int32)(unsafe.Add(a, uint32(K)+12))
	L = bu + 1
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(L) < uint32(bv) {
		e = L
		n = aC
		o = K
		goto c
	}
	d = L
	g = aC
b:
	bw = Fn11736(m, l0, d, 0)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = d
	n = g
	o = by
c:
	*(*uint8)(unsafe.Add(a, uint32(e+o+15))) = uint8(n)
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = e
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(v) < uint32(aE-1) {
		goto D
	}
	aG = aE
E:
	aH = v + 1
	if uint32(aH) < uint32(aG) {
		u = u + 4
		v = aH
		goto q
	}
	goto j
r:
	if c == 0 {
		goto F
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	w = ac + 6
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(w) < uint32(a0) {
		ae = c
		af = ac
		y = w
		goto G
	}
	x = w
H:
	a1 = Fn11736(m, l0, x, 0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	ae = ad
	af = a3
	y = x
G:
	ag = ae + af
	a4 = int32(*(*uint16)(unsafe.Add(a, _consts[64])))
	*(*uint16)(unsafe.Add(a, uint32(ag)+20)) = uint16(a4)
	a5 = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = a5
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = y
	ai = *(*int32)(unsafe.Add(a, uint32(f)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	al = ah
	j = a6
	A = y
	B = ai + 16
	goto t
F:
	x = 6
	goto H
s:
	D = z
	am = z
	an = ak
	goto v
w:
	base.MemoryCopy(m, ap+aq+16, ar, E)
	goto x
y:
	as = 59
	F = b + 1
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bc) <= uint32(F) {
		d = F
		g = as
		goto b
	}
	e = F
	n = as
	o = k
	goto c
z:
	G = b + 4
	if uint32(at) <= uint32(G) {
		goto I
	}
	av = k
	aw = b
J:
	*(*int32)(unsafe.Add(a, uint32(aw+av)+16)) = 540949792
	bh = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = G
	bi = *(*int32)(unsafe.Add(a, uint32(l)+8))
	Fn9688(m, l0, bi, 0, i)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	if H == 0 {
		goto K
	}
	ax = 59
	bk = *(*int32)(unsafe.Add(a, uint32(H)+12))
	I = bk + 1
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bl) <= uint32(I) {
		d = I
		g = ax
		goto b
	}
	e = I
	n = ax
	o = H
	goto c
I:
	be = Fn11736(m, l0, G, 0)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	bg = *(*int32)(unsafe.Add(a, uint32(au)+12))
	av = au
	aw = bg
	goto J
K:
	d = 1
	g = 59
	goto b
A:
	bm = Fn11736(m, l0, J, 0)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	bo = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	az = ay
	aA = bo
	goto B
C:
	d = 1
	g = 125
	goto b
D:
	p = e + 1
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bz) <= uint32(p) {
		goto L
	}
	aF = aD
M:
	bD = 10
	*(*uint8)(unsafe.Add(a, uint32(p+aF+15))) = uint8(bD)
	bE = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bE)+12)) = p
	Fn9693(m, l0, i)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aG = bG
	goto E
L:
	bA = Fn11736(m, l0, p, 0)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)))
	aF = bC
	goto M
k:
	P = 1
	goto m
n:
	T = 1
	goto p
}
func Fn10071(m *base.Module, l0 int32) {
	a := m.M
	var c, ad, u, j, ae, af, e, ag, v, ah, ai, aj, w, x, y, o int32
	var ak, p, al, am, b, z, an, ao, ap, f, aq, A, B, C, ar, q int32
	var D, as, k, at, E, au, av, aw, g, ax, F, G, H, ay, r, I int32
	var az, l, aA, J, aB, aC, aD, h, aE, K, L, N, aF, s, O, aG int32
	var n, aH, P, Q, t, aI, aJ, R, aK, S, aL, aM, aN, aO, aP, aQ int32
	var aR, T, aS, U, V, i, aT, W, aU, X, aV, aW, Y, aX, aY, d int32
	var Z, aZ, aa, ab, a0, a1, a2, ac, a3, a4, a5, a6 int32
	var a7, a8, a9, ba int64
	_, _, _ = aY, a0, a4
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	u = ad + 52
	j = u & 255
	ae = *(*int32)(unsafe.Add(a, _consts[66]))
	af = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e = *(*int32)(unsafe.Add(a, uint32(ae+af<<2)))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+44))
	v = j + ag + 3
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ai != 1 {
		goto j
	}
	y = v
k:
	o = y << 4
	ak = *(*int32)(unsafe.Add(a, _consts[67]))
	p = *(*int32)(unsafe.Add(a, _consts[68]))
	if uint32(ak-p) < uint32(o) {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[68])) = p + o
	b = p
	z = 0
m:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	switch u&255 - 1 {
	case 0:
		goto b
	case 1:
		goto c
	case 2:
		goto n
	default:
	}
o:
	Q = l0 + ah
	*(*int32)(unsafe.Add(a, _consts[69])) = b
	t = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if t&1 != 0 {
		goto p
	}
	R = t
q:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aK == 1 {
		goto r
	}
	S = 25641160
s:
	aL = *(*int32)(unsafe.Add(a, uint32(S)))
	Fn11602(m, b, R+aL<<2)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e)+56))
	m.T0[aN].(func(*base.Module, int32, int32))(m, b, Q)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, _consts[70]))
	if aP == b {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, _consts[69])) = l0
	aR = *(*int32)(unsafe.Add(a, _consts[51]))
	if aR == 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(T)+24)))
	if aS == 149 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[71])) = T
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25636712
d:
	U = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if U != 0 {
		goto v
	}
w:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	if aX&4 != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[68])) = b
	return
j:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+60))
	w = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(w) < uint32(j) {
		goto y
	}
	x = j
z:
	y = aj + v - x
	goto k
y:
	x = w
	goto z
l:
	al = Fn10053(m, o)
	a = m.M
	am = m.ExcPending
	if am == 0 {
		b = al
		z = 262144
		goto m
	}
a:
	return
b:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if aB&1 != 0 {
		goto A
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = l0 + aD
B:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if aE == 0 {
		goto C
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if K&65280 == 0 {
		n = h
		goto e
	}
	if K&255 == 10 {
		goto D
	}
	s = h
E:
	O = *(*int32)(unsafe.Add(a, uint32(s)))
	aG = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = aG + 1
	n = s
e:
	aH = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a9 = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a9
	P = aH
F:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	goto o
c:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if au&1 != 0 {
		goto G
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = l0 + aw
H:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ax == 0 {
		goto I
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if F&65280 == 0 {
		l = g
		goto f
	}
	if F&255 == 10 {
		goto J
	}
	r = g
K:
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	az = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = az + 1
	l = r
f:
	aA = *(*int32)(unsafe.Add(a, uint32(l)+8))
	a8 = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a8
	J = aA
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	goto b
n:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+53)))
	if an&1 != 0 {
		goto M
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+32))
	f = l0 + ap
N:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aq == 0 {
		goto O
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if A&65280 == 0 {
		k = f
		goto g
	}
	if A&255 == 10 {
		goto P
	}
	q = f
Q:
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	as = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = as + 1
	k = q
g:
	at = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a7 = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a7
	E = at
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	goto c
M:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+32))
	f = ao
	goto N
O:
	E = 1
	goto R
P:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = B + 8
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(B)+17)))
	if ar == 0 {
		k = C
		goto g
	}
	q = C
	goto Q
G:
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = av
	goto H
I:
	J = 1
	goto L
J:
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	H = G + 8
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(G)+17)))
	if ay == 0 {
		l = H
		goto f
	}
	r = H
	goto K
A:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = aC
	goto B
C:
	P = 1
	goto F
D:
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	N = L + 8
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(L)+17)))
	if aF == 0 {
		n = N
		goto e
	}
	s = N
	goto E
p:
	aI = *(*int32)(unsafe.Add(a, _consts[72]))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI+t)))
	R = aJ
	goto q
r:
	S = 25641164
	goto s
t:
	Fn11604(m, b, Q)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto u
v:
	V = U
	i = b + 48
S:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(i+9))))
	if aT == 0 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	aU = *(*int32)(unsafe.Add(a, uint32(W)))
	X = aU - 1
	*(*int32)(unsafe.Add(a, uint32(W))) = X
	if X != 0 {
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn11795(m, aV)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
h:
	Y = V - 1
	if Y != 0 {
		V = Y
		i = i + 16
		goto S
	}
	goto w
x:
	aY = 25636336
	d = *(*int32)(unsafe.Add(a, _consts[73]))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, _consts[73])) = Z
	ba = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, _consts[68])) = ba
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aa = aZ - d
	if aa == 16384 {
		goto T
	}
	ac = *(*int32)(unsafe.Add(a, _consts[74]))
	if 31 < uint32(ac) {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[75]))
	if aa != a3 {
		goto i
	}
	a4 = 25637460
	a5 = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a5
	*(*int32)(unsafe.Add(a, _consts[74])) = ac + 1
	*(*int32)(unsafe.Add(a, _consts[76])) = d
	return
T:
	ab = *(*int32)(unsafe.Add(a, _consts[77]))
	if uint32(ab) <= 31 {
		goto U
	}
	Fn9438(m, d)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	return
U:
	a0 = 25637468
	a1 = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a1
	*(*int32)(unsafe.Add(a, _consts[77])) = ab + 1
	*(*int32)(unsafe.Add(a, _consts[78])) = d
	return
i:
	Fn9438(m, d)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	return
}
func Fn10313(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var av, f, b, aw, v, Q, R, ax, o, S, T, U, ay, V, c, W int32
	var az, aA, p, aB, q, aC, aD, i, aE, w, aF, aG, d, x, aH, aI int32
	var aJ, aK, j, X, aL, Y, aM, y, z, Z, aN, aa, A, ab, r, s int32
	var aO, ac, aP, aQ, ad, B, ae, C, t, af, aR, aS, aT, ag, aU, aV int32
	var aW, aX, aY, D, aZ, a0, E, ah, a1, F, a2, ai, a3, a4, a5, G int32
	var aj, H, a6, a7, a8, g, a9, ba, I, bb, bc, bd, be, bf, ak, bg int32
	var J, bh, h, K, bi, al, bj, n, bk, L, bl, bm, N, am, bn, k int32
	var bo, bp, bq, br, bs, bt, bu, bv, e, bw, an, ao, ap, bx, O, aq int32
	var by, u, bz, ar, bA, l, bB, as, bC, bD, bE, bF, P, bG, at, bH int32
	var au, bI, bJ, bK int32
	var bL int64
	_, _ = aJ, aW
	av = m.G0
	f = av - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	b = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = l0 + aw
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if Q == 12 {
		goto p
	}
	o = v
	S = Q
q:
	T = S & 255
	if T != 8 {
		goto r
	}
	V = o
s:
	c = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	az = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	p = az + aA
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	if W != aB {
		k = c
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if 16 <= q {
		goto t
	}
	if q < 0 {
		goto u
	}
	if q&4 == 0 {
		k = c
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(p)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(F)+28))
	if a2&33554431 != 0 {
		goto v
	}
	ai = 0
w:
	a3 = *(*int32)(unsafe.Add(a, uint32(F)))
	G = ai
	aj = a3
x:
	H = c + aj
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if a6 == 0 {
		k = c
		goto c
	}
	if G == 0 {
		g = H
		goto g
	}
	a7 = Fn10315(m, G, H, b, f+12, 0, l0)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	e = a7
e:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bw == 0 {
		goto b
	}
	if e == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if an&65280 == 0 {
		u = e
		goto h
	}
	if an&255 == 10 {
		goto y
	}
	O = e
z:
	aq = *(*int32)(unsafe.Add(a, uint32(O)))
	by = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = by + 1
	u = O
h:
	bL = *(*int64)(unsafe.Add(a, uint32(u)))
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ar = l0 + bz
	bA = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = bA
	*(*int64)(unsafe.Add(a, uint32(ar))) = bL
b:
	l = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if l == 0 {
		goto d
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l)))
	as = bB - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = as
	if as == 0 {
		goto A
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bD&-1008 != 0 {
		goto d
	}
	Fn11207(m, l)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
d:
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = l0 + bF
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(P)+9)))
	if bG == 0 {
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(P)))
	bH = *(*int32)(unsafe.Add(a, uint32(at)))
	au = bH - 1
	*(*int32)(unsafe.Add(a, uint32(at))) = au
	if au != 0 {
		goto i
	}
	bI = *(*int32)(unsafe.Add(a, uint32(P)))
	Fn11795(m, bI)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
i:
	bK = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	return bK + 56
c:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	br = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+24))
	bu = m.T0[bt].(func(*base.Module, int32, int32, int32, int32) int32)(m, k, bp, b, bq+br)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	e = bu
	goto e
g:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if a9 == 0 {
		h = g
		goto j
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ba == 10 {
		goto B
	}
	J = g
C:
	bh = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bh
	h = J
j:
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+4))
	al = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if al&65280 == 0 {
		n = h
		goto k
	}
	bj = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = bj + 1
	n = h
k:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bk == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	bl = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	N = l0 + bm
	am = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(N))) = L
	if am&65280 == 0 {
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = bn + 1
	goto b
l:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn10314(m, o, a4, l1, l0)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	e = 25636024
	goto e
p:
	R = *(*int32)(unsafe.Add(a, uint32(v)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(R)+8)))
	o = R
	S = ax
	goto q
r:
	if T != 10 {
		goto l
	}
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(U)+16)))
	if ay != 8 {
		goto l
	}
	V = U + 8
	goto s
t:
	aC = *(*int32)(unsafe.Add(a, uint32(p)+8))
	G = aC
	aj = q
	goto x
u:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 1073741824 <= uint32(aE) {
		goto D
	}
	d = c
	x = W
E:
	aH = *(*int32)(unsafe.Add(a, uint32(x)+204))
	if aH != 0 {
		goto m
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(x)+17)))
	if aI&128 == 0 {
		goto m
	}
	aJ = Fn11534(m, d)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
m:
	j = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if j != 0 {
		goto F
	}
G:
	af = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(af)+204))
	if aR != 0 {
		k = d
		goto c
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(af)+17)))
	if aS&128 == 0 {
		k = d
		goto c
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if aT != 0 {
		goto H
	}
I:
	aV = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aW = Fn11284(m, aV, i, b)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aY == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	E = l0 + a0
	ah = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(E))) = D
	if ah&65280 == 0 {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = a1 + 1
	goto b
D:
	w = Fn11492(m, c)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if w == 0 {
		e = 25636024
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(w)+16))
	d = w
	x = aG
	goto E
a:
	return 0
F:
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if 2 <= uint32(X) {
		goto J
	}
	y = j
K:
	z = *(*int32)(unsafe.Add(a, uint32(y)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(y)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(z+(Z|aN)<<2)))
	if aa == -1 {
		goto L
	}
	A = aa + z
	ab = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if ab == i {
		C = A
		goto n
	}
	r = A
	s = ab
M:
	aO = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if aO != Z {
		goto f
	}
	if s == 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if ac != aP {
		goto f
	}
	aQ = Fn27942(m, s+16, i+16, ac)
	a = m.M
	if aQ == 0 {
		C = r
		goto n
	}
f:
	ad = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if ad == -1 {
		goto N
	}
	B = ad + z
	ae = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if ae != i {
		r = B
		s = ae
		goto M
	}
	C = B
n:
	t = C
o:
	if t != 0 {
		g = t
		goto g
	}
	goto G
J:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aL&64 == 0 {
		goto O
	}
P:
	Y = Fn11278(m, j)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Y
	y = Y
	goto K
O:
	*(*int32)(unsafe.Add(a, uint32(j))) = X - 1
	goto P
L:
	t = 0
	goto o
N:
	t = 0
	goto o
H:
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	aU = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = aU + 1
	goto I
v:
	ai = F
	goto w
B:
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	bb = *(*int32)(unsafe.Add(a, uint32(I)+24))
	if bb != 0 {
		goto Q
	}
	ak = I + 8
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(I)+17)))
	if bg == 0 {
		h = ak
		goto j
	}
	J = ak
	goto C
Q:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	be = Fn10099(m, g, b, 1, int32(uint32(bd)>>31), f+12)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	n = be
	goto k
y:
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	ap = ao + 8
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+17)))
	if bx == 0 {
		u = ap
		goto h
	}
	O = ap
	goto z
A:
	Fn11795(m, l)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn10386(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ai, b, aj, ak, G, H, al, I, f, am, g, an, c, t, j, ao int32
	var J, K, ap, u, aq, ar, as, at, au, v, av, w, aw, L, ax, ay int32
	var az, aA, k, N, aB, O, aC, x, o, y, P, aD, Q, z, R, p int32
	var q, aE, S, aF, aG, T, A, U, B, r, V, aH, aI, C, aJ, aK int32
	var aL, l, aM, aN, s, aO, aP, aQ, aR, aS, W, aT, aU, d, X, Y int32
	var Z, aV, aW, e, aX, aY, aZ, a0, a1, a2, a3, a4, n, a5, a6, aa int32
	var a7, D, ab, a8, a9, h, ba, E, bb, bc, F, ac, bd, i, be, ad int32
	var bf, ae, bg, af, bh, ag, ah, bi int32
	var bj, bk int64
	ai = m.G0
	b = ai - 32
	m.G0 = b
	aj = *(*int32)(unsafe.Add(a, uint32(l4)+40))
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if G != 8 {
		goto p
	}
	I = l0
q:
	f = *(*int32)(unsafe.Add(a, uint32(I)))
	am = *(*int32)(unsafe.Add(a, uint32(f)+16))
	g = aj + ak&-2
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if am == an {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
e:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+36))
	C = m.T0[aI].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, V, 1, g)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if C == 0 {
		goto s
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if aS != 15 {
		W = C
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15
c:
	aT = *(*int32)(unsafe.Add(a, uint32(g)+8))
	d = aT
b:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if X != 12 {
		goto t
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+16)))
	if aX&1 == 0 {
		goto i
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if aY == 10 {
		goto i
	}
	aZ = Fn10377(m, e, l2, b+12, l4)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	h = aZ
d:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if ba == 0 {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	bb = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	F = l4 + bc
	ac = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(F))) = E
	if ac&65280 == 0 {
		goto j
	}
	bd = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = bd + 1
j:
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if i == 0 {
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(i)))
	ad = be - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad == 0 {
		goto u
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if ae == 26 {
		goto v
	}
	ag = i
	ah = ae
w:
	if ah&-1008 != 0 {
		goto f
	}
	Fn11207(m, ag)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
f:
	m.G0 = b + 32
	return
k:
	Fn10314(m, l0, l1, l3, l4)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15
	d = 0
	goto b
p:
	if G != 10 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	if al != 8 {
		goto k
	}
	I = H + 8
	goto q
r:
	c = *(*int32)(unsafe.Add(a, uint32(g)+8))
	t = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if 16 <= t {
		goto x
	}
	if 0 < t {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if k == 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if 2 <= uint32(N) {
		goto y
	}
	x = k
z:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+16))
	P = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(x)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(y+(P|aD)<<2)))
	if Q == -1 {
		goto A
	}
	z = Q + y
	R = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if R == o {
		B = z
		goto l
	}
	p = z
	q = R
B:
	aE = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aE != P {
		goto g
	}
	if q == 0 {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if S != aF {
		goto g
	}
	aG = Fn27942(m, q+16, o+16, S)
	a = m.M
	if aG == 0 {
		B = p
		goto l
	}
g:
	T = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if T == -1 {
		goto C
	}
	A = T + y
	U = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if U != o {
		p = A
		q = U
		goto B
	}
	B = A
l:
	r = B
m:
	if r == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	d = c
	goto b
x:
	j = t + f
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if ao == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	if c == 0 {
		goto D
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if J&7296 == 0 {
		d = c
		goto b
	}
	if J&128 == 0 {
		goto E
	}
F:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if av == 8 {
		goto G
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ay&128 != 0 {
		goto H
	}
	Fn10064(m, c, 8405026)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15
	d = c
	goto b
D:
	d = 0
	goto b
E:
	K = *(*int32)(unsafe.Add(a, _consts[61]))
	if K == 0 {
		goto J
	}
	u = K
K:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if u == aq {
		goto L
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if ar&8 == 0 {
		goto M
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+32))
	at = *(*int32)(unsafe.Add(a, uint32(as)+20))
	au = Fn11543(m, at, u)
	a = m.M
	v = au
n:
	if v != 0 {
		d = c
		goto b
	}
	goto F
J:
	ap = Fn10026(m)
	a = m.M
	u = ap
	goto K
L:
	v = 1
	goto n
M:
	v = 0
	goto n
G:
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	aw = *(*int32)(unsafe.Add(a, uint32(j)+4))
	L = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	if L&65280 == 0 {
		d = c
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = ax + 1
	d = c
	goto b
H:
	Fn10062(m, c)
	a = m.M
	az = m.ExcPending
	if az == 0 {
		goto I
	}
a:
	return
y:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if aB&64 == 0 {
		goto N
	}
O:
	O = Fn11278(m, k)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = O
	x = O
	goto z
N:
	*(*int32)(unsafe.Add(a, uint32(k))) = N - 1
	goto O
A:
	r = 0
	goto m
C:
	r = 0
	goto m
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = W
	goto c
s:
	aK = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+20))
	l = m.T0[aL].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, V, 1, g, b+16)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if l == b+16 {
		goto P
	}
	aR = *(*int32)(unsafe.Add(a, _consts[51]))
	if aR == 0 {
		W = l
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15
	goto c
P:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if aN != 10 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l)))
	aO = *(*int32)(unsafe.Add(a, uint32(s)))
	if aO != 1 {
		goto c
	}
	bj = *(*int64)(unsafe.Add(a, uint32(s)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aP
	*(*int64)(unsafe.Add(a, uint32(l))) = bj
	Fn9481(m, s)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto c
t:
	Y = 25636024
	if X == 15 {
		h = Y
		goto d
	}
	Z = 0
	Fn11869(m, Z, 8492070, Z)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Fn11796(m, b+16)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	h = Y
	goto d
i:
	if d == 0 {
		goto o
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if a1&33554431 == 0 {
		goto o
	}
	a2 = Fn10408(m, d, e, l2, b+12, l4)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	h = a2
	goto d
o:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if a4 != 10 {
		goto Q
	}
	if l2 == e {
		h = e
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l2)))
	a7 = *(*int32)(unsafe.Add(a, uint32(aa)))
	D = aa
	ab = a7 + 1
R:
	*(*int32)(unsafe.Add(a, uint32(D))) = ab
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if a8 != 0 {
		goto S
	}
T:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	h = e
	goto d
Q:
	n = Fn9460(m)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(n))) = 111669149697
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 778
	bk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = a6
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = bk
	D = n
	ab = 2
	goto R
S:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a9
	goto T
u:
	Fn11795(m, i)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto f
v:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if bg&2 == 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(af)+4))
	ag = af
	ah = bh
	goto w
}
func Fn10489(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aO, i, d, aP, b, A, aQ, h, B, aR, aS, j, aT, aU, C, aV int32
	var V, aW, aX, aY, aZ, a0, a1, W, X, a2, Y, a3, a4, a5, a6, D int32
	var a7, a8, E, a9, ba, F, Z, k, aa, G, bb, c, H, ab, ac, ad int32
	var I, ae, af, l, bc, bd, be, bf, bg, bh, p, bi, bj, ag, bk, ah int32
	var ai, bl, aj, bm, e, bn, q, bo, ak, bp, J, K, al, am, an, r int32
	var ao, s, ap, aq, t, bq, br, ar, bs, as, at, bt, au, bu, f, bv int32
	var u, bw, av, bx, L, N, aw, ax, ay, v, az, w, aA, O, n, by int32
	var bz, bA, aB, o, P, bB, bC, Q, bD, bE, aC, aD, g, bF, x, bG int32
	var aE, bH, R, S, aF, aG, aH, y, aI, z, aJ, bI, T, bJ, aK, aL int32
	var bK, U, bL, bM, bN, bO, bP, bQ, bR, bS, aM, bT, aN int32
	var bU, bV int64
	aO = m.G0
	i = aO - 16
	m.G0 = i
	d = l1
r:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b = l0 + aP
	A = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(A) <= uint32(aQ) {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	B = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if B&255 == 11 {
		goto s
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if B&65280 == 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = a8 + 1
a:
	aM = d + 28
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+52)))
	if bT == 64 {
		d = aM
		goto r
	}
	aN = aM
t:
	m.G0 = i + 16
	return aN
k:
	bS = *(*int32)(unsafe.Add(a, uint32(l0)))
	aN = bS
	goto t
d:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+5)))
	if a9&1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	ba = *(*int32)(unsafe.Add(a, uint32(E)+28))
	F = ba + A*20
	Z = F - 12
	k = *(*int32)(unsafe.Add(a, uint32(Z)))
	if k&33554431 == 0 {
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if aa == 10 {
		goto u
	}
	c = b
	H = 0
	ab = aa
v:
	ac = ab & 255
	if int32(uint32(k)>>(uint(ac)%32))&1 != 0 {
		goto a
	}
	if k&29360128 == 0 {
		goto c
	}
	if ac != 8 {
		goto c
	}
	ad = F - 16
	if k&4194304 != 0 {
		goto w
	}
	t = *(*int32)(unsafe.Add(a, uint32(ad)))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if bq&32 != 0 {
		goto x
	}
	au = Fn10044(m, t, 388)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto b
	}
	if au == 0 {
		goto c
	}
	f = au
l:
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(bv)+16))
	if u == f {
		goto a
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if bw&1 != 0 {
		goto y
	}
	ay = u
z:
	v = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	az = base.B2i32(v == f)
	if v == f {
		w = az
		goto e
	}
	if v != 0 {
		ay = v
		goto z
	}
	w = az
e:
	aA = w
A:
	if aA != 0 {
		goto a
	}
c:
	O = *(*int32)(unsafe.Add(a, uint32(Z)))
	if O&4096 != 0 {
		goto B
	}
C:
	if O&32768 == 0 {
		goto f
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bA != 8 {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, _consts[69]))
	if aB == 0 {
		goto g
	}
	o = aB
D:
	P = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(o)+24)))
	if bB == 8 {
		goto E
	}
	if P != 0 {
		aD = P
		goto F
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if Q != 0 {
		goto G
	}
H:
	aC = *(*int32)(unsafe.Add(a, uint32(o)+32))
	if aC != 0 {
		o = aC
		goto D
	}
g:
	aD = 0
F:
	g = aD
I:
	if g == 0 {
		goto f
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(bF)+16))
	if x == g {
		goto a
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if bG&1 != 0 {
		goto J
	}
	aH = x
K:
	y = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	aI = base.B2i32(y == g)
	if y == g {
		z = aI
		goto h
	}
	if y != 0 {
		aH = y
		goto K
	}
	z = aI
h:
	aJ = z
L:
	if aJ != 0 {
		goto a
	}
f:
	if H != 0 {
		goto M
	}
m:
	T = 0
	bJ = *(*int32)(unsafe.Add(a, _consts[69]))
	aK = *(*int32)(unsafe.Add(a, uint32(bJ)+32))
	if aK == T {
		U = T
		goto n
	}
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	if aL == 0 {
		U = T
		goto n
	}
	bK = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	U = int32(uint32(bK) >> 31)
n:
	bL = Fn10057(m, O, c, U, 0)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto b
	}
	if bL != 0 {
		goto a
	}
o:
	Fn10055(m, E, F-20, A, b)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto b
	}
	goto k
s:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aS = *(*int32)(unsafe.Add(a, uint32(h)+12))
	j = aR + aS
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if aT != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	aV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	V = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	if V&65280 != 0 {
		goto O
	}
P:
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+15)) = uint8(aX)
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	a0 = Fn10027(m, b, aZ, i+15)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if a0 != 0 {
		goto Q
	}
	if W&255 != 0 {
		goto d
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+15)))
	if a5&1 != 0 {
		goto d
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = a6
	*(*int64)(unsafe.Add(a, uint32(j))) = bV
	goto d
N:
	bU = *(*int64)(unsafe.Add(a, uint32(j)))
	aU = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aU
	*(*int64)(unsafe.Add(a, uint32(b))) = bU
	goto d
O:
	aW = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = aW + 1
	goto P
b:
	return 0
Q:
	if W&255 == 0 {
		goto p
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	a2 = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = a2 - 1
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	if Y != 0 {
		goto p
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11795(m, a3)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto k
u:
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(G)+16)))
	c = G + 8
	H = G
	ab = bb
	goto v
R:
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+16))
	bP = Fn10069(m, I, bO)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto b
	}
	if bP != 0 {
		goto a
	}
	goto o
w:
	I = *(*int32)(unsafe.Add(a, uint32(ad)))
	if k&524288 != 0 {
		goto R
	}
	ae = *(*int32)(unsafe.Add(a, uint32(I)))
	if ae == 0 {
		goto c
	}
	af = I + 4
	l = af
S:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l+6))))
	if bc&8 != 0 {
		goto T
	}
	p = *(*int32)(unsafe.Add(a, uint32(l)))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if bi&32 != 0 {
		goto U
	}
	aj = Fn10044(m, p, 388)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	if aj == 0 {
		goto i
	}
	e = aj
q:
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(bn)+16))
	if q == e {
		goto a
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if bo&1 != 0 {
		goto V
	}
	an = q
W:
	r = *(*int32)(unsafe.Add(a, uint32(an)+8))
	ao = base.B2i32(r == e)
	if r == e {
		s = ao
		goto j
	}
	if r != 0 {
		an = r
		goto W
	}
	s = ao
j:
	ap = s
X:
	if ap != 0 {
		goto a
	}
i:
	aq = l + 8
	if uint32(aq) < uint32(af+ae<<3) {
		l = aq
		goto S
	}
	goto c
T:
	bd = *(*int32)(unsafe.Add(a, uint32(l)))
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+16))
	bg = Fn10069(m, bd, bf)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	if bg != 0 {
		goto a
	}
	goto i
U:
	bj = *(*int32)(unsafe.Add(a, _consts[79]))
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(int32(uint32(ag-1)>>2)) < uint32(bj) {
		goto Y
	}
Z:
	ai = Fn10036(m, p, 0, 128)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	if ai != 0 {
		e = ai
		goto q
	}
	goto i
Y:
	bk = *(*int32)(unsafe.Add(a, _consts[72]))
	ah = *(*int32)(unsafe.Add(a, uint32(bk+ag)))
	if ah != 0 {
		e = ah
		goto q
	}
	goto Z
V:
	ak = *(*int32)(unsafe.Add(a, uint32(q)+272))
	if ak == 0 {
		goto aa
	}
	bp = *(*int32)(unsafe.Add(a, uint32(q)+288))
	J = bp
	K = ak - 1
ab:
	al = *(*int32)(unsafe.Add(a, uint32(J)))
	am = base.B2i32(al == e)
	if al == e {
		s = am
		goto j
	}
	if K != 0 {
		J = J + 4
		K = K - 1
		goto ab
	}
	s = am
	goto j
aa:
	ap = 0
	goto X
x:
	br = *(*int32)(unsafe.Add(a, _consts[79]))
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(int32(uint32(ar-1)>>2)) < uint32(br) {
		goto ac
	}
ad:
	at = Fn10036(m, t, 0, 128)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto b
	}
	if at != 0 {
		f = at
		goto l
	}
	goto c
ac:
	bs = *(*int32)(unsafe.Add(a, _consts[72]))
	as = *(*int32)(unsafe.Add(a, uint32(bs+ar)))
	if as != 0 {
		f = as
		goto l
	}
	goto ad
y:
	av = *(*int32)(unsafe.Add(a, uint32(u)+272))
	if av == 0 {
		goto ae
	}
	bx = *(*int32)(unsafe.Add(a, uint32(u)+288))
	L = bx
	N = av - 1
af:
	aw = *(*int32)(unsafe.Add(a, uint32(L)))
	ax = base.B2i32(aw == f)
	if aw == f {
		w = ax
		goto e
	}
	if N != 0 {
		L = L + 4
		N = N - 1
		goto af
	}
	w = ax
	goto e
ae:
	aA = 0
	goto A
B:
	n = 0
	by = Fn9626(m, c, n, n, n, n, n)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto b
	}
	if by != 0 {
		goto a
	}
	goto C
E:
	bC = *(*int32)(unsafe.Add(a, uint32(P)+16))
	g = bC
	goto I
G:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if bD != 1 {
		goto g
	}
	bE = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if bE != 0 {
		goto g
	}
	goto H
J:
	aE = *(*int32)(unsafe.Add(a, uint32(x)+272))
	if aE == 0 {
		goto ag
	}
	bH = *(*int32)(unsafe.Add(a, uint32(x)+288))
	R = bH
	S = aE - 1
ah:
	aF = *(*int32)(unsafe.Add(a, uint32(R)))
	aG = base.B2i32(aF == g)
	if aF == g {
		z = aG
		goto h
	}
	if S != 0 {
		R = R + 4
		S = S - 1
		goto ah
	}
	z = aG
	goto h
ag:
	aJ = 0
	goto L
M:
	bI = *(*int32)(unsafe.Add(a, uint32(H)+24))
	if bI != 0 {
		goto o
	}
	goto m
	goto m
}
func Fn10592(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aD, aE, aF, v, aG, aH, aI, aJ, f, aK, aL, aM, j, aN, i, Q int32
	var aO, k, aP, aQ, w, aR, x, aS, aT, b, R, S, aU, y, aV, aW int32
	var T, l, U, V, z, W, X, Y, Z, aa, c, ab, g, ac, ad, ae int32
	var aX, p, aY, e, af, aZ, a0, q, r, a1, a2, A, a3, ag, B, C int32
	var D, ah, ai, aj, E, ak, F, a4, G, H, al, a5, am, I, an, s int32
	var t, a6, ao, a7, a8, ap, J, aq, K, n, a9, ba, ar, as, bb, bc int32
	var bd, be, bf, bg, d, bh, bi, bj, o, at, bk, bl, h, au, av, aw int32
	var bm, L, ax, bn, u, bo, ay, bp, N, O, bq, az, br, bs, P, bt int32
	var aA, bu, aB, bv, bw, bx, aC, by int32
	var bz, bA int64
	aD = m.G0
	m.G0 = aD - 32
	aE = m.G0
	if aE < 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = l0 + aF
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if aG != 8 {
		goto o
	}
	f = *(*int32)(unsafe.Add(a, uint32(v)))
	aK = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	j = aL + aM&-2
	aN = *(*int32)(unsafe.Add(a, uint32(j)))
	if aK != aN {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if 16 <= i {
		ar = i
		goto g
	}
	if 0 < i {
		goto p
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if p == 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = *(*int32)(unsafe.Add(a, uint32(aY)))
	if i != -1 {
		goto q
	}
	G = p
r:
	H = *(*int32)(unsafe.Add(a, uint32(G)+16))
	al = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	am = *(*int32)(unsafe.Add(a, uint32(H+(al|a5)<<2)))
	if am == -1 {
		goto s
	}
	I = am + H
	an = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if an == e {
		K = I
		goto h
	}
	s = I
	t = an
t:
	a6 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if a6 != al {
		goto f
	}
	if t == 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ao != a7 {
		goto f
	}
	a8 = Fn27942(m, t+16, e+16, ao)
	a = m.M
	if a8 == 0 {
		K = s
		goto h
	}
f:
	ap = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if ap == -1 {
		goto u
	}
	J = ap + H
	aq = *(*int32)(unsafe.Add(a, uint32(J)+20))
	if aq != e {
		s = J
		t = aq
		goto t
	}
	K = J
h:
	n = K
i:
	if n == 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ba - n - 2
	h = n
c:
	au = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if au&65280 == 0 {
		u = h
		goto j
	}
	if au&255 == 10 {
		goto v
	}
	L = h
w:
	ax = *(*int32)(unsafe.Add(a, uint32(L)))
	bn = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = bn + 1
	u = L
j:
	bA = *(*int64)(unsafe.Add(a, uint32(u)))
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ay = l0 + bo
	bp = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = bp
	*(*int64)(unsafe.Add(a, uint32(ay))) = bA
b:
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = l0 + bs
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(P)+9)))
	if bt == 0 {
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, uint32(P)))
	bu = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = bu - 1
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	if aB != 0 {
		goto k
	}
	bv = *(*int32)(unsafe.Add(a, uint32(P)))
	Fn11795(m, bv)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto d
	}
k:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)))
	aC = bx + 28
x:
	by = m.G0
	m.G0 = by + 32
	return aC
n:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn9518(m, v, aH)
	a = m.M
	aI = m.ExcPending
	if aI == 0 {
		aJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0+aJ)+8)) = 1
		goto b
	}
d:
	return 0
y:
	*(*int32)(unsafe.Add(a, uint32(o))) = at - 1
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(N)+12))
	az = *(*int32)(unsafe.Add(a, uint32(N)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if az&65280 == 0 {
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = br + 1
	goto b
a:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+20))
	d = m.T0[bg].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, bd, 0, j, l0+be)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto d
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != l0+bi {
		h = d
		goto c
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if bj != 10 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if at != 1 {
		goto y
	}
	bz = *(*int64)(unsafe.Add(a, uint32(o)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bk
	*(*int64)(unsafe.Add(a, uint32(d))) = bz
	Fn9481(m, o)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto d
	}
	goto b
g:
	as = ar + f
	bb = *(*int32)(unsafe.Add(a, uint32(as)+8))
	if bb != 0 {
		h = as
		goto c
	}
	goto a
p:
	Q = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if i&2 != 0 {
		aX = *(*int32)(unsafe.Add(a, uint32(Q)))
		ar = aX
		goto g
	}
	if i&8 == 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(Q)+36))
	k = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(k)+44))
	aQ = *(*int32)(unsafe.Add(a, uint32(k)+60))
	w = (aP+aQ)<<4 + 48
	aR = *(*int32)(unsafe.Add(a, _consts[67]))
	x = *(*int32)(unsafe.Add(a, _consts[68]))
	if uint32(aR-x) < uint32(w) {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[68])) = w + x
	b = x
	R = 2097928
A:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + aU
	y = *(*int32)(unsafe.Add(a, uint32(k)+36))
	if y&1 != 0 {
		goto B
	}
	T = y
C:
	*(*int32)(unsafe.Add(a, _consts[69])) = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = T
	l = *(*int32)(unsafe.Add(a, uint32(k)+60))
	if l == 0 {
		goto l
	}
	U = b + 48
	V = l & 7
	if V == 0 {
		goto D
	}
	z = U
	W = V
E:
	*(*int32)(unsafe.Add(a, uint32(z+8))) = 0
	X = z + 16
	Y = W - 1
	if Y != 0 {
		z = X
		W = Y
		goto E
	}
	Z = X
	aa = l & -8
F:
	if uint32(l) < 8 {
		goto l
	}
	c = Z
	ab = aa
G:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c+120))) = g
	*(*int32)(unsafe.Add(a, uint32(c+104))) = g
	*(*int32)(unsafe.Add(a, uint32(c+88))) = g
	*(*int32)(unsafe.Add(a, uint32(c+72))) = g
	*(*int32)(unsafe.Add(a, uint32(c+56))) = g
	*(*int32)(unsafe.Add(a, uint32(c+40))) = g
	*(*int32)(unsafe.Add(a, uint32(c+24))) = g
	ac = 8
	*(*int32)(unsafe.Add(a, uint32(c+ac))) = g
	ad = ab - ac
	if ad != 0 {
		c = c + 128
		ab = ad
		goto G
	}
l:
	ae = *(*int32)(unsafe.Add(a, uint32(k)+68))
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	aC = ae | 1
	goto x
z:
	aS = Fn10053(m, w)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto d
	}
	b = aS
	R = 2360072
	goto A
B:
	aV = *(*int32)(unsafe.Add(a, _consts[72]))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+y)))
	T = aW
	goto C
D:
	Z = U
	aa = l
	goto F
q:
	af = -2 - i
	aZ = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if uint32(aZ*24) <= uint32(af) {
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	q = a0 + af
	r = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if r == e {
		h = q
		goto c
	}
	if r == 0 {
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if a1 != a2 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(r)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if A != a3 {
		goto e
	}
	ag = 16
	B = 0
	if A == B {
		F = B
		goto m
	}
	C = r + ag
	D = e + ag
	ah = A
H:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if ai == aj {
		goto I
	}
	F = ai - aj
m:
	if F == 0 {
		h = q
		goto c
	}
e:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = -1
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	G = a4
	goto r
I:
	E = 1
	ak = ah - E
	if ak != 0 {
		C = C + E
		D = D + E
		ah = ak
		goto H
	}
	F = B
	goto m
s:
	n = 0
	goto i
u:
	n = 0
	goto i
v:
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	aw = av + 8
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(av)+17)))
	if bm == 0 {
		u = aw
		goto j
	}
	L = aw
	goto w
}
func Fn10595(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aG, aH, f, aI, aJ, aK, j, aL, h, R, aM, k, aN, aO, w, aP int32
	var x, aQ, aR, c, S, T, aS, y, aT, aU, U, l, V, W, z, X int32
	var Y, Z, aa, ab, d, ac, g, ad, ae, af, aV, p, aW, e, ag, aX int32
	var aY, q, r, aZ, a0, A, a1, ah, B, C, D, ai, aj, ak, E, al int32
	var F, a2, G, H, am, a3, an, I, ao, s, t, a4, ap, a5, a6, aq int32
	var J, ar, K, n, a7, a8, as, at, a9, i, au, av, aw, ba, L, ax int32
	var bb, u, bc, ay, bd, be, bf, bg, bh, bi, b, bj, bk, az, aA, aB int32
	var bl, N, aC, bm, v, bn, aD, bo, bp, o, aE, bq, br, O, P, bs int32
	var aF, bt, bu, Q, bv int32
	var bw, bx, by int64
	aG = m.G0
	m.G0 = aG - 32
	aH = m.G0
	if aH < 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	j = aJ + aK&-2
	aL = *(*int32)(unsafe.Add(a, uint32(j)))
	if aI != aL {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if 16 <= h {
		as = h
		goto f
	}
	if 0 < h {
		goto p
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if p == 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = *(*int32)(unsafe.Add(a, uint32(aW)))
	if h != -1 {
		goto q
	}
	G = p
r:
	H = *(*int32)(unsafe.Add(a, uint32(G)+16))
	am = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	an = *(*int32)(unsafe.Add(a, uint32(H+(am|a3)<<2)))
	if an == -1 {
		goto s
	}
	I = an + H
	ao = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if ao == e {
		K = I
		goto g
	}
	s = I
	t = ao
t:
	a4 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if a4 != am {
		goto d
	}
	if t == 0 {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(t)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ap != a5 {
		goto d
	}
	a6 = Fn27942(m, t+16, e+16, ap)
	a = m.M
	if a6 == 0 {
		K = s
		goto g
	}
d:
	aq = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if aq == -1 {
		goto u
	}
	J = aq + H
	ar = *(*int32)(unsafe.Add(a, uint32(J)+20))
	if ar != e {
		s = J
		t = ar
		goto t
	}
	K = J
g:
	n = K
h:
	if n == 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = a8 - n - 2
	i = n
e:
	au = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if au&65280 == 0 {
		u = i
		goto i
	}
	if au&255 == 10 {
		goto v
	}
	L = i
w:
	ax = *(*int32)(unsafe.Add(a, uint32(L)))
	bb = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = bb + 1
	u = L
i:
	bw = *(*int64)(unsafe.Add(a, uint32(u)))
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ay = l0 + bc
	bd = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = bd
	*(*int64)(unsafe.Add(a, uint32(ay))) = bw
	Q = l1 + 28
j:
	bv = m.G0
	m.G0 = bv + 32
	return Q
o:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	be = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+20))
	b = m.T0[bi].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, bf, 0, j, l0+bg)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto k
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b != l0+bk {
		goto x
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if bp != 10 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	aE = *(*int32)(unsafe.Add(a, uint32(o)))
	if aE == 1 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aE - 1
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(O)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(O)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	if aF&65280 == 0 {
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = bt + 1
b:
	bu = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = bu + 28
	goto j
f:
	at = as + f
	a9 = *(*int32)(unsafe.Add(a, uint32(at)+8))
	if a9 == 0 {
		goto a
	}
	i = at
	goto e
p:
	R = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if h&2 != 0 {
		aV = *(*int32)(unsafe.Add(a, uint32(R)))
		as = aV
		goto f
	}
	if h&8 == 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(R)+36))
	k = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(k)+44))
	aO = *(*int32)(unsafe.Add(a, uint32(k)+60))
	w = (aN+aO)<<4 + 48
	aP = *(*int32)(unsafe.Add(a, _consts[67]))
	x = *(*int32)(unsafe.Add(a, _consts[68]))
	if uint32(aP-x) < uint32(w) {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[68])) = w + x
	c = x
	S = 776
A:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	T = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = T
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0 + aS
	y = *(*int32)(unsafe.Add(a, uint32(k)+36))
	if y&1 != 0 {
		goto B
	}
	U = y
C:
	*(*int32)(unsafe.Add(a, _consts[69])) = c
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = U
	l = *(*int32)(unsafe.Add(a, uint32(k)+60))
	if l == 0 {
		goto l
	}
	V = c + 48
	W = l & 7
	if W == 0 {
		goto D
	}
	z = V
	X = W
E:
	*(*int32)(unsafe.Add(a, uint32(z+8))) = 0
	Y = z + 16
	Z = X - 1
	if Z != 0 {
		z = Y
		X = Z
		goto E
	}
	aa = Y
	ab = l & -8
F:
	if uint32(l) < 8 {
		goto l
	}
	d = aa
	ac = ab
G:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d+120))) = g
	*(*int32)(unsafe.Add(a, uint32(d+104))) = g
	*(*int32)(unsafe.Add(a, uint32(d+88))) = g
	*(*int32)(unsafe.Add(a, uint32(d+72))) = g
	*(*int32)(unsafe.Add(a, uint32(d+56))) = g
	*(*int32)(unsafe.Add(a, uint32(d+40))) = g
	*(*int32)(unsafe.Add(a, uint32(d+24))) = g
	ad = 8
	*(*int32)(unsafe.Add(a, uint32(d+ad))) = g
	ae = ac - ad
	if ae != 0 {
		d = d + 128
		ac = ae
		goto G
	}
l:
	af = *(*int32)(unsafe.Add(a, uint32(k)+68))
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	Q = af | 1
	goto j
z:
	aQ = Fn10053(m, w)
	a = m.M
	aR = m.ExcPending
	if aR == 0 {
		c = aQ
		S = 262920
		goto A
	}
k:
	return 0
B:
	aT = *(*int32)(unsafe.Add(a, _consts[72]))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+y)))
	U = aU
	goto C
D:
	aa = V
	ab = l
	goto F
q:
	ag = -2 - h
	aX = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if uint32(aX*24) <= uint32(ag) {
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(p)+16))
	q = aY + ag
	r = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if r == e {
		i = q
		goto e
	}
	if r == 0 {
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(q)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aZ != a0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(r)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if A != a1 {
		goto c
	}
	ah = 16
	B = 0
	if A == B {
		F = B
		goto m
	}
	C = r + ah
	D = e + ah
	ai = A
H:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aj == ak {
		goto I
	}
	F = aj - ak
m:
	if F == 0 {
		i = q
		goto e
	}
c:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = -1
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	G = a2
	goto r
I:
	E = 1
	al = ai - E
	if al != 0 {
		C = C + E
		D = D + E
		ai = al
		goto H
	}
	F = B
	goto m
s:
	n = 0
	goto h
u:
	n = 0
	goto h
v:
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	aw = av + 8
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(av)+17)))
	if ba == 0 {
		u = aw
		goto i
	}
	L = aw
	goto w
x:
	az = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if az&65280 == 0 {
		v = b
		goto n
	}
	if az&255 == 10 {
		goto J
	}
	N = b
K:
	aC = *(*int32)(unsafe.Add(a, uint32(N)))
	bm = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = bm + 1
	v = N
n:
	bx = *(*int64)(unsafe.Add(a, uint32(v)))
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aD = l0 + bn
	bo = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = bo
	*(*int64)(unsafe.Add(a, uint32(aD))) = bx
	goto b
J:
	aA = *(*int32)(unsafe.Add(a, uint32(b)))
	aB = aA + 8
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+17)))
	if bl == 0 {
		v = aB
		goto n
	}
	N = aB
	goto K
y:
	by = *(*int64)(unsafe.Add(a, uint32(o)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bq
	*(*int64)(unsafe.Add(a, uint32(b))) = by
	Fn9481(m, o)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto k
	}
	goto b
	goto b
}
func Fn10799(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aU, n, aV, y, aW, p, W, X, Y, aX, Z, b, i, aa, d, z int32
	var q, aY, A, B, j, ab, C, ac, D, ad, E, ae, af, ag, F, aZ int32
	var ah, G, ai, aj, r, a0, h, s, ak, a1, a2, a3, al, a4, am, a5 int32
	var an, ao, t, a6, a7, ap, H, I, aq, a8, a9, J, K, ba, ar, L int32
	var as, u, v, bb, at, bc, bd, au, N, av, O, P, o, aw, be, bf int32
	var bg, ax, bh, ay, bi, az, aA, w, bj, bk, aB, Q, R, bl, bm, bn int32
	var bo, g, aC, bp, S, aD, bq, br, k, aE, bs, aF, bt, bu, aG, aH int32
	var bv, bw, bx, aI, aJ, by, e, aK, bz, bA, aL, aM, T, bB, bC, bD int32
	var bE, bF, bG, bH, bI, bJ, bK, f, bL, U, bM, bN, bO, bP, bQ, l int32
	var bR, bS, aN, bT, aO, bU, bV, aP, aQ, bW, bX, bY, aR, aS, bZ, x int32
	var b0, b1, c int32
	var V, b2, aT float64
	_, _, _, _, _ = a8, bt, bw, bU, bX
	aU = m.G0
	n = aU - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = l0 + aV
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + aW
	W = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if W != 7 {
		goto v
	}
	Z = p
w:
	b = *(*int32)(unsafe.Add(a, uint32(Z)))
	i = y
x:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if aa != 6 {
		goto y
	}
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	z = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if 57 < z {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if z <= 47 {
		goto z
	}
A:
	A = d + 16
	B = n + 12
	j = 0
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	C = base.B2i32(ab == 45)
	ac = A + C
	D = int32(*(*int8)(unsafe.Add(a, uint32(ac))))
	if base.B2i32(D == 48)&base.B2i32(2 <= uint32(q)) != 0 {
		h = j
		goto c
	}
	ad = q - C
	if 10 < ad {
		h = j
		goto c
	}
	if base.B2i32(ad == 10)&base.B2i32(51 <= D) != 0 {
		h = j
		goto c
	}
	E = D - 48
	*(*int32)(unsafe.Add(a, uint32(B))) = E
	if ab == 45 {
		goto B
	}
	ae = 1
C:
	if q != ae {
		goto D
	}
	r = E
E:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if a0 == 45 {
		goto F
	}
	if r < 0 {
		h = j
		goto c
	}
G:
	h = 1
c:
	if h == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ak = 0
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if a1&4 != 0 {
		goto H
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	an = *(*int32)(unsafe.Add(a, uint32(am+(a5|s)<<2)))
	if an == -1 {
		H = ak
		goto i
	}
	ao = an
I:
	t = ao + am
	a6 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if a6 != s {
		goto n
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if a7 != 0 {
		goto n
	}
	I = t
o:
	g = I
j:
	aC = 1
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if bp&aC == 0 {
		goto J
	}
	if g == 0 {
		l = aC
		goto f
	}
	e = g
K:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aK != 10 {
		goto L
	}
	bL = *(*int32)(unsafe.Add(a, uint32(e)))
	e = bL + 8
	goto K
a:
	m.G0 = n + 16
	return c
g:
	b0 = Fn10119(m, l0, x)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto d
	}
	c = b0
	goto a
M:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aN != 18 {
		goto N
	}
	if l != 0 {
		goto O
	}
	bU = 25491588
	bV = *(*int32)(unsafe.Add(a, _consts[80]))
	aP = bV - 1
	*(*int32)(unsafe.Add(a, _consts[80])) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aP == 0 {
		goto P
	}
Q:
	bW = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if bW == 1 {
		x = aQ
		goto g
	}
	c = aQ
	goto a
p:
	bS = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = bS
	goto a
f:
	bR = *(*int32)(unsafe.Add(a, _consts[51]))
	if bR == 0 {
		goto M
	}
	goto p
q:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if bM&1 == 0 {
		goto R
	}
	bP = Fn10791(m, U, y, l0)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto d
	}
	l = bP
	goto f
v:
	if W != 10 {
		U = p
		goto q
	}
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	Y = X + 8
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(X)+16)))
	if aX != 7 {
		U = Y
		goto q
	}
	Z = Y
	goto w
S:
	bm = Fn10789(m, b, i, l0)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto d
	}
	bo = *(*int32)(unsafe.Add(a, _consts[51]))
	if bo != 0 {
		goto p
	}
	g = bm
	goto j
T:
	bl = *(*int32)(unsafe.Add(a, uint32(i)))
	i = bl + 8
	goto x
U:
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = o
	aw = 0
	be = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if be&4 != 0 {
		goto V
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+12))
	az = *(*int32)(unsafe.Add(a, uint32(ay+(bi|o)<<2)))
	if az == -1 {
		Q = aw
		goto k
	}
	aA = az
W:
	w = aA + ay
	bj = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if bj != o {
		goto r
	}
	bk = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if bk != 0 {
		goto r
	}
	R = w
s:
	g = R
	goto j
y:
	switch aa - 4 {
	case 0:
		goto U
	default:
		goto S
	case 6:
		goto T
	}
e:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aq == 0 {
		goto X
	}
	J = aq
Y:
	K = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(K+(ba|J)<<2)))
	if ar == -1 {
		goto Z
	}
	L = ar + K
	as = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if as == d {
		O = L
		goto t
	}
	u = L
	v = as
aa:
	bb = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if bb != J {
		goto l
	}
	if v == 0 {
		goto l
	}
	at = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if at != bc {
		goto l
	}
	bd = Fn27942(m, v+16, d+16, at)
	a = m.M
	if bd == 0 {
		O = u
		goto t
	}
l:
	au = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if au == -1 {
		goto ab
	}
	N = au + K
	av = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if av != d {
		u = N
		v = av
		goto aa
	}
	O = N
t:
	P = O
u:
	g = P
	goto j
z:
	if z != 45 {
		goto e
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if uint32((aY-58)&255) < 246 {
		goto e
	}
	goto A
B:
	ae = 2
	goto C
D:
	af = C ^ -1 + q
	ag = E
	F = ac + 1
ac:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	ah = (aZ - 48) & 255
	if 9 < uint32(ah) {
		h = j
		goto c
	}
	G = ag*10 + ah
	*(*int32)(unsafe.Add(a, uint32(B))) = G
	ai = 1
	aj = af - ai
	if aj != 0 {
		af = aj
		ag = G
		F = F + ai
		goto ac
	}
	r = G
	goto E
F:
	if r-1 < 0 {
		h = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = 0 - r
	goto G
i:
	I = H
	goto o
H:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(s) < uint32(a2) {
		goto ad
	}
ae:
	I = 0
	goto o
ad:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	al = a3 + s<<4
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(al)+8)))
	if a4 != 0 {
		H = al
		goto i
	}
	goto ae
af:
	H = ak
	goto i
n:
	ap = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if ap != -1 {
		ao = ap
		goto I
	}
	goto af
X:
	a8 = Fn11765(m, d)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	J = a9
	goto Y
Z:
	P = 0
	goto u
ab:
	P = 0
	goto u
k:
	R = Q
	goto s
V:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(o) < uint32(bf) {
		goto ag
	}
ah:
	R = 0
	goto s
ag:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ax = bg + o<<4
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+8)))
	if bh != 0 {
		Q = ax
		goto k
	}
	goto ah
ai:
	Q = aw
	goto k
r:
	aB = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if aB != -1 {
		aA = aB
		goto W
	}
	goto ai
d:
	return 0
J:
	S = 0
	if g == S {
		k = S
		goto m
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if uint32(aD) < 2 {
		k = S
		goto m
	}
	if aD != 10 {
		k = 1
		goto m
	}
	bq = *(*int32)(unsafe.Add(a, uint32(g)))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+16)))
	k = base.B2i32(br != 1)
m:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aE != 18 {
		goto aj
	}
	if k != 0 {
		goto ak
	}
	bt = 25491588
	bu = *(*int32)(unsafe.Add(a, _consts[80]))
	aG = bu - 1
	*(*int32)(unsafe.Add(a, _consts[80])) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aG == 0 {
		goto al
	}
am:
	bv = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if bv == 1 {
		x = aH
		goto g
	}
	c = aH
	goto a
an:
	if k == 0 {
		goto ao
	}
	bw = 25491588
	bx = *(*int32)(unsafe.Add(a, _consts[80]))
	aI = bx - 1
	*(*int32)(unsafe.Add(a, _consts[80])) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aI == 0 {
		goto ap
	}
aq:
	by = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if by == 1 {
		x = aJ
		goto g
	}
	c = aJ
	goto a
aj:
	if aE == 34 {
		goto an
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if k != 0 {
		goto ar
	}
	aF = 2
as:
	*(*int32)(unsafe.Add(a, uint32(l0+bs)+8)) = aF
	c = l1 + 28
	goto a
ar:
	aF = 3
	goto as
ak:
	c = l1 + 56
	goto a
al:
	*(*int32)(unsafe.Add(a, _consts[80])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto am
ao:
	c = l1 + 56
	goto a
ap:
	*(*int32)(unsafe.Add(a, _consts[80])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto aq
L:
	switch aK - 3 {
	case 0:
		goto h
	case 1:
		goto at
	case 2:
		goto au
	case 3:
		goto av
	case 4:
		goto aw
	case 5:
		goto ax
	case 6:
		goto ay
	default:
	}
az:
	f = 0
b:
	l = f ^ 1
	goto f
ay:
	bJ = *(*int32)(unsafe.Add(a, uint32(e)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	f = base.B2i32(bK != 0)
	goto b
ax:
	bE = *(*int32)(unsafe.Add(a, uint32(e)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+20))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if bG == 3283 {
		goto aA
	}
	bH = Fn11660(m, e)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto d
	}
	f = bH
	goto b
aw:
	bC = *(*int32)(unsafe.Add(a, uint32(e)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+24))
	f = base.B2i32(bD != 0)
	goto b
h:
	f = 1
	goto b
av:
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	if 1 < uint32(aM) {
		goto h
	}
	T = 0
	if aM == T {
		f = T
		goto b
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+16)))
	if bB == 48 {
		f = T
		goto b
	}
	goto h
au:
	V = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.F64_ne(V, V) != 0 {
		goto aB
	}
	aT = V
aC:
	if base.F64_ne(aT, float64(0)) != 0 {
		goto h
	}
	goto az
at:
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	f = base.B2i32(bz != 0)
	goto b
aB:
	Fn11636(m, 18)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto d
	}
	b2 = *(*float64)(unsafe.Add(a, uint32(e)))
	aT = b2
	goto aC
aA:
	f = 1
	goto b
R:
	bN = Fn10790(m, U, y, l0)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto d
	}
	l = bN
	goto f
aD:
	if l == 0 {
		goto aE
	}
	bX = 25491588
	bY = *(*int32)(unsafe.Add(a, _consts[80]))
	aR = bY - 1
	*(*int32)(unsafe.Add(a, _consts[80])) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aR == 0 {
		goto aF
	}
aG:
	bZ = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if bZ != 1 {
		c = aS
		goto a
	}
	x = aS
	goto g
N:
	if aN == 34 {
		goto aD
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l != 0 {
		goto aH
	}
	aO = 2
aI:
	*(*int32)(unsafe.Add(a, uint32(l0+bT)+8)) = aO
	c = l1 + 28
	goto a
aH:
	aO = 3
	goto aI
O:
	c = l1 + 56
	goto a
P:
	*(*int32)(unsafe.Add(a, _consts[80])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto Q
aE:
	c = l1 + 56
	goto a
aF:
	*(*int32)(unsafe.Add(a, _consts[80])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto aG
}
func Fn10833(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var X, l, t, u, v, Y, Z, b, o, w, aa, e, x, y, p, ab int32
	var ac, ad, ae, af, ag, ah, ai, aj, z, ak, f, al, am, A, i, B int32
	var an, C, ao, h, ap, D, aq, ar, as, at, q, au, av, aw, E, ax int32
	var g, ay, az, F, j, G, aA, H, aB, r, k, I, aC, aD, aE, J int32
	var aF, aG, aH, aI, n, aJ, aK, K, aL, aM, aN, aO, aP, aQ, aR, L int32
	var N, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, O, P, a3, Q int32
	var R, a4, S, T, a5, a6, a7, U, c, a8, a9, ba, bb, bc, bd, be int32
	var V, W, bf, s, bg, bh, d int32
	var bi, bj, bk, bl int64
	_, _, _, _ = ae, aQ, a1, bd
	X = m.G0
	l = X - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = l0 + t
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if v == 0 {
		goto h
	}
	b = u
	o = v
i:
	if o&255 == 10 {
		goto j
	}
	e = b
	x = o
k:
	y = x & 255
	if y != 7 {
		goto l
	}
	if b != e {
		goto m
	}
	f = Fn9460(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 111669149697
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	am = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
	bi = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = am
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bi
	A = f
	i = f + 8
	B = 2
n:
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	bj = *(*int64)(unsafe.Add(a, uint32(b)))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = l0 + an
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = ao
	*(*int64)(unsafe.Add(a, uint32(C))) = bj
	h = *(*int32)(unsafe.Add(a, uint32(i)))
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(ap) < 2 {
		goto o
	}
	D = Fn11278(m, h)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(i))) = D
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ar&64 != 0 {
		q = D
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = as - 1
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	q = at
e:
	au = Fn11274(m, q, 0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aw)+12)) = au
	d = l1 + 28
c:
	m.G0 = l + 16
	return d
h:
	Fn10097(m, t, l0)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		Z = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
		b = 25636024
		o = Z
		goto i
	}
b:
	return 0
d:
	bg = Fn10119(m, l0, s)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	d = bg
	goto c
p:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if Q == 10 {
		goto q
	}
	S = e
	T = Q
r:
	switch T&255 - 2 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	case 4:
		goto w
	case 5:
		goto x
	case 6:
		goto y
	case 7:
		goto z
	case 8, 9, 13, 15:
		goto A
	case 10:
		goto B
	case 11:
		goto C
	case 12:
		goto D
	case 14:
		goto E
	case 16:
		goto F
	case 17:
		goto G
	default:
		U = 8710061
	}
H:
	c = U
a:
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	Fn11863(m, 2, 8678870, l)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+a9)+8)) = 0
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ba)+12)) = -1
	bb = *(*int32)(unsafe.Add(a, _consts[51]))
	if bb != 0 {
		goto I
	}
	bd = 25491588
	be = *(*int32)(unsafe.Add(a, _consts[80]))
	V = be - 1
	*(*int32)(unsafe.Add(a, _consts[80])) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if V == 0 {
		goto J
	}
K:
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if bf != 1 {
		d = W
		goto c
	}
	s = W
	goto d
L:
	aX = Fn10569(m, e, 1, l1, l0)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[51]))
	if aZ != 0 {
		goto M
	}
	if aX != 0 {
		goto N
	}
	d = l1 + 28
	goto c
f:
	if b != e {
		goto O
	}
	g = Fn9460(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(g))) = 111669149697
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 0
	az = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
	bk = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = az
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bk
	F = g
	j = g + 8
	G = 2
P:
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	bl = *(*int64)(unsafe.Add(a, uint32(b)))
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	H = l0 + aA
	aB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = aB
	*(*int64)(unsafe.Add(a, uint32(H))) = bl
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	k = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if k == 0 {
		n = r
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(I) < 2 {
		n = r
		goto g
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if aC&64 != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = I - 1
	aD = *(*int32)(unsafe.Add(a, uint32(j)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+24))
	J = aE
R:
	aF = Fn11278(m, J)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(aH)+24)) = aF
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	n = aI
g:
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+56))
	K = m.T0[aK].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(K)+24))
	if aM == 0 {
		goto S
	}
	aT = Fn11274(m, K, 0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aV)+12)) = aT
	aW = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = aW + 28
	goto c
j:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	e = w + 8
	x = aa
	goto k
l:
	if y != 8 {
		goto p
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	ab = *(*int32)(unsafe.Add(a, uint32(p)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+256))
	if ac != 0 {
		goto L
	}
	ad = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if uint32(ad) < 1073741824 {
		goto f
	}
	ae = Fn11492(m, p)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, _consts[51]))
	if ag == 0 {
		goto f
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ah&6 != 0 {
		goto T
	}
U:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = aj
	goto c
T:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ai)+8)) = 0
	goto U
m:
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	ak = *(*int32)(unsafe.Add(a, uint32(z)))
	A = z
	i = e
	B = ak + 1
	goto n
o:
	q = h
	goto e
O:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	ax = *(*int32)(unsafe.Add(a, uint32(E)))
	F = E
	j = e
	G = ax + 1
	goto P
Q:
	J = k
	goto R
S:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aN)+12)) = -1
	aO = *(*int32)(unsafe.Add(a, _consts[51]))
	if aO != 0 {
		goto V
	}
	aQ = 25491588
	aR = *(*int32)(unsafe.Add(a, _consts[80]))
	L = aR - 1
	*(*int32)(unsafe.Add(a, _consts[80])) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if L == 0 {
		goto W
	}
X:
	aS = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if aS == 1 {
		s = N
		goto d
	}
	d = N
	goto c
V:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = aP
	goto c
W:
	*(*int32)(unsafe.Add(a, _consts[80])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto X
M:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = a0
	goto c
N:
	a1 = 25491588
	a2 = *(*int32)(unsafe.Add(a, _consts[80]))
	O = a2 - 1
	*(*int32)(unsafe.Add(a, _consts[80])) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if O == 0 {
		goto Y
	}
Z:
	a3 = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if a3 == 1 {
		s = P
		goto d
	}
	d = P
	goto c
Y:
	*(*int32)(unsafe.Add(a, _consts[80])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto Z
F:
	U = 8704188
	goto H
t:
	c = 8779819
	goto a
s:
	c = 8799752
	goto a
A:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	c = 8493834
	goto a
E:
	c = 8894789
	goto a
D:
	c = 8890053
	goto a
x:
	c = 8414624
	goto a
C:
	c = 8837936
	goto a
B:
	c = 8838188
	goto a
z:
	c = 8868385
	goto a
w:
	c = 8757634
	goto a
v:
	c = 8493975
	goto a
u:
	c = 8459706
	goto a
y:
	a5 = *(*int32)(unsafe.Add(a, uint32(S)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	c = a7 + 16
	goto a
q:
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(R)+16)))
	S = R + 8
	T = a4
	goto r
I:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = bc
	goto c
J:
	*(*int32)(unsafe.Add(a, _consts[80])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto K
}
func Fn12443(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var D, af, ag, ah, E, ai, F, b, aj, c, ak, al, am, an, ao, ap int32
	var aq, o, p, ar, as, at, q, G, r, h, H, s, I, J, au, av int32
	var aw, ax, K, ay, L, az, d, N, O, P, j, Q, k, aA, R, S int32
	var t, T, aB, u, aC, aD, e, aE, aF, aG, aH, aI, aJ, aK, v, w int32
	var aL, aM, aN, aO, U, aP, V, aQ, f, W, X, Y, l, Z, n, aR int32
	var aa, ab, x, ac, aS, y, aT, aU, g, aV, aW, aX, aY, aZ, a0, a1 int32
	var z, A, a2, i, a3, a4, a5, a6, B, C, a7, a8, a9, ad, ae int32
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if D == 2 {
		goto u
	}
	if l5 == 0 {
		goto c
	}
	if D != 3 {
		goto c
	}
	if l3 == 0 {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if av != 3 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aw != ax {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if K != 0 {
		goto v
	}
w:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if e != 0 {
		goto x
	}
y:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if w != 0 {
		goto z
	}
A:
	if v != 0 {
		goto B
	}
C:
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = 0
	Fn12410(m, l1)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	return l3
k:
	return ae
b:
	ae = l1
	goto k
u:
	if l3 == 0 {
		goto D
	}
	af = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if af != 2 {
		return 0
	}
D:
	if l4 == 0 {
		goto E
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if ag != 2 {
		return 0
	}
E:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if E != 0 {
		goto F
	}
	F = 0
G:
	b = Fn12444(m, l2, ah, F, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if c != 0 {
		goto H
	}
I:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if p != 0 {
		goto J
	}
K:
	if o != 0 {
		goto L
	}
M:
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = 0
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if l0 != ar {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = l3
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = l4
	if l3 == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = l1
l:
	if l4 != 0 {
		goto Q
	}
R:
	if b == 0 {
		goto b
	}
	if l1 == b {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if q == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(q)+44))
	if b == G {
		goto S
	}
	h = G
T:
	if h == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if H != b {
		h = H
		goto T
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = s
	if s == 0 {
		goto m
	}
	I = h
	J = s
U:
	*(*int32)(unsafe.Add(a, uint32(J)+28)) = I
m:
	Fn12414(m, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
F:
	ai = *(*int32)(unsafe.Add(a, uint32(E)+8))
	F = ai
	goto G
a:
	return 0
H:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ak == 2 {
		goto V
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l1 == an {
		goto W
	}
X:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ap != l1 {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aq
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = 0
	goto I
V:
	al = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if al != l1 {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = am
	goto e
W:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ao
	goto X
J:
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = o
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = p
	goto M
N:
	as = Fn12438(m, l1, l0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as < 0 {
		ae = 0
		goto k
	}
	goto O
P:
	if l2 == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+44)) = l1
	goto l
Q:
	*(*int32)(unsafe.Add(a, uint32(l4)+28)) = l1
	goto R
S:
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(q)+44)) = r
	if r != 0 {
		I = 0
		J = r
		goto U
	}
	goto m
c:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if i == 0 {
		goto n
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if l1 == a3 {
		goto Y
	}
Z:
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if a5 != l1 {
		goto n
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = a6
n:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if C != 0 {
		goto aa
	}
ab:
	if B != 0 {
		goto ac
	}
ad:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if a7 == l0 {
		goto o
	}
	a8 = Fn12438(m, l1, l0)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if 0 <= a8 {
		goto o
	}
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = ad
	*(*int64)(unsafe.Add(a, uint32(l1)+20)) = 0
	return ad
d:
	if l4 == 0 {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if aM != 3 {
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aN != aO {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if U != 0 {
		goto ae
	}
af:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if g != 0 {
		goto ag
	}
ah:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if A != 0 {
		goto ai
	}
aj:
	if z != 0 {
		goto ak
	}
al:
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = 0
	Fn12410(m, l1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	return l4
v:
	ay = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	L = Fn12635(m, ay, K, -1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if L == 0 {
		goto am
	}
	d = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	if d == 0 {
		goto f
	}
	if d == l3+44 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	if N == 0 {
		u = d
		goto p
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)+80))
	if O == 0 {
		u = d
		goto p
	}
	P = -1
	if d == 0 {
		t = P
		goto q
	}
	j = O
an:
	if j == 0 {
		t = P
		goto q
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if Q != 0 {
		goto ao
	}
ap:
	S = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if S != 0 {
		j = S
		goto an
	}
	t = 0
q:
	T = t
aq:
	if T != 0 {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	u = aB
p:
	aC = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[aC].(func(*base.Module, int32))(m, u)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l3)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3)+40)) = L
	goto w
am:
	return 0
ao:
	k = Q
ar:
	if uint32(d) < uint32(k+20) {
		goto as
	}
	aA = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if !(uint32(aA) < uint32(d)) {
		T = 1
		goto aq
	}
as:
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	if R != 0 {
		k = R
		goto ar
	}
	goto ap
x:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aE == 2 {
		goto at
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if l1 == aH {
		goto au
	}
av:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if aJ != l1 {
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aK
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = 0
	goto y
at:
	aF = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if aF != l1 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = aG
	goto g
au:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aI
	goto av
z:
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = v
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = w
	goto C
ae:
	aP = *(*int32)(unsafe.Add(a, uint32(l4)+40))
	V = Fn12635(m, U, aP, -1)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if V == 0 {
		goto aw
	}
	f = *(*int32)(unsafe.Add(a, uint32(l4)+40))
	if f == 0 {
		goto h
	}
	if f == l4+44 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	if W == 0 {
		y = f
		goto r
	}
	X = *(*int32)(unsafe.Add(a, uint32(W)+80))
	if X == 0 {
		y = f
		goto r
	}
	Y = -1
	if f == 0 {
		x = Y
		goto s
	}
	l = X
ax:
	if l == 0 {
		x = Y
		goto s
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if Z != 0 {
		goto ay
	}
az:
	ab = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if ab != 0 {
		l = ab
		goto ax
	}
	x = 0
s:
	ac = x
aA:
	if ac != 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l4)+40))
	y = aS
r:
	aT = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[aT].(func(*base.Module, int32))(m, y)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l4)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(l4)+40)) = V
	goto af
aw:
	return 0
ay:
	n = Z
aB:
	if uint32(f) < uint32(n+20) {
		goto aC
	}
	aR = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if !(uint32(aR) < uint32(f)) {
		ac = 1
		goto aA
	}
aC:
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if aa != 0 {
		n = aa
		goto aB
	}
	goto az
ag:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aV == 2 {
		goto aD
	}
	aY = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if l1 == aY {
		goto aE
	}
aF:
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if a0 != l1 {
		goto i
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = a1
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = 0
	goto ah
aD:
	aW = *(*int32)(unsafe.Add(a, uint32(g)+44))
	if aW != l1 {
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = aX
	goto i
aE:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aZ
	goto aF
ai:
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = z
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = A
	goto al
Y:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = a4
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = B
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = C
	goto ad
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = l3
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = l4
	if l3 == 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = l1
	if l4 == 0 {
		goto j
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l4)+28)) = l1
	goto b
j:
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = l1
	goto b
aG:
	if l2 != 0 {
		goto aH
	}
	if l4 != 0 {
		goto t
	}
	goto b
aH:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = l1
	if l4 != 0 {
		goto t
	}
	goto j
	goto j
}
func Fn12584(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aR, b, V, W, v, aS, l, aT, X, Y, Z, aa, ab, ac, ad, ae int32
	var j, af, n, w, k, d, x, q, ag, y, ah, ai, aU, z, aV, e int32
	var o, r, s, aW, aX, aY, aj, aZ, A, a0, ak, a1, a2, al, a3, am int32
	var a4, B, g, a5, a6, an, ao, a7, c, C, ap, D, E, aq, ar, f int32
	var F, as, a8, at, au, G, av, aw, H, ax, ay, I, az, aA, J, aB int32
	var aC, K, aD, aE, L, aF, N, aG, h, i, a9, aH, aI, aJ, p, aK int32
	var t, aL, O, aM, ba, aN, bb, P, bc, bd, be, u, Q, aO, aP, R int32
	var aQ, S, T, bf, U int32
	_ = a7
	aR = m.G0
	b = aR - 16
	m.G0 = b
	if l1&1 != 0 {
		goto o
	}
	V = 23248016
p:
	if l1&4 != 0 {
		v = V
		goto h
	}
	if l1&8 != 0 {
		v = 23248144
		goto h
	}
	if l1&1 != 0 {
		goto q
	}
	W = 23248400
r:
	v = W
h:
	aS = *(*int32)(unsafe.Add(a, _consts[83]))
	l = m.T0[aS].(func(*base.Module, int32) int32)(m, 51)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto c
	}
	if l == 0 {
		U = 0
		goto d
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if X == 0 {
		goto s
	}
	Y = b + 14
	Z = b + 13
	aa = b + 12
	ab = b + 11
	ac = b + 10
	ad = b + 9
	ae = b + 8
	j = l0
	af = X
	n = l
	w = l
	k = 50
t:
	d = 0
	x = af
	q = -1
u:
	if 0 <= base.I32_extend8_s(x) {
		goto v
	}
	if l1&2 != 0 {
		goto w
	}
	ah = q
x:
	ai = 1
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(j+d+ai))))
	d = d + ai
	x = aU
	q = ah
	goto u
o:
	V = 23247888
	goto p
q:
	W = 23248272
	goto r
d:
	m.G0 = b + 16
	return U
c:
	return 0
e:
	bf = 0
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(bf)
	U = S
	goto d
s:
	S = l
	T = l
	goto e
y:
	S = u
	T = R
	goto e
i:
	O = d + p
	aM = w - n
	if uint32(k-aM) < uint32(O) {
		goto z
	}
	u = n
	Q = w
	aO = k
A:
	if d != 0 {
		goto B
	}
C:
	aP = d + Q
	if p != 0 {
		goto D
	}
E:
	R = aP + p
	if aL != 0 {
		S = u
		T = R
		goto e
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aQ != 0 {
		j = t
		af = aQ
		n = u
		w = R
		k = aO
		goto t
	}
	goto y
j:
	p = aH
	aK = aJ
	t = aI
	aL = 0
	goto i
F:
	*(*int32)(unsafe.Add(a, uint32(b))) = 4
	e = j + d
	if e == 0 {
		goto k
	}
	if b == 0 {
		goto k
	}
	o = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	r = o & 255
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 0 <= o {
		goto G
	}
	if s < 2 {
		goto a
	}
	aW = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	if -65 < aW {
		goto a
	}
	if uint32(o) <= 4294967263 {
		goto H
	}
	if s == 2 {
		goto a
	}
	aY = int32(*(*int8)(unsafe.Add(a, uint32(e)+2)))
	if -65 < aY {
		goto a
	}
	if uint32(o) <= 4294967279 {
		goto I
	}
	if uint32(s) < 4 {
		goto a
	}
	a1 = int32(*(*int8)(unsafe.Add(a, uint32(e)+3)))
	if -65 < a1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 4
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	al = r<<18&1835008 | a2&63<<12
	if uint32(al-1114112) < 4293918720 {
		goto a
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	am = 63
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	g = a3&am | a4&am<<6 | al
f:
	a5 = 120
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(a5)
	a6 = 8998
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(a6)
	an = 65533
	if g&2147483646 == 65534 {
		goto J
	}
	ao = g
K:
	a7 = base.B2i32(g < 0)
	if g < 0 {
		goto L
	}
	c = ao
M:
	C = c & 65280
	if C != 0 {
		goto N
	}
	ap = 0
O:
	D = c & 16711680
	if D != 0 {
		goto P
	}
	E = ap
Q:
	if C != 0 {
		goto R
	}
	aq = c
S:
	if D != 0 {
		goto T
	}
	ar = aq
U:
	if ar&15790320 != 0 {
		goto V
	}
	f = E
W:
	F = int32(uint32(c)>>(uint(f)%32)) & 15
	if uint32(F) < 10 {
		goto X
	}
	as = F + 55
Y:
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(as)
	a8 = *(*int32)(unsafe.Add(a, uint32(b)))
	if g < 0 {
		goto Z
	}
	at = a8
aa:
	if f == 0 {
		h = b + 7
		i = ae
		goto b
	}
	au = f - 4
	G = int32(uint32(c)>>(uint(au)%32)) & 15
	if uint32(G) < 10 {
		goto ab
	}
	av = G + 55
ac:
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(av)
	if au == 0 {
		h = ae
		i = ad
		goto b
	}
	aw = f - 8
	H = int32(uint32(c)>>(uint(aw)%32)) & 15
	if uint32(H) < 10 {
		goto ad
	}
	ax = H + 55
ae:
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(ax)
	if aw == 0 {
		h = ad
		i = ac
		goto b
	}
	ay = f - 12
	I = int32(uint32(c)>>(uint(ay)%32)) & 15
	if uint32(I) < 10 {
		goto af
	}
	az = I + 55
ag:
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(az)
	if ay == 0 {
		h = ac
		i = ab
		goto b
	}
	aA = f - 16
	J = int32(uint32(c)>>(uint(aA)%32)) & 15
	if uint32(J) < 10 {
		goto ah
	}
	aB = J + 55
ai:
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(aB)
	if aA == 0 {
		h = ab
		i = aa
		goto b
	}
	aC = f - 20
	K = int32(uint32(c)>>(uint(aC)%32)) & 15
	if uint32(K) < 10 {
		goto aj
	}
	aD = K + 55
ak:
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(aD)
	if aC == 0 {
		h = aa
		i = Z
		goto b
	}
	aE = f - 24
	L = int32(uint32(c)>>(uint(aE)%32)) & 15
	if uint32(L) < 10 {
		goto al
	}
	aF = L + 55
am:
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(aF)
	if aE == 0 {
		h = Z
		i = Y
		goto b
	}
	N = int32(uint32(c)>>(uint(f-28)%32)) & 15
	if uint32(N) < 10 {
		goto an
	}
	aG = N + 55
ao:
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(aG)
	h = Y
	i = b + 15
b:
	a9 = 59
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(a9)
	aH = h - b - 2
	aI = d + (j + at)
	aJ = b + 4
	goto j
l:
	aV = int32(*(*int8)(unsafe.Add(a, uint32(z)+uint32(_consts[84]))))
	aH = aV
	aI = j + d + 1
	aJ = z + 23248529
	goto j
w:
	if q < 0 {
		goto F
	}
	z = q
	goto l
v:
	ag = x & 255
	y = int32(*(*int8)(unsafe.Add(a, uint32(v+ag))))
	if y < 0 {
		ah = y
		goto x
	}
	if ag != 0 {
		z = y
		goto l
	}
	p = 0
	aK = 9355702
	t = j + d
	aL = 1
	goto i
g:
	g = B
	goto f
m:
	B = -1
	goto g
a:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	goto m
k:
	if b == 0 {
		goto m
	}
	goto a
G:
	if s <= 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	g = r
	goto f
H:
	if uint32(o) < 4294967234 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	g = r<<6&1984 | aX&63
	goto f
I:
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	aj = r << 12 & 61440
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	A = aj | aZ&63<<6
	if uint32(A) < 2048 {
		goto a
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	ak = A | a0&63
	if uint32(A) < 55296 {
		B = ak
		goto g
	}
	if uint32(aj) < 57344 {
		goto a
	}
	B = ak
	goto g
J:
	ao = an
	goto K
L:
	c = an
	goto M
N:
	ap = 8
	goto O
P:
	E = 16
	goto Q
R:
	aq = C
	goto S
T:
	ar = D
	goto U
V:
	f = E | 4
	goto W
X:
	as = F | 48
	goto Y
Z:
	at = 1
	goto aa
ab:
	av = G | 48
	goto ac
ad:
	ax = H | 48
	goto ae
af:
	az = I | 48
	goto ag
ah:
	aB = J | 48
	goto ai
aj:
	aD = K | 48
	goto ak
al:
	aF = L | 48
	goto am
an:
	aG = N | 48
	goto ao
z:
	if k < 0 {
		goto n
	}
	if uint32(k^2147483647) < uint32(O) {
		goto n
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	aN = (O + k) << (uint(base.B2i32(ba != 0)) % 32)
	bb = *(*int32)(unsafe.Add(a, _consts[85]))
	P = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, n, int32(int64(aN)+int64(int32(1))))
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto c
	}
	if P != 0 {
		goto ap
	}
n:
	bd = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[bd].(func(*base.Module, int32))(m, n)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto c
	}
	U = 0
	goto d
ap:
	u = P
	Q = P + aM
	aO = aN
	goto A
B:
	base.MemoryCopy(m, Q, j, d)
	goto C
D:
	base.MemoryCopy(m, aP, aK, p)
	goto E
}
func Fn13189(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, bd, be, e, P, d, at, bf, bg, Q, bh, R, au, bi, av, aw int32
	var ax, bj, h, bk, F, bl, bm, bn, bo, bp, z, bq, br, bs, bt, bu int32
	var ay, bv, bw, s, bx, by, bz, bA, bB, bC, bD, bE, G, bF, bG, bH int32
	var bI, bJ, bK, bL, bM, bN, az, bO, H, I, aA, bP, A, f, bQ, aB int32
	var aC, i, S, aD, T, aE, bR, U, aF, bS, aG, p, t, u, aH, V int32
	var J, aI, j, B, W, bT, X, aJ, Y, b, K, bU, Z, aK, q, aL int32
	var bV, bW, C, g, bX, aM, aN, k, aa, aO, ab, aP, bY, ac, aQ, bZ int32
	var aR, r, v, w, aS, ad, L, aT, l, D, ae, b0, af, aU, ag, c int32
	var E, aV, b1, b2, b3, b4, aW, b5, N, b6, b7, b8, ah, aX, b9, ca int32
	var ai, cb, O, cc, cd, ce, cf, x, aj, ak, al, aY, cg, aZ, y, a0 int32
	var ch, a1, a2, a3, ci, am, an, ao, a4, a5, a6, cj, ck, cl, ap, a7 int32
	var aq, a8, ar, a9, ba, bb, cm, cn, co, as, bc, cp, cq, cr, cs, ct int32
	var cu, cv, cw, n int32
	o = 0
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch bd - 1 {
	case 0, 8:
		goto t
	default:
		n = o
	}
d:
	return n
t:
	be = *(*int32)(unsafe.Add(a, uint32(l2)))
	switch be - 1 {
	case 0, 8:
	default:
		n = o
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if e == 0 {
		n = o
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if P <= 0 {
		n = o
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if d == 0 {
		n = o
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if at <= 0 {
		n = o
		goto d
	}
	if l3 == 0 {
		goto u
	}
v:
	ax = 0
	bj = *(*int32)(unsafe.Add(a, _consts[83]))
	h = m.T0[bj].(func(*base.Module, int32) int32)(m, P<<2)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if h == 0 {
		goto w
	}
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	bp = *(*int32)(unsafe.Add(a, _consts[83]))
	z = m.T0[bp].(func(*base.Module, int32) int32)(m, bo<<2)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if z == 0 {
		goto x
	}
	bu = *(*int32)(unsafe.Add(a, uint32(e)))
	ay = bu << 2
	if ay != 0 {
		goto y
	}
z:
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	bw = *(*int32)(unsafe.Add(a, _consts[83]))
	s = m.T0[bw].(func(*base.Module, int32) int32)(m, bv<<2)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if s == 0 {
		goto A
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	bE = *(*int32)(unsafe.Add(a, _consts[83]))
	G = m.T0[bE].(func(*base.Module, int32) int32)(m, bD<<2)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if G == 0 {
		goto B
	}
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	az = bN << 2
	if az != 0 {
		goto C
	}
D:
	bO = *(*int32)(unsafe.Add(a, uint32(e)))
	if bO <= 0 {
		aq = ax
		goto l
	}
	H = 0
E:
	I = H << 2
	aA = z + I
	bP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	A = *(*int32)(unsafe.Add(a, uint32(bP+I)))
	f = 0
	if A == f {
		b = f
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if bQ != 9 {
		goto F
	}
	aB = Fn12466(m, A)
	a = m.M
	if aB != 0 {
		i = aB
		goto m
	}
	aC = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if aC == 0 {
		b = f
		goto b
	}
	i = aC
m:
	S = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if 18 < uint32(S) {
		b = f
		goto b
	}
	aD = int32(1) << (uint(S) % 32)
	if aD&408 == 0 {
		goto G
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)+40))
	if U == 0 {
		b = f
		goto b
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if aF == 0 {
		b = f
		goto b
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(U)+1)))
	K = bS<<8 | aF
f:
	*(*int32)(unsafe.Add(a, uint32(aA))) = K
	bU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < bU {
		goto H
	}
I:
	a1 = H + 1
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a1 < a2 {
		H = a1
		goto E
	}
	am = a2
	an = 0
J:
	if am <= 0 {
		aq = an
		goto l
	}
	ao = h
	a4 = 0
	a5 = am
K:
	a6 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if a6 != 0 {
		goto L
	}
	ap = a5
M:
	a7 = a4 + 1
	if a7 < ap {
		ao = ao + 4
		a4 = a7
		a5 = ap
		goto K
	}
	aq = an
l:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < a8 {
		goto N
	}
O:
	cp = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[cp].(func(*base.Module, int32))(m, h)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[cr].(func(*base.Module, int32))(m, s)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[ct].(func(*base.Module, int32))(m, z)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[cv].(func(*base.Module, int32))(m, G)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	n = aq
	goto d
u:
	bf = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Q = o
P:
	bh = *(*int32)(unsafe.Add(a, uint32(bg+Q<<2)))
	R = bf
	au = at
Q:
	bi = *(*int32)(unsafe.Add(a, uint32(R)))
	if bi != bh {
		goto R
	}
	return 1
S:
	aw = Q + 1
	if aw != P {
		Q = aw
		goto P
	}
	goto v
R:
	av = au - 1
	if av != 0 {
		R = R + 4
		au = av
		goto Q
	}
	goto S
a:
	return 0
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if F == 0 {
		n = ax
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, uint32(F)+132))
	bm = *(*int32)(unsafe.Add(a, uint32(F)+128))
	Fn12202(m, bl, 0, bm, 12, F+136)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	return 0
x:
	Fn13161(m, l0)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[bs].(func(*base.Module, int32))(m, h)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	return 0
y:
	base.MemoryFill(m, h, int32(0), ay)
	goto z
A:
	Fn13161(m, l0)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[bz].(func(*base.Module, int32))(m, z)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[bB].(func(*base.Module, int32))(m, h)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	return 0
B:
	Fn13161(m, l0)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[bH].(func(*base.Module, int32))(m, z)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[bJ].(func(*base.Module, int32))(m, h)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[bL].(func(*base.Module, int32))(m, s)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	return 0
C:
	base.MemoryFill(m, s, int32(0), az)
	goto D
n:
	ci = *(*int32)(unsafe.Add(a, uint32(e)))
	am = ci
	an = a3
	goto J
T:
	a3 = y ^ l3
	goto n
b:
	K = b
	goto f
F:
	i = A
	goto m
U:
	aG = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if aG == 0 {
		b = f
		goto b
	}
	p = aG
	t = f
	u = 2
o:
	aH = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if 1 < uint32(aH-3) {
		j = t
		B = u
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(p)+40))
	if V == 0 {
		j = t
		B = u
		goto g
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if J == 0 {
		j = t
		B = u
		goto g
	}
	if u == 1 {
		goto V
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(V)+1)))
	if aI != 0 {
		goto W
	}
	j = J
	B = 1
g:
	W = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if W == 0 {
		goto p
	}
	switch aH - 5 {
	case 0, 9:
		goto p
	default:
	}
	bT = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if bT != 17 {
		p = W
		t = j
		u = B
		goto o
	}
p:
	if p == i {
		b = j
		goto b
	}
	X = p
X:
	aJ = *(*int32)(unsafe.Add(a, uint32(X)+24))
	if aJ != 0 {
		p = aJ
		t = j
		u = B
		goto o
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)+20))
	if Y == 0 {
		b = j
		goto b
	}
	if Y != i {
		X = Y
		goto X
	}
	b = j
	goto b
G:
	if aD&6 != 0 {
		goto U
	}
	if S != 18 {
		b = f
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if T == 0 {
		b = f
		goto b
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if aE == 0 {
		b = f
		goto b
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(T)+1)))
	K = bR<<8 | aE
	goto f
W:
	b = aI<<8 | J
	goto b
V:
	K = J<<8 + t
	goto f
H:
	Z = h + I
	aK = 0
	q = aK
	aL = aK
Y:
	if H != 0 {
		goto Z
	}
	bW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	C = *(*int32)(unsafe.Add(a, uint32(bW+q)))
	g = 0
	if C == g {
		c = g
		goto c
	}
	bX = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if bX != 9 {
		goto aa
	}
	aM = Fn12466(m, C)
	a = m.M
	if aM != 0 {
		k = aM
		goto q
	}
	aN = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if aN == 0 {
		c = g
		goto c
	}
	k = aN
q:
	aa = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if 18 < uint32(aa) {
		c = g
		goto c
	}
	aO = int32(1) << (uint(aa) % 32)
	if aO&408 == 0 {
		goto ab
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)+40))
	if ac == 0 {
		c = g
		goto c
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if aQ == 0 {
		c = g
		goto c
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+1)))
	E = bZ<<8 | aQ
h:
	*(*int32)(unsafe.Add(a, uint32(q+G))) = E
	aV = E
ac:
	b1 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if aV != b1 {
		goto ad
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if b2 != 0 {
		goto i
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3+I)))
	aW = Fn12456(m, b4)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aW
	if aW != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if N == 0 {
		goto i
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(N)+132))
	b7 = *(*int32)(unsafe.Add(a, uint32(N)+128))
	Fn12202(m, b6, 0, b7, 12, N+136)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
i:
	ah = q + s
	aX = *(*int32)(unsafe.Add(a, uint32(ah)))
	if aX != 0 {
		x = aX
		goto j
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(b9+q)))
	ai = Fn12456(m, ca)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	if ai != 0 {
		x = ai
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if O == 0 {
		goto ae
	}
	cc = *(*int32)(unsafe.Add(a, uint32(O)+132))
	cd = *(*int32)(unsafe.Add(a, uint32(O)+128))
	Fn12202(m, cc, 0, cd, 12, O+136)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ah)))
	x = cf
j:
	aj = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aj == x {
		goto af
	}
	if aj == 0 {
		goto ag
	}
	if x == 0 {
		goto ah
	}
	ak = aj
	al = x
ai:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if aY != cg {
		goto aj
	}
	aZ = 1
	if aY != 0 {
		ak = ak + aZ
		al = al + aZ
		goto ai
	}
	y = 1
e:
	if y != l3 {
		goto T
	}
ak:
	a0 = aL + 1
	ch = *(*int32)(unsafe.Add(a, uint32(d)))
	if a0 < ch {
		q = q + 4
		aL = a0
		goto Y
	}
	goto I
Z:
	bV = *(*int32)(unsafe.Add(a, uint32(q+G)))
	aV = bV
	goto ac
c:
	E = c
	goto h
aa:
	k = C
	goto q
al:
	aR = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if aR == 0 {
		c = g
		goto c
	}
	r = aR
	v = g
	w = 2
r:
	aS = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if 1 < uint32(aS-3) {
		l = v
		D = w
		goto k
	}
	ad = *(*int32)(unsafe.Add(a, uint32(r)+40))
	if ad == 0 {
		l = v
		D = w
		goto k
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if L == 0 {
		l = v
		D = w
		goto k
	}
	if w == 1 {
		goto am
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+1)))
	if aT != 0 {
		goto an
	}
	l = L
	D = 1
k:
	ae = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if ae == 0 {
		goto s
	}
	switch aS - 5 {
	case 0, 9:
		goto s
	default:
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if b0 != 17 {
		r = ae
		v = l
		w = D
		goto r
	}
s:
	if r == k {
		c = l
		goto c
	}
	af = r
ao:
	aU = *(*int32)(unsafe.Add(a, uint32(af)+24))
	if aU != 0 {
		r = aU
		v = l
		w = D
		goto r
	}
	ag = *(*int32)(unsafe.Add(a, uint32(af)+20))
	if ag == 0 {
		c = l
		goto c
	}
	if ag != k {
		af = ag
		goto ao
	}
	c = l
	goto c
ab:
	if aO&6 != 0 {
		goto al
	}
	if aa != 18 {
		c = g
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if ab == 0 {
		c = g
		goto c
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if aP == 0 {
		c = g
		goto c
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+1)))
	E = bY<<8 | aP
	goto h
an:
	c = aT<<8 | L
	goto c
am:
	E = L<<8 + v
	goto h
ad:
	if l3 == 0 {
		goto ak
	}
	a3 = 1
	goto n
ae:
	x = 0
	goto j
af:
	y = 1
	goto e
ag:
	y = 0
	goto e
ah:
	y = 0
	goto e
aj:
	y = 0
	goto e
L:
	cj = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[cj].(func(*base.Module, int32))(m, a6)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(e)))
	ap = cl
	goto M
N:
	ar = s
	a9 = 0
	ba = a8
ap:
	bb = *(*int32)(unsafe.Add(a, uint32(ar)))
	if bb != 0 {
		goto aq
	}
	as = ba
ar:
	bc = a9 + 1
	if bc < as {
		ar = ar + 4
		a9 = bc
		ba = as
		goto ap
	}
	goto O
aq:
	cm = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[cm].(func(*base.Module, int32))(m, bb)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(d)))
	as = co
	goto ar
}
func Fn14041(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, bx, l, r, by, bz, aA, bA, J, bB, bC, aB, bD, aC, aD, bE int32
	var n, aE, c, K, aF, aG, s, aH, o, t, u, i, L, N, O, aI int32
	var bF, v, bG, bH, p, bI, bJ, bK, bL, P, Q, R, aJ, aK, w, S int32
	var b, T, bM, bN, aL, U, V, bO, aM, aN, W, X, Y, bP, aO, bQ int32
	var Z, x, aP, aQ, aR, aa, aS, aT, ab, ac, aU, aV, ad, ae, aW, af int32
	var ag, aX, ah, ai, aY, aZ, a0, a1, a2, a3, a4, a5, bR, aj, a6, a7 int32
	var ak, a8, al, am, a9, an, ao, ba, ap, aq, bb, bc, y, z, bS, bd int32
	var be, bT, q, ar, as, bf, bU, bg, f, e, at, bh, bi, bj, au, av int32
	var bV, bW, aw, bk, bl, bm, bn, ax, ay, az, A, B, bo, bX, C, bY int32
	var bZ, b0, b1, b2, b3, b4, bp, bq, br, D, b5, E, b6, b7, b8, bs int32
	var b9, F, G, H, I, ca, cb, bt, cc, g, h, bu, bv, cd, bw, j int32
	var k, ce int32
	d = 0
	bx = m.G0
	l = bx - 32
	m.G0 = l
	r = Fn27955(m, l2)
	a = m.M
	if 2147483647 <= uint32(r) {
		goto q
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if uint32((J-48)&255) <= 2 {
		goto r
	}
	Fn14959(m)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	Fn14960(m, 8976585, 79, 9029098)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	bs = 0
	Fn14961(m, 13, 122, bs, bs)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	j = d
	k = d
c:
	Fn14339(m, k)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	m.G0 = l + 32
	return j
q:
	Fn14959(m)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	Fn14960(m, 8976585, 67, 9029098)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	aA = 0
	Fn14961(m, 13, 231, aA, aA)
	a = m.M
	bA = m.ExcPending
	if bA == 0 {
		j = d
		k = d
		goto c
	}
a:
	return 0
e:
	j = 0
	k = bw
	goto c
f:
	Fn15841(m, bu, 8976585, 179)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	bw = bv
	goto e
b:
	if g == l {
		bw = h
		goto e
	}
	bu = g
	bv = h
	goto f
d:
	Fn14959(m)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	Fn14960(m, 8976585, F, 9029098)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	bt = 0
	Fn14961(m, 13, G, bt, bt)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	g = H
	h = I
	goto b
r:
	if r < 2 {
		goto s
	}
	if r == 2 {
		j = d
		k = d
		goto c
	}
	aC = 2
	aD = J*40 - 1920
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	n = d
	aE = l2 + aC
	c = l
	K = d
	aF = r - aC
	aG = bE
	s = 24
t:
	switch aG - 32 {
	case 0, 14:
		goto u
	default:
		F = 93
		G = 131
		H = c
		I = K
		goto d
	}
s:
	Fn14959(m)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	Fn14960(m, 8976585, 84, 9029098)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	aB = 0
	Fn14961(m, 13, 138, aB, aB)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	j = d
	k = d
	goto c
v:
	if e == l {
		j = E
		k = b
		goto c
	}
	Fn15841(m, e, 8976585, 174)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	j = E
	k = b
	goto c
u:
	aH = 0
	o = aH
	t = aH
	u = aE
	i = K
	L = aF + 1
w:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	switch N - 32 {
	case 0, 14:
		goto x
	default:
	}
	O = base.I32_extend8_s(N)
	if base.B2i32(uint32(O-48) < 10) == 0 {
		goto y
	}
	if t != 0 {
		goto g
	}
	if uint32(o) < 429496721 {
		goto g
	}
	if i != 0 {
		v = i
		goto h
	}
	aI = Fn14340(m)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if aI != 0 {
		v = aI
		goto h
	}
	g = c
	h = 0
	goto b
i:
	if n == 0 {
		goto z
	}
	if S != 0 {
		goto j
	}
	aL = w
A:
	U = aL
	V = 0
B:
	bO = U & 127
	*(*uint8)(unsafe.Add(a, uint32(V+c))) = uint8(bO)
	aM = V + 1
	aN = int32(uint32(U) >> 7)
	if aN != 0 {
		U = aN
		V = aM
		goto B
	}
	f = aM
	e = c
	at = s
k:
	bh = f + n
	if l0 != 0 {
		goto C
	}
	E = bh
D:
	if 0 < T {
		n = E
		aE = u + 1
		c = e
		K = b
		aF = T
		aG = N
		s = at
		goto t
	}
	goto v
x:
	w = o
	S = t
	b = i
	T = L - 2
	goto i
E:
	w = P
	S = Q
	b = R
	T = 0
	goto i
y:
	F = 106
	G = 130
	H = c
	I = i
	goto d
l:
	aJ = 1
	aK = L - aJ
	if 2 <= uint32(aK) {
		o = P
		t = Q
		u = u + aJ
		i = R
		L = aK
		goto w
	}
	goto E
F:
	P = o*10 + O - 48
	Q = 0
	R = i
	goto l
m:
	bI = Fn14431(m, p, 10)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if bI == 0 {
		g = c
		h = p
		goto b
	}
	bK = Fn14429(m, p, O-48)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if bK == 0 {
		g = c
		h = p
		goto b
	}
	P = o
	Q = 1
	R = p
	goto l
g:
	if t == 0 {
		goto F
	}
	p = i
	goto m
h:
	bG = Fn14348(m, v, o)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG == 0 {
		g = c
		h = v
		goto b
	}
	p = v
	goto m
j:
	W = 0
	X = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Y = X - 1
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if bP&4 != 0 {
		goto G
	}
	if X == 0 {
		goto H
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)))
	aj = *(*int32)(unsafe.Add(a, uint32(bR+Y<<2)))
	a6 = 0
	a7 = 16
	ak = int32(uint32(aj) >> (uint(a7) % 32))
	if ak != 0 {
		goto I
	}
	a8 = a6
J:
	if ak != 0 {
		goto K
	}
	al = aj
L:
	am = int32(uint32(al) >> 8)
	if am != 0 {
		goto M
	}
	a9 = 0
N:
	if am != 0 {
		goto O
	}
	an = al
P:
	ao = int32(uint32(an) >> 4)
	if ao != 0 {
		goto Q
	}
	ba = 0
R:
	if ao != 0 {
		goto S
	}
	ap = an
T:
	aq = int32(uint32(ap) >> 2)
	if aq != 0 {
		goto U
	}
	bb = 0
V:
	if aq != 0 {
		goto W
	}
	bc = ap
X:
	y = Y<<5 | base.B2i32(aj != a6) | a8 | a9 | ba | bb + base.B2i32(1 < uint32(bc))
n:
	z = base.I32_div_s(y+6, int32(7))
	if z <= s {
		q = c
		ar = s
		goto o
	}
	if c != l {
		goto Y
	}
Z:
	bd = z + 32
	be = Fn15838(m, bd, 8976585, 143)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if be != 0 {
		q = be
		ar = bd
		goto o
	}
	bu = 0
	bv = b
	goto f
z:
	if 49 < uint32(J) {
		goto aa
	}
	if !(uint32(w) <= 39) {
		F = 125
		G = 147
		H = c
		I = b
		goto d
	}
aa:
	if S == 0 {
		aL = w + aD
		goto A
	}
	bM = Fn14429(m, b, aD)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if bM == 0 {
		g = c
		h = b
		goto b
	}
	goto j
o:
	if uint32(y+12) < 13 {
		goto ab
	}
	as = 0
ac:
	bf = Fn14428(m, b, 128)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bf == -1 {
		g = q
		h = b
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(as+q))) = uint8(bf)
	bg = as + 1
	if z != bg {
		as = bg
		goto ac
	}
	f = z
	e = q
	at = ar
	goto k
G:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 0 < aO {
		goto ad
	}
	a4 = W
ae:
	if X != 0 {
		goto af
	}
	a5 = 0
ag:
	y = a5
	goto n
ad:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)))
	Z = bQ
	x = Y
	aP = W
	aQ = aO
	aR = W
ah:
	if x != 0 {
		goto ai
	}
	aa = -1
aj:
	aS = 0
	aT = 16
	ab = *(*int32)(unsafe.Add(a, uint32(Z)))
	ac = int32(uint32(ab) >> (uint(aT) % 32))
	if ac != 0 {
		goto ak
	}
	aU = aS
al:
	aV = 0
	if ac != 0 {
		goto am
	}
	ad = ab
an:
	ae = int32(uint32(ad) >> 8)
	if ae != 0 {
		goto ao
	}
	aW = aV
ap:
	if ae != 0 {
		goto aq
	}
	af = ad
ar:
	ag = int32(uint32(af) >> 4)
	if ag != 0 {
		goto as
	}
	aX = 0
at:
	if ag != 0 {
		goto au
	}
	ah = af
av:
	ai = int32(uint32(ah) >> 2)
	if ai != 0 {
		goto aw
	}
	aY = 0
ax:
	if ai != 0 {
		goto ay
	}
	aZ = ah
az:
	if x != 0 {
		goto aA
	}
	a0 = aU | base.B2i32(ab != aV) | aW | aX | aY + base.B2i32(1 < uint32(aZ))
aB:
	a1 = (aa^-1)&32 + aP + a0
	a2 = 1
	a3 = aQ - a2
	if a3 != 0 {
		Z = Z + 4
		x = x - a2
		aP = a1
		aQ = a3
		aR = aa
		goto ah
	}
	a4 = a1
	goto ae
ai:
	aa = aR
	goto aj
ak:
	aU = aT
	goto al
am:
	ad = ac
	goto an
ao:
	aW = 8
	goto ap
aq:
	af = ae
	goto ar
as:
	aX = 4
	goto at
au:
	ah = ag
	goto av
aw:
	aY = 2
	goto ax
ay:
	aZ = ai
	goto az
aA:
	a0 = aS
	goto aB
af:
	a5 = a4
	goto ag
H:
	y = 0
	goto n
I:
	a8 = a7
	goto J
K:
	al = ak
	goto L
M:
	a9 = 8
	goto N
O:
	an = am
	goto P
Q:
	ba = 4
	goto R
S:
	ap = ao
	goto T
U:
	bb = 2
	goto V
W:
	bc = aq
	goto X
Y:
	Fn15841(m, c, 8976585, 141)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto Z
ab:
	f = 0
	e = q
	at = ar
	goto k
C:
	if l1 < bh {
		goto aC
	}
	if f < 2 {
		D = n
		goto p
	}
	bi = (f - 1) & 3
	if bi != 0 {
		goto aD
	}
	bn = f
	ax = n
aE:
	if uint32(f-2) < 3 {
		D = ax
		goto p
	}
	ay = ax
	az = bn + 4
aF:
	A = l0 + ay
	B = az + e
	bo = 5
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(B-bo))))
	C = 128
	bY = bX | C
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(bY)
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(B-6))))
	b0 = bZ | C
	*(*uint8)(unsafe.Add(a, uint32(A+1))) = uint8(b0)
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(B-7))))
	b2 = b1 | C
	*(*uint8)(unsafe.Add(a, uint32(A+2))) = uint8(b2)
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(B-8))))
	b4 = b3 | C
	*(*uint8)(unsafe.Add(a, uint32(A+3))) = uint8(b4)
	bp = 4
	bq = ay + bp
	br = az - bp
	if bo < br {
		ay = bq
		az = br
		goto aF
	}
	D = bq
p:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(l0+D))) = uint8(b5)
	E = D + 1
	goto D
aC:
	F = 164
	G = 107
	H = e
	I = b
	goto d
aD:
	bj = bi
	au = f
	av = n
aG:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(au+(e-1)))))
	bW = bV | 128
	*(*uint8)(unsafe.Add(a, uint32(l0+av))) = uint8(bW)
	aw = 1
	bk = av + aw
	bl = au - aw
	bm = bj - aw
	if bm != 0 {
		bj = bm
		au = bl
		av = bk
		goto aG
	}
	bn = bl
	ax = bk
	goto aE
}
func Fn14057(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, z, j, av, aw, A, f, c, O, ax, P, ay, az, Q, aA, aB int32
	var R, aC, aD, aE, S, aF, aG, aH, B, aI, k, l, aJ, T, aK, n int32
	var U, aL, aM, V, C, W, o, X, p, Y, Z, aa, ab, g, q, D int32
	var r, E, aN, ac, ad, ae, s, af, F, ag, ah, t, u, G, v, w int32
	var H, aO, aP, aQ, aR, I, d, aS, aT, aU, aV, aW, ai, aX, aY, aj int32
	var e, aZ, a0, J, a1, ak, x, a2, al, a3, a4, a5, a6, a7, a8, h int32
	var i, K, y, a9, ba, am, an, bb, bc, ao, L, bd, be, ap, aq, ar int32
	var as, bf, at, au, b int32
	_ = a3
	N = 0
	if l3 == N {
		goto n
	}
	aK = m.G0
	n = aK - 80
	m.G0 = n
	if 0 < l2 {
		goto o
	}
p:
	C = 9298040
	W = 0
	if W < l2 {
		goto q
	}
	o = W
r:
	X = 3
	p = int32(uint32(l3)>>16) & 15
	switch p - 1 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		g = o
		q = 1
		D = 9355080
		r = X
		E = C
		goto c
	default:
		b = -1
	}
b:
	m.G0 = n + 80
	return b
n:
	z = 0
	j = Fn16870(m, l1, z, z)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if j != 0 {
		goto v
	}
	T = z
w:
	return T
a:
	return 0
v:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if aw == 0 {
		goto x
	}
	A = j + 1
y:
	f = 0
z:
	c = f + A
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if O == 47 {
		goto A
	}
	Q = O
B:
	if Q&255 != 0 {
		goto C
	}
g:
	aA = Fn14242(m, l0, A, f)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if f-aA != 0 {
		goto h
	}
	R = 533
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aC == 0 {
		goto D
	}
	aD = Fn14242(m, l0, 9298037, 2)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD != 2 {
		goto h
	}
	S = 1
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aF != 0 {
		A = c + S
		goto y
	}
	k = S
	l = R
d:
	Fn15841(m, j, 8985033, l)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	T = k
	goto w
x:
	k = 1
	l = 511
	goto d
E:
	Fn14959(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn14960(m, 8985033, 536, 8457037)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	B = 0
	Fn14961(m, 11, 524295, B, B)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	k = B
	l = 537
	goto d
h:
	goto E
C:
	f = f + 1
	goto z
A:
	ax = int32(*(*int8)(unsafe.Add(a, uint32(c+1))))
	if base.B2i32(uint32(ax-65) < 26) == 0 {
		goto i
	}
	P = int32(*(*int8)(unsafe.Add(a, uint32(c+2))))
	if P == 61 {
		goto g
	}
	if base.B2i32(uint32(P-65) < 26) == 0 {
		goto i
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	if ay == 61 {
		goto g
	}
i:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	Q = az
	goto B
D:
	k = 1
	l = R
	goto d
o:
	U = l2
F:
	aL = Fn14058(m, l0, 9298503, 1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL == 0 {
		b = -1
		goto b
	}
	V = U - 1
	if V != 0 {
		U = V
		goto F
	}
	goto p
q:
	o = l2
	goto r
c:
	if l1 == 0 {
		goto G
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = Fn16461(m, aN)
	a = m.M
	ad = 0
	if ad < ac {
		goto H
	}
	ae = ad
I:
	s = ae
J:
	if s <= 0 {
		goto K
	}
	af = l3 & 8388608
	if af != 0 {
		goto L
	}
	F = 1
M:
	if af != 0 {
		goto N
	}
	ag = 9155399
O:
	ah = 6291456
	t = l3 & ah
	u = o
	G = -1
	v = N
P:
	if l3&1048576 != 0 {
		goto Q
	}
	w = v
R:
	H = 0
	if l1 == H {
		goto S
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = Fn16461(m, aO)
	a = m.M
	if w < 0 {
		I = H
		goto j
	}
	if aP <= w {
		I = H
		goto j
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = Fn16462(m, aQ, w)
	a = m.M
	I = aR
j:
	d = I
T:
	if G == -1 {
		e = u
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if G == aS {
		goto U
	}
	aV = Fn14058(m, l0, D, q)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV == 0 {
		goto V
	}
	if g == 0 {
		goto k
	}
	ai = g
W:
	aX = Fn14058(m, l0, 9298503, 1)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX != 0 {
		goto X
	}
	b = -1
	goto b
l:
	g = Y
	q = ab
	D = Z
	r = p
	E = aa
	goto c
u:
	Y = 0
	Z = 9295316
	aa = C
	ab = 2
	goto l
t:
	g = 0
	q = p
	D = 9298037
	r = X
	E = C
	goto c
s:
	Y = 0
	Z = 9225967
	aa = 9225998
	ab = p
	goto l
G:
	s = 0
	goto J
H:
	ae = ac
	goto I
K:
	b = o
	goto b
L:
	F = 3
	goto M
N:
	ag = 9295227
	goto O
Y:
	b = at
	goto b
Q:
	w = s + (v ^ -1)
	goto R
S:
	d = 0
	goto T
e:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if d == 0 {
		goto Z
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	J = a0
aa:
	if d == 0 {
		goto ab
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ak = a1
ac:
	x = Fn16077(m, J)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if base.B2i32(t == ah) == 0 {
		goto ad
	}
	ap = e
ae:
	if x != 0 {
		goto af
	}
	aq = l3 | 128
ag:
	if l3&16777216 != 0 {
		goto ah
	}
	ar = l3
ai:
	as = Fn14059(m, l0, ar, ak)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if as < 0 {
		goto aj
	}
	at = as + ap
	au = v + 1
	if au != s {
		u = at
		G = aZ
		v = au
		goto P
	}
	goto Y
U:
	aT = Fn14058(m, l0, E, r)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT != 0 {
		e = u + r
		goto e
	}
	b = -1
	goto b
V:
	b = -1
	goto b
k:
	e = u + (g + q)
	goto e
X:
	aj = ai - 1
	if aj != 0 {
		ai = aj
		goto W
	}
	goto k
Z:
	J = 0
	goto aa
ab:
	ak = 0
	goto ac
ad:
	if x != 0 {
		goto ak
	}
	al = 1
al:
	if al != 0 {
		goto am
	}
	if base.B2i32(t == 2097152) == 0 {
		goto an
	}
	a7 = Fn16070(m, x)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	h = 25
	i = a7
f:
	K = -1
	y = Fn27955(m, i)
	a = m.M
	a9 = Fn14058(m, l0, i, y)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 == 0 {
		b = K
		goto b
	}
	if l3&33554432 == 0 {
		L = e
		goto m
	}
	if h <= y {
		L = e
		goto m
	}
	am = h - y
	an = am
ao:
	bb = Fn14058(m, l0, 9298503, 1)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb == 0 {
		b = K
		goto b
	}
	ao = an - 1
	if ao != 0 {
		an = ao
		goto ao
	}
	L = am + e
m:
	bd = Fn14058(m, l0, ag, F)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd == 0 {
		b = K
		goto b
	}
	ap = y + F + L
	goto ae
ak:
	al = base.B2i32(t == 4194304)
	goto al
am:
	a3 = Fn16076(m, n, 80, J, 1)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	h = 0
	i = n
	goto f
an:
	if t != 0 {
		goto ap
	}
	a5 = Fn16069(m, x)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	h = 10
	i = a5
	goto f
ap:
	h = 0
	i = 9355702
	goto f
af:
	aq = l3
	goto ag
ah:
	ar = aq
	goto ai
aj:
	b = -1
	goto b
}
func Fn15326(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, ac, b, k, q, l, F, G, r, ad, H, ae, I, af, J, ag int32
	var K, L, N, s, n, ah, O, t, P, u, ai, Q, aj, v, R, S int32
	var ak, T, al, U, V, am, W, X, Y, w, an, ao, x, h, i, d int32
	var f, e, o, y, Z, ap, z, g, j, A, B, aa, p, C, ab, aq int32
	var D, ar int32
	var c, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int64
	E = 0
	ac = m.G0
	b = ac - 480
	m.G0 = b
	k = l1
	q = E
	for {
		l = b + 288 + q
		F = 1
		G = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
		r = 4
		ad = int32(uint32(G) >> (uint(r) % 32))
		*(*uint8)(unsafe.Add(a, uint32(l+F))) = uint8(ad)
		H = 15
		ae = G & H
		*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(ae)
		I = int32(*(*uint8)(unsafe.Add(a, uint32(k+F))))
		af = int32(uint32(I) >> (uint(r) % 32))
		*(*uint8)(unsafe.Add(a, uint32(l+3))) = uint8(af)
		J = 2
		ag = I & H
		*(*uint8)(unsafe.Add(a, uint32(l+J))) = uint8(ag)
		K = q + r
		if K != 64 {
			k = k + J
			q = K
			continue
		}
		break
		break
	}
	L = 0
	N = L
	s = L
	for {
		n = b + 288 + s
		ah = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
		O = ah + N
		t = 8
		P = O + t
		u = 240
		ai = O - P&u
		*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(ai)
		Q = n + 1
		aj = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
		v = 4
		R = aj + base.I32_extend8_s(P)>>(uint(v)%32)
		S = R + t
		ak = R - S&u
		*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(ak)
		T = n + 2
		al = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
		U = al + base.I32_extend8_s(S)>>(uint(v)%32)
		V = U + t
		am = U - V&u
		*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(am)
		W = base.I32_extend8_s(V) >> (uint(v) % 32)
		X = s + 3
		if X != 63 {
			N = W
			s = X
			continue
		}
		break
		break
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+68)) = c
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = Y
	*(*int64)(unsafe.Add(a, uint32(l0)+84)) = c
	w = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = w
	*(*int64)(unsafe.Add(a, uint32(l0)+92)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+100)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+108)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = Y
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+351)))
	ao = an + W
	*(*uint8)(unsafe.Add(a, uint32(b)+351)) = uint8(ao)
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = w
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+152)) = c
	x = l0 + 120
	h = l0 + 80
	i = l0 + 40
	d = b + 208
	f = b + 168
	e = b + 248
	o = w
	y = E
	for {
		Z = b + 8
		ap = int32(*(*int8)(unsafe.Add(a, uint32(b+288+o))))
		Fn15329(m, Z, y, ap)
		a = m.M
		z = b + 128
		Fn15330(m, z, l0, Z)
		a = m.M
		Fn15331(m, l0, z, e)
		a = m.M
		Fn15331(m, i, f, d)
		a = m.M
		Fn15331(m, h, d, e)
		a = m.M
		Fn15331(m, x, z, f)
		a = m.M
		if uint32(o) < 62 {
			o = o + 2
			y = y + 1
			continue
		}
		break
		break
	}
	as = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aG
	g = b + 128
	j = b + 360
	Fn15332(m, g, j)
	a = m.M
	Fn15331(m, j, g, e)
	a = m.M
	A = b + 400
	Fn15331(m, A, f, d)
	a = m.M
	B = b + 440
	Fn15331(m, B, d, e)
	a = m.M
	Fn15332(m, g, j)
	a = m.M
	Fn15331(m, j, g, e)
	a = m.M
	Fn15331(m, A, f, d)
	a = m.M
	Fn15331(m, B, d, e)
	a = m.M
	Fn15332(m, g, j)
	a = m.M
	Fn15331(m, j, g, e)
	a = m.M
	Fn15331(m, A, f, d)
	a = m.M
	Fn15331(m, B, d, e)
	a = m.M
	Fn15332(m, g, j)
	a = m.M
	Fn15331(m, l0, g, e)
	a = m.M
	Fn15331(m, i, f, d)
	a = m.M
	Fn15331(m, h, d, e)
	a = m.M
	Fn15331(m, x, g, f)
	a = m.M
	aa = 0
	p = aa
	C = aa
	for {
		ab = b + 8
		aq = int32(*(*int8)(unsafe.Add(a, uint32(b+288+p))))
		Fn15329(m, ab, C, aq)
		a = m.M
		D = b + 128
		Fn15330(m, D, l0, ab)
		a = m.M
		Fn15331(m, l0, D, e)
		a = m.M
		Fn15331(m, i, f, d)
		a = m.M
		Fn15331(m, h, d, e)
		a = m.M
		Fn15331(m, x, D, f)
		a = m.M
		if uint32(p) < 62 {
			p = p + 2
			C = C + 1
			continue
		}
		break
		break
	}
	Fn15844(m, b+288, 64)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		return
	}
	m.G0 = b + 480
	return
}
func Fn15330(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al int32
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB int32
	var aC, aD, aE, aF, aG, aH, aI, aJ, c, d, e, f, aK, aL, aM, aN int32
	var aO, aP, aQ, aR, aS, aT, g, h, i, j, k, l, n, o, p, q int32
	var r, s, t, u, v, w, x, y, z, A, B, b, C, D, E, F int32
	var G, H, I, J, K, L, N, O, P, Q, R, S, T, U, V int32
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(l0))) = W + X
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Y + Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aa + ab
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ac + ad
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ae + af
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ag + ah
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ai + aj
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	al = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = ak + al
	am = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = am + an
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ao + ap
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = aq - ar
	as = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = as - at
	au = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = au - av
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aw - ax
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	az = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = ay - az
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = aA - aB
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = aC - aD
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aE - aF
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = aG - aH
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = aI - aJ
	c = 80
	Fn15331(m, l0+c, l0, l2)
	a = m.M
	d = 40
	e = l0 + d
	Fn15331(m, e, e, l2+d)
	a = m.M
	f = 120
	Fn15331(m, l0+f, l2+c, l1+f)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0))) = g - h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i - j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k - l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n - o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p - q
	r = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = r - s
	t = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = t - u
	v = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = v - w
	x = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = x - y
	z = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = x + y
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = v + w
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = t + u
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = r + s
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = p + q
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = n + o
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = k + l
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = i + j
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = g + h
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = z + A
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = A - z
	B = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	b = 1
	C = aT << (uint(b) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = B + C
	D = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	E = aS << (uint(b) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = D + E
	F = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	G = aR << (uint(b) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = F + G
	H = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	I = aQ << (uint(b) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = H + I
	J = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	K = aP << (uint(b) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = J + K
	L = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	N = aO << (uint(b) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = L + N
	O = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	P = aN << (uint(b) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = O + P
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	R = aM << (uint(b) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = Q + R
	S = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	T = aL << (uint(b) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = S + T
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = C - B
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = E - D
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = G - F
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = I - H
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = K - J
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = N - L
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = P - O
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = R - Q
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = T - S
	U = aK << (uint(b) % 32)
	V = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = U - V
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = U + V
	return
}
func Fn15364(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var dN, c, bn, dO, g, e, dP, d, dQ, b, dR, dS, dT, bo, G, E int32
	var dU, H, I, f, J, K, F, Z, bp, dV, dW, dX, dY, dZ int32
	var d0, d1, d2, d3, d4, d5, d6, d7, d8, L, d9, N, ea, O, aa, eb int64
	var ec, ed, ee, bq, ef, eg, eh, ei, br, ej, ek, el, em, bs, en, eo int64
	var ep, eq, bt, er, es, et, eu, bu, ev, ew, ex, ey, bv, ez, eA, eB int64
	var eC, bw, P, Q, ab, ac, ad, Y, ae, af, ag, ah, ai, aj, ak, al int64
	var am, an, ao, bx, eD, eE, R, ap, eF, eG, aq, eH, eI, ar, eJ, eK int64
	var as, eL, eM, by, eN, eO, at, eP, eQ, au, eR, eS, i, j, bz, bA int64
	var bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, eT, eU, S, av, eV, eW int64
	var aw, eX, eY, ax, eZ, e0, ay, e1, e2, bL, e3, e4, az, e5, e6, aA int64
	var e7, e8, k, l, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX int64
	var e9, fa, T, aB, fb, fc, aC, fd, fe, aD, ff, fg, aE, fh, fi, bY int64
	var fj, fk, aF, fl, fm, aG, fn, fo, n, o, bZ, b0, b1, b2, b3, b4 int64
	var b5, b6, b7, b8, b9, ca, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy int64
	var fz, fA, U, aH, fB, fC, aI, fD, fE, aJ, fF, fG, aK, fH, fI, cb int64
	var fJ, fK, aL, fL, fM, aM, fN, fO, p, q, cc, cd, ce, cf, cg, ch int64
	var ci, cj, ck, cl, cm, cn, fP, fQ, h, r, fR, fS, fT, fU, fV, fW int64
	var fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc int64
	var gd, ge, aN, gf, gg, aO, gh, gi, aP, gj, gk, aQ, gl, gm, co, gn int64
	var gp, aR, gq, gr, aS, gs, gt, s, t, cp, cq, cr, cs, ct, cu, cv int64
	var cw, cx, cy, cz, cA, gu, gv, aT, gw, gx, aU, gy, gz, aV, gA, gB int64
	var aW, gC, gD, cB, gE, gF, aX, gG, gH, aY, gI, gJ, u, v, cC, cD int64
	var cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, gK, gL, V, aZ, gM, gN int64
	var a0, gO, gP, a1, gQ, gR, a2, gS, gT, cO, gU, gV, a3, gW, gX, a4 int64
	var gY, gZ, w, x, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0 int64
	var g0, g1, W, a5, g2, g3, a6, g4, g5, a7, g6, g7, a8, g8, g9, c1 int64
	var ha, hb, a9, hc, hd, ba, he, hf, y, z, c2, c3, c4, c5, c6, c7 int64
	var c8, c9, da, db, dc, dd, de, bb, df, bc, dg, bd, dh, be, di, dj int64
	var dk, bf, dl, bg, dm, A, B, dn, do, dp, dq, dr, ds, dt, du, dv int64
	var dw, dx, dy, hg, hh, X, bh, hi, hj, bi, hk, hl, bj, hm, hn, bk int64
	var ho, hp, dz, hq, hr, bl, hs, ht, bm, hu, hv, C, D, dA, dB, dC int64
	var dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM int64
	_, _, _, _ = dQ, dR, dS, dU
	dN = m.G0
	c = dN - 320
	m.G0 = c
	d0 = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+232)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = d6
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+56)))
	dO = bn & 127
	*(*uint8)(unsafe.Add(a, uint32(c)+248)) = uint8(dO)
	g = l0 - -64
	e = c + 192
	d7 = int64(*(*uint32)(unsafe.Add(a, uint32(e))))
	d8 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	L = 32
	d9 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	N = 40
	ea = int64(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	O = 48
	aa = d7 | d8<<(uint(L)%64) | d9<<(uint(N)%64) | ea<<(uint(O)%64)
	*(*int64)(unsafe.Add(a, uint32(g))) = aa
	eb = int64(*(*uint32)(unsafe.Add(a, uint32(e)+7)))
	ec = int64(*(*uint8)(unsafe.Add(a, uint32(e)+11)))
	ed = int64(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	ee = int64(*(*uint8)(unsafe.Add(a, uint32(e)+13)))
	bq = eb | ec<<(uint(L)%64) | ed<<(uint(N)%64) | ee<<(uint(O)%64)
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bq
	ef = int64(*(*uint32)(unsafe.Add(a, uint32(e)+14)))
	eg = int64(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	eh = int64(*(*uint8)(unsafe.Add(a, uint32(e)+19)))
	ei = int64(*(*uint8)(unsafe.Add(a, uint32(e)+20)))
	br = ef | eg<<(uint(L)%64) | eh<<(uint(N)%64) | ei<<(uint(O)%64)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = br
	ej = int64(*(*uint32)(unsafe.Add(a, uint32(e)+21)))
	ek = int64(*(*uint8)(unsafe.Add(a, uint32(e)+25)))
	el = int64(*(*uint8)(unsafe.Add(a, uint32(e)+26)))
	em = int64(*(*uint8)(unsafe.Add(a, uint32(e)+27)))
	bs = ej | ek<<(uint(L)%64) | el<<(uint(N)%64) | em<<(uint(O)%64)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bs
	en = int64(*(*uint32)(unsafe.Add(a, uint32(e)+28)))
	eo = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	ep = int64(*(*uint8)(unsafe.Add(a, uint32(e)+33)))
	eq = int64(*(*uint8)(unsafe.Add(a, uint32(e)+34)))
	bt = en | eo<<(uint(L)%64) | ep<<(uint(N)%64) | eq<<(uint(O)%64)
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = bt
	er = int64(*(*uint32)(unsafe.Add(a, uint32(e)+35)))
	es = int64(*(*uint8)(unsafe.Add(a, uint32(e)+39)))
	et = int64(*(*uint8)(unsafe.Add(a, uint32(e)+40)))
	eu = int64(*(*uint8)(unsafe.Add(a, uint32(e)+41)))
	bu = er | es<<(uint(L)%64) | et<<(uint(N)%64) | eu<<(uint(O)%64)
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = bu
	ev = int64(*(*uint32)(unsafe.Add(a, uint32(e)+42)))
	ew = int64(*(*uint8)(unsafe.Add(a, uint32(e)+46)))
	ex = int64(*(*uint8)(unsafe.Add(a, uint32(e)+47)))
	ey = int64(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	bv = ev | ew<<(uint(L)%64) | ex<<(uint(N)%64) | ey<<(uint(O)%64)
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = bv
	ez = int64(*(*uint32)(unsafe.Add(a, uint32(e)+49)))
	eA = int64(*(*uint8)(unsafe.Add(a, uint32(e)+53)))
	eB = int64(*(*uint8)(unsafe.Add(a, uint32(e)+54)))
	eC = int64(*(*uint8)(unsafe.Add(a, uint32(e)+55)))
	bw = ez | (eA<<(uint(L)%64) | eB<<(uint(N)%64)) | eC&255<<(uint(O)%64)
	*(*int64)(unsafe.Add(a, uint32(g)+56)) = bw
	P = 72057594037927935
	Q = 1
	ab = base.I64_extend_i32_u(base.B2i32(uint64(aa-P) < uint64(aa))) - Q
	ac = ab + bq
	ad = ab + base.I64_extend_i32_u(base.B2i32(uint64(ac) < uint64(ab))) + base.I64_extend_i32_u(base.B2i32(uint64(ac-P) < uint64(ac))) - Q
	Y = 63
	ae = ad + br
	af = ad>>(uint(Y)%64) + base.I64_extend_i32_u(base.B2i32(uint64(ae) < uint64(ad))) + base.I64_extend_i32_u(base.B2i32(uint64(ae-P) < uint64(ae))) - Q
	ag = af + bs
	ah = af>>(uint(Y)%64) + base.I64_extend_i32_u(base.B2i32(uint64(ag) < uint64(af))) + base.I64_extend_i32_u(base.B2i32(uint64(ag-P) < uint64(ag))) - Q
	ai = ah + bt
	aj = ah>>(uint(Y)%64) + base.I64_extend_i32_u(base.B2i32(uint64(ai) < uint64(ah))) + base.I64_extend_i32_u(base.B2i32(uint64(ai-72057594037927934) < uint64(ai))) - Q
	ak = aj + bu
	al = aj>>(uint(Y)%64) + base.I64_extend_i32_u(base.B2i32(uint64(ak) < uint64(aj))) + base.I64_extend_i32_u(base.B2i32(uint64(ak-P) < uint64(ak))) - Q
	am = al + bv&P
	an = al>>(uint(Y)%64) + base.I64_extend_i32_u(base.B2i32(uint64(am) < uint64(al))) + base.I64_extend_i32_u(base.B2i32(uint64(am-P) < uint64(am))) - Q
	ao = an + bw
	if an>>(uint(Y)%64)+base.I64_extend_i32_u(base.B2i32(uint64(ao) < uint64(an)))+base.I64_extend_i32_u(base.B2i32(uint64(ao-P) < uint64(ao))) != Q {
		goto b
	}
	bx = 0
c:
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+248)))
	Fn15344(m, l0, g)
	a = m.M
	d = l0 + 128
	dQ = 23437344
	eD = *(*int64)(unsafe.Add(a, _consts[86]))
	eE = *(*int64)(unsafe.Add(a, uint32(l0)))
	R = 144115188075855870
	ap = eD - eE + R
	*(*int64)(unsafe.Add(a, uint32(d))) = ap
	eF = *(*int64)(unsafe.Add(a, _consts[87]))
	eG = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	aq = eF - eG + R
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aq
	eH = *(*int64)(unsafe.Add(a, _consts[88]))
	eI = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	ar = eH - eI + R
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ar
	eJ = *(*int64)(unsafe.Add(a, _consts[89]))
	eK = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	as = eJ - eK + R
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = as
	eL = *(*int64)(unsafe.Add(a, _consts[90]))
	eM = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	by = eL - eM + 144115188075855868
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = by
	eN = *(*int64)(unsafe.Add(a, _consts[91]))
	eO = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	at = eN - eO + R
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = at
	eP = *(*int64)(unsafe.Add(a, _consts[92]))
	eQ = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	au = eP - eQ + R
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = au
	eR = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	eS = *(*int64)(unsafe.Add(a, _consts[93]))
	i = 72057594037927935
	j = 56
	bz = ar&i + int64(uint64(aq)>>(uint(j)%64))
	bA = as&i + int64(uint64(ar)>>(uint(j)%64))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = int64(uint64(bz)>>(uint(j)%64)) + bA&i
	bB = aq&i + int64(uint64(ap)>>(uint(j)%64))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bz&i + int64(uint64(bB)>>(uint(j)%64))
	bC = au&i + int64(uint64(at)>>(uint(j)%64))
	bD = eS - eR + R
	bE = int64(uint64(au)>>(uint(j)%64)) + bD&i
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = int64(uint64(bC)>>(uint(j)%64)) + bE&i
	bF = int64(uint64(bD) >> (uint(j) % 64))
	bG = ap&i + bF
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bB&i + int64(uint64(bG)>>(uint(j)%64))
	bH = int64(uint64(bE) >> (uint(j) % 64))
	*(*int64)(unsafe.Add(a, uint32(d))) = bH + bG&i
	bI = bF + by
	bJ = at&i + int64(uint64(bI)>>(uint(j)%64))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = bC&i + int64(uint64(bJ)>>(uint(j)%64))
	bK = bI&i + int64(uint64(as)>>(uint(j)%64)) + bH
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = bJ&i + int64(uint64(bK)>>(uint(j)%64))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bK&i + int64(uint64(bA)>>(uint(j)%64))
	b = l0 + 192
	Fn15343(m, b, l0, 39081)
	a = m.M
	dR = 23437216
	eT = *(*int64)(unsafe.Add(a, _consts[94]))
	eU = *(*int64)(unsafe.Add(a, uint32(b)))
	S = 144115188075855870
	av = eT - eU + S
	*(*int64)(unsafe.Add(a, uint32(b))) = av
	eV = *(*int64)(unsafe.Add(a, _consts[95]))
	eW = *(*int64)(unsafe.Add(a, uint32(b)+8))
	aw = eV - eW + S
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aw
	eX = *(*int64)(unsafe.Add(a, _consts[96]))
	eY = *(*int64)(unsafe.Add(a, uint32(b)+16))
	ax = eX - eY + S
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ax
	eZ = *(*int64)(unsafe.Add(a, _consts[97]))
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	ay = eZ - e0 + S
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ay
	e1 = *(*int64)(unsafe.Add(a, _consts[98]))
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	bL = e1 - e2 + 144115188075855868
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bL
	e3 = *(*int64)(unsafe.Add(a, _consts[99]))
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	az = e3 - e4 + S
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = az
	e5 = *(*int64)(unsafe.Add(a, _consts[100]))
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	aA = e5 - e6 + S
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aA
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	e8 = *(*int64)(unsafe.Add(a, _consts[101]))
	k = 72057594037927935
	l = 56
	bM = ax&k + int64(uint64(aw)>>(uint(l)%64))
	bN = ay&k + int64(uint64(ax)>>(uint(l)%64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = int64(uint64(bM)>>(uint(l)%64)) + bN&k
	bO = aw&k + int64(uint64(av)>>(uint(l)%64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bM&k + int64(uint64(bO)>>(uint(l)%64))
	bP = aA&k + int64(uint64(az)>>(uint(l)%64))
	bQ = e8 - e7 + S
	bR = int64(uint64(aA)>>(uint(l)%64)) + bQ&k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = int64(uint64(bP)>>(uint(l)%64)) + bR&k
	bS = int64(uint64(bQ) >> (uint(l) % 64))
	bT = av&k + bS
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bO&k + int64(uint64(bT)>>(uint(l)%64))
	bU = int64(uint64(bR) >> (uint(l) % 64))
	*(*int64)(unsafe.Add(a, uint32(b))) = bU + bT&k
	bV = bS + bL
	bW = az&k + int64(uint64(bV)>>(uint(l)%64))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bP&k + int64(uint64(bW)>>(uint(l)%64))
	bX = bV&k + int64(uint64(ay)>>(uint(l)%64)) + bU
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bW&k + int64(uint64(bX)>>(uint(l)%64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bX&k + int64(uint64(bN)>>(uint(l)%64))
	dS = 23437344
	e9 = *(*int64)(unsafe.Add(a, _consts[86]))
	fa = *(*int64)(unsafe.Add(a, uint32(b)))
	T = 144115188075855870
	aB = e9 - fa + T
	*(*int64)(unsafe.Add(a, uint32(b))) = aB
	fb = *(*int64)(unsafe.Add(a, _consts[87]))
	fc = *(*int64)(unsafe.Add(a, uint32(b)+8))
	aC = fb - fc + T
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aC
	fd = *(*int64)(unsafe.Add(a, _consts[88]))
	fe = *(*int64)(unsafe.Add(a, uint32(b)+16))
	aD = fd - fe + T
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aD
	ff = *(*int64)(unsafe.Add(a, _consts[89]))
	fg = *(*int64)(unsafe.Add(a, uint32(b)+24))
	aE = ff - fg + T
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aE
	fh = *(*int64)(unsafe.Add(a, _consts[90]))
	fi = *(*int64)(unsafe.Add(a, uint32(b)+32))
	bY = fh - fi + 144115188075855868
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bY
	fj = *(*int64)(unsafe.Add(a, _consts[91]))
	fk = *(*int64)(unsafe.Add(a, uint32(b)+40))
	aF = fj - fk + T
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aF
	fl = *(*int64)(unsafe.Add(a, _consts[92]))
	fm = *(*int64)(unsafe.Add(a, uint32(b)+48))
	aG = fl - fm + T
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aG
	fn = *(*int64)(unsafe.Add(a, uint32(b)+56))
	fo = *(*int64)(unsafe.Add(a, _consts[93]))
	n = 72057594037927935
	o = 56
	bZ = aD&n + int64(uint64(aC)>>(uint(o)%64))
	b0 = aE&n + int64(uint64(aD)>>(uint(o)%64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = int64(uint64(bZ)>>(uint(o)%64)) + b0&n
	b1 = aC&n + int64(uint64(aB)>>(uint(o)%64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bZ&n + int64(uint64(b1)>>(uint(o)%64))
	b2 = aG&n + int64(uint64(aF)>>(uint(o)%64))
	b3 = fo - fn + T
	b4 = int64(uint64(aG)>>(uint(o)%64)) + b3&n
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = int64(uint64(b2)>>(uint(o)%64)) + b4&n
	b5 = int64(uint64(b3) >> (uint(o) % 64))
	b6 = aB&n + b5
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b1&n + int64(uint64(b6)>>(uint(o)%64))
	b7 = int64(uint64(b4) >> (uint(o) % 64))
	*(*int64)(unsafe.Add(a, uint32(b))) = b7 + b6&n
	b8 = b5 + bY
	b9 = aF&n + int64(uint64(b8)>>(uint(o)%64))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b2&n + int64(uint64(b9)>>(uint(o)%64))
	ca = b8&n + int64(uint64(aE)>>(uint(o)%64)) + b7
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b9&n + int64(uint64(ca)>>(uint(o)%64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ca&n + int64(uint64(b0)>>(uint(o)%64))
	Fn15342(m, l0, d, b)
	a = m.M
	fp = Fn15352(m, b, l0)
	a = m.M
	Fn15342(m, l0, b, d)
	a = m.M
	dT = m.G0
	bo = -64
	G = dT + bo
	m.G0 = G
	fq = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(G)+56)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(G)+48)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(G)+40)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(G)+32)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(G))) = fx
	Fn15346(m, G)
	a = m.M
	fy = *(*int64)(unsafe.Add(a, uint32(G)))
	m.G0 = G - bo
	E = c + 256
	dU = 23437216
	fz = *(*int64)(unsafe.Add(a, _consts[94]))
	fA = *(*int64)(unsafe.Add(a, uint32(l0)))
	U = 144115188075855870
	aH = fz - fA + U
	*(*int64)(unsafe.Add(a, uint32(E))) = aH
	fB = *(*int64)(unsafe.Add(a, _consts[95]))
	fC = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	aI = fB - fC + U
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = aI
	fD = *(*int64)(unsafe.Add(a, _consts[96]))
	fE = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	aJ = fD - fE + U
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = aJ
	fF = *(*int64)(unsafe.Add(a, _consts[97]))
	fG = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	aK = fF - fG + U
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = aK
	fH = *(*int64)(unsafe.Add(a, _consts[98]))
	fI = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	cb = fH - fI + 144115188075855868
	*(*int64)(unsafe.Add(a, uint32(E)+32)) = cb
	fJ = *(*int64)(unsafe.Add(a, _consts[99]))
	fK = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	aL = fJ - fK + U
	*(*int64)(unsafe.Add(a, uint32(E)+40)) = aL
	fL = *(*int64)(unsafe.Add(a, _consts[100]))
	fM = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	aM = fL - fM + U
	*(*int64)(unsafe.Add(a, uint32(E)+48)) = aM
	fN = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	fO = *(*int64)(unsafe.Add(a, _consts[101]))
	p = 72057594037927935
	q = 56
	cc = aJ&p + int64(uint64(aI)>>(uint(q)%64))
	cd = aK&p + int64(uint64(aJ)>>(uint(q)%64))
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = int64(uint64(cc)>>(uint(q)%64)) + cd&p
	ce = aI&p + int64(uint64(aH)>>(uint(q)%64))
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = cc&p + int64(uint64(ce)>>(uint(q)%64))
	cf = aM&p + int64(uint64(aL)>>(uint(q)%64))
	cg = fO - fN + U
	ch = int64(uint64(aM)>>(uint(q)%64)) + cg&p
	*(*int64)(unsafe.Add(a, uint32(E)+56)) = int64(uint64(cf)>>(uint(q)%64)) + ch&p
	ci = int64(uint64(cg) >> (uint(q) % 64))
	cj = aH&p + ci
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = ce&p + int64(uint64(cj)>>(uint(q)%64))
	ck = int64(uint64(ch) >> (uint(q) % 64))
	*(*int64)(unsafe.Add(a, uint32(E))) = ck + cj&p
	cl = ci + cb
	cm = aL&p + int64(uint64(cl)>>(uint(q)%64))
	*(*int64)(unsafe.Add(a, uint32(E)+48)) = cf&p + int64(uint64(cm)>>(uint(q)%64))
	cn = cl&p + int64(uint64(aK)>>(uint(q)%64)) + ck
	*(*int64)(unsafe.Add(a, uint32(E)+40)) = cm&p + int64(uint64(cn)>>(uint(q)%64))
	*(*int64)(unsafe.Add(a, uint32(E)+32)) = cn&p + int64(uint64(cd)>>(uint(q)%64))
	fP = *(*int64)(unsafe.Add(a, uint32(l0)))
	fQ = *(*int64)(unsafe.Add(a, uint32(c)+256))
	h = 0 - fy&1 ^ (base.I64_extend_i32_u(bn)-128)>>63
	r = h ^ -1
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = fP&h | fQ&r
	fR = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	fS = *(*int64)(unsafe.Add(a, uint32(c)+264))
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fR&h | fS&r
	fT = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	fU = *(*int64)(unsafe.Add(a, uint32(c)+272))
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fT&h | fU&r
	fV = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	fW = *(*int64)(unsafe.Add(a, uint32(c)+280))
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fV&h | fW&r
	fX = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	fY = *(*int64)(unsafe.Add(a, uint32(c)+288))
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fX&h | fY&r
	fZ = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	f0 = *(*int64)(unsafe.Add(a, uint32(c)+296))
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = fZ&h | f0&r
	f1 = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	f2 = *(*int64)(unsafe.Add(a, uint32(c)+304))
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = f1&h | f2&r
	f3 = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	f4 = *(*int64)(unsafe.Add(a, uint32(c)+312))
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = f3&h | f4&r
	f5 = *(*int64)(unsafe.Add(a, _consts[93]))
	*(*int64)(unsafe.Add(a, uint32(l0)+184)) = f5
	f6 = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = f6
	f7 = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(l0)+168)) = f7
	f8 = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(l0)+160)) = f8
	f9 = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(l0)+152)) = f9
	ga = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(l0)+144)) = ga
	gb = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(l0)+136)) = gb
	gc = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = gc
	H = c - -64
	Fn15344(m, H, l0)
	a = m.M
	I = c + 256
	Fn15344(m, I, g)
	a = m.M
	gd = *(*int64)(unsafe.Add(a, uint32(I)))
	ge = *(*int64)(unsafe.Add(a, uint32(H)))
	aN = gd + ge
	*(*int64)(unsafe.Add(a, uint32(c))) = aN
	gf = *(*int64)(unsafe.Add(a, uint32(I)+8))
	gg = *(*int64)(unsafe.Add(a, uint32(H)+8))
	aO = gf + gg
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aO
	gh = *(*int64)(unsafe.Add(a, uint32(I)+16))
	gi = *(*int64)(unsafe.Add(a, uint32(H)+16))
	aP = gh + gi
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aP
	gj = *(*int64)(unsafe.Add(a, uint32(I)+24))
	gk = *(*int64)(unsafe.Add(a, uint32(H)+24))
	aQ = gj + gk
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aQ
	gl = *(*int64)(unsafe.Add(a, uint32(I)+32))
	gm = *(*int64)(unsafe.Add(a, uint32(H)+32))
	co = gl + gm
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = co
	gn = *(*int64)(unsafe.Add(a, uint32(I)+40))
	gp = *(*int64)(unsafe.Add(a, uint32(H)+40))
	aR = gn + gp
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aR
	gq = *(*int64)(unsafe.Add(a, uint32(I)+48))
	gr = *(*int64)(unsafe.Add(a, uint32(H)+48))
	aS = gq + gr
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = aS
	gs = *(*int64)(unsafe.Add(a, uint32(I)+56))
	gt = *(*int64)(unsafe.Add(a, uint32(H)+56))
	s = 72057594037927935
	t = 56
	cp = aP&s + int64(uint64(aO)>>(uint(t)%64))
	cq = aQ&s + int64(uint64(aP)>>(uint(t)%64))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = int64(uint64(cp)>>(uint(t)%64)) + cq&s
	cr = aO&s + int64(uint64(aN)>>(uint(t)%64))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cp&s + int64(uint64(cr)>>(uint(t)%64))
	cs = aS&s + int64(uint64(aR)>>(uint(t)%64))
	ct = gs + gt
	cu = int64(uint64(aS)>>(uint(t)%64)) + ct&s
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = int64(uint64(cs)>>(uint(t)%64)) + cu&s
	cv = int64(uint64(ct) >> (uint(t) % 64))
	cw = aN&s + cv
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cr&s + int64(uint64(cw)>>(uint(t)%64))
	cx = int64(uint64(cu) >> (uint(t) % 64))
	*(*int64)(unsafe.Add(a, uint32(c))) = cx + cw&s
	cy = cv + co
	cz = aR&s + int64(uint64(cy)>>(uint(t)%64))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = cs&s + int64(uint64(cz)>>(uint(t)%64))
	cA = cy&s + int64(uint64(aQ)>>(uint(t)%64)) + cx
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cz&s + int64(uint64(cA)>>(uint(t)%64))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cA&s + int64(uint64(cq)>>(uint(t)%64))
	gu = *(*int64)(unsafe.Add(a, uint32(l0)))
	gv = *(*int64)(unsafe.Add(a, uint32(g)))
	aT = gu + gv
	*(*int64)(unsafe.Add(a, uint32(b))) = aT
	gw = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	gx = *(*int64)(unsafe.Add(a, uint32(g)+8))
	aU = gw + gx
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aU
	gy = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	gz = *(*int64)(unsafe.Add(a, uint32(g)+16))
	aV = gy + gz
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aV
	gA = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	gB = *(*int64)(unsafe.Add(a, uint32(g)+24))
	aW = gA + gB
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aW
	gC = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	gD = *(*int64)(unsafe.Add(a, uint32(g)+32))
	cB = gC + gD
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cB
	gE = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	gF = *(*int64)(unsafe.Add(a, uint32(g)+40))
	aX = gE + gF
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aX
	gG = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	gH = *(*int64)(unsafe.Add(a, uint32(g)+48))
	aY = gG + gH
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aY
	gI = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	gJ = *(*int64)(unsafe.Add(a, uint32(g)+56))
	u = 72057594037927935
	v = 56
	cC = aV&u + int64(uint64(aU)>>(uint(v)%64))
	cD = aW&u + int64(uint64(aV)>>(uint(v)%64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = int64(uint64(cC)>>(uint(v)%64)) + cD&u
	cE = aU&u + int64(uint64(aT)>>(uint(v)%64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cC&u + int64(uint64(cE)>>(uint(v)%64))
	cF = aY&u + int64(uint64(aX)>>(uint(v)%64))
	cG = gI + gJ
	cH = int64(uint64(aY)>>(uint(v)%64)) + cG&u
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = int64(uint64(cF)>>(uint(v)%64)) + cH&u
	cI = int64(uint64(cG) >> (uint(v) % 64))
	cJ = aT&u + cI
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cE&u + int64(uint64(cJ)>>(uint(v)%64))
	cK = int64(uint64(cH) >> (uint(v) % 64))
	*(*int64)(unsafe.Add(a, uint32(b))) = cK + cJ&u
	cL = cI + cB
	cM = aX&u + int64(uint64(cL)>>(uint(v)%64))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cF&u + int64(uint64(cM)>>(uint(v)%64))
	cN = cL&u + int64(uint64(aW)>>(uint(v)%64)) + cK
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cM&u + int64(uint64(cN)>>(uint(v)%64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cN&u + int64(uint64(cD)>>(uint(v)%64))
	f = c + 128
	Fn15344(m, f, b)
	a = m.M
	gK = *(*int64)(unsafe.Add(a, uint32(f)))
	gL = *(*int64)(unsafe.Add(a, uint32(c)))
	V = 144115188075855870
	aZ = gK - gL + V
	*(*int64)(unsafe.Add(a, uint32(f))) = aZ
	gM = *(*int64)(unsafe.Add(a, uint32(f)+8))
	gN = *(*int64)(unsafe.Add(a, uint32(c)+8))
	a0 = gM - gN + V
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = a0
	gO = *(*int64)(unsafe.Add(a, uint32(f)+16))
	gP = *(*int64)(unsafe.Add(a, uint32(c)+16))
	a1 = gO - gP + V
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = a1
	gQ = *(*int64)(unsafe.Add(a, uint32(f)+24))
	gR = *(*int64)(unsafe.Add(a, uint32(c)+24))
	a2 = gQ - gR + V
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = a2
	gS = *(*int64)(unsafe.Add(a, uint32(f)+32))
	gT = *(*int64)(unsafe.Add(a, uint32(c)+32))
	cO = gS - gT + 144115188075855868
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = cO
	gU = *(*int64)(unsafe.Add(a, uint32(f)+40))
	gV = *(*int64)(unsafe.Add(a, uint32(c)+40))
	a3 = gU - gV + V
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = a3
	gW = *(*int64)(unsafe.Add(a, uint32(f)+48))
	gX = *(*int64)(unsafe.Add(a, uint32(c)+48))
	a4 = gW - gX + V
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = a4
	gY = *(*int64)(unsafe.Add(a, uint32(c)+56))
	gZ = *(*int64)(unsafe.Add(a, uint32(f)+56))
	w = 72057594037927935
	x = 56
	cP = a1&w + int64(uint64(a0)>>(uint(x)%64))
	cQ = a2&w + int64(uint64(a1)>>(uint(x)%64))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = int64(uint64(cP)>>(uint(x)%64)) + cQ&w
	cR = a0&w + int64(uint64(aZ)>>(uint(x)%64))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = cP&w + int64(uint64(cR)>>(uint(x)%64))
	cS = a4&w + int64(uint64(a3)>>(uint(x)%64))
	cT = gZ - gY + V
	cU = int64(uint64(a4)>>(uint(x)%64)) + cT&w
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = int64(uint64(cS)>>(uint(x)%64)) + cU&w
	cV = int64(uint64(cT) >> (uint(x) % 64))
	cW = aZ&w + cV
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = cR&w + int64(uint64(cW)>>(uint(x)%64))
	cX = int64(uint64(cU) >> (uint(x) % 64))
	*(*int64)(unsafe.Add(a, uint32(f))) = cX + cW&w
	cY = cV + cO
	cZ = a3&w + int64(uint64(cY)>>(uint(x)%64))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = cS&w + int64(uint64(cZ)>>(uint(x)%64))
	c0 = cY&w + int64(uint64(a2)>>(uint(x)%64)) + cX
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = cZ&w + int64(uint64(c0)>>(uint(x)%64))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = c0&w + int64(uint64(cQ)>>(uint(x)%64))
	J = c + 256
	K = c - -64
	g0 = *(*int64)(unsafe.Add(a, uint32(J)))
	g1 = *(*int64)(unsafe.Add(a, uint32(K)))
	W = 144115188075855870
	a5 = g0 - g1 + W
	*(*int64)(unsafe.Add(a, uint32(b))) = a5
	g2 = *(*int64)(unsafe.Add(a, uint32(J)+8))
	g3 = *(*int64)(unsafe.Add(a, uint32(K)+8))
	a6 = g2 - g3 + W
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a6
	g4 = *(*int64)(unsafe.Add(a, uint32(J)+16))
	g5 = *(*int64)(unsafe.Add(a, uint32(K)+16))
	a7 = g4 - g5 + W
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a7
	g6 = *(*int64)(unsafe.Add(a, uint32(J)+24))
	g7 = *(*int64)(unsafe.Add(a, uint32(K)+24))
	a8 = g6 - g7 + W
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a8
	g8 = *(*int64)(unsafe.Add(a, uint32(J)+32))
	g9 = *(*int64)(unsafe.Add(a, uint32(K)+32))
	c1 = g8 - g9 + 144115188075855868
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c1
	ha = *(*int64)(unsafe.Add(a, uint32(J)+40))
	hb = *(*int64)(unsafe.Add(a, uint32(K)+40))
	a9 = ha - hb + W
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a9
	hc = *(*int64)(unsafe.Add(a, uint32(J)+48))
	hd = *(*int64)(unsafe.Add(a, uint32(K)+48))
	ba = hc - hd + W
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ba
	he = *(*int64)(unsafe.Add(a, uint32(K)+56))
	hf = *(*int64)(unsafe.Add(a, uint32(J)+56))
	y = 72057594037927935
	z = 56
	c2 = a7&y + int64(uint64(a6)>>(uint(z)%64))
	c3 = a8&y + int64(uint64(a7)>>(uint(z)%64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = int64(uint64(c2)>>(uint(z)%64)) + c3&y
	c4 = a6&y + int64(uint64(a5)>>(uint(z)%64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c2&y + int64(uint64(c4)>>(uint(z)%64))
	c5 = ba&y + int64(uint64(a9)>>(uint(z)%64))
	c6 = hf - he + W
	c7 = int64(uint64(ba)>>(uint(z)%64)) + c6&y
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = int64(uint64(c5)>>(uint(z)%64)) + c7&y
	c8 = int64(uint64(c6) >> (uint(z) % 64))
	c9 = a5&y + c8
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c4&y + int64(uint64(c9)>>(uint(z)%64))
	da = int64(uint64(c7) >> (uint(z) % 64))
	*(*int64)(unsafe.Add(a, uint32(b))) = da + c9&y
	db = c8 + c1
	dc = a9&y + int64(uint64(db)>>(uint(z)%64))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c5&y + int64(uint64(dc)>>(uint(z)%64))
	dd = db&y + int64(uint64(a8)>>(uint(z)%64)) + da
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dc&y + int64(uint64(dd)>>(uint(z)%64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dd&y + int64(uint64(c3)>>(uint(z)%64))
	Fn15344(m, l0, d)
	a = m.M
	de = *(*int64)(unsafe.Add(a, uint32(l0)))
	bb = de + de
	*(*int64)(unsafe.Add(a, uint32(d))) = bb
	df = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	bc = df + df
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bc
	dg = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	bd = dg + dg
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bd
	dh = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	be = dh + dh
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = be
	di = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	dj = di + di
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	bf = dk + dk
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = bf
	dl = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	bg = dl + dl
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = bg
	dm = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	A = 72057594037927935
	B = 56
	dn = bd&A + int64(uint64(bc)>>(uint(B)%64))
	do = be&A + int64(uint64(bd)>>(uint(B)%64))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = int64(uint64(dn)>>(uint(B)%64)) + do&A
	dp = bc&A + int64(uint64(bb)>>(uint(B)%64))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = dn&A + int64(uint64(dp)>>(uint(B)%64))
	dq = bg&A + int64(uint64(bf)>>(uint(B)%64))
	dr = dm + dm
	ds = int64(uint64(bg)>>(uint(B)%64)) + dr&A
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = int64(uint64(dq)>>(uint(B)%64)) + ds&A
	dt = int64(uint64(dr) >> (uint(B) % 64))
	du = bb&A + dt
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = dp&A + int64(uint64(du)>>(uint(B)%64))
	dv = int64(uint64(ds) >> (uint(B) % 64))
	*(*int64)(unsafe.Add(a, uint32(d))) = dv + du&A
	dw = dt + dj
	dx = bf&A + int64(uint64(dw)>>(uint(B)%64))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = dq&A + int64(uint64(dx)>>(uint(B)%64))
	dy = dw&A + int64(uint64(be)>>(uint(B)%64)) + dv
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = dx&A + int64(uint64(dy)>>(uint(B)%64))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = dy&A + int64(uint64(do)>>(uint(B)%64))
	F = c + 256
	hg = *(*int64)(unsafe.Add(a, uint32(d)))
	hh = *(*int64)(unsafe.Add(a, uint32(c)))
	X = 144115188075855870
	bh = hg - hh + X
	*(*int64)(unsafe.Add(a, uint32(F))) = bh
	hi = *(*int64)(unsafe.Add(a, uint32(d)+8))
	hj = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bi = hi - hj + X
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = bi
	hk = *(*int64)(unsafe.Add(a, uint32(d)+16))
	hl = *(*int64)(unsafe.Add(a, uint32(c)+16))
	bj = hk - hl + X
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = bj
	hm = *(*int64)(unsafe.Add(a, uint32(d)+24))
	hn = *(*int64)(unsafe.Add(a, uint32(c)+24))
	bk = hm - hn + X
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = bk
	ho = *(*int64)(unsafe.Add(a, uint32(d)+32))
	hp = *(*int64)(unsafe.Add(a, uint32(c)+32))
	dz = ho - hp + 144115188075855868
	*(*int64)(unsafe.Add(a, uint32(F)+32)) = dz
	hq = *(*int64)(unsafe.Add(a, uint32(d)+40))
	hr = *(*int64)(unsafe.Add(a, uint32(c)+40))
	bl = hq - hr + X
	*(*int64)(unsafe.Add(a, uint32(F)+40)) = bl
	hs = *(*int64)(unsafe.Add(a, uint32(d)+48))
	ht = *(*int64)(unsafe.Add(a, uint32(c)+48))
	bm = hs - ht + X
	*(*int64)(unsafe.Add(a, uint32(F)+48)) = bm
	hu = *(*int64)(unsafe.Add(a, uint32(c)+56))
	hv = *(*int64)(unsafe.Add(a, uint32(d)+56))
	C = 72057594037927935
	D = 56
	dA = bj&C + int64(uint64(bi)>>(uint(D)%64))
	dB = bk&C + int64(uint64(bj)>>(uint(D)%64))
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = int64(uint64(dA)>>(uint(D)%64)) + dB&C
	dC = bi&C + int64(uint64(bh)>>(uint(D)%64))
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = dA&C + int64(uint64(dC)>>(uint(D)%64))
	dD = bm&C + int64(uint64(bl)>>(uint(D)%64))
	dE = hv - hu + X
	dF = int64(uint64(bm)>>(uint(D)%64)) + dE&C
	*(*int64)(unsafe.Add(a, uint32(F)+56)) = int64(uint64(dD)>>(uint(D)%64)) + dF&C
	dG = int64(uint64(dE) >> (uint(D) % 64))
	dH = bh&C + dG
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = dC&C + int64(uint64(dH)>>(uint(D)%64))
	dI = int64(uint64(dF) >> (uint(D) % 64))
	*(*int64)(unsafe.Add(a, uint32(F))) = dI + dH&C
	dJ = dG + dz
	dK = bl&C + int64(uint64(dJ)>>(uint(D)%64))
	*(*int64)(unsafe.Add(a, uint32(F)+48)) = dD&C + int64(uint64(dK)>>(uint(D)%64))
	dL = dJ&C + int64(uint64(bk)>>(uint(D)%64)) + dI
	*(*int64)(unsafe.Add(a, uint32(F)+40)) = dK&C + int64(uint64(dL)>>(uint(D)%64))
	*(*int64)(unsafe.Add(a, uint32(F)+32)) = dL&C + int64(uint64(dB)>>(uint(D)%64))
	Z = c + 256
	bp = c + 128
	Fn15342(m, l0, Z, bp)
	a = m.M
	Fn15342(m, d, b, Z)
	a = m.M
	Fn15342(m, g, b, c)
	a = m.M
	Fn15342(m, b, bp, c)
	a = m.M
	Fn15844(m, Z, 64)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	Fn15844(m, c+128, 64)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	Fn15844(m, c - -64, 64)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	Fn15844(m, c, 64)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	Fn15844(m, c+192, 57)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	m.G0 = c + 320
	if dP != 0 {
		goto d
	}
	dM = bx
e:
	return base.I32_wrap_i64(fp & dM)
b:
	bx = -1
	goto c
a:
	return 0
d:
	dM = 0
	goto e
}
func Fn16433(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var b, e1, f, e2, d, e3, n, e4, o, e5, p, q, e6, e7, e8, e9 int32
	var fa, fb, fc, fd, H, I, J, fe, cb, ff, K, r, cc, cd, ce, L int32
	var cf, cg, N, O, ch, ci, P, Q, cj, R, S, ck, T, U, cl, cm int32
	var cn, co, cp, cq, cr, cs, fg, V, ct, cu, W, cv, X, Y, cw, Z int32
	var aa, cx, ab, ac, cy, cz, ad, ae, af, ag, fh, cA, fi, ah, s, cB int32
	var cC, cD, ai, cE, cF, aj, ak, cG, cH, al, am, cI, an, ao, cJ, ap int32
	var aq, cK, cL, cM, cN, cO, cP, cQ, cR, fj, ar, cS, cT, as, cU, at int32
	var au, cV, av, aw, cW, ax, ay, cX, cY, az, cZ, c0, c1, fk, aA, fl int32
	var t, fm, g, fn, u, fo, h, fp, c2, fq, i, fr, j, fs, c3, l int32
	var ft, aB, aC, aD, fu, c4, fv, aE, v, c5, c6, c7, aF, c8, c9, aG int32
	var aH, da, db, aI, aJ, dc, aK, aL, dd, aM, aN, de, df, dg, dh, di int32
	var dj, dk, dl, fw, aO, dm, dn, aP, do, aQ, aR, dp, aS, aT, dq, aU int32
	var aV, dr, ds, aW, fx, aX, aY, aZ, fy, dt, fz, a0, w, du, dv, dw int32
	var a1, dx, dy, a2, a3, dz, dA, a4, a5, dB, a6, a7, dC, a8, a9, dD int32
	var dE, dF, dG, dH, dI, dJ, dK, fA, ba, dL, dM, bb, dN, bc, bd, dO int32
	var be, bf, dP, bg, bh, dQ, dR, bi, fB, fC, fD, fE, fF, fG, fH, fI int32
	var fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY int32
	var fZ, dS, dT, dU, dV, dW, dX, bj, dY, f0, f1, f2, f3, f4, f5, f6 int32
	var f7, dZ, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, bk, x int32
	var d0, bl, bm, bn, gk, d1, gl, bo, y, d2, d3, d4, bp, d5, d6, bq int32
	var br, d7, d8, bs, bt, d9, bu, bv, ea, bw, bx, eb, ec, ed, ee, ef int32
	var eg, eh, ei, gm, by, ej, ek, bz, el, bA, bB, em, bC, bD, en, bE int32
	var bF, eo, ep, bG, k, gn, gp, gq, gr, gs, gt, gu, eq, gv, er, gw int32
	var es, bH, gx, z, et, A, bI, bJ, eu, ev, gy, gz, bK, bL, bM, ew int32
	var gA, gB, bN, gC, gD, ex, ey, gE, gF, gG, gH, gI, gJ, gK, ez, gL int32
	var eA, bO, gM, B, eB, C, bP, bQ, eC, eD, gN, gO, bR, bS, bT, eE int32
	var gP, gQ, bU, gR, gS, eF, eG, eH, eI, gT, bV, eJ, gU, gV, eK, gW int32
	var gX, gY, gZ, g0, c, g1, eL, g2, eM, bW, g3, D, eN, E, bX, bY int32
	var eO, eP, g4, g5, bZ, b0, b1, eQ, g6, g7, b2, g8, g9, eR, eS, e int32
	var ha, hb, hc, hd, eT, he, eU, b3, hf, F, eV, G, b4, b5, eW, eX int32
	var hg, hh, b6, b7, b8, eY, hi, hj, b9, hk, hl, eZ, e0, ca int32
	_, _, _, _, _ = ft, gn, gE, gJ, gZ
	b = 0
	if l0 == b {
		ca = b
		goto f
	}
	if l1 == 0 {
		ca = b
		goto f
	}
	Fn14317(m, l4)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	f = Fn14319(m, l4)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	d = Fn14319(m, l4)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	n = Fn14319(m, l4)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	o = Fn14319(m, l4)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	if f == 0 {
		e = b
		goto c
	}
	if d == 0 {
		e = b
		goto c
	}
	if n == 0 {
		e = b
		goto c
	}
	if o == 0 {
		e = b
		goto c
	}
	if 4095 < l2 {
		goto B
	}
	if 3071 < l2 {
		goto C
	}
	if l2 < 2048 {
		e = b
		goto c
	}
	p = 141
	q = 38
g:
	e6 = Fn14680(m, n, p, 0, 1, l4)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	if e6 == 0 {
		e = b
		goto c
	}
	e8 = Fn14680(m, o, p, 0, 1, l4)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	if e8 == 0 {
		e = b
		goto c
	}
	fa = Fn16434(m, n, f, l4, q, l5)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	if fa == 0 {
		e = b
		goto c
	}
	fc = Fn16434(m, o, d, l4, q, l5)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	if fc == 0 {
		e = b
		goto c
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, uint32(f)+4))
	J = I - 1
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if fe&4 != 0 {
		goto D
	}
	if I == 0 {
		goto E
	}
	fg = *(*int32)(unsafe.Add(a, uint32(f)))
	V = *(*int32)(unsafe.Add(a, uint32(fg+J<<2)))
	ct = 0
	cu = 16
	W = int32(uint32(V) >> (uint(cu) % 32))
	if W != 0 {
		goto F
	}
	cv = ct
G:
	if W != 0 {
		goto H
	}
	X = V
I:
	Y = int32(uint32(X) >> 8)
	if Y != 0 {
		goto J
	}
	cw = 0
K:
	if Y != 0 {
		goto L
	}
	Z = X
M:
	aa = int32(uint32(Z) >> 4)
	if aa != 0 {
		goto N
	}
	cx = 0
O:
	if aa != 0 {
		goto P
	}
	ab = Z
Q:
	ac = int32(uint32(ab) >> 2)
	if ac != 0 {
		goto R
	}
	cy = 0
S:
	if ac != 0 {
		goto T
	}
	cz = ab
U:
	ad = J<<5 | base.B2i32(V != ct) | cv | cw | cx | cy + base.B2i32(1 < uint32(cz))
h:
	ae = 0
	af = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ag = af - 1
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if fh&4 != 0 {
		goto V
	}
	if af == 0 {
		goto W
	}
	fj = *(*int32)(unsafe.Add(a, uint32(d)))
	ar = *(*int32)(unsafe.Add(a, uint32(fj+ag<<2)))
	cS = 0
	cT = 16
	as = int32(uint32(ar) >> (uint(cT) % 32))
	if as != 0 {
		goto X
	}
	cU = cS
Y:
	if as != 0 {
		goto Z
	}
	at = ar
aa:
	au = int32(uint32(at) >> 8)
	if au != 0 {
		goto ab
	}
	cV = 0
ac:
	if au != 0 {
		goto ad
	}
	av = at
ae:
	aw = int32(uint32(av) >> 4)
	if aw != 0 {
		goto af
	}
	cW = 0
ag:
	if aw != 0 {
		goto ah
	}
	ax = av
ai:
	ay = int32(uint32(ax) >> 2)
	if ay != 0 {
		goto aj
	}
	cX = 0
ak:
	if ay != 0 {
		goto al
	}
	cY = ax
am:
	az = ag<<5 | base.B2i32(ar != cS) | cU | cV | cW | cX + base.B2i32(1 < uint32(cY))
i:
	if l6 != 0 {
		goto an
	}
	cZ = 0
ao:
	if 3071 < uint32(l2) {
		goto ap
	}
	c0 = 1007
aq:
	if 4095 < l2 {
		goto ar
	}
	c1 = c0
as:
	if cZ+c1 <= ad+az {
		e = b
		goto c
	}
	Fn14317(m, l4)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	aA = Fn14319(m, l4)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	t = Fn14319(m, l4)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	g = Fn14319(m, l4)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	u = Fn14319(m, l4)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	h = Fn14319(m, l4)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	c2 = Fn14319(m, l4)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	i = Fn14319(m, l4)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	j = Fn14319(m, l4)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	if j == 0 {
		c = b
		goto b
	}
	c3 = 1
	l = l2 >> (uint(c3) % 32)
	ft = 23545728
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[102]))
	aD = aC - c3
	fu = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if fu&4 != 0 {
		goto at
	}
	if aC == 0 {
		goto au
	}
	fw = *(*int32)(unsafe.Add(a, _consts[104]))
	aO = *(*int32)(unsafe.Add(a, uint32(fw+aD<<2)))
	dm = 0
	dn = 16
	aP = int32(uint32(aO) >> (uint(dn) % 32))
	if aP != 0 {
		goto av
	}
	do = dm
aw:
	if aP != 0 {
		goto ax
	}
	aQ = aO
ay:
	aR = int32(uint32(aQ) >> 8)
	if aR != 0 {
		goto az
	}
	dp = 0
aA:
	if aR != 0 {
		goto aB
	}
	aS = aQ
aC:
	aT = int32(uint32(aS) >> 4)
	if aT != 0 {
		goto aD
	}
	dq = 0
aE:
	if aT != 0 {
		goto aF
	}
	aU = aS
aG:
	aV = int32(uint32(aU) >> 2)
	if aV != 0 {
		goto aH
	}
	dr = 0
aI:
	if aV != 0 {
		goto aJ
	}
	ds = aU
aK:
	aW = aD<<5 | base.B2i32(aO != dm) | do | dp | dq | dr + base.B2i32(1 < uint32(ds))
j:
	if l < aW {
		c = b
		goto b
	}
	fx = 23545728
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[102]))
	aZ = aY - 1
	fy = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if fy&4 != 0 {
		goto aL
	}
	if aY == 0 {
		goto aM
	}
	fA = *(*int32)(unsafe.Add(a, _consts[104]))
	ba = *(*int32)(unsafe.Add(a, uint32(fA+aZ<<2)))
	dL = 0
	dM = 16
	bb = int32(uint32(ba) >> (uint(dM) % 32))
	if bb != 0 {
		goto aN
	}
	dN = dL
aO:
	if bb != 0 {
		goto aP
	}
	bc = ba
aQ:
	bd = int32(uint32(bc) >> 8)
	if bd != 0 {
		goto aR
	}
	dO = 0
aS:
	if bd != 0 {
		goto aT
	}
	be = bc
aU:
	bf = int32(uint32(be) >> 4)
	if bf != 0 {
		goto aV
	}
	dP = 0
aW:
	if bf != 0 {
		goto aX
	}
	bg = be
aY:
	bh = int32(uint32(bg) >> 2)
	if bh != 0 {
		goto aZ
	}
	dQ = 0
a0:
	if bh != 0 {
		goto a1
	}
	dR = bg
a2:
	bi = aZ<<5 | base.B2i32(ba != dL) | dN | dO | dP | dQ + base.B2i32(1 < uint32(dR))
k:
	fB = Fn14419(m, aA, fx, l-bi)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	if fB == 0 {
		c = b
		goto b
	}
	fD = Fn14419(m, t, 23344248, l)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	if fD == 0 {
		c = b
		goto b
	}
	fF = Fn14383(m, t, t, aA)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	if fF == 0 {
		c = b
		goto b
	}
	fH = Fn14417(m, j, f)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	if fH == 0 {
		c = b
		goto b
	}
	fJ = Fn14396(m, u, j, d, l4)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	if fJ == 0 {
		c = b
		goto b
	}
	fL = Fn14396(m, g, d, j, l4)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	if fL == 0 {
		c = b
		goto b
	}
	fN = Fn14413(m, g, g, d, l4)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	if fN == 0 {
		c = b
		goto b
	}
	fP = Fn14413(m, u, u, j, l4)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	if fP == 0 {
		c = b
		goto b
	}
	fR = Fn14383(m, g, g, u)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	if fR == 0 {
		c = b
		goto b
	}
	fT = Fn14413(m, h, j, d, l4)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	if fT == 0 {
		c = b
		goto b
	}
	fV = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if fV != 0 {
		goto a3
	}
a4:
	if l6 != 0 {
		goto a5
	}
	dS = h
a6:
	dT = 1
	dU = l * 20
	if dU <= dT {
		goto a7
	}
	dV = dU
a8:
	if 2047 < l2 {
		goto a9
	}
	dW = 0
ba:
	if 3071 < l2 {
		goto bb
	}
	dX = dW
bc:
	bj = 0
l:
	if bj == 0 {
		goto bd
	}
	f4 = Fn14388(m, l0, g, l1, h, l4)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	if f4 == 0 {
		goto be
	}
	f6 = Fn14380(m, l0, l0, l1)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	if f6 == 0 {
		goto bf
	}
	if l6 == 0 {
		goto m
	}
	dZ = 0
	f8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	if l6 == f9&7 {
		x = 1
		goto d
	}
	ga = Fn14380(m, l0, l0, h)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	if ga == 0 {
		bk = dZ
		goto e
	}
	gc = *(*int32)(unsafe.Add(a, uint32(l0)))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	if l6 == gd&7 {
		x = 1
		goto d
	}
	ge = Fn14380(m, l0, l0, h)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	if ge == 0 {
		bk = dZ
		goto e
	}
	gg = *(*int32)(unsafe.Add(a, uint32(l0)))
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	if gh&7 == l6 {
		bk = 1
		goto e
	}
	gi = Fn14380(m, l0, l0, h)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	x = base.B2i32(gi != 0)
d:
	if x != 0 {
		goto m
	}
	c = 0
b:
	Fn14346(m, i)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	if l4 != 0 {
		goto bg
	}
n:
	e = c
c:
	Fn14346(m, f)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	Fn14346(m, d)
	a = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	Fn14346(m, n)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	Fn14346(m, o)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	if l4 != 0 {
		goto bh
	}
o:
	ca = e
f:
	return ca
a:
	return 0
B:
	p = 201
	q = 44
	goto g
C:
	p = 171
	q = 41
	goto g
D:
	cb = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 0 < cb {
		goto bi
	}
	cr = H
bj:
	if I != 0 {
		goto bk
	}
	cs = 0
bl:
	ad = cs
	goto h
bi:
	ff = *(*int32)(unsafe.Add(a, uint32(f)))
	K = ff
	r = J
	cc = H
	cd = cb
	ce = H
bm:
	if r != 0 {
		goto bn
	}
	L = -1
bo:
	cf = 0
	cg = 16
	N = *(*int32)(unsafe.Add(a, uint32(K)))
	O = int32(uint32(N) >> (uint(cg) % 32))
	if O != 0 {
		goto bp
	}
	ch = cf
bq:
	ci = 0
	if O != 0 {
		goto br
	}
	P = N
bs:
	Q = int32(uint32(P) >> 8)
	if Q != 0 {
		goto bt
	}
	cj = ci
bu:
	if Q != 0 {
		goto bv
	}
	R = P
bw:
	S = int32(uint32(R) >> 4)
	if S != 0 {
		goto bx
	}
	ck = 0
by:
	if S != 0 {
		goto bz
	}
	T = R
bA:
	U = int32(uint32(T) >> 2)
	if U != 0 {
		goto bB
	}
	cl = 0
bC:
	if U != 0 {
		goto bD
	}
	cm = T
bE:
	if r != 0 {
		goto bF
	}
	cn = ch | base.B2i32(N != ci) | cj | ck | cl + base.B2i32(1 < uint32(cm))
bG:
	co = (L^-1)&32 + cc + cn
	cp = 1
	cq = cd - cp
	if cq != 0 {
		K = K + 4
		r = r - cp
		cc = co
		cd = cq
		ce = L
		goto bm
	}
	cr = co
	goto bj
bn:
	L = ce
	goto bo
bp:
	ch = cg
	goto bq
br:
	P = O
	goto bs
bt:
	cj = 8
	goto bu
bv:
	R = Q
	goto bw
bx:
	ck = 4
	goto by
bz:
	T = S
	goto bA
bB:
	cl = 2
	goto bC
bD:
	cm = U
	goto bE
bF:
	cn = cf
	goto bG
bk:
	cs = cr
	goto bl
E:
	ad = 0
	goto h
F:
	cv = cu
	goto G
H:
	X = W
	goto I
J:
	cw = 8
	goto K
L:
	Z = Y
	goto M
N:
	cx = 4
	goto O
P:
	ab = aa
	goto Q
R:
	cy = 2
	goto S
T:
	cz = ac
	goto U
V:
	cA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0 < cA {
		goto bH
	}
	cQ = ae
bI:
	if af != 0 {
		goto bJ
	}
	cR = 0
bK:
	az = cR
	goto i
bH:
	fi = *(*int32)(unsafe.Add(a, uint32(d)))
	ah = fi
	s = ag
	cB = ae
	cC = cA
	cD = ae
bL:
	if s != 0 {
		goto bM
	}
	ai = -1
bN:
	cE = 0
	cF = 16
	aj = *(*int32)(unsafe.Add(a, uint32(ah)))
	ak = int32(uint32(aj) >> (uint(cF) % 32))
	if ak != 0 {
		goto bO
	}
	cG = cE
bP:
	cH = 0
	if ak != 0 {
		goto bQ
	}
	al = aj
bR:
	am = int32(uint32(al) >> 8)
	if am != 0 {
		goto bS
	}
	cI = cH
bT:
	if am != 0 {
		goto bU
	}
	an = al
bV:
	ao = int32(uint32(an) >> 4)
	if ao != 0 {
		goto bW
	}
	cJ = 0
bX:
	if ao != 0 {
		goto bY
	}
	ap = an
bZ:
	aq = int32(uint32(ap) >> 2)
	if aq != 0 {
		goto b0
	}
	cK = 0
b1:
	if aq != 0 {
		goto b2
	}
	cL = ap
b3:
	if s != 0 {
		goto b4
	}
	cM = cG | base.B2i32(aj != cH) | cI | cJ | cK + base.B2i32(1 < uint32(cL))
b5:
	cN = (ai^-1)&32 + cB + cM
	cO = 1
	cP = cC - cO
	if cP != 0 {
		ah = ah + 4
		s = s - cO
		cB = cN
		cC = cP
		cD = ai
		goto bL
	}
	cQ = cN
	goto bI
bM:
	ai = cD
	goto bN
bO:
	cG = cF
	goto bP
bQ:
	al = ak
	goto bR
bS:
	cI = 8
	goto bT
bU:
	an = am
	goto bV
bW:
	cJ = 4
	goto bX
bY:
	ap = ao
	goto bZ
b0:
	cK = 2
	goto b1
b2:
	cL = aq
	goto b3
b4:
	cM = cE
	goto b5
bJ:
	cR = cQ
	goto bK
W:
	az = 0
	goto i
X:
	cU = cT
	goto Y
Z:
	at = as
	goto aa
ab:
	cV = 8
	goto ac
ad:
	av = au
	goto ae
af:
	cW = 4
	goto ag
ah:
	ax = aw
	goto ai
aj:
	cX = 2
	goto ak
al:
	cY = ay
	goto am
an:
	cZ = -3
	goto ao
ap:
	c0 = 1518
	goto aq
ar:
	c1 = 2030
	goto as
at:
	c4 = *(*int32)(unsafe.Add(a, _consts[105]))
	if 0 < c4 {
		goto b6
	}
	dk = aB
b7:
	if aC != 0 {
		goto b8
	}
	dl = 0
b9:
	aW = dl
	goto j
b6:
	fv = *(*int32)(unsafe.Add(a, _consts[104]))
	aE = fv
	v = aD
	c5 = aB
	c6 = c4
	c7 = aB
ca:
	if v != 0 {
		goto cb
	}
	aF = -1
cc:
	c8 = 0
	c9 = 16
	aG = *(*int32)(unsafe.Add(a, uint32(aE)))
	aH = int32(uint32(aG) >> (uint(c9) % 32))
	if aH != 0 {
		goto cd
	}
	da = c8
ce:
	db = 0
	if aH != 0 {
		goto cf
	}
	aI = aG
cg:
	aJ = int32(uint32(aI) >> 8)
	if aJ != 0 {
		goto ch
	}
	dc = db
ci:
	if aJ != 0 {
		goto cj
	}
	aK = aI
ck:
	aL = int32(uint32(aK) >> 4)
	if aL != 0 {
		goto cl
	}
	dd = 0
cm:
	if aL != 0 {
		goto cn
	}
	aM = aK
co:
	aN = int32(uint32(aM) >> 2)
	if aN != 0 {
		goto cp
	}
	de = 0
cq:
	if aN != 0 {
		goto cr
	}
	df = aM
cs:
	if v != 0 {
		goto ct
	}
	dg = da | base.B2i32(aG != db) | dc | dd | de + base.B2i32(1 < uint32(df))
cu:
	dh = (aF^-1)&32 + c5 + dg
	di = 1
	dj = c6 - di
	if dj != 0 {
		aE = aE + 4
		v = v - di
		c5 = dh
		c6 = dj
		c7 = aF
		goto ca
	}
	dk = dh
	goto b7
cb:
	aF = c7
	goto cc
cd:
	da = c9
	goto ce
cf:
	aI = aH
	goto cg
ch:
	dc = 8
	goto ci
cj:
	aK = aJ
	goto ck
cl:
	dd = 4
	goto cm
cn:
	aM = aL
	goto co
cp:
	de = 2
	goto cq
cr:
	df = aN
	goto cs
ct:
	dg = c8
	goto cu
b8:
	dl = dk
	goto b9
au:
	aW = 0
	goto j
av:
	do = dn
	goto aw
ax:
	aQ = aP
	goto ay
az:
	dp = 8
	goto aA
aB:
	aS = aR
	goto aC
aD:
	dq = 4
	goto aE
aF:
	aU = aT
	goto aG
aH:
	dr = 2
	goto aI
aJ:
	ds = aV
	goto aK
aL:
	dt = *(*int32)(unsafe.Add(a, _consts[105]))
	if 0 < dt {
		goto cv
	}
	dJ = aX
cw:
	if aY != 0 {
		goto cx
	}
	dK = 0
cy:
	bi = dK
	goto k
cv:
	fz = *(*int32)(unsafe.Add(a, _consts[104]))
	a0 = fz
	w = aZ
	du = aX
	dv = dt
	dw = aX
cz:
	if w != 0 {
		goto cA
	}
	a1 = -1
cB:
	dx = 0
	dy = 16
	a2 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a3 = int32(uint32(a2) >> (uint(dy) % 32))
	if a3 != 0 {
		goto cC
	}
	dz = dx
cD:
	dA = 0
	if a3 != 0 {
		goto cE
	}
	a4 = a2
cF:
	a5 = int32(uint32(a4) >> 8)
	if a5 != 0 {
		goto cG
	}
	dB = dA
cH:
	if a5 != 0 {
		goto cI
	}
	a6 = a4
cJ:
	a7 = int32(uint32(a6) >> 4)
	if a7 != 0 {
		goto cK
	}
	dC = 0
cL:
	if a7 != 0 {
		goto cM
	}
	a8 = a6
cN:
	a9 = int32(uint32(a8) >> 2)
	if a9 != 0 {
		goto cO
	}
	dD = 0
cP:
	if a9 != 0 {
		goto cQ
	}
	dE = a8
cR:
	if w != 0 {
		goto cS
	}
	dF = dz | base.B2i32(a2 != dA) | dB | dC | dD + base.B2i32(1 < uint32(dE))
cT:
	dG = (a1^-1)&32 + du + dF
	dH = 1
	dI = dv - dH
	if dI != 0 {
		a0 = a0 + 4
		w = w - dH
		du = dG
		dv = dI
		dw = a1
		goto cz
	}
	dJ = dG
	goto cw
cA:
	a1 = dw
	goto cB
cC:
	dz = dy
	goto cD
cE:
	a4 = a3
	goto cF
cG:
	dB = 8
	goto cH
cI:
	a6 = a5
	goto cJ
cK:
	dC = 4
	goto cL
cM:
	a8 = a7
	goto cN
cO:
	dD = 2
	goto cP
cQ:
	dE = a9
	goto cR
cS:
	dF = dx
	goto cT
cx:
	dK = dJ
	goto cy
aM:
	bi = 0
	goto k
aN:
	dN = dM
	goto aO
aP:
	bc = bb
	goto aQ
aR:
	dO = 8
	goto aS
aT:
	be = bd
	goto aU
aV:
	dP = 4
	goto aW
aX:
	bg = bf
	goto aY
aZ:
	dQ = 2
	goto a0
a1:
	dR = bh
	goto a2
a3:
	fW = Fn14380(m, g, g, h)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	if fW == 0 {
		c = b
		goto b
	}
	goto a4
a5:
	fY = Fn14419(m, c2, h, 2)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	if fY == 0 {
		c = b
		goto b
	}
	dS = c2
	goto a6
a7:
	dV = dT
	goto a8
a9:
	dW = 5
	goto ba
bb:
	dX = 4
	goto bc
bd:
	dY = 0
	f0 = Fn14681(m, l1, t, l4)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	if f0 == 0 {
		c = dY
		goto b
	}
	f2 = Fn14380(m, l1, l1, aA)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	if f2 == 0 {
		c = dY
		goto b
	}
	bj = 1
	goto l
be:
	c = 0
	goto b
bf:
	c = 0
	goto b
m:
	d0 = dV
cU:
	bl = 0
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bn = bm - 1
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if gk&4 != 0 {
		goto cV
	}
	if bm == 0 {
		goto cW
	}
	gm = *(*int32)(unsafe.Add(a, uint32(l0)))
	by = *(*int32)(unsafe.Add(a, uint32(gm+bn<<2)))
	ej = 0
	ek = 16
	bz = int32(uint32(by) >> (uint(ek) % 32))
	if bz != 0 {
		goto cX
	}
	el = ej
cY:
	if bz != 0 {
		goto cZ
	}
	bA = by
c0:
	bB = int32(uint32(bA) >> 8)
	if bB != 0 {
		goto c1
	}
	em = 0
c2:
	if bB != 0 {
		goto c3
	}
	bC = bA
c4:
	bD = int32(uint32(bC) >> 4)
	if bD != 0 {
		goto c5
	}
	en = 0
c6:
	if bD != 0 {
		goto c7
	}
	bE = bC
c8:
	bF = int32(uint32(bE) >> 2)
	if bF != 0 {
		goto c9
	}
	eo = 0
da:
	if bF != 0 {
		goto db
	}
	ep = bE
dc:
	bG = bn<<5 | base.B2i32(by != ej) | el | em | en | eo + base.B2i32(1 < uint32(ep))
p:
	if l < bG {
		goto dd
	}
	k = 0
	gn = Fn15156(m, l5, k, 2)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	gq = Fn14344(m, i, l0)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	if gq == 0 {
		c = k
		goto b
	}
	gs = Fn14430(m, i, 1)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	if gs == 0 {
		c = k
		goto b
	}
	Fn14317(m, l4)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	eq = Fn14319(m, l4)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	if eq == 0 {
		goto de
	}
	gE = Fn14963(m)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	gG = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = gG | 4
	gH = Fn14396(m, eq, i, l3, l4)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	gJ = Fn14964(m)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	if l4 != 0 {
		goto df
	}
q:
	eH = base.B2i32(gH != 0)
dg:
	if eH == 0 {
		goto r
	}
	eI = Fn15160(m, l0, dX, l4, l5)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	if 0 < eI {
		goto dh
	}
	bV = int32(uint32(eI)>>30) & 2
di:
	if bV == 0 {
		goto r
	}
	switch bV - 3 {
	case 0, 1, 2, 3:
		goto dj
	case 4:
		goto dk
	default:
		c = k
		goto b
	}
e:
	x = bk
	goto d
dd:
	bj = 0
	goto l
dj:
	base.Wasm_trap_unreachable()
	for {
	}
dk:
	gZ = Fn15156(m, l5, 3, 0)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	c = 1
	goto b
cV:
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 0 < d1 {
		goto dl
	}
	eh = bl
dm:
	if bm != 0 {
		goto dn
	}
	ei = 0
do:
	bG = ei
	goto p
dl:
	gl = *(*int32)(unsafe.Add(a, uint32(l0)))
	bo = gl
	y = bn
	d2 = bl
	d3 = d1
	d4 = bl
dp:
	if y != 0 {
		goto dq
	}
	bp = -1
dr:
	d5 = 0
	d6 = 16
	bq = *(*int32)(unsafe.Add(a, uint32(bo)))
	br = int32(uint32(bq) >> (uint(d6) % 32))
	if br != 0 {
		goto ds
	}
	d7 = d5
dt:
	d8 = 0
	if br != 0 {
		goto du
	}
	bs = bq
dv:
	bt = int32(uint32(bs) >> 8)
	if bt != 0 {
		goto dw
	}
	d9 = d8
dx:
	if bt != 0 {
		goto dy
	}
	bu = bs
dz:
	bv = int32(uint32(bu) >> 4)
	if bv != 0 {
		goto dA
	}
	ea = 0
dB:
	if bv != 0 {
		goto dC
	}
	bw = bu
dD:
	bx = int32(uint32(bw) >> 2)
	if bx != 0 {
		goto dE
	}
	eb = 0
dF:
	if bx != 0 {
		goto dG
	}
	ec = bw
dH:
	if y != 0 {
		goto dI
	}
	ed = d7 | base.B2i32(bq != d8) | d9 | ea | eb + base.B2i32(1 < uint32(ec))
dJ:
	ee = (bp^-1)&32 + d2 + ed
	ef = 1
	eg = d3 - ef
	if eg != 0 {
		bo = bo + 4
		y = y - ef
		d2 = ee
		d3 = eg
		d4 = bp
		goto dp
	}
	eh = ee
	goto dm
dq:
	bp = d4
	goto dr
ds:
	d7 = d6
	goto dt
du:
	bs = br
	goto dv
dw:
	d9 = 8
	goto dx
dy:
	bu = bt
	goto dz
dA:
	ea = 4
	goto dB
dC:
	bw = bv
	goto dD
dE:
	eb = 2
	goto dF
dG:
	ec = bx
	goto dH
dI:
	ed = d5
	goto dJ
dn:
	ei = eh
	goto do
cW:
	bG = 0
	goto p
cX:
	el = ek
	goto cY
cZ:
	bA = bz
	goto c0
c1:
	em = 8
	goto c2
c3:
	bC = bB
	goto c4
c5:
	en = 4
	goto c6
c7:
	bE = bD
	goto c8
c9:
	eo = 2
	goto da
db:
	ep = bF
	goto dc
r:
	eJ = d0 - 1
	if eJ == 0 {
		goto dK
	}
	gX = Fn14380(m, l0, l0, dS)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	if gX != 0 {
		d0 = eJ
		goto cU
	}
	c = k
	goto b
de:
	if l4 != 0 {
		goto dL
	}
s:
	eH = 0
	goto dg
dL:
	er = *(*int32)(unsafe.Add(a, uint32(l4)+36))
	if er != 0 {
		goto dM
	}
	gw = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	es = gw - 1
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = es
	bH = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	gx = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	z = *(*int32)(unsafe.Add(a, uint32(gx+es<<2)))
	if uint32(bH) <= uint32(z) {
		goto t
	}
	et = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	A = bH - z
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = et - A
	bI = 1
	bJ = (et - bI) & 15
	if A&bI == 0 {
		bK = A
		bL = bJ
		goto u
	}
	eu = 1
	ev = A - eu
	if bJ != 0 {
		bK = ev
		bL = bJ - eu
		goto u
	}
	gy = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	gz = *(*int32)(unsafe.Add(a, uint32(gy)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = gz
	bK = ev
	bL = 15
u:
	if bH == z+bI {
		goto t
	}
	bM = bL
	ew = bK
dN:
	if bM == 0 {
		goto dO
	}
	bN = bM - 1
dP:
	if bN != 0 {
		goto dQ
	}
	gC = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = gD
	ex = 15
dR:
	ey = ew - 2
	if ey != 0 {
		bM = ex
		ew = ey
		goto dN
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l4)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l4)+32)) = z
	goto s
dM:
	*(*int32)(unsafe.Add(a, uint32(l4)+36)) = er - 1
	goto s
dO:
	gA = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	gB = *(*int32)(unsafe.Add(a, uint32(gA)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = gB
	bN = 15
	goto dP
dQ:
	ex = bN - 1
	goto dR
df:
	ez = *(*int32)(unsafe.Add(a, uint32(l4)+36))
	if ez != 0 {
		goto dS
	}
	gL = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	eA = gL - 1
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = eA
	bO = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	gM = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	B = *(*int32)(unsafe.Add(a, uint32(gM+eA<<2)))
	if uint32(bO) <= uint32(B) {
		goto v
	}
	eB = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	C = bO - B
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = eB - C
	bP = 1
	bQ = (eB - bP) & 15
	if C&bP == 0 {
		bR = C
		bS = bQ
		goto w
	}
	eC = 1
	eD = C - eC
	if bQ != 0 {
		bR = eD
		bS = bQ - eC
		goto w
	}
	gN = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = gO
	bR = eD
	bS = 15
w:
	if bO == B+bP {
		goto v
	}
	bT = bS
	eE = bR
dT:
	if bT == 0 {
		goto dU
	}
	bU = bT - 1
dV:
	if bU != 0 {
		goto dW
	}
	gR = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	gS = *(*int32)(unsafe.Add(a, uint32(gR)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = gS
	eF = 15
dX:
	eG = eE - 2
	if eG != 0 {
		bT = eF
		eE = eG
		goto dT
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l4)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l4)+32)) = B
	goto q
dS:
	*(*int32)(unsafe.Add(a, uint32(l4)+36)) = ez - 1
	goto q
dU:
	gP = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = gQ
	bU = 15
	goto dV
dW:
	eF = bU - 1
	goto dX
dh:
	bV = 7
	goto di
dK:
	Fn14959(m)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	Fn14960(m, 8988047, 437, 8820578)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	eK = 0
	Fn14961(m, 3, 121, eK, eK)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	c = k
	goto b
bg:
	eL = *(*int32)(unsafe.Add(a, uint32(l4)+36))
	if eL != 0 {
		goto dY
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	eM = g2 - 1
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = eM
	bW = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	g3 = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	D = *(*int32)(unsafe.Add(a, uint32(g3+eM<<2)))
	if uint32(bW) <= uint32(D) {
		goto x
	}
	eN = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	E = bW - D
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = eN - E
	bX = 1
	bY = (eN - bX) & 15
	if E&bX == 0 {
		bZ = E
		b0 = bY
		goto y
	}
	eO = 1
	eP = E - eO
	if bY != 0 {
		bZ = eP
		b0 = bY - eO
		goto y
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = g5
	bZ = eP
	b0 = 15
y:
	if bW == D+bX {
		goto x
	}
	b1 = b0
	eQ = bZ
dZ:
	if b1 == 0 {
		goto d0
	}
	b2 = b1 - 1
d1:
	if b2 != 0 {
		goto d2
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = g9
	eR = 15
d3:
	eS = eQ - 2
	if eS != 0 {
		b1 = eR
		eQ = eS
		goto dZ
	}
x:
	*(*int32)(unsafe.Add(a, uint32(l4)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l4)+32)) = D
	goto n
dY:
	*(*int32)(unsafe.Add(a, uint32(l4)+36)) = eL - 1
	goto n
d0:
	g6 = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = g7
	b2 = 15
	goto d1
d2:
	eR = b2 - 1
	goto d3
bh:
	eT = *(*int32)(unsafe.Add(a, uint32(l4)+36))
	if eT != 0 {
		goto d4
	}
	he = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	eU = he - 1
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = eU
	b3 = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	hf = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	F = *(*int32)(unsafe.Add(a, uint32(hf+eU<<2)))
	if uint32(b3) <= uint32(F) {
		goto z
	}
	eV = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	G = b3 - F
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = eV - G
	b4 = 1
	b5 = (eV - b4) & 15
	if G&b4 == 0 {
		b6 = G
		b7 = b5
		goto A
	}
	eW = 1
	eX = G - eW
	if b5 != 0 {
		b6 = eX
		b7 = b5 - eW
		goto A
	}
	hg = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	hh = *(*int32)(unsafe.Add(a, uint32(hg)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = hh
	b6 = eX
	b7 = 15
A:
	if b3 == F+b4 {
		goto z
	}
	b8 = b7
	eY = b6
d5:
	if b8 == 0 {
		goto d6
	}
	b9 = b8 - 1
d7:
	if b9 != 0 {
		goto d8
	}
	hk = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = hl
	eZ = 15
d9:
	e0 = eY - 2
	if e0 != 0 {
		b8 = eZ
		eY = e0
		goto d5
	}
z:
	*(*int32)(unsafe.Add(a, uint32(l4)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l4)+32)) = F
	goto o
d4:
	*(*int32)(unsafe.Add(a, uint32(l4)+36)) = eT - 1
	goto o
d6:
	hi = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = hj
	b9 = 15
	goto d7
d8:
	eZ = b9 - 1
	goto d9
}
func Fn16801(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var V, aM, b, e, q, g, h, r, W, aN, B, s, X, aO, aP, aQ int32
	var aR, Y, C, aS, Z, D, aa, E, ab, i, c, j, ac, ad, k, t int32
	var ae, af, ag, F, l, aT, ah, ai, aj, ak, al, u, f, G, H, am int32
	var n, v, an, ao, ap, I, aq, ar, J, K, o, w, as, at, au, av int32
	var aw, aU, ax, x, ay, aV, aW, aX, aY, az, L, aZ, aA, N, O, aB int32
	var P, aC, a0, aD, Q, y, aE, R, aF, aG, S, T, aH, U, p, z int32
	var aI, aJ, aK, A, aL, d int32
	_ = aT
	V = 0
	if 2 <= uint32(l3) {
		goto n
	}
	if l1 == 0 {
		goto a
	}
o:
	b = 1
	e = l0
	q = l1
	g = V
	h = V
p:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if r == 42 {
		goto q
	}
	if 10 <= uint32((r-48)&255) {
		goto r
	}
s:
	if uint32(q) < 4 {
		E = b
		goto g
	}
	if b&1 == 0 {
		E = b
		goto g
	}
	s = 0
t:
	X = e + s
	aO = int32(*(*int8)(unsafe.Add(a, uint32(X))))
	aP = Fn15801(m, aO)
	a = m.M
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(s)+uint32(_consts[106]))))
	aR = Fn15801(m, aQ)
	a = m.M
	Y = aP - aR
	if Y != 0 {
		D = Y
		goto h
	}
	C = 0
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if aS == C {
		D = C
		goto h
	}
	Z = s + 1
	if uint32(Z) < 4 {
		s = Z
		goto t
	}
	D = C
h:
	if D != 0 {
		goto u
	}
	aa = 8
v:
	E = aa
g:
	i = g
	c = h
	j = E & -6
d:
	ac = 1
	ad = q - ac
	if ad != 0 {
		b = j
		e = e + ac
		q = ad
		g = i
		h = c
		goto p
	}
	if j&5 != 0 {
		goto a
	}
	if i < 2 {
		goto a
	}
	if c != 0 {
		goto w
	}
a:
	if l4&32768 != 0 {
		goto x
	}
	aj = l0
	ak = l1
y:
	if ak == l3 {
		aG = aj
		goto i
	}
	return 0
b:
	return d
i:
	if l3 == 0 {
		goto z
	}
	S = aG
	T = l2
	aH = l3
A:
	U = 0
	p = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if p == U {
		d = U
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if z != p {
		goto B
	}
C:
	A = 1
	aL = aH - A
	if aL != 0 {
		S = S + A
		T = T + A
		aH = aL
		goto A
	}
	d = A
	goto b
w:
	al = l0 + l1
	u = al + (c ^ -1)
	f = c - l0
	if uint32(l3) < uint32(u+f) {
		goto D
	}
	if f != 0 {
		goto E
	}
F:
	ar = c + 1
	if u != 0 {
		goto G
	}
H:
	if f != 0 {
		goto j
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if aU != 46 {
		goto j
	}
	if l3 != u {
		goto I
	}
	return 0
n:
	if l1 == 0 {
		goto a
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if aM != 46 {
		goto o
	}
	goto a
q:
	W = 1
	if q != W {
		goto J
	}
	B = W
K:
	if h != 0 {
		goto a
	}
	if b&8|g != 0 {
		goto a
	}
	if (base.B2i32(l4&4 == 0)|b&B)&1 == 0 {
		goto a
	}
	if (b|B)&1 == 0 {
		goto a
	}
	i = 0
	c = e
	j = b & -10
	goto d
J:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	B = base.B2i32(aN == 46)
	goto K
L:
	switch r - 45 {
	case 0:
		goto M
	case 1:
		goto N
	default:
		goto a
	}
r:
	if 25 < uint32((r&223-65)&255) {
		goto L
	}
	goto s
u:
	aa = b
	goto v
M:
	if b&1 != 0 {
		goto a
	}
	i = g
	c = h
	j = b | 4
	goto d
N:
	if b&5 != 0 {
		goto a
	}
	ab = 1
	i = g + ab
	c = h
	j = ab
	goto d
x:
	if uint32(l1) <= uint32(l3) {
		F = l0
		l = l1
		goto e
	}
	k = l0
	t = l1
O:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ae == 0 {
		F = k
		l = t
		goto e
	}
	if base.B2i32(l4&16 != 0)&base.B2i32(ae == 46) != 0 {
		F = k
		l = t
		goto e
	}
	af = 1
	ag = t - af
	if uint32(l3) < uint32(ag) {
		k = k + af
		t = ag
		goto O
	}
	aG = l0 + (l1 - l3)
	goto i
e:
	aT = base.B2i32(l3 == l)
	if l3 == l {
		goto P
	}
	ah = l1
Q:
	if l3 == l {
		goto R
	}
	ai = l0
S:
	aj = ai
	ak = ah
	goto y
P:
	ah = l3
	goto Q
R:
	ai = F
	goto S
D:
	return 0
E:
	G = l0
	H = l2
	am = l0 - c
T:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if n == 0 {
		goto U
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if n == v {
		goto k
	}
	if uint32((v-65)&255) < 26 {
		goto V
	}
	an = v
W:
	ao = 255
	if uint32((n-65)&ao) < 26 {
		goto X
	}
	ap = n
Y:
	if an&ao == ap {
		goto k
	}
	return 0
U:
	return 0
k:
	I = 1
	aq = am + I
	if aq != 0 {
		G = G + I
		H = H + I
		am = aq
		goto T
	}
	goto F
V:
	an = v | 32
	goto W
X:
	ap = n | 32
	goto Y
G:
	J = c - al + 1
	K = ar
Z:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(J+(l2+l3)))))
	if o == 0 {
		goto aa
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if o == w {
		goto l
	}
	if uint32((w-65)&255) < 26 {
		goto ab
	}
	as = w
ac:
	at = 255
	if uint32((o-65)&at) < 26 {
		goto ad
	}
	au = o
ae:
	if as&at == au {
		goto l
	}
	return 0
aa:
	return 0
l:
	av = 1
	aw = J + av
	if aw != 0 {
		J = aw
		K = K + av
		goto Z
	}
	goto H
ab:
	as = w | 32
	goto ac
ad:
	au = o | 32
	goto ae
f:
	aB = l2 + f
	P = 1
	aC = l3 - u
	if aC == f+P {
		goto af
	}
	if aC == f {
		d = P
		goto b
	}
ag:
	aD = l3 - l1 + 1
	Q = aB
ah:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if uint32((y-48)&255) < 10 {
		goto c
	}
	if uint32((y-65)&255) < 26 {
		goto c
	}
	aE = y & 255
	if O&base.B2i32(aE == 46) != 0 {
		goto c
	}
	if aE == 45 {
		goto c
	}
	if uint32((y-97)&255) <= 25 {
		goto c
	}
	return 0
I:
	O = int32(uint32(l4&8) >> 3)
	goto f
j:
	if uint32(l3) < 4 {
		O = 0
		goto f
	}
	ax = 0
	x = ax
ai:
	ay = l2 + x
	aV = int32(*(*int8)(unsafe.Add(a, uint32(ay))))
	aW = Fn15801(m, aV)
	a = m.M
	aX = int32(*(*int8)(unsafe.Add(a, uint32(x)+uint32(_consts[106]))))
	aY = Fn15801(m, aX)
	a = m.M
	az = aW - aY
	if az != 0 {
		N = az
		goto m
	}
	L = 0
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if aZ == L {
		N = L
		goto m
	}
	aA = x + 1
	if uint32(aA) < 4 {
		x = aA
		goto ai
	}
	N = L
m:
	if N == 0 {
		d = ax
		goto b
	}
	O = 0
	goto f
af:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if a0 != 42 {
		goto ag
	}
	d = P
	goto b
aj:
	d = R
	goto b
c:
	R = 1
	aF = aD - R
	if aF != 0 {
		aD = aF
		Q = Q + R
		goto ah
	}
	goto aj
z:
	return 1
B:
	if uint32((z-65)&255) < 26 {
		goto ak
	}
	aI = z
al:
	aJ = 255
	if uint32((p-65)&aJ) < 26 {
		goto am
	}
	aK = p
an:
	if aI&aJ != aK {
		d = U
		goto b
	}
	goto C
ak:
	aI = z | 32
	goto al
am:
	aK = p | 32
	goto an
}
func Fn17217(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a1, h, w, a2, P, q, x, y, Q, a3, R, a4, z, S, a5, b int32
	var a6, d, e, T, a7, U, i, a8, V, a9, W, ba, X, bb, Y, bc int32
	var Z, bd, aa, be, ab, bf, ac, bg, ad, bh, ae, bi, af, bj, ag, bk int32
	var ah, bl, bm, bn, ai, bo, bp, aj, ak, bq, br, bs, bt, al, r, A int32
	var s, B, am, C, an, D, l, E, F, ao, bu, ap, bv, G, aq, bw int32
	var c, bx, f, g, ar, by, as, j, bz, at, bA, au, bB, av, bC, aw int32
	var bD, ax, bE, ay, bF, az, bG, aA, bH, aB, bI, aC, bJ, aD, bK, aE int32
	var bL, aF, bM, bN, bO, aG, bP, bQ, aH, H, aI, aJ, bR, bS, bT, aK int32
	var aL, aM, n, t, k, bU, bV, bW, aN, o, aO, aP, bX, aQ, bY, bZ int32
	var I, b0, b1, b2, J, u, b3, b4, b5, aR, aS, b6, aT int32
	var K, p, aU, aV, L, v, N, O, b7, b8, aW, b9, ca, aX, aY, aZ int64
	var cb, cc, cd, ce, cf, cg, a0, ch, ci, cj, ck, cl, cm, cn, co int64
	a1 = m.G0
	h = a1 - 16
	m.G0 = h
	K = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	w = int32(uint32(l3) >> 4)
	p = K + base.I64_extend_i32_u(w)
	if w == 0 {
		goto c
	}
	if 4294967295 < uint64(p) {
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if a2 == 0 {
		goto c
	}
	P = base.I32_clz(int32(uint32(base.I32_wrap_i64(p)) >> 1))
	q = 32 - P
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(x) < uint32(q) {
		goto f
	}
g:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if ak == 0 {
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	br = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.T0[bs].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32))(m, l1, l2, w, bq, br+1, l0+120, ak, l0+136)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	al = l3 & -16
	n = l1 + al
	t = l2 + al
d:
	k = l3 & 15
	if k != 0 {
		goto h
	}
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = p
	aT = 1
j:
	m.G0 = h + 16
	return aT
b:
	aT = 0
	goto j
c:
	aU = K + 1
	if uint64(p) < uint64(aU) {
		n = l1
		t = l2
		goto d
	}
	A = l1
	B = l2
	L = K
	N = aU
	r = A
	s = B
	aV = L
	v = N
k:
	if aV&1 == 0 {
		H = 0
		goto e
	}
	am = 0
	C = -1
	O = v
l:
	an = 1
	D = am - an
	if O&2 == 0 {
		am = D
		C = C - an
		O = int64(uint64(O) >> 1)
		goto l
	}
	l = 0 - D
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(l) <= uint32(E) {
		H = l
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(F) <= uint32(l) {
		goto m
	}
n:
	G = E << 4
	aq = C + E
o:
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	c = bw + G
	bx = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	f = 1
	g = c + 16
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	by = ar << (uint(f) % 32)
	*(*uint8)(unsafe.Add(a, uint32(g)+15)) = uint8(by)
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	j = 7
	bz = as<<(uint(f)%32) | int32(uint32(ar)>>(uint(j)%32))
	*(*uint8)(unsafe.Add(a, uint32(g)+14)) = uint8(bz)
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	bA = at<<(uint(f)%32) | int32(uint32(as)>>(uint(j)%32))
	*(*uint8)(unsafe.Add(a, uint32(g)+13)) = uint8(bA)
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	bB = au<<(uint(f)%32) | int32(uint32(at)>>(uint(j)%32))
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(bB)
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	bC = av<<(uint(f)%32) | int32(uint32(au)>>(uint(j)%32))
	*(*uint8)(unsafe.Add(a, uint32(g)+11)) = uint8(bC)
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	bD = aw<<(uint(f)%32) | int32(uint32(av)>>(uint(j)%32))
	*(*uint8)(unsafe.Add(a, uint32(g)+10)) = uint8(bD)
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	bE = ax<<(uint(f)%32) | int32(uint32(aw)>>(uint(j)%32))
	*(*uint8)(unsafe.Add(a, uint32(g)+9)) = uint8(bE)
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	bF = ay<<(uint(f)%32) | int32(uint32(ax)>>(uint(j)%32))
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(bF)
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	bG = az<<(uint(f)%32) | int32(uint32(ay)>>(uint(j)%32))
	*(*uint8)(unsafe.Add(a, uint32(g)+7)) = uint8(bG)
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	bH = aA<<(uint(f)%32) | int32(uint32(az)>>(uint(j)%32))
	*(*uint8)(unsafe.Add(a, uint32(g)+6)) = uint8(bH)
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	bI = aB<<(uint(f)%32) | int32(uint32(aA)>>(uint(j)%32))
	*(*uint8)(unsafe.Add(a, uint32(g)+5)) = uint8(bI)
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	bJ = aC<<(uint(f)%32) | int32(uint32(aB)>>(uint(j)%32))
	*(*uint8)(unsafe.Add(a, uint32(g)+4)) = uint8(bJ)
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	bK = aD<<(uint(f)%32) | int32(uint32(aC)>>(uint(j)%32))
	*(*uint8)(unsafe.Add(a, uint32(g)+3)) = uint8(bK)
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	bL = aE<<(uint(f)%32) | int32(uint32(aD)>>(uint(j)%32))
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(bL)
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	bM = aF<<(uint(f)%32) | int32(uint32(aE)>>(uint(j)%32))
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(bM)
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	bO = bN<<(uint(f)%32) | int32(uint32(aF)>>(uint(j)%32))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(bO)
	aG = c + 31
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	bQ = bP ^ int32(uint32(bx)>>7)&135
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(bQ)
	aH = aq + 1
	if aH != 0 {
		G = G + 16
		aq = aH
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
	H = l
e:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if aI == 0 {
		goto b
	}
	aJ = aI + H<<4
	b7 = *(*int64)(unsafe.Add(a, uint32(aJ)))
	b8 = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	aW = b7 ^ b8
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = aW
	b9 = *(*int64)(unsafe.Add(a, uint32(aJ)+8))
	ca = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	aX = b9 ^ ca
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(r)+8))
	aZ = *(*int64)(unsafe.Add(a, uint32(r)))
	cb = *(*int64)(unsafe.Add(a, uint32(l0)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+136)) = aZ ^ cb
	cc = *(*int64)(unsafe.Add(a, uint32(l0)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+144)) = aY ^ cc
	*(*int64)(unsafe.Add(a, uint32(h))) = aW ^ aZ
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = aY ^ aX
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.T0[bS].(func(*base.Module, int32, int32, int32))(m, h, h, bR)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	ce = *(*int64)(unsafe.Add(a, uint32(h)+8))
	cf = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = ce ^ cf
	cg = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(s))) = cd ^ cg
	aK = 16
	aL = s + aK
	aM = r + aK
	a0 = v + 1
	if uint64(a0) <= uint64(p) {
		A = aM
		B = aL
		L = v
		N = a0
		r = A
		s = B
		aV = L
		v = N
		goto k
	}
	n = aM
	t = aL
	goto d
f:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(y) <= uint32(q) {
		goto p
	}
q:
	z = x << 4
	S = x + P - 32
r:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	b = a5 + z
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	d = 1
	e = b + 16
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	a7 = T << (uint(d) % 32)
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(a7)
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	i = 7
	a8 = U<<(uint(d)%32) | int32(uint32(T)>>(uint(i)%32))
	*(*uint8)(unsafe.Add(a, uint32(e)+14)) = uint8(a8)
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	a9 = V<<(uint(d)%32) | int32(uint32(U)>>(uint(i)%32))
	*(*uint8)(unsafe.Add(a, uint32(e)+13)) = uint8(a9)
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	ba = W<<(uint(d)%32) | int32(uint32(V)>>(uint(i)%32))
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(ba)
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	bb = X<<(uint(d)%32) | int32(uint32(W)>>(uint(i)%32))
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(bb)
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	bc = Y<<(uint(d)%32) | int32(uint32(X)>>(uint(i)%32))
	*(*uint8)(unsafe.Add(a, uint32(e)+10)) = uint8(bc)
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	bd = Z<<(uint(d)%32) | int32(uint32(Y)>>(uint(i)%32))
	*(*uint8)(unsafe.Add(a, uint32(e)+9)) = uint8(bd)
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	be = aa<<(uint(d)%32) | int32(uint32(Z)>>(uint(i)%32))
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(be)
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	bf = ab<<(uint(d)%32) | int32(uint32(aa)>>(uint(i)%32))
	*(*uint8)(unsafe.Add(a, uint32(e)+7)) = uint8(bf)
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	bg = ac<<(uint(d)%32) | int32(uint32(ab)>>(uint(i)%32))
	*(*uint8)(unsafe.Add(a, uint32(e)+6)) = uint8(bg)
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	bh = ad<<(uint(d)%32) | int32(uint32(ac)>>(uint(i)%32))
	*(*uint8)(unsafe.Add(a, uint32(e)+5)) = uint8(bh)
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	bi = ae<<(uint(d)%32) | int32(uint32(ad)>>(uint(i)%32))
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(bi)
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	bj = af<<(uint(d)%32) | int32(uint32(ae)>>(uint(i)%32))
	*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(bj)
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	bk = ag<<(uint(d)%32) | int32(uint32(af)>>(uint(i)%32))
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(bk)
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	bl = ah<<(uint(d)%32) | int32(uint32(ag)>>(uint(i)%32))
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(bl)
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	bn = bm<<(uint(d)%32) | int32(uint32(ah)>>(uint(i)%32))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bn)
	ai = b + 31
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	bp = bo ^ int32(uint32(a6)>>7)&135
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(bp)
	aj = S + 1
	if aj != 0 {
		z = z + 16
		S = aj
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = q
	goto g
p:
	Q = y + (q-y)&60 + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = Q
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	R = Fn15746(m, a3, Q, 16, 8987899, 113)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if R == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = R
	goto q
a:
	return 0
m:
	ao = F + (0-(D+F))&-4 + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ao
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ap = Fn15746(m, bu, ao, 16, 8987899, 113)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if ap == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = ap
	goto n
h:
	ch = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	ci = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = ch ^ ci
	cj = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	ck = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = cj ^ ck
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.T0[bV].(func(*base.Module, int32, int32, int32))(m, l0+120, h, bU)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	aN = 0
	if k != 1 {
		goto s
	}
	u = aN
t:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(u+h))))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(n+u))))
	b5 = b3 ^ b4
	*(*uint8)(unsafe.Add(a, uint32(t+u))) = uint8(b5)
u:
	aR = h + k
	aS = 16 - k
	if aS != 0 {
		goto v
	}
w:
	if k != 0 {
		goto x
	}
y:
	b6 = 128
	*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(b6)
	cl = *(*int64)(unsafe.Add(a, uint32(l0)+136))
	cm = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0)+136)) = cl ^ cm
	cn = *(*int64)(unsafe.Add(a, uint32(l0)+144))
	co = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+144)) = cn ^ co
	goto i
s:
	o = aN
z:
	aO = t + o
	aP = o + h
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	aQ = n + o
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	bZ = bX ^ bY
	*(*uint8)(unsafe.Add(a, uint32(aO))) = uint8(bZ)
	I = 1
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(aP+I))))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+I))))
	b2 = b0 ^ b1
	*(*uint8)(unsafe.Add(a, uint32(aO+I))) = uint8(b2)
	J = o + 2
	if l3&14 != J {
		o = J
		goto z
	}
	if l3&1 == 0 {
		goto u
	}
	u = J
	goto t
v:
	base.MemoryFill(m, aR, int32(0), aS)
	goto w
x:
	base.MemoryCopy(m, h, n, k)
	goto y
}
func Fn17898(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var e, u, J, K, v, i, aB, L, aC, N, aD, aE, aF, aG, aH, b int32
	var w, aI, d, aJ, k, aK, aL, aM, f, O, P, h, c, Q, R, S int32
	var l, aN, g, aO, T, U, aP, V, aQ, W, aR, aS, X, aT, aU, Y int32
	var Z, aa, ab, ac, x, n, ad, y, ae, aV, aW, af, o, z, ag, A int32
	var p, aX, aY, aZ, a0, B, C, ah, ai, D, aj, a1, ak, al, q, E int32
	var F, G, a2, a3, a4, r, a5, am, an, ao, a6, a7, ap, a8, a9, ba int32
	var bb, bc, bd, aq, ar, be, as, bf, bg, bh, bi, s, bj, bk, bl, bm int32
	var at, au, bn, bo, t, av, aw, H, I, bp, ax, bq, br, bs, ay, az int32
	var bt, bu, bv, aA, j int32
	e = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(u)+144))
	K = *(*int32)(unsafe.Add(a, uint32(J)+24))
	v = *(*int32)(unsafe.Add(a, uint32(J)+12))
	i = *(*int32)(unsafe.Add(a, uint32(u)+148))
	aB = *(*int32)(unsafe.Add(a, uint32(i)+24))
	L = *(*int32)(unsafe.Add(a, uint32(i)+32))
	aC = *(*int32)(unsafe.Add(a, uint32(u)+152))
	N = *(*int32)(unsafe.Add(a, uint32(aC)+24))
	aD = *(*int32)(unsafe.Add(a, uint32(i)+8))
	m.T0[aD].(func(*base.Module, int32, int32))(m, l5, e)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(i)+12))
	m.T0[aF].(func(*base.Module, int32, int32))(m, l5, l1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = m.G0
	b = aH - 2288
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	aI = *(*int32)(unsafe.Add(a, uint32(w)+144))
	d = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(w)+152))
	k = *(*int32)(unsafe.Add(a, uint32(w)+148))
	aK = *(*int32)(unsafe.Add(a, uint32(k)+20))
	aL = Fn15874(m, b+36, b - -64, 2144)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL != 0 {
		goto e
	}
	au = e
f:
	m.G0 = b + 2288
	if au == 0 {
		j = e
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(i)+8))
	m.T0[bn].(func(*base.Module, int32, int32))(m, l5, 2)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if K != 0 {
		goto g
	}
h:
	j = 1
b:
	return j
a:
	return 0
e:
	f = d << 1
	O = 0
	if d == O {
		q = O
		goto c
	}
	P = d & 3
	if 4 <= uint32(d) {
		goto i
	}
	ab = l3
	ac = b + 2208
j:
	x = ab
	n = ac
	ad = P
k:
	y = 1
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	aV = ae & 15
	*(*uint8)(unsafe.Add(a, uint32(n+y))) = uint8(aV)
	aW = int32(uint32(ae) >> 4)
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(aW)
	af = ad - y
	if af != 0 {
		x = x + y
		n = n + 2
		ad = af
		goto k
	}
l:
	o = 0
	if f == o {
		q = o
		goto c
	}
	z = 0
	if 4 <= uint32(f) {
		goto m
	}
	ah = o
	ai = z
n:
	D = z
	aj = ah
o:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(D+(b+2208+ai)))))
	ak = aj + a1
	al = D + 1
	if al != 2 {
		D = al
		aj = ak
		goto o
	}
	q = ak
c:
	E = b + 2208 + f
	F = 15
	G = f*F - q
	a2 = G & F
	*(*uint8)(unsafe.Add(a, uint32(E)+2)) = uint8(a2)
	a3 = int32(uint32(G&240) >> 4)
	*(*uint8)(unsafe.Add(a, uint32(E)+1)) = uint8(a3)
	a4 = int32(uint32(G)>>8) & F
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(a4)
	r = e
p:
	m.T0[aK].(func(*base.Module, int32, int32))(m, l5, r)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(am) < uint32(d) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = am - d
	an = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = an + d
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b+2208+r))))
	a6 = Fn17896(m, l0, an, ao, (15-ao)&255, l4, l5, b+36)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 != 0 {
		goto r
	}
	s = 0
d:
	bj = Fn15880(m, b+36)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	Fn15844(m, b - -64, 2144)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	Fn15844(m, b+2208, 67)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bj != 0 {
		goto s
	}
	at = 0
t:
	au = at
	goto f
i:
	h = l3
	c = b + 2208
	Q = d & -4
u:
	R = 1
	S = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	l = 15
	aN = S & l
	*(*uint8)(unsafe.Add(a, uint32(c+R))) = uint8(aN)
	g = 4
	aO = int32(uint32(S) >> (uint(g) % 32))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(aO)
	T = 3
	U = int32(*(*uint8)(unsafe.Add(a, uint32(h+R))))
	aP = U & l
	*(*uint8)(unsafe.Add(a, uint32(c+T))) = uint8(aP)
	V = 2
	aQ = int32(uint32(U) >> (uint(g) % 32))
	*(*uint8)(unsafe.Add(a, uint32(c+V))) = uint8(aQ)
	W = int32(*(*uint8)(unsafe.Add(a, uint32(h+V))))
	aR = W & l
	*(*uint8)(unsafe.Add(a, uint32(c+5))) = uint8(aR)
	aS = int32(uint32(W) >> (uint(g) % 32))
	*(*uint8)(unsafe.Add(a, uint32(c+g))) = uint8(aS)
	X = int32(*(*uint8)(unsafe.Add(a, uint32(h+T))))
	aT = X & l
	*(*uint8)(unsafe.Add(a, uint32(c+7))) = uint8(aT)
	aU = int32(uint32(X) >> (uint(g) % 32))
	*(*uint8)(unsafe.Add(a, uint32(c+6))) = uint8(aU)
	Y = h + g
	Z = c + 8
	aa = Q - g
	if aa != 0 {
		h = Y
		c = Z
		Q = aa
		goto u
	}
	if P == 0 {
		goto l
	}
	ab = Y
	ac = Z
	goto j
m:
	ag = o
	A = z
v:
	p = b + 2208 + A
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(p+1))))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(p+2))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(p+3))))
	B = ag + aX + aY + aZ + a0
	C = A + 4
	if f&-4 != C {
		ag = B
		A = C
		goto v
	}
	if f&2 == 0 {
		q = B
		goto c
	}
	ah = B
	ai = C
	goto n
w:
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+40))
	m.T0[a8].(func(*base.Module, int32, int32))(m, b, l5)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(k)+8))
	m.T0[ba].(func(*base.Module, int32, int32))(m, b, 1)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(k)+16))
	m.T0[bc].(func(*base.Module, int32, int32))(m, b, l5)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	aq = 0
	ar = b + 32
	if ar == aq {
		goto x
	}
	be = *(*int32)(unsafe.Add(a, uint32(b+36)+12))
	*(*int32)(unsafe.Add(a, uint32(ar))) = be
	as = 1
y:
	if as == 0 {
		s = aq
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bg = *(*int32)(unsafe.Add(a, uint32(aJ)+28))
	bh = m.T0[bg].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, l4, b, b - -64, bf, l6, 32)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	s = bh
	goto d
q:
	s = 0
	goto d
r:
	ap = r + 1
	if f+3 == ap {
		goto w
	}
	r = ap
	goto p
x:
	as = 0
	goto y
s:
	at = s
	goto t
g:
	t = l1
	av = 0
z:
	aw = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(aw) < uint32(v) {
		j = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = aw - v
	H = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = H + v
	I = av + 1
	m.T0[aB].(func(*base.Module, int32, int32))(m, l5, I)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if t&1 == 0 {
		goto A
	}
	ay = 1
	az = int32(uint32(t-ay) >> (uint(ay) % 32))
	m.T0[L].(func(*base.Module, int32, int32))(m, l5, az)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = m.T0[N].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, l4, l5, H, l6, l6, 32)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu == 0 {
		j = e
		goto b
	}
	aA = az
B:
	if I != K {
		t = aA
		av = I
		goto z
	}
	goto h
A:
	ax = int32(uint32(t) >> 1)
	m.T0[L].(func(*base.Module, int32, int32))(m, l5, ax)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = m.T0[N].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, l4, l5, l6, H, l6, 32)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br != 0 {
		aA = ax
		goto B
	}
	j = e
	goto b
}
func Fn18321(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var L, bh, ay, bi, d, e, bj, az, bk, bl, bm, bn, bo, bp, aA, bq int32
	var br, aB, bs, bt, aC, aD, bu, bv, s, bw, l, aE, w, N, bx, aF int32
	var by, aG, c, aH, aI, bz, aJ, bA, bB, bC, bD, bE, x, b, bF, bG int32
	var aK, aL, bH, O, aM, n, bI, aN, aO, aP, aQ, bJ, bK, f, aR, P int32
	var t, y, Q, bL, bM, bN, bO, u, bP, aS, aT, R, aU, bQ, o, aV int32
	var bR, S, aW, p, bS, aX, T, U, V, aY, h, z, A, aZ, a0, W int32
	var X, a1, bT, Y, a2, Z, a3, bU, aa, ab, ac, a4, i, B, C, a5 int32
	var a6, ad, ae, a7, bV, bW, q, D, af, bX, E, bY, g, F, G, ag int32
	var bZ, b0, b1, b2, b3, r, b4, b5, b6, ah, a8, ai, b7, H, a9, aj int32
	var ak, al, ba, j, I, J, bb, bc, am, an, bd, b8, K, ao, b9, ca int32
	var cb, cc, cd, be, bf, ce, cf, cg, ch, ci, k, cj, bg, ck, v int32
	var cl, cm, cn, co, cp, cq, cr, cs, ap, aq, ar, as, at, au, ct, cu int64
	var cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, av, aw, ax, cF, cG, cH int64
	var cI int64
	L = 0
	bh = *(*int32)(unsafe.Add(a, uint32(l2)))
	ay = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	bi = m.G0
	d = bi - 96
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+32))
	az = bj - 1454
	if 2 < uint32(az) {
		v = L
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if bk == 0 {
		goto o
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bq = *(*int32)(unsafe.Add(a, uint32(az<<2)+uint32(_consts[107])))
	if ay != 0 {
		goto p
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aB = 0
	bs = Fn19825(m, bh, 8509034, aB)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	aC = int32(uint32(br)>>3) & base.B2i32(aA != aB)
	aD = bs
q:
	bu = *(*int32)(unsafe.Add(a, uint32(e)))
	bv = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	s = Fn18471(m, bu, bv, 8436624, aD)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if s == 0 {
		v = L
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(s)))
	aE = 0
	if (base.B2i32(l == aE)|aC)&1 == aE {
		goto r
	}
	if l == 0 {
		goto d
	}
	by = *(*int32)(unsafe.Add(a, uint32(l)+24))
	aG = 64
	if by|aG != aG {
		goto d
	}
	c = l
	aH = l + 24
s:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if aI != 0 {
		goto t
	}
u:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aJ == 0 {
		goto f
	}
	bA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aJ == bA {
		goto f
	}
d:
	Fn14959(m)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	Fn14960(m, 8977582, 479, 8405354)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bD
	Fn14961(m, 57, 246, 8509288, d+16)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	k = 0
b:
	Fn15841(m, s, 8977582, 557)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	bg = k
v:
	Fn15841(m, bg, 8977582, 559)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	v = 0
c:
	m.G0 = d + 96
	return v
o:
	Fn14959(m)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	Fn14960(m, 8977582, 452, 8405354)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bo
	Fn14961(m, 57, 221, 8839121, d)
	a = m.M
	bp = m.ExcPending
	if bp == 0 {
		v = L
		goto c
	}
a:
	return 0
p:
	aC = base.B2i32(aA != 0)
	aD = ay
	goto q
f:
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if l1 == 0 {
		goto w
	}
	b = Fn15838(m, x, 8977582, 491)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if b == 0 {
		goto x
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch bG {
	case 0:
		goto y
	default:
	case 2:
		goto z
	case 4:
		n = b
		goto e
	}
	Fn14959(m)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	Fn14960(m, 8977582, 504, 8405354)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ch
	Fn14961(m, 57, 786691, 8408511, d+32)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	k = b
	goto b
r:
	w = l
	N = s + 8
A:
	bx = *(*int32)(unsafe.Add(a, uint32(w)+24))
	if bx == 0 {
		c = w
		aH = w + 24
		goto s
	}
	aF = *(*int32)(unsafe.Add(a, uint32(N)))
	if aF != 0 {
		w = aF
		N = N + 8
		goto A
	}
	goto d
t:
	bz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aI != bz {
		goto d
	}
	goto u
g:
	Fn15841(m, s, 8977582, 557)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if x == 0 {
		bg = bf
		goto v
	}
	v = x
	goto c
w:
	bf = 0
	goto g
x:
	k = 0
	goto b
e:
	bI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if bI != 0 {
		goto B
	}
	u = n
C:
	bP = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if bP != 0 {
		goto D
	}
	r = u
E:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if b4 != 0 {
		goto F
	}
	be = r
G:
	if be != b+x {
		k = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	bf = b
	goto g
y:
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aM = 8
	*(*int32)(unsafe.Add(a, uint32(b))) = int32(uint32((O^base.I32_rotr(O, int32(16)))&-16711936)>>(uint(aM)%32)) ^ base.I32_rotr(O, aM)
	n = b + 4
	goto e
z:
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(c)+12)))
	aL = 8
	bH = aK<<(uint(aL)%32) | int32(uint32(aK)>>(uint(aL)%32))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(bH)
	n = b + 2
	goto e
B:
	aN = n + 2
	aO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aN != b+aO {
		goto H
	}
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	aQ = 8
	bJ = aP<<(uint(aQ)%32) | int32(uint32(aP)>>(uint(aQ)%32))
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(bJ)
	bK = *(*int32)(unsafe.Add(a, uint32(c)+20))
	f = aN
	aR = bK
I:
	if b+aR == f {
		goto J
	}
K:
	Fn14959(m)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	Fn14960(m, 8977582, 519, 8405354)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = bN
	Fn14961(m, 57, 786691, 8408511, d+80)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	k = b
	goto b
H:
	f = n
	aR = aO
	goto I
L:
	u = f - -64
	goto C
J:
	P = 0
	if l0 == P {
		Q = P
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if t == 0 {
		Q = P
		goto h
	}
	cl = *(*int64)(unsafe.Add(a, uint32(t)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(f))) = co
	y = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	cp = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(y)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = cs
	Q = 1
h:
	if Q != 0 {
		goto L
	}
	goto K
D:
	aS = u + 4
	aT = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if aS != b+aT {
		goto M
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aU = 8
	*(*int32)(unsafe.Add(a, uint32(u))) = int32(uint32((R^base.I32_rotr(R, int32(16)))&-16711936)>>(uint(aU)%32)) ^ base.I32_rotr(R, aU)
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	o = aS
	aV = bQ
N:
	if b+aV == o {
		goto O
	}
P:
	Fn14959(m)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	Fn14960(m, 8977582, 531, 8405354)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = b1
	Fn14961(m, 57, 786691, 8408511, d - -64)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	k = b
	goto b
M:
	o = u
	aV = aT
	goto N
Q:
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	r = o + b3
	goto E
O:
	bR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	S = 0
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if aW == S {
		ag = S
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	bS = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if bR != bS {
		ag = S
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(p)+40))
	if 0 < aX {
		goto R
	}
	bV = *(*int32)(unsafe.Add(a, uint32(p)+24))
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	q = bW
	D = o + bV
	af = p
j:
	bX = *(*int32)(unsafe.Add(a, uint32(af)+24))
	E = D + bX
	ct = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(E))) = cw
	bY = *(*int32)(unsafe.Add(a, uint32(p)+12))
	g = D + bY
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	cx = *(*int64)(unsafe.Add(a, uint32(F)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(F)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(g))) = cA
	G = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	cB = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(G)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(G)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+56)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = cE
	ag = 1
i:
	if ag != 0 {
		goto Q
	}
	goto P
R:
	T = aW
	U = aX
	V = o
S:
	aY = 0
	h = aY
	ap = 0
	z = V
	A = aY
T:
	aZ = h + 12
	aq = int64(*(*uint16)(unsafe.Add(a, uint32(T+A))))
	if h <= 51 {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(z))) = aq<<(uint(base.I64_extend_i32_u(h))%64) | ap
	a0 = z + 8
	if aZ == 64 {
		goto V
	}
	ar = int64(uint64(aq) >> (uint(base.I64_extend_i32_u(64-h)) % 64))
	W = a0
	X = h - 52
k:
	if uint32(A) < 510 {
		h = X
		ap = ar
		z = W
		A = A + 2
		goto T
	}
	a1 = 1
	if a1 < U {
		T = T + 512
		U = U - a1
		V = V + 384
		goto S
	}
	bT = *(*int32)(unsafe.Add(a, uint32(p)+24))
	Y = o + bT
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	a3 = *(*int32)(unsafe.Add(a, uint32(Z)+40))
	if a3 <= 0 {
		q = a2
		D = Y
		af = Z
		goto j
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aa = bU
	ab = a3
	ac = Y
W:
	a4 = 0
	i = a4
	as = 0
	B = ac
	C = a4
X:
	a5 = i + 12
	at = int64(*(*uint16)(unsafe.Add(a, uint32(aa+C))))
	if i <= 51 {
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(B))) = at<<(uint(base.I64_extend_i32_u(i))%64) | as
	a6 = B + 8
	if a5 == 64 {
		goto Z
	}
	au = int64(uint64(at) >> (uint(base.I64_extend_i32_u(64-i)) % 64))
	ad = a6
	ae = i - 52
l:
	if uint32(C) < 510 {
		i = ae
		as = au
		B = ad
		C = C + 2
		goto X
	}
	a7 = 1
	if a7 < ab {
		aa = aa + 512
		ab = ab - a7
		ac = ac + 384
		goto W
	}
	q = a2
	D = Y
	af = Z
	goto j
U:
	ar = aq<<(uint(base.I64_extend_i32_u(h))%64) | ap
	W = z
	X = aZ
	goto k
V:
	ar = 0
	W = a0
	X = 0
	goto k
Y:
	au = at<<(uint(base.I64_extend_i32_u(i))%64) | as
	ad = B
	ae = a5
	goto l
Z:
	au = 0
	ad = a6
	ae = 0
	goto l
F:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if b+b5 == r {
		goto aa
	}
ab:
	Fn14959(m)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	Fn14960(m, 8977582, 543, 8405354)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cb
	Fn14961(m, 57, 786691, 8408511, d+48)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	k = b
	goto b
ac:
	cd = *(*int32)(unsafe.Add(a, uint32(e)+12))
	be = r + cd
	goto G
aa:
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ah = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if a8 == ah {
		ao = ah
		goto m
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	b7 = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if b6 != b7 {
		ao = ah
		goto m
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(ai)+40))
	if 0 < a9 {
		goto ad
	}
ae:
	b8 = *(*int32)(unsafe.Add(a, uint32(ai)+24))
	K = r + b8
	cF = *(*int64)(unsafe.Add(a, uint32(H)+24))
	*(*int64)(unsafe.Add(a, uint32(K)+24)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(H)+16))
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(H)+8))
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(K))) = cI
	ao = 1
m:
	if ao != 0 {
		goto ac
	}
	goto ab
ad:
	aj = a8
	ak = a9
	al = r
af:
	ba = 0
	j = ba
	av = 0
	I = al
	J = ba
ag:
	bb = j + 12
	aw = int64(*(*uint16)(unsafe.Add(a, uint32(aj+J))))
	if j <= 51 {
		goto ah
	}
	*(*int64)(unsafe.Add(a, uint32(I))) = aw<<(uint(base.I64_extend_i32_u(j))%64) | av
	bc = I + 8
	if bb == 64 {
		goto ai
	}
	ax = int64(uint64(aw) >> (uint(base.I64_extend_i32_u(64-j)) % 64))
	am = bc
	an = j - 52
n:
	if uint32(J) < 510 {
		j = an
		av = ax
		I = am
		J = J + 2
		goto ag
	}
	bd = 1
	if bd < ak {
		aj = aj + 512
		ak = ak - bd
		al = al + 384
		goto af
	}
	goto ae
ah:
	ax = aw<<(uint(base.I64_extend_i32_u(j))%64) | av
	am = I
	an = bb
	goto n
ai:
	ax = 0
	am = bc
	an = 0
	goto n
}
func Fn18645(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, X, b, Y, Z, aa, ab, ac, B, ad, p, C, D, E, ae, af int32
	var ag, t, ah, ai, aj, ak, F, al, am, u, an, G, ao, q, H, I int32
	var J, K, v, ap, L, N, O, c, P, Q, aq, ar, l, n, w, as int32
	var at, au, av, aw, x, ax, ay, az, aA, aB, aC, aD, r, aE, aF, aG int32
	var R, S, aH, h, aI, aJ, i, aK, T, aL, y, d, s, j, o, aM int32
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, U, V, aX, f, g, aY int32
	var aZ, z, A, a0, a1, e int32
	var W, a2, a3, a4, a5 int64
	k = 0
	X = m.G0
	b = X - 96
	m.G0 = b
	Y = Fn18646(m, l0, l3)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		e = k
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aa == 0 {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if C != 0 {
		goto l
	}
	if p == 0 {
		goto m
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	az = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aC = Fn18647(m, p, ay, az, aA, aB, 0, l1, l2)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	e = aC
b:
	m.G0 = b + 96
	return e
a:
	return 0
k:
	Fn14959(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn14960(m, 8983966, 467, 8777841)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	B = 0
	Fn14961(m, 57, 132, B, B)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	e = k
	goto b
e:
	Fn15844(m, b, 64)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Fn15487(m, z)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	e = A
	goto b
f:
	aI = Fn15490(m, l, N, O, 0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto n
	}
	i = Fn15489(m, l)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if i == 0 {
		goto h
	}
	if h == 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 16777216
	T = Fn15488(m, l)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if T == 0 {
		goto h
	}
	if h != 0 {
		goto q
	}
	y = b
r:
	d = T
	s = l1
	j = l2
	o = 2
s:
	aM = Fn15491(m, d, b+72, 4)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		goto t
	}
	aO = Fn15491(m, d, ar, P)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		goto u
	}
	aQ = Fn15491(m, d, aq, Q)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == 0 {
		goto v
	}
	if uint32(i) <= uint32(j) {
		goto w
	}
	aU = Fn15492(m, d, y, 0, i)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		goto x
	}
	if j == 0 {
		goto i
	}
	base.MemoryCopy(m, s, y, j)
i:
	f = d
	g = 1
c:
	if h == 0 {
		z = f
		A = g
		goto e
	}
	Fn15843(m, h, n, 8983966, 318)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	Fn15487(m, f)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	e = g
	goto b
d:
	z = 0
	A = c
	goto e
g:
	r = b + 72
	*(*int64)(unsafe.Add(a, uint32(r)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = b + 92
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(r))) = 8773817
	aE = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aE
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b))) = a5
	aF = Fn15493(m, l, b)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF <= 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if uint32(R) < 65 {
		h = k
		goto f
	}
	S = Fn15839(m, R, 8983966, 239)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if S != 0 {
		h = S
		goto f
	}
	goto d
l:
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = Fn15494(m, D, 9128487)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if E != 0 {
		goto y
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if ai != 0 {
		goto z
	}
	Fn14959(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn14960(m, 8983966, 499, 8777841)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	u = 0
	Fn14961(m, 57, 137, u, u)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	e = u
	goto b
j:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if J != 0 {
		goto A
	}
B:
	v = Fn15839(m, q, 8983966, 504)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = v
	L = 0
	if v == L {
		e = L
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = q
	N = v
	O = q
C:
	c = 0
	if uint32(l2-1073741825) < 3221225472 {
		e = c
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if 1073741824 < uint32(P) {
		e = c
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 1073741824 < uint32(Q) {
		e = c
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	if E != 0 {
		h = k
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(b))) = 8694025
	w = b + 72
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = 0
	W = 0
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(w))) = W
	as = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = as
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = a3
	at = Fn15493(m, l, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto d
	}
	if n == 0 {
		goto D
	}
	if l2 == n {
		goto g
	}
	switch n - 20 {
	case 0, 8, 12, 28, 44:
		goto g
	default:
		goto d
	}
E:
	G = Fn15111(m, p)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if G <= 0 {
		e = 0
		goto b
	}
	q = G
	H = k
	I = k
	goto j
y:
	if p != 0 {
		goto E
	}
	Fn14959(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn14960(m, 8983966, 484, 8777841)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	t = 0
	Fn14961(m, 57, 129, t, t)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	e = t
	goto b
z:
	aj = Fn15494(m, D, 9162860)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto F
	}
	F = 132
G:
	q = F
	H = 3
	I = 23683424
	goto j
F:
	F = 164
	goto G
A:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if K != 0 {
		N = J
		O = K
		goto C
	}
	goto B
D:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l2
	goto g
m:
	Fn14959(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn14960(m, 8983966, 518, 8777841)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	x = 0
	Fn14961(m, 57, 129, x, x)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	e = x
	goto b
n:
	f = 0
	g = c
	goto c
h:
	f = 0
	g = c
	goto c
o:
	if 64 < uint32(i) {
		z = 0
		A = c
		goto e
	}
	goto p
q:
	y = h
	goto r
t:
	f = d
	g = c
	goto c
u:
	f = d
	g = c
	goto c
v:
	f = d
	g = c
	goto c
H:
	Fn15487(m, d)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	U = 8
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = int32(uint32((o^base.I32_rotr(o, int32(16)))&-16711936)>>(uint(U)%32)) ^ base.I32_rotr(o, U)
	V = Fn15488(m, l)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if V != 0 {
		d = V
		s = s + i
		j = j - i
		o = o + 1
		goto s
	}
	f = 0
	g = c
	goto c
w:
	aS = Fn15492(m, d, s, 0, j)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		goto I
	}
	if j != i {
		goto H
	}
	goto i
I:
	f = d
	g = c
	goto c
x:
	f = d
	g = c
	goto c
}
func Fn18760(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, ec, g, ed, x, ee, ef, o, eg, eh, bN, ei, ej, ek, bO, el int32
	var em, en, bP, eo, ep, eq, bQ, er, bR, es, et, y, eu, bS, bT, bU int32
	var ev, bV, ew, ex, bW, bX, ey, ez, eA, eB, S, z, T, bY, eC, c int32
	var bZ, A, h, eD, B, eE, b0, eF, eG, eH, eI, U, l, b1, V, W int32
	var X, eJ, b2, eK, Y, C, b3, b4, b5, Z, b6, b7, aa, ab, b8, b9 int32
	var ac, ad, ca, ae, af, cb, ag, ah, cc, cd, ce, cf, cg, ch, ci, cj int32
	var eL, ai, ck, cl, aj, cm, ak, al, cn, am, an, co, ao, ap, cp, cq int32
	var aq, ar, as, at, eM, cr, eN, au, D, cs, ct, cu, av, cv, cw, aw int32
	var ax, cx, cy, ay, az, cz, aA, aB, cA, aC, aD, cB, cC, cD, cE, cF int32
	var cG, cH, cI, eO, aE, cJ, cK, aF, cL, aG, aH, cM, aI, aJ, cN, aK int32
	var aL, cO, cP, aM, aN, aO, aP, eP, cQ, eQ, aQ, E, cR, cS, cT, aR int32
	var cU, cV, aS, aT, cW, cX, aU, aV, cY, aW, aX, cZ, aY, aZ, c0, c1 int32
	var c2, c3, c4, c5, c6, c7, eR, a0, c8, c9, a1, da, a2, a3, db, a4 int32
	var a5, dc, a6, a7, dd, de, a8, a9, ba, bb, eS, df, eT, bc, F, dg int32
	var dh, di, bd, dj, dk, be, bf, dl, dm, bg, bh, dn, bi, bj, do, bk int32
	var bl, dp, dq, dr, ds, dt, du, dv, dw, eU, bm, dx, dy, bn, dz, bo int32
	var bp, dA, bq, br, dB, bs, bt, dC, dD, bu, p, dE, dF, bv, G, eV int32
	var q, dG, dH, dI, eW, eX, bw, bx, dJ, dK, dL, dM, dN, H, I, dO int32
	var J, dP, dQ, eY, eZ, dR, e0, by, dS, n, e1, dT, K, dU, L, e2 int32
	var j, e3, e4, e5, e6, e7, e8, dV, e9, b, fa, bz, fb, d, bA, fc int32
	var bB, fd, fe, ff, fg, fh, dW, bC, fi, fj, fk, e, fl, bD, fm, bE int32
	var fn, fo, fp, fq, fr, dX, bF, fs, ft, fu, fv, fw, fx, r, fy, i int32
	var fz, dY, fA, fB, fC, s, dZ, d0, bG, N, fD, t, d1, d2, d3, fE int32
	var fF, bH, bI, d4, d5, d6, d7, d8, O, P, d9, Q, R, u, fG, fH int32
	var fI, ea, fJ, f, fK, bJ, fL, bK, fM, fN, fO, fP, fQ, eb, bL, fR int32
	var fS, fT, fU, fV, bM, fW, v, w int32
	var fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc int64
	var gd, ge, gf, gg, gh, gi, gj, gk int64
	_, _ = fv, fU
	k = 0
	ec = m.G0
	g = ec - 16
	m.G0 = g
	if l1&7 == k {
		goto y
	}
	if l1&4 == 0 {
		y = 1
		goto k
	}
	if l2 == 1 {
		goto z
	}
	es = Fn15163(m, l0)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	y = base.B2i32(es != 0)
k:
	eu = base.B2i32(l1&2 == 0)
	bS = y & eu
	if l1&2 == 0 {
		z = bS
		goto l
	}
	if y == 0 {
		z = bS
		goto l
	}
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bT
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bT
	bU = g + 12
	if bU != 0 {
		goto A
	}
B:
	bV = 0
	ew = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ew == bV {
		S = bV
		goto m
	}
	if l0 == 0 {
		goto C
	}
	ex = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bW = base.B2i32(3 < ex)
D:
	bX = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if bW != 0 {
		goto E
	}
	eA = Fn15164(m, l0, bX)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	S = eA
m:
	z = base.B2i32(S != 0)
l:
	if l1&1 == 0 {
		K = z
		goto n
	}
	if z == 0 {
		w = k
		goto c
	}
	T = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = T
	bY = g + 8
	if bY != 0 {
		goto F
	}
G:
	c = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if c == 0 {
		K = T
		goto n
	}
	bZ = 0
	A = g + 12
	*(*int32)(unsafe.Add(a, uint32(A))) = bZ
	h = Fn14340(m)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	if h != 0 {
		goto H
	}
	dT = bZ
I:
	K = base.B2i32(dT != 0)
n:
	dU = 3
	if l1&dU != dU {
		goto J
	}
	if K == 0 {
		w = k
		goto c
	}
	L = 0
	e2 = m.G0
	j = e2 - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = L
	e3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e3 == L {
		v = k
		goto d
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e4 == 0 {
		v = k
		goto d
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if e5 == 0 {
		v = k
		goto d
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if e6 == 0 {
		v = k
		goto d
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	Fn16023(m, e7, j+12, j+8)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	dV = *(*int32)(unsafe.Add(a, uint32(j)+12))
	e9 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	b = Fn15839(m, 100, 8984746, 92)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	if b != 0 {
		goto K
	}
L:
	if b == 0 {
		goto o
	}
	if b == 0 {
		goto p
	}
	fj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if fj == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 9092375
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9028407
	*(*int32)(unsafe.Add(a, uint32(b))) = 8450411
	fk = m.G0
	e = fk - 32
	m.G0 = e
	fl = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if fl != 0 {
		goto M
	}
	dX = 0
N:
	Fn115(m, e+12)
	a = m.M
	bF = b + dX*20
	fs = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(bF)+32)) = fs
	gb = *(*int64)(unsafe.Add(a, uint32(e)+20))
	*(*int64)(unsafe.Add(a, uint32(bF)+24)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(e)+12))
	*(*int64)(unsafe.Add(a, uint32(bF)+16)) = gc
	m.G0 = e + 32
	ft = *(*int32)(unsafe.Add(a, uint32(b)+96))
	fu = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fv = m.T0[fu].(func(*base.Module, int32, int32) int32)(m, b+16, ft)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
p:
	fx = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	r = Fn14312(m, fx)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	if r == 0 {
		goto o
	}
	i = Fn14340(m)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	if i == 0 {
		goto O
	}
	fA = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	fB = Fn15168(m, r, l0, fA, i)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	if fB == 0 {
		Q = r
		R = i
		u = 0
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if s != 0 {
		goto P
	}
	dZ = 0
Q:
	if dZ == 0 {
		goto R
	}
	bG = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if bG != 0 {
		goto S
	}
	N = 1
T:
	fD = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if bG != fD {
		O = N
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if d1 < t {
		O = N
		goto e
	}
	if bG != 0 {
		goto U
	}
	d2 = -1
V:
	if t < d1 {
		goto q
	}
	if t <= 0 {
		goto W
	}
	d3 = t<<2 - 4
	fE = *(*int32)(unsafe.Add(a, uint32(i)))
	fF = *(*int32)(unsafe.Add(a, uint32(s)))
	bH = d3 + fE
	bI = fF + d3
	d4 = t + 1
X:
	d5 = *(*int32)(unsafe.Add(a, uint32(bH)))
	d6 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if uint32(d6) < uint32(d5) {
		O = N
		goto e
	}
	if uint32(d5) < uint32(d6) {
		goto q
	}
	d7 = 4
	d8 = d4 - 1
	if 2 <= d8 {
		bH = bH - d7
		bI = bI - d7
		d4 = d8
		goto X
	}
	P = 0
h:
	Q = r
	R = i
	u = base.B2i32(P == 0)
g:
	Fn14339(m, R)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	Fn14316(m, Q)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	if b == 0 {
		goto r
	}
	fI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if fI == 0 {
		goto r
	}
	if u == 1 {
		goto Y
	}
	ea = 8713069
Z:
	*(*int32)(unsafe.Add(a, uint32(b))) = ea
	fJ = m.G0
	f = fJ - 32
	m.G0 = f
	fK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if fK != 0 {
		goto aa
	}
	eb = 0
ab:
	Fn115(m, f+12)
	a = m.M
	bL = b + eb*20
	fR = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(bL)+32)) = fR
	gj = *(*int64)(unsafe.Add(a, uint32(f)+20))
	*(*int64)(unsafe.Add(a, uint32(bL)+24)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(f)+12))
	*(*int64)(unsafe.Add(a, uint32(bL)+16)) = gk
	m.G0 = f + 32
	fS = *(*int32)(unsafe.Add(a, uint32(b)+96))
	fT = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fU = m.T0[fT].(func(*base.Module, int32, int32) int32)(m, b+16, fS)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	bM = 8817694
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(b))) = bM
r:
	Fn15841(m, b, 8984746, 108)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	v = u
d:
	m.G0 = j + 16
	w = base.B2i32(v != 0)
c:
	m.G0 = g + 16
	return w
y:
	w = 1
	goto c
z:
	ed = m.G0
	x = ed - 16
	m.G0 = x
	ee = Fn15162(m, l0, x+12)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	if ee != 0 {
		goto ac
	}
	bR = 0
ad:
	m.G0 = x + 16
	y = base.B2i32(bR != 0)
	goto k
a:
	return 0
ac:
	o = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if o&1 != 0 {
		goto ae
	}
af:
	if o&8 != 0 {
		goto ag
	}
ah:
	if o&128 != 0 {
		goto ai
	}
aj:
	if o&256 != 0 {
		goto ak
	}
al:
	bR = base.B2i32(o == 0)
	goto ad
ae:
	Fn14959(m)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	Fn14960(m, 8981636, 37, 8419557)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	bN = 0
	Fn14961(m, 5, 117, bN, bN)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	goto af
ag:
	Fn14959(m)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	Fn14960(m, 8981636, 39, 8419557)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	bO = 0
	Fn14961(m, 5, 120, bO, bO)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	goto ah
ai:
	Fn14959(m)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	Fn14960(m, 8981636, 41, 8419557)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	bP = 0
	Fn14961(m, 5, 126, bP, bP)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	goto aj
ak:
	Fn14959(m)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	Fn14960(m, 8981636, 43, 8419557)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	bQ = 0
	Fn14961(m, 5, 103, bQ, bQ)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	goto al
A:
	ev = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(bU))) = ev
	goto B
C:
	bW = 0
	goto D
E:
	ey = Fn15165(m, l0, bX, g+8)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	S = ey
	goto m
F:
	eC = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(bY))) = eC
	goto G
H:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if B != 0 {
		goto am
	}
	U = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l == U {
		n = U
		goto b
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if b1 == 0 {
		goto an
	}
	a9 = 0
	ba = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = ba - 1
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if eS&4 != 0 {
		goto ao
	}
	if ba == 0 {
		goto ap
	}
	eU = *(*int32)(unsafe.Add(a, uint32(c)))
	bm = *(*int32)(unsafe.Add(a, uint32(eU+bb<<2)))
	dx = 0
	dy = 16
	bn = int32(uint32(bm) >> (uint(dy) % 32))
	if bn != 0 {
		goto aq
	}
	dz = dx
ar:
	if bn != 0 {
		goto as
	}
	bo = bm
at:
	bp = int32(uint32(bo) >> 8)
	if bp != 0 {
		goto au
	}
	dA = 0
av:
	if bp != 0 {
		goto aw
	}
	bq = bo
ax:
	br = int32(uint32(bq) >> 4)
	if br != 0 {
		goto ay
	}
	dB = 0
az:
	if br != 0 {
		goto aA
	}
	bs = bq
aB:
	bt = int32(uint32(bs) >> 2)
	if bt != 0 {
		goto aC
	}
	dC = 0
aD:
	if bt != 0 {
		goto aE
	}
	dD = bs
aF:
	bu = bb<<5 | base.B2i32(bm != dx) | dz | dA | dB | dC + base.B2i32(1 < uint32(dD))
s:
	n = base.B2i32(bu == b1)
b:
	Fn14339(m, h)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	dT = n
	goto I
i:
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(A))) = dP
	dQ = 64
	if J == dP {
		by = dQ
		goto t
	}
	if c == 0 {
		by = dQ
		goto t
	}
	eY = Fn14358(m, c, 23344248)
	a = m.M
	if eY < 0 {
		goto aG
	}
	eZ = Fn14358(m, c, J)
	a = m.M
	if eZ < 0 {
		goto aH
	}
	dR = 32
aI:
	e0 = *(*int32)(unsafe.Add(a, uint32(A)))
	by = dR | e0
t:
	*(*int32)(unsafe.Add(a, uint32(A))) = by
	dS = 0
aJ:
	n = base.B2i32(dS != 0)
	goto b
aK:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if p != 0 {
		goto aL
	}
	dE = 0
aM:
	if dE == 0 {
		goto aN
	}
	bv = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if bv != 0 {
		goto aO
	}
	G = 1
aP:
	eV = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if bv != eV {
		H = G
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if dG < q {
		H = G
		goto f
	}
	if bv != 0 {
		goto aQ
	}
	dH = -1
aR:
	if q < dG {
		goto u
	}
	if q <= 0 {
		goto aS
	}
	dI = q<<2 - 4
	eW = *(*int32)(unsafe.Add(a, uint32(h)))
	eX = *(*int32)(unsafe.Add(a, uint32(p)))
	bw = dI + eW
	bx = eX + dI
	dJ = q + 1
aT:
	dK = *(*int32)(unsafe.Add(a, uint32(bw)))
	dL = *(*int32)(unsafe.Add(a, uint32(bx)))
	if uint32(dL) < uint32(dK) {
		H = G
		goto f
	}
	if uint32(dK) < uint32(dL) {
		goto u
	}
	dM = 4
	dN = dJ - 1
	if 2 <= dN {
		bw = bw - dM
		bx = bx - dM
		dJ = dN
		goto aT
	}
	I = 0
j:
	if I < 0 {
		goto aU
	}
	dO = B
aV:
	J = dO
	goto i
am:
	if l0 == 0 {
		goto aW
	}
	eE = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	b0 = eE
aX:
	if b0 == 0 {
		J = B
		goto i
	}
	eF = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if eF == 0 {
		J = B
		goto i
	}
	eG = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	eH = Fn14419(m, h, 23344248, eG)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	if eH != 0 {
		goto aK
	}
	n = 0
	goto b
aW:
	b0 = 0
	goto aX
an:
	V = 0
	W = *(*int32)(unsafe.Add(a, uint32(l)+4))
	X = W - 1
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if eJ&4 != 0 {
		goto aY
	}
	if W == 0 {
		goto aZ
	}
	eL = *(*int32)(unsafe.Add(a, uint32(l)))
	ai = *(*int32)(unsafe.Add(a, uint32(eL+X<<2)))
	ck = 0
	cl = 16
	aj = int32(uint32(ai) >> (uint(cl) % 32))
	if aj != 0 {
		goto a0
	}
	cm = ck
a1:
	if aj != 0 {
		goto a2
	}
	ak = ai
a3:
	al = int32(uint32(ak) >> 8)
	if al != 0 {
		goto a4
	}
	cn = 0
a5:
	if al != 0 {
		goto a6
	}
	am = ak
a7:
	an = int32(uint32(am) >> 4)
	if an != 0 {
		goto a8
	}
	co = 0
a9:
	if an != 0 {
		goto ba
	}
	ao = am
bb:
	ap = int32(uint32(ao) >> 2)
	if ap != 0 {
		goto bc
	}
	cp = 0
bd:
	if ap != 0 {
		goto be
	}
	cq = ao
bf:
	aq = X<<5 | base.B2i32(ai != ck) | cm | cn | co | cp + base.B2i32(1 < uint32(cq))
v:
	ar = 0
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = as - 1
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if eM&4 != 0 {
		goto bg
	}
	if as == 0 {
		goto bh
	}
	eO = *(*int32)(unsafe.Add(a, uint32(c)))
	aE = *(*int32)(unsafe.Add(a, uint32(eO+at<<2)))
	cJ = 0
	cK = 16
	aF = int32(uint32(aE) >> (uint(cK) % 32))
	if aF != 0 {
		goto bi
	}
	cL = cJ
bj:
	if aF != 0 {
		goto bk
	}
	aG = aE
bl:
	aH = int32(uint32(aG) >> 8)
	if aH != 0 {
		goto bm
	}
	cM = 0
bn:
	if aH != 0 {
		goto bo
	}
	aI = aG
bp:
	aJ = int32(uint32(aI) >> 4)
	if aJ != 0 {
		goto bq
	}
	cN = 0
br:
	if aJ != 0 {
		goto bs
	}
	aK = aI
bt:
	aL = int32(uint32(aK) >> 2)
	if aL != 0 {
		goto bu
	}
	cO = 0
bv:
	if aL != 0 {
		goto bw
	}
	cP = aK
bx:
	aM = at<<5 | base.B2i32(aE != cJ) | cL | cM | cN | cO + base.B2i32(1 < uint32(cP))
w:
	if aq <= aM {
		n = U
		goto b
	}
	aN = 0
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = aO - 1
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if eP&4 != 0 {
		goto by
	}
	if aO == 0 {
		goto bz
	}
	eR = *(*int32)(unsafe.Add(a, uint32(c)))
	a0 = *(*int32)(unsafe.Add(a, uint32(eR+aP<<2)))
	c8 = 0
	c9 = 16
	a1 = int32(uint32(a0) >> (uint(c9) % 32))
	if a1 != 0 {
		goto bA
	}
	da = c8
bB:
	if a1 != 0 {
		goto bC
	}
	a2 = a0
bD:
	a3 = int32(uint32(a2) >> 8)
	if a3 != 0 {
		goto bE
	}
	db = 0
bF:
	if a3 != 0 {
		goto bG
	}
	a4 = a2
bH:
	a5 = int32(uint32(a4) >> 4)
	if a5 != 0 {
		goto bI
	}
	dc = 0
bJ:
	if a5 != 0 {
		goto bK
	}
	a6 = a4
bL:
	a7 = int32(uint32(a6) >> 2)
	if a7 != 0 {
		goto bM
	}
	dd = 0
bN:
	if a7 != 0 {
		goto bO
	}
	de = a6
bP:
	a8 = aP<<5 | base.B2i32(a0 != c8) | da | db | dc | dd + base.B2i32(1 < uint32(de))
x:
	n = base.B2i32(1 < a8)
	goto b
aY:
	b2 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if 0 < b2 {
		goto bQ
	}
	ci = V
bR:
	if W != 0 {
		goto bS
	}
	cj = 0
bT:
	aq = cj
	goto v
bQ:
	eK = *(*int32)(unsafe.Add(a, uint32(l)))
	Y = eK
	C = X
	b3 = V
	b4 = b2
	b5 = V
bU:
	if C != 0 {
		goto bV
	}
	Z = -1
bW:
	b6 = 0
	b7 = 16
	aa = *(*int32)(unsafe.Add(a, uint32(Y)))
	ab = int32(uint32(aa) >> (uint(b7) % 32))
	if ab != 0 {
		goto bX
	}
	b8 = b6
bY:
	b9 = 0
	if ab != 0 {
		goto bZ
	}
	ac = aa
b0:
	ad = int32(uint32(ac) >> 8)
	if ad != 0 {
		goto b1
	}
	ca = b9
b2:
	if ad != 0 {
		goto b3
	}
	ae = ac
b4:
	af = int32(uint32(ae) >> 4)
	if af != 0 {
		goto b5
	}
	cb = 0
b6:
	if af != 0 {
		goto b7
	}
	ag = ae
b8:
	ah = int32(uint32(ag) >> 2)
	if ah != 0 {
		goto b9
	}
	cc = 0
ca:
	if ah != 0 {
		goto cb
	}
	cd = ag
cc:
	if C != 0 {
		goto cd
	}
	ce = b8 | base.B2i32(aa != b9) | ca | cb | cc + base.B2i32(1 < uint32(cd))
ce:
	cf = (Z^-1)&32 + b3 + ce
	cg = 1
	ch = b4 - cg
	if ch != 0 {
		Y = Y + 4
		C = C - cg
		b3 = cf
		b4 = ch
		b5 = Z
		goto bU
	}
	ci = cf
	goto bR
bV:
	Z = b5
	goto bW
bX:
	b8 = b7
	goto bY
bZ:
	ac = ab
	goto b0
b1:
	ca = 8
	goto b2
b3:
	ae = ad
	goto b4
b5:
	cb = 4
	goto b6
b7:
	ag = af
	goto b8
b9:
	cc = 2
	goto ca
cb:
	cd = ah
	goto cc
cd:
	ce = b6
	goto ce
bS:
	cj = ci
	goto bT
aZ:
	aq = 0
	goto v
a0:
	cm = cl
	goto a1
a2:
	ak = aj
	goto a3
a4:
	cn = 8
	goto a5
a6:
	am = al
	goto a7
a8:
	co = 4
	goto a9
ba:
	ao = an
	goto bb
bc:
	cp = 2
	goto bd
be:
	cq = ap
	goto bf
bg:
	cr = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 < cr {
		goto cf
	}
	cH = ar
cg:
	if as != 0 {
		goto ch
	}
	cI = 0
ci:
	aM = cI
	goto w
cf:
	eN = *(*int32)(unsafe.Add(a, uint32(c)))
	au = eN
	D = at
	cs = ar
	ct = cr
	cu = ar
cj:
	if D != 0 {
		goto ck
	}
	av = -1
cl:
	cv = 0
	cw = 16
	aw = *(*int32)(unsafe.Add(a, uint32(au)))
	ax = int32(uint32(aw) >> (uint(cw) % 32))
	if ax != 0 {
		goto cm
	}
	cx = cv
cn:
	cy = 0
	if ax != 0 {
		goto co
	}
	ay = aw
cp:
	az = int32(uint32(ay) >> 8)
	if az != 0 {
		goto cq
	}
	cz = cy
cr:
	if az != 0 {
		goto cs
	}
	aA = ay
ct:
	aB = int32(uint32(aA) >> 4)
	if aB != 0 {
		goto cu
	}
	cA = 0
cv:
	if aB != 0 {
		goto cw
	}
	aC = aA
cx:
	aD = int32(uint32(aC) >> 2)
	if aD != 0 {
		goto cy
	}
	cB = 0
cz:
	if aD != 0 {
		goto cA
	}
	cC = aC
cB:
	if D != 0 {
		goto cC
	}
	cD = cx | base.B2i32(aw != cy) | cz | cA | cB + base.B2i32(1 < uint32(cC))
cD:
	cE = (av^-1)&32 + cs + cD
	cF = 1
	cG = ct - cF
	if cG != 0 {
		au = au + 4
		D = D - cF
		cs = cE
		ct = cG
		cu = av
		goto cj
	}
	cH = cE
	goto cg
ck:
	av = cu
	goto cl
cm:
	cx = cw
	goto cn
co:
	ay = ax
	goto cp
cq:
	cz = 8
	goto cr
cs:
	aA = az
	goto ct
cu:
	cA = 4
	goto cv
cw:
	aC = aB
	goto cx
cy:
	cB = 2
	goto cz
cA:
	cC = aD
	goto cB
cC:
	cD = cv
	goto cD
ch:
	cI = cH
	goto ci
bh:
	aM = 0
	goto w
bi:
	cL = cK
	goto bj
bk:
	aG = aF
	goto bl
bm:
	cM = 8
	goto bn
bo:
	aI = aH
	goto bp
bq:
	cN = 4
	goto br
bs:
	aK = aJ
	goto bt
bu:
	cO = 2
	goto bv
bw:
	cP = aL
	goto bx
by:
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 < cQ {
		goto cE
	}
	c6 = aN
cF:
	if aO != 0 {
		goto cG
	}
	c7 = 0
cH:
	a8 = c7
	goto x
cE:
	eQ = *(*int32)(unsafe.Add(a, uint32(c)))
	aQ = eQ
	E = aP
	cR = aN
	cS = cQ
	cT = aN
cI:
	if E != 0 {
		goto cJ
	}
	aR = -1
cK:
	cU = 0
	cV = 16
	aS = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aT = int32(uint32(aS) >> (uint(cV) % 32))
	if aT != 0 {
		goto cL
	}
	cW = cU
cM:
	cX = 0
	if aT != 0 {
		goto cN
	}
	aU = aS
cO:
	aV = int32(uint32(aU) >> 8)
	if aV != 0 {
		goto cP
	}
	cY = cX
cQ:
	if aV != 0 {
		goto cR
	}
	aW = aU
cS:
	aX = int32(uint32(aW) >> 4)
	if aX != 0 {
		goto cT
	}
	cZ = 0
cU:
	if aX != 0 {
		goto cV
	}
	aY = aW
cW:
	aZ = int32(uint32(aY) >> 2)
	if aZ != 0 {
		goto cX
	}
	c0 = 0
cY:
	if aZ != 0 {
		goto cZ
	}
	c1 = aY
c0:
	if E != 0 {
		goto c1
	}
	c2 = cW | base.B2i32(aS != cX) | cY | cZ | c0 + base.B2i32(1 < uint32(c1))
c2:
	c3 = (aR^-1)&32 + cR + c2
	c4 = 1
	c5 = cS - c4
	if c5 != 0 {
		aQ = aQ + 4
		E = E - c4
		cR = c3
		cS = c5
		cT = aR
		goto cI
	}
	c6 = c3
	goto cF
cJ:
	aR = cT
	goto cK
cL:
	cW = cV
	goto cM
cN:
	aU = aT
	goto cO
cP:
	cY = 8
	goto cQ
cR:
	aW = aV
	goto cS
cT:
	cZ = 4
	goto cU
cV:
	aY = aX
	goto cW
cX:
	c0 = 2
	goto cY
cZ:
	c1 = aZ
	goto c0
c1:
	c2 = cU
	goto c2
cG:
	c7 = c6
	goto cH
bz:
	a8 = 0
	goto x
bA:
	da = c9
	goto bB
bC:
	a2 = a1
	goto bD
bE:
	db = 8
	goto bF
bG:
	a4 = a3
	goto bH
bI:
	dc = 4
	goto bJ
bK:
	a6 = a5
	goto bL
bM:
	dd = 2
	goto bN
bO:
	de = a7
	goto bP
ao:
	df = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 < df {
		goto c3
	}
	dv = a9
c4:
	if ba != 0 {
		goto c5
	}
	dw = 0
c6:
	bu = dw
	goto s
c3:
	eT = *(*int32)(unsafe.Add(a, uint32(c)))
	bc = eT
	F = bb
	dg = a9
	dh = df
	di = a9
c7:
	if F != 0 {
		goto c8
	}
	bd = -1
c9:
	dj = 0
	dk = 16
	be = *(*int32)(unsafe.Add(a, uint32(bc)))
	bf = int32(uint32(be) >> (uint(dk) % 32))
	if bf != 0 {
		goto da
	}
	dl = dj
db:
	dm = 0
	if bf != 0 {
		goto dc
	}
	bg = be
dd:
	bh = int32(uint32(bg) >> 8)
	if bh != 0 {
		goto de
	}
	dn = dm
df:
	if bh != 0 {
		goto dg
	}
	bi = bg
dh:
	bj = int32(uint32(bi) >> 4)
	if bj != 0 {
		goto di
	}
	do = 0
dj:
	if bj != 0 {
		goto dk
	}
	bk = bi
dl:
	bl = int32(uint32(bk) >> 2)
	if bl != 0 {
		goto dm
	}
	dp = 0
dn:
	if bl != 0 {
		goto do
	}
	dq = bk
dp:
	if F != 0 {
		goto dq
	}
	dr = dl | base.B2i32(be != dm) | dn | do | dp + base.B2i32(1 < uint32(dq))
dr:
	ds = (bd^-1)&32 + dg + dr
	dt = 1
	du = dh - dt
	if du != 0 {
		bc = bc + 4
		F = F - dt
		dg = ds
		dh = du
		di = bd
		goto c7
	}
	dv = ds
	goto c4
c8:
	bd = di
	goto c9
da:
	dl = dk
	goto db
dc:
	bg = bf
	goto dd
de:
	dn = 8
	goto df
dg:
	bi = bh
	goto dh
di:
	do = 4
	goto dj
dk:
	bk = bj
	goto dl
dm:
	dp = 2
	goto dn
do:
	dq = bl
	goto dp
dq:
	dr = dj
	goto dr
c5:
	dw = dv
	goto c6
ap:
	bu = 0
	goto s
aq:
	dz = dy
	goto ar
as:
	bo = bn
	goto at
au:
	dA = 8
	goto av
aw:
	bq = bp
	goto ax
ay:
	dB = 4
	goto az
aA:
	bs = br
	goto aB
aC:
	dC = 2
	goto aD
aE:
	dD = bt
	goto aF
aL:
	dE = h
	goto aM
aN:
	if h != 0 {
		goto ds
	}
	dF = base.B2i32(p != 0)
dt:
	I = dF
	goto j
ds:
	dF = -1
	goto dt
aO:
	G = -1
	goto aP
f:
	I = H
	goto j
aQ:
	dH = 1
	goto aR
u:
	H = dH
	goto f
aS:
	I = 0
	goto j
aU:
	dO = h
	goto aV
aG:
	dR = 16
	goto aI
aH:
	dS = 1
	goto aJ
J:
	w = K
	goto c
K:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e9
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dV
	bz = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(b))) = bz
	fb = m.G0
	d = fb - 32
	m.G0 = d
	if dV != 0 {
		goto du
	}
	dW = 0
dv:
	Fn115(m, d+12)
	a = m.M
	bC = b + dW*20
	fi = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(bC)+32)) = fi
	f3 = *(*int64)(unsafe.Add(a, uint32(d)+20))
	*(*int64)(unsafe.Add(a, uint32(bC)+24)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(bC)+16)) = f4
	m.G0 = d + 32
	goto L
du:
	bA = d + 12
	fc = *(*int32)(unsafe.Add(a, uint32(b)))
	bB = 0
	Fn15930(m, bA, 8800171, fc, bB)
	a = m.M
	fd = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fd
	fX = *(*int64)(unsafe.Add(a, uint32(d)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fY
	fe = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn15930(m, bA, 8808644, fe, bB)
	a = m.M
	ff = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ff
	fZ = *(*int64)(unsafe.Add(a, uint32(d)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = f0
	fg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn15930(m, bA, 8962159, fg, bB)
	a = m.M
	fh = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fh
	f1 = *(*int64)(unsafe.Add(a, uint32(d)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f2
	dW = 3
	goto dv
o:
	d9 = 0
	Q = d9
	R = L
	u = d9
	goto g
M:
	bD = e + 12
	fm = *(*int32)(unsafe.Add(a, uint32(b)))
	bE = 0
	Fn15930(m, bD, 8800171, fm, bE)
	a = m.M
	fn = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fn
	f5 = *(*int64)(unsafe.Add(a, uint32(e)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(e)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f6
	fo = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn15930(m, bD, 8808644, fo, bE)
	a = m.M
	fp = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fp
	f7 = *(*int64)(unsafe.Add(a, uint32(e)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(e)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = f8
	fq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn15930(m, bD, 8962159, fq, bE)
	a = m.M
	fr = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fr
	f9 = *(*int64)(unsafe.Add(a, uint32(e)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(e)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ga
	dX = 3
	goto N
O:
	dY = 0
	Q = r
	R = dY
	u = dY
	goto g
P:
	dZ = i
	goto Q
R:
	if i != 0 {
		goto dw
	}
	d0 = base.B2i32(s != 0)
dx:
	P = d0
	goto h
dw:
	d0 = -1
	goto dx
S:
	N = -1
	goto T
e:
	P = O
	goto h
U:
	d2 = 1
	goto V
q:
	O = d2
	goto e
W:
	P = 0
	goto h
Y:
	ea = 8514369
	goto Z
aa:
	bJ = f + 12
	fL = *(*int32)(unsafe.Add(a, uint32(b)))
	bK = 0
	Fn15930(m, bJ, 8800171, fL, bK)
	a = m.M
	fM = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fM
	gd = *(*int64)(unsafe.Add(a, uint32(f)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(f)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ge
	fN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn15930(m, bJ, 8808644, fN, bK)
	a = m.M
	fO = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fO
	gf = *(*int64)(unsafe.Add(a, uint32(f)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(f)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = gg
	fP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn15930(m, bJ, 8962159, fP, bK)
	a = m.M
	fQ = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fQ
	gh = *(*int64)(unsafe.Add(a, uint32(f)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(f)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gi
	eb = 3
	goto ab
}
func Fn20472(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, F, g, b, k, l, w, n, G, h, o, x, H, I, J, K int32
	var i, y, L, p, q, N, O, P, Q, R, S, T, U, V, W, z int32
	var X, Y, Z, r, aa, ab, ac, ad, ae, s, af, ag, ah, t, ai, aj int32
	var ak, al, u, d, c, am, an, ao, ap, aq, ar, as, at, au, av, aw int32
	var ax, ay, az, aA, aB, aC, aD, aE, A, v, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, e int32
	var B, C, D, E, j, aW, aX, aY int64
	_, _, _, _, _ = ag, az, aB, aQ, aS
	f = 0
	F = m.G0
	g = F - 16
	m.G0 = g
	if l2 == f {
		e = l1
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l1 == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	if k == 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l <= 0 {
		p = l
		goto d
	}
	w = l
	n = f
l:
	G = *(*int32)(unsafe.Add(a, uint32(l1+12+n*24)))
	h = 0
m:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(h+k))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(h+G))))
	if o == x {
		goto n
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[108]))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[108]))))
	if J != K {
		i = w
		goto i
	}
o:
	h = h + 1
	goto m
c:
	m.G0 = g + 16
	return e
b:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if am != 0 {
		goto p
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = A + 1
	v = c + A*24
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*int64)(unsafe.Add(a, uint32(v+28))) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(v+20))) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(v+12))) = aY
	aF = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(aF) <= uint32(l2) {
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(aG) <= uint32(l2) {
		goto q
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if uint32(l2) < uint32(aI) {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = l2
e:
	e = c
	goto c
r:
	if b != 0 {
		goto s
	}
	V = *(*int32)(unsafe.Add(a, _consts[109]))
	if V != 0 {
		goto t
	}
	aj = *(*int32)(unsafe.Add(a, _consts[110]))
	ak = m.T0[aj].(func(*base.Module, int32) int32)(m, 36)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	u = ak
u:
	if u != 0 {
		d = u
		goto k
	}
	c = 0
	goto b
d:
	q = p*24 + 36
	N = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(N) <= uint32(l1) {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(O) <= uint32(l1) {
		goto v
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if uint32(l1) < uint32(P) {
		goto f
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(b)+310)))
	if uint32(q) <= uint32(Q) {
		c = l1
		goto b
	}
f:
	R = Fn19877(m, b, l1, base.I64_extend_i32_u(q))
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = R
	goto b
h:
	if l1 == 0 {
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = L
	goto d
w:
	p = i
	goto d
x:
	y = n + 1
	if y < i {
		w = i
		n = y
		goto l
	}
	goto w
i:
	goto x
n:
	if o != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	Fn19917(m, l0, 8574122, g)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		I = *(*int32)(unsafe.Add(a, uint32(l1)))
		i = I
		goto i
	}
a:
	return 0
v:
	if 129 <= uint32(q) {
		goto f
	}
	c = l1
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	j = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(d))) = j
	c = d
	goto b
s:
	T = Fn19876(m, b, 36)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	u = T
	goto u
t:
	W = *(*int32)(unsafe.Add(a, _consts[111]))
	z = m.T0[W].(func(*base.Module, int32) int32)(m, 36)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, _consts[112]))
	if uint32(Y) <= 35 {
		goto y
	}
z:
	B = *(*int64)(unsafe.Add(a, _consts[113]))
	if B <= 0 {
		goto g
	}
	C = base.I64_extend_i32_s(z)
	D = int64(*(*uint32)(unsafe.Add(a, _consts[114])))
	if B-C <= D {
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[115])) = 0
g:
	Z = *(*int32)(unsafe.Add(a, _consts[110]))
	r = m.T0[Z].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if r == 0 {
		c = f
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, _consts[116]))
	ac = m.T0[ab].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, _consts[114]))
	s = ac + ae
	*(*int32)(unsafe.Add(a, _consts[114])) = s
	af = *(*int32)(unsafe.Add(a, _consts[117]))
	if uint32(af) < uint32(s) {
		goto B
	}
C:
	ag = 25702052
	ah = *(*int32)(unsafe.Add(a, _consts[118]))
	t = ah + 1
	*(*int32)(unsafe.Add(a, _consts[118])) = t
	ai = *(*int32)(unsafe.Add(a, _consts[119]))
	if uint32(ai) < uint32(t) {
		goto D
	}
E:
	d = r
	goto k
y:
	*(*int32)(unsafe.Add(a, _consts[112])) = 36
	goto z
A:
	*(*int32)(unsafe.Add(a, _consts[115])) = 1
	E = *(*int64)(unsafe.Add(a, _consts[120]))
	if E == 0 {
		goto g
	}
	if D < E-C {
		goto g
	}
	c = f
	goto b
B:
	*(*int32)(unsafe.Add(a, _consts[117])) = s
	goto C
D:
	*(*int32)(unsafe.Add(a, _consts[119])) = t
	goto E
p:
	Fn20322(m, b, l2)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(ao) <= uint32(l2) {
		goto F
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(ap) <= uint32(l2) {
		goto G
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if !(uint32(l2) < uint32(ar)) {
		as = *(*int32)(unsafe.Add(a, uint32(b)+336))
		*(*int32)(unsafe.Add(a, uint32(l2))) = as
		*(*int32)(unsafe.Add(a, uint32(b)+336)) = l2
		e = l1
		goto c
	}
F:
	at = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if at != 0 {
		goto H
	}
	av = *(*int32)(unsafe.Add(a, _consts[109]))
	if av != 0 {
		goto I
	}
J:
	aD = *(*int32)(unsafe.Add(a, _consts[121]))
	m.T0[aD].(func(*base.Module, int32))(m, l2)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	e = l1
	goto c
G:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = l2
	e = l1
	goto c
H:
	Fn19856(m, b, l2)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	e = l1
	goto c
I:
	aw = *(*int32)(unsafe.Add(a, _consts[116]))
	ax = m.T0[aw].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = 25702016
	aA = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, _consts[114])) = aA - ax
	aB = 25702052
	aC = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, _consts[118])) = aC - 1
	goto J
j:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if aK != 0 {
		goto K
	}
	aM = *(*int32)(unsafe.Add(a, _consts[109]))
	if aM != 0 {
		goto L
	}
M:
	aU = *(*int32)(unsafe.Add(a, _consts[121]))
	m.T0[aU].(func(*base.Module, int32))(m, l2)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto e
q:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = l2
	goto e
K:
	Fn19856(m, b, l2)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto e
L:
	aN = *(*int32)(unsafe.Add(a, _consts[116]))
	aO = m.T0[aN].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = 25702016
	aR = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, _consts[114])) = aR - aO
	aS = 25702052
	aT = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, _consts[118])) = aT - 1
	goto M
}
func Fn20502(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, ah, e, f, ai, b, r, N, s, aj, h, t, O, u, v, w int32
	var P, ak, al, Q, n, x, R, am, an, i, o, ao, S, d, y, ap int32
	var z, A, c, T, B, aq, j, C, U, D, E, F, V, ar, as, W int32
	var p, G, X, at, au, q, av, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, Y, aP, Z, H, I, aQ int32
	var aR, aS, aa, aT, ab, aU, aV, ac, aW, J, aX, K, ad, ae, aY, aZ int32
	var a0, af, ag, a1, L, k, l int32
	var a2 int64
	_, _ = aI, aK
	g = 0
	ah = m.G0
	e = ah - 16
	m.G0 = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	b = *(*int32)(unsafe.Add(a, uint32(ai)))
	r = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if r == g {
		goto p
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+20))
	s = N - 1
	if N <= 0 {
		goto q
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	h = s
	t = aj + s<<4
r:
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	if O == 0 {
		goto i
	}
	u = O
	v = r
s:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if w == P {
		goto t
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[108]))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[108]))))
	if ak != al {
		goto i
	}
u:
	Q = 1
	u = u + Q
	v = v + Q
	goto s
a:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if o == 0 {
		k = e
		l = g
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	if 0 < ao {
		goto v
	}
w:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if J == 0 {
		k = e
		l = g
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(J)))
	if aX <= 0 {
		k = e
		l = g
		goto c
	}
	K = 20
	ad = J
	ae = 0
x:
	aY = *(*int32)(unsafe.Add(a, uint32(K+ad)))
	aZ = Fn20504(m, l0, aY)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	if aZ != 0 {
		L = e
		goto e
	}
	af = ae + 1
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	a1 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if af < a1 {
		K = K + 24
		ad = ag
		ae = af
		goto x
	}
	k = e
	l = g
c:
	m.G0 = k + 16
	return l
p:
	i = -1
	goto a
q:
	i = s
	goto a
y:
	i = -1
	goto a
i:
	if h != 0 {
		goto j
	}
	n = 0
z:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[122]))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(n+r))))
	if x == R {
		goto A
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[108]))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[108]))))
	if am != an {
		goto j
	}
B:
	n = n + 1
	goto z
t:
	if w != 0 {
		goto u
	}
	i = h
	goto a
j:
	if 0 < h {
		h = h - 1
		t = t - 16
		goto r
	}
	goto y
A:
	if x != 0 {
		goto B
	}
	i = 0
	goto a
e:
	k = L
	l = 2
	goto c
v:
	S = o + 8
	d = S
	y = 0
C:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(f)+36)))
	if ap != 0 {
		goto f
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(d)+13)))
	if z&4 != 0 {
		goto f
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	if A&1 != 0 {
		H = z
		I = A
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if c == 0 {
		H = z
		I = A
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+20))
	B = T - 1
	if T <= 0 {
		goto D
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	j = B
	C = aq + B<<4
E:
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if U == 0 {
		goto k
	}
	D = U
	E = c
F:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if F == V {
		goto G
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[108]))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[108]))))
	if ar != as {
		goto k
	}
H:
	W = 1
	D = D + W
	E = E + W
	goto F
f:
	aa = S + y*48
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+14)))
	if aT&8 != 0 {
		goto l
	}
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+40))
	if ab == 0 {
		goto l
	}
	aU = Fn20461(m, f+4, ab)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	if aU != 0 {
		L = e
		goto e
	}
l:
	ac = y + 1
	aW = *(*int32)(unsafe.Add(a, uint32(o)))
	if ac < aW {
		d = d + 48
		y = ac
		goto C
	}
	goto w
g:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+32))
	aR = I | 1
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(aR)
	aS = H | 256
	*(*uint16)(unsafe.Add(a, uint32(d)+13)) = uint16(aS)
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aQ
	goto f
d:
	if q != i {
		goto I
	}
	if b == 0 {
		goto m
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(ax) <= uint32(c) {
		goto n
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(ay) <= uint32(c) {
		goto J
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if uint32(c) < uint32(aA) {
		goto n
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = c
h:
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(d)+13)))
	Y = aO | 1024
	*(*uint16)(unsafe.Add(a, uint32(d)+13)) = uint16(Y)
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	Z = aP | 2
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(Z)
	H = Y
	I = Z
	goto g
D:
	q = B
	goto d
K:
	q = -1
	goto d
k:
	if j != 0 {
		goto o
	}
	p = 0
L:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[122]))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(p+c))))
	if G == X {
		goto M
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[108]))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[108]))))
	if at != au {
		goto o
	}
N:
	p = p + 1
	goto L
G:
	if F != 0 {
		goto H
	}
	q = j
	goto d
o:
	if 0 < j {
		j = j - 1
		C = C - 16
		goto E
	}
	goto K
M:
	if G != 0 {
		goto N
	}
	q = 0
	goto d
I:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	a2 = *(*int64)(unsafe.Add(a, uint32(f)+44))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(e))) = a2
	Fn19917(m, av, 8567394, e)
	a = m.M
	aw = m.ExcPending
	if aw == 0 {
		L = e
		goto e
	}
b:
	return 0
m:
	aE = *(*int32)(unsafe.Add(a, _consts[109]))
	if aE != 0 {
		goto O
	}
P:
	aM = *(*int32)(unsafe.Add(a, _consts[121]))
	m.T0[aM].(func(*base.Module, int32))(m, c)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	goto h
n:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if aC == 0 {
		goto m
	}
	Fn19856(m, b, c)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	goto h
J:
	az = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = c
	goto h
O:
	aF = *(*int32)(unsafe.Add(a, _consts[116]))
	aG = m.T0[aF].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	aI = 25702016
	aJ = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, _consts[114])) = aJ - aG
	aK = 25702052
	aL = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, _consts[118])) = aL - 1
	goto P
}
func Fn20574(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, aX, aY, j, p, T, U, V, q, W, X, r, Y, aZ, a0, Z int32
	var aa, ab, ac, ad, ae, af, k, a1, a2, s, t, u, ag, a3, a4, ah int32
	var ai, v, a5, a6, aj, f, w, d, ak, x, al, am, a7, a8, an, y int32
	var ao, ap, z, A, B, C, aq, a9, ba, ar, as, b, c, at, D, E int32
	var l, F, au, av, G, aw, ax, ay, H, az, bb, bc, aA, aB, aC, aD int32
	var aE, aF, aG, n, bd, be, I, J, K, aH, bf, bg, aI, aJ, L, aK int32
	var g, o, aL, aM, N, aN, h, bh, bi, bj, aO, bk, O, P, Q, aP int32
	var bl, bm, aQ, bn, aR, aS, aT, bo, e, aU, R, S, aV int32
	var aW int64
	i = 0
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	aW = *(*int64)(unsafe.Add(a, uint32(aX)+32))
	if aW&16384 == 0 {
		goto c
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+43)))
	if aY != 0 {
		goto c
	}
	if l2 == 0 {
		goto n
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if aj == 0 {
		goto o
	}
	f = aj
	w = i
	d = 1
p:
	ak = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if ak <= 0 {
		b = w
		c = d
		goto a
	}
	x = f + 36
	al = ak
q:
	am = *(*int32)(unsafe.Add(a, uint32(x)))
	a7 = *(*int32)(unsafe.Add(a, uint32(l2+am<<2)))
	if 0 <= a7 {
		goto i
	}
	if l3 != 0 {
		goto r
	}
s:
	an = al - 1
	if an != 0 {
		x = x + 8
		al = an
		goto q
	}
	b = w
	c = d
a:
	at = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if at != 0 {
		f = at
		w = b
		d = c
		goto p
	}
	D = b
	E = c
t:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if au != 0 {
		goto u
	}
	H = i
v:
	az = *(*int32)(unsafe.Add(a, uint32(l)+68))
	if az != 0 {
		goto w
	}
	aB = l + 60
	aC = l - -64
x:
	aD = 25702500
	aE = *(*int32)(unsafe.Add(a, uint32(aB)))
	if aE == 0 {
		L = aD
		goto d
	}
	aF = aC
	aG = aE
y:
	n = *(*int32)(unsafe.Add(a, uint32(aF)))
	bd = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if H != bd {
		goto j
	}
	be = *(*int32)(unsafe.Add(a, uint32(n)+12))
	I = be
	J = F
z:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if K == aH {
		goto A
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[108]))))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+uint32(_consts[108]))))
	if bf != bg {
		goto j
	}
B:
	aI = 1
	I = I + aI
	J = J + aI
	goto z
k:
	return aV
c:
	aV = 0
	goto k
e:
	if R != 0 {
		aV = S
		goto k
	}
	goto c
n:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if T == 0 {
		goto C
	}
	U = T
	V = 0
	q = p + 1
D:
	W = (V + U&223) * -1640531535
	X = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if X != 0 {
		U = X
		V = W
		q = q + 1
		goto D
	}
	r = W
E:
	Y = *(*int32)(unsafe.Add(a, uint32(j)+68))
	if Y != 0 {
		goto F
	}
	aa = j + 60
	ab = j - -64
G:
	ac = 25702500
	ad = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ad == 0 {
		v = ac
		goto f
	}
	ae = ab
	af = ad
H:
	k = *(*int32)(unsafe.Add(a, uint32(ae)))
	a1 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if r != a1 {
		goto l
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	s = a2
	t = p
I:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if u == ag {
		goto J
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[108]))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[108]))))
	if a3 != a4 {
		goto l
	}
K:
	ah = 1
	s = s + ah
	t = t + ah
	goto I
C:
	r = 0
	goto E
F:
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+56))
	a0 = base.I32_rem_u_s(r, aZ)
	Z = Y + a0<<3
	aa = Z
	ab = Z + 4
	goto G
f:
	a5 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if a5 != 0 {
		goto L
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	R = base.B2i32(a6 != 0)
	S = 1
	goto e
M:
	v = ac
	goto f
l:
	ai = af - 1
	if ai != 0 {
		ae = k
		af = ai
		goto H
	}
	goto M
J:
	if u != 0 {
		goto K
	}
	v = k
	goto f
L:
	return 1
o:
	D = i
	E = 1
	goto t
N:
	y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ao == 0 {
		goto O
	}
	z = 1
	if y == 0 {
		b = z
		c = d
		goto a
	}
	A = y
	B = ao
P:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if C == aq {
		goto Q
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[108]))))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+uint32(_consts[108]))))
	if a9 != ba {
		b = z
		c = d
		goto a
	}
R:
	ar = 1
	A = A + ar
	B = B + ar
	goto P
i:
	goto N
r:
	a8 = int32(*(*int16)(unsafe.Add(a, uint32(l1)+32)))
	if am == a8 {
		goto i
	}
	goto s
m:
	b = as
	c = 2
	goto a
O:
	ap = 1
	if y == 0 {
		as = ap
		goto m
	}
	b = ap
	c = d
	goto a
Q:
	if C != 0 {
		goto R
	}
	as = z
	goto m
u:
	av = au
	G = F + 1
	aw = i
S:
	ax = (aw + av&223) * -1640531535
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if ay != 0 {
		av = ay
		G = G + 1
		aw = ax
		goto S
	}
	H = ax
	goto v
w:
	bb = *(*int32)(unsafe.Add(a, uint32(l)+56))
	bc = base.I32_rem_u_s(H, bb)
	aA = az + bc<<3
	aB = aA
	aC = aA + 4
	goto x
d:
	aK = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if aK == 0 {
		R = D
		S = E
		goto e
	}
	g = aK
	o = D
T:
	aL = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if aL <= 0 {
		e = o
		goto b
	}
	aM = int32(*(*int16)(unsafe.Add(a, uint32(l1)+34)))
	if aM <= 0 {
		e = o
		goto b
	}
	N = 0
U:
	aN = *(*int32)(unsafe.Add(a, uint32(g+N<<3)+40))
	h = 0
V:
	bh = *(*int32)(unsafe.Add(a, uint32(l2+h<<2)))
	if bh < 0 {
		goto W
	}
X:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aO = bj + h*12
	if aN != 0 {
		goto Y
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+10)))
	if bn&1 != 0 {
		goto g
	}
h:
	aR = h + 1
	if aR != aM {
		h = aR
		goto V
	}
	aS = N + 1
	if aS != aL {
		N = aS
		goto U
	}
	e = o
b:
	aU = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aU != 0 {
		g = aU
		o = e
		goto T
	}
	R = e
	S = E
	goto e
Z:
	L = aD
	goto d
j:
	aJ = aG - 1
	if aJ != 0 {
		aF = n
		aG = aJ
		goto y
	}
	goto Z
A:
	if K != 0 {
		goto B
	}
	L = n
	goto d
aa:
	aT = 1
	if aW&34359738368 != 0 {
		e = aT
		goto b
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(g)+26)))
	if bo == 0 {
		e = aT
		goto b
	}
	return 2
g:
	goto aa
W:
	if l3 == 0 {
		goto h
	}
	bi = int32(*(*int16)(unsafe.Add(a, uint32(l1)+32)))
	if h != bi {
		goto h
	}
	goto X
Y:
	bk = *(*int32)(unsafe.Add(a, uint32(aO)))
	O = bk
	P = aN
ab:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if Q == aP {
		goto ac
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[108]))))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+uint32(_consts[108]))))
	if bl != bm {
		goto h
	}
ad:
	aQ = 1
	O = O + aQ
	P = P + aQ
	goto ab
ac:
	if Q != 0 {
		goto ad
	}
	goto g
	goto g
}
func Fn20873(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var X, mk, o, ar, gk, gl, ml, mm, mn, mo, v, as, gm, gn, mp, mq int32
	var mr, ms, a5, C, ci, mt, mu, gp, at, mv, mw, mx, my, cj, ck, h int32
	var b, au, mz, gq, cl, mA, gr, mB, mC, cm, mD, mE, mF, gs, a6, gt int32
	var mG, gu, mH, mI, mJ, mK, mL, gv, mM, gw, mN, gx, gy, mO, mP, mQ int32
	var cn, co, mR, cp, gz, cq, mS, gA, gB, cr, mT, cs, a7, gC, mU, mV int32
	var gD, mW, mX, ct, gE, mY, mZ, m0, gF, gG, gH, a8, cu, m1, m2, m3 int32
	var cv, cw, m4, m5, gI, gJ, m6, m7, gK, cx, gL, m8, cy, cz, m9, na int32
	var cA, nb, nc, a9, ba, av, gM, gN, gO, nd, gP, cB, aw, cC, cD, gQ int32
	var cE, cF, gR, cG, gS, ax, gT, gU, gV, ne, cH, cI, ay, nf, cJ, ng int32
	var nh, gW, gX, ni, nj, nk, nl, bb, bc, gY, gZ, cK, i, c, az, nm int32
	var g0, cL, nn, g1, no, np, cM, nq, nr, ns, g2, bd, g3, nt, g4, nu int32
	var nv, nw, nx, ny, g5, nz, g6, nA, g7, g8, nB, nC, nD, cN, cO, nE int32
	var cP, g9, cQ, nF, ha, hb, cR, nG, cS, be, hc, nH, nI, hd, nJ, nK int32
	var cT, he, nL, nM, nN, hf, hg, hh, bf, cU, nO, nP, nQ, cV, cW, nR int32
	var nS, hi, hj, nT, nU, hk, cX, hl, nV, cY, cZ, nW, nX, c0, nY, nZ int32
	var bg, bh, aA, hm, hn, ho, n0, hp, c1, aB, c2, c3, hq, c4, c5, hr int32
	var c6, hs, aC, ht, hu, hv, n1, c7, c8, aD, n2, c9, n3, n4, da, hw int32
	var db, bi, j, d, aE, n5, hx, dc, n6, hy, n7, n8, dd, n9, oa, ob int32
	var hz, bj, hA, oc, hB, od, oe, of, og, oh, hC, oi, hD, oj, hE, hF int32
	var ok, ol, om, de, df, on, dg, hG, dh, oo, hH, hI, di, op, dj, bk int32
	var hJ, oq, or, hK, os, ot, dk, hL, ou, ov, ow, hM, hN, hO, bl, dl int32
	var ox, oy, oz, dm, dn, oA, oB, hP, hQ, oC, oD, hR, do, hS, oE, dp int32
	var dq, oF, oG, dr, oH, oI, bm, bn, aF, hT, hU, hV, oJ, hW, ds, aG int32
	var dt, du, hX, dv, dw, hY, dx, hZ, aH, h0, h1, h2, oK, dy, dz, aI int32
	var oL, dA, oM, oN, dB, h3, bo, dC, Y, h4, dD, dE, k, e, aJ, oO int32
	var h5, dF, oP, h6, oQ, oR, dG, oS, oT, oU, h7, bp, h8, oV, h9, oW int32
	var oX, oY, oZ, o0, ia, o1, ib, o2, ic, id, o3, o4, o5, dH, dI, o6 int32
	var dJ, ie, dK, o7, ig, ih, dL, o8, dM, bq, ii, o9, pa, ij, pb, pc int32
	var dN, ik, pd, pe, pf, il, im, in, br, dO, pg, ph, pi, dP, dQ, pj int32
	var pk, io, ip, pl, pm, iq, dR, ir, pn, dS, dT, po, pp, dU, pq, pr int32
	var bs, bt, aK, is, it, iu, ps, iv, dV, aL, dW, dX, iw, dY, dZ, ix int32
	var d0, iy, aM, iz, iA, iB, pt, d1, d2, aN, pu, d3, pv, pw, d4, d5 int32
	var bu, d6, l, f, aO, px, iC, d7, py, iD, pz, pA, d8, pB, pC, pD int32
	var iE, bv, iF, pE, iG, pF, pG, pH, pI, pJ, iH, pK, iI, pL, iJ, iK int32
	var pM, pN, pO, d9, ea, pP, eb, iL, ec, pQ, iM, iN, ed, pR, ee, bw int32
	var iO, pS, pT, iP, pU, pV, ef, iQ, pW, pX, pY, iR, iS, iT, bx, eg int32
	var pZ, p0, p1, eh, ei, p2, p3, iU, iV, p4, p5, iW, ej, iX, p6, ek int32
	var el, p7, p8, em, p9, qa, by, bz, aP, iY, iZ, i0, qb, i1, en, aQ int32
	var eo, ep, i2, eq, er, i3, es, i4, aR, i5, i6, i7, qc, et, eu, aS int32
	var qd, ev, qe, qf, ew, i8, bA, ex, i9, ja, bB, qg, qh, qi, qj, jb int32
	var qk, aT, bC, n, g, aU, ql, jc, ey, qm, jd, qn, qo, ez, qp, qq int32
	var qr, je, bD, jf, qs, jg, qt, qu, qv, qw, qx, jh, qy, ji, qz, jj int32
	var jk, qA, qB, qC, eA, eB, qD, eC, jl, eD, qE, jm, jn, eE, qF, eF int32
	var bE, jo, qG, qH, jp, qI, qJ, eG, jq, qK, qL, qM, jr, js, jt, bF int32
	var eH, qN, qO, qP, eI, eJ, qQ, qR, ju, jv, qS, qT, jw, eK, jx, qU int32
	var eL, eM, qV, qW, eN, qX, qY, bG, bH, aV, jy, jz, jA, qZ, jB, eO int32
	var aW, eP, eQ, jC, eR, eS, jD, eT, jE, aX, jF, jG, jH, q0, eU, eV int32
	var aY, q1, eW, q2, q3, q4, q5, q6, jI, jJ, q7, q8, q9 int32
	var jK, ra, rb, D, bI, aZ, jL, jM, eX, jN, bJ, jO, jP, eY, bK, jQ int64
	var eZ, jR, e0, e1, jS, jT, jU, E, Z, e2, jV, jW, jX, e3, e4, bL int64
	var e5, jY, jZ, w, rc, rd, re, rf, j0, j1, j2, bM, j3, e6, j4, j5 int64
	var F, j6, j7, bN, e7, e8, j8, e9, aa, fa, G, j9, ka, ab, p, bO int64
	var a0, kb, kc, fb, kd, bP, ke, kf, fc, bQ, kg, fd, kh, fe, ff, ki int64
	var kj, kk, H, ac, fg, kl, km, kn, fh, fi, bR, fj, ko, kp, x, rg int64
	var rh, ri, rj, kq, kr, ks, bS, kt, fk, ku, kv, I, kw, kx, bT, fl int64
	var fm, ky, fn, ad, fo, J, kz, kA, ae, q, bU, a1, kB, kC, fp, kD int64
	var bV, kE, kF, fq, bW, kG, fr, kH, fs, ft, kI, kJ, kK, K, af, fu int64
	var kL, kM, kN, fv, fw, bX, fx, kO, kP, y, rk, rl, rm, rn, kQ, kR int64
	var kS, bY, kT, fy, kU, kV, L, kW, kX, bZ, fz, fA, kY, fB, ag, fC int64
	var N, kZ, k0, ah, r, b0, a2, k1, k2, fD, k3, b1, k4, k5, fE, b2 int64
	var k6, fF, k7, fG, fH, k8, k9, la, O, ai, fI, lb, lc, ld, fJ, fK int64
	var b3, fL, le, lf, z, ro, rp, rq, rr, lg, lh, li, b4, lj, fM, lk int64
	var ll, P, lm, ln, b5, fN, fO, lo, fP, aj, fQ, Q, lp, lq, ak, s int64
	var b6, a3, lr, ls, fR, lt, b7, lu, lv, fS, b8, lw, fT, lx, fU, fV int64
	var ly, lz, lA, R, al, fW, lB, lC, lD, fX, fY, b9, fZ, lE, lF, A int64
	var rs, rt, ru, rv, lG, lH, lI, ca, lJ, f0, lK, lL, S, lM, lN, cb int64
	var f1, f2, lO, f3, am, f4, T, lP, lQ, an, t, cc, a4, lR, lS, f5 int64
	var lT, cd, lU, lV, f6, ce, lW, f7, lX, f8, f9, lY, lZ, l3, U, ao int64
	var ga, l4, l5, l6, gb, gc, cf, gd, l7, l8, B, rw, rx, ry, rz, l9 int64
	var ma, mb, cg, mc, ge, md, me, V, mf, mg, ch, gf, gg, mh, gh, ap int64
	var gi, W, mi, mj, aq, u int64
	var gj float64
	_ = my
	X = 0
	jK = 0
	mk = m.G0
	o = mk - 48
	m.G0 = o
	ar = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ar == X {
		v = X
		goto N
	}
	gk = int32(*(*uint16)(unsafe.Add(a, uint32(ar)+16)))
	gl = 514
	if gk&gl != gl {
		goto ad
	}
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+18)))
	if ml != 1 {
		goto ad
	}
	mm = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	v = mm
N:
	as = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if as == 0 {
		a5 = X
		goto O
	}
	gm = int32(*(*uint16)(unsafe.Add(a, uint32(as)+16)))
	gn = 514
	if gm&gn != gn {
		goto ae
	}
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(as)+18)))
	if mp != 1 {
		goto ae
	}
	mq = *(*int32)(unsafe.Add(a, uint32(as)+8))
	a5 = mq
O:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(C)+16)))
	if ci&36 != 0 {
		goto bE
	}
	if ci&8 != 0 {
		goto bF
	}
	if ci&18 == 0 {
		D = jK
		goto n
	}
	mt = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if mt == 0 {
		D = jK
		goto n
	}
	mu = m.G0
	gp = 16
	at = mu - gp
	m.G0 = at
	*(*int64)(unsafe.Add(a, uint32(at)+8)) = 0
	mv = *(*int32)(unsafe.Add(a, uint32(C)+8))
	mw = *(*int32)(unsafe.Add(a, uint32(C)+12))
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(C)+18)))
	my = Fn20042(m, mv, at+8, mw, mx)
	a = m.M
	rb = *(*int64)(unsafe.Add(a, uint32(at)+8))
	m.G0 = at + gp
	D = rb
n:
	if v == 0 {
		goto u
	}
	cj = base.I32_wrap_i64(D)
	ck = X
bG:
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = 0
	h = ck + v
	b = o + 44
	bI = 0
	aZ = 1
	au = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(au)+uint32(_consts[123]))))
	switch mz {
	case 0:
		goto bH
	case 1:
		goto bI
	case 2, 27:
		F = aZ
		goto o
	case 3:
		goto af
	case 4, 5:
		goto bJ
	case 6:
		goto bK
	case 7:
		goto bL
	case 8:
		goto bM
	case 9:
		goto bN
	case 10:
		goto bO
	case 11:
		goto bP
	case 12:
		goto bQ
	case 13:
		goto bR
	case 14:
		goto bS
	case 15:
		goto bT
	case 16:
		goto bU
	case 17:
		goto bV
	case 18:
		goto bW
	case 19:
		goto bX
	case 20:
		goto bY
	case 21:
		goto bZ
	case 22:
		goto b0
	case 23:
		goto b1
	case 24:
		goto b2
	case 25:
		goto b3
	case 26:
		goto b4
	default:
	case 29:
		goto b5
	case 30:
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 186
g:
	ab = 1
v:
	p = ab
a:
	gW = ck + base.I32_wrap_i64(p)
	gX = *(*int32)(unsafe.Add(a, uint32(o)+44))
	if gX == 22 {
		goto b7
	}
	if gX != 186 {
		ck = gW
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(o)+40)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = 123056
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = 8645452
	Fn19851(m, 11, 9005116, o+32)
	a = m.M
	ni = m.ExcPending
	if ni != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 11
	nj = *(*int32)(unsafe.Add(a, uint32(l0)))
	nk = int32(*(*uint8)(unsafe.Add(a, uint32(nj)+16)))
	if nk&1 == 0 {
		goto u
	}
	Fn19995(m, l0, 8921954, -1, 1, 0)
	a = m.M
	nl = m.ExcPending
	if nl != 0 {
		goto m
	}
u:
	m.G0 = o + 48
	return
ad:
	if gk&1 != 0 {
		v = 0
		goto N
	}
	mn = Fn19870(m, ar, 1)
	a = m.M
	mo = m.ExcPending
	if mo == 0 {
		v = mn
		goto N
	}
m:
	return
ae:
	if gm&1 != 0 {
		a5 = X
		goto O
	}
	mr = Fn19870(m, as, 1)
	a = m.M
	ms = m.ExcPending
	if ms != 0 {
		goto m
	}
	a5 = mr
	goto O
bE:
	ra = *(*int64)(unsafe.Add(a, uint32(C)))
	D = ra
	goto n
bF:
	gj = *(*float64)(unsafe.Add(a, uint32(C)))
	if base.F64_lt(gj, float64(-9.223372036854775e+18)) != 0 {
		goto b8
	}
	if base.F64_gt(gj, float64(9.223372036854775e+18)) != 0 {
		goto b9
	}
	D = base.I64_trunc_sat_f64_s(gj)
	goto n
b8:
	D = int64(-9223372036854775807 - 1)
	goto n
b9:
	D = 9223372036854775807
	goto n
b7:
	bb = gW
	bc = X
ag:
	gY = 0
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = gY
	gZ = bb + v
	cK = gY
ca:
	i = cK + gZ
	c = o + 44
	bO = 0
	a0 = 1
	az = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	nm = int32(*(*uint8)(unsafe.Add(a, uint32(az)+uint32(_consts[123]))))
	switch nm {
	case 0:
		goto cb
	case 1:
		goto cc
	case 2, 27:
		I = a0
		goto p
	case 3:
		goto ah
	case 4, 5:
		goto cd
	case 6:
		goto ce
	case 7:
		goto cf
	case 8:
		goto cg
	case 9:
		goto ch
	case 10:
		goto ci
	case 11:
		goto cj
	case 12:
		goto ck
	case 13:
		goto cl
	case 14:
		goto cm
	case 15:
		goto cn
	case 16:
		goto co
	case 17:
		goto cp
	case 18:
		goto cq
	case 19:
		goto cr
	case 20:
		goto cs
	case 21:
		goto ct
	case 22:
		goto cu
	case 23:
		goto cv
	case 24:
		goto cw
	case 25:
		goto cx
	case 26:
		goto cy
	default:
	case 29:
		goto cz
	case 30:
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
h:
	ae = 1
w:
	q = ae
b:
	da = cK + base.I32_wrap_i64(q)
	hw = *(*int32)(unsafe.Add(a, uint32(o)+44))
	if hw&-2 == 184 {
		cK = da
		goto ca
	}
	if hw != 22 {
		dC = da
		goto ai
	}
	db = da
	bi = 1
cB:
	j = db + gZ
	d = o + 44
	bU = 0
	a1 = 1
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	n5 = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+uint32(_consts[123]))))
	switch n5 {
	case 0:
		goto cC
	case 1:
		goto cD
	case 2, 27:
		L = a1
		goto q
	case 3:
		goto aj
	case 4, 5:
		goto cE
	case 6:
		goto cF
	case 7:
		goto cG
	case 8:
		goto cH
	case 9:
		goto cI
	case 10:
		goto cJ
	case 11:
		goto cK
	case 12:
		goto cL
	case 13:
		goto cM
	case 14:
		goto cN
	case 15:
		goto cO
	case 16:
		goto cP
	case 17:
		goto cQ
	case 18:
		goto cR
	case 19:
		goto cS
	case 20:
		goto cT
	case 21:
		goto cU
	case 22:
		goto cV
	case 23:
		goto cW
	case 24:
		goto cX
	case 25:
		goto cY
	case 26:
		goto cZ
	default:
	case 29:
		goto c0
	case 30:
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
i:
	ah = 1
x:
	r = ah
c:
	dB = db + base.I32_wrap_i64(r)
	h3 = *(*int32)(unsafe.Add(a, uint32(o)+44))
	switch h3 - 22 {
	case 0:
		goto c2
	case 1:
		goto c3
	default:
	}
	if h3 != 186 {
		bo = bi
		goto P
	}
	dC = dB
ai:
	Y = dC + bb
c4:
	h4 = 0
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = h4
	dD = Y + v
	dE = h4
c5:
	k = dE + dD
	e = o + 44
	b0 = 0
	a2 = 1
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	oO = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+uint32(_consts[123]))))
	switch oO {
	case 0:
		goto c6
	case 1:
		goto c7
	case 2, 27:
		P = a2
		goto r
	case 3:
		goto ak
	case 4, 5:
		goto c8
	case 6:
		goto c9
	case 7:
		goto da
	case 8:
		goto db
	case 9:
		goto dc
	case 10:
		goto dd
	case 11:
		goto de
	case 12:
		goto df
	case 13:
		goto dg
	case 14:
		goto dh
	case 15:
		goto di
	case 16:
		goto dj
	case 17:
		goto dk
	case 18:
		goto dl
	case 19:
		goto dm
	case 20:
		goto dn
	case 21:
		goto do
	case 22:
		goto dp
	case 23:
		goto dq
	case 24:
		goto dr
	case 25:
		goto ds
	case 26:
		goto dt
	default:
	case 29:
		goto du
	case 30:
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
j:
	ak = 1
y:
	s = ak
d:
	d4 = dE + base.I32_wrap_i64(s)
	d5 = *(*int32)(unsafe.Add(a, uint32(o)+44))
	if d5&-2 == 184 {
		dE = d4
		goto c5
	}
	if d5 == 22 {
		goto dw
	}
	ja = d4
	bB = d5
dx:
	switch bB - 23 {
	case 0, 2:
		goto dy
	case 1:
		goto al
	default:
	}
	if bB != 186 {
		goto al
	}
dz:
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = 123234
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 8645452
	Fn19851(m, 11, 9005116, o+16)
	a = m.M
	qg = m.ExcPending
	if qg != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 11
	qh = *(*int32)(unsafe.Add(a, uint32(l0)))
	qi = int32(*(*uint8)(unsafe.Add(a, uint32(qh)+16)))
	if qi&1 == 0 {
		goto u
	}
	Fn19995(m, l0, 8921954, -1, 1, 0)
	a = m.M
	qj = m.ExcPending
	if qj != 0 {
		goto m
	}
	goto u
z:
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(ay&255)+uint32(_consts[124]))))
	if nf&70 == 0 {
		ab = G
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 186
	cJ = base.I32_wrap_i64(G) + h + 1
	j9 = G
dA:
	ka = j9 + 1
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(cJ))))
	nh = int32(*(*uint8)(unsafe.Add(a, uint32(ng)+uint32(_consts[124]))))
	if nh&70 != 0 {
		cJ = cJ + 1
		j9 = ka
		goto dA
	}
	ab = ka
	goto v
Q:
	a9 = 0
	bN = bI
	ba = gy
	av = gx
dB:
	if uint32((ba-58)&255) <= 245 {
		goto dC
	}
	gO = av
dD:
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(a9+(h+1)))))
	a9 = a9 + 1
	bN = bN + 1
	ba = nd
	av = gO
	goto dB
o:
	cA = h + base.I32_wrap_i64(F)
	j6 = F - 1
dE:
	j7 = j6 + 1
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(cA))))
	nc = int32(*(*uint8)(unsafe.Add(a, uint32(nb)+uint32(_consts[124]))))
	if nc&70 != 0 {
		cA = cA + 1
		j6 = j7
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 60
	p = j7
	goto a
am:
	*(*int32)(unsafe.Add(a, uint32(b))) = 110
	goto g
b5:
	*(*int32)(unsafe.Add(a, uint32(b))) = 186
	p = 0
	goto a
b6:
	m9 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if m9 != 187 {
		F = aZ
		goto o
	}
	na = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if na != 191 {
		F = aZ
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 184
	p = 3
	goto a
bH:
	m7 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if m7 != 39 {
		F = aZ
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 155
	gK = h + 1
	j2 = 1
dF:
	bM = j2 + 1
	cx = gK + 1
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(cx))))
	m8 = int32(*(*uint8)(unsafe.Add(a, uint32(gL)+uint32(_consts[124]))))
	if m8&8 != 0 {
		gK = cx
		j2 = bM
		goto dF
	}
	if gL == 39 {
		goto dG
	}
dH:
	*(*int32)(unsafe.Add(a, uint32(b))) = 186
	cy = cx
	e6 = bM
dI:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(cy))))
	if cz == 0 {
		goto an
	}
	if cz == 39 {
		goto an
	}
	cy = cy + 1
	e6 = e6 + 1
	goto dI
bI:
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(mW)+uint32(_consts[123]))))
	if 2 < uint32(mX) {
		F = aZ
		goto o
	}
	ct = h + 2
	jZ = 1
dJ:
	w = jZ + 1
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(ct))))
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(gE)+uint32(_consts[123]))))
	if uint32(mY) < 3 {
		ct = ct + 1
		jZ = w
		goto dJ
	}
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(gE)+uint32(_consts[124]))))
	if mZ&70 != 0 {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 60
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(h+base.I32_wrap_i64(w)-1))))
	rc = int64(*(*uint8)(unsafe.Add(a, uint32(m0)+uint32(_consts[108]))))
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	rd = int64(*(*uint8)(unsafe.Add(a, uint32(gF)+uint32(_consts[108]))))
	re = base.I64_rem_s(w^(rc*3^rd<<2), int64(127))
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(re))+uint32(_consts[125]))))
	if gG != 0 {
		goto dL
	}
ao:
	p = w
	goto a
bJ:
	*(*int32)(unsafe.Add(a, uint32(b))) = 157
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if gA == 0 {
		goto dM
	}
	gB = gA
	E = 1
	Z = bI
dN:
	cr = gB & 255
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(cr)+uint32(_consts[124]))))
	if mT&70 != 0 {
		goto dO
	}
	if cr != 40 {
		goto ap
	}
	if Z <= 0 {
		goto ap
	}
	cs = h + base.I32_wrap_i64(E) + 1
	e2 = E + 1
dP:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(cs))))
	if a7 == 0 {
		goto dQ
	}
	jV = e2 + 1
	if a7 != 41 {
		goto dR
	}
dS:
	if a7 == 41 {
		ab = jV
		goto v
	}
dQ:
	*(*int32)(unsafe.Add(a, uint32(b))) = 186
	p = e2
	goto a
bK:
	*(*int32)(unsafe.Add(a, uint32(b))) = 157
	cq = h + 1
	jT = bI
dT:
	jU = jT + 1
	mS = int32(*(*uint8)(unsafe.Add(a, uint32(cq))))
	if 246 <= uint32((mS-58)&255) {
		cq = cq + 1
		jT = jU
		goto dT
	}
	ab = jU
	goto v
dU:
	cp = h + 1
	e1 = 1
dV:
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	if gz == 0 {
		goto dW
	}
	jS = e1 + 1
	if gz != 93 {
		cp = cp + 1
		e1 = jS
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 60
	p = jS
	goto a
af:
	gx = 156
	*(*int32)(unsafe.Add(a, uint32(b))) = gx
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if gy != 48 {
		goto Q
	}
	mO = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if mO|32 != 120 {
		goto Q
	}
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(mP)+uint32(_consts[124]))))
	if mQ&8 == 0 {
		goto Q
	}
	cn = h + 3
	e0 = 3
dX:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(co)+uint32(_consts[124]))))
	if mR&8 == 0 {
		goto dY
	}
dZ:
	cn = cn + 1
	e0 = e0 + 1
	goto dX
b4:
	mN = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if 245 < uint32((mN-58)&255) {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 142
	goto g
d0:
	if au == 39 {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 60
	p = bK
	goto a
aq:
	*(*int32)(unsafe.Add(a, uint32(b))) = 186
	p = jR
	goto a
d2:
	eY = 1
	gv = gq
d3:
	if au == gv&255 {
		goto d4
	}
	jQ = eY
d5:
	eZ = jQ + 1
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(h+base.I32_wrap_i64(eZ)))))
	if gw != 0 {
		eY = eZ
		gv = gw
		goto d3
	}
	jR = eZ
	goto aq
b3:
	*(*int32)(unsafe.Add(a, uint32(b))) = 115
	goto g
b2:
	*(*int32)(unsafe.Add(a, uint32(b))) = 103
	goto g
b1:
	*(*int32)(unsafe.Add(a, uint32(b))) = 25
	goto g
bO:
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if mL != 124 {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 112
	p = 2
	goto a
bT:
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if mK != 61 {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 53
	p = 2
	goto a
bR:
	mJ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	switch mJ - 61 {
	case 0:
		goto d8
	case 1:
		goto d9
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 55
	goto g
bQ:
	mI = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	switch mI - 60 {
	case 0:
		goto ea
	case 1:
		goto eb
	case 2:
		goto ec
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 57
	goto g
bS:
	*(*int32)(unsafe.Add(a, uint32(b))) = 54
	mH = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if mH == 61 {
		goto ed
	}
	jP = 1
ee:
	p = jP
	goto a
b0:
	*(*int32)(unsafe.Add(a, uint32(b))) = 111
	goto g
bU:
	mF = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if mF != 42 {
		goto am
	}
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if gs == 0 {
		goto am
	}
	a6 = h + 3
	bJ = 3
	gt = gs
ef:
	if gt&255 == 42 {
		goto eg
	}
eh:
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if gu == 0 {
		jO = bJ
		goto ar
	}
	a6 = a6 + 1
	bJ = bJ + 1
	gt = gu
	goto ef
bZ:
	*(*int32)(unsafe.Add(a, uint32(b))) = 109
	goto g
bY:
	*(*int32)(unsafe.Add(a, uint32(b))) = 107
	goto g
bX:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	goto g
bW:
	*(*int32)(unsafe.Add(a, uint32(b))) = 23
	goto g
bV:
	*(*int32)(unsafe.Add(a, uint32(b))) = 22
	goto g
bP:
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	switch mC - 45 {
	case 0:
		goto ei
	default:
	case 17:
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 108
	goto g
bL:
	cl = h + 1
	jL = bI
ek:
	jM = jL + 1
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	gr = 1
	mB = int32(*(*uint8)(unsafe.Add(a, uint32(mA)+uint32(_consts[124]))))
	if mB&gr != 0 {
		cl = cl + gr
		jL = jM
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 184
	p = jM
	goto a
bM:
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if gq != 0 {
		goto d2
	}
	jR = 1
	goto aq
bN:
	if au != 93 {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 60
	p = 1
	goto a
ej:
	*(*int32)(unsafe.Add(a, uint32(b))) = 113
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if mE == 62 {
		goto el
	}
	jN = 2
em:
	p = jN
	goto a
ei:
	cm = h + 2
	eX = 2
en:
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(cm))))
	switch mD {
	case 0, 10:
		goto eo
	default:
	}
	cm = cm + 1
	eX = eX + 1
	goto en
eo:
	*(*int32)(unsafe.Add(a, uint32(b))) = 185
	p = eX
	goto a
el:
	jN = 3
	goto em
ar:
	*(*int32)(unsafe.Add(a, uint32(b))) = 185
	p = jO
	goto a
ep:
	jO = bJ + 1
	goto ar
eg:
	mG = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if mG == 47 {
		goto ep
	}
	goto eh
ed:
	jP = 2
	goto ee
ea:
	*(*int32)(unsafe.Add(a, uint32(b))) = 105
	p = 2
	goto a
ec:
	*(*int32)(unsafe.Add(a, uint32(b))) = 53
	p = 2
	goto a
eb:
	*(*int32)(unsafe.Add(a, uint32(b))) = 56
	p = 2
	goto a
d9:
	*(*int32)(unsafe.Add(a, uint32(b))) = 106
	p = 2
	goto a
d8:
	*(*int32)(unsafe.Add(a, uint32(b))) = 58
	p = 2
	goto a
d7:
	*(*int32)(unsafe.Add(a, uint32(b))) = 186
	goto g
d6:
	*(*int32)(unsafe.Add(a, uint32(b))) = 104
	goto g
d4:
	bK = eY + 1
	mM = int32(*(*uint8)(unsafe.Add(a, uint32(h+base.I32_wrap_i64(bK)))))
	if mM != au {
		goto d0
	}
	jQ = bK
	goto d5
d1:
	*(*int32)(unsafe.Add(a, uint32(b))) = 118
	p = bK
	goto a
dY:
	if co != 95 {
		G = e0
		ay = co
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 183
	goto dZ
dW:
	*(*int32)(unsafe.Add(a, uint32(b))) = 186
	p = e1
	goto a
as:
	*(*int32)(unsafe.Add(a, uint32(b))) = 186
	p = jY
	goto a
dM:
	jY = 1
	goto as
eq:
	if e5 != 0 {
		ab = bL
		goto v
	}
	jY = bL
	goto as
R:
	goto eq
at:
	e4 = jX + 1
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(h+base.I32_wrap_i64(e4)))))
	if gD != 0 {
		gB = gD
		E = e4
		Z = e3
		goto dN
	}
	bL = e4
	e5 = e3
	goto R
dO:
	jX = E
	e3 = Z + 1
	goto at
ap:
	if cr != 58 {
		bL = E
		e5 = Z
		goto R
	}
	jW = E + 1
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(h+base.I32_wrap_i64(jW)))))
	if mV != 58 {
		bL = E
		e5 = Z
		goto R
	}
	jX = jW
	e3 = Z
	goto at
dR:
	gC = 1
	mU = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+uint32(_consts[124]))))
	if mU&gC == 0 {
		cs = cs + gC
		e2 = jV
		goto dP
	}
	goto dS
dK:
	F = w + 1
	goto o
au:
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+uint32(_consts[126]))))
	*(*int32)(unsafe.Add(a, uint32(b))) = m6
	goto ao
dL:
	gH = gG
er:
	a8 = gH & 255
	rf = int64(*(*uint8)(unsafe.Add(a, uint32(a8)+uint32(_consts[127]))))
	if w != rf {
		goto H
	}
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(a8<<1)+uint32(_consts[128]))))
	m1 = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+uint32(_consts[129]))))
	if gF&223 != m1 {
		goto H
	}
	m2 = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+uint32(_consts[130]))))
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if m2 != m3&223 {
		goto H
	}
	if w < 3 {
		goto au
	}
	j0 = w - 2
	cv = h + 2
	cw = cu + 23762786
es:
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(cw))))
	m5 = int32(*(*uint8)(unsafe.Add(a, uint32(cv))))
	if m4 != m5&223 {
		goto H
	}
	gI = 1
	j1 = j0 - 1
	if j1 != 0 {
		j0 = j1
		cv = cv + gI
		cw = cw + gI
		goto es
	}
	goto au
H:
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+uint32(_consts[131]))))
	if gJ != 0 {
		gH = gJ
		goto er
	}
	goto ao
av:
	p = j5 + j4
	goto a
dG:
	j3 = 1
	if bM&j3 == 0 {
		j4 = bM
		j5 = j3
		goto av
	}
	goto dH
et:
	j4 = e6
	j5 = base.I64_extend_i32_u(base.B2i32(cz != 0))
	goto av
an:
	goto et
aw:
	if (ax|32)&255 != 101 {
		G = aa
		ay = ax
		goto z
	}
	gU = h + gS
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(gU+1))))
	if uint32((gV-58)&255) <= 245 {
		goto eu
	}
ev:
	if gT == 156 {
		goto ew
	}
ex:
	cH = base.I32_wrap_i64(aa) + h + 2
	fa = aa + 2
ey:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(cH))))
	if uint32((cI-58)&255) <= 245 {
		goto ez
	}
eA:
	cH = cH + 1
	fa = fa + 1
	goto ey
ax:
	aw = gP
	e8 = bN
	cD = 154
	cE = av
	cB = aw
	e7 = e8
	cC = cD
	gQ = cE
ay:
	if cB == 0 {
		goto eB
	}
	cF = base.I32_wrap_i64(e7)
	j8 = e7
eC:
	gR = cF + 1
	e9 = j8 + 1
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(cF+(h+1)))))
	if 245 < uint32((cG-58)&255) {
		cF = gR
		j8 = e9
		goto eC
	}
	if cG&255 != 95 {
		gS = gR
		aa = e9
		ax = cG
		gT = gQ
		goto aw
	}
	aw = 0
	e8 = e9
	cD = 183
	cB = aw
	e7 = e8
	cC = cD
	goto ay
eD:
	gP = 1
	goto ax
dC:
	gM = ba & 255
	if gM == 95 {
		gN = 183
		*(*int32)(unsafe.Add(a, uint32(b))) = gN
		gO = gN
		goto dD
	}
	if gM != 46 {
		gS = a9
		aa = bN
		ax = ba
		gT = av
		goto aw
	}
	if av != 156 {
		goto eD
	}
	gP = 0
	goto ax
eB:
	*(*int32)(unsafe.Add(a, uint32(b))) = cC
	aw = 1
	cE = cC
	cB = aw
	gQ = cE
	goto ay
eu:
	switch gV - 43 {
	case 0, 2:
	default:
		G = aa
		ay = ax
		goto z
	}
	ne = int32(*(*uint8)(unsafe.Add(a, uint32(gU+2))))
	if uint32((ne-58)&255) < 246 {
		G = aa
		ay = ax
		goto z
	}
	goto ev
ew:
	*(*int32)(unsafe.Add(a, uint32(b))) = 154
	goto ex
ez:
	if cI&255 == 95 {
		*(*int32)(unsafe.Add(a, uint32(b))) = 183
		goto eA
	}
	G = fa
	ay = cI
	goto z
eE:
	qk = m.G0
	aT = qk - 16
	m.G0 = aT
	bC = 0
eF:
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = 0
	n = bC + dD
	g = aT + 12
	cc = 0
	a4 = 1
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	ql = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+uint32(_consts[123]))))
	switch ql {
	case 0:
		goto eG
	case 1:
		goto eH
	case 2, 27:
		V = a4
		goto s
	case 3:
		goto az
	case 4, 5:
		goto eI
	case 6:
		goto eJ
	case 7:
		goto eK
	case 8:
		goto eL
	case 9:
		goto eM
	case 10:
		goto eN
	case 11:
		goto eO
	case 12:
		goto eP
	case 13:
		goto eQ
	case 14:
		goto eR
	case 15:
		goto eS
	case 16:
		goto eT
	case 17:
		goto eU
	case 18:
		goto eV
	case 19:
		goto eW
	case 20:
		goto eX
	case 21:
		goto eY
	case 22:
		goto eZ
	case 23:
		goto e0
	case 24:
		goto e1
	case 25:
		goto e2
	case 26:
		goto e3
	default:
	case 29:
		goto e4
	case 30:
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 186
k:
	aq = 1
A:
	u = aq
e:
	q4 = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	if 4294967293 < uint32(q4-186) {
		bC = bC + base.I32_wrap_i64(u)
		goto eF
	}
	m.G0 = aT + 16
	q5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)+20))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = v
	jI = bC + Y
	*(*int32)(unsafe.Add(a, uint32(o))) = jI
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = jI + v
	if cj < 0 {
		goto e6
	}
	jJ = 8559246
e7:
	q7 = Fn20047(m, q6, jJ, o)
	a = m.M
	q8 = m.ExcPending
	if q8 != 0 {
		goto m
	}
	Fn19995(m, l0, q7, -1, 1, 14031)
	a = m.M
	q9 = m.ExcPending
	if q9 != 0 {
		goto m
	}
	goto u
B:
	n2 = int32(*(*uint8)(unsafe.Add(a, uint32(aD&255)+uint32(_consts[124]))))
	if n2&70 == 0 {
		ae = J
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	c9 = base.I32_wrap_i64(J) + i + 1
	kz = J
e8:
	kA = kz + 1
	n3 = int32(*(*uint8)(unsafe.Add(a, uint32(c9))))
	n4 = int32(*(*uint8)(unsafe.Add(a, uint32(n3)+uint32(_consts[124]))))
	if n4&70 != 0 {
		c9 = c9 + 1
		kz = kA
		goto e8
	}
	ae = kA
	goto w
S:
	bg = 0
	bT = bO
	bh = g8
	aA = g7
e9:
	if uint32((bh-58)&255) <= 245 {
		goto fa
	}
	ho = aA
fb:
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(bg+(i+1)))))
	bg = bg + 1
	bT = bT + 1
	bh = n0
	aA = ho
	goto e9
p:
	c0 = i + base.I32_wrap_i64(I)
	kw = I - 1
fc:
	kx = kw + 1
	nY = int32(*(*uint8)(unsafe.Add(a, uint32(c0))))
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(nY)+uint32(_consts[124]))))
	if nZ&70 != 0 {
		c0 = c0 + 1
		kw = kx
		goto fc
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	q = kx
	goto b
aA:
	*(*int32)(unsafe.Add(a, uint32(c))) = 110
	goto h
cz:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	q = 0
	goto b
cA:
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if nW != 187 {
		I = a0
		goto p
	}
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if nX != 191 {
		I = a0
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 184
	q = 3
	goto b
cb:
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if nU != 39 {
		I = a0
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 155
	hk = i + 1
	ks = 1
fd:
	bS = ks + 1
	cX = hk + 1
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(cX))))
	nV = int32(*(*uint8)(unsafe.Add(a, uint32(hl)+uint32(_consts[124]))))
	if nV&8 != 0 {
		hk = cX
		ks = bS
		goto fd
	}
	if hl == 39 {
		goto fe
	}
ff:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	cY = cX
	fk = bS
fg:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(cY))))
	if cZ == 0 {
		goto aB
	}
	if cZ == 39 {
		goto aB
	}
	cY = cY + 1
	fk = fk + 1
	goto fg
cc:
	nJ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	nK = int32(*(*uint8)(unsafe.Add(a, uint32(nJ)+uint32(_consts[123]))))
	if 2 < uint32(nK) {
		I = a0
		goto p
	}
	cT = i + 2
	kp = 1
fh:
	x = kp + 1
	he = int32(*(*uint8)(unsafe.Add(a, uint32(cT))))
	nL = int32(*(*uint8)(unsafe.Add(a, uint32(he)+uint32(_consts[123]))))
	if uint32(nL) < 3 {
		cT = cT + 1
		kp = x
		goto fh
	}
	nM = int32(*(*uint8)(unsafe.Add(a, uint32(he)+uint32(_consts[124]))))
	if nM&70 != 0 {
		goto fi
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	nN = int32(*(*uint8)(unsafe.Add(a, uint32(i+base.I32_wrap_i64(x)-1))))
	rg = int64(*(*uint8)(unsafe.Add(a, uint32(nN)+uint32(_consts[108]))))
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	rh = int64(*(*uint8)(unsafe.Add(a, uint32(hf)+uint32(_consts[108]))))
	ri = base.I64_rem_s(x^(rg*3^rh<<2), int64(127))
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(ri))+uint32(_consts[125]))))
	if hg != 0 {
		goto fj
	}
aC:
	q = x
	goto b
cd:
	*(*int32)(unsafe.Add(a, uint32(c))) = 157
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if ha == 0 {
		goto fk
	}
	hb = ha
	H = 1
	ac = bO
fl:
	cR = hb & 255
	nG = int32(*(*uint8)(unsafe.Add(a, uint32(cR)+uint32(_consts[124]))))
	if nG&70 != 0 {
		goto fm
	}
	if cR != 40 {
		goto aD
	}
	if ac <= 0 {
		goto aD
	}
	cS = i + base.I32_wrap_i64(H) + 1
	fg = H + 1
fn:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	if be == 0 {
		goto fo
	}
	kl = fg + 1
	if be != 41 {
		goto fp
	}
fq:
	if be == 41 {
		ae = kl
		goto w
	}
fo:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	q = fg
	goto b
ce:
	*(*int32)(unsafe.Add(a, uint32(c))) = 157
	cQ = i + 1
	kj = bO
fr:
	kk = kj + 1
	nF = int32(*(*uint8)(unsafe.Add(a, uint32(cQ))))
	if 246 <= uint32((nF-58)&255) {
		cQ = cQ + 1
		kj = kk
		goto fr
	}
	ae = kk
	goto w
fs:
	cP = i + 1
	ff = 1
ft:
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(cP))))
	if g9 == 0 {
		goto fu
	}
	ki = ff + 1
	if g9 != 93 {
		cP = cP + 1
		ff = ki
		goto ft
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	q = ki
	goto b
ah:
	g7 = 156
	*(*int32)(unsafe.Add(a, uint32(c))) = g7
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if g8 != 48 {
		goto S
	}
	nB = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if nB|32 != 120 {
		goto S
	}
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(nC)+uint32(_consts[124]))))
	if nD&8 == 0 {
		goto S
	}
	cN = i + 3
	fe = 3
fv:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(cN))))
	nE = int32(*(*uint8)(unsafe.Add(a, uint32(cO)+uint32(_consts[124]))))
	if nE&8 == 0 {
		goto fw
	}
fx:
	cN = cN + 1
	fe = fe + 1
	goto fv
cy:
	nA = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if 245 < uint32((nA-58)&255) {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 142
	goto h
fy:
	if az == 39 {
		goto fz
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	q = bQ
	goto b
aE:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	q = kh
	goto b
fA:
	fc = 1
	g5 = g0
fB:
	if az == g5&255 {
		goto fC
	}
	kg = fc
fD:
	fd = kg + 1
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(i+base.I32_wrap_i64(fd)))))
	if g6 != 0 {
		fc = fd
		g5 = g6
		goto fB
	}
	kh = fd
	goto aE
cx:
	*(*int32)(unsafe.Add(a, uint32(c))) = 115
	goto h
cw:
	*(*int32)(unsafe.Add(a, uint32(c))) = 103
	goto h
cv:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25
	goto h
ci:
	ny = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if ny != 124 {
		goto fE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 112
	q = 2
	goto b
cn:
	nx = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if nx != 61 {
		goto fF
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 53
	q = 2
	goto b
cl:
	nw = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	switch nw - 61 {
	case 0:
		goto fG
	case 1:
		goto fH
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 55
	goto h
ck:
	nv = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	switch nv - 60 {
	case 0:
		goto fI
	case 1:
		goto fJ
	case 2:
		goto fK
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 57
	goto h
cm:
	*(*int32)(unsafe.Add(a, uint32(c))) = 54
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if nu == 61 {
		goto fL
	}
	kf = 1
fM:
	q = kf
	goto b
cu:
	*(*int32)(unsafe.Add(a, uint32(c))) = 111
	goto h
co:
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if ns != 42 {
		goto aA
	}
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if g2 == 0 {
		goto aA
	}
	bd = i + 3
	bP = 3
	g3 = g2
fN:
	if g3&255 == 42 {
		goto fO
	}
fP:
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if g4 == 0 {
		ke = bP
		goto aF
	}
	bd = bd + 1
	bP = bP + 1
	g3 = g4
	goto fN
ct:
	*(*int32)(unsafe.Add(a, uint32(c))) = 109
	goto h
cs:
	*(*int32)(unsafe.Add(a, uint32(c))) = 107
	goto h
cr:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	goto h
cq:
	*(*int32)(unsafe.Add(a, uint32(c))) = 23
	goto h
cp:
	*(*int32)(unsafe.Add(a, uint32(c))) = 22
	goto h
cj:
	np = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	switch np - 45 {
	case 0:
		goto fQ
	default:
	case 17:
		goto fR
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 108
	goto h
cf:
	cL = i + 1
	kb = bO
fS:
	kc = kb + 1
	nn = int32(*(*uint8)(unsafe.Add(a, uint32(cL))))
	g1 = 1
	no = int32(*(*uint8)(unsafe.Add(a, uint32(nn)+uint32(_consts[124]))))
	if no&g1 != 0 {
		cL = cL + g1
		kb = kc
		goto fS
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 184
	q = kc
	goto b
cg:
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if g0 != 0 {
		goto fA
	}
	kh = 1
	goto aE
ch:
	if az != 93 {
		goto fs
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	q = 1
	goto b
fR:
	*(*int32)(unsafe.Add(a, uint32(c))) = 113
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if nr == 62 {
		goto fT
	}
	kd = 2
fU:
	q = kd
	goto b
fQ:
	cM = i + 2
	fb = 2
fV:
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(cM))))
	switch nq {
	case 0, 10:
		goto fW
	default:
	}
	cM = cM + 1
	fb = fb + 1
	goto fV
fW:
	*(*int32)(unsafe.Add(a, uint32(c))) = 185
	q = fb
	goto b
fT:
	kd = 3
	goto fU
aF:
	*(*int32)(unsafe.Add(a, uint32(c))) = 185
	q = ke
	goto b
fX:
	ke = bP + 1
	goto aF
fO:
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if nt == 47 {
		goto fX
	}
	goto fP
fL:
	kf = 2
	goto fM
fI:
	*(*int32)(unsafe.Add(a, uint32(c))) = 105
	q = 2
	goto b
fK:
	*(*int32)(unsafe.Add(a, uint32(c))) = 53
	q = 2
	goto b
fJ:
	*(*int32)(unsafe.Add(a, uint32(c))) = 56
	q = 2
	goto b
fH:
	*(*int32)(unsafe.Add(a, uint32(c))) = 106
	q = 2
	goto b
fG:
	*(*int32)(unsafe.Add(a, uint32(c))) = 58
	q = 2
	goto b
fF:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	goto h
fE:
	*(*int32)(unsafe.Add(a, uint32(c))) = 104
	goto h
fC:
	bQ = fc + 1
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(i+base.I32_wrap_i64(bQ)))))
	if nz != az {
		goto fy
	}
	kg = bQ
	goto fD
fz:
	*(*int32)(unsafe.Add(a, uint32(c))) = 118
	q = bQ
	goto b
fw:
	if cO != 95 {
		J = fe
		aD = cO
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 183
	goto fx
fu:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	q = ff
	goto b
aG:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	q = ko
	goto b
fk:
	ko = 1
	goto aG
fY:
	if fj != 0 {
		ae = bR
		goto w
	}
	ko = bR
	goto aG
T:
	goto fY
aH:
	fi = kn + 1
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(i+base.I32_wrap_i64(fi)))))
	if hd != 0 {
		hb = hd
		H = fi
		ac = fh
		goto fl
	}
	bR = fi
	fj = fh
	goto T
fm:
	kn = H
	fh = ac + 1
	goto aH
aD:
	if cR != 58 {
		bR = H
		fj = ac
		goto T
	}
	km = H + 1
	nI = int32(*(*uint8)(unsafe.Add(a, uint32(i+base.I32_wrap_i64(km)))))
	if nI != 58 {
		bR = H
		fj = ac
		goto T
	}
	kn = km
	fh = ac
	goto aH
fp:
	hc = 1
	nH = int32(*(*uint8)(unsafe.Add(a, uint32(be)+uint32(_consts[124]))))
	if nH&hc == 0 {
		cS = cS + hc
		fg = kl
		goto fn
	}
	goto fq
fi:
	I = x + 1
	goto p
aI:
	nT = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+uint32(_consts[126]))))
	*(*int32)(unsafe.Add(a, uint32(c))) = nT
	goto aC
fj:
	hh = hg
fZ:
	bf = hh & 255
	rj = int64(*(*uint8)(unsafe.Add(a, uint32(bf)+uint32(_consts[127]))))
	if x != rj {
		goto I
	}
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(bf<<1)+uint32(_consts[128]))))
	nO = int32(*(*uint8)(unsafe.Add(a, uint32(cU)+uint32(_consts[129]))))
	if hf&223 != nO {
		goto I
	}
	nP = int32(*(*uint8)(unsafe.Add(a, uint32(cU)+uint32(_consts[130]))))
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if nP != nQ&223 {
		goto I
	}
	if x < 3 {
		goto aI
	}
	kq = x - 2
	cV = i + 2
	cW = cU + 23762786
f0:
	nR = int32(*(*uint8)(unsafe.Add(a, uint32(cW))))
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(cV))))
	if nR != nS&223 {
		goto I
	}
	hi = 1
	kr = kq - 1
	if kr != 0 {
		kq = kr
		cV = cV + hi
		cW = cW + hi
		goto f0
	}
	goto aI
I:
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+uint32(_consts[131]))))
	if hj != 0 {
		hh = hj
		goto fZ
	}
	goto aC
aJ:
	q = kv + ku
	goto b
fe:
	kt = 1
	if bS&kt == 0 {
		ku = bS
		kv = kt
		goto aJ
	}
	goto ff
f1:
	ku = fk
	kv = base.I64_extend_i32_u(base.B2i32(cZ != 0))
	goto aJ
aB:
	goto f1
aK:
	if (aC|32)&255 != 101 {
		J = ad
		aD = aC
		goto B
	}
	hu = i + hs
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(hu+1))))
	if uint32((hv-58)&255) <= 245 {
		goto f2
	}
f3:
	if ht == 156 {
		goto f4
	}
f5:
	c7 = base.I32_wrap_i64(ad) + i + 2
	fo = ad + 2
f6:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(c7))))
	if uint32((c8-58)&255) <= 245 {
		goto f7
	}
f8:
	c7 = c7 + 1
	fo = fo + 1
	goto f6
aL:
	aB = hp
	fm = bT
	c3 = 154
	c4 = aA
	c1 = aB
	fl = fm
	c2 = c3
	hq = c4
aM:
	if c1 == 0 {
		goto f9
	}
	c5 = base.I32_wrap_i64(fl)
	ky = fl
ga:
	hr = c5 + 1
	fn = ky + 1
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(c5+(i+1)))))
	if 245 < uint32((c6-58)&255) {
		c5 = hr
		ky = fn
		goto ga
	}
	if c6&255 != 95 {
		hs = hr
		ad = fn
		aC = c6
		ht = hq
		goto aK
	}
	aB = 0
	fm = fn
	c3 = 183
	c1 = aB
	fl = fm
	c2 = c3
	goto aM
gb:
	hp = 1
	goto aL
fa:
	hm = bh & 255
	if hm == 95 {
		hn = 183
		*(*int32)(unsafe.Add(a, uint32(c))) = hn
		ho = hn
		goto fb
	}
	if hm != 46 {
		hs = bg
		ad = bT
		aC = bh
		ht = aA
		goto aK
	}
	if aA != 156 {
		goto gb
	}
	hp = 0
	goto aL
f9:
	*(*int32)(unsafe.Add(a, uint32(c))) = c2
	aB = 1
	c4 = c2
	c1 = aB
	hq = c4
	goto aM
f2:
	switch hv - 43 {
	case 0, 2:
	default:
		J = ad
		aD = aC
		goto B
	}
	n1 = int32(*(*uint8)(unsafe.Add(a, uint32(hu+2))))
	if uint32((n1-58)&255) < 246 {
		J = ad
		aD = aC
		goto B
	}
	goto f3
f4:
	*(*int32)(unsafe.Add(a, uint32(c))) = 154
	goto f5
f7:
	if c8&255 == 95 {
		*(*int32)(unsafe.Add(a, uint32(c))) = 183
		goto f8
	}
	J = fo
	aD = c8
	goto B
gc:
	dC = dB
	goto ai
C:
	oL = int32(*(*uint8)(unsafe.Add(a, uint32(aI&255)+uint32(_consts[124]))))
	if oL&70 == 0 {
		ah = N
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	dA = base.I32_wrap_i64(N) + j + 1
	kZ = N
gd:
	k0 = kZ + 1
	oM = int32(*(*uint8)(unsafe.Add(a, uint32(dA))))
	oN = int32(*(*uint8)(unsafe.Add(a, uint32(oM)+uint32(_consts[124]))))
	if oN&70 != 0 {
		dA = dA + 1
		kZ = k0
		goto gd
	}
	ah = k0
	goto x
U:
	bm = 0
	bZ = bU
	bn = hF
	aF = hE
ge:
	if uint32((bn-58)&255) <= 245 {
		goto gf
	}
	hV = aF
gg:
	oJ = int32(*(*uint8)(unsafe.Add(a, uint32(bm+(j+1)))))
	bm = bm + 1
	bZ = bZ + 1
	bn = oJ
	aF = hV
	goto ge
q:
	dr = j + base.I32_wrap_i64(L)
	kW = L - 1
gh:
	kX = kW + 1
	oH = int32(*(*uint8)(unsafe.Add(a, uint32(dr))))
	oI = int32(*(*uint8)(unsafe.Add(a, uint32(oH)+uint32(_consts[124]))))
	if oI&70 != 0 {
		dr = dr + 1
		kW = kX
		goto gh
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 60
	r = kX
	goto c
aN:
	*(*int32)(unsafe.Add(a, uint32(d))) = 110
	goto i
c0:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	r = 0
	goto c
c1:
	oF = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if oF != 187 {
		L = a1
		goto q
	}
	oG = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if oG != 191 {
		L = a1
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 184
	r = 3
	goto c
cC:
	oD = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if oD != 39 {
		L = a1
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 155
	hR = j + 1
	kS = 1
gi:
	bY = kS + 1
	do = hR + 1
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(do))))
	oE = int32(*(*uint8)(unsafe.Add(a, uint32(hS)+uint32(_consts[124]))))
	if oE&8 != 0 {
		hR = do
		kS = bY
		goto gi
	}
	if hS == 39 {
		goto gj
	}
gk:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	dp = do
	fy = bY
gl:
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(dp))))
	if dq == 0 {
		goto aO
	}
	if dq == 39 {
		goto aO
	}
	dp = dp + 1
	fy = fy + 1
	goto gl
cD:
	os = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	ot = int32(*(*uint8)(unsafe.Add(a, uint32(os)+uint32(_consts[123]))))
	if 2 < uint32(ot) {
		L = a1
		goto q
	}
	dk = j + 2
	kP = 1
gm:
	y = kP + 1
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(dk))))
	ou = int32(*(*uint8)(unsafe.Add(a, uint32(hL)+uint32(_consts[123]))))
	if uint32(ou) < 3 {
		dk = dk + 1
		kP = y
		goto gm
	}
	ov = int32(*(*uint8)(unsafe.Add(a, uint32(hL)+uint32(_consts[124]))))
	if ov&70 != 0 {
		goto gn
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 60
	ow = int32(*(*uint8)(unsafe.Add(a, uint32(j+base.I32_wrap_i64(y)-1))))
	rk = int64(*(*uint8)(unsafe.Add(a, uint32(ow)+uint32(_consts[108]))))
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	rl = int64(*(*uint8)(unsafe.Add(a, uint32(hM)+uint32(_consts[108]))))
	rm = base.I64_rem_s(y^(rk*3^rl<<2), int64(127))
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(rm))+uint32(_consts[125]))))
	if hN != 0 {
		goto gp
	}
aP:
	r = y
	goto c
cE:
	*(*int32)(unsafe.Add(a, uint32(d))) = 157
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if hH == 0 {
		goto gq
	}
	hI = hH
	K = 1
	af = bU
gr:
	di = hI & 255
	op = int32(*(*uint8)(unsafe.Add(a, uint32(di)+uint32(_consts[124]))))
	if op&70 != 0 {
		goto gs
	}
	if di != 40 {
		goto aQ
	}
	if af <= 0 {
		goto aQ
	}
	dj = j + base.I32_wrap_i64(K) + 1
	fu = K + 1
gt:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(dj))))
	if bk == 0 {
		goto gu
	}
	kL = fu + 1
	if bk != 41 {
		goto gv
	}
gw:
	if bk == 41 {
		ah = kL
		goto x
	}
gu:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	r = fu
	goto c
cF:
	*(*int32)(unsafe.Add(a, uint32(d))) = 157
	dh = j + 1
	kJ = bU
gx:
	kK = kJ + 1
	oo = int32(*(*uint8)(unsafe.Add(a, uint32(dh))))
	if 246 <= uint32((oo-58)&255) {
		dh = dh + 1
		kJ = kK
		goto gx
	}
	ah = kK
	goto x
gy:
	dg = j + 1
	ft = 1
gz:
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(dg))))
	if hG == 0 {
		goto gA
	}
	kI = ft + 1
	if hG != 93 {
		dg = dg + 1
		ft = kI
		goto gz
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 60
	r = kI
	goto c
aj:
	hE = 156
	*(*int32)(unsafe.Add(a, uint32(d))) = hE
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if hF != 48 {
		goto U
	}
	ok = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if ok|32 != 120 {
		goto U
	}
	ol = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	om = int32(*(*uint8)(unsafe.Add(a, uint32(ol)+uint32(_consts[124]))))
	if om&8 == 0 {
		goto U
	}
	de = j + 3
	fs = 3
gB:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(de))))
	on = int32(*(*uint8)(unsafe.Add(a, uint32(df)+uint32(_consts[124]))))
	if on&8 == 0 {
		goto gC
	}
gD:
	de = de + 1
	fs = fs + 1
	goto gB
cZ:
	oj = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if 245 < uint32((oj-58)&255) {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 142
	goto i
gE:
	if aE == 39 {
		goto gF
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 60
	r = bW
	goto c
aR:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	r = kH
	goto c
gG:
	fq = 1
	hC = hx
gH:
	if aE == hC&255 {
		goto gI
	}
	kG = fq
gJ:
	fr = kG + 1
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(j+base.I32_wrap_i64(fr)))))
	if hD != 0 {
		fq = fr
		hC = hD
		goto gH
	}
	kH = fr
	goto aR
cY:
	*(*int32)(unsafe.Add(a, uint32(d))) = 115
	goto i
cX:
	*(*int32)(unsafe.Add(a, uint32(d))) = 103
	goto i
cW:
	*(*int32)(unsafe.Add(a, uint32(d))) = 25
	goto i
cJ:
	oh = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if oh != 124 {
		goto gK
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 112
	r = 2
	goto c
cO:
	og = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if og != 61 {
		goto gL
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 53
	r = 2
	goto c
cM:
	of = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	switch of - 61 {
	case 0:
		goto gM
	case 1:
		goto gN
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 55
	goto i
cL:
	oe = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	switch oe - 60 {
	case 0:
		goto gO
	case 1:
		goto gP
	case 2:
		goto gQ
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 57
	goto i
cN:
	*(*int32)(unsafe.Add(a, uint32(d))) = 54
	od = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if od == 61 {
		goto gR
	}
	kF = 1
gS:
	r = kF
	goto c
cV:
	*(*int32)(unsafe.Add(a, uint32(d))) = 111
	goto i
cP:
	ob = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if ob != 42 {
		goto aN
	}
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if hz == 0 {
		goto aN
	}
	bj = j + 3
	bV = 3
	hA = hz
gT:
	if hA&255 == 42 {
		goto gU
	}
gV:
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if hB == 0 {
		kE = bV
		goto aS
	}
	bj = bj + 1
	bV = bV + 1
	hA = hB
	goto gT
cU:
	*(*int32)(unsafe.Add(a, uint32(d))) = 109
	goto i
cT:
	*(*int32)(unsafe.Add(a, uint32(d))) = 107
	goto i
cS:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	goto i
cR:
	*(*int32)(unsafe.Add(a, uint32(d))) = 23
	goto i
cQ:
	*(*int32)(unsafe.Add(a, uint32(d))) = 22
	goto i
cK:
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	switch n8 - 45 {
	case 0:
		goto gW
	default:
	case 17:
		goto gX
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 108
	goto i
cG:
	dc = j + 1
	kB = bU
gY:
	kC = kB + 1
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(dc))))
	hy = 1
	n7 = int32(*(*uint8)(unsafe.Add(a, uint32(n6)+uint32(_consts[124]))))
	if n7&hy != 0 {
		dc = dc + hy
		kB = kC
		goto gY
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 184
	r = kC
	goto c
cH:
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if hx != 0 {
		goto gG
	}
	kH = 1
	goto aR
cI:
	if aE != 93 {
		goto gy
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 60
	r = 1
	goto c
gX:
	*(*int32)(unsafe.Add(a, uint32(d))) = 113
	oa = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if oa == 62 {
		goto gZ
	}
	kD = 2
g0:
	r = kD
	goto c
gW:
	dd = j + 2
	fp = 2
g1:
	n9 = int32(*(*uint8)(unsafe.Add(a, uint32(dd))))
	switch n9 {
	case 0, 10:
		goto g2
	default:
	}
	dd = dd + 1
	fp = fp + 1
	goto g1
g2:
	*(*int32)(unsafe.Add(a, uint32(d))) = 185
	r = fp
	goto c
gZ:
	kD = 3
	goto g0
aS:
	*(*int32)(unsafe.Add(a, uint32(d))) = 185
	r = kE
	goto c
g3:
	kE = bV + 1
	goto aS
gU:
	oc = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if oc == 47 {
		goto g3
	}
	goto gV
gR:
	kF = 2
	goto gS
gO:
	*(*int32)(unsafe.Add(a, uint32(d))) = 105
	r = 2
	goto c
gQ:
	*(*int32)(unsafe.Add(a, uint32(d))) = 53
	r = 2
	goto c
gP:
	*(*int32)(unsafe.Add(a, uint32(d))) = 56
	r = 2
	goto c
gN:
	*(*int32)(unsafe.Add(a, uint32(d))) = 106
	r = 2
	goto c
gM:
	*(*int32)(unsafe.Add(a, uint32(d))) = 58
	r = 2
	goto c
gL:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	goto i
gK:
	*(*int32)(unsafe.Add(a, uint32(d))) = 104
	goto i
gI:
	bW = fq + 1
	oi = int32(*(*uint8)(unsafe.Add(a, uint32(j+base.I32_wrap_i64(bW)))))
	if oi != aE {
		goto gE
	}
	kG = bW
	goto gJ
gF:
	*(*int32)(unsafe.Add(a, uint32(d))) = 118
	r = bW
	goto c
gC:
	if df != 95 {
		N = fs
		aI = df
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 183
	goto gD
gA:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	r = ft
	goto c
aT:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	r = kO
	goto c
gq:
	kO = 1
	goto aT
g4:
	if fx != 0 {
		ah = bX
		goto x
	}
	kO = bX
	goto aT
V:
	goto g4
aU:
	fw = kN + 1
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(j+base.I32_wrap_i64(fw)))))
	if hK != 0 {
		hI = hK
		K = fw
		af = fv
		goto gr
	}
	bX = fw
	fx = fv
	goto V
gs:
	kN = K
	fv = af + 1
	goto aU
aQ:
	if di != 58 {
		bX = K
		fx = af
		goto V
	}
	kM = K + 1
	or = int32(*(*uint8)(unsafe.Add(a, uint32(j+base.I32_wrap_i64(kM)))))
	if or != 58 {
		bX = K
		fx = af
		goto V
	}
	kN = kM
	fv = af
	goto aU
gv:
	hJ = 1
	oq = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+uint32(_consts[124]))))
	if oq&hJ == 0 {
		dj = dj + hJ
		fu = kL
		goto gt
	}
	goto gw
gn:
	L = y + 1
	goto q
aV:
	oC = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+uint32(_consts[126]))))
	*(*int32)(unsafe.Add(a, uint32(d))) = oC
	goto aP
gp:
	hO = hN
g5:
	bl = hO & 255
	rn = int64(*(*uint8)(unsafe.Add(a, uint32(bl)+uint32(_consts[127]))))
	if y != rn {
		goto J
	}
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(bl<<1)+uint32(_consts[128]))))
	ox = int32(*(*uint8)(unsafe.Add(a, uint32(dl)+uint32(_consts[129]))))
	if hM&223 != ox {
		goto J
	}
	oy = int32(*(*uint8)(unsafe.Add(a, uint32(dl)+uint32(_consts[130]))))
	oz = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if oy != oz&223 {
		goto J
	}
	if y < 3 {
		goto aV
	}
	kQ = y - 2
	dm = j + 2
	dn = dl + 23762786
g6:
	oA = int32(*(*uint8)(unsafe.Add(a, uint32(dn))))
	oB = int32(*(*uint8)(unsafe.Add(a, uint32(dm))))
	if oA != oB&223 {
		goto J
	}
	hP = 1
	kR = kQ - 1
	if kR != 0 {
		kQ = kR
		dm = dm + hP
		dn = dn + hP
		goto g6
	}
	goto aV
J:
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+uint32(_consts[131]))))
	if hQ != 0 {
		hO = hQ
		goto g5
	}
	goto aP
aW:
	r = kV + kU
	goto c
gj:
	kT = 1
	if bY&kT == 0 {
		kU = bY
		kV = kT
		goto aW
	}
	goto gk
g7:
	kU = fy
	kV = base.I64_extend_i32_u(base.B2i32(dq != 0))
	goto aW
aO:
	goto g7
aX:
	if (aH|32)&255 != 101 {
		N = ag
		aI = aH
		goto C
	}
	h1 = j + hZ
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(h1+1))))
	if uint32((h2-58)&255) <= 245 {
		goto g8
	}
g9:
	if h0 == 156 {
		goto ha
	}
hb:
	dy = base.I32_wrap_i64(ag) + j + 2
	fC = ag + 2
hc:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(dy))))
	if uint32((dz-58)&255) <= 245 {
		goto hd
	}
he:
	dy = dy + 1
	fC = fC + 1
	goto hc
aY:
	aG = hW
	fA = bZ
	du = 154
	dv = aF
	ds = aG
	fz = fA
	dt = du
	hX = dv
aZ:
	if ds == 0 {
		goto hf
	}
	dw = base.I32_wrap_i64(fz)
	kY = fz
hg:
	hY = dw + 1
	fB = kY + 1
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(dw+(j+1)))))
	if 245 < uint32((dx-58)&255) {
		dw = hY
		kY = fB
		goto hg
	}
	if dx&255 != 95 {
		hZ = hY
		ag = fB
		aH = dx
		h0 = hX
		goto aX
	}
	aG = 0
	fA = fB
	du = 183
	ds = aG
	fz = fA
	dt = du
	goto aZ
hh:
	hW = 1
	goto aY
gf:
	hT = bn & 255
	if hT == 95 {
		hU = 183
		*(*int32)(unsafe.Add(a, uint32(d))) = hU
		hV = hU
		goto gg
	}
	if hT != 46 {
		hZ = bm
		ag = bZ
		aH = bn
		h0 = aF
		goto aX
	}
	if aF != 156 {
		goto hh
	}
	hW = 0
	goto aY
hf:
	*(*int32)(unsafe.Add(a, uint32(d))) = dt
	aG = 1
	dv = dt
	ds = aG
	hX = dv
	goto aZ
g8:
	switch h2 - 43 {
	case 0, 2:
	default:
		N = ag
		aI = aH
		goto C
	}
	oK = int32(*(*uint8)(unsafe.Add(a, uint32(h1+2))))
	if uint32((oK-58)&255) < 246 {
		N = ag
		aI = aH
		goto C
	}
	goto g9
ha:
	*(*int32)(unsafe.Add(a, uint32(d))) = 154
	goto hb
hd:
	if dz&255 == 95 {
		*(*int32)(unsafe.Add(a, uint32(d))) = 183
		goto he
	}
	N = fC
	aI = dz
	goto C
P:
	if 0 < bo {
		db = dB
		bi = bo
		goto cB
	}
	goto gc
c3:
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = 22
	bo = bi - 1
	goto P
c2:
	bo = bi + 1
	goto P
dy:
	jb = bc + 1
	if bc < cj {
		bb = Y
		bc = jb
		goto ag
	}
	if base.B2i32(bB != 23)&base.B2i32(cj < 0) != 0 {
		bb = Y
		bc = jb
		goto ag
	}
	goto eE
D:
	pu = int32(*(*uint8)(unsafe.Add(a, uint32(aN&255)+uint32(_consts[124]))))
	if pu&70 == 0 {
		ak = Q
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	d3 = base.I32_wrap_i64(Q) + k + 1
	lp = Q
hi:
	lq = lp + 1
	pv = int32(*(*uint8)(unsafe.Add(a, uint32(d3))))
	pw = int32(*(*uint8)(unsafe.Add(a, uint32(pv)+uint32(_consts[124]))))
	if pw&70 != 0 {
		d3 = d3 + 1
		lp = lq
		goto hi
	}
	ak = lq
	goto y
W:
	bs = 0
	b5 = b0
	bt = id
	aK = ic
hj:
	if uint32((bt-58)&255) <= 245 {
		goto hk
	}
	iu = aK
hl:
	ps = int32(*(*uint8)(unsafe.Add(a, uint32(bs+(k+1)))))
	bs = bs + 1
	b5 = b5 + 1
	bt = ps
	aK = iu
	goto hj
r:
	dU = k + base.I32_wrap_i64(P)
	lm = P - 1
hm:
	ln = lm + 1
	pq = int32(*(*uint8)(unsafe.Add(a, uint32(dU))))
	pr = int32(*(*uint8)(unsafe.Add(a, uint32(pq)+uint32(_consts[124]))))
	if pr&70 != 0 {
		dU = dU + 1
		lm = ln
		goto hm
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 60
	s = ln
	goto d
a0:
	*(*int32)(unsafe.Add(a, uint32(e))) = 110
	goto j
du:
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	s = 0
	goto d
dv:
	po = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if po != 187 {
		P = a2
		goto r
	}
	pp = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if pp != 191 {
		P = a2
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 184
	s = 3
	goto d
c6:
	pm = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if pm != 39 {
		P = a2
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 155
	iq = k + 1
	li = 1
hn:
	b4 = li + 1
	dR = iq + 1
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(dR))))
	pn = int32(*(*uint8)(unsafe.Add(a, uint32(ir)+uint32(_consts[124]))))
	if pn&8 != 0 {
		iq = dR
		li = b4
		goto hn
	}
	if ir == 39 {
		goto ho
	}
hp:
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	dS = dR
	fM = b4
hq:
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(dS))))
	if dT == 0 {
		goto a1
	}
	if dT == 39 {
		goto a1
	}
	dS = dS + 1
	fM = fM + 1
	goto hq
c7:
	pb = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	pc = int32(*(*uint8)(unsafe.Add(a, uint32(pb)+uint32(_consts[123]))))
	if 2 < uint32(pc) {
		P = a2
		goto r
	}
	dN = k + 2
	lf = 1
hr:
	z = lf + 1
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(dN))))
	pd = int32(*(*uint8)(unsafe.Add(a, uint32(ik)+uint32(_consts[123]))))
	if uint32(pd) < 3 {
		dN = dN + 1
		lf = z
		goto hr
	}
	pe = int32(*(*uint8)(unsafe.Add(a, uint32(ik)+uint32(_consts[124]))))
	if pe&70 != 0 {
		goto hs
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 60
	pf = int32(*(*uint8)(unsafe.Add(a, uint32(k+base.I32_wrap_i64(z)-1))))
	ro = int64(*(*uint8)(unsafe.Add(a, uint32(pf)+uint32(_consts[108]))))
	il = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	rp = int64(*(*uint8)(unsafe.Add(a, uint32(il)+uint32(_consts[108]))))
	rq = base.I64_rem_s(z^(ro*3^rp<<2), int64(127))
	im = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(rq))+uint32(_consts[125]))))
	if im != 0 {
		goto ht
	}
a2:
	s = z
	goto d
c8:
	*(*int32)(unsafe.Add(a, uint32(e))) = 157
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if ig == 0 {
		goto hu
	}
	ih = ig
	O = 1
	ai = b0
hv:
	dL = ih & 255
	o8 = int32(*(*uint8)(unsafe.Add(a, uint32(dL)+uint32(_consts[124]))))
	if o8&70 != 0 {
		goto hw
	}
	if dL != 40 {
		goto a3
	}
	if ai <= 0 {
		goto a3
	}
	dM = k + base.I32_wrap_i64(O) + 1
	fI = O + 1
hx:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(dM))))
	if bq == 0 {
		goto hy
	}
	lb = fI + 1
	if bq != 41 {
		goto hz
	}
hA:
	if bq == 41 {
		ak = lb
		goto y
	}
hy:
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	s = fI
	goto d
c9:
	*(*int32)(unsafe.Add(a, uint32(e))) = 157
	dK = k + 1
	k9 = b0
hB:
	la = k9 + 1
	o7 = int32(*(*uint8)(unsafe.Add(a, uint32(dK))))
	if 246 <= uint32((o7-58)&255) {
		dK = dK + 1
		k9 = la
		goto hB
	}
	ak = la
	goto y
hC:
	dJ = k + 1
	fH = 1
hD:
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(dJ))))
	if ie == 0 {
		goto hE
	}
	k8 = fH + 1
	if ie != 93 {
		dJ = dJ + 1
		fH = k8
		goto hD
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 60
	s = k8
	goto d
ak:
	ic = 156
	*(*int32)(unsafe.Add(a, uint32(e))) = ic
	id = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if id != 48 {
		goto W
	}
	o3 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if o3|32 != 120 {
		goto W
	}
	o4 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	o5 = int32(*(*uint8)(unsafe.Add(a, uint32(o4)+uint32(_consts[124]))))
	if o5&8 == 0 {
		goto W
	}
	dH = k + 3
	fG = 3
hF:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(dH))))
	o6 = int32(*(*uint8)(unsafe.Add(a, uint32(dI)+uint32(_consts[124]))))
	if o6&8 == 0 {
		goto hG
	}
hH:
	dH = dH + 1
	fG = fG + 1
	goto hF
dt:
	o2 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if 245 < uint32((o2-58)&255) {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 142
	goto j
hI:
	if aJ == 39 {
		goto hJ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 60
	s = b2
	goto d
a4:
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	s = k7
	goto d
hK:
	fE = 1
	ia = h5
hL:
	if aJ == ia&255 {
		goto hM
	}
	k6 = fE
hN:
	fF = k6 + 1
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(k+base.I32_wrap_i64(fF)))))
	if ib != 0 {
		fE = fF
		ia = ib
		goto hL
	}
	k7 = fF
	goto a4
ds:
	*(*int32)(unsafe.Add(a, uint32(e))) = 115
	goto j
dr:
	*(*int32)(unsafe.Add(a, uint32(e))) = 103
	goto j
dq:
	*(*int32)(unsafe.Add(a, uint32(e))) = 25
	goto j
dd:
	o0 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if o0 != 124 {
		goto hO
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 112
	s = 2
	goto d
di:
	oZ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if oZ != 61 {
		goto hP
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 53
	s = 2
	goto d
dg:
	oY = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	switch oY - 61 {
	case 0:
		goto hQ
	case 1:
		goto hR
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 55
	goto j
df:
	oX = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	switch oX - 60 {
	case 0:
		goto hS
	case 1:
		goto hT
	case 2:
		goto hU
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 57
	goto j
dh:
	*(*int32)(unsafe.Add(a, uint32(e))) = 54
	oW = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if oW == 61 {
		goto hV
	}
	k5 = 1
hW:
	s = k5
	goto d
dp:
	*(*int32)(unsafe.Add(a, uint32(e))) = 111
	goto j
dj:
	oU = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if oU != 42 {
		goto a0
	}
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if h7 == 0 {
		goto a0
	}
	bp = k + 3
	b1 = 3
	h8 = h7
hX:
	if h8&255 == 42 {
		goto hY
	}
hZ:
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	if h9 == 0 {
		k4 = b1
		goto a5
	}
	bp = bp + 1
	b1 = b1 + 1
	h8 = h9
	goto hX
do:
	*(*int32)(unsafe.Add(a, uint32(e))) = 109
	goto j
dn:
	*(*int32)(unsafe.Add(a, uint32(e))) = 107
	goto j
dm:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	goto j
dl:
	*(*int32)(unsafe.Add(a, uint32(e))) = 23
	goto j
dk:
	*(*int32)(unsafe.Add(a, uint32(e))) = 22
	goto j
de:
	oR = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	switch oR - 45 {
	case 0:
		goto h0
	default:
	case 17:
		goto h1
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 108
	goto j
da:
	dF = k + 1
	k1 = b0
h2:
	k2 = k1 + 1
	oP = int32(*(*uint8)(unsafe.Add(a, uint32(dF))))
	h6 = 1
	oQ = int32(*(*uint8)(unsafe.Add(a, uint32(oP)+uint32(_consts[124]))))
	if oQ&h6 != 0 {
		dF = dF + h6
		k1 = k2
		goto h2
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 184
	s = k2
	goto d
db:
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if h5 != 0 {
		goto hK
	}
	k7 = 1
	goto a4
dc:
	if aJ != 93 {
		goto hC
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 60
	s = 1
	goto d
h1:
	*(*int32)(unsafe.Add(a, uint32(e))) = 113
	oT = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if oT == 62 {
		goto h3
	}
	k3 = 2
h4:
	s = k3
	goto d
h0:
	dG = k + 2
	fD = 2
h5:
	oS = int32(*(*uint8)(unsafe.Add(a, uint32(dG))))
	switch oS {
	case 0, 10:
		goto h6
	default:
	}
	dG = dG + 1
	fD = fD + 1
	goto h5
h6:
	*(*int32)(unsafe.Add(a, uint32(e))) = 185
	s = fD
	goto d
h3:
	k3 = 3
	goto h4
a5:
	*(*int32)(unsafe.Add(a, uint32(e))) = 185
	s = k4
	goto d
h7:
	k4 = b1 + 1
	goto a5
hY:
	oV = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	if oV == 47 {
		goto h7
	}
	goto hZ
hV:
	k5 = 2
	goto hW
hS:
	*(*int32)(unsafe.Add(a, uint32(e))) = 105
	s = 2
	goto d
hU:
	*(*int32)(unsafe.Add(a, uint32(e))) = 53
	s = 2
	goto d
hT:
	*(*int32)(unsafe.Add(a, uint32(e))) = 56
	s = 2
	goto d
hR:
	*(*int32)(unsafe.Add(a, uint32(e))) = 106
	s = 2
	goto d
hQ:
	*(*int32)(unsafe.Add(a, uint32(e))) = 58
	s = 2
	goto d
hP:
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	goto j
hO:
	*(*int32)(unsafe.Add(a, uint32(e))) = 104
	goto j
hM:
	b2 = fE + 1
	o1 = int32(*(*uint8)(unsafe.Add(a, uint32(k+base.I32_wrap_i64(b2)))))
	if o1 != aJ {
		goto hI
	}
	k6 = b2
	goto hN
hJ:
	*(*int32)(unsafe.Add(a, uint32(e))) = 118
	s = b2
	goto d
hG:
	if dI != 95 {
		Q = fG
		aN = dI
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 183
	goto hH
hE:
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	s = fH
	goto d
a6:
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	s = le
	goto d
hu:
	le = 1
	goto a6
h8:
	if fL != 0 {
		ak = b3
		goto y
	}
	le = b3
	goto a6
X:
	goto h8
a7:
	fK = ld + 1
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(k+base.I32_wrap_i64(fK)))))
	if ij != 0 {
		ih = ij
		O = fK
		ai = fJ
		goto hv
	}
	b3 = fK
	fL = fJ
	goto X
hw:
	ld = O
	fJ = ai + 1
	goto a7
a3:
	if dL != 58 {
		b3 = O
		fL = ai
		goto X
	}
	lc = O + 1
	pa = int32(*(*uint8)(unsafe.Add(a, uint32(k+base.I32_wrap_i64(lc)))))
	if pa != 58 {
		b3 = O
		fL = ai
		goto X
	}
	ld = lc
	fJ = ai
	goto a7
hz:
	ii = 1
	o9 = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+uint32(_consts[124]))))
	if o9&ii == 0 {
		dM = dM + ii
		fI = lb
		goto hx
	}
	goto hA
hs:
	P = z + 1
	goto r
a8:
	pl = int32(*(*uint8)(unsafe.Add(a, uint32(br)+uint32(_consts[126]))))
	*(*int32)(unsafe.Add(a, uint32(e))) = pl
	goto a2
ht:
	in = im
h9:
	br = in & 255
	rr = int64(*(*uint8)(unsafe.Add(a, uint32(br)+uint32(_consts[127]))))
	if z != rr {
		goto K
	}
	dO = int32(*(*uint16)(unsafe.Add(a, uint32(br<<1)+uint32(_consts[128]))))
	pg = int32(*(*uint8)(unsafe.Add(a, uint32(dO)+uint32(_consts[129]))))
	if il&223 != pg {
		goto K
	}
	ph = int32(*(*uint8)(unsafe.Add(a, uint32(dO)+uint32(_consts[130]))))
	pi = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if ph != pi&223 {
		goto K
	}
	if z < 3 {
		goto a8
	}
	lg = z - 2
	dP = k + 2
	dQ = dO + 23762786
ia:
	pj = int32(*(*uint8)(unsafe.Add(a, uint32(dQ))))
	pk = int32(*(*uint8)(unsafe.Add(a, uint32(dP))))
	if pj != pk&223 {
		goto K
	}
	io = 1
	lh = lg - 1
	if lh != 0 {
		lg = lh
		dP = dP + io
		dQ = dQ + io
		goto ia
	}
	goto a8
K:
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(br)+uint32(_consts[131]))))
	if ip != 0 {
		in = ip
		goto h9
	}
	goto a2
a9:
	s = ll + lk
	goto d
ho:
	lj = 1
	if b4&lj == 0 {
		lk = b4
		ll = lj
		goto a9
	}
	goto hp
ib:
	lk = fM
	ll = base.I64_extend_i32_u(base.B2i32(dT != 0))
	goto a9
a1:
	goto ib
ba:
	if (aM|32)&255 != 101 {
		Q = aj
		aN = aM
		goto D
	}
	iA = k + iy
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(iA+1))))
	if uint32((iB-58)&255) <= 245 {
		goto ic
	}
id:
	if iz == 156 {
		goto ie
	}
ig:
	d1 = base.I32_wrap_i64(aj) + k + 2
	fQ = aj + 2
ih:
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(d1))))
	if uint32((d2-58)&255) <= 245 {
		goto ii
	}
ij:
	d1 = d1 + 1
	fQ = fQ + 1
	goto ih
bb:
	aL = iv
	fO = b5
	dX = 154
	dY = aK
	dV = aL
	fN = fO
	dW = dX
	iw = dY
bc:
	if dV == 0 {
		goto ik
	}
	dZ = base.I32_wrap_i64(fN)
	lo = fN
il:
	ix = dZ + 1
	fP = lo + 1
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(dZ+(k+1)))))
	if 245 < uint32((d0-58)&255) {
		dZ = ix
		lo = fP
		goto il
	}
	if d0&255 != 95 {
		iy = ix
		aj = fP
		aM = d0
		iz = iw
		goto ba
	}
	aL = 0
	fO = fP
	dX = 183
	dV = aL
	fN = fO
	dW = dX
	goto bc
im:
	iv = 1
	goto bb
hk:
	is = bt & 255
	if is == 95 {
		it = 183
		*(*int32)(unsafe.Add(a, uint32(e))) = it
		iu = it
		goto hl
	}
	if is != 46 {
		iy = bs
		aj = b5
		aM = bt
		iz = aK
		goto ba
	}
	if aK != 156 {
		goto im
	}
	iv = 0
	goto bb
ik:
	*(*int32)(unsafe.Add(a, uint32(e))) = dW
	aL = 1
	dY = dW
	dV = aL
	iw = dY
	goto bc
ic:
	switch iB - 43 {
	case 0, 2:
	default:
		Q = aj
		aN = aM
		goto D
	}
	pt = int32(*(*uint8)(unsafe.Add(a, uint32(iA+2))))
	if uint32((pt-58)&255) < 246 {
		Q = aj
		aN = aM
		goto D
	}
	goto id
ie:
	*(*int32)(unsafe.Add(a, uint32(e))) = 154
	goto ig
ii:
	if d2&255 == 95 {
		*(*int32)(unsafe.Add(a, uint32(e))) = 183
		goto ij
	}
	Q = fQ
	aN = d2
	goto D
al:
	Y = ja + Y
	goto c4
dw:
	bu = 1
	d6 = d4
in:
	l = d6 + dD
	f = o + 44
	b6 = 0
	a3 = 1
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	px = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+uint32(_consts[123]))))
	switch px {
	case 0:
		goto io
	case 1:
		goto ip
	case 2, 27:
		S = a3
		goto t
	case 3:
		goto bd
	case 4, 5:
		goto iq
	case 6:
		goto ir
	case 7:
		goto is
	case 8:
		goto it
	case 9:
		goto iu
	case 10:
		goto iv
	case 11:
		goto iw
	case 12:
		goto ix
	case 13:
		goto iy
	case 14:
		goto iz
	case 15:
		goto iA
	case 16:
		goto iB
	case 17:
		goto iC
	case 18:
		goto iD
	case 19:
		goto iE
	case 20:
		goto iF
	case 21:
		goto iG
	case 22:
		goto iH
	case 23:
		goto iI
	case 24:
		goto iJ
	case 25:
		goto iK
	case 26:
		goto iL
	default:
	case 29:
		goto iM
	case 30:
		goto iN
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
l:
	an = 1
E:
	t = an
f:
	ew = *(*int32)(unsafe.Add(a, uint32(o)+44))
	switch ew - 22 {
	case 0:
		goto iO
	case 1:
		goto iP
	default:
	}
	if ew != 186 {
		bA = bu
		ex = ew
		goto Y
	}
	goto dz
iQ:
	ja = i9
	bB = ex
	goto dx
F:
	qd = int32(*(*uint8)(unsafe.Add(a, uint32(aS&255)+uint32(_consts[124]))))
	if qd&70 == 0 {
		an = T
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	ev = base.I32_wrap_i64(T) + l + 1
	lP = T
iR:
	lQ = lP + 1
	qe = int32(*(*uint8)(unsafe.Add(a, uint32(ev))))
	qf = int32(*(*uint8)(unsafe.Add(a, uint32(qe)+uint32(_consts[124]))))
	if qf&70 != 0 {
		ev = ev + 1
		lP = lQ
		goto iR
	}
	an = lQ
	goto E
Z:
	by = 0
	cb = b6
	bz = iK
	aP = iJ
iS:
	if uint32((bz-58)&255) <= 245 {
		goto iT
	}
	i0 = aP
iU:
	qb = int32(*(*uint8)(unsafe.Add(a, uint32(by+(l+1)))))
	by = by + 1
	cb = cb + 1
	bz = qb
	aP = i0
	goto iS
t:
	em = l + base.I32_wrap_i64(S)
	lM = S - 1
iV:
	lN = lM + 1
	p9 = int32(*(*uint8)(unsafe.Add(a, uint32(em))))
	qa = int32(*(*uint8)(unsafe.Add(a, uint32(p9)+uint32(_consts[124]))))
	if qa&70 != 0 {
		em = em + 1
		lM = lN
		goto iV
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 60
	t = lN
	goto f
be:
	*(*int32)(unsafe.Add(a, uint32(f))) = 110
	goto l
iM:
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	t = 0
	goto f
iN:
	p7 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if p7 != 187 {
		S = a3
		goto t
	}
	p8 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	if p8 != 191 {
		S = a3
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 184
	t = 3
	goto f
io:
	p5 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if p5 != 39 {
		S = a3
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 155
	iW = l + 1
	lI = 1
iW:
	ca = lI + 1
	ej = iW + 1
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(ej))))
	p6 = int32(*(*uint8)(unsafe.Add(a, uint32(iX)+uint32(_consts[124]))))
	if p6&8 != 0 {
		iW = ej
		lI = ca
		goto iW
	}
	if iX == 39 {
		goto iX
	}
iY:
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	ek = ej
	f0 = ca
iZ:
	el = int32(*(*uint8)(unsafe.Add(a, uint32(ek))))
	if el == 0 {
		goto bf
	}
	if el == 39 {
		goto bf
	}
	ek = ek + 1
	f0 = f0 + 1
	goto iZ
ip:
	pU = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	pV = int32(*(*uint8)(unsafe.Add(a, uint32(pU)+uint32(_consts[123]))))
	if 2 < uint32(pV) {
		S = a3
		goto t
	}
	ef = l + 2
	lF = 1
i0:
	A = lF + 1
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(ef))))
	pW = int32(*(*uint8)(unsafe.Add(a, uint32(iQ)+uint32(_consts[123]))))
	if uint32(pW) < 3 {
		ef = ef + 1
		lF = A
		goto i0
	}
	pX = int32(*(*uint8)(unsafe.Add(a, uint32(iQ)+uint32(_consts[124]))))
	if pX&70 != 0 {
		goto i1
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 60
	pY = int32(*(*uint8)(unsafe.Add(a, uint32(l+base.I32_wrap_i64(A)-1))))
	rs = int64(*(*uint8)(unsafe.Add(a, uint32(pY)+uint32(_consts[108]))))
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	rt = int64(*(*uint8)(unsafe.Add(a, uint32(iR)+uint32(_consts[108]))))
	ru = base.I64_rem_s(A^(rs*3^rt<<2), int64(127))
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(ru))+uint32(_consts[125]))))
	if iS != 0 {
		goto i2
	}
bg:
	t = A
	goto f
iq:
	*(*int32)(unsafe.Add(a, uint32(f))) = 157
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if iM == 0 {
		goto i3
	}
	iN = iM
	R = 1
	al = b6
i4:
	ed = iN & 255
	pR = int32(*(*uint8)(unsafe.Add(a, uint32(ed)+uint32(_consts[124]))))
	if pR&70 != 0 {
		goto i5
	}
	if ed != 40 {
		goto bh
	}
	if al <= 0 {
		goto bh
	}
	ee = l + base.I32_wrap_i64(R) + 1
	fW = R + 1
i6:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(ee))))
	if bw == 0 {
		goto i7
	}
	lB = fW + 1
	if bw != 41 {
		goto i8
	}
i9:
	if bw == 41 {
		an = lB
		goto E
	}
i7:
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	t = fW
	goto f
ir:
	*(*int32)(unsafe.Add(a, uint32(f))) = 157
	ec = l + 1
	lz = b6
ja:
	lA = lz + 1
	pQ = int32(*(*uint8)(unsafe.Add(a, uint32(ec))))
	if 246 <= uint32((pQ-58)&255) {
		ec = ec + 1
		lz = lA
		goto ja
	}
	an = lA
	goto E
jb:
	eb = l + 1
	fV = 1
jc:
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(eb))))
	if iL == 0 {
		goto jd
	}
	ly = fV + 1
	if iL != 93 {
		eb = eb + 1
		fV = ly
		goto jc
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 60
	t = ly
	goto f
bd:
	iJ = 156
	*(*int32)(unsafe.Add(a, uint32(f))) = iJ
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if iK != 48 {
		goto Z
	}
	pM = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if pM|32 != 120 {
		goto Z
	}
	pN = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	pO = int32(*(*uint8)(unsafe.Add(a, uint32(pN)+uint32(_consts[124]))))
	if pO&8 == 0 {
		goto Z
	}
	d9 = l + 3
	fU = 3
je:
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(d9))))
	pP = int32(*(*uint8)(unsafe.Add(a, uint32(ea)+uint32(_consts[124]))))
	if pP&8 == 0 {
		goto jf
	}
jg:
	d9 = d9 + 1
	fU = fU + 1
	goto je
iL:
	pL = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if 245 < uint32((pL-58)&255) {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 142
	goto l
jh:
	if aO == 39 {
		goto ji
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 60
	t = b8
	goto f
bi:
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	t = lx
	goto f
jj:
	fS = 1
	iH = iC
jk:
	if aO == iH&255 {
		goto jl
	}
	lw = fS
jm:
	fT = lw + 1
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(l+base.I32_wrap_i64(fT)))))
	if iI != 0 {
		fS = fT
		iH = iI
		goto jk
	}
	lx = fT
	goto bi
iK:
	*(*int32)(unsafe.Add(a, uint32(f))) = 115
	goto l
iJ:
	*(*int32)(unsafe.Add(a, uint32(f))) = 103
	goto l
iI:
	*(*int32)(unsafe.Add(a, uint32(f))) = 25
	goto l
iv:
	pJ = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if pJ != 124 {
		goto jn
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 112
	t = 2
	goto f
iA:
	pI = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if pI != 61 {
		goto jo
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 53
	t = 2
	goto f
iy:
	pH = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	switch pH - 61 {
	case 0:
		goto jp
	case 1:
		goto jq
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 55
	goto l
ix:
	pG = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	switch pG - 60 {
	case 0:
		goto jr
	case 1:
		goto js
	case 2:
		goto jt
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 57
	goto l
iz:
	*(*int32)(unsafe.Add(a, uint32(f))) = 54
	pF = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if pF == 61 {
		goto ju
	}
	lv = 1
jv:
	t = lv
	goto f
iH:
	*(*int32)(unsafe.Add(a, uint32(f))) = 111
	goto l
iB:
	pD = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if pD != 42 {
		goto be
	}
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	if iE == 0 {
		goto be
	}
	bv = l + 3
	b7 = 3
	iF = iE
jw:
	if iF&255 == 42 {
		goto jx
	}
jy:
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	if iG == 0 {
		lu = b7
		goto bj
	}
	bv = bv + 1
	b7 = b7 + 1
	iF = iG
	goto jw
iG:
	*(*int32)(unsafe.Add(a, uint32(f))) = 109
	goto l
iF:
	*(*int32)(unsafe.Add(a, uint32(f))) = 107
	goto l
iE:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto l
iD:
	*(*int32)(unsafe.Add(a, uint32(f))) = 23
	goto l
iC:
	*(*int32)(unsafe.Add(a, uint32(f))) = 22
	goto l
iw:
	pA = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	switch pA - 45 {
	case 0:
		goto jz
	default:
	case 17:
		goto jA
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 108
	goto l
is:
	d7 = l + 1
	lr = b6
jB:
	ls = lr + 1
	py = int32(*(*uint8)(unsafe.Add(a, uint32(d7))))
	iD = 1
	pz = int32(*(*uint8)(unsafe.Add(a, uint32(py)+uint32(_consts[124]))))
	if pz&iD != 0 {
		d7 = d7 + iD
		lr = ls
		goto jB
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 184
	t = ls
	goto f
it:
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if iC != 0 {
		goto jj
	}
	lx = 1
	goto bi
iu:
	if aO != 93 {
		goto jb
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 60
	t = 1
	goto f
jA:
	*(*int32)(unsafe.Add(a, uint32(f))) = 113
	pC = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	if pC == 62 {
		goto jC
	}
	lt = 2
jD:
	t = lt
	goto f
jz:
	d8 = l + 2
	fR = 2
jE:
	pB = int32(*(*uint8)(unsafe.Add(a, uint32(d8))))
	switch pB {
	case 0, 10:
		goto jF
	default:
	}
	d8 = d8 + 1
	fR = fR + 1
	goto jE
jF:
	*(*int32)(unsafe.Add(a, uint32(f))) = 185
	t = fR
	goto f
jC:
	lt = 3
	goto jD
bj:
	*(*int32)(unsafe.Add(a, uint32(f))) = 185
	t = lu
	goto f
jG:
	lu = b7 + 1
	goto bj
jx:
	pE = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	if pE == 47 {
		goto jG
	}
	goto jy
ju:
	lv = 2
	goto jv
jr:
	*(*int32)(unsafe.Add(a, uint32(f))) = 105
	t = 2
	goto f
jt:
	*(*int32)(unsafe.Add(a, uint32(f))) = 53
	t = 2
	goto f
js:
	*(*int32)(unsafe.Add(a, uint32(f))) = 56
	t = 2
	goto f
jq:
	*(*int32)(unsafe.Add(a, uint32(f))) = 106
	t = 2
	goto f
jp:
	*(*int32)(unsafe.Add(a, uint32(f))) = 58
	t = 2
	goto f
jo:
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	goto l
jn:
	*(*int32)(unsafe.Add(a, uint32(f))) = 104
	goto l
jl:
	b8 = fS + 1
	pK = int32(*(*uint8)(unsafe.Add(a, uint32(l+base.I32_wrap_i64(b8)))))
	if pK != aO {
		goto jh
	}
	lw = b8
	goto jm
ji:
	*(*int32)(unsafe.Add(a, uint32(f))) = 118
	t = b8
	goto f
jf:
	if ea != 95 {
		T = fU
		aS = ea
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 183
	goto jg
jd:
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	t = fV
	goto f
bk:
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	t = lE
	goto f
i3:
	lE = 1
	goto bk
jH:
	if fZ != 0 {
		an = b9
		goto E
	}
	lE = b9
	goto bk
aa:
	goto jH
bl:
	fY = lD + 1
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(l+base.I32_wrap_i64(fY)))))
	if iP != 0 {
		iN = iP
		R = fY
		al = fX
		goto i4
	}
	b9 = fY
	fZ = fX
	goto aa
i5:
	lD = R
	fX = al + 1
	goto bl
bh:
	if ed != 58 {
		b9 = R
		fZ = al
		goto aa
	}
	lC = R + 1
	pT = int32(*(*uint8)(unsafe.Add(a, uint32(l+base.I32_wrap_i64(lC)))))
	if pT != 58 {
		b9 = R
		fZ = al
		goto aa
	}
	lD = lC
	fX = al
	goto bl
i8:
	iO = 1
	pS = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+uint32(_consts[124]))))
	if pS&iO == 0 {
		ee = ee + iO
		fW = lB
		goto i6
	}
	goto i9
i1:
	S = A + 1
	goto t
bm:
	p4 = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+uint32(_consts[126]))))
	*(*int32)(unsafe.Add(a, uint32(f))) = p4
	goto bg
i2:
	iT = iS
jI:
	bx = iT & 255
	rv = int64(*(*uint8)(unsafe.Add(a, uint32(bx)+uint32(_consts[127]))))
	if A != rv {
		goto L
	}
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(bx<<1)+uint32(_consts[128]))))
	pZ = int32(*(*uint8)(unsafe.Add(a, uint32(eg)+uint32(_consts[129]))))
	if iR&223 != pZ {
		goto L
	}
	p0 = int32(*(*uint8)(unsafe.Add(a, uint32(eg)+uint32(_consts[130]))))
	p1 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if p0 != p1&223 {
		goto L
	}
	if A < 3 {
		goto bm
	}
	lG = A - 2
	eh = l + 2
	ei = eg + 23762786
jJ:
	p2 = int32(*(*uint8)(unsafe.Add(a, uint32(ei))))
	p3 = int32(*(*uint8)(unsafe.Add(a, uint32(eh))))
	if p2 != p3&223 {
		goto L
	}
	iU = 1
	lH = lG - 1
	if lH != 0 {
		lG = lH
		eh = eh + iU
		ei = ei + iU
		goto jJ
	}
	goto bm
L:
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+uint32(_consts[131]))))
	if iV != 0 {
		iT = iV
		goto jI
	}
	goto bg
bn:
	t = lL + lK
	goto f
iX:
	lJ = 1
	if ca&lJ == 0 {
		lK = ca
		lL = lJ
		goto bn
	}
	goto iY
jK:
	lK = f0
	lL = base.I64_extend_i32_u(base.B2i32(el != 0))
	goto bn
bf:
	goto jK
bo:
	if (aR|32)&255 != 101 {
		T = am
		aS = aR
		goto F
	}
	i6 = l + i4
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(i6+1))))
	if uint32((i7-58)&255) <= 245 {
		goto jL
	}
jM:
	if i5 == 156 {
		goto jN
	}
jO:
	et = base.I32_wrap_i64(am) + l + 2
	f4 = am + 2
jP:
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(et))))
	if uint32((eu-58)&255) <= 245 {
		goto jQ
	}
jR:
	et = et + 1
	f4 = f4 + 1
	goto jP
bp:
	aQ = i1
	f2 = cb
	ep = 154
	eq = aP
	en = aQ
	f1 = f2
	eo = ep
	i2 = eq
bq:
	if en == 0 {
		goto jS
	}
	er = base.I32_wrap_i64(f1)
	lO = f1
jT:
	i3 = er + 1
	f3 = lO + 1
	es = int32(*(*uint8)(unsafe.Add(a, uint32(er+(l+1)))))
	if 245 < uint32((es-58)&255) {
		er = i3
		lO = f3
		goto jT
	}
	if es&255 != 95 {
		i4 = i3
		am = f3
		aR = es
		i5 = i2
		goto bo
	}
	aQ = 0
	f2 = f3
	ep = 183
	en = aQ
	f1 = f2
	eo = ep
	goto bq
jU:
	i1 = 1
	goto bp
iT:
	iY = bz & 255
	if iY == 95 {
		iZ = 183
		*(*int32)(unsafe.Add(a, uint32(f))) = iZ
		i0 = iZ
		goto iU
	}
	if iY != 46 {
		i4 = by
		am = cb
		aR = bz
		i5 = aP
		goto bo
	}
	if aP != 156 {
		goto jU
	}
	i1 = 0
	goto bp
jS:
	*(*int32)(unsafe.Add(a, uint32(f))) = eo
	aQ = 1
	eq = eo
	en = aQ
	i2 = eq
	goto bq
jL:
	switch i7 - 43 {
	case 0, 2:
	default:
		T = am
		aS = aR
		goto F
	}
	qc = int32(*(*uint8)(unsafe.Add(a, uint32(i6+2))))
	if uint32((qc-58)&255) < 246 {
		T = am
		aS = aR
		goto F
	}
	goto jM
jN:
	*(*int32)(unsafe.Add(a, uint32(f))) = 154
	goto jO
jQ:
	if eu&255 == 95 {
		*(*int32)(unsafe.Add(a, uint32(f))) = 183
		goto jR
	}
	T = f4
	aS = eu
	goto F
Y:
	i9 = d6 + base.I32_wrap_i64(t)
	if 0 < bA {
		bu = bA
		d6 = i9
		goto in
	}
	goto iQ
iP:
	i8 = 22
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = i8
	bA = bu - 1
	ex = i8
	goto Y
iO:
	bA = bu + 1
	ex = 22
	goto Y
G:
	q1 = int32(*(*uint8)(unsafe.Add(a, uint32(aY&255)+uint32(_consts[124]))))
	if q1&70 == 0 {
		aq = W
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 186
	eW = base.I32_wrap_i64(W) + n + 1
	mi = W
jV:
	mj = mi + 1
	q2 = int32(*(*uint8)(unsafe.Add(a, uint32(eW))))
	q3 = int32(*(*uint8)(unsafe.Add(a, uint32(q2)+uint32(_consts[124]))))
	if q3&70 != 0 {
		eW = eW + 1
		mi = mj
		goto jV
	}
	aq = mj
	goto A
ab:
	bG = 0
	ch = cc
	bH = jk
	aV = jj
jW:
	if uint32((bH-58)&255) <= 245 {
		goto jX
	}
	jA = aV
jY:
	qZ = int32(*(*uint8)(unsafe.Add(a, uint32(bG+(n+1)))))
	bG = bG + 1
	ch = ch + 1
	bH = qZ
	aV = jA
	goto jW
s:
	eN = n + base.I32_wrap_i64(V)
	mf = V - 1
jZ:
	mg = mf + 1
	qX = int32(*(*uint8)(unsafe.Add(a, uint32(eN))))
	qY = int32(*(*uint8)(unsafe.Add(a, uint32(qX)+uint32(_consts[124]))))
	if qY&70 != 0 {
		eN = eN + 1
		mf = mg
		goto jZ
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 60
	u = mg
	goto e
br:
	*(*int32)(unsafe.Add(a, uint32(g))) = 110
	goto k
e4:
	*(*int32)(unsafe.Add(a, uint32(g))) = 186
	u = 0
	goto e
e5:
	qV = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if qV != 187 {
		V = a4
		goto s
	}
	qW = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	if qW != 191 {
		V = a4
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 184
	u = 3
	goto e
eG:
	qT = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if qT != 39 {
		V = a4
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 155
	jw = n + 1
	mb = 1
j0:
	cg = mb + 1
	eK = jw + 1
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(eK))))
	qU = int32(*(*uint8)(unsafe.Add(a, uint32(jx)+uint32(_consts[124]))))
	if qU&8 != 0 {
		jw = eK
		mb = cg
		goto j0
	}
	if jx == 39 {
		goto j1
	}
j2:
	*(*int32)(unsafe.Add(a, uint32(g))) = 186
	eL = eK
	ge = cg
j3:
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(eL))))
	if eM == 0 {
		goto bs
	}
	if eM == 39 {
		goto bs
	}
	eL = eL + 1
	ge = ge + 1
	goto j3
eH:
	qI = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	qJ = int32(*(*uint8)(unsafe.Add(a, uint32(qI)+uint32(_consts[123]))))
	if 2 < uint32(qJ) {
		V = a4
		goto s
	}
	eG = n + 2
	l8 = 1
j4:
	B = l8 + 1
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(eG))))
	qK = int32(*(*uint8)(unsafe.Add(a, uint32(jq)+uint32(_consts[123]))))
	if uint32(qK) < 3 {
		eG = eG + 1
		l8 = B
		goto j4
	}
	qL = int32(*(*uint8)(unsafe.Add(a, uint32(jq)+uint32(_consts[124]))))
	if qL&70 != 0 {
		goto j5
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 60
	qM = int32(*(*uint8)(unsafe.Add(a, uint32(n+base.I32_wrap_i64(B)-1))))
	rw = int64(*(*uint8)(unsafe.Add(a, uint32(qM)+uint32(_consts[108]))))
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	rx = int64(*(*uint8)(unsafe.Add(a, uint32(jr)+uint32(_consts[108]))))
	ry = base.I64_rem_s(B^(rw*3^rx<<2), int64(127))
	js = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(ry))+uint32(_consts[125]))))
	if js != 0 {
		goto j6
	}
bt:
	u = B
	goto e
eI:
	*(*int32)(unsafe.Add(a, uint32(g))) = 157
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if jm == 0 {
		goto j7
	}
	jn = jm
	U = 1
	ao = cc
j8:
	eE = jn & 255
	qF = int32(*(*uint8)(unsafe.Add(a, uint32(eE)+uint32(_consts[124]))))
	if qF&70 != 0 {
		goto j9
	}
	if eE != 40 {
		goto bu
	}
	if ao <= 0 {
		goto bu
	}
	eF = n + base.I32_wrap_i64(U) + 1
	ga = U + 1
ka:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(eF))))
	if bE == 0 {
		goto kb
	}
	l4 = ga + 1
	if bE != 41 {
		goto kc
	}
kd:
	if bE == 41 {
		aq = l4
		goto A
	}
kb:
	*(*int32)(unsafe.Add(a, uint32(g))) = 186
	u = ga
	goto e
eJ:
	*(*int32)(unsafe.Add(a, uint32(g))) = 157
	eD = n + 1
	lZ = cc
ke:
	l3 = lZ + 1
	qE = int32(*(*uint8)(unsafe.Add(a, uint32(eD))))
	if 246 <= uint32((qE-58)&255) {
		eD = eD + 1
		lZ = l3
		goto ke
	}
	aq = l3
	goto A
kf:
	eC = n + 1
	f9 = 1
kg:
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(eC))))
	if jl == 0 {
		goto kh
	}
	lY = f9 + 1
	if jl != 93 {
		eC = eC + 1
		f9 = lY
		goto kg
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 60
	u = lY
	goto e
az:
	jj = 156
	*(*int32)(unsafe.Add(a, uint32(g))) = jj
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if jk != 48 {
		goto ab
	}
	qA = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if qA|32 != 120 {
		goto ab
	}
	qB = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	qC = int32(*(*uint8)(unsafe.Add(a, uint32(qB)+uint32(_consts[124]))))
	if qC&8 == 0 {
		goto ab
	}
	eA = n + 3
	f8 = 3
ki:
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(eA))))
	qD = int32(*(*uint8)(unsafe.Add(a, uint32(eB)+uint32(_consts[124]))))
	if qD&8 == 0 {
		goto kj
	}
kk:
	eA = eA + 1
	f8 = f8 + 1
	goto ki
e3:
	qz = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if 245 < uint32((qz-58)&255) {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 142
	goto k
kl:
	if aU == 39 {
		goto km
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 60
	u = ce
	goto e
bv:
	*(*int32)(unsafe.Add(a, uint32(g))) = 186
	u = lX
	goto e
kn:
	f6 = 1
	jh = jc
ko:
	if aU == jh&255 {
		goto kp
	}
	lW = f6
kq:
	f7 = lW + 1
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(n+base.I32_wrap_i64(f7)))))
	if ji != 0 {
		f6 = f7
		jh = ji
		goto ko
	}
	lX = f7
	goto bv
e2:
	*(*int32)(unsafe.Add(a, uint32(g))) = 115
	goto k
e1:
	*(*int32)(unsafe.Add(a, uint32(g))) = 103
	goto k
e0:
	*(*int32)(unsafe.Add(a, uint32(g))) = 25
	goto k
eN:
	qx = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if qx != 124 {
		goto kr
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 112
	u = 2
	goto e
eS:
	qw = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if qw != 61 {
		goto ks
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 53
	u = 2
	goto e
eQ:
	qv = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	switch qv - 61 {
	case 0:
		goto kt
	case 1:
		goto ku
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 55
	goto k
eP:
	qu = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	switch qu - 60 {
	case 0:
		goto kv
	case 1:
		goto kw
	case 2:
		goto kx
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 57
	goto k
eR:
	*(*int32)(unsafe.Add(a, uint32(g))) = 54
	qt = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if qt == 61 {
		goto ky
	}
	lV = 1
kz:
	u = lV
	goto e
eZ:
	*(*int32)(unsafe.Add(a, uint32(g))) = 111
	goto k
eT:
	qr = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if qr != 42 {
		goto br
	}
	je = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	if je == 0 {
		goto br
	}
	bD = n + 3
	cd = 3
	jf = je
kA:
	if jf&255 == 42 {
		goto kB
	}
kC:
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if jg == 0 {
		lU = cd
		goto bw
	}
	bD = bD + 1
	cd = cd + 1
	jf = jg
	goto kA
eY:
	*(*int32)(unsafe.Add(a, uint32(g))) = 109
	goto k
eX:
	*(*int32)(unsafe.Add(a, uint32(g))) = 107
	goto k
eW:
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	goto k
eV:
	*(*int32)(unsafe.Add(a, uint32(g))) = 23
	goto k
eU:
	*(*int32)(unsafe.Add(a, uint32(g))) = 22
	goto k
eO:
	qo = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	switch qo - 45 {
	case 0:
		goto kD
	default:
	case 17:
		goto kE
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 108
	goto k
eK:
	ey = n + 1
	lR = cc
kF:
	lS = lR + 1
	qm = int32(*(*uint8)(unsafe.Add(a, uint32(ey))))
	jd = 1
	qn = int32(*(*uint8)(unsafe.Add(a, uint32(qm)+uint32(_consts[124]))))
	if qn&jd != 0 {
		ey = ey + jd
		lR = lS
		goto kF
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 184
	u = lS
	goto e
eL:
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if jc != 0 {
		goto kn
	}
	lX = 1
	goto bv
eM:
	if aU != 93 {
		goto kf
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 60
	u = 1
	goto e
kE:
	*(*int32)(unsafe.Add(a, uint32(g))) = 113
	qq = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	if qq == 62 {
		goto kG
	}
	lT = 2
kH:
	u = lT
	goto e
kD:
	ez = n + 2
	f5 = 2
kI:
	qp = int32(*(*uint8)(unsafe.Add(a, uint32(ez))))
	switch qp {
	case 0, 10:
		goto kJ
	default:
	}
	ez = ez + 1
	f5 = f5 + 1
	goto kI
kJ:
	*(*int32)(unsafe.Add(a, uint32(g))) = 185
	u = f5
	goto e
kG:
	lT = 3
	goto kH
bw:
	*(*int32)(unsafe.Add(a, uint32(g))) = 185
	u = lU
	goto e
kK:
	lU = cd + 1
	goto bw
kB:
	qs = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if qs == 47 {
		goto kK
	}
	goto kC
ky:
	lV = 2
	goto kz
kv:
	*(*int32)(unsafe.Add(a, uint32(g))) = 105
	u = 2
	goto e
kx:
	*(*int32)(unsafe.Add(a, uint32(g))) = 53
	u = 2
	goto e
kw:
	*(*int32)(unsafe.Add(a, uint32(g))) = 56
	u = 2
	goto e
ku:
	*(*int32)(unsafe.Add(a, uint32(g))) = 106
	u = 2
	goto e
kt:
	*(*int32)(unsafe.Add(a, uint32(g))) = 58
	u = 2
	goto e
ks:
	*(*int32)(unsafe.Add(a, uint32(g))) = 186
	goto k
kr:
	*(*int32)(unsafe.Add(a, uint32(g))) = 104
	goto k
kp:
	ce = f6 + 1
	qy = int32(*(*uint8)(unsafe.Add(a, uint32(n+base.I32_wrap_i64(ce)))))
	if qy != aU {
		goto kl
	}
	lW = ce
	goto kq
km:
	*(*int32)(unsafe.Add(a, uint32(g))) = 118
	u = ce
	goto e
kj:
	if eB != 95 {
		W = f8
		aY = eB
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 183
	goto kk
kh:
	*(*int32)(unsafe.Add(a, uint32(g))) = 186
	u = f9
	goto e
bx:
	*(*int32)(unsafe.Add(a, uint32(g))) = 186
	u = l7
	goto e
j7:
	l7 = 1
	goto bx
kL:
	if gd != 0 {
		aq = cf
		goto A
	}
	l7 = cf
	goto bx
ac:
	goto kL
by:
	gc = l6 + 1
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(n+base.I32_wrap_i64(gc)))))
	if jp != 0 {
		jn = jp
		U = gc
		ao = gb
		goto j8
	}
	cf = gc
	gd = gb
	goto ac
j9:
	l6 = U
	gb = ao + 1
	goto by
bu:
	if eE != 58 {
		cf = U
		gd = ao
		goto ac
	}
	l5 = U + 1
	qH = int32(*(*uint8)(unsafe.Add(a, uint32(n+base.I32_wrap_i64(l5)))))
	if qH != 58 {
		cf = U
		gd = ao
		goto ac
	}
	l6 = l5
	gb = ao
	goto by
kc:
	jo = 1
	qG = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+uint32(_consts[124]))))
	if qG&jo == 0 {
		eF = eF + jo
		ga = l4
		goto ka
	}
	goto kd
j5:
	V = B + 1
	goto s
bz:
	qS = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+uint32(_consts[126]))))
	*(*int32)(unsafe.Add(a, uint32(g))) = qS
	goto bt
j6:
	jt = js
kM:
	bF = jt & 255
	rz = int64(*(*uint8)(unsafe.Add(a, uint32(bF)+uint32(_consts[127]))))
	if B != rz {
		goto M
	}
	eH = int32(*(*uint16)(unsafe.Add(a, uint32(bF<<1)+uint32(_consts[128]))))
	qN = int32(*(*uint8)(unsafe.Add(a, uint32(eH)+uint32(_consts[129]))))
	if jr&223 != qN {
		goto M
	}
	qO = int32(*(*uint8)(unsafe.Add(a, uint32(eH)+uint32(_consts[130]))))
	qP = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if qO != qP&223 {
		goto M
	}
	if B < 3 {
		goto bz
	}
	l9 = B - 2
	eI = n + 2
	eJ = eH + 23762786
kN:
	qQ = int32(*(*uint8)(unsafe.Add(a, uint32(eJ))))
	qR = int32(*(*uint8)(unsafe.Add(a, uint32(eI))))
	if qQ != qR&223 {
		goto M
	}
	ju = 1
	ma = l9 - 1
	if ma != 0 {
		l9 = ma
		eI = eI + ju
		eJ = eJ + ju
		goto kN
	}
	goto bz
M:
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+uint32(_consts[131]))))
	if jv != 0 {
		jt = jv
		goto kM
	}
	goto bt
bA:
	u = me + md
	goto e
j1:
	mc = 1
	if cg&mc == 0 {
		md = cg
		me = mc
		goto bA
	}
	goto j2
kO:
	md = ge
	me = base.I64_extend_i32_u(base.B2i32(eM != 0))
	goto bA
bs:
	goto kO
bB:
	if (aX|32)&255 != 101 {
		W = ap
		aY = aX
		goto G
	}
	jG = n + jE
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(jG+1))))
	if uint32((jH-58)&255) <= 245 {
		goto kP
	}
kQ:
	if jF == 156 {
		goto kR
	}
kS:
	eU = base.I32_wrap_i64(ap) + n + 2
	gi = ap + 2
kT:
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(eU))))
	if uint32((eV-58)&255) <= 245 {
		goto kU
	}
kV:
	eU = eU + 1
	gi = gi + 1
	goto kT
bC:
	aW = jB
	gg = ch
	eQ = 154
	eR = aV
	eO = aW
	gf = gg
	eP = eQ
	jC = eR
bD:
	if eO == 0 {
		goto kW
	}
	eS = base.I32_wrap_i64(gf)
	mh = gf
kX:
	jD = eS + 1
	gh = mh + 1
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(eS+(n+1)))))
	if 245 < uint32((eT-58)&255) {
		eS = jD
		mh = gh
		goto kX
	}
	if eT&255 != 95 {
		jE = jD
		ap = gh
		aX = eT
		jF = jC
		goto bB
	}
	aW = 0
	gg = gh
	eQ = 183
	eO = aW
	gf = gg
	eP = eQ
	goto bD
kY:
	jB = 1
	goto bC
jX:
	jy = bH & 255
	if jy == 95 {
		jz = 183
		*(*int32)(unsafe.Add(a, uint32(g))) = jz
		jA = jz
		goto jY
	}
	if jy != 46 {
		jE = bG
		ap = ch
		aX = bH
		jF = aV
		goto bB
	}
	if aV != 156 {
		goto kY
	}
	jB = 0
	goto bC
kW:
	*(*int32)(unsafe.Add(a, uint32(g))) = eP
	aW = 1
	eR = eP
	eO = aW
	jC = eR
	goto bD
kP:
	switch jH - 43 {
	case 0, 2:
	default:
		W = ap
		aY = aX
		goto G
	}
	q0 = int32(*(*uint8)(unsafe.Add(a, uint32(jG+2))))
	if uint32((q0-58)&255) < 246 {
		W = ap
		aY = aX
		goto G
	}
	goto kQ
kR:
	*(*int32)(unsafe.Add(a, uint32(g))) = 154
	goto kS
kU:
	if eV&255 == 95 {
		*(*int32)(unsafe.Add(a, uint32(g))) = 183
		goto kV
	}
	W = gi
	aY = eV
	goto G
e6:
	jJ = 8559501
	goto e7
}
func Fn20972(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ab, d, f, r, ac, ad, A, i, ae, af, ag, ah, s, ai, e, aj int32
	var g, n, ak, al, B, am, an, ao, j, C, D, ap, aq, b, ar, as int32
	var at, E, F, o, c, p, q, G, H, t, I, J, h, u, K, L int32
	var N, au, av, aw, ax, ay, O, v, az, P, Q, R, aA, aB, aC, aD int32
	var S, aE, aF, T, w, U, k, V, aG, aH, W, aI, l, aJ, x, X int32
	var aK, Y, aL, aM, aN, aO, aP, Z, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var aY, aZ, y, a0 int32
	var a1, a2, z, a3, a4, a5, a6, a7, a8, a9, ba int64
	var aa float64
	var bb float32
	_, _, _ = ah, aU, aW
	ab = m.G0
	d = ab - 80
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	if r&36 != 0 {
		goto k
	}
	if r&8 != 0 {
		goto l
	}
	if r&18 == 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ac == 0 {
		goto b
	}
	ad = m.G0
	A = 16
	i = ad - A
	m.G0 = i
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(f)+8))
	af = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	ah = Fn20042(m, ae, i+8, af, ag)
	a = m.M
	a2 = *(*int64)(unsafe.Add(a, uint32(i)+8))
	m.G0 = i + A
	z = a2
f:
	s = base.I32_wrap_i64(z)
	if uint32(s&255-6) < 4294967291 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	e = Fn19983(m, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(g)+16)))
	if n&2 == 0 {
		goto g
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(g)+18)))
	if ak != 1 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(g)+12))
	j = al
d:
	if j < 4 {
		goto b
	}
	C = 8
	D = (s<<3 + C) & 255
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if uint32(j) < uint32(D*(ap|aq<<(uint(C)%32))|4) {
		goto b
	}
	b = Fn19880(m, 0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if as|at<<8 != 0 {
		goto m
	}
	if b != 0 {
		goto h
	}
	T = 7
	k = T
	V = T
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = V
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+16)))
	if aH&1 != 0 {
		goto o
	}
p:
	x = 0
	if b == x {
		y = x
		goto i
	}
	if b == 25510464 {
		y = x
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if X == 0 {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(X+aK))) = uint8(Y)
	aL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aL == Y {
		goto e
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	if aM&4 != 0 {
		goto e
	}
	aN = Fn19879(m, b)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	Z = aN
q:
	aQ = *(*int32)(unsafe.Add(a, _consts[109]))
	if aQ != 0 {
		goto r
	}
s:
	aY = *(*int32)(unsafe.Add(a, _consts[121]))
	m.T0[aY].(func(*base.Module, int32))(m, b)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	y = Z
i:
	Fn19995(m, l0, y, -1, 1, 14029)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
b:
	m.G0 = d + 80
	return
k:
	a1 = *(*int64)(unsafe.Add(a, uint32(f)))
	z = a1
	goto f
l:
	aa = *(*float64)(unsafe.Add(a, uint32(f)))
	if base.F64_gt(base.F64_abs(aa), float64(9.223372036854775e+18)) != 0 {
		goto b
	}
	z = base.I64_trunc_sat_f64_s(aa)
	goto f
a:
	return
g:
	if n&16 != 0 {
		goto t
	}
	if n&1 != 0 {
		goto b
	}
	an = Fn19987(m, g, 1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	j = an
	goto d
t:
	B = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if n&1024 == 0 {
		j = B
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	j = am + B
	goto d
h:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if w != 0 {
		goto u
	}
	U = -1
v:
	k = w
	V = U
	goto n
m:
	E = s << 1
	F = E & 255
	o = 0
w:
	c = e + o*D
	a3 = int64(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	a4 = int64(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	a5 = int64(*(*uint8)(unsafe.Add(a, uint32(c+6))))
	a6 = int64(*(*uint8)(unsafe.Add(a, uint32(c+7))))
	a7 = int64(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	a8 = int64(*(*uint8)(unsafe.Add(a, uint32(c+9))))
	a9 = int64(*(*uint8)(unsafe.Add(a, uint32(c+10))))
	ba = int64(*(*uint8)(unsafe.Add(a, uint32(c+11))))
	p = d + 44
	q = c + 12
	G = 0
x:
	H = 4
	t = *(*int32)(unsafe.Add(a, uint32(q)))
	I = 16
	J = -16711936
	h = 8
	*(*int32)(unsafe.Add(a, uint32(p-H))) = int32(uint32((t^base.I32_rotr(t, I))&J)>>(uint(h)%32)) ^ base.I32_rotr(t, h)
	u = *(*int32)(unsafe.Add(a, uint32(q+H)))
	*(*int32)(unsafe.Add(a, uint32(p))) = int32(uint32((u^base.I32_rotr(u, I))&J)>>(uint(h)%32)) ^ base.I32_rotr(u, h)
	K = G + 2
	if uint32(K) < uint32(F) {
		p = p + h
		q = q + h
		G = K
		goto x
	}
	if o == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	N = L + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(au) <= uint32(N) {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = N
	aw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ax = 32
	*(*uint8)(unsafe.Add(a, uint32(aw+L))) = uint8(ax)
j:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = a3<<48 | a4<<56 | a5<<40 | a6<<32 | a7<<24 | a8<<16 | a9<<8 + ba
	Fn19872(m, b, 8885482, d+16)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if E&255 != 0 {
		goto z
	}
A:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	R = Q + 1
	aA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(aA) <= uint32(R) {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = R
	aC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aD = 125
	*(*uint8)(unsafe.Add(a, uint32(aC+Q))) = uint8(aD)
C:
	S = o + 1
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if uint32(S) < uint32(aE|aF<<8) {
		o = S
		goto w
	}
	goto h
y:
	Fn19867(m, b, 9298503, 1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto j
z:
	O = F
	v = d + 40
D:
	bb = *(*float32)(unsafe.Add(a, uint32(v)))
	*(*float64)(unsafe.Add(a, uint32(d))) = base.F64_promote_f32(bb)
	Fn19872(m, b, 8767586, d)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	P = O - 1
	if P != 0 {
		O = P
		v = v + 4
		goto D
	}
	goto A
B:
	Fn19867(m, b, 8389010, 1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto C
u:
	U = w
	goto v
o:
	switch k - 100 {
	case 0:
		l = 8838418
		goto c
	case 1:
		goto E
	default:
	}
	W = 8589549
	if 28 < uint32(k) {
		l = W
		goto c
	}
	if int32(1)<<(uint(k)%32)&21037060 != 0 {
		l = W
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(k<<2)+uint32(_consts[132])))
	l = aI
c:
	Fn19995(m, l0, l, -1, 1, 0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto p
E:
	l = 8838729
	goto c
e:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Z = aP
	goto q
r:
	aR = *(*int32)(unsafe.Add(a, _consts[116]))
	aS = m.T0[aR].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = 25702016
	aV = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, _consts[114])) = aV - aS
	aW = 25702052
	aX = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, _consts[118])) = aX - 1
	goto s
}
func Fn21466(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var an, cu, b, cv, cw, cx, cy, ao, cz, g, cA, cB, cC, cD, ap, w int32
	var aq, cE, cF, cG, ar, G, as, cH, at, H, au, av, aw, cI, ax, cJ int32
	var I, J, cK, n, ay, cL, az, aA, aB, cM, aC, aD, aE, aF, cN, aG int32
	var K, L, cO, o, aH, cP, aI, aJ, aK, cQ, aL, aM, aN, aO, cR, aP int32
	var aQ, aR, aS, aT, aU, aV, aW, x, aX, aY, N, aZ, a0, a1, cS, a2 int32
	var O, P, cT, p, a3, cU, a4, a5, a6, cV, a7, a8, a9, ba, cW, bb int32
	var Q, R, cX, q, bc, cY, bd, be, bf, cZ, bg, bh, bi, bj, c0, bk int32
	var bl, bm, bn, bo, bp, bq, br, y, bs, bt, S, bu, bv, bw, c1, bx int32
	var T, U, by, bz, c2, i, r, bA, V, c3, bB, bC, W, X, bD, bE int32
	var c4, Y, Z, bF, bG, c5, bH, bI, bJ, bK, bL, bM, bN, bO, z, bP int32
	var bQ, aa, bR, bS, bT, c6, bU, bV, bW, bX, bY, bZ, b0, b1, A, b2 int32
	var b3, ab, b4, b5, b6, c7, b7, c8, s, c9, ac, da, b8, db, dc, dd int32
	var b9, ca, cb, de, df, cc, B, dg, dh, di, dj, j, t, C, dk, dl int32
	var dm, dn, k, D, u, v, do, dp, ad, h, E, dq, l, ae, dr, f int32
	var ds, af, cd, e, dt, du, c, dv, ce, dw, dx, dy, dz, dA, d, cf int32
	var F, ag, cg, dB, ch, dC, dD, dE, ci, dF, dG, ah int32
	var cj, ai, ck, dH, cl, cm, aj, cn, dI, co, cp, cq, ak, al, cr, am int64
	var cs, ct, dJ, dK, dL, dM, dN, dO, dP int64
	_, _, _ = c9, dc, dF
	an = 0
	cu = m.G0
	b = cu - 288
	m.G0 = b
	cv = *(*int32)(unsafe.Add(a, uint32(l0)))
	cw = *(*int32)(unsafe.Add(a, _consts[133]))
	m.T0[cw].(func(*base.Module, int32))(m, cv)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto b
	}
	cy = *(*int32)(unsafe.Add(a, _consts[134]))
	ao = m.T0[cy].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ao
	if ao == 0 {
		goto w
	}
	g = Fn27895(m, l1, 8622652)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto b
	}
	if g == 0 {
		ah = an
		goto f
	}
	cB = *(*int32)(unsafe.Add(a, uint32(g)+68))
	if cB < 0 {
		goto x
	}
	cD = Fn27882(m, g)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(g)+56))
	if cD == 0 {
		w = ap
		goto g
	}
	Fn27883(m, g)
	a = m.M
	w = ap
g:
	if w < 0 {
		goto y
	}
	aq = w
z:
	cE = Fn12035(m, aq, b+24)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto b
	}
	if cE != -1 {
		goto A
	}
B:
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(ar)
	G = b + 4
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = 4095
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(G))) = 0
C:
	as = Fn21414(m, b+4, g, b+23)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto b
	}
	if as == 0 {
		goto D
	}
E:
	Fn21905(m, b+4)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto b
	}
	ci = as
F:
	dF = Fn27885(m, g)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto b
	}
	ah = ci
f:
	m.G0 = b + 288
	return ah
b:
	return 0
w:
	ah = 27
	goto f
x:
	cC = *(*int32)(unsafe.Add(a, uint32(g)+56))
	w = cC
	goto g
y:
	*(*int32)(unsafe.Add(a, _consts[37])) = 8
	aq = -1
	goto z
A:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if cG&61440 == 16384 {
		ci = an
		goto F
	}
	goto B
D:
	at = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	H = at
G:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if base.B2i32(au != 32)&base.B2i32(au != 9) == 0 {
		goto H
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if cI == 35 {
		goto I
	}
	ax = 5
J:
	if ax == 0 {
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = cJ
	I = b + 284
	J = b + 260
	cK = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(J))) = 0
	n = 0
K:
	ay = n + cK
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	az = 32
	if cL|az != az {
		goto L
	}
	if n == 0 {
		goto M
	}
	cM = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(J))) = cM
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(I))) = ay
	aC = 0
N:
	aD = aC
O:
	if aD != 0 {
		goto a
	}
	aE = b + 284
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if cN == 32 {
		goto P
	}
	aG = 5
Q:
	if aG != 0 {
		goto a
	}
	K = b + 284
	L = b + 276
	cO = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(L))) = 0
	o = 0
R:
	aH = o + cO
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	aI = 32
	if cP|aI != aI {
		goto S
	}
	if o == 0 {
		goto T
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = cQ
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(K))) = aH
	aL = 0
U:
	aM = aL
V:
	if aM != 0 {
		goto a
	}
	aN = b + 284
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if cR == 32 {
		goto W
	}
	aP = 5
X:
	if aP != 0 {
		goto a
	}
	aQ = b + 284
	aR = b + 232
	cj = 0
	*(*int64)(unsafe.Add(a, uint32(aR))) = cj
	aS = 8
	aT = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if uint32((aU-58)&255) < 246 {
		N = aS
		goto h
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+uint32(_consts[135]))))
	if aV == 0 {
		N = aS
		goto h
	}
	aW = aV
	x = aT + 1
	ai = cj
Y:
	ck = base.I64_extend_i32_u(aW) & 15
	dH = base.I64_div_s(65535-ck, int64(10))
	if dH < ai {
		goto Z
	}
	cl = ai*10 + ck
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if uint32((aX-58)&255) < 246 {
		goto aa
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+uint32(_consts[135]))))
	if aY != 0 {
		aW = aY
		x = x + 1
		ai = cl
		goto Y
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = x
	*(*int64)(unsafe.Add(a, uint32(aR))) = cl
	N = 0
h:
	aZ = N
ab:
	if aZ != 0 {
		goto a
	}
	a0 = b + 284
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if cS == 32 {
		goto ac
	}
	a2 = 5
ad:
	if a2 != 0 {
		goto a
	}
	O = b + 284
	P = b + 252
	cT = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(P))) = 0
	p = 0
ae:
	a3 = p + cT
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	a4 = 32
	if cU|a4 != a4 {
		goto af
	}
	if p == 0 {
		goto ag
	}
	cV = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(P))) = cV
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(O))) = a3
	a7 = 0
ah:
	a8 = a7
ai:
	if a8 != 0 {
		goto a
	}
	a9 = b + 284
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if cW == 32 {
		goto aj
	}
	bb = 5
ak:
	if bb != 0 {
		goto a
	}
	Q = b + 284
	R = b + 268
	cX = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(R))) = 0
	q = 0
al:
	bc = q + cX
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	bd = 32
	if cY|bd != bd {
		goto am
	}
	if q == 0 {
		goto an
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(R))) = cZ
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(Q))) = bc
	bg = 0
ao:
	bh = bg
ap:
	if bh != 0 {
		goto a
	}
	bi = b + 284
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if c0 == 32 {
		goto aq
	}
	bk = 5
ar:
	if bk != 0 {
		goto a
	}
	bl = b + 284
	bm = b + 224
	cm = 0
	*(*int64)(unsafe.Add(a, uint32(bm))) = cm
	bn = 8
	bo = *(*int32)(unsafe.Add(a, uint32(bl)))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if uint32((bp-58)&255) < 246 {
		S = bn
		goto i
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+uint32(_consts[135]))))
	if bq == 0 {
		S = bn
		goto i
	}
	br = bq
	y = bo + 1
	aj = cm
as:
	cn = base.I64_extend_i32_u(br) & 15
	dI = base.I64_div_s(65535-cn, int64(10))
	if dI < aj {
		goto at
	}
	co = aj*10 + cn
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if uint32((bs-58)&255) < 246 {
		goto au
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+uint32(_consts[135]))))
	if bt != 0 {
		br = bt
		y = y + 1
		aj = co
		goto as
	}
au:
	*(*int32)(unsafe.Add(a, uint32(bl))) = y
	*(*int64)(unsafe.Add(a, uint32(bm))) = co
	S = 0
i:
	bu = S
av:
	if bu != 0 {
		goto a
	}
	bv = b + 284
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	if c1 == 32 {
		goto aw
	}
	bx = 5
ax:
	if bx != 0 {
		goto a
	}
	T = b + 284
	U = b + 244
	by = 17
	bz = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int64)(unsafe.Add(a, uint32(U))) = 0
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	if c2 != 34 {
		goto ay
	}
	i = bz
	r = 0
az:
	bA = i + 1
	V = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if V != 92 {
		goto aA
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if c3 == 0 {
		W = r
		X = bA
		goto j
	}
	bB = 1
	bC = r + bB
	if uint32(by) < uint32(bC) {
		Y = bB
		goto k
	}
	W = bC
	X = i + 2
j:
	bD = 1
	bE = W + bD
	if uint32(bE) <= uint32(by) {
		i = X
		r = bE
		goto az
	}
	Y = bD
k:
	Z = Y
l:
	if Z != 0 {
		goto a
	}
	bF = b + 284
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	if c5 == 32 {
		goto aB
	}
	bH = 5
aC:
	if bH != 0 {
		goto a
	}
	bI = b + 284
	bJ = b + 216
	cp = 0
	*(*int64)(unsafe.Add(a, uint32(bJ))) = cp
	bK = 8
	bL = *(*int32)(unsafe.Add(a, uint32(bI)))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	if uint32((bM-58)&255) < 246 {
		aa = bK
		goto m
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+uint32(_consts[135]))))
	if bN == 0 {
		aa = bK
		goto m
	}
	bO = bN
	z = bL + 1
	cq = cp
aD:
	ak = cq*10 + base.I64_extend_i32_u(bO)&15
	if 1 < ak {
		goto aE
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if uint32((bP-58)&255) < 246 {
		goto aF
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+uint32(_consts[135]))))
	if bQ != 0 {
		bO = bQ
		z = z + 1
		cq = ak
		goto aD
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(bI))) = z
	*(*int64)(unsafe.Add(a, uint32(bJ))) = ak
	aa = 0
m:
	bR = aa
aG:
	if bR != 0 {
		goto a
	}
	bS = b + 284
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	if c6 == 32 {
		goto aH
	}
	bU = 5
aI:
	if bU != 0 {
		goto a
	}
	bV = b + 284
	bW = b + 208
	al = 0
	*(*int64)(unsafe.Add(a, uint32(bW))) = al
	bX = 8
	bY = *(*int32)(unsafe.Add(a, uint32(bV)))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	if uint32((bZ-58)&255) < 246 {
		ab = bX
		goto n
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(bZ)+uint32(_consts[135]))))
	if b0 == 0 {
		ab = bX
		goto n
	}
	b1 = b0
	A = bY + 1
	cr = al
aJ:
	am = cr*10 + base.I64_extend_i32_u(b1)&15
	if al < am {
		goto aK
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if uint32((b2-58)&255) < 246 {
		goto aL
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b2)+uint32(_consts[135]))))
	if b3 != 0 {
		b1 = b3
		A = A + 1
		cr = am
		goto aJ
	}
aL:
	*(*int32)(unsafe.Add(a, uint32(bV))) = A
	*(*int64)(unsafe.Add(a, uint32(bW))) = am
	ab = 0
n:
	b4 = ab
aM:
	if b4 != 0 {
		goto a
	}
	b5 = b + 284
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	switch c7 - 10 {
	case 0, 3:
		goto aN
	default:
		b7 = 6
	}
aO:
	if b7 != 0 {
		goto a
	}
	cs = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cs
	c8 = m.G0
	s = c8 - 16
	m.G0 = s
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = cs
	ct = 1000000000
	c9 = Fn27713(m, 0, ct, s+8)
	a = m.M
	dJ = *(*int64)(unsafe.Add(a, uint32(s)+8))
	dK = base.I64_div_u_s(dJ, ct)
	m.G0 = s + 16
	ac = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if ac != 0 {
		goto aP
	}
aQ:
	b8 = b + 176
	db = 0
	*(*uint8)(unsafe.Add(a, uint32(b8+ac))) = uint8(db)
	dc = Fn21683(m, b8, b+168)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto b
	}
	dL = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if dL <= dK {
		goto a
	}
	b9 = b + 276
	ca = b + 268
	cb = b + 260
	de = *(*int32)(unsafe.Add(a, uint32(b)+232))
	df = *(*int32)(unsafe.Add(a, uint32(b)+224))
	cc = b + 252
	B = *(*int32)(unsafe.Add(a, uint32(cc)))
	dg = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	switch dg - 2 {
	case 0:
		goto aR
	default:
	case 6:
		goto aS
	}
o:
	j = 0
d:
	t = 0
	C = *(*int32)(unsafe.Add(a, uint32(cb)))
	dk = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	switch dk - 2 {
	case 0:
		goto aT
	default:
	case 6:
		goto aU
	}
p:
	k = 0
e:
	if k == 0 {
		e = t
		goto c
	}
	if j == 0 {
		e = t
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	u = *(*int32)(unsafe.Add(a, uint32(b9)))
	v = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	if 3 <= uint32(v) {
		goto aV
	}
	if v != 0 {
		goto q
	}
	ad = u
	h = 0
r:
	E = *(*int32)(unsafe.Add(a, uint32(ca)))
	if uint32(D) < 3 {
		l = D
		ae = E
		goto s
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if dq != 91 {
		l = D
		ae = E
		goto s
	}
	l = D - 2
	ae = E + 1
s:
	if h == 0 {
		e = t
		goto c
	}
	if l == 0 {
		e = t
		goto c
	}
	dr = *(*int32)(unsafe.Add(a, _consts[136]))
	f = m.T0[dr].(func(*base.Module, int32, int32) int32)(m, 1, h+l+58)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto b
	}
	if f == 0 {
		e = t
		goto c
	}
	af = f + 56
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if h != 0 {
		goto aW
	}
aX:
	cd = af + h + 1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = cd
	if l != 0 {
		goto aY
	}
aZ:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = k
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(df)
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(de)
	e = f
c:
	if e == 0 {
		goto a
	}
	dO = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = dO
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	dP = *(*int64)(unsafe.Add(a, uint32(b)+216))
	du = dt&254 | base.B2i32(dP != 0)
	*(*uint8)(unsafe.Add(a, uint32(e)+48)) = uint8(du)
	c = l0 + 4
	dv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 5000 <= uint32(dv) {
		goto t
	}
a0:
	d = e + 32
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	cf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cf == 0 {
		goto a1
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag = F + 12
	if F != 0 {
		goto a2
	}
	cg = c
a3:
	dB = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dB
	if F != 0 {
		goto a4
	}
	dC = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(dC)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = d
u:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cf + 1
a:
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+23)))
	if dD != 1 {
		goto C
	}
	goto E
H:
	av = H + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = av
	H = av
	goto G
I:
	*(*int32)(unsafe.Add(a, uint32(b))) = aw + 1
	ax = 0
	goto J
L:
	aA = 1
	aB = n + aA
	if uint32(aB) <= 10 {
		n = aB
		goto K
	}
	aC = aA
	goto N
M:
	aD = 2
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(aE))) = aF + 1
	aG = 0
	goto Q
S:
	aJ = 1
	aK = o + aJ
	if uint32(aK) <= 2048 {
		o = aK
		goto R
	}
	aL = aJ
	goto U
T:
	aM = 2
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(aN))) = aO + 1
	aP = 0
	goto X
Z:
	aZ = 7
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(a0))) = a1 + 1
	a2 = 0
	goto ad
af:
	a5 = 1
	a6 = p + a5
	if uint32(a6) <= 10 {
		p = a6
		goto ae
	}
	a7 = a5
	goto ah
ag:
	a8 = 2
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(a9))) = ba + 1
	bb = 0
	goto ak
am:
	be = 1
	bf = q + be
	if uint32(bf) <= 2048 {
		q = bf
		goto al
	}
	bg = be
	goto ao
an:
	bh = 2
	goto ap
aq:
	*(*int32)(unsafe.Add(a, uint32(bi))) = bj + 1
	bk = 0
	goto ar
at:
	bu = 7
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(bv))) = bw + 1
	bx = 0
	goto ax
ay:
	Z = 3
	goto l
a5:
	c4 = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(U))) = c4 + 1
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(T))) = i + 2
	Y = 0
	goto k
aA:
	if V == 0 {
		goto a6
	}
	if V == 34 {
		goto a5
	}
	W = r
	X = bA
	goto j
a6:
	Z = 4
	goto l
aB:
	*(*int32)(unsafe.Add(a, uint32(bF))) = bG + 1
	bH = 0
	goto aC
aE:
	bR = 7
	goto aG
aH:
	*(*int32)(unsafe.Add(a, uint32(bS))) = bT + 1
	bU = 0
	goto aI
aK:
	b4 = 7
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(b5))) = b6 + 1
	b7 = 0
	goto aO
aP:
	da = *(*int32)(unsafe.Add(a, uint32(b)+244))
	base.MemoryCopy(m, b+176, da, ac)
	goto aQ
aS:
	dM = *(*int64)(unsafe.Add(a, uint32(B)))
	if dM != 3543824036607063144 {
		goto o
	}
	j = 8
	goto d
aR:
	dh = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	if dh == 12648 {
		goto a7
	}
	di = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	if di == 12904 {
		goto a8
	}
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	if dj != 13160 {
		goto o
	}
	j = 32
	goto d
a7:
	j = 8
	goto d
a8:
	j = 16
	goto d
aU:
	dN = *(*int64)(unsafe.Add(a, uint32(C)))
	if dN != 3543824036607063144 {
		goto p
	}
	k = 8
	goto e
aT:
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if dl == 12648 {
		goto a9
	}
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if dm == 12904 {
		goto ba
	}
	dn = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if dn != 13160 {
		goto p
	}
	k = 32
	goto e
a9:
	k = 8
	goto e
ba:
	k = 16
	goto e
q:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(v+u-1))))
	ad = u
	h = v - base.B2i32(dp == 46)
	goto r
aV:
	do = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if do != 91 {
		goto q
	}
	ad = u + 1
	h = v - 2
	goto r
aW:
	base.MemoryCopy(m, af, ad, h)
	goto aX
aY:
	base.MemoryCopy(m, cd, ae, l)
	goto aZ
t:
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	dw = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	Fn21569(m, ce)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto b
	}
	dy = *(*int32)(unsafe.Add(a, _consts[133]))
	m.T0[dy].(func(*base.Module, int32))(m, dw)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto b
	}
	dA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 4999 < uint32(dA) {
		goto t
	}
	goto a0
a1:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	goto u
a2:
	cg = ag
	goto a3
v:
	*(*int32)(unsafe.Add(a, uint32(ag))) = d
	goto u
bb:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	goto v
a4:
	ch = *(*int32)(unsafe.Add(a, uint32(ag)))
	if ch == 0 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(ch)+8)) = d
	goto v
}
func Fn22444(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, q, k, n, aL, aM, j, o, r, aN, aO, aP, L, f, N, s int32
	var p, t, u, O, aQ, v, g, w, P, Q, R, S, T, b, U, x int32
	var V, W, X, y, z, Y, aR, Z, A, B, aa, ab, C, D, aS, ac int32
	var c, ad, ae, aT, aU, aV, af, aW, aX, aY, aZ, a0, E, ag, ah, ai int32
	var aj, F, ak, al, a1, am, an, G, ao, a2, ap, aq, ar, h, H, as int32
	var d, at, au, av, aw, ax, I, ay, az, aA, aB, i, J, aC, e, aD int32
	var aE, aF, aG, aH, K, aI, aJ, aK int32
	l = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = base.I32_div_s(q, k)
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = base.I32_div_s(aL, aM)
	o = n * j
	r = base.I32_div_s(o, int32(2))
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+20))
	if aP != 0 {
		goto c
	}
	L = 3
d:
	f = aN << (uint(L) % 32)
	if q <= 0 {
		goto b
	}
	N = f * j
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = N - s
	if p <= 0 {
		goto b
	}
	t = p & 7
	u = l
e:
	O = 2
	aQ = *(*int32)(unsafe.Add(a, uint32(l2+u<<(uint(O)%32))))
	v = aQ + s<<1
	g = int32(*(*uint16)(unsafe.Add(a, uint32(v-O))))
	if t != 0 {
		goto f
	}
	S = v
	T = p
g:
	if base.B2i32(4294967288 < uint32(s-N)) == 0 {
		goto h
	}
i:
	W = u + 1
	if W != q {
		u = W
		goto e
	}
b:
	if k <= 0 {
		goto a
	}
	if f == 0 {
		goto a
	}
	if 0 < n {
		goto j
	}
	aB = f & 7
	i = base.I32_div_s(r, o)
	J = 0
k:
	aC = *(*int32)(unsafe.Add(a, uint32(l3+J<<2)))
	if base.B2i32(uint32(f) < 8) == 0 {
		goto l
	}
	aH = aC
m:
	K = aH
	aI = aB
n:
	*(*uint16)(unsafe.Add(a, uint32(K))) = uint16(i)
	aJ = aI - 1
	if aJ != 0 {
		K = K + 2
		aI = aJ
		goto n
	}
o:
	aK = J + 1
	if aK != k {
		J = aK
		goto k
	}
a:
	return
c:
	L = l
	goto d
f:
	w = v
	P = t
p:
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(g)
	Q = w + 2
	R = P - 1
	if R != 0 {
		w = Q
		P = R
		goto p
	}
	S = Q
	T = p - t
	goto g
h:
	b = S
	U = T + 8
q:
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(b+14))) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(b+12))) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(b+10))) = uint16(g)
	x = 8
	*(*uint16)(unsafe.Add(a, uint32(b+x))) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(b+6))) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(b+4))) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(b+2))) = uint16(g)
	V = U - x
	if x < V {
		b = b + 16
		U = V
		goto q
	}
	goto i
j:
	if 0 < j {
		goto r
	}
	ar = f & 7
	h = base.I32_div_s(r, o)
	H = 0
s:
	as = *(*int32)(unsafe.Add(a, uint32(l3+H<<2)))
	if base.B2i32(uint32(f) < 8) == 0 {
		goto t
	}
	ax = as
u:
	I = ax
	ay = ar
v:
	*(*uint16)(unsafe.Add(a, uint32(I))) = uint16(h)
	az = ay - 1
	if az != 0 {
		I = I + 2
		ay = az
		goto v
	}
w:
	aA = H + 1
	if aA != k {
		H = aA
		goto s
	}
	goto a
r:
	X = j & 7
	y = l
	z = l
x:
	Y = 2
	aR = *(*int32)(unsafe.Add(a, uint32(l3+z<<(uint(Y)%32))))
	Z = 0
	A = aR
	B = Z
	aa = Z
y:
	ab = 0
	C = ab
	D = ab
z:
	aS = *(*int32)(unsafe.Add(a, uint32(l2+y<<(uint(Y)%32)+D<<2)))
	ac = aS + B<<1
	if base.B2i32(uint32(j) < 8) == 0 {
		goto A
	}
	ai = ac
	aj = C
B:
	F = ai
	ak = aj
	al = X
C:
	a1 = int32(*(*int16)(unsafe.Add(a, uint32(F))))
	am = ak + a1
	an = al - 1
	if an != 0 {
		F = F + 2
		ak = am
		al = an
		goto C
	}
	G = am
D:
	ao = D + 1
	if ao != n {
		C = G
		D = ao
		goto z
	}
	a2 = base.I32_div_s(G+r, o)
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(a2)
	ap = aa + 1
	if ap != f {
		A = A + 2
		B = j + B
		aa = ap
		goto y
	}
	aq = z + 1
	if aq != k {
		y = n + y
		z = aq
		goto x
	}
	goto a
A:
	c = ac
	ad = C
	ae = j & 2147483640
E:
	aT = int32(*(*int16)(unsafe.Add(a, uint32(c+14))))
	aU = int32(*(*int16)(unsafe.Add(a, uint32(c+12))))
	aV = int32(*(*int16)(unsafe.Add(a, uint32(c+10))))
	af = 8
	aW = int32(*(*int16)(unsafe.Add(a, uint32(c+af))))
	aX = int32(*(*int16)(unsafe.Add(a, uint32(c+6))))
	aY = int32(*(*int16)(unsafe.Add(a, uint32(c+4))))
	aZ = int32(*(*int16)(unsafe.Add(a, uint32(c+2))))
	a0 = int32(*(*int16)(unsafe.Add(a, uint32(c))))
	E = aT + (aU + (aV + (aW + (aX + (aY + (aZ + (ad + a0)))))))
	ag = c + 16
	ah = ae - af
	if ah != 0 {
		c = ag
		ad = E
		ae = ah
		goto E
	}
	if X == 0 {
		G = E
		goto D
	}
	ai = ag
	aj = E
	goto B
t:
	d = as
	at = f & -8
F:
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(h)
	*(*uint16)(unsafe.Add(a, uint32(d+14))) = uint16(h)
	*(*uint16)(unsafe.Add(a, uint32(d+12))) = uint16(h)
	*(*uint16)(unsafe.Add(a, uint32(d+10))) = uint16(h)
	au = 8
	*(*uint16)(unsafe.Add(a, uint32(d+au))) = uint16(h)
	*(*uint16)(unsafe.Add(a, uint32(d+6))) = uint16(h)
	*(*uint16)(unsafe.Add(a, uint32(d+4))) = uint16(h)
	*(*uint16)(unsafe.Add(a, uint32(d+2))) = uint16(h)
	av = d + 16
	aw = at - au
	if aw != 0 {
		d = av
		at = aw
		goto F
	}
	if ar == 0 {
		goto w
	}
	ax = av
	goto u
l:
	e = aC
	aD = f & -8
G:
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(i)
	*(*uint16)(unsafe.Add(a, uint32(e+14))) = uint16(i)
	*(*uint16)(unsafe.Add(a, uint32(e+12))) = uint16(i)
	*(*uint16)(unsafe.Add(a, uint32(e+10))) = uint16(i)
	aE = 8
	*(*uint16)(unsafe.Add(a, uint32(e+aE))) = uint16(i)
	*(*uint16)(unsafe.Add(a, uint32(e+6))) = uint16(i)
	*(*uint16)(unsafe.Add(a, uint32(e+4))) = uint16(i)
	*(*uint16)(unsafe.Add(a, uint32(e+2))) = uint16(i)
	aF = e + 16
	aG = aD - aE
	if aG != 0 {
		e = aF
		aD = aG
		goto G
	}
	if aB == 0 {
		goto o
	}
	aH = aF
	goto m
}
func Fn22449(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, q, k, n, aL, aM, j, o, r, aN, aO, aP, L, f, N, s int32
	var p, t, u, O, aQ, v, g, w, P, Q, R, S, T, b, U, x int32
	var V, W, X, y, z, Y, aR, Z, A, B, aa, ab, C, D, aS, ac int32
	var c, ad, ae, aT, aU, aV, af, aW, aX, aY, aZ, a0, E, ag, ah, ai int32
	var aj, F, ak, al, a1, am, an, G, ao, a2, ap, aq, ar, h, H, as int32
	var d, at, au, av, aw, ax, I, ay, az, aA, aB, i, J, aC, e, aD int32
	var aE, aF, aG, aH, K, aI, aJ, aK int32
	l = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = base.I32_div_s(q, k)
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = base.I32_div_s(aL, aM)
	o = n * j
	r = base.I32_div_s(o, int32(2))
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+20))
	if aP != 0 {
		goto c
	}
	L = 3
d:
	f = aN << (uint(L) % 32)
	if q <= 0 {
		goto b
	}
	N = f * j
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = N - s
	if p <= 0 {
		goto b
	}
	t = p & 7
	u = l
e:
	O = 2
	aQ = *(*int32)(unsafe.Add(a, uint32(l2+u<<(uint(O)%32))))
	v = aQ + s<<1
	g = int32(*(*uint16)(unsafe.Add(a, uint32(v-O))))
	if t != 0 {
		goto f
	}
	S = v
	T = p
g:
	if base.B2i32(4294967288 < uint32(s-N)) == 0 {
		goto h
	}
i:
	W = u + 1
	if W != q {
		u = W
		goto e
	}
b:
	if k <= 0 {
		goto a
	}
	if f == 0 {
		goto a
	}
	if 0 < n {
		goto j
	}
	aB = f & 7
	i = base.I32_div_s(r, o)
	J = 0
k:
	aC = *(*int32)(unsafe.Add(a, uint32(l3+J<<2)))
	if base.B2i32(uint32(f) < 8) == 0 {
		goto l
	}
	aH = aC
m:
	K = aH
	aI = aB
n:
	*(*uint16)(unsafe.Add(a, uint32(K))) = uint16(i)
	aJ = aI - 1
	if aJ != 0 {
		K = K + 2
		aI = aJ
		goto n
	}
o:
	aK = J + 1
	if aK != k {
		J = aK
		goto k
	}
a:
	return
c:
	L = l
	goto d
f:
	w = v
	P = t
p:
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(g)
	Q = w + 2
	R = P - 1
	if R != 0 {
		w = Q
		P = R
		goto p
	}
	S = Q
	T = p - t
	goto g
h:
	b = S
	U = T + 8
q:
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(b+14))) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(b+12))) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(b+10))) = uint16(g)
	x = 8
	*(*uint16)(unsafe.Add(a, uint32(b+x))) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(b+6))) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(b+4))) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(b+2))) = uint16(g)
	V = U - x
	if x < V {
		b = b + 16
		U = V
		goto q
	}
	goto i
j:
	if 0 < j {
		goto r
	}
	ar = f & 7
	h = base.I32_div_s(r, o)
	H = 0
s:
	as = *(*int32)(unsafe.Add(a, uint32(l3+H<<2)))
	if base.B2i32(uint32(f) < 8) == 0 {
		goto t
	}
	ax = as
u:
	I = ax
	ay = ar
v:
	*(*uint16)(unsafe.Add(a, uint32(I))) = uint16(h)
	az = ay - 1
	if az != 0 {
		I = I + 2
		ay = az
		goto v
	}
w:
	aA = H + 1
	if aA != k {
		H = aA
		goto s
	}
	goto a
r:
	X = j & 7
	y = l
	z = l
x:
	Y = 2
	aR = *(*int32)(unsafe.Add(a, uint32(l3+z<<(uint(Y)%32))))
	Z = 0
	A = aR
	B = Z
	aa = Z
y:
	ab = 0
	C = ab
	D = ab
z:
	aS = *(*int32)(unsafe.Add(a, uint32(l2+y<<(uint(Y)%32)+D<<2)))
	ac = aS + B<<1
	if base.B2i32(uint32(j) < 8) == 0 {
		goto A
	}
	ai = ac
	aj = C
B:
	F = ai
	ak = aj
	al = X
C:
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	am = ak + a1
	an = al - 1
	if an != 0 {
		F = F + 2
		ak = am
		al = an
		goto C
	}
	G = am
D:
	ao = D + 1
	if ao != n {
		C = G
		D = ao
		goto z
	}
	a2 = base.I32_div_s(G+r, o)
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(a2)
	ap = aa + 1
	if ap != f {
		A = A + 2
		B = j + B
		aa = ap
		goto y
	}
	aq = z + 1
	if aq != k {
		y = n + y
		z = aq
		goto x
	}
	goto a
A:
	c = ac
	ad = C
	ae = j & 2147483640
E:
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(c+14))))
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(c+12))))
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(c+10))))
	af = 8
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(c+af))))
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(c+6))))
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(c+4))))
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(c+2))))
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	E = aT + (aU + (aV + (aW + (aX + (aY + (aZ + (ad + a0)))))))
	ag = c + 16
	ah = ae - af
	if ah != 0 {
		c = ag
		ad = E
		ae = ah
		goto E
	}
	if X == 0 {
		G = E
		goto D
	}
	ai = ag
	aj = E
	goto B
t:
	d = as
	at = f & -8
F:
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(h)
	*(*uint16)(unsafe.Add(a, uint32(d+14))) = uint16(h)
	*(*uint16)(unsafe.Add(a, uint32(d+12))) = uint16(h)
	*(*uint16)(unsafe.Add(a, uint32(d+10))) = uint16(h)
	au = 8
	*(*uint16)(unsafe.Add(a, uint32(d+au))) = uint16(h)
	*(*uint16)(unsafe.Add(a, uint32(d+6))) = uint16(h)
	*(*uint16)(unsafe.Add(a, uint32(d+4))) = uint16(h)
	*(*uint16)(unsafe.Add(a, uint32(d+2))) = uint16(h)
	av = d + 16
	aw = at - au
	if aw != 0 {
		d = av
		at = aw
		goto F
	}
	if ar == 0 {
		goto w
	}
	ax = av
	goto u
l:
	e = aC
	aD = f & -8
G:
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(i)
	*(*uint16)(unsafe.Add(a, uint32(e+14))) = uint16(i)
	*(*uint16)(unsafe.Add(a, uint32(e+12))) = uint16(i)
	*(*uint16)(unsafe.Add(a, uint32(e+10))) = uint16(i)
	aE = 8
	*(*uint16)(unsafe.Add(a, uint32(e+aE))) = uint16(i)
	*(*uint16)(unsafe.Add(a, uint32(e+6))) = uint16(i)
	*(*uint16)(unsafe.Add(a, uint32(e+4))) = uint16(i)
	*(*uint16)(unsafe.Add(a, uint32(e+2))) = uint16(i)
	aF = e + 16
	aG = aD - aE
	if aG != 0 {
		e = aF
		aD = aG
		goto G
	}
	if aB == 0 {
		goto o
	}
	aH = aF
	goto m
}
func Fn22697(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aC, l, aD, aE, aF, aG, G, e, f, aH, b, n, g, k, H, aI int32
	var p, aJ, q, aK, o, aL, r, I, J, aM, aN, K, L, aO, s, aP int32
	var N, O, t, P, Q, aQ, aR, u, aS, aT, v, R, aU, aV, w, S int32
	var aW, aX, x, T, U, h, V, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, c, y, aY, i, z, ah, A, ai, aZ, B, C, aj, ak, a0 int32
	var al, am, an, D, d, E, F, ao, ap, aq, j, a1, a2, ar, as, at int32
	var au, a3, a4, av, aw, ax, ay, a5, a6, az, aA, a7, a8, a9, aB int32
	aC = m.G0
	l = aC - 288
	m.G0 = l
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+124))
	if aF == 8 {
		aG = *(*int32)(unsafe.Add(a, uint32(l0)+212))
		if aG == 12 {
			G = 16
		} else {
			G = 1
		}
		e = G
	} else {
		e = 1
	}
	f = aD + 4096
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	b = l2
	n = 0
	for {
		g = n + l
		k = n + aH
		H = 128
		aI = *(*int32)(unsafe.Add(a, uint32(k+H)))
		p = -64
		aJ = int32(*(*int16)(unsafe.Add(a, uint32(b-p))))
		q = aI * (e * aJ)
		aK = *(*int32)(unsafe.Add(a, uint32(k-p)))
		o = 32
		aL = int32(*(*int16)(unsafe.Add(a, uint32(b+o))))
		r = aK * (e * aL)
		I = (q + r) * 10887
		J = q * 2012
		aM = *(*int32)(unsafe.Add(a, uint32(k)))
		aN = int32(*(*int16)(unsafe.Add(a, uint32(b))))
		K = aM*(e<<13*aN) | 2048
		L = 192
		aO = *(*int32)(unsafe.Add(a, uint32(k+L)))
		s = 96
		aP = int32(*(*int16)(unsafe.Add(a, uint32(b+s))))
		N = aO * (e * aP)
		O = 5793
		t = K + N*O
		P = I - J + t
		Q = 160
		aQ = *(*int32)(unsafe.Add(a, uint32(k+Q)))
		aR = int32(*(*int16)(unsafe.Add(a, uint32(b+80))))
		u = aQ * (e * aR)
		aS = *(*int32)(unsafe.Add(a, uint32(k+o)))
		aT = int32(*(*int16)(unsafe.Add(a, uint32(b+16))))
		v = aS * (e * aT)
		R = (u + v) * 7447
		aU = *(*int32)(unsafe.Add(a, uint32(k+s)))
		aV = int32(*(*int16)(unsafe.Add(a, uint32(b+48))))
		w = aU * (e * -10033 * aV)
		S = 224
		aW = *(*int32)(unsafe.Add(a, uint32(k+S)))
		aX = int32(*(*int16)(unsafe.Add(a, uint32(b+112))))
		x = aW * (e * aX)
		T = (x + v) * 3962
		U = R - w + T
		h = 12
		*(*int32)(unsafe.Add(a, uint32(g+256))) = (P - U) >> (uint(h) % 32)
		*(*int32)(unsafe.Add(a, uint32(g))) = (P + U) >> (uint(h) % 32)
		V = -11586
		W = N*V + K
		X = r - q
		Y = W + X*O
		Z = (v - (x + u)) * 10033
		*(*int32)(unsafe.Add(a, uint32(g+S))) = (Y - Z) >> (uint(h) % 32)
		*(*int32)(unsafe.Add(a, uint32(g+o))) = (Z + Y) >> (uint(h) % 32)
		aa = (u - x) * 11409
		ab = w - aa + R
		ac = r * 8875
		ad = ac + (t - I)
		*(*int32)(unsafe.Add(a, uint32(g-p))) = (ab + ad) >> (uint(h) % 32)
		*(*int32)(unsafe.Add(a, uint32(g+L))) = (ad - ab) >> (uint(h) % 32)
		ae = aa + w + T
		af = t - ac + J
		*(*int32)(unsafe.Add(a, uint32(g+s))) = (ae + af) >> (uint(h) % 32)
		*(*int32)(unsafe.Add(a, uint32(g+Q))) = (af - ae) >> (uint(h) % 32)
		*(*int32)(unsafe.Add(a, uint32(g+H))) = (W + X*V) >> (uint(h) % 32)
		ag = n + 4
		if ag != o {
			b = b + 2
			n = ag
			continue
		}
		break
		break
	}
	c = l
	y = 0
	for {
		aY = *(*int32)(unsafe.Add(a, uint32(l3+y)))
		i = aY + l4<<1
		z = *(*int32)(unsafe.Add(a, uint32(c+20)))
		ah = 4
		A = *(*int32)(unsafe.Add(a, uint32(c+ah)))
		ai = (z + A) * 7447
		aZ = *(*int32)(unsafe.Add(a, uint32(c+12)))
		B = aZ * -10033
		C = *(*int32)(unsafe.Add(a, uint32(c+28)))
		aj = (C + A) * 3962
		ak = ai - B + aj
		a0 = *(*int32)(unsafe.Add(a, uint32(c)))
		al = a0<<13 + 65536
		am = *(*int32)(unsafe.Add(a, uint32(c+24)))
		an = 5793
		D = al + am*an
		d = 16
		E = *(*int32)(unsafe.Add(a, uint32(c+d)))
		F = *(*int32)(unsafe.Add(a, uint32(c+8)))
		ao = (E + F) * 10887
		ap = E * 2012
		aq = D + (ao - ap)
		j = 32766
		a1 = int32(*(*uint16)(unsafe.Add(a, uint32(f+int32(uint32(ak+aq)>>(uint(d)%32))&j))))
		*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(a1)
		a2 = int32(*(*uint16)(unsafe.Add(a, uint32(f+int32(uint32(aq-ak)>>(uint(d)%32))&j))))
		*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(a2)
		ar = (A - (z + C)) * 10033
		as = am*-11586 + al
		at = F - E
		au = as + at*an
		a3 = int32(*(*uint16)(unsafe.Add(a, uint32(f+int32(uint32(ar+au)>>(uint(d)%32))&j))))
		*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(a3)
		a4 = int32(*(*uint16)(unsafe.Add(a, uint32(f+int32(uint32(au-ar)>>(uint(d)%32))&j))))
		*(*uint16)(unsafe.Add(a, uint32(i)+14)) = uint16(a4)
		av = (z - C) * 11409
		aw = B - av + ai
		ax = F * 8875
		ay = ax + (D - ao)
		a5 = int32(*(*uint16)(unsafe.Add(a, uint32(f+int32(uint32(aw+ay)>>(uint(d)%32))&j))))
		*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(a5)
		a6 = int32(*(*uint16)(unsafe.Add(a, uint32(f+int32(uint32(ay-aw)>>(uint(d)%32))&j))))
		*(*uint16)(unsafe.Add(a, uint32(i)+12)) = uint16(a6)
		az = av + B + aj
		aA = D - ax + ap
		a7 = int32(*(*uint16)(unsafe.Add(a, uint32(f+int32(uint32(az+aA)>>(uint(d)%32))&j))))
		*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(a7)
		a8 = int32(*(*uint16)(unsafe.Add(a, uint32(f+int32(uint32(aA-az)>>(uint(d)%32))&j))))
		*(*uint16)(unsafe.Add(a, uint32(i)+10)) = uint16(a8)
		a9 = int32(*(*uint16)(unsafe.Add(a, uint32(f+int32(uint32(as+at*2147472062)>>(uint(d)%32))&j))))
		*(*uint16)(unsafe.Add(a, uint32(i)+8)) = uint16(a9)
		aB = y + ah
		if aB != 36 {
			c = c + 32
			y = aB
			continue
		}
		break
		break
	}
	m.G0 = l + 288
	return
}
func Fn23133(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, P, b, o, z, A, s, c, p, Q, R, S, T, U, B, V int32
	var C, W, X, Y, Z, aa, ab, D, ac, d, h, ad, t, i, ae, u int32
	var j, af, ag, ah, ai, aj, v, E, ak, F, q, e, r, al, G, am int32
	var an, k, ao, w, ap, H, I, J, g, x, aq, ar, as, at, K, L int32
	var au, N, av, y, O, l, aw int32
	var f, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int64
	var aM int64
	_, _, _ = W, Y, ah
	n = 0
	P = m.G0
	b = P - 80
	m.G0 = b
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+60)) = f
	*(*int64)(unsafe.Add(a, uint32(l3)+52)) = f
	*(*int64)(unsafe.Add(a, uint32(l3)+44)) = f
	*(*int64)(unsafe.Add(a, uint32(l3)+36)) = f
	*(*int64)(unsafe.Add(a, uint32(l3)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(l3)+20)) = f
	*(*int64)(unsafe.Add(a, uint32(l3)+12)) = f
	*(*int64)(unsafe.Add(a, uint32(l3)+4)) = f
	o = l3 + 68
	base.MemoryFill(m, o, n, int32(65))
	*(*int32)(unsafe.Add(a, uint32(l2)+3204)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	z = 4
	A = l2 + z
	s = l3 + 100
	c = l3 + z
	p = n
e:
	Q = *(*int32)(unsafe.Add(a, uint32(l2)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	S = m.T0[R].(func(*base.Module, int32, int32, int32, int32) int32)(m, l2, l1, p, b+76)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 1 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+76))
	B = Fn26645(m, b+12, l1, p, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l2)+3204))
	*(*int32)(unsafe.Add(a, uint32(l2)+3204)) = C + 1
	W = Fn26655(m, A+C<<6, B)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = Fn26647(m, B)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+3204))
	if ab < 50 {
		p = aa + p
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
g:
	d = 0
h:
	h = A + d<<6
	ad = *(*int32)(unsafe.Add(a, uint32(h)+8))
	t = int32(*(*int16)(unsafe.Add(a, uint32(h)+4)))
	if t < 0 {
		goto i
	}
	i = t >> 5
j:
	if i == 0 {
		g = d
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if t&2 != 0 {
		goto k
	}
	u = ae
l:
	j = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if j == 39 {
		goto m
	}
	if 2 <= i {
		goto n
	}
o:
	q = 0
p:
	if q == 86 {
		g = d
		goto b
	}
	e = q<<4 + 23892608
	r = q
q:
	al = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if j != al {
		goto r
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(e+16))))
	if am == j {
		goto s
	}
t:
	if r < 0 {
		g = d
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(e+4)))
	*(*uint8)(unsafe.Add(a, uint32(l3+84+k))) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(k+o))) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(k+s))) = uint8(j)
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(e+10))))
	*(*uint8)(unsafe.Add(a, uint32(k+(l3+116)))) = uint8(ao)
	w = int32(*(*int16)(unsafe.Add(a, uint32(e+8))))
	if 0 < w {
		goto u
	}
	J = w
v:
	*(*int32)(unsafe.Add(a, uint32(c+k<<2))) = base.I32_extend16_s(J)
	g = d
b:
	x = g + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	aq = *(*int32)(unsafe.Add(a, uint32(l2)+3204))
	if x < aq {
		d = x
		goto h
	}
w:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+96)))
	if ar == 0 {
		goto c
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+98)))
	if as == 0 {
		goto c
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+97)))
	if at != 0 {
		goto c
	}
	K = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+129)) = uint8(K)
	L = 115
	*(*uint8)(unsafe.Add(a, uint32(l3)+113)) = uint8(L)
	*(*uint8)(unsafe.Add(a, uint32(l3)+97)) = uint8(K)
	*(*uint8)(unsafe.Add(a, uint32(l3)+81)) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(l3)+56)) = 257
c:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+95)))
	if au == 0 {
		goto d
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+79)))
	if base.B2i32(N != 104)&base.B2i32(N != 75) == 0 {
		goto x
	}
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+126)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(l3)+110)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(l3)+94)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(l3)+78)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(l3)+44)) = l
d:
	ax = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+92))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)+84))
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)+116))
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)+124))
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = aM
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+132)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+136)) = uint8(aw)
	m.G0 = b + 80
	return
f:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+3204))
	if ac <= D {
		goto w
	}
	goto g
a:
	return
i:
	i = ad
	goto j
k:
	u = h + 6
	goto l
m:
	af = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(af)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 24307284
	Fn23134(m, l2, b+12, b+8)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = Fn26647(m, b+12)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = aj
	goto b
n:
	v = u + 2
	E = i - 1
y:
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if j != ak {
		g = d
		goto b
	}
	F = E - 1
	if F != 0 {
		v = v + 2
		E = F
		goto y
	}
	goto o
r:
	G = r + 1
	if G != 86 {
		e = e + 16
		r = G
		goto q
	}
	g = d
	goto b
s:
	an = int32(*(*int16)(unsafe.Add(a, uint32(e+26))))
	if an <= i {
		q = r + 1
		goto p
	}
	goto t
u:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(h)+8)))
	H = int32(*(*int16)(unsafe.Add(a, uint32(h)+4)))
	if H < 0 {
		goto z
	}
	I = H >> 5
A:
	J = I + w
	goto v
z:
	I = ap
	goto A
x:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+94)))
	if av != 0 {
		goto d
	}
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+126)) = uint8(y)
	O = 97
	*(*uint8)(unsafe.Add(a, uint32(l3)+110)) = uint8(O)
	*(*uint8)(unsafe.Add(a, uint32(l3)+94)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(l3)+78)) = uint8(O)
	*(*uint8)(unsafe.Add(a, uint32(l3)+132)) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(l3)+44)) = -259
	goto d
}
func Fn24380(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var P, Q, c, ay, R, az, aA, A, S, aB, h, B, G, T, U, d int32
	var aC, o, p, aD, aE, V, aF, H, W, C, X, Y, q, r, j, aG int32
	var Z, aa, I, aH, J, K, aI, L, ab, g, ac, ad, ae, i, b, af int32
	var aJ, aK, e, aL, s, aM, ag, aN, aO, aP, aQ, aR, aS, t, aT, ah int32
	var aU, aV, aW, ai, aX, aY, aZ, aj, a0, a1, u, a2, a3, k, a4, a5 int32
	var a6, a7, a8, a9, ak, N, ba, bb, l, bc, al, n, bd, be, bf, bg int32
	var am, bh, bi, bj, an, bk, bl, v, bm, ao, ap, bn, D, aq, ar, E int32
	var as, w, x, F, O, at, y, z, bo, au int32
	var f, av, aw, ax int64
	P = 0
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	if Q == P {
		goto i
	}
	d = Q
j:
	aC = m.G0
	o = aC - 16
	m.G0 = o
	p = *(*int32)(unsafe.Add(a, uint32(d)+376))
	aD = *(*int32)(unsafe.Add(a, uint32(p)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+384)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(p)+56))
	*(*int32)(unsafe.Add(a, uint32(d)+388)) = aE
	V = int32(*(*uint16)(unsafe.Add(a, uint32(p)+240)))
	if V&17 != 0 {
		H = 0
		goto g
	}
	if V&2 != 0 {
		H = p + 242
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(p)+252))
	H = aF
g:
	*(*int32)(unsafe.Add(a, uint32(d)+392)) = H
	W = 0
	*(*int32)(unsafe.Add(a, uint32(d)+360)) = W
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = W
	C = *(*int32)(unsafe.Add(a, uint32(d)+364))
	if C != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(d)+736)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+732)) = l1
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 0
	q = l4
m:
	r = *(*int32)(unsafe.Add(a, uint32(d)+736))
	j = *(*int32)(unsafe.Add(a, uint32(d)+732))
	aG = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Z = int32(*(*int16)(unsafe.Add(a, uint32(j)+4)))
	if Z < 0 {
		goto n
	}
	aa = Z >> 5
o:
	if r < aa {
		goto p
	}
	au = q
q:
	m.G0 = o + 16
	return au
i:
	c = Fn25405(m, 744)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto h
	}
	if c == 0 {
		goto r
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+380))
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+380)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+388)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+396)) = f
	A = 0
	*(*int32)(unsafe.Add(a, uint32(c)+460)) = A
	*(*int64)(unsafe.Add(a, uint32(c)+452)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+444)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+436)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+428)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+420)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+412)) = f
	*(*uint8)(unsafe.Add(a, uint32(c)+372)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+360)) = f
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(A)
	S = 40
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+376)) = l0
	*(*int32)(unsafe.Add(a, uint32(c))) = 23932468
	*(*int32)(unsafe.Add(a, uint32(c)+408)) = 301989888
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + S
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 380
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(c)+404)) = az
	*(*int64)(unsafe.Add(a, uint32(c)+732)) = f
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+396)) = aB
	h = P
	B = c + 468
s:
	if uint32(h) < 40 {
		goto t
	}
	G = 4480
u:
	if uint32(h) < 19 {
		goto v
	}
	T = G
w:
	*(*int32)(unsafe.Add(a, uint32(B-4))) = (T+h)<<13 | 455
	if h != 66 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+616)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = c + 464
	d = c
	goto j
h:
	return 0
r:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+616)) = R
	return R
t:
	G = 4430
	goto u
v:
	T = 4352
	goto w
x:
	if uint32(h+1) < 19 {
		goto y
	}
	U = G
z:
	*(*int32)(unsafe.Add(a, uint32(B))) = (U+h)<<13 + 8647
	h = h + 2
	B = B + 8
	goto s
y:
	U = 4352
	goto z
k:
	*(*int32)(unsafe.Add(a, uint32(C)+132)) = 0
	X = int32(*(*uint16)(unsafe.Add(a, uint32(C)+8)))
	if X&1 != 0 {
		goto A
	}
	Y = X & 30
B:
	*(*uint16)(unsafe.Add(a, uint32(C)+8)) = uint16(Y)
	goto l
A:
	Y = 2
	goto B
n:
	aa = aG
	goto o
p:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(d)+360)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = I
	aH = *(*int32)(unsafe.Add(a, uint32(j)+8))
	J = int32(*(*int16)(unsafe.Add(a, uint32(j)+4)))
	if J < I {
		goto C
	}
	K = J >> 5
D:
	if uint32(K) <= uint32(r) {
		i = 65535
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if J&2 != 0 {
		goto E
	}
	L = aI
F:
	ab = L + r<<1
	g = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	if g&63488 != 55296 {
		i = g
		goto a
	}
	if g&1024 == 0 {
		goto G
	}
	if r <= 0 {
		i = g
		goto a
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(ab-2))))
	if ae&64512 != 55296 {
		i = g
		goto a
	}
	i = g + ae<<10 - 56613888
a:
	b = i
H:
	if uint32(b) < 65536 {
		goto I
	}
	af = 2
J:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+736))
	*(*int32)(unsafe.Add(a, uint32(d)+736)) = af + aJ
	aK = *(*int32)(unsafe.Add(a, uint32(d)+376))
	e = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aL != 0 {
		goto K
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ah != 0 {
		goto L
	}
	if 1114112 <= uint32(b) {
		goto M
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+52))
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[137])))
	if a4 <= b {
		goto N
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[138])))
	if b&2096128 == 55296 {
		goto O
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(b)>>9)&8388604)))
	ak = a9 + int32(uint32(b)>>5)&63
P:
	N = 2
	ba = *(*int32)(unsafe.Add(a, uint32(k+ak<<(uint(N)%32)+2176)))
	bb = *(*int32)(unsafe.Add(a, uint32(a8+ba<<(uint(N)%32)+b&31<<(uint(N)%32))))
	l = bb
b:
	if l == 192 {
		goto Q
	}
	ao = d + 380
	ap = l
R:
	Fn24175(m, d, ao, b, ap, 1, o+12)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if D <= 0 {
		z = q
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ar = 0
	if D != 1 {
		goto S
	}
	at = ar
	y = q
T:
	ax = *(*int64)(unsafe.Add(a, uint32(aq+at<<3)))
	if ax == 0 {
		z = y
		goto f
	}
	if y <= 30 {
		goto U
	}
V:
	z = y + 1
f:
	bo = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if bo <= 0 {
		q = z
		goto m
	}
	au = z
	goto q
C:
	K = aH
	goto D
E:
	L = j + 6
	goto F
G:
	ac = r + 1
	if ac == K {
		i = g
		goto a
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(L+ac<<1))))
	if ad&64512 != 56320 {
		i = g
		goto a
	}
	b = g<<10 + ad - 56613888
	goto H
I:
	af = 1
	goto J
K:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(b) <= 55295 {
		goto W
	}
	if uint32(b) <= 65535 {
		goto X
	}
	if 1114112 <= uint32(b) {
		goto Y
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if aP <= b {
		goto Z
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(s+int32(uint32(b)>>10)&4194302)+uint32(_consts[139]))))
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(s+int32(uint32(b)>>4)&126+aR<<1))))
	t = b&31 + aS<<2
c:
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(s+t<<1))))
	l = aT
	goto b
W:
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(s+int32(uint32(b)>>4)&268435454))))
	t = b&31 + aM<<2
	goto c
X:
	if uint32(b) < 56320 {
		goto aa
	}
	ag = 0
ab:
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(s+ag+int32(uint32(b)>>4)&268435454))))
	t = b&31 + aN<<2
	goto c
aa:
	ag = 640
	goto ab
Y:
	aO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	t = aO + 128
	goto c
Z:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+36))
	t = aQ
	goto c
L:
	if uint32(b) <= 55295 {
		goto ac
	}
	if uint32(b) <= 65535 {
		goto ad
	}
	if 1114111 < uint32(b) {
		u = 128
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if aY <= b {
		goto ae
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(aj+int32(uint32(b)>>10)&4194302)+uint32(_consts[139]))))
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(aj+int32(uint32(b)>>4)&126+a0<<1))))
	u = b&31 + a1<<2
d:
	a2 = *(*int32)(unsafe.Add(a, uint32(ah+u<<2)))
	l = a2
	goto b
ac:
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(aU+int32(uint32(b)>>4)&268435454))))
	u = b&31 + aV<<2
	goto d
ad:
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(b) < 56320 {
		goto af
	}
	ai = 0
ag:
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(aW+ai+int32(uint32(b)>>4)&268435454))))
	u = b&31 + aX<<2
	goto d
af:
	ai = 640
	goto ag
ae:
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+36))
	u = aZ
	goto d
M:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	l = a3
	goto b
N:
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[138])))
	a6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[140])))
	a7 = *(*int32)(unsafe.Add(a, uint32(a5+a6<<2-16)))
	l = a7
	goto b
O:
	ak = int32(uint32(b)>>5) + 320
	goto P
Q:
	bc = *(*int32)(unsafe.Add(a, uint32(d)+376))
	al = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	n = *(*int32)(unsafe.Add(a, uint32(al)))
	bd = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(b) <= 55295 {
		goto ah
	}
	if uint32(b) <= 65535 {
		goto ai
	}
	if 1114111 < uint32(b) {
		v = 128
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(n)+32))
	if bi <= b {
		goto aj
	}
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(an+int32(uint32(b)>>10)&4194302)+uint32(_consts[139]))))
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(an+int32(uint32(b)>>4)&126+bk<<1))))
	v = b&31 + bl<<2
e:
	bm = *(*int32)(unsafe.Add(a, uint32(bd+v<<2)))
	ao = al
	ap = bm
	goto R
ah:
	be = *(*int32)(unsafe.Add(a, uint32(n)))
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(be+int32(uint32(b)>>4)&268435454))))
	v = b&31 + bf<<2
	goto e
ai:
	bg = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(b) < 56320 {
		goto ak
	}
	am = 0
al:
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(bg+am+int32(uint32(b)>>4)&268435454))))
	v = b&31 + bh<<2
	goto e
ak:
	am = 640
	goto al
aj:
	bj = *(*int32)(unsafe.Add(a, uint32(n)+36))
	v = bj
	goto e
S:
	E = aq
	as = ar
	w = q
am:
	av = *(*int64)(unsafe.Add(a, uint32(E)))
	if av != 0 {
		goto an
	}
	x = w
ao:
	aw = *(*int64)(unsafe.Add(a, uint32(E+8)))
	if aw != 0 {
		goto ap
	}
	F = x
aq:
	O = as + 2
	if D&2147483646 != O {
		E = E + 16
		as = O
		w = F
		goto am
	}
	if D&1 == 0 {
		z = F
		goto f
	}
	at = O
	y = F
	goto T
an:
	if w <= 30 {
		goto ar
	}
as:
	x = w + 1
	goto ao
ar:
	*(*int64)(unsafe.Add(a, uint32(l3+w<<3))) = av
	goto as
ap:
	if x <= 30 {
		goto at
	}
au:
	F = x + 1
	goto aq
at:
	*(*int64)(unsafe.Add(a, uint32(l3+x<<3))) = aw
	goto au
U:
	*(*int64)(unsafe.Add(a, uint32(l3+y<<3))) = ax
	goto V
}
func Fn24975(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var u, aC, b, v, aD, e, w, aE, aF, c, aG, aH, f, aI, aJ, aK int32
	var W, aL, aM, aN, aO, x, y, z, X, k, A, aP, Y, aQ, Z, aR int32
	var aa, ab, ac, l, B, C, aS, D, E, ad, ae, aT, g, aU, af, ag int32
	var n, ah, o, aV, aW, aX, aY, aZ, F, a0, a1, a2, G, ai, a3, a4 int32
	var a5, a6, a7, a8, aj, a9, ak, ba, bb, bc, H, I, J, p, K, bd int32
	var al, be, am, bf, an, h, q, bg, L, N, ao, ap, bh, bi, O, bj int32
	var bk, bl, r, aq, bm, bn, bo, bp, bq, P, ar, as, at, br, s, au int32
	var bs, bt, bu, bv, Q, R, t, S, bw, av, bx, by, aw, bz, bA, ax int32
	var bB, i, bC, T, U, ay, bD, j, d, bE, bF, bG, bH, bI, bJ, bK int32
	var bL, bM, V int32
	var az, aA, aB int64
	_, _, _, _, _, _, _, _ = aE, aG, aI, aS, a6, bg, bp, bC
	u = 0
	aC = m.G0
	b = aC - 208
	m.G0 = b
	v = -1
	aD = *(*int32)(unsafe.Add(a, uint32(l4)))
	if u < aD {
		V = v
		goto h
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	w = 40
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 37
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b + 93
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b + 149
	*(*uint16)(unsafe.Add(a, uint32(b)+92)) = uint16(e)
	*(*uint16)(unsafe.Add(a, uint32(b)+148)) = uint16(e)
	az = *(*int64)(unsafe.Add(a, uint32(l3)))
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	aE = Fn25397(m, b+28, base.I32_wrap_i64(aB), base.I32_wrap_i64(int64(uint64(aB)>>32)), l4)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	c = b + 84
	aG = Fn25397(m, c, base.I32_wrap_i64(aA), base.I32_wrap_i64(int64(uint64(aA)>>32)), l4)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	f = b + 140
	aI = Fn25397(m, f, base.I32_wrap_i64(az), base.I32_wrap_i64(int64(uint64(az)>>32)), l4)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = -1
	aK = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < aK {
		d = v
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	if W <= 0 {
		j = 1
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+140))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+28))
	x = 0
	y = W
	z = u
	X = u
j:
	k = int32(uint32(x+y) >> 1)
	A = *(*int32)(unsafe.Add(a, uint32(aL+k<<2)))
	aP = *(*int32)(unsafe.Add(a, uint32(A)+4))
	Y = Fn27948(m, aP, aO)
	a = m.M
	if Y == 0 {
		goto k
	}
	l = Y
	B = z
	C = X
l:
	aS = base.B2i32(l < 0)
	if l < 0 {
		goto m
	}
	D = x
n:
	if l < 0 {
		goto o
	}
	E = k
p:
	if D < E {
		x = D
		y = E
		z = B
		X = C
		goto j
	}
	ad = 1
	if C&ad == 0 {
		j = ad
		goto c
	}
	if B&1 == 0 {
		goto d
	}
q:
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+205)) = uint8(ao)
	ap = 2
	bh = *(*int32)(unsafe.Add(a, uint32(b)+140))
	bi = Fn27948(m, bh, 9204158)
	a = m.M
	if bi == ao {
		j = ap
		goto c
	}
	O = 0
	bj = *(*int32)(unsafe.Add(a, uint32(f)+52))
	if O < bj {
		goto r
	}
s:
	r = b + 8
	aq = 9204158
	*(*int32)(unsafe.Add(a, uint32(r))) = aq
	bm = Fn27955(m, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(r)))
	bo = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bp = Fn25397(m, f, bn, bo, l4)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	P = b + 24
	ar = b + 207
	as = b + 206
	at = b + 205
	br = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < br {
		goto e
	}
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(s)
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	if au <= s {
		goto e
	}
	bs = *(*int32)(unsafe.Add(a, uint32(P)+116))
	bt = *(*int32)(unsafe.Add(a, uint32(P)+60))
	bu = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Q = au
	R = 0
t:
	t = int32(uint32(Q+R) >> 1)
	S = *(*int32)(unsafe.Add(a, uint32(bv+t<<2)))
	bw = *(*int32)(unsafe.Add(a, uint32(S)+4))
	av = Fn27948(m, bw, bu)
	a = m.M
	if av != 0 {
		i = av
		goto f
	}
	bx = 1
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(bx)
	by = *(*int32)(unsafe.Add(a, uint32(S)+60))
	aw = Fn27948(m, by, bt)
	a = m.M
	if aw != 0 {
		i = aw
		goto f
	}
	bz = 1
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(bz)
	bA = *(*int32)(unsafe.Add(a, uint32(S)+116))
	ax = Fn27948(m, bA, bs)
	a = m.M
	if ax != 0 {
		i = ax
		goto f
	}
	bB = 1
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(bB)
	ay = t
u:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+205)))
	if bD != 0 {
		d = ay
		goto b
	}
	j = ap
c:
	*(*int32)(unsafe.Add(a, uint32(l4))) = j
	d = -1
b:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+148)))
	if bE != 0 {
		goto v
	}
w:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+92)))
	if bH != 0 {
		goto x
	}
i:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if bK == 0 {
		V = d
		goto h
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn25407(m, bL)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	V = d
h:
	m.G0 = b + 208
	return V
a:
	return 0
k:
	aQ = *(*int32)(unsafe.Add(a, uint32(A)+60))
	Z = Fn27948(m, aQ, aN)
	a = m.M
	if Z == 0 {
		goto y
	}
	ab = Z
	ac = z
z:
	l = ab
	B = ac
	C = 1
	goto l
y:
	aR = *(*int32)(unsafe.Add(a, uint32(A)+116))
	aa = Fn27948(m, aR, aM)
	a = m.M
	if aa != 0 {
		ab = aa
		ac = 1
		goto z
	}
	d = k
	goto b
m:
	D = k + 1
	goto n
o:
	E = y
	goto p
d:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if ae <= 0 {
		goto A
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	g = ae - 1
B:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(g+aT))))
	if 45 != aU {
		goto C
	}
	ag = g
D:
	n = ag
E:
	if 0 < n {
		goto F
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aZ = Fn27948(m, aY, 8472682)
	a = m.M
	if aZ == 0 {
		goto G
	}
	F = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if F < a0 {
		goto H
	}
I:
	G = b + 16
	ai = 8472682
	*(*int32)(unsafe.Add(a, uint32(G))) = ai
	a3 = Fn27955(m, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(G)))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a6 = Fn25397(m, c, a4, a5, l4)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
J:
	a8 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < a8 {
		d = v
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aj <= 0 {
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ak = 0
	ba = *(*int32)(unsafe.Add(a, uint32(b)+140))
	bb = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+28))
	H = ak
	I = aj
	J = ak
K:
	p = int32(uint32(H+I) >> 1)
	K = *(*int32)(unsafe.Add(a, uint32(a9+p<<2)))
	bd = *(*int32)(unsafe.Add(a, uint32(K)+4))
	al = Fn27948(m, bd, bc)
	a = m.M
	if al != 0 {
		h = al
		q = J
		goto g
	}
	be = *(*int32)(unsafe.Add(a, uint32(K)+60))
	am = Fn27948(m, be, bb)
	a = m.M
	if am != 0 {
		h = am
		q = J
		goto g
	}
	bf = *(*int32)(unsafe.Add(a, uint32(K)+116))
	an = Fn27948(m, bf, ba)
	a = m.M
	if an != 0 {
		h = an
		q = 1
		goto g
	}
	d = p
	goto b
A:
	n = -1
	goto E
C:
	af = 1
	if 2 <= g+af {
		g = g - af
		goto B
	}
	ag = -1
	goto D
F:
	ah = 0
	if ah < n {
		goto L
	}
	o = ah
M:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if o < aV {
		goto N
	}
O:
	goto J
L:
	o = n
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = o
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(aW+o))) = uint8(aX)
	goto O
G:
	j = 2
	goto c
H:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = F
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	a2 = 0
	*(*uint8)(unsafe.Add(a, uint32(a1+F))) = uint8(a2)
	goto I
P:
	if q&1 == 0 {
		goto d
	}
	goto q
g:
	bg = base.B2i32(h < 0)
	if h < 0 {
		goto Q
	}
	L = H
R:
	if h < 0 {
		goto S
	}
	N = p
T:
	if L < N {
		H = L
		I = N
		J = q
		goto K
	}
	goto P
Q:
	L = p + 1
	goto R
S:
	N = I
	goto T
r:
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = O
	bk = *(*int32)(unsafe.Add(a, uint32(f)))
	bl = 0
	*(*uint8)(unsafe.Add(a, uint32(bk+O))) = uint8(bl)
	goto s
e:
	ay = -1
	goto u
f:
	bC = base.B2i32(i < 0)
	if i < 0 {
		goto U
	}
	T = R
V:
	if i < 0 {
		goto W
	}
	U = t
X:
	if T < U {
		Q = U
		R = T
		goto t
	}
	goto e
U:
	T = t + 1
	goto V
W:
	U = Q
	goto X
v:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn25407(m, bF)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto w
x:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn25407(m, bI)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn25463(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, E, c, F, G, H, I, J, K, L, N, O, P, Q, R, l int32
	var S, n, T, U, V, W, X, Y, Z, aa, o, ab, p, ac, ad, ae int32
	var af, ag, ah, ai, aj, q, ak, r, al, am, an, ao, ap, aq, ar, as int32
	var s, at, t, f, au, av, u, aw, v, ax, ay, az, aA, d, aB, w int32
	var aC, aD, aE, x, g, aF, aG, aH, y, z, aI, aJ, aK, aL, A, B int32
	var aM, aN, aO, aP, i, j, aQ, aR, aS, C, aT, aU, aV, aW, e, k int32
	var aX, b int32
	var D int64
	h = 0
	E = m.G0
	c = E - 16
	m.G0 = c
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	if h < F {
		b = h
		goto b
	}
	if l0 != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	b = h
b:
	m.G0 = c + 16
	return b
o:
	H = Fn27948(m, l0, 8970108)
	a = m.M
	if H == 0 {
		goto p
	}
	T = Fn27948(m, l0, 8967906)
	a = m.M
	if T == 0 {
		goto q
	}
	ac = Fn27948(m, l0, 8771407)
	a = m.M
	if ac == 0 {
		goto r
	}
	al = Fn27948(m, l0, 8771375)
	a = m.M
	if al != 0 {
		goto s
	}
	am = *(*int32)(unsafe.Add(a, uint32(l2)))
	if am <= 0 {
		goto t
	}
	t = 0
u:
	f = t
d:
	if f != 0 {
		e = f
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < au {
		b = h
		goto b
	}
s:
	Fn26494(m, 0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[144]))
	if u == 0 {
		goto v
	}
	v = Fn26376(m, u, l0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, _consts[145]))
	Fn27779(m, ay)
	a = m.M
	if v != 0 {
		e = v
		goto c
	}
w:
	Fn26125(m, 14, 17480)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aA <= 0 {
		goto x
	}
	g = 0
y:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	aF = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < aF {
		goto z
	}
	Fn26494(m, 0)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, _consts[144]))
	if y != 0 {
		goto A
	}
	z = Fn26366(m, 15808, 15809, 0, l2)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[144])) = z
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < aJ {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = 16950
	aK = *(*int32)(unsafe.Add(a, _consts[144]))
	*(*int32)(unsafe.Add(a, uint32(aK)+20)) = 17481
	aL = *(*int32)(unsafe.Add(a, _consts[144]))
	A = aL
C:
	B = Fn26376(m, A, l0)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if B != 0 {
		goto D
	}
	aP = Fn27955(m, l0)
	a = m.M
	i = aP + 1
	j = Fn25405(m, i)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if j != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
B:
	aR = *(*int32)(unsafe.Add(a, _consts[145]))
	Fn27779(m, aR)
	a = m.M
	Fn25464(m, c+12)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	b = 0
	goto b
m:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if G != 0 {
		goto o
	}
	goto n
c:
	k = 0
	aX = *(*int32)(unsafe.Add(a, uint32(l2)))
	if k < aX {
		b = k
		goto b
	}
	switch l1 {
	case 0:
		goto F
	case 1:
		goto G
	case 2:
		goto H
	case 3:
		goto I
	default:
		b = k
		goto b
	}
p:
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	if I <= 0 {
		goto J
	}
	n = 0
K:
	f = n
	goto d
J:
	J = *(*int32)(unsafe.Add(a, _consts[141]))
	if J == 2 {
		goto e
	}
	K = Fn26496(m, 25706084)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto e
	}
	N = Fn25621(m, l2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[143])) = N
	Fn26125(m, 15, 17544)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, _consts[142])) = Q
	Fn26497(m, 25706084)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
f:
	S = *(*int32)(unsafe.Add(a, _consts[143]))
	n = S
	goto K
e:
	l = *(*int32)(unsafe.Add(a, _consts[142]))
	if l <= 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
	goto f
a:
	return 0
q:
	U = *(*int32)(unsafe.Add(a, uint32(l2)))
	if U <= 0 {
		goto L
	}
	p = 0
M:
	f = p
	goto d
L:
	V = *(*int32)(unsafe.Add(a, _consts[146]))
	if V == 2 {
		goto g
	}
	W = Fn26496(m, 25705756)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto g
	}
	Fn25460(m, 8967906, l2)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, _consts[147])) = Z
	Fn26497(m, 25705756)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
h:
	ab = *(*int32)(unsafe.Add(a, _consts[148]))
	p = ab
	goto M
g:
	o = *(*int32)(unsafe.Add(a, _consts[147]))
	if o <= 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	goto h
r:
	ad = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ad <= 0 {
		goto N
	}
	r = 0
O:
	f = r
	goto d
N:
	ae = *(*int32)(unsafe.Add(a, _consts[149]))
	if ae == 2 {
		goto i
	}
	af = Fn26496(m, 25705764)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		goto i
	}
	Fn25460(m, 8771407, l2)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, _consts[150])) = ai
	Fn26497(m, 25705764)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
j:
	ak = *(*int32)(unsafe.Add(a, _consts[151]))
	r = ak
	goto O
i:
	q = *(*int32)(unsafe.Add(a, _consts[150]))
	if q <= 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = q
	goto j
t:
	an = *(*int32)(unsafe.Add(a, _consts[152]))
	if an == 2 {
		goto k
	}
	ao = Fn26496(m, 25705772)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto k
	}
	Fn25460(m, 8771375, l2)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, _consts[153])) = ar
	Fn26497(m, 25705772)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
l:
	at = *(*int32)(unsafe.Add(a, _consts[154]))
	t = at
	goto u
k:
	s = *(*int32)(unsafe.Add(a, _consts[153]))
	if s <= 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = s
	goto l
v:
	aw = *(*int32)(unsafe.Add(a, _consts[145]))
	Fn27779(m, aw)
	a = m.M
	goto w
x:
	d = Fn25405(m, 64)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if d == 0 {
		goto P
	}
	D = 0
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = D
	w = 0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = w
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = D
	*(*int32)(unsafe.Add(a, uint32(d))) = 23949540
	Fn25459(m, d, l0, l2)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = Fn25620(m, d, l2)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	x = aD
Q:
	g = x
	goto y
P:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	x = 0
	goto Q
z:
	Fn25464(m, c+12)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	b = 0
	goto b
E:
	if i != 0 {
		goto R
	}
S:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	aT = *(*int32)(unsafe.Add(a, _consts[144]))
	Fn26378(m, aT, j, g, l2)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, _consts[145]))
	Fn27779(m, aV)
	a = m.M
	Fn25464(m, c+12)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if g == 0 {
		b = C
		goto b
	}
	e = g
	goto c
A:
	A = y
	goto C
D:
	aN = *(*int32)(unsafe.Add(a, _consts[145]))
	Fn27779(m, aN)
	a = m.M
	Fn25464(m, c+12)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	e = B
	goto c
R:
	base.MemoryCopy(m, j, l0, i)
	goto S
I:
	b = e + 32
	goto b
H:
	b = e + 24
	goto b
G:
	b = e + 16
	goto b
F:
	b = e + 4
	goto b
}
func Fn26249(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, G, aq, ar, as, v, e, at, Q, j, R, S, T, U, H, b int32
	var c, d, w, h, l, n, f, V, au, W, av, aw, ax, I, X, g int32
	var x, k, B, C, ay, i, az, Y, aA, J, Z, y, aa, ab, ac, aB int32
	var aC, K, aD, ad, aE, aF, ae, af, ag, L, N, ah, ai, z, D, o int32
	var aG, aH, aj, aI, A, E, ak, aJ, al, aK, am, aL, O, P, an, ao int32
	var ap, p, q, r, s, t, u int32
	_ = ay
	F = 0
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	as = m.G0
	v = as - 16
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	at = *(*int32)(unsafe.Add(a, uint32(e)+24))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+56))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(R) < uint32(j) {
		goto i
	}
	S = F
j:
	if S != 0 {
		goto k
	}
	T = F
	U = 0
l:
	H = U
	b = R
	c = aq
	d = T
	w = Q
	h = ar
	l = F
d:
	if H == 0 {
		goto m
	}
	if uint32(G) <= uint32(h) {
		goto e
	}
	if w&1024 != 0 {
		goto f
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if X&64512 != 56320 {
		goto f
	}
	g = w<<10 + X - 56613888
	x = h + 2
	k = l + 1
g:
	B = 3
	C = j - b
	ay = base.B2i32(B < C)
	if B < C {
		goto n
	}
	i = v + 12
o:
	if 65535 < g {
		goto p
	}
	J = 2
	Z = int32(uint32(g)>>12) | -32
	y = v + 14
q:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(Z)
	aa = J + i
	ab = 63
	ac = 128
	aB = g&ab | ac
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(aB)
	aC = int32(uint32(g)>>6)&ab | ac
	*(*uint8)(unsafe.Add(a, uint32(aa-1))) = uint8(aC)
	if b != i {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	ai = J + 1
	if 65536 <= g {
		goto s
	}
t:
	p = b + ai
	q = c + ai<<2
	r = k
	s = g
	t = x
	u = k
a:
	H = 0
	b = p
	c = q
	d = r
	w = s
	h = t
	l = u
	goto d
i:
	S = Q
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = 0
	T = -1
	U = 1
	goto l
p:
	if B < C {
		goto u
	}
	Y = v + 12
v:
	aA = int32(uint32(g)>>12)&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(Y)+1)) = uint8(aA)
	J = B
	Z = int32(uint32(g)>>18) | -16
	y = v + 15
	goto q
b:
	if uint32(G) <= uint32(h) {
		goto c
	}
	if uint32(b) < uint32(j) {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < az {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = w
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	goto e
m:
	if uint32(G) <= uint32(h) {
		goto b
	}
	if uint32(j) <= uint32(b) {
		goto b
	}
	n = h + 2
	f = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if uint32(f) <= 127 {
		goto w
	}
	if uint32(f) <= 2047 {
		goto x
	}
	I = d + 1
	if at == 24292556 {
		g = f
		x = n
		k = I
		goto g
	}
	if f&63488 != 55296 {
		g = f
		x = n
		k = I
		goto g
	}
	H = 1
	w = f
	h = n
	l = I
	goto d
w:
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(f)
	V = 1
	p = b + V
	q = c + 4
	r = d + V
	s = f
	t = n
	u = l
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	au = int32(uint32(f)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(au)
	W = b + 1
	if !(uint32(W) < uint32(j)) {
		aw = f&63 | 128
		*(*uint8)(unsafe.Add(a, uint32(e)+76)) = uint8(aw)
		ax = 1
		*(*uint8)(unsafe.Add(a, uint32(e)+63)) = uint8(ax)
		*(*int32)(unsafe.Add(a, uint32(l1))) = 15
		p = W
		q = c + 4
		r = d
		s = f
		t = n
		u = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	av = f&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(av)
	p = b + 2
	q = c + 8
	r = d + 1
	s = f
	t = n
	u = l
	goto a
n:
	i = b
	goto o
u:
	Y = b
	goto v
h:
	p = ao
	q = ap
	r = k
	s = g
	t = x
	u = k
	goto a
y:
	z = L
	D = N
	o = ah
z:
	if uint32(z) < uint32(j) {
		goto A
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	aj = int32(*(*int8)(unsafe.Add(a, uint32(e)+63)))
	aI = aj + 1
	*(*uint8)(unsafe.Add(a, uint32(e)+63)) = uint8(aI)
	*(*uint8)(unsafe.Add(a, uint32(aj+K))) = uint8(aH)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	A = z
	E = D
B:
	if uint32(j) <= uint32(A) {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = d
	am = 1
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(o+am))))
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(aL)
	O = A + am
	P = E + 4
D:
	an = o + 2
	if uint32(an) <= uint32(y) {
		z = O
		D = P
		o = an
		goto z
	}
	ao = O
	ap = P
	goto h
r:
	if uint32(y) < uint32(i) {
		goto E
	}
	K = e + 76
	if (i+y)&1 != 0 {
		goto F
	}
	if uint32(j) <= uint32(b) {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aF)
	ae = c + 4
	af = b + 1
H:
	if 3 < C {
		goto I
	}
	ag = v + 12
J:
	L = af
	N = ae
	ah = ag + 1
K:
	if i != y {
		goto y
	}
	ao = L
	ap = N
	goto h
E:
	p = b
	q = c
	r = k
	s = g
	t = x
	u = k
	goto a
F:
	L = b
	N = c
	ah = i
	goto K
G:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	ad = int32(*(*int8)(unsafe.Add(a, uint32(e)+63)))
	aE = ad + 1
	*(*uint8)(unsafe.Add(a, uint32(e)+63)) = uint8(aE)
	*(*uint8)(unsafe.Add(a, uint32(ad+K))) = uint8(aD)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	ae = c
	af = b
	goto H
I:
	ag = b
	goto J
s:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	goto t
A:
	*(*int32)(unsafe.Add(a, uint32(D))) = d
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(aG)
	A = z + 1
	E = D + 4
	goto B
C:
	ak = 1
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(o+ak))))
	al = int32(*(*int8)(unsafe.Add(a, uint32(e)+63)))
	aK = al + ak
	*(*uint8)(unsafe.Add(a, uint32(e)+63)) = uint8(aK)
	*(*uint8)(unsafe.Add(a, uint32(al+K))) = uint8(aJ)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	O = A
	P = E
	goto D
}
func Fn26324(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, aZ, b, a0, a1, X, a2, a3, g, h, Y, Z, aa, ab, ac, ad int32
	var o, ae, y, a4, z, af, ag, p, A, B, a5, C, D, ah, a6, ai int32
	var aj, E, ak, al, am, an, a7, a8, a9, ba, ao, bb, q, bc, ap, bd int32
	var aq, ar, as, be, F, G, at, au, r, bf, bg, bh, bi, av, bj, H int32
	var I, aw, bk, s, ax, J, ay, bl, i, az, aA, aB, aC, K, bm, bn int32
	var bo, bp, n, bq, aD, br, L, N, O, d, bs, bt, bu, bv, bw, bx int32
	var by, P, Q, aE, R, aF, aG, aH, aI, bz, S, bA, T, bB, aJ, j int32
	var U, aK, t, e, bC, bD, k, aL, aM, bE, aN, aO, bF, aP, bG, bH int32
	var aQ, bI, bJ, bK, bL, aR, u, V, aS, aT, W, v, aU, bM, f, aV int32
	var aW, aX, aY, l, bN, bO, bP, w, bQ, bR, bS, x int32
	var bT int64
	c = 0
	aZ = m.G0
	b = aZ - 192
	m.G0 = b
	a0 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if c < a0 {
		x = c
		goto e
	}
	if 0 <= l2 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	x = c
e:
	m.G0 = b + 192
	return x
k:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 8412147
	bT = *(*int64)(unsafe.Add(a, uint32(b)+124))
	*(*int64)(unsafe.Add(a, uint32(b))) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	Fn26427(m, b+132, l0, b, b+188)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = X
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if 0 < a2 {
		goto f
	}
	if X != 3 {
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	g = a3
	h = 3
l:
	if h < 0 {
		goto t
	}
	if h == 0 {
		af = 1
		goto u
	}
	Z = 1
	aa = h - Z
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	ac = g + Z
	if ab == 0 {
		g = ac
		h = aa
		goto l
	}
	ad = ac
	o = ab
	ae = aa
v:
	y = 0
	if base.I32_extend8_s(o) < y {
		z = y
		goto m
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(o)>>3)&28)+uint32(_consts[155])))
	if int32(uint32(a4)>>(uint(o)%32))&1 != 0 {
		g = ad
		h = ae
		goto l
	}
	z = y
m:
	af = z
u:
	if af == 0 {
		goto f
	}
	if 4 <= uint32(l2) {
		goto w
	}
x:
	E = 3
	if l3 == 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < ak {
		goto g
	}
	if E < l2 {
		goto y
	}
	if l2 == E {
		goto z
	}
	am = 15
A:
	an = am
B:
	*(*int32)(unsafe.Add(a, uint32(l3))) = an
g:
	w = E
n:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if bQ == 0 {
		x = w
		goto e
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn25407(m, bR)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	x = w
	goto e
r:
	if l1 != 0 {
		goto k
	}
	if l2 == 0 {
		goto k
	}
	goto s
a:
	return 0
f:
	Fn25572(m, b - -64, l0, 0, l3)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < a8 {
		l = c
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn26494(m, 25707172)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, _consts[156]))
	Fn26125(m, 13, 18009)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ao != 0 {
		goto C
	}
D:
	bd = *(*int32)(unsafe.Add(a, _consts[157]))
	Fn27779(m, bd)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ar = 95
	as = Fn27947(m, aq, ar)
	a = m.M
	be = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if be == ar {
		goto E
	}
	F = 0
F:
	if F != 0 {
		goto G
	}
H:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bi != 0 {
		goto I
	}
	av = 2
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = av
	aL = av
	aM = c
J:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aN = 95
	aO = Fn27947(m, bE, aN)
	a = m.M
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if bF == aN {
		goto K
	}
	aP = 0
L:
	if aP == 0 {
		u = aL
		V = aM
		goto h
	}
	Fn26438(m, b+8, l0, l3)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = -128
	bH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aQ = Fn26324(m, bH, l1, l2, l3)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if bJ == 0 {
		l = aQ
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn25407(m, bK)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	l = aQ
b:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if bN == 0 {
		w = l
		goto n
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn25407(m, bO)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	w = l
	goto n
t:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if Y == 0 {
		z = 1
		goto m
	}
	ad = g + 1
	o = Y
	ae = h
	goto v
w:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ag != 0 {
		goto M
	}
N:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	C = a5
	D = l1
	ah = 3
O:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(a6)
	ai = 1
	aj = ah - ai
	if aj != 0 {
		C = C + ai
		D = D + 2
		ah = aj
		goto O
	}
	goto x
M:
	p = ag
P:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if uint32((A-97)&255) < 26 {
		goto Q
	}
	B = A
R:
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(B)
	if B&255 != 0 {
		p = p + 1
		goto P
	}
	goto N
Q:
	B = A - 32
	goto R
y:
	al = 0
	*(*uint16)(unsafe.Add(a, uint32(l1+6))) = uint16(al)
	if ak == -124 {
		an = al
		goto B
	}
	goto g
z:
	am = -124
	goto A
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if 0 < aS {
		f = W
		goto p
	}
	if l2 <= W {
		f = W
		goto p
	}
	v = 0
S:
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(aT+v))))
	*(*uint16)(unsafe.Add(a, uint32(l1+v))) = uint16(aU)
	if aU != 0 {
		v = v + 2
		goto S
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b)+120))
	f = bM
p:
	if l3 == 0 {
		goto c
	}
	if f < 0 {
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aV {
		goto c
	}
	if f < l2 {
		goto T
	}
	if l2 == f {
		goto U
	}
	aX = 15
V:
	aY = aX
W:
	*(*int32)(unsafe.Add(a, uint32(l3))) = aY
c:
	l = f
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l3))) = u
	aS = u
	aT = V
	goto o
X:
	if k != 0 {
		u = k
		V = e
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aR != 0 {
		aS = aR
		aT = e
		goto o
	}
	u = k
	V = e
	goto h
I:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	K = Fn26805(m, 8581621, 24297552, b+188)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = Fn26792(m, K, 24297569, K, b+188)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+64))
	n = Fn26792(m, K, bp, bn, b+188)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if 0 < aD {
		t = aD
		e = c
		goto i
	}
	if n == 0 {
		goto Y
	}
	br = *(*int32)(unsafe.Add(a, uint32(n)+108))
	L = br
Z:
	if L <= 0 {
		j = c
		goto j
	}
	N = 0
	O = c
aa:
	d = Fn26779(m, n, N, 0, b+188)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bt
	bu = Fn26794(m, d, 8615025, 0, b+8)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 0 < bw {
		goto ab
	}
	P = bu
	Q = 24297372
ac:
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	if R == 0 {
		goto ad
	}
	aF = 2
	if aE == R {
		P = P + aF
		Q = Q + aF
		goto ac
	}
ad:
	aG = R - aE
	if O != 0 {
		goto ae
	}
	aH = 1
af:
	if aH == 0 {
		T = O
		goto q
	}
	aI = Fn26794(m, d, 8893217, b+120, b+188)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if aG == 0 {
		T = aI
		goto q
	}
	S = aI
ag:
	if d == 0 {
		j = S
		goto j
	}
	Fn26767(m, d)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	j = S
j:
	U = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if 0 < U {
		t = U
		e = j
		goto i
	}
	if j != 0 {
		t = U
		e = j
		goto i
	}
	aK = 2
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aK
	t = aK
	e = 0
i:
	if n != 0 {
		goto ah
	}
	k = t
ai:
	if k <= 0 {
		goto X
	}
	aL = k
	aM = e
	goto J
aj:
	bj = *(*int32)(unsafe.Add(a, _consts[157]))
	Fn27779(m, bj)
	a = m.M
	H = q + 4
	I = 0
ak:
	aw = I + 2
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(H+I))))
	if bk != 0 {
		I = aw
		goto ak
	}
	if (aw-2)>>1 < l2 {
		goto al
	}
am:
	J = 0
an:
	ay = J + 2
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(H+J))))
	if bl != 0 {
		J = ay
		goto an
	}
	i = (ay - 2) >> 1
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = i
	if l3 == 0 {
		goto d
	}
	if i < 0 {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < az {
		goto d
	}
	if i < l2 {
		goto ao
	}
	if l2 == i {
		goto ap
	}
	aB = 15
aq:
	aC = aB
ar:
	*(*int32)(unsafe.Add(a, uint32(l3))) = aC
d:
	l = i
	goto b
C:
	q = ao
as:
	bc = Fn27948(m, a9, q+12)
	a = m.M
	if bc == 0 {
		goto aj
	}
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if ap != 0 {
		q = ap
		goto as
	}
	goto D
E:
	F = as
	goto F
G:
	G = b - -64
	at = F - aq
	au = 0
	if au < at {
		goto at
	}
	r = au
au:
	bf = *(*int32)(unsafe.Add(a, uint32(G)+52))
	if r < bf {
		goto av
	}
aw:
	goto H
at:
	r = at
	goto au
av:
	*(*int32)(unsafe.Add(a, uint32(G)+52)) = r
	bg = *(*int32)(unsafe.Add(a, uint32(G)))
	bh = 0
	*(*uint8)(unsafe.Add(a, uint32(bg+r))) = uint8(bh)
	goto aw
al:
	s = 0
ax:
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(H+s))))
	*(*uint16)(unsafe.Add(a, uint32(l1+s))) = uint16(ax)
	if ax != 0 {
		s = s + 2
		goto ax
	}
	goto am
ao:
	aA = 0
	*(*uint16)(unsafe.Add(a, uint32(l1+i<<1))) = uint16(aA)
	if az == -124 {
		aC = aA
		goto ar
	}
	goto d
ap:
	aB = -124
	goto aq
Y:
	L = 0
	goto Z
ay:
	j = T
	goto j
q:
	if d != 0 {
		goto az
	}
aA:
	aJ = N + 1
	if L != aJ {
		N = aJ
		O = T
		goto aa
	}
	goto ay
ab:
	bx = Fn26794(m, d, 8893217, b+120, b+188)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	S = bx
	goto ag
ae:
	aH = aG
	goto af
az:
	Fn26767(m, d)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto aA
ah:
	Fn26767(m, n)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b)+188))
	k = bD
	goto ai
K:
	aP = aO
	goto L
T:
	aW = 0
	*(*uint16)(unsafe.Add(a, uint32(l1+f<<1))) = uint16(aW)
	if aV == -124 {
		aY = aW
		goto W
	}
	goto c
U:
	aX = -124
	goto V
}
func Fn26644(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var C, at, c, D, t, f, u, b, au, E, F, r, av, v, aw, ax int32
	var i, ay, j, az, aA, G, w, x, H, aB, I, aC, l, d, k, y int32
	var z, s, J, K, g, L, N, O, n, P, aD, Q, R, S, aE, aF int32
	var aG, T, U, o, aH, V, aI, aJ, W, aK, aL, X, Y, Z, aM, aN int32
	var aO, aP, aa, aQ, aR, ab, aS, aT, h, aU, ac, p, ad, ae, af, ag int32
	var aV, aW, aX, aY, q, ah, ai, aj, ak, al, am, an, ao, A, ap, aq int32
	var ar, as, aZ, B, a0, e int32
	_, _ = aI, aS
	C = 0
	at = m.G0
	c = at - 80
	m.G0 = c
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if D&17 != 0 {
		e = l0
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = base.I32_extend16_s(D)
	u = f >> 5
	if f < 0 {
		goto n
	}
	b = u
o:
	if l5 != 0 {
		goto p
	}
	if f&8 == 0 {
		goto q
	}
	if l1 == 0 {
		goto r
	}
	if 0 <= l1 {
		goto s
	}
	if b <= l2 {
		B = C
		goto f
	}
	j = C
e:
	if j == b {
		goto t
	}
	if l3 == 0 {
		goto u
	}
	w = l3 + l4<<1
	if 0 <= l5 {
		l = w
		d = l5
		k = f
		y = t
		z = u
		goto g
	}
	x = 0
v:
	H = x + 2
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(w+x))))
	if aB != 0 {
		x = H
		goto v
	}
	I = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = w
	d = (H - 2) >> 1
	k = I
	y = aC
	z = I >> 5
g:
	if k < 0 {
		goto w
	}
	s = z
x:
	if j < s {
		goto y
	}
	J = s
z:
	K = 0
	if K <= j {
		goto A
	}
	g = K
B:
	L = s - g
	if l2 < L {
		goto C
	}
	N = L
D:
	O = 0
	if O <= l2 {
		goto E
	}
	n = O
F:
	P = b - n
	if P^2147483647 < d {
		goto G
	}
	T = l0 + 6
	U = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k&2 != 0 {
		goto H
	}
	o = U
I:
	if k&25 != 0 {
		goto c
	}
	if k&4 != 0 {
		goto J
	}
	V = 1
K:
	if V == 0 {
		goto c
	}
	if uint32(l+d<<1) <= uint32(o) {
		goto c
	}
	if uint32(o+b<<1) <= uint32(l) {
		goto c
	}
	aI = Fn26634(m, c+16, l, d)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(c)+20)))
	if W&1 != 0 {
		goto L
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if W&2 != 0 {
		goto M
	}
	aa = aP
N:
	aQ = Fn26644(m, l0, g, n, aa, 0, d)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	ab = aQ
O:
	aS = Fn26647(m, c+16)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	e = ab
a:
	m.G0 = c + 80
	return e
n:
	b = t
	goto o
f:
	a0 = f&14 | B<<5
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(a0)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = B
	e = l0
	goto a
p:
	j = l1
	goto e
q:
	j = l1
	goto e
r:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l2 < b {
		goto P
	}
	E = b
Q:
	F = 0
	if F <= l2 {
		goto R
	}
	r = F
S:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = au - r
	av = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = av + r<<1
	v = b - r
	if v <= 1023 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
	ax = f | 65504
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(ax)
	e = l0
	goto a
P:
	E = l2
	goto Q
R:
	r = E
	goto S
T:
	aw = f&14 | v<<5
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(aw)
	e = l0
	goto a
s:
	if l1 < b {
		goto U
	}
	i = b
V:
	if l2 < b-i {
		j = i
		goto e
	}
	if i <= 1023 {
		B = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	ay = f | 65504
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(ay)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i
	e = l0
	goto a
U:
	i = l1
	goto V
t:
	az = Fn26628(m, l0, l3, l4, l5)
	a = m.M
	aA = m.ExcPending
	if aA == 0 {
		e = az
		goto a
	}
b:
	return 0
u:
	G = 0
	l = G
	d = G
	k = f
	y = t
	z = u
	goto g
w:
	s = y
	goto x
y:
	J = j
	goto z
A:
	g = J
	goto B
C:
	N = l2
	goto D
E:
	n = N
	goto F
G:
	if k&4 == 0 {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Q = aD - 4
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = R - S
	if R != S {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn25407(m, aE-4)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
h:
	aG = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(aG)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	e = l0
	goto a
H:
	o = T
	goto I
c:
	h = P + d
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if aU&2 == 0 {
		p = o
		goto i
	}
	if h < 30 {
		p = o
		goto i
	}
	if b <= 0 {
		goto j
	}
	ac = b << 1
	if ac == 0 {
		goto j
	}
	base.MemoryCopy(m, c+16, o, ac)
j:
	p = c + 16
i:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	ad = 2147483637
	ae = h>>2 + 128
	if ad-h < ae {
		goto W
	}
	af = ae + h
X:
	ag = 0
	aV = Fn26635(m, l0, h, af, ag, c+12, ag)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	if aV == 0 {
		e = l0
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if aY&2 != 0 {
		goto Y
	}
	q = aX
Z:
	if p != q {
		goto aa
	}
	if d == n {
		goto d
	}
	ak = g + n
	al = b - ak
	if al <= 0 {
		goto d
	}
	am = ak
	an = al
ab:
	ao = an << 1
	if ao == 0 {
		goto d
	}
	A = 1
	base.MemoryCopy(m, q+g<<(uint(A)%32)+d<<(uint(A)%32), p+am<<(uint(A)%32), ao)
d:
	if d <= 0 {
		goto k
	}
	ap = d << 1
	if ap == 0 {
		goto k
	}
	base.MemoryCopy(m, q+g<<1, l, ap)
k:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if h <= 1023 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	ar = aq | -32
ad:
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(ar)
	as = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if as == 0 {
		e = l0
		goto a
	}
	Fn25407(m, as)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	e = l0
	goto a
J:
	aH = *(*int32)(unsafe.Add(a, uint32(U-4)))
	V = base.B2i32(aH == 1)
	goto K
L:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if aK&4 == 0 {
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	X = aL - 4
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = Y - Z
	if Y != Z {
		goto l
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn25407(m, aM-4)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
l:
	aO = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(aO)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	ab = l0
	goto O
M:
	aa = c + 22
	goto N
W:
	af = ad
	goto X
Y:
	q = T
	goto Z
aa:
	if g <= 0 {
		goto m
	}
	ah = g << 1
	if ah == 0 {
		goto m
	}
	base.MemoryCopy(m, q, p, ah)
m:
	ai = g + n
	aj = b - ai
	if 0 < aj {
		am = ai
		an = aj
		goto ab
	}
	goto d
ac:
	ar = aq&31 | h<<5
	goto ad
}
