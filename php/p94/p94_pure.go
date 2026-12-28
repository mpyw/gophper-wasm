//go:build !arm64 && !amd64

package p94

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p93"
	"unsafe"
)

func Fn219(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, N, b, O, P, Q, u, R, S, T, i, U, V, W, d, v int32
	var X, j, e, w, x, g, Y, Z, aa, ab, ac, ad, ae, af, ag, ah int32
	var ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax int32
	var ay, az, y, aA, aB, aC, aD, aE, z, aF, aG, aH, A, aI, aJ, aK int32
	var aL, aM, aN, c, k, B, l, aO, n, aP, aQ, C, aR, D, o, E int32
	var aS, p, aT, q, aU, aV, aW, F, r, s, G, f, H, I, J, aX int32
	var aY, K, aZ, a0, h, a1, L int32
	var a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf int64
	_, _ = aP, aU
	t = 0
	N = m.G0
	b = N - 352
	m.G0 = b
	O = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = b + 300
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = b + 296
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = b + 292
	if P == 8 {
		goto f
	}
	u = t
g:
	R = Fn9561(m, O, u, 8556645, b+272)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == -1 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+300))
	i = *(*int32)(unsafe.Add(a, uint32(T)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(i-8))))
	if U == 0 {
		goto h
	}
	d = *(*int32)(unsafe.Add(a, uint32(i-16)))
	v = *(*int32)(unsafe.Add(a, uint32(b)+292))
	X = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 0
	if v != 0 {
		goto i
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[1]))
	h = a0
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if a1&64 != 0 {
		goto j
	}
	L = 262
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = L
c:
	m.G0 = b + 352
	return
f:
	u = l0 + 16
	goto g
a:
	return
h:
	V = *(*int32)(unsafe.Add(a, uint32(i)+16))
	Fn146(m, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto c
i:
	j = X
	e = t
	w = 0
	x = v
l:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if w != 0 {
		goto m
	}
	if g == 37 {
		f = e
		H = 1
		goto n
	}
	if e == 0 {
		goto o
	}
	aS = *(*int32)(unsafe.Add(a, uint32(e)+12))
	p = aS + 1
	aT = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(p) < uint32(aT) {
		F = e
		r = p
		goto p
	}
	q = p
q:
	aU = Fn11736(m, b+344, q, 0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+344))
	F = aW
	r = q
p:
	*(*uint8)(unsafe.Add(a, uint32(F+r+15))) = uint8(g)
	s = r
e:
	G = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = s
	f = G
	H = 0
n:
	I = 1
	J = x - I
	if J != 0 {
		j = j + I
		e = f
		w = H
		x = J
		goto l
	}
	if f != 0 {
		goto r
	}
s:
	aZ = *(*int32)(unsafe.Add(a, _consts[1]))
	h = aZ
	goto d
m:
	switch g - 37 {
	case 0:
		goto t
	default:
	case 31:
		goto u
	case 33:
		goto v
	case 35:
		goto w
	case 36:
		goto x
	case 40:
		goto y
	case 45:
		goto z
	case 46:
		goto A
	case 52:
		goto B
	case 60:
		goto C
	case 63:
		goto D
	case 65:
		goto E
	case 67:
		goto F
	case 68:
		goto G
	case 72:
		goto H
	case 77:
		goto I
	case 78:
		goto J
	case 84:
		goto K
	}
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+306)) = uint8(aM)
	*(*uint8)(unsafe.Add(a, uint32(b)+305)) = uint8(g)
	aN = 37
	*(*uint8)(unsafe.Add(a, uint32(b)+304)) = uint8(aN)
	c = 2
b:
	k = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if k != 0 {
		goto L
	}
	n = c
M:
	aP = Fn11736(m, b+344, n, 0)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+344))
	aR = *(*int32)(unsafe.Add(a, uint32(C)+12))
	D = aR
	o = n
	E = C
N:
	if c == 0 {
		s = o
		goto e
	}
	base.MemoryCopy(m, D+E+16, b+304, c)
	s = o
	goto e
t:
	aK = Fn9109(m, b+304, 33, 9272220, 0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	c = aK
	goto b
z:
	aH = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if aH != 0 {
		goto O
	}
	A = 43
P:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = A
	aI = Fn9109(m, b+304, 33, 8989329, b+256)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	c = aI
	goto b
I:
	aE = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if aE != 0 {
		goto Q
	}
	z = 9355702
R:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = z
	aF = Fn9109(m, b+304, 33, 8580213, b+240)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	c = aF
	goto b
C:
	y = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if y != -9999999 {
		goto S
	}
	aC = Fn9109(m, b+304, 33, 9234736, 0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	c = aC
	goto b
E:
	bf = *(*int64)(unsafe.Add(a, uint32(d)+48))
	*(*uint32)(unsafe.Add(a, uint32(b)+208)) = uint32(bf)
	ay = Fn9109(m, b+304, 33, 8961680, b+208)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	c = ay
	goto b
v:
	be = *(*int64)(unsafe.Add(a, uint32(d)+48))
	*(*uint32)(unsafe.Add(a, uint32(b)+192)) = uint32(be)
	aw = Fn9109(m, b+304, 33, 8948812, b+192)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	c = aw
	goto b
J:
	bd = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*uint32)(unsafe.Add(a, uint32(b)+176)) = uint32(bd)
	au = Fn9109(m, b+304, 33, 8961680, b+176)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	c = au
	goto b
A:
	bc = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*uint32)(unsafe.Add(a, uint32(b)+160)) = uint32(bc)
	as = Fn9109(m, b+304, 33, 8949377, b+160)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	c = as
	goto b
G:
	bb = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*uint32)(unsafe.Add(a, uint32(b)+144)) = uint32(bb)
	aq = Fn9109(m, b+304, 33, 8961680, b+144)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	c = aq
	goto b
x:
	ba = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*uint32)(unsafe.Add(a, uint32(b)+128)) = uint32(ba)
	ao = Fn9109(m, b+304, 33, 8949377, b+128)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	c = ao
	goto b
F:
	a9 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*uint32)(unsafe.Add(a, uint32(b)+112)) = uint32(a9)
	am = Fn9109(m, b+304, 33, 8961680, b+112)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	c = am
	goto b
w:
	a8 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*uint32)(unsafe.Add(a, uint32(b)+96)) = uint32(a8)
	ak = Fn9109(m, b+304, 33, 8949377, b+96)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	c = ak
	goto b
D:
	a7 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*uint32)(unsafe.Add(a, uint32(b)+80)) = uint32(a7)
	ai = Fn9109(m, b+304, 33, 8961680, b+80)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	c = ai
	goto b
u:
	a6 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*uint32)(unsafe.Add(a, uint32(b)+64)) = uint32(a6)
	ag = Fn9109(m, b+304, 33, 8949377, b - -64)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	c = ag
	goto b
H:
	a5 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*uint32)(unsafe.Add(a, uint32(b)+48)) = uint32(a5)
	ae = Fn9109(m, b+304, 33, 8961680, b+48)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	c = ae
	goto b
y:
	a4 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*uint32)(unsafe.Add(a, uint32(b)+32)) = uint32(a4)
	ac = Fn9109(m, b+304, 33, 8949377, b+32)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	c = ac
	goto b
K:
	a3 = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*uint32)(unsafe.Add(a, uint32(b)+16)) = uint32(a3)
	aa = Fn9109(m, b+304, 33, 8961680, b+16)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	c = aa
	goto b
B:
	a2 = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(a2)
	Y = Fn9109(m, b+304, 33, 8949377, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	c = Y
	goto b
S:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = y
	aA = Fn9109(m, b+304, 33, 8961680, b+224)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	c = aA
	goto b
Q:
	z = 9225772
	goto R
O:
	A = 45
	goto P
L:
	B = *(*int32)(unsafe.Add(a, uint32(k)+12))
	l = B + c
	aO = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(l) < uint32(aO) {
		D = B
		o = l
		E = k
		goto N
	}
	n = l
	goto M
o:
	q = 1
	goto q
r:
	aX = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aY = 0
	*(*uint8)(unsafe.Add(a, uint32(f+aX)+16)) = uint8(aY)
	K = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if K != 0 {
		h = K
		goto d
	}
	goto s
j:
	L = 6
	goto k
}
func Fn865(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, bk, b, Y, bl, h, Z, I, n, s, bm, aa, bn, J, K, ab int32
	var ac, ad, t, ae, u, af, bo, bp, ag, ah, ai, bq, aj, br, bs, bt int32
	var bu, ak, al, bv, am, an, bw, bx, by, ao, c, bz, bA, i, j, ap int32
	var L, o, v, bB, aq, bC, N, O, ar, as, at, w, au, x, av, bD int32
	var bE, aw, ax, ay, bF, az, bG, bH, bI, bJ, aA, aB, bK, aC, aD, bL int32
	var bM, bN, aE, d, bO, bP, k, P, aF, aG, aH, bQ, bR, bS, aI, Q int32
	var R, bT, bU, aJ, bV, bW, aK, bX, bY, bZ, b0, b1, aL, b2, S, b3 int32
	var b4, aM, b5, b6, aN, b7, b8, b9, ca, cb, aO, cc, T, cd, ce, cf int32
	var cg, ch, aP, ci, cj, ck, cl, cm, aQ, cn, co, y, U, cp, cq, aR int32
	var cr, z, aS, cs, ct, cu, cv, l, cw, cx, p, cy, V, cz, aT, A int32
	var W, cA, aU, cB, cC, aV, B, aW, cD, q, r, aX, cE, X, aY, aZ int32
	var cF, a0, cG, a1, a2, a3, C, a4, D, a5, a6, a7, a8, a9, ba, e int32
	var f, bb, bc, bd, be, bf, bg, bh, bi, cH, cI, cJ, E, F, G, H int32
	var cK int32
	var bj, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU int64
	_ = cn
	g = 0
	bk = m.G0
	b = bk - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if Y&-2 != 2 {
		goto r
	}
	h = l0 + 48
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Z == 8 {
		goto s
	}
	ag = Z
t:
	ah = ag & 255
	if ah != 6 {
		goto u
	}
	bA = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bA
v:
	i = 0
e:
	j = l0 - -64
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ap == 8 {
		goto w
	}
	aw = ap
x:
	ax = aw & 255
	if ax != 6 {
		goto y
	}
	bP = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bP
z:
	k = 0
f:
	if Y == 2 {
		goto m
	}
	P = l0 + 80
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aF != 4 {
		goto A
	}
	bS = *(*int32)(unsafe.Add(a, uint32(P)))
	aI = bS
B:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aI
m:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bT = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Q
	if i != 0 {
		goto C
	}
	if R == 0 {
		goto D
	}
	aK = R + 16
	bX = *(*int32)(unsafe.Add(a, uint32(R)+12))
	bY = Fn905(m, b+84, aK, aK+bX, 0, b+108, 1)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if bY == 0 {
		goto E
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aL = b1
F:
	if 0 <= aL {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2147483647
	Fn9533(m, 1, 8958312, b+32)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
d:
	if i == 0 {
		goto G
	}
o:
	if k != 0 {
		goto h
	}
	Fn890(m, b+80)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
h:
	m.G0 = b + 112
	return
g:
	Fn9525(m, G, F, 0, H, E)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto h
r:
	Fn9524(m, 2, 3)
	a = m.M
	bl = m.ExcPending
	if bl == 0 {
		E = g
		F = g
		G = 1
		H = g
		goto g
	}
a:
	return
s:
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	if n == 0 {
		i = I
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if s == n {
		i = I
		goto e
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if bm&1 != 0 {
		goto H
	}
	ad = s
I:
	t = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	ae = base.B2i32(t == n)
	if t == n {
		u = ae
		goto i
	}
	if t != 0 {
		ad = t
		goto I
	}
	u = ae
i:
	af = u
J:
	if af != 0 {
		goto K
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	ag = bp
	goto t
H:
	aa = *(*int32)(unsafe.Add(a, uint32(s)+272))
	if aa == 0 {
		goto L
	}
	bn = *(*int32)(unsafe.Add(a, uint32(s)+288))
	J = bn
	K = aa - 1
M:
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	ac = base.B2i32(ab == n)
	if ab == n {
		u = ac
		goto i
	}
	if K != 0 {
		J = J + 4
		K = K - 1
		goto M
	}
	u = ac
	goto i
L:
	af = 0
	goto J
K:
	bo = *(*int32)(unsafe.Add(a, uint32(h)))
	i = bo
	goto e
u:
	if ah == 4 {
		goto N
	}
	aj = 1
	br = Fn9555(m, h, b+104, b+100, aj)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br != 0 {
		goto v
	}
	bt = *(*int32)(unsafe.Add(a, _consts[2]))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if ak == 10 {
		goto O
	}
	am = h
	an = ak
P:
	switch an&255 - 2 {
	case 0:
		goto Q
	case 1:
		goto R
	case 2:
		goto S
	case 3:
		goto T
	case 4:
		goto U
	case 5:
		goto V
	case 6:
		goto W
	case 7:
		goto X
	case 8, 9, 13, 15:
		goto Y
	case 10:
		goto Z
	case 11:
		goto aa
	case 12:
		goto ab
	case 14:
		goto ac
	case 16:
		goto ad
	case 17:
		goto ae
	default:
		ao = 8710061
	}
af:
	c = ao
b:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bu
	Fn9532(m, 1, 8681259, b - -64)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	E = h
	F = aj
	G = 1
	H = g
	goto g
N:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ai
	bq = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bq
	i = ai
	goto e
ad:
	ao = 8704188
	goto af
R:
	c = 8779819
	goto b
Q:
	c = 8799752
	goto b
Y:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	c = 8493834
	goto b
ac:
	c = 8894789
	goto b
ab:
	c = 8890053
	goto b
V:
	c = 8414624
	goto b
aa:
	c = 8837936
	goto b
Z:
	c = 8838188
	goto b
X:
	c = 8868385
	goto b
U:
	c = 8757634
	goto b
T:
	c = 8493975
	goto b
S:
	c = 8459706
	goto b
W:
	bw = *(*int32)(unsafe.Add(a, uint32(am)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+16))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	c = by + 16
	goto b
O:
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(al)+16)))
	am = al + 8
	an = bv
	goto P
w:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	if o == 0 {
		k = L
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if v == o {
		k = L
		goto f
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if bB&1 != 0 {
		goto ag
	}
	at = v
ah:
	w = *(*int32)(unsafe.Add(a, uint32(at)+8))
	au = base.B2i32(w == o)
	if w == o {
		x = au
		goto j
	}
	if w != 0 {
		at = w
		goto ah
	}
	x = au
j:
	av = x
ai:
	if av != 0 {
		goto aj
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	aw = bE
	goto x
ag:
	aq = *(*int32)(unsafe.Add(a, uint32(v)+272))
	if aq == 0 {
		goto ak
	}
	bC = *(*int32)(unsafe.Add(a, uint32(v)+288))
	N = bC
	O = aq - 1
al:
	ar = *(*int32)(unsafe.Add(a, uint32(N)))
	as = base.B2i32(ar == o)
	if ar == o {
		x = as
		goto j
	}
	if O != 0 {
		N = N + 4
		O = O - 1
		goto al
	}
	x = as
	goto j
ak:
	av = 0
	goto ai
aj:
	bD = *(*int32)(unsafe.Add(a, uint32(j)))
	k = bD
	goto f
y:
	if ax == 4 {
		goto am
	}
	az = 2
	bG = Fn9555(m, j, b+96, b+92, az)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG != 0 {
		goto z
	}
	bI = *(*int32)(unsafe.Add(a, _consts[2]))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if aA == 10 {
		goto an
	}
	aC = j
	aD = aA
ao:
	switch aD&255 - 2 {
	case 0:
		goto ap
	case 1:
		goto aq
	case 2:
		goto ar
	case 3:
		goto as
	case 4:
		goto at
	case 5:
		goto au
	case 6:
		goto av
	case 7:
		goto aw
	case 8, 9, 13, 15:
		goto ax
	case 10:
		goto ay
	case 11:
		goto az
	case 12:
		goto aA
	case 14:
		goto aB
	case 16:
		goto aC
	case 17:
		goto aD
	default:
		aE = 8710061
	}
aE:
	d = aE
c:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bJ
	Fn9532(m, 2, 8681259, b+48)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	E = j
	F = az
	G = 1
	H = 0
	goto g
am:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ay
	bF = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bF
	k = ay
	goto f
aC:
	aE = 8704188
	goto aE
aq:
	d = 8779819
	goto c
ap:
	d = 8799752
	goto c
ax:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	d = 8493834
	goto c
aB:
	d = 8894789
	goto c
aA:
	d = 8890053
	goto c
au:
	d = 8414624
	goto c
az:
	d = 8837936
	goto c
ay:
	d = 8838188
	goto c
aw:
	d = 8868385
	goto c
at:
	d = 8757634
	goto c
as:
	d = 8493975
	goto c
ar:
	d = 8459706
	goto c
av:
	bL = *(*int32)(unsafe.Add(a, uint32(aC)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	d = bN + 16
	goto c
an:
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+16)))
	aC = aB + 8
	aD = bK
	goto ao
A:
	aG = 1
	if aF == aG {
		aI = 0
		goto B
	}
	aH = 3
	bQ = Fn9548(m, P, b+88, aH)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if bQ == 0 {
		E = P
		F = aH
		G = 9
		H = aG
		goto g
	}
	goto m
n:
	S = *(*int32)(unsafe.Add(a, uint32(b)+96))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if k != 0 {
		goto aF
	}
	if S == 0 {
		goto aG
	}
	aN = S + 16
	b7 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	b8 = Fn905(m, b+80, aN, aN+b7, 0, b+108, 1)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if b8 == 0 {
		goto aH
	}
	cb = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aO = cb
aI:
	if 0 <= aO {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2147483647
	Fn9533(m, 2, 8958312, b+16)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto d
C:
	bU = *(*int32)(unsafe.Add(a, uint32(i-8)))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bU
	aJ = *(*int32)(unsafe.Add(a, uint32(i-12)))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aJ
	aL = aJ
	goto F
D:
	bV = Fn887(m, bT)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bV
	goto n
E:
	Fn9533(m, 1, 8922241, 0)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto d
p:
	T = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if T < 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cf = *(*int32)(unsafe.Add(a, uint32(ce-8)))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ch = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aP = Fn898(m, cf, cg, ch, b+76, T)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if aP != 0 {
		goto aK
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	U = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if U == 0 {
		goto k
	}
	cp = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(y)))
	aR = cp + cq
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(aR+U-1))))
	if cr != 0 {
		goto k
	}
	z = U - 1
aL:
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = z
	aS = z - 1
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(aS+aR))))
	if cs != 0 {
		goto k
	}
	if z != 0 {
		z = aS
		goto aL
	}
k:
	if i == 0 {
		goto aM
	}
aN:
	if k == 0 {
		goto aO
	}
aP:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+76))
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	cw = *(*int32)(unsafe.Add(a, uint32(l)+24))
	cx = *(*int32)(unsafe.Add(a, uint32(l)+16))
	p = Fn9485(m, (cw-int32(uint32(cx^-1)>>30)&1)<<4 - -64)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	bj = 0
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = bj
	*(*int64)(unsafe.Add(a, uint32(p))) = bj
	V = p + 16
	Fn11593(m, V, l)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(V)+24)) = aT
	A = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if A == aT {
		goto l
	}
	W = p + 48
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(l)+19)))
	if cA&2 == 0 {
		goto q
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l)+176))
	if aU == 0 {
		goto q
	}
	cB = *(*int32)(unsafe.Add(a, _consts[3]))
	cC = *(*int32)(unsafe.Add(a, uint32(cB+aU)))
	aV = cC
aQ:
	B = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = B + A<<4
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if cD != 1 {
		goto aR
	}
	a3 = A & 3
	if a3 != 0 {
		goto aS
	}
	a9 = W
	ba = B
aT:
	if uint32((A-1)&268435455) < 3 {
		goto l
	}
	e = a9
	f = ba
aU:
	cN = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(e))) = cO
	bb = 24
	cP = *(*int64)(unsafe.Add(a, uint32(f+bb)))
	*(*int64)(unsafe.Add(a, uint32(e+bb))) = cP
	bc = 16
	cQ = *(*int64)(unsafe.Add(a, uint32(f+bc)))
	*(*int64)(unsafe.Add(a, uint32(e+bc))) = cQ
	bd = 40
	cR = *(*int64)(unsafe.Add(a, uint32(f+bd)))
	*(*int64)(unsafe.Add(a, uint32(e+bd))) = cR
	be = 32
	cS = *(*int64)(unsafe.Add(a, uint32(f+be)))
	*(*int64)(unsafe.Add(a, uint32(e+be))) = cS
	bf = 48
	cT = *(*int64)(unsafe.Add(a, uint32(f+bf)))
	*(*int64)(unsafe.Add(a, uint32(e+bf))) = cT
	bg = 56
	cU = *(*int64)(unsafe.Add(a, uint32(f+bg)))
	*(*int64)(unsafe.Add(a, uint32(e+bg))) = cU
	bh = -64
	bi = f - bh
	if bi != aW {
		e = e - bh
		f = bi
		goto aU
	}
l:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = cv
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = V
	goto h
aF:
	b4 = *(*int32)(unsafe.Add(a, uint32(k-8)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b4
	aM = *(*int32)(unsafe.Add(a, uint32(k-12)))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aM
	aO = aM
	goto aI
aG:
	b5 = Fn887(m, b3)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b5
	goto p
aH:
	Fn9533(m, 2, 8922241, 0)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto d
aJ:
	*(*int32)(unsafe.Add(a, uint32(b))) = 2147483647
	Fn9533(m, 3, 8958312, b)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto d
aV:
	Fn11873(m, 8450564, 0)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto d
aK:
	switch aP - 2 {
	case 0:
		goto aW
	case 1:
		goto aX
	case 2:
		goto aY
	case 3:
	default:
		goto aV
	}
	cm = *(*int32)(unsafe.Add(a, _consts[4]))
	aQ = 0
	cn = Fn10001(m, cm, aQ, 8632812, aQ)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto d
aY:
	Fn9533(m, 2, 8450576, 0)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto d
aX:
	Fn9533(m, 1, 9211118, 0)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto d
aW:
	Fn9533(m, 1, 8450576, 0)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto d
aM:
	Fn890(m, b+84)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto aN
aO:
	Fn890(m, b+80)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto aP
q:
	aV = l + 32
	goto aQ
aR:
	q = W
	r = B
aZ:
	aX = 4
	cE = *(*int32)(unsafe.Add(a, uint32(r+aX)))
	X = *(*int32)(unsafe.Add(a, uint32(r)))
	aY = 8
	aZ = *(*int32)(unsafe.Add(a, uint32(r+aY)))
	*(*int32)(unsafe.Add(a, uint32(q+aY))) = aZ
	*(*int32)(unsafe.Add(a, uint32(q+aX))) = cE
	*(*int32)(unsafe.Add(a, uint32(q))) = X
	if aZ&65280 != 0 {
		goto a0
	}
a1:
	a0 = 12
	cG = *(*int32)(unsafe.Add(a, uint32(r+a0)))
	*(*int32)(unsafe.Add(a, uint32(q+a0))) = cG
	a1 = 16
	a2 = r + a1
	if a2 != aW {
		q = q + a1
		r = a2
		goto aZ
	}
	goto l
a0:
	cF = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = cF + 1
	goto a1
aS:
	C = W
	a4 = a3
	D = B
a2:
	cL = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(C))) = cM
	a5 = 16
	a6 = C + a5
	a7 = D + a5
	a8 = a4 - 1
	if a8 != 0 {
		C = a6
		a4 = a8
		D = a7
		goto a2
	}
	a9 = a6
	ba = a7
	goto aT
G:
	Fn890(m, b+84)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto o
	goto o
}
func Fn1172(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, aL, c, aM, aN, aO, t, aP, N, u, aQ, aR, aS, aT, v, aU int32
	var aV, O, aW, P, aX, aY, aZ, a0, a1, f, a2, a3, w, a4, a5, a6 int32
	var a7, a8, a9, ba, Q, R, o, bb, bc, S, bd, x, T, be, e, b int32
	var bf, bg, U, bh, V, W, bi, X, bj, Y, Z, y, bk, aa, p, bl int32
	var ab, z, bm, bn, d, ac, ad, ae, af, ag, A, bo, ah, bp, bq, h int32
	var br, ai, bs, aj, i, ak, al, bt, am, B, bu, an, q, C, bv, D int32
	var ao, ap, aq, bw, ar, as, j, at, au, bx, av, E, by, aw, r, bz int32
	var F, ax, ay, bA, az, G, bB, g, aA, bC, bD, bE, bF, aB, aC, bG int32
	var bH, bI, bJ, aD, aE, bK, H, bL, bM, I, bN, aF, k, bO, aG, n int32
	var bP, aH, J, aI, K, aJ, L, bQ, bR, bS, bT, bU, aK int32
	var l int64
	_, _, _, _, _, _, _ = a2, a4, a6, a8, ba, bG, bM
	s = 0
	aL = m.G0
	c = aL - 4192
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[5]))) = s
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[6]))) = s
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 4184
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 4188
	aN = Fn9560(m, aM, 8580241, c+16)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN == -1 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[6])))
	if t == 0 {
		goto r
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = N - 16
	aQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if aQ == 0 {
		goto s
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[5])))
	if l2 == 1 {
		goto t
	}
	a0 = Fn12842(m, v, t)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	f = a0
u:
	a2 = 25695164
	a3 = *(*int32)(unsafe.Add(a, _consts[7]))
	w = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = w
	a4 = 25695152
	a5 = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, _consts[8])) = w
	a6 = 25695168
	a7 = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[9])) = w
	a8 = 25695172
	a9 = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = 0
	ba = 25695160
	Q = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, _consts[11])) = 1
	if f != 0 {
		goto v
	}
w:
	o = Fn12844(m, f)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	Fn12843(m, f)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = a3
	*(*int32)(unsafe.Add(a, _consts[8])) = a5
	*(*int32)(unsafe.Add(a, _consts[9])) = a7
	*(*int32)(unsafe.Add(a, _consts[10])) = a9
	*(*int32)(unsafe.Add(a, _consts[11])) = Q
	if Q == 0 {
		goto x
	}
y:
	if o == 0 {
		goto z
	}
	x = 0
	if u == x {
		e = x
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(u)))
	if T == 0 {
		e = x
		goto k
	}
	be = *(*int32)(unsafe.Add(a, uint32(T)))
	e = be
k:
	b = Fn12882(m, o)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if b == 0 {
		goto A
	}
	if b != 0 {
		goto B
	}
C:
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if W != 0 {
		goto D
	}
E:
	bj = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+76)) = uint8(bj)
g:
	bn = m.G0
	d = bn + -64
	m.G0 = d
	ac = -1
	if b == 0 {
		L = ac
		goto l
	}
	if e == 0 {
		L = ac
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	ad = -1
	ae = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ae == 0 {
		k = ad
		goto c
	}
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if ag == af {
		goto F
	}
	ah = Fn12870(m, b, 0)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ah
	bq = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	h = Fn12877(m, b, bq)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ai == 0 {
		goto m
	}
	bs = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	if bs == 0 {
		goto m
	}
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if aj != 0 {
		goto G
	}
H:
	q = 0
h:
	if q == 0 {
		g = h
		goto d
	}
	if h != -1 {
		goto n
	}
	g = h
d:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aA != 0 {
		goto I
	}
J:
	if g != 0 {
		goto K
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bF != 1 {
		goto L
	}
M:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = l
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = aB
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 1
	aC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aC == aB {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aC
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aD = bJ
	aE = b
O:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aD
	bK = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bK
	H = Fn12578(m, d, e)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = base.B2i32(H != 1)
	if H != 1 {
		goto P
	}
	I = g
Q:
	if g != 0 {
		k = I
		goto c
	}
	if H != 1 {
		k = I
		goto c
	}
L:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bN != 0 {
		goto R
	}
	aF = 0
S:
	k = aF
c:
	bO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	switch bO - 1 {
	case 0:
		goto T
	default:
	case 8, 12:
		goto o
	}
i:
	if k == -1 {
		goto U
	}
	aJ = k
V:
	L = aJ
l:
	m.G0 = d - -64
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+76)))
	if bQ == 1 {
		goto W
	}
X:
	Fn12826(m, o)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	Fn12883(m, b)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if L != 0 {
		goto Y
	}
	aK = 3
Z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aK
b:
	m.G0 = c + 4192
	return
a:
	return
r:
	Fn9538(m, 1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto b
s:
	aR = *(*int32)(unsafe.Add(a, uint32(N)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	Fn11869(m, 0, 9034556, c)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
t:
	aU = Fn27955(m, v)
	a = m.M
	if aU != t {
		goto aa
	}
	O = Fn1154(m, v, c+80)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if O == 0 {
		goto ab
	}
	aY = Fn12841(m, O)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	f = aY
	goto u
aa:
	Fn9533(m, 1, 8540414, 0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto b
ab:
	P = 0
	Fn8924(m, P, 2, 8868526, P)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	R = 172
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(f))) = f
	goto w
x:
	*(*int32)(unsafe.Add(a, _consts[12])) = 1
	goto y
z:
	S = 0
	Fn8924(m, S, 2, 9093797, S)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
A:
	Fn12826(m, o)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	U = 0
	Fn11869(m, U, 8435337, U)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto b
B:
	V = 172
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = b
	goto C
ac:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X)+24)))
	Z = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+76)) = uint8(base.B2i32(Y == Z))
	if Y != Z {
		goto g
	}
	y = 0
	Fn11252(m, c+32, y, y, y)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if e == 0 {
		goto p
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aa == 0 {
		goto p
	}
	p = aa
ad:
	bl = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if bl == 1 {
		goto ae
	}
	ab = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if ab != 0 {
		p = ab
		goto ad
	}
p:
	z = 0
af:
	if z == 0 {
		goto g
	}
	Fn1358(m, c+32, z)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto g
D:
	bi = *(*int32)(unsafe.Add(a, uint32(W)+8))
	X = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	if X != 0 {
		goto ac
	}
	goto E
ae:
	z = p
	goto af
F:
	A = 0
	Fn12864(m, b, 34, A, A, A)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	k = ad
	goto c
n:
	G = 0
	Fn12864(m, b, 35, G, G, G)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	g = -1
	goto d
m:
	C = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if C == 0 {
		g = h
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(C)))
	if 0 < bv {
		goto ag
	}
	az = 1
ah:
	if az == 0 {
		g = h
		goto d
	}
	if h == -1 {
		g = h
		goto d
	}
	goto n
G:
	i = aj
ai:
	ak = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if 20 < uint32(ak) {
		q = i
		goto h
	}
	al = int32(1) << (uint(ak) % 32)
	if al&1573248 != 0 {
		goto e
	}
	if al&24 == 0 {
		q = i
		goto h
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if bt&4 != 0 {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(i)+40))
	if am == 0 {
		goto e
	}
	B = am
aj:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	switch bu {
	case 0:
		goto e
	default:
		q = i
		goto h
	case 9, 10, 13, 32:
		goto ak
	}
al:
	goto H
e:
	an = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if an != 0 {
		i = an
		goto ai
	}
	goto al
ak:
	B = B + 1
	goto aj
ag:
	D = 0
	ao = C
	ap = -1
	aq = s
am:
	bw = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(bw+D)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if as != 0 {
		goto an
	}
ao:
	r = 0
j:
	Fn12873(m, b, ar)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if r != 0 {
		goto ap
	}
	F = 0
aq:
	ax = aq + 1
	ay = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bA = *(*int32)(unsafe.Add(a, uint32(ay)))
	if ax < bA {
		D = D + 4
		ao = ay
		ap = F
		aq = ax
		goto am
	}
	az = base.B2i32(F == -1)
	goto ah
an:
	j = as
ar:
	at = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if 20 < uint32(at) {
		r = j
		goto j
	}
	au = int32(1) << (uint(at) % 32)
	if au&1573248 != 0 {
		goto f
	}
	if au&24 == 0 {
		r = j
		goto j
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if bx&4 != 0 {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(j)+40))
	if av == 0 {
		goto f
	}
	E = av
as:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	switch by {
	case 0:
		goto f
	default:
		r = j
		goto j
	case 9, 10, 13, 32:
		goto at
	}
au:
	goto ao
f:
	aw = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if aw != 0 {
		j = aw
		goto ar
	}
	goto au
at:
	E = E + 1
	goto as
ap:
	F = ap
	goto aq
I:
	Fn12873(m, b, aA)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	goto J
K:
	Fn12867(m, b)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bE == 1 {
		goto M
	}
	k = g
	goto c
N:
	bG = 25695188
	bH = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bH
	bI = *(*int32)(unsafe.Add(a, _consts[13]))
	aD = bI
	aE = 25695192
	goto O
P:
	I = -1
	goto Q
R:
	aF = -1
	goto S
o:
	aG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aG == 0 {
		goto i
	}
	n = aG
q:
	bP = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if bP == 1 {
		goto av
	}
aw:
	J = n
ax:
	aI = *(*int32)(unsafe.Add(a, uint32(J)+24))
	if aI != 0 {
		n = aI
		goto q
	}
	K = *(*int32)(unsafe.Add(a, uint32(J)+20))
	if K == 0 {
		goto i
	}
	if K != e {
		J = K
		goto ax
	}
	goto i
T:
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = 0
	goto o
av:
	*(*int32)(unsafe.Add(a, uint32(n)+52)) = 0
	aH = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if aH != 0 {
		n = aH
		goto q
	}
	goto aw
U:
	aJ = 1
	goto V
W:
	Fn1360(m, c+32)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	Fn11312(m, c+32)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto X
Y:
	aK = 2
	goto Z
}
func Fn1935(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var D, bq, c, br, aC, bs, p, bt, q, f, bu, bv, r, bw, aD, bx int32
	var E, F, aE, aF, aG, s, aH, t, aI, by, G, bz, k, aJ, aK, u int32
	var h, bA, aL, bB, H, I, aM, aN, aO, v, aP, w, aQ, bC, bD, aR int32
	var bE, bF, bG, x, J, bH, bI, bJ, bK, aS, bL, bM, bN, bO, bP, bQ int32
	var K, bR, bS, bT, bU, aT, bV, L, bW, bX, aU, bY, bZ, N, O, b0 int32
	var aV, b1, b2, aW, b3, b4, l, aX, b5, y, b6, b7, aY, b8, b9, g int32
	var n, o, ca, aZ, cb, cc, cd, ce, cf, a0, cg, b, d, e, a1, P int32
	var i, Q, R, ch, a2, S, T, U, V, W, X, Y, z, ci, cj, ck int32
	var a3, a4, a5, a6, cl, a7, a8, Z, j, aa, ab, cm, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, cn, co, cp, a9, ba, bb, bc, bd, cq, be int32
	var am, cr, an, bf, bg, A, ao, ap, B, bh, cs, ct, cu, cv, C, bi int32
	var cw, aq, bj, bk, bl, ar, cx, as, at, au, av, aw, ax, ay, az, aA int32
	var aB, cy, cz, cA, bm, bn, bo, bp, cB int32
	D = 0
	bq = m.G0
	c = bq - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	br = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if br != 6 {
		goto o
	}
	q = l0 + 48
	f = *(*int32)(unsafe.Add(a, _consts[14]))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bu == 8 {
		goto p
	}
	G = f
q:
	if G != 0 {
		goto r
	}
	Fn9525(m, 9, 1, 0, 18, q)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	return
o:
	aC = 6
	Fn9524(m, aC, aC)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	p = 0
	Fn9525(m, 1, p, p, p, p)
	a = m.M
	bt = m.ExcPending
	if bt == 0 {
		goto c
	}
a:
	return
j:
	K = l0 + 96
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if bR == 4 {
		goto s
	}
	bT = Fn9548(m, K, c+8, 4)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bT != 0 {
		goto k
	}
	aT = 0
	Fn9525(m, 9, 4, aT, aT, K)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto c
t:
	bO = *(*int32)(unsafe.Add(a, _consts[15]))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	Fn9525(m, 7, 2, bP+16, 0, k)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto c
r:
	bM = *(*int32)(unsafe.Add(a, uint32(G)+4))
	Fn9525(m, 3, 1, bM+16, 0, q)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto c
g:
	k = l0 - -64
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aJ == 8 {
		goto u
	}
	aR = aJ
v:
	if aR&255 == 4 {
		goto w
	}
	bF = Fn9548(m, k, c, 2)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if bF == 0 {
		goto t
	}
x:
	x = 0
l:
	J = l0 + 80
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if bH == 4 {
		goto y
	}
	bJ = Fn9548(m, J, c+12, 3)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ != 0 {
		goto j
	}
	aS = 0
	Fn9525(m, 9, 3, aS, aS, J)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto c
p:
	if f == 0 {
		goto g
	}
	bv = *(*int32)(unsafe.Add(a, uint32(q)))
	r = *(*int32)(unsafe.Add(a, uint32(bv)+16))
	if r == f {
		goto g
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if bw&1 != 0 {
		goto z
	}
	aG = r
A:
	s = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	aH = base.B2i32(s == f)
	if s == f {
		t = aH
		goto h
	}
	if s != 0 {
		aG = s
		goto A
	}
	t = aH
h:
	aI = t
B:
	if aI != 0 {
		goto g
	}
	by = *(*int32)(unsafe.Add(a, _consts[14]))
	G = by
	goto q
z:
	aD = *(*int32)(unsafe.Add(a, uint32(r)+272))
	if aD == 0 {
		goto C
	}
	bx = *(*int32)(unsafe.Add(a, uint32(r)+288))
	E = bx
	F = aD - 1
D:
	aE = *(*int32)(unsafe.Add(a, uint32(E)))
	aF = base.B2i32(aE == f)
	if aE == f {
		t = aF
		goto h
	}
	if F != 0 {
		E = E + 4
		F = F - 1
		goto D
	}
	t = aF
	goto h
C:
	aI = 0
	goto B
u:
	aK = *(*int32)(unsafe.Add(a, uint32(k)))
	u = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	h = *(*int32)(unsafe.Add(a, _consts[15]))
	if u == h {
		x = aK
		goto l
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if bA&1 != 0 {
		goto E
	}
	aO = u
F:
	v = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	aP = base.B2i32(v == h)
	if v == h {
		w = aP
		goto i
	}
	if v != 0 {
		aO = v
		goto F
	}
	w = aP
i:
	aQ = w
G:
	if aQ != 0 {
		goto H
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	aR = bD
	goto v
E:
	aL = *(*int32)(unsafe.Add(a, uint32(u)+272))
	if aL == 0 {
		goto I
	}
	bB = *(*int32)(unsafe.Add(a, uint32(u)+288))
	H = bB
	I = aL - 1
J:
	aM = *(*int32)(unsafe.Add(a, uint32(H)))
	aN = base.B2i32(aM == h)
	if aM == h {
		w = aN
		goto i
	}
	if I != 0 {
		H = H + 4
		I = I - 1
		goto J
	}
	w = aN
	goto i
I:
	aQ = 0
	goto G
H:
	bC = *(*int32)(unsafe.Add(a, uint32(k)))
	x = bC
	goto l
w:
	bE = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bE
	goto x
y:
	bI = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bI
	goto j
k:
	L = l0 + 112
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if bW == 6 {
		goto K
	}
	aU = Fn9542(m, L, 5)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if aU != 0 {
		N = aU
		goto m
	}
	Fn9525(m, 9, 5, 0, 4, L)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto c
s:
	bS = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bS
	goto k
m:
	O = l0 + 128
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if b0 == 4 {
		goto L
	}
	b1 = Fn9548(m, O, c+4, 6)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if b1 == 0 {
		goto M
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = b4
N:
	aX = N + 16
	b5 = *(*int32)(unsafe.Add(a, uint32(q)))
	y = *(*int32)(unsafe.Add(a, uint32(b5-8)))
	if uint32(l2) <= 1 {
		goto O
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	aY = Fn9495(m, aX, b7)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	b9 = Fn27955(m, aY)
	a = m.M
	g = D
	n = aY
	o = b9
P:
	if x != 0 {
		goto Q
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	switch aZ - 1 {
	case 0:
		goto R
	case 1:
		goto S
	case 2:
		goto T
	case 3:
		goto U
	case 4:
		goto V
	default:
	}
	if aZ <= 0 {
		goto W
	}
	a0 = 24665620
X:
	cg = *(*int32)(unsafe.Add(a, uint32(a0)))
	b = cg
d:
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch l2 - 1 {
	case 0:
		goto Y
	case 1:
		goto Z
	case 2:
		goto aa
	default:
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if g < ar {
		goto b
	}
	cx = *(*int32)(unsafe.Add(a, uint32(b)))
	if cx+ar <= g {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+12))
	at = as + e
	if base.B2i32(e < 0)^base.B2i32(at < as) != 0 {
		goto ab
	}
	au = at
ac:
	if au <= e {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aw = av + d
	if base.B2i32(d < 0)^base.B2i32(aw < av) != 0 {
		goto ad
	}
	ax = aw
ae:
	if ax <= d {
		goto b
	}
	ay = e
	az = 0
af:
	aA = (g - ar) * (as * av)
	aB = d
ag:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cz = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(cy+az*cz+aA))))
	if cA != 0 {
		goto ah
	}
ai:
	bm = 1
	bn = aB + bm
	if ax != bn {
		aA = aA + bm
		aB = bn
		goto ag
	}
	bo = 1
	bp = az + bo
	if bp != au-e {
		ay = ay + bo
		az = bp
		goto af
	}
b:
	if n == 0 {
		goto aj
	}
n:
	Fn9438(m, n)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto c
K:
	bX = *(*int32)(unsafe.Add(a, uint32(L)))
	N = bX
	goto m
L:
	aV = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aV
	l = aV
	goto N
M:
	aW = 0
	Fn9525(m, 9, 6, aW, aW, O)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto c
O:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	g = b6
	n = D
	o = 0
	goto P
Q:
	ca = *(*int32)(unsafe.Add(a, uint32(x-8)))
	b = ca
	goto d
V:
	cf = *(*int32)(unsafe.Add(a, _consts[16]))
	b = cf
	goto d
U:
	ce = *(*int32)(unsafe.Add(a, _consts[17]))
	b = ce
	goto d
T:
	cd = *(*int32)(unsafe.Add(a, _consts[18]))
	b = cd
	goto d
S:
	cc = *(*int32)(unsafe.Add(a, _consts[19]))
	b = cc
	goto d
R:
	cb = *(*int32)(unsafe.Add(a, _consts[20]))
	b = cb
	goto d
W:
	a0 = 24752020
	goto X
Y:
	am = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if g < am {
		goto b
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b)))
	if cr+am <= g {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if an <= 0 {
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bg = an
	A = bf
	ao = 0
	ap = e
ak:
	if 0 < A {
		goto al
	}
	aq = bg
	bj = A
am:
	bk = 1
	bl = ap - bk
	if e-aq < bl {
		bg = aq
		A = bj
		ao = ao + bk
		ap = bl
		goto ak
	}
	goto b
Z:
	if o == 0 {
		goto b
	}
	a8 = o
	Z = n
	j = d
an:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aa < ab {
		goto e
	}
	cm = *(*int32)(unsafe.Add(a, uint32(b)))
	if cm+ab <= aa {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ad = ac + e
	if base.B2i32(e < 0)^base.B2i32(ad < ac) != 0 {
		goto ao
	}
	ae = ad
ap:
	if ae <= e {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ag = af + j
	if base.B2i32(j < 0)^base.B2i32(ag < af) != 0 {
		goto aq
	}
	ah = ag
ar:
	if ah <= j {
		goto e
	}
	ai = e
	aj = 0
as:
	ak = (aa - ab) * (ac * af)
	al = j
at:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+16))
	co = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(cn+aj*co+ak))))
	if cp != 0 {
		goto au
	}
av:
	a9 = 1
	ba = al + a9
	if ah != ba {
		ak = ak + a9
		al = ba
		goto at
	}
	bb = 1
	bc = aj + bb
	if bc != ae-e {
		ai = ai + bb
		aj = bc
		goto as
	}
e:
	bd = 1
	cq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	be = a8 - bd
	if be != 0 {
		a8 = be
		Z = Z + bd
		j = cq + j
		goto an
	}
	goto n
aa:
	if o == 0 {
		goto b
	}
	a1 = o
	P = n
	i = e
aw:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if R < Q {
		goto f
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b)))
	if ch+Q <= R {
		goto f
	}
	a2 = -2147483648
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if i < S|a2 {
		goto ax
	}
	T = i - S
ay:
	if i <= T {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	V = U + d
	if base.B2i32(d < 0)^base.B2i32(V < U) != 0 {
		goto az
	}
	W = V
aA:
	if W <= d {
		goto f
	}
	X = i
	Y = 0
aB:
	z = 0
aC:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(ci+(R-Q)*(S*U)+cj*z+Y))))
	if ck != 0 {
		goto aD
	}
aE:
	a3 = z + 1
	if W-d != a3 {
		z = a3
		goto aC
	}
	a4 = 1
	a5 = X - a4
	if T < a5 {
		X = a5
		Y = Y + a4
		goto aB
	}
f:
	a6 = 1
	cl = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a7 = a1 - a6
	if a7 != 0 {
		a1 = a7
		P = P + a6
		i = i - cl
		goto aw
	}
	goto n
ax:
	T = a2
	goto ay
az:
	W = V>>31 ^ -2147483648
	goto aA
aD:
	Fn2115(m, y, d+z, X, l)
	a = m.M
	goto aE
ao:
	ae = ad>>31 ^ -2147483648
	goto ap
aq:
	ah = ag>>31 ^ -2147483648
	goto ar
au:
	Fn2115(m, y, al, ai, l)
	a = m.M
	goto av
al:
	B = 0
	bh = A
aF:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ct = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(cs+bf*(g-am)*an+ct*B+ao))))
	if cu != 0 {
		goto aG
	}
	C = bh
aH:
	bi = B + 1
	if d+bi < C+d {
		B = bi
		bh = C
		goto aF
	}
	cw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aq = cw
	bj = C
	goto am
aG:
	Fn2115(m, y, B+d, ap, l)
	a = m.M
	cv = *(*int32)(unsafe.Add(a, uint32(b)+12))
	C = cv
	goto aH
ab:
	au = at>>31 ^ -2147483648
	goto ac
ad:
	ax = aw>>31 ^ -2147483648
	goto ae
ah:
	Fn2115(m, y, aB, ay, l)
	a = m.M
	goto ai
}
func Fn1998(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var j, a6, Z, aa, ab, z, a7, a8, b, a9, ba, bb, ac, bc, ad, p int32
	var A, ae, bd, B, C, af, D, be, bf, bg, ag, ah, ai, E, q, aj int32
	var k, ak, al, f, c, d, am, an, F, G, l, r, ao, bh, H, I int32
	var ap, bi, bj, bk, aq, bl, J, ar, n, as, at, au, g, av, bm, h int32
	var o, aw, bn, ax, K, ay, az, bo, bp, s, L, aA, bq, aB, t, N int32
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int32
	var br, aS, O, aT, bs, bt, bu, aU, aV, bv, P, bw, u, v, bx, Q int32
	var by, R, bz int32
	var S, w, x, T, U, aW, bA, aX, i, bB, bC, bD, e, aY, aZ, a0 float64
	var a1, y, a2, a3, a4, a5, V, W, X, Y float64
	j = 0
	if l1 != l3 {
		goto h
	}
	Fn27760(m, 8686159, 989, 8514361)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a6 = *(*int32)(unsafe.Add(a, uint32(l6)))
	S = *(*float64)(unsafe.Add(a, uint32(l6)+8))
	w = base.F64_div(base.F64_convert_i32_u(l3), base.F64_convert_i32_u(l1))
	Z = base.F64_lt(w, float64(1))
	if Z != 0 {
		goto i
	}
	x = S
j:
	aa = 1
	ab = base.I32_trunc_sat_f64_s(base.F64_ceil(x)) << (uint(aa) % 32)
	z = ab | aa
	a7 = Fn2084(m, z, 8)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 != 0 {
		R = j
		goto d
	}
	b = Fn9497(m, 12)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if b == 0 {
		R = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	ba = Fn2084(m, l3, 12)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba != 0 {
		Q = j
		goto e
	}
	ac = Fn9497(m, l3*12)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	if ac == 0 {
		Q = j
		goto e
	}
	if Z != 0 {
		goto k
	}
	T = float64(1)
l:
	ad = 0
	p = ad
	A = ad
m:
	ae = Fn9497(m, z<<3)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(B+A))) = ae
	if ae == 0 {
		goto n
	}
	ah = p + 1
	if l3 != ah {
		p = ah
		A = A + 12
		goto m
	}
	ai = l1 - 1
	E = B
	q = j
o:
	U = base.F64_div(base.F64_convert_i32_u(q), w)
	aj = base.I32_trunc_sat_f64_s(base.F64_ceil(base.F64_add(x, U)))
	if ai < aj {
		goto p
	}
	k = aj
q:
	ak = base.I32_trunc_sat_f64_s(base.F64_floor(base.F64_sub(U, x)))
	al = 0
	if al < ak {
		goto r
	}
	f = al
s:
	if k-f <= ab {
		c = f
		d = k
		goto f
	}
	if f < l1 {
		goto t
	}
	c = f
	d = k - 1
f:
	am = q * 12
	an = E + am
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = c
	if d < c {
		g = E
		goto b
	}
	F = 0
	G = c
	aW = float64(0)
u:
	bA = m.T0[a6].(func(*base.Module, float64, float64) float64)(m, base.F64_mul(T, base.F64_sub(U, base.F64_convert_i32_u(G))), S)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	r = *(*int32)(unsafe.Add(a, uint32(l+am)))
	aX = base.F64_mul(T, bA)
	*(*float64)(unsafe.Add(a, uint32(r+F))) = aX
	i = base.F64_add(aW, aX)
	ao = G + 1
	if d+1 != ao {
		F = F + 8
		G = ao
		aW = i
		goto u
	}
	if base.F64_lt(i, float64(0)) != 0 {
		goto v
	}
	if base.F64_gt(i, float64(0)) == 0 {
		g = l
		goto b
	}
	if (c+d)&1 == 0 {
		goto w
	}
	J = c
x:
	if c == d {
		g = l
		goto b
	}
	ar = 3
	n = r + (J<<(uint(ar)%32) - c<<(uint(ar)%32))
	as = d - J + 1
y:
	bC = *(*float64)(unsafe.Add(a, uint32(n)))
	*(*float64)(unsafe.Add(a, uint32(n))) = base.F64_div(bC, i)
	at = n + 8
	bD = *(*float64)(unsafe.Add(a, uint32(at)))
	*(*float64)(unsafe.Add(a, uint32(at))) = base.F64_div(bD, i)
	au = as - 2
	if au != 0 {
		n = n + 16
		as = au
		goto y
	}
	g = l
b:
	av = q + 1
	if av != l3 {
		E = g
		q = av
		goto o
	}
	if l4 != 0 {
		goto z
	}
A:
	br = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if br == 0 {
		goto B
	}
	aS = 0
	O = aS
	aT = aS
C:
	bs = *(*int32)(unsafe.Add(a, uint32(b)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs+O)))
	Fn9438(m, bt)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	aU = 1
	aV = aT + aU
	bv = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(aV) < uint32(bv) {
		O = O + 12
		aT = aV
		goto C
	}
	P = aU
g:
	bw = *(*int32)(unsafe.Add(a, uint32(b)))
	u = P
	v = bw
c:
	Fn9438(m, v)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	Q = u
e:
	Fn9438(m, b)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	R = Q
d:
	return R
i:
	x = base.F64_div(S, w)
	goto j
a:
	return 0
k:
	T = w
	goto l
n:
	C = 0
	if p == C {
		u = C
		v = B
		goto c
	}
	af = p
	D = 0
D:
	be = *(*int32)(unsafe.Add(a, uint32(b)))
	bf = *(*int32)(unsafe.Add(a, uint32(be+D)))
	Fn9438(m, bf)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ag = af - 1
	if ag != 0 {
		af = ag
		D = D + 12
		goto D
	}
	P = C
	goto g
p:
	k = ai
	goto q
r:
	f = ak
	goto s
t:
	c = f + 1
	d = k
	goto f
v:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bh == 0 {
		goto E
	}
	H = 0
	I = H
	ap = H
F:
	bi = *(*int32)(unsafe.Add(a, uint32(b)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi+I)))
	Fn9438(m, bj)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	aq = ap + 1
	bl = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(aq) < uint32(bl) {
		I = I + 12
		ap = aq
		goto F
	}
	P = H
	goto g
E:
	u = 0
	v = l
	goto c
w:
	bB = *(*float64)(unsafe.Add(a, uint32(r)))
	*(*float64)(unsafe.Add(a, uint32(r))) = base.F64_div(bB, i)
	J = c + 1
	goto x
z:
	bm = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[21])))
	h = 0
G:
	o = 0
H:
	if l5 != 0 {
		goto I
	}
	aw = h
J:
	bn = *(*int32)(unsafe.Add(a, uint32(bm+aw<<2)))
	if l5 != 0 {
		goto K
	}
	ax = o
L:
	e = float64(0)
	K = g + o*12
	ay = *(*int32)(unsafe.Add(a, uint32(K)+4))
	az = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if ay <= az {
		goto M
	}
	V = e
	W = e
	X = e
	Y = e
N:
	if base.F64_lt(Y, float64(0)) != 0 {
		goto O
	}
	aE = -1
P:
	aF = base.I32_trunc_sat_f64_s(base.F64_add(Y, float64(0.5)))
	if 255 < uint32(aF) {
		goto Q
	}
	aG = aF
R:
	if base.F64_lt(X, float64(0)) != 0 {
		goto S
	}
	aH = 127
T:
	aI = base.I32_trunc_sat_f64_s(base.F64_add(X, float64(0.5)))
	if 127 < uint32(aI) {
		goto U
	}
	aJ = aI
V:
	if base.F64_lt(W, float64(0)) != 0 {
		goto W
	}
	aK = -1
X:
	aL = base.I32_trunc_sat_f64_s(base.F64_add(W, float64(0.5)))
	if 255 < uint32(aL) {
		goto Y
	}
	aM = aL
Z:
	if base.F64_lt(V, float64(0)) != 0 {
		goto aa
	}
	aN = -1
ab:
	aO = base.I32_trunc_sat_f64_s(base.F64_add(V, float64(0.5)))
	if 255 < uint32(aO) {
		goto ac
	}
	aP = aO
ad:
	*(*int32)(unsafe.Add(a, uint32(bn+ax<<2))) = aG<<16&16711680 | aJ<<24 | aM<<8&65280 | aP&255
	aQ = o + 1
	if aQ != l3 {
		o = aQ
		goto H
	}
	aR = h + 1
	if aR != l4 {
		h = aR
		goto G
	}
	goto A
I:
	aw = o
	goto J
K:
	ax = h
	goto L
M:
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[21])))
	bp = *(*int32)(unsafe.Add(a, uint32(K)))
	s = ay
	L = bp
	aY = e
	aZ = e
	a0 = e
	a1 = e
ae:
	y = *(*float64)(unsafe.Add(a, uint32(L)))
	if l5 != 0 {
		goto af
	}
	aA = h
ag:
	bq = *(*int32)(unsafe.Add(a, uint32(bo+aA<<2)))
	if l5 != 0 {
		goto ah
	}
	aB = s
ai:
	t = *(*int32)(unsafe.Add(a, uint32(bq+aB<<2)))
	N = 255
	a2 = base.F64_add(aY, base.F64_mul(y, base.F64_convert_i32_u(t&N)))
	a3 = base.F64_add(a0, base.F64_mul(y, base.F64_convert_i32_u(int32(uint32(t)>>24)&127)))
	aC = 8
	a4 = base.F64_add(aZ, base.F64_mul(y, base.F64_convert_i32_u(int32(uint32(t)>>(uint(aC)%32))&N)))
	a5 = base.F64_add(a1, base.F64_mul(y, base.F64_convert_i32_u(int32(uint32(t)>>16)&N)))
	aD = s + 1
	if az+1 != aD {
		s = aD
		L = L + aC
		aY = a2
		aZ = a4
		a0 = a3
		a1 = a5
		goto ae
	}
	V = a2
	W = a4
	X = a3
	Y = a5
	goto N
af:
	aA = s
	goto ag
ah:
	aB = h
	goto ai
O:
	aE = 0
	goto P
Q:
	aG = aE
	goto R
S:
	aH = 0
	goto T
U:
	aJ = aH
	goto V
W:
	aK = 0
	goto X
Y:
	aM = aK
	goto Z
aa:
	aN = 0
	goto ab
ac:
	aP = aN
	goto ad
B:
	u = 1
	v = g
	goto c
}
func Fn2092(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, g, j, k, t, G, l, aD, u, H, S, aE, T, c, n int32
	var aF, v, I, U, aG, V, e, o, w, aH, J, W, aI, X, f, p int32
	var x, aJ, K, Y, aK, Z, i, q, y, aL, L, aa, aM, ab, h, r int32
	var z, aN, N, ac, aO, ad, A, ae, af, ag, ah, ai, aj, ak, al, O int32
	var B, aP, C, D, am, P, an, ao, ap, aq, ar, as, aQ, at, au, av int32
	var aw, Q, s, ax, ay, aR, E, aS, az, aT, aU, aA, aB, F, R, aC int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	b = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	if G < t {
		goto b
	}
c:
	c = G
d:
	if c < t {
		goto e
	}
f:
	e = t
g:
	if j < g {
		goto h
	}
i:
	f = j
j:
	if f < g {
		goto k
	}
l:
	i = g
m:
	if b < d {
		goto n
	}
o:
	h = b
p:
	if h < d {
		goto q
	}
r:
	A = d
s:
	ae = (i - f) * 12
	af = (e - c) << 4
	ag = A - h
	ah = ag << 3
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = ae*ae + af*af + ah*ah
	ai = 0
	if c <= e {
		goto t
	}
	aC = ai
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = aC
	return
b:
	l = G
v:
	if j <= g {
		goto w
	}
x:
	if l != t {
		l = l + 1
		goto v
	}
	goto c
w:
	aD = *(*int32)(unsafe.Add(a, uint32(k+l<<2)))
	u = j
y:
	if b <= d {
		goto z
	}
A:
	if u != g {
		u = u + 1
		goto y
	}
	goto x
z:
	H = aD + b<<1 + u<<6
	S = d - b + 1
B:
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	if aE != 0 {
		goto C
	}
	T = S - 1
	if T != 0 {
		H = H + 2
		S = T
		goto B
	}
	goto A
C:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	c = l
	goto d
e:
	n = t
D:
	if j <= g {
		goto E
	}
F:
	if c < n {
		n = n - 1
		goto D
	}
	goto f
E:
	aF = *(*int32)(unsafe.Add(a, uint32(k+n<<2)))
	v = j
G:
	if b <= d {
		goto H
	}
I:
	if v != g {
		v = v + 1
		goto G
	}
	goto F
H:
	I = aF + b<<1 + v<<6
	U = d - b + 1
J:
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	if aG != 0 {
		goto K
	}
	V = U - 1
	if V != 0 {
		I = I + 2
		U = V
		goto J
	}
	goto I
K:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = n
	e = n
	goto g
h:
	o = j
L:
	if c <= e {
		goto M
	}
N:
	if g != o {
		o = o + 1
		goto L
	}
	goto i
M:
	w = c
O:
	if b <= d {
		goto P
	}
Q:
	if w != e {
		w = w + 1
		goto O
	}
	goto N
P:
	aH = *(*int32)(unsafe.Add(a, uint32(k+w<<2)))
	J = aH + o<<6 + b<<1
	W = d - b + 1
R:
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	if aI != 0 {
		goto S
	}
	X = W - 1
	if X != 0 {
		J = J + 2
		W = X
		goto R
	}
	goto Q
S:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = o
	f = o
	goto j
k:
	p = g
T:
	if c <= e {
		goto U
	}
V:
	if f < p {
		p = p - 1
		goto T
	}
	goto l
U:
	x = c
W:
	if b <= d {
		goto X
	}
Y:
	if x != e {
		x = x + 1
		goto W
	}
	goto V
X:
	aJ = *(*int32)(unsafe.Add(a, uint32(k+x<<2)))
	K = aJ + p<<6 + b<<1
	Y = d - b + 1
Z:
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	if aK != 0 {
		goto aa
	}
	Z = Y - 1
	if Z != 0 {
		K = K + 2
		Y = Z
		goto Z
	}
	goto Y
aa:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = p
	i = p
	goto m
n:
	q = b
ab:
	if c <= e {
		goto ac
	}
ad:
	if q != d {
		q = q + 1
		goto ab
	}
	goto o
ac:
	y = c
ae:
	if f <= i {
		goto af
	}
ag:
	if y != e {
		y = y + 1
		goto ae
	}
	goto ad
af:
	aL = *(*int32)(unsafe.Add(a, uint32(k+y<<2)))
	L = aL + f<<6 + q<<1
	aa = i - f + 1
ah:
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if aM != 0 {
		goto ai
	}
	ab = aa - 1
	if ab != 0 {
		L = L - -64
		aa = ab
		goto ah
	}
	goto ag
ai:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = q
	h = q
	goto p
q:
	r = d
aj:
	if c <= e {
		goto ak
	}
al:
	if h < r {
		r = r - 1
		goto aj
	}
	goto r
ak:
	z = c
am:
	if f <= i {
		goto an
	}
ao:
	if z != e {
		z = z + 1
		goto am
	}
	goto al
an:
	aN = *(*int32)(unsafe.Add(a, uint32(k+z<<2)))
	N = aN + f<<6 + r<<1
	ac = i - f + 1
ap:
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	if aO != 0 {
		goto aq
	}
	ad = ac - 1
	if ad != 0 {
		N = N - -64
		ac = ad
		goto ap
	}
	goto ao
aq:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = r
	A = r
	goto s
t:
	aj = A + 1
	ak = 3
	al = (aj - h) & ak
	O = ai
	B = c
ar:
	if f <= i {
		goto as
	}
	R = O
at:
	if B != e {
		O = R
		B = B + 1
		goto ar
	}
	aC = R
	goto u
as:
	aP = *(*int32)(unsafe.Add(a, uint32(k+B<<2)))
	C = f
	D = O
au:
	if A < h {
		F = D
		goto a
	}
	am = aP + h<<1 + C<<6
	if al == 0 {
		goto av
	}
	P = am
	an = h
	ao = D
	ap = al
aw:
	aq = P + 2
	ar = 1
	as = an + ar
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	at = ao + base.B2i32(aQ != 0)
	au = ap - ar
	if au != 0 {
		P = aq
		an = as
		ao = at
		ap = au
		goto aw
	}
	av = aq
	aw = as
	Q = at
ax:
	if uint32(ag) < uint32(ak) {
		F = Q
		goto a
	}
	s = av
	ax = aj - aw
	ay = Q
ay:
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	E = 0
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(s+2))))
	az = 4
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(s+az))))
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(s+6))))
	aA = ay + base.B2i32(aR != E) + base.B2i32(aS != E) + base.B2i32(aT != E) + base.B2i32(aU != E)
	aB = ax - az
	if aB != 0 {
		s = s + 8
		ax = aB
		ay = aA
		goto ay
	}
	F = aA
a:
	if i != C {
		C = C + 1
		D = F
		goto au
	}
	R = F
	goto at
av:
	av = am
	aw = h
	Q = D
	goto ax
}
func Fn2227(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ci, b, P, Q, R, S, T, cj, ck, j, U, g, V, k, W, l int32
	var X, n, Y, Z, aa, ab, ac, o, ad, ba, ae, bb, af, p, ag, cl int32
	var bc, cm, bd, be, bf, bg, cn, co, bh, bi, bj, bk, bl, bm, bn, q int32
	var ah, c, ai, h, aj, r, ak, s, al, t, am, u, an, bo, ao, bp int32
	var ap, aq, ar, v, as, cp, at, cq, bq, cr, br, bs, au, bt, cs, ct int32
	var cu, bu, bv, bw, bx, by, bz, bA, w, av, d, aw, x, ax, y, ay int32
	var az, aA, z, aB, aC, aD, A, aE, bB, aF, bC, aG, B, aH, cv, aI int32
	var cw, bD, bE, cx, bF, bG, bH, bI, cy, cz, cA, bJ, bK, bL, bM, bN int32
	var bO, bP, i, aJ, e, aK, C, aL, D, aM, E, aN, F, aO, G, aP int32
	var bQ, aQ, bR, aR, aS, aT, H, aU, cB, aV, cC, bS, cD, bT, bU, bV int32
	var bW, cE, cF, cG, bX, bY, bZ, b0, b1, b2, b3, I, aW, f, aX, J int32
	var aY, K, aZ, a0, a1, a2, a3, L, a4, N, a5, b4, a6, b5, a7, O int32
	var a8, cH, a9, cI, b6, cJ, b7, b8, b9, ca, cK, cL, cM, cb, cc, cd int32
	var ce, cf, cg, ch int32
	var cN, cO, cP, cQ, cR, cS, cT int64
	ci = m.G0
	b = ci + -64
	m.G0 = b
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	cj = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b))) = cj
	cN = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l1)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l1)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l1)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l1)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l1)+44))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l1)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = cT
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ck
	U = Q
	V = -16
	W = Q
	X = S
	Y = P
	aa = R
	ac = R
	ad = S
	ae = T
	af = T
	ag = P
	j = U
	g = V
	k = W
	l = X
	n = Y
	Z = aa
	ab = ac
	o = ad
	ba = ae
	bb = af
	p = ag
	for {
		cl = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[22]))))
		bc = 2
		cm = *(*int32)(unsafe.Add(a, uint32(b+cl<<(uint(bc)%32))))
		bd = cm + (k ^ (Z ^ o) + bb)
		be = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[23]))))
		bf = 32
		bg = int32(int64(bd<<(uint(be)%32))+int64(p)) + int32(uint32(bd)>>(uint(bf-be)%32))
		cn = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[24]))))
		co = *(*int32)(unsafe.Add(a, uint32(b+cn<<(uint(bc)%32))))
		bh = co + (ba + (l ^ (ab | (j ^ -1)))) + 1352829926
		bi = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[25]))))
		bj = int32(int64(bh<<(uint(bi)%32))+int64(n)) + int32(uint32(bh)>>(uint(bf-bi)%32))
		bk = 10
		bl = base.I32_rotl(ab, bk)
		bm = base.I32_rotl(Z, bk)
		bn = g + 1
		if bn != 0 {
			U = bl
			V = bn
			W = bm
			X = bj
			Y = j
			aa = o
			ac = l
			ad = bg
			ae = n
			af = p
			ag = k
			j = U
			g = V
			k = W
			l = X
			n = Y
			Z = aa
			ab = ac
			o = ad
			ba = ae
			bb = af
			p = ag
			continue
		}
		break
		break
	}
	ah = bl
	ai = 16
	aj = bm
	ak = bj
	al = l
	am = bg
	an = k
	ao = n
	ap = p
	ar = o
	as = j
	q = ah
	c = ai
	h = aj
	r = ak
	s = al
	t = am
	u = an
	bo = ao
	bp = ap
	aq = ar
	v = as
	for {
		cp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[26]))))
		at = 2
		cq = *(*int32)(unsafe.Add(a, uint32(b+cp<<(uint(at)%32))))
		bq = int32(uint32(c)>>(uint(at)%32)) & 1073741820
		cr = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[27])))
		br = cq + (q&(r^s) ^ s + bo) + cr
		bs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[28]))))
		au = 32
		bt = int32(int64(br<<(uint(bs)%32))+int64(v)) + int32(uint32(br)>>(uint(au-bs)%32))
		cs = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[29])))
		ct = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[30]))))
		cu = *(*int32)(unsafe.Add(a, uint32(b+ct<<(uint(at)%32))))
		bu = cs + (cu + (h ^ t&(aq^h) + bp))
		bv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[31]))))
		bw = int32(int64(bu<<(uint(bv)%32))+int64(u)) + int32(uint32(bu)>>(uint(au-bv)%32))
		bx = 10
		by = base.I32_rotl(s, bx)
		bz = base.I32_rotl(aq, bx)
		bA = c + 1
		if bA != au {
			ah = by
			ai = bA
			aj = bz
			ak = bt
			al = r
			am = bw
			an = h
			ao = v
			ap = u
			ar = t
			as = q
			q = ah
			c = ai
			h = aj
			r = ak
			s = al
			t = am
			u = an
			bo = ao
			bp = ap
			aq = ar
			v = as
			continue
		}
		break
		break
	}
	av = by
	aw = 32
	ax = bz
	ay = bt
	aA = t
	aB = h
	aD = r
	aE = bw
	aF = v
	aG = u
	aH = q
	w = av
	d = aw
	x = ax
	y = ay
	az = aA
	z = aB
	aC = aD
	A = aE
	bB = aF
	bC = aG
	B = aH
	for {
		cv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[26]))))
		aI = 2
		cw = *(*int32)(unsafe.Add(a, uint32(b+cv<<(uint(aI)%32))))
		bD = -1
		bE = int32(uint32(d)>>(uint(aI)%32)) & 1073741820
		cx = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[27])))
		bF = cw + (w ^ (y | (aC ^ bD)) + bB) + cx
		bG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[28]))))
		bH = 32
		bI = int32(int64(bF<<(uint(bG)%32))+int64(B)) + int32(uint32(bF)>>(uint(bH-bG)%32))
		cy = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[29])))
		cz = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[30]))))
		cA = *(*int32)(unsafe.Add(a, uint32(b+cz<<(uint(aI)%32))))
		bJ = cy + (cA + (x ^ (A | (az ^ bD)) + bC))
		bK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[31]))))
		bL = int32(int64(bJ<<(uint(bK)%32))+int64(z)) + int32(uint32(bJ)>>(uint(bH-bK)%32))
		bM = 10
		bN = base.I32_rotl(aC, bM)
		bO = base.I32_rotl(az, bM)
		bP = d + 1
		if bP != 48 {
			av = bN
			aw = bP
			ax = bO
			ay = bI
			aA = A
			aB = x
			aD = y
			aE = bL
			aF = B
			aG = z
			aH = w
			w = av
			d = aw
			x = ax
			y = ay
			az = aA
			z = aB
			aC = aD
			A = aE
			bB = aF
			bC = aG
			B = aH
			continue
		}
		break
		break
	}
	aJ = bN
	aK = 48
	aL = bO
	aM = bI
	aN = A
	aO = bL
	aP = w
	aQ = B
	aR = z
	aT = y
	aU = x
	i = aJ
	e = aK
	C = aL
	D = aM
	E = aN
	F = aO
	G = aP
	bQ = aQ
	bR = aR
	aS = aT
	H = aU
	for {
		cB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[26]))))
		aV = 2
		cC = *(*int32)(unsafe.Add(a, uint32(b+cB<<(uint(aV)%32))))
		bS = int32(uint32(e)>>(uint(aV)%32)) & 1073741820
		cD = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[27])))
		bT = cC + (i ^ D&(aS^i) + bQ) + cD
		bU = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[28]))))
		bV = 32
		bW = int32(int64(bT<<(uint(bU)%32))+int64(G)) + int32(uint32(bT)>>(uint(bV-bU)%32))
		cE = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[29])))
		cF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[30]))))
		cG = *(*int32)(unsafe.Add(a, uint32(b+cF<<(uint(aV)%32))))
		bX = cE + (cG + (C&(F^E) ^ E + bR))
		bY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[31]))))
		bZ = int32(int64(bX<<(uint(bY)%32))+int64(H)) + int32(uint32(bX)>>(uint(bV-bY)%32))
		b0 = 10
		b1 = base.I32_rotl(aS, b0)
		b2 = base.I32_rotl(E, b0)
		b3 = e + 1
		if b3 != 64 {
			aJ = b1
			aK = b3
			aL = b2
			aM = bW
			aN = F
			aO = bZ
			aP = i
			aQ = G
			aR = H
			aT = D
			aU = C
			i = aJ
			e = aK
			C = aL
			D = aM
			E = aN
			F = aO
			G = aP
			bQ = aQ
			bR = aR
			aS = aT
			H = aU
			continue
		}
		break
		break
	}
	aW = b1
	aX = 64
	aY = b2
	aZ = bW
	a1 = F
	a3 = D
	a4 = i
	a5 = bZ
	a6 = G
	a7 = H
	a8 = C
	I = aW
	f = aX
	J = aY
	K = aZ
	a0 = a1
	a2 = a3
	L = a4
	N = a5
	b4 = a6
	b5 = a7
	O = a8
	for {
		cH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[26]))))
		a9 = 2
		cI = *(*int32)(unsafe.Add(a, uint32(b+cH<<(uint(a9)%32))))
		b6 = int32(uint32(f)>>(uint(a9)%32)) & 1073741820
		cJ = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[27])))
		b7 = cI + (I ^ (a2 ^ K) + b4) + cJ
		b8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[28]))))
		b9 = 32
		ca = int32(int64(b7<<(uint(b8)%32))+int64(L)) + int32(uint32(b7)>>(uint(b9-b8)%32))
		cK = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[29])))
		cL = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[30]))))
		cM = *(*int32)(unsafe.Add(a, uint32(b+cL<<(uint(a9)%32))))
		cb = cK + (cM + (N ^ (a0 | (J ^ -1)) + b5))
		cc = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[31]))))
		cd = int32(int64(cb<<(uint(cc)%32))+int64(O)) + int32(uint32(cb)>>(uint(b9-cc)%32))
		ce = 10
		cf = base.I32_rotl(a2, ce)
		cg = base.I32_rotl(a0, ce)
		ch = f + 1
		if ch != 80 {
			aW = cf
			aX = ch
			aY = cg
			aZ = ca
			a1 = N
			a3 = K
			a4 = I
			a5 = cd
			a6 = L
			a7 = O
			a8 = J
			I = aW
			f = aX
			J = aY
			K = aZ
			a0 = a1
			a2 = a3
			L = a4
			N = a5
			b4 = a6
			b5 = a7
			O = a8
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cd + T + K
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = O + P + ca
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = J + Q + L
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cg + R + I
	*(*int32)(unsafe.Add(a, uint32(l0))) = N + S + cf
	base.MemoryFill(m, b, int32(0), int32(64))
	m.G0 = b - -64
	return
}
func Fn3053(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, al, b, am, an, o, l, p, ao, H, ap, q, aq, ar, as, I int32
	var at, r, au, av, s, J, aw, ax, t, ay, az, aA, aB, K, aC, aD int32
	var u, aE, aF, aG, aH, aI, aJ, L, aK, aL, v, aM, aN, aO, aP, aQ int32
	var N, aR, aS, aT, w, aU, aV, O, aW, aX, f, aY, aZ, a0, a1, a2 int32
	var P, a3, a4, a5, a6, a7, a8, a9, n, ba, bb, bc, Q, bd, be, R int32
	var bf, bg, x, bh, bi, bj, bk, bl, S, bm, bn, bo, d, bp, g, y int32
	var bq, z, br, bs, bt, bu, bv, T, bw, bx, by, h, bz, A, bA, bB int32
	var U, B, V, bC, bD, C, bE, bF, bG, bH, bI, W, bJ, bK, bL, i int32
	var j, bM, bN, bO, X, bP, bQ, D, bR, bS, bT, Y, bU, E, bV, bW int32
	var Z, F, aa, bX, bY, ab, bZ, ac, b0, b1, b2, ad, b3, ae, b4, b5 int32
	var af, ag, k, b6, ah, ai, aj, G, b7, ak, b8, b9, e, ca, cb, cc int32
	var cd, ce, cf int32
	var cg int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b = Fn3028(m, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if b == 0 {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if l != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = b
	H = o
m:
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = b
	ap = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	q = Fn3066(m, l0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if q == 0 {
		goto n
	}
	I = *(*int32)(unsafe.Add(a, uint32(q)+56))
	if I == 10 {
		goto o
	}
	s = q
	J = I
p:
	switch J - 1 {
	case 0:
		goto q
	default:
	case 11:
		goto r
	}
b:
	ak = 12
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = ak
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	b9 = 1
	*(*uint8)(unsafe.Add(a, uint32(b8)+51)) = uint8(b9)
	e = ak
d:
	return e
a:
	return 0
k:
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(an)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 2
	return 1
l:
	p = *(*int32)(unsafe.Add(a, uint32(l)+40))
	if p != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = b
	ao = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = ao
	goto m
s:
	*(*int32)(unsafe.Add(a, uint32(p)+44)) = b
	goto t
n:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+52))
	return as
u:
	ce = *(*int32)(unsafe.Add(a, uint32(l0)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+52))
	return cf
v:
	cc = *(*int32)(unsafe.Add(a, uint32(l0)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+52))
	return cd
w:
	ca = *(*int32)(unsafe.Add(a, uint32(l0)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+52))
	return cb
g:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = *(*int32)(unsafe.Add(a, uint32(ag)+24))
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b6 == 0 {
		G = k&261632 + 512 | k&-261633
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 262144 <= uint32(k) {
		goto x
	}
	ai = 512
	if ah != 1 {
		goto y
	}
	aj = k&511 | ai
z:
	G = aj
h:
	*(*int32)(unsafe.Add(a, uint32(ag)+24)) = G
A:
	Fn3067(m, l0)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	return 0
e:
	bM = *(*int32)(unsafe.Add(a, uint32(i)+56))
	switch bM - 1 {
	case 0, 4:
		goto B
	default:
		goto b
	}
i:
	if V != 12 {
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if bC != 61 {
		goto b
	}
	Fn3067(m, l0)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	C = Fn3066(m, l0)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if C == 0 {
		goto C
	}
	bH = *(*int32)(unsafe.Add(a, uint32(C)+56))
	if bH != 10 {
		i = C
		j = B
		goto e
	}
	Fn3067(m, l0)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	W = Fn3066(m, l0)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if W != 0 {
		i = W
		j = B
		goto e
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l0)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+52))
	return bL
c:
	bp = *(*int32)(unsafe.Add(a, uint32(d)+56))
	switch bp - 12 {
	case 0:
		goto D
	default:
		goto b
	case 10:
		goto g
	}
E:
	Fn3067(m, l0)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	n = Fn3066(m, l0)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if n == 0 {
		goto F
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)+56))
	if Q != 1 {
		goto G
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cg
	*(*int64)(unsafe.Add(a, uint32(w))) = 0
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	R = Fn3111(m, n, w, be)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if R != 0 {
		e = R
		goto d
	}
	Fn3067(m, l0)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	x = Fn3066(m, l0)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if x == 0 {
		goto H
	}
	bk = *(*int32)(unsafe.Add(a, uint32(x)+56))
	if bk != 10 {
		d = x
		goto c
	}
	Fn3067(m, l0)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	S = Fn3066(m, l0)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if S != 0 {
		d = S
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+52))
	return bo
I:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+52))
	return a8
q:
	*(*int32)(unsafe.Add(a, uint32(b))) = 5
	w = b + 8
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	O = Fn3111(m, s, w, aV)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if O != 0 {
		e = O
		goto d
	}
	Fn3067(m, l0)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	f = Fn3066(m, l0)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if f == 0 {
		goto J
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+56))
	switch a1 - 10 {
	case 0:
		goto K
	default:
		d = f
		goto c
	case 2:
		goto L
	}
r:
	aw = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if aw != 124 {
		goto b
	}
	Fn3067(m, l0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	t = Fn3066(m, l0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if t == 0 {
		goto M
	}
	aB = *(*int32)(unsafe.Add(a, uint32(t)+56))
	if aB != 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 5
	K = 2
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	u = Fn2981(m, aD, K)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	if u == 0 {
		e = K
		goto d
	}
	aF = 42
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(aF)
	aG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(aG)+1)) = uint8(aH)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	L = Fn3111(m, t, b+8, aJ)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if L != 0 {
		e = L
		goto d
	}
	Fn3067(m, l0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	v = Fn3066(m, l0)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if v == 0 {
		goto N
	}
	aP = *(*int32)(unsafe.Add(a, uint32(v)+56))
	if aP != 10 {
		d = v
		goto c
	}
	Fn3067(m, l0)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	N = Fn3066(m, l0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if N != 0 {
		d = N
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+52))
	return aT
o:
	Fn3067(m, l0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	r = Fn3066(m, l0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if r == 0 {
		goto I
	}
	av = *(*int32)(unsafe.Add(a, uint32(r)+56))
	s = r
	J = av
	goto p
M:
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+52))
	return aA
N:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+52))
	return aO
J:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+52))
	return a0
L:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if a6 == 124 {
		goto E
	}
	d = f
	goto c
K:
	Fn3067(m, l0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	P = Fn3066(m, l0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if P != 0 {
		d = P
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+52))
	return a5
F:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+52))
	return bc
G:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	U = n
	B = b + 24
	V = Q
	goto i
H:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+52))
	return bj
D:
	g = b + 24
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	switch y - 36 {
	case 0:
		goto O
	case 1, 2, 3, 4, 5, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24:
		goto b
	case 6:
		goto P
	case 25:
		goto Q
	default:
	}
	switch y - 124 {
	case 0:
		goto R
	case 1:
		goto b
	case 2:
		h = 1
		goto f
	default:
	}
	if y != 94 {
		goto b
	}
	h = 3
f:
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	Fn3067(m, l0)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	A = Fn3066(m, l0)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if A == 0 {
		goto w
	}
	bB = *(*int32)(unsafe.Add(a, uint32(A)+56))
	U = A
	B = g
	V = bB
	goto i
R:
	h = 2
	goto f
Q:
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	Fn3067(m, l0)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	z = Fn3066(m, l0)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if z == 0 {
		goto S
	}
	bu = *(*int32)(unsafe.Add(a, uint32(z)+56))
	if bu != 10 {
		i = z
		j = g
		goto e
	}
	Fn3067(m, l0)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	T = Fn3066(m, l0)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if T != 0 {
		i = T
		j = g
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+52))
	return by
P:
	h = 5
	goto f
O:
	h = 4
	goto f
S:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+52))
	return bt
C:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+52))
	return bG
B:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	X = Fn3111(m, i, j+8, bO)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if X != 0 {
		e = X
		goto d
	}
	Fn3067(m, l0)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	D = Fn3066(m, l0)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if D == 0 {
		goto T
	}
	Y = *(*int32)(unsafe.Add(a, uint32(D)+56))
	if Y == 10 {
		goto U
	}
	Z = D
	F = Y
V:
	if F == 22 {
		goto g
	}
	aa = 1
	if F != aa {
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	switch bY - 105 {
	case 0:
		ab = aa
		goto j
	default:
		goto b
	case 10:
		goto W
	}
T:
	bS = *(*int32)(unsafe.Add(a, uint32(l0)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+52))
	return bT
U:
	Fn3067(m, l0)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	E = Fn3066(m, l0)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if E == 0 {
		goto v
	}
	bW = *(*int32)(unsafe.Add(a, uint32(E)+56))
	Z = E
	F = bW
	goto V
j:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ab
	Fn3067(m, l0)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	ac = Fn3066(m, l0)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if ac == 0 {
		goto X
	}
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	if ad == 10 {
		goto Y
	}
	af = ad
Z:
	if af != 22 {
		goto b
	}
	goto g
W:
	ab = 2
	goto j
X:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+52))
	return b2
Y:
	Fn3067(m, l0)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	ae = Fn3066(m, l0)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if ae == 0 {
		goto u
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(ae)+56))
	af = b5
	goto Z
x:
	if ah != 1 {
		goto A
	}
	G = k&-261633 | 512
	goto h
y:
	aj = ai
	goto z
}
func Fn3104(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a5, f, h, c, J, p, j, aj, K, ak, q, a6, al, am, a7, an int32
	var r, ao, L, ap, s, a8, aq, ar, a9, N, ba, t, bb, O, as, at int32
	var g, e, P, au, av, u, aw, Q, ax, ay, i, az, v, aA, aB, aC int32
	var aD, R, S, T, b, w, aE, k, aF, U, aG, x, bc, aH, aI, bd int32
	var aJ, y, aK, V, aL, z, be, aM, W, bf, bg, bh, aN, X, A, Y int32
	var B, aO, Z, aP, C, bi, aQ, aR, bj, aS, D, aT, aa, aU, E, bk int32
	var aV, ab, bl, bm, bn, ac, F, ad, ae, n, o, l, bo, aW, af, ag int32
	var aX, G, bp, aY, aZ, bq, a0, H, a1, ah, a2, I, br, a3, a4, bs int32
	var ai, bt, d int32
	a5 = m.G0
	f = a5 - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 8
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l2
	if uint32(l3) <= uint32(l2) {
		goto h
	}
	h = l2
	c = l2
e:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if J != 92 {
		goto i
	}
	t = h + 1
	if uint32(l3) <= uint32(t) {
		n = t
		o = c
		goto d
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	O = t
	as = bb
j:
	if base.I32_extend8_s(as) < 0 {
		goto k
	}
	ae = O + 1
	if uint32(ae) < uint32(l3) {
		h = ae
		goto e
	}
	n = ae
	o = c
d:
	l = n - o
	if l <= 0 {
		goto l
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(aW-af) <= uint32(l) {
		goto m
	}
	aZ = af
n:
	if l != 0 {
		goto o
	}
p:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	a0 = bq + l
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = a0
	H = a0
q:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint32(a1) <= uint32(H) {
		goto r
	}
	a4 = H
s:
	bs = 0
	*(*uint8)(unsafe.Add(a, uint32(a4))) = uint8(bs)
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = ai
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ai
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = bt - ai
	d = n
b:
	m.G0 = f + 16
	return d
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	d = 0
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	d = 0
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	d = 0
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	d = 0
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	d = 0
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	d = 0
	goto b
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	d = 0
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	d = 0
	goto b
h:
	n = l2
	o = l2
	goto d
i:
	if J != 41 {
		O = h
		as = J
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	j = h - c
	if 0 < j {
		goto B
	}
	r = p
C:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint32(ao) <= uint32(r) {
		goto D
	}
	ar = r
E:
	a9 = 0
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(a9)
	N = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = N
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = N
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = ba - N
	d = h + 1
	goto b
B:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint32(aj-p) <= uint32(j) {
		goto F
	}
	am = p
G:
	if j != 0 {
		goto H
	}
I:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	an = a7 + j
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = an
	r = an
	goto C
F:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ak = j + (aj - K) + 1024
	q = Fn3530(m, K, ak)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto c
	}
	if q == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = q + ak
	al = q + (p - K)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = al
	am = al
	goto G
c:
	return 0
H:
	base.MemoryCopy(m, am, c, j)
	goto I
D:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ap = ao - L + 1024
	s = Fn3530(m, L, ap)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto c
	}
	if s == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = s + ap
	aq = s + (r - L)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aq
	ar = aq
	goto E
k:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = O
	at = f + 12
	g = *(*int32)(unsafe.Add(a, uint32(at)))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if uint32(e) <= 223 {
		goto J
	}
	if uint32(e) <= 239 {
		goto K
	}
	i = 2097151
	if 244 < uint32(e) {
		b = i
		goto a
	}
	az = g + 3
	if uint32(l3) <= uint32(az) {
		b = i
		goto a
	}
	v = int32(*(*int8)(unsafe.Add(a, uint32(g)+1)))
	switch e - 240 {
	case 0:
		goto L
	default:
	case 4:
		goto M
	}
	if -65 < v {
		b = i
		goto a
	}
f:
	aA = int32(*(*int8)(unsafe.Add(a, uint32(g)+2)))
	if -65 < aA {
		b = i
		goto a
	}
	aB = int32(*(*int8)(unsafe.Add(a, uint32(az))))
	if -65 < aB {
		b = i
		goto a
	}
	aC = 6
	aD = 63
	R = aB
	S = 4
	T = (e<<(uint(aC)%32)&448|v&aD)<<12 | aA&aD<<(uint(aC)%32)
g:
	*(*int32)(unsafe.Add(a, uint32(at))) = S + g
	b = T | R&63
a:
	if b == 2097151 {
		goto N
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if b&2095104 != 55296 {
		F = X
		ad = c
		goto O
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Y = X - c
	if 4 <= Y {
		goto P
	}
	D = A
Q:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint32(aT-D) <= 3 {
		goto R
	}
	ab = D
S:
	bl = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	*(*uint8)(unsafe.Add(a, uint32(ab)+2)) = uint8(bl)
	bm = int32(*(*uint16)(unsafe.Add(a, _consts[33])))
	*(*uint16)(unsafe.Add(a, uint32(ab))) = uint16(bm)
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bn + 3
	ac = X
T:
	F = ac
	ad = ac
O:
	if uint32(F) < uint32(l3) {
		h = F
		c = ad
		goto e
	}
	n = F
	o = ad
	goto d
J:
	P = 2097151
	if uint32(e) < 194 {
		b = P
		goto a
	}
	au = g + 1
	if uint32(l3) <= uint32(au) {
		b = P
		goto a
	}
	av = int32(*(*int8)(unsafe.Add(a, uint32(au))))
	if -65 < av {
		b = P
		goto a
	}
	R = av
	S = 2
	T = e << 6 & 1984
	goto g
K:
	u = 2097151
	aw = g + 2
	if uint32(l3) <= uint32(aw) {
		b = u
		goto a
	}
	Q = int32(*(*int8)(unsafe.Add(a, uint32(g)+1)))
	if e == 224 {
		goto U
	}
	if -65 < Q {
		b = u
		goto a
	}
V:
	ax = int32(*(*int8)(unsafe.Add(a, uint32(aw))))
	if -65 < ax {
		b = u
		goto a
	}
	ay = 6
	R = ax
	S = 3
	T = (e<<(uint(ay)%32)&960 | Q&63) << (uint(ay) % 32)
	goto g
U:
	if 224 <= uint32((Q - -64)&255) {
		goto V
	}
	b = u
	goto a
M:
	if v <= -113 {
		goto f
	}
	b = i
	goto a
L:
	if 208 <= uint32((v - -64)&255) {
		goto f
	}
	b = i
	goto a
N:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+12))
	k = aE - c
	if 0 < k {
		goto W
	}
	y = w
X:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint32(aK-y) <= 3 {
		goto Y
	}
	W = y
Z:
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	*(*uint8)(unsafe.Add(a, uint32(W)+2)) = uint8(bf)
	bg = int32(*(*uint16)(unsafe.Add(a, _consts[33])))
	*(*uint16)(unsafe.Add(a, uint32(W))) = uint16(bg)
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bh + 3
	aN = aE + 1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aN
	ac = aN
	goto T
W:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint32(aF-w) <= uint32(k) {
		goto aa
	}
	aI = w
ab:
	if k != 0 {
		goto ac
	}
ad:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aJ = bd + k
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aJ
	y = aJ
	goto X
aa:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aG = k + (aF - U) + 1024
	x = Fn3530(m, U, aG)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto c
	}
	if x == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = x + aG
	aH = x + (w - U)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aH
	aI = aH
	goto ab
ac:
	base.MemoryCopy(m, aI, c, k)
	goto ad
Y:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aL = aK - V + 1027
	z = Fn3530(m, V, aL)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto c
	}
	if z == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = z + aL
	aM = z + (y - V)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aM
	W = aM
	goto Z
P:
	B = Y - 3
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint32(aO-A) <= uint32(B) {
		goto ae
	}
	aR = A
af:
	if B != 0 {
		goto ag
	}
ah:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aS = bj + B
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aS
	D = aS
	goto Q
ae:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aP = Y + (aO - Z) + 1021
	C = Fn3530(m, Z, aP)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto c
	}
	if C == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = C + aP
	aQ = C + (A - Z)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aQ
	aR = aQ
	goto af
ag:
	base.MemoryCopy(m, aR, c, B)
	goto ah
R:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aU = aT - aa + 1027
	E = Fn3530(m, aa, aU)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto c
	}
	if E == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = E
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = E + aU
	aV = E + (D - aa)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aV
	ab = aV
	goto S
l:
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	H = bo
	goto q
m:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aX = l + (aW - ag) + 1024
	G = Fn3530(m, ag, aX)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto c
	}
	if G == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = G + aX
	aY = G + (af - ag)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aY
	aZ = aY
	goto n
o:
	base.MemoryCopy(m, aZ, o, l)
	goto p
r:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	a2 = a1 - ah + 1024
	I = Fn3530(m, ah, a2)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto c
	}
	if I == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = I
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = I + a2
	a3 = I + (H - ah)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = a3
	a4 = a3
	goto s
}
func Fn3619(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var cJ, L, cK, a7, cL, cM, cN, cO, cP, cQ, g, j, e, N, d, a8 int32
	var O, a9, cR, ba, cS, V, bb, cT, cU, bc, bd, be, am, bf, c, h int32
	var b, P, cV, cW, bg, an, bh, bi, cX, bj, cY, ao, Q, cZ, ap, aq int32
	var ar, bk, bl, bm, as, bn, at, bo, au, c0, k, bp, p, av, q, bq int32
	var br, bs, D, aw, W, c1, E, bt, c2, c3, bu, c4, bv, ax, ay, az int32
	var aA, bw, c5, aB, bx, aC, y, R, c6, c7, by, bz, c8, c9, bA, F int32
	var i, da, bB, aD, X, db, bC, aE, aF, bD, bE, bF, bG, dc, bH, dd int32
	var bI, bJ, aG, Y, de, bK, r, df, aH, aI, aJ, bL, bM, bN, aK, bO int32
	var aL, Z, dg, l, aa, s, aM, t, bP, bQ, ab, bR, dh, bS, aN, bT int32
	var bU, bV, bW, aO, z, aP, ac, bX, di, G, dj, bY, dk, dl, bZ, b0 int32
	var A, S, dm, dn, b1, do, dp, b2, H, aQ, aR, b3, ad, b4, T, b5 int32
	var dq, b6, dr, b7, ae, ds, dt, b8, b9, ca, af, aS, u, du, cb, aT int32
	var ag, dv, cc, aU, aV, cd, ce, cf, cg, dw, ch, dx, ci, cj, aW, ah int32
	var dy, ck, v, dz, aX, aY, aZ, cl, cm, cn, a0, co, a1, ai, dA, n int32
	var aj, w, a2, x, cp, cq, ak, cr, dB, cs, a3, ct, cu, cv, cw, a4 int32
	var B, a5, al, cx, dC, I, dD, cy, dE, dF, cz, cA, C, U, dG, dH int32
	var cB, dI, dJ, cC, J, o, K, cD, a6, cE, dK, cF, cG, f, cH, dL int32
	var cI, dM int32
	cJ = m.G0
	L = cJ - 16
	m.G0 = L
	cK = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 5 <= uint32(cK-21) {
		goto v
	}
	g = l1
	j = l0
w:
	e = j + 16
	N = *(*int32)(unsafe.Add(a, uint32(j)+12))
	d = e + N
	if l3 < 0 {
		goto x
	}
	if l3 != 0 {
		goto y
	}
	am = e
z:
	if uint32(d) < uint32(am) {
		goto A
	}
	bf = am
B:
	c = bf
C:
	h = -1
	b = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(N) < uint32(b) {
		f = h
		goto a
	}
	if l4 == 0 {
		goto D
	}
	i = g + 16
	if 0 <= l3 {
		goto E
	}
	if b == 0 {
		af = c
		goto k
	}
	aQ = i
	aR = b
F:
	b3 = int32(*(*int8)(unsafe.Add(a, uint32(aQ))))
	ad = aR - base.B2i32(b3 < -64)
	b4 = aQ + 1
	if uint32(b4) < uint32(b+i) {
		aQ = b4
		aR = ad
		goto F
	}
	if ad < 0 {
		goto G
	}
	if ad == 0 {
		af = c
		goto k
	}
	dr = *(*int32)(unsafe.Add(a, _consts[34]))
	b7 = aR - base.B2i32(b3 < -64) + 1
	ae = c
H:
	if uint32(d) <= uint32(ae) {
		goto g
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(dr+ds))))
	b8 = ae + dt
	b9 = 1
	ca = b7 - b9
	if b9 < ca {
		b7 = ca
		ae = b8
		goto H
	}
	af = b8
k:
	if uint32(d) < uint32(af) {
		goto I
	}
	aS = af
J:
	if aS != 0 {
		u = aS
		goto l
	}
g:
	u = d
l:
	switch b {
	case 0:
		o = u
		goto b
	case 1:
		goto K
	default:
	}
	aV = u - e
	cd = 0
	if cd < aV {
		goto L
	}
	ce = cd
M:
	if uint32(ce) < uint32(b) {
		f = h
		goto a
	}
	if base.B2i32(1023 < aV)&base.B2i32(3 <= uint32(b)) == 0 {
		goto N
	}
	ai = 0
	dA = m.G0
	n = dA - 1024
	m.G0 = n
	aj = b - 1
	if uint32(u-e) <= uint32(aj) {
		J = ai
		goto c
	}
	w = b + 1
	a2 = -1024
O:
	x = a2 + n
	*(*int32)(unsafe.Add(a, uint32(x+1052))) = w
	*(*int32)(unsafe.Add(a, uint32(x+1048))) = w
	*(*int32)(unsafe.Add(a, uint32(x+1044))) = w
	*(*int32)(unsafe.Add(a, uint32(x+1040))) = w
	*(*int32)(unsafe.Add(a, uint32(x+1036))) = w
	*(*int32)(unsafe.Add(a, uint32(x+1032))) = w
	*(*int32)(unsafe.Add(a, uint32(x+1028))) = w
	*(*int32)(unsafe.Add(a, uint32(x+1024))) = w
	cp = a2 + 32
	if cp != 0 {
		a2 = cp
		goto O
	}
	if aj < 0 {
		goto m
	}
	cq = b & 3
	if cq != 0 {
		goto P
	}
	cu = b
	cv = aj
Q:
	if uint32(aj) < 3 {
		goto m
	}
	a4 = cu
	a5 = cv - 3
	cw = a4
	B = a5
R:
	al = i + B
	cx = 3
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(al+cx))))
	I = 2
	*(*int32)(unsafe.Add(a, uint32(n+dC<<(uint(I)%32)))) = cw
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(al+I))))
	*(*int32)(unsafe.Add(a, uint32(n+dD<<(uint(I)%32)))) = B + cx
	cy = 1
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(al+cy))))
	*(*int32)(unsafe.Add(a, uint32(n+dE<<(uint(I)%32)))) = B + I
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	*(*int32)(unsafe.Add(a, uint32(n+dF<<(uint(I)%32)))) = B + cy
	cz = B - 4
	if cz != -4 {
		a4 = B
		a5 = cz
		cw = a4
		B = a5
		goto R
	}
m:
	cA = u - b
	if uint32(cA) < uint32(e) {
		J = ai
		goto c
	}
	C = cA
S:
	U = 0
T:
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(i+U))))
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(U+C))))
	if dG != dH {
		goto U
	}
	cB = U + 1
	if b != cB {
		U = cB
		goto T
	}
	J = C
c:
	m.G0 = n + 1024
	o = J
b:
	if o == 0 {
		f = h
		goto a
	}
	K = o
f:
	cD = K - e
	if cD == 0 {
		goto V
	}
	a6 = e
	cE = cD
W:
	dK = int32(*(*int8)(unsafe.Add(a, uint32(a6))))
	cF = cE - base.B2i32(dK < -64)
	cG = a6 + 1
	if uint32(cG) < uint32(K) {
		a6 = cG
		cE = cF
		goto W
	}
	f = cF
a:
	if l0 == j {
		goto h
	}
	cH = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if cH&64 != 0 {
		goto h
	}
	if cH&128 != 0 {
		goto X
	}
	Fn9438(m, j)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto i
	}
h:
	if l1 == g {
		goto j
	}
	cI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if cI&64 != 0 {
		goto j
	}
	if cI&128 != 0 {
		goto Y
	}
	Fn9438(m, g)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto i
	}
j:
	m.G0 = L + 16
	return f
v:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = a7
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cM = Fn3931(m, l0+16, cL, l2, 22730240, a7, 4, L+12)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto i
	}
	cO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cP = Fn3931(m, l1+16, cO, l2, 22730240, 0, 4, L+12)
	a = m.M
	cQ = m.ExcPending
	if cQ == 0 {
		g = cP
		j = cM
		goto w
	}
i:
	return 0
x:
	a8 = -16
	if N <= 0 {
		f = a8
		goto a
	}
	O = N
	a9 = l3
Z:
	cR = int32(*(*int8)(unsafe.Add(a, uint32(O+(j+15)))))
	ba = a9 + base.B2i32(-65 < cR)
	if !(ba < 0) {
		c = O + j + 15
		goto C
	}
	if 18 <= O+16 {
		O = O - 1
		a9 = ba
		goto Z
	}
	f = a8
	goto a
y:
	cS = *(*int32)(unsafe.Add(a, _consts[34]))
	V = e
	bb = l3 + 1
aa:
	if uint32(d) <= uint32(V) {
		goto ab
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(cS+cT))))
	bc = V + cU
	bd = 1
	be = bb - bd
	if bd < be {
		V = bc
		bb = be
		goto aa
	}
	am = bc
	goto z
ab:
	f = -16
	goto a
A:
	bf = d
	goto B
D:
	P = g + 16
	switch b {
	case 0:
		o = c
		goto b
	case 1:
		goto ac
	default:
	}
	bg = d - c
	if uint32(bg) < uint32(b) {
		f = h
		goto a
	}
	if base.B2i32(1023 < uint32(bg))&base.B2i32(9 <= uint32(b)) == 0 {
		goto ad
	}
	au = 0
	c0 = m.G0
	k = c0 - 1024
	m.G0 = k
	bp = b - 1
	if uint32(d-c) <= uint32(bp) {
		goto ae
	}
	p = b + 1
	av = -1024
af:
	q = k + av
	*(*int32)(unsafe.Add(a, uint32(q+1052))) = p
	*(*int32)(unsafe.Add(a, uint32(q+1048))) = p
	*(*int32)(unsafe.Add(a, uint32(q+1044))) = p
	*(*int32)(unsafe.Add(a, uint32(q+1040))) = p
	*(*int32)(unsafe.Add(a, uint32(q+1036))) = p
	*(*int32)(unsafe.Add(a, uint32(q+1032))) = p
	*(*int32)(unsafe.Add(a, uint32(q+1028))) = p
	*(*int32)(unsafe.Add(a, uint32(q+1024))) = p
	bq = av + 32
	if bq != 0 {
		av = bq
		goto af
	}
	br = 3
	bs = b & br
	if uint32(br) <= uint32(bp) {
		goto ag
	}
	ay = au
ah:
	az = b - ay
	aA = P + ay
	bw = bs
ai:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	*(*int32)(unsafe.Add(a, uint32(k+c5<<2))) = az
	aB = 1
	bx = bw - aB
	if bx != 0 {
		az = az - aB
		aA = aA + aB
		bw = bx
		goto ai
	}
aj:
	aC = d - b
	if uint32(aC) < uint32(c) {
		goto ak
	}
	y = c
al:
	R = 0
am:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(P+R))))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(y+R))))
	if c6 != c7 {
		goto an
	}
	by = R + 1
	if b != by {
		R = by
		goto am
	}
	F = y
d:
	m.G0 = k + 1024
	o = F
	goto b
ac:
	cV = int32(*(*int8)(unsafe.Add(a, uint32(P))))
	cW = Fn27941(m, c, cV, d-c)
	a = m.M
	o = cW
	goto b
ad:
	an = d - b
	if uint32(an) < uint32(c) {
		f = h
		goto a
	}
	bh = b - 2
	bi = 1
	cX = int32(*(*int8)(unsafe.Add(a, uint32(g)+16)))
	bj = b - bi
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(P+bj))))
	ao = c
ao:
	Q = Fn27941(m, ao, cX, an+bi-ao)
	a = m.M
	if Q == 0 {
		f = h
		goto a
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(Q+bj))))
	if cZ == cY {
		goto ap
	}
aq:
	bo = Q + 1
	if uint32(bo) <= uint32(an) {
		ao = bo
		goto ao
	}
	f = h
	goto a
ap:
	ap = 0
	if bh == ap {
		at = ap
		goto n
	}
	aq = g + 17
	ar = Q + 1
	bk = bh
ar:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if bl == bm {
		goto as
	}
	at = bl - bm
n:
	if at == 0 {
		K = Q
		goto f
	}
	goto aq
as:
	as = 1
	bn = bk - as
	if bn != 0 {
		aq = aq + as
		ar = ar + as
		bk = bn
		goto ar
	}
	at = ap
	goto n
ae:
	F = au
	goto d
ag:
	D = b
	aw = au
at:
	W = P + aw
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	E = 2
	*(*int32)(unsafe.Add(a, uint32(k+c1<<(uint(E)%32)))) = D
	bt = 1
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(W+bt))))
	*(*int32)(unsafe.Add(a, uint32(k+c2<<(uint(E)%32)))) = D - bt
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(W+E))))
	*(*int32)(unsafe.Add(a, uint32(k+c3<<(uint(E)%32)))) = D - E
	bu = 3
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(W+bu))))
	*(*int32)(unsafe.Add(a, uint32(k+c4<<(uint(E)%32)))) = D - bu
	bv = 4
	ax = aw + bv
	if b&-4 != ax {
		D = D - bv
		aw = ax
		goto at
	}
	if bs == 0 {
		goto aj
	}
	ay = ax
	goto ah
ak:
	F = 0
	goto d
au:
	F = bz
	goto d
an:
	if b == R {
		goto av
	}
	bz = 0
	if y == aC {
		F = bz
		goto d
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(y+b))))
	c9 = *(*int32)(unsafe.Add(a, uint32(k+c8<<2)))
	bA = y + c9
	if uint32(bA) <= uint32(aC) {
		y = bA
		goto al
	}
	goto au
av:
	F = y
	goto d
E:
	switch b {
	case 0:
		K = d
		goto f
	case 1:
		goto aw
	default:
	}
	aF = d - c
	bD = 0
	if bD < aF {
		goto ax
	}
	bE = bD
ay:
	if uint32(bE) < uint32(b) {
		f = h
		goto a
	}
	if base.B2i32(1023 < aF)&base.B2i32(3 <= uint32(b)) == 0 {
		goto az
	}
	Z = 0
	dg = m.G0
	l = dg - 1024
	m.G0 = l
	aa = b - 1
	if uint32(d-c) <= uint32(aa) {
		H = Z
		goto e
	}
	s = b + 1
	aM = -1024
aA:
	t = aM + l
	*(*int32)(unsafe.Add(a, uint32(t+1052))) = s
	*(*int32)(unsafe.Add(a, uint32(t+1048))) = s
	*(*int32)(unsafe.Add(a, uint32(t+1044))) = s
	*(*int32)(unsafe.Add(a, uint32(t+1040))) = s
	*(*int32)(unsafe.Add(a, uint32(t+1036))) = s
	*(*int32)(unsafe.Add(a, uint32(t+1032))) = s
	*(*int32)(unsafe.Add(a, uint32(t+1028))) = s
	*(*int32)(unsafe.Add(a, uint32(t+1024))) = s
	bP = aM + 32
	if bP != 0 {
		aM = bP
		goto aA
	}
	if aa < 0 {
		goto o
	}
	bQ = b & 3
	if bQ != 0 {
		goto aB
	}
	bU = b
	bV = aa
aC:
	if uint32(aa) < 3 {
		goto o
	}
	aO = bU
	aP = bV - 3
	bW = aO
	z = aP
aD:
	ac = i + z
	bX = 3
	di = int32(*(*uint8)(unsafe.Add(a, uint32(ac+bX))))
	G = 2
	*(*int32)(unsafe.Add(a, uint32(l+di<<(uint(G)%32)))) = bW
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(ac+G))))
	*(*int32)(unsafe.Add(a, uint32(l+dj<<(uint(G)%32)))) = z + bX
	bY = 1
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(ac+bY))))
	*(*int32)(unsafe.Add(a, uint32(l+dk<<(uint(G)%32)))) = z + G
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	*(*int32)(unsafe.Add(a, uint32(l+dl<<(uint(G)%32)))) = z + bY
	bZ = z - 4
	if bZ != -4 {
		aO = z
		aP = bZ
		bW = aO
		z = aP
		goto aD
	}
o:
	b0 = d - b
	if uint32(b0) < uint32(c) {
		H = Z
		goto e
	}
	A = b0
aE:
	S = 0
aF:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(i+S))))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(S+A))))
	if dm != dn {
		goto aG
	}
	b1 = S + 1
	if b != b1 {
		S = b1
		goto aF
	}
	H = A
e:
	m.G0 = l + 1024
	o = H
	goto b
aw:
	da = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	bB = d - c
	aD = 0
	if bB == aD {
		aE = aD
		goto p
	}
	X = bB
aH:
	db = int32(*(*uint8)(unsafe.Add(a, uint32(X+(c-1)))))
	if da&255 != db {
		goto aI
	}
	aE = c + X - 1
p:
	o = aE
	goto b
aI:
	bC = X - 1
	if bC != 0 {
		X = bC
		goto aH
	}
	aE = aD
	goto p
ax:
	bE = aF
	goto ay
az:
	bF = 1
	bG = b - 2
	dc = int32(*(*int8)(unsafe.Add(a, uint32(g)+16)))
	bH = b - bF
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(i+bH))))
	bI = d - b
aJ:
	bJ = bI + (bF - c)
	aG = 0
	if bJ == aG {
		r = aG
		goto q
	}
	Y = bJ
aK:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(Y+(c-1)))))
	if dc&255 != de {
		goto aL
	}
	r = c + Y - 1
q:
	if r == 0 {
		f = h
		goto a
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(r+bH))))
	if df == dd {
		goto aM
	}
aN:
	if uint32(c) <= uint32(r) {
		bI = r - 1
		goto aJ
	}
	f = h
	goto a
aL:
	bK = Y - 1
	if bK != 0 {
		Y = bK
		goto aK
	}
	r = aG
	goto q
aM:
	aH = 0
	if bG == aH {
		aL = aH
		goto r
	}
	aI = g + 17
	aJ = r + 1
	bL = bG
aO:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if bM == bN {
		goto aP
	}
	aL = bM - bN
r:
	if aL == 0 {
		K = r
		goto f
	}
	goto aN
aP:
	aK = 1
	bO = bL - aK
	if bO != 0 {
		aI = aI + aK
		aJ = aJ + aK
		bL = bO
		goto aO
	}
	aL = aH
	goto r
aB:
	ab = b
	bR = bQ
aQ:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(ab+(i-1)))))
	*(*int32)(unsafe.Add(a, uint32(l+dh<<2))) = ab
	bS = 1
	aN = ab - bS
	bT = bR - bS
	if bT != 0 {
		ab = aN
		bR = bT
		goto aQ
	}
	bU = aN
	bV = aN - 1
	goto aC
aR:
	H = Z
	goto e
aG:
	if b == S {
		goto aS
	}
	if c == A {
		H = Z
		goto e
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(A-1))))
	dp = *(*int32)(unsafe.Add(a, uint32(l+do<<2)))
	b2 = A - dp
	if uint32(c) <= uint32(b2) {
		A = b2
		goto aE
	}
	goto aR
aS:
	H = A
	goto e
G:
	if uint32(d) <= uint32(c) {
		goto g
	}
	T = j + N + 15
	b5 = ad
aT:
	dq = int32(*(*int8)(unsafe.Add(a, uint32(T))))
	b6 = b5 + base.B2i32(-65 < dq)
	if 0 <= b6 {
		u = T
		goto l
	}
	if base.B2i32(uint32(T) <= uint32(c)) == 0 {
		T = T - 1
		b5 = b6
		goto aT
	}
	goto g
I:
	aS = d
	goto J
K:
	du = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	cb = u - e
	aT = 0
	if cb == aT {
		aU = aT
		goto s
	}
	ag = cb
aU:
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(ag+(e-1)))))
	if du&255 != dv {
		goto aV
	}
	aU = e + ag - 1
s:
	o = aU
	goto b
aV:
	cc = ag - 1
	if cc != 0 {
		ag = cc
		goto aU
	}
	aU = aT
	goto s
L:
	ce = aV
	goto M
N:
	cf = 1
	cg = b - 2
	dw = int32(*(*int8)(unsafe.Add(a, uint32(g)+16)))
	ch = b - cf
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(i+ch))))
	ci = u - b
aW:
	cj = cf - e + ci
	aW = 0
	if cj == aW {
		v = aW
		goto t
	}
	ah = cj
aX:
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(ah+(e-1)))))
	if dw&255 != dy {
		goto aY
	}
	v = e + ah - 1
t:
	if v == 0 {
		f = h
		goto a
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(v+ch))))
	if dz == dx {
		goto aZ
	}
a0:
	if uint32(e) <= uint32(v) {
		ci = v - 1
		goto aW
	}
	f = h
	goto a
aY:
	ck = ah - 1
	if ck != 0 {
		ah = ck
		goto aX
	}
	v = aW
	goto t
aZ:
	aX = 0
	if cg == aX {
		a1 = aX
		goto u
	}
	aY = g + 17
	aZ = v + 1
	cl = cg
a1:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if cm == cn {
		goto a2
	}
	a1 = cm - cn
u:
	if a1 == 0 {
		K = v
		goto f
	}
	goto a0
a2:
	a0 = 1
	co = cl - a0
	if co != 0 {
		aY = aY + a0
		aZ = aZ + a0
		cl = co
		goto a1
	}
	a1 = aX
	goto u
P:
	ak = b
	cr = cq
a3:
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(ak+(i-1)))))
	*(*int32)(unsafe.Add(a, uint32(n+dB<<2))) = ak
	cs = 1
	a3 = ak - cs
	ct = cr - cs
	if ct != 0 {
		ak = a3
		cr = ct
		goto a3
	}
	cu = a3
	cv = a3 - 1
	goto Q
a4:
	J = ai
	goto c
U:
	if b == U {
		goto a5
	}
	if e == C {
		J = ai
		goto c
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(C-1))))
	dJ = *(*int32)(unsafe.Add(a, uint32(n+dI<<2)))
	cC = C - dJ
	if uint32(e) <= uint32(cC) {
		C = cC
		goto S
	}
	goto a4
a5:
	J = C
	goto c
V:
	f = 0
	goto a
X:
	Fn27978(m, j)
	a = m.M
	goto h
Y:
	Fn27978(m, g)
	a = m.M
	goto j
}
func Fn4678(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Q, at, c, l, au, n, av, o, e, aw, ax, p, ay, R, az, B int32
	var C, S, T, U, q, V, r, W, aA, D, aB, aC, aD, s, aE, X int32
	var aF, aG, Y, t, aH, aI, aJ, u, i, aK, aL, E, aM, aN, aO, aP int32
	var Z, aQ, F, aR, aS, aT, aU, aa, aV, d, aW, aX, aY, aZ, a0, a1 int32
	var a2, f, ab, a3, a4, a5, ac, a6, a7, a8, v, a9, G, ba, b, bb int32
	var bc, ad, bd, be, bf, bg, w, g, bh, bi, H, bj, ae, af, bk, bl int32
	var I, ag, J, bm, K, bn, bo, ah, bp, ai, aj, ak, al, bq, br, bs int32
	var bt, bu, bv, L, bw, N, bx, O, by, bz, bA, am, x, bB, an, ao int32
	var bC, y, bD, bE, ap, bF, bG, bH, P, bI, z, bJ, A, bK, h, j int32
	var bL, bM, aq, bN, k, bO, bP, bQ, ar, bR, as int32
	var bS, bT int64
	_, _, _ = bh, bn, by
	Q = 0
	at = m.G0
	c = at - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 512
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Q
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l-6) <= 4294967291 {
		goto l
	}
	o = l0 + 48
	e = *(*int32)(unsafe.Add(a, _consts[35]))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aw == 8 {
		goto m
	}
	D = e
n:
	if D == 0 {
		goto o
	}
	aC = *(*int32)(unsafe.Add(a, uint32(D)+4))
	Fn9525(m, 3, 1, aC+16, 0, o)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
l:
	Fn9524(m, 2, 5)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	n = 0
	Fn9525(m, 1, n, n, n, n)
	a = m.M
	av = m.ExcPending
	if av == 0 {
		goto b
	}
a:
	return
e:
	s = l0 - -64
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aE != 6 {
		goto p
	}
	Y = *(*int32)(unsafe.Add(a, uint32(s)))
	if Y != 0 {
		t = Y
		goto j
	}
	u = 0
q:
	if l == 2 {
		d = Q
		goto c
	}
	i = l0 + 80
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aK != 7 {
		goto r
	}
	if uint32(l) < 4 {
		d = i
		goto c
	}
	E = l0 + 96
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if aM == 4 {
		goto s
	}
	aO = Fn9548(m, E, c+12, 4)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO != 0 {
		goto k
	}
	Z = 0
	Fn9525(m, 9, 4, Z, Z, E)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto b
m:
	if e == 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	if p == e {
		goto e
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if ay&1 != 0 {
		goto t
	}
	U = p
u:
	q = *(*int32)(unsafe.Add(a, uint32(U)+8))
	V = base.B2i32(q == e)
	if q == e {
		r = V
		goto f
	}
	if q != 0 {
		U = q
		goto u
	}
	r = V
f:
	W = r
v:
	if W != 0 {
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, _consts[35]))
	D = aA
	goto n
t:
	R = *(*int32)(unsafe.Add(a, uint32(p)+272))
	if R == 0 {
		goto w
	}
	az = *(*int32)(unsafe.Add(a, uint32(p)+288))
	B = az
	C = R - 1
x:
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	T = base.B2i32(S == e)
	if S == e {
		r = T
		goto f
	}
	if C != 0 {
		B = B + 4
		C = C - 1
		goto x
	}
	r = T
	goto f
w:
	W = 0
	goto v
o:
	Fn9525(m, 9, 1, 0, 18, o)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
j:
	aH = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aI = Fn27955(m, t+16)
	a = m.M
	if aH == aI {
		u = t
		goto q
	}
	Fn9525(m, 9, 2, 0, 16, s)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
p:
	X = Fn9542(m, s, 2)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if X != 0 {
		t = X
		goto j
	}
	Fn9525(m, 9, 2, 0, 16, s)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
c:
	aW = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if aW == 0 {
		goto y
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aY&-7941 != 0 {
		goto z
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if a0&3 == 0 {
		goto A
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(o)))
	f = *(*int32)(unsafe.Add(a, uint32(a2-16)))
	if f == 0 {
		goto B
	}
	a4 = Fn4670(m, f)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 != 0 {
		goto C
	}
D:
	a7 = Fn11253(m)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = a7
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = 0
	ba = m.G0
	b = ba - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	if d == G {
		goto E
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+24))
	if bc == 0 {
		w = d
		g = G
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	ad = 1
	if v&4352 != 0 {
		w = d
		g = ad
		goto g
	}
	bd = Fn11253(m)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bd
	bf = Fn4667(m, f, u, d, b+16, v&14)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf == -1 {
		z = -1
		goto h
	}
	w = b + 16
	g = ad
g:
	bh = Fn11736(m, b+8, 14, 0)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(H)+12))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = 14
	ae = H + bj
	bS = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(ae)+16)) = bS
	bT = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(ae)+22)) = bT
	af = -1
	bk = Fn4672(m, b+8, f, u)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk != -1 {
		goto F
	}
	if g == 0 {
		h = af
		goto i
	}
	z = af
h:
	Fn11796(m, b+16)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	A = z
G:
	if v&2048 == 0 {
		h = A
		goto i
	}
	if A != 0 {
		h = A
		goto i
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c+4))) = bK
	k = 0
d:
	m.G0 = b + 32
	if k == -1 {
		goto H
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	if bP&8 == 0 {
		goto b
	}
	Fn11796(m, l1)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ar
	bR = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if bR&64 != 0 {
		goto I
	}
	as = 262
J:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = as
	goto b
r:
	Fn9525(m, 9, 3, 0, 6, i)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
k:
	if l != 5 {
		d = i
		goto c
	}
	F = l0 + 112
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if aR == 4 {
		goto K
	}
	aT = Fn9548(m, F, c+8, 5)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT != 0 {
		d = i
		goto c
	}
	aa = 0
	Fn9525(m, 9, 5, aa, aa, F)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto b
s:
	aN = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aN
	goto k
K:
	aS = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aS
	d = i
	goto c
y:
	Fn9538(m, 2)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto b
z:
	Fn9533(m, 4, 9095026, 0)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto b
A:
	Fn9533(m, 5, 9089417, 0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto b
B:
	ab = 0
	Fn11869(m, ab, 8915501, ab)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto b
C:
	ac = 0
	Fn8924(m, ac, 8, 8653862, ac)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto D
i:
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j == 0 {
		k = h
		goto d
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if bL&64 != 0 {
		k = h
		goto d
	}
	bM = *(*int32)(unsafe.Add(a, uint32(j)))
	aq = bM - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	if aq != 0 {
		k = h
		goto d
	}
	Fn9438(m, j)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	k = h
	goto d
E:
	w = 0
	g = G
	goto g
F:
	if g != 0 {
		goto L
	}
M:
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if L == 0 {
		goto N
	}
	bw = *(*int32)(unsafe.Add(a, uint32(L)+12))
	N = bw + 1
	bx = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(N) < uint32(bx) {
		am = L
		x = N
		goto O
	}
	O = N
P:
	by = Fn11736(m, b+8, O, 0)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	am = bA
	x = O
O:
	bB = 59
	*(*uint8)(unsafe.Add(a, uint32(am+x+15))) = uint8(bB)
	an = 0
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*uint8)(unsafe.Add(a, uint32(ao+x)+16)) = uint8(an)
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = x
	bC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	y = Fn27097(m, f, bC+16)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if y == 0 {
		goto Q
	}
	bE = *(*int32)(unsafe.Add(a, uint32(y)+28))
	ap = bE
R:
	if ap == 2 {
		goto S
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = bG
	Fn8924(m, 0, 8, 9268288, b)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	P = -1
T:
	Fn27076(m, y)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if g != 0 {
		z = P
		goto h
	}
	A = P
	goto G
L:
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if I == 0 {
		goto U
	}
	ag = *(*int32)(unsafe.Add(a, uint32(I)+12))
	J = ag + 7
	bm = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(J) < uint32(bm) {
		ai = I
		aj = J
		ak = ag
		goto V
	}
	K = J
W:
	bn = Fn11736(m, b+8, K, 0)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	ai = ah
	aj = K
	ak = bp
V:
	al = ai + ak
	bq = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(al)+19)) = bq
	br = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = aj
	bt = *(*int32)(unsafe.Add(a, uint32(w)))
	bu = Fn4675(m, f, b+8, bt, 1, 9294935, 5, v)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu != 0 {
		z = -1
		goto h
	}
	goto M
U:
	K = 7
	goto W
N:
	O = 1
	goto P
Q:
	ap = 7
	goto R
S:
	Fn4606(m, y, l1, a9)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	P = an
	goto T
H:
	Fn11796(m, l1)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
I:
	as = 6
	goto J
}
func Fn5834(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aE, aF, c, b, aG, aH, y, aI, e, z, A, j, B, aJ, aK, aL int32
	var C, aM, aN, D, aO, aP, aQ, aR, aS, E, o, F, aT, p, q, f int32
	var G, H, r, k, aU, I, J, K, L, N, g, O, aV, P, Q, R int32
	var S, aW, T, U, V, W, X, Y, aX, aY, Z, aa, ab, aZ, a0, a1 int32
	var a2, ac, ad, d, s, a3, a4, a5, a6, a7, a8, ae, a9, af, ba, bb int32
	var bc, bd, be, bf, bg, bh, bi, ag, bj, ah, bk, ai, bl, bm, l, bn int32
	var t, bo, aj, bp, bq, ak, u, al, br, v, w, h, am, an, x, n int32
	var bs, ao, ap, aq, ar, as, i, at, bt, au, av, aw, ax, bu, ay, az int32
	var aA, aB, aC, aD, bv int32
	var bw, bx int64
	_, _ = aO, aR
	aE = m.G0
	m.G0 = aE - 32
	aF = m.G0
	if aF < 0 {
		goto n
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = c - 83312
	aG = *(*int32)(unsafe.Add(a, uint32(b)))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(aG)+120)))
	if aH != 1 {
		goto o
	}
	e = c - 17756
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if z != 0 {
		goto p
	}
q:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+172)))
	a1 = Fn11253(m)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = a1
	ac = b + 81952
	ad = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	if ad != 0 {
		goto r
	}
s:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if bj == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	bk = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = bk - 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	if ai != 0 {
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11795(m, bl)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))))
	if bn != 10 {
		goto t
	}
	t = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	if aj&65280 != 0 {
		goto u
	}
v:
	Fn11796(m, ac)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
c:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if ak != 0 {
		goto w
	}
x:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	*(*int32)(unsafe.Add(a, uint32(c-17752))) = v
	w = *(*int32)(unsafe.Add(a, uint32(c-17760)))
	h = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if h == v {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(w)+8))
	an = 1
	x = am<<(uint(an)%32)&8 ^ 24
	n = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if h&an != 0 {
		goto y
	}
	ar = n
	as = h
z:
	if h == 1 {
		goto d
	}
	i = ar
	at = as
A:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	if bt == 0 {
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	if au == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = 0
	*(*uint16)(unsafe.Add(a, uint32(av)+120)) = uint16(aw)
	*(*uint8)(unsafe.Add(a, uint32(av)+69)) = uint8(aw)
e:
	ax = 0 - am<<1&8 + i
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(ax+32))))
	if bu == 0 {
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(ax+24)))
	if ay == 0 {
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = 0
	*(*uint16)(unsafe.Add(a, uint32(az)+120)) = uint16(aA)
	*(*uint8)(unsafe.Add(a, uint32(az)+69)) = uint8(aA)
f:
	aB = at - 2
	if aB != 0 {
		i = i + x + x
		at = aB
		goto A
	}
d:
	aC = *(*int32)(unsafe.Add(a, uint32(b)))
	aD = 0
	*(*uint16)(unsafe.Add(a, uint32(aC)+120)) = uint16(aD)
	*(*uint8)(unsafe.Add(a, uint32(aC)+69)) = uint8(aD)
g:
	bv = m.G0
	m.G0 = bv + 32
	return
n:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	y = 0
	Fn8924(m, y, 2, 8853967, y)
	a = m.M
	aI = m.ExcPending
	if aI == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
		goto g
	}
a:
	return
p:
	A = c - 83296
	j = z
B:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	aJ = *(*int32)(unsafe.Add(a, uint32(A+B<<2)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(aK)+120)))
	if aL == 1 {
		goto C
	}
D:
	ab = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if ab != 0 {
		j = ab
		goto B
	}
	goto q
C:
	C = base.I32_extend16_s(B)
	aM = Fn5909(m, b, C, 9350540, 14, 42)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	if 0 < bw {
		goto E
	}
	D = -1
F:
	*(*uint8)(unsafe.Add(a, uint32(C+b)+uint32(_consts[44]))) = uint8(D)
	if aM < 0 {
		goto G
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	aY = *(*int32)(unsafe.Add(a, uint32(A+aX<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(aY)))
	aa = 0
	*(*uint16)(unsafe.Add(a, uint32(Z)+120)) = uint16(aa)
	*(*uint8)(unsafe.Add(a, uint32(Z)+69)) = uint8(aa)
	goto D
E:
	D = 1
	goto F
G:
	aO = Fn5925(m, b)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[45]))
	aR = Fn9980(m, aQ, 8597928, 0)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if E != 0 {
		goto H
	}
I:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	*(*int32)(unsafe.Add(a, uint32(c-17752))) = p
	q = *(*int32)(unsafe.Add(a, uint32(c-17760)))
	f = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if f == p {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(q)+8))
	H = 1
	r = G<<(uint(H)%32)&8 ^ 24
	k = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if f&H != 0 {
		goto J
	}
	L = k
	N = f
K:
	if f == 1 {
		goto h
	}
	g = L
	O = N
L:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(g+8))))
	if aV == 0 {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if P == 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = 0
	*(*uint16)(unsafe.Add(a, uint32(Q)+120)) = uint16(R)
	*(*uint8)(unsafe.Add(a, uint32(Q)+69)) = uint8(R)
i:
	S = 0 - G<<1&8 + g
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(S+32))))
	if aW == 0 {
		goto j
	}
	T = *(*int32)(unsafe.Add(a, uint32(S+24)))
	if T == 0 {
		goto j
	}
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = 0
	*(*uint16)(unsafe.Add(a, uint32(U)+120)) = uint16(V)
	*(*uint8)(unsafe.Add(a, uint32(U)+69)) = uint8(V)
j:
	W = O - 2
	if W != 0 {
		g = g + r + r
		O = W
		goto L
	}
h:
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	Y = 0
	*(*uint16)(unsafe.Add(a, uint32(X)+120)) = uint16(Y)
	*(*uint8)(unsafe.Add(a, uint32(X)+69)) = uint8(Y)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto g
H:
	o = E
M:
	F = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Fn9438(m, o)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if F != 0 {
		o = F
		goto M
	}
	goto I
J:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if aU == 0 {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	if I == 0 {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = 0
	*(*uint16)(unsafe.Add(a, uint32(J)+120)) = uint16(K)
	*(*uint8)(unsafe.Add(a, uint32(J)+69)) = uint8(K)
k:
	L = k + r
	N = f - 1
	goto K
r:
	d = ad
N:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(b+65564+s))))
	if 0 <= a3 {
		goto O
	}
	Fn9588(m, ac, 0)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
P:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ag != 0 {
		d = ag
		goto N
	}
	goto s
O:
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = uint16(s)
	a4 = *(*int32)(unsafe.Add(a, uint32(b+16+s<<2)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = a5
	a6 = Fn5912(m, b, b+83024)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 < 0 {
		goto Q
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*uint8)(unsafe.Add(a, uint32(bc)+172)) = uint8(bd)
	be = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	m.T0[bf].(func(*base.Module, int32, int32, int32, int32))(m, l0, l1, b, be)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*uint8)(unsafe.Add(a, uint32(bh)+172)) = uint8(a0)
	goto P
Q:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))))
	if a8 == 0 {
		goto l
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	a9 = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = a9 - 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = af
	if af != 0 {
		goto l
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	Fn11795(m, ba)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
t:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	goto c
u:
	bp = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = bp + 1
	goto v
w:
	u = ak
R:
	al = *(*int32)(unsafe.Add(a, uint32(u)+12))
	Fn9438(m, u)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if al != 0 {
		u = al
		goto R
	}
	goto x
y:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if bs == 0 {
		goto m
	}
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	if ao == 0 {
		goto m
	}
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = 0
	*(*uint16)(unsafe.Add(a, uint32(ap)+120)) = uint16(aq)
	*(*uint8)(unsafe.Add(a, uint32(ap)+69)) = uint8(aq)
m:
	ar = n + x
	as = h - 1
	goto z
}
func Fn6009(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aV, b, aW, d, Q, k, aX, l, aY, aZ, R, a0, S, T, U, V int32
	var a1, W, n, a2, o, a3, a4, X, a5, Y, Z, aa, ab, a6, ac, a7 int32
	var a8, c, a9, g, p, ad, q, ba, r, bb, bc, ae, bd, s, af, ag int32
	var ah, ai, h, be, bf, bg, bh, aj, bi, bj, ak, bk, al, bl, am, t int32
	var bm, u, bn, v, bo, bp, bq, w, an, br, bs, bt, ao, x, ap, y int32
	var bu, z, bv, bw, aq, bx, ar, as, at, au, by, bz, bA, bB, bC, bD int32
	var bE, A, av, B, bF, C, bG, bH, aw, bI, ax, e, ay, az, bJ, bK int32
	var D, E, F, i, bL, bM, bN, aA, bO, aB, aC, aD, G, bP, bQ, bR int32
	var aE, bS, aF, aG, aH, bT, bU, f, H, bV, aI, I, aJ, J, bW, K int32
	var bX, bY, aK, bZ, aL, aM, aN, aO, b0, b1, b2, b3, L, b4, j, aP int32
	var N, aQ, O, b5, P, b6, b7, aR, b8, aS, aT, aU, b9, ca int32
	var cb, cc, cd, ce int64
	_, _, _, _, _, _, _, _, _, _, _ = aY, a3, bb, bf, bo, bv, bG, bM, bQ, bX, b6
	aV = m.G0
	b = aV - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	Fn11740(m, l0, 9293481, b+16)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l4 == 0 {
		goto h
	}
	if d == 0 {
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = W + 11
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(n) < uint32(a2) {
		Y = d
		Z = n
		aa = W
		goto j
	}
	o = n
k:
	a3 = Fn11736(m, l0, o, 0)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	a5 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Y = X
	Z = o
	aa = a5
j:
	ab = Y + aa
	a6 = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(ab)+23)) = a6
	cc = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(ab)+16)) = cc
	ac = Z
l:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = ac
	a8 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a8&33554431 == 0 {
		goto c
	}
	cd = *(*int64)(unsafe.Add(a, uint32(l2)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cd
	c = Fn9850(m, b+8)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p != 0 {
		goto m
	}
	r = g
n:
	bb = Fn11736(m, l0, r, 0)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	bd = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	s = r
	af = ae
	ag = bd
o:
	if g != 0 {
		goto p
	}
q:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = s
	h = s + 1
	be = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(be) <= uint32(h) {
		goto r
	}
	aj = ai
s:
	bi = 32
	*(*uint8)(unsafe.Add(a, uint32(h+aj+15))) = uint8(bi)
	bj = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = h
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ak&64 != 0 {
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	al = bk - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto c
	}
	if ak&128 != 0 {
		goto t
	}
	Fn9438(m, c)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
c:
	am = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if am&100663296 != 0 {
		goto u
	}
	ao = am
v:
	if ao&134217728 != 0 {
		goto w
	}
x:
	bB = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bB
	Fn11740(m, l0, 9032365, b)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if l4 != 0 {
		goto b
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+11)))
	if bD&8 != 0 {
		goto b
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if bE == 1 {
		goto y
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	f = bU
z:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f+24))))
	if base.B2i32(2 <= uint32(H-63))&base.B2i32(H != 164) == 0 {
		goto A
	}
B:
	f = f + 28
	goto z
a:
	return
h:
	if d == 0 {
		goto C
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	k = Q + 11
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(k) < uint32(aX) {
		S = d
		T = k
		U = Q
		goto D
	}
	l = k
E:
	aY = Fn11736(m, l0, l, 0)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	a0 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	S = R
	T = l
	U = a0
D:
	V = S + U
	a1 = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(V)+23)) = a1
	cb = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(V)+16)) = cb
	ac = T
	goto l
C:
	l = 11
	goto E
i:
	o = 11
	goto k
m:
	ad = *(*int32)(unsafe.Add(a, uint32(p)+12))
	q = ad + g
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(q) < uint32(ba) {
		s = q
		af = p
		ag = ad
		goto o
	}
	r = q
	goto n
p:
	ah = 16
	base.MemoryCopy(m, af+ag+ah, c+ah, g)
	goto q
r:
	bf = Fn11736(m, l0, h, 0)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)))
	aj = bh
	goto s
t:
	Fn27978(m, c)
	a = m.M
	goto c
u:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if t == 0 {
		goto F
	}
	bm = *(*int32)(unsafe.Add(a, uint32(t)+12))
	u = bm + 1
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(u) < uint32(bn) {
		w = u
		an = t
		goto G
	}
	v = u
H:
	bo = Fn11736(m, l0, v, 0)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = v
	an = bq
G:
	br = 38
	*(*uint8)(unsafe.Add(a, uint32(w+an+15))) = uint8(br)
	bs = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = w
	bt = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ao = bt
	goto v
F:
	v = 1
	goto H
w:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if x == 0 {
		goto I
	}
	ap = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = ap + 3
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(y) < uint32(bu) {
		ar = x
		as = y
		at = ap
		goto J
	}
	z = y
K:
	bv = Fn11736(m, l0, z, 0)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	bx = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	ar = aq
	as = z
	at = bx
J:
	au = ar + at
	by = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	*(*uint8)(unsafe.Add(a, uint32(au)+18)) = uint8(by)
	bz = int32(*(*uint16)(unsafe.Add(a, _consts[55])))
	*(*uint16)(unsafe.Add(a, uint32(au)+16)) = uint16(bz)
	bA = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = as
	goto x
I:
	z = 3
	goto K
e:
	b9 = 23840
	*(*uint16)(unsafe.Add(a, uint32(aS+aU)+16)) = uint16(b9)
	ca = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ca)+12)) = aT
	m.G0 = b + 32
	return
f:
	b6 = Fn11736(m, l0, P, 0)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)))
	b8 = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	aS = b8
	aT = P
	aU = aR
	goto e
g:
	O = N + 2
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(O) < uint32(b5) {
		aS = N
		aT = O
		aU = aQ
		goto e
	}
	P = O
	goto f
d:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = j
	N = j
	aQ = aP
	goto g
b:
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	if L == 0 {
		goto L
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	N = b4
	aQ = L
	goto g
y:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	if A == 0 {
		goto M
	}
	av = *(*int32)(unsafe.Add(a, uint32(A)+12))
	B = av + 3
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(B) < uint32(bF) {
		ax = A
		e = B
		ay = av
		goto N
	}
	C = B
O:
	bG = Fn11736(m, l0, C, 0)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	bI = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	ax = aw
	e = C
	ay = bI
N:
	az = ax + ay
	bJ = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	*(*uint8)(unsafe.Add(a, uint32(az)+18)) = uint8(bJ)
	bK = int32(*(*uint16)(unsafe.Add(a, _consts[57])))
	*(*uint16)(unsafe.Add(a, uint32(az)+16)) = uint16(bK)
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = e
	E = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if E != 0 {
		goto P
	}
	G = e + 9
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bP) <= uint32(G) {
		goto Q
	}
	aF = D
	aG = e
R:
	aH = aG + aF
	bT = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	*(*uint8)(unsafe.Add(a, uint32(aH)+24)) = uint8(bT)
	ce = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(aH)+16)) = ce
	j = G
	goto d
M:
	C = 3
	goto O
P:
	F = *(*int32)(unsafe.Add(a, uint32(E)+12))
	i = F + e
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bL) <= uint32(i) {
		goto S
	}
	aB = e
	aC = D
T:
	if F == 0 {
		j = i
		goto d
	}
	aD = 16
	base.MemoryCopy(m, aB+aC+aD, E+aD, F)
	j = i
	goto d
S:
	bM = Fn11736(m, l0, i, 0)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	bO = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	aB = bO
	aC = aA
	goto T
Q:
	bQ = Fn11736(m, l0, G, 0)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	bS = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	aF = aE
	aG = bS
	goto R
U:
	if H != 64 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aI == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	if I == 0 {
		goto V
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(I)+12))
	J = aJ + 3
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(J) < uint32(bW) {
		aL = I
		aM = J
		aN = aJ
		goto W
	}
	K = J
X:
	bX = Fn11736(m, l0, K, 0)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)))
	bZ = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	aL = aK
	aM = K
	aN = bZ
W:
	aO = aL + aN
	b0 = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	*(*uint8)(unsafe.Add(a, uint32(aO)+18)) = uint8(b0)
	b1 = int32(*(*uint16)(unsafe.Add(a, _consts[57])))
	*(*uint16)(unsafe.Add(a, uint32(aO)+16)) = uint16(b1)
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b2)+12)) = aM
	Fn6046(m, l0, aI)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto b
A:
	bV = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if bV == l3+1 {
		goto U
	}
	goto B
V:
	K = 3
	goto X
L:
	P = 2
	goto f
}
func Fn6967(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ap, b, c, x, aq, ar, as, at, au, J, y, av, K, aw, ax, ay int32
	var az, aA, aB, aC, aD, aE, i, j, L, aF, aG, aH, aI, aJ, aK, d int32
	var g, aL, N, aM, z, A, O, P, Q, n, R, o, S, T, e, aN int32
	var aO, U, aP, B, C, V, W, X, p, Y, q, Z, aQ, aR, aS, aT int32
	var aa, aU, aV, aW, aX, aY, aZ, ab, D, a0, a1, a2, ac, a3, r, a4 int32
	var a5, a6, E, a7, a8, s, a9, ba, bb, ad, bc, ae, F, bd, G, be int32
	var bf, bg, bh, af, bi, bj, bk, f, h, bl, ag, bm, H, I, ah, ai int32
	var aj, t, ak, u, al, v, k, am, bn, bo, bp, bq, br, bs, bt, bu int32
	var an, ao, bv, l, w, bw, bx, by, bz int32
	var bA, bB int64
	_, _ = at, aS
	ap = m.G0
	b = ap - 192
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = c - 48
	aq = *(*int32)(unsafe.Add(a, uint32(x)))
	if aq != -1 {
		goto l
	}
	J = c - 120
	switch l3 - 1 {
	case 0:
		goto m
	case 1, 2:
		goto n
	case 3:
		goto o
	default:
	case 7, 8:
		goto p
	case 9, 10:
		goto q
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 188
	bg = Fn9560(m, bf, 9067766, b)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg != -1 {
		goto c
	}
b:
	m.G0 = b + 192
	return
l:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ar
	as = *(*int32)(unsafe.Add(a, _consts[60]))
	at = Fn10001(m, as, 0, 8871473, b+112)
	a = m.M
	au = m.ExcPending
	if au == 0 {
		goto b
	}
a:
	return
e:
	*(*int32)(unsafe.Add(a, uint32(c-104))) = l
	bw = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(c-100))) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(l)+256))
	by = m.T0[bx].(func(*base.Module, int32, int32, int32) int32)(m, l, w, 0)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c-96))) = by
	goto b
i:
	br = *(*int32)(unsafe.Add(a, uint32(b)+188))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = Fn6942(m, b+128, f, bs)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt == -1 {
		goto b
	}
	an = b + 128
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bv = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	*(*int32)(unsafe.Add(a, uint32(J))) = ao
	*(*int32)(unsafe.Add(a, uint32(x))) = 4
	*(*int32)(unsafe.Add(a, uint32(c-112))) = 776
	l = bv
	w = an
	goto e
d:
	*(*int32)(unsafe.Add(a, uint32(x))) = l3
	k = *(*int32)(unsafe.Add(a, uint32(b)+188))
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	bn = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = bn + 1
	bo = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(c-112))) = 776
	*(*int32)(unsafe.Add(a, uint32(J))) = bo
	if l3 == 4 {
		l = v
		w = k
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(k)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+16))
	l = bq
	w = k
	goto e
j:
	h = *(*int32)(unsafe.Add(a, _consts[61]))
	if f == h {
		goto i
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if bl&1 != 0 {
		goto r
	}
	aj = f
s:
	t = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	ak = base.B2i32(t == h)
	if t == h {
		u = ak
		goto f
	}
	if t != 0 {
		aj = t
		goto s
	}
	u = ak
f:
	al = u
t:
	if al != 0 {
		goto i
	}
	v = f
	goto d
c:
	v = 0
	goto d
u:
	af = c - 40
	bi = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = bi | i&65535
	bj = Fn11253(m)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c-8))) = 775
	*(*int32)(unsafe.Add(a, uint32(c-16))) = bj
	goto c
q:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	s = c - 40
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b + 128
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b + 188
	a9 = Fn9560(m, a8, 9099206, b+96)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 == -1 {
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(s)))
	if bb == 25637016 {
		goto v
	}
w:
	F = *(*int32)(unsafe.Add(a, uint32(c-28)))
	if F != 0 {
		goto x
	}
y:
	G = *(*int32)(unsafe.Add(a, uint32(c-24)))
	if G == 0 {
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = be + 1
	goto c
p:
	aa = c - 40
	*(*int64)(unsafe.Add(a, uint32(aa))) = 0
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+80))) = aa
	*(*int32)(unsafe.Add(a, uint32(b+84))) = c - 36
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 188
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 184
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b + 180
	aV = Fn9560(m, aU, 8710507, b - -64)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV == -1 {
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if 5 <= uint32(aX) {
		goto z
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[62]))
	ab = b + 128
	if ab != 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, _consts[63])) = aZ
	*(*int32)(unsafe.Add(a, _consts[64])) = 1
	D = c - 32
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	a1 = Fn642(m, a0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a1
	bB = *(*int64)(unsafe.Add(a, uint32(b+128)))
	*(*int64)(unsafe.Add(a, _consts[63])) = base.I64_rotl(bB, int64(32))
	ac = *(*int32)(unsafe.Add(a, uint32(D)))
	if ac == 0 {
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(c-24))) = a3
	r = *(*int32)(unsafe.Add(a, uint32(b)+184))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if a4&64 == 0 {
		goto C
	}
	E = ac
D:
	*(*int32)(unsafe.Add(a, uint32(c-28))) = r
	a7 = *(*int32)(unsafe.Add(a, uint32(E)+24))
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = a7 + 1
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 188
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 184
	aH = Fn9560(m, aG, 9289562, b+48)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH == -1 {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+188))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	d = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	g = *(*int32)(unsafe.Add(a, _consts[65]))
	if d == g {
		v = d
		goto d
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if aL&1 != 0 {
		goto E
	}
	Q = d
F:
	n = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	R = base.B2i32(n == g)
	if n == g {
		o = R
		goto g
	}
	if n != 0 {
		Q = n
		goto F
	}
	o = R
g:
	S = o
G:
	if S != 0 {
		v = d
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if T == 0 {
		goto H
	}
	e = Fn10037(m, T)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if e == 0 {
		goto k
	}
	if d != e {
		goto I
	}
J:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+256))
	if aQ != 0 {
		f = e
		goto j
	}
k:
	aR = *(*int32)(unsafe.Add(a, _consts[66]))
	aS = Fn9980(m, aR, 8837562, 0)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 1
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 188
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 128
	aD = Fn9560(m, aC, 8701677, b+32)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == -1 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+128))
	j = 1
	L = 2
	if uint32(int32(uint32(i)>>(uint(j)%32))&j+i&j+int32(uint32(i)>>(uint(L)%32))&j+int32(uint32(i)>>3)&j) < uint32(L) {
		goto u
	}
	Fn9533(m, 2, 9059232, 0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
m:
	y = c - 40
	*(*int64)(unsafe.Add(a, uint32(y))) = -4294967296
	av = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	K = c - 36
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 188
	aw = Fn9560(m, av, 8709057, b+16)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == -1 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(y)))
	if ay < 0 {
		goto K
	}
	aA = *(*int32)(unsafe.Add(a, uint32(K)))
	if -2 < aA {
		goto c
	}
	Fn9533(m, 3, 9205471, 0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
K:
	Fn9533(m, 2, 9211118, 0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
E:
	N = *(*int32)(unsafe.Add(a, uint32(d)+272))
	if N == 0 {
		goto L
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)+288))
	z = aM
	A = N - 1
M:
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	P = base.B2i32(O == g)
	if O == g {
		o = P
		goto g
	}
	if A != 0 {
		z = z + 4
		A = A - 1
		goto M
	}
	o = P
	goto g
L:
	S = 0
	goto G
H:
	f = d
	goto j
I:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aO&1 != 0 {
		goto N
	}
	X = d
O:
	p = *(*int32)(unsafe.Add(a, uint32(X)+8))
	Y = base.B2i32(p == e)
	if p == e {
		q = Y
		goto h
	}
	if p != 0 {
		X = p
		goto O
	}
	q = Y
h:
	Z = q
P:
	if Z == 0 {
		goto k
	}
	goto J
N:
	U = *(*int32)(unsafe.Add(a, uint32(d)+272))
	if U == 0 {
		goto Q
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)+288))
	B = aP
	C = U - 1
R:
	V = *(*int32)(unsafe.Add(a, uint32(B)))
	W = base.B2i32(V == e)
	if V == e {
		q = W
		goto h
	}
	if C != 0 {
		B = B + 4
		C = C - 1
		goto R
	}
	q = W
	goto h
Q:
	Z = 0
	goto P
z:
	Fn9533(m, 3, 9116821, 0)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto b
A:
	bA = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(ab))) = base.I64_rotl(bA, int64(32))
	goto B
C:
	a5 = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = a5 + 1
	a6 = *(*int32)(unsafe.Add(a, uint32(D)))
	E = a6
	goto D
v:
	ad = Fn9469(m)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	base.MemoryCopy(m, ad, ae, int32(156))
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = ad
	goto w
x:
	bd = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = bd + 1
	goto y
r:
	ag = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if ag == 0 {
		goto S
	}
	bm = *(*int32)(unsafe.Add(a, uint32(f)+288))
	H = bm
	I = ag - 1
T:
	ah = *(*int32)(unsafe.Add(a, uint32(H)))
	ai = base.B2i32(ah == h)
	if ah == h {
		u = ai
		goto f
	}
	if I != 0 {
		H = H + 4
		I = I - 1
		goto T
	}
	u = ai
	goto f
S:
	al = 0
	goto t
}
func Fn7641(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, aO, b, E, aP, q, aQ, X, r, Y, F, k, s, aR, Z, aS int32
	var G, H, aa, ab, ac, t, ad, u, ae, aT, aU, af, ag, aV, aW, aX int32
	var g, I, ah, aY, ai, aj, aZ, a0, a1, J, K, a2, a3, a4, ak, al int32
	var am, an, L, ao, ap, N, aq, a5, a6, a7, v, O, ar, a8, P, as int32
	var w, at, a9, Q, au, ba, bb, x, av, e, f, bc, y, bd, aw, ax int32
	var be, ay, bf, bg, bh, bi, bj, bk, z, A, bl, h, i, az, bm, R int32
	var c, j, l, bn, aA, B, aB, aC, aD, bo, bp, bq, br, bs, S, aE int32
	var bt, T, bu, bv, bw, bx, by, n, bz, bA, U, aF, o, V, bB, bC int32
	var bD, bE, aG, C, aH, d, bF, bG, aI, bH, bI, bJ, bK, bL, bM, aJ int32
	var W, aK, p, aL, bN, bO, bP, bQ, bR, bS, aM, bT, bU, bV int32
	var bW, aN int64
	_, _, _ = bx, bD, bL
	D = 0
	aO = m.G0
	b = aO - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 3 <= uint32(E) {
		goto p
	}
	if E == 0 {
		goto q
	}
	r = l0 + 48
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Y == 8 {
		goto r
	}
	af = Y
s:
	if af&255 == 1 {
		g = 0
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, _consts[67]))
	if ag == 0 {
		goto t
	}
	aW = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	Fn9525(m, 4, 1, aW+16, 0, r)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
p:
	Fn9524(m, 0, 2)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	q = 0
	Fn9525(m, 1, q, q, q, q)
	a = m.M
	aQ = m.ExcPending
	if aQ == 0 {
		goto b
	}
a:
	return
g:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(P-8))))
	if a9 == 1 {
		goto u
	}
v:
	R = as
	c = 0
	j = D
h:
	l = Fn9488(m, R, 16, 0)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aA <= c {
		n = 0
		goto e
	}
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aN
	B = *(*int32)(unsafe.Add(a, uint32(w)))
	if at != 0 {
		goto w
	}
	aB = b + 24
x:
	if c != 0 {
		goto y
	}
	aC = aB
z:
	aD = aA - c
	if aD <= 0 {
		goto i
	}
	if l == 0 {
		goto i
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	if bo&1 != 0 {
		goto A
	}
i:
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 3
	S = -1
B:
	if 0 <= S {
		n = S
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	if aE == 0 {
		goto C
	}
	bt = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	T = bt
D:
	if c != 0 {
		goto E
	}
F:
	Fn9438(m, l)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if j != 0 {
		goto G
	}
H:
	bw = *(*int32)(unsafe.Add(a, _consts[68]))
	bx = Fn9980(m, bw, 8922921, T)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto b
I:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if 0 < ar {
		P = K
		as = ar
		w = am
		at = al
		goto g
	}
	Fn9533(m, 2, 9211844, 0)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
j:
	ap = -1
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if N == 0 {
		v = ap
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, uint32(N)))
	if aq == 0 {
		v = ap
		goto k
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(aq)+36))
	a6 = m.T0[a5].(func(*base.Module, int32) int32)(m, N)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	v = a6
k:
	if v <= 0 {
		goto J
	}
	O = v
K:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O
	P = an
	as = O
	w = L
	at = ao
	goto g
q:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	an = X
	L = X - 16
	ao = 1
	goto j
d:
	if E != 2 {
		goto L
	}
	I = l0 - -64
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ah != 4 {
		goto M
	}
	aY = *(*int32)(unsafe.Add(a, uint32(I)))
	ai = 0
	aj = aY
N:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aj
	J = ai
l:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g != 0 {
		goto O
	}
P:
	ak = 0
	al = base.B2i32(g == ak)
	am = K - 16
	if J == ak {
		goto I
	}
	an = K
	L = am
	ao = al
	goto j
r:
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	k = *(*int32)(unsafe.Add(a, _consts[67]))
	if k == 0 {
		g = F
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if s == k {
		g = F
		goto d
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if aR&1 != 0 {
		goto Q
	}
	ac = s
R:
	t = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	ad = base.B2i32(t == k)
	if t == k {
		u = ad
		goto f
	}
	if t != 0 {
		ac = t
		goto R
	}
	u = ad
f:
	ae = u
S:
	if ae != 0 {
		goto T
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	af = aU
	goto s
Q:
	Z = *(*int32)(unsafe.Add(a, uint32(s)+272))
	if Z == 0 {
		goto U
	}
	aS = *(*int32)(unsafe.Add(a, uint32(s)+288))
	G = aS
	H = Z - 1
V:
	aa = *(*int32)(unsafe.Add(a, uint32(G)))
	ab = base.B2i32(aa == k)
	if aa == k {
		u = ab
		goto f
	}
	if H != 0 {
		G = G + 4
		H = H - 1
		goto V
	}
	u = ab
	goto f
U:
	ae = 0
	goto S
T:
	aT = *(*int32)(unsafe.Add(a, uint32(r)))
	g = aT
	goto d
t:
	Fn9525(m, 9, 1, 0, 19, r)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto b
L:
	J = 1
	goto l
W:
	aZ = Fn9548(m, I, b+44, 2)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ != 0 {
		J = 0
		goto l
	}
	Fn9525(m, 9, 2, 0, 1, I)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto b
M:
	if ah != 1 {
		goto W
	}
	ai = 1
	aj = 0
	goto N
O:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(g-4))))
	if a2 != 1 {
		bW = *(*int64)(unsafe.Add(a, uint32(g-16)))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = bW
		a4 = *(*int32)(unsafe.Add(a, uint32(g-8)))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = a4
		goto P
	}
	Fn9533(m, 1, 8777176, 0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto b
J:
	O = 64
	goto K
X:
	ba = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	x = bb
	av = au
	e = 0
	f = D
Y:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(x+8))))
	if bc == 0 {
		h = e
		i = f
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(y-22))))
	if bd != 0 {
		h = e
		i = f
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(y-20)))
	if aw == 0 {
		h = e
		i = f
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if ax == 0 {
		h = e
		i = f
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(y-52)))
	if be&65 != 1 {
		h = e
		i = f
		goto c
	}
	ay = y - 56
	bf = *(*int32)(unsafe.Add(a, uint32(ay)))
	bg = m.T0[ax].(func(*base.Module, int32) int32)(m, bf)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg == 0 {
		h = e
		i = f
		goto c
	}
	if f == 0 {
		goto Z
	}
	z = f
aa:
	*(*int32)(unsafe.Add(a, uint32(z+e<<2))) = ay
	A = e + 1
	bl = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if A == bl {
		R = A
		c = A
		j = z
		goto h
	}
	h = A
	i = z
c:
	az = av - 1
	if az != 0 {
		x = x + (ba<<1&8 ^ 24)
		av = az
		e = h
		f = i
		goto Y
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+44))
	R = bm
	c = h
	j = i
	goto h
u:
	Q = *(*int32)(unsafe.Add(a, uint32(P-12)))
	au = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	if au != 0 {
		goto X
	}
	goto v
Z:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bj = Fn9488(m, bi, 4, 0)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	z = bj
	goto aa
e:
	bz = Fn11256(m, c+n)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = bz
	if 0 < c {
		goto ab
	}
ac:
	if n != 0 {
		goto ad
	}
ae:
	if 0 < c {
		goto af
	}
	Fn9438(m, l)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
m:
	Fn9438(m, j)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto b
w:
	aB = 0
	goto x
y:
	aC = b + 8
	goto z
A:
	bp = *(*int32)(unsafe.Add(a, uint32(B)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+28))
	br = m.T0[bq].(func(*base.Module, int32, int32, int32, int32) int32)(m, B, l, aD, aC)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	S = br
	goto B
C:
	T = 3
	goto D
E:
	if T == 7 {
		n = 0
		goto e
	}
	goto F
G:
	Fn9438(m, j)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto H
ab:
	U = j
	aF = c
ag:
	o = *(*int32)(unsafe.Add(a, uint32(U)))
	V = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+35)) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = V
	bB = *(*int32)(unsafe.Add(a, uint32(o)+56))
	*(*int32)(unsafe.Add(a, uint32(o)+56)) = bB + V
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 776
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o + 56
	bC = *(*int32)(unsafe.Add(a, uint32(l1)))
	bD = Fn11300(m, bC, b+8)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	aG = aF - 1
	if aG != 0 {
		U = U + 4
		aF = aG
		goto ag
	}
	goto ac
ad:
	C = l + 8
	aH = n
ah:
	d = *(*int32)(unsafe.Add(a, uint32(C+4)))
	if d == 0 {
		goto n
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bF&32 != 0 {
		goto ai
	}
aj:
	aI = *(*int32)(unsafe.Add(a, uint32(C)))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+35)))
	if bH == 1 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aI
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = bJ + 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 776
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d + 56
	bK = *(*int32)(unsafe.Add(a, uint32(l1)))
	bL = Fn11300(m, bK, b+8)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
n:
	aJ = aH - 1
	if aJ != 0 {
		C = C + 16
		aH = aJ
		goto ah
	}
	goto ae
ai:
	bG = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+34)) = uint8(bG)
	goto aj
ak:
	bI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bI | aI
	goto n
af:
	W = j
	aK = c
al:
	p = *(*int32)(unsafe.Add(a, uint32(W)))
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+35)) = uint8(aL)
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if bN&32 == aL {
		goto o
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(p)+34)))
	if bO != 0 {
		goto o
	}
	bP = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+34)) = uint8(bP)
	bQ = *(*int32)(unsafe.Add(a, uint32(w)))
	bR = *(*int32)(unsafe.Add(a, uint32(p)+44))
	Fn9129(m, bQ, bR)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
o:
	aM = aK - 1
	if aM != 0 {
		W = W + 4
		aK = aM
		goto al
	}
	Fn9438(m, l)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto m
	goto m
}
func Fn8914(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var au, b, J, K, k, i, e, L, av, aw, ax, t, ay, az, N, u int32
	var v, O, aA, P, l, w, n, o, Q, R, S, T, x, h, y, j int32
	var U, z, V, W, p, q, X, Y, aB, Z, aC, aa, aD, A, ab, ac int32
	var aE, aF, aG, aH, aI, aJ, aK, f, aL, ad, ae, af, aM, aN, aO, aP int32
	var B, ag, ah, C, D, r, ai, aj, ak, E, aQ, aR, al, am, aS, aT int32
	var aU, aV, aW, aX, aY, an, d, s, F, aZ, a0, a1, G, ao, H, a2 int32
	var ap, a3, g, aq, a4, a5, a6, a7, a8, a9, ar, ba, as, bb, bc, I int32
	var bd, be, at, bf, bg, bh, bi, c int32
	_, _, _, _, _, _, _, _ = aE, aI, aM, aO, aS, aW, a4, a8
	au = m.G0
	b = au - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, _consts[69])) = -1
	if l3 != 0 {
		goto l
	}
m:
	J = *(*int32)(unsafe.Add(a, _consts[70]))
	if J == 0 {
		goto e
	}
	if l3 == J {
		goto e
	}
	K = 0
	*(*uint8)(unsafe.Add(a, _consts[71])) = uint8(K)
	*(*int32)(unsafe.Add(a, _consts[72])) = K
e:
	*(*int32)(unsafe.Add(a, _consts[70])) = l3
	k = -1
	i = *(*int32)(unsafe.Add(a, uint32(l4)))
	if l0 <= i {
		c = k
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1+i<<2)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	av = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	if av == 0 {
		goto n
	}
	if L&255 != 45 {
		goto f
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if ay != 45 {
		goto f
	}
o:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if az == 0 {
		goto p
	}
	N = e + 2
	u = Fn27955(m, e)
	a = m.M
	v = Fn27941(m, N, 61, u-3)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[69])) = 0
	O = -2
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if aA != 45 {
		goto q
	}
r:
	A = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = A + 1
	if l5 == 0 {
		c = O
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab + 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	ac = *(*int32)(unsafe.Add(a, _consts[73]))
	aE = Fn27900(m, ac, 9297274, b+16)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1+A<<2)))
	aH = int32(*(*int8)(unsafe.Add(a, uint32(ab+aG))))
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	aI = Fn27900(m, ac, 9325830, b)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	c = O
a:
	m.G0 = b + 80
	return c
l:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	goto m
g:
	aZ = *(*int32)(unsafe.Add(a, uint32(l2+an*12)+4))
	if aZ != 0 {
		goto s
	}
	if F < 2 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1+d<<2)))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if bd == 45 {
		goto t
	}
u:
	at = s + 1
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(I+at))))
	if bf == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = at
i:
	bh = *(*int32)(unsafe.Add(a, _consts[69]))
	bi = int32(*(*int8)(unsafe.Add(a, uint32(l2+bh*12))))
	c = bi
	goto a
w:
	ah = -1
	C = l2
x:
	D = ah + 1
	*(*int32)(unsafe.Add(a, _consts[69])) = D
	r = *(*int32)(unsafe.Add(a, uint32(l4)))
	ai = l1 + r<<2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if ak == 45 {
		goto y
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(f+aj))))
	if aY != ak {
		ah = D
		C = C + 12
		goto x
	}
	an = D
	d = r
	s = f
	F = f + 1
	goto g
z:
	B = 0
	*(*uint8)(unsafe.Add(a, _consts[71])) = uint8(B)
	*(*int32)(unsafe.Add(a, _consts[72])) = B
	if v != 0 {
		goto A
	}
	ag = u
B:
	an = w
	d = Q
	s = B
	F = ag
	goto g
j:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(f+e))))
	if aL != 58 {
		goto w
	}
	ad = 0
	*(*uint8)(unsafe.Add(a, _consts[71])) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(l4))) = i + 1
	ae = -2
	if l5 == ad {
		c = ae
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 1
	af = *(*int32)(unsafe.Add(a, _consts[73]))
	aM = Fn27900(m, af, 9297274, b+32)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	aO = Fn27911(m, 9307100, 11, 1, af)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	c = ae
	goto a
f:
	aK = *(*int32)(unsafe.Add(a, _consts[72]))
	f = aK
	goto j
n:
	if L&255 != 45 {
		c = k
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if aw == 0 {
		c = k
		goto a
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if ax == 45 {
		goto o
	}
	t = 1
	*(*int32)(unsafe.Add(a, _consts[72])) = t
	*(*uint8)(unsafe.Add(a, _consts[71])) = uint8(t)
	f = t
	goto j
p:
	*(*int32)(unsafe.Add(a, uint32(l4))) = i + 1
	c = k
	goto a
q:
	P = v - N
	if v != 0 {
		goto C
	}
	l = u - 2
D:
	w = 0
	n = l2 + 12
E:
	o = *(*int32)(unsafe.Add(a, uint32(n-4)))
	if o == 0 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l4)))
	R = 2
	S = *(*int32)(unsafe.Add(a, uint32(l1+Q<<(uint(R)%32))))
	if l == 0 {
		goto F
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S+R))))
	if T == 0 {
		goto G
	}
	x = S + 3
	h = o
	y = l - 1
	j = T
H:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if j != U {
		p = h
		q = j
		goto d
	}
	if U == 0 {
		p = h
		q = j
		goto d
	}
	if y == 0 {
		p = h
		q = j
		goto d
	}
	z = 1
	V = h + z
	W = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if W != 0 {
		x = x + z
		h = V
		y = y - z
		j = W
		goto H
	}
	p = V
	q = 0
d:
	X = p
	Y = q
I:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	Z = Y - aB
J:
	if Z != 0 {
		goto k
	}
	aC = Fn27955(m, o)
	a = m.M
	if aC == l {
		goto z
	}
k:
	aa = w + 1
	*(*int32)(unsafe.Add(a, _consts[69])) = aa
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aD != 45 {
		w = aa
		n = n + 12
		goto E
	}
	goto r
C:
	l = P
	goto D
F:
	Z = 0
	goto J
G:
	X = o
	Y = 0
	goto I
b:
	return 0
A:
	ag = P + 3
	goto B
y:
	E = f + 1
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aj+E))))
	if aQ == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = E
L:
	al = -2
	if l5 == 0 {
		c = al
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	am = *(*int32)(unsafe.Add(a, _consts[73]))
	aS = Fn27900(m, am, 9297274, b - -64)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(ai)))
	aV = int32(*(*int8)(unsafe.Add(a, uint32(aU+f))))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aV
	aW = Fn27900(m, am, 9325874, b+48)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	c = al
	goto a
K:
	aR = 0
	*(*uint8)(unsafe.Add(a, _consts[71])) = uint8(aR)
	*(*int32)(unsafe.Add(a, uint32(l4))) = r + 1
	goto L
s:
	a0 = 0
	*(*uint8)(unsafe.Add(a, _consts[71])) = uint8(a0)
	a1 = *(*int32)(unsafe.Add(a, uint32(l1+d<<2)))
	G = a1 + F
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if ao != 61 {
		goto M
	}
	as = 1
	*(*int32)(unsafe.Add(a, uint32(l4))) = d + as
	*(*int32)(unsafe.Add(a, uint32(l3))) = G + as
c:
	bb = *(*int32)(unsafe.Add(a, _consts[69]))
	bc = int32(*(*int8)(unsafe.Add(a, uint32(l2+bb*12))))
	c = bc
	goto a
N:
	*(*int32)(unsafe.Add(a, uint32(l3))) = G
	*(*int32)(unsafe.Add(a, uint32(l4))) = d + 1
	goto c
M:
	if ao != 0 {
		goto N
	}
	H = d + 1
	*(*int32)(unsafe.Add(a, uint32(l4))) = H
	a2 = *(*int32)(unsafe.Add(a, _consts[69]))
	ap = *(*int32)(unsafe.Add(a, uint32(l2+a2*12)+4))
	if l0 == H {
		goto O
	}
	if ap != 1 {
		goto c
	}
	ar = 2
	*(*int32)(unsafe.Add(a, uint32(l4))) = d + ar
	ba = *(*int32)(unsafe.Add(a, uint32(l1+H<<(uint(ar)%32))))
	*(*int32)(unsafe.Add(a, uint32(l3))) = ba
	goto c
O:
	if ap != 1 {
		goto c
	}
	a3 = m.G0
	g = a3 - 48
	m.G0 = g
	if l5 != 0 {
		goto P
	}
Q:
	m.G0 = g + 48
	c = -2
	goto a
P:
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = s + 1
	aq = *(*int32)(unsafe.Add(a, _consts[73]))
	a4 = Fn27900(m, aq, 9297274, g+32)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1+d<<2)))
	a7 = int32(*(*int8)(unsafe.Add(a, uint32(a6+s))))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = a7
	a8 = Fn27900(m, aq, 9325830, g+16)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	goto Q
h:
	*(*int32)(unsafe.Add(a, uint32(l4))) = d + 1
	goto i
t:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1)))
	if be == 45 {
		goto h
	}
	goto u
v:
	bg = 0
	*(*uint8)(unsafe.Add(a, _consts[71])) = uint8(bg)
	*(*int32)(unsafe.Add(a, uint32(l4))) = d + 1
	goto i
}
func Fn9402(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, O, e, l, P, Q, R, n, h, S, o, T, p, U, V, W int32
	var X, Y, Z, q, aa, ab, ac, ad, ae, af, ag, ah, ai, r, aj, ak int32
	var al, am, an, ao, ap, aq, s, ar, as, at, au, av, aw, ax, ay, az int32
	var t, aA, aB, aC, aD, aE, aF, aG, aH, aI, u, aJ, aK, aL, aM, v int32
	var aN, i, w, aO, x, aP, y, z, aQ, aR, aS, aT, aU, A, B, C int32
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, D, a8, E int32
	var a9, ba, d, bb, bc, bd, be, bf, F, bg, bh, G, bi, bj, j, H int32
	var bk, I, bl, J, K, bm, bn, L, k, f, bo, bp, N, bq, g, br int32
	var bs, bt, b int32
	var bu, bv int64
	c = 0
	O = m.G0
	e = O - 16
	m.G0 = e
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	switch l - 8 {
	case 0, 45, 66, 72, 75, 78, 81, 84, 87, 106:
		goto g
	default:
	case 15, 16, 18, 19, 20, 24, 42, 58, 68, 76, 77, 79, 80, 85, 88, 89, 98, 103, 116, 124, 125, 126, 127, 130, 132, 147, 148, 149, 159, 177:
		b = c
		goto b
	case 17, 21, 25, 30, 31, 32, 33, 165, 166, 167, 168, 169, 170, 171, 172:
		goto h
	case 40:
		goto i
	case 41, 62:
		goto j
	case 60:
		goto k
	case 99:
		goto l
	case 105:
		goto m
	case 109:
		goto n
	case 114:
		goto o
	case 128:
		goto p
	case 129:
		goto q
	case 173:
		goto r
	case 188:
		goto s
	}
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	H = j + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = H
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	I = Fn9486(m, bk, H<<4)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = I
	bv = *(*int64)(unsafe.Add(a, uint32(l2)))
	J = j << 4
	K = I + J
	bm = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = bm
	*(*int64)(unsafe.Add(a, uint32(K))) = bv
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	*(*int32)(unsafe.Add(a, uint32(bn+J)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = j
c:
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+25)) = uint8(f)
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = bo + bp<<4
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(N)+8)))
	if bq != 6 {
		b = f
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(N)))
	br = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if br != 0 {
		b = f
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bt = Fn11766(m, g+16, bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bt
	b = f
b:
	m.G0 = e + 16
	return b
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = k + 12
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = L&3 | k
	goto c
g:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if 6 < uint32(F) {
		b = c
		goto b
	}
	if F != 6 {
		goto t
	}
	G = l
u:
	if G&255 != 8 {
		goto e
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if bi != 1 {
		goto e
	}
	bj = 53
	*(*uint8)(unsafe.Add(a, uint32(l1)+24)) = uint8(bj)
	goto e
p:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if a4 == 6 {
		goto v
	}
	a5 = Fn9875(m, e, 6, l2)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 == 0 {
		goto w
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+9)))
	if a7 == 0 {
		d = e
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	a8 = *(*int32)(unsafe.Add(a, uint32(D)))
	E = a8 - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E != 0 {
		d = e
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn11795(m, a9)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	d = e
d:
	bb = Fn9401(m, l0, d)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bb
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if bd != 6 {
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+12))
	if bf != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = -1
	b = 1
	goto b
s:
	a1 = 16
	*(*uint8)(unsafe.Add(a, uint32(l1)+24)) = uint8(a1)
	a2 = Fn9401(m, l0, l2)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = a2
	goto c
i:
	aY = 18
	*(*uint8)(unsafe.Add(a, uint32(l1)+24)) = uint8(aY)
	aZ = Fn9401(m, l0, l2)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aZ
	goto c
n:
	aV = 65
	*(*uint8)(unsafe.Add(a, uint32(l1)+24)) = uint8(aV)
	aW = Fn9401(m, l0, l2)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aW
	goto c
h:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if 6 < uint32(v) {
		b = c
		goto b
	}
	if v != 6 {
		goto x
	}
y:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	w = i + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = w
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	x = Fn9486(m, aO, w<<4)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = x
	bu = *(*int64)(unsafe.Add(a, uint32(l2)))
	y = i << 4
	z = x + y
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = aQ
	*(*int64)(unsafe.Add(a, uint32(z))) = bu
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	*(*int32)(unsafe.Add(a, uint32(aR+y)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = i
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if aS != 1 {
		goto z
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	C = B & -4
	if A != C+4 {
		L = B
		k = A
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = C + 8
	goto c
r:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if aE != 6 {
		b = c
		goto b
	}
	Fn9403(m, l2)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = Fn9401(m, l0, l2)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aG
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if aI != 1 {
		goto A
	}
B:
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	aK = Fn11703(m, aJ, 0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Fn9404(m, l0, aK)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto c
m:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if av != 6 {
		b = c
		goto b
	}
	Fn9403(m, l2)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = Fn9401(m, l0, l2)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ax
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if az != 1 {
		goto C
	}
D:
	aA = *(*int32)(unsafe.Add(a, uint32(l2)))
	aB = Fn11703(m, aA, 0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Fn9404(m, l0, aB)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto c
k:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if an != 6 {
		b = c
		goto b
	}
	Fn9403(m, l2)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = Fn9401(m, l0, l2)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ap
	s = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = s + 4
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s
	ar = *(*int32)(unsafe.Add(a, uint32(l2)))
	as = Fn11703(m, ar, 0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn9404(m, l0, as)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto c
o:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if af != 6 {
		b = c
		goto b
	}
	Fn9403(m, l2)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = Fn9401(m, l0, l2)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ah
	r = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = r + 4
	aj = *(*int32)(unsafe.Add(a, uint32(l2)))
	ak = Fn11703(m, aj, 0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn9404(m, l0, ak)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto c
l:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if W != 6 {
		b = c
		goto b
	}
	Fn9403(m, l2)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = Fn9401(m, l0, l2)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = Y
	q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = q + 4
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = q | aa&1
	ab = *(*int32)(unsafe.Add(a, uint32(l2)))
	ac = Fn11703(m, ab, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn9404(m, l0, ac)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = -1
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = -1
	h = 1
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+9)))
	if S == n {
		b = h
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	p = T - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	if p != 0 {
		b = h
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn11795(m, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	b = h
	goto b
q:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1-4))))
	if P&254 == 32 {
		b = c
		goto b
	}
	Q = Fn9401(m, l0, l2)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+4)) = Q
		goto c
	}
a:
	return 0
C:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = t + 4
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = t
	goto D
A:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = u + 4
	goto B
x:
	Fn11638(m, l2)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto y
z:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	L = aT
	k = aU
	goto f
v:
	d = l2
	goto d
w:
	d = l2
	goto d
t:
	Fn11638(m, l2)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	G = bh
	goto u
}
func Fn9722(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var A, f, B, C, D, E, F, k, G, n, H, I, J, K, b, o int32
	var p, L, g, q, N, O, P, Q, r, e, s, R, h, S, T, i int32
	var t, u, c, d, v, l, w, j, x, y, z, U, V, W int32
	_ = V
	A = m.G0
	f = A - 16
	m.G0 = f
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	if B == 0 {
		goto d
	}
e:
	n = l2*24 + 32
	if l3&1 != 0 {
		goto f
	}
	J = Fn9485(m, n)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	b = J
g:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = o & 64
	if (int32(uint32(o)>>7)^l3)&1 == 0 {
		goto h
	}
	if p != 0 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = g&-8 + 24
	if l3&1 != 0 {
		goto j
	}
	P = Fn9485(m, q)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	r = 22
	e = P
k:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	s = e + 16
	if g != 0 {
		goto l
	}
m:
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(g+s))) = uint8(R)
	h = e
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	S = Fn11703(m, h, l3&1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	if l2 == i {
		goto c
	}
	t = l2 & 3
	if 4 <= uint32(l2) {
		goto n
	}
	w = i
o:
	j = w*24 + b + 48
	x = t
p:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = y
	*(*int32)(unsafe.Add(a, uint32(j-16))) = y
	z = x - 1
	if z != 0 {
		j = j + 24
		x = z
		goto p
	}
c:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	V = Fn11300(m, U, f)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.G0 = f + 16
	return b
d:
	if l3&1 != 0 {
		goto q
	}
	E = Fn9462(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	k = E
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	Fn11252(m, k, 8, 7306, l3&1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto e
q:
	C = Fn9436(m, 44)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		k = C
		goto r
	}
a:
	return 0
f:
	H = Fn9436(m, n)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	b = H
	goto g
h:
	if p == 0 {
		L = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int32)(unsafe.Add(a, uint32(l1))) = L + 1
		h = l1
		goto b
	}
	h = l1
	goto b
i:
	h = l1
	goto b
j:
	N = Fn9436(m, q)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	r = 150
	e = N
	goto k
l:
	base.MemoryCopy(m, s, l1+16, g)
	goto m
n:
	u = i
	c = b
s:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(c+120))) = d
	*(*int32)(unsafe.Add(a, uint32(c+104))) = d
	v = c + 96
	*(*int32)(unsafe.Add(a, uint32(v))) = d
	*(*int32)(unsafe.Add(a, uint32(c+80))) = d
	*(*int32)(unsafe.Add(a, uint32(c+72))) = d
	*(*int32)(unsafe.Add(a, uint32(c+56))) = d
	*(*int32)(unsafe.Add(a, uint32(c+48))) = d
	*(*int32)(unsafe.Add(a, uint32(c+32))) = d
	l = u + 4
	if l2&-4 != l {
		u = l
		c = v
		goto s
	}
	if t == 0 {
		goto c
	}
	w = l
	goto o
}
func Fn10998(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aI, f, aJ, c, aK, d, s, e, F, aL, aM, t, u, aN, G, v int32
	var H, k, l, aO, I, aP, aQ, J, w, K, x, g, aR, L, aS, N int32
	var aT, aU, O, aV, P, aW, aX, Q, R, aY, aZ, a0, a1, a2, S, T int32
	var a3, a4, a5, a6, n, U, a7, a8, a9, V, ba, W, bb, X, Y, o int32
	var bc, bd, Z, y, h, aa, be, ab, bf, bg, ac, ad, bh, bi, bj, bk int32
	var bl, ae, af, bm, bn, bo, i, z, ag, bp, ah, A, ai, p, q, bq int32
	var aj, br, bs, ak, B, al, C, j, am, bt, an, bu, bv, ao, ap, bw int32
	var bx, by, bz, bA, aq, ar, bB, bC, bD, as, bE, r, at, bF, au, bG int32
	var av, bH, bI, bJ, D, bK, aw, bL, ax, bM, bN, bO, bP, ay, bQ, bR int32
	var az, aA, bS, bT, bU, bV, aB, aC, bW, E, bX, aD, bY, aE, bZ, b0 int32
	var b1, b2, aF, b3, b4, aG, aH, b5, b6, b7, b8, b int32
	_, _, _, _, _, _, _, _, _ = aL, aW, a1, bf, bk, bu, bz, bQ, b3
	aI = m.G0
	f = aI - 16
	m.G0 = f
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + aK
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if s == 6 {
		goto q
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if a6 != 0 {
		goto r
	}
	if uint32(s) <= 2 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	as = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if as == 0 {
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = bE + 20
	at = as * 24
t:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(r-12))))
	if bF == 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	bG = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if bG&64 != 0 {
		goto u
	}
	av = 262
v:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = av
	bH = Fn11676(m, d, f)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto b
	}
	if bH != 0 {
		goto g
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = l0 + bJ
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(D)+9)))
	if bK == 0 {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(D)))
	bL = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = bL - 1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ax
	if ax != 0 {
		goto h
	}
	bM = *(*int32)(unsafe.Add(a, uint32(D)))
	Fn11795(m, bM)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto b
	}
h:
	bO = *(*int32)(unsafe.Add(a, _consts[74]))
	if bO != 0 {
		goto w
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ay == 18 {
		goto x
	}
	if ay == 34 {
		goto y
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bV)+8)) = 3
	b = l1 + 28
a:
	m.G0 = f + 16
	return b
q:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	F = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if F == 0 {
		goto z
	}
	t = F
A:
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	G = *(*int32)(unsafe.Add(a, uint32(u+(aN|t)<<2)))
	if G == -1 {
		goto B
	}
	v = G + u
	H = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if H == e {
		x = v
		goto i
	}
	k = v
	l = H
C:
	aO = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if aO != t {
		goto d
	}
	if l == 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if I != aP {
		goto d
	}
	aQ = Fn27942(m, l+16, e+16, I)
	a = m.M
	if aQ == 0 {
		x = k
		goto i
	}
d:
	J = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if J == -1 {
		goto D
	}
	w = J + u
	K = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if K != e {
		k = w
		l = K
		goto C
	}
	x = w
i:
	g = x
j:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if aR == 0 {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	aS = *(*int32)(unsafe.Add(a, uint32(L)))
	N = aS - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	if N != 0 {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn9438(m, aT)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
k:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if O != 18 {
		goto E
	}
	if g != 0 {
		goto F
	}
	aW = 25491588
	aX = *(*int32)(unsafe.Add(a, _consts[75]))
	Q = aX - 1
	*(*int32)(unsafe.Add(a, _consts[75])) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if Q == 0 {
		goto G
	}
H:
	aY = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	if aY != 1 {
		b = R
		goto a
	}
	aZ = Fn10119(m, l0, R)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	b = aZ
	goto a
z:
	aL = Fn11765(m, e)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	t = aM
	goto A
B:
	g = 0
	goto j
D:
	g = 0
	goto j
b:
	return 0
I:
	if g == 0 {
		goto J
	}
	a1 = 25491588
	a2 = *(*int32)(unsafe.Add(a, _consts[75]))
	S = a2 - 1
	*(*int32)(unsafe.Add(a, _consts[75])) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if S == 0 {
		goto K
	}
L:
	a3 = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	if a3 != 1 {
		b = T
		goto a
	}
	a4 = Fn10119(m, l0, T)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	b = a4
	goto a
E:
	if O == 34 {
		goto I
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if g != 0 {
		goto M
	}
	P = 2
N:
	*(*int32)(unsafe.Add(a, uint32(l0+aV)+8)) = P
	b = l1 + 28
	goto a
M:
	P = 3
	goto N
F:
	b = l1 + 56
	goto a
G:
	*(*int32)(unsafe.Add(a, _consts[75])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto H
J:
	b = l1 + 56
	goto a
K:
	*(*int32)(unsafe.Add(a, _consts[75])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto L
c:
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = l0 + bW
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(E)+9)))
	if bX == 0 {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(E)))
	bY = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = bY - 1
	*(*int32)(unsafe.Add(a, uint32(aD))) = aE
	if aE != 0 {
		goto l
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(E)))
	Fn11795(m, bZ)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto b
	}
l:
	b1 = *(*int32)(unsafe.Add(a, _consts[74]))
	if b1 != 0 {
		goto O
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aF != 18 {
		goto P
	}
	b3 = 25491588
	b4 = *(*int32)(unsafe.Add(a, _consts[75]))
	aG = b4 - 1
	*(*int32)(unsafe.Add(a, _consts[75])) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aG == 0 {
		goto Q
	}
R:
	b5 = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	if b5 != 1 {
		b = aH
		goto a
	}
	b6 = Fn10119(m, l0, aH)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto b
	}
	b = b6
	goto a
S:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	goto c
r:
	if s != 4 {
		goto S
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	U = 0
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if a7&4 != 0 {
		goto T
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	X = *(*int32)(unsafe.Add(a, uint32(W+(bb|n)<<2)))
	if X == -1 {
		y = U
		goto e
	}
	Y = X
U:
	o = Y + W
	bc = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if bc != n {
		goto m
	}
	bd = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if bd != 0 {
		goto m
	}
	h = o
n:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aa != 18 {
		goto V
	}
	if h != 0 {
		goto W
	}
	bf = 25491588
	bg = *(*int32)(unsafe.Add(a, _consts[75]))
	ac = bg - 1
	*(*int32)(unsafe.Add(a, _consts[75])) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if ac == 0 {
		goto X
	}
Y:
	bh = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	if bh != 1 {
		b = ad
		goto a
	}
	bi = Fn10119(m, l0, ad)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
	b = bi
	goto a
e:
	h = y
	goto n
T:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(n) < uint32(a8) {
		goto Z
	}
aa:
	h = 0
	goto n
Z:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	V = a9 + n<<4
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(V)+8)))
	if ba != 0 {
		y = V
		goto e
	}
	goto aa
ab:
	y = U
	goto e
m:
	Z = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if Z != -1 {
		Y = Z
		goto U
	}
	goto ab
ac:
	if h == 0 {
		goto ad
	}
	bk = 25491588
	bl = *(*int32)(unsafe.Add(a, _consts[75]))
	ae = bl - 1
	*(*int32)(unsafe.Add(a, _consts[75])) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if ae == 0 {
		goto ae
	}
af:
	bm = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	if bm != 1 {
		b = af
		goto a
	}
	bn = Fn10119(m, l0, af)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto b
	}
	b = bn
	goto a
V:
	if aa == 34 {
		goto ac
	}
	be = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if h != 0 {
		goto ag
	}
	ab = 2
ah:
	*(*int32)(unsafe.Add(a, uint32(l0+be)+8)) = ab
	b = l1 + 28
	goto a
ag:
	ab = 3
	goto ah
W:
	b = l1 + 56
	goto a
X:
	*(*int32)(unsafe.Add(a, _consts[75])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto Y
ad:
	b = l1 + 56
	goto a
ae:
	*(*int32)(unsafe.Add(a, _consts[75])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto af
s:
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(z+(ag|bp)<<2)))
	if ah == -1 {
		goto ai
	}
	A = ah + z
	ai = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if ai == i {
		C = A
		goto o
	}
	p = A
	q = ai
aj:
	bq = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if bq != ag {
		goto f
	}
	if q == 0 {
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)+12))
	br = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if aj != br {
		goto f
	}
	bs = Fn27942(m, q+16, i+16, aj)
	a = m.M
	if bs == 0 {
		C = p
		goto o
	}
f:
	ak = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if ak == -1 {
		goto ak
	}
	B = ak + z
	al = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if al != i {
		p = B
		q = al
		goto aj
	}
	C = B
o:
	j = C
p:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if am != 18 {
		goto al
	}
	if j != 0 {
		goto am
	}
	bu = 25491588
	bv = *(*int32)(unsafe.Add(a, _consts[75]))
	ao = bv - 1
	*(*int32)(unsafe.Add(a, _consts[75])) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if ao == 0 {
		goto an
	}
ao:
	bw = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	if bw != 1 {
		b = ap
		goto a
	}
	bx = Fn10119(m, l0, ap)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto b
	}
	b = bx
	goto a
ai:
	j = 0
	goto p
ak:
	j = 0
	goto p
ap:
	if j == 0 {
		goto aq
	}
	bz = 25491588
	bA = *(*int32)(unsafe.Add(a, _consts[75]))
	aq = bA - 1
	*(*int32)(unsafe.Add(a, _consts[75])) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aq == 0 {
		goto ar
	}
as:
	bB = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	if bB != 1 {
		b = ar
		goto a
	}
	bC = Fn10119(m, l0, ar)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto b
	}
	b = bC
	goto a
al:
	if am == 34 {
		goto ap
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if j != 0 {
		goto at
	}
	an = 2
au:
	*(*int32)(unsafe.Add(a, uint32(l0+bt)+8)) = an
	b = l1 + 28
	goto a
at:
	an = 3
	goto au
am:
	b = l1 + 56
	goto a
an:
	*(*int32)(unsafe.Add(a, _consts[75])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto ao
aq:
	b = l1 + 56
	goto a
ar:
	*(*int32)(unsafe.Add(a, _consts[75])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto as
x:
	b = l1 + 56
	goto a
g:
	aB = 24
	aC = at - aB
	if aC != 0 {
		r = r + aB
		at = aC
		goto t
	}
	goto c
u:
	av = 6
	goto v
w:
	bP = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = bP
	goto a
y:
	bQ = 25491588
	bR = *(*int32)(unsafe.Add(a, _consts[75]))
	az = bR - 1
	*(*int32)(unsafe.Add(a, _consts[75])) = az
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if az == 0 {
		goto av
	}
aw:
	bS = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	if bS != 1 {
		b = aA
		goto a
	}
	bT = Fn10119(m, l0, aA)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto b
	}
	b = bT
	goto a
av:
	*(*int32)(unsafe.Add(a, _consts[75])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto aw
O:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = b2
	goto a
ax:
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+b8)+8)) = 2
	b = l1 + 28
	goto a
P:
	if aF != 34 {
		goto ax
	}
	b = l1 + 56
	goto a
Q:
	*(*int32)(unsafe.Add(a, _consts[75])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto R
}
func Fn12088(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ac, ad, ae, af, ag, H, I, ah, b, J, g, ai, h, aj, i, ak int32
	var al, am, j, K, an, ao, k, ap, l, aq, n, ar, as, at, o, L int32
	var au, av, p, aw, q, ax, r, ay, az, aA, d, N, aB, O, s, aC int32
	var aD, aE, P, aF, Q, R, aG, t, aH, u, aI, v, aJ, aK, aL, e int32
	var S, aM, T, w, aN, aO, aP, U, aQ, V, W, aR, X, aS, aT, aU int32
	var aV, aW, Y, c, aX, x, aY, y, aZ, z, a0, a1, a2, Z, A, a3 int32
	var a4, B, a5, a6, a7, aa, a8, C, a9, D, ba, E, bb, bc, bd, F int32
	var ab, be, bf, G, f, bg int32
	var bh, bi int64
	_, _, _, _, _, _, _, _, _ = af, ak, ar, ay, aD, aJ, aO, a0, bb
	ac = m.G0
	m.G0 = ac - 32
	ad = m.G0
	if ad < 0 {
		goto e
	}
	if 65 <= l2 {
		goto f
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if H == 10 {
		goto g
	}
	b = l1
	J = H
h:
	switch J&255 - 2 {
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
	case 6:
		goto o
	default:
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	if C == 0 {
		goto p
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	D = a9 + 1
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(D) < uint32(ba) {
		F = D
		ab = C
		goto q
	}
	E = D
r:
	bb = Fn11736(m, l0, E, 0)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = E
	ab = bd
q:
	be = 78
	*(*uint8)(unsafe.Add(a, uint32(F+ab+15))) = uint8(be)
	bf = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = F
b:
	G = 1
d:
	f = G
c:
	bg = m.G0
	m.G0 = bg + 32
	return f
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ae = *(*int32)(unsafe.Add(a, _consts[77]))
	af = Fn9980(m, ae, 8651988, 0)
	a = m.M
	ag = m.ExcPending
	if ag == 0 {
		f = 0
		goto c
	}
a:
	return 0
o:
	Y = 1
	c = Fn11588(m, b, Y)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if c == 0 {
		goto s
	}
	B = Fn12091(m, l0, c, l2)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if a6&64 != 0 {
		G = B
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = a7 - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		G = B
		goto d
	}
	Fn11314(m, c)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	f = B
	goto c
n:
	aU = *(*int32)(unsafe.Add(a, uint32(b)))
	aV = Fn12091(m, l0, aU, l2)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	f = aV
	goto c
m:
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	aS = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Fn12090(m, l0, X+16, aS)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
l:
	bi = *(*int64)(unsafe.Add(a, uint32(b)))
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if t == 0 {
		goto t
	}
	aH = *(*int32)(unsafe.Add(a, uint32(t)+12))
	u = aH + 1
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(u) < uint32(aI) {
		e = u
		S = t
		goto u
	}
	v = u
v:
	aJ = Fn11736(m, l0, v, 0)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = v
	S = aL
u:
	aM = 100
	*(*uint8)(unsafe.Add(a, uint32(e+S+15))) = uint8(aM)
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = e
	w = e + 8
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aN) <= uint32(w) {
		goto w
	}
	V = T
	W = e
x:
	*(*int64)(unsafe.Add(a, uint32(W+V)+16)) = bi
	aR = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = w
	goto b
k:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p == 0 {
		goto y
	}
	aw = *(*int32)(unsafe.Add(a, uint32(p)+12))
	q = aw + 1
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(q) < uint32(ax) {
		d = q
		N = p
		goto z
	}
	r = q
A:
	ay = Fn11736(m, l0, r, 0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = r
	N = aA
z:
	aB = 105
	*(*uint8)(unsafe.Add(a, uint32(d+N+15))) = uint8(aB)
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = d
	bh = int64(*(*int32)(unsafe.Add(a, uint32(b))))
	s = d + 8
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aC) <= uint32(s) {
		goto B
	}
	Q = O
	R = d
C:
	*(*int64)(unsafe.Add(a, uint32(R+Q)+16)) = bh
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = s
	goto b
j:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k == 0 {
		goto D
	}
	ap = *(*int32)(unsafe.Add(a, uint32(k)+12))
	l = ap + 1
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(l) < uint32(aq) {
		o = l
		L = k
		goto E
	}
	n = l
F:
	ar = Fn11736(m, l0, n, 0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = n
	L = at
E:
	au = 84
	*(*uint8)(unsafe.Add(a, uint32(o+L+15))) = uint8(au)
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = o
	goto b
i:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == 0 {
		goto G
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)+12))
	h = ai + 1
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(h) < uint32(aj) {
		j = h
		K = g
		goto H
	}
	i = h
I:
	ak = Fn11736(m, l0, i, 0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = i
	K = am
H:
	an = 70
	*(*uint8)(unsafe.Add(a, uint32(j+K+15))) = uint8(an)
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = j
	goto b
g:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(I)+16)))
	b = I + 8
	J = ah
	goto h
G:
	i = 1
	goto I
D:
	n = 1
	goto F
y:
	r = 1
	goto A
B:
	aD = Fn11736(m, l0, s, 0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	aF = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Q = P
	R = aF
	goto C
t:
	v = 1
	goto v
w:
	aO = Fn11736(m, l0, w, 0)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	aQ = *(*int32)(unsafe.Add(a, uint32(U)+12))
	V = U
	W = aQ
	goto x
s:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if x != 0 {
		goto J
	}
	z = Y
K:
	a0 = Fn11736(m, l0, z, 0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	Z = a2
	A = z
L:
	a3 = 78
	*(*uint8)(unsafe.Add(a, uint32(Z+A+15))) = uint8(a3)
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = A
	goto b
J:
	aY = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = aY + 1
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(y) < uint32(aZ) {
		Z = x
		A = y
		goto L
	}
	z = y
	goto K
p:
	E = 1
	goto r
}
func Fn12091(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, H, h, I, i, J, K, L, c, p, N, q, O, j, P, Q int32
	var R, r, S, s, t, T, u, U, v, b, f, w, x, V, W, X int32
	var y, z, d, A, Y, Z, aa, k, ab, l, ac, n, ad, ae, af, e int32
	var B, ag, C, o, ah, ai, aj, D, ak, E, F, al, am, an, G int32
	_, _, _, _ = J, Q, ad, ai
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)+12))
	h = H + 1
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(h) < uint32(I) {
		c = h
		p = g
		goto d
	}
	i = h
e:
	J = Fn11736(m, l0, i, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = i
	p = L
d:
	N = 97
	*(*uint8)(unsafe.Add(a, uint32(c+p+15))) = uint8(N)
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = c
	O = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	j = c + 4
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(P) <= uint32(j) {
		goto f
	}
	s = c
	t = q
g:
	*(*int32)(unsafe.Add(a, uint32(s+t)+16)) = O
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = j
	u = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if u != 0 {
		goto h
	}
i:
	return 1
c:
	i = 1
	goto e
a:
	return 0
f:
	Q = Fn11736(m, l0, j, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = *(*int32)(unsafe.Add(a, uint32(r)+12))
	s = S
	t = r
	goto g
h:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	v = 0
	b = U
	f = v
	w = v
	x = u
j:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if V&4 != 0 {
		goto k
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+20))
	X = *(*int32)(unsafe.Add(a, uint32(b)+16))
	y = f
	z = X
	d = W
	A = b + 24
l:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if Y == 0 {
		goto b
	}
	if d != 0 {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k == 0 {
		goto n
	}
	ab = *(*int32)(unsafe.Add(a, uint32(k)+12))
	l = ab + 1
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(l) < uint32(ac) {
		e = l
		B = k
		goto o
	}
	n = l
p:
	ad = Fn11736(m, l0, n, 0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = n
	B = af
o:
	ag = 105
	*(*uint8)(unsafe.Add(a, uint32(e+B+15))) = uint8(ag)
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = e
	o = e + 8
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ah) <= uint32(o) {
		goto q
	}
	E = e
	F = C
r:
	*(*int64)(unsafe.Add(a, uint32(E+F)+16)) = base.I64_extend_i32_u(z)
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = o
s:
	am = Fn12088(m, l0, b, l2+1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto b
	}
	return 0
k:
	y = f + 1
	z = f
	d = w
	A = b + 16
	goto l
b:
	G = x - 1
	if G != 0 {
		b = A
		f = y
		w = d
		x = G
		goto j
	}
	goto i
m:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn12090(m, l0, d+16, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto s
n:
	n = 1
	goto p
q:
	ai = Fn11736(m, l0, o, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	ak = *(*int32)(unsafe.Add(a, uint32(D)+12))
	E = ak
	F = D
	goto r
}
func Fn12293(m *base.Module, l0 int32) {
	a := m.M
	var Q, at, b, s, t, au, av, aw, ax, R, S, ay, T, az, aA, U int32
	var V, aB, v, k, W, aC, aD, aE, aF, aG, X, aH, aI, aJ, aK, Y int32
	var aL, i, aM, n, Z, aN, aa, aO, aP, aQ, ab, aR, j, aS, o, ac int32
	var aT, ad, aU, aV, aW, aX, aY, ae, aZ, af, a0, w, l, C, g, D int32
	var d, E, c, F, G, H, I, J, h, a1, p, ag, a2, ah, a3, a4 int32
	var a5, K, a6, ai, a7, a8, a9, aj, ba, bb, ak, al, am, L, bc, an int32
	var bd, be, x, bf, y, ao, e, r, bg, N, O, P, u, bh, bi, bj int32
	var bk, z, A, ap, bl, aq, q, ar, bm, as, bn, bo, bp, bq, br, B int32
	var bs, f, bt, bu int32
	_, _, _ = az, aJ, bg
	Q = 0
	at = m.G0
	b = at - 32
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	t = *(*int32)(unsafe.Add(a, uint32(s)+16))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if au != 60 {
		goto c
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if av != 33 {
		goto c
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	if aw != 91 {
		goto c
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+362)))
	R = 3
	S = t + R
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = S
	ay = *(*int32)(unsafe.Add(a, uint32(s)+32))
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = ay + R
	T = int32(*(*uint8)(unsafe.Add(a, uint32(t)+3)))
	if T != 0 {
		goto o
	}
	az = Fn12331(m, l0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	V = *(*int32)(unsafe.Add(a, uint32(U)+16))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	v = U
	k = V
	W = aB
p:
	if W&255 != 67 {
		goto c
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if aC != 68 {
		goto c
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if aD != 65 {
		goto c
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(k)+3)))
	if aE != 84 {
		goto c
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if aF != 65 {
		goto c
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(k)+5)))
	if aG != 91 {
		goto c
	}
	X = 6
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = k + X
	aH = *(*int32)(unsafe.Add(a, uint32(v)+32))
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = aH + X
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(k)+6)))
	if aI == 0 {
		goto q
	}
r:
	Y = Fn12335(m, l0, b+28)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if Y == 2097152 {
		goto s
	}
	i = Y
t:
	if i <= 255 {
		goto u
	}
	if uint32(i) < 55296 {
		goto e
	}
	if uint32(i-57344) < 8190 {
		goto e
	}
	if uint32(i-65536) < 1048576 {
		goto e
	}
j:
	Fn12329(m, l0, 63, 0)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	f = Q
b:
	bt = *(*int32)(unsafe.Add(a, _consts[78]))
	m.T0[bt].(func(*base.Module, int32))(m, f)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
c:
	m.G0 = b + 32
	return
o:
	v = s
	k = S
	W = T
	goto p
a:
	return
q:
	aJ = Fn12331(m, l0)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto r
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Z = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if aN == 10 {
		goto v
	}
	aP = *(*int32)(unsafe.Add(a, uint32(n)+32))
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = aP + 1
w:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = Z + aQ
	ab = Fn12335(m, l0, b+24)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if ab == 2097152 {
		goto x
	}
	j = ab
y:
	if j <= 255 {
		goto z
	}
	if uint32(j) < 55296 {
		goto f
	}
	if uint32(j-57344) < 8190 {
		goto f
	}
	if uint32(j-65536) < 1048576 {
		goto f
	}
k:
	Fn12329(m, l0, 63, 0)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	f = Q
	goto b
s:
	i = 65533
	goto t
u:
	if 31 < i {
		goto e
	}
	if 13 < uint32(i) {
		goto j
	}
	if int32(1)<<(uint(i)%32)&9728 == 0 {
		goto j
	}
	goto e
v:
	aa = 1
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = aa
	aO = *(*int32)(unsafe.Add(a, uint32(n)+28))
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = aO + aa
	goto w
f:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ac = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if aT == 10 {
		goto A
	}
	aV = *(*int32)(unsafe.Add(a, uint32(o)+32))
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = aV + 1
B:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = ac + aW
	aX = Fn12335(m, l0, b+20)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	ae = 100
	aZ = *(*int32)(unsafe.Add(a, _consts[79]))
	af = m.T0[aZ].(func(*base.Module, int32) int32)(m, ae)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if af != 0 {
		goto C
	}
	Fn12324(m, l0)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	f = 0
	goto b
x:
	j = 65533
	goto y
z:
	if 31 < j {
		goto f
	}
	if 13 < uint32(j) {
		goto k
	}
	if int32(1)<<(uint(j)%32)&9728 == 0 {
		goto k
	}
	goto f
A:
	ad = 1
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = ad
	aU = *(*int32)(unsafe.Add(a, uint32(o)+28))
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = aU + ad
	goto B
g:
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(g+c))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	Fn12326(m, l0, 1, 63, 3, c, B, B, B, 9307908, b+16)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	f = c
	goto b
C:
	if ax&8 != 0 {
		goto D
	}
	w = 10000000
E:
	C = ae
	D = 0
	E = i
	F = af
	H = j
	J = aX
	l = C
	g = D
	d = E
	c = F
	G = H
	I = J
F:
	if I == 2097152 {
		goto G
	}
	h = I
H:
	if h <= 255 {
		goto I
	}
	if uint32(h) < 55296 {
		goto d
	}
	if uint32(h-57344) < 8190 {
		goto d
	}
	if 1048576 <= uint32(h-65536) {
		goto g
	}
d:
	if g+5 < l {
		goto J
	}
	if 0 < l {
		goto K
	}
	L = 1
L:
	bc = *(*int32)(unsafe.Add(a, _consts[80]))
	an = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, c, L)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if an != 0 {
		y = an
		ao = L
		goto l
	}
	Fn12324(m, l0)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	f = c
	goto b
D:
	w = 1000000000
	goto E
M:
	if d != 93 {
		goto d
	}
	if G != 93 {
		goto d
	}
	if h != 62 {
		goto d
	}
	a1 = 0
	*(*uint8)(unsafe.Add(a, uint32(g+c))) = uint8(a1)
	p = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ag = *(*int32)(unsafe.Add(a, uint32(p)+16))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if a2 == 10 {
		goto N
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(p)+32))
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = a4 + 1
O:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = ag + a5
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	if K == 0 {
		f = c
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if a6 != 0 {
		f = c
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(K)+100))
	if ai == 0 {
		goto m
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+361)))
	if a7&64 != 0 {
		goto m
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.T0[ai].(func(*base.Module, int32, int32, int32))(m, a8, c, g)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	f = c
	goto b
G:
	h = 65533
	goto H
I:
	if 31 < h {
		goto M
	}
	if 13 < uint32(h) {
		goto g
	}
	if int32(1)<<(uint(h)%32)&9728 != 0 {
		goto d
	}
	goto g
N:
	ah = 1
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = ah
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+28))
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = a3 + ah
	goto O
m:
	aj = *(*int32)(unsafe.Add(a, uint32(K)+68))
	if aj == 0 {
		f = c
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.T0[aj].(func(*base.Module, int32, int32, int32))(m, ba, c, g)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	f = c
	goto b
l:
	if uint32(d) <= 127 {
		goto P
	}
	e = g + y
	r = 0
	if e == r {
		z = r
		goto h
	}
	if d < 0 {
		z = r
		goto h
	}
	if 128 <= uint32(d) {
		goto Q
	}
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(d)
	z = 1
h:
	A = z
i:
	ap = A + g
R:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bl
	aq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aq
	q = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ar = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if bm == 10 {
		goto S
	}
	bo = *(*int32)(unsafe.Add(a, uint32(q)+32))
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = bo + 1
T:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = aq + ar
	bp = Fn12335(m, l0, b+20)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	C = ao
	D = ap
	E = G
	F = y
	H = h
	J = bp
	l = C
	g = D
	d = E
	c = F
	G = H
	I = J
	goto F
J:
	y = c
	ao = l
	goto l
U:
	*(*int32)(unsafe.Add(a, uint32(b))) = 9322145
	x = 0
	Fn12326(m, l0, 1, 63, 3, x, x, x, x, 8580213, b)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	f = c
	goto b
K:
	if uint32(w) <= uint32(l) {
		goto U
	}
	ak = 1
	al = int32(uint32(l+ak) >> (uint(ak) % 32))
	if w-al < l {
		goto V
	}
	am = al + l
W:
	L = am
	goto L
V:
	am = w
	goto W
P:
	*(*uint8)(unsafe.Add(a, uint32(g+y))) = uint8(d)
	ap = g + 1
	goto R
Q:
	bg = base.B2i32(uint32(d) < 2048)
	if uint32(d) < 2048 {
		goto X
	}
	if uint32(d) < 65536 {
		goto Y
	}
	if 1114111 < uint32(d) {
		z = r
		goto h
	}
	N = 1
	O = 240
	P = 18
	u = 12
n:
	bh = O | int32(uint32(d)>>(uint(P)%32))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bh)
	bi = int32(uint32(d)>>(uint(u)%32))&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(bi)
	if uint32(d) < 2048 {
		goto Z
	}
	bj = int32(uint32(d)>>(uint(u-6)%32))&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(bj)
	if N == 0 {
		goto aa
	}
	bk = int32(uint32(d)>>(uint(u-12)%32))&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(bk)
	A = e + 4 - e
	goto i
X:
	N = r
	O = 192
	P = 6
	u = 0
	goto n
Y:
	N = r
	O = 224
	P = 12
	u = 6
	goto n
Z:
	A = e + 2 - e
	goto i
aa:
	A = e + 3 - e
	goto i
S:
	as = 1
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = as
	bn = *(*int32)(unsafe.Add(a, uint32(q)+28))
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = bn + as
	goto T
}
func Fn12868(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var g, a, h, i, e, c, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A, B, C, D, E, F, G, H, I, J int32
	var K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int32
	var ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, aK, d, aL, f, aM, aN, aO int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = l, o, q, w, y, E, G, I, K, N, P, R, T, V, Z, ab
	_, _, _, _, _, _, _, _, _, _ = ad, af, ah, aj, al, an, ap, ar, aB, aE
	g = m.G0
	a = g - 1424
	m.G0 = a
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+28)))
	if h&8 != 0 {
		goto d
	}
	i = 0
	*(*uint8)(unsafe.Add(b, uint32(a)+416)) = uint8(i)
	if l5 != 0 {
		goto e
	}
	e = 9355702
f:
	if l4 != 0 {
		goto g
	}
	c = 9355702
h:
	switch l1 {
	case 0:
		goto d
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
	default:
	case 10:
		goto q
	case 11:
		goto r
	case 12:
		goto s
	case 13:
		goto t
	case 15:
		goto u
	case 17:
		goto v
	case 19:
		goto w
	case 21:
		goto x
	case 22:
		goto y
	case 23:
		goto z
	case 24:
		goto A
	case 25:
		goto B
	case 26:
		goto C
	case 27:
		goto D
	case 28:
		goto E
	case 29:
		goto F
	case 30:
		goto G
	case 31:
		goto H
	case 32:
		goto I
	case 33:
		goto J
	case 34:
		goto K
	case 35:
		goto L
	case 36:
		goto M
	case 37:
		goto N
	case 38:
		goto O
	case 39:
		goto P
	}
	az = Fn12623(m, 9349394)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	d = az
c:
	if d == 0 {
		goto d
	}
	aL = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if aL == 0 {
		goto Q
	}
R:
	if l3 != 0 {
		goto S
	}
	f = l2
T:
	Fn12869(m, l0, f, l1, d, l4, l5)
	b = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(b, _consts[78]))
	m.T0[aN].(func(*base.Module, int32))(m, d)
	b = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
d:
	m.G0 = a + 1424
	return
e:
	e = l5
	goto f
g:
	c = l4
	goto h
b:
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(a)+416)))
	if aD == 0 {
		goto U
	}
V:
	aG = 0
	*(*uint8)(unsafe.Add(b, uint32(a)+1415)) = uint8(aG)
	aH = Fn12623(m, a+416)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+412)) = aH
	aJ = Fn12642(m, a+412)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	d = aJ
	goto c
j:
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = c
	aB = Fn27917(m, a+416, 1000, 9311301, a+16)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
L:
	ax = Fn12623(m, 9303971)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	d = ax
	goto c
K:
	av = Fn12623(m, 9324065)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	d = av
	goto c
J:
	at = Fn12623(m, 9303464)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	d = at
	goto c
I:
	*(*int32)(unsafe.Add(b, uint32(a)+400)) = c
	ar = Fn27917(m, a+416, 1000, 9311056, a+400)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
H:
	*(*int32)(unsafe.Add(b, uint32(a)+384)) = c
	ap = Fn27917(m, a+416, 1000, 9311248, a+384)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
G:
	*(*int32)(unsafe.Add(b, uint32(a)+368)) = c
	an = Fn27917(m, a+416, 1000, 9305809, a+368)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
F:
	*(*int32)(unsafe.Add(b, uint32(a)+352)) = c
	al = Fn27917(m, a+416, 1000, 9305845, a+352)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
E:
	*(*int32)(unsafe.Add(b, uint32(a)+336)) = c
	aj = Fn27917(m, a+416, 1000, 9305882, a+336)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
M:
	*(*int32)(unsafe.Add(b, uint32(a)+320)) = c
	ah = Fn27917(m, a+416, 1000, 9326068, a+320)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
D:
	*(*int32)(unsafe.Add(b, uint32(a)+308)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+304)) = c
	af = Fn27917(m, a+416, 1000, 9309347, a+304)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
C:
	*(*int32)(unsafe.Add(b, uint32(a)+292)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+288)) = c
	ad = Fn27917(m, a+416, 1000, 9312159, a+288)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
B:
	*(*int32)(unsafe.Add(b, uint32(a)+272)) = c
	ab = Fn27917(m, a+416, 1000, 9303810, a+272)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
A:
	*(*int32)(unsafe.Add(b, uint32(a)+256)) = c
	Z = Fn27917(m, a+416, 1000, 9307210, a+256)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
z:
	X = Fn12623(m, 9303172)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	d = X
	goto c
y:
	*(*int32)(unsafe.Add(b, uint32(a)+240)) = c
	V = Fn27917(m, a+416, 1000, 9317598, a+240)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
x:
	*(*int32)(unsafe.Add(b, uint32(a)+224)) = c
	T = Fn27917(m, a+416, 1000, 9300903, a+224)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
w:
	*(*int32)(unsafe.Add(b, uint32(a)+208)) = c
	R = Fn27917(m, a+416, 1000, 9309501, a+208)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
P:
	*(*int32)(unsafe.Add(b, uint32(a)+192)) = c
	P = Fn27917(m, a+416, 1000, 9303630, a+192)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
O:
	*(*int32)(unsafe.Add(b, uint32(a)+176)) = c
	N = Fn27917(m, a+416, 1000, 9319934, a+176)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
v:
	*(*int32)(unsafe.Add(b, uint32(a)+164)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+160)) = c
	K = Fn27917(m, a+416, 1000, 9310537, a+160)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
u:
	*(*int32)(unsafe.Add(b, uint32(a)+144)) = c
	I = Fn27917(m, a+416, 1000, 9309540, a+144)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
t:
	*(*int32)(unsafe.Add(b, uint32(a)+132)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+128)) = c
	G = Fn27917(m, a+416, 1000, 9309148, a+128)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
s:
	*(*int32)(unsafe.Add(b, uint32(a)+112)) = c
	E = Fn27917(m, a+416, 1000, 9318371, a+112)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
r:
	C = Fn12623(m, 9318403)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = C
	goto c
q:
	A = Fn12623(m, 9326106)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = A
	goto c
p:
	*(*int32)(unsafe.Add(b, uint32(a)+96)) = c
	y = Fn27917(m, a+416, 1000, 9312135, a+96)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
N:
	*(*int32)(unsafe.Add(b, uint32(a)+80)) = c
	w = Fn27917(m, a+416, 1000, 9312290, a+80)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
o:
	u = Fn12623(m, 9320251)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = u
	goto c
n:
	s = Fn12623(m, 9319618)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = s
	goto c
m:
	*(*int32)(unsafe.Add(b, uint32(a)+64)) = c
	q = Fn27917(m, a+416, 1000, 9311329, a - -64)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
l:
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = c
	o = Fn27917(m, a+416, 1000, 9323693, a+48)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
k:
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = c
	l = Fn27917(m, a+416, 1000, 9345382, a+32)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
i:
	j = Fn12623(m, 9301590)
	b = m.M
	k = m.ExcPending
	if k == 0 {
		d = j
		goto c
	}
a:
	return
U:
	*(*int32)(unsafe.Add(b, uint32(a))) = l1
	aE = Fn27917(m, a+416, 1000, 9325333, a)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto V
Q:
	*(*int32)(unsafe.Add(b, uint32(l0)+40)) = l1
	goto R
S:
	f = l3
	goto T
}
func Fn14012(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ap, b, J, aq, ar, K, L, as, o, at, au, av, N, aw, ax, ay int32
	var az, p, aA, aB, aC, aD, aE, O, P, q, aF, aG, r, aH, Q, R int32
	var s, t, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, u, aT, aU int32
	var S, T, aV, aW, U, V, h, d, aX, aY, aZ, a0, a1, W, a2, a3 int32
	var a4, e, a5, a6, a7, X, a8, v, w, a9, ba, bb, bc, bd, be, bf int32
	var bg, bh, i, bi, bj, bk, Y, bl, bm, j, bn, bo, bp, bq, br, k int32
	var bs, bt, bu, bv, Z, aa, bw, ab, x, ac, ad, ae, y, bx, by, bz int32
	var bA, z, af, ag, f, bB, bC, bD, bE, bF, bG, ah, bH, bI, bJ, bK int32
	var bL, A, ai, aj, ak, B, bM, bN, bO, bP, C, al, g, bQ, bR, bS int32
	var l, bT, bU, bV, bW, bX, bY, bZ, b0, b1, am, b2, b3, D, b4, E int32
	var b5, b6, an, b7, n, b8, F, b9, ca, G, cb, c int32
	var cc, H, cd, I, ao, ce int64
	_, _ = bV, b0
	ap = m.G0
	b = ap - 8208
	m.G0 = b
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(J)+116))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+40)))
	if ar&8 != 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if K < 772 {
		goto e
	}
	if K == 65536 {
		goto e
	}
	o = 1
	H = 771
k:
	at = Fn15882(m, l1, H, 2)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at != 0 {
		goto q
	}
r:
	Fn14959(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Fn14960(m, 8977723, 2611, 8633974)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	p = 0
	Fn13931(m, l0, 80, 786691, p, p)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	c = p
b:
	m.G0 = b + 8208
	return c
s:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+40)))
	if aC&2 != 0 {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+952))
	if aD != 0 {
		goto l
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	*(*int32)(unsafe.Add(a, uint32(aE)+584)) = 0
l:
	if o != 0 {
		goto t
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	q = *(*int32)(unsafe.Add(a, uint32(P)+584))
	if uint32(q) < 33 {
		goto u
	}
v:
	Fn14959(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Fn14960(m, 8977723, 2646, 8633974)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	r = 0
	Fn13931(m, l0, 80, 786691, r, r)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	c = r
	goto b
e:
	L = 1
	as = *(*int32)(unsafe.Add(a, uint32(l0)+1856))
	if as == L {
		o = L
		H = 771
		goto k
	}
	cc = int64(*(*int32)(unsafe.Add(a, uint32(l0)+36)))
	o = 0
	H = cc
	goto k
a:
	return 0
q:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+1856))
	if av == 1 {
		goto w
	}
	N = l0 + 228
x:
	aw = Fn15884(m, l1, N, 32)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		goto s
	}
	goto r
w:
	N = 23326096
	goto x
f:
	aI = Fn15885(m, l1, t, s, 1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto m
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+96))
	aN = m.T0[aM].(func(*base.Module, int32, int32, int32) int32)(m, aK, l1, b+8204)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN == 0 {
		goto m
	}
	aP = Fn15882(m, l1, I, 1)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP != 0 {
		goto y
	}
m:
	Fn14959(m)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Fn14960(m, 8977723, 2664, 8633974)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	u = 0
	Fn13931(m, l0, 80, 786691, u, u)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	c = u
	goto b
u:
	Q = P + 588
	R = *(*int32)(unsafe.Add(a, uint32(l0)+684))
	if R == 0 {
		s = q
		t = Q
		I = 0
		goto f
	}
	cd = int64(*(*int32)(unsafe.Add(a, uint32(R))))
	s = q
	t = Q
	I = cd
	goto f
t:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+1948))
	if 32 < uint32(O) {
		goto v
	}
	s = O
	t = l0 + 1916
	I = 0
	goto f
y:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+1856))
	if aU == 1 {
		h = 2048
		goto g
	}
	S = 256
	T = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(T)+116))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+40)))
	if aW&8 != 0 {
		h = S
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if U < 772 {
		h = S
		goto g
	}
	if U == 65536 {
		goto z
	}
	V = 512
A:
	h = V
g:
	d = 0
	aX = Fn13785(m, l0, l1, h, d, d)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 0 {
		c = d
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+1856))
	if aZ == 1 {
		goto B
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1952)))
	if bp&1 != 0 {
		k = d
		goto h
	}
	bq = Fn13359(m, l0, 0)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq == 0 {
		c = d
		goto b
	}
	k = d
h:
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2408)))
	if bs != 65037 {
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+2416))
	if bt != 1 {
		goto C
	}
D:
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+1856))
	if b+8200 == Z {
		goto E
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = bw
	ab = 1
F:
	if ab != 1 {
		goto G
	}
	x = 0
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ac == x {
		goto H
	}
	y = ac
I:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if bx&1 != 0 {
		goto J
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = y + bA
n:
	af = z
K:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	f = af - ag
	bB = int32(uint32(ag+16777212) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(bB)
	bC = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	bD = int32(uint32(bC+65532) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(bD)
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))))
	bF = bE - 4
	*(*uint8)(unsafe.Add(a, uint32(f)+3)) = uint8(bF)
	bG = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	ah = base.B2i32(aa == 1)
	bH = Fn13460(m, l0, f, bG, ah)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH != 1 {
		goto L
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	bK = Fn13456(m, l0, ah, b, bJ)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if bK != 1 {
		goto M
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0)+252)) = ao
	if aa != 1 {
		goto N
	}
	A = 0
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ai == A {
		goto O
	}
	B = ai
P:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if bM&1 != 0 {
		goto Q
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = B + bP
o:
	al = C
R:
	ce = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(al-8))) = ce
c:
	g = 1
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+2400))
	if bQ != g {
		c = g
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+2304))
	if bR == 0 {
		c = g
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+1856))
	if bS == 1 {
		c = g
		goto b
	}
	l = Fn14229(m, 23329356)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if l != 0 {
		goto S
	}
	am = 2818
T:
	Fn14959(m)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	Fn14960(m, 8977723, am, 8633974)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	D = 0
	Fn13931(m, l0, 80, 786691, D, D)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	c = D
	goto b
z:
	V = 256
	goto A
i:
	Fn14959(m)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	Fn14960(m, 8977723, F, 8633974)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	G = 0
	Fn13931(m, l0, 80, 786691, G, G)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	c = G
	goto b
d:
	Fn15016(m, e)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	F = n
	goto i
B:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	Fn13588(m, a0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	W = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+952)) = W
	*(*int32)(unsafe.Add(a, uint32(l0)+1896)) = W
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+2416))
	if a2 != 1 {
		goto U
	}
V:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+2320))
	if a4 == 0 {
		goto p
	}
	e = Fn15015(m)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if e == 0 {
		goto W
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a7 = Fn13382(m, l0)
	a = m.M
	X = a7 & 255
	if uint32(X) <= 14 {
		goto X
	}
	v = 0
Y:
	if v == 0 {
		goto Z
	}
	w = 2730
	a9 = Fn15022(m, e, v)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 <= 0 {
		n = w
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+2320))
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+2324))
	bd = Fn15023(m, e, bb, bc)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd <= 0 {
		n = w
		goto d
	}
	bf = Fn15025(m, e, b, b+8200)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf <= 0 {
		n = w
		goto d
	}
	Fn15016(m, e)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	i = 0
	bi = Fn13454(m, l0, i, i)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi != 1 {
		goto aa
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	Y = 0
	bl = Fn13997(m, l0, b, bk, Y, Y)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl != 0 {
		k = i
		goto h
	}
	c = i
	goto b
p:
	j = 0
	bn = Fn13997(m, l0, j, j, j, j)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn != 0 {
		k = d
		goto h
	}
	c = d
	goto b
U:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+2424))
	if a3 != 1 {
		goto p
	}
	goto V
W:
	F = 2715
	goto i
X:
	a8 = *(*int32)(unsafe.Add(a, uint32(a6+X<<2)+840))
	v = a8
	goto Y
Z:
	n = 2721
	goto d
aa:
	F = 2738
	goto i
j:
	Fn14959(m)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	Fn14960(m, 8977723, E, 8633974)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	an = 0
	Fn13931(m, l0, 80, 786691, an, an)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	c = k
	goto b
C:
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+2284))
	if bu == 0 {
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+2424))
	if bv != 1 {
		goto c
	}
	goto D
E:
	ab = 0
	goto F
G:
	E = 2778
	goto j
H:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ad == 0 {
		z = x
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if ae == 0 {
		z = x
		goto n
	}
	y = ae
	goto I
J:
	by = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = y + by - bz
	goto K
L:
	E = 2787
	goto j
M:
	E = 2791
	goto j
N:
	*(*int64)(unsafe.Add(a, uint32(f)+30)) = ao
	goto c
O:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aj == 0 {
		C = A
		goto o
	}
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if ak == 0 {
		C = A
		goto o
	}
	B = ak
	goto P
Q:
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	al = B + bN - bO
	goto R
S:
	base.MemoryFill(m, b, int32(0), int32(8193))
	Fn13455(m, l, l0)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = Fn14239(m, l, b, 8192)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+2304))
	bY = m.T0[bX].(func(*base.Module, int32, int32) int32)(m, l0, b)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = Fn14230(m, l)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if bY == 1 {
		c = g
		goto b
	}
	am = 2828
	goto T
}
func Fn14049(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var ao, c, A, ap, aq, B, ar, d, q, as, at, C, au, av, aw, D int32
	var ax, ay, az, E, aA, aB, aC, F, aD, h, G, n, H, k, I, J int32
	var K, L, N, x, y, O, P, Q, R, S, r, s, o, e, T, U int32
	var V, aE, aF, W, aG, aH, aI, X, aJ, f, aK, aL, aM, aN, aO, aP int32
	var aQ, aR, aS, aT, Y, aU, t, p, Z, aa, ab, l, g, i, ac, aV int32
	var z, aW, aX, aY, ad, aZ, j, a0, a1, a2, a3, a4, ae, a5, a6, a7 int32
	var af, a8, ag, a9, ah, ba, bb, ai, bc, aj, bd, ak, be, bf, bg, al int32
	var bh, u, v, w, bi, am, bj, an, bk, bl, bm, b int32
	_ = bl
	ao = m.G0
	c = ao - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l4
	if l2 != -1 {
		d = l2
		goto j
	}
	A = Fn27955(m, l1)
	a = m.M
	if uint32(A) < 2147483647 {
		d = A
		goto j
	}
	Fn14959(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Fn14960(m, 8977795, 60, 8400525)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	B = 0
	Fn14961(m, 13, 151, B, B)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	b = -1
b:
	m.G0 = c + 32
	return b
j:
	if l4 == 0 {
		goto m
	}
n:
	q = -1
	if d < 0 {
		goto o
	}
	if d == 2147483647 {
		goto p
	}
	switch l3 - 4096 {
	case 0:
		goto q
	case 1:
		f = d
		goto d
	case 2:
		goto r
	default:
	case 4:
		goto s
	}
	Fn14959(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Fn14960(m, 8977795, 109, 8400525)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	X = 0
	Fn14961(m, 13, 160, X, X)
	a = m.M
	aJ = m.ExcPending
	if aJ == 0 {
		b = q
		goto b
	}
a:
	return 0
m:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 10246
	goto n
o:
	Fn14959(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn14960(m, 8977795, 68, 8400525)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	C = 0
	Fn14961(m, 13, 524550, C, C)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	b = q
	goto b
p:
	Fn14959(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn14960(m, 8977795, 71, 8400525)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	D = 0
	Fn14961(m, 13, 151, D, D)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	b = q
	goto b
d:
	if l5 <= 0 {
		goto k
	}
	if l5 <= f {
		goto k
	}
	Fn14959(m)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Fn14960(m, 8977795, 114, 8400525)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l5
	Fn14961(m, 13, 152, 8889050, c)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	b = -1
	goto b
t:
	f = int32(uint32(d) >> 1)
	goto d
q:
	if d == 0 {
		goto u
	}
	h = l1
	G = 0
	n = d
v:
	if n <= 0 {
		goto w
	}
	H = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	k = H & 255
	if 0 <= H {
		r = k
		s = 1
		goto h
	}
	if k&224 == 192 {
		goto x
	}
	if k&240 == 224 {
		goto y
	}
	if k&248 != 240 {
		goto z
	}
	if uint32(n) < 4 {
		goto A
	}
	y = -3
	O = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if O&192 != 128 {
		o = y
		goto e
	}
	P = int32(*(*int8)(unsafe.Add(a, uint32(h)+2)))
	if -65 < P {
		o = y
		goto e
	}
	Q = int32(*(*int8)(unsafe.Add(a, uint32(h)+3)))
	if -65 < Q {
		o = y
		goto e
	}
	R = O<<12&258048 | k<<18&1835008
	if uint32(R-1114112) < 4293918720 {
		goto B
	}
	S = 63
	r = Q&S | P&S<<6 | R
	s = 4
h:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = r
	o = s
e:
	e = o
c:
	if e < 0 {
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if 1114111 < uint32(T) {
		goto i
	}
	if T&2095104 == 55296 {
		goto i
	}
	U = G + 1
	V = n - e
	if V != 0 {
		h = h + e
		G = U
		n = V
		goto v
	}
	f = U
	goto d
s:
	if d&3 != 0 {
		goto C
	}
	f = int32(uint32(d) >> 2)
	goto d
r:
	if d&1 == 0 {
		goto t
	}
	Fn14959(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Fn14960(m, 8977795, 80, 8400525)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	E = 0
	Fn14961(m, 13, 129, E, E)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	b = q
	goto b
C:
	Fn14959(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn14960(m, 8977795, 88, 8400525)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	F = 0
	Fn14961(m, 13, 133, F, F)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	b = q
	goto b
u:
	f = 0
	goto d
D:
	Fn14959(m)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Fn14960(m, 8977795, 99, 8400525)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	W = 0
	Fn14961(m, 13, 134, W, W)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	b = -1
	goto b
i:
	goto D
w:
	e = 0
	goto c
x:
	if n == 1 {
		goto E
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if I&192 != 128 {
		goto F
	}
	J = k << 6 & 1984
	if uint32(J) < 128 {
		goto G
	}
	r = I&63 | J
	s = 2
	goto h
E:
	e = -1
	goto c
F:
	e = -3
	goto c
G:
	e = -4
	goto c
y:
	if uint32(n) < 3 {
		goto H
	}
	K = -3
	L = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if L&192 != 128 {
		o = K
		goto e
	}
	N = int32(*(*int8)(unsafe.Add(a, uint32(h)+2)))
	if -65 < N {
		o = K
		goto e
	}
	x = L<<6&4032 | k<<12&61440
	if uint32(x) < 2048 {
		goto I
	}
	if x&63488 != 55296 {
		goto J
	}
	e = -2
	goto c
H:
	e = -1
	goto c
I:
	e = -4
	goto c
J:
	r = x | N&63
	s = 3
	goto h
z:
	e = -2
	goto c
A:
	e = -1
	goto c
B:
	e = -4
	goto c
k:
	if l6 <= 0 {
		goto l
	}
	if f <= l6 {
		goto l
	}
	Fn14959(m)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Fn14960(m, 8977795, 120, 8400525)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l6
	Fn14961(m, 13, 151, 8889038, c+16)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	b = -1
	goto b
l:
	aQ = Fn14051(m, l1, d, l3, 9384, c+24)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ < 0 {
		goto K
	}
	t = 4097
	p = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if p&1 != 0 {
		l = t
		g = 18
		goto f
	}
	if p&2 != 0 {
		l = t
		g = 19
		goto f
	}
	if p&16 != 0 {
		l = t
		g = 22
		goto f
	}
	if p&4 != 0 {
		l = t
		g = 20
		goto f
	}
	if p&2048 != 0 {
		goto L
	}
	Z = p & 256
	if Z != 0 {
		goto M
	}
	aa = 4096
N:
	if Z != 0 {
		goto O
	}
	ab = 12
P:
	l = aa
	g = ab
f:
	if l0 == 0 {
		b = g
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i != 0 {
		goto Q
	}
	z = Fn14086(m, g)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if z == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = z
	j = z
S:
	if l3 == l {
		goto T
	}
	switch l - 4097 {
	case 0:
		goto U
	case 1:
		goto V
	case 2:
		goto W
	case 3:
		goto X
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	be = Fn14051(m, l1, d, l3, 9387, c+28)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if 0 <= be {
		goto Y
	}
	al = -1
	if i != 0 {
		b = al
		goto b
	}
	Fn14084(m, j)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	b = al
	goto b
K:
	Fn14959(m)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Fn14960(m, 8977795, 127, 8400525)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	Y = 0
	Fn14961(m, 13, 124, Y, Y)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	b = -1
	goto b
L:
	l = 4098
	g = 30
	goto f
M:
	aa = 4100
	goto N
O:
	ab = 28
	goto P
Q:
	ac = 0
	Fn14085(m, i, ac, ac)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = g
	j = i
	goto S
R:
	Fn14959(m)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	Fn14960(m, 8977795, 165, 8400525)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	ad = 0
	Fn14961(m, 13, 524301, ad, ad)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	b = -1
	goto b
T:
	a0 = Fn14081(m, j, l1, d)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 != 0 {
		b = g
		goto b
	}
	if i == 0 {
		goto Z
	}
aa:
	Fn14959(m)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	Fn14960(m, 8977795, 177, 8400525)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	ae = 0
	Fn14961(m, 13, 524301, ae, ae)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	b = -1
	goto b
Z:
	Fn14084(m, j)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto aa
g:
	w = Fn15838(m, u+1, 8977795, 229)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = w
	if w == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = w
	an = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(j))) = an
	bk = 0
	*(*uint8)(unsafe.Add(a, uint32(an+w))) = uint8(bk)
	bl = Fn14051(m, l1, d, l3, v, c+20)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	b = g
	goto b
U:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	u = f
	v = 9389
	goto g
W:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	if 536870912 <= f {
		goto ac
	}
	ak = f << 2
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ak
	u = ak
	v = 9386
	goto g
V:
	if !(1073741824 <= f) {
		ah = f << 1
		*(*int32)(unsafe.Add(a, uint32(c)+28)) = ah
		u = ah
		v = 9385
		goto g
	}
	Fn14959(m)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	Fn14960(m, 8977795, 192, 8400525)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	af = 0
	Fn14961(m, 13, 151, af, af)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	ag = -1
	if i != 0 {
		b = ag
		goto b
	}
	Fn14084(m, j)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	b = ag
	goto b
ac:
	Fn14959(m)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	Fn14960(m, 8977795, 205, 8400525)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ai = 0
	Fn14961(m, 13, 151, ai, ai)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	aj = -1
	if i != 0 {
		b = aj
		goto b
	}
	Fn14084(m, j)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	b = aj
	goto b
Y:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+28))
	u = bg
	v = 9388
	goto g
ab:
	am = -1
	if i != 0 {
		b = am
		goto b
	}
	Fn14084(m, j)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	b = am
	goto b
}
func Fn16080(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ap, aq, J, ar, as, at, au, av, aw, ax, K, ay, q, az, L, aA int32
	var aB, aC, N, aD, aE, aF, aG, aH, O, aI, aJ, d, e, aK, b, aL int32
	var aM, u, c, aN, f, aO, aP, aQ, aR, P, aS, aT, Q, aU, aV, R int32
	var aW, aX, aY, aZ, a0, a1, S, a2, a3, h, a4, T, a5, a6, r, i int32
	var a7, U, a8, a9, s, j, ba, V, bb, bc, v, bd, W, be, bf, g int32
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, o, X, bq, k, w, br int32
	var bs, bt, x, y, z, Y, Z, aa, A, ab, B, C, ac, D, ad, ae int32
	var bu, E, af, F, ag, ah, bv, l, ai, bw, bx, by, bz, bA, bB, bC int32
	var bD, bE, bF, t, bG, bH, bI, bJ, aj, bK, G, ak, al, bL, bM, bN int32
	var am, an, bO, bP, H, bQ, I, n, bR, bS, bT, bU, bV, bW, bX, bY int32
	var p, bZ int32
	var ao int64
	_, _, _, _, _, _, _ = aM, aX, bh, bm, bx, bC, bM
	if l0 != 0 {
		goto e
	}
	if l1 != 0 {
		goto e
	}
	if l2 != 0 {
		goto e
	}
	Fn14959(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Fn14960(m, 8976608, 707, 8791598)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	J = 0
	Fn14961(m, 8, 524550, J, J)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	return 0
e:
	if l1 != 0 {
		goto t
	}
u:
	if l2 == 0 {
		goto h
	}
	au = Fn16073(m, l2)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto h
	}
v:
	Fn14959(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn14960(m, 8976608, 714, 8791598)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	K = 0
	Fn14961(m, 8, 102, K, K)
	a = m.M
	ay = m.ExcPending
	if ay == 0 {
		return 0
	}
a:
	return 0
h:
	if l0 != 0 {
		goto w
	}
	L = Fn14047(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if L != 0 {
		d = L
		goto i
	}
	Fn14959(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn14960(m, 8976608, 727, 8791598)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	N = 0
	Fn14961(m, 8, 524301, N, N)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	return 0
t:
	as = Fn16072(m, l1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as != 0 {
		goto v
	}
	goto u
i:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	e = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	aK = m.G0
	b = aK - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ao
	*(*int64)(unsafe.Add(a, uint32(b))) = ao
	aL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aL != 0 {
		p = e
		goto d
	}
	aM = 25508384
	u = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, _consts[82])) = u + 1
	if u < 1502 {
		p = e
		goto d
	}
	c = Fn16084(m, d)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if c == 0 {
		p = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	f = Fn15838(m, 8, 8976608, 796)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if f == 0 {
		n = e
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aP == 0 {
		goto j
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+16))
	if aR == 0 {
		goto j
	}
	P = Fn15838(m, 8, 8976608, 799)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	if P == 0 {
		n = e
		goto b
	}
j:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if aT != 0 {
		goto x
	}
y:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aV != 0 {
		goto z
	}
A:
	aX = Fn15816(m, 64)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = Fn16044(m, 25699264, 10203)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == 0 {
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[83]))
	if a1 == 0 {
		goto f
	}
	S = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[84]))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if base.B2i32(a3 == 1) == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h == 0 {
		r = S
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[85]))
	T = Fn15738(m, a4, h)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if T == 0 {
		r = S
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	r = a6
k:
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if i == 0 {
		s = r
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	a7 = *(*int32)(unsafe.Add(a, _consts[85]))
	U = Fn15738(m, a7, i)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if U == 0 {
		s = r
		goto l
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	s = a9
l:
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j == 0 {
		v = s
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(j))) = 2
	ba = *(*int32)(unsafe.Add(a, _consts[85]))
	V = Fn15738(m, ba, j)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if V == 0 {
		v = s
		goto m
	}
	bc = *(*int32)(unsafe.Add(a, uint32(V)+4))
	v = bc
m:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(f))) = 3
	bd = *(*int32)(unsafe.Add(a, _consts[85]))
	W = Fn15738(m, bd, f)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if W != 0 {
		goto B
	}
	g = v
C:
	if g == 0 {
		goto D
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+28))
	X = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if X != bq {
		I = 0
		goto n
	}
	k = 0
	w = *(*int32)(unsafe.Add(a, uint32(o)+12))
	br = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if w != br {
		l = k
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(g)+16))
	x = 0
	if w == x {
		B = x
		goto o
	}
	y = bs
	z = bt
	Y = w
E:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if Z == aa {
		goto F
	}
	B = Z - aa
o:
	if B != 0 {
		l = k
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	ac = 0
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	if base.B2i32(C == ac) == base.B2i32(D != ac) {
		l = k
		goto c
	}
	if C != 0 {
		goto G
	}
	ad = 9355702
H:
	if D != 0 {
		goto I
	}
	ae = 9355702
J:
	bu = Fn27948(m, ad, ae)
	a = m.M
	if bu != 0 {
		l = k
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(o)+4))
	af = 0
	F = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if base.B2i32(E == af) == base.B2i32(F != af) {
		l = k
		goto c
	}
	if E != 0 {
		goto K
	}
	ag = 9355702
L:
	if F != 0 {
		goto M
	}
	ah = 9355702
N:
	bv = Fn27948(m, ag, ah)
	a = m.M
	l = base.B2i32(bv == 0)
c:
	if l != 0 {
		goto O
	}
	ai = k
P:
	I = ai
n:
	n = I
b:
	bR = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn15841(m, bR, 8976608, 858)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn15841(m, bT, 8976608, 858)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn15841(m, bV, 8976608, 858)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	Fn15841(m, f, 8976608, 858)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	Fn14046(m, c)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	p = n
d:
	m.G0 = b + 32
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	Fn14046(m, d)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	return p
Q:
	aE = Fn16077(m, q)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		d = q
		goto i
	}
	Fn14959(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn14960(m, 8976608, 735, 8791598)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	O = 0
	Fn14961(m, 8, 102, O, O)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Fn14046(m, q)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	return 0
w:
	q = Fn16071(m, l0, 1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if q != 0 {
		goto Q
	}
	return 0
x:
	Q = Fn15838(m, 8, 8976608, 801)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q
	if Q == 0 {
		n = e
		goto b
	}
	goto y
z:
	R = Fn15838(m, 8, 8976608, 803)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R
	if R == 0 {
		n = e
		goto b
	}
	goto A
p:
	Fn14959(m)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	Fn14960(m, 8976608, 845, 8489941)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	H = 0
	Fn14961(m, 8, 524303, H, H)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	I = H
	goto n
R:
	G = t<<2 | b - 4
	ak = t + 1
S:
	al = *(*int32)(unsafe.Add(a, uint32(G)))
	if al != 0 {
		goto T
	}
q:
	am = 1
	an = ak - am
	if uint32(am) < uint32(an) {
		G = G - 4
		ak = an
		goto S
	}
	goto p
f:
	Fn14959(m)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	Fn14960(m, 8976608, 807, 8489941)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	aj = 0
	Fn14961(m, 8, 786704, aj, aj)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	n = e
	goto b
U:
	bG = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bG & -14
	bH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = bH
	goto d
g:
	goto R
B:
	bf = *(*int32)(unsafe.Add(a, uint32(W)+4))
	g = bf
	goto C
r:
	if j == 0 {
		goto s
	}
	bw = *(*int32)(unsafe.Add(a, _consts[85]))
	bx = Fn15736(m, bw, j)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, _consts[85]))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+56))
	if bA == 0 {
		goto s
	}
	t = 2
	goto g
D:
	if h != 0 {
		goto V
	}
W:
	if i == 0 {
		goto r
	}
	bl = *(*int32)(unsafe.Add(a, _consts[85]))
	bm = Fn15736(m, bl, i)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, _consts[85]))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+56))
	if bp == 0 {
		goto r
	}
	t = 1
	goto g
V:
	bg = *(*int32)(unsafe.Add(a, _consts[85]))
	bh = Fn15736(m, bg, h)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, _consts[85]))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+56))
	if bk != 0 {
		goto p
	}
	goto W
F:
	A = 1
	ab = Y - A
	if ab != 0 {
		y = y + A
		z = z + A
		Y = ab
		goto E
	}
	B = x
	goto o
G:
	ad = C
	goto H
I:
	ae = D
	goto J
K:
	ag = E
	goto L
M:
	ah = F
	goto N
O:
	ai = X
	goto P
s:
	bB = *(*int32)(unsafe.Add(a, _consts[85]))
	bC = Fn15736(m, bB, f)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, _consts[85]))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+56))
	if bF == 0 {
		goto U
	}
	t = 3
	goto g
T:
	bL = *(*int32)(unsafe.Add(a, _consts[85]))
	bM = Fn15737(m, bL, al)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto q
	goto q
}
func Fn17097(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var i, aZ, a0, ci, a1, cj, L, ck, N, a2, aa, cl, cm, cn, a3, co int32
	var cp, cq, cr, a4, O, t, cs, P, H, F, ab, ac, ad, ct, a5, cu int32
	var ae, Q, a6, a7, a8, af, a9, ba, ag, ah, bb, bc, ai, aj, bd, ak int32
	var al, be, am, an, bf, bg, bh, bi, bj, bk, bl, bm, cv, ao, bn, bo int32
	var ap, bp, aq, ar, bq, as, at, br, au, av, bs, bt, aw, cw, w, x int32
	var cx, bu, cy, bv, bw, b, cz, ax, cA, cB, bx, by, cC, bz, v, cD int32
	var c, cE, cF, bA, cG, ay, cH, d, cI, e, cJ, f, cK, g, cL, az int32
	var cM, cN, cO, cP, cQ, cR, cS, cT, cU, aA, cV, bB, bC, cW, bD, bE int32
	var cX, cY, bF, bG, R, bH, aB, S, cZ, c0, c1, c2, aC, aD, bI, bJ int32
	var bK, aE, bL, c3, bM, bN, bO, bP, bQ, I, bR, bS, c4, bT, c5, c6 int32
	var aF, c7, c8, c9, aG, T, da, db, dc, G, u, dd, J, de, df, dg int32
	var dh, di, dj, dk, dl, dm, dn, K, U, bU, bV, do, bW, dp, bX, dq int32
	var dr, aH, aI, aJ, bY, ds, dt, bZ, b0, V, W, X, b1, b2, b3, b4 int32
	var b5, b6, j, k, l, n, o, p, q, r, s, du, dv, b7, dw, y int32
	var z, A, B, C, D, E, aK, b8, aL, h, aM, aN, aO, aP, aQ, aR int32
	var dx, dy, dz, dA, b9, dB, ca, aS, dC, Y, cb, Z, aT, aU, cc, cd int32
	var dD, dE, aV, aW, aX, ce, dF, dG, aY, dH, dI, cf, cg, dJ, dK, dL int32
	var ch int32
	i = 0
	aZ = l0 + 8
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if a0 == i {
		goto l
	}
	L = a0
m:
	if l1 == 0 {
		goto n
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = 0
	cs = m.G0
	P = cs - 16
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = l4
	H = *(*int32)(unsafe.Add(a, uint32(O)+8))
	F = *(*int32)(unsafe.Add(a, uint32(H)+40))
	if F != 0 {
		goto o
	}
	w = i
p:
	x = Fn15111(m, L)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(O)+44))
	cy = *(*int32)(unsafe.Add(a, uint32(O)+48))
	if l5 < 0 {
		goto e
	}
	if w == 0 {
		goto e
	}
	bv = 0
	if x <= bv {
		y = bv
		z = t
		A = i
		B = i
		C = i
		D = i
		E = i
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bw != 0 {
		goto q
	}
r:
	b = Fn14112(m, 0, P+12, l5, 23592508)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if b == 0 {
		goto s
	}
	ax = 104
	cA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	if x != cB {
		goto t
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+12))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(cC)+8))
	v = *(*int32)(unsafe.Add(a, uint32(bx)))
	cD = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(cD) < uint32(v) {
		goto u
	}
	c = Fn14312(m, bu)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if c == 0 {
		goto v
	}
	Fn14317(m, c)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	bA = Fn14319(m, c)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	ay = Fn14319(m, c)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if ay == 0 {
		goto w
	}
	d = Fn15839(m, v, 8975277, 357)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	e = Fn15744(m, 2, w, 8975277, 358)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	f = Fn15839(m, x, 8975277, 359)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	if d == 0 {
		y = c
		z = t
		A = b
		B = d
		C = i
		D = e
		E = f
		goto c
	}
	if e == 0 {
		y = c
		z = t
		A = b
		B = d
		C = i
		D = e
		E = f
		goto c
	}
	if f == 0 {
		y = c
		z = t
		A = b
		B = d
		C = i
		D = e
		E = f
		goto c
	}
	g = Fn14790(m, H)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	if g == 0 {
		goto x
	}
	az = 375
	cM = *(*int32)(unsafe.Add(a, uint32(b)))
	cN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cO = Fn14805(m, H, g, cM, cN, c)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	if cO == 0 {
		goto y
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(O)+16))
	cR = Fn14812(m, H, g, 0, g, cQ, c)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	if cR == 0 {
		goto z
	}
	cT = Fn14807(m, H, g, bA, ay, c)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	if cT == 0 {
		goto A
	}
	aA = 383
	if w < 0 {
		goto B
	}
	cV = Fn14352(m, bA, e, w, 0, 1)
	a = m.M
	bB = cV
C:
	if bB < 0 {
		goto D
	}
	bC = w + e
	if w < 0 {
		goto E
	}
	cW = Fn14352(m, ay, bC, w, 0, 1)
	a = m.M
	bD = cW
F:
	if bD < 0 {
		goto G
	}
	bE = 0
	cX = Fn17092(m, d, v, e, w<<1, bE, bE, L, bu, cy)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	if cX == 0 {
		goto H
	}
	bF = 388
	if v == 0 {
		j = c
		k = ax
		l = t
		n = bF
		o = b
		p = d
		q = g
		r = e
		s = f
		goto b
	}
	bG = v & 3
	R = 0
	if 4 <= uint32(v) {
		goto I
	}
	bI = R
	bJ = R
J:
	bK = bI
	aE = bJ + d
	bL = bG
K:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	bM = bK | c3
	bN = 1
	bO = bL - bN
	if bO != 0 {
		bK = bM
		aE = aE + bN
		bL = bO
		goto K
	}
	bP = bM
L:
	if bP == 0 {
		goto M
	}
	bQ = 0
	if v != 1 {
		goto N
	}
	T = bQ
O:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(T+d))))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(T+by))))
	dc = da ^ db
	*(*uint8)(unsafe.Add(a, uint32(T+l1))) = uint8(dc)
P:
	G = 524294
	u = Fn15015(m)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	if u == 0 {
		goto Q
	}
	J = 406
	de = Fn15021(m, u, L)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	if de == 0 {
		j = c
		k = G
		l = u
		n = J
		o = b
		p = d
		q = g
		r = e
		s = f
		goto b
	}
	dg = Fn15023(m, u, e, w)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	if dg == 0 {
		j = c
		k = G
		l = u
		n = J
		o = b
		p = d
		q = g
		r = e
		s = f
		goto b
	}
	di = Fn15023(m, u, l1, v)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	if di == 0 {
		j = c
		k = G
		l = u
		n = J
		o = b
		p = d
		q = g
		r = e
		s = f
		goto b
	}
	dk = Fn15023(m, u, bC, w)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	if dk == 0 {
		j = c
		k = G
		l = u
		n = J
		o = b
		p = d
		q = g
		r = e
		s = f
		goto b
	}
	dm = Fn15024(m, u, f, 0)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	if dm == 0 {
		j = c
		k = G
		l = u
		n = J
		o = b
		p = d
		q = g
		r = e
		s = f
		goto b
	}
	K = 0
	if x == K {
		goto R
	}
	if x != 1 {
		goto S
	}
	aJ = K
	bY = K
T:
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(f+aJ))))
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(bz+aJ))))
	bZ = bY | (ds ^ dt)
U:
	b0 = bZ
V:
	if b0 != 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = v
	aL = 1
	h = c
	aM = u
	aN = b
	aO = d
	aP = g
	aQ = e
	aR = f
f:
	Fn15841(m, aO, 8975277, 422)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	Fn15841(m, aQ, 8975277, 423)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	Fn15841(m, aR, 8975277, 424)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	Fn14787(m, aP)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	if h != 0 {
		goto X
	}
g:
	Fn14316(m, h)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	Fn14126(m, aN, 23592508)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	Fn15016(m, aM)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	m.G0 = P + 16
	ch = aL
Y:
	return ch
l:
	ci = *(*int32)(unsafe.Add(a, uint32(l0)))
	a1 = Fn17073(m, aZ, ci)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if a1 == 0 {
		ch = i
		goto Y
	}
	L = a1
	goto m
a:
	return 0
n:
	ck = m.G0
	N = ck - 16
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = l4
	a2 = 0
	aa = Fn14112(m, a2, N+12, l5, 23592508)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if aa == 0 {
		goto Z
	}
	cp = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = cq
	Fn14126(m, aa, 23592508)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	a4 = 1
aa:
	m.G0 = N + 16
	return base.B2i32(a4 != 0)
Z:
	Fn14959(m)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	Fn14960(m, 8975277, 77, 8772349)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	a3 = 0
	Fn14961(m, 53, 104, a3, a3)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	a4 = a2
	goto aa
o:
	ab = 0
	ac = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ad = ac - 1
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(F)+16)))
	if ct&4 != 0 {
		goto ab
	}
	if ac == 0 {
		goto ac
	}
	cv = *(*int32)(unsafe.Add(a, uint32(F)))
	ao = *(*int32)(unsafe.Add(a, uint32(cv+ad<<2)))
	bn = 0
	bo = 16
	ap = int32(uint32(ao) >> (uint(bo) % 32))
	if ap != 0 {
		goto ad
	}
	bp = bn
ae:
	if ap != 0 {
		goto af
	}
	aq = ao
ag:
	ar = int32(uint32(aq) >> 8)
	if ar != 0 {
		goto ah
	}
	bq = 0
ai:
	if ar != 0 {
		goto aj
	}
	as = aq
ak:
	at = int32(uint32(as) >> 4)
	if at != 0 {
		goto al
	}
	br = 0
am:
	if at != 0 {
		goto an
	}
	au = as
ao:
	av = int32(uint32(au) >> 2)
	if av != 0 {
		goto ap
	}
	bs = 0
aq:
	if av != 0 {
		goto ar
	}
	bt = au
as:
	aw = ad<<5 | base.B2i32(ao != bn) | bp | bq | br | bs + base.B2i32(1 < uint32(bt))
h:
	cw = base.I32_div_s(aw+7, int32(8))
	w = cw
	goto p
ab:
	a5 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if 0 < a5 {
		goto at
	}
	bl = ab
au:
	if ac != 0 {
		goto av
	}
	bm = 0
aw:
	aw = bm
	goto h
at:
	cu = *(*int32)(unsafe.Add(a, uint32(F)))
	ae = cu
	Q = ad
	a6 = ab
	a7 = a5
	a8 = ab
ax:
	if Q != 0 {
		goto ay
	}
	af = -1
az:
	a9 = 0
	ba = 16
	ag = *(*int32)(unsafe.Add(a, uint32(ae)))
	ah = int32(uint32(ag) >> (uint(ba) % 32))
	if ah != 0 {
		goto aA
	}
	bb = a9
aB:
	bc = 0
	if ah != 0 {
		goto aC
	}
	ai = ag
aD:
	aj = int32(uint32(ai) >> 8)
	if aj != 0 {
		goto aE
	}
	bd = bc
aF:
	if aj != 0 {
		goto aG
	}
	ak = ai
aH:
	al = int32(uint32(ak) >> 4)
	if al != 0 {
		goto aI
	}
	be = 0
aJ:
	if al != 0 {
		goto aK
	}
	am = ak
aL:
	an = int32(uint32(am) >> 2)
	if an != 0 {
		goto aM
	}
	bf = 0
aN:
	if an != 0 {
		goto aO
	}
	bg = am
aP:
	if Q != 0 {
		goto aQ
	}
	bh = bb | base.B2i32(ag != bc) | bd | be | bf + base.B2i32(1 < uint32(bg))
aR:
	bi = (af^-1)&32 + a6 + bh
	bj = 1
	bk = a7 - bj
	if bk != 0 {
		ae = ae + 4
		Q = Q - bj
		a6 = bi
		a7 = bk
		a8 = af
		goto ax
	}
	bl = bi
	goto au
ay:
	af = a8
	goto az
aA:
	bb = ba
	goto aB
aC:
	ai = ah
	goto aD
aE:
	bd = 8
	goto aF
aG:
	ak = aj
	goto aH
aI:
	be = 4
	goto aJ
aK:
	am = al
	goto aL
aM:
	bf = 2
	goto aN
aO:
	bg = an
	goto aP
aQ:
	bh = a9
	goto aR
av:
	bm = bl
	goto aw
ac:
	aw = 0
	goto h
ad:
	bp = bo
	goto ae
af:
	aq = ap
	goto ag
ah:
	bq = 8
	goto ai
aj:
	as = ar
	goto ak
al:
	br = 4
	goto am
an:
	au = at
	goto ao
ap:
	bs = 2
	goto aq
ar:
	bt = av
	goto as
c:
	aK = 0
	b8 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if b8 == aK {
		aL = aK
		h = y
		aM = z
		aN = A
		aO = B
		aP = C
		aQ = D
		aR = E
		goto f
	}
	base.MemoryFill(m, l1, int32(0), b8)
	aL = aK
	h = y
	aM = z
	aN = A
	aO = B
	aP = C
	aQ = D
	aR = E
	goto f
e:
	y = 0
	z = t
	A = i
	B = i
	C = i
	D = i
	E = i
	goto c
q:
	base.MemoryFill(m, l1, int32(255), bw)
	goto r
b:
	Fn14959(m)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	Fn14960(m, 8975277, n, 8452582)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	b7 = 0
	Fn14961(m, 53, k, b7, b7)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	y = j
	z = l
	A = o
	B = p
	C = q
	D = r
	E = s
	goto c
i:
	j = b2
	k = b3
	l = t
	n = b4
	o = b5
	p = i
	q = b6
	r = i
	s = i
	goto b
d:
	b1 = 0
	b2 = b1
	b3 = V
	b4 = W
	b5 = X
	b6 = b1
	goto i
s:
	V = 100
	W = 325
	X = 0
	goto d
t:
	V = ax
	W = 330
	X = b
	goto d
u:
	V = 107
	W = 338
	X = b
	goto d
v:
	V = 524291
	W = 344
	X = b
	goto d
w:
	b2 = c
	b3 = 524291
	b4 = 353
	b5 = b
	b6 = 0
	goto i
x:
	j = c
	k = 524304
	l = t
	n = 366
	o = b
	p = d
	q = 0
	r = e
	s = f
	goto b
y:
	j = c
	k = 524304
	l = t
	n = az
	o = b
	p = d
	q = g
	r = e
	s = f
	goto b
z:
	j = c
	k = 524304
	l = t
	n = az
	o = b
	p = d
	q = g
	r = e
	s = f
	goto b
A:
	j = c
	k = 524304
	l = t
	n = az
	o = b
	p = d
	q = g
	r = e
	s = f
	goto b
B:
	bB = -1
	goto C
D:
	j = c
	k = 786691
	l = t
	n = aA
	o = b
	p = d
	q = g
	r = e
	s = f
	goto b
E:
	bD = -1
	goto F
G:
	j = c
	k = 786691
	l = t
	n = aA
	o = b
	p = d
	q = g
	r = e
	s = f
	goto b
H:
	j = c
	k = 786691
	l = t
	n = aA
	o = b
	p = d
	q = g
	r = e
	s = f
	goto b
I:
	bH = R
	aB = R
aS:
	S = aB + d
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(S+1))))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(S+2))))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(S+3))))
	aC = bH | cZ | c0 | c1 | c2
	aD = aB + 4
	if v&-4 != aD {
		bH = aC
		aB = aD
		goto aS
	}
	if bG == 0 {
		bP = aC
		goto L
	}
	bI = aC
	bJ = aD
	goto J
M:
	j = c
	k = ax
	l = 0
	n = bF
	o = b
	p = d
	q = g
	r = e
	s = f
	goto b
N:
	I = bQ
aT:
	bR = I + l1
	bS = I + d
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	bT = I + by
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	c6 = c4 ^ c5
	*(*uint8)(unsafe.Add(a, uint32(bR))) = uint8(c6)
	aF = 1
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(bS+aF))))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(bT+aF))))
	c9 = c7 ^ c8
	*(*uint8)(unsafe.Add(a, uint32(bR+aF))) = uint8(c9)
	aG = I + 2
	if v&-2 != aG {
		I = aG
		goto aT
	}
	if v&1 == 0 {
		goto P
	}
	T = aG
	goto O
Q:
	j = c
	k = G
	l = 0
	n = 397
	o = b
	p = d
	q = g
	r = e
	s = f
	goto b
R:
	b0 = 0
	goto V
S:
	U = K
	bU = K
aU:
	bV = f + U
	do = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	bW = bz + U
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	bX = 1
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(bV+bX))))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(bW+bX))))
	aH = bU | (do ^ dp) | (dq ^ dr)
	aI = U + 2
	if x&-2 != aI {
		U = aI
		bU = aH
		goto aU
	}
	if x&1 == 0 {
		bZ = aH
		goto U
	}
	aJ = aI
	bY = aH
	goto T
W:
	j = c
	k = 102
	l = u
	n = 411
	o = b
	p = d
	q = g
	r = e
	s = f
	goto b
X:
	b9 = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if b9 != 0 {
		goto aV
	}
	dB = *(*int32)(unsafe.Add(a, uint32(h)+24))
	ca = dB - 1
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = ca
	aS = *(*int32)(unsafe.Add(a, uint32(h)+32))
	dC = *(*int32)(unsafe.Add(a, uint32(h)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(dC+ca<<2)))
	if uint32(aS) <= uint32(Y) {
		goto j
	}
	cb = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Z = aS - Y
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = cb - Z
	aT = 1
	aU = (cb - aT) & 15
	if Z&aT == 0 {
		aV = Z
		aW = aU
		goto k
	}
	cc = 1
	cd = Z - cc
	if aU != 0 {
		aV = cd
		aW = aU - cc
		goto k
	}
	dD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+320))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = dE
	aV = cd
	aW = 15
k:
	if aS == Y+aT {
		goto j
	}
	aX = aW
	ce = aV
aW:
	if aX == 0 {
		goto aX
	}
	aY = aX - 1
aY:
	if aY != 0 {
		goto aZ
	}
	dH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+320))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = dI
	cf = 15
a0:
	cg = ce - 2
	if cg != 0 {
		aX = cf
		ce = cg
		goto aW
	}
j:
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = Y
	goto g
aV:
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = b9 - 1
	goto g
aX:
	dF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+320))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = dG
	aY = 15
	goto aY
aZ:
	cf = aY - 1
	goto a0
}
func Fn17180(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a0, ah, a1, a2, ai int64
	var r, s, a3, a4, a5, a6, aj, k, H, ak, I, J, K, L, N, a7 int32
	var a8, al, l, am, O, an, ao, P, a9, ba, n, o, b, c, ap, Q int32
	var aq, ar, R, S, T, t, U, as, bb, u, at, au, bc, bd, av, aw int32
	var be, bf, V, v, ax, bg, bh, e, w, x, ay, az, aA, y, bi, f int32
	var aB, z, A, bj, B, bk, aC, bl, bm, bn, bo, aD, bp, bq, g, aE int32
	var aF, br, bs, W, X, Y, Z, C, aa, h, i, aG, aH, bt, p, D int32
	var E, bu, bv, aI, bw, bx, by, bz, aJ, bA, bB, aK, ab, ac, bC, bD int32
	var ad, ae, aL, q, aM, bE, aN, af, aO, aP, j, aQ, aR, bF, aS, bG int32
	var aT, aU, aV, bH, bI, aW, F, aX, G, ag, bJ, bK, aY, d, aZ int32
	a0 = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	ah = a0 + base.I64_extend_i32_u(l3)
	if uint64(ah) <= 68719476704 {
		goto d
	}
	aZ = -1
e:
	return aZ
d:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+372))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = ah
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+368))
	if a3 == 0 {
		goto f
	}
	if l3 == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+368)) = 0
	a1 = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+388)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+380)) = a2
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = ai
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = ai
	k = 16
h:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ak = k & 15
	if ak == 0 {
		goto i
	}
	if l3 == 0 {
		d = k
		goto b
	}
	I = l1
	J = l2
	K = l3
	L = ak
	N = k
j:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(L+(l0+16)))))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	al = a7 ^ a8
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(al)
	*(*uint8)(unsafe.Add(a, uint32(N+(l0+380)))) = uint8(al)
	l = 1
	am = K - l
	O = N + l
	an = J + l
	ao = I + l
	P = (L + l) & 15
	if P == 0 {
		goto k
	}
	if K != 1 {
		I = ao
		J = an
		K = am
		L = P
		N = O
		goto j
	}
k:
	if P != 0 {
		d = O
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	m.T0[a9].(func(*base.Module, int32, int32, int32, int32))(m, l0 - -64, l0+96, l0+380, O)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	n = ao
	o = an
	b = 0
	c = am
l:
	ap = 8
	Q = int32(uint32((H^base.I32_rotr(H, int32(16)))&-16711936)>>(uint(ap)%32)) ^ base.I32_rotr(H, ap)
	if (n|o)&3 != 0 {
		goto m
	}
	if b == 0 {
		e = b
		goto c
	}
	if uint32(c) < 16 {
		e = b
		goto c
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	m.T0[bg].(func(*base.Module, int32, int32, int32, int32))(m, l0 - -64, l0+96, l0+380, b)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	e = 0
c:
	if 3072 <= uint32(c) {
		goto n
	}
	X = n
	Y = o
	Z = Q
	C = c
o:
	aa = C & 4080
	if aa != 0 {
		goto p
	}
	ad = X
	ae = Y
	aL = Z
	q = C
q:
	if q == 0 {
		d = e
		goto b
	}
	aM = l0 + 16
	m.T0[s].(func(*base.Module, int32, int32, int32))(m, l0, aM, r)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	aN = 1
	af = aL + aN
	aO = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = int32(uint32((af^base.I32_rotr(af, int32(16)))&-16711936)>>(uint(aO)%32)) ^ base.I32_rotr(af, aO)
	aP = 0
	if q != aN {
		goto r
	}
	G = aP
	ag = e
s:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(G+aM))))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(ad+G))))
	aY = bJ ^ bK
	*(*uint8)(unsafe.Add(a, uint32(ae+G))) = uint8(aY)
	*(*uint8)(unsafe.Add(a, uint32(l0+380+ag))) = uint8(aY)
	d = ag + 1
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+364)) = d
	aZ = 0
	goto e
f:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	k = a4
	goto h
g:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	m.T0[a5].(func(*base.Module, int32, int32))(m, l0 - -64, l0+96)
	a = m.M
	a6 = m.ExcPending
	if a6 == 0 {
		aj = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+368)) = aj
		return aj
	}
a:
	return 0
i:
	n = l1
	o = l2
	b = k
	c = l3
	goto l
m:
	if c == 0 {
		d = b
		goto b
	}
	aq = l0 + 380
	ar = l0 + 16
	R = n
	S = o
	T = Q
	t = 0
	U = b
	as = c
t:
	if t == 0 {
		goto u
	}
	au = T
v:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(t+ar))))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	av = bc ^ bd
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(av)
	*(*uint8)(unsafe.Add(a, uint32(U+aq))) = uint8(av)
	aw = U + 1
	if aw == 48 {
		goto w
	}
	V = aw
x:
	v = 1
	ax = as - v
	if ax != 0 {
		R = R + v
		S = S + v
		T = au
		t = (t + v) & 15
		U = V
		as = ax
		goto t
	}
	d = V
	goto b
u:
	m.T0[s].(func(*base.Module, int32, int32, int32))(m, l0, ar, r)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	u = T + 1
	at = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = int32(uint32((u^base.I32_rotr(u, int32(16)))&-16711936)>>(uint(at)%32)) ^ base.I32_rotr(u, at)
	au = u
	goto v
w:
	be = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	m.T0[be].(func(*base.Module, int32, int32, int32, int32))(m, l0 - -64, l0+96, aq, 48)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	V = 0
	goto x
n:
	w = n
	x = o
	ay = Q
	az = c
y:
	aA = ay
	y = 0
z:
	m.T0[s].(func(*base.Module, int32, int32, int32))(m, l0, l0+16, r)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	f = aA + 1
	aB = 16
	z = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = int32(uint32((f^base.I32_rotr(f, aB))&-16711936)>>(uint(z)%32)) ^ base.I32_rotr(f, z)
	A = y + x
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = y + w
	bk = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = bj ^ bk
	aC = 4
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bm = *(*int32)(unsafe.Add(a, uint32(B+aC)))
	*(*int32)(unsafe.Add(a, uint32(A+aC))) = bl ^ bm
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bo = *(*int32)(unsafe.Add(a, uint32(B+z)))
	*(*int32)(unsafe.Add(a, uint32(A+z))) = bn ^ bo
	aD = 12
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bq = *(*int32)(unsafe.Add(a, uint32(B+aD)))
	*(*int32)(unsafe.Add(a, uint32(A+aD))) = bp ^ bq
	g = y + aB
	if g != 3072 {
		aA = f
		y = g
		goto z
	}
	aE = g + x
	aF = 3072
	br = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	m.T0[br].(func(*base.Module, int32, int32, int32, int32))(m, l0 - -64, l0+96, aE-aF, aF)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	W = az - 3072
	if 3071 < uint32(W) {
		w = g + w
		x = aE
		ay = f
		az = W
		goto y
	}
	X = g + w
	Y = g + x
	Z = f
	C = W
	goto o
p:
	h = X
	i = Y
	aG = Z
	aH = C
A:
	m.T0[s].(func(*base.Module, int32, int32, int32))(m, l0, l0+16, r)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	p = aG + 1
	D = 16
	E = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = int32(uint32((p^base.I32_rotr(p, D))&-16711936)>>(uint(E)%32)) ^ base.I32_rotr(p, E)
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(i))) = bu ^ bv
	aI = 4
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bx = *(*int32)(unsafe.Add(a, uint32(h+aI)))
	*(*int32)(unsafe.Add(a, uint32(i+aI))) = bw ^ bx
	by = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bz = *(*int32)(unsafe.Add(a, uint32(h+E)))
	*(*int32)(unsafe.Add(a, uint32(i+E))) = by ^ bz
	aJ = 12
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bB = *(*int32)(unsafe.Add(a, uint32(h+aJ)))
	*(*int32)(unsafe.Add(a, uint32(i+aJ))) = bA ^ bB
	aK = h + D
	ab = i + D
	ac = aH - D
	if 15 < uint32(ac) {
		h = aK
		i = ab
		aG = p
		aH = ac
		goto A
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	m.T0[bC].(func(*base.Module, int32, int32, int32, int32))(m, l0 - -64, l0+96, ab-aa, aa)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	ad = aK
	ae = ab
	aL = p
	q = ac
	goto q
r:
	j = aP
B:
	aQ = ae + j
	aR = l0 + j
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(aR+16))))
	aS = ad + j
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	aT = bF ^ bG
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(aT)
	aU = j + (l0 + e)
	*(*uint8)(unsafe.Add(a, uint32(aU+380))) = uint8(aT)
	aV = 1
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(aR+17))))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(aS+aV))))
	aW = bH ^ bI
	*(*uint8)(unsafe.Add(a, uint32(aQ+aV))) = uint8(aW)
	*(*uint8)(unsafe.Add(a, uint32(aU+381))) = uint8(aW)
	F = j + 2
	if q&-2 != F {
		j = F
		goto B
	}
	aX = F + e
	if q&1 == 0 {
		d = aX
		goto b
	}
	G = F
	ag = aX
	goto s
}
func Fn17181(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aY, af, aZ, a0, ag int64
	var s, t, a1, a2, a3, a4, ah, k, I, ai, J, K, L, N, O, aj int32
	var a5, a6, l, ak, al, P, am, Q, a7, a8, n, o, b, c, an, R int32
	var ao, ap, S, T, U, u, V, aq, a9, v, ar, as, at, ba, bb, au int32
	var bc, bd, W, w, av, be, bf, e, p, x, aw, ax, bg, bh, ay, y int32
	var bi, f, az, z, A, bj, B, bk, aA, bl, bm, bn, bo, aB, bp, bq int32
	var g, X, C, Y, Z, D, aC, br, bs, h, i, aD, aE, bt, q, E int32
	var F, bu, bv, aF, bw, bx, by, bz, aG, bA, bB, aH, aI, aa, ab, ac int32
	var aJ, r, aK, bC, aL, ad, aM, aN, j, aO, aP, aQ, aR, aS, bD, bE int32
	var aT, aU, bF, bG, G, aV, H, ae, aW, bH, bI, d, aX int32
	aY = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	af = aY + base.I64_extend_i32_u(l3)
	if uint64(af) <= 68719476704 {
		goto d
	}
	aX = -1
e:
	return aX
d:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+372))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = af
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+368))
	if a1 == 0 {
		goto f
	}
	if l3 == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+368)) = 0
	aZ = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+388)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+380)) = a0
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = ag
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = ag
	k = 16
h:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ai = k & 15
	if ai == 0 {
		goto i
	}
	if l3 == 0 {
		d = k
		goto b
	}
	J = l1
	K = l2
	L = l3
	N = ai
	O = k
j:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	*(*uint8)(unsafe.Add(a, uint32(O+(l0+380)))) = uint8(aj)
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(N+(l0+16)))))
	a6 = aj ^ a5
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(a6)
	l = 1
	ak = L - l
	al = K + l
	P = O + l
	am = J + l
	Q = (N + l) & 15
	if Q == 0 {
		goto k
	}
	if L != 1 {
		J = am
		K = al
		L = ak
		N = Q
		O = P
		goto j
	}
k:
	if Q != 0 {
		d = P
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	m.T0[a7].(func(*base.Module, int32, int32, int32, int32))(m, l0 - -64, l0+96, l0+380, P)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	n = am
	o = al
	b = 0
	c = ak
l:
	an = 8
	R = int32(uint32((I^base.I32_rotr(I, int32(16)))&-16711936)>>(uint(an)%32)) ^ base.I32_rotr(I, an)
	if (n|o)&3 != 0 {
		goto m
	}
	if b == 0 {
		e = b
		goto c
	}
	if uint32(c) < 16 {
		e = b
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	m.T0[be].(func(*base.Module, int32, int32, int32, int32))(m, l0 - -64, l0+96, l0+380, b)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	e = 0
c:
	if 3072 <= uint32(c) {
		goto n
	}
	C = n
	Y = o
	Z = R
	D = c
o:
	aC = D & 4080
	if aC != 0 {
		goto p
	}
	ab = C
	ac = Y
	aJ = Z
	r = D
q:
	if r == 0 {
		d = e
		goto b
	}
	aK = l0 + 16
	m.T0[t].(func(*base.Module, int32, int32, int32))(m, l0, aK, s)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	aL = 1
	ad = aJ + aL
	aM = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = int32(uint32((ad^base.I32_rotr(ad, int32(16)))&-16711936)>>(uint(aM)%32)) ^ base.I32_rotr(ad, aM)
	aN = 0
	if r != aL {
		goto r
	}
	H = aN
	ae = e
s:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(ab+H))))
	*(*uint8)(unsafe.Add(a, uint32(l0+380+ae))) = uint8(aW)
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(H+aK))))
	bI = aW ^ bH
	*(*uint8)(unsafe.Add(a, uint32(ac+H))) = uint8(bI)
	d = ae + 1
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+364)) = d
	aX = 0
	goto e
f:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	k = a2
	goto h
g:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	m.T0[a3].(func(*base.Module, int32, int32))(m, l0 - -64, l0+96)
	a = m.M
	a4 = m.ExcPending
	if a4 == 0 {
		ah = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+368)) = ah
		return ah
	}
a:
	return 0
i:
	n = l1
	o = l2
	b = k
	c = l3
	goto l
m:
	if c == 0 {
		d = b
		goto b
	}
	ao = l0 + 380
	ap = l0 + 16
	S = n
	T = o
	U = R
	u = 0
	V = b
	aq = c
t:
	if u == 0 {
		goto u
	}
	as = U
v:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	*(*uint8)(unsafe.Add(a, uint32(V+ao))) = uint8(at)
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(u+ap))))
	bb = at ^ ba
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(bb)
	au = V + 1
	if au == 48 {
		goto w
	}
	W = au
x:
	w = 1
	av = aq - w
	if av != 0 {
		S = S + w
		T = T + w
		U = as
		u = (u + w) & 15
		V = W
		aq = av
		goto t
	}
	d = W
	goto b
u:
	m.T0[t].(func(*base.Module, int32, int32, int32))(m, l0, ap, s)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	v = U + 1
	ar = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = int32(uint32((v^base.I32_rotr(v, int32(16)))&-16711936)>>(uint(ar)%32)) ^ base.I32_rotr(v, ar)
	as = v
	goto v
w:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	m.T0[bc].(func(*base.Module, int32, int32, int32, int32))(m, l0 - -64, l0+96, ao, 48)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	W = 0
	goto x
n:
	p = n
	x = o
	aw = R
	ax = c
y:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	m.T0[bg].(func(*base.Module, int32, int32, int32, int32))(m, l0 - -64, l0+96, p, 3072)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	ay = aw
	y = 0
z:
	m.T0[t].(func(*base.Module, int32, int32, int32))(m, l0, l0+16, s)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	f = ay + 1
	az = 16
	z = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = int32(uint32((f^base.I32_rotr(f, az))&-16711936)>>(uint(z)%32)) ^ base.I32_rotr(f, z)
	A = y + x
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = y + p
	bk = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = bj ^ bk
	aA = 4
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bm = *(*int32)(unsafe.Add(a, uint32(B+aA)))
	*(*int32)(unsafe.Add(a, uint32(A+aA))) = bl ^ bm
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bo = *(*int32)(unsafe.Add(a, uint32(B+z)))
	*(*int32)(unsafe.Add(a, uint32(A+z))) = bn ^ bo
	aB = 12
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bq = *(*int32)(unsafe.Add(a, uint32(B+aB)))
	*(*int32)(unsafe.Add(a, uint32(A+aB))) = bp ^ bq
	g = y + az
	if g != 3072 {
		ay = f
		y = g
		goto z
	}
	X = ax - 3072
	if 3071 < uint32(X) {
		p = g + p
		x = g + x
		aw = f
		ax = X
		goto y
	}
	C = g + p
	Y = g + x
	Z = f
	D = X
	goto o
p:
	br = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	m.T0[br].(func(*base.Module, int32, int32, int32, int32))(m, l0 - -64, l0+96, C, aC)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	h = C
	i = Y
	aD = Z
	aE = D
A:
	m.T0[t].(func(*base.Module, int32, int32, int32))(m, l0, l0+16, s)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	q = aD + 1
	E = 16
	F = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = int32(uint32((q^base.I32_rotr(q, E))&-16711936)>>(uint(F)%32)) ^ base.I32_rotr(q, F)
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(i))) = bu ^ bv
	aF = 4
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bx = *(*int32)(unsafe.Add(a, uint32(h+aF)))
	*(*int32)(unsafe.Add(a, uint32(i+aF))) = bw ^ bx
	by = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bz = *(*int32)(unsafe.Add(a, uint32(h+F)))
	*(*int32)(unsafe.Add(a, uint32(i+F))) = by ^ bz
	aG = 12
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bB = *(*int32)(unsafe.Add(a, uint32(h+aG)))
	*(*int32)(unsafe.Add(a, uint32(i+aG))) = bA ^ bB
	aH = h + E
	aI = i + E
	aa = aE - E
	if 15 < uint32(aa) {
		h = aH
		i = aI
		aD = q
		aE = aa
		goto A
	}
	ab = aH
	ac = aI
	aJ = q
	r = aa
	goto q
r:
	j = aN
B:
	aO = j + (l0 + e)
	aP = ab + j
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	*(*uint8)(unsafe.Add(a, uint32(aO+380))) = uint8(aQ)
	aR = ac + j
	aS = l0 + j
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(aS+16))))
	bE = aQ ^ bD
	*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(bE)
	aT = 1
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aP+aT))))
	*(*uint8)(unsafe.Add(a, uint32(aO+381))) = uint8(aU)
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(aS+17))))
	bG = aU ^ bF
	*(*uint8)(unsafe.Add(a, uint32(aR+aT))) = uint8(bG)
	G = j + 2
	if r&-2 != G {
		j = G
		goto B
	}
	aV = G + e
	if r&1 == 0 {
		d = aV
		goto b
	}
	H = G
	ae = aV
	goto s
}
func Fn20052(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var J, aM, s, aN, aO, d, e, aP, aQ, aR, aS, x, aT, K, L, N int32
	var O, C, y, aU, aV, P, aW, D, Q, R, S, aX, T, U, f, V int32
	var aY, aZ, W, a0, X, a1, a2, Y, E, a3, Z, t, a4, a5, aa, F int32
	var ab, G, ac, H, ad, I, a6, a7, ae, af, u, ag, ah, ai, aj, ak int32
	var al, b, am, z, A, an, ao, ap, aq, v, ar, as, at, au, av, aw int32
	var c, ax, g, ay, az, a8, aA, a9, ba int32
	var o, h, aB, k, i, aC, l, j, aD, w, n, aE, aF, aG, aH, p int64
	var aI, q, aJ, r, aK, B, aL int64
	_, _, _, _ = aZ, a0, a2, a3
	J = 0
	aM = m.G0
	s = aM - 16
	m.G0 = s
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+236))
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = aN
	*(*int32)(unsafe.Add(a, uint32(l1)+236)) = J
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aO
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = int32(*(*int16)(unsafe.Add(a, uint32(l1)+216)))
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	Fn20065(m, l0, s+12)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	K = 0
	L = x + aS
	N = -8
	O = (aR*20 + 4) & N
	C = L + base.B2i32(x == K)&base.B2i32(K < L)
	y = O + aQ
	o = base.I64_extend_i32_s((aP - O) & N)
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+20)))
	if aU != 0 {
		goto j
	}
	P = J
k:
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+152)))
	D = P | aW&-33
	*(*uint16)(unsafe.Add(a, uint32(l0)+152)) = uint16(D)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+219)))
	if Q != 0 {
		goto l
	}
	f = C
	V = D
m:
	aY = V & 65532
	*(*uint16)(unsafe.Add(a, uint32(l0)+152)) = uint16(aY)
	h = base.I64_extend_i32_u(f * 40)
	aB = o - h
	aZ = base.B2i32(o < h)
	if o < h {
		goto n
	}
	W = y + base.I32_wrap_i64(aB)
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = W
	if o < h {
		goto p
	}
	k = aB
q:
	i = base.I64_extend_i32_u(e * 40)
	aC = k - i
	a0 = base.B2i32(k < i)
	if k < i {
		goto r
	}
	X = y + base.I32_wrap_i64(aC)
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = X
	if k < i {
		goto t
	}
	l = aC
u:
	a1 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	j = (base.I64_extend_i32_u(a1<<2) + 4) & 8589934584
	aD = l - j
	a2 = base.B2i32(l < j)
	if l < j {
		goto v
	}
	Y = y + base.I32_wrap_i64(aD)
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = Y
	if l < j {
		goto x
	}
	w = aD
y:
	E = x << 2
	n = (base.I64_extend_i32_u(E) + 4) & 8589934584
	a3 = base.B2i32(w < n)
	if w < n {
		goto z
	}
	Z = y + base.I32_wrap_i64(w-n)
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = Z
	if k < i {
		goto B
	}
	aE = 0
C:
	if o < h {
		goto D
	}
	aF = 0
E:
	if l < j {
		goto F
	}
	aG = 0
G:
	if w < n {
		goto H
	}
	aH = 0
I:
	p = aE + aF + aG + aH
	if p != 0 {
		goto J
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if a6 == 0 {
		goto b
	}
K:
	a7 = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(a7)
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 0
c:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aA
	a9 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+151)) = uint8(a9)
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = aL
	ba = 65282
	*(*uint16)(unsafe.Add(a, uint32(l0)+148)) = uint16(ba)
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = aL
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aA
	m.G0 = s + 16
	return
a:
	return
j:
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+27)))
	P = aV << 4 & 32
	goto k
l:
	R = 12
	S = Q << 2 & R
	aX = S ^ R
	*(*uint16)(unsafe.Add(a, uint32(l0)+144)) = uint16(aX)
	T = 10
	if C <= T {
		goto L
	}
	U = C
M:
	f = U
	V = D&-13 | S
	goto m
L:
	U = T
	goto M
n:
	W = 0
	goto o
p:
	k = o
	goto q
r:
	X = 0
	goto s
t:
	l = k
	goto u
v:
	Y = 0
	goto w
x:
	w = l
	goto y
z:
	Z = 0
	goto A
b:
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = x
	if e <= 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if e&3 == 0 {
		goto N
	}
	af = e & 3
	u = ae
	ag = af
O:
	*(*int32)(unsafe.Add(a, uint32(u+24))) = 0
	*(*int32)(unsafe.Add(a, uint32(u+20))) = d
	ah = 1
	*(*uint16)(unsafe.Add(a, uint32(u+16))) = uint16(ah)
	ai = u + 40
	aj = ag - ah
	if aj != 0 {
		u = ai
		ag = aj
		goto O
	}
	ak = ai
	al = e - af
P:
	if uint32(e) < 4 {
		goto d
	}
	b = ak
	am = al + 4
Q:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b+144))) = z
	*(*int32)(unsafe.Add(a, uint32(b+140))) = d
	A = 1
	*(*uint16)(unsafe.Add(a, uint32(b+136))) = uint16(A)
	*(*int32)(unsafe.Add(a, uint32(b+104))) = z
	*(*int32)(unsafe.Add(a, uint32(b+100))) = d
	*(*uint16)(unsafe.Add(a, uint32(b+96))) = uint16(A)
	*(*int32)(unsafe.Add(a, uint32(b - -64))) = z
	*(*int32)(unsafe.Add(a, uint32(b+60))) = d
	*(*uint16)(unsafe.Add(a, uint32(b+56))) = uint16(A)
	*(*int32)(unsafe.Add(a, uint32(b+24))) = z
	*(*int32)(unsafe.Add(a, uint32(b+20))) = d
	*(*uint16)(unsafe.Add(a, uint32(b+16))) = uint16(A)
	an = 4
	ao = am - an
	if an < ao {
		b = b + 160
		am = ao
		goto Q
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f
	if f <= 0 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aq = f & 3
	if aq == 0 {
		goto R
	}
	v = ap
	ar = aq
S:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(v+24))) = as
	*(*int32)(unsafe.Add(a, uint32(v+20))) = d
	*(*uint16)(unsafe.Add(a, uint32(v+16))) = uint16(as)
	at = v + 40
	au = ar - 1
	if au != 0 {
		v = at
		ar = au
		goto S
	}
	av = at
	aw = f & -4
T:
	if uint32(f) < 4 {
		goto e
	}
	c = av
	ax = aw + 4
U:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c+144))) = g
	*(*int32)(unsafe.Add(a, uint32(c+140))) = d
	*(*uint16)(unsafe.Add(a, uint32(c+136))) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(c+104))) = g
	*(*int32)(unsafe.Add(a, uint32(c+100))) = d
	*(*uint16)(unsafe.Add(a, uint32(c+96))) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(c - -64))) = g
	*(*int32)(unsafe.Add(a, uint32(c+60))) = d
	*(*uint16)(unsafe.Add(a, uint32(c+56))) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(c+24))) = g
	*(*int32)(unsafe.Add(a, uint32(c+20))) = d
	*(*uint16)(unsafe.Add(a, uint32(c+16))) = uint16(g)
	ay = 4
	az = ax - ay
	if ay < az {
		c = c + 160
		ax = az
		goto U
	}
e:
	if E == 0 {
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	base.MemoryFill(m, a8, int32(0), E)
	goto c
B:
	aE = i
	goto C
D:
	aF = h
	goto E
F:
	aG = j
	goto G
H:
	aH = n
	goto I
J:
	t = Fn19876(m, d, p)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = t
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if a5 != 0 {
		goto K
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if aa != 0 {
		F = aa
		q = p
		goto f
	}
	if uint64(p) < uint64(h) {
		F = 0
		q = p
		goto f
	}
	aI = p - h
	F = t + base.I32_wrap_i64(aI)
	q = aI
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = F
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if ab != 0 {
		G = ab
		r = q
		goto g
	}
	if uint64(q) < uint64(i) {
		G = 0
		r = q
		goto g
	}
	aJ = q - i
	G = t + base.I32_wrap_i64(aJ)
	r = aJ
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = G
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if ac != 0 {
		H = ac
		B = r
		goto h
	}
	if r < j {
		H = 0
		B = r
		goto h
	}
	aK = r - j
	H = t + base.I32_wrap_i64(aK)
	B = aK
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = H
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if ad != 0 {
		I = ad
		goto i
	}
	if B < n {
		I = 0
		goto i
	}
	I = t + base.I32_wrap_i64(B-n)
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = I
	goto b
N:
	ak = ae
	al = e
	goto P
R:
	av = ap
	aw = f
	goto T
}
func Fn20087(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, f, aI, h, k, N, aJ, aK, x, O, aL, P, aM, Q, aN, R int32
	var aO, aP, aQ, aR, l, t, y, aS, S, aT, aU, i, n, u, b, aV int32
	var aW, aX, aY, j, T, aZ, a0, z, U, p, A, a1, B, C, D, E int32
	var V, a2, W, X, a3, a4, Y, a5, a6, Z, aa, a7, a8, a9, ba, ab int32
	var bb, bc, bd, be, ac, bf, bg, bh, bi, bj, F, ad, ae, bk, bl, bm int32
	var bn, bo, c, bp, af, bq, br, o, bs, bt, bu, bv, G, bw, ag, ah int32
	var bx, H, ai, aj, v, by, ak, I, J, al, am, K, an, ao, ap, aq int32
	var bz, ar, as, at, bA, au, bB, bC, q, bD, bE, bF, bG, bH, d, e int32
	var av, bI, bJ, bK, bL, aw, bM, ax, bN, ay, az, r, bO, aA, bP, w int32
	var L, s, bQ, aB, aC, aD, aE, aF, bR, aG, aH int64
	var bS float64
	_, _, _, _ = aO, bc, bg, bB
	g = l2
	f = 0
	aI = m.G0
	h = aI - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = f
	k = l1
n:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	switch N - 173 {
	case 0, 8:
		goto o
	default:
		x = N
	case 3:
		goto p
	}
q:
	O = x & 255
	if O != 174 {
		goto r
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	switch t - 154 {
	case 0, 2:
		goto s
	default:
	}
t:
	bn = Fn20087(m, l0, l, g, l3, h+28)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if bn != 0 {
		d = c
		e = f
		goto b
	}
	if c == 0 {
		d = c
		e = f
		goto b
	}
	Fn20286(m, c)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	if af&8 != 0 {
		goto u
	}
	aH = *(*int64)(unsafe.Add(a, uint32(c)))
	if aH == int64(-9223372036854775807-1) {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 0 - aH
i:
	Fn20245(m, c, base.I32_extend8_s(l3), g)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	d = c
	e = f
b:
	*(*int32)(unsafe.Add(a, uint32(l4))) = d
	w = e
f:
	m.G0 = h + 32
	return w
p:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	x = aK
	goto q
o:
	aJ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	k = aJ
	goto n
j:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if bI != 0 {
		goto c
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if bJ != 0 {
		goto c
	}
	bK = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+87)) = uint8(bK)
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if 0 < bL {
		goto w
	}
x:
	aw = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+308)) = uint16(aw)
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	*(*int32)(unsafe.Add(a, uint32(l0)+304)) = bM + 1
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	if ax == aw {
		goto c
	}
	Fn19917(m, ax, 8397341, 0)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = 7
	az = *(*int32)(unsafe.Add(a, uint32(ay)+168))
	if az == 0 {
		goto c
	}
	r = az
y:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 7
	bO = *(*int32)(unsafe.Add(a, uint32(r)+40))
	*(*int32)(unsafe.Add(a, uint32(r)+40)) = bO + 1
	aA = *(*int32)(unsafe.Add(a, uint32(r)+168))
	if aA != 0 {
		r = aA
		goto y
	}
c:
	Fn19980(m, av)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	w = 7
	goto f
g:
	av = 0
	goto j
z:
	q = Fn19932(m, l0)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if q == 0 {
		goto A
	}
	bE = 4
	*(*uint16)(unsafe.Add(a, uint32(q)+16)) = uint16(bE)
	bF = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+4)))
	*(*int64)(unsafe.Add(a, uint32(q))) = base.I64_extend_i32_u(base.B2i32(bG == 0))
	Fn20245(m, q, base.I32_extend8_s(l3), g)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	d = q
	e = f
	goto b
B:
	G = Fn19932(m, l0)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if G == 0 {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ah = 2
	bx = Fn27955(m, ag+ah)
	a = m.M
	H = bx & 1073741823
	ai = 1
	aj = base.I32_div_s(H-ai, ah)
	v = Fn19876(m, l0, base.I64_extend_i32_u(aj+ai))
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if v != 0 {
		goto C
	}
D:
	au = 0
	bB = Fn19921(m, G, v, base.I64_extend_i32_u(aj), au, 14031)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	d = G
	e = au
	goto b
E:
	o = Fn19932(m, l0)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if o == 0 {
		goto g
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(o)+17)))
	if bt&144 != 0 {
		goto F
	}
	bv = 1
	*(*uint16)(unsafe.Add(a, uint32(o)+16)) = uint16(bv)
	d = o
	e = f
	goto b
d:
	switch n&255 - 118 {
	case 0, 36, 38:
		goto G
	default:
		d = 0
		e = f
		goto b
	case 4:
		goto E
	case 37:
		goto B
	case 53:
		goto z
	}
r:
	if O != 36 {
		goto H
	}
	aL = *(*int32)(unsafe.Add(a, uint32(k)+8))
	P = Fn20414(m, aL, 0)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Q = Fn20087(m, l0, aM, g, P, l4)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l4)))
	if R == 0 {
		w = Q
		goto f
	}
	aO = Fn20246(m, R, P, g)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l4)))
	Fn20245(m, aQ, base.I32_extend8_s(l3), g)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	w = Q
	goto f
H:
	i = k
	n = x
	s = 1
	u = 9355702
	goto d
a:
	return 0
s:
	y = 9225772
	L = -1
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l)+5)))
	if aS&8 != 0 {
		i = l
		n = t
		s = L
		u = y
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if aT != 48 {
		i = l
		n = t
		s = L
		u = y
		goto d
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(S)+1)))
	if aU&223 == 88 {
		goto t
	}
	i = l
	n = t
	s = L
	u = y
	goto d
G:
	b = Fn19932(m, l0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if b == 0 {
		goto g
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(i)+5)))
	if aW&8 != 0 {
		goto I
	}
	if n&255 != 156 {
		goto k
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	T = h + 16
	aC = 0
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if aZ != 48 {
		goto l
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if a0|32 != 120 {
		goto l
	}
	z = 1
J:
	U = 1
	p = z + U
	A = int32(*(*uint8)(unsafe.Add(a, uint32(j+z+U))))
	if A == 48 {
		z = p
		goto J
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[86]))))
	if a1&8 == 0 {
		goto K
	}
	B = A
	C = p
	aD = aC
L:
	D = 1
	aE = base.I64_extend_i32_u((int32(uint32(base.I32_extend8_s(B<<(uint(D)%32)))>>7)&9+B)&15) | aD<<4
	E = C + D
	V = int32(*(*uint8)(unsafe.Add(a, uint32(j+C+D))))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[86]))))
	if a2&8 != 0 {
		B = V
		C = E
		aD = aE
		goto L
	}
	W = E
	aF = aE
	X = j + E
M:
	*(*int64)(unsafe.Add(a, uint32(T))) = aF
	if 16 < W-p {
		Z = 2
		goto m
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	aa = base.B2i32(a3 != 0)
N:
	if aa != 0 {
		goto k
	}
	bR = *(*int64)(unsafe.Add(a, uint32(h)+16))
	aG = bR * s
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if a7&144 != 0 {
		goto O
	}
	a9 = 4
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(a9)
	*(*int64)(unsafe.Add(a, uint32(b))) = aG
e:
	if l3 == 65 {
		goto P
	}
	Fn20245(m, b, base.I32_extend8_s(l3), 1)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
h:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if F&44 != 0 {
		goto Q
	}
	ae = F
R:
	if g == 1 {
		d = b
		e = f
		goto b
	}
	if ae&2 == 0 {
		goto S
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	if g == bk {
		d = b
		e = f
		goto b
	}
	bl = Fn19998(m, b, g)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	d = b
	e = bl
	goto b
T:
	be = 4
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(be)
	*(*int64)(unsafe.Add(a, uint32(b))) = aB
	goto e
I:
	bQ = int64(*(*int32)(unsafe.Add(a, uint32(i)+8)))
	aB = s * bQ
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if aX&144 == 0 {
		goto T
	}
	Fn19920(m, b, aB)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto e
k:
	ba = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(h))) = u
	ab = Fn20047(m, l0, 8559507, h)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ab == 0 {
		av = b
		goto j
	}
	bc = Fn19921(m, b, ab, -1, 1, 14031)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto e
m:
	aa = Z
	goto N
l:
	a4 = Fn27962(m, j, 9158554)
	a = m.M
	Y = a4 & 1073741823
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(j+Y))))
	a6 = Fn20042(m, j, T, Y+base.B2i32(a5 != 0), 1)
	a = m.M
	Z = a6
	goto m
K:
	W = p
	aF = aC
	X = j + p
	goto M
O:
	Fn19920(m, b, aG)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto e
P:
	ac = n & 255
	if ac == 154 {
		goto U
	}
	if ac != 156 {
		goto h
	}
	Fn20245(m, b, 67, 1)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto h
U:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bg = Fn20121(m, bf, b)
	a = m.M
	bh = 8
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(bh)
	goto h
Q:
	ad = F & 65533
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(ad)
	ae = ad
	goto R
S:
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(g)
	d = b
	e = f
	goto b
u:
	bS = *(*float64)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(c))) = base.F64_neg(bS)
	goto i
v:
	*(*int64)(unsafe.Add(a, uint32(c))) = 4890909195324358656
	bq = af&62016 | 8
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(bq)
	goto i
F:
	Fn19922(m, o)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	d = o
	e = f
	goto b
C:
	ak = 0
	if 3 <= uint32(H) {
		goto V
	}
	at = ak
W:
	bA = 0
	*(*uint8)(unsafe.Add(a, uint32(at+v))) = uint8(bA)
	goto D
V:
	I = ak
	J = 0
X:
	al = ag + J
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al+3))))
	K = 1
	an = 7
	ao = 9
	ap = 2
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(al+ap))))
	bz = (int32(uint32(base.I32_extend8_s(am<<(uint(K)%32)))>>(uint(an)%32))&ao+am)&15 | (int32(uint32(base.I32_extend8_s(aq<<(uint(K)%32)))>>(uint(an)%32))&ao+aq)<<4
	*(*uint8)(unsafe.Add(a, uint32(I+v))) = uint8(bz)
	ar = I + K
	as = J + ap
	if as < H-2 {
		I = ar
		J = as
		goto X
	}
	at = ar
	goto W
A:
	d = 0
	e = f
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+296)) = 1
	goto x
}
func Fn20256(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aa, b, ab, c, f, ac, ad, u, ae, v, w, af, j, x, ag, ah int32
	var ai, aj, d, y, ak, z, al, A, am, B, n, o, an, C, ao, ap int32
	var aq, D, E, ar, as, F, at, G, g, H, I, au, av, aw, e, J int32
	var ax, K, ay, az, aA, L, N, aB, aC, aD, O, aE, P, Q, aF, aG int32
	var R, S, aH, p, T, q, U, aI, aJ, aK, V, W, aL, aM, k, r int32
	var X, Y, h, aN, l, aO, aP, aQ, s, t, aR, i, aS, Z, aT int32
	aa = m.G0
	b = aa - 224
	m.G0 = b
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l2 == 0 {
		i = l3
		goto c
	}
	c = l2
	f = l3
n:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ac == 0 {
		i = f
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(ad) <= uint32(c-1) {
		goto o
	}
	u = int32(1) << (uint(c&7) % 32)
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = ae + int32(uint32(c)>>3)
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if u&w != 0 {
		goto p
	}
	af = int32(int64(u) | int64(w))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(af)
	j = f - 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(x)+220))
	ah = m.T0[ag].(func(*base.Module, int32, int32, int32, int32) int32)(m, x, c, b+212, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto q
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+212))
	d = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if l1 != 0 {
		goto r
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(S)+17)))
	if aH == 0 {
		goto b
	}
	if j == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	T = 8
	q = int32(uint32((p^base.I32_rotr(p, int32(16)))&-16711936)>>(uint(T)%32)) ^ base.I32_rotr(p, T)
	U = Fn20208(m, S, q, b+223, b+216)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	switch U {
	case 0:
		goto s
	case 1, 2, 3, 4, 5, 6:
		goto d
	case 7:
		goto t
	default:
	}
	if U != 3082 {
		goto d
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 7
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if aJ != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	Fn20257(m, l0, 8430325, b+16)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
b:
	k = j
i:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	X = 8
	Y = int32(uint32((r^base.I32_rotr(r, int32(16)))&-16711936)>>(uint(X)%32)) ^ base.I32_rotr(r, X)
	h = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if h == 0 {
		goto j
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(h)+28)))
	if aN&32 != 0 {
		goto u
	}
	Fn19910(m, h)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
j:
	if Y != 0 {
		c = Y
		f = k
		goto n
	}
	i = k
c:
	if i == 0 {
		goto k
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ab != aS {
		goto k
	}
	if l1 != 0 {
		goto v
	}
	Z = 8735536
w:
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l3 - i
	Fn20257(m, l0, 8432747, b)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
k:
	m.G0 = b + 224
	return
x:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = c
	Fn20257(m, l0, s, b+208)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	i = t
	goto c
e:
	goto x
o:
	s = 8431643
	t = f
	goto e
p:
	s = 8432594
	t = f
	goto e
a:
	return
q:
	s = 8432572
	t = j
	goto e
y:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	Fn20257(m, l0, 8432671, b - -64)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	k = f - 2
	goto i
r:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	z = ak << 8
	al = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	A = al << 16
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	B = am << 24
	n = y | (z | (A | B))
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(o)+17)))
	if an != 0 {
		goto z
	}
	F = o
A:
	at = *(*int32)(unsafe.Add(a, uint32(F)+40))
	G = 2
	if uint32(int32(uint32(at)>>(uint(G)%32))-G) < uint32(n) {
		goto y
	}
	if 0 < n {
		goto B
	}
C:
	k = j - n
	goto i
z:
	C = Fn20208(m, o, c, b+223, b+216)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	switch C {
	case 0:
		goto D
	case 1, 2, 3, 4, 5, 6:
		goto f
	case 7:
		goto E
	default:
	}
	if C != 3082 {
		goto f
	}
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 7
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ap != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1
f:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c
	Fn20257(m, l0, 8430325, b+160)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
l:
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = as
	goto A
D:
	D = *(*int32)(unsafe.Add(a, uint32(b)+216))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+223)))
	if base.B2i32(D == 0)&base.B2i32(E == 2) != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+192))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c
	Fn20257(m, l0, 9228639, b+176)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto l
B:
	g = d + 11
	H = A + B + z + y
F:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(g-2))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(g-3))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(g-1))))
	e = I | (au<<16 | av<<24 | aw<<8)
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(J)+17)))
	if ax == 0 {
		goto g
	}
	K = Fn20208(m, J, e, b+223, b+216)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	switch K {
	case 0:
		goto G
	case 1, 2, 3, 4, 5, 6:
		goto h
	case 7:
		goto H
	default:
	}
	if K != 3082 {
		goto h
	}
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 7
	az = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if az != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1
h:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	Fn20257(m, l0, 8430325, b+112)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
g:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(aC) <= uint32(e-1) {
		goto I
	}
	O = int32(1) << (uint(I&7) % 32)
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	P = aE + int32(uint32(e)>>3)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if O&Q != 0 {
		goto J
	}
	aG = int32(int64(O) | int64(Q))
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(aG)
m:
	R = H - 1
	if R != 0 {
		g = g + 4
		H = R
		goto F
	}
	goto C
G:
	L = *(*int32)(unsafe.Add(a, uint32(b)+216))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+223)))
	if base.B2i32(L == 0)&base.B2i32(N == 2) != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+144))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = e
	Fn20257(m, l0, 9228639, b+128)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto g
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	Fn20257(m, l0, 8431643, b+96)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto m
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	Fn20257(m, l0, 8432594, b+80)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto m
s:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+223)))
	W = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if base.B2i32(V == 4)&base.B2i32(W == c) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	Fn20257(m, l0, 9228639, b+32)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
u:
	l = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(l)+144))
	*(*int32)(unsafe.Add(a, uint32(l)+144)) = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(l)+128))
	*(*int32)(unsafe.Add(a, uint32(l)+128)) = aP - 1
	goto j
v:
	Z = 8773817
	goto w
}
func Fn20262(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, b, c, P, at, Q, t, au, av, R, aw, ax, B, S, T, ay int32
	var U, h, u, C, V, az, aA, aB, W, aC, aD, X, Y, aE, aF, Z int32
	var i, D, aG, aa, E, ab, ac, aH, aI, F, ad, n, aJ, v, aK, aL int32
	var aM, ae, aN, af, aO, G, g, aP, aQ, ag, ah, aR, ai, aj, ak, aS int32
	var aT, aU, aV, al, aW, aX, am, aY, H, aZ, I, a0, a1, an, j, a2 int32
	var w, o, a3, x, a4, a5, a6, p, a7, q, a8, y, a9, ba, bb, J int32
	var bc, bd, e, K, z, r, k, be, bf, ao, L, s, bg, ap, bh, bi int32
	var bj, N, bk, bl, O, aq, ar, bm, bn, l, bo, A, bp, bq, br, bs int32
	var as, bt, d int32
	_ = bk
	f = m.G0
	b = f + -64
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = P
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if at != 0 {
		goto g
	}
	J = Fn20209(m, c, f+-8, f+-12, 1, 0)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = J
	if J != 0 {
		d = J
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+56))
	e = bd
h:
	if l2&1 != 0 {
		goto i
	}
	K = 10
j:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	r = *(*int32)(unsafe.Add(a, uint32(e)+56))
	k = *(*int32)(unsafe.Add(a, uint32(e)+52))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(k)+24)))
	if be&12 == 0 {
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(k)+40))
	ao = bf - z
	if ao == 0 {
		goto c
	}
	base.MemoryFill(m, z+r, int32(0), ao)
c:
	L = 0
	s = z + r
	*(*uint8)(unsafe.Add(a, uint32(s)+7)) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(s)+1)) = L
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(K)
	bg = *(*int32)(unsafe.Add(a, uint32(k)+40))
	ap = 8
	bh = int32(uint32(bg) >> (uint(ap) % 32))
	*(*uint8)(unsafe.Add(a, uint32(s)+5)) = uint8(bh)
	bi = *(*int32)(unsafe.Add(a, uint32(k)+40))
	*(*uint8)(unsafe.Add(a, uint32(s)+6)) = uint8(bi)
	bj = *(*int32)(unsafe.Add(a, uint32(k)+40))
	N = z + ap
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = (bj - N) & 65535
	bk = Fn20196(m, e, K)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(e)+18)) = uint16(N)
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = r + N
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(O)
	*(*uint16)(unsafe.Add(a, uint32(e)+24)) = uint16(O)
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aq)
	ar = *(*int32)(unsafe.Add(a, uint32(k)+36))
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = r + ar
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = r + bm
	bn = ar - aq
	*(*uint16)(unsafe.Add(a, uint32(e)+26)) = uint16(bn)
	l = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if l == O {
		goto d
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l)+28)))
	if bo&32 != 0 {
		goto k
	}
	Fn19910(m, l)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
d:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bs
	d = L
b:
	m.G0 = b - -64
	return d
l:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 83313
	*(*int32)(unsafe.Add(a, uint32(b))) = 8645452
	as = 11
	Fn19851(m, as, 9005116, b)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	d = as
	goto b
g:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Q != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = P
	aw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+56))
	B = *(*int32)(unsafe.Add(a, uint32(ax+52)))
	S = 8
	T = int32(uint32((B^base.I32_rotr(B, int32(16)))&-16711936)>>(uint(S)%32)) ^ base.I32_rotr(B, S)
	ay = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if uint32(ay) < uint32(T) {
		goto l
	}
	U = *(*int32)(unsafe.Add(a, _consts[87]))
	h = T
e:
	u = h + 1
	if 2 <= uint32(u) {
		goto o
	}
	Y = 0
p:
	if Y == u {
		h = u
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aF = base.I32_div_u_s(U, aE)
	if h == aF {
		h = u
		goto e
	}
	Z = 1
	i = h + Z
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i
	D = Fn20209(m, c, f+-24, f+-20, i, Z)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = D
	if D != 0 {
		d = D
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if h != aa-1 {
		goto q
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = an
	j = an
r:
	Fn20218(m, c, i, 1, 0, f+-16)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if w != 0 {
		goto s
	}
	p = Fn19943(m, l0, 4, i)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = p
	if p == 0 {
		e = j
		goto h
	}
	if j == 0 {
		d = p
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)+72))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+28)))
	if a8&32 != 0 {
		goto t
	}
	Fn19910(m, q)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	d = p
	goto b
m:
	t = Q
u:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	av = au & 251
	*(*uint8)(unsafe.Add(a, uint32(t)+1)) = uint8(av)
	R = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if R != 0 {
		t = R
		goto u
	}
	goto n
o:
	C = 1
	V = h - C
	az = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aA = base.I32_div_u_s(az, int32(5))
	aB = base.I32_rem_u_s(V, aA+C)
	W = V - aB
	aC = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aD = base.I32_div_u_s(U, aC)
	if W+C == aD {
		goto v
	}
	X = 2
w:
	Y = X + W
	goto p
v:
	X = 3
	goto w
a:
	return 0
q:
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+39)) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ab != 0 {
		goto x
	}
	F = E
y:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ad == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(ad)+72))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+28)))
	if aJ&32 != 0 {
		goto z
	}
	Fn19910(m, n)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
f:
	if F != 0 {
		d = F
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	aN = *(*int32)(unsafe.Add(a, uint32(ae)+220))
	af = m.T0[aN].(func(*base.Module, int32, int32, int32, int32) int32)(m, ae, i, f+-4, 0)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if af != 0 {
		d = af
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+60))
	g = *(*int32)(unsafe.Add(a, uint32(G)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h != aP-1 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	ah = Fn20208(m, c, i, f+-25, f+-32)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+39)))
	aj = 1
	if uint32((ai-aj)&255) <= uint32(aj) {
		goto C
	}
	if ah != 0 {
		goto D
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+32))
	al = Fn20211(m, c, g, ai&255, aV, aa, 0)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	Fn20210(m, g)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if al != 0 {
		d = al
		goto b
	}
	am = Fn20173(m, c, i, f+-8)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if am != 0 {
		d = am
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aZ = *(*int32)(unsafe.Add(a, uint32(H)+72))
	I = Fn19956(m, aZ)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I
	if I == 0 {
		j = H
		goto r
	}
	Fn20210(m, H)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	d = I
	goto b
x:
	ac = 0
	aH = Fn19968(m, ab, ac, ac)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	F = aH
	goto y
z:
	v = *(*int32)(unsafe.Add(a, uint32(n)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(v)+144))
	*(*int32)(unsafe.Add(a, uint32(v)+144)) = n
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(v)+128))
	*(*int32)(unsafe.Add(a, uint32(v)+128)) = aL - 1
	goto f
A:
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = i
	aQ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = aQ
	if h != 0 {
		goto E
	}
	ag = 100
F:
	*(*uint8)(unsafe.Add(a, uint32(g)+9)) = uint8(ag)
	goto B
E:
	ag = 0
	goto F
C:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 83361
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8645452
	ak = 11
	Fn19851(m, ak, 9005116, f+-48)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Fn20210(m, g)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	d = ak
	goto b
D:
	Fn20210(m, g)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	d = ah
	goto b
s:
	if j == 0 {
		d = w
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(j)+72))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+28)))
	if a3&32 != 0 {
		goto G
	}
	Fn19910(m, o)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	d = w
	goto b
G:
	x = *(*int32)(unsafe.Add(a, uint32(o)+20))
	a4 = *(*int32)(unsafe.Add(a, uint32(x)+144))
	*(*int32)(unsafe.Add(a, uint32(x)+144)) = o
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(x)+128))
	*(*int32)(unsafe.Add(a, uint32(x)+128)) = a5 - 1
	d = w
	goto b
t:
	y = *(*int32)(unsafe.Add(a, uint32(q)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(y)+144))
	*(*int32)(unsafe.Add(a, uint32(y)+144)) = q
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(y)+128))
	*(*int32)(unsafe.Add(a, uint32(y)+128)) = ba - 1
	d = p
	goto b
i:
	K = 13
	goto j
k:
	A = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bp = *(*int32)(unsafe.Add(a, uint32(A)+144))
	*(*int32)(unsafe.Add(a, uint32(A)+144)) = l
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(A)+128))
	*(*int32)(unsafe.Add(a, uint32(A)+128)) = bq - 1
	goto d
}
func Fn20858(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var y, as, f, at, au, i, av, b, j, aw, ax, ay, az, aA, aB, k int32
	var N, O, P, aC, aD, aE, aF, g, Q, R, d, e, l, p, S, n int32
	var T, aG, U, q, o, r, aH, V, z, W, c, A, X, aI, B, aJ int32
	var aK, aL, aM, Y, aN, Z, C, aO, s, t, u, aa, ab, aP, ac, ad int32
	var ae, aQ, aR, aS, aT, af, ag, aU, aV, v, aW, D, E, ah, ai, aj int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, be, ak, al, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq int32
	var br, bs, bt, bu, bv, bw, F, am, G, bx, by, bz, bA, bB, bC, bD int32
	var bE, bF, bG, w int32
	var an, H, I, bH, J, ao, ap, K, L, x, h, bI, aq, ar int64
	_, _, _, _, _, _, _ = aH, a9, bb, br, bt, bB, bD
	y = 0
	as = m.G0
	f = as - 32
	m.G0 = f
	if l3 != 0 {
		goto k
	}
	an = 0
l:
	au = Fn27955(m, l2)
	a = m.M
	i = au & 1073741823
	H = base.I64_extend_i32_u(i)
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(av)+20))
	if l3 != 0 {
		goto m
	}
	ao = 1
	ap = H<<(uint(ao)%64) | ao
	K = ap * 3
	if b != 0 {
		goto n
	}
	aE = Fn19863(m, K)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	g = aE
o:
	if g == 0 {
		goto p
	}
	Q = base.I32_wrap_i64(K)
	if Q != 0 {
		goto q
	}
r:
	R = 2
	d = g
	e = g + base.I32_wrap_i64(ap)
	l = y
	L = 0
	p = g + i<<(uint(R)%32) + R
f:
	if i != 0 {
		goto s
	}
t:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	if S != 0 {
		goto u
	}
v:
	al = -1
	Fn19995(m, l0, d, al, 1, al)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if b == 0 {
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(bg) <= uint32(d) {
		goto h
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(bh) <= uint32(d) {
		goto w
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if uint32(d) < uint32(bj) {
		goto h
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(d))) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = d
b:
	F = 0
	if l == F {
		w = F
		goto c
	}
	am = F
	G = l
x:
	bx = *(*int32)(unsafe.Add(a, _consts[88]))
	if bx != 0 {
		goto y
	}
z:
	bF = *(*int32)(unsafe.Add(a, _consts[89]))
	m.T0[bF].(func(*base.Module, int32))(m, G)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	w = am
c:
	m.G0 = f + 32
	return w
k:
	at = Fn27955(m, l3)
	a = m.M
	an = base.I64_extend_i32_u(at & 1073741823)
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l3
	j = Fn20047(m, b, 9298218, f+16)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if j == 0 {
		goto A
	}
	ax = Fn27955(m, j)
	a = m.M
	I = base.I64_extend_i32_s(ax&1073741823 - 1)
	bH = int64(*(*int32)(unsafe.Add(a, uint32(l1)+4)))
	J = H + I*bH + 1
	if b != 0 {
		goto B
	}
	aA = Fn19863(m, J)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	k = aA
C:
	if k == 0 {
		goto D
	}
	N = 0
	O = base.I32_wrap_i64(J)
	if O == N {
		d = k
		e = y
		l = j
		L = I
		p = N
		goto f
	}
	P = 0
	base.MemoryFill(m, k, P, O)
	d = k
	e = y
	l = j
	L = I
	p = P
	goto f
a:
	return 0
A:
	w = 7
	goto c
B:
	ay = Fn19876(m, b, J)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	k = ay
	goto C
D:
	am = 7
	G = j
	goto x
n:
	aC = Fn19876(m, b, K)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	g = aC
	goto o
p:
	w = 7
	goto c
q:
	base.MemoryFill(m, g, int32(0), Q)
	goto r
s:
	base.MemoryCopy(m, d, l2, i)
	goto t
u:
	n = S
	x = H
E:
	T = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if T != 0 {
		goto F
	}
	c = n
G:
	A = l1
H:
	X = *(*int32)(unsafe.Add(a, uint32(A)))
	if c != X {
		A = X + 12
		goto H
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(A))) = aI
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if l3 != 0 {
		goto I
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Y != 0 {
		goto J
	}
K:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(e+aN))) = uint8(Z)
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	aO = int32(*(*int8)(unsafe.Add(a, uint32(C)+uint32(_consts[86]))))
	if aO < Z {
		goto L
	}
M:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aR+aS))))
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	if aT == 39 {
		goto N
	}
	af = 9355702
O:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = af
	ag = Fn19882(m, i<<1, p, 8559817, f)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if p == 0 {
		goto P
	}
	aV = Fn27955(m, ag)
	a = m.M
	v = ag
	h = base.I64_extend_i32_u(aV & 1073741823)
d:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = aW - l2
	E = base.I32_wrap_i64(h)
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if base.I64_extend_i32_u(ah) != h {
		goto Q
	}
	ar = x
R:
	if E != 0 {
		goto S
	}
T:
	if b == 0 {
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(aY) <= uint32(c) {
		goto j
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(aZ) <= uint32(c) {
		goto U
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if uint32(c) < uint32(a1) {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = c
e:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ak != 0 {
		n = ak
		x = ar
		goto E
	}
	goto v
F:
	aG = *(*int32)(unsafe.Add(a, uint32(n)+4))
	U = n
	q = T
	o = aG
V:
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aH = base.B2i32(uint32(o) < uint32(r))
	if uint32(o) < uint32(r) {
		goto W
	}
	V = o
X:
	if uint32(o) < uint32(r) {
		goto Y
	}
	z = U
Z:
	W = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if W != 0 {
		U = z
		q = W
		o = V
		goto V
	}
	c = z
	goto G
W:
	V = r
	goto X
Y:
	z = q
	goto Z
I:
	if l4 == 0 {
		goto aa
	}
ab:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(B+aL))))
	v = l
	h = L + base.I64_extend_i32_u(base.B2i32(aM == 34))
	goto d
aa:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+uint32(_consts[86]))))
	if aK&70 != 0 {
		v = l3
		h = an
		goto d
	}
	goto ab
J:
	base.MemoryCopy(m, e, B, Y)
	goto K
L:
	if C == 91 {
		goto ac
	}
	s = C
ad:
	t = 1
	u = e
ae:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(t+e))))
	if s == aa {
		goto af
	}
	ac = t
	ad = aa
ag:
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(ad)
	ae = 1
	t = ac + ae
	u = u + ae
	goto ae
ac:
	s = 93
	goto ad
ah:
	aQ = 0
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(aQ)
	goto M
af:
	ab = t + 1
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(e+ab))))
	if s != aP {
		goto ah
	}
	ac = ab
	ad = s
	goto ag
N:
	af = 9298503
	goto O
P:
	v = 0
	h = 0
	goto d
Q:
	ai = D + ah
	aj = base.I32_wrap_i64(x) - ai
	if aj != 0 {
		goto ai
	}
aj:
	bI = int64(*(*uint32)(unsafe.Add(a, uint32(c)+8)))
	aq = h - bI + x
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(d+base.I32_wrap_i64(aq)))) = uint8(aX)
	ar = aq
	goto R
ai:
	base.MemoryCopy(m, d+D+E, d+ai, aj)
	goto aj
S:
	base.MemoryCopy(m, d+D, v, E)
	goto T
i:
	a5 = *(*int32)(unsafe.Add(a, _consts[88]))
	if a5 != 0 {
		goto ak
	}
al:
	bd = *(*int32)(unsafe.Add(a, _consts[89]))
	m.T0[bd].(func(*base.Module, int32))(m, c)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto e
j:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if a3 == 0 {
		goto i
	}
	Fn19856(m, b, c)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto e
U:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = c
	goto e
ak:
	a6 = *(*int32)(unsafe.Add(a, _consts[90]))
	a7 = m.T0[a6].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = 25702016
	ba = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, _consts[91])) = ba - a7
	bb = 25702052
	bc = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, _consts[92])) = bc - 1
	goto al
g:
	bn = *(*int32)(unsafe.Add(a, _consts[88]))
	if bn != 0 {
		goto am
	}
an:
	bv = *(*int32)(unsafe.Add(a, _consts[89]))
	m.T0[bv].(func(*base.Module, int32))(m, d)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto b
h:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if bl == 0 {
		goto g
	}
	Fn19856(m, b, d)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto b
w:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(d))) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = d
	goto b
am:
	bo = *(*int32)(unsafe.Add(a, _consts[90]))
	bp = m.T0[bo].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = 25702016
	bs = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, _consts[91])) = bs - bp
	bt = 25702052
	bu = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, _consts[92])) = bu - 1
	goto an
y:
	by = *(*int32)(unsafe.Add(a, _consts[90]))
	bz = m.T0[by].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = 25702016
	bC = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, _consts[91])) = bC - bz
	bD = 25702052
	bE = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, _consts[92])) = bE - 1
	goto z
}
func Fn21028(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.M
	var p, aZ, b, c, aj, a0, a1, ak, a2, a3, w, g, a4, a5, K, j int32
	var a6, al, am, an, a7, ao, ap, a8, n, aq, a9, ar, as, at, ba, bb int32
	var bc, au, bd, be, bf, bg, bh, av, bi, bj, bk, bl, bm, e, q, r int32
	var bn, bo, bp, x, bq, y, br, bs, aw, bt, bu, bv, k, bw, ax, z int32
	var bx, ay, A, az, f, L, N, aA, aB, by, bz, bA, bB, B, C, bC int32
	var bD, aC, bE, bF, bG, s, O, P, bH, aD, bI, aE, bJ, bK, bL, bM int32
	var bN, bO, bP, bQ, bR, bS, bT, D, Q, bU, l, aF, R, aG, S, bV int32
	var aH, aI, T, bW, bX, U, bY, V, d, bZ, b0, b1, t, u, W, E int32
	var b2, X, Y, b3, b4, aJ, aK, o, Z, F, aL, b5, aM, aN, b6, b7 int32
	var b8, aO, G, aP, aQ, aa, ab, aR, b9, ac, aS, ad, i, ca, cb, cc int32
	var cd, ce, cf, cg, ch, aT, ae, H, I, ci, aU, aV, af, cj, ag, ah int32
	var aW, ck, cl, J, aX, cm, cn, co, cp, cq, cr, cs, ct, cu, cv int32
	var v, h, ai, aY, cw, cx, cy, cz int64
	_, _ = cq, cs
	p = 0
	aZ = m.G0
	b = aZ - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	aj = Fn21020(m, l0, 1)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aj != 0 {
		goto r
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ak = Fn21021(m, a1, 0, l2)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if ak != 0 {
		ag = p
		ah = ak
		goto e
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if a3 <= 0 {
		goto s
	}
	w = p
t:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4+w))))
	if a5 == g {
		goto u
	}
	l = g
	aF = g
v:
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aG = R + 9
	S = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if uint32(aG) <= uint32(S) {
		goto w
	}
	if S != 0 {
		goto x
	}
	aH = 64
y:
	v = base.I64_extend_i32_s(aH)
z:
	if uint64(v) < uint64(base.I64_extend_i32_u(aG)) {
		v = v << 1
		goto z
	}
	aI = 7
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bW = Fn19861(m)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if bW != 0 {
		H = T
		I = aI
		goto h
	}
	U = Fn19865(m, T, v)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if U == 0 {
		H = T
		I = aI
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	*(*uint32)(unsafe.Add(a, uint32(b)+16)) = uint32(v)
	V = U
A:
	d = V + R
	if uint32(l) <= 127 {
		goto B
	}
	if uint32(l) <= 16383 {
		goto C
	}
	h = base.I64_extend_i32_s(l)
	if uint64(h) <= 72057594037927935 {
		goto D
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(h)
	ad = base.I32_wrap_i64(h)
	i = 128
	ca = int32(uint32(ad)>>8) | i
	*(*uint8)(unsafe.Add(a, uint32(d)+7)) = uint8(ca)
	cb = int32(uint32(ad)>>15) | i
	*(*uint8)(unsafe.Add(a, uint32(d)+6)) = uint8(cb)
	cc = int32(uint32(ad)>>22) | i
	*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(cc)
	cd = base.I32_wrap_i64(int64(uint64(h)>>29)) | i
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(cd)
	ce = base.I32_wrap_i64(int64(uint64(h)>>36)) | i
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(ce)
	cf = base.I32_wrap_i64(int64(uint64(h)>>43)) | i
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(cf)
	cg = base.I32_wrap_i64(int64(uint64(h)>>50)) | i
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(cg)
	ch = base.I32_wrap_i64(int64(uint64(h)>>57)) | i
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ch)
	aT = 9
E:
	ae = aT
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ae + R
	H = V
	I = aF
h:
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aV = ci + aU<<3
	cw = *(*int64)(unsafe.Add(a, uint32(aV)))
	cx = int64(*(*int32)(unsafe.Add(a, uint32(b)+28)))
	*(*int64)(unsafe.Add(a, uint32(aV))) = cw + cx
	af = aU + 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = af
	if I != 0 {
		ag = H
		ah = I
		goto e
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if af < cj {
		w = af
		goto t
	}
	aW = H
F:
	cz = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cz + 1
	ck = Fn21024(m, l0, l2, b+8)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	J = aW
	aX = ck
G:
	if J != 0 {
		goto H
	}
I:
	m.G0 = b + 32
	return aX
e:
	cy = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cy + 1
	J = ag
	aX = ah
	goto G
a:
	return 0
r:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	ag = p
	ah = aj
	goto e
s:
	aW = p
	goto F
u:
	K = *(*int32)(unsafe.Add(a, uint32(l1+w<<2+8)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j == 0 {
		goto J
	}
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(K)+16)))
	al = 1025
	if a6&al != al {
		e = K
		q = g
		r = g
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(j)+120))
	if am == 0 {
		goto j
	}
	an = w + 1
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(j)+144)))
	if uint32(a7) <= uint32(an) {
		goto j
	}
	n = am + an*40
K:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(n)+16)))
	if aq&8192 != 0 {
		goto L
	}
M:
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	as = *(*int32)(unsafe.Add(a, uint32(j)+36))
	if as == 0 {
		goto N
	}
O:
	bb = Fn19916(m, ar, as)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	au = bb
P:
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = au
	bd = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if bd != 0 {
		goto Q
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if be == 0 {
		goto R
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+16))
	av = bg + bh + 1
	bi = Fn19927(m, bf, av)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bl = Fn20021(m, bk, av)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	e = n
	q = bl
	r = bi
f:
	bn = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if bn == 0 {
		f = e
		L = q
		N = r
		goto g
	}
	bo = Fn20990(m, c, e)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo == 0 {
		f = e
		L = q
		N = r
		goto g
	}
	x = Fn19983(m, e)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(e)+16)))
	if y&2 == 0 {
		goto k
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	if br != 1 {
		goto k
	}
	bs = *(*int32)(unsafe.Add(a, uint32(e)+12))
	k = bs
b:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	if bw == 0 {
		A = 16
		goto l
	}
	ax = 20
	if k == 17 {
		Q = ax
		goto m
	}
	z = 17
S:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(z+x))))
	if bx == 0 {
		A = z
		goto l
	}
	ay = z + 1
	if ay != k {
		z = ay
		goto S
	}
	Q = ax
m:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+28))
	l = bU
	aF = Q
	goto v
c:
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = 0
	Q = D
	goto m
n:
	bH = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if bH == 0 {
		goto T
	}
U:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if aE != 0 {
		goto V
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)+76))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+100))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	bS = m.T0[bR].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, bN, b+20, 4, O, P, bO, bP, 14157)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	D = bS
	goto c
g:
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	aB = 514
	if aA&aB != aB {
		goto o
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	if by != 1 {
		goto o
	}
	bz = *(*int32)(unsafe.Add(a, uint32(f)+8))
	B = bz
p:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	if C&2 == 0 {
		goto q
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	if bC != 1 {
		goto q
	}
	bD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	s = bD
d:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = N
	if B != 0 {
		O = B
		P = s
		goto n
	}
	D = 0
	goto c
J:
	e = K
	q = g
	r = g
	goto f
j:
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	ap = 25
	*(*int32)(unsafe.Add(a, uint32(ao)+64)) = ap
	Fn19925(m, ao, ap)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	n = 23766712
	goto K
L:
	a9 = aq&40959 | 16384
	*(*uint16)(unsafe.Add(a, uint32(n)+16)) = uint16(a9)
	goto M
N:
	at = 0
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+87)))
	if ba == at {
		au = at
		goto P
	}
	goto O
Q:
	e = n
	q = g
	r = 0
	goto f
R:
	f = n
	L = g
	N = 0
	goto g
k:
	if y&16 != 0 {
		goto W
	}
	if y&1 != 0 {
		k = 0
		goto b
	}
	bu = Fn19987(m, e, 1)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	k = bu
	goto b
W:
	aw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if y&1024 == 0 {
		k = aw
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(e)))
	k = bt + aw
	goto b
l:
	az = 16
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = x + az
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = A - az
	O = A + x + 1
	P = k + (A ^ -1)
	goto n
o:
	if aA&1 != 0 {
		B = 0
		goto p
	}
	bA = Fn19870(m, f, 1)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	B = bA
	goto p
q:
	if C&16 != 0 {
		goto X
	}
	if C&1 != 0 {
		s = 0
		goto d
	}
	bF = Fn19987(m, f, 1)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	s = bF
	goto d
X:
	aC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if C&1024 == 0 {
		s = aC
		goto d
	}
	bE = *(*int32)(unsafe.Add(a, uint32(f)))
	s = bE + aC
	goto d
T:
	aD = Fn21022(m, c)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if aD != 0 {
		D = aD
		goto c
	}
	goto U
V:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+76))
	bK = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	bL = m.T0[bK].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, bJ, b+20, 4, O, P, 14157)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	D = bL
	goto c
w:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+8))
	V = bV
	goto A
x:
	aH = S
	goto y
B:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(l)
	ae = 1
	goto i
C:
	bZ = l & 127
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(bZ)
	b0 = int32(uint32(l)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(b0)
	ae = 2
	goto i
D:
	b1 = m.G0
	t = b1 - 16
	ai = h
	u = 1
	W = t + 3
	E = 0
Y:
	b2 = base.I32_wrap_i64(ai) | 128
	*(*uint8)(unsafe.Add(a, uint32(E+(t+6)))) = uint8(b2)
	X = 1
	Y = E + X
	aY = int64(uint64(ai) >> 7)
	if aY != 0 {
		ai = aY
		u = u + X
		W = W + X
		E = Y
		goto Y
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+6)))
	b4 = b3 & 127
	*(*uint8)(unsafe.Add(a, uint32(t)+6)) = uint8(b4)
	aJ = u & 3
	aK = 0
	if 4 <= uint32(u) {
		goto Z
	}
	aP = E
	aQ = aK
aa:
	aa = d + aQ
	ab = t + 6 + aP
	aR = aJ
ab:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(b9)
	ac = 1
	aS = aR - ac
	if aS != 0 {
		aa = aa + ac
		ab = ab - ac
		aR = aS
		goto ab
	}
ac:
	aT = Y
	goto E
Z:
	o = W
	Z = aK
ad:
	F = d + Z
	aL = 3
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(o+aL))))
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(b5)
	aM = 1
	aN = 2
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(o+aN))))
	*(*uint8)(unsafe.Add(a, uint32(F+aM))) = uint8(b6)
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(o+aM))))
	*(*uint8)(unsafe.Add(a, uint32(F+aN))) = uint8(b7)
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	*(*uint8)(unsafe.Add(a, uint32(F+aL))) = uint8(b8)
	aO = 4
	G = Z + aO
	if u&-4 != G {
		o = o - aO
		Z = G
		goto ad
	}
	if aJ == 0 {
		goto ac
	}
	aP = G ^ -1 + Y
	aQ = G
	goto aa
H:
	cm = *(*int32)(unsafe.Add(a, _consts[88]))
	if cm != 0 {
		goto ae
	}
af:
	cu = *(*int32)(unsafe.Add(a, _consts[89]))
	m.T0[cu].(func(*base.Module, int32))(m, J)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	goto I
ae:
	cn = *(*int32)(unsafe.Add(a, _consts[90]))
	co = m.T0[cn].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = 25702016
	cr = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, _consts[91])) = cr - co
	cs = 25702052
	ct = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, _consts[92])) = ct - 1
	goto af
}
func Fn22678(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aR, q, aS, aT, aU, aV, J, f, g, aW, b, r, K, h, d, L int32
	var N, s, aX, aY, aZ, a0, a1, a2, a3, i, p, O, a4, a5, j, P int32
	var Q, a6, R, S, T, a7, a8, U, w, a9, ba, V, W, x, X, bb int32
	var bc, Y, y, bd, Z, z, aa, be, bf, ab, bg, bh, ac, ad, ae, af int32
	var t, ag, ah, ai, aj, ak, al, A, am, B, an, ao, ap, aq, ar, as int32
	var C, D, bi, c, e, E, at, u, bj, bk, bl, bm, bn, bo, k, o int32
	var au, av, aw, ax, ay, F, az, G, aA, aB, aC, aD, l, n, bp, bq int32
	var aE, v, aF, aG, H, aH, aI, aJ, aK, br, bs, I, aL, bt, bu, aM int32
	var aN, bv, bw, aO, aP, aQ int32
	aR = m.G0
	q = aR - 256
	m.G0 = q
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+124))
	if aU == 8 {
		goto c
	}
	f = 1
d:
	g = aS + 4096
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	b = l2
	r = 0
	K = 9
e:
	h = r + aW
	d = r + q
	L = int32(*(*int16)(unsafe.Add(a, uint32(b+16))))
	N = int32(*(*uint16)(unsafe.Add(a, uint32(b+32))))
	if (L|N)&65535 != 0 {
		p = N
		goto a
	}
	s = 0
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(b+48))))
	if aX != 0 {
		p = s
		goto a
	}
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(b - -64))))
	if aY != 0 {
		p = s
		goto a
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(b+80))))
	if aZ != 0 {
		p = s
		goto a
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(b+96))))
	if a0 != 0 {
		p = s
		goto a
	}
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(b+112))))
	if a1 != 0 {
		p = s
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(h)))
	a3 = int32(*(*int16)(unsafe.Add(a, uint32(b))))
	i = a2 * (f * a3) >> 12
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	*(*int32)(unsafe.Add(a, uint32(d+192))) = i
	*(*int32)(unsafe.Add(a, uint32(d+160))) = i
	*(*int32)(unsafe.Add(a, uint32(d+128))) = i
	*(*int32)(unsafe.Add(a, uint32(d+96))) = i
	*(*int32)(unsafe.Add(a, uint32(d - -64))) = i
	*(*int32)(unsafe.Add(a, uint32(d+32))) = i
	ap = i
	aq = 224
f:
	*(*int32)(unsafe.Add(a, uint32(q+(aq+r)))) = ap
	ar = 1
	as = K - ar
	if uint32(ar) < uint32(as) {
		b = b + 2
		r = r + 4
		K = as
		goto e
	}
	C = 0
	D = l3
g:
	bi = *(*int32)(unsafe.Add(a, uint32(D)))
	c = bi + l4<<1
	e = C + q
	E = *(*int32)(unsafe.Add(a, uint32(e+4)))
	at = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if E|at != 0 {
		o = at
		goto b
	}
	u = 0
	bj = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if bj != 0 {
		o = u
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if bk != 0 {
		o = u
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(e+20)))
	if bl != 0 {
		o = u
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e+24)))
	if bm != 0 {
		o = u
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(e+28)))
	if bn != 0 {
		o = u
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(g+int32(uint32(bo)>>3)&32766))))
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(k)
	*(*uint16)(unsafe.Add(a, uint32(c)+10)) = uint16(k)
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(k)
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(k)
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(k)
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(k)
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(k)
	aO = k
	aP = 14
h:
	*(*uint16)(unsafe.Add(a, uint32(c+aP))) = uint16(aO)
	aQ = C + 32
	if aQ != 256 {
		C = aQ
		D = D + 4
		goto g
	}
	m.G0 = q + 256
	return
c:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if aV == 12 {
		goto i
	}
	J = 1
j:
	f = J
	goto d
i:
	J = 16
	goto j
a:
	O = 224
	a4 = *(*int32)(unsafe.Add(a, uint32(h+O)))
	a5 = int32(*(*int16)(unsafe.Add(a, uint32(b+112))))
	j = 12
	P = a4 * (f * a5) >> (uint(j) % 32)
	Q = 32
	a6 = *(*int32)(unsafe.Add(a, uint32(h+Q)))
	R = a6 * (f * L) >> (uint(j) % 32)
	S = P + R
	T = 160
	a7 = *(*int32)(unsafe.Add(a, uint32(h+T)))
	a8 = int32(*(*int16)(unsafe.Add(a, uint32(b+80))))
	U = a7 * (f * a8) >> (uint(j) % 32)
	w = 96
	a9 = *(*int32)(unsafe.Add(a, uint32(h+w)))
	ba = int32(*(*int16)(unsafe.Add(a, uint32(b+48))))
	V = a9 * (f * ba) >> (uint(j) % 32)
	W = U + V
	x = S + W
	X = 192
	bb = *(*int32)(unsafe.Add(a, uint32(h+X)))
	bc = int32(*(*int16)(unsafe.Add(a, uint32(b+w))))
	Y = bb * (f * bc) >> (uint(j) % 32)
	y = -64
	bd = *(*int32)(unsafe.Add(a, uint32(h-y)))
	Z = bd * (f * base.I32_extend16_s(p)) >> (uint(j) % 32)
	z = Y + Z
	aa = 128
	be = *(*int32)(unsafe.Add(a, uint32(h+aa)))
	bf = int32(*(*int16)(unsafe.Add(a, uint32(b-y))))
	ab = be * (f * bf) >> (uint(j) % 32)
	bg = *(*int32)(unsafe.Add(a, uint32(h)))
	bh = int32(*(*int16)(unsafe.Add(a, uint32(b))))
	ac = bg * (f * bh) >> (uint(j) % 32)
	ad = ab + ac
	ae = z + ad
	*(*int32)(unsafe.Add(a, uint32(d))) = x + ae
	*(*int32)(unsafe.Add(a, uint32(d+O))) = ae - x
	af = 362
	t = 8
	ag = (Z-Y)*af>>(uint(t)%32) - z
	ah = ac - ab
	ai = ag + ah
	aj = U - V
	ak = R - P
	al = (ak + aj) * 473 >> (uint(t) % 32)
	A = aj*-669>>(uint(t)%32) - x + al
	*(*int32)(unsafe.Add(a, uint32(d+X))) = ai - A
	*(*int32)(unsafe.Add(a, uint32(d+Q))) = A + ai
	am = ah - ag
	B = (S-W)*af>>(uint(t)%32) - A
	*(*int32)(unsafe.Add(a, uint32(d+T))) = am - B
	*(*int32)(unsafe.Add(a, uint32(d-y))) = B + am
	an = B + (ak*277>>(uint(t)%32) - al)
	ao = ad - z
	*(*int32)(unsafe.Add(a, uint32(d+aa))) = an + ao
	ap = ao - an
	aq = w
	goto f
b:
	au = *(*int32)(unsafe.Add(a, uint32(e+28)))
	av = au + E
	aw = *(*int32)(unsafe.Add(a, uint32(e+12)))
	ax = *(*int32)(unsafe.Add(a, uint32(e+20)))
	ay = aw + ax
	F = av + ay
	az = *(*int32)(unsafe.Add(a, uint32(e+24)))
	G = az + o
	aA = *(*int32)(unsafe.Add(a, uint32(e+16)))
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	aC = aA + aB
	aD = G + aC
	l = 3
	n = 32766
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(g+int32(uint32(F+aD)>>(uint(l)%32))&n))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bp)
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(g+int32(uint32(aD-F)>>(uint(l)%32))&n))))
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(bq)
	aE = ax - aw
	v = 8
	aF = E - au
	aG = (aF + aE) * 473 >> (uint(v) % 32)
	H = aE*-669>>(uint(v)%32) - F + aG
	aH = 362
	aI = (o-az)*aH>>(uint(v)%32) - G
	aJ = aB - aA
	aK = aI + aJ
	br = int32(*(*uint16)(unsafe.Add(a, uint32(g+int32(uint32(H+aK)>>(uint(l)%32))&n))))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(br)
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(g+int32(uint32(aK-H)>>(uint(l)%32))&n))))
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(bs)
	I = (av-ay)*aH>>(uint(v)%32) - H
	aL = aJ - aI
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(g+int32(uint32(I+aL)>>(uint(l)%32))&n))))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(bt)
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(g+int32(uint32(aL-I)>>(uint(l)%32))&n))))
	*(*uint16)(unsafe.Add(a, uint32(c)+10)) = uint16(bu)
	aM = I + (aF*277>>(uint(v)%32) - aG)
	aN = aC - G
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(g+int32(uint32(aM+aN)>>(uint(l)%32))&n))))
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(bv)
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(g+int32(uint32(aN-aM)>>(uint(l)%32))&n))))
	aO = bw
	aP = 6
	goto h
}
func Fn22686(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aJ, t, aK, aL, h, u, b, j, J, aM, C, aN, v, D, aO, w int32
	var aP, x, K, L, aQ, aR, k, N, aS, aT, O, E, P, Q, aU, aV int32
	var l, aW, aX, y, R, S, T, aY, aZ, n, U, V, a0, a1, o, F int32
	var W, X, c, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	var d, i, G, a2, e, p, al, z, am, an, q, ao, r, H, ap, aq int32
	var a3, ar, A, B, as, s, at, I, au, av, f, g, a4, a5, aw, ax int32
	var ay, az, aA, a6, a7, aB, aC, aD, a8, a9, aE, aF, ba, bb, aG, aH int32
	var bc, bd, be, aI int32
	aJ = m.G0
	t = aJ - 352
	m.G0 = t
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	h = l2
	u = 0
	for {
		b = u + t
		j = u + aL
		J = 192
		aM = *(*int32)(unsafe.Add(a, uint32(j+J)))
		C = 96
		aN = int32(*(*int16)(unsafe.Add(a, uint32(h+C))))
		v = aM * aN
		D = -64
		aO = *(*int32)(unsafe.Add(a, uint32(j-D)))
		w = 32
		aP = int32(*(*int16)(unsafe.Add(a, uint32(h+w))))
		x = aO * aP
		K = v + x
		L = 128
		aQ = *(*int32)(unsafe.Add(a, uint32(j+L)))
		aR = int32(*(*int16)(unsafe.Add(a, uint32(h-D))))
		k = aQ * aR
		N = K - k
		aS = int32(*(*int16)(unsafe.Add(a, uint32(h))))
		aT = *(*int32)(unsafe.Add(a, uint32(j)))
		O = aS*aT<<13 | 1024
		E = N*11116 + O
		P = (k - v) * 20862
		Q = E + P + v*17333
		aU = *(*int32)(unsafe.Add(a, uint32(j+C)))
		aV = int32(*(*int16)(unsafe.Add(a, uint32(h+48))))
		l = aU * aV
		aW = *(*int32)(unsafe.Add(a, uint32(j+w)))
		aX = int32(*(*int16)(unsafe.Add(a, uint32(h+16))))
		y = aW * aX
		R = l + y
		S = R * 7274
		T = 160
		aY = *(*int32)(unsafe.Add(a, uint32(j+T)))
		aZ = int32(*(*int16)(unsafe.Add(a, uint32(h+80))))
		n = aY * aZ
		U = (n + y) * 5492
		V = 224
		a0 = *(*int32)(unsafe.Add(a, uint32(j+V)))
		a1 = int32(*(*int16)(unsafe.Add(a, uint32(h+112))))
		o = a0 * a1
		F = (o + (n + R)) * 3264
		W = F + (o+y)*3000
		X = S + y*-7562 + U + W
		c = 11
		*(*int32)(unsafe.Add(a, uint32(b+320))) = (Q - X) >> (uint(c) % 32)
		*(*int32)(unsafe.Add(a, uint32(b))) = (X + Q) >> (uint(c) % 32)
		Y = E + (k-x)*3529
		Z = Y + k*-14924 + P
		aa = F + (l+n)*-9527
		ab = (o + l) * -14731
		ac = aa + (S + l*16984 + ab)
		*(*int32)(unsafe.Add(a, uint32(b+288))) = (Z - ac) >> (uint(c) % 32)
		*(*int32)(unsafe.Add(a, uint32(b+w))) = (Z + ac) >> (uint(c) % 32)
		ad = U + n*-9766 + aa
		ae = E + K*-9467
		af = ae + v*-6461
		*(*int32)(unsafe.Add(a, uint32(b-D))) = (ad + af) >> (uint(c) % 32)
		*(*int32)(unsafe.Add(a, uint32(b+256))) = (af - ad) >> (uint(c) % 32)
		ag = ab + o*17223 + W
		ah = Y + x*-12399
		*(*int32)(unsafe.Add(a, uint32(b+C))) = (ag + ah) >> (uint(c) % 32)
		*(*int32)(unsafe.Add(a, uint32(b+V))) = (ah - ag) >> (uint(c) % 32)
		ai = n*8203 + l*-12019 + o*-13802 + F
		aj = k*15929 + x*-11395 + ae
		*(*int32)(unsafe.Add(a, uint32(b+L))) = (ai + aj) >> (uint(c) % 32)
		*(*int32)(unsafe.Add(a, uint32(b+J))) = (aj - ai) >> (uint(c) % 32)
		*(*int32)(unsafe.Add(a, uint32(b+T))) = (N*-11585 + O) >> (uint(c) % 32)
		ak = u + 4
		if ak != w {
			h = h + 2
			u = ak
			continue
		}
		break
		break
	}
	d = aK + 128
	i = t
	G = 0
	for {
		a2 = *(*int32)(unsafe.Add(a, uint32(l3+G)))
		e = a2 + l4
		p = *(*int32)(unsafe.Add(a, uint32(i+12)))
		al = 4
		z = *(*int32)(unsafe.Add(a, uint32(i+al)))
		am = p + z
		an = am * 7274
		q = *(*int32)(unsafe.Add(a, uint32(i+20)))
		ao = (q + z) * 5492
		r = *(*int32)(unsafe.Add(a, uint32(i+28)))
		H = (q + am + r) * 3264
		ap = H + (z+r)*3000
		aq = an + z*-7562 + ao + ap
		a3 = *(*int32)(unsafe.Add(a, uint32(i)))
		ar = a3<<13 + 131072
		A = *(*int32)(unsafe.Add(a, uint32(i+24)))
		B = *(*int32)(unsafe.Add(a, uint32(i+8)))
		as = A + B
		s = *(*int32)(unsafe.Add(a, uint32(i+16)))
		at = as - s
		I = ar + at*11116
		au = (s - A) * 20862
		av = I + au + A*17333
		f = 18
		g = 1023
		a4 = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(aq+av)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(a4)
		a5 = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(av-aq)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e)+10)) = uint8(a5)
		aw = H + (p+q)*-9527
		ax = (p + r) * -14731
		ay = aw + (an + p*16984 + ax)
		az = I + (s-B)*3529
		aA = az + s*-14924 + au
		a6 = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(ay+aA)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(a6)
		a7 = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(aA-ay)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e)+9)) = uint8(a7)
		aB = ao + q*-9766 + aw
		aC = I + as*-9467
		aD = aC + A*-6461
		a8 = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(aB+aD)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(a8)
		a9 = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(aD-aB)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(a9)
		aE = ax + r*17223 + ap
		aF = az + B*-12399
		ba = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(aE+aF)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(ba)
		bb = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(aF-aE)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e)+7)) = uint8(bb)
		aG = q*8203 + p*-12019 + r*-13802 + H
		aH = s*15929 + B*-11395 + aC
		bc = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(aG+aH)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(bc)
		bd = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(aH-aG)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e)+6)) = uint8(bd)
		be = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(at*268423871+ar)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e)+5)) = uint8(be)
		aI = G + al
		if aI != 44 {
			i = i + 32
			G = aI
			continue
		}
		break
		break
	}
	m.G0 = t + 352
	return
}
func Fn22863(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, a4, b, ac, a5, f, ad, a6, a7, a8, a9, ba, k, ae, af, ag int32
	var r, ah, s, ai, t, aj, u, ak, v, al, w, am, x, an, y, ao int32
	var z, ap, A, aq, B, ar, C, as, at, bb, bc, bd, l, be, au, av int32
	var D, E, aw, ax, c, n, F, G, g, ay, az, aA, H, I, J, K int32
	var aB, L, N, bf, bg, O, o, aC, d, P, aD, aE, aF, aG, aH, bh int32
	var bi, bj, bk, aI, bl, aJ, bm, bn, bo, Q, R, S, T, U, aK, V int32
	var aL, W, aM, X, aN, aO, bp, aP, aQ, aR, aS, aT, p, Y, aU, bq int32
	var br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, aV, bC, aW, bD, bE int32
	var bF, Z, bG, bH, bI, aX, bJ, bK, aY, bL, bM, bN, h int32
	var aa, aZ, e, i, ab, a0, bO, a1, a2, j, a3 float64
	q = 0
	a4 = m.G0
	b = a4 - 16
	m.G0 = b
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q < ac {
		goto b
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if a5&16 == 0 {
		goto i
	}
j:
	ae = int32(*(*int8)(unsafe.Add(a, uint32(l0)+120)))
	if ae < 2 {
		goto d
	}
	af = int32(*(*int8)(unsafe.Add(a, uint32(l0)+100)))
	ag = int32(*(*int8)(unsafe.Add(a, uint32(l0)+101)))
	if ag < af {
		goto k
	}
	r = ag
l:
	ah = int32(*(*int8)(unsafe.Add(a, uint32(l0)+102)))
	if ah < r {
		goto m
	}
	s = ah
n:
	ai = int32(*(*int8)(unsafe.Add(a, uint32(l0)+103)))
	if ai < s {
		goto o
	}
	t = ai
p:
	aj = int32(*(*int8)(unsafe.Add(a, uint32(l0)+104)))
	if aj < t {
		goto q
	}
	u = aj
r:
	ak = int32(*(*int8)(unsafe.Add(a, uint32(l0)+105)))
	if ak < u {
		goto s
	}
	v = ak
t:
	al = int32(*(*int8)(unsafe.Add(a, uint32(l0)+106)))
	if al < v {
		goto u
	}
	w = al
v:
	am = int32(*(*int8)(unsafe.Add(a, uint32(l0)+107)))
	if am < w {
		goto w
	}
	x = am
x:
	an = int32(*(*int8)(unsafe.Add(a, uint32(l0)+108)))
	if an < x {
		goto y
	}
	y = an
z:
	ao = int32(*(*int8)(unsafe.Add(a, uint32(l0)+117)))
	if ao < y {
		goto A
	}
	z = ao
B:
	ap = int32(*(*int8)(unsafe.Add(a, uint32(l0)+118)))
	if ap < z {
		goto C
	}
	A = ap
D:
	aq = int32(*(*int8)(unsafe.Add(a, uint32(l0)+119)))
	if aq < A {
		goto E
	}
	B = aq
F:
	ar = int32(*(*int8)(unsafe.Add(a, uint32(l0)+123)))
	if ar < B {
		goto G
	}
	C = ar
H:
	as = 0
	if as < C {
		goto I
	}
	at = as
J:
	if uint32(ae) < uint32(at) {
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	aI = bb
K:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < bl {
		goto b
	}
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(l0)+121)))
	if aJ <= 1 {
		goto L
	}
	Q = int32(*(*int8)(unsafe.Add(a, uint32(l0)+109)))
	R = int32(*(*int8)(unsafe.Add(a, uint32(l0)+110)))
	if R < Q {
		goto M
	}
	S = R
N:
	T = int32(*(*int8)(unsafe.Add(a, uint32(l0)+111)))
	if T < S {
		goto O
	}
	U = T
P:
	aK = int32(*(*int8)(unsafe.Add(a, uint32(l0)+112)))
	if aK < U {
		goto Q
	}
	V = aK
R:
	aL = int32(*(*int8)(unsafe.Add(a, uint32(l0)+113)))
	if aL < V {
		goto S
	}
	W = aL
T:
	aM = int32(*(*int8)(unsafe.Add(a, uint32(l0)+114)))
	if aM < W {
		goto U
	}
	X = aM
V:
	aN = 0
	if aN < X {
		goto W
	}
	aO = aN
X:
	if uint32(aJ) < uint32(aO) {
		aP = Q
		aQ = R
		aR = T
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	e = base.F64_convert_i32_s(bp)
Y:
	i = base.F64_mul(base.F64_add(base.F64_convert_i32_s(aI), float64(-2.440588e+06)), float64(8.64e+07))
	bw = int32(*(*int8)(unsafe.Add(a, uint32(l0)+115)))
	if bw <= 1 {
		goto Z
	}
aa:
	by = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	a3 = base.F64_sub(base.F64_sub(base.F64_add(i, e), base.F64_convert_i32_s(by)), base.F64_convert_i32_s(bz))
ab:
	*(*float64)(unsafe.Add(a, uint32(l0)+128)) = a3
b:
	m.G0 = b + 16
	return
i:
	f = q
	ad = ac
ac:
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(l0+f+100))))
	if 2 <= a6 {
		goto ad
	}
	k = ad
ae:
	if k <= 0 {
		goto af
	}
ag:
	if 0 < k {
		goto b
	}
	goto j
ad:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+184))
	m.T0[a8].(func(*base.Module, int32, int32, int32))(m, l0, f, l1)
	a = m.M
	a9 = m.ExcPending
	if a9 == 0 {
		ba = *(*int32)(unsafe.Add(a, uint32(l1)))
		k = ba
		goto ae
	}
a:
	return
af:
	if uint32(f) < 23 {
		f = f + 1
		ad = k
		goto ac
	}
	goto ag
d:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+188))
	l = m.T0[bd].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	if au != -1 {
		goto ah
	}
ai:
	aH = 5
aj:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+176))
	bj = m.T0[bi].(func(*base.Module, int32, int32, int32) int32)(m, l0, aH, l1)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	aI = bj
	goto K
k:
	r = af
	goto l
m:
	s = r
	goto n
o:
	t = s
	goto p
q:
	u = t
	goto r
s:
	v = u
	goto t
u:
	w = v
	goto v
w:
	x = w
	goto x
y:
	y = x
	goto z
A:
	z = y
	goto B
C:
	A = z
	goto D
E:
	B = A
	goto F
G:
	C = B
	goto H
I:
	at = C
	goto J
ah:
	av = au
	D = l + 4
	E = q
ak:
	aw = l + E*384
	ax = 0
	c = av
	n = 24
	F = D
	G = ax
	g = ax
al:
	ay = base.B2i32(31 < c) << 2
	az = *(*int32)(unsafe.Add(a, uint32(ay+(aw+G<<5))))
	if az == -1 {
		goto am
	}
	aA = az
	H = ay + F
	I = 0
an:
	J = int32(*(*int8)(unsafe.Add(a, uint32(aA+(l0+100)))))
	if J == 0 {
		d = n
		P = g
		goto f
	}
	if J < I {
		goto ao
	}
	K = J
ap:
	aB = *(*int32)(unsafe.Add(a, uint32(H)))
	if aB != -1 {
		aA = aB
		H = H + 4
		I = K
		goto an
	}
	L = K
aq:
	if L <= g {
		d = n
		P = g
		goto f
	}
	if c < 32 {
		goto ar
	}
	N = c & 31
	if N == 5 {
		goto as
	}
at:
	O = N
	o = N
g:
	if O == o {
		goto au
	}
	aC = g
av:
	d = o
	P = aC
f:
	aD = G + 1
	aE = *(*int32)(unsafe.Add(a, uint32(aw+aD<<5)))
	if aE != -1 {
		c = aE
		n = d
		F = F + 32
		G = aD
		g = P
		goto al
	}
	aF = E + 1
	aG = *(*int32)(unsafe.Add(a, uint32(l+aF*384)))
	if aG != -1 {
		goto aw
	}
ax:
	if d != 24 {
		aH = d
		goto aj
	}
	goto ai
am:
	L = 0
	goto aq
ao:
	K = I
	goto ap
ar:
	O = c
	o = c
	goto g
as:
	bf = int32(*(*int8)(unsafe.Add(a, uint32(l0)+104)))
	bg = int32(*(*int8)(unsafe.Add(a, uint32(l0)+105)))
	if bg <= bf {
		O = 5
		o = n
		goto g
	}
	goto at
au:
	aC = L
	goto av
aw:
	if d == 24 {
		av = aG
		D = D + 384
		E = aF
		goto ak
	}
	goto ax
e:
	aS = base.I32_extend8_s(aQ)
	aT = base.I32_extend8_s(aP)
	if aT < aS {
		goto ay
	}
	p = aT
az:
	Y = base.I32_extend8_s(aR)
	if Y < p {
		goto aA
	}
	aU = Y
aB:
	if aU == 0 {
		aa = float64(0)
		goto h
	}
	if p <= Y {
		goto aC
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aa = base.F64_add(base.F64_convert_i32_s(br), base.F64_convert_i32_u((0-bs&1)&12))
h:
	aZ = float64(60)
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	e = base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(aa, aZ), base.F64_convert_i32_s(bt)), aZ), base.F64_convert_i32_s(bu)), float64(1000)), base.F64_convert_i32_s(bv))
	goto Y
L:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+109)))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+110)))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+111)))
	aP = bm
	aQ = bn
	aR = bo
	goto e
M:
	S = Q
	goto N
O:
	U = S
	goto P
Q:
	V = U
	goto R
S:
	W = V
	goto T
U:
	X = W
	goto V
W:
	aO = X
	goto X
ay:
	p = aS
	goto az
aA:
	aU = p
	goto aB
aC:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aa = base.F64_convert_i32_s(bq)
	goto h
aD:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if bA&16 != 0 {
		goto aE
	}
aF:
	aV = Fn22864(m, l0, i, e, l1)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	ab = base.F64_sub(base.F64_add(i, e), base.F64_convert_i32_s(aV))
	bD = *(*int32)(unsafe.Add(a, uint32(aW)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+24))
	m.T0[bE].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, aW, ab, 0, b+12, b+8, l1)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	a0 = float64(0)
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < Z {
		h = Z
		j = a0
		goto c
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bG+bH == aV {
		goto aG
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if bI&16 == 0 {
		goto aH
	}
	bJ = Fn22841(m, l0, ab, b, l1)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bO = *(*float64)(unsafe.Add(a, uint32(b)))
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aY <= 0 {
		goto aI
	}
	a1 = float64(0)
aJ:
	if bJ != 0 {
		goto aK
	}
	a2 = float64(0)
aL:
	h = aY
	j = a2
c:
	if 0 < h {
		goto b
	}
	a3 = j
	goto ab
Z:
	bx = int32(*(*int8)(unsafe.Add(a, uint32(l0)+116)))
	if bx < 2 {
		goto aD
	}
	goto aa
aM:
	bL = Fn22864(m, l0, i, e, l1)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = bN
	j = base.F64_sub(base.F64_add(i, e), base.F64_convert_i32_s(bL))
	goto c
aE:
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+141)))
	if bB&7 != 2 {
		goto aM
	}
	goto aF
aG:
	h = Z
	j = ab
	goto c
aH:
	aX = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = aX
	h = aX
	j = a0
	goto c
aI:
	a1 = bO
	goto aJ
aK:
	a2 = a1
	goto aL
}
func Fn23772(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, ai, h, d, e, aj, ak, al, o, t, am, I, an, ao, ap, u int32
	var aq, J, ar, as, at, au, K, av, p, v, aw, L, ax, ay, az, aA int32
	var aB, aC, aD, N, aE, aF, aG, aH, b, aI, O, aJ, aK, aL, aM, aN int32
	var aO, i, aP, c, aQ, aR, f, aS, aT, g, aU, aV, B, aW, aX, aY int32
	var aZ, a0, P, a1, l, a2, a3, a4, Q, q, R, w, C, a5, D, a6 int32
	var x, r, j, S, T, U, n, E, V, a7, a8, a9, ba, bb, bc, bd int32
	var be, bf, bg, W, X, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br int32
	var F, bs, bt, bu, bv, Y, bw, Z, bx, by, bz, aa, ab, s, ac, y int32
	var ad, bA, bB, bC, ae, bD, bE, bF, bG, bH, bI, bJ, af, ag, bK, bL int32
	var bM, bN, bO, bP, bQ, bR, bS, bT, bU, k, bV, ah, bW, bX, bY, bZ int32
	var b0, b1, b2, b3, z, b4, b5 int32
	var G, H int64
	_, _, _, _, _, _, _, _, _, _, _, _ = as, aC, bc, be, bi, bk, bo, bF, bH, bL, bN, bR
	A = 0
	ai = m.G0
	h = ai - 272
	m.G0 = h
	d = h + 140
	*(*int64)(unsafe.Add(a, uint32(d)+124)) = 20
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(A)
	e = h + 8
	*(*int64)(unsafe.Add(a, uint32(e)+124)) = 20
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aj)
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+252))
	switch al {
	case 0, 3:
		goto o
	case 1, 4:
		goto p
	case 2:
		I = 0
		goto i
	case 5, 6:
		goto q
	case 7, 8:
		goto r
	default:
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+29)))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	u = l0 + 264
	Fn23820(m, ak, 1, I, an, ao, ap, 0, u)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	J = l0 + 8
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	as = Fn23493(m, u, d, 0, J, ar, l1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	K = 0
	av = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+252))
	switch av {
	case 0, 3:
		goto t
	case 1, 4:
		goto u
	case 2:
		L = K
		goto j
	case 5, 6:
		goto v
	case 7, 8:
		goto w
	default:
	}
d:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	goto s
e:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(t+o))))
	I = am
	goto i
r:
	if 4 <= uint32(o) {
		goto c
	}
	t = 23912432
	goto e
q:
	if 4 <= uint32(o) {
		goto c
	}
	t = 23912428
	goto e
p:
	if 4 <= uint32(o) {
		goto c
	}
	t = 23912424
	goto e
o:
	if 4 <= uint32(o) {
		goto c
	}
	t = 23912420
	goto e
a:
	return 0
x:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+29)))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	Fn23820(m, au, K, L, ax, ay, az, 0, u)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	aC = Fn23493(m, u, e, 0, J, aB, l1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(N)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+20))
	aG = m.T0[aF].(func(*base.Module, int32) int32)(m, N)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != 0 {
		goto y
	}
	k = Fn25405(m, 284)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if k == 0 {
		z = A
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bW = *(*int32)(unsafe.Add(a, uint32(ah)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+40))
	bY = m.T0[bX].(func(*base.Module, int32) int32)(m, ah)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 23911008
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	Fn23207(m, k+4, d)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	Fn23207(m, k+136, e)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(k)+269)) = uint8(b0)
	b3 = bY ^ 1
	*(*uint8)(unsafe.Add(a, uint32(k)+268)) = uint8(b3)
	*(*int32)(unsafe.Add(a, uint32(k+272))) = 0
	z = k
g:
	Fn23206(m, e)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	Fn23206(m, d)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	m.G0 = h + 272
	return z
j:
	goto x
f:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(v+p))))
	L = aw
	goto j
w:
	if 4 <= uint32(p) {
		goto d
	}
	v = 23912432
	goto f
v:
	if 4 <= uint32(p) {
		goto d
	}
	v = 23912428
	goto f
u:
	if 4 <= uint32(p) {
		goto d
	}
	v = 23912424
	goto f
t:
	if 4 <= uint32(p) {
		goto d
	}
	v = 23912420
	goto f
y:
	b = Fn25405(m, 716)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if b == 0 {
		z = A
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(O)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+40))
	aL = m.T0[aK].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = aL ^ 1
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aP = m.G0
	c = aP - 304
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(b))) = 23911008
	Fn23207(m, b+4, d)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	Fn23207(m, b+136, e)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+269)) = uint8(aO)
	*(*uint8)(unsafe.Add(a, uint32(b)+268)) = uint8(aN)
	*(*int32)(unsafe.Add(a, uint32(b+272))) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = 23910912
	f = b + 284
	G = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = G
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(aS)
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = 4294967321
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = G
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = G
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b + 336
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 24307056
	*(*int32)(unsafe.Add(a, uint32(f))) = 24307000
	aT = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+440)) = uint16(aT)
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = 24307284
	g = b + 500
	H = 0
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = H
	aU = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(aU)
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = 4294967321
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = H
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = H
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b + 552
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 24307056
	*(*int32)(unsafe.Add(a, uint32(g))) = 24307000
	aV = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+656)) = uint16(aV)
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = 24307284
	B = b + 436
	aW = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if aW <= 0 {
		goto k
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)+128))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+124))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+84))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if a0 != 0 {
		goto z
	}
	P = h + 224
A:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(aX+(aY+P)-1))))
	if a1 != 39 {
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if l == 0 {
		E = -1
		goto l
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+124))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if a4 != 0 {
		goto B
	}
	Q = h + 144
C:
	q = a2<<1 + Q
	R = 1
	w = l - R
	C = int32(*(*uint16)(unsafe.Add(a, uint32(q+w<<(uint(R)%32)))))
	if l < 2 {
		x = C
		r = w
		goto m
	}
	if C&64512 != 56320 {
		x = C
		r = w
		goto m
	}
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(q+l<<1-4))))
	if a5&64512 == 55296 {
		goto D
	}
	D = w
E:
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(q+D<<1))))
	x = a6
	r = D
m:
	j = x & 65535
	if x&63488 != 55296 {
		n = j
		goto b
	}
	if j&1024 == 0 {
		goto F
	}
	if r <= 0 {
		n = j
		goto b
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(q+r<<1-2))))
	if U&64512 != 55296 {
		n = j
		goto b
	}
	n = j + U<<10 - 56613888
b:
	E = n
l:
	V = 0
	Fn23729(m, c+152, i, V, V, l1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = Fn26551(m, c+152, E)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 != 0 {
		goto G
	}
	Fn26538(m, f)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	Fn26629(m, B)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
H:
	bo = Fn26540(m, c+152)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
I:
	F = b + 652
	bs = *(*int32)(unsafe.Add(a, uint32(e)+128))
	if bs <= 0 {
		goto n
	}
	bt = *(*int32)(unsafe.Add(a, uint32(e)+124))
	bu = *(*int32)(unsafe.Add(a, uint32(e)+84))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bv != 0 {
		goto J
	}
	Y = h + 92
K:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(bt+Y))))
	if bw != 39 {
		goto n
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)+128))
	if Z != 0 {
		goto L
	}
	ad = -1
M:
	Fn23729(m, c+152, i, 0, 1, l1)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = Fn26551(m, c+152, ad)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB != 0 {
		goto N
	}
	Fn26538(m, g)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	Fn26629(m, F)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
O:
	bR = Fn26540(m, c+152)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
P:
	m.G0 = c + 304
	z = b
	goto g
k:
	Fn26538(m, f)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	Fn26629(m, B)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto I
z:
	P = aZ
	goto A
B:
	Q = a3
	goto C
D:
	D = l - 2
	goto E
F:
	S = r + 1
	if S == l {
		n = j
		goto b
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(q+S<<1))))
	if T&64512 != 56320 {
		n = j
		goto b
	}
	E = j<<10 + T - 56613888
	goto l
G:
	Fn23729(m, c, i, 1, 0, l1)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	Fn26536(m, f, c)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = Fn26540(m, c)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = Fn26581(m, f)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < bg {
		goto Q
	}
	W = i + 2360
R:
	X = Fn26640(m, c, W)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = Fn26655(m, B, X)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = Fn26647(m, X)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto H
Q:
	W = i + 1860
	goto R
n:
	Fn26538(m, g)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	Fn26629(m, F)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto P
J:
	Y = bu
	goto K
L:
	bx = *(*int32)(unsafe.Add(a, uint32(e)+124))
	by = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bz != 0 {
		goto S
	}
	aa = h + 12
T:
	ab = bx<<1 + aa
	s = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	if Z == 1 {
		y = s
		goto h
	}
	if s&64512 != 55296 {
		y = s
		goto h
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(ab)+2)))
	if ac&64512 != 56320 {
		y = s
		goto h
	}
	y = s<<10 + ac - 56613888
h:
	ad = y
	goto M
S:
	aa = by
	goto T
N:
	ae = 1
	Fn23729(m, c, i, ae, ae, l1)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	Fn26536(m, g, c)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	bF = Fn26540(m, c)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = Fn26581(m, g)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < bJ {
		goto U
	}
	af = i + 2168
V:
	ag = Fn26640(m, c, af)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = Fn26655(m, F, ag)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = Fn26647(m, ag)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto O
U:
	af = i + 1860
	goto V
}
func Fn23876(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var l, f, u, P, v, w, Q, bd, x, R, S, T, U, V, W, b int32
	var c, X, be, Y, bf, Z, bg, aa, bh, ab, bi, ac, bj, ad, bk, ae int32
	var bl, n, af, bm, bn, bo, bp, ag, o, p, ah, ai, aj, y, ak, bq int32
	var z, al, br, bs, g, am, an, bt, ao, ap, bu, aq, ar, bv, as, at int32
	var bw, au, q, av, aw, ax, ay, az, aA, A, aB, bx, aC, B, aD, aE int32
	var aF, aG, i, C, aH, j, k, D, aI, aJ, aK, h, aL, aM, aN, E int32
	var aO, F, G, by, aP, aQ, aR, aS, aT, aU, r, d, e, aV, bz, aW int32
	var bA, aX, bB, aY, bC, aZ, bD, a0, bE, a1, bF, s, bG, a2, a3, bH int32
	var H, bI, a4, I, bJ, t, a5, a6, a7, bK, a8, bL, bM, J, K, L int32
	var a9, ba, N, bN, O, bb, bc, bO, bP, bQ int32
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = l3 - l
	if f <= 0 {
		goto g
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bo + f
	bp = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = bp | 2048
	ag = 1
	o = *(*int32)(unsafe.Add(a, uint32(l4)))
	if o <= ag {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	if l < 0 {
		goto b
	}
	p = ag
i:
	if f == 1 {
		i = l2
		C = p
		aH = 0
		goto j
	}
	ah = l3 + (l ^ -1)
	ai = 3
	aj = ah & ai
	if uint32(ai) <= uint32(f-2) {
		goto k
	}
	ay = l2
	az = p
l:
	aA = aj
	A = ay
	aB = az
m:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if bx != 0 {
		goto n
	}
	B = aB
o:
	aD = 1
	aE = aA - aD
	if aE != 0 {
		aA = aE
		A = A + aD
		aB = B
		goto m
	}
	aF = B
p:
	aG = f - 1
	i = l2 + aG
	C = aF
	aH = aG
j:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	k = f - aH
	D = k - 1
	if D == 0 {
		goto q
	}
	a3 = D << 2
	bH = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[93])))
	H = int32(uint32(bH*int32(uint32(j)>>(uint(D)%32))) >> 17)
	bI = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[94])))
	if H*bI != j {
		goto r
	}
	a4 = C
s:
	I = int32(uint32(H*6554) >> 16)
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(I*-10+H)+uint32(_consts[95]))))
	*(*int32)(unsafe.Add(a, uint32(l4))) = a4 + bJ
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if t <= 0 {
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	a5 = 1 - k
	if t-a5 <= 0 {
		goto a
	}
	a6 = 1
	a7 = 2
	bK = *(*int32)(unsafe.Add(a, uint32(a5<<(uint(a7)%32))+uint32(_consts[94])))
	a8 = k << (uint(a7) % 32)
	bL = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[94])))
	bM = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[93])))
	J = i + a6
	K = l0 + 9
	L = t - a6
	a9 = I
t:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	N = int32(uint32(int32(uint32(ba)>>(uint(k)%32))*bM) >> 17)
	bN = (ba-N*bL)*bK + a9
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(bN)
	if L <= 0 {
		goto a
	}
	O = 1
	bb = K + O
	*(*uint8)(unsafe.Add(a, uint32(bb))) = uint8(N)
	bc = L - O
	if 0 < k+bc {
		J = J + O
		K = bb
		L = bc
		a9 = N
		goto t
	}
a:
	bP = *(*int32)(unsafe.Add(a, uint32(l4)))
	if bP == 0 {
		goto d
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = bQ | 32
d:
	return
g:
	u = l0 + 9
	if l2 != u {
		goto u
	}
v:
	bm = *(*int32)(unsafe.Add(a, uint32(l4)))
	if bm == 0 {
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = bn | 2080
	return
u:
	if l3 <= 0 {
		goto e
	}
	P = l3 & 7
	if P == 0 {
		goto w
	}
	v = l2
	w = u
	Q = P
x:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(bd)
	x = 1
	R = v + x
	S = w + x
	T = Q - x
	if T != 0 {
		v = R
		w = S
		Q = T
		goto x
	}
	U = R
	V = S
	W = l3 & -8
y:
	if uint32(l3) < 8 {
		goto e
	}
	b = U
	c = V
	X = W + 8
z:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(be)
	Y = 1
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(b+Y))))
	*(*uint8)(unsafe.Add(a, uint32(c+Y))) = uint8(bf)
	Z = 2
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(b+Z))))
	*(*uint8)(unsafe.Add(a, uint32(c+Z))) = uint8(bg)
	aa = 3
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(b+aa))))
	*(*uint8)(unsafe.Add(a, uint32(c+aa))) = uint8(bh)
	ab = 4
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(b+ab))))
	*(*uint8)(unsafe.Add(a, uint32(c+ab))) = uint8(bi)
	ac = 5
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(b+ac))))
	*(*uint8)(unsafe.Add(a, uint32(c+ac))) = uint8(bj)
	ad = 6
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(b+ad))))
	*(*uint8)(unsafe.Add(a, uint32(c+ad))) = uint8(bk)
	ae = 7
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(b+ae))))
	*(*uint8)(unsafe.Add(a, uint32(c+ae))) = uint8(bl)
	n = 8
	af = X - n
	if n < af {
		b = b + n
		c = c + n
		X = af
		goto z
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l3
	goto v
w:
	U = l2
	V = u
	W = l3
	goto y
k:
	g = l2
	am = p
	an = ah & -4
A:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if bt != 0 {
		goto B
	}
	ap = am
C:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	if bu != 0 {
		goto D
	}
	ar = ap
E:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(g+2))))
	if bv != 0 {
		goto F
	}
	at = ar
G:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(g+3))))
	if bw != 0 {
		goto H
	}
	q = at
I:
	av = 4
	aw = g + av
	ax = an - av
	if ax != 0 {
		g = aw
		am = q
		an = ax
		goto A
	}
	if aj == 0 {
		aF = q
		goto p
	}
	ay = aw
	az = q
	goto l
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	bs = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(bs)
	return
b:
	br = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = br | 32
	goto f
J:
	if o == 1 {
		goto b
	}
	if 0 < l3 {
		goto K
	}
L:
	if o == 0 {
		goto f
	}
	goto b
h:
	if l < 0 {
		goto J
	}
	p = o
	goto i
K:
	y = l2
	ak = l3 + 1
M:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bq != 0 {
		goto N
	}
	z = 1
	al = ak - z
	if z < al {
		y = y + z
		ak = al
		goto M
	}
	goto L
N:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto b
B:
	ao = 1
	*(*int32)(unsafe.Add(a, uint32(l4))) = ao
	ap = ao
	goto C
D:
	aq = 1
	*(*int32)(unsafe.Add(a, uint32(l4))) = aq
	ar = aq
	goto E
F:
	as = 1
	*(*int32)(unsafe.Add(a, uint32(l4))) = as
	at = as
	goto G
H:
	au = 1
	*(*int32)(unsafe.Add(a, uint32(l4))) = au
	q = au
	goto I
n:
	aC = 1
	*(*int32)(unsafe.Add(a, uint32(l4))) = aC
	B = aC
	goto o
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	bO = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(bO)
	goto a
q:
	if 5 <= uint32(j) {
		goto O
	}
	if j == 0 {
		goto P
	}
	aK = 3
Q:
	*(*int32)(unsafe.Add(a, uint32(l4))) = aK
P:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if h <= 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	aL = l0 + 9
	aM = h & 7
	if aM == 0 {
		goto R
	}
	aN = i
	E = aL
	aO = aM
S:
	F = 1
	G = aN + F
	by = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(by)
	aP = E + F
	aQ = aO - F
	if aQ != 0 {
		aN = G
		E = aP
		aO = aQ
		goto S
	}
	aR = G
	aS = aP
	aT = h & -8
T:
	if uint32(h) < 8 {
		goto a
	}
	aU = aT + 8
	r = 0
U:
	d = aS + r
	e = aR + r
	aV = 1
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(e+aV))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bz)
	aW = 2
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(e+aW))))
	*(*uint8)(unsafe.Add(a, uint32(d+aV))) = uint8(bA)
	aX = 3
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(e+aX))))
	*(*uint8)(unsafe.Add(a, uint32(d+aW))) = uint8(bB)
	aY = 4
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(e+aY))))
	*(*uint8)(unsafe.Add(a, uint32(d+aX))) = uint8(bC)
	aZ = 5
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(e+aZ))))
	*(*uint8)(unsafe.Add(a, uint32(d+aY))) = uint8(bD)
	a0 = 6
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(e+a0))))
	*(*uint8)(unsafe.Add(a, uint32(d+aZ))) = uint8(bE)
	a1 = 7
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(e+a1))))
	*(*uint8)(unsafe.Add(a, uint32(d+a0))) = uint8(bF)
	s = 8
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(e+s))))
	*(*uint8)(unsafe.Add(a, uint32(d+a1))) = uint8(bG)
	a2 = aU - s
	if s < a2 {
		aU = a2
		r = r + s
		goto U
	}
	goto a
O:
	aI = 5
	if j != aI {
		goto V
	}
	aJ = C + aI
W:
	aK = aJ
	goto Q
V:
	aJ = 7
	goto W
R:
	aR = i
	aS = aL
	aT = h
	goto T
r:
	a4 = 1
	goto s
}
func Fn24345(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, aN, aO, aP, Q, aQ, aR, aS, aT, R, b, S, z, T, U, aU int32
	var V, n, W, o, X, Y, aV, Z, aa, aW, h, aX, aY, A, aZ, a0 int32
	var a1, a2, a3, a4, e, a5, a6, a7, a8, f, j, ab, s, ac, ad, a9 int32
	var ae, t, p, ba, af, bb, ag, ah, ai, aj, bc, bd, be, B, bf, q int32
	var r, bg, bh, bi, bj, ak, bk, al, bl, am, bm, an, bn, C, ao, ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, g, bo, D, bp, aB int32
	var i, E, u, bq, br, aC, F, G, aD, H, aE, I, J, v, K, d int32
	var L, bs int32
	var aF, w, aG, aH, N, aI, aJ, aK, bt, O, bu, bv, bw, bx, by, bz int64
	var bA, bB, x, P, k, bC, y, aL, l, aM int64
	c = 0
	aN = m.G0
	m.G0 = aN - 32
	aO = m.G0
	if aO < c {
		goto p
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < aP {
		d = c
		goto a
	}
	Q = 192
	if l3&Q != Q {
		goto q
	}
	switch l3&15 - 10 {
	case 0:
		goto r
	case 1:
		goto s
	default:
	case 3:
		R = -1
		goto t
	}
q:
	R = l3
t:
	b = R
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	S = 192
	z = b & 15
	if base.B2i32(b&S == S)&base.B2i32(uint32(z-3) < 4294967294) == 0 {
		goto u
	}
	switch z - 4 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	default:
		d = c
	case 5:
		goto y
	case 10:
		goto z
	}
a:
	L = d
g:
	bs = m.G0
	m.G0 = bs + 32
	return L
p:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	b = aT
	goto f
r:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+int32(uint32(l3)>>11)&2097148)))
	b = aR
	goto f
h:
	aL = int64(uint64(y) >> 32)
	if aL == 0 {
		d = c
		goto a
	}
	g = base.I32_wrap_i64(aL)
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[96])))
	if uint32(bo) < uint32(g) {
		d = c
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97])))
	bp = base.B2i32(uint32(g) < uint32(D))
	aB = base.I32_wrap_i64(y)
	if bp&base.B2i32(aB&-16384 != 83886080) != 0 {
		d = c
		goto a
	}
	if uint32(aB&16128) < 1280 {
		d = c
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if l != 0 {
		goto A
	}
B:
	d = base.B2i32((y|l)&192 == 0)
	goto a
c:
	if k != 0 {
		y = k
		goto h
	}
	bC = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	L = base.B2i32(bC == 0)
	goto g
u:
	T = b & 255
	if uint32(T) <= 191 {
		goto C
	}
	aF = base.I64_extend_i32_u(b & -256)
	if z != 1 {
		w = aF
		goto i
	}
	w = aF<<32 | 83887360
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	k = w
	goto c
C:
	w = base.I64_extend_i32_u(T<<8) | (base.I64_extend_i32_u(b<<16&-16777216) | base.I64_extend_i32_u(b&-65536)<<32)
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	y = P
	goto h
v:
	aA = -16777216
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = base.I64_extend_i32_u(b<<16&aA | 1280)
	P = base.I64_extend_i32_u(int32(uint32(b)>>8)&65280) | base.I64_extend_i32_u(b&aA)<<32 | 83886080
	goto j
z:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = *(*int64)(unsafe.Add(a, uint32(bn+int32(uint32(b)>>10)&4194296)))
	C = base.I32_wrap_i64(x)
	ao = 255
	ap = (l2-C>>8)*(C&127) + base.I32_wrap_i64(int64(uint64(x)>>40))&ao - 2
	aq = base.I32_div_s(ap, int32(254))
	ar = aq + base.I32_wrap_i64(int64(uint64(x)>>48))&ao
	if C&128 != 0 {
		goto D
	}
	av = ar - 2
	aw = 254
	ax = base.I32_div_s(av, aw)
	ay = ax
	az = (av-ax*aw)<<16 + 131072
E:
	P = base.I64_extend_i32_u(base.I32_wrap_i64(int64(uint64(x)>>32))&-16777216+ay<<24|(az|((ap-aq*254)<<8+512)))<<32 | 83887360
	goto j
y:
	aa = 0
	aW = m.G0
	h = aW - 112
	m.G0 = h
	aX = *(*int32)(unsafe.Add(a, uint32(l4)))
	if aX <= aa {
		goto F
	}
	an = aa
G:
	m.G0 = h + 112
	L = an
	goto g
x:
	Y = int32(uint32(b)>>8) & 31
	if 2 < uint32(Y) {
		d = c
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = aV + int32(uint32(b)>>10)&4194296
	O = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	if Y != 2 {
		k = O
		goto c
	}
	bu = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bu
	k = O
	goto c
w:
	U = int32(uint32(b)>>8) & 31
	if 2 < uint32(U) {
		d = c
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = aU + int32(uint32(b)>>11)&2097148
	n = *(*int32)(unsafe.Add(a, uint32(V)))
	W = n & 255
	if uint32(W) <= 191 {
		goto H
	}
	aG = base.I64_extend_i32_u(n & -256)
	if n&15 == 1 {
		goto I
	}
	aH = aG
J:
	N = aH
K:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	if U != 2 {
		k = N
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(V)+4))
	X = o & 255
	if uint32(X) <= 191 {
		goto L
	}
	aI = base.I64_extend_i32_u(o & -256)
	if o&15 == 1 {
		goto M
	}
	aJ = aI
N:
	aK = aJ
O:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aK
	bt = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	k = bt
	goto c
H:
	N = base.I64_extend_i32_u(W<<8) | (base.I64_extend_i32_u(n<<16&-16777216) | base.I64_extend_i32_u(n&-65536)<<32)
	goto K
I:
	aH = aG<<32 | 83887360
	goto J
L:
	aK = base.I64_extend_i32_u(X<<8) | (base.I64_extend_i32_u(o<<16&-16777216) | base.I64_extend_i32_u(o&-65536)<<32)
	goto O
M:
	aJ = aI<<32 | 83887360
	goto N
F:
	bv = int64(*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))))
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	A = aY + int32(uint32(b)>>12)&1048574
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(A)+2)))
	a1 = Fn24345(m, l0, l1, -1, aZ<<16|a0, l4)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	if a1 != 0 {
		goto P
	}
	Fn24346(m, l0, 511, 4311744768, 0, l4)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = A + 4
	e = Fn26092(m, h+12, h+8, l4)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = a6
	a7 = Fn26094(m, e, l4)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	if a7 == 0 {
		goto k
	}
	f = -1
	j = c
l:
	ab = *(*int32)(unsafe.Add(a, uint32(e)+32))
	s = int32(*(*int16)(unsafe.Add(a, uint32(e)+28)))
	ac = s >> 5
	if s < 0 {
		goto R
	}
	ad = ac
S:
	if ad == 0 {
		q = f
		r = j
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if s&2 != 0 {
		goto T
	}
	ae = a9
U:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	if 384 <= uint32(t) {
		goto V
	}
	p = t
W:
	if p == f {
		goto X
	}
	if j != 0 {
		goto Y
	}
	ag = s
	ah = ac
	ai = ab
Z:
	if ag < 0 {
		goto aa
	}
	aj = ah
ab:
	if aj == 1 {
		goto ac
	}
ad:
	B = p
ae:
	Fn24346(m, l0, B, 4311744768, 0, l4)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	q = B
	r = 0
d:
	bg = Fn26094(m, e, l4)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	if bg != 0 {
		f = q
		j = r
		goto l
	}
	if r == 0 {
		goto k
	}
	ak = q
af:
	bA = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	bB = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	Fn24346(m, l0, ak, bA, bB, l4)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
k:
	al = 0
	bl = *(*int32)(unsafe.Add(a, uint32(l4)))
	if bl <= al {
		goto ag
	}
	am = al
ah:
	Fn26093(m, e)
	a = m.M
	bm = m.ExcPending
	if bm == 0 {
		an = am
		goto G
	}
b:
	return 0
P:
	bw = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	bx = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	Fn24346(m, l0, 511, bw, bx, l4)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	goto Q
ai:
	bi = Fn26094(m, e, l4)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
	if bi != 0 {
		f = p
		j = 1
		goto l
	}
	ak = p
	goto af
R:
	ad = ab
	goto S
T:
	ae = e + 30
	goto U
V:
	if uint32((t-8256)&65535) < 65472 {
		q = f
		r = j
		goto d
	}
	p = t - 7808
	goto W
X:
	if j != 0 {
		B = f
		goto ae
	}
	q = f
	r = 0
	goto d
Y:
	by = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	bz = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	Fn24346(m, l0, f, by, bz, l4)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	af = int32(*(*int16)(unsafe.Add(a, uint32(e)+28)))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ag = af
	ah = af >> 5
	ai = bb
	goto Z
aa:
	aj = ai
	goto ab
ac:
	bc = *(*int32)(unsafe.Add(a, uint32(e)+92))
	bd = Fn24345(m, l0, l1, -1, bc, l4)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	if bd != 0 {
		goto ai
	}
	goto ad
ag:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bv | 6442450944
	am = 1
	goto ah
D:
	as = ar - 4
	at = 251
	au = base.I32_div_s(as, at)
	ay = au
	az = (as-au*at)<<16 + 262144
	goto E
A:
	aM = int64(uint64(l) >> 32)
	if aM == 0 {
		goto aj
	}
	i = base.I32_wrap_i64(aM)
	E = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97])))
	if uint32(E) <= uint32(g) {
		goto ak
	}
	if uint32(E) <= uint32(i) {
		goto m
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[99])))
	bq = base.B2i32(uint32(u) < uint32(g))
	br = base.B2i32(uint32(u) < uint32(i))
	aC = bq & br
	if uint32(u) < uint32(g) {
		I = aC
		goto e
	}
	if uint32(u) < uint32(i) {
		I = aC
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[100])))
	if uint32(F) < uint32(g) {
		goto al
	}
	aE = F
am:
	J = base.B2i32(uint32(i) <= uint32(aE))
n:
	if J == 0 {
		d = c
		goto a
	}
	v = base.I32_wrap_i64(l)
	if uint32(v) < 65536 {
		d = c
		goto a
	}
	if uint32(D) <= uint32(i) {
		K = v
		goto o
	}
	if v&-16384 != 83886080 {
		d = c
		goto a
	}
	K = v
o:
	if uint32(K&16128) < 1280 {
		d = c
		goto a
	}
	goto B
aj:
	if uint32(g) < uint32(D) {
		d = c
		goto a
	}
	if uint64(l) < 65536 {
		d = c
		goto a
	}
	K = base.I32_wrap_i64(l)
	goto o
ak:
	J = base.B2i32(uint32(E) <= uint32(i))
	goto n
e:
	J = I
	goto n
m:
	I = 0
	goto e
al:
	G = l0 + 7240
	aD = F
an:
	if uint32(i) <= uint32(aD) {
		goto m
	}
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if uint32(H) < uint32(g) {
		G = G + 4
		aD = H
		goto an
	}
	aE = H
	goto am
}
func Fn24739(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 int32, l5 int32) int32 {
	a := m.M
	var aj, b, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax int32
	var ay, az, aA, aB, aC, aD, aE, aF, q, aG, aH, z, aI, aJ, j, aK int32
	var aL, A, aM, B, C, D, aN, aO, aP, d, c, E, F, aQ, aR, G int32
	var aS, H, f, aT, r, aU, k, I, J, aV, aW, aX, aY, aZ, a0, a1 int32
	var a2, K, L, a3, a4, N, g, O, s, a5, l, P, Q, a6, a7, a8 int32
	var a9, ba, bb, bc, bd, R, S, be, bf, bg, bh, T, bi, U, V, bj int32
	var bk, bl, bm, bn, h, bo, bp, W, bq, br, bs, bt, bu, bv, X, bw int32
	var bx, i, Y, t, by, n, Z, aa, bz, bA, bB, bC, bD, bE, bF, ab int32
	var bG, bH, bI, bJ, bK, bL, e, bM, bN, bO, bP, o, bQ, u, bR, v int32
	var bS, ac, ad, bT, ae, af, bU, w, bV, ag, ah, bW, x, bX, y, bY int32
	var p, bZ, b0, ai int32
	_, _, _, _, _, _, _, _, _, _, _, _, _ = aE, aN, aX, aZ, a3, a8, ba, be, bj, bl, bC, bM, bO
	aj = m.G0
	b = aj - 16
	m.G0 = b
	if l5 != 0 {
		goto h
	}
i:
	switch l1 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	default:
	case 17:
		goto o
	case 18:
		goto p
	case 19:
		goto q
	}
c:
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+4)))
	if 31 < uint32(bF) {
		goto d
	}
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ab
	bG = *(*int32)(unsafe.Add(a, uint32(l2)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+24))
	m.T0[bH].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, l2, l3, ab, b+8, b+4, b+12)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < bJ {
		goto d
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = bK + bL
	switch l1 {
	case 0, 1, 3, 5:
		goto r
	case 2, 4, 6:
		goto s
	case 7:
		goto t
	case 8:
		goto u
	case 9:
		goto v
	case 10:
		goto w
	case 11:
		goto x
	case 12:
		goto y
	case 13:
		goto z
	case 14:
		goto A
	case 15:
		goto B
	case 16:
		goto C
	default:
	}
b:
	if l5 == 0 {
		goto d
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if b0 != 0 {
		goto D
	}
	ai = 1
E:
	*(*int32)(unsafe.Add(a, uint32(l5))) = ai
d:
	m.G0 = b + 16
	return l4
h:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 0
	goto i
j:
	bn = m.G0
	h = bn - 80
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+76)) = 0
	Fn26494(m, 25704920)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if bp == 0 {
		goto F
	}
G:
	bs = *(*int32)(unsafe.Add(a, _consts[101]))
	Fn27779(m, bs)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(h)+76))
	if 0 < bt {
		goto H
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	X = Fn25324(m, l2)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if X == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = X
	i = h + 12
	Y = 8
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(Y)
	*(*int32)(unsafe.Add(a, uint32(i))) = 24307284
	t = *(*int32)(unsafe.Add(a, uint32(h+Y)))
	if t == 0 {
		goto J
	}
	n = Fn26892(m, t)
	a = m.M
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	if n <= 1023 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = n
	aa = Z | -32
L:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = t
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(aa)
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = n + 1
M:
	bz = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	Fn24774(m, bA, i, l4)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = Fn26647(m, i)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bE
e:
	m.G0 = h + 80
	goto c
q:
	aP = m.G0
	d = aP - 400
	m.G0 = d
	c = d + 80
	E = d + 144
	F = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(F)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24307284
	if E == F {
		goto N
	}
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = E
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(aR)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 128
O:
	G = Fn25324(m, l2)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if G != 0 {
		goto P
	}
Q:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if K < 0 {
		goto R
	}
	L = K >> 5
S:
	if 0 < L {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 23939040
	N = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	g = d + 16
	O = 8
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(O)
	*(*int32)(unsafe.Add(a, uint32(g))) = 24307284
	s = *(*int32)(unsafe.Add(a, uint32(d+O)))
	if s == 0 {
		goto U
	}
	l = Fn26892(m, s)
	a = m.M
	P = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if l <= 1023 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l
	Q = P | -32
W:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = s
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(Q)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l + 1
X:
	a6 = *(*int32)(unsafe.Add(a, uint32(N)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+44))
	a8 = m.T0[a7].(func(*base.Module, int32, int32, int32) int32)(m, N, g, c)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = Fn26647(m, g)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	R = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if R < 0 {
		goto Y
	}
	S = R >> 5
Z:
	if 0 < S {
		goto aa
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+4)))
	if bg&1 != 0 {
		goto ab
	}
ac:
	T = 0
	bi = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	U = int32(*(*int16)(unsafe.Add(a, uint32(l4)+4)))
	if U < T {
		goto ad
	}
	V = U >> 5
ae:
	bj = Fn26644(m, l4, T, V, 23939072, 0, -1)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
f:
	bl = Fn26647(m, c)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	m.G0 = d + 400
	goto d
p:
	q = 0
	aG = Fn12103(m, l2, 23938628, 23919884, q)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		j = q
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)+116))
	if z == 0 {
		j = q
		goto g
	}
	aI = Fn25332(m, z)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	j = aI
g:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+4)))
	if aK&1 != 0 {
		goto af
	}
ag:
	A = 0
	aM = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	B = int32(*(*int16)(unsafe.Add(a, uint32(l4)+4)))
	if B < A {
		goto ah
	}
	C = B >> 5
ai:
	if j != 0 {
		goto aj
	}
	D = 23938984
ak:
	aN = Fn26644(m, l4, A, C, D, 0, -1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto d
o:
	aE = Fn26653(m, l4, l2+4)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto d
n:
	Fn24740(m, l0, l2, 16, 32, l3, l4, l5)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto c
m:
	Fn24740(m, l0, l2, 2, 4, l3, l4, l5)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	Fn26494(m, 25704920)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if au == 0 {
		goto al
	}
am:
	ax = *(*int32)(unsafe.Add(a, _consts[101]))
	Fn27779(m, ax)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < ay {
		goto an
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	Fn24783(m, aA, l2, 4, l3, l4)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	Fn26494(m, 25704920)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if al == 0 {
		goto ao
	}
ap:
	ao = *(*int32)(unsafe.Add(a, _consts[101]))
	Fn27779(m, ao)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < ap {
		goto aq
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	Fn24783(m, ar, l2, 2, l3, l4)
	a = m.M
	as = m.ExcPending
	if as == 0 {
		goto c
	}
a:
	return 0
ao:
	am = Fn24778(m, l0+76, b+12)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = am
	goto ap
aq:
	Fn26629(m, l4)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto c
al:
	av = Fn24778(m, l0+76, b+12)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = av
	goto am
an:
	Fn26629(m, l4)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto c
af:
	aL = 2
	*(*uint16)(unsafe.Add(a, uint32(l4)+4)) = uint16(aL)
	goto ag
ah:
	C = aM
	goto ai
aj:
	D = j
	goto ak
N:
	aQ = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(aQ)
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	f = d + 16
	aT = 8
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(aT)
	*(*int32)(unsafe.Add(a, uint32(f))) = 24307284
	r = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if r == 0 {
		goto ar
	}
	k = Fn26892(m, r)
	a = m.M
	I = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if k <= 1023 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = k
	J = I | -32
at:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = r
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(J)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = k + 1
au:
	aV = *(*int32)(unsafe.Add(a, uint32(H)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+44))
	aX = m.T0[aW].(func(*base.Module, int32, int32, int32) int32)(m, H, f, c)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = Fn26647(m, f)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a1
	goto Q
ar:
	aU = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(aU)
	goto au
as:
	J = I&31 | k<<5
	goto at
R:
	L = a2
	goto S
T:
	a3 = Fn26641(m, l4, c, 0)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto f
U:
	a5 = 2
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(a5)
	goto X
V:
	Q = P&31 | l<<5
	goto W
Y:
	S = bd
	goto Z
aa:
	be = Fn26641(m, l4, c, 0)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto f
ab:
	bh = 2
	*(*uint16)(unsafe.Add(a, uint32(l4)+4)) = uint16(bh)
	goto ac
ad:
	V = bi
	goto ae
F:
	W = 76
	bq = Fn24778(m, l0+W, h+W)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = bq
	goto G
H:
	Fn26629(m, l4)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto e
I:
	Fn26629(m, l4)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto e
J:
	by = 2
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(by)
	goto M
K:
	aa = Z&31 | n<<5
	goto L
C:
	p = 0
	Fn24742(m, e, p, p, p, p, l4, b+12)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto b
B:
	y = 0
	Fn24742(m, e, y, 1, y, y, l4, b+12)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto b
y:
	x = 0
	Fn24742(m, e, 1, x, x, x, l4, b+12)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto b
x:
	ag = 1
	ah = 0
	Fn24742(m, e, ag, ag, ah, ah, l4, b+12)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto b
A:
	w = 0
	Fn24742(m, e, w, w, w, 1, l4, b+12)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto b
z:
	ae = 0
	af = 1
	Fn24742(m, e, ae, af, ae, af, l4, b+12)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto b
w:
	ac = 1
	ad = 0
	Fn24742(m, e, ac, ad, ad, ac, l4, b+12)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto b
v:
	v = 1
	Fn24742(m, e, v, v, 0, v, l4, b+12)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto b
u:
	u = 1
	Fn24742(m, e, u, 0, u, u, l4, b+12)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto b
t:
	o = 1
	Fn24742(m, e, o, o, o, o, l4, b+12)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto b
s:
	bO = Fn24741(m, l0, e, 1, l4, b+12)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto b
r:
	bM = Fn24741(m, l0, e, 0, l4, b+12)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto b
D:
	ai = 2
	goto E
}
func Fn25326(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, aF, c, W, X, F, aG, t, q, aH, n, aI, G, aJ, u, aK int32
	var aL, Y, aM, aN, aO, aP, Z, aQ, aa, aR, aS, ab, aT, aU, aV, aW int32
	var aX, aY, ac, aZ, a0, v, a1, b, a2, e, a3, a4, a5, ad, a6, a7 int32
	var a8, a9, ba, bb, H, I, bc, ae, w, af, J, ag, bd, x, be, K int32
	var y, L, ah, ai, aj, z, bf, ak, bg, al, am, bh, A, an, bi, bj int32
	var B, bk, bl, bm, ao, bn, ap, j, d, bo, aq, bp, bq, br, ar, bs int32
	var bt, bu, bv, as, at, bw, au, bx, f, by, av, aw, bz, N, bA, bB int32
	var bC, bD, bE, bF, O, bG, bH, C, bI, bJ, ax, bK, P, bL, bM, ay int32
	var g, h, bN, o, bO, bP, bQ, bR, Q, bS, bT, bU, k, bV, bW, az int32
	var bX, R, bY, aA, aB, aC, r, S, bZ, aD, T, b0, D, s, b1, p int32
	var b2, U, b3, E, b4, b5, b6, b7, b8, V, b9, ca, cb, aE, cc, i int32
	var cd, ce float64
	_, _, _, _, _ = aK, a4, bi, bQ, b4
	l = 0
	aF = m.G0
	c = aF - 288
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 16
	W = c + 12
	X = 129
	F = c + 284
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if t < l {
		goto s
	}
	q = t >> 5
t:
	aH = *(*int32)(unsafe.Add(a, uint32(F)))
	if aH <= 0 {
		goto u
	}
h:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aL
	Y = *(*int32)(unsafe.Add(a, uint32(c)+284))
	if 0 < Y {
		i = l
		goto c
	}
	if Y == -124 {
		i = l
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, _consts[102]))
	if aM == 2 {
		goto i
	}
	aN = Fn26496(m, 25705692)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN == 0 {
		goto i
	}
	Fn24923(m, 19, 17397)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	Z = Fn26366(m, 16952, 16953, 0, c+284)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[103])) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(c)+284))
	if 0 < aa {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = 17398
	aR = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, uint32(aR)+20)) = 15796
	aS = *(*int32)(unsafe.Add(a, uint32(c)+284))
	ab = aS
w:
	*(*int32)(unsafe.Add(a, _consts[104])) = ab
	Fn26497(m, 25705692)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+284))
	if aU <= 0 {
		goto j
	}
	i = 0
c:
	m.G0 = c + 288
	return i
s:
	q = aG
	goto t
u:
	if t&1 != 0 {
		goto x
	}
	n = *(*int32)(unsafe.Add(a, uint32(W)))
	if n != 0 {
		goto y
	}
x:
	*(*int32)(unsafe.Add(a, uint32(F))) = 1
	goto h
y:
	if q <= 0 {
		u = n
		goto d
	}
	if X < q {
		u = n
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t&2 != 0 {
		goto z
	}
	G = aI
A:
	if G == n {
		u = n
		goto d
	}
	Fn26902(m, n, G, q)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(W)))
	u = aJ
d:
	aK = Fn26906(m, u, X, q, F)
	a = m.M
	goto h
z:
	G = l0 + 6
	goto A
j:
	Fn26494(m, 25705652)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, _consts[103]))
	ac = Fn26376(m, aY, c+16)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[105]))
	Fn27779(m, a0)
	a = m.M
	if ac != 0 {
		i = ac
		goto c
	}
	v = 0
	a1 = m.G0
	b = a1 - 224
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = v
	a2 = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+160)) = uint16(a2)
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 24307284
	e = Fn26805(m, v, 23947992, b+220)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = Fn26792(m, e, 23948015, e, b+220)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	ad = Fn25321(m, l0, b+220)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if ad != 0 {
		goto B
	}
C:
	Fn26629(m, b+156)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
D:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if 0 < bb {
		o = v
		goto e
	}
	H = b + 156
	I = 0
	bc = *(*int32)(unsafe.Add(a, uint32(b)+164))
	ae = int32(*(*int16)(unsafe.Add(a, uint32(b)+160)))
	if ae < I {
		goto E
	}
	w = ae >> 5
F:
	af = 16
	J = b + af
	ag = 129
	bd = m.G0
	x = bd - af
	m.G0 = x
	if J == 0 {
		al = 0
		goto G
	}
	be = *(*int32)(unsafe.Add(a, uint32(H)+8))
	K = int32(*(*int16)(unsafe.Add(a, uint32(H)+4)))
	if K < 0 {
		goto H
	}
	y = K >> 5
I:
	if I < y {
		goto J
	}
	L = y
K:
	ah = y - L
	if w < ah {
		goto L
	}
	ai = ah
M:
	aj = 0
	if aj <= w {
		goto N
	}
	z = aj
O:
	if z <= ag {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 0
	bg = Fn26907(m, J, ag, z, x+12)
	a = m.M
	al = bg
G:
	m.G0 = x + 16
	am = b + 16
	bh = 0
	*(*uint8)(unsafe.Add(a, uint32(al+am))) = uint8(bh)
	A = am
R:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if an != 47 {
		goto S
	}
	bn = 58
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(bn)
T:
	A = A + 1
	goto R
i:
	aV = *(*int32)(unsafe.Add(a, _consts[104]))
	if 0 < aV {
		i = l
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+284))
	if 0 < aW {
		i = l
		goto c
	}
	goto j
a:
	return 0
v:
	*(*int32)(unsafe.Add(a, _consts[103])) = 0
	ab = aa
	goto w
U:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ad
	Fn26639(m, b+156, 1, b+16, -1)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ba
	goto D
B:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if a7 <= 0 {
		goto U
	}
	goto C
e:
	Fn26767(m, e)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)+220))
	bQ = Fn26647(m, b+156)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if bP <= 0 {
		goto V
	}
	Q = 0
	if o == Q {
		k = Q
		goto k
	}
	bS = *(*int32)(unsafe.Add(a, uint32(o)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	m.T0[bT].(func(*base.Module, int32))(m, o)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	k = Q
k:
	m.G0 = b + 224
	if k == 0 {
		i = v
		goto c
	}
	Fn26494(m, 25705652)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, _consts[103]))
	az = Fn26376(m, bW, c+16)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if az != 0 {
		V = az
		goto f
	}
	R = 0
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aA = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if aA < R {
		goto W
	}
	aB = aA >> 5
X:
	aC = 1
	r = aB + aC
	S = Fn25405(m, r<<(uint(aC)%32))
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if S == 0 {
		V = R
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = S
	aD = c + 8
	T = c + 284
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	D = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if D < 0 {
		goto Y
	}
	s = D >> 5
Z:
	b1 = *(*int32)(unsafe.Add(a, uint32(T)))
	if b1 <= 0 {
		goto aa
	}
l:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = b5
	b6 = *(*int32)(unsafe.Add(a, _consts[103]))
	Fn26378(m, b6, S, k, c+284)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+284))
	if 0 < b8 {
		V = R
		goto f
	}
	aE = k
ab:
	cc = *(*int32)(unsafe.Add(a, _consts[105]))
	Fn27779(m, cc)
	a = m.M
	i = aE
	goto c
E:
	w = bc
	goto F
H:
	y = be
	goto I
J:
	L = I
	goto K
L:
	ai = w
	goto M
N:
	z = ai
	goto O
P:
	bf = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if K&2 != 0 {
		goto ac
	}
	ak = bf
ad:
	Fn26399(m, L<<1+ak, J, z)
	a = m.M
	goto Q
ac:
	ak = b + 162
	goto ad
b:
	Fn26767(m, g)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	o = h
	goto e
ae:
	ap = 0
	j = B
af:
	d = Fn26780(m, e, ap, b+220)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	aq = 0
	bp = Fn26782(m, d, aq, aq, b+220)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if d == 0 {
		goto ag
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)+108))
	ar = br
ah:
	if ar != 3 {
		goto ai
	}
	bs = Fn26782(m, d, 1, 0, b+220)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = Fn26782(m, d, 2, 0, b+220)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	as = bs
	at = bu
aj:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if 0 < bw {
		goto m
	}
	au = b + 220
	cd = Fn25327(m, as, au)
	a = m.M
	ce = Fn25327(m, at, au)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if 0 < bx {
		goto m
	}
	f = Fn25405(m, 24)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if f != 0 {
		goto n
	}
	if 0 < av {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 7
	g = d
	h = j
	goto b
S:
	if an != 0 {
		goto T
	}
	bi = Fn26792(m, e, b+16, e, b+220)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	B = 0
	bk = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if B < bk {
		o = B
		goto e
	}
	if e == 0 {
		goto ak
	}
	bl = *(*int32)(unsafe.Add(a, uint32(e)+104))
	bm = *(*int32)(unsafe.Add(a, uint32(e)+108))
	ao = base.B2i32(bl < bm-1)
al:
	if ao != 0 {
		goto ae
	}
	g = 0
	h = B
	goto b
ak:
	ao = 0
	goto al
am:
	g = d
	h = P
	goto b
ag:
	ar = 0
	goto ah
ai:
	as = 23948032
	at = 23948080
	goto aj
o:
	if e == 0 {
		goto an
	}
	bL = *(*int32)(unsafe.Add(a, uint32(e)+104))
	bM = *(*int32)(unsafe.Add(a, uint32(e)+108))
	ay = base.B2i32(bL < bM-1)
ao:
	if ay != 0 {
		ap = d
		j = P
		goto af
	}
	goto am
m:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	P = j
	goto o
n:
	if av <= 0 {
		goto ap
	}
	if f == 0 {
		g = d
		h = j
		goto b
	}
	ax = j
aq:
	Fn24872(m, f)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	g = d
	h = ax
	goto b
ap:
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = ce
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = cd
	*(*int32)(unsafe.Add(a, uint32(f))) = bp
	if j != 0 {
		C = j
		goto p
	}
	aw = Fn25405(m, 24)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if aw != 0 {
		goto ar
	}
	O = 0
	bG = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if O < bG {
		ax = O
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 7
	Fn24872(m, f)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	g = d
	h = O
	goto b
p:
	Fn27005(m, C, f, b+220)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if bJ <= 0 {
		P = C
		goto o
	}
	g = d
	h = C
	goto b
ar:
	N = Fn26999(m, aw, 17399, 0, b+220)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if bB <= 0 {
		C = N
		goto p
	}
	bC = *(*int32)(unsafe.Add(a, uint32(N)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	m.T0[bD].(func(*base.Module, int32))(m, N)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	Fn24872(m, f)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	g = d
	h = 0
	goto b
an:
	ay = 0
	goto ao
V:
	k = o
	goto k
f:
	b9 = *(*int32)(unsafe.Add(a, uint32(k)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	m.T0[ca].(func(*base.Module, int32))(m, k)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	aE = V
	goto ab
W:
	aB = bY
	goto X
Y:
	s = b0
	goto Z
aa:
	if r < 0 {
		goto q
	}
	if D&1 != 0 {
		goto q
	}
	p = *(*int32)(unsafe.Add(a, uint32(aD)))
	if r == 0 {
		goto r
	}
	if p != 0 {
		goto r
	}
q:
	*(*int32)(unsafe.Add(a, uint32(T))) = 1
	goto l
r:
	if s <= 0 {
		E = p
		goto g
	}
	if r < s {
		E = p
		goto g
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if D&2 != 0 {
		goto as
	}
	U = b2
at:
	if U == p {
		E = p
		goto g
	}
	Fn26902(m, p, U, s)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(aD)))
	E = b3
g:
	b4 = Fn26906(m, E, r, s, T)
	a = m.M
	goto l
as:
	U = l0 + 6
	goto at
}
func Fn25564(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var r, a7, b, a8, s, ao, ap, W, a9, H, I, X, J, j, aq, Y int32
	var Z, ba, bb, bc, aa, K, bd, ar, c, ab, be, as, L, bf, bg, bh int32
	var bi, bj, bk, bl, bm, N, bn, bo, bp, bq, br, bs, bt, bu, O, bv int32
	var bw, bx, by, bz, P, bA, bB, bC, bD, t, bE, at, bF, au, av, bG int32
	var aw, ac, f, bH, bI, ax, bJ, bK, bL, bM, bN, Q, ay, az, aA, k int32
	var aB, aC, bO, ad, aD, e, aE, aF, bP, d, bQ, bR, ae, R, bS, aG int32
	var aH, aI, bT, B, bU, af, S, l, T, aJ, aK, aL, aM, aN, bV, C int32
	var bW, bX, aO, aP, D, U, ag, ah, ai, bY, aQ, aR, n, u, g, h int32
	var o, bZ, aS, aj, v, aT, b0, aU, ak, w, aV, aW, aX, b1, aY, E int32
	var x, F, y, G, al, z, aZ, b2, a0, p, am, a1, b3, a2, b4, a3 int32
	var b5, a4, b6, a5, an, V, b7, b8, b9, i, q, ca, cb, cc, a6, A int32
	_, _, _, _, _ = bi, bq, by, bJ, bY
	r = 0
	a7 = m.G0
	b = a7 - 80
	m.G0 = b
	a8 = *(*int32)(unsafe.Add(a, uint32(l5)))
	if r < a8 {
		A = r
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if s != 0 {
		goto n
	}
	ao = l2
o:
	if ao != 0 {
		A = r
		goto e
	}
	if l3 != 0 {
		goto p
	}
	W = 1
q:
	if l1 != 0 {
		goto r
	}
	H = 8882867
s:
	if W <= 0 {
		A = r
		goto e
	}
	I = l0 + 16
	X = 0
	J = l2 & base.B2i32(s != X)
	j = X
	aq = X
	Y = r
t:
	if l3 != 0 {
		goto u
	}
	K = aq
v:
	if K != 0 {
		goto w
	}
	c = 0
x:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 9
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(ab)
	be = *(*int32)(unsafe.Add(a, uint32(l5)))
	if ab < be {
		goto y
	}
	L = b + 72
	*(*int32)(unsafe.Add(a, uint32(L))) = H
	if H == 0 {
		goto z
	}
	bf = Fn27955(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = bf
A:
	bg = *(*int32)(unsafe.Add(a, uint32(L)))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bi = Fn25397(m, b, bg, bh, l5)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if J == 0 {
		goto f
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if bk == 0 {
		goto f
	}
	bl = Fn25400(m, b, 95, l5)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	N = b - -64
	*(*int32)(unsafe.Add(a, uint32(N))) = s
	if s == 0 {
		goto B
	}
	bn = Fn27955(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = bn
C:
	bo = *(*int32)(unsafe.Add(a, uint32(N)))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bq = Fn25397(m, bl, bo, bp, l5)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
f:
	if c == 0 {
		goto g
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bs == 0 {
		goto g
	}
	bt = Fn25400(m, b, 95, l5)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	O = b + 56
	*(*int32)(unsafe.Add(a, uint32(O))) = c
	if c == 0 {
		goto D
	}
	bv = Fn27955(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = bv
E:
	bw = *(*int32)(unsafe.Add(a, uint32(O)))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+60))
	by = Fn25397(m, bt, bw, bx, l5)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
g:
	P = 0
	bA = *(*int32)(unsafe.Add(a, uint32(l5)))
	if P < bA {
		i = P
		q = P
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(b)))
	t = Fn26376(m, bC, bD)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if t == 0 {
		goto F
	}
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = at
	bF = *(*int32)(unsafe.Add(a, uint32(l5)))
	if bF <= at {
		goto G
	}
H:
	Q = 0
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	az = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if J != 0 {
		goto I
	}
	aA = az
J:
	E = Q
	x = Q
	F = ay
	y = ay
	G = az
	al = Q
	z = aA
h:
	if E != 0 {
		goto K
	}
	p = 0
L:
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	if x|am != 0 {
		goto M
	}
N:
	if F|y != 0 {
		goto O
	}
P:
	if z|G != 0 {
		goto Q
	}
R:
	if c|p != 0 {
		goto S
	}
	a5 = 1
T:
	if a5 == 0 {
		goto b
	}
	if al == 0 {
		i = Y
		q = 1
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(l0))) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = y
	an = 1
	V = 0
	if c == V {
		i = an
		q = V
		goto c
	}
	if p == 0 {
		goto i
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if b7 == 0 {
		goto i
	}
	Fn27007(m, I, p, j)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	i = an
	q = V
c:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if ca != 0 {
		goto U
	}
j:
	if q == 0 {
		A = i
		goto e
	}
	a6 = j + 1
	if W != a6 {
		j = a6
		aq = c
		Y = i
		goto t
	}
	A = 0
e:
	m.G0 = b + 80
	return A & 1
n:
	ao = 0
	goto o
p:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ap == 0 {
		A = r
		goto e
	}
	W = ap
	goto q
r:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = a9
	goto s
u:
	Z = 0
	if j < Z {
		aa = Z
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if ba <= j {
		aa = Z
		goto k
	}
	bb = *(*int32)(unsafe.Add(a, uint32(I)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(bb+j<<2)))
	aa = bc
k:
	K = aa
	goto v
w:
	bd = Fn27955(m, K)
	a = m.M
	if 4 <= uint32(bd) {
		goto V
	}
	ar = 0
W:
	c = ar
	goto x
V:
	ar = K
	goto W
y:
	as = 0
	i = as
	q = as
	goto c
z:
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = 0
	goto A
a:
	return 0
B:
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = 0
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = 0
	goto E
F:
	i = Y
	q = 1
	goto c
d:
	bZ = Fn27948(m, u, 8882867)
	a = m.M
	if bZ != 0 {
		goto X
	}
	aS = l0
Y:
	aj = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aj
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g != 0 {
		goto Z
	}
	ak = v
aa:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if J != 0 {
		goto ab
	}
	aV = w
ac:
	if h == 0 {
		E = n
		x = aj
		F = v
		y = ak
		G = w
		al = o
		z = aV
		goto h
	}
	if w != 0 {
		goto ad
	}
	aW = h
ae:
	if J != 0 {
		goto af
	}
	aX = w
ag:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if b1 != 0 {
		goto ah
	}
	aY = aX
ai:
	E = n
	x = aj
	F = v
	y = ak
	G = w
	al = o
	z = aY
	goto h
aj:
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	aB = 95
	aC = Fn27947(m, k, aB)
	a = m.M
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if bO == aB {
		goto ak
	}
	ad = 0
al:
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(aD)
	e = ad + 1
	aE = 95
	aF = Fn27947(m, e, aE)
	a = m.M
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if bP == aE {
		goto am
	}
	d = aD
an:
	if d == 0 {
		goto ao
	}
	bR = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bR)
	ae = d - e
ap:
	R = 0
	if ae != 4 {
		goto aq
	}
	bS = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if base.B2i32(uint32((bS&223-65)&255) < 26) == 0 {
		goto ar
	}
	if d == 0 {
		goto as
	}
	aH = 95
	aI = Fn27947(m, d, aH)
	a = m.M
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if bT == aH {
		goto at
	}
	B = 0
au:
	if B == 0 {
		goto av
	}
	bU = 0
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(bU)
	af = B - d
	S = d
	l = B
	T = e
aw:
	if af&-2 == 2 {
		goto ax
	}
	D = af
	U = S
	ag = T
	ah = R
	ai = l
l:
	bY = base.B2i32(3 < uint32(D))
	if 3 < uint32(D) {
		goto ay
	}
	aQ = U
az:
	if 3 < uint32(D) {
		goto aA
	}
	aR = 0
aB:
	n = aR
	u = k
	g = ag
	h = ah
	o = aQ
	goto d
G:
	au = 95
	av = Fn27947(m, t, au)
	a = m.M
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if bG == au {
		goto aC
	}
	aw = 0
aD:
	if aw == 0 {
		goto aE
	}
	f = Fn25405(m, 56)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if f != 0 {
		goto aF
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < bL {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 7
m:
	Fn27005(m, l4, f, l5)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l5)))
	if bN <= 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	goto H
aC:
	aw = av
	goto aD
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	ac = 0
	n = P
	u = t
	g = ac
	h = ac
	o = ac
	goto d
aF:
	bI = Fn27955(m, t)
	a = m.M
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = ax
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(f))) = f + 9
	*(*uint16)(unsafe.Add(a, uint32(f)+8)) = uint16(ax)
	bJ = Fn25397(m, f, t, bI, l5)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto m
I:
	aA = Q
	goto J
ak:
	ad = aC
	goto al
am:
	d = aF
	goto an
ao:
	bQ = Fn27955(m, e)
	a = m.M
	ae = bQ
	goto ap
ax:
	if l == 0 {
		goto aG
	}
	aM = 95
	aN = Fn27947(m, l, aM)
	a = m.M
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if bV == aM {
		goto aH
	}
	C = 0
aI:
	if C == 0 {
		goto aJ
	}
	bX = 0
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(bX)
	aO = C
	aP = C - l
aK:
	D = aP
	U = l
	ag = T
	ah = S
	ai = aO
	goto l
av:
	aJ = Fn27955(m, d)
	a = m.M
	if aJ&-2 != 2 {
		D = aJ
		U = d
		ag = e
		ah = R
		ai = 0
		goto l
	}
	aK = 0
	n = aK
	u = k
	g = e
	h = d
	o = aK
	goto d
aq:
	af = ae
	S = e
	l = d
	T = 0
	goto aw
ar:
	n = e
	u = k
	g = 0
	h = R
	o = d
	goto d
as:
	aG = 0
	n = aG
	u = k
	g = e
	h = R
	o = aG
	goto d
at:
	B = aI
	goto au
aG:
	aL = 0
	n = aL
	u = k
	g = T
	h = S
	o = aL
	goto d
aH:
	C = aN
	goto aI
aJ:
	bW = Fn27955(m, l)
	a = m.M
	aO = 0
	aP = bW
	goto aK
ay:
	aQ = ai
	goto az
aA:
	aR = U
	goto aB
X:
	aS = b + 72
	goto Y
Z:
	if v != 0 {
		goto aL
	}
	aT = g
aM:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if b0 != 0 {
		goto aN
	}
	aU = v
aO:
	ak = aU
	goto aa
aL:
	aT = v
	goto aM
aN:
	aU = aT
	goto aO
ab:
	aV = 0
	goto ac
ad:
	aW = w
	goto ae
af:
	aX = 0
	goto ag
ah:
	aY = aW
	goto ai
K:
	if c != 0 {
		goto aP
	}
	aZ = E
aQ:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if b2 != 0 {
		goto aR
	}
	a0 = 0
aS:
	p = a0
	goto L
aP:
	aZ = c
	goto aQ
aR:
	a0 = aZ
	goto aS
M:
	a1 = 0
	if base.B2i32(x == a1)^base.B2i32(am == a1) != 0 {
		goto b
	}
	b3 = Fn27948(m, am, x)
	a = m.M
	if b3 != 0 {
		goto b
	}
	goto N
O:
	a2 = 0
	if base.B2i32(y == a2)^base.B2i32(F == a2) != 0 {
		goto b
	}
	b4 = Fn27948(m, F, y)
	a = m.M
	if b4 != 0 {
		goto b
	}
	goto P
Q:
	a3 = 0
	if base.B2i32(G == a3)^base.B2i32(z == a3) != 0 {
		goto b
	}
	b5 = Fn27948(m, G, z)
	a = m.M
	if b5 != 0 {
		goto b
	}
	goto R
S:
	a4 = 0
	if base.B2i32(c == a4)^base.B2i32(p == a4) != 0 {
		goto b
	}
	b6 = Fn27948(m, c, p)
	a = m.M
	a5 = base.B2i32(b6 == 0)
	goto T
i:
	Fn27010(m, I, j)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	i = an
	q = V
	goto c
U:
	cb = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn25407(m, cb)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn26018(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var ac, N, O, ad, a1, ae, af, ag, u, l, ah, n, o, ai, c, p int32
	var a2, aj, a3, a4, a5, v, a6, ak, w, al, am, a7, g, an, ao, a8 int32
	var ap, a9, aq, h, d, q, r, P, x, Q, ar, as, at, R, au, y int32
	var av, aw, S, ax, z, ay, az, A, aA, aB, T, aC, aD, U, B, aE int32
	var V, C, D, E, e, s, aF, aG, b, f, i, F, j, aH, W, aI int32
	var aJ, aK, aL, X, G, aM, aN, Y, aO, H, aP, aQ, I, aR, Z, aa int32
	var aS, aT, ab, ba, aU, bb, bc, bd, J, be, aV, K, aW, aX, bf, k int32
	var aY, aZ, bg, a0, bh, L, t int32
	ac = 0
	switch l4&10 - 1 {
	case 0, 2, 3, 4, 5, 6, 8:
		goto k
	case 1:
		goto l
	case 7:
		goto m
	case 9:
		goto n
	default:
	}
	if l3 < l1 {
		goto o
	}
	N = l0
	O = l2
	ad = l1 + 1
p:
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	*(*uint16)(unsafe.Add(a, uint32(O))) = uint16(a1)
	ae = 2
	af = 1
	ag = ad - af
	if af < ag {
		N = N + ae
		O = O + ae
		ad = ag
		goto p
	}
	return l1
q:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 15
	return l1
o:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 15
	return l1
n:
	C = l0
	D = l1
	E = l3
	e = ac
r:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if s&64512 != 55296 {
		b = s
		f = 1
		goto a
	}
	aF = 1
	if D == aF {
		b = s
		f = aF
		goto a
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(C)+2)))
	if aG&64512 != 56320 {
		b = s
		f = 1
		goto a
	}
	b = s<<10 + aG - 56613888
	f = 2
a:
	i = D - f
	F = C + f<<1
	if b&-4 == 8204 {
		L = E
		t = e
		goto b
	}
	switch b - 8234 {
	case 0, 1, 2, 3, 4, 60, 61, 62, 63:
		L = E
		t = e
		goto b
	default:
	}
	j = E - f
	if j < 0 {
		goto s
	}
	if uint32(b) <= 55295 {
		goto t
	}
	if uint32(b) <= 65535 {
		goto u
	}
	if 1114111 < uint32(b) {
		J = 3796
		goto c
	}
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[106]))))
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&126+bc<<1)+uint32(_consts[107]))))
	J = b&31 + bd<<2
c:
	be = int32(*(*int16)(unsafe.Add(a, uint32(J<<1)+uint32(_consts[107]))))
	aV = be >> 13
	if aV == -4 {
		goto v
	}
	k = b + aV
f:
	if uint32(k) <= 65535 {
		goto w
	}
	aZ = l2 + e<<1
	bg = int32(uint32(k)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(aZ))) = uint16(bg)
	a0 = 2
	bh = k&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(aZ+a0))) = uint16(bh)
	L = j
	t = e + a0
b:
	if 0 < i {
		C = F
		D = i
		E = L
		e = t
		goto r
	}
	return t
k:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	h = l0 + 2
	d = l1
	q = l2
	r = l3
x:
	P = int32(*(*uint16)(unsafe.Add(a, uint32(h-2))))
	if P&65532 == 8204 {
		U = q
		B = r
		goto g
	}
	switch P&65535 - 8234 {
	case 0, 1, 2, 3, 4, 60, 61, 62, 63:
		U = q
		B = r
		goto g
	default:
	}
	x = r - 1
	if r <= 0 {
		goto y
	}
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(P)
	U = q + 2
	B = x
g:
	aE = 1
	if aE < d {
		h = h + 2
		d = d - aE
		q = U
		r = B
		goto x
	}
	V = B
h:
	return l3 - V
l:
	if l3 < l1 {
		goto q
	}
	u = 0
	l = ac
z:
	ah = 1
	n = u + ah
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l0+u<<(uint(ah)%32)))))
	if o&64512 != 55296 {
		c = o
		p = n
		goto d
	}
	if l1 == n {
		c = o
		p = n
		goto d
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(l0+n<<1))))
	if ai&64512 != 56320 {
		c = o
		p = n
		goto d
	}
	c = o<<10 + ai - 56613888
	p = u + 2
d:
	if uint32(c) <= 55295 {
		goto A
	}
	if uint32(c) <= 65535 {
		goto B
	}
	if 1114111 < uint32(c) {
		v = 3796
		goto e
	}
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[106]))))
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&126+a4<<1)+uint32(_consts[107]))))
	v = c&31 + a5<<2
e:
	a6 = int32(*(*int16)(unsafe.Add(a, uint32(v<<1)+uint32(_consts[107]))))
	ak = a6 >> 13
	if ak == -4 {
		goto C
	}
	g = c + ak
i:
	if uint32(g) <= 65535 {
		goto D
	}
	ao = l2 + l<<1
	a8 = int32(uint32(g)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(ao))) = uint16(a8)
	ap = 2
	a9 = g&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(ao+ap))) = uint16(a9)
	aq = l + ap
E:
	if p < l1 {
		u = p
		l = aq
		goto z
	}
	return l1
A:
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[107]))))
	v = c&31 + a2<<2
	goto e
B:
	if uint32(c) < 56320 {
		goto F
	}
	aj = 0
G:
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454+aj)+uint32(_consts[107]))))
	v = c&31 + a3<<2
	goto e
F:
	aj = 640
	goto G
C:
	w = -156
H:
	al = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[108])))
	am = al & 2097151
	if am == c {
		goto I
	}
	if am <= c {
		goto J
	}
K:
	g = c
	goto i
I:
	a7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(al)>>19)&8188)+uint32(_consts[109])))
	g = a7 & 2097151
	goto i
J:
	if w != 0 {
		w = w + 4
		goto H
	}
	goto K
D:
	an = 1
	*(*uint16)(unsafe.Add(a, uint32(l2+l<<(uint(an)%32)))) = uint16(g)
	aq = l + an
	goto E
y:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 15
	if d < 2 {
		goto L
	}
	if d&1 != 0 {
		goto M
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	ar = 65535
	as = 65532
	at = h + 2
	R = x - base.B2i32(uint32((Q-8239)&ar) < 65531)&base.B2i32(uint32((Q-8298)&ar) < uint32(as))&base.B2i32(Q&as != 8204)
	au = d - 1
N:
	if d == 2 {
		V = R
		goto h
	}
	y = at
	av = au + 2
	aw = R
O:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	ax = 8239
	z = 65535
	ay = 65531
	az = 8298
	A = 65532
	aA = 8204
	aB = 2
	T = int32(*(*uint16)(unsafe.Add(a, uint32(y+aB))))
	aC = aw - base.B2i32(uint32((S-ax)&z) < uint32(ay))&base.B2i32(uint32((S-az)&z) < uint32(A))&base.B2i32(S&A != aA) - base.B2i32(uint32((T-ax)&z) < uint32(ay))&base.B2i32(uint32((T-az)&z) < uint32(A))&base.B2i32(T&A != aA)
	aD = av - aB
	if 3 < aD {
		y = y + 4
		av = aD
		aw = aC
		goto O
	}
	V = aC
	goto h
L:
	return l3 - x
M:
	at = h
	R = x
	au = d
	goto N
s:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 15
	if i <= 0 {
		ab = j
		goto j
	}
	aH = 1
	if i&aH != 0 {
		goto P
	}
	aK = F
	aL = i
	X = j
Q:
	if f+aH == D {
		ab = X
		goto j
	}
	G = aK
	aM = aL + 2
	aN = X
R:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	aO = 8239
	H = 65535
	aP = 65531
	aQ = 8298
	I = 65532
	aR = 8204
	Z = 2
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(G+Z))))
	aS = aN - base.B2i32(uint32((Y-aO)&H) < uint32(aP))&base.B2i32(uint32((Y-aQ)&H) < uint32(I))&base.B2i32(Y&I != aR) - base.B2i32(uint32((aa-aO)&H) < uint32(aP))&base.B2i32(uint32((aa-aQ)&H) < uint32(I))&base.B2i32(aa&I != aR)
	aT = aM - Z
	if Z < aT {
		G = G + 4
		aM = aT
		aN = aS
		goto R
	}
	ab = aS
j:
	return l3 - ab
P:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	aI = 65535
	aJ = 65532
	aK = F + 2
	aL = i - 1
	X = j - base.B2i32(uint32((W-8239)&aI) < 65531)&base.B2i32(uint32((W-8298)&aI) < uint32(aJ))&base.B2i32(W&aJ != 8204)
	goto Q
t:
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454)+uint32(_consts[107]))))
	J = b&31 + ba<<2
	goto c
u:
	if uint32(b) < 56320 {
		goto S
	}
	aU = 0
T:
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454+aU)+uint32(_consts[107]))))
	J = b&31 + bb<<2
	goto c
S:
	aU = 640
	goto T
v:
	K = -156
U:
	aW = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[108])))
	aX = aW & 2097151
	if aX == b {
		goto V
	}
	if aX <= b {
		goto W
	}
X:
	k = b
	goto f
V:
	bf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aW)>>19)&8188)+uint32(_consts[109])))
	k = bf & 2097151
	goto f
W:
	if K != 0 {
		K = K + 4
		goto U
	}
	goto X
w:
	aY = 1
	*(*uint16)(unsafe.Add(a, uint32(l2+e<<(uint(aY)%32)))) = uint16(k)
	L = j
	t = e + aY
	goto b
}
func Fn26276(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var af, L, N, n, O, x, ag, bo, h, ah, o, bp, r, y, ai, z int32
	var b, P, e, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av int32
	var aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, A, B int32
	var Q, aK, R, aL, aM, c, d, aN, aO, aP, aQ, S, aR, aS, aT, s int32
	var i, j, t, k, u, C, D, aU, p, T, aV, aW, E, U, F, V int32
	var W, X, v, Y, G, bq, aX, aY, Z, aZ, a0, a1, a2, a3, a4, a5 int32
	var a6, a7, a8, a9, ba, l, H, q, I, w, bb, aa, J, bc, ab, ac int32
	var ad, bd, be, bf, bg, bh, bi, bj, f, g, bk, bl, ae, bm, bn, K int32
	var br, bs int32
	_ = bq
	af = 0
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	N = *(*int32)(unsafe.Add(a, uint32(L)+56))
	if N != 0 {
		goto f
	}
	n = af
g:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ag = (O - x) >> 1
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ah = bo - h
	if ag < ah {
		goto h
	}
	o = ah
i:
	bp = *(*int32)(unsafe.Add(a, uint32(L)+24))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if N == 0 {
		goto d
	}
	if o <= 0 {
		goto d
	}
	F = N
	V = h
	W = n
	X = r
	v = x
	Y = h
j:
	if uint32(O) <= uint32(v) {
		a5 = F
		a6 = V
		a7 = W
		a8 = X
		a9 = v
		ba = Y
		goto k
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	bq = base.B2i32(G&64512 == 56320)
	if G&64512 == 56320 {
		goto l
	}
	aX = F
m:
	if G&64512 == 56320 {
		goto n
	}
	aY = 0
o:
	Z = aX
	aZ = V
	a0 = W
	a1 = X
	a2 = v + aY
	a3 = Y
p:
	if Z&-2048 == 55296 {
		goto q
	}
	a4 = 10
r:
	*(*int32)(unsafe.Add(a, uint32(l1))) = a4
	a5 = Z
	a6 = aZ
	a7 = a0
	a8 = a1
	a9 = a2
	ba = a3
k:
	*(*int32)(unsafe.Add(a, uint32(L)+56)) = a5
	l = a6
	H = a7
	q = a8
	I = a9
	w = ba
e:
	bb = 0
	if q == bb {
		K = bb
		goto a
	}
	aa = l - w
	if aa == 0 {
		goto s
	}
	J = aa & 7
	if J != 0 {
		goto t
	}
	bg = J
	bh = H
	bi = q
	bj = aa
u:
	if 4294967288 < uint32(w-l) {
		K = bg
		goto a
	}
	f = bi
	g = bh
	bk = bj
v:
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f+28))) = g + 7
	*(*int32)(unsafe.Add(a, uint32(f+24))) = g + 6
	*(*int32)(unsafe.Add(a, uint32(f+20))) = g + 5
	bl = 4
	*(*int32)(unsafe.Add(a, uint32(f+16))) = g + bl
	*(*int32)(unsafe.Add(a, uint32(f+12))) = g + 3
	ae = 8
	*(*int32)(unsafe.Add(a, uint32(f+ae))) = g + 2
	*(*int32)(unsafe.Add(a, uint32(f+bl))) = g + 1
	bm = f + 32
	bn = bk - ae
	if bn != 0 {
		f = bm
		g = g + ae
		bk = bn
		goto v
	}
	K = bm
a:
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < br {
		goto b
	}
	if uint32(O) <= uint32(I) {
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(l) < uint32(bs) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = I
	return
f:
	n = -1
	goto g
h:
	o = ag
	goto i
d:
	if bp == 24295484 {
		goto w
	}
	y = 127
x:
	if o < 16 {
		goto y
	}
	ai = int32(uint32(o) >> 4)
	z = ai
	b = x
	P = af
z:
	e = P + h
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aj)
	ak = 2
	al = int32(*(*uint16)(unsafe.Add(a, uint32(b+ak))))
	*(*uint8)(unsafe.Add(a, uint32(e+1))) = uint8(al)
	am = 4
	an = int32(*(*uint16)(unsafe.Add(a, uint32(b+am))))
	*(*uint8)(unsafe.Add(a, uint32(e+ak))) = uint8(an)
	ao = 6
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(b+ao))))
	*(*uint8)(unsafe.Add(a, uint32(e+3))) = uint8(ap)
	aq = 8
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(b+aq))))
	*(*uint8)(unsafe.Add(a, uint32(e+am))) = uint8(ar)
	as = 10
	at = int32(*(*uint16)(unsafe.Add(a, uint32(b+as))))
	*(*uint8)(unsafe.Add(a, uint32(e+5))) = uint8(at)
	au = 12
	av = int32(*(*uint16)(unsafe.Add(a, uint32(b+au))))
	*(*uint8)(unsafe.Add(a, uint32(e+ao))) = uint8(av)
	aw = 14
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(b+aw))))
	*(*uint8)(unsafe.Add(a, uint32(e+7))) = uint8(ax)
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(b+16))))
	*(*uint8)(unsafe.Add(a, uint32(e+aq))) = uint8(ay)
	az = int32(*(*uint16)(unsafe.Add(a, uint32(b+18))))
	*(*uint8)(unsafe.Add(a, uint32(e+9))) = uint8(az)
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(b+20))))
	*(*uint8)(unsafe.Add(a, uint32(e+as))) = uint8(aA)
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(b+22))))
	*(*uint8)(unsafe.Add(a, uint32(e+11))) = uint8(aB)
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(b+24))))
	*(*uint8)(unsafe.Add(a, uint32(e+au))) = uint8(aC)
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(b+26))))
	*(*uint8)(unsafe.Add(a, uint32(e+13))) = uint8(aD)
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(b+28))))
	*(*uint8)(unsafe.Add(a, uint32(e+aw))) = uint8(aE)
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(b+30))))
	*(*uint8)(unsafe.Add(a, uint32(e+15))) = uint8(aF)
	if uint32(y) < uint32((aF|(aE|(aD|(aC|(aB|(aA|(az|(ay|(ax|(av|(at|(ar|(ap|(an|(aj|al)))))))))))))))&65535) {
		aJ = z
		A = e
		B = b
		goto A
	}
	aG = P + 16
	aH = b + 32
	aI = 1
	if aI < z {
		z = z - aI
		b = aH
		P = aG
		goto z
	}
	aJ = 0
	A = aG + h
	B = aH
A:
	Q = ai - aJ
	aK = Q << 4
	R = o - aK
	if r == 0 {
		goto B
	}
	aL = aK + h
	if Q <= 0 {
		s = A
		i = n
		j = r
		t = B
		k = aL
		u = R
		goto c
	}
	aM = Q + 1
	c = n
	d = r
C:
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	*(*int32)(unsafe.Add(a, uint32(d+60))) = c + 15
	*(*int32)(unsafe.Add(a, uint32(d+56))) = c + 14
	*(*int32)(unsafe.Add(a, uint32(d+52))) = c + 13
	aN = 12
	*(*int32)(unsafe.Add(a, uint32(d+48))) = c + aN
	*(*int32)(unsafe.Add(a, uint32(d+44))) = c + 11
	*(*int32)(unsafe.Add(a, uint32(d+40))) = c + 10
	*(*int32)(unsafe.Add(a, uint32(d+36))) = c + 9
	aO = 8
	*(*int32)(unsafe.Add(a, uint32(d+32))) = c + aO
	*(*int32)(unsafe.Add(a, uint32(d+28))) = c + 7
	*(*int32)(unsafe.Add(a, uint32(d+24))) = c + 6
	*(*int32)(unsafe.Add(a, uint32(d+20))) = c + 5
	aP = 16
	aQ = 4
	*(*int32)(unsafe.Add(a, uint32(d+aP))) = c + aQ
	*(*int32)(unsafe.Add(a, uint32(d+aN))) = c + 3
	*(*int32)(unsafe.Add(a, uint32(d+aO))) = c + 2
	S = 1
	*(*int32)(unsafe.Add(a, uint32(d+aQ))) = c + S
	aR = d - -64
	aS = c + aP
	aT = aM - S
	if uint32(S) < uint32(aT) {
		aM = aT
		c = aS
		d = aR
		goto C
	}
	s = A
	i = aS
	j = aR
	t = B
	k = aL
	u = R
c:
	if u <= 0 {
		l = s
		H = i
		q = j
		I = t
		w = k
		goto e
	}
	C = s
	D = t
	aU = u + 1
D:
	p = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	if uint32(p) <= uint32(y) {
		goto E
	}
	E = C
F:
	U = D + 2
	if uint32(p) <= uint32(y) {
		l = E
		H = i
		q = j
		I = U
		w = k
		goto e
	}
	if p&64512 != 55296 {
		Z = p
		aZ = E
		a0 = i
		a1 = j
		a2 = U
		a3 = k
		goto p
	}
	F = p
	V = E
	W = i
	X = j
	v = U
	Y = k
	goto j
w:
	y = 255
	goto x
y:
	s = h
	i = n
	j = r
	t = x
	k = h
	u = o
	goto c
B:
	s = A
	i = n
	j = 0
	t = B
	k = h
	u = R
	goto c
E:
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(p)
	T = 1
	aV = C + T
	aW = aU - T
	if T < aW {
		C = aV
		D = D + 2
		aU = aW
		goto D
	}
	E = aV
	goto F
l:
	aX = G + F<<10 - 56613888
	goto m
n:
	aY = 2
	goto o
q:
	a4 = 12
	goto r
s:
	K = q
	goto a
t:
	bc = J
	ab = H
	ac = q
G:
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab
	ad = ac + 4
	bd = 1
	be = ab + bd
	bf = bc - bd
	if bf != 0 {
		bc = bf
		ab = be
		ac = ad
		goto G
	}
	bg = ad
	bh = be
	bi = ad
	bj = l - w - J
	goto u
}
func Fn26321(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, v, aR, aS, J, K, aT, aU, aV, n, aW, aX, ao, ap, aY, aZ int32
	var c, aq, ar, d, L, w, x, y, z, N, as, at, au, av, aw, a0 int32
	var o, a1, ax, O, a2, A, h, ay, az, aA, P, Q, e, R, B, p int32
	var i, j, a3, S, aB, a4, aC, aD, a5, k, a6, aE, T, C, U, a7 int32
	var a8, a9, b, ba, bb, bc, aF, V, bd, W, be, bf, q, r, s, aG int32
	var aH, aI, X, l, Y, Z, aa, ab, ac, bg, bh, bi, g, bj, bk, bl int32
	var aJ, ad, aK, aL, aM, aN, aO, D, E, F, G, H, aP, t, ae, af int32
	var ag, I, ah, bm, bn, ai, aj, bo, bp, bq, f, ak, br, al, bs, bt int32
	var am, aQ, u int32
	_, _ = bd, br
	an = 0
	if 1114111 < uint32(l1) {
		u = -1
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+23)))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aR <= l1 {
		goto q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if l2 != 0 {
		goto r
	}
	c = ap
s:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	ar = -1
	d = l1
	L = ar
	w = an
	x = an
	y = c
	z = ar
t:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	if 65535 < d {
		goto h
	}
	if N&255 != 0 {
		goto u
	}
	as = 0
v:
	if as != 0 {
		goto h
	}
	at = 64
	if N&255 != 0 {
		goto w
	}
	au = 1024
x:
	A = 0
	h = at
	ay = z
	az = au
	aA = d >> 6
y:
	P = 1
	Q = h - P
	e = d
	R = L
	B = w
	p = x
	i = y
	j = aA
z:
	if uint32(A) <= 32767 {
		goto A
	}
	S = 1
	aB = aq + A&32767<<(uint(P)%32) + j&2147483640<<(uint(S)%32) + j>>3<<(uint(S)%32)
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(aB))))
	aC = j << (uint(S) % 32) & 14
	aD = 2
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(aB+aC+aD))))
	k = a4<<(uint(aC+aD)%32)&196608 | a5
B:
	if k != R {
		goto i
	}
	if e-l1 < h {
		goto i
	}
	D = e + h
	E = R
	F = B
	G = p
	H = i
j:
	aP = j + 1
	if aP < az {
		e = D
		R = E
		B = F
		p = G
		i = H
		j = aP
		goto z
	}
	t = D
	ae = E
	af = F
	ag = G
	I = H
	ah = ay
k:
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t < bm {
		d = t
		L = ae
		w = af
		x = ag
		y = I
		z = ah
		goto t
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ai = bn - 2
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch v {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	default:
		f = -1
	}
c:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	br = base.B2i32(f == ak)
	if f == ak {
		goto F
	}
	al = f
G:
	if l2 == 0 {
		am = al
		goto l
	}
	if f == ak {
		am = al
		goto l
	}
	bs = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, 0, f)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	am = bs
l:
	if am == I {
		goto H
	}
	aQ = t - 1
I:
	u = aQ
b:
	return u
q:
	if l3 == 0 {
		u = 1114111
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	J = aS - 2
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch v {
	case 0:
		goto J
	case 1:
		goto K
	case 2:
		goto L
	default:
		n = -1
	}
d:
	if l2 != 0 {
		goto M
	}
	ao = n
N:
	*(*int32)(unsafe.Add(a, uint32(l3))) = ao
	return 1114111
L:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(K+J))))
	n = aV
	goto d
K:
	aU = *(*int32)(unsafe.Add(a, uint32(K+J<<2)))
	n = aU
	goto d
J:
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(K+J<<1))))
	n = aT
	goto d
M:
	aW = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, 0, n)
	a = m.M
	aX = m.ExcPending
	if aX == 0 {
		ao = aW
		goto N
	}
a:
	return 0
r:
	aY = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, 0, ap)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	c = aY
	goto s
h:
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	if N&255 != 0 {
		goto O
	}
	aw = 2040
P:
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(av+int32(uint32(d)>>13)&524286+aw))))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(av+int32(uint32(d)>>8)&62+a0<<1))))
	if z != o {
		goto m
	}
	if d-l1 < 512 {
		goto m
	}
	t = d + 512
	ae = L
	af = w
	ag = x
	I = y
	ah = z
	goto k
u:
	as = base.B2i32(4096 <= d)
	goto v
w:
	au = at
	goto x
m:
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+30)))
	if a1 == o {
		goto Q
	}
	A = o
	h = 16
	ay = o
	az = 32
	aA = int32(uint32(d)>>4) & 31
	goto y
O:
	aw = 128
	goto P
Q:
	if w&1 != 0 {
		goto R
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if l3 == 0 {
		O = ax
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = c
	O = ax
n:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	t = d&-512 + 512
	ae = a2
	af = 1
	ag = O
	I = c
	ah = o
	goto k
R:
	if c == y {
		O = x
		goto n
	}
	return d - 1
i:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if a6 == k {
		goto S
	}
	C = k + e&Q
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch v {
	case 0:
		goto T
	case 1:
		goto U
	case 2:
		goto V
	default:
		b = -1
	}
e:
	if B&1 != 0 {
		goto W
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bd = base.B2i32(b == V)
	if b == V {
		goto X
	}
	W = b
Y:
	if l2 == 0 {
		q = W
		goto o
	}
	if b == V {
		q = W
		goto o
	}
	be = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, 0, b)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	q = be
o:
	if l3 == 0 {
		r = b
		s = q
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = q
	r = b
	s = q
f:
	aG = 1
	aH = e + aG
	if aH&Q == 0 {
		goto Z
	}
	aI = 1
	X = C + aI
	l = e
	Y = X
	Z = X << 2
	aa = r
	ab = X << (uint(aI) % 32)
aa:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch v {
	case 0:
		goto ab
	case 1:
		goto ac
	case 2:
		goto ad
	default:
		g = -1
	}
g:
	if g != aa {
		goto ae
	}
	ad = aa
af:
	aK = 1
	aL = 2
	if (l+aL)&Q != 0 {
		l = l + aK
		Y = Y + aK
		Z = Z + 4
		aa = ad
		ab = ab + aL
		goto aa
	}
	aM = l + 2
	aN = 1
	aO = ad
ag:
	D = aM
	E = k
	F = aN
	G = aO
	H = s
	goto j
A:
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(aq+A<<(uint(P)%32)+j<<1))))
	k = a3
	goto B
S:
	if B&1 != 0 {
		goto ah
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if l3 == 0 {
		T = aE
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = c
	T = aE
p:
	D = (e + h) & (0 - h)
	E = k
	F = 1
	G = T
	H = c
	goto j
ah:
	if c == i {
		T = p
		goto p
	}
	return e - 1
V:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(C+U))))
	b = a9
	goto e
U:
	a8 = *(*int32)(unsafe.Add(a, uint32(U+C<<2)))
	b = a8
	goto e
T:
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(U+C<<1))))
	b = a7
	goto e
W:
	if p == b {
		goto ai
	}
	if l2 != 0 {
		goto aj
	}
ak:
	return e - 1
ai:
	r = p
	s = i
	goto f
aj:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if ba != b {
		goto al
	}
	aF = c
am:
	if aF == i {
		r = b
		s = i
		goto f
	}
	goto ak
al:
	bb = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, 0, b)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	aF = bb
	goto am
X:
	W = c
	goto Y
Z:
	aM = aH
	aN = aG
	aO = r
	goto ag
ad:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(Y+ac))))
	g = bi
	goto g
ac:
	bh = *(*int32)(unsafe.Add(a, uint32(Z+ac)))
	g = bh
	goto g
ab:
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(ac+ab))))
	g = bg
	goto g
ae:
	if l2 == 0 {
		u = l
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if bj != g {
		goto an
	}
	aJ = c
ao:
	if aJ != s {
		u = l
		goto b
	}
	ad = g
	goto af
an:
	bk = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, 0, g)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	aJ = bk
	goto ao
E:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(ai+aj))))
	f = bq
	goto c
D:
	bp = *(*int32)(unsafe.Add(a, uint32(aj+ai<<2)))
	f = bp
	goto c
C:
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(aj+ai<<1))))
	f = bo
	goto c
F:
	al = c
	goto G
H:
	aQ = 1114111
	goto I
}
func Fn26979(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, ba, h, bb, ah, w, l, x, n, ai, bc, y, aj, ak, al, am int32
	var an, ao, N, O, ap, aq, ar, o, z, p, as, j, bd, P, at, au int32
	var av, aw, Q, ax, ay, az, c, i, be, R, aA, q, aB, S, A, aC int32
	var aD, B, aE, C, bf, T, aF, D, bg, U, aG, E, V, aH, F, bh int32
	var W, aI, aJ, r, aK, aL, bi, k, e, f, s, X, aM, aN, aO, Y int32
	var aP, Z, G, aa, H, aQ, aR, I, aS, aT, bj, aU, aV, aW, aX, aY int32
	var ab, t, J, ac, bk, bl, bm, ad, aZ, bn, ae, a0, af, a1, a2, a3 int32
	var ag, bo, u, K, L, v, a4, a5, g, a6, a7, a8, a9, d int32
	b = 0
	ba = m.G0
	h = ba - 4000
	m.G0 = h
	if l4 == b {
		d = b
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < bb {
		d = b
		goto a
	}
	if l0 == 0 {
		goto c
	}
	if l1 < -1 {
		goto c
	}
	if l3 < 0 {
		goto c
	}
	if l2 != 0 {
		goto f
	}
	if l3 == 0 {
		goto f
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	d = b
a:
	m.G0 = h + 4000
	return d
f:
	if 1001 <= l1 {
		goto j
	}
	switch l1 + 1 {
	case 0:
		goto k
	case 1:
		g = l1
		goto d
	default:
	}
	o = b
	z = h
	p = b
	as = b
l:
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l0+o<<1))))
	if uint32(j) <= 127 {
		goto m
	}
	if j&63488 == 55296 {
		goto n
	}
	au = o
	av = j
o:
	*(*int32)(unsafe.Add(a, uint32(z))) = av
	aw = au
	Q = p
p:
	ax = 1
	ay = as + ax
	az = aw + ax
	if az < l1 {
		o = az
		z = z + 4
		p = Q
		as = ay
		goto l
	}
	c = Q
	i = ay
q:
	if 0 < c {
		goto r
	}
	R = c
s:
	if i <= c {
		g = R
		goto d
	}
	aA = R
	q = 128
	aB = 72
	S = 0
	A = c
t:
	aC = 2147483647
	aD = 0
	if i != 1 {
		goto u
	}
	aH = aD
	F = aC
v:
	bh = *(*int32)(unsafe.Add(a, uint32(h+aH<<2)))
	W = bh & 2147483647
	if uint32(W) < uint32(F) {
		goto w
	}
	aI = F
x:
	if W < q {
		goto y
	}
	aJ = aI
z:
	r = aJ
A:
	aK = r - q
	aL = A + 1
	bi = base.I32_div_s(S+A^2147483647, aL)
	if bi < aK {
		goto B
	}
	k = aA
	e = aL*aK + S
	f = aB
	s = A
	X = 0
C:
	aM = *(*int32)(unsafe.Add(a, uint32(h+X<<2)))
	aN = aM & 2147483647
	if uint32(aN) < uint32(r) {
		goto D
	}
	if aN != r {
		u = k
		K = e
		L = f
		v = s
		goto g
	}
	if f <= 10 {
		goto E
	}
	aO = 36 - f
F:
	if 35 < f {
		goto G
	}
	Y = aO
H:
	if e < Y {
		goto I
	}
	aP = e
	Z = k
	G = 46
	aa = l2 + k<<1
	H = Y
J:
	aQ = aP - H
	aR = 36 - H
	I = base.I32_div_s(aQ, aR)
	if Z < l3 {
		goto K
	}
L:
	aU = 1
	aV = Z + aU
	aW = 26
	aX = G + (0 - f) + aW
	if G < f {
		goto M
	}
	aY = aW
N:
	if aX <= 0 {
		goto O
	}
	ab = aY
P:
	if ab <= I {
		aP = I
		Z = aV
		G = G + 36
		aa = aa + 2
		H = ab
		goto J
	}
	t = I
	J = aV
Q:
	if J < l3 {
		goto R
	}
S:
	if c == s {
		goto T
	}
	bm = base.I32_div_s(e, int32(2))
	ad = bm
U:
	aZ = s + 1
	bn = base.I32_div_s(ad, aZ)
	ae = bn + ad
	if ae < 456 {
		goto V
	}
	a0 = 0
	af = ae
W:
	a1 = a0 + 36
	a2 = base.I32_div_u_s(af, int32(35))
	if 15959 < uint32(af) {
		a0 = a1
		af = a2
		goto W
	}
	a3 = a1
	ag = a2
X:
	bo = base.I32_div_s(ag*36, ag+38)
	u = J + 1
	K = 0
	L = bo + a3
	v = aZ
g:
	a4 = X + 1
	if a4 != i {
		k = u
		e = K
		f = L
		s = v
		X = a4
		goto C
	}
	a5 = 1
	if v < i {
		aA = u
		q = r + a5
		aB = L
		S = K + a5
		A = v
		goto t
	}
	g = u
d:
	if l4 == 0 {
		goto b
	}
	if g < 0 {
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < a6 {
		goto b
	}
	if g < l3 {
		goto Y
	}
	if l3 == g {
		goto Z
	}
	a8 = 15
aa:
	a9 = a8
ab:
	*(*int32)(unsafe.Add(a, uint32(l4))) = a9
b:
	d = g
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 31
	d = b
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 10
	d = 0
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 10
	d = 0
	goto a
k:
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if ah == 0 {
		goto ac
	}
	w = ah
	l = b
	x = h
	n = b
	ai = b
ad:
	if 1000 <= l {
		goto ae
	}
	if uint32(w&65535) <= 127 {
		goto af
	}
	y = w & 65535
	if y&63488 == 55296 {
		goto ag
	}
	am = l
	an = y
ah:
	*(*int32)(unsafe.Add(a, uint32(x))) = an
	ao = am
	N = n
ai:
	O = 1
	ap = ai + O
	aq = ao + O
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(l0+aq<<(uint(O)%32)))))
	if ar != 0 {
		w = ar
		l = aq
		x = x + 4
		n = N
		ai = ap
		goto ad
	}
	c = N
	i = ap
	goto q
ac:
	g = 0
	goto d
ae:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 31
	d = 0
	goto a
af:
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	if n < l3 {
		goto aj
	}
ak:
	ao = l
	N = n + 1
	goto ai
aj:
	bc = base.I32_extend8_s(w)
	*(*uint16)(unsafe.Add(a, uint32(l2+n<<1))) = uint16(bc)
	goto ak
ag:
	if y&56320 != 55296 {
		goto h
	}
	aj = 1
	ak = l + aj
	al = int32(*(*uint16)(unsafe.Add(a, uint32(l0+ak<<(uint(aj)%32)))))
	if al&64512 != 56320 {
		goto h
	}
	am = ak
	an = y<<10 + al - 56613888
	goto ah
m:
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	if p < l3 {
		goto al
	}
am:
	aw = o
	Q = p + 1
	goto p
al:
	bd = base.I32_extend8_s(j)
	*(*uint16)(unsafe.Add(a, uint32(l2+p<<1))) = uint16(bd)
	goto am
n:
	if j&56320 != 55296 {
		goto e
	}
	P = o + 1
	if l1 <= P {
		goto e
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(l0+P<<1))))
	if at&64512 != 56320 {
		goto e
	}
	au = P
	av = j<<10 + at - 56613888
	goto o
r:
	if c < l3 {
		goto an
	}
ao:
	R = c + 1
	goto s
an:
	be = 45
	*(*uint16)(unsafe.Add(a, uint32(l2+c<<1))) = uint16(be)
	goto ao
u:
	B = h
	aE = aD
	C = aC
ap:
	bf = *(*int32)(unsafe.Add(a, uint32(B)))
	T = bf & 2147483647
	if uint32(T) < uint32(C) {
		goto aq
	}
	aF = C
ar:
	if T < q {
		goto as
	}
	D = aF
at:
	bg = *(*int32)(unsafe.Add(a, uint32(B+4)))
	U = bg & 2147483647
	if uint32(U) < uint32(D) {
		goto au
	}
	aG = D
av:
	if U < q {
		goto aw
	}
	E = aG
ax:
	V = aE + 2
	if i&-2 != V {
		B = B + 8
		aE = V
		C = E
		goto ap
	}
	if i&1 == 0 {
		r = E
		goto A
	}
	aH = V
	F = E
	goto v
aq:
	aF = T
	goto ar
as:
	D = C
	goto at
au:
	aG = U
	goto av
aw:
	E = D
	goto ax
w:
	aI = W
	goto x
y:
	aJ = F
	goto z
B:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 5
	d = 0
	goto a
D:
	u = k
	K = e + 1
	L = f
	v = s
	goto g
E:
	aO = 26
	goto F
G:
	Y = 1
	goto H
I:
	t = e
	J = k
	goto Q
K:
	aS = aQ - I*aR + H
	if aS < 26 {
		goto ay
	}
	aT = 22
az:
	bj = base.I32_extend8_s(aT + aS)
	*(*uint16)(unsafe.Add(a, uint32(aa))) = uint16(bj)
	goto L
ay:
	aT = 97
	goto az
M:
	aY = aX
	goto N
O:
	ab = aU
	goto P
R:
	if t <= 25 {
		goto aA
	}
	ac = t + 22
i:
	bk = base.I32_extend8_s(ac)
	*(*uint16)(unsafe.Add(a, uint32(l2+J<<1))) = uint16(bk)
	goto S
aA:
	if aM < 0 {
		ac = t + 65
		goto i
	}
	ac = t + 97
	goto i
T:
	bl = base.I32_div_s(e, int32(700))
	ad = bl
	goto U
V:
	a3 = 0
	ag = ae
	goto X
Y:
	a7 = 0
	*(*uint16)(unsafe.Add(a, uint32(l2+g<<1))) = uint16(a7)
	if a6 == -124 {
		a9 = a7
		goto ab
	}
	goto b
Z:
	a8 = -124
	goto aa
}
func Fn27416(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var N, O, Y, P, Z, t, Q, aa, R, S, ab, ac, ad, ae, af, ag int32
	var T, ah, h, U, ai, V, aj, ak, al int32
	var i, u, b, c, k, d, n, v, r, e, w, x, K, f, o, y int64
	var l, g, j, z, A, B, C, s, D, E, F, am, p, an, q, ao int64
	var G, ap, H, aq, ar, I, aN, W, L, as, at, au, av, aw, ax, ay int64
	var aO, X, az, aA, J, aP, aB, aC, aQ, aD, aE, aF, aR, aG, aH, aI int64
	var aS, aT, aJ, aK, aU, aL, aM, aV, aW int64
	N = 24
	O = 4
	Y = *(*int32)(unsafe.Add(a, uint32(l2+O)))
	i = base.I64_extend_i32_s(Y)
	P = 20
	Z = *(*int32)(unsafe.Add(a, uint32(l1+P)))
	t = 1
	u = base.I64_extend_i32_s(Z << (uint(t) % 32))
	b = int64(*(*int32)(unsafe.Add(a, uint32(l2))))
	c = int64(*(*int32)(unsafe.Add(a, uint32(l1+N))))
	Q = 8
	aa = *(*int32)(unsafe.Add(a, uint32(l2+Q)))
	k = base.I64_extend_i32_s(aa)
	R = 16
	d = int64(*(*int32)(unsafe.Add(a, uint32(l1+R))))
	S = 12
	ab = *(*int32)(unsafe.Add(a, uint32(l2+S)))
	n = base.I64_extend_i32_s(ab)
	ac = *(*int32)(unsafe.Add(a, uint32(l1+S)))
	v = base.I64_extend_i32_s(ac << (uint(t) % 32))
	ad = *(*int32)(unsafe.Add(a, uint32(l2+R)))
	r = base.I64_extend_i32_s(ad)
	e = int64(*(*int32)(unsafe.Add(a, uint32(l1+Q))))
	ae = *(*int32)(unsafe.Add(a, uint32(l2+P)))
	w = base.I64_extend_i32_s(ae)
	af = *(*int32)(unsafe.Add(a, uint32(l1+O)))
	x = base.I64_extend_i32_s(af << (uint(t) % 32))
	ag = *(*int32)(unsafe.Add(a, uint32(l2+N)))
	K = base.I64_extend_i32_s(ag)
	f = int64(*(*int32)(unsafe.Add(a, uint32(l1))))
	T = 28
	ah = *(*int32)(unsafe.Add(a, uint32(l2+T)))
	h = 19
	o = base.I64_extend_i32_s(ah * h)
	U = 36
	ai = *(*int32)(unsafe.Add(a, uint32(l1+U)))
	y = base.I64_extend_i32_s(ai << (uint(t) % 32))
	V = 32
	aj = *(*int32)(unsafe.Add(a, uint32(l2+V)))
	l = base.I64_extend_i32_s(aj * h)
	g = int64(*(*int32)(unsafe.Add(a, uint32(l1+V))))
	ak = *(*int32)(unsafe.Add(a, uint32(l2+U)))
	j = base.I64_extend_i32_s(ak * h)
	al = *(*int32)(unsafe.Add(a, uint32(l1+T)))
	z = base.I64_extend_i32_s(al << (uint(t) % 32))
	A = base.I64_extend_i32_s(Z)
	B = base.I64_extend_i32_s(ac)
	C = base.I64_extend_i32_s(af)
	s = base.I64_extend_i32_s(ag * h)
	D = base.I64_extend_i32_s(ai)
	E = base.I64_extend_i32_s(al)
	F = base.I64_extend_i32_s(ae * h)
	am = i*v + b*d + e*k + n*x + f*r + F*y + g*s + o*z + l*c + j*u
	p = 33554432
	an = am + p
	q = 26
	ao = d*i + b*A + k*B + e*n + r*C + f*w + s*D + g*o + l*E + j*c + an>>(uint(q)%64)
	G = 16777216
	ap = ao + G
	H = 25
	aq = i*u + b*c + k*d + n*v + r*e + w*x + K*f + o*y + l*g + j*z + ap>>(uint(H)%64)
	ar = aq + p
	I = 4227858432
	aN = aq - ar&I
	*(*uint32)(unsafe.Add(a, uint32(l0+N))) = uint32(aN)
	W = base.I64_extend_i32_s(ab * h)
	L = base.I64_extend_i32_s(ad * h)
	as = base.I64_extend_i32_s(aa * h)
	at = base.I64_extend_i32_s(Y*h)*y + b*f + g*as + W*z + c*L + u*F + d*s + o*v + l*e + j*x
	au = at + p
	av = f*i + b*C + as*D + g*W + L*E + c*F + s*A + d*o + l*B + j*e + au>>(uint(q)%64)
	aw = av + G
	ax = i*x + b*e + f*k + W*y + g*L + z*F + c*s + o*u + l*d + j*v + aw>>(uint(H)%64)
	ay = ax + p
	aO = ax - ay&I
	*(*uint32)(unsafe.Add(a, uint32(l0+Q))) = uint32(aO)
	X = base.I64_extend_i32_s(ah)
	az = c*i + b*E + k*A + d*n + r*B + e*w + C*K + f*X + l*D + j*g + ar>>(uint(q)%64)
	aA = az + G
	J = 4261412864
	aP = az - aA&J
	*(*uint32)(unsafe.Add(a, uint32(l0+T))) = uint32(aP)
	aB = e*i + b*B + k*C + f*n + L*D + g*F + s*E + c*o + l*A + j*d + ay>>(uint(q)%64)
	aC = aB + G
	aQ = aB - aC&J
	*(*uint32)(unsafe.Add(a, uint32(l0+S))) = uint32(aQ)
	aD = base.I64_extend_i32_s(aj)
	aE = i*z + b*g + c*k + n*u + d*r + v*w + e*K + X*x + f*aD + j*y + aA>>(uint(H)%64)
	aF = aE + p
	aR = aE - aF&I
	*(*uint32)(unsafe.Add(a, uint32(l0+V))) = uint32(aR)
	aG = -67108864
	aH = am - an&aG + aC>>(uint(H)%64)
	aI = aH + p
	aS = ao - ap&J + int64(uint64(aI)>>(uint(q)%64))
	*(*uint32)(unsafe.Add(a, uint32(l0+P))) = uint32(aS)
	aT = aH - aI&I
	*(*uint32)(unsafe.Add(a, uint32(l0+R))) = uint32(aT)
	aJ = g*i + b*D + k*E + c*n + r*A + d*w + B*K + e*X + aD*C + f*base.I64_extend_i32_s(ak) + aF>>(uint(q)%64)
	aK = aJ + G
	aU = aJ - aK&J
	*(*uint32)(unsafe.Add(a, uint32(l0+U))) = uint32(aU)
	aL = at - au&aG + aK>>(uint(H)%64)*19
	aM = aL + p
	aV = av - aw&J + int64(uint64(aM)>>(uint(q)%64))
	*(*uint32)(unsafe.Add(a, uint32(l0+O))) = uint32(aV)
	aW = aL - aM&I
	*(*uint32)(unsafe.Add(a, uint32(l0))) = uint32(aW)
	return
}
func Fn27662(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aW, b, K, j, aX, L, N, aY, O, aZ, P, Q, R, a0, a1, S int32
	var T, U, a2, V, W, a3, k, X, Y, r, Z, aa, ab, ac, ad, ae int32
	var s, a4, t, af, d, a5, u, g, a6, a7, a8, a9, ba, bb, ag, bc int32
	var ah, ai, v, aj, w, bd, ak, be, al, bf, bg, e, am, an, ao, bh int32
	var bi, bj, x, y, bk, bl, z, ap, bm, aq, A, bn, ar, bo, as, bp int32
	var bq, at, au, av, br, B, h, aw, ax, ay, az, bs, aA, aB, C, bt int32
	var aC, aD, aE, D, bu, bv, aF, bw, l, bx, aG, by, bz, n, aH, bA int32
	var bB, o, i, E, F, bC, bD, bE, c int32
	var bF, G, H, aI, f, bG, bH, I, bI, bJ, aJ, J, aK, bK, aL, aM int64
	var aN, aO, bL, aP, aQ, p, bM, aR, aS, aT, aU, q, aV int64
	aW = m.G0
	b = aW - 160
	m.G0 = b
	if l0 != 0 {
		goto p
	}
q:
	K = 0
	if l4 != 0 {
		goto r
	}
s:
	c = K
a:
	m.G0 = b + 160
	return c
t:
	j = int32(uint32(l2)>>3)&4 | l2
	if l2&8 != 0 {
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	L = aX + base.I32_wrap_i64(l1)<<4
	N = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if N != 0 {
		goto u
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(L)+12)))
	if aZ != 1 {
		goto f
	}
	P = 0
	if l4 != 0 {
		goto v
	}
w:
	c = P
	goto a
p:
	bF = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	if uint64(l1) < uint64(bF) {
		goto t
	}
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(l4))) = 18
	goto s
g:
	a0 = Fn27664(m, l0, l1, R, b+96)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	if a0 < 0 {
		goto x
	}
	T = j & 4
	G = *(*int64)(unsafe.Add(a, uint32(b)+96))
	H = G & 4
	if H == 0 {
		f = -1
		goto h
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+120))
	if 0 <= aI {
		f = aI
		goto h
	}
	U = 0
	if l4 != 0 {
		goto y
	}
z:
	c = U
	goto a
f:
	Q = 0
	R = j | 8
	goto g
u:
	if j&4 == 0 {
		goto A
	}
B:
	O = 0
	if l4 != 0 {
		goto C
	}
D:
	c = O
	goto a
A:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(N)+26)))
	if int32(uint32(aY&16)>>4) != 0 {
		Q = 1
		R = j
		goto g
	}
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(l4))) = 15
	goto D
v:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l4))) = 15
	goto w
b:
	return 0
x:
	S = 0
	if l4 != 0 {
		goto E
	}
F:
	c = S
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(l4))) = 20
	goto F
h:
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+148)))
	V = 0
	W = base.I32_wrap_i64(G)
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+150)))
	k = base.B2i32(l2&32 == V) & (int32(uint32(W)>>7) & base.B2i32(a3 != V))
	bG = *(*int64)(unsafe.Add(a, uint32(b)+120))
	if l3 != 0 {
		r = l3
		goto d
	}
	if k == 0 {
		r = l3
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if X != 0 {
		r = X
		goto d
	}
	Y = 0
	if l4 != 0 {
		goto G
	}
H:
	c = Y
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(l4))) = 18
	goto z
d:
	Z = 18
	bH = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	if uint64(bH) <= uint64(l1) {
		t = Z
		goto i
	}
	aa = base.I32_wrap_i64(l1)
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ac = j & 8
	if ac == 0 {
		goto I
	}
J:
	ae = ab + aa<<4
	s = *(*int32)(unsafe.Add(a, uint32(ae)))
	if s == 0 {
		t = Z
		goto i
	}
	if ac != 0 {
		d = s
		goto e
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+12)))
	if a4&1 == 0 {
		d = s
		goto e
	}
	t = 23
i:
	if l4 != 0 {
		goto K
	}
	af = l0 + 8
L:
	Fn27552(m, af, t, 0)
	a = m.M
	d = 0
e:
	if d == 0 {
		goto M
	}
	I = 0
	a5 = base.B2i32(H == I)
	u = a5 | base.B2i32(uint64(f) < uint64(bG))
	g = b + 72
	a6 = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(a6)
	*(*int64)(unsafe.Add(a, uint32(g))) = I
	*(*int64)(unsafe.Add(a, uint32(g))) = 27
	a7 = 2110
	*(*uint16)(unsafe.Add(a, uint32(g)+18)) = uint16(a7)
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	*(*uint8)(unsafe.Add(a, uint32(g)+9)) = uint8(a8)
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = a9
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(d)+12)))
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(ba)
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	ag = 1
	bc = bb & ag
	*(*uint8)(unsafe.Add(a, uint32(g)+10)) = uint8(bc)
	ah = 0
	ai = int32(uint32(W)>>6) & base.B2i32(a2 != ah)
	v = ai & base.B2i32(T == ah)
	aj = k | v
	if aj&ag != 0 {
		goto N
	}
	ak = 0
	if H == I {
		e = ak
		goto c
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+120))
	if bJ != 0 {
		e = ak
		goto c
	}
O:
	be = m.G0
	al = be - 16
	m.G0 = al
	bf = Fn27605(m, b+72, l4)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	m.G0 = al + 16
	e = bf
c:
	am = 0
	an = Q | base.B2i32(e != am)
	if (k|(u^-1)|v)&1 == am {
		goto P
	}
	if an == 0 {
		goto Q
	}
	as = 0
	if e != 0 {
		goto R
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bq = *(*int32)(unsafe.Add(a, uint32(bp+base.I32_wrap_i64(l1)<<4)+8))
	at = bq
S:
	aM = 0
	au = 0
	av = Fn27660(m, at, aM, f, b+96, 1, b+72, d+20, au, aM, base.B2i32(e != au), l4)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto b
	}
	if av == 0 {
		c = as
		goto a
	}
	B = as
	h = av
j:
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = l0
	aN = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	aO = aN + 1
	bL = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	if uint64(bL) <= uint64(aO) {
		goto T
	}
	aS = aN
	aT = aO
U:
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = aT
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(bt+base.I32_wrap_i64(aS)<<2))) = h
	aC = 0
V:
	if aC < 0 {
		goto k
	}
	if k == 0 {
		goto W
	}
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(b)+150)))
	if 3 <= uint32(aD-257) {
		goto X
	}
	aE = 18393
Y:
	D = aE
Z:
	if D == 0 {
		goto aa
	}
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(b)+150)))
	aF = m.T0[D].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, h, bv, 0, r)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto b
	}
	if aF == 0 {
		goto k
	}
	l = aF
ab:
	if v == 0 {
		goto ac
	}
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(b)+148)))
	aG = Fn27622(m, l0, l, bx)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto b
	}
	if aG != 0 {
		n = aG
		goto l
	}
	Fn27633(m, l)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto b
	}
	c = 0
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(l4))) = 26
	goto H
I:
	ad = *(*int32)(unsafe.Add(a, uint32(ab+aa<<4)+4))
	if ad != 0 {
		d = ad
		goto e
	}
	goto J
K:
	af = l4
	goto L
M:
	c = 0
	goto a
N:
	w = 0
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	if bd&8 == w {
		e = w
		goto c
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+128))
	if bI == 0 {
		goto O
	}
	e = w
	goto c
P:
	if an != 0 {
		goto ad
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = l0
	J = l1
	y = bj
m:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 64
	bk = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+60)) = uint16(bk)
	if f < 0 {
		goto ae
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 76
	aK = 92
af:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	if bl&16 != 0 {
		goto ag
	}
ah:
	z = 0
	ap = Fn27660(m, y, 0, f, b+8, 1, b+72, d+20, x, J, base.B2i32(e != z), l4)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	if ap != 0 {
		B = z
		h = ap
		goto j
	}
	c = z
	goto a
ad:
	aJ = 0
	ao = 0
	if e != 0 {
		x = ao
		J = aJ
		y = e
		goto m
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bi = *(*int32)(unsafe.Add(a, uint32(bh+base.I32_wrap_i64(l1)<<4)+8))
	x = ao
	J = aJ
	y = bi
	goto m
ae:
	aK = 80
	goto af
ag:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aK
	goto ah
Q:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+128))
	if aL < 0 {
		goto ai
	}
	A = 0
	bn = *(*int32)(unsafe.Add(a, uint32(l0)))
	ar = Fn27660(m, bn, 0, aL, b+96, 1, b+72, d+20, l0, l1, A, l4)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto b
	}
	if ar != 0 {
		B = A
		h = ar
		goto j
	}
	c = A
	goto a
ai:
	aq = 0
	if l4 != 0 {
		goto aj
	}
ak:
	c = aq
	goto a
aj:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(l4))) = 18
	goto ak
R:
	at = e
	goto S
T:
	aw = l0 + 88
	ax = l0 + 80
	aP = 4
	ay = l0 + 8
	aQ = *(*int64)(unsafe.Add(a, uint32(ax)))
	p = aQ + 10
	if uint64(aQ) <= uint64(p) {
		goto al
	}
am:
	az = 0
	Fn27552(m, ay, 14, az)
	a = m.M
	C = az
n:
	if C == 0 {
		aC = -1
		goto V
	}
	aR = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	aS = aR
	aT = aR + 1
	goto U
an:
	C = 1
	goto n
ao:
	bs = *(*int32)(unsafe.Add(a, uint32(aw)))
	aA = Fn27980(m, bs, base.I32_wrap_i64(aP*p))
	a = m.M
	if aA == 0 {
		goto ap
	}
	*(*int64)(unsafe.Add(a, uint32(ax))) = p
	*(*int32)(unsafe.Add(a, uint32(aw))) = aA
	goto an
al:
	bM = base.I64_div_u_s(int64(4294967295), aP)
	if uint64(p) <= uint64(bM) {
		goto ao
	}
	goto am
ap:
	aB = 0
	Fn27552(m, ay, 14, aB)
	a = m.M
	C = aB
	goto n
k:
	Fn27633(m, h)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto b
	}
	c = 0
	goto a
W:
	l = h
	goto ab
X:
	if aD != 1 {
		aE = 0
		goto Y
	}
	D = 18391
	goto Z
aa:
	Fn27633(m, h)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto b
	}
	if l4 != 0 {
		goto aq
	}
ar:
	c = B
	goto a
aq:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l4))) = 24
	goto ar
l:
	if base.B2i32(G&32 == 0)|(base.B2i32(T != 0)&ai|u) != 0 {
		goto as
	}
	aH = Fn27623(m, n, 1, l4)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto b
	}
	if aH != 0 {
		o = aH
		goto o
	}
	Fn27633(m, n)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto b
	}
	c = 0
	goto a
ac:
	n = l
	goto l
o:
	if u&aj == 0 {
		goto at
	}
	i = b + 8
	aU = -1
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = aU
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	q = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = q
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = q
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = aU
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = q
	if 0 <= f {
		goto au
	}
av:
	aV = 0
	E = 0
	F = Fn27660(m, o, aV, f, b+8, 1, E, E, E, aV, 1, l4)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto b
	}
	if F != 0 {
		c = F
		goto a
	}
	Fn27633(m, o)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto b
	}
	c = F
	goto a
as:
	o = n
	goto o
at:
	c = o
	goto a
au:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4
	goto av
}
