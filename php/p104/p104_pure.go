//go:build !arm64 && !amd64

package p104

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p103"
	"unsafe"
)

func Fn360(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	W = Fn11261(m)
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
	Fn9582(m, c, 8396824, 9, w)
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
	Fn9582(m, c, 8829153, 10, x)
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
	Fn9582(m, c, 9089034, 9, y)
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
	Fn9582(m, c, 8698997, 12, z)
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
	k = Fn9474(m)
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
	Fn10039(m, p, al, am, b+112, 3, b - -64, B, B)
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
	aK = Fn11649(m, b+112)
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
	aN = Fn12417(m, l2, aM+16)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	n = aN
c:
	Fn11805(m, b - -64)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	Fn11805(m, b+80)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Fn11805(m, c)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	Fn11805(m, b+112)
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
	Fn379(m, l2, 9348489, b)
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
	f = Fn28022(m, l1)
	a = m.M
	g = Fn9490(m, f&-8+24)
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
	h = Fn28022(m, l0)
	a = m.M
	i = Fn9490(m, h&-8+24)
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
	Fn9578(m, c, 8396824, 9)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto o
p:
	Fn9578(m, c, 8829153, 10)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto q
r:
	Fn9578(m, c, 9089034, 9)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto s
t:
	Fn9578(m, c, 8698997, 12)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto u
x:
	as = *(*int32)(unsafe.Add(a, _consts[6]))
	at = *(*int32)(unsafe.Add(a, _consts[7]))
	l = Fn11512(m, b+112, 0, as, at)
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
	j = Fn12660(m, 0)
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
	aI = Fn12414(m, j, 0)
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
	Fn379(m, l2, 8924836, b+C)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
D:
	Fn9634(m, 25528284, b+48)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	d = Fn9629(m, b+48, 0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	e = Fn10026(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	D = 16
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d + D
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + D
	Fn11880(m, 8702037, b+32)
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
	Fn9443(m, e)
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
	Fn9443(m, d)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
e:
	Fn11805(m, b+48)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
G:
	Fn28045(m, e)
	a = m.M
	goto d
H:
	Fn28045(m, d)
	a = m.M
	goto e
E:
	aG = Fn382(m, l)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	q = 0
	goto F
y:
	J = 0
	Fn379(m, l2, 9318269, J)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	n = J
	goto c
}
func Fn890(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = Fn894(m, l, X)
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
func Fn1240(m *base.Module, l0 int32, l1 int32) {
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
	a3 = Fn9565(m, a2, 8556836, d+-48)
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
	af = Fn1554(m, ad, ba, d+-4, d+-8)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if af == 0 {
		goto x
	}
	Fn1206(m, af, 1)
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
	Fn11878(m, 0, 9036108, b)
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
	au = 9909848
D:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(au)+9)))
	av = Fn1555(m, aq+16, d+-4, d+-8, J, ar)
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
	X = Fn12324(m, u, -1, aW)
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
	Z = Fn12549(m, c, b6)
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
	Fn1543(m, b9)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
o:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cc = Fn12555(m, c, cb, s)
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
	Fn1206(m, a1, f)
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
	ag = Fn28022(m, E)
	a = m.M
	ah = 0
	if ah < ag {
		goto M
	}
	ai = ah
N:
	aj = ai
O:
	be = Fn1350(m, bd+8, E, aj, ad)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+60))
	g = Fn1561(m, c, be, bg, a9)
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
	an = 8894451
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
	Fn1206(m, 11, 1)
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
	Fn9543(m, 2)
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
	ci = Fn12534(m, c, B, ch, s)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	f = h
	goto c
q:
	ce = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Fn12548(m, ce, c)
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
	L = Fn12550(m, c, u, e)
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
	Fn1543(m, bC)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
r:
	N = *(*int32)(unsafe.Add(a, uint32(b)+56))
	az = 8527647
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
	aF = 9213899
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
	bQ = Fn12471(m, c, s, aO)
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
	b3 = Fn12689(m, s)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b3
	f = h
	goto c
k:
	k = Fn12547(m, c, e)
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
	bZ = Fn1557(m, c, e, d+-12, bY)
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
	aC = 8527647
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
	bN = Fn12692(m, y, aM)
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
	aT = Fn1556(m, c, bW)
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
func Fn1360(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aZ, b, a0, w, Z, x, aa, y, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var z, a9, ab, f, j, ac, ba, bb, bc, ad, bd, ae, be, af, ag, k int32
	var bf, bg, ah, A, l, ai, aj, B, bh, ak, C, bi, bj, D, bk, bl int32
	var bm, bn, bo, al, bp, am, an, d, E, bq, br, g, n, ao, bs, bt int32
	var bu, ap, bv, aq, bw, ar, as, o, bx, by, at, F, p, au, av, G int32
	var bz, aw, H, bA, bB, I, bC, bD, bE, bF, bG, ax, bH, J, ay, az int32
	var c, bI, K, bJ, bK, h, q, aA, bL, bM, bN, aB, bO, aC, bP, aD int32
	var aE, r, bQ, bR, aF, L, s, aG, aH, N, bS, aI, O, bT, bU, P int32
	var bV, bW, bX, bY, bZ, aJ, b0, Q, aK, e, R, b1, b2, i, t, aL int32
	var b3, b4, b5, aM, b6, aN, b7, aO, aP, u, b8, b9, aQ, S, v, aR int32
	var aS, T, ca, aT, U, cb, cc, V, cd, ce, cf, cg, ch, aU, ci, W int32
	var aV, cj, aW, X, aX, Y, aY, ck, cl int32
	_, _, _, _ = bm, bE, bX, cf
	aZ = m.G0
	b = aZ - 80
	m.G0 = b
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	switch a0 - 1 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
b:
	m.G0 = b + 80
	return
z:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if a5 != 0 {
		goto g
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if a6 != 0 {
		goto g
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if a7 == a8 {
		goto b
	}
g:
	z = 0
	Fn11260(m, b+8, z, z, z)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 0
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if ab == 0 {
		goto h
	}
	f = b + 8
	j = base.I32_rotl(ab, int32(29))
	ac = 0
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ba&4 != 0 {
		goto B
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)+16))
	be = *(*int32)(unsafe.Add(a, uint32(f)+12))
	af = *(*int32)(unsafe.Add(a, uint32(ae+(be|j)<<2)))
	if af == -1 {
		A = ac
		goto c
	}
	ag = af
C:
	k = ag + ae
	bf = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if bf != j {
		goto i
	}
	bg = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if bg != 0 {
		goto i
	}
	l = k
j:
	if l == 0 {
		goto D
	}
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if al == bp {
		goto h
	}
	am = al
E:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = am
h:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if an != 0 {
		goto F
	}
G:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if az == 0 {
		goto k
	}
	c = az
l:
	bI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bI != 1 {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if K == 0 {
		goto n
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bJ == K {
		goto H
	}
	h = b + 8
	q = base.I32_rotl(K, int32(29))
	aA = 0
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if bL&4 != 0 {
		goto I
	}
	aC = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(aC+(bP|q)<<2)))
	if aD == -1 {
		L = aA
		goto d
	}
	aE = aD
J:
	r = aE + aC
	bQ = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if bQ != q {
		goto o
	}
	bR = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if bR != 0 {
		goto o
	}
	s = r
p:
	if s == 0 {
		goto K
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(s)))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if aJ == b0 {
		goto n
	}
	Q = aJ
q:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = Q
n:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aK != 0 {
		goto L
	}
M:
	cj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if cj != 1 {
		goto m
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aW != 0 {
		c = aW
		goto l
	}
m:
	X = c
N:
	aX = *(*int32)(unsafe.Add(a, uint32(X)+24))
	if aX != 0 {
		c = aX
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)+20))
	if Y == l1 {
		goto k
	}
	if Y != 0 {
		X = Y
		goto N
	}
	aY = 0
	Fn11878(m, aY, 9225340, aY)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
k:
	Fn11320(m, b+8)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto b
A:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if w == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if Z != 0 {
		goto O
	}
	x = 9357320
P:
	aa = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if aa != 0 {
		goto Q
	}
	y = 9357320
R:
	a1 = Fn28022(m, y)
	a = m.M
	a2 = Fn28022(m, x)
	a = m.M
	a3 = Fn1352(m, l0, y, a1, x, a2)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = a3
	goto b
O:
	x = Z
	goto P
Q:
	y = aa
	goto R
a:
	return
c:
	l = A
	goto j
B:
	bb = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(j) < uint32(bb) {
		goto S
	}
T:
	l = 0
	goto j
S:
	bc = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ad = bc + j<<4
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+8)))
	if bd != 0 {
		A = ad
		goto c
	}
	goto T
U:
	A = ac
	goto c
i:
	ah = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if ah != -1 {
		ag = ah
		goto C
	}
	goto U
D:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if aj != 0 {
		goto V
	}
	B = 9357320
W:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ak = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if ak != 0 {
		goto X
	}
	C = 9357320
Y:
	bi = Fn28022(m, C)
	a = m.M
	bj = Fn28022(m, B)
	a = m.M
	D = Fn1352(m, bh, C, bi, B, bj)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	bm = Fn11307(m, b+8, base.I32_rotl(bl, int32(29)), b - -64)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bo
	am = D
	goto E
V:
	B = aj
	goto W
X:
	C = ak
	goto Y
F:
	d = an
Z:
	E = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if E == 0 {
		goto r
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bq == E {
		goto aa
	}
	g = b + 8
	n = base.I32_rotl(E, int32(29))
	ao = 0
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if bs&4 != 0 {
		goto ab
	}
	aq = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+(bw|n)<<2)))
	if ar == -1 {
		F = ao
		goto e
	}
	as = ar
ac:
	o = as + aq
	bx = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if bx != n {
		goto s
	}
	by = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if by != 0 {
		goto s
	}
	p = o
t:
	if p == 0 {
		goto ad
	}
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	bH = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if ax == bH {
		goto r
	}
	J = ax
u:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = J
r:
	ay = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if ay != 0 {
		d = ay
		goto Z
	}
	goto G
aa:
	br = *(*int32)(unsafe.Add(a, uint32(b)+56))
	J = br
	goto u
e:
	p = F
	goto t
ab:
	bt = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(n) < uint32(bt) {
		goto ae
	}
af:
	p = 0
	goto t
ae:
	bu = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ap = bu + n<<4
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+8)))
	if bv != 0 {
		F = ap
		goto e
	}
	goto af
ag:
	F = ao
	goto e
s:
	at = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if at != -1 {
		as = at
		goto ac
	}
	goto ag
ad:
	au = *(*int32)(unsafe.Add(a, uint32(d)+36))
	av = *(*int32)(unsafe.Add(a, uint32(au)+8))
	if av != 0 {
		goto ah
	}
	G = 9357320
ai:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aw = *(*int32)(unsafe.Add(a, uint32(au)+12))
	if aw != 0 {
		goto aj
	}
	H = 9357320
ak:
	bA = Fn28022(m, H)
	a = m.M
	bB = Fn28022(m, G)
	a = m.M
	I = Fn1352(m, bz, H, bA, G, bB)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	bE = Fn11307(m, b+8, base.I32_rotl(bD, int32(29)), b - -64)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	bG = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bG
	J = I
	goto u
ah:
	G = av
	goto ai
aj:
	H = aw
	goto ak
H:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Q = bK
	goto q
d:
	s = L
	goto p
I:
	bM = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(q) < uint32(bM) {
		goto al
	}
am:
	s = 0
	goto p
al:
	bN = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aB = bN + q<<4
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+8)))
	if bO != 0 {
		L = aB
		goto d
	}
	goto am
an:
	L = aA
	goto d
o:
	aF = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if aF != -1 {
		aE = aF
		goto J
	}
	goto an
K:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	if aH != 0 {
		goto ao
	}
	N = 9357320
ap:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aI = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	if aI != 0 {
		goto aq
	}
	O = 9357320
ar:
	bT = Fn28022(m, O)
	a = m.M
	bU = Fn28022(m, N)
	a = m.M
	P = Fn1352(m, bS, O, bT, N, bU)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	bX = Fn11307(m, b+8, base.I32_rotl(bW, int32(29)), b - -64)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bZ
	Q = P
	goto q
ao:
	N = aH
	goto ap
aq:
	O = aI
	goto ar
L:
	e = aK
as:
	R = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if R == 0 {
		goto v
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if b1 == R {
		goto at
	}
	i = b + 8
	t = base.I32_rotl(R, int32(29))
	aL = 0
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if b3&4 != 0 {
		goto au
	}
	aN = *(*int32)(unsafe.Add(a, uint32(i)+16))
	b7 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+(b7|t)<<2)))
	if aO == -1 {
		S = aL
		goto f
	}
	aP = aO
av:
	u = aP + aN
	b8 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if b8 != t {
		goto w
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if b9 != 0 {
		goto w
	}
	v = u
x:
	if v == 0 {
		goto aw
	}
	aU = *(*int32)(unsafe.Add(a, uint32(v)))
	ci = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if aU == ci {
		goto v
	}
	W = aU
y:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = W
v:
	aV = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if aV != 0 {
		e = aV
		goto as
	}
	goto M
at:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	W = b2
	goto y
f:
	v = S
	goto x
au:
	b4 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if uint32(t) < uint32(b4) {
		goto ax
	}
ay:
	v = 0
	goto x
ax:
	b5 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aM = b5 + t<<4
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+8)))
	if b6 != 0 {
		S = aM
		goto f
	}
	goto ay
az:
	S = aL
	goto f
w:
	aQ = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if aQ != -1 {
		aP = aQ
		goto av
	}
	goto az
aw:
	aR = *(*int32)(unsafe.Add(a, uint32(e)+36))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	if aS != 0 {
		goto aA
	}
	T = 9357320
aB:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aT = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	if aT != 0 {
		goto aC
	}
	U = 9357320
aD:
	cb = Fn28022(m, U)
	a = m.M
	cc = Fn28022(m, T)
	a = m.M
	V = Fn1352(m, ca, U, cb, T, cc)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(e)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	cf = Fn11307(m, b+8, base.I32_rotl(ce, int32(29)), b - -64)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = V
	ch = *(*int32)(unsafe.Add(a, uint32(e)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ch
	W = V
	goto y
aA:
	T = aS
	goto aB
aC:
	U = aT
	goto aD
}
func Fn1694(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var A, h, ab, e, n, g, f, i, ac, ad, ae, B, o, C, af, ag int32
	var p, D, d, ah, ai, aj, E, q, ak, al, am, an, F, G, r, ao int32
	var ap, s, aq, H, ar, j, I, J, b, t, K, L, as, at, c, N int32
	var O, au, P, av, u, Q, aw, v, R, S, k, w, ax, ay, T, U int32
	var az, V, aA, x, W, aB, y, X, Y, l, z, aC, aD, Z, aE, aF int32
	var aG, aH, aI int32
	var aa int64
	var aJ float32
	var aK float64
	A = l3
	h = l4
	ab = m.G0
	e = ab - 32
	m.G0 = e
	n = l0 + l1*12
	g = n + 180
	f = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	i = *(*int32)(unsafe.Add(a, uint32(n)+180))
	ac = *(*int32)(unsafe.Add(a, uint32(n)+184))
	if i != ac {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)+8))
	B = 1
	if i != 0 {
		goto h
	}
	o = B
i:
	C = Fn9495(m, ae, o, 24, 0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = C
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	p = ag
	D = C
j:
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	d = D + p*24
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aa
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l5
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(h)
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(A)
	ah = Fn9499(m, l2)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ah
	switch h - 1 {
	case 0, 5:
		goto k
	case 1:
		goto l
	case 2, 3, 4, 7, 8, 9, 10, 11:
		goto m
	case 6:
		goto n
	default:
	}
	am = 7
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(am)
k:
	if l5 == 0 {
		goto c
	}
n:
	if uint32(l7) < uint32(l5) {
		goto o
	}
	if l6 == 0 {
		goto d
	}
	if A == 37500 {
		goto p
	}
	r = l5
q:
	ao = Fn9500(m, l6, r)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ao
c:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = int32(int64(aI) | int64(int32(1)<<(uint(l1)%32)))
r:
	m.G0 = e + 32
	return
g:
	ad = *(*int32)(unsafe.Add(a, uint32(g)+8))
	p = i
	D = ad
	goto j
h:
	o = i << (uint(B) % 32)
	goto i
b:
	return
e:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	aG = Fn9499(m, 9357320)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aG
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	aE = Fn9499(m, 9357320)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aE
	goto c
m:
	if l5 == 0 {
		goto c
	}
	s = d + 16
	aq = base.B2i32(l5 == 1)
	if l5 == 1 {
		goto f
	}
	H = Fn9504(m, l5, 8, 0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = H
	if H != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	goto r
l:
	if uint32(l7) < uint32(l5) {
		goto s
	}
	if l6 == 0 {
		goto e
	}
	E = Fn28008(m, l6, 0, l5)
	a = m.M
	if E != 0 {
		goto t
	}
	q = l5
u:
	ak = Fn9500(m, l6, q)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ak
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l7
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l5
	Fn1691(m, 8781301, l0, 2, 8428455, e+16)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	goto e
t:
	q = E - l6
	goto u
o:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l7
	*(*int32)(unsafe.Add(a, uint32(e))) = l5
	Fn1691(m, 8781301, l0, 2, 8428455, e)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	goto d
p:
	F = Fn28008(m, l6, 0, l5)
	a = m.M
	if F != 0 {
		goto v
	}
	G = l5
w:
	r = G
	goto q
v:
	G = F - l6
	goto w
f:
	j = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[9])))
	I = s
	J = l5
	b = l6
	t = 0
	K = j + l7
x:
	L = K - j
	if L < j {
		goto y
	}
	if aq == 0 {
		goto z
	}
	c = I
A:
	switch h - 3 {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	default:
	case 5:
		goto E
	case 6:
		goto F
	case 7:
		goto G
	case 8:
		goto H
	case 9:
		goto I
	}
a:
	Z = J - 1
	if Z != 0 {
		I = c
		J = Z
		b = b + j
		t = t + 8
		K = L
		goto x
	}
	goto c
y:
	Fn1691(m, 8781301, l0, 2, 8448631, 0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	goto c
z:
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	c = at + t
	goto A
I:
	aK = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(c))) = aK
	goto a
H:
	aJ = *(*float32)(unsafe.Add(a, uint32(b)))
	*(*float32)(unsafe.Add(a, uint32(c))) = aJ
	goto a
G:
	if f != 0 {
		goto J
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aD
	goto a
F:
	if f != 0 {
		goto K
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	goto a
E:
	T = b + 1
	if f != 0 {
		goto L
	}
	U = T
M:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if f != 0 {
		goto N
	}
	V = b
O:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	*(*int32)(unsafe.Add(a, uint32(c))) = base.I32_extend16_s(az<<8 | aA)
	goto a
D:
	if f != 0 {
		goto P
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ay
	goto a
C:
	if f != 0 {
		goto Q
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	goto a
B:
	N = b + 1
	if f != 0 {
		goto R
	}
	O = N
S:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if f != 0 {
		goto T
	}
	P = b
U:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	*(*int32)(unsafe.Add(a, uint32(c))) = au<<8 | av
	goto a
R:
	O = b
	goto S
T:
	P = N
	goto U
Q:
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = 8
	*(*int32)(unsafe.Add(a, uint32(c))) = int32(uint32((u^base.I32_rotr(u, int32(16)))&-16711936)>>(uint(Q)%32)) ^ base.I32_rotr(u, Q)
	goto a
P:
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	R = 16
	S = -16711936
	k = 8
	*(*int32)(unsafe.Add(a, uint32(c))) = int32(uint32((v^base.I32_rotr(v, R))&S)>>(uint(k)%32)) ^ base.I32_rotr(v, k)
	w = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = int32(uint32((w^base.I32_rotr(w, R))&S)>>(uint(k)%32)) ^ base.I32_rotr(w, k)
	goto a
L:
	U = b
	goto M
N:
	V = T
	goto O
K:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	W = 8
	*(*int32)(unsafe.Add(a, uint32(c))) = int32(uint32((x^base.I32_rotr(x, int32(16)))&-16711936)>>(uint(W)%32)) ^ base.I32_rotr(x, W)
	goto a
J:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	X = 16
	Y = -16711936
	l = 8
	*(*int32)(unsafe.Add(a, uint32(c))) = int32(uint32((y^base.I32_rotr(y, X))&Y)>>(uint(l)%32)) ^ base.I32_rotr(y, l)
	z = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = int32(uint32((z^base.I32_rotr(z, X))&Y)>>(uint(l)%32)) ^ base.I32_rotr(z, l)
	goto a
}
func Fn1724(m *base.Module, l0 int32) int32 {
	a := m.M
	var P, b, v, i, q, w, Q, f, x, R, S, y, T, U, z, V int32
	var r, W, j, A, X, B, c, h, k, Y, C, l, s, Z, t, n int32
	var D, aa, u, E, F, G, o, H, I, ab, J, ac, ad, ae, af, ag int32
	var e, K, p, ah, ai, aj, ak, d, L, al, am, an, ao, ap, aq, ar int32
	var as, at, g, au, N, O, av, aw, ax, ay int32
	_, _, _, _ = ad, ai, aq, aw
	P = m.G0
	b = P - 80
	m.G0 = b
	v = 20
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	switch i - 1 {
	case 0, 1, 3, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 41, 42, 43, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59:
		goto k
	case 2:
		goto l
	case 4, 12, 60:
		goto m
	case 16:
		goto n
	case 17, 18:
		goto o
	case 19:
		goto p
	case 40, 44, 45, 46:
		e = v
		goto b
	case 47:
		goto q
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	ac = *(*int32)(unsafe.Add(a, _consts[11]))
	ad = Fn27967(m, ac, 9326765, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn11874(m, 1, 8592770, 0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i
	av = *(*int32)(unsafe.Add(a, _consts[11]))
	aw = Fn27967(m, av, 9326722, b+48)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn11874(m, 1, 8592770, 0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+11)))
	switch L {
	case 0:
		g = d
		goto d
	default:
	case 42:
		goto s
	case 43:
		goto t
	case 45:
		goto u
	case 47:
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	ap = *(*int32)(unsafe.Add(a, _consts[11]))
	aq = Fn27967(m, ap, 9304382, b+16)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn11874(m, 1, 8592770, 0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	K = 0
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	switch p - 33 {
	case 0:
		d = K
		goto c
	case 1, 2, 3, 4, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26:
		goto w
	case 5:
		goto f
	case 27, 29:
		goto x
	case 28:
		goto y
	default:
	}
	if p == 94 {
		goto f
	}
	if p == 120 {
		d = K
		goto c
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	ah = *(*int32)(unsafe.Add(a, _consts[11]))
	ai = Fn27967(m, ah, 9327475, b - -64)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn11874(m, 1, 8592770, 0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	e = ag*10 + 20
	goto b
q:
	e = 30
	goto b
n:
	c = l0 + 32
	h = 0
e:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch k - 36 {
	case 0, 6, 7, 10, 27, 58:
		E = c
		F = h
		goto z
	case 1, 2, 3, 4, 5, 8, 9, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 57, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86:
		u = c
		goto g
	case 55:
		goto A
	case 56:
		goto B
	case 87:
		goto C
	default:
	}
	if k == 0 {
		goto D
	}
	u = c
g:
	E = u
	F = h + 1
z:
	c = E + 1
	h = F
	goto e
p:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if j == 0 {
		e = v
		goto b
	}
	if uint32(j) <= 5 {
		goto E
	}
	B = j
F:
	e = B&255 + 20
	goto b
o:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	e = W*5 + 20
	goto b
k:
	z = (i - 1) & 255
	if uint32(z) <= 59 {
		goto G
	}
	r = -1
H:
	if r == -1 {
		goto r
	}
	e = r*10 + 20
	goto b
l:
	q = 0
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+11)))
	if w == q {
		d = q
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	Q = m.G0
	f = Q - 16
	m.G0 = f
	x = b + 32
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	R = Fn27989(m, f+12, 8955463, x)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R < 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if y == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	Fn8929(m, 0, 2, 8580673, f)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn28045(m, U)
	a = m.M
h:
	m.G0 = f + 16
	d = q
	goto c
a:
	return 0
G:
	V = *(*int32)(unsafe.Add(a, uint32(z<<2)+uint32(_consts[10])))
	r = V
	goto H
E:
	A = 10
	X = base.I32_rem_u_s(A, j)
	B = A - X
	goto F
D:
	G = 1
	if uint32(h) <= uint32(G) {
		goto I
	}
	o = h
J:
	if uint32(o) <= 5 {
		goto K
	}
	J = o
L:
	e = J + 20
	goto b
C:
	t = c
	n = k
M:
	if n == 0 {
		goto i
	}
	if n == 125 {
		goto i
	}
	D = t + 1
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	t = D
	n = aa
	goto M
A:
	l = c + 1
	s = k
N:
	if s == 0 {
		goto j
	}
	if s == 93 {
		goto j
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	l = l + 1
	s = Z
	goto N
B:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if Y != 0 {
		goto O
	}
	C = c
P:
	u = C
	goto g
O:
	C = c + 1
	goto P
Q:
	c = l - 1
	goto e
j:
	goto Q
R:
	c = t - base.B2i32(n == 0) + 1
	goto e
i:
	goto R
I:
	o = G
	goto J
K:
	H = 10
	I = 255
	ab = base.I32_rem_u_s(H, o&I)
	J = (H - ab) & I
	goto L
y:
	d = e + 10
	goto c
f:
	d = e - 10
	goto c
x:
	d = e - 20
	goto c
d:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+160)))
	m.G0 = b + 80
	N = 1
	if g <= N {
		goto S
	}
	O = g
T:
	return base.B2i32(au == 0) + O
t:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	g = d + at
	goto d
v:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	ao = base.I32_div_s(d, an)
	g = ao
	goto d
s:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	g = d * am
	goto d
u:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	g = d - al
	goto d
S:
	O = N
	goto T
}
func Fn1786(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var az, c, w, K, aA, aB, aC, aD, L, aE, aF, f, aG, aH, aI, e int32
	var x, aJ, aK, y, z, N, aL, O, P, Q, A, B, aM, C, R, n int32
	var aN, aO, S, aP, aQ, T, U, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, V, a1, a2, a3, W, a4, i, X, g, Y, a5, Z, D, o, aa int32
	var ab, ac, j, p, ad, k, E, ae, af, ag, ah, ai, aj, F, ak, al int32
	var am, an, ao, G, ap, a6, aq, ar, as, at, l, q, r, au, av, a7 int32
	var a8, H, aw, ax, a9, h, d, ba, ay, bb, bc, bd, be, b, s, t int32
	var u, I, J int32
	var v int64
	_, _ = aH, bc
	az = m.G0
	c = az - 16
	m.G0 = c
	w = 1
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	switch K - w {
	case 0:
		goto h
	case 1, 6, 9, 54, 55, 56, 57, 58, 59:
		goto i
	case 2, 40, 45, 46, 51:
		goto j
	case 3, 7, 10, 22:
		goto k
	case 4, 12, 17, 18, 60:
		goto l
	case 5, 8, 11, 20:
		goto m
	case 13, 14, 15, 21:
		goto n
	case 16:
		goto o
	case 19:
		goto p
	case 23, 24, 25:
		goto q
	case 26, 27, 28:
		goto r
	case 29, 30, 31:
		goto s
	case 32, 33, 34:
		goto t
	case 35, 36, 37:
		goto u
	default:
		s = 0
		t = c
		u = w
	case 47:
		goto v
	case 48, 49, 50:
		goto w
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l4))) = s
	I = u
	J = t
f:
	m.G0 = J + 16
	return I
a:
	if uint32(l2) < uint32(b) {
		I = -1
		J = c
		goto f
	}
	s = b
	t = c
	u = w
	goto d
w:
	be = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b = be + 16
	goto a
v:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if i == 0 {
		d = -1
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if X != 0 {
		goto x
	}
	g = l2
y:
	if g == 0 {
		d = -1
		goto b
	}
	Y = 1
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	Z = 31
	if a5&Z == Z {
		goto z
	}
	j = Y
A:
	if uint32(g) <= uint32(j) {
		d = -1
		goto b
	}
	p = j + 1
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(j+i))))
	k = ad & 127
	if uint32(g) <= uint32(p+k) {
		h = -1
		goto c
	}
	E = base.I32_extend8_s(ad)
	if 0 <= E {
		goto B
	}
	if k == 0 {
		goto C
	}
	ae = E & 3
	af = 0
	if 4 <= uint32(k) {
		goto D
	}
	am = af
	an = p
E:
	ao = am
	G = an + i
	ap = af
F:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	aq = a6 | ao<<8
	ar = 1
	as = ap + ar
	if as&255 != ae {
		ao = aq
		G = G + ar
		ap = as
		goto F
	}
	at = aq
G:
	l = at
	q = j + (k-1)&255 + 2
H:
	r = -1
	if l == r {
		h = r
		goto c
	}
	if uint32(q^-1) < uint32(l) {
		h = r
		goto c
	}
	if uint32(g) < uint32(l+q) {
		h = r
		goto c
	}
	au = l
	av = q
I:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	H = a7 + (a8 + av)
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if aw == 0 {
		h = H
		goto c
	}
	ax = au + H
	if uint32(l2) < uint32(ax) {
		d = -1
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(a9+aw<<4-16))) = ax
	h = H
c:
	d = h
b:
	if base.B2i32(d != -1)&base.B2i32(uint32(d) <= uint32(l2)) != 0 {
		b = d
		goto a
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if ba&1 == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	bb = *(*int32)(unsafe.Add(a, _consts[11]))
	bc = Fn27967(m, bb, 8427441, c)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto g
	}
	s = 0
	t = c
	u = 0
	goto d
j:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b = a4
	goto a
p:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if a2&16 != 0 {
		goto K
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	W = a3
L:
	b = a1 + (W - l3)
	goto a
o:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if aZ&16 != 0 {
		goto M
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	V = a0
N:
	b = aY + (V - l3)
	goto a
u:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b = aX + 8
	goto a
t:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b = aW + 4
	goto a
s:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b = aV + 8
	goto a
r:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b = aU + 8
	goto a
n:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b = aT + 4
	goto a
m:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b = aS + 4
	goto a
l:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if base.B2i32(L != 61)&base.B2i32(L != 33) == 0 {
		goto O
	}
	f = l0 + 80
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if aG == 0 {
		goto P
	}
	S = K
Q:
	aP = Fn28022(m, f)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	T = aP + aQ
	if S&255 != 13 {
		b = T
		goto a
	}
	U = Fn1728(m, l0, l1)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto g
	}
	if U == -1 {
		I = -1
		J = c
		goto f
	}
	b = U + T
	goto a
q:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b = aD + 8
	goto a
k:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b = aC + 4
	goto a
i:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b = aB + 2
	goto a
h:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b = aA + 1
	goto a
O:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	b = aE + aF
	goto a
P:
	aH = 9352412
	aI = m.G0
	e = aI - 32
	m.G0 = e
	x = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	if x != 0 {
		goto R
	}
S:
	aK = Fn28014(m, f, base.I32_extend8_s(x))
	a = m.M
	n = aK
e:
	m.G0 = e + 32
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(n-f+f))) = uint8(aN)
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	S = aO
	goto Q
T:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(e))) = v
	y = 9352413
	z = x
U:
	N = e + int32(uint32(z)>>3)&28
	aL = *(*int32)(unsafe.Add(a, uint32(N)))
	O = 1
	*(*int32)(unsafe.Add(a, uint32(N))) = int32(int64(aL) | int64(O<<(uint(z)%32)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if P != 0 {
		y = y + O
		z = P
		goto U
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if Q == 0 {
		n = f
		goto e
	}
	A = f
	B = Q
V:
	aM = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(B)>>3)&28)))
	if int32(uint32(aM)>>(uint(B)%32))&1 != 0 {
		n = A
		goto e
	}
	C = A + 1
	R = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if R != 0 {
		A = C
		B = R
		goto V
	}
	n = C
	goto e
R:
	aJ = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if aJ != 0 {
		goto T
	}
	goto S
g:
	return 0
M:
	V = 0
	goto N
K:
	W = 0
	goto L
x:
	g = X
	goto y
z:
	if uint32(g) < 2 {
		d = -1
		goto b
	}
	D = 31
	o = Y
W:
	aa = int32(*(*int8)(unsafe.Add(a, uint32(o+i))))
	if 0 <= aa {
		goto X
	}
	ab = o + 1
	if g != ab {
		D = aa&255 + D<<7 - 128
		o = ab
		goto W
	}
	d = -1
	goto b
X:
	ac = -1
	if D == ac {
		h = ac
		goto c
	}
	j = o
	goto A
B:
	au = k
	av = p
	goto I
C:
	l = 0
	q = p
	goto H
D:
	ag = E & 124
	ah = j + (ag-4)&252 + 5
	ai = 0
Y:
	aj = ai + 4
	if aj&255 != ag {
		ai = aj
		goto Y
	}
	F = *(*int32)(unsafe.Add(a, uint32(ah+i-4)))
	ak = 8
	al = int32(uint32((F^base.I32_rotr(F, int32(16)))&-16711936)>>(uint(ak)%32)) ^ base.I32_rotr(F, ak)
	if ae == 0 {
		at = al
		goto G
	}
	am = al
	an = ah
	goto E
J:
	ay = 0
	s = ay
	t = c
	u = ay
	goto d
}
func Fn1804(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	a5 = *(*int32)(unsafe.Add(a, _consts[14]))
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
	an = Fn11655(m, b+16)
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
	Fn9443(m, bb)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if ao != 0 {
		goto B
	}
	bj = Fn9499(m, 9357320)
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
	Fn9443(m, c)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	i = as
d:
	Fn11805(m, b+16)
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
	l = Fn9504(m, l3, 1, 24)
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
	Fn9063(m, l1, b, d)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, _consts[15]))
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
	d = 25537920
	e = ag
	goto b
f:
	aT = Fn11258(m, j, l1, p)
	a = m.M
	if aT != 0 {
		goto J
	}
	ag = 25635704
	goto k
K:
	ag = 25635704
	goto k
q:
	E = 0
	h = 1
	F = o
	G = o
	goto h
r:
	ae = 25635736
	af = 25537936
	aQ = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	if aQ != 0 {
		d = af
		e = ae
		goto b
	}
	aR = Fn11261(m)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = 775
	*(*int32)(unsafe.Add(a, _consts[17])) = aR
	d = af
	e = ae
	goto b
s:
	ac = 25635720
	ad = 25537952
	aN = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if aN != 0 {
		d = ad
		e = ac
		goto b
	}
	aO = Fn11261(m)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 775
	*(*int32)(unsafe.Add(a, _consts[19])) = aO
	d = ad
	e = ac
	goto b
p:
	aA = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	if aA == 0 {
		goto L
	}
M:
	j = *(*int32)(unsafe.Add(a, _consts[21]))
	p = Fn28022(m, l1)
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
	K = 25635688
	L = 25537904
	ax = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if ax != 0 {
		d = L
		e = K
		goto b
	}
	ay = Fn11261(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = 775
	*(*int32)(unsafe.Add(a, _consts[23])) = ay
	d = L
	e = K
	goto b
n:
	I = 25635672
	J = 25537888
	au = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if au != 0 {
		d = J
		e = I
		goto b
	}
	av = Fn11261(m)
	a = m.M
	aw = m.ExcPending
	if aw == 0 {
		*(*int32)(unsafe.Add(a, _consts[24])) = 775
		*(*int32)(unsafe.Add(a, _consts[25])) = av
		d = J
		e = I
		goto b
	}
a:
	return 0
L:
	aB = Fn11261(m)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = 775
	*(*int32)(unsafe.Add(a, _consts[26])) = aB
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
	n = Fn9504(m, l3, 1, 24)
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
	al = *(*int32)(unsafe.Add(a, _consts[27]))
	if al == 516 {
		goto i
	}
	am = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[28]))
	Fn1808(m, b+16, al, a2, am)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[15]))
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
	Fn9063(m, l1, b+16, G)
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
	H = Fn9502(m, ao+1)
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
	be = Fn9499(m, 9357320)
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
func Fn1810(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, ak, b, y, al, z, am, an, J, ao, ap, A, aq, ar, K, L int32
	var as, c, B, at, au, N, av, aw, i, O, P, ax, ay, az, aA, d int32
	var j, aB, aC, Q, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, R int32
	var f, aO, aP, S, T, aQ, aR, C, D, aS, U, E, V, k, l, aT int32
	var W, aU, aV, X, F, Y, G, g, n, H, aW, aX, aY, aZ, Z, a0 int32
	var a1, a2, a3, a4, a5, o, a6, a7, a8, a9, h, aa, ba, bb, bc, bd int32
	var ab, ac, p, q, ad, ae, be, af, ag, bf, r, bg, bh, s, I, bi int32
	var ah, bj, t, ai, aj, u, v, w, x, bk int32
	_, _, _, _ = aG, aL, aQ, bc
	e = 0
	ak = m.G0
	b = ak - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 516
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(y-5) <= 4294967292 {
		goto o
	}
	z = l0 + 48
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if am == 4 {
		goto p
	}
	J = 1
	ao = Fn9553(m, z, b+28, J)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		ai = z
		aj = J
		goto i
	}
q:
	A = l0 - -64
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aq == 6 {
		goto r
	}
	K = 2
	L = Fn9547(m, A, K)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if L != 0 {
		c = L
		goto j
	}
	u = A
	v = 4
	w = K
	x = 9
f:
	Fn9530(m, x, w, 0, v, u)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
o:
	Fn9529(m, 2, 4)
	a = m.M
	al = m.ExcPending
	if al == 0 {
		u = e
		v = 0
		w = e
		x = 1
		goto f
	}
a:
	return
i:
	u = ai
	v = 0
	w = aj
	x = 9
	goto f
p:
	an = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = an
	goto q
j:
	if y == 2 {
		d = e
		goto d
	}
	B = l0 + 80
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if at == 4 {
		goto s
	}
	N = 3
	av = Fn9553(m, B, b+24, N)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		ai = B
		aj = N
		goto i
	}
t:
	if y != 4 {
		d = e
		goto d
	}
	i = l0 + 96
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if O != 7 {
		goto u
	}
	aA = *(*int32)(unsafe.Add(a, uint32(i)))
	d = aA
d:
	j = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(j-512) < 12 {
		goto g
	}
	if j == 1024 {
		goto g
	}
	if uint32(j-256) < 22 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	Fn8929(m, 0, 2, 8960233, b+16)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
r:
	ar = *(*int32)(unsafe.Add(a, uint32(A)))
	c = ar
	goto j
s:
	au = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = au
	goto t
u:
	P = 4
	if O == P {
		goto v
	}
	ay = Fn9553(m, i, b+20, 4)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay != 0 {
		d = e
		goto d
	}
	u = i
	v = 8
	w = P
	x = 9
	goto f
v:
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ax
	d = e
	goto d
g:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+28))
	switch aC {
	case 0:
		goto w
	case 1:
		f = 25537904
		goto c
	case 2:
		goto x
	default:
	case 4:
		goto y
	case 5:
		goto z
	}
	Fn9538(m, 1, 8470210, 0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[29]))
	if a4 != 0 {
		goto b
	}
k:
	if d == 0 {
		goto A
	}
	o = Fn11258(m, d, 8537559, 5)
	a = m.M
	if o == 0 {
		goto B
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if a6 == 4 {
		goto C
	}
	a8 = Fn11642(m, o, 0)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	h = a8
l:
	aa = 402653184
	if h&aa == aa {
		goto D
	}
	if h&268435456 != 0 {
		goto E
	}
	ab = 0
	ac = base.B2i32(h&134217728 == ab)
	if d == ab {
		t = ac
		goto e
	}
	p = ac
F:
	q = Fn11258(m, d, 8524441, 7)
	a = m.M
	if q == 0 {
		t = p
		goto e
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if ad == 10 {
		goto G
	}
	af = q
	ag = ad
H:
	if ag&255 != 7 {
		t = p
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, uint32(af)))
	r = Fn11258(m, bf, 8472840, 7)
	a = m.M
	if r == 0 {
		t = p
		goto e
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if bg == 10 {
		goto I
	}
	s = r
J:
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	bi = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(l1))) = I
	if ah&65280 == 0 {
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = bj + 1
	goto b
c:
	aO = *(*int32)(unsafe.Add(a, _consts[29]))
	if aO != 0 {
		goto b
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aP != 7 {
		goto k
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if T == 0 {
		goto K
	}
	C = T
L:
	D = *(*int32)(unsafe.Add(a, uint32(S)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(S)+12))
	U = *(*int32)(unsafe.Add(a, uint32(D+(aS|C)<<2)))
	if U == -1 {
		goto M
	}
	E = U + D
	V = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if V == c {
		G = E
		goto m
	}
	k = E
	l = V
N:
	aT = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if aT != C {
		goto h
	}
	if l == 0 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if W != aU {
		goto h
	}
	aV = Fn28009(m, l+16, c+16, W)
	a = m.M
	if aV == 0 {
		G = k
		goto m
	}
h:
	X = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if X == -1 {
		goto O
	}
	F = X + D
	Y = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if Y != c {
		k = F
		l = Y
		goto N
	}
	G = F
m:
	g = G
n:
	if g == 0 {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	H = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if H&255 == 7 {
		goto P
	}
	if H&65280 != 0 {
		goto Q
	}
R:
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	Z = H
S:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = Z
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn1811(m, l1, a0, d, a1, 4)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto b
y:
	aI = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	if aI == 1 {
		goto T
	}
U:
	aN = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	if aN != 0 {
		goto V
	}
	R = 25635736
W:
	f = R
	goto c
z:
	Q = 25537952
	aD = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	if aD != 1 {
		f = Q
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, _consts[31]))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+292))
	aG = Fn9860(m, aF)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	f = Q
	goto c
x:
	f = 25537920
	goto c
w:
	f = 25537888
	goto c
T:
	aJ = *(*int32)(unsafe.Add(a, _consts[31]))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+296))
	aL = Fn9860(m, aK)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto U
V:
	R = 25537936
	goto W
K:
	aQ = Fn11774(m, c)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = aR
	goto L
M:
	g = 0
	goto n
O:
	g = 0
	goto n
P:
	aW = Fn11286(m, n)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aW
	Z = 775
	goto S
Q:
	aY = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aY + 1
	goto R
e:
	if t == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
A:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	h = a5
	goto l
B:
	p = 1
	goto F
C:
	a7 = *(*int32)(unsafe.Add(a, uint32(o)))
	h = a7
	goto l
D:
	Fn9538(m, 4, 9108028, 0)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto b
E:
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 16
	bb = *(*int32)(unsafe.Add(a, _consts[32]))
	bc = Fn10008(m, bb, 0, 8881554, b)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto b
G:
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+16)))
	af = ae + 8
	ag = be
	goto H
I:
	bh = *(*int32)(unsafe.Add(a, uint32(r)))
	s = bh + 8
	goto J
X:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn1964(m *base.Module, l0 int32, l1 int32) {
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
	i = *(*int32)(unsafe.Add(a, _consts[33]))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bP == 8 {
		goto v
	}
	ah = i
w:
	if ah != 0 {
		goto x
	}
	Fn9530(m, 9, 1, 0, 18, Q)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
b:
	m.G0 = j + 16
	return
u:
	Fn9529(m, 3, 4)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	P = 0
	Fn9530(m, 1, P, P, P, P)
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
	b4 = Fn9553(m, aj, j+8, 3)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if b4 != 0 {
		goto m
	}
	aY = 0
	Fn9530(m, 9, 3, aY, aY, aj)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto b
x:
	b0 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	Fn9530(m, 3, 1, b0+16, 0, Q)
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
	bX = Fn9553(m, ai, j+12, 2)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if bX != 0 {
		goto l
	}
	aX = 0
	Fn9530(m, 9, 2, aX, aX, ai)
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
	bT = *(*int32)(unsafe.Add(a, _consts[33]))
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
	a1 = Fn9550(m, a0, 4)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if a1 != 2 {
		U = base.B2i32(a1 != 0)
		goto k
	}
	Fn9530(m, 9, 4, 0, 2, a0)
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
	cb = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	if s < cb {
		e = t
		k = u
		l = v
		n = w
		o = x
		goto d
	}
	cc = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	if cc < s {
		e = t
		k = u
		l = v
		n = w
		o = x
		goto d
	}
	y = an + h
	cd = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	if y < cd {
		e = t
		k = u
		l = v
		n = w
		o = x
		goto d
	}
	ce = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	if ce < y {
		e = t
		k = u
		l = v
		n = w
		o = x
		goto d
	}
	V = 0
	cf = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	if s < cf {
		D = V
		goto e
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	if cg < s {
		D = V
		goto e
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	if y < ch {
		D = V
		goto e
	}
	ci = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	if ci < y {
		D = V
		goto e
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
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
	cq = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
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
	ck = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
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
	cv = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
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
	Fn2120(m, b, h, g, aa)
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
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[40]))) = as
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
	cx = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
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
	Fn2120(m, b, aD, ab, aa)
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
	cG = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	if c < cG {
		q = K
		goto g
	}
	cH = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	if cH < c {
		q = K
		goto g
	}
	cI = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	if d < cI {
		q = K
		goto g
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	if cJ < d {
		q = K
		goto g
	}
	L = d + bz
	ad = 0
	cK = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	if c < cK {
		N = ad
		goto h
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	if cL < c {
		N = ad
		goto h
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	if d < cM {
		N = ad
		goto h
	}
	cN = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	if cN < d {
		N = ad
		goto h
	}
	cO = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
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
	Fn2120(m, b, d, c, aF)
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
	cP = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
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
	Fn2120(m, b, aO, ae, aF)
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
func Fn1985(m *base.Module, l0 int32, l1 int32, l2 float32, l3 float32) int32 {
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
	b = Fn2112(m, bc, bd)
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = aj
	d = 0
	bf = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	if bf == d {
		goto g
	}
	am = 2130706432
h:
	Fn2134(m, b, d, d, am)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	k = 0
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn2138(m, b, l0, k, k, k, k, bi, bj)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k < an {
		goto i
	}
j:
	Fn2113(m, b)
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
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[40]))) = 127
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
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[38])))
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
	bn = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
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
	br = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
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
	bx = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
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
	bD = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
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
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[38])))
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
	Fn2120(m, l0, c, n, aW)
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
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[40]))) = o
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
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[38])))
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
func Fn2131(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var t, ax, b, I, Y, Z, i, aa, ab, ac, J, ay, f, j, ad, ae int32
	var af, az, x, aA, y, z, ag, A, d, u, K, aB, ah, aC, ai, aD int32
	var g, aE, aF, h, aj, L, N, O, ak, P, Q, k, R, B, S, aG int32
	var al, aH, am, aI, l, aJ, aK, e, C, an, ao, n, T, ap, aq, c int32
	var o, p, q, r, U, D, E, V, F, W, G, ar, aL, aM, aN, as int32
	var X, v, at, au, av, s, H, aO, aP, w, aw, aQ int32
	var aR, aS, aT int64
	_ = aA
	t = 0
	ax = m.G0
	b = ax - 2912
	m.G0 = b
	I = 360
	Y = base.I32_rem_s(l5, I)
	Z = base.I32_rem_s(l6, I)
	if Y == Z {
		d = t
		u = I
		goto d
	}
	if 360 < l5 {
		goto i
	}
	i = l5
j:
	aa = int32(uint32(i) >> 31)
	ab = 0
	if ab < i {
		goto k
	}
	ac = ab
l:
	J = 360
	ay = base.I32_div_u_s(ac-(i+aa), J)
	f = i + (aa+ay)*J
	if J < l6 {
		goto m
	}
	j = l6
n:
	if f < j {
		goto o
	}
	ad = f
p:
	ae = base.B2i32(j < f)
	af = 360
	az = base.I32_div_u_s(ad-(j+ae), af)
	x = j + (az+ae)*af
	aA = base.B2i32(f == x)
	if f == x {
		goto q
	}
	y = f
r:
	if f == x {
		goto s
	}
	z = x
t:
	if y <= z {
		d = y
		u = z
		goto d
	}
	ag = 1
	A = -1
	c = ag
	o = 0
	p = t
	q = t
	r = t
	U = y
	D = A
	E = A
	V = z
	F = A
	W = l8 & ag
	G = A
e:
	ar = l8 & 2
	if W != 0 {
		goto u
	}
	if ar != 0 {
		goto v
	}
	if 359 < V-U {
		w = c
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aM == F {
		s = c
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aN != E {
		s = c
		goto f
	}
	if c < 2 {
		goto g
	}
	if c&1 == 0 {
		goto w
	}
	X = c
x:
	if c == 2 {
		goto g
	}
	v = X<<3 + b | 4
	at = X + 2
y:
	au = v - 12
	aS = *(*int64)(unsafe.Add(a, uint32(au)))
	*(*int64)(unsafe.Add(a, uint32(v-4))) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(v-20)))
	*(*int64)(unsafe.Add(a, uint32(au))) = aT
	av = at - 2
	if 3 < av {
		v = v - 16
		at = av
		goto y
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	s = c + 1
f:
	H = b + s<<3
	aO = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if aO == G {
		w = s
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(H-4)))
	if aP != D {
		w = s
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(H))) = G
	w = s + 1
c:
	aw = b + w<<3
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(aw))) = l1
	Fn2132(m, l0, b, w+1, l7)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto h
	}
b:
	m.G0 = b + 2912
	return
d:
	K = 2
	aB = base.I32_rem_u_s(d, int32(360))
	ah = aB << (uint(K) % 32)
	aC = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[43])))
	ai = 2048
	aD = base.I32_div_s(aC*l4, ai)
	g = aD + l2
	aE = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[44])))
	aF = base.I32_div_s(aE*l3, ai)
	h = aF + l1
	aj = -1
	if l8&3 == 0 {
		goto z
	}
	L = aj
	N = aj
A:
	O = l8 & 1
	if d == u {
		goto B
	}
	ak = 2
	P = d<<(uint(ak)%32) + 4
	Q = d + 1
	k = K
	R = g
	B = h
	S = t
C:
	aG = base.I32_div_u_s(Q, int32(360))
	al = P - aG*1440
	aH = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[43])))
	am = 2048
	aI = base.I32_div_s(aH*l4, am)
	l = aI + l2
	aJ = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[44])))
	aK = base.I32_div_s(aJ*l3, am)
	e = aK + l1
	if O != 0 {
		n = k
		goto a
	}
	if l8&ak != 0 {
		goto D
	}
	if l == R {
		goto E
	}
	ao = b + k<<3
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(ao))) = e
	n = k
a:
	T = 1
	ap = n + T
	aq = S + T
	if d-u+aq != 0 {
		P = P + 4
		Q = Q + T
		k = ap
		R = l
		B = e
		S = aq
		goto C
	}
	c = ap
	o = l
	p = e
	q = h
	r = g
	U = d
	D = l
	E = L
	V = u
	F = N
	W = O
	G = e
	goto e
i:
	i = Y
	goto j
k:
	ac = i
	goto l
m:
	j = Z
	goto n
o:
	ad = j
	goto p
q:
	y = 0
	goto r
s:
	z = 360
	goto t
z:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	L = g
	N = h
	goto A
B:
	c = K
	o = g
	p = h
	q = h
	r = g
	U = d
	D = g
	E = L
	V = u
	F = N
	W = O
	G = h
	goto e
D:
	Fn2124(m, l0, B, R, e, l, l7)
	a = m.M
	n = k
	goto a
E:
	C = k - 1
	an = d + S
	if base.B2i32(uint32(an-270) <= 4294967114)&base.B2i32(B < e) == 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+C<<3))) = e
	n = C
	goto a
F:
	if 178 < uint32(an-90) {
		n = C
		goto a
	}
	if B <= e {
		n = C
		goto a
	}
	goto G
u:
	if ar != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	Fn2132(m, l0, b, 3, l7)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto h
	}
	goto b
H:
	if l8&4 != 0 {
		goto I
	}
J:
	Fn2124(m, l0, q, r, p, o, l7)
	a = m.M
	goto b
I:
	Fn2124(m, l0, l1, l2, p, o, l7)
	a = m.M
	Fn2124(m, l0, l1, l2, q, r, l7)
	a = m.M
	goto J
h:
	return
v:
	if l8&4 == 0 {
		goto b
	}
	Fn2124(m, l0, l1, l2, p, o, l7)
	a = m.M
	Fn2124(m, l0, l1, l2, q, r, l7)
	a = m.M
	goto b
w:
	as = b + c<<3
	aR = *(*int64)(unsafe.Add(a, uint32(as-8)))
	*(*int64)(unsafe.Add(a, uint32(as))) = aR
	X = c - 1
	goto x
}
func Fn2365(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	al = Fn9490(m, c)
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
	ao = Fn27878(m, an, b+20, b+8, b+24, b+16)
	a = m.M
	if ao != -1 {
		F = d
		G = f
		goto c
	}
	R = 8870503
	ap = *(*int32)(unsafe.Add(a, _consts[45]))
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
	n = 8590102
b:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(b))) = a0
	Fn8929(m, 0, 2, n, b)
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
	Fn9443(m, q)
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
	aj = Fn9441(m, c)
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
	aH = Fn27878(m, Z, b+28, b+12, b+24, b+16)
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
	Fn9443(m, j)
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
	az = Fn9491(m, d, C)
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
	n = 8609938
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = E
	F = E
	G = c
	goto c
H:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+16))
	h = Fn9149(m, l1, d, f-ar, 1, l6)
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
	av = Fn9490(m, c)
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
	at = Fn9441(m, c)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	E = at
	goto k
I:
	ax = Fn9497(m, d, C)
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
	n = 8870503
	goto b
B:
	aa = 0
	aG = Fn27878(m, Z, aa, aa, b+24, b+16)
	a = m.M
	ab = aG
	goto C
D:
	ac = *(*int32)(unsafe.Add(a, _consts[45]))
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
	aQ = Fn9491(m, e, N)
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
	n = 8538983
	goto b
V:
	l = e
	n = 8609938
	goto b
W:
	base.MemoryCopy(m, l0+24, L, o)
	goto X
R:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+16))
	i = Fn9149(m, l1, e, g-aI, 1, l6)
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
	aM = Fn9490(m, c)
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
	aK = Fn9441(m, c)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	P = aK
	goto l
S:
	aO = Fn9497(m, e, N)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	O = aO
	goto T
E:
	k = Fn9149(m, l1, j, p-ae, 1, l6)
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
	Fn28045(m, j)
	a = m.M
	goto h
x:
	Fn28045(m, q)
	a = m.M
	goto y
}
func Fn2850(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, au, i, av, R, aw, A, ax, ay, S, az, aA, B, aB, aC, T int32
	var U, aD, C, D, aE, aF, V, W, aG, E, s, aH, j, X, aI, F int32
	var aJ, v, w, Y, Z, aa, ab, h, aK, d, aL, ac, aM, aN, ad, aO int32
	var ae, af, aP, f, aQ, n, aR, ag, q, aS, aT, aU, aV, aW, k, x int32
	var aX, aY, aZ, t, a0, a1, y, a2, a3, ah, a4, ai, a5, aj, G, a6 int32
	var H, ak, a7, al, a8, a9, am, ba, b, bb, c, bc, o, bd, be, bf int32
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, p, br, bs, bt, bu int32
	var bv, bw, bx, by, bz, bA, bB, bC, bD, bE, an, I, bF, r, bG, bH int32
	var bI, bJ, J, bK, bL, bM, bN, z, ao, ap, e, bO, bP, bQ, bR, bS int32
	var bT, bU, bV, aq, l, bW, u, bX, bY, bZ, ar, as, at, K, L, N int32
	var O, b0 int32
	var b1, b2, P, Q int64
	_, _, _, _ = bG, bI, bK, bM
	g = 0
	au = m.G0
	i = au - 16
	m.G0 = i
	Fn2376(m, g)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(R-5) <= 4294967293 {
		goto n
	}
	A = l0 + 48
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ax == 4 {
		goto o
	}
	S = 1
	az = Fn9553(m, A, i+12, S)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az != 0 {
		goto g
	}
	K = A
	L = g
	N = S
	O = 9
h:
	Fn9530(m, O, N, 0, L, K)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
f:
	m.G0 = i + 16
	return
a:
	return
n:
	Fn9529(m, 3, 4)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	K = g
	L = g
	N = g
	O = 1
	goto h
g:
	B = l0 - -64
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aB == 6 {
		goto p
	}
	T = 2
	U = Fn9547(m, B, T)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if U == 0 {
		as = B
		at = T
		goto i
	}
	C = U
q:
	D = l0 + 80
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aE == 6 {
		goto r
	}
	V = 3
	W = Fn9547(m, D, V)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if W == 0 {
		as = D
		at = V
		goto i
	}
	E = W
s:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn2376(m, s-16)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(s-8)))
	if j == 0 {
		goto t
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if 2 <= uint32(F) {
		goto u
	}
	v = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if 0 <= v {
		goto v
	}
w:
	Y = 15
	*(*int32)(unsafe.Add(a, uint32(s-12))) = Y
	ap = Y
x:
	*(*int32)(unsafe.Add(a, _consts[46])) = ap
	e = *(*int32)(unsafe.Add(a, uint32(s-12)))
	if uint32(e) <= 31 {
		goto y
	}
	if uint32(e+128) <= 8 {
		goto z
	}
	if uint32(e-65536) <= 34 {
		goto A
	}
	if uint32(e-65792) <= 32 {
		goto B
	}
	if uint32(e-66048) <= 13 {
		goto C
	}
	if uint32(e-66304) <= 21 {
		goto D
	}
	if uint32(e-66560) <= 8 {
		goto E
	}
	if e&-2 == 66816 {
		goto F
	}
	aq = 9007263
G:
	l = aq
b:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(i))) = e
	Fn8929(m, 0, 2, 8580322, i)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto f
o:
	ay = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ay
	goto g
i:
	K = as
	L = 4
	N = at
	O = 9
	goto h
p:
	aC = *(*int32)(unsafe.Add(a, uint32(B)))
	C = aC
	goto q
r:
	aF = *(*int32)(unsafe.Add(a, uint32(D)))
	E = aF
	goto s
t:
	X = 0
	Fn11878(m, X, 8605265, X)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto f
u:
	Fn9538(m, 1, 9079745, 0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto f
H:
	if R == 3 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	bX = *(*int32)(unsafe.Add(a, uint32(u)+24))
	if bX != 0 {
		goto I
	}
	Fn11806(m, u+8)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = z
j:
	if z != 0 {
		goto J
	}
	ar = 2
K:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ar
	goto f
L:
	Z = 16
	aa = C + Z
	ab = E + Z
	h = s - 12
	aK = m.G0
	d = aK - 160
	m.G0 = d
	if base.B2i32(-2 < w)&base.B2i32(-1 <= v) == 0 {
		goto M
	}
	if v < 0 {
		goto N
	}
	ac = v
O:
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = ac
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = aa
	b1 = *(*int64)(unsafe.Add(a, uint32(d)+88))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = b1
	Fn26716(m, d+96, d+8)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if w < 0 {
		goto P
	}
	ad = w
Q:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ab
	b2 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = b2
	Fn26716(m, d+24, d)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	ae = d + 96
	af = d + 24
	aP = m.G0
	f = aP - 192
	m.G0 = f
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if aQ <= 0 {
		goto R
	}
S:
	x = 0
k:
	aX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 0 < aX {
		J = g
		goto l
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if aY&7 == 0 {
		goto T
	}
	aZ = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+132)) = uint16(aZ)
	*(*int32)(unsafe.Add(a, uint32(f)+128)) = 24309316
	t = Fn25097(m, j, F, ae, f+128, h)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+68)) = uint16(a1)
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = 24309316
	y = Fn25097(m, j, F, af, f - -64, h)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 0 < a3 {
		r = g
		goto e
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(f)+132)))
	if ah&1 != 0 {
		goto U
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(f)+68)))
	if ai&1 != 0 {
		r = g
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aj = base.I32_extend16_s(ah)
	if aj < 0 {
		goto V
	}
	G = aj >> 5
W:
	a6 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	H = base.I32_extend16_s(ai)
	if H < 0 {
		goto X
	}
	ak = H >> 5
Y:
	if G != ak {
		r = g
		goto e
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if H&2 != 0 {
		goto Z
	}
	al = a7
aa:
	a8 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(t)+4)))
	if a9&2 != 0 {
		goto ab
	}
	am = a8
ac:
	ba = Fn28009(m, am, al, G<<1)
	a = m.M
	if base.B2i32(ba == 0) == 0 {
		r = g
		goto e
	}
ad:
	b = f + 36
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	Fn25106(m, ae, b, h)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	c = f + 8
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(c))) = Q
	Fn25106(m, af, c, h)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	o = 1
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	be = *(*int32)(unsafe.Add(a, uint32(b)))
	if bd&be != 0 {
		p = o
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if bf&bg != 0 {
		p = o
		goto d
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bh&bi != 0 {
		p = o
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bj&bk != 0 {
		p = o
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bl&bm != 0 {
		p = o
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bn&bo != 0 {
		p = o
		goto d
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+24))
	p = base.B2i32(bp&bq != 0)
d:
	if p != 0 {
		I = o
		goto m
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(b)))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if br|(bs|(bt|(bu|(bv|(bw|bx))))) == 0 {
		I = 2
		goto m
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	bE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if by|(bz|(bA|(bB|(bC|(bD|bE))))) == 0 {
		goto ae
	}
	an = 6
af:
	I = an
m:
	bF = *(*int32)(unsafe.Add(a, uint32(x)+8))
	r = I & bF
e:
	bG = Fn26714(m, y)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = Fn26714(m, t)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	J = r
l:
	m.G0 = f + 192
	bK = Fn26714(m, d+24)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = Fn26714(m, d+96)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	z = J
ag:
	m.G0 = d + 160
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if ao <= 0 {
		goto H
	}
	ap = ao
	goto x
v:
	w = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if 0 <= w {
		goto L
	}
	goto w
M:
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	z = 0
	goto ag
N:
	aL = Fn28022(m, aa)
	a = m.M
	ac = aL
	goto O
P:
	aN = Fn28022(m, ab)
	a = m.M
	ad = aN
	goto Q
R:
	if j == 0 {
		goto ah
	}
	n = 3
	aR = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aR != 944111087 {
		k = n
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if ag == 0 {
		x = j
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(ag)))
	if q == 0 {
		k = n
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(q)))
	if aS != 944111087 {
		k = n
		goto c
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if aT != 2 {
		k = n
		goto c
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(q)+5)))
	if aU != 0 {
		k = n
		goto c
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(q)+6)))
	if aV != 0 {
		k = n
		goto c
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(q)+7)))
	if aW == 0 {
		x = j
		goto k
	}
	k = n
c:
	*(*int32)(unsafe.Add(a, uint32(h))) = k
	goto S
ah:
	k = 1
	goto c
T:
	*(*int32)(unsafe.Add(a, uint32(h))) = 27
	J = g
	goto l
U:
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+68)))
	if a4&1 != 0 {
		goto ad
	}
	r = g
	goto e
V:
	G = a5
	goto W
X:
	ak = a6
	goto Y
Z:
	al = y + 6
	goto aa
ab:
	am = t + 6
	goto ac
ae:
	an = 2
	goto af
y:
	bO = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[47])))
	l = bO
	goto b
z:
	bP = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[48])))
	l = bP
	goto b
A:
	bQ = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[49])))
	l = bQ
	goto b
B:
	bR = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[50])))
	l = bR
	goto b
C:
	bS = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[51])))
	l = bS
	goto b
D:
	bT = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[52])))
	l = bT
	goto b
E:
	bU = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[53])))
	l = bU
	goto b
F:
	bV = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[54])))
	aq = bV
	goto G
I:
	Fn9640(m, u, z)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto j
J:
	ar = 3
	goto K
}
func Fn3436(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aM = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	*(*uint8)(unsafe.Add(a, uint32(v)+2)) = uint8(aM)
	aN = int32(*(*uint16)(unsafe.Add(a, _consts[56])))
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(aN)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = v + 3
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3119(m, aO, b, 45)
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
	q = Fn3535(m, x, Q)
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
	r = Fn3535(m, z, T)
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
	t = Fn3535(m, D, ac)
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
	Fn3370(m, l0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	F = aC
	goto Q
R:
	Fn3371(m, l0)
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
	u = Fn3535(m, H, ai)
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
	w = Fn3535(m, O, ak)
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
func Fn3555(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, j, E, F, o, k, p, h, g, q, G, b, H, I, J, r int32
	var K, L, s, d, t, N, u, O, l, n, P, v, Q, w, R, x int32
	var i, S, c, T, U, V, y, W, X, z, e, Y, Z, A, aa, B int32
	var C, ab, D int32
	var ac, ad int64
	if uint32(l0) < uint32(l1) {
		goto h
	}
i:
	p = l0 + 8
	if uint32(p) < uint32(l2) {
		goto j
	}
k:
	return
h:
	f = l1
l:
	j = f - 8
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f-4))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if uint32(E) <= uint32(F) {
		goto m
	}
	ac = *(*int64)(unsafe.Add(a, uint32(f)))
	ad = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(f))) = ad
	*(*int64)(unsafe.Add(a, uint32(j))) = ac
	if uint32(f) < uint32(l1) {
		goto n
	}
	o = j
o:
	k = o
p:
	if uint32(l0) < uint32(k) {
		f = k
		goto l
	}
	goto i
m:
	k = j
	goto p
n:
	o = f + 8
	goto o
j:
	h = p
q:
	g = *(*int32)(unsafe.Add(a, uint32(h)))
	if g == 2097151 {
		goto e
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(h-4))))
	if q != 0 {
		goto r
	}
s:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1114110 < uint32(b) {
		d = 21198224
		goto a
	}
	if uint32(b) <= 210041 {
		goto t
	}
	if uint32(b) < 917505 {
		goto c
	}
	if uint32(b) <= 983040 {
		goto u
	}
	if uint32(b) < 1048573 {
		goto c
	}
	s = 21198448
	if uint32(b) < 1048577 {
		d = s
		goto a
	}
	if uint32(b) < 1114109 {
		goto c
	}
	if b != 1114110 {
		d = s
		goto a
	}
c:
	d = 21198224
a:
	t = 0
	N = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	u = 3
	O = int32(*(*uint16)(unsafe.Add(a, uint32(N<<(uint(u)%32))+uint32(_consts[59]))))
	l = O << (uint(u) % 32)
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[60])))
	if uint32(g) < uint32(n) {
		i = t
		goto f
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[61]))))
	if uint32(n+P) <= uint32(g) {
		i = t
		goto f
	}
	v = 3
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(l)+uint32(_consts[62]))))
	w = (g-n)<<(uint(v)%32) + Q<<(uint(v)%32)
	R = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[63])))
	if R != 0 {
		goto v
	}
	x = 0
w:
	i = x
f:
	if i != 0 {
		goto x
	}
	if 20 < uint32(g-4449) {
		goto g
	}
	if 18 < uint32(b-4352) {
		goto g
	}
	B = (g+b*21)*28 - 2639516
y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	C = 0
z:
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(h))) = 2097151
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(h+4))) = uint8(ab)
e:
	D = h + 8
	if uint32(D) < uint32(l2) {
		h = D
		goto q
	}
	goto k
r:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(h+4))))
	if uint32(G) <= uint32(q) {
		goto e
	}
	goto s
t:
	if uint32(b) <= 83526 {
		goto A
	}
	if uint32(b) < 90368 {
		goto c
	}
	if uint32(b) <= 101874 {
		goto B
	}
	if uint32(b) < 110576 {
		goto c
	}
	r = 2
	K = *(*int32)(unsafe.Add(a, uint32(b<<(uint(r)%32))+uint32(_consts[64])))
	d = K<<(uint(r)%32) + 21198224
	goto a
A:
	if uint32(b) <= 57344 {
		goto C
	}
	if uint32(b) < 63743 {
		goto c
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[58]))))
	d = I<<2 + 21198224
	goto a
C:
	H = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[57]))))
	d = H<<2 + 21198224
	goto a
B:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[65]))))
	d = J<<2 + 21198224
	goto a
u:
	if uint32(b) <= 917999 {
		goto D
	}
	if b != 983040 {
		goto c
	}
	d = 21198448
	goto a
D:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[66]))))
	d = L<<2 + 21198224
	goto a
v:
	x = w + 21909024
	goto w
x:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if S != 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1114110 < uint32(c) {
		e = 21198224
		goto b
	}
	if uint32(c) <= 210041 {
		goto E
	}
	if uint32(c) < 917505 {
		goto d
	}
	if uint32(c) <= 983040 {
		goto F
	}
	if uint32(c) < 1048573 {
		goto d
	}
	z = 21198448
	if uint32(c) < 1048577 {
		e = z
		goto b
	}
	if uint32(c) < 1114109 {
		goto d
	}
	if c != 1114110 {
		e = z
		goto b
	}
d:
	e = 21198224
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y<<3)+uint32(_consts[67]))))
	C = Z
	goto z
E:
	if uint32(c) <= 83526 {
		goto G
	}
	if uint32(c) < 90368 {
		goto d
	}
	if uint32(c) <= 101874 {
		goto H
	}
	if uint32(c) < 110576 {
		goto d
	}
	y = 2
	W = *(*int32)(unsafe.Add(a, uint32(c<<(uint(y)%32))+uint32(_consts[64])))
	e = W<<(uint(y)%32) + 21198224
	goto b
G:
	if uint32(c) <= 57344 {
		goto I
	}
	if uint32(c) < 63743 {
		goto d
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c<<1)+uint32(_consts[58]))))
	e = U<<2 + 21198224
	goto b
I:
	T = int32(*(*uint16)(unsafe.Add(a, uint32(c<<1)+uint32(_consts[57]))))
	e = T<<2 + 21198224
	goto b
H:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(c<<1)+uint32(_consts[65]))))
	e = V<<2 + 21198224
	goto b
F:
	if uint32(c) <= 917999 {
		goto J
	}
	if c != 983040 {
		goto d
	}
	e = 21198448
	goto b
J:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(c<<1)+uint32(_consts[66]))))
	e = X<<2 + 21198224
	goto b
g:
	A = b - 44032
	if 11171 < uint32(A) {
		goto e
	}
	aa = base.I32_rem_u_s(A&65535, int32(28))
	if 26 < uint32(g-4520) {
		goto e
	}
	if aa != 0 {
		goto e
	}
	B = g + b - 4519
	goto y
}
func Fn3699(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, bg, b, an, ao, ap, aq, I, ar, J, K, as, at, au, av, aw int32
	var L, ax, ay, j, bh, p, bi, bj, az, aA, B, aB, N, bk, q, bl int32
	var aC, bm, O, bn, bo, r, c, s, k, aD, aE, aF, bp, l, aG, P int32
	var t, f, Q, R, bq, S, br, T, bs, aH, aI, bt, C, U, aJ, aK int32
	var V, bu, g, bv, aL, W, u, h, X, Y, bw, Z, bx, aa, by, aM int32
	var aN, bz, D, ab, aO, aP, ac, bA, aQ, ad, v, i, ae, af, bB, ag int32
	var bC, ah, bD, aR, aS, bE, E, ai, aT, aU, aj, bF, aV, aW, aX, aY int32
	var F, ak, bG, w, bH, aZ, bI, al, bJ, bK, x, y, bL, a0, am, a1 int32
	var bM, a2, bN, bO, bP, bQ, a3, bR, bS, a4, bT, d, n, z, a5, a6 int32
	var bU, bV, bW, bX, G, bY, bZ, b0, b1, a7, b2, b3, b4, b5, b6, o int32
	var b7, b8, b9, ca, cb, cc, cd, ce, a8, cf, cg, ch, ci, cj, ck, cl int32
	var a9, cm, ba, cn, bb, bc, co, bd, cp, cq, cr, cs, ct, cu, cv, cw int32
	var cx, cy, cz, cA, cB, cC, be, bf, H, cD, cE, A int32
	_, _ = bZ, b8
	e = 0
	bg = m.G0
	b = bg - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if l2 == e {
		A = e
		goto b
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if an == 0 {
		A = e
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = 1
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	I = ap
	ar = an
	J = l2
q:
	if aq != 0 {
		goto r
	}
	L = I
s:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(J)+1)))
	if ax != 0 {
		I = L
		ar = ax
		J = J + 1
		goto q
	}
	ay = L << 1
	j = Fn9503(m, ay, 4)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if j == 0 {
		A = e
		goto b
	}
	p = Fn9503(m, ay, 4)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if p == 0 {
		goto t
	}
	az = 0
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = b + 24
	if l2 != 0 {
		N = l2
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(B)))
	if aB != 0 {
		N = aB
		goto k
	}
	r = 0
g:
	if r != 0 {
		goto u
	}
	y = az
v:
	bL = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	if bL&1 != 0 {
		goto w
	}
	a0 = 25635828
x:
	am = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = 0
	if base.B2i32(a1 <= am)&base.B2i32(uint32(y) <= uint32(am<<1)) == a1 {
		goto y
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	switch a2 {
	case 0:
		d = 22738196
		goto h
	case 1:
		goto z
	default:
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bQ = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	a3 = Fn3641(m, j, p, y, bP, a2, bQ, 0)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if a3 != 0 {
		d = a3
		goto h
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if bS == 1 {
		goto A
	}
B:
	d = 22738196
h:
	if y == 0 {
		H = d
		goto i
	}
	n = j
	z = p
	a5 = 0
C:
	if d == 22738196 {
		goto l
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if a6 == 22738196 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	bU = *(*int32)(unsafe.Add(a, uint32(n)))
	bV = *(*int32)(unsafe.Add(a, uint32(z)))
	bW = *(*int32)(unsafe.Add(a, _consts[70]))
	bX = *(*int32)(unsafe.Add(a, _consts[71]))
	G = Fn3936(m, bU, bV, d, a6, bW, bX, b+16)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = 25540280
	b0 = *(*int32)(unsafe.Add(a, _consts[72]))
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, _consts[72])) = b0 + b1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	a7 = 4
	b2 = *(*int32)(unsafe.Add(a, uint32(n+a7)))
	b3 = *(*int32)(unsafe.Add(a, uint32(z+a7)))
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b5 = *(*int32)(unsafe.Add(a, _consts[70]))
	b6 = *(*int32)(unsafe.Add(a, _consts[71]))
	o = Fn3936(m, b2, b3, d, b4, b5, b6, b+16)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = 25540280
	b9 = *(*int32)(unsafe.Add(a, _consts[72]))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, _consts[72])) = b9 + ca
	cb = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cc = Fn9500(m, o+16, cb)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cc
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a8 = G + 16
	cf = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cg = *(*int32)(unsafe.Add(a, _consts[73]))
	ch = m.T0[cg].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, ce, a8, b+28, cf, b+20)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if ch != 0 {
		goto D
	}
E:
	a9 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if a9&64 != 0 {
		goto m
	}
	if a9&128 != 0 {
		goto F
	}
	Fn9443(m, G)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
m:
	ba = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if ba&64 != 0 {
		goto c
	}
	if ba&128 != 0 {
		goto G
	}
	Fn9443(m, o)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
c:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn9443(m, cA)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, _consts[15]))
	if cC == 0 {
		goto H
	}
	H = 0
i:
	Fn9443(m, j)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	Fn9443(m, p)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	A = H
b:
	m.G0 = b + 32
	return A
r:
	K = ao + ap
	as = I
	at = aq
I:
	au = 255
	av = as + base.B2i32(ar&au == at&au)
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if aw != 0 {
		K = K + 1
		as = av
		at = aw
		goto I
	}
	L = av
	goto s
a:
	return 0
t:
	Fn9443(m, j)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	A = e
	goto b
k:
	bk = Fn28029(m, N, aA)
	a = m.M
	q = bk + N
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if bl == 0 {
		goto J
	}
	bm = Fn28017(m, q, aA)
	a = m.M
	O = bm + q
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if bn != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	r = q
	goto g
J:
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = aC
	r = aC
	goto g
K:
	bo = 0
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(bo)
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
	r = q
	goto g
u:
	c = r
	s = p
	k = j
	aD = az
L:
	aE = 61
	aF = Fn28014(m, c, aE)
	a = m.M
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if bp == aE {
		goto M
	}
	l = 0
N:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if l != 0 {
		goto O
	}
	aQ = Fn28022(m, c)
	a = m.M
	if aQ != 0 {
		goto P
	}
	aj = c
Q:
	bF = 0
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(bF)
	*(*int32)(unsafe.Add(a, uint32(k+4))) = 9357320
	*(*int32)(unsafe.Add(a, uint32(k))) = c
	*(*int32)(unsafe.Add(a, uint32(s))) = aj - c
	aV = 0
R:
	*(*int32)(unsafe.Add(a, uint32(s+4))) = aV
	aW = 8
	aX = aD + 2
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = b + 24
	ak = *(*int32)(unsafe.Add(a, uint32(F)))
	if ak != 0 {
		goto S
	}
	x = 0
j:
	if x != 0 {
		c = x
		s = s + aW
		k = k + aW
		aD = aX
		goto L
	}
	y = aX
	goto v
M:
	l = aF
	goto N
O:
	aG = l - c
	if aG != 0 {
		goto T
	}
	V = c
U:
	bu = 0
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(bu)
	*(*int32)(unsafe.Add(a, uint32(k))) = c
	*(*int32)(unsafe.Add(a, uint32(s))) = V - c
	g = l + 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	bv = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(bv)
	*(*int32)(unsafe.Add(a, uint32(k+4))) = g
	aL = Fn28022(m, g)
	a = m.M
	if aL != 0 {
		goto V
	}
	ac = g
W:
	bA = 0
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(bA)
	aV = ac - g
	goto R
T:
	P = aG
	t = c
	f = c
X:
	Q = P - 1
	R = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if R == 43 {
		goto Y
	}
	if uint32(Q) < 2 {
		goto d
	}
	if R != 37 {
		goto d
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	br = Fn27872(m, S)
	a = m.M
	if br == 0 {
		goto d
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	bs = Fn27872(m, T)
	a = m.M
	if bs == 0 {
		goto d
	}
	aH = 6
	aI = 9
	bt = int32(uint32(T)>>(uint(aH)%32))*aI + (T&15 | (int32(uint32(S)>>(uint(aH)%32))*aI+S)<<4)
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(bt)
	C = P - 3
	U = f + 2
n:
	aJ = 1
	aK = t + aJ
	if C != 0 {
		P = C
		t = aK
		f = U + aJ
		goto X
	}
	V = aK
	goto U
Y:
	bq = 32
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(bq)
	C = Q
	U = f
	goto n
d:
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(R)
	C = Q
	U = f
	goto n
V:
	W = aL
	u = g
	h = g
Z:
	X = W - 1
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if Y == 43 {
		goto aa
	}
	if uint32(X) < 2 {
		goto e
	}
	if Y != 37 {
		goto e
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	bx = Fn27872(m, Z)
	a = m.M
	if bx == 0 {
		goto e
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	by = Fn27872(m, aa)
	a = m.M
	if by == 0 {
		goto e
	}
	aM = 6
	aN = 9
	bz = int32(uint32(aa)>>(uint(aM)%32))*aN + (aa&15 | (int32(uint32(Z)>>(uint(aM)%32))*aN+Z)<<4)
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(bz)
	D = W - 3
	ab = h + 2
o:
	aO = 1
	aP = u + aO
	if D != 0 {
		W = D
		u = aP
		h = ab + aO
		goto Z
	}
	ac = aP
	goto W
aa:
	bw = 32
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(bw)
	D = X
	ab = h
	goto o
e:
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(Y)
	D = X
	ab = h
	goto o
P:
	ad = aQ
	v = c
	i = c
ab:
	ae = ad - 1
	af = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if af == 43 {
		goto ac
	}
	if uint32(ae) < 2 {
		goto f
	}
	if af != 37 {
		goto f
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	bC = Fn27872(m, ag)
	a = m.M
	if bC == 0 {
		goto f
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	bD = Fn27872(m, ah)
	a = m.M
	if bD == 0 {
		goto f
	}
	aR = 6
	aS = 9
	bE = int32(uint32(ah)>>(uint(aR)%32))*aS + (ah&15 | (int32(uint32(ag)>>(uint(aR)%32))*aS+ag)<<4)
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(bE)
	E = ad - 3
	ai = i + 2
p:
	aT = 1
	aU = v + aT
	if E != 0 {
		ad = E
		v = aU
		i = ai + aT
		goto ab
	}
	aj = aU
	goto Q
ac:
	bB = 32
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(bB)
	E = ae
	ai = i
	goto p
f:
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(af)
	E = ae
	ai = i
	goto p
S:
	bG = Fn28029(m, ak, aY)
	a = m.M
	w = bG + ak
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if bH == 0 {
		goto ad
	}
	bI = Fn28017(m, w, aY)
	a = m.M
	al = bI + w
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if bJ != 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	x = w
	goto j
ad:
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = aZ
	x = aZ
	goto j
ae:
	bK = 0
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(bK)
	*(*int32)(unsafe.Add(a, uint32(F))) = al + 1
	x = w
	goto j
w:
	a0 = 25636728
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	Fn8929(m, 0, 2, 9220642, b)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	H = e
	goto i
z:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	d = bO
	goto h
A:
	a4 = 0
	Fn8929(m, a4, 2, 8763003, a4)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto B
l:
	bb = *(*int32)(unsafe.Add(a, uint32(n)))
	bc = 4
	co = *(*int32)(unsafe.Add(a, uint32(n+bc)))
	bd = z + bc
	cp = *(*int32)(unsafe.Add(a, uint32(bd)))
	cq = Fn9500(m, co, cp)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cq
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ct = *(*int32)(unsafe.Add(a, uint32(bd)))
	cu = *(*int32)(unsafe.Add(a, _consts[73]))
	cv = m.T0[cu].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, cs, bb, b+28, ct, b+20)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if cv == 0 {
		goto c
	}
	cx = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cy = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn9064(m, bb, cx, cy, l1)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto c
D:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ck = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn9064(m, a8, cj, ck, l1)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto E
F:
	Fn28045(m, G)
	a = m.M
	goto m
G:
	Fn28045(m, o)
	a = m.M
	goto c
H:
	be = 8
	bf = a5 + 2
	if uint32(y) <= uint32(bf) {
		H = d
		goto i
	}
	n = n + be
	z = z + be
	a5 = bf
	goto C
}
func Fn3723(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var r, w, i, q, b, c, f, n, s, P, Q, t, x, y, z, u int32
	var R, o, p, A, B, C, D, g, E, F, G, H, I, J, K, L int32
	var v, N, O, j, l, d, e, k, h int32
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = r + w
	if w == 0 {
		goto i
	}
	q = l2 + l3<<2
	b = l2
	c = r
j:
	f = c + 1
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch n - 14 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	case 13:
		goto m
	}
	o = *(*int32)(unsafe.Add(a, uint32(l4)))
	p = base.I32_extend8_s(n)
	if p != 92 {
		goto e
	}
	if o != 1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 165
	l = f
d:
	d = b + 4
	e = l
a:
	if uint32(i) <= uint32(e) {
		k = d
		h = e
		goto b
	}
	if uint32(d) < uint32(q) {
		b = d
		c = e
		goto j
	}
	k = d
	h = e
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	*(*int32)(unsafe.Add(a, uint32(l1))) = i - h
	return (k - l2) >> 2
i:
	k = l2
	h = r
	goto b
f:
	d = b + 8
	e = c + 2
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	l = f
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	d = b
	e = f
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 2
	d = b
	e = f
	goto a
m:
	if i-f <= 1 {
		goto n
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	switch Q - 36 {
	case 0:
		goto o
	default:
		goto g
	case 4:
		goto p
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	s = b + 4
	if uint32(i) <= uint32(f) {
		d = s
		e = f
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch P - 36 {
	case 0, 4:
	default:
		d = s
		e = f
		goto a
	}
	d = s
	e = c + 2
	goto a
p:
	u = c + 3
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	switch R - 66 {
	case 0, 6:
		goto q
	default:
	case 7:
		goto r
	case 8:
		goto s
	}
	if q-b < 5 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = 176093659135
	goto f
o:
	t = c + 3
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if x&253 == 64 {
		goto u
	}
	if x == 40 {
		goto v
	}
	if q-b < 5 {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = 158913789951
	goto f
u:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	d = b
	e = t
	goto a
v:
	if t == i {
		goto x
	}
	y = c + 4
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if z&253 == 64 {
		goto y
	}
	if z == 68 {
		goto z
	}
	if q-b < 9 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 40
	*(*int64)(unsafe.Add(a, uint32(b))) = 158913789951
	d = b + 12
	e = t
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	k = b + 4
	h = i
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	d = b
	e = y
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 4
	d = b
	e = y
	goto a
A:
	k = b
	h = c
	goto b
w:
	k = b
	h = c
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 2
	d = b
	e = u
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	d = b
	e = u
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	d = b
	e = u
	goto a
t:
	k = b
	h = c
	goto b
e:
	if p != 126 {
		goto B
	}
	if o == 1 {
		*(*int32)(unsafe.Add(a, uint32(b))) = 8254
		l = f
		goto d
	}
B:
	A = (p - 33) & 255
	if 62 < uint32(A) {
		goto C
	}
	if o == 2 {
		*(*int32)(unsafe.Add(a, uint32(b))) = n + 65344
		l = f
		goto d
	}
C:
	if 118 < uint32(A) {
		goto h
	}
	if uint32(o) < 3 {
		goto h
	}
	if f == i {
		goto D
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if 93 < uint32((B-33)&255) {
		j = -1
		goto c
	}
	C = n*94 + B
	D = C - 3135
	g = C - 3102
	if o == 3 {
		goto E
	}
	if uint32(g) <= 7243 {
		goto F
	}
G:
	j = -1
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	l = c + 2
	goto d
h:
	if 0 <= p {
		goto H
	}
	if 62 < uint32((p+95)&255) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 65216
	l = f
	goto d
D:
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	k = b + 4
	h = i
	goto b
E:
	if uint32(g-1161) <= 93 {
		goto I
	}
	if uint32(g) <= 7840 {
		goto J
	}
	if uint32(g-8305) <= 375 {
		goto K
	}
	if uint32(g-10749) <= 387 {
		goto L
	}
	if uint32(g-8869) < 1880 {
		goto M
	}
	v = 0
N:
	if v != 0 {
		goto O
	}
	N = -1
P:
	j = N
	goto c
I:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(g<<1)+uint32(_consts[74]))))
	if E != 0 {
		goto Q
	}
	F = -1
R:
	j = F
	goto c
Q:
	F = E
	goto R
J:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[75]))))
	if G != 0 {
		goto S
	}
	H = -1
T:
	j = H
	goto c
S:
	H = G
	goto T
K:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(g<<1)+uint32(_consts[76]))))
	if I != 0 {
		goto U
	}
	J = -1
V:
	j = J
	goto c
U:
	J = I
	goto V
L:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(g<<1)+uint32(_consts[77]))))
	if K != 0 {
		goto W
	}
	L = -1
X:
	j = L
	goto c
W:
	L = K
	goto X
M:
	v = g + 48475
	goto N
O:
	N = v
	goto P
F:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[78]))))
	if O != 0 {
		j = O
		goto c
	}
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	l = f
	goto d
}
func Fn3806(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var b, q, r, s, g, h, t, u, i, j, k, v, w, a, d, x int32
	var l, y, z, A, B, C, D, E, F, n, G, H, I, J, K, L int32
	var N, O, f, P, o, Q, R, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, ah, e, p, ai int32
	b = 0
	q = m.G0
	m.G0 = q - 32
	r = m.G0
	if r < b {
		goto k
	}
	if uint32(l0) <= 1105 {
		goto l
	}
	if uint32(l0+-8192) <= 1602 {
		goto m
	}
	if uint32(l0-12288) <= 981 {
		goto n
	}
	if uint32(l0-19968) <= 20903 {
		goto o
	}
	if 254 < uint32(l0-65280) {
		goto p
	}
	i = l0 & 255
	if i == 4 {
		goto q
	}
	if i == 94 {
		goto r
	}
	if uint32(l0-65281) <= 92 {
		goto s
	}
	if l0&65534 != 65504 {
		goto t
	}
	v = int32(*(*uint16)(unsafe.Add(c, uint32(l0<<1)+uint32(_consts[80]))))
	a = v
a:
	if a&32768 != 0 {
		goto u
	}
	d = a
v:
	if 0 < d {
		goto w
	}
	if l0 != 0 {
		goto d
	}
	f = 0
x:
	P = int32(*(*uint8)(unsafe.Add(c, uint32(l1)+29)))
	if P != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(c, uint32(l1)+28)) = 0
	if f == 126 {
		goto A
	}
g:
	ac = *(*int32)(unsafe.Add(c, uint32(l1)+24))
	ad = *(*int32)(unsafe.Add(c, uint32(l1)+16))
	ae = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, f, ac)
	c = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	if 0 <= ae {
		goto e
	}
h:
	e = -1
c:
	p = e
B:
	ai = m.G0
	m.G0 = ai + 32
	return p
k:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if l0&2046 == 714 {
		a = b
		goto a
	}
	if l0 <= 592 {
		goto C
	}
	switch l0 - 593 {
	case 0, 16:
		a = b
		goto a
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		goto f
	default:
	}
	if l0 == 729 {
		a = b
		goto a
	}
f:
	s = int32(*(*uint16)(unsafe.Add(c, uint32(l0<<1)+uint32(_consts[79]))))
	a = s
	goto a
C:
	switch l0 - 324 {
	case 0, 4:
		a = b
		goto a
	case 1, 2, 3:
		goto f
	default:
	}
	if l0 != 183 {
		goto f
	}
	a = b
	goto a
i:
	if uint32(l0-9552) < 36 {
		a = b
		goto a
	}
	if l0 == 8895 {
		a = b
		goto a
	}
	if l0 == 9737 {
		a = b
		goto a
	}
	if uint32(l0-9601) < 15 {
		a = b
		goto a
	}
	if g == 9660 {
		a = b
		goto a
	}
	if uint32(l0-9698) < 4 {
		a = b
		goto a
	}
	if uint32(l0-9619) < 3 {
		a = b
		goto a
	}
	w = int32(*(*uint16)(unsafe.Add(c, uint32(l0<<1)+uint32(_consts[81]))))
	a = w
	goto a
j:
	if l0 == 8786 {
		a = b
		goto a
	}
	if l0 == 8853 {
		a = b
		goto a
	}
	goto i
m:
	if l0 == 8213 {
		goto D
	}
	g = l0 & 10238
	if g == 8806 {
		a = b
		goto a
	}
	if l0 == 8481 {
		a = b
		goto a
	}
	if l0 == 8457 {
		a = b
		goto a
	}
	if l0 == 8453 {
		a = b
		goto a
	}
	if l0&10223 == 8229 {
		a = b
		goto a
	}
	if l0 == 8214 {
		a = b
		goto a
	}
	if l0 == 8211 {
		a = b
		goto a
	}
	if l0&10235 == 8208 {
		a = b
		goto a
	}
	if uint32(l0-8560) < 10 {
		a = b
		goto a
	}
	if l0 <= 8724 {
		goto E
	}
	h = l0 - 8725
	if 14 < uint32(h) {
		goto j
	}
	if int32(1)<<(uint(h)%32)&17409 == 0 {
		goto j
	}
	a = b
	goto a
D:
	a = 41386
	goto a
E:
	if 4 <= uint32(l0-8598) {
		goto i
	}
	a = b
	goto a
n:
	if l0 == 12539 {
		goto F
	}
	if 13055 < uint32(l0) {
		a = b
		goto a
	}
	if l0 == 12963 {
		a = b
		goto a
	}
	if l0 == 12849 {
		a = b
		goto a
	}
	if l0 == 12306 {
		a = b
		goto a
	}
	if l0&13310 == 12294 {
		a = b
		goto a
	}
	if uint32(l0-12312) < 41 {
		a = b
		goto a
	}
	if uint32(l0-12443) < 4 {
		a = b
		goto a
	}
	if uint32(l0-12540) < 3 {
		a = b
		goto a
	}
	t = int32(*(*uint16)(unsafe.Add(c, uint32(l0<<1)+uint32(_consts[82]))))
	a = t
	goto a
F:
	a = 41380
	goto a
o:
	u = int32(*(*uint16)(unsafe.Add(c, uint32(l0<<1)+uint32(_consts[83]))))
	a = u
	goto a
p:
	a = b
	goto a
q:
	a = 41447
	goto a
r:
	a = 41387
	goto a
s:
	a = l0 - 23392
	goto a
t:
	if l0 == 65507 {
		goto G
	}
	j = 0
H:
	if l0 == 65509 {
		goto I
	}
	k = j
J:
	a = k
	goto a
G:
	j = 41982
	goto H
I:
	k = 41892
	goto J
e:
	p = 0
	goto B
d:
	ag = Fn3932(m, l0, l1)
	c = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	if 0 <= ag {
		goto e
	}
	goto h
u:
	d = a - 32896
	goto v
w:
	if 32896 < uint32(d) {
		goto d
	}
	if uint32(d-128) < 8353 {
		goto d
	}
	if uint32(d) <= 127 {
		f = d
		goto x
	}
	x = int32(*(*uint8)(unsafe.Add(c, uint32(l1)+29)))
	if x<<8 != 512 {
		goto K
	}
L:
	*(*int32)(unsafe.Add(c, uint32(l1)+28)) = 512
	n = -1
	G = *(*int32)(unsafe.Add(c, uint32(l1)+24))
	H = *(*int32)(unsafe.Add(c, uint32(l1)+16))
	I = m.T0[H].(func(*base.Module, int32, int32) int32)(m, int32(uint32(d)>>8)&127, G)
	c = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if I < 0 {
		e = n
		goto c
	}
	K = *(*int32)(unsafe.Add(c, uint32(l1)+24))
	L = *(*int32)(unsafe.Add(c, uint32(l1)+16))
	N = m.T0[L].(func(*base.Module, int32, int32) int32)(m, d&127, K)
	c = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if N < 0 {
		e = n
		goto c
	}
	goto e
K:
	l = -1
	y = *(*int32)(unsafe.Add(c, uint32(l1)+24))
	z = *(*int32)(unsafe.Add(c, uint32(l1)+16))
	A = m.T0[z].(func(*base.Module, int32, int32) int32)(m, 126, y)
	c = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A < 0 {
		e = l
		goto c
	}
	C = *(*int32)(unsafe.Add(c, uint32(l1)+24))
	D = *(*int32)(unsafe.Add(c, uint32(l1)+16))
	E = m.T0[D].(func(*base.Module, int32, int32) int32)(m, 123, C)
	c = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if E < 0 {
		e = l
		goto c
	}
	goto L
b:
	return 0
y:
	o = -1
	Q = *(*int32)(unsafe.Add(c, uint32(l1)+24))
	R = *(*int32)(unsafe.Add(c, uint32(l1)+16))
	S = m.T0[R].(func(*base.Module, int32, int32) int32)(m, 126, Q)
	c = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if S < 0 {
		e = o
		goto c
	}
	U = *(*int32)(unsafe.Add(c, uint32(l1)+24))
	V = *(*int32)(unsafe.Add(c, uint32(l1)+16))
	W = m.T0[V].(func(*base.Module, int32, int32) int32)(m, 125, U)
	c = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if W < 0 {
		e = o
		goto c
	}
	goto z
A:
	Y = *(*int32)(unsafe.Add(c, uint32(l1)+24))
	Z = *(*int32)(unsafe.Add(c, uint32(l1)+16))
	aa = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, 126, Y)
	c = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	if aa < 0 {
		goto h
	}
	goto g
	goto g
}
func Fn3886(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aX, Y, Z, h, p, aa, P, ab, q, Q, ac, aY, aZ, ad, a0, a1 int32
	var ae, af, ag, ah, u, ai, F, v, j, G, aj, ak, al, i, r, am int32
	var R, an, w, S, ao, a2, a3, ap, a4, aq, ar, as, at, x, au, H int32
	var y, k, I, av, J, s, f, T, aw, ax, z, ay, az, aA, U, aB int32
	var A, V, aC, a5, a6, aD, a7, aE, aF, aG, aH, B, aI, K, C, l int32
	var L, aJ, aK, g, n, aL, aM, aN, W, aO, t, X, aP, a8, a9, aQ int32
	var ba, bb, aR, aS, aT, aU, D, aV, N, E, o, O, aW, b, c, d int32
	var e int32
	aX = *(*int32)(unsafe.Add(a, uint32(l4)))
	switch aX - 1 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(s) < 4 {
		goto f
	}
	f = J + 4
	T = *(*int32)(unsafe.Add(a, uint32(J)))
	aw = 8
	ax = int32(uint32((T^base.I32_rotr(T, int32(16)))&-16711936)>>(uint(aw)%32)) ^ base.I32_rotr(T, aw)
	if ax != 65279 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	aK = s - 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = aK
	g = f
	n = aK
j:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	aL = 0
	aM = base.B2i32(l3 != aL)
	aN = n & -4
	W = g + aN
	if l3 == aL {
		goto k
	}
	if aN == 0 {
		E = g
		o = l2
		O = aM
		goto b
	}
	aO = l2 + l3<<2
	t = g
	X = l2
l:
	aP = -1
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(t+1))))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	aQ = a8<<16 | a9<<24
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(t+3))))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(t+2))))
	aR = aQ | (ba | bb<<8)
	if 4294965248 <= uint32(aR-57344) {
		goto m
	}
	aS = aR
n:
	if 1114112 <= uint32(aQ) {
		goto o
	}
	aT = aS
p:
	*(*int32)(unsafe.Add(a, uint32(X))) = aT
	aU = 4
	D = X + aU
	aV = base.B2i32(uint32(D) < uint32(aO))
	N = t + aU
	if uint32(W) <= uint32(N) {
		E = N
		o = D
		O = aV
		goto b
	}
	if uint32(D) < uint32(aO) {
		t = N
		X = D
		goto l
	}
	E = N
	o = D
	O = aV
b:
	if E != W {
		b = E
		c = o
		d = g
		e = n
		goto a
	}
	aW = 0
	if O&base.B2i32(n&3 != aW) == aW {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = -1
	b = g + n
	c = o + 4
	d = g
	e = n
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + e - b
	return (c - l2) >> 2
h:
	ak = 0
	al = base.B2i32(l3 != ak)
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = r & -4
	R = i + am
	if l3 == ak {
		goto r
	}
	if am == 0 {
		y = i
		k = l2
		I = al
		goto c
	}
	an = l2 + l3<<2
	w = i
	S = l2
s:
	ao = -1
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(w+3))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(w+2))))
	ap = a2<<24 | a3<<16
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	aq = ap | a4
	if 4294965248 <= uint32(aq-57344) {
		goto t
	}
	ar = aq
u:
	if 1114112 <= uint32(ap) {
		goto v
	}
	as = ar
w:
	*(*int32)(unsafe.Add(a, uint32(S))) = as
	at = 4
	x = S + at
	au = base.B2i32(uint32(x) < uint32(an))
	H = w + at
	if uint32(R) <= uint32(H) {
		y = H
		k = x
		I = au
		goto c
	}
	if uint32(x) < uint32(an) {
		w = H
		S = x
		goto s
	}
	y = H
	k = x
	I = au
c:
	if y != R {
		b = y
		c = k
		d = i
		e = r
		goto a
	}
	av = 0
	if I&base.B2i32(r&3 != av) == av {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = -1
	b = i + r
	c = k + 4
	d = i
	e = r
	goto a
g:
	Y = 0
	Z = base.B2i32(l3 != Y)
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = p & -4
	P = h + aa
	if l3 == Y {
		goto y
	}
	if aa == 0 {
		v = h
		j = l2
		G = Z
		goto d
	}
	ab = l2 + l3<<2
	q = h
	Q = l2
z:
	ac = -1
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(q+1))))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	ad = aY<<16 | aZ<<24
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(q+3))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(q+2))))
	ae = ad | (a0 | a1<<8)
	if 4294965248 <= uint32(ae-57344) {
		goto A
	}
	af = ae
B:
	if 1114112 <= uint32(ad) {
		goto C
	}
	ag = af
D:
	*(*int32)(unsafe.Add(a, uint32(Q))) = ag
	ah = 4
	u = Q + ah
	ai = base.B2i32(uint32(u) < uint32(ab))
	F = q + ah
	if uint32(P) <= uint32(F) {
		v = F
		j = u
		G = ai
		goto d
	}
	if uint32(u) < uint32(ab) {
		q = F
		Q = u
		goto z
	}
	v = F
	j = u
	G = ai
d:
	if v != P {
		b = v
		c = j
		d = h
		e = p
		goto a
	}
	aj = 0
	if G&base.B2i32(p&3 != aj) == aj {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = -1
	b = h + p
	c = j + 4
	d = h
	e = p
	goto a
y:
	v = h
	j = l2
	G = Z
	goto d
A:
	af = ac
	goto B
C:
	ag = ac
	goto D
E:
	b = P
	c = j
	d = h
	e = p
	goto a
r:
	y = i
	k = l2
	I = al
	goto c
t:
	ar = ao
	goto u
v:
	as = ao
	goto w
x:
	b = R
	c = k
	d = i
	e = r
	goto a
f:
	g = J
	n = s
	goto j
i:
	if ax != -131072 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	*(*int32)(unsafe.Add(a, uint32(l4))) = 2
	z = s - 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	ay = 0
	az = base.B2i32(l3 != ay)
	aA = z & -4
	U = f + aA
	if l3 == ay {
		goto F
	}
	if aA == 0 {
		C = f
		l = l2
		L = az
		goto e
	}
	aB = l2 + l3<<2
	A = f
	V = l2
G:
	aC = -1
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(A+3))))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(A+2))))
	aD = a5<<24 | a6<<16
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	aE = aD | a7
	if 4294965248 <= uint32(aE-57344) {
		goto H
	}
	aF = aE
I:
	if 1114112 <= uint32(aD) {
		goto J
	}
	aG = aF
K:
	*(*int32)(unsafe.Add(a, uint32(V))) = aG
	aH = 4
	B = V + aH
	aI = base.B2i32(uint32(B) < uint32(aB))
	K = A + aH
	if uint32(U) <= uint32(K) {
		C = K
		l = B
		L = aI
		goto e
	}
	if uint32(B) < uint32(aB) {
		A = K
		V = B
		goto G
	}
	C = K
	l = B
	L = aI
e:
	if C != U {
		b = C
		c = l
		d = f
		e = z
		goto a
	}
	aJ = 0
	if L&base.B2i32(s&3 != aJ) == aJ {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = -1
	b = s + J
	c = l + 4
	d = f
	e = z
	goto a
F:
	C = f
	l = l2
	L = az
	goto e
H:
	aF = aC
	goto I
J:
	aG = aC
	goto K
L:
	b = U
	c = l
	d = f
	e = z
	goto a
k:
	E = g
	o = l2
	O = aM
	goto b
m:
	aS = aP
	goto n
o:
	aT = aP
	goto p
q:
	b = W
	c = o
	d = g
	e = n
	goto a
}
func Fn4273(m *base.Module, l0 int32) {
	a := m.M
	var at, d, au, av, B, aw, q, ax, k, C, ay, b, D, E, F, r int32
	var G, az, g, H, aA, I, aB, aC, aD, aE, J, aF, aG, K, aH, s int32
	var aI, h, L, c, N, O, P, t, Q, aJ, i, aK, R, aL, S, aM int32
	var aN, aO, aP, T, U, u, V, v, l, W, w, e, aQ, x, aR, y int32
	var X, Y, Z, aS, aT, aa, aU, aV, ab, ac, aW, ad, ae, aX, aY, aZ int32
	var af, a0, n, a1, ag, o, a2, p, ah, ai, aj, a3, z, ak, al, j int32
	var A, f, am, a4, a5, an, ao, ap, a6, aq, ar, as int32
	var a7 int64
	_, _ = aS, a4
	at = *(*int32)(unsafe.Add(a, _consts[84]))
	d = *(*int32)(unsafe.Add(a, uint32(at)+92))
	au = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if au == 0 {
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+176))
	B = *(*int32)(unsafe.Add(a, _consts[92]))
	aw = *(*int32)(unsafe.Add(a, uint32(B)+20))
	q = *(*int32)(unsafe.Add(a, uint32(d)+180))
	Fn11277(m, B, aw+q, 0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if q == 0 {
		goto c
	}
	k = av
	C = q * 24
e:
	ay = *(*int32)(unsafe.Add(a, uint32(k)))
	b = *(*int32)(unsafe.Add(a, _consts[92]))
	D = *(*int32)(unsafe.Add(a, uint32(b)+20))
	E = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D + E
	F = *(*int32)(unsafe.Add(a, uint32(k+20)))
	r = 24
	G = D * r
	az = *(*int32)(unsafe.Add(a, uint32(b)+16))
	g = G + az
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = F
	H = *(*int32)(unsafe.Add(a, uint32(F)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = H
	aA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	I = (H | aA) << 2
	aB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(I+aB)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(aD+I))) = G
	aE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aE + E
	J = C - r
	if J != 0 {
		k = k + r
		C = J
		goto e
	}
c:
	aF = *(*int32)(unsafe.Add(a, uint32(d)+228))
	if aF == 0 {
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)+220))
	K = *(*int32)(unsafe.Add(a, _consts[93]))
	aH = *(*int32)(unsafe.Add(a, uint32(K)+20))
	s = *(*int32)(unsafe.Add(a, uint32(d)+224))
	Fn11277(m, K, aH+s, 0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if s == 0 {
		goto d
	}
	h = aG
	L = s * 24
f:
	c = *(*int32)(unsafe.Add(a, _consts[93]))
	N = *(*int32)(unsafe.Add(a, uint32(c)+20))
	O = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = N + O
	P = *(*int32)(unsafe.Add(a, uint32(h+20)))
	a7 = *(*int64)(unsafe.Add(a, uint32(h)))
	t = 24
	Q = N * t
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	i = Q + aJ
	aK = *(*int32)(unsafe.Add(a, uint32(h+8)))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aK
	*(*int64)(unsafe.Add(a, uint32(i))) = a7
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = P
	R = *(*int32)(unsafe.Add(a, uint32(P)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = R
	aL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	S = (R | aL) << 2
	aM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(S+aM)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(aO+S))) = Q
	aP = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aP + O
	T = L - t
	if T != 0 {
		h = h + t
		L = T
		goto f
	}
d:
	U = *(*int32)(unsafe.Add(a, _consts[84]))
	u = *(*int32)(unsafe.Add(a, uint32(U)+44))
	V = *(*int32)(unsafe.Add(a, _consts[85]))
	v = *(*int32)(unsafe.Add(a, uint32(U)+48))
	l = *(*int32)(unsafe.Add(a, _consts[86]))
	if base.B2i32(V == v)&base.B2i32(l == u) != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[86])) = u
	*(*int32)(unsafe.Add(a, _consts[85])) = v
	W = -4096
	w = u&W + 4096
	*(*int32)(unsafe.Add(a, _consts[94])) = w
	e = (v + 4095) & W
	aQ = *(*int32)(unsafe.Add(a, _consts[90]))
	if e != aQ {
		goto h
	}
	aS = 25637932
	aT = *(*int32)(unsafe.Add(a, _consts[91]))
	aa = Fn9497(m, aT, (e+w)<<2)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[91])) = aa
	aV = *(*int32)(unsafe.Add(a, _consts[90]))
	ab = aV
	ac = aa
i:
	aW = *(*int32)(unsafe.Add(a, _consts[86]))
	ad = (aW - l) << 2
	if ad != 0 {
		goto j
	}
k:
	aX = *(*int32)(unsafe.Add(a, _consts[91]))
	aY = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, _consts[95])) = aX + aY<<2 - 1
	aZ = *(*int32)(unsafe.Add(a, _consts[85]))
	af = aZ
l:
	if af == l0 {
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[87]))
	n = a0 << 2
	a1 = *(*int32)(unsafe.Add(a, _consts[85]))
	ag = n * (a1 - l0)
	*(*int32)(unsafe.Add(a, _consts[88])) = ag
	o = Fn9441(m, ag)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[89])) = o
	p = *(*int32)(unsafe.Add(a, _consts[85]))
	if uint32(p) <= uint32(l0) {
		goto b
	}
	ah = 1
	ai = l0 + ah
	aj = *(*int32)(unsafe.Add(a, _consts[90]))
	if (p-l0)&ah != 0 {
		goto m
	}
	ak = l0
	al = o
n:
	if ai == p {
		goto b
	}
	j = ak
	A = al
o:
	f = 2
	am = aj << (uint(f) % 32)
	a4 = 25637932
	a5 = *(*int32)(unsafe.Add(a, _consts[91]))
	an = -1
	ao = 1073737728
	ap = 4095
	*(*int32)(unsafe.Add(a, uint32(am+a5+(j^an)&ao<<(uint(f)%32)+j&ap<<(uint(f)%32)))) = A
	a6 = *(*int32)(unsafe.Add(a, _consts[91]))
	aq = j + 1
	ar = A + n
	*(*int32)(unsafe.Add(a, uint32(a6+am+(aq^an)&ao<<(uint(f)%32)+aq&ap<<(uint(f)%32)))) = ar
	as = j + f
	if p != as {
		j = as
		A = ar + n
		goto o
	}
b:
	return
a:
	return
g:
	af = V
	goto l
h:
	x = Fn9441(m, (e+w)<<2)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, _consts[91]))
	if y != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, _consts[90])) = e
	*(*int32)(unsafe.Add(a, _consts[91])) = x
	ab = e
	ac = x
	goto i
p:
	X = *(*int32)(unsafe.Add(a, _consts[90]))
	Y = (X + l) << 2
	if Y != 0 {
		goto r
	}
s:
	Fn28045(m, y)
	a = m.M
	goto q
r:
	Z = 2
	base.MemoryCopy(m, x+e<<(uint(Z)%32)-X<<(uint(Z)%32), y, Y)
	goto s
j:
	ae = 2
	base.MemoryFill(m, ac+ab<<(uint(ae)%32)+l<<(uint(ae)%32), int32(0), ad)
	goto k
m:
	a3 = *(*int32)(unsafe.Add(a, _consts[91]))
	z = 2
	*(*int32)(unsafe.Add(a, uint32(a3+aj<<(uint(z)%32)+(l0^-1)&1073737728<<(uint(z)%32)+l0&4095<<(uint(z)%32)))) = o
	ak = ai
	al = o + n
	goto n
}
func Fn5328(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var f, ap, b, aq, ar, B, as, C, D, d, q, E, r, s, at, F int32
	var G, t, au, av, H, I, aw, J, K, L, e, c, u, ax, ay, N int32
	var az, O, P, v, Q, i, R, aA, aB, S, aC, aD, w, j, aE, aF int32
	var T, U, aG, aH, x, g, h, aI, V, W, aJ, y, aK, X, Y, Z int32
	var aa, ab, aL, ac, ad, ae, af, ag, ah, aM, ai, z, aj, ak, al, am int32
	var aN, aO, aP, aQ, aR, aS, aT, an, aU, aV, aW, A, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, ao, bd, be, k int32
	var l, n, o, bf, p int32
	f = 0
	ap = m.G0
	b = ap - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	aq = Fn28022(m, l2)
	a = m.M
	switch aq - 6 {
	case 0:
		goto l
	case 1, 2, 4, 6, 9:
		goto m
	case 3:
		D = 34
		goto h
	case 5:
		goto n
	case 7, 10:
		goto o
	case 8:
		goto p
	default:
	}
	d = 2
c:
	q = d & 1
	E = q | 4
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	s = q + 3
	if base.B2i32(uint32(s) <= uint32(r))&base.B2i32(uint32(r) <= uint32(E)) == 0 {
		goto q
	}
	if q == 0 {
		goto r
	}
	G = 48
	t = l0 + G
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if au == 6 {
		goto s
	}
	H = 1
	I = Fn9547(m, t, H)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if I == 0 {
		O = t
		P = H
		goto t
	}
	J = I
u:
	K = G
	L = J
	e = 2
v:
	c = l0 + K
	u = c + 16
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if ax == 6 {
		goto w
	}
	N = Fn9547(m, u, e)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if N != 0 {
		v = N
		goto i
	}
	O = u
	P = e
t:
	k = O
	l = P
	n = 4
	o = 9
d:
	Fn9530(m, o, l, 0, n, k)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	p = -1
e:
	m.G0 = b + 48
	return p
h:
	d = D
	goto c
n:
	as = Fn28023(m, l2, 9108259, 11)
	a = m.M
	if as != 0 {
		goto x
	}
	C = 31
y:
	D = C
	goto h
m:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	d = 16
	goto c
o:
	d = 18
	goto c
l:
	ar = Fn28023(m, l2, 9115919, 6)
	a = m.M
	if ar != 0 {
		goto z
	}
	B = 30
A:
	d = B
	goto c
z:
	B = 66
	goto A
x:
	C = 16
	goto y
q:
	Fn9529(m, s, E)
	a = m.M
	at = m.ExcPending
	if at == 0 {
		F = 0
		k = F
		l = f
		n = F
		o = 1
		goto d
	}
a:
	return 0
i:
	Q = 32
	i = c + Q
	R = d & Q
	if R != 0 {
		goto B
	}
	x = e + 2
	g = i
	h = c + 48
j:
	if uint32(r) <= uint32(x) {
		goto C
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if aI != 1 {
		goto D
	}
	V = 0
E:
	W = V
F:
	Fn5327(m, b+4, W, d)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if y != 1 {
		goto f
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if aK != 6 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if 1 < uint32(Y) {
		goto G
	}
	if Y != 1 {
		goto b
	}
	Z = 45
	aa = 43
H:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(X)+16)))
	if base.B2i32(aa != ab)&base.B2i32(ab != Z) != 0 {
		goto b
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if aL != 6 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if 1 < uint32(ad) {
		goto I
	}
	if ad != 1 {
		goto b
	}
	ae = 45
	af = 43
J:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+16)))
	if af == ag {
		goto f
	}
	if ag == ae {
		goto f
	}
b:
	ah = 0
	Fn8929(m, ah, 2, 9271946, ah)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	p = -1
	goto e
r:
	K = 32
	L = f
	e = 1
	goto v
s:
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	J = av
	goto u
w:
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	v = ay
	goto i
k:
	w = c + 48
	j = e + 2
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if aE == 4 {
		goto K
	}
	U = 0
	aG = Fn9553(m, w, b+40, j)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto L
	}
	x = j
	g = U
	h = 0
	goto j
B:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if aA == 4 {
		goto M
	}
	S = e + 1
	aC = Fn9553(m, i, b+44, S)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC != 0 {
		goto k
	}
	k = i
	l = S
	n = 0
	o = 9
	goto d
M:
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aB
	goto k
K:
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aF
	T = 0
	x = j
	g = T
	h = T
	goto j
L:
	k = w
	l = j
	n = U
	o = 9
	goto d
C:
	W = 0
	goto F
D:
	V = c - -64
	goto E
f:
	ai = 0
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if al != 0 {
		goto N
	}
	am = ai
O:
	aN = Fn28022(m, l2)
	a = m.M
	Fn5445(m, b+24, z+(aj+(y+s)+ak)+am, l2, aN)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if d&1 == 0 {
		goto P
	}
	Fn5486(m, b+24, L, l1, l5)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	Fn5486(m, b+24, v, l1, b+2)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if l5 == 0 {
		A = ai
		goto g
	}
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(l5))))
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	if aS == aT {
		A = 1
		goto g
	}
	an = 0
	Fn8929(m, an, 2, 8454562, an)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn9443(m, aV)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	p = -1
	goto e
G:
	Z = 40
	aa = 91
	goto H
I:
	ae = 40
	af = 91
	goto J
N:
	am = 3
	goto O
g:
	if R != 0 {
		goto Q
	}
	Fn5483(m, b+24, g, 0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	Fn5483(m, b+24, h, 0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
R:
	if aj != 0 {
		goto S
	}
T:
	if y != 0 {
		goto U
	}
V:
	if ak != 0 {
		goto W
	}
X:
	if al != 0 {
		goto Y
	}
Z:
	if z != 0 {
		goto aa
	}
ab:
	if A != 0 {
		goto ac
	}
ad:
	if z != 0 {
		goto ae
	}
	ao = 0
af:
	*(*int32)(unsafe.Add(a, uint32(l6))) = ao
	bd = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(l4))) = bd
	be = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l3))) = be
	p = 0
	goto e
P:
	Fn5486(m, b+24, v, l1, b+2)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	A = base.B2i32(l5 != 0)
	goto g
Q:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn5481(m, b+24, aX)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn5481(m, b+24, aZ)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto R
S:
	Fn5446(m, b+24, 9108525, 7)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto T
U:
	Fn5446(m, b+24, 9014869, 5)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto V
W:
	Fn5446(m, b+24, 9018567, 3)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto X
Y:
	Fn5446(m, b+24, 9028236, 5)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn5481(m, b+24, a7)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn5481(m, b+24, a9)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto Z
aa:
	Fn5446(m, b+24, 9050932, 10)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto ab
ac:
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	*(*uint16)(unsafe.Add(a, uint32(l5))) = uint16(bc)
	goto ad
ae:
	ao = -559038242
	goto af
}
func Fn5476(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	ba = Fn28022(m, l4)
	a = m.M
	bb = Fn28022(m, l3)
	a = m.M
	Fn5445(m, b+32, ba, l3, bb)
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
	Fn5446(m, b+32, ab, j-ab)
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
	Fn5446(m, b+32, W, j-W)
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
	bK = Fn9116(m, b+48, 64, 8768415, b)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	aR = 44
	aS = Fn28014(m, b+48, aR)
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
	Fn5446(m, b+32, b+48, bK)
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
	bE = Fn5477(m, l0, bD, b+24, b+20)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bG = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn5446(m, b+32, aP, bG)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bE == 0 {
		goto d
	}
	Fn9443(m, aP)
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
	z = Fn9498(m, y+ai, ai)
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
	Fn5446(m, b+32, e, c)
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
	Fn9443(m, e)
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
	Fn5446(m, b+32, ag+16, bf)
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
	Fn5446(m, b+32, bd, ae)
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
	bq = int32(*(*uint16)(unsafe.Add(a, uint32((bp^int32(uint32(F&65280)>>(uint(av)%32)))<<1)+uint32(_consts[96]))))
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
	bA = int32(*(*uint16)(unsafe.Add(a, uint32((bz^int32(uint32(Q&65280)>>(uint(aN)%32)))<<1)+uint32(_consts[96]))))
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
	bv = int32(*(*uint16)(unsafe.Add(a, uint32((bu^int32(uint32(J&65280)>>(uint(aE)%32)))<<1)+uint32(_consts[96]))))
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
	aq = int32(*(*uint16)(unsafe.Add(a, uint32((bn^int32(uint32(C&ap)>>(uint(p)%32)))<<(uint(D)%32))+uint32(_consts[96]))))
	bo = int32(*(*uint16)(unsafe.Add(a, uint32((bm^int32(uint32((aq^C<<(uint(p)%32))&ap)>>(uint(p)%32)))<<(uint(D)%32))+uint32(_consts[96]))))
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
	az = int32(*(*uint16)(unsafe.Add(a, uint32((bs^int32(uint32(G&ay)>>(uint(r)%32)))<<(uint(H)%32))+uint32(_consts[96]))))
	bt = int32(*(*uint16)(unsafe.Add(a, uint32((br^int32(uint32((az^G<<(uint(r)%32))&ay)>>(uint(r)%32)))<<(uint(H)%32))+uint32(_consts[96]))))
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
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32((bw^int32(uint32(L&aI)>>(uint(s)%32)))<<(uint(N)%32))+uint32(_consts[96]))))
	aK = 2
	O = K + aK
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	by = int32(*(*uint16)(unsafe.Add(a, uint32((int32(uint32((aJ^L<<(uint(s)%32))&aI)>>(uint(s)%32))^bx)<<(uint(N)%32))+uint32(_consts[96]))))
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
func Fn7444(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var V, g, aG, b, s, W, aH, aI, aJ, aK, h, X, x, Y, Z, aL int32
	var aM, e, y, d, c, aN, aO, aP, aQ, aR, aS, aT, z, aU, A, aV int32
	var B, aW, aX, aY, i, aa, C, j, k, t, ab, l, n, aZ, a0, a1 int32
	var a2, ac, ad, a3, D, E, F, ae, af, ag, ah, f, a4, a5, a6, a7 int32
	var ai, G, aj, ak, al, u, a8, a9, ba, bb, am, H, an, I, bc, J int32
	var bd, be, ao, bf, K, ap, aq, o, ar, p, L, bg, bh, bi, as, bj int32
	var at, au, bk, bl, bm, av, bn, q, aw, v, N, ax, O, bo, P, bp int32
	var bq, ay, br, Q, az, aA, aB, R, bs, S, bt, T, bu, bv, bw, U int32
	var aC, bx, w, aD, by, aE, bz, bA, bB, r, bC, bD, aF, bE int32
	_, _, _, _, _, _, _, _ = aW, a0, a5, a9, bd, bh, bp, bu
	V = l2
	g = l3
	aG = m.G0
	b = aG - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if W != 0 {
		goto i
	}
j:
	if l5 != 0 {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if R == 0 {
		goto l
	}
	bs = *(*int32)(unsafe.Add(a, uint32(R)+12))
	S = bs + 1
	bt = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(S) < uint32(bt) {
		U = S
		aC = R
		goto m
	}
	T = S
n:
	bu = Fn11745(m, b+8, T, 0)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	U = T
	aC = bw
m:
	bx = 10
	*(*uint8)(unsafe.Add(a, uint32(U+aC+15))) = uint8(bx)
	w = U
e:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	by = 0
	*(*uint8)(unsafe.Add(a, uint32(aD+w)+16)) = uint8(by)
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = w
	aE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	bA = Fn9245(m, l0, aE+16, bz)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if r == 0 {
		goto d
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if bC&64 != 0 {
		goto d
	}
	bD = *(*int32)(unsafe.Add(a, uint32(r)))
	aF = bD - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = aF
	if aF != 0 {
		goto d
	}
	Fn9443(m, r)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
d:
	m.G0 = b + 16
	return bA
i:
	aH = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(s)+24))
	aJ = *(*int32)(unsafe.Add(a, uint32(s)+16))
	aK = base.B2i32(l4 == -1)
	h = aJ
	X = W
	x = 0
o:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if Y != 6 {
		goto p
	}
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	e = 0
	y = aM
q:
	d = y + 16
	c = *(*int32)(unsafe.Add(a, uint32(y)+12))
	aN = Fn28008(m, d, V, c)
	a = m.M
	if aN != 0 {
		goto b
	}
	aO = Fn28008(m, d, g, c)
	a = m.M
	if aO != 0 {
		goto b
	}
	if aK == 0 {
		goto r
	}
s:
	aQ = Fn28008(m, d, 10, c)
	a = m.M
	if aQ != 0 {
		goto b
	}
	aR = Fn28008(m, d, 13, c)
	a = m.M
	if aR != 0 {
		goto b
	}
	aS = Fn28008(m, d, 9, c)
	a = m.M
	if aS != 0 {
		goto b
	}
	aT = Fn28008(m, d, 32, c)
	a = m.M
	if aT == 0 {
		goto t
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if z == 0 {
		goto u
	}
	aU = *(*int32)(unsafe.Add(a, uint32(z)+12))
	A = aU + 1
	aV = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(A) < uint32(aV) {
		i = A
		aa = z
		goto v
	}
	B = A
w:
	aW = Fn11745(m, b+8, B, 0)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i = B
	aa = aY
v:
	*(*uint8)(unsafe.Add(a, uint32(i+aa+15))) = uint8(g)
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = i
	if c != 0 {
		goto x
	}
	ak = i
	al = C
y:
	u = ak + 1
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(a8) <= uint32(u) {
		goto z
	}
	am = al
A:
	*(*uint8)(unsafe.Add(a, uint32(u+am+15))) = uint8(g)
	o = u
f:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = o
	p = x + 1
	if aI != p {
		goto B
	}
C:
	if e == 0 {
		q = p
		goto c
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bl&64 != 0 {
		q = p
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	av = bm - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		q = p
		goto c
	}
	Fn9443(m, e)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	q = p
c:
	aw = X - 1
	if aw != 0 {
		h = h + (aH<<1&8 ^ 24)
		X = aw
		x = q
		goto o
	}
	goto j
t:
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if H != 0 {
		goto D
	}
	J = c
E:
	bd = Fn11745(m, b+8, J, 0)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	K = J
	ap = ao
	aq = bf
F:
	if c == 0 {
		o = K
		goto f
	}
	base.MemoryCopy(m, ap+aq+16, d, c)
	o = K
	goto f
p:
	if Y == 0 {
		q = x
		goto c
	}
	Z = Fn11655(m, h)
	a = m.M
	aL = m.ExcPending
	if aL == 0 {
		e = Z
		y = Z
		goto q
	}
a:
	return 0
r:
	aP = Fn28008(m, d, l4, c)
	a = m.M
	if aP != 0 {
		goto b
	}
	goto s
u:
	B = 1
	goto w
x:
	j = i
	k = C
	t = d
	ab = 0
G:
	l = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	if l4 == -1 {
		goto g
	}
	if l4 != l {
		goto g
	}
	ae = j
	af = l
	ag = k
	ah = 1
H:
	f = ae + 1
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(a4) <= uint32(f) {
		goto I
	}
	ai = ag
J:
	*(*uint8)(unsafe.Add(a, uint32(f+ai+15))) = uint8(af)
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = f
	aj = t + 1
	if uint32(aj) < uint32(c+d) {
		j = f
		k = G
		t = aj
		ab = ah
		goto G
	}
	ak = f
	al = G
	goto y
g:
	if ab != 0 {
		D = j
		E = l
		F = k
		goto h
	}
	if g != l {
		D = j
		E = l
		F = k
		goto h
	}
	n = j + 1
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(aZ) <= uint32(n) {
		goto K
	}
	ac = k
L:
	*(*uint8)(unsafe.Add(a, uint32(n+ac+15))) = uint8(g)
	ad = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = n
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	D = n
	E = a3
	F = ad
h:
	ae = D
	af = E
	ag = F
	ah = 0
	goto H
K:
	a0 = Fn11745(m, b+8, n, 0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ac = a2
	goto L
I:
	a5 = Fn11745(m, b+8, f, 0)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ai = a7
	goto J
z:
	a9 = Fn11745(m, b+8, u, 0)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	am = bb
	goto A
D:
	an = *(*int32)(unsafe.Add(a, uint32(H)+12))
	I = an + c
	bc = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(I) < uint32(bc) {
		K = I
		ap = H
		aq = an
		goto F
	}
	J = I
	goto E
B:
	L = o + 1
	bg = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(bg) <= uint32(L) {
		goto M
	}
	at = ar
	au = o
N:
	*(*uint8)(unsafe.Add(a, uint32(au+at)+16)) = uint8(V)
	bk = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = L
	goto C
M:
	bh = Fn11745(m, b+8, L, 0)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(as)+12))
	at = as
	au = bj
	goto N
k:
	v = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if N != 0 {
		goto O
	}
	P = v
P:
	bp = Fn11745(m, b+8, P, 0)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+8))
	br = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	Q = P
	az = br
	aA = ay
Q:
	if v == 0 {
		w = Q
		goto e
	}
	aB = 16
	base.MemoryCopy(m, az+aA+aB, l5+aB, v)
	w = Q
	goto e
O:
	ax = *(*int32)(unsafe.Add(a, uint32(N)+12))
	O = ax + v
	bo = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(O) < uint32(bo) {
		Q = O
		az = ax
		aA = N
		goto Q
	}
	P = O
	goto P
l:
	T = 1
	goto n
}
func Fn8060(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aL, c, aa, ab, ac, aM, ad, ae, af, ag, ah, ai, aj, ak, d, p int32
	var q, r, s, t, u, v, w, al, x, e, f, b, y, z, A, B int32
	var C, D, E, F, G, H, I, J, K, L, N, O, i, aN, aO, P int32
	var am, Q, an, j, R, n, S, k, T, ao, U, g, V, o, W, ap int32
	var X, h, Y, l, Z, aP, aQ, aq, ar, as, at, au, av, aw, ax, ay int32
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int32
	aL = m.G0
	c = aL - 256
	m.G0 = c
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	ab = aa + l1
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = ab
	ac = int32(uint32(l1) >> 2)
	if uint32(ab) < uint32(aa) {
		aM = *(*int32)(unsafe.Add(a, uint32(l2)+36))
		*(*int32)(unsafe.Add(a, uint32(l2)+36)) = aM + 1
	} else {
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	af = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ac != 0 {
		d = l0
		p = ad
		q = ae
		r = af
		s = ag
		t = ah
		u = ai
		v = aj
		w = ak
		al = ac
		for {
			x = *(*int32)(unsafe.Add(a, uint32(d)))
			e = 16
			f = -16711936
			b = 8
			*(*int32)(unsafe.Add(a, uint32(c))) = int32(uint32((x^base.I32_rotr(x, e))&f)>>(uint(b)%32)) ^ base.I32_rotr(x, b)
			y = *(*int32)(unsafe.Add(a, uint32(d)+4))
			*(*int32)(unsafe.Add(a, uint32(c)+4)) = int32(uint32((y^base.I32_rotr(y, e))&f)>>(uint(b)%32)) ^ base.I32_rotr(y, b)
			z = *(*int32)(unsafe.Add(a, uint32(d)+8))
			*(*int32)(unsafe.Add(a, uint32(c)+8)) = int32(uint32((z^base.I32_rotr(z, e))&f)>>(uint(b)%32)) ^ base.I32_rotr(z, b)
			A = *(*int32)(unsafe.Add(a, uint32(d)+12))
			*(*int32)(unsafe.Add(a, uint32(c)+12)) = int32(uint32((A^base.I32_rotr(A, e))&f)>>(uint(b)%32)) ^ base.I32_rotr(A, b)
			B = *(*int32)(unsafe.Add(a, uint32(d)+16))
			*(*int32)(unsafe.Add(a, uint32(c)+16)) = int32(uint32((B^base.I32_rotr(B, e))&f)>>(uint(b)%32)) ^ base.I32_rotr(B, b)
			C = *(*int32)(unsafe.Add(a, uint32(d)+20))
			*(*int32)(unsafe.Add(a, uint32(c)+20)) = int32(uint32((C^base.I32_rotr(C, e))&f)>>(uint(b)%32)) ^ base.I32_rotr(C, b)
			D = *(*int32)(unsafe.Add(a, uint32(d)+24))
			*(*int32)(unsafe.Add(a, uint32(c)+24)) = int32(uint32((D^base.I32_rotr(D, e))&f)>>(uint(b)%32)) ^ base.I32_rotr(D, b)
			E = *(*int32)(unsafe.Add(a, uint32(d)+28))
			*(*int32)(unsafe.Add(a, uint32(c)+28)) = int32(uint32((E^base.I32_rotr(E, e))&f)>>(uint(b)%32)) ^ base.I32_rotr(E, b)
			F = *(*int32)(unsafe.Add(a, uint32(d)+32))
			*(*int32)(unsafe.Add(a, uint32(c)+32)) = int32(uint32((F^base.I32_rotr(F, e))&f)>>(uint(b)%32)) ^ base.I32_rotr(F, b)
			G = *(*int32)(unsafe.Add(a, uint32(d)+36))
			*(*int32)(unsafe.Add(a, uint32(c)+36)) = int32(uint32((G^base.I32_rotr(G, e))&f)>>(uint(b)%32)) ^ base.I32_rotr(G, b)
			H = *(*int32)(unsafe.Add(a, uint32(d)+40))
			*(*int32)(unsafe.Add(a, uint32(c)+40)) = int32(uint32((H^base.I32_rotr(H, e))&f)>>(uint(b)%32)) ^ base.I32_rotr(H, b)
			I = *(*int32)(unsafe.Add(a, uint32(d)+44))
			*(*int32)(unsafe.Add(a, uint32(c)+44)) = int32(uint32((I^base.I32_rotr(I, e))&f)>>(uint(b)%32)) ^ base.I32_rotr(I, b)
			J = *(*int32)(unsafe.Add(a, uint32(d)+48))
			*(*int32)(unsafe.Add(a, uint32(c)+48)) = int32(uint32((J^base.I32_rotr(J, e))&f)>>(uint(b)%32)) ^ base.I32_rotr(J, b)
			K = *(*int32)(unsafe.Add(a, uint32(d)+52))
			*(*int32)(unsafe.Add(a, uint32(c)+52)) = int32(uint32((K^base.I32_rotr(K, e))&f)>>(uint(b)%32)) ^ base.I32_rotr(K, b)
			L = *(*int32)(unsafe.Add(a, uint32(d)+56))
			*(*int32)(unsafe.Add(a, uint32(c)+56)) = int32(uint32((L^base.I32_rotr(L, e))&f)>>(uint(b)%32)) ^ base.I32_rotr(L, b)
			N = *(*int32)(unsafe.Add(a, uint32(d)+60))
			*(*int32)(unsafe.Add(a, uint32(c)+60)) = int32(uint32((N^base.I32_rotr(N, e))&f)>>(uint(b)%32)) ^ base.I32_rotr(N, b)
			O = 0
			for {
				i = c + O
				aN = *(*int32)(unsafe.Add(a, uint32(i)))
				aO = *(*int32)(unsafe.Add(a, uint32(i+36)))
				P = *(*int32)(unsafe.Add(a, uint32(i+56)))
				am = 4
				Q = *(*int32)(unsafe.Add(a, uint32(i+am)))
				*(*int32)(unsafe.Add(a, uint32(i - -64))) = aN + (aO + (base.I32_rotl(P, int32(15)) ^ base.I32_rotl(P, int32(13)) ^ int32(uint32(P)>>10))) + (base.I32_rotl(Q, int32(25)) ^ base.I32_rotl(Q, int32(14)) ^ int32(uint32(Q)>>3))
				an = O + am
				if an != 192 {
					O = an
					continue
				}
				break
				break
			}
			R = v
			S = r
			T = u
			U = t
			V = s
			W = 0
			X = p
			Y = w
			Z = q
			j = R
			n = S
			k = T
			ao = U
			g = V
			o = W
			ap = X
			h = Y
			l = Z
			for {
				aP = *(*int32)(unsafe.Add(a, uint32(c+o)))
				aQ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[97])))
				aq = aP + (aQ + (ap + (l ^ (l^n)&g) + (base.I32_rotl(g, int32(26)) ^ base.I32_rotl(g, int32(21)) ^ base.I32_rotl(g, int32(7)))))
				ar = aq + (base.I32_rotl(h, int32(30)) ^ base.I32_rotl(h, int32(19)) ^ base.I32_rotl(h, int32(10)) + (h&(j^k) ^ j&k))
				as = aq + ao
				at = o + 4
				if at != 256 {
					R = h
					S = g
					T = j
					U = k
					V = as
					W = at
					X = l
					Y = ar
					Z = n
					j = R
					n = S
					k = T
					ao = U
					g = V
					o = W
					ap = X
					h = Y
					l = Z
					continue
				}
				break
				break
			}
			au = p + l
			av = q + n
			aw = g + r
			ax = as + s
			ay = k + t
			az = j + u
			aA = h + v
			aB = w + ar
			aC = al - 16
			if aC != 0 {
				d = d - -64
				p = au
				q = av
				r = aw
				s = ax
				t = ay
				u = az
				v = aA
				w = aB
				al = aC
				continue
			}
			break
			break
		}
		aD = au
		aE = av
		aF = aw
		aG = ax
		aH = ay
		aI = az
		aJ = aA
		aK = aB
	} else {
		aD = ad
		aE = ae
		aF = af
		aG = ag
		aH = ah
		aI = ai
		aJ = aj
		aK = ak
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = aD
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = aE
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = aF
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = aG
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(l2))) = aK
	m.G0 = c + 256
	return
}
func Fn8062(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ay, ac, s, az, aA, t, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int64
	var aL, aM, aN, aO, aP, aQ, bu, aR, aS, aT, aU, aV, aW, aX, aY, ad int64
	var ae, af, ag, ah, ai, aj, ak, u, b, c, d, e, f, g, h, v int64
	var w, x, y, z, A, B, C, D, E, F, G, H, I, J, bv, bw int64
	var al, am, V, an, Z, ao, W, ap, aZ, aq, T, ar, a0, as, U, at int64
	var X, au, bx, by, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int64
	var bd, be, bf, bg, bh, bi, bj, K, k, l, n, o, p, q, r, L int64
	var N, O, P, Q, R, S int64
	var av, aa, bk, bl, bm, bn, bz, i, bo, j, bp, aw, Y, bq, br, ab int32
	var ax, bs, bt int32
	ay = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	ac = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	s = ay + ac
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = s
	az = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	if uint64(s) < uint64(ay) {
		aA = az + 1
		*(*int64)(unsafe.Add(a, uint32(l0)+72)) = aA
		t = aA
	} else {
		t = az
	}
	av = l0 + 88
	if 111 < uint64(ac) {
		aa = 240
	} else {
		aa = 112
	}
	bk = base.I32_wrap_i64(ac)
	bl = aa - bk
	if bl != 0 {
		base.MemoryCopy(m, av+bk, int32(23091104), bl)
	} else {
	}
	bm = av + aa
	aB = 37
	aC = 65280
	aD = 21
	aE = 16711680
	aF = 5
	aG = 4278190080
	aH = 11
	aI = 1095216660480
	aJ = 27
	aK = 280375465082880
	aL = 43
	aM = 71776119061217280
	*(*int64)(unsafe.Add(a, uint32(bm+8))) = int64(uint64(s)>>53)&255 | (int64(uint64(s)>>(uint(aB)%64))&aC | (int64(uint64(s)>>(uint(aD)%64))&aE | (int64(uint64(s)>>(uint(aF)%64))&aG | (s<<(uint(aH)%64)&aI | (s<<(uint(aJ)%64)&aK | (s<<(uint(aL)%64)&aM | s<<59))))))
	aN = t << 3
	aO = 56
	*(*int64)(unsafe.Add(a, uint32(bm))) = int64(uint64(t)>>(uint(aB)%64))&aC | (int64(uint64(t)>>(uint(aD)%64))&aE | (int64(uint64(t)>>(uint(aF)%64))&aG | (t<<(uint(aH)%64)&aI | (t<<(uint(aJ)%64)&aK | (t<<(uint(aL)%64)&aM | (aN|int64(uint64(s)>>61))<<(uint(aO)%64)))))) | int64(uint64(aN)>>(uint(aO)%64))
	bn = aa + 16
	bz = m.G0
	i = bz - 640
	m.G0 = i
	aP = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	aQ = aP + base.I64_extend_i32_u(bn)
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = aQ
	bo = int32(uint32(bn) >> 3)
	if uint64(aQ) < uint64(aP) {
		bu = *(*int64)(unsafe.Add(a, uint32(l0)+72))
		*(*int64)(unsafe.Add(a, uint32(l0)+72)) = bu + 1
	} else {
	}
	aR = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	aS = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	aT = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	aU = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	aV = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	aW = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	aX = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	aY = *(*int64)(unsafe.Add(a, uint32(l0)))
	if bo != 0 {
		j = av
		ad = aR
		ae = aS
		af = aT
		ag = aU
		ah = aV
		ai = aW
		aj = aX
		ak = aY
		bp = bo
		for {
			u = *(*int64)(unsafe.Add(a, uint32(j)))
			b = 56
			c = 65280
			d = 40
			e = 16711680
			f = 24
			g = 4278190080
			h = 8
			*(*int64)(unsafe.Add(a, uint32(i))) = u<<(uint(b)%64) | u&c<<(uint(d)%64) | (u&e<<(uint(f)%64) | u&g<<(uint(h)%64)) | (int64(uint64(u)>>(uint(h)%64))&g | int64(uint64(u)>>(uint(f)%64))&e | (int64(uint64(u)>>(uint(d)%64))&c | int64(uint64(u)>>(uint(b)%64))))
			v = *(*int64)(unsafe.Add(a, uint32(j)+8))
			*(*int64)(unsafe.Add(a, uint32(i)+8)) = v<<(uint(b)%64) | v&c<<(uint(d)%64) | (v&e<<(uint(f)%64) | v&g<<(uint(h)%64)) | (int64(uint64(v)>>(uint(h)%64))&g | int64(uint64(v)>>(uint(f)%64))&e | (int64(uint64(v)>>(uint(d)%64))&c | int64(uint64(v)>>(uint(b)%64))))
			w = *(*int64)(unsafe.Add(a, uint32(j)+16))
			*(*int64)(unsafe.Add(a, uint32(i)+16)) = w<<(uint(b)%64) | w&c<<(uint(d)%64) | (w&e<<(uint(f)%64) | w&g<<(uint(h)%64)) | (int64(uint64(w)>>(uint(h)%64))&g | int64(uint64(w)>>(uint(f)%64))&e | (int64(uint64(w)>>(uint(d)%64))&c | int64(uint64(w)>>(uint(b)%64))))
			x = *(*int64)(unsafe.Add(a, uint32(j)+24))
			*(*int64)(unsafe.Add(a, uint32(i)+24)) = x<<(uint(b)%64) | x&c<<(uint(d)%64) | (x&e<<(uint(f)%64) | x&g<<(uint(h)%64)) | (int64(uint64(x)>>(uint(h)%64))&g | int64(uint64(x)>>(uint(f)%64))&e | (int64(uint64(x)>>(uint(d)%64))&c | int64(uint64(x)>>(uint(b)%64))))
			y = *(*int64)(unsafe.Add(a, uint32(j)+32))
			*(*int64)(unsafe.Add(a, uint32(i)+32)) = y<<(uint(b)%64) | y&c<<(uint(d)%64) | (y&e<<(uint(f)%64) | y&g<<(uint(h)%64)) | (int64(uint64(y)>>(uint(h)%64))&g | int64(uint64(y)>>(uint(f)%64))&e | (int64(uint64(y)>>(uint(d)%64))&c | int64(uint64(y)>>(uint(b)%64))))
			z = *(*int64)(unsafe.Add(a, uint32(j)+40))
			*(*int64)(unsafe.Add(a, uint32(i)+40)) = z<<(uint(b)%64) | z&c<<(uint(d)%64) | (z&e<<(uint(f)%64) | z&g<<(uint(h)%64)) | (int64(uint64(z)>>(uint(h)%64))&g | int64(uint64(z)>>(uint(f)%64))&e | (int64(uint64(z)>>(uint(d)%64))&c | int64(uint64(z)>>(uint(b)%64))))
			A = *(*int64)(unsafe.Add(a, uint32(j)+48))
			*(*int64)(unsafe.Add(a, uint32(i)+48)) = A<<(uint(b)%64) | A&c<<(uint(d)%64) | (A&e<<(uint(f)%64) | A&g<<(uint(h)%64)) | (int64(uint64(A)>>(uint(h)%64))&g | int64(uint64(A)>>(uint(f)%64))&e | (int64(uint64(A)>>(uint(d)%64))&c | int64(uint64(A)>>(uint(b)%64))))
			B = *(*int64)(unsafe.Add(a, uint32(j)+56))
			*(*int64)(unsafe.Add(a, uint32(i)+56)) = B<<(uint(b)%64) | B&c<<(uint(d)%64) | (B&e<<(uint(f)%64) | B&g<<(uint(h)%64)) | (int64(uint64(B)>>(uint(h)%64))&g | int64(uint64(B)>>(uint(f)%64))&e | (int64(uint64(B)>>(uint(d)%64))&c | int64(uint64(B)>>(uint(b)%64))))
			C = *(*int64)(unsafe.Add(a, uint32(j)+64))
			*(*int64)(unsafe.Add(a, uint32(i)+64)) = C<<(uint(b)%64) | C&c<<(uint(d)%64) | (C&e<<(uint(f)%64) | C&g<<(uint(h)%64)) | (int64(uint64(C)>>(uint(h)%64))&g | int64(uint64(C)>>(uint(f)%64))&e | (int64(uint64(C)>>(uint(d)%64))&c | int64(uint64(C)>>(uint(b)%64))))
			D = *(*int64)(unsafe.Add(a, uint32(j)+72))
			*(*int64)(unsafe.Add(a, uint32(i)+72)) = D<<(uint(b)%64) | D&c<<(uint(d)%64) | (D&e<<(uint(f)%64) | D&g<<(uint(h)%64)) | (int64(uint64(D)>>(uint(h)%64))&g | int64(uint64(D)>>(uint(f)%64))&e | (int64(uint64(D)>>(uint(d)%64))&c | int64(uint64(D)>>(uint(b)%64))))
			E = *(*int64)(unsafe.Add(a, uint32(j)+80))
			*(*int64)(unsafe.Add(a, uint32(i)+80)) = E<<(uint(b)%64) | E&c<<(uint(d)%64) | (E&e<<(uint(f)%64) | E&g<<(uint(h)%64)) | (int64(uint64(E)>>(uint(h)%64))&g | int64(uint64(E)>>(uint(f)%64))&e | (int64(uint64(E)>>(uint(d)%64))&c | int64(uint64(E)>>(uint(b)%64))))
			F = *(*int64)(unsafe.Add(a, uint32(j)+88))
			*(*int64)(unsafe.Add(a, uint32(i)+88)) = F<<(uint(b)%64) | F&c<<(uint(d)%64) | (F&e<<(uint(f)%64) | F&g<<(uint(h)%64)) | (int64(uint64(F)>>(uint(h)%64))&g | int64(uint64(F)>>(uint(f)%64))&e | (int64(uint64(F)>>(uint(d)%64))&c | int64(uint64(F)>>(uint(b)%64))))
			G = *(*int64)(unsafe.Add(a, uint32(j)+96))
			*(*int64)(unsafe.Add(a, uint32(i)+96)) = G<<(uint(b)%64) | G&c<<(uint(d)%64) | (G&e<<(uint(f)%64) | G&g<<(uint(h)%64)) | (int64(uint64(G)>>(uint(h)%64))&g | int64(uint64(G)>>(uint(f)%64))&e | (int64(uint64(G)>>(uint(d)%64))&c | int64(uint64(G)>>(uint(b)%64))))
			H = *(*int64)(unsafe.Add(a, uint32(j)+104))
			*(*int64)(unsafe.Add(a, uint32(i)+104)) = H<<(uint(b)%64) | H&c<<(uint(d)%64) | (H&e<<(uint(f)%64) | H&g<<(uint(h)%64)) | (int64(uint64(H)>>(uint(h)%64))&g | int64(uint64(H)>>(uint(f)%64))&e | (int64(uint64(H)>>(uint(d)%64))&c | int64(uint64(H)>>(uint(b)%64))))
			I = *(*int64)(unsafe.Add(a, uint32(j)+112))
			*(*int64)(unsafe.Add(a, uint32(i)+112)) = I<<(uint(b)%64) | I&c<<(uint(d)%64) | (I&e<<(uint(f)%64) | I&g<<(uint(h)%64)) | (int64(uint64(I)>>(uint(h)%64))&g | int64(uint64(I)>>(uint(f)%64))&e | (int64(uint64(I)>>(uint(d)%64))&c | int64(uint64(I)>>(uint(b)%64))))
			J = *(*int64)(unsafe.Add(a, uint32(j)+120))
			*(*int64)(unsafe.Add(a, uint32(i)+120)) = J<<(uint(b)%64) | J&c<<(uint(d)%64) | (J&e<<(uint(f)%64) | J&g<<(uint(h)%64)) | (int64(uint64(J)>>(uint(h)%64))&g | int64(uint64(J)>>(uint(f)%64))&e | (int64(uint64(J)>>(uint(d)%64))&c | int64(uint64(J)>>(uint(b)%64))))
			aw = 0
			for {
				Y = i + aw
				bv = *(*int64)(unsafe.Add(a, uint32(Y)))
				bw = *(*int64)(unsafe.Add(a, uint32(Y+72)))
				al = *(*int64)(unsafe.Add(a, uint32(Y+112)))
				bq = 8
				am = *(*int64)(unsafe.Add(a, uint32(Y+bq)))
				*(*int64)(unsafe.Add(a, uint32(Y+128))) = bv + (bw + (base.I64_rotl(al, int64(45)) ^ base.I64_rotl(al, int64(3)) ^ int64(uint64(al)>>6))) + (base.I64_rotl(am, int64(63)) ^ base.I64_rotl(am, int64(56)) ^ int64(uint64(am)>>7))
				br = aw + bq
				if br != 512 {
					aw = br
					continue
				}
				break
				break
			}
			ax = 0
			an = aj
			ao = af
			ap = ai
			aq = ah
			ar = ag
			as = ad
			at = ak
			au = ae
			ab = ax
			V = an
			Z = ao
			W = ap
			aZ = aq
			T = ar
			a0 = as
			U = at
			X = au
			for {
				bx = *(*int64)(unsafe.Add(a, uint32(ab+i)))
				by = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[98])))
				a1 = bx + (by + (a0 + (X ^ (X^Z)&T) + (base.I64_rotl(T, int64(50)) ^ base.I64_rotl(T, int64(46)) ^ base.I64_rotl(T, int64(23)))))
				a2 = a1 + (base.I64_rotl(U, int64(36)) ^ base.I64_rotl(U, int64(30)) ^ base.I64_rotl(U, int64(25)) + (U&(V^W) ^ V&W))
				a3 = a1 + aZ
				bs = ab + 8
				if bs != 640 {
					ax = bs
					an = U
					ao = T
					ap = V
					aq = W
					ar = a3
					as = X
					at = a2
					au = Z
					ab = ax
					V = an
					Z = ao
					W = ap
					aZ = aq
					T = ar
					a0 = as
					U = at
					X = au
					continue
				}
				break
				break
			}
			a4 = ad + X
			a5 = ae + Z
			a6 = T + af
			a7 = a3 + ag
			a8 = W + ah
			a9 = V + ai
			ba = U + aj
			bb = ak + a2
			bt = bp - 16
			if bt != 0 {
				j = j + 128
				ad = a4
				ae = a5
				af = a6
				ag = a7
				ah = a8
				ai = a9
				aj = ba
				ak = bb
				bp = bt
				continue
			}
			break
			break
		}
		bc = a4
		bd = a5
		be = a6
		bf = a7
		bg = a8
		bh = a9
		bi = ba
		bj = bb
	} else {
		bc = aR
		bd = aS
		be = aT
		bf = aU
		bg = aV
		bh = aW
		bi = aX
		bj = aY
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = bc
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = bd
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = be
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bf
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bg
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bh
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bi
	*(*int64)(unsafe.Add(a, uint32(l0))) = bj
	m.G0 = i + 640
	K = *(*int64)(unsafe.Add(a, uint32(l0)))
	k = 56
	l = 65280
	n = 40
	o = 16711680
	p = 24
	q = 4278190080
	r = 8
	*(*int64)(unsafe.Add(a, uint32(l1))) = K<<(uint(k)%64) | K&l<<(uint(n)%64) | (K&o<<(uint(p)%64) | K&q<<(uint(r)%64)) | (int64(uint64(K)>>(uint(r)%64))&q | int64(uint64(K)>>(uint(p)%64))&o | (int64(uint64(K)>>(uint(n)%64))&l | int64(uint64(K)>>(uint(k)%64))))
	L = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = L<<(uint(k)%64) | L&l<<(uint(n)%64) | (L&o<<(uint(p)%64) | L&q<<(uint(r)%64)) | (int64(uint64(L)>>(uint(r)%64))&q | int64(uint64(L)>>(uint(p)%64))&o | (int64(uint64(L)>>(uint(n)%64))&l | int64(uint64(L)>>(uint(k)%64))))
	N = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = N<<(uint(k)%64) | N&l<<(uint(n)%64) | (N&o<<(uint(p)%64) | N&q<<(uint(r)%64)) | (int64(uint64(N)>>(uint(r)%64))&q | int64(uint64(N)>>(uint(p)%64))&o | (int64(uint64(N)>>(uint(n)%64))&l | int64(uint64(N)>>(uint(k)%64))))
	O = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = O<<(uint(k)%64) | O&l<<(uint(n)%64) | (O&o<<(uint(p)%64) | O&q<<(uint(r)%64)) | (int64(uint64(O)>>(uint(r)%64))&q | int64(uint64(O)>>(uint(p)%64))&o | (int64(uint64(O)>>(uint(n)%64))&l | int64(uint64(O)>>(uint(k)%64))))
	P = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = P<<(uint(k)%64) | P&l<<(uint(n)%64) | (P&o<<(uint(p)%64) | P&q<<(uint(r)%64)) | (int64(uint64(P)>>(uint(r)%64))&q | int64(uint64(P)>>(uint(p)%64))&o | (int64(uint64(P)>>(uint(n)%64))&l | int64(uint64(P)>>(uint(k)%64))))
	Q = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = Q<<(uint(k)%64) | Q&l<<(uint(n)%64) | (Q&o<<(uint(p)%64) | Q&q<<(uint(r)%64)) | (int64(uint64(Q)>>(uint(r)%64))&q | int64(uint64(Q)>>(uint(p)%64))&o | (int64(uint64(Q)>>(uint(n)%64))&l | int64(uint64(Q)>>(uint(k)%64))))
	R = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = R<<(uint(k)%64) | R&l<<(uint(n)%64) | (R&o<<(uint(p)%64) | R&q<<(uint(r)%64)) | (int64(uint64(R)>>(uint(r)%64))&q | int64(uint64(R)>>(uint(p)%64))&o | (int64(uint64(R)>>(uint(n)%64))&l | int64(uint64(R)>>(uint(k)%64))))
	S = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(l1)+56)) = S<<(uint(k)%64) | S&l<<(uint(n)%64) | (S&o<<(uint(p)%64) | S&q<<(uint(r)%64)) | (int64(uint64(S)>>(uint(r)%64))&q | int64(uint64(S)>>(uint(p)%64))&o | (int64(uint64(S)>>(uint(n)%64))&l | int64(uint64(S)>>(uint(k)%64))))
	return l1
}
func Fn8854(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var B, aa, h, C, D, E, s, F, t, d, o, G, f, i, u, ab int32
	var ac, H, v, I, ad, J, K, ae, L, N, af, ag, ah, e, O, w int32
	var P, ai, Q, aj, R, ak, b, c, p, g, j, k, al, am, an, x int32
	var S, T, U, l, ao, ap, aq, V, y, W, X, q, r, z, A, Y int32
	var Z, n int32
	var ar, as, at, au int64
	B = 0
	aa = m.G0
	h = aa - 16
	m.G0 = h
	if l1 == B {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = D + 1
	s = E + int32(uint32(l2+9)>>3)
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = s
	if l2 != 0 {
		goto h
	}
i:
	n = 0
b:
	m.G0 = h + 16
	return n
g:
	n = 1
	goto b
h:
	F = 4
	t = E
	d = l1
	o = l3
	G = s
	f = B
	i = s
	u = F
j:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if u&ab != 0 {
		goto k
	}
	H = i - D
	if uint32(C) <= uint32(H) {
		goto l
	}
	L = 12
	N = o + 84
	af = *(*int32)(unsafe.Add(a, uint32(N)))
	ag = *(*int32)(unsafe.Add(a, uint32(af*L)+uint32(_consts[99])))
	m.T0[ag].(func(*base.Module, int32, int32, int32, int32))(m, d, o, C-H, h+L)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if e == 0 {
		goto m
	}
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[100])))
	if aj != 1 {
		goto n
	}
	R = 1
	ak = *(*int32)(unsafe.Add(a, uint32(N)))
	switch ak {
	case 0, 246:
		c = e
		p = R
		g = 116
		j = e
		goto f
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
	case 6:
		goto t
	case 7:
		goto u
	case 8:
		goto v
	case 9:
		goto w
	case 10, 14:
		goto x
	case 11:
		goto y
	case 12:
		goto z
	case 13:
		goto A
	case 15, 253, 254:
		goto B
	case 16:
		goto C
	default:
	case 242, 249, 250, 251, 252:
		goto D
	case 247:
		goto E
	case 248:
		goto F
	case 255:
		goto G
	}
	b = 129
a:
	c = e
	p = R
	g = b
	j = e
f:
	if p&1 == 0 {
		l = j
		goto d
	}
	k = *(*int32)(unsafe.Add(a, _consts[101]))
	if k == 0 {
		l = j
		goto d
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if al == 6 {
		goto H
	}
	x = c
	S = c - i
I:
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if T != g {
		goto J
	}
K:
	as = *(*int64)(unsafe.Add(a, uint32(k)+1304))
	*(*int64)(unsafe.Add(a, uint32(k)+1304)) = as + base.I64_extend_i32_u(S)
	l = x
d:
	if (base.B2i32(l5 == 0)|(p^-1))&1 != 0 {
		goto L
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if ao == 6 {
		goto M
	}
	V = c - i
	y = c
N:
	W = *(*int32)(unsafe.Add(a, uint32(l5)))
	if W != g {
		goto O
	}
P:
	au = *(*int64)(unsafe.Add(a, uint32(l5)+1304))
	*(*int64)(unsafe.Add(a, uint32(l5)+1304)) = au + base.I64_extend_i32_u(V)
	q = c
	r = y
e:
	z = 1
	A = u << (uint(z) % 32) & 254
	if uint32(A) <= uint32(z) {
		goto Q
	}
	Y = A
R:
	Z = d + 16
	if uint32(Z) < uint32(l1+l2<<(uint(F)%32)) {
		t = t + base.B2i32(A == 0)
		d = Z
		o = o + 96
		G = q
		f = f + 1
		i = r
		u = Y
		goto j
	}
	goto i
k:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 1
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[100])))
	c = G
	p = ac
	g = 109
	j = i
	goto f
l:
	if f != 0 {
		goto S
	}
T:
	K = 0
	Fn8929(m, K, 2, 8889974, K)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	n = 1
	goto b
S:
	v = l1
	I = f
U:
	Fn11805(m, v)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	J = I - 1
	if J != 0 {
		v = v + 16
		I = J
		goto U
	}
	goto T
c:
	return 0
m:
	O = 1
	if f == 0 {
		n = O
		goto b
	}
	w = l1
	P = f
V:
	Fn11805(m, w)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	Q = P - 1
	if Q != 0 {
		w = w + 16
		P = Q
		goto V
	}
	n = O
	goto b
n:
	q = e
	r = e
	goto e
G:
	b = 128
	goto a
D:
	b = 125
	goto a
F:
	b = 127
	goto a
E:
	b = 126
	goto a
C:
	b = 110
	goto a
B:
	b = 124
	goto a
A:
	b = 120
	goto a
z:
	b = 122
	goto a
y:
	b = 121
	goto a
x:
	b = 119
	goto a
w:
	b = 113
	goto a
v:
	b = 115
	goto a
u:
	b = 123
	goto a
t:
	b = 109
	goto a
s:
	b = 118
	goto a
r:
	b = 117
	goto a
q:
	b = 114
	goto a
p:
	b = 112
	goto a
o:
	b = 111
	goto a
H:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	an = *(*int32)(unsafe.Add(a, uint32(am)+12))
	x = j
	S = an
	goto I
J:
	U = k + g<<3
	ar = *(*int64)(unsafe.Add(a, uint32(U)+8))
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = ar + 1
	if T == 162 {
		l = x
		goto d
	}
	goto K
L:
	q = c
	r = l
	goto e
M:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	V = aq
	y = l
	goto N
O:
	X = l5 + 8 + g<<3
	at = *(*int64)(unsafe.Add(a, uint32(X)))
	*(*int64)(unsafe.Add(a, uint32(X))) = at + 1
	if W == 162 {
		q = c
		r = y
		goto e
	}
	goto P
Q:
	Y = z
	goto R
}
func Fn9235(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, af, ag, b, e, z, ah, p, h, A, f, i, j, ai, c, aj int32
	var B, C, ak, al, D, E, am, F, q, an, G, ao, ap, aq, ar, r int32
	var s, H, as, at, l, I, au, av, aw, J, K, ax, ay, L, az, N int32
	var aA, aB, aC, aD, O, aE, k, aF, P, aG, aH, aI, aJ, g, aK, aL int32
	var Q, t, R, aM, aN, S, aO, T, U, u, V, aP, aQ, W, aR, X int32
	var v, Y, Z, aS, aT, aU, aV, aa, aW, ab, aX, aY, ac, w, aZ, a0 int32
	var n, a1, a2, o, x, a3, a4, ad, a5, a6, a7, d, y, a8 int32
	_, _, _ = ao, aG, aS
	ae = m.G0
	m.G0 = ae - 32
	af = m.G0
	if af < 0 {
		goto q
	}
	if l1&40 == 0 {
		goto r
	}
s:
	b = l0
	e = l1
t:
	z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if z != 0 {
		goto u
	}
	p = 0
v:
	h = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if h&32 == 0 {
		goto w
	}
x:
	f = 1
g:
	i = 1
	j = int32(*(*uint16)(unsafe.Add(a, uint32(b)+64)))
	switch int32(uint32(j)>>(uint(i)%32)) & 3 {
	case 0:
		c = e
		goto h
	case 1:
		goto y
	default:
		d = i
	}
b:
	y = d
i:
	a8 = m.G0
	m.G0 = a8 + 32
	return y
q:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if ag&4 != 0 {
		d = 1
		goto b
	}
	goto s
z:
	if f == 0 {
		goto j
	}
	if j&96 != 64 {
		goto j
	}
	al = j | 16
	*(*uint16)(unsafe.Add(a, uint32(b)+64)) = uint16(al)
	y = 0
	goto i
u:
	ah = *(*int32)(unsafe.Add(a, uint32(z)+16))
	p = ah
	goto v
w:
	A = int32(uint32(e)>>2) & 1
	if e&8 == 0 {
		f = A
		goto g
	}
	if h&512 == 0 {
		f = A
		goto g
	}
	goto x
h:
	aj = (j+2)&6 | j&65529
	*(*uint16)(unsafe.Add(a, uint32(b)+64)) = uint16(aj)
	if c&40 != 8 {
		goto d
	}
	if c&3 == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if B == 0 {
		goto d
	}
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = C
	ak = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if ak&4 == C {
		b = B
		e = c&-106 | 65
		goto t
	}
	d = i
	goto b
y:
	if e&32 == 0 {
		d = i
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ai != 0 {
		d = i
		goto b
	}
	c = e | 8
	goto h
d:
	goto z
j:
	D = 0
	E = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if D <= h {
		goto A
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if E == 0 {
		r = F
		s = h
		goto k
	}
	q = F
B:
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if an == 0 {
		r = q
		s = h
		goto k
	}
	G = 0
	ao = Fn9236(m, b, G, G, 2)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	r = ar
	s = aq
k:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s & 2147483647
	H = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if H == 0 {
		goto C
	}
	as = m.T0[H].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	l = as
l:
	if c&8 != 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if I == 0 {
		goto e
	}
	Fn11507(m, I)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if c&64 != 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn11505(m, av)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
e:
	J = 1
	if c&J == 0 {
		g = J
		goto c
	}
	if f != 0 {
		goto m
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(b)+64)))
	if K&96 != 64 {
		goto m
	}
	ax = K & 65497
	*(*uint16)(unsafe.Add(a, uint32(b)+64)) = uint16(ax)
	ay = *(*int32)(unsafe.Add(a, uint32(b)+92))
	L = Fn27952(m, ay)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if L != 0 {
		goto D
	}
	N = l
E:
	y = N
	goto i
A:
	if E == 0 {
		l = D
		goto l
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	q = am
	goto B
a:
	return 0
C:
	l = 0
	goto l
c:
	if c&2 == 0 {
		goto n
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aK != 0 {
		goto F
	}
G:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if Q != 0 {
		goto H
	}
I:
	U = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if U != 0 {
		goto J
	}
K:
	v = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if v == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(v)))
	if Y == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if Z == 0 {
		goto f
	}
	aS = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, v, b)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
f:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if aU != 0 {
		goto L
	}
M:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aa == 0 {
		goto o
	}
	Fn11524(m, aa)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+132))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if aX&1 != 0 {
		goto N
	}
	Fn9443(m, ab)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
o:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(b)+64)))
	w = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if w != 0 {
		goto O
	}
	n = ac
P:
	if c&16 == 0 {
		o = n
		goto p
	}
	if n&1 == 0 {
		o = n
		goto p
	}
	Fn11326(m, 25638516, 7242, b)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+64)))
	o = a2
p:
	x = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if x != 0 {
		goto Q
	}
	ad = o
R:
	if ad&1 != 0 {
		goto S
	}
	Fn9443(m, b)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
n:
	if p == 0 {
		d = g
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(p)+24))
	Fn11505(m, a6)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	d = g
	goto b
m:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aA != 0 {
		goto T
	}
U:
	aC = *(*int32)(unsafe.Add(a, uint32(b)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	O = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, b, base.B2i32(f == 0))
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	if O != 0 {
		goto V
	}
	k = l
W:
	if f != 0 {
		g = k
		goto c
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(b)+64)))
	if aF&96 != 32 {
		g = k
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if P == 0 {
		g = k
		goto c
	}
	aG = Fn27952(m, P)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(b)+64)))
	aJ = aI & 65439
	*(*uint16)(unsafe.Add(a, uint32(b)+64)) = uint16(aJ)
	g = k
	goto c
D:
	N = L
	goto E
T:
	Fn7623(m, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto U
V:
	k = O
	goto W
F:
	Fn7623(m, b)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto G
H:
	t = Q
X:
	R = *(*int32)(unsafe.Add(a, uint32(t)+56))
	if R != 0 {
		goto Y
	}
	S = t
Z:
	Fn9162(m, S)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if T != 0 {
		t = T
		goto X
	}
	goto I
Y:
	Fn11507(m, R)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+8))
	S = aN
	goto Z
J:
	u = U
aa:
	V = *(*int32)(unsafe.Add(a, uint32(u)+56))
	if V != 0 {
		goto ab
	}
	W = u
ac:
	Fn9162(m, W)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if X != 0 {
		u = X
		goto aa
	}
	goto K
ab:
	Fn11507(m, V)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	W = aQ
	goto ac
L:
	Fn11805(m, b+48)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	goto M
N:
	Fn28045(m, ab)
	a = m.M
	goto o
O:
	if ac&1 != 0 {
		goto ad
	}
	Fn9443(m, w)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+64)))
	n = a0
	goto P
ad:
	Fn28045(m, w)
	a = m.M
	goto ae
Q:
	if o&1 != 0 {
		goto af
	}
	Fn9443(m, x)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+64)))
	ad = a4
	goto R
af:
	Fn28045(m, x)
	a = m.M
	goto ag
S:
	Fn28045(m, b)
	a = m.M
	goto n
}
func Fn9709(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	aL = Fn11745(m, l0, s, 0)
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
	Fn9699(m, l0, i)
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
	bJ = Fn11745(m, l0, P, 0)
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
	Fn9699(m, l0, l2)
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
	bR = Fn11745(m, l0, T, 0)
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
	aQ = Fn11745(m, l0, h, 0)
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
	Fn9696(m, l0, aX, 0)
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
	a9 = Fn11745(m, l0, D, 0)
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
	bp = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	*(*uint8)(unsafe.Add(a, uint32(aB)+18)) = uint8(bp)
	bq = int32(*(*uint16)(unsafe.Add(a, _consts[104])))
	*(*uint16)(unsafe.Add(a, uint32(aB)+16)) = uint16(bq)
	br = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = J
	Fn9698(m, l0, l, l2+2)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	Fn9699(m, l0, i)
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
	bw = Fn11745(m, l0, d, 0)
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
	a1 = Fn11745(m, l0, x, 0)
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
	a4 = int32(*(*uint16)(unsafe.Add(a, _consts[105])))
	*(*uint16)(unsafe.Add(a, uint32(ag)+20)) = uint16(a4)
	a5 = *(*int32)(unsafe.Add(a, _consts[106]))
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
	Fn9694(m, l0, bi, 0, i)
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
	be = Fn11745(m, l0, G, 0)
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
	bm = Fn11745(m, l0, J, 0)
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
	Fn9699(m, l0, i)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aG = bG
	goto E
L:
	bA = Fn11745(m, l0, p, 0)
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
func Fn9896(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var af, b, d, c, ag, h, ah, ai, i, aj, j, k, ak, y, l, n int32
	var o, z, A, B, p, C, q, al, D, E, am, r, an, ao, s, ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, F, az, G, aA, H, aB, aC int32
	var aD, aE, aF, aG, I, aH, J, aI, K, aJ, aK, aL, aM, aN, aO, aP int32
	var aQ, aR, L, aS, N, aT, O, aU, aV, f, aW, aX, P, t, u, v int32
	var Q, g, R, aY, aZ, S, a0, T, U, w, x, V, W, a1, e, X int32
	var Y, Z, aa, a2, a3, a4, a5, ab, a6, a7, a8, a9, ba, bb, bc, ac int32
	var bd, be, bf, bg, bh, bi, bj, bk, ad, bl, bm, bn, bo, bp, bq, br int32
	var bs, bt, bu, bv, bw, bx, by, bz, ae, bA, bB, bC, bD int32
	_, _, _, _, _, _, _, _, _, _, _, _, _ = at, aB, aE, aJ, aM, aU, a6, a9, bd, bf, br, bx, bB
	af = m.G0
	b = af - 48
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if ag != 256 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if ah != 64 {
		goto e
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if ai != 6 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aj = *(*int32)(unsafe.Add(a, _consts[31]))
	j = *(*int32)(unsafe.Add(a, uint32(aj)+88))
	if i == j {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if k != ak {
		goto e
	}
	y = 16
	l = 0
	if k == l {
		q = l
		goto h
	}
	n = i + y
	o = j + y
	z = k
n:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if A == B {
		goto o
	}
	q = A - B
h:
	if q == 0 {
		goto g
	}
e:
	Fn9913(m, c)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	switch D - 512 {
	case 0:
		goto p
	case 1, 2:
		goto q
	case 3:
		goto r
	default:
	}
	if D != 129 {
		goto i
	}
	f = 0
	aW = m.G0
	m.G0 = aW - 32
	aX = m.G0
	if aX < f {
		goto s
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if P == 0 {
		goto t
	}
	t = f
	u = c + 12
	v = P
	Q = f
u:
	g = *(*int32)(unsafe.Add(a, uint32(u)))
	if g != 0 {
		goto v
	}
	w = t
	x = v
w:
	V = Q + 1
	if uint32(V) < uint32(x) {
		t = w
		u = u + 4
		v = x
		Q = V
		goto u
	}
	W = w
x:
	a1 = m.G0
	m.G0 = a1 + 32
	e = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if W != 0 {
		goto y
	}
	if e == 256 {
		goto z
	}
	bh = *(*int32)(unsafe.Add(a, _consts[107]))
	if uint32(b) <= uint32(bh) {
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, _consts[108]))
	Fn9910(m, b, d)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	Fn9911(m, bi, b, d)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
f:
	if l2 != 0 {
		goto A
	}
	ad = l0
B:
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	Fn9922(m, ad, c, b, bl, l3)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if l2 == 0 {
		goto c
	}
	bn = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bn)
c:
	m.G0 = b + 48
	return
b:
	Fn9882(m)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bq = *(*int32)(unsafe.Add(a, _consts[109]))
	br = Fn9925(m, b+24, c, 1, 0)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, _consts[107]))
	if uint32(b) <= uint32(bt) {
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, _consts[108]))
	Fn9910(m, b, d)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	Fn9911(m, bu, b, d)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = Fn9916(m, bq)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if bz&65534 == 64 {
		goto C
	}
	ae = 4
D:
	bA = *(*int32)(unsafe.Add(a, uint32(c+ae)))
	*(*int32)(unsafe.Add(a, _consts[110])) = bA
	bB = Fn9906(m, l0, 22, b+24, b)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto c
j:
	Fn11874(m, 64, 8784013, 0)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn11874(m, 64, 8534826, 0)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	p = 1
	C = z - p
	if C != 0 {
		n = n + p
		o = o + p
		z = C
		goto n
	}
	q = l
	goto h
a:
	return
q:
	aL = *(*int32)(unsafe.Add(a, _consts[109]))
	aM = Fn9917(m, l0, c, 1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, _consts[107]))
	if uint32(b) <= uint32(aO) {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, _consts[108]))
	Fn9910(m, b, d)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	Fn9911(m, aP, b, d)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	L = Fn9916(m, aL)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	N = 2
	*(*uint8)(unsafe.Add(a, uint32(L)+27)) = uint8(N)
	aT = 24
	*(*uint8)(unsafe.Add(a, uint32(L)+24)) = uint8(aT)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(N)
	O = 0
	aU = Fn9866(m, O, 137, b, O)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto c
d:
	aD = *(*int32)(unsafe.Add(a, _consts[109]))
	aE = Fn9915(m, l0, c, 1, 0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Fn9926(m, b, d, c)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	I = Fn9916(m, aD)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	J = 2
	*(*uint8)(unsafe.Add(a, uint32(I)+27)) = uint8(J)
	aI = 23
	*(*uint8)(unsafe.Add(a, uint32(I)+24)) = uint8(aI)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(J)
	K = 0
	aJ = Fn9866(m, K, 137, b, K)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto c
r:
	as = *(*int32)(unsafe.Add(a, _consts[109]))
	at = Fn9925(m, l0, c, 1, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, _consts[107]))
	if uint32(b) <= uint32(av) {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, _consts[108]))
	Fn9910(m, b, d)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn9911(m, aw, b, d)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	F = Fn9916(m, as)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	G = 2
	*(*uint8)(unsafe.Add(a, uint32(F)+27)) = uint8(G)
	aA = 25
	*(*uint8)(unsafe.Add(a, uint32(F)+24)) = uint8(aA)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(G)
	H = 0
	aB = Fn9866(m, H, 137, b, H)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto c
p:
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	am = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	if am != 256 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(E)+8))
	an = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	if an != 64 {
		goto d
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if ao != 6 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if ap != 7 {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(s)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(s+19)))
	if aq^1112493127|(ar^1397506370) != 0 {
		goto d
	}
	goto i
s:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	W = f
	goto x
v:
	R = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	if aY != 129 {
		goto E
	}
	S = Fn9921(m, R)
	a = m.M
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(S)
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = S
	U = a0
F:
	w = base.B2i32((t|T)&65535 != 0)
	x = U
	goto w
E:
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(g)+2)))
	T = aZ
	U = v
	goto F
y:
	switch e - 512 {
	case 0, 1, 2, 3, 4, 38:
		goto k
	case 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37:
		goto j
	default:
	}
	if 3 <= uint32(e-768) {
		goto G
	}
k:
	X = e
	Y = d
H:
	Z = X & 65535
	switch Z - 512 {
	case 0, 1, 3:
		goto l
	case 2:
		goto m
	default:
	}
	switch Z - 768 {
	case 0, 2:
		goto l
	case 1:
		goto m
	default:
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[107]))
	if uint32(b) <= uint32(a4) {
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[108]))
	ab = 1
	a6 = Fn9919(m, b, d, ab, ab)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	Fn9911(m, a5, b, d)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = Fn9866(m, b, 140, b, 0)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto f
G:
	if e != 256 {
		goto j
	}
	goto k
I:
	Fn11874(m, 64, 8676652, 0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	goto I
l:
	aa = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	X = a2
	Y = aa
	goto H
z:
	bb = Fn9912(m, b+24, d, 0)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb == -1 {
		goto J
	}
	bf = Fn9906(m, b, 31, b+24, 0)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto f
J:
	ac = 0
	bd = Fn9914(m, b, d, ac, ac)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto f
A:
	ad = 0
	goto B
C:
	ae = 20
	goto D
}
func Fn10321(m *base.Module, l0 int32, l1 int32) int32 {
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
	a7 = Fn10323(m, G, H, b, f+12, 0, l0)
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
	Fn11215(m, l)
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
	Fn11804(m, bI)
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
	Fn10322(m, o, a4, l1, l0)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	e = 25638056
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
	aJ = Fn11542(m, d)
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
	aW = Fn11292(m, aV, i, b)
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
	w = Fn11500(m, c)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if w == 0 {
		e = 25638056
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
	aQ = Fn28009(m, s+16, i+16, ac)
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
	Y = Fn11286(m, j)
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
	be = Fn10107(m, g, b, 1, int32(uint32(bd)>>31), f+12)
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
	Fn11804(m, l)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn10324(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var av, f, aw, ax, v, Q, R, ay, n, S, T, U, az, V, b, c int32
	var W, aA, aB, o, aC, p, aD, aE, h, aF, w, aG, aH, d, x, aI int32
	var aJ, aK, aL, i, X, aM, Y, aN, y, z, Z, aO, aa, A, ab, q int32
	var r, aP, ac, aQ, aR, ad, B, ae, C, s, af, aS, aT, aU, aV, aW int32
	var aX, D, aY, aZ, E, ag, a0, F, a1, ah, a2, a3, a4, G, ai, H int32
	var a5, a6, a7, g, a8, a9, I, ba, bb, bc, bd, be, aj, bf, J, bg int32
	var l, bh, t, bi, K, bj, bk, L, ak, bl, j, bm, bn, bo, bp, bq int32
	var br, bs, bt, e, bu, al, am, an, bv, N, ao, bw, u, bx, ap, by int32
	var bz, O, bA, aq, bB, ar, bC, bD, k, bE, as, bF, bG, bH, bI, P int32
	var bJ, at, bK, au, bL, bM, bN int32
	var bO, bP int64
	_, _ = aK, aV
	av = m.G0
	f = av - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = l0 + ax
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if Q == 12 {
		goto p
	}
	n = v
	S = Q
q:
	T = S & 255
	if T != 8 {
		goto r
	}
	V = n
s:
	b = l0 + aw
	c = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	o = aA + aB
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	if W != aC {
		j = c
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if 16 <= p {
		goto t
	}
	if p < 0 {
		goto u
	}
	if p&4 == 0 {
		j = c
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(F)+28))
	if a1&33554431 != 0 {
		goto v
	}
	ah = 0
w:
	a2 = *(*int32)(unsafe.Add(a, uint32(F)))
	G = ah
	ai = a2
x:
	H = c + ai
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if a5 == 0 {
		j = c
		goto c
	}
	if G == 0 {
		g = H
		goto g
	}
	a6 = Fn10323(m, G, H, b, f+12, 0, l0)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	e = a6
e:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bu == 0 {
		goto h
	}
	if e == 0 {
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if al&65280 == 0 {
		u = e
		goto i
	}
	if al&255 == 10 {
		goto y
	}
	N = e
z:
	ao = *(*int32)(unsafe.Add(a, uint32(N)))
	bw = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = bw + 1
	u = N
i:
	bP = *(*int64)(unsafe.Add(a, uint32(u)))
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ap = l0 + bx
	by = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = by
	*(*int64)(unsafe.Add(a, uint32(ap))) = bP
h:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	O = l0 + bz
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(O)+9)))
	if bA == 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(O)))
	bB = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = bB - 1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ar
	if ar != 0 {
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(O)))
	Fn11804(m, bC)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if k == 0 {
		goto d
	}
	bE = *(*int32)(unsafe.Add(a, uint32(k)))
	as = bE - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = as
	if as == 0 {
		goto A
	}
	bG = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bG&-1008 != 0 {
		goto d
	}
	Fn11215(m, k)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
d:
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = l0 + bI
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(P)+9)))
	if bJ == 0 {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(P)))
	bK = *(*int32)(unsafe.Add(a, uint32(at)))
	au = bK - 1
	*(*int32)(unsafe.Add(a, uint32(at))) = au
	if au != 0 {
		goto j
	}
	bL = *(*int32)(unsafe.Add(a, uint32(P)))
	Fn11804(m, bL)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
j:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	return bN + 56
c:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(j)+20))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+24))
	bs = m.T0[br].(func(*base.Module, int32, int32, int32, int32) int32)(m, j, bn, b, bo+bp)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	e = bs
	goto e
g:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if a8 == 0 {
		l = g
		goto k
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if a9 == 10 {
		goto B
	}
	J = g
C:
	bg = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bg
	l = J
k:
	bO = *(*int64)(unsafe.Add(a, uint32(b)))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = bh
	*(*int64)(unsafe.Add(a, uint32(l))) = bO
	t = l
D:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bi == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	bj = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	L = l0 + bk
	ak = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(L))) = K
	if ak&65280 == 0 {
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = bl + 1
	goto b
l:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn10322(m, n, a3, l1, l0)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	e = 25638056
	goto e
p:
	R = *(*int32)(unsafe.Add(a, uint32(v)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(R)+8)))
	n = R
	S = ay
	goto q
r:
	if T != 10 {
		goto l
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(U)+16)))
	if az != 8 {
		goto l
	}
	V = U + 8
	goto s
t:
	aD = *(*int32)(unsafe.Add(a, uint32(o)+8))
	G = aD
	ai = p
	goto x
u:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 1073741824 <= uint32(aF) {
		goto E
	}
	d = c
	x = W
F:
	aI = *(*int32)(unsafe.Add(a, uint32(x)+204))
	if aI != 0 {
		goto m
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(x)+17)))
	if aJ&128 == 0 {
		goto m
	}
	aK = Fn11542(m, d)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
m:
	i = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if i != 0 {
		goto G
	}
H:
	af = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(af)+204))
	if aS != 0 {
		j = d
		goto c
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(af)+17)))
	if aT&128 == 0 {
		j = d
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aV = Fn11292(m, aU, h, b)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aX == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	E = l0 + aZ
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(E))) = D
	if ag&65280 == 0 {
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = a0 + 1
	goto b
E:
	w = Fn11500(m, c)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if w == 0 {
		e = 25638056
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(w)+16))
	d = w
	x = aH
	goto F
a:
	return 0
G:
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	if 2 <= uint32(X) {
		goto I
	}
	y = i
J:
	z = *(*int32)(unsafe.Add(a, uint32(y)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(y)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(z+(Z|aO)<<2)))
	if aa == -1 {
		goto K
	}
	A = aa + z
	ab = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if ab == h {
		C = A
		goto n
	}
	q = A
	r = ab
L:
	aP = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if aP != Z {
		goto f
	}
	if r == 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if ac != aQ {
		goto f
	}
	aR = Fn28009(m, r+16, h+16, ac)
	a = m.M
	if aR == 0 {
		C = q
		goto n
	}
f:
	ad = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if ad == -1 {
		goto M
	}
	B = ad + z
	ae = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if ae != h {
		q = B
		r = ae
		goto L
	}
	C = B
n:
	s = C
o:
	if s != 0 {
		g = s
		goto g
	}
	goto H
I:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aM&64 == 0 {
		goto N
	}
O:
	Y = Fn11286(m, i)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Y
	y = Y
	goto J
N:
	*(*int32)(unsafe.Add(a, uint32(i))) = X - 1
	goto O
K:
	s = 0
	goto o
M:
	s = 0
	goto o
v:
	ah = F
	goto w
B:
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	ba = *(*int32)(unsafe.Add(a, uint32(I)+24))
	if ba != 0 {
		goto P
	}
	aj = I + 8
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(I)+17)))
	if bf == 0 {
		l = aj
		goto k
	}
	J = aj
	goto C
P:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	bd = Fn10107(m, g, b, 2, int32(uint32(bc)>>31), f+12)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	t = bd
	goto D
y:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	an = am + 8
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(am)+17)))
	if bv == 0 {
		u = an
		goto i
	}
	N = an
	goto z
A:
	Fn11804(m, k)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn10555(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, L, p, q, N, O, r, P, b, Q, R, S, T, U, V, W int32
	var X, Y, Z, aa, g, ab, ac, ad, ae, h, i, af, ag, j, s, ah int32
	var ai, aj, ak, al, am, t, an, ao, ap, u, aq, v, ar, as, at, w int32
	var k, au, l, av, aw, c, x, ax, ay, az, aA, y, aB, aC, aD, z int32
	var aE, f, aF, A, e, aG, aH, B, C, aI, aJ, aK, aL, aM, d, D int32
	var aN, E, F, aO, aP, aQ, G, aR, aS, aT, aU, aV, aW, aX, aY, n int32
	var aZ, H, I, a0, a1, a2, J, a3, o, a4 int32
	var a5 int64
	_, _, _ = aM, aO, aS
	K = m.G0
	m.G0 = K - 32
	L = m.G0
	if L < 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = l0 + p
	N = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if N != 0 {
		goto l
	}
	Fn10105(m, p, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	r = 25638056
m:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b = Fn10552(m, r, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, _consts[29]))
	if R != 0 {
		goto n
	}
	switch b + 1 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aa != 1 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(g)+24)))
	if ab != 62 {
		goto c
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(g)+25)))
	if ac != 1 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, _consts[111]))
	if ad != 7408 {
		goto c
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ae == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	af = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = l0 + ag
	s = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(j))) = i
	if s&65280 == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ah + 1
f:
	Fn11626(m, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn11621(m, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn9488(m, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
b:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = a3 + 28
g:
	a4 = m.G0
	m.G0 = a4 + 32
	return o
k:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	r = q
	goto m
a:
	return 0
h:
	o = J
	goto g
e:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = a2
	goto h
n:
	if uint32(b-1) <= 4294967293 {
		goto q
	}
r:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if U&6 == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+V)+8)) = 0
	goto e
q:
	Fn11621(m, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn9488(m, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto r
p:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Y == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+Z)+8)) = 2
	goto b
o:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if W == 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+X)+8)) = 3
	goto b
c:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if al != 0 {
		goto s
	}
	t = 0
t:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(b)+44))
	u = ap + 3
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	v = aq & 776
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if as != 1 {
		goto u
	}
	w = u
v:
	k = w << 4
	au = *(*int32)(unsafe.Add(a, _consts[112]))
	l = *(*int32)(unsafe.Add(a, _consts[113]))
	if uint32(au-l) < uint32(k) {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[113])) = l + k
	c = l
	x = v | 1114112
x:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ar
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if ax&16 != 0 {
		goto y
	}
	az = Fn10057(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	y = az
z:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	aB = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aC != 0 {
		goto A
	}
B:
	z = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if z != 0 {
		e = z
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	f = Fn9490(m, aE)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		e = f
		goto i
	}
	base.MemoryFill(m, f, int32(0), A)
	e = f
i:
	if e&1 != 0 {
		goto C
	}
	B = e
D:
	*(*int32)(unsafe.Add(a, _consts[114])) = c
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = B
	C = *(*int32)(unsafe.Add(a, _consts[111]))
	if C == 7408 {
		goto E
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aJ | 131072
	m.T0[C].(func(*base.Module, int32))(m, c)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if aL&4 != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[113])) = c
d:
	Fn11626(m, b)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Fn11621(m, b)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	Fn9488(m, b)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, _consts[29]))
	if aY == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+24)))
	if aZ != 149 {
		goto G
	}
	I = n
H:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a0&6 == 0 {
		J = I
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+a1)+8)) = 0
	goto e
s:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = l0 + am
	goto t
u:
	at = *(*int32)(unsafe.Add(a, uint32(b)+60))
	w = at + u
	goto v
w:
	av = Fn10060(m, k)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	c = av
	x = v | 1376256
	goto x
y:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	y = ay
	goto z
A:
	Fn10058(m, c)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto B
C:
	aG = *(*int32)(unsafe.Add(a, _consts[95]))
	aH = *(*int32)(unsafe.Add(a, uint32(aG+e)))
	B = aH
	goto D
E:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	o = aI | 1
	goto g
F:
	aM = 25638368
	d = *(*int32)(unsafe.Add(a, _consts[115]))
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, _consts[115])) = D
	a5 = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, _consts[113])) = a5
	aN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	E = aN - d
	if E == 16384 {
		goto I
	}
	G = *(*int32)(unsafe.Add(a, _consts[116]))
	if 31 < uint32(G) {
		goto j
	}
	aR = *(*int32)(unsafe.Add(a, _consts[117]))
	if E != aR {
		goto j
	}
	aS = 25639492
	aT = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aT
	*(*int32)(unsafe.Add(a, _consts[116])) = G + 1
	*(*int32)(unsafe.Add(a, _consts[118])) = d
	goto d
I:
	F = *(*int32)(unsafe.Add(a, _consts[119]))
	if uint32(F) <= 31 {
		goto J
	}
	Fn9443(m, d)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto d
J:
	aO = 25639500
	aP = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aP
	*(*int32)(unsafe.Add(a, _consts[119])) = F + 1
	*(*int32)(unsafe.Add(a, _consts[120])) = d
	goto d
j:
	Fn9443(m, d)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto d
G:
	*(*int32)(unsafe.Add(a, _consts[121])) = n
	H = 25638744
	*(*int32)(unsafe.Add(a, uint32(l0))) = H
	I = H
	goto H
}
func Fn11685(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var R, f, c, h, i, e, d, g, o, p, S, q, r, T, s, t int32
	var u, v, U, V, W, X, w, x, Y, Z, aa, ab, y, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, z int32
	var au, j, k, A, B, av, C, aw, D, ax, ay, az, aA, E, aB, aC int32
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS int32
	var aT, aU, F, aV, G, H, aW, aX, aY, aZ, b int32
	var I, J, K, L, N, O, l, n, P, Q float64
	_ = au
	R = m.G0
	f = R - 48
	m.G0 = f
	c = l0
	h = l1
	i = 0
c:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	d = h
g:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch e<<4 | g - 17 {
	case 0, 1, 16, 17, 34:
		goto h
	case 2, 7:
		goto i
	default:
	case 5:
		goto j
	case 32, 112:
		goto d
	case 51:
		goto k
	case 52:
		goto l
	case 53:
		goto m
	case 67:
		goto n
	case 68:
		goto o
	case 69:
		goto p
	case 80:
		goto q
	case 83:
		goto r
	case 84:
		goto s
	case 85:
		goto t
	case 102:
		goto u
	}
	if base.B2i32(e != 10) == 0 {
		goto v
	}
	if g == 10 {
		goto w
	}
	z = 8
	if base.B2i32(e != z)&base.B2i32(g != z) == 0 {
		goto x
	}
	if i&1 == 0 {
		goto y
	}
	if e == 7 {
		goto z
	}
	G = -1
A:
	b = G
a:
	m.G0 = f + 48
	return b
e:
	aW = *(*int32)(unsafe.Add(a, uint32(H)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+96))
	aY = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	b = aY
	goto a
d:
	b = 1
	goto a
i:
	b = -1
	goto a
h:
	b = 0
	goto a
s:
	n = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_ne(n, n) != 0 {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = Fn11689(m, n, ap)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	b = 0 - aq
	goto a
p:
	l = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(l, l) != 0 {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	an = Fn11689(m, l, am)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	b = an
	goto a
r:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	ak = Fn11688(m, ai, aj)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	b = 0 - ak
	goto a
m:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = Fn11688(m, ae, af)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	b = ag
	goto a
q:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	b = base.B2i32(ad != 0)
	goto a
j:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if ab != 0 {
		goto B
	}
	y = 0
C:
	b = y
	goto a
t:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if w == x {
		goto D
	}
	Y = Fn11687(m, w, x)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	b = Y
	goto a
u:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	W = Fn11686(m, U, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	b = W
	goto a
o:
	N = *(*float64)(unsafe.Add(a, uint32(c)))
	O = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_lt(N, O) != 0 {
		goto E
	}
	u = 1
F:
	if base.F64_ne(N, O) != 0 {
		goto G
	}
	v = 0
H:
	b = v
	goto a
l:
	K = *(*float64)(unsafe.Add(a, uint32(d)))
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	L = base.F64_convert_i32_s(T)
	if base.F64_gt(K, L) != 0 {
		goto I
	}
	s = 1
J:
	if base.F64_ne(K, L) != 0 {
		goto K
	}
	t = 0
L:
	b = t
	goto a
n:
	I = *(*float64)(unsafe.Add(a, uint32(c)))
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	J = base.F64_convert_i32_s(S)
	if base.F64_lt(I, J) != 0 {
		goto M
	}
	q = 1
N:
	if base.F64_ne(I, J) != 0 {
		goto O
	}
	r = 0
P:
	b = r
	goto a
k:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	b = base.B2i32(p < o) - base.B2i32(o < p)
	goto a
M:
	q = -1
	goto N
O:
	r = q
	goto P
I:
	s = -1
	goto J
K:
	t = s
	goto L
E:
	u = -1
	goto F
G:
	v = u
	goto H
b:
	return 0
D:
	b = 0
	goto a
B:
	y = -1
	goto C
v:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	c = as + 8
	goto c
w:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	d = at + 8
	goto g
x:
	au = base.B2i32(e == 8)
	if e == 8 {
		goto Q
	}
	j = d
R:
	if e == 8 {
		goto S
	}
	k = c
T:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if A != 8 {
		goto U
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	aw = *(*int32)(unsafe.Add(a, uint32(k)))
	if C != aw {
		H = C
		goto e
	}
	b = 0
	goto a
Q:
	j = c
	goto R
V:
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	ax = *(*int32)(unsafe.Add(a, uint32(D)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+72))
	az = m.T0[ay].(func(*base.Module, int32, int32, int32) int32)(m, D, f, 18)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	if az == -1 {
		goto W
	}
	if c == j {
		goto X
	}
	aD = Fn11685(m, k, f)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	b = aD
	goto a
S:
	k = d
	goto T
U:
	B = 2
	if uint32(A-B) < uint32(B) {
		goto V
	}
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	H = av
	goto e
W:
	if c == j {
		goto Y
	}
	E = -1
Z:
	b = E
	goto a
Y:
	E = 1
	goto Z
X:
	aB = Fn11685(m, f, k)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	b = aB
	goto a
y:
	if e == 5 {
		goto aa
	}
ab:
	if g != 5 {
		goto f
	}
	Q = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_eq(Q, Q) != 0 {
		goto f
	}
	if uint32(e) < 3 {
		goto ac
	}
	if e != 3 {
		goto ad
	}
	b = 0
	goto a
f:
	if uint32(e) <= 2 {
		goto ae
	}
	if e == 3 {
		goto af
	}
	if uint32(g) <= 2 {
		goto ag
	}
	if g == 3 {
		goto ah
	}
	aR = Fn11690(m, c, f+32)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	aT = Fn11690(m, d, f+16)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	F = 1
	aV = *(*int32)(unsafe.Add(a, _consts[29]))
	if aV == 0 {
		c = aR
		h = aT
		i = F
		goto c
	}
	b = F
	goto a
ad:
	if e == 5 {
		h = d
		i = 0
		goto c
	}
	aH = Fn11690(m, c, f+32)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	c = aH
	h = d
	i = 1
	goto c
ai:
	if g == 3 {
		goto aj
	}
	if uint32(g) < 3 {
		goto d
	}
	if g == 5 {
		h = d
		i = 0
		goto c
	}
	aF = Fn11690(m, d, f+16)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	h = aF
	i = 1
	goto c
aa:
	P = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(P, P) != 0 {
		goto ai
	}
	goto ab
ac:
	b = -1
	goto a
aj:
	b = 0
	goto a
ae:
	aJ = Fn11668(m, d)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	b = 0 - aJ
	goto a
af:
	aL = Fn11668(m, d)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	b = aL ^ 1
	goto a
ag:
	aN = Fn11668(m, c)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	b = aN
	goto a
ah:
	aP = Fn11668(m, c)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	b = aP - 1
	goto a
z:
	G = 1
	goto A
}
func Fn13256(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bj = *(*int32)(unsafe.Add(a, _consts[122]))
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
	bp = *(*int32)(unsafe.Add(a, _consts[122]))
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
	bw = *(*int32)(unsafe.Add(a, _consts[122]))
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
	bE = *(*int32)(unsafe.Add(a, _consts[122]))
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
	aB = Fn12533(m, A)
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
	Fn12269(m, bl, 0, bm, 12, F+136)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	return 0
x:
	Fn13228(m, l0)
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
	Fn13228(m, l0)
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
	Fn13228(m, l0)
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
	aM = Fn12533(m, C)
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
	aW = Fn12523(m, b4)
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
	Fn12269(m, b6, 0, b7, 12, N+136)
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
	ai = Fn12523(m, ca)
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
	Fn12269(m, cc, 0, cd, 12, O+136)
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
func Fn14971(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var R, aw, e, ax, ay, B, az, aA, aB, aC, C, aD, aE, f, aF, aG int32
	var aH, D, aI, aJ, aK, E, aL, aM, S, aN, F, p, T, G, aO, g int32
	var H, q, aP, aQ, aR, r, U, aS, aT, s, aU, aV, V, W, aW, I int32
	var aX, t, b, h, J, aY, K, aZ, a0, X, L, Y, Z, i, N, u int32
	var a1, a2, a3, j, a4, aa, ab, k, v, a5, a6, a7, d, ac, a8, a9 int32
	var ad, ba, bb, bc, ae, bd, l, be, O, w, bf, bg, bh, x, bi, bj int32
	var bk, af, bl, bm, n, bn, bo, bp, y, o, ag, bq, ah, br, bs, bt int32
	var bu, bv, c, bw, bx, by, bz, bA, bB, bC, ai, bD, bE, bF, bG, aj int32
	var bH, bI, bJ, bK, ak, bL, bM, bN, bO, al, bP, bQ, bR, bS, am, bT int32
	var bU, bV, bW, an, bX, bY, bZ, ao, ap, aq, b0, ar, as, P, Q, at int32
	var b1, au, z, A int32
	var av int64
	R = 0
	aw = m.G0
	e = aw - 80
	m.G0 = e
	if l0 == R {
		goto m
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if aA != 0 {
		goto n
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aE != 0 {
		goto o
	}
	au = e
p:
	z = 1
	A = au
c:
	m.G0 = A + 80
	return z
m:
	Fn15026(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn15027(m, 8988405, 611, 9002094)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	B = 0
	Fn15028(m, 60, 786690, B, B)
	a = m.M
	az = m.ExcPending
	if az == 0 {
		z = B
		A = e
		goto c
	}
a:
	return 0
n:
	Fn15026(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn15027(m, 8988405, 616, 9002094)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	C = 0
	Fn15028(m, 60, 786689, C, C)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	z = C
	A = e
	goto c
o:
	f = Fn16511(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if f != 0 {
		goto q
	}
r:
	if f == 0 {
		goto s
	}
	Fn14986(m, l1, 9740, f)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if f == 0 {
		goto t
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	E = aK
u:
	if l2 == 0 {
		goto v
	}
w:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if S == 0 {
		goto x
	}
	aN = *(*int32)(unsafe.Add(a, uint32(S)))
	F = aN
y:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	T = 9741
	G = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if G == T {
		goto j
	}
	aO = *(*int32)(unsafe.Add(a, uint32(p)))
	if aO < 2 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
j:
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = T
	if 0 < F {
		goto z
	}
A:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn16531(m, aS)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if aU == G {
		goto k
	}
	aV = *(*int32)(unsafe.Add(a, uint32(s)))
	if aV < 2 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 0
k:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = G
B:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = V
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if W == V {
		goto C
	}
	aW = *(*int32)(unsafe.Add(a, uint32(W)))
	I = aW
D:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = I
	aX = l0
	t = I
	b = e
	h = f
	J = e + 52
	aY = E
	K = R
	aZ = e + 8
	a0 = base.B2i32(E <= 0)
E:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X
	L = t
	Y = X
F:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if Z < L {
		goto G
	}
	ar = L
	as = Y
H:
	P = as + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P
	if uint32(P) < 2 {
		L = ar
		Y = P
		goto F
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Q
	at = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = at
	if Q != at {
		goto I
	}
J:
	if h != 0 {
		goto K
	}
L:
	Fn16527(m, h, 9742)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	au = b
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 9739
	goto r
s:
	Fn15026(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn15027(m, 8988405, 636, 9002094)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	D = 0
	Fn15028(m, 60, 524303, D, D)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	z = D
	A = e
	goto c
t:
	E = -1
	goto u
v:
	aL = Fn16291(m, l1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL == 0 {
		goto B
	}
	goto w
x:
	F = -1
	goto y
z:
	g = 0
M:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = 0
	if H == q {
		r = q
		goto d
	}
	if g < 0 {
		r = q
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(H)))
	if aP <= g {
		r = q
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+g<<2)))
	r = aR
d:
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = g
	U = g + 1
	if F != U {
		g = U
		goto M
	}
	goto A
C:
	I = -1
	goto D
G:
	i = Z
N:
	N = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	u = 0
	if N == u {
		j = u
		goto e
	}
	if i < 0 {
		j = u
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(N)))
	if a1 <= i {
		j = u
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+i<<2)))
	j = a3
e:
	if j != 0 {
		goto O
	}
	aa = 0
P:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa
	if a0 == ab {
		goto Q
	}
R:
	ap = i + 1
	aq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ap < aq {
		i = ap
		goto N
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = aq
	as = b0
	goto H
O:
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aa = a4
	goto P
Q:
	k = 0
S:
	v = 0
	if h == v {
		d = v
		goto f
	}
	if k < 0 {
		d = v
		goto f
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if a5 <= k {
		d = v
		goto f
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+k<<2)))
	d = a7
f:
	ac = Fn14982(m, d)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if ac == 0 {
		goto T
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(ac)+108))
	ad = a9
U:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bb = Fn14985(m, d, ba, aZ)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ae < bd {
		goto V
	}
W:
	bm = *(*int32)(unsafe.Add(a, uint32(d)+24))
	n = m.T0[bm].(func(*base.Module, int32) int32)(m, ad)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if bo == 0 {
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)))
	y = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	if y == 0 {
		goto g
	}
	o = b + 32
	ag = 0
	if y == ag {
		ah = ag
		goto X
	}
	bq = Fn28022(m, y)
	a = m.M
	ah = bq
X:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(o))) = 8803039
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = 0
	av = 0
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = av
	*(*int64)(unsafe.Add(a, uint32(J))) = av
	br = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bs = m.T0[br].(func(*base.Module, int32, int32) int32)(m, n, b+32)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs != 0 {
		goto g
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d)+28))
	m.T0[bu].(func(*base.Module, int32))(m, n)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
b:
	ao = k + 1
	if ao != aY {
		k = ao
		goto S
	}
	goto R
T:
	ad = 0
	goto U
V:
	l = ae
Y:
	be = *(*int32)(unsafe.Add(a, uint32(b)))
	O = *(*int32)(unsafe.Add(a, uint32(be)+12))
	w = 0
	if O == w {
		x = w
		goto h
	}
	if l < 0 {
		x = w
		goto h
	}
	bf = *(*int32)(unsafe.Add(a, uint32(O)))
	if bf <= l {
		x = w
		goto h
	}
	bg = *(*int32)(unsafe.Add(a, uint32(O)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(bg+l<<2)))
	x = bh
h:
	bi = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(x)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	if bi == bk {
		goto b
	}
	af = l + 1
	bl = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if af < bl {
		l = af
		goto Y
	}
	goto W
g:
	c = Fn14967(m, d, n)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if c == 0 {
		goto Z
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b)+12))
	switch bz {
	case 0:
		goto aa
	case 1:
		goto ab
	default:
	}
l:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)))
	bR = Fn14970(m, bQ, c)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR == 0 {
		goto ac
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bY + 1
	goto b
Z:
	bx = *(*int32)(unsafe.Add(a, uint32(d)+28))
	m.T0[bx].(func(*base.Module, int32))(m, n)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	Fn15908(m, c, 8988405, 324)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto b
ab:
	bI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bJ = Fn14985(m, d, bI, c+16)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ == 0 {
		goto l
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak != 0 {
		goto ad
	}
	al = 0
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	Fn14980(m, al)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto i
aa:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bB = Fn14985(m, d, bA, c+16)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB != 0 {
		goto l
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if ai != 0 {
		goto af
	}
	aj = 0
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	Fn14980(m, aj)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto i
af:
	bD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(ai)+28))
	m.T0[bE].(func(*base.Module, int32))(m, bD)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = bG
	goto ag
ad:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(ak)+28))
	m.T0[bM].(func(*base.Module, int32))(m, bL)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	al = bO
	goto ae
ac:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if am != 0 {
		goto ah
	}
	an = 0
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	Fn14980(m, an)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto i
ah:
	bT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(am)+28))
	m.T0[bU].(func(*base.Module, int32))(m, bT)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	an = bW
	goto ai
I:
	if uint32(K) < 10 {
		t = Q
		K = K + 1
		goto E
	}
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 9739
	goto L
}
func Fn15413(m *base.Module, l0 int32) {
	c := m.M
	var K, b, L, N, a, O, g, P, e, Q, d, R, S, h, i, T int64
	var U, V, j, k, W, X, Y, l, n, Z, aa, aw, ab, o, ac, p int64
	var ad, ae, af, q, r, ag, ah, ai, s, t, aj, ak, u, v, w, f int64
	var x, al, y, z, am, A, B, an, C, D, ao, E, F, ap, G, H int64
	var aq, I, J int64
	var ar, as, at, au, av int32
	K = *(*int64)(unsafe.Add(c, uint32(l0)+56))
	b = 56
	L = int64(uint64(K) >> (uint(b) % 64))
	N = *(*int64)(unsafe.Add(c, uint32(l0)))
	a = 72057594037927935
	O = L + N&a
	g = O - a
	P = g & a
	e = 1
	Q = base.I64_extend_i32_u(base.B2i32(uint64(g) < uint64(O))) - e
	d = 8
	R = Q<<(uint(d)%64) | int64(uint64(g)>>(uint(b)%64))
	ar = l0 + 8
	S = *(*int64)(unsafe.Add(c, uint32(ar)))
	h = R + (S&a + int64(uint64(N)>>(uint(b)%64)))
	i = h - a
	T = Q + base.I64_extend_i32_u(base.B2i32(uint64(h) < uint64(R))) + base.I64_extend_i32_u(base.B2i32(uint64(i) < uint64(h))) - e
	U = T<<(uint(d)%64) | int64(uint64(i)>>(uint(b)%64))
	as = l0 + 16
	V = *(*int64)(unsafe.Add(c, uint32(as)))
	j = U + (int64(uint64(S)>>(uint(b)%64)) + V&a)
	k = j - a
	W = T>>(uint(b)%64) + base.I64_extend_i32_u(base.B2i32(uint64(j) < uint64(U))) + base.I64_extend_i32_u(base.B2i32(uint64(k) < uint64(j))) - e
	X = W<<(uint(d)%64) | int64(uint64(k)>>(uint(b)%64))
	at = l0 + 24
	Y = *(*int64)(unsafe.Add(c, uint32(at)))
	l = X + (Y&a + int64(uint64(V)>>(uint(b)%64)))
	n = l - a
	Z = W>>(uint(b)%64) + base.I64_extend_i32_u(base.B2i32(uint64(l) < uint64(X))) + base.I64_extend_i32_u(base.B2i32(uint64(n) < uint64(l))) - e
	aa = Z<<(uint(d)%64) | int64(uint64(n)>>(uint(b)%64))
	aw = *(*int64)(unsafe.Add(c, uint32(l0)+32))
	ab = aw + L
	o = aa + (int64(uint64(Y)>>(uint(b)%64)) + ab&a)
	ac = 72057594037927934
	p = o - ac
	ad = Z>>(uint(b)%64) + base.I64_extend_i32_u(base.B2i32(uint64(o) < uint64(aa))) + base.I64_extend_i32_u(base.B2i32(uint64(p) < uint64(o))) - e
	ae = ad<<(uint(d)%64) | int64(uint64(p)>>(uint(b)%64))
	au = l0 + 40
	af = *(*int64)(unsafe.Add(c, uint32(au)))
	q = ae + (int64(uint64(ab)>>(uint(b)%64)) + af&a)
	r = q - a
	ag = ad>>(uint(b)%64) + base.I64_extend_i32_u(base.B2i32(uint64(q) < uint64(ae))) + base.I64_extend_i32_u(base.B2i32(uint64(r) < uint64(q))) - e
	ah = ag<<(uint(d)%64) | int64(uint64(r)>>(uint(b)%64))
	av = l0 + 48
	ai = *(*int64)(unsafe.Add(c, uint32(av)))
	s = ah + (ai&a + int64(uint64(af)>>(uint(b)%64)))
	t = s - a
	aj = ag>>(uint(b)%64) + base.I64_extend_i32_u(base.B2i32(uint64(s) < uint64(ah))) + base.I64_extend_i32_u(base.B2i32(uint64(t) < uint64(s))) - e
	ak = aj<<(uint(d)%64) | int64(uint64(t)>>(uint(b)%64))
	u = ak + (K&a + int64(uint64(ai)>>(uint(b)%64)))
	v = u - a
	w = (aj>>(uint(b)%64)+base.I64_extend_i32_u(base.B2i32(uint64(u) < uint64(ak)))+base.I64_extend_i32_u(base.B2i32(uint64(v) < uint64(u))))<<(uint(d)%64) | int64(uint64(v)>>(uint(b)%64)) - 256
	f = w & a
	x = P + f
	*(*int64)(unsafe.Add(c, uint32(l0))) = x & a
	al = base.I64_extend_i32_u(base.B2i32(uint64(x) < uint64(P)))<<(uint(d)%64) | int64(uint64(x)>>(uint(b)%64))
	y = al + i&a
	z = y + f
	*(*int64)(unsafe.Add(c, uint32(ar))) = z & a
	am = (base.I64_extend_i32_u(base.B2i32(uint64(y) < uint64(al)))+base.I64_extend_i32_u(base.B2i32(uint64(z) < uint64(y))))<<(uint(d)%64) | int64(uint64(z)>>(uint(b)%64))
	A = am + k&a
	B = A + f
	*(*int64)(unsafe.Add(c, uint32(as))) = B & a
	an = (base.I64_extend_i32_u(base.B2i32(uint64(A) < uint64(am)))+base.I64_extend_i32_u(base.B2i32(uint64(B) < uint64(A))))<<(uint(d)%64) | int64(uint64(B)>>(uint(b)%64))
	C = an + n&a
	D = C + f
	*(*int64)(unsafe.Add(c, uint32(at))) = D & a
	ao = (base.I64_extend_i32_u(base.B2i32(uint64(C) < uint64(an)))+base.I64_extend_i32_u(base.B2i32(uint64(D) < uint64(C))))<<(uint(d)%64) | int64(uint64(D)>>(uint(b)%64))
	E = ao + p&a
	F = E + w&ac
	*(*int64)(unsafe.Add(c, uint32(l0)+32)) = F & a
	ap = (base.I64_extend_i32_u(base.B2i32(uint64(E) < uint64(ao)))+base.I64_extend_i32_u(base.B2i32(uint64(F) < uint64(E))))<<(uint(d)%64) | int64(uint64(F)>>(uint(b)%64))
	G = ap + r&a
	H = G + f
	*(*int64)(unsafe.Add(c, uint32(au))) = H & a
	aq = (base.I64_extend_i32_u(base.B2i32(uint64(G) < uint64(ap)))+base.I64_extend_i32_u(base.B2i32(uint64(H) < uint64(G))))<<(uint(d)%64) | int64(uint64(H)>>(uint(b)%64))
	I = aq + t&a
	J = I + f
	*(*int64)(unsafe.Add(c, uint32(av))) = J & a
	*(*int64)(unsafe.Add(c, uint32(l0)+56)) = ((base.I64_extend_i32_u(base.B2i32(uint64(I) < uint64(aq)))+base.I64_extend_i32_u(base.B2i32(uint64(J) < uint64(I))))<<(uint(d)%64) | int64(uint64(J)>>(uint(b)%64)) + v + w) & a
	return
}
func Fn15789(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, P, b, Q, R, S, t, T, U, V, W, X, Y, u, Z, aa int32
	var l, ab, ac, ad, v, ae, af, h, ag, ah, ai, w, aj, ak, x, y int32
	var k, z, al, am, A, an, ao, ap, aq, ar, as, B, at, au, av, c int32
	var aw, ax, ay, C, az, D, aA, aB, E, F, g, aC, G, aD, H, aE int32
	var I, J, aF, aG, K, aH, aI, i, aJ, aK, aL, aM, aN, aO, n, aP int32
	var L, o, aQ, p, aR, aS, aT, N, q, aU, aV, aW, aX, O, r, aY int32
	var aZ, a0, a1, f, a2, a3, s, a4, j, a5, a6, a7, d int32
	e = 0
	P = m.G0
	b = P - 1040
	m.G0 = b
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if Q != 0 {
		goto g
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	V = Fn15791(m, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		goto h
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	l = Fn15793(m, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if l == 0 {
		goto i
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	h = Fn15792(m, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if h == 0 {
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)+4))
	x = 512
	base.MemoryFill(m, b+528, int32(0), x)
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(b)+528)) = uint8(y)
	k = *(*int32)(unsafe.Add(a, uint32(h)+8))
	z = k << 1
	if uint32(x) <= uint32(z) {
		goto k
	}
	switch y - 1 {
	case 0, 2:
		goto l
	default:
	}
m:
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = Fn15797(m, 9101737, ak, au, av)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if c == 0 {
		goto n
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if aA != 0 {
		goto o
	}
	E = 0
p:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	g = 8
	aC = F<<(uint(g)%32) | int32(uint32(F)>>(uint(g)%32))
	*(*uint16)(unsafe.Add(a, uint32(b)+10)) = uint16(aC)
	G = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	aD = G<<(uint(g)%32) | int32(uint32(G)>>(uint(g)%32))
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(aD)
	H = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	aE = H<<(uint(g)%32) | int32(uint32(H)>>(uint(g)%32))
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(aE)
	I = b + 528 | 1
	J = 0
	aF = Fn15795(m, c, I, k, J, J, 23447756, b+10, 6, 23447761, D, E)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF != 1 {
		f = 727
		goto c
	}
	K = 0
	aH = Fn15795(m, c, I+k, k, K, K, 23447756, b+10, 6, 23447773, l1, l2)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != 1 {
		f = 736
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 512 < uint32(i) {
		f = 742
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aN = Fn15795(m, c, b+16, i, aJ, aK, 23447756, b+10, 6, 23447783, aL, aM)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN != 1 {
		f = 752
		goto c
	}
	n = z | 1
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	if aP == 65535 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = L
	o = Fn15905(m, L, 8986725, 758)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = o
	p = 0
	if o == p {
		j = p
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aS = Fn15796(m, c, o, aR, b+16, i, 23447756, b+10, 6, 23447790, b+528, n)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS != 1 {
		f = 767
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = N
	q = Fn15905(m, N, 8986725, 771)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = q
	if q == 0 {
		j = p
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	aW = Fn15796(m, c, q, aV, b+16, i, 23447756, b+10, 6, 23447801, b+528, n)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 1 {
		goto e
	}
	f = 780
c:
	Fn15026(m)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	Fn15027(m, 8986725, f, 8836069)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	s = 0
	Fn15028(m, 15, 786691, s, s)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	j = s
d:
	Fn15911(m, b+528, 512)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	Fn15911(m, b+16, 512)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	Fn15498(m, c)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	d = j
b:
	m.G0 = b + 1040
	return d
g:
	Fn15026(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn15027(m, 8986725, 672, 8836069)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	t = 0
	Fn15028(m, 15, 786689, t, t)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		d = e
		goto b
	}
a:
	return 0
h:
	Fn15026(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn15027(m, 8986725, 676, 8836069)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	u = 0
	Fn15028(m, 15, 786691, u, u)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	d = e
	goto b
i:
	Fn15026(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn15027(m, 8986725, 681, 8836069)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	v = 0
	Fn15028(m, 15, 786691, v, v)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	d = e
	goto b
j:
	Fn15026(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn15027(m, 8986725, 686, 8836069)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	w = 0
	Fn15028(m, 15, 786691, w, w)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	d = e
	goto b
k:
	Fn15026(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn15027(m, 8986725, 696, 8836069)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	A = 0
	Fn15028(m, 15, 786691, A, A)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	d = e
	goto b
l:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if ao == 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if ap == 0 {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if aq != 0 {
		goto m
	}
f:
	Fn15026(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn15027(m, 8986725, 703, 8836069)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	B = 0
	Fn15028(m, 15, 524550, B, B)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	d = e
	goto b
n:
	Fn15026(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn15027(m, 8986725, 709, 8836069)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	C = 0
	Fn15028(m, 15, 786691, C, C)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	d = e
	goto b
o:
	aB = Fn28022(m, D)
	a = m.M
	E = aB
	goto p
e:
	O = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = O
	r = Fn15905(m, O, 8986725, 785)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = r
	if r == 0 {
		goto q
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	a0 = Fn15796(m, c, r, aZ, b+16, i, 23447756, b+10, 6, 23447805, b+528, n)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 1 {
		j = 1
		goto d
	}
	f = 794
	goto c
q:
	j = 0
	goto d
}
func Fn16969(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, aL, l, W, X, aM, aN, Y, aO, aP, aQ, Z, aR, n, aa, aS int32
	var aT, aU, aV, C, aW, ab, ac, ad, aX, aY, ae, aZ, D, af, a0, c int32
	var a1, a2, a3, ag, a4, q, h, a5, a6, a7, ah, a8, a9, ba, bb, bc int32
	var ai, bd, E, be, bf, bg, bh, bi, bj, bk, r, bl, aj, bm, bn, bo int32
	var ak, bp, bq, br, i, bs, bt, g, b, bu, al, bv, bw, am, bx, by int32
	var s, bz, bA, an, bB, t, bC, bD, bE, F, o, p, u, bF, bG, bH int32
	var v, w, ao, ap, G, bI, aq, bJ, bK, bL, ar, H, as, I, J, K int32
	var bM, at, bN, bO, au, bP, bQ, x, av, L, N, O, bR, aw, bS, bT int32
	var ax, bU, bV, P, Q, ay, az, aA, R, bW, aB, bX, bY, bZ, aC, aD int32
	var y, z, b0, b1, b2, j, b3, aE, S, b4, b5, b6, T, aF, b7, b8 int32
	var b9, ca, cb, cc, cd, U, aG, ce, cf, cg, aH, ch, aI, ci, aJ, V int32
	var A, cj, ck, cl, B, cm, cn, co, cp, aK, cq, d, e, f, cr, cs int32
	_, _ = bh, bj
	k = 0
	aL = m.G0
	l = aL - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = k
	W = l0 + 4
	X = Fn16970(m, l1, W)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if X == 0 {
		goto q
	}
	n = X
r:
	aa = Fn16901(m, n)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aa == 0 {
		goto s
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aU = *(*int32)(unsafe.Add(a, uint32(n)+216))
	aV = *(*int32)(unsafe.Add(a, uint32(n)+220))
	C = Fn14651(m, 23541204, l0+24, aT, l0, 0, aa, aU, aV)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if 0 < C {
		D = C
		goto t
	}
	ab = 92
	ac = C
	ad = 117
u:
	Fn15026(m)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	Fn15027(m, 8974093, ab, 8404474)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	ae = 0
	Fn15028(m, 39, ad, ae, ae)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	D = ac
t:
	if D <= 0 {
		goto v
	}
	af = -1
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = Fn16510(m, a0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if c == 0 {
		goto w
	}
	a2 = Fn16898(m, c, l1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 == 0 {
		d = af
		e = k
		f = c
		goto b
	}
	ag = l + 12
	a4 = m.G0
	q = a4 - 16
	m.G0 = q
	h = Fn16991(m)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if h == 0 {
		goto x
	}
	a9 = Fn16993(m, h, l2, n, c)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 == 0 {
		goto y
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if E == 0 {
		goto z
	}
	be = Fn16913(m, n, 369, -1)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if 0 <= be {
		goto A
	}
B:
	bh = Fn16988(m, h, 8)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = Fn16989(m, h, 0, 7)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	r = Fn16978(m, h)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if r <= 0 {
		goto C
	}
	if ag == 0 {
		i = r
		goto c
	}
	bq = Fn16987(m, h)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bq
	i = r
c:
	Fn16992(m, h)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	m.G0 = q + 16
	if i <= 0 {
		goto D
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if b == 0 {
		goto E
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)))
	al = bu
F:
	if al <= 0 {
		goto G
	}
	if g == 0 {
		goto H
	}
	by = *(*int32)(unsafe.Add(a, uint32(g)))
	s = by
I:
	if s <= 0 {
		goto J
	}
	t = 0
	if g == t {
		F = t
		goto g
	}
	bC = *(*int32)(unsafe.Add(a, uint32(g)))
	if bC <= t {
		F = t
		goto g
	}
	bD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(bD+0)))
	F = bE
g:
	o = *(*int32)(unsafe.Add(a, uint32(F)))
	if s == 1 {
		y = o
		goto h
	}
	p = 1
K:
	u = 0
	if g == u {
		v = u
		goto d
	}
	if p < 0 {
		v = u
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, uint32(g)))
	if bF <= p {
		v = u
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(bG+p<<2)))
	v = bH
d:
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	ap = *(*int32)(unsafe.Add(a, uint32(w)))
	G = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	aq = G - bI
	if aq != 0 {
		goto L
	}
	if G == 0 {
		goto M
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	bL = Fn28009(m, bJ, bK, G)
	a = m.M
	ar = bL
N:
	H = ar
O:
	if H != 0 {
		Q = H
		goto i
	}
	as = 8
	I = o + as
	J = w + as
	K = *(*int32)(unsafe.Add(a, uint32(I)))
	bM = *(*int32)(unsafe.Add(a, uint32(J)))
	at = K - bM
	if at != 0 {
		x = at
		goto j
	}
	if K != 0 {
		goto P
	}
Q:
	bP = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	x = bP - bQ
j:
	if x != 0 {
		Q = x
		goto i
	}
	av = 24
	L = o + av
	N = w + av
	O = *(*int32)(unsafe.Add(a, uint32(L)))
	bR = *(*int32)(unsafe.Add(a, uint32(N)))
	aw = O - bR
	if aw != 0 {
		P = aw
		goto k
	}
	if O != 0 {
		goto R
	}
S:
	bU = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(N)+4))
	P = bU - bV
k:
	Q = P
i:
	if Q == 0 {
		goto T
	}
	az = *(*int32)(unsafe.Add(a, uint32(o)))
	aA = *(*int32)(unsafe.Add(a, uint32(w)))
	R = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(az)+12))
	aB = R - bW
	if aB != 0 {
		goto U
	}
	if R == 0 {
		goto V
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	bY = *(*int32)(unsafe.Add(a, uint32(az)+16))
	bZ = Fn28009(m, bX, bY, R)
	a = m.M
	aC = bZ
W:
	aD = aC
X:
	if aD == 0 {
		goto e
	}
	y = 0
h:
	z = 0
	if b == z {
		j = z
		goto l
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)))
	if b0 <= z {
		j = z
		goto l
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1+0)))
	j = b2
l:
	if b == 0 {
		goto Y
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b)))
	aE = b3
Z:
	if aE < 2 {
		goto m
	}
	S = 0
	if b == S {
		T = S
		goto n
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b)))
	if b4 <= 1 {
		T = S
		goto n
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5+4)))
	T = b6
n:
	aF = Fn16971(m, T, y, g)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if aF < 0 {
		goto aa
	}
	if aF == 0 {
		goto m
	}
	b8 = Fn16797(m, j)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if b8&4 == 0 {
		goto o
	}
	ca = Fn16788(m, j)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if ca == 0 {
		U = 0
		goto p
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(j)+132)))
	if cc&4 == 0 {
		U = -1
		goto p
	}
	cd = *(*int32)(unsafe.Add(a, uint32(j)+140))
	U = cd
p:
	if U&32 == 0 {
		goto o
	}
	d = 1
	e = b
	f = c
b:
	Fn16595(m, e)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	Fn16515(m, f)
	a = m.M
	cs = m.ExcPending
	if cs == 0 {
		m.G0 = l + 16
		return d
	}
a:
	return 0
q:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Y = Fn16970(m, aN, W)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if Y != 0 {
		n = Y
		goto r
	}
	Fn15026(m)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	Fn15027(m, 8974093, 107, 8404728)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	Z = 0
	Fn15028(m, 39, 118, Z, Z)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	d = k
	e = k
	f = 0
	goto b
s:
	ab = 84
	ac = -1
	ad = 130
	goto u
v:
	d = D
	e = k
	f = 0
	goto b
w:
	d = af
	e = k
	f = 0
	goto b
x:
	Fn15026(m)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	Fn15027(m, 8974093, 39, 8603799)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	ah = 0
	Fn15028(m, 39, 524299, ah, ah)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	i = -1
	goto c
y:
	Fn15026(m)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	Fn15027(m, 8974093, 43, 8603799)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ai = 0
	Fn15028(m, 39, 524299, ai, ai)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	i = -1
	goto c
z:
	i = -1
	goto c
A:
	bg = *(*int32)(unsafe.Add(a, uint32(E)+20))
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = bg & -5
	goto B
C:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+100))
	Fn15026(m)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	Fn15027(m, 8974093, 64, 8603799)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if uint32(aj) <= 103 {
		goto ab
	}
	ak = 8590591
ac:
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	Fn15028(m, 39, 101, 8571680, q)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	i = r
	goto c
ab:
	bo = *(*int32)(unsafe.Add(a, uint32(aj<<2)+uint32(_consts[123])))
	ak = bo
	goto ac
D:
	bt = *(*int32)(unsafe.Add(a, uint32(l)+12))
	d = i
	e = bt
	f = c
	goto b
E:
	al = -1
	goto F
G:
	Fn15026(m)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	Fn15027(m, 8974093, 229, 8597207)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	am = 0
	Fn15028(m, 39, 105, am, am)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	d = -1
	e = b
	f = c
	goto b
H:
	s = -1
	goto I
J:
	Fn15026(m)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	Fn15027(m, 8974093, 273, 8554202)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	an = 0
	Fn15028(m, 39, 111, an, an)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	d = -1
	e = b
	f = c
	goto b
e:
	aI = 0
	if b == aI {
		goto ad
	}
	ci = *(*int32)(unsafe.Add(a, uint32(b)))
	aJ = ci
ae:
	V = aJ - 1
	A = 0
	if b == A {
		B = A
		goto f
	}
	if V < 0 {
		B = A
		goto f
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b)))
	if cj <= V {
		B = A
		goto f
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(ck+V<<2)))
	B = cl
f:
	cm = Fn16953(m, B, 180, 0)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if cm == 1 {
		goto af
	}
	Fn15026(m)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	Fn15027(m, 8974093, 149, 8404728)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	aK = 0
	Fn15028(m, 39, 112, aK, aK)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	d = aI
	e = b
	f = c
	goto b
L:
	ar = aq
	goto N
M:
	H = 0
	goto O
P:
	bN = *(*int32)(unsafe.Add(a, uint32(I)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(J)+8))
	au = Fn28009(m, bN, bO, K)
	a = m.M
	if au != 0 {
		x = au
		goto j
	}
	goto Q
R:
	bS = *(*int32)(unsafe.Add(a, uint32(L)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(N)+8))
	ax = Fn28009(m, bS, bT, O)
	a = m.M
	if ax != 0 {
		P = ax
		goto k
	}
	goto S
T:
	ay = p + 1
	if ay != s {
		p = ay
		goto K
	}
	y = o
	goto h
U:
	aC = aB
	goto W
V:
	aD = 0
	goto X
o:
	Fn15026(m)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	Fn15027(m, 8974093, 368, 8909531)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	aH = 0
	Fn15028(m, 39, 103, aH, aH)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto e
m:
	aG = Fn16971(m, j, y, g)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if aG == 0 {
		goto e
	}
	d = aG
	e = b
	f = c
	goto b
Y:
	aE = -1
	goto Z
aa:
	d = -1
	e = b
	f = c
	goto b
ad:
	aJ = -1
	goto ae
af:
	d = 1
	e = b
	f = c
	goto b
}
func Fn18124(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var p, ae, b, af, ag, ah, ai, L, aj, ak, al, q, j, r, i, am int32
	var an, ao, ap, aq, N, ar, f, as, at, au, x, av, O, P, aw, ax int32
	var ay, az, y, Q, z, c, aA, R, aB, aC, A, B, d, aD, S, aE int32
	var aF, T, k, U, aG, aH, aI, aJ, aK, V, W, aL, aM, aN, aO, aP int32
	var aQ, aR, X, C, D, E, F, aS, aT, Y, aU, g, h, Z, aa, aV int32
	var e, aW, aX, aY, s, t, u, ab, ac, v, aZ, a0, a1, a2, G, H int32
	var I, a3, a4, J, a5, ad, l, o, n, a6, a7, a8, a9, K, ba, w int32
	var bb int64
	p = 0
	ae = m.G0
	b = ae - 1104
	m.G0 = b
	af = Fn14306(m, l0, b+16, 24)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 24 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 16
	ak = Fn18122(m, b+12, l3, b+8, b+4)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		w = p
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r = q + j
	i = Fn15905(m, r, 8977702, 968)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if i == 0 {
		w = p
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	an = Fn14306(m, l0, i, r)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != r {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1100)) = i
	f = Fn15125(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if f == 0 {
		goto m
	}
	if q == 0 {
		goto n
	}
	if l1 != 0 {
		goto o
	}
	ay = Fn16193(m, b+48, 1024, 0, l2)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	y = ay
p:
	if y < 0 {
		goto q
	}
	z = 0
	c = Fn15905(m, j+8, 8977702, 889)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if c == 0 {
		goto r
	}
	aB = Fn18125(m, b+1072, i, q, b+48, y, l5, l6)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		g = c
		h = z
		goto b
	}
	A = i + q
	*(*int32)(unsafe.Add(a, uint32(b)+1100)) = A
	if uint32(j) < 8 {
		goto s
	}
	bb = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(c))) = bb
	B = A + 8
	*(*int32)(unsafe.Add(a, uint32(b)+1100)) = B
	d = Fn15145(m, l5, 9179314, l6)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if d == 0 {
		goto t
	}
	aE = Fn15138(m, f, d, b+1072, 0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		g = c
		h = d
		goto b
	}
	T = 8
	k = c + T
	U = j - T
	aG = Fn15133(m, f, k, b+44, B, U)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		g = c
		h = d
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aJ = Fn15136(m, f, k+aI, b+44)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		g = c
		h = d
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if V == 843141970 {
		goto c
	}
	if V == 844321604 {
		goto c
	}
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1084)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1077)) = 0
	aL = Fn15138(m, f, d, b+1072, W)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL == 0 {
		g = c
		h = d
		goto b
	}
	aN = Fn15133(m, f, k, b+44, B, U)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN == 0 {
		g = c
		h = d
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aQ = Fn15136(m, f, k+aP, b+44)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == 0 {
		g = c
		h = d
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if X == 843141970 {
		goto c
	}
	if X == 844321604 {
		goto c
	}
	C = c
	D = d
	E = 101
	F = 925
g:
	Fn15026(m)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Fn15027(m, 8977702, F, 8406789)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	Y = 0
	Fn15028(m, 9, E, Y, Y)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	g = C
	h = D
b:
	l = g
	o = h
	n = 0
d:
	Fn15126(m, f)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	Fn15124(m, o)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if l == 0 {
		K = n
		goto h
	}
	Fn15911(m, b+1072, 20)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Fn15908(m, l, 8977702, 944)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	K = n
h:
	Fn15910(m, i, r, 8977702, 979)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	w = K
e:
	m.G0 = b + 1104
	return w
a:
	return 0
k:
	Fn15026(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn15027(m, 8977702, 960, 8635193)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	L = 0
	Fn15028(m, 9, 124, L, L)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	w = p
	goto e
l:
	Fn15026(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Fn15027(m, 8977702, 973, 8635193)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	N = 0
	Fn15028(m, 9, 124, N, N)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	K = p
	goto h
m:
	Fn15026(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn15027(m, 8977702, 870, 8406789)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	x = 0
	Fn15028(m, 9, 524294, x, x)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	O = 0
	l = x
	o = O
	n = O
	goto d
i:
	aV = m.G0
	e = aV - 16
	m.G0 = e
	aW = *(*int32)(unsafe.Add(a, uint32(b+1100)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aW
	aX = Fn18115(m, e+12, j, e+4, e+8, l3, l4)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX <= 0 {
		goto u
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+8))
	t = int32(uint32(s+7) >> 3)
	u = *(*int32)(unsafe.Add(a, uint32(l4)))
	ab = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ab != 0 {
		goto v
	}
	if u != 0 {
		v = t + 4
		goto f
	}
	ac = 4
	v = int32(uint32(s+15)>>(uint(ac)%32))*5 + t<<1 + ac
f:
	if uint32(j-16) < uint32(v) {
		goto w
	}
	if ab == 0 {
		goto x
	}
	a1 = Fn18118(m, e+12, s, u)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	G = a1
y:
	if G != 0 {
		ad = G
		goto z
	}
	H = 310
	I = 110
j:
	Fn15026(m)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	Fn15027(m, 8977702, H, 8407062)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	J = 0
	Fn15028(m, 9, I, J, J)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	ad = J
z:
	m.G0 = e + 16
	l = Z
	o = aa
	n = ad
	goto d
n:
	P = 0
	Z = P
	aa = P
	goto i
c:
	*(*int32)(unsafe.Add(a, uint32(b)+1100)) = c
	Z = c
	aa = d
	goto i
o:
	aw = m.T0[l1].(func(*base.Module, int32, int32, int32, int32) int32)(m, b+48, 1024, 0, l2)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	y = aw
	goto p
q:
	Q = 0
	C = Q
	D = Q
	E = 104
	F = 886
	goto g
r:
	R = 0
	l = R
	o = z
	n = R
	goto d
s:
	C = c
	D = z
	E = 125
	F = 897
	goto g
t:
	S = 0
	l = c
	o = S
	n = S
	goto d
u:
	H = 294
	I = 122
	goto j
v:
	if u != 0 {
		v = t*3 + 44
		goto f
	}
	v = t<<1 - -64
	goto f
w:
	H = 299
	I = 123
	goto j
x:
	aZ = Fn18117(m, e+12, s, u)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	G = aZ
	goto y
}
func Fn18388(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bq = *(*int32)(unsafe.Add(a, uint32(az<<2)+uint32(_consts[124])))
	if ay != 0 {
		goto p
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aB = 0
	bs = Fn19892(m, bh, 8509192, aB)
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
	s = Fn18538(m, bu, bv, 8436732, aD)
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
	Fn15026(m)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	Fn15027(m, 8979108, 479, 8405364)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bD
	Fn15028(m, 57, 246, 8509446, d+16)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	k = 0
b:
	Fn15908(m, s, 8979108, 557)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	bg = k
v:
	Fn15908(m, bg, 8979108, 559)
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
	Fn15026(m)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	Fn15027(m, 8979108, 452, 8405364)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bo
	Fn15028(m, 57, 221, 8840264, d)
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
	b = Fn15905(m, x, 8979108, 491)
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
	Fn15026(m)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	Fn15027(m, 8979108, 504, 8405364)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ch
	Fn15028(m, 57, 786691, 8408521, d+32)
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
	Fn15908(m, s, 8979108, 557)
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
	Fn15026(m)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	Fn15027(m, 8979108, 519, 8405364)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = bN
	Fn15028(m, 57, 786691, 8408521, d+80)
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
	Fn15026(m)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	Fn15027(m, 8979108, 531, 8405364)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = b1
	Fn15028(m, 57, 786691, 8408521, d - -64)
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
	Fn15026(m)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	Fn15027(m, 8979108, 543, 8405364)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cb
	Fn15028(m, 57, 786691, 8408521, d+48)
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
func Fn18967(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, ah, b, u, j, N, f, k, e, l, n, o, p, q, ai, aj int32
	var O, P, ak, x, Q, al, R, am, y, an, ao, ap, r, s, t, g int32
	var h, i, S, T, U, aq, ar, V, as, at, au, av, aw, ax, ay, az int32
	var aA, aB, z, aC, W, aD, aE, aF, A, aG, aH, aI, aJ, aK, v, B int32
	var C, D, aL, aM, aN, E, aO, X, aP, aQ, Y, Z, w, aR, aS, aT int32
	var aU, aV, aW, aX, aY, aa, aZ, F, a0, a1, a2, ab, a3, a4, a5, G int32
	var a6, a7, a8, a9, ba, ac, H, I, J, ad, ae, af, K, ag, L, bb int32
	var bc, bd, be, bf, c int32
	d = 0
	ah = m.G0
	b = ah - 80
	m.G0 = b
	if l1&3 == d {
		c = d
		goto b
	}
	if l0 == 0 {
		c = d
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	if l2 == j {
		v = d
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	if N == 0 {
		v = d
		goto e
	}
	f = l2
	k = d
	e = N
	l = d
	n = d
	o = d
	p = d
	q = d
p:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch ai - 112 {
	case 0:
		goto q
	default:
		r = k
		s = l
		t = n
		g = o
		h = p
		i = q
	case 3:
		goto r
	}
d:
	S = f + 20
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if T != 0 {
		f = S
		k = r
		e = T
		l = s
		n = t
		o = g
		p = h
		q = i
		goto p
	}
	if h == 0 {
		goto f
	}
	U = 0
	aq = Fn16010(m, h, b+76, b - -64)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		c = U
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if V == 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(u)+52))
	if V == as {
		goto f
	}
	Fn15026(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn15027(m, 8977557, 221, 8995941)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = av
	Fn15028(m, 57, 105, 8736320, b+32)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	c = U
b:
	m.G0 = b + 80
	return c
c:
	c = 0
	goto b
l:
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if D != 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aL != 0 {
		goto g
	}
	if C == 0 {
		goto g
	}
	Fn15026(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Fn15027(m, 8977557, 253, 8995941)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	E = 0
	Fn15028(m, 57, 128, E, E)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	c = E
	goto b
e:
	B = v
	C = base.B2i32(v == 0)
	goto l
h:
	Fn15026(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn15027(m, 8966070, y, 8615408)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
	Fn15028(m, 57, 252, 8909657, b+48)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto c
s:
	if n == 0 {
		r = k
		s = l
		t = f
		g = o
		h = p
		i = f
		goto d
	}
	y = 73
	goto h
i:
	r = k
	s = l
	t = n
	g = o
	h = p
	i = q
	goto d
r:
	am = Fn28015(m, 8934674, e+1)
	a = m.M
	if am == 0 {
		goto s
	}
	goto i
q:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	switch aj - 114 {
	case 0:
		goto t
	default:
		r = k
		s = l
		t = n
		g = o
		h = p
		i = q
		goto d
	case 3:
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if Q != 98 {
		goto u
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	R = al
v:
	if R != 0 {
		goto i
	}
	if l == 0 {
		r = k
		s = f
		t = n
		g = o
		h = f
		i = q
		goto d
	}
	y = 61
	goto h
t:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if O != 105 {
		goto w
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if P != 118 {
		goto x
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	x = ak
m:
	if x != 0 {
		goto i
	}
	if k == 0 {
		r = f
		s = l
		t = n
		g = f
		h = p
		i = q
		goto d
	}
	y = 50
	goto h
w:
	x = 105 - O
	goto m
x:
	x = 118 - P
	goto m
u:
	R = 98 - Q
	goto v
a:
	return 0
f:
	if i == 0 {
		goto j
	}
	if l1&1 == 0 {
		goto j
	}
	ax = Fn16010(m, i, b+68, b+56)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if az&-33 == 0 {
		goto j
	}
	Fn15026(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn15027(m, 8977557, 233, 8995941)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	z = 0
	Fn15028(m, 57, 154, z, z)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	c = z
	goto b
j:
	if l1&1 != 0 {
		goto y
	}
	W = 0
z:
	if W == 0 {
		goto A
	}
	aE = Fn16010(m, g, b+72, b+60)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		goto B
	}
	aG = *(*int32)(unsafe.Add(a, uint32(u)+48))
	if A == aG {
		v = A
		goto e
	}
	Fn15026(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Fn15027(m, 8977557, 244, 8995941)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aJ
	Fn15028(m, 57, 105, 8736204, b+16)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto c
y:
	W = g
	goto z
A:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+60))
	v = aD
	goto e
B:
	B = 0
	C = 1
	goto l
g:
	if D == 0 {
		F = B
		goto n
	}
	if C == 0 {
		goto C
	}
	Y = B
	Z = D
D:
	w = 0
	aR = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aT = Fn17739(m, l0, w, w, aR, Z, aS, Y)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT == 0 {
		c = w
		goto b
	}
	aV = Fn17745(m, l0)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV != 0 {
		goto k
	}
	Fn15026(m)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	Fn15027(m, 8977557, 263, 8995941)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aa = 0
	Fn15028(m, 57, 121, aa, aa)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	c = w
	goto b
k:
	G = 1
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if a6 == 0 {
		c = G
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a7 == 0-a8 {
		c = G
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+64))
	H = 0
	if ac == H {
		L = H
		goto o
	}
	I = a9
	J = ba
	ad = ac
E:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if ae == af {
		goto F
	}
	L = ae - af
o:
	if L == 0 {
		c = G
		goto b
	}
	Fn15026(m)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	Fn15027(m, 8977557, 279, 8995941)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bd
	Fn15028(m, 57, 158, 8788842, b)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	Fn17741(m, l0)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto c
n:
	if F != 0 {
		goto G
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ab == 0 {
		goto H
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	a4 = Fn17717(m, l0, a3, ab)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 == 0 {
		goto c
	}
	goto k
C:
	X = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if aP&1 == 0 {
		F = X
		goto n
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Y = X
	Z = aQ
	goto D
G:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a1 = Fn17720(m, l0, a0, F)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 != 0 {
		goto k
	}
	goto c
H:
	c = 1
	goto b
F:
	K = 1
	ag = ad - K
	if ag != 0 {
		I = I + K
		J = J + K
		ad = ag
		goto E
	}
	L = H
	goto o
}
func Fn19746(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var aO, b, f, g, l, n, c, h, o, p, x, K, L, aP, N, aQ int32
	var q, aR, y, aS, z, O, P, Q, R, A, r, B, C, e, i, S int32
	var aT, T, U, V, aU, W, X, Y, aV, Z, aa, ab, aW, ac, ad, ae int32
	var af, aX, ag, ah, ai, aj, aY, ak, al, am, aZ, an, ao, a0, ap, a1 int32
	var aq, s, t, D, ar, as, E, at, F, u, a2, a3, au, av, aw, G int32
	var ax, H, ay, az, I, J, d, a4, v, a5, w, aA, a6, aB, aC, a7 int32
	var aD, aE, a8, aF, aG, aH, aI, a9, aJ, aK, ba, aL, aM, bb, aN, j int32
	var k int32
	aO = m.G0
	b = aO - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l4)))
	l = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l6)))
	c = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l5)))
	if l7 != 0 {
		goto o
	}
	if 9 <= l2 {
		goto p
	}
	if l2 == 0 {
		j = g
		k = f
		goto a
	}
	G = l0
	ax = l1
	H = l2
	ay = f
	az = g
q:
	I = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = I ^ n
	J = *(*int32)(unsafe.Add(a, uint32(G)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J ^ l
	Fn17568(m, b+8, l3, 0)
	a = m.M
	d = ax + H
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	v = a4 ^ ay ^ c
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	w = a5 ^ az ^ h
	switch H - 1 {
	case 0:
		aN = d
		goto b
	case 1:
		aL = d
		goto c
	case 2:
		aJ = d
		goto d
	case 3:
		aH = d
		goto e
	case 4:
		aF = d
		goto f
	case 5:
		aD = d
		goto g
	case 6:
		aB = d
		goto h
	case 7:
		goto r
	default:
		j = I
		k = J
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l4))) = j
	m.G0 = b + 16
	return
o:
	if 8 <= l2 {
		goto s
	}
	R = l0
	A = l1
	r = l2
	B = f
	C = g
t:
	if r == 0 {
		goto u
	}
	e = R + r
	i = 0
	switch r - 1 {
	case 0:
		ak = e
		al = i
		am = c
		goto i
	case 1:
		ag = e
		ah = i
		ai = c
		goto j
	case 2:
		ac = e
		ad = i
		ae = c
		goto k
	case 3:
		Z = e
		aa = c
		goto l
	case 4:
		W = e
		X = i
		goto m
	case 5:
		T = e
		U = i
		goto n
	case 6:
		goto v
	default:
		an = h
		ao = c
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B ^ ao
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an ^ C
	Fn17568(m, b+8, l3, 1)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ap = a0 ^ n
	*(*int32)(unsafe.Add(a, uint32(A))) = ap
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aq = a1 ^ l
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = aq
	j = ap
	k = aq
	goto a
s:
	o = l0
	p = l1
	x = l2
	K = f
	L = g
x:
	aP = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L ^ aP ^ h
	N = 4
	aQ = *(*int32)(unsafe.Add(a, uint32(o+N)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K ^ aQ ^ c
	q = 8
	Fn17568(m, b+q, l3, 1)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(b)+8))
	y = aR ^ n
	*(*int32)(unsafe.Add(a, uint32(p))) = y
	aS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	z = aS ^ l
	*(*int32)(unsafe.Add(a, uint32(p+N))) = z
	O = o + q
	P = p + q
	Q = x - q
	if 15 < uint32(x) {
		o = O
		p = P
		x = Q
		K = z
		L = y
		goto x
	}
	R = O
	A = P
	r = Q
	B = z
	C = y
	goto t
u:
	j = C
	k = B
	goto a
i:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(ak-1))))
	an = al | aZ ^ h
	ao = am
	goto w
j:
	aj = ag - 1
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	ak = aj
	al = aY<<8 | ah
	am = ai
	goto i
k:
	af = ac - 1
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	ag = af
	ah = aX<<16 | ad
	ai = ae
	goto j
l:
	ab = Z - 1
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	ac = ab
	ad = aW << 24
	ae = aa
	goto k
m:
	Y = W - 1
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	Z = Y
	aa = X | aV ^ c
	goto l
n:
	V = T - 1
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	W = V
	X = aU<<8 | U
	goto m
v:
	S = e - 1
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	T = S
	U = aT << 16
	goto n
p:
	s = l0
	t = l1
	D = l2
	ar = f
	as = g
y:
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = E ^ n
	at = 4
	F = *(*int32)(unsafe.Add(a, uint32(s+at)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F ^ l
	u = 8
	Fn17568(m, b+u, l3, 0)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(t+at))) = ar ^ a2 ^ c
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(t))) = as ^ a3 ^ h
	au = s + u
	av = t + u
	aw = D - u
	if 16 < uint32(D) {
		s = au
		t = av
		D = aw
		ar = F
		as = E
		goto y
	}
	G = au
	ax = av
	H = aw
	ay = F
	az = E
	goto q
b:
	*(*uint8)(unsafe.Add(a, uint32(aN-1))) = uint8(w)
	j = I
	k = J
	goto a
c:
	aM = aL - 1
	bb = int32(uint32(w) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(aM))) = uint8(bb)
	aN = aM
	goto b
d:
	aK = aJ - 1
	ba = int32(uint32(w) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(ba)
	aL = aK
	goto c
e:
	aI = aH - 1
	a9 = int32(uint32(w) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(aI))) = uint8(a9)
	aJ = aI
	goto d
f:
	aG = aF - 1
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(v)
	aH = aG
	goto e
g:
	aE = aD - 1
	a8 = int32(uint32(v) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(aE))) = uint8(a8)
	aF = aE
	goto f
h:
	aC = aB - 1
	a7 = int32(uint32(v) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(aC))) = uint8(a7)
	aD = aC
	goto g
r:
	aA = d - 1
	a6 = int32(uint32(v) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(a6)
	aB = aA
	goto h
}
func Fn19988(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32) int32 {
	a := m.M
	var t, U, h, o, u, d, v, w, x, p, y int64
	var V, W, X, Y, Z, b, z, q, aa, k, ab, ac, A, B, C, e int32
	var c, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int32
	var as, at, au, av, aw, ax, D, E, l, F, ay, G, az, H, aA, aB int32
	var aC, aD, aE, I, J, aF, aG, aH, i, aI, aJ, aK, aL, aM, aN, aO int32
	var K, L, j, N, n, O, P, Q, R, S, aP, aQ, aR, r, T, s int32
	var aS, aT, aU, aV, aW, aX, f, g, aY int32
	_, _ = ao, aq
	t = 0
	V = m.G0
	m.G0 = V - 32
	W = m.G0
	if W < 0 {
		goto l
	}
	if l1 == 0 {
		goto m
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b != 0 {
		goto n
	}
	h = 1000000000
o:
	if l2 < 0 {
		goto p
	}
	if l3 != 0 {
		goto q
	}
	A = 16
r:
	B = 1
	if uint32(l3) <= uint32(B) {
		goto s
	}
	C = l3
t:
	e = C
	d = l2
	c = A
e:
	if h < d {
		goto u
	}
	if l4 == -1 {
		goto v
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if aF&144 == 0 {
		goto w
	}
x:
	Fn20049(m, l0)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	if l4 == 14054 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l4
	if l4 != 0 {
		goto A
	}
	L = 8192
B:
	j = c | L
f:
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(e)
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(j)
	N = base.I32_wrap_i64(d) & 2147483647
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = N
	n = 0
	if uint32(e) < 2 {
		f = n
		goto b
	}
	if uint32(N) < 2 {
		f = n
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O)+1)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if Q != 255 {
		goto h
	}
	if P&255 != 254 {
		goto h
	}
	S = 2
C:
	aP = Fn20060(m, l0)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP != 0 {
		goto D
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = aR - 2
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = r
	if r != 0 {
		goto E
	}
F:
	s = 0
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*uint8)(unsafe.Add(a, uint32(aS+aT))) = uint8(s)
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*uint8)(unsafe.Add(a, uint32(aU+aV+1))) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(S)
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	aX = aW | 512
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(aX)
	f = s
b:
	g = f
c:
	aY = m.G0
	m.G0 = aY + 32
	return g
l:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if X&144 == 0 {
		Z = 1
		*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(Z)
		g = 0
		goto c
	}
	Fn19989(m, l0)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		g = 0
		goto c
	}
a:
	return 0
n:
	U = int64(*(*int32)(unsafe.Add(a, uint32(b)+120)))
	h = U
	goto o
p:
	z = 1
	if l3 != z {
		goto G
	}
	aa = Fn28022(m, l1)
	a = m.M
	e = z
	d = base.I64_extend_i32_u(aa)
	c = 514
	goto e
H:
	k = l1
	o = t
I:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ab|ac == 0 {
		goto J
	}
	u = o + 2
	if u <= h {
		k = k + 2
		o = u
		goto I
	}
	e = l3
	d = h&9223372036854775806 + 2
	c = q
	goto e
G:
	q = 514
	if 0 <= h {
		goto H
	}
	e = l3
	d = t
	c = q
	goto e
J:
	e = l3
	d = o
	c = q
	goto e
q:
	A = 2
	goto r
s:
	C = B
	goto t
u:
	if 4294967293 < uint32(l4-1) {
		goto d
	}
	if l4 == 14054 {
		goto K
	}
	m.T0[l4].(func(*base.Module, int32))(m, l1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
d:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if av&144 != 0 {
		goto L
	}
	ax = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(ax)
M:
	D = 18
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if E == 0 {
		f = D
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(E)+268))
	if l == 0 {
		f = D
		goto b
	}
	F = 18
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = F
	ay = *(*int32)(unsafe.Add(a, uint32(l)+40))
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = ay + 1
	g = F
	goto c
K:
	if b == 0 {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(ad) <= uint32(l1) {
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(ae) <= uint32(l1) {
		goto N
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if uint32(l1) < uint32(ag) {
		goto j
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = l1
	goto d
i:
	ak = *(*int32)(unsafe.Add(a, _consts[125]))
	if ak != 0 {
		goto O
	}
P:
	as = *(*int32)(unsafe.Add(a, _consts[126]))
	m.T0[as].(func(*base.Module, int32))(m, l1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto d
j:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if ai == 0 {
		goto i
	}
	Fn19923(m, b, l1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto d
N:
	af = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(l1))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = l1
	goto d
O:
	al = *(*int32)(unsafe.Add(a, _consts[127]))
	am = m.T0[al].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = 25704416
	ap = *(*int32)(unsafe.Add(a, _consts[128]))
	*(*int32)(unsafe.Add(a, _consts[128])) = ap - am
	aq = 25704452
	ar = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, _consts[129])) = ar - 1
	goto P
L:
	Fn19989(m, l0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto M
v:
	if e == 1 {
		goto Q
	}
	v = 2
R:
	w = 0
	if l2 < w {
		goto S
	}
	x = w
T:
	p = x + d
	if p <= 32 {
		goto U
	}
	y = p
V:
	G = base.I32_wrap_i64(y)
	az = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if G <= az {
		goto W
	}
	aC = Fn19985(m, l0, G, 0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC != 0 {
		goto X
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = aE
Y:
	J = base.I32_wrap_i64(p)
	if J == 0 {
		j = c
		goto f
	}
	base.MemoryCopy(m, I, l1, J)
	j = c
	goto f
Q:
	v = 1
	goto R
S:
	x = v
	goto T
U:
	y = 32
	goto V
W:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = H
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	aB = aA & 45
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(aB)
	I = H
	goto Y
X:
	g = 7
	goto c
w:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aG == 0 {
		goto y
	}
	goto x
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i == 0 {
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(i)+360))
	if uint32(aI) <= uint32(l1) {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+348))
	if uint32(aJ) <= uint32(l1) {
		K = 128
		goto k
	}
	aK = *(*int32)(unsafe.Add(a, uint32(i)+352))
	if uint32(l1) < uint32(aK) {
		goto g
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(i)+310)))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aL
	j = c
	goto f
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = K
	j = c
	goto f
g:
	aM = *(*int32)(unsafe.Add(a, _consts[127]))
	aN = m.T0[aM].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	K = aN
	goto k
A:
	L = 4096
	goto B
h:
	if Q != 254 {
		f = n
		goto b
	}
	R = 255
	if P&R != R {
		f = n
		goto b
	}
	S = 3
	goto C
D:
	g = 7
	goto c
E:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	base.MemoryCopy(m, T, T+2, r)
	goto F
}
func Fn20013(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, as, n, c, e, q, H, r, h, s, t, I, at, J, au, l int32
	var i, u, K, L, av, aw, N, O, P, Q, R, S, v, T, U, V int32
	var W, X, w, x, y, d, Y, f, Z, aa, b, ax, ay, az, o, z int32
	var ab, ac, ad, ae, af, aA, ag, aB, aC, ah, A, ai, aD, aE, aj, aF int32
	var ak, aG, aH, aI, al, aJ, aK, aL, B, C, aM, am, D, an, E, ao int32
	var aN, ap, aO, aP, aQ, aR, aS, F, G, aq, j int32
	var k, g, aT, aU, ar int64
	p = 0
	as = m.G0
	n = as - 16
	m.G0 = n
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if e <= p {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	H = q - 1
	r = *(*int32)(unsafe.Add(a, uint32(c)+100))
	h = p
	s = r + 76
	t = e + 7
h:
	I = r + h*48
	at = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if uint32(at) < uint32(q) {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)+16))
	au = *(*int32)(unsafe.Add(a, uint32(J)))
	if uint32(au) <= uint32(H) {
		goto b
	}
	l = J
	i = H
i:
	u = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if u != 0 {
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(av) <= 4000 {
		goto k
	}
	N = l + 12
	O = base.I32_rem_u_s(i, int32(125))
	P = *(*int32)(unsafe.Add(a, uint32(N+O<<2)))
	if P == 0 {
		goto b
	}
	Q = P
	R = O
l:
	if Q == i+1 {
		goto d
	}
	S = R + 1
	if S != 125 {
		goto m
	}
	v = 0
n:
	T = *(*int32)(unsafe.Add(a, uint32(N+v<<2)))
	if T != 0 {
		Q = T
		R = v
		goto l
	}
b:
	V = h + 1
	if e <= V {
		goto e
	}
	if (e+(h^-1))&7 != 0 {
		goto o
	}
	y = V
p:
	if uint32(e-h-2) < 7 {
		goto e
	}
	d = r + y*48
	Y = e - y
q:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(d+364))) = f
	*(*int32)(unsafe.Add(a, uint32(d+316))) = f
	*(*int32)(unsafe.Add(a, uint32(d+268))) = f
	*(*int32)(unsafe.Add(a, uint32(d+220))) = f
	*(*int32)(unsafe.Add(a, uint32(d+172))) = f
	*(*int32)(unsafe.Add(a, uint32(d+124))) = f
	*(*int32)(unsafe.Add(a, uint32(d+76))) = f
	*(*int32)(unsafe.Add(a, uint32(d+28))) = f
	Z = Y - 8
	if Z != 0 {
		d = d + 384
		Y = Z
		goto q
	}
e:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if aa != 2 {
		goto r
	}
	B = e
	C = q
s:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aM + 1
	if B <= 0 {
		goto t
	}
	am = 0
	D = 16
	an = am
	E = am
	ao = B
u:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+100))
	ap = aN + D
	aO = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	if uint32(C) <= uint32(aO) {
		goto v
	}
	F = E
	G = ao
w:
	aq = an + 1
	if aq < G {
		D = D + 48
		an = aq
		E = F
		ao = G
		goto u
	}
	j = F
a:
	m.G0 = n + 16
	return j
g:
	j = p
	goto a
x:
	j = 0
	goto a
d:
	U = h + 1
	if U != e {
		h = U
		s = s + 48
		t = t + 7
		goto h
	}
	goto x
j:
	K = base.I32_div_u_s(i, u)
	L = *(*int32)(unsafe.Add(a, uint32(l+K<<2)+12))
	if L != 0 {
		l = L
		i = i - K*u
		goto i
	}
	goto b
k:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l+int32(uint32(i)>>3))+12)))
	if int32(uint32(aw)>>(uint(i&7)%32))&1 == 0 {
		goto b
	}
	goto d
m:
	v = S
	goto n
o:
	W = 0
	X = W
	w = s
y:
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	x = X - 1
	if W-t&7 != x {
		X = x
		w = w + 48
		goto y
	}
	y = h - x + 1
	goto p
r:
	b = *(*int32)(unsafe.Add(a, uint32(c)+72))
	ax = *(*int32)(unsafe.Add(a, uint32(b)))
	if ax != 0 {
		goto f
	}
	if aa != 4 {
		goto z
	}
A:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	ac = -1
	ad = az
	ae = 1020
B:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8222
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(b))) = 23767432
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad
f:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+72))
	aT = int64(*(*uint32)(unsafe.Add(a, uint32(c)+56)))
	aU = *(*int64)(unsafe.Add(a, uint32(c)+168))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ai = 8
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = int32(uint32((A^base.I32_rotr(A, int32(16)))&-16711936)>>(uint(ai)%32)) ^ base.I32_rotr(A, ai)
	ar = aT * (aU + 4)
	aD = *(*int32)(unsafe.Add(a, uint32(ah)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	aj = m.T0[aE].(func(*base.Module, int32, int32, int32, int64) int32)(m, ah, n+12, 4, ar)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto c
	}
	if aj != 0 {
		j = aj
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+72))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+168))
	aH = *(*int32)(unsafe.Add(a, uint32(ak)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	al = m.T0[aI].(func(*base.Module, int32, int32, int32, int64) int32)(m, ak, aC, aG, ar+4)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto c
	}
	if al != 0 {
		j = al
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+104))
	B = aL
	C = aK
	goto s
C:
	af = 0
	aA = *(*int32)(unsafe.Add(a, uint32(z)+24))
	ag = m.T0[aA].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, z, af, b, 8222, af)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto c
	}
	if ag != 0 {
		j = ag
		goto a
	}
	goto f
D:
	o = *(*int32)(unsafe.Add(a, _consts[130]))
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	if o == 0 {
		goto C
	}
	if o <= 0 {
		goto E
	}
	ab = o
F:
	ac = o
	ad = z
	ae = ab
	goto B
z:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+22)))
	if ay == 0 {
		goto D
	}
	goto A
E:
	ab = 1020
	goto F
c:
	return 0
t:
	j = 0
	goto a
v:
	aP = *(*int32)(unsafe.Add(a, uint32(ap)))
	aQ = Fn20187(m, aP, C)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+104))
	F = aQ | E
	G = aS
	goto w
}
func Fn21229(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aI, b, L, j, ad, r, aJ, c, aK, aL, N, ae, aM, af, aN, aO int32
	var e, aP, aQ, ag, ah, aR, O, ai, P, Q, aS, aj, aT, aU, ak, R int32
	var aV, aW, al, aX, am, aY, S, an, T, ao, aZ, l, a0, a1, a2, U int32
	var ap, V, aq, ar, a3, as, at, a4, au, a5, av, a6, a7, a8, a9, ba int32
	var bb, bc, bd, be, bf, bg, g, s, t, u, v, w, x, y, bh, bi int32
	var bj, bk, bl, bm, bn, bo, bp, bq, f, W, z, A, B, X, C, aw int32
	var br, d, Y, bs, bt, bu, bv, Z, ax, bw, bx, ay, by, bz, aa, az int32
	var bA, bB, aA, bC, bD, bE, bF, bG, bH, bI, bJ, D, h, k, n, i int32
	var E, o, bK, aB, bL, ab, bM, bN, aC, bO, ac, aD, bP, bQ, bR, bS int32
	var aE, aF, F, G, H, I, aG, J, K int32
	var bT, bU, p, bV, aH, bW, q, bX, bY int64
	_, _, _ = bl, bn, bx
	aI = m.G0
	b = aI - 32
	m.G0 = b
	L = 25
	if l1 < 0 {
		F = l2
		G = l3
		H = L
		I = b
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if j == 0 {
		F = l2
		G = l3
		H = L
		I = b
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if ad <= l1 {
		F = l2
		G = l3
		H = L
		I = b
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if aK != 0 {
		goto p
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if ae&64 == 0 {
		D = l0
		h = l1
		k = l2
		n = l3
		i = r
		E = c
		o = b
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = ae & -65
	D = l0
	h = l1
	k = l2
	n = l3
	i = r
	E = c
	o = b
e:
	if i == 0 {
		goto i
	}
	bK = *(*int32)(unsafe.Add(a, uint32(E)+68))
	if bK != 0 {
		goto i
	}
	aB = 0
	if h != 0 {
		goto q
	}
	ab = aB
r:
	bM = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(k))) = bM + ab
	bN = *(*int32)(unsafe.Add(a, uint32(i+h<<2)+24))
	*(*int32)(unsafe.Add(a, uint32(n))) = bN - ab
	J = aB
	K = o
f:
	m.G0 = K + 32
	return J
c:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = aG
	*(*int32)(unsafe.Add(a, uint32(F))) = aG
	J = H
	K = I
	goto f
s:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	if aM&64 == 0 {
		D = l0
		h = l1
		k = l2
		n = l3
		i = r
		E = c
		o = b
		goto e
	}
	af = 7
	aN = Fn19928(m)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN != 0 {
		f = l0
		W = l1
		z = l2
		A = l3
		B = af
		X = c
		C = b
		goto j
	}
	e = Fn19930(m, base.I64_extend_i32_u(ad<<4))
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if e == 0 {
		f = l0
		W = l1
		z = l2
		A = l3
		B = af
		X = c
		C = b
		goto j
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ag = aQ << 4
	if ag != 0 {
		goto t
	}
u:
	ah = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if 0 < ah {
		goto v
	}
w:
	R = Fn21073(m, l0, 0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aW <= 0 {
		s = l0
		t = l1
		u = l2
		v = l3
		w = R
		x = c
		y = b
		goto g
	}
	if R != 0 {
		s = l0
		t = l1
		u = l2
		v = l3
		w = R
		x = c
		y = b
		goto g
	}
	p = 0
x:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = al
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	am = Fn21074(m, c, aX, base.I32_wrap_i64(p), b+12, b+8)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if am != 0 {
		g = am
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	an = *(*int32)(unsafe.Add(a, uint32(b)+8))
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p<<32 - 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = S
	ao = *(*int32)(unsafe.Add(a, uint32(S)+16))
	if 0 < ao {
		goto y
	}
z:
	if T == 0 {
		goto A
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if a4 == 0 {
		goto B
	}
C:
	av = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if av != 0 {
		goto D
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+76))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+100))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+80))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	bf = m.T0[be].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, ba, b+16, 4, T, an, bb, bc, 14210)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	g = bf
d:
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = 0
	aH = p + 1
	bW = int64(*(*int32)(unsafe.Add(a, uint32(c)+16)))
	if bW <= aH {
		s = l0
		t = l1
		u = l2
		v = l3
		w = g
		x = c
		y = b
		goto g
	}
	if g == 0 {
		p = aH
		goto x
	}
	s = l0
	t = l1
	u = l2
	v = l3
	w = g
	x = c
	y = b
g:
	bh = *(*int32)(unsafe.Add(a, _consts[125]))
	if bh != 0 {
		goto E
	}
F:
	bp = *(*int32)(unsafe.Add(a, _consts[126]))
	m.T0[bp].(func(*base.Module, int32))(m, e)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	f = s
	W = t
	z = u
	A = v
	B = w
	X = x
	C = y
j:
	aw = *(*int32)(unsafe.Add(a, uint32(f)+56))
	if aw != 0 {
		goto G
	}
H:
	bI = *(*int32)(unsafe.Add(a, uint32(f)+60))
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = bI & -65
	if B != 0 {
		F = z
		G = A
		H = B
		I = C
		goto c
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+56))
	D = f
	h = W
	k = z
	n = A
	i = bJ
	E = X
	o = C
	goto e
p:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if aL&-3 != 1 {
		goto s
	}
	N = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = N
	*(*int32)(unsafe.Add(a, uint32(l2))) = N
	J = N
	K = b
	goto f
a:
	return 0
t:
	base.MemoryFill(m, e, int32(0), ag)
	goto u
v:
	aR = *(*int32)(unsafe.Add(a, uint32(j)+20))
	O = aR
	ai = ah
	P = e + 12
I:
	Q = *(*int32)(unsafe.Add(a, uint32(O)))
	if r != 0 {
		goto k
	}
	aS = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if aS == 0 {
		goto l
	}
	aj = *(*int32)(unsafe.Add(a, uint32(Q)))
	bT = *(*int64)(unsafe.Add(a, uint32(aj)+24))
	aT = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bU = *(*int64)(unsafe.Add(a, uint32(aT)+24))
	if bT != bU {
		goto l
	}
	aU = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if aU == 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(P))) = 1
J:
	ak = ai - 1
	if ak != 0 {
		O = O + 4
		ai = ak
		P = P + 16
		goto I
	}
	goto w
k:
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = 0
	goto J
y:
	aZ = *(*int32)(unsafe.Add(a, uint32(S)+20))
	l = 0
K:
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+l<<2)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+32))
	U = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	if U == 0 {
		goto m
	}
	ap = *(*int32)(unsafe.Add(a, uint32(U)))
	if ap <= 0 {
		goto n
	}
	V = U + 4
	aq = ap
L:
	bV = int64(*(*uint32)(unsafe.Add(a, uint32(V))))
	if p == bV {
		goto m
	}
	ar = aq - 1
	if ar != 0 {
		V = V + 4
		aq = ar
		goto L
	}
n:
	as = 0
M:
	*(*int32)(unsafe.Add(a, uint32(e+l<<4)+8)) = as
	at = l + 1
	if at != ao {
		l = at
		goto K
	}
	goto z
m:
	a3 = *(*int32)(unsafe.Add(a, uint32(e+l<<4)+12))
	if a3 != 0 {
		goto n
	}
	as = 1
	goto M
A:
	g = 0
	goto d
B:
	au = Fn21089(m, c)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if au != 0 {
		g = au
		goto d
	}
	goto C
D:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	a7 = *(*int32)(unsafe.Add(a, uint32(av)+8))
	a8 = m.T0[a7].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, a6, b+16, 4, T, an, 14210)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	g = a8
	goto d
E:
	bi = *(*int32)(unsafe.Add(a, _consts[127]))
	bj = m.T0[bi].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = 25704416
	bm = *(*int32)(unsafe.Add(a, _consts[128]))
	*(*int32)(unsafe.Add(a, _consts[128])) = bm - bj
	bn = 25704452
	bo = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, _consts[129])) = bo - 1
	goto F
G:
	br = *(*int32)(unsafe.Add(a, uint32(f)+52))
	d = *(*int32)(unsafe.Add(a, uint32(br)+8))
	q = *(*int64)(unsafe.Add(a, uint32(aw)+8))
	Y = 0
	bs = m.G0
	m.G0 = bs - 32
	bt = m.G0
	if bt < Y {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = q
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	switch bu {
	case 0, 4, 9:
		goto b
	case 1:
		goto O
	case 2:
		goto P
	default:
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bE = Fn21238(m, bD, q)
	a = m.M
	if bE == 0 {
		goto h
	}
	bF = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bG = Fn21238(m, bF, q)
	a = m.M
	if bG != 0 {
		goto h
	}
b:
	bH = m.G0
	m.G0 = bH + 32
	goto H
N:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn21239(m, d)
	a = m.M
	goto b
Q:
	aa = d + 40
	az = Y
R:
	bA = *(*int32)(unsafe.Add(a, uint32(aa)))
	bB = Fn21238(m, bA, q)
	a = m.M
	if bB == 0 {
		goto h
	}
	aA = az + 1
	bC = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if aA < bC {
		aa = aa + 4
		az = aA
		goto R
	}
	goto b
P:
	bz = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if bz <= 0 {
		goto b
	}
	goto Q
O:
	bv = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if bv <= 0 {
		goto b
	}
	Z = d + 40
	ax = Y
S:
	bw = *(*int32)(unsafe.Add(a, uint32(Z)))
	bx = Fn21238(m, bw, q)
	a = m.M
	ay = ax + 1
	by = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if ay < by {
		Z = Z + 4
		ax = ay
		goto S
	}
	goto b
i:
	aC = *(*int32)(unsafe.Add(a, uint32(D)+52))
	bO = *(*int32)(unsafe.Add(a, uint32(aC)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(bO+h<<2)))
	aD = *(*int32)(unsafe.Add(a, uint32(ac)))
	bP = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if bP != 0 {
		goto o
	}
	bX = *(*int64)(unsafe.Add(a, uint32(aD)+24))
	bQ = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	bY = *(*int64)(unsafe.Add(a, uint32(bQ)+24))
	if bX != bY {
		goto o
	}
	bR = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	*(*int32)(unsafe.Add(a, uint32(k))) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	aF = bS
T:
	*(*int32)(unsafe.Add(a, uint32(n))) = aF
	J = 0
	K = o
	goto f
q:
	bL = *(*int32)(unsafe.Add(a, uint32(i+h<<2+20)))
	ab = bL
	goto r
o:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = aE
	aF = aE
	goto T
}
func Fn21761(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, aq, b, ar, as, at, u, J, K, d, i, v, au, L, N, O int32
	var P, av, aw, w, ax, Q, x, q, ay, az, aA, aB, aC, y, R, S int32
	var e, j, z, aD, T, U, V, W, aE, aF, A, aG, X, B, r, aH int32
	var aI, aJ, aK, Y, aL, aM, aN, aO, aP, Z, C, aQ, aR, aS, aa, ab int32
	var ac, aT, aU, aV, k, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6 int32
	var a7, a8, c int32
	var D, a9, ba, bb, bc, bd, be, bf, bg, bh, ad, ae, E, af, ag, l int64
	var F, ah, bi, bj, ai, bk, f, n, aj, o, G, ak, bl, bm, bn, g int64
	var p, s, al, am, bo, bp, an, ao, ap, H, h, bq, br, bs, I, bt int64
	var bu, bv, bw, bx int64
	_ = a7
	t = 0
	D = 0
	aq = m.G0
	b = aq - 160
	m.G0 = b
	ar = Fn21771(m, l0, l1)
	a = m.M
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1524)))
	if as&1 != 0 {
		c = t
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if at != 0 {
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if aC == 0 {
		goto i
	}
	y = b + 112
	R = 0
	S = 16394
	*(*uint16)(unsafe.Add(a, uint32(y)+4)) = uint16(R)
	if l0 == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == 0 {
		goto c
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(e)+84)))
	if j == 0 {
		goto l
	}
	z = j << 1
m:
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(z+(e+84)))))
	if S == aD {
		goto c
	}
	T = z - 2
	if T != 0 {
		z = T
		goto m
	}
	if 14 < uint32(j) {
		goto c
	}
	U = j
n:
	V = 1
	*(*uint16)(unsafe.Add(a, uint32(e+U<<(uint(V)%32))+86)) = uint16(S)
	*(*int32)(unsafe.Add(a, uint32(y))) = e
	W = j + V
	*(*uint16)(unsafe.Add(a, uint32(e)+84)) = uint16(W)
	*(*uint16)(unsafe.Add(a, uint32(y)+4)) = uint16(W)
c:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	bd = *(*int64)(unsafe.Add(a, uint32(l0)+1192))
	be = *(*int64)(unsafe.Add(a, uint32(l0)+1200))
	bf = *(*int64)(unsafe.Add(a, uint32(l0)+1088))
	bg = *(*int64)(unsafe.Add(a, uint32(l0)+1096))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	A = m.T0[aF].(func(*base.Module, int32, float64, float64, float64, float64) int32)(m, aE, base.F64_convert_i64_s(bd), base.F64_convert_i64_s(be), base.F64_convert_i64_s(bf), base.F64_convert_i64_s(bg))
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	X = b + 112
	B = int32(*(*uint16)(unsafe.Add(a, uint32(X)+4)))
	if B == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(X)))
	if r == 0 {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(r)))
	if aH != 764702 {
		goto d
	}
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(r)+84)))
	if uint32(aI) < uint32(B) {
		goto d
	}
	aJ = B - 1
	*(*uint16)(unsafe.Add(a, uint32(r)+84)) = uint16(aJ)
d:
	if A == 0 {
		goto o
	}
	if A == 268435457 {
		goto i
	}
	Fn21514(m, l0, 8903943, 0)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	c = 42
b:
	m.G0 = b + 160
	return c
i:
	if ar == 0 {
		c = t
		goto b
	}
	bh = *(*int64)(unsafe.Add(a, uint32(l0)+1360))
	ad = base.I64_div_s(bh, int64(1000000))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1524)))
	if Y&8 == 0 {
		goto p
	}
	C = Y
q:
	E = 0
	if C&2 == 0 {
		f = E
		n = E
		goto e
	}
	af = 0
	ag = *(*int64)(unsafe.Add(a, uint32(l0)+1104))
	if ag <= af {
		f = E
		n = af
		goto e
	}
	l = *(*int64)(unsafe.Add(a, uint32(l0)+1088))
	F = base.I64_div_s(l, ag)
	ah = *(*int64)(unsafe.Add(a, uint32(l0)+1096))
	if 10001 <= l {
		goto r
	}
	ai = 0
	if l <= ai {
		f = F
		n = ai
		goto e
	}
	bk = base.I64_div_s(ah*100, l)
	f = F
	n = bk
e:
	if C&4 == 0 {
		goto s
	}
	aj = *(*int64)(unsafe.Add(a, uint32(l0)+1208))
	if aj <= 0 {
		goto t
	}
	o = *(*int64)(unsafe.Add(a, uint32(l0)+1192))
	G = base.I64_div_s(o, aj)
	ak = *(*int64)(unsafe.Add(a, uint32(l0)+1200))
	if 10001 <= o {
		goto u
	}
	if o <= 0 {
		g = G
		p = D
		goto f
	}
	bn = base.I64_div_s(ak*100, o)
	g = G
	p = bn
f:
	if g < f {
		goto v
	}
	s = g
w:
	al = 0
	if al < s {
		goto x
	}
	am = al
y:
	Fn21772(m, b+104, am)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	Fn21772(m, b+96, s)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Fn21772(m, b+88, ad)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(l0)+1096))
	bp = *(*int64)(unsafe.Add(a, uint32(l0)+1200))
	an = bo + bp
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1524)))
	if aa&2 != 0 {
		goto z
	}
	ab = 1096
A:
	ao = *(*int64)(unsafe.Add(a, uint32(l0+ab)))
	if aa&4 != 0 {
		goto B
	}
	ac = 1200
C:
	ap = *(*int64)(unsafe.Add(a, uint32(l0+ac)))
	H = ao + ap
	if base.B2i32(ap < 0)^base.B2i32(H < ao) != 0 {
		goto D
	}
	h = H
E:
	if 10001 <= h {
		goto F
	}
	if h <= 0 {
		I = 0
		goto j
	}
	bs = base.I64_div_s(an*100, h)
	I = bs
j:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	aU = Fn21773(m, h, b+112|14)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(l0)+1200))
	k = Fn21773(m, bt, b+112)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(l0)+1096))
	aX = Fn21773(m, bu, k+7)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(l0)+1208))
	aZ = Fn21773(m, bv, k+21)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(l0)+1104))
	a1 = Fn21773(m, bw, k+28)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(l0)+1304))
	a3 = Fn21773(m, bx, k+35)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b - -64))) = a3
	*(*int32)(unsafe.Add(a, uint32(b+48))) = a1
	*(*int32)(unsafe.Add(a, uint32(b+44))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b+40))) = aX
	*(*int64)(unsafe.Add(a, uint32(b+32))) = n
	*(*int32)(unsafe.Add(a, uint32(b+24))) = k
	*(*int64)(unsafe.Add(a, uint32(b+16))) = p
	*(*int32)(unsafe.Add(a, uint32(b+60))) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b+56))) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b+52))) = b + 96
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aU
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	Fn21689(m, aT, 8564298, b)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	a7 = Fn27955(m, a6)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	c = t
	goto b
k:
	u = b + 112
	J = 0
	K = 16399
	*(*uint16)(unsafe.Add(a, uint32(u)+4)) = uint16(J)
	if l0 == 0 {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d == 0 {
		goto g
	}
	i = int32(*(*uint16)(unsafe.Add(a, uint32(d)+84)))
	if i == 0 {
		goto G
	}
	v = i << 1
H:
	au = int32(*(*uint16)(unsafe.Add(a, uint32(v+(d+84)))))
	if K == au {
		goto g
	}
	L = v - 2
	if L != 0 {
		v = L
		goto H
	}
	if 14 < uint32(i) {
		goto g
	}
	N = i
I:
	O = 1
	*(*uint16)(unsafe.Add(a, uint32(d+N<<(uint(O)%32))+86)) = uint16(K)
	*(*int32)(unsafe.Add(a, uint32(u))) = d
	P = i + O
	*(*uint16)(unsafe.Add(a, uint32(d)+84)) = uint16(P)
	*(*uint16)(unsafe.Add(a, uint32(u)+4)) = uint16(P)
g:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	a9 = *(*int64)(unsafe.Add(a, uint32(l0)+1192))
	ba = *(*int64)(unsafe.Add(a, uint32(l0)+1200))
	bb = *(*int64)(unsafe.Add(a, uint32(l0)+1088))
	bc = *(*int64)(unsafe.Add(a, uint32(l0)+1096))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	w = m.T0[aw].(func(*base.Module, int32, int64, int64, int64, int64) int32)(m, av, a9, ba, bb, bc)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Q = b + 112
	x = int32(*(*uint16)(unsafe.Add(a, uint32(Q)+4)))
	if x == 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(Q)))
	if q == 0 {
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(q)))
	if ay != 764702 {
		goto h
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(q)+84)))
	if uint32(az) < uint32(x) {
		goto h
	}
	aA = x - 1
	*(*uint16)(unsafe.Add(a, uint32(q)+84)) = uint16(aA)
h:
	if w == 0 {
		goto J
	}
	if w == 268435457 {
		goto i
	}
	Fn21514(m, l0, 8903943, 0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	c = 42
	goto b
G:
	N = J
	goto I
a:
	return 0
J:
	c = w
	goto b
l:
	U = R
	goto n
o:
	c = A
	goto b
p:
	ae = *(*int64)(unsafe.Add(a, uint32(l0)+1880))
	if ae != 0 {
		goto K
	}
L:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	Fn21689(m, aN, 9325832, 0)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1524)))
	Z = aP | 8
	*(*uint8)(unsafe.Add(a, uint32(l0)+1524)) = uint8(Z)
	C = Z
	goto q
K:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ae
	Fn21689(m, aL, 9323792, b+80)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto L
r:
	bi = base.I64_div_u_s(l, int64(100))
	bj = base.I64_div_s(ah, bi)
	f = F
	n = bj
	goto e
s:
	g = 0
	p = D
	goto f
t:
	g = 0
	p = D
	goto f
u:
	bl = base.I64_div_u_s(o, int64(100))
	bm = base.I64_div_s(ak, bl)
	g = G
	p = bm
	goto f
v:
	s = f
	goto w
x:
	am = s - ad
	goto y
z:
	ab = 1088
	goto A
B:
	ac = 1192
	goto C
D:
	h = H>>63 ^ int64(-9223372036854775807-1)
	goto E
F:
	bq = base.I64_div_u_s(h, int64(100))
	br = base.I64_div_s(an, bq)
	I = br
	goto j
}
func Fn22410(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, aF, aG, aH, aI, J, o, aJ, b, u, K, aK, L, aL, aM, aN int32
	var k, aO, aP, aQ, aR, N, O, P, c, f, l, p, i, Q, v, w int32
	var R, aS, aT, aU, aV, aW, S, T, x, U, V, W, q, aX, y, aY int32
	var aZ, a0, z, g, A, d, X, Y, B, Z, C, aa, ab, ac, ad, ae int32
	var D, a1, r, a2, a3, j, E, af, a4, ag, ah, a5, F, ai, a6, aj int32
	var ak, a7, al, am, an, G, ao, a8, ap, s, aq, ar, as, h, at, e int32
	var au, av, H, aw, I, ax, ay, az, aA, aB, aC, a9, n, aD, ba, aE int32
	var bb, bc, bd int32
	t = 0
	aF = m.G0
	m.G0 = aF - 32
	aG = m.G0
	if aG < t {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if 0 < aH {
		goto e
	}
	aE = t
f:
	bb = Fn22411(m, l0, aE)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = m.G0
	m.G0 = bd + 32
	return bb
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	J = aI - 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	b = aJ
	u = t
g:
	K = u << 2
	aK = *(*int32)(unsafe.Add(a, uint32(o+72+K)))
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+32))
	k = m.T0[aN].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, aK, L*aL, L, 1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if uint32(aP) < uint32(J) {
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+32))
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	O = base.I32_rem_u_s(aR, N)
	if O != 0 {
		goto i
	}
	P = N
j:
	c = P
k:
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = *(*int32)(unsafe.Add(a, uint32(b)+28))
	p = base.I32_rem_u_s(l, f)
	if 0 < p {
		goto l
	}
	i = p
m:
	if c <= 0 {
		D = p
		goto c
	}
	Q = l1 + K
	if i <= 0 {
		goto n
	}
	x = 7
	U = i << (uint(x) % 32)
	V = l << (uint(x) % 32)
	W = i & x
	q = 0
o:
	aX = *(*int32)(unsafe.Add(a, uint32(Q)))
	y = *(*int32)(unsafe.Add(a, uint32(k+q<<2)))
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	m.T0[aZ].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, l0, b, aX, y, q<<3, 0, l)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	z = V + y
	if U != 0 {
		goto p
	}
q:
	g = int32(*(*uint16)(unsafe.Add(a, uint32(z-128))))
	A = 0
	if base.B2i32(uint32(i) < 8) == A {
		goto r
	}
	Z = A
s:
	C = V + y + Z<<7
	aa = W
t:
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(g)
	ab = C + 128
	ac = aa - 1
	if ac != 0 {
		C = ab
		aa = ac
		goto t
	}
	ad = ab
u:
	ae = q + 1
	if ae != c {
		q = ae
		goto o
	}
	D = ad
c:
	a1 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if a1 != J {
		n = D
		goto b
	}
	r = l + i
	a2 = base.I32_div_u_s(r, f)
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if a3 <= c {
		n = r
		goto b
	}
	j = r << 7
	if uint32(r) < uint32(f) {
		goto v
	}
	if f <= 0 {
		goto w
	}
	al = 7
	am = f << (uint(al) % 32)
	an = f & al
	G = c
x:
	ao = k + G<<2
	a8 = *(*int32)(unsafe.Add(a, uint32(ao-4)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if j != 0 {
		goto y
	}
z:
	s = ap
	aq = 0
	ar = a8
A:
	as = am + ar
	h = int32(*(*uint16)(unsafe.Add(a, uint32(as-128))))
	at = 0
	if 8 <= uint32(f) {
		goto B
	}
	aw = at
C:
	I = s + aw<<7
	ax = an
D:
	*(*uint16)(unsafe.Add(a, uint32(I))) = uint16(h)
	ay = I + 128
	az = ax - 1
	if az != 0 {
		I = ay
		ax = az
		goto D
	}
	aA = ay
E:
	aB = aq + 1
	if uint32(aB) < uint32(a2) {
		s = s + am
		aq = aB
		ar = as
		goto A
	}
	aC = G + 1
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aC < a9 {
		G = aC
		goto x
	}
	n = aA
b:
	aD = u + 1
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if aD < ba {
		b = b + 84
		u = aD
		goto g
	}
	aE = n
	goto f
a:
	return 0
h:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = aQ
	goto k
i:
	P = O
	goto j
l:
	i = f - p
	goto m
n:
	v = 0
	w = k
	R = c
F:
	aS = *(*int32)(unsafe.Add(a, uint32(Q)))
	aT = *(*int32)(unsafe.Add(a, uint32(w)))
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	m.T0[aV].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, l0, b, aS, aT, v, 0, l)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	S = v + 8
	T = R - 1
	if T != 0 {
		v = S
		w = w + 4
		R = T
		goto F
	}
	D = S
	goto c
p:
	base.MemoryFill(m, z, int32(0), U)
	goto q
r:
	d = z
	X = A
G:
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(d+896))) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(d+768))) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(d+640))) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(d+512))) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(d+384))) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(d+256))) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(d+128))) = uint16(g)
	Y = d + 1024
	B = X + 8
	if i&2147483640 != B {
		d = Y
		X = B
		goto G
	}
	if W == 0 {
		ad = Y
		goto u
	}
	Z = B
	goto s
v:
	E = k + c<<2
	af = c
H:
	a4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if j != 0 {
		goto I
	}
J:
	ag = E + 4
	ah = af + 1
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ah < a5 {
		E = ag
		af = ah
		goto H
	}
	n = ag
	goto b
I:
	base.MemoryFill(m, a4, int32(0), j)
	goto J
w:
	F = k + c<<2
	ai = c
K:
	a6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if j != 0 {
		goto L
	}
M:
	aj = F + 4
	ak = ai + 1
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ak < a7 {
		F = aj
		ai = ak
		goto K
	}
	n = aj
	goto b
L:
	base.MemoryFill(m, a6, int32(0), j)
	goto M
y:
	base.MemoryFill(m, ap, int32(0), j)
	goto z
B:
	e = s
	au = at
N:
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(h)
	*(*uint16)(unsafe.Add(a, uint32(e+896))) = uint16(h)
	*(*uint16)(unsafe.Add(a, uint32(e+768))) = uint16(h)
	*(*uint16)(unsafe.Add(a, uint32(e+640))) = uint16(h)
	*(*uint16)(unsafe.Add(a, uint32(e+512))) = uint16(h)
	*(*uint16)(unsafe.Add(a, uint32(e+384))) = uint16(h)
	*(*uint16)(unsafe.Add(a, uint32(e+256))) = uint16(h)
	*(*uint16)(unsafe.Add(a, uint32(e+128))) = uint16(h)
	av = e + 1024
	H = au + 8
	if f&2147483640 != H {
		e = av
		au = H
		goto N
	}
	if an == 0 {
		aA = av
		goto E
	}
	aw = H
	goto C
}
func Fn22414(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, aF, aG, aH, aI, J, o, aJ, b, u, K, aK, L, aL, aM, aN int32
	var k, aO, aP, aQ, aR, N, O, P, c, f, l, p, i, Q, v, w int32
	var R, aS, aT, aU, aV, aW, S, T, x, U, V, W, q, aX, y, aY int32
	var aZ, a0, z, g, A, d, X, Y, B, Z, C, aa, ab, ac, ad, ae int32
	var D, a1, r, a2, a3, j, E, af, a4, ag, ah, a5, F, ai, a6, aj int32
	var ak, a7, al, am, an, G, ao, a8, ap, s, aq, ar, as, h, at, e int32
	var au, av, H, aw, I, ax, ay, az, aA, aB, aC, a9, n, aD, ba, aE int32
	var bb, bc, bd int32
	t = 0
	aF = m.G0
	m.G0 = aF - 32
	aG = m.G0
	if aG < t {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if 0 < aH {
		goto e
	}
	aE = t
f:
	bb = Fn22411(m, l0, aE)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = m.G0
	m.G0 = bd + 32
	return bb
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	J = aI - 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	b = aJ
	u = t
g:
	K = u << 2
	aK = *(*int32)(unsafe.Add(a, uint32(o+72+K)))
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+32))
	k = m.T0[aN].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, aK, L*aL, L, 1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if uint32(aP) < uint32(J) {
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+32))
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	O = base.I32_rem_u_s(aR, N)
	if O != 0 {
		goto i
	}
	P = N
j:
	c = P
k:
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = *(*int32)(unsafe.Add(a, uint32(b)+28))
	p = base.I32_rem_u_s(l, f)
	if 0 < p {
		goto l
	}
	i = p
m:
	if c <= 0 {
		D = p
		goto c
	}
	Q = l1 + K
	if i <= 0 {
		goto n
	}
	x = 7
	U = i << (uint(x) % 32)
	V = l << (uint(x) % 32)
	W = i & x
	q = 0
o:
	aX = *(*int32)(unsafe.Add(a, uint32(Q)))
	y = *(*int32)(unsafe.Add(a, uint32(k+q<<2)))
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	m.T0[aZ].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, l0, b, aX, y, q<<3, 0, l)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	z = V + y
	if U != 0 {
		goto p
	}
q:
	g = int32(*(*uint16)(unsafe.Add(a, uint32(z-128))))
	A = 0
	if base.B2i32(uint32(i) < 8) == A {
		goto r
	}
	Z = A
s:
	C = V + y + Z<<7
	aa = W
t:
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(g)
	ab = C + 128
	ac = aa - 1
	if ac != 0 {
		C = ab
		aa = ac
		goto t
	}
	ad = ab
u:
	ae = q + 1
	if ae != c {
		q = ae
		goto o
	}
	D = ad
c:
	a1 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if a1 != J {
		n = D
		goto b
	}
	r = l + i
	a2 = base.I32_div_u_s(r, f)
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if a3 <= c {
		n = r
		goto b
	}
	j = r << 7
	if uint32(r) < uint32(f) {
		goto v
	}
	if f <= 0 {
		goto w
	}
	al = 7
	am = f << (uint(al) % 32)
	an = f & al
	G = c
x:
	ao = k + G<<2
	a8 = *(*int32)(unsafe.Add(a, uint32(ao-4)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if j != 0 {
		goto y
	}
z:
	s = ap
	aq = 0
	ar = a8
A:
	as = am + ar
	h = int32(*(*uint16)(unsafe.Add(a, uint32(as-128))))
	at = 0
	if 8 <= uint32(f) {
		goto B
	}
	aw = at
C:
	I = s + aw<<7
	ax = an
D:
	*(*uint16)(unsafe.Add(a, uint32(I))) = uint16(h)
	ay = I + 128
	az = ax - 1
	if az != 0 {
		I = ay
		ax = az
		goto D
	}
	aA = ay
E:
	aB = aq + 1
	if uint32(aB) < uint32(a2) {
		s = s + am
		aq = aB
		ar = as
		goto A
	}
	aC = G + 1
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aC < a9 {
		G = aC
		goto x
	}
	n = aA
b:
	aD = u + 1
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if aD < ba {
		b = b + 84
		u = aD
		goto g
	}
	aE = n
	goto f
a:
	return 0
h:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = aQ
	goto k
i:
	P = O
	goto j
l:
	i = f - p
	goto m
n:
	v = 0
	w = k
	R = c
F:
	aS = *(*int32)(unsafe.Add(a, uint32(Q)))
	aT = *(*int32)(unsafe.Add(a, uint32(w)))
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	m.T0[aV].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, l0, b, aS, aT, v, 0, l)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	S = v + 8
	T = R - 1
	if T != 0 {
		v = S
		w = w + 4
		R = T
		goto F
	}
	D = S
	goto c
p:
	base.MemoryFill(m, z, int32(0), U)
	goto q
r:
	d = z
	X = A
G:
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(d+896))) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(d+768))) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(d+640))) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(d+512))) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(d+384))) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(d+256))) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(d+128))) = uint16(g)
	Y = d + 1024
	B = X + 8
	if i&2147483640 != B {
		d = Y
		X = B
		goto G
	}
	if W == 0 {
		ad = Y
		goto u
	}
	Z = B
	goto s
v:
	E = k + c<<2
	af = c
H:
	a4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if j != 0 {
		goto I
	}
J:
	ag = E + 4
	ah = af + 1
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ah < a5 {
		E = ag
		af = ah
		goto H
	}
	n = ag
	goto b
I:
	base.MemoryFill(m, a4, int32(0), j)
	goto J
w:
	F = k + c<<2
	ai = c
K:
	a6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if j != 0 {
		goto L
	}
M:
	aj = F + 4
	ak = ai + 1
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ak < a7 {
		F = aj
		ai = ak
		goto K
	}
	n = aj
	goto b
L:
	base.MemoryFill(m, a6, int32(0), j)
	goto M
y:
	base.MemoryFill(m, ap, int32(0), j)
	goto z
B:
	e = s
	au = at
N:
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(h)
	*(*uint16)(unsafe.Add(a, uint32(e+896))) = uint16(h)
	*(*uint16)(unsafe.Add(a, uint32(e+768))) = uint16(h)
	*(*uint16)(unsafe.Add(a, uint32(e+640))) = uint16(h)
	*(*uint16)(unsafe.Add(a, uint32(e+512))) = uint16(h)
	*(*uint16)(unsafe.Add(a, uint32(e+384))) = uint16(h)
	*(*uint16)(unsafe.Add(a, uint32(e+256))) = uint16(h)
	*(*uint16)(unsafe.Add(a, uint32(e+128))) = uint16(h)
	av = e + 1024
	H = au + 8
	if f&2147483640 != H {
		e = av
		au = H
		goto N
	}
	if an == 0 {
		aA = av
		goto E
	}
	aw = H
	goto C
}
func Fn22511(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn22516(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn23200(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	B = Fn26712(m, b+12, l1, p, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l2)+3204))
	*(*int32)(unsafe.Add(a, uint32(l2)+3204)) = C + 1
	W = Fn26722(m, A+C<<6, B)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = Fn26714(m, B)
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
	e = q<<4 + 23894640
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 24309316
	Fn23201(m, l2, b+12, b+8)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = Fn26714(m, b+12)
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
func Fn24690(m *base.Module, l0 int32) int32 {
	a := m.M
	var Y, Z, g, aa, ab, c, b, ac, h, i, A, ad, ae, j, af, ag int32
	var ah, ai, B, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av int32
	var e, k, aw, ax, l, ay, az, aA, n, aB, aC, aD, o, aE, aF, aG int32
	var aH, C, p, aI, aJ, aK, aL, D, E, aM, aN, F, aO, aP, G, aQ int32
	var aR, aS, aT, q, aU, aV, aW, aX, aY, H, aZ, a0, a1, I, J, a2 int32
	var r, a3, a4, a5, a6, K, a7, s, a8, a9, t, ba, bb, bc, bd, u int32
	var v, L, N, be, O, bf, bg, w, bh, P, f, bi, d, bj, Q, x int32
	var bk, bl, R, S, T, y, bm, bn, bo, U, bp, z, bq, br, V, W int32
	var bs int32
	var X, bt int64
	var bu float64
	_, _, _, _, _, _, _, _ = ad, ah, al, ap, at, aM, aO, aZ
	Y = m.G0
	m.G0 = Y - 32
	Z = m.G0
	if Z < 0 {
		goto d
	}
	g = Fn25472(m, 360)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if g != 0 {
		goto e
	}
f:
	bs = m.G0
	m.G0 = bs + 32
	return g
d:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
e:
	ab = m.G0
	c = ab - 16
	m.G0 = c
	b = Fn23052(m, g, l0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	h = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+224)) = uint16(h)
	i = 24309316
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = i
	*(*uint16)(unsafe.Add(a, uint32(b)+160)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = i
	*(*uint16)(unsafe.Add(a, uint32(b)+96)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = 23939072
	A = 284
	ad = Fn25595(m, b+A, l0+A)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = j
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+108))
	ah = m.T0[ag].(func(*base.Module, int32, int32, int32, int32) int32)(m, b, j, 1, c+12)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	B = 1
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+108))
	al = m.T0[ak].(func(*base.Module, int32, int32, int32, int32) int32)(m, b, B, B, c+12)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+108))
	ap = m.T0[ao].(func(*base.Module, int32, int32, int32, int32) int32)(m, b, 2, 1, c+12)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+108))
	at = m.T0[as].(func(*base.Module, int32, int32, int32, int32) int32)(m, b, 3, 1, c+12)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = m.G0
	e = av - 16
	m.G0 = e
	if l0 == b {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if k != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = 0
	if l0 != b {
		goto i
	}
j:
	E = 156
	aM = Fn26720(m, b+E, l0+E)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	F = 220
	aO = Fn26720(m, b+F, l0+F)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if G != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 0
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if aT != 0 {
		goto m
	}
n:
	bu = *(*float64)(unsafe.Add(a, uint32(l0)+328))
	*(*float64)(unsafe.Add(a, uint32(b)+328)) = bu
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = aX
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+352)))
	*(*uint8)(unsafe.Add(a, uint32(b)+352)) = uint8(aY)
	H = 92
	aZ = Fn26720(m, b+H, l0+H)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+336)))
	*(*uint16)(unsafe.Add(a, uint32(b)+336)) = uint16(a1)
	I = 284
	J = b + I
	Fn25597(m, J, l0+I)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if r != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 0
	Fn26561(m, 25706844)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	a7 = *(*int32)(unsafe.Add(a, _consts[131]))
	Fn27846(m, a7)
	a = m.M
	if K != 0 {
		goto q
	}
r:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if t != 0 {
		goto s
	}
t:
	u = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if u != 0 {
		goto u
	}
v:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	if bg == 0 {
		goto c
	}
	w = Fn25472(m, 152)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if w == 0 {
		goto w
	}
	P = 0
	base.MemoryFill(m, w, P, int32(152))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = w
	f = P
x:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	d = *(*int32)(unsafe.Add(a, uint32(bi+f)))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+344))
	Q = bj + f
	x = *(*int32)(unsafe.Add(a, uint32(Q)))
	if d == x {
		goto y
	}
	if x != 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(Q))) = d
	if d != 0 {
		bl = *(*int32)(unsafe.Add(a, uint32(d)+8))
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = bl + 1
	}
y:
	R = f + 4
	if R != 152 {
		f = R
		goto x
	}
c:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = S
	T = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if T == S {
		goto b
	}
	y = Fn12170(m, T, 23917656, 23894368, 0)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if y == 0 {
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(y)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+156))
	U = m.T0[bo].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if U == 0 {
		goto b
	}
	z = Fn25472(m, 16)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if z == 0 {
		goto B
	}
	Fn24675(m, z, J, U, e+12)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	V = z
C:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = V
b:
	W = 16
	m.G0 = e + W
	m.G0 = c + W
	goto f
g:
	Fn24674(m, k)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn24939(m, k)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto h
i:
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l != 0 {
		goto D
	}
E:
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if n != 0 {
		goto F
	}
G:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if o != 0 {
		goto H
	}
	C = 0
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	p = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if p != 0 {
		goto J
	}
	D = 0
K:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	bt = *(*int64)(unsafe.Add(a, uint32(l0)+84))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = bt
	goto j
D:
	ay = *(*int32)(unsafe.Add(a, uint32(l)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	m.T0[az].(func(*base.Module, int32))(m, l)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto E
F:
	aB = *(*int32)(unsafe.Add(a, uint32(n)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	m.T0[aC].(func(*base.Module, int32))(m, n)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto G
H:
	aE = *(*int32)(unsafe.Add(a, uint32(o)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	aG = m.T0[aF].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	C = aG
	goto I
J:
	aI = *(*int32)(unsafe.Add(a, uint32(p)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	aK = m.T0[aJ].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	D = aK
	goto K
k:
	aQ = Fn24657(m, G)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Fn24939(m, aQ)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto l
m:
	q = Fn25472(m, 564)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if q != 0 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = q
	goto n
L:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	Fn24656(m, q, aV)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto M
o:
	a3 = *(*int32)(unsafe.Add(a, uint32(r)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	m.T0[a4].(func(*base.Module, int32))(m, r)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto p
q:
	s = Fn25472(m, 840)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if s != 0 {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = s
	goto r
N:
	Fn24800(m, s, K)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto O
s:
	ba = *(*int32)(unsafe.Add(a, uint32(t)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+16))
	bc = m.T0[bb].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = bc
	goto t
u:
	v = 0
P:
	L = v + u
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if N != 0 {
		goto Q
	}
R:
	O = v + 4
	if O != 152 {
		v = O
		goto P
	}
	Fn25474(m, u)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = 0
	goto v
Q:
	Fn26018(m, N)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	goto R
w:
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = 0
	goto c
z:
	Fn26018(m, x)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto A
B:
	V = 0
	goto C
}
func Fn24886(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aE, c, q, aF, v, g, w, aG, aH, aI, x, T, y, z, aJ, aK int32
	var aL, e, b, aM, A, aN, r, U, V, aO, W, d, X, h, aP, Y int32
	var aQ, aR, aS, aT, aU, aV, Z, B, aW, C, aX, aa, aY, ab, D, aZ int32
	var E, a0, ac, F, G, ad, ae, s, H, I, t, a1, af, ag, a2, i int32
	var J, ah, K, L, ai, aj, N, O, ak, j, a3, al, am, an, k, a4 int32
	var ao, a5, ap, a6, a7, aq, ar, as, l, at, au, av, a8, aw, ax, P int32
	var Q, ay, f, n, a9, ba, az, bb, o, bc, p, bd, be, aA, bf, bg int32
	var bh, bi, bj, bk, bl, bm, bn, u, bo, bp, bq, br, bs, bt, bu, aB int32
	var R, bv, S, aC, bw, bx, by, aD int32
	_, _, _ = aU, br, bt
	aE = m.G0
	c = aE - 80
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if q != 0 {
		goto l
	}
	aD = c
m:
	m.G0 = aD + 80
	return
l:
	aF = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if 0 < aF {
		goto n
	}
	S = q
	aC = c
o:
	bw = *(*int32)(unsafe.Add(a, uint32(S)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	m.T0[bx].(func(*base.Module, int32))(m, S)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	aD = aC
	goto m
n:
	v = q
	g = 0
p:
	w = 0
	if g < w {
		x = w
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if aG <= g {
		x = w
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(aH+g<<2)))
	x = aI
d:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	y = g + 1
	z = 0
	if y < z {
		e = z
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if aJ <= y {
		e = z
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(T)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(aK+y<<2)))
	e = aL
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x
	b = c + 16
	aM = 8
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(aM)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24309316
	A = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if A == 0 {
		goto q
	}
	r = Fn26959(m, A)
	a = m.M
	U = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if r <= 1023 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	V = U | -32
s:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(V)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 1
t:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aO
	W = m.G0
	d = W + -64
	m.G0 = d
	X = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if X == 0 {
		goto u
	}
	Y = X
v:
	aQ = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(aQ)
	*(*int32)(unsafe.Add(a, uint32(d))) = 24309316
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if aR != 0 {
		goto w
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	D = base.I32_extend16_s(ab)
	if ab&17 != 0 {
		E = 0
		goto f
	}
	if D&2 != 0 {
		E = c + 22
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	E = aZ
f:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if D < 0 {
		goto x
	}
	ac = D >> 5
y:
	F = ac
	G = Y
	ad = E
z:
	if 0 < F {
		goto A
	}
	f = G
B:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < a9 {
		goto C
	}
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if az == 0 {
		goto D
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
	if bb == 0 {
		goto E
	}
	u = az
F:
	bo = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if bo != 0 {
		goto G
	}
	Fn27071(m, u, e, l1)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
b:
	br = Fn26714(m, d)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
H:
	m.G0 = d - -64
	bt = Fn26714(m, b)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	aB = g + 2
	R = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bv = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if aB < bv {
		v = R
		g = aB
		goto p
	}
	S = R
	aC = c
	goto o
q:
	aN = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(aN)
	goto t
r:
	V = U&31 | r<<5
	goto s
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 512
	h = Fn25472(m, 6144)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	if h == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	Y = h
	goto v
a:
	return
I:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto H
w:
	aS = Fn26721(m, d, b)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = Fn26768(m, aS)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	B = base.I32_extend16_s(Z)
	if Z&17 != 0 {
		C = 0
		goto g
	}
	if B&2 != 0 {
		C = W + -58
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)+16))
	C = aW
g:
	aX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if B < 0 {
		goto J
	}
	aa = B >> 5
K:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = aa
	G = aY
	ad = C
	goto z
J:
	aa = aX
	goto K
x:
	ac = a0
	goto y
A:
	ae = F
	s = G
	H = ad
L:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	t = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if t < a1 {
		P = t
		goto c
	}
	af = 0
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(s)+6)))
	if ag == af {
		N = t
		O = af
		goto h
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = ag
	K = t
	i = J
	ah = K
M:
	L = a2 + i&65535*12
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(L)+4)))
	if ai == I {
		P = L
		goto c
	}
	if uint32(I) < uint32(ai) {
		N = ah
		O = i
		goto h
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(L)+8)))
	if aj != 0 {
		J = aj
		K = i
		i = J
		ah = K
		goto M
	}
	N = i
	O = 0
h:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j != a3 {
		goto N
	}
	if j != 65535 {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	Q = 0
Q:
	ay = ae - 1
	if ay != 0 {
		ae = ay
		s = Q
		H = H + 2
		goto L
	}
	f = Q
	goto B
c:
	Q = P
	goto Q
i:
	l = as + ar*12
	at = 0
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = at
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	*(*uint16)(unsafe.Add(a, uint32(l)+8)) = uint16(O)
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(I)
	au = N & 65535
	if au == at {
		goto R
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint16)(unsafe.Add(a, uint32(a8+au*12)+8)) = uint16(aw)
	ax = aw
S:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ax + 1
	P = l
	goto c
N:
	aq = s
	ar = j
	as = ak
	goto i
T:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ap = a5 * 12
	if ap != 0 {
		goto U
	}
V:
	Fn25474(m, ao)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aq = k + (s - ak)
	ar = a7
	as = k
	goto i
O:
	al = 64535
	if al <= j {
		goto W
	}
	am = j
X:
	an = am + 1000
	k = Fn25472(m, an*12)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if k != 0 {
		goto T
	}
	goto P
W:
	am = al
	goto X
U:
	base.MemoryCopy(m, k, ao, ap)
	goto V
R:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint16)(unsafe.Add(a, uint32(aq)+6)) = uint16(av)
	ax = av
	goto S
C:
	if n == 0 {
		goto b
	}
	m.T0[n].(func(*base.Module, int32))(m, e)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto b
D:
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	goto b
E:
	o = Fn25472(m, 24)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if o != 0 {
		goto Y
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < bh {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
j:
	if n != 0 {
		goto Z
	}
aa:
	if o == 0 {
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(o)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	m.T0[bk].(func(*base.Module, int32))(m, o)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto b
k:
	bn = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+10)) = uint8(bn)
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	u = p
	goto F
ab:
	Fn27071(m, p, aA, l1)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto k
Y:
	p = Fn27064(m, o, n, 0, 1, l1)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < be {
		goto j
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	bf = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if bf == 0 {
		goto ab
	}
	Fn27072(m, p, aA, l1)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto k
Z:
	m.T0[n].(func(*base.Module, int32))(m, e)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto aa
G:
	Fn27072(m, u, e, l1)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn25147(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, bx, H, by, i, c, I, bz, bA, bB, h, ak, al, bC, am, an int32
	var bD, ao, ap, aq, j, ar, bE, bF, as, v, J, k, p, w, K, at int32
	var bG, au, av, bH, aw, L, bI, ax, ay, az, aA, aB, aC, x, bJ, aD int32
	var e, aE, bK, N, O, aF, bL, P, aG, bM, bN, aH, bO, aI, y, aJ int32
	var aK, Q, aL, bP, bQ, aM, z, R, l, q, A, S, aN, bR, aO, aP int32
	var bS, aQ, T, bT, aR, aS, aT, aU, aV, aW, B, bU, aX, f, aY, bV int32
	var U, V, b, aZ, bW, a0, W, bX, a1, X, bY, a2, a3, a4, bZ, Y int32
	var b0, a5, b1, a6, d, Z, aa, r, a7, a8, a9, b2, ba, b3, bb, C int32
	var ab, n, s, D, ac, bc, b4, bd, be, b5, bf, ad, b6, bg, bh, bi int32
	var bj, bk, bl, E, b7, bm, g, bn, b8, ae, af, b9, F, ca, cb, cc int32
	var bo, bp, cd, ce, bq, cf, cg, ch, ci, u, G, cj, ag, ah, ck, br int32
	var cl, ai, t, bs, cm, cn, co, cp, bt, cq, bu, bv, bw, aj, cr, cs int32
	o = l0 + 380
i:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	switch bx {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	default:
	}
v:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	*(*int32)(unsafe.Add(a, uint32(l0)+392)) = bv
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = bv
	bw = 0
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = bw
	goto i
x:
	*(*int32)(unsafe.Add(a, uint32(l1))) = -1
	return 192
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = aj
	cr = Fn25149(m, l0, l2)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto y
	}
	if cr != 0 {
		goto i
	}
	goto x
s:
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	*(*int32)(unsafe.Add(a, uint32(l0)+392)) = bt
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	if bt != cq {
		goto z
	}
	bu = 0
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = bu
	goto i
e:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(bs)))
	co = int32(*(*uint16)(unsafe.Add(a, uint32(cn+t>>5<<1))))
	cp = *(*int32)(unsafe.Add(a, uint32(cm+co<<4+t&31<<2)))
	return cp
u:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+412))
	ag = int32(*(*int16)(unsafe.Add(a, uint32(l0)+408)))
	if ag < 0 {
		goto B
	}
	ah = ag >> 5
C:
	if G == ah {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = G + 1
	if uint32(G) < uint32(ah) {
		goto D
	}
	ai = 65535
E:
	*(*int32)(unsafe.Add(a, uint32(l1))) = ai
	t = ai
	goto e
f:
	return u
t:
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	if cg == ch {
		bw = 0
		goto w
	}
	ci = Fn25137(m, l0, l1, l0)
	a = m.M
	u = ci
	goto f
r:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	by = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	if H == by {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = H + 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(i+H))))
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	I = base.I32_extend8_s(c)
	if 0 <= I {
		goto G
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	if I&-16 == -32 {
		goto H
	}
	if 29 < uint32((I+62)&255) {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(o)))
	if aF == h {
		goto g
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(aF+i))))
	P = (bL ^ -128) & 255
	if 63 < uint32(P) {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = 1
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(bN+c<<(uint(aH)%32))+3776)))
	aI = 2
	y = *(*int32)(unsafe.Add(a, uint32(bM+bO<<(uint(aI)%32)+P<<(uint(aI)%32))))
	*(*int32)(unsafe.Add(a, uint32(l1))) = c<<6&1984 | P
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	aK = aJ + aH
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = aK
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if Q < 192 {
		u = y
		goto f
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Q)>>5))+uint32(_consts[132]))))
	if aL == 0 {
		u = y
		goto f
	}
	bP = *(*int32)(unsafe.Add(a, uint32(aL<<2)+uint32(_consts[133])))
	if int32(uint32(bP)>>(uint(Q)%32))&1 == 0 {
		u = y
		goto f
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	if aK == bQ {
		u = y
		goto f
	}
	aM = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(z+R))))
	if uint32(l) < 204 {
		U = aM
		goto l
	}
	if l != 234 {
		goto I
	}
J:
	q = 65533
	A = R + 1
	S = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	if A == S {
		f = q
		goto b
	}
	if 224 <= uint32(l) {
		goto K
	}
	aW = A
	B = l & 31
L:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(aW+z))))
	aX = bU ^ -128
	if 63 < uint32(aX&255) {
		f = q
		goto b
	}
	if 1023 < uint32(B) {
		goto M
	}
	if uint32(B) < 12 {
		goto N
	}
	f = aX&255 | B<<6
b:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f)>>5))+uint32(_consts[134]))))
	if aY == 0 {
		goto O
	}
	bV = *(*int32)(unsafe.Add(a, uint32(aY<<2)+uint32(_consts[135])))
	U = int32(uint32(bV)>>(uint(f)%32)) & 1
l:
	V = U
m:
	if V == 0 {
		u = y
		goto f
	}
	aj = aJ - 1
	goto j
F:
	*(*int32)(unsafe.Add(a, uint32(l1))) = -1
	return 192
G:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(bA+c<<2)))
	return bB
g:
	b = *(*int32)(unsafe.Add(a, uint32(o)))
	if 244 < c {
		d = b
		goto a
	}
	if h == b {
		d = b
		goto a
	}
	if 240 <= c {
		goto P
	}
	if 224 <= c {
		goto Q
	}
	if c < 194 {
		d = b
		goto a
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(i+b))))
	a6 = (b1 ^ -128) & 255
	if 63 < uint32(a6) {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = b + 1
	r = c<<6 + a6 - 12288
R:
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r == 65533 {
		goto S
	}
	a7 = int32(uint32(r) >> 10)
	a8 = (a7 + 55232) & 65535
	if uint32(a8) < 192 {
		goto h
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a8)>>5))+uint32(_consts[132]))))
	if a9 == 0 {
		goto h
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(a9<<2)+uint32(_consts[133])))
	if int32(uint32(b2)>>(uint(a7)%32))&1 == 0 {
		goto h
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	if ba == b3 {
		goto h
	}
	bb = 0
	C = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(C+ab))))
	if uint32(n) < 204 {
		ae = bb
		goto n
	}
	if n != 234 {
		goto T
	}
U:
	s = 65533
	D = ab + 1
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	if D == ac {
		g = s
		goto c
	}
	if 224 <= uint32(n) {
		goto V
	}
	bl = D
	E = n & 31
W:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(bl+C))))
	bm = b7 ^ -128
	if 63 < uint32(bm&255) {
		g = s
		goto c
	}
	if 1023 < uint32(E) {
		goto X
	}
	if uint32(E) < 12 {
		goto Y
	}
	g = bm&255 | E<<6
c:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g)>>5))+uint32(_consts[134]))))
	if bn == 0 {
		goto Z
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(bn<<2)+uint32(_consts[135])))
	ae = int32(uint32(b8)>>(uint(g)%32)) & 1
n:
	af = ae
o:
	if af == 0 {
		goto h
	}
	aj = ba - 4
	goto j
H:
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if base.B2i32(h <= ak+1)&base.B2i32(0 <= h) != 0 {
		goto g
	}
	al = c & 15
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[136]))))
	am = ak + i
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if int32(uint32(bC)>>(uint(int32(uint32(an)>>5))%32))&1 == 0 {
		goto g
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(am+1))))
	ao = (bD ^ -128) & 255
	if 63 < uint32(ao) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = an<<6&4032 | al<<12 | ao
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	aq = ap + 2
	*(*int32)(unsafe.Add(a, uint32(o))) = aq
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j < 192 {
		t = j
		goto e
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>5))+uint32(_consts[132]))))
	if ar == 0 {
		t = j
		goto e
	}
	bE = *(*int32)(unsafe.Add(a, uint32(ar<<2)+uint32(_consts[133])))
	if int32(uint32(bE)>>(uint(j)%32))&1 == 0 {
		t = j
		goto e
	}
	if j&2096897 != 3841 {
		goto aa
	}
ab:
	aj = ap - 1
	goto j
aa:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	if aq == bF {
		t = j
		goto e
	}
	as = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(v+J))))
	if uint32(k) < 204 {
		N = as
		goto p
	}
	if k != 234 {
		goto ac
	}
ad:
	p = 65533
	w = J + 1
	K = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	if w == K {
		e = p
		goto d
	}
	if 224 <= uint32(k) {
		goto ae
	}
	aC = w
	x = k & 31
af:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(aC+v))))
	aD = bJ ^ -128
	if 63 < uint32(aD&255) {
		e = p
		goto d
	}
	if 1023 < uint32(x) {
		goto ag
	}
	if uint32(x) < 12 {
		goto ah
	}
	e = aD&255 | x<<6
d:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e)>>5))+uint32(_consts[134]))))
	if aE == 0 {
		goto ai
	}
	bK = *(*int32)(unsafe.Add(a, uint32(aE<<2)+uint32(_consts[135])))
	N = int32(uint32(bK)>>(uint(e)%32)) & 1
p:
	O = N
q:
	if O == 0 {
		t = j
		goto e
	}
	goto ab
ac:
	if uint32((k+28)&255) < 10 {
		N = as
		goto p
	}
	goto ad
ae:
	if uint32(k) <= 239 {
		goto aj
	}
	if 244 < uint32(k) {
		e = p
		goto d
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(w+v))))
	bH = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(av)>>4))+uint32(_consts[137]))))
	aw = k - 240
	if int32(uint32(bH)>>(uint(aw)%32))&1 == 0 {
		e = p
		goto d
	}
	L = J + 2
	if L == K {
		e = p
		goto d
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(L+v))))
	ax = bI ^ -128
	if 63 < uint32(ax&255) {
		e = p
		goto d
	}
	ay = ax
	az = L
	aA = av&63 | aw<<6
ak:
	aB = az + 1
	if aB == K {
		e = p
		goto d
	}
	aC = aB
	x = ay&255 | aA<<6
	goto af
aj:
	at = k & 15
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(at)+uint32(_consts[136]))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(w+v))))
	if int32(uint32(bG)>>(uint(int32(uint32(au)>>5))%32))&1 == 0 {
		e = p
		goto d
	}
	ay = au & 63
	az = w
	aA = at
	goto ak
ag:
	e = int32(uint32(x)>>4) + 55232
	goto d
ah:
	O = 0
	goto q
ai:
	O = 0
	goto q
I:
	if uint32((l+28)&255) < 10 {
		U = aM
		goto l
	}
	goto J
K:
	if uint32(l) <= 239 {
		goto al
	}
	if 244 < uint32(l) {
		f = q
		goto b
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(A+z))))
	bS = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(aP)>>4))+uint32(_consts[137]))))
	aQ = l - 240
	if int32(uint32(bS)>>(uint(aQ)%32))&1 == 0 {
		f = q
		goto b
	}
	T = R + 2
	if T == S {
		f = q
		goto b
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(T+z))))
	aR = bT ^ -128
	if 63 < uint32(aR&255) {
		f = q
		goto b
	}
	aS = aR
	aT = T
	aU = aP&63 | aQ<<6
am:
	aV = aT + 1
	if aV == S {
		f = q
		goto b
	}
	aW = aV
	B = aS&255 | aU<<6
	goto L
al:
	aN = l & 15
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+uint32(_consts[136]))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(A+z))))
	if int32(uint32(bR)>>(uint(int32(uint32(aO)>>5))%32))&1 == 0 {
		f = q
		goto b
	}
	aS = aO & 63
	aT = A
	aU = aN
	goto am
M:
	f = int32(uint32(B)>>4) + 55232
	goto b
N:
	V = 0
	goto m
O:
	V = 0
	goto m
k:
	*(*int32)(unsafe.Add(a, uint32(o))) = aa
	r = Z
	goto R
an:
	Z = 65533
	aa = d
	goto k
a:
	goto an
P:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(i+b))))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aZ)>>4))+uint32(_consts[138]))))
	a0 = c & 7
	if int32(uint32(bW)>>(uint(a0)%32))&1 == 0 {
		d = b
		goto a
	}
	W = b + 1
	if h == W {
		goto ao
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(i+W))))
	a1 = bX ^ 128
	if 63 < uint32(a1) {
		d = W
		goto a
	}
	X = b + 2
	if h == X {
		d = h
		goto a
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(X+i))))
	a2 = (bY ^ -128) & 255
	if 63 < uint32(a2) {
		d = X
		goto a
	}
	Z = a1<<6 | a2 | (aZ<<12&258048 | a0<<18)
	aa = b + 3
	goto k
ao:
	d = h
	goto a
Q:
	a3 = c & 15
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(i+b))))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+uint32(_consts[136]))))
	if int32(uint32(bZ)>>(uint(int32(uint32(a4)>>5))%32))&1 == 0 {
		d = b
		goto a
	}
	Y = b + 1
	if Y == h {
		d = h
		goto a
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(Y+i))))
	a5 = (b0 ^ -128) & 255
	if 63 < uint32(a5) {
		d = Y
		goto a
	}
	Z = a4<<6&4032 | a3<<12 | a5
	aa = b + 2
	goto k
S:
	return -195323
h:
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(F)+32))
	if cb <= r {
		goto ap
	}
	bo = *(*int32)(unsafe.Add(a, uint32(F)))
	bp = 1
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(bo+r>>11<<(uint(bp)%32))+uint32(_consts[139]))))
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(bo+int32(uint32(r)>>4)&126+cd<<(uint(bp)%32)))))
	bq = r&31 + ce<<2
aq:
	cf = *(*int32)(unsafe.Add(a, uint32(ca+bq<<2)))
	return cf
T:
	if uint32((n+28)&255) < 10 {
		ae = bb
		goto n
	}
	goto U
V:
	if uint32(n) <= 239 {
		goto ar
	}
	if 244 < uint32(n) {
		g = s
		goto c
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(D+C))))
	b5 = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(be)>>4))+uint32(_consts[137]))))
	bf = n - 240
	if int32(uint32(b5)>>(uint(bf)%32))&1 == 0 {
		g = s
		goto c
	}
	ad = ab + 2
	if ad == ac {
		g = s
		goto c
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(ad+C))))
	bg = b6 ^ -128
	if 63 < uint32(bg&255) {
		g = s
		goto c
	}
	bh = bg
	bi = ad
	bj = be&63 | bf<<6
as:
	bk = bi + 1
	if bk == ac {
		g = s
		goto c
	}
	bl = bk
	E = bh&255 | bj<<6
	goto W
ar:
	bc = n & 15
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+uint32(_consts[136]))))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(D+C))))
	if int32(uint32(b4)>>(uint(int32(uint32(bd)>>5))%32))&1 == 0 {
		g = s
		goto c
	}
	bh = bd & 63
	bi = D
	bj = bc
	goto as
X:
	g = int32(uint32(E)>>4) + 55232
	goto c
Y:
	af = 0
	goto o
Z:
	af = 0
	goto o
ap:
	cc = *(*int32)(unsafe.Add(a, uint32(F)+36))
	bq = cc
	goto aq
B:
	ah = cj
	goto C
D:
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	if ag&2 != 0 {
		goto at
	}
	br = ck
au:
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(G<<1+br))))
	ai = cl
	goto E
at:
	br = l0 + 410
	goto au
z:
	bu = 2
	goto A
y:
	return 0
}
func Fn26240(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var az, c, T, aA, B, d, C, U, V, v, W, b, f, q, X, D int32
	var Y, r, Z, aB, E, w, n, aa, ab, aC, ac, aD, ad, aE, aF, aG int32
	var ae, aH, af, F, ag, aI, G, ah, H, aJ, ai, aj, I, o, aK, J int32
	var ak, s, aL, x, aM, K, al, aN, aO, L, am, aP, aQ, N, an, aR int32
	var O, P, e, h, ao, t, p, ap, aq, ar, as, at, y, z, aS, au int32
	var Q, av, aT, aU, u, R, S, aw, A, aV, ax, aW, ay, aX, aY, g int32
	var i, j, k, l int32
	az = m.G0
	c = az - 32
	m.G0 = c
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	U = 28
	V = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if uint32(U) <= uint32(V) {
		goto h
	}
	v = V
i:
	if v != 0 {
		goto j
	}
k:
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(v)
	W = *(*int32)(unsafe.Add(a, uint32(B)+80))
	if uint32(d) <= uint32(C) {
		j = C
		k = T
		l = W
		goto a
	}
	b = C
	f = T
	q = W
l:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(f) < uint32(X) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	j = b
	k = f
	l = q
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+80)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	m.G0 = c + 32
	return
h:
	v = U
	goto i
j:
	base.MemoryCopy(m, c+4, l0, v)
	goto k
n:
	j = g
	k = i
	l = h
	goto a
d:
	if h == 0 {
		goto o
	}
	if uint32(d) <= uint32(e) {
		g = e
		i = f
		goto b
	}
	y = d - e
	if y < 2 {
		Q = y
		goto e
	}
	z = 1
p:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(z+e))))
	if aS == 27 {
		goto q
	}
	au = z + 1
	if y != au {
		z = au
		goto p
	}
	Q = y
e:
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(av)+24))
	aU = *(*int32)(unsafe.Add(a, uint32(B+h<<2)))
	*(*int32)(unsafe.Add(a, uint32(av)+24)) = aU
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Q + e
	Fn26352(m, c+4, l1)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = aT
	R = *(*int32)(unsafe.Add(a, uint32(c)+20))
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aw <= 0 {
		g = S
		i = R
		goto b
	}
	if aw != 15 {
		j = S
		k = R
		l = h
		goto a
	}
	A = int32(*(*int8)(unsafe.Add(a, uint32(u)+65)))
	if 0 < A {
		goto r
	}
	ay = A
s:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(aX)+65)) = uint8(ay)
	aY = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+65)) = uint8(aY)
	j = S
	k = R
	l = h
	goto a
m:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Y = D + 37
	r = int32(*(*int8)(unsafe.Add(a, uint32(D)+36)))
	if 0 < r {
		goto t
	}
	Z = b
u:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if aB != 27 {
		e = b
		h = q
		goto d
	}
	E = 24283713
	w = 0
v:
	n = 0
	aa = 27
w:
	ab = aa & 255
	if n < r {
		goto x
	}
	ac = n + (b - r)
	if uint32(d) <= uint32(ac) {
		goto y
	}
	aD = int32(*(*int8)(unsafe.Add(a, uint32(ac))))
	if aD != ab {
		goto c
	}
z:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(n+E))))
	if ad != 0 {
		n = n + 1
		aa = ad
		goto w
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aE == 11 {
		goto f
	}
	aF = Fn28022(m, w*5+24283712)
	a = m.M
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(D)+36)) = uint8(aG)
	e = b + (aF - r)
	h = w
	goto d
t:
	Z = Y
	goto u
f:
	if uint32(d) <= uint32(b) {
		goto A
	}
	af = (d - b) & 3
	if af == 0 {
		goto B
	}
	F = b
	ag = af
C:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ah = int32(*(*int8)(unsafe.Add(a, uint32(G)+36)))
	H = 1
	aJ = ah + H
	*(*uint8)(unsafe.Add(a, uint32(G)+36)) = uint8(aJ)
	*(*uint8)(unsafe.Add(a, uint32(G+ah+37))) = uint8(aI)
	ai = F + H
	aj = ag - H
	if aj != 0 {
		F = ai
		ag = aj
		goto C
	}
	I = ai
D:
	if 4294967292 < uint32(b-d) {
		P = I
		goto g
	}
	o = I
E:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ak = int32(*(*int8)(unsafe.Add(a, uint32(J)+36)))
	s = 1
	aL = ak + s
	*(*uint8)(unsafe.Add(a, uint32(J)+36)) = uint8(aL)
	x = 37
	*(*uint8)(unsafe.Add(a, uint32(J+ak+x))) = uint8(aK)
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(o+s))))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	al = int32(*(*int8)(unsafe.Add(a, uint32(K)+36)))
	aN = al + s
	*(*uint8)(unsafe.Add(a, uint32(K)+36)) = uint8(aN)
	*(*uint8)(unsafe.Add(a, uint32(K+al+x))) = uint8(aM)
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(o+2))))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	am = int32(*(*int8)(unsafe.Add(a, uint32(L)+36)))
	aP = am + s
	*(*uint8)(unsafe.Add(a, uint32(L)+36)) = uint8(aP)
	*(*uint8)(unsafe.Add(a, uint32(L+am+x))) = uint8(aO)
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(o+3))))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	an = int32(*(*int8)(unsafe.Add(a, uint32(N)+36)))
	aR = an + s
	*(*uint8)(unsafe.Add(a, uint32(N)+36)) = uint8(aR)
	*(*uint8)(unsafe.Add(a, uint32(N+an+x))) = uint8(aQ)
	O = o + 4
	if O != d {
		o = O
		goto E
	}
	P = O
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	j = P
	k = f
	l = q
	goto a
F:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aH == 11 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	j = b + base.B2i32(r == 0)
	k = f
	l = q
	goto a
c:
	ae = w + 1
	if ae != 20 {
		E = E + 5
		w = ae
		goto v
	}
	goto F
x:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(n+Y))))
	if aC != ab {
		goto c
	}
	goto z
y:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 11
	goto c
A:
	P = b
	goto g
B:
	I = b
	goto D
b:
	if uint32(g) < uint32(d) {
		b = g
		f = i
		q = h
		goto l
	}
	goto n
G:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	g = t
	i = p
	goto b
o:
	if uint32(d) <= uint32(e) {
		g = e
		i = f
		goto b
	}
	ao = d - e
	t = e
	p = f
H:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if ap == 27 {
		g = t
		i = p
		goto b
	}
	if uint32(X) <= uint32(p) {
		goto G
	}
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(ap)
	aq = p + 2
	ar = 1
	as = t + ar
	at = ao - ar
	if at != 0 {
		ao = at
		t = as
		p = aq
		goto H
	}
	g = as
	i = aq
	goto b
q:
	Q = z
	goto e
r:
	if A != 0 {
		goto I
	}
J:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(u)+65)))
	ay = aW
	goto s
I:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ax = 116
	base.MemoryCopy(m, aV+ax, u+ax, A)
	goto J
}
func Fn27495(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Z, b, k, q, l, D, r, aa, E, ab, F, ac, ad, G, H, I int32
	var s, n, ae, J, t, K, u, af, L, ag, v, N, O, ah, P, ai int32
	var Q, R, aj, S, T, e, U, V, ak, al, w, i, c, f, d, o int32
	var x, W, am, y, g, j, z, A, X, p, B, Y, an, C int32
	var h, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC int64
	Z = m.G0
	b = Z - 480
	m.G0 = b
	k = l1
	q = -64
	for {
		l = b + 288 + q
		D = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
		r = 4
		aa = int32(uint32(D) >> (uint(r) % 32))
		*(*uint8)(unsafe.Add(a, uint32(l+65))) = uint8(aa)
		E = 15
		ab = D & E
		*(*uint8)(unsafe.Add(a, uint32(l - -64))) = uint8(ab)
		F = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
		ac = int32(uint32(F) >> (uint(r) % 32))
		*(*uint8)(unsafe.Add(a, uint32(l+67))) = uint8(ac)
		ad = F & E
		*(*uint8)(unsafe.Add(a, uint32(l+66))) = uint8(ad)
		G = q + r
		if G != 0 {
			k = k + 2
			q = G
			continue
		}
		break
		break
	}
	H = 0
	I = H
	s = H
	for {
		n = b + 288 + s
		ae = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
		J = ae + I
		t = 8
		K = J + t
		u = 240
		af = J - K&u
		*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(af)
		L = n + 1
		ag = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
		v = 4
		N = ag + base.I32_extend8_s(K)>>(uint(v)%32)
		O = N + t
		ah = N - O&u
		*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(ah)
		P = n + 2
		ai = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
		Q = ai + base.I32_extend8_s(O)>>(uint(v)%32)
		R = Q + t
		aj = Q - R&u
		*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(aj)
		S = base.I32_extend8_s(R) >> (uint(v) % 32)
		T = s + 3
		if T != 63 {
			I = S
			s = T
			continue
		}
		break
		break
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(l0+44))) = h
	e = l0 + 40
	U = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	*(*int64)(unsafe.Add(a, uint32(l0+52))) = h
	*(*int64)(unsafe.Add(a, uint32(l0+60))) = h
	*(*int64)(unsafe.Add(a, uint32(l0+68))) = h
	V = 76
	*(*int64)(unsafe.Add(a, uint32(l0+V))) = 4294967296
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+351)))
	al = ak + S
	*(*uint8)(unsafe.Add(a, uint32(b)+351)) = uint8(al)
	base.MemoryFill(m, l0+84, int32(0), V)
	w = l0 + 120
	i = l0 + 80
	c = b + 208
	f = b + 168
	d = b + 248
	o = U
	x = 0
	for {
		W = b + 8
		am = int32(*(*int8)(unsafe.Add(a, uint32(b+288+o))))
		Fn27496(m, W, x, am)
		a = m.M
		y = b + 128
		Fn27492(m, y, l0, W)
		a = m.M
		Fn27483(m, l0, y, d)
		a = m.M
		Fn27483(m, e, f, c)
		a = m.M
		Fn27483(m, i, c, d)
		a = m.M
		Fn27483(m, w, y, f)
		a = m.M
		if uint32(o) < 62 {
			o = o + 2
			x = x + 1
			continue
		}
		break
		break
	}
	ao = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = as
	at = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = at
	au = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = au
	av = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aC
	g = b + 128
	j = b + 360
	Fn27491(m, g, j)
	a = m.M
	Fn27483(m, j, g, d)
	a = m.M
	z = b + 400
	Fn27483(m, z, f, c)
	a = m.M
	A = b + 440
	Fn27483(m, A, c, d)
	a = m.M
	Fn27491(m, g, j)
	a = m.M
	Fn27483(m, j, g, d)
	a = m.M
	Fn27483(m, z, f, c)
	a = m.M
	Fn27483(m, A, c, d)
	a = m.M
	Fn27491(m, g, j)
	a = m.M
	Fn27483(m, j, g, d)
	a = m.M
	Fn27483(m, z, f, c)
	a = m.M
	Fn27483(m, A, c, d)
	a = m.M
	Fn27491(m, g, j)
	a = m.M
	Fn27483(m, l0, g, d)
	a = m.M
	Fn27483(m, e, f, c)
	a = m.M
	Fn27483(m, i, c, d)
	a = m.M
	Fn27483(m, w, g, f)
	a = m.M
	X = 0
	p = X
	B = X
	for {
		Y = b + 8
		an = int32(*(*int8)(unsafe.Add(a, uint32(b+288+p))))
		Fn27496(m, Y, B, an)
		a = m.M
		C = b + 128
		Fn27492(m, C, l0, Y)
		a = m.M
		Fn27483(m, l0, C, d)
		a = m.M
		Fn27483(m, e, f, c)
		a = m.M
		Fn27483(m, i, c, d)
		a = m.M
		Fn27483(m, w, C, f)
		a = m.M
		if uint32(p) < 62 {
			p = p + 2
			B = B + 1
			continue
		}
		break
		break
	}
	m.G0 = b + 480
	return
}
func Fn27547(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var e, aF, ac, u, ad, D, E, aG, ae, v, af, F, aH, ag, G, ah int32
	var H, aI, w, I, J, K, ai, aj, q, aJ, r, ak, f, al, aK, x int32
	var L, am, aL, an, N, y, O, ao, aM, ap, P, Q, aq, aN, g, c int32
	var h, aO, s, ar, i, as, aP, z, R, at, aQ, au, S, A, T, av int32
	var aR, aw, U, V, ax, aS, d, j, k, aT, W, t, ay, l, aU, B int32
	var X, az, aV, aA, Y, C, Z, aB, aW, aC, aa, ab, aD, aX, n, o int32
	var p, aE, a int32
	e = 0
	if uint32(l1) <= uint32(l0) {
		a = e
		goto a
	}
	if l0 == 0 {
		a = e
		goto a
	}
	if l1 == 0 {
		a = e
		goto a
	}
	if l2 == 0 {
		a = e
		goto a
	}
	aF = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	ac = aF - 48
	u = ac & 255
	if 9 < uint32(u) {
		a = e
		goto a
	}
	ad = 1
	D = l0 + ad
	E = l1 - l0
	if E == ad {
		J = D
		K = u
		goto e
	}
	aG = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	ae = (aG - 48) & 255
	if 9 < uint32(ae) {
		w = D
		I = u
		goto f
	}
	v = u*10 + ae
	if 255 < uint32(v) {
		a = e
		goto a
	}
	af = 2
	F = l0 + af
	if E == af {
		J = F
		K = v
		goto e
	}
	aH = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	ag = (aH - 48) & 255
	if 9 < uint32(ag) {
		w = F
		I = v
		goto f
	}
	G = v*10 + ag
	if 255 < uint32(G) {
		a = e
		goto a
	}
	ah = 3
	H = l0 + ah
	if E == ah {
		J = H
		K = G
		goto e
	}
	aI = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	if uint32((aI-48)&255) < 10 {
		a = e
		goto a
	}
	w = H
	I = G
f:
	if uint32(ac&255) <= 9 {
		ai = w
		aj = I
		q = w
		goto g
	}
	a = e
a:
	return a
g:
	*(*uint8)(unsafe.Add(b, uint32(l2))) = uint8(aj)
	if uint32(l1) <= uint32(ai) {
		a = e
		goto a
	}
	aJ = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if aJ != 46 {
		a = e
		goto a
	}
	r = q + 1
	ak = l1 - r
	if uint32(ak) <= uint32(l1) {
		goto h
	}
	f = 0
i:
	if uint32(l1) <= uint32(r) {
		goto j
	}
	al = 0
	aK = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	x = (aK - 48) & 255
	if 10 <= uint32(x) {
		g = al
		c = r
		h = al
		goto b
	}
	L = q + 2
	am = 1
	if f == am {
		goto k
	}
	aL = int32(*(*uint8)(unsafe.Add(b, uint32(L))))
	an = (aL - 48) & 255
	if 9 < uint32(an) {
		goto l
	}
	N = 0
	y = x*10 + an
	if 255 < uint32(y) {
		a = N
		goto a
	}
	O = q + 3
	ao = 2
	if f == ao {
		goto m
	}
	aM = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	ap = (aM - 48) & 255
	if 9 < uint32(ap) {
		g = ao
		c = O
		h = y
		goto b
	}
	P = y*10 + ap
	if 255 < uint32(P) {
		a = N
		goto a
	}
	Q = q + 4
	aq = 3
	if f == aq {
		goto n
	}
	aN = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	if uint32((aN-48)&255) < 10 {
		a = N
		goto a
	}
	g = aq
	c = Q
	h = P
b:
	if g == 0 {
		goto o
	}
	*(*uint8)(unsafe.Add(b, uint32(l2+1))) = uint8(h)
	if uint32(l1) <= uint32(c) {
		goto p
	}
	aO = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if aO != 46 {
		a = 0
		goto a
	}
	s = c + 1
	ar = l1 - s
	if uint32(ar) <= uint32(l1) {
		goto q
	}
	i = 0
r:
	if uint32(l1) <= uint32(s) {
		goto s
	}
	as = 0
	aP = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	z = (aP - 48) & 255
	if 10 <= uint32(z) {
		d = s
		j = as
		k = as
		goto c
	}
	R = c + 2
	at = 1
	if i == at {
		goto t
	}
	aQ = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	au = (aQ - 48) & 255
	if 9 < uint32(au) {
		goto u
	}
	S = 0
	A = z*10 + au
	if 255 < uint32(A) {
		a = S
		goto a
	}
	T = c + 3
	av = 2
	if i == av {
		goto v
	}
	aR = int32(*(*uint8)(unsafe.Add(b, uint32(T))))
	aw = (aR - 48) & 255
	if 9 < uint32(aw) {
		d = T
		j = av
		k = A
		goto c
	}
	U = A*10 + aw
	if 255 < uint32(U) {
		a = S
		goto a
	}
	V = c + 4
	ax = 3
	if i == ax {
		goto w
	}
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(V))))
	if uint32((aS-48)&255) < 10 {
		a = S
		goto a
	}
	d = V
	j = ax
	k = U
c:
	if j == 0 {
		goto x
	}
	*(*uint8)(unsafe.Add(b, uint32(l2+2))) = uint8(k)
	if uint32(l1) <= uint32(d) {
		goto y
	}
	aT = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if aT != 46 {
		a = 0
		goto a
	}
	W = 0
	t = d + 1
	ay = l1 - t
	if uint32(ay) <= uint32(l1) {
		goto z
	}
	l = W
A:
	if uint32(l1) <= uint32(t) {
		goto B
	}
	aU = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	B = (aU - 48) & 255
	if 10 <= uint32(B) {
		n = 0
		o = t
		p = W
		goto d
	}
	X = d + 2
	az = 1
	if l == az {
		goto C
	}
	aV = int32(*(*uint8)(unsafe.Add(b, uint32(X))))
	aA = (aV - 48) & 255
	if 9 < uint32(aA) {
		goto D
	}
	Y = 0
	C = B*10 + aA
	if 255 < uint32(C) {
		a = Y
		goto a
	}
	Z = d + 3
	aB = 2
	if l == aB {
		goto E
	}
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(Z))))
	aC = (aW - 48) & 255
	if 9 < uint32(aC) {
		n = aB
		o = Z
		p = C
		goto d
	}
	aa = C*10 + aC
	if 255 < uint32(aa) {
		a = Y
		goto a
	}
	ab = d + 4
	aD = 3
	if l == aD {
		goto F
	}
	aX = int32(*(*uint8)(unsafe.Add(b, uint32(ab))))
	if uint32((aX-48)&255) < 10 {
		a = Y
		goto a
	}
	n = aD
	o = ab
	p = aa
d:
	aE = 0
	if n == aE {
		a = aE
		goto a
	}
	*(*uint8)(unsafe.Add(b, uint32(l2+3))) = uint8(p)
	return base.B2i32(l1 == o)
e:
	ai = J
	aj = K
	q = l1
	goto g
h:
	f = ak
	goto i
j:
	g = f
	c = r
	h = 0
	goto b
k:
	g = f
	c = L
	h = x
	goto b
l:
	g = am
	c = L
	h = x
	goto b
m:
	g = f
	c = O
	h = y
	goto b
n:
	g = f
	c = Q
	h = P
	goto b
o:
	return 0
p:
	return 0
q:
	i = ar
	goto r
s:
	d = s
	j = i
	k = 0
	goto c
t:
	d = R
	j = i
	k = z
	goto c
u:
	d = R
	j = at
	k = z
	goto c
v:
	d = T
	j = i
	k = A
	goto c
w:
	d = V
	j = i
	k = U
	goto c
x:
	return 0
y:
	return 0
z:
	l = ay
	goto A
B:
	n = l
	o = t
	p = W
	goto d
C:
	n = l
	o = X
	p = B
	goto d
D:
	n = az
	o = X
	p = B
	goto d
E:
	n = l
	o = Z
	p = C
	goto d
F:
	n = l
	o = ab
	p = aa
	goto d
}
func Fn27688(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int64 {
	a := m.M
	var d, o, g, e, K, k, f, p, h, L, i, N, O, P, q, Q int64
	var R, S, T, r, U, s, V, l, t, W, b int64
	var X, c, u, Y, Z, aa, ab, v, ac, ad, w, ae, af, ag, ah, ai int32
	var aj, ak, j, al, am, an, x, ao, ap, aq, ar, y, as, at, z, au int32
	var av, aw, ax, ay, az, aA, aB, aC, A, aD, aE, B, aF, aG, C, aH int32
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, a1, a2, a3, D, E, F, a4, a5, a6, a7, a8, a9, ba int32
	var bb, bc, bd, G, be, bf, bg, bh, bi, bj, H, bk, I, n, J, bl int32
	_, _ = aL, aR
	d = 0
	X = m.G0
	c = X - 96
	m.G0 = c
	switch l4 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	case 4:
		goto m
	case 5:
		goto n
	default:
	case 14:
		goto o
	case 19:
		goto p
	}
	W = Fn27710(m, l0, l2, l3, l4)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	b = W
a:
	m.G0 = c + 96
	return b
o:
	*(*int64)(unsafe.Add(a, uint32(c))) = -4294967276
	bk = m.G0
	I = bk - 16
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = c
	n = c
	l = int64(1) << (uint(base.I64_extend_i32_u(int32(19))) % 64)
q:
	J = n + 4
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = J
	t = int64(*(*int32)(unsafe.Add(a, uint32(n))))
	if 0 <= t {
		n = J
		l = l | int64(1)<<(uint(t)%64)
		goto q
	}
	b = l | 63
	goto a
p:
	if uint64(l3) <= 23 {
		goto r
	}
	bd = 2110
	*(*uint16)(unsafe.Add(a, uint32(l2)+18)) = uint16(bd)
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = V | 20
	G = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[140])))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(G)+16)))
	*(*uint8)(unsafe.Add(a, uint32(l2)+11)) = uint8(be)
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	if bf != 0 {
		goto s
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[141])))
	bh = *(*int32)(unsafe.Add(a, uint32(G)+12))
	bi = m.T0[bh].(func(*base.Module, int32) int32)(m, bg)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
	H = bi
t:
	*(*uint16)(unsafe.Add(a, uint32(l2)+16)) = uint16(H)
	b = 24
	goto a
n:
	if l1 == 0 {
		b = d
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[141])))
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[140])))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	m.T0[ba].(func(*base.Module, int32))(m, a8)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn28045(m, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	Fn28045(m, l1)
	a = m.M
	b = d
	goto a
m:
	if 8 <= uint64(l3) {
		goto u
	}
	s = -1
v:
	b = s
	goto a
l:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if a1 == 1 {
		goto w
	}
	a4 = 0
	*(*uint16)(unsafe.Add(a, uint32(l2)+52)) = uint16(a4)
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	r = T & 4294967223
	*(*int64)(unsafe.Add(a, uint32(l2))) = r | 64
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	if a5 != 1 {
		b = d
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = U
	*(*int64)(unsafe.Add(a, uint32(l2))) = r | 68
	b = d
	goto a
k:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[141])))
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[140])))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+24))
	aZ = m.T0[aY].(func(*base.Module, int32) int32)(m, aW)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	b = base.I64_extend_i32_u(aZ) - 1
	goto a
j:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aj != 0 {
		b = -1
		goto a
	}
	g = 0
	if l3 == g {
		b = g
		goto a
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	if ak != 0 {
		b = g
		goto a
	}
	j = l1 + 40
	e = g
x:
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = l3 - e
	al = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[141])))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[140])))
	an = *(*int32)(unsafe.Add(a, uint32(am)+36))
	x = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, al, l2+base.I32_wrap_i64(e), c+32)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	K = *(*int64)(unsafe.Add(a, uint32(c)+32))
	k = K + e
	if x == 2 {
		goto y
	}
	f = k
z:
	switch x - 1 {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	default:
	}
d:
	if uint64(k) < uint64(l3) {
		e = f
		goto x
	}
c:
	if f != 0 {
		goto D
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aV != 0 {
		goto E
	}
	q = 0
F:
	b = q
	goto a
i:
	o = -1
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = o
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+15)) = uint8(u)
	*(*uint16)(unsafe.Add(a, uint32(l1)+12)) = uint16(u)
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = 0
	Y = Fn27723(m, l0, c+32)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if 0 <= Y {
		goto G
	}
H:
	if l0 == 0 {
		goto I
	}
	v = Fn27692(m, l0)
	a = m.M
	if l1 == 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(v)+4))
	w = ad
J:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = w
f:
	b = o
	goto a
K:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[141])))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[140])))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+20))
	ah = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, ae, c+32, c+8)
	a = m.M
	ai = m.ExcPending
	if ai == 0 {
		b = base.I64_extend_i32_u(ah) - 1
		goto a
	}
b:
	return 0
G:
	aa = Fn27706(m, l0, c+8)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	if 0 <= aa {
		goto K
	}
	goto H
I:
	if l1 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 18
	w = 0
	goto J
B:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aT != 0 {
		goto c
	}
	if l1 != 0 {
		goto L
	}
M:
	goto c
y:
	f = e
	goto z
C:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if aD != 0 {
		goto c
	}
	i = Fn27718(m, l0, j, 8192)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	if i < 0 {
		goto N
	}
	if i == 0 {
		goto O
	}
	O = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	if 0 <= O {
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = i
Q:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[141])))
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[140])))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+28))
	aR = m.T0[aQ].(func(*base.Module, int32, int32, int64) int32)(m, aO, j, i)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	goto d
A:
	ap = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+13)) = uint8(ap)
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if aq != 0 {
		goto e
	}
	p = Fn27718(m, l0, j, 1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	if p < 0 {
		goto R
	}
	if p == 0 {
		goto S
	}
T:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+17)))
	if aA != 1 {
		goto e
	}
	if l1 != 0 {
		goto U
	}
V:
	goto c
e:
	h = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	if h < 0 {
		goto W
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	if aB != 1 {
		goto c
	}
	if uint64(k) < uint64(h) {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = h
	aC = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+15)) = uint8(aC)
	A = base.I32_wrap_i64(h)
	if A != 0 {
		goto X
	}
Y:
	L = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	b = L
	goto a
R:
	if l0 == 0 {
		goto Z
	}
	y = Fn27692(m, l0)
	a = m.M
	if l1 == 0 {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = as
	at = *(*int32)(unsafe.Add(a, uint32(y)+4))
	z = at
aa:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = z
g:
	goto c
Z:
	if l1 == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 18
	z = 0
	goto aa
S:
	au = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+12)) = uint8(au)
	av = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[141])))
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[140])))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+32))
	ay = m.T0[ax].(func(*base.Module, int32) int32)(m, av)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	if ay == 0 {
		goto e
	}
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 25
	*(*int32)(unsafe.Add(a, uint32(l1))) = 21
	goto V
W:
	if l1 != 0 {
		goto ab
	}
ac:
	goto c
ab:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = 20
	goto ac
X:
	base.MemoryCopy(m, l2, j, A)
	goto Y
N:
	if l0 == 0 {
		goto ad
	}
	B = Fn27692(m, l0)
	a = m.M
	if l1 == 0 {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(B)+4))
	C = aG
ae:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = C
h:
	goto c
ad:
	if l1 == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 18
	C = 0
	goto ae
O:
	aH = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+12)) = uint8(aH)
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[141])))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[140])))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+32))
	aL = m.T0[aK].(func(*base.Module, int32) int32)(m, aI)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	N = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	if 0 <= N {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = 0
	goto d
P:
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+14)) = uint8(aN)
	goto Q
L:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = 20
	goto M
D:
	aU = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+14)) = uint8(aU)
	P = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = P + f
	b = f
	goto a
E:
	q = -1
	goto F
w:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	if a2 != 1 {
		S = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(l2))) = S & 4294967223
		b = d
		goto a
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	if a3 != 0 {
		goto af
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if 4294967293 < uint32(D) {
		goto ag
	}
	E = D
ah:
	F = E
ai:
	*(*uint16)(unsafe.Add(a, uint32(l2)+52)) = uint16(F)
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(l2)+32)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = R | 72
	b = d
	goto a
af:
	F = 0
	goto ai
ag:
	E = 8
	goto ah
u:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = a7
	s = 8
	goto v
r:
	if l1 != 0 {
		goto aj
	}
ak:
	b = -1
	goto a
aj:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = 18
	goto ak
s:
	H = 0
	goto t
}
func Fn27885(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ba, cC, b, cD, cE, cF, cG, cH, cI, bb, v, bc, w, bd, be, x int32
	var bf, p, an, bg, ao, bh, bi, bj, ap, aq, bk, ar, bl, U, bm, h int32
	var y, V, cJ, cK, bn, c, as, bo, z, bp, A, bq, br, B, bs, q int32
	var at, bt, au, bu, bv, bw, av, aw, bx, ax, by, W, bz, i, C, X int32
	var cL, cM, bA, d, ay, bB, D, bC, E, bD, bE, F, bF, r, az, bG int32
	var aA, bH, bI, bJ, aB, aC, bK, aD, bL, Y, bM, j, G, Z, cN, cO int32
	var bN, e, aE, bO, H, bP, I, bQ, bR, J, bS, s, aF, bT, aG, bU int32
	var bV, bW, aH, aI, bX, aJ, bY, aa, bZ, k, K, ab, cP, cQ, b0, f int32
	var aK, b1, L, b2, N, b3, b4, O, b5, t, aL, b6, aM, b7, b8, b9 int32
	var aN, aO, ca, aP, cb, ac, cc, l, P, ad, cR, cS, cd, g, aQ, ce int32
	var Q, cf, R, cg, ch, S, ci, u, aR, cj, aS, ck, cl, cm, aT, aU int32
	var cn, aV, co, ae, cp, n, aW, af, cT, aX, o, ag, ah, ai, aj, ak int32
	var aY, al, cU, cq, aZ, a0, cr, cV, cs, a1, a2, ct, cW, cu, a3, a4 int32
	var cv, cX, cw, a5, a6, cx, cY, cy, am, a7, cZ, cz, cA, a8, c0, a9 int32
	var cB, T int32
	var c1, c2, c3 int64
	ba = 0
	cC = m.G0
	b = cC - 32
	m.G0 = b
	if 6 < uint32(l0) {
		T = ba
		goto n
	}
	if l0 == 6 {
		goto A
	}
	if l1 != 0 {
		goto B
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(l0<<2)+uint32(_consts[142])))
	a9 = c0
C:
	if a9 != 0 {
		goto D
	}
	cB = 9130494
E:
	T = cB
n:
	m.G0 = b + 32
	return T
g:
	T = 0
	goto n
A:
	if l1 == 0 {
		goto F
	}
	c1 = *(*int64)(unsafe.Add(a, _consts[143]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c1
	c2 = *(*int64)(unsafe.Add(a, _consts[144]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c2
	c3 = *(*int64)(unsafe.Add(a, _consts[145]))
	*(*int64)(unsafe.Add(a, uint32(b))) = c3
	if l1&3 == 0 {
		p = l1
		goto h
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if bb == 0 {
		goto G
	}
	if bb != 59 {
		goto H
	}
	y = l1
o:
	V = y - l1
	if V <= 23 {
		goto I
	}
	c = l1
J:
	as = Fn27884(m, 0, b)
	a = m.M
	if as == -1 {
		goto g
	}
	if c&3 == 0 {
		q = c
		goto i
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bo == 0 {
		goto K
	}
	if bo != 59 {
		goto L
	}
	C = c
p:
	X = C - c
	if X <= 23 {
		goto M
	}
	d = c
N:
	ay = Fn27884(m, 1, b)
	a = m.M
	if ay == -1 {
		goto g
	}
	if d&3 == 0 {
		r = d
		goto j
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bB == 0 {
		goto O
	}
	if bB != 59 {
		goto P
	}
	G = d
q:
	Z = G - d
	if Z <= 23 {
		goto Q
	}
	e = d
R:
	aE = Fn27884(m, 2, b)
	a = m.M
	if aE == -1 {
		goto g
	}
	if e&3 == 0 {
		s = e
		goto k
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bO == 0 {
		goto S
	}
	if bO != 59 {
		goto T
	}
	K = e
r:
	ab = K - e
	if ab <= 23 {
		goto U
	}
	f = e
V:
	aK = Fn27884(m, 3, b)
	a = m.M
	if aK == -1 {
		goto g
	}
	if f&3 == 0 {
		t = f
		goto l
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if b1 == 0 {
		goto W
	}
	if b1 != 59 {
		goto X
	}
	P = f
s:
	ad = P - f
	if ad <= 23 {
		goto Y
	}
	g = f
Z:
	aQ = Fn27884(m, 4, b)
	a = m.M
	if aQ == -1 {
		goto g
	}
	if g&3 == 0 {
		u = g
		goto m
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if ce == 0 {
		goto aa
	}
	if ce != 59 {
		goto ab
	}
	aW = g
t:
	af = aW - g
	if af <= 23 {
		goto ac
	}
ad:
	aX = Fn27884(m, 5, b)
	a = m.M
	if aX == -1 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[146])) = aX
	*(*int32)(unsafe.Add(a, _consts[147])) = aQ
	*(*int32)(unsafe.Add(a, _consts[148])) = aK
	*(*int32)(unsafe.Add(a, _consts[149])) = aE
	*(*int32)(unsafe.Add(a, _consts[150])) = ay
	*(*int32)(unsafe.Add(a, _consts[142])) = as
	o = as
	ag = aX
	ah = ay
	ai = aQ
	aj = aK
	ak = aE
ae:
	if o != 0 {
		goto af
	}
	aY = 9130494
ag:
	al = Fn28022(m, aY)
	a = m.M
	if al != 0 {
		goto ah
	}
ai:
	cU = 59
	*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[151]))) = uint8(cU)
	cq = al + 25712209
	if ah != 0 {
		goto aj
	}
	aZ = 9130494
ak:
	a0 = Fn28022(m, aZ)
	a = m.M
	if a0 != 0 {
		goto al
	}
am:
	cr = cq + a0
	cV = 59
	*(*uint8)(unsafe.Add(a, uint32(cr))) = uint8(cV)
	cs = cr + 1
	if ak != 0 {
		goto an
	}
	a1 = 9130494
ao:
	a2 = Fn28022(m, a1)
	a = m.M
	if a2 != 0 {
		goto ap
	}
aq:
	ct = cs + a2
	cW = 59
	*(*uint8)(unsafe.Add(a, uint32(ct))) = uint8(cW)
	cu = ct + 1
	if aj != 0 {
		goto ar
	}
	a3 = 9130494
as:
	a4 = Fn28022(m, a3)
	a = m.M
	if a4 != 0 {
		goto at
	}
au:
	cv = cu + a4
	cX = 59
	*(*uint8)(unsafe.Add(a, uint32(cv))) = uint8(cX)
	cw = cv + 1
	if ai != 0 {
		goto av
	}
	a5 = 9130494
aw:
	a6 = Fn28022(m, a5)
	a = m.M
	if a6 != 0 {
		goto ax
	}
ay:
	cx = cw + a6
	cY = 59
	*(*uint8)(unsafe.Add(a, uint32(cx))) = uint8(cY)
	cy = cx + 1
	if ag != 0 {
		goto az
	}
	am = 9130494
aA:
	a7 = Fn28022(m, am)
	a = m.M
	if a7 != 0 {
		goto aB
	}
aC:
	cZ = 0
	*(*uint8)(unsafe.Add(a, uint32(cy+a7))) = uint8(cZ)
	if o == ah {
		goto aD
	}
	cz = 1
aE:
	if base.B2i32(o == ak)+cz+base.B2i32(o == aj)+base.B2i32(o == ai)+base.B2i32(o == ag) != 6 {
		goto aF
	}
	cA = am
aG:
	T = cA
	goto n
F:
	cD = *(*int32)(unsafe.Add(a, _consts[146]))
	cE = *(*int32)(unsafe.Add(a, _consts[147]))
	cF = *(*int32)(unsafe.Add(a, _consts[148]))
	cG = *(*int32)(unsafe.Add(a, _consts[149]))
	cH = *(*int32)(unsafe.Add(a, _consts[150]))
	cI = *(*int32)(unsafe.Add(a, _consts[142]))
	o = cI
	ag = cD
	ah = cH
	ai = cE
	aj = cF
	ak = cG
	goto ae
a:
	y = h
	goto o
h:
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	bg = -2139062144
	if (16843008-an|an)&bg != bg {
		ar = p
		goto u
	}
	ao = p
	bh = an
aH:
	bi = bh ^ 993737531
	bj = -2139062144
	if (16843008-bi|bi)&bj != bj {
		ar = ao
		goto u
	}
	ap = ao + 4
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	bk = -2139062144
	if (16843008-aq|aq)&bk == bk {
		ao = ap
		bh = aq
		goto aH
	}
	ar = ap
u:
	bl = ar - 1
aI:
	U = bl + 1
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if bm == 0 {
		h = U
		goto a
	}
	if bm != 59 {
		bl = U
		goto aI
	}
	h = U
	goto a
H:
	v = l1 + 1
	if v&3 == 0 {
		goto aJ
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if bc == 0 {
		h = v
		goto a
	}
	if bc == 59 {
		h = v
		goto a
	}
	w = l1 + 2
	if w&3 == 0 {
		goto aK
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if bd == 0 {
		h = w
		goto a
	}
	if bd == 59 {
		h = w
		goto a
	}
	be = 3
	x = l1 + be
	if x&be == 0 {
		goto aL
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bf == 0 {
		h = x
		goto a
	}
	if bf == 59 {
		h = x
		goto a
	}
	p = l1 + 4
	goto h
G:
	y = l1
	goto o
aJ:
	p = v
	goto h
aK:
	p = w
	goto h
aL:
	p = x
	goto h
I:
	if V != 0 {
		goto aM
	}
aN:
	cJ = 0
	*(*uint8)(unsafe.Add(a, uint32(V+b))) = uint8(cJ)
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if cK != 0 {
		goto aO
	}
	bn = l1
aP:
	c = bn
	goto J
aM:
	base.MemoryCopy(m, b, l1, V)
	goto aN
aO:
	bn = y + 1
	goto aP
b:
	C = i
	goto p
i:
	at = *(*int32)(unsafe.Add(a, uint32(q)))
	bt = -2139062144
	if (16843008-at|at)&bt != bt {
		ax = q
		goto v
	}
	au = q
	bu = at
aQ:
	bv = bu ^ 993737531
	bw = -2139062144
	if (16843008-bv|bv)&bw != bw {
		ax = au
		goto v
	}
	av = au + 4
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	bx = -2139062144
	if (16843008-aw|aw)&bx == bx {
		au = av
		bu = aw
		goto aQ
	}
	ax = av
v:
	by = ax - 1
aR:
	W = by + 1
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if bz == 0 {
		i = W
		goto b
	}
	if bz != 59 {
		by = W
		goto aR
	}
	i = W
	goto b
L:
	z = c + 1
	if z&3 == 0 {
		goto aS
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if bp == 0 {
		i = z
		goto b
	}
	if bp == 59 {
		i = z
		goto b
	}
	A = c + 2
	if A&3 == 0 {
		goto aT
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if bq == 0 {
		i = A
		goto b
	}
	if bq == 59 {
		i = A
		goto b
	}
	br = 3
	B = c + br
	if B&br == 0 {
		goto aU
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if bs == 0 {
		i = B
		goto b
	}
	if bs == 59 {
		i = B
		goto b
	}
	q = c + 4
	goto i
K:
	C = c
	goto p
aS:
	q = z
	goto i
aT:
	q = A
	goto i
aU:
	q = B
	goto i
M:
	if X != 0 {
		goto aV
	}
aW:
	cL = 0
	*(*uint8)(unsafe.Add(a, uint32(b+X))) = uint8(cL)
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if cM != 0 {
		goto aX
	}
	bA = c
aY:
	d = bA
	goto N
aV:
	base.MemoryCopy(m, b, c, X)
	goto aW
aX:
	bA = C + 1
	goto aY
c:
	G = j
	goto q
j:
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	bG = -2139062144
	if (16843008-az|az)&bG != bG {
		aD = r
		goto w
	}
	aA = r
	bH = az
aZ:
	bI = bH ^ 993737531
	bJ = -2139062144
	if (16843008-bI|bI)&bJ != bJ {
		aD = aA
		goto w
	}
	aB = aA + 4
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	bK = -2139062144
	if (16843008-aC|aC)&bK == bK {
		aA = aB
		bH = aC
		goto aZ
	}
	aD = aB
w:
	bL = aD - 1
a0:
	Y = bL + 1
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if bM == 0 {
		j = Y
		goto c
	}
	if bM != 59 {
		bL = Y
		goto a0
	}
	j = Y
	goto c
P:
	D = d + 1
	if D&3 == 0 {
		goto a1
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if bC == 0 {
		j = D
		goto c
	}
	if bC == 59 {
		j = D
		goto c
	}
	E = d + 2
	if E&3 == 0 {
		goto a2
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if bD == 0 {
		j = E
		goto c
	}
	if bD == 59 {
		j = E
		goto c
	}
	bE = 3
	F = d + bE
	if F&bE == 0 {
		goto a3
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if bF == 0 {
		j = F
		goto c
	}
	if bF == 59 {
		j = F
		goto c
	}
	r = d + 4
	goto j
O:
	G = d
	goto q
a1:
	r = D
	goto j
a2:
	r = E
	goto j
a3:
	r = F
	goto j
Q:
	if Z != 0 {
		goto a4
	}
a5:
	cN = 0
	*(*uint8)(unsafe.Add(a, uint32(b+Z))) = uint8(cN)
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if cO != 0 {
		goto a6
	}
	bN = d
a7:
	e = bN
	goto R
a4:
	base.MemoryCopy(m, b, d, Z)
	goto a5
a6:
	bN = G + 1
	goto a7
d:
	K = k
	goto r
k:
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	bT = -2139062144
	if (16843008-aF|aF)&bT != bT {
		aJ = s
		goto x
	}
	aG = s
	bU = aF
a8:
	bV = bU ^ 993737531
	bW = -2139062144
	if (16843008-bV|bV)&bW != bW {
		aJ = aG
		goto x
	}
	aH = aG + 4
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	bX = -2139062144
	if (16843008-aI|aI)&bX == bX {
		aG = aH
		bU = aI
		goto a8
	}
	aJ = aH
x:
	bY = aJ - 1
a9:
	aa = bY + 1
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if bZ == 0 {
		k = aa
		goto d
	}
	if bZ != 59 {
		bY = aa
		goto a9
	}
	k = aa
	goto d
T:
	H = e + 1
	if H&3 == 0 {
		goto ba
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if bP == 0 {
		k = H
		goto d
	}
	if bP == 59 {
		k = H
		goto d
	}
	I = e + 2
	if I&3 == 0 {
		goto bb
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if bQ == 0 {
		k = I
		goto d
	}
	if bQ == 59 {
		k = I
		goto d
	}
	bR = 3
	J = e + bR
	if J&bR == 0 {
		goto bc
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if bS == 0 {
		k = J
		goto d
	}
	if bS == 59 {
		k = J
		goto d
	}
	s = e + 4
	goto k
S:
	K = e
	goto r
ba:
	s = H
	goto k
bb:
	s = I
	goto k
bc:
	s = J
	goto k
U:
	if ab != 0 {
		goto bd
	}
be:
	cP = 0
	*(*uint8)(unsafe.Add(a, uint32(b+ab))) = uint8(cP)
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if cQ != 0 {
		goto bf
	}
	b0 = e
bg:
	f = b0
	goto V
bd:
	base.MemoryCopy(m, b, e, ab)
	goto be
bf:
	b0 = K + 1
	goto bg
e:
	P = l
	goto s
l:
	aL = *(*int32)(unsafe.Add(a, uint32(t)))
	b6 = -2139062144
	if (16843008-aL|aL)&b6 != b6 {
		aP = t
		goto y
	}
	aM = t
	b7 = aL
bh:
	b8 = b7 ^ 993737531
	b9 = -2139062144
	if (16843008-b8|b8)&b9 != b9 {
		aP = aM
		goto y
	}
	aN = aM + 4
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	ca = -2139062144
	if (16843008-aO|aO)&ca == ca {
		aM = aN
		b7 = aO
		goto bh
	}
	aP = aN
y:
	cb = aP - 1
bi:
	ac = cb + 1
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if cc == 0 {
		l = ac
		goto e
	}
	if cc != 59 {
		cb = ac
		goto bi
	}
	l = ac
	goto e
X:
	L = f + 1
	if L&3 == 0 {
		goto bj
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if b2 == 0 {
		l = L
		goto e
	}
	if b2 == 59 {
		l = L
		goto e
	}
	N = f + 2
	if N&3 == 0 {
		goto bk
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if b3 == 0 {
		l = N
		goto e
	}
	if b3 == 59 {
		l = N
		goto e
	}
	b4 = 3
	O = f + b4
	if O&b4 == 0 {
		goto bl
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if b5 == 0 {
		l = O
		goto e
	}
	if b5 == 59 {
		l = O
		goto e
	}
	t = f + 4
	goto l
W:
	P = f
	goto s
bj:
	t = L
	goto l
bk:
	t = N
	goto l
bl:
	t = O
	goto l
Y:
	if ad != 0 {
		goto bm
	}
bn:
	cR = 0
	*(*uint8)(unsafe.Add(a, uint32(b+ad))) = uint8(cR)
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if cS != 0 {
		goto bo
	}
	cd = f
bp:
	g = cd
	goto Z
bm:
	base.MemoryCopy(m, b, f, ad)
	goto bn
bo:
	cd = P + 1
	goto bp
f:
	aW = n
	goto t
m:
	aR = *(*int32)(unsafe.Add(a, uint32(u)))
	cj = -2139062144
	if (16843008-aR|aR)&cj != cj {
		aV = u
		goto z
	}
	aS = u
	ck = aR
bq:
	cl = ck ^ 993737531
	cm = -2139062144
	if (16843008-cl|cl)&cm != cm {
		aV = aS
		goto z
	}
	aT = aS + 4
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	cn = -2139062144
	if (16843008-aU|aU)&cn == cn {
		aS = aT
		ck = aU
		goto bq
	}
	aV = aT
z:
	co = aV - 1
br:
	ae = co + 1
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if cp == 0 {
		n = ae
		goto f
	}
	if cp != 59 {
		co = ae
		goto br
	}
	n = ae
	goto f
ab:
	Q = g + 1
	if Q&3 == 0 {
		goto bs
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if cf == 0 {
		n = Q
		goto f
	}
	if cf == 59 {
		n = Q
		goto f
	}
	R = g + 2
	if R&3 == 0 {
		goto bt
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if cg == 0 {
		n = R
		goto f
	}
	if cg == 59 {
		n = R
		goto f
	}
	ch = 3
	S = g + ch
	if S&ch == 0 {
		goto bu
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if ci == 0 {
		n = S
		goto f
	}
	if ci == 59 {
		n = S
		goto f
	}
	u = g + 4
	goto m
aa:
	aW = g
	goto t
bs:
	u = Q
	goto m
bt:
	u = R
	goto m
bu:
	u = S
	goto m
ac:
	if af != 0 {
		goto bv
	}
bw:
	cT = 0
	*(*uint8)(unsafe.Add(a, uint32(af+b))) = uint8(cT)
	goto ad
bv:
	base.MemoryCopy(m, b, g, af)
	goto bw
af:
	aY = o + 8
	goto ag
ah:
	base.MemoryCopy(m, int32(25712208), aY, al)
	goto ai
aj:
	aZ = ah + 8
	goto ak
al:
	base.MemoryCopy(m, cq, aZ, a0)
	goto am
an:
	a1 = ak + 8
	goto ao
ap:
	base.MemoryCopy(m, cs, a1, a2)
	goto aq
ar:
	a3 = aj + 8
	goto as
at:
	base.MemoryCopy(m, cu, a3, a4)
	goto au
av:
	a5 = ai + 8
	goto aw
ax:
	base.MemoryCopy(m, cw, a5, a6)
	goto ay
az:
	am = ag + 8
	goto aA
aB:
	base.MemoryCopy(m, cy, am, a7)
	goto aC
aD:
	cz = 2
	goto aE
aF:
	cA = 25712208
	goto aG
B:
	a8 = Fn27884(m, l0, l1)
	a = m.M
	if a8 == -1 {
		T = ba
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0<<2)+uint32(_consts[142]))) = a8
	a9 = a8
	goto C
D:
	cB = a9 + 8
	goto E
}
