//go:build !arm64 && !amd64

package p106

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p105"
	"unsafe"
)

func Fn501(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, ao, b, A, j, ap, r, aq, ar, B, C, as, s, t, at, au int32
	var av, D, E, aw, u, ax, k, F, G, ay, az, aA, aB, v, aC, aD int32
	var H, aE, aF, w, aG, aH, I, aI, aJ, J, K, L, aK, aL, aM, aN int32
	var aO, h, aP, N, aQ, O, i, aR, aS, P, aT, aU, l, aV, Q, R int32
	var aW, S, T, aX, d, U, aY, n, aZ, a0, V, a1, a2, a3, a4, a5 int32
	var a6, a7, a8, a9, ba, bb, bc, W, X, bd, Y, Z, be, e, aa, bf int32
	var o, bg, bh, ab, bi, ac, p, bj, ad, bk, ae, af, bl, f, ag, bm int32
	var q, bn, bo, ah, bp, c, bq, br, bs, ai, aj, x, y, z, ak, al int32
	var am, an, bt int32
	g = 0
	ao = m.G0
	b = ao - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	A = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -2
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(j-7) <= 4294967291 {
		goto j
	}
	r = l0 + 48
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aq == 6 {
		goto k
	}
	B = 1
	C = Fn9547(m, r, B)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if C == 0 {
		ai = r
		aj = B
		goto e
	}
	s = C
l:
	t = l0 - -64
	at = *(*int32)(unsafe.Add(a, uint32(s)+12))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if au == 6 {
		goto m
	}
	D = 2
	E = Fn9547(m, t, D)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if E == 0 {
		ai = t
		aj = D
		goto e
	}
	u = E
n:
	ax = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if j == 3 {
		goto c
	}
	k = l0 + 96
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if F != 6 {
		goto o
	}
	aB = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aB
f:
	if uint32(j) < 5 {
		goto c
	}
	v = l0 + 112
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if aC == 4 {
		goto p
	}
	H = 5
	aE = Fn9553(m, v, b+20, H)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		J = v
		K = H
		goto q
	}
r:
	if j != 6 {
		goto c
	}
	w = l0 + 128
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if aG == 4 {
		goto s
	}
	I = 6
	aI = Fn9553(m, w, b+16, I)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI != 0 {
		goto c
	}
	J = w
	K = I
q:
	x = J
	y = K
	z = 0
g:
	ak = x
	al = y
	am = z
	an = 9
t:
	Fn9530(m, an, al, 0, am, ak)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
d:
	m.G0 = b + 32
	return
j:
	Fn9529(m, 3, 6)
	a = m.M
	ap = m.ExcPending
	if ap == 0 {
		ak = g
		al = g
		am = g
		an = A
		goto t
	}
a:
	return
e:
	x = ai
	y = aj
	z = 4
	goto g
k:
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	s = ar
	goto l
m:
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	u = av
	goto n
c:
	L = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if L != 0 {
		goto u
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aN = Fn545(m, aM)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	h = aN
v:
	if h != 0 {
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aP == 0 {
		goto h
	}
	N = 0
	Fn8929(m, N, 2, 8696781, N)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
o:
	G = 4
	if F == G {
		goto w
	}
	az = Fn9560(m, k, b+28, b+24, 4)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az != 0 {
		goto f
	}
	x = k
	y = G
	z = 28
	goto g
w:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	ay = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ay
	goto f
p:
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aD
	goto r
s:
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aH
	goto c
h:
	O = 0
	i = Fn531(m, l0+80, 1, O, O, 3)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if i == 0 {
		goto x
	}
	l = Fn15082(m)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if l == 0 {
		goto y
	}
	a2 = Fn15546(m, l, b+12, h, i)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 == 0 {
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a6 = Fn499(m, a4, i, a5)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 == -1 {
		goto i
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bb = Fn500(m, a8, i, a9, ba)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb != -1 {
		goto z
	}
i:
	W = -1
	X = Fn15016(m)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if X == 0 {
		c = W
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	if Y == 0 {
		goto A
	}
	e = Y
B:
	aa = X
C:
	bf = *(*int32)(unsafe.Add(a, uint32(e)+64))
	o = base.I32_rem_s(bf+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = o
	bg = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if bg == o {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(e+o<<2))) = aa
	ab = Fn15016(m)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if ab != 0 {
		aa = ab
		goto C
	}
	c = W
b:
	Fn15083(m, l)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	Fn546(m, h)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	Fn15665(m, i)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	goto d
u:
	aK = Fn544(m, L+16)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	h = aK
	goto v
x:
	aS = *(*int32)(unsafe.Add(a, _consts[1]))
	if aS == 0 {
		goto F
	}
G:
	Fn546(m, h)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
F:
	P = 0
	Fn8929(m, P, 2, 8410378, P)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto G
y:
	Q = -1
	R = Fn15016(m)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if R == 0 {
		c = Q
		goto b
	}
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	if S == 0 {
		goto H
	}
	d = S
I:
	U = R
J:
	aY = *(*int32)(unsafe.Add(a, uint32(d)+64))
	n = base.I32_rem_s(aY+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = n
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if aZ == n {
		goto K
	}
L:
	*(*int32)(unsafe.Add(a, uint32(d+n<<2))) = U
	V = Fn15016(m)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if V != 0 {
		U = V
		goto J
	}
	c = Q
	goto b
H:
	T = Fn9519(m, 1, 72)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = T
	d = T
	goto I
K:
	a0 = base.I32_rem_s(base.I32_extend8_s(n+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = a0
	goto L
z:
	ac = 16
	p = Fn15552(m, l, u+ac, ax, s+ac, at)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if 0 <= p {
		c = p
		goto b
	}
	ad = Fn15016(m)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if ad == 0 {
		c = p
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	if ae == 0 {
		goto M
	}
	f = ae
N:
	ag = ad
O:
	bm = *(*int32)(unsafe.Add(a, uint32(f)+64))
	q = base.I32_rem_s(bm+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = q
	bn = *(*int32)(unsafe.Add(a, uint32(f)+68))
	if bn == q {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(f+q<<2))) = ag
	ah = Fn15016(m)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if ah != 0 {
		ag = ah
		goto O
	}
	c = p
	goto b
A:
	Z = Fn9519(m, 1, 72)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = Z
	e = Z
	goto B
D:
	bh = base.I32_rem_s(base.I32_extend8_s(o+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = bh
	goto E
M:
	af = Fn9519(m, 1, 72)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = af
	f = af
	goto N
P:
	bo = base.I32_rem_s(base.I32_extend8_s(q+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = bo
	goto Q
}
func Fn869(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, bH, b, af, ag, bI, h, ah, K, l, u, bJ, ai, bK, L, N int32
	var aj, ak, al, v, am, w, an, bL, bM, ao, ap, aq, bN, ar, bO, bP int32
	var bQ, bR, as, at, bS, au, av, bT, bU, bV, aw, c, bW, bX, i, ax int32
	var O, ay, az, bY, aA, bZ, b0, x, aB, P, b1, b2, aC, b3, b4, aD int32
	var b5, b6, b7, b8, b9, Q, ca, R, aE, cb, aF, aG, cc, cd, aH, aI int32
	var S, ce, cf, cg, aJ, ch, ci, cj, y, T, ck, cl, aK, cm, z, aL int32
	var cn, A, U, co, cp, aM, cq, B, aN, cr, cs, ct, j, cu, cv, n int32
	var cw, V, cx, aO, C, W, cy, aP, cz, cA, aQ, D, aR, cB, o, p int32
	var aS, cC, X, aT, aU, cD, aV, cE, aW, aX, aY, E, aZ, F, a0, a1 int32
	var a2, a3, a4, a5, d, e, a6, a7, a8, a9, ba, bb, bc, bd, cF, k int32
	var cG, cH, q, cI, Y, cJ, be, G, Z, cK, bf, cL, cM, bg, H, bh int32
	var cN, r, s, bi, cO, aa, bj, bk, cP, bl, cQ, bm, bn, bo, I, bp int32
	var J, bq, br, bs, bt, bu, bv, f, g, bw, bx, by, bz, bA, bB, bC int32
	var bD, bE, cR, cS, ab, ac, ad, ae, cT int32
	var bF, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, bG, c4, c5, c6, c7 int64
	var c8, c9, da, db, dc, dd int64
	_ = ch
	t = 0
	bH = m.G0
	b = bH - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = t
	af = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(af-3) <= 4294967293 {
		goto p
	}
	h = l0 + 48
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ah == 8 {
		goto q
	}
	ao = ah
r:
	ap = ao & 255
	if ap != 6 {
		goto s
	}
	bX = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bX
t:
	i = 0
c:
	ax = 1
	if af == ax {
		x = ax
		goto d
	}
	O = l0 - -64
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ay != 4 {
		goto u
	}
	bY = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bY
	x = 0
d:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aB
	P = *(*int32)(unsafe.Add(a, uint32(b)+104))
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aB
	if i != 0 {
		goto v
	}
	if P == 0 {
		goto w
	}
	aD = P + 16
	b5 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	b6 = Fn910(m, b+92, aD, aD+b5, 0, b+108, 1)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if b6 == 0 {
		goto x
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Q = b9
y:
	if 0 <= Q {
		R = Q
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2147483647
	Fn9538(m, 1, 8959838, b+16)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
e:
	if i != 0 {
		goto f
	}
	Fn895(m, b+92)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
f:
	m.G0 = b + 112
	return
g:
	Fn9530(m, ae, ad, 0, ac, ab)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	goto f
p:
	ag = 1
	Fn9529(m, ag, 2)
	a = m.M
	bI = m.ExcPending
	if bI == 0 {
		ab = t
		ac = 0
		ad = t
		ae = ag
		goto g
	}
a:
	return
q:
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	if l == 0 {
		i = K
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if u == l {
		i = K
		goto c
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if bJ&1 != 0 {
		goto z
	}
	al = u
A:
	v = *(*int32)(unsafe.Add(a, uint32(al)+8))
	am = base.B2i32(v == l)
	if v == l {
		w = am
		goto h
	}
	if v != 0 {
		al = v
		goto A
	}
	w = am
h:
	an = w
B:
	if an != 0 {
		goto C
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	ao = bM
	goto r
z:
	ai = *(*int32)(unsafe.Add(a, uint32(u)+272))
	if ai == 0 {
		goto D
	}
	bK = *(*int32)(unsafe.Add(a, uint32(u)+288))
	L = bK
	N = ai - 1
E:
	aj = *(*int32)(unsafe.Add(a, uint32(L)))
	ak = base.B2i32(aj == l)
	if aj == l {
		w = ak
		goto h
	}
	if N != 0 {
		L = L + 4
		N = N - 1
		goto E
	}
	w = ak
	goto h
D:
	an = 0
	goto B
C:
	bL = *(*int32)(unsafe.Add(a, uint32(h)))
	i = bL
	goto c
s:
	if ap == 4 {
		goto F
	}
	ar = 1
	bO = Fn9560(m, h, b+104, b+100, ar)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if bO != 0 {
		goto t
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[2]))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if as == 10 {
		goto G
	}
	au = h
	av = as
H:
	switch av&255 - 2 {
	case 0:
		goto I
	case 1:
		goto J
	case 2:
		goto K
	case 3:
		goto L
	case 4:
		goto M
	case 5:
		goto N
	case 6:
		goto O
	case 7:
		goto P
	case 8, 9, 13, 15:
		goto Q
	case 10:
		goto R
	case 11:
		goto S
	case 12:
		goto T
	case 14:
		goto U
	case 16:
		goto V
	case 17:
		goto W
	default:
		aw = 8710982
	}
X:
	c = aw
b:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bR
	Fn9537(m, 1, 8682040, b+32)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	ab = h
	ac = 0
	ad = 1
	ae = ar
	goto g
F:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aq
	bN = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bN
	i = aq
	goto c
V:
	aw = 8705109
	goto X
J:
	c = 8780740
	goto b
I:
	c = 8800673
	goto b
Q:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	c = 8493992
	goto b
U:
	c = 8896023
	goto b
T:
	c = 8891287
	goto b
N:
	c = 8414685
	goto b
S:
	c = 8839066
	goto b
R:
	c = 8839331
	goto b
P:
	c = 8869551
	goto b
M:
	c = 8758555
	goto b
L:
	c = 8494133
	goto b
K:
	c = 8459864
	goto b
O:
	bT = *(*int32)(unsafe.Add(a, uint32(au)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	c = bV + 16
	goto b
G:
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(at)+16)))
	au = at + 8
	av = bS
	goto H
Y:
	aA = 2
	bZ = Fn9553(m, O, b+96, aA)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if bZ == 0 {
		ab = O
		ac = az
		ad = aA
		ae = 9
		goto g
	}
	x = 0
	goto d
u:
	az = 1
	if ay != az {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	x = 1
	goto d
Z:
	y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	T = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if T == 0 {
		goto i
	}
	ck = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(y)))
	aK = ck + cl
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(aK+T-1))))
	if cm != 0 {
		goto i
	}
	z = T - 1
aa:
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = z
	aL = z - 1
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(aL+aK))))
	if cn != 0 {
		goto i
	}
	if z != 0 {
		z = aL
		goto aa
	}
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+84))
	U = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if U == 0 {
		goto j
	}
	co = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(A)))
	aM = co + cp
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(aM+U-1))))
	if cq != 0 {
		goto j
	}
	B = U - 1
ab:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = B
	aN = B - 1
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(aN+aM))))
	if cr != 0 {
		goto j
	}
	if B != 0 {
		B = aN
		goto ab
	}
j:
	if i == 0 {
		goto ac
	}
ad:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+88))
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	cu = *(*int32)(unsafe.Add(a, uint32(j)+24))
	cv = *(*int32)(unsafe.Add(a, uint32(j)+16))
	n = Fn9490(m, (cu-int32(uint32(cv^-1)>>30)&1)<<4 - -64)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	bF = 0
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = bF
	*(*int64)(unsafe.Add(a, uint32(n))) = bF
	V = n + 16
	Fn11602(m, V, j)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(V)+24)) = aO
	C = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if C == aO {
		goto k
	}
	W = n + 48
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(j)+19)))
	if cy&2 == 0 {
		goto n
	}
	aP = *(*int32)(unsafe.Add(a, uint32(j)+176))
	if aP == 0 {
		goto n
	}
	cz = *(*int32)(unsafe.Add(a, _consts[3]))
	cA = *(*int32)(unsafe.Add(a, uint32(cz+aP)))
	aQ = cA
ae:
	D = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = D + C<<4
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if cB != 1 {
		goto af
	}
	aY = C & 3
	if aY != 0 {
		goto ag
	}
	a4 = W
	a5 = D
ah:
	if uint32((C-1)&268435455) < 3 {
		goto k
	}
	d = a4
	e = a5
ai:
	cW = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(d))) = cX
	a6 = 24
	cY = *(*int64)(unsafe.Add(a, uint32(e+a6)))
	*(*int64)(unsafe.Add(a, uint32(d+a6))) = cY
	a7 = 16
	cZ = *(*int64)(unsafe.Add(a, uint32(e+a7)))
	*(*int64)(unsafe.Add(a, uint32(d+a7))) = cZ
	a8 = 40
	c0 = *(*int64)(unsafe.Add(a, uint32(e+a8)))
	*(*int64)(unsafe.Add(a, uint32(d+a8))) = c0
	a9 = 32
	c1 = *(*int64)(unsafe.Add(a, uint32(e+a9)))
	*(*int64)(unsafe.Add(a, uint32(d+a9))) = c1
	ba = 48
	c2 = *(*int64)(unsafe.Add(a, uint32(e+ba)))
	*(*int64)(unsafe.Add(a, uint32(d+ba))) = c2
	bb = 56
	c3 = *(*int64)(unsafe.Add(a, uint32(e+bb)))
	*(*int64)(unsafe.Add(a, uint32(d+bb))) = c3
	bc = -64
	bd = e - bc
	if bd != aR {
		d = d - bc
		e = bd
		goto ai
	}
k:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = ct
	cF = *(*int32)(unsafe.Add(a, uint32(b)+84))
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	cG = *(*int32)(unsafe.Add(a, uint32(k)+24))
	cH = *(*int32)(unsafe.Add(a, uint32(k)+16))
	q = Fn9490(m, (cG-int32(uint32(cH^-1)>>30)&1)<<4 - -64)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	bG = 0
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = bG
	*(*int64)(unsafe.Add(a, uint32(q))) = bG
	Y = q + 16
	Fn11602(m, Y, k)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	be = 0
	*(*int32)(unsafe.Add(a, uint32(Y)+24)) = be
	G = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if G == be {
		goto l
	}
	Z = q + 48
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(k)+19)))
	if cK&2 == 0 {
		goto o
	}
	bf = *(*int32)(unsafe.Add(a, uint32(k)+176))
	if bf == 0 {
		goto o
	}
	cL = *(*int32)(unsafe.Add(a, _consts[3]))
	cM = *(*int32)(unsafe.Add(a, uint32(cL+bf)))
	bg = cM
aj:
	H = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = H + G<<4
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if cN != 1 {
		goto ak
	}
	bo = G & 3
	if bo != 0 {
		goto al
	}
	bu = Z
	bv = H
am:
	if uint32((G-1)&268435455) < 3 {
		goto l
	}
	f = bu
	g = bv
an:
	c6 = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(f))) = c7
	bw = 24
	c8 = *(*int64)(unsafe.Add(a, uint32(g+bw)))
	*(*int64)(unsafe.Add(a, uint32(f+bw))) = c8
	bx = 16
	c9 = *(*int64)(unsafe.Add(a, uint32(g+bx)))
	*(*int64)(unsafe.Add(a, uint32(f+bx))) = c9
	by = 40
	da = *(*int64)(unsafe.Add(a, uint32(g+by)))
	*(*int64)(unsafe.Add(a, uint32(f+by))) = da
	bz = 32
	db = *(*int64)(unsafe.Add(a, uint32(g+bz)))
	*(*int64)(unsafe.Add(a, uint32(f+bz))) = db
	bA = 48
	dc = *(*int64)(unsafe.Add(a, uint32(g+bA)))
	*(*int64)(unsafe.Add(a, uint32(f+bA))) = dc
	bB = 56
	dd = *(*int64)(unsafe.Add(a, uint32(g+bB)))
	*(*int64)(unsafe.Add(a, uint32(f+bB))) = dd
	bC = -64
	bD = g - bC
	if bD != bh {
		f = f - bC
		g = bD
		goto an
	}
l:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = cF
	bE = 776
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Y
	cR = Fn11266(m, b - -64, b+48)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = cR
	goto f
m:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aE < 0 {
		goto ao
	}
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(aG-8)))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if x != 0 {
		goto ap
	}
	S = aE
aq:
	ce = Fn887(m, cc, cd, b+88, b+84, S)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if ce != 0 {
		goto Z
	}
	cg = *(*int32)(unsafe.Add(a, _consts[4]))
	aJ = 0
	ch = Fn10008(m, cg, aJ, 8633463, aJ)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto e
v:
	b2 = *(*int32)(unsafe.Add(a, uint32(i-8)))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b2
	aC = *(*int32)(unsafe.Add(a, uint32(i-12)))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aC
	Q = aC
	goto y
w:
	b3 = Fn892(m, b1)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b3
	R = 0
	goto m
x:
	Fn9538(m, 1, 8923640, 0)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto e
ao:
	*(*int32)(unsafe.Add(a, uint32(b))) = 2147483647
	Fn9538(m, 2, 8959838, b)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto e
ap:
	aH = *(*int32)(unsafe.Add(a, uint32(aG-12)))
	if uint32(R) < uint32(aH) {
		goto ar
	}
	aI = R
as:
	S = aI
	goto aq
ar:
	aI = aH
	goto as
ac:
	Fn895(m, b+92)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto ad
n:
	aQ = j + 32
	goto ae
af:
	o = W
	p = D
at:
	aS = 4
	cC = *(*int32)(unsafe.Add(a, uint32(p+aS)))
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	aT = 8
	aU = *(*int32)(unsafe.Add(a, uint32(p+aT)))
	*(*int32)(unsafe.Add(a, uint32(o+aT))) = aU
	*(*int32)(unsafe.Add(a, uint32(o+aS))) = cC
	*(*int32)(unsafe.Add(a, uint32(o))) = X
	if aU&65280 != 0 {
		goto au
	}
av:
	aV = 12
	cE = *(*int32)(unsafe.Add(a, uint32(p+aV)))
	*(*int32)(unsafe.Add(a, uint32(o+aV))) = cE
	aW = 16
	aX = p + aW
	if aX != aR {
		o = o + aW
		p = aX
		goto at
	}
	goto k
au:
	cD = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = cD + 1
	goto av
ag:
	E = W
	aZ = aY
	F = D
aw:
	cU = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(E))) = cV
	a0 = 16
	a1 = E + a0
	a2 = F + a0
	a3 = aZ - 1
	if a3 != 0 {
		E = a1
		aZ = a3
		F = a2
		goto aw
	}
	a4 = a1
	a5 = a2
	goto ah
o:
	bg = k + 32
	goto aj
ak:
	r = Z
	s = H
ax:
	bi = 4
	cO = *(*int32)(unsafe.Add(a, uint32(s+bi)))
	aa = *(*int32)(unsafe.Add(a, uint32(s)))
	bj = 8
	bk = *(*int32)(unsafe.Add(a, uint32(s+bj)))
	*(*int32)(unsafe.Add(a, uint32(r+bj))) = bk
	*(*int32)(unsafe.Add(a, uint32(r+bi))) = cO
	*(*int32)(unsafe.Add(a, uint32(r))) = aa
	if bk&65280 != 0 {
		goto ay
	}
az:
	bl = 12
	cQ = *(*int32)(unsafe.Add(a, uint32(s+bl)))
	*(*int32)(unsafe.Add(a, uint32(r+bl))) = cQ
	bm = 16
	bn = s + bm
	if bn != bh {
		r = r + bm
		s = bn
		goto ax
	}
	goto l
ay:
	cP = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = cP + 1
	goto az
al:
	I = Z
	bp = bo
	J = H
aA:
	c4 = *(*int64)(unsafe.Add(a, uint32(J)+8))
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(I))) = c5
	bq = 16
	br = I + bq
	bs = J + bq
	bt = bp - 1
	if bt != 0 {
		I = br
		bp = bt
		J = bs
		goto aA
	}
	bu = br
	bv = bs
	goto am
}
func Fn1183(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, ag, ah, ai, aj, t, I, ak, al, am, o, J, an, ao, ap int32
	var u, K, L, N, aq, ar, as, p, at, O, P, Q, au, av, aw, f int32
	var ax, ay, q, az, aA, aB, aC, R, c, S, aD, v, k, aE, d, aF int32
	var T, aG, aH, U, w, aI, aJ, V, aK, aL, aM, aN, aO, x, aP, h int32
	var l, aQ, W, aR, X, Y, aS, y, aT, aU, aV, z, A, r, aW, i int32
	var aX, B, Z, aa, aY, aZ, a0, e, a1, a2, a3, a4, a5, a6, a7, ab int32
	var a8, s, ac, C, a9, ba, D, E, F, bb, bc, G, bd, be, bf, bg int32
	var bh, j, H, ad, n, bi, ae, bj, bk, af, bl, bm int32
	_, _, _, _ = aM, aT, a5, bg
	g = m.G0
	b = g + -64
	m.G0 = b
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	ah = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + -4
	ai = Fn9565(m, ag, 9291220, g+-32)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == -1 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	I = *(*int32)(unsafe.Add(a, uint32(t-16)))
	if I == 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(I)))
	J = t - 12
	an = *(*int32)(unsafe.Add(a, uint32(J)))
	ao = Fn1501(m, an)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+4)))
	K = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if K != 0 {
		goto j
	}
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	A = g + -8
	r = g + -12
	aW = m.G0
	i = aW - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = z
	Fn12462(m)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if A == 0 {
		goto c
	}
	if r == 0 {
		goto c
	}
	B = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = B
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	if o == B {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(o)+60))
	if Z != 0 {
		goto k
	}
	aa = 9081882
l:
	aY = Fn12246(m, aa, 1, i+12)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY != 0 {
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	e = Fn12662(m, a0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if e == 0 {
		goto m
	}
	Fn12765(m, e, o, 0, u)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = Fn12664(m, e)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if a7 == 0 {
		goto n
	}
o:
	bg = Fn12663(m, e)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
c:
	m.G0 = i + 16
	j = *(*int32)(unsafe.Add(a, uint32(b)+52))
	H = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if H != 0 {
		goto p
	}
	ad = 0
q:
	if ad == 0 {
		goto r
	}
	n = Fn9490(m, j&-8+24)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	ae = n + 16
	if j != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	bj = 0
	*(*uint8)(unsafe.Add(a, uint32(j+ae))) = uint8(bj)
	bk = *(*int32)(unsafe.Add(a, uint32(b)+56))
	af = bk
u:
	bl = *(*int32)(unsafe.Add(a, _consts[6]))
	m.T0[bl].(func(*base.Module, int32))(m, af)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
b:
	m.G0 = b - -64
	return
a:
	return
i:
	ak = *(*int32)(unsafe.Add(a, uint32(t)+16))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = al
	Fn11878(m, 0, 9036108, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
j:
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = *(*int32)(unsafe.Add(a, uint32(L-16)))
	if N == 0 {
		goto v
	}
	p = *(*int32)(unsafe.Add(a, uint32(N)))
	at = *(*int32)(unsafe.Add(a, uint32(p)+32))
	if o != at {
		goto w
	}
	aw = *(*int32)(unsafe.Add(a, _consts[7]))
	f = m.T0[aw].(func(*base.Module, int32) int32)(m, 20)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if f != 0 {
		goto x
	}
	c = 0
y:
	if c == 0 {
		goto z
	}
	v = 0
	if c == v {
		d = v
		goto e
	}
	k = Fn12662(m, 0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if k == 0 {
		d = v
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 8862
	*(*int32)(unsafe.Add(a, uint32(k))) = c
	d = k
e:
	if d == 0 {
		goto A
	}
	aH = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if aH == 11 {
		goto B
	}
	Fn12767(m, d, p, u)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
d:
	aL = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if aL == 0 {
		goto C
	}
	X = 2
	Y = 0
	Fn8929(m, Y, X, 8852484, Y)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	y = X
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = y
	aT = Fn12663(m, d)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	Fn12216(m, c)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto b
v:
	aq = *(*int32)(unsafe.Add(a, uint32(L)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ar
	Fn11878(m, 0, 9036108, g+-48)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
w:
	O = *(*int32)(unsafe.Add(a, uint32(J)))
	if O != 0 {
		goto D
	}
E:
	Q = 9909848
F:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+9)))
	Fn1206(m, 4, au)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
D:
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if P != 0 {
		Q = P
		goto F
	}
	goto E
x:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = 1099511627776
	ay = *(*int32)(unsafe.Add(a, _consts[7]))
	q = m.T0[ay].(func(*base.Module, int32) int32)(m, 256)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = q
	if q == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(aC)
	R = f
H:
	c = R
	goto y
G:
	aA = *(*int32)(unsafe.Add(a, _consts[6]))
	m.T0[aA].(func(*base.Module, int32))(m, f)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	R = 0
	goto H
z:
	S = 0
	Fn8929(m, S, 2, 8610117, S)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
A:
	Fn12216(m, c)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	T = 0
	Fn8929(m, T, 2, 8609753, T)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
B:
	U = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if U == 0 {
		goto d
	}
	w = U
I:
	Fn12767(m, d, w, u)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if aJ != 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(w)+24))
	if V != 0 {
		w = V
		goto I
	}
	goto d
C:
	aM = Fn12664(m, d)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if c == 0 {
		goto J
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	x = aO
K:
	if x == 0 {
		goto L
	}
	if c == 0 {
		goto M
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = aP
N:
	l = Fn9490(m, h&-8+24)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	W = l + 16
	if h != 0 {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	aR = 0
	*(*uint8)(unsafe.Add(a, uint32(h+W))) = uint8(aR)
	y = 262
	goto f
J:
	x = 0
	goto K
L:
	y = 2
	goto f
M:
	h = 0
	goto N
O:
	base.MemoryCopy(m, W, x, h)
	goto P
k:
	aa = Z
	goto l
m:
	a2 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn12251(m, a2)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto c
n:
	ab = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if ab != 0 {
		goto Q
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	s = a8
	ac = e + 16
R:
	C = 0
	if s == C {
		D = C
		goto g
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+20)))
	if a9&3 != 0 {
		D = C
		goto g
	}
	ba = *(*int32)(unsafe.Add(a, uint32(s)+8))
	D = ba
g:
	*(*int32)(unsafe.Add(a, uint32(r))) = D
	E = *(*int32)(unsafe.Add(a, uint32(ac)))
	F = 0
	if E == F {
		G = F
		goto h
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(E)+20)))
	if bb&3 != 0 {
		G = F
		goto h
	}
	bc = *(*int32)(unsafe.Add(a, uint32(E)))
	G = bc
h:
	bd = *(*int32)(unsafe.Add(a, uint32(r)))
	be = Fn12688(m, G, bd)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = be
	goto o
Q:
	s = ab
	ac = e + 20
	goto R
p:
	ad = j
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	af = H
	goto u
s:
	base.MemoryCopy(m, ae, H, j)
	goto t
}
func Fn1969(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var al, b, am, G, an, r, ao, s, g, ap, aq, t, ar, H, as, A int32
	var B, I, J, K, u, L, v, N, at, C, au, av, aw, j, ax, ay int32
	var az, O, aA, w, aB, aC, aD, k, D, aE, aF, P, Q, aG, R, S int32
	var aH, aI, aJ, T, c, aK, aL, aM, x, aN, aO, aP, l, E, aQ, aR int32
	var U, V, aS, W, X, aT, aU, aV, Y, d, aW, aX, aY, y, aZ, a0 int32
	var a1, n, o, a2, a3, Z, aa, a4, ab, ac, a5, a6, a7, ad, e, a8 int32
	var a9, ba, z, bb, bc, bd, p, q, be, bf, ae, af, bg, ag, ah, bh int32
	var bi, bj, ai, f, bk, bl, bm, bn, bo, bp, i, aj, ak, bq, br, bs int32
	var bt, bu, h, bv, F, bw, bx, by, bz, bA, bB, bC, bD int32
	_ = bB
	al = m.G0
	b = al - 80
	m.G0 = b
	am = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if am != 2 {
		goto k
	}
	s = l0 + 48
	g = *(*int32)(unsafe.Add(a, _consts[8]))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ap == 8 {
		goto l
	}
	C = g
m:
	if C == 0 {
		goto n
	}
	av = *(*int32)(unsafe.Add(a, uint32(C)+4))
	Fn9530(m, 3, 1, av+16, 0, s)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	return
k:
	G = 2
	Fn9529(m, G, G)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	r = 0
	Fn9530(m, 1, r, r, r, r)
	a = m.M
	ao = m.ExcPending
	if ao == 0 {
		goto b
	}
a:
	return
g:
	j = l0 - -64
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ax != 7 {
		goto o
	}
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	O = *(*int32)(unsafe.Add(a, uint32(az-8)))
	aA = *(*int32)(unsafe.Add(a, uint32(j)))
	w = Fn11258(m, aA, 8422406, 1)
	a = m.M
	if w != 0 {
		goto p
	}
	Fn9538(m, 2, 8410708, 0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
l:
	if g == 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	if t == g {
		goto g
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if ar&1 != 0 {
		goto q
	}
	K = t
r:
	u = *(*int32)(unsafe.Add(a, uint32(K)+8))
	L = base.B2i32(u == g)
	if u == g {
		v = L
		goto h
	}
	if u != 0 {
		K = u
		goto r
	}
	v = L
h:
	N = v
s:
	if N != 0 {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, _consts[8]))
	C = at
	goto m
q:
	H = *(*int32)(unsafe.Add(a, uint32(t)+272))
	if H == 0 {
		goto t
	}
	as = *(*int32)(unsafe.Add(a, uint32(t)+288))
	A = as
	B = H - 1
u:
	I = *(*int32)(unsafe.Add(a, uint32(A)))
	J = base.B2i32(I == g)
	if I == g {
		v = J
		goto h
	}
	if B != 0 {
		A = A + 4
		B = B - 1
		goto u
	}
	v = J
	goto h
t:
	N = 0
	goto s
n:
	Fn9530(m, 9, 1, 0, 18, s)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
o:
	Fn9530(m, 9, 2, 0, 6, j)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	aM = *(*int32)(unsafe.Add(a, uint32(j)))
	x = Fn11258(m, aM, 8415655, 1)
	a = m.M
	if x != 0 {
		goto w
	}
	Fn9538(m, 2, 8410688, 0)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto b
p:
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+79)) = uint8(aB)
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if aC == 10 {
		goto x
	}
	k = w
y:
	D = Fn11639(m, k, b+79)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+79)))
	if aF != 1 {
		goto v
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if P == 10 {
		goto z
	}
	R = k
	S = P
A:
	switch S&255 - 2 {
	case 0, 1, 16:
		goto B
	case 2:
		goto C
	case 3:
		goto D
	case 4:
		goto E
	case 5:
		goto F
	case 6:
		goto G
	case 7:
		goto H
	case 8, 9, 13, 15:
		goto I
	case 10:
		goto J
	case 11:
		goto K
	case 12:
		goto L
	case 14:
		goto M
	case 17:
		goto N
	default:
		T = 8710982
	}
O:
	c = T
c:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = 8422406
	Fn9537(m, 2, 8678868, b)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto b
x:
	aD = *(*int32)(unsafe.Add(a, uint32(w)))
	k = aD + 8
	goto y
B:
	T = 8705109
	goto O
I:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	c = 8493992
	goto c
M:
	c = 8896023
	goto c
L:
	c = 8891287
	goto c
F:
	c = 8414685
	goto c
K:
	c = 8839066
	goto c
J:
	c = 8839331
	goto c
H:
	c = 8869551
	goto c
E:
	c = 8758555
	goto c
D:
	c = 8494133
	goto c
C:
	c = 8459864
	goto c
G:
	aH = *(*int32)(unsafe.Add(a, uint32(R)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	c = aJ + 16
	goto c
z:
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+16)))
	R = Q + 8
	S = aG
	goto A
P:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	aY = *(*int32)(unsafe.Add(a, uint32(j)))
	y = Fn11258(m, aY, 8738386, 5)
	a = m.M
	if y != 0 {
		goto Q
	}
	Fn9538(m, 2, 8410778, 0)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto b
w:
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+79)) = uint8(aN)
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if aO == 10 {
		goto R
	}
	l = x
S:
	E = Fn11639(m, l, b+79)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+79)))
	if aR != 1 {
		goto P
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if U == 10 {
		goto T
	}
	W = l
	X = U
U:
	switch X&255 - 2 {
	case 0, 1, 16:
		goto V
	case 2:
		goto W
	case 3:
		goto X
	case 4:
		goto Y
	case 5:
		goto Z
	case 6:
		goto aa
	case 7:
		goto ab
	case 8, 9, 13, 15:
		goto ac
	case 10:
		goto ad
	case 11:
		goto ae
	case 12:
		goto af
	case 14:
		goto ag
	case 17:
		goto ah
	default:
		Y = 8710982
	}
ai:
	d = Y
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8415655
	Fn9537(m, 2, 8678868, b+16)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto b
R:
	aP = *(*int32)(unsafe.Add(a, uint32(x)))
	l = aP + 8
	goto S
V:
	Y = 8705109
	goto ai
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	d = 8493992
	goto d
ag:
	d = 8896023
	goto d
af:
	d = 8891287
	goto d
Z:
	d = 8414685
	goto d
ae:
	d = 8839066
	goto d
ad:
	d = 8839331
	goto d
ab:
	d = 8869551
	goto d
Y:
	d = 8758555
	goto d
X:
	d = 8494133
	goto d
W:
	d = 8459864
	goto d
aa:
	aT = *(*int32)(unsafe.Add(a, uint32(W)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	d = aV + 16
	goto d
T:
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(V)+16)))
	W = V + 8
	X = aS
	goto U
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	ba = *(*int32)(unsafe.Add(a, uint32(j)))
	z = Fn11258(m, ba, 8478836, 6)
	a = m.M
	if z != 0 {
		goto ak
	}
	Fn9538(m, 2, 8410729, 0)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto b
Q:
	aZ = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+79)) = uint8(aZ)
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if a0 == 10 {
		goto al
	}
	n = y
am:
	o = Fn11639(m, n, b+79)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+79)))
	if a3 != 1 {
		goto aj
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if Z == 10 {
		goto an
	}
	ab = n
	ac = Z
ao:
	switch ac&255 - 2 {
	case 0, 1, 16:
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
	case 17:
		goto aB
	default:
		ad = 8710982
	}
aC:
	e = ad
e:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8738386
	Fn9537(m, 2, 8678868, b+32)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
al:
	a1 = *(*int32)(unsafe.Add(a, uint32(y)))
	n = a1 + 8
	goto am
ap:
	ad = 8705109
	goto aC
aw:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	e = 8493992
	goto e
aA:
	e = 8896023
	goto e
az:
	e = 8891287
	goto e
at:
	e = 8414685
	goto e
ay:
	e = 8839066
	goto e
ax:
	e = 8839331
	goto e
av:
	e = 8869551
	goto e
as:
	e = 8758555
	goto e
ar:
	e = 8494133
	goto e
aq:
	e = 8459864
	goto e
au:
	a5 = *(*int32)(unsafe.Add(a, uint32(ab)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	e = a7 + 16
	goto e
an:
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+16)))
	ab = aa + 8
	ac = a4
	goto ao
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	if 0 < o {
		goto aE
	}
	if o == 0 {
		goto i
	}
	if -2147483648-o <= D {
		goto i
	}
	Fn9538(m, 2, 8497092, 0)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto b
ak:
	bb = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+79)) = uint8(bb)
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if bc == 10 {
		goto aF
	}
	p = z
aG:
	q = Fn11639(m, p, b+79)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+79)))
	if bf != 1 {
		goto aD
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if ae == 10 {
		goto aH
	}
	ag = p
	ah = ae
aI:
	switch ah&255 - 2 {
	case 0, 1, 16:
		goto aJ
	case 2:
		goto aK
	case 3:
		goto aL
	case 4:
		goto aM
	case 5:
		goto aN
	case 6:
		goto aO
	case 7:
		goto aP
	case 8, 9, 13, 15:
		goto aQ
	case 10:
		goto aR
	case 11:
		goto aS
	case 12:
		goto aT
	case 14:
		goto aU
	case 17:
		goto aV
	default:
		ai = 8710982
	}
aW:
	f = ai
f:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8478836
	Fn9537(m, 2, 8678868, b+48)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto b
aF:
	bd = *(*int32)(unsafe.Add(a, uint32(z)))
	p = bd + 8
	goto aG
aJ:
	ai = 8705109
	goto aW
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	f = 8493992
	goto f
aU:
	f = 8896023
	goto f
aT:
	f = 8891287
	goto f
aN:
	f = 8414685
	goto f
aS:
	f = 8839066
	goto f
aR:
	f = 8839331
	goto f
aP:
	f = 8869551
	goto f
aM:
	f = 8758555
	goto f
aL:
	f = 8494133
	goto f
aK:
	f = 8459864
	goto f
aO:
	bh = *(*int32)(unsafe.Add(a, uint32(ag)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	f = bj + 16
	goto f
aH:
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(af)+16)))
	ag = af + 8
	ah = bg
	goto aI
i:
	if 0 < q {
		goto aX
	}
	if q == 0 {
		goto j
	}
	if -2147483648-q <= E {
		goto j
	}
	Fn9538(m, 2, 8497020, 0)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto b
aE:
	if D <= o^2147483647 {
		goto i
	}
	Fn9538(m, 2, 8497057, 0)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto b
j:
	i = b + 60
	aj = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[9])))
	if bq != 0 {
		goto aY
	}
	bt = Fn2111(m, ak, aj)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	h = bt
aZ:
	if h != 0 {
		goto a0
	}
a1:
	if h == 0 {
		goto a2
	}
	bA = *(*int32)(unsafe.Add(a, _consts[8]))
	bB = Fn9574(m, l1, bA)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(bD-8))) = h
	goto b
aX:
	if E <= q^2147483647 {
		goto j
	}
	Fn9538(m, 2, 8496984, 0)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto b
aY:
	br = Fn2112(m, ak, aj)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	h = br
	goto aZ
a0:
	bv = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[10])))
	F = 0
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[10]))) = F
	bw = *(*int32)(unsafe.Add(a, uint32(i)))
	bx = *(*int32)(unsafe.Add(a, uint32(i)+4))
	by = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn2138(m, h, O, F, F, bw, bx, by, bz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[10]))) = bv
	goto a1
a2:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn2843(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, az, u, aA, R, aB, E, aC, aD, S, T, aE, F, G, aF, aG int32
	var U, V, aH, H, v, aI, i, W, aJ, z, A, X, Y, Z, aa, aK int32
	var d, f, aL, n, aM, ab, r, aN, aO, aP, aQ, aR, j, aS, aT, ac int32
	var aU, aV, ad, aW, ae, af, aX, h, aY, o, aZ, ag, s, a0, a1, a2 int32
	var a3, a4, k, B, a5, a6, a7, w, a8, a9, C, ba, bb, ah, bc, ai int32
	var bd, aj, I, be, J, ak, bf, al, bg, bh, am, bi, b, bj, c, bk int32
	var p, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, q int32
	var bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, an, D int32
	var K, L, N, ao, t, bN, bO, bP, bQ, O, bR, bS, bT, bU, x, ap int32
	var aq, e, bV, bW, bX, bY, bZ, b0, b1, b2, ar, l, b3, y, b4, b5 int32
	var b6, as, at, au, av, aw, ax, ay, b7 int32
	var b8, b9, P, Q int64
	_, _, _, _ = bN, bP, bR, bT
	g = 0
	az = m.G0
	u = az - 16
	m.G0 = u
	Fn2376(m, g)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if R&-2 != 2 {
		goto p
	}
	E = l0 + 48
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aC == 6 {
		goto q
	}
	S = 1
	T = Fn9547(m, E, S)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if T == 0 {
		at = S
		au = E
		goto i
	}
	F = T
r:
	G = l0 - -64
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aF == 6 {
		goto s
	}
	U = 2
	V = Fn9547(m, G, U)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if V == 0 {
		at = U
		au = G
		goto i
	}
	H = V
t:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn2376(m, v-16)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(v-8)))
	if i == 0 {
		goto u
	}
	z = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if 0 <= z {
		goto v
	}
w:
	X = 15
	*(*int32)(unsafe.Add(a, uint32(v-12))) = X
	aq = X
x:
	*(*int32)(unsafe.Add(a, _consts[11])) = aq
	e = *(*int32)(unsafe.Add(a, uint32(v-12)))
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
	ar = 9007263
G:
	l = ar
b:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(u))) = e
	Fn8929(m, 0, 2, 8580322, u)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
g:
	m.G0 = u + 16
	return
a:
	return
j:
	Fn9530(m, ay, aw, 0, av, ax)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto g
p:
	Fn9529(m, 2, 3)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	av = g
	aw = g
	ax = g
	ay = 1
	goto j
i:
	av = 4
	aw = at
	ax = au
	ay = 9
	goto j
q:
	aD = *(*int32)(unsafe.Add(a, uint32(E)))
	F = aD
	goto r
s:
	aG = *(*int32)(unsafe.Add(a, uint32(G)))
	H = aG
	goto t
u:
	W = 0
	Fn11878(m, W, 8605265, W)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto g
H:
	if R == 2 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	b4 = *(*int32)(unsafe.Add(a, uint32(y)+24))
	if b4 != 0 {
		goto I
	}
	Fn11806(m, y+8)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = x
k:
	if x != 0 {
		goto J
	}
	as = 2
K:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = as
	goto g
L:
	Y = 16
	Z = F + Y
	aa = H + Y
	aK = m.G0
	d = aK - 160
	m.G0 = d
	f = v - 12
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if aL <= 0 {
		goto M
	}
h:
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < aS {
		x = g
		goto l
	}
	if base.B2i32(-2 < A)&base.B2i32(-1 <= z) == 0 {
		goto N
	}
	if z < 0 {
		goto O
	}
	ac = z
P:
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = ac
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = Z
	b8 = *(*int64)(unsafe.Add(a, uint32(d)+88))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = b8
	Fn26716(m, d+96, d+8)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if A < 0 {
		goto Q
	}
	ad = A
R:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aa
	b9 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = b9
	Fn26716(m, d+24, d)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	ae = d + 96
	af = d + 24
	aX = m.G0
	h = aX - 192
	m.G0 = h
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	if aY <= 0 {
		goto S
	}
T:
	B = 0
m:
	a5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < a5 {
		O = g
		goto n
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if a6&7 == 0 {
		goto U
	}
	a7 = 2
	*(*uint16)(unsafe.Add(a, uint32(h)+132)) = uint16(a7)
	*(*int32)(unsafe.Add(a, uint32(h)+128)) = 24309316
	w = Fn25096(m, i, ae, h+128, f)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = 2
	*(*uint16)(unsafe.Add(a, uint32(h)+68)) = uint16(a9)
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = 24309316
	C = Fn25096(m, i, af, h - -64, f)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < bb {
		t = g
		goto f
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(h)+132)))
	if ah&1 != 0 {
		goto V
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(h)+68)))
	if ai&1 != 0 {
		t = g
		goto f
	}
	bd = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aj = base.I32_extend16_s(ah)
	if aj < 0 {
		goto W
	}
	I = aj >> 5
X:
	be = *(*int32)(unsafe.Add(a, uint32(C)+8))
	J = base.I32_extend16_s(ai)
	if J < 0 {
		goto Y
	}
	ak = J >> 5
Z:
	if I != ak {
		t = g
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if J&2 != 0 {
		goto aa
	}
	al = bf
ab:
	bg = *(*int32)(unsafe.Add(a, uint32(w)+16))
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(w)+4)))
	if bh&2 != 0 {
		goto ac
	}
	am = bg
ad:
	bi = Fn28009(m, am, al, I<<1)
	a = m.M
	if base.B2i32(bi == 0) == 0 {
		t = g
		goto f
	}
ae:
	b = h + 36
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	Fn25106(m, ae, b, f)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	c = h + 8
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(c))) = Q
	Fn25106(m, af, c, f)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	p = 1
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	bm = *(*int32)(unsafe.Add(a, uint32(b)))
	if bl&bm != 0 {
		q = p
		goto e
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if bn&bo != 0 {
		q = p
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bp&bq != 0 {
		q = p
		goto e
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if br&bs != 0 {
		q = p
		goto e
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bt&bu != 0 {
		q = p
		goto e
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bv&bw != 0 {
		q = p
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)+24))
	by = *(*int32)(unsafe.Add(a, uint32(b)+24))
	q = base.B2i32(bx&by != 0)
e:
	if q != 0 {
		D = p
		goto o
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(b)))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if bz|(bA|(bB|(bC|(bD|(bE|bF))))) == 0 {
		D = 2
		goto o
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	bM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bG|(bH|(bI|(bJ|(bK|(bL|bM))))) == 0 {
		goto af
	}
	an = 6
ag:
	D = an
o:
	K = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if K&1 != 0 {
		goto ah
	}
	L = D & 6
ai:
	if K&2 != 0 {
		goto aj
	}
	N = L & 5
ak:
	if K&4 != 0 {
		goto al
	}
	ao = N & 3
am:
	t = ao
f:
	bN = Fn26714(m, C)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = Fn26714(m, w)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	O = t
n:
	m.G0 = h + 192
	bR = Fn26714(m, d+24)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = Fn26714(m, d+96)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	x = O
l:
	m.G0 = d + 160
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	if ap <= 0 {
		goto H
	}
	aq = ap
	goto x
v:
	A = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if 0 <= A {
		goto L
	}
	goto w
M:
	if i == 0 {
		goto an
	}
	n = 3
	aM = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aM != 944111087 {
		j = n
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if ab == 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(ab)))
	if r == 0 {
		j = n
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(r)))
	if aN != 944111087 {
		j = n
		goto c
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if aO != 2 {
		j = n
		goto c
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(r)+5)))
	if aP != 0 {
		j = n
		goto c
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(r)+6)))
	if aQ != 0 {
		j = n
		goto c
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(r)+7)))
	if aR == 0 {
		goto h
	}
	j = n
c:
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	goto h
an:
	j = 1
	goto c
N:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	x = g
	goto l
O:
	aT = Fn28022(m, Z)
	a = m.M
	ac = aT
	goto P
Q:
	aV = Fn28022(m, aa)
	a = m.M
	ad = aV
	goto R
S:
	if i == 0 {
		goto ao
	}
	o = 3
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aZ != 944111087 {
		k = o
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if ag == 0 {
		B = i
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(ag)))
	if s == 0 {
		k = o
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if a0 != 944111087 {
		k = o
		goto d
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if a1 != 2 {
		k = o
		goto d
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+5)))
	if a2 != 0 {
		k = o
		goto d
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+6)))
	if a3 != 0 {
		k = o
		goto d
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+7)))
	if a4 == 0 {
		B = i
		goto m
	}
	k = o
d:
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	goto T
ao:
	k = 1
	goto d
U:
	*(*int32)(unsafe.Add(a, uint32(f))) = 27
	O = g
	goto n
V:
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(h)+68)))
	if bc&1 != 0 {
		goto ae
	}
	t = g
	goto f
W:
	I = bd
	goto X
Y:
	ak = be
	goto Z
aa:
	al = C + 6
	goto ab
ac:
	am = w + 6
	goto ad
af:
	an = 2
	goto ag
ah:
	L = D
	goto ai
aj:
	N = L
	goto ak
al:
	ao = N
	goto am
y:
	bV = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[12])))
	l = bV
	goto b
z:
	bW = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[13])))
	l = bW
	goto b
A:
	bX = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[14])))
	l = bX
	goto b
B:
	bY = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[15])))
	l = bY
	goto b
C:
	bZ = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[16])))
	l = bZ
	goto b
D:
	b0 = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[17])))
	l = b0
	goto b
E:
	b1 = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[18])))
	l = b1
	goto b
F:
	b2 = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[19])))
	ar = b2
	goto G
I:
	Fn9640(m, y, x)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto k
J:
	as = 3
	goto K
}
func Fn3052(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, p, D, E, V, W, X, e, q, h, Y, Z, r, c, aa, ab int32
	var s, i, t, ac, F, ad, ae, af, G, ag, ah, u, ai, aj, ak, H int32
	var al, am, an, ao, ap, j, v, aq, ar, as, at, k, au, av, aw, ax int32
	var ay, az, aA, aB, l, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var aN, aO, I, aP, aQ, aR, aS, J, aT, aU, aV, K, L, aW, aX, aY int32
	var aZ, g, a0, b, a1, a2, w, n, x, a3, N, O, a4, P, a5, a6 int32
	var y, a7, a8, a9, ba, bb, bc, z, bd, be, bf, Q, bg, bh, bi, bj int32
	var bk, o, A, d, bl, bm, B, C, bn, R, S, bo, bp, bq, T, U int32
	f = l1
l:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 2140
	D = *(*int32)(unsafe.Add(a, uint32(f)+56))
	if D != 10 {
		goto m
	}
	Fn3072(m, l0)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	I = Fn3071(m, l0)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if I != 0 {
		f = I
		goto l
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+52))
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(aS)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = aR
	return 1
f:
	return U
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 12
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	T = 1
	*(*uint8)(unsafe.Add(a, uint32(bq)+51)) = uint8(T)
	U = T
	goto f
c:
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	B = bm + 16
n:
	C = B - 12
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(B-8))))
	if bn != 1 {
		B = C
		goto n
	}
	R = C - 4
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bo = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = bp
	goto g
b:
	switch d {
	case 0:
		U = 1
		goto f
	default:
		goto c
	case 2:
		goto o
	}
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b = Fn3033(m, a0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if b == 0 {
		goto p
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)+4))
	n = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if n != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = b
	N = w
r:
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = b
	O = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a4
	P = 2
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	y = Fn2986(m, a6, P)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	if y == 0 {
		o = P
		goto d
	}
	a8 = 42
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(a8)
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ba = 0
	*(*uint8)(unsafe.Add(a, uint32(a9)+1)) = uint8(ba)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1
	bb = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn3072(m, l0)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb == 42 {
		goto s
	}
t:
	bj = Fn3065(m, l0, b)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	o = bj
d:
	A = o
i:
	d = A
	goto b
u:
	if E != 124 {
		goto c
	}
	goto h
v:
	aY = Fn3064(m, l0, f)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	d = aY
	goto b
w:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if 1 < uint32(aT) {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if aV == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	L = K - 12
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = L
	aW = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(K-8)))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = aX
	return 1
m:
	switch D - 1 {
	case 0:
		goto x
	default:
		goto c
	case 3:
		goto v
	case 11:
		goto y
	case 17:
	case 20:
		goto z
	case 27:
		goto w
	}
	Fn3072(m, l0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	k = Fn3071(m, l0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if k == 0 {
		goto A
	}
	ay = *(*int32)(unsafe.Add(a, uint32(k)+56))
	switch ay - 1 {
	case 0:
		goto B
	case 1:
		goto C
	default:
		goto c
	case 17:
		goto D
	}
z:
	Fn3072(m, l0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = Fn3058(m, l0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	d = ar
	goto b
x:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h = *(*int32)(unsafe.Add(a, uint32(q)+24))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if Y == 0 {
		r = h&511 + 1 | h&-512
		goto j
	}
	if uint32(h) < 512 {
		r = 1
		goto j
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if Z != 1 {
		goto E
	}
	r = h&-512 | 1
j:
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = r
E:
	c = Fn3033(m, q)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if c == 0 {
		goto F
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if i != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = c
	F = s
H:
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = 2
	ad = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	G = Fn3116(m, f, c+8, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if G != 0 {
		j = G
		goto e
	}
	Fn3072(m, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	u = Fn3071(m, l0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if u == 0 {
		goto I
	}
	H = 0
	al = *(*int32)(unsafe.Add(a, uint32(u)+56))
	if al != 12 {
		j = H
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if am != 124 {
		j = H
		goto e
	}
	Fn3072(m, l0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = Fn3065(m, l0, c)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	j = ao
e:
	v = j
k:
	d = v
	goto b
y:
	E = *(*int32)(unsafe.Add(a, uint32(f)+12))
	switch E - 42 {
	case 0:
		goto h
	case 1, 2, 3:
		goto c
	case 4:
	default:
		goto u
	}
	Fn3072(m, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = Fn3057(m, l0)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		d = W
		goto b
	}
a:
	return 0
F:
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(ab)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 2
	v = 1
	goto k
G:
	t = *(*int32)(unsafe.Add(a, uint32(i)+40))
	if t != 0 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = i
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = c
	ac = *(*int32)(unsafe.Add(a, uint32(e)+4))
	F = ac
	goto H
J:
	*(*int32)(unsafe.Add(a, uint32(t)+44)) = c
	goto K
I:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+52))
	v = ak
	goto k
A:
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+52))
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(ax)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = aw
	return 1
C:
	aM = Fn3063(m, l0, k, 2140)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	d = aM
	goto b
D:
	Fn3072(m, l0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	l = Fn3071(m, l0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if l == 0 {
		goto L
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l)+56))
	switch aG - 1 {
	case 0:
		goto M
	case 1:
		goto N
	default:
		goto g
	}
B:
	az = Fn3059(m, l0, k)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	d = az
	goto b
L:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+52))
	aF = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(aF)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = aE
	return 1
N:
	aK = Fn3062(m, l0, l)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	d = aK
	goto b
M:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = 2141
	aI = Fn3061(m, l0, l)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	d = aI
	goto b
p:
	a2 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(a2)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 2
	A = 1
	goto i
q:
	x = *(*int32)(unsafe.Add(a, uint32(n)+40))
	if x != 0 {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = b
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	N = a3
	goto r
O:
	*(*int32)(unsafe.Add(a, uint32(x)+44)) = b
	goto P
s:
	z = Fn3071(m, l0)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if z == 0 {
		goto Q
	}
	Q = 0
	bg = *(*int32)(unsafe.Add(a, uint32(z)+56))
	if bg != 12 {
		o = Q
		goto d
	}
	bh = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if bh != 124 {
		o = Q
		goto d
	}
	Fn3072(m, l0)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto t
Q:
	be = *(*int32)(unsafe.Add(a, uint32(l0)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+52))
	A = bf
	goto i
o:
	bl = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(bl)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 2
	return 1
}
func Fn3524(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bQ, bR, bS, bT, bU, bV, bW, bX, bY, c, bZ, b0, g, C, b1, b2 int32
	var e, b3, b4, ax, b5, b6, b7, ay, b8, b9, az, ca, cb, cc, cd, ce int32
	var cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, n, cq, cr, cs, aA int32
	var aB, ct, cu, cv, cw, cx, cy, cz, cA, o, h, cB, cC, aC, b, cD int32
	var cE, aD, cF, cG, aE, aF, D, i, E, k, aG, F, aH, aI, p, q int32
	var aJ, aK, cH, cI, aL, cJ, f, cK, G, aM, aN, aO, cL, aP, aQ, H int32
	var I, aR, aS, cM, aT, aU, aV, r, cN, J, aW, aX, aY, cO, aZ, a0 int32
	var K, L, a1, a2, cP, a3, a4, a5, s, cQ, a6, a7, a8, a9, cR, ba int32
	var bb, N, O, bc, bd, cS, be, bf, bg, t, u, P, cT, cU, cV, Q int32
	var R, S, cW, bh, cX, bi, T, bj, bk, cY, bl, bm, bn, cZ, bo, bp int32
	var U, V, bq, br, c0, bs, bt, bu, v, W, c1, c2, X, Y, Z, c3 int32
	var bv, c4, bw, aa, bx, c5, ab, ac, ad, c6, by, c7, bz, ae, c8, w int32
	var c9, bA, bB, da, af, ag, ah, db, bC, dc, bD, ai, bE, dd, aj, ak int32
	var al, de, bF, df, bG, am, dg, an, bH, dh, ao, ap, aq, di, bI, dj int32
	var bJ, ar, dk, dl, as, at, au, dm, bK, dn, bL, av, d, x, aw, do int32
	var j, y, l, z, dp, bM, bN, bO, A, B, dq, dr, ds, bP, dt, du int32
	_, _, _, _, _, _, _, _ = b6, cb, ch, cj, co, cq, cu, cz
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	switch bQ - 2 {
	case 0:
		goto q
	default:
	case 2:
		goto r
	case 3:
		goto s
	}
t:
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(bP)+124))
	if dt == 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2629
	return 0
q:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(y) <= uint32(j) {
		goto w
	}
	l = j
	z = j
x:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	bM = dp - 9
	if 23 < uint32(bM) {
		goto y
	}
	if int32(1)<<(uint(bM)%32)&8388627 == 0 {
		goto z
	}
	bN = 1
	bO = l + bN
	if bO != y {
		l = bO
		z = z + bN
		goto x
	}
	A = y
	B = y
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = B
	dq = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = dq + (A - j)
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	dr = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ds = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if dr != ds {
		goto t
	}
	return 1
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2629
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	c = Fn3322(m, bX, bY, 2)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if c == 0 {
		b = 0
		goto A
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	g = *(*int32)(unsafe.Add(a, uint32(b0)+84))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if C != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
l:
	cj = Fn2995(m, c+56, g, 0)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if cl != 0 {
		goto m
	}
	h = 2
d:
	if h != 0 {
		goto C
	}
	aC = c
D:
	b = aC
A:
	if b == 0 {
		goto E
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aD != 16 {
		goto n
	}
	cF = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cF != 0 {
		goto n
	}
	cG = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cG != 19 {
		goto o
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aF = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	if aF == 0 {
		goto F
	}
	D = 8493924
	i = aE
	E = 18
	k = aF
G:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if k != aG {
		p = i
		q = k
		goto g
	}
	if aG == 0 {
		p = i
		q = k
		goto g
	}
	if E == 0 {
		p = i
		q = k
		goto g
	}
	F = 1
	aH = i + F
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aI != 0 {
		D = D + F
		i = aH
		E = E - F
		k = aI
		goto G
	}
	p = aH
	q = 0
g:
	aJ = p
	aK = q
H:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if aK-cH == 0 {
		goto o
	}
n:
	Fn3472(m, l0, l1, 5)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
o:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(aL)+124))
	if cJ != 0 {
		goto c
	}
	f = 1
	if aD != 16 {
		d = f
		goto b
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if cK&4 != 0 {
		d = f
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if G != 0 {
		goto I
	}
J:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cY == 58 {
		goto K
	}
L:
	W = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if W == 0 {
		goto c
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if c1 == 0 {
		goto M
	}
	bA = W
N:
	if uint32(bA) < 32 {
		goto c
	}
	bB = 2
	da = *(*int32)(unsafe.Add(a, uint32(b)+56))
	af = 9214289
	ag = da
	ah = 31
O:
	db = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(db)+uint32(_consts[21]))))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(dc)+uint32(_consts[21]))))
	if bC != bD {
		goto P
	}
	ai = 1
	if ah != 0 {
		af = af + ai
		ag = ag + ai
		ah = ah - ai
		goto O
	}
P:
	if bC == bD {
		d = bB
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if uint32(bE) < 36 {
		an = bE
		goto p
	}
	dd = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aj = 9214791
	ak = dd
	al = 35
Q:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(de)+uint32(_consts[21]))))
	df = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(df)+uint32(_consts[21]))))
	if bF != bG {
		goto R
	}
	am = 1
	if al != 0 {
		aj = aj + am
		ak = ak + am
		al = al - am
		goto Q
	}
R:
	if bF == bG {
		d = bB
		goto b
	}
	dg = *(*int32)(unsafe.Add(a, uint32(b)+60))
	an = dg
p:
	if uint32(an) < 32 {
		goto c
	}
	bH = 2
	dh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ao = 9214354
	ap = dh
	aq = 31
S:
	di = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(di)+uint32(_consts[21]))))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(dj)+uint32(_consts[21]))))
	if bI != bJ {
		goto T
	}
	ar = 1
	if aq != 0 {
		ao = ao + ar
		ap = ap + ar
		aq = aq - ar
		goto S
	}
T:
	if bI == bJ {
		d = bH
		goto b
	}
	dk = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if uint32(dk) < 36 {
		goto c
	}
	dl = *(*int32)(unsafe.Add(a, uint32(b)+56))
	as = 9214864
	at = dl
	au = 35
U:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(dm)+uint32(_consts[21]))))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(dn)+uint32(_consts[21]))))
	if bK != bL {
		goto V
	}
	av = 1
	if au != 0 {
		as = as + av
		at = at + av
		au = au - av
		goto U
	}
V:
	if base.B2i32(bK == bL) == 0 {
		goto c
	}
	d = bH
b:
	*(*int32)(unsafe.Add(a, uint32(aL)+52)) = d
c:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(x)+36))
	if aw != 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = b
X:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(x)+36)) = b
	do = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(do)+60)) = b
	return 1
r:
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bS = Fn3481(m, l0, l1, bR)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if bS != 0 {
		goto Y
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if bU == 0 {
		goto Z
	}
aa:
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(bV)+8)) = 0
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bW)+144)) = 3
	return 1
a:
	return 0
Y:
	return 1
Z:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 16
	goto aa
e:
	h = o
	goto d
ab:
	aB = c - -64
	ct = *(*int32)(unsafe.Add(a, uint32(n)+24))
	cu = Fn2995(m, aB, g, ct)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if cw == 0 {
		o = ay
		goto e
	}
	cx = *(*int32)(unsafe.Add(a, uint32(n)+20))
	cy = *(*int32)(unsafe.Add(a, uint32(n)+24))
	cz = Fn3000(m, aB, g, cx, cy)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	h = 0
	goto d
m:
	cq = Fn2995(m, c - -64, g, 0)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if cs != 0 {
		goto ac
	}
	aA = 2
ad:
	o = aA
	goto e
ae:
	cm = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cn = *(*int32)(unsafe.Add(a, uint32(e)+24))
	co = Fn3000(m, ax, g, cm, cn)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if n != 0 {
		goto ab
	}
	goto m
B:
	b1 = *(*int32)(unsafe.Add(a, uint32(C)+16))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = b2
	e = *(*int32)(unsafe.Add(a, uint32(C)+28))
	if e == 0 {
		goto l
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+28))
	switch b4 - 24 {
	case 0:
		goto af
	default:
		goto l
	case 9:
	}
	az = c - -64
	ca = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cb = Fn2995(m, az, g, ca)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if cd == 0 {
		h = 2
		goto d
	}
	ce = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ce == 0 {
		o = 0
		goto e
	}
	cf = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cg = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ch = Fn3000(m, az, g, cf, cg)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	h = 0
	goto d
af:
	ax = c + 56
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	b6 = Fn2995(m, ax, g, b5)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	ay = 2
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if b8 == 0 {
		o = ay
		goto e
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if b9 != 0 {
		goto ae
	}
	h = 0
	goto d
ac:
	aA = 0
	goto ad
C:
	cB = Fn3137(m, c)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	aC = cB
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(cD)+8)) = 0
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(cE)+144)) = 3
	return 1
F:
	aJ = aE
	aK = 0
	goto H
I:
	if G == 36 {
		goto ag
	}
	J = G
ah:
	if J == 34 {
		goto ai
	}
	a6 = J
aj:
	if a6 == 4 {
		goto ak
	}
al:
	u = -440
am:
	P = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[22])))
	cT = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if uint32(P) <= uint32(cT) {
		goto an
	}
ao:
	bk = u + 8
	if bk != 0 {
		u = bk
		goto am
	}
	goto J
ag:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aN = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+uint32(_consts[21]))))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(cL)+uint32(_consts[21]))))
	aQ = base.B2i32(aO == aP)
	if aN == 0 {
		r = aQ
		goto h
	}
	if aO != aP {
		r = aQ
		goto h
	}
	H = 9215039
	I = aM + 1
ap:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+uint32(_consts[21]))))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(cM)+uint32(_consts[21]))))
	aU = base.B2i32(aS == aT)
	if aR == 0 {
		r = aU
		goto h
	}
	aV = 1
	if aS == aT {
		H = H + aV
		I = I + aV
		goto ap
	}
	r = aU
h:
	if r != 0 {
		d = f
		goto b
	}
	cN = *(*int32)(unsafe.Add(a, uint32(b)+60))
	J = cN
	goto ah
ai:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aX = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+uint32(_consts[21]))))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(cO)+uint32(_consts[21]))))
	a0 = base.B2i32(aY == aZ)
	if aX == 0 {
		s = a0
		goto i
	}
	if aY != aZ {
		s = a0
		goto i
	}
	K = 9075720
	L = aW + 1
aq:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+uint32(_consts[21]))))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(cP)+uint32(_consts[21]))))
	a4 = base.B2i32(a2 == a3)
	if a1 == 0 {
		s = a4
		goto i
	}
	a5 = 1
	if a2 == a3 {
		K = K + a5
		L = L + a5
		goto aq
	}
	s = a4
i:
	if s != 0 {
		d = f
		goto b
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	a6 = cQ
	goto aj
ak:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a8 = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+uint32(_consts[21]))))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(cR)+uint32(_consts[21]))))
	bb = base.B2i32(a9 == ba)
	if a8 == 0 {
		t = bb
		goto j
	}
	if a9 != ba {
		t = bb
		goto j
	}
	N = 9081883
	O = a7 + 1
ar:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+uint32(_consts[21]))))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(cS)+uint32(_consts[21]))))
	bf = base.B2i32(bd == be)
	if bc == 0 {
		t = bf
		goto j
	}
	bg = 1
	if bd == be {
		N = N + bg
		O = O + bg
		goto ar
	}
	t = bf
j:
	if t != 0 {
		d = f
		goto b
	}
	goto al
an:
	cU = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[26])))
	cV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if P == 0 {
		goto as
	}
	Q = cU
	R = cV
	S = P - 1
at:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(cW)+uint32(_consts[21]))))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(cX)+uint32(_consts[21]))))
	if bh != bi {
		goto au
	}
	T = 1
	if S != 0 {
		Q = Q + T
		R = R + T
		S = S - T
		goto at
	}
au:
	bj = base.B2i32(bh == bi)
av:
	if bj != 0 {
		d = f
		goto b
	}
	goto ao
as:
	bj = 1
	goto av
K:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bm = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+uint32(_consts[21]))))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(cZ)+uint32(_consts[21]))))
	bp = base.B2i32(bn == bo)
	if bm == 0 {
		v = bp
		goto k
	}
	if bn != bo {
		v = bp
		goto k
	}
	U = 8877123
	V = bl + 1
aw:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+uint32(_consts[21]))))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(c0)+uint32(_consts[21]))))
	bt = base.B2i32(br == bs)
	if bq == 0 {
		v = bt
		goto k
	}
	bu = 1
	if br == bs {
		U = U + bu
		V = V + bu
		goto aw
	}
	v = bt
k:
	if v != 0 {
		d = f
		goto b
	}
	goto L
M:
	if uint32(W) < 32 {
		goto c
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	X = 9214289
	Y = c2
	Z = 31
ax:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(c3)+uint32(_consts[21]))))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(c4)+uint32(_consts[21]))))
	if bv != bw {
		goto ay
	}
	aa = 1
	if Z != 0 {
		X = X + aa
		Y = Y + aa
		Z = Z - aa
		goto ax
	}
ay:
	if bv == bw {
		d = f
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if 36 <= uint32(bx) {
		goto az
	}
	w = bx
aA:
	if w == 0 {
		goto c
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if c9 == 0 {
		an = w
		goto p
	}
	bA = w
	goto N
az:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ab = 9214791
	ac = c5
	ad = 35
aB:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(c6)+uint32(_consts[21]))))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(c7)+uint32(_consts[21]))))
	if by != bz {
		goto aC
	}
	ae = 1
	if ad != 0 {
		ab = ab + ae
		ac = ac + ae
		ad = ad - ae
		goto aB
	}
aC:
	if by == bz {
		d = f
		goto b
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	w = c8
	goto aA
W:
	*(*int32)(unsafe.Add(a, uint32(aw)+20)) = b
	goto X
w:
	A = j
	B = j
	goto f
y:
	A = z
	B = l
	goto f
z:
	A = z
	B = l
	goto f
u:
	Fn3472(m, l0, l1, 4)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bP)+52)) = 1
	goto v
}
func Fn3611(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, ai, b, A, B, aj, n, o, C, D, E, ak, F, G, H, I int32
	var al, J, p, am, an, ao, K, ap, aq, ar, q, L, as, at, au, N int32
	var r, O, av, P, f, aw, ax, Q, ay, s, R, t, S, T, h, az int32
	var aA, aB, aC, U, aD, V, aE, W, u, i, aF, aG, aH, aI, v, aJ int32
	var w, X, Y, Z, aK, c, d, aL, aM, aN, j, aO, aP, g, aQ, aa int32
	var ab, ac, ad, aR, aS, x, y, aT, ae, aU, e, af, ag, k, l, aV int32
	var ah, aW int32
	_, _, _ = aw, aA, aG
	z = 0
	ai = m.G0
	b = ai - 16
	m.G0 = b
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(A) {
		goto g
	}
	n = 25540200
	if A == 0 {
		e = n
		goto c
	}
	o = l0 + 48
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if C == 6 {
		goto h
	}
	D = 1
	if C == D {
		e = n
		goto c
	}
	E = Fn9547(m, o, 1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if E != 0 {
		p = E
		goto d
	}
	F = 9
	G = 5
	H = o
	I = D
i:
	Fn9530(m, F, I, 0, G, H)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if af != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	am = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if am != 1 {
		goto k
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	switch ao - 67 {
	case 0, 32:
		goto l
	default:
	case 4, 36:
		e = 25540204
		goto c
	case 6, 38:
		goto m
	case 9, 41:
		goto n
	case 13, 45:
		goto o
	case 16, 48:
		goto p
	}
	Fn9538(m, 1, 9285358, 0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
h:
	J = *(*int32)(unsafe.Add(a, uint32(o)))
	if J == 0 {
		e = n
		goto c
	}
	p = J
	goto d
g:
	B = 1
	Fn9529(m, 0, B)
	a = m.M
	aj = m.ExcPending
	if aj == 0 {
		F = B
		G = z
		H = 0
		I = z
		goto i
	}
a:
	return
k:
	Fn9538(m, 1, 9285358, 0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
n:
	r = *(*int32)(unsafe.Add(a, _consts[28]))
	if r == 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	O = *(*int32)(unsafe.Add(a, _consts[29]))
	av = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(av)+4))
	f = Fn28022(m, P)
	a = m.M
	aw = Fn11745(m, b+8, f, 0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if f != 0 {
		goto r
	}
s:
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = f
	if r != 1 {
		goto t
	}
	Y = f
	Z = s
u:
	aK = 0
	*(*uint8)(unsafe.Add(a, uint32(Y+Z)+16)) = uint8(aK)
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(aL) <= uint32(d) {
		goto v
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aM&64 != 0 {
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if aN != 1 {
		goto e
	}
	j = Fn9495(m, c, 1, d, 24)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = d
	aP = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aP & -513
	x = j
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	y = x
w:
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	aT = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if aT&64 != 0 {
		goto x
	}
	ae = 262
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ae
	goto b
m:
	K = *(*int32)(unsafe.Add(a, _consts[28]))
	ap = *(*int32)(unsafe.Add(a, _consts[29]))
	aq = Fn11261(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aq
	if K == 0 {
		goto b
	}
	q = ap
	L = K
z:
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	at = *(*int32)(unsafe.Add(a, uint32(as)+4))
	Fn9597(m, l1, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	N = L - 1
	if N != 0 {
		q = q + 4
		L = N
		goto z
	}
	goto b
p:
	e = 25540216
	goto c
l:
	e = 25540212
	goto c
o:
	e = 25540208
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
r:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	base.MemoryCopy(m, Q+ay+16, P, f)
	goto s
t:
	R = f
	t = O + 4
	S = s
	T = r - 1
A:
	h = R + 1
	az = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(az) <= uint32(h) {
		goto B
	}
	U = S
C:
	aD = 44
	*(*uint8)(unsafe.Add(a, uint32(h+U+15))) = uint8(aD)
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = h
	aE = *(*int32)(unsafe.Add(a, uint32(t)))
	W = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	u = Fn28022(m, W)
	a = m.M
	i = h + u
	aF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(aF) <= uint32(i) {
		goto D
	}
	v = V
E:
	if u != 0 {
		goto F
	}
G:
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = i
	X = T - 1
	if X != 0 {
		R = i
		t = t + 4
		S = w
		T = X
		goto A
	}
	Y = i
	Z = w
	goto u
B:
	aA = Fn11745(m, b+8, h, 0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	U = aC
	goto C
D:
	aG = Fn11745(m, b+8, i, 0)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = aI
	goto E
F:
	aJ = *(*int32)(unsafe.Add(a, uint32(v)+12))
	base.MemoryCopy(m, v+aJ+16, W, u)
	goto G
v:
	y = c
	goto w
e:
	g = Fn9490(m, d&-8+24)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(d) < uint32(aa) {
		goto H
	}
	ab = aa
I:
	ac = ab + 1
	if ac != 0 {
		goto J
	}
K:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aR&64 != 0 {
		x = g
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aS - 1
	x = g
	goto f
H:
	ab = d
	goto I
J:
	ad = 16
	base.MemoryCopy(m, g+ad, c+ad, ac)
	goto K
x:
	ae = 6
	goto y
j:
	ag = *(*int32)(unsafe.Add(a, uint32(af)+4))
	k = Fn28022(m, ag)
	a = m.M
	l = Fn9490(m, k&-8+24)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	ah = l + 16
	if k != 0 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	aW = 0
	*(*uint8)(unsafe.Add(a, uint32(k+ah))) = uint8(aW)
	goto b
L:
	base.MemoryCopy(m, ah, ag, k)
	goto M
}
func Fn3643(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, aq, b, G, ar, n, H, as, I, J, at, au, K, d, v, w int32
	var av, aw, L, N, ax, x, o, y, O, P, ay, Q, R, az, p, q int32
	var r, s, aA, aB, e, h, i, aC, aD, aE, aF, aG, aH, j, aI, f int32
	var k, S, T, aJ, g, U, aK, c, z, V, W, aL, t, X, l, aM int32
	var aN, aO, Y, aP, A, Z, aQ, B, C, D, aa, ab, ac, ad, ae, af int32
	var aR, aS, ag, ah, aT, ai, aj, aU, aV, aW, aX, ak, aY, aZ, al, am int32
	var E, an, ao, a0, a1, F, a2, a3, a4, a5, a6, ap, a7, a8 int32
	_ = a3
	u = 0
	aq = m.G0
	b = aq - 16
	m.G0 = b
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if G&-2 != 2 {
		goto n
	}
	n = l0 + 48
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if H != 6 {
		goto o
	}
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	K = au
p:
	d = K
	v = 0
q:
	w = l0 - -64
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if av == 6 {
		goto r
	}
	L = 2
	N = Fn9547(m, w, L)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if N != 0 {
		x = N
		goto g
	}
	p = w
	q = 4
	r = L
	s = 9
d:
	Fn9530(m, s, r, 0, q, p)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
e:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn9443(m, a7)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[30]))
	a1 = *(*int32)(unsafe.Add(a, _consts[31]))
	F = Fn3936(m, al, am, an, ao, a0, a1, b+12)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = 25540280
	a4 = *(*int32)(unsafe.Add(a, _consts[32]))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[32])) = a4 + a5
	if F != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	if E == 0 {
		goto b
	}
	goto e
t:
	aY = Fn3642(m, v, A, 25540188, 1)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aY
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ak
	goto e
u:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aW = Fn3642(m, v, i, aV, l)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aW
	ak = 775
	goto i
v:
	aS = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	ag = 1
	ah = Fn3641(m, b+12, b+8, ag, aa, l, aS, ag)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if ah != 0 {
		al = B
		am = D
		E = C
		an = ah
		ao = i
		goto h
	}
	ai = 2
	aj = 0
	Fn8929(m, aj, ai, 8763053, aj)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	ak = ai
	goto i
j:
	aR = *(*int32)(unsafe.Add(a, uint32(ae)))
	al = ab
	am = ac
	E = ad
	an = aR
	ao = af
	goto h
w:
	if d == 0 {
		goto u
	}
	B = d + 16
	C = 1
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if l != C {
		goto v
	}
	ab = B
	ac = D
	ad = C
	ae = aa
	af = i
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	Z = 25540188
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z
	if d == 0 {
		goto t
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ab = d + 16
	ac = aQ
	ad = 0
	ae = Z
	af = A
	goto j
x:
	Y = Fn3621(m, x, 2)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if Y == 0 {
		goto b
	}
	A = Y
	goto k
c:
	i = Fn3621(m, x, 2)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	if h != 0 {
		goto y
	}
	if e == 0 {
		A = i
		goto k
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aG = Fn3615(m, e+16, aF, b+4, b, 0, 3)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == -1 {
		goto b
	}
z:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 2 <= uint32(j) {
		goto A
	}
	l = j
B:
	if l != 0 {
		goto w
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn9443(m, aM)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Fn9538(m, 3, 8763238, 0)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
C:
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	e = aB
	h = y
	goto c
n:
	Fn9529(m, 2, 3)
	a = m.M
	ar = m.ExcPending
	if ar == 0 {
		p = u
		q = 0
		r = u
		s = 1
		goto d
	}
a:
	return
o:
	if H == 7 {
		goto D
	}
	I = 1
	J = Fn9547(m, n, I)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if J != 0 {
		K = J
		goto p
	}
	p = n
	q = 26
	r = I
	s = 9
	goto d
D:
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	d = u
	v = as
	goto q
g:
	if G == 2 {
		goto x
	}
	o = l0 + 80
	y = 0
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if O == 6 {
		goto C
	}
	P = 0
	switch O - 1 {
	case 0:
		e = P
		h = y
		goto c
	default:
	case 6:
		goto E
	}
	Q = 3
	R = Fn9547(m, o, Q)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if R != 0 {
		e = R
		h = y
		goto c
	}
	p = o
	q = 27
	r = Q
	s = 9
	goto d
r:
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	x = aw
	goto g
E:
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	e = P
	h = ay
	goto c
y:
	aD = Fn3614(m, h, b+4, b, 3)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD != -1 {
		goto z
	}
	goto b
A:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = aI
	k = 0
	S = j & -2
F:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	aJ = *(*int32)(unsafe.Add(a, uint32(T)))
	if aJ <= 8 {
		goto G
	}
	if k == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(f-k<<2))) = T
	g = k
l:
	U = *(*int32)(unsafe.Add(a, uint32(f+4)))
	aK = *(*int32)(unsafe.Add(a, uint32(U)))
	if 9 <= aK {
		goto I
	}
	c = g + 1
m:
	z = f + 8
	V = S - 2
	if V != 0 {
		f = z
		k = c
		S = V
		goto F
	}
	if j&1 == 0 {
		t = c
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(z)))
	aL = *(*int32)(unsafe.Add(a, uint32(W)))
	if 9 <= aL {
		goto J
	}
	t = c + 1
f:
	X = j - t
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	l = X
	goto B
G:
	g = k + 1
	goto l
H:
	g = 0
	goto l
I:
	if g != 0 {
		*(*int32)(unsafe.Add(a, uint32(f-g<<2+4))) = U
		c = g
		goto m
	}
	c = 0
	goto m
J:
	if c != 0 {
		*(*int32)(unsafe.Add(a, uint32(z-c<<2))) = W
		t = c
		goto f
	}
	t = 0
	goto f
s:
	*(*int32)(unsafe.Add(a, uint32(l1))) = F
	a6 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if a6&64 != 0 {
		goto K
	}
	ap = 262
L:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ap
	if E != 0 {
		goto e
	}
	goto b
K:
	ap = 6
	goto L
}
func Fn3719(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var r, z, h, a, e, w, i, n, s, I, A, J, B, t, C, D int32
	var o, j, k, u, v, E, p, x, g, F, G, H, y, f, c, d int32
	var q, l int32
	r = *(*int32)(unsafe.Add(b, uint32(l0)))
	z = *(*int32)(unsafe.Add(b, uint32(l1)))
	h = r + z
	if z == 0 {
		goto l
	}
	if uint32(l3) < 2 {
		goto m
	}
	a = l2
	e = r
n:
	w = e + 1
	i = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if i == 27 {
		goto o
	}
	B = *(*int32)(unsafe.Add(b, uint32(l4)))
	t = base.I32_extend8_s(i)
	if 62 < uint32((t-33)&255) {
		goto i
	}
	if B != 32 {
		goto i
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = i + 65344
e:
	c = a + 4
	d = w
b:
	if uint32(h) <= uint32(d) {
		q = c
		l = d
		goto d
	}
	if uint32(c) < uint32(l2+l3<<2-4) {
		a = c
		e = d
		goto n
	}
	q = c
	l = d
d:
	*(*int32)(unsafe.Add(b, uint32(l0))) = l
	*(*int32)(unsafe.Add(b, uint32(l1))) = h - l
	return (q - l2) >> 2
l:
	q = l2
	l = r
	goto d
m:
	q = l2
	l = r
	goto d
a:
	c = f + 4
	d = e + 2
	goto b
p:
	*(*int32)(unsafe.Add(b, uint32(a))) = 65506
	f = a
	goto a
f:
	*(*int32)(unsafe.Add(b, uint32(a))) = -1
	q = a + 4
	l = h
	goto d
o:
	if h-w < 2 {
		goto f
	}
	n = e + 3
	s = int32(*(*uint8)(unsafe.Add(b, uint32(e)+2)))
	I = int32(*(*uint8)(unsafe.Add(b, uint32(e)+1)))
	switch I - 36 {
	case 0:
		goto q
	default:
	case 4:
		goto r
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = -1
	c = a + 4
	d = e + 2
	goto b
j:
	*(*int32)(unsafe.Add(b, uint32(a))) = -1
	c = a + 4
	d = n
	goto b
r:
	if s&247 == 66 {
		goto s
	}
	if s&255 != 73 {
		goto j
	}
	*(*int32)(unsafe.Add(b, uint32(l4))) = 32
	c = a
	d = n
	goto b
q:
	if s&253 == 64 {
		goto t
	}
	if s&255 != 40 {
		goto j
	}
	if n == h {
		goto f
	}
	A = e + 4
	J = int32(*(*uint8)(unsafe.Add(b, uint32(e)+3)))
	if J&253 == 64 {
		goto u
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = -1
	c = a + 4
	d = A
	goto b
t:
	*(*int32)(unsafe.Add(b, uint32(l4))) = 128
	c = a
	d = n
	goto b
u:
	*(*int32)(unsafe.Add(b, uint32(l4))) = 128
	c = a
	d = A
	goto b
s:
	*(*int32)(unsafe.Add(b, uint32(l4))) = 0
	c = a
	d = n
	goto b
i:
	if t < 33 {
		goto k
	}
	if B != 128 {
		goto k
	}
	if w == h {
		goto f
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(e)+1)))
	if uint32((C-33)&255) <= 93 {
		goto v
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = -1
	f = a
	goto a
k:
	if 0 <= t {
		goto w
	}
	if uint32((t+95)&255) <= 62 {
		goto x
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = -1
	goto e
v:
	D = i*94 + C
	o = D - 3135
	j = D - 3102
	if uint32(j) <= 170 {
		goto y
	}
	if 657 < uint32(j-7929) {
		g = o
		goto c
	}
	k = j + 2035
	if 8304 < uint32(j) {
		g = k
		goto c
	}
	if k == 10064 {
		goto z
	}
	if uint32(j-8115) <= 8 {
		goto A
	}
	if k == 10231 {
		goto B
	}
	if k != 10288 {
		goto C
	}
	u = 8419
	v = 48
g:
	*(*int32)(unsafe.Add(b, uint32(a))) = v
	E = a + 4
	*(*int32)(unsafe.Add(b, uint32(E))) = u
	f = E
	goto a
h:
	*(*int32)(unsafe.Add(b, uint32(a))) = y
	f = a
	goto a
c:
	if uint32(g-1128) <= 93 {
		goto D
	}
	if 7807 < uint32(g) {
		goto E
	}
	F = g<<1 + 22056768
F:
	G = int32(*(*uint16)(unsafe.Add(b, uint32(F))))
	if G != 0 {
		goto G
	}
	H = -1
H:
	y = H
	goto h
I:
	if o == 137 {
		goto p
	}
	g = o
	goto c
y:
	switch o - 31 {
	case 0:
		y = 65340
		goto h
	case 1:
		goto J
	case 2:
		goto K
	case 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48:
		g = o
		goto c
	case 29:
		goto L
	case 49:
		goto M
	case 50:
	default:
		goto I
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = 65505
	f = a
	goto a
M:
	*(*int32)(unsafe.Add(b, uint32(a))) = 65504
	f = a
	goto a
L:
	*(*int32)(unsafe.Add(b, uint32(a))) = 65293
	f = a
	goto a
K:
	*(*int32)(unsafe.Add(b, uint32(a))) = 8741
	f = a
	goto a
J:
	*(*int32)(unsafe.Add(b, uint32(a))) = 65374
	f = a
	goto a
C:
	p = int32(*(*uint16)(unsafe.Add(b, uint32(k<<1)+uint32(_consts[34]))))
	if 61440 < uint32(p) {
		goto N
	}
	if 57344 < uint32(p) {
		goto O
	}
	x = p
P:
	if x == 0 {
		g = k
		goto c
	}
	y = x
	goto h
z:
	u = 127477
	v = 127471
	goto g
A:
	u = 8419
	v = j - 8066
	goto g
B:
	u = 127480
	v = 127482
	goto g
N:
	*(*int32)(unsafe.Add(b, uint32(a))) = p | 65536
	f = a
	goto a
O:
	x = p | 983040
	goto P
D:
	F = g<<1 + 22137952
	goto F
E:
	*(*int32)(unsafe.Add(b, uint32(a))) = -1
	f = a
	goto a
G:
	H = G
	goto H
w:
	*(*int32)(unsafe.Add(b, uint32(a))) = i
	goto e
x:
	*(*int32)(unsafe.Add(b, uint32(a))) = i + 65216
	goto e
}
func Fn3726(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, q, R, S, T, U, V, W, B, ba, bb, X, Y, Z, aa, C int32
	var c, d, f, b, ab, bc, w, ac, D, bd, E, ad, ae, af, x, y int32
	var z, be, bf, ag, k, l, bg, bh, bi, bj, ah, r, ai, aj, ak, F int32
	var al, e, am, an, ao, ap, aq, ar, as, G, bk, bl, at, au, s, av int32
	var bm, bn, bo, H, aw, ax, ay, az, aA, aB, I, bp, bq, aC, aD, t int32
	var aE, br, bs, bt, J, bu, K, aF, aG, aH, aI, aJ, aK, L, bv, bw int32
	var aL, aM, u, aN, bx, by, bz, aO, N, aP, bA, aQ, aR, aS, aT, aU int32
	var aV, O, bB, bC, aW, aX, v, aY, bD, bE, bF, P, bG, bH, bI, bJ int32
	var n, o, aZ, i, j, bK, a0, a1, a2, a3, a4, a5, a6, Q, bL, bM int32
	var a7, a8, A, a9, bN, bO, g, h int32
	p = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(p-q) < uint32(l1) {
		goto n
	}
	if l1 == 0 {
		i = q
		j = p
		goto o
	}
	Z = q
	aa = p
p:
	C = l0
	c = Z
	d = aa
	f = l1 + 3
q:
	b = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(b) <= 1119 {
		w = b<<1 + 22086816
		goto f
	}
	if b == 8254 {
		x = 65662
		goto d
	}
	if uint32(b+-8192) <= 4351 {
		w = b<<1 + 22072672
		goto f
	}
	if uint32(b-19968) <= 20991 {
		w = b<<1 + 22057824
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, _consts[35]))
	if uint32(b) < uint32(ab) {
		goto i
	}
	bc = *(*int32)(unsafe.Add(a, _consts[36]))
	if uint32(bc) <= uint32(b) {
		goto i
	}
	w = (b-ab)<<1 + 22139744
f:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	if ac != 0 {
		E = ac
		goto j
	}
r:
	if b <= 65292 {
		goto s
	}
	switch b - 65504 {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto v
	default:
	}
	if b != 65293 {
		goto w
	}
	e = 8541
a:
	if e != 0 {
		goto x
	}
	am = b
y:
	if am != 0 {
		goto k
	}
	if uint32(e) <= 127 {
		goto z
	}
	if uint32(e-160) <= 63 {
		goto A
	}
	if uint32(e) <= 37502 {
		goto B
	}
	if uint32(e) < 65536 {
		goto k
	}
	if uint32(d-c) < uint32(f) {
		goto C
	}
	v = c
	aY = d
D:
	bD = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bD != 1 {
		goto E
	}
	P = v
F:
	bG = e & 127
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(bG)
	n = aY
	o = P + 1
e:
	aZ = f - 1
	if aZ != 3 {
		C = C + 4
		c = o
		d = n
		f = aZ
		goto q
	}
	i = o
	j = n
o:
	if l3 == 0 {
		g = i
		h = j
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bK == 0 {
		g = i
		h = j
		goto b
	}
	if uint32(j-i) <= 2 {
		goto G
	}
	A = i
	a9 = j
H:
	bN = 66
	*(*uint8)(unsafe.Add(a, uint32(A)+2)) = uint8(bN)
	bO = 10267
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(bO)
	g = A + 3
	h = a9
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	return
n:
	R = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	S = 1
	T = p - R - 16
	U = int32(uint32(T) >> (uint(S) % 32))
	if uint32(l1) < uint32(U) {
		goto I
	}
	V = l1
J:
	W = V + T
	B = Fn9507(m, R, S, W, 17)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto c
	}
	if B == 0 {
		g = q
		h = p
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = B
	X = 16
	Y = B + X
	Z = Y + (q - bb) - X
	aa = W + Y
	goto p
I:
	V = U
	goto J
c:
	return
K:
	e = 8514
	goto a
l:
	e = al + 11553
	goto a
g:
	e = F
	goto a
d:
	y = 22140208
	z = 1
L:
	be = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if be == b {
		goto M
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(y+2))))
	if b == bf {
		al = z
		goto l
	}
	ag = z + 2
	if ag != 95 {
		y = y + 4
		z = ag
		goto L
	}
	k = 22140736
	l = 3
N:
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if bg != b {
		goto O
	}
	r = l - 3
h:
	ai = 65535
	aj = 94
	ak = base.I32_div_u_s(r&ai, aj)
	F = (r - ak*aj + ak<<8 + 31009) & ai
	goto g
j:
	ad = 65535
	ae = E & ad
	af = 32640
	if uint32((E+af)&ad) <= uint32(af) {
		x = ae
		goto d
	}
	F = ae
	goto g
i:
	D = b - 57344
	if 1879 < uint32(D) {
		goto r
	}
	bd = base.I32_div_u_s(D&65535, int32(94))
	E = bd*162 + D + 32545
	goto j
m:
	x = 0
	goto d
P:
	if b == 8741 {
		goto K
	}
	goto m
s:
	if b == 0 {
		goto Q
	}
	if b != 165 {
		goto P
	}
	x = 65628
	goto d
Q:
	e = b
	goto a
v:
	e = 8780
	goto a
u:
	e = 8562
	goto a
t:
	e = 8561
	goto a
w:
	if b != 65340 {
		goto m
	}
	e = 8512
	goto a
M:
	al = z - 1
	goto l
R:
	r = l - 1
	goto h
S:
	r = l - 2
	goto h
O:
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(k+2))))
	if b == bh {
		goto S
	}
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(k+4))))
	if b == bi {
		goto R
	}
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(k+6))))
	if b == bj {
		r = l
		goto h
	}
	ah = l + 4
	if ah != 379 {
		k = k + 8
		l = ah
		goto N
	}
	F = x
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	Fn3937(m, b, 2744, l2)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto c
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	n = bI
	o = bJ
	goto e
x:
	am = 0
	goto y
z:
	if uint32(d-c) < uint32(f) {
		goto T
	}
	s = c
	av = d
U:
	bm = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bm != 0 {
		goto V
	}
	H = s
W:
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(e)
	n = av
	o = H + 1
	goto e
T:
	an = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	ao = 1
	ap = d - an - 16
	aq = int32(uint32(ap) >> (uint(ao) % 32))
	if uint32(f) < uint32(aq) {
		goto X
	}
	ar = f
Y:
	as = ar + ap
	G = Fn9507(m, an, ao, as, 17)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto c
	}
	if G == 0 {
		g = c
		h = d
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = G
	at = 16
	au = G + at
	s = au + (c - bl) - at
	av = au + as
	goto U
X:
	ar = aq
	goto Y
V:
	bn = 66
	*(*uint8)(unsafe.Add(a, uint32(s)+2)) = uint8(bn)
	bo = 10267
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(bo)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 0
	H = s + 3
	goto W
A:
	if uint32(d-c) < uint32(f) {
		goto Z
	}
	t = c
	aE = d
aa:
	br = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if br != 2 {
		goto ab
	}
	J = t
ac:
	bu = e & 127
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(bu)
	n = aE
	o = J + 1
	goto e
Z:
	aw = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	ax = 1
	ay = d - aw - 16
	az = int32(uint32(ay) >> (uint(ax) % 32))
	if uint32(f) < uint32(az) {
		goto ad
	}
	aA = f
ae:
	aB = aA + ay
	I = Fn9507(m, aw, ax, aB, 17)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto c
	}
	if I == 0 {
		g = c
		h = d
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = I
	aC = 16
	aD = I + aC
	t = aD + (c - bq) - aC
	aE = aD + aB
	goto aa
ad:
	aA = az
	goto ae
ab:
	bs = 73
	*(*uint8)(unsafe.Add(a, uint32(t)+2)) = uint8(bs)
	bt = 10267
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(bt)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	J = t + 3
	goto ac
B:
	K = f + 1
	if uint32(d-c) < uint32(K) {
		goto af
	}
	u = c
	aN = d
ag:
	bx = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bx != 3 {
		goto ah
	}
	N = u
ai:
	aP = 8
	bA = e<<(uint(aP)%32) | int32(uint32(e&65280)>>(uint(aP)%32))
	*(*uint16)(unsafe.Add(a, uint32(N))) = uint16(bA)
	n = aN
	o = N + 2
	goto e
af:
	aF = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	aG = 1
	aH = d - aF - 16
	aI = int32(uint32(aH) >> (uint(aG) % 32))
	if uint32(K) < uint32(aI) {
		goto aj
	}
	aJ = K
ak:
	aK = aJ + aH
	L = Fn9507(m, aF, aG, aK, 17)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto c
	}
	if L == 0 {
		g = c
		h = d
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = L
	aL = 16
	aM = L + aL
	u = aM + (c - bw) - aL
	aN = aM + aK
	goto ag
aj:
	aJ = aI
	goto ak
ah:
	by = 66
	*(*uint8)(unsafe.Add(a, uint32(u)+2)) = uint8(by)
	bz = 9243
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(bz)
	aO = 3
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = aO
	N = u + aO
	goto ai
C:
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	aR = 1
	aS = d - aQ - 16
	aT = int32(uint32(aS) >> (uint(aR) % 32))
	if uint32(f) < uint32(aT) {
		goto al
	}
	aU = f
am:
	aV = aU + aS
	O = Fn9507(m, aQ, aR, aV, 17)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto c
	}
	if O == 0 {
		g = c
		h = d
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = O
	aW = 16
	aX = O + aW
	v = aX + (c - bC) - aW
	aY = aX + aV
	goto D
al:
	aU = aT
	goto am
E:
	bE = 74
	*(*uint8)(unsafe.Add(a, uint32(v)+2)) = uint8(bE)
	bF = 10267
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(bF)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 1
	P = v + 3
	goto F
G:
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	a1 = 1
	a2 = 3
	a3 = j - a0 - 16
	a4 = int32(uint32(a3) >> (uint(a1) % 32))
	if uint32(a4) <= uint32(a2) {
		goto an
	}
	a5 = a4
ao:
	a6 = a5 + a3
	Q = Fn9507(m, a0, a1, a6, 17)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto c
	}
	if Q == 0 {
		g = i
		h = j
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = Q
	a7 = 16
	a8 = Q + a7
	A = a8 + (i - bM) - a7
	a9 = a6 + a8
	goto H
an:
	a5 = a2
	goto ao
}
func Fn3741(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var r, w, s, a, n, t, k, x, F, h, y, G, H, c, z, I int32
	var A, J, o, B, p, C, v, i, j, K, L, N, O, D, e, f int32
	var E, g, d, u, q, l int32
	r = *(*int32)(unsafe.Add(b, uint32(l0)))
	w = *(*int32)(unsafe.Add(b, uint32(l1)))
	s = r + w
	if w == 0 {
		goto g
	}
	if uint32(l3) < 2 {
		goto h
	}
	a = l2
	n = r
i:
	t = n + 1
	k = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	x = base.I32_extend8_s(k)
	if 0 <= x {
		goto j
	}
	if uint32((x+95)&255) <= 62 {
		goto k
	}
	if t == s {
		goto l
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(n)+1)))
	h = n + 2
	y = 1
	G = int32(*(*uint16)(unsafe.Add(b, uint32(F<<(uint(y)%32))+uint32(_consts[37]))))
	H = int32(*(*uint16)(unsafe.Add(b, uint32(k<<(uint(y)%32))+uint32(_consts[38]))))
	c = G + H
	if uint32(c) <= 137 {
		goto m
	}
	if uint32(c-9400) <= 939 {
		goto n
	}
	if uint32(c-1128) <= 93 {
		goto o
	}
	if 7807 < uint32(c) {
		goto p
	}
e:
	L = int32(*(*uint16)(unsafe.Add(b, uint32(c<<1)+uint32(_consts[39]))))
	e = a
	f = L
b:
	if f != 0 {
		goto q
	}
	E = -1
r:
	*(*int32)(unsafe.Add(b, uint32(e))) = E
	g = e
	d = h
a:
	u = g + 4
	if uint32(s) <= uint32(d) {
		q = u
		l = d
		goto d
	}
	if uint32(u) < uint32(l2+l3<<2-4) {
		a = u
		n = d
		goto i
	}
	q = u
	l = d
d:
	*(*int32)(unsafe.Add(b, uint32(l0))) = l
	*(*int32)(unsafe.Add(b, uint32(l1))) = s - l
	return (q - l2) >> 2
g:
	q = l2
	l = r
	goto d
h:
	q = l2
	l = r
	goto d
j:
	*(*int32)(unsafe.Add(b, uint32(a))) = k
	g = a
	d = t
	goto a
k:
	*(*int32)(unsafe.Add(b, uint32(a))) = k + 65216
	g = a
	d = t
	goto a
l:
	*(*int32)(unsafe.Add(b, uint32(a))) = -1
	q = a + 4
	l = s
	goto d
s:
	e = a
	f = p | 65536
	goto b
t:
	e = a
	f = o | 65536
	goto b
p:
	if uint32(c-8272) <= 375 {
		goto u
	}
	if uint32(c-10716) <= 387 {
		goto v
	}
	if uint32(c-8836) <= 1879 {
		goto w
	}
	if uint32(k-253) < 3 {
		goto f
	}
	if k == 160 {
		goto f
	}
	if k != 128 {
		D = h
		goto x
	}
f:
	D = t
x:
	*(*int32)(unsafe.Add(b, uint32(a))) = -1
	g = a
	d = D
	goto a
m:
	switch c - 31 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	case 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48:
		goto e
	case 29:
		goto B
	case 49:
		goto C
	case 50:
		goto D
	default:
	}
	if c != 137 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = 65506
	g = a
	d = h
	goto a
D:
	*(*int32)(unsafe.Add(b, uint32(a))) = 65505
	g = a
	d = h
	goto a
C:
	*(*int32)(unsafe.Add(b, uint32(a))) = 65504
	g = a
	d = h
	goto a
B:
	*(*int32)(unsafe.Add(b, uint32(a))) = 65293
	g = a
	d = h
	goto a
A:
	*(*int32)(unsafe.Add(b, uint32(a))) = 8741
	g = a
	d = h
	goto a
z:
	*(*int32)(unsafe.Add(b, uint32(a))) = 65374
	g = a
	d = h
	goto a
y:
	*(*int32)(unsafe.Add(b, uint32(a))) = 65340
	g = a
	d = h
	goto a
n:
	if uint32(c) <= 9670 {
		goto E
	}
	if 375 < uint32(c-9964) {
		goto F
	}
	if c == 10064 {
		goto G
	}
	if uint32(c-10150) <= 8 {
		goto H
	}
	if c == 10231 {
		goto I
	}
	if c == 10288 {
		goto J
	}
	p = int32(*(*uint16)(unsafe.Add(b, uint32(c<<1)+uint32(_consts[34]))))
	if 61440 < uint32(p) {
		goto s
	}
	if 57344 < uint32(p) {
		goto K
	}
	C = p
L:
	v = C
M:
	if v != 0 {
		e = a
		f = v
		goto b
	}
F:
	e = a
	f = c + 48508
	goto b
c:
	*(*int32)(unsafe.Add(b, uint32(a))) = j
	e = a + 4
	f = i
	goto b
N:
	i = 127482
	j = 127479
	goto c
E:
	switch c - 9408 {
	case 0:
		i = 127480
		j = 127466
		goto c
	case 1:
		goto N
	default:
	}
	if uint32(c-9541) <= 5 {
		goto O
	}
	if c == 9660 {
		goto P
	}
	o = int32(*(*uint16)(unsafe.Add(b, uint32(c<<1)+uint32(_consts[40]))))
	if 61440 < uint32(o) {
		goto t
	}
	if 57344 < uint32(o) {
		goto Q
	}
	B = o
R:
	v = B
	goto M
O:
	z = c << 1
	I = int32(*(*int8)(unsafe.Add(b, uint32(z)+uint32(_consts[41]))))
	A = 127397
	J = int32(*(*int8)(unsafe.Add(b, uint32(z)+uint32(_consts[42]))))
	i = I + A
	j = J + A
	goto c
P:
	i = 8419
	j = 35
	goto c
Q:
	B = o | 983040
	goto R
G:
	i = 127477
	j = 127471
	goto c
H:
	i = 8419
	j = c - 10101
	goto c
I:
	i = 127480
	j = 127482
	goto c
J:
	i = 8419
	j = 48
	goto c
K:
	C = p | 983040
	goto L
o:
	K = int32(*(*uint16)(unsafe.Add(b, uint32(c<<1)+uint32(_consts[43]))))
	e = a
	f = K
	goto b
u:
	N = int32(*(*uint16)(unsafe.Add(b, uint32(c<<1)+uint32(_consts[44]))))
	e = a
	f = N
	goto b
v:
	O = int32(*(*uint16)(unsafe.Add(b, uint32(c<<1)+uint32(_consts[45]))))
	e = a
	f = O
	goto b
w:
	e = a
	f = c + 48508
	goto b
q:
	E = f
	goto r
}
func Fn4252(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ac, a7, d, ad, a8, a9, ba, bb, ae, af, ag, ah, ai, y, r, bc int32
	var bd, z, s, A, aj, be, bf, ak, bg, al, am, an, bh, bi, ao, t int32
	var ap, bj, aq, bk, bl, ar, bm, bn, as, h, bo, B, at, bp, bq, br int32
	var bs, au, u, C, bt, bu, bv, bw, bx, av, by, bz, bA, aw, bB, bC int32
	var bD, bE, bF, bG, bH, bI, bJ, D, bK, E, bL, bM, bN, bO, bP, bQ int32
	var bR, bS, bT, bU, bV, b, bW, bX, w, ax, bY, bZ, F, ay, b0, G int32
	var H, az, b1, b2, i, b3, j, aA, b4, aB, b5, b6, I, aC, b7, aD int32
	var J, e, b8, K, aE, b9, ca, cb, cc, aF, L, cd, k, ce, cf, aG int32
	var g, cg, aH, ch, x, ci, cj, N, ck, aI, O, P, Q, aJ, aK, aL int32
	var R, aM, S, T, aN, cl, U, aO, aP, aQ, cm, aR, aS, cn, V, co int32
	var cp, cq, l, cr, cs, aT, aU, aV, f, ct, n, cu, aW, W, cv, p int32
	var aX, cw, aY, cx, cy, X, aZ, cz, a0, Y, c, cA, Z, a1, cB, cC int32
	var cD, cE, a2, cF, a3, aa, a4, cG, o, a5, v, cH, cI, cJ, a6, cK int32
	var cL, cM, cN, cO, cP, cQ, q, cR, ab int32
	var cS, cT int64
	var cU, cV float64
	ac = 0
	a7 = m.G0
	d = a7 - 48
	m.G0 = d
	ad = *(*int32)(unsafe.Add(a, _consts[46]))
	a8 = *(*int32)(unsafe.Add(a, _consts[47]))
	if a8 != 0 {
		goto u
	}
v:
	a9 = *(*int32)(unsafe.Add(a, _consts[48]))
	ba = *(*int32)(unsafe.Add(a, _consts[49]))
	Fn9420(m, l0, a9, ba)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	if ae == 0 {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if af == 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	ah = ag + ae<<4
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	y = ag
	r = ai
w:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(r)+24)))
	if bc == 145 {
		goto x
	}
	am = y
y:
	an = r + 28
	if uint32(an) < uint32(ai+af*28) {
		y = am
		r = an
		goto w
	}
d:
	*(*int32)(unsafe.Add(a, _consts[46])) = ad
	Fn4234(m)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, _consts[50]))
	ao = bi + 24
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if ap == 0 {
		goto z
	}
	aq = ap
A:
	bk = *(*int32)(unsafe.Add(a, uint32(ao)))
	bl = *(*int32)(unsafe.Add(a, _consts[51]))
	ar = bl ^ aq
	bm = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	bn = base.I32_rem_u_s(ar, bm)
	as = *(*int32)(unsafe.Add(a, uint32(bk+bn<<2)))
	if as != 0 {
		goto B
	}
C:
	u = 0
k:
	if u == 0 {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(C)+264)))
	if bt != 0 {
		goto l
	}
	if l1 == 0 {
		goto m
	}
	bu = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if bu == 1 {
		goto D
	}
E:
	Fn4253(m, l1, u)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
m:
	Fn4233(m)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	Fn4173(m, l0, 1)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	q = C
c:
	cR = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(cR)
	ab = q
n:
	m.G0 = d + 48
	return ab
u:
	*(*int32)(unsafe.Add(a, _consts[46])) = ad | 4096
	goto v
a:
	return 0
x:
	bd = *(*int32)(unsafe.Add(a, uint32(r)+4))
	z = *(*int32)(unsafe.Add(a, uint32(bd)+16))
	s = y
F:
	A = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if A == z {
		goto o
	}
	aj = *(*int32)(unsafe.Add(a, uint32(A)+12))
	be = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if aj == be {
		goto G
	}
H:
	ak = s + 16
	if uint32(ak) < uint32(ah) {
		s = ak
		goto F
	}
	goto d
I:
	bg = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(s+12))) = bg
	al = s + 16
	if uint32(ah) <= uint32(al) {
		goto d
	}
	am = al
	goto y
o:
	goto I
G:
	bf = Fn28009(m, A+16, z+16, aj)
	a = m.M
	if bf == 0 {
		goto o
	}
	goto H
l:
	av = *(*int32)(unsafe.Add(a, _consts[50]))
	by = *(*int32)(unsafe.Add(a, uint32(av)+32))
	bz = *(*int32)(unsafe.Add(a, uint32(av)+36))
	if by == bz {
		goto J
	}
	Fn4235(m)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	D = Fn4211(m, l0, 1)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	E = Fn4227(m, D)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[53])) = E
	if E == 0 {
		goto K
	}
	if D != 0 {
		goto L
	}
M:
	Fn11323(m, 25545976)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	b = Fn4226(m, l0, 1)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	Fn11320(m, 25545976)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if w == 0 {
		F = ac
		goto p
	}
	ax = w + 16
	bY = Fn28030(m, ax, 8621089)
	a = m.M
	if bY == 0 {
		F = ac
		goto p
	}
	bZ = Fn28030(m, ax, 9215678)
	a = m.M
	F = base.B2i32(bZ == 0)
p:
	*(*uint8)(unsafe.Add(a, uint32(b)+265)) = uint8(F)
	ay = *(*int32)(unsafe.Add(a, uint32(b)+284))
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	G = ay + b0
	H = *(*int32)(unsafe.Add(a, _consts[53]))
	if G != H {
		goto N
	}
	i = w
O:
	b3 = *(*int32)(unsafe.Add(a, _consts[50]))
	j = b3 + 24
	aA = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if aA == 0 {
		goto P
	}
	aB = aA
Q:
	b5 = *(*int32)(unsafe.Add(a, uint32(j)))
	b6 = *(*int32)(unsafe.Add(a, _consts[51]))
	I = b6 ^ aB
	aC = *(*int32)(unsafe.Add(a, uint32(j)+12))
	b7 = base.I32_rem_u_s(I, aC)
	aD = b5 + b7<<2
	J = *(*int32)(unsafe.Add(a, uint32(aD)))
	if J != 0 {
		goto R
	}
S:
	L = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if aC != L {
		goto T
	}
	aG = 0
U:
	g = aG
q:
	if g == 0 {
		goto b
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)))
	aH = 16
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cg + aH
	Fn4144(m, 3, 9262880, d+aH)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if l1 == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if 7 <= uint32(x) {
		goto V
	}
W:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if N == l1 {
		goto b
	}
	ck = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if x == ck {
		goto X
	}
Y:
	T = *(*int32)(unsafe.Add(a, _consts[54]))
	if T == 0 {
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if aN <= 0 {
		goto f
	}
	cl = *(*int32)(unsafe.Add(a, uint32(T)))
	U = cl
	aO = aN
Z:
	aP = *(*int32)(unsafe.Add(a, uint32(U)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	if uint32(l1) < uint32(aQ) {
		goto r
	}
	cm = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	if uint32(aQ+cm) <= uint32(l1) {
		goto r
	}
	aS = 1
aa:
	if aS != 0 {
		f = l1
		goto g
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = cn + 1
	V = Fn4243(m, l1)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if l1 == V {
		goto ab
	}
	if V == 0 {
		goto s
	}
	f = V
g:
	ct = *(*int32)(unsafe.Add(a, _consts[50]))
	n = ct + 24
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if cu != 1 {
		p = g
		goto ac
	}
	aW = g
ad:
	W = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(W)+16)))
	if cv != 0 {
		aW = W
		goto ad
	}
	p = W
ac:
	aX = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aX == 0 {
		goto ae
	}
	aY = aX
af:
	cx = *(*int32)(unsafe.Add(a, uint32(n)))
	cy = *(*int32)(unsafe.Add(a, _consts[51]))
	X = cy ^ aY
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cz = base.I32_rem_u_s(X, aZ)
	a0 = cx + cz<<2
	Y = *(*int32)(unsafe.Add(a, uint32(a0)))
	if Y != 0 {
		goto ag
	}
ah:
	aa = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if aZ != aa {
		goto ai
	}
	a5 = 0
aj:
	v = a5
e:
	if v != 0 {
		goto ak
	}
	Fn4144(m, 4, 9289746, 0)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, _consts[54]))
	a6 = 1
	*(*uint8)(unsafe.Add(a, uint32(cJ)+16)) = uint8(a6)
	Fn4241(m, a6)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
b:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+288))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = (cM + 7) & -8
	Fn4233(m)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, _consts[47]))
	if cO == 0 {
		q = b
		goto c
	}
	Fn4179(m, b, 1)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if cQ != 1 {
		q = b
		goto c
	}
	q = b
	goto c
z:
	bj = Fn11774(m, t)
	a = m.M
	aq = bj
	goto A
B:
	h = as
al:
	bo = *(*int32)(unsafe.Add(a, uint32(h)))
	if bo != ar {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if t != B {
		goto am
	}
an:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if br != 1 {
		goto ao
	}
	bs = *(*int32)(unsafe.Add(a, uint32(h)+12))
	u = bs
	goto k
h:
	au = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if au != 0 {
		h = au
		goto al
	}
	goto C
am:
	at = *(*int32)(unsafe.Add(a, uint32(B)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if at != bp {
		goto h
	}
	bq = Fn28009(m, B+16, t+16, at)
	a = m.M
	if bq != 0 {
		goto h
	}
	goto an
ao:
	u = h
	goto k
D:
	cS = *(*int64)(unsafe.Add(a, uint32(l0)+256))
	cT = *(*int64)(unsafe.Add(a, uint32(C)+256))
	if cS != cT {
		goto m
	}
	goto E
J:
	Fn4144(m, 4, 9289746, 0)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, _consts[54]))
	bB = 1
	*(*uint8)(unsafe.Add(a, uint32(aw)+16)) = uint8(bB)
	cU = *(*float64)(unsafe.Add(a, _consts[56]))
	bC = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	bD = *(*int32)(unsafe.Add(a, _consts[57]))
	if base.F64_le(cU, base.F64_div(base.F64_convert_i32_u(bC), base.F64_convert_i32_s(bD))) != 0 {
		goto ap
	}
aq:
	Fn4233(m)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, _consts[47]))
	if bG == 0 {
		goto ar
	}
	bH = Fn4254(m, l0)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	q = bH
	goto c
ap:
	Fn4242(m, 1)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto aq
ar:
	ab = l0
	goto n
K:
	Fn11320(m, 25545976)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	cV = *(*float64)(unsafe.Add(a, _consts[56]))
	bN = *(*int32)(unsafe.Add(a, _consts[54]))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	bP = *(*int32)(unsafe.Add(a, _consts[57]))
	if base.F64_le(cV, base.F64_div(base.F64_convert_i32_u(bO), base.F64_convert_i32_s(bP))) != 0 {
		goto as
	}
at:
	Fn4233(m)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, _consts[47]))
	if bS == 0 {
		goto au
	}
	bT = Fn4254(m, l0)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	q = bT
	goto c
as:
	Fn4242(m, 0)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto at
au:
	ab = l0
	goto n
L:
	base.MemoryFill(m, E, int32(0), D)
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ay
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = w + 16
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = H
	if uint32(G) < uint32(H) {
		goto av
	}
	az = 2
aw:
	Fn4144(m, az, 9303638, d+32)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b)))
	i = b2
	goto O
av:
	az = 1
	goto aw
P:
	b4 = Fn11774(m, i)
	a = m.M
	aB = b4
	goto Q
R:
	e = J
ax:
	b8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if b8 != I {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if i != K {
		goto ay
	}
az:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if cb == 1 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	g = e
	goto q
i:
	aF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aF != 0 {
		e = aF
		goto ax
	}
	goto S
ay:
	aE = *(*int32)(unsafe.Add(a, uint32(K)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if aE != b9 {
		goto i
	}
	ca = Fn28009(m, K+16, i+16, aE)
	a = m.M
	if ca != 0 {
		goto i
	}
	goto az
aA:
	cc = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(cc)+12)) = b
	g = e
	goto q
T:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = L + 1
	cd = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = cd + L*20
	ce = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = ce + 1
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = J
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(cf)
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(k))) = I
	*(*int32)(unsafe.Add(a, uint32(aD))) = k
	aG = k
	goto U
V:
	ci = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cj = *(*int32)(unsafe.Add(a, uint32(l1+19)))
	if ci^1918986352|(cj^791624306) == 0 {
		goto b
	}
	goto W
X:
	aI = 16
	O = 0
	if x == O {
		S = O
		goto t
	}
	P = N + aI
	Q = l1 + aI
	aJ = x
aB:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if aK == aL {
		goto aC
	}
	S = aK - aL
t:
	if S == 0 {
		goto b
	}
	goto Y
aC:
	R = 1
	aM = aJ - R
	if aM != 0 {
		P = P + R
		Q = Q + R
		aJ = aM
		goto aB
	}
	S = O
	goto t
s:
	Fn4241(m, 0)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	goto b
f:
	aS = 0
	goto aa
r:
	aR = aO - 1
	if aR != 0 {
		U = U + 4
		aO = aR
		goto Z
	}
	goto f
ab:
	cp = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = cp - 1
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = Fn4227(m, cq&-8+24)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if l == 0 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(l))) = 369367187458
	cs = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = cs
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aT
	aU = aT + 1
	if aU == 0 {
		f = l
		goto g
	}
	aV = 16
	base.MemoryCopy(m, l+aV, l1+aV, aU)
	f = l
	goto g
ae:
	cw = Fn11774(m, f)
	a = m.M
	aY = cw
	goto af
ag:
	c = Y
aD:
	cA = *(*int32)(unsafe.Add(a, uint32(c)))
	if cA != X {
		goto j
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f != Z {
		goto aE
	}
aF:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if cD == 1 {
		goto aG
	}
	if p != 0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	v = c
	goto e
j:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a3 != 0 {
		c = a3
		goto aD
	}
	goto ah
aE:
	a1 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if a1 != cB {
		goto j
	}
	cC = Fn28009(m, Z+16, f+16, a1)
	a = m.M
	if cC != 0 {
		goto j
	}
	goto aF
aG:
	if p == 0 {
		cE = *(*int32)(unsafe.Add(a, uint32(c)+12))
		*(*int32)(unsafe.Add(a, uint32(cE)+12)) = g
		v = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	v = c
	goto e
aH:
	a2 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(a2)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	cF = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = cF - a2
	v = c
	goto e
ai:
	a4 = 1
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aa + a4
	cG = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = cG + aa*20
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = Y
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(a4)
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(o))) = X
	*(*int32)(unsafe.Add(a, uint32(a0))) = o
	a5 = o
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(d))) = l1 + 16
	Fn4144(m, 3, 9262807, d)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4502(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var J, aT, K, aU, c, aV, i, f, r, L, N, O, aW, P, Q, R int32
	var S, T, s, U, V, W, X, aX, Y, t, Z, u, aa, aY, aZ, v int32
	var w, a0, ab, x, ac, j, k, a1, ad, a2, a3, ae, y, af, z, l int32
	var a4, ag, a5, a6, e, n, ah, a7, a8, a9, ai, ba, aj, bb, ak, al int32
	var o, bc, bd, am, A, B, be, bf, an, b, bg, bh, bi, bj, bk, bl int32
	var bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, d, bz, bA int32
	var bB, bC, p, bD, bE, bF, ao, ap, bG, C, D, aq, bH, E, ar, bI int32
	var bJ, bK, as, bL, bM, bN, F, bO, bP, at, bQ, bR, bS, au, bT, av int32
	var bU, aw, bV, ax, bW, bX, ay, bY, bZ, az, b0, b1, b2, b3, aA, aB int32
	var b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, aC, cg, ch, ci int32
	var cj, g, ck, cl, aD, cm, q, h, G, aE, aF, aG, cn, aH, aI, aJ int32
	var aK, aL, H, aM, aN, aO, aP, co, aQ, I, aR, aS int32
	_ = aY
	J = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	if aT&12 == 4 {
		goto q
	}
	if l2 != 6 {
		goto b
	}
	if J == 0 {
		goto b
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if cg&-2147418113 != 5 {
		goto b
	}
	ch = Fn11668(m, l1)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = 2
	Fn11805(m, l1)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	g = Fn9464(m)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	cl = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(cl)
	if ch != 0 {
		goto r
	}
	aD = 102
s:
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(aD)
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
b:
	return 1
t:
	cm = *(*int32)(unsafe.Add(a, uint32(l)))
	q = cm + 17
f:
	h = q + 1
	G = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	aE = G & 255
	if aE == 32 {
		q = h
		goto f
	}
	if 4294967290 < uint32(G-14) {
		q = h
		goto f
	}
	aF = 1
	switch aE - 43 {
	case 0:
		aG = aF
		goto g
	default:
	case 2:
		goto u
	}
	aH = h - 1
	aI = G
	aJ = aF
v:
	aK = 0
	aL = aI - 48
	if uint32(aL) <= 9 {
		goto w
	}
	I = aK
x:
	if aJ != 0 {
		goto y
	}
	aR = I
z:
	aS = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = aR - aS
	return aS
q:
	if J == 0 {
		goto b
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
	default:
		goto b
	case 6:
		goto C
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if an == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bg == 0 {
		goto D
	}
E:
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if bw < 0 {
		goto b
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if bx == 10 {
		goto F
	}
	d = l1
G:
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+52)))
	if bz != 3 {
		goto c
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if bA != 9 {
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, _consts[58]))
	bC = *(*int32)(unsafe.Add(a, _consts[59]))
	p = Fn11512(m, d, 8702188, bB, bC)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if p != 0 {
		goto H
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Fn4470(m, bQ, l0, 7, 9178067, 0, 8977092, 587)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	return 0
A:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ah = 0
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if a7&4 != 0 {
		goto I
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+(bb|n)<<2)))
	if ak == -1 {
		A = ah
		goto d
	}
	al = ak
J:
	o = al + aj
	bc = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if bc != n {
		goto h
	}
	bd = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if bd != 0 {
		goto h
	}
	B = o
i:
	if B != 0 {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Fn4470(m, be, l0, 0, 9187770, 8922321, 8977092, 514)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	return 0
C:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if c == 0 {
		goto b
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if aV == 36 {
		goto K
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if u != 0 {
		goto L
	}
	ag = c
M:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Fn4470(m, a5, l0, 0, 9187770, ag+16, 8977092, 502)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	return 0
B:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if K == 0 {
		goto b
	}
	Fn9443(m, K)
	a = m.M
	aU = m.ExcPending
	if aU == 0 {
		return 1
	}
a:
	return 0
K:
	i = c + 17
j:
	f = i + 1
	r = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	L = r & 255
	if L == 32 {
		i = f
		goto j
	}
	if 4294967290 < uint32(r-14) {
		i = f
		goto j
	}
	N = 1
	switch L - 43 {
	case 0:
		O = N
		goto k
	default:
	case 2:
		goto N
	}
	P = f - 1
	Q = r
	R = N
O:
	S = 0
	T = Q - 48
	if uint32(T) <= 9 {
		goto P
	}
	t = S
Q:
	if R != 0 {
		goto R
	}
	Z = t
S:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = Z
	return 1
k:
	aW = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	P = f
	Q = aW
	R = O
	goto O
N:
	O = 0
	goto k
P:
	s = P + 1
	U = T
	V = S
T:
	W = 10
	X = V*W - U
	aX = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	Y = aX - 48
	if uint32(Y) < uint32(W) {
		s = s + 1
		U = Y
		V = X
		goto T
	}
	t = X
	goto Q
R:
	Z = 0 - t
	goto S
L:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aa == 0 {
		goto U
	}
	v = aa
V:
	w = *(*int32)(unsafe.Add(a, uint32(u)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(w+(a0|v)<<2)))
	if ab == -1 {
		goto W
	}
	x = ab + w
	ac = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if ac == c {
		z = x
		goto l
	}
	j = x
	k = ac
X:
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if a1 != v {
		goto e
	}
	if k == 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(k)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ad != a2 {
		goto e
	}
	a3 = Fn28009(m, k+16, c+16, ad)
	a = m.M
	if a3 == 0 {
		z = j
		goto l
	}
e:
	ae = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if ae == -1 {
		goto Y
	}
	y = ae + w
	af = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if af != c {
		j = y
		k = af
		goto X
	}
	z = y
l:
	l = z
m:
	if l != 0 {
		goto t
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ag = a4
	goto M
U:
	aY = Fn11774(m, c)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = aZ
	goto V
W:
	l = 0
	goto m
Y:
	l = 0
	goto m
d:
	B = A
	goto i
I:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(n) < uint32(a8) {
		goto Z
	}
aa:
	B = 0
	goto i
Z:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ai = a9 + n<<4
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+8)))
	if ba != 0 {
		A = ai
		goto d
	}
	goto aa
ab:
	A = ah
	goto d
h:
	am = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if am != -1 {
		al = am
		goto J
	}
	goto ab
D:
	bh = *(*int32)(unsafe.Add(a, uint32(an)+24))
	bi = Fn9498(m, bh, 4)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bi
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+24))
	bm = Fn9498(m, bl, 4)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bm
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+24))
	bq = Fn9498(m, bp, 4)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bq
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+24))
	bu = Fn9498(m, bt, 4)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bu
	goto E
F:
	by = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = by + 8
	goto G
c:
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+52)))
	if bT == 0 {
		goto n
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch av - 1 {
	case 0:
		goto n
	case 1, 2:
		goto ac
	default:
	case 5:
		goto ad
	}
	Fn11647(m, d)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
ad:
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aA = 2
	aB = b3 << (uint(aA) % 32)
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	b5 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(aB+b4))) = b5 + 16
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	b7 = *(*int32)(unsafe.Add(a, uint32(d)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	*(*int32)(unsafe.Add(a, uint32(b6+aB))) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(b9+ca<<(uint(aA)%32)))) = 0
o:
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+52)))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(cc+cd<<2))) = 0
	if cb != 3 {
		goto b
	}
	ce = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aC = 1
	*(*int32)(unsafe.Add(a, uint32(ce+cf<<2))) = aC
	return aC
p:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = au
	goto c
ae:
	bS = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(d))) = bS
	au = 6
	goto p
H:
	bE = *(*int32)(unsafe.Add(a, uint32(p)))
	if bE == 22762416 {
		goto af
	}
	F = Fn9257(m, p, -1)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if F == 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(F)+4)))
	if bP&64 != 0 {
		goto ag
	}
	at = 262
ah:
	au = at
	goto p
af:
	bF = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if ao == 0 {
		goto ai
	}
	C = ao
aj:
	D = *(*int32)(unsafe.Add(a, uint32(bF)+24))
	aq = 8
	*(*int32)(unsafe.Add(a, uint32(C))) = int32(uint32((D^base.I32_rotr(D, int32(16)))&-16711936)>>(uint(aq)%32)) ^ base.I32_rotr(D, aq)
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	E = 2
	ar = bH << (uint(E) % 32)
	bI = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(ar+bI))) = 4
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	as = 1
	*(*int32)(unsafe.Add(a, uint32(bJ+bK<<(uint(E)%32)))) = as
	bL = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(bL+ar))) = C
	bM = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(bM+bN<<(uint(E)%32)))) = 26
	return as
ai:
	ap = Fn9498(m, 1, 4)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = ap
	C = ap
	goto aj
ag:
	at = 6
	goto ah
ac:
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ay = bX << 2
	bY = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(ay+bY))) = 1
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if av == 3 {
		goto ak
	}
	az = 8773055
al:
	*(*int32)(unsafe.Add(a, uint32(bZ+ay))) = az
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(b0+b1<<2))) = 0
	goto o
n:
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aw = bU << 2
	bV = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(aw+bV))) = ax
	bW = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(bW+aw))) = ax
	goto o
ak:
	az = 8496096
	goto al
r:
	aD = 116
	goto s
g:
	cn = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	aH = h
	aI = cn
	aJ = aG
	goto v
u:
	aG = 0
	goto g
w:
	H = aH + 1
	aM = aL
	aN = aK
am:
	aO = 10
	aP = aN*aO - aM
	co = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	aQ = co - 48
	if uint32(aQ) < uint32(aO) {
		H = H + 1
		aM = aQ
		aN = aP
		goto am
	}
	I = aP
	goto x
y:
	aR = 0 - I
	goto z
}
func Fn4528(m *base.Module, l0 int32) {
	a := m.M
	var W, q, d, X, w, Y, Z, aa, ab, e, ac, x, ad, ae, af, y int32
	var b, ag, z, ah, ai, v, aj, ak, o, A, al, B, am, an, f, ao int32
	var C, ap, aq, ar, r, as, g, at, D, au, av, aw, ax, h, ay, E int32
	var az, aA, aB, s, aC, i, aD, F, aE, aF, aG, aH, j, aI, G, aJ int32
	var aK, aL, t, aM, k, aN, H, aO, aP, aQ, aR, I, J, c, aS, K int32
	var aT, aU, aV, p, L, aW, N, aX, aY, l, aZ, O, a0, a1, a2, u int32
	var a3, n, a4, P, a5, a6, a7, a8, Q int32
	var R, S, T, U, V int64
	_, _ = aj, aU
	W = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if W != 0 {
		goto n
	}
o:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if y != 0 {
		goto p
	}
q:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if J != 0 {
		goto r
	}
s:
	return
n:
	q = l0 + 28
	d = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if d == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	w = X - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w == 0 {
		goto t
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if Z&-1008 != 0 {
		goto c
	}
	Fn11215(m, d)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
c:
	Fn9628(m, q)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if e == 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	x = ac - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x == 0 {
		goto u
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ae&-1008 != 0 {
		goto d
	}
	Fn11215(m, e)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 0
	R = 0
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(q))) = R
	goto o
t:
	Fn11600(m, d)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		goto c
	}
a:
	return
u:
	Fn11600(m, e)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto d
p:
	b = y
v:
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ag
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z != 0 {
		goto w
	}
x:
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	A = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if A&64 != 0 {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	B = al - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = B
	if B != 0 {
		goto e
	}
	if A&128 != 0 {
		goto y
	}
	Fn9443(m, o)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
e:
	an = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if an != 0 {
		goto z
	}
A:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ax != 0 {
		goto B
	}
C:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aH != 0 {
		goto D
	}
E:
	Fn9443(m, b)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if I != 0 {
		b = I
		goto v
	}
	goto q
w:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+4))
	v = 0
	aj = Fn20162(m, z, ah+16, ai, 1, b, v, v, v)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto x
y:
	Fn28045(m, o)
	a = m.M
	goto e
z:
	f = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if f == 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	C = ao - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	if C == 0 {
		goto F
	}
	aq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aq&-1008 != 0 {
		goto f
	}
	Fn11215(m, f)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
f:
	r = b + 12
	Fn9628(m, r)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if g == 0 {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	D = at - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	if D == 0 {
		goto G
	}
	av = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if av&-1008 != 0 {
		goto g
	}
	Fn11215(m, g)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 0
	S = 0
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(r))) = S
	goto A
F:
	Fn11600(m, f)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto f
G:
	Fn11600(m, g)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto g
B:
	h = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if h == 0 {
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	E = ay - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	if E == 0 {
		goto H
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aA&-1008 != 0 {
		goto h
	}
	Fn11215(m, h)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
h:
	s = b + 32
	Fn9628(m, s)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if i == 0 {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(i)))
	F = aD - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	if F == 0 {
		goto I
	}
	aF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aF&-1008 != 0 {
		goto i
	}
	Fn11215(m, i)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = 0
	T = 0
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(s))) = T
	goto C
H:
	Fn11600(m, h)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto h
I:
	Fn11600(m, i)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto i
D:
	j = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if j == 0 {
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	G = aI - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = G
	if G == 0 {
		goto J
	}
	aK = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aK&-1008 != 0 {
		goto j
	}
	Fn11215(m, j)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
j:
	t = b + 52
	Fn9628(m, t)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if k == 0 {
		goto k
	}
	aN = *(*int32)(unsafe.Add(a, uint32(k)))
	H = aN - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = H
	if H == 0 {
		goto K
	}
	aP = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aP&-1008 != 0 {
		goto k
	}
	Fn11215(m, k)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
k:
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = 0
	U = 0
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(t))) = U
	goto E
J:
	Fn11600(m, j)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto j
K:
	Fn11600(m, k)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto k
r:
	c = J
L:
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aS
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	if K != 0 {
		goto M
	}
N:
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if L&64 != 0 {
		goto l
	}
	aW = *(*int32)(unsafe.Add(a, uint32(p)))
	N = aW - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = N
	if N != 0 {
		goto l
	}
	if L&128 != 0 {
		goto O
	}
	Fn9443(m, p)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
l:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aY != 0 {
		goto P
	}
Q:
	Fn9443(m, c)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if Q != 0 {
		c = Q
		goto L
	}
	goto s
M:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = Fn20179(m, K, aT+16, c, 0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto N
O:
	Fn28045(m, p)
	a = m.M
	goto l
P:
	l = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if l == 0 {
		goto m
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l)))
	O = aZ - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	if O == 0 {
		goto R
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if a1&-1008 != 0 {
		goto m
	}
	Fn11215(m, l)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
m:
	u = c + 8
	Fn9628(m, u)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if n == 0 {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(n)))
	P = a4 - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	if P == 0 {
		goto S
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if a6&-1008 != 0 {
		goto b
	}
	Fn11215(m, n)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 0
	V = 0
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(u))) = V
	goto Q
R:
	Fn11600(m, l)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto m
S:
	Fn11600(m, n)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5338(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var f, aP, b, r, aQ, s, aR, aS, S, T, aT, U, V, t, aU, i int32
	var W, X, Y, aV, g, Z, u, aa, ab, ac, aW, j, k, l, n, aX int32
	var aY, c, v, d, aZ, ad, a0, w, ae, x, a1, h, af, y, z, ag int32
	var a2, ah, a3, ai, A, aj, B, a4, ak, C, D, al, a5, am, a6, an int32
	var E, ao, F, a7, ap, G, H, aq, a8, ar, a9, as, I, at, J, au int32
	var ba, K, av, aw, ax, ay, az, aA, aB, aC, aD, aE, L, N, O, o int32
	var P, Q, R, bb, bc, bd, be, aF, bf, aG, bg, p, aH, bh, bi, aI int32
	var bj, bk, bl, aJ, bm, bn, bo, aK, bp, aL, bq, br, q, aM, bs, bt int32
	var aN, bu, bv, bw, bx, aO, by, bz, bA, bB, e int32
	f = 0
	aP = m.G0
	b = aP - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(f)
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(r-5) <= 4294967292 {
		goto s
	}
	s = l0 + 48
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aR == 6 {
		goto t
	}
	S = 1
	T = Fn9547(m, s, S)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if T != 0 {
		U = T
		goto j
	}
	j = s
	k = 4
	l = S
	n = 9
c:
	Fn9530(m, n, l, 0, k, j)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	e = -1
b:
	m.G0 = b + 32
	return e
e:
	bb = Fn28022(m, l2)
	a = m.M
	Fn5445(m, b+16, N+P, l2, bb)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	Fn5486(m, b+16, U, l1, l5)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	Fn5481(m, b+16, L)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if aF != 0 {
		goto u
	}
v:
	if Q != 0 {
		goto f
	}
	Fn5446(m, b+16, 9039775, 7)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if aL == 0 {
		goto f
	}
	bq = *(*int32)(unsafe.Add(a, uint32(o)+8))
	br = *(*int32)(unsafe.Add(a, uint32(o)+16))
	q = br
	aM = aL
w:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(q+8))))
	switch bs {
	case 0:
		goto k
	default:
		aN = q
	case 10:
		goto x
	}
y:
	bu = Fn5336(m, b+16, aN)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu != -1 {
		goto k
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9443(m, bw)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	e = -1
	goto b
l:
	aE = 0
	L = az
	N = aA
	O = aE
	o = aD
	P = aE
	Q = aB
	R = aC
	goto e
m:
	ay = 1
	az = aw
	aA = ax
	aB = ay
	aC = ay
	aD = 0
	goto l
n:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if a1 != 3 {
		goto g
	}
	h = c + 16
	af = 9077018
	if h == af {
		goto z
	}
	y = h
	z = af
	ag = 3
A:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+uint32(_consts[61]))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+uint32(_consts[61]))))
	if ah == ai {
		goto B
	}
	B = ah - ai
o:
	if B == 0 {
		goto h
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if a4 != 3 {
		goto g
	}
	ak = 9074689
	if h == ak {
		goto C
	}
	C = h
	D = ak
	al = 3
D:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+uint32(_consts[61]))))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+uint32(_consts[61]))))
	if am == an {
		goto E
	}
	F = am - an
p:
	if F == 0 {
		goto h
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if a7 != 3 {
		goto g
	}
	ap = 9016064
	if h == ap {
		goto F
	}
	G = h
	H = ap
	aq = 3
G:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+uint32(_consts[61]))))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+uint32(_consts[61]))))
	if ar == as {
		goto H
	}
	J = ar - as
q:
	if J == 0 {
		goto h
	}
g:
	au = 0
	Fn8929(m, au, 2, 9269375, au)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	e = v
	goto b
I:
	if c != 0 {
		x = 0
		goto n
	}
	aw = d
	ax = d + 2
	goto m
J:
	if c != 0 {
		x = g
		goto n
	}
	ae = 1
	az = d
	aA = d<<(uint(ae)%32) + 3
	aB = 0
	aC = ae
	aD = g
	goto l
K:
	w = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if w == 0 {
		goto L
	}
	aw = w
	ax = w + 2
	goto m
d:
	v = -1
	d = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if d == 0 {
		e = v
		goto b
	}
	if g == 0 {
		goto I
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if aZ == d {
		goto J
	}
	ad = 0
	Fn8929(m, ad, 2, 9289482, ad)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	e = v
	goto b
M:
	aY = *(*int32)(unsafe.Add(a, uint32(u)))
	c = aY
	goto d
s:
	Fn9529(m, 2, 4)
	a = m.M
	aQ = m.ExcPending
	if aQ == 0 {
		j = f
		k = f
		l = f
		n = 1
		goto c
	}
a:
	return 0
j:
	V = l0 - -64
	t = 9
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aU != 7 {
		goto N
	}
	i = *(*int32)(unsafe.Add(a, uint32(V)))
	if r == 2 {
		goto K
	}
	W = l0 + 80
	X = 7
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if Y != X {
		goto O
	}
	aV = *(*int32)(unsafe.Add(a, uint32(W)))
	g = aV
P:
	Z = 0
	if r != 4 {
		c = Z
		goto d
	}
	u = l0 + 96
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if aa == 6 {
		goto M
	}
	if aa == 1 {
		c = Z
		goto d
	}
	ab = 4
	ac = Fn9547(m, u, ab)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if ac != 0 {
		c = ac
		goto d
	}
	j = u
	k = 5
	l = ab
	n = t
	goto c
t:
	aS = *(*int32)(unsafe.Add(a, uint32(s)))
	U = aS
	goto j
N:
	j = V
	k = 6
	l = 2
	n = t
	goto c
O:
	if Y == 1 {
		g = 0
		goto P
	}
	j = W
	k = X
	l = 3
	n = t
	goto c
L:
	e = -1
	goto b
h:
	K = 2
	av = d + K
	if g == 0 {
		goto Q
	}
	L = d
	N = d + av + 1
	O = c
	o = x
	P = K
	Q = 0
	R = f
	goto e
z:
	B = 0
	goto o
R:
	B = 0
	goto o
B:
	A = 1
	aj = ag - A
	if aj != 0 {
		y = y + A
		z = z + A
		ag = aj
		goto A
	}
	goto R
C:
	F = 0
	goto p
S:
	F = 0
	goto p
E:
	E = 1
	ao = al - E
	if ao != 0 {
		C = C + E
		D = D + E
		al = ao
		goto D
	}
	goto S
F:
	J = 0
	goto q
T:
	J = 0
	goto q
H:
	I = 1
	at = aq - I
	if at != 0 {
		G = G + I
		H = H + I
		aq = at
		goto G
	}
	goto T
Q:
	L = d
	N = av
	O = c
	o = x
	P = K
	Q = 1
	R = f
	goto e
u:
	bf = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if l5 != 0 {
		goto U
	}
	aG = 0
V:
	bg = *(*int32)(unsafe.Add(a, uint32(i)+16))
	p = bg
	aH = aF
W:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(p+8))))
	switch bh {
	case 0:
		goto i
	default:
		aI = p
	case 10:
		goto X
	}
Y:
	Fn5487(m, b+16, aI, l1, aG)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if l5 == 0 {
		goto i
	}
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(b)+14)))
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(l5))))
	if bk == bl {
		goto i
	}
	aJ = 0
	Fn8929(m, aJ, 2, 9288322, aJ)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9443(m, bn)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	e = -1
	goto b
U:
	aG = b + 14
	goto V
i:
	aK = aH - 1
	if aK != 0 {
		p = p + (bf<<1&8 ^ 24)
		aH = aK
		goto W
	}
	goto v
X:
	bi = *(*int32)(unsafe.Add(a, uint32(p)))
	aI = bi + 8
	goto Y
f:
	if R == 0 {
		goto Z
	}
r:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l3))) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l4))) = bB
	e = 0
	goto b
k:
	aO = aM - 1
	if aO != 0 {
		q = q + (bq<<1&8 ^ 24)
		aM = aO
		goto w
	}
	goto f
x:
	bt = *(*int32)(unsafe.Add(a, uint32(q)))
	aN = bt + 8
	goto y
Z:
	Fn5446(m, b+16, 9106446, 9)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	Fn5484(m, b+16, O)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto r
	goto r
}
func Fn5399(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, bl, b, af, bm, u, bn, bo, ag, ah, bp, ai, aj, ak, bq, g int32
	var al, am, an, ao, k, l, n, o, br, bs, h, bt, ap, bu, aq, e int32
	var ar, bv, as, c, at, bw, bx, d, au, av, i, aw, p, ax, v, w int32
	var ay, by, az, bz, aA, x, aB, y, aC, aD, z, A, aE, bA, aF, bB int32
	var aG, B, aH, C, bC, bD, D, aI, aJ, E, F, aK, bE, aL, bF, aM int32
	var G, aN, H, aO, q, aP, I, J, aQ, bG, aR, bH, aS, K, aT, L int32
	var aU, aV, N, O, aW, bI, aX, bJ, aY, P, aZ, Q, bK, R, r, a0 int32
	var S, T, a1, bL, a2, bM, a3, U, a4, V, bN, a5, W, X, a6, bO int32
	var a7, bP, a8, Y, a9, Z, bQ, bR, bS, bT, aa, ba, bU, bb, ab, ac int32
	var bc, ad, bV, bW, bX, bY, bZ, b0, b1, b2, b3, bd, b4, be, f, bf int32
	var bg, s, b5, b6, b7, bh, t, bi, bj, b8, b9, ca, cb, bk, cc, cd int32
	var ae int32
	j = 0
	bl = m.G0
	b = bl - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	af = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if af&-2 != 2 {
		goto t
	}
	u = l0 + 48
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bn == 6 {
		goto u
	}
	ag = 1
	ah = Fn9547(m, u, ag)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if ah != 0 {
		ai = ah
		goto g
	}
	k = u
	l = 4
	n = ag
	o = 9
c:
	Fn9530(m, o, n, 0, l, k)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	ae = -1
h:
	m.G0 = b + 32
	return ae
d:
	bt = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if bt == 0 {
		goto v
	}
	aq = 0
	e = b + 20
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = -1
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	if h == aq {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if ar == 0 {
		goto i
	}
	bv = *(*int32)(unsafe.Add(a, uint32(h)+16))
	as = aq
	c = bv
	at = ar
w:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if bw&4 != 0 {
		goto x
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d = bx
	au = c + 24
y:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if av == 0 {
		goto b
	}
	if d == 0 {
		goto z
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aO != 2 {
		R = aO
		goto j
	}
	q = d + 16
	aP = 9015224
	if q == aP {
		goto A
	}
	I = q
	J = aP
	aQ = 2
B:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+uint32(_consts[61]))))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+uint32(_consts[61]))))
	if aR == aS {
		goto C
	}
	L = aR - aS
k:
	if L == 0 {
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aU != 2 {
		R = aU
		goto j
	}
	aV = 9014252
	if q == aV {
		goto D
	}
	N = q
	O = aV
	aW = 2
E:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+uint32(_consts[61]))))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+uint32(_consts[61]))))
	if aX == aY {
		goto F
	}
	Q = aX - aY
l:
	if Q == 0 {
		goto e
	}
	bK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	R = bK
j:
	if R != 4 {
		goto b
	}
	r = d + 16
	a0 = 9030824
	if r == a0 {
		goto G
	}
	S = r
	T = a0
	a1 = 4
H:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+uint32(_consts[61]))))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+uint32(_consts[61]))))
	if a2 == a3 {
		goto I
	}
	V = a2 - a3
m:
	if V == 0 {
		goto e
	}
	bN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bN != 4 {
		goto b
	}
	a5 = 9030819
	if r == a5 {
		goto J
	}
	W = r
	X = a5
	a6 = 4
K:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+uint32(_consts[61]))))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+uint32(_consts[61]))))
	if a7 == a8 {
		goto L
	}
	Z = a7 - a8
n:
	if Z != 0 {
		goto b
	}
e:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bQ == 4 {
		goto M
	}
	bS = Fn11642(m, c, 0)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	aa = bS
N:
	if 0 <= aa {
		goto O
	}
	ba = 0
	Fn8929(m, ba, 2, 9213692, ba)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
b:
	bb = at - 1
	if bb != 0 {
		as = d
		c = au
		at = bb
		goto w
	}
i:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ac != 0 {
		goto P
	}
	bc = 3
Q:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bV = *(*int32)(unsafe.Add(a, uint32(g)+24))
	Fn5445(m, b+8, base.B2i32(ab != 0)+bc+int32(uint32(ad^-1)>>31)+bV<<1, 9014815, 6)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	Fn5486(m, b+8, ai, l1, l4)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if ac != 0 {
		goto R
	}
S:
	if ab == 0 {
		goto o
	}
	Fn5484(m, b+8, ab)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if ad < 0 {
		goto o
	}
	Fn5481(m, b+8, ad)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
o:
	Fn5446(m, b+8, 9052334, 6)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	Fn5481(m, b+8, b2)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if bd != 0 {
		goto T
	}
U:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3))) = cd
	ae = 0
	goto h
V:
	bs = *(*int32)(unsafe.Add(a, uint32(am)))
	h = bs
	goto d
t:
	Fn9529(m, 2, 3)
	a = m.M
	bm = m.ExcPending
	if bm == 0 {
		k = j
		l = j
		n = j
		o = 1
		goto c
	}
a:
	return 0
g:
	aj = l0 - -64
	ak = 9
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bq != 7 {
		goto W
	}
	g = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = 0
	if af == 2 {
		h = al
		goto d
	}
	am = l0 + 80
	an = 7
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ao == an {
		goto V
	}
	if ao == 1 {
		h = al
		goto d
	}
	k = am
	l = an
	n = 3
	o = ak
	goto c
u:
	bo = *(*int32)(unsafe.Add(a, uint32(u)))
	ai = bo
	goto g
W:
	k = aj
	l = 6
	n = 2
	o = ak
	goto c
v:
	ap = 0
	Fn8929(m, ap, 2, 8889047, ap)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	ae = -1
	goto h
x:
	d = as
	au = c + 16
	goto y
z:
	if av != 6 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	aw = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if aw != 3 {
		D = aw
		goto f
	}
	p = i + 16
	ax = 9014322
	if p == ax {
		goto X
	}
	v = p
	w = ax
	ay = 3
Y:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(by)+uint32(_consts[61]))))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+uint32(_consts[61]))))
	if az == aA {
		goto Z
	}
	y = az - aA
p:
	if y != 0 {
		goto aa
	}
ab:
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(e))) = bC
	goto b
f:
	if D != 7 {
		goto b
	}
	aI = i + 16
	aJ = 9079732
	if aI == aJ {
		goto ac
	}
	E = aI
	F = aJ
	aK = 7
ad:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+uint32(_consts[61]))))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+uint32(_consts[61]))))
	if aL == aM {
		goto ae
	}
	H = aL - aM
q:
	if H != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = i
	goto b
af:
	bD = *(*int32)(unsafe.Add(a, uint32(i)+12))
	D = bD
	goto f
X:
	y = 0
	goto p
ag:
	y = 0
	goto p
Z:
	x = 1
	aB = ay - x
	if aB != 0 {
		v = v + x
		w = w + x
		ay = aB
		goto Y
	}
	goto ag
aa:
	aC = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if aC != 3 {
		D = aC
		goto f
	}
	aD = 9014111
	if p == aD {
		goto ah
	}
	z = p
	A = aD
	aE = 3
ai:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+uint32(_consts[61]))))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+uint32(_consts[61]))))
	if aF == aG {
		goto aj
	}
	C = aF - aG
r:
	if C != 0 {
		goto af
	}
	goto ab
ah:
	C = 0
	goto r
ak:
	C = 0
	goto r
aj:
	B = 1
	aH = aE - B
	if aH != 0 {
		z = z + B
		A = A + B
		aE = aH
		goto ai
	}
	goto ak
ac:
	H = 0
	goto q
al:
	H = 0
	goto q
ae:
	G = 1
	aN = aK - G
	if aN != 0 {
		E = E + G
		F = F + G
		aK = aN
		goto ad
	}
	goto al
A:
	L = 0
	goto k
am:
	L = 0
	goto k
C:
	K = 1
	aT = aQ - K
	if aT != 0 {
		I = I + K
		J = J + K
		aQ = aT
		goto B
	}
	goto am
D:
	Q = 0
	goto l
an:
	Q = 0
	goto l
F:
	P = 1
	aZ = aW - P
	if aZ != 0 {
		N = N + P
		O = O + P
		aW = aZ
		goto E
	}
	goto an
G:
	V = 0
	goto m
ao:
	V = 0
	goto m
I:
	U = 1
	a4 = a1 - U
	if a4 != 0 {
		S = S + U
		T = T + U
		a1 = a4
		goto H
	}
	goto ao
J:
	Z = 0
	goto n
ap:
	Z = 0
	goto n
L:
	Y = 1
	a9 = a6 - Y
	if a9 != 0 {
		W = W + Y
		X = X + Y
		a6 = a9
		goto K
	}
	goto ap
M:
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = bR
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d
	goto b
P:
	bc = 4
	goto Q
R:
	Fn5484(m, b+8, ac)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto S
T:
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	be = 0
	f = b4
	bf = be
	bg = bd
	s = be
aq:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if b5&4 != 0 {
		goto ar
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bh = b7
	t = b6
	bi = s
	bj = f + 24
as:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if b8 != 0 {
		goto at
	}
au:
	bk = bg - 1
	if bk != 0 {
		f = bj
		bf = t
		bg = bk
		s = bi
		goto aq
	}
	goto U
ar:
	bh = s
	t = bf
	bi = s + 1
	bj = f + 16
	goto as
at:
	if t != 0 {
		goto av
	}
	Fn5481(m, b+8, bh)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
s:
	Fn5483(m, b+8, f, l1)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto au
av:
	Fn5484(m, b+8, t)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto s
	goto s
}
func Fn7584(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, c, b, g, e, i, q, W, X, r, Y, f, Z, aa, ab, s int32
	var ac, ad, ae, af, ag, ah, t, ai, aj, ak, al, u, am, an, v, w int32
	var x, y, ao, ap, aq, ar, z, A, B, C, D, as, at, au, av, E int32
	var F, G, H, h, j, aw, l, n, o, ax, k, ay, I, az, aA, aB int32
	var J, aC, aD, K, aE, aF, aG, aH, aI, L, N, O, P, Q, aJ, aK int32
	var aL, aM, R, S, T, U, V, aN, aO, aP, d int32
	_, _, _, _ = as, az, aJ, aN
	p = 0
	c = m.G0
	b = c + -64
	m.G0 = b
	g = p
	e = p
c:
	if g&1 == 0 {
		goto d
	}
	i = 0
f:
	q = Fn9246(m, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if q == -1 {
		d = e
		goto b
	}
	if q != 255 {
		goto g
	}
	if i == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	Fn8929(m, 0, 2, 8605099, c+-48)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
d:
	r = Fn9246(m, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	switch r + 1 {
	case 0, 218, 219:
		d = e
		goto b
	default:
	case 193, 194, 195, 196, 198, 199, 200, 202, 203, 204, 206, 207, 208:
		goto h
	case 225, 226, 227, 228, 229, 230, 231, 232, 233, 234, 235, 236, 237, 238, 239, 240:
		goto i
	case 256:
		goto d
	}
	aL = Fn9240(m, l0, c+-32, 2)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(b)+32)))
	S = 8
	if 2 <= uint32(aL) {
		goto j
	}
	T = 0
k:
	U = T & 65535
	if uint32(U) < 2 {
		d = e
		goto b
	}
	V = 1
	aN = Fn9253(m, l0, U-2, V)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	g = V
	goto c
b:
	m.G0 = b - -64
	return d
l:
	Fn9443(m, j)
	a = m.M
	aP = m.ExcPending
	if aP == 0 {
		d = e
		goto b
	}
a:
	return 0
g:
	i = i + 1
	goto f
i:
	if l1 != 0 {
		goto m
	}
	aH = Fn9240(m, l0, c+-32, 2)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(b)+32)))
	N = 8
	if 2 <= uint32(aH) {
		goto n
	}
	O = 0
o:
	P = O & 65535
	if uint32(P) < 2 {
		d = e
		goto b
	}
	Q = 1
	aJ = Fn9253(m, l0, P-2, Q)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	g = Q
	goto c
h:
	if e == 0 {
		goto p
	}
	aq = Fn9240(m, l0, c+-32, 2)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(b)+32)))
	A = 8
	if 2 <= uint32(aq) {
		goto q
	}
	B = 0
r:
	C = B & 65535
	if uint32(C) < 2 {
		d = e
		goto b
	}
	D = 1
	as = Fn9253(m, l0, C-2, D)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	g = D
	goto c
p:
	f = Fn9498(m, 1, 24)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = Fn9240(m, l0, c+-32, 2)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(b)+32)))
	ac = Fn9246(m, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ac
	ae = Fn9240(m, l0, c+-32, 2)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+33)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if 2 <= uint32(ae) {
		goto s
	}
	t = 0
t:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = t
	ai = Fn9240(m, l0, c+-32, 2)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+33)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if 2 <= uint32(ai) {
		goto u
	}
	u = 0
v:
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	am = Fn9246(m, l0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = am
	if l1 == 0 {
		d = f
		goto b
	}
	v = 8
	if 2 <= uint32(aa) {
		goto w
	}
	w = 0
x:
	x = w & 65535
	if uint32(x) < 8 {
		d = f
		goto b
	}
	y = 1
	ao = Fn9253(m, l0, x-8, y)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		g = y
		e = f
		goto c
	}
	d = f
	goto b
s:
	t = ag | ah<<8
	goto t
u:
	u = ak | al<<8
	goto v
w:
	w = s<<(uint(v)%32) | int32(uint32(s)>>(uint(v)%32))
	goto x
q:
	B = z<<(uint(A)%32) | int32(uint32(z)>>(uint(A)%32))
	goto r
m:
	au = Fn9240(m, l0, c+-2, 2)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+62)))
	F = 8
	if 2 <= uint32(au) {
		goto y
	}
	G = 0
z:
	H = G & 65535
	if uint32(H) < 2 {
		d = e
		goto b
	}
	h = H - 2
	j = Fn9490(m, h)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	l = 0
	n = j
A:
	o = Fn9240(m, l0, n, h-l)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	k = o + l
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if uint32(ay) <= uint32(o) {
		goto e
	}
	if k == h {
		goto e
	}
	I = 0
B:
	if I != h {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = r - 224
	az = Fn9116(m, c+-32, 16, 8951225, b)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = c + -32
	aC = Fn28022(m, J)
	a = m.M
	aD = Fn11258(m, aB, J, aC)
	a = m.M
	if aD == 0 {
		goto C
	}
D:
	Fn9443(m, j)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	g = 1
	goto c
y:
	G = E<<(uint(F)%32) | int32(uint32(E)>>(uint(F)%32))
	goto z
e:
	if uint32(k) < uint32(h) {
		l = k
		n = n + o
		goto A
	}
	I = k
	goto B
C:
	K = c + -32
	aE = Fn28022(m, K)
	a = m.M
	Fn9583(m, l1, K, aE, j, h)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto D
n:
	O = L<<(uint(N)%32) | int32(uint32(L)>>(uint(N)%32))
	goto o
j:
	T = R<<(uint(S)%32) | int32(uint32(R)>>(uint(S)%32))
	goto k
}
func Fn7881(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, bc, n, ad, bd, G, be, bf, ae, af, bg, f, H, bh, bi, ag int32
	var ah, bj, t, I, bk, bl, ai, bm, bn, bo, g, aj, bp, ak, al, bq int32
	var am, y, z, an, ao, br, bs, J, K, bt, bu, ap, aq, b, bv, q int32
	var ar, bw, bx, as, by, bz, at, au, av, bA, bB, aw, bC, bD, L, ax int32
	var ay, h, c, i, bE, u, d, bF, az, N, A, bG, aA, O, P, Q int32
	var aB, aC, aD, aE, bH, aF, bI, aG, aH, R, B, bJ, aI, j, bK, S int32
	var T, U, aJ, aK, aL, V, aM, W, C, bL, e, D, k, X, l, aN int32
	var aO, E, aP, bM, aQ, Y, aR, aS, aT, aU, Z, o, aa, F, aV, bN int32
	var r, bO, aW, bP, bQ, aX, aY, p, v, bR, bS, aZ, bT, bU, a0, s int32
	var ab, ac, w, bV, bW, a1, bX, bY, bZ, a2, b0, a3, a4, a5, a6, a7 int32
	var a8, a9, ba, bb, b1 int32
	x = 0
	bc = m.G0
	n = bc - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = x
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ad&-2 != 2 {
		goto q
	}
	G = l0 + 48
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if be == 6 {
		goto r
	}
	ae = 1
	af = Fn9547(m, G, ae)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if af == 0 {
		a3 = G
		a4 = ae
		goto h
	}
	f = af
s:
	H = l0 - -64
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bh == 6 {
		goto t
	}
	ag = 2
	ah = Fn9547(m, H, ag)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if ah == 0 {
		a3 = H
		a4 = ag
		goto h
	}
	t = ah
u:
	if ad == 2 {
		goto e
	}
	I = l0 + 80
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if bk == 4 {
		goto v
	}
	ai = 3
	bm = Fn9553(m, I, n+12, ai)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm != 0 {
		goto e
	}
	a5 = I
	a6 = ai
	a7 = 0
w:
	a8 = a5
	a9 = a7
	ba = a6
	bb = 9
x:
	Fn9530(m, bb, ba, 0, a9, a8)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
b:
	m.G0 = n + 16
	return
q:
	Fn9529(m, 2, 3)
	a = m.M
	bd = m.ExcPending
	if bd == 0 {
		a8 = x
		a9 = x
		ba = x
		bb = 1
		goto x
	}
a:
	return
h:
	a5 = a3
	a6 = a4
	a7 = 4
	goto w
r:
	bf = *(*int32)(unsafe.Add(a, uint32(G)))
	f = bf
	goto s
t:
	bi = *(*int32)(unsafe.Add(a, uint32(H)))
	t = bi
	goto u
e:
	bo = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if bo == 1 {
		goto y
	}
	b = Fn11712(m, f, 0)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if 0 <= q {
		goto z
	}
	if q != -2147483648 {
		goto A
	}
B:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if bA&64 != 0 {
		goto i
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b)))
	aw = bB - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	if aw != 0 {
		goto i
	}
	Fn9443(m, b)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
i:
	Fn9538(m, 3, 9237430, 0)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto b
v:
	bl = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bl
	goto e
y:
	g = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if 0 <= g {
		goto C
	}
	if g != -2147483648 {
		goto D
	}
E:
	Fn9538(m, 3, 9237430, 0)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto b
j:
	if uint32(y) <= uint32(z) {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
C:
	aj = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if !(uint32(aj) < uint32(g)) {
		ak = f + 16
		y = ak + g
		z = aj + ak - 1
		goto j
	}
	Fn9538(m, 3, 9237430, 0)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto b
H:
	am = f + 16
	y = am
	z = am + al + g
	goto j
D:
	al = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(0-g) <= uint32(al) {
		goto H
	}
	goto E
F:
	an = 0
	if an < g {
		goto I
	}
	ao = an
J:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	bs = int32(*(*int8)(unsafe.Add(a, uint32(br)+uint32(_consts[61]))))
	J = z
	K = z + ao - y
K:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+uint32(_consts[61]))))
	if bs == bu {
		goto L
	}
	ap = 1
	aq = J - ap
	if uint32(y) <= uint32(aq) {
		J = aq
		K = K - ap
		goto K
	}
	goto G
I:
	ao = g
	goto J
L:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = K
	goto b
f:
	i = Fn11712(m, t, 0)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	u = i + 16
	d = *(*int32)(unsafe.Add(a, uint32(i)+12))
	switch d {
	case 0:
		ac = h
		goto g
	case 1:
		goto M
	default:
	}
	P = 2
	Q = h - c
	aB = 0
	if aB < Q {
		goto N
	}
	aC = aB
O:
	if uint32(aC) < uint32(d) {
		w = P
		goto d
	}
	if base.B2i32(2 < uint32(d))&base.B2i32(1024 <= Q) == 0 {
		goto P
	}
	C = 0
	bL = m.G0
	e = bL - 1024
	m.G0 = e
	D = d - 1
	if uint32(h-c) <= uint32(D) {
		s = C
		goto c
	}
	k = d + 1
	X = -1024
Q:
	l = X + e
	*(*int32)(unsafe.Add(a, uint32(l+1052))) = k
	*(*int32)(unsafe.Add(a, uint32(l+1048))) = k
	*(*int32)(unsafe.Add(a, uint32(l+1044))) = k
	*(*int32)(unsafe.Add(a, uint32(l+1040))) = k
	*(*int32)(unsafe.Add(a, uint32(l+1036))) = k
	*(*int32)(unsafe.Add(a, uint32(l+1032))) = k
	*(*int32)(unsafe.Add(a, uint32(l+1028))) = k
	*(*int32)(unsafe.Add(a, uint32(l+1024))) = k
	aN = X + 32
	if aN != 0 {
		X = aN
		goto Q
	}
	if D < 0 {
		goto k
	}
	aO = d & 3
	if aO != 0 {
		goto R
	}
	aS = d
	aT = D
S:
	if uint32(D) < 3 {
		goto k
	}
	Z = aS
	aa = aT - 3
	aU = Z
	o = aa
T:
	F = u + o
	aV = 3
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(F+aV))))
	r = 2
	*(*int32)(unsafe.Add(a, uint32(e+bN<<(uint(r)%32)))) = aU
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(F+r))))
	*(*int32)(unsafe.Add(a, uint32(e+bO<<(uint(r)%32)))) = o + aV
	aW = 1
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(F+aW))))
	*(*int32)(unsafe.Add(a, uint32(e+bP<<(uint(r)%32)))) = o + r
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	*(*int32)(unsafe.Add(a, uint32(e+bQ<<(uint(r)%32)))) = o + aW
	aX = o - 4
	if aX != -4 {
		Z = o
		aa = aX
		aU = Z
		o = aa
		goto T
	}
k:
	aY = h - d
	if uint32(aY) < uint32(c) {
		s = C
		goto c
	}
	p = aY
U:
	v = 0
V:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(u+v))))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(v+p))))
	if bR != bS {
		goto W
	}
	aZ = v + 1
	if d != aZ {
		v = aZ
		goto V
	}
	s = p
c:
	m.G0 = e + 1024
	ab = s
X:
	if ab != 0 {
		ac = ab
		goto g
	}
	w = 2
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if bV&64 != 0 {
		goto l
	}
	bW = *(*int32)(unsafe.Add(a, uint32(i)))
	a1 = bW - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = a1
	if a1 != 0 {
		goto l
	}
	Fn9443(m, i)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
l:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if bY&64 != 0 {
		goto b
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)))
	a2 = bZ - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = a2
	if a2 != 0 {
		goto b
	}
	Fn9443(m, b)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto b
z:
	ar = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if !(uint32(ar) < uint32(q)) {
		at = b + 16
		h = at + ar
		c = at + q
		goto f
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if bw&64 != 0 {
		goto m
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)))
	as = bx - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = as
	if as != 0 {
		goto m
	}
	Fn9443(m, b)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
m:
	Fn9538(m, 3, 9237430, 0)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto b
Y:
	L = b + 16
	ax = L + au
	ay = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if uint32(av) < uint32(ay) {
		h = ax
		c = L
		goto f
	}
	h = ax + q + ay
	c = L
	goto f
A:
	au = *(*int32)(unsafe.Add(a, uint32(f)+12))
	av = 0 - q
	if uint32(av) <= uint32(au) {
		goto Y
	}
	goto B
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = ac - b - 16
	w = 4
	goto d
M:
	bF = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	az = h - c
	N = 0
	if az == N {
		O = N
		goto n
	}
	A = az
Z:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(A+(c-1)))))
	if bF&255 != bG {
		goto aa
	}
	O = c + A - 1
n:
	ab = O
	goto X
aa:
	aA = A - 1
	if aA != 0 {
		A = aA
		goto Z
	}
	O = N
	goto n
N:
	aC = Q
	goto O
P:
	aD = 1
	aE = d - 2
	bH = int32(*(*int8)(unsafe.Add(a, uint32(i)+16)))
	aF = d - aD
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(u+aF))))
	aG = h - d
ab:
	aH = aG + (aD - c)
	R = 0
	if aH == R {
		j = R
		goto o
	}
	B = aH
ac:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(B+(c-1)))))
	if bH&255 != bJ {
		goto ad
	}
	j = c + B - 1
o:
	if j == 0 {
		w = P
		goto d
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(j+aF))))
	if bK == bI {
		goto ae
	}
af:
	if uint32(c) <= uint32(j) {
		aG = j - 1
		goto ab
	}
	w = P
	goto d
ad:
	aI = B - 1
	if aI != 0 {
		B = aI
		goto ac
	}
	j = R
	goto o
ae:
	S = 0
	if aE == S {
		W = S
		goto p
	}
	T = i + 17
	U = j + 1
	aJ = aE
ag:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if aK == aL {
		goto ah
	}
	W = aK - aL
p:
	if W == 0 {
		ac = j
		goto g
	}
	goto af
ah:
	V = 1
	aM = aJ - V
	if aM != 0 {
		T = T + V
		U = U + V
		aJ = aM
		goto ag
	}
	W = S
	goto p
R:
	E = d
	aP = aO
ai:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(E+(u-1)))))
	*(*int32)(unsafe.Add(a, uint32(e+bM<<2))) = E
	aQ = 1
	Y = E - aQ
	aR = aP - aQ
	if aR != 0 {
		E = Y
		aP = aR
		goto ai
	}
	aS = Y
	aT = Y - 1
	goto S
aj:
	s = C
	goto c
W:
	if d == v {
		goto ak
	}
	if c == p {
		s = C
		goto c
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(p-1))))
	bU = *(*int32)(unsafe.Add(a, uint32(e+bT<<2)))
	a0 = p - bU
	if uint32(c) <= uint32(a0) {
		p = a0
		goto U
	}
	goto aj
ak:
	s = p
	goto c
}
func Fn8751(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var X, b, l, f, d, A, Y, Z, aa, B, ab, ac, ad, C, ae, af int32
	var ag, D, ah, ai, aj, ak, al, am, g, an, ao, ap, k, aq, p, ar int32
	var E, q, as, at, au, av, aw, ax, h, ay, az, aA, aB, r, F, s int32
	var G, aC, aD, aE, aF, e, i, aG, aH, aI, t, aJ, aK, aL, aM, aN int32
	var H, u, I, J, aO, aP, aQ, aR, v, K, L, aS, aT, aU, aV, aW int32
	var N, aX, aY, aZ, a0, n, a1, O, a2, a3, o, w, a4, x, a5, a6 int32
	var a7, a8, P, a9, Q, ba, bb, bc, bd, y, R, be, z, bf, S, bg int32
	var bh, T, bi, bj, U, bk, bl, j, bm, V, bn, bo, bp, bq, br, bs int32
	var bt, bu, W, bv, bw, bx, by, bz, c int32
	var bA int64
	_ = aw
	X = m.G0
	b = X - 608
	m.G0 = b
	l = 1
	if l0 == 0 {
		c = l
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f == 0 {
		c = l
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	if d == 0 {
		c = l
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)+40))
	Y = *(*int32)(unsafe.Add(a, uint32(A)+24))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	m.T0[Z].(func(*base.Module, int32))(m, A)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+84))
	ab = *(*int32)(unsafe.Add(a, uint32(B)+24))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	m.T0[ac].(func(*base.Module, int32))(m, B)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)+80))
	ae = *(*int32)(unsafe.Add(a, uint32(C)+556))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.T0[af].(func(*base.Module, int32))(m, C)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+128))
	ah = *(*int32)(unsafe.Add(a, uint32(D)+556))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	m.T0[ai].(func(*base.Module, int32))(m, D)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ak != 0 {
		goto f
	}
	h = f
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	ay = *(*int32)(unsafe.Add(a, uint32(d)+852))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+44))
	bA = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bA
	aA = m.T0[az].(func(*base.Module, int32, int32) int32)(m, d, b+8)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 1 {
		goto h
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if i == 0 {
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+52))
	m.T0[aH].(func(*base.Module, int32))(m, b+16)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	t = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, i, b+16)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL == 1 {
		n = t
		goto d
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if aN == 255 {
		goto i
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aW
	N = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(i)+712)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = N
	aX = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(i)+84))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(aY))) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(a0)+8)) = 0
	n = 1
d:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	if O != 0 {
		goto j
	}
k:
	if n == 0 {
		c = 1
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if a3 != 0 {
		goto l
	}
m:
	U = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if U != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 1
	c = 0
b:
	m.G0 = b + 608
	return c
a:
	return 0
f:
	al = *(*int32)(unsafe.Add(a, uint32(d)+856))
	am = *(*int32)(unsafe.Add(a, uint32(al)+40))
	g = m.T0[am].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if g == 0 {
		c = l
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	ap = *(*int32)(unsafe.Add(a, _consts[62]))
	k = ap<<2 + 8
	aq = *(*int32)(unsafe.Add(a, _consts[63]))
	p = m.T0[aq].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	E = 0
	q = base.B2i32(k == E)
	if q == E {
		goto p
	}
q:
	if q == 0 {
		goto r
	}
s:
	if q == 0 {
		goto t
	}
u:
	as = *(*int32)(unsafe.Add(a, _consts[64]))
	m.T0[as].(func(*base.Module, int32))(m, p)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(g)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+48))
	aw = m.T0[av].(func(*base.Module, int32, int32) int32)(m, g, 1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	h = ao
	goto g
p:
	base.MemoryCopy(m, p, l0, k)
	goto q
r:
	base.MemoryCopy(m, l0, g, k)
	goto s
t:
	base.MemoryCopy(m, g, p, k)
	goto u
h:
	r = *(*int32)(unsafe.Add(a, uint32(h)+80))
	F = *(*int32)(unsafe.Add(a, uint32(r)+556))
	s = *(*int32)(unsafe.Add(a, uint32(d)+128))
	G = *(*int32)(unsafe.Add(a, uint32(s)+520))
	if G != 0 {
		goto v
	}
	aE = *(*int32)(unsafe.Add(a, uint32(F)))
	m.T0[aE].(func(*base.Module, int32))(m, r)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	c = 1
	goto b
v:
	aC = *(*int32)(unsafe.Add(a, uint32(F)+4))
	m.T0[aC].(func(*base.Module, int32, int32, int32, int32))(m, r, G, s+513, s)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	c = 1
	goto b
c:
	c = 1
	goto b
i:
	H = b + 48
	u = *(*int32)(unsafe.Add(a, uint32(e)+80))
	I = *(*int32)(unsafe.Add(a, uint32(u)+556))
	J = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if J != 0 {
		goto w
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(I)))
	m.T0[aQ].(func(*base.Module, int32))(m, u)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
x:
	v = *(*int32)(unsafe.Add(a, uint32(i)+128))
	K = *(*int32)(unsafe.Add(a, uint32(v)+556))
	L = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if L != 0 {
		goto y
	}
	aU = *(*int32)(unsafe.Add(a, uint32(K)))
	m.T0[aU].(func(*base.Module, int32))(m, v)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	n = t
	goto d
w:
	aO = *(*int32)(unsafe.Add(a, uint32(I)+4))
	m.T0[aO].(func(*base.Module, int32, int32, int32, int32))(m, u, J, b+561, H)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto x
y:
	aS = *(*int32)(unsafe.Add(a, uint32(K)+4))
	m.T0[aS].(func(*base.Module, int32, int32, int32, int32))(m, v, L, b+561, H)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	n = t
	goto d
j:
	m.T0[O].(func(*base.Module, int32))(m, b+16)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto k
l:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(o)))
	if w == 0 {
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[65]))
	x = Fn8576(m, a4)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if x == 0 {
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+40))
	m.T0[a7].(func(*base.Module, int32))(m, b+16)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	P = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if a9 == 0 {
		z = P
		goto e
	}
	Q = 0
z:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, w, b+16)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	y = base.B2i32(bc != 1)
	if y == 0 {
		z = y
		goto e
	}
	R = Q + 1
	be = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if uint32(R) < uint32(be) {
		Q = R
		goto z
	}
	z = y
e:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+24))
	S = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	if S != 0 {
		goto A
	}
B:
	Fn8578(m, x)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	T = 1
	if z == 0 {
		c = T
		goto b
	}
	bi = Fn8752(m, l0)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi == 1 {
		c = T
		goto b
	}
	goto m
A:
	m.T0[S].(func(*base.Module, int32))(m, b+16)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto B
n:
	bk = *(*int32)(unsafe.Add(a, uint32(d)+856))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+188))
	j = m.T0[bl].(func(*base.Module, int32) int32)(m, U)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if j == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = j
	br = *(*int32)(unsafe.Add(a, uint32(d)+856))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+164))
	bt = m.T0[bs].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(j))) = bt
	W = 1
	bv = *(*int32)(unsafe.Add(a, uint32(j)+92))
	bw = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, j, d)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if bw == 1 {
		c = W
		goto b
	}
	by = Fn8752(m, l0)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if by == 1 {
		c = W
		goto b
	}
	goto o
C:
	V = *(*int32)(unsafe.Add(a, uint32(d)+128))
	bn = *(*int32)(unsafe.Add(a, _consts[66]))
	bo = *(*int32)(unsafe.Add(a, uint32(V)+556))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	m.T0[bp].(func(*base.Module, int32, int32, int32, int32))(m, V, 2008, 9210829, bn)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	c = 1
	goto b
}
func Fn8883(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var U, o, D, s, V, W, X, b, E, Y, Z, f, F, G, H, g int32
	var I, t, aa, ab, J, ac, ad, K, ae, af, u, L, v, N, h, i int32
	var O, w, d, p, q, x, c, ag, ah, P, Q, y, z, ai, aj, ak int32
	var al, j, r, A, B, R, C, S, am, an, ao, e, ap, T, aq, k int32
	var ar, as, at, au, l, av, aw, ax, ay, n int64
	U = m.G0
	o = U - 16
	m.G0 = o
	D = 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	b = *(*int32)(unsafe.Add(a, uint32(s)))
	E = *(*int32)(unsafe.Add(a, uint32(s)+4))
	Y = Fn8877(m, l1, s, V, W, X, l0+692, b, E, 4)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if Y != 0 {
		k = D
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f == 0 {
		goto i
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(l1)+12)) = uint8(F)
	if f == 1 {
		goto j
	}
	G = 1
	H = b + G
	g = f - G
	I = 255
	if F&I == I {
		goto k
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if uint32(w) <= 250 {
		goto l
	}
	switch w - 251 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	default:
	}
	if uint32(g) < 9 {
		goto p
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+2))
	l = au
	d = b + 10
d:
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = l
	p = 935
	q = b - d + f
	if q == 0 {
		e = p
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32(x) <= 250 {
		goto q
	}
	switch x - 251 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	default:
	}
	if uint32(q) < 9 {
		e = p
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(d)+1))
	n = ay
	c = d + 9
e:
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = n
	if uint32(f) < uint32(c-b+4) {
		goto u
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	*(*uint16)(unsafe.Add(a, uint32(l1)+32)) = uint16(ag)
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	*(*uint16)(unsafe.Add(a, uint32(l1)+34)) = uint16(ah)
	P = c + 4
	Q = P - b
	if uint32(f) <= uint32(Q) {
		goto h
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if uint32(y) <= 250 {
		j = y
		r = c + 5
		goto g
	}
	z = f - Q
	switch y - 251 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	default:
	}
	if uint32(z) < 9 {
		goto y
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+5))
	j = al
	r = c + 13
g:
	switch j + 2 {
	case 0:
		e = 950
		goto a
	default:
		A = j
		B = r
	case 2:
		goto h
	}
z:
	R = b + E - B
	if uint32(A) < uint32(R) {
		goto A
	}
	C = R
B:
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = C
	S = 0
	am = *(*int32)(unsafe.Add(a, _consts[67]))
	an = m.T0[am].(func(*base.Module, int32, int32, int32) int32)(m, B, C, S)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = an
	k = S
c:
	m.G0 = o + 16
	return k
b:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(o))) = e
	Fn8929(m, 0, 2, 9230117, o)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	T = 0
	Fn8929(m, T, 2, 8907758, T)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	k = D
	goto c
i:
	e = 910
	goto a
j:
	e = 915
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+564)) = 2000
	t = 0
	aa = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(l1)+557)) = aa
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	*(*uint8)(unsafe.Add(a, uint32(l1)+561)) = uint8(ab)
	J = l1 + 44
	if uint32(g) < 3 {
		i = t
		goto f
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	*(*int32)(unsafe.Add(a, uint32(l1)+564)) = ac
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if ad != 35 {
		goto C
	}
	if uint32(g) < 8 {
		i = t
		goto f
	}
	K = l1 + 557
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	*(*uint8)(unsafe.Add(a, uint32(K)+4)) = uint8(ae)
	af = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(K))) = af
	u = b + 9
D:
	L = 0
	v = H - u + g
	if v == L {
		i = L
		goto f
	}
	N = 512
	if N <= v {
		goto E
	}
	h = v
F:
	if h == 0 {
		i = h
		goto f
	}
	base.MemoryCopy(m, J, u, h)
	i = h
f:
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+562)) = uint8(O)
	*(*uint8)(unsafe.Add(a, uint32(i+J))) = uint8(O)
	k = t
	goto c
C:
	u = b + 3
	goto D
E:
	h = N
	goto F
l:
	l = base.I64_extend_i32_u(w)
	d = b + 2
	goto d
o:
	if uint32(g) < 4 {
		goto G
	}
	as = int64(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	at = int64(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	l = as | at<<16
	d = b + 5
	goto d
n:
	if uint32(g) < 3 {
		goto H
	}
	ar = int64(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	l = ar
	d = b + 4
	goto d
m:
	l = 4294967295
	d = b + 2
	goto d
H:
	e = 929
	goto a
G:
	e = 929
	goto a
p:
	e = 929
	goto a
q:
	n = base.I64_extend_i32_u(x)
	c = d + 1
	goto e
t:
	if uint32(q) < 4 {
		e = p
		goto a
	}
	aw = int64(*(*uint16)(unsafe.Add(a, uint32(d)+1)))
	ax = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	n = aw | ax<<16
	c = d + 4
	goto e
s:
	if uint32(q) < 3 {
		e = p
		goto a
	}
	av = int64(*(*uint16)(unsafe.Add(a, uint32(d)+1)))
	n = av
	c = d + 3
	goto e
r:
	n = 4294967295
	c = d + 1
	goto e
u:
	e = 939
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l1)+36)) = 0
	k = 0
	goto c
v:
	A = -1
	B = c + 5
	goto z
x:
	if uint32(z) < 4 {
		goto I
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(c)+5)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	j = aj | ak<<16
	r = c + 8
	goto g
w:
	if !(uint32(z) < 3) {
		ai = int32(*(*uint16)(unsafe.Add(a, uint32(c)+5)))
		j = ai
		r = c + 7
		goto g
	}
	e = 950
	goto a
I:
	e = 950
	goto a
y:
	e = 950
	goto a
A:
	C = A
	goto B
}
func Fn8889(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var a8, cf, E, aA, a9, t, Y, c, b, cg, ch, s, F, G, ba, aB int32
	var ci, cj, ck, cl, cm, cn, co, cp, cq, cr, d, aC, bb, aD, bc, Z int32
	var bd, aE, be, aa, bf, bg, aF, bh, ab, bi, k, h, l, H, cs, ac int32
	var ad, aG, aH, bj, aI, bk, bl, aJ, I, J, K, u, v, w, ae, af int32
	var bm, bn, aK, bo, bp, bq, ag, ah, ct, cu, cv, cw, cx, x, cy, aL int32
	var cz, cA, cB, br, cC, cD, aM, cE, cF, cG, cH, cI, cJ, e, aN, bs int32
	var aO, bt, ai, bu, aP, bv, aj, bw, bx, aQ, by, ak, bz, n, i, o int32
	var L, cK, al, am, aR, aS, bA, aT, bB, bC, aU, N, O, P, y, z int32
	var A, an, ao, bD, bE, aV, bF, bG, bH, ap, aq, cL, cM, bI, bJ, p int32
	var bK, bL, bM, cN, bN, bO, bP, cO, f, bQ, cP, cQ, bR, bS, aW, cR int32
	var cS, bT, cT, cU, aX, bU, aY, bV, Q, R, bW, cV, cW, cX, cY, cZ int32
	var S, c0, bX, c1, bY, c2, c3, c4, c5, c6, g, aZ, bZ, a0, b0, ar int32
	var b1, a1, b2, as, b3, b4, a2, b5, at, b6, q, j, r, T, c7, au int32
	var av, a3, a4, b7, a5, b8, b9, a6, U, V, W, B, C, D, aw, ax int32
	var ca, cb, a7, cc, cd, ce, ay, az, c8, c9, X int32
	var da, db, dc, dd, de, df int64
	_, _, _ = cu, cM, c9
	a8 = 0
	cf = m.G0
	E = cf - 16
	m.G0 = E
	aA = l0 + 692
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	b = l1 + 44
	cg = Fn8890(m, t, Y, E+4, c, b)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if cg == 0 {
		goto u
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+696))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	m.T0[c3].(func(*base.Module, int32, int32))(m, aA, 6)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+564)) = 2006
	c5 = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(l1)+557)) = c5
	c6 = int32(*(*uint16)(unsafe.Add(a, _consts[69])))
	*(*uint16)(unsafe.Add(a, uint32(l1)+561)) = uint16(c6)
	g = *(*int32)(unsafe.Add(a, _consts[70]))
	aZ = 512
	if (b^g)&3 != 0 {
		goto v
	}
	if g&3 == 0 {
		goto w
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bZ)
	if bZ == 0 {
		goto x
	}
	a0 = l1 + 45
	b0 = 511
	ar = g + 1
	if ar&3 == 0 {
		q = a0
		j = ar
		r = b0
		T = 1
		goto e
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	*(*uint8)(unsafe.Add(a, uint32(a0))) = uint8(b1)
	if b1 == 0 {
		B = a0
		C = ar
		D = b0
		goto b
	}
	a1 = l1 + 46
	b2 = 510
	as = g + 2
	if as&3 == 0 {
		q = a1
		j = as
		r = b2
		T = 1
		goto e
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	*(*uint8)(unsafe.Add(a, uint32(a1))) = uint8(b3)
	if b3 == 0 {
		B = a1
		C = as
		D = b2
		goto b
	}
	b4 = 3
	a2 = l1 + 47
	b5 = 509
	at = g + b4
	if at&b4 == 0 {
		q = a2
		j = at
		r = b5
		T = 1
		goto e
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	*(*uint8)(unsafe.Add(a, uint32(a2))) = uint8(b6)
	if b6 == 0 {
		B = a2
		C = at
		D = b5
		goto b
	}
	q = l1 + 48
	j = g + 4
	r = 508
	T = 1
e:
	if T == 0 {
		ay = q
		az = j
		goto k
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if c7 == 0 {
		U = q
		V = j
		W = r
		goto l
	}
	if uint32(r) < 4 {
		U = q
		V = j
		W = r
		goto l
	}
	au = q
	av = j
	a3 = r
y:
	a4 = *(*int32)(unsafe.Add(a, uint32(av)))
	b7 = -2139062144
	if (16843008-a4|a4)&b7 != b7 {
		B = au
		C = av
		D = a3
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a4
	a5 = 4
	b8 = au + a5
	b9 = av + a5
	a6 = a3 - a5
	if 3 < uint32(a6) {
		au = b8
		av = b9
		a3 = a6
		goto y
	}
	U = b8
	V = b9
	W = a6
l:
	if W == 0 {
		ay = U
		az = V
		goto k
	}
	B = U
	C = V
	D = W
b:
	aw = B
	ax = C
	ca = D
z:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(cb)
	if cb == 0 {
		ay = aw
		az = ax
		goto k
	}
	a7 = 1
	cc = aw + a7
	cd = ax + a7
	ce = ca - a7
	if ce != 0 {
		aw = cc
		ax = cd
		ca = ce
		goto z
	}
	ay = cc
	az = cd
k:
	c8 = 0
	*(*uint8)(unsafe.Add(a, uint32(ay))) = uint8(c8)
	c9 = Fn28022(m, az)
	a = m.M
	X = 1
f:
	m.G0 = E + 16
	return X
a:
	return 0
u:
	s = a8
	F = a8
A:
	G = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if uint32(G) < 16777215 {
		goto B
	}
	ba = s + G
	aB = Fn9491(m, F, ba)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+56))
	cl = m.T0[ck].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, t, Y, aB+s, G, c, b)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if cl != 0 {
		goto C
	}
	cv = Fn8890(m, t, Y, E+4, c, b)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if cv == 0 {
		s = ba
		F = aB
		goto A
	}
D:
	Fn9443(m, aB)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	X = 1
	goto f
B:
	x = s + G
	cy = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	aL = m.T0[cy].(func(*base.Module, int32, int32) int32)(m, a9, x+1)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = aL
	if F != 0 {
		goto E
	}
	br = aL
F:
	cC = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+56))
	aM = m.T0[cD].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, t, Y, br+s, G, c, b)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if aM != 0 {
		goto G
	}
H:
	bJ = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	p = *(*int32)(unsafe.Add(a, _consts[72]))
	bK = 0
	bL = bJ & base.B2i32(p != bK)
	if bL == bK {
		goto q
	}
	bM = *(*int32)(unsafe.Add(a, uint32(p)))
	if bM != 12 {
		goto I
	}
J:
	db = *(*int64)(unsafe.Add(a, uint32(p)+168))
	*(*int64)(unsafe.Add(a, uint32(p)+168)) = db + 1
q:
	bN = 0
	bO = base.B2i32(c != bN) & bJ
	if bO == bN {
		goto r
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	if bP != 12 {
		goto K
	}
L:
	dd = *(*int64)(unsafe.Add(a, uint32(c)+168))
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = dd + 1
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	f = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bQ == 255 {
		goto M
	}
	if 7 < uint32(x) {
		goto s
	}
	if bQ != 254 {
		goto s
	}
	cV = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+16)) = uint8(cV)
	if uint32(x) < 5 {
		goto g
	}
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(f)+1)))
	*(*uint16)(unsafe.Add(a, uint32(l1)+18)) = uint16(cW)
	cX = int32(*(*uint16)(unsafe.Add(a, uint32(f)+3)))
	*(*uint16)(unsafe.Add(a, uint32(l1)+20)) = uint16(cX)
g:
	X = aM
	goto f
C:
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+696))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	m.T0[co].(func(*base.Module, int32, int32))(m, aA, 6)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+564)) = 2006
	cq = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(l1)+557)) = cq
	cr = int32(*(*uint16)(unsafe.Add(a, _consts[69])))
	*(*uint16)(unsafe.Add(a, uint32(l1)+561)) = uint16(cr)
	d = *(*int32)(unsafe.Add(a, _consts[70]))
	aC = 512
	if (b^d)&3 != 0 {
		goto N
	}
	if d&3 == 0 {
		goto O
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bb)
	if bb == 0 {
		goto P
	}
	aD = l1 + 45
	bc = 511
	Z = d + 1
	if Z&3 == 0 {
		k = aD
		h = Z
		l = bc
		H = 1
		goto h
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(bd)
	if bd == 0 {
		u = aD
		v = Z
		w = bc
		goto c
	}
	aE = l1 + 46
	be = 510
	aa = d + 2
	if aa&3 == 0 {
		k = aE
		h = aa
		l = be
		H = 1
		goto h
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	*(*uint8)(unsafe.Add(a, uint32(aE))) = uint8(bf)
	if bf == 0 {
		u = aE
		v = aa
		w = be
		goto c
	}
	bg = 3
	aF = l1 + 47
	bh = 509
	ab = d + bg
	if ab&bg == 0 {
		k = aF
		h = ab
		l = bh
		H = 1
		goto h
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(bi)
	if bi == 0 {
		u = aF
		v = ab
		w = bh
		goto c
	}
	k = l1 + 48
	h = d + 4
	l = 508
	H = 1
h:
	if H == 0 {
		ag = k
		ah = h
		goto m
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if cs == 0 {
		I = k
		J = h
		K = l
		goto n
	}
	if uint32(l) < 4 {
		I = k
		J = h
		K = l
		goto n
	}
	ac = k
	ad = h
	aG = l
Q:
	aH = *(*int32)(unsafe.Add(a, uint32(ad)))
	bj = -2139062144
	if (16843008-aH|aH)&bj != bj {
		u = ac
		v = ad
		w = aG
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aH
	aI = 4
	bk = ac + aI
	bl = ad + aI
	aJ = aG - aI
	if 3 < uint32(aJ) {
		ac = bk
		ad = bl
		aG = aJ
		goto Q
	}
	I = bk
	J = bl
	K = aJ
n:
	if K == 0 {
		ag = I
		ah = J
		goto m
	}
	u = I
	v = J
	w = K
c:
	ae = u
	af = v
	bm = w
R:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(bn)
	if bn == 0 {
		ag = ae
		ah = af
		goto m
	}
	aK = 1
	bo = ae + aK
	bp = af + aK
	bq = bm - aK
	if bq != 0 {
		ae = bo
		af = bp
		bm = bq
		goto R
	}
	ag = bo
	ah = bp
m:
	ct = 0
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(ct)
	cu = Fn28022(m, ah)
	a = m.M
	goto D
N:
	I = b
	J = d
	K = aC
	goto n
O:
	k = b
	h = d
	l = aC
	H = 1
	goto h
P:
	u = b
	v = d
	w = aC
	goto c
E:
	if s != 0 {
		goto S
	}
T:
	Fn9443(m, F)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	br = cB
	goto F
S:
	base.MemoryCopy(m, aL, F, s)
	goto T
G:
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+696))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	m.T0[cG].(func(*base.Module, int32, int32))(m, aA, 6)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+564)) = 2006
	cI = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(l1)+557)) = cI
	cJ = int32(*(*uint16)(unsafe.Add(a, _consts[69])))
	*(*uint16)(unsafe.Add(a, uint32(l1)+561)) = uint16(cJ)
	e = *(*int32)(unsafe.Add(a, _consts[70]))
	aN = 512
	if (b^e)&3 != 0 {
		goto U
	}
	if e&3 == 0 {
		goto V
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bs)
	if bs == 0 {
		goto W
	}
	aO = l1 + 45
	bt = 511
	ai = e + 1
	if ai&3 == 0 {
		n = aO
		i = ai
		o = bt
		L = 1
		goto i
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	*(*uint8)(unsafe.Add(a, uint32(aO))) = uint8(bu)
	if bu == 0 {
		y = aO
		z = ai
		A = bt
		goto d
	}
	aP = l1 + 46
	bv = 510
	aj = e + 2
	if aj&3 == 0 {
		n = aP
		i = aj
		o = bv
		L = 1
		goto i
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	*(*uint8)(unsafe.Add(a, uint32(aP))) = uint8(bw)
	if bw == 0 {
		y = aP
		z = aj
		A = bv
		goto d
	}
	bx = 3
	aQ = l1 + 47
	by = 509
	ak = e + bx
	if ak&bx == 0 {
		n = aQ
		i = ak
		o = by
		L = 1
		goto i
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(bz)
	if bz == 0 {
		y = aQ
		z = ak
		A = by
		goto d
	}
	n = l1 + 48
	i = e + 4
	o = 508
	L = 1
i:
	if L == 0 {
		ap = n
		aq = i
		goto o
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if cK == 0 {
		N = n
		O = i
		P = o
		goto p
	}
	if uint32(o) < 4 {
		N = n
		O = i
		P = o
		goto p
	}
	al = n
	am = i
	aR = o
X:
	aS = *(*int32)(unsafe.Add(a, uint32(am)))
	bA = -2139062144
	if (16843008-aS|aS)&bA != bA {
		y = al
		z = am
		A = aR
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aS
	aT = 4
	bB = al + aT
	bC = am + aT
	aU = aR - aT
	if 3 < uint32(aU) {
		al = bB
		am = bC
		aR = aU
		goto X
	}
	N = bB
	O = bC
	P = aU
p:
	if P == 0 {
		ap = N
		aq = O
		goto o
	}
	y = N
	z = O
	A = P
d:
	an = y
	ao = z
	bD = A
Y:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(bE)
	if bE == 0 {
		ap = an
		aq = ao
		goto o
	}
	aV = 1
	bF = an + aV
	bG = ao + aV
	bH = bD - aV
	if bH != 0 {
		an = bF
		ao = bG
		bD = bH
		goto Y
	}
	ap = bF
	aq = bG
o:
	cL = 0
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(cL)
	cM = Fn28022(m, aq)
	a = m.M
	bI = 1
	if aM == bI {
		X = bI
		goto f
	}
	goto H
U:
	N = b
	O = e
	P = aN
	goto p
V:
	n = b
	i = e
	o = aN
	L = 1
	goto i
W:
	y = b
	z = e
	A = aN
	goto d
I:
	da = *(*int64)(unsafe.Add(a, uint32(p)+104))
	cN = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(p)+104)) = da + base.I64_extend_i32_u(cN+4)
	if bM == 20 {
		goto q
	}
	goto J
K:
	dc = *(*int64)(unsafe.Add(a, uint32(c)+104))
	cO = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = dc + base.I64_extend_i32_u(cO+4)
	if bP == 20 {
		goto r
	}
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(l1)+564)) = 2000
	cP = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(l1)+557)) = cP
	cQ = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	*(*uint8)(unsafe.Add(a, uint32(l1)+561)) = uint8(cQ)
	bR = 1
	bS = 0
	aW = x - bR
	if uint32(aW) < 3 {
		R = bS
		goto j
	}
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(f)+1)))
	*(*int32)(unsafe.Add(a, uint32(l1)+564)) = cR
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	if cS != 35 {
		goto Z
	}
	if uint32(aW) < 8 {
		R = bS
		goto j
	}
	bT = l1 + 557
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	*(*uint8)(unsafe.Add(a, uint32(bT)+4)) = uint8(cT)
	cU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(bT))) = cU
	aX = f + 9
aa:
	bU = 0
	aY = f + 1 - aX + aW
	if aY == bU {
		R = bU
		goto j
	}
	bV = 512
	if bV <= aY {
		goto ab
	}
	Q = aY
ac:
	if Q == 0 {
		R = Q
		goto j
	}
	base.MemoryCopy(m, b, aX, Q)
	R = Q
j:
	bW = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+562)) = uint8(bW)
	*(*uint8)(unsafe.Add(a, uint32(R+b))) = uint8(bW)
	X = bR
	goto f
Z:
	aX = f + 3
	goto aa
ab:
	Q = bV
	goto ac
s:
	cY = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+16)) = uint8(cY)
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+36)))
	if cZ != 0 {
		goto ad
	}
	S = 34
ae:
	if bL == 0 {
		goto t
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if S == c0 {
		goto t
	}
	bX = p + S<<3
	de = *(*int64)(unsafe.Add(a, uint32(bX)+8))
	*(*int64)(unsafe.Add(a, uint32(bX)+8)) = de + 1
t:
	if bO == 0 {
		goto g
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if S == c1 {
		goto g
	}
	bY = c + S<<3
	df = *(*int64)(unsafe.Add(a, uint32(bY)+8))
	*(*int64)(unsafe.Add(a, uint32(bY)+8)) = df + 1
	goto g
ad:
	S = 35
	goto ae
v:
	U = b
	V = g
	W = aZ
	goto l
w:
	q = b
	j = g
	r = aZ
	T = 1
	goto e
x:
	B = b
	C = g
	D = aZ
	goto b
}
func Fn9363(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, P, aA, aB, aC, Q, c, R, S, z, f, q, h, i, aD, g int32
	var A, j, r, T, s, U, aE, V, W, aF, X, Y, B, t, k, C int32
	var Z, aa, ab, ac, u, ad, aG, aH, D, aI, aJ, aK, ae, aL, af, aM int32
	var ag, ah, ai, aj, E, F, l, G, v, H, ak, aN, I, al, aO, aP int32
	var aQ, n, w, am, aR, J, an, aS, aT, aU, K, x, ao, aV, L, ap int32
	var aW, aX, e, aq, ar, aY, aZ, a0, d, a1, y, a2, N, as, a3, o int32
	var at, a4, a5, au, av, a6, p, a7, a8, aw, O, a9, ba, bb, bc, bd int32
	var ax, be, bf, ay, az, bg int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = b + l2*56
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = 1
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	Fn9364(m, aA, l1, P)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if aC == 0 {
		goto e
	}
	Q = b + 8
	c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	R = 1
l:
	if R == 0 {
		goto e
	}
	S = 0
	z = S
	f = S
m:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	h = z << 4
	i = q + h
	aD = *(*int32)(unsafe.Add(a, uint32(i)))
	g = *(*int32)(unsafe.Add(a, uint32(c+aD<<2)))
	A = g * 56
	j = *(*int32)(unsafe.Add(a, uint32(b+A)+4))
	if j < 0 {
		l = q
		G = g
		v = f
		H = j
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if r == 0 {
		k = g
		C = j
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+r<<2)))
	if g == T {
		k = g
		C = j
		goto g
	}
	s = A + Q
	U = T*56 - A
n:
	aE = *(*int32)(unsafe.Add(a, uint32(s-4)))
	if aE < 0 {
		goto o
	}
	X = 56
	Y = U - X
	if Y != 0 {
		s = s + X
		U = Y
		goto n
	}
	B = g
	t = j
p:
	if t < 0 {
		l = q
		G = B
		v = f
		H = t
		goto f
	}
	k = B
	C = t
g:
	Z = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if Z == 0 {
		e = f
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+Z<<2)))
	if k == aa {
		e = f
		goto b
	}
	ab = 56
	ac = k * ab
	u = ac + Q
	ad = aa*ab - ac
q:
	aG = *(*int32)(unsafe.Add(a, uint32(u-4)))
	if aG < 0 {
		goto r
	}
	ag = 56
	ah = ad - ag
	if ah != 0 {
		u = u + ag
		ad = ah
		goto q
	}
	ai = q
	aj = k
	E = f
	F = C
s:
	if 0 <= F {
		e = E
		goto b
	}
	l = ai
	G = aj
	v = E
	H = F
f:
	*(*int32)(unsafe.Add(a, uint32(b+G*56)+4)) = H | 32
	ak = *(*int32)(unsafe.Add(a, uint32(l+h)+4))
	if ak == 0 {
		n = l
		w = v
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c+ak<<2)))
	I = b + aN*56
	al = *(*int32)(unsafe.Add(a, uint32(I)+4))
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = al | 64
	if al < 0 {
		n = l
		w = v
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	Fn9364(m, aO, l1, I)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	n = aQ
	w = 1
h:
	am = *(*int32)(unsafe.Add(a, uint32(n+h)+8))
	if am == 0 {
		K = n
		x = w
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c+am<<2)))
	J = b + aR*56
	an = *(*int32)(unsafe.Add(a, uint32(J)+4))
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = an | 128
	if an < 0 {
		K = n
		x = w
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	Fn9364(m, aS, l1, J)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	K = aU
	x = 1
i:
	ao = *(*int32)(unsafe.Add(a, uint32(K+h)+12))
	if ao == 0 {
		e = x
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c+ao<<2)))
	L = b + aV*56
	ap = *(*int32)(unsafe.Add(a, uint32(L)+4))
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = ap | 256
	if ap < 0 {
		e = x
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	Fn9364(m, aW, l1, L)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	e = 1
b:
	aq = z + 1
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if uint32(aq) < uint32(ar) {
		z = aq
		f = e
		goto m
	}
	if e != 0 {
		R = ar
		goto l
	}
e:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+20)))
	if aY&32 == 0 {
		goto j
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aZ == 0 {
		goto j
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	d = b
t:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if a1 < 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(y+a2) <= uint32(y) {
		goto d
	}
	N = y * 28
	as = y
u:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	o = a3 + N
	at = int32(*(*uint8)(unsafe.Add(a, uint32(o+24))))
	if at != 70 {
		goto v
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(o+16)))
	if a5 != 2 {
		goto c
	}
w:
	au = o - 28
	av = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(av) <= uint32(au) {
		goto x
	}
k:
	O = 0
y:
	if O == 0 {
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ba = base.I32_div_s(O-a9, int32(7))
	bb = *(*int32)(unsafe.Add(a, uint32(a0+ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(b+bb*56)+4))
	if 0 <= bc {
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bd | 2048
d:
	ay = 56
	az = d + ay
	bg = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(az) < uint32(b+bg*ay) {
		d = az
		goto t
	}
j:
	return
a:
	return
o:
	V = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(i))) = V
	W = *(*int32)(unsafe.Add(a, uint32(c+V<<2)))
	aF = *(*int32)(unsafe.Add(a, uint32(b+W*56)+4))
	B = W
	t = aF
	goto p
r:
	if r == 0 {
		goto z
	}
	D = r
A:
	*(*int32)(unsafe.Add(a, uint32(i))) = D
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aJ = *(*int32)(unsafe.Add(a, uint32(c+D<<2)))
	Fn9364(m, aI, l1, b+aJ*56)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	aL = *(*int32)(unsafe.Add(a, uint32(ae+h)))
	af = *(*int32)(unsafe.Add(a, uint32(c+aL<<2)))
	aM = *(*int32)(unsafe.Add(a, uint32(b+af*56)+4))
	ai = ae
	aj = af
	E = 1
	F = aM
	goto s
z:
	aH = *(*int32)(unsafe.Add(a, uint32(u)))
	D = aH
	goto A
c:
	ax = as + 1
	be = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(ax) < uint32(be+bf) {
		N = N + 28
		as = ax
		goto u
	}
	goto d
v:
	if at != 127 {
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(o+16)))
	if a4 != 1 {
		goto w
	}
	goto c
x:
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	p = au
B:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(p+27))))
	if a7&6 == 0 {
		goto C
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if a8 == a6 {
		O = p
		goto y
	}
C:
	aw = p - 28
	if uint32(av) <= uint32(aw) {
		p = aw
		goto B
	}
	goto k
	goto k
}
func Fn9669(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, d, g, e, h, i, f, b, o, c, j, k int32
	l = *(*int32)(unsafe.Add(a, _consts[73]))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, _consts[74]))
	g = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if 24 <= uint32(g-e) {
		goto a
	}
	h = 40
	i = g - d
	if uint32(i) <= uint32(h) {
		goto b
	}
	f = i
c:
	b = Fn9490(m, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, _consts[74])) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + f
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 40
	c = b + 16
e:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	j = 64
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if n&j != 0 {
		goto f
	}
	k = 262
g:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	return c
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = e + 24
	c = e
	goto e
b:
	f = h
	goto c
d:
	return 0
f:
	k = 6
	goto g
}
func Fn9943(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, aS, c, e, aT, aU, v, aV, aW, T, w, U, V, W, D, E int32
	var X, Y, F, Z, aa, j, aX, aY, aZ, G, ab, a0, x, ac, H, a1 int32
	var a2, ad, a3, a4, ae, k, af, y, I, ag, ah, l, n, z, h, J int32
	var ai, aj, ak, K, a5, o, p, a6, al, am, a7, a8, an, a9, ba, bb int32
	var ao, q, L, ap, r, bc, bd, be, aq, bf, bg, bh, bi, bj, bk, ar int32
	var bl, bm, N, as, O, P, A, at, au, i, s, Q, R, av, bn, t int32
	var bo, aw, ax, bp, bq, ay, br, bs, B, az, b, bt, bu, f, aA, bv int32
	var bw, bx, by, bz, aB, aC, bA, bB, bC, bD, aD, bE, bF, aE, aF, bG int32
	var bH, bI, aG, bJ, bK, bL, aH, aI, aJ, bM, bN, aK, aL, aM, S, bO int32
	var bP, aN, u, aO, aP, bQ, g, bR, aQ, bS, aR, bT, bU, d, bV int32
	var bW int64
	_, _ = bw, bN
	C = 0
	aS = m.G0
	c = aS - 32
	m.G0 = c
	e = -1
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aT == C {
		d = e
		goto b
	}
	Fn9872(m, l1+12)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if aV != 64 {
		d = e
		goto b
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	if aW != 6 {
		d = e
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(v)+8))
	w = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if 255 < uint32(w) {
		d = e
		goto b
	}
	U = T + 16
	V = Fn28008(m, U, 37, w)
	a = m.M
	if V == 0 {
		goto h
	}
	W = U + w
	D = 0
	E = V
i:
	X = E + 1
	if X == W {
		d = e
		goto b
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	switch Y - 100 {
	case 0, 15:
		goto j
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		d = e
		goto b
	default:
	}
	if Y == 37 {
		F = D
		goto f
	}
	d = e
b:
	m.G0 = c + 32
	return d
k:
	Fn9882(m)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
g:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if j != aX-1 {
		d = e
		goto b
	}
	if w == 0 {
		goto l
	}
	G = 0
	if j != 0 {
		goto m
	}
	k = G
n:
	af = *(*int32)(unsafe.Add(a, uint32(v)+8))
	y = af + 16
	I = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ag = y + I
	ah = Fn28008(m, y, 37, I)
	a = m.M
	if ah == 0 {
		goto o
	}
	l = ah
	n = G
	z = y
	h = 0
	J = -1
	ai = C
p:
	aj = l + 1
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if ak == 37 {
		goto q
	}
	K = l
r:
	if z == K {
		goto s
	}
	a5 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(a5)
	o = K - z
	p = Fn9490(m, o&-8+24)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(p))) = 94489280513
	al = p + 16
	if o != 0 {
		goto t
	}
u:
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(o+al))) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = p
	if n == am {
		goto v
	}
	an = J
w:
	a9 = Fn9946(m, l0, n, c+8)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	ao = bb
	q = n + 1
	L = an
	ap = a9
x:
	switch ao&255 - 100 {
	case 0:
		goto y
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto z
	case 15:
		goto A
	default:
	}
	N = q
	as = h
	O = L
	P = ap
B:
	A = l + 2
	at = ag - A
	au = Fn28008(m, A, 37, at)
	a = m.M
	if au != 0 {
		l = au
		n = N
		z = A
		h = as
		J = O
		ai = P
		goto p
	}
	i = at
	s = N
	Q = A
	R = O
	av = P
C:
	if Q == ag {
		goto D
	}
	bn = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(bn)
	t = Fn9490(m, i&-8+24)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(t))) = 94489280513
	aw = t + 16
	if i != 0 {
		goto E
	}
F:
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(i+aw))) = uint8(ax)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = t
	if s == ax {
		goto G
	}
	ay = R
H:
	br = Fn9946(m, l0, s, c+8)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	B = s + 1
	az = ay
	b = br
I:
	bt = *(*int32)(unsafe.Add(a, _consts[75]))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+68))
	f = bu + az*28
	switch B - 1 {
	case 0:
		goto J
	case 1:
		goto K
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = B
	bN = 25637644
	aK = *(*int32)(unsafe.Add(a, _consts[75]))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+44))
	aM = 1
	*(*int32)(unsafe.Add(a, uint32(aK)+44)) = aL + aM
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aL
	S = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(S)
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(S)
	bO = 56
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(bO)
	bP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bP
	aN = *(*int32)(unsafe.Add(a, _consts[75]))
	u = *(*int32)(unsafe.Add(a, uint32(aN)+44))
	*(*int32)(unsafe.Add(a, uint32(aN)+44)) = u + aM
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	aO = B<<(uint(S)%32) + 12
	if 32 <= uint32(aO) {
		goto L
	}
M:
	if f != b {
		goto N
	}
d:
	Fn9443(m, k)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	d = 0
	goto b
h:
	j = 0
	goto g
O:
	j = F
	goto g
f:
	Z = E + 2
	aa = Fn28008(m, Z, 37, W-Z)
	a = m.M
	if aa != 0 {
		D = F
		E = aa
		goto i
	}
	goto O
j:
	F = D + 1
	goto f
l:
	aY = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aY)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 6
	aZ = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aZ
	d = 0
	goto b
m:
	ab = Fn9493(m, 24, j, 0)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	x = ab
	ac = j
	H = l1 + 16
P:
	a1 = *(*int32)(unsafe.Add(a, _consts[76]))
	if uint32(c) <= uint32(a1) {
		goto k
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[77]))
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	Fn9910(m, x, ad)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	Fn9911(m, a2, x, ad)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	ae = ac - 1
	if ae != 0 {
		x = x + 24
		ac = ae
		H = H + 4
		goto P
	}
	k = ab
	goto n
o:
	i = I
	s = G
	Q = y
	R = -1
	av = C
	goto C
q:
	K = aj
	goto r
s:
	ao = ak
	q = n
	L = J
	ap = ai
	goto x
t:
	base.MemoryCopy(m, al, z, o)
	goto u
v:
	a7 = *(*int32)(unsafe.Add(a, _consts[75]))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+64))
	an = a8
	goto w
c:
	if q == 0 {
		goto Q
	}
	ar = L
R:
	bl = Fn9946(m, l0, q, k+h*24)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	N = q + 1
	as = h + 1
	O = ar
	P = bl
	goto B
S:
	bh = Fn9906(m, r, 51, r, 0)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bh)+16)) = 6
	goto c
z:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aq = k + h*24
	bf = Fn9906(m, aq, 51, aq, 0)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bf)+16)) = 4
	goto c
A:
	r = k + h*24
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if bc != 1 {
		goto c
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	switch bd - 6 {
	case 0:
		goto c
	case 1:
		goto S
	default:
	}
	Fn11647(m, r+8)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto c
Q:
	bj = *(*int32)(unsafe.Add(a, _consts[75]))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+64))
	ar = bk
	goto R
D:
	B = s
	az = R
	b = av
	goto I
E:
	base.MemoryCopy(m, aw, Q, i)
	goto F
G:
	bp = *(*int32)(unsafe.Add(a, _consts[75]))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+64))
	ay = bq
	goto H
K:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aG
	bJ = 53
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(bJ)
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(f)+26)))
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(bK)
	bL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bL
	aH = *(*int32)(unsafe.Add(a, _consts[75]))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+44))
	*(*int32)(unsafe.Add(a, uint32(aH)+44)) = aI + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aI
	aJ = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aJ)
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(aJ)
	bM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bM
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aG
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = -1
	goto d
J:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	if aA != 1 {
		bE = 512
		*(*uint16)(unsafe.Add(a, uint32(b)+26)) = uint16(bE)
		bF = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = -1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = bF
		aE = *(*int32)(unsafe.Add(a, _consts[75]))
		aF = *(*int32)(unsafe.Add(a, uint32(aE)+44))
		*(*int32)(unsafe.Add(a, uint32(aE)+44)) = aF + 1
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = aF
		bG = 2
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bG)
		*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(aA)
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 6
		bH = 51
		*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(bH)
		bI = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bI
		goto d
	}
	bv = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bv)
	bw = 25637644
	bx = *(*int32)(unsafe.Add(a, _consts[75]))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+124))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aB = 4
	aC = by + bz<<(uint(aB)%32)
	bW = *(*int64)(unsafe.Add(a, uint32(aC)))
	bA = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bA
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bW
	bB = *(*int32)(unsafe.Add(a, _consts[75]))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+124))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(bC+bD<<(uint(aB)%32))+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -1
	goto d
L:
	aP = *(*int32)(unsafe.Add(a, _consts[75]))
	bQ = *(*int32)(unsafe.Add(a, uint32(aP)+44))
	*(*int32)(unsafe.Add(a, uint32(aP)+44)) = bQ + int32(uint32(aO)>>4) - 1
	goto M
N:
	g = b - 24
T:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(g+20))))
	switch bR - 54 {
	case 0:
		goto U
	case 1:
		goto V
	default:
	}
e:
	if g-4 != f {
		g = g - 28
		goto T
	}
	goto d
U:
	aR = g + 8
	bT = *(*int32)(unsafe.Add(a, uint32(aR)))
	if bT != -1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = u
	goto e
V:
	aQ = g + 8
	bS = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if bS != -1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	*(*int32)(unsafe.Add(a, uint32(aQ))) = u
	goto e
}
func Fn10319(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var W, e, X, j, l, z, A, B, b, n, Y, Z, aa, ab, p, ac int32
	var C, ad, D, ae, af, f, ag, ah, E, ai, aj, F, ak, al, am, q int32
	var an, G, ao, H, ap, aq, ar, I, as, J, at, au, av, K, aw, ax int32
	var ay, r, az, L, aA, N, aB, aC, aD, aE, g, aF, aG, aH, aI, aJ int32
	var O, aK, aL, P, aM, aN, c, h, aO, Q, aP, aQ, aR, aS, s, aT int32
	var d, aU, aV, t, aW, aX, u, aY, aZ, a0, a1, a2, R, a3, v, a4 int32
	var k, a5, o, a6, w, a7, a8, x, S, a9, i, ba, T, bb, bc, bd int32
	var be, y, bf, U, bg, V, bh, bi, bj, bk, bl int32
	var bm int64
	W = m.G0
	e = W - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + X
	l = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if l == 7 {
		goto l
	}
	if l == 10 {
		goto m
	}
	b = j
	n = l
n:
	if n != 8 {
		goto o
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ag + 1
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = l0 + ah
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	if ai != 0 {
		goto p
	}
	Fn10101(m, l0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	F = 25638056
q:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Fn10293(m, f, F, l0+ak, l1, l0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	q = l0 + am
	an = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if an == 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	ao = *(*int32)(unsafe.Add(a, uint32(G)))
	H = ao - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	if H != 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	Fn11804(m, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
f:
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	I = ar - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		goto b
	}
	Fn11600(m, f)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
b:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = e + 16
	return bl + 56
c:
	be = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	y = l0 + be
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(y)+9)))
	if bf == 0 {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(y)))
	bg = *(*int32)(unsafe.Add(a, uint32(U)))
	V = bg - 1
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	if V != 0 {
		goto g
	}
	bh = *(*int32)(unsafe.Add(a, uint32(y)))
	Fn11804(m, bh)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
g:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bj == 0 {
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bk)+8)) = 1
	goto b
d:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(aO) < 2 {
		goto r
	}
	Q = Fn11286(m, h)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if aQ&64 != 0 {
		s = Q
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aR - 1
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	s = aS
h:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = Fn10299(m, s, l0+aT, l0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	t = l0 + aV
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if aW == 0 {
		k = d
		goto i
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aX == 10 {
		goto s
	}
	v = d
t:
	a4 = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = a4
	k = v
i:
	bm = *(*int64)(unsafe.Add(a, uint32(t)))
	a5 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = a5
	*(*int64)(unsafe.Add(a, uint32(k))) = bm
	o = k
u:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a6 == 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(o)))
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = l0 + a8
	S = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(x))) = w
	if S&65280 == 0 {
		goto j
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = a9 + 1
j:
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if i == 0 {
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(i)))
	T = ba - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	if T == 0 {
		goto v
	}
	bc = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bc&-1008 != 0 {
		goto b
	}
	Fn11215(m, i)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto b
l:
	c = j
	goto d
m:
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	A = z + 8
	B = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	if B == 7 {
		c = A
		goto d
	}
	b = A
	n = B
	goto n
w:
	if uint32(n) <= 2 {
		goto x
	}
	Fn10294(m)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0+P)+8)))
	if aM != 0 {
		goto c
	}
	Fn10105(m, P, l0)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto c
o:
	if n != 6 {
		goto w
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Fn10292(m, b, l0+Y, l0+Z, l1, l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	p = l0 + ab
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if ac == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	ad = *(*int32)(unsafe.Add(a, uint32(C)))
	D = ad - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	if D != 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	Fn11804(m, ae)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		goto b
	}
a:
	return 0
p:
	F = E
	goto q
x:
	if l != 10 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	at = *(*int32)(unsafe.Add(a, uint32(J)+24))
	if at == 0 {
		goto e
	}
	au = Fn10102(m, J)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0+K)+8)))
	if aw == 0 {
		goto y
	}
z:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	r = l0 + ay
	az = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if az == 0 {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(r)))
	aA = *(*int32)(unsafe.Add(a, uint32(L)))
	N = aA - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	if N != 0 {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	Fn11804(m, aB)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
k:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aD&6 == 0 {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aE)+8)) = 0
	goto b
e:
	g = Fn11261(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	if aG != 2 {
		c = b
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aH + 1
	Fn11872(m, 8192, 8910350, 0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	O = aJ - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	if O != 0 {
		c = b
		goto d
	}
	Fn11322(m, g)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto c
y:
	Fn10105(m, K, l0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto z
r:
	s = h
	goto h
s:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	aY = *(*int32)(unsafe.Add(a, uint32(u)+24))
	if aY != 0 {
		goto A
	}
	R = u + 8
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+17)))
	if a3 == 0 {
		k = R
		goto i
	}
	v = R
	goto t
A:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	a1 = Fn10107(m, d, t, 2, int32(uint32(a0)>>31), e+12)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	o = a1
	goto u
v:
	Fn11804(m, i)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10402(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ah, b, ai, aj, f, ak, g, al, c, t, j, G, H, I, am, u int32
	var an, ao, ap, aq, ar, v, as, J, w, at, K, au, av, aw, ax, k int32
	var L, ay, N, az, x, o, y, O, aA, P, z, Q, p, q, aB, R int32
	var aC, aD, S, A, T, B, r, U, aE, aF, C, aG, aH, aI, l, aJ int32
	var aK, s, aL, aM, aN, aO, aP, V, aQ, d, W, X, Y, aR, aS, e int32
	var aT, aU, aV, aW, aX, aY, aZ, a0, n, a1, a2, Z, a3, D, aa, a4 int32
	var a5, h, a6, E, a7, a8, F, ab, a9, i, ba, ac, bb, ad, bc, ae int32
	var bd, af, ag, be int32
	var bf, bg int64
	ah = m.G0
	b = ah - 32
	m.G0 = b
	ai = *(*int32)(unsafe.Add(a, uint32(l4)+40))
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+16))
	g = ai + aj&-2
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if ak == al {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
e:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+36))
	C = m.T0[aF].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, U, 1, g)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if C == 0 {
		goto p
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if aP != 15 {
		V = C
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15
c:
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	d = aQ
b:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if W != 12 {
		goto q
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+16)))
	if aT&1 == 0 {
		goto i
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if aU == 10 {
		goto i
	}
	aV = Fn10385(m, e, l2, b+12, l4)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	h = aV
d:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if a6 == 0 {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	F = l4 + a8
	ab = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(F))) = E
	if ab&65280 == 0 {
		goto j
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = a9 + 1
j:
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if i == 0 {
		goto f
	}
	ba = *(*int32)(unsafe.Add(a, uint32(i)))
	ac = ba - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac == 0 {
		goto r
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if ad == 26 {
		goto s
	}
	af = i
	ag = ad
t:
	if ag&-1008 != 0 {
		goto f
	}
	Fn11215(m, af)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
f:
	m.G0 = b + 32
	return
o:
	c = *(*int32)(unsafe.Add(a, uint32(g)+8))
	t = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if 16 <= t {
		goto u
	}
	if 0 < t {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if k == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	if 2 <= uint32(L) {
		goto v
	}
	x = k
w:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+16))
	O = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(x)+12))
	P = *(*int32)(unsafe.Add(a, uint32(y+(O|aA)<<2)))
	if P == -1 {
		goto x
	}
	z = P + y
	Q = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if Q == o {
		B = z
		goto k
	}
	p = z
	q = Q
y:
	aB = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aB != O {
		goto g
	}
	if q == 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if R != aC {
		goto g
	}
	aD = Fn28009(m, q+16, o+16, R)
	a = m.M
	if aD == 0 {
		B = p
		goto k
	}
g:
	S = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if S == -1 {
		goto z
	}
	A = S + y
	T = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if T != o {
		p = A
		q = T
		goto y
	}
	B = A
k:
	r = B
l:
	if r == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	d = c
	goto b
u:
	j = t + f
	G = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if G == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	if c == 0 {
		goto A
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if H&7296 == 0 {
		d = c
		goto b
	}
	if H&128 != 0 {
		goto B
	}
	I = *(*int32)(unsafe.Add(a, _consts[78]))
	if I == 0 {
		goto C
	}
	u = I
D:
	an = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if u == an {
		goto E
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if ao&8 == 0 {
		goto F
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	ar = Fn11551(m, aq, u)
	a = m.M
	v = ar
m:
	if v != 0 {
		d = c
		goto b
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	J = as
G:
	if J&255 == 8 {
		goto H
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if av&128 != 0 {
		goto I
	}
	Fn10071(m, c, 8405036)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15
	d = c
	goto b
A:
	d = 0
	goto b
B:
	J = G
	goto G
C:
	am = Fn10033(m)
	a = m.M
	u = am
	goto D
E:
	v = 1
	goto m
F:
	v = 0
	goto m
H:
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	at = *(*int32)(unsafe.Add(a, uint32(j)+4))
	K = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	if K&65280 == 0 {
		d = c
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = au + 1
	d = c
	goto b
I:
	Fn10069(m, c)
	a = m.M
	aw = m.ExcPending
	if aw == 0 {
		goto J
	}
a:
	return
v:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if ay&64 == 0 {
		goto K
	}
L:
	N = Fn11286(m, k)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = N
	x = N
	goto w
K:
	*(*int32)(unsafe.Add(a, uint32(k))) = L - 1
	goto L
x:
	r = 0
	goto l
z:
	r = 0
	goto l
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = V
	goto c
p:
	aH = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+20))
	l = m.T0[aI].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, U, 1, g, b+16)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if l == b+16 {
		goto M
	}
	aO = *(*int32)(unsafe.Add(a, _consts[1]))
	if aO == 0 {
		V = l
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15
	goto c
M:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if aK != 10 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l)))
	aL = *(*int32)(unsafe.Add(a, uint32(s)))
	if aL != 1 {
		goto c
	}
	bf = *(*int64)(unsafe.Add(a, uint32(s)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aM
	*(*int64)(unsafe.Add(a, uint32(l))) = bf
	Fn9486(m, s)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto c
q:
	X = 25638056
	if W == 15 {
		h = X
		goto d
	}
	Y = 0
	Fn11878(m, Y, 8492228, Y)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Fn11805(m, b+16)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	h = X
	goto d
i:
	if d == 0 {
		goto n
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if aX&33554431 == 0 {
		goto n
	}
	aY = Fn10416(m, d, e, l2, b+12, l4)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	h = aY
	goto d
n:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if a0 != 10 {
		goto N
	}
	if l2 == e {
		h = e
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(Z)))
	D = Z
	aa = a3 + 1
O:
	*(*int32)(unsafe.Add(a, uint32(D))) = aa
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if a4 != 0 {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	h = e
	goto d
N:
	n = Fn9465(m)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(n))) = 111669149697
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 778
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = a2
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = bg
	D = n
	aa = 2
	goto O
P:
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a5
	goto Q
r:
	Fn11804(m, i)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto f
s:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if bc&2 == 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	af = ae
	ag = bd
	goto t
}
func Fn10591(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var W, d, X, b, w, c, f, x, Y, p, Z, aa, y, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, q, ak, z, al, am, r, an, ao, ap, aq int32
	var A, ar, as, at, au, av, aw, ax, k, g, B, C, D, ay, E, az int32
	var F, aA, h, aB, aC, aD, G, aE, aF, i, aG, H, I, J, aH, s int32
	var K, aI, n, aJ, aK, l, L, aL, aM, t, u, aN, N, aO, aP, O int32
	var aQ, aR, o, aS, aT, P, Q, aU, R, S, aV, aW, aX, T, e, aY int32
	var aZ int32
	var j, U, v, V float64
	var a0, a1 int64
	W = m.G0
	d = W - 48
	m.G0 = d
	X = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	b = l3 + X
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if w != 6 {
		goto l
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = l1
m:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if x == 4 {
		goto n
	}
	switch x {
	case 0:
		goto o
	case 1, 2, 3, 5:
		goto p
	default:
	case 6:
		goto q
	case 10:
		goto r
	}
	Fn10100(m, f, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
c:
	m.G0 = d + 48
	return
g:
	Fn10100(m, f, 0)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto c
h:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aS == 0 {
		goto s
	}
t:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if P == 10 {
		goto u
	}
	R = o
	S = P
v:
	switch S&255 - 2 {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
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
	case 8, 9, 13, 15:
		goto E
	case 10:
		goto F
	case 11:
		goto G
	case 12:
		goto H
	case 14:
		goto I
	case 16:
		goto J
	case 17:
		goto K
	default:
		T = 8710982
	}
L:
	e = T
b:
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	Fn11872(m, 2, 8566410, d)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto c
M:
	Fn10099(m, l3)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	o = 25638056
	goto h
N:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aB + 1
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aC != 0 {
		goto O
	}
	Fn10101(m, l3)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	G = 25638056
P:
	aE = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+28))
	i = m.T0[aF].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, G, 0, b)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if i != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
d:
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	O = aP - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if O != 0 {
		goto c
	}
	Fn11600(m, h)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto c
l:
	switch w {
	case 0:
		goto M
	default:
		o = l0
		goto h
	case 8:
		goto N
	}
i:
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = 0
	if g < C {
		goto R
	}
	D = g + 1
S:
	if uint32(B) < uint32(D) {
		goto T
	}
	if g < 0 {
		goto U
	}
	E = g
V:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(E+c+16))))
	F = az<<2 + 25643280
W:
	aA = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(b))) = aA
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = k
	g = k
	goto i
n:
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	k = ax
	goto e
X:
	av = Fn11642(m, f, 0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	k = av
	goto e
r:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	f = at + 8
	goto m
f:
	if r&64 == 0 {
		goto Y
	}
Z:
	Fn11872(m, 2, 8917271, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ap&64 != 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	A = aq - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		goto j
	}
	Fn9443(m, c)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto c
p:
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = am
	goto f
o:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ah&64 == 0 {
		goto aa
	}
ab:
	Fn10101(m, l3)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if q&64 != 0 {
		r = q
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	z = ak - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		r = q
		goto f
	}
	Fn9443(m, c)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto c
q:
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+43)) = uint8(Y)
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	Z = int32(*(*int8)(unsafe.Add(a, uint32(p)+16)))
	if 57 < Z {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(p)+12))
	y = 0
	ab = Fn11638(m, p+16, aa, d+44, y, 1, y, d+43)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 4 {
		goto g
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+43)))
	if ad == 1 {
		goto ac
	}
ad:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+44))
	g = ag
	goto i
a:
	return
ac:
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ae
	Fn11872(m, 2, 9284728, d+32)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto ad
aa:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ai + 1
	goto ab
Y:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = an + 1
	goto Z
j:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if as != 5 {
		goto X
	}
	j = *(*float64)(unsafe.Add(a, uint32(f)))
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(j)<<1) {
		k = 0
		goto e
	}
	if base.F64_lt(j, float64(-2.147483648e+09))|base.F64_gt(j, float64(2.147483647e+09)) == 0 {
		k = base.I32_trunc_sat_f64_s(j)
		goto e
	}
	U = float64(4.294967296e+09)
	v = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), U)), j)
	if base.F64_lt(v, float64(0)) != 0 {
		goto ae
	}
	V = v
af:
	k = base.I32_trunc_sat_f64_u(V)
	goto e
ae:
	V = base.F64_add(base.F64_ceil(v), U)
	goto af
R:
	D = C - g
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = g
	Fn11872(m, 2, 8955556, d+16)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	F = 25643204
	goto W
U:
	E = g + B
	goto V
O:
	G = l1
	goto P
Q:
	if i != b {
		goto ag
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if aK != 10 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if L == 1 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = L - 1
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(t)+12))
	N = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if N&65280 == 0 {
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aO + 1
	goto d
ag:
	H = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if H&65280 == 0 {
		n = i
		goto k
	}
	if H&255 == 10 {
		goto ai
	}
	s = i
aj:
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	aI = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aI + 1
	n = s
k:
	a0 = *(*int64)(unsafe.Add(a, uint32(n)))
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b))) = a0
	goto d
ai:
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	J = I + 8
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(I)+17)))
	if aH == 0 {
		n = J
		goto k
	}
	s = J
	goto aj
ah:
	a1 = *(*int64)(unsafe.Add(a, uint32(l)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aL
	*(*int64)(unsafe.Add(a, uint32(b))) = a1
	Fn9486(m, l)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto d
s:
	Fn10101(m, l3)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto t
J:
	T = 8705109
	goto L
x:
	e = 8780740
	goto b
w:
	e = 8800673
	goto b
E:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	e = 8493992
	goto b
I:
	e = 8896023
	goto b
H:
	e = 8891287
	goto b
B:
	e = 8414685
	goto b
G:
	e = 8839066
	goto b
F:
	e = 8839331
	goto b
D:
	e = 8869551
	goto b
A:
	e = 8758555
	goto b
z:
	e = 8494133
	goto b
y:
	e = 8459864
	goto b
C:
	aV = *(*int32)(unsafe.Add(a, uint32(R)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	e = aX + 16
	goto b
u:
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+16)))
	R = Q + 8
	S = aU
	goto v
}
func Fn11051(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, O, P, Q, y, e, i, j, R, S, k, T, U, V, b, f int32
	var l, n, W, X, o, Y, Z, aa, c, g, p, q, ab, ac, r, ad int32
	var ae, af, d, ag, ah, ai, s, aj, z, ak, A, al, am, an, ao, t int32
	var ap, B, aq, C, ar, as, at, au, u, av, D, aw, E, ax, ay, az int32
	var aA, aB, aC, aD, aE, aF, v, aG, F, aH, G, aI, aJ, aK, aL, aM int32
	var aN, w, aO, H, aP, I, aQ, aR, aS, aT, aU, aV, x, aW, J, aX int32
	var K, aY, aZ, a0, a1, L, a2, a3, a4, N, a5 int32
	_ = a0
	h = 0
	O = m.G0
	m.G0 = O - 32
	P = m.G0
	if P < h {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = l0 + Q
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if i&6 != 0 {
		goto o
	}
	switch i - 1 {
	case 0:
		goto p
	default:
		b = h
	case 7:
		goto q
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if l&6 != 0 {
		goto r
	}
	switch l - 1 {
	case 0:
		goto s
	default:
		c = h
	case 7:
		goto t
	}
c:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if p&6 != 0 {
		goto u
	}
	switch p - 1 {
	case 0:
		goto v
	default:
		d = h
	case 7:
		goto w
	}
d:
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	if ag != 0 {
		goto x
	}
	aA = *(*int32)(unsafe.Add(a, _consts[79]))
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(aA+aB<<2)))
	m.T0[aC].(func(*base.Module, int32, int32, int32, int32))(m, y, b, c, d)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if aE&6 == 0 {
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = l0 + aF
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(v)+9)))
	if aG == 0 {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	aH = *(*int32)(unsafe.Add(a, uint32(F)))
	G = aH - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G != 0 {
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	Fn11804(m, aI)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if aK&6 == 0 {
		goto i
	}
j:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0+aL)+8)) = 0
i:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if aM&6 == 0 {
		goto k
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = l0 + aN
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(w)+9)))
	if aO == 0 {
		goto l
	}
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	aP = *(*int32)(unsafe.Add(a, uint32(H)))
	I = aP - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto l
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	Fn11804(m, aQ)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if aS&6 == 0 {
		goto k
	}
l:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0+aT)+8)) = 0
k:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if aU&6 == 0 {
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	x = l0 + aV
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(x)+9)))
	if aW == 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	aX = *(*int32)(unsafe.Add(a, uint32(J)))
	K = aX - 1
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	if K != 0 {
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(x)))
	Fn11804(m, aY)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
e:
	a0 = 25493620
	a1 = *(*int32)(unsafe.Add(a, _consts[80]))
	L = a1 - 1
	*(*int32)(unsafe.Add(a, _consts[80])) = L
	if L == 0 {
		goto y
	}
z:
	a2 = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if a2 == 1 {
		goto A
	}
m:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = a4 + 56
B:
	a5 = m.G0
	m.G0 = a5 + 32
	return N
n:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if i == 2 {
		goto C
	}
	j = l0 + e
	R = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if R != 10 {
		b = j
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	b = S + 8
	goto b
C:
	b = l0 + e
	goto b
q:
	k = l0 + e
	T = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	switch T {
	case 0:
		goto D
	default:
		b = k
		goto b
	case 10:
		goto E
	}
p:
	b = e
	goto b
E:
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	b = V + 8
	goto b
D:
	Fn10105(m, e, l0)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		b = 25638056
		goto b
	}
a:
	return 0
r:
	if l == 2 {
		goto F
	}
	n = l0 + f
	W = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if W != 10 {
		c = n
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	c = X + 8
	goto c
F:
	c = l0 + f
	goto c
t:
	o = l0 + f
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	switch Y {
	case 0:
		goto G
	default:
		c = o
		goto c
	case 10:
		goto H
	}
s:
	c = f
	goto c
H:
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	c = aa + 8
	goto c
G:
	Fn10105(m, f, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	c = 25638056
	goto c
u:
	if p == 2 {
		goto I
	}
	q = l0 + g
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if ab != 10 {
		d = q
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	d = ac + 8
	goto d
I:
	d = l0 + g
	goto d
w:
	r = l0 + g
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	switch ad {
	case 0:
		goto J
	default:
		d = r
		goto d
	case 10:
		goto K
	}
v:
	d = g
	goto d
K:
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	d = af + 8
	goto d
J:
	Fn10105(m, g, l0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	d = 25638056
	goto d
x:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if ah&6 == 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = l0 + ai
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if aj == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(s)))
	ak = *(*int32)(unsafe.Add(a, uint32(z)))
	A = ak - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	Fn11804(m, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
f:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if an&6 == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = l0 + ao
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if ap == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	aq = *(*int32)(unsafe.Add(a, uint32(B)))
	C = aq - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	Fn11804(m, ar)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
g:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if at&6 == 0 {
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	u = l0 + au
	av = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if av == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	aw = *(*int32)(unsafe.Add(a, uint32(D)))
	E = aw - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E != 0 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	Fn11804(m, ax)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
h:
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = az
	goto B
y:
	*(*int32)(unsafe.Add(a, _consts[80])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto z
A:
	Fn10114(m, l0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto m
	goto m
}
func Fn11608(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ax, b, H, I, J, k, t, c, ay, g, az, K, aA, L, aB, N int32
	var aC, O, P, aD, Q, aE, i, u, aF, v, aG, R, aH, w, x, aI int32
	var aJ, aK, aL, aM, S, T, U, aN, q, V, aO, W, aP, X, Y, Z int32
	var y, aQ, aR, aS, aa, aT, f, aU, aV, aW, r, ab, z, A, ac, aX int32
	var aY, aZ, a0, ad, a1, a2, a3, ae, af, a4, ag, h, ah, ai, d, a5 int32
	var aj, a6, j, B, a7, C, a8, ak, a9, D, E, e, al, am, ba, l int32
	var bb, bc, bd, be, bf, bg, bh, bi, an, bj, ao, bk, bl, bm, bn, bo int32
	var bp, ap, aq, n, bq, ar, o, as, at, br, bs, bt, F, au, bu, p int32
	var bv, G, bw, bx, s, av, by, aw, bz int32
	var bA, bB, bC, bD int64
	_ = bo
	ax = m.G0
	b = ax - 16
	m.G0 = b
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	I = *(*int32)(unsafe.Add(a, uint32(H)+196))
	J = *(*int32)(unsafe.Add(a, uint32(H)+24))
	if J != 0 {
		goto n
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if f == 0 {
		r = f
		goto e
	}
	if I != 0 {
		r = f
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if aU != 23223184 {
		ab = f
		goto h
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if aV&64 == 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f
b:
	m.G0 = b + 16
	return
c:
	if I == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(n)+18)))
	if bq&32 == 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if ar == 0 {
		goto i
	}
	o = l0 + 44
	as = 0
	at = ar
q:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(o-4))))
	if br != 0 {
		goto r
	}
	F = at
s:
	au = as + 1
	if uint32(au) < uint32(F) {
		o = o + 16
		as = au
		at = F
		goto q
	}
i:
	bu = *(*int32)(unsafe.Add(a, uint32(n)+196))
	p = 0
	Fn10039(m, bu, l0, n, p, p, p, p, p)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(G)+18)))
	if bw&32 == 0 {
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(G)+24))
	if bx == 0 {
		goto b
	}
	s = l0 + 44
	av = 0
t:
	by = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = by & -3
	aw = av + 1
	bz = *(*int32)(unsafe.Add(a, uint32(G)+24))
	if uint32(aw) < uint32(bz) {
		s = s + 16
		av = aw
		goto t
	}
	goto b
h:
	z = *(*int32)(unsafe.Add(a, uint32(ab)+24))
	if z == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if A == 0 {
		goto u
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(A)+20))
	Fn11277(m, A, aZ+z, 0)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
v:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	a1 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = a1 | a3&32
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	if af == 0 {
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	ag = 32
	h = a4
	ah = af * 24
w:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h+8))))
	if ai == 0 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(h+20)))
	a5 = *(*int32)(unsafe.Add(a, uint32(h+16)))
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if ai == 12 {
		goto x
	}
	bC = *(*int64)(unsafe.Add(a, uint32(h+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = bC
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if a6 == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if a7 != 10 {
		goto y
	}
	if B != 1 {
		goto z
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	if ak&65280 == 0 {
		goto f
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(C)))
	D = a9
	E = C
k:
	*(*int32)(unsafe.Add(a, uint32(E))) = D + 1
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if d != 0 {
		goto A
	}
	bo = Fn11307(m, e, a5, b)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
j:
	ap = 24
	aq = ah - ap
	if aq != 0 {
		h = h + ap
		ah = aq
		goto w
	}
	goto c
e:
	if r == 0 {
		goto c
	}
	ab = r
	goto h
n:
	k = 0
B:
	t = l0 + k
	c = t + 32
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(t+41))))
	if ay == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	K = az - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	if K == 0 {
		goto C
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if L == 26 {
		goto D
	}
	O = g
	P = L
E:
	if P&-1008 != 0 {
		goto d
	}
	Fn11215(m, O)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
d:
	Q = k + (l1 + 32)
	bA = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(c))) = bB
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if aE == 0 {
		goto l
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aF != 10 {
		goto F
	}
	if u != 1 {
		goto G
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(i)+12))
	R = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if R&65280 == 0 {
		goto l
	}
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	w = aH
	x = v
m:
	*(*int32)(unsafe.Add(a, uint32(x))) = w + 1
l:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(t+40))))
	if aI != 10 {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+24))
	if aK == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+184))
	S = *(*int32)(unsafe.Add(a, uint32(aM+k>>2)))
	if S == 0 {
		goto H
	}
	y = S
I:
	aQ = *(*int32)(unsafe.Add(a, uint32(y)+28))
	if aQ&33554431 == 0 {
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn10111(m, aR+24, y)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
g:
	aa = k + 16
	if J<<4 != aa {
		k = aa
		goto B
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	r = aT
	goto e
C:
	Fn11804(m, g)
	a = m.M
	aA = m.ExcPending
	if aA == 0 {
		goto d
	}
a:
	return
D:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if aB&2 == 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(N)+4))
	O = N
	P = aC
	goto E
F:
	w = u
	x = i
	goto m
G:
	w = u
	x = i
	goto m
H:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	U = *(*int32)(unsafe.Add(a, uint32(T)+108))
	if U != 0 {
		goto J
	}
K:
	Z = 0
L:
	y = Z
	goto I
J:
	aN = *(*int32)(unsafe.Add(a, uint32(T)+104))
	q = aN
	V = U * 24
M:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(q+8))))
	if aO != 0 {
		goto N
	}
O:
	X = 24
	Y = V - X
	if Y != 0 {
		q = q + X
		V = Y
		goto M
	}
	goto K
N:
	W = *(*int32)(unsafe.Add(a, uint32(q)))
	aP = *(*int32)(unsafe.Add(a, uint32(W)))
	if aP == c-l0 {
		Z = W
		goto L
	}
	goto O
o:
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aW + 1
	goto p
u:
	ac = Fn11264(m, z)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ac
	Fn11272(m, ac)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto v
x:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(b))) = l0 + ag + (aj - (l1 + ag))
	goto f
y:
	D = B
	E = j
	goto k
z:
	D = B
	E = j
	goto k
A:
	al = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = al + 1
	bD = *(*int64)(unsafe.Add(a, uint32(b)))
	am = al * 24
	ba = *(*int32)(unsafe.Add(a, uint32(e)+16))
	l = am + ba
	bb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = bb
	*(*int64)(unsafe.Add(a, uint32(l))) = bD
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bc&64 != 0 {
		goto P
	}
	bd = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bd & -17
	be = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if be&64 == 0 {
		goto Q
	}
R:
	bg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bg == 0 {
		bh = *(*int32)(unsafe.Add(a, uint32(d)+12))
		bi = Fn11775(m, d+16, bh)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = bi
	}
P:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = d
	an = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = an
	bj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ao = (an | bj) << 2
	bk = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(ao+bk)))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(bm+ao))) = am
	bn = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bn + 1
	goto j
Q:
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bf + 1
	goto R
r:
	bs = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = bs | 2
	bt = *(*int32)(unsafe.Add(a, uint32(n)+24))
	F = bt
	goto s
}
func Fn11628(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, j, aj, ak, al, k, am, an, C, d, ao, D, E, p, b, l int32
	var q, r, c, s, t, ap, aq, F, G, u, ar, as, e, at, H, v int32
	var h, I, au, n, w, x, av, aw, J, K, ax, L, N, ay, az, aA int32
	var aB, O, P, o, Q, R, aC, y, S, T, z, U, V, W, f, g int32
	var aD, aE, X, Y, aF, Z, aG, aa, ab, aH, ac, aI, ad, ae, af, A int32
	var i, aJ, aK, ag, aL, aM, ah, ai, aN int32
	B = m.G0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	k = al << 2
	if 32769 <= uint32(k) {
		goto j
	}
	C = B - (k+15)&-16
	m.G0 = C
	d = C
k:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	D = ao << 2
	if D != 0 {
		goto l
	}
m:
	if j != 0 {
		goto n
	}
o:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if uint32(T) < 2 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	U = 12
	V = T * U
	W = z + V - U
	f = W
	g = z
p:
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	X = 4
	Y = g + X
	aF = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = f + X
	aG = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aG
	aa = 8
	ab = g + aa
	aH = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = f + aa
	aI = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aI
	*(*int32)(unsafe.Add(a, uint32(f))) = aD
	*(*int32)(unsafe.Add(a, uint32(Z))) = aF
	*(*int32)(unsafe.Add(a, uint32(ac))) = aH
	ad = 12
	ae = g + ad
	af = f - ad
	if uint32(ae) < uint32(af) {
		f = af
		g = ae
		goto p
	}
	A = V - 12
	i = z
q:
	aJ = *(*int32)(unsafe.Add(a, uint32(i+4)))
	aK = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if uint32(aK) < uint32(aJ) {
		goto r
	}
	ah = 12
	ai = i + ah
	if uint32(ai) < uint32(W) {
		A = A - ah
		i = ai
		goto q
	}
e:
	if 32769 <= uint32(k) {
		goto s
	}
f:
	m.G0 = B
	return
j:
	am = Fn9490(m, k)
	a = m.M
	an = m.ExcPending
	if an == 0 {
		d = am
		goto k
	}
b:
	return
l:
	base.MemoryFill(m, d, int32(255), D)
	goto m
n:
	E = aj + j*28
	p = -3 - ak
	b = E
	l = j
	q = j + 1
	r = E + 16
t:
	c = l - 1
	s = b - 4
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if t == 156 {
		goto c
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b-1))))
	if ap&6 == 0 {
		goto d
	}
	switch t - 55 {
	case 0, 17:
		goto d
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16:
		goto u
	default:
	}
	if t == 147 {
		goto d
	}
u:
	aq = *(*int32)(unsafe.Add(a, uint32(b-16)))
	F = int32(uint32(aq)>>4) + p
	G = d + F<<2
	u = *(*int32)(unsafe.Add(a, uint32(G)))
	if u == -1 {
		goto d
	}
	if u != l {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(G))) = -1
d:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b-3))))
	if as&6 == 0 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	at = *(*int32)(unsafe.Add(a, uint32(b-24)))
	H = int32(uint32(at)>>4) + p
	v = d + H<<2
	h = *(*int32)(unsafe.Add(a, uint32(v)))
	if h == -1 {
		goto x
	}
	I = base.B2i32(e == 127)
	if base.B2i32(I == 0)&base.B2i32(e != 70) != 0 {
		goto a
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b-12))))
	if au&1 == 0 {
		goto a
	}
	n = r
	w = q
y:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(n+8))))
	if base.B2i32(x != 127)&base.B2i32(x != 70) != 0 {
		goto g
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if av&1 == 0 {
		goto g
	}
	n = n + 28
	w = w + 1
	goto y
c:
	S = 28
	if c != 0 {
		b = b - S
		l = c
		q = q - 1
		r = r - S
		goto t
	}
	goto o
v:
	Fn11629(m, l0, F, c, u, l1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	goto w
a:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b-2))))
	if aA&6 == 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b-20)))
	O = int32(uint32(aB)>>4) + p
	P = d + O<<2
	o = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if base.B2i32(Q != 126)&base.B2i32(Q != 78) == 0 {
		goto z
	}
	if o != -1 {
		goto c
	}
	y = c
h:
	*(*int32)(unsafe.Add(a, uint32(P))) = y
	goto c
x:
	switch e - 155 {
	case 0, 12, 32, 33, 40, 41, 42:
		goto a
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 34, 35, 36, 37, 38, 39:
		goto i
	default:
	}
	switch e - 98 {
	case 0, 3:
		goto a
	case 1, 2:
		goto i
	default:
	}
	if e == 48 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(v))) = c - base.B2i32(e == 137)
	goto a
A:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	J = aw + h*28
	K = base.B2i32(x == 124) + w
	if h != K {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(v))) = c
	L = b - 20
	N = h - c
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(J)+16)))
	if ay&1 == 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(J)+8))
	*(*int32)(unsafe.Add(a, uint32(L))) = az + N
	goto a
g:
	goto A
B:
	Fn11630(m, l0, H, I, K, h)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	goto C
z:
	if o == -1 {
		goto c
	}
	R = -1
	if o == l {
		y = R
		goto h
	}
	Fn11629(m, l0, O, c, o, l1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	y = R
	goto h
r:
	ag = 12
	aL = base.I32_div_s(A, ag)
	Fn11753(m, i, aL+1, ag, 8565, 8566)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	goto e
s:
	Fn9443(m, d)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	goto f
	goto f
}
func Fn11660(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, F, G, H, s, i, j, t, I, J, K, b, L, N, c, u int32
	var v, O, d, k, w, x, l, n, o, y, P, Q, R, S, z, T int32
	var U, V, W, A, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, B int32
	var ai, aj, ak, C, p, q, r, D, al, am, g, h, e, f, an int32
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az float64
	var aA, aB int64
	E = m.G0
	m.G0 = E - 32
	F = m.G0
	if F < 0 {
		goto i
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	s = G | H<<4&240
	if s != 68 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	t = i - j
	if base.B2i32(i < j) != base.B2i32(t < 0) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	f = 0
c:
	an = m.G0
	m.G0 = an + 32
	return f
i:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	K = m.G0
	b = K - 32
	m.G0 = b
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if L == 10 {
		goto m
	}
	c = l1
n:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if u == 10 {
		goto o
	}
	d = l2
	k = u
p:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	x = (w<<4 | k) & 255
	if x != 68 {
		goto q
	}
	l = 0
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	y = n - o
	if base.B2i32(n < o) != base.B2i32(y < l) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
	e = l
a:
	m.G0 = b + 32
	f = e
	goto c
s:
	ar = *(*float64)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(ar, base.F64_convert_i32_s(J))
	f = 0
	goto c
t:
	aq = *(*float64)(unsafe.Add(a, uint32(l2)))
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(base.F64_convert_i32_s(I), aq)
	f = 0
	goto c
u:
	ao = *(*float64)(unsafe.Add(a, uint32(l2)))
	ap = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(ap, ao)
	f = 0
	goto c
j:
	switch s - 69 {
	case 0:
		goto t
	default:
		goto l
	case 15:
		goto s
	case 16:
		goto u
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(base.F64_convert_i32_s(i), base.F64_convert_i32_s(j))
	f = 0
	goto c
m:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = N + 8
	goto n
o:
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	d = v + 8
	k = O
	goto p
v:
	if w != 8 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+20))
	z = *(*int32)(unsafe.Add(a, uint32(S)+92))
	if z == 0 {
		goto g
	}
	T = m.T0[z].(func(*base.Module, int32, int32, int32, int32) int32)(m, 2, l0, c, d)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if T != 0 {
		goto d
	}
	e = 0
	goto a
w:
	av = *(*float64)(unsafe.Add(a, uint32(c)))
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(av, base.F64_convert_i32_s(Q))
	e = 0
	goto a
x:
	au = *(*float64)(unsafe.Add(a, uint32(d)))
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(base.F64_convert_i32_s(P), au)
	e = 0
	goto a
y:
	as = *(*float64)(unsafe.Add(a, uint32(d)))
	at = *(*float64)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(at, as)
	e = 0
	goto a
q:
	switch x - 69 {
	case 0:
		goto x
	default:
		goto v
	case 15:
		goto w
	case 16:
		goto y
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(base.F64_convert_i32_s(n), base.F64_convert_i32_s(o))
	e = l
	goto a
d:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if Z&254 == 4 {
		goto z
	}
	ab = Fn11658(m, c, b+16)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	if ab == -1 {
		goto A
	}
B:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ad&254 == 4 {
		goto C
	}
	af = Fn11658(m, d, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	if af != -1 {
		goto h
	}
A:
	Fn11659(m, 9227324, c, d)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	B = -1
	if l0 != c {
		g = B
		h = 0
		goto e
	}
	e = B
	goto a
g:
	if k&255 != 8 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+20))
	A = *(*int32)(unsafe.Add(a, uint32(W)+92))
	if A == 0 {
		goto d
	}
	X = m.T0[A].(func(*base.Module, int32, int32, int32, int32) int32)(m, 2, l0, c, d)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if X != 0 {
		goto d
	}
	e = 0
	goto a
b:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	e = g
	goto a
h:
	if l0 == c {
		goto D
	}
E:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	C = aj | ak<<4&240
	if C != 68 {
		goto F
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	D = q - r
	if base.B2i32(q < r) == base.B2i32(D < p) {
		goto G
	}
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(base.F64_convert_i32_s(q), base.F64_convert_i32_s(r))
	g = p
	h = 5
	goto e
z:
	aA = *(*int64)(unsafe.Add(a, uint32(c)))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aA
	goto B
C:
	aB = *(*int64)(unsafe.Add(a, uint32(d)))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ae
	*(*int64)(unsafe.Add(a, uint32(b))) = aB
	goto h
D:
	Fn11805(m, l0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	goto E
f:
	g = 0
	h = 5
	goto e
G:
	*(*int32)(unsafe.Add(a, uint32(l0))) = D
	g = p
	h = 4
	goto e
H:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	az = *(*float64)(unsafe.Add(a, uint32(b)+16))
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(az, base.F64_convert_i32_s(am))
	goto f
J:
	al = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ay = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(base.F64_convert_i32_s(al), ay)
	goto f
K:
	aw = *(*float64)(unsafe.Add(a, uint32(b)+16))
	ax = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(aw, ax)
	goto f
F:
	switch C - 70 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto H
	case 14:
		goto I
	case 15:
		goto K
	default:
		goto J
	}
}
func Fn13343(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, bA, p, q, Q, R, S, r, T, U, V, W, X, s, c int32
	var bB, Y, bC, Z, bD, aa, bE, ab, bF, ac, bG, ad, bH, ae, bI, af int32
	var bJ, ag, bK, ah, bL, ai, bM, aj, bN, ak, bO, al, bP, am, bQ, t int32
	var an, ao, ap, k, l, aq, u, f, ar, as, at, au, b, av, aw, ax int32
	var bR, ay, bS, az, bT, aA, bU, aB, bV, aC, bW, aD, bX, aE, bY, aF int32
	var bZ, aG, b0, aH, b1, aI, b2, aJ, b3, aK, b4, aL, b5, aM, aN, b6 int32
	var n, v, aO, aP, o, w, i, x, y, aQ, aR, aS, z, aT, aU, aV int32
	var A, aW, aX, b7, B, aY, aZ, a0, a1, C, D, a2, g, a3, a4, b8 int32
	var a5, b9, a6, ca, a7, cb, E, a8, a9, ba, j, F, bb, cc, bc, bd int32
	var G, be, bf, bg, H, bh, bi, cd, I, bj, bk, bl, bm, J, K, bn int32
	var h, bo, bp, ce, bq, cf, br, cg, bs, ch, L, bt, bu, bv, N, O int32
	var bw, ci, cj, bx, by, bz, P int32
	d = l0 & 65535
	e = int32(uint32(l0) >> 16)
	if l2 == 1 {
		goto f
	}
	if l1 != 0 {
		goto g
	}
	bz = 1
h:
	P = bz
b:
	return P
f:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	p = d + bA
	if 65520 < uint32(p) {
		goto i
	}
	q = p
j:
	Q = q + e
	R = Q << 16
	if 65520 < uint32(Q) {
		goto k
	}
	S = R
l:
	P = S | q
	goto b
i:
	q = p - 65521
	goto j
k:
	S = R + 983040
	goto l
g:
	if 16 <= uint32(l2) {
		goto m
	}
	if l2 == 0 {
		j = d
		F = e
		goto c
	}
	aR = l2 & 3
	if aR == 0 {
		goto n
	}
	aS = l2
	z = l1
	aT = d
	aU = e
	aV = aR
o:
	A = 1
	aW = z + A
	aX = aS - A
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	B = aT + b7
	aY = B + aU
	aZ = aV - A
	if aZ != 0 {
		aS = aX
		z = aW
		aT = B
		aU = aY
		aV = aZ
		goto o
	}
	a0 = aX
	a1 = aW
	C = B
	D = aY
p:
	if uint32(l2) < 4 {
		j = C
		F = D
		goto c
	}
	a2 = a0
	g = a1
	a3 = C
	a4 = D
q:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	a5 = a3 + b8
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	a6 = a5 + b9
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(g+2))))
	a7 = a6 + ca
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(g+3))))
	E = a7 + cb
	a8 = E + (a7 + (a6 + (a4 + a5)))
	a9 = 4
	ba = a2 - a9
	if ba != 0 {
		a2 = ba
		g = g + a9
		a3 = E
		a4 = a8
		goto q
	}
	j = E
	F = a8
c:
	bb = 65521
	cc = base.I32_rem_u_s(F, bb)
	if 65520 < uint32(j) {
		goto r
	}
	bc = j
s:
	P = cc<<16 | bc
	goto b
d:
	bz = by<<16 | bx
	goto h
a:
	bw = 65521
	ci = base.I32_rem_u_s(O, bw)
	cj = base.I32_rem_u_s(N, bw)
	bx = cj
	by = ci
	goto d
e:
	if uint32(i) < 4 {
		N = J
		O = K
		goto a
	}
	bn = bl
	h = bm
	bo = J
	bp = K
t:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	bq = bo + ce
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	br = bq + cf
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(h+2))))
	bs = br + cg
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(h+3))))
	L = bs + ch
	bt = L + (bs + (br + (bp + bq)))
	bu = 4
	bv = bn - bu
	if bv != 0 {
		bn = bv
		h = h + bu
		bo = L
		bp = bt
		goto t
	}
	N = L
	O = bt
	goto a
u:
	bd = i
	G = w
	be = x
	bf = y
	bg = aQ
v:
	H = 1
	bh = G + H
	bi = bd - H
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	I = be + cd
	bj = I + bf
	bk = bg - H
	if bk != 0 {
		bd = bi
		G = bh
		be = I
		bf = bj
		bg = bk
		goto v
	}
	bl = bi
	bm = bh
	J = I
	K = bj
	goto e
m:
	if 5552 <= uint32(l2) {
		goto w
	}
	ar = l1
	as = l2
	at = d
	au = e
x:
	b = ar
	av = as
	aw = at
	ax = au
y:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	ay = aw + bR
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	az = ay + bS
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	aA = az + bT
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	aB = aA + bU
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	aC = aB + bV
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	aD = aC + bW
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(b+6))))
	aE = aD + bX
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(b+7))))
	aF = aE + bY
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(b+8))))
	aG = aF + bZ
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(b+9))))
	aH = aG + b0
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(b+10))))
	aI = aH + b1
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b+11))))
	aJ = aI + b2
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b+12))))
	aK = aJ + b3
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b+13))))
	aL = aK + b4
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(b+14))))
	aM = aL + b5
	aN = 15
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(b+aN))))
	n = aM + b6
	v = ay + ax + az + aA + aB + aC + aD + aE + aF + aG + aH + aI + aJ + aK + aL + aM + n
	aO = 16
	aP = b + aO
	o = av - aO
	if uint32(aN) < uint32(o) {
		b = aP
		av = o
		aw = n
		ax = v
		goto y
	}
	if o == 0 {
		N = n
		O = v
		goto a
	}
	w = aP
	i = o
	x = n
	y = v
z:
	aQ = i & 3
	if aQ != 0 {
		goto u
	}
	bl = i
	bm = w
	J = x
	K = y
	goto e
w:
	r = l1
	T = l2
	U = d
	V = e
A:
	W = U
	X = V
	s = 0
B:
	c = r + s
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	Y = W + bB
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	Z = Y + bC
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	aa = Z + bD
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	ab = aa + bE
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	ac = ab + bF
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	ad = ac + bG
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(c+6))))
	ae = ad + bH
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(c+7))))
	af = ae + bI
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	ag = af + bJ
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(c+9))))
	ah = ag + bK
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(c+10))))
	ai = ah + bL
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(c+11))))
	aj = ai + bM
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(c+12))))
	ak = aj + bN
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(c+13))))
	al = ak + bO
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(c+14))))
	am = al + bP
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(c+15))))
	t = am + bQ
	an = Y + X + Z + aa + ab + ac + ad + ae + af + ag + ah + ai + aj + ak + al + am + t
	ao = s + 16
	if ao != 5552 {
		W = t
		X = an
		s = ao
		goto B
	}
	ap = 65521
	k = base.I32_rem_u_s(an, ap)
	l = base.I32_rem_u_s(t, ap)
	aq = 5552
	u = r + aq
	f = T - aq
	if 5551 < uint32(f) {
		r = u
		T = f
		U = l
		V = k
		goto A
	}
	if f == 0 {
		bx = l
		by = k
		goto d
	}
	if uint32(f) < 16 {
		w = u
		i = f
		x = l
		y = k
		goto z
	}
	ar = u
	as = f
	at = l
	au = k
	goto x
n:
	a0 = l2
	a1 = l1
	C = d
	D = e
	goto p
r:
	bc = j - bb
	goto s
}
func Fn14008(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, o, p, d, g, q, r, s, t, u, v, b, w, x, y, z int32
	var A, B, C, h, i, D, j, k, E, F, l, G, H, I, e, J int32
	var K, c, L, N, O, P, n, Q int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = *(*int32)(unsafe.Add(a, uint32(f)+116))
	p = *(*int32)(unsafe.Add(a, uint32(o)+40))
	d = p & 8
	if d != 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if g < 772 {
		goto e
	}
	if g == 65536 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	switch q - 1 {
	case 0:
		goto m
	default:
	case 2:
		goto n
	case 3, 4:
		goto o
	case 7:
		goto p
	case 12:
		goto q
	case 41:
		goto r
	case 42:
		goto s
	}
a:
	Fn15026(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto d
	}
	Fn15027(m, 8976964, 420, 8649652)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto d
	}
	n = 0
	Fn13998(m, l0, 10, 244, n, n)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto d
	}
	return 0
e:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	switch w - 1 {
	case 0:
		goto t
	default:
	case 2:
		goto u
	case 3, 4:
		goto v
	case 5:
		goto f
	case 6:
		goto g
	case 7:
		goto w
	case 9:
		goto x
	case 10:
		goto y
	case 12:
		goto z
	case 19:
		goto A
	case 49:
		goto B
	}
b:
	if l1 != 257 {
		goto a
	}
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 3
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = e
	if l0 == e {
		c = e
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	if J != 0 {
		c = e
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	c = K
i:
	L = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = L & -16
	N = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = N | 9
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = b
	return 1
m:
	switch l1 - 4 {
	case 0:
		b = 10
		goto c
	default:
		goto a
	case 9:
		goto C
	case 20:
		goto D
	}
s:
	if l1 != 20 {
		goto a
	}
	b = 12
	goto c
o:
	if l1 != 15 {
		goto a
	}
	b = 43
	goto c
p:
	if l1 != 11 {
		goto a
	}
	b = 4
	goto c
r:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+952))
	if r != 0 {
		goto E
	}
	switch l1 - 11 {
	case 0:
		goto F
	default:
		goto a
	case 2:
		b = 8
		goto c
	}
n:
	if l1 != 8 {
		goto a
	}
	b = 42
	goto c
q:
	if l1 != 2 {
		goto a
	}
	b = 3
	goto c
E:
	if l1 != 20 {
		goto a
	}
	b = 12
	goto c
F:
	b = 4
	goto c
C:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+2616))
	if t != 1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2616)) = 4
	u = Fn14070(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto d
	}
	if u == 0 {
		goto a
	}
	b = 8
	goto c
D:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+225)))
	if s&32 != 0 {
		goto a
	}
	b = 49
	goto c
d:
	return 0
t:
	if l1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 45
	return 1
y:
	if l1 != 20 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 12
	return 1
x:
	if l1 != 257 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 11
	return 1
A:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+2132))
	if I != 0 {
		goto G
	}
	if l1 != 257 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 11
	return 1
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 9
	return 1
w:
	if l1 != 14 {
		goto b
	}
	goto j
H:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G)+20)))
	if H&84 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 8
	return 1
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 7
	return 1
I:
	if l1 != 12 {
		goto b
	}
	goto k
g:
	switch l1 - 13 {
	case 0:
		goto H
	case 1:
		goto j
	default:
		goto b
	}
f:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	l = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if l&422 != 0 {
		goto I
	}
	if l1 != 12 {
		goto g
	}
	if l&72 != 0 {
		goto k
	}
	goto g
v:
	if l1 != 22 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+2108))
	if E == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 6
	return 1
u:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+952))
	if x != 0 {
		goto J
	}
	if l1 != 3 {
		goto l
	}
	if d == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 2
	return 1
B:
	if l1 != 2 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 3
	return 1
z:
	if l1 == 2 {
		goto K
	}
	if l1 != 3 {
		goto b
	}
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 2
	return 1
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 3
	return 1
J:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+2132))
	if y != 0 {
		goto L
	}
	if l1 != 257 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 11
	return 1
L:
	if l1 != 4 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 10
	return 1
l:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if z < 769 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+2200))
	if A == 0 {
		goto h
	}
	if l1 != 257 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	C = *(*int32)(unsafe.Add(a, uint32(B)+740))
	if C != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 11
		h = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+952)) = h
		return h
	}
h:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(i)+20)))
	if D&84 == 0 {
		goto M
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if j&422 == 0 {
		goto N
	}
	if l1 != 12 {
		goto b
	}
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 7
	return 1
M:
	if l1 != 11 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 4
	return 1
N:
	if j&72 != 0 {
		goto P
	}
	k = 0
Q:
	if k != 0 {
		goto O
	}
	if l1 != 14 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 9
	return 1
P:
	k = base.B2i32(l1 == 12)
	goto Q
G:
	if l1 != 4 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 10
	return 1
}
func Fn14641(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, R, k, s, S, T, U, D, V, b, W, X, Y, E, Z, t int32
	var aa, ab, F, ac, ad, ae, G, af, ag, u, ah, ai, n, aj, ak, al int32
	var H, am, I, an, ao, ap, aq, ar, as, at, J, au, av, aw, ax, ay int32
	var az, aA, aB, aC, v, aD, aE, w, c, o, d, aF, r, aG, aH, aI int32
	var x, aJ, K, aK, aL, aM, L, aN, aO, y, aP, aQ, aR, N, aS, p int32
	var aT, aU, aV, aW, aX, e, f, g, aY, aZ, O, a0, P, a1, a2, a3 int32
	var z, a4, a5, A, a6, q, a7, a8, a9, B, ba, bb, bc, bd, be, bf int32
	var bg, C, bh, bi, h, i, j, bj, bk, bl, Q int32
	_, _ = av, az
	l = 0
	R = m.G0
	k = R - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = l2
	s = Fn15169(m, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if s == 0 {
		goto i
	}
	b = Fn14198(m, 23350952)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if b == 0 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aa = Fn16134(m, s)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aa
	F = Fn14198(m, 23330376)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = F
	if F == 0 {
		goto k
	}
	if l0 == 0 {
		goto l
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = ag
m:
	if u <= 0 {
		goto d
	}
	ah = Fn16360(m, l3, k, u, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if 0 < ah {
		goto d
	}
	h = 0
	i = l
	j = b
b:
	Fn15126(m, h)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	Fn14193(m, j, 23350952)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	Fn14239(m, i)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	Q = 0
n:
	m.G0 = k + 32
	return Q
e:
	h = l
	i = l
	j = 0
	goto b
a:
	return 0
i:
	Fn15026(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn15027(m, 8989985, 64, 8419250)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	D = 0
	Fn15028(m, 13, 108, D, D)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto e
j:
	Fn15026(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn15027(m, 8989985, 69, 8419250)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	E = 0
	Fn15028(m, 13, 524301, E, E)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto e
k:
	Fn15026(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn15027(m, 8989985, 77, 8419250)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	G = 0
	Fn15028(m, 13, 524301, G, G)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	h = 0
	i = l
	j = b
	goto b
d:
	n = Fn15125(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if n == 0 {
		goto o
	}
	I = 0
	an = Fn15127(m, n, l0, I, k, I)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		h = n
		i = l
		j = b
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aq = Fn15162(m, n, ap)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq <= 0 {
		goto p
	}
	av = Fn15030(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if l2 != -1 {
		goto f
	}
	ax = Fn15141(m, n, 7, 0, k+28)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if 0 < ax {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = 799
f:
	az = Fn15031(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn15126(m, n)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if s == 37 {
		goto q
	}
	v = -1
r:
	aD = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn14239(m, aD)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(k)+28))
	c = 0
	o = 524301
	d = Fn14198(m, 23351032)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if d == 0 {
		e = c
		f = o
		g = 189
		goto c
	}
	r = Fn14153(m, 4)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if r == 0 {
		e = c
		f = o
		g = 193
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = r
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = 4
	x = Fn15905(m, 16, 8989985, 206)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = x
	if x == 0 {
		P = c
		goto s
	}
	K = 16
	*(*int32)(unsafe.Add(a, uint32(r))) = K
	aK = Fn16360(m, l3, x, K, 0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK <= 0 {
		goto t
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if l1 <= 0 {
		goto u
	}
	L = l1
v:
	aN = Fn14099(m, aM, L)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN == 0 {
		e = c
		f = o
		g = 222
		goto c
	}
	if v <= 0 {
		goto g
	}
	y = Fn14153(m, 2)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = y
	if y == 0 {
		e = c
		f = o
		g = 230
		goto c
	}
	aQ = Fn14099(m, y, v)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ != 0 {
		goto g
	}
	e = c
	f = o
	g = 234
c:
	Fn15026(m)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	Fn15027(m, 8989985, g, 8419543)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	O = 0
	Fn15028(m, 13, f, O, O)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	P = e
s:
	Fn14193(m, d, 23351032)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	Fn14239(m, P)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	z = 0
w:
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	if z == 0 {
		goto x
	}
	q = Fn14198(m, 23330696)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if q == 0 {
		goto y
	}
	bb = Fn16134(m, 161)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bb
	bd = Fn14138(m, 23350952, b, q+4)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd == 0 {
		goto z
	}
	Fn14193(m, b, 23350952)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	Q = q
	goto n
l:
	u = 0
	goto m
o:
	Fn15026(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn15027(m, 8989985, 92, 8419250)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	H = 0
	Fn15028(m, 13, 524294, H, H)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	h = 0
	i = l
	j = b
	goto b
p:
	Fn15026(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn15027(m, 8989985, 100, 8419250)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	J = 0
	Fn15028(m, 13, 114, J, J)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	h = n
	i = l
	j = b
	goto b
q:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = aC
	goto r
A:
	Fn14193(m, d, 23351032)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	z = p
	goto w
t:
	e = c
	f = 524324
	g = 214
	goto c
u:
	L = 2048
	goto v
g:
	if w <= 0 {
		goto h
	}
	if w == 163 {
		goto h
	}
	N = Fn14241(m, w, 5, 0)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = N
	if N == 0 {
		e = c
		f = 524299
		g = 243
		goto c
	}
h:
	p = Fn14198(m, 23330696)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if p == 0 {
		goto B
	}
	aU = Fn16134(m, 69)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aU
	aW = Fn14138(m, 23351032, d, p+4)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW != 0 {
		goto A
	}
	e = p
	f = o
	g = 262
	goto c
B:
	e = c
	f = 524299
	g = 252
	goto c
x:
	Fn15026(m)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	Fn15027(m, 8989985, 130, 8419250)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	A = 0
	Fn15028(m, 13, 524301, A, A)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	h = 0
	i = A
	j = b
	goto b
y:
	Fn15026(m)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Fn15027(m, 8989985, 137, 8419250)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	B = 0
	Fn15028(m, 13, 524299, B, B)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	h = 0
	i = B
	j = b
	goto b
z:
	Fn15026(m)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	Fn15027(m, 8989985, 147, 8419250)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	C = 0
	Fn15028(m, 13, 524301, C, C)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	h = C
	i = q
	j = b
	goto b
}
func Fn14704(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, b, af, e, ag, ah, J, l, u, ai, aj, ak, n, B, C, K int32
	var al, L, am, v, c, an, ao, N, O, P, Q, R, o, w, p, q int32
	var x, ap, aq, ar, f, h, y, as, at, au, av, aw, ax, ay, az, aA int32
	var aB, aC, S, aD, aE, aF, aG, aH, aI, i, j, k, T, aJ, U, aK int32
	var D, r, s, E, aL, aM, V, aN, aO, z, aP, g, aQ, aR, d, aS int32
	var aT, aU, aV, aW, aX, aY, W, aZ, a0, X, t, F, a1, a2, Y, a3 int32
	var a4, Z, aa, a5, ab, a6, a7, G, a8, a9, ba, bb, bc, bd, ac, be int32
	var ad, bf, H, bg, bh, bi, I, bj, A int32
	var bk, bl int64
	ae = m.G0
	b = ae - 32
	m.G0 = b
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = Fn14690(m, l1, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if e != 0 {
		goto m
	}
	Fn15026(m)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	Fn15027(m, 8982965, 29, 8474738)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	G = 0
	Fn15028(m, 13, 172, G, G)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	A = G
d:
	m.G0 = b + 32
	return A
e:
	Fn16527(m, H, 9610)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	Fn15027(m, 8982965, 35, 8474738)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	I = 0
	Fn15028(m, 13, 219, I, I)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	A = I
	goto d
b:
	Fn15026(m)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	Fn15027(m, 8982965, 102, 8792259)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)+8))
	be = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = be
	if ac != 0 {
		goto n
	}
	ad = B
o:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ad
	Fn15028(m, 13, 218, 8560443, b+16)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	H = c
	goto e
i:
	Fn15026(m)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	Fn15027(m, 8982965, 107, 8792259)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	Fn15028(m, 13, 218, 8560408, b)
	a = m.M
	bb = m.ExcPending
	if bb == 0 {
		H = 0
		goto e
	}
a:
	return 0
m:
	if e == 0 {
		goto p
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	J = ah
q:
	if J <= 0 {
		A = 1
		goto d
	}
	l = 0
r:
	u = 0
	if e == u {
		n = u
		goto f
	}
	if l < 0 {
		n = u
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if ai <= l {
		n = u
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+l<<2)))
	n = ak
f:
	B = *(*int32)(unsafe.Add(a, uint32(n)+8))
	C = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	K = Fn16139(m, C)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if K == 0 {
		goto s
	}
	v = K
t:
	c = Fn16863(m, B)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if c == 0 {
		goto i
	}
	if c == 0 {
		goto u
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	N = ao
v:
	if N <= 0 {
		goto w
	}
	Q = -1
	R = 0
	o = R
	w = R
	p = Q
	q = Q
x:
	x = 0
	if c == x {
		f = x
		goto g
	}
	if o < 0 {
		f = x
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if ap <= o {
		f = x
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+o<<2)))
	f = ar
g:
	h = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if h == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)+4))
	as = Fn28015(m, y, 8674561)
	a = m.M
	if as == 0 {
		goto y
	}
	ax = Fn28015(m, y, 8421346)
	a = m.M
	if ax == 0 {
		goto z
	}
	aC = Fn28015(m, y, 8720695)
	a = m.M
	if aC == 0 {
		goto A
	}
	aG = Fn28015(m, y, 8537559)
	a = m.M
	if aG != 0 {
		goto b
	}
	aH = Fn28015(m, h, 8720646)
	a = m.M
	if aH == 0 {
		goto B
	}
	aI = Fn28015(m, h, 8818017)
	a = m.M
	if aI != 0 {
		goto b
	}
	i = 1
	j = p
	k = q
c:
	T = o + 1
	if c == 0 {
		goto C
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	U = aJ
D:
	if T < U {
		o = T
		w = i
		p = j
		q = k
		goto x
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	D = i
	r = j
	s = k
	E = aK
E:
	if 0 < v {
		goto F
	}
G:
	Fn15026(m)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Fn15027(m, 8987422, 199, 8937726)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	V = 0
	Fn15028(m, 13, 524550, V, V)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	F = 0
j:
	if F == 0 {
		goto H
	}
	Fn16527(m, c, 9610)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	Z = 1
	aa = l + Z
	if e == 0 {
		goto I
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	ab = a5
J:
	if aa < ab {
		l = aa
		goto r
	}
	A = Z
	goto d
p:
	J = -1
	goto q
s:
	L = Fn16140(m, C)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if L == 0 {
		goto i
	}
	v = L
	goto t
u:
	N = -1
	goto v
w:
	O = -1
	P = 0
	D = P
	r = O
	s = O
	E = P
	goto E
y:
	at = Fn28006(m, h, b+28, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if aw != 0 {
		goto b
	}
	i = w
	j = at
	k = q
	goto c
z:
	ay = Fn28006(m, h, b+28, 0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if aB != 0 {
		goto b
	}
	i = w
	j = p
	k = ay
	goto c
A:
	S = b + 24
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	aD = Fn14712(m, h, 124, 1, 9607, S)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aF != 0 {
		i = w
		j = p
		k = q
		goto c
	}
	goto b
B:
	i = 2
	j = p
	k = q
	goto c
C:
	U = -1
	goto D
k:
	aO = *(*int32)(unsafe.Add(a, _consts[82]))
	if aO == 0 {
		goto K
	}
L:
	g = Fn14131(m, v)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if g == 0 {
		goto l
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if aR&1 == 0 {
		goto l
	}
	t = g
M:
	if 0 <= r {
		goto N
	}
O:
	if 0 <= s {
		goto P
	}
Q:
	if E != 0 {
		goto R
	}
S:
	if D != 0 {
		goto T
	}
U:
	F = 1
	goto j
F:
	if r <= s {
		goto k
	}
	if r|s < 0 {
		goto k
	}
	goto G
V:
	if g != 0 {
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	X = 1
X:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = X
	t = d
	goto M
h:
	Fn15026(m)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	Fn15027(m, 8987422, 205, 8937726)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	W = 0
	Fn15028(m, 13, 524301, W, W)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	F = 0
	goto j
K:
	z = Fn16514(m, 9415)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if z != 0 {
		goto Y
	}
Z:
	*(*int32)(unsafe.Add(a, _consts[82])) = z
	if z == 0 {
		goto h
	}
	goto L
Y:
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = 9416
	goto Z
l:
	d = Fn15906(m, 20, 8987422, 171)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if d == 0 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, _consts[82]))
	aU = Fn16524(m, aT, d)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU != 0 {
		goto V
	}
	Fn15908(m, d, 8987422, 174)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto h
W:
	bk = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(d))) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bl
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	X = a0 | 1
	goto X
N:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = r
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = s
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = E
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = D | 1
	goto U
H:
	Fn15026(m)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	Fn15027(m, 8982965, 113, 8792259)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	Y = 0
	Fn15028(m, 13, 524301, Y, Y)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	H = c
	goto e
I:
	ab = -1
	goto J
n:
	ad = ac
	goto o
}
func Fn14962(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, bf, b, c, bg, bh, ai, bi, bj, o, bk, aj, ak, bl, G, w int32
	var bm, bn, bo, p, bp, s, bq, br, al, bs, bt, bu, bv, bw, am, H int32
	var an, bx, ao, ap, t, u, by, bz, bA, q, bB, aq, I, ar, bC, as int32
	var at, J, bD, bE, au, K, av, bF, aw, ax, L, bG, bH, ay, N, az int32
	var bI, aA, aB, O, bJ, bK, aC, x, P, bL, Q, bM, aD, aE, bN, aF int32
	var bO, y, R, bP, S, bQ, aG, aH, bR, aI, bS, z, T, bT, U, bU int32
	var aJ, aK, bV, aL, bW, bX, bY, aM, A, V, bZ, W, b0, aN, aO, b1 int32
	var aP, h, i, r, b2, aQ, X, b3, b4, b5, aR, b6, n, b7, b8, b9 int32
	var aS, ca, aT, Y, j, k, Z, B, cb, cc, cd, g, ce, cf, cg, ch int32
	var aa, v, ab, aU, aV, C, ac, ci, ad, cj, aW, aX, ck, aY, cl, cm int32
	var aZ, cn, co, a0, D, ae, cp, af, cq, a1, a2, cr, a3, a4, cs, ct int32
	var cu, E, ag, cv, ah, cw, a5, a6, cx, a7, cy, cz, a8, cA, cB, cC int32
	var cD, cE, cF, cG, a9, cH, cI, F, cJ, cK, ba, cL, cM, bb, cN, cO int32
	var cP, cQ, cR, l, bc, bd, e, f, cS, cT, cU, cV, cW int32
	var be int64
	_, _, _, _, _, _ = cy, cC, cN, cP, cS, cV
	d = 0
	bf = m.G0
	b = bf - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	ai = 1
	bi = bh | ai
	*(*uint8)(unsafe.Add(a, uint32(l1)+16)) = uint8(bi)
	be = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = be
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bj + ai
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l0 == d {
		goto q
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = 0
	if o == w {
		p = w
		goto f
	}
	if G < 0 {
		p = w
		goto f
	}
	bm = *(*int32)(unsafe.Add(a, uint32(o)))
	if bm <= G {
		p = w
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(bn+G<<2)))
	p = bo
f:
	if p != 0 {
		goto r
	}
	s = d
s:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	br = bq & 253
	*(*uint8)(unsafe.Add(a, uint32(l1)+16)) = uint8(br)
	al = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if al == 0 {
		goto j
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bt = m.T0[al].(func(*base.Module, int32, int32, int32) int32)(m, p, l0, bs)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt <= 0 {
		goto j
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	bw = bv | 2
	*(*uint8)(unsafe.Add(a, uint32(l1)+16)) = uint8(bw)
	e = 1
	f = d
b:
	cS = Fn14951(m, f)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cV = Fn14297(m, cU)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bg
	m.G0 = b + 32
	return e
c:
	e = 0
	f = d
	goto b
e:
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b2 == 0 {
		goto c
	}
	aQ = 0
	X = Fn14304(m, i, 133, aQ, aQ)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if X < 0 {
		goto t
	}
	n = Fn14952(m, i)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if n == 0 {
		goto u
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aT <= 0 {
		goto v
	}
	Y = aT + 1
	j = h
w:
	k = 0
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	B = Y - 2
	if Z == k {
		g = k
		goto g
	}
	if B < 0 {
		g = k
		goto g
	}
	cb = *(*int32)(unsafe.Add(a, uint32(Z)))
	if cb <= B {
		g = k
		goto g
	}
	cc = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(cc+B<<2)))
	g = cd
g:
	if g != 0 {
		goto x
	}
	aa = k
	v = k
	ab = k
	aU = k
y:
	if r == 0 {
		goto z
	}
	cl = Fn14985(m, r, aa, g+16)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if cl == 0 {
		l = j
		goto d
	}
k:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aZ != 0 {
		goto A
	}
B:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if a0 != 0 {
		goto C
	}
D:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if a4&4 != 0 {
		goto h
	}
	cs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if cs == 0 {
		goto h
	}
	if v == 0 {
		goto h
	}
	ct = a4 | 4
	*(*uint8)(unsafe.Add(a, uint32(l1)+16)) = uint8(ct)
	cu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = v
	ag = cu
E:
	cv = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	ah = Fn15868(m, cv)
	a = m.M
	cw = int32(*(*int8)(unsafe.Add(a, uint32(ag))))
	a5 = Fn15868(m, cw)
	a = m.M
	if ah != a5 {
		a7 = a5
		goto F
	}
	a6 = 1
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if cx != 0 {
		E = E + a6
		ag = ag + a6
		goto E
	}
	a7 = ah
F:
	if ah-a7 != 0 {
		l = j
		goto d
	}
h:
	cy = Fn14304(m, i, 128, X, 0)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	a8 = 0
	cA = Fn14304(m, i, 133, a8, a8)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if cA != X {
		e = j
		f = n
		goto b
	}
	cC = Fn15030(m)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	cG = cE&251 | cF&4
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(cG)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cH = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(ab)+52))
	F = m.T0[cI].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, aU, n, cH, 9736, b+12, 9737, a9+28)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	ba = cK & 2
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	cM = ba | cL&253
	*(*uint8)(unsafe.Add(a, uint32(l1)+16)) = uint8(cM)
	if ba != 0 {
		goto G
	}
	bb = F
H:
	if bb == 0 {
		goto I
	}
	cP = Fn15031(m)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if cR&1 != 0 {
		e = F
		f = n
		goto b
	}
	l = F
d:
	bc = 1
	bd = Y - bc
	if uint32(bc) < uint32(bd) {
		Y = bd
		j = l
		goto w
	}
	e = l
	f = n
	goto b
q:
	if o != 0 {
		goto J
	}
	ak = 0
K:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ak
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = d
	i = bl
	r = d
	goto e
J:
	if o == 0 {
		goto L
	}
	bk = *(*int32)(unsafe.Add(a, uint32(o)))
	aj = bk
M:
	ak = aj
	goto K
L:
	aj = -1
	goto M
r:
	bp = *(*int32)(unsafe.Add(a, uint32(p)))
	s = bp
	goto s
j:
	if l0 == 0 {
		goto l
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	if am == 0 {
		goto l
	}
	H = l0
	an = am
N:
	bx = Fn28015(m, 8999763, an)
	a = m.M
	if bx == 0 {
		goto O
	}
	ao = H + 20
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if ap != 0 {
		H = ao
		an = ap
		goto N
	}
l:
	t = 0
P:
	if t == 0 {
		goto c
	}
	u = 0
	by = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if by != 5 {
		e = u
		f = d
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(t)+12))
	q = Fn14356(m, bz, bA)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	if q == 0 {
		goto c
	}
	if l0 == 0 {
		goto m
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aq == 0 {
		goto m
	}
	I = l0
	ar = aq
Q:
	bC = Fn28015(m, 8809701, ar)
	a = m.M
	if bC == 0 {
		goto R
	}
	as = I + 20
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if at != 0 {
		I = as
		ar = at
		goto Q
	}
m:
	J = 0
S:
	if J != 0 {
		goto T
	}
U:
	if l0 == 0 {
		goto n
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	if au == 0 {
		goto n
	}
	K = l0
	av = au
V:
	bF = Fn28015(m, 8803039, av)
	a = m.M
	if bF == 0 {
		goto W
	}
	aw = K + 20
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if ax != 0 {
		K = aw
		av = ax
		goto V
	}
n:
	L = 0
X:
	if L != 0 {
		goto Y
	}
Z:
	if l0 == 0 {
		goto o
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ay == 0 {
		goto o
	}
	N = l0
	az = ay
aa:
	bI = Fn28015(m, 8809554, az)
	a = m.M
	if bI == 0 {
		goto ab
	}
	aA = N + 20
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if aB != 0 {
		N = aA
		az = aB
		goto aa
	}
o:
	O = 0
ac:
	if O == 0 {
		goto i
	}
	bJ = Fn16008(m, O, c)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ == 0 {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aC == 0 {
		goto i
	}
	x = aC
	P = 8639068
ad:
	bL = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	Q = Fn15868(m, bL)
	a = m.M
	bM = int32(*(*int8)(unsafe.Add(a, uint32(P))))
	aD = Fn15868(m, bM)
	a = m.M
	if Q != aD {
		aF = aD
		goto ae
	}
	aE = 1
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bN != 0 {
		x = x + aE
		P = P + aE
		goto ad
	}
	aF = Q
ae:
	if Q-aF == 0 {
		goto p
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	y = bO
	R = 8638262
af:
	bP = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	S = Fn15868(m, bP)
	a = m.M
	bQ = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	aG = Fn15868(m, bQ)
	a = m.M
	if S != aG {
		aI = aG
		goto ag
	}
	aH = 1
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bR != 0 {
		y = y + aH
		R = R + aH
		goto af
	}
	aI = S
ag:
	if S-aI == 0 {
		goto p
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = bS
	T = 8638262
ah:
	bT = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	U = Fn15868(m, bT)
	a = m.M
	bU = int32(*(*int8)(unsafe.Add(a, uint32(T))))
	aJ = Fn15868(m, bU)
	a = m.M
	if U != aJ {
		aL = aJ
		goto ai
	}
	aK = 1
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if bV != 0 {
		z = z + aK
		T = T + aK
		goto ah
	}
	aL = U
ai:
	if U-aL != 0 {
		goto i
	}
p:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	bX = bW | 4
	*(*uint8)(unsafe.Add(a, uint32(l1)+16)) = uint8(bX)
i:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bY == 0 {
		h = u
		i = q
		r = s
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aM == 0 {
		h = u
		i = q
		r = s
		goto e
	}
	A = aM
	V = 8971261
aj:
	bZ = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	W = Fn15868(m, bZ)
	a = m.M
	b0 = int32(*(*int8)(unsafe.Add(a, uint32(V))))
	aN = Fn15868(m, b0)
	a = m.M
	if W != aN {
		aP = aN
		goto ak
	}
	aO = 1
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if b1 != 0 {
		A = A + aO
		V = V + aO
		goto aj
	}
	aP = W
ak:
	if W-aP != 0 {
		h = u
		i = q
		r = s
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	h = u
	i = q
	r = s
	goto e
a:
	return 0
O:
	t = H
	goto P
R:
	J = I
	goto S
T:
	bD = Fn16008(m, J, b+8)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bD == 0 {
		goto c
	}
	goto U
W:
	L = K
	goto X
Y:
	bG = Fn16008(m, L, b+4)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG == 0 {
		goto c
	}
	goto Z
ab:
	O = N
	goto ac
t:
	Fn15026(m)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	Fn15027(m, 8988405, 1009, 8511626)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	aR = 0
	Fn15028(m, 60, 524320, aR, aR)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	e = h
	f = d
	goto b
u:
	Fn15026(m)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	Fn15027(m, 8988405, 1014, 8511626)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	aS = 0
	Fn15028(m, 60, 524320, aS, aS)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	e = h
	f = 0
	goto b
v:
	e = h
	f = n
	goto b
x:
	ce = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(g)))
	ch = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aa = ch
	v = ce
	ab = cg
	aU = cf
	goto y
z:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if aV == 0 {
		goto k
	}
	C = aV
	ac = aa
al:
	ci = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	ad = Fn15868(m, ci)
	a = m.M
	cj = int32(*(*int8)(unsafe.Add(a, uint32(ac))))
	aW = Fn15868(m, cj)
	a = m.M
	if ad != aW {
		aY = aW
		goto am
	}
	aX = 1
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if ck != 0 {
		C = C + aX
		ac = ac + aX
		goto al
	}
	aY = ad
am:
	if ad-aY == 0 {
		goto k
	}
	l = j
	goto d
A:
	cn = Fn14984(m, ab, aZ)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if cn == 0 {
		l = j
		goto d
	}
	goto B
C:
	if v == 0 {
		l = j
		goto d
	}
	D = a0
	ae = v
an:
	cp = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	af = Fn15868(m, cp)
	a = m.M
	cq = int32(*(*int8)(unsafe.Add(a, uint32(ae))))
	a1 = Fn15868(m, cq)
	a = m.M
	if af != a1 {
		a3 = a1
		goto ao
	}
	a2 = 1
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if cr != 0 {
		D = D + a2
		ae = ae + a2
		goto an
	}
	a3 = af
ao:
	if af-a3 != 0 {
		l = j
		goto d
	}
	goto D
G:
	bb = 0
	goto H
I:
	cN = Fn15033(m)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	e = F
	f = n
	goto b
}
func Fn15195(m *base.Module, l0 int32) int32 {
	a := m.M
	var aC, b, n, aD, aE, W, X, g, y, Y, Z, aa, aF, z, aG, A int32
	var o, p, aH, aI, aJ, c, q, aK, aL, aM, aN, B, C, ab, D, ac int32
	var ad, aO, aP, ae, r, E, aQ, F, aR, af, ag, aS, ah, aT, aU, aV int32
	var ai, s, G, aW, H, aX, aj, ak, aY, al, aZ, am, a0, I, an, a1 int32
	var t, J, ao, e, a2, ap, a3, a4, aq, a5, a6, a7, a8, ar, a9, ba int32
	var h, i, as, bb, at, u, j, au, bc, av, bd, d, k, be, bf, bg int32
	var K, bh, v, L, bi, N, bj, O, P, aw, Q, bk, ax, ay, bl, bm int32
	var bn, bo, R, S, T, bp, bq, f, w, l, br, bs, bt, bu, U, bv int32
	var bw, az, bx, by, bz, V int32
	var x, bA, bB, bC, bD, aA, bE, bF, bG, aB int64
	_, _, _ = bp, bt, bv
	aC = m.G0
	b = aC - 240
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto m
	}
n:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if X <= 0 {
		goto o
	}
	g = b + 36
	y = X + 1
p:
	Y = 0
	if n == Y {
		z = Y
		goto e
	}
	Z = 0
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aa == Z {
		z = Z
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(aa)))
	z = aF
e:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	o = y - 2
	p = 0
	if A == p {
		c = p
		goto b
	}
	if o < 0 {
		c = p
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(A)))
	if aH <= o {
		c = p
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI+o<<2)))
	c = aJ
b:
	if c == 0 {
		goto q
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = aK
	C = aM
	ab = aL
	D = aN
r:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = ac
	x = 0
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(g))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aP + 1
	if n == ac {
		goto s
	}
	aT = Fn14984(m, z, D)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT == 0 {
		goto c
	}
f:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	if ai == 0 {
		goto g
	}
	if B == 0 {
		goto g
	}
	s = ai
	G = B
t:
	aW = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	H = Fn15868(m, aW)
	a = m.M
	aX = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	aj = Fn15868(m, aX)
	a = m.M
	if H != aj {
		al = aj
		goto u
	}
	ak = 1
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aY != 0 {
		s = s + ak
		G = G + ak
		goto t
	}
	al = H
u:
	if H-al != 0 {
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aZ + 1
g:
	am = Fn15195(m, b+32)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = I
	an = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = an
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = a1
	t = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = t
	if am != 0 {
		goto v
	}
c:
	J = 1
	ao = y - J
	if uint32(J) < uint32(ao) {
		y = ao
		goto p
	}
	f = 0
	w = J
	l = -1
d:
	br = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Fn15908(m, br, 8988370, 734)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	if f != 0 {
		goto w
	}
x:
	bv = Fn14297(m, f)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if w != 0 {
		V = l
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	bx = *(*int32)(unsafe.Add(a, uint32(az)+24))
	by = *(*int32)(unsafe.Add(a, uint32(az)+20))
	m.T0[by].(func(*base.Module, int32))(m, bx)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	V = l
h:
	m.G0 = b + 240
	return V
m:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if aE != 0 {
		goto y
	}
	W = -1
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = W
	goto n
y:
	W = 0
	goto z
o:
	f = 0
	w = 1
	l = -1
	goto d
v:
	e = 0
	switch am + 1 {
	case 0:
		goto A
	default:
		v = e
		L = e
	case 2:
		goto B
	}
i:
	if n == 0 {
		goto C
	}
	N = Fn14296(m, 23331388)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if N != 0 {
		P = N
		aw = N
		goto j
	}
	O = 0
	R = O
	S = O
	T = O
k:
	bp = Fn14951(m, S)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	f = R
	w = base.B2i32(v == 0)
	l = T
	goto d
q:
	q = 0
	B = q
	C = q
	ab = q
	D = q
	goto r
s:
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if ae == 0 {
		goto f
	}
	r = D
	E = ae
D:
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	F = Fn15868(m, aQ)
	a = m.M
	aR = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	af = Fn15868(m, aR)
	a = m.M
	if F != af {
		ah = af
		goto E
	}
	ag = 1
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aS != 0 {
		r = r + ag
		E = E + ag
		goto D
	}
	ah = F
E:
	if F-ah == 0 {
		goto f
	}
	goto c
a:
	return 0
l:
	f = 0
	w = 1
	l = e
	goto d
B:
	if an == 0 {
		goto F
	}
	if I != 0 {
		goto G
	}
	h = e
H:
	i = b + 32
	as = 0
	if t == as {
		at = as
		goto I
	}
	bb = Fn28022(m, t)
	a = m.M
	at = bb
I:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(i))) = 8809701
	u = b + 52
	if h != 0 {
		goto J
	}
	d = u
K:
	k = b + 12
	be = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bf
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = be
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(k))) = 8999763
	bg = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bg
	bC = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(d))) = bD
	K = b + 12
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = 0
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = aA
	*(*int64)(unsafe.Add(a, uint32(K))) = aA
	bh = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = bh
	bE = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = bF
	v = 0
	L = b + 32
	goto i
A:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if a2 == 0 {
		V = e
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ap)+24))
	a4 = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	aq = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, c, a3)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = a6
	if aq != 0 {
		v = aq
		L = e
		goto i
	}
	goto l
F:
	Fn15026(m)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	Fn15027(m, 8988370, 664, 8511610)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	ar = 0
	Fn15028(m, 59, 786691, ar, ar)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto l
G:
	ba = *(*int32)(unsafe.Add(a, uint32(I)+12))
	h = ba
	goto H
J:
	j = b + 12
	au = 0
	if h == au {
		av = au
		goto L
	}
	bc = Fn28022(m, h)
	a = m.M
	av = bc
L:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(j))) = 8803039
	bd = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = bd
	bA = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(u))) = bB
	d = b + 72
	goto K
j:
	Q = Fn14952(m, aw)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if Q == 0 {
		goto M
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	bl = *(*int32)(unsafe.Add(a, uint32(ay)))
	bm = *(*int32)(unsafe.Add(a, uint32(C)+52))
	bn = m.T0[bm].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, ab, Q, v, L, bl, 9840, ay+28)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	R = P
	S = Q
	T = bn
	goto k
C:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	P = 0
	aw = bi
	goto j
M:
	ax = 0
	R = P
	S = ax
	T = ax
	goto k
w:
	bt = Fn14304(m, f, 115, 0, b+12)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bG = *(*int64)(unsafe.Add(a, uint32(U)))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = base.I64_rotl(bG, int64(32))
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(U))) = aB
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = aB
	goto x
}
func Fn16297(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var j, ax, ay, b, az, aA, aB, X, k, aC, aD, aE, aF, Y, Z, aG int32
	var f, q, r, aH, B, aa, ab, C, s, aI, d, ac, aJ, ad, aK, aL int32
	var aM, aN, aO, J, K, aP, D, ae, aQ, aR, aS, af, aT, aU, aV, aW int32
	var t, e, aX, ag, aY, L, ah, aZ, u, v, a0, a1, a2, a3, a4, ai int32
	var a5, a6, a7, a8, aj, l, a9, ak, ba, N, al, bb, bc, bd, be, w int32
	var bf, bg, E, bh, bi, x, y, bj, F, am, an, G, z, bk, n, c int32
	var bl, H, bm, g, bn, bo, bp, bq, o, O, ao, br, ap, p, P, I int32
	var bs, bt, bu, A, bv, bw, bx, by, Q, aq, bz, ar, R, as, bA, at int32
	var bB, bC, bD, bE, bF, bG, S, bH, bI, bJ, bK, bL, bM, bN, bO, bP int32
	var au, bQ, h, bR int32
	var i, bS, av, T, U, bT, aw, V, W int64
	_, _, _ = aU, a3, bf
	j = 0
	ax = m.G0
	m.G0 = ax - 32
	ay = m.G0
	if ay < j {
		goto p
	}
	if l0 == 0 {
		h = j
		goto b
	}
	if l2 <= 0 {
		h = j
		goto b
	}
	if l4 == 0 {
		h = j
		goto b
	}
	if l1 == 0 {
		h = j
		goto b
	}
	b = Fn15905(m, 20, 8973990, 392)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if b == 0 {
		h = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l4
	aA = m.T0[l5].(func(*base.Module, int32) int32)(m, l4)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != 0 {
		goto q
	}
	au = 399
r:
	Fn15908(m, b, 8973990, au)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	h = 0
b:
	bR = m.G0
	m.G0 = bR + 32
	return h
p:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
q:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if X != 0 {
		goto s
	}
	Y = l6
	Z = l4
t:
	m.T0[Y].(func(*base.Module, int32))(m, Z)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
m:
	au = 224
	goto r
u:
	if l3 != 0 {
		goto v
	}
	f = 9357320
w:
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	i = base.I64_extend_i32_u(l2)
	r = 0
	if q == r {
		d = r
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if aH == 0 {
		d = r
		goto c
	}
	bS = *(*int64)(unsafe.Add(a, uint32(q)+8))
	if uint64(bS) < uint64(i) {
		d = r
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if B == 0 {
		s = B
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if aa < 2 {
		s = B
		goto f
	}
	av = base.I64_extend_i32_u(aa)
	ab = B
	T = av
	U = av<<2 - 4
x:
	C = *(*int32)(unsafe.Add(a, uint32(ab+base.I32_wrap_i64(int64(uint64(i)>>(uint(U)%64)))&15<<2)))
	if C == 0 {
		s = C
		goto f
	}
	if 2 < uint64(T) {
		ab = C
		T = T - 1
		U = U - 4
		goto x
	}
	s = C
f:
	if s == 0 {
		d = r
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(s+base.I32_wrap_i64(i)&15<<2)))
	d = aI
c:
	if d != 0 {
		goto y
	}
z:
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = 0
	aP = m.G0
	D = aP - 16
	m.G0 = D
	ae = Fn15829(m, J, 2)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if ae == 0 {
		t = K
		goto g
	}
	aR = Fn15819(m, J)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR == 0 {
		t = K
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = f
	af = Fn15805(m, ae, D+4)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = Fn15819(m, J)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if af == 0 {
		t = K
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(af)+4))
	t = aW
g:
	m.G0 = D + 16
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	e = b + 4
	if t != 0 {
		goto n
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	ag = Fn16314(m, aX, f)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag == 0 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	ah = 0
	aZ = m.G0
	u = aZ - 16
	m.G0 = u
	v = Fn15829(m, L, 2)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if v == 0 {
		E = ah
		goto i
	}
	if f == 0 {
		goto A
	}
	a1 = Fn15819(m, L)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 == 0 {
		E = ah
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = f
	if e == 0 {
		goto B
	}
	ai = Fn15805(m, v, u+4)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if ai != 0 {
		goto C
	}
	aj = Fn28022(m, f)
	a = m.M
	l = Fn15905(m, aj+12, 8986768, 120)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if l != 0 {
		goto D
	}
E:
	Fn15908(m, l, 8986768, 132)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	w = 0
d:
	bf = Fn15819(m, L)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	E = w
i:
	m.G0 = u + 16
	if E != 0 {
		goto n
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn16323(m, bh)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
h:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.T0[bO].(func(*base.Module, int32))(m, bN)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto m
s:
	k = X + l2&3<<4
	aC = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aD == 1 {
		goto u
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Y = aE
	Z = aF
	goto t
v:
	f = l3
	goto w
y:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ac == 0 {
		goto F
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(ac)+52))
	ad = aJ
G:
	aK = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aK - ad
	aL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Fn15806(m, aL, 10312)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Fn15802(m, aN)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto z
F:
	ad = 0
	goto G
n:
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	y = 0
	if x == y {
		n = y
		goto e
	}
	bj = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if bj == 0 {
		n = y
		goto e
	}
	bT = *(*int64)(unsafe.Add(a, uint32(x)+8))
	if uint64(bT) < uint64(i) {
		n = y
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if F == 0 {
		z = F
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(x)))
	if am < 2 {
		z = F
		goto j
	}
	aw = base.I64_extend_i32_u(am)
	an = F
	V = aw
	W = aw<<2 - 4
H:
	G = *(*int32)(unsafe.Add(a, uint32(an+base.I32_wrap_i64(int64(uint64(i)>>(uint(W)%64)))&15<<2)))
	if G == 0 {
		z = G
		goto j
	}
	if 2 < uint64(V) {
		an = G
		V = V - 1
		W = W - 4
		goto H
	}
	z = G
j:
	if z == 0 {
		n = y
		goto e
	}
	bk = *(*int32)(unsafe.Add(a, uint32(z+base.I32_wrap_i64(i)&15<<2)))
	n = bk
e:
	if n == 0 {
		goto I
	}
	o = n
J:
	O = 0
	ao = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if ao == O {
		goto K
	}
	br = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = br
L:
	if ap <= 0 {
		R = O
		goto o
	}
	p = O
M:
	P = *(*int32)(unsafe.Add(a, uint32(o)+4))
	I = 0
	if P == I {
		A = I
		goto k
	}
	if p < 0 {
		A = I
		goto k
	}
	bs = *(*int32)(unsafe.Add(a, uint32(P)))
	if bs <= p {
		A = I
		goto k
	}
	bt = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(bt+p<<2)))
	A = bu
k:
	bv = *(*int32)(unsafe.Add(a, uint32(A)))
	bw = *(*int32)(unsafe.Add(a, uint32(b)))
	if bv == bw {
		goto N
	}
O:
	Q = p + 1
	aq = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if aq == 0 {
		goto P
	}
	bz = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = bz
Q:
	if Q < ar {
		p = Q
		goto M
	}
	R = Q
o:
	as = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if as == 0 {
		goto R
	}
	bA = *(*int32)(unsafe.Add(a, uint32(as)))
	at = bA
S:
	if at != R {
		goto T
	}
	bB = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bC = Fn16524(m, bB, b)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if bC != 0 {
		h = 1
		goto b
	}
T:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.T0[bF].(func(*base.Module, int32))(m, bE)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto m
A:
	E = 1
	goto i
B:
	a3 = Fn15804(m, v, u+4)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	w = 1
	goto d
C:
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn16323(m, a6)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	*(*int32)(unsafe.Add(a, uint32(e))) = a8
	w = 1
	goto d
D:
	ak = l + 8
	*(*int32)(unsafe.Add(a, uint32(l))) = ak
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ba
	N = 1
	al = aj + N
	if al != 0 {
		goto U
	}
V:
	bb = Fn15803(m, v, l)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb != 0 {
		w = N
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(v)+56))
	if bd == 0 {
		w = N
		goto d
	}
	goto E
U:
	base.MemoryCopy(m, ak, f, al)
	goto V
l:
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if S != 0 {
		goto W
	}
X:
	Fn16527(m, S, 10311)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn15806(m, bI, 10312)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn15801(m, bK)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	Fn15908(m, c, 8973990, 250)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto h
I:
	c = Fn15906(m, 12, 8973990, 447)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if c == 0 {
		goto h
	}
	H = Fn16511(m)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if H != 0 {
		goto Y
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = H
	if H == 0 {
		goto l
	}
	g = Fn15799(m, 10313, 10314)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if g != 0 {
		goto aa
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	if g == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	bo = *(*int32)(unsafe.Add(a, uint32(k)))
	bp = Fn16097(m, bo, i, c)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp == 0 {
		goto l
	}
	o = c
	goto J
Y:
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = 10310
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 10318
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 10317
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 10315
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 10316
	goto ab
K:
	ap = -1
	goto L
N:
	bx = *(*int32)(unsafe.Add(a, uint32(A)+4))
	by = *(*int32)(unsafe.Add(a, uint32(e)))
	if bx == by {
		R = p
		goto o
	}
	goto O
P:
	ar = -1
	goto Q
R:
	at = -1
	goto S
W:
	*(*int32)(unsafe.Add(a, uint32(S)+24)) = 10310
	goto X
}
func Fn16365(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aY, k, w, c, aZ, a0, g, a1, a2, a3, x, a4, a5, T, j, f int32
	var l, a6, a7, a8, b, a9, n, y, ba, z, bb, U, V, bc, W, X int32
	var Y, bd, be, o, A, bf, B, bg, Z, aa, bh, ab, ac, ad, bi, bj int32
	var p, C, bk, D, bl, ae, af, bm, ag, ah, ai, bn, bo, q, E, bp int32
	var F, bq, aj, ak, br, al, am, an, bs, bt, r, G, bu, H, bv, ao int32
	var ap, bw, aq, ar, as, bx, by, s, I, bz, J, bA, at, au, bB, av int32
	var aw, ax, bC, bD, t, K, bE, L, bF, ay, az, bG, aA, bH, i, bI int32
	var h, bJ, bK, bL, bM, aB, aC, u, N, bN, O, bO, aD, aE, bP, aF int32
	var bQ, aG, bR, aH, bS, P, aI, bT, bU, Q, bV, bW, bX, aJ, aK, v int32
	var R, bY, S, bZ, aL, aM, b0, aN, b1, aO, b2, aP, b3, b4, b5, b6 int32
	var aQ, b7, b8, aR, b9, ca, aS, cb, cc, aT, cd, ce, aU, cf, cg, aV int32
	var ch, ci, e, aW, cj, aX, d int32
	var ck int64
	aY = m.G0
	k = aY - 16
	m.G0 = k
	w = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	c = Fn15829(m, w, 5)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = Fn14690(m, l1, a0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if g == 0 {
		goto l
	}
	if c == 0 {
		goto m
	}
	if g == 0 {
		goto n
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	T = a5
o:
	if T <= 0 {
		d = 1
		goto b
	}
	j = 0
	f = 1
p:
	l = 0
	if g == l {
		b = l
		goto d
	}
	if j < 0 {
		b = l
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a6 <= j {
		b = l
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7+j<<2)))
	b = a8
d:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n = a9
	y = 8695354
q:
	ba = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	z = Fn15868(m, ba)
	a = m.M
	bb = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	U = Fn15868(m, bb)
	a = m.M
	if z != U {
		W = U
		goto r
	}
	V = 1
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if bc != 0 {
		n = n + V
		y = y + V
		goto q
	}
	W = z
r:
	if z-W == 0 {
		goto s
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = be
	A = 8608060
t:
	bf = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	B = Fn15868(m, bf)
	a = m.M
	bg = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	Z = Fn15868(m, bg)
	a = m.M
	if B != Z {
		ab = Z
		goto u
	}
	aa = 1
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if bh != 0 {
		o = o + aa
		A = A + aa
		goto t
	}
	ab = B
u:
	if B-ab == 0 {
		goto v
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	p = bj
	C = 8445663
w:
	bk = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	D = Fn15868(m, bk)
	a = m.M
	bl = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	ae = Fn15868(m, bl)
	a = m.M
	if D != ae {
		ag = ae
		goto x
	}
	af = 1
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if bm != 0 {
		p = p + af
		C = C + af
		goto w
	}
	ag = D
x:
	if D-ag == 0 {
		goto y
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q = bo
	E = 8549627
z:
	bp = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	F = Fn15868(m, bp)
	a = m.M
	bq = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	aj = Fn15868(m, bq)
	a = m.M
	if F != aj {
		al = aj
		goto A
	}
	ak = 1
	br = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if br != 0 {
		q = q + ak
		E = E + ak
		goto z
	}
	al = F
A:
	if F-al == 0 {
		goto B
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r = bt
	G = 8934631
C:
	bu = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	H = Fn15868(m, bu)
	a = m.M
	bv = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	ao = Fn15868(m, bv)
	a = m.M
	if H != ao {
		aq = ao
		goto D
	}
	ap = 1
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if bw != 0 {
		r = r + ap
		G = G + ap
		goto C
	}
	aq = H
D:
	if H-aq == 0 {
		goto E
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+4))
	s = by
	I = 8549214
F:
	bz = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	J = Fn15868(m, bz)
	a = m.M
	bA = int32(*(*int8)(unsafe.Add(a, uint32(I))))
	at = Fn15868(m, bA)
	a = m.M
	if J != at {
		av = at
		goto G
	}
	au = 1
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if bB != 0 {
		s = s + au
		I = I + au
		goto F
	}
	av = J
G:
	if J-av == 0 {
		goto H
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = bD
	K = 8615765
I:
	bE = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	L = Fn15868(m, bE)
	a = m.M
	bF = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	ay = Fn15868(m, bF)
	a = m.M
	if L != ay {
		aA = ay
		goto J
	}
	az = 1
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if bG != 0 {
		t = t + az
		K = K + az
		goto I
	}
	aA = L
J:
	if L-aA == 0 {
		goto K
	}
	Fn15026(m)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	Fn15027(m, 8988845, 1006, 8474519)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(k))) = ck
	Fn15028(m, 15, 120, 8560408, k)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	e = 0
c:
	aW = j + 1
	if g == 0 {
		goto L
	}
	cj = *(*int32)(unsafe.Add(a, uint32(g)))
	aX = cj
M:
	if aW < aX {
		j = aW
		f = e
		goto p
	}
	d = e
b:
	m.G0 = k + 16
	return d
a:
	return 0
l:
	Fn15026(m)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	Fn15027(m, 8988845, 953, 8474519)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	x = 0
	Fn15028(m, 15, 119, x, x)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	d = x
	goto b
m:
	d = 0
	goto b
n:
	T = -1
	goto o
e:
	ch = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Fn15908(m, ch, 8988845, 931)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aV
	e = f
	goto c
s:
	X = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if X == 0 {
		goto N
	}
	Y = Fn15919(m, X, 8988845, 927)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if Y != 0 {
		aV = Y
		goto e
	}
	d = 0
	goto b
N:
	aV = 0
	goto e
f:
	cf = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Fn15908(m, cf, 8988845, 931)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aU
	e = f
	goto c
v:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ac == 0 {
		goto O
	}
	ad = Fn15919(m, ac, 8988845, 927)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if ad != 0 {
		aU = ad
		goto f
	}
	d = 0
	goto b
O:
	aU = 0
	goto f
g:
	cd = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Fn15908(m, cd, 8988845, 931)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aT
	e = f
	goto c
y:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ah == 0 {
		goto P
	}
	ai = Fn15919(m, ah, 8988845, 927)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if ai != 0 {
		aT = ai
		goto g
	}
	d = 0
	goto b
P:
	aT = 0
	goto g
h:
	cb = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Fn15908(m, cb, 8988845, 931)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aS
	e = f
	goto c
B:
	am = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if am == 0 {
		goto Q
	}
	an = Fn15919(m, am, 8988845, 927)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if an != 0 {
		aS = an
		goto h
	}
	d = 0
	goto b
Q:
	aS = 0
	goto h
i:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	Fn15908(m, b9, 8988845, 931)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aR
	e = f
	goto c
E:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ar == 0 {
		goto R
	}
	as = Fn15919(m, ar, 8988845, 927)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if as != 0 {
		aR = as
		goto i
	}
	d = 0
	goto b
R:
	aR = 0
	goto i
j:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	Fn15908(m, b7, 8988845, 931)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aQ
	e = f
	goto c
H:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aw == 0 {
		goto S
	}
	ax = Fn15919(m, aw, 8988845, 927)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if ax != 0 {
		aQ = ax
		goto j
	}
	d = 0
	goto b
S:
	aQ = 0
	goto j
K:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i = Fn16044(m, w, bH, 0)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if i != 0 {
		goto T
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aK != 0 {
		goto U
	}
	aO = 0
V:
	Fn15908(m, aO, 8988845, 112)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	aP = Fn15919(m, aJ, 8988845, 113)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aP
	if aP != 0 {
		e = f
		goto c
	}
	d = 0
	goto b
T:
	h = Fn15829(m, w, 5)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if h != 0 {
		goto W
	}
	aI = 0
X:
	if aI == 0 {
		goto Y
	}
	Fn16026(m, i)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	e = f
	goto c
W:
	if i == 0 {
		goto Z
	}
	bM = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if bM == i {
		P = 1
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if aC != 0 {
		goto aa
	}
	aG = 0
ab:
	Fn15908(m, aG, 8988845, 112)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	aH = Fn15919(m, aB, 8988845, 113)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aH
	if aH == 0 {
		P = 0
		goto k
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = i
ad:
	P = 1
k:
	aI = P
	goto X
Z:
	bK = *(*int32)(unsafe.Add(a, uint32(h)+16))
	Fn15908(m, bK, 8988845, 1066)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = 0
	goto ad
aa:
	u = aC
	N = aB
ae:
	bN = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	O = Fn15868(m, bN)
	a = m.M
	bO = int32(*(*int8)(unsafe.Add(a, uint32(N))))
	aD = Fn15868(m, bO)
	a = m.M
	if O != aD {
		aF = aD
		goto af
	}
	aE = 1
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if bP != 0 {
		u = u + aE
		N = N + aE
		goto ae
	}
	aF = O
af:
	if O-aF == 0 {
		goto ac
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aG = bQ
	goto ab
Y:
	Fn15026(m)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	Fn15027(m, 8988845, 986, 8474519)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	Q = 0
	Fn15028(m, 15, 786691, Q, Q)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	Fn16026(m, i)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	d = Q
	goto b
U:
	v = aK
	R = aJ
ag:
	bY = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	S = Fn15868(m, bY)
	a = m.M
	bZ = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	aL = Fn15868(m, bZ)
	a = m.M
	if S != aL {
		aN = aL
		goto ah
	}
	aM = 1
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if b0 != 0 {
		v = v + aM
		R = R + aM
		goto ag
	}
	aN = S
ah:
	if S-aN == 0 {
		e = f
		goto c
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aO = b1
	goto V
L:
	aX = -1
	goto M
}
func Fn16937(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, a6, b, aj, ak, i, a7, L, a8, a9, ba, bb, bc, bd, al, c int32
	var am, be, an, j, ao, N, O, x, bf, bg, bh, e, bi, ap, bj, aq int32
	var bk, bl, bm, bn, P, y, ar, Q, g, as, bo, p, at, bp, au, bq int32
	var av, aw, br, bs, bt, bu, ax, z, A, bv, ay, az, B, aA, aB, aC int32
	var R, bw, bx, by, aD, aE, bz, aF, aG, aH, bA, aI, bB, bC, C, h int32
	var bD, D, bE, aJ, aK, bF, bG, bH, S, E, aL, aM, aN, bI, T, aO int32
	var bJ, aP, U, bK, bL, q, V, bM, d, f, W, aQ, aR, X, F, bN int32
	var aS, aT, aU, k, l, r, Y, bO, Z, G, H, aa, aV, ab, aW, aX int32
	var ac, I, J, ad, aY, aZ, a0, ae, K, af, a1, ag, a2, a3, ah, n int32
	var s, bP, t, u, v, bQ, bR, ai, bS, bT, w int32
	var a4, a5 int64
	_ = bm
	o = 0
	a6 = m.G0
	b = a6 - 96
	m.G0 = b
	if l1 == o {
		goto o
	}
	if l2 == 0 {
		goto p
	}
	if l0 == 0 {
		d = l1
		f = l2
		goto g
	}
	al = l2
	c = o
q:
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	if am == 0 {
		goto r
	}
	be = *(*int32)(unsafe.Add(a, uint32(am)))
	an = be
s:
	if 0 < an {
		goto t
	}
	U = o
u:
	if c == 0 {
		q = l1
		V = U
		goto h
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn15908(m, c, 8983330, 168)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	q = bK
	V = U
h:
	if V != 0 {
		w = q
		goto c
	}
	bM = 0
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(bM)
	w = q
c:
	m.G0 = b + 96
	return w
b:
	Fn15026(m)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	Fn15027(m, 8983330, t, 8819015)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	ai = 0
	Fn15028(m, 11, v, ai, ai)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	Fn14500(m, u)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	w = ai
	goto c
g:
	W = 9112486
	if (d^W)&3 != 0 {
		goto v
	}
	if f == 0 {
		goto w
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aQ)
	if aQ == 0 {
		goto x
	}
	aR = 1
	X = d + aR
	F = f - aR
	bN = 9112487
	if F == 0 {
		goto y
	}
	aS = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(aS)
	if aS == 0 {
		n = F
		s = X
		goto d
	}
	aT = 2
	aU = f - aT
	k = aU
	l = d + aT
	r = 9112488
	Y = base.B2i32(aU != 0)
i:
	if Y == 0 {
		ah = l
		goto j
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if bO == 0 {
		goto z
	}
	if uint32(k) < 4 {
		I = k
		J = l
		ad = r
		goto k
	}
	Z = k
	G = l
	H = r
A:
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	aV = -2139062144
	if (16843008-aa|aa)&aV != aV {
		aY = Z
		aZ = G
		a0 = H
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aa
	ab = 4
	aW = G + ab
	aX = H + ab
	ac = Z - ab
	if 3 < uint32(ac) {
		Z = ac
		G = aW
		H = aX
		goto A
	}
	I = ac
	J = aW
	ad = aX
k:
	if I == 0 {
		ah = J
		goto j
	}
	aY = I
	aZ = J
	a0 = ad
B:
	ae = aY
	K = aZ
	af = a0
C:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(a1)
	if a1 == 0 {
		goto D
	}
	ag = 1
	a2 = K + ag
	a3 = ae - ag
	if a3 != 0 {
		ae = a3
		K = a2
		af = af + ag
		goto C
	}
	ah = a2
j:
	n = 0
	s = ah
d:
	if n != 0 {
		goto E
	}
F:
	bP = 0
	*(*uint8)(unsafe.Add(a, uint32(d+f-1))) = uint8(bP)
	w = d
	goto c
o:
	aj = 524295
	ak = 175
	i = Fn14499(m)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if i == 0 {
		goto G
	}
	L = 200
	a8 = Fn14501(m, i, L)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 == 0 {
		t = ak
		u = i
		v = aj
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bb = 0
	*(*uint8)(unsafe.Add(a, uint32(ba))) = uint8(bb)
	if l0 != 0 {
		al = L
		c = i
		goto q
	}
	bc = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Fn15908(m, i, 8983330, 54)
	a = m.M
	bd = m.ExcPending
	if bd == 0 {
		d = bc
		f = L
		goto g
	}
a:
	return 0
G:
	t = ak
	u = 0
	v = aj
	goto b
p:
	w = 0
	goto c
r:
	an = -1
	goto s
t:
	j = o
	ao = -1
	N = o
H:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = 0
	if O == x {
		e = x
		goto e
	}
	if j < 0 {
		e = x
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, uint32(O)))
	if bf <= j {
		e = x
		goto e
	}
	bg = *(*int32)(unsafe.Add(a, uint32(O)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(bg+j<<2)))
	e = bh
e:
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	ap = Fn16144(m, bi)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if ap != 0 {
		goto I
	}
J:
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	bm = Fn14109(m, b, 80, bl)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	P = b
K:
	y = Fn28022(m, P)
	a = m.M
	ar = 134
	Q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1048576 < g {
		goto L
	}
	as = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if g&3 != 0 {
		goto f
	}
	bo = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if bo != 27 {
		goto f
	}
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a4
	if 0 < g {
		goto M
	}
N:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
O:
	bu = base.B2i32(g <= 0)
	if g <= 0 {
		goto P
	}
	ax = 0
	z = ax
	A = ax
Q:
	bv = *(*int32)(unsafe.Add(a, uint32(b+80|z&3<<2)))
	if bv == 0 {
		B = A
		goto l
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(z+as))))
	switch ay - 43 {
	case 0, 4:
		goto R
	default:
	}
	if uint32((ay-127)&255) < 161 {
		goto S
	}
	az = 1
T:
	B = az + A
l:
	aA = z + 1
	if g != aA {
		z = aA
		A = B
		goto Q
	}
	aB = B
U:
	aC = y + N + aB
	R = aC + 2
	if 1048576 < R {
		goto V
	}
	if c != 0 {
		goto W
	}
	if R < al {
		aD = l1
		goto m
	}
	q = l1
	V = j
	goto h
X:
	U = T
	goto u
I:
	aq = Fn16136(m, ap)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if aq != 0 {
		P = aq
		goto K
	}
	goto J
L:
	t = 75
	u = c
	v = ar
	goto b
f:
	a5 = 4294967297
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a5
	goto O
M:
	p = 0
Y:
	at = p + as
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if bp != 0 {
		goto Z
	}
aa:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(at+1))))
	if bq != 0 {
		goto ab
	}
ac:
	aw = p + 2
	if g != aw {
		p = aw
		goto Y
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if br|(bs|bt) != 0 {
		goto f
	}
	goto N
Z:
	au = 2
	*(*int32)(unsafe.Add(a, uint32(b+80|p&au<<(uint(au)%32)))) = 1
	goto aa
ab:
	av = 1
	*(*int32)(unsafe.Add(a, uint32(b+80|(p+av)&3<<2))) = av
	goto ac
P:
	aB = 0
	goto U
R:
	B = A + 2
	goto l
S:
	az = 4
	goto T
V:
	t = 116
	u = c
	v = ar
	goto b
m:
	aE = aD + N
	bz = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ao == bz {
		goto ad
	}
	aF = 47
ae:
	*(*uint8)(unsafe.Add(a, uint32(aE))) = uint8(aF)
	aG = aE + 1
	if y != 0 {
		goto af
	}
ag:
	aH = aG + y
	bA = 61
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(bA)
	aI = aH + 1
	if bu == 0 {
		goto ah
	}
	aM = aI
ai:
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(aM))) = uint8(aN)
	bI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	T = j + 1
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aO == aN {
		goto aj
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = bJ
ak:
	if T < aP {
		j = T
		ao = bI
		N = R
		goto H
	}
	goto X
al:
	by = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aD = by
	goto m
W:
	bw = Fn14501(m, c, aC+3)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if bw != 0 {
		goto al
	}
	t = 175
	u = c
	v = 524295
	goto b
ad:
	aF = 43
	goto ae
af:
	base.MemoryCopy(m, aG, P, y)
	goto ag
ah:
	bB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	C = 0
	h = aI
am:
	bD = *(*int32)(unsafe.Add(a, uint32(b+80|C&3<<2)))
	if bD == 0 {
		E = h
		goto n
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C+bC))))
	if uint32((D-127)&255) <= 160 {
		goto an
	}
	if D&123 == 43 {
		goto ao
	}
	S = h
ap:
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(D)
	E = S + 1
n:
	aL = C + 1
	if g != aL {
		C = aL
		h = E
		goto am
	}
	aM = E
	goto ai
an:
	bE = 30812
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(bE)
	aJ = h + 2
	aK = D & 255
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(aK&15)+uint32(_consts[85]))))
	*(*uint8)(unsafe.Add(a, uint32(aJ)+1)) = uint8(bF)
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aK)>>4))+uint32(_consts[85]))))
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(bG)
	E = h + 4
	goto n
ao:
	bH = 92
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(bH)
	S = h + 1
	goto ap
aj:
	aP = -1
	goto ak
v:
	I = f
	J = d
	ad = W
	goto k
w:
	k = f
	l = d
	r = W
	Y = base.B2i32(f != 0)
	goto i
x:
	n = f
	s = d
	goto d
y:
	k = F
	l = X
	r = bN
	Y = base.B2i32(F != 0)
	goto i
z:
	n = k
	s = l
	goto d
D:
	n = ae
	s = K
	goto d
E:
	base.MemoryFill(m, s, int32(0), n)
	goto F
}
func Fn20020(m *base.Module, l0 int32) {
	a := m.M
	var q, I, r, b, j, c, s, k, d, l, J, K, L, N, O, P int32
	var Q, R, S, T, t, e, u, U, V, W, X, Y, Z, aa, ab, ac int32
	var ad, n, ae, af, v, ag, ah, ai, aj, ak, al, am, an, ao, ap, w int32
	var f, x, aq, ar, as, at, au, av, aw, ax, ay, az, o, g, aA, aB int32
	var y, aC, z, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, h, A, aN int32
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, B, p, aX, aY, aZ, a0, a1 int32
	var a2, a3, a4, a5, a6, C, i, D, a7, a8, a9, ba, bb, bc, bd, be int32
	var bf, bg, E, F, bh, bi int32
	var G, H int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = O, Q, Y, aa, ak, am, au, aw, aH, aJ, aR, aT, a1, a3, bb, bd
	q = 0
	I = m.G0
	r = 544
	b = I - r
	m.G0 = b
	base.MemoryFill(m, b, q, r)
	G = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = G
	j = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = G
	s = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = q
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if l != 0 {
		goto c
	}
d:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = t
	if s != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	if c != 0 {
		goto g
	}
h:
	if j != 0 {
		goto i
	}
j:
	w = l0 + 8
	if c != 0 {
		goto k
	}
l:
	H = 0
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(w))) = H
	if d != 0 {
		goto m
	}
n:
	if k != 0 {
		goto o
	}
p:
	if d != 0 {
		goto q
	}
r:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if p != 0 {
		goto s
	}
t:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = C
	if B != 0 {
		goto u
	}
v:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = E
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = E
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+78)))
	if F&1 != 0 {
		goto w
	}
x:
	bi = F & 65526
	*(*uint16)(unsafe.Add(a, uint32(l0)+78)) = uint16(bi)
	m.G0 = b + 544
	return
c:
	J = *(*int32)(unsafe.Add(a, _consts[86]))
	if J != 0 {
		goto y
	}
z:
	S = *(*int32)(unsafe.Add(a, _consts[87]))
	m.T0[S].(func(*base.Module, int32))(m, l)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto d
y:
	K = *(*int32)(unsafe.Add(a, _consts[88]))
	L = m.T0[K].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		O = 25704416
		P = *(*int32)(unsafe.Add(a, _consts[89]))
		*(*int32)(unsafe.Add(a, _consts[89])) = P - L
		Q = 25704452
		R = *(*int32)(unsafe.Add(a, _consts[90]))
		*(*int32)(unsafe.Add(a, _consts[90])) = R - 1
		goto z
	}
a:
	return
e:
	e = s
A:
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	U = *(*int32)(unsafe.Add(a, _consts[86]))
	if U != 0 {
		goto B
	}
C:
	ac = *(*int32)(unsafe.Add(a, _consts[87]))
	m.T0[ac].(func(*base.Module, int32))(m, e)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if u != 0 {
		e = u
		goto A
	}
	goto f
B:
	V = *(*int32)(unsafe.Add(a, _consts[88]))
	W = m.T0[V].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = 25704416
	Z = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = Z - W
	aa = 25704452
	ab = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, _consts[90])) = ab - 1
	goto C
g:
	n = c
D:
	ae = *(*int32)(unsafe.Add(a, uint32(n)+8))
	Fn19919(m, b, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	if v != 0 {
		n = v
		goto D
	}
	goto h
i:
	ag = *(*int32)(unsafe.Add(a, _consts[86]))
	if ag != 0 {
		goto E
	}
F:
	ao = *(*int32)(unsafe.Add(a, _consts[87]))
	m.T0[ao].(func(*base.Module, int32))(m, j)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto j
E:
	ah = *(*int32)(unsafe.Add(a, _consts[88]))
	ai = m.T0[ah].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = 25704416
	al = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = al - ai
	am = 25704452
	an = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, _consts[90])) = an - 1
	goto F
k:
	f = c
G:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	aq = *(*int32)(unsafe.Add(a, _consts[86]))
	if aq != 0 {
		goto H
	}
I:
	ay = *(*int32)(unsafe.Add(a, _consts[87]))
	m.T0[ay].(func(*base.Module, int32))(m, f)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if x != 0 {
		f = x
		goto G
	}
	goto l
H:
	ar = *(*int32)(unsafe.Add(a, _consts[88]))
	as = m.T0[ar].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = 25704416
	av = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = av - as
	aw = 25704452
	ax = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, _consts[90])) = ax - 1
	goto I
m:
	o = d
J:
	g = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if g == 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if aA == 0 {
		goto K
	}
L:
	Fn19920(m, b, g)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	if z != 0 {
		o = z
		goto J
	}
	goto n
K:
	aB = *(*int32)(unsafe.Add(a, uint32(g)+24))
	y = aB - 1
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = y
	if y != 0 {
		goto b
	}
	goto L
o:
	aD = *(*int32)(unsafe.Add(a, _consts[86]))
	if aD != 0 {
		goto M
	}
N:
	aL = *(*int32)(unsafe.Add(a, _consts[87]))
	m.T0[aL].(func(*base.Module, int32))(m, k)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto p
M:
	aE = *(*int32)(unsafe.Add(a, _consts[88]))
	aF = m.T0[aE].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = 25704416
	aI = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = aI - aF
	aJ = 25704452
	aK = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, _consts[90])) = aK - 1
	goto N
q:
	h = d
O:
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	aN = *(*int32)(unsafe.Add(a, _consts[86]))
	if aN != 0 {
		goto P
	}
Q:
	aV = *(*int32)(unsafe.Add(a, _consts[87]))
	m.T0[aV].(func(*base.Module, int32))(m, h)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if A != 0 {
		h = A
		goto O
	}
	goto r
P:
	aO = *(*int32)(unsafe.Add(a, _consts[88]))
	aP = m.T0[aO].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = 25704416
	aS = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = aS - aP
	aT = 25704452
	aU = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, _consts[90])) = aU - 1
	goto Q
s:
	aX = *(*int32)(unsafe.Add(a, _consts[86]))
	if aX != 0 {
		goto R
	}
S:
	a5 = *(*int32)(unsafe.Add(a, _consts[87]))
	m.T0[a5].(func(*base.Module, int32))(m, p)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto t
R:
	aY = *(*int32)(unsafe.Add(a, _consts[88]))
	aZ = m.T0[aY].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = 25704416
	a2 = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = a2 - aZ
	a3 = 25704452
	a4 = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, _consts[90])) = a4 - 1
	goto S
u:
	i = B
T:
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	a7 = *(*int32)(unsafe.Add(a, _consts[86]))
	if a7 != 0 {
		goto U
	}
V:
	bf = *(*int32)(unsafe.Add(a, _consts[87]))
	m.T0[bf].(func(*base.Module, int32))(m, i)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if D != 0 {
		i = D
		goto T
	}
	goto v
U:
	a8 = *(*int32)(unsafe.Add(a, _consts[88]))
	a9 = m.T0[a8].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = 25704416
	bc = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = bc - a9
	bd = 25704452
	be = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, _consts[90])) = be - 1
	goto V
w:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bh + 1
	goto x
}
func Fn20690(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, an, e, d, C, ao, p, D, E, ap, b, h, q, F, G, r int32
	var H, I, J, s, K, aq, ar, L, N, O, P, Q, R, S, i, as int32
	var at, t, u, v, T, au, av, U, V, w, W, j, aw, ax, X, ay int32
	var az, aA, Y, aB, aC, aD, x, aE, Z, aa, aF, ab, ac, k, y, aG int32
	var aH, aI, ad, aJ, z, aK, ae, af, aL, ag, aM, aN, aO, aP, aQ, ah int32
	var aR, c, ai, aS, aT, aU, aV, aW, aX, aY, aZ, aj, f, a0, A, a1 int32
	var a2, ak, a3, g, a4, l, a5, al, a6, a7, a8, n, B, a9, ba, bb int32
	var bc, am, bd int32
	_, _ = aw, a1
	o = 0
	an = m.G0
	e = an - 16
	m.G0 = e
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if C == o {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)+16))
	p = ao + 12
	D = -1
i:
	E = D + 1
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	if ap != C {
		p = p + 16
		D = E
		goto i
	}
	b = E
j:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if F == 0 {
		goto k
	}
	G = F
	r = q + 1
	H = o
l:
	I = (H + G&223) * -1640531535
	J = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if J != 0 {
		G = J
		r = r + 1
		H = I
		goto l
	}
	s = I
m:
	K = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if K != 0 {
		goto n
	}
	N = h + 12
	O = h + 16
o:
	P = 25704900
	Q = *(*int32)(unsafe.Add(a, uint32(N)))
	if Q == 0 {
		w = P
		goto d
	}
	R = O
	S = Q
p:
	i = *(*int32)(unsafe.Add(a, uint32(R)))
	as = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if s != as {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(i)+12))
	t = at
	u = q
q:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if v == T {
		goto r
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[91]))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[91]))))
	if au != av {
		goto f
	}
s:
	U = 1
	t = t + U
	u = u + U
	goto q
h:
	b = -32768
	goto j
k:
	s = o
	goto m
n:
	aq = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ar = base.I32_rem_u_s(s, aq)
	L = K + ar<<3
	N = L
	O = L + 4
	goto o
d:
	W = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if W == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+364))
	if j == 0 {
		goto b
	}
	aw = base.B2i32(b == 1)
	ax = *(*int32)(unsafe.Add(a, uint32(d)+16))
	X = *(*int32)(unsafe.Add(a, uint32(ax+b<<4)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(d)+181)))
	if ay != 0 {
		goto t
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+220)))
	if az != 0 {
		goto u
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)+368))
	if b == 1 {
		goto v
	}
	Y = 16
w:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(W)))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	x = m.T0[j].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, aA, Y, aB, aC, X, aD)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if x == 1 {
		goto x
	}
	if x&-3 == 0 {
		goto y
	}
	Z = 1
	aa = 8652067
z:
	Fn19984(m, l0, aa, 0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = Z
c:
	m.G0 = e + 16
	return
A:
	w = P
	goto d
f:
	V = S - 1
	if V != 0 {
		R = i
		S = V
		goto p
	}
	goto A
r:
	if v != 0 {
		goto s
	}
	w = i
	goto d
b:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ag == 0 {
		goto B
	}
	c = ag
C:
	ai = b << 4
	aS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(ai+aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(e))) = aT
	Fn20562(m, l0, 9266712, e)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(aX+ai)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	aj = aZ + 1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+112))
	A = *(*int32)(unsafe.Add(a, uint32(f)+108))
	if a0 <= A {
		goto D
	}
	ak = 1
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = A + ak
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+104))
	g = a3 + A*20
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(g))) = 102
E:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(c)+108))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if a5 <= l {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = l + 1
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	n = a8 + l*20
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(n))) = 156
	B = l
G:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+87)))
	if ba != 0 {
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if B < 0 {
		goto H
	}
	am = B
I:
	Fn20118(m, c, bb+am*20, a4, 0)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto c
e:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(k)+181)))
	if aG != 0 {
		goto b
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+220)))
	if aH != 0 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(k)+368))
	if b == 1 {
		goto J
	}
	ad = 8598866
K:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	z = m.T0[y].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, aI, 9, ad, 0, X, aJ)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if z == 1 {
		goto L
	}
	if z&-3 == 0 {
		goto M
	}
	ae = 1
	af = 8652067
N:
	Fn19984(m, l0, af, 0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ae
	goto c
t:
	k = d
	y = j
	goto e
u:
	k = d
	y = j
	goto e
y:
	if x != 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+364))
	if ac == 0 {
		goto b
	}
	k = ab
	y = ac
	goto e
v:
	Y = 14
	goto w
a:
	return
x:
	Z = 23
	aa = 8894810
	goto z
M:
	if z != 0 {
		goto c
	}
	goto b
J:
	ad = 8598847
	goto K
L:
	ae = 23
	af = 8894810
	goto N
B:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if aM != 0 {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+80)))
	if aO&8 != 0 {
		goto g
	}
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	aQ = aP | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(aQ)
g:
	ah = Fn20115(m, l0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if ah == 0 {
		goto c
	}
	c = ah
	goto C
D:
	a1 = Fn20127(m, f, 102, b, 1, aj)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto E
F:
	al = 0
	a6 = Fn20127(m, c, 156, b, al, al)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	B = a6
	goto G
H:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+108))
	am = bc - 1
	goto I
}
func Fn20879(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, ax, ay, g, H, I, az, aA, aB, aC, aD, b, l, u, aE, aF int32
	var J, aG, aH, aI, n, K, h, L, N, aJ, aK, aL, aM, aN, c, f int32
	var v, aO, aP, O, aQ, aR, aS, i, d, P, Q, aT, aU, aV, aW, e int32
	var aX, R, aY, o, p, w, q, x, aZ, S, T, U, V, W, X, A int32
	var Y, r, Z, B, aa, ab, ac, ad, C, y, z, D, ae, af, ag, ah int32
	var ai, aj, E, ak, s, al, F, am, an, ao, ap, aq, ar, G, a0, as int32
	var at, au, a1, av, aw, j, t, a2, a3, a4, a5, a6, a7, a8, a9, ba int32
	var bb, bc, bd int32
	_, _, _ = aV, a7, a9
	k = 0
	ax = m.G0
	m.G0 = ax - 32
	ay = m.G0
	if ay < k {
		goto n
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(g)+16)))
	I = 514
	if H&I != I {
		goto f
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(g)+18)))
	if az != 1 {
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b = g
	l = aA
g:
	u = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if u&2 == 0 {
		goto h
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	if aE != 1 {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = aF
c:
	K = 0
	if l1 != 2 {
		i = K
		d = 9357320
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(h)+16)))
	N = 514
	if L&N != N {
		goto i
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+18)))
	if aJ != 1 {
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c = h
	f = aK
j:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	if v&2 == 0 {
		goto k
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if aO != 1 {
		goto k
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = aP
	d = f
b:
	if l == 0 {
		goto e
	}
	if d == 0 {
		goto e
	}
	P = base.I32_div_s(n, int32(2))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	aT = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+120))
	if aU <= P {
		goto o
	}
	e = Fn19930(m, base.I64_extend_i32_s(P+1))
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if e != 0 {
		goto p
	}
	Fn20064(m, l0)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	j = 0
	t = k
d:
	Fn20062(m, l0, j, t-j, 0, 14052)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
q:
	bd = m.G0
	m.G0 = bd + 32
	return
n:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if H&1 != 0 {
		b = g
		l = k
		goto g
	}
	aB = Fn19937(m, g, 1)
	a = m.M
	aC = m.ExcPending
	if aC == 0 {
		aD = *(*int32)(unsafe.Add(a, uint32(l2)))
		b = aD
		l = aB
		goto g
	}
a:
	return
h:
	if u&16 != 0 {
		goto r
	}
	if u&1 != 0 {
		n = 0
		goto c
	}
	aH = Fn20054(m, b, 1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	n = aH
	goto c
r:
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if u&1024 == 0 {
		n = J
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)))
	n = aG + J
	goto c
i:
	if L&1 != 0 {
		c = h
		f = 0
		goto j
	}
	aL = Fn19937(m, h, 1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	c = aN
	f = aL
	goto j
k:
	if v&16 != 0 {
		goto s
	}
	if v&1 != 0 {
		i = K
		d = f
		goto b
	}
	aR = Fn20054(m, c, 1)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	i = aR
	d = f
	goto b
s:
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if v&1024 == 0 {
		i = O
		d = f
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	i = aQ + O
	d = f
	goto b
e:
	goto q
l:
	a3 = *(*int32)(unsafe.Add(a, _consts[86]))
	if a3 != 0 {
		goto t
	}
u:
	bb = *(*int32)(unsafe.Add(a, _consts[87]))
	m.T0[bb].(func(*base.Module, int32))(m, e)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto e
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 18
	aV = Fn19988(m, Q, 8766842, -1, 1, 0)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	j = k
	t = k
	goto d
v:
	o = R
	p = l
	w = e
m:
	q = p + 1
	x = o & 255
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[92]))))
	if aZ&8 == 0 {
		goto w
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[92]))))
	if a0&8 == 0 {
		goto l
	}
	as = 25
	at = 31
	au = 9
	a1 = (G<<(uint(as)%32)>>(uint(at)%32)&au+G)&15 | (x<<(uint(as)%32)>>(uint(at)%32)&au+o)<<4
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(a1)
	av = w + 1
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	if aw != 0 {
		o = aw
		p = p + 2
		w = av
		goto m
	}
	j = e
	t = av
	goto d
p:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if R != 0 {
		goto v
	}
	j = e
	t = e
	goto d
w:
	if uint32(o&255) < 192 {
		goto x
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[93]))))
	T = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	if -65 < T {
		goto y
	}
	U = T
	V = S
	W = q
z:
	X = U&63 | V<<6
	A = W + 1
	Y = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	if Y < -64 {
		U = Y
		V = X
		W = A
		goto z
	}
	r = X
	Z = A
A:
	B = 65533
	if r&-2048 == 55296 {
		goto B
	}
	aa = r
C:
	if uint32(r) < 128 {
		goto D
	}
	ab = aa
E:
	if r&-2 == 65534 {
		goto F
	}
	ac = ab
G:
	ad = ac
	C = Z
H:
	y = d
I:
	if uint32(i+d) <= uint32(y) {
		goto l
	}
	z = y + 1
	D = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if uint32(D) < 192 {
		goto J
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[93]))))
	af = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	if -65 < af {
		goto K
	}
	ag = ae
	ah = z
	ai = af
L:
	aj = ai&63 | ag<<6
	E = ah + 1
	ak = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	if ak < -64 {
		ag = aj
		ah = E
		ai = ak
		goto L
	}
	s = aj
	al = E
M:
	F = 65533
	if s&-2048 == 55296 {
		goto N
	}
	am = s
O:
	if uint32(s) < 128 {
		goto P
	}
	an = am
Q:
	if s&-2 == 65534 {
		goto R
	}
	ao = an
S:
	ap = ao
	aq = al
T:
	if ad != ap {
		y = aq
		goto I
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if ar != 0 {
		o = ar
		p = C
		goto m
	}
	j = e
	t = w
	goto d
x:
	ad = x
	C = q
	goto H
y:
	r = S
	Z = q
	goto A
B:
	aa = B
	goto C
D:
	ab = B
	goto E
F:
	ac = B
	goto G
J:
	ap = D
	aq = z
	goto T
K:
	s = ae
	al = z
	goto M
N:
	am = F
	goto O
P:
	an = F
	goto Q
R:
	ao = F
	goto S
t:
	a4 = *(*int32)(unsafe.Add(a, _consts[88]))
	a5 = m.T0[a4].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = 25704416
	a8 = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = a8 - a5
	a9 = 25704452
	ba = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, _consts[90])) = ba - 1
	goto u
}
func Fn21621(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var ak, b, c, al, B, am, C, o, an, ao, D, j, ap, aq, p, E int32
	var F, G, H, ar, as, at, au, I, J, av, q, K, aw, ax, L, ay int32
	var az, aA, h, aB, N, aC, aD, aE, aF, aG, aH, O, r, aI, aJ, P int32
	var aK, aL, aM, aN, aO, aP, k, Q, aQ, s, R, S, f, i, t, aR int32
	var T, U, V, W, aS, aT, aU, aV, X, u, l, aW, aX, aY, Y, v int32
	var w, Z, aa, aZ, x, a0, a1, ab, a2, a3, a4, ac, a5, ad, a6, ae int32
	var a7, a8, a9, n, ba, d, af, bb, bc, ag, bd, be, bf, bg, e, y int32
	var z, bh, bi, ah, ai, bj, bk, A, bl, bm, aj, bn, bo, bp, g int32
	_ = aq
	ak = m.G0
	b = ak - 1104
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	B = 1
	am = int32(uint32(al)>>(uint(B)%32)) & B
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(am)
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if C&2 != 0 {
		goto e
	}
	if C&1 != 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if o == 0 {
		goto m
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(o)+12))
	D = base.B2i32(uint32(ao) <= uint32(an))
n:
	if D == 0 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = base.B2i32(uint32(l3) < 1024)
	if uint32(l3) < 1024 {
		goto o
	}
	p = l2
p:
	E = 65536
	if uint32(E) <= uint32(l3) {
		goto q
	}
	F = l3
r:
	if uint32(l3) < 1024 {
		goto s
	}
	G = F - 12
t:
	H = Fn21894(m, l0, ap, p, G, b+60, b+59)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if H != 0 {
		g = H
		goto b
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+59)))
	if as == 1 {
		goto u
	}
v:
	I = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if I != 0 {
		goto w
	}
x:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(j)+48)))
	if aH&1 == 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1100)) = r
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+984))
	if aI == r {
		goto y
	}
	k = O + 16
	Q = Fn21344(m, k, 9352299, 3, b+1096)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if Q != 0 {
		goto z
	}
	s = b + 48
	R = 0
	S = 16405
	*(*uint16)(unsafe.Add(a, uint32(s)+4)) = uint16(R)
	if l0 == 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f == 0 {
		goto f
	}
	i = int32(*(*uint16)(unsafe.Add(a, uint32(f)+84)))
	if i == 0 {
		goto A
	}
	t = i << 1
B:
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(t+(f+84)))))
	if S == aR {
		goto f
	}
	T = t - 2
	if T != 0 {
		t = T
		goto B
	}
	if 14 < uint32(i) {
		goto f
	}
	U = i
C:
	V = 1
	*(*uint16)(unsafe.Add(a, uint32(f+U<<(uint(V)%32))+86)) = uint16(S)
	*(*int32)(unsafe.Add(a, uint32(s))) = f
	W = i + V
	*(*uint16)(unsafe.Add(a, uint32(f)+84)) = uint16(W)
	*(*uint16)(unsafe.Add(a, uint32(s)+4)) = uint16(W)
f:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+980))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+984))
	aU = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, b+1100, aS)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	X = b + 48
	u = int32(*(*uint16)(unsafe.Add(a, uint32(X)+4)))
	if u == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(X)))
	if l == 0 {
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l)))
	if aW != 764702 {
		goto g
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(l)+84)))
	if uint32(aX) < uint32(u) {
		goto g
	}
	aY = u - 1
	*(*uint16)(unsafe.Add(a, uint32(l)+84)) = uint16(aY)
g:
	if aU == 0 {
		goto D
	}
	Fn21514(m, l0, 8725463, 0)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	n = 42
j:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+1100))
	d = n
	af = ba
E:
	Fn21936(m, af)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if bc&8 == 0 {
		e = d
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if ag != 0 {
		goto F
	}
	bf = *(*int32)(unsafe.Add(a, _consts[94]))
	if bf <= 0 {
		e = d
		goto c
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	Fn21523(m, l0, 8960463, b)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	e = d
c:
	if e != 0 {
		g = e
		goto b
	}
i:
	y = c + 16
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z == 0 {
		goto H
	}
	bh = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(z)+12))
	ah = base.B2i32(uint32(bi) <= uint32(bh))
I:
	if ah != 0 {
		goto e
	}
	ai = Fn21346(m, y, l2, l3, l4)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if ai != 0 {
		g = ai
		goto b
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if bk&1 == 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(y)))
	if A == 0 {
		goto J
	}
	bl = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(A)+12))
	aj = base.B2i32(uint32(bm) <= uint32(bl))
K:
	if aj == 0 {
		goto e
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	bo = bn | 2
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(bo)
	bp = 1
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(bp)
e:
	g = 0
b:
	m.G0 = b + 1104
	return g
m:
	D = 1
	goto n
o:
	p = b - -64
	goto p
q:
	F = E
	goto r
s:
	G = 1024
	goto t
a:
	return 0
u:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(j)+48)))
	au = at | 1
	*(*uint8)(unsafe.Add(a, uint32(j)+48)) = uint8(au)
	goto v
w:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+55)) = 0
	J = Fn21683(m, b+48, 11, 9351138, b+32)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if J <= 0 {
		goto L
	}
	q = j + 16
	K = Fn21344(m, q, b+48, J, b+1100)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if K != 0 {
		h = K
		goto l
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+60))
	L = Fn21344(m, q, p, ax, b+1100)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if L != 0 {
		h = L
		goto l
	}
	az = Fn21344(m, q, 9352412, 2, b+1100)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	h = az
l:
	if l0 == 0 {
		goto d
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if aB&8 == 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if N != 0 {
		goto M
	}
	aE = *(*int32)(unsafe.Add(a, _consts[94]))
	if aE <= 0 {
		goto d
	}
N:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	Fn21523(m, l0, 8960524, b+16)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
d:
	if h != 0 {
		g = h
		goto b
	}
	goto x
L:
	g = 26
	goto b
M:
	aC = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if aC <= 0 {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, _consts[94]))
	if 0 < aD {
		goto N
	}
	goto d
y:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if aJ&8 == 0 {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if P != 0 {
		goto O
	}
	aM = *(*int32)(unsafe.Add(a, _consts[94]))
	if aM <= 0 {
		goto h
	}
P:
	Fn21523(m, l0, 8721609, 0)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
h:
	aO = Fn21344(m, O+16, 9352404, 5, b+1096)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	e = aO
	goto c
O:
	aK = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if aK <= 0 {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, _consts[94]))
	if 0 < aL {
		goto P
	}
	goto h
z:
	d = Q
	af = r
	goto E
A:
	U = R
	goto C
D:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+1100))
	if Y != 0 {
		goto Q
	}
R:
	a7 = Fn21344(m, k, 9352412, 2, b+1096)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	n = a7
	goto j
Q:
	v = Y
S:
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	Z = 58
	aa = Fn28014(m, w, Z)
	a = m.M
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if aZ == Z {
		goto T
	}
	x = 0
U:
	if x != 0 {
		goto V
	}
W:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if a1&8 == 0 {
		goto k
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if ab != 0 {
		goto X
	}
Y:
	Fn21517(m, l0, 8604139, 0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
k:
	ae = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if ae != 0 {
		v = ae
		goto S
	}
	goto R
Z:
	a4 = Fn28022(m, w)
	a = m.M
	ac = Fn21344(m, k, w, a4, b+1096)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if ac != 0 {
		n = ac
		goto j
	}
	ad = Fn21344(m, k, 9352412, 2, b+1096)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if ad != 0 {
		n = ad
		goto j
	}
	goto k
T:
	x = aa
	goto U
V:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	if a0 == 32 {
		goto Z
	}
	goto W
X:
	a2 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if a2 <= 0 {
		goto k
	}
	goto Y
F:
	bd = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if bd <= 0 {
		e = d
		goto c
	}
	be = *(*int32)(unsafe.Add(a, _consts[94]))
	if 0 < be {
		goto G
	}
	e = d
	goto c
H:
	ah = 1
	goto I
J:
	aj = 1
	goto K
}
func Fn22026(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int32 {
	a := m.M
	var e, b, w, x, f, g, y, n, z, A, B, C, D, h, E, o int32
	var F, G, H, p, q, I, J, K, L, r, c, N, O, P, Q, R int32
	var S, T, i, j, k, l, U, s, V, W, t, X, Y, u, d int32
	var v, Z, aa, ab, ac, ad, ae, af, ag int64
	e = m.G0
	b = e + -64
	m.G0 = b
	if l3 < 0 {
		goto h
	}
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 0 < v {
		goto i
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	switch l2 & -33 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	default:
	case 4:
		goto m
	case 5:
		goto n
	case 6:
		goto o
	case 8:
		c = 136
		goto a
	case 12:
		goto p
	case 16:
		goto q
	case 20:
		goto r
	case 64:
		goto s
	case 68:
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l2
	Fn21514(m, l0, 8422366, e+-32)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	d = 43
c:
	m.G0 = b - -64
	return d
h:
	*(*int64)(unsafe.Add(a, uint32(b))) = l3
	Fn21514(m, l0, 8887033, b)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		d = 55
		goto c
	}
b:
	return 0
i:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	Fn21514(m, l0, 8462546, e+-48)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	d = 55
	goto c
a:
	if l2&3 != 0 {
		goto u
	}
v:
	if l2&16 == 0 {
		goto d
	}
	if uint64(l3) < 126 {
		goto d
	}
	Fn21514(m, l0, 8766664, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	d = 100
	goto c
k:
	if f&1 != 0 {
		goto w
	}
	r = -127
x:
	c = r
	goto a
t:
	Fn21514(m, l0, 8904962, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	d = 43
	goto c
s:
	c = 138
	goto a
r:
	Fn21514(m, l0, 8905001, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	d = 43
	goto c
q:
	c = 137
	goto a
p:
	Fn21514(m, l0, 8905040, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	d = 43
	goto c
o:
	if f&1 != 0 {
		goto y
	}
	q = 2
z:
	c = q
	goto a
l:
	if f&1 != 0 {
		goto A
	}
	p = -126
B:
	c = p
	goto a
n:
	c = (f ^ -1) & 1
	goto a
m:
	if f&1 != 0 {
		goto C
	}
	Fn21514(m, l0, 8780963, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	d = 43
	goto c
j:
	if f&1 != 0 {
		goto D
	}
	Fn21514(m, l0, 8678064, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	d = 43
	goto c
D:
	g = 128
	if l0 == 0 {
		c = g
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if y&8 == 0 {
		c = g
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if n != 0 {
		goto E
	}
	B = *(*int32)(unsafe.Add(a, _consts[95]))
	if B <= 0 {
		c = g
		goto a
	}
F:
	Fn21528(m, l0, 8393957, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	c = g
	goto a
E:
	z = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if z <= 0 {
		c = g
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[95]))
	if 0 < A {
		goto F
	}
	c = g
	goto a
C:
	h = 0
	if l0 == h {
		c = h
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if E&8 == 0 {
		c = h
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if o != 0 {
		goto G
	}
H:
	Fn21517(m, l0, 8934007, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	c = h
	goto a
G:
	F = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if F <= 0 {
		c = h
		goto a
	}
	goto H
A:
	p = -128
	goto B
y:
	q = 0
	goto z
w:
	r = -128
	goto x
u:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	O = N&254 | int32(uint32(l2)>>2)&1
	*(*uint8)(unsafe.Add(a, uint32(l1)+25)) = uint8(O)
	goto v
d:
	if l2&64 == 0 {
		goto e
	}
	if uint64(l3) < 126 {
		goto e
	}
	Fn21514(m, l0, 8766595, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	d = 100
	goto c
e:
	if l2&8 == 0 {
		goto f
	}
	if uint64(l3) < 126 {
		goto f
	}
	Fn21514(m, l0, 8766733, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	d = 100
	goto c
f:
	*(*uint8)(unsafe.Add(a, uint32(l1)+24)) = uint8(c)
	*(*uint8)(unsafe.Add(a, uint32(b)+50)) = uint8(c)
	if 65536 <= uint64(l3) {
		goto I
	}
	if 126 <= uint64(l3) {
		goto J
	}
	i = 6
	j = base.I32_wrap_i64(l3) | -128
	k = e + -12
	l = e + -13
g:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = l3
	*(*int64)(unsafe.Add(a, uint32(l1))) = l3
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(j)
	Fn22034(m, l1, l0, 8764701)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	s = Fn21834(m, l0, l1+20, 4)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if s != 0 {
		d = s
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 0
	W = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	t = Fn21344(m, l4, e+-14, i, e+-20)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if t != 0 {
		d = t
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if Y != i {
		goto K
	}
	u = 0
L:
	d = u
	goto c
I:
	S = 255
	*(*uint8)(unsafe.Add(a, uint32(b)+51)) = uint8(S)
	Z = int64(uint64(l3) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(b)+58)) = uint8(Z)
	aa = int64(uint64(l3) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(b)+57)) = uint8(aa)
	ab = int64(uint64(l3) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(ab)
	ac = int64(uint64(l3) >> 32)
	*(*uint8)(unsafe.Add(a, uint32(b)+55)) = uint8(ac)
	ad = int64(uint64(l3) >> 40)
	*(*uint8)(unsafe.Add(a, uint32(b)+54)) = uint8(ad)
	ae = int64(uint64(l3) >> 48)
	*(*uint8)(unsafe.Add(a, uint32(b)+53)) = uint8(ae)
	af = int64(uint64(l3) >> 56)
	*(*uint8)(unsafe.Add(a, uint32(b)+52)) = uint8(af)
	i = 14
	j = base.I32_wrap_i64(l3)
	k = e + -4
	l = e + -5
	goto g
J:
	T = 254
	*(*uint8)(unsafe.Add(a, uint32(b)+51)) = uint8(T)
	ag = int64(uint64(l3) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(b)+52)) = uint8(ag)
	i = 8
	j = base.I32_wrap_i64(l3)
	k = e + -10
	l = e + -11
	goto g
K:
	u = 55
	goto L
}
func Fn22053(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, b, g, ag, E, F, e, ah, G, H, ai, n, q, aj, r, ak int32
	var I, J, h, s, o, t, al, am, an, u, ao, ap, aq, K, v, ar int32
	var as, L, N, at, i, w, p, x, au, av, aw, y, ax, ay, az, O int32
	var aA, aB, c, z, aC, P, Q, aD, aE, aF, aG, aH, R, aI, aJ, aK int32
	var aL, d, A, aM, aN, aO, S, aP, aQ, aR, aS, T, aT, U, V, W int32
	var f, j, aU, X, Y, k, l, Z, aV, aW, aa, aX, aY, aZ, a0, a1 int32
	var a2, ab, ac, a3 int32
	var B, ad, a4, a5, a6, a7, ae, a8, a9, ba, C, D, bb int64
	af = m.G0
	b = af - 400
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if g == 0 {
		goto g
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if ag&8 == 0 {
		goto g
	}
	e = g + 128
q:
	if g == 0 {
		goto h
	}
	if e != g+128 {
		goto h
	}
	Fn21498(m, l0, 3)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
h:
	if e == 0 {
		goto b
	}
	G = b + 384
	H = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ai = Fn28022(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	n = l1 & 3
	if n != 0 {
		goto r
	}
	q = 72
s:
	*(*uint8)(unsafe.Add(a, uint32(b)+394)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(b)+116)) = uint8(q)
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+20)))
	*(*uint16)(unsafe.Add(a, uint32(b)+392)) = uint16(aj)
	r = b + 116 | 1
	ak = *(*int32)(unsafe.Add(a, uint32(b)+384))
	I = 254
	J = *(*int32)(unsafe.Add(a, uint32(b)+388))
	if uint32(I) <= uint32(J) {
		goto t
	}
	h = J
u:
	if h == 0 {
		goto i
	}
	s = r
	o = ak
	t = h - 1
v:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[96]))))
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(am)
	an = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if an == 0 {
		goto i
	}
	u = 1
	if t != 0 {
		s = s + u
		o = o + u
		t = t - u
		goto v
	}
i:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(b)+392)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ao
	ap = Fn21683(m, h+r, 7, 8431268, b - -64)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	K = ap + h + 2
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = K
	v = Fn21551(m, e, b+116, K)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if n == 0 {
		c = v
		goto j
	}
	if v != 0 {
		c = v
		goto j
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2077)))
	if as&128 == 0 {
		goto b
	}
	L = b + 80
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(L))) = 9227881
	N = 65
	*(*uint8)(unsafe.Add(a, uint32(b)+394)) = uint8(N)
	*(*uint8)(unsafe.Add(a, uint32(b)+116)) = uint8(N)
	at = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+20)))
	*(*uint16)(unsafe.Add(a, uint32(b)+392)) = uint16(at)
	B = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = B
	ad = int64(uint64(B) >> 32)
	if 254 <= uint64(ad) {
		goto w
	}
	i = base.I32_wrap_i64(ad)
x:
	if i == 0 {
		goto k
	}
	w = r
	p = base.I32_wrap_i64(B)
	x = i - 1
y:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au)+uint32(_consts[96]))))
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(av)
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aw == 0 {
		goto k
	}
	y = 1
	if x != 0 {
		w = w + y
		p = p + y
		x = x - y
		goto y
	}
k:
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(b)+392)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ax
	ay = Fn21683(m, i+b+117, 7, 8431268, b+48)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	O = ay + i + 2
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = O
	aA = Fn21551(m, e, b+116, O)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	c = aA
j:
	if c == 0 {
		goto b
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(l0)+728))
	if a4 == -1 {
		d = c
		goto e
	}
	z = l0 + 1056
	Fn22200(m, z)
	a = m.M
	a5 = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l0)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a7
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ae
	a8 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if a8 == ae {
		goto z
	}
A:
	P = b + 80
	Q = c + 8
	a9 = *(*int64)(unsafe.Add(a, uint32(P)))
	ba = *(*int64)(unsafe.Add(a, uint32(Q)))
	C = a9 - ba
	if 9223372036854774 < C {
		goto B
	}
	if C < -9223372036854774 {
		goto C
	}
	aD = *(*int32)(unsafe.Add(a, uint32(P)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	aF = base.I32_div_s(aD-aE, int32(1000))
	D = base.I64_extend_i32_s(aF) + C*1000
l:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	bb = *(*int64)(unsafe.Add(a, uint32(b)+104))
	if D<<(uint(base.I64_extend_i32_u(base.B2i32(aG == 0)))%64) < bb {
		d = c
		goto e
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if aH&8 == 0 {
		goto m
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if R != 0 {
		goto D
	}
E:
	Fn21517(m, l0, 8920515, 0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
m:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+380))
	Fn21550(m, e, b+116, aK)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	d = 0
e:
	A = 0
	if n == A {
		f = d
		j = A
		goto n
	}
	if d == 0 {
		f = d
		j = A
		goto n
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+35)))
	if aM&l1 != n {
		goto b
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+36)))
	if aN&l1 == 0 {
		goto F
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if U != 0 {
		goto G
	}
	V = 6
H:
	if U != 0 {
		goto I
	}
	W = 0
J:
	f = W
	j = V
n:
	if j != 0 {
		goto o
	}
	if f == 0 {
		goto o
	}
	aU = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = aU + 1
	k = f
	l = 0
f:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if Z == 0 {
		goto p
	}
	if e != Z+128 {
		goto p
	}
	Fn21500(m, l0, 3)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
p:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if aW&8 == 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if aa != 0 {
		goto K
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[97]))
	if aZ <= 0 {
		goto c
	}
L:
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+20)))
	if uint32(l1) <= 7 {
		goto M
	}
	ab = 9139163
N:
	if k != 0 {
		goto O
	}
	ac = 9292436
P:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(b))) = a0
	Fn21525(m, l0, 8880951, b)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = k
	m.G0 = b + 400
	return l
g:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if E != 0 {
		goto Q
	}
	F = 0
R:
	e = F
	goto q
Q:
	F = E + 164
	goto R
a:
	return 0
b:
	Y = 0
	k = Y
	l = Y
	goto f
r:
	q = 65
	goto s
t:
	h = I
	goto u
w:
	i = 254
	goto x
z:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aC == 0 {
		d = c
		goto e
	}
	goto A
B:
	D = 9223372036854775807
	goto l
C:
	D = int64(-9223372036854775807 - 1)
	goto l
D:
	aI = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if aI <= 0 {
		goto m
	}
	goto E
F:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if aO&8 == 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if S != 0 {
		goto S
	}
	aR = *(*int32)(unsafe.Add(a, _consts[97]))
	if aR <= 0 {
		goto d
	}
T:
	if uint32(l1) <= 7 {
		goto U
	}
	T = 9139163
V:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T
	Fn21525(m, l0, 8543681, b+32)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
d:
	k = 0
	l = 6
	goto f
S:
	aP = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if aP <= 0 {
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[97]))
	if 0 < aQ {
		goto T
	}
	goto d
U:
	aS = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[98])))
	T = aS
	goto V
G:
	V = 0
	goto H
I:
	W = d
	goto J
o:
	if j != 0 {
		goto W
	}
	X = f
X:
	k = X
	l = j
	goto f
W:
	X = 0
	goto X
K:
	aX = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if aX <= 0 {
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, _consts[97]))
	if 0 < aY {
		goto L
	}
	goto c
M:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[98])))
	ab = a2
	goto N
O:
	ac = 9357320
	goto P
}
func Fn22396(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, c, l, b, n, o, p, q, r, s, t, u, d, v, w, x int32
	var y, z, A, B, C, D, e, E, F, G, H, I, J, K, L, N int32
	var f, O, P, Q, R, S, T, U, V, W, g, X, Y, Z, aa, ab int32
	var ac, ad, ae, af, h, ag, ah, ai, aj, ak, al, am, an, ao, i, ap int32
	var aq, ar, as, at, au, av, aw, ax, j, ay, az, aA, aB, aC, aD, aE int32
	var aF int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = k + l1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	b = 128
	*(*float32)(unsafe.Add(a, uint32(l2))) = base.F32_convert_i32_s(l - b)
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	*(*float32)(unsafe.Add(a, uint32(l2)+4)) = base.F32_convert_i32_s(n - b)
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	*(*float32)(unsafe.Add(a, uint32(l2)+8)) = base.F32_convert_i32_s(o - b)
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	*(*float32)(unsafe.Add(a, uint32(l2)+12)) = base.F32_convert_i32_s(p - b)
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	*(*float32)(unsafe.Add(a, uint32(l2)+16)) = base.F32_convert_i32_s(q - b)
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	*(*float32)(unsafe.Add(a, uint32(l2)+20)) = base.F32_convert_i32_s(r - b)
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	*(*float32)(unsafe.Add(a, uint32(l2)+24)) = base.F32_convert_i32_s(s - b)
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	*(*float32)(unsafe.Add(a, uint32(l2)+28)) = base.F32_convert_i32_s(t - b)
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = u + l1
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*float32)(unsafe.Add(a, uint32(l2)+32)) = base.F32_convert_i32_s(v - b)
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	*(*float32)(unsafe.Add(a, uint32(l2)+36)) = base.F32_convert_i32_s(w - b)
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	*(*float32)(unsafe.Add(a, uint32(l2)+40)) = base.F32_convert_i32_s(x - b)
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	*(*float32)(unsafe.Add(a, uint32(l2)+44)) = base.F32_convert_i32_s(y - b)
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	*(*float32)(unsafe.Add(a, uint32(l2)+48)) = base.F32_convert_i32_s(z - b)
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	*(*float32)(unsafe.Add(a, uint32(l2)+52)) = base.F32_convert_i32_s(A - b)
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	*(*float32)(unsafe.Add(a, uint32(l2)+56)) = base.F32_convert_i32_s(B - b)
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	*(*float32)(unsafe.Add(a, uint32(l2)+60)) = base.F32_convert_i32_s(C - b)
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = D + l1
	E = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*float32)(unsafe.Add(a, uint32(l2)+64)) = base.F32_convert_i32_s(E - b)
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	*(*float32)(unsafe.Add(a, uint32(l2)+68)) = base.F32_convert_i32_s(F - b)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	*(*float32)(unsafe.Add(a, uint32(l2)+72)) = base.F32_convert_i32_s(G - b)
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	*(*float32)(unsafe.Add(a, uint32(l2)+76)) = base.F32_convert_i32_s(H - b)
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	*(*float32)(unsafe.Add(a, uint32(l2)+80)) = base.F32_convert_i32_s(I - b)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	*(*float32)(unsafe.Add(a, uint32(l2)+84)) = base.F32_convert_i32_s(J - b)
	K = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	*(*float32)(unsafe.Add(a, uint32(l2)+88)) = base.F32_convert_i32_s(K - b)
	L = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	*(*float32)(unsafe.Add(a, uint32(l2)+92)) = base.F32_convert_i32_s(L - b)
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = N + l1
	O = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*float32)(unsafe.Add(a, uint32(l2)+96)) = base.F32_convert_i32_s(O - b)
	P = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	*(*float32)(unsafe.Add(a, uint32(l2)+100)) = base.F32_convert_i32_s(P - b)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	*(*float32)(unsafe.Add(a, uint32(l2)+104)) = base.F32_convert_i32_s(Q - b)
	R = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	*(*float32)(unsafe.Add(a, uint32(l2)+108)) = base.F32_convert_i32_s(R - b)
	S = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	*(*float32)(unsafe.Add(a, uint32(l2)+112)) = base.F32_convert_i32_s(S - b)
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	*(*float32)(unsafe.Add(a, uint32(l2)+116)) = base.F32_convert_i32_s(T - b)
	U = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	*(*float32)(unsafe.Add(a, uint32(l2)+120)) = base.F32_convert_i32_s(U - b)
	V = int32(*(*uint8)(unsafe.Add(a, uint32(f)+7)))
	*(*float32)(unsafe.Add(a, uint32(l2)+124)) = base.F32_convert_i32_s(V - b)
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = W + l1
	X = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*float32)(unsafe.Add(a, uint32(l2)+128)) = base.F32_convert_i32_s(X - b)
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	*(*float32)(unsafe.Add(a, uint32(l2)+132)) = base.F32_convert_i32_s(Y - b)
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	*(*float32)(unsafe.Add(a, uint32(l2)+136)) = base.F32_convert_i32_s(Z - b)
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	*(*float32)(unsafe.Add(a, uint32(l2)+140)) = base.F32_convert_i32_s(aa - b)
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	*(*float32)(unsafe.Add(a, uint32(l2)+144)) = base.F32_convert_i32_s(ab - b)
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	*(*float32)(unsafe.Add(a, uint32(l2)+148)) = base.F32_convert_i32_s(ac - b)
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(g)+6)))
	*(*float32)(unsafe.Add(a, uint32(l2)+152)) = base.F32_convert_i32_s(ad - b)
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(g)+7)))
	*(*float32)(unsafe.Add(a, uint32(l2)+156)) = base.F32_convert_i32_s(ae - b)
	af = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = af + l1
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*float32)(unsafe.Add(a, uint32(l2)+160)) = base.F32_convert_i32_s(ag - b)
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	*(*float32)(unsafe.Add(a, uint32(l2)+164)) = base.F32_convert_i32_s(ah - b)
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	*(*float32)(unsafe.Add(a, uint32(l2)+168)) = base.F32_convert_i32_s(ai - b)
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(h)+3)))
	*(*float32)(unsafe.Add(a, uint32(l2)+172)) = base.F32_convert_i32_s(aj - b)
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	*(*float32)(unsafe.Add(a, uint32(l2)+176)) = base.F32_convert_i32_s(ak - b)
	al = int32(*(*uint8)(unsafe.Add(a, uint32(h)+5)))
	*(*float32)(unsafe.Add(a, uint32(l2)+180)) = base.F32_convert_i32_s(al - b)
	am = int32(*(*uint8)(unsafe.Add(a, uint32(h)+6)))
	*(*float32)(unsafe.Add(a, uint32(l2)+184)) = base.F32_convert_i32_s(am - b)
	an = int32(*(*uint8)(unsafe.Add(a, uint32(h)+7)))
	*(*float32)(unsafe.Add(a, uint32(l2)+188)) = base.F32_convert_i32_s(an - b)
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	i = ao + l1
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*float32)(unsafe.Add(a, uint32(l2)+192)) = base.F32_convert_i32_s(ap - b)
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	*(*float32)(unsafe.Add(a, uint32(l2)+196)) = base.F32_convert_i32_s(aq - b)
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	*(*float32)(unsafe.Add(a, uint32(l2)+200)) = base.F32_convert_i32_s(ar - b)
	as = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	*(*float32)(unsafe.Add(a, uint32(l2)+204)) = base.F32_convert_i32_s(as - b)
	at = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	*(*float32)(unsafe.Add(a, uint32(l2)+208)) = base.F32_convert_i32_s(at - b)
	au = int32(*(*uint8)(unsafe.Add(a, uint32(i)+5)))
	*(*float32)(unsafe.Add(a, uint32(l2)+212)) = base.F32_convert_i32_s(au - b)
	av = int32(*(*uint8)(unsafe.Add(a, uint32(i)+6)))
	*(*float32)(unsafe.Add(a, uint32(l2)+216)) = base.F32_convert_i32_s(av - b)
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(i)+7)))
	*(*float32)(unsafe.Add(a, uint32(l2)+220)) = base.F32_convert_i32_s(aw - b)
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = ax + l1
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*float32)(unsafe.Add(a, uint32(l2)+224)) = base.F32_convert_i32_s(ay - b)
	az = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	*(*float32)(unsafe.Add(a, uint32(l2)+228)) = base.F32_convert_i32_s(az - b)
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	*(*float32)(unsafe.Add(a, uint32(l2)+232)) = base.F32_convert_i32_s(aA - b)
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	*(*float32)(unsafe.Add(a, uint32(l2)+236)) = base.F32_convert_i32_s(aB - b)
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	*(*float32)(unsafe.Add(a, uint32(l2)+240)) = base.F32_convert_i32_s(aC - b)
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(j)+5)))
	*(*float32)(unsafe.Add(a, uint32(l2)+244)) = base.F32_convert_i32_s(aD - b)
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(j)+6)))
	*(*float32)(unsafe.Add(a, uint32(l2)+248)) = base.F32_convert_i32_s(aE - b)
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(j)+7)))
	*(*float32)(unsafe.Add(a, uint32(l2)+252)) = base.F32_convert_i32_s(aF - b)
	return
}
func Fn22521(m *base.Module, l0 int32) int32 {
	a := m.M
	var u, ah, ai, c, aj, ak, al, v, am, an, ao, e, ap, aq, ar, as int32
	var at, au, av, aw, w, j, ax, x, ay, az, aA, aB, aC, aD, y, aE int32
	var aF, z, aG, A, B, aH, aI, aJ, k, C, aK, aL, aM, aN, aO, l int32
	var f, aP, D, d, E, F, G, H, I, J, K, L, aQ, aR, aS, aT int32
	var aU, aV, aW, n, g, o, p, q, h, r, N, O, P, i, aX, b int32
	var s, Q, R, S, aY, aZ, a0, T, a1, U, a2, a3, a4, V, a5, a6 int32
	var W, X, a7, Y, a8, a9, Z, ba, bb, bc, aa, bd, ab, ac, be, bf int32
	var ad, ae, bg, af, bh, bi, bj, bk, ag, bl, t, bm int32
	u = 0
	ah = m.G0
	m.G0 = ah - 32
	ai = m.G0
	if ai < u {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aj != 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+440))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	v = m.T0[al].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	switch v - 1 {
	case 0:
		goto g
	case 1:
		goto h
	default:
		A = v
	}
i:
	t = A
d:
	bm = m.G0
	m.G0 = bm + 32
	return t
f:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if 11 <= k {
		goto j
	}
	l = k
k:
	if e != 0 {
		goto l
	}
	f = 8
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+308)) = 4294967297
	if l <= 0 {
		goto n
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	D = 1
	d = aP + 12
	E = D
	F = l
	G = D
	H = u
o:
	I = d - 4
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if 4294967292 <= uint32(J-5) {
		goto p
	}
q:
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = 18
	aQ = *(*int32)(unsafe.Add(a, uint32(L)))
	m.T0[aQ].(func(*base.Module, int32))(m, l0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	aV = *(*int32)(unsafe.Add(a, uint32(I)))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	n = aU
	g = aS
	o = aW
	p = aT
	q = aV
r:
	if p < n {
		goto s
	}
	h = p
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+312)) = h
	if q < o {
		goto u
	}
	r = q
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+308)) = r
	N = H + 1
	if N < g {
		d = d + 84
		E = h
		F = g
		G = r
		H = N
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+316)) = f
	if 0 < g {
		goto w
	}
	O = h
x:
	if e != 0 {
		goto y
	}
	P = 3
z:
	ad = O
	ae = P
A:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	af = ad << (uint(ae) % 32)
	bh = base.I32_div_s(int32(int64(bg)+int64(af))-1, af)
	*(*int32)(unsafe.Add(a, uint32(l0)+320)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if bj <= bi {
		goto B
	}
	ag = 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	*(*int32)(unsafe.Add(a, uint32(bl)+16)) = ag
	t = 1
	goto d
e:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = 15
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	m.T0[aI].(func(*base.Module, int32))(m, l0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto c
D:
	switch j - 8 {
	case 0, 4:
		goto c
	default:
		goto e
	}
b:
	A = 2
	goto i
h:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 1
	aB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aB != 0 {
		goto E
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if aG <= z {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = z
	goto b
g:
	an = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if an != 0 {
		goto F
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ax == 0 {
		goto G
	}
H:
	Fn22519(m, l0)
	a = m.M
	aA = m.ExcPending
	if aA == 0 {
		t = 1
		goto d
	}
a:
	return 0
F:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	e = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if ap <= 65500 {
		goto I
	}
J:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(ar)+20)) = 281320357888041
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.T0[at].(func(*base.Module, int32))(m, l0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+12))
	w = aw
K:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if w == 0 {
		goto D
	}
	if 4294967281 <= uint32(j-17) {
		goto c
	}
	goto e
I:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aq < 65501 {
		w = e
		goto K
	}
	goto J
G:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = 35
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	m.T0[ay].(func(*base.Module, int32))(m, l0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto H
E:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+440))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+16))
	if aD == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = 59
	aE = *(*int32)(unsafe.Add(a, uint32(y)))
	m.T0[aE].(func(*base.Module, int32))(m, l0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
j:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = 26
	aK = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aK)+28)) = 10
	aL = *(*int32)(unsafe.Add(a, uint32(l0)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	m.T0[aM].(func(*base.Module, int32))(m, l0)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	l = aO
	goto k
l:
	f = 1
	goto m
w:
	if e != 0 {
		goto L
	}
	i = 3
M:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	b = aX
	s = 64
	Q = 0
N:
	*(*int32)(unsafe.Add(a, uint32(b+36))) = f
	R = b + 28
	S = b + 8
	aY = *(*int32)(unsafe.Add(a, uint32(S)))
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	T = a0 << (uint(i) % 32)
	a1 = base.I32_div_s(int32(int64(aY*aZ)+int64(T))-1, T)
	*(*int32)(unsafe.Add(a, uint32(R))) = a1
	U = b + 12
	a2 = *(*int32)(unsafe.Add(a, uint32(U)))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	V = a4 << (uint(i) % 32)
	a5 = base.I32_div_s(int32(int64(a2*a3)+int64(V))-1, V)
	*(*int32)(unsafe.Add(a, uint32(b+32))) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	W = a6 + s
	X = 40
	*(*int32)(unsafe.Add(a, uint32(W-X))) = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(R)))
	Y = 1
	*(*int32)(unsafe.Add(a, uint32(W))) = a7 - Y
	a8 = *(*int32)(unsafe.Add(a, uint32(S)))
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	ba = base.I32_div_s(a8*a9+Z-Y, Z)
	*(*int32)(unsafe.Add(a, uint32(b+X))) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(U)))
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	bd = base.I32_div_s(bb*bc+aa-1, aa)
	*(*int32)(unsafe.Add(a, uint32(b+76))) = 0
	ab = 1
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ab
	*(*int32)(unsafe.Add(a, uint32(b+44))) = bd
	ac = Q + ab
	be = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if ac < be {
		b = b + 84
		s = s + 4
		Q = ac
		goto N
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	ad = bf
	ae = i
	goto A
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+316)) = f
	O = 1
	goto x
p:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 4294967291 < uint32(K-5) {
		n = E
		g = F
		o = G
		p = K
		q = J
		goto r
	}
	goto q
s:
	h = n
	goto t
u:
	r = o
	goto v
y:
	P = 0
	goto z
L:
	i = 0
	goto M
B:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	ag = base.B2i32(bk != 0)
	goto C
}
func Fn22861(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, D, b, E, e, F, G, H, I, f, J, K, L, N, O, g int32
	var P, Q, R, S, h, T, U, V, W, i, X, Y, Z, aa, ab, ac int32
	var j, ad, ae, af, ag, ah, ai, k, aj, ak, al, am, an, ao, l, ap int32
	var aq, ar, as, at, au, n, av, aw, ax, o, ay, az, aA, aB, aC, aD int32
	var p, aE, aF, aG, q, aH, aI, aJ, aK, r, aL, aM, aN, s, aO, aP int32
	var aQ, aR, t, aS, aT, aU, aV, u, aW, aX, aY, aZ, v, a0, a1, d int32
	var c, a2, w, a3, a4, x, a5, a6, a7, A, a8, a9, ba, B, bb, bc int32
	var bd, be, y, bf, bg, bh, bi, bj, C int32
	_, _ = G, aI
	z = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	if E <= z {
		goto d
	}
	C = z
e:
	m.G0 = b + 16
	return C
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	switch l0 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	case 4:
		goto j
	case 5:
		goto k
	case 6:
		goto l
	case 7:
		goto m
	case 8:
		goto n
	case 9:
		goto o
	case 10:
		goto p
	case 11:
		goto q
	case 12:
		goto r
	case 13:
		goto s
	case 14:
		goto t
	case 15:
		goto u
	case 16:
		goto v
	case 17:
		goto w
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 16
b:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	C = bj
	goto e
t:
	y = Fn25472(m, 240)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if y != 0 {
		goto x
	}
y:
	Fn22876(m, b+12, y, l2)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto b
s:
	v = Fn25472(m, 256)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if v != 0 {
		goto z
	}
A:
	Fn22876(m, b+12, v, l2)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto b
r:
	u = Fn25472(m, 232)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if u != 0 {
		goto B
	}
C:
	Fn22876(m, b+12, u, l2)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto b
q:
	t = Fn25472(m, 232)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if t != 0 {
		goto D
	}
E:
	Fn22876(m, b+12, t, l2)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto b
p:
	s = Fn25472(m, 232)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if s != 0 {
		goto F
	}
G:
	Fn22876(m, b+12, s, l2)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto b
o:
	r = Fn25472(m, 232)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if r != 0 {
		goto H
	}
I:
	Fn22876(m, b+12, r, l2)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
n:
	q = Fn25472(m, 240)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if q != 0 {
		goto J
	}
K:
	Fn22876(m, b+12, q, l2)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto b
m:
	p = Fn25472(m, 232)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if p != 0 {
		goto L
	}
M:
	Fn22876(m, b+12, p, l2)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
u:
	o = Fn25472(m, 232)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if o != 0 {
		goto N
	}
O:
	Fn22876(m, b+12, o, l2)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
l:
	n = Fn25472(m, 232)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if n != 0 {
		goto P
	}
Q:
	Fn22876(m, b+12, n, l2)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
w:
	l = Fn25472(m, 232)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if l != 0 {
		goto R
	}
S:
	Fn22876(m, b+12, l, l2)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
k:
	k = Fn25472(m, 232)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if k != 0 {
		goto T
	}
U:
	Fn22876(m, b+12, k, l2)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
v:
	j = Fn25472(m, 232)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if j != 0 {
		goto V
	}
W:
	Fn22876(m, b+12, j, l2)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
j:
	i = Fn25472(m, 232)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if i != 0 {
		goto X
	}
Y:
	Fn22876(m, b+12, i, l2)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
i:
	h = Fn25472(m, 256)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if h != 0 {
		goto Z
	}
aa:
	Fn22876(m, b+12, h, l2)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
h:
	g = Fn25472(m, 256)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if g != 0 {
		goto ab
	}
ac:
	Fn22876(m, b+12, g, l2)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
g:
	f = Fn25472(m, 256)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if f != 0 {
		goto ad
	}
ae:
	Fn22876(m, b+12, f, l2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
f:
	e = Fn25472(m, 256)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if e != 0 {
		goto af
	}
ag:
	Fn22876(m, b+12, e, l2)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		goto b
	}
a:
	return 0
af:
	G = Fn23316(m, e, l1, l2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto ag
ad:
	K = Fn23316(m, f, l1, l2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = 23904192
	Fn23443(m, l2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto ae
ab:
	Q = Fn23316(m, g, l1, l2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = 23884464
	goto ac
Z:
	U = Fn23316(m, h, l1, l2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = 23940220
	goto aa
X:
	Y = Fn24770(m, l1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = Fn22871(m, i, Y, l1, l2)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = 23921988
	goto Y
V:
	ae = Fn24770(m, l1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn22871(m, j, ae, l1, l2)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = 23901408
	goto W
T:
	ak = Fn24770(m, l1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = Fn22871(m, k, ak, l1, l2)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = 23901160
	goto U
R:
	aq = Fn24770(m, l1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = Fn22871(m, l, aq, l1, l2)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = 23903420
	goto S
P:
	Fn23391(m, n, l1, l2)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto Q
N:
	az = Fn24770(m, l1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = Fn22871(m, o, az, l1, l2)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = 23901656
	goto O
L:
	Fn23353(m, p, l1, l2)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto M
J:
	aI = Fn22967(m, q, l1, l2)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto K
H:
	Fn23377(m, r, l1, l2)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto I
F:
	aP = Fn23009(m, s, l1, l2)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = 23892060
	goto G
D:
	aT = Fn23009(m, t, l1, l2)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = 23896936
	goto E
B:
	aX = Fn23009(m, u, l1, l2)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = 23897184
	goto C
z:
	a1 = m.G0
	d = a1 - 16
	m.G0 = d
	c = Fn23316(m, v, l1, l2)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 23903888
	w = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = w
	a3 = Fn25613(m, l1, 8424852, w, w, d+12)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	x = 0
	a5 = Fn25613(m, l1, 8746366, x, x, d+12)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a3 != x-a5 {
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 0 < a7 {
		goto c
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(c)+141)))
	if 2 == int32(uint32(A)>>3)&15 {
		goto c
	}
	a8 = A&65415 | 16
	*(*uint16)(unsafe.Add(a, uint32(c)+141)) = uint16(a8)
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	ba = a9 & 253
	*(*uint8)(unsafe.Add(a, uint32(c)+140)) = uint8(ba)
c:
	B = 4
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+143)))
	if B != bb {
		goto ah
	}
ai:
	m.G0 = d + 16
	goto A
ah:
	*(*uint8)(unsafe.Add(a, uint32(c)+143)) = uint8(B)
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	bd = bc & 253
	*(*uint8)(unsafe.Add(a, uint32(c)+140)) = uint8(bd)
	goto ai
x:
	bg = Fn22967(m, y, l1, l2)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = 23892484
	goto y
}
func Fn23712(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, ag, b, ah, f, y, ai, aj, ak, al, z, d, am, an, ao, g int32
	var k, ap, aq, A, ar, as, at, au, av, l, B, e, c, h, C, aw int32
	var ax, ay, az, aA, D, aB, aC, n, o, aD, aE, E, aF, aG, p, F int32
	var G, aH, aI, H, I, aJ, aK, i, q, J, aL, aM, aN, aO, aP, r int32
	var K, aQ, L, aR, N, aS, aT, s, aU, t, O, P, Q, aV, aW, aX int32
	var aY, aZ, R, S, T, a0, U, V, W, a1, a2, a3, a4, a5, X, Y int32
	var a6, a7, j, a8, a9, u, ba, bb, bc, bd, be, bf, bg, bh, bi, bj int32
	var Z, aa, ab, ac, v, bk, ad, bl, bm, w, ae, bn, bo, bp, bq, br int32
	var bs, bt, bu, bv int32
	var af, bw int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = aj, at, aJ, aN, aS, aX, a3, a6, bd, bg, bq, bs, bu
	x = 0
	ag = m.G0
	b = ag - 400
	m.G0 = b
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+644)))
	if ah&1 != 0 {
		goto h
	}
i:
	m.G0 = b + 400
	return
h:
	f = b + 336
	y = 13
	*(*uint8)(unsafe.Add(a, uint32(f)+10)) = uint8(y)
	*(*uint16)(unsafe.Add(a, uint32(f)+8)) = uint16(y)
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = 23905156
	Fn23716(m, b+80, l0, b+336, l3)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = Fn23502(m, b+336)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(b)+84)))
	if 32 <= uint32(al) {
		goto j
	}
k:
	bu = Fn26714(m, b+80)
	a = m.M
	bv = m.ExcPending
	if bv == 0 {
		goto i
	}
a:
	return
j:
	af = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = af
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = z
	*(*uint8)(unsafe.Add(a, uint32(b)+352)) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = b + 356
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = af
	d = Fn23668(m, l1, b+336, l3)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	switch an - 1 {
	case 0:
		goto l
	case 1:
		goto m
	default:
		s = x
	}
d:
	aU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	t = *(*int32)(unsafe.Add(a, uint32(aU+s<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(t)+8))
	P = O >> 31
	if O^P-P == 1 {
		goto e
	}
	Q = Fn25595(m, b+200, l0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Fn23717(m, b+16, Q, 8596351, l3)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = Fn25590(m, Q)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	R = int32(*(*int16)(unsafe.Add(a, uint32(b)+20)))
	if R < 0 {
		goto n
	}
	S = R >> 5
o:
	if S != 1 {
		goto b
	}
	T = Fn26714(m, b+16)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(t)+8))
	V = U >> 31
	if U^V-V == 1 {
		goto e
	}
	W = Fn25595(m, b+164, l0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	Fn23717(m, T, W, 8417391, l3)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = Fn25590(m, W)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	X = int32(*(*int16)(unsafe.Add(a, uint32(b)+20)))
	if X < 0 {
		goto p
	}
	Y = X >> 5
q:
	if Y != 1 {
		goto b
	}
	a6 = Fn26714(m, T)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
e:
	j = b + 144
	a8 = *(*int32)(unsafe.Add(a, _consts[99]))
	a9 = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(a8+a9<<2)))
	*(*int32)(unsafe.Add(a, uint32(j))) = u
	if u == 0 {
		goto r
	}
	ba = Fn28022(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ba
s:
	bw = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bw
	Fn23681(m, b+152, b+8, l3)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	Fn23716(m, b+16, l0, b+152, l3)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = Fn23502(m, b+152)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
b:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+388))
	Fn24939(m, bi)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+340))
	if 0 < Z {
		goto t
	}
u:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+352)))
	if bn != 0 {
		goto v
	}
f:
	bq = Fn26722(m, l2+640, b+16)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = Fn26714(m, b+16)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto k
g:
	bg = Fn26714(m, b+272)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
	bf = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(bf)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24309316
	goto b
l:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+8))
	g = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = g - 1
	ap = *(*int32)(unsafe.Add(a, uint32(ao+k<<2)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if aq < 0 {
		goto w
	}
	i = x
	q = k
x:
	if q <= i {
		s = i
		goto d
	}
	J = Fn25595(m, b+272, l0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Fn23717(m, b+16, J, 8546625, l3)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = Fn25590(m, J)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+24))
	r = int32(*(*int16)(unsafe.Add(a, uint32(b)+20)))
	if r < 0 {
		goto y
	}
	K = r >> 5
z:
	if K != 1 {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if r&2 != 0 {
		goto A
	}
	L = aQ
B:
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if aR == 48 {
		goto C
	}
	N = q
D:
	aS = Fn26714(m, b+16)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	s = N
	goto d
w:
	A = Fn25595(m, b+236, l0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn23717(m, b+272, A, 8603270, l3)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = Fn25590(m, A)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+280))
	l = int32(*(*int16)(unsafe.Add(a, uint32(b)+276)))
	if l < 0 {
		goto E
	}
	B = l >> 5
F:
	if B != 1 {
		goto G
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if l&2 != 0 {
		goto H
	}
	D = aA
I:
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	if aB != 49 {
		goto J
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	p = aG
	F = -1
K:
	G = F + 1
	aH = *(*int32)(unsafe.Add(a, uint32(p)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	if 0 <= aI {
		p = p + 4
		F = G
		goto K
	}
	H = G
	I = k
L:
	aJ = Fn26714(m, b+272)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	i = H
	q = I
	goto x
E:
	B = av
	goto F
G:
	e = b + 16
	c = b + 272
	*(*int32)(unsafe.Add(a, uint32(e))) = 24309316
	h = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(h)
	if h&2 != 0 {
		goto M
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ax
	if h < 0 {
		goto N
	}
O:
	az = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(az)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
c:
	goto g
M:
	if e == c {
		goto c
	}
	C = h >> 5 << 1
	if C == 0 {
		goto c
	}
	base.MemoryCopy(m, b+22, b+278, C)
	goto c
N:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ay
	goto O
P:
	H = 0
	I = n - 1
	goto L
H:
	D = b + 278
	goto I
J:
	if 0 < g {
		goto Q
	}
R:
	aF = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(aF)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24309316
	goto g
Q:
	aC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	n = g
	o = aC + g<<2 - 4
S:
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if 0 <= aE {
		goto P
	}
	E = n - 1
	if 0 < E {
		n = E
		o = o - 4
		goto S
	}
	goto R
y:
	K = aP
	goto z
A:
	L = b + 22
	goto B
C:
	N = i
	goto D
n:
	S = aZ
	goto o
p:
	Y = a5
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 0
	goto s
t:
	aa = 0
	ab = aa
	ac = Z
	v = aa
T:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+344))
	ad = *(*int32)(unsafe.Add(a, uint32(bk+v)))
	if ad != 0 {
		goto U
	}
	w = ac
V:
	ae = ab + 1
	if ae < w {
		ab = ae
		ac = w
		v = v + 4
		goto T
	}
	goto u
U:
	Fn24939(m, ad)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+340))
	w = bm
	goto V
v:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+344))
	Fn25474(m, bo)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn24028(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var k, i, b, Y, j, t, Z, aa, ab, u, v, w, ac, c, ad, x int32
	var y, e, l, z, A, ae, n, o, af, B, ag, ah, C, D, ai, E int32
	var F, aj, ak, al, G, H, am, an, ao, ap, f, I, g, J, K, aq int32
	var p, L, N, ar, as, O, d, P, at, q, Q, R, S, au, av, aw int32
	var ax, ay, az, T, r, aA, s, aB, U, V, aC, aD, aE, W, X, aF int32
	var aG, aH, aI int32
	var h, aJ, aK int64
	k = 0
	i = m.G0
	b = i + -64
	m.G0 = b
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if uint32(Y) <= 31 {
		goto g
	}
	Z = 1
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(Z)
	if l3&512 != 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l2)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	u = ab
i:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = 0
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 23918572
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 23918548
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i + -32
	w = i + -52
	ac = m.G0
	c = ac - 48
	m.G0 = c
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if x < v {
		goto j
	}
	y = x >> 5
k:
	if y == 0 {
		goto a
	}
	e = 0
	l = k
	z = k
	A = k
l:
	if e < 0 {
		goto a
	}
	if e != 0 {
		goto m
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if E < 0 {
		goto n
	}
	F = E >> 5
o:
	if F <= 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l
	aJ = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aK
	Fn23561(m, c+32, c, l1, l5)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < aj {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+40))
	al = *(*int32)(unsafe.Add(a, uint32(c)+32))
	G = *(*int32)(unsafe.Add(a, uint32(c)+44))
	H = *(*int32)(unsafe.Add(a, uint32(c)+36))
	am = *(*int32)(unsafe.Add(a, uint32(w)))
	an = *(*int32)(unsafe.Add(a, uint32(am)+8))
	m.T0[an].(func(*base.Module, int32, int32, int32, int32))(m, w, G, H, l5)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l5)))
	if ap <= 0 {
		e = al
		l = ak
		z = H
		A = G
		goto l
	}
a:
	m.G0 = c + 48
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	I = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23918308
	g = i + -44
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = J
	K = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = K
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(aq)
	p = i + -32
	if p == J {
		goto p
	}
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(ar)
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 3
	*(*int32)(unsafe.Add(a, uint32(g))) = p
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = I
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23919316
	as = *(*int32)(unsafe.Add(a, uint32(f)+8))
	O = int32(*(*int16)(unsafe.Add(a, uint32(f)+4)))
	d = l0 + 32
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 42
	at = *(*int32)(unsafe.Add(a, uint32(l5)))
	if P < at {
		goto d
	}
	if O < 0 {
		goto s
	}
	q = O >> 5
t:
	if q < 4 {
		goto d
	}
	Q = 1
	R = q + Q
	S = Fn25472(m, R<<(uint(Q)%32))
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto c
	}
	if S == 0 {
		goto d
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if av != 0 {
		goto u
	}
v:
	ay = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(ay)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(d))) = S
d:
	az = *(*int32)(unsafe.Add(a, uint32(l5)))
	if az <= 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 23918572
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 23918548
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if aG != 0 {
		goto y
	}
e:
	m.G0 = b - -64
	return
g:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = j
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l0 + 16
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23918308
	t = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+42)) = uint16(t)
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23919316
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l0 + 42
	goto e
h:
	u = 0
	goto i
j:
	y = ad
	goto k
m:
	switch l {
	case 0:
	default:
		goto b
	case 2:
		goto z
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if C < 0 {
		goto A
	}
	D = C >> 5
B:
	if e < D {
		goto b
	}
	goto a
z:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if n < 0 {
		goto C
	}
	o = n >> 5
D:
	if uint32(o) <= uint32(e) {
		goto b
	}
	if e != o-1 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if n&2 != 0 {
		goto E
	}
	B = af
F:
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(e<<1+B))))
	if ag != 39 {
		goto b
	}
	goto a
C:
	o = ae
	goto D
E:
	B = l1 + 6
	goto F
A:
	D = ah
	goto B
n:
	F = ai
	goto o
c:
	return
p:
	L = l0 + 16
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = L
	N = K << 2
	if N == 0 {
		goto q
	}
	base.MemoryCopy(m, L, p, N)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = I
	goto r
s:
	q = as
	goto t
u:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn25474(m, aw)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto c
	}
	goto v
w:
	T = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	r = base.I32_extend16_s(T)
	if T&17 != 0 {
		s = 0
		goto f
	}
	if r&2 != 0 {
		s = f + 6
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)+16))
	s = aA
f:
	aB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if r < 0 {
		goto G
	}
	U = r >> 5
H:
	V = U << 1
	if V != 0 {
		goto I
	}
J:
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+8))
	W = int32(*(*int16)(unsafe.Add(a, uint32(f)+4)))
	if W < 0 {
		goto K
	}
	X = W >> 5
L:
	aF = 0
	*(*uint16)(unsafe.Add(a, uint32(aD+X<<1))) = uint16(aF)
	goto x
G:
	U = aB
	goto H
I:
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryCopy(m, aC, s, V)
	goto J
K:
	X = aE
	goto L
y:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn25474(m, aH)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto c
	}
	goto e
	goto e
}
func Fn24275(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var cf, b, cg, c, ch, ci, aM, cj, ck, cl, aN, cm, aO, s, t, N int32
	var aP, u, cn, co, O, cp, v, aQ, aR, P, aS, aT, aU, aV, aW, aX int32
	var h, cq, aY, w, n, Q, aZ, x, cr, cs, R, ct, y, a0, a1, S int32
	var a2, a3, a4, a5, a6, a7, z, a8, cu, a9, A, o, T, cv, ba, U int32
	var cw, bb, B, bc, bd, V, be, cx, W, bf, bg, bh, X, bi, C, cy int32
	var bj, bk, D, p, bl, Y, Z, cz, k, cA, bm, aa, E, bn, bo, ab int32
	var bp, bq, br, ac, bs, ad, ae, cB, cC, e, cD, af, cE, F, bt, bu int32
	var cF, bv, bw, bx, ag, ah, cG, ai, i, cH, aj, by, ak, bz, cI, al int32
	var G, am, bA, bB, bC, q, cJ, bD, an, cK, bE, bF, bG, bH, cL, ao int32
	var H, bI, cM, cN, cO, cP, cQ, cR, f, cS, ap, cT, I, bJ, bK, cU int32
	var bL, bM, bN, aq, ar, cV, as, j, cW, at, bO, au, bP, cX, av, J int32
	var aw, bQ, bR, bS, r, cY, bT, ax, cZ, bU, bV, bW, bX, c0, ay, K int32
	var bY, c1, c2, c3, c4, c5, c6, bZ, c7, az, aA, c8, l, c9, b0, aB int32
	var L, b1, b2, aC, b3, b4, b5, aD, b6, aE, aF, da, db, aG, dc, g int32
	var dd, b7, de, d, df, aH, dg, dh, di, dj, dk, dl, dm, dn, aI, aJ int32
	var do, dp, b8, dq, b9, dr, ds, aK, ca, cb, dt, aL, cc, du, dv, dw int32
	var dx, dy, dz, dA int32
	var dB, cd, ce float64
	_, _, _, _, _, _, _, _, _, _, _ = ch, cB, cM, cP, c1, c4, da, dm, do, dx, dz
	cf = m.G0
	b = cf - 160
	m.G0 = b
	cg = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < cg {
		goto b
	}
	c = l0 + 16
	ch = Fn26720(m, c, l2)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	aM = Fn24279(m, l0, l1, l3, l4)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = aM
	if aM != 0 {
		goto m
	}
	aN = 0
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aN
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aO = int32(*(*int16)(unsafe.Add(a, uint32(l0)+20)))
	if aO < 0 {
		goto o
	}
	s = aO >> 5
p:
	t = s & (s >> 31)
	N = s - t
	aP = -1
	u = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if u&1 != 0 {
		h = aP
		goto e
	}
	cn = int32(*(*uint16)(unsafe.Add(a, _consts[100])))
	if cn == 0 {
		h = aP
		goto e
	}
	co = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if u&2 != 0 {
		goto q
	}
	O = co
r:
	cp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if u < 0 {
		goto s
	}
	v = u >> 5
t:
	if t < v {
		goto u
	}
	aQ = v
v:
	aR = 0
	if aR <= t {
		goto w
	}
	P = aR
x:
	aS = v - P
	if N < aS {
		goto y
	}
	aT = aS
z:
	aU = 0
	if aU <= N {
		goto A
	}
	aV = aU
B:
	aW = Fn26957(m, O+P<<1, aV, 23929226, -1)
	a = m.M
	if aW != 0 {
		goto C
	}
	aX = -1
D:
	h = aX
e:
	if h < 0 {
		goto b
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aY = int32(*(*int16)(unsafe.Add(a, uint32(l0)+20)))
	if aY < 0 {
		goto E
	}
	w = aY >> 5
F:
	if h < w {
		goto G
	}
	n = w
H:
	Q = w - n
	aZ = -1
	x = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if x&1 != 0 {
		z = aZ
		goto f
	}
	cr = int32(*(*uint16)(unsafe.Add(a, _consts[101])))
	if cr == 0 {
		z = aZ
		goto f
	}
	cs = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if x&2 != 0 {
		goto I
	}
	R = cs
J:
	ct = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if x < 0 {
		goto K
	}
	y = x >> 5
L:
	if n < y {
		goto M
	}
	a0 = y
N:
	a1 = 0
	if a1 <= n {
		goto O
	}
	S = a1
P:
	a2 = y - S
	if Q < a2 {
		goto Q
	}
	a3 = a2
R:
	a4 = 0
	if a4 <= Q {
		goto S
	}
	a5 = a4
T:
	a6 = Fn26957(m, R+S<<1, a5, 23929232, -1)
	a = m.M
	if a6 != 0 {
		goto U
	}
	a7 = -1
V:
	z = a7
f:
	if z < 0 {
		goto b
	}
	a8 = 44
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	a9 = int32(*(*int16)(unsafe.Add(a, uint32(l0)+20)))
	if a9 < 0 {
		goto W
	}
	A = a9 >> 5
X:
	if h < A {
		goto Y
	}
	o = A
Z:
	T = A - o
	cv = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if ba&2 != 0 {
		goto aa
	}
	U = cv
ab:
	cw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bb = base.I32_extend16_s(ba)
	if bb < 0 {
		goto ac
	}
	B = bb >> 5
ad:
	if o < B {
		goto ae
	}
	bc = B
af:
	bd = 0
	if bd <= o {
		goto ag
	}
	V = bd
ah:
	be = 0
	cx = m.G0
	W = cx - 16
	m.G0 = W
	*(*uint16)(unsafe.Add(a, uint32(W)+14)) = uint16(a8)
	bf = B - V
	if T < bf {
		goto ai
	}
	bg = bf
aj:
	bh = 0
	if bh <= T {
		goto ak
	}
	X = bh
al:
	if X <= 0 {
		D = be
		goto g
	}
	bi = X << 1
	C = U + V<<1
am:
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if a8 == cy {
		goto an
	}
	bj = 2
	bk = bi - bj
	if bk != 0 {
		bi = bk
		C = C + bj
		goto am
	}
	D = be
g:
	m.G0 = W + 16
	if D != 0 {
		goto ao
	}
	p = -1
ap:
	if p < 0 {
		goto aq
	}
	bl = 2
	Y = h + bl
	Z = p - h - bl
	cz = m.G0
	k = cz - 16
	m.G0 = k
	cA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	aa = base.I32_extend16_s(bm)
	if aa < 0 {
		goto ar
	}
	E = aa >> 5
as:
	if Y < E {
		goto at
	}
	bn = E
au:
	bo = 0
	if bo <= Y {
		goto av
	}
	ab = bo
aw:
	if bm&17 == 0 {
		goto ax
	}
ay:
	ad = -2
	ae = l0 + 22
h:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ae + ab<<1
	cB = Fn26703(m, b+96, 0, k+12, ad)
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = cC
	m.G0 = k + 16
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 23929238
	e = b + 32
	cD = 8
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(cD)
	*(*int32)(unsafe.Add(a, uint32(e))) = 24309316
	af = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if af == 0 {
		goto az
	}
	F = Fn26959(m, af)
	a = m.M
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if F <= 1023 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = F
	bu = bt | -32
aB:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = af
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(bu)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = F + 1
aC:
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(b)+100)))
	bv = 1
	bw = cF & bv
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if bx&bv != 0 {
		goto aD
	}
	if bw != 0 {
		goto aE
	}
	ag = b + 96
	ah = 0
	cG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ai = base.I32_extend16_s(bx)
	if ai < ah {
		goto aF
	}
	i = ai >> 5
aG:
	cH = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if ai&2 != 0 {
		goto aH
	}
	aj = cH
aI:
	by = 0
	if by < i {
		goto aJ
	}
	ak = by
aK:
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(ag)+4)))
	if bz&1 != 0 {
		goto aL
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	al = base.I32_extend16_s(bz)
	if al < 0 {
		goto aM
	}
	G = al >> 5
aN:
	if ah < G {
		goto aO
	}
	am = G
aP:
	bA = G - am
	if i < bA {
		goto aQ
	}
	bB = bA
aR:
	bC = 0
	if bC <= i {
		goto aS
	}
	q = bC
aT:
	if aj == 0 {
		goto aU
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	bD = i & (i >> 31) << 1
	an = aj + bD
	if ak < 0 {
		goto aV
	}
	bE = ak
aW:
	if bE != q {
		goto aX
	}
	bF = 1
	if q == 0 {
		ao = bF
		goto i
	}
	if al&2 != 0 {
		goto aY
	}
	bG = cJ
aZ:
	bH = am<<1 + bG
	if bH == an {
		ao = bF
		goto i
	}
	cL = Fn26970(m, bH, an, q)
	a = m.M
	ao = base.B2i32(cL == 0)
i:
	H = ao
c:
	bI = base.B2i32(H == 0)
a0:
	cM = Fn26714(m, e)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cO
	if bI != 0 {
		goto j
	}
	bZ = 0
a1:
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	az = p + 1
	aA = z + (p ^ -1)
	c8 = m.G0
	l = c8 - 16
	m.G0 = l
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	aB = base.I32_extend16_s(b0)
	if aB < 0 {
		goto a2
	}
	L = aB >> 5
a3:
	if az < L {
		goto a4
	}
	b1 = L
a5:
	b2 = 0
	if b2 <= az {
		goto a6
	}
	aC = b2
a7:
	if b0&17 == 0 {
		goto a8
	}
a9:
	aE = -2
	aF = l0 + 22
k:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aF + aC<<1
	da = Fn26703(m, b+32, 0, l+12, aE)
	a = m.M
	db = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = db
	m.G0 = l + 16
	aG = Fn25472(m, 232)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	if aG != 0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
bb:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = aG
	dx = Fn26714(m, b+32)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
bc:
	dz = Fn26714(m, b+96)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
b:
	m.G0 = b + 160
	return
a:
	return
m:
	ck = Fn24279(m, l0, l1, l3, l4)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	aN = ck
	goto n
o:
	s = cm
	goto p
q:
	O = l0 + 22
	goto r
s:
	v = cp
	goto t
u:
	aQ = t
	goto v
w:
	P = aQ
	goto x
y:
	aT = N
	goto z
A:
	aV = aT
	goto B
C:
	aX = (aW - O) >> 1
	goto D
E:
	w = cq
	goto F
G:
	n = h
	goto H
I:
	R = l0 + 22
	goto J
K:
	y = ct
	goto L
M:
	a0 = n
	goto N
O:
	S = a0
	goto P
Q:
	a3 = Q
	goto R
S:
	a5 = a3
	goto T
U:
	a7 = (a6 - R) >> 1
	goto V
W:
	A = cu
	goto X
Y:
	o = h
	goto Z
aa:
	U = l0 + 22
	goto ab
ac:
	B = cw
	goto ad
ae:
	bc = o
	goto af
ag:
	V = bc
	goto ah
ai:
	bg = T
	goto aj
ak:
	X = bg
	goto al
an:
	D = C
	goto g
ao:
	p = (D - U) >> 1
	goto ap
aq:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 9
	goto b
ar:
	E = cA
	goto as
at:
	bn = Y
	goto au
av:
	ab = bn
	goto aw
ax:
	bp = E - ab
	if Z < bp {
		goto bd
	}
	bq = bp
be:
	br = 0
	if br <= Z {
		goto bf
	}
	ac = br
bg:
	if aa&2 != 0 {
		goto bh
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if bs != 0 {
		ad = ac
		ae = bs
		goto h
	}
	goto ay
bd:
	bq = Z
	goto be
bf:
	ac = bq
	goto bg
bh:
	ad = ac
	ae = l0 + 22
	goto h
az:
	cE = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(cE)
	goto aC
aA:
	bu = bt&31 | F<<5
	goto aB
j:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 23929256
	f = b + 32
	cS = 8
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(cS)
	*(*int32)(unsafe.Add(a, uint32(f))) = 24309316
	ap = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if ap == 0 {
		goto bi
	}
	I = Fn26959(m, ap)
	a = m.M
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if I <= 1023 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = I
	bK = bJ | -32
bk:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ap
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(bK)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = I + 1
bl:
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(b)+100)))
	bL = 1
	bM = cU & bL
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if bN&bL != 0 {
		goto bm
	}
	if bM != 0 {
		goto bn
	}
	aq = b + 96
	ar = 0
	cV = *(*int32)(unsafe.Add(a, uint32(f)+8))
	as = base.I32_extend16_s(bN)
	if as < ar {
		goto bo
	}
	j = as >> 5
bp:
	cW = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if as&2 != 0 {
		goto bq
	}
	at = cW
br:
	bO = 0
	if bO < j {
		goto bs
	}
	au = bO
bt:
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(aq)+4)))
	if bP&1 != 0 {
		goto bu
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	av = base.I32_extend16_s(bP)
	if av < 0 {
		goto bv
	}
	J = av >> 5
bw:
	if ar < J {
		goto bx
	}
	aw = J
by:
	bQ = J - aw
	if j < bQ {
		goto bz
	}
	bR = bQ
bA:
	bS = 0
	if bS <= j {
		goto bB
	}
	r = bS
bC:
	if at == 0 {
		goto bD
	}
	cY = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	bT = j & (j >> 31) << 1
	ax = at + bT
	if au < 0 {
		goto bE
	}
	bU = au
bF:
	if bU != r {
		goto bG
	}
	bV = 1
	if r == 0 {
		ay = bV
		goto l
	}
	if av&2 != 0 {
		goto bH
	}
	bW = cY
bI:
	bX = aw<<1 + bW
	if bX == ax {
		ay = bV
		goto l
	}
	c0 = Fn26970(m, bX, ax, r)
	a = m.M
	ay = base.B2i32(c0 == 0)
l:
	K = ay
d:
	bY = base.B2i32(K == 0)
bJ:
	c1 = Fn26714(m, f)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c3
	if bY == 0 {
		bZ = 1
		goto a1
	}
bK:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto bc
aE:
	cP = Fn26714(m, e)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cR
	goto j
aD:
	bI = base.B2i32(bw == 0)
	goto a0
aF:
	i = cG
	goto aG
aH:
	aj = b + 38
	goto aI
aJ:
	ak = i
	goto aK
aL:
	H = 0
	goto c
aM:
	G = cI
	goto aN
aO:
	am = ah
	goto aP
aQ:
	bB = i
	goto aR
aS:
	q = bB
	goto aT
aU:
	H = base.B2i32(q == 0)
	goto c
aV:
	cK = Fn26959(m, an+bD)
	a = m.M
	bE = cK
	goto aW
aX:
	H = 0
	goto c
aY:
	bG = b + 102
	goto aZ
bi:
	cT = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(cT)
	goto bl
bj:
	bK = bJ&31 | I<<5
	goto bk
bn:
	c4 = Fn26714(m, f)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c6
	goto bK
bm:
	bY = base.B2i32(bM == 0)
	goto bJ
bo:
	j = cV
	goto bp
bq:
	at = b + 38
	goto br
bs:
	au = j
	goto bt
bu:
	K = 0
	goto d
bv:
	J = cX
	goto bw
bx:
	aw = ar
	goto by
bz:
	bR = j
	goto bA
bB:
	r = bR
	goto bC
bD:
	K = base.B2i32(r == 0)
	goto d
bE:
	cZ = Fn26959(m, ax+bT)
	a = m.M
	bU = cZ
	goto bF
bG:
	K = 0
	goto d
bH:
	bW = b + 102
	goto bI
a2:
	L = c9
	goto a3
a4:
	b1 = az
	goto a5
a6:
	aC = b1
	goto a7
a8:
	b3 = L - aC
	if aA < b3 {
		goto bL
	}
	b4 = b3
bM:
	b5 = 0
	if b5 <= aA {
		goto bN
	}
	aD = b5
bO:
	if aB&2 != 0 {
		goto bP
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if b6 != 0 {
		aE = aD
		aF = b6
		goto k
	}
	goto a9
bL:
	b4 = aA
	goto bM
bN:
	aD = b4
	goto bO
bP:
	aE = aD
	aF = l0 + 22
	goto k
ba:
	g = Fn23264(m, aG)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 23929404
	b7 = Fn25595(m, g+76, c7+128)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	d = Fn25665(m, g+112, l4)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(g)+228)) = aH
	*(*int32)(unsafe.Add(a, uint32(g)+224)) = 23929460
	*(*int64)(unsafe.Add(a, uint32(g)+216)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+212)) = aH
	dg = *(*int32)(unsafe.Add(a, uint32(l4)))
	if dg <= aH {
		goto bQ
	}
bR:
	dl = *(*int32)(unsafe.Add(a, uint32(l4)))
	if dl <= 0 {
		goto bS
	}
bT:
	aJ = 0
	do = Fn25675(m, d, 3, aJ, aJ, aJ, l4)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if b8 != 0 {
		goto bU
	}
bV:
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if b9 != 0 {
		goto bW
	}
bX:
	ds = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < ds {
		goto bY
	}
	dt = *(*int32)(unsafe.Add(a, uint32(d)+76))
	aL = dt + 0
	cc = *(*int32)(unsafe.Add(a, uint32(aL)))
	if cc&-2 == 12 {
		goto bZ
	}
	cd = float64(0)
b0:
	ce = cd
b1:
	*(*float64)(unsafe.Add(a, uint32(g)+216)) = ce
b2:
	goto bb
bQ:
	dh = Fn24319(m, b7, bZ, l4)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+228)) = dh
	dj = Fn23985(m, b7, l4)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+212)) = dj
	goto bR
bS:
	dm = Fn26720(m, d+8, b+32)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = aI
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = aI
	*(*int32)(unsafe.Add(a, uint32(d)+95)) = aI
	goto bT
bU:
	dq = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = dq
	goto bV
bW:
	dr = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = dr
	goto bX
bY:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = aK
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = aK
	*(*int32)(unsafe.Add(a, uint32(d)+95)) = aK
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(d)+12)))
	if ca&1 != 0 {
		goto b3
	}
	cb = ca & 30
b4:
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(cb)
	*(*float64)(unsafe.Add(a, uint32(g)+216)) = float64(0)
	goto b2
b3:
	cb = 2
	goto b4
bZ:
	if cc != 12 {
		dv = *(*int32)(unsafe.Add(a, uint32(d)+88))
		dw = int32(*(*int16)(unsafe.Add(a, uint32(aL)+10)))
		dB = *(*float64)(unsafe.Add(a, uint32(dv+dw<<3)))
		cd = dB
		goto b0
	}
	du = int32(*(*int16)(unsafe.Add(a, uint32(aL)+10)))
	ce = base.F64_convert_i32_s(du)
	goto b1
}
func Fn24314(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Q, ae, u, af, j, b, R, k, v, S, w, l, T, ag, U, g int32
	var d, ah, ai, n, V, o, x, h, c, y, W, f, aj, p, ak, z int32
	var A, B, X, C, al, Y, am, Z, q, an, D, E, F, r, ao, G int32
	var H, I, aa, J, ap, ab, aq, s, ar, K, L, N, O, as, ac, at int32
	var i, au, P, av, t, aw, e, ad, ax, ay, az, aA, aB int32
	_, _ = ay, aA
	Q = 0
	ae = m.G0
	u = ae + -64
	m.G0 = u
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	if Q < af {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if k < 0 {
		goto j
	}
	v = k >> 5
k:
	if v <= j {
		h = k
		c = j
		y = R
		goto e
	}
	S = k
	w = j << 1
	l = j
	T = v
l:
	if uint32(T) <= uint32(l) {
		d = Q
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if S&2 != 0 {
		goto m
	}
	U = ag
n:
	g = int32(*(*uint16)(unsafe.Add(a, uint32(U+w))))
	if uint32((g-48)&65535) < 10 {
		goto o
	}
	if uint32((g-97)&65535) < 26 {
		goto p
	}
	if g == 32 {
		goto q
	}
	switch g - 33 {
	case 0:
		d = 17
		goto a
	case 1, 2, 3, 5, 6, 7, 8, 9, 10, 12, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 27, 29, 30:
		goto f
	case 4:
		goto r
	case 11:
		goto s
	case 13:
		goto t
	case 25:
		goto u
	case 26:
		goto v
	case 28:
		goto w
	case 31:
		goto x
	default:
	}
	if g == 126 {
		goto y
	}
	if g != 8230 {
		goto f
	}
	d = 9
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = d
	ah = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	h = ai
	c = l
	y = ah
e:
	W = base.I32_extend16_s(h)
	if W < 0 {
		goto z
	}
	f = W >> 5
A:
	if f <= c {
		goto B
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	switch aj - 1 {
	case 0:
		goto C
	case 1, 2, 4, 5, 8, 12, 15, 17:
		goto D
	default:
	case 6:
		goto E
	case 9:
		goto F
	case 16:
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 65792
	e = c + 1
b:
	ad = Fn26712(m, u, b, c, e-c)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto c
	}
	ay = Fn26722(m, l0+12, ad)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto c
	}
	aA = Fn26714(m, ad)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
d:
	m.G0 = u - -64
	return
j:
	v = R
	goto k
H:
	h = o
	c = n
	y = V
	goto e
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 4
	n = l + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	o = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if o < 0 {
		goto I
	}
	x = o >> 5
J:
	if n < x {
		S = o
		w = w + 2
		l = n
		T = x
		goto l
	}
	goto H
m:
	U = b + 6
	goto n
o:
	d = 1
	goto a
p:
	d = 10
	goto a
s:
	d = 2
	goto a
t:
	d = 7
	goto a
v:
	d = 3
	goto a
u:
	d = 5
	goto a
f:
	d = 0
	goto a
y:
	d = 18
	goto a
x:
	d = 6
	goto a
r:
	d = 13
	goto a
w:
	d = 16
	goto a
I:
	x = V
	goto J
z:
	f = y
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 30
	goto d
E:
	i = c + 1
	if base.B2i32(f <= i)|base.B2i32(uint32(f) <= uint32(i)) != 0 {
		e = i
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if h&2 != 0 {
		goto K
	}
	P = au
L:
	av = int32(*(*uint16)(unsafe.Add(a, uint32(P+i<<1))))
	if av != 46 {
		e = i
		goto b
	}
	t = c + 2
	if base.B2i32(f <= t)|base.B2i32(uint32(f) <= uint32(t)) == 0 {
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 8
	e = t
	goto b
G:
	O = c + 1
	if uint32(f) <= uint32(O) {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if h&2 != 0 {
		goto O
	}
	ac = as
P:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(O<<1+ac))))
	if at != 61 {
		goto g
	}
	e = c + 2
	goto b
D:
	e = c + 1
	goto b
F:
	r = c + 1
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if G < 0 {
		goto Q
	}
	H = G >> 5
R:
	if base.B2i32(H <= r)|base.B2i32(uint32(H) <= uint32(r)) != 0 {
		N = r
		goto h
	}
	I = r
	aa = G
	J = c<<1 + 2
S:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aa&2 != 0 {
		goto T
	}
	ab = ap
U:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(ab+J))))
	if 25 < uint32((aq-97)&65535) {
		N = I
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 10
	s = I + 1
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	K = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if K < 0 {
		goto V
	}
	L = K >> 5
W:
	if base.B2i32(s < L)&base.B2i32(uint32(s) < uint32(L)) != 0 {
		I = s
		aa = K
		J = J + 2
		goto S
	}
	N = s
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 10
	e = N
	goto b
C:
	p = c + 1
	ak = *(*int32)(unsafe.Add(a, uint32(b)+8))
	z = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if z < 0 {
		goto X
	}
	A = z >> 5
Y:
	if base.B2i32(A <= p)|base.B2i32(uint32(A) <= uint32(p)) != 0 {
		F = p
		goto i
	}
	B = p
	X = z
	C = c<<1 + 2
Z:
	al = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if X&2 != 0 {
		goto aa
	}
	Y = al
ab:
	am = int32(*(*uint16)(unsafe.Add(a, uint32(Y+C))))
	if 9 < uint32((am-48)&65535) {
		F = B
		goto i
	}
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = Z
	q = B + Z
	an = *(*int32)(unsafe.Add(a, uint32(b)+8))
	D = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if D < 0 {
		goto ac
	}
	E = D >> 5
ad:
	if base.B2i32(q < E)&base.B2i32(uint32(q) < uint32(E)) != 0 {
		B = q
		X = D
		C = C + 2
		goto Z
	}
	F = q
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 1
	e = F
	goto b
X:
	A = ak
	goto Y
aa:
	Y = b + 6
	goto ab
ac:
	E = an
	goto ad
Q:
	H = ao
	goto R
T:
	ab = b + 6
	goto U
V:
	L = ar
	goto W
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	e = O
	goto b
O:
	ac = b + 6
	goto P
K:
	P = b + 6
	goto L
ae:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 9
	e = c + 3
	goto b
M:
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(P+t<<1))))
	if aw == 46 {
		goto ae
	}
	goto N
c:
	return
}
func Fn24410(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var v, aB, Q, f, w, b, n, aC, aD, aE, aF, x, aG, y, R, aH int32
	var S, T, U, aI, V, W, X, aJ, Y, Z, aa, aK, g, ab, z, ac int32
	var aL, ad, ae, aM, af, ag, ah, aN, A, ai, aj, ak, al, aO, aP, aQ int32
	var B, C, D, o, p, aR, aS, h, E, am, F, c, q, an, G, H int32
	var I, i, ao, aT, aU, j, J, ap, K, d, r, aq, L, N, O, k int32
	var ar, aV, aW, as int32
	var s, l, t, at, au, av, aw, ax, aX, e, u, ay, az, aA, P, aY int64
	v = 0
	aB = *(*int32)(unsafe.Add(a, uint32(l2)))
	if v < aB {
		goto e
	}
	Q = l0 + 7212
	f = v
	w = v
j:
	b = f & 65535
	if b != 384 {
		goto k
	}
	Z = 8192
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	g = Z
	ab = aa
	z = Z
	ac = aK
l:
	aL = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = 4
	ae = int32(uint32(g)>>(uint(ad)%32)) & 4094
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(aL+ae))))
	af = *(*int32)(unsafe.Add(a, uint32(ac+aM<<(uint(ad)%32)+g&31<<2)))
	if af != 192 {
		goto m
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	aN = *(*int32)(unsafe.Add(a, uint32(ah)))
	A = g
	ai = ah
	aj = ag
	ak = z
	al = aN + ae
n:
	aO = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	aQ = *(*int32)(unsafe.Add(a, uint32(aO+aP<<4+A&31<<2)))
	B = A
	C = aQ
	D = aj
	o = ak
g:
	p = l0 + 24 + w<<4
	aR = Fn24412(m, l0, D, B, C, l2)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR != 0 {
		goto o
	}
	aw = 4311744768
	*(*int64)(unsafe.Add(a, uint32(p))) = aw
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aw
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ax
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = ax
b:
	if o&65535 != 0 {
		goto h
	}
	P = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if base.B2i32(P != 4311744768)&base.B2i32(P&-4294967296 == 4294967296) != 0 {
		goto h
	}
	aY = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	Fn24413(m, l0, 511, P, aY, l2)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 6442450944
h:
	as = 1
	f = o + as
	w = w + as
	goto j
e:
	return
k:
	if b == 8256 {
		goto p
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if uint32(b) <= 55295 {
		g = b
		ab = y
		z = f
		ac = R
		goto l
	}
	aH = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(b) < 56320 {
		goto q
	}
	S = 0
r:
	T = 4
	U = int32(uint32(b)>>(uint(T)%32)) & 4094
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(aH+S+U))))
	V = *(*int32)(unsafe.Add(a, uint32(R+aI<<(uint(T)%32)+b&31<<2)))
	if V != 192 {
		goto s
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	aJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if uint32(f&65535) < 56320 {
		goto t
	}
	Y = 0
u:
	A = b
	ai = X
	aj = W
	ak = f
	al = aJ + Y + U
	goto n
p:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[102])))
	if -1 <= n {
		goto v
	}
w:
	aD = Fn27102(m, l0+7192, n+1, l2)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[102])))
	x = aF
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[102]))) = x + 1
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(aG+x<<3))) = 511
	goto e
v:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[104])))
	if n < aC {
		x = n
		goto x
	}
	goto w
a:
	return
q:
	S = 640
	goto r
s:
	B = b
	C = V
	D = l1
	o = f
	goto g
t:
	Y = 640
	goto u
m:
	B = g
	C = af
	D = l1
	o = z
	goto g
c:
	if e&-4294967296 == 4294967296 {
		goto b
	}
	if e == 0 {
		goto b
	}
	if 0 < j {
		goto b
	}
	u = e & -49153
	J = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[105])))
	if J == 0 {
		goto y
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[106])))
	K = base.I32_div_s(J, int32(2))
	ay = *(*int64)(unsafe.Add(a, uint32(ap+K<<3)))
	if u == ay {
		k = K
		goto f
	}
	d = K
	r = 0
	aq = J
	az = ay
z:
	if uint64(u) < uint64(az) {
		goto A
	}
	if d == r {
		goto B
	}
	L = d
	N = aq
C:
	O = base.I32_div_s(L+N, int32(2))
	aA = *(*int64)(unsafe.Add(a, uint32(ap+O<<3)))
	if u != aA {
		d = O
		r = L
		aq = N
		az = aA
		goto z
	}
	k = O
f:
	if 0 <= k {
		goto b
	}
	ar = k
D:
	Fn27101(m, Q, u, ar^-1, l2)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto b
i:
	Fn27101(m, Q, t, ao^-1, l2)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l2)))
	aX = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	e = aX
	j = aU
	goto c
d:
	if 0 <= i {
		e = l
		j = h
		goto c
	}
	ao = i
	goto i
E:
	i = -2 - c
	goto d
o:
	s = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(p))) = s
	l = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = l
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	if s&-4294967296 == 4294967296 {
		e = l
		j = h
		goto c
	}
	if s == 0 {
		e = l
		j = h
		goto c
	}
	if 0 < h {
		e = l
		j = h
		goto c
	}
	t = s & -49153
	E = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[105])))
	if E == 0 {
		goto F
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[106])))
	F = base.I32_div_s(E, int32(2))
	at = *(*int64)(unsafe.Add(a, uint32(am+F<<3)))
	if t == at {
		i = F
		goto d
	}
	c = F
	q = 0
	an = E
	au = at
G:
	if uint64(t) < uint64(au) {
		goto H
	}
	if c == q {
		goto E
	}
	G = c
	H = an
I:
	I = base.I32_div_s(G+H, int32(2))
	av = *(*int64)(unsafe.Add(a, uint32(am+I<<3)))
	if t != av {
		c = I
		q = G
		an = H
		au = av
		goto G
	}
	i = I
	goto d
F:
	ao = -1
	goto i
H:
	if c == q {
		i = c ^ -1
		goto d
	}
	G = q
	H = c
	goto I
y:
	ar = -1
	goto D
B:
	k = -2 - d
	goto f
A:
	if d == r {
		k = d ^ -1
		goto f
	}
	L = r
	N = d
	goto C
}
func Fn25076(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, aS, aT, aU, q, B, i, b, aV, aW, ak, al, d, r, aX, aY int32
	var aZ, a0, a1, a2, a3, K, C, a4, T, a5, s, a6, a7, am, t, a8 int32
	var a9, u, ba, bb, bc, bd, be, bf, L, bg, l, an, ao, bh, bi, bj int32
	var bk, ap, aq, ar, as, at, bl, D, U, N, au, O, bm, bn, av, V int32
	var W, aw, ax, j, c, bo, bp, ay, az, e, v, bq, br, bs, bt, bu int32
	var bv, bw, P, E, bx, X, by, w, bz, bA, aA, x, bB, bC, y, bD int32
	var bE, bF, bG, bH, bI, Q, bJ, n, aB, aC, bK, bL, bM, bN, aD, aE int32
	var aF, aG, aH, bO, F, Y, G, Z, bP, aa, ab, bQ, bR, aI, bS, bT int32
	var bU, R, bV, ac, o, bW, aJ, bX, aK, k, f, p, bY, bZ, z, b0 int32
	var b1, b2, b3, H, aL, b4, b5, b6, aM, ad, b7, aN, b8, ae, aO, af int32
	var ag, h, g, S, aP, b9, ca, ah, I, cb, cc, aQ, cd, J, ce, aR int32
	var cf, ai, aj int32
	A = 0
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	if A < aS {
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+3136))
	if aT == 0 {
		goto z
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	b = *(*int32)(unsafe.Add(a, _consts[107]))
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if uint32(i) < uint32(aV) {
		N = A
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aW+int32(uint32(i)>>8)))))
	if ak == 0 {
		N = A
		goto h
	}
	if int32(1)<<(uint(int32(uint32(i)>>5)&7)%32)&ak == 0 {
		N = A
		goto h
	}
	if i&64512 != 55296 {
		d = i
		goto i
	}
	if q == 1 {
		d = i
		goto i
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(B)+2)))
	if al&64512 != 56320 {
		d = i
		goto i
	}
	d = i<<10 + al - 56613888
i:
	if d&-1024 != 55296 {
		goto A
	}
	T = 1
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+22)))
	if uint32(T) < uint32(a5) {
		l = T
		goto e
	}
	s = T
B:
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+30)))
	if uint32(a6) <= uint32(s) {
		D = 0
		goto c
	}
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+26)))
	if uint32(a7) <= uint32(s) {
		l = s
		goto e
	}
	am = s & 6
	if 3 <= uint32(am) {
		goto C
	}
	U = int32(uint32(am) >> 1)
q:
	N = int32(uint32(U) >> 8)
h:
	*(*uint8)(unsafe.Add(a, uint32(l0)+3104)) = uint8(N)
	au = 1
	O = q - au
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(B+O<<(uint(au)%32)))))
	if bm&64512 != 56320 {
		V = O
		goto r
	}
	if q < 2 {
		V = O
		goto r
	}
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(B+q<<1-4))))
	if bn&64512 == 55296 {
		goto D
	}
	av = O
E:
	V = av
r:
	W = 0
	aw = V << 1
	ax = B + aw
	j = int32(*(*uint16)(unsafe.Add(a, uint32(ax))))
	c = *(*int32)(unsafe.Add(a, _consts[107]))
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if uint32(j) < uint32(bo) {
		G = W
		goto f
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(bp+int32(uint32(j)>>8)))))
	if ay == 0 {
		G = W
		goto f
	}
	if int32(1)<<(uint(int32(uint32(j)>>5)&7)%32)&ay == 0 {
		G = W
		goto f
	}
	if j&64512 != 55296 {
		e = j
		goto j
	}
	if aw+2 == q<<1 {
		e = j
		goto j
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(ax)+2)))
	if az&64512 != 56320 {
		e = j
		goto j
	}
	e = j<<10 + az - 56613888
j:
	if e&-1024 != 55296 {
		goto F
	}
	X = 1
	by = int32(*(*uint16)(unsafe.Add(a, uint32(c)+22)))
	if uint32(X) < uint32(by) {
		n = X
		goto g
	}
	w = X
G:
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(c)+30)))
	if uint32(bz) <= uint32(w) {
		F = 0
		goto d
	}
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(c)+26)))
	if uint32(bA) <= uint32(w) {
		n = w
		goto g
	}
	aA = w & 6
	if 3 <= uint32(aA) {
		goto H
	}
	Y = int32(uint32(aA) >> 1)
s:
	G = Y
f:
	*(*uint8)(unsafe.Add(a, uint32(l0)+3105)) = uint8(G)
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+1052))
	if Z != 0 {
		goto I
	}
J:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+3128))
	if ab == 0 {
		goto K
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn25072(m, ab, bT, aa, l1)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	R = ab
L:
	bV = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < bV {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = l0 + 24
	if ac == o {
		goto t
	}
	if ac == 0 {
		goto t
	}
	Fn25474(m, ac)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
t:
	aJ = Fn25069(m, R, l1)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if aJ != -1 {
		goto M
	}
	aR = 0
	cf = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aR < cf {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	ai = o
	aj = aR
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ai
b:
	return
z:
	aU = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+3104)) = uint8(aU)
	G = A
	goto f
c:
	U = D
	goto q
e:
	an = 0
	ao = l & 65535
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(b)+10)))
	if uint32(ao) <= uint32(bh) {
		D = an
		goto c
	}
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	if ao == bi|1 {
		D = an
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(b)+22)))
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(b)+26)))
	if uint32(l&65535) < uint32(ap) {
		goto N
	}
	aq = bk + (l - ap)
O:
	ar = bj + aq&65534
	as = int32(*(*uint16)(unsafe.Add(a, uint32(ar))))
	at = int32(uint32(as) >> 8)
	if as&128 == 0 {
		D = at
		goto c
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(ar-1))))
	D = bl<<8 | at
	goto c
A:
	r = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aX = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if uint32(d) <= 65535 {
		goto P
	}
	if uint32(d) <= 1114111 {
		goto Q
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	K = a3 - 1
k:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(aX+K<<1))))
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+22)))
	if uint32(C) < uint32(a4) {
		l = C
		goto e
	}
	if uint32(C) < 64512 {
		s = C
		goto B
	}
	U = int32(uint32(C)>>1) & 255 * 257
	goto q
P:
	aY = *(*int32)(unsafe.Add(a, uint32(r)))
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(aY+int32(uint32(d)>>5)&134217726))))
	K = aZ + d&63
	goto k
Q:
	a0 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if !(a0 <= d) {
		a2 = Fn26383(m, r, d)
		a = m.M
		K = a2
		goto k
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	K = a1 - 2
	goto k
C:
	t = *(*int32)(unsafe.Add(a, uint32(b)+32))
	a8 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	u = d + int32(uint32(s)>>3) - a9
	if uint32(u) <= 65535 {
		goto R
	}
	if uint32(u) <= 1114111 {
		goto S
	}
	bf = *(*int32)(unsafe.Add(a, uint32(t)+12))
	L = bf - 1
l:
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(a8+L<<1))))
	l = bg
	goto e
R:
	ba = *(*int32)(unsafe.Add(a, uint32(t)))
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(ba+int32(uint32(u)>>5)&134217726))))
	L = bb + u&63
	goto l
S:
	bc = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if !(bc <= u) {
		be = Fn26383(m, t, u)
		a = m.M
		L = be
		goto l
	}
	bd = *(*int32)(unsafe.Add(a, uint32(t)+12))
	L = bd - 2
	goto l
N:
	aq = l
	goto O
D:
	av = q - 2
	goto E
d:
	Y = F
	goto s
g:
	aB = 0
	aC = n & 65535
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(c)+10)))
	if uint32(aC) <= uint32(bK) {
		F = aB
		goto d
	}
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(c)+12)))
	if aC == bL|1 {
		F = aB
		goto d
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(c)+22)))
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(c)+26)))
	if uint32(n&65535) < uint32(aD) {
		goto T
	}
	aE = bN + (n - aD)
U:
	aF = bM + aE&65534
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(aF))))
	aH = int32(uint32(aG) >> 8)
	if aG&128 == 0 {
		F = aH
		goto d
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(aF-1))))
	F = bO<<8 | aH
	goto d
F:
	v = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bq = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if uint32(e) <= 65535 {
		goto V
	}
	if uint32(e) <= 1114111 {
		goto W
	}
	bw = *(*int32)(unsafe.Add(a, uint32(v)+12))
	P = bw - 1
m:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(bq+P<<1))))
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(c)+22)))
	if uint32(E) < uint32(bx) {
		n = E
		goto g
	}
	if uint32(E) < 64512 {
		w = E
		goto G
	}
	Y = int32(uint32(E)>>1) & 255 * 257
	goto s
V:
	br = *(*int32)(unsafe.Add(a, uint32(v)))
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(br+int32(uint32(e)>>5)&134217726))))
	P = bs + e&63
	goto m
W:
	bt = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if !(bt <= e) {
		bv = Fn26383(m, v, e)
		a = m.M
		P = bv
		goto m
	}
	bu = *(*int32)(unsafe.Add(a, uint32(v)+12))
	P = bu - 2
	goto m
H:
	x = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bB = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	y = e + int32(uint32(w)>>3) - bC
	if uint32(y) <= 65535 {
		goto X
	}
	if uint32(y) <= 1114111 {
		goto Y
	}
	bI = *(*int32)(unsafe.Add(a, uint32(x)+12))
	Q = bI - 1
n:
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(bB+Q<<1))))
	n = bJ
	goto g
X:
	bD = *(*int32)(unsafe.Add(a, uint32(x)))
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(bD+int32(uint32(y)>>5)&134217726))))
	Q = bE + y&63
	goto n
Y:
	bF = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if !(bF <= y) {
		bH = Fn26383(m, x, y)
		a = m.M
		Q = bH
		goto n
	}
	bG = *(*int32)(unsafe.Add(a, uint32(x)+12))
	Q = bG - 2
	goto n
T:
	aE = n
	goto U
I:
	if l0+1056 != Z {
		goto Z
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(l0)+1052)) = 0
	goto J
Z:
	Fn25474(m, Z)
	a = m.M
	bP = m.ExcPending
	if bP == 0 {
		goto aa
	}
a:
	return
K:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+3112))
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aI = Fn25067(m, bQ, bR, aa, l1)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+3128)) = aI
	R = aI
	goto L
M:
	aK = aJ
	k = 0
	f = o
	p = 256
ab:
	bY = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < bY {
		goto ac
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+3140))
	z = bZ & aK
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3148)))
	if b0 != 0 {
		goto ad
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+3136))
	if b3 < 3 {
		H = z
		goto o
	}
	if z == 0 {
		aL = 65535
		goto ae
	}
	H = z
o:
	if H == 0 {
		h = k
		g = f
		S = p
		goto v
	}
	aL = H
ae:
	b4 = Fn24264(m, R)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < b6 {
		af = f
		ag = p
		goto w
	}
	if uint32(p) <= uint32(k) {
		goto af
	}
	ae = f
	aO = p
ag:
	*(*int32)(unsafe.Add(a, uint32(ae+k<<2))) = aL
	af = ae
	ag = aO
w:
	h = k + 1
	g = af
	S = ag
v:
	aP = Fn25069(m, R, l1)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if aP != -1 {
		aK = aP
		k = h
		f = g
		p = S
		goto ab
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < ca {
		goto ah
	}
	if uint32(h) < uint32(S) {
		goto ai
	}
	ah = h << 2
	I = Fn25472(m, ah+4)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if I != 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	J = g
p:
	if J == o {
		goto b
	}
	Fn25474(m, J)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto b
ac:
	J = f
	goto p
ad:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+3144))
	if uint32(b1) <= uint32(z) {
		H = z
		goto o
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+3136))
	if b2 <= 2 {
		h = k
		g = f
		S = p
		goto v
	}
	H = z & -65536
	goto o
af:
	aM = k + (aa + 1) - b4
	ad = Fn25472(m, aM<<2)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if ad != 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	af = f
	ag = p
	goto w
x:
	ae = ad
	aO = aM
	goto ag
ak:
	aN = k << 2
	if aN != 0 {
		goto al
	}
am:
	if f == o {
		goto x
	}
	Fn25474(m, f)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto x
al:
	base.MemoryCopy(m, ad, f, aN)
	goto am
ah:
	J = g
	goto p
ai:
	*(*int32)(unsafe.Add(a, uint32(g+h<<2))) = 0
	ai = g
	aj = h
	goto u
aj:
	if ah != 0 {
		goto an
	}
ao:
	if g != o {
		goto ap
	}
y:
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(I+h<<2))) = aQ
	cd = *(*int32)(unsafe.Add(a, uint32(l1)))
	if cd <= aQ {
		ai = I
		aj = h
		goto u
	}
	J = I
	goto p
an:
	base.MemoryCopy(m, I, g, ah)
	goto ao
ap:
	Fn25474(m, g)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto y
	goto y
}
func Fn25185(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ag, bc, b, bd, h, c, be, bf, ah, ai, q, bg, aj, ak, i, z int32
	var al, A, bh, bi, bj, e, j, bk, am, an, B, bl, C, D, bm, E int32
	var ao, d, ap, aq, ar, g, F, bn, bo, bp, as, at, bq, au, av, k int32
	var br, G, f, aw, ax, H, bs, bt, bu, I, ay, J, bv, bw, bx, l int32
	var az, by, r, bz, bA, bB, bC, aA, aB, bD, aC, aD, bE, bF, bG, bH int32
	var bI, aE, aF, bJ, bK, aG, K, n, L, bL, bM, bN, N, bO, aH, bP int32
	var O, aI, P, aJ, aK, Q, R, S, s, bQ, t, T, aL, bR, U, bS int32
	var bT, bU, bV, aM, aN, bW, bX, bY, bZ, b0, V, W, b1, aO, X, aP int32
	var o, u, b2, aQ, aR, b3, aS, v, Y, aT, aU, aV, aW, Z, aX, aY int32
	var b4, w, aZ, b5, b6, b7, a0, b8, b9, ca, cb, cc, aa, ab, cd, a1 int32
	var ac, a2, p, x, ce, a3, a4, cf, a5, y, ad, a6, a7, a8, a9, ae int32
	var ba, cg, ch, ci, af, bb, cj, ck int32
	_, _, _, _ = bZ, cb, ch, cj
	ag = 0
	bc = m.G0
	b = bc - 96
	m.G0 = b
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	c = Fn27065(m, b+8, h<<1, l2)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < bf {
		goto b
	}
	ah = 1
	if h <= ah {
		goto m
	}
	ai = h
n:
	q = Fn25472(m, ai<<1)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if q != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
b:
	cj = Fn27067(m, c)
	a = m.M
	ck = m.ExcPending
	if ck == 0 {
		m.G0 = b + 96
		return
	}
a:
	return
p:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto b
m:
	ai = ah
	goto n
o:
	aj = 0
	ak = base.B2i32(h <= aj)
	if ak == aj {
		goto q
	}
r:
	av = l0 + 12
	k = ag
s:
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(av+k<<2))) = br
	if ak == 0 {
		goto t
	}
u:
	aD = k + 1
	if aD != 256 {
		k = aD
		goto s
	}
	Fn25474(m, q)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+1036)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < bG {
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn25474(m, bH)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aE == 0 {
		goto v
	}
	aF = Fn25472(m, aE<<2)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aF
	if aF == 0 {
		goto p
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 0 < bK {
		goto w
	}
x:
	O = 0
y:
	aI = av + O<<2
	P = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = aI + 4
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if P < aK-1 {
		goto z
	}
A:
	bb = O + 1
	if bb != 256 {
		O = bb
		goto y
	}
	goto b
q:
	i = ag
	z = q
B:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = 0
	if i < A {
		e = A
		goto f
	}
	bh = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if bh <= i {
		e = A
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, uint32(al)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(bi+i<<2)))
	e = bj
f:
	j = *(*int32)(unsafe.Add(a, uint32(e)+92))
	bk = *(*int32)(unsafe.Add(a, uint32(e)+28))
	am = int32(*(*int16)(unsafe.Add(a, uint32(e)+24)))
	if am < 0 {
		goto C
	}
	an = am >> 5
D:
	if j != an {
		goto E
	}
	at = 65535
F:
	bq = base.I32_extend16_s(at)
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(bq)
	au = i + 1
	if h != au {
		i = au
		z = z + 2
		goto B
	}
	goto r
C:
	an = bk
	goto D
E:
	B = e + 20
	bl = *(*int32)(unsafe.Add(a, uint32(B)+8))
	C = int32(*(*int16)(unsafe.Add(a, uint32(B)+4)))
	if C < 0 {
		goto G
	}
	D = C >> 5
H:
	if uint32(D) <= uint32(j) {
		g = 65535
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if C&2 != 0 {
		goto I
	}
	E = bm
J:
	ao = E + j<<1
	d = int32(*(*uint16)(unsafe.Add(a, uint32(ao))))
	if d&63488 != 55296 {
		g = d
		goto c
	}
	if d&1024 == 0 {
		goto K
	}
	if j <= 0 {
		g = d
		goto c
	}
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(ao-2))))
	if ar&64512 != 55296 {
		g = d
		goto c
	}
	g = d + ar<<10 - 56613888
c:
	F = g
L:
	bn = *(*int32)(unsafe.Add(a, uint32(e)+104))
	bo = Fn25190(m, bn, F)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo != 0 {
		goto M
	}
	as = F & 255
N:
	at = as
	goto F
G:
	D = bl
	goto H
I:
	E = e + 26
	goto J
K:
	ap = j + 1
	if ap == D {
		g = d
		goto c
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(E+ap<<1))))
	if aq&64512 != 56320 {
		g = d
		goto c
	}
	F = d<<10 + aq - 56613888
	goto L
M:
	as = -1
	goto N
t:
	G = q
	f = 0
O:
	aw = int32(*(*int16)(unsafe.Add(a, uint32(G))))
	if 0 <= aw {
		goto P
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = 0
	if f < J {
		l = J
		goto g
	}
	bv = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if bv <= f {
		l = J
		goto g
	}
	bw = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(bw+f<<2)))
	l = bx
g:
	az = *(*int32)(unsafe.Add(a, uint32(l)+8))
	by = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if az != 0 {
		goto Q
	}
	r = by
R:
	if r != 0 {
		goto S
	}
	aA = 1
T:
	if aA == 0 {
		goto h
	}
	aB = l
U:
	Fn27071(m, c, aB, l2)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
h:
	aC = f + 1
	if h != aC {
		G = G + 2
		f = aC
		goto O
	}
	goto u
P:
	if aw != k {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = 0
	if f < H {
		I = H
		goto i
	}
	bs = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	if bs <= f {
		I = H
		goto i
	}
	bt = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(bt+f<<2)))
	I = bu
i:
	aB = I
	goto U
Q:
	r = az
	goto R
S:
	bz = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+16))
	bB = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, r+4, k&255)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	aA = bB
	goto T
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	goto b
w:
	aG = 0
	K = aG
	n = aG
V:
	L = 0
	if n < L {
		N = L
		goto j
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bL <= n {
		N = L
		goto j
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(bM+n<<2)))
	N = bN
j:
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(bO+K))) = N
	aH = n + 1
	bP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aH < bP {
		K = K + 4
		n = aH
		goto V
	}
	goto x
z:
	Q = aK
	R = P
	S = P<<2 + 4
W:
	s = R + 1
	if Q <= s {
		af = Q
		goto k
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(bQ+R<<2)))
	T = S
	aL = s
X:
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	U = *(*int32)(unsafe.Add(a, uint32(bR+T)))
	bS = *(*int32)(unsafe.Add(a, uint32(t)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	bU = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, t, U)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if bU == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 65557
	*(*int64)(unsafe.Add(a, uint32(l1))) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 24309316
	bW = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(bW)
	bX = *(*int32)(unsafe.Add(a, uint32(t)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+16))
	bZ = m.T0[bY].(func(*base.Module, int32, int32, int32) int32)(m, t, b+32, 0)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	V = b + 32
	W = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aO = int32(*(*int16)(unsafe.Add(a, uint32(b)+36)))
	if aO < W {
		goto Z
	}
	X = aO >> 5
aa:
	aP = 15
	if X < aP {
		goto ab
	}
	o = aP
ac:
	u = l1 + 8
	b2 = *(*int32)(unsafe.Add(a, uint32(V)+16))
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(V)+4)))
	if aQ&2 != 0 {
		goto ad
	}
	aR = b2
ae:
	b3 = *(*int32)(unsafe.Add(a, uint32(V)+8))
	aS = base.I32_extend16_s(aQ)
	if aS < 0 {
		goto af
	}
	v = aS >> 5
ag:
	if W < v {
		goto ah
	}
	Y = v
ai:
	aT = aR + Y<<1
	if u == aT {
		goto d
	}
	aU = v - Y
	if o < aU {
		goto aj
	}
	aV = aU
ak:
	aW = 0
	if aW <= o {
		goto al
	}
	Z = aW
am:
	if Z <= 0 {
		goto d
	}
	aX = Z << 1
	if aX == 0 {
		goto d
	}
	base.MemoryCopy(m, u, aT, aX)
d:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	aY = 1
	b4 = 0
	*(*uint16)(unsafe.Add(a, uint32(u+o<<(uint(aY)%32)))) = uint16(b4)
	w = int32(*(*int16)(unsafe.Add(a, uint32(b)+36)))
	if w&aY != 0 {
		goto an
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if w < 0 {
		goto ao
	}
	a0 = w >> 5
ap:
	if a0 == 0 {
		goto l
	}
	b8 = w & 30
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(b8)
l:
	b9 = *(*int32)(unsafe.Add(a, uint32(U)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+16))
	cb = m.T0[ca].(func(*base.Module, int32, int32, int32) int32)(m, U, b+32, 0)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	aa = b + 32
	ab = 0
	cd = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a1 = int32(*(*int16)(unsafe.Add(a, uint32(b)+36)))
	if a1 < ab {
		goto aq
	}
	ac = a1 >> 5
ar:
	a2 = 15
	if ac < a2 {
		goto as
	}
	p = a2
at:
	x = l1 + 40
	ce = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(aa)+4)))
	if a3&2 != 0 {
		goto au
	}
	a4 = ce
av:
	cf = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	a5 = base.I32_extend16_s(a3)
	if a5 < 0 {
		goto aw
	}
	y = a5 >> 5
ax:
	if ab < y {
		goto ay
	}
	ad = y
az:
	a6 = a4 + ad<<1
	if x == a6 {
		goto e
	}
	a7 = y - ad
	if p < a7 {
		goto aA
	}
	a8 = a7
aB:
	a9 = 0
	if a9 <= p {
		goto aC
	}
	ae = a9
aD:
	if ae <= 0 {
		goto e
	}
	ba = ae << 1
	if ba == 0 {
		goto e
	}
	base.MemoryCopy(m, x, a6, ba)
e:
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	cg = 0
	*(*uint16)(unsafe.Add(a, uint32(x+p<<1))) = uint16(cg)
	ch = Fn26714(m, b+32)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto b
k:
	if s < af-1 {
		Q = af
		R = s
		S = S + 4
		goto W
	}
	goto A
Y:
	aM = aL + 1
	aN = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if aM < aN {
		T = T + 4
		aL = aM
		goto X
	}
	af = aN
	goto k
Z:
	X = b1
	goto aa
ab:
	o = X
	goto ac
ad:
	aR = b + 38
	goto ae
af:
	v = b3
	goto ag
ah:
	Y = W
	goto ai
aj:
	aV = o
	goto ak
al:
	Z = aV
	goto am
an:
	aZ = b + 32
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+4)))
	if b5&1 != 0 {
		goto aE
	}
aF:
	goto l
aE:
	b6 = 2
	*(*uint16)(unsafe.Add(a, uint32(aZ)+4)) = uint16(b6)
	goto aF
ao:
	a0 = b7
	goto ap
aq:
	ac = cd
	goto ar
as:
	p = ac
	goto at
au:
	a4 = b + 38
	goto av
aw:
	y = cf
	goto ax
ay:
	ad = ab
	goto az
aA:
	a8 = p
	goto aB
aC:
	ae = a8
	goto aD
}
func Fn25198(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var r, aA, b, aB, aC, aD, aE, aF, P, Q, aG, aH, aI, aJ, aK, i int32
	var aL, R, aM, aN, aO, aP, s, aQ, aR, aS, aT, aU, aV, aW, aX, aY int32
	var aZ, S, j, t, a0, T, U, u, d, e, V, a1, a2, v, w, a3 int32
	var x, W, c, X, Y, Z, f, o, a4, y, a5, a6, a7, a8, a9, aa int32
	var ab, ba, bb, bc, bd, ac, z, A, B, ad, be, bf, bg, g, bh, bi int32
	var bj, bk, C, D, ae, E, bl, af, ag, k, ah, ai, bm, aj, ak, bn int32
	var bo, bp, bq, al, am, p, br, bs, bt, bu, bv, an, h, bw, bx, by int32
	var bz, bA, bB, bC, bD, bE, ao, bF, bG, bH, bI, F, ap, bJ, l, G int32
	var H, aq, ar, bK, bL, bM, bN, as, I, at, au, bO, av, J, aw, K int32
	var n, q, bP, bQ, bR, bS, bT, bU, bV, bW, ax, ay, az, L, N, O int32
	_, _, _, _, _ = aY, a6, bz, bF, bH
	r = 0
	aA = m.G0
	b = aA - 128
	m.G0 = b
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+77)))
	if aB == r {
		goto f
	}
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+77)) = uint8(aH)
	aI = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+68)) = uint16(aI)
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 24309316
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+32))
	i = m.T0[aK].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if 0 < l2 {
		goto g
	}
	aT = 65535
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(aT)
	aU = 34
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(aU)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24309316
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	m.T0[aW].(func(*base.Module, int32, int32, int32, int32))(m, l1, i, i, b)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = Fn26714(m, b)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	S = 1
h:
	j = S + i
	t = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	T = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if T < t {
		goto i
	}
	U = T >> 5
j:
	if 0 < U {
		goto k
	}
	k = j
	ah = t
	ai = r
l:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aj = int32(*(*int16)(unsafe.Add(a, uint32(b)+68)))
	if aj < 0 {
		goto m
	}
	ak = aj >> 5
n:
	if 0 < ak {
		goto o
	}
	p = k
p:
	br = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	bs = *(*int32)(unsafe.Add(a, uint32(l1)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+20))
	m.T0[bt].(func(*base.Module, int32, int32, int32, int32))(m, l1, j, p, l2)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(bv)
	an = 24309316
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	h = p - j
	bw = *(*int32)(unsafe.Add(a, uint32(l1)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+16))
	m.T0[bx].(func(*base.Module, int32, int32, int32, int32))(m, l1, h+i, p+h, b)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = Fn26714(m, b)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(bB)
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	bC = *(*int32)(unsafe.Add(a, uint32(l1)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+16))
	m.T0[bD].(func(*base.Module, int32, int32, int32, int32))(m, l1, l2+h, l3+h, b)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if br == ah {
		goto q
	}
	ao = ai
r:
	bF = Fn26714(m, b)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = Fn26714(m, b - -64)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	F = h
	ap = ao
s:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+76)))
	if bJ != 0 {
		goto t
	}
u:
	m.G0 = b + 128
	return F
f:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+16))
	m.T0[aD].(func(*base.Module, int32, int32, int32, int32))(m, l1, l2, l3, l0+8)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	P = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if P < 0 {
		goto v
	}
	Q = P >> 5
w:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	F = Q
	ap = aG
	goto s
a:
	return 0
v:
	Q = aF
	goto w
g:
	R = 1
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+40))
	aO = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, l1, l2-R)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if uint32(aO) < 65536 {
		goto x
	}
	s = 2
y:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+20))
	m.T0[aR].(func(*base.Module, int32, int32, int32, int32))(m, l1, l2-s, l2, i)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	S = s
	goto h
x:
	s = R
	goto y
i:
	U = a0
	goto j
k:
	u = l0 + 8
	d = j
	e = t
	V = r
z:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	a2 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	v = int32(*(*int16)(unsafe.Add(a, uint32(u)+4)))
	if v < 0 {
		goto A
	}
	w = v >> 5
B:
	if uint32(w) <= uint32(e) {
		f = 65535
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if v&2 != 0 {
		goto C
	}
	x = a3
D:
	W = x + e<<1
	c = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	if c&63488 != 55296 {
		f = c
		goto b
	}
	if c&1024 == 0 {
		goto E
	}
	if e <= 0 {
		f = c
		goto b
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(W-2))))
	if Z&64512 != 55296 {
		f = c
		goto b
	}
	f = c + Z<<10 - 56613888
b:
	o = f
F:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	y = Fn25191(m, a4, o)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if y == 0 {
		goto G
	}
	a8 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+77)) = uint8(a8)
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aa = int32(*(*int16)(unsafe.Add(a, uint32(b)+68)))
	if aa < 0 {
		goto H
	}
	ab = aa >> 5
I:
	if ab <= 0 {
		g = d
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l1)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+16))
	m.T0[bb].(func(*base.Module, int32, int32, int32, int32))(m, l1, d, d, b - -64)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(b)+68)))
	z = base.I32_extend16_s(ac)
	if z < 0 {
		goto J
	}
	A = z >> 5
K:
	B = A + d
	if ac&1 != 0 {
		goto L
	}
	if A == 0 {
		g = B
		goto c
	}
	bg = z & 30
	*(*uint16)(unsafe.Add(a, uint32(b)+68)) = uint16(bg)
	g = B
c:
	bh = *(*int32)(unsafe.Add(a, uint32(y)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	bj = m.T0[bi].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, y, l1, g, g, l4)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	C = bj + g
M:
	if e == a1 {
		goto N
	}
	D = V
O:
	if uint32(o) < 65536 {
		goto P
	}
	ae = 2
Q:
	E = ae + e
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	af = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if af < 0 {
		goto R
	}
	ag = af >> 5
S:
	if E < ag {
		d = C
		e = E
		V = D
		goto z
	}
	k = C
	ah = E
	ai = D
	goto l
A:
	w = a2
	goto B
C:
	x = l0 + 14
	goto D
E:
	X = e + 1
	if X == w {
		f = c
		goto b
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(x+X<<1))))
	if Y&64512 != 56320 {
		f = c
		goto b
	}
	o = c<<10 + Y - 56613888
	goto F
G:
	a6 = Fn26725(m, b - -64, o)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	C = d
	goto M
H:
	ab = a9
	goto I
J:
	A = bd
	goto K
L:
	ad = b - -64
	be = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+4)))
	if be&1 != 0 {
		goto T
	}
U:
	g = B
	goto c
T:
	bf = 2
	*(*uint16)(unsafe.Add(a, uint32(ad)+4)) = uint16(bf)
	goto U
N:
	D = d - j
	goto O
P:
	ae = 1
	goto Q
R:
	ag = bl
	goto S
m:
	ak = bm
	goto n
o:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+16))
	m.T0[bo].(func(*base.Module, int32, int32, int32, int32))(m, l1, k, k, b - -64)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	al = int32(*(*int16)(unsafe.Add(a, uint32(b)+68)))
	if al < 0 {
		goto V
	}
	am = al >> 5
W:
	p = am + k
	goto p
V:
	am = bq
	goto W
q:
	ao = h
	goto r
t:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if l < 0 {
		goto X
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	av = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if av < 0 {
		goto Y
	}
	J = av >> 5
Z:
	if J < l {
		goto aa
	}
	O = l2 + ap
d:
	*(*int32)(unsafe.Add(a, uint32(l4))) = O
	goto u
X:
	if 0 < l2 {
		goto ab
	}
	at = l2
	au = l
ac:
	O = at + au
	goto d
ab:
	G = 0 - l
	H = l2
ad:
	aq = 1
	ar = G - aq
	bK = *(*int32)(unsafe.Add(a, uint32(l1)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+40))
	bM = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, l1, H-aq)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if uint32(bM) < 65536 {
		goto ae
	}
	as = -2
af:
	I = as + H
	if G == 1 {
		goto ag
	}
	if 0 < I {
		G = ar
		H = I
		goto ad
	}
ag:
	at = I
	au = 0 - ar
	goto ac
ae:
	as = -1
	goto af
Y:
	J = bO
	goto Z
aa:
	aw = l2 + F
	K = l - J
	if K <= 0 {
		L = aw
		N = K
		goto e
	}
	n = aw
	q = K
ah:
	bP = *(*int32)(unsafe.Add(a, uint32(l1)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+32))
	bR = m.T0[bQ].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR <= n {
		L = n
		N = q
		goto e
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l1)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+40))
	bV = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, l1, n)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if uint32(bV) < 65536 {
		goto ai
	}
	ax = 2
aj:
	ay = ax + n
	az = 1
	if az < q {
		n = ay
		q = q - az
		goto ah
	}
	L = ay
	N = 0
e:
	O = L + N
	goto d
ai:
	ax = 1
	goto aj
}
func Fn25284(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, b, O, q, P, r, k, Q, R, S, s, T, U, t, V, c int32
	var W, X, Y, Z, aa, u, v, ab, w, ac, x, ad, ae, af, l, ag int32
	var ah, d, j, ai, aj, y, ak, al, z, am, n, A, B, an, C, ao int32
	var e, ap, aq, D, E, F, ar, G, o, as, at, au, p, av, aw, ax int32
	var ay, az, aA, aB, aC, aD, H, aE, aF, aG, aH, I, f, aI, J, aJ int32
	var aK, aL, aM, aN, g, aO, aP, aQ, aR, aS, aT, aU, aV, K, aW, h int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, L, i int32
	var a6 int64
	_, _, _, _, _, _, _, _, _, _, _ = Z, ax, az, aB, aK, aM, aQ, aS, aZ, a1, a3
	N = m.G0
	b = N - 528
	m.G0 = b
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch O {
	case 0, 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	case 4:
		goto j
	case 5:
		goto k
	case 6:
		goto l
	case 7:
		goto m
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 528
	return i
d:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = L
	i = L
	goto b
c:
	i = 0
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto c
g:
	aU = Fn25263(m, b+16, l3)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	K = Fn26707(m, b+460, l1+4)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	h = Fn25472(m, 148)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if h != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
q:
	*(*int32)(unsafe.Add(a, uint32(l2))) = h
	a3 = Fn26714(m, K)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	Fn25264(m, aU)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto c
h:
	g = Fn25472(m, 148)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if g != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto d
k:
	x = Fn25472(m, 24)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if x == 0 {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	l = Fn27064(m, x, 15819, 0, af, l3)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < ah {
		goto e
	}
	d = 1
	j = 0
s:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if aj <= j {
		goto t
	}
	y = Fn25472(m, 84)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if y != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
e:
	aF = *(*int32)(unsafe.Add(a, uint32(l)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	m.T0[aG].(func(*base.Module, int32))(m, l)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto c
m:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = v
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	w = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, l0, b+4)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if w != 0 {
		i = w
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto c
l:
	c = Fn25472(m, 148)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if c != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto d
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	T = *(*int32)(unsafe.Add(a, uint32(s)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+12))
	t = m.T0[U].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if t != 0 {
		i = t
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto c
j:
	q = Fn25472(m, 84)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if q == 0 {
		goto o
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	k = Fn25360(m, q, l0, 0)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		R = 0
		*(*uint8)(unsafe.Add(a, uint32(k)+80)) = uint8(R)
		*(*int32)(unsafe.Add(a, uint32(k)+76)) = r
		*(*int32)(unsafe.Add(a, uint32(k))) = 23946696
		S = *(*int32)(unsafe.Add(a, uint32(r+4)+1040))
		*(*int32)(unsafe.Add(a, uint32(k)+72)) = S
		i = k
		goto b
	}
a:
	return 0
v:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	Y = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(Y)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 24309316
	Z = Fn26707(m, c+68, l1+4)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+140)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = X
	u = 0
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = u
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	i = u
	goto b
t:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = I
	f = Fn25472(m, 148)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if f != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto d
u:
	al = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+464)) = uint16(al)
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = 24309316
	z = 0
	am = int32(*(*uint16)(unsafe.Add(a, _consts[108])))
	if am != 0 {
		goto x
	}
	C = z
y:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 23945322
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a6
	Fn26754(m, b+460, b+8)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	e = b + 396
	ap = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(ap)
	*(*int32)(unsafe.Add(a, uint32(e))) = 24309316
	if uint32(d) <= 65535 {
		goto z
	}
	if 1114111 < uint32(d) {
		goto A
	}
	aq = int32(uint32(d)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(aq)
	D = d&1023 | -9216
	E = 8
	F = 66
B:
	*(*uint16)(unsafe.Add(a, uint32(e+E))) = uint16(D)
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(F)
A:
	Fn26694(m, b+16, b+460, e)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	o = 0
	if j < o {
		p = o
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if as <= j {
		p = o
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(G)+12))
	au = *(*int32)(unsafe.Add(a, uint32(at+j<<2)))
	p = au
f:
	av = Fn25269(m, y, b+16, p, 0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = Fn26714(m, b+16)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = Fn26714(m, e)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = Fn26714(m, b+460)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Fn27072(m, l, av, l3)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	H = 1
	aE = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aE <= 0 {
		d = d + H
		j = j + H
		goto s
	}
	goto e
x:
	n = 23945324
	A = z
C:
	B = A + 1
	an = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if an != 0 {
		n = n + 2
		A = B
		goto C
	}
	C = B
	goto y
z:
	D = d
	E = 6
	F = 34
	goto B
w:
	J = 4
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	aK = Fn26707(m, f+J, l0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = Fn26707(m, f+68, l1+J)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f)+140)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(f)+136)) = aJ
	*(*int32)(unsafe.Add(a, uint32(f)+132)) = l
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	i = I
	goto b
r:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	aQ = Fn26707(m, g+4, l0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = Fn26707(m, g+68, l1+4)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+144)) = 2
	*(*int32)(unsafe.Add(a, uint32(g)+140)) = aP
	*(*int64)(unsafe.Add(a, uint32(g)+132)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	goto c
p:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = Fn26707(m, h+4, l0)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = Fn26707(m, h+68, K)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+144)) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+140)) = base.B2i32(aY == 1)
	*(*int64)(unsafe.Add(a, uint32(h)+132)) = 0
	goto q
}
func Fn25392(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ay, b, az, aA, h, c, aB, w, x, P, y, Q, aC, aD, R, aE int32
	var S, T, aF, aG, z, aH, aI, aJ, A, aK, aL, aM, B, aN, aO, aP int32
	var aQ, C, aR, aS, aT, aU, i, aV, aW, aX, U, aY, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6, a7, a8, a9, ba, bb, j, k, V, l, bc, W, n int32
	var bd, X, D, Y, o, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo int32
	var bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, Z, bB, p, q int32
	var aa, r, bC, ab, s, bD, ac, E, ad, t, bE, bF, bG, e, bH, bI int32
	var F, bJ, ae, u, af, ag, bK, G, v, H, ah, ai, aj, d, bL, ak int32
	var al, bM, f, bN, I, J, am, an, K, ao, L, ap, aq, ar, as, at int32
	var g, au, bO, bP, bQ, N, bR, bS, bT, O, bU, av, bV, aw, ax, bW int32
	var bX, bY, bZ, b0, b1, b2, b3 int32
	_, _, _, _, _ = aF, aL, bF, bR, b0
	ay = m.G0
	b = ay - 96
	m.G0 = b
	if l2 != 0 {
		goto l
	}
m:
	aA = m.G0
	h = aA - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	c = Fn24782(m, l0, h+12)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	m.G0 = h + 16
	if c == 0 {
		goto d
	}
	w = 23950016
	x = c
n:
	P = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	if y == 0 {
		goto o
	}
	Q = 2
	if P == y {
		w = w + Q
		x = x + Q
		goto n
	}
o:
	if y-P == 0 {
		goto d
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if aC&1 != 0 {
		goto p
	}
q:
	R = 0
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if S < R {
		goto r
	}
	T = S >> 5
s:
	aF = Fn26711(m, l1, R, T, c, 0, -1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if l2 == 0 {
		goto b
	}
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+94)) = uint8(z)
	*(*uint16)(unsafe.Add(a, uint32(b)+92)) = uint16(z)
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	aH = *(*int32)(unsafe.Add(a, _consts[109]))
	if aH == 2 {
		goto e
	}
	aI = Fn26563(m, 25708084)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto e
	}
	A = Fn25472(m, 24)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if A != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 7
u:
	*(*int32)(unsafe.Add(a, _consts[110])) = A
	B = Fn25472(m, 24)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if B == 0 {
		goto v
	}
	aO = Fn27066(m, B, 0, 16976, b+88)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[111])) = aO
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aQ <= 0 {
		goto w
	}
x:
	C = *(*int32)(unsafe.Add(a, _consts[110]))
	if C != 0 {
		goto y
	}
	i = B
z:
	if i != 0 {
		goto A
	}
B:
	U = 0
	*(*int32)(unsafe.Add(a, _consts[111])) = U
	*(*int32)(unsafe.Add(a, _consts[110])) = U
w:
	Fn24990(m, 19, 17420)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, _consts[112])) = aZ
	Fn26564(m, 25708084)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a1 <= 0 {
		goto f
	}
b:
	m.G0 = b + 96
	return
l:
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(az)
	goto m
a:
	return
d:
	Fn26696(m, l1)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto b
p:
	aD = 2
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(aD)
	goto q
r:
	T = aE
	goto s
f:
	Fn26561(m, 25708052)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[110]))
	a6 = Fn27080(m, a5, c)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if 0 <= a6 {
		goto g
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[111]))
	a9 = Fn27080(m, a8, c)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, _consts[113]))
	Fn27846(m, bb)
	a = m.M
	if 0 <= a9 {
		goto h
	}
	j = c
	k = b + 92
	V = 4
C:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if uint32(l) <= 127 {
		goto D
	}
E:
	W = 0
F:
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(W)
	n = int32(*(*uint16)(unsafe.Add(a, uint32(j+2))))
	if uint32(n) <= 127 {
		goto G
	}
H:
	X = 0
I:
	*(*uint8)(unsafe.Add(a, uint32(k+1))) = uint8(X)
	D = 2
	Y = V - D
	if D < Y {
		j = j + 4
		k = k + D
		V = Y
		goto C
	}
	o = Fn24775(m, 2, b+92, 0, b+88)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(o)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+16))
	bh = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, o, b+88)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bk = *(*int32)(unsafe.Add(a, uint32(o)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	m.T0[bl].(func(*base.Module, int32))(m, o)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	Fn26561(m, 25708052)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	if bh != 1 {
		goto i
	}
	if 0 < bj {
		goto i
	}
	bo = *(*int32)(unsafe.Add(a, _consts[110]))
	bp = Fn27080(m, bo, c)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if 0 <= bp {
		goto g
	}
	br = *(*int32)(unsafe.Add(a, _consts[110]))
	Fn27071(m, br, c, b+20)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
g:
	bt = *(*int32)(unsafe.Add(a, _consts[113]))
	Fn27846(m, bt)
	a = m.M
	bu = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(bu)
	goto b
e:
	a2 = *(*int32)(unsafe.Add(a, _consts[112]))
	if 0 < a2 {
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if 0 < a3 {
		goto b
	}
	goto f
t:
	aL = Fn27066(m, A, 0, 16976, b+88)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto u
v:
	*(*int32)(unsafe.Add(a, _consts[111])) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 7
	goto x
y:
	aR = *(*int32)(unsafe.Add(a, uint32(C)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	m.T0[aS].(func(*base.Module, int32))(m, C)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, _consts[111]))
	i = aU
	goto z
A:
	aV = *(*int32)(unsafe.Add(a, uint32(i)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	m.T0[aW].(func(*base.Module, int32))(m, i)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto B
h:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Z
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+92)))
	if bB == Z {
		goto J
	}
K:
	t = Fn26872(m, 0, 23950024, b+88)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	bF = Fn26859(m, t, 23950034, t, b+88)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	e = Fn26861(m, t, b+92, b+84, b+88)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if 0 < bI {
		goto j
	}
	F = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ae = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if ae < F {
		goto L
	}
	u = ae >> 5
M:
	af = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if ag&1 != 0 {
		g = 255
		goto c
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	G = base.I32_extend16_s(ag)
	if G < 0 {
		goto N
	}
	v = G >> 5
O:
	if F < v {
		goto P
	}
	H = v
Q:
	ah = v - H
	if u < ah {
		goto R
	}
	ai = ah
S:
	aj = 0
	if aj <= u {
		goto T
	}
	d = aj
U:
	if e == 0 {
		goto V
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ak = 0
	al = e + ak
	if af < ak {
		goto W
	}
	f = af
X:
	bN = base.B2i32(d < f)
	I = base.B2i32(f < d) - bN
	if d < f {
		goto Y
	}
	J = f
Z:
	if J <= 0 {
		g = I
		goto c
	}
	if G&2 != 0 {
		goto aa
	}
	am = bL
ab:
	an = H<<1 + am
	if an == al {
		g = I
		goto c
	}
	K = an
	ao = J + 1
	L = al
ac:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if ap == aq {
		goto ad
	}
	g = int32(uint32(ap-aq)>>15) | 1
c:
	au = base.I32_extend8_s(g)
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	if au == 0 {
		goto af
	}
	bP = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(bP)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 24309316
	bQ = m.G0
	N = bQ - 16
	m.G0 = N
	bR = Fn24786(m, l0, b+20, N+15, b+88)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	m.G0 = N + 16
	bT = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if 0 < bT {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	O = b + 20
	bU = *(*int32)(unsafe.Add(a, uint32(b)+84))
	av = 0
	bV = *(*int32)(unsafe.Add(a, uint32(O)+8))
	aw = int32(*(*int16)(unsafe.Add(a, uint32(O)+4)))
	if aw < av {
		goto ag
	}
	ax = aw >> 5
ah:
	bW = *(*int32)(unsafe.Add(a, uint32(b+16)))
	bX = Fn26728(m, O, av, ax, bW, 0, bU)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bY
	if bX != 0 {
		goto k
	}
	bZ = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(bZ)
k:
	b0 = Fn26714(m, b+20)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
j:
	Fn26834(m, t)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto b
i:
	bv = *(*int32)(unsafe.Add(a, _consts[111]))
	bw = Fn27080(m, bv, c)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if bw < 0 {
		goto ai
	}
aj:
	bA = *(*int32)(unsafe.Add(a, _consts[113]))
	Fn27846(m, bA)
	a = m.M
	goto h
D:
	bc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(l)>>3)&8188)+uint32(_consts[114])))
	if int32(uint32(bc)>>(uint(l)%32))&1 != 0 {
		W = l
		goto F
	}
	goto E
G:
	bd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(n)>>3)&8188)+uint32(_consts[114])))
	if int32(uint32(bd)>>(uint(n)%32))&1 != 0 {
		X = n
		goto I
	}
	goto H
ai:
	by = *(*int32)(unsafe.Add(a, _consts[111]))
	Fn27071(m, by, c, b+20)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto aj
J:
	p = c
	q = b + 92
	aa = 4
ak:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if uint32(r) <= 127 {
		goto al
	}
am:
	ab = 0
an:
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(ab)
	s = int32(*(*uint16)(unsafe.Add(a, uint32(p+2))))
	if uint32(s) <= 127 {
		goto ao
	}
ap:
	ac = 0
aq:
	*(*uint8)(unsafe.Add(a, uint32(q+1))) = uint8(ac)
	E = 2
	ad = aa - E
	if E < ad {
		p = p + 4
		q = q + E
		aa = ad
		goto ak
	}
	goto K
al:
	bC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(r)>>3)&8188)+uint32(_consts[114])))
	if int32(uint32(bC)>>(uint(r)%32))&1 != 0 {
		ab = r
		goto an
	}
	goto am
ao:
	bD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(s)>>3)&8188)+uint32(_consts[114])))
	if int32(uint32(bD)>>(uint(s)%32))&1 != 0 {
		ac = s
		goto aq
	}
	goto ap
L:
	u = bJ
	goto M
N:
	v = bK
	goto O
P:
	H = F
	goto Q
R:
	ai = u
	goto S
T:
	d = ai
	goto U
V:
	au = base.I32_extend8_s(base.B2i32(d != 0))
	goto ae
W:
	bM = Fn26959(m, e+0)
	a = m.M
	f = bM
	goto X
Y:
	J = d
	goto Z
aa:
	am = l0 + 6
	goto ab
ad:
	ar = 2
	as = 1
	at = ao - as
	if as < at {
		K = K + ar
		ao = at
		L = L + ar
		goto ac
	}
	g = I
	goto c
af:
	bO = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(bO)
	goto j
ag:
	ax = bV
	goto ah
}
func Fn26097(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var W, t, X, Y, Z, e, g, u, aa, ab, ac, f, v, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, c, b, d, am, an, ao, ap, w, aq, ar int32
	var x, as, y, at, au, av, z, aw, ax, A, ay, B, az, aA, aB, C int32
	var aC, aD, D, aE, E, aF, aG, aH, F, aI, aJ, G, aK, H, aL, I int32
	var aM, aN, j, J, aO, aP, K, L, k, aQ, N, l, O, P, n, h int32
	var Q, o, p, aR, aS, aT, R, S, q, i, T, U, r, aU, V, s int32
	var aV, aW, aX int32
	if uint32(l0) <= 55295 {
		goto e
	}
	if uint32(l0) <= 65535 {
		goto f
	}
	if 1114111 < uint32(l0) {
		e = 3596
		goto c
	}
	if 919551 < uint32(l0) {
		e = 13540
		goto c
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[115]))))
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&126+Y<<1)+uint32(_consts[116]))))
	e = l0&31 + Z<<2
c:
	g = int32(*(*uint16)(unsafe.Add(a, uint32(e<<1)+uint32(_consts[116]))))
	if g&8 == 0 {
		goto g
	}
	f = int32(uint32(g)>>3) & 8190
	v = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[117]))))
	if v < 0 {
		goto h
	}
	if l0 == 305 {
		goto b
	}
	if l0 != 105 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[ak].(func(*base.Module, int32, int32))(m, aj, 73)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	return
b:
	return
e:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[116]))))
	e = l0&31 + W<<2
	goto c
f:
	if uint32(l0) < 56320 {
		goto i
	}
	t = 0
j:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454+t)+uint32(_consts[116]))))
	e = l0&31 + X<<2
	goto c
i:
	t = 640
	goto j
g:
	if g&3 == 0 {
		goto b
	}
	u = base.I32_extend16_s(g) >> 7
	if u == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[ab].(func(*base.Module, int32, int32))(m, aa, l0+u)
	a = m.M
	ac = m.ExcPending
	if ac == 0 {
		return
	}
a:
	return
d:
	c = f + 24077218
	b = v & 65535
	d = b & 256
	if b&1 != 0 {
		goto k
	}
l:
	if b&2 != 0 {
		goto m
	}
n:
	if b&4 != 0 {
		goto o
	}
p:
	if b&8 != 0 {
		goto q
	}
r:
	if b&16 != 0 {
		goto s
	}
t:
	if b&64 != 0 {
		goto u
	}
	N = 0
	l = 0
v:
	if b&128 != 0 {
		goto w
	}
	q = N
x:
	if l == 0 {
		goto b
	}
	i = 0
y:
	T = 1
	U = i + T
	r = int32(*(*uint16)(unsafe.Add(a, uint32(q+i<<(uint(T)%32)))))
	if r&64512 != 55296 {
		goto z
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(q+U<<1))))
	V = aU + r<<10 - 56613888
	s = i + 2
A:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[aW].(func(*base.Module, int32, int32))(m, aV, V)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if s < l {
		i = s
		goto y
	}
	goto b
h:
	if l0 != 304 {
		goto B
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.T0[ah].(func(*base.Module, int32, int32, int32))(m, ag, 24075568, 2)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	return
B:
	if l0 != 73 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[ae].(func(*base.Module, int32, int32))(m, ad, 105)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	return
k:
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d == 0 {
		goto C
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(f)+uint32(_consts[118]))))
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(f)+uint32(_consts[119]))))
	w = ao<<16 | ap
D:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[aq].(func(*base.Module, int32, int32))(m, am, w)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto l
C:
	an = int32(*(*uint16)(unsafe.Add(a, uint32(f)+uint32(_consts[118]))))
	w = an
	goto D
m:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b&1)+uint32(_consts[120]))))
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d != 0 {
		goto E
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(c+x<<1))))
	z = av
F:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[aw].(func(*base.Module, int32, int32))(m, as, z)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto n
E:
	y = c + x<<2
	at = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	au = int32(*(*uint16)(unsafe.Add(a, uint32(y)+2)))
	z = at<<16 | au
	goto F
o:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b&3)+uint32(_consts[120]))))
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d != 0 {
		goto G
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(c+A<<1))))
	C = aB
H:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[aC].(func(*base.Module, int32, int32))(m, ay, C)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto p
G:
	B = c + A<<2
	az = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(B)+2)))
	C = az<<16 | aA
	goto H
q:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b&7)+uint32(_consts[120]))))
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d != 0 {
		goto I
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(c+D<<1))))
	F = aH
J:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[aI].(func(*base.Module, int32, int32))(m, aE, F)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto r
I:
	E = c + D<<2
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(E)+2)))
	F = aF<<16 | aG
	goto J
s:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b&15)+uint32(_consts[120]))))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = 0
	if d == H {
		goto K
	}
	I = c + G<<2
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(I)+2)))
	j = aM<<16 | aN
L:
	if b&1024 != 0 {
		goto M
	}
	J = j
N:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[aO].(func(*base.Module, int32, int32))(m, aK, J+l0)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto t
K:
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(c+G<<1))))
	j = aL
	goto L
M:
	J = H - j
	goto N
u:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b&63)+uint32(_consts[120]))))
	L = 2
	if d != 0 {
		goto O
	}
	k = c + K<<1
P:
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	N = k + 2
	l = aQ & 15
	goto v
O:
	k = c + K<<(uint(L)%32) + L
	goto P
w:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b&127)+uint32(_consts[120]))))
	P = 2
	if d != 0 {
		goto Q
	}
	n = c + O<<1
R:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	Q = 15
	o = n + h&Q<<1 + 2
	p = int32(uint32(h)>>4) & Q
	if p != 0 {
		goto S
	}
	R = o
T:
	S = 30
	q = R + int32(uint32(h)>>7)&S + int32(uint32(h)>>11)&S
	goto x
Q:
	n = c + O<<(uint(P)%32) + P
	goto R
S:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.T0[aS].(func(*base.Module, int32, int32, int32))(m, aR, o, p)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	R = o + p<<1
	goto T
z:
	V = r
	s = U
	goto A
}
func Fn26971(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, ad, l, n, o, h, b, ae, I, J, af, ag, K, ah, B, L int32
	var ai, aj, ak, al, w, am, N, C, p, an, O, P, ao, ap, x, Q int32
	var R, aq, ar, i, g, q, r, s, t, u, S, v, T, y, U, e int32
	var as, V, D, E, at, W, F, G, X, z, j, f, k, au, A, Y int32
	var Z, av, aa, ab, ac, aw, ax, H, ay, c int32
	d = 0
	ad = m.G0
	l = ad - 16
	m.G0 = l
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	if n < d {
		goto c
	}
	if l2 <= n {
		goto c
	}
	o = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = n + o
	h = 4
	b = m.T0[l0].(func(*base.Module, int32, int32) int32)(m, n, l3)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	switch b - 117 {
	case 0:
		i = d
		g = d
		q = h
		r = h
		s = d
		t = o
		u = h
		goto e
	case 1, 2:
		goto i
	case 3:
		goto l
	default:
	}
	if b != 85 {
		goto i
	}
	I = 8
	i = d
	g = d
	q = I
	r = I
	s = d
	t = o
	u = h
e:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 <= S {
		j = b
		f = i
		k = g
		goto d
	}
	v = i
	T = S
	y = g
	U = g
m:
	e = m.T0[l0].(func(*base.Module, int32, int32) int32)(m, T, l3)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	if s != 0 {
		goto n
	}
	V = e - 48
	if uint32(V&65535) <= 9 {
		E = V
		goto j
	}
	if uint32((e-65)&65535) <= 5 {
		goto o
	}
	if 5 < uint32((e-97)&65535) {
		j = e
		f = v
		k = y
		goto d
	}
	D = e - 87
p:
	if D < 0 {
		j = e
		f = v
		k = y
		goto d
	}
	E = D
j:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = 1
	F = at + W
	*(*int32)(unsafe.Add(a, uint32(l1))) = F
	G = int32(int64(E) | int64(v<<(uint(u)%32)))
	X = U + W
	z = base.I32_extend8_s(X)
	if l2 <= F {
		j = e
		f = G
		k = z
		goto d
	}
	if z < r {
		v = G
		T = F
		y = z
		U = X
		goto m
	}
	j = e
	f = G
	k = z
d:
	if k < q {
		goto c
	}
	if t == 0 {
		goto q
	}
r:
	if 1114111 < uint32(f) {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 <= A {
		c = f
		goto a
	}
	if f&2096128 != 55296 {
		c = f
		goto a
	}
	Y = A + 1
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = Y
	Z = m.T0[l0].(func(*base.Module, int32, int32) int32)(m, A, l3)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	if Z == 92 {
		goto s
	}
	H = Z
t:
	if H&-1024 != 56320 {
		c = f
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ay
	c = f<<10 + H - 56613888
a:
	m.G0 = l + 16
	return c
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	c = -1
	goto a
k:
	i = d
	g = d
	q = 1
	r = 2
	s = d
	t = o
	u = h
	goto e
i:
	if b&65528 == 48 {
		goto u
	}
	if b == 97 {
		goto v
	}
	if uint32(b) < 97 {
		goto f
	}
	switch b - 98 {
	case 0:
		w = 24330228
		goto g
	default:
	case 3:
		goto w
	}
	if uint32(b) < 101 {
		goto x
	}
	switch b - 102 {
	case 0:
		w = 24330236
		goto g
	default:
	case 8:
		goto y
	}
	if uint32(b) < 110 {
		goto f
	}
	if b == 114 {
		goto z
	}
	if uint32(b) < 114 {
		goto f
	}
	switch b - 116 {
	case 0:
		w = 24330248
		goto g
	default:
	case 2:
		goto A
	}
f:
	if b&64512 != 55296 {
		goto B
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 <= Q {
		goto C
	}
	R = m.T0[l0].(func(*base.Module, int32, int32) int32)(m, Q, l3)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	if R&64512 != 56320 {
		c = b
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ar + 1
	c = b<<10 + R - 56613888
	goto a
l:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 <= J {
		goto k
	}
	af = m.T0[l0].(func(*base.Module, int32, int32) int32)(m, J, l3)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	if af != 123 {
		goto k
	}
	K = 1
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah + K
	i = d
	g = d
	q = K
	r = 8
	s = d
	t = 0
	u = h
	goto e
b:
	return 0
u:
	B = 1
	L = 3
	i = b - 48
	g = B
	q = B
	r = L
	s = B
	t = o
	u = L
	goto e
v:
	ai = int32(*(*uint16)(unsafe.Add(a, _consts[121])))
	c = ai
	goto a
x:
	N = 99
	if b != N {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 <= C {
		c = N
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = C + 1
	p = m.T0[l0].(func(*base.Module, int32, int32) int32)(m, C, l3)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	if p&64512 != 55296 {
		x = p
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 <= O {
		x = p
		goto h
	}
	P = m.T0[l0].(func(*base.Module, int32, int32) int32)(m, O, l3)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	if P&64512 != 56320 {
		x = p
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ap + 1
	x = p<<10 + P - 56613888
h:
	c = x & 31
	goto a
g:
	am = int32(*(*uint16)(unsafe.Add(a, uint32(w)+2)))
	c = am
	goto a
w:
	aj = int32(*(*uint16)(unsafe.Add(a, _consts[122])))
	c = aj
	goto a
A:
	w = 24330252
	goto g
y:
	al = int32(*(*uint16)(unsafe.Add(a, _consts[123])))
	c = al
	goto a
z:
	ak = int32(*(*uint16)(unsafe.Add(a, _consts[124])))
	c = ak
	goto a
B:
	c = b
	goto a
C:
	c = b
	goto a
n:
	if e&65528 != 48 {
		j = e
		f = v
		k = y
		goto d
	}
	D = e - 48
	goto p
o:
	E = e - 55
	goto j
q:
	if j != 125 {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = au + 1
	goto r
s:
	if l2 <= Y {
		c = f
		goto a
	}
	aa = 12
	ab = A + aa
	if ab < l2 {
		goto D
	}
	ac = l2
E:
	aw = Fn26971(m, l0, l+aa, ac, l3)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	H = aw
	goto t
D:
	ac = ab
	goto E
}
func Fn27427(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bR, b, bi, bS, c, bT, bj, bk, T, be, U, bU, bf, V, bl, bg int32
	var bV, bW, bm, bX, bY, bn, bZ, bo, bp, b0, b1, b2, b3, b4, b5, b6 int32
	var b7, b8, b9, ca, cb, cc, cd, ce, cf, bq, bh, W, br, bs, bt, cg int32
	var ch, bu, ci, cj, bv, ck, cl, cm, cn, bw, co, cp, cq, cr, cs, ct int32
	var cu, o, cv, X, Y, Z, cw, aa, d, cx, ab, cy, ac, q, cz, ad int32
	var r, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO int32
	var cP, cQ, cR, cS, cT, ae, af, ag, cU, ah, s, e, cV, ai, cW, aj int32
	var t, cX, ak, u, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9 int32
	var da, db, dc, dd, de, df, dg, dh, al, am, an, di, ao, v, f, dj int32
	var ap, dk, aq, w, dl, ar, x, dm, dn, do, dp, dq, dr, ds, dt, du int32
	var dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, as, at, au, dG, av int32
	var y, g, dH, aw, dI, ax, z, dJ, ay, A, dK, dL, dM, dN, dO, dP int32
	var dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, az, aA int32
	var aB, d4, aC, B, h, d5, aD, d6, aE, C, d7, aF, D, d8, d9, ea int32
	var eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq int32
	var er, aG, aH, aI, es, aJ, E, i, et, aK, eu, aL, F, ev, aM, G int32
	var ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL int32
	var eM, eN, eO, eP, aN, aO, aP, eQ, aQ, H, j, eR, aR, eS, aS, I int32
	var eT, aT, J, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6 int32
	var e7, e8, e9, fa, fb, fc, fd, aU, aV, aW, fe, aX, K, k, ff, aY int32
	var fg, aZ, L, fh, a0, N, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr int32
	var fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, a1, a2, a3, fC, a4, O int32
	var l, fD, a5, fE, a6, P, fF, a7, Q, fG, fH, fI, fJ, fK, fL, fM int32
	var fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, a8, p, a9 int32
	var f0, ba, R, n, f1, bb, f2, bc, f3, bd, S, f4, f5, f6, f7, f8 int32
	var f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj int32
	var gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA int64
	var gB, gC, gD, bx, by, gE, gF, bz, bA, gG, gH, bB, bC, gI, gJ, bD int64
	var bE, gK, gL, bF, bG, gM, gN, bH, bI, gO, gP, bJ, bK, gQ, gR, bL int64
	var bM, gS, gT, bN, bO, gU, gV, bP, bQ int64
	bR = m.G0
	b = bR - 704
	m.G0 = b
	bi = b + 320
	bS = m.G0
	c = bS - 176
	m.G0 = c
	bT = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bT
	bj = 4
	gk = *(*int64)(unsafe.Add(a, uint32(l2+bj)))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = gk
	bk = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bk
	T = c
	be = bk
	U = bj
	for {
		if U&3 != 0 {
			bn = be
		} else {
			bU = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(U)>>2))+uint32(_consts[125]))))
			bf = 24
			V = base.I32_rotl(be, bf)
			bl = 8
			bg = 255
			bV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(bl)%32))&bg)+uint32(_consts[126]))))
			bW = int32(*(*uint8)(unsafe.Add(a, uint32(V&bg)+uint32(_consts[126]))))
			bm = 16
			bX = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(bm)%32))&bg)+uint32(_consts[126]))))
			bY = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(bf)%32)))+uint32(_consts[126]))))
			bn = bU ^ (bV<<(uint(bl)%32) | bW | bX<<(uint(bm)%32) | bY<<(uint(bf)%32))
		}
		bZ = *(*int32)(unsafe.Add(a, uint32(T)))
		bo = bn ^ bZ
		*(*int32)(unsafe.Add(a, uint32(T+16))) = bo
		bp = U + 1
		if bp != 44 {
			T = T + 4
			be = bo
			U = bp
			continue
		}
		break
		break
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = b0
	gl = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(b+324))) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(b+332))) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(b+340))) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(b+348))) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(b+356))) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(b+364))) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(b+372))) = gs
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(b+380))) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(bi - -64))) = b2
	gt = *(*int64)(unsafe.Add(a, uint32(c)+68))
	*(*int64)(unsafe.Add(a, uint32(b+388))) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(c)+76))
	*(*int64)(unsafe.Add(a, uint32(b+396))) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(c)+84))
	*(*int64)(unsafe.Add(a, uint32(b+404))) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(c)+92))
	*(*int64)(unsafe.Add(a, uint32(b+412))) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(c)+100))
	*(*int64)(unsafe.Add(a, uint32(b+420))) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(c)+108))
	*(*int64)(unsafe.Add(a, uint32(b+428))) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(c)+116))
	*(*int64)(unsafe.Add(a, uint32(b+436))) = gz
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(b+444))) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(b+448))) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+132))
	*(*int32)(unsafe.Add(a, uint32(b+452))) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+136))
	*(*int32)(unsafe.Add(a, uint32(b+456))) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(b+460))) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+144))
	*(*int32)(unsafe.Add(a, uint32(b+464))) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+148))
	*(*int32)(unsafe.Add(a, uint32(b+468))) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int32)(unsafe.Add(a, uint32(b+472))) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(c)+156))
	*(*int32)(unsafe.Add(a, uint32(b+476))) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(c)+160))
	*(*int32)(unsafe.Add(a, uint32(b+480))) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(c)+164))
	*(*int32)(unsafe.Add(a, uint32(b+484))) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(c)+168))
	*(*int32)(unsafe.Add(a, uint32(b+488))) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(c)+172))
	*(*int32)(unsafe.Add(a, uint32(b+492))) = cf
	m.G0 = c + 176
	bq = b + 528
	base.MemoryCopy(m, bq, b+320, int32(176))
	bh = 0
	for {
		W = bq + bh
		br = W + 28
		bs = 16
		bt = W + bs
		cg = *(*int32)(unsafe.Add(a, uint32(bt)))
		ch = Fn27409(m, cg)
		a = m.M
		bu = W + 20
		ci = *(*int32)(unsafe.Add(a, uint32(bu)))
		cj = Fn27409(m, ci)
		a = m.M
		bv = W + 24
		ck = *(*int32)(unsafe.Add(a, uint32(bv)))
		cl = Fn27409(m, ck)
		a = m.M
		cm = *(*int32)(unsafe.Add(a, uint32(br)))
		cn = Fn27409(m, cm)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(br))) = cn
		*(*int32)(unsafe.Add(a, uint32(bv))) = cl
		*(*int32)(unsafe.Add(a, uint32(bu))) = cj
		*(*int32)(unsafe.Add(a, uint32(bt))) = ch
		bw = bh + bs
		if bw != 144 {
			bh = bw
			continue
		}
		break
		break
	}
	co = *(*int32)(unsafe.Add(a, uint32(b)+692))
	cp = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = co ^ cp
	cq = *(*int32)(unsafe.Add(a, uint32(b)+688))
	cr = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = cq ^ cr
	cs = *(*int32)(unsafe.Add(a, uint32(b)+700))
	ct = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = cs ^ ct
	cu = *(*int32)(unsafe.Add(a, uint32(b)+696))
	o = 8
	cv = *(*int32)(unsafe.Add(a, uint32(l1+o)))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = cu ^ cv
	gA = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gD
	X = b + 496
	Y = b + 304
	Z = b + 288
	cw = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	d = 255
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(o)%32))&d)+uint32(_consts[127]))))
	ab = *(*int32)(unsafe.Add(a, uint32(Y)))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(ab&d)+uint32(_consts[127]))))
	ac = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	q = 16
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(q)%32))&d)+uint32(_consts[127]))))
	ad = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	r = 24
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(r)%32)))+uint32(_consts[127]))))
	cB = Fn27409(m, cx<<(uint(o)%32)|cy|cz<<(uint(q)%32)|cA<<(uint(r)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X))) = cw ^ cB
	cC = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(ad&d)+uint32(_consts[127]))))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(o)%32))&d)+uint32(_consts[127]))))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(q)%32))&d)+uint32(_consts[127]))))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(r)%32)))+uint32(_consts[127]))))
	cH = Fn27409(m, cD|cE<<(uint(o)%32)|cF<<(uint(q)%32)|cG<<(uint(r)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = cC ^ cH
	cI = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(ac&d)+uint32(_consts[127]))))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(o)%32))&d)+uint32(_consts[127]))))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(q)%32))&d)+uint32(_consts[127]))))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(r)%32)))+uint32(_consts[127]))))
	cN = Fn27409(m, cJ|cK<<(uint(o)%32)|cL<<(uint(q)%32)|cM<<(uint(r)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = cI ^ cN
	cO = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(aa&d)+uint32(_consts[127]))))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(o)%32))&d)+uint32(_consts[127]))))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(q)%32))&d)+uint32(_consts[127]))))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(r)%32)))+uint32(_consts[127]))))
	cT = Fn27409(m, cP|cQ<<(uint(o)%32)|cR<<(uint(q)%32)|cS<<(uint(r)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = cO ^ cT
	bx = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bx
	gE = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gF
	ae = b + 496
	af = b + 272
	ag = b + 256
	cU = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(af)+12))
	s = 8
	e = 255
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(s)%32))&e)+uint32(_consts[127]))))
	ai = *(*int32)(unsafe.Add(a, uint32(af)))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(ai&e)+uint32(_consts[127]))))
	aj = *(*int32)(unsafe.Add(a, uint32(af)+8))
	t = 16
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(t)%32))&e)+uint32(_consts[127]))))
	ak = *(*int32)(unsafe.Add(a, uint32(af)+4))
	u = 24
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(u)%32)))+uint32(_consts[127]))))
	cZ = Fn27409(m, cV<<(uint(s)%32)|cW|cX<<(uint(t)%32)|cY<<(uint(u)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae))) = cU ^ cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(ak&e)+uint32(_consts[127]))))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(s)%32))&e)+uint32(_consts[127]))))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(t)%32))&e)+uint32(_consts[127]))))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(u)%32)))+uint32(_consts[127]))))
	c5 = Fn27409(m, c1|c2<<(uint(s)%32)|c3<<(uint(t)%32)|c4<<(uint(u)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = c0 ^ c5
	c6 = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(aj&e)+uint32(_consts[127]))))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(s)%32))&e)+uint32(_consts[127]))))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(t)%32))&e)+uint32(_consts[127]))))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(u)%32)))+uint32(_consts[127]))))
	db = Fn27409(m, c7|c8<<(uint(s)%32)|c9<<(uint(t)%32)|da<<(uint(u)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = c6 ^ db
	dc = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(ah&e)+uint32(_consts[127]))))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(s)%32))&e)+uint32(_consts[127]))))
	df = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(t)%32))&e)+uint32(_consts[127]))))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(u)%32)))+uint32(_consts[127]))))
	dh = Fn27409(m, dd|de<<(uint(s)%32)|df<<(uint(t)%32)|dg<<(uint(u)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = dc ^ dh
	bz = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bz
	gG = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gH
	al = b + 496
	am = b + 240
	an = b + 224
	di = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(am)+12))
	v = 8
	f = 255
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ao)>>(uint(v)%32))&f)+uint32(_consts[127]))))
	ap = *(*int32)(unsafe.Add(a, uint32(am)))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(ap&f)+uint32(_consts[127]))))
	aq = *(*int32)(unsafe.Add(a, uint32(am)+8))
	w = 16
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aq)>>(uint(w)%32))&f)+uint32(_consts[127]))))
	ar = *(*int32)(unsafe.Add(a, uint32(am)+4))
	x = 24
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ar)>>(uint(x)%32)))+uint32(_consts[127]))))
	dn = Fn27409(m, dj<<(uint(v)%32)|dk|dl<<(uint(w)%32)|dm<<(uint(x)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al))) = di ^ dn
	do = *(*int32)(unsafe.Add(a, uint32(an)+4))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(ar&f)+uint32(_consts[127]))))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ap)>>(uint(v)%32))&f)+uint32(_consts[127]))))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ao)>>(uint(w)%32))&f)+uint32(_consts[127]))))
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aq)>>(uint(x)%32)))+uint32(_consts[127]))))
	dt = Fn27409(m, dp|dq<<(uint(v)%32)|dr<<(uint(w)%32)|ds<<(uint(x)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = do ^ dt
	du = *(*int32)(unsafe.Add(a, uint32(an)+8))
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(aq&f)+uint32(_consts[127]))))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ar)>>(uint(v)%32))&f)+uint32(_consts[127]))))
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ap)>>(uint(w)%32))&f)+uint32(_consts[127]))))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ao)>>(uint(x)%32)))+uint32(_consts[127]))))
	dz = Fn27409(m, dv|dw<<(uint(v)%32)|dx<<(uint(w)%32)|dy<<(uint(x)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = du ^ dz
	dA = *(*int32)(unsafe.Add(a, uint32(an)+12))
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(ao&f)+uint32(_consts[127]))))
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aq)>>(uint(v)%32))&f)+uint32(_consts[127]))))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ar)>>(uint(w)%32))&f)+uint32(_consts[127]))))
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ap)>>(uint(x)%32)))+uint32(_consts[127]))))
	dF = Fn27409(m, dB|dC<<(uint(v)%32)|dD<<(uint(w)%32)|dE<<(uint(x)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = dA ^ dF
	bB = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bB
	gI = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gJ
	as = b + 496
	at = b + 208
	au = b + 192
	dG = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(at)+12))
	y = 8
	g = 255
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(av)>>(uint(y)%32))&g)+uint32(_consts[127]))))
	aw = *(*int32)(unsafe.Add(a, uint32(at)))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(aw&g)+uint32(_consts[127]))))
	ax = *(*int32)(unsafe.Add(a, uint32(at)+8))
	z = 16
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ax)>>(uint(z)%32))&g)+uint32(_consts[127]))))
	ay = *(*int32)(unsafe.Add(a, uint32(at)+4))
	A = 24
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ay)>>(uint(A)%32)))+uint32(_consts[127]))))
	dL = Fn27409(m, dH<<(uint(y)%32)|dI|dJ<<(uint(z)%32)|dK<<(uint(A)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as))) = dG ^ dL
	dM = *(*int32)(unsafe.Add(a, uint32(au)+4))
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(ay&g)+uint32(_consts[127]))))
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aw)>>(uint(y)%32))&g)+uint32(_consts[127]))))
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(av)>>(uint(z)%32))&g)+uint32(_consts[127]))))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ax)>>(uint(A)%32)))+uint32(_consts[127]))))
	dR = Fn27409(m, dN|dO<<(uint(y)%32)|dP<<(uint(z)%32)|dQ<<(uint(A)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = dM ^ dR
	dS = *(*int32)(unsafe.Add(a, uint32(au)+8))
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(ax&g)+uint32(_consts[127]))))
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ay)>>(uint(y)%32))&g)+uint32(_consts[127]))))
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aw)>>(uint(z)%32))&g)+uint32(_consts[127]))))
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(av)>>(uint(A)%32)))+uint32(_consts[127]))))
	dX = Fn27409(m, dT|dU<<(uint(y)%32)|dV<<(uint(z)%32)|dW<<(uint(A)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = dS ^ dX
	dY = *(*int32)(unsafe.Add(a, uint32(au)+12))
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(av&g)+uint32(_consts[127]))))
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ax)>>(uint(y)%32))&g)+uint32(_consts[127]))))
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ay)>>(uint(z)%32))&g)+uint32(_consts[127]))))
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aw)>>(uint(A)%32)))+uint32(_consts[127]))))
	d3 = Fn27409(m, dZ|d0<<(uint(y)%32)|d1<<(uint(z)%32)|d2<<(uint(A)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = dY ^ d3
	bD = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bD
	gK = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gL
	az = b + 496
	aA = b + 176
	aB = b + 160
	d4 = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	B = 8
	h = 255
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aC)>>(uint(B)%32))&h)+uint32(_consts[127]))))
	aD = *(*int32)(unsafe.Add(a, uint32(aA)))
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(aD&h)+uint32(_consts[127]))))
	aE = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	C = 16
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aE)>>(uint(C)%32))&h)+uint32(_consts[127]))))
	aF = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	D = 24
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aF)>>(uint(D)%32)))+uint32(_consts[127]))))
	d9 = Fn27409(m, d5<<(uint(B)%32)|d6|d7<<(uint(C)%32)|d8<<(uint(D)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az))) = d4 ^ d9
	ea = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(aF&h)+uint32(_consts[127]))))
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aD)>>(uint(B)%32))&h)+uint32(_consts[127]))))
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aC)>>(uint(C)%32))&h)+uint32(_consts[127]))))
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aE)>>(uint(D)%32)))+uint32(_consts[127]))))
	ef = Fn27409(m, eb|ec<<(uint(B)%32)|ed<<(uint(C)%32)|ee<<(uint(D)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = ea ^ ef
	eg = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(aE&h)+uint32(_consts[127]))))
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aF)>>(uint(B)%32))&h)+uint32(_consts[127]))))
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aD)>>(uint(C)%32))&h)+uint32(_consts[127]))))
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aC)>>(uint(D)%32)))+uint32(_consts[127]))))
	el = Fn27409(m, eh|ei<<(uint(B)%32)|ej<<(uint(C)%32)|ek<<(uint(D)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = eg ^ el
	em = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	en = int32(*(*uint8)(unsafe.Add(a, uint32(aC&h)+uint32(_consts[127]))))
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aE)>>(uint(B)%32))&h)+uint32(_consts[127]))))
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aF)>>(uint(C)%32))&h)+uint32(_consts[127]))))
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aD)>>(uint(D)%32)))+uint32(_consts[127]))))
	er = Fn27409(m, en|eo<<(uint(B)%32)|ep<<(uint(C)%32)|eq<<(uint(D)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = em ^ er
	bF = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bF
	gM = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gN
	aG = b + 496
	aH = b + 144
	aI = b + 128
	es = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	E = 8
	i = 255
	et = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aJ)>>(uint(E)%32))&i)+uint32(_consts[127]))))
	aK = *(*int32)(unsafe.Add(a, uint32(aH)))
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(aK&i)+uint32(_consts[127]))))
	aL = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	F = 16
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aL)>>(uint(F)%32))&i)+uint32(_consts[127]))))
	aM = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	G = 24
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aM)>>(uint(G)%32)))+uint32(_consts[127]))))
	ex = Fn27409(m, et<<(uint(E)%32)|eu|ev<<(uint(F)%32)|ew<<(uint(G)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG))) = es ^ ex
	ey = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(aM&i)+uint32(_consts[127]))))
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aK)>>(uint(E)%32))&i)+uint32(_consts[127]))))
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aJ)>>(uint(F)%32))&i)+uint32(_consts[127]))))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aL)>>(uint(G)%32)))+uint32(_consts[127]))))
	eD = Fn27409(m, ez|eA<<(uint(E)%32)|eB<<(uint(F)%32)|eC<<(uint(G)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = ey ^ eD
	eE = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(aL&i)+uint32(_consts[127]))))
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aM)>>(uint(E)%32))&i)+uint32(_consts[127]))))
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aK)>>(uint(F)%32))&i)+uint32(_consts[127]))))
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aJ)>>(uint(G)%32)))+uint32(_consts[127]))))
	eJ = Fn27409(m, eF|eG<<(uint(E)%32)|eH<<(uint(F)%32)|eI<<(uint(G)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = eE ^ eJ
	eK = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(aJ&i)+uint32(_consts[127]))))
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aL)>>(uint(E)%32))&i)+uint32(_consts[127]))))
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aM)>>(uint(F)%32))&i)+uint32(_consts[127]))))
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aK)>>(uint(G)%32)))+uint32(_consts[127]))))
	eP = Fn27409(m, eL|eM<<(uint(E)%32)|eN<<(uint(F)%32)|eO<<(uint(G)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = eK ^ eP
	bH = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bH
	gO = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gP
	aN = b + 496
	aO = b + 112
	aP = b + 96
	eQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	H = 8
	j = 255
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aQ)>>(uint(H)%32))&j)+uint32(_consts[127]))))
	aR = *(*int32)(unsafe.Add(a, uint32(aO)))
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(aR&j)+uint32(_consts[127]))))
	aS = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	I = 16
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aS)>>(uint(I)%32))&j)+uint32(_consts[127]))))
	aT = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	J = 24
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aT)>>(uint(J)%32)))+uint32(_consts[127]))))
	eV = Fn27409(m, eR<<(uint(H)%32)|eS|eT<<(uint(I)%32)|eU<<(uint(J)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aN))) = eQ ^ eV
	eW = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(aT&j)+uint32(_consts[127]))))
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aR)>>(uint(H)%32))&j)+uint32(_consts[127]))))
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aQ)>>(uint(I)%32))&j)+uint32(_consts[127]))))
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aS)>>(uint(J)%32)))+uint32(_consts[127]))))
	e1 = Fn27409(m, eX|eY<<(uint(H)%32)|eZ<<(uint(I)%32)|e0<<(uint(J)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = eW ^ e1
	e2 = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(aS&j)+uint32(_consts[127]))))
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aT)>>(uint(H)%32))&j)+uint32(_consts[127]))))
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aR)>>(uint(I)%32))&j)+uint32(_consts[127]))))
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aQ)>>(uint(J)%32)))+uint32(_consts[127]))))
	e7 = Fn27409(m, e3|e4<<(uint(H)%32)|e5<<(uint(I)%32)|e6<<(uint(J)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = e2 ^ e7
	e8 = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(aQ&j)+uint32(_consts[127]))))
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aS)>>(uint(H)%32))&j)+uint32(_consts[127]))))
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aT)>>(uint(I)%32))&j)+uint32(_consts[127]))))
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aR)>>(uint(J)%32)))+uint32(_consts[127]))))
	fd = Fn27409(m, e9|fa<<(uint(H)%32)|fb<<(uint(I)%32)|fc<<(uint(J)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = e8 ^ fd
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bJ
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gR
	aU = b + 496
	aV = b + 80
	aW = b - -64
	fe = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	K = 8
	k = 255
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aX)>>(uint(K)%32))&k)+uint32(_consts[127]))))
	aY = *(*int32)(unsafe.Add(a, uint32(aV)))
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(aY&k)+uint32(_consts[127]))))
	aZ = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	L = 16
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aZ)>>(uint(L)%32))&k)+uint32(_consts[127]))))
	a0 = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	N = 24
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a0)>>(uint(N)%32)))+uint32(_consts[127]))))
	fj = Fn27409(m, ff<<(uint(K)%32)|fg|fh<<(uint(L)%32)|fi<<(uint(N)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aU))) = fe ^ fj
	fk = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(a0&k)+uint32(_consts[127]))))
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aY)>>(uint(K)%32))&k)+uint32(_consts[127]))))
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aX)>>(uint(L)%32))&k)+uint32(_consts[127]))))
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aZ)>>(uint(N)%32)))+uint32(_consts[127]))))
	fp = Fn27409(m, fl|fm<<(uint(K)%32)|fn<<(uint(L)%32)|fo<<(uint(N)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = fk ^ fp
	fq = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(aZ&k)+uint32(_consts[127]))))
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a0)>>(uint(K)%32))&k)+uint32(_consts[127]))))
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aY)>>(uint(L)%32))&k)+uint32(_consts[127]))))
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aX)>>(uint(N)%32)))+uint32(_consts[127]))))
	fv = Fn27409(m, fr|fs<<(uint(K)%32)|ft<<(uint(L)%32)|fu<<(uint(N)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = fq ^ fv
	fw = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(aX&k)+uint32(_consts[127]))))
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aZ)>>(uint(K)%32))&k)+uint32(_consts[127]))))
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a0)>>(uint(L)%32))&k)+uint32(_consts[127]))))
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aY)>>(uint(N)%32)))+uint32(_consts[127]))))
	fB = Fn27409(m, fx|fy<<(uint(K)%32)|fz<<(uint(L)%32)|fA<<(uint(N)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = fw ^ fB
	bL = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bL
	gS = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gT
	a1 = b + 496
	a2 = b + 48
	a3 = b + 32
	fC = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	O = 8
	l = 255
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a4)>>(uint(O)%32))&l)+uint32(_consts[127]))))
	a5 = *(*int32)(unsafe.Add(a, uint32(a2)))
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(a5&l)+uint32(_consts[127]))))
	a6 = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	P = 16
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a6)>>(uint(P)%32))&l)+uint32(_consts[127]))))
	a7 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	Q = 24
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a7)>>(uint(Q)%32)))+uint32(_consts[127]))))
	fH = Fn27409(m, fD<<(uint(O)%32)|fE|fF<<(uint(P)%32)|fG<<(uint(Q)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a1))) = fC ^ fH
	fI = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(a7&l)+uint32(_consts[127]))))
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a5)>>(uint(O)%32))&l)+uint32(_consts[127]))))
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a4)>>(uint(P)%32))&l)+uint32(_consts[127]))))
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a6)>>(uint(Q)%32)))+uint32(_consts[127]))))
	fN = Fn27409(m, fJ|fK<<(uint(O)%32)|fL<<(uint(P)%32)|fM<<(uint(Q)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = fI ^ fN
	fO = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(a6&l)+uint32(_consts[127]))))
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a7)>>(uint(O)%32))&l)+uint32(_consts[127]))))
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a5)>>(uint(P)%32))&l)+uint32(_consts[127]))))
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a4)>>(uint(Q)%32)))+uint32(_consts[127]))))
	fT = Fn27409(m, fP|fQ<<(uint(O)%32)|fR<<(uint(P)%32)|fS<<(uint(Q)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = fO ^ fT
	fU = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(a4&l)+uint32(_consts[127]))))
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a6)>>(uint(O)%32))&l)+uint32(_consts[127]))))
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a7)>>(uint(P)%32))&l)+uint32(_consts[127]))))
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a5)>>(uint(Q)%32)))+uint32(_consts[127]))))
	fZ = Fn27409(m, fV|fW<<(uint(O)%32)|fX<<(uint(P)%32)|fY<<(uint(Q)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = fU ^ fZ
	bN = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bN
	gU = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b))) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gV
	a8 = b + 496
	p = 16
	a9 = b + p
	f0 = *(*int32)(unsafe.Add(a, uint32(b)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	R = 8
	n = 255
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ba)>>(uint(R)%32))&n)+uint32(_consts[127]))))
	bb = *(*int32)(unsafe.Add(a, uint32(a9)))
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(bb&n)+uint32(_consts[127]))))
	bc = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bc)>>(uint(p)%32))&n)+uint32(_consts[127]))))
	bd = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	S = 24
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bd)>>(uint(S)%32)))+uint32(_consts[127]))))
	*(*int32)(unsafe.Add(a, uint32(a8))) = f0 ^ (f1<<(uint(R)%32) | f2 | f3<<(uint(p)%32) | f4<<(uint(S)%32))
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(bd&n)+uint32(_consts[127]))))
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bb)>>(uint(R)%32))&n)+uint32(_consts[127]))))
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ba)>>(uint(p)%32))&n)+uint32(_consts[127]))))
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bc)>>(uint(S)%32)))+uint32(_consts[127]))))
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = f5 ^ (f6 | f7<<(uint(R)%32) | f8<<(uint(p)%32) | f9<<(uint(S)%32))
	ga = *(*int32)(unsafe.Add(a, uint32(b)+8))
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(bc&n)+uint32(_consts[127]))))
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bd)>>(uint(R)%32))&n)+uint32(_consts[127]))))
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bb)>>(uint(p)%32))&n)+uint32(_consts[127]))))
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ba)>>(uint(S)%32)))+uint32(_consts[127]))))
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = ga ^ (gb | gc<<(uint(R)%32) | gd<<(uint(p)%32) | ge<<(uint(S)%32))
	gf = *(*int32)(unsafe.Add(a, uint32(b)+12))
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(ba&n)+uint32(_consts[127]))))
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bc)>>(uint(R)%32))&n)+uint32(_consts[127]))))
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bd)>>(uint(p)%32))&n)+uint32(_consts[127]))))
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bb)>>(uint(S)%32)))+uint32(_consts[127]))))
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = gf ^ (gg | gh<<(uint(R)%32) | gi<<(uint(p)%32) | gj<<(uint(S)%32))
	bP = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bQ
	*(*int64)(unsafe.Add(a, uint32(l0+8))) = bP
	*(*int64)(unsafe.Add(a, uint32(l0))) = bQ
	m.G0 = b + 704
	return
}
