//go:build !arm64 && !amd64

package p85

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p84"
	"math"
	"unsafe"
)

func Fn584(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, z, bh, bi, bj, bk, ak, bl, bm, al, bn, bo, A, bp, bq, br int32
	var B, bs, L, bt, bu, am, bv, bw, an, bx, by, ao, bz, C, e, bA int32
	var bB, ap, aq, ar, D, as, h, i, bC, E, F, bD, bE, at, au, N int32
	var av, bF, bG, j, aw, ax, O, k, bH, bI, bJ, d, bK, l, bL, ay int32
	var b, P, bM, p, G, az, aA, n, aB, aC, bN, H, I, bO, bP, bQ int32
	var Q, R, aD, aE, S, aF, aG, bR, aH, aI, aJ, q, bS, bT, T, bU int32
	var aK, aL, aM, c, U, aN, J, aO, bV, r, bW, s, bX, bY, aP, bZ int32
	var b0, b1, b2, aQ, b3, b4, aR, V, b5, aS, W, X, aT, b6, Y, aU int32
	var t, aV, aW, b7, b8, b9, ca, cb, cc, Z, aX, cd, aY, ce, aa, aZ int32
	var a0, ab, ac, a1, cf, a2, a3, a4, cg, ch, u, a5, ci, a6, a7, v int32
	var cj, a8, a9, ck, ba, cl, cm, bb, g, cn, w, co, K, bc, o, cp int32
	var cq, ad, ae, cr, x, af, ag, ah, bd, be, bf, ai, bg, aj, cs, ct int32
	var cu, cv, cw, cx, cy, cz, y int32
	var cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL int64
	f = 0
	z = 3
	if l0 == f {
		C = f
		goto g
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bh != 0 {
		C = f
		goto g
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if bi != 0 {
		goto s
	}
t:
	A = 0
	if l0 == A {
		B = A
		goto h
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bp != 0 {
		B = A
		goto h
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if bq != 0 {
		B = A
		goto h
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	B = base.B2i32(br == 0)
h:
	if B != 0 {
		goto u
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(am)+116))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+40)))
	if bw&8 != 0 {
		goto k
	}
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if an < 772 {
		goto k
	}
	if an != 65536 {
		goto b
	}
k:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+952))
	if bx == 0 {
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	ao = *(*int32)(unsafe.Add(a, uint32(by)+736))
	if ao != 0 {
		C = ao
		goto g
	}
b:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+2092))
	C = bz
g:
	e = C
l:
	if e == 0 {
		y = z
		goto e
	}
	bA = *(*int32)(unsafe.Add(a, _consts[0]))
	bB = Fn15808(m, l0+24, bA)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+84))
	if aq == 0 {
		y = z
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(ap)+80))
	if ar == 0 {
		y = z
		goto e
	}
	D = ar
	as = aq
v:
	h = *(*int32)(unsafe.Add(a, uint32(D)))
	i = 0
	bC = Fn27944(m, e, h)
	a = m.M
	if bC == i {
		goto w
	}
	E = Fn27946(m, h, 42)
	a = m.M
	if E == 0 {
		j = i
		goto c
	}
	F = E - h
	bD = Fn27941(m, h, 46, F)
	a = m.M
	if bD != 0 {
		j = i
		goto c
	}
	if h != E {
		goto x
	}
y:
	at = E + 1
	au = Fn27955(m, at)
	a = m.M
	N = Fn27955(m, e)
	a = m.M
	av = au + F
	if uint32(N) < uint32(av) {
		j = i
		goto c
	}
	bF = Fn27944(m, at, e+N-au)
	a = m.M
	if bF != 0 {
		j = i
		goto c
	}
	bG = Fn27941(m, e+F, 46, N-av)
	a = m.M
	j = base.B2i32(bG == 0)
c:
	aw = j
z:
	if aw == 0 {
		goto A
	}
	O = *(*int32)(unsafe.Add(a, uint32(D+4)))
	k = 0
	if l0 == k {
		goto f
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bH != 0 {
		goto f
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if bI == O {
		goto f
	}
	if O == 0 {
		goto B
	}
	d = O
C:
	bK = *(*int32)(unsafe.Add(a, uint32(d)+216))
	l = Fn13399(m, bK)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if l == 0 {
		o = k
		goto d
	}
	ay = 68
	b = l + ay
	P = 1
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	p = bM + ay
	G = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if G == 0 {
		ab = P
		goto m
	}
	az = G & 3
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 4 <= uint32(G) {
		goto D
	}
	aD = f
	aE = f
E:
	S = aE*36 + aA + 12
	aF = az
	aG = aD
F:
	bR = *(*int32)(unsafe.Add(a, uint32(S)))
	aH = 1
	aI = int32(uint32(bR)>>2)&aH + aG
	aJ = aF - aH
	if aJ != 0 {
		S = S + 36
		aF = aJ
		aG = aI
		goto F
	}
	q = aI
G:
	if q == 0 {
		ab = P
		goto m
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)))
	bT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	T = Fn15840(m, bS, (bT+q)*36, 8974993, 409)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if T == 0 {
		ac = 0
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	aK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if aL != 0 {
		goto H
	}
	aZ = P
	a0 = aK + q
I:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a0
	ab = aZ
m:
	ac = ab
n:
	if ac == 0 {
		o = k
		goto d
	}
	a1 = 0
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	a2 = cf + 68
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	if a3 == a1 {
		goto o
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if a4 == 0 {
		goto o
	}
	cg = *(*int32)(unsafe.Add(a, uint32(a2)))
	ch = *(*int32)(unsafe.Add(a, uint32(b)))
	u = cg
	a5 = a1
J:
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	a6 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	a7 = a4
	v = ch
K:
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if cj == ci {
		goto L
	}
M:
	a9 = a7 - 1
	if a9 != 0 {
		a7 = a9
		v = v + 36
		goto K
	}
N:
	ba = a5 + 1
	if ba != a3 {
		u = u + 36
		a5 = ba
		goto J
	}
o:
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+1860))
	if 32 < uint32(cl) {
		o = k
		goto d
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+744))
	if cm == 0 {
		goto O
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if uint32(bb) < 9 {
		o = k
		goto d
	}
	g = Fn15744(m, bb, 4, 8987124, 5757)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if g == 0 {
		o = k
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+744))
	cE = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(g))) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(w)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = cH
	co = *(*int32)(unsafe.Add(a, uint32(w)+32))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = co
	K = g
P:
	bc = *(*int32)(unsafe.Add(a, uint32(d)+112))
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = bc + 1
	if 0 < bc {
		goto Q
	}
	o = K
d:
	Fn15841(m, o, 8987124, 5791)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	Fn13400(m, l)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
f:
	y = 0
e:
	return y
s:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if bj == 0 {
		goto t
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+952))
	if bk == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(ak)+116))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+40)))
	if bm&8 != 0 {
		goto p
	}
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if al < 772 {
		goto p
	}
	if al != 65536 {
		goto b
	}
p:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+736))
	e = bo
	goto l
u:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+2092))
	if bs != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	if L == 0 {
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(L)))
	if bt == 772 {
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(L)+736))
	e = bu
	goto l
w:
	aw = 1
	goto z
x:
	bE = Fn27956(m, e, h, F)
	a = m.M
	if bE != 0 {
		j = i
		goto c
	}
	goto y
A:
	ax = as - 1
	if ax != 0 {
		D = D + 8
		as = ax
		goto v
	}
	y = z
	goto e
B:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+2596))
	d = bJ
	goto C
Q:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ad == 0 {
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+1860))
	cr = *(*int32)(unsafe.Add(a, uint32(ad)+240))
	if ae != cr {
		goto i
	}
	x = l0 + 1864
	af = 0
	if ae == af {
		aj = af
		goto q
	}
	ag = x
	ah = ad + 244
	bd = ae
R:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if be == bf {
		goto S
	}
	aj = be - bf
q:
	if aj != 0 {
		goto i
	}
	cs = *(*int32)(unsafe.Add(a, uint32(d)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+1860)) = cs
	cI = *(*int64)(unsafe.Add(a, uint32(d)+244))
	*(*int64)(unsafe.Add(a, uint32(x))) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(d)+252))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(d)+260))
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(d)+268))
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = cL
i:
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	Fn13400(m, ct)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1784)) = l
	cv = *(*int32)(unsafe.Add(a, uint32(l)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = cv
	if K != 0 {
		goto T
	}
U:
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn13463(m, cy)
	a = m.M
	cz = m.ExcPending
	if cz == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
		goto f
	}
a:
	return 0
D:
	n = aA + 120
	aB = f
	aC = f
V:
	bN = *(*int32)(unsafe.Add(a, uint32(n-108)))
	H = 2
	I = 1
	bO = *(*int32)(unsafe.Add(a, uint32(n-72)))
	bP = *(*int32)(unsafe.Add(a, uint32(n-36)))
	bQ = *(*int32)(unsafe.Add(a, uint32(n)))
	Q = int32(uint32(bN)>>(uint(H)%32))&I + aB + int32(uint32(bO)>>(uint(H)%32))&I + int32(uint32(bP)>>(uint(H)%32))&I + int32(uint32(bQ)>>(uint(H)%32))&I
	R = aC + 4
	if G&-4 != R {
		n = n + 144
		aB = Q
		aC = R
		goto V
	}
	if az == 0 {
		q = Q
		goto G
	}
	aD = Q
	aE = R
	goto E
H:
	aM = 0
	c = T + aK*36
	U = 32
	aN = aL
	J = aM
	aO = aM
W:
	bV = *(*int32)(unsafe.Add(a, uint32(p)))
	r = bV + U
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(r-20))))
	if bW&4 != 0 {
		goto X
	}
	aS = c
	W = aN
	X = J
Y:
	aT = aO + 1
	if uint32(aT) < uint32(W) {
		c = aS
		U = U + 36
		aN = W
		J = X
		aO = aT
		goto W
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Y = b6 + q
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	if X == 0 {
		ac = 1
		goto n
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)))
	if Y != 0 {
		goto Z
	}
	aY = aU
aa:
	Fn15841(m, aY, 8974993, 453)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	aZ = aa
	a0 = aa
	goto I
X:
	s = r - 32
	bX = *(*int32)(unsafe.Add(a, uint32(s)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bX
	cA = *(*int64)(unsafe.Add(a, uint32(s)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(c))) = cD
	bY = *(*int32)(unsafe.Add(a, uint32(r-16)))
	if bY != 9326 {
		V = J
		goto r
	}
	if J != 0 {
		goto ab
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(r-8)))
	b0 = Fn15855(m, bZ, 12, 8974993, 358)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b0
	b2 = *(*int32)(unsafe.Add(a, uint32(r)))
	aQ = Fn15855(m, b2, 8, 8974993, 360)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aQ
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aR = 0
	V = base.B2i32(b4 == aR) | base.B2i32(aQ == aR)
r:
	b5 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aS = c + 36
	W = b5
	X = V
	goto Y
ab:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aP
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aP
	V = 1
	goto r
Z:
	t = aU + 32
	aV = Y
	aW = 0
ac:
	b7 = *(*int32)(unsafe.Add(a, uint32(t-16)))
	if b7 == 9326 {
		goto ad
	}
	Z = aV
ae:
	aX = aW + 1
	if uint32(aX) < uint32(Z) {
		t = t + 36
		aV = Z
		aW = aX
		goto ac
	}
	cd = *(*int32)(unsafe.Add(a, uint32(b)))
	aY = cd
	goto aa
ad:
	b8 = *(*int32)(unsafe.Add(a, uint32(t-8)))
	Fn15841(m, b8, 8974993, 450)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(t)))
	Fn15841(m, ca, 8974993, 451)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Z = cc
	goto ae
af:
	ck = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(v+12))) = ck
	goto N
j:
	goto af
L:
	if a6 == 2 {
		goto j
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if a6 == a8 {
		goto j
	}
	if a8 == 2 {
		goto j
	}
	goto M
O:
	K = 0
	goto P
S:
	ai = 1
	bg = bd - ai
	if bg != 0 {
		ag = ag + ai
		ah = ah + ai
		bd = bg
		goto R
	}
	aj = af
	goto q
T:
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+744))
	Fn15841(m, cw, 8987124, 5782)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+744)) = K
	goto U
}
func Fn667(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, E, F, au, o, av, aw, G, H, ax, b, p, I, J, K, ay int32
	var L, N, O, P, Q, R, S, az, aA, q, i, T, U, r, V, W int32
	var aB, s, t, e, j, g, d, X, Y, Z, f, aa, ab, ac, ad, u int32
	var ae, v, af, ag, w, ah, x, ai, aj, y, ak, al, am, z, an, ao int32
	var ap, A, aq, ar, as, k, aC, aD, h, aE, c, B, l, aF, aG, C int32
	var n, at, aH, aI int32
	D = 0
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(E-3) <= 4294967293 {
		goto m
	}
	o = l0 + 48
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if av == 6 {
		goto n
	}
	G = 1
	H = Fn9542(m, o, G)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if H != 0 {
		b = H
		goto d
	}
	L = o
	N = G
	O = 4
o:
	P = 9
	Q = L
	R = N
	S = O
p:
	Fn9525(m, P, R, 0, S, Q)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	aI = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aI
	return
c:
	X = g - e
	Y = X & 3
	Z = 0
	if uint32(e-g) <= 4294967292 {
		goto q
	}
	al = e
	am = Z
r:
	z = al
	an = am
	ao = Y
s:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	switch ap {
	case 0:
		goto t
	default:
	case 33, 35, 36, 40, 41, 42, 43, 45, 46, 58, 60, 61, 62, 63, 91, 92, 93, 94, 123, 124, 125:
		A = 1
		goto e
	}
	A = base.B2i32(d == base.I32_extend8_s(ap))
e:
	aq = 1
	ar = an + A
	as = ao - aq
	if as != 0 {
		z = z + aq
		an = ar
		ao = as
		goto s
	}
	k = ar
u:
	if k == 0 {
		goto v
	}
	h = Fn9488(m, 1, j, k&-8+24)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = k + j
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	c = h + 16
	B = e
w:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	switch l {
	case 0:
		goto x
	default:
	case 33, 35, 36, 40, 41, 42, 43, 45, 46, 58, 60, 61, 62, 63, 91, 92, 93, 94, 123, 124, 125:
		goto y
	}
	if base.I32_extend8_s(l) == d {
		goto z
	}
	C = c
A:
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(l)
	n = C + 1
f:
	at = B + 1
	if at != g {
		c = n
		B = at
		goto w
	}
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(aH)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	return
g:
	e = s
	j = t
	g = s + t
	d = 0
	goto c
B:
	r = b + 16
	V = r + i
	W = 0
	if q == W {
		e = r
		j = i
		g = V
		d = W
		goto c
	}
	aB = int32(*(*int8)(unsafe.Add(a, uint32(q)+16)))
	e = r
	j = i
	g = V
	d = aB
	goto c
C:
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if U == 0 {
		goto b
	}
	s = b + 16
	t = U
	goto g
D:
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if T == 0 {
		goto b
	}
	s = b + 16
	t = T
	goto g
h:
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if i != 0 {
		goto B
	}
	goto b
E:
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	q = aA
	goto h
m:
	F = 1
	Fn9524(m, F, 2)
	a = m.M
	au = m.ExcPending
	if au == 0 {
		P = F
		Q = D
		R = D
		S = 0
		goto p
	}
a:
	return
d:
	if E == 1 {
		goto C
	}
	p = l0 - -64
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if I == 6 {
		goto E
	}
	if I == 1 {
		goto D
	}
	J = 2
	K = Fn9542(m, p, J)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if K != 0 {
		q = K
		goto h
	}
	L = p
	N = J
	O = 5
	goto o
n:
	aw = *(*int32)(unsafe.Add(a, uint32(o)))
	b = aw
	goto d
q:
	f = e
	aa = Z
	ab = X & -4
F:
	ac = 1
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch ad {
	case 0:
		goto G
	default:
	case 33, 35, 36, 40, 41, 42, 43, 45, 46, 58, 60, 61, 62, 63, 91, 92, 93, 94, 123, 124, 125:
		u = ac
		goto i
	}
	u = base.B2i32(d == base.I32_extend8_s(ad))
i:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	switch ae {
	case 0:
		goto H
	default:
	case 33, 35, 36, 40, 41, 42, 43, 45, 46, 58, 60, 61, 62, 63, 91, 92, 93, 94, 123, 124, 125:
		v = ac
		goto j
	}
	v = base.B2i32(d == base.I32_extend8_s(ae))
j:
	af = 1
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	switch ag {
	case 0:
		goto I
	default:
	case 33, 35, 36, 40, 41, 42, 43, 45, 46, 58, 60, 61, 62, 63, 91, 92, 93, 94, 123, 124, 125:
		w = af
		goto k
	}
	w = base.B2i32(d == base.I32_extend8_s(ag))
k:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	switch ah {
	case 0:
		goto J
	default:
	case 33, 35, 36, 40, 41, 42, 43, 45, 46, 58, 60, 61, 62, 63, 91, 92, 93, 94, 123, 124, 125:
		x = af
		goto l
	}
	x = base.B2i32(d == base.I32_extend8_s(ah))
l:
	ai = 4
	aj = f + ai
	y = x + (w + (aa + u + v))
	ak = ab - ai
	if ak != 0 {
		f = aj
		aa = y
		ab = ak
		goto F
	}
	if Y == 0 {
		k = y
		goto u
	}
	al = aj
	am = y
	goto r
G:
	u = 3
	goto i
H:
	v = 3
	goto j
I:
	w = 3
	goto k
J:
	x = 3
	goto l
t:
	A = 3
	goto e
v:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aC&64 == 0 {
		aD = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, uint32(b))) = aD + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	return
x:
	*(*int32)(unsafe.Add(a, uint32(c))) = 808464476
	n = c + 4
	goto f
y:
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(l)
	aF = 92
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(aF)
	n = c + 2
	goto f
z:
	aG = 92
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(aG)
	C = c + 1
	goto A
}
func Fn1325(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, a8, O, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl int32
	var bm, D, bn, P, E, l, Q, ak, bo, bp, al, bq, n, am, j, br int32
	var bs, bt, an, bu, bv, bw, bx, by, bz, bA, bB, o, bC, bD, bE, bF int32
	var bG, bH, bI, bJ, bK, bL, bM, bN, bO, ao, bP, bQ, bR, bS, bT, bU int32
	var bV, bW, R, bX, bY, bZ, b0, ap, b1, b2, b3, b4, b5, b6, b7, b8 int32
	var c, b9, ca, cb, cc, cd, ce, aq, i, cf, cg, ch, ci, cj, ck, cl int32
	var cm, cn, co, S, F, p, T, ar, cp, cq, as, cr, q, at, cs, ct int32
	var cu, cv, cw, cx, cy, cz, cA, U, G, r, V, au, cB, cC, av, cD int32
	var s, aw, ax, ay, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, W int32
	var H, t, X, az, cP, cQ, aA, cR, u, aB, cS, cT, cU, cV, cW, cX int32
	var cY, cZ, c0, aC, aD, c1, aE, c2, c3, c4, c5, c6, c7, c8, c9, da int32
	var db, dc, dd, de, df, dg, dh, di, dj, aF, v, dk, aG, dl, dm, dn int32
	var do, dp, dq, dr, ds, dt, du, dv, dw, dx, aH, dy, dz, dA, dB, aI int32
	var aJ, Y, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP int32
	var dQ, dR, dS, aK, Z, I, w, aa, aL, dT, dU, aM, dV, x, aN, ab int32
	var aO, ac, ad, aP, dW, aQ, J, dX, ae, aR, aS, dY, af, K, dZ, d0 int32
	var d, y, L, aT, d1, d2, d3, d4, aU, d5, d6, d7, d8, aV, aW, d9 int32
	var ea, eb, ec, ag, ed, ee, ef, z, eg, aX, eh, ei, ej, ek, el, em int32
	var aY, en, eo, ep, g, ah, eq, er, es, et, eu, ev, ew, ex, ey, ez int32
	var eA, eB, eC, eD, eE, aZ, A, a0, k, eF, eG, eH, e, B, N, a1 int32
	var eI, eJ, eK, eL, a2, eM, eN, eO, eP, a3, a4, eQ, eR, eS, eT, ai int32
	var eU, eV, eW, C, eX, a5, eY, eZ, e0, e1, e2, e3, a6, e4, e5, e6 int32
	var h, a7, aj, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, b int32
	var fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr int64
	if l1 == 0 {
		goto z
	}
	f = l1
p:
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	switch a8 - 1 {
	case 0:
		goto A
	default:
	case 2, 3:
		goto B
	case 4:
		goto C
	case 6:
		goto D
	case 7:
		goto E
	case 10:
		goto F
	case 13:
		goto G
	}
e:
	A = f
q:
	a0 = *(*int32)(unsafe.Add(a, uint32(A)+24))
	if a0 != 0 {
		f = a0
		goto p
	}
	k = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if l2 == k {
		goto H
	}
	eF = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if eF != 1 {
		A = k
		goto q
	}
	eG = *(*int32)(unsafe.Add(a, _consts[2]))
	eH = Fn1352(m, k, eG)
	a = m.M
	if eH == 0 {
		goto g
	}
	e = *(*int32)(unsafe.Add(a, uint32(k)+8))
	B = Fn27955(m, e)
	a = m.M
	switch B - 2 {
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
	default:
	}
g:
	a7 = 0
P:
	if a7 != 0 {
		A = k
		goto q
	}
	aj = -1
	e7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e9 = m.T0[e8].(func(*base.Module, int32, int32, int32) int32)(m, e7, 9212657, 2)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	if e9 != 0 {
		b = aj
		goto b
	}
	fb = Fn1327(m, l0, k)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	if fb != 0 {
		b = aj
		goto b
	}
	fd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	fe = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ff = m.T0[fe].(func(*base.Module, int32, int32, int32) int32)(m, fd, 9154849, 1)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	if ff == 0 {
		A = k
		goto q
	}
	b = aj
b:
	return b
z:
	return 0
t:
	if aZ == 0 {
		goto e
	}
	return -1
i:
	eA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eB = *(*int32)(unsafe.Add(a, uint32(f)+40))
	eC = *(*int32)(unsafe.Add(a, uint32(l0)))
	eD = m.T0[eC].(func(*base.Module, int32, int32) int32)(m, eA, eB)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	aZ = eD
	goto t
u:
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dR = m.T0[dQ].(func(*base.Module, int32, int32, int32) int32)(m, dP, 9154849, 1)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	if dR != 0 {
		b = c
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Z = *(*int32)(unsafe.Add(a, _consts[2]))
	I = 0
	w = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if w == I {
		x = I
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if Z == aa {
		goto Q
	}
	if aa&1 != 0 {
		goto R
	}
	aL = aa
S:
	if aL != 0 {
		x = I
		goto k
	}
	dT = *(*int32)(unsafe.Add(a, uint32(w)+8))
	dU = Fn12625(m, dT, Z)
	a = m.M
	if dU == 0 {
		x = I
		goto k
	}
	aM = 1
	dV = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if dV != 0 {
		x = aM
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = Z
	x = aM
k:
	aN = x
T:
	if aN == 0 {
		K = aK
		goto v
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aO = 8790727
	if ab == aO {
		goto U
	}
	if ab == 0 {
		goto V
	}
	ac = ab
	ad = aO
W:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if aP != dW {
		goto X
	}
	aQ = 1
	if aP != 0 {
		ac = ac + aQ
		ad = ad + aQ
		goto W
	}
	J = 1
r:
	if J == 0 {
		K = aK
		goto v
	}
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ae = 0
	aR = *(*int32)(unsafe.Add(a, uint32(dX)+60))
	if aR == ae {
		af = ae
		goto w
	}
	aS = Fn11325(m, aR, base.I32_rotl(f, int32(29)))
	a = m.M
	if aS == 0 {
		af = ae
		goto w
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aS)))
	af = dY
w:
	K = af
v:
	dZ = *(*int32)(unsafe.Add(a, _consts[2]))
	d0 = Fn1352(m, f, dZ)
	a = m.M
	if d0 == 0 {
		goto h
	}
	d = *(*int32)(unsafe.Add(a, uint32(f)+8))
	y = Fn27955(m, d)
	a = m.M
	switch y - 2 {
	case 0:
		goto Y
	case 1:
		goto Z
	case 2:
		goto aa
	case 3:
		goto ab
	case 4:
		goto ac
	case 5:
		goto ad
	case 6:
		goto ae
	default:
	}
h:
	ah = 0
af:
	if K != 0 {
		goto ag
	}
	if ah != 0 {
		goto e
	}
	eq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	er = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	es = m.T0[er].(func(*base.Module, int32, int32, int32) int32)(m, eq, 9212657, 2)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	if es != 0 {
		b = c
		goto b
	}
	eu = Fn1327(m, l0, f)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	if eu != 0 {
		b = c
		goto b
	}
	ew = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ex = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ey = m.T0[ex].(func(*base.Module, int32, int32, int32) int32)(m, ew, 9154849, 1)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	if ey == 0 {
		goto e
	}
	b = c
	goto b
C:
	Y = -1
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dE = m.T0[dD].(func(*base.Module, int32, int32, int32) int32)(m, dC, 9272114, 1)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	if dE != 0 {
		b = Y
		goto b
	}
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dH = *(*int32)(unsafe.Add(a, uint32(f)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(l0)))
	dJ = m.T0[dI].(func(*base.Module, int32, int32) int32)(m, dG, dH)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	if dJ != 0 {
		b = Y
		goto b
	}
	dL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dN = m.T0[dM].(func(*base.Module, int32, int32, int32) int32)(m, dL, 9156674, 1)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	if dN != 0 {
		b = Y
		goto b
	}
	goto e
F:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aJ != 0 {
		f = aJ
		goto p
	}
	goto e
A:
	c = -1
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cb = m.T0[ca].(func(*base.Module, int32, int32, int32) int32)(m, b9, 9155420, 1)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if cb != 0 {
		b = c
		goto b
	}
	cd = Fn1327(m, l0, f)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if cd != 0 {
		b = c
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if aq == 0 {
		goto u
	}
	i = aq
ah:
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ch = m.T0[cg].(func(*base.Module, int32, int32, int32) int32)(m, cf, 9298503, 1)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if ch != 0 {
		b = c
		goto b
	}
	cj = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if cj == 0 {
		goto ai
	}
	S = *(*int32)(unsafe.Add(a, _consts[3]))
	F = 0
	p = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if p == F {
		q = F
		goto l
	}
	T = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if S == T {
		goto aj
	}
	if T&1 != 0 {
		goto ak
	}
	ar = T
al:
	if ar != 0 {
		q = F
		goto l
	}
	cp = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cq = Fn12625(m, cp, S)
	a = m.M
	if cq == 0 {
		q = F
		goto l
	}
	as = 1
	cr = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if cr != 0 {
		q = as
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = S
	q = as
l:
	at = q
am:
	if at != 0 {
		goto an
	}
	U = *(*int32)(unsafe.Add(a, _consts[4]))
	G = 0
	r = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if r == G {
		s = G
		goto m
	}
	V = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if U == V {
		goto ao
	}
	if V&1 != 0 {
		goto ap
	}
	au = V
aq:
	if au != 0 {
		s = G
		goto m
	}
	cB = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cC = Fn12625(m, cB, U)
	a = m.M
	if cC == 0 {
		s = G
		goto m
	}
	av = 1
	cD = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if cD != 0 {
		s = av
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = U
	s = av
m:
	aw = s
ar:
	if aw != 0 {
		goto as
	}
	W = *(*int32)(unsafe.Add(a, _consts[5]))
	H = 0
	t = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if t == H {
		u = H
		goto n
	}
	X = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if W == X {
		goto at
	}
	if X&1 != 0 {
		goto au
	}
	az = X
av:
	if az != 0 {
		u = H
		goto n
	}
	cP = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cQ = Fn12625(m, cP, W)
	a = m.M
	if cQ == 0 {
		u = H
		goto n
	}
	aA = 1
	cR = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if cR != 0 {
		u = aA
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = W
	u = aA
n:
	aB = u
aw:
	if aB != 0 {
		goto ax
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	c1 = *(*int32)(unsafe.Add(a, uint32(i)+36))
	aE = *(*int32)(unsafe.Add(a, uint32(c1)+12))
	if aE == 0 {
		goto ay
	}
	c5 = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, aC, aE)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	if c5 != 0 {
		b = c
		goto b
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c9 = m.T0[c8].(func(*base.Module, int32, int32, int32) int32)(m, c7, 9158226, 1)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	if c9 != 0 {
		b = c
		goto b
	}
	db = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(l0)))
	de = m.T0[dd].(func(*base.Module, int32, int32) int32)(m, db, dc)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	if de != 0 {
		b = c
		goto b
	}
j:
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	di = m.T0[dh].(func(*base.Module, int32, int32, int32) int32)(m, dg, 9284093, 2)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	if di != 0 {
		b = c
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if aF != 0 {
		goto az
	}
aA:
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dA = m.T0[dz].(func(*base.Module, int32, int32, int32) int32)(m, dy, 9286291, 1)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	if dA != 0 {
		b = c
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if aI != 0 {
		i = aI
		goto ah
	}
	goto u
E:
	R = -1
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bZ = m.T0[bY].(func(*base.Module, int32, int32, int32) int32)(m, bX, 9225754, 4)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if bZ != 0 {
		b = R
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if ap != 0 {
		goto aB
	}
aC:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b7 = m.T0[b6].(func(*base.Module, int32, int32, int32) int32)(m, b5, 9154651, 3)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if b7 != 0 {
		b = R
		goto b
	}
	goto e
D:
	o = -1
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bE = m.T0[bD].(func(*base.Module, int32, int32, int32) int32)(m, bC, 9137938, 2)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE != 0 {
		b = o
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(l0)))
	bJ = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, bG, bH)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ != 0 {
		b = o
		goto b
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bN = m.T0[bM].(func(*base.Module, int32, int32, int32) int32)(m, bL, 9298503, 1)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if bN != 0 {
		b = o
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if ao != 0 {
		goto aD
	}
aE:
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bV = m.T0[bU].(func(*base.Module, int32, int32, int32) int32)(m, bT, 9154849, 1)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if bV != 0 {
		b = o
		goto b
	}
	goto e
B:
	bm = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if bm == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if D == 0 {
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if bn != 1 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, _consts[2]))
	E = 0
	l = *(*int32)(unsafe.Add(a, uint32(D)+36))
	if l == E {
		n = E
		goto o
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if P == Q {
		goto aF
	}
	if Q&1 != 0 {
		goto aG
	}
	ak = Q
aH:
	if ak != 0 {
		n = E
		goto o
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bp = Fn12625(m, bo, P)
	a = m.M
	if bp == 0 {
		n = E
		goto o
	}
	al = 1
	bq = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if bq != 0 {
		n = al
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = P
	n = al
o:
	am = n
aI:
	if am == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(D)+8))
	br = Fn27955(m, j)
	a = m.M
	switch br - 3 {
	case 0:
		goto aJ
	default:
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
	}
f:
	bz = *(*int32)(unsafe.Add(a, uint32(f)+40))
	bA = Fn1326(m, l0, bz, 0)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	aZ = bA
	goto t
G:
	O = -1
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bb = m.T0[ba].(func(*base.Module, int32, int32, int32) int32)(m, a9, 9294725, 10)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb != 0 {
		b = O
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	be = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(l0)))
	bg = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, bd, be)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg != 0 {
		b = O
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bk = m.T0[bj].(func(*base.Module, int32, int32, int32) int32)(m, bi, 9154849, 1)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk != 0 {
		b = O
		goto b
	}
	goto e
a:
	return 0
aF:
	am = 1
	goto aI
aG:
	ak = 0
	goto aH
aK:
	bx = *(*int32)(unsafe.Add(a, uint32(j)))
	by = int32(*(*uint16)(unsafe.Add(a, uint32(j+4))))
	if bx^1819898995|(by^101) == 0 {
		goto i
	}
	goto f
aO:
	fk = *(*int64)(unsafe.Add(a, uint32(j)))
	fl = int64(*(*uint16)(unsafe.Add(a, uint32(j+8))))
	if fk^8675468274762345584|(fl^116) != 0 {
		goto f
	}
	goto i
aN:
	fi = int64(*(*uint8)(unsafe.Add(a, uint32(j+8))))
	fj = *(*int64)(unsafe.Add(a, uint32(j)))
	if fi|(fj^8315172552308060014) == 0 {
		goto i
	}
	goto f
aM:
	fh = *(*int64)(unsafe.Add(a, uint32(j)))
	if fh == 28258971087630190 {
		goto i
	}
	goto f
aL:
	bt = *(*int32)(unsafe.Add(a, uint32(j)))
	an = j + 3
	bu = *(*int32)(unsafe.Add(a, uint32(an)))
	if bt^1769104243|(bu^7630953) == 0 {
		goto i
	}
	bv = *(*int32)(unsafe.Add(a, uint32(j)))
	bw = *(*int32)(unsafe.Add(a, uint32(an)))
	if bv^1634887273|(bw^6647137) == 0 {
		goto i
	}
	goto f
aJ:
	bs = *(*int32)(unsafe.Add(a, uint32(j)))
	if bs == 7368056 {
		goto i
	}
	goto f
aD:
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	bR = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, bP, ao)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR != 0 {
		b = o
		goto b
	}
	goto aE
aB:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b3 = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, b1, ap)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if b3 != 0 {
		b = R
		goto b
	}
	goto aC
ai:
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(l0)))
	cn = m.T0[cm].(func(*base.Module, int32, int32) int32)(m, ck, cl)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if cn == 0 {
		goto j
	}
	b = c
	goto b
aj:
	at = 1
	goto am
ak:
	ar = 0
	goto al
an:
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cu = m.T0[ct].(func(*base.Module, int32, int32, int32) int32)(m, cs, 9157358, 4)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	if cu != 0 {
		b = c
		goto b
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(l0)))
	cz = m.T0[cy].(func(*base.Module, int32, int32) int32)(m, cw, cx)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if cz == 0 {
		goto j
	}
	b = c
	goto b
ao:
	aw = 1
	goto ar
ap:
	au = 0
	goto aq
as:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cF = Fn27948(m, cE, 8527451)
	a = m.M
	if cF == 0 {
		goto aP
	}
	cI = m.T0[ay].(func(*base.Module, int32, int32, int32) int32)(m, ax, 9157050, 6)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if cI != 0 {
		b = c
		goto b
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(l0)))
	cN = m.T0[cM].(func(*base.Module, int32, int32) int32)(m, cK, cL)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	if cN == 0 {
		goto j
	}
	b = c
	goto b
aP:
	cG = m.T0[ay].(func(*base.Module, int32, int32, int32) int32)(m, ax, 8527451, 5)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if cG == 0 {
		goto j
	}
	b = c
	goto b
at:
	aB = 1
	goto aw
au:
	az = 0
	goto av
ax:
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cU = m.T0[cT].(func(*base.Module, int32, int32, int32) int32)(m, cS, 9157450, 6)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	if cU != 0 {
		b = c
		goto b
	}
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(l0)))
	cZ = m.T0[cY].(func(*base.Module, int32, int32) int32)(m, cW, cX)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	if cZ == 0 {
		goto j
	}
	b = c
	goto b
ay:
	c2 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	c3 = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, aC, c2)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	if c3 == 0 {
		goto j
	}
	b = c
	goto b
az:
	v = aF
aQ:
	dk = *(*int32)(unsafe.Add(a, uint32(v)+4))
	switch dk - 3 {
	case 0:
		goto aR
	default:
	case 2:
		goto aS
	}
s:
	aH = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if aH != 0 {
		v = aH
		goto aQ
	}
	goto aA
aS:
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	do = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dp = m.T0[do].(func(*base.Module, int32, int32, int32) int32)(m, dn, 9272114, 1)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	if dp != 0 {
		b = c
		goto b
	}
	dr = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ds = Fn1326(m, l0, dr, 1)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	if ds != 0 {
		b = c
		goto b
	}
	du = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dw = m.T0[dv].(func(*base.Module, int32, int32, int32) int32)(m, du, 9156674, 1)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	if dw != 0 {
		b = c
		goto b
	}
	goto s
aR:
	aG = *(*int32)(unsafe.Add(a, uint32(v)+40))
	if aG == 0 {
		goto s
	}
	dl = Fn1326(m, l0, aG, 1)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	if dl == 0 {
		goto s
	}
	b = c
	goto b
Q:
	aN = 1
	goto T
R:
	aL = 0
	goto S
U:
	J = 1
	goto r
V:
	J = 0
	goto r
X:
	J = 0
	goto r
c:
	ah = g
	goto af
x:
	g = 1
	goto c
ad:
	fo = *(*int64)(unsafe.Add(a, uint32(d)))
	if fo != 28268948331128674 {
		goto h
	}
	goto x
ae:
	fm = int64(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	fn = *(*int64)(unsafe.Add(a, uint32(d)))
	if fm|(fn^8389765641417220450) != 0 {
		goto h
	}
	goto x
ac:
	aY = 1
	en = *(*int32)(unsafe.Add(a, uint32(d)))
	eo = *(*int32)(unsafe.Add(a, uint32(d+3)))
	if en^1920298867|(eo^6644594) == 0 {
		g = aY
		goto c
	}
	ep = Fn27942(m, d, 8687335, y+1)
	a = m.M
	if ep == 0 {
		g = aY
		goto c
	}
	goto h
ab:
	z = 1
	eg = *(*int32)(unsafe.Add(a, uint32(d)))
	aX = d + 4
	eh = int32(*(*uint16)(unsafe.Add(a, uint32(aX))))
	if eg^1700949349|(eh^100) == 0 {
		g = z
		goto c
	}
	ei = *(*int32)(unsafe.Add(a, uint32(d)))
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(aX))))
	if ei^1970302569|(ej^116) == 0 {
		g = z
		goto c
	}
	ek = Fn27942(m, d, 8724017, y+1)
	a = m.M
	if ek == 0 {
		g = z
		goto c
	}
	el = Fn27942(m, d, 8822255, y+1)
	a = m.M
	if el == 0 {
		g = z
		goto c
	}
	em = Fn27942(m, d, 8699761, y+1)
	a = m.M
	if em != 0 {
		goto h
	}
	g = z
	goto c
Z:
	ag = 1
	ed = *(*int32)(unsafe.Add(a, uint32(d)))
	if ed == 7106403 {
		g = ag
		goto c
	}
	ee = *(*int32)(unsafe.Add(a, uint32(d)))
	if ee == 6778217 {
		g = ag
		goto c
	}
	ef = *(*int32)(unsafe.Add(a, uint32(d)))
	if ef != 7496311 {
		goto h
	}
	g = ag
	goto c
Y:
	aV = 1
	aW = d + 2
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	ea = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if d9|(ea^29282) == 0 {
		g = aV
		goto c
	}
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	ec = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if eb|(ec^29288) != 0 {
		goto h
	}
	g = aV
	goto c
aa:
	L = 1
	aT = d + 4
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	d2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if d1|(d2^1634038369) == 0 {
		g = L
		goto c
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	d4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if d3|(d4^1702060386) == 0 {
		g = L
		goto c
	}
	aU = d + 4
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	d6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if d5|(d6^1802398060) == 0 {
		g = L
		goto c
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	d8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if d7|(d8^1635018093) != 0 {
		goto h
	}
	g = L
	goto c
ag:
	if ah == 0 {
		f = K
		goto p
	}
	goto e
H:
	return 0
d:
	a7 = h
	goto P
y:
	h = 1
	goto d
N:
	fr = *(*int64)(unsafe.Add(a, uint32(e)))
	if fr != 28268948331128674 {
		goto g
	}
	goto y
O:
	fp = int64(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	fq = *(*int64)(unsafe.Add(a, uint32(e)))
	if fp|(fq^8389765641417220450) != 0 {
		goto g
	}
	goto y
M:
	a6 = 1
	e4 = *(*int32)(unsafe.Add(a, uint32(e)))
	e5 = *(*int32)(unsafe.Add(a, uint32(e+3)))
	if e4^1920298867|(e5^6644594) == 0 {
		h = a6
		goto d
	}
	e6 = Fn27942(m, e, 8687335, B+1)
	a = m.M
	if e6 == 0 {
		h = a6
		goto d
	}
	goto g
L:
	C = 1
	eX = *(*int32)(unsafe.Add(a, uint32(e)))
	a5 = e + 4
	eY = int32(*(*uint16)(unsafe.Add(a, uint32(a5))))
	if eX^1700949349|(eY^100) == 0 {
		h = C
		goto d
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(e)))
	e0 = int32(*(*uint16)(unsafe.Add(a, uint32(a5))))
	if eZ^1970302569|(e0^116) == 0 {
		h = C
		goto d
	}
	e1 = Fn27942(m, e, 8724017, B+1)
	a = m.M
	if e1 == 0 {
		h = C
		goto d
	}
	e2 = Fn27942(m, e, 8822255, B+1)
	a = m.M
	if e2 == 0 {
		h = C
		goto d
	}
	e3 = Fn27942(m, e, 8699761, B+1)
	a = m.M
	if e3 != 0 {
		goto g
	}
	h = C
	goto d
J:
	ai = 1
	eU = *(*int32)(unsafe.Add(a, uint32(e)))
	if eU == 7106403 {
		h = ai
		goto d
	}
	eV = *(*int32)(unsafe.Add(a, uint32(e)))
	if eV == 6778217 {
		h = ai
		goto d
	}
	eW = *(*int32)(unsafe.Add(a, uint32(e)))
	if eW != 7496311 {
		goto g
	}
	h = ai
	goto d
I:
	a3 = 1
	a4 = e + 2
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	eR = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if eQ|(eR^29282) == 0 {
		h = a3
		goto d
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	eT = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if eS|(eT^29288) != 0 {
		goto g
	}
	h = a3
	goto d
K:
	N = 1
	a1 = e + 4
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	eJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if eI|(eJ^1634038369) == 0 {
		h = N
		goto d
	}
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	eL = *(*int32)(unsafe.Add(a, uint32(e)))
	if eK|(eL^1702060386) == 0 {
		h = N
		goto d
	}
	a2 = e + 4
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	eN = *(*int32)(unsafe.Add(a, uint32(e)))
	if eM|(eN^1802398060) == 0 {
		h = N
		goto d
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	eP = *(*int32)(unsafe.Add(a, uint32(e)))
	if eO|(eP^1635018093) != 0 {
		goto g
	}
	h = N
	goto d
}
func Fn2342(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	bq = Fn27811(m, d, aW, aX, b+196, b+192)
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
	*(*int32)(unsafe.Add(a, _consts[6])) = h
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
	Fn11853(m)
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
	F = Fn27809(m, 20812000, l5)
	a = m.M
	if F == au {
		goto L
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	*(*int32)(unsafe.Add(a, _consts[7])) = t
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l2
	if l2 == t {
		aE = t
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 24
	R = 8
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = R
	bd = Fn27811(m, F, c+20, c+16, c+12, c+R)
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
	be = Fn27811(m, F, aA, aB, c+12, c+aC)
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
	bf = *(*int32)(unsafe.Add(a, _consts[7]))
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
	Fn27813(m, F)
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
	ab = Fn27810(m, 20812000)
	a = m.M
	if ab == -1 {
		goto j
	}
	ac = Fn27810(m, l5)
	a = m.M
	if ac == -1 {
		goto j
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[8]))))
	if uint32(bk) < 216 {
		goto af
	}
j:
	*(*int32)(unsafe.Add(a, _consts[7])) = 28
	v = -1
e:
	if v == -1 {
		goto ag
	}
	aR = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = aR
	bn = 25636280
	bo = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, _consts[6])) = b + 16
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
	f = 25709124
	h = bo
	l = u
	ae = aR
	goto o
L:
	bc = *(*int32)(unsafe.Add(a, _consts[7]))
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
	bh = Fn11736(m, l0, Y, 0)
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
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[8]))))
	aP = bl - 202
	if 8 < uint32(aP) {
		goto ar
	}
	if int32(1)<<(uint(aP)%32)&263 == 0 {
		goto as
	}
	H = Fn27977(m, 8)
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
	bm = *(*int32)(unsafe.Add(a, _consts[7]))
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
	bu = Fn2343(m, l0, b+208, 4, K)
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
	ai = Fn27810(m, l5)
	a = m.M
	if ai == -1 {
		goto k
	}
	aj = Fn27810(m, 20812000)
	a = m.M
	if aj == -1 {
		goto k
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[8]))))
	if uint32(bs) < 216 {
		goto aB
	}
k:
	*(*int32)(unsafe.Add(a, _consts[7])) = 28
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
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[8]))))
	aZ = bt - 202
	if 8 < uint32(aZ) {
		goto aC
	}
	if int32(1)<<(uint(aZ)%32)&263 == 0 {
		goto aD
	}
	J = Fn27977(m, 8)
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
	bx = Fn2343(m, l0, a4, a4, o)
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
	Fn27978(m, d)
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
	Fn27978(m, p)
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
	Fn12098(m, ap, a7)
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
func Fn3891(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var v, w, al, am, an, ao, ap, aq, Q, bZ, b0, ar, as, R, at, B int32
	var au, av, aw, ax, ay, az, aA, C, x, y, c, aB, d, r, h, b int32
	var aC, D, aD, e, S, aE, aF, aG, aH, aI, aJ, T, b1, b2, aK, aL int32
	var E, aM, aN, b3, F, b4, aO, aP, b5, G, H, aQ, aR, aS, aT, aU int32
	var aV, U, b6, b7, aW, aX, aY, aZ, V, a0, a1, a2, a3, a4, a5, a6 int32
	var a7, W, b8, b9, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, X int32
	var ca, cb, bj, bk, bl, bm, bn, I, bo, bp, bq, J, br, bs, cc, bt int32
	var bu, Y, bv, Z, cd, bw, bx, by, aa, ab, s, z, K, L, ce, cf int32
	var cg, ch, bz, ac, ad, ci, N, O, bA, bB, bC, bD, bE, bF, ae, cj int32
	var ck, bG, bH, bI, bJ, af, cl, bK, bL, bM, t, i, j, k, l, n int32
	var o, A, ag, p, ah, ai, bN, bO, cm, u, bP, P, bQ, bR, bS, bT int32
	var aj, cn, co, bU, bV, ak, bW, cp, bX, bY, f, g int32
	var q int64
	v = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(v-w) < uint32(l1) {
		goto h
	}
	at = l2 + 8
	B = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	au = int32(uint32(B) >> 4)
	av = int32(uint32(B)>>1) & 7
	if l1 == 0 {
		A = w
		ag = B
		p = v
		ah = av
		ai = au
		bN = at
		goto i
	}
	aw = w
	ax = B
	ay = v
	az = av
	aA = au
	C = at
j:
	x = l0
	y = l1
	c = aw
	aB = ax
	d = ay
	r = az
	h = aA
k:
	b = *(*int32)(unsafe.Add(a, uint32(x)))
	aC = base.B2i32(uint32(b-47) < 11) | base.B2i32(uint32(b&-33-65) < 26)
	D = x + 4
	aD = 1
	e = y - aD
	if aB&aD != 0 {
		goto l
	}
	if aC != 0 {
		goto d
	}
	if b == 0 {
		goto d
	}
	if b == 45 {
		goto d
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(-8935049847187167744))>>(uint(base.I64_extend_i32_u(b))%64)))&base.B2i32(uint32(b) < 64) == 0 {
		goto m
	}
d:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(b)
	t = D
	i = e
	j = c + 1
	k = 0
	l = d
	n = r
	o = h
c:
	if i != 0 {
		x = t
		y = i
		c = j
		aB = k
		d = l
		r = n
		h = o
		goto k
	}
	A = j
	ag = k
	p = l
	ah = n
	ai = o
	bN = C
i:
	if l3 != 0 {
		goto n
	}
	bX = 1
	bY = 255
	*(*int32)(unsafe.Add(a, uint32(bN))) = ag&bX | ah&bY<<(uint(bX)%32) | ai&bY<<4
	f = A
	g = p
a:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	return
h:
	al = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	am = 1
	an = v - al - 16
	ao = int32(uint32(an) >> (uint(am) % 32))
	if uint32(l1) < uint32(ao) {
		goto o
	}
	ap = l1
p:
	aq = ap + an
	Q = Fn9502(m, al, am, aq, 17)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto b
	}
	if Q == 0 {
		f = w
		g = v
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = Q
	ar = 16
	as = Q + ar
	R = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aw = as + (w - b0) - ar
	ax = R
	ay = as + aq
	az = int32(uint32(R)>>1) & 7
	aA = int32(uint32(R) >> 4)
	C = l2 + 8
	goto j
o:
	ap = ao
	goto p
b:
	return
f:
	bM = 0
	t = x
	i = y
	j = bL
	k = 0
	l = aM
	n = bM
	o = bM
	goto c
l:
	if aC != 0 {
		goto e
	}
	if b == 0 {
		goto e
	}
	if b == 45 {
		goto e
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(-8935049847187167744))>>(uint(base.I64_extend_i32_u(b))%64)))&base.B2i32(uint32(b) < 64) == 0 {
		goto q
	}
e:
	S = y + 2
	if uint32(d-c) < uint32(S) {
		goto r
	}
	E = c
	aM = d
s:
	aN = r & 255
	if aN != 0 {
		goto t
	}
	F = E
u:
	if base.I32_wrap_i64(int64(base.Ui64(int64(-8935049847187167744))>>(uint(base.I64_extend_i32_u(b))%64)))&base.B2i32(uint32(b) < 64) != 0 {
		bL = F
		goto f
	}
	b4 = 45
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(b4)
	bL = F + 1
	goto f
q:
	if 1114112 <= uint32(b) {
		goto v
	}
	a0 = d - c
	if 65536 <= uint32(b) {
		goto w
	}
	if uint32(a0) <= 3 {
		goto x
	}
	bl = c
	bm = d
y:
	bn = 16
	I = bl
	bo = bm
	q = base.I64_extend_i32_u(b | h&255<<(uint(bn)%32))
	bp = bn
z:
	bq = bp + r
	J = bq & 255
	if uint32(J) < 6 {
		goto A
	}
	br = 6
	bs = J - br
	cc = base.I32_div_u_s(bs, br)
	bt = (cc + 1) & 3
	if bt != 0 {
		goto B
	}
	aa = I
	ab = J
C:
	if uint32(bs) < 18 {
		ac = aa
		ad = ab
		goto g
	}
	s = aa
	z = ab
D:
	K = z - 24
	L = 63
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(q)>>(uint(base.I64_extend_i32_u(K))%64)))&L)+uint32(_consts[9]))))
	*(*uint8)(unsafe.Add(a, uint32(s+3))) = uint8(ce)
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(q)>>(uint(base.I64_extend_i32_u(z-18))%64)))&L)+uint32(_consts[9]))))
	*(*uint8)(unsafe.Add(a, uint32(s+2))) = uint8(cf)
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(q)>>(uint(base.I64_extend_i32_u(z-12))%64)))&L)+uint32(_consts[9]))))
	*(*uint8)(unsafe.Add(a, uint32(s+1))) = uint8(cg)
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(q)>>(uint(base.I64_extend_i32_u(z-6))%64)))&L)+uint32(_consts[9]))))
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(ch)
	bz = s + 4
	if 5 < uint32(K) {
		s = bz
		z = K
		goto D
	}
	ac = bz
	ad = K
g:
	t = D
	i = e
	j = ac
	k = 1
	l = bo
	n = ad
	o = base.I32_wrap_i64(q)
	goto c
r:
	aE = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	aF = 1
	aG = d - aE - 16
	aH = int32(uint32(aG) >> (uint(aF) % 32))
	if uint32(S) < uint32(aH) {
		goto E
	}
	aI = S
F:
	aJ = aI + aG
	T = Fn9502(m, aE, aF, aJ, 17)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto b
	}
	if T == 0 {
		f = c
		g = d
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = T
	aK = 16
	aL = T + aK
	E = aL + (c - b2) - aK
	aM = aJ + aL
	goto s
E:
	aI = aH
	goto F
t:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(h<<(uint(6-aN)%32)&63)+uint32(_consts[9]))))
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(b3)
	F = E + 1
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	aO = 255
	aP = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = r&aO<<(uint(aP)%32) | h&aO<<4 | aP
	Fn3932(m, b, 2918, l2)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	H = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(G-H) < uint32(e) {
		goto G
	}
	aY = H
	aZ = G
H:
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	t = D
	i = e
	j = aY
	k = V
	l = aZ
	n = int32(uint32(V)>>1) & 7
	o = int32(uint32(V) >> 4)
	goto c
G:
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	aR = 1
	aS = G - aQ - 16
	aT = int32(uint32(aS) >> (uint(aR) % 32))
	if uint32(e) < uint32(aT) {
		goto I
	}
	aU = e
J:
	aV = aU + aS
	U = Fn9502(m, aQ, aR, aV, 17)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto b
	}
	if U == 0 {
		f = H
		g = G
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = U
	aW = 16
	aX = U + aW
	aY = aX + (H - b7) - aW
	aZ = aX + aV
	goto H
I:
	aU = aT
	goto J
w:
	if uint32(a0) <= 6 {
		goto K
	}
	ba = c
	bb = d
L:
	I = ba
	bo = bb
	q = base.I64_extend_i32_u(b&1023) | (base.I64_extend_i32_u((b<<6+62914560)&67043328) | base.I64_extend_i32_u(h)&255<<32) | 3623934976
	bp = 32
	goto z
K:
	a1 = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	a2 = 1
	a3 = 7
	a4 = d - a1 - 16
	a5 = int32(uint32(a4) >> (uint(a2) % 32))
	if uint32(a5) <= uint32(a3) {
		goto M
	}
	a6 = a5
N:
	a7 = a6 + a4
	W = Fn9502(m, a1, a2, a7, 17)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto b
	}
	if W == 0 {
		f = c
		g = d
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = W
	a8 = 16
	a9 = W + a8
	ba = a9 + (c - b9) - a8
	bb = a9 + a7
	goto L
M:
	a6 = a3
	goto N
x:
	bc = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	bd = 1
	be = 4
	bf = d - bc - 16
	bg = int32(uint32(bf) >> (uint(bd) % 32))
	if uint32(bg) <= uint32(be) {
		goto O
	}
	bh = bg
P:
	bi = bh + bf
	X = Fn9502(m, bc, bd, bi, 17)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto b
	}
	if X == 0 {
		f = c
		g = d
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = X
	bj = 16
	bk = X + bj
	bl = bk + (c - cb) - bj
	bm = bk + bi
	goto y
O:
	bh = be
	goto P
A:
	ac = I
	ad = bq
	goto g
B:
	bu = bt
	Y = I
	bv = J
Q:
	Z = bv - 6
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(q)>>(uint(base.I64_extend_i32_u(Z))%64)))&63)+uint32(_consts[9]))))
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(cd)
	bw = 1
	bx = Y + bw
	by = bu - bw
	if by != 0 {
		bu = by
		Y = bx
		bv = Z
		goto Q
	}
	aa = bx
	ab = Z
	goto C
m:
	if !(1114112 <= uint32(b)) {
		cl = 43
		*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cl)
		bK = 1
		t = x
		i = y
		j = c + bK
		k = bK
		l = d
		n = r
		o = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 0
	Fn3932(m, b, 2918, l2)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(N-O) < uint32(e) {
		goto R
	}
	bI = O
	bJ = N
S:
	af = *(*int32)(unsafe.Add(a, uint32(C)))
	t = D
	i = e
	j = bI
	k = af
	l = bJ
	n = int32(uint32(af)>>1) & 7
	o = int32(uint32(af) >> 4)
	goto c
R:
	bA = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	bB = 1
	bC = N - bA - 16
	bD = int32(uint32(bC) >> (uint(bB) % 32))
	if uint32(e) < uint32(bD) {
		goto T
	}
	bE = e
U:
	bF = bE + bC
	ae = Fn9502(m, bA, bB, bF, 17)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto b
	}
	if ae == 0 {
		f = O
		g = N
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = ae
	bG = 16
	bH = ae + bG
	bI = bH + (O - ck) - bG
	bJ = bH + bF
	goto S
T:
	bE = bD
	goto U
n:
	bO = ah & 255
	if bO != 0 {
		goto V
	}
	u = A
W:
	if ag&1 == 0 {
		f = u
		g = p
		goto a
	}
	if u == p {
		goto X
	}
	ak = u
	bW = p
Y:
	cp = 45
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(cp)
	f = ak + 1
	g = bW
	goto a
V:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(ai<<(uint(6-bO)%32)&63)+uint32(_consts[9]))))
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(cm)
	u = A + 1
	goto W
X:
	bP = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	P = 1
	bQ = p - bP - 16
	bR = int32(uint32(bQ) >> (uint(P) % 32))
	if uint32(bR) <= uint32(P) {
		goto Z
	}
	bS = bR
aa:
	bT = bS + bQ
	aj = Fn9502(m, bP, P, bT, 17)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto b
	}
	if aj == 0 {
		f = u
		g = p
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = aj
	bU = 16
	bV = aj + bU
	ak = bV + (u - co) - bU
	bW = bT + bV
	goto Y
Z:
	bS = P
	goto aa
}
func Fn4679(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bO, aP, bP, Q, bQ, R, s, bR, bS, S, bT, aQ, bU, am, an, aR int32
	var aS, aT, T, aU, U, aV, bV, ao, bW, bX, bY, ap, bZ, b0, aW, b1 int32
	var b2, aq, ar, b3, b4, aX, b5, b6, as, b7, b8, b9, ca, cb, d, aY int32
	var cc, b, cd, h, aZ, at, V, ce, c, w, a0, a1, a2, au, cf, a3 int32
	var f, cg, ch, a4, ci, cj, a5, ck, a6, cl, cm, a7, g, cn, co, cp int32
	var cq, l, cr, a8, a9, av, ba, bb, aw, bc, bd, be, ax, bf, x, C int32
	var W, bg, bh, bi, ay, bj, bk, az, X, bl, aA, Y, Z, aB, bm, bn int32
	var bo, bp, cs, ct, cu, cv, cw, aa, cx, bq, i, cy, j, cz, cA, cB int32
	var br, cC, cD, cE, cF, e, cG, cH, cI, cJ, bs, cK, cL, cM, cN, cO int32
	var D, cP, E, cQ, F, y, cR, cS, z, aC, bt, t, ab, cT, G, aD int32
	var cU, cV, cW, cX, H, n, ac, bu, cY, cZ, c0, bv, c1, ad, bw, c2 int32
	var A, aE, bx, u, ae, c3, I, aF, c4, c5, c6, c7, J, o, af, by int32
	var c8, c9, da, bz, db, ag, bA, dc, B, aG, bB, v, ah, dd, K, aH int32
	var de, df, dg, dh, L, p, ai, bC, di, dj, dk, bD, dl, aj, dm, q int32
	var dn, N, do, dp, dq, ak, dr, ds, dt, du, dv, dw, dx, k, O, dy int32
	var aI, dz, dA, aJ, dB, al, bE, aK, dC, bF, dD, aL, r, dE, bG, bH int32
	var dF, bI, aM, dG, aN, bJ, dH, dI, dJ, dK, dL, aO, bK, bL, P, dM int32
	var bM, bN, dN int32
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if bO != 3 {
		goto v
	}
	R = l0 + 48
	s = *(*int32)(unsafe.Add(a, _consts[10]))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bR == 8 {
		goto w
	}
	ao = s
x:
	if ao == 0 {
		goto y
	}
	bX = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	Fn9525(m, 3, 1, bX+16, 0, R)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	return
v:
	aP = 3
	Fn9524(m, aP, aP)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	Q = 0
	Fn9525(m, 1, Q, Q, Q, Q)
	a = m.M
	bQ = m.ExcPending
	if bQ == 0 {
		return
	}
a:
	return
f:
	ap = l0 - -64
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bZ == 6 {
		goto z
	}
	aW = Fn9542(m, ap, 2)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if aW != 0 {
		aq = aW
		goto h
	}
	Fn9525(m, 9, 2, 0, 4, ap)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	return
w:
	if s == 0 {
		goto f
	}
	bS = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(bS)+16))
	if S == s {
		goto f
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if bT&1 != 0 {
		goto A
	}
	aT = S
B:
	T = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	aU = base.B2i32(T == s)
	if T == s {
		U = aU
		goto g
	}
	if T != 0 {
		aT = T
		goto B
	}
	U = aU
g:
	aV = U
C:
	if aV != 0 {
		goto f
	}
	bV = *(*int32)(unsafe.Add(a, _consts[10]))
	ao = bV
	goto x
A:
	aQ = *(*int32)(unsafe.Add(a, uint32(S)+272))
	if aQ == 0 {
		goto D
	}
	bU = *(*int32)(unsafe.Add(a, uint32(S)+288))
	am = bU
	an = aQ - 1
E:
	aR = *(*int32)(unsafe.Add(a, uint32(am)))
	aS = base.B2i32(aR == s)
	if aR == s {
		U = aS
		goto g
	}
	if an != 0 {
		am = am + 4
		an = an - 1
		goto E
	}
	U = aS
	goto g
D:
	aV = 0
	goto C
y:
	Fn9525(m, 9, 1, 0, 18, R)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	return
h:
	ar = l0 + 80
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if b3 == 6 {
		goto F
	}
	aX = Fn9542(m, ar, 3)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if aX != 0 {
		as = aX
		goto i
	}
	Fn9525(m, 9, 3, 0, 4, ar)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	return
z:
	b0 = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = b0
	goto h
i:
	b7 = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	if b7 == 0 {
		goto G
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(as)+12))
	if b9 == 0 {
		goto H
	}
	cb = *(*int32)(unsafe.Add(a, uint32(R)))
	d = *(*int32)(unsafe.Add(a, uint32(cb-16)))
	if d == 0 {
		goto I
	}
	b = 0
	cd = m.G0
	h = cd - 32
	m.G0 = h
	aZ = 16
	at = as + aZ
	V = aq + aZ
	ce = m.G0
	c = ce - 112
	m.G0 = c
	if d != 0 {
		goto J
	}
	O = b
K:
	m.G0 = c + 112
	if O == 0 {
		P = b
		goto j
	}
	dy = Fn27955(m, O)
	a = m.M
	aI = Fn27129(m, d, O, dy)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	Fn27978(m, O)
	a = m.M
	if aI == 0 {
		P = b
		goto j
	}
	dA = Fn27955(m, V)
	a = m.M
	aJ = Fn27131(m, d, V, dA)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	if aJ != 0 {
		goto L
	}
	bL = b
M:
	Fn27978(m, aI)
	a = m.M
	P = bL
j:
	m.G0 = h + 32
	if P == 0 {
		goto N
	}
	dM = *(*int32)(unsafe.Add(a, uint32(P)+28))
	bM = dM
O:
	if bM == 1 {
		goto P
	}
	bN = 2
Q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bN
	Fn27076(m, P)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	return
F:
	b4 = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = b4
	goto i
G:
	Fn9538(m, 2)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	return
H:
	Fn9538(m, 3)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	return
I:
	aY = 0
	Fn11869(m, aY, 8915501, aY)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	return
J:
	w = d + 724
	if w != 0 {
		goto R
	}
k:
	*(*int32)(unsafe.Add(a, uint32(d)+736)) = 0
	f = Fn27097(m, d, 8644882)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if f == 0 {
		k = b
		goto b
	}
	if f == 0 {
		goto S
	}
	ch = *(*int32)(unsafe.Add(a, uint32(f)+28))
	a4 = ch
T:
	if a4 != 2 {
		goto U
	}
	if f == 0 {
		goto V
	}
	cj = *(*int32)(unsafe.Add(a, uint32(f)))
	a5 = cj
W:
	if a5 == 1 {
		goto X
	}
Y:
	Fn27076(m, f)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	Fn27161(m, d, 9015535, 0)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	k = b
b:
	O = k
	goto K
R:
	a0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if a0 != 24330144 {
		goto Z
	}
	a2 = 256
	au = Fn27977(m, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w))) = au
	if au == 0 {
		goto aa
	}
	cf = 0
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(cf)
	a3 = a2
ab:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = a3
	goto k
Z:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = a1
	*(*uint8)(unsafe.Add(a, uint32(a0))) = uint8(a1)
	goto k
aa:
	*(*int32)(unsafe.Add(a, uint32(w))) = 24330144
	a3 = 0
	goto ab
S:
	a4 = 7
	goto T
U:
	Fn27076(m, f)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	k = b
	goto b
ac:
	a7 = 0
	g = Fn27121(m, f, a7, a7)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	co = Fn27955(m, g)
	a = m.M
	if 51 <= uint32(co) {
		goto ad
	}
	l = c + 48
	if (g^l)&3 != 0 {
		goto ae
	}
	if g&3 == 0 {
		x = g
		C = l
		goto e
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(a8)
	if a8 == 0 {
		goto d
	}
	a9 = c + 49
	av = g + 1
	if av&3 == 0 {
		goto af
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(ba)
	if ba == 0 {
		goto d
	}
	bb = c + 50
	aw = g + 2
	if aw&3 == 0 {
		goto ag
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	*(*uint8)(unsafe.Add(a, uint32(bb))) = uint8(bc)
	if bc == 0 {
		goto d
	}
	bd = 3
	be = c + 51
	ax = g + bd
	if ax&bd == 0 {
		goto ah
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	*(*uint8)(unsafe.Add(a, uint32(be))) = uint8(bf)
	if bf == 0 {
		goto d
	}
	x = g + 4
	C = c + 52
e:
	W = *(*int32)(unsafe.Add(a, uint32(x)))
	bg = -2139062144
	if (16843008-W|W)&bg != bg {
		aA = x
		Y = W
		Z = C
		goto l
	}
	bh = x
	bi = W
	ay = C
ai:
	*(*int32)(unsafe.Add(a, uint32(ay))) = bi
	bj = 4
	bk = ay + bj
	az = bh + bj
	X = *(*int32)(unsafe.Add(a, uint32(az)))
	bl = -2139062144
	if (16843008-X|X)&bl == bl {
		bh = az
		bi = X
		ay = bk
		goto ai
	}
	aA = az
	Y = X
	Z = bk
l:
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(Y)
	if Y&255 == 0 {
		goto d
	}
	aB = aA + 1
	bm = Z
aj:
	bn = 1
	bo = bm + bn
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	*(*uint8)(unsafe.Add(a, uint32(bo))) = uint8(bp)
	if bp != 0 {
		aB = aB + bn
		bm = bo
		goto aj
	}
d:
	Fn27076(m, f)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ct != 111 {
		goto m
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if cu != 110 {
		goto m
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	if cv == 0 {
		goto ak
	}
m:
	cw = Fn27948(m, l, 8770542)
	a = m.M
	if cw != 0 {
		aa = l
		goto al
	}
ak:
	aa = 9174781
al:
	cx = Fn27948(m, aa, 9171427)
	a = m.M
	if cx == 0 {
		goto am
	}
	dq = Fn27948(m, aa, 9174781)
	a = m.M
	if dq == 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aa
	Fn27161(m, d, 9278470, c+32)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	k = b
	goto b
V:
	a5 = 0
	goto W
X:
	if f == 0 {
		goto ao
	}
	ck = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a6 = ck
ap:
	if a6 == 1 {
		goto ac
	}
	goto Y
ao:
	a6 = 0
	goto ap
ad:
	Fn27076(m, f)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	Fn27161(m, d, 8750713, 0)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	k = b
	goto b
ae:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	aA = g
	Y = cr
	Z = l
	goto l
af:
	x = av
	C = a9
	goto e
ag:
	x = aw
	C = bb
	goto e
ah:
	x = ax
	C = be
	goto e
am:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	bq = *(*int32)(unsafe.Add(a, uint32(d)+700))
	i = c + 44
	cy = m.G0
	j = cy - 32
	m.G0 = j
	cz = Fn27234(m, at, j+28)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	switch cz + 1 {
	case 0:
		goto aq
	case 1:
		goto ar
	default:
		br = at
	}
as:
	cC = Fn27305(m, j, 16)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if cC == 0 {
		goto at
	}
	cF = m.G0
	e = cF - 112
	m.G0 = e
	cG = Fn27237(m, br, 3, 32, j, 16, bq, e+80, i)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if cG < 0 {
		q = b
		goto c
	}
	cI = Fn27239(m, e+80, 3, 32, e+48, i)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if cI < 0 {
		q = b
		goto c
	}
	bs = e + 48
	cK = Fn27238(m, bs, 3, 32, bs, i)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	if cK < 0 {
		q = b
		goto c
	}
	cM = Fn27240(m, e+80, 3, 32, e+16, i)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if cM < 0 {
		q = b
		goto c
	}
	cO = base.I32_div_s(int32(18), int32(3))
	D = cO << 2
	cP = base.I32_div_s(int32(34), int32(3))
	E = cP << 2
	cQ = base.I32_div_s(int32(34), int32(3))
	F = cQ << 2
	y = Fn27977(m, D+E+F+28)
	a = m.M
	if y == 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bq
	cR = Fn27315(m, y, 9157891, e)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	z = cR + y
	aC = j
	bt = 0
	t = z
	ab = 2
av:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	G = int32(int64(cT<<(uint(ab<<3)%32)) | int64(bt))
	if 0 < ab {
		goto aw
	}
	if D < t+(4-z) {
		goto n
	}
	aD = 63
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(G&aD)+uint32(_consts[11]))))
	*(*uint8)(unsafe.Add(a, uint32(t)+3)) = uint8(cU)
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(G)>>18))+uint32(_consts[11]))))
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(cV)
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(G)>>6)&aD)+uint32(_consts[11]))))
	*(*uint8)(unsafe.Add(a, uint32(t)+2)) = uint8(cW)
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(G)>>12)&aD)+uint32(_consts[11]))))
	*(*uint8)(unsafe.Add(a, uint32(t)+1)) = uint8(cX)
	H = 0
	n = t + 4
	ac = 2
ax:
	bu = aC + 1
	if uint32(bu) < uint32(j+16) {
		aC = bu
		bt = H
		t = n
		ab = ac
		goto av
	}
	if ac != 2 {
		goto ay
	}
	ad = n - z
o:
	if ad < 0 {
		goto az
	}
	bw = ad + z
	c2 = 36
	*(*uint8)(unsafe.Add(a, uint32(bw))) = uint8(c2)
	A = bw + 1
	aE = e + 48
	bx = 0
	u = A
	ae = 2
aA:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	I = int32(int64(c3<<(uint(ae<<3)%32)) | int64(bx))
	if 0 < ae {
		goto aB
	}
	if E < u+(4-A) {
		goto p
	}
	aF = 63
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(I&aF)+uint32(_consts[11]))))
	*(*uint8)(unsafe.Add(a, uint32(u)+3)) = uint8(c4)
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(I)>>18))+uint32(_consts[11]))))
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(c5)
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(I)>>6)&aF)+uint32(_consts[11]))))
	*(*uint8)(unsafe.Add(a, uint32(u)+2)) = uint8(c6)
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(I)>>12)&aF)+uint32(_consts[11]))))
	*(*uint8)(unsafe.Add(a, uint32(u)+1)) = uint8(c7)
	J = 0
	o = u + 4
	af = 2
aC:
	by = aE + 1
	if uint32(by) < uint32(e+80) {
		aE = by
		bx = J
		u = o
		ae = af
		goto aA
	}
	if af != 2 {
		goto aD
	}
	ag = o - A
q:
	if ag < 0 {
		goto aE
	}
	bA = A + ag
	dc = 58
	*(*uint8)(unsafe.Add(a, uint32(bA))) = uint8(dc)
	B = bA + 1
	aG = e + 16
	bB = 0
	v = B
	ah = 2
aF:
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	K = int32(int64(dd<<(uint(ah<<3)%32)) | int64(bB))
	if 0 < ah {
		goto aG
	}
	if F < v+(4-B) {
		goto r
	}
	aH = 63
	de = int32(*(*uint8)(unsafe.Add(a, uint32(K&aH)+uint32(_consts[11]))))
	*(*uint8)(unsafe.Add(a, uint32(v)+3)) = uint8(de)
	df = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(K)>>18))+uint32(_consts[11]))))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(df)
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(K)>>6)&aH)+uint32(_consts[11]))))
	*(*uint8)(unsafe.Add(a, uint32(v)+2)) = uint8(dg)
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(K)>>12)&aH)+uint32(_consts[11]))))
	*(*uint8)(unsafe.Add(a, uint32(v)+1)) = uint8(dh)
	L = 0
	p = v + 4
	ai = 2
aH:
	bC = aG + 1
	if uint32(bC) < uint32(e+48) {
		aG = bC
		bB = L
		v = p
		ah = ai
		goto aF
	}
	if ai != 2 {
		goto aI
	}
	aj = p - B
s:
	if aj < 0 {
		goto aJ
	}
	dm = 0
	*(*uint8)(unsafe.Add(a, uint32(B+aj))) = uint8(dm)
	q = y
c:
	m.G0 = e + 112
	dn = *(*int32)(unsafe.Add(a, uint32(j)+28))
	Fn27978(m, dn)
	a = m.M
	N = q
t:
	m.G0 = j + 32
	if N != 0 {
		k = N
		goto b
	}
	do = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c))) = do
	Fn27161(m, d, 8574992, c)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	k = N
	goto b
ar:
	cB = *(*int32)(unsafe.Add(a, uint32(j)+28))
	br = cB
	goto as
aq:
	*(*int32)(unsafe.Add(a, uint32(i))) = 8397341
	N = 0
	goto t
at:
	*(*int32)(unsafe.Add(a, uint32(i))) = 8473009
	cE = *(*int32)(unsafe.Add(a, uint32(j)+28))
	Fn27978(m, cE)
	a = m.M
	N = 0
	goto t
au:
	*(*int32)(unsafe.Add(a, uint32(i))) = 8397341
	q = b
	goto c
n:
	if D != 0 {
		goto aK
	}
aL:
	ad = -1
	goto o
ay:
	if D < n-z+4 {
		goto n
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(H)>>18))+uint32(_consts[11]))))
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(cY)
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(H)>>12)&63)+uint32(_consts[11]))))
	*(*uint8)(unsafe.Add(a, uint32(n)+1)) = uint8(cZ)
	if ac == 0 {
		goto aM
	}
	bv = 61
aN:
	c1 = 61
	*(*uint8)(unsafe.Add(a, uint32(n)+3)) = uint8(c1)
	*(*uint8)(unsafe.Add(a, uint32(n)+2)) = uint8(bv)
	ad = n + 4 - z
	goto o
aw:
	H = G
	n = t
	ac = ab - 1
	goto ax
aM:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(H)>>6)&63)+uint32(_consts[11]))))
	bv = c0
	goto aN
aK:
	base.MemoryFill(m, z, int32(0), D)
	goto aL
az:
	*(*int32)(unsafe.Add(a, uint32(i))) = 8473077
	Fn27978(m, y)
	a = m.M
	q = b
	goto c
p:
	if E != 0 {
		goto aO
	}
aP:
	ag = -1
	goto q
aD:
	if E < o-A+4 {
		goto p
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(J)>>18))+uint32(_consts[11]))))
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(c8)
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(J)>>12)&63)+uint32(_consts[11]))))
	*(*uint8)(unsafe.Add(a, uint32(o)+1)) = uint8(c9)
	if af == 0 {
		goto aQ
	}
	bz = 61
aR:
	db = 61
	*(*uint8)(unsafe.Add(a, uint32(o)+3)) = uint8(db)
	*(*uint8)(unsafe.Add(a, uint32(o)+2)) = uint8(bz)
	ag = o + 4 - A
	goto q
aB:
	J = I
	o = u
	af = ae - 1
	goto aC
aQ:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(J)>>6)&63)+uint32(_consts[11]))))
	bz = da
	goto aR
aO:
	base.MemoryFill(m, A, int32(0), E)
	goto aP
aE:
	*(*int32)(unsafe.Add(a, uint32(i))) = 8409427
	Fn27978(m, y)
	a = m.M
	q = b
	goto c
r:
	if F != 0 {
		goto aS
	}
aT:
	aj = -1
	goto s
aI:
	if F < p-B+4 {
		goto r
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(L)>>18))+uint32(_consts[11]))))
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(di)
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(L)>>12)&63)+uint32(_consts[11]))))
	*(*uint8)(unsafe.Add(a, uint32(p)+1)) = uint8(dj)
	if ai == 0 {
		goto aU
	}
	bD = 61
aV:
	dl = 61
	*(*uint8)(unsafe.Add(a, uint32(p)+3)) = uint8(dl)
	*(*uint8)(unsafe.Add(a, uint32(p)+2)) = uint8(bD)
	aj = p + 4 - B
	goto s
aG:
	L = K
	p = v
	ai = ah - 1
	goto aH
aU:
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(L)>>6)&63)+uint32(_consts[11]))))
	bD = dk
	goto aV
aS:
	base.MemoryFill(m, B, int32(0), F)
	goto aT
aJ:
	*(*int32)(unsafe.Add(a, uint32(i))) = 8407987
	Fn27978(m, y)
	a = m.M
	q = b
	goto c
an:
	ak = Fn27977(m, 36)
	a = m.M
	if ak != 0 {
		goto aW
	}
	Fn27161(m, d, 8397341, 0)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	k = b
	goto b
aW:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	dr = Fn27955(m, V)
	a = m.M
	ds = Fn27232(m, at, V, dr, ak, c+44)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	if ds != 0 {
		goto aX
	}
	du = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = du
	Fn27161(m, d, 8574992, c+16)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	Fn27978(m, ak)
	a = m.M
	k = b
	goto b
aX:
	k = ak
	goto b
L:
	al = h + 20
	bE = 256
	aK = Fn27977(m, bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al))) = aK
	if aK == 0 {
		goto aY
	}
	dC = 0
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(dC)
	bF = bE
aZ:
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(h))) = aJ
	dD = m.G0
	aL = dD - 16
	m.G0 = aL
	r = h + 20
	if r == 0 {
		goto u
	}
	dE = *(*int32)(unsafe.Add(a, _consts[7]))
	bG = *(*int32)(unsafe.Add(a, uint32(r)))
	if bG != 24330144 {
		goto a0
	}
	bI = 256
	aM = Fn27977(m, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r))) = aM
	if aM == 0 {
		goto a1
	}
	dG = 0
	*(*uint8)(unsafe.Add(a, uint32(aM))) = uint8(dG)
	aN = bI
a2:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aN
	bJ = aN
a3:
	if bJ == 0 {
		goto u
	}
a4:
	*(*int32)(unsafe.Add(a, _consts[7])) = dE
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = h
	dH = Fn27191(m, r, 8569280, h)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	if dH == 0 {
		goto a4
	}
u:
	m.G0 = aL + 16
	dJ = *(*int32)(unsafe.Add(a, uint32(h)+20))
	dK = Fn27097(m, d, dJ)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	aO = h + 20
	bK = *(*int32)(unsafe.Add(a, uint32(aO)))
	if bK != 24330144 {
		goto a5
	}
a6:
	*(*int64)(unsafe.Add(a, uint32(aO)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(aO))) = 24330144
	Fn27978(m, aJ)
	a = m.M
	bL = dK
	goto M
aY:
	*(*int32)(unsafe.Add(a, uint32(al))) = 24330144
	bF = 0
	goto aZ
a0:
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = bH
	*(*uint8)(unsafe.Add(a, uint32(bG))) = uint8(bH)
	dF = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bJ = dF
	goto a3
a1:
	*(*int32)(unsafe.Add(a, uint32(r))) = 24330144
	aN = 0
	goto a2
a5:
	Fn27978(m, bK)
	a = m.M
	goto a6
N:
	bM = 7
	goto O
P:
	bN = 3
	goto Q
}
func Fn6046(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bu, b, bv, bw, d, bx, h, am, by, x, bz, an, y, z, k, ao int32
	var bA, ap, aq, ar, as, bB, i, l, at, bC, au, bD, bE, av, aw, ax int32
	var bF, A, ay, B, bG, C, bH, bI, az, bJ, n, aA, aB, aC, bK, bL int32
	var aD, aE, D, o, bM, bN, bO, aF, bP, aG, aH, aI, aJ, p, bQ, bR int32
	var bS, bT, aK, bU, bV, aL, e, bW, q, E, aM, F, bX, G, bY, bZ int32
	var aN, b0, aO, aP, aQ, aR, b1, aS, b2, aT, b3, c, H, b4, I, b5 int32
	var J, b6, b7, b8, aU, K, b9, aV, L, aW, aX, ca, r, N, f, aY int32
	var aZ, cb, cc, cd, s, j, a0, a1, ce, O, a2, P, cf, Q, cg, ch int32
	var a3, ci, a4, a5, a6, cj, ck, R, cl, S, cm, T, cn, co, cp, U int32
	var a7, cq, cr, cs, ct, V, cu, W, cv, X, cw, cx, cy, t, a8, cz int32
	var a9, ba, u, Y, bb, bc, cA, Z, cB, cC, v, bd, aa, be, bf, cD int32
	var ab, w, ac, bg, ad, cE, ae, cF, cG, bh, cH, af, bi, bj, bk, ag int32
	var bl, ah, cI, cJ, cK, bm, cL, bn, bo, cM, cN, bp, bq, br, ai, cO int32
	var aj, cP, ak, cQ, cR, cS, al, bs, bt, cT, cU, g int32
	_, _, _, _, _, _, _, _, _, _, _ = bH, bN, bR, bY, b6, cg, cn, cw, cF, cJ, cQ
	bu = m.G0
	b = bu - 32
	m.G0 = b
	bv = Fn11742(m, l0, l1, -1)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv == 0 {
		g = b
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch bx - 7 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	aL = 9355702
	e = Fn9687(m, aL, d+8, aL)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	if E != 0 {
		goto g
	}
	G = q
h:
	bY = Fn11736(m, l0, G, 0)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	b0 = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	aO = G
	aP = aN
	aQ = b0
i:
	if q != 0 {
		goto j
	}
k:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b1)+12)) = aO
	aS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aS&64 != 0 {
		g = b
		goto c
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(e)))
	aT = b2 - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aT
	if aT != 0 {
		g = b
		goto c
	}
	if aS&128 != 0 {
		goto l
	}
	Fn9438(m, e)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	g = b
c:
	m.G0 = g + 32
	return
a:
	return
b:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	if H != 0 {
		goto m
	}
	J = h
n:
	b6 = Fn11736(m, l0, J, 0)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	aU = b8
	K = J
o:
	b9 = 91
	*(*uint8)(unsafe.Add(a, uint32(aU+K+15))) = uint8(b9)
	aV = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if aW == 0 {
		ai = aV
		goto d
	}
	aX = b + 31
	ca = *(*int32)(unsafe.Add(a, uint32(L)+16))
	r = 0
	N = 1
	f = ca
	aY = aW
	aZ = 0
p:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(L)+8)))
	if cb&4 != 0 {
		goto q
	}
	cc = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cd = *(*int32)(unsafe.Add(a, uint32(f)+16))
	s = cd
	j = cc
	a0 = r
	a1 = f + 24
r:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ce != 0 {
		goto s
	}
	bp = N
t:
	bq = aY - 1
	if bq != 0 {
		r = a0
		N = bp
		f = a1
		aY = bq
		aZ = j
		goto p
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0)))
	if br != 0 {
		ai = br
		goto d
	}
	ak = 1
u:
	cQ = Fn11736(m, l0, ak, 0)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l0)))
	al = ak
	bs = cS
	bt = b
v:
	cT = 93
	*(*uint8)(unsafe.Add(a, uint32(al+bs+15))) = uint8(cT)
	cU = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cU)+12)) = al
	g = bt
	goto c
w:
	c = 0
	goto b
f:
	bF = *(*int32)(unsafe.Add(a, uint32(d)+16))
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	if A == 0 {
		goto x
	}
	ay = *(*int32)(unsafe.Add(a, uint32(A)+12))
	B = ay + 7
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(B) < uint32(bG) {
		n = B
		aA = A
		aB = ay
		goto y
	}
	C = B
z:
	bH = Fn11736(m, l0, C, 0)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	bJ = *(*int32)(unsafe.Add(a, uint32(az)+12))
	n = C
	aA = az
	aB = bJ
y:
	aC = aA + aB
	bK = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(aC)+19)) = bK
	bL = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(aC)+16)) = bL
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = n
	aE = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	D = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	o = D + n
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bM) <= uint32(o) {
		goto A
	}
	aG = n
	aH = aD
B:
	if D != 0 {
		goto C
	}
D:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = o
	p = o + 1
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bQ) <= uint32(p) {
		goto E
	}
	aK = aJ
F:
	bU = 41
	*(*uint8)(unsafe.Add(a, uint32(p+aK+15))) = uint8(bU)
	bV = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bV)+12)) = p
	g = b
	goto c
e:
	h = 1
	am = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if am == 0 {
		c = h
		goto b
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if by&4 != 0 {
		goto G
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if as == 0 {
		c = h
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d)+16))
	i = bB + 20
	l = 0
	at = as * 24
H:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(i-12))))
	if bC != 0 {
		goto I
	}
	av = l
J:
	aw = 24
	ax = at - aw
	if ax != 0 {
		i = i + aw
		l = av
		at = ax
		goto H
	}
	c = 1
	goto b
G:
	x = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if x == am {
		c = h
		goto b
	}
	if x == 0 {
		c = h
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)+16))
	an = 0
	y = bz + 8
	z = an
	k = an
	ao = x << 4
K:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bA != 0 {
		goto L
	}
	ap = k
M:
	aq = 16
	ar = ao - aq
	if ar != 0 {
		y = y + aq
		z = z + 1
		k = ap
		ao = ar
		goto K
	}
	c = h
	goto b
L:
	if z != k {
		goto w
	}
	ap = k + 1
	goto M
I:
	au = 0
	bD = *(*int32)(unsafe.Add(a, uint32(i)))
	if bD != 0 {
		c = au
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(i-4)))
	if bE != l {
		c = au
		goto b
	}
	av = l + 1
	goto J
x:
	C = 7
	goto z
A:
	bN = Fn11736(m, l0, o, 0)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	bP = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	aG = bP
	aH = aF
	goto B
C:
	aI = 16
	base.MemoryCopy(m, aG+aH+aI, aE+aI, D)
	goto D
E:
	bR = Fn11736(m, l0, p, 0)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l0)))
	aK = bT
	goto F
g:
	aM = *(*int32)(unsafe.Add(a, uint32(E)+12))
	F = aM + q
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(F) < uint32(bX) {
		aO = F
		aP = E
		aQ = aM
		goto i
	}
	G = F
	goto h
j:
	aR = 16
	base.MemoryCopy(m, aP+aQ+aR, e+aR, q)
	goto k
l:
	Fn27978(m, e)
	a = m.M
	g = b
	goto c
m:
	b4 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	I = b4 + 1
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(I) < uint32(b5) {
		aU = H
		K = I
		goto o
	}
	J = I
	goto n
d:
	cO = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	aj = cO + 1
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aj) < uint32(cP) {
		al = aj
		bs = ai
		bt = b
		goto v
	}
	ak = aj
	goto u
q:
	s = r
	j = aZ
	a0 = r + 1
	a1 = f + 16
	goto r
s:
	if N&1 == 0 {
		goto N
	}
O:
	if c == 0 {
		goto P
	}
Q:
	Fn6046(m, l0, f)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	bp = 0
	goto t
N:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	if O == 0 {
		goto R
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	P = a2 + 2
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(P) < uint32(cf) {
		a4 = O
		a5 = P
		a6 = a2
		goto S
	}
	Q = P
T:
	cg = Fn11736(m, l0, Q, 0)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	ci = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	a4 = a3
	a5 = Q
	a6 = ci
S:
	cj = 8236
	*(*uint16)(unsafe.Add(a, uint32(a4+a6)+16)) = uint16(cj)
	ck = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ck)+12)) = a5
	goto O
R:
	Q = 2
	goto T
P:
	if j != 0 {
		goto U
	}
	if s < 0 {
		goto V
	}
	cC = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(cC)
	v = s
	bd = aX
W:
	aa = bd - 1
	be = 10
	bf = base.I32_div_u_s(v, be)
	cD = v - bf*be | 48
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(cD)
	if 9 < uint32(v) {
		v = bf
		bd = aa
		goto W
	}
	ab = aa
X:
	w = aX - ab
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ac != 0 {
		goto Y
	}
	ae = w
Z:
	cF = Fn11736(m, l0, ae, 0)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)))
	cH = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	af = ae
	bi = bh
	bj = cH
aa:
	if w != 0 {
		goto ab
	}
ac:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = af
	ag = af
	bl = bk
ad:
	ah = ag + 4
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cI) <= uint32(ah) {
		goto ae
	}
	bn = bl
	bo = ag
af:
	*(*int32)(unsafe.Add(a, uint32(bo+bn)+16)) = 540949792
	cM = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cM)+12)) = ah
	goto Q
U:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	if R == 0 {
		goto ag
	}
	cl = *(*int32)(unsafe.Add(a, uint32(R)+12))
	S = cl + 1
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(S) < uint32(cm) {
		U = S
		a7 = R
		goto ah
	}
	T = S
ai:
	cn = Fn11736(m, l0, T, 0)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = T
	a7 = cp
ah:
	cq = 39
	*(*uint8)(unsafe.Add(a, uint32(U+a7+15))) = uint8(cq)
	cr = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cr)+12)) = U
	cs = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn11738(m, l0, j+16, cs)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	if V == 0 {
		goto aj
	}
	cu = *(*int32)(unsafe.Add(a, uint32(V)+12))
	W = cu + 1
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(W) < uint32(cv) {
		t = W
		a8 = V
		goto ak
	}
	X = W
al:
	cw = Fn11736(m, l0, X, 0)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = X
	a8 = cy
ak:
	cz = 39
	*(*uint8)(unsafe.Add(a, uint32(t+a8+15))) = uint8(cz)
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = t
	ag = t
	bl = a9
	goto ad
ag:
	T = 1
	goto ai
aj:
	X = 1
	goto al
V:
	ba = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(ba)
	u = ba - s
	Y = b + 30
am:
	bb = 10
	bc = base.I32_div_u_s(u, bb)
	cA = u - bc*bb | 48
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(cA)
	Z = Y - 1
	if 9 < uint32(u) {
		u = bc
		Y = Z
		goto am
	}
	cB = 45
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(cB)
	ab = Z
	goto X
Y:
	bg = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ad = bg + w
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ad) < uint32(cE) {
		af = ad
		bi = ac
		bj = bg
		goto aa
	}
	ae = ad
	goto Z
ab:
	base.MemoryCopy(m, bi+bj+16, ab, w)
	goto ac
ae:
	cJ = Fn11736(m, l0, ah, 0)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)))
	cL = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	bn = bm
	bo = cL
	goto af
}
func Fn7214(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var L, aN, c, aO, N, aP, o, O, aQ, B, aR, P, Q, aS, aT, aU int32
	var q, aV, r, l, R, j, aW, S, aX, k, b, aY, T, aZ, U, a0 int32
	var C, a1, a2, a3, a4, V, a5, a6, g, s, W, a7, X, d, Y, a8 int32
	var a9, ba, bb, Z, aa, ab, t, ac, bc, ad, bd, u, ae, be, h, v int32
	var af, ag, ah, bf, bg, n, p, D, ai, aj, bh, bi, ak, bj, bk, al int32
	var E, am, an, bl, w, ao, ap, bm, bn, i, x, aq, bo, ar, as, e int32
	var bp, bq, br, bs, at, au, av, y, aw, bt, ax, bu, z, ay, bv, bw int32
	var F, bx, by, bz, bA, az, bB, aA, bC, A, aB, bD, f, aC, bE, aD int32
	var bF, aE, bG, aF, bH, bI, bJ, bK, aG, bL, aH, bM, bN, bO, aI, bP int32
	var aJ, aK, bQ, G, bR, bS, bT, bU, aL, bV, aM, H, I, J, K, bW int32
	var bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7 int64
	L = 0
	aN = m.G0
	c = aN - 16
	m.G0 = c
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aO != 3 {
		goto f
	}
	o = l0 + 48
	O = 9
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aQ != 7 {
		goto g
	}
	B = l0 - -64
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aR == 4 {
		goto h
	}
	Q = 2
	aS = Fn9548(m, B, c+12, Q)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	if aS == 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = aU
j:
	if uint32(q-33554433) < 4227858431 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(o)))
	l = *(*int32)(unsafe.Add(a, uint32(r)+24))
	R = q >> 31
	j = q ^ R - R
	if j <= l {
		goto l
	}
	k = l0 + 80
	b = j - l
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+89)))
	if aY != 0 {
		goto m
	}
n:
	U = Fn11256(m, j)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = U
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if a1&4 != 0 {
		goto o
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 <= bw {
		A = C
		goto d
	}
	if b <= 0 {
		A = C
		goto d
	}
	F = b
p:
	bx = *(*int32)(unsafe.Add(a, uint32(l1)))
	by = Fn11303(m, bx, k)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto b
	}
	if by == -1 {
		goto q
	}
	aA = F - 1
	if aA != 0 {
		F = aA
		goto p
	}
	bC = *(*int32)(unsafe.Add(a, uint32(o)))
	A = bC
d:
	aB = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if aB != 0 {
		goto r
	}
s:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bQ <= 0 {
		goto a
	}
	if b <= 0 {
		goto a
	}
	G = b
t:
	bR = *(*int32)(unsafe.Add(a, uint32(l1)))
	bS = Fn11303(m, bR, k)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto b
	}
	if bS == -1 {
		goto u
	}
	aM = G - 1
	if aM != 0 {
		G = aM
		goto t
	}
a:
	m.G0 = c + 16
	return
c:
	Fn9525(m, I, J, 0, H, K)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto b
	}
	goto a
f:
	N = 3
	Fn9524(m, N, N)
	a = m.M
	aP = m.ExcPending
	if aP == 0 {
		H = 0
		I = 1
		J = L
		K = L
		goto c
	}
b:
	return
g:
	H = 6
	I = O
	J = 1
	K = o
	goto c
h:
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = P
	q = P
	goto j
i:
	H = 0
	I = O
	J = Q
	K = B
	goto c
k:
	Fn9533(m, 2, 8773159, 0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	goto a
l:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if S&65280 == 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = aX + 1
	goto a
m:
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	aZ = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = aZ + b
	goto n
o:
	a2 = Fn11263(m, U)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	if a2 == -1 {
		goto v
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if a6 < 0 {
		goto w
	}
x:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(h)+20))
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+20))
	if ag != 0 {
		goto y
	}
	w = v
	ao = v
z:
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = w
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = ap
	bm = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = bm + (w - ao)
	bn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bn <= ap {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if b <= 0 {
		goto A
	}
	aq = b & 3
	bo = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ar = bo + x<<4
	if uint32(l-j) <= 4294967292 {
		goto B
	}
	av = ar
C:
	y = av
	aw = aq
D:
	b7 = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(y+8))) = bt
	*(*int64)(unsafe.Add(a, uint32(y))) = b7
	ax = aw - 1
	if ax != 0 {
		y = y + 16
		aw = ax
		goto D
	}
E:
	bu = *(*int32)(unsafe.Add(a, uint32(i)+20))
	z = x + j - l
	ay = bu
F:
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = 0
	bv = *(*int32)(unsafe.Add(a, uint32(i)+24))
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = bv + (z - ay)
	goto a
v:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+89)))
	if a4 == 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	a5 = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = a5 - b
	goto a
w:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if b <= 0 {
		goto G
	}
	W = b & 3
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	X = a7 + s<<4
	if uint32(l-j) <= 4294967292 {
		goto H
	}
	ab = X
I:
	t = ab
	ac = W
J:
	b1 = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(t+8))) = bc
	*(*int64)(unsafe.Add(a, uint32(t))) = b1
	ad = ac - 1
	if ad != 0 {
		t = t + 16
		ac = ad
		goto J
	}
K:
	bd = *(*int32)(unsafe.Add(a, uint32(g)+20))
	u = s + j - l
	ae = bd
L:
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 0
	be = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = be + (u - ae)
	goto x
G:
	u = s
	ae = s
	goto L
H:
	d = X
	Y = b & 2147483644
M:
	bX = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(d+8))) = a8
	*(*int64)(unsafe.Add(a, uint32(d))) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(d+24))) = a9
	*(*int64)(unsafe.Add(a, uint32(d+16))) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(d+40))) = ba
	*(*int64)(unsafe.Add(a, uint32(d+32))) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(d+56))) = bb
	*(*int64)(unsafe.Add(a, uint32(d+48))) = b0
	Z = d - -64
	aa = Y - 4
	if aa != 0 {
		d = Z
		Y = aa
		goto M
	}
	if W == 0 {
		goto K
	}
	ab = Z
	goto I
y:
	ah = 4
	bf = *(*int32)(unsafe.Add(a, uint32(af)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(h)+16))
	n = bf
	p = bg + v<<(uint(ah)%32)
	D = v
	ai = ag << (uint(ah) % 32)
N:
	aj = n + 8
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if bh != 0 {
		goto O
	}
	al = p
	E = D
P:
	am = 16
	an = ai - am
	if an != 0 {
		n = n + am
		p = al
		D = E
		ai = an
		goto N
	}
	bl = *(*int32)(unsafe.Add(a, uint32(h)+20))
	w = E
	ao = bl
	goto z
O:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(n+9))))
	if bi != 0 {
		goto Q
	}
R:
	b2 = *(*int64)(unsafe.Add(a, uint32(n)))
	bk = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = bk
	*(*int64)(unsafe.Add(a, uint32(p))) = b2
	al = p + 16
	E = D + 1
	goto P
Q:
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	bj = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = bj + 1
	goto R
A:
	z = x
	ay = x
	goto F
B:
	as = b & 2147483644
	e = ar
S:
	b3 = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(e+8))) = bp
	*(*int64)(unsafe.Add(a, uint32(e))) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(e+24))) = bq
	*(*int64)(unsafe.Add(a, uint32(e+16))) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	br = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(e+40))) = br
	*(*int64)(unsafe.Add(a, uint32(e+32))) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(e+56))) = bs
	*(*int64)(unsafe.Add(a, uint32(e+48))) = b6
	at = e - -64
	au = as - 4
	if au != 0 {
		as = au
		e = at
		goto S
	}
	if aq == 0 {
		goto E
	}
	av = at
	goto C
q:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+89)))
	if bA == 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	bB = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = bB - F
	goto a
r:
	bD = *(*int32)(unsafe.Add(a, uint32(A)+16))
	f = bD
	aC = aB * 24
T:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if bE == 0 {
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f+20)))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(f+9))))
	if bF != 0 {
		goto U
	}
V:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aD != 0 {
		goto W
	}
	bJ = Fn11303(m, aF, f)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto b
	}
	aG = bJ
X:
	if aG != -1 {
		goto e
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(f+9))))
	if bL != 0 {
		goto Y
	}
Z:
	bN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bN <= 0 {
		goto a
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+89)))
	if bO == 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(k)))
	bP = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = bP - b
	goto a
e:
	aJ = 24
	aK = aC - aJ
	if aK != 0 {
		f = f + aJ
		aC = aK
		goto T
	}
	goto s
U:
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	bG = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = bG + 1
	goto V
W:
	bH = Fn11288(m, aF, aD, f)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto b
	}
	aG = bH
	goto X
Y:
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	bM = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = bM - 1
	goto Z
u:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+89)))
	if bU == 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(k)))
	bV = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = bV - G
	goto a
}
func Fn7544(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bs, aE, i, V, aF, bt, bu, bv, bw, bx, by, E, A, bz, W, bA int32
	var bB, u, bC, v, bD, aG, X, Y, aH, F, aI, w, t, G, g, Z int32
	var d, H, aJ, q, aK, aL, aa, ab, I, aM, aN, aO, B, x, aP, aQ int32
	var n, aR, aS, aT, bE, bF, bG, bH, bI, bJ, bK, bL, r, aU, aV, aW int32
	var ac, o, p, aX, bM, ad, aY, bN, ae, aZ, bO, af, a0, bP, ag, a1 int32
	var bQ, ah, a2, bR, a3, a4, bS, a5, bT, bU, bV, a6, a7, y, a8, bW int32
	var bX, bY, bZ, a9, ba, b0, b1, b2, b3, bb, ai, aj, bc, bd, c, b4 int32
	var s, b5, ak, be, bf, bg, al, b6, l, b, f, am, J, an, b7, K int32
	var bh, ao, ap, bi, aq, L, ar, b8, N, bj, as, at, bk, z, O, bl int32
	var au, P, av, b9, Q, bm, aw, ax, bn, h, e, ca, cb, cc, cd, bo int32
	var bp, ce, cf, cg, ay, az, ch, ci, cj, ck, R, k, j, cl, cm, bq int32
	var br, cn, co, cp, aA, aB, cq, cr, cs, ct, S, aC, aD, T, U, C int32
	var cu, D int32
	bs = m.G0
	aE = 16
	i = bs - aE
	m.G0 = i
	V = l0 + aE
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bt = Fn27941(m, V, 38, aF)
	a = m.M
	if bt == 0 {
		goto z
	}
	if l1 == 0 {
		goto A
	}
	bw = Fn7545(m, l3, 0)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto j
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	E = by
	A = bw
B:
	bz = base.I32_div_u_s(E, int32(5))
	W = E + bz + 2
	if uint32(W) < uint32(E) {
		goto C
	}
	u = Fn9485(m, W&-8+24)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(u))) = 94489280513
	v = l2 & 48
	if l1 != 0 {
		goto D
	}
	if v != 0 {
		goto E
	}
	aG = 22923332
F:
	X = aG
G:
	Y = u + 16
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aH == 0 {
		C = Y
		goto k
	}
	F = aH + V
	aI = 0
	w = Y
	t = V
H:
	G = F - t
	g = Fn27941(m, t, 38, G)
	a = m.M
	if g == 0 {
		goto I
	}
	if g != t {
		goto J
	}
	d = w
K:
	H = F - g
	if H <= 3 {
		goto L
	}
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aJ
	q = g + 1
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if aK == 35 {
		goto M
	}
	aM = 32
	aN = F - q
	if aM <= aN {
		goto N
	}
	aO = aN
O:
	B = Fn27941(m, q, 59, aO)
	a = m.M
	if B == 0 {
		goto a
	}
	if B == q {
		goto a
	}
	x = B - q
	aP = 8
	aQ = 5381
	if uint32(aP) <= uint32(x) {
		goto P
	}
	o = q
	p = aQ
	aX = x
Q:
	switch aX - 1 {
	case 0:
		a3 = o
		a4 = p
		goto n
	case 1:
		ah = o
		a2 = p
		goto o
	case 2:
		ag = o
		a1 = p
		goto p
	case 3:
		af = o
		a0 = p
		goto q
	case 4:
		ae = o
		aZ = p
		goto r
	case 5:
		ad = o
		aY = p
		goto s
	case 6:
		goto R
	default:
		a5 = p
	}
S:
	bT = *(*int32)(unsafe.Add(a, uint32(X)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(X)))
	bV = base.I32_rem_u_s(a5|-2147483648, bU)
	a6 = *(*int32)(unsafe.Add(a, uint32(bT+bV<<2)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if a7 != 0 {
		goto T
	}
U:
	ba = -1
V:
	if ba != -1 {
		goto W
	}
	if aK != 97 {
		goto a
	}
	if v != 32 {
		goto a
	}
	if x != 4 {
		goto a
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if b1 != 112 {
		goto a
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	if b2 != 111 {
		goto a
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if b3 != 115 {
		goto a
	}
	bb = 39
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bb
	l = B
	b = bb
d:
	if base.B2i32(l2&1 == aI)&base.B2i32(b == 39) != 0 {
		goto e
	}
	if base.B2i32(l2&2 == aI)&base.B2i32(b == 34) != 0 {
		goto e
	}
	if A == 0 {
		goto X
	}
	f = -1
	switch A - 1 {
	case 0:
		goto Y
	case 1:
		goto Z
	case 2:
		goto aa
	case 3:
		z = 23011696
		O = 127
		goto f
	case 4:
		goto ab
	case 5:
		goto ac
	case 6:
		goto ad
	case 7:
		goto ae
	case 8, 9, 10:
		goto af
	case 11, 12:
		goto ag
	default:
		e = f
	}
b:
	if e == -1 {
		goto e
	}
	ca = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if ca != 0 {
		goto e
	}
	cb = *(*int32)(unsafe.Add(a, uint32(i)+8))
	switch A - 1 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		goto ah
	default:
		aC = d
	}
t:
	T = aC
	U = l + 1
u:
	if uint32(U) < uint32(F) {
		w = T
		t = U
		goto H
	}
	C = T
k:
	cu = 0
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(cu)
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = C - Y
	D = u
g:
	m.G0 = i + 16
	return D
z:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if bu&64 == 0 {
		bv = *(*int32)(unsafe.Add(a, uint32(l0)))
		*(*int32)(unsafe.Add(a, uint32(l0))) = bv + 1
		D = l0
		goto g
	}
	D = l0
	goto g
A:
	E = aF
	A = 1
	goto B
j:
	return 0
C:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if bA&64 == 0 {
		bB = *(*int32)(unsafe.Add(a, uint32(l0)))
		*(*int32)(unsafe.Add(a, uint32(l0))) = bB + 1
		D = l0
		goto g
	}
	D = l0
	goto g
D:
	bD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>2))+uint32(_consts[14])))
	X = bD
	goto G
E:
	aG = 22923324
	goto F
I:
	if G != 0 {
		goto ai
	}
aj:
	C = G + w
	goto k
ai:
	base.MemoryCopy(m, w, t, G)
	goto aj
J:
	Z = g - t
	if Z != 0 {
		goto ak
	}
al:
	d = Z + w
	goto K
ak:
	base.MemoryCopy(m, w, t, Z)
	goto al
L:
	if H != 0 {
		goto am
	}
an:
	C = d + H
	goto k
am:
	base.MemoryCopy(m, d, g, H)
	goto an
a:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(b6)
	T = d + 1
	U = q
	goto u
v:
	c = Fn27940(m, bc, i+12, bd)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if b5 != 59 {
		goto a
	}
	if 1114112 <= c {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = c
	if l1 == 0 {
		goto ao
	}
ap:
	ak = c - 32
	switch int32(uint32(v)>>4) - 1 {
	case 0, 1:
		goto aq
	case 2:
		goto ar
	default:
	}
	if uint32(ak) < 95 {
		l = s
		b = c
		goto d
	}
	if int32(1)<<(uint(c)%32)&9728 != 0 {
		goto as
	}
	be = 0
at:
	if be != 0 {
		goto h
	}
	if uint32(c-160) < 55136 {
		l = s
		b = c
		goto d
	}
	al = base.B2i32(57343 < c)
w:
	if al == 0 {
		goto a
	}
	if base.B2i32(v == 48)&base.B2i32(c == 13) != 0 {
		goto a
	}
	l = s
	b = c
	goto d
l:
	if 9 < uint32((ai-48)&255) {
		goto a
	}
	bc = aj
	bd = 10
	goto v
M:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	aa = base.B2i32(aL|32 == 120)
	if aa == 0 {
		goto au
	}
	ab = g + 3
	I = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	if aa == 0 {
		ai = I
		aj = ab
		goto l
	}
	if base.B2i32(uint32(I-48) < 10)|base.B2i32(uint32(I|32-97) < 6) == 0 {
		goto a
	}
	if aa == 0 {
		ai = I
		aj = ab
		goto l
	}
	bc = ab
	bd = 16
	goto v
au:
	ai = aL
	aj = g + 2
	goto l
N:
	aO = aM
	goto O
P:
	n = q
	aR = aQ
	aS = x
av:
	aT = 7
	bE = int32(*(*int8)(unsafe.Add(a, uint32(n+aT))))
	bF = int32(*(*int8)(unsafe.Add(a, uint32(n+6))))
	bG = int32(*(*int8)(unsafe.Add(a, uint32(n+5))))
	bH = int32(*(*int8)(unsafe.Add(a, uint32(n+4))))
	bI = int32(*(*int8)(unsafe.Add(a, uint32(n+3))))
	bJ = int32(*(*int8)(unsafe.Add(a, uint32(n+2))))
	bK = int32(*(*int8)(unsafe.Add(a, uint32(n+1))))
	bL = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	r = 33
	aU = bE + (bF+(bG+(bH+(bI+(bJ+(bK+(bL+aR*r)*r)*r)*r)*r)*r)*r)*r
	aV = 8
	aW = n + aV
	ac = aS - aV
	if uint32(aT) < uint32(ac) {
		n = aW
		aR = aU
		aS = ac
		goto av
	}
	o = aW
	p = aU
	aX = ac
	goto Q
n:
	bS = int32(*(*int8)(unsafe.Add(a, uint32(a3))))
	a5 = bS + a4*33
	goto S
o:
	bR = int32(*(*int8)(unsafe.Add(a, uint32(ah))))
	a3 = ah + 1
	a4 = bR + a2*33
	goto n
p:
	bQ = int32(*(*int8)(unsafe.Add(a, uint32(ag))))
	ah = ag + 1
	a2 = bQ + a1*33
	goto o
q:
	bP = int32(*(*int8)(unsafe.Add(a, uint32(af))))
	ag = af + 1
	a1 = bP + a0*33
	goto p
r:
	bO = int32(*(*int8)(unsafe.Add(a, uint32(ae))))
	af = ae + 1
	a0 = bO + aZ*33
	goto q
s:
	bN = int32(*(*int8)(unsafe.Add(a, uint32(ad))))
	ae = ad + 1
	aZ = bN + aY*33
	goto r
R:
	bM = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	ad = o + 1
	aY = bM + p*33
	goto s
T:
	y = a6 + 16
	a8 = a7
aw:
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(y-12))))
	if x != bW {
		goto ax
	}
	bX = Fn27942(m, q, a8, x)
	a = m.M
	if bX == 0 {
		bY = *(*int32)(unsafe.Add(a, uint32(y-8)))
		*(*int32)(unsafe.Add(a, uint32(i+aP))) = bY
		bZ = *(*int32)(unsafe.Add(a, uint32(y-4)))
		*(*int32)(unsafe.Add(a, uint32(i+4))) = bZ
		ba = 0
		goto V
	}
ax:
	a9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if a9 != 0 {
		y = y + 16
		a8 = a9
		goto aw
	}
	goto U
W:
	b0 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	l = B
	b = b0
	goto d
ao:
	if 63 < uint32(c) {
		goto a
	}
	if int64(1)<<(uint(base.I64_extend_i32_u(c))%64)&-5764608364847824897 != 0 {
		goto a
	}
	goto ap
h:
	if v != 48 {
		l = s
		b = c
		goto d
	}
	if c != 13 {
		l = s
		b = c
		goto d
	}
	goto a
aq:
	if uint32(ak) < 55264 {
		l = s
		b = c
		goto d
	}
	if int32(1)<<(uint(c)%32)&9728 != 0 {
		goto ay
	}
	bg = 0
az:
	if bg != 0 {
		goto h
	}
	al = base.B2i32(uint32(c-65536) < 4294967294) & base.B2i32(57343 < c)
	goto w
ar:
	if uint32(ak) < 95 {
		l = s
		b = c
		goto d
	}
	if uint32(c-160) < 55136 {
		goto h
	}
	if base.B2i32(c != 11)&base.B2i32(uint32(c-9) < 5) != 0 {
		goto h
	}
	if c < 57344 {
		goto a
	}
	bf = 65534
	if c&bf == bf {
		goto a
	}
	al = base.B2i32(uint32(c-65008) < 4294967264)
	goto w
as:
	be = base.B2i32(uint32(c) <= 13)
	goto at
ay:
	bg = base.B2i32(uint32(c) <= 13)
	goto az
e:
	aD = l - g
	if aD != 0 {
		goto aA
	}
aB:
	T = d + aD
	U = l
	goto u
i:
	k = R + d
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if j == 0 {
		aC = k
		goto t
	}
	switch A - 1 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		goto x
	default:
	}
	if uint32(j) <= 127 {
		goto x
	}
	if uint32(j) <= 2047 {
		goto aC
	}
	if uint32(j) <= 65535 {
		goto aD
	}
	aA = 63
	aB = 128
	cq = j&aA | aB
	*(*uint8)(unsafe.Add(a, uint32(k)+3)) = uint8(cq)
	cr = int32(uint32(j)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(cr)
	cs = int32(uint32(j)>>6)&aA | aB
	*(*uint8)(unsafe.Add(a, uint32(k)+2)) = uint8(cs)
	ct = int32(uint32(j)>>12)&aA | aB
	*(*uint8)(unsafe.Add(a, uint32(k)+1)) = uint8(ct)
	S = 4
m:
	aC = S + k
	goto t
y:
	R = 1
	goto i
ah:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(cb)
	goto y
aE:
	if uint32(b) <= 2047 {
		goto aF
	}
	if uint32(b) <= 65535 {
		goto aG
	}
	ay = 63
	az = 128
	ch = b&ay | az
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(ch)
	ci = int32(uint32(b)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ci)
	cj = int32(uint32(b)>>6)&ay | az
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(cj)
	ck = int32(uint32(b)>>12)&ay | az
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(ck)
	R = 4
	goto i
X:
	if 128 <= uint32(b) {
		goto aE
	}
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(b)
	goto y
c:
	*(*int32)(unsafe.Add(a, uint32(i+8))) = h
	e = 0
	goto b
af:
	if 93 < uint32(b-32) {
		e = f
		goto b
	}
	h = b
	goto c
ag:
	if b == 92 {
		e = f
		goto b
	}
	if 4294967202 <= uint32(b-126) {
		h = b
		goto c
	}
	e = f
	goto b
f:
	if uint32(b) < 128 {
		h = b
		goto c
	}
	if 65535 < uint32(b) {
		e = f
		goto b
	}
	bl = z + O<<2 - 4
	if uint32(bl) < uint32(z) {
		e = f
		goto b
	}
	au = bl
	P = z
aH:
	av = 2
	b9 = base.I32_div_s((au-P)>>(uint(av)%32), av)
	Q = P + b9<<(uint(av)%32)
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	if b < bm {
		goto aI
	}
	if uint32(b) <= uint32(bm) {
		goto aJ
	}
	aw = au
	ax = Q + 4
aK:
	if uint32(ax) <= uint32(aw) {
		au = aw
		P = ax
		goto aH
	}
	e = f
	goto b
ac:
	z = 23012720
	O = 128
	goto f
ae:
	z = 23012208
	O = 128
	goto f
ad:
	if b == 127 {
		e = f
		goto b
	}
	z = 23011184
	O = 128
	goto f
Z:
	if uint32(b) < 128 {
		h = b
		goto c
	}
	if uint32(b-160) < 96 {
		h = b
		goto c
	}
	if 65535 < uint32(b) {
		e = f
		goto b
	}
	aq = 23011176
	L = 23011072
aL:
	ar = 2
	b8 = base.I32_div_s((aq-L)>>(uint(ar)%32), ar)
	N = L + b8<<(uint(ar)%32)
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	if b < bj {
		goto aM
	}
	if uint32(b) <= uint32(bj) {
		goto aN
	}
	as = aq
	at = N + 4
aO:
	if uint32(at) <= uint32(as) {
		aq = as
		L = at
		goto aL
	}
	e = f
	goto b
aa:
	if uint32(b) < 164 {
		h = b
		goto c
	}
	if uint32(b-191) < 65 {
		h = b
		goto c
	}
	if 65535 < uint32(b) {
		e = f
		goto b
	}
	am = 23011064
	J = 23010960
aP:
	an = 2
	b7 = base.I32_div_s((am-J)>>(uint(an)%32), an)
	K = J + b7<<(uint(an)%32)
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	if b < bh {
		goto aQ
	}
	if uint32(b) <= uint32(bh) {
		goto aR
	}
	ao = am
	ap = K + 4
aS:
	if uint32(ap) <= uint32(ao) {
		am = ao
		J = ap
		goto aP
	}
	e = f
	goto b
ab:
	if uint32(b) < 161 {
		h = b
		goto c
	}
	if b == 173 {
		h = b
		goto c
	}
	if b == 8470 {
		goto aT
	}
	if b == 167 {
		goto aU
	}
	if 94 < uint32(b-1025) {
		e = f
		goto b
	}
	switch b - 1104 {
	case 0, 13:
		e = f
		goto b
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		goto aV
	default:
	}
	if b == 1037 {
		e = f
		goto b
	}
aV:
	h = b - 864
	goto c
Y:
	if uint32(b) <= 255 {
		h = b
		goto c
	}
	e = f
	goto b
aT:
	h = 240
	goto c
aU:
	h = 253
	goto c
aR:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(K)+2)))
	if bi != 0 {
		h = bi
		goto c
	}
	e = f
	goto b
aQ:
	ao = K - 4
	ap = J
	goto aS
aN:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(N)+2)))
	if bk != 0 {
		h = bk
		goto c
	}
	e = f
	goto b
aM:
	as = N - 4
	at = L
	goto aO
aJ:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+2)))
	if bn != 0 {
		h = bn
		goto c
	}
	e = f
	goto b
aI:
	aw = Q - 4
	ax = P
	goto aK
aF:
	cc = b&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(cc)
	cd = int32(uint32(b)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(cd)
	R = 2
	goto i
aG:
	bo = 63
	bp = 128
	ce = b&bo | bp
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(ce)
	cf = int32(uint32(b)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(cf)
	cg = int32(uint32(b)>>6)&bo | bp
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(cg)
	R = 3
	goto i
x:
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(j)
	S = 1
	goto m
aC:
	cl = j&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(k)+1)) = uint8(cl)
	cm = int32(uint32(j)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(cm)
	S = 2
	goto m
aD:
	bq = 63
	br = 128
	cn = j&bq | br
	*(*uint8)(unsafe.Add(a, uint32(k)+2)) = uint8(cn)
	co = int32(uint32(j)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(co)
	cp = int32(uint32(j)>>6)&bq | br
	*(*uint8)(unsafe.Add(a, uint32(k)+1)) = uint8(cp)
	S = 3
	goto m
aA:
	base.MemoryCopy(m, d, g, aD)
	goto aB
}
func Fn8322(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, V, b, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai int32
	var w, x, aj, ak, al, am, y, k, an, l, ao, n, z, ap, aq, A int32
	var ar, as, at, au, av, aw, ax, ay, B, C, az, aA, aB, aC, D, o int32
	var aD, p, aE, q, E, aF, aG, r, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var aP, F, aQ, aR, aS, G, H, g, s, aT, aU, t, I, aV, aW, J int32
	var aX, aY, h, u, i, aZ, e, K, a0, L, a1, v, N, a2, a3, O int32
	var a4, j, a5, a6, a7, a8, a9, ba, P, bb, Q, R, S, bc, d, bd int32
	var be, bf, T, bg, bh, bi, U int32
	var c int64
	f = 0
	V = m.G0
	b = V - 336
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = f
	W = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	X = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(b+164))) = b + 184
	*(*int32)(unsafe.Add(a, uint32(b+160))) = b + 208
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b + 256
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b + 280
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b + 332
	Y = Fn9556(m, W, 9289639, b+144)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		goto e
	}
	Fn9622(m, b+256)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn9622(m, b+184)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	af = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = af
	*(*int32)(unsafe.Add(a, uint32(b+128))) = b + 176
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b + 332
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b + 280
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b + 256
	ag = Fn9556(m, ae, 9051829, b+112)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	av = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = av
	*(*int32)(unsafe.Add(a, uint32(b+96))) = b + 184
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b + 332
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b + 180
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b + 208
	aw = Fn9556(m, au, 9289630, b+80)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aL = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 332
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 180
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b + 176
	aM = Fn9556(m, aK, 9038731, b - -64)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		goto h
	}
	Fn9622(m, b+256)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	Fn9622(m, b+184)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	a8 = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 332
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 172
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b + 168
	a9 = Fn9560(m, a7, 8389318, b+48)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 == -1 {
		goto b
	}
	P = 3
	bb = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+8)))
	if Q == 6 {
		goto i
	}
	R = 2
j:
	if Q == 1 {
		goto k
	}
	S = R
l:
	Fn9532(m, S, 8709414, 0)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
b:
	m.G0 = b + 336
	return
c:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+270)))
	if bd == 1 {
		goto m
	}
	Fn8323(m, d+12, b+256)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	Fn8323(m, d+32, b+184)
	a = m.M
	bi = m.ExcPending
	if bi == 0 {
		U = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(U)+20)) = 6516
		*(*int32)(unsafe.Add(a, uint32(U)+16)) = 6515
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
		goto b
	}
a:
	return
e:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+332))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	d = ab - 280
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = E
	d = D
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = z
	d = y
	goto c
f:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+332))
	w = *(*int32)(unsafe.Add(a, uint32(ai)))
	x = 0
	Fn8924(m, x, 8192, 9182507, x)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, _consts[16]))
	if ak != 0 {
		goto p
	}
	y = w - 280
	k = *(*int32)(unsafe.Add(a, uint32(b)+176))
	an = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if an == 0 {
		d = y
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(w-272)))
	if l == 0 {
		goto q
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+16))
	z = Fn11251(m, n+44, k)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if z != 0 {
		goto o
	}
	aq = *(*int32)(unsafe.Add(a, uint32(n)+4))
	A = 16
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + A
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + A
	Fn9533(m, 3, 8440402, b)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
r:
	Fn9622(m, b+256)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn9622(m, b+184)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
p:
	Fn9622(m, b+256)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn9622(m, b+184)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
q:
	Fn9533(m, 3, 8879028, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto r
g:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+332))
	B = *(*int32)(unsafe.Add(a, uint32(ay)))
	C = 0
	Fn8924(m, C, 8192, 9182507, C)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, _consts[16]))
	if aA != 0 {
		goto s
	}
	D = B - 280
	o = *(*int32)(unsafe.Add(a, uint32(b)+180))
	aD = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if aD == 0 {
		d = D
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(B-272)))
	if p == 0 {
		goto t
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)+16))
	E = Fn11251(m, q+44, o)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if E != 0 {
		goto n
	}
	aG = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o + r
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aG + r
	Fn9533(m, 2, 8440402, b+r)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
u:
	Fn9622(m, b+256)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Fn9622(m, b+184)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
s:
	Fn9622(m, b+256)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn9622(m, b+184)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
t:
	Fn9533(m, 2, 8879028, 0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto u
h:
	Fn9622(m, b+256)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	Fn9622(m, b+184)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	F = 0
	Fn8924(m, F, 8192, 9182507, F)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, _consts[16]))
	if aR != 0 {
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+332))
	G = *(*int32)(unsafe.Add(a, uint32(aS)))
	H = G - 272
	g = *(*int32)(unsafe.Add(a, uint32(H)))
	s = *(*int32)(unsafe.Add(a, uint32(b)+180))
	aT = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if aT != 0 {
		goto v
	}
	h = g
w:
	u = *(*int32)(unsafe.Add(a, uint32(b)+176))
	i = b + 184
	aZ = m.G0
	e = aZ - 16
	m.G0 = e
	K = 1
	a0 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if a0 == 0 {
		j = K
		goto d
	}
	if h == 0 {
		goto x
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)+16))
	N = Fn11251(m, v+44, u)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if N == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	j = K
d:
	m.G0 = e + 16
	if j == 0 {
		goto b
	}
	d = G - 280
	goto c
v:
	if g == 0 {
		goto z
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)+16))
	I = Fn11251(m, t+44, s)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if I == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = I
	aY = *(*int32)(unsafe.Add(a, uint32(H)))
	h = aY
	goto w
z:
	Fn9533(m, 2, 8879028, 0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
A:
	aW = *(*int32)(unsafe.Add(a, uint32(t)+4))
	J = 16
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + J
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aW + J
	Fn9533(m, 2, 8440402, b+32)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto b
x:
	L = 0
	Fn9533(m, 3, 8879028, L)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	j = L
	goto d
y:
	a3 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	O = 16
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = u + O
	*(*int32)(unsafe.Add(a, uint32(e))) = a3 + O
	Fn9533(m, 3, 8440402, e)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	j = 0
	goto d
i:
	R = P
	goto j
k:
	S = P
	goto l
m:
	Fn9622(m, b+256)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	Fn9622(m, b+184)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	T = 0
	Fn11869(m, T, 8753644, T)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8965(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var g, r, c, C, D, E, s, F, G, t, H, I, u, J, K, L int32
	var N, O, P, Q, h, R, v, S, T, d, e, f, i, U, j, V int32
	var w, k, l, n, x, y, z, o, A, p, W, X, Y, Z, aa, ab int32
	var ac, ad, ae, af, ag, ah, ai, aj, ak, B, al, am, b, q int32
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC int64
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int64
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if g == 8 {
		goto g
	}
	c = 0
	switch g - 3 {
	case 0:
		goto h
	case 1:
		goto i
	default:
		d = c
		e = c
		f = c
	case 3:
		goto j
	case 4:
		goto k
	case 7:
		goto l
	case 9:
		goto m
	}
b:
	i = 8
	U = *(*int32)(unsafe.Add(a, _consts[17]))
	j = *(*int32)(unsafe.Add(a, uint32(U)+140))
	if l1 == j {
		b = i
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if V == g {
		goto n
	}
o:
	if g != 8 {
		goto c
	}
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	if aA == 5928236110638960460 {
		b = i
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	if aB != 5783560171632938828 {
		goto c
	}
	b = 64
a:
	*(*int32)(unsafe.Add(a, _consts[18])) = b
	q = 0
d:
	return q
p:
	b = 40
	goto a
q:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	T = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	if S^1819507059|(T^26479) == 0 {
		goto p
	}
	d = c
	e = 1
	f = c
	goto b
l:
	v = 24
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	ax = int64(*(*uint16)(unsafe.Add(a, uint32(l1+v))))
	if aw^5567928276225576780|(ax^20047) == 0 {
		b = v
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	az = int64(*(*uint16)(unsafe.Add(a, uint32(l1+24))))
	if ay^5499837784565174092|(az^18255) != 0 {
		goto r
	}
	b = 40
	goto a
s:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if R != 1937204590 {
		goto t
	}
	b = 56
	goto a
u:
	av = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	if av != 6005344831030120268 {
		goto v
	}
	b = 56
	goto a
w:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if Q != 1818845549 {
		goto s
	}
	b = 16
	goto a
x:
	au = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	if au != 5496996620749197132 {
		goto u
	}
	b = 16
	goto a
y:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+16)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if O^28780|(P^114) != 0 {
		d = c
		e = c
		f = c
		goto b
	}
	b = 48
	goto a
z:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	N = *(*int32)(unsafe.Add(a, uint32(t)))
	if L^1598508876|(N^1380994143) != 0 {
		d = c
		e = c
		f = c
		goto b
	}
	b = 48
	goto a
A:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if K != 1852990827 {
		goto w
	}
	b = 0
	goto a
B:
	at = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	if at != 5643649473072025420 {
		goto x
	}
	b = 0
	goto a
h:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+16)))
	u = l1 + 18
	J = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if I^29798|(J^112) != 0 {
		goto y
	}
	b = 88
	goto a
k:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	t = l1 + 19
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	if G^1598508876|(H^1347700319) != 0 {
		goto z
	}
	b = 88
	goto a
j:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	s = l1 + 20
	F = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	if E^1835360612|(F^28271) != 0 {
		goto q
	}
	b = 24
	goto a
C:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if D != 1852797539 {
		goto A
	}
	b = 72
	goto a
D:
	as = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	if as != 5642819307433316172 {
		goto B
	}
	b = 72
	goto a
g:
	r = 32
	an = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	if an == 5211884408034250572 {
		b = r
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	if ao == 8751735916204352883 {
		b = r
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	if ap != 8532476796144481633 {
		goto D
	}
	b = 80
	goto a
m:
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	ar = int64(*(*uint32)(unsafe.Add(a, uint32(l1+24))))
	if aq^5211884408034250572|(ar^1447645776) != 0 {
		d = c
		e = c
		f = c
		goto b
	}
	b = 80
	goto a
i:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if C != 1752462689 {
		goto C
	}
	b = 32
	goto a
v:
	h = 0
	d = h
	e = h
	f = h
	goto b
t:
	d = c
	e = c
	f = 1
	goto b
r:
	d = 1
	e = c
	f = c
	goto b
n:
	w = 16
	k = 0
	if g == k {
		p = k
		goto e
	}
	l = l1 + w
	n = j + w
	x = g
E:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if y == z {
		goto F
	}
	p = y - z
e:
	if p == 0 {
		b = i
		goto a
	}
	goto o
F:
	o = 1
	A = x - o
	if A != 0 {
		l = l + o
		n = n + o
		x = A
		goto E
	}
	p = k
	goto e
c:
	if f == 0 {
		goto G
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if W == 1885566325 {
		b = 64
		goto a
	}
G:
	if d == 0 {
		goto H
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	aD = int64(*(*uint16)(unsafe.Add(a, uint32(l1+24))))
	if aC^4702689625339547468|(aD^12364) == 0 {
		b = 128
		goto a
	}
H:
	if e == 0 {
		goto I
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(l1+20))))
	if X^1633906540|(Y^12396) == 0 {
		b = 128
		goto a
	}
I:
	if d == 0 {
		goto J
	}
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	aF = int64(*(*uint16)(unsafe.Add(a, uint32(l1+24))))
	if aE^4702689625339547468|(aF^12620) == 0 {
		b = 136
		goto a
	}
J:
	if e == 0 {
		goto K
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(l1+20))))
	if Z^1633906540|(aa^12652) == 0 {
		b = 136
		goto a
	}
K:
	if d == 0 {
		goto L
	}
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	aH = int64(*(*uint16)(unsafe.Add(a, uint32(l1+24))))
	if aG^4702689625339547468|(aH^12876) == 0 {
		b = 144
		goto a
	}
L:
	if e == 0 {
		goto M
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(l1+20))))
	if ab^1633906540|(ac^12908) == 0 {
		b = 144
		goto a
	}
M:
	if d == 0 {
		goto N
	}
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	aJ = int64(*(*uint16)(unsafe.Add(a, uint32(l1+24))))
	if aI^4702689625339547468|(aJ^13132) == 0 {
		b = 152
		goto a
	}
N:
	if e == 0 {
		goto O
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(l1+20))))
	if ad^1633906540|(ae^13164) == 0 {
		b = 152
		goto a
	}
O:
	if d == 0 {
		goto P
	}
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	aL = int64(*(*uint16)(unsafe.Add(a, uint32(l1+24))))
	if aK^4702689625339547468|(aL^13388) == 0 {
		b = 160
		goto a
	}
P:
	if e == 0 {
		goto Q
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(l1+20))))
	if af^1633906540|(ag^13420) == 0 {
		b = 160
		goto a
	}
Q:
	if d == 0 {
		goto R
	}
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	aN = int64(*(*uint16)(unsafe.Add(a, uint32(l1+24))))
	if aM^4702689625339547468|(aN^13644) == 0 {
		b = 168
		goto a
	}
R:
	if e == 0 {
		goto S
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(l1+20))))
	if ah^1633906540|(ai^13676) == 0 {
		b = 168
		goto a
	}
S:
	if d == 0 {
		goto T
	}
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	aP = int64(*(*uint16)(unsafe.Add(a, uint32(l1+24))))
	if aO^4702689625339547468|(aP^13900) == 0 {
		b = 176
		goto a
	}
T:
	if e == 0 {
		goto U
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(l1+20))))
	if aj^1633906540|(ak^13932) == 0 {
		b = 176
		goto a
	}
U:
	if d != 0 {
		goto V
	}
f:
	B = -1
	if e == 0 {
		q = B
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	am = int32(*(*uint16)(unsafe.Add(a, uint32(l1+20))))
	if al^1633906540|(am^14188) != 0 {
		q = B
		goto d
	}
W:
	b = 184
	goto a
V:
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	aR = int64(*(*uint16)(unsafe.Add(a, uint32(l1+24))))
	if aQ^4702689625339547468|(aR^14156) == 0 {
		goto W
	}
	goto f
	goto f
}
func Fn9911(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aI, b, Q, aJ, e, aK, t, aL, aM, u, aN, v, w, aO, R, x int32
	var y, z, S, T, U, A, V, B, C, W, X, aP, Y, l, D, E int32
	var aQ, aR, Z, aS, aa, f, ab, ac, aT, aU, aV, ad, ae, af, aW, F int32
	var G, aX, aY, ag, q, H, aZ, a0, I, a1, a2, ah, J, a3, ai, K int32
	var a4, a5, a6, a7, aj, a8, n, g, o, ak, a9, ba, bb, bc, al, h int32
	var i, am, L, bd, p, N, O, be, bf, an, bg, ao, ap, d, aq, bh int32
	var bi, ar, bj, bk, bl, as, bm, bn, at, r, bo, bp, bq, br, bs, au int32
	var bt, av, bu, bv, bw, bx, aw, by, bz, bA, bB, bC, bD, c, bE, bF int32
	var ax, ay, az, aA, bG, bH, bI, aB, bJ, aC, aD, aE, s, bK, bL, bM int32
	var bN, P, aF, j, k, aG, bO, bP, aH, bQ, bR, bS, bT int32
	var bU, bV, bW int64
	_ = bw
	aI = m.G0
	b = aI - 48
	m.G0 = b
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if aK != 256 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if aL != 64 {
		goto b
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if aM != 6 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aN = *(*int32)(unsafe.Add(a, _consts[17]))
	v = *(*int32)(unsafe.Add(a, uint32(aN)+88))
	if u != v {
		goto n
	}
o:
	C = 25635684
p:
	W = *(*int32)(unsafe.Add(a, uint32(C)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if X&16 != 0 {
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if aP != 0 {
		ae = 0
		goto i
	}
	if X&4194304 == 0 {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(C)))
	if Y != 0 {
		C = Y
		goto p
	}
h:
	l = *(*int32)(unsafe.Add(a, _consts[19]))
	D = *(*int32)(unsafe.Add(a, uint32(l)+64))
	*(*int32)(unsafe.Add(a, uint32(l)+64)) = D + 1
	E = *(*int32)(unsafe.Add(a, _consts[20]))
	if uint32(D) < uint32(E) {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = E << 2
	aR = *(*int32)(unsafe.Add(a, uint32(l)+68))
	Z = Fn9486(m, aR, E*112)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+68)) = Z
	aa = Z
r:
	f = aa + D*28
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 67109048
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = -1
	ab = *(*int32)(unsafe.Add(a, _consts[19]))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+44))
	*(*int32)(unsafe.Add(a, uint32(ab)+44)) = ac + 1
	aT = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aT
	aU = 4
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(aU)
	aV = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aV
	switch l2 {
	case 0, 3:
		goto s
	default:
	}
t:
	af = *(*int32)(unsafe.Add(a, _consts[19]))
	aW = *(*int32)(unsafe.Add(a, uint32(af)+4))
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = aW | 131072
j:
	bA = *(*int32)(unsafe.Add(a, _consts[22]))
	if uint32(bA) < uint32(b) {
		goto u
	}
	Fn9876(m)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	F = *(*int32)(unsafe.Add(a, _consts[23]))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if base.B2i32(4 <= uint32(G-512))&base.B2i32(2 < uint32(G-768)) == 0 {
		goto v
	}
w:
	ag = G
	q = e
x:
	H = ag & 65535
	if H != 512 {
		goto y
	}
	aw = *(*int32)(unsafe.Add(a, uint32(q)+8))
	by = int32(*(*uint16)(unsafe.Add(a, uint32(aw))))
	ag = by
	q = aw
	goto x
n:
	w = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if w != aO {
		goto b
	}
	R = 16
	x = 0
	if w == x {
		B = x
		goto k
	}
	y = u + R
	z = v + R
	S = w
z:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if T == U {
		goto A
	}
	B = T - U
k:
	if B != 0 {
		goto b
	}
	goto o
A:
	A = 1
	V = S - A
	if V != 0 {
		y = y + A
		z = z + A
		S = V
		goto z
	}
	B = x
	goto k
i:
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(ae)
	goto t
q:
	aQ = *(*int32)(unsafe.Add(a, uint32(l)+68))
	aa = aQ
	goto r
a:
	return 0
s:
	ad = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+27)) = uint8(ad)
	ae = ad
	goto i
v:
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	aY = aX | 32768
	*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(aY)
	goto w
B:
	Fn11865(m, 64, 8434652, 0)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	if base.B2i32(H != 257)&base.B2i32(H != 517) == 0 {
		goto C
	}
D:
	I = Fn9919(m, b+24, e, l2, 0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if I == 0 {
		goto d
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+24)))
	ah = a2 - 84
	if 12 < uint32(ah) {
		goto d
	}
	if int32(1)<<(uint(ah)%32)&4617 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = 3
d:
	if l2 == 3 {
		goto e
	}
	if l2&3 == 0 {
		goto e
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if uint32(J-768) < 3 {
		goto l
	}
	if J == 550 {
		goto l
	}
	if J != 516 {
		goto e
	}
l:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if a3 != 4 {
		goto B
	}
	ai = 0
	K = Fn9860(m, ai, 156, b+24, ai)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = 4
	*(*uint8)(unsafe.Add(a, uint32(K)+27)) = uint8(a5)
	a6 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = a6
e:
	if aJ&65535 != 514 {
		goto j
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if a7 != 2 {
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, _consts[24]))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	n = *(*int32)(unsafe.Add(a, _consts[23]))
	if uint32(n) <= uint32(F) {
		goto f
	}
	g = n*28 + aj - 24
	o = n
	ak = a8
E:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(g+23))))
	if a9 != 2 {
		h = o
		goto g
	}
	ba = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if ba != ak {
		h = o
		goto g
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(g+21))))
	if bb != 2 {
		goto F
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	al = o - 1
	if uint32(F) < uint32(al) {
		g = g - 28
		o = al
		ak = bc
		goto E
	}
	h = F
g:
	if uint32(n) <= uint32(h) {
		goto f
	}
	i = aj + h*28
	am = n - h
G:
	L = i + 24
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if bd != 0 {
		goto H
	}
I:
	as = am - 1
	if as != 0 {
		i = i + 28
		am = as
		goto G
	}
f:
	bm = *(*int32)(unsafe.Add(a, _consts[19]))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+64))
	*(*int32)(unsafe.Add(a, uint32(b))) = bn
	at = 0
	r = Fn9860(m, at, 198, b+24, at)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(r)+25)))
	if bp != 1 {
		goto m
	}
	bq = *(*int32)(unsafe.Add(a, _consts[19]))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+124))
	bs = *(*int32)(unsafe.Add(a, uint32(r)+4))
	au = br + bs<<4
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(au)+9)))
	if bt == 0 {
		goto m
	}
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	bu = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = bu + 1
m:
	if l2 == 3 {
		goto J
	}
K:
	bw = Fn11746(m, 25635944, b)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto j
C:
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(q)+2)))
	a0 = aZ | 32768
	*(*uint16)(unsafe.Add(a, uint32(q)+2)) = uint16(a0)
	goto D
F:
	h = o - 1
	goto g
H:
	p = *(*int32)(unsafe.Add(a, _consts[19]))
	N = *(*int32)(unsafe.Add(a, uint32(p)+64))
	*(*int32)(unsafe.Add(a, uint32(p)+64)) = N + 1
	O = *(*int32)(unsafe.Add(a, _consts[20]))
	if uint32(N) < uint32(O) {
		goto L
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = O << 2
	bf = *(*int32)(unsafe.Add(a, uint32(p)+68))
	an = Fn9486(m, bf, O*112)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+68)) = an
	ao = an
M:
	ap = 28
	d = ao + N*ap
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 4294967295
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aq
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = -1
	bh = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bi
	ar = i + 16
	bU = *(*int64)(unsafe.Add(a, uint32(ar)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(d))) = bW
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(aq)
	bj = *(*int32)(unsafe.Add(a, _consts[19]))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+68))
	bl = base.I32_div_s(d-bk, ap)
	*(*int32)(unsafe.Add(a, uint32(ar))) = bl
	goto I
L:
	be = *(*int32)(unsafe.Add(a, uint32(p)+68))
	ao = be
	goto M
J:
	bv = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = bv | 4
	goto K
u:
	bB = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn9904(m, b, Q)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	Fn9905(m, bB, b, Q)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	c = Fn9921(m, l0, 82, b+24, b)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if bF == 1 {
		goto N
	}
O:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if j == 173 {
		goto P
	}
	k = 3
Q:
	switch l2 - 1 {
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
	aG = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aG)
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(aG)
c:
	m.G0 = b + 48
	return c
N:
	ax = *(*int32)(unsafe.Add(a, _consts[19]))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+124))
	az = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aA = ay + az<<4
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+8)))
	if bG != 6 {
		goto W
	}
	aC = ax
	aD = ay
	aE = az
X:
	s = *(*int32)(unsafe.Add(a, uint32(aD+aE<<4)))
	bK = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if bK == 0 {
		goto Y
	}
	P = aC
Z:
	aF = *(*int32)(unsafe.Add(a, uint32(P)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aF
	*(*int32)(unsafe.Add(a, uint32(P)+56)) = aF + 12
	goto O
W:
	Fn11638(m, aA)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aB = *(*int32)(unsafe.Add(a, _consts[19]))
	bJ = *(*int32)(unsafe.Add(a, uint32(aB)+124))
	aC = aB
	aD = bJ
	aE = bI
	goto X
Y:
	bL = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bM = Fn11766(m, s+16, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = bM
	bN = *(*int32)(unsafe.Add(a, _consts[19]))
	P = bN
	goto Z
P:
	k = 1
	goto Q
V:
	bS = k*5 + j
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(bS)
	goto c
U:
	bR = k<<2 + j
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(bR)
	goto c
T:
	aH = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aH)
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(aH)
	bQ = k*3 + j
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(bQ)
	goto c
S:
	bP = k<<1 + j
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(bP)
	goto c
R:
	bO = j + k
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(bO)
	goto c
}
func Fn11359(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var au, b, y, p, z, av, A, q, B, j, k, aw, C, ax, ay, D int32
	var r, E, s, l, c, F, az, aA, d, e, aB, aC, G, H, n, I int32
	var J, K, L, N, O, aD, t, P, Q, R, aE, aF, aG, S, T, U int32
	var V, W, X, aH, aI, aJ, aK, aL, u, aM, f, aN, aO, Y, v, aP int32
	var Z, aQ, aa, aR, aS, w, ab, aT, ac, ad, ae, af, aU, aV, aW, aX int32
	var aY, aZ, a0, a1, a2, a3, x, a4, a5, o, a6, a7, a8, a9, g, ba int32
	var bb, h, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, ag, ah, bm, i int32
	var bn, bo, bp, bq, br, bs, bt, ai, bu, aj, bv, bw, bx, by, bz, bA int32
	var bB, bC, bD, ak, al, bE, bF, bG, am, an, bH, bI, bJ, ao, ap, aq int32
	var bK, bL, bM, ar, as, at, bN, bO, bP, bQ, bR int32
	var bS, bT int64
	_ = bd
	au = m.G0
	b = au - 160
	m.G0 = b
	y = l2 + 88
	p = *(*int32)(unsafe.Add(a, uint32(y)+16))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int32)(unsafe.Add(a, uint32(y)+12))
	A = *(*int32)(unsafe.Add(a, uint32(p+(z|av)<<2)))
	if A == -1 {
		goto o
	}
	q = A + p
	B = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if B == l1 {
		s = q
		goto f
	}
	j = q
	k = B
p:
	aw = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if aw != z {
		goto b
	}
	if k == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if C != ax {
		goto b
	}
	ay = Fn27942(m, k+16, l1+16, C)
	a = m.M
	if ay == 0 {
		s = j
		goto f
	}
b:
	D = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if D == -1 {
		goto q
	}
	r = D + p
	E = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if E != l1 {
		j = r
		k = E
		goto p
	}
	s = r
f:
	l = s
g:
	if l != 0 {
		goto r
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if bi == 0 {
		goto h
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l2)+280))
	*(*int32)(unsafe.Add(a, uint32(l2)+280)) = bj + 1
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if bk&64 == 0 {
		goto h
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = bl | 16
h:
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+108))
	*(*int32)(unsafe.Add(a, uint32(l2)+108)) = ag + 1
	ah = ag * 24
	bm = *(*int32)(unsafe.Add(a, uint32(l2)+104))
	i = ah + bm
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(i))) = l0
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if bn&64 != 0 {
		goto s
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l2)+96))
	*(*int32)(unsafe.Add(a, uint32(l2)+96)) = bo & -17
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if bp&64 == 0 {
		goto t
	}
u:
	br = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if br == 0 {
		bs = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		bt = Fn11766(m, l1+16, bs)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bt
	}
s:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = l1
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ai
	bu = *(*int32)(unsafe.Add(a, uint32(l2)+100))
	aj = (ai | bu) << 2
	bv = *(*int32)(unsafe.Add(a, uint32(l2)+104))
	bw = *(*int32)(unsafe.Add(a, uint32(aj+bv)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(l2)+104))
	*(*int32)(unsafe.Add(a, uint32(bx+aj))) = ah
	by = *(*int32)(unsafe.Add(a, uint32(l2)+112))
	*(*int32)(unsafe.Add(a, uint32(l2)+112)) = by + 1
c:
	m.G0 = b + 160
	return
v:
	bO = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bO
	Fn11865(m, 64, 9032831, b+32)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bL = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ar = d & 1
	if ar != 0 {
		goto x
	}
	as = 8604886
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = bL
	if ar != 0 {
		goto z
	}
	at = 8905830
A:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = at
	Fn11865(m, 64, 8562554, b)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bI = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if t != 0 {
		goto C
	}
	ao = 9355702
D:
	*(*int32)(unsafe.Add(a, uint32(b - -64))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bI
	if d&2048 != 0 {
		goto E
	}
	ap = 8898061
F:
	if d&4096 != 0 {
		goto G
	}
	aq = ap
H:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aq
	Fn11865(m, 64, 8562611, b+48)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	bF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b+100))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+96))) = bG
	if K != 0 {
		goto J
	}
	am = 8401747
K:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bF
	if L != 0 {
		goto L
	}
	an = 8401747
M:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = an
	Fn11865(m, 64, 9032049, b+80)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	bC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b+132))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+128))) = bD
	if I != 0 {
		goto O
	}
	ak = 9293275
P:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bC
	if H != 0 {
		goto Q
	}
	al = 9293275
R:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = al
	Fn11865(m, 64, 9031007, b+112)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bA
	Fn11865(m, 64, 9031587, b+144)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	l = 0
	goto g
q:
	l = 0
	goto g
r:
	c = *(*int32)(unsafe.Add(a, uint32(l)))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if F&12 != 0 {
		goto T
	}
	d = F
U:
	if d&32 != 0 {
		goto S
	}
	if d&4 != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aB&1 == 0 {
		goto V
	}
W:
	G = 16
	H = d & G
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = n & G
	if H != I {
		goto N
	}
	J = 128
	K = n & J
	L = d & J
	if base.B2i32(d&64 == 0)&base.B2i32(K != L) != 0 {
		goto I
	}
	N = n & 7168
	if N == 0 {
		goto i
	}
	if d&512 == 0 {
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if O == 0 {
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if aD == 0 {
		goto i
	}
j:
	t = d & 7168
	if d&3 == 1 {
		goto X
	}
	P = 2048
Y:
	if t != 0 {
		goto Z
	}
	Q = P
aa:
	if uint32(Q) < uint32(N) {
		goto B
	}
i:
	if uint32(d&3) < uint32(n&7) {
		goto w
	}
	if d&528 == 0 {
		goto ab
	}
ac:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if aZ == 0 {
		goto ad
	}
ae:
	Fn11363(m, l2, l0, c, 0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	Fn11363(m, l2, l0, c, 1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
af:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if a3&2 == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if x == 0 {
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if a4 == 0 {
		o = 1
		goto k
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if a5 != 0 {
		goto d
	}
	o = 2
k:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if a6&33554431 != 0 {
		goto ag
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if bf&33554431 != 0 {
		goto v
	}
l:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bg != l2 {
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bh & -268435457
	goto c
T:
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = az | 8
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = aA
	goto U
V:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aC
	goto W
X:
	P = 1024
	goto Y
Z:
	Q = t
	goto aa
ab:
	R = 0
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if aE != 0 {
		f = R
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if aF == 0 {
		f = R
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if aG != -1 {
		f = 1
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	T = 1
	U = S + T
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = U
	V = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = S<<(uint(V)%32) + 32
	W = U << (uint(V) % 32)
	X = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if aH == T {
		goto ah
	}
	aK = Fn9486(m, X, W)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	u = aK
ai:
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = u
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(u+(aM-32)&-16)+8)) = 4294967296
	f = 1
e:
	aN = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = aO - 32
	v = aN + Y&-16
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(v)+9)))
	if aP == 0 {
		goto m
	}
	Z = *(*int32)(unsafe.Add(a, uint32(v)))
	aQ = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = aQ - 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	if aa != 0 {
		goto m
	}
	aR = *(*int32)(unsafe.Add(a, uint32(v)))
	Fn11795(m, aR)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
m:
	w = int32(uint32(Y) >> 4)
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if ab != -1 {
		goto aj
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(aV+w<<4)+8)) = base.B2i32(aW&33554431 == 0)
	if f != 0 {
		goto n
	}
ak:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aX
n:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aY & -513
	goto ac
ah:
	aI = Fn9492(m, X, W)
	a = m.M
	aJ = m.ExcPending
	if aJ == 0 {
		u = aI
		goto ai
	}
a:
	return
aj:
	if f == 0 {
		ac = *(*int32)(unsafe.Add(a, uint32(l2)+32))
		ad = ac + w<<4
		ae = (ab - 32) & -16
		af = ac + ae
		bS = *(*int64)(unsafe.Add(a, uint32(af)+8))
		*(*int64)(unsafe.Add(a, uint32(ad)+8)) = bS
		bT = *(*int64)(unsafe.Add(a, uint32(af)))
		*(*int64)(unsafe.Add(a, uint32(ad))) = bT
		aU = *(*int32)(unsafe.Add(a, uint32(l2)+32))
		*(*int32)(unsafe.Add(a, uint32(aU+ae)+8)) = 0
		goto ak
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	*(*int32)(unsafe.Add(a, uint32(aT+w<<4)+8)) = 0
	goto n
ad:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if a0 == 0 {
		goto af
	}
	goto ae
d:
	o = 0
	goto k
ag:
	a7 = Fn11364(m, l0, c, o, 1, 0)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 != -1 {
		goto l
	}
	a9 = m.G0
	g = a9 - 16
	m.G0 = g
	ba = Fn11370(m, l2)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	h = Fn9474(m)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(h))) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	bd = Fn11300(m, ba, g)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	m.G0 = g + 16
	goto l
t:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bq + 1
	goto u
O:
	ak = 9293279
	goto P
Q:
	al = 9293279
	goto R
J:
	am = 8401870
	goto K
L:
	an = 8401870
	goto M
C:
	ao = 8604886
	goto D
E:
	ap = 9229852
	goto F
G:
	aq = 9229839
	goto H
x:
	as = 9355702
	goto y
z:
	at = 8968932
	goto A
}
func Fn11395(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ar, b, y, as, z, at, au, c, A, av, B, aw, ax, d, C, ay int32
	var D, az, aA, e, E, aB, F, aC, aD, f, G, aE, H, aF, aG, g int32
	var I, aH, J, aI, aJ, h, K, aK, L, aL, aM, i, N, aN, O, aO int32
	var aP, j, P, aQ, Q, aR, aS, k, R, aT, S, aU, aV, l, T, aW int32
	var U, aX, aY, n, V, aZ, W, a0, a1, o, X, a2, Y, a3, a4, p int32
	var Z, a5, aa, a6, a7, q, ab, a8, ac, a9, ba, r, ad, bb, ae, bc int32
	var bd, s, af, be, ag, bf, bg, t, ah, bh, ai, bi, bj, u, aj, bk int32
	var ak, bl, bm, v, al, bn, am, bo, bp, w, an, bq, ao, br, bs, x int32
	var ap, bt, aq, bu int32
	switch l0 - 4 {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	case 3:
		goto f
	case 4:
		goto g
	case 5:
		goto h
	case 6:
		goto i
	default:
	case 8:
		goto j
	case 11:
		goto k
	case 12:
		goto l
	case 13:
		goto m
	case 44:
		goto n
	case 45:
		goto o
	case 46:
		goto p
	case 47:
		goto q
	case 48:
		goto r
	case 49:
		goto s
	case 50:
		goto t
	case 51:
		goto u
	case 52:
		goto v
	case 53:
		goto w
	case 54:
		goto x
	}
a:
	return
x:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if bs != 6 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if ap&64 != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(x)))
	aq = bt - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = aq
	if aq != 0 {
		goto a
	}
	if ap&128 != 0 {
		goto y
	}
	Fn9438(m, x)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto b
	}
	goto a
w:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if bp != 6 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if an&64 != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(w)))
	ao = bq - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = ao
	if ao != 0 {
		goto a
	}
	if an&128 != 0 {
		goto z
	}
	Fn9438(m, w)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto b
	}
	return
v:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if bm != 6 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if al&64 != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(v)))
	am = bn - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = am
	if am != 0 {
		goto a
	}
	if al&128 != 0 {
		goto A
	}
	Fn9438(m, v)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto b
	}
	return
u:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if bj != 6 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if aj&64 != 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(u)))
	ak = bk - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = ak
	if ak != 0 {
		goto a
	}
	if aj&128 != 0 {
		goto B
	}
	Fn9438(m, u)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	return
t:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if bg != 6 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if ah&64 != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(t)))
	ai = bh - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = ai
	if ai != 0 {
		goto a
	}
	if ah&128 != 0 {
		goto C
	}
	Fn9438(m, t)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	return
s:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if bd != 6 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if af&64 != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(s)))
	ag = be - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = ag
	if ag != 0 {
		goto a
	}
	if af&128 != 0 {
		goto D
	}
	Fn9438(m, s)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	return
r:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ba != 6 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if ad&64 != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(r)))
	ae = bb - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = ae
	if ae != 0 {
		goto a
	}
	if ad&128 != 0 {
		goto E
	}
	Fn9438(m, r)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	return
q:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if a7 != 6 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if ab&64 != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(q)))
	ac = a8 - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = ac
	if ac != 0 {
		goto a
	}
	if ab&128 != 0 {
		goto F
	}
	Fn9438(m, q)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	return
p:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if a4 != 6 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if Z&64 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(p)))
	aa = a5 - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = aa
	if aa != 0 {
		goto a
	}
	if Z&128 != 0 {
		goto G
	}
	Fn9438(m, p)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	return
o:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if a1 != 6 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if X&64 != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(o)))
	Y = a2 - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = Y
	if Y != 0 {
		goto a
	}
	if X&128 != 0 {
		goto H
	}
	Fn9438(m, o)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	return
n:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aY != 6 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if V&64 != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(n)))
	W = aZ - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = W
	if W != 0 {
		goto a
	}
	if V&128 != 0 {
		goto I
	}
	Fn9438(m, n)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	return
m:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aV != 6 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if T&64 != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l)))
	U = aW - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto a
	}
	if T&128 != 0 {
		goto J
	}
	Fn9438(m, l)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	return
l:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aS != 6 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if R&64 != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(k)))
	S = aT - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = S
	if S != 0 {
		goto a
	}
	if R&128 != 0 {
		goto K
	}
	Fn9438(m, k)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	return
k:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aP != 6 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if P&64 != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	Q = aQ - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = Q
	if Q != 0 {
		goto a
	}
	if P&128 != 0 {
		goto L
	}
	Fn9438(m, j)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	return
j:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aM != 6 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if N&64 != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(i)))
	O = aN - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	if O != 0 {
		goto a
	}
	if N&128 != 0 {
		goto M
	}
	Fn9438(m, i)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	return
i:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aJ != 6 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if K&64 != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	L = aK - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	if L != 0 {
		goto a
	}
	if K&128 != 0 {
		goto N
	}
	Fn9438(m, h)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	return
h:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aG != 6 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if I&64 != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	J = aH - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	if J != 0 {
		goto a
	}
	if I&128 != 0 {
		goto O
	}
	Fn9438(m, g)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	return
g:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aD != 6 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if G&64 != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	H = aE - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	if H != 0 {
		goto a
	}
	if G&128 != 0 {
		goto P
	}
	Fn9438(m, f)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	return
f:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aA != 6 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if E&64 != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	F = aB - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		goto a
	}
	if E&128 != 0 {
		goto Q
	}
	Fn9438(m, e)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	return
e:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ax != 6 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if C&64 != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	D = ay - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		goto a
	}
	if C&128 != 0 {
		goto R
	}
	Fn9438(m, d)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	return
d:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if au != 6 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if A&64 != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	B = av - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		goto a
	}
	if A&128 != 0 {
		goto S
	}
	Fn9438(m, c)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	return
c:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ar != 6 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if y&64 != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	z = as - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	if z != 0 {
		goto a
	}
	if y&128 != 0 {
		goto T
	}
	Fn9438(m, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	return
T:
	Fn27978(m, b)
	a = m.M
	return
b:
	return
S:
	Fn27978(m, c)
	a = m.M
	return
R:
	Fn27978(m, d)
	a = m.M
	return
Q:
	Fn27978(m, e)
	a = m.M
	return
P:
	Fn27978(m, f)
	a = m.M
	return
O:
	Fn27978(m, g)
	a = m.M
	return
N:
	Fn27978(m, h)
	a = m.M
	return
M:
	Fn27978(m, i)
	a = m.M
	return
L:
	Fn27978(m, j)
	a = m.M
	return
K:
	Fn27978(m, k)
	a = m.M
	return
J:
	Fn27978(m, l)
	a = m.M
	return
I:
	Fn27978(m, n)
	a = m.M
	return
H:
	Fn27978(m, o)
	a = m.M
	return
G:
	Fn27978(m, p)
	a = m.M
	return
F:
	Fn27978(m, q)
	a = m.M
	return
E:
	Fn27978(m, r)
	a = m.M
	return
D:
	Fn27978(m, s)
	a = m.M
	return
C:
	Fn27978(m, t)
	a = m.M
	return
B:
	Fn27978(m, u)
	a = m.M
	return
A:
	Fn27978(m, v)
	a = m.M
	return
z:
	Fn27978(m, w)
	a = m.M
	return
y:
	Fn27978(m, x)
	a = m.M
	return
}
func Fn11721(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32) int32 {
	a := m.M
	var F, a7, b, G, a8, H, a9, ba, I, bb, bc, bd, ak, J, K, L int32
	var al, am, an, N, ao, O, ap, be, aq, bf, bg, bh, bi, bj, bk, P int32
	var o, p, d, f, Q, R, S, ar, bl, bm, bn, bo, bp, bq, as, br int32
	var T, U, bs, at, bt, bu, bv, bw, bx, by, bz, bA, au, bB, av, aw int32
	var ax, bC, ay, bD, bE, bF, g, bG, V, az, aA, bH, aB, aC, bI, bJ int32
	var bK, aD, c, bL, aE, bM, aF, bN, bO, bP, bQ, bR, q, bS, bT, bU int32
	var bV, bW, bX, bY, bZ, b0, aG, b1, b2, b3, W, aH, b4, b5, h, r int32
	var s, b6, X, aI, Y, Z, aJ, aK, b7, aa, aL, aM, ab, aN, ac, ad int32
	var aO, aP, b8, ae, aQ, k, aR, b9, t, l, aS, u, ca, aT, aU, af int32
	var i, cb, ag, cc, v, cd, aV, ce, aW, cf, cg, ch, ci, cj, ck, ah int32
	var cl, cm, n, aX, ai, w, cn, co, cp, cq, cr, cs, ct, cu, cv, cw int32
	var x, cx, y, cy, cz, cA, cB, cC, cD, cE, z, cF, cG, aY, cH, aZ int32
	var cI, A, cJ, cK, a0, cL, cM, a1, a2, cN, cO, cP, cQ, cR, cS, cT int32
	var cU, cV, cW, a3, cX, cY, cZ, c0, e, c1, c2, a4, c3, c4, c5, c6 int32
	var c7, B, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl int32
	var dm, C, dn, do, dp, dq, dr, ds, dt, du, a5, dv, dw, D, dx, dy int32
	var dz, dA, dB, dC, E, dD, dE, a6, dF, dG, dH, dI, j, dJ, dK, dL int32
	var dM, dN, dO, dP, aj int32
	var dQ, dR int64
	_, _ = ca, cc
	F = 0
	a7 = m.G0
	b = a7 - 32
	m.G0 = b
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a8 = *(*int32)(unsafe.Add(a, _consts[17]))
	H = *(*int32)(unsafe.Add(a, uint32(a8)+316))
	if G == H {
		goto r
	}
	I = *(*int32)(unsafe.Add(a, uint32(G)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if I != bb {
		goto s
	}
	ak = 16
	J = 0
	if I == J {
		O = J
		goto i
	}
	K = G + ak
	L = H + ak
	al = I
t:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if am == an {
		goto u
	}
	O = am - an
i:
	ap = Fn9674(m, 128)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if O != 0 {
		P = F
		o = ap
		goto j
	}
	aq = ap
v:
	bf = *(*int32)(unsafe.Add(a, _consts[17]))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+316))
	bh = Fn9663(m, bg)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = Fn9678(m, aq, bh)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	P = 1
	o = bj
j:
	if l2 != 0 {
		goto w
	}
	ai = o
x:
	if l4 != 0 {
		goto y
	}
	x = ai
z:
	if l6 == 0 {
		e = x
		goto k
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if cx&64 != 0 {
		goto A
	}
	if l10 == 0 {
		e = x
		goto k
	}
	cE = *(*int32)(unsafe.Add(a, _consts[17]))
	z = *(*int32)(unsafe.Add(a, uint32(cE)+312))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if cF&64 == 0 {
		goto B
	}
C:
	aY = Fn9663(m, z)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	aZ = 0
	*(*uint16)(unsafe.Add(a, uint32(aY)+2)) = uint16(aZ)
	cI = *(*int32)(unsafe.Add(a, _consts[17]))
	A = *(*int32)(unsafe.Add(a, uint32(cI)+324))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if cJ&64 == aZ {
		goto D
	}
E:
	a0 = Fn9663(m, A)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	cM = 0
	*(*uint16)(unsafe.Add(a, uint32(a0)+2)) = uint16(cM)
	a1 = 516
	a2 = 128
	cN = Fn9674(m, a2)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	cP = Fn9667(m, a1, aY, cN)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	cR = Fn9664(m, l7)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	cT = Fn9676(m, a2, cP, cR)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	cV = Fn9667(m, a1, a0, cT)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	a3 = cV
F:
	cX = Fn9666(m, 258, a3)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	cZ = Fn9678(m, x, cX)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	e = cZ
k:
	if P != 0 {
		goto G
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if c7&64 != 0 {
		goto H
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if dg == 8 {
		goto I
	}
	if l8 != 0 {
		goto J
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	if dD&64 == 0 {
		goto K
	}
L:
	a6 = Fn9663(m, E)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	dG = 0
	*(*uint16)(unsafe.Add(a, uint32(a6)+2)) = uint16(dG)
	dH = Fn9667(m, 516, a6, e)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	j = dH
e:
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(l9)+5)))
	if dJ&64 != 0 {
		goto M
	}
	dM = Fn9666(m, 278, j)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	dO = Fn9678(m, l11, dM)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	aj = dO
l:
	m.G0 = b + 32
	return aj
r:
	a9 = Fn9674(m, 128)
	a = m.M
	ba = m.ExcPending
	if ba == 0 {
		aq = a9
		goto v
	}
a:
	return 0
s:
	bc = Fn9674(m, 128)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	P = F
	o = bc
	goto j
u:
	N = 1
	ao = al - N
	if ao != 0 {
		K = K + N
		L = L + N
		al = ao
		goto t
	}
	O = J
	goto i
w:
	p = l3
	d = 0
	f = o
	Q = l5 + 12
	R = 24
	S = F
N:
	ar = p + 8
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if bl == 0 {
		goto O
	}
	if 31 < uint32(d) {
		goto m
	}
	if int32(1)<<(uint(d)%32)&l12 == 0 {
		goto m
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dQ
	bA = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bA
	au = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(au) <= uint32(d) {
		goto P
	}
	av = d
Q:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if aw == 0 {
		goto f
	}
	ax = aw + av*20
	bC = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	if bC&33554431 == 0 {
		goto f
	}
	ay = ax + 4
	bD = Fn10068(m, ay, b+16)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bD != 0 {
		goto f
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dR = *(*int64)(unsafe.Add(a, uint32(ay)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dR
	g = Fn9847(m, b+8, bF)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	V = b + 16
	az = int32(*(*uint8)(unsafe.Add(a, uint32(V)+8)))
	if az == 10 {
		goto R
	}
	aB = V
	aC = az
S:
	switch aC&255 - 2 {
	case 0:
		goto T
	case 1:
		goto U
	case 2:
		goto V
	case 3:
		goto W
	case 4:
		goto X
	case 5:
		goto Y
	case 6:
		goto Z
	case 7:
		goto aa
	case 8, 9, 13, 15:
		goto ab
	case 10:
		goto ac
	case 11:
		goto ad
	case 12:
		goto ae
	case 14:
		goto af
	case 16:
		goto ag
	case 17:
		goto ah
	default:
		aD = 8710061
	}
ai:
	c = aD
b:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 16
	Fn9537(m, l1, d+1, 8679553, b)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aE&64 != 0 {
		goto c
	}
	bM = *(*int32)(unsafe.Add(a, uint32(g)))
	aF = bM - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	if aF != 0 {
		goto c
	}
	if aE&128 != 0 {
		goto aj
	}
	Fn9438(m, g)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
c:
	Fn9684(m, f)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	aG = 0
	Fn9684(m, aG)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	aj = aG
	goto l
ak:
	ai = n
	goto x
g:
	aX = d + 1
	if l2 != aX {
		p = p + 16
		d = aX
		f = n
		Q = Q + 4
		R = R + 28
		S = S + 20
		goto N
	}
	goto ak
h:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if b2 == 11 {
		goto al
	}
	cj = Fn9662(m, b+16)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	ah = cj
n:
	cl = Fn9678(m, f, ah)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	n = cl
	goto g
O:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if uint32(d) < uint32(bm) {
		goto am
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if bp == 2 {
		goto an
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if bu&4 != 0 {
		goto o
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bw = Fn9660(m, b+16, bv+S)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if bw == 0 {
		goto h
	}
o:
	by = *(*int32)(unsafe.Add(a, _consts[26]))
	Fn9535(m, by, l1, d+1, 8640641)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto c
am:
	bn = *(*int32)(unsafe.Add(a, _consts[26]))
	Fn9535(m, bn, l1, d+1, 8914061)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto c
an:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	as = bq + R
	br = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if br != 64 {
		goto o
	}
	T = *(*int32)(unsafe.Add(a, uint32(as-16)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	bs = *(*int32)(unsafe.Add(a, uint32(T)+4))
	at = *(*int32)(unsafe.Add(a, uint32(T)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = U
	if at&65280 == 0 {
		goto h
	}
	bt = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = bt + 1
	goto h
m:
	q = *(*int32)(unsafe.Add(a, uint32(Q)))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if bS&64 == 0 {
		goto ao
	}
ap:
	bU = Fn9663(m, q)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = Fn9666(m, 256, bU)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = Fn9678(m, f, bW)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	n = bY
	goto g
f:
	bO = Fn9662(m, b+16)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = Fn9678(m, f, bO)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	n = bQ
	goto g
P:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if bB&64 == 0 {
		goto f
	}
	av = au
	goto Q
ag:
	aD = 8704188
	goto ai
U:
	c = 8779819
	goto b
T:
	c = 8799752
	goto b
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	c = 8493834
	goto b
af:
	c = 8894789
	goto b
ae:
	c = 8890053
	goto b
Y:
	c = 8414624
	goto b
ad:
	c = 8837936
	goto b
ac:
	c = 8838188
	goto b
aa:
	c = 8868385
	goto b
X:
	c = 8757634
	goto b
W:
	c = 8493975
	goto b
V:
	c = 8459706
	goto b
Z:
	bI = *(*int32)(unsafe.Add(a, uint32(aB)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	c = bK + 16
	goto b
R:
	aA = *(*int32)(unsafe.Add(a, uint32(V)))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+16)))
	aB = aA + 8
	aC = bH
	goto S
aj:
	Fn27978(m, g)
	a = m.M
	goto c
ao:
	bT = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = bT + 1
	goto ap
al:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	W = b3 + 8
	aH = 0
	b4 = m.G0
	m.G0 = b4 - 32
	b5 = m.G0
	if b5 < aH {
		goto aq
	}
	h = W
	r = aH
ar:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if s != 3 {
		goto as
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	h = b6
	r = r + 24
	goto ar
p:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if cd == 0 {
		ah = v
		goto n
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = ce - 1
	*(*int32)(unsafe.Add(a, uint32(aV))) = aW
	if aW != 0 {
		ah = v
		goto n
	}
	cf = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn11795(m, cf)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = Fn9678(m, f, v)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	n = ch
	goto g
at:
	t = (aR + 7) & -8
	l = *(*int32)(unsafe.Add(a, _consts[27]))
	aS = *(*int32)(unsafe.Add(a, uint32(l)+4))
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(t) <= uint32(aS-u) {
		goto au
	}
	aT = t + 16
	aU = aS - l
	if uint32(aU) < uint32(aT) {
		goto av
	}
	af = aU
aw:
	i = Fn9485(m, af)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l
	*(*int32)(unsafe.Add(a, _consts[27])) = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = i + af
	ag = i + 16
	*(*int32)(unsafe.Add(a, uint32(i))) = ag + t
	cc = Fn9683(m, W, ag)
	a = m.M
	v = ag
	goto p
aq:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	b9 = m.G0
	m.G0 = b9 + 32
	goto at
d:
	aR = k + r
	goto q
ax:
	k = 12
	goto d
ay:
	aR = r + 24
	goto q
az:
	if s&128 != 0 {
		goto aA
	}
	aM = 8
	ab = int32(uint32(s) >> (uint(aM) % 32))
	aN = ab<<2 + aM
	if ab == 0 {
		k = aN
		goto d
	}
	ac = h + 8
	ad = aN
	aO = ab
aB:
	aP = *(*int32)(unsafe.Add(a, uint32(ac)))
	if aP != 0 {
		goto aC
	}
	ae = ad
aD:
	aQ = aO - 1
	if aQ != 0 {
		ac = ac + 4
		ad = ae
		aO = aQ
		goto aB
	}
	k = ae
	goto d
as:
	switch s + -64 {
	case 0, 1:
		goto ay
	case 2:
		goto ax
	default:
	}
	goto az
aA:
	X = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aI = X<<2 + 12
	if X == 0 {
		k = aI
		goto d
	}
	Y = h + 12
	Z = aI
	aJ = X
aE:
	aK = *(*int32)(unsafe.Add(a, uint32(Y)))
	if aK != 0 {
		goto aF
	}
	aa = Z
aG:
	aL = aJ - 1
	if aL != 0 {
		Y = Y + 4
		Z = aa
		aJ = aL
		goto aE
	}
	k = aa
	goto d
aF:
	b7 = Fn9682(m, aK)
	a = m.M
	aa = b7 + Z
	goto aG
aC:
	b8 = Fn9682(m, aP)
	a = m.M
	ae = b8 + ad
	goto aD
au:
	*(*int32)(unsafe.Add(a, uint32(l))) = u + t
	ca = Fn9683(m, W, u)
	a = m.M
	v = u
	goto p
av:
	af = aT
	goto aw
y:
	w = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if cn&64 == 0 {
		goto aH
	}
aI:
	cp = Fn9663(m, w)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	cr = Fn9666(m, 256, cp)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ct = Fn9666(m, 258, cr)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	cv = Fn9678(m, ai, ct)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	x = cv
	goto z
aH:
	co = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = co + 1
	goto aI
A:
	y = *(*int32)(unsafe.Add(a, uint32(l5)))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if cy&64 == 0 {
		goto aJ
	}
aK:
	cA = Fn9663(m, y)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	cC = Fn9666(m, 256, cA)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	a3 = cC
	goto F
aJ:
	cz = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = cz + 1
	goto aK
B:
	cG = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = cG + 1
	goto C
D:
	cK = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = cK + 1
	goto E
G:
	c1 = *(*int32)(unsafe.Add(a, _consts[17]))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+320))
	a4 = Fn9663(m, c2)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	c4 = 0
	*(*uint16)(unsafe.Add(a, uint32(a4)+2)) = uint16(c4)
	c5 = Fn9667(m, 516, a4, e)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	j = c5
	goto e
H:
	B = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if c8&64 == 0 {
		goto aL
	}
aM:
	da = Fn9663(m, B)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	dc = Fn9666(m, 256, da)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	de = Fn9667(m, 516, dc, e)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	j = de
	goto e
aL:
	c9 = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = c9 + 1
	goto aM
I:
	dh = *(*int32)(unsafe.Add(a, _consts[17]))
	di = *(*int32)(unsafe.Add(a, uint32(dh)+88))
	dj = Fn9663(m, di)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	dl = Fn9666(m, 256, dj)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if dn&64 == 0 {
		goto aN
	}
aO:
	dp = Fn9663(m, C)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	dr = Fn9670(m, 768, dl, dp, e)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	j = dr
	goto e
aN:
	do = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = do + 1
	goto aO
J:
	dt = *(*int32)(unsafe.Add(a, _consts[17]))
	du = *(*int32)(unsafe.Add(a, uint32(dt)+84))
	a5 = Fn9663(m, du)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	dw = 1
	*(*uint16)(unsafe.Add(a, uint32(a5)+2)) = uint16(dw)
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	if dx&64 == 0 {
		goto aP
	}
aQ:
	dz = Fn9663(m, D)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	dB = Fn9670(m, 770, a5, dz, e)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	j = dB
	goto e
aP:
	dy = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = dy + 1
	goto aQ
K:
	dE = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = dE + 1
	goto L
M:
	dK = Fn9678(m, l11, j)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	aj = dK
	goto l
}
func Fn12270(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, bs, bt, bu, bv, bw, bx, by, bz, z, bA, h, g, O, P, Q int32
	var A, ap, aq, B, ar, as, R, bB, at, au, bC, av, bD, aw, S, T int32
	var U, bE, e, ax, ay, bF, V, az, W, bG, aA, aB, aC, aD, X, bH int32
	var bI, c, aE, aF, aG, bJ, aH, aI, bK, aJ, bL, bM, bN, s, bO, aK int32
	var aL, bP, bQ, aM, Y, C, Z, aN, t, aO, aP, D, aQ, aR, aS, aa int32
	var bR, u, aT, aU, bS, bT, i, aV, E, F, ab, bU, ac, bV, aW, p int32
	var ad, bW, bX, G, bY, ae, aX, aY, aZ, a0, bZ, a1, b0, v, a2, b1 int32
	var b2, b3, b4, b5, H, b6, w, I, a3, b7, d, a4, b8, a5, b, j int32
	var a6, a7, b9, af, a8, a9, ca, ba, cb, cc, f, q, cd, ag, ah, ai int32
	var x, ce, cf, cg, ch, J, K, y, l, bb, ci, bc, cj, ck, cl, L int32
	var bd, cm, cn, co, r, aj, cp, cq, N, cr, ak, be, bf, bg, bh, cs int32
	var al, bi, ct, bj, bk, bl, cu, bm, bn, cv, am, an, cw, n, bo, cx int32
	var bp, cy, cz, ao, cA, o, bq, cB, br, cC, cD, cE int32
	_, _, _ = bx, b3, cd
	k = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bs = *(*int32)(unsafe.Add(a, uint32(k)+32))
	bt = *(*int32)(unsafe.Add(a, uint32(k)+28))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(k)+52)))
	if bu&64 != 0 {
		z = k
		goto k
	}
	bv = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bw = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if 249 < bv-bw {
		z = k
		goto k
	}
	bx = Fn12331(m, l0)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	z = bz
k:
	bA = *(*int32)(unsafe.Add(a, uint32(z)+16))
	h = z
	g = bA
	O = 0
	P = bs
	Q = bt
f:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if A != 10 {
		goto t
	}
	bD = *(*int32)(unsafe.Add(a, uint32(h)+28))
	aw = g
	S = bD + 1
u:
	T = 1
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = T
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = S
	U = aw + T
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if bE == 10 {
		aw = U
		S = S + T
		goto u
	}
	g = U
	goto f
a:
	return
b:
	return
v:
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = E
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = F
	b7 = m.G0
	d = b7 - 352
	m.G0 = d
	a4 = Fn12335(m, l0, d+28)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if a4 == 2097152 {
		goto w
	}
	a5 = a4
x:
	b = a5
	j = 0
y:
	if b == 38 {
		goto c
	}
	if b == 60 {
		goto c
	}
	if b <= 255 {
		goto z
	}
	if uint32(b) < 55296 {
		goto g
	}
	if uint32(b-57344) < 8190 {
		goto g
	}
	if 1048576 <= uint32(b-65536) {
		goto c
	}
g:
	f = d + 32 + j
	q = 0
	if f == q {
		J = q
		goto h
	}
	if b < 0 {
		J = q
		goto h
	}
	if 128 <= uint32(b) {
		goto A
	}
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(b)
	J = 1
h:
	K = J
i:
	y = K + j
B:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bb = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if ci == 10 {
		goto C
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l)+32))
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = ck + 1
D:
	cl = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = bb + cl
	if y < 300 {
		goto E
	}
	L = 0
	bd = d + 32
	*(*uint8)(unsafe.Add(a, uint32(bd+y))) = uint8(L)
	Fn12271(m, l0, bd, y, L)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(cn)+52)))
	if co&64 != 0 {
		al = L
		goto l
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	if aj == 0 {
		goto m
	}
	cp = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cq = *(*int32)(unsafe.Add(a, uint32(r)+12))
	N = cp - cq
	if uint32(N) < 81 {
		goto m
	}
	cr = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	ak = Fn12136(m, cr, N-80)
	a = m.M
	if ak != 0 {
		goto F
	}
	bh = N
G:
	cs = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	Fn12148(m, cs, r, bh)
	a = m.M
m:
	al = L
l:
	bi = Fn12335(m, l0, d+28)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if bi == 2097152 {
		goto H
	}
	bj = bi
I:
	b = bj
	j = al
	goto y
J:
	e = h
	ax = g
	ay = A
K:
	bF = *(*int32)(unsafe.Add(a, uint32(e)+32))
	V = ax
	az = ay
	W = bF
L:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(az&255)+uint32(_consts[28]))))
	if bG != 0 {
		goto M
	}
	c = V
	aE = W
N:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aE
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aF != 10 {
		goto O
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aM = c
	Y = bQ + 1
P:
	C = 1
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = Y
	Z = aM + C
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if aN == 10 {
		aM = Z
		Y = Y + C
		goto P
	}
	V = Z
	az = aN
	W = C
	goto L
t:
	if A == 32 {
		bC = *(*int32)(unsafe.Add(a, uint32(h)+32))
		av = 1
		*(*int32)(unsafe.Add(a, uint32(h)+32)) = bC + av
		g = g + av
		goto f
	}
	if A != 60 {
		goto J
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if uint32(g) <= uint32(ap) {
		goto b
	}
	aq = h + 16
	B = ap
Q:
	ar = 1000000000
	as = g - B
	if uint32(ar) <= uint32(as) {
		goto R
	}
	R = as
S:
	*(*int32)(unsafe.Add(a, uint32(aq))) = B + R
	Fn12271(m, l0, B, R, 1)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	au = *(*int32)(unsafe.Add(a, uint32(at)+16))
	if uint32(au) < uint32(g) {
		aq = at + 16
		B = au
		goto Q
	}
	goto b
R:
	R = ar
	goto S
j:
	aO = e + 16
	aP = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if uint32(aP) < uint32(c) {
		goto T
	}
	i = e
	aV = aO
	E = P
	F = Q
U:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = c
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ab != 13 {
		goto V
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bU != 10 {
		goto n
	}
	ac = 1
	*(*int32)(unsafe.Add(a, uint32(aV))) = c + ac
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = ac
	bV = *(*int32)(unsafe.Add(a, uint32(i)+28))
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = bV + ac
	w = i
	I = c + 2
W:
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(I))))
	if 31 < a3 {
		h = w
		g = I
		O = t
		P = E
		Q = F
		goto f
	}
	if uint32((a3-9)&255) < 2 {
		h = w
		g = I
		O = t
		P = E
		Q = F
		goto f
	}
	goto v
X:
	t = O
	goto j
M:
	aA = V
	aB = W
Y:
	aC = 1
	aD = aB + aC
	X = aA + aC
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+uint32(_consts[28]))))
	if bI != 0 {
		aA = X
		aB = aD
		goto Y
	}
	c = X
	aE = aD
	goto N
O:
	if aF != 93 {
		goto X
	}
	aG = 1
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aH = bJ - c
	if uint32(aH) < 2 {
		goto Z
	}
	aI = 0
aa:
	if aI != 0 {
		t = aG
		goto j
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bK != 93 {
		s = e
		goto o
	}
	if uint32(aH) < 3 {
		goto ab
	}
	aJ = 0
ac:
	if aJ != 0 {
		t = aG
		goto j
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if bL != 62 {
		s = e
		goto o
	}
	Fn12329(m, l0, 62, 0)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	s = bN
o:
	bO = *(*int32)(unsafe.Add(a, uint32(s)+32))
	aK = 1
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = bO + aK
	aL = c + aK
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	e = s
	ax = aL
	ay = bP
	goto K
Z:
	aI = l1
	goto aa
ab:
	aJ = l1
	goto ac
T:
	D = aP
	aQ = aO
ad:
	aR = 1000000000
	aS = c - D
	if uint32(aR) <= uint32(aS) {
		goto ae
	}
	aa = aS
af:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = D + aa
	Fn12271(m, l0, D, aa, 0)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aT = u + 16
	aU = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if uint32(aU) < uint32(c) {
		D = aU
		aQ = aT
		goto ad
	}
	bS = *(*int32)(unsafe.Add(a, uint32(u)+28))
	bT = *(*int32)(unsafe.Add(a, uint32(u)+32))
	i = u
	aV = aT
	E = bT
	F = bS
	goto U
ae:
	aa = aR
	goto af
n:
	if t != 0 {
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(i)+52))
	if aW&64 != 0 {
		goto ag
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	if ad == 0 {
		goto p
	}
	bW = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bX = *(*int32)(unsafe.Add(a, uint32(p)+12))
	G = bW - bX
	if uint32(G) < 81 {
		goto p
	}
	bY = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	ae = Fn12136(m, bY, G-80)
	a = m.M
	if ae != 0 {
		goto ah
	}
	a0 = G
ai:
	bZ = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	Fn12148(m, bZ, p, a0)
	a = m.M
p:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	b0 = *(*int32)(unsafe.Add(a, uint32(a1)+52))
	v = a1
	a2 = b0
aj:
	if a2&64 != 0 {
		H = v
		goto q
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(v)+20))
	b2 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if 249 < b1-b2 {
		H = v
		goto q
	}
	b3 = Fn12331(m, l0)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	H = b5
q:
	b6 = *(*int32)(unsafe.Add(a, uint32(H)+16))
	w = H
	I = b6
	goto W
V:
	if ab == 38 {
		goto b
	}
	if ab == 60 {
		goto b
	}
	goto n
ag:
	v = i
	a2 = aW
	goto aj
ah:
	aX = *(*int32)(unsafe.Add(a, uint32(p)+36))
	aY = aX + ae
	if uint32(aY) < uint32(aX) {
		goto ak
	}
	aZ = aY
al:
	*(*int32)(unsafe.Add(a, uint32(p)+36)) = aZ
	a0 = G - ae
	goto ai
ak:
	aZ = -1
	goto al
w:
	a5 = 65533
	goto x
am:
	if j != 0 {
		goto an
	}
ao:
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+16))
	cv = *(*int32)(unsafe.Add(a, uint32(bm)+20))
	if uint32(cv) <= uint32(bn) {
		goto d
	}
	if b <= 59 {
		goto ap
	}
	if b == 60 {
		goto d
	}
	if b == 93 {
		goto d
	}
r:
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	ao = 0
	Fn12326(m, l0, 1, 9, 3, ao, ao, ao, b, 9325074, d)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bq = *(*int32)(unsafe.Add(a, uint32(o)+16))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	if cB == 10 {
		goto aq
	}
	cD = *(*int32)(unsafe.Add(a, uint32(o)+32))
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = cD + 1
ar:
	cE = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = bq + cE
d:
	m.G0 = d + 352
	goto b
c:
	goto am
e:
	*(*uint8)(unsafe.Add(a, uint32(d+32+j))) = uint8(b)
	y = j + 1
	goto B
as:
	if b == 93 {
		goto at
	}
	if 127 < uint32(b) {
		goto g
	}
	goto e
z:
	if int32(1)<<(uint(b)%32)&9728 != 0 {
		goto au
	}
	a6 = 0
av:
	if a6 != 0 {
		goto e
	}
	if 31 < b {
		goto as
	}
	goto c
au:
	a6 = base.B2i32(uint32(b) <= 13)
	goto av
at:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	b9 = *(*int32)(unsafe.Add(a, uint32(a7)+20))
	af = *(*int32)(unsafe.Add(a, uint32(a7)+16))
	a8 = b9 - af
	if uint32(a8) < 2 {
		goto aw
	}
	a9 = 0
ax:
	if a9 != 0 {
		goto c
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(af)+1)))
	if ca != 93 {
		goto e
	}
	if uint32(a8) < 3 {
		goto ay
	}
	ba = 0
az:
	if ba != 0 {
		goto c
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(af)+2)))
	if cb != 62 {
		goto e
	}
	Fn12329(m, l0, 62, 0)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto e
aw:
	a9 = l1
	goto ax
ay:
	ba = l1
	goto az
A:
	cd = base.B2i32(uint32(b) < 2048)
	if uint32(b) < 2048 {
		goto aA
	}
	if uint32(b) < 65536 {
		goto aB
	}
	if 1114111 < uint32(b) {
		J = q
		goto h
	}
	ag = 1
	ah = 240
	ai = 18
	x = 12
s:
	ce = ah | int32(uint32(b)>>(uint(ai)%32))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(ce)
	cf = int32(uint32(b)>>(uint(x)%32))&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(cf)
	if uint32(b) < 2048 {
		goto aC
	}
	cg = int32(uint32(b)>>(uint(x-6)%32))&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(cg)
	if ag == 0 {
		goto aD
	}
	ch = int32(uint32(b)>>(uint(x-12)%32))&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(f)+3)) = uint8(ch)
	K = f + 4 - f
	goto i
aA:
	ag = q
	ah = 192
	ai = 6
	x = 0
	goto s
aB:
	ag = q
	ah = 224
	ai = 12
	x = 6
	goto s
aC:
	K = f + 2 - f
	goto i
aD:
	K = f + 3 - f
	goto i
C:
	bc = 1
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = bc
	cj = *(*int32)(unsafe.Add(a, uint32(l)+28))
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = cj + bc
	goto D
E:
	al = y
	goto l
F:
	be = *(*int32)(unsafe.Add(a, uint32(r)+36))
	bf = be + ak
	if uint32(bf) < uint32(be) {
		goto aE
	}
	bg = bf
aF:
	*(*int32)(unsafe.Add(a, uint32(r)+36)) = bg
	bh = N - ak
	goto G
aE:
	bg = -1
	goto aF
H:
	bj = 65533
	goto I
an:
	bk = d + 32
	bl = 0
	*(*uint8)(unsafe.Add(a, uint32(bk+j))) = uint8(bl)
	Fn12271(m, l0, bk, j, bl)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto ao
aG:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	if am == 0 {
		goto r
	}
	if l1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = am
	an = 0
	Fn12326(m, l0, 1, 9, 3, an, an, an, am, 9326549, d+16)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bo = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if cx == 10 {
		goto aH
	}
	cz = *(*int32)(unsafe.Add(a, uint32(n)+32))
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = cz + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = bo + 1
	goto d
ap:
	if b == 0 {
		goto aG
	}
	if b != 38 {
		goto r
	}
	goto d
aH:
	bp = 1
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = bp
	cy = *(*int32)(unsafe.Add(a, uint32(n)+28))
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = cy + bp
	goto aI
aq:
	br = 1
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = br
	cC = *(*int32)(unsafe.Add(a, uint32(o)+28))
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = cC + br
	goto ar
}
func Fn12272(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, ay, i, l, d, az, aA, aB, aC, aD, aE, T, aF, aG, aH, aI int32
	var aJ, aK, x, aL, aM, aN, aO, aP, aQ, U, aR, aS, aT, aU, aV, aW int32
	var y, aX, aY, aZ, a0, V, a1, u, a2, a3, z, a4, a5, a6, A, W int32
	var a7, a8, B, n, j, X, C, a9, ba, D, Y, Z, aa, O, bb, ab int32
	var bc, bd, be, bf, bg, bh, bi, v, ac, bj, bk, bl, E, ad, bm, r int32
	var F, G, ae, o, af, bn, ag, bo, bp, ah, bq, p, br, ai, bs, H int32
	var bt, bu, bv, bw, aj, bx, I, by, bz, bA, ak, bB, al, bC, am, bD int32
	var an, bE, J, g, k, h, ao, bF, b, bG, ap, aq, ar, P, bH, as int32
	var bI, bJ, bK, bL, bM, bN, bO, bP, bQ, K, at, f, s, bR, Q, R int32
	var S, w, bS, bT, bU, bV, L, N, au, q, av, bW, aw, bX, bY, bZ int32
	var b0, b1, t, ax, b2, e int32
	_, _, _ = aH, aT, bR
	c = 0
	ay = m.G0
	i = ay - 48
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	d = *(*int32)(unsafe.Add(a, uint32(l)+16))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch az - 80 {
	case 0:
		goto s
	default:
		e = c
	case 3:
		goto t
	}
b:
	m.G0 = i + 48
	return e
c:
	aj = 0
	bx = m.G0
	I = bx - 16
	m.G0 = I
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+362)))
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+16))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	switch ak - 34 {
	case 0:
		al = ak
		goto k
	default:
	case 5:
		goto u
	}
	Fn12329(m, l0, 43, 0)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	t = aj
e:
	m.G0 = I + 16
	if t != 0 {
		e = t
		goto b
	}
	ax = 0
	Fn12329(m, l0, 70, ax)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	e = ax
	goto b
s:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if aM != 85 {
		e = c
		goto b
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if aN != 66 {
		e = c
		goto b
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if aO != 76 {
		e = c
		goto b
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aP != 73 {
		e = c
		goto b
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if aQ != 67 {
		e = c
		goto b
	}
	U = 6
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = d + U
	aR = *(*int32)(unsafe.Add(a, uint32(l)+32))
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = aR + U
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if aS == 0 {
		goto v
	}
w:
	aV = Fn12249(m, l0)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV == 0 {
		goto x
	}
y:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+362)))
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+16))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	switch V - 34 {
	case 0:
		u = V
		goto l
	default:
	case 5:
		goto z
	}
	Fn12329(m, l0, 43, 0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	p = 0
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	if p == 0 {
		goto A
	}
B:
	ai = Fn12249(m, l0)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if l2 != 0 {
		goto C
	}
	if ai == 0 {
		e = c
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+16))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	switch bw - 34 {
	case 0, 5:
		goto c
	default:
		e = c
		goto b
	}
t:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if aA != 89 {
		e = c
		goto b
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if aB != 83 {
		e = c
		goto b
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if aC != 84 {
		e = c
		goto b
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aD != 69 {
		e = c
		goto b
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if aE != 77 {
		e = c
		goto b
	}
	T = 6
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = d + T
	aF = *(*int32)(unsafe.Add(a, uint32(l)+32))
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = aF + T
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if aG == 0 {
		goto D
	}
E:
	aJ = Fn12249(m, l0)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 9346274
	x = 0
	Fn12326(m, l0, 1, 65, 3, x, x, x, x, 8580213, i)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto c
D:
	aH = Fn12331(m, l0)
	a = m.M
	aI = m.ExcPending
	if aI == 0 {
		goto E
	}
a:
	return 0
v:
	aT = Fn12331(m, l0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = 9346368
	y = 0
	Fn12326(m, l0, 1, 65, 3, y, y, y, y, 8580213, i+32)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto y
l:
	Fn12334(m, l0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[29]))
	z = m.T0[a3].(func(*base.Module, int32) int32)(m, 100)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if z != 0 {
		goto F
	}
	Fn12324(m, l0)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	p = 0
	goto d
z:
	u = 39
	goto l
m:
	Fn12329(m, l0, 44, 0)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	p = ah
	goto d
f:
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(r+F))) = uint8(ae)
	if G == ae {
		ah = r
		goto m
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	af = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if bn == 10 {
		goto G
	}
	bp = *(*int32)(unsafe.Add(a, uint32(o)+32))
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = bp + 1
H:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = af + 1
	p = r
	goto d
I:
	if aY&8 != 0 {
		goto J
	}
	B = 50000
K:
	n = z
	j = 100
	X = A
	C = c
L:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if 2 <= a9 {
		goto M
	}
	D = C + 1
	if D < j {
		goto N
	}
	if 0 < j {
		goto O
	}
	O = 1
P:
	bb = *(*int32)(unsafe.Add(a, _consts[30]))
	ab = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, n, O)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if ab != 0 {
		v = ab
		ac = O
		goto n
	}
	Fn12324(m, l0)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, _consts[31]))
	m.T0[be].(func(*base.Module, int32))(m, n)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	p = 0
	goto d
F:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+16))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	W = base.B2i32(u == A)
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[32]))))
	if a7 == 0 {
		goto Q
	}
	if A != u {
		goto I
	}
	r = z
	F = c
	G = W
	goto f
Q:
	r = z
	F = c
	G = W
	goto f
J:
	B = 10000000
	goto K
R:
	r = v
	F = D
	G = ad
	goto f
M:
	ba = 0
	*(*uint8)(unsafe.Add(a, uint32(n+C))) = uint8(ba)
	ah = n
	goto m
n:
	*(*uint8)(unsafe.Add(a, uint32(v+C))) = uint8(X)
	Fn12334(m, l0)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+16))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	ad = base.B2i32(u == E)
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[32]))))
	if bm == 0 {
		r = v
		F = D
		G = ad
		goto f
	}
	if E != u {
		n = v
		j = ac
		X = E
		C = D
		goto L
	}
	goto R
N:
	v = n
	ac = j
	goto n
S:
	Fn12329(m, l0, 110, 9121243)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, _consts[31]))
	m.T0[bh].(func(*base.Module, int32))(m, n)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	p = 0
	goto d
O:
	if uint32(B) <= uint32(j) {
		goto S
	}
	Y = 1
	Z = int32(uint32(j+Y) >> (uint(Y) % 32))
	if B-Z < j {
		goto T
	}
	aa = Z + j
U:
	O = aa
	goto P
T:
	aa = B
	goto U
G:
	ag = 1
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = ag
	bo = *(*int32)(unsafe.Add(a, uint32(o)+28))
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = bo + ag
	goto H
A:
	Fn12329(m, l0, 71, 0)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto B
C:
	if ai != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 9314168
	H = 0
	Fn12326(m, l0, 1, 65, 3, H, H, H, H, 8580213, i+16)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto c
k:
	Fn12334(m, l0)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	am = 100
	bD = *(*int32)(unsafe.Add(a, _consts[29]))
	an = m.T0[bD].(func(*base.Module, int32) int32)(m, am)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if an == 0 {
		goto V
	}
	if by&8 != 0 {
		goto W
	}
	J = 50000
X:
	g = an
	k = am
	h = aj
Y:
	ao = Fn12335(m, l0, I+12)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if ao == 2097152 {
		goto Z
	}
	b = ao
aa:
	if b <= 255 {
		goto ab
	}
	if uint32(b) < 55296 {
		goto g
	}
	if 4294959105 < uint32(b-65534) {
		goto g
	}
	if uint32(b-1114112) < 4293918720 {
		goto ac
	}
g:
	if h+5 < k {
		goto ad
	}
	if 0 < k {
		goto ae
	}
	P = 1
af:
	bH = *(*int32)(unsafe.Add(a, _consts[30]))
	as = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, g, P)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if as != 0 {
		K = as
		at = P
		goto o
	}
	bJ = *(*int32)(unsafe.Add(a, _consts[31]))
	m.T0[bJ].(func(*base.Module, int32))(m, g)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
V:
	Fn12324(m, l0)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	t = 0
	goto e
u:
	al = 39
	goto k
h:
	Fn12334(m, l0)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	t = g
	goto e
W:
	J = 10000000
	goto X
o:
	if uint32(b) <= 127 {
		goto ag
	}
	f = K + h
	s = 0
	if f == s {
		L = s
		goto i
	}
	if b < 0 {
		L = s
		goto i
	}
	if 128 <= uint32(b) {
		goto ah
	}
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(b)
	L = 1
i:
	N = L
j:
	au = N + h
ai:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	av = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if bW == 10 {
		goto aj
	}
	bY = *(*int32)(unsafe.Add(a, uint32(q)+32))
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = bY + 1
ak:
	bZ = *(*int32)(unsafe.Add(a, uint32(I)+12))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = av + bZ
	g = K
	k = at
	h = au
	goto Y
al:
	Fn12329(m, l0, 110, 8716104)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, _consts[31]))
	m.T0[bP].(func(*base.Module, int32))(m, g)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	t = 0
	goto e
p:
	Fn12329(m, l0, 44, 0)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	t = g
	goto e
ac:
	bM = 0
	*(*uint8)(unsafe.Add(a, uint32(g+h))) = uint8(bM)
	if uint32(b-57344) < 8190 {
		goto h
	}
	if uint32(b-65536) < 1048576 {
		goto h
	}
	goto p
q:
	bL = 0
	*(*uint8)(unsafe.Add(a, uint32(g+h))) = uint8(bL)
	goto p
Z:
	b = 65533
	goto aa
ab:
	if b <= 31 {
		goto am
	}
an:
	if b != al {
		goto g
	}
	bG = 0
	*(*uint8)(unsafe.Add(a, uint32(g+h))) = uint8(bG)
	goto h
am:
	if 13 < uint32(b) {
		goto q
	}
	if int32(1)<<(uint(b)%32)&9728 == 0 {
		goto q
	}
	goto an
ad:
	K = g
	at = k
	goto o
ae:
	if uint32(J) <= uint32(k) {
		goto al
	}
	ap = 1
	aq = int32(uint32(k+ap) >> (uint(ap) % 32))
	if J-aq < k {
		goto ao
	}
	ar = aq + k
ap:
	P = ar
	goto af
ao:
	ar = J
	goto ap
ag:
	*(*uint8)(unsafe.Add(a, uint32(K+h))) = uint8(b)
	au = h + 1
	goto ai
ah:
	bR = base.B2i32(uint32(b) < 2048)
	if uint32(b) < 2048 {
		goto aq
	}
	if uint32(b) < 65536 {
		goto ar
	}
	if 1114111 < uint32(b) {
		L = s
		goto i
	}
	Q = 1
	R = 240
	S = 18
	w = 12
r:
	bS = R | int32(uint32(b)>>(uint(S)%32))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(bS)
	bT = int32(uint32(b)>>(uint(w)%32))&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(bT)
	if uint32(b) < 2048 {
		goto as
	}
	bU = int32(uint32(b)>>(uint(w-6)%32))&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(bU)
	if Q == 0 {
		goto at
	}
	bV = int32(uint32(b)>>(uint(w-12)%32))&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(f)+3)) = uint8(bV)
	N = f + 4 - f
	goto j
aq:
	Q = s
	R = 192
	S = 6
	w = 0
	goto r
ar:
	Q = s
	R = 224
	S = 12
	w = 6
	goto r
as:
	N = f + 2 - f
	goto j
at:
	N = f + 3 - f
	goto j
aj:
	aw = 1
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = aw
	bX = *(*int32)(unsafe.Add(a, uint32(q)+28))
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = bX + aw
	goto ak
}
func Fn12933(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var v, bI, w, bJ, aA, j, aB, aC, bK, aD, x, aE, bL, aF, aG, aa int32
	var ab, ac, bM, aH, f, bN, aI, bO, l, ad, ae, L, y, g, bP, af int32
	var bQ, z, k, bR, A, aJ, bS, bT, bU, bV, bW, bX, B, aK, aL, aM int32
	var n, C, aN, aO, N, bY, aP, aQ, bZ, aR, b0, D, ag, aS, aT, aU int32
	var E, ah, aV, aW, o, F, aX, aY, O, b1, aZ, a0, b2, a1, b3, G int32
	var ai, a2, a3, a4, H, aj, ak, P, a5, i, Q, al, R, S, b4, a6 int32
	var a7, b5, a8, b6, a9, am, ba, bb, b7, p, bc, bd, q, an, d, b8 int32
	var be, b9, ca, cb, bf, bg, cc, cd, ce, bh, cf, cg, ch, bi, c, ci int32
	var cj, r, ck, cl, cm, cn, bj, T, bk, I, co, bl, U, J, s, cp int32
	var cq, K, bm, cr, bn, cs, ct, cu, bo, bp, cv, cw, cx, bq, cy, cz int32
	var cA, br, b, cB, cC, cD, bs, V, bt, h, ao, bu, bv, t, cE, cF int32
	var bw, cG, cH, bx, by, bz, bA, cI, bB, ap, aq, cJ, W, u, ar, as int32
	var at, bC, bD, bE, X, au, bF, cK, cL, av, cM, cN, cO, Y, aw, Z int32
	var bG, cP, bH, ax, ay, az, cQ, e int32
	v = 0
	bI = m.G0
	w = bI - 16
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = v
	bJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bJ == 1 {
		e = v
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l2)+96))
	if aA == 0 {
		h = v
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+48))
	if j&256 != 0 {
		goto F
	}
	if j&64 != 0 {
		I = v
		goto m
	}
	h = v
h:
	ao = l2
G:
	bu = *(*int32)(unsafe.Add(a, uint32(ao)+68))
	if bu == 0 {
		goto H
	}
	bv = 1
	t = bu
s:
	cE = *(*int32)(unsafe.Add(a, uint32(t)))
	if cE == 1007 {
		goto I
	}
	bx = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if bx != 0 {
		t = bx
		goto s
	}
	if bv&1 == 0 {
		goto t
	}
H:
	ap = 0
	aq = *(*int32)(unsafe.Add(a, uint32(ao)+64))
	if aq == ap {
		W = ap
		u = h
		goto n
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if cJ != 1 {
		ao = aq
		goto G
	}
	W = ap
	u = h
n:
	ar = W
	as = l2
	at = 0
J:
	bC = *(*int32)(unsafe.Add(a, uint32(as)+96))
	if bC == 0 {
		ax = ar
		ay = at
		goto o
	}
	bD = ar
	bE = 0
	X = bC
	au = at
K:
	bF = *(*int32)(unsafe.Add(a, uint32(X)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(bF)))
	if cK == 1006 {
		goto L
	}
	Y = bD
	aw = bE
	Z = au
M:
	bG = *(*int32)(unsafe.Add(a, uint32(X)))
	if bG != 0 {
		bD = Y
		bE = aw
		X = bG
		au = Z
		goto K
	}
	if aw == 0 {
		goto u
	}
	if Y == 1 {
		goto u
	}
	if l7 == 0 {
		goto N
	}
	Fn13071(m, l0, 1839, l1, l4, 0, l2, Z)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	if u != 0 {
		goto O
	}
	bH = 1839
P:
	e = bH
c:
	m.G0 = w + 16
	return e
m:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+48)))
	if co&64 == 0 {
		h = I
		goto h
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l2)+96))
	if bl == 0 {
		h = I
		goto h
	}
	U = bl
	J = I
Q:
	s = *(*int32)(unsafe.Add(a, uint32(U)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(s)))
	if 2 < uint32(cp-1009) {
		V = J
		goto v
	}
	cq = m.G0
	K = cq - 16
	m.G0 = K
	bm = -1
	if s == 0 {
		b = bm
		goto d
	}
	cr = *(*int32)(unsafe.Add(a, uint32(s)))
	switch cr - 1009 {
	case 0:
		goto R
	case 1:
		goto S
	case 2:
		goto T
	default:
		b = bm
	}
d:
	m.G0 = K + 16
	if b < 0 {
		goto U
	}
	if b == 0 {
		V = J
		goto v
	}
	if l7 == 0 {
		e = b
		goto c
	}
	cC = *(*int32)(unsafe.Add(a, uint32(U)+4))
	Fn13071(m, l0, b, l1, l4, l6, l2, cC)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if J != 0 {
		goto V
	}
	bs = b
W:
	V = bs
v:
	bt = *(*int32)(unsafe.Add(a, uint32(U)))
	if bt != 0 {
		U = bt
		J = V
		goto Q
	}
	h = V
	goto h
e:
	if l5 != 0 {
		goto X
	}
	l = l3
	ad = aA
Y:
	ae = 0
	if ad == ae {
		I = ae
		goto m
	}
	L = ad
	y = ae
Z:
	g = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(g)))
	switch bP - 1006 {
	case 0, 1, 2:
		T = y
		goto w
	case 3, 4, 5:
		goto aa
	default:
	}
	ci = Fn13115(m, g, f, l, l4, l5, f)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	r = ci
ab:
	if r < 0 {
		goto ac
	}
	if r == 0 {
		T = y
		goto w
	}
	if l7 == 0 {
		e = r
		goto c
	}
	cl = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(L)+4))
	Fn13071(m, l0, r, l1, l4, cl, l2, cm)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if y != 0 {
		goto ad
	}
	bj = r
ae:
	T = bj
w:
	bk = *(*int32)(unsafe.Add(a, uint32(L)))
	if bk != 0 {
		L = bk
		y = T
		goto Z
	}
	I = T
	goto m
x:
	if j&128 != 0 {
		goto af
	}
	if j&16777216 != 0 {
		goto ag
	}
	if j&33554432 != 0 {
		goto ah
	}
	aH = 3
ai:
	f = aH
	goto e
aj:
	if j&64 == 0 {
		goto x
	}
	f = 3
	goto e
p:
	ac = 3
	if j&64 != 0 {
		f = ac
		goto e
	}
	if ab == 0 {
		f = ac
		goto e
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bM != 1 {
		f = ac
		goto e
	}
	goto x
y:
	if aG == 1 {
		goto aj
	}
	aa = aF
	ab = 0
	goto p
ak:
	aD = l2
al:
	x = *(*int32)(unsafe.Add(a, uint32(aD)+64))
	aE = *(*int32)(unsafe.Add(a, uint32(x)+88))
	if aE == 46 {
		aa = x
		ab = aB
		goto p
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(x)+49)))
	if bL&64 == 0 {
		aD = x
		goto al
	}
	aF = x
	aG = aE
	goto y
F:
	aB = 1
	aC = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	if aC == 46 {
		goto am
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+49)))
	if bK&64 != 0 {
		aF = l2
		aG = aC
		goto y
	}
	goto ak
am:
	aa = l2
	ab = aB
	goto p
af:
	f = 0
	goto e
ag:
	f = 1
	goto e
ah:
	aH = 2
	goto ai
X:
	if l5 == 0 {
		goto an
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l5)))
	aI = bN
ao:
	bO = *(*int32)(unsafe.Add(a, uint32(l2)+96))
	l = aI
	ad = bO
	goto Y
an:
	aI = 0
	goto ao
aa:
	af = w + 12
	bQ = m.G0
	z = bQ - 16
	m.G0 = z
	k = -1
	if g == 0 {
		c = k
		goto b
	}
	if af == 0 {
		c = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = 0
	bR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 2 < uint32(bR-1009) {
		c = k
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if A == 0 {
		c = k
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if base.B2i32(aJ != 33)&base.B2i32(aJ != 3) != 0 {
		c = k
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if bS != 1 {
		c = k
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(bT+bU)+2)))
	if bV != 48 {
		c = k
		goto b
	}
	if l5 == 0 {
		goto ap
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l5)))
	switch bW - 43 {
	case 0, 1:
		goto aq
	default:
	}
ap:
	B = 0
	if 29 < uint32(l) {
		d = B
		goto f
	}
	aK = int32(1) << (uint(l) % 32)
	if aK&567738368 == 0 {
		goto ar
	}
	if l4 == 0 {
		d = B
		goto f
	}
z:
	ak = 0
	if l4 == ak {
		goto as
	}
	P = l4
at:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	switch a5 {
	case 0:
		goto au
	default:
	case 9, 10, 13, 32:
		goto av
	}
	i = P
	Q = a5
	al = ak
aw:
	R = Q & 255
	if base.I32_extend8_s(Q) < 0 {
		goto ax
	}
	a9 = R - 9
	if 23 < uint32(a9) {
		goto A
	}
	if int32(1)<<(uint(a9)%32)&8388627 == 0 {
		goto A
	}
	am = i
	ba = Q
ay:
	switch ba & 255 {
	case 0:
		goto az
	default:
		p = am
	case 9, 10, 13, 32:
		goto aA
	}
i:
	bc = al + 1
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if bd != 0 {
		i = p
		Q = bd
		al = bc
		goto aw
	}
	q = bc
g:
	an = q
B:
	d = an
f:
	*(*int32)(unsafe.Add(a, uint32(af))) = d
	b8 = *(*int32)(unsafe.Add(a, uint32(g)))
	switch b8 - 1009 {
	case 0:
		goto aB
	default:
	case 2:
		goto aC
	}
	bh = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if bh != 0 {
		goto aD
	}
	bi = 0
aE:
	if uint32(d) <= uint32(bi) {
		goto j
	}
	c = 1832
b:
	m.G0 = z + 16
	r = c
	goto ab
aq:
	bX = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	d = bX
	goto f
ar:
	if aK&6 == 0 {
		goto aF
	}
	if f == 0 {
		goto aG
	}
	if l4 == 0 {
		d = B
		goto f
	}
	if f == 3 {
		goto z
	}
	aV = 0
	if l4 == aV {
		goto aH
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	if aW == 0 {
		goto aI
	}
	o = l4
	F = aW
	aX = aV
aJ:
	aY = o + 1
	if 0 <= base.I32_extend8_s(F) {
		G = aY
		goto q
	}
	O = -1
	b1 = int32(*(*int8)(unsafe.Add(a, uint32(aY))))
	if -65 < b1 {
		H = O
		goto k
	}
	aZ = o + 2
	a0 = 224
	if F&a0 != a0 {
		G = aZ
		goto q
	}
	b2 = int32(*(*int8)(unsafe.Add(a, uint32(aZ))))
	if -65 < b2 {
		H = O
		goto k
	}
	a1 = 240
	if F&a1 == a1 {
		goto aK
	}
	G = o + 3
q:
	ai = aX + 1
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if a2 != 0 {
		o = G
		F = a2
		aX = ai
		goto aJ
	}
	a3 = 0
	if a3 < ai {
		goto aL
	}
	a4 = a3
aM:
	H = a4
k:
	aj = H
C:
	d = aj
	goto f
aF:
	if int32(1)<<(uint(l)%32)&270532608 == 0 {
		d = B
		goto f
	}
	c = B
	goto b
aG:
	if l != 1 {
		goto z
	}
	aL = 0
	if l4 == aL {
		goto aN
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	if aM == 0 {
		goto aO
	}
	n = l4
	C = aM
	aN = aL
aP:
	aO = n + 1
	if 0 <= base.I32_extend8_s(C) {
		D = aO
		goto r
	}
	N = -1
	bY = int32(*(*int8)(unsafe.Add(a, uint32(aO))))
	if -65 < bY {
		E = N
		goto l
	}
	aP = n + 2
	aQ = 224
	if C&aQ != aQ {
		D = aP
		goto r
	}
	bZ = int32(*(*int8)(unsafe.Add(a, uint32(aP))))
	if -65 < bZ {
		E = N
		goto l
	}
	aR = 240
	if C&aR == aR {
		goto aQ
	}
	D = n + 3
r:
	ag = aN + 1
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aS != 0 {
		n = D
		C = aS
		aN = ag
		goto aP
	}
	aT = 0
	if aT < ag {
		goto aR
	}
	aU = aT
aS:
	E = aU
l:
	ah = E
D:
	d = ah
	goto f
aN:
	ah = -1
	goto D
aO:
	ah = 0
	goto D
aQ:
	if C&248 != 240 {
		E = N
		goto l
	}
	b0 = int32(*(*int8)(unsafe.Add(a, uint32(n)+3)))
	if -65 < b0 {
		E = N
		goto l
	}
	D = n + 4
	goto r
aR:
	aU = ag
	goto aS
aH:
	aj = -1
	goto C
aI:
	aj = 0
	goto C
aK:
	if F&248 != 240 {
		H = O
		goto k
	}
	b3 = int32(*(*int8)(unsafe.Add(a, uint32(o)+3)))
	if -65 < b3 {
		H = O
		goto k
	}
	G = o + 4
	goto q
aL:
	a4 = ai
	goto aM
as:
	an = -1
	goto B
au:
	q = ak
	goto g
av:
	P = P + 1
	goto at
az:
	an = al
	goto B
ax:
	S = -1
	b4 = int32(*(*int8)(unsafe.Add(a, uint32(i)+1)))
	if -65 < b4 {
		q = S
		goto g
	}
	a6 = i + 2
	a7 = 224
	if R&a7 != a7 {
		goto aT
	}
	b5 = int32(*(*int8)(unsafe.Add(a, uint32(a6))))
	if -65 < b5 {
		q = S
		goto g
	}
	a8 = 240
	if R&a8 == a8 {
		goto aU
	}
	p = i + 3
	goto i
aT:
	p = a6
	goto i
aU:
	if R&248 != 240 {
		q = S
		goto g
	}
	b6 = int32(*(*int8)(unsafe.Add(a, uint32(i)+3)))
	if -65 < b6 {
		q = S
		goto g
	}
	p = i + 4
	goto i
A:
	p = i + 1
	goto i
aA:
	bb = am + 1
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	am = bb
	ba = b7
	goto ay
j:
	c = 0
	goto b
aC:
	bg = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if bg == 0 {
		goto j
	}
	cc = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	cd = Fn27939(m, cc+1, z+8, 10)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if uint32(cd) <= uint32(d) {
		goto j
	}
	c = 1831
	goto b
aB:
	be = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if be != 0 {
		goto aV
	}
	bf = 0
aW:
	if bf == d {
		goto j
	}
	c = 1830
	goto b
aV:
	b9 = *(*int32)(unsafe.Add(a, uint32(be)+8))
	ca = Fn27939(m, b9+1, z+4, 10)
	a = m.M
	cb = m.ExcPending
	if cb == 0 {
		bf = ca
		goto aW
	}
a:
	return 0
aD:
	cf = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	cg = Fn27939(m, cf+1, z+12, 10)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	bi = cg
	goto aE
ac:
	Fn12927(m, l0, 8508483, 8486476)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	e = -1
	goto c
ad:
	bj = y
	goto ae
S:
	bq = *(*int32)(unsafe.Add(a, uint32(s)+32))
	if bq != 0 {
		goto aX
	}
	br = 0
aY:
	if uint32(l6) <= uint32(br) {
		b = 0
		goto d
	}
	b = 1832
	goto d
T:
	bp = *(*int32)(unsafe.Add(a, uint32(s)+32))
	if bp == 0 {
		goto aZ
	}
	cv = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	cw = Fn27939(m, cv+1, K+12, 10)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	if uint32(cw) <= uint32(l6) {
		b = 0
		goto d
	}
	b = 1831
	goto d
R:
	bn = *(*int32)(unsafe.Add(a, uint32(s)+32))
	if bn != 0 {
		goto a0
	}
	bo = 0
a1:
	if l6 == bo {
		b = 0
		goto d
	}
	b = 1830
	goto d
a0:
	cs = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	ct = Fn27939(m, cs+1, K+12, 10)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	bo = ct
	goto a1
aZ:
	b = 0
	goto d
aX:
	cy = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	cz = Fn27939(m, cy+1, K+12, 10)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	br = cz
	goto aY
U:
	Fn12927(m, l0, 8508483, 8486439)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	e = -1
	goto c
V:
	bs = J
	goto W
a2:
	if l7 == 0 {
		goto a3
	}
	bz = 1840
	bA = 0
	Fn13071(m, l0, bz, l1, l4, bA, l2, bA)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	if h != 0 {
		goto a4
	}
	bB = 1840
a5:
	W = bz
	u = bB
	goto n
t:
	goto a2
a6:
	by = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if by != 0 {
		bv = 0
		t = by
		goto s
	}
	goto t
I:
	cF = *(*int32)(unsafe.Add(a, uint32(t)+32))
	bw = Fn13059(m, cF, l5)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if bw == 1 {
		W = 1
		u = h
		goto n
	}
	if 0 <= bw {
		goto a6
	}
	Fn12927(m, l0, 8508483, 8486399)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	e = -1
	goto c
a3:
	e = 1840
	goto c
a4:
	bB = h
	goto a5
a7:
	e = u
	goto c
o:
	az = *(*int32)(unsafe.Add(a, uint32(as)+64))
	if az != 0 {
		goto a8
	}
E:
	goto a7
L:
	cL = *(*int32)(unsafe.Add(a, uint32(bF)+36))
	av = Fn12793(m, cL, l4)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if av == 1 {
		ax = 1
		ay = au
		goto o
	}
	if !(av < 0) {
		cO = *(*int32)(unsafe.Add(a, uint32(X)+4))
		Y = av
		aw = 1
		Z = cO
		goto M
	}
	Fn12927(m, l0, 8508483, 8486364)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	e = -1
	goto c
u:
	ax = Y
	ay = Z
	goto o
N:
	e = 1839
	goto c
O:
	bH = u
	goto P
a8:
	cQ = *(*int32)(unsafe.Add(a, uint32(az)))
	if cQ != 1 {
		ar = ax
		as = az
		at = ay
		goto J
	}
	goto E
	goto E
}
func Fn13284(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bF, J, bG, B, bH, Z, bI, bJ, bK, bL, bM, bN, aa, ab, C, bO int32
	var ac, K, bP, ad, L, bQ, ae, af, ag, D, ah, ai, k, aj, bR, bS int32
	var bT, bU, E, l, ak, r, s, F, al, bV, bW, bX, bY, bZ, b0, x int32
	var n, am, an, b1, o, b2, ao, ap, b3, b4, aq, ar, b5, b6, as, at int32
	var b7, b8, au, av, b9, ca, aw, ax, cb, cc, ay, az, cd, ce, aA, aB int32
	var cf, cg, p, aC, y, ch, ci, q, t, u, aD, aE, G, N, cj, O int32
	var aF, z, ck, cl, cm, P, aG, cn, co, aH, cp, aI, cq, aJ, cr, cs int32
	var Q, aK, ct, aL, cu, cv, cw, A, aM, aN, aO, cx, aP, cy, cz, cA int32
	var cB, cC, cD, cE, cF, v, R, aQ, H, cG, S, aR, cH, T, aS, cI int32
	var cJ, aT, aU, w, cK, aV, aW, cL, aX, cM, aY, cN, cO, cP, cQ, aZ int32
	var cR, cS, cT, U, cU, a0, a1, cV, cW, cX, V, a2, W, cY, a3, cZ int32
	var h, b, a4, a5, a6, c0, c1, a7, c2, c3, a8, a9, c4, c5, c6, c7 int32
	var ba, bb, bc, e, c8, c9, da, db, dc, dd, bd, de, df, dg, be, I int32
	var bf, bg, X, dh, bh, di, i, c, bi, bj, bk, dj, dk, bl, dl, dm int32
	var bm, bn, dn, do, dp, dq, bo, bp, bq, f, dr, ds, dt, du, dv, dw int32
	var br, dx, dy, dz, bs, dA, bt, Y, dB, bu, dC, j, d, bv, bw, bx int32
	var dD, dE, by, dF, dG, bz, bA, dH, dI, dJ, dK, bB, bC, bD, g, dL int32
	var dM, dN, dO, dP, dQ, bE, dR, dS, dT int32
c:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if uint32(bF) <= 261 {
		goto l
	}
m:
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	Z = 1
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(bK+B+2))))
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aa = bJ & int32(int64(bL)^int64(bM<<(uint(bN)%32)))
	ab = bI + aa<<(uint(Z)%32)
	C = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	*(*uint16)(unsafe.Add(a, uint32(bG+B&bH<<(uint(Z)%32)))) = uint16(C)
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = aa
	*(*uint16)(unsafe.Add(a, uint32(ab))) = uint16(B)
	if C == 0 {
		goto d
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if uint32(bO-262) < uint32(B-C) {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if uint32(K) < uint32(bP) {
		goto n
	}
	ad = int32(uint32(ac) >> 2)
o:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ae = L - bQ + 262
	if uint32(ae) <= uint32(L) {
		goto p
	}
	af = 0
q:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if uint32(ag) < uint32(D) {
		goto r
	}
	ah = D
s:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	k = ai + L
	aj = K + k
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(aj-1))))
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	E = C
	l = K
	ak = ad
	r = bR
	s = bS
t:
	F = E + ai
	al = F + l
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if bV != r {
		q = l
		t = r
		u = s
		goto b
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(al-1))))
	if bW != s {
		q = l
		t = r
		u = s
		goto b
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if bX != bY {
		q = l
		t = r
		u = s
		goto b
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if bZ != b0 {
		q = l
		t = r
		u = s
		goto b
	}
	x = 0
u:
	n = k + x
	am = 3
	an = n + am
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	o = x + F
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(o+am))))
	if b1 != b2 {
		p = an
		goto a
	}
	ao = 4
	ap = n + ao
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(o+ao))))
	if b3 != b4 {
		p = ap
		goto a
	}
	aq = 5
	ar = n + aq
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(o+aq))))
	if b5 != b6 {
		p = ar
		goto a
	}
	as = 6
	at = n + as
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(o+as))))
	if b7 != b8 {
		p = at
		goto a
	}
	au = 7
	av = n + au
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(o+au))))
	if b9 != ca {
		p = av
		goto a
	}
	aw = 8
	ax = n + aw
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(o+aw))))
	if cb != cc {
		p = ax
		goto a
	}
	ay = 9
	az = n + ay
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(o+ay))))
	if cd != ce {
		p = az
		goto a
	}
	aA = x + 8
	aB = 10
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(n+aB))))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(o+aB))))
	if cf == cg {
		goto v
	}
w:
	p = aA + k + 2
a:
	aC = p - (k + 258)
	y = aC + 258
	if y <= l {
		q = l
		t = r
		u = s
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = E
	if ah <= y {
		goto x
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(y+k))))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(aC+k+257))))
	q = y
	t = ch
	u = ci
b:
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(bU+E&bT<<1))))
	if uint32(aD) <= uint32(af) {
		G = q
		goto e
	}
	aE = ak - 1
	if aE != 0 {
		E = aD
		l = q
		ak = aE
		r = t
		s = u
		goto t
	}
	G = q
e:
	if uint32(G) < uint32(D) {
		goto y
	}
	N = D
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = N
	O = N
A:
	if 3 <= uint32(O) {
		goto B
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(cI+cJ))))
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[33])))
	w = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[33]))) = aU + w
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[34])))
	aV = 0
	*(*uint8)(unsafe.Add(a, uint32(aU+cK))) = uint8(aV)
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[33]))) = aW + w
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[34])))
	*(*uint8)(unsafe.Add(a, uint32(aW+cL))) = uint8(aV)
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[33]))) = aX + w
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[34])))
	*(*uint8)(unsafe.Add(a, uint32(aX+cM))) = uint8(aT)
	aY = l0 + 148 + aT<<2
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(aY))))
	cO = cN + w
	*(*uint16)(unsafe.Add(a, uint32(aY))) = uint16(cO)
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = cP - w
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	aZ = cQ + w
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = aZ
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[33])))
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[35])))
	if cR != cS {
		goto c
	}
	V = aZ
f:
	a2 = 0
	W = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if a2 <= W {
		goto C
	}
	a3 = a2
D:
	Fn13299(m, l0, a3, V-W, 0)
	a = m.M
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = cZ
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(h)+28))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	if a4 == 16 {
		goto E
	}
	if a4 < 8 {
		goto F
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a9 + 1
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))))
	*(*uint8)(unsafe.Add(a, uint32(a9+c4))) = uint8(c5)
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = uint16(c6)
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	ba = c7 - 8
G:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = ba
F:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if uint32(bb) < uint32(bc) {
		goto H
	}
	e = bc
I:
	if e == 0 {
		goto g
	}
	if e != 0 {
		goto J
	}
K:
	da = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = da + e
	db = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = db + e
	dc = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = dc + e
	dd = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = dd - e
	bd = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bd - e
	if bd != e {
		goto g
	}
	de = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = de
g:
	df = *(*int32)(unsafe.Add(a, uint32(l0)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)+16))
	if dg != 0 {
		goto c
	}
	return 0
L:
	be = 2
	I = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if uint32(be) <= uint32(I) {
		goto M
	}
	bf = I
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[39]))) = bf
	if l1 == 4 {
		goto O
	}
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[33])))
	if dA == 0 {
		goto h
	}
	bt = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if bt <= Y {
		goto P
	}
	bu = bt
Q:
	Fn13299(m, l0, bu, I-Y, 0)
	a = m.M
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = dC
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(j)+28))
	bv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[36])))
	if bv == 16 {
		goto R
	}
	if bv < 8 {
		goto S
	}
	bA = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bA + 1
	dH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[37]))))
	*(*uint8)(unsafe.Add(a, uint32(bA+dH))) = uint8(dI)
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[38]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[37]))) = uint16(dJ)
	dK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[36])))
	bB = dK - 8
T:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[36]))) = bB
S:
	bC = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bD = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if uint32(bC) < uint32(bD) {
		goto U
	}
	g = bD
V:
	if g == 0 {
		goto i
	}
	if g != 0 {
		goto W
	}
X:
	dN = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = dN + g
	dO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = dO + g
	dP = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = dP + g
	dQ = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = dQ - g
	bE = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bE - g
	if bE != g {
		goto i
	}
	dR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = dR
i:
	dS = *(*int32)(unsafe.Add(a, uint32(l0)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+16))
	if dT != 0 {
		goto h
	}
	return 0
d:
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	O = cj
	goto A
l:
	Fn13280(m, l0)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if l1 != 0 {
		goto Y
	}
	if !(262 <= uint32(J)) {
		return 0
	}
Y:
	if J == 0 {
		goto L
	}
	if uint32(J) < 3 {
		goto d
	}
	goto m
n:
	ad = ac
	goto o
p:
	af = ae
	goto q
r:
	ah = ag
	goto s
v:
	if uint32(x+2) < 250 {
		x = aA
		goto u
	}
	goto w
x:
	G = y
	goto e
y:
	N = G
	goto z
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	U = cT + A
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = U
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a0 = cU + U
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = a1
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(a0+1))))
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = cV & int32(int64(cW)^int64(a1<<(uint(cX)%32)))
	if aN != aO {
		goto c
	}
	V = U
	goto f
B:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[33])))
	z = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[33]))) = aF + z
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[34])))
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	P = cl - cm
	*(*uint8)(unsafe.Add(a, uint32(aF+ck))) = uint8(P)
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[33]))) = aG + z
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[34])))
	co = int32(uint32(P) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(aG+cn))) = uint8(co)
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[33]))) = aH + z
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[34])))
	aI = O - 3
	*(*uint8)(unsafe.Add(a, uint32(aH+cp))) = uint8(aI)
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(aI&255)+uint32(_consts[40]))))
	aJ = l0 + 1176 + cq<<2
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(aJ))))
	cs = cr + z
	*(*uint16)(unsafe.Add(a, uint32(aJ))) = uint16(cs)
	Q = (P - z) & 65535
	if uint32(Q) < 256 {
		goto Z
	}
	aK = int32(uint32(Q)>>7) + 23307232
aa:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	aL = l0 + 2440 + ct<<2
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(aL))))
	cv = cu + 1
	*(*uint16)(unsafe.Add(a, uint32(aL))) = uint16(cv)
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	aM = cw - A
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[35])))
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[33])))
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if uint32(cx) < uint32(A) {
		goto j
	}
	if uint32(aM) < 3 {
		goto j
	}
	aP = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = A - aP
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	v = cy + aP
	R = A - 2
	aQ = cz
ab:
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = v
	H = 1
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(v+cE+2))))
	S = int32(int64(cG)^int64(aQ<<(uint(cF)%32))) & cD
	aR = cC + S<<(uint(H)%32)
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(aR))))
	*(*uint16)(unsafe.Add(a, uint32(cB+v&cA<<(uint(H)%32)))) = uint16(cH)
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = R
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = S
	*(*uint16)(unsafe.Add(a, uint32(aR))) = uint16(v)
	T = v + H
	aS = R - H
	if aS != -1 {
		v = T
		R = aS
		aQ = S
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = T
	if aN != aO {
		goto c
	}
	V = T
	goto f
Z:
	aK = 23306976 + Q
	goto aa
C:
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a3 = cY + W
	goto D
E:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a6 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a5 + a6
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))))
	*(*uint8)(unsafe.Add(a, uint32(a5+c0))) = uint8(c1)
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a7 + a6
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))))
	*(*uint8)(unsafe.Add(a, uint32(a7+c2))) = uint8(c3)
	a8 = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = uint16(a8)
	ba = a8
	goto G
H:
	e = bb
	goto I
J:
	c8 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, c8, c9, e)
	goto K
M:
	bf = be
	goto N
O:
	bg = 0
	X = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if bg <= X {
		goto ac
	}
	bh = bg
ad:
	Fn13299(m, l0, bh, I-X, 1)
	a = m.M
	di = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = di
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(i)+28))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[36])))
	if bi == 16 {
		goto ae
	}
	if bi < 8 {
		goto af
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bn + 1
	dn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[37]))))
	*(*uint8)(unsafe.Add(a, uint32(bn+dn))) = uint8(do)
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[37]))) = uint16(dp)
	dq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[36])))
	bo = dq - 8
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[36]))) = bo
af:
	bp = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bq = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if uint32(bp) < uint32(bq) {
		goto ah
	}
	f = bq
ai:
	if f == 0 {
		goto k
	}
	if f != 0 {
		goto aj
	}
ak:
	dt = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = dt + f
	du = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = du + f
	dv = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = dv + f
	dw = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = dw - f
	br = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = br - f
	if br != f {
		goto k
	}
	dx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dx
k:
	dy = *(*int32)(unsafe.Add(a, uint32(l0)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+16))
	if dz != 0 {
		goto al
	}
	bs = 2
am:
	return bs
ac:
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bh = dh + X
	goto ad
ae:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bk = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bj + bk
	dj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[37]))))
	*(*uint8)(unsafe.Add(a, uint32(bj+dj))) = uint8(dk)
	bl = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bl + bk
	dl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))))
	*(*uint8)(unsafe.Add(a, uint32(bl+dl))) = uint8(dm)
	bm = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[37]))) = uint16(bm)
	bo = bm
	goto ag
ah:
	f = bp
	goto ai
aj:
	dr = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ds = *(*int32)(unsafe.Add(a, uint32(c)+16))
	base.MemoryCopy(m, dr, ds, f)
	goto ak
al:
	bs = 3
	goto am
h:
	return 1
P:
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bu = dB + Y
	goto Q
R:
	bw = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bx = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bw + bx
	dD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[37]))))
	*(*uint8)(unsafe.Add(a, uint32(bw+dD))) = uint8(dE)
	by = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = by + bx
	dF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[38]))))
	*(*uint8)(unsafe.Add(a, uint32(by+dF))) = uint8(dG)
	bz = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[37]))) = uint16(bz)
	bB = bz
	goto T
U:
	g = bC
	goto V
W:
	dL = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(d)+16))
	base.MemoryCopy(m, dL, dM, g)
	goto X
}
func Fn15671(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, al, b, am, an, C, ao, ap, aq, ar, as, at, au, o, av, aw int32
	var ax, ay, D, az, aA, E, aB, p, F, G, H, aC, I, q, J, aD int32
	var aE, K, L, aF, aG, aH, N, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, aT, aU, aV, aW, aX, O, aY, aZ, a0, a1, r, P, a2, a3 int32
	var a4, a5, s, a6, Q, a7, a8, a9, ba, t, bb, u, bc, e, k, R int32
	var S, bd, be, bf, bg, bh, bi, bj, bk, bl, v, bm, T, bn, bo, U int32
	var bp, V, bq, w, W, br, bs, bt, x, bu, bv, bw, bx, X, by, bz int32
	var Y, bA, g, h, bB, bC, bD, bE, bF, bG, bH, Z, bI, bJ, bK, c int32
	var aa, ab, bL, ac, bM, ad, bN, y, bO, bP, bQ, z, bR, f, ae, bS int32
	var bT, bU, bV, af, bW, bX, bY, bZ, ag, b0, b1, b2, b3, ah, b4, b5 int32
	var b6, b7, ai, b8, b9, ca, cb, cc, cd, A, ce, i, aj, cf, cg, ch int32
	var ci, cj, ck, l, cl, cm, cn, co, ak, cp, cq, cr, cs, ct, B, cu int32
	var d, cv, cw, cx, n int32
	_, _, _, _, _, _ = a0, a2, a7, bC, bJ, cq
	j = 0
	al = m.G0
	b = al - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	if l0 == j {
		goto m
	}
	Fn15647(m, l0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l2
	if l1 != 0 {
		goto n
	}
	a0 = Fn14963(m)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r == 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if P == 0 {
		goto o
	}
	Q = *(*int32)(unsafe.Add(a, uint32(P)+48))
	if Q == 0 {
		goto h
	}
	if r == Q {
		goto h
	}
	a7 = Fn14966(m)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	Fn14960(m, 8984631, 697, 8474502)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	t = 0
	Fn14961(m, 6, 786691, t, t)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	d = t
b:
	Fn15647(m, l0)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	cw = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn15461(m, cw)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	n = d
f:
	m.G0 = b + 80
	return n
m:
	Fn14959(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn14960(m, 8984631, 586, 8474502)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	C = 0
	Fn14961(m, 6, 786690, C, C)
	a = m.M
	ao = m.ExcPending
	if ao == 0 {
		n = -1
		goto f
	}
a:
	return 0
p:
	cq = Fn14966(m)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	Fn14960(m, 8984631, 705, 8474502)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	B = 0
	Fn14961(m, 6, 134, B, B)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	d = B
	goto b
q:
	Fn14959(m)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	Fn14960(m, 8984631, 602, 8474502)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	ak = 0
	Fn14961(m, 6, 154, ak, ak)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	d = j
	goto b
d:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn15461(m, cl)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	n = l
	goto f
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ac == 0 {
		goto r
	}
	bM = *(*int32)(unsafe.Add(a, uint32(ac)+108))
	ad = bM
s:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, ad, bN)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = y
	if y == 0 {
		goto t
	}
	if l2&(l2-1) != 0 {
		goto u
	}
	if ab != 0 {
		goto v
	}
	f = 9355702
w:
	switch base.I32_ctz(l2) - 4 {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto z
	default:
	case 10:
		goto A
	case 11:
		goto B
	}
u:
	Fn14959(m)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	Fn14960(m, 8984631, 843, 8474502)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	A = 0
	Fn14961(m, 6, 134, A, A)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	d = A
	goto b
n:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if aq == 0 {
		goto q
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	at = *(*int32)(unsafe.Add(a, uint32(as)+12))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = Fn15458(m, ar, at, au)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	if o != 0 {
		goto C
	}
	E = j
D:
	Fn15461(m, o)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	p = E
E:
	F = 0
	if p == F {
		l = F
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if G != 0 {
		goto F
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	aN = Fn15087(m, aJ, aK, 0, aM)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN != 0 {
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aQ = Fn15457(m, aP, 12)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = Fn15087(m, aS, aT, 0, aQ)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU != 0 {
		goto g
	}
	Fn14959(m)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	Fn14960(m, 8984631, 670, 8474502)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	O = 0
	Fn14961(m, 6, 228, O, O)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	l = -2
	goto d
C:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	D = Fn15592(m, aw, ax, b+76, ay)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aA != 0 {
		p = D
		goto E
	}
	E = D
	goto D
g:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = aZ + 1
	c = l1
	aa = p
	goto i
F:
	H = m.T0[G].(func(*base.Module) int32)(m)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I == 0 {
		goto j
	}
	q = H
	J = I
G:
	aD = Fn15650(m, l0, J)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		goto H
	}
	aF = *(*int32)(unsafe.Add(a, uint32(q)))
	if aF != 0 {
		goto g
	}
j:
	Fn14959(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn14960(m, 8984631, 643, 8474502)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	N = 0
	Fn14961(m, 6, 228, N, N)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	l = -2
	goto d
H:
	K = q + 4
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if L != 0 {
		q = K
		J = L
		goto G
	}
	goto j
I:
	bJ = Fn14964(m)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	c = g
	aa = h
	goto i
e:
	bC = Fn14964(m)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn15461(m, bE)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	Fn14959(m)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	Fn14960(m, 8984631, 863, 8474502)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	Z = 0
	Fn14961(m, 6, 150, Z, Z)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	n = -2
	goto f
o:
	a2 = Fn14966(m)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	Fn14960(m, 8984631, 687, 8474502)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	s = 0
	Fn14961(m, 6, 154, s, s)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	d = s
	goto b
h:
	u = Fn15457(m, r, 12)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if u == 0 {
		goto p
	}
	e = 0
	k = 1
J:
	if e == 0 {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)+16))
	S = 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = R - S
	if S < R {
		goto k
	}
	bd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Fn15841(m, bd, 8984631, 464)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn15975(m, bf)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	Fn15841(m, e, 8984631, 467)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
k:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn15461(m, bi)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	if k == 1 {
		goto K
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	U = *(*int32)(unsafe.Add(a, uint32(bo)+20))
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	V = Fn15082(m, U, 12, u, bp, 10055, 10056, 10057)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if V == 0 {
		goto e
	}
	w = V
	W = U
L:
	br = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x = Fn15458(m, W, bs, bt)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	if x == 0 {
		goto M
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	X = Fn15592(m, bv, bw, b+76, bx)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bz != 0 {
		g = w
		h = X
		goto l
	}
	Y = X
N:
	Fn15461(m, x)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	g = w
	h = Y
l:
	if uint32(k) <= 1 {
		goto O
	}
P:
	if h != 0 {
		goto I
	}
	Fn15666(m, g)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto e
K:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = Fn15080(m, bk, 12, u, bl, 10055, 10056, 10057)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if v != 0 {
		bn = *(*int32)(unsafe.Add(a, uint32(v)+12))
		w = v
		W = bn
		goto L
	}
	T = 0
	g = T
	h = T
	goto l
M:
	Y = 0
	goto N
O:
	if h == 0 {
		e = g
		k = k + 1
		goto J
	}
	goto P
r:
	ad = 0
	goto s
t:
	Fn14959(m)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	Fn14960(m, 8984631, 792, 8474502)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	z = 0
	Fn14961(m, 6, 134, z, z)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	d = z
	goto b
c:
	aj = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, y, aa, 0)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if aj <= 0 {
		goto Q
	}
	cj = Fn15663(m, l0)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	l = cj
	goto d
v:
	f = ab
	goto w
z:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if ai != 0 {
		i = ai
		goto c
	}
	Fn14959(m)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	Fn14960(m, 8984631, 835, 8474502)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ca
	Fn14961(m, 6, 237, 8560586, b - -64)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	d = -2
	goto b
B:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if ah != 0 {
		i = ah
		goto c
	}
	Fn14959(m)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	Fn14960(m, 8984631, 826, 8474502)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b6
	Fn14961(m, 6, 237, 8560659, b+48)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	d = -2
	goto b
y:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if ag != 0 {
		i = ag
		goto c
	}
	Fn14959(m)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	Fn14960(m, 8984631, 817, 8474502)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b2
	Fn14961(m, 6, 237, 8560530, b+32)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	d = -2
	goto b
A:
	af = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if af != 0 {
		i = af
		goto c
	}
	Fn14959(m)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	Fn14960(m, 8984631, 808, 8474502)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bY
	Fn14961(m, 6, 237, 8560734, b+16)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	d = -2
	goto b
x:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ae != 0 {
		i = ae
		goto c
	}
	Fn14959(m)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	Fn14960(m, 8984631, 799, 8474502)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = bU
	Fn14961(m, 6, 237, 8560643, b)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	d = -2
	goto b
Q:
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ch = *(*int32)(unsafe.Add(a, uint32(c)+104))
	m.T0[ch].(func(*base.Module, int32))(m, cg)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	d = aj
	goto b
}
func Fn15706(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var v, bg, c, bh, i, bi, w, ak, al, j, o, x, bj, k, bk, y int32
	var am, bl, J, d, an, b, bm, p, ao, bn, ap, bo, z, bp, A, bq int32
	var l, br, aq, bs, q, bt, K, ar, bu, bv, L, bw, bx, N, by, bz int32
	var O, as, at, bA, au, av, aw, ax, ay, az, bB, aA, aB, P, bC, bD int32
	var bE, bF, aC, aD, B, aE, bG, Q, bH, bI, bJ, bK, C, r, bL, D int32
	var bM, bN, aF, aG, bO, bP, bQ, aH, aI, bR, bS, bT, aJ, aK, bU, bV int32
	var bW, aL, bX, bY, bZ, b0, b1, b2, aM, aN, b3, aO, R, b4, b5, b6 int32
	var b7, aP, S, aQ, b8, T, b9, ca, cb, s, aR, aS, U, E, cc, t int32
	var aT, aU, aV, cd, ce, V, W, aW, aX, aY, aZ, a0, F, G, cf, n int32
	var u, e, cg, h, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, a1, cr int32
	var cs, ct, a2, cu, cv, cw, a3, cx, a4, cy, a5, cz, cA, cB, cC, cD int32
	var cE, cF, cG, cH, cI, cJ, X, a6, a7, Y, f, g, a8, cK, a9, Z int32
	var cL, H, ba, I, aa, ab, bb, bc, cM, cN, ac, ad, ae, bd, cO, cP int32
	var af, cQ, cR, be, bf, ag, ah, ai, aj, cS, cT, cU int32
	v = 0
	bg = m.G0
	c = bg - 208
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = -1
	if l2 == v {
		goto v
	}
	i = v
w:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l5))) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if ak != 0 {
		o = l4
		x = ak
		goto f
	}
	if 2047 < uint32(l3) {
		goto x
	}
	al = 160
y:
	if l4 != 0 {
		goto z
	}
	j = al
A:
	if j == 160 {
		goto B
	}
	if j != 256 {
		goto C
	}
	o = j
	x = 9171529
f:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	k = Fn15034(m, l0, x, bj)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if k != 0 {
		goto D
	}
E:
	y = 0
	ag = y
	ah = y
	ai = y
	aj = y
i:
	Fn14316(m, ah)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	Fn14405(m, ag)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	Fn15012(m, aj)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	m.G0 = c + 208
	return ai
v:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	i = bh
	goto w
D:
	am = Fn15111(m, k)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if am <= 0 {
		goto F
	}
	if uint32(l3) <= 511 {
		goto G
	}
	if o != 0 {
		goto H
	}
	J = am << 3
I:
	d = int32(uint32(J) >> 3)
	if J&-72 == 160 {
		goto j
	}
	if d == 32 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 32
	p = 0
d:
	ao = 0
	ag = ao
	ah = ao
	ai = p
	aj = k
	goto i
x:
	al = 256
	goto y
z:
	j = l4
	goto A
B:
	o = j
	x = 9201853
	goto f
C:
	if j != 224 {
		*(*int32)(unsafe.Add(a, uint32(l5))) = 32
		goto E
	}
	o = j
	x = 9181528
	goto f
a:
	return 0
J:
	Fn14317(m, b)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	ap = Fn14319(m, b)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	z = Fn14319(m, b)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	A = Fn14319(m, b)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	l = Fn14319(m, b)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	aq = Fn14319(m, b)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	q = Fn14319(m, b)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	K = (l3 + 63) & -64
	ar = K - 1
	bu = Fn14419(m, q, 23344248, ar)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu == 0 {
		goto b
	}
	if l2 != 0 {
		goto K
	}
	N = i & 1
	if N == 0 {
		goto k
	}
	if w != 0 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 512
b:
	Y = 0
l:
	f = 0
	g = Y
c:
	if b != 0 {
		goto N
	}
m:
	ag = f
	ah = b
	ai = g
	aj = k
	goto i
F:
	p = 0
	goto d
G:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 131072
	p = 0
	goto d
H:
	J = o
	goto I
j:
	if w == 0 {
		goto n
	}
	if uint32(bi) < uint32(d) {
		goto O
	}
	if d == 0 {
		goto n
	}
	base.MemoryCopy(m, c+48, w, d)
n:
	an = 0
	b = Fn14312(m, l0)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if b != 0 {
		goto J
	}
	p = an
	goto d
O:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 262144
	p = 0
	goto d
g:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	if O != 0 {
		goto P
	}
	at = as
Q:
	if at == 0 {
		goto R
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = as
	u = cf
S:
	e = Fn14404(m)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	h = 0
	ch = Fn14406(m, e, n, b)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if ch == 0 {
		f = e
		g = h
		goto c
	}
	if l2 != 0 {
		goto T
	}
	if i&2 != 0 {
		goto U
	}
V:
	cI = Fn15156(m, l6, 3, 1)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if cI == 0 {
		f = e
		g = h
		goto c
	}
	X = e
o:
	a6 = 2
	if i&a6 != 0 {
		goto W
	}
	a7 = 1
X:
	f = X
	g = a7
	goto c
K:
	L = 0
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(bw == L) == base.B2i32(bx != L) {
		*(*int32)(unsafe.Add(a, uint32(l5))) = 2048
		f = L
		g = an
		goto c
	}
	O = i & 1
	goto g
k:
	if i&2 == 0 {
		O = N
		goto g
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bz != 0 {
		O = N
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1024
	goto b
L:
	by = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if 0 <= by {
		goto k
	}
	goto M
P:
	at = 0
	goto Q
R:
	bA = base.I32_div_u_s(ar, int32(160))
	au = 1
	av = K<<2 - au
	aw = d - au
	ax = aw + (c + 80)
	ay = base.B2i32(w != 0)
	az = v
Y:
	if b == 0 {
		goto Z
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aA = bB
aa:
	aB = ay
	P = az
ab:
	bC = Fn15156(m, l6, 0, P)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if bC == 0 {
		goto b
	}
	if aB&1 == 0 {
		goto ac
	}
ad:
	aC = 0
	aD = base.B2i32(d == aC)
	if aD == aC {
		goto ae
	}
af:
	if aD == 0 {
		goto ag
	}
ah:
	if d == 0 {
		goto p
	}
	B = aw
ai:
	aE = c + 16 + B
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	Q = bG + 1
	*(*uint8)(unsafe.Add(a, uint32(aE))) = uint8(Q)
	if B <= 0 {
		goto p
	}
	if Q&255 != Q {
		B = B - 1
		goto ai
	}
p:
	bH = Fn15032(m, c+48, d, c+80, 0, k)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH == 0 {
		goto b
	}
	bJ = Fn15032(m, c+16, d, c+144, 0, k)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ == 0 {
		goto b
	}
	if d != 0 {
		goto aj
	}
ak:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	bY = bX | 128
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(bY)
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	b0 = bZ | 1
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(b0)
	b1 = Fn14349(m, c+80, d, A)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if b1 == 0 {
		goto b
	}
	aM = P + 1
	aN = Fn15161(m, A, b, l6)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if aN <= 0 {
		goto al
	}
	R = 0
	b4 = Fn15156(m, l6, 2, R)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if b4 == 0 {
		Y = R
		goto l
	}
	b6 = Fn15156(m, l6, 3, 0)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if b6 == 0 {
		Y = R
		goto l
	}
	if l2 != 0 {
		S = av
		goto q
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if aP <= av {
		S = aP
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 4096
	goto b
am:
	b9 = Fn15156(m, l6, 2, 1)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if b9 == 0 {
		goto b
	}
	if l2 != 0 {
		goto r
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if S != cb {
		goto an
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if s != 0 {
		goto ao
	}
	aR = 0
ap:
	if aR == 0 {
		goto aq
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if U != 0 {
		goto ar
	}
	E = 1
as:
	cc = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if U != cc {
		F = E
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if aT < t {
		F = E
		goto e
	}
	if U != 0 {
		goto at
	}
	aU = -1
au:
	if t < aT {
		goto s
	}
	if t <= 0 {
		goto av
	}
	aV = t<<2 - 4
	cd = *(*int32)(unsafe.Add(a, uint32(l)))
	ce = *(*int32)(unsafe.Add(a, uint32(s)))
	V = aV + cd
	W = ce + aV
	aW = t + 1
aw:
	aX = *(*int32)(unsafe.Add(a, uint32(V)))
	aY = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(aY) < uint32(aX) {
		F = E
		goto e
	}
	if uint32(aX) < uint32(aY) {
		goto s
	}
	aZ = 4
	a0 = aW - 1
	if 2 <= a0 {
		V = V - aZ
		W = W - aZ
		aW = a0
		goto aw
	}
	G = 0
h:
	if G == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 8192
	goto b
Z:
	aA = 0
	goto aa
ac:
	bE = Fn16293(m, aA, c+48, d, 0)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE <= 0 {
		goto b
	}
	goto ad
ae:
	base.MemoryCopy(m, c+16, c+48, d)
	goto af
ag:
	base.MemoryCopy(m, c+144, c+48, d)
	goto ah
aj:
	C = 0
ax:
	r = c + 80 + C
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	D = c + 144 + C
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	bN = bL ^ bM
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(bN)
	aF = 1
	aG = r + aF
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(D+aF))))
	bQ = bO ^ bP
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(bQ)
	aH = 2
	aI = r + aH
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(D+aH))))
	bT = bR ^ bS
	*(*uint8)(unsafe.Add(a, uint32(aI))) = uint8(bT)
	aJ = 3
	aK = r + aJ
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(D+aJ))))
	bW = bU ^ bV
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(bW)
	aL = C + 4
	if d != aL {
		C = aL
		goto ax
	}
	goto ak
al:
	aO = 0
	if aN == aO {
		aB = aO
		P = aM
		goto ab
	}
	goto b
q:
	aQ = Fn15704(m, b, k, S, bA, c+16, d, A, l, K, l6, c+12, l5)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if !(aQ <= 0) {
		goto am
	}
	T = 0
	if aQ != -1 {
		ay = T
		az = aM
		goto Y
	}
	f = T
	g = T
	goto c
r:
	if i&3 == 1 {
		X = 0
		goto o
	}
	n = l
	u = A
	goto S
an:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 65536
	goto b
ao:
	aR = l
	goto ap
aq:
	if l != 0 {
		goto ay
	}
	aS = base.B2i32(s != 0)
az:
	G = aS
	goto h
ay:
	aS = -1
	goto az
ar:
	E = -1
	goto as
e:
	G = F
	goto h
at:
	aU = 1
	goto au
s:
	F = aU
	goto e
av:
	G = 0
	goto h
T:
	cj = Fn14383(m, q, n, 23344248)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if cj == 0 {
		f = e
		g = h
		goto c
	}
	cl = Fn14329(m, ap, 0, q, u, b)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if cl == 0 {
		f = e
		g = h
		goto c
	}
	cn = Fn15705(m, b, e, z, aq, n, ap, q, c+8)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if cn == 0 {
		f = e
		g = h
		goto c
	}
	cp = Fn15156(m, l6, 3, 1)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if cp == 0 {
		f = e
		g = h
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if a1 != n {
		goto aA
	}
aB:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if a2 != u {
		goto aC
	}
aD:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a3 != z {
		goto aE
	}
	a5 = z
aF:
	cz = *(*int32)(unsafe.Add(a, uint32(l1)))
	if cz == 0 {
		f = e
		g = h
		goto c
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if cA == 0 {
		f = e
		g = h
		goto c
	}
	if a5 == 0 {
		f = e
		g = h
		goto c
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cC = Fn15697(m, l1, c+48, d, cB)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if cC == 0 {
		f = e
		g = h
		goto c
	}
	cE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = cE
	X = e
	goto o
aA:
	Fn14339(m, a1)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = Fn14343(m, n)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = cs
	goto aB
aC:
	Fn14339(m, a2)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	cv = Fn14343(m, u)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cv
	goto aD
aE:
	Fn14339(m, a3)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	a4 = Fn14343(m, z)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = a4
	a5 = a4
	goto aF
U:
	cF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cG = Fn15709(m, b, e, n, u, cF, aq, l5)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if cG == 0 {
		f = e
		g = h
		goto c
	}
	goto V
W:
	a7 = a6
	goto X
N:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if a8 != 0 {
		goto aG
	}
	cK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a9 = cK - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a9
	Z = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	H = *(*int32)(unsafe.Add(a, uint32(cL+a9<<2)))
	if uint32(Z) <= uint32(H) {
		goto t
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+12))
	I = Z - H
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ba - I
	aa = 1
	ab = (ba - aa) & 15
	if I&aa == 0 {
		ac = I
		ad = ab
		goto u
	}
	bb = 1
	bc = I - bb
	if ab != 0 {
		ac = bc
		ad = ab - bb
		goto u
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cN
	ac = bc
	ad = 15
u:
	if Z == H+aa {
		goto t
	}
	ae = ad
	bd = ac
aH:
	if ae == 0 {
		goto aI
	}
	af = ae - 1
aJ:
	if af != 0 {
		goto aK
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cR
	be = 15
aL:
	bf = bd - 2
	if bf != 0 {
		ae = be
		bd = bf
		goto aH
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H
	goto m
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a8 - 1
	goto m
aI:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cP
	af = 15
	goto aJ
aK:
	be = af - 1
	goto aL
}
func Fn16202(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, aN, c, aO, aP, ab, aQ, p, aR, O, aS, ac, aT, aU, aV, ad int32
	var aW, aX, aY, aZ, P, ae, af, a0, a1, a2, a3, a4, ag, a5, ah, ai int32
	var aj, a6, a7, a8, a9, ak, ba, al, bb, bc, bd, am, be, an, bf, ao int32
	var ap, aq, q, bg, f, bh, bi, bj, bk, bl, bm, Q, bn, ar, R, C int32
	var bo, bp, as, bq, t, br, bs, bt, S, bu, T, bv, bw, D, bx, by int32
	var bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, g, h, d, i, o, x int32
	var j, bJ, at, y, E, bK, bL, bM, F, bN, bO, au, bP, av, bQ, bR int32
	var e, bS, bT, bU, aw, bV, bW, bX, U, bY, G, bZ, b0, b1, b2, b3 int32
	var b4, b5, b6, b7, b8, H, b9, ca, cb, cc, ax, ay, cd, ce, cf, cg int32
	var ch, ci, cj, ck, cl, az, V, cm, aA, cn, co, cp, cq, cr, cs, aB int32
	var z, I, ct, cu, cv, u, J, cw, aC, cx, cy, aD, cz, aE, v, cA int32
	var aF, cB, cC, W, cD, cE, cF, K, cG, cH, cI, cJ, cK, cL, cM, cN int32
	var aG, cO, aH, X, cP, aI, cQ, cR, w, cS, cT, cU, cV, cW, cX, A int32
	var cY, aJ, cZ, c0, c1, c2, c3, c4, c5, c6, Y, c7, aK, c8, c9, aL int32
	var da, B, Z, db, dc, aM, dd, L, de, df, aa, r, s, k, l, n int32
	var dg, dh, di, dj, dk, N int32
	_, _, _, _, _, _, _ = bW, b5, ca, cQ, cZ, c8, db
	b = 0
	aN = m.G0
	c = aN - 112
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = b
	if l0 == b {
		goto t
	}
	if l0 != 0 {
		goto u
	}
	p = 0
v:
	if p == 0 {
		goto w
	}
	aR = *(*int32)(unsafe.Add(a, uint32(p)))
	O = aR
x:
	if p == 0 {
		goto y
	}
	aS = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ac = aS
z:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if aT == 0 {
		goto A
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aY = Fn16077(m, aX)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	switch aY - 21 {
	case 0:
		h = b
		d = b
		i = b
		o = b
		x = b
		j = b
		goto e
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		goto D
	case 4:
		goto E
	default:
	}
	Fn14959(m)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	Fn14960(m, 8976244, 293, 8475279)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	am = 0
	Fn14961(m, 33, 112, am, am)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	r = b
	s = b
d:
	k = 0
	l = r
	n = s
b:
	Fn14084(m, l)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	Fn15057(m, n)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	di = *(*int32)(unsafe.Add(a, uint32(c)+104))
	Fn14256(m, di)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	Fn14256(m, k)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	N = 0
i:
	m.G0 = c + 112
	return N
t:
	Fn14959(m)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	Fn14960(m, 8976244, 237, 8475279)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	ab = 0
	Fn14961(m, 33, 143, ab, ab)
	a = m.M
	aQ = m.ExcPending
	if aQ == 0 {
		N = b
		goto i
	}
a:
	return 0
u:
	p = l0 + 24
	goto v
w:
	O = 0
	goto x
y:
	ac = 0
	goto z
A:
	Fn14959(m)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	Fn14960(m, 8976244, 255, 8475279)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	ad = 0
	Fn14961(m, 33, 122, ad, ad)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	N = b
	goto i
e:
	if h == 0 {
		goto F
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(h)))
	at = bJ
G:
	if 0 < at {
		goto H
	}
I:
	if x != 0 {
		goto J
	}
K:
	if i == 0 {
		w = b
		goto j
	}
	e = Fn14229(m, 23371924)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if e == 0 {
		goto L
	}
	bW = Fn14237(m, e, 129, 0, c+12)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if i == 0 {
		goto M
	}
	bY = *(*int32)(unsafe.Add(a, uint32(i)+12))
	G = bY
N:
	bZ = Fn15102(m, i)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = Fn16067(m, bZ)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = b1
	if 0 < G {
		goto O
	}
P:
	b5 = Fn14963(m)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = Fn15108(m, i)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	H = Fn15078(m, O, b7, ac)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ca = Fn14964(m)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if H != 0 {
		goto Q
	}
	ax = i
R:
	ay = 0
	cd = Fn15060(m, cc, ax, ay, ay, 1)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if cd <= 0 {
		goto S
	}
	Fn15057(m, H)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ch = Fn15076(m, cg, c+32)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if ch <= 0 {
		k = e
		l = d
		n = b
		goto b
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ck = Fn15060(m, cj, 0, c+32, c+16, 1)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if ck <= 0 {
		k = e
		l = d
		n = b
		goto b
	}
	if G <= 0 {
		goto o
	}
	az = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if az == 0 {
		goto T
	}
	aA = az
U:
	cn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	co = Fn15095(m, cn, aA)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if 0 < co {
		goto o
	}
	cq = *(*int32)(unsafe.Add(a, uint32(o)+4))
	Fn14156(m, cq)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 0
	k = e
	l = d
	n = b
	goto b
p:
	q = *(*int32)(unsafe.Add(a, uint32(ao)))
	bg = m.G0
	f = bg - 16
	m.G0 = f
	bh = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bi = Fn16077(m, bh)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi == 21 {
		goto V
	}
	bk = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bl = Fn16077(m, bk)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if uint32(bl-21) < 6 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if Q == 0 {
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bn != 4 {
		goto f
	}
	ar = Q + 4
W:
	R = *(*int32)(unsafe.Add(a, uint32(ar)))
	if R == 0 {
		goto f
	}
	C = Fn14082(m, R)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if C == 0 {
		goto q
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(R)+12)))
	if bp&16 == 0 {
		g = C
		goto c
	}
	as = 0
	Fn14085(m, C, as, as)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	g = C
c:
	m.G0 = f + 16
	h = aq
	d = g
	i = b
	o = b
	x = ap
	j = b
	goto e
B:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bf = *(*int32)(unsafe.Add(a, uint32(an)+4))
	ao = an + 20
	ap = b
	aq = bf
	goto p
E:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bb = *(*int32)(unsafe.Add(a, uint32(al)+4))
	ao = al + 8
	ap = bb
	aq = 0
	goto p
C:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if aj != 0 {
		goto X
	}
	Fn14959(m)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Fn14960(m, 8976244, 282, 8475279)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ak = 0
	Fn14961(m, 33, 116, ak, ak)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	r = b
	s = b
	goto d
D:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ae = *(*int32)(unsafe.Add(a, uint32(P)+20))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if af != 0 {
		goto Y
	}
	Fn14959(m)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	Fn14960(m, 8976244, 273, 8475279)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	ag = 0
	Fn14961(m, 33, 116, ag, ag)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	r = b
	s = b
	goto d
Y:
	a0 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(P)+24))
	a2 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	h = a0
	d = b
	i = af
	o = a2
	x = 0
	j = a1
	goto e
X:
	a6 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	h = 0
	d = b
	i = aj
	o = a7
	x = b
	j = a6
	goto e
q:
	g = 0
	goto c
f:
	t = 0
	br = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bs = Fn16077(m, br)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if uint32(bs-21) < 6 {
		g = t
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if S == 0 {
		g = t
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(S)))
	if bu != 16 {
		g = t
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if T == 0 {
		g = t
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(T)))
	if bv <= 0 {
		g = t
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, uint32(T)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bw
	D = Fn14086(m, 4)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if D == 0 {
		g = t
		goto c
	}
	by = *(*int32)(unsafe.Add(a, uint32(q)+20))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = Fn14075(m, f+12, f+8, f+4, f, bA)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB != 32 {
		goto k
	}
	bD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bD != 16 {
		goto k
	}
	bE = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bG = Fn14081(m, D, bE, bF)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG == 0 {
		goto k
	}
	g = D
	goto c
V:
	ar = q + 20
	goto W
k:
	Fn14084(m, D)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto q
F:
	at = -1
	goto G
H:
	y = 0
Z:
	E = 0
	if h == E {
		F = E
		goto l
	}
	if y < 0 {
		F = E
		goto l
	}
	bK = *(*int32)(unsafe.Add(a, uint32(h)))
	if bK <= y {
		F = E
		goto l
	}
	bL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(bL+y<<2)))
	F = bM
l:
	bN = Fn16203(m, c+104, F, p)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if bN == 0 {
		r = d
		s = b
		goto d
	}
	au = y + 1
	if h == 0 {
		goto aa
	}
	bP = *(*int32)(unsafe.Add(a, uint32(h)))
	av = bP
ab:
	if au < av {
		y = au
		goto Z
	}
	goto I
aa:
	av = -1
	goto ab
m:
	r = d
	s = aa
	goto d
J:
	bQ = Fn16203(m, c+104, x, p)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if bQ == 0 {
		aa = b
		goto m
	}
	goto K
g:
	Fn15645(m, v)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	Fn15841(m, L, 8976244, 178)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	k = e
	l = d
	n = aF
	goto b
j:
	if l1 != 0 {
		B = l1
		goto h
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cT = Fn16077(m, cS)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	if cT == 22 {
		goto ac
	}
ad:
	if d == 0 {
		goto r
	}
	cX = *(*int32)(unsafe.Add(a, uint32(d)))
	if cX <= 0 {
		goto r
	}
	A = Fn14229(m, 23329356)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	if A == 0 {
		aa = w
		goto m
	}
	aJ = 0
	cZ = Fn14237(m, A, 130, aJ, aJ)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(d)))
	c3 = Fn14242(m, A, c1, c2)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if c3 == c5 {
		B = A
		goto h
	}
	Fn14256(m, A)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	r = d
	s = w
	goto d
L:
	Fn14959(m)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	Fn14960(m, 8976244, 311, 8475279)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	aw = 0
	Fn14961(m, 33, 524320, aw, aw)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	k = e
	l = d
	n = b
	goto b
M:
	G = 0
	goto N
O:
	b3 = Fn16293(m, O, c+16, G, 0)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if b3 <= 0 {
		k = e
		l = d
		n = b
		goto b
	}
	goto P
Q:
	ax = H
	goto R
S:
	k = e
	l = d
	n = H
	goto b
o:
	if j == 0 {
		goto ae
	}
	cs = *(*int32)(unsafe.Add(a, uint32(j)))
	aB = cs
af:
	if 0 < aB {
		goto ag
	}
	X = b
ah:
	Fn15844(m, c+32, U)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if aI == 0 {
		goto ai
	}
	cQ = Fn14252(m, aI, e)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	w = X
	goto j
T:
	V = Fn14131(m, 23328344)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = V
	if V == 0 {
		k = e
		l = d
		n = b
		goto b
	}
	aA = V
	goto U
ae:
	aB = -1
	goto af
ag:
	z = 0
aj:
	I = 0
	if j == I {
		u = I
		goto n
	}
	if z < 0 {
		u = I
		goto n
	}
	ct = *(*int32)(unsafe.Add(a, uint32(j)))
	if ct <= z {
		u = I
		goto n
	}
	cu = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(cu+z<<2)))
	u = cv
n:
	J = *(*int32)(unsafe.Add(a, uint32(u)+20))
	cw = *(*int32)(unsafe.Add(a, uint32(u)+16))
	aC = Fn16834(m, cw)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	if aC == 0 {
		goto s
	}
	if J == 0 {
		goto ak
	}
	cy = *(*int32)(unsafe.Add(a, uint32(J)))
	aD = cy
al:
	if J == 0 {
		goto am
	}
	cz = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aE = cz
an:
	v = Fn15646(m, aD, aC, aE)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if v == 0 {
		goto s
	}
	aF = 0
	cB = Fn14979(m, v)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	if cB <= 0 {
		goto ao
	}
	W = 0
	cD = Fn14984(m, v, W, c+108, c+32, U)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if cD <= 0 {
		L = W
		goto g
	}
	cF = *(*int32)(unsafe.Add(a, uint32(c)+108))
	K = Fn15838(m, cF, 8976244, 164)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if K == 0 {
		L = W
		goto g
	}
	cH = Fn14984(m, v, K, c+108, c+32, U)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	if 0 < cH {
		goto ap
	}
	L = K
	goto g
aq:
	X = aF
	goto ah
ap:
	cJ = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(c)+108))
	Fn14085(m, cJ, K, cK)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	Fn15645(m, v)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	Fn15841(m, 0, 8976244, 178)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	aG = z + 1
	if j == 0 {
		goto ar
	}
	cO = *(*int32)(unsafe.Add(a, uint32(j)))
	aH = cO
as:
	if aG < aH {
		z = aG
		goto aj
	}
	goto aq
s:
	k = e
	l = d
	n = 0
	goto b
ak:
	aD = 0
	goto al
am:
	aE = 0
	goto an
ao:
	L = 0
	goto g
ar:
	aH = -1
	goto as
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = e
	w = X
	goto j
h:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if Z == 0 {
		goto at
	}
	db = Fn14252(m, Z, B)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	aM = Z
au:
	Fn14084(m, d)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	N = aM
	goto i
av:
	aL = Fn14229(m, 23329468)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	if aL == 0 {
		r = d
		s = w
		goto d
	}
	B = aL
	goto h
ac:
	cV = Fn16209(m, l0, 2, 0)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	if cV != 0 {
		goto av
	}
	goto ad
r:
	Y = Fn14229(m, 23329356)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	if Y == 0 {
		aa = w
		goto m
	}
	aK = 0
	c8 = Fn14237(m, Y, 130, aK, aK)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	B = Y
	goto h
at:
	aM = B
	goto au
}
func Fn19963(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, aE, r, aF, aG, aH, z, N, aI, aJ, aK, O, aL, A, B, aM int32
	var P, Q, aN, aO, aP, C, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var R, d, k, S, s, T, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var U, ba, V, bb, bc, W, X, Y, bd, be, bf, bg, o, bh, bi, Z int32
	var bj, bk, bl, bm, bn, bo, D, aa, bp, ab, bq, br, bs, bt, bu, t int32
	var ac, bv, bw, ad, bx, ae, by, bz, bA, bB, h, bC, bD, bE, bF, af int32
	var ag, bG, bH, bI, bJ, b, bK, bL, E, bM, bN, bO, bP, u, F, bQ int32
	var bR, G, ah, ai, aj, H, ak, c, l, e, bS, v, bT, bU, bV, bW int32
	var bX, bY, bZ, b0, al, b1, w, am, x, b2, b3, an, b4, I, b5, b6 int32
	var i, b7, b8, ao, b9, ca, cb, cc, J, ap, cd, ce, cf, f, aq, ar int32
	var cg, as, ch, p, n, ci, j, cj, ck, at, cl, cm, cn, co, cp, cq int32
	var cr, au, av, cs, ct, cu, cv, K, cw, cx, L, cy, q, cz, cA, aw int32
	var ax int32
	var cB, cC, y, cD, ay, az, aA, aB, aC, aD, cE, cF int64
	_, _, _, _, _, _, _ = aO, aU, aW, a4, a6, bE, cb
	g = 0
	aE = m.G0
	r = aE - 16
	m.G0 = r
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if uint32(aF) <= 1 {
		goto q
	}
r:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if 0 < aH {
		goto s
	}
t:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if aM != 0 {
		goto u
	}
	if B == 0 {
		goto i
	}
	Q = B
v:
	aN = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	aO = m.T0[aN].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
i:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if C != 0 {
		goto w
	}
x:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = R
	*(*int64)(unsafe.Add(a, uint32(l0)+100)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k == R {
		b = g
		goto b
	}
	if k == 23765400 {
		goto y
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	switch U - 1 {
	case 0:
		goto z
	default:
	case 2:
		goto A
	}
	if 4 < uint32(U) {
		goto j
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if bh == 0 {
		goto j
	}
z:
	if l1 == 0 {
		goto B
	}
	Z = 1
C:
	cC = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	if cC == 0 {
		goto D
	}
	y = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	if Z|base.B2i32(y == 0) == 1 {
		goto E
	}
	bm = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bn = m.T0[bm].(func(*base.Module, int32, int32, int32, int64) int32)(m, d, 23765488, 28, 0)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	D = bn
F:
	if D != 0 {
		h = D
		goto c
	}
	aa = 0
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if bp == aa {
		goto G
	}
	t = aa
H:
	if t != 0 {
		h = t
		goto c
	}
	if y <= 0 {
		h = t
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bv = *(*int32)(unsafe.Add(a, uint32(ac)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+24))
	ad = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, ac, r+8)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if ad != 0 {
		h = ad
		goto c
	}
	cD = *(*int64)(unsafe.Add(a, uint32(r)+8))
	if cD <= y {
		h = 0
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	by = *(*int32)(unsafe.Add(a, uint32(ae)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+16))
	bA = m.T0[bz].(func(*base.Module, int32, int64) int32)(m, ae, y)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	h = bA
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = 0
	b = h
b:
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	Fn19966(m, bK)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	E = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = E
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = E
	if b == E {
		goto I
	}
J:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	if i != 0 {
		goto K
	}
	if l2 == 0 {
		f = b
		goto d
	}
	if b != 0 {
		f = b
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(cd) <= uint32(ap) {
		f = 0
		goto d
	}
	ce = Fn19962(m, l0, ap)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	f = ce
d:
	if l2 == 0 {
		p = f
		goto h
	}
	if f != 0 {
		p = f
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if ar != 0 {
		goto L
	}
M:
	p = 0
h:
	n = 0
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if ci != 0 {
		q = n
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	if j != 0 {
		goto N
	}
O:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if av == 0 {
		goto P
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	if cs == 0 {
		goto Q
	}
	K = n
R:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if cw == 5 {
		L = K
		goto k
	}
	cx = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(cx)
	L = K
k:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(cy)
	q = L
e:
	cz = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(cz)
	cA = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(cA)
	if p != 0 {
		goto S
	}
	aw = q
T:
	ax = aw
U:
	m.G0 = r + 16
	return ax
q:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if uint32(aG) < 2 {
		ax = 0
		goto U
	}
	goto r
s:
	z = 16
	N = g
V:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI+z)))
	Fn19966(m, aJ)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	O = N + 1
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if O < aL {
		z = z + 48
		N = O
		goto V
	}
	goto t
a:
	return 0
u:
	P = 23765400
	if B == P {
		Q = P
		goto v
	}
	goto i
w:
	aQ = *(*int32)(unsafe.Add(a, _consts[41]))
	if aQ != 0 {
		goto W
	}
X:
	aY = *(*int32)(unsafe.Add(a, _consts[42]))
	m.T0[aY].(func(*base.Module, int32))(m, C)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto x
W:
	aR = *(*int32)(unsafe.Add(a, _consts[43]))
	aS = m.T0[aR].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = 25702016
	aV = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, _consts[44])) = aV - aS
	aW = 25702052
	aX = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, _consts[45])) = aX - 1
	goto X
y:
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if S != 0 {
		goto Y
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	b = g
	goto b
Y:
	s = S
aa:
	T = *(*int32)(unsafe.Add(a, uint32(s)))
	a0 = *(*int32)(unsafe.Add(a, _consts[41]))
	if a0 != 0 {
		goto ab
	}
ac:
	a8 = *(*int32)(unsafe.Add(a, _consts[42]))
	m.T0[a8].(func(*base.Module, int32))(m, s)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if T != 0 {
		s = T
		goto aa
	}
	goto Z
ab:
	a1 = *(*int32)(unsafe.Add(a, _consts[43]))
	a2 = m.T0[a1].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = 25702016
	a5 = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, _consts[44])) = a5 - a2
	a6 = 25702052
	a7 = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, _consts[45])) = a7 - 1
	goto ac
j:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	bD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bE = m.T0[bD].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	if bC != 0 {
		b = g
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+28))
	if ag == 0 {
		b = g
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	bI = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, af, bG, bH)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	b = bI
	goto b
A:
	cB = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	if cB == 0 {
		goto ad
	}
	ba = *(*int32)(unsafe.Add(a, uint32(k)+16))
	V = m.T0[ba].(func(*base.Module, int32, int64) int32)(m, d, 0)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if V != 0 {
		o = V
		goto f
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if bc == 0 {
		goto ae
	}
	W = 0
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if X == W {
		o = W
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bd = *(*int32)(unsafe.Add(a, uint32(Y)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+20))
	bf = m.T0[be].(func(*base.Module, int32, int32) int32)(m, Y, X)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	o = bf
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = 0
	b = o
	goto b
ad:
	o = g
	goto f
ae:
	o = 0
	goto f
B:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	Z = base.B2i32(bi != 0)
	goto C
D:
	h = g
	goto c
E:
	bj = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bk = m.T0[bj].(func(*base.Module, int32, int64) int32)(m, d, 0)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	D = bk
	goto F
G:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	br = *(*int32)(unsafe.Add(a, uint32(ab)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+20))
	bt = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, ab, bq|16)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	t = bt
	goto H
I:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	if bM != 0 {
		goto l
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if bN == 0 {
		goto l
	}
	if l2 == 0 {
		goto g
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	if bP == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	F = *(*int32)(unsafe.Add(a, uint32(u)+24))
	if F < 0 {
		goto af
	}
	G = F
ag:
	ah = *(*int32)(unsafe.Add(a, uint32(u)))
	if ah == 0 {
		goto ah
	}
	ai = ah
	aB = 0
ai:
	aC = aB + 100
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+40))
	if aj != 0 {
		ai = aj
		aB = aC
		goto ai
	}
	aD = aC
aj:
	if G == 0 {
		goto g
	}
	cE = base.I64_div_s(aD, base.I64_extend_i32_s(G))
	if base.I32_wrap_i64(cE) < 25 {
		goto g
	}
l:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	ak = *(*int32)(unsafe.Add(a, uint32(H)))
	if ak == 0 {
		I = H
		goto m
	}
	c = ak
ak:
	l = *(*int32)(unsafe.Add(a, uint32(c)+44))
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if c == bS {
		goto al
	}
am:
	v = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if v == 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(v)+44)) = l
	if l != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = v
o:
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(c)+28)))
	bV = bU&65520 | 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(bV)
	cF = *(*int64)(unsafe.Add(a, uint32(c)+32))
	if cF != 0 {
		goto p
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+40)))
	if bW == 0 {
		goto p
	}
	bX = *(*int32)(unsafe.Add(a, uint32(e)+52))
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	bZ = *(*int32)(unsafe.Add(a, _consts[46]))
	m.T0[bZ].(func(*base.Module, int32, int32, int32))(m, bX, bY, 0)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
p:
	al = *(*int32)(unsafe.Add(a, uint32(H)))
	if al != 0 {
		c = al
		goto ak
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	I = b1
m:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Fn20118(m, I, b5)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto J
g:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	am = *(*int32)(unsafe.Add(a, uint32(w)))
	if am != 0 {
		goto ao
	}
ap:
	b4 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = b4
	I = w
	goto m
af:
	ay = 1000000000
	bQ = *(*int32)(unsafe.Add(a, uint32(u)+36))
	bR = *(*int32)(unsafe.Add(a, uint32(u)+32))
	az = base.I64_div_s(0-base.I64_extend_i32_s(F)<<10, base.I64_extend_i32_s(bQ+bR))
	if ay <= az {
		goto aq
	}
	aA = az
ar:
	G = base.I32_wrap_i64(aA)
	goto ag
aq:
	aA = ay
	goto ar
ah:
	aD = 0
	goto aj
al:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	goto am
n:
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = v
	goto o
as:
	bT = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+41)) = uint8(bT)
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	goto o
an:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l
	if l == 0 {
		goto as
	}
	goto n
ao:
	x = am
at:
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(x)+28)))
	b3 = b2 & 65523
	*(*uint16)(unsafe.Add(a, uint32(x)+28)) = uint16(b3)
	an = *(*int32)(unsafe.Add(a, uint32(x)+40))
	if an != 0 {
		x = an
		goto at
	}
	goto ap
K:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+44)))
	if b7 == 0 {
		f = b
		goto d
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+43)))
	if b8 == 0 {
		goto au
	}
av:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(i)+104)) = J
	*(*uint8)(unsafe.Add(a, uint32(i)+44)) = uint8(J)
	*(*uint8)(unsafe.Add(a, uint32(i)+47)) = uint8(J)
	f = b
	goto d
au:
	ao = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(ao)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+56))
	cb = m.T0[ca].(func(*base.Module, int32, int32, int32, int32) int32)(m, ao, 0, 1, 9)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto av
L:
	cg = *(*int32)(unsafe.Add(a, uint32(ar)+40))
	as = m.T0[cg].(func(*base.Module, int32, int32, int32) int32)(m, aq, 22, 0)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if as != 12 {
		p = as
		goto h
	}
	goto M
N:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(j)+43)))
	if cj == 0 {
		q = n
		goto e
	}
	ck = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+43)) = uint8(ck)
	at = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cl = int32(*(*int16)(unsafe.Add(a, uint32(j)+40)))
	cm = *(*int32)(unsafe.Add(a, uint32(at)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+56))
	co = m.T0[cn].(func(*base.Module, int32, int32, int32, int32) int32)(m, at, cl+3, 1, 6)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if co != 0 {
		goto aw
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(j)+43)))
	if cr != 0 {
		q = n
		goto e
	}
	goto O
aw:
	cq = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+43)) = uint8(cq)
	q = n
	goto e
P:
	L = n
	goto k
Q:
	ct = *(*int32)(unsafe.Add(a, uint32(av)+32))
	cu = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, au, 1)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	K = cu
	goto R
S:
	aw = p
	goto T
}
func Fn20746(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var x, ah, I, J, ai, K, b, f, aj, ak, aM, L, aN, N, aO, aP int32
	var aQ, aR, q, g, h, al, l, O, aS, aT, aU, aV, y, P, Q, aW int32
	var am, aX, aY, aZ, n, R, z, a0, S, a1, a2, a3, A, a4, an, T int32
	var B, a5, a6, a7, a8, i, ao, a9, ap, ba, bb, bc, bd, aq, r, ar int32
	var U, be, bf, bg, bh, s, as, j, d, bi, t, C, o, bj, V, bk int32
	var W, bl, bm, bn, bo, u, at, e, au, bp, bq, br, bs, X, bt, k int32
	var Y, bu, av, aw, bv, Z, aa, ax, bw, bx, ay, az, ab, by, bz, bA int32
	var bB, v, aA, bC, bD, ac, ad, c, bE, D, bF, aB, ae, aC, af, bG int32
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, aD int32
	var bW, ag, bX, bY, p, aE, E, F, w, G, bZ, aF, aG, b0, H, aH int32
	var b1, b2, aI, aJ int32
	var aK, aL int64
	_, _, _, _, _ = aT, aX, bf, bm, bz
	x = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	ah = *(*int32)(unsafe.Add(a, uint32(x)+32))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	J = int32(*(*uint16)(unsafe.Add(a, uint32(x)+24)))
	ai = l3 + J
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = I + ai
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = int32(*(*uint16)(unsafe.Add(a, uint32(x)+46)))
	aj = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	if aj != 0 {
		L = aj
		goto l
	}
	ak = Fn20580(m, K, ah)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if ak != 0 {
		L = ak
		goto l
	}
	g = 0
g:
	h = I + 1
	if f != 0 {
		goto r
	}
s:
	if uint32(f) < uint32(J) {
		goto t
	}
	aJ = h
u:
	*(*int32)(unsafe.Add(a, uint32(l4))) = g
	return aJ
l:
	aN = Fn27955(m, L)
	a = m.M
	N = aN + 1
	aK = base.I64_extend_i32_u(N)
	if K != 0 {
		goto v
	}
	aQ = Fn19863(m, aK)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	q = aQ
w:
	if q == 0 {
		goto x
	}
	if N == 0 {
		g = q
		goto g
	}
	base.MemoryCopy(m, q, L, N)
	g = q
	goto g
a:
	return 0
v:
	aO = Fn19876(m, K, aK)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	q = aO
	goto w
x:
	g = 0
	goto g
r:
	al = I + f
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aS <= O {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O + 1
	aV = *(*int32)(unsafe.Add(a, uint32(b)+104))
	y = aV + O*20
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(y))) = 77
z:
	if l2 != 0 {
		goto A
	}
	P = 36
B:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aW <= Q {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Q + 1
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	n = aZ + Q*20
	R = 0
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = R
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l
	*(*uint16)(unsafe.Add(a, uint32(n)+2)) = uint16(R)
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(P)
	*(*uint8)(unsafe.Add(a, uint32(n)+1)) = uint8(R)
D:
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a0 <= z {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = z + 1
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	A = a3 + z*20
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(A)+1)) = aL
	a4 = 9
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(a4)
	*(*int64)(unsafe.Add(a, uint32(A)+9)) = aL
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = 0
	an = z
F:
	if l2 != 0 {
		goto G
	}
	T = 24
H:
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a5 <= B {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B + 1
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	i = a8 + B*20
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = h
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = l
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(ao)
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(T)
	a9 = 253
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(a9)
	ap = B
J:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = ap
	ba = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bb = *(*int32)(unsafe.Add(a, uint32(b)))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+87)))
	if bc != 0 {
		goto K
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aq = bd + an*20
L:
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = ba
	r = 0
M:
	ar = r + h
	U = *(*int32)(unsafe.Add(a, uint32(b)+108))
	be = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if be <= U {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = U + 1
	bh = *(*int32)(unsafe.Add(a, uint32(b)+104))
	s = bh + U*20
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(s))) = 96
O:
	as = r + 1
	if f != as {
		r = as
		goto M
	}
	goto s
y:
	aT = Fn20060(m, b, 77, 0, h, al)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto z
A:
	P = 32
	goto B
C:
	am = 0
	aX = Fn20060(m, b, P, l, am, am)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto D
E:
	S = 0
	a1 = Fn20060(m, b, 9, S, S, S)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	an = a1
	goto F
G:
	T = 21
	goto H
I:
	a6 = Fn20049(m, b, T, l, 0, h, f)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	ap = a6
	goto J
K:
	aq = 25702520
	goto L
N:
	bf = Fn20060(m, b, 96, l, r, ar)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto O
t:
	j = h
	d = f
P:
	bi = *(*int32)(unsafe.Add(a, uint32(x)+52))
	t = *(*int32)(unsafe.Add(a, uint32(bi+d<<2)))
	C = j + d
	o = Fn20742(m, l0, t, l1, d, l2, C)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if o == C {
		e = j
		goto d
	}
	if ai == 1 {
		goto Q
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bl <= W {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = W + 1
	bo = *(*int32)(unsafe.Add(a, uint32(b)+104))
	u = bo + W*20
	at = 0
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = at
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(u))) = 82
	e = j
d:
	au = int32(*(*uint16)(unsafe.Add(a, uint32(t)+12)))
	if au&1 != 0 {
		goto S
	}
	if au&256 != 0 {
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(t)))
	X = *(*int32)(unsafe.Add(a, uint32(bs)+16))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(t)+11)))
	if bt&8 != 0 {
		goto c
	}
	k = X
T:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if 2 <= uint32(Y-173) {
		goto U
	}
	bC = *(*int32)(unsafe.Add(a, uint32(k)+12))
	k = bC
	goto T
V:
	aJ = e
	goto u
Q:
	if j == 0 {
		goto W
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if 7 < uint32(V) {
		goto X
	}
	bk = V + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(bk)
	*(*int32)(unsafe.Add(a, uint32(l0+136+V<<2))) = j
	e = o
	goto d
W:
	e = o
	goto d
X:
	e = o
	goto d
R:
	bm = Fn20060(m, b, 82, o, C, 0)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	e = j
	goto d
b:
	aI = d + 1
	if aI != J {
		j = e
		d = aI
		goto P
	}
	goto V
S:
	if g == 0 {
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(t)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	if bq&4096 == 0 {
		goto b
	}
	br = 65
	*(*uint8)(unsafe.Add(a, uint32(d+g))) = uint8(br)
	goto b
c:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if bD != 0 {
		goto b
	}
	ac = d + g
	ad = int32(*(*int8)(unsafe.Add(a, uint32(ac))))
	c = X
e:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	D = bE
Y:
	switch D - 139 {
	case 0:
		goto Z
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 30, 32, 34, 35, 36, 37:
		goto h
	case 29:
		goto aa
	case 31:
		goto ab
	case 33:
		goto ac
	case 38:
		goto m
	case 39:
		goto ad
	default:
	}
	if D == 36 {
		goto ae
	}
h:
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(c)+5)))
	if bU&1056 != 0 {
		goto af
	}
	if D == 176 {
		goto ag
	}
ah:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	ag = bW
n:
	p = base.I32_extend8_s(ag)
o:
	if ad < 65 {
		goto p
	}
	if p < 65 {
		goto p
	}
	if 66 < uint32(ad) {
		goto i
	}
	if 66 < uint32(p) {
		goto i
	}
j:
	b2 = 65
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(b2)
	goto b
U:
	if Y == 176 {
		goto ai
	}
	av = Y
aj:
	aw = av & 255
	switch aw - 154 {
	case 0, 1, 2:
		goto c
	case 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto f
	case 14:
		goto ak
	default:
	}
	if aw == 118 {
		goto c
	}
f:
	ay = e + d
	az = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+108))
	by = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if by <= ab {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ab + 1
	bB = *(*int32)(unsafe.Add(a, uint32(b)+104))
	v = bB + ab*20
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = aA
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(v))) = 51
	goto c
ak:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(k)+6)))
	if bv&32 != 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)+44))
	if Z == 0 {
		goto f
	}
	aa = int32(*(*int16)(unsafe.Add(a, uint32(k)+32)))
	if aa < 0 {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if ax == 0 {
		goto c
	}
	bw = int32(*(*int16)(unsafe.Add(a, uint32(Z)+34)))
	if bw <= aa {
		goto c
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(ax+aa*12)+4)))
	if bx&15 != 0 {
		goto c
	}
	goto f
ai:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	av = bu
	goto aj
al:
	bz = Fn20060(m, b, 51, ay, az, 0)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto c
ae:
	bX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bY = Fn20414(m, bX, 0)
	a = m.M
	p = base.I32_extend8_s(bY)
	goto o
m:
	bS = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bT = *(*int32)(unsafe.Add(a, uint32(bS+8)))
	c = bT
	goto e
ac:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bR != 88 {
		goto h
	}
	goto m
ad:
	bM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+20))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+20))
	bP = int32(*(*int16)(unsafe.Add(a, uint32(c)+32)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bO+bP<<4+8)))
	c = bQ
	goto e
Z:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+20))
	bL = *(*int32)(unsafe.Add(a, uint32(bK+8)))
	c = bL
	goto e
q:
	aC = 68
	af = int32(*(*int16)(unsafe.Add(a, uint32(c)+32)))
	if af < 0 {
		ag = aC
		goto n
	}
	bG = int32(*(*int16)(unsafe.Add(a, uint32(ae)+34)))
	if bG <= af {
		ag = aC
		goto n
	}
	bH = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(bH+af*12)+5)))
	p = base.I32_extend8_s(bI)
	goto o
ab:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aB == 0 {
		goto h
	}
	ae = aB
	goto q
aa:
	bF = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ae = bF
	goto q
af:
	bV = *(*int32)(unsafe.Add(a, uint32(c+12)))
	c = bV
	goto e
ag:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if aD != 176 {
		D = aD
		goto Y
	}
	goto ah
i:
	E = int32(*(*int8)(unsafe.Add(a, uint32(ac))))
	if E == 65 {
		goto j
	}
	F = 0
	w = X
am:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if 2 <= uint32(G-173) {
		goto an
	}
	if G == 174 {
		goto ao
	}
	aH = F
ap:
	b1 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	F = aH
	w = b1
	goto am
p:
	if p < 65 {
		goto aq
	}
	aE = p
ar:
	if aE&-65 == 1 {
		goto j
	}
	goto i
aq:
	aE = ad
	goto ar
an:
	if G == 176 {
		goto as
	}
	aF = G
at:
	aG = aF & 255
	switch aG - 154 {
	case 0, 2:
		goto au
	case 1:
		goto av
	case 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto b
	case 14:
		goto aw
	default:
	}
	if aG != 118 {
		goto b
	}
	H = base.B2i32(F == 0) & base.B2i32(E == 66)
k:
	if H == 0 {
		goto b
	}
	goto j
aw:
	if E < 67 {
		goto b
	}
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(w)+32)))
	H = int32(uint32(b0) >> 15)
	goto k
av:
	H = F ^ 1
	goto k
au:
	H = base.B2i32(66 < E)
	goto k
as:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	aF = bZ
	goto at
ao:
	aH = 1
	goto ap
}
func Fn20868(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d9, uR, n, a6, k3, k4, uS, uT, uU, uV, F, ea, o, c, a7, uW int32
	var k5, eb, uX, k6, uY, uZ, ec, u0, u1, u2, k7, ca, k8, u3, k9, u4 int32
	var u5, u6, u7, u8, la, u9, lb, va, lc, ld, vb, vc, vd, ed, ee, ve int32
	var ef, le, eg, vf, lf, lg, eh, vg, ei, cb, lh, vh, vi, li, vj, vk int32
	var ej, lj, vl, vm, vn, lk, ll, lm, cc, ek, vo, vp, vq, el, em, vr int32
	var vs, ln, lo, vt, vu, lp, en, lq, vv, eo, ep, vw, vx, eq, vy, vz int32
	var cd, ce, a8, lr, ls, lt, vA, lu, er, a9, es, et, lv, eu, ev, lw int32
	var ew, lx, ba, ly, lz, lA, vB, ex, ey, bb, vC, ez, vD, vE, lB, lC int32
	var vF, vG, vH, vI, G, az, vJ, vK, lD, bc, vL, vM, vN, vO, lE, vP int32
	var vQ, lF, vR, vS, aA, H, lG, cf, I, lH, eA, eB, p, d, bd, vT int32
	var lI, eC, vU, lJ, vV, vW, eD, vX, vY, vZ, lK, cg, lL, v0, lM, v1 int32
	var v2, v3, v4, v5, lN, v6, lO, v7, lP, lQ, v8, v9, wa, eE, eF, wb int32
	var eG, lR, eH, wc, lS, lT, eI, wd, eJ, ch, lU, we, wf, lV, wg, wh int32
	var eK, lW, wi, wj, wk, lX, lY, lZ, ci, eL, wl, wm, wn, eM, eN, wo int32
	var wp, l3, l4, wq, wr, l5, eO, l6, ws, eP, eQ, wt, wu, eR, wv, ww int32
	var cj, ck, be, l7, l8, l9, wx, ma, eS, bf, eT, eU, mb, eV, eW, mc int32
	var eX, md, bg, me, mf, mg, wy, eY, eZ, bh, wz, e0, wA, wB, e1, e2 int32
	var e3, cl, q, e, bi, wC, mh, e4, wD, mi, wE, wF, e5, wG, wH, wI int32
	var mj, cm, mk, wJ, ml, wK, wL, wM, wN, wO, mm, wP, mn, wQ, mo, mp int32
	var wR, wS, wT, e6, e7, wU, e8, mq, e9, wV, mr, ms, fa, wW, fb, cn int32
	var mt, wX, wY, mu, wZ, w0, fc, mv, w1, w2, w3, mw, mx, my, co, fd int32
	var w4, w5, w6, fe, ff, w7, w8, mz, mA, w9, xa, mB, fg, mC, xb, fh int32
	var fi, xc, xd, fj, xe, xf, cp, cq, bj, mD, mE, mF, xg, mG, fk, bk int32
	var fl, fm, mH, fn, fo, mI, fp, mJ, bl, mK, mL, mM, xh, fq, fr, bm int32
	var xi, fs, xj, xk, ft, mN, fu, cr, mO, mP, aB, J, cs, r, f, bn int32
	var xl, mQ, fv, xm, mR, xn, xo, fw, xp, xq, xr, mS, ct, mT, xs, mU int32
	var xt, xu, xv, xw, xx, mV, xy, mW, xz, mX, mY, xA, xB, xC, fx, fy int32
	var xD, fz, mZ, fA, xE, m0, m1, fB, xF, fC, cu, m2, xG, xH, m3, xI int32
	var xJ, fD, m4, xK, xL, xM, m5, m6, m7, cv, fE, xN, xO, xP, fF, fG int32
	var xQ, xR, m8, m9, xS, xT, na, fH, nb, xU, fI, fJ, xV, xW, fK, xX int32
	var xY, cw, cx, bo, nc, nd, ne, xZ, nf, fL, bp, fM, fN, ng, fO, fP int32
	var nh, fQ, ni, bq, nj, nk, nl, x0, fR, fS, br, x1, fT, x2, x3, x4 int32
	var nm, nn, fU, fV, s, g, bs, x5, no, fW, x6, np, x7, x8, fX, x9 int32
	var ya, yb, nq, cy, nr, yc, ns, yd, ye, yf, yg, yh, nt, yi, nu, yj int32
	var nv, nw, yk, yl, ym, fY, fZ, yn, f0, nx, f1, yo, ny, nz, f2, yp int32
	var f3, cz, nA, yq, yr, nB, ys, yt, f4, nC, yu, yv, yw, nD, nE, nF int32
	var cA, f5, yx, yy, yz, f6, f7, yA, yB, nG, nH, yC, yD, nI, f8, nJ int32
	var yE, f9, ga, yF, yG, gb, yH, yI, cB, cC, bt, nK, nL, nM, yJ, nN int32
	var gc, bu, gd, ge, nO, gf, gg, nP, gh, nQ, bv, nR, nS, nT, yK, gi int32
	var gj, bw, yL, gk, yM, yN, gl, gm, gn, cD, t, h, bx, yO, nU, gp int32
	var yP, nV, yQ, yR, gq, yS, yT, yU, nW, cE, nX, yV, nY, yW, yX, yY int32
	var yZ, y0, nZ, y1, n0, y2, n1, n2, y3, y4, y5, gr, gs, y6, gt, n3 int32
	var gu, y7, n4, n5, gv, y8, gw, cF, n6, y9, za, n7, zb, zc, gx, n8 int32
	var zd, ze, zf, n9, oa, ob, cG, gy, zg, zh, zi, gz, gA, zj, zk, oc int32
	var od, zl, zm, oe, gB, of, zn, gC, gD, zo, zp, gE, zq, zr, cH, cI int32
	var by, og, oh, oi, zs, oj, gF, bz, gG, gH, ok, gI, gJ, ol, gK, om int32
	var bA, on, oo, op, zt, gL, gM, bB, zu, gN, zv, zw, gO, cJ, oq, gP int32
	var cK, cL, gQ, zx, zy, or, gR, os, gS, u, i, bC, zz, ot, gT, zA int32
	var ou, zB, zC, gU, zD, zE, zF, ov, cM, ow, zG, ox, zH, zI, zJ, zK int32
	var zL, oy, zM, oz, zN, oA, oB, zO, zP, zQ, gV, gW, zR, gX, oC, gY int32
	var zS, oD, oE, gZ, zT, g0, cN, oF, zU, zV, oG, zW, zX, g1, oH, zY int32
	var zZ, z0, oI, oJ, oK, cO, g2, z1, z2, z3, g3, g4, z4, z5, oL, oM int32
	var z6, z7, oN, g5, oO, z8, g6, g7, z9, Aa, g8, Ab, Ac, cP, cQ, bD int32
	var oP, oQ, oR, Ad, oS, g9, bE, ha, hb, oT, hc, hd, oU, he, oV, bF int32
	var oW, oX, oY, Ae, hf, hg, bG, Af, hh, Ag, Ah, hi, hj, hk, cR, v int32
	var j, bH, Ai, oZ, hl, Aj, o0, Ak, Al, hm, Am, An, Ao, o1, cS, o2 int32
	var Ap, o3, Aq, Ar, As, At, Au, o4, Av, o5, Aw, o6, o7, Ax, Ay, Az int32
	var hn, ho, AA, hp, o8, hq, AB, o9, pa, hr, AC, hs, cT, pb, AD, AE int32
	var pc, AF, AG, ht, pd, AH, AI, AJ, pe, pf, pg, cU, hu, AK, AL, AM int32
	var hv, hw, AN, AO, ph, pi, AP, AQ, pj, hx, pk, AR, hy, hz, AS, AT int32
	var hA, AU, AV, cV, cW, bI, pl, pm, pn, AW, po, hB, bJ, hC, hD, pp int32
	var hE, hF, pq, hG, pr, bK, ps, pt, pu, AX, hH, hI, bL, AY, hJ, AZ int32
	var A0, hK, hL, pv, hM, cX, cY, pw, px, A1, K, cZ, py, pz, hN, hO int32
	var hP, hQ, c0, hR, pA, hS, c1, pB, pC, hT, pD, pE, pF, A2, L, c2 int32
	var pG, pH, hU, hV, hW, hX, c3, hY, pI, hZ, c4, pJ, pK, h0, bM, bN int32
	var A3, A4, bO, h1, h2, A5, pL, A6, h3, b, k, bP, A7, pM, h4, A8 int32
	var pN, A9, Ba, h5, Bb, Bc, Bd, pO, c5, pP, Be, pQ, Bf, Bg, Bh, Bi int32
	var Bj, pR, Bk, pS, Bl, pT, pU, Bm, Bn, Bo, h6, h7, Bp, h8, pV, h9 int32
	var Bq, pW, pX, ia, Br, ib, c6, pY, Bs, Bt, pZ, Bu, Bv, ic, p0, Bw int32
	var Bx, By, p1, p2, p3, c7, id, Bz, BA, BB, ie, ig, BC, BD, p4, p5 int32
	var BE, BF, p6, ih, p7, BG, ii, ij, BH, BI, ik, BJ, BK, c8, c9, bQ int32
	var p8, p9, qa, BL, qb, il, bR, im, in, qc, io, ip, qd, iq, qe, bS int32
	var qf, qg, qh, BM, ir, is, bT, BN, it, BO, BP, BQ, l, bU, BR, qi int32
	var iu, BS, qj, BT, BU, iv, BV, BW, qk, da, ql, BX, qm, BY, BZ, B0 int32
	var B1, qn, B2, qo, B3, qp, qq, B4, B5, B6, iw, ix, B7, iy, qr, iz int32
	var B8, qs, qt, iA, B9, iB, db, qu, Ca, Cb, qv, Cc, Cd, iC, qw, Ce int32
	var Cf, Cg, qx, qy, qz, dc, iD, Ch, Ci, Cj, iE, iF, Ck, Cl, qA, qB int32
	var Cm, Cn, qC, iG, qD, Co, iH, qE, Cp, Cq, iI, Cr, Cs, dd, de, bV int32
	var qF, qG, qH, Ct, qI, iJ, bW, iK, iL, qJ, iM, iN, qK, iO, qL, bX int32
	var qM, qN, qO, Cu, iP, iQ, bY, Cv, iR, Cw, Cx, Cy, Cz, qP, qQ, CA int32
	var CB, CC, CD, CE int32
	var qR, df, bZ, qS, qT, iS, qU, dg, qV, qW, iT, dh, qX, iU, qY, iV int64
	var iW, qZ, q0, q1, W, aC, iX, q2, q3, q4, iY, iZ, di, i0, q5, q6 int64
	var N, CF, CG, CH, CI, q7, q8, q9, dj, ra, i1, rb, rc, X, rd, re int64
	var dk, i2, i3, rf, i4, aD, i5, Y, rg, rh, aE, w, CJ, CK, Z, dl int64
	var b0, ri, rj, i6, rk, dm, rl, rm, i7, dn, rn, i8, ro, i9, ja, rp int64
	var rq, rr, aa, aF, jb, rs, rt, ru, jc, jd, do, je, rv, rw, O, CL int64
	var CM, CN, CO, rx, ry, rz, dp, rA, jf, rB, rC, ab, rD, rE, dq, jg int64
	var jh, rF, ji, aG, jj, ac, rG, rH, aH, x, dr, b1, rI, rJ, jk, rK int64
	var ds, rL, rM, jl, dt, rN, jm, rO, jn, jo, rP, rQ, rR, ad, aI, jp int64
	var rS, rT, rU, jq, jr, du, js, rV, rW, P, CP, CQ, CR, CS, rX, rY int64
	var rZ, dv, r0, jt, r1, r2, ae, r3, r4, dw, ju, jv, r5, jw, aJ, jx int64
	var af, r6, r7, aK, y, dx, b2, r8, r9, jy, sa, dy, sb, sc, jz, dz int64
	var sd, jA, se, jB, jC, sf, sg, sh, ag, aL, jD, si, sj, sk, jE, jF int64
	var dA, jG, sl, sm, Q, CT, CU, CV, CW, sn, so, sp, dB, sq, jH, sr int64
	var ss, ah, st, su, dC, jI, jJ, sv, jK, aM, jL, ai, sw, sx, aN, z int64
	var dD, b3, sy, sz, jM, sA, dE, sB, sC, jN, dF, sD, jO, sE, jP, jQ int64
	var sF, sG, sH, aj, aO, jR, sI, sJ, sK, jS, jT, dG, jU, sL, sM, R int64
	var CX, CY, CZ, C0, sN, sO, sP, dH, sQ, jV, sR, sS, ak, sT, sU, dI int64
	var jW, jX, sV, jY, aP, jZ, al, sW, sX, aQ, A, dJ, b4, sY, sZ, j0 int64
	var s0, dK, s1, s2, j1, dL, s3, j2, s4, j3, j4, s5, s6, s7, am, aR int64
	var j5, s8, s9, ta, j6, j7, dM, j8, tb, tc, S, C1, C2, C3, C4, td int64
	var te, tf, dN, tg, j9, th, ti, an, tj, tk, dO, ka, kb, tl, kc, aS int64
	var kd, ao, tm, tn, aT, B, dP, b5, to, tp, ke, tq, dQ, tr, ts, kf int64
	var dR, tt, kg, tu, kh, ki, tv, tw, tx, ap, aU, kj, ty, tz, tA, kk int64
	var kl, dS, km, tB, tC, T, C5, C6, C7, C8, tD, tE, tF, dT, tG, kn int64
	var tH, tI, aq, tJ, tK, dU, ko, kp, tL, kq, aV, kr, ar, tM, tN, aW int64
	var C, dV, b6, tO, tP, ks, tQ, dW, tR, tS, kt, dX, tT, ku, tU, kv int64
	var kw, tV, tW, tX, as, aX, kx, tY, tZ, t0, ky, kz, dY, kA, t1, t2 int64
	var U, C9, Da, Db, Dc, t3, t4, t5, dZ, t6, kB, t7, t8, at, t9, ua int64
	var d0, kC, kD, ub, kE, aY, kF, au, uc, ud, aZ, D, Dd, De, Df, Dg int64
	var d1, b7, ue, uf, kG, ug, d2, uh, ui, kH, d3, uj, kI, uk, kJ, kK int64
	var ul, um, un, av, a0, kL, uo, up, uq, kM, kN, d4, kO, ur, us, V int64
	var Dh, Di, Dj, Dk, ut, uu, uv, d5, uw, kP, ux, uy, aw, uz, uA, d6 int64
	var kQ, kR, uB, kS, a1, kT, ax, uC, uD, a2, E, uE, b8, kU, uF, uG int64
	var uH, kV, d7, a3, uI, uJ, kW, uK, kX, uL, ay, Dl, Dm, Dn, Do, uM int64
	var uN, uO, uP, a4, d8, kY, kZ, uQ, k0, a5, k1, b9 int64
	var k2 float64
	_ = vO
	d9 = 0
	qR = 0
	uR = m.G0
	n = uR - 80
	m.G0 = n
	a6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if a6 == d9 {
		goto t
	}
	k3 = int32(*(*uint16)(unsafe.Add(a, uint32(a6)+16)))
	k4 = 514
	if k3&k4 != k4 {
		goto aP
	}
	uS = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+18)))
	if uS != 1 {
		goto aP
	}
	uT = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	F = uT
dd:
	if F == 0 {
		goto t
	}
	ea = d9
de:
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = 0
	o = ea + F
	c = n + 76
	df = 0
	bZ = 1
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	uW = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+uint32(_consts[47]))))
	switch uW {
	case 0:
		goto df
	case 1:
		goto dg
	case 2, 27:
		X = bZ
		goto v
	case 3:
		goto aQ
	case 4, 5:
		goto dh
	case 6:
		goto di
	case 7:
		goto dj
	case 8:
		goto dk
	case 9:
		goto dl
	case 10:
		goto dm
	case 11:
		goto dn
	case 12:
		goto do
	case 13:
		goto dp
	case 14:
		goto dq
	case 15:
		goto dr
	case 16:
		goto ds
	case 17:
		goto dt
	case 18:
		goto du
	case 19:
		goto dv
	case 20:
		goto dw
	case 21:
		goto dx
	case 22:
		goto dy
	case 23:
		goto dz
	case 24:
		goto dA
	case 25:
		goto dB
	case 26:
		goto dC
	default:
	case 29:
		goto dD
	case 30:
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
k:
	aE = 1
G:
	w = aE
b:
	lB = ea + base.I32_wrap_i64(w)
	lC = *(*int32)(unsafe.Add(a, uint32(n)+76))
	if lC == 22 {
		goto dF
	}
	if lC != 186 {
		ea = lB
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(n)+52)) = 123056
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = 8645452
	Fn19851(m, 11, 9005116, n+48)
	a = m.M
	vF = m.ExcPending
	if vF != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 11
	vG = *(*int32)(unsafe.Add(a, uint32(l0)))
	vH = int32(*(*uint8)(unsafe.Add(a, uint32(vG)+16)))
	if vH&1 == 0 {
		goto t
	}
	Fn19995(m, l0, 8921954, -1, 1, 0)
	a = m.M
	vI = m.ExcPending
	if vI != 0 {
		goto u
	}
t:
	m.G0 = n + 80
	return
aP:
	if k3&1 != 0 {
		goto t
	}
	uU = Fn19870(m, a6, 1)
	a = m.M
	uV = m.ExcPending
	if uV == 0 {
		F = uU
		goto dd
	}
u:
	return
dF:
	G = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	az = int32(*(*uint16)(unsafe.Add(a, uint32(G)+16)))
	if int64(1)<<(uint(base.I64_extend_i32_u(az))%64)&1347440720 != 0 {
		goto dG
	}
	lE = 514
	if az&lE != lE {
		goto aR
	}
	vP = int32(*(*uint8)(unsafe.Add(a, uint32(G)+18)))
	if vP != 1 {
		goto aR
	}
	vQ = *(*int32)(unsafe.Add(a, uint32(G)+8))
	aA = -1
	H = vQ
al:
	lG = lB
	cf = d9
dH:
	I = lG
H:
	lH = 0
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = lH
	eA = F + I
	eB = lH
dI:
	p = eB + eA
	d = n + 76
	dl = 0
	b0 = 1
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	vT = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+uint32(_consts[47]))))
	switch vT {
	case 0:
		goto dJ
	case 1:
		goto dK
	case 2, 27:
		ab = b0
		goto w
	case 3:
		goto aS
	case 4, 5:
		goto dL
	case 6:
		goto dM
	case 7:
		goto dN
	case 8:
		goto dO
	case 9:
		goto dP
	case 10:
		goto dQ
	case 11:
		goto dR
	case 12:
		goto dS
	case 13:
		goto dT
	case 14:
		goto dU
	case 15:
		goto dV
	case 16:
		goto dW
	case 17:
		goto dX
	case 18:
		goto dY
	case 19:
		goto dZ
	case 20:
		goto d0
	case 21:
		goto d1
	case 22:
		goto d2
	case 23:
		goto d3
	case 24:
		goto d4
	case 25:
		goto d5
	case 26:
		goto d6
	default:
	case 29:
		goto d7
	case 30:
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
l:
	aH = 1
I:
	x = aH
c:
	e1 = eB + base.I32_wrap_i64(x)
	e2 = *(*int32)(unsafe.Add(a, uint32(n)+76))
	if e2&-2 == 184 {
		eB = e1
		goto dI
	}
	if e2 == 22 {
		goto d9
	}
	mP = e1
	aB = e2
ea:
	J = mP + I
	if aB == 120 {
		goto eb
	}
	if aB != 19 {
		goto aT
	}
	if aA != cf {
		goto aT
	}
	A1 = m.G0
	K = A1 - 16
	m.G0 = K
	cZ = 0
ec:
	py = 0
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = py
	pz = J + F + cZ
	hN = py
ed:
	Dd = Fn20038(m, hN+pz, K+12)
	a = m.M
	hO = hN + base.I32_wrap_i64(Dd)
	hP = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if hP&-2 == 184 {
		hN = hO
		goto ed
	}
	if hP == 22 {
		goto ee
	}
	pC = hO
	hT = hP
ef:
	switch hT - 19 {
	case 0, 4, 5, 6, 77, 95, 101, 102, 104, 105, 106, 107, 114:
		goto am
	case 1, 2, 3, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94, 96, 97, 98, 99, 100, 103, 108, 109, 110, 111, 112, 113:
		goto eg
	default:
	}
	if hT == 186 {
		goto am
	}
eg:
	cZ = pC + cZ
	goto ec
J:
	vC = int32(*(*uint8)(unsafe.Add(a, uint32(bb&255)+uint32(_consts[48]))))
	if vC&70 == 0 {
		aE = Y
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	ez = base.I32_wrap_i64(Y) + o + 1
	rg = Y
eh:
	rh = rg + 1
	vD = int32(*(*uint8)(unsafe.Add(a, uint32(ez))))
	vE = int32(*(*uint8)(unsafe.Add(a, uint32(vD)+uint32(_consts[48]))))
	if vE&70 != 0 {
		ez = ez + 1
		rg = rh
		goto eh
	}
	aE = rh
	goto G
an:
	cd = 0
	dk = df
	ce = ld
	a8 = lc
ei:
	if uint32((ce-58)&255) <= 245 {
		goto ej
	}
	lt = a8
ek:
	vA = int32(*(*uint8)(unsafe.Add(a, uint32(cd+(o+1)))))
	cd = cd + 1
	dk = dk + 1
	ce = vA
	a8 = lt
	goto ei
v:
	eq = o + base.I32_wrap_i64(X)
	rd = X - 1
el:
	re = rd + 1
	vy = int32(*(*uint8)(unsafe.Add(a, uint32(eq))))
	vz = int32(*(*uint8)(unsafe.Add(a, uint32(vy)+uint32(_consts[48]))))
	if vz&70 != 0 {
		eq = eq + 1
		rd = re
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	w = re
	goto b
aU:
	*(*int32)(unsafe.Add(a, uint32(c))) = 110
	goto k
dD:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	w = 0
	goto b
dE:
	vw = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if vw != 187 {
		X = bZ
		goto v
	}
	vx = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	if vx != 191 {
		X = bZ
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 184
	w = 3
	goto b
df:
	vu = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if vu != 39 {
		X = bZ
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 155
	lp = o + 1
	q9 = 1
em:
	dj = q9 + 1
	en = lp + 1
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(en))))
	vv = int32(*(*uint8)(unsafe.Add(a, uint32(lq)+uint32(_consts[48]))))
	if vv&8 != 0 {
		lp = en
		q9 = dj
		goto em
	}
	if lq == 39 {
		goto en
	}
eo:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	eo = en
	i1 = dj
ep:
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(eo))))
	if ep == 0 {
		goto aV
	}
	if ep == 39 {
		goto aV
	}
	eo = eo + 1
	i1 = i1 + 1
	goto ep
dg:
	vj = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	vk = int32(*(*uint8)(unsafe.Add(a, uint32(vj)+uint32(_consts[47]))))
	if 2 < uint32(vk) {
		X = bZ
		goto v
	}
	ej = o + 2
	q6 = 1
eq:
	N = q6 + 1
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(ej))))
	vl = int32(*(*uint8)(unsafe.Add(a, uint32(lj)+uint32(_consts[47]))))
	if uint32(vl) < 3 {
		ej = ej + 1
		q6 = N
		goto eq
	}
	vm = int32(*(*uint8)(unsafe.Add(a, uint32(lj)+uint32(_consts[48]))))
	if vm&70 != 0 {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	vn = int32(*(*uint8)(unsafe.Add(a, uint32(o+base.I32_wrap_i64(N)-1))))
	CF = int64(*(*uint8)(unsafe.Add(a, uint32(vn)+uint32(_consts[49]))))
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	CG = int64(*(*uint8)(unsafe.Add(a, uint32(lk)+uint32(_consts[49]))))
	CH = base.I64_rem_s(N^(CF*3^CG<<2), int64(127))
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(CH))+uint32(_consts[50]))))
	if ll != 0 {
		goto es
	}
aW:
	w = N
	goto b
dh:
	*(*int32)(unsafe.Add(a, uint32(c))) = 157
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if lf == 0 {
		goto et
	}
	lg = lf
	W = 1
	aC = df
eu:
	eh = lg & 255
	vg = int32(*(*uint8)(unsafe.Add(a, uint32(eh)+uint32(_consts[48]))))
	if vg&70 != 0 {
		goto ev
	}
	if eh != 40 {
		goto aX
	}
	if aC <= 0 {
		goto aX
	}
	ei = o + base.I32_wrap_i64(W) + 1
	iX = W + 1
ew:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(ei))))
	if cb == 0 {
		goto ex
	}
	q2 = iX + 1
	if cb != 41 {
		goto ey
	}
ez:
	if cb == 41 {
		aE = q2
		goto G
	}
ex:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	w = iX
	goto b
di:
	*(*int32)(unsafe.Add(a, uint32(c))) = 157
	eg = o + 1
	q0 = df
eA:
	q1 = q0 + 1
	vf = int32(*(*uint8)(unsafe.Add(a, uint32(eg))))
	if 246 <= uint32((vf-58)&255) {
		eg = eg + 1
		q0 = q1
		goto eA
	}
	aE = q1
	goto G
eB:
	ef = o + 1
	iW = 1
eC:
	le = int32(*(*uint8)(unsafe.Add(a, uint32(ef))))
	if le == 0 {
		goto eD
	}
	qZ = iW + 1
	if le != 93 {
		ef = ef + 1
		iW = qZ
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	w = qZ
	goto b
aQ:
	lc = 156
	*(*int32)(unsafe.Add(a, uint32(c))) = lc
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ld != 48 {
		goto an
	}
	vb = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if vb|32 != 120 {
		goto an
	}
	vc = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	vd = int32(*(*uint8)(unsafe.Add(a, uint32(vc)+uint32(_consts[48]))))
	if vd&8 == 0 {
		goto an
	}
	ed = o + 3
	iV = 3
eE:
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(ed))))
	ve = int32(*(*uint8)(unsafe.Add(a, uint32(ee)+uint32(_consts[48]))))
	if ve&8 == 0 {
		goto eF
	}
eG:
	ed = ed + 1
	iV = iV + 1
	goto eE
dC:
	va = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if 245 < uint32((va-58)&255) {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 142
	goto k
eH:
	if a7 == 39 {
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	w = dh
	goto b
aY:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	w = qY
	goto b
eJ:
	iT = 1
	la = k5
eK:
	if a7 == la&255 {
		goto eL
	}
	qX = iT
eM:
	iU = qX + 1
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(o+base.I32_wrap_i64(iU)))))
	if lb != 0 {
		iT = iU
		la = lb
		goto eK
	}
	qY = iU
	goto aY
dB:
	*(*int32)(unsafe.Add(a, uint32(c))) = 115
	goto k
dA:
	*(*int32)(unsafe.Add(a, uint32(c))) = 103
	goto k
dz:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25
	goto k
dm:
	u8 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if u8 != 124 {
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 112
	w = 2
	goto b
dr:
	u7 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if u7 != 61 {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 53
	w = 2
	goto b
dp:
	u6 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	switch u6 - 61 {
	case 0:
		goto eP
	case 1:
		goto eQ
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 55
	goto k
do:
	u5 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	switch u5 - 60 {
	case 0:
		goto eR
	case 1:
		goto eS
	case 2:
		goto eT
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 57
	goto k
dq:
	*(*int32)(unsafe.Add(a, uint32(c))) = 54
	u4 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if u4 == 61 {
		goto eU
	}
	qW = 1
eV:
	w = qW
	goto b
dy:
	*(*int32)(unsafe.Add(a, uint32(c))) = 111
	goto k
ds:
	u2 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if u2 != 42 {
		goto aU
	}
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	if k7 == 0 {
		goto aU
	}
	ca = o + 3
	dg = 3
	k8 = k7
eW:
	if k8&255 == 42 {
		goto eX
	}
eY:
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	if k9 == 0 {
		qV = dg
		goto aZ
	}
	ca = ca + 1
	dg = dg + 1
	k8 = k9
	goto eW
dx:
	*(*int32)(unsafe.Add(a, uint32(c))) = 109
	goto k
dw:
	*(*int32)(unsafe.Add(a, uint32(c))) = 107
	goto k
dv:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	goto k
du:
	*(*int32)(unsafe.Add(a, uint32(c))) = 23
	goto k
dt:
	*(*int32)(unsafe.Add(a, uint32(c))) = 22
	goto k
dn:
	uZ = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	switch uZ - 45 {
	case 0:
		goto eZ
	default:
	case 17:
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 108
	goto k
dj:
	eb = o + 1
	qS = df
e1:
	qT = qS + 1
	uX = int32(*(*uint8)(unsafe.Add(a, uint32(eb))))
	k6 = 1
	uY = int32(*(*uint8)(unsafe.Add(a, uint32(uX)+uint32(_consts[48]))))
	if uY&k6 != 0 {
		eb = eb + k6
		qS = qT
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 184
	w = qT
	goto b
dk:
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if k5 != 0 {
		goto eJ
	}
	qY = 1
	goto aY
dl:
	if a7 != 93 {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	w = 1
	goto b
e0:
	*(*int32)(unsafe.Add(a, uint32(c))) = 113
	u1 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	if u1 == 62 {
		goto e2
	}
	qU = 2
e3:
	w = qU
	goto b
eZ:
	ec = o + 2
	iS = 2
e4:
	u0 = int32(*(*uint8)(unsafe.Add(a, uint32(ec))))
	switch u0 {
	case 0, 10:
		goto e5
	default:
	}
	ec = ec + 1
	iS = iS + 1
	goto e4
e5:
	*(*int32)(unsafe.Add(a, uint32(c))) = 185
	w = iS
	goto b
e2:
	qU = 3
	goto e3
aZ:
	*(*int32)(unsafe.Add(a, uint32(c))) = 185
	w = qV
	goto b
e6:
	qV = dg + 1
	goto aZ
eX:
	u3 = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	if u3 == 47 {
		goto e6
	}
	goto eY
eU:
	qW = 2
	goto eV
eR:
	*(*int32)(unsafe.Add(a, uint32(c))) = 105
	w = 2
	goto b
eT:
	*(*int32)(unsafe.Add(a, uint32(c))) = 53
	w = 2
	goto b
eS:
	*(*int32)(unsafe.Add(a, uint32(c))) = 56
	w = 2
	goto b
eQ:
	*(*int32)(unsafe.Add(a, uint32(c))) = 106
	w = 2
	goto b
eP:
	*(*int32)(unsafe.Add(a, uint32(c))) = 58
	w = 2
	goto b
eO:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	goto k
eN:
	*(*int32)(unsafe.Add(a, uint32(c))) = 104
	goto k
eL:
	dh = iT + 1
	u9 = int32(*(*uint8)(unsafe.Add(a, uint32(o+base.I32_wrap_i64(dh)))))
	if u9 != a7 {
		goto eH
	}
	qX = dh
	goto eM
eI:
	*(*int32)(unsafe.Add(a, uint32(c))) = 118
	w = dh
	goto b
eF:
	if ee != 95 {
		Y = iV
		bb = ee
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 183
	goto eG
eD:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	w = iW
	goto b
a0:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	w = q5
	goto b
et:
	q5 = 1
	goto a0
e7:
	if i0 != 0 {
		aE = di
		goto G
	}
	q5 = di
	goto a0
ao:
	goto e7
a1:
	iZ = q4 + 1
	li = int32(*(*uint8)(unsafe.Add(a, uint32(o+base.I32_wrap_i64(iZ)))))
	if li != 0 {
		lg = li
		W = iZ
		aC = iY
		goto eu
	}
	di = iZ
	i0 = iY
	goto ao
ev:
	q4 = W
	iY = aC + 1
	goto a1
aX:
	if eh != 58 {
		di = W
		i0 = aC
		goto ao
	}
	q3 = W + 1
	vi = int32(*(*uint8)(unsafe.Add(a, uint32(o+base.I32_wrap_i64(q3)))))
	if vi != 58 {
		di = W
		i0 = aC
		goto ao
	}
	q4 = q3
	iY = aC
	goto a1
ey:
	lh = 1
	vh = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+uint32(_consts[48]))))
	if vh&lh == 0 {
		ei = ei + lh
		iX = q2
		goto ew
	}
	goto ez
er:
	X = N + 1
	goto v
a2:
	vt = int32(*(*uint8)(unsafe.Add(a, uint32(cc)+uint32(_consts[51]))))
	*(*int32)(unsafe.Add(a, uint32(c))) = vt
	goto aW
es:
	lm = ll
e8:
	cc = lm & 255
	CI = int64(*(*uint8)(unsafe.Add(a, uint32(cc)+uint32(_consts[52]))))
	if N != CI {
		goto aa
	}
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(cc<<1)+uint32(_consts[53]))))
	vo = int32(*(*uint8)(unsafe.Add(a, uint32(ek)+uint32(_consts[54]))))
	if lk&223 != vo {
		goto aa
	}
	vp = int32(*(*uint8)(unsafe.Add(a, uint32(ek)+uint32(_consts[55]))))
	vq = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if vp != vq&223 {
		goto aa
	}
	if N < 3 {
		goto a2
	}
	q7 = N - 2
	el = o + 2
	em = ek + 23762786
e9:
	vr = int32(*(*uint8)(unsafe.Add(a, uint32(em))))
	vs = int32(*(*uint8)(unsafe.Add(a, uint32(el))))
	if vr != vs&223 {
		goto aa
	}
	ln = 1
	q8 = q7 - 1
	if q8 != 0 {
		q7 = q8
		el = el + ln
		em = em + ln
		goto e9
	}
	goto a2
aa:
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(cc)+uint32(_consts[56]))))
	if lo != 0 {
		lm = lo
		goto e8
	}
	goto aW
a3:
	w = rc + rb
	goto b
en:
	ra = 1
	if dj&ra == 0 {
		rb = dj
		rc = ra
		goto a3
	}
	goto eo
fa:
	rb = i1
	rc = base.I64_extend_i32_u(base.B2i32(ep != 0))
	goto a3
aV:
	goto fa
a4:
	if (ba|32)&255 != 101 {
		Y = aD
		bb = ba
		goto J
	}
	lz = o + lx
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(lz+1))))
	if uint32((lA-58)&255) <= 245 {
		goto fb
	}
fc:
	if ly == 156 {
		goto fd
	}
fe:
	ex = base.I32_wrap_i64(aD) + o + 2
	i5 = aD + 2
ff:
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(ex))))
	if uint32((ey-58)&255) <= 245 {
		goto fg
	}
fh:
	ex = ex + 1
	i5 = i5 + 1
	goto ff
a5:
	a9 = lu
	i3 = dk
	et = 154
	eu = a8
	er = a9
	i2 = i3
	es = et
	lv = eu
a6:
	if er == 0 {
		goto fi
	}
	ev = base.I32_wrap_i64(i2)
	rf = i2
fj:
	lw = ev + 1
	i4 = rf + 1
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(ev+(o+1)))))
	if 245 < uint32((ew-58)&255) {
		ev = lw
		rf = i4
		goto fj
	}
	if ew&255 != 95 {
		lx = lw
		aD = i4
		ba = ew
		ly = lv
		goto a4
	}
	a9 = 0
	i3 = i4
	et = 183
	er = a9
	i2 = i3
	es = et
	goto a6
fk:
	lu = 1
	goto a5
ej:
	lr = ce & 255
	if lr == 95 {
		ls = 183
		*(*int32)(unsafe.Add(a, uint32(c))) = ls
		lt = ls
		goto ek
	}
	if lr != 46 {
		lx = cd
		aD = dk
		ba = ce
		ly = a8
		goto a4
	}
	if a8 != 156 {
		goto fk
	}
	lu = 0
	goto a5
fi:
	*(*int32)(unsafe.Add(a, uint32(c))) = es
	a9 = 1
	eu = es
	er = a9
	lv = eu
	goto a6
fb:
	switch lA - 43 {
	case 0, 2:
	default:
		Y = aD
		bb = ba
		goto J
	}
	vB = int32(*(*uint8)(unsafe.Add(a, uint32(lz+2))))
	if uint32((vB-58)&255) < 246 {
		Y = aD
		bb = ba
		goto J
	}
	goto fc
fd:
	*(*int32)(unsafe.Add(a, uint32(c))) = 154
	goto fe
fg:
	if ey&255 == 95 {
		*(*int32)(unsafe.Add(a, uint32(c))) = 183
		goto fh
	}
	Y = i5
	bb = ey
	goto J
dG:
	if az&36 != 0 {
		goto fl
	}
	if az&8 != 0 {
		goto fm
	}
	if az&18 == 0 {
		Z = qR
		goto x
	}
	vJ = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if vJ == 0 {
		Z = qR
		goto x
	}
	vK = m.G0
	lD = 16
	bc = vK - lD
	m.G0 = bc
	*(*int64)(unsafe.Add(a, uint32(bc)+8)) = 0
	vL = *(*int32)(unsafe.Add(a, uint32(G)+8))
	vM = *(*int32)(unsafe.Add(a, uint32(G)+12))
	vN = int32(*(*uint8)(unsafe.Add(a, uint32(G)+18)))
	vO = Fn20042(m, vL, bc+8, vM, vN)
	a = m.M
	CK = *(*int64)(unsafe.Add(a, uint32(bc)+8))
	m.G0 = bc + lD
	Z = CK
x:
	aA = base.I32_wrap_i64(Z)
	H = 0
	goto al
fl:
	CJ = *(*int64)(unsafe.Add(a, uint32(G)))
	Z = CJ
	goto x
fm:
	k2 = *(*float64)(unsafe.Add(a, uint32(G)))
	if base.F64_lt(k2, float64(-9.223372036854775e+18)) != 0 {
		goto fn
	}
	if base.F64_gt(k2, float64(9.223372036854775e+18)) != 0 {
		goto fo
	}
	Z = base.I64_trunc_sat_f64_s(k2)
	goto x
fn:
	Z = int64(-9223372036854775807 - 1)
	goto x
fo:
	Z = 9223372036854775807
	goto x
aR:
	lF = -1
	if az&1 != 0 {
		aA = lF
		H = 0
		goto al
	}
	vR = Fn19870(m, G, 1)
	a = m.M
	vS = m.ExcPending
	if vS != 0 {
		goto u
	}
	aA = lF
	H = vR
	goto al
fp:
	h3 = 0
fq:
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = 0
	b = h3 + (bO + F)
	k = n + 76
	d1 = 0
	b7 = 1
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	A7 = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+uint32(_consts[47]))))
	switch A7 {
	case 0:
		goto fr
	case 1:
		goto fs
	case 2, 27:
		aw = b7
		goto y
	case 3:
		goto a7
	case 4, 5:
		goto ft
	case 6:
		goto fu
	case 7:
		goto fv
	case 8:
		goto fw
	case 9:
		goto fx
	case 10:
		goto fy
	case 11:
		goto fz
	case 12:
		goto fA
	case 13:
		goto fB
	case 14:
		goto fC
	case 15:
		goto fD
	case 16:
		goto fE
	case 17:
		goto fF
	case 18:
		goto fG
	case 19:
		goto fH
	case 20:
		goto fI
	case 21:
		goto fJ
	case 22:
		goto fK
	case 23:
		goto fL
	case 24:
		goto fM
	case 25:
		goto fN
	case 26:
		goto fO
	default:
	case 29:
		goto fP
	case 30:
		goto fQ
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 186
m:
	a2 = 1
K:
	E = a2
d:
	BQ = *(*int32)(unsafe.Add(a, uint32(n)+76))
	if 4294967293 < uint32(BQ-186) {
		h3 = h3 + base.I32_wrap_i64(E)
		goto fq
	}
	l = n + 72
	uE = 0
	b8 = 1
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	BR = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+uint32(_consts[47]))))
	switch BR {
	case 0:
		goto fR
	case 1:
		goto fS
	case 2, 27:
		a4 = b8
		goto z
	case 3:
		goto a8
	case 4, 5:
		goto fT
	case 6:
		goto fU
	case 7:
		goto fV
	case 8:
		goto fW
	case 9:
		goto fX
	case 10:
		goto fY
	case 11:
		goto fZ
	case 12:
		goto f0
	case 13:
		goto f1
	case 14:
		goto f2
	case 15:
		goto f3
	case 16:
		goto f4
	case 17:
		goto f5
	case 18:
		goto f6
	case 19:
		goto f7
	case 20:
		goto f8
	case 21:
		goto f9
	case 22:
		goto ga
	case 23:
		goto gb
	case 24:
		goto gc
	case 25:
		goto gd
	case 26:
		goto ge
	default:
	case 29:
		goto gf
	case 30:
		goto gg
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 186
a:
	Cy = *(*int32)(unsafe.Add(a, uint32(n)+72))
	switch Cy - 23 {
	case 0, 2:
		goto gh
	default:
		qP = 9298503
		qQ = I
	}
gi:
	CA = *(*int32)(unsafe.Add(a, uint32(l0)))
	CB = *(*int32)(unsafe.Add(a, uint32(CA)+20))
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = b
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = qP
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = F
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = qQ
	CC = Fn20047(m, CB, 8558348, n+32)
	a = m.M
	CD = m.ExcPending
	if CD != 0 {
		goto u
	}
	Fn19995(m, l0, CC, -1, 1, 14031)
	a = m.M
	CE = m.ExcPending
	if CE != 0 {
		goto u
	}
	goto t
ab:
	if H != 0 {
		goto gj
	}
	pL = -1
	Fn19995(m, l0, F, pL, 1, pL)
	a = m.M
	A6 = m.ExcPending
	if A6 != 0 {
		goto u
	}
	goto t
gk:
	*(*int32)(unsafe.Add(a, uint32(n)+72)) = h1
	if 0 < bO {
		goto fp
	}
	goto ab
ap:
	if bO == 0 {
		lG = h2
		cf = cf + 1
		goto dH
	}
	goto gk
aq:
	bO = bN
	h1 = bM
	h2 = bN
	goto ap
gl:
	if bM == 19 {
		goto aq
	}
	if bM == 125 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = H
	Fn20871(m, l0, 8575521, n)
	a = m.M
	A4 = m.ExcPending
	if A4 != 0 {
		goto u
	}
	goto t
L:
	wz = int32(*(*uint8)(unsafe.Add(a, uint32(bh&255)+uint32(_consts[48]))))
	if wz&70 == 0 {
		aH = ac
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	e0 = base.I32_wrap_i64(ac) + p + 1
	rG = ac
gm:
	rH = rG + 1
	wA = int32(*(*uint8)(unsafe.Add(a, uint32(e0))))
	wB = int32(*(*uint8)(unsafe.Add(a, uint32(wA)+uint32(_consts[48]))))
	if wB&70 != 0 {
		e0 = e0 + 1
		rG = rH
		goto gm
	}
	aH = rH
	goto I
ar:
	cj = 0
	dq = dl
	ck = lQ
	be = lP
gn:
	if uint32((ck-58)&255) <= 245 {
		goto gp
	}
	l9 = be
gq:
	wx = int32(*(*uint8)(unsafe.Add(a, uint32(cj+(p+1)))))
	cj = cj + 1
	dq = dq + 1
	ck = wx
	be = l9
	goto gn
w:
	eR = p + base.I32_wrap_i64(ab)
	rD = ab - 1
gr:
	rE = rD + 1
	wv = int32(*(*uint8)(unsafe.Add(a, uint32(eR))))
	ww = int32(*(*uint8)(unsafe.Add(a, uint32(wv)+uint32(_consts[48]))))
	if ww&70 != 0 {
		eR = eR + 1
		rD = rE
		goto gr
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 60
	x = rE
	goto c
a9:
	*(*int32)(unsafe.Add(a, uint32(d))) = 110
	goto l
d7:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	x = 0
	goto c
d8:
	wt = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if wt != 187 {
		ab = b0
		goto w
	}
	wu = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	if wu != 191 {
		ab = b0
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 184
	x = 3
	goto c
dJ:
	wr = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if wr != 39 {
		ab = b0
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 155
	l5 = p + 1
	rz = 1
gs:
	dp = rz + 1
	eO = l5 + 1
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(eO))))
	ws = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+uint32(_consts[48]))))
	if ws&8 != 0 {
		l5 = eO
		rz = dp
		goto gs
	}
	if l6 == 39 {
		goto gt
	}
gu:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	eP = eO
	jf = dp
gv:
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(eP))))
	if eQ == 0 {
		goto ba
	}
	if eQ == 39 {
		goto ba
	}
	eP = eP + 1
	jf = jf + 1
	goto gv
dK:
	wg = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	wh = int32(*(*uint8)(unsafe.Add(a, uint32(wg)+uint32(_consts[47]))))
	if 2 < uint32(wh) {
		ab = b0
		goto w
	}
	eK = p + 2
	rw = 1
gw:
	O = rw + 1
	lW = int32(*(*uint8)(unsafe.Add(a, uint32(eK))))
	wi = int32(*(*uint8)(unsafe.Add(a, uint32(lW)+uint32(_consts[47]))))
	if uint32(wi) < 3 {
		eK = eK + 1
		rw = O
		goto gw
	}
	wj = int32(*(*uint8)(unsafe.Add(a, uint32(lW)+uint32(_consts[48]))))
	if wj&70 != 0 {
		goto gx
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 60
	wk = int32(*(*uint8)(unsafe.Add(a, uint32(p+base.I32_wrap_i64(O)-1))))
	CL = int64(*(*uint8)(unsafe.Add(a, uint32(wk)+uint32(_consts[49]))))
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	CM = int64(*(*uint8)(unsafe.Add(a, uint32(lX)+uint32(_consts[49]))))
	CN = base.I64_rem_s(O^(CL*3^CM<<2), int64(127))
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(CN))+uint32(_consts[50]))))
	if lY != 0 {
		goto gy
	}
bb:
	x = O
	goto c
dL:
	*(*int32)(unsafe.Add(a, uint32(d))) = 157
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if lS == 0 {
		goto gz
	}
	lT = lS
	aa = 1
	aF = dl
gA:
	eI = lT & 255
	wd = int32(*(*uint8)(unsafe.Add(a, uint32(eI)+uint32(_consts[48]))))
	if wd&70 != 0 {
		goto gB
	}
	if eI != 40 {
		goto bc
	}
	if aF <= 0 {
		goto bc
	}
	eJ = p + base.I32_wrap_i64(aa) + 1
	jb = aa + 1
gC:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(eJ))))
	if ch == 0 {
		goto gD
	}
	rs = jb + 1
	if ch != 41 {
		goto gE
	}
gF:
	if ch == 41 {
		aH = rs
		goto I
	}
gD:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	x = jb
	goto c
dM:
	*(*int32)(unsafe.Add(a, uint32(d))) = 157
	eH = p + 1
	rq = dl
gG:
	rr = rq + 1
	wc = int32(*(*uint8)(unsafe.Add(a, uint32(eH))))
	if 246 <= uint32((wc-58)&255) {
		eH = eH + 1
		rq = rr
		goto gG
	}
	aH = rr
	goto I
gH:
	eG = p + 1
	ja = 1
gI:
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(eG))))
	if lR == 0 {
		goto gJ
	}
	rp = ja + 1
	if lR != 93 {
		eG = eG + 1
		ja = rp
		goto gI
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 60
	x = rp
	goto c
aS:
	lP = 156
	*(*int32)(unsafe.Add(a, uint32(d))) = lP
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if lQ != 48 {
		goto ar
	}
	v8 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if v8|32 != 120 {
		goto ar
	}
	v9 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	wa = int32(*(*uint8)(unsafe.Add(a, uint32(v9)+uint32(_consts[48]))))
	if wa&8 == 0 {
		goto ar
	}
	eE = p + 3
	i9 = 3
gK:
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(eE))))
	wb = int32(*(*uint8)(unsafe.Add(a, uint32(eF)+uint32(_consts[48]))))
	if wb&8 == 0 {
		goto gL
	}
gM:
	eE = eE + 1
	i9 = i9 + 1
	goto gK
d6:
	v7 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if 245 < uint32((v7-58)&255) {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 142
	goto l
gN:
	if bd == 39 {
		goto gO
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 60
	x = dn
	goto c
bd:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	x = ro
	goto c
gP:
	i7 = 1
	lN = lI
gQ:
	if bd == lN&255 {
		goto gR
	}
	rn = i7
gS:
	i8 = rn + 1
	lO = int32(*(*uint8)(unsafe.Add(a, uint32(p+base.I32_wrap_i64(i8)))))
	if lO != 0 {
		i7 = i8
		lN = lO
		goto gQ
	}
	ro = i8
	goto bd
d5:
	*(*int32)(unsafe.Add(a, uint32(d))) = 115
	goto l
d4:
	*(*int32)(unsafe.Add(a, uint32(d))) = 103
	goto l
d3:
	*(*int32)(unsafe.Add(a, uint32(d))) = 25
	goto l
dQ:
	v5 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if v5 != 124 {
		goto gT
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 112
	x = 2
	goto c
dV:
	v4 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if v4 != 61 {
		goto gU
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 53
	x = 2
	goto c
dT:
	v3 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	switch v3 - 61 {
	case 0:
		goto gV
	case 1:
		goto gW
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 55
	goto l
dS:
	v2 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	switch v2 - 60 {
	case 0:
		goto gX
	case 1:
		goto gY
	case 2:
		goto gZ
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 57
	goto l
dU:
	*(*int32)(unsafe.Add(a, uint32(d))) = 54
	v1 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if v1 == 61 {
		goto g0
	}
	rm = 1
g1:
	x = rm
	goto c
d2:
	*(*int32)(unsafe.Add(a, uint32(d))) = 111
	goto l
dW:
	vZ = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if vZ != 42 {
		goto a9
	}
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	if lK == 0 {
		goto a9
	}
	cg = p + 3
	dm = 3
	lL = lK
g2:
	if lL&255 == 42 {
		goto g3
	}
g4:
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	if lM == 0 {
		rl = dm
		goto be
	}
	cg = cg + 1
	dm = dm + 1
	lL = lM
	goto g2
d1:
	*(*int32)(unsafe.Add(a, uint32(d))) = 109
	goto l
d0:
	*(*int32)(unsafe.Add(a, uint32(d))) = 107
	goto l
dZ:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	goto l
dY:
	*(*int32)(unsafe.Add(a, uint32(d))) = 23
	goto l
dX:
	*(*int32)(unsafe.Add(a, uint32(d))) = 22
	goto l
dR:
	vW = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	switch vW - 45 {
	case 0:
		goto g5
	default:
	case 17:
		goto g6
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 108
	goto l
dN:
	eC = p + 1
	ri = dl
g7:
	rj = ri + 1
	vU = int32(*(*uint8)(unsafe.Add(a, uint32(eC))))
	lJ = 1
	vV = int32(*(*uint8)(unsafe.Add(a, uint32(vU)+uint32(_consts[48]))))
	if vV&lJ != 0 {
		eC = eC + lJ
		ri = rj
		goto g7
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 184
	x = rj
	goto c
dO:
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if lI != 0 {
		goto gP
	}
	ro = 1
	goto bd
dP:
	if bd != 93 {
		goto gH
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 60
	x = 1
	goto c
g6:
	*(*int32)(unsafe.Add(a, uint32(d))) = 113
	vY = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	if vY == 62 {
		goto g8
	}
	rk = 2
g9:
	x = rk
	goto c
g5:
	eD = p + 2
	i6 = 2
ha:
	vX = int32(*(*uint8)(unsafe.Add(a, uint32(eD))))
	switch vX {
	case 0, 10:
		goto hb
	default:
	}
	eD = eD + 1
	i6 = i6 + 1
	goto ha
hb:
	*(*int32)(unsafe.Add(a, uint32(d))) = 185
	x = i6
	goto c
g8:
	rk = 3
	goto g9
be:
	*(*int32)(unsafe.Add(a, uint32(d))) = 185
	x = rl
	goto c
hc:
	rl = dm + 1
	goto be
g3:
	v0 = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	if v0 == 47 {
		goto hc
	}
	goto g4
g0:
	rm = 2
	goto g1
gX:
	*(*int32)(unsafe.Add(a, uint32(d))) = 105
	x = 2
	goto c
gZ:
	*(*int32)(unsafe.Add(a, uint32(d))) = 53
	x = 2
	goto c
gY:
	*(*int32)(unsafe.Add(a, uint32(d))) = 56
	x = 2
	goto c
gW:
	*(*int32)(unsafe.Add(a, uint32(d))) = 106
	x = 2
	goto c
gV:
	*(*int32)(unsafe.Add(a, uint32(d))) = 58
	x = 2
	goto c
gU:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	goto l
gT:
	*(*int32)(unsafe.Add(a, uint32(d))) = 104
	goto l
gR:
	dn = i7 + 1
	v6 = int32(*(*uint8)(unsafe.Add(a, uint32(p+base.I32_wrap_i64(dn)))))
	if v6 != bd {
		goto gN
	}
	rn = dn
	goto gS
gO:
	*(*int32)(unsafe.Add(a, uint32(d))) = 118
	x = dn
	goto c
gL:
	if eF != 95 {
		ac = i9
		bh = eF
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 183
	goto gM
gJ:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	x = ja
	goto c
bf:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	x = rv
	goto c
gz:
	rv = 1
	goto bf
hd:
	if je != 0 {
		aH = do
		goto I
	}
	rv = do
	goto bf
as:
	goto hd
bg:
	jd = ru + 1
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(p+base.I32_wrap_i64(jd)))))
	if lV != 0 {
		lT = lV
		aa = jd
		aF = jc
		goto gA
	}
	do = jd
	je = jc
	goto as
gB:
	ru = aa
	jc = aF + 1
	goto bg
bc:
	if eI != 58 {
		do = aa
		je = aF
		goto as
	}
	rt = aa + 1
	wf = int32(*(*uint8)(unsafe.Add(a, uint32(p+base.I32_wrap_i64(rt)))))
	if wf != 58 {
		do = aa
		je = aF
		goto as
	}
	ru = rt
	jc = aF
	goto bg
gE:
	lU = 1
	we = int32(*(*uint8)(unsafe.Add(a, uint32(ch)+uint32(_consts[48]))))
	if we&lU == 0 {
		eJ = eJ + lU
		jb = rs
		goto gC
	}
	goto gF
gx:
	ab = O + 1
	goto w
bh:
	wq = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+uint32(_consts[51]))))
	*(*int32)(unsafe.Add(a, uint32(d))) = wq
	goto bb
gy:
	lZ = lY
he:
	ci = lZ & 255
	CO = int64(*(*uint8)(unsafe.Add(a, uint32(ci)+uint32(_consts[52]))))
	if O != CO {
		goto ac
	}
	eL = int32(*(*uint16)(unsafe.Add(a, uint32(ci<<1)+uint32(_consts[53]))))
	wl = int32(*(*uint8)(unsafe.Add(a, uint32(eL)+uint32(_consts[54]))))
	if lX&223 != wl {
		goto ac
	}
	wm = int32(*(*uint8)(unsafe.Add(a, uint32(eL)+uint32(_consts[55]))))
	wn = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if wm != wn&223 {
		goto ac
	}
	if O < 3 {
		goto bh
	}
	rx = O - 2
	eM = p + 2
	eN = eL + 23762786
hf:
	wo = int32(*(*uint8)(unsafe.Add(a, uint32(eN))))
	wp = int32(*(*uint8)(unsafe.Add(a, uint32(eM))))
	if wo != wp&223 {
		goto ac
	}
	l3 = 1
	ry = rx - 1
	if ry != 0 {
		rx = ry
		eM = eM + l3
		eN = eN + l3
		goto hf
	}
	goto bh
ac:
	l4 = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+uint32(_consts[56]))))
	if l4 != 0 {
		lZ = l4
		goto he
	}
	goto bb
bi:
	x = rC + rB
	goto c
gt:
	rA = 1
	if dp&rA == 0 {
		rB = dp
		rC = rA
		goto bi
	}
	goto gu
hg:
	rB = jf
	rC = base.I64_extend_i32_u(base.B2i32(eQ != 0))
	goto bi
ba:
	goto hg
bj:
	if (bg|32)&255 != 101 {
		ac = aG
		bh = bg
		goto L
	}
	mf = p + md
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(mf+1))))
	if uint32((mg-58)&255) <= 245 {
		goto hh
	}
hi:
	if me == 156 {
		goto hj
	}
hk:
	eY = base.I32_wrap_i64(aG) + p + 2
	jj = aG + 2
hl:
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(eY))))
	if uint32((eZ-58)&255) <= 245 {
		goto hm
	}
hn:
	eY = eY + 1
	jj = jj + 1
	goto hl
bk:
	bf = ma
	jh = dq
	eU = 154
	eV = be
	eS = bf
	jg = jh
	eT = eU
	mb = eV
bl:
	if eS == 0 {
		goto ho
	}
	eW = base.I32_wrap_i64(jg)
	rF = jg
hp:
	mc = eW + 1
	ji = rF + 1
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(eW+(p+1)))))
	if 245 < uint32((eX-58)&255) {
		eW = mc
		rF = ji
		goto hp
	}
	if eX&255 != 95 {
		md = mc
		aG = ji
		bg = eX
		me = mb
		goto bj
	}
	bf = 0
	jh = ji
	eU = 183
	eS = bf
	jg = jh
	eT = eU
	goto bl
hq:
	ma = 1
	goto bk
gp:
	l7 = ck & 255
	if l7 == 95 {
		l8 = 183
		*(*int32)(unsafe.Add(a, uint32(d))) = l8
		l9 = l8
		goto gq
	}
	if l7 != 46 {
		md = cj
		aG = dq
		bg = ck
		me = be
		goto bj
	}
	if be != 156 {
		goto hq
	}
	ma = 0
	goto bk
ho:
	*(*int32)(unsafe.Add(a, uint32(d))) = eT
	bf = 1
	eV = eT
	eS = bf
	mb = eV
	goto bl
hh:
	switch mg - 43 {
	case 0, 2:
	default:
		ac = aG
		bh = bg
		goto L
	}
	wy = int32(*(*uint8)(unsafe.Add(a, uint32(mf+2))))
	if uint32((wy-58)&255) < 246 {
		ac = aG
		bh = bg
		goto L
	}
	goto hi
hj:
	*(*int32)(unsafe.Add(a, uint32(d))) = 154
	goto hk
hm:
	if eZ&255 == 95 {
		*(*int32)(unsafe.Add(a, uint32(d))) = 183
		goto hn
	}
	ac = jj
	bh = eZ
	goto L
d9:
	e3 = e1
	cl = 1
hr:
	q = e3 + eA
	e = n + 76
	dr = 0
	b1 = 1
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	wC = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+uint32(_consts[47]))))
	switch wC {
	case 0:
		goto hs
	case 1:
		goto ht
	case 2, 27:
		ae = b1
		goto A
	case 3:
		goto bm
	case 4, 5:
		goto hu
	case 6:
		goto hv
	case 7:
		goto hw
	case 8:
		goto hx
	case 9:
		goto hy
	case 10:
		goto hz
	case 11:
		goto hA
	case 12:
		goto hB
	case 13:
		goto hC
	case 14:
		goto hD
	case 15:
		goto hE
	case 16:
		goto hF
	case 17:
		goto hG
	case 18:
		goto hH
	case 19:
		goto hI
	case 20:
		goto hJ
	case 21:
		goto hK
	case 22:
		goto hL
	case 23:
		goto hM
	case 24:
		goto hN
	case 25:
		goto hO
	case 26:
		goto hP
	default:
	case 29:
		goto hQ
	case 30:
		goto hR
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
n:
	aK = 1
M:
	y = aK
e:
	ft = *(*int32)(unsafe.Add(a, uint32(n)+76))
	switch ft - 22 {
	case 0:
		goto hS
	case 1:
		goto hT
	default:
	}
	if ft != 186 {
		fu = ft
		cr = cl
		goto at
	}
	goto ab
hU:
	mP = mO
	aB = fu
	goto ea
N:
	xi = int32(*(*uint8)(unsafe.Add(a, uint32(bm&255)+uint32(_consts[48]))))
	if xi&70 == 0 {
		aK = af
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	fs = base.I32_wrap_i64(af) + q + 1
	r6 = af
hV:
	r7 = r6 + 1
	xj = int32(*(*uint8)(unsafe.Add(a, uint32(fs))))
	xk = int32(*(*uint8)(unsafe.Add(a, uint32(xj)+uint32(_consts[48]))))
	if xk&70 != 0 {
		fs = fs + 1
		r6 = r7
		goto hV
	}
	aK = r7
	goto M
au:
	cp = 0
	dw = dr
	cq = mp
	bj = mo
hW:
	if uint32((cq-58)&255) <= 245 {
		goto hX
	}
	mF = bj
hY:
	xg = int32(*(*uint8)(unsafe.Add(a, uint32(cp+(q+1)))))
	cp = cp + 1
	dw = dw + 1
	cq = xg
	bj = mF
	goto hW
A:
	fj = q + base.I32_wrap_i64(ae)
	r3 = ae - 1
hZ:
	r4 = r3 + 1
	xe = int32(*(*uint8)(unsafe.Add(a, uint32(fj))))
	xf = int32(*(*uint8)(unsafe.Add(a, uint32(xe)+uint32(_consts[48]))))
	if xf&70 != 0 {
		fj = fj + 1
		r3 = r4
		goto hZ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 60
	y = r4
	goto e
bn:
	*(*int32)(unsafe.Add(a, uint32(e))) = 110
	goto n
hQ:
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	y = 0
	goto e
hR:
	xc = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if xc != 187 {
		ae = b1
		goto A
	}
	xd = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	if xd != 191 {
		ae = b1
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 184
	y = 3
	goto e
hs:
	xa = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if xa != 39 {
		ae = b1
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 155
	mB = q + 1
	rZ = 1
h0:
	dv = rZ + 1
	fg = mB + 1
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(fg))))
	xb = int32(*(*uint8)(unsafe.Add(a, uint32(mC)+uint32(_consts[48]))))
	if xb&8 != 0 {
		mB = fg
		rZ = dv
		goto h0
	}
	if mC == 39 {
		goto h1
	}
h2:
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	fh = fg
	jt = dv
h3:
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(fh))))
	if fi == 0 {
		goto bo
	}
	if fi == 39 {
		goto bo
	}
	fh = fh + 1
	jt = jt + 1
	goto h3
ht:
	wZ = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	w0 = int32(*(*uint8)(unsafe.Add(a, uint32(wZ)+uint32(_consts[47]))))
	if 2 < uint32(w0) {
		ae = b1
		goto A
	}
	fc = q + 2
	rW = 1
h4:
	P = rW + 1
	mv = int32(*(*uint8)(unsafe.Add(a, uint32(fc))))
	w1 = int32(*(*uint8)(unsafe.Add(a, uint32(mv)+uint32(_consts[47]))))
	if uint32(w1) < 3 {
		fc = fc + 1
		rW = P
		goto h4
	}
	w2 = int32(*(*uint8)(unsafe.Add(a, uint32(mv)+uint32(_consts[48]))))
	if w2&70 != 0 {
		goto h5
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 60
	w3 = int32(*(*uint8)(unsafe.Add(a, uint32(q+base.I32_wrap_i64(P)-1))))
	CP = int64(*(*uint8)(unsafe.Add(a, uint32(w3)+uint32(_consts[49]))))
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	CQ = int64(*(*uint8)(unsafe.Add(a, uint32(mw)+uint32(_consts[49]))))
	CR = base.I64_rem_s(P^(CP*3^CQ<<2), int64(127))
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(CR))+uint32(_consts[50]))))
	if mx != 0 {
		goto h6
	}
bp:
	y = P
	goto e
hu:
	*(*int32)(unsafe.Add(a, uint32(e))) = 157
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if mr == 0 {
		goto h7
	}
	ms = mr
	ad = 1
	aI = dr
h8:
	fa = ms & 255
	wW = int32(*(*uint8)(unsafe.Add(a, uint32(fa)+uint32(_consts[48]))))
	if wW&70 != 0 {
		goto h9
	}
	if fa != 40 {
		goto bq
	}
	if aI <= 0 {
		goto bq
	}
	fb = q + base.I32_wrap_i64(ad) + 1
	jp = ad + 1
ia:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(fb))))
	if cn == 0 {
		goto ib
	}
	rS = jp + 1
	if cn != 41 {
		goto ic
	}
id:
	if cn == 41 {
		aK = rS
		goto M
	}
ib:
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	y = jp
	goto e
hv:
	*(*int32)(unsafe.Add(a, uint32(e))) = 157
	e9 = q + 1
	rQ = dr
ie:
	rR = rQ + 1
	wV = int32(*(*uint8)(unsafe.Add(a, uint32(e9))))
	if 246 <= uint32((wV-58)&255) {
		e9 = e9 + 1
		rQ = rR
		goto ie
	}
	aK = rR
	goto M
ig:
	e8 = q + 1
	jo = 1
ih:
	mq = int32(*(*uint8)(unsafe.Add(a, uint32(e8))))
	if mq == 0 {
		goto ii
	}
	rP = jo + 1
	if mq != 93 {
		e8 = e8 + 1
		jo = rP
		goto ih
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 60
	y = rP
	goto e
bm:
	mo = 156
	*(*int32)(unsafe.Add(a, uint32(e))) = mo
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if mp != 48 {
		goto au
	}
	wR = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if wR|32 != 120 {
		goto au
	}
	wS = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	wT = int32(*(*uint8)(unsafe.Add(a, uint32(wS)+uint32(_consts[48]))))
	if wT&8 == 0 {
		goto au
	}
	e6 = q + 3
	jn = 3
ij:
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(e6))))
	wU = int32(*(*uint8)(unsafe.Add(a, uint32(e7)+uint32(_consts[48]))))
	if wU&8 == 0 {
		goto ik
	}
il:
	e6 = e6 + 1
	jn = jn + 1
	goto ij
hP:
	wQ = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if 245 < uint32((wQ-58)&255) {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 142
	goto n
im:
	if bi == 39 {
		goto in
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 60
	y = dt
	goto e
br:
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	y = rO
	goto e
io:
	jl = 1
	mm = mh
ip:
	if bi == mm&255 {
		goto iq
	}
	rN = jl
ir:
	jm = rN + 1
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(q+base.I32_wrap_i64(jm)))))
	if mn != 0 {
		jl = jm
		mm = mn
		goto ip
	}
	rO = jm
	goto br
hO:
	*(*int32)(unsafe.Add(a, uint32(e))) = 115
	goto n
hN:
	*(*int32)(unsafe.Add(a, uint32(e))) = 103
	goto n
hM:
	*(*int32)(unsafe.Add(a, uint32(e))) = 25
	goto n
hz:
	wO = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if wO != 124 {
		goto is
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 112
	y = 2
	goto e
hE:
	wN = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if wN != 61 {
		goto it
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 53
	y = 2
	goto e
hC:
	wM = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	switch wM - 61 {
	case 0:
		goto iu
	case 1:
		goto iv
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 55
	goto n
hB:
	wL = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	switch wL - 60 {
	case 0:
		goto iw
	case 1:
		goto ix
	case 2:
		goto iy
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 57
	goto n
hD:
	*(*int32)(unsafe.Add(a, uint32(e))) = 54
	wK = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if wK == 61 {
		goto iz
	}
	rM = 1
iA:
	y = rM
	goto e
hL:
	*(*int32)(unsafe.Add(a, uint32(e))) = 111
	goto n
hF:
	wI = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if wI != 42 {
		goto bn
	}
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	if mj == 0 {
		goto bn
	}
	cm = q + 3
	ds = 3
	mk = mj
iB:
	if mk&255 == 42 {
		goto iC
	}
iD:
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(cm))))
	if ml == 0 {
		rL = ds
		goto bs
	}
	cm = cm + 1
	ds = ds + 1
	mk = ml
	goto iB
hK:
	*(*int32)(unsafe.Add(a, uint32(e))) = 109
	goto n
hJ:
	*(*int32)(unsafe.Add(a, uint32(e))) = 107
	goto n
hI:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	goto n
hH:
	*(*int32)(unsafe.Add(a, uint32(e))) = 23
	goto n
hG:
	*(*int32)(unsafe.Add(a, uint32(e))) = 22
	goto n
hA:
	wF = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	switch wF - 45 {
	case 0:
		goto iE
	default:
	case 17:
		goto iF
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 108
	goto n
hw:
	e4 = q + 1
	rI = dr
iG:
	rJ = rI + 1
	wD = int32(*(*uint8)(unsafe.Add(a, uint32(e4))))
	mi = 1
	wE = int32(*(*uint8)(unsafe.Add(a, uint32(wD)+uint32(_consts[48]))))
	if wE&mi != 0 {
		e4 = e4 + mi
		rI = rJ
		goto iG
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 184
	y = rJ
	goto e
hx:
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if mh != 0 {
		goto io
	}
	rO = 1
	goto br
hy:
	if bi != 93 {
		goto ig
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 60
	y = 1
	goto e
iF:
	*(*int32)(unsafe.Add(a, uint32(e))) = 113
	wH = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	if wH == 62 {
		goto iH
	}
	rK = 2
iI:
	y = rK
	goto e
iE:
	e5 = q + 2
	jk = 2
iJ:
	wG = int32(*(*uint8)(unsafe.Add(a, uint32(e5))))
	switch wG {
	case 0, 10:
		goto iK
	default:
	}
	e5 = e5 + 1
	jk = jk + 1
	goto iJ
iK:
	*(*int32)(unsafe.Add(a, uint32(e))) = 185
	y = jk
	goto e
iH:
	rK = 3
	goto iI
bs:
	*(*int32)(unsafe.Add(a, uint32(e))) = 185
	y = rL
	goto e
iL:
	rL = ds + 1
	goto bs
iC:
	wJ = int32(*(*uint8)(unsafe.Add(a, uint32(cm))))
	if wJ == 47 {
		goto iL
	}
	goto iD
iz:
	rM = 2
	goto iA
iw:
	*(*int32)(unsafe.Add(a, uint32(e))) = 105
	y = 2
	goto e
iy:
	*(*int32)(unsafe.Add(a, uint32(e))) = 53
	y = 2
	goto e
ix:
	*(*int32)(unsafe.Add(a, uint32(e))) = 56
	y = 2
	goto e
iv:
	*(*int32)(unsafe.Add(a, uint32(e))) = 106
	y = 2
	goto e
iu:
	*(*int32)(unsafe.Add(a, uint32(e))) = 58
	y = 2
	goto e
it:
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	goto n
is:
	*(*int32)(unsafe.Add(a, uint32(e))) = 104
	goto n
iq:
	dt = jl + 1
	wP = int32(*(*uint8)(unsafe.Add(a, uint32(q+base.I32_wrap_i64(dt)))))
	if wP != bi {
		goto im
	}
	rN = dt
	goto ir
in:
	*(*int32)(unsafe.Add(a, uint32(e))) = 118
	y = dt
	goto e
ik:
	if e7 != 95 {
		af = jn
		bm = e7
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 183
	goto il
ii:
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	y = jo
	goto e
bt:
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	y = rV
	goto e
h7:
	rV = 1
	goto bt
iM:
	if js != 0 {
		aK = du
		goto M
	}
	rV = du
	goto bt
av:
	goto iM
bu:
	jr = rU + 1
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(q+base.I32_wrap_i64(jr)))))
	if mu != 0 {
		ms = mu
		ad = jr
		aI = jq
		goto h8
	}
	du = jr
	js = jq
	goto av
h9:
	rU = ad
	jq = aI + 1
	goto bu
bq:
	if fa != 58 {
		du = ad
		js = aI
		goto av
	}
	rT = ad + 1
	wY = int32(*(*uint8)(unsafe.Add(a, uint32(q+base.I32_wrap_i64(rT)))))
	if wY != 58 {
		du = ad
		js = aI
		goto av
	}
	rU = rT
	jq = aI
	goto bu
ic:
	mt = 1
	wX = int32(*(*uint8)(unsafe.Add(a, uint32(cn)+uint32(_consts[48]))))
	if wX&mt == 0 {
		fb = fb + mt
		jp = rS
		goto ia
	}
	goto id
h5:
	ae = P + 1
	goto A
bv:
	w9 = int32(*(*uint8)(unsafe.Add(a, uint32(co)+uint32(_consts[51]))))
	*(*int32)(unsafe.Add(a, uint32(e))) = w9
	goto bp
h6:
	my = mx
iN:
	co = my & 255
	CS = int64(*(*uint8)(unsafe.Add(a, uint32(co)+uint32(_consts[52]))))
	if P != CS {
		goto ad
	}
	fd = int32(*(*uint16)(unsafe.Add(a, uint32(co<<1)+uint32(_consts[53]))))
	w4 = int32(*(*uint8)(unsafe.Add(a, uint32(fd)+uint32(_consts[54]))))
	if mw&223 != w4 {
		goto ad
	}
	w5 = int32(*(*uint8)(unsafe.Add(a, uint32(fd)+uint32(_consts[55]))))
	w6 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if w5 != w6&223 {
		goto ad
	}
	if P < 3 {
		goto bv
	}
	rX = P - 2
	fe = q + 2
	ff = fd + 23762786
iO:
	w7 = int32(*(*uint8)(unsafe.Add(a, uint32(ff))))
	w8 = int32(*(*uint8)(unsafe.Add(a, uint32(fe))))
	if w7 != w8&223 {
		goto ad
	}
	mz = 1
	rY = rX - 1
	if rY != 0 {
		rX = rY
		fe = fe + mz
		ff = ff + mz
		goto iO
	}
	goto bv
ad:
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(co)+uint32(_consts[56]))))
	if mA != 0 {
		my = mA
		goto iN
	}
	goto bp
bw:
	y = r2 + r1
	goto e
h1:
	r0 = 1
	if dv&r0 == 0 {
		r1 = dv
		r2 = r0
		goto bw
	}
	goto h2
iP:
	r1 = jt
	r2 = base.I64_extend_i32_u(base.B2i32(fi != 0))
	goto bw
bo:
	goto iP
bx:
	if (bl|32)&255 != 101 {
		af = aJ
		bm = bl
		goto N
	}
	mL = q + mJ
	mM = int32(*(*uint8)(unsafe.Add(a, uint32(mL+1))))
	if uint32((mM-58)&255) <= 245 {
		goto iQ
	}
iR:
	if mK == 156 {
		goto iS
	}
iT:
	fq = base.I32_wrap_i64(aJ) + q + 2
	jx = aJ + 2
iU:
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(fq))))
	if uint32((fr-58)&255) <= 245 {
		goto iV
	}
iW:
	fq = fq + 1
	jx = jx + 1
	goto iU
by:
	bk = mG
	jv = dw
	fm = 154
	fn = bj
	fk = bk
	ju = jv
	fl = fm
	mH = fn
bz:
	if fk == 0 {
		goto iX
	}
	fo = base.I32_wrap_i64(ju)
	r5 = ju
iY:
	mI = fo + 1
	jw = r5 + 1
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(fo+(q+1)))))
	if 245 < uint32((fp-58)&255) {
		fo = mI
		r5 = jw
		goto iY
	}
	if fp&255 != 95 {
		mJ = mI
		aJ = jw
		bl = fp
		mK = mH
		goto bx
	}
	bk = 0
	jv = jw
	fm = 183
	fk = bk
	ju = jv
	fl = fm
	goto bz
iZ:
	mG = 1
	goto by
hX:
	mD = cq & 255
	if mD == 95 {
		mE = 183
		*(*int32)(unsafe.Add(a, uint32(e))) = mE
		mF = mE
		goto hY
	}
	if mD != 46 {
		mJ = cp
		aJ = dw
		bl = cq
		mK = bj
		goto bx
	}
	if bj != 156 {
		goto iZ
	}
	mG = 0
	goto by
iX:
	*(*int32)(unsafe.Add(a, uint32(e))) = fl
	bk = 1
	fn = fl
	fk = bk
	mH = fn
	goto bz
iQ:
	switch mM - 43 {
	case 0, 2:
	default:
		af = aJ
		bm = bl
		goto N
	}
	xh = int32(*(*uint8)(unsafe.Add(a, uint32(mL+2))))
	if uint32((xh-58)&255) < 246 {
		af = aJ
		bm = bl
		goto N
	}
	goto iR
iS:
	*(*int32)(unsafe.Add(a, uint32(e))) = 154
	goto iT
iV:
	if fr&255 == 95 {
		*(*int32)(unsafe.Add(a, uint32(e))) = 183
		goto iW
	}
	af = jx
	bm = fr
	goto N
at:
	mO = e3 + base.I32_wrap_i64(y)
	if 0 < cr {
		e3 = mO
		cl = cr
		goto hr
	}
	goto hU
hT:
	mN = 22
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = mN
	fu = mN
	cr = cl - 1
	goto at
hS:
	fu = 22
	cr = cl + 1
	goto at
bA:
	A3 = *(*int32)(unsafe.Add(a, uint32(n)+68))
	if A3 != 0 {
		goto i0
	}
	goto gl
bB:
	pF = pE + gR
	A2 = m.G0
	L = A2 - 16
	m.G0 = L
	c2 = 0
i1:
	pG = 0
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = pG
	pH = F + pF + c2
	hU = pG
i2:
	Df = Fn20038(m, hU+pH, L+12)
	a = m.M
	hV = hU + base.I32_wrap_i64(Df)
	hW = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if hW&-2 == 184 {
		hU = hV
		goto i2
	}
	if hW == 22 {
		goto i3
	}
	pK = hV
	h0 = hW
i4:
	switch h0 - 19 {
	case 0, 4, 5, 6, 77, 95, 101, 102, 104, 105, 106, 107, 114:
		goto aw
	case 1, 2, 3, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94, 96, 97, 98, 99, 100, 103, 108, 109, 110, 111, 112, 113:
		goto i5
	default:
	}
	if h0 == 186 {
		goto aw
	}
i5:
	c2 = pK + c2
	goto i1
bC:
	bM = 125
	bN = gR
	goto bA
bD:
	if 3 <= uint32(cY-23) {
		pD = cY
		pE = pw
		goto bB
	}
	goto bC
eb:
	if base.B2i32(aA == cf)|base.B2i32(H != 0) == 0 {
		I = J
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(n)+68)) = 1
	cs = 0
i6:
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = 0
	r = J + F + cs
	f = n + 76
	dx = 0
	b2 = 1
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	xl = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+uint32(_consts[47]))))
	switch xl {
	case 0:
		goto i7
	case 1:
		goto i8
	case 2, 27:
		ah = b2
		goto B
	case 3:
		goto bE
	case 4, 5:
		goto i9
	case 6:
		goto ja
	case 7:
		goto jb
	case 8:
		goto jc
	case 9:
		goto jd
	case 10:
		goto je
	case 11:
		goto jf
	case 12:
		goto jg
	case 13:
		goto jh
	case 14:
		goto ji
	case 15:
		goto jj
	case 16:
		goto jk
	case 17:
		goto jl
	case 18:
		goto jm
	case 19:
		goto jn
	case 20:
		goto jo
	case 21:
		goto jp
	case 22:
		goto jq
	case 23:
		goto jr
	case 24:
		goto js
	case 25:
		goto jt
	case 26:
		goto ju
	default:
	case 29:
		goto jv
	case 30:
		goto jw
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
o:
	aN = 1
O:
	z = aN
f:
	x4 = *(*int32)(unsafe.Add(a, uint32(n)+76))
	if 4294967293 < uint32(x4-186) {
		cs = cs + base.I32_wrap_i64(z)
		goto i6
	}
	nm = 0
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = nm
	nn = cs + J
	fU = F + nn
	fV = nm
jx:
	s = fV + fU
	g = n + 76
	dD = 0
	b3 = 1
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	x5 = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+uint32(_consts[47]))))
	switch x5 {
	case 0:
		goto jy
	case 1:
		goto jz
	case 2, 27:
		ak = b3
		goto C
	case 3:
		goto bF
	case 4, 5:
		goto jA
	case 6:
		goto jB
	case 7:
		goto jC
	case 8:
		goto jD
	case 9:
		goto jE
	case 10:
		goto jF
	case 11:
		goto jG
	case 12:
		goto jH
	case 13:
		goto jI
	case 14:
		goto jJ
	case 15:
		goto jK
	case 16:
		goto jL
	case 17:
		goto jM
	case 18:
		goto jN
	case 19:
		goto jO
	case 20:
		goto jP
	case 21:
		goto jQ
	case 22:
		goto jR
	case 23:
		goto jS
	case 24:
		goto jT
	case 25:
		goto jU
	case 26:
		goto jV
	default:
	case 29:
		goto jW
	case 30:
		goto jX
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 186
p:
	aQ = 1
P:
	A = aQ
g:
	gl = fV + base.I32_wrap_i64(A)
	gm = *(*int32)(unsafe.Add(a, uint32(n)+76))
	if gm&-2 == 184 {
		fV = gl
		goto jx
	}
	if gm != 22 {
		cL = gl
		gQ = gm
		goto bG
	}
	gn = gl
	cD = 1
jY:
	t = gn + fU
	h = n + 76
	dJ = 0
	b4 = 1
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	yO = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+uint32(_consts[47]))))
	switch yO {
	case 0:
		goto jZ
	case 1:
		goto j0
	case 2, 27:
		an = b4
		goto D
	case 3:
		goto bH
	case 4, 5:
		goto j1
	case 6:
		goto j2
	case 7:
		goto j3
	case 8:
		goto j4
	case 9:
		goto j5
	case 10:
		goto j6
	case 11:
		goto j7
	case 12:
		goto j8
	case 13:
		goto j9
	case 14:
		goto ka
	case 15:
		goto kb
	case 16:
		goto kc
	case 17:
		goto kd
	case 18:
		goto ke
	case 19:
		goto kf
	case 20:
		goto kg
	case 21:
		goto kh
	case 22:
		goto ki
	case 23:
		goto kj
	case 24:
		goto kk
	case 25:
		goto kl
	case 26:
		goto km
	default:
	case 29:
		goto kn
	case 30:
		goto ko
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 186
q:
	aT = 1
Q:
	B = aT
h:
	gO = gn + base.I32_wrap_i64(B)
	cJ = *(*int32)(unsafe.Add(a, uint32(n)+76))
	switch cJ - 22 {
	case 0:
		goto kp
	case 1:
		goto kq
	default:
	}
	if cJ != 186 {
		gP = cJ
		cK = cD
		goto ax
	}
	cL = gO
	gQ = cJ
bG:
	if H != 0 {
		goto kr
	}
ks:
	or = 0
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = or
	gR = cL + nn
	os = F + gR
	gS = or
kt:
	u = os + gS
	i = n + 76
	dP = 0
	b5 = 1
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	zz = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+uint32(_consts[47]))))
	switch zz {
	case 0:
		goto ku
	case 1:
		goto kv
	case 2, 27:
		aq = b5
		goto E
	case 3:
		goto bI
	case 4, 5:
		goto kw
	case 6:
		goto kx
	case 7:
		goto ky
	case 8:
		goto kz
	case 9:
		goto kA
	case 10:
		goto kB
	case 11:
		goto kC
	case 12:
		goto kD
	case 13:
		goto kE
	case 14:
		goto kF
	case 15:
		goto kG
	case 16:
		goto kH
	case 17:
		goto kI
	case 18:
		goto kJ
	case 19:
		goto kK
	case 20:
		goto kL
	case 21:
		goto kM
	case 22:
		goto kN
	case 23:
		goto kO
	case 24:
		goto kP
	case 25:
		goto kQ
	case 26:
		goto kR
	default:
	case 29:
		goto kS
	case 30:
		goto kT
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 186
r:
	aW = 1
R:
	C = aW
i:
	hi = gS + base.I32_wrap_i64(C)
	hj = *(*int32)(unsafe.Add(a, uint32(n)+76))
	if hj&-2 == 184 {
		gS = hi
		goto kt
	}
	if hj == 22 {
		goto kU
	}
	cY = hj
	pw = hi
kV:
	px = cY - 96
	if 25 < uint32(px) {
		goto bD
	}
	if int32(1)<<(uint(px)%32)&50593793 == 0 {
		goto bD
	}
	goto bC
S:
	x1 = int32(*(*uint8)(unsafe.Add(a, uint32(br&255)+uint32(_consts[48]))))
	if x1&70 == 0 {
		aN = ai
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	fT = base.I32_wrap_i64(ai) + r + 1
	sw = ai
kW:
	sx = sw + 1
	x2 = int32(*(*uint8)(unsafe.Add(a, uint32(fT))))
	x3 = int32(*(*uint8)(unsafe.Add(a, uint32(x2)+uint32(_consts[48]))))
	if x3&70 != 0 {
		fT = fT + 1
		sw = sx
		goto kW
	}
	aN = sx
	goto O
ay:
	cw = 0
	dC = dx
	cx = mY
	bo = mX
kX:
	if uint32((cx-58)&255) <= 245 {
		goto kY
	}
	ne = bo
kZ:
	xZ = int32(*(*uint8)(unsafe.Add(a, uint32(cw+(r+1)))))
	cw = cw + 1
	dC = dC + 1
	cx = xZ
	bo = ne
	goto kX
B:
	fK = r + base.I32_wrap_i64(ah)
	st = ah - 1
k0:
	su = st + 1
	xX = int32(*(*uint8)(unsafe.Add(a, uint32(fK))))
	xY = int32(*(*uint8)(unsafe.Add(a, uint32(xX)+uint32(_consts[48]))))
	if xY&70 != 0 {
		fK = fK + 1
		st = su
		goto k0
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 60
	z = su
	goto f
bJ:
	*(*int32)(unsafe.Add(a, uint32(f))) = 110
	goto o
jv:
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	z = 0
	goto f
jw:
	xV = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if xV != 187 {
		ah = b2
		goto B
	}
	xW = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	if xW != 191 {
		ah = b2
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 184
	z = 3
	goto f
i7:
	xT = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if xT != 39 {
		ah = b2
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 155
	na = r + 1
	sp = 1
k1:
	dB = sp + 1
	fH = na + 1
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(fH))))
	xU = int32(*(*uint8)(unsafe.Add(a, uint32(nb)+uint32(_consts[48]))))
	if xU&8 != 0 {
		na = fH
		sp = dB
		goto k1
	}
	if nb == 39 {
		goto k2
	}
k3:
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	fI = fH
	jH = dB
k4:
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(fI))))
	if fJ == 0 {
		goto bK
	}
	if fJ == 39 {
		goto bK
	}
	fI = fI + 1
	jH = jH + 1
	goto k4
i8:
	xI = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	xJ = int32(*(*uint8)(unsafe.Add(a, uint32(xI)+uint32(_consts[47]))))
	if 2 < uint32(xJ) {
		ah = b2
		goto B
	}
	fD = r + 2
	sm = 1
k5:
	Q = sm + 1
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(fD))))
	xK = int32(*(*uint8)(unsafe.Add(a, uint32(m4)+uint32(_consts[47]))))
	if uint32(xK) < 3 {
		fD = fD + 1
		sm = Q
		goto k5
	}
	xL = int32(*(*uint8)(unsafe.Add(a, uint32(m4)+uint32(_consts[48]))))
	if xL&70 != 0 {
		goto k6
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 60
	xM = int32(*(*uint8)(unsafe.Add(a, uint32(r+base.I32_wrap_i64(Q)-1))))
	CT = int64(*(*uint8)(unsafe.Add(a, uint32(xM)+uint32(_consts[49]))))
	m5 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	CU = int64(*(*uint8)(unsafe.Add(a, uint32(m5)+uint32(_consts[49]))))
	CV = base.I64_rem_s(Q^(CT*3^CU<<2), int64(127))
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(CV))+uint32(_consts[50]))))
	if m6 != 0 {
		goto k7
	}
bL:
	z = Q
	goto f
i9:
	*(*int32)(unsafe.Add(a, uint32(f))) = 157
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if m0 == 0 {
		goto k8
	}
	m1 = m0
	ag = 1
	aL = dx
k9:
	fB = m1 & 255
	xF = int32(*(*uint8)(unsafe.Add(a, uint32(fB)+uint32(_consts[48]))))
	if xF&70 != 0 {
		goto la
	}
	if fB != 40 {
		goto bM
	}
	if aL <= 0 {
		goto bM
	}
	fC = r + base.I32_wrap_i64(ag) + 1
	jD = ag + 1
lb:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(fC))))
	if cu == 0 {
		goto lc
	}
	si = jD + 1
	if cu != 41 {
		goto ld
	}
le:
	if cu == 41 {
		aN = si
		goto O
	}
lc:
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	z = jD
	goto f
ja:
	*(*int32)(unsafe.Add(a, uint32(f))) = 157
	fA = r + 1
	sg = dx
lf:
	sh = sg + 1
	xE = int32(*(*uint8)(unsafe.Add(a, uint32(fA))))
	if 246 <= uint32((xE-58)&255) {
		fA = fA + 1
		sg = sh
		goto lf
	}
	aN = sh
	goto O
lg:
	fz = r + 1
	jC = 1
lh:
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(fz))))
	if mZ == 0 {
		goto li
	}
	sf = jC + 1
	if mZ != 93 {
		fz = fz + 1
		jC = sf
		goto lh
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 60
	z = sf
	goto f
bE:
	mX = 156
	*(*int32)(unsafe.Add(a, uint32(f))) = mX
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if mY != 48 {
		goto ay
	}
	xA = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if xA|32 != 120 {
		goto ay
	}
	xB = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	xC = int32(*(*uint8)(unsafe.Add(a, uint32(xB)+uint32(_consts[48]))))
	if xC&8 == 0 {
		goto ay
	}
	fx = r + 3
	jB = 3
lj:
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(fx))))
	xD = int32(*(*uint8)(unsafe.Add(a, uint32(fy)+uint32(_consts[48]))))
	if xD&8 == 0 {
		goto lk
	}
ll:
	fx = fx + 1
	jB = jB + 1
	goto lj
ju:
	xz = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if 245 < uint32((xz-58)&255) {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 142
	goto o
lm:
	if bn == 39 {
		goto ln
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 60
	z = dz
	goto f
bN:
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	z = se
	goto f
lo:
	jz = 1
	mV = mQ
lp:
	if bn == mV&255 {
		goto lq
	}
	sd = jz
lr:
	jA = sd + 1
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(r+base.I32_wrap_i64(jA)))))
	if mW != 0 {
		jz = jA
		mV = mW
		goto lp
	}
	se = jA
	goto bN
jt:
	*(*int32)(unsafe.Add(a, uint32(f))) = 115
	goto o
js:
	*(*int32)(unsafe.Add(a, uint32(f))) = 103
	goto o
jr:
	*(*int32)(unsafe.Add(a, uint32(f))) = 25
	goto o
je:
	xx = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if xx != 124 {
		goto ls
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 112
	z = 2
	goto f
jj:
	xw = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if xw != 61 {
		goto lt
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 53
	z = 2
	goto f
jh:
	xv = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	switch xv - 61 {
	case 0:
		goto lu
	case 1:
		goto lv
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 55
	goto o
jg:
	xu = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	switch xu - 60 {
	case 0:
		goto lw
	case 1:
		goto lx
	case 2:
		goto ly
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 57
	goto o
ji:
	*(*int32)(unsafe.Add(a, uint32(f))) = 54
	xt = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if xt == 61 {
		goto lz
	}
	sc = 1
lA:
	z = sc
	goto f
jq:
	*(*int32)(unsafe.Add(a, uint32(f))) = 111
	goto o
jk:
	xr = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if xr != 42 {
		goto bJ
	}
	mS = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	if mS == 0 {
		goto bJ
	}
	ct = r + 3
	dy = 3
	mT = mS
lB:
	if mT&255 == 42 {
		goto lC
	}
lD:
	mU = int32(*(*uint8)(unsafe.Add(a, uint32(ct))))
	if mU == 0 {
		sb = dy
		goto bO
	}
	ct = ct + 1
	dy = dy + 1
	mT = mU
	goto lB
jp:
	*(*int32)(unsafe.Add(a, uint32(f))) = 109
	goto o
jo:
	*(*int32)(unsafe.Add(a, uint32(f))) = 107
	goto o
jn:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto o
jm:
	*(*int32)(unsafe.Add(a, uint32(f))) = 23
	goto o
jl:
	*(*int32)(unsafe.Add(a, uint32(f))) = 22
	goto o
jf:
	xo = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	switch xo - 45 {
	case 0:
		goto lE
	default:
	case 17:
		goto lF
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 108
	goto o
jb:
	fv = r + 1
	r8 = dx
lG:
	r9 = r8 + 1
	xm = int32(*(*uint8)(unsafe.Add(a, uint32(fv))))
	mR = 1
	xn = int32(*(*uint8)(unsafe.Add(a, uint32(xm)+uint32(_consts[48]))))
	if xn&mR != 0 {
		fv = fv + mR
		r8 = r9
		goto lG
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 184
	z = r9
	goto f
jc:
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if mQ != 0 {
		goto lo
	}
	se = 1
	goto bN
jd:
	if bn != 93 {
		goto lg
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 60
	z = 1
	goto f
lF:
	*(*int32)(unsafe.Add(a, uint32(f))) = 113
	xq = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	if xq == 62 {
		goto lH
	}
	sa = 2
lI:
	z = sa
	goto f
lE:
	fw = r + 2
	jy = 2
lJ:
	xp = int32(*(*uint8)(unsafe.Add(a, uint32(fw))))
	switch xp {
	case 0, 10:
		goto lK
	default:
	}
	fw = fw + 1
	jy = jy + 1
	goto lJ
lK:
	*(*int32)(unsafe.Add(a, uint32(f))) = 185
	z = jy
	goto f
lH:
	sa = 3
	goto lI
bO:
	*(*int32)(unsafe.Add(a, uint32(f))) = 185
	z = sb
	goto f
lL:
	sb = dy + 1
	goto bO
lC:
	xs = int32(*(*uint8)(unsafe.Add(a, uint32(ct))))
	if xs == 47 {
		goto lL
	}
	goto lD
lz:
	sc = 2
	goto lA
lw:
	*(*int32)(unsafe.Add(a, uint32(f))) = 105
	z = 2
	goto f
ly:
	*(*int32)(unsafe.Add(a, uint32(f))) = 53
	z = 2
	goto f
lx:
	*(*int32)(unsafe.Add(a, uint32(f))) = 56
	z = 2
	goto f
lv:
	*(*int32)(unsafe.Add(a, uint32(f))) = 106
	z = 2
	goto f
lu:
	*(*int32)(unsafe.Add(a, uint32(f))) = 58
	z = 2
	goto f
lt:
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	goto o
ls:
	*(*int32)(unsafe.Add(a, uint32(f))) = 104
	goto o
lq:
	dz = jz + 1
	xy = int32(*(*uint8)(unsafe.Add(a, uint32(r+base.I32_wrap_i64(dz)))))
	if xy != bn {
		goto lm
	}
	sd = dz
	goto lr
ln:
	*(*int32)(unsafe.Add(a, uint32(f))) = 118
	z = dz
	goto f
lk:
	if fy != 95 {
		ai = jB
		br = fy
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 183
	goto ll
li:
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	z = jC
	goto f
bP:
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	z = sl
	goto f
k8:
	sl = 1
	goto bP
lM:
	if jG != 0 {
		aN = dA
		goto O
	}
	sl = dA
	goto bP
az:
	goto lM
bQ:
	jF = sk + 1
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(r+base.I32_wrap_i64(jF)))))
	if m3 != 0 {
		m1 = m3
		ag = jF
		aL = jE
		goto k9
	}
	dA = jF
	jG = jE
	goto az
la:
	sk = ag
	jE = aL + 1
	goto bQ
bM:
	if fB != 58 {
		dA = ag
		jG = aL
		goto az
	}
	sj = ag + 1
	xH = int32(*(*uint8)(unsafe.Add(a, uint32(r+base.I32_wrap_i64(sj)))))
	if xH != 58 {
		dA = ag
		jG = aL
		goto az
	}
	sk = sj
	jE = aL
	goto bQ
ld:
	m2 = 1
	xG = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+uint32(_consts[48]))))
	if xG&m2 == 0 {
		fC = fC + m2
		jD = si
		goto lb
	}
	goto le
k6:
	ah = Q + 1
	goto B
bR:
	xS = int32(*(*uint8)(unsafe.Add(a, uint32(cv)+uint32(_consts[51]))))
	*(*int32)(unsafe.Add(a, uint32(f))) = xS
	goto bL
k7:
	m7 = m6
lN:
	cv = m7 & 255
	CW = int64(*(*uint8)(unsafe.Add(a, uint32(cv)+uint32(_consts[52]))))
	if Q != CW {
		goto ae
	}
	fE = int32(*(*uint16)(unsafe.Add(a, uint32(cv<<1)+uint32(_consts[53]))))
	xN = int32(*(*uint8)(unsafe.Add(a, uint32(fE)+uint32(_consts[54]))))
	if m5&223 != xN {
		goto ae
	}
	xO = int32(*(*uint8)(unsafe.Add(a, uint32(fE)+uint32(_consts[55]))))
	xP = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if xO != xP&223 {
		goto ae
	}
	if Q < 3 {
		goto bR
	}
	sn = Q - 2
	fF = r + 2
	fG = fE + 23762786
lO:
	xQ = int32(*(*uint8)(unsafe.Add(a, uint32(fG))))
	xR = int32(*(*uint8)(unsafe.Add(a, uint32(fF))))
	if xQ != xR&223 {
		goto ae
	}
	m8 = 1
	so = sn - 1
	if so != 0 {
		sn = so
		fF = fF + m8
		fG = fG + m8
		goto lO
	}
	goto bR
ae:
	m9 = int32(*(*uint8)(unsafe.Add(a, uint32(cv)+uint32(_consts[56]))))
	if m9 != 0 {
		m7 = m9
		goto lN
	}
	goto bL
bS:
	z = ss + sr
	goto f
k2:
	sq = 1
	if dB&sq == 0 {
		sr = dB
		ss = sq
		goto bS
	}
	goto k3
lP:
	sr = jH
	ss = base.I64_extend_i32_u(base.B2i32(fJ != 0))
	goto bS
bK:
	goto lP
bT:
	if (bq|32)&255 != 101 {
		ai = aM
		br = bq
		goto S
	}
	nk = r + ni
	nl = int32(*(*uint8)(unsafe.Add(a, uint32(nk+1))))
	if uint32((nl-58)&255) <= 245 {
		goto lQ
	}
lR:
	if nj == 156 {
		goto lS
	}
lT:
	fR = base.I32_wrap_i64(aM) + r + 2
	jL = aM + 2
lU:
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(fR))))
	if uint32((fS-58)&255) <= 245 {
		goto lV
	}
lW:
	fR = fR + 1
	jL = jL + 1
	goto lU
bU:
	bp = nf
	jJ = dC
	fN = 154
	fO = bo
	fL = bp
	jI = jJ
	fM = fN
	ng = fO
bV:
	if fL == 0 {
		goto lX
	}
	fP = base.I32_wrap_i64(jI)
	sv = jI
lY:
	nh = fP + 1
	jK = sv + 1
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(fP+(r+1)))))
	if 245 < uint32((fQ-58)&255) {
		fP = nh
		sv = jK
		goto lY
	}
	if fQ&255 != 95 {
		ni = nh
		aM = jK
		bq = fQ
		nj = ng
		goto bT
	}
	bp = 0
	jJ = jK
	fN = 183
	fL = bp
	jI = jJ
	fM = fN
	goto bV
lZ:
	nf = 1
	goto bU
kY:
	nc = cx & 255
	if nc == 95 {
		nd = 183
		*(*int32)(unsafe.Add(a, uint32(f))) = nd
		ne = nd
		goto kZ
	}
	if nc != 46 {
		ni = cw
		aM = dC
		bq = cx
		nj = bo
		goto bT
	}
	if bo != 156 {
		goto lZ
	}
	nf = 0
	goto bU
lX:
	*(*int32)(unsafe.Add(a, uint32(f))) = fM
	bp = 1
	fO = fM
	fL = bp
	ng = fO
	goto bV
lQ:
	switch nl - 43 {
	case 0, 2:
	default:
		ai = aM
		br = bq
		goto S
	}
	x0 = int32(*(*uint8)(unsafe.Add(a, uint32(nk+2))))
	if uint32((x0-58)&255) < 246 {
		ai = aM
		br = bq
		goto S
	}
	goto lR
lS:
	*(*int32)(unsafe.Add(a, uint32(f))) = 154
	goto lT
lV:
	if fS&255 == 95 {
		*(*int32)(unsafe.Add(a, uint32(f))) = 183
		goto lW
	}
	ai = jL
	br = fS
	goto S
T:
	yL = int32(*(*uint8)(unsafe.Add(a, uint32(bw&255)+uint32(_consts[48]))))
	if yL&70 == 0 {
		aQ = al
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 186
	gk = base.I32_wrap_i64(al) + s + 1
	sW = al
l0:
	sX = sW + 1
	yM = int32(*(*uint8)(unsafe.Add(a, uint32(gk))))
	yN = int32(*(*uint8)(unsafe.Add(a, uint32(yM)+uint32(_consts[48]))))
	if yN&70 != 0 {
		gk = gk + 1
		sW = sX
		goto l0
	}
	aQ = sX
	goto P
aA:
	cB = 0
	dI = dD
	cC = nw
	bt = nv
l1:
	if uint32((cC-58)&255) <= 245 {
		goto l2
	}
	nM = bt
l3:
	yJ = int32(*(*uint8)(unsafe.Add(a, uint32(cB+(s+1)))))
	cB = cB + 1
	dI = dI + 1
	cC = yJ
	bt = nM
	goto l1
C:
	gb = s + base.I32_wrap_i64(ak)
	sT = ak - 1
l4:
	sU = sT + 1
	yH = int32(*(*uint8)(unsafe.Add(a, uint32(gb))))
	yI = int32(*(*uint8)(unsafe.Add(a, uint32(yH)+uint32(_consts[48]))))
	if yI&70 != 0 {
		gb = gb + 1
		sT = sU
		goto l4
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 60
	A = sU
	goto g
bW:
	*(*int32)(unsafe.Add(a, uint32(g))) = 110
	goto p
jW:
	*(*int32)(unsafe.Add(a, uint32(g))) = 186
	A = 0
	goto g
jX:
	yF = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if yF != 187 {
		ak = b3
		goto C
	}
	yG = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	if yG != 191 {
		ak = b3
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 184
	A = 3
	goto g
jy:
	yD = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if yD != 39 {
		ak = b3
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 155
	nI = s + 1
	sP = 1
l5:
	dH = sP + 1
	f8 = nI + 1
	nJ = int32(*(*uint8)(unsafe.Add(a, uint32(f8))))
	yE = int32(*(*uint8)(unsafe.Add(a, uint32(nJ)+uint32(_consts[48]))))
	if yE&8 != 0 {
		nI = f8
		sP = dH
		goto l5
	}
	if nJ == 39 {
		goto l6
	}
l7:
	*(*int32)(unsafe.Add(a, uint32(g))) = 186
	f9 = f8
	jV = dH
l8:
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(f9))))
	if ga == 0 {
		goto bX
	}
	if ga == 39 {
		goto bX
	}
	f9 = f9 + 1
	jV = jV + 1
	goto l8
jz:
	ys = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	yt = int32(*(*uint8)(unsafe.Add(a, uint32(ys)+uint32(_consts[47]))))
	if 2 < uint32(yt) {
		ak = b3
		goto C
	}
	f4 = s + 2
	sM = 1
l9:
	R = sM + 1
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(f4))))
	yu = int32(*(*uint8)(unsafe.Add(a, uint32(nC)+uint32(_consts[47]))))
	if uint32(yu) < 3 {
		f4 = f4 + 1
		sM = R
		goto l9
	}
	yv = int32(*(*uint8)(unsafe.Add(a, uint32(nC)+uint32(_consts[48]))))
	if yv&70 != 0 {
		goto ma
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 60
	yw = int32(*(*uint8)(unsafe.Add(a, uint32(s+base.I32_wrap_i64(R)-1))))
	CX = int64(*(*uint8)(unsafe.Add(a, uint32(yw)+uint32(_consts[49]))))
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	CY = int64(*(*uint8)(unsafe.Add(a, uint32(nD)+uint32(_consts[49]))))
	CZ = base.I64_rem_s(R^(CX*3^CY<<2), int64(127))
	nE = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(CZ))+uint32(_consts[50]))))
	if nE != 0 {
		goto mb
	}
bY:
	A = R
	goto g
jA:
	*(*int32)(unsafe.Add(a, uint32(g))) = 157
	ny = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if ny == 0 {
		goto mc
	}
	nz = ny
	aj = 1
	aO = dD
md:
	f2 = nz & 255
	yp = int32(*(*uint8)(unsafe.Add(a, uint32(f2)+uint32(_consts[48]))))
	if yp&70 != 0 {
		goto me
	}
	if f2 != 40 {
		goto bZ
	}
	if aO <= 0 {
		goto bZ
	}
	f3 = s + base.I32_wrap_i64(aj) + 1
	jR = aj + 1
mf:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(f3))))
	if cz == 0 {
		goto mg
	}
	sI = jR + 1
	if cz != 41 {
		goto mh
	}
mi:
	if cz == 41 {
		aQ = sI
		goto P
	}
mg:
	*(*int32)(unsafe.Add(a, uint32(g))) = 186
	A = jR
	goto g
jB:
	*(*int32)(unsafe.Add(a, uint32(g))) = 157
	f1 = s + 1
	sG = dD
mj:
	sH = sG + 1
	yo = int32(*(*uint8)(unsafe.Add(a, uint32(f1))))
	if 246 <= uint32((yo-58)&255) {
		f1 = f1 + 1
		sG = sH
		goto mj
	}
	aQ = sH
	goto P
mk:
	f0 = s + 1
	jQ = 1
ml:
	nx = int32(*(*uint8)(unsafe.Add(a, uint32(f0))))
	if nx == 0 {
		goto mm
	}
	sF = jQ + 1
	if nx != 93 {
		f0 = f0 + 1
		jQ = sF
		goto ml
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 60
	A = sF
	goto g
bF:
	nv = 156
	*(*int32)(unsafe.Add(a, uint32(g))) = nv
	nw = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if nw != 48 {
		goto aA
	}
	yk = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if yk|32 != 120 {
		goto aA
	}
	yl = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	ym = int32(*(*uint8)(unsafe.Add(a, uint32(yl)+uint32(_consts[48]))))
	if ym&8 == 0 {
		goto aA
	}
	fY = s + 3
	jP = 3
mn:
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(fY))))
	yn = int32(*(*uint8)(unsafe.Add(a, uint32(fZ)+uint32(_consts[48]))))
	if yn&8 == 0 {
		goto mo
	}
mp:
	fY = fY + 1
	jP = jP + 1
	goto mn
jV:
	yj = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if 245 < uint32((yj-58)&255) {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 142
	goto p
mq:
	if bs == 39 {
		goto mr
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 60
	A = dF
	goto g
b0:
	*(*int32)(unsafe.Add(a, uint32(g))) = 186
	A = sE
	goto g
ms:
	jN = 1
	nt = no
mt:
	if bs == nt&255 {
		goto mu
	}
	sD = jN
mv:
	jO = sD + 1
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(s+base.I32_wrap_i64(jO)))))
	if nu != 0 {
		jN = jO
		nt = nu
		goto mt
	}
	sE = jO
	goto b0
jU:
	*(*int32)(unsafe.Add(a, uint32(g))) = 115
	goto p
jT:
	*(*int32)(unsafe.Add(a, uint32(g))) = 103
	goto p
jS:
	*(*int32)(unsafe.Add(a, uint32(g))) = 25
	goto p
jF:
	yh = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if yh != 124 {
		goto mw
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 112
	A = 2
	goto g
jK:
	yg = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if yg != 61 {
		goto mx
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 53
	A = 2
	goto g
jI:
	yf = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	switch yf - 61 {
	case 0:
		goto my
	case 1:
		goto mz
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 55
	goto p
jH:
	ye = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	switch ye - 60 {
	case 0:
		goto mA
	case 1:
		goto mB
	case 2:
		goto mC
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 57
	goto p
jJ:
	*(*int32)(unsafe.Add(a, uint32(g))) = 54
	yd = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if yd == 61 {
		goto mD
	}
	sC = 1
mE:
	A = sC
	goto g
jR:
	*(*int32)(unsafe.Add(a, uint32(g))) = 111
	goto p
jL:
	yb = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if yb != 42 {
		goto bW
	}
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	if nq == 0 {
		goto bW
	}
	cy = s + 3
	dE = 3
	nr = nq
mF:
	if nr&255 == 42 {
		goto mG
	}
mH:
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(cy))))
	if ns == 0 {
		sB = dE
		goto b1
	}
	cy = cy + 1
	dE = dE + 1
	nr = ns
	goto mF
jQ:
	*(*int32)(unsafe.Add(a, uint32(g))) = 109
	goto p
jP:
	*(*int32)(unsafe.Add(a, uint32(g))) = 107
	goto p
jO:
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	goto p
jN:
	*(*int32)(unsafe.Add(a, uint32(g))) = 23
	goto p
jM:
	*(*int32)(unsafe.Add(a, uint32(g))) = 22
	goto p
jG:
	x8 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	switch x8 - 45 {
	case 0:
		goto mI
	default:
	case 17:
		goto mJ
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 108
	goto p
jC:
	fW = s + 1
	sy = dD
mK:
	sz = sy + 1
	x6 = int32(*(*uint8)(unsafe.Add(a, uint32(fW))))
	np = 1
	x7 = int32(*(*uint8)(unsafe.Add(a, uint32(x6)+uint32(_consts[48]))))
	if x7&np != 0 {
		fW = fW + np
		sy = sz
		goto mK
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 184
	A = sz
	goto g
jD:
	no = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if no != 0 {
		goto ms
	}
	sE = 1
	goto b0
jE:
	if bs != 93 {
		goto mk
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 60
	A = 1
	goto g
mJ:
	*(*int32)(unsafe.Add(a, uint32(g))) = 113
	ya = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	if ya == 62 {
		goto mL
	}
	sA = 2
mM:
	A = sA
	goto g
mI:
	fX = s + 2
	jM = 2
mN:
	x9 = int32(*(*uint8)(unsafe.Add(a, uint32(fX))))
	switch x9 {
	case 0, 10:
		goto mO
	default:
	}
	fX = fX + 1
	jM = jM + 1
	goto mN
mO:
	*(*int32)(unsafe.Add(a, uint32(g))) = 185
	A = jM
	goto g
mL:
	sA = 3
	goto mM
b1:
	*(*int32)(unsafe.Add(a, uint32(g))) = 185
	A = sB
	goto g
mP:
	sB = dE + 1
	goto b1
mG:
	yc = int32(*(*uint8)(unsafe.Add(a, uint32(cy))))
	if yc == 47 {
		goto mP
	}
	goto mH
mD:
	sC = 2
	goto mE
mA:
	*(*int32)(unsafe.Add(a, uint32(g))) = 105
	A = 2
	goto g
mC:
	*(*int32)(unsafe.Add(a, uint32(g))) = 53
	A = 2
	goto g
mB:
	*(*int32)(unsafe.Add(a, uint32(g))) = 56
	A = 2
	goto g
mz:
	*(*int32)(unsafe.Add(a, uint32(g))) = 106
	A = 2
	goto g
my:
	*(*int32)(unsafe.Add(a, uint32(g))) = 58
	A = 2
	goto g
mx:
	*(*int32)(unsafe.Add(a, uint32(g))) = 186
	goto p
mw:
	*(*int32)(unsafe.Add(a, uint32(g))) = 104
	goto p
mu:
	dF = jN + 1
	yi = int32(*(*uint8)(unsafe.Add(a, uint32(s+base.I32_wrap_i64(dF)))))
	if yi != bs {
		goto mq
	}
	sD = dF
	goto mv
mr:
	*(*int32)(unsafe.Add(a, uint32(g))) = 118
	A = dF
	goto g
mo:
	if fZ != 95 {
		al = jP
		bw = fZ
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 183
	goto mp
mm:
	*(*int32)(unsafe.Add(a, uint32(g))) = 186
	A = jQ
	goto g
b2:
	*(*int32)(unsafe.Add(a, uint32(g))) = 186
	A = sL
	goto g
mc:
	sL = 1
	goto b2
mQ:
	if jU != 0 {
		aQ = dG
		goto P
	}
	sL = dG
	goto b2
aB:
	goto mQ
b3:
	jT = sK + 1
	nB = int32(*(*uint8)(unsafe.Add(a, uint32(s+base.I32_wrap_i64(jT)))))
	if nB != 0 {
		nz = nB
		aj = jT
		aO = jS
		goto md
	}
	dG = jT
	jU = jS
	goto aB
me:
	sK = aj
	jS = aO + 1
	goto b3
bZ:
	if f2 != 58 {
		dG = aj
		jU = aO
		goto aB
	}
	sJ = aj + 1
	yr = int32(*(*uint8)(unsafe.Add(a, uint32(s+base.I32_wrap_i64(sJ)))))
	if yr != 58 {
		dG = aj
		jU = aO
		goto aB
	}
	sK = sJ
	jS = aO
	goto b3
mh:
	nA = 1
	yq = int32(*(*uint8)(unsafe.Add(a, uint32(cz)+uint32(_consts[48]))))
	if yq&nA == 0 {
		f3 = f3 + nA
		jR = sI
		goto mf
	}
	goto mi
ma:
	ak = R + 1
	goto C
b4:
	yC = int32(*(*uint8)(unsafe.Add(a, uint32(cA)+uint32(_consts[51]))))
	*(*int32)(unsafe.Add(a, uint32(g))) = yC
	goto bY
mb:
	nF = nE
mR:
	cA = nF & 255
	C0 = int64(*(*uint8)(unsafe.Add(a, uint32(cA)+uint32(_consts[52]))))
	if R != C0 {
		goto af
	}
	f5 = int32(*(*uint16)(unsafe.Add(a, uint32(cA<<1)+uint32(_consts[53]))))
	yx = int32(*(*uint8)(unsafe.Add(a, uint32(f5)+uint32(_consts[54]))))
	if nD&223 != yx {
		goto af
	}
	yy = int32(*(*uint8)(unsafe.Add(a, uint32(f5)+uint32(_consts[55]))))
	yz = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if yy != yz&223 {
		goto af
	}
	if R < 3 {
		goto b4
	}
	sN = R - 2
	f6 = s + 2
	f7 = f5 + 23762786
mS:
	yA = int32(*(*uint8)(unsafe.Add(a, uint32(f7))))
	yB = int32(*(*uint8)(unsafe.Add(a, uint32(f6))))
	if yA != yB&223 {
		goto af
	}
	nG = 1
	sO = sN - 1
	if sO != 0 {
		sN = sO
		f6 = f6 + nG
		f7 = f7 + nG
		goto mS
	}
	goto b4
af:
	nH = int32(*(*uint8)(unsafe.Add(a, uint32(cA)+uint32(_consts[56]))))
	if nH != 0 {
		nF = nH
		goto mR
	}
	goto bY
b5:
	A = sS + sR
	goto g
l6:
	sQ = 1
	if dH&sQ == 0 {
		sR = dH
		sS = sQ
		goto b5
	}
	goto l7
mT:
	sR = jV
	sS = base.I64_extend_i32_u(base.B2i32(ga != 0))
	goto b5
bX:
	goto mT
b6:
	if (bv|32)&255 != 101 {
		al = aP
		bw = bv
		goto T
	}
	nS = s + nQ
	nT = int32(*(*uint8)(unsafe.Add(a, uint32(nS+1))))
	if uint32((nT-58)&255) <= 245 {
		goto mU
	}
mV:
	if nR == 156 {
		goto mW
	}
mX:
	gi = base.I32_wrap_i64(aP) + s + 2
	jZ = aP + 2
mY:
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(gi))))
	if uint32((gj-58)&255) <= 245 {
		goto mZ
	}
m0:
	gi = gi + 1
	jZ = jZ + 1
	goto mY
b7:
	bu = nN
	jX = dI
	ge = 154
	gf = bt
	gc = bu
	jW = jX
	gd = ge
	nO = gf
b8:
	if gc == 0 {
		goto m1
	}
	gg = base.I32_wrap_i64(jW)
	sV = jW
m2:
	nP = gg + 1
	jY = sV + 1
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(gg+(s+1)))))
	if 245 < uint32((gh-58)&255) {
		gg = nP
		sV = jY
		goto m2
	}
	if gh&255 != 95 {
		nQ = nP
		aP = jY
		bv = gh
		nR = nO
		goto b6
	}
	bu = 0
	jX = jY
	ge = 183
	gc = bu
	jW = jX
	gd = ge
	goto b8
m3:
	nN = 1
	goto b7
l2:
	nK = cC & 255
	if nK == 95 {
		nL = 183
		*(*int32)(unsafe.Add(a, uint32(g))) = nL
		nM = nL
		goto l3
	}
	if nK != 46 {
		nQ = cB
		aP = dI
		bv = cC
		nR = bt
		goto b6
	}
	if bt != 156 {
		goto m3
	}
	nN = 0
	goto b7
m1:
	*(*int32)(unsafe.Add(a, uint32(g))) = gd
	bu = 1
	gf = gd
	gc = bu
	nO = gf
	goto b8
mU:
	switch nT - 43 {
	case 0, 2:
	default:
		al = aP
		bw = bv
		goto T
	}
	yK = int32(*(*uint8)(unsafe.Add(a, uint32(nS+2))))
	if uint32((yK-58)&255) < 246 {
		al = aP
		bw = bv
		goto T
	}
	goto mV
mW:
	*(*int32)(unsafe.Add(a, uint32(g))) = 154
	goto mX
mZ:
	if gj&255 == 95 {
		*(*int32)(unsafe.Add(a, uint32(g))) = 183
		goto m0
	}
	al = jZ
	bw = gj
	goto T
m4:
	cL = gO
	gQ = gP
	goto bG
U:
	zu = int32(*(*uint8)(unsafe.Add(a, uint32(bB&255)+uint32(_consts[48]))))
	if zu&70 == 0 {
		aT = ao
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 186
	gN = base.I32_wrap_i64(ao) + t + 1
	tm = ao
m5:
	tn = tm + 1
	zv = int32(*(*uint8)(unsafe.Add(a, uint32(gN))))
	zw = int32(*(*uint8)(unsafe.Add(a, uint32(zv)+uint32(_consts[48]))))
	if zw&70 != 0 {
		gN = gN + 1
		tm = tn
		goto m5
	}
	aT = tn
	goto Q
aC:
	cH = 0
	dO = dJ
	cI = n2
	by = n1
m6:
	if uint32((cI-58)&255) <= 245 {
		goto m7
	}
	oi = by
m8:
	zs = int32(*(*uint8)(unsafe.Add(a, uint32(cH+(t+1)))))
	cH = cH + 1
	dO = dO + 1
	cI = zs
	by = oi
	goto m6
D:
	gE = t + base.I32_wrap_i64(an)
	tj = an - 1
m9:
	tk = tj + 1
	zq = int32(*(*uint8)(unsafe.Add(a, uint32(gE))))
	zr = int32(*(*uint8)(unsafe.Add(a, uint32(zq)+uint32(_consts[48]))))
	if zr&70 != 0 {
		gE = gE + 1
		tj = tk
		goto m9
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 60
	B = tk
	goto h
b9:
	*(*int32)(unsafe.Add(a, uint32(h))) = 110
	goto q
kn:
	*(*int32)(unsafe.Add(a, uint32(h))) = 186
	B = 0
	goto h
ko:
	zo = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if zo != 187 {
		an = b4
		goto D
	}
	zp = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	if zp != 191 {
		an = b4
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 184
	B = 3
	goto h
jZ:
	zm = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if zm != 39 {
		an = b4
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 155
	oe = t + 1
	tf = 1
na:
	dN = tf + 1
	gB = oe + 1
	of = int32(*(*uint8)(unsafe.Add(a, uint32(gB))))
	zn = int32(*(*uint8)(unsafe.Add(a, uint32(of)+uint32(_consts[48]))))
	if zn&8 != 0 {
		oe = gB
		tf = dN
		goto na
	}
	if of == 39 {
		goto nb
	}
nc:
	*(*int32)(unsafe.Add(a, uint32(h))) = 186
	gC = gB
	j9 = dN
nd:
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(gC))))
	if gD == 0 {
		goto ca
	}
	if gD == 39 {
		goto ca
	}
	gC = gC + 1
	j9 = j9 + 1
	goto nd
j0:
	zb = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	zc = int32(*(*uint8)(unsafe.Add(a, uint32(zb)+uint32(_consts[47]))))
	if 2 < uint32(zc) {
		an = b4
		goto D
	}
	gx = t + 2
	tc = 1
ne:
	S = tc + 1
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(gx))))
	zd = int32(*(*uint8)(unsafe.Add(a, uint32(n8)+uint32(_consts[47]))))
	if uint32(zd) < 3 {
		gx = gx + 1
		tc = S
		goto ne
	}
	ze = int32(*(*uint8)(unsafe.Add(a, uint32(n8)+uint32(_consts[48]))))
	if ze&70 != 0 {
		goto nf
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 60
	zf = int32(*(*uint8)(unsafe.Add(a, uint32(t+base.I32_wrap_i64(S)-1))))
	C1 = int64(*(*uint8)(unsafe.Add(a, uint32(zf)+uint32(_consts[49]))))
	n9 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	C2 = int64(*(*uint8)(unsafe.Add(a, uint32(n9)+uint32(_consts[49]))))
	C3 = base.I64_rem_s(S^(C1*3^C2<<2), int64(127))
	oa = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(C3))+uint32(_consts[50]))))
	if oa != 0 {
		goto ng
	}
cb:
	B = S
	goto h
j1:
	*(*int32)(unsafe.Add(a, uint32(h))) = 157
	n4 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if n4 == 0 {
		goto nh
	}
	n5 = n4
	am = 1
	aR = dJ
ni:
	gv = n5 & 255
	y8 = int32(*(*uint8)(unsafe.Add(a, uint32(gv)+uint32(_consts[48]))))
	if y8&70 != 0 {
		goto nj
	}
	if gv != 40 {
		goto cc
	}
	if aR <= 0 {
		goto cc
	}
	gw = t + base.I32_wrap_i64(am) + 1
	j5 = am + 1
nk:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(gw))))
	if cF == 0 {
		goto nl
	}
	s8 = j5 + 1
	if cF != 41 {
		goto nm
	}
nn:
	if cF == 41 {
		aT = s8
		goto Q
	}
nl:
	*(*int32)(unsafe.Add(a, uint32(h))) = 186
	B = j5
	goto h
j2:
	*(*int32)(unsafe.Add(a, uint32(h))) = 157
	gu = t + 1
	s6 = dJ
no:
	s7 = s6 + 1
	y7 = int32(*(*uint8)(unsafe.Add(a, uint32(gu))))
	if 246 <= uint32((y7-58)&255) {
		gu = gu + 1
		s6 = s7
		goto no
	}
	aT = s7
	goto Q
np:
	gt = t + 1
	j4 = 1
nq:
	n3 = int32(*(*uint8)(unsafe.Add(a, uint32(gt))))
	if n3 == 0 {
		goto nr
	}
	s5 = j4 + 1
	if n3 != 93 {
		gt = gt + 1
		j4 = s5
		goto nq
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 60
	B = s5
	goto h
bH:
	n1 = 156
	*(*int32)(unsafe.Add(a, uint32(h))) = n1
	n2 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if n2 != 48 {
		goto aC
	}
	y3 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if y3|32 != 120 {
		goto aC
	}
	y4 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	y5 = int32(*(*uint8)(unsafe.Add(a, uint32(y4)+uint32(_consts[48]))))
	if y5&8 == 0 {
		goto aC
	}
	gr = t + 3
	j3 = 3
ns:
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(gr))))
	y6 = int32(*(*uint8)(unsafe.Add(a, uint32(gs)+uint32(_consts[48]))))
	if y6&8 == 0 {
		goto nt
	}
nu:
	gr = gr + 1
	j3 = j3 + 1
	goto ns
km:
	y2 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if 245 < uint32((y2-58)&255) {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 142
	goto q
nv:
	if bx == 39 {
		goto nw
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 60
	B = dL
	goto h
cd:
	*(*int32)(unsafe.Add(a, uint32(h))) = 186
	B = s4
	goto h
nx:
	j1 = 1
	nZ = nU
ny:
	if bx == nZ&255 {
		goto nz
	}
	s3 = j1
nA:
	j2 = s3 + 1
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(t+base.I32_wrap_i64(j2)))))
	if n0 != 0 {
		j1 = j2
		nZ = n0
		goto ny
	}
	s4 = j2
	goto cd
kl:
	*(*int32)(unsafe.Add(a, uint32(h))) = 115
	goto q
kk:
	*(*int32)(unsafe.Add(a, uint32(h))) = 103
	goto q
kj:
	*(*int32)(unsafe.Add(a, uint32(h))) = 25
	goto q
j6:
	y0 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if y0 != 124 {
		goto nB
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 112
	B = 2
	goto h
kb:
	yZ = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if yZ != 61 {
		goto nC
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 53
	B = 2
	goto h
j9:
	yY = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	switch yY - 61 {
	case 0:
		goto nD
	case 1:
		goto nE
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 55
	goto q
j8:
	yX = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	switch yX - 60 {
	case 0:
		goto nF
	case 1:
		goto nG
	case 2:
		goto nH
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 57
	goto q
ka:
	*(*int32)(unsafe.Add(a, uint32(h))) = 54
	yW = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if yW == 61 {
		goto nI
	}
	s2 = 1
nJ:
	B = s2
	goto h
ki:
	*(*int32)(unsafe.Add(a, uint32(h))) = 111
	goto q
kc:
	yU = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if yU != 42 {
		goto b9
	}
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	if nW == 0 {
		goto b9
	}
	cE = t + 3
	dK = 3
	nX = nW
nK:
	if nX&255 == 42 {
		goto nL
	}
nM:
	nY = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	if nY == 0 {
		s1 = dK
		goto ce
	}
	cE = cE + 1
	dK = dK + 1
	nX = nY
	goto nK
kh:
	*(*int32)(unsafe.Add(a, uint32(h))) = 109
	goto q
kg:
	*(*int32)(unsafe.Add(a, uint32(h))) = 107
	goto q
kf:
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	goto q
ke:
	*(*int32)(unsafe.Add(a, uint32(h))) = 23
	goto q
kd:
	*(*int32)(unsafe.Add(a, uint32(h))) = 22
	goto q
j7:
	yR = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	switch yR - 45 {
	case 0:
		goto nN
	default:
	case 17:
		goto nO
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 108
	goto q
j3:
	gp = t + 1
	sY = dJ
nP:
	sZ = sY + 1
	yP = int32(*(*uint8)(unsafe.Add(a, uint32(gp))))
	nV = 1
	yQ = int32(*(*uint8)(unsafe.Add(a, uint32(yP)+uint32(_consts[48]))))
	if yQ&nV != 0 {
		gp = gp + nV
		sY = sZ
		goto nP
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 184
	B = sZ
	goto h
j4:
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if nU != 0 {
		goto nx
	}
	s4 = 1
	goto cd
j5:
	if bx != 93 {
		goto np
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 60
	B = 1
	goto h
nO:
	*(*int32)(unsafe.Add(a, uint32(h))) = 113
	yT = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	if yT == 62 {
		goto nQ
	}
	s0 = 2
nR:
	B = s0
	goto h
nN:
	gq = t + 2
	j0 = 2
nS:
	yS = int32(*(*uint8)(unsafe.Add(a, uint32(gq))))
	switch yS {
	case 0, 10:
		goto nT
	default:
	}
	gq = gq + 1
	j0 = j0 + 1
	goto nS
nT:
	*(*int32)(unsafe.Add(a, uint32(h))) = 185
	B = j0
	goto h
nQ:
	s0 = 3
	goto nR
ce:
	*(*int32)(unsafe.Add(a, uint32(h))) = 185
	B = s1
	goto h
nU:
	s1 = dK + 1
	goto ce
nL:
	yV = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	if yV == 47 {
		goto nU
	}
	goto nM
nI:
	s2 = 2
	goto nJ
nF:
	*(*int32)(unsafe.Add(a, uint32(h))) = 105
	B = 2
	goto h
nH:
	*(*int32)(unsafe.Add(a, uint32(h))) = 53
	B = 2
	goto h
nG:
	*(*int32)(unsafe.Add(a, uint32(h))) = 56
	B = 2
	goto h
nE:
	*(*int32)(unsafe.Add(a, uint32(h))) = 106
	B = 2
	goto h
nD:
	*(*int32)(unsafe.Add(a, uint32(h))) = 58
	B = 2
	goto h
nC:
	*(*int32)(unsafe.Add(a, uint32(h))) = 186
	goto q
nB:
	*(*int32)(unsafe.Add(a, uint32(h))) = 104
	goto q
nz:
	dL = j1 + 1
	y1 = int32(*(*uint8)(unsafe.Add(a, uint32(t+base.I32_wrap_i64(dL)))))
	if y1 != bx {
		goto nv
	}
	s3 = dL
	goto nA
nw:
	*(*int32)(unsafe.Add(a, uint32(h))) = 118
	B = dL
	goto h
nt:
	if gs != 95 {
		ao = j3
		bB = gs
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 183
	goto nu
nr:
	*(*int32)(unsafe.Add(a, uint32(h))) = 186
	B = j4
	goto h
cf:
	*(*int32)(unsafe.Add(a, uint32(h))) = 186
	B = tb
	goto h
nh:
	tb = 1
	goto cf
nV:
	if j8 != 0 {
		aT = dM
		goto Q
	}
	tb = dM
	goto cf
aD:
	goto nV
cg:
	j7 = ta + 1
	n7 = int32(*(*uint8)(unsafe.Add(a, uint32(t+base.I32_wrap_i64(j7)))))
	if n7 != 0 {
		n5 = n7
		am = j7
		aR = j6
		goto ni
	}
	dM = j7
	j8 = j6
	goto aD
nj:
	ta = am
	j6 = aR + 1
	goto cg
cc:
	if gv != 58 {
		dM = am
		j8 = aR
		goto aD
	}
	s9 = am + 1
	za = int32(*(*uint8)(unsafe.Add(a, uint32(t+base.I32_wrap_i64(s9)))))
	if za != 58 {
		dM = am
		j8 = aR
		goto aD
	}
	ta = s9
	j6 = aR
	goto cg
nm:
	n6 = 1
	y9 = int32(*(*uint8)(unsafe.Add(a, uint32(cF)+uint32(_consts[48]))))
	if y9&n6 == 0 {
		gw = gw + n6
		j5 = s8
		goto nk
	}
	goto nn
nf:
	an = S + 1
	goto D
ch:
	zl = int32(*(*uint8)(unsafe.Add(a, uint32(cG)+uint32(_consts[51]))))
	*(*int32)(unsafe.Add(a, uint32(h))) = zl
	goto cb
ng:
	ob = oa
nW:
	cG = ob & 255
	C4 = int64(*(*uint8)(unsafe.Add(a, uint32(cG)+uint32(_consts[52]))))
	if S != C4 {
		goto ag
	}
	gy = int32(*(*uint16)(unsafe.Add(a, uint32(cG<<1)+uint32(_consts[53]))))
	zg = int32(*(*uint8)(unsafe.Add(a, uint32(gy)+uint32(_consts[54]))))
	if n9&223 != zg {
		goto ag
	}
	zh = int32(*(*uint8)(unsafe.Add(a, uint32(gy)+uint32(_consts[55]))))
	zi = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if zh != zi&223 {
		goto ag
	}
	if S < 3 {
		goto ch
	}
	td = S - 2
	gz = t + 2
	gA = gy + 23762786
nX:
	zj = int32(*(*uint8)(unsafe.Add(a, uint32(gA))))
	zk = int32(*(*uint8)(unsafe.Add(a, uint32(gz))))
	if zj != zk&223 {
		goto ag
	}
	oc = 1
	te = td - 1
	if te != 0 {
		td = te
		gz = gz + oc
		gA = gA + oc
		goto nX
	}
	goto ch
ag:
	od = int32(*(*uint8)(unsafe.Add(a, uint32(cG)+uint32(_consts[56]))))
	if od != 0 {
		ob = od
		goto nW
	}
	goto cb
ci:
	B = ti + th
	goto h
nb:
	tg = 1
	if dN&tg == 0 {
		th = dN
		ti = tg
		goto ci
	}
	goto nc
nY:
	th = j9
	ti = base.I64_extend_i32_u(base.B2i32(gD != 0))
	goto ci
ca:
	goto nY
cj:
	if (bA|32)&255 != 101 {
		ao = aS
		bB = bA
		goto U
	}
	oo = t + om
	op = int32(*(*uint8)(unsafe.Add(a, uint32(oo+1))))
	if uint32((op-58)&255) <= 245 {
		goto nZ
	}
n0:
	if on == 156 {
		goto n1
	}
n2:
	gL = base.I32_wrap_i64(aS) + t + 2
	kd = aS + 2
n3:
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(gL))))
	if uint32((gM-58)&255) <= 245 {
		goto n4
	}
n5:
	gL = gL + 1
	kd = kd + 1
	goto n3
ck:
	bz = oj
	kb = dO
	gH = 154
	gI = by
	gF = bz
	ka = kb
	gG = gH
	ok = gI
cl:
	if gF == 0 {
		goto n6
	}
	gJ = base.I32_wrap_i64(ka)
	tl = ka
n7:
	ol = gJ + 1
	kc = tl + 1
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(gJ+(t+1)))))
	if 245 < uint32((gK-58)&255) {
		gJ = ol
		tl = kc
		goto n7
	}
	if gK&255 != 95 {
		om = ol
		aS = kc
		bA = gK
		on = ok
		goto cj
	}
	bz = 0
	kb = kc
	gH = 183
	gF = bz
	ka = kb
	gG = gH
	goto cl
n8:
	oj = 1
	goto ck
m7:
	og = cI & 255
	if og == 95 {
		oh = 183
		*(*int32)(unsafe.Add(a, uint32(h))) = oh
		oi = oh
		goto m8
	}
	if og != 46 {
		om = cH
		aS = dO
		bA = cI
		on = by
		goto cj
	}
	if by != 156 {
		goto n8
	}
	oj = 0
	goto ck
n6:
	*(*int32)(unsafe.Add(a, uint32(h))) = gG
	bz = 1
	gI = gG
	gF = bz
	ok = gI
	goto cl
nZ:
	switch op - 43 {
	case 0, 2:
	default:
		ao = aS
		bB = bA
		goto U
	}
	zt = int32(*(*uint8)(unsafe.Add(a, uint32(oo+2))))
	if uint32((zt-58)&255) < 246 {
		ao = aS
		bB = bA
		goto U
	}
	goto n0
n1:
	*(*int32)(unsafe.Add(a, uint32(h))) = 154
	goto n2
n4:
	if gM&255 == 95 {
		*(*int32)(unsafe.Add(a, uint32(h))) = 183
		goto n5
	}
	ao = kd
	bB = gM
	goto U
ax:
	if 0 < cK {
		gn = gO
		cD = cK
		goto jY
	}
	goto m4
kq:
	oq = 22
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = oq
	gP = oq
	cK = cD - 1
	goto ax
kp:
	gP = 22
	cK = cD + 1
	goto ax
kr:
	zx = Fn20869(m, l0, gQ, fU, cL, H, n+68)
	a = m.M
	zy = m.ExcPending
	if zy != 0 {
		goto u
	}
	if zx != 0 {
		goto t
	}
	goto ks
V:
	Af = int32(*(*uint8)(unsafe.Add(a, uint32(bG&255)+uint32(_consts[48]))))
	if Af&70 == 0 {
		aW = ar
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 186
	hh = base.I32_wrap_i64(ar) + u + 1
	tM = ar
n9:
	tN = tM + 1
	Ag = int32(*(*uint8)(unsafe.Add(a, uint32(hh))))
	Ah = int32(*(*uint8)(unsafe.Add(a, uint32(Ag)+uint32(_consts[48]))))
	if Ah&70 != 0 {
		hh = hh + 1
		tM = tN
		goto n9
	}
	aW = tN
	goto R
aE:
	cP = 0
	dU = dP
	cQ = oB
	bD = oA
oa:
	if uint32((cQ-58)&255) <= 245 {
		goto ob
	}
	oR = bD
oc:
	Ad = int32(*(*uint8)(unsafe.Add(a, uint32(cP+(u+1)))))
	cP = cP + 1
	dU = dU + 1
	cQ = Ad
	bD = oR
	goto oa
E:
	g8 = u + base.I32_wrap_i64(aq)
	tJ = aq - 1
od:
	tK = tJ + 1
	Ab = int32(*(*uint8)(unsafe.Add(a, uint32(g8))))
	Ac = int32(*(*uint8)(unsafe.Add(a, uint32(Ab)+uint32(_consts[48]))))
	if Ac&70 != 0 {
		g8 = g8 + 1
		tJ = tK
		goto od
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 60
	C = tK
	goto i
cm:
	*(*int32)(unsafe.Add(a, uint32(i))) = 110
	goto r
kS:
	*(*int32)(unsafe.Add(a, uint32(i))) = 186
	C = 0
	goto i
kT:
	z9 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if z9 != 187 {
		aq = b5
		goto E
	}
	Aa = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	if Aa != 191 {
		aq = b5
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 184
	C = 3
	goto i
ku:
	z7 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if z7 != 39 {
		aq = b5
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 155
	oN = u + 1
	tF = 1
oe:
	dT = tF + 1
	g5 = oN + 1
	oO = int32(*(*uint8)(unsafe.Add(a, uint32(g5))))
	z8 = int32(*(*uint8)(unsafe.Add(a, uint32(oO)+uint32(_consts[48]))))
	if z8&8 != 0 {
		oN = g5
		tF = dT
		goto oe
	}
	if oO == 39 {
		goto of
	}
og:
	*(*int32)(unsafe.Add(a, uint32(i))) = 186
	g6 = g5
	kn = dT
oh:
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(g6))))
	if g7 == 0 {
		goto cn
	}
	if g7 == 39 {
		goto cn
	}
	g6 = g6 + 1
	kn = kn + 1
	goto oh
kv:
	zW = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	zX = int32(*(*uint8)(unsafe.Add(a, uint32(zW)+uint32(_consts[47]))))
	if 2 < uint32(zX) {
		aq = b5
		goto E
	}
	g1 = u + 2
	tC = 1
oi:
	T = tC + 1
	oH = int32(*(*uint8)(unsafe.Add(a, uint32(g1))))
	zY = int32(*(*uint8)(unsafe.Add(a, uint32(oH)+uint32(_consts[47]))))
	if uint32(zY) < 3 {
		g1 = g1 + 1
		tC = T
		goto oi
	}
	zZ = int32(*(*uint8)(unsafe.Add(a, uint32(oH)+uint32(_consts[48]))))
	if zZ&70 != 0 {
		goto oj
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 60
	z0 = int32(*(*uint8)(unsafe.Add(a, uint32(u+base.I32_wrap_i64(T)-1))))
	C5 = int64(*(*uint8)(unsafe.Add(a, uint32(z0)+uint32(_consts[49]))))
	oI = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	C6 = int64(*(*uint8)(unsafe.Add(a, uint32(oI)+uint32(_consts[49]))))
	C7 = base.I64_rem_s(T^(C5*3^C6<<2), int64(127))
	oJ = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(C7))+uint32(_consts[50]))))
	if oJ != 0 {
		goto ok
	}
co:
	C = T
	goto i
kw:
	*(*int32)(unsafe.Add(a, uint32(i))) = 157
	oD = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if oD == 0 {
		goto ol
	}
	oE = oD
	ap = 1
	aU = dP
om:
	gZ = oE & 255
	zT = int32(*(*uint8)(unsafe.Add(a, uint32(gZ)+uint32(_consts[48]))))
	if zT&70 != 0 {
		goto on
	}
	if gZ != 40 {
		goto cp
	}
	if aU <= 0 {
		goto cp
	}
	g0 = u + base.I32_wrap_i64(ap) + 1
	kj = ap + 1
oo:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(g0))))
	if cN == 0 {
		goto op
	}
	ty = kj + 1
	if cN != 41 {
		goto oq
	}
or:
	if cN == 41 {
		aW = ty
		goto R
	}
op:
	*(*int32)(unsafe.Add(a, uint32(i))) = 186
	C = kj
	goto i
kx:
	*(*int32)(unsafe.Add(a, uint32(i))) = 157
	gY = u + 1
	tw = dP
os:
	tx = tw + 1
	zS = int32(*(*uint8)(unsafe.Add(a, uint32(gY))))
	if 246 <= uint32((zS-58)&255) {
		gY = gY + 1
		tw = tx
		goto os
	}
	aW = tx
	goto R
ot:
	gX = u + 1
	ki = 1
ou:
	oC = int32(*(*uint8)(unsafe.Add(a, uint32(gX))))
	if oC == 0 {
		goto ov
	}
	tv = ki + 1
	if oC != 93 {
		gX = gX + 1
		ki = tv
		goto ou
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 60
	C = tv
	goto i
bI:
	oA = 156
	*(*int32)(unsafe.Add(a, uint32(i))) = oA
	oB = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if oB != 48 {
		goto aE
	}
	zO = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if zO|32 != 120 {
		goto aE
	}
	zP = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	zQ = int32(*(*uint8)(unsafe.Add(a, uint32(zP)+uint32(_consts[48]))))
	if zQ&8 == 0 {
		goto aE
	}
	gV = u + 3
	kh = 3
ow:
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(gV))))
	zR = int32(*(*uint8)(unsafe.Add(a, uint32(gW)+uint32(_consts[48]))))
	if zR&8 == 0 {
		goto ox
	}
oy:
	gV = gV + 1
	kh = kh + 1
	goto ow
kR:
	zN = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if 245 < uint32((zN-58)&255) {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 142
	goto r
oz:
	if bC == 39 {
		goto oA
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 60
	C = dR
	goto i
cq:
	*(*int32)(unsafe.Add(a, uint32(i))) = 186
	C = tu
	goto i
oB:
	kf = 1
	oy = ot
oC:
	if bC == oy&255 {
		goto oD
	}
	tt = kf
oE:
	kg = tt + 1
	oz = int32(*(*uint8)(unsafe.Add(a, uint32(u+base.I32_wrap_i64(kg)))))
	if oz != 0 {
		kf = kg
		oy = oz
		goto oC
	}
	tu = kg
	goto cq
kQ:
	*(*int32)(unsafe.Add(a, uint32(i))) = 115
	goto r
kP:
	*(*int32)(unsafe.Add(a, uint32(i))) = 103
	goto r
kO:
	*(*int32)(unsafe.Add(a, uint32(i))) = 25
	goto r
kB:
	zL = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if zL != 124 {
		goto oF
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 112
	C = 2
	goto i
kG:
	zK = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if zK != 61 {
		goto oG
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 53
	C = 2
	goto i
kE:
	zJ = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	switch zJ - 61 {
	case 0:
		goto oH
	case 1:
		goto oI
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 55
	goto r
kD:
	zI = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	switch zI - 60 {
	case 0:
		goto oJ
	case 1:
		goto oK
	case 2:
		goto oL
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 57
	goto r
kF:
	*(*int32)(unsafe.Add(a, uint32(i))) = 54
	zH = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if zH == 61 {
		goto oM
	}
	ts = 1
oN:
	C = ts
	goto i
kN:
	*(*int32)(unsafe.Add(a, uint32(i))) = 111
	goto r
kH:
	zF = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if zF != 42 {
		goto cm
	}
	ov = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	if ov == 0 {
		goto cm
	}
	cM = u + 3
	dQ = 3
	ow = ov
oO:
	if ow&255 == 42 {
		goto oP
	}
oQ:
	ox = int32(*(*uint8)(unsafe.Add(a, uint32(cM))))
	if ox == 0 {
		tr = dQ
		goto cr
	}
	cM = cM + 1
	dQ = dQ + 1
	ow = ox
	goto oO
kM:
	*(*int32)(unsafe.Add(a, uint32(i))) = 109
	goto r
kL:
	*(*int32)(unsafe.Add(a, uint32(i))) = 107
	goto r
kK:
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	goto r
kJ:
	*(*int32)(unsafe.Add(a, uint32(i))) = 23
	goto r
kI:
	*(*int32)(unsafe.Add(a, uint32(i))) = 22
	goto r
kC:
	zC = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	switch zC - 45 {
	case 0:
		goto oR
	default:
	case 17:
		goto oS
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 108
	goto r
ky:
	gT = u + 1
	to = dP
oT:
	tp = to + 1
	zA = int32(*(*uint8)(unsafe.Add(a, uint32(gT))))
	ou = 1
	zB = int32(*(*uint8)(unsafe.Add(a, uint32(zA)+uint32(_consts[48]))))
	if zB&ou != 0 {
		gT = gT + ou
		to = tp
		goto oT
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 184
	C = tp
	goto i
kz:
	ot = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if ot != 0 {
		goto oB
	}
	tu = 1
	goto cq
kA:
	if bC != 93 {
		goto ot
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 60
	C = 1
	goto i
oS:
	*(*int32)(unsafe.Add(a, uint32(i))) = 113
	zE = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	if zE == 62 {
		goto oU
	}
	tq = 2
oV:
	C = tq
	goto i
oR:
	gU = u + 2
	ke = 2
oW:
	zD = int32(*(*uint8)(unsafe.Add(a, uint32(gU))))
	switch zD {
	case 0, 10:
		goto oX
	default:
	}
	gU = gU + 1
	ke = ke + 1
	goto oW
oX:
	*(*int32)(unsafe.Add(a, uint32(i))) = 185
	C = ke
	goto i
oU:
	tq = 3
	goto oV
cr:
	*(*int32)(unsafe.Add(a, uint32(i))) = 185
	C = tr
	goto i
oY:
	tr = dQ + 1
	goto cr
oP:
	zG = int32(*(*uint8)(unsafe.Add(a, uint32(cM))))
	if zG == 47 {
		goto oY
	}
	goto oQ
oM:
	ts = 2
	goto oN
oJ:
	*(*int32)(unsafe.Add(a, uint32(i))) = 105
	C = 2
	goto i
oL:
	*(*int32)(unsafe.Add(a, uint32(i))) = 53
	C = 2
	goto i
oK:
	*(*int32)(unsafe.Add(a, uint32(i))) = 56
	C = 2
	goto i
oI:
	*(*int32)(unsafe.Add(a, uint32(i))) = 106
	C = 2
	goto i
oH:
	*(*int32)(unsafe.Add(a, uint32(i))) = 58
	C = 2
	goto i
oG:
	*(*int32)(unsafe.Add(a, uint32(i))) = 186
	goto r
oF:
	*(*int32)(unsafe.Add(a, uint32(i))) = 104
	goto r
oD:
	dR = kf + 1
	zM = int32(*(*uint8)(unsafe.Add(a, uint32(u+base.I32_wrap_i64(dR)))))
	if zM != bC {
		goto oz
	}
	tt = dR
	goto oE
oA:
	*(*int32)(unsafe.Add(a, uint32(i))) = 118
	C = dR
	goto i
ox:
	if gW != 95 {
		ar = kh
		bG = gW
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 183
	goto oy
ov:
	*(*int32)(unsafe.Add(a, uint32(i))) = 186
	C = ki
	goto i
cs:
	*(*int32)(unsafe.Add(a, uint32(i))) = 186
	C = tB
	goto i
ol:
	tB = 1
	goto cs
oZ:
	if km != 0 {
		aW = dS
		goto R
	}
	tB = dS
	goto cs
aF:
	goto oZ
ct:
	kl = tA + 1
	oG = int32(*(*uint8)(unsafe.Add(a, uint32(u+base.I32_wrap_i64(kl)))))
	if oG != 0 {
		oE = oG
		ap = kl
		aU = kk
		goto om
	}
	dS = kl
	km = kk
	goto aF
on:
	tA = ap
	kk = aU + 1
	goto ct
cp:
	if gZ != 58 {
		dS = ap
		km = aU
		goto aF
	}
	tz = ap + 1
	zV = int32(*(*uint8)(unsafe.Add(a, uint32(u+base.I32_wrap_i64(tz)))))
	if zV != 58 {
		dS = ap
		km = aU
		goto aF
	}
	tA = tz
	kk = aU
	goto ct
oq:
	oF = 1
	zU = int32(*(*uint8)(unsafe.Add(a, uint32(cN)+uint32(_consts[48]))))
	if zU&oF == 0 {
		g0 = g0 + oF
		kj = ty
		goto oo
	}
	goto or
oj:
	aq = T + 1
	goto E
cu:
	z6 = int32(*(*uint8)(unsafe.Add(a, uint32(cO)+uint32(_consts[51]))))
	*(*int32)(unsafe.Add(a, uint32(i))) = z6
	goto co
ok:
	oK = oJ
o0:
	cO = oK & 255
	C8 = int64(*(*uint8)(unsafe.Add(a, uint32(cO)+uint32(_consts[52]))))
	if T != C8 {
		goto ah
	}
	g2 = int32(*(*uint16)(unsafe.Add(a, uint32(cO<<1)+uint32(_consts[53]))))
	z1 = int32(*(*uint8)(unsafe.Add(a, uint32(g2)+uint32(_consts[54]))))
	if oI&223 != z1 {
		goto ah
	}
	z2 = int32(*(*uint8)(unsafe.Add(a, uint32(g2)+uint32(_consts[55]))))
	z3 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if z2 != z3&223 {
		goto ah
	}
	if T < 3 {
		goto cu
	}
	tD = T - 2
	g3 = u + 2
	g4 = g2 + 23762786
o1:
	z4 = int32(*(*uint8)(unsafe.Add(a, uint32(g4))))
	z5 = int32(*(*uint8)(unsafe.Add(a, uint32(g3))))
	if z4 != z5&223 {
		goto ah
	}
	oL = 1
	tE = tD - 1
	if tE != 0 {
		tD = tE
		g3 = g3 + oL
		g4 = g4 + oL
		goto o1
	}
	goto cu
ah:
	oM = int32(*(*uint8)(unsafe.Add(a, uint32(cO)+uint32(_consts[56]))))
	if oM != 0 {
		oK = oM
		goto o0
	}
	goto co
cv:
	C = tI + tH
	goto i
of:
	tG = 1
	if dT&tG == 0 {
		tH = dT
		tI = tG
		goto cv
	}
	goto og
o2:
	tH = kn
	tI = base.I64_extend_i32_u(base.B2i32(g7 != 0))
	goto cv
cn:
	goto o2
cw:
	if (bF|32)&255 != 101 {
		ar = aV
		bG = bF
		goto V
	}
	oX = u + oV
	oY = int32(*(*uint8)(unsafe.Add(a, uint32(oX+1))))
	if uint32((oY-58)&255) <= 245 {
		goto o3
	}
o4:
	if oW == 156 {
		goto o5
	}
o6:
	hf = base.I32_wrap_i64(aV) + u + 2
	kr = aV + 2
o7:
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(hf))))
	if uint32((hg-58)&255) <= 245 {
		goto o8
	}
o9:
	hf = hf + 1
	kr = kr + 1
	goto o7
cx:
	bE = oS
	kp = dU
	hb = 154
	hc = bD
	g9 = bE
	ko = kp
	ha = hb
	oT = hc
cy:
	if g9 == 0 {
		goto pa
	}
	hd = base.I32_wrap_i64(ko)
	tL = ko
pb:
	oU = hd + 1
	kq = tL + 1
	he = int32(*(*uint8)(unsafe.Add(a, uint32(hd+(u+1)))))
	if 245 < uint32((he-58)&255) {
		hd = oU
		tL = kq
		goto pb
	}
	if he&255 != 95 {
		oV = oU
		aV = kq
		bF = he
		oW = oT
		goto cw
	}
	bE = 0
	kp = kq
	hb = 183
	g9 = bE
	ko = kp
	ha = hb
	goto cy
pc:
	oS = 1
	goto cx
ob:
	oP = cQ & 255
	if oP == 95 {
		oQ = 183
		*(*int32)(unsafe.Add(a, uint32(i))) = oQ
		oR = oQ
		goto oc
	}
	if oP != 46 {
		oV = cP
		aV = dU
		bF = cQ
		oW = bD
		goto cw
	}
	if bD != 156 {
		goto pc
	}
	oS = 0
	goto cx
pa:
	*(*int32)(unsafe.Add(a, uint32(i))) = ha
	bE = 1
	hc = ha
	g9 = bE
	oT = hc
	goto cy
o3:
	switch oY - 43 {
	case 0, 2:
	default:
		ar = aV
		bG = bF
		goto V
	}
	Ae = int32(*(*uint8)(unsafe.Add(a, uint32(oX+2))))
	if uint32((Ae-58)&255) < 246 {
		ar = aV
		bG = bF
		goto V
	}
	goto o4
o5:
	*(*int32)(unsafe.Add(a, uint32(i))) = 154
	goto o6
o8:
	if hg&255 == 95 {
		*(*int32)(unsafe.Add(a, uint32(i))) = 183
		goto o9
	}
	ar = kr
	bG = hg
	goto V
kU:
	hk = hi
	cR = 1
pd:
	v = os + hk
	j = n + 76
	dV = 0
	b6 = 1
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	Ai = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+uint32(_consts[47]))))
	switch Ai {
	case 0:
		goto pe
	case 1:
		goto pf
	case 2, 27:
		at = b6
		goto F
	case 3:
		goto cz
	case 4, 5:
		goto pg
	case 6:
		goto ph
	case 7:
		goto pi
	case 8:
		goto pj
	case 9:
		goto pk
	case 10:
		goto pl
	case 11:
		goto pm
	case 12:
		goto pn
	case 13:
		goto po
	case 14:
		goto pp
	case 15:
		goto pq
	case 16:
		goto pr
	case 17:
		goto ps
	case 18:
		goto pt
	case 19:
		goto pu
	case 20:
		goto pv
	case 21:
		goto pw
	case 22:
		goto px
	case 23:
		goto py
	case 24:
		goto pz
	case 25:
		goto pA
	case 26:
		goto pB
	default:
	case 29:
		goto pC
	case 30:
		goto pD
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 186
s:
	aZ = 1
W:
	D = aZ
j:
	hK = hk + base.I32_wrap_i64(D)
	hL = *(*int32)(unsafe.Add(a, uint32(n)+76))
	switch hL - 22 {
	case 0:
		goto pE
	case 1:
		goto pF
	default:
	}
	if hL != 186 {
		hM = hL
		cX = cR
		goto aG
	}
	pD = 186
	pE = hK
	goto bB
pG:
	cY = hM
	pw = hK
	goto kV
X:
	AY = int32(*(*uint8)(unsafe.Add(a, uint32(bL&255)+uint32(_consts[48]))))
	if AY&70 == 0 {
		aZ = au
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 186
	hJ = base.I32_wrap_i64(au) + v + 1
	uc = au
pH:
	ud = uc + 1
	AZ = int32(*(*uint8)(unsafe.Add(a, uint32(hJ))))
	A0 = int32(*(*uint8)(unsafe.Add(a, uint32(AZ)+uint32(_consts[48]))))
	if A0&70 != 0 {
		hJ = hJ + 1
		uc = ud
		goto pH
	}
	aZ = ud
	goto W
aH:
	cV = 0
	d0 = dV
	cW = o7
	bI = o6
pI:
	if uint32((cW-58)&255) <= 245 {
		goto pJ
	}
	pn = bI
pK:
	AW = int32(*(*uint8)(unsafe.Add(a, uint32(cV+(v+1)))))
	cV = cV + 1
	d0 = d0 + 1
	cW = AW
	bI = pn
	goto pI
F:
	hA = v + base.I32_wrap_i64(at)
	t9 = at - 1
pL:
	ua = t9 + 1
	AU = int32(*(*uint8)(unsafe.Add(a, uint32(hA))))
	AV = int32(*(*uint8)(unsafe.Add(a, uint32(AU)+uint32(_consts[48]))))
	if AV&70 != 0 {
		hA = hA + 1
		t9 = ua
		goto pL
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 60
	D = ua
	goto j
cA:
	*(*int32)(unsafe.Add(a, uint32(j))) = 110
	goto s
pC:
	*(*int32)(unsafe.Add(a, uint32(j))) = 186
	D = 0
	goto j
pD:
	AS = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if AS != 187 {
		at = b6
		goto F
	}
	AT = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	if AT != 191 {
		at = b6
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 184
	D = 3
	goto j
pe:
	AQ = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if AQ != 39 {
		at = b6
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 155
	pj = v + 1
	t5 = 1
pM:
	dZ = t5 + 1
	hx = pj + 1
	pk = int32(*(*uint8)(unsafe.Add(a, uint32(hx))))
	AR = int32(*(*uint8)(unsafe.Add(a, uint32(pk)+uint32(_consts[48]))))
	if AR&8 != 0 {
		pj = hx
		t5 = dZ
		goto pM
	}
	if pk == 39 {
		goto pN
	}
pO:
	*(*int32)(unsafe.Add(a, uint32(j))) = 186
	hy = hx
	kB = dZ
pP:
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(hy))))
	if hz == 0 {
		goto cB
	}
	if hz == 39 {
		goto cB
	}
	hy = hy + 1
	kB = kB + 1
	goto pP
pf:
	AF = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	AG = int32(*(*uint8)(unsafe.Add(a, uint32(AF)+uint32(_consts[47]))))
	if 2 < uint32(AG) {
		at = b6
		goto F
	}
	ht = v + 2
	t2 = 1
pQ:
	U = t2 + 1
	pd = int32(*(*uint8)(unsafe.Add(a, uint32(ht))))
	AH = int32(*(*uint8)(unsafe.Add(a, uint32(pd)+uint32(_consts[47]))))
	if uint32(AH) < 3 {
		ht = ht + 1
		t2 = U
		goto pQ
	}
	AI = int32(*(*uint8)(unsafe.Add(a, uint32(pd)+uint32(_consts[48]))))
	if AI&70 != 0 {
		goto pR
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 60
	AJ = int32(*(*uint8)(unsafe.Add(a, uint32(v+base.I32_wrap_i64(U)-1))))
	C9 = int64(*(*uint8)(unsafe.Add(a, uint32(AJ)+uint32(_consts[49]))))
	pe = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	Da = int64(*(*uint8)(unsafe.Add(a, uint32(pe)+uint32(_consts[49]))))
	Db = base.I64_rem_s(U^(C9*3^Da<<2), int64(127))
	pf = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(Db))+uint32(_consts[50]))))
	if pf != 0 {
		goto pS
	}
cC:
	D = U
	goto j
pg:
	*(*int32)(unsafe.Add(a, uint32(j))) = 157
	o9 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if o9 == 0 {
		goto pT
	}
	pa = o9
	as = 1
	aX = dV
pU:
	hr = pa & 255
	AC = int32(*(*uint8)(unsafe.Add(a, uint32(hr)+uint32(_consts[48]))))
	if AC&70 != 0 {
		goto pV
	}
	if hr != 40 {
		goto cD
	}
	if aX <= 0 {
		goto cD
	}
	hs = v + base.I32_wrap_i64(as) + 1
	kx = as + 1
pW:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(hs))))
	if cT == 0 {
		goto pX
	}
	tY = kx + 1
	if cT != 41 {
		goto pY
	}
pZ:
	if cT == 41 {
		aZ = tY
		goto W
	}
pX:
	*(*int32)(unsafe.Add(a, uint32(j))) = 186
	D = kx
	goto j
ph:
	*(*int32)(unsafe.Add(a, uint32(j))) = 157
	hq = v + 1
	tW = dV
p0:
	tX = tW + 1
	AB = int32(*(*uint8)(unsafe.Add(a, uint32(hq))))
	if 246 <= uint32((AB-58)&255) {
		hq = hq + 1
		tW = tX
		goto p0
	}
	aZ = tX
	goto W
p1:
	hp = v + 1
	kw = 1
p2:
	o8 = int32(*(*uint8)(unsafe.Add(a, uint32(hp))))
	if o8 == 0 {
		goto p3
	}
	tV = kw + 1
	if o8 != 93 {
		hp = hp + 1
		kw = tV
		goto p2
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 60
	D = tV
	goto j
cz:
	o6 = 156
	*(*int32)(unsafe.Add(a, uint32(j))) = o6
	o7 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if o7 != 48 {
		goto aH
	}
	Ax = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if Ax|32 != 120 {
		goto aH
	}
	Ay = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	Az = int32(*(*uint8)(unsafe.Add(a, uint32(Ay)+uint32(_consts[48]))))
	if Az&8 == 0 {
		goto aH
	}
	hn = v + 3
	kv = 3
p4:
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(hn))))
	AA = int32(*(*uint8)(unsafe.Add(a, uint32(ho)+uint32(_consts[48]))))
	if AA&8 == 0 {
		goto p5
	}
p6:
	hn = hn + 1
	kv = kv + 1
	goto p4
pB:
	Aw = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if 245 < uint32((Aw-58)&255) {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 142
	goto s
p7:
	if bH == 39 {
		goto p8
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 60
	D = dX
	goto j
cE:
	*(*int32)(unsafe.Add(a, uint32(j))) = 186
	D = tU
	goto j
p9:
	kt = 1
	o4 = oZ
qa:
	if bH == o4&255 {
		goto qb
	}
	tT = kt
qc:
	ku = tT + 1
	o5 = int32(*(*uint8)(unsafe.Add(a, uint32(v+base.I32_wrap_i64(ku)))))
	if o5 != 0 {
		kt = ku
		o4 = o5
		goto qa
	}
	tU = ku
	goto cE
pA:
	*(*int32)(unsafe.Add(a, uint32(j))) = 115
	goto s
pz:
	*(*int32)(unsafe.Add(a, uint32(j))) = 103
	goto s
py:
	*(*int32)(unsafe.Add(a, uint32(j))) = 25
	goto s
pl:
	Au = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if Au != 124 {
		goto qd
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 112
	D = 2
	goto j
pq:
	At = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if At != 61 {
		goto qe
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 53
	D = 2
	goto j
po:
	As = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	switch As - 61 {
	case 0:
		goto qf
	case 1:
		goto qg
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 55
	goto s
pn:
	Ar = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	switch Ar - 60 {
	case 0:
		goto qh
	case 1:
		goto qi
	case 2:
		goto qj
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 57
	goto s
pp:
	*(*int32)(unsafe.Add(a, uint32(j))) = 54
	Aq = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if Aq == 61 {
		goto qk
	}
	tS = 1
ql:
	D = tS
	goto j
px:
	*(*int32)(unsafe.Add(a, uint32(j))) = 111
	goto s
pr:
	Ao = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if Ao != 42 {
		goto cA
	}
	o1 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	if o1 == 0 {
		goto cA
	}
	cS = v + 3
	dW = 3
	o2 = o1
qm:
	if o2&255 == 42 {
		goto qn
	}
qo:
	o3 = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	if o3 == 0 {
		tR = dW
		goto cF
	}
	cS = cS + 1
	dW = dW + 1
	o2 = o3
	goto qm
pw:
	*(*int32)(unsafe.Add(a, uint32(j))) = 109
	goto s
pv:
	*(*int32)(unsafe.Add(a, uint32(j))) = 107
	goto s
pu:
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	goto s
pt:
	*(*int32)(unsafe.Add(a, uint32(j))) = 23
	goto s
ps:
	*(*int32)(unsafe.Add(a, uint32(j))) = 22
	goto s
pm:
	Al = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	switch Al - 45 {
	case 0:
		goto qp
	default:
	case 17:
		goto qq
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 108
	goto s
pi:
	hl = v + 1
	tO = dV
qr:
	tP = tO + 1
	Aj = int32(*(*uint8)(unsafe.Add(a, uint32(hl))))
	o0 = 1
	Ak = int32(*(*uint8)(unsafe.Add(a, uint32(Aj)+uint32(_consts[48]))))
	if Ak&o0 != 0 {
		hl = hl + o0
		tO = tP
		goto qr
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 184
	D = tP
	goto j
pj:
	oZ = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if oZ != 0 {
		goto p9
	}
	tU = 1
	goto cE
pk:
	if bH != 93 {
		goto p1
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 60
	D = 1
	goto j
qq:
	*(*int32)(unsafe.Add(a, uint32(j))) = 113
	An = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	if An == 62 {
		goto qs
	}
	tQ = 2
qt:
	D = tQ
	goto j
qp:
	hm = v + 2
	ks = 2
qu:
	Am = int32(*(*uint8)(unsafe.Add(a, uint32(hm))))
	switch Am {
	case 0, 10:
		goto qv
	default:
	}
	hm = hm + 1
	ks = ks + 1
	goto qu
qv:
	*(*int32)(unsafe.Add(a, uint32(j))) = 185
	D = ks
	goto j
qs:
	tQ = 3
	goto qt
cF:
	*(*int32)(unsafe.Add(a, uint32(j))) = 185
	D = tR
	goto j
qw:
	tR = dW + 1
	goto cF
qn:
	Ap = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	if Ap == 47 {
		goto qw
	}
	goto qo
qk:
	tS = 2
	goto ql
qh:
	*(*int32)(unsafe.Add(a, uint32(j))) = 105
	D = 2
	goto j
qj:
	*(*int32)(unsafe.Add(a, uint32(j))) = 53
	D = 2
	goto j
qi:
	*(*int32)(unsafe.Add(a, uint32(j))) = 56
	D = 2
	goto j
qg:
	*(*int32)(unsafe.Add(a, uint32(j))) = 106
	D = 2
	goto j
qf:
	*(*int32)(unsafe.Add(a, uint32(j))) = 58
	D = 2
	goto j
qe:
	*(*int32)(unsafe.Add(a, uint32(j))) = 186
	goto s
qd:
	*(*int32)(unsafe.Add(a, uint32(j))) = 104
	goto s
qb:
	dX = kt + 1
	Av = int32(*(*uint8)(unsafe.Add(a, uint32(v+base.I32_wrap_i64(dX)))))
	if Av != bH {
		goto p7
	}
	tT = dX
	goto qc
p8:
	*(*int32)(unsafe.Add(a, uint32(j))) = 118
	D = dX
	goto j
p5:
	if ho != 95 {
		au = kv
		bL = ho
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 183
	goto p6
p3:
	*(*int32)(unsafe.Add(a, uint32(j))) = 186
	D = kw
	goto j
cG:
	*(*int32)(unsafe.Add(a, uint32(j))) = 186
	D = t1
	goto j
pT:
	t1 = 1
	goto cG
qx:
	if kA != 0 {
		aZ = dY
		goto W
	}
	t1 = dY
	goto cG
aI:
	goto qx
cH:
	kz = t0 + 1
	pc = int32(*(*uint8)(unsafe.Add(a, uint32(v+base.I32_wrap_i64(kz)))))
	if pc != 0 {
		pa = pc
		as = kz
		aX = ky
		goto pU
	}
	dY = kz
	kA = ky
	goto aI
pV:
	t0 = as
	ky = aX + 1
	goto cH
cD:
	if hr != 58 {
		dY = as
		kA = aX
		goto aI
	}
	tZ = as + 1
	AE = int32(*(*uint8)(unsafe.Add(a, uint32(v+base.I32_wrap_i64(tZ)))))
	if AE != 58 {
		dY = as
		kA = aX
		goto aI
	}
	t0 = tZ
	ky = aX
	goto cH
pY:
	pb = 1
	AD = int32(*(*uint8)(unsafe.Add(a, uint32(cT)+uint32(_consts[48]))))
	if AD&pb == 0 {
		hs = hs + pb
		kx = tY
		goto pW
	}
	goto pZ
pR:
	at = U + 1
	goto F
cI:
	AP = int32(*(*uint8)(unsafe.Add(a, uint32(cU)+uint32(_consts[51]))))
	*(*int32)(unsafe.Add(a, uint32(j))) = AP
	goto cC
pS:
	pg = pf
qy:
	cU = pg & 255
	Dc = int64(*(*uint8)(unsafe.Add(a, uint32(cU)+uint32(_consts[52]))))
	if U != Dc {
		goto ai
	}
	hu = int32(*(*uint16)(unsafe.Add(a, uint32(cU<<1)+uint32(_consts[53]))))
	AK = int32(*(*uint8)(unsafe.Add(a, uint32(hu)+uint32(_consts[54]))))
	if pe&223 != AK {
		goto ai
	}
	AL = int32(*(*uint8)(unsafe.Add(a, uint32(hu)+uint32(_consts[55]))))
	AM = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if AL != AM&223 {
		goto ai
	}
	if U < 3 {
		goto cI
	}
	t3 = U - 2
	hv = v + 2
	hw = hu + 23762786
qz:
	AN = int32(*(*uint8)(unsafe.Add(a, uint32(hw))))
	AO = int32(*(*uint8)(unsafe.Add(a, uint32(hv))))
	if AN != AO&223 {
		goto ai
	}
	ph = 1
	t4 = t3 - 1
	if t4 != 0 {
		t3 = t4
		hv = hv + ph
		hw = hw + ph
		goto qz
	}
	goto cI
ai:
	pi = int32(*(*uint8)(unsafe.Add(a, uint32(cU)+uint32(_consts[56]))))
	if pi != 0 {
		pg = pi
		goto qy
	}
	goto cC
cJ:
	D = t8 + t7
	goto j
pN:
	t6 = 1
	if dZ&t6 == 0 {
		t7 = dZ
		t8 = t6
		goto cJ
	}
	goto pO
qA:
	t7 = kB
	t8 = base.I64_extend_i32_u(base.B2i32(hz != 0))
	goto cJ
cB:
	goto qA
cK:
	if (bK|32)&255 != 101 {
		au = aY
		bL = bK
		goto X
	}
	pt = v + pr
	pu = int32(*(*uint8)(unsafe.Add(a, uint32(pt+1))))
	if uint32((pu-58)&255) <= 245 {
		goto qB
	}
qC:
	if ps == 156 {
		goto qD
	}
qE:
	hH = base.I32_wrap_i64(aY) + v + 2
	kF = aY + 2
qF:
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(hH))))
	if uint32((hI-58)&255) <= 245 {
		goto qG
	}
qH:
	hH = hH + 1
	kF = kF + 1
	goto qF
cL:
	bJ = po
	kD = d0
	hD = 154
	hE = bI
	hB = bJ
	kC = kD
	hC = hD
	pp = hE
cM:
	if hB == 0 {
		goto qI
	}
	hF = base.I32_wrap_i64(kC)
	ub = kC
qJ:
	pq = hF + 1
	kE = ub + 1
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(hF+(v+1)))))
	if 245 < uint32((hG-58)&255) {
		hF = pq
		ub = kE
		goto qJ
	}
	if hG&255 != 95 {
		pr = pq
		aY = kE
		bK = hG
		ps = pp
		goto cK
	}
	bJ = 0
	kD = kE
	hD = 183
	hB = bJ
	kC = kD
	hC = hD
	goto cM
qK:
	po = 1
	goto cL
pJ:
	pl = cW & 255
	if pl == 95 {
		pm = 183
		*(*int32)(unsafe.Add(a, uint32(j))) = pm
		pn = pm
		goto pK
	}
	if pl != 46 {
		pr = cV
		aY = d0
		bK = cW
		ps = bI
		goto cK
	}
	if bI != 156 {
		goto qK
	}
	po = 0
	goto cL
qI:
	*(*int32)(unsafe.Add(a, uint32(j))) = hC
	bJ = 1
	hE = hC
	hB = bJ
	pp = hE
	goto cM
qB:
	switch pu - 43 {
	case 0, 2:
	default:
		au = aY
		bL = bK
		goto X
	}
	AX = int32(*(*uint8)(unsafe.Add(a, uint32(pt+2))))
	if uint32((AX-58)&255) < 246 {
		au = aY
		bL = bK
		goto X
	}
	goto qC
qD:
	*(*int32)(unsafe.Add(a, uint32(j))) = 154
	goto qE
qG:
	if hI&255 == 95 {
		*(*int32)(unsafe.Add(a, uint32(j))) = 183
		goto qH
	}
	au = kF
	bL = hI
	goto X
aG:
	if 0 < cX {
		hk = hK
		cR = cX
		goto pd
	}
	goto pG
pF:
	pv = 22
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = pv
	hM = pv
	cX = cR - 1
	goto aG
pE:
	hM = 22
	cX = cR + 1
	goto aG
aT:
	switch aB - 23 {
	case 0:
		goto ab
	case 1:
		I = J
		goto H
	case 2:
		goto qL
	default:
	}
	if aB != 186 {
		I = J
		goto H
	}
	goto ab
qM:
	bO = cZ + J
	h1 = 19
	h2 = J
	goto ap
qN:
	m.G0 = K + 16
	goto qM
am:
	goto qN
ee:
	hQ = hO
	c0 = 1
qO:
	De = Fn20038(m, hQ+pz, K+12)
	a = m.M
	hR = *(*int32)(unsafe.Add(a, uint32(K)+12))
	switch hR - 22 {
	case 0:
		goto qP
	case 1:
		goto qQ
	default:
	}
	if hR != 186 {
		hS = hR
		c1 = c0
		goto aJ
	}
	goto am
qR:
	pC = pB
	hT = hS
	goto ef
aJ:
	pB = hQ + base.I32_wrap_i64(De)
	if 0 < c1 {
		hQ = pB
		c0 = c1
		goto qO
	}
	goto qR
qQ:
	pA = 22
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = pA
	hS = pA
	c1 = c0 - 1
	goto aJ
qP:
	hS = 22
	c1 = c0 + 1
	goto aJ
qL:
	bO = 0
	h1 = aB
	h2 = J
	goto ap
qS:
	bM = pD
	bN = c2 + pF
	goto bA
qT:
	m.G0 = L + 16
	goto qS
aw:
	goto qT
i3:
	hX = hV
	c3 = 1
qU:
	Dg = Fn20038(m, hX+pH, L+12)
	a = m.M
	hY = *(*int32)(unsafe.Add(a, uint32(L)+12))
	switch hY - 22 {
	case 0:
		goto qV
	case 1:
		goto qW
	default:
	}
	if hY != 186 {
		hZ = hY
		c4 = c3
		goto aK
	}
	goto aw
qX:
	pK = pJ
	h0 = hZ
	goto i4
aK:
	pJ = hX + base.I32_wrap_i64(Dg)
	if 0 < c4 {
		hX = pJ
		c3 = c4
		goto qU
	}
	goto qX
qW:
	pI = 22
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = pI
	hZ = pI
	c4 = c3 - 1
	goto aK
qV:
	hZ = 22
	c4 = c3 + 1
	goto aK
i0:
	if aA < 0 {
		I = bN
		goto H
	}
	if bM != 19 {
		I = bN
		goto H
	}
	goto aq
gj:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = H
	Fn20871(m, l0, 8569925, n+16)
	a = m.M
	A5 = m.ExcPending
	if A5 != 0 {
		goto u
	}
	goto t
Y:
	BN = int32(*(*uint8)(unsafe.Add(a, uint32(bT&255)+uint32(_consts[48]))))
	if BN&70 == 0 {
		a2 = ax
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 186
	it = base.I32_wrap_i64(ax) + b + 1
	uC = ax
qY:
	uD = uC + 1
	BO = int32(*(*uint8)(unsafe.Add(a, uint32(it))))
	BP = int32(*(*uint8)(unsafe.Add(a, uint32(BO)+uint32(_consts[48]))))
	if BP&70 != 0 {
		it = it + 1
		uC = uD
		goto qY
	}
	a2 = uD
	goto K
aL:
	c8 = 0
	d6 = d1
	c9 = pU
	bQ = pT
qZ:
	if uint32((c9-58)&255) <= 245 {
		goto q0
	}
	qa = bQ
q1:
	BL = int32(*(*uint8)(unsafe.Add(a, uint32(c8+(b+1)))))
	c8 = c8 + 1
	d6 = d6 + 1
	c9 = BL
	bQ = qa
	goto qZ
y:
	ik = b + base.I32_wrap_i64(aw)
	uz = aw - 1
q2:
	uA = uz + 1
	BJ = int32(*(*uint8)(unsafe.Add(a, uint32(ik))))
	BK = int32(*(*uint8)(unsafe.Add(a, uint32(BJ)+uint32(_consts[48]))))
	if BK&70 != 0 {
		ik = ik + 1
		uz = uA
		goto q2
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 60
	E = uA
	goto d
cN:
	*(*int32)(unsafe.Add(a, uint32(k))) = 110
	goto m
fP:
	*(*int32)(unsafe.Add(a, uint32(k))) = 186
	E = 0
	goto d
fQ:
	BH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if BH != 187 {
		aw = b7
		goto y
	}
	BI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if BI != 191 {
		aw = b7
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 184
	E = 3
	goto d
fr:
	BF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if BF != 39 {
		aw = b7
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 155
	p6 = b + 1
	uv = 1
q3:
	d5 = uv + 1
	ih = p6 + 1
	p7 = int32(*(*uint8)(unsafe.Add(a, uint32(ih))))
	BG = int32(*(*uint8)(unsafe.Add(a, uint32(p7)+uint32(_consts[48]))))
	if BG&8 != 0 {
		p6 = ih
		uv = d5
		goto q3
	}
	if p7 == 39 {
		goto q4
	}
q5:
	*(*int32)(unsafe.Add(a, uint32(k))) = 186
	ii = ih
	kP = d5
q6:
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(ii))))
	if ij == 0 {
		goto cO
	}
	if ij == 39 {
		goto cO
	}
	ii = ii + 1
	kP = kP + 1
	goto q6
fs:
	Bu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	Bv = int32(*(*uint8)(unsafe.Add(a, uint32(Bu)+uint32(_consts[47]))))
	if 2 < uint32(Bv) {
		aw = b7
		goto y
	}
	ic = b + 2
	us = 1
q7:
	V = us + 1
	p0 = int32(*(*uint8)(unsafe.Add(a, uint32(ic))))
	Bw = int32(*(*uint8)(unsafe.Add(a, uint32(p0)+uint32(_consts[47]))))
	if uint32(Bw) < 3 {
		ic = ic + 1
		us = V
		goto q7
	}
	Bx = int32(*(*uint8)(unsafe.Add(a, uint32(p0)+uint32(_consts[48]))))
	if Bx&70 != 0 {
		goto q8
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 60
	By = int32(*(*uint8)(unsafe.Add(a, uint32(b+base.I32_wrap_i64(V)-1))))
	Dh = int64(*(*uint8)(unsafe.Add(a, uint32(By)+uint32(_consts[49]))))
	p1 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	Di = int64(*(*uint8)(unsafe.Add(a, uint32(p1)+uint32(_consts[49]))))
	Dj = base.I64_rem_s(V^(Dh*3^Di<<2), int64(127))
	p2 = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(Dj))+uint32(_consts[50]))))
	if p2 != 0 {
		goto q9
	}
cP:
	E = V
	goto d
ft:
	*(*int32)(unsafe.Add(a, uint32(k))) = 157
	pW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if pW == 0 {
		goto ra
	}
	pX = pW
	av = 1
	a0 = d1
rb:
	ia = pX & 255
	Br = int32(*(*uint8)(unsafe.Add(a, uint32(ia)+uint32(_consts[48]))))
	if Br&70 != 0 {
		goto rc
	}
	if ia != 40 {
		goto cQ
	}
	if a0 <= 0 {
		goto cQ
	}
	ib = b + base.I32_wrap_i64(av) + 1
	kL = av + 1
rd:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(ib))))
	if c6 == 0 {
		goto re
	}
	uo = kL + 1
	if c6 != 41 {
		goto rf
	}
rg:
	if c6 == 41 {
		a2 = uo
		goto K
	}
re:
	*(*int32)(unsafe.Add(a, uint32(k))) = 186
	E = kL
	goto d
fu:
	*(*int32)(unsafe.Add(a, uint32(k))) = 157
	h9 = b + 1
	um = d1
rh:
	un = um + 1
	Bq = int32(*(*uint8)(unsafe.Add(a, uint32(h9))))
	if 246 <= uint32((Bq-58)&255) {
		h9 = h9 + 1
		um = un
		goto rh
	}
	a2 = un
	goto K
ri:
	h8 = b + 1
	kK = 1
rj:
	pV = int32(*(*uint8)(unsafe.Add(a, uint32(h8))))
	if pV == 0 {
		goto rk
	}
	ul = kK + 1
	if pV != 93 {
		h8 = h8 + 1
		kK = ul
		goto rj
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 60
	E = ul
	goto d
a7:
	pT = 156
	*(*int32)(unsafe.Add(a, uint32(k))) = pT
	pU = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if pU != 48 {
		goto aL
	}
	Bm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if Bm|32 != 120 {
		goto aL
	}
	Bn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	Bo = int32(*(*uint8)(unsafe.Add(a, uint32(Bn)+uint32(_consts[48]))))
	if Bo&8 == 0 {
		goto aL
	}
	h6 = b + 3
	kJ = 3
rl:
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(h6))))
	Bp = int32(*(*uint8)(unsafe.Add(a, uint32(h7)+uint32(_consts[48]))))
	if Bp&8 == 0 {
		goto rm
	}
rn:
	h6 = h6 + 1
	kJ = kJ + 1
	goto rl
fO:
	Bl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 245 < uint32((Bl-58)&255) {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 142
	goto m
ro:
	if bP == 39 {
		goto rp
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 60
	E = d3
	goto d
cR:
	*(*int32)(unsafe.Add(a, uint32(k))) = 186
	E = uk
	goto d
rq:
	kH = 1
	pR = pM
rr:
	if bP == pR&255 {
		goto rs
	}
	uj = kH
rt:
	kI = uj + 1
	pS = int32(*(*uint8)(unsafe.Add(a, uint32(b+base.I32_wrap_i64(kI)))))
	if pS != 0 {
		kH = kI
		pR = pS
		goto rr
	}
	uk = kI
	goto cR
fN:
	*(*int32)(unsafe.Add(a, uint32(k))) = 115
	goto m
fM:
	*(*int32)(unsafe.Add(a, uint32(k))) = 103
	goto m
fL:
	*(*int32)(unsafe.Add(a, uint32(k))) = 25
	goto m
fy:
	Bj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if Bj != 124 {
		goto ru
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 112
	E = 2
	goto d
fD:
	Bi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if Bi != 61 {
		goto rv
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 53
	E = 2
	goto d
fB:
	Bh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch Bh - 61 {
	case 0:
		goto rw
	case 1:
		goto rx
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 55
	goto m
fA:
	Bg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch Bg - 60 {
	case 0:
		goto ry
	case 1:
		goto rz
	case 2:
		goto rA
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 57
	goto m
fC:
	*(*int32)(unsafe.Add(a, uint32(k))) = 54
	Bf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if Bf == 61 {
		goto rB
	}
	ui = 1
rC:
	E = ui
	goto d
fK:
	*(*int32)(unsafe.Add(a, uint32(k))) = 111
	goto m
fE:
	Bd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if Bd != 42 {
		goto cN
	}
	pO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if pO == 0 {
		goto cN
	}
	c5 = b + 3
	d2 = 3
	pP = pO
rD:
	if pP&255 == 42 {
		goto rE
	}
rF:
	pQ = int32(*(*uint8)(unsafe.Add(a, uint32(c5))))
	if pQ == 0 {
		uh = d2
		goto cS
	}
	c5 = c5 + 1
	d2 = d2 + 1
	pP = pQ
	goto rD
fJ:
	*(*int32)(unsafe.Add(a, uint32(k))) = 109
	goto m
fI:
	*(*int32)(unsafe.Add(a, uint32(k))) = 107
	goto m
fH:
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	goto m
fG:
	*(*int32)(unsafe.Add(a, uint32(k))) = 23
	goto m
fF:
	*(*int32)(unsafe.Add(a, uint32(k))) = 22
	goto m
fz:
	Ba = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch Ba - 45 {
	case 0:
		goto rG
	default:
	case 17:
		goto rH
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 108
	goto m
fv:
	h4 = b + 1
	ue = d1
rI:
	uf = ue + 1
	A8 = int32(*(*uint8)(unsafe.Add(a, uint32(h4))))
	pN = 1
	A9 = int32(*(*uint8)(unsafe.Add(a, uint32(A8)+uint32(_consts[48]))))
	if A9&pN != 0 {
		h4 = h4 + pN
		ue = uf
		goto rI
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 184
	E = uf
	goto d
fw:
	pM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if pM != 0 {
		goto rq
	}
	uk = 1
	goto cR
fx:
	if bP != 93 {
		goto ri
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 60
	E = 1
	goto d
rH:
	*(*int32)(unsafe.Add(a, uint32(k))) = 113
	Bc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if Bc == 62 {
		goto rJ
	}
	ug = 2
rK:
	E = ug
	goto d
rG:
	h5 = b + 2
	kG = 2
rL:
	Bb = int32(*(*uint8)(unsafe.Add(a, uint32(h5))))
	switch Bb {
	case 0, 10:
		goto rM
	default:
	}
	h5 = h5 + 1
	kG = kG + 1
	goto rL
rM:
	*(*int32)(unsafe.Add(a, uint32(k))) = 185
	E = kG
	goto d
rJ:
	ug = 3
	goto rK
cS:
	*(*int32)(unsafe.Add(a, uint32(k))) = 185
	E = uh
	goto d
rN:
	uh = d2 + 1
	goto cS
rE:
	Be = int32(*(*uint8)(unsafe.Add(a, uint32(c5))))
	if Be == 47 {
		goto rN
	}
	goto rF
rB:
	ui = 2
	goto rC
ry:
	*(*int32)(unsafe.Add(a, uint32(k))) = 105
	E = 2
	goto d
rA:
	*(*int32)(unsafe.Add(a, uint32(k))) = 53
	E = 2
	goto d
rz:
	*(*int32)(unsafe.Add(a, uint32(k))) = 56
	E = 2
	goto d
rx:
	*(*int32)(unsafe.Add(a, uint32(k))) = 106
	E = 2
	goto d
rw:
	*(*int32)(unsafe.Add(a, uint32(k))) = 58
	E = 2
	goto d
rv:
	*(*int32)(unsafe.Add(a, uint32(k))) = 186
	goto m
ru:
	*(*int32)(unsafe.Add(a, uint32(k))) = 104
	goto m
rs:
	d3 = kH + 1
	Bk = int32(*(*uint8)(unsafe.Add(a, uint32(b+base.I32_wrap_i64(d3)))))
	if Bk != bP {
		goto ro
	}
	uj = d3
	goto rt
rp:
	*(*int32)(unsafe.Add(a, uint32(k))) = 118
	E = d3
	goto d
rm:
	if h7 != 95 {
		ax = kJ
		bT = h7
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 183
	goto rn
rk:
	*(*int32)(unsafe.Add(a, uint32(k))) = 186
	E = kK
	goto d
cT:
	*(*int32)(unsafe.Add(a, uint32(k))) = 186
	E = ur
	goto d
ra:
	ur = 1
	goto cT
rO:
	if kO != 0 {
		a2 = d4
		goto K
	}
	ur = d4
	goto cT
aM:
	goto rO
cU:
	kN = uq + 1
	pZ = int32(*(*uint8)(unsafe.Add(a, uint32(b+base.I32_wrap_i64(kN)))))
	if pZ != 0 {
		pX = pZ
		av = kN
		a0 = kM
		goto rb
	}
	d4 = kN
	kO = kM
	goto aM
rc:
	uq = av
	kM = a0 + 1
	goto cU
cQ:
	if ia != 58 {
		d4 = av
		kO = a0
		goto aM
	}
	up = av + 1
	Bt = int32(*(*uint8)(unsafe.Add(a, uint32(b+base.I32_wrap_i64(up)))))
	if Bt != 58 {
		d4 = av
		kO = a0
		goto aM
	}
	uq = up
	kM = a0
	goto cU
rf:
	pY = 1
	Bs = int32(*(*uint8)(unsafe.Add(a, uint32(c6)+uint32(_consts[48]))))
	if Bs&pY == 0 {
		ib = ib + pY
		kL = uo
		goto rd
	}
	goto rg
q8:
	aw = V + 1
	goto y
cV:
	BE = int32(*(*uint8)(unsafe.Add(a, uint32(c7)+uint32(_consts[51]))))
	*(*int32)(unsafe.Add(a, uint32(k))) = BE
	goto cP
q9:
	p3 = p2
rP:
	c7 = p3 & 255
	Dk = int64(*(*uint8)(unsafe.Add(a, uint32(c7)+uint32(_consts[52]))))
	if V != Dk {
		goto aj
	}
	id = int32(*(*uint16)(unsafe.Add(a, uint32(c7<<1)+uint32(_consts[53]))))
	Bz = int32(*(*uint8)(unsafe.Add(a, uint32(id)+uint32(_consts[54]))))
	if p1&223 != Bz {
		goto aj
	}
	BA = int32(*(*uint8)(unsafe.Add(a, uint32(id)+uint32(_consts[55]))))
	BB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if BA != BB&223 {
		goto aj
	}
	if V < 3 {
		goto cV
	}
	ut = V - 2
	ie = b + 2
	ig = id + 23762786
rQ:
	BC = int32(*(*uint8)(unsafe.Add(a, uint32(ig))))
	BD = int32(*(*uint8)(unsafe.Add(a, uint32(ie))))
	if BC != BD&223 {
		goto aj
	}
	p4 = 1
	uu = ut - 1
	if uu != 0 {
		ut = uu
		ie = ie + p4
		ig = ig + p4
		goto rQ
	}
	goto cV
aj:
	p5 = int32(*(*uint8)(unsafe.Add(a, uint32(c7)+uint32(_consts[56]))))
	if p5 != 0 {
		p3 = p5
		goto rP
	}
	goto cP
cW:
	E = uy + ux
	goto d
q4:
	uw = 1
	if d5&uw == 0 {
		ux = d5
		uy = uw
		goto cW
	}
	goto q5
rR:
	ux = kP
	uy = base.I64_extend_i32_u(base.B2i32(ij != 0))
	goto cW
cO:
	goto rR
cX:
	if (bS|32)&255 != 101 {
		ax = a1
		bT = bS
		goto Y
	}
	qg = b + qe
	qh = int32(*(*uint8)(unsafe.Add(a, uint32(qg+1))))
	if uint32((qh-58)&255) <= 245 {
		goto rS
	}
rT:
	if qf == 156 {
		goto rU
	}
rV:
	ir = base.I32_wrap_i64(a1) + b + 2
	kT = a1 + 2
rW:
	is = int32(*(*uint8)(unsafe.Add(a, uint32(ir))))
	if uint32((is-58)&255) <= 245 {
		goto rX
	}
rY:
	ir = ir + 1
	kT = kT + 1
	goto rW
cY:
	bR = qb
	kR = d6
	in = 154
	io = bQ
	il = bR
	kQ = kR
	im = in
	qc = io
cZ:
	if il == 0 {
		goto rZ
	}
	ip = base.I32_wrap_i64(kQ)
	uB = kQ
r0:
	qd = ip + 1
	kS = uB + 1
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(ip+(b+1)))))
	if 245 < uint32((iq-58)&255) {
		ip = qd
		uB = kS
		goto r0
	}
	if iq&255 != 95 {
		qe = qd
		a1 = kS
		bS = iq
		qf = qc
		goto cX
	}
	bR = 0
	kR = kS
	in = 183
	il = bR
	kQ = kR
	im = in
	goto cZ
r1:
	qb = 1
	goto cY
q0:
	p8 = c9 & 255
	if p8 == 95 {
		p9 = 183
		*(*int32)(unsafe.Add(a, uint32(k))) = p9
		qa = p9
		goto q1
	}
	if p8 != 46 {
		qe = c8
		a1 = d6
		bS = c9
		qf = bQ
		goto cX
	}
	if bQ != 156 {
		goto r1
	}
	qb = 0
	goto cY
rZ:
	*(*int32)(unsafe.Add(a, uint32(k))) = im
	bR = 1
	io = im
	il = bR
	qc = io
	goto cZ
rS:
	switch qh - 43 {
	case 0, 2:
	default:
		ax = a1
		bT = bS
		goto Y
	}
	BM = int32(*(*uint8)(unsafe.Add(a, uint32(qg+2))))
	if uint32((BM-58)&255) < 246 {
		ax = a1
		bT = bS
		goto Y
	}
	goto rT
rU:
	*(*int32)(unsafe.Add(a, uint32(k))) = 154
	goto rV
rX:
	if is&255 == 95 {
		*(*int32)(unsafe.Add(a, uint32(k))) = 183
		goto rY
	}
	ax = kT
	bT = is
	goto Y
Z:
	Cv = int32(*(*uint8)(unsafe.Add(a, uint32(bY&255)+uint32(_consts[48]))))
	if Cv&70 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 186
	iR = base.I32_wrap_i64(b9) + b + 1
r2:
	Cw = int32(*(*uint8)(unsafe.Add(a, uint32(iR))))
	Cx = int32(*(*uint8)(unsafe.Add(a, uint32(Cw)+uint32(_consts[48]))))
	if Cx&70 != 0 {
		iR = iR + 1
		goto r2
	}
	goto a
aN:
	dd = 0
	d8 = uE
	de = qq
	bV = qp
r3:
	if uint32((de-58)&255) <= 245 {
		goto r4
	}
	qH = bV
r5:
	Ct = int32(*(*uint8)(unsafe.Add(a, uint32(dd+(b+1)))))
	dd = dd + 1
	d8 = d8 + 1
	de = Ct
	bV = qH
	goto r3
z:
	iI = b + base.I32_wrap_i64(a4)
r6:
	Cr = int32(*(*uint8)(unsafe.Add(a, uint32(iI))))
	Cs = int32(*(*uint8)(unsafe.Add(a, uint32(Cr)+uint32(_consts[48]))))
	if Cs&70 != 0 {
		iI = iI + 1
		goto r6
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 60
	goto a
c0:
	*(*int32)(unsafe.Add(a, uint32(l))) = 110
	goto a
gf:
	*(*int32)(unsafe.Add(a, uint32(l))) = 186
	goto a
gg:
	Cp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if Cp != 187 {
		a4 = b8
		goto z
	}
	Cq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if Cq != 191 {
		a4 = b8
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 184
	goto a
fR:
	Cn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if Cn != 39 {
		a4 = b8
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 155
	qC = b + 1
	uO = 1
r7:
	uP = uO + 1
	iG = qC + 1
	qD = int32(*(*uint8)(unsafe.Add(a, uint32(iG))))
	Co = int32(*(*uint8)(unsafe.Add(a, uint32(qD)+uint32(_consts[48]))))
	if Co&8 != 0 {
		qC = iG
		uO = uP
		goto r7
	}
	if qD == 39 {
		goto r8
	}
r9:
	*(*int32)(unsafe.Add(a, uint32(l))) = 186
	iH = iG
sa:
	qE = int32(*(*uint8)(unsafe.Add(a, uint32(iH))))
	if qE == 0 {
		goto c1
	}
	if qE == 39 {
		goto c1
	}
	iH = iH + 1
	goto sa
fS:
	Cc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	Cd = int32(*(*uint8)(unsafe.Add(a, uint32(Cc)+uint32(_consts[47]))))
	if 2 < uint32(Cd) {
		a4 = b8
		goto z
	}
	iC = b + 2
	uL = 1
sb:
	ay = uL + 1
	qw = int32(*(*uint8)(unsafe.Add(a, uint32(iC))))
	Ce = int32(*(*uint8)(unsafe.Add(a, uint32(qw)+uint32(_consts[47]))))
	if uint32(Ce) < 3 {
		iC = iC + 1
		uL = ay
		goto sb
	}
	Cf = int32(*(*uint8)(unsafe.Add(a, uint32(qw)+uint32(_consts[48]))))
	if Cf&70 != 0 {
		goto sc
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 60
	Cg = int32(*(*uint8)(unsafe.Add(a, uint32(b+base.I32_wrap_i64(ay)-1))))
	Dl = int64(*(*uint8)(unsafe.Add(a, uint32(Cg)+uint32(_consts[49]))))
	qx = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	Dm = int64(*(*uint8)(unsafe.Add(a, uint32(qx)+uint32(_consts[49]))))
	Dn = base.I64_rem_s(ay^(Dl*3^Dm<<2), int64(127))
	qy = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(Dn))+uint32(_consts[50]))))
	if qy != 0 {
		goto sd
	}
c2:
	goto a
fT:
	*(*int32)(unsafe.Add(a, uint32(l))) = 157
	qs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if qs == 0 {
		goto c3
	}
	qt = qs
	d7 = 1
	a3 = uE
se:
	iA = qt & 255
	B9 = int32(*(*uint8)(unsafe.Add(a, uint32(iA)+uint32(_consts[48]))))
	if B9&70 != 0 {
		goto sf
	}
	if iA != 40 {
		goto c4
	}
	if a3 <= 0 {
		goto c4
	}
	iB = b + base.I32_wrap_i64(d7) + 1
sg:
	db = int32(*(*uint8)(unsafe.Add(a, uint32(iB))))
	if db == 0 {
		goto sh
	}
	if db != 41 {
		goto si
	}
sj:
	if db == 41 {
		goto a
	}
sh:
	*(*int32)(unsafe.Add(a, uint32(l))) = 186
	goto a
fU:
	*(*int32)(unsafe.Add(a, uint32(l))) = 157
	iz = b + 1
sk:
	B8 = int32(*(*uint8)(unsafe.Add(a, uint32(iz))))
	if 246 <= uint32((B8-58)&255) {
		iz = iz + 1
		goto sk
	}
	goto a
sl:
	iy = b + 1
sm:
	qr = int32(*(*uint8)(unsafe.Add(a, uint32(iy))))
	if qr == 0 {
		goto sn
	}
	if qr != 93 {
		iy = iy + 1
		goto sm
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 60
	goto a
a8:
	qp = 156
	*(*int32)(unsafe.Add(a, uint32(l))) = qp
	qq = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if qq != 48 {
		goto aN
	}
	B4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if B4|32 != 120 {
		goto aN
	}
	B5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	B6 = int32(*(*uint8)(unsafe.Add(a, uint32(B5)+uint32(_consts[48]))))
	if B6&8 == 0 {
		goto aN
	}
	iw = b + 3
	kV = 3
so:
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(iw))))
	B7 = int32(*(*uint8)(unsafe.Add(a, uint32(ix)+uint32(_consts[48]))))
	if B7&8 == 0 {
		goto sp
	}
sq:
	iw = iw + 1
	kV = kV + 1
	goto so
ge:
	B3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 245 < uint32((B3-58)&255) {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 142
	goto a
sr:
	if bU == 39 {
		goto ss
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 60
	goto a
c5:
	*(*int32)(unsafe.Add(a, uint32(l))) = 186
	goto a
st:
	kU = 1
	qn = qi
su:
	if bU == qn&255 {
		goto sv
	}
	uG = kU
sw:
	uH = uG + 1
	qo = int32(*(*uint8)(unsafe.Add(a, uint32(b+base.I32_wrap_i64(uH)))))
	if qo != 0 {
		kU = uH
		qn = qo
		goto su
	}
	goto c5
gd:
	*(*int32)(unsafe.Add(a, uint32(l))) = 115
	goto a
gc:
	*(*int32)(unsafe.Add(a, uint32(l))) = 103
	goto a
gb:
	*(*int32)(unsafe.Add(a, uint32(l))) = 25
	goto a
fY:
	B1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if B1 != 124 {
		goto sx
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 112
	goto a
f3:
	B0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if B0 != 61 {
		goto sy
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 53
	goto a
f1:
	BZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch BZ - 61 {
	case 0:
		goto sz
	case 1:
		goto sA
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 55
	goto a
f0:
	BY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch BY - 60 {
	case 0:
		goto sB
	case 1:
		goto sC
	case 2:
		goto sD
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 57
	goto a
f2:
	*(*int32)(unsafe.Add(a, uint32(l))) = 54
	goto a
ga:
	*(*int32)(unsafe.Add(a, uint32(l))) = 111
	goto a
f4:
	BW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if BW != 42 {
		goto c0
	}
	qk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if qk == 0 {
		goto c0
	}
	da = b + 3
	ql = qk
sE:
	if ql&255 == 42 {
		goto sF
	}
sG:
	qm = int32(*(*uint8)(unsafe.Add(a, uint32(da))))
	if qm == 0 {
		goto c6
	}
	da = da + 1
	ql = qm
	goto sE
f9:
	*(*int32)(unsafe.Add(a, uint32(l))) = 109
	goto a
f8:
	*(*int32)(unsafe.Add(a, uint32(l))) = 107
	goto a
f7:
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	goto a
f6:
	*(*int32)(unsafe.Add(a, uint32(l))) = 23
	goto a
f5:
	*(*int32)(unsafe.Add(a, uint32(l))) = 22
	goto a
fZ:
	BU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch BU - 45 {
	case 0:
		goto sH
	default:
	case 17:
		goto sI
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 108
	goto a
fV:
	iu = b + 1
sJ:
	BS = int32(*(*uint8)(unsafe.Add(a, uint32(iu))))
	qj = 1
	BT = int32(*(*uint8)(unsafe.Add(a, uint32(BS)+uint32(_consts[48]))))
	if BT&qj != 0 {
		iu = iu + qj
		goto sJ
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 184
	goto a
fW:
	qi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if qi != 0 {
		goto st
	}
	goto c5
fX:
	if bU != 93 {
		goto sl
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 60
	goto a
sI:
	*(*int32)(unsafe.Add(a, uint32(l))) = 113
	goto a
sH:
	iv = b + 2
sK:
	BV = int32(*(*uint8)(unsafe.Add(a, uint32(iv))))
	switch BV {
	case 0, 10:
		goto sL
	default:
	}
	iv = iv + 1
	goto sK
sL:
	*(*int32)(unsafe.Add(a, uint32(l))) = 185
	goto a
c6:
	*(*int32)(unsafe.Add(a, uint32(l))) = 185
	goto a
sF:
	BX = int32(*(*uint8)(unsafe.Add(a, uint32(da))))
	if BX == 47 {
		goto c6
	}
	goto sG
sB:
	*(*int32)(unsafe.Add(a, uint32(l))) = 105
	goto a
sD:
	*(*int32)(unsafe.Add(a, uint32(l))) = 53
	goto a
sC:
	*(*int32)(unsafe.Add(a, uint32(l))) = 56
	goto a
sA:
	*(*int32)(unsafe.Add(a, uint32(l))) = 106
	goto a
sz:
	*(*int32)(unsafe.Add(a, uint32(l))) = 58
	goto a
sy:
	*(*int32)(unsafe.Add(a, uint32(l))) = 186
	goto a
sx:
	*(*int32)(unsafe.Add(a, uint32(l))) = 104
	goto a
sv:
	uF = kU + 1
	B2 = int32(*(*uint8)(unsafe.Add(a, uint32(b+base.I32_wrap_i64(uF)))))
	if B2 != bU {
		goto sr
	}
	uG = uF
	goto sw
ss:
	*(*int32)(unsafe.Add(a, uint32(l))) = 118
	goto a
sp:
	if ix != 95 {
		b9 = kV
		bY = ix
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 183
	goto sq
sn:
	*(*int32)(unsafe.Add(a, uint32(l))) = 186
	goto a
c3:
	*(*int32)(unsafe.Add(a, uint32(l))) = 186
	goto a
sM:
	if kX != 0 {
		goto a
	}
	goto c3
aO:
	goto sM
c7:
	uK = uJ + 1
	qv = int32(*(*uint8)(unsafe.Add(a, uint32(b+base.I32_wrap_i64(uK)))))
	if qv != 0 {
		qt = qv
		d7 = uK
		a3 = kW
		goto se
	}
	kX = kW
	goto aO
sf:
	uJ = d7
	kW = a3 + 1
	goto c7
c4:
	if iA != 58 {
		kX = a3
		goto aO
	}
	uI = d7 + 1
	Cb = int32(*(*uint8)(unsafe.Add(a, uint32(b+base.I32_wrap_i64(uI)))))
	if Cb != 58 {
		kX = a3
		goto aO
	}
	uJ = uI
	kW = a3
	goto c7
si:
	qu = 1
	Ca = int32(*(*uint8)(unsafe.Add(a, uint32(db)+uint32(_consts[48]))))
	if Ca&qu == 0 {
		iB = iB + qu
		goto sg
	}
	goto sj
sc:
	a4 = ay + 1
	goto z
c8:
	Cm = int32(*(*uint8)(unsafe.Add(a, uint32(dc)+uint32(_consts[51]))))
	*(*int32)(unsafe.Add(a, uint32(l))) = Cm
	goto c2
sd:
	qz = qy
sN:
	dc = qz & 255
	Do = int64(*(*uint8)(unsafe.Add(a, uint32(dc)+uint32(_consts[52]))))
	if ay != Do {
		goto ak
	}
	iD = int32(*(*uint16)(unsafe.Add(a, uint32(dc<<1)+uint32(_consts[53]))))
	Ch = int32(*(*uint8)(unsafe.Add(a, uint32(iD)+uint32(_consts[54]))))
	if qx&223 != Ch {
		goto ak
	}
	Ci = int32(*(*uint8)(unsafe.Add(a, uint32(iD)+uint32(_consts[55]))))
	Cj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if Ci != Cj&223 {
		goto ak
	}
	if ay < 3 {
		goto c8
	}
	uM = ay - 2
	iE = b + 2
	iF = iD + 23762786
sO:
	Ck = int32(*(*uint8)(unsafe.Add(a, uint32(iF))))
	Cl = int32(*(*uint8)(unsafe.Add(a, uint32(iE))))
	if Ck != Cl&223 {
		goto ak
	}
	qA = 1
	uN = uM - 1
	if uN != 0 {
		uM = uN
		iE = iE + qA
		iF = iF + qA
		goto sO
	}
	goto c8
ak:
	qB = int32(*(*uint8)(unsafe.Add(a, uint32(dc)+uint32(_consts[56]))))
	if qB != 0 {
		qz = qB
		goto sN
	}
	goto c2
c9:
	goto a
r8:
	if uP&1 == 0 {
		goto c9
	}
	goto r9
c1:
	goto c9
da:
	if (bX|32)&255 != 101 {
		b9 = a5
		bY = bX
		goto Z
	}
	qN = b + qL
	qO = int32(*(*uint8)(unsafe.Add(a, uint32(qN+1))))
	if uint32((qO-58)&255) <= 245 {
		goto sP
	}
sQ:
	if qM == 156 {
		goto sR
	}
sS:
	iP = base.I32_wrap_i64(a5) + b + 2
	k1 = a5 + 2
sT:
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(iP))))
	if uint32((iQ-58)&255) <= 245 {
		goto sU
	}
sV:
	iP = iP + 1
	k1 = k1 + 1
	goto sT
db:
	bW = qI
	kZ = d8
	iL = 154
	iM = bV
	iJ = bW
	kY = kZ
	iK = iL
	qJ = iM
dc:
	if iJ == 0 {
		goto sW
	}
	iN = base.I32_wrap_i64(kY)
	uQ = kY
sX:
	qK = iN + 1
	k0 = uQ + 1
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(iN+(b+1)))))
	if 245 < uint32((iO-58)&255) {
		iN = qK
		uQ = k0
		goto sX
	}
	if iO&255 != 95 {
		qL = qK
		a5 = k0
		bX = iO
		qM = qJ
		goto da
	}
	bW = 0
	kZ = k0
	iL = 183
	iJ = bW
	kY = kZ
	iK = iL
	goto dc
sY:
	qI = 1
	goto db
r4:
	qF = de & 255
	if qF == 95 {
		qG = 183
		*(*int32)(unsafe.Add(a, uint32(l))) = qG
		qH = qG
		goto r5
	}
	if qF != 46 {
		qL = dd
		a5 = d8
		bX = de
		qM = bV
		goto da
	}
	if bV != 156 {
		goto sY
	}
	qI = 0
	goto db
sW:
	*(*int32)(unsafe.Add(a, uint32(l))) = iK
	bW = 1
	iM = iK
	iJ = bW
	qJ = iM
	goto dc
sP:
	switch qO - 43 {
	case 0, 2:
	default:
		b9 = a5
		bY = bX
		goto Z
	}
	Cu = int32(*(*uint8)(unsafe.Add(a, uint32(qN+2))))
	if uint32((Cu-58)&255) < 246 {
		b9 = a5
		bY = bX
		goto Z
	}
	goto sQ
sR:
	*(*int32)(unsafe.Add(a, uint32(l))) = 154
	goto sS
sU:
	if iQ&255 == 95 {
		*(*int32)(unsafe.Add(a, uint32(l))) = 183
		goto sV
	}
	b9 = k1
	bY = iQ
	goto Z
gh:
	Cz = int32(*(*uint8)(unsafe.Add(a, uint32(eA-1))))
	qP = 9355702
	qQ = I - base.B2i32(Cz == 44)
	goto gi
}
func Fn21226(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var U, am, an, h, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az int64
	var aA, u, aB int64
	var aC, f, g, aD, aE, c, D, aF, aG, V, r, aH, aI, aJ, aK, aL int32
	var k, p, aM, aN, v, E, aO, F, aP, G, w, aQ, aR, H, aS, aT int32
	var W, aU, aV, X, i, I, Y, Z, aa, j, aW, J, aX, aY, aZ, K int32
	var L, a0, ab, a1, ac, x, ad, q, N, a2, a3, ae, a4, d, l, s int32
	var a5, y, z, a6, a7, a8, a9, A, ba, bb, bc, b, bd, af, be, ag int32
	var bf, ah, bg, bh, n, O, bi, bj, ai, t, bk, bl, bm, bn, bo, P int32
	var B, Q, bp, aj, bq, R, br, bs, bt, bu, bv, e, bw, bx, by, bz int32
	var ak int32
	var S, bA, bB, o, C, al, T, bC, bD float64
	_, _, _ = aK, bn, bx
	U = 0
	aC = m.G0
	f = aC - 16
	m.G0 = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	aD = *(*int32)(unsafe.Add(a, uint32(g)+44))
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = aD + 1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	Fn21225(m, l0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	if l1 == 1 {
		goto m
	}
	J = Fn21229(m, g, 1, 0, f+12)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if l3 <= 0 {
		goto f
	}
	if J != 0 {
		goto f
	}
	aY = Fn19861(m)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY != 0 {
		goto n
	}
	K = l3 * 24
	L = Fn19863(m, base.I64_extend_i32_u(K))
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = L
	if L == 0 {
		goto o
	}
	if K != 0 {
		goto p
	}
q:
	ab = l0 + 84
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	ac = a1<<2 + 4
	if ac != 0 {
		goto r
	}
s:
	x = l2
	ad = l3
	q = l4
	N = 8
t:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(q)))
	ae = Fn20040(m, a3)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	d = a2 + N
	l = d - 4
	s = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	*(*int32)(unsafe.Add(a, uint32(l))) = s
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(x+1))))
	*(*int32)(unsafe.Add(a, uint32(d-8))) = a5 - 48
	if 70 <= s {
		goto u
	}
	switch ae - 1 {
	case 0:
		goto v
	case 1:
		goto w
	default:
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	if ae == 5 {
		goto g
	}
	if s&-2 != 66 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 63
c:
	aj = ad - 1
	if aj != 0 {
		x = x + 2
		ad = aj
		q = q + 4
		N = N + 24
		goto t
	}
x:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+28)))
	R = Fn21228(m, l0, float64(0), (bq+1)&255)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if R == 0 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = 1
	bs = 1
	*(*uint16)(unsafe.Add(a, uint32(R)+17)) = uint16(bs)
	bt = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = bt
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	bu = Fn21230(m, l0)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	e = bu
b:
	bw = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bx = Fn21231(m, g, bw)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	Fn21221(m, g)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	ak = e
z:
	m.G0 = f + 16
	return ak
a:
	return 0
m:
	c = *(*int32)(unsafe.Add(a, uint32(l4)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	if D&36 != 0 {
		goto A
	}
	if D&8 != 0 {
		goto B
	}
	if D&18 == 0 {
		k = c
		h = U
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aF == 0 {
		k = c
		h = U
		goto e
	}
	aG = m.G0
	V = 16
	r = aG - V
	m.G0 = r
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 0
	aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	aK = Fn20042(m, aH, r+8, aI, aJ)
	a = m.M
	an = *(*int64)(unsafe.Add(a, uint32(r)+8))
	m.G0 = r + V
	aL = *(*int32)(unsafe.Add(a, uint32(l4)))
	k = aL
	h = an
e:
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	p = 0
	aM = Fn20040(m, k)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	switch aM - 1 {
	case 0:
		goto h
	case 1:
		goto C
	default:
		j = p
	}
d:
	aW = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(aW)
	e = j
	goto b
A:
	am = *(*int64)(unsafe.Add(a, uint32(c)))
	k = c
	h = am
	goto e
B:
	S = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_lt(S, float64(-9.223372036854775e+18)) != 0 {
		goto D
	}
	if base.F64_gt(S, float64(9.223372036854775e+18)) != 0 {
		goto E
	}
	k = c
	h = base.I64_trunc_sat_f64_s(S)
	goto e
D:
	k = c
	h = int64(-9223372036854775807 - 1)
	goto e
E:
	k = c
	h = 9223372036854775807
	goto e
h:
	F = Fn21227(m, g, h, f+8, f)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if F != 0 {
		j = F
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if G == 0 {
		j = F
		goto d
	}
	w = Fn21228(m, l0, float64(0), 0)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = 1
	*(*uint8)(unsafe.Add(a, uint32(w)+17)) = uint8(aR)
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = G
	ap = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = ap
	H = *(*int32)(unsafe.Add(a, uint32(G)+24))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(H)+2)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(H)+3)))
	W = aS<<8 | aT
	if W == 0 {
		goto F
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(g)+23)))
	X = 0
	i = H
	I = X
G:
	aq = int64(*(*uint8)(unsafe.Add(a, uint32(i+11))))
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(i+5))))
	as = int64(*(*uint8)(unsafe.Add(a, uint32(i+4))))
	at = int64(*(*uint8)(unsafe.Add(a, uint32(i+6))))
	au = int64(*(*uint8)(unsafe.Add(a, uint32(i+7))))
	av = int64(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	aw = int64(*(*uint8)(unsafe.Add(a, uint32(i+9))))
	ax = int64(*(*uint8)(unsafe.Add(a, uint32(i+10))))
	if aq+(ar<<48|as<<56|at<<40|au<<32|av<<24|aw<<16|ax<<8) == h {
		Z = X
		aa = I
		goto H
	}
	Y = I + 1
	if W != Y {
		i = i + aV
		I = Y
		goto G
	}
	Z = 267
	aa = 0
H:
	*(*uint8)(unsafe.Add(a, uint32(w)+18)) = uint8(aa)
	e = Z
	goto b
C:
	v = *(*int32)(unsafe.Add(a, uint32(l4)))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(v)+16)))
	if E&8 != 0 {
		goto I
	}
	if E&36 != 0 {
		goto J
	}
	if E&18 == 0 {
		goto K
	}
	bB = Fn19869(m, v)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	o = bB
i:
	if base.F64_ge(o, float64(9.223372036854776e+18)) != 0 {
		j = p
		goto d
	}
	if base.F64_ne(o, o) != 0 {
		j = p
		goto d
	}
	if base.F64_lt(o, float64(-9.223372036854776e+18)) != 0 {
		j = p
		goto d
	}
	C = o
L:
	al = base.F64_convert_i64_s(h)
	if base.F64_gt(C, al)|base.F64_lt(C, al) != 0 {
		j = p
		goto d
	}
	if h != base.I64_trunc_sat_f64_s(C) {
		j = p
		goto d
	}
	goto h
I:
	bA = *(*float64)(unsafe.Add(a, uint32(v)))
	o = bA
	goto i
J:
	ao = *(*int64)(unsafe.Add(a, uint32(v)))
	o = base.F64_convert_i64_s(ao)
	goto i
K:
	C = float64(0)
	goto L
F:
	aU = 0
	*(*uint8)(unsafe.Add(a, uint32(w)+18)) = uint8(aU)
	e = 267
	goto b
f:
	if J != 0 {
		e = J
		goto b
	}
	goto x
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	e = 7
	goto b
o:
	e = 7
	goto b
p:
	base.MemoryFill(m, L, int32(0), K)
	goto q
r:
	base.MemoryFill(m, ab, int32(0), ac)
	goto s
u:
	y = 1
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(z)+16)))
	if a6&4031 != 2561 {
		e = y
		goto b
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+19)))
	if a7 != 112 {
		e = y
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(z)))
	a9 = Fn27948(m, a8, 8745434)
	a = m.M
	if a9 != 0 {
		e = y
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if A == 0 {
		e = y
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(A)))
	bb = Fn19861(m)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb != 0 {
		goto M
	}
	b = Fn19863(m, base.I64_extend_i32_u(ba+80))
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if b == 0 {
		goto N
	}
	base.MemoryFill(m, b, int32(0), int32(80))
	af = *(*int32)(unsafe.Add(a, uint32(A)))
	if af != 0 {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 112
	ay = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = ay
	be = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = be
	ag = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ag != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 71
	bf = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ah = bf
R:
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	*(*int32)(unsafe.Add(a, uint32(d+8))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ab
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(g)+21)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(g)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bh + 1
	goto c
M:
	e = 7
	goto b
N:
	e = 7
	goto b
O:
	base.MemoryCopy(m, b+80, A, af)
	goto P
Q:
	ah = ag
	goto R
w:
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(B)+16)))
	if Q&8 != 0 {
		goto S
	}
	if Q&36 != 0 {
		goto T
	}
	if Q&18 == 0 {
		goto U
	}
	bD = Fn19869(m, B)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(d))) = bD
	goto c
v:
	n = *(*int32)(unsafe.Add(a, uint32(q)))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(n)+16)))
	if O&36 != 0 {
		goto V
	}
	if O&8 != 0 {
		goto W
	}
	if O&18 == 0 {
		goto j
	}
	bi = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if bi == 0 {
		goto j
	}
	bj = m.G0
	ai = 16
	t = bj - ai
	m.G0 = t
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 0
	bk = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(n)+18)))
	bn = Fn20042(m, bk, t+8, bl, bm)
	a = m.M
	aA = *(*int64)(unsafe.Add(a, uint32(t)+8))
	m.G0 = t + ai
	u = aA
k:
	*(*float64)(unsafe.Add(a, uint32(d))) = base.F64_convert_i64_s(u)
	if 18446181123756130304 < uint64(u+-281474976710656) {
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l)))
	P = bo
l:
	switch P - 67 {
	case 0:
		goto X
	default:
		goto c
	case 2:
		goto Y
	}
V:
	az = *(*int64)(unsafe.Add(a, uint32(n)))
	u = az
	goto k
Z:
	u = base.I64_trunc_sat_f64_s(T)
	goto k
W:
	T = *(*float64)(unsafe.Add(a, uint32(n)))
	if base.F64_lt(T, float64(-9.223372036854775e+18)) != 0 {
		goto aa
	}
	if base.F64_gt(T, float64(9.223372036854775e+18)) == 0 {
		goto Z
	}
	*(*float64)(unsafe.Add(a, uint32(d))) = float64(9.223372036854776e+18)
	P = s
	goto l
aa:
	*(*float64)(unsafe.Add(a, uint32(d))) = float64(-9.223372036854776e+18)
	P = s
	goto l
j:
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	goto c
Y:
	*(*int32)(unsafe.Add(a, uint32(l))) = 68
	goto c
X:
	*(*int32)(unsafe.Add(a, uint32(l))) = 66
	goto c
S:
	bC = *(*float64)(unsafe.Add(a, uint32(B)))
	*(*float64)(unsafe.Add(a, uint32(d))) = bC
	goto c
T:
	aB = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*float64)(unsafe.Add(a, uint32(d))) = base.F64_convert_i64_s(aB)
	goto c
U:
	*(*float64)(unsafe.Add(a, uint32(d))) = float64(0)
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(l))) = 64
	goto c
y:
	ak = 7
	goto z
}
func Fn22703(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var a9, s, ba, bb, bc, bd, P, j, c, be, h, t, d, k, v, bf int32
	var u, bg, w, Q, bh, bi, R, o, S, x, T, bj, bk, y, U, bl int32
	var z, bm, A, B, V, W, bn, bo, p, bp, bq, C, X, br, bs, l int32
	var Y, Z, bt, bu, aa, ab, D, ac, ad, e, E, ae, af, ag, ah, ai int32
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay int32
	var az, aA, i, F, bv, f, q, G, aB, aC, aD, H, aE, n, aF, aG int32
	var aH, bw, I, J, K, L, b, aI, r, aJ, N, aK, aL, g, bx, by int32
	var aM, aN, aO, O, aP, aQ, aR, bz, bA, aS, aT, aU, bB, bC, aV, aW int32
	var aX, aY, aZ, bD, bE, a0, a1, bF, bG, a2, a3, a4, a5, bH, bI, a6 int32
	var a7, bJ, bK, bL, a8 int32
	a9 = m.G0
	s = a9 - 480
	m.G0 = s
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+124))
	if bc == 8 {
		bd = *(*int32)(unsafe.Add(a, uint32(l0)+212))
		if bd == 12 {
			P = 16
		} else {
			P = 1
		}
		j = P
	} else {
		j = 1
	}
	c = ba + 4096
	be = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	h = l2
	t = 0
	for {
		d = t + s
		k = t + be
		v = -64
		bf = *(*int32)(unsafe.Add(a, uint32(k-v)))
		u = 32
		bg = int32(*(*int16)(unsafe.Add(a, uint32(h+u))))
		w = bf * (j * bg)
		Q = 128
		bh = *(*int32)(unsafe.Add(a, uint32(k+Q)))
		bi = int32(*(*int16)(unsafe.Add(a, uint32(h-v))))
		R = bh * (j * bi)
		o = w - R
		S = o * 374
		x = R + w
		T = x * 10958
		bj = *(*int32)(unsafe.Add(a, uint32(k)))
		bk = int32(*(*int16)(unsafe.Add(a, uint32(h))))
		y = bj*(j<<13*bk) | 2048
		U = 192
		bl = *(*int32)(unsafe.Add(a, uint32(k+U)))
		z = 96
		bm = int32(*(*int16)(unsafe.Add(a, uint32(h+z))))
		A = bl * (j * bm)
		B = y + A*9373
		V = S + T + B
		W = 224
		bn = *(*int32)(unsafe.Add(a, uint32(k+W)))
		bo = int32(*(*int16)(unsafe.Add(a, uint32(h+112))))
		p = bn * (j * bo)
		bp = *(*int32)(unsafe.Add(a, uint32(k+z)))
		bq = int32(*(*int16)(unsafe.Add(a, uint32(h+48))))
		C = bp * (j * bq)
		X = C * -11018
		br = *(*int32)(unsafe.Add(a, uint32(k+u)))
		bs = int32(*(*int16)(unsafe.Add(a, uint32(h+16))))
		l = br * (j * bs)
		Y = l - p
		Z = 160
		bt = *(*int32)(unsafe.Add(a, uint32(k+Z)))
		bu = int32(*(*int16)(unsafe.Add(a, uint32(h+80))))
		aa = bt * (j * bu)
		ab = 10033
		D = aa * ab
		ac = Y*11522 + D
		ad = p*20131 - X + ac
		e = 12
		*(*int32)(unsafe.Add(a, uint32(d+448))) = (V - ad) >> (uint(e) % 32)
		*(*int32)(unsafe.Add(a, uint32(d))) = (V + ad) >> (uint(e) % 32)
		E = A*-3580 + y
		ae = o * 2896
		af = x * 6476
		ag = E + (ae + af)
		ah = C - p
		ai = (ah + l) * 6810
		aj = ai + l*4209
		*(*int32)(unsafe.Add(a, uint32(d+416))) = (ag - aj) >> (uint(e) % 32)
		*(*int32)(unsafe.Add(a, uint32(d+u))) = (ag + aj) >> (uint(e) % 32)
		ak = (Y - aa) * ab
		al = A*-11586 + y
		am = al + o*5792
		*(*int32)(unsafe.Add(a, uint32(d-v))) = (ak + am) >> (uint(e) % 32)
		*(*int32)(unsafe.Add(a, uint32(d+384))) = (am - ak) >> (uint(e) % 32)
		an = C * -6810
		ao = (l + p) * 4712
		ap = an + l*3897 - D + ao
		aq = w * 11795
		ar = aq - T + S + E
		*(*int32)(unsafe.Add(a, uint32(d+z))) = (ap + ar) >> (uint(e) % 32)
		*(*int32)(unsafe.Add(a, uint32(d+352))) = (ar - ap) >> (uint(e) % 32)
		as = ai + ah*-17828
		at = B - af + ae
		*(*int32)(unsafe.Add(a, uint32(d+Q))) = (as + at) >> (uint(e) % 32)
		*(*int32)(unsafe.Add(a, uint32(d+320))) = (at - as) >> (uint(e) % 32)
		au = D + X + p*-7121 + ao
		av = o * -3271
		aw = x * 4482
		ax = av - aw + B
		*(*int32)(unsafe.Add(a, uint32(d+Z))) = (au + ax) >> (uint(e) % 32)
		*(*int32)(unsafe.Add(a, uint32(d+288))) = (ax - au) >> (uint(e) % 32)
		ay = an + l*-9113 + ac
		az = aw - aq + av + E
		*(*int32)(unsafe.Add(a, uint32(d+U))) = (ay + az) >> (uint(e) % 32)
		*(*int32)(unsafe.Add(a, uint32(d+256))) = (az - ay) >> (uint(e) % 32)
		*(*int32)(unsafe.Add(a, uint32(d+W))) = (al + o*-11584) >> (uint(e) % 32)
		aA = t + 4
		if aA != u {
			h = h + 2
			t = aA
			continue
		}
		break
		break
	}
	i = s
	F = 0
	for {
		bv = *(*int32)(unsafe.Add(a, uint32(l3+F)))
		f = bv + l4<<1
		q = *(*int32)(unsafe.Add(a, uint32(i+28)))
		G = *(*int32)(unsafe.Add(a, uint32(i+12)))
		aB = G * -11018
		aC = *(*int32)(unsafe.Add(a, uint32(i+20)))
		aD = 10033
		H = aC * aD
		aE = 4
		n = *(*int32)(unsafe.Add(a, uint32(i+aE)))
		aF = n - q
		aG = H + aF*11522
		aH = q*20131 - aB + aG
		bw = *(*int32)(unsafe.Add(a, uint32(i)))
		I = bw<<13 + 65536
		J = *(*int32)(unsafe.Add(a, uint32(i+24)))
		K = I + J*9373
		L = *(*int32)(unsafe.Add(a, uint32(i+8)))
		b = 16
		aI = *(*int32)(unsafe.Add(a, uint32(i+b)))
		r = L - aI
		aJ = r * 374
		N = aI + L
		aK = N * 10958
		aL = K + (aJ + aK)
		g = 32766
		bx = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aH+aL)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(bx)
		by = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aL-aH)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(by)
		aM = G - q
		aN = (n + aM) * 6810
		aO = aN + n*4209
		O = J*-3580 + I
		aP = r * 2896
		aQ = N * 6476
		aR = O + (aP + aQ)
		bz = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aO+aR)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(bz)
		bA = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aR-aO)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+26)) = uint16(bA)
		aS = (aF - aC) * aD
		aT = J*-11586 + I
		aU = aT + r*5792
		bB = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aS+aU)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(bB)
		bC = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aU-aS)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+24)) = uint16(bC)
		aV = (n + q) * 4712
		aW = G * -6810
		aX = aV + (aW + n*3897 - H)
		aY = L * 11795
		aZ = aY - aK + aJ + O
		bD = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aX+aZ)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(bD)
		bE = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aZ-aX)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+22)) = uint16(bE)
		a0 = aN + aM*-17828
		a1 = K - aQ + aP
		bF = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(a0+a1)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+8)) = uint16(bF)
		bG = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(a1-a0)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+20)) = uint16(bG)
		a2 = H + aB + q*-7121 + aV
		a3 = r * -3271
		a4 = N * 4482
		a5 = a3 - a4 + K
		bH = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(a2+a5)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+10)) = uint16(bH)
		bI = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(a5-a2)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+18)) = uint16(bI)
		a6 = aW + n*-9113 + aG
		a7 = a4 - aY + a3 + O
		bJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(a6+a7)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+12)) = uint16(bJ)
		bK = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(a7-a6)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(bK)
		bL = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aT+r*2147472064)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+14)) = uint16(bL)
		a8 = F + aE
		if a8 != 60 {
			i = i + 32
			F = a8
			continue
		}
		break
		break
	}
	m.G0 = s + 480
	return
}
func Fn23803(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var C, aU, b, aV, T, U, aW, j, aX, f, h, g, D, V, W, aY int32
	var aZ, c, a0, d, a1, u, E, X, v, a2, Y, a3, a4, Z, aa, ab int32
	var F, ac, w, G, H, ad, a5, ae, a6, a7, a8, af, ag, I, a9, ah int32
	var ai, J, aj, ba, bb, ak, bc, al, bd, be, bf, bg, am, bh, K, bi int32
	var bj, bk, bl, bm, bn, bo, bp, n, o, bq, an, ao, x, ap, L, k int32
	var aq, ar, br, as, at, au, y, p, av, aw, bs, ax, ay, az, N, q int32
	var r, bt, aA, aB, z, aC, O, l, aD, aE, bu, aF, aG, aH, A, s int32
	var aI, aJ, bv, aK, aL, aM, P, bw, bx, by, bz, Q, R, bA, bB, B int32
	var bC, aN, bD, bE, bF, aO, bG, aP, aQ, bH, bI, bJ, bK, aR, bL, bM int32
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2 int32
	var b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci int32
	var cj, ck, cl, cm, cn, co, cp, cq, cr, cs int32
	var i, e, t, S, aS int64
	var ct, aT float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bA, bH, bJ, bM, bO, bS, bW, bY, b4, b6, cb, cd, cj, cl, cn, cp
	_ = cr
	C = 0
	aU = m.G0
	b = aU - 416
	m.G0 = b
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	T = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if T < C {
		goto o
	}
	U = T >> 5
p:
	if U == 0 {
		goto q
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+128)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 281474976645120
	aX = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(aX)
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = i
	*(*uint8)(unsafe.Add(a, uint32(b)+120)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 24307284
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 23912296
	f = b + 136
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = i
	*(*uint8)(unsafe.Add(a, uint32(f)+4)) = uint8(j)
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(j)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = i
	*(*uint16)(unsafe.Add(a, uint32(f)+56)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(f))) = 23908372
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = e
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+200)) = uint8(h)
	*(*uint16)(unsafe.Add(a, uint32(b)+212)) = uint16(h)
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+288)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 281474976645120
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+280)) = uint8(h)
	g = b + 296
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = e
	*(*uint8)(unsafe.Add(a, uint32(g)+4)) = uint8(h)
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(h)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = e
	*(*uint16)(unsafe.Add(a, uint32(g)+56)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(g))) = 23908372
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+364)) = t
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+360)) = uint8(D)
	*(*uint16)(unsafe.Add(a, uint32(b)+372)) = uint16(D)
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+404)) = t
	V = b + 8
	W = V | 4
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = W
	*(*uint8)(unsafe.Add(a, uint32(b)+412)) = uint8(D)
	Fn23801(m, V, l0, l3)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aZ <= 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 23912296
	cn = Fn23530(m, g)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cp = Fn23530(m, f)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	cr = Fn26647(m, W)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
t:
	m.G0 = b + 416
	return
o:
	U = aV
	goto p
q:
	Fn23576(m, l1)
	a = m.M
	aW = m.ExcPending
	if aW == 0 {
		goto t
	}
a:
	return
r:
	c = b + 8
	a0 = m.G0
	d = a0 - 256
	m.G0 = d
	switch l2 {
	case 0:
		u = C
		goto c
	case 1:
		goto u
	default:
	}
	u = 1
c:
	S = *(*int64)(unsafe.Add(a, uint32(c)+72))
	E = base.I32_wrap_i64(int64(uint64(S) >> 16))
	aS = 281470681743360
	if S&aS == aS {
		goto v
	}
	X = base.I32_extend16_s(E)
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+728)) = X
	v = 65535
	a2 = base.B2i32(E&v != v)
	*(*uint8)(unsafe.Add(a, uint32(l1)+60)) = uint8(a2)
	if E&v != v {
		goto x
	}
	Y = -1
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = Y
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if a3 != 0 {
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if a4 <= 0 {
		goto d
	}
	Z = 1
	aa = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if aa < Z {
		goto z
	}
	ab = aa
A:
	w = ab
	G = C
e:
	H = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 < H {
		goto B
	}
	ae = b + 136
	a6 = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if base.B2i32(a6 == 0) == 0 {
		goto C
	}
	I = -1
	if u&1 == 0 {
		goto D
	}
	ah = I
	ai = I
E:
	*(*int64)(unsafe.Add(a, uint32(l1)+712)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+68)) = ai
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = ah
	*(*int32)(unsafe.Add(a, uint32(l1)+96)) = -1
	J = I
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+76)) = J
	aj = 1
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	if ba == aj {
		goto F
	}
G:
	ak = 0
H:
	*(*uint8)(unsafe.Add(a, uint32(l1)+45)) = uint8(ak)
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+203)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+47)) = uint8(bc)
	al = *(*int32)(unsafe.Add(a, uint32(c)+196))
	if 0 < al {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+92)) = G
	am = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+80)) = am
	bh = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+46)) = uint8(bh)
	K = am
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+72)) = K
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+16))
	m.T0[bj].(func(*base.Module, int32, int32, int32))(m, d+192, c, 256)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+16))
	m.T0[bm].(func(*base.Module, int32, int32, int32))(m, d+128, c, 0)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	if bo == 1 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = -1
	Fn26629(m, l1+372)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+364)) = uint8(bV)
K:
	bW = Fn26653(m, l1+520, d+192)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = Fn26653(m, l1+648, d+128)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+404)))
	if b0 == 1 {
		goto L
	}
	Fn26629(m, l1+172)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	Fn26629(m, l1+300)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
M:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(c)+200)))
	if ch == 1 {
		goto N
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(c)+201)))
	if ci == 1 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+64)) = 0
h:
	cj = Fn26647(m, d+128)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	cl = Fn26647(m, d+192)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	m.G0 = d + 256
	goto s
u:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+202)))
	u = a1
	goto c
v:
	X = -1
	goto w
x:
	Y = base.I32_extend16_s(base.I32_wrap_i64(S))
	goto y
d:
	F = *(*int32)(unsafe.Add(a, uint32(c)+100))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if ac != 0 {
		w = F
		G = ac
		goto e
	}
	w = F
	G = base.B2i32(F == 0)
	goto e
z:
	ab = Z
	goto A
B:
	*(*int64)(unsafe.Add(a, uint32(l1)+712)) = 0
	ad = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+68)) = ad
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = ad
	*(*int32)(unsafe.Add(a, uint32(l1)+96)) = H
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	J = a5 + H
	goto f
C:
	if u&1 == 0 {
		goto P
	}
	af = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+68)) = af
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = af
	aT = float64(0)
Q:
	ag = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+96)) = ag
	*(*float64)(unsafe.Add(a, uint32(l1)+712)) = aT
	J = ag
	goto f
P:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = w
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(l1)+68)) = a7
	ct = Fn23553(m, ae)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	aT = ct
	goto Q
D:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	ah = w
	ai = a9
	goto E
F:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if bb == 0 {
		ak = aj
		goto H
	}
	goto G
I:
	*(*int32)(unsafe.Add(a, uint32(l1)+80)) = al
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+192)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+46)) = uint8(bd)
	be = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if be != 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+92)) = 1
		K = -1
		goto g
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+92)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(c)+96))
	K = bg
	goto g
J:
	bp = *(*int32)(unsafe.Add(a, uint32(c)+116))
	n = d + 192
	o = 0
	bq = *(*int32)(unsafe.Add(a, uint32(n)+8))
	an = int32(*(*int16)(unsafe.Add(a, uint32(n)+4)))
	if an < o {
		goto R
	}
	ao = an >> 5
S:
	if ao <= 0 {
		N = o
		goto i
	}
	x = o
	ap = o
	L = o
T:
	k = Fn26664(m, n, L)
	a = m.M
	switch ap - 1 {
	case 0:
		goto U
	case 1:
		goto V
	case 2:
		goto W
	default:
	}
	aq = 39
	y = base.B2i32(k == aq)
	p = x + base.B2i32(k != aq)
j:
	if uint32(k) < 65536 {
		goto X
	}
	av = 2
Y:
	aw = av + L
	bs = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ax = int32(*(*int16)(unsafe.Add(a, uint32(n)+4)))
	if ax < 0 {
		goto Z
	}
	ay = ax >> 5
aa:
	if aw < ay {
		x = p
		ap = y
		L = aw
		goto T
	}
	az = 1
	if uint32(az) < uint32(y-az) {
		N = p
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	N = p
i:
	q = d + 128
	r = 0
	bt = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aA = int32(*(*int16)(unsafe.Add(a, uint32(q)+4)))
	if aA < r {
		goto ab
	}
	aB = aA >> 5
ac:
	if aB <= 0 {
		P = r
		goto k
	}
	z = r
	aC = r
	O = r
ad:
	l = Fn26664(m, q, O)
	a = m.M
	switch aC - 1 {
	case 0:
		goto ae
	case 1:
		goto af
	case 2:
		goto ag
	default:
	}
	aD = 39
	A = base.B2i32(l == aD)
	s = z + base.B2i32(l != aD)
l:
	if uint32(l) < 65536 {
		goto ah
	}
	aI = 2
ai:
	aJ = aI + O
	bv = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aK = int32(*(*int16)(unsafe.Add(a, uint32(q)+4)))
	if aK < 0 {
		goto aj
	}
	aL = aK >> 5
ak:
	if aJ < aL {
		z = s
		aC = A
		O = aJ
		goto ad
	}
	aM = 1
	if uint32(aM) < uint32(A-aM) {
		P = s
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	P = s
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = bp + N + P
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+16))
	m.T0[bx].(func(*base.Module, int32, int32, int32))(m, d - -64, c, 1024)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)+72))
	Q = int32(*(*int16)(unsafe.Add(a, uint32(d)+68)))
	if Q < 0 {
		goto al
	}
	R = Q >> 5
am:
	switch R - 1 {
	case 0:
		goto an
	case 1:
		goto ao
	default:
	}
	aR = Fn26645(m, d, d - -64, 1, R-2)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = Fn26655(m, l1+372, aR)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = Fn26647(m, aR)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
b:
	bQ = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+364)) = uint8(bQ)
	bR = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(l1)+368)) = bR
	bS = Fn26647(m, d - -64)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto K
R:
	ao = bq
	goto S
m:
	y = au
	p = x + 1
	goto j
W:
	if k == 39 {
		goto ap
	}
	at = 3
aq:
	au = at
	goto m
V:
	br = base.B2i32(k != 39)
	if k != 39 {
		goto ar
	}
	as = 3
as:
	y = as
	p = x + br
	goto j
U:
	if k != 39 {
		goto at
	}
	ar = 0
au:
	au = ar
	goto m
at:
	ar = 2
	goto au
ar:
	as = 2
	goto as
ap:
	at = 2
	goto aq
X:
	av = 1
	goto Y
Z:
	ay = bs
	goto aa
ab:
	aB = bt
	goto ac
n:
	A = aH
	s = z + 1
	goto l
ag:
	if l == 39 {
		goto av
	}
	aG = 3
aw:
	aH = aG
	goto n
af:
	bu = base.B2i32(l != 39)
	if l != 39 {
		goto ax
	}
	aF = 3
ay:
	A = aF
	s = z + bu
	goto l
ae:
	if l != 39 {
		goto az
	}
	aE = 0
aA:
	aH = aE
	goto n
az:
	aE = 2
	goto aA
ax:
	aF = 2
	goto ay
av:
	aG = 2
	goto aw
ah:
	aI = 1
	goto ai
aj:
	aL = bv
	goto ak
ao:
	B = l1 + 372
	bC = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if Q&2 != 0 {
		goto aB
	}
	aN = bC
aC:
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(aN))))
	if bD == 39 {
		goto aD
	}
	bJ = Fn26653(m, B, d - -64)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto b
an:
	bA = Fn26653(m, l1+372, d - -64)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto b
al:
	R = bz
	goto am
aB:
	aN = d + 70
	goto aC
aD:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if bE&1 != 0 {
		goto aE
	}
aF:
	aO = 0
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+380))
	aP = int32(*(*int16)(unsafe.Add(a, uint32(l1)+376)))
	if aP < aO {
		goto aG
	}
	aQ = aP >> 5
aH:
	bH = Fn26644(m, B, aO, aQ, 23912214, 0, -1)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto b
aE:
	bF = 2
	*(*uint16)(unsafe.Add(a, uint32(B)+4)) = uint16(bF)
	goto aF
aG:
	aQ = bG
	goto aH
L:
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+16))
	m.T0[b2].(func(*base.Module, int32, int32, int32))(m, d - -64, c, 768)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = Fn26655(m, l1+172, d - -64)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = Fn26647(m, d - -64)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+16))
	m.T0[b9].(func(*base.Module, int32, int32, int32))(m, d - -64, c, 512)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = Fn26655(m, l1+300, d - -64)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	cd = Fn26647(m, d - -64)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(l1)+64)) = 2
	goto h
O:
	*(*int32)(unsafe.Add(a, uint32(l1)+64)) = 3
	goto h
}
func Fn23863(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bu, c, aj, bv, bw, bx, by, bz, f, ak, bA, h, bB, b, al, D int32
	var E, bC, t, bD, g, am, an, bE, bF, ao, ap, bG, F, G, u, aq int32
	var H, I, bH, n, bI, bJ, ar, as, o, j, bK, bL, i, bM, at, d int32
	var bN, J, bO, v, au, av, bP, aw, ax, ay, K, bQ, L, k, bR, N int32
	var az, O, aA, bS, P, w, Q, aB, aC, aD, s, bT, aE, R, bU, aF int32
	var aG, aH, aI, bV, S, x, aJ, bW, bX, bY, p, T, bZ, aK, aL, b0 int32
	var aM, b1, b2, b3, b4, aN, b5, b6, b7, y, e, l, b8, b9, aO, aP int32
	var ca, cb, cc, cd, ce, cf, cg, aQ, aR, ch, U, aS, aT, ci, aU, aV int32
	var cj, V, aW, aX, ck, cl, z, cm, aY, aZ, W, a0, cn, a1, co, cp int32
	var X, a2, cq, cr, cs, a3, a4, Y, a5, a6, ct, Z, cu, cv, cw, cx int32
	var aa, a7, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, a8, a9, ab int32
	var ba, bb, cJ, bc, cK, cL, ac, bd, cM, cN, cO, be, cP, cQ, cR, bf int32
	var bg, ad, bh, bi, cS, bj, cT, cU, ae, bk, cV, cW, cX, bl, bm, af int32
	var bn, bo, cY, ag, cZ, c0, c1, c2, ah, bp, c3, c4, c5 int32
	var bq, r, c6, c7, c8, br, bs, bt, c9, da, q, A, db, dc, dd, de float64
	var df, dg, dh, di, ai, B, C float64
	var dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du int64
	_, _, _, _ = bW, b2, b6, cF
	bu = m.G0
	c = bu - 208
	m.G0 = c
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	bv = *(*int32)(unsafe.Add(a, uint32(aj)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	m.T0[bw].(func(*base.Module, int32, int32, int32, int32))(m, aj, l1, l2, l3)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < by {
		goto f
	}
	Fn23571(m, l1)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	f = c + 88
	ak = l0 + 4
	bq = Fn23553(m, l1)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	h = l2 + 96
	bB = m.G0
	b = bB - 240
	m.G0 = b
	al = *(*int32)(unsafe.Add(a, uint32(ak)+48))
	if al <= 0 {
		n = 0
		goto g
	}
	r = base.F64_mul(base.F64_abs(bq), float64(1.0000000000000002))
	D = 0
	E = al - 1
o:
	bC = *(*int32)(unsafe.Add(a, uint32(ak)+52))
	t = *(*int32)(unsafe.Add(a, uint32(bC+D)))
	c6 = *(*float64)(unsafe.Add(a, uint32(t)+104))
	bD = *(*int32)(unsafe.Add(a, uint32(t+4)+8))
	g = *(*int32)(unsafe.Add(a, uint32(bD)))
	am = 0
	an = *(*int32)(unsafe.Add(a, uint32(g)+144))
	if an == am {
		goto p
	}
	bF = Fn27948(m, an, 8448661)
	a = m.M
	if bF != 0 {
		q = r
		goto h
	}
	if base.F64_lt(r, float64(0)) != 0 {
		goto q
	}
	br = r
r:
	bs = base.F64_add(br, float64(0.5))
	if base.F64_gt(bs, float64(17)) != 0 {
		goto s
	}
	bt = bs
t:
	ao = base.I32_trunc_sat_f64_s(bt) << 3
	c9 = *(*float64)(unsafe.Add(a, uint32(ao)+uint32(_consts[57])))
	da = *(*float64)(unsafe.Add(a, uint32(ao)+uint32(_consts[58])))
	q = base.F64_mul(base.F64_add(c9, da), float64(0.5))
h:
	ap = *(*int32)(unsafe.Add(a, uint32(g)+148))
	if ap != 0 {
		goto u
	}
	dd = *(*float64)(unsafe.Add(a, uint32(g)+160))
	de = *(*float64)(unsafe.Add(a, uint32(g)+152))
	C = base.F64_div(base.F64_mul(q, dd), de)
c:
	if base.F64_ge(C, c6) != 0 {
		n = t
		goto g
	}
	if E != 0 {
		D = D + 4
		E = E - 1
		goto o
	}
	n = t
g:
	if h == 0 {
		goto d
	}
	bI = *(*int32)(unsafe.Add(a, uint32(h)))
	if bI != 0 {
		goto d
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(n)+120))
	ar = int32(*(*int16)(unsafe.Add(a, uint32(n)+116)))
	if ar < 0 {
		goto v
	}
	as = ar >> 5
w:
	if 0 < as {
		goto x
	}
	y = b + 112
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(y))) = 2
	e = b + 208
	l = b + 112
	b8 = 2
	b9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if b9 == 9 {
		goto y
	}
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aO
	aP = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(aP)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aO
	*(*uint16)(unsafe.Add(a, uint32(e)+14)) = uint16(b8)
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(aP)
	*(*int32)(unsafe.Add(a, uint32(e))) = 4
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(l)+21)))
	*(*uint16)(unsafe.Add(a, uint32(e)+21)) = uint16(ca)
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(l)+23)))
	*(*uint8)(unsafe.Add(a, uint32(e)+23)) = uint8(cb)
	cc = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cc
z:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+232))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = cd
	dq = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(h))) = ds
d:
	Fn24981(m, b - -64, n+4, bq, h, l3)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	Fn23428(m, b, n+176, l3)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = cg
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aR
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(b)+76)))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(ch)
	U = b + 80
	if U == aQ {
		goto A
	}
	ci = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+76)) = uint8(ci)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
i:
	dt = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = dt
	aU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = aV
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	*(*uint8)(unsafe.Add(a, uint32(f)+72)) = uint8(cj)
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	V = b + 20
	if V == aU {
		goto B
	}
	ck = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(ck)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = V
j:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = cl
	du = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(f)+112)) = du
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	Fn24872(m, z)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 0 < aY {
		goto C
	}
D:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if cq != 0 {
		goto E
	}
F:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if 0 < a3 {
		goto G
	}
H:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+76)))
	if cy != 0 {
		goto I
	}
J:
	m.G0 = b + 240
	cB = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < cB {
		goto k
	}
	Fn23428(m, c+8, c+144, l3)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	Fn23606(m, c+76, c+8, l3)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	Fn23429(m, l2+336, c+76)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	cF = Fn23435(m, c+76)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(c)+60))
	Fn24872(m, cH)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < a8 {
		goto K
	}
L:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if cM != 0 {
		goto M
	}
N:
	be = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < be {
		goto k
	}
	Fn23862(m, c+88|4, l1, l2, be)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
k:
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+196))
	Fn24872(m, cQ)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+148))
	if 0 < bf {
		goto O
	}
P:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+160)))
	if cV != 0 {
		goto Q
	}
R:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 < bl {
		goto S
	}
T:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if c3 == 0 {
		goto f
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+96))
	Fn25407(m, c4)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
f:
	m.G0 = c + 208
	return
a:
	return
b:
	C = B
	goto c
U:
	df = *(*float64)(unsafe.Add(a, uint32(g)+168))
	dg = *(*float64)(unsafe.Add(a, uint32(g)+152))
	dh = *(*float64)(unsafe.Add(a, uint32(g)+160))
	di = *(*float64)(unsafe.Add(a, uint32(g)+176))
	ai = base.F64_sub(base.F64_mul(base.F64_add(r, df), base.F64_div(dg, dh)), di)
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(g)+184)))
	if bH != 1 {
		B = ai
		goto b
	}
	if base.F64_eq(ai, float64(0)) != 0 {
		goto V
	}
	B = base.F64_div(float64(1), ai)
	goto b
p:
	bE = *(*int32)(unsafe.Add(a, uint32(g)+148))
	if bE == 0 {
		goto U
	}
	c7 = *(*float64)(unsafe.Add(a, uint32(g)+152))
	c8 = *(*float64)(unsafe.Add(a, uint32(g)+160))
	q = base.F64_div(base.F64_mul(r, c7), c8)
	goto h
q:
	br = base.F64_neg(r)
	goto r
s:
	bt = float64(17)
	goto t
u:
	bG = Fn27948(m, ap, 8448661)
	a = m.M
	if bG != 0 {
		B = q
		goto b
	}
	if base.F64_lt(q, float64(0)) != 0 {
		goto W
	}
	A = q
X:
	if base.F64_ge(A, float64(55.8)) != 0 {
		B = float64(17)
		goto b
	}
	F = 18
	G = am
Y:
	u = int32(uint32(F+G) >> 1)
	db = *(*float64)(unsafe.Add(a, uint32(u<<3)+uint32(_consts[57])))
	if base.F64_lt(A, db) == 0 {
		goto Z
	}
	H = u
	I = G
aa:
	if I < H {
		F = H
		G = I
		goto Y
	}
ab:
	C = base.F64_convert_i32_u(u)
	goto c
W:
	A = base.F64_neg(q)
	goto X
Z:
	aq = u + 1
	dc = *(*float64)(unsafe.Add(a, uint32(aq<<3)+uint32(_consts[57])))
	if base.F64_gt(A, dc) == 0 {
		goto ab
	}
	H = F
	I = aq
	goto aa
V:
	C = math.Float64frombits(uint64(0x7ff0000000000000))
	goto c
v:
	as = bJ
	goto w
x:
	o = b + 208
	j = Fn26640(m, b+144, n+112)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = m.G0
	i = bL - 80
	m.G0 = i
	bM = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bM {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 23942360
	d = i + 16
	bN = 8
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(bN)
	*(*int32)(unsafe.Add(a, uint32(d))) = 24307284
	J = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if J == 0 {
		goto ad
	}
	v = Fn26892(m, J)
	a = m.M
	au = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if v <= 1023 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = v
	av = au | -32
af:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = J
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(av)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = v + 1
ag:
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	aw = 1
	ax = bP & aw
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if ay&aw != 0 {
		goto ah
	}
	if ax != 0 {
		goto ai
	}
	K = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	L = base.I32_extend16_s(ay)
	if L < K {
		goto aj
	}
	k = L >> 5
ak:
	bR = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if L&2 != 0 {
		goto al
	}
	N = bR
am:
	az = 0
	if az < k {
		goto an
	}
	O = az
ao:
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	if aA&1 != 0 {
		goto ap
	}
	bS = *(*int32)(unsafe.Add(a, uint32(j)+8))
	P = base.I32_extend16_s(aA)
	if P < 0 {
		goto aq
	}
	w = P >> 5
ar:
	if K < w {
		goto as
	}
	Q = w
at:
	aB = w - Q
	if k < aB {
		goto au
	}
	aC = aB
av:
	aD = 0
	if aD <= k {
		goto aw
	}
	s = aD
ax:
	if N == 0 {
		goto ay
	}
	bT = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aE = k & (k >> 31) << 1
	R = N + aE
	if O < 0 {
		goto az
	}
	aF = O
aA:
	if aF != s {
		goto aB
	}
	aG = 1
	if s == 0 {
		S = aG
		goto l
	}
	if P&2 != 0 {
		goto aC
	}
	aH = bT
aD:
	aI = Q<<1 + aH
	if aI == R {
		S = aG
		goto l
	}
	bV = Fn26903(m, aI, R, s)
	a = m.M
	S = base.B2i32(bV == 0)
l:
	x = S
e:
	aJ = base.B2i32(x == 0)
aE:
	bW = Fn26647(m, d)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = bY
	if aJ != 0 {
		goto m
	}
	p = i + 16
	T = 0
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(p))) = j
	bZ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aK = int32(*(*int16)(unsafe.Add(a, uint32(j)+4)))
	*(*uint8)(unsafe.Add(a, uint32(p)+12)) = uint8(T)
	if aK < T {
		goto aF
	}
	aL = aK >> 5
aG:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aL
	b0 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = b0 + 20
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = aM
	*(*int32)(unsafe.Add(a, uint32(o))) = aM
	Fn23823(m, p, o, l3)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
n:
	m.G0 = i + 80
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = b5
	dj = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(h))) = dl
	b6 = Fn26647(m, j)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto d
ac:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = at
	*(*int32)(unsafe.Add(a, uint32(o))) = at
	goto n
ad:
	bO = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(bO)
	goto ag
ae:
	av = au&31 | v<<5
	goto af
m:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = aN
	*(*int32)(unsafe.Add(a, uint32(o))) = aN
	*(*int32)(unsafe.Add(a, uint32(l3))) = 3
	goto n
ai:
	b2 = Fn26647(m, d)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b4
	goto m
ah:
	aJ = base.B2i32(ax == 0)
	goto aE
aj:
	k = bQ
	goto ak
al:
	N = i + 22
	goto am
an:
	O = k
	goto ao
ap:
	x = 0
	goto e
aq:
	w = bS
	goto ar
as:
	Q = K
	goto at
au:
	aC = k
	goto av
aw:
	s = aC
	goto ax
ay:
	x = base.B2i32(s == 0)
	goto e
az:
	bU = Fn26892(m, R+aE)
	a = m.M
	aF = bU
	goto aA
aB:
	x = 0
	goto e
aC:
	aH = j + 6
	goto aD
aF:
	aL = bZ
	goto aG
y:
	dm = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(e))) = dp
	goto z
A:
	aS = c + 108
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aS
	aT = aR << 2
	if aT == 0 {
		goto i
	}
	base.MemoryCopy(m, aS, U, aT)
	goto i
B:
	aW = c + 164
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = aW
	aX = aV << 2
	if aX == 0 {
		goto j
	}
	base.MemoryCopy(m, aW, V, aX)
	goto j
C:
	aZ = 0
	W = z
	a0 = aY
aH:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(cn+W)))
	if a1 != 0 {
		goto aI
	}
	X = a0
aJ:
	a2 = aZ + 1
	if a2 < X {
		aZ = a2
		W = W + 4
		a0 = X
		goto aH
	}
	goto D
aI:
	Fn24872(m, a1)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	X = cp
	goto aJ
E:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn25407(m, cr)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto F
G:
	a4 = 0
	Y = a4
	a5 = a3
	a6 = a4
aK:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Z = *(*int32)(unsafe.Add(a, uint32(ct+Y)))
	if Z != 0 {
		goto aL
	}
	aa = a5
aM:
	a7 = a6 + 1
	if a7 < aa {
		Y = Y + 4
		a5 = aa
		a6 = a7
		goto aK
	}
	goto H
aL:
	cu = *(*int32)(unsafe.Add(a, uint32(Z)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	m.T0[cv].(func(*base.Module, int32))(m, Z)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aa = cx
	goto aM
I:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn25407(m, cz)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto J
K:
	a9 = 0
	ab = a9
	ba = a8
	bb = a9
aN:
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(cJ+ab)))
	if bc != 0 {
		goto aO
	}
	ac = ba
aP:
	bd = bb + 1
	if bd < ac {
		ab = ab + 4
		ba = ac
		bb = bd
		goto aN
	}
	goto L
aO:
	Fn24872(m, bc)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ac = cL
	goto aP
M:
	cN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Fn25407(m, cN)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto N
O:
	bg = 0
	ad = bg
	bh = bf
	bi = bg
aQ:
	cS = *(*int32)(unsafe.Add(a, uint32(c)+152))
	bj = *(*int32)(unsafe.Add(a, uint32(cS+ad)))
	if bj != 0 {
		goto aR
	}
	ae = bh
aS:
	bk = bi + 1
	if bk < ae {
		ad = ad + 4
		bh = ae
		bi = bk
		goto aQ
	}
	goto P
aR:
	Fn24872(m, bj)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(c)+148))
	ae = cU
	goto aS
Q:
	cW = *(*int32)(unsafe.Add(a, uint32(c)+152))
	Fn25407(m, cW)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto R
S:
	bm = 0
	af = bm
	bn = bm
	bo = bl
aT:
	cY = *(*int32)(unsafe.Add(a, uint32(c)+96))
	ag = *(*int32)(unsafe.Add(a, uint32(cY+af)))
	if ag != 0 {
		goto aU
	}
	ah = bo
aV:
	bp = bn + 1
	if bp < ah {
		af = af + 4
		bn = bp
		bo = ah
		goto aT
	}
	goto T
aU:
	cZ = *(*int32)(unsafe.Add(a, uint32(ag)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	m.T0[c0].(func(*base.Module, int32))(m, ag)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	ah = c2
	goto aV
}
func Fn24077(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, az, b, aA, aB, aC, aD, aE, c, aF, t, aG, p, G, H, aH int32
	var aI, aJ, aK, d, aL, u, aM, q, I, J, aN, aO, aP, aQ, K, L int32
	var aR, N, aS, O, P, aT, aU, aV, aW, aX, e, Q, aY, r, aZ, R int32
	var S, T, i, a0, U, g, j, v, a1, k, w, l, a2, V, a3, W int32
	var x, X, a4, a5, Y, a6, n, Z, a7, aa, a8, ab, a9, y, ba, ac int32
	var ad, ae, bb, af, ag, bc, bd, be, bf, s, ah, bg, bh, bi, bj, ai int32
	var bk, z, aj, bl, ak, A, al, bm, bn, am, bo, bp, bq, br, bs, B int32
	var bt, bu, bv, bw, an, bx, by, o, bz, bA, bB, f, ao, bC, bD, bE int32
	var bF, ap, bG, bH, aq, bI, bJ, bK, bL, bM, bN, bO, ar, bP, as, bQ int32
	var bR, bS, bT, bU, bV, bW, bX, at, bY, bZ, b0, au, b1, C, h, b2 int32
	var b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci int32
	var cj, ck int32
	var cl, cm, cn, co, cp, D, cq, cr, cs, ct, cu, E, av, aw int64
	var ax, cv, ay, cw, cx float64
	_, _, _, _, _, _, _, _, _, _ = aD, aI, aO, bE, bK, bN, bW, cf, ch, cj
	F = 0
	az = m.G0
	b = az - 288
	m.G0 = b
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aA <= F {
		goto j
	}
k:
	m.G0 = b + 288
	return
j:
	Fn24062(m, l0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+228)) = uint16(aC)
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 24307284
	aD = Fn26653(m, b+224, l0+4)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 23919922
	c = b + 96
	aF = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(aF)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24307284
	t = *(*int32)(unsafe.Add(a, uint32(b+92)))
	if t == 0 {
		goto l
	}
	p = Fn26892(m, t)
	a = m.M
	G = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if p <= 1023 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	H = G | -32
n:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = t
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(H)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p + 1
o:
	Fn26627(m, b+160, b+224, c)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = Fn26647(m, c)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 23919934
	d = b + 24
	aL = 8
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(aL)
	*(*int32)(unsafe.Add(a, uint32(d))) = 24307284
	u = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if u == 0 {
		goto p
	}
	q = Fn26892(m, u)
	a = m.M
	I = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if q <= 1023 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	J = I | -32
r:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = u
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(J)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q + 1
s:
	Fn26627(m, b+96, b+224, d)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = Fn26647(m, d)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b))) = aQ
	K = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(K)))
	N = Fn25405(m, 76)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if N == 0 {
		goto t
	}
	if L != 0 {
		goto u
	}
	O = b + 160
v:
	P = 1000
	aT = Fn24881(m, N, O, aR*P, L*P)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = aT
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+72)))
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+70)))
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+68)))
	e = base.I32_extend16_s(aV + (aW + aX))
	if e <= 0 {
		goto d
	}
	Q = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+128)) = uint16(Q)
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	r = Q
w:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aY+r&65535))))
	if aZ == 0 {
		goto x
	}
	T = 65535
	if r&T == e&T {
		goto d
	}
	i = Fn25405(m, e<<3)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if i == 0 {
		goto y
	}
	U = int32(*(*int16)(unsafe.Add(a, uint32(l0)+88)))
	if 0 < U {
		goto z
	}
A:
	Fn25407(m, i)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	bi = int32(*(*int16)(unsafe.Add(a, uint32(l0)+128)))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(bh+bi))))
	ai = Fn25405(m, 24)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if ai == 0 {
		goto B
	}
	z = int32(*(*int16)(unsafe.Add(a, uint32(l0)+128)))
	aj = int32(*(*int16)(unsafe.Add(a, uint32(l0)+68)))
	if z < aj {
		goto C
	}
	A = base.I32_extend16_s(z - aj)
	al = int32(*(*int16)(unsafe.Add(a, uint32(l0)+70)))
	if A < al {
		goto D
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	am = bn + base.I32_extend16_s(A-al)<<3
	ct = int64(*(*uint32)(unsafe.Add(a, uint32(am))))
	cu = int64(*(*uint32)(unsafe.Add(a, uint32(am+4))))
	E = ct<<32 | cu
f:
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	bq = *(*int32)(unsafe.Add(a, uint32(bp+bj<<2)))
	br = Fn24913(m, ai, base.F64_mul(base.F64_convert_i64_s(E), float64(1000)), bo, bq)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = br
d:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if B == 0 {
		goto c
	}
	ay = *(*float64)(unsafe.Add(a, uint32(l0)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = ay
	bt = *(*int32)(unsafe.Add(a, uint32(B)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+36))
	bv = m.T0[bu].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	bx = *(*int32)(unsafe.Add(a, uint32(an)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+48))
	o = m.T0[by].(func(*base.Module, int32) int32)(m, an)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = o
	if bv != 0 {
		goto E
	}
	if o == 0 {
		goto F
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	bN = Fn26653(m, b+224, bM+4)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	ar = Fn25405(m, 344)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if ar == 0 {
		goto G
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	bQ = *(*int32)(unsafe.Add(a, uint32(as)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+32))
	bS = m.T0[bR].(func(*base.Module, int32) int32)(m, as)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = Fn24900(m, ar, b+224, bS, 0, b+8, 1, 2)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	at = bU
H:
	if 0 < e {
		goto I
	}
J:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	C = b1
K:
	h = Fn25405(m, 24)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if h == 0 {
		goto L
	}
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = aw
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = aw
	*(*int32)(unsafe.Add(a, uint32(h))) = 23941220
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = h
	cx = *(*float64)(unsafe.Add(a, uint32(b)+8))
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = cx
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	b4 = *(*int32)(unsafe.Add(a, uint32(C)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	b6 = m.T0[b5].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	Fn24920(m, b3, b6)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	Fn24921(m, b9, at)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
c:
	cf = Fn26647(m, b+96)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = Fn26647(m, b+160)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	cj = Fn26647(m, b+224)
	a = m.M
	ck = m.ExcPending
	if ck == 0 {
		goto k
	}
a:
	return
l:
	aG = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(aG)
	goto o
m:
	H = G&31 | p<<5
	goto n
p:
	aM = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(aM)
	goto s
q:
	J = I&31 | q<<5
	goto r
b:
	Fn24062(m, l0)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto c
t:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 0
	goto b
u:
	O = b + 96
	goto v
B:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 0
	goto b
M:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	*(*int32)(unsafe.Add(a, uint32(cd+g<<2))) = 0
	goto b
N:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	Fn24062(m, l0)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	Fn25407(m, i)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto c
y:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto b
x:
	R = r + 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+128)) = uint16(R)
	S = base.I32_extend16_s(R)
	if S < e {
		r = S
		goto w
	}
	goto d
z:
	g = F
	j = U
O:
	v = int32(*(*int16)(unsafe.Add(a, uint32(l0)+128)))
	if e <= v {
		s = j
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	k = v
	w = v << 3
	l = 0
P:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(k+a1))))
	if g != a2 {
		n = l
		goto h
	}
	V = int32(*(*int16)(unsafe.Add(a, uint32(l0)+68)))
	if k < V {
		goto Q
	}
	x = base.I32_extend16_s(k - V)
	X = int32(*(*int16)(unsafe.Add(a, uint32(l0)+70)))
	if x < X {
		goto R
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	Y = a5 + base.I32_extend16_s(x-X)<<3
	co = int64(*(*uint32)(unsafe.Add(a, uint32(Y))))
	cp = int64(*(*uint32)(unsafe.Add(a, uint32(Y+4))))
	D = co<<32 | cp
i:
	ax = base.F64_mul(base.F64_convert_i64_s(D), float64(1000))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if a6 != 0 {
		goto S
	}
T:
	*(*float64)(unsafe.Add(a, uint32(i+l<<3))) = ax
	n = l + 1
h:
	Z = k + 1
	if Z < e {
		k = Z
		w = w + 8
		l = n
		goto P
	}
	if n <= 0 {
		s = j
		goto g
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	aa = a7 + g<<3
	a8 = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if a9 != 0 {
		goto e
	}
	*(*uint16)(unsafe.Add(a, uint32(l0)+140)) = uint16(j)
	y = Fn25405(m, base.I32_extend16_s(j)<<2)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = y
	if y == 0 {
		goto N
	}
	ac = int32(*(*int16)(unsafe.Add(a, uint32(l0)+140)))
	if ac <= 0 {
		goto e
	}
	ad = ac << 2
	if ad == 0 {
		goto e
	}
	base.MemoryFill(m, y, int32(0), ad)
e:
	ae = Fn25405(m, 344)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ae == 0 {
		goto M
	}
	if ab != 0 {
		goto U
	}
	af = b + 160
V:
	ag = 1000
	bc = Fn24900(m, ae, af, a8*ag, ab*ag, i, n, 2)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	*(*int32)(unsafe.Add(a, uint32(be+g<<2))) = bc
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+88)))
	s = bf
g:
	ah = g + 1
	if ah < base.I32_extend16_s(s) {
		g = ah
		j = s
		goto O
	}
	goto A
Q:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	W = a3 + w
	cl = int64(*(*uint32)(unsafe.Add(a, uint32(W))))
	cm = int64(*(*uint32)(unsafe.Add(a, uint32(W+4))))
	D = cl<<32 | cm
	goto i
R:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	cn = int64(*(*int32)(unsafe.Add(a, uint32(a4+x<<2))))
	D = cn
	goto i
S:
	cv = *(*float64)(unsafe.Add(a, uint32(l0)+104))
	if base.F64_le(ax, cv) == 0 {
		n = l
		goto h
	}
	goto T
U:
	af = b + 96
	goto V
C:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	ak = bl + z<<3
	cq = int64(*(*uint32)(unsafe.Add(a, uint32(ak))))
	cr = int64(*(*uint32)(unsafe.Add(a, uint32(ak+4))))
	E = cq<<32 | cr
	goto f
D:
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	cs = int64(*(*int32)(unsafe.Add(a, uint32(bm+A<<2))))
	E = cs
	goto f
G:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto b
W:
	cw = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = cw
	bW = Fn24915(m, f)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	at = aq
	goto H
E:
	if o == 0 {
		goto X
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bB = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+116)) = uint8(bB)
	*(*int32)(unsafe.Add(a, uint32(o)+92)) = bA
	f = b + 24
	av = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = av
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = av
	*(*int32)(unsafe.Add(a, uint32(f))) = 23941220
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	bC = *(*int32)(unsafe.Add(a, uint32(ao)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+56))
	bE = m.T0[bD].(func(*base.Module, int32, float64, int32, int32) int32)(m, ao, ay, 0, f)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bG = *(*int32)(unsafe.Add(a, uint32(ap)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	aq = m.T0[bH].(func(*base.Module, int32) int32)(m, ap)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if aq != 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	Fn24062(m, l0)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = Fn24915(m, f)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto c
X:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto b
F:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto b
I:
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(bZ+e-1))))
	au = *(*int32)(unsafe.Add(a, uint32(bY+b0<<2)))
	if au != 0 {
		C = au
		goto K
	}
	goto J
L:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = 0
	goto b
}
func Fn24523(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var g, aH, b, Q, aI, R, S, z, T, A, U, aJ, V, W, aK, aL int32
	var X, s, B, C, aM, aN, Y, Z, t, u, aa, ab, ac, aO, aP, ad int32
	var aQ, aR, ae, h, i, l, n, o, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var af, D, E, a0, a1, a2, a3, ag, c, f, j, d, e, r, F, a4 int32
	var a5, ah, G, ai, a6, aj, a7, ak, a8, H, a9, p, al, I, J, ba int32
	var am, v, K, L, an, ao, bb, bc, bd, be, bf, bg, ap, q, N, w int32
	var aq, ar, as, at, au, av, aw, bh, bi, bj, bk, bl, bm, x, ax, bn int32
	var ay, bo, az, aA, aB, aC, bp, y, aD, bq, br, O, bs, P, bt, bu int32
	var bv, bw, bx, by, bz, k int32
	var aE, aF, aG int64
	_, _, _, _, _, _ = bd, bf, bj, bl, bw, by
	g = 0
	aH = m.G0
	b = aH - 960
	m.G0 = b
	if base.B2i32(l1 == l3)&base.B2i32(l2 == l4) != 0 {
		k = g
		goto b
	}
	if l2 < 0 {
		goto h
	}
	if l2 != 0 {
		goto i
	}
j:
	if l4 == l2 {
		k = g
		goto b
	}
	t = l2
e:
	u = 1
	aa = l3 + l4<<(uint(u)%32)
	ab = l1 + l2<<(uint(u)%32)
	ac = l0 + 8
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+16)))
	ad = int32(uint32(aP)>>(uint(u)%32)) & u
	if t != 0 {
		h = t
		i = ad
		l = ac
		n = ab
		o = aa
		goto f
	}
	c = 0
	f = ad
	j = ac
	d = ab
	e = aa
c:
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	F = *(*int32)(unsafe.Add(a, uint32(r)+52))
	if F < 0 {
		p = r
		goto d
	}
	if l2 != c {
		goto k
	}
l:
	if l4 != c {
		goto m
	}
n:
	ah = r + 56
	G = c << 1
	ai = l1 + G
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(a6)+52))
	if 0 <= l2 {
		goto o
	}
	ak = -1
	a8 = Fn24300(m, aj, ah, F, ai, ak, l3+G, ak)
	a = m.M
	H = a8
p:
	if H != -2 {
		x = H
		goto g
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(j)))
	p = a9
d:
	al = 1
	I = c << (uint(al) % 32)
	J = l1 + I
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if ba&al == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+860)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+856)) = l1
	*(*uint8)(unsafe.Add(a, uint32(b)+852)) = uint8(f)
	ap = -1
	*(*int32)(unsafe.Add(a, uint32(b)+848)) = ap
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aF
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+512)) = uint8(q)
	N = 40
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+876)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = b + 520
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = w
	aq = 23942832
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = ar
	as = 24307284
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = as
	at = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+952)) = uint8(at)
	au = *(*int32)(unsafe.Add(a, uint32(w)+24))
	av = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+892)) = uint16(av)
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = e
	aw = l3 + I
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = l3
	*(*uint8)(unsafe.Add(a, uint32(b)+372)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aF
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + N
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar
	*(*uint8)(unsafe.Add(a, uint32(b)+472)) = uint8(at)
	*(*uint16)(unsafe.Add(a, uint32(b)+412)) = uint16(av)
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = l3
	*(*int32)(unsafe.Add(a, uint32(b))) = aq
	bh = Fn24496(m, b+480, b, p, l5)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = Fn25056(m, b)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = Fn25056(m, b+480)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	x = bh
g:
	if x != 0 {
		k = x
		goto b
	}
	ax = 0
	bn = *(*int32)(unsafe.Add(a, uint32(j)))
	ay = *(*int32)(unsafe.Add(a, uint32(bn)+16))
	if ay < 61440 {
		k = ax
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < bo {
		k = ax
		goto b
	}
	az = 1
	aA = c << (uint(az) % 32)
	aB = l3 + aA
	aC = l1 + aA
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = *(*int32)(unsafe.Add(a, uint32(bp)+24))
	if ay&az == 0 {
		goto r
	}
	O = Fn24525(m, b+480, y, aC, d)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	P = Fn24525(m, b, y, aB, e)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = Fn24524(m, y, O, P)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = 23934656
	bw = Fn26647(m, P+32)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = 23934656
	by = Fn26647(m, O+32)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	k = bu
b:
	m.G0 = b + 960
	return k
f:
	if l2 != h {
		goto s
	}
t:
	if l4 == h {
		goto u
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(l3+h<<1))))
	aY = Fn24180(m, aW, aX, i)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == 0 {
		c = h
		f = i
		j = l
		d = n
		e = o
		goto c
	}
v:
	if h < 2 {
		goto w
	}
	af = 1
	D = h<<(uint(af)%32) + l1 - 2
	E = h + af
x:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	a2 = Fn24180(m, a0, a1, i)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 == 0 {
		goto y
	}
	ag = E - 1
	if 3 <= ag {
		D = D - 2
		E = ag
		goto x
	}
	c = 0
	f = i
	j = l
	d = n
	e = o
	goto c
z:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+16)))
	ae = 1
	c = g
	f = int32(uint32(aR)>>(uint(ae)%32)) & ae
	j = l0 + 8
	d = g
	e = g
	goto c
h:
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(l3))))
	if Q != aI {
		goto z
	}
	R = 2
	S = g
	z = l3 + R
	T = Q
	A = l1 + R
A:
	if T&65535 == 0 {
		k = g
		goto b
	}
	U = S + 1
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	W = 2
	if V == aJ {
		S = U
		z = z + W
		T = V
		A = A + W
		goto A
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+16)))
	X = 1
	h = U
	i = int32(uint32(aL)>>(uint(X)%32)) & X
	l = l0 + 8
	n = 0
	o = g
	goto f
i:
	s = g
	B = l1
	C = l3
B:
	if l4 == s {
		goto C
	}
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if aM != aN {
		t = s
		goto e
	}
	Y = 2
	Z = s + 1
	if l2 != Z {
		s = Z
		B = B + Y
		C = C + Y
		goto B
	}
	goto j
C:
	t = l4
	goto e
s:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(l1+h<<1))))
	aU = Fn24180(m, aS, aT, i)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU != 0 {
		goto v
	}
	goto t
a:
	return 0
u:
	c = l4
	f = i
	j = l
	d = n
	e = o
	goto c
w:
	c = 0
	f = i
	j = l
	d = n
	e = o
	goto c
y:
	c = E - 2
	f = i
	j = l
	d = n
	e = o
	goto c
k:
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(l1+c<<1))))
	if 383 < uint32(a4) {
		p = r
		goto d
	}
	goto l
m:
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(l3+c<<1))))
	if 383 < uint32(a5) {
		p = r
		goto d
	}
	goto n
o:
	a7 = Fn24300(m, aj, ah, F, ai, l2-c, l3+G, l4-c)
	a = m.M
	H = a7
	goto p
q:
	*(*uint8)(unsafe.Add(a, uint32(b)+852)) = uint8(f)
	am = -1
	*(*int32)(unsafe.Add(a, uint32(b)+848)) = am
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aE
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+512)) = uint8(v)
	K = 40
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+860)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+856)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = b + 520
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = L
	an = 23942760
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = ao
	*(*uint8)(unsafe.Add(a, uint32(b)+372)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aE
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + K
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = l3 + I
	bb = Fn24496(m, b+480, b, p, l5)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = Fn24171(m, b)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = Fn24171(m, b+480)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	x = bb
	goto g
r:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = aC
	aD = 23934524
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = aD
	aG = 4294967295
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aB
	*(*int32)(unsafe.Add(a, uint32(b))) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aG
	bq = Fn24524(m, y, b+480, b)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	k = bq
	goto b
}
func Fn24572(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var O, b, P, Q, r, R, S, T, s, U, V, W, t, X, Y, Z int32
	var p, u, aa, ab, ac, ad, ae, af, ag, ah, x, y, z, k, ai, i int32
	var aj, ak, al, am, c, an, ao, ap, aq, ar, d, as, at, au, av, aw int32
	var e, ax, ay, az, aA, aB, l, A, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, B, aP, aQ, aR, aS, aT, aU, v, aV, aW, aX int32
	var aY, aZ, a0, a1, a2, a3, C, D, E, n, a4, j, a5, a6, a7, a8 int32
	var f, a9, ba, bb, bc, bd, g, be, bf, bg, bh, bi, h, bj, bk, bl int32
	var bm, bn, o, F, bo, G, bp, bq, br, bs, bt, bu, bv, bw, bx, by int32
	var bz, bA, bB, w, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, q int32
	var bN, H, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1 int32
	var b2, b3, I, b4, b5, b6, b7, b8, J, b9, ca, cb, cc, cd, ce, cf int32
	var cg, ch, ci, cj, ck, cl, cm, K, cn, co, cp, cq, cr, cs, L, ct int32
	var cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE int32
	var N, cF int64
	var cG, cH, cI, cJ float64
	_, _, _, _, _, _, _, _, _, _, _, _ = af, aR, aT, a2, by, bA, bL, bY, b0, ch, cj, cD
	O = m.G0
	b = O - 224
	m.G0 = b
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < P {
		goto g
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+116)))
	if Q != 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if r != 0 {
		goto j
	}
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if s != 0 {
		goto l
	}
m:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if t != 0 {
		goto n
	}
o:
	p = l0 + 120
	u = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if u != 0 {
		goto p
	}
q:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(p))) = N
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+116)) = uint8(ad)
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = N
	ae = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+164)) = uint16(ae)
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 24307284
	af = Fn26653(m, b+160, l0+4)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+100)))
	if ah != 0 {
		goto r
	}
	L = Fn25405(m, 76)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if L == 0 {
		goto s
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l0)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+32))
	cw = m.T0[cv].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	cy = Fn24881(m, L, b+160, cw, 0)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = cy
h:
	cA = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+116)) = uint8(cA)
b:
	cD = Fn26647(m, b+160)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
g:
	m.G0 = b + 224
	return
j:
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	m.T0[S].(func(*base.Module, int32))(m, r)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		goto k
	}
a:
	return
l:
	U = *(*int32)(unsafe.Add(a, uint32(s)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+4))
	m.T0[V].(func(*base.Module, int32))(m, s)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto m
n:
	X = *(*int32)(unsafe.Add(a, uint32(t)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	m.T0[Y].(func(*base.Module, int32))(m, t)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto o
p:
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	m.T0[ab].(func(*base.Module, int32))(m, u)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto q
s:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 0
	Fn24558(m, l0)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	Fn24558(m, l0)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 27
	goto b
r:
	x = 2
	y = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if y == x {
		goto u
	}
	z = 0
v:
	if y == 1 {
		goto w
	}
	k = z
x:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	switch ai - 1 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto B
	default:
		goto t
	}
u:
	z = x
	goto v
w:
	k = 1
	goto x
e:
	A = Fn25405(m, 88)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if A == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 23935384
	aD = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(aD)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24307284
	cF = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cF
	Fn26687(m, b+16, b+8)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Fn26627(m, b+80, b+160, b+16)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+32))
	aI = m.T0[aH].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+52))
	aM = m.T0[aL].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	B = *(*int32)(unsafe.Add(a, _consts[59]))
	aP = Fn24888(m, A, b+80, aI, aM, l, aO, B)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = aP
	aR = Fn26647(m, b+80)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = Fn26647(m, b+16)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if v != 0 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	Fn24558(m, l0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto b
B:
	e = Fn25405(m, 32)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	ay = int32(*(*int8)(unsafe.Add(a, uint32(l0)+68)))
	az = int32(*(*int8)(unsafe.Add(a, uint32(l0)+69)))
	aA = int32(*(*int8)(unsafe.Add(a, uint32(l0)+70)))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aB
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(e))) = 23919604
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 3
	l = e
	goto e
A:
	d = Fn25405(m, 32)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	at = int32(*(*int8)(unsafe.Add(a, uint32(l0)+68)))
	au = int32(*(*int8)(unsafe.Add(a, uint32(l0)+69)))
	av = int32(*(*int8)(unsafe.Add(a, uint32(l0)+70)))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aw
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(d))) = 23919604
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 2
	l = d
	goto e
z:
	c = Fn25405(m, 32)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	ao = int32(*(*int8)(unsafe.Add(a, uint32(l0)+68)))
	ap = int32(*(*int8)(unsafe.Add(a, uint32(l0)+69)))
	aq = int32(*(*int8)(unsafe.Add(a, uint32(l0)+70)))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ar
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(c))) = 23919604
	l = c
	goto e
y:
	i = Fn25405(m, 32)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if i == 0 {
		goto d
	}
	ak = int32(*(*int8)(unsafe.Add(a, uint32(l0)+68)))
	al = int32(*(*int8)(unsafe.Add(a, uint32(l0)+69)))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = am
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(i))) = 23919604
	l = i
	goto e
D:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+32))
	aY = m.T0[aX].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(v)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+28))
	a2 = m.T0[a1].(func(*base.Module, int32, int32, int32, int32) int32)(m, v, aY, 0, b+144)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	C = 2
	D = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if D == C {
		goto F
	}
	E = 0
G:
	if D == 1 {
		goto H
	}
	n = E
I:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	switch a4 - 1 {
	case 0:
		goto J
	case 1:
		goto K
	case 2:
		goto L
	case 3:
		goto M
	default:
		o = l
	}
f:
	F = Fn25405(m, 88)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if F == 0 {
		goto N
	}
	G = Fn23655(m, b+16, 23935396)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	Fn26627(m, b+80, b+160, G)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+32))
	bt = m.T0[bs].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	bw = Fn24888(m, F, b+80, bt, 0, o, bv, B)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = bw
	by = Fn26647(m, b+80)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = Fn26647(m, G)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if w != 0 {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	Fn24558(m, l0)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto b
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = 0
	goto E
F:
	E = C
	goto G
H:
	n = 1
	goto I
M:
	h = Fn25405(m, 32)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if h == 0 {
		goto c
	}
	bk = int32(*(*int8)(unsafe.Add(a, uint32(l0)+84)))
	bl = int32(*(*int8)(unsafe.Add(a, uint32(l0)+85)))
	bm = int32(*(*int8)(unsafe.Add(a, uint32(l0)+86)))
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = bn
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bm
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bl
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(h))) = 23919604
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 3
	o = h
	goto f
L:
	g = Fn25405(m, 32)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if g == 0 {
		goto c
	}
	bf = int32(*(*int8)(unsafe.Add(a, uint32(l0)+84)))
	bg = int32(*(*int8)(unsafe.Add(a, uint32(l0)+85)))
	bh = int32(*(*int8)(unsafe.Add(a, uint32(l0)+86)))
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = bi
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bh
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bg
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(g))) = 23919604
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 2
	o = g
	goto f
K:
	f = Fn25405(m, 32)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	ba = int32(*(*int8)(unsafe.Add(a, uint32(l0)+84)))
	bb = int32(*(*int8)(unsafe.Add(a, uint32(l0)+85)))
	bc = int32(*(*int8)(unsafe.Add(a, uint32(l0)+86)))
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = bd
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bb
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bc
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(f))) = 23919604
	o = f
	goto f
J:
	j = Fn25405(m, 32)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if j == 0 {
		goto c
	}
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(l0)+84)))
	a7 = int32(*(*int8)(unsafe.Add(a, uint32(l0)+85)))
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = a8
	*(*int64)(unsafe.Add(a, uint32(j)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(j))) = 23919604
	o = j
	goto f
O:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+32))
	bF = m.T0[bE].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+72))
	bJ = *(*int32)(unsafe.Add(a, uint32(w)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+28))
	bL = m.T0[bK].(func(*base.Module, int32, int32, int32, int32) int32)(m, w, bF, bI, b+152)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	cG = *(*float64)(unsafe.Add(a, uint32(b)+144))
	cH = *(*float64)(unsafe.Add(a, uint32(b)+152))
	q = Fn25405(m, 76)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if base.F64_gt(cG, cH) != 0 {
		goto Q
	}
	if q == 0 {
		goto R
	}
	J = Fn23655(m, b+16, 23935396)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	Fn26627(m, b+80, b+160, J)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l0)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+32))
	cd = m.T0[cc].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cf = Fn24881(m, q, b+80, cd, 0)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = cf
	ch = Fn26647(m, b+80)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	cj = Fn26647(m, J)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if cl != 0 {
		goto S
	}
T:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	Fn24558(m, l0)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto b
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = 0
	goto P
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 0
	Fn24558(m, l0)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto b
Q:
	if q == 0 {
		goto U
	}
	H = Fn23655(m, b+16, 23935384)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	Fn26627(m, b+80, b+160, H)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+32))
	bS = m.T0[bR].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+72))
	bW = Fn24881(m, q, b+80, bS, bV)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = bW
	bY = Fn26647(m, b+80)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = Fn26647(m, H)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if b2 != 0 {
		goto V
	}
W:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	Fn24558(m, l0)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto b
V:
	I = Fn25405(m, 24)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if I == 0 {
		goto i
	}
	cI = *(*float64)(unsafe.Add(a, uint32(b)+152))
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	b7 = Fn24913(m, I, cI, b5, b6)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = b7
	goto h
U:
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	goto W
S:
	K = Fn25405(m, 24)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if K == 0 {
		goto i
	}
	cJ = *(*float64)(unsafe.Add(a, uint32(b)+144))
	co = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	cq = Fn24913(m, K, cJ, co, cp)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = cq
	goto h
R:
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	goto T
}
func Fn25090(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, bH, h, bI, au, P, bJ, v, w, bK, av, bL, aw, x, bM, Q int32
	var R, bN, ax, bO, S, bP, ay, az, aA, c, bQ, aB, aC, T, bR, y int32
	var z, bS, aD, bT, aE, A, bU, U, V, bV, aF, bW, W, bX, aG, aH int32
	var aI, d, aJ, aK, X, bY, B, C, bZ, aL, b0, aM, D, b1, Y, Z int32
	var b2, aN, b3, aa, b4, aO, aP, aQ, aR, b5, aS, aT, ab, b6, E, F int32
	var b7, aU, b8, aV, G, b9, ac, ad, ca, aW, cb, ae, cc, aX, aY, aZ int32
	var cd, ce, cf, cg, ch, ci, cj, ck, cl, l, f, cm, a0, j, cn, a1 int32
	var co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, g, cC int32
	var a2, k, cD, a3, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP int32
	var cQ, cR, t, cS, b, af, cT, a4, H, ag, cU, I, a5, cV, ah, J int32
	var ai, a6, a7, a8, K, cW, a9, ba, bb, L, bc, N, cX, cY, cZ, c0 int32
	var c1, c2, c3, bd, aj, c4, c5, c6, c7, n, c8, c9, da, db, be, ak int32
	var dc, dd, de, df, dg, dh, di, dj, bf, dk, bg, bh, dl, dm, e, dn int32
	var al, do, dp, dq, dr, ds, dt, du, dv, bi, dw, bj, bk, dx, dy, dz int32
	var bl, bm, dA, dB, dC, bn, bo, dD, bp, bq, dE, dF, dG, dH, dI, br int32
	var dJ, bs, bt, dK, dL, i, dM, am, an, dN, dO, dP, dQ, dR, dS, dT int32
	var dU, o, bu, bv, dV, ao, dW, dX, dY, dZ, d0, ap, bw, d1, bx, by int32
	var d2, d3, d4, d5, d6, d7, d8, d9, aq, bz, ea, bA, bB, eb, ec, ed int32
	var ee, ef, bC, ar, bD, bE, eg, eh, u, O, as, ei, ej, ek, el, em int32
	var en, eo, bF, q, bG, ep, eq, er, es, et, eu, ev, ew, ex, at, p int32
	var ey, ez, eA, eB, eC, eD, eE, eF, eG, r int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cd, cf, ch, cj, co, cq, cs, cv, cx, cz, cE, cG, cI, cL, cN, cP
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dc, di, dl, dx, dE, dK, dN, dP, dR, dT, dW, d5, ee, eg, ei, ek
	_, _, _, _, _, _, _, _, _ = em, ep, er, et, ev, ey, eA, eC, eE
	s = 0
	bH = m.G0
	h = bH - 16
	m.G0 = h
	bI = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	P = base.I32_extend16_s(au)
	if au&17 != 0 {
		v = s
		goto g
	}
	if P&2 != 0 {
		v = l0 + 6
		goto g
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = bJ
g:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if P < 0 {
		goto t
	}
	av = P >> 5
u:
	bL = Fn25707(m, v+w<<1, av-w)
	a = m.M
	aw = bL - v
	x = aw >> 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Q = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if Q < 0 {
		goto v
	}
	R = Q >> 5
w:
	if R != x {
		goto x
	}
	az = s
	aA = w
y:
	*(*int32)(unsafe.Add(a, uint32(l1))) = aA
	if az != 0 {
		d = s
		goto h
	}
	c = Fn25091(m, l0, l1)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	aB = 0
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	T = base.I32_extend16_s(aC)
	if aC&17 != 0 {
		y = aB
		goto i
	}
	if T&2 != 0 {
		y = l0 + 6
		goto i
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = bR
i:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if T < 0 {
		goto z
	}
	aD = T >> 5
A:
	bT = Fn25707(m, y+z<<1, aD-z)
	a = m.M
	aE = bT - y
	A = aE >> 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	U = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if U < 0 {
		goto B
	}
	V = U >> 5
C:
	if V != A {
		goto D
	}
	aH = aB
	aI = z
E:
	*(*int32)(unsafe.Add(a, uint32(l1))) = aI
	if aH != 0 {
		d = c
		goto h
	}
	if l2 != 0 {
		goto F
	}
	bu = 0
G:
	bv = Fn25092(m, c, bu)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	if bv != 0 {
		ao = bv
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	r = 0
b:
	m.G0 = h + 16
	return r
k:
	if p == 0 {
		r = at
		goto b
	}
	ey = Fn26647(m, p+196)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	eA = Fn26647(m, p+132)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	eC = Fn26647(m, p+68)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	eE = Fn26647(m, p+4)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	Fn24872(m, p)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	r = at
	goto b
l:
	ep = Fn26647(m, q+196)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	er = Fn26647(m, q+132)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	et = Fn26647(m, q+68)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	ev = Fn26647(m, q+4)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	Fn24872(m, q)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	at = bF
	p = bG
	goto k
e:
	ei = Fn26647(m, u+132)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	ek = Fn26647(m, u+68)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	em = Fn26647(m, as)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	Fn24872(m, u)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	if d == 0 {
		at = O
		p = l
		goto k
	}
	bF = O
	q = d
	bG = l
	goto l
m:
	eg = Fn26653(m, ar+132, bE+196)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	u = bC
	O = ar
	as = bD
	goto e
H:
	d7 = 40
	*(*uint16)(unsafe.Add(a, uint32(h)+12)) = uint16(d7)
	d8 = Fn26628(m, k+4, h+12, 0, 1)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	aq = g + 4
	bz = 0
	ea = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bA = int32(*(*int16)(unsafe.Add(a, uint32(g)+8)))
	if bA < bz {
		goto I
	}
	bB = bA >> 5
J:
	eb = Fn26686(m, d8, aq, bz, bB)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	ed = 41
	*(*uint16)(unsafe.Add(a, uint32(h)+14)) = uint16(ed)
	ee = Fn26628(m, eb, h+14, 0, 1)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	if l == 0 {
		u = g
		O = k
		as = aq
		goto e
	}
	bC = g
	ar = k
	bD = aq
	bE = l
	goto m
K:
	dY = 40
	*(*uint16)(unsafe.Add(a, uint32(h)+8)) = uint16(dY)
	dZ = Fn26628(m, j+4, h+8, 0, 1)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	ap = f + 4
	bw = 0
	d1 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bx = int32(*(*int16)(unsafe.Add(a, uint32(f)+8)))
	if bx < bw {
		goto L
	}
	by = bx >> 5
M:
	d2 = Fn26686(m, dZ, ap, bw, by)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	d4 = 41
	*(*uint16)(unsafe.Add(a, uint32(h)+10)) = uint16(d4)
	d5 = Fn26628(m, d2, h+10, 0, 1)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	if d == 0 {
		u = f
		O = j
		as = ap
		goto e
	}
	bC = f
	ar = j
	bD = ap
	bE = d
	goto m
j:
	dW = Fn26653(m, ao+132, c+196)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	bF = ao
	q = c
	bG = s
	goto l
F:
	t = 0
	cS = m.G0
	b = cS - 160
	m.G0 = b
	af = c + 4
	cT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a4 = int32(*(*int16)(unsafe.Add(a, uint32(c)+8)))
	if a4 < t {
		goto N
	}
	H = a4 >> 5
O:
	ag = 3
	cU = m.G0
	I = cU - 16
	m.G0 = I
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(af)+4)))
	if a5&1 != 0 {
		N = 255
		goto f
	}
	cV = *(*int32)(unsafe.Add(a, uint32(af)+8))
	ah = base.I32_extend16_s(a5)
	if ah < 0 {
		goto P
	}
	J = ah >> 5
Q:
	if t < J {
		goto R
	}
	ai = J
S:
	a6 = J - ai
	if H < a6 {
		goto T
	}
	a7 = a6
U:
	a8 = 0
	if a8 <= H {
		goto V
	}
	K = a8
W:
	cW = *(*int32)(unsafe.Add(a, uint32(af)+16))
	if ah&2 != 0 {
		goto X
	}
	a9 = cW
Y:
	ba = ai<<1 + a9
	bb = 23943282
	if ba != bb {
		goto Z
	}
	if K == ag {
		goto n
	}
	N = int32(uint32(K-ag)>>24) | 1
f:
	m.G0 = I + 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 23943282
	if base.I32_extend8_s(N) != 0 {
		o = t
		goto c
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < cX {
		o = t
		goto c
	}
	cY = *(*int32)(unsafe.Add(a, _consts[60]))
	if cY == 2 {
		goto o
	}
	cZ = Fn26496(m, 25705420)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	if cZ == 0 {
		goto o
	}
	Fn25093(m, l3)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, _consts[61])) = c2
	Fn26497(m, 25705420)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
aa:
	aj = 0
	c4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aj < c4 {
		o = aj
		goto c
	}
	Fn26494(m, 25705428)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, _consts[62]))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	n = Fn26376(m, c7, c+68)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, _consts[63]))
	Fn27779(m, c9)
	a = m.M
	if n == 0 {
		o = aj
		goto c
	}
	da = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+96)) = uint16(da)
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 24307284
	db = *(*int32)(unsafe.Add(a, uint32(c)+204))
	be = int32(*(*int16)(unsafe.Add(a, uint32(c)+200)))
	if be < 0 {
		goto ab
	}
	ak = be >> 5
ac:
	if ak != 0 {
		goto ad
	}
ae:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(c)+260)))
	if de != 0 {
		goto af
	}
ag:
	bf = 0
	dk = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bg = int32(*(*int16)(unsafe.Add(a, uint32(n)+4)))
	if bg < bf {
		goto ah
	}
	bh = bg >> 5
ai:
	dl = Fn26686(m, b+92, n, bf, bh)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 23943282
	e = b + 28
	dn = 8
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(dn)
	*(*int32)(unsafe.Add(a, uint32(e))) = 24307284
	al = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if al == 0 {
		goto aj
	}
	dp = int32(*(*uint16)(unsafe.Add(a, uint32(al+6))))
	if dp != 0 {
		goto ak
	}
	dr = 104
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = al
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(dr)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 4
p:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ds
	dt = 45
	*(*uint16)(unsafe.Add(a, uint32(b)+158)) = uint16(dt)
	du = Fn26628(m, e, b+158, 0, 1)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	bi = 0
	dw = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bj = int32(*(*int16)(unsafe.Add(a, uint32(n)+4)))
	if bj < bi {
		goto al
	}
	bk = bj >> 5
am:
	dx = Fn26686(m, du, n, bi, bk)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	dz = *(*int32)(unsafe.Add(a, uint32(c)+140))
	bl = int32(*(*int16)(unsafe.Add(a, uint32(c)+136)))
	if bl < 0 {
		goto an
	}
	bm = bl >> 5
ao:
	if bm != 0 {
		goto ap
	}
aq:
	i = Fn25405(m, 196)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	if i != 0 {
		goto ar
	}
as:
	dR = Fn26647(m, e)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	dT = Fn26647(m, b+92)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	o = i
c:
	m.G0 = b + 160
	if o != 0 {
		ao = o
		goto j
	}
	bu = 1
	goto G
q:
	if l2 == 0 {
		goto at
	}
	g = Fn25092(m, d, 0)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	a2 = 0
	k = Fn25092(m, l, a2)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if k != 0 {
		goto au
	}
	a3 = a2
av:
	if a3 != 0 {
		goto H
	}
	if g != 0 {
		goto aw
	}
ax:
	if k != 0 {
		goto ay
	}
az:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	r = 0
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = bI
	r = 0
	goto b
h:
	aJ = 0
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	X = base.I32_extend16_s(aK)
	if aK&17 != 0 {
		B = aJ
		goto r
	}
	if X&2 != 0 {
		B = l0 + 6
		goto r
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = bY
r:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if X < 0 {
		goto aA
	}
	aL = X >> 5
aB:
	b0 = Fn25707(m, B+C<<1, aL-C)
	a = m.M
	aM = b0 - B
	D = aM >> 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = D
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Y = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if Y < 0 {
		goto aC
	}
	Z = Y >> 5
aD:
	if Z != D {
		goto aE
	}
	aP = aJ
	aQ = C
aF:
	*(*int32)(unsafe.Add(a, uint32(l1))) = aQ
	if aP != 0 {
		l = s
		goto q
	}
	aR = Fn25091(m, l0, l1)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if aR != 0 {
		goto aG
	}
aH:
	if d == 0 {
		goto d
	}
	cd = Fn26647(m, d+196)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cf = Fn26647(m, d+132)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = Fn26647(m, d+68)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	cj = Fn26647(m, d+4)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	Fn24872(m, d)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto d
t:
	av = bK
	goto u
v:
	R = bM
	goto w
x:
	if uint32(x) < uint32(R) {
		goto aI
	}
	S = 65535
aJ:
	bP = base.B2i32(S == 40)
	if S == 40 {
		goto aK
	}
	ay = w
aL:
	az = bP
	aA = ay
	goto y
aI:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Q&2 != 0 {
		goto aM
	}
	ax = bN
aN:
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(ax+aw))))
	S = bO
	goto aJ
aM:
	ax = l0 + 6
	goto aN
aK:
	ay = x + 1
	goto aL
a:
	return 0
z:
	aD = bS
	goto A
B:
	V = bU
	goto C
D:
	if uint32(A) < uint32(V) {
		goto aO
	}
	W = 65535
aP:
	bX = base.B2i32(W == 40)
	if W == 40 {
		goto aQ
	}
	aG = z
aR:
	aH = bX
	aI = aG
	goto E
aO:
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if U&2 != 0 {
		goto aS
	}
	aF = bV
aT:
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(aF+aE))))
	W = bW
	goto aP
aS:
	aF = l0 + 6
	goto aT
aQ:
	aG = A + 1
	goto aR
aA:
	aL = bZ
	goto aB
aC:
	Z = b1
	goto aD
aE:
	if uint32(D) < uint32(Z) {
		goto aU
	}
	aa = 65535
aV:
	b4 = base.B2i32(aa == 41)
	if aa == 41 {
		goto aW
	}
	aO = C
aX:
	aP = b4
	aQ = aO
	goto aF
aU:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Y&2 != 0 {
		goto aY
	}
	aN = b2
aZ:
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(aN+aM))))
	aa = b3
	goto aV
aY:
	aN = l0 + 6
	goto aZ
aW:
	aO = D + 1
	goto aX
aG:
	aS = 0
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	ab = base.I32_extend16_s(aT)
	if aT&17 != 0 {
		E = aS
		goto s
	}
	if ab&2 != 0 {
		E = l0 + 6
		goto s
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = b6
s:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ab < 0 {
		goto a0
	}
	aU = ab >> 5
a1:
	b8 = Fn25707(m, E+F<<1, aU-F)
	a = m.M
	aV = b8 - E
	G = aV >> 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = G
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ac = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if ac < 0 {
		goto a2
	}
	ad = ac >> 5
a3:
	if ad != G {
		goto a4
	}
	aY = aS
	aZ = F
a5:
	*(*int32)(unsafe.Add(a, uint32(l1))) = aZ
	if aY != 0 {
		l = aR
		goto q
	}
	goto aH
a0:
	aU = b7
	goto a1
a2:
	ad = b9
	goto a3
a4:
	if uint32(G) < uint32(ad) {
		goto a6
	}
	ae = 65535
a7:
	cc = base.B2i32(ae == 41)
	if ae == 41 {
		goto a8
	}
	aX = F
a9:
	aY = cc
	aZ = aX
	goto a5
a6:
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ac&2 != 0 {
		goto ba
	}
	aW = ca
bb:
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(aW+aV))))
	ae = cb
	goto a7
ba:
	aW = l0 + 6
	goto bb
a8:
	aX = G + 1
	goto a9
at:
	f = Fn25092(m, l, 0)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	a0 = 0
	j = Fn25092(m, d, a0)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if j != 0 {
		goto bc
	}
	a1 = a0
bd:
	if a1 != 0 {
		goto K
	}
	if f != 0 {
		goto be
	}
bf:
	if j != 0 {
		goto bg
	}
bh:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	r = 0
	goto b
bc:
	a1 = f
	goto bd
be:
	co = Fn26647(m, f+132)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = Fn26647(m, f+68)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = Fn26647(m, f+4)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	Fn24872(m, f)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto bf
bg:
	cv = Fn26647(m, j+132)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	cx = Fn26647(m, j+68)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	cz = Fn26647(m, j+4)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	Fn24872(m, j)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto bh
au:
	a3 = g
	goto av
aw:
	cE = Fn26647(m, g+132)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	cG = Fn26647(m, g+68)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	cI = Fn26647(m, g+4)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	Fn24872(m, g)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto ax
ay:
	cL = Fn26647(m, k+132)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	cN = Fn26647(m, k+68)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	cP = Fn26647(m, k+4)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	Fn24872(m, k)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto az
N:
	H = cT
	goto O
P:
	J = cV
	goto Q
R:
	ai = t
	goto S
T:
	a7 = H
	goto U
V:
	K = a7
	goto W
n:
	N = 0
	goto f
X:
	a9 = c + 10
	goto Y
Z:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = L
	bc = Fn26873(m, ba, K, bb, ag, 65536, L, L, I+12)
	a = m.M
	if bc == L {
		goto n
	}
	N = int32(uint32(bc)>>24) | 1
	goto f
o:
	bd = *(*int32)(unsafe.Add(a, _consts[61]))
	if bd <= 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = bd
	o = 0
	goto c
ab:
	ak = db
	goto ac
ad:
	dc = Fn26686(m, b+92, c+196, 0, ak)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto ae
af:
	df = Fn26628(m, b+92, 23943282, 0, 3)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	dh = 45
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(dh)
	di = Fn26628(m, df, b+28, 0, 1)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 23943282
	goto ag
ah:
	bh = dk
	goto ai
aj:
	do = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(do)
	goto p
ak:
	dq = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(dq)
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 0
	goto p
al:
	bk = dw
	goto am
an:
	bm = dz
	goto ao
ap:
	dA = 47
	*(*uint16)(unsafe.Add(a, uint32(b)+158)) = uint16(dA)
	dB = Fn26628(m, b+92, b+158, 0, 1)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	bn = c + 132
	bo = 0
	dD = *(*int32)(unsafe.Add(a, uint32(c)+140))
	bp = int32(*(*int16)(unsafe.Add(a, uint32(c)+136)))
	if bp < bo {
		goto bi
	}
	bq = bp >> 5
bj:
	dE = Fn26686(m, dB, bn, bo, bq)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	dG = 47
	*(*uint16)(unsafe.Add(a, uint32(b)+158)) = uint16(dG)
	dH = Fn26628(m, e, b+158, 0, 1)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	br = 0
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+140))
	bs = int32(*(*int16)(unsafe.Add(a, uint32(c)+136)))
	if bs < br {
		goto bk
	}
	bt = bs >> 5
bl:
	dK = Fn26686(m, dH, bn, br, bt)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	goto aq
bi:
	bq = dD
	goto bj
bk:
	bt = dJ
	goto bl
ar:
	am = 2
	*(*uint16)(unsafe.Add(a, uint32(i)+136)) = uint16(am)
	*(*uint16)(unsafe.Add(a, uint32(i)+72)) = uint16(am)
	*(*uint16)(unsafe.Add(a, uint32(i)+8)) = uint16(am)
	an = 24307284
	*(*int32)(unsafe.Add(a, uint32(i)+132)) = an
	*(*int32)(unsafe.Add(a, uint32(i)+68)) = an
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = an
	dN = Fn26653(m, i+4, b+92)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	dP = Fn26653(m, i+68, e)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	goto as
L:
	by = d1
	goto M
I:
	bB = ea
	goto J
}
func Fn26003(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var a4, b, Y, Z, p, f, a5, c, v, I, a6, d, i, J, g, a7 int32
	var K, a8, L, aa, ab, ac, ad, N, j, ae, a9, ba, bb, af, q, bc int32
	var bd, O, be, ag, ah, bf, ai, bg, k, w, P, Q, bh, bi, R, bj int32
	var aj, ak, bk, x, al, bl, y, bm, bn, z, am, bo, an, S, ao, r int32
	var bp, bq, ap, A, br, aq, ar, bs, B, as, bt, at, bu, au, e, av int32
	var bv, bw, aw, T, ax, ay, az, s, aA, aB, aC, C, aD, bx, by, aE int32
	var U, h, aF, bz, bA, aG, bB, bC, aH, bD, bE, aI, bF, bG, aJ, bH int32
	var bI, bJ, bK, aK, bL, bM, aL, bN, bO, bP, aM, bQ, bR, bS, D, aN int32
	var aO, E, aP, aQ, bT, t, bU, aR, bV, bW, bX, F, bY, aS, bZ, b0 int32
	var b1, b2, b3, b4, b5, b6, aT, u, aU, b7, b8, b9, ca, aV, aW, cb int32
	var l, cc, G, aX, n, H, aY, V, aZ, W, cd, ce, cf, X, o, a0 int32
	var cg, a1, ch, ci, cj, a2, ck, cl, a3 int32
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+492))
	b = l0 + a4<<4 + 496
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+72))
	p = Z + l1
	f = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if f != 10 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	c = int32(*(*uint16)(unsafe.Add(a, uint32(a5+l1<<1))))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if uint32(v) <= uint32(I) {
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	d = v - 1
	i = v*24 - 48
	J = v + 3
u:
	g = i + a6
	a7 = *(*int32)(unsafe.Add(a, uint32(g+28)))
	if c != a7 {
		goto v
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(g+36))))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	L = a8 & 1
	if L == 0 {
		goto w
	}
	ab = 1
	if K&2 != 0 {
		N = ab
		j = ab
		goto l
	}
x:
	if K&3 == 0 {
		goto y
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g+40)))
	if ac == L {
		goto z
	}
	ad = ac
A:
	N = base.B2i32(d == I)
	j = ad
l:
	ae = g + 24
	a9 = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*uint8)(unsafe.Add(a, uint32(Z+a9))) = uint8(j)
	ba = *(*int32)(unsafe.Add(a, uint32(l0)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+72))
	*(*uint8)(unsafe.Add(a, uint32(bb+l1))) = uint8(j)
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	q = j & 255
	bc = m.G0
	m.G0 = bc - 32
	bd = m.G0
	if bd < 0 {
		goto B
	}
	O = d + 1
	be = *(*int32)(unsafe.Add(a, uint32(l0)+492))
	ag = l0 + be<<4 + 502
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(ag))))
	if uint32(ah) <= uint32(O) {
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	k = bg + O*24
	w = O
	P = ah
C:
	Q = k + 4
	bh = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 0 <= bh {
		x = P
		goto m
	}
	bi = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if af < bi {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	if R <= af {
		x = P
		goto m
	}
	bj = *(*int32)(unsafe.Add(a, uint32(k+16)))
	if bj == q {
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(ai+R))) = uint8(q)
	aj = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*uint8)(unsafe.Add(a, uint32(ai-aj))) = uint8(q)
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(Q))) = ak
	Fn26005(m, l0, w, R, q)
	a = m.M
	Fn26005(m, l0, w, ak-aj, q)
	a = m.M
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(ag))))
	x = bk
m:
	al = w + 1
	if uint32(al) < uint32(x&65535) {
		k = k + 24
		w = al
		P = x
		goto C
	}
c:
	bl = m.G0
	m.G0 = bl + 32
	if N != 0 {
		goto D
	}
	ao = d + 1
	*(*int32)(unsafe.Add(a, uint32(g+28))) = 0 - l1
	r = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if uint32(d) <= uint32(r) {
		goto n
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	bq = *(*int32)(unsafe.Add(a, uint32(g+24)))
	ap = d
	A = bp + i
E:
	br = *(*int32)(unsafe.Add(a, uint32(A)))
	if br != bq {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(A+4))) = 0
	aq = ap - 1
	if r < aq {
		ap = aq
		A = A - 24
		goto E
	}
n:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	if uint32(ar) <= uint32(ao) {
		e = r
		goto d
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	B = bs + i + 48
	as = ar
F:
	bt = *(*int32)(unsafe.Add(a, uint32(B)))
	if l1 <= bt {
		e = r
		goto d
	}
	at = B + 4
	bu = *(*int32)(unsafe.Add(a, uint32(at)))
	if 0 < bu {
		goto G
	}
H:
	au = as - 1
	if ao != au {
		B = B + 24
		as = au
		goto F
	}
	e = r
d:
	av = j & 255
	if av == 10 {
		goto a
	}
	bv = 10
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(bv)
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = av
	bw = *(*int32)(unsafe.Add(a, uint32(l0)))
	aw = *(*int32)(unsafe.Add(a, uint32(bw)+76))
	T = aw + l1
	ax = int32(*(*int8)(unsafe.Add(a, uint32(T))))
	if ax < 0 {
		goto I
	}
	aK = aw
J:
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	bM = *(*int32)(unsafe.Add(a, uint32(bL+i+24)))
	aL = aK + bM
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	bO = bN & 127
	*(*uint8)(unsafe.Add(a, uint32(aL))) = uint8(bO)
	return 1
a:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+76))
	aT = int32(*(*int8)(unsafe.Add(a, uint32(b6+l1))))
	if aT < 0 {
		goto K
	}
	switch f {
	case 0, 1, 13:
		goto L
	case 2:
		goto M
	default:
	case 5:
		goto N
	case 17:
		goto O
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(f)
	l = f
e:
	if 13 < uint32(l) {
		goto b
	}
	if int32(1)<<(uint(l)%32)&8195 != 0 {
		aX = l
		goto o
	}
b:
	return 1
y:
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(d)
	goto a
k:
	if c == 0 {
		goto a
	}
	if uint32(c) <= 55295 {
		goto P
	}
	if uint32(c) <= 65535 {
		goto Q
	}
	if 1114111 < uint32(c) {
		D = 3796
		goto f
	}
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[64]))))
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&126+bR<<1)+uint32(_consts[65]))))
	D = c&31 + bS<<2
f:
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[65]))))
	if aN&768 == 0 {
		goto p
	}
	aO = base.I32_extend16_s(aN) >> 13
	if aO != -4 {
		goto R
	}
	E = -156
S:
	aP = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[66])))
	aQ = aP & 2097151
	if aQ == c {
		goto T
	}
	if c < aQ {
		goto p
	}
	if E != 0 {
		E = E + 4
		goto S
	}
p:
	t = c
q:
	if c == t&65535 {
		goto a
	}
	if uint32(c) <= 55295 {
		goto U
	}
	if uint32(c) <= 65535 {
		goto V
	}
	if 1114111 < uint32(c) {
		F = 3796
		goto g
	}
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[64]))))
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&126+bW<<1)+uint32(_consts[65]))))
	F = c&31 + bX<<2
g:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[67]))))
	if bY&3 != 1 {
		goto a
	}
	aS = t & 65535
	if aS != 12297 {
		goto W
	}
	b1 = Fn26006(m, l0, 9002, l1)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto h
	}
	if b1 != 0 {
		goto i
	}
	return 0
v:
	if base.B2i32(d <= I) == 0 {
		d = d - 1
		i = i - 24
		J = J + 3
		goto u
	}
	goto k
w:
	aa = 1
	if K&aa == 0 {
		goto x
	}
	N = aa
	j = 0
	goto l
z:
	ad = L
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	y = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if uint32(d&65535) <= uint32(y) {
		S = d
		goto r
	}
	bm = *(*int32)(unsafe.Add(a, uint32(g+24)))
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	z = d
X:
	am = 24
	bo = *(*int32)(unsafe.Add(a, uint32(bn+z&65535*am-am)))
	if bo != bm {
		S = z
		goto r
	}
	an = z - 1
	if uint32(y) < uint32(an&65535) {
		z = an
		goto X
	}
	S = y
r:
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(S)
	e = y
	goto d
G:
	*(*int32)(unsafe.Add(a, uint32(at))) = 0
	goto H
I:
	ay = ax & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(ay)
	if d <= e {
		goto s
	}
	az = 1
	s = az << (uint(ay) % 32)
	aA = d - e
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	aC = aA & 3
	if aC != 0 {
		goto Y
	}
	U = e
Z:
	if uint32(aA-az) < 3 {
		goto s
	}
	h = U*24 + aB + 84
	aF = U
aa:
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	bA = int32(int64(bz) | int64(s))
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(bA)
	aG = h - 72
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(aG))))
	bC = int32(int64(bB) | int64(s))
	*(*uint16)(unsafe.Add(a, uint32(aG))) = uint16(bC)
	aH = h - 48
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(aH))))
	bE = int32(int64(bD) | int64(s))
	*(*uint16)(unsafe.Add(a, uint32(aH))) = uint16(bE)
	aI = h - 24
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(aI))))
	bG = int32(int64(bF) | int64(s))
	*(*uint16)(unsafe.Add(a, uint32(aI))) = uint16(bG)
	aJ = aF + 4
	if aJ < d {
		h = h + 96
		aF = aJ
		goto aa
	}
s:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	bI = bH & 127
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(bI)
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+76))
	aK = bK
	goto J
Y:
	C = e*24 + aB + 12
	aD = (J - e) & 3
ab:
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	by = int32(int64(bx) | int64(s))
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(by)
	aE = aD - 1
	if aE != 0 {
		C = C + 24
		aD = aE
		goto ab
	}
	U = aC + e
	goto Z
R:
	t = c + aO
	goto q
P:
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[65]))))
	D = c&31 + bP<<2
	goto f
Q:
	if uint32(c) < 56320 {
		goto ac
	}
	aM = 0
ad:
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454+aM)+uint32(_consts[65]))))
	D = c&31 + bQ<<2
	goto f
ac:
	aM = 640
	goto ad
T:
	bT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aP)>>19)&8188)+uint32(_consts[68])))
	t = bT & 2097151
	goto q
U:
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[65]))))
	F = c&31 + bU<<2
	goto g
V:
	if uint32(c) < 56320 {
		goto ae
	}
	aR = 0
af:
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454+aR)+uint32(_consts[65]))))
	F = c&31 + bV<<2
	goto g
ae:
	aR = 640
	goto af
i:
	b3 = Fn26006(m, l0, t&65535, l1)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto h
	}
	if b3 != 0 {
		goto a
	}
	return 0
W:
	if aS != 9002 {
		goto i
	}
	bZ = Fn26006(m, l0, 12297, l1)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto h
	}
	if bZ != 0 {
		goto i
	}
	return 0
h:
	return 0
o:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	if uint32(H) <= uint32(n) {
		goto b
	}
	aY = 1
	V = aY << (uint(base.B2i32(aX != 0)) % 32)
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	if (H-n)&aY != 0 {
		goto ag
	}
	X = n
ah:
	if H-1 == n {
		goto b
	}
	o = aZ + X*24
	a0 = H - X
ai:
	cg = *(*int32)(unsafe.Add(a, uint32(o)))
	if cg < l1 {
		goto aj
	}
ak:
	cj = *(*int32)(unsafe.Add(a, uint32(o+24)))
	if cj < l1 {
		goto al
	}
am:
	a3 = a0 - 2
	if a3 != 0 {
		o = o + 48
		a0 = a3
		goto ai
	}
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G
	aX = G
	goto o
t:
	G = 1
	goto j
N:
	cc = 5
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(cc)
	goto t
K:
	u = aT & 1
	if uint32((f-11)&255) <= 252 {
		goto an
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	l = u
	goto e
an:
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(u)
	goto ao
O:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if aW != 10 {
		l = aW
		goto e
	}
	cb = 10
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(cb)
	return 1
M:
	b7 = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(b7)
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	switch b8 {
	case 0:
		goto ap
	default:
	case 13:
		aV = 5
		goto aq
	}
	aV = 24
aq:
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(aV)
	goto t
L:
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	aU = base.B2i32(f != 0)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aU
	l = aU
	goto e
ap:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2528)))
	if b9 != 0 {
		G = 0
		goto j
	}
	ca = 23
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(ca)
	G = 0
	goto j
ag:
	W = aZ + n*24
	cd = *(*int32)(unsafe.Add(a, uint32(W)))
	if cd < l1 {
		goto ar
	}
as:
	X = n + 1
	goto ah
ar:
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(W)+12)))
	cf = int32(int64(ce) | int64(V))
	*(*uint16)(unsafe.Add(a, uint32(W)+12)) = uint16(cf)
	goto as
aj:
	a1 = o + 12
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(a1))))
	ci = int32(int64(ch) | int64(V))
	*(*uint16)(unsafe.Add(a, uint32(a1))) = uint16(ci)
	goto ak
al:
	a2 = o + 36
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(a2))))
	cl = int32(int64(ck) | int64(V))
	*(*uint16)(unsafe.Add(a, uint32(a2))) = uint16(cl)
	goto am
}
func Fn26135(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var u, a5, b, a6, v, ah, p, Q, ai, a7, w, a8, R, aj, S, ak int32
	var j, q, x, T, al, am, U, V, a9, an, W, ba, X, ao, ap, aq int32
	var Y, ar, bb, as, bc, Z, bd, be, at, bf, d, bg, au, av, aw, bh int32
	var aa, ax, bi, ay, ab, az, bj, bk, aA, aB, aC, aD, aE, aF, aG, aH int32
	var aI, bl, y, z, A, B, C, D, E, F, G, bm, bn, bo, bp, bq int32
	var br, r, aJ, e, aK, c, aL, aM, ac, aN, aO, aP, bs, aQ, aR, H int32
	var ad, aS, aT, aU, I, aV, aW, aX, ae, bt, k, s, J, bu, bv, bw int32
	var aY, aZ, a0, l, f, g, h, K, L, i, n, bx, by, af, o, a1 int32
	var bz, bA, a2, bB, bC, N, bD, O, t, P, bE, a3, bF, a4, ag, bG int32
	var bH, bI, bJ, bK int32
	u = 0
	a5 = m.G0
	b = a5 - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	if l5 == u {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < a6 {
		goto a
	}
	if l0 == 0 {
		goto i
	}
	if l1 == 0 {
		goto i
	}
	if l3 != 0 {
		goto n
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
a:
	m.G0 = b + 32
	return
n:
	v = *(*int32)(unsafe.Add(a, uint32(l3)))
	if uint32(l4) < uint32(v) {
		goto b
	}
	if 2147483649 <= uint32(l2) {
		goto o
	}
	ah = l2 + 2147483647
p:
	p = l2 - base.B2i32(ah == l2)
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(p) < uint32(Q) {
		goto b
	}
	if base.B2i32(l4-v < 0)&base.B2i32(uint32(v) < uint32(l4)) != 0 {
		goto b
	}
	ai = p - Q
	if base.B2i32(uint32(ai) < 2147483647)|base.B2i32(uint32(p) <= uint32(Q)) == 0 {
		goto b
	}
	if ai&1 == 0 {
		goto q
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	goto a
q:
	a7 = int32(*(*int8)(unsafe.Add(a, uint32(l0)+65)))
	if 0 < a7 {
		goto r
	}
s:
	bc = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(bc)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	Z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	bd = 28
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(bd)
	be = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = be
	at = 0
	bf = m.G0
	d = bf - 32
	m.G0 = d
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	au = *(*int32)(unsafe.Add(a, uint32(bg)+20))
	if Z != 0 {
		goto t
	}
	aw = 0
u:
	bh = *(*int32)(unsafe.Add(a, uint32(au)+24))
	aa = aw
	ax = bh
v:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ab = int32(*(*int8)(unsafe.Add(a, uint32(l0)+254)))
	if 0 <= ab {
		goto w
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aA = 0 - ab
	if aA != 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d - ab
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(aB)
	*(*uint8)(unsafe.Add(a, uint32(l0)+254)) = uint8(aB)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	aC = aa
	aD = -1
	aE = bj
	aF = bk
	aG = ay
z:
	aH = l0 + 68
	aI = l0 + 222
	bl = *(*int32)(unsafe.Add(a, uint32(l5)))
	y = aC
	z = aD
	A = Z
	B = bl
	C = aE
	D = bi
	E = aG
	F = ay
	G = aF
e:
	if 0 < B {
		r = 1
		goto c
	}
	m.T0[ax].(func(*base.Module, int32, int32))(m, b, l5)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < bn {
		r = 1
		goto c
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if bo == 0 {
		r = 1
		goto c
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bp != bq {
		r = 1
		goto c
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	r = base.B2i32(br != 0)
c:
	aJ = y
	e = z
	aK = 0
	c = A
	aL = C
	aM = D
	ac = E
	aN = 1
	aO = F
	aP = G
A:
	if c == 0 {
		goto B
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aQ = bs - aM
	aR = aQ >> 1
	if 0 < aR {
		goto C
	}
	ae = c
D:
	if e < 0 {
		k = ae
		s = e
		goto j
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = ae
	s = bt + (e - aO)
j:
	J = int32(*(*int8)(unsafe.Add(a, uint32(l0)+254)))
	if J < 0 {
		goto E
	}
F:
	l = aJ
	f = aL
	g = ac
	h = aP
	K = s
G:
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l5)))
	if n <= 0 {
		goto H
	}
	if aN == 0 {
		goto k
	}
	if 19 < uint32(n) {
		goto k
	}
	if int32(1)<<(uint(n)%32)&793600 != 0 {
		goto I
	}
k:
	if g == 0 {
		goto d
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	N = bC - i
	if 0 < N {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(f)
d:
	m.G0 = d + 32
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l3))) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bK
	goto a
o:
	ah = -1
	goto p
r:
	w = b + 28
	if w != 0 {
		goto L
	}
	R = 0
M:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = int32(*(*int8)(unsafe.Add(a, uint32(l0)+65)))
	if 0 < S {
		goto N
	}
	Y = R
	ar = aj
O:
	*(*int32)(unsafe.Add(a, uint32(l1))) = ar
	bb = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+65)) = uint8(bb)
	if Y != 0 {
		goto P
	}
Q:
	as = 0
R:
	if as != 0 {
		goto a
	}
	goto s
L:
	a8 = *(*int32)(unsafe.Add(a, uint32(w)))
	R = a8
	goto M
N:
	ak = l0 + 116
	j = R
	q = aj
	x = ak
	T = u
S:
	if p == q {
		goto T
	}
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(ba)
	if j != 0 {
		goto U
	}
	X = 0
V:
	ao = 2
	ap = q + ao
	aq = T - 1
	if 0-S != aq {
		j = X
		q = ap
		x = x + ao
		T = aq
		goto S
	}
	Y = X
	ar = ap
	goto O
T:
	al = 0
	am = al
	U = x
	V = ak
W:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	*(*uint16)(unsafe.Add(a, uint32(V))) = uint16(a9)
	an = 2
	W = am + 1
	if W+(al-T) < S {
		am = W
		U = U + an
		V = V + an
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	*(*uint8)(unsafe.Add(a, uint32(l0)+65)) = uint8(W)
	if j != 0 {
		goto X
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 15
	as = 1
	goto R
X:
	*(*int32)(unsafe.Add(a, uint32(w))) = j
	goto Y
U:
	*(*int32)(unsafe.Add(a, uint32(j))) = -1
	X = j + 4
	goto V
P:
	*(*int32)(unsafe.Add(a, uint32(w))) = Y
	goto Q
t:
	av = *(*int32)(unsafe.Add(a, uint32(au)+28))
	if av != 0 {
		aa = at
		ax = av
		goto v
	}
	aw = -1
	goto u
w:
	az = 0
	aC = az
	aD = aa
	aE = at
	aF = u
	aG = az
	goto z
x:
	base.MemoryCopy(m, d, l0+222, aA)
	goto y
f:
	return
B:
	k = 0
	s = e
	goto j
C:
	if e < 0 {
		goto Z
	}
	H = e - aK
aa:
	if H == 0 {
		goto g
	}
	ad = c + aQ<<1
	if H <= 0 {
		goto ab
	}
	I = c
ac:
	aV = *(*int32)(unsafe.Add(a, uint32(I)))
	if 0 <= aV {
		goto ad
	}
ae:
	aW = I + 4
	if uint32(aW) < uint32(ad) {
		I = aW
		goto ac
	}
g:
	aX = c + aR<<2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aX
	ae = aX
	goto D
Z:
	H = -1
	goto aa
ab:
	aS = c + 4
	if uint32(aS) < uint32(ad) {
		goto af
	}
	aT = aS
ag:
	aU = (c^-1+aT)&-4 + 4
	if aU == 0 {
		goto g
	}
	base.MemoryFill(m, c, int32(255), aU)
	goto g
af:
	aT = ad
	goto ag
ad:
	*(*int32)(unsafe.Add(a, uint32(I))) = aV + H
	goto ae
E:
	if ac != 0 {
		*(*int32)(unsafe.Add(a, uint32(l5))) = 5
		goto F
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	bv = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aY = 0 - J
	if aY != 0 {
		goto ah
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d - J
	aZ = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(aZ)
	*(*uint8)(unsafe.Add(a, uint32(l0)+254)) = uint8(aZ)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	a0 = s + J
	l = s
	f = bu
	g = bw
	h = bv
	K = a0 | a0>>31
	goto G
ah:
	base.MemoryCopy(m, d, aI, aY)
	goto ai
h:
	bE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(bE)
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	if a3 != 1 {
		ag = a3
		goto l
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l5)))
	if bF != 10 {
		ag = 1
		goto l
	}
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = a4
	ag = a4
l:
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.T0[bH].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, bG, b, aH, P, ag, l5)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = 1
	aJ = l
	e = K
	aK = P
	c = k
	aL = f
	aM = L
	ac = g
	aN = 0
	aO = i
	aP = h
	goto A
m:
	if t == 0 {
		P = t
		goto h
	}
	base.MemoryCopy(m, aH, l0+37, t)
	P = t
	goto h
H:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(i) < uint32(bx) {
		y = l
		z = K
		A = k
		B = n
		C = f
		D = L
		E = g
		F = i
		G = h
		goto e
	}
	if g != 0 {
		goto aj
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if by == 0 {
		goto d
	}
	af = int32(*(*int8)(unsafe.Add(a, uint32(l0)+36)))
	if 0 < af {
		goto ak
	}
	if r != 0 {
		y = l
		z = K
		A = k
		B = n
		C = f
		D = L
		E = 0
		F = i
		G = h
		goto e
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = o
	*(*uint8)(unsafe.Add(a, uint32(l0)+65)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(l0)+254)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(l0)+62)) = uint8(o)
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bz = *(*int32)(unsafe.Add(a, uint32(a1)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(a1)+20))
	a2 = *(*int32)(unsafe.Add(a, uint32(bA)+20))
	if a2 == o {
		goto d
	}
	m.T0[a2].(func(*base.Module, int32, int32))(m, l0, 1)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto f
	}
	goto d
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(f)
	y = l
	z = l
	A = k
	B = n
	C = f
	D = L
	E = 0
	F = i
	G = h
	goto e
ak:
	*(*uint8)(unsafe.Add(a, uint32(l0)+62)) = uint8(af)
	*(*int32)(unsafe.Add(a, uint32(l5))) = 11
	t = af
	goto m
I:
	O = int32(*(*int8)(unsafe.Add(a, uint32(l0)+36)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+62)) = uint8(O)
	if O <= 0 {
		P = O
		goto h
	}
	t = O
	goto m
J:
	if N != 0 {
		goto al
	}
am:
	bD = 0 - N
	*(*uint8)(unsafe.Add(a, uint32(l0)+254)) = uint8(bD)
	goto K
al:
	base.MemoryCopy(m, aI, i, N)
	goto am
}
func Fn26595(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, al, b, am, e, an, E, ao, ap, c, aq, ar, as, at, au, av int32
	var aw, ax, ay, az, aA, aB, aC, aD, aE, F, aF, aG, aH, aI, aJ, aK int32
	var aL, G, H, I, aM, o, aN, aO, aP, aQ, aR, aS, f, aT, aU, J int32
	var aV, j, aW, p, aX, aY, aZ, a0, a1, a2, K, a3, a4, a5, q, L int32
	var a6, N, O, a7, a8, a9, ba, bb, P, Q, R, bc, bd, d, be, bf int32
	var k, bg, bh, S, bi, bj, bk, bl, T, bm, bn, U, r, g, V, bo int32
	var bp, bq, s, W, br, bs, bt, t, X, bu, bv, bw, u, h, Y, bx int32
	var by, bz, v, Z, bA, bB, bC, w, aa, bD, bE, bF, bG, ab, bH, bI int32
	var ac, bJ, l, bK, n, ad, bL, ae, af, bM, bN, bO, bP, ag, x, ah int32
	var bQ, bR, bS, bT, bU, bV, ai, bW, y, z, A, B, bX, bY, bZ, b0 int32
	var b1, b2, aj, b3, b4, b5, ak, b6, b7, b8, b9, ca, cb, C int32
	var D int64
	_, _, _ = bR, bT, b6
	i = 0
	al = m.G0
	b = al - 32
	m.G0 = b
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i < am {
		C = i
		goto f
	}
	if 20 <= uint32(l0) {
		goto o
	}
	e = l0 * 12
	an = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[69])))
	if an == 2 {
		goto g
	}
	E = e + 25707812
	ao = Fn26496(m, E)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto g
	}
	if l0 == 0 {
		goto p
	}
	c = Fn25405(m, 152)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if c == 0 {
		goto q
	}
	D = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = D
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(ar)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 4294967321
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = D
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = D
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 52
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 24307056
	*(*int32)(unsafe.Add(a, uint32(c))) = 24307000
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18078
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 18079
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 18080
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	switch l0 - 1 {
	case 0:
		goto r
	case 1:
		goto s
	default:
		aj = 5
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
	case 11, 12, 13:
		goto B
	case 14:
		goto C
	case 15:
		goto D
	case 16, 18:
		goto E
	case 17:
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(l1))) = aj
c:
	b3 = Fn26540(m, c)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	Fn24872(m, b3)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
e:
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[70]))) = b9
	Fn26497(m, E)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
h:
	cb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[71])))
	C = cb
f:
	m.G0 = b + 32
	return C
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	C = i
	goto f
H:
	b6 = Fn26575(m, c)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[71]))) = c
	Fn26125(m, 16, 18077)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto e
g:
	ak = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[70])))
	if ak <= 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ak
	goto h
a:
	return 0
p:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 5
	goto e
q:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto e
b:
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < b1 {
		goto c
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if b2&1 == 0 {
		goto H
	}
	aj = 7
	goto G
F:
	ai = b + 8
	bW = m.G0
	y = bW - 16
	m.G0 = y
	z = 0
I:
	A = 0
	B = Fn26320(m, 24134900, z, A, A, A, y+12)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if 0 <= B {
		goto J
	}
i:
	m.G0 = y + 16
	goto b
E:
	Fn26714(m, l0, b+8, l1)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto b
D:
	bR = Fn26533(m, c, 12286)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = Fn26533(m, c, 12288)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto b
C:
	ab = Fn26591(m, l1)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < bI {
		goto c
	}
	ac = b + 8
	bJ = m.G0
	l = bJ - 16
	m.G0 = l
	bK = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	n = 0
	ad = Fn26320(m, bK, n, n, n, n, l+12)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if 0 <= ad {
		goto K
	}
L:
	m.G0 = l + 16
	goto b
B:
	Fn26714(m, l0, b+8, l1)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto b
u:
	d = b + 8
	be = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < be {
		goto j
	}
	Fn26974(m, 24044320, 0, 17808, d)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	k = -160
M:
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	bh = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[72])))
	S = bh & 2097151
	bi = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.T0[bi].(func(*base.Module, int32, int32, int32))(m, bg, S, S+1)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)))
	bl = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[73])))
	T = bl & 2097151
	bm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.T0[bm].(func(*base.Module, int32, int32, int32))(m, bk, T, T+1)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	U = k + 8
	if U != 0 {
		k = U
		goto M
	}
	r = 0
	g = -684
N:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[74]))))
	if V != r&255 {
		goto O
	}
	s = r
P:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[75]))))
	if W != s&255 {
		goto Q
	}
	t = s
R:
	X = g + 2
	if X != 0 {
		r = t
		g = X
		goto N
	}
	if t&255 != 0 {
		goto S
	}
T:
	u = 0
	h = -1032
U:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[76]))))
	if Y != u&255 {
		goto V
	}
	v = u
W:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[77]))))
	if Z != v&255 {
		goto X
	}
	w = v
Y:
	aa = h + 2
	if aa != 0 {
		u = w
		h = aa
		goto U
	}
	if w&255 == 0 {
		goto j
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	bE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.T0[bE].(func(*base.Module, int32, int32))(m, bD, 69320)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
j:
	goto b
t:
	Fn26028(m, b+8, l1)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto b
A:
	f = Fn25625(m, l1)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < aU {
		goto c
	}
	J = b + 8
	aV = m.G0
	j = aV - 16
	m.G0 = j
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < aW {
		goto d
	}
	p = f + 44
	aX = *(*int32)(unsafe.Add(a, uint32(p)))
	if aX == 2 {
		goto k
	}
	aY = Fn26496(m, p)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == 0 {
		goto k
	}
	Fn25682(m, f, l1)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = a1
	Fn26497(m, p)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
Z:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < a3 {
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+52))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	q = 0
	L = Fn26320(m, a5, q, q, q, 17604, j+12)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if L < 0 {
		goto d
	}
	N = 0
	O = L
aa:
	a7 = *(*int32)(unsafe.Add(a, uint32(J)))
	a8 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	m.T0[a8].(func(*base.Module, int32, int32))(m, a7, N)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(f)+52))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	P = O + 1
	Q = 0
	R = Fn26320(m, bb, P, Q, Q, 17604, j+12)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if 0 <= R {
		N = P
		O = R
		goto aa
	}
d:
	m.G0 = j + 16
	goto b
z:
	aP = Fn25467(m, l1)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < aR {
		goto c
	}
	Fn25681(m, aP, b+8)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto b
y:
	F = 0
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	if F < aF {
		o = F
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, _consts[78]))
	if aG == 2 {
		goto m
	}
	aH = Fn26496(m, 25705756)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH == 0 {
		goto m
	}
	Fn25460(m, 8967906, l1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, _consts[79])) = aK
	Fn26497(m, 25705756)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
n:
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[80]))
	if I == H {
		o = H
		goto l
	}
	aM = *(*int32)(unsafe.Add(a, uint32(I)))
	o = aM
l:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < aN {
		goto c
	}
	Fn25681(m, o, b+8)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
x:
	aB = Fn25625(m, l1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < aD {
		goto c
	}
	Fn25681(m, aB, b+8)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
w:
	aw = Fn25625(m, l1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ay <= 0 {
		goto ab
	}
ac:
	Fn26028(m, b+8, l1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
v:
	Fn26061(m, b+8, l1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn26062(m, b+8, l1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
s:
	Fn26062(m, b+8, l1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
r:
	Fn26061(m, b+8, l1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
ab:
	Fn25681(m, aw, b+8)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto ac
m:
	G = *(*int32)(unsafe.Add(a, _consts[79]))
	if G <= 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = G
	goto n
k:
	K = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if K <= 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = K
	goto d
O:
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	bp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.T0[bp].(func(*base.Module, int32, int32))(m, bo, g+2252)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	s = V
	goto P
Q:
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	bs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.T0[bs].(func(*base.Module, int32, int32))(m, br, g+2253)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	t = W
	goto R
S:
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	bv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.T0[bv].(func(*base.Module, int32, int32))(m, bu, 2252)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto T
V:
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	by = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.T0[by].(func(*base.Module, int32, int32))(m, bx, h+69320)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	v = Y
	goto W
X:
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	bB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.T0[bB].(func(*base.Module, int32, int32))(m, bA, h+69321)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	w = Z
	goto Y
K:
	ae = ad
	af = i
ad:
	bM = *(*int32)(unsafe.Add(a, uint32(ac)))
	bN = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	m.T0[bN].(func(*base.Module, int32, int32))(m, bM, af)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ag = ae + 1
	x = 0
	ah = Fn26320(m, bP, ag, x, x, x, l+12)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if 0 <= ah {
		ae = ah
		af = ag
		goto ad
	}
	goto L
J:
	bY = *(*int32)(unsafe.Add(a, uint32(ai)))
	bZ = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	m.T0[bZ].(func(*base.Module, int32, int32))(m, bY, z<<4)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if uint32(B) < 69631 {
		z = B + 1
		goto I
	}
	goto i
	goto i
}
func Fn26865(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var z, a1, i, a2, ap, P, X, aq, Y, ar, as, q, j, a3, a4, Z int32
	var a5, at, d, au, C, av, D, aw, E, F, f, k, b, l, w, n int32
	var a6, ax, a7, a8, a9, G, ba, bb, ay, bc, bd, be, Q, bf, az, bg int32
	var aA, bh, bi, bj, H, bk, I, x, aB, J, K, aC, L, bl, aa, aD int32
	var R, r, S, ab, s, ac, bm, bn, g, bo, t, ad, T, aE, aF, ae int32
	var aG, af, bp, ag, U, ah, A, aH, ai, aj, bq, aI, o, u, aJ, N int32
	var aK, aL, h, br, aM, bs, bt, bu, V, bv, bw, ak, aN, p, aO, bx int32
	var aP, aQ, by, aR, y, bz, aS, aT, e, c, aU, bA, bB, W, aV, O int32
	var bC, al, aW, aX, aY, am, aZ, v, an, bD, bE, a0, B int32
	var ao int64
	z = 0
	a1 = m.G0
	i = a1 - 32
	m.G0 = i
	a2 = *(*int32)(unsafe.Add(a, uint32(l8)))
	if z < a2 {
		B = z
		goto d
	}
	ap = 1536
	if l1&ap == ap {
		goto y
	}
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = ao
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = ao
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = l5
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = l6
	P = l1 & 16384
	X = z
	aq = 40
	Y = z
	ar = z
z:
	if X < l6 {
		goto A
	}
	an = Y
B:
	bD = *(*int32)(unsafe.Add(a, uint32(l8)))
	if 0 < bD {
		goto e
	}
	if l4 < an {
		goto C
	}
	if l7 == 0 {
		goto e
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l8)))
	if 0 < bE {
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l7)+20))
	if a0 <= 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l8))) = a0
e:
	B = an
d:
	m.G0 = i + 32
	return B
y:
	*(*int32)(unsafe.Add(a, uint32(l8))) = 1
	B = z
	goto d
A:
	as = aq
	q = Y
	j = X
D:
	a3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+as)))
	Z = m.T0[a4].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	if Z < l6 {
		goto E
	}
	at = l6
F:
	if Z == -1 {
		goto G
	}
	d = at
H:
	if d <= j {
		goto I
	}
	au = 1
	C = j + au
	av = l5 + j<<(uint(au)%32)
	D = int32(*(*uint16)(unsafe.Add(a, uint32(av))))
	if D&64512 != 55296 {
		E = C
		F = D
		goto j
	}
	if C == d {
		E = C
		F = D
		goto j
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(l5+C<<1))))
	if aw&64512 != 56320 {
		E = C
		F = D
		goto j
	}
	E = j + 2
	F = D<<10 + aw - 56613888
j:
	if l1&512 != 0 {
		goto J
	}
	k = E
	l = F
	n = j
	f = k
	b = l
	w = n
f:
	if l1&1024 != 0 {
		goto K
	}
	if uint32(b) <= 55295 {
		goto L
	}
	if uint32(b) <= 65535 {
		goto M
	}
	if 1114111 < uint32(b) {
		Q = 4756
		goto k
	}
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[81]))))
	be = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&126+bd<<1)+uint32(_consts[82]))))
	Q = b&31 + be<<2
k:
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(Q<<1)+uint32(_consts[82]))))
	az = bf & 31
	if int32(1)<<(uint(az)%32)&251792942 != 0 {
		I = f
		x = w
		goto l
	}
	if az != 4 {
		goto o
	}
	if uint32(b) <= 55295 {
		goto N
	}
	if uint32(b) <= 65535 {
		goto O
	}
	if 1114111 < uint32(b) {
		H = 3596
		goto g
	}
	if 919551 < uint32(b) {
		H = 13540
		goto g
	}
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[83]))))
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&126+bi<<1)+uint32(_consts[84]))))
	H = b&31 + bj<<2
g:
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(H<<1)+uint32(_consts[84]))))
	if bk&3 != 0 {
		I = f
		x = w
		goto l
	}
o:
	if f != d {
		goto P
	}
	I = d
	x = d
l:
	if j < x {
		goto Q
	}
	r = I
	S = q
	ab = b
	s = x
p:
	if r <= s {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = r
	ac = Fn26038(m, ab, 18210, i+4, i, l0)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(i)))
	g = Fn26867(m, l3, S, l4, ac, bn, r-s, l1, l7)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto b
	}
	if g < 0 {
		goto q
	}
	if l0 != 5 {
		e = r
		c = g
		goto a
	}
	t = s + 1
	if d <= t {
		e = r
		c = g
		goto a
	}
	ad = ac>>31 ^ ac
	if base.B2i32(ad != 205)&base.B2i32(ad != 73) != 0 {
		e = r
		c = g
		goto a
	}
	T = s + 2
	aE = 1
	aF = l5 + t<<(uint(aE)%32)
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(aF))))
	aG = 0
	if ad != 73 {
		goto S
	}
	if ae&65535 != 769 {
		goto T
	}
	if T == d {
		goto U
	}
	af = 1
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(l5+T<<(uint(af)%32)))))
	ag = af
	U = af
	ah = bp
	A = s + 3
r:
	aH = ah & 65535
	if aH != 106 {
		goto V
	}
	ai = U
	aj = aE
W:
	if ag != 0 {
		goto X
	}
	o = A
	u = ai
	aJ = 1
Y:
	if d <= o {
		goto s
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(l5+o<<1))))
	if N&64512 != 55296 {
		h = N
		goto m
	}
	aK = o + 1
	if aK == d {
		h = N
		goto m
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(l5+aK<<1))))
	if aL&64512 != 56320 {
		h = N
		goto m
	}
	h = N<<10 + aL - 56613888
m:
	if uint32(h) <= 55295 {
		goto Z
	}
	if uint32(h) <= 65535 {
		goto aa
	}
	if 1114111 < uint32(h) {
		V = 4756
		goto n
	}
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(h)>>10)&4194302)+uint32(_consts[81]))))
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(h)>>4)&126+bt<<1)+uint32(_consts[82]))))
	V = h&31 + bu<<2
n:
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(V<<1)+uint32(_consts[82]))))
	if int32(1)<<(uint(bv&31)%32)&448 == 0 {
		goto s
	}
	e = t
	c = g
a:
	if d <= e {
		v = c
		goto c
	}
	if l1&256 == 0 {
		goto ab
	}
	O = d - e
	if l7 != 0 {
		goto ac
	}
ad:
	if P == 0 {
		goto ae
	}
	if 0 <= c {
		v = c
		goto c
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l8))) = 8
	B = 0
	goto d
af:
	an = v
	goto B
c:
	if d < l6 {
		as = 52
		q = v
		j = d
		goto D
	}
	goto af
t:
	if d <= j {
		X = aZ
		aq = 52
		Y = aY
		ar = am
		goto z
	}
	B = am
	goto d
b:
	return 0
E:
	at = Z
	goto F
G:
	d = l6
	goto H
I:
	aY = q
	am = ar
	aZ = d
	goto t
J:
	r = E
	S = q
	ab = F
	s = j
	goto p
Q:
	L = x - j
	if l7 != 0 {
		goto ag
	}
ah:
	if P != 0 {
		goto ai
	}
	if uint32(q^2147483647) < uint32(L) {
		goto aj
	}
	aa = L + q
	if l4 < aa {
		R = aa
		goto u
	}
	if L <= 0 {
		goto v
	}
	aD = L << 1
	if aD == 0 {
		goto v
	}
	base.MemoryCopy(m, l3+q<<1, av, aD)
v:
	R = aa
u:
	if 0 <= R {
		r = I
		S = R
		ab = b
		s = x
		goto p
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(l8))) = 8
	B = 0
	goto d
P:
	aB = 1
	J = f + aB
	K = int32(*(*uint16)(unsafe.Add(a, uint32(l5+f<<(uint(aB)%32)))))
	if K&64512 != 55296 {
		k = J
		l = K
		n = f
		f = k
		b = l
		w = n
		goto f
	}
	if J == d {
		k = J
		l = K
		n = f
		f = k
		b = l
		w = n
		goto f
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(l5+J<<1))))
	if aC&64512 != 56320 {
		k = J
		l = K
		n = f
		f = k
		b = l
		w = n
		goto f
	}
	k = f + 2
	l = K<<10 + aC - 56613888
	n = f
	f = k
	b = l
	w = n
	goto f
K:
	if uint32(b) <= 55295 {
		goto ak
	}
	if uint32(b) <= 65535 {
		goto al
	}
	if 1114111 < uint32(b) {
		G = 3596
		goto h
	}
	if 919551 < uint32(b) {
		G = 13540
		goto h
	}
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[83]))))
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&126+a8<<1)+uint32(_consts[84]))))
	G = b&31 + a9<<2
h:
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(G<<1)+uint32(_consts[84]))))
	if ba&3 == 0 {
		goto o
	}
	I = f
	x = w
	goto l
ak:
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454)+uint32(_consts[84]))))
	G = b&31 + a6<<2
	goto h
al:
	if uint32(b) < 56320 {
		goto am
	}
	ax = 0
an:
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454+ax)+uint32(_consts[84]))))
	G = b&31 + a7<<2
	goto h
am:
	ax = 640
	goto an
L:
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454)+uint32(_consts[82]))))
	Q = b&31 + bb<<2
	goto k
M:
	if uint32(b) < 56320 {
		goto ao
	}
	ay = 0
ap:
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454+ay)+uint32(_consts[82]))))
	Q = b&31 + bc<<2
	goto k
ao:
	ay = 640
	goto ap
N:
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454)+uint32(_consts[84]))))
	H = b&31 + bg<<2
	goto g
O:
	if uint32(b) < 56320 {
		goto aq
	}
	aA = 0
ar:
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454+aA)+uint32(_consts[84]))))
	H = b&31 + bh<<2
	goto g
aq:
	aA = 640
	goto ar
ag:
	Fn25419(m, l7, L)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	goto ah
ai:
	R = q
	goto u
R:
	v = S
	goto c
as:
	if aV <= 0 {
		v = W
		goto c
	}
	aY = W
	am = W
	aZ = j
	goto t
S:
	ag = 1
	U = aG
	ah = ae
	A = T
	goto r
T:
	ag = 0
	U = aG
	ah = ae
	A = T
	goto r
U:
	e = t
	c = g
	goto a
V:
	if aH == 74 {
		ai = U + 1
		aj = 0
		goto W
	}
	e = t
	c = g
	goto a
X:
	if A == d {
		goto at
	}
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(l5+A<<1))))
	if bq != 769 {
		goto au
	}
	aI = base.B2i32(aj == 0)
	o = A + 1
	u = ai + aI
	aJ = aI
	goto Y
at:
	e = t
	c = g
	goto a
au:
	e = t
	c = g
	goto a
s:
	if u == 0 {
		goto av
	}
	if l7 != 0 {
		goto aw
	}
ax:
	if P != 0 {
		goto ay
	}
	if uint32(g^2147483647) < uint32(u) {
		p = -1
		goto i
	}
	ak = g + u
	if l4 < ak {
		p = ak
		goto i
	}
	if u <= 0 {
		goto w
	}
	aN = u << 1
	if aN == 0 {
		goto w
	}
	base.MemoryCopy(m, l3+g<<1, aF, aN)
w:
	p = ak
i:
	aO = u + t
	if aj == 0 {
		goto az
	}
	if p < l4 {
		goto aA
	}
	if p == 2147483647 {
		aP = -1
		goto aB
	}
aC:
	aP = p + 1
aB:
	if l7 != 0 {
		goto aD
	}
aE:
	aR = aO + 1
	y = aP
aF:
	if aJ != 0 {
		goto aG
	}
	if l7 != 0 {
		goto aH
	}
aI:
	if P != 0 {
		goto aJ
	}
	if y == 2147483647 {
		e = o
		c = -1
		goto a
	}
	aS = y + 1
	if l4 <= y {
		e = o
		c = aS
		goto a
	}
	aT = 1
	base.MemoryCopy(m, l3+y<<(uint(aT)%32), l5+aR<<(uint(aT)%32), int32(2))
	e = o
	c = aS
	goto a
Z:
	br = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(h)>>4)&268435454)+uint32(_consts[82]))))
	V = h&31 + br<<2
	goto n
aa:
	if uint32(h) < 56320 {
		goto aK
	}
	aM = 0
aL:
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(h)>>4)&268435454+aM)+uint32(_consts[82]))))
	V = h&31 + bs<<2
	goto n
aK:
	aM = 640
	goto aL
av:
	p = g
	goto i
aw:
	Fn25419(m, l7, u)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto b
	}
	goto ax
ay:
	p = g
	goto i
az:
	aR = aO
	y = p
	goto aF
aA:
	bx = 74
	*(*uint16)(unsafe.Add(a, uint32(l3+p<<1))) = uint16(bx)
	goto aC
aD:
	aQ = 1
	Fn25420(m, l7, aQ, aQ)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto b
	}
	goto aE
aG:
	e = o
	c = y
	goto a
aH:
	Fn25419(m, l7, 1)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto b
	}
	goto aI
aJ:
	e = o
	c = y
	goto a
ab:
	if l3 != 0 {
		goto aM
	}
	aU = 0
aN:
	bA = Fn26868(m, l0, l1, aU, l4-c, l5, i+4, e, d, l7, l8)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto b
	}
	W = bA + c
	aV = *(*int32)(unsafe.Add(a, uint32(l8)))
	if aV != 15 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(l8))) = 0
	v = W
	goto c
aM:
	aU = l3 + c<<1
	goto aN
ac:
	Fn25419(m, l7, O)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto b
	}
	goto ad
ae:
	if uint32(c^2147483647) < uint32(O) {
		goto q
	}
	al = O + c
	if l4 < al {
		goto aO
	}
	aW = 1
	if O <= 0 {
		goto x
	}
	aX = O << 1
	if aX == 0 {
		goto x
	}
	base.MemoryCopy(m, l3+c<<(uint(aW)%32), l5+e<<(uint(aW)%32), aX)
x:
	v = al
	goto c
aO:
	v = al
	goto c
C:
	*(*int32)(unsafe.Add(a, uint32(l8))) = 15
	goto e
}
func Fn27417(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, B, bj, C, D, bk, E, F, bl, G, H, bm, I, J, bn, K int32
	var L, bo, N, O, bp, P, Q, bq, R, S, br, T, U, bs, V, W int32
	var bt, X, Y, bu, Z, aa, bv, ab, ac, bw, ad, ae, bx, af, ag, by int32
	var ah, ai, bz, bA, aj, e, ak, bB, al, am, bC, f, g, h, i, j int32
	var k, l, n, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP int32
	var bQ, bR, bS, bT, bU, o, bV, bW, p, q, r, s, t, u, v, w int32
	var c, x, y, z, A, bX, bY, bZ, b0, b1, b2, b3, b4, b5, an, ao int32
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var aF, aG, aH, aI, aJ, aK, aL, aM, b6, aN, aO, aP, aQ, b, aR, aS int32
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var a9, ba, bb, bc, bd, be, bf, bg, bh, bi int32
	d = 40
	B = l1 + d
	bj = *(*int32)(unsafe.Add(a, uint32(B)))
	C = 4
	D = l1 + C
	bk = *(*int32)(unsafe.Add(a, uint32(D)))
	E = 44
	F = l1 + E
	bl = *(*int32)(unsafe.Add(a, uint32(F)))
	G = 8
	H = l1 + G
	bm = *(*int32)(unsafe.Add(a, uint32(H)))
	I = 48
	J = l1 + I
	bn = *(*int32)(unsafe.Add(a, uint32(J)))
	K = 12
	L = l1 + K
	bo = *(*int32)(unsafe.Add(a, uint32(L)))
	N = 52
	O = l1 + N
	bp = *(*int32)(unsafe.Add(a, uint32(O)))
	P = 16
	Q = l1 + P
	bq = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = 56
	S = l1 + R
	br = *(*int32)(unsafe.Add(a, uint32(S)))
	T = 20
	U = l1 + T
	bs = *(*int32)(unsafe.Add(a, uint32(U)))
	V = 60
	W = l1 + V
	bt = *(*int32)(unsafe.Add(a, uint32(W)))
	X = 24
	Y = l1 + X
	bu = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = -64
	aa = l1 - Z
	bv = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = 28
	ac = l1 + ab
	bw = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = 68
	ae = l1 + ad
	bx = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = 32
	ag = l1 + af
	by = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = 72
	ai = l1 + ah
	bz = *(*int32)(unsafe.Add(a, uint32(ai)))
	bA = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = 36
	e = l0 + aj
	ak = l1 + aj
	bB = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = 76
	am = l1 + al
	bC = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(e))) = bB + bC
	f = l0 + af
	*(*int32)(unsafe.Add(a, uint32(f))) = by + bz
	g = l0 + ab
	*(*int32)(unsafe.Add(a, uint32(g))) = bw + bx
	h = l0 + X
	*(*int32)(unsafe.Add(a, uint32(h))) = bu + bv
	i = l0 + T
	*(*int32)(unsafe.Add(a, uint32(i))) = bs + bt
	j = l0 + P
	*(*int32)(unsafe.Add(a, uint32(j))) = bq + br
	k = l0 + K
	*(*int32)(unsafe.Add(a, uint32(k))) = bo + bp
	l = l0 + G
	*(*int32)(unsafe.Add(a, uint32(l))) = bm + bn
	n = l0 + C
	*(*int32)(unsafe.Add(a, uint32(n))) = bk + bl
	*(*int32)(unsafe.Add(a, uint32(l0))) = bj + bA
	bD = *(*int32)(unsafe.Add(a, uint32(B)))
	bE = *(*int32)(unsafe.Add(a, uint32(D)))
	bF = *(*int32)(unsafe.Add(a, uint32(F)))
	bG = *(*int32)(unsafe.Add(a, uint32(H)))
	bH = *(*int32)(unsafe.Add(a, uint32(J)))
	bI = *(*int32)(unsafe.Add(a, uint32(L)))
	bJ = *(*int32)(unsafe.Add(a, uint32(O)))
	bK = *(*int32)(unsafe.Add(a, uint32(Q)))
	bL = *(*int32)(unsafe.Add(a, uint32(S)))
	bM = *(*int32)(unsafe.Add(a, uint32(U)))
	bN = *(*int32)(unsafe.Add(a, uint32(W)))
	bO = *(*int32)(unsafe.Add(a, uint32(Y)))
	bP = *(*int32)(unsafe.Add(a, uint32(aa)))
	bQ = *(*int32)(unsafe.Add(a, uint32(ac)))
	bR = *(*int32)(unsafe.Add(a, uint32(ae)))
	bS = *(*int32)(unsafe.Add(a, uint32(ag)))
	bT = *(*int32)(unsafe.Add(a, uint32(ai)))
	bU = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = l0 + al
	bV = *(*int32)(unsafe.Add(a, uint32(am)))
	bW = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(o))) = bV - bW
	p = l0 + ah
	*(*int32)(unsafe.Add(a, uint32(p))) = bT - bS
	q = l0 + ad
	*(*int32)(unsafe.Add(a, uint32(q))) = bR - bQ
	r = l0 - Z
	*(*int32)(unsafe.Add(a, uint32(r))) = bP - bO
	s = l0 + V
	*(*int32)(unsafe.Add(a, uint32(s))) = bN - bM
	t = l0 + R
	*(*int32)(unsafe.Add(a, uint32(t))) = bL - bK
	u = l0 + N
	*(*int32)(unsafe.Add(a, uint32(u))) = bJ - bI
	v = l0 + I
	*(*int32)(unsafe.Add(a, uint32(v))) = bH - bG
	w = l0 + E
	*(*int32)(unsafe.Add(a, uint32(w))) = bF - bE
	c = l0 + d
	*(*int32)(unsafe.Add(a, uint32(c))) = bD - bU
	x = 80
	y = l0 + x
	Fn27416(m, y, l0, l2)
	a = m.M
	Fn27416(m, c, c, l2+d)
	a = m.M
	z = 120
	A = l0 + z
	Fn27416(m, A, l2+z, l1+z)
	a = m.M
	Fn27416(m, l0, l1+x, l2+x)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(n)))
	bY = *(*int32)(unsafe.Add(a, uint32(l)))
	bZ = *(*int32)(unsafe.Add(a, uint32(k)))
	b0 = *(*int32)(unsafe.Add(a, uint32(j)))
	b1 = *(*int32)(unsafe.Add(a, uint32(i)))
	b2 = *(*int32)(unsafe.Add(a, uint32(h)))
	b3 = *(*int32)(unsafe.Add(a, uint32(g)))
	b4 = *(*int32)(unsafe.Add(a, uint32(f)))
	b5 = *(*int32)(unsafe.Add(a, uint32(e)))
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	ao = *(*int32)(unsafe.Add(a, uint32(y)))
	ap = *(*int32)(unsafe.Add(a, uint32(w)))
	aq = l0 + 84
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(v)))
	at = l0 + 88
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	aw = l0 + 92
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	az = l0 + 96
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	aC = l0 + 100
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(r)))
	aF = l0 + 104
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(q)))
	aI = l0 + 108
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(p)))
	aL = l0 + 112
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	aN = *(*int32)(unsafe.Add(a, uint32(o)))
	aO = l0 + 116
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aN + aP
	*(*int32)(unsafe.Add(a, uint32(p))) = aK + aM
	*(*int32)(unsafe.Add(a, uint32(q))) = aH + aJ
	*(*int32)(unsafe.Add(a, uint32(r))) = aE + aG
	*(*int32)(unsafe.Add(a, uint32(s))) = aB + aD
	*(*int32)(unsafe.Add(a, uint32(t))) = ay + aA
	*(*int32)(unsafe.Add(a, uint32(u))) = av + ax
	*(*int32)(unsafe.Add(a, uint32(v))) = as + au
	*(*int32)(unsafe.Add(a, uint32(w))) = ap + ar
	*(*int32)(unsafe.Add(a, uint32(c))) = an + ao
	*(*int32)(unsafe.Add(a, uint32(e))) = aP - aN
	*(*int32)(unsafe.Add(a, uint32(f))) = aM - aK
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ - aH
	*(*int32)(unsafe.Add(a, uint32(h))) = aG - aE
	*(*int32)(unsafe.Add(a, uint32(i))) = aD - aB
	*(*int32)(unsafe.Add(a, uint32(j))) = aA - ay
	*(*int32)(unsafe.Add(a, uint32(k))) = ax - av
	*(*int32)(unsafe.Add(a, uint32(l))) = au - as
	*(*int32)(unsafe.Add(a, uint32(n))) = ar - ap
	*(*int32)(unsafe.Add(a, uint32(l0))) = ao - an
	aQ = l0 + 156
	b = 1
	aR = b5 << (uint(b) % 32)
	aS = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR - aS
	aT = l0 + 152
	aU = b4 << (uint(b) % 32)
	aV = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aU - aV
	aW = l0 + 148
	aX = b3 << (uint(b) % 32)
	aY = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aX - aY
	aZ = l0 + 144
	a0 = b2 << (uint(b) % 32)
	a1 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a0 - a1
	a2 = l0 + 140
	a3 = b1 << (uint(b) % 32)
	a4 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a3 - a4
	a5 = l0 + 136
	a6 = b0 << (uint(b) % 32)
	a7 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a6 - a7
	a8 = l0 + 132
	a9 = bZ << (uint(b) % 32)
	ba = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = a9 - ba
	bb = l0 + 128
	bc = bY << (uint(b) % 32)
	bd = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bc - bd
	be = l0 + 124
	bf = bX << (uint(b) % 32)
	bg = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bf - bg
	bh = b6 << (uint(b) % 32)
	bi = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = bh - bi
	*(*int32)(unsafe.Add(a, uint32(aL))) = aV + aU
	*(*int32)(unsafe.Add(a, uint32(aI))) = aX + aY
	*(*int32)(unsafe.Add(a, uint32(aF))) = a1 + a0
	*(*int32)(unsafe.Add(a, uint32(aC))) = a4 + a3
	*(*int32)(unsafe.Add(a, uint32(az))) = a7 + a6
	*(*int32)(unsafe.Add(a, uint32(aw))) = ba + a9
	*(*int32)(unsafe.Add(a, uint32(at))) = bd + bc
	*(*int32)(unsafe.Add(a, uint32(aq))) = bg + bf
	*(*int32)(unsafe.Add(a, uint32(y))) = bh + bi
	*(*int32)(unsafe.Add(a, uint32(aO))) = aS + aR
	return
}
func Fn27423(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, B, bj, C, D, bk, E, F, bl, G, H, bm, I, J, bn, K int32
	var L, bo, N, O, bp, P, Q, bq, R, S, br, T, U, bs, V, W int32
	var bt, X, Y, bu, Z, aa, bv, ab, ac, bw, ad, ae, bx, af, ag, by int32
	var ah, ai, bz, bA, aj, e, ak, bB, al, am, bC, f, g, h, i, j int32
	var k, l, n, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP int32
	var bQ, bR, bS, bT, bU, o, bV, bW, p, q, r, s, t, u, v, w int32
	var c, x, y, z, A, bX, bY, bZ, b0, b1, b2, b3, b4, b5, an, ao int32
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var aF, aG, aH, aI, aJ, aK, aL, aM, b6, aN, aO, aP, aQ, aR, b, aS int32
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var a9, ba, bb, bc, bd, be, bf, bg, bh, bi int32
	d = 40
	B = l1 + d
	bj = *(*int32)(unsafe.Add(a, uint32(B)))
	C = 4
	D = l1 + C
	bk = *(*int32)(unsafe.Add(a, uint32(D)))
	E = 44
	F = l1 + E
	bl = *(*int32)(unsafe.Add(a, uint32(F)))
	G = 8
	H = l1 + G
	bm = *(*int32)(unsafe.Add(a, uint32(H)))
	I = 48
	J = l1 + I
	bn = *(*int32)(unsafe.Add(a, uint32(J)))
	K = 12
	L = l1 + K
	bo = *(*int32)(unsafe.Add(a, uint32(L)))
	N = 52
	O = l1 + N
	bp = *(*int32)(unsafe.Add(a, uint32(O)))
	P = 16
	Q = l1 + P
	bq = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = 56
	S = l1 + R
	br = *(*int32)(unsafe.Add(a, uint32(S)))
	T = 20
	U = l1 + T
	bs = *(*int32)(unsafe.Add(a, uint32(U)))
	V = 60
	W = l1 + V
	bt = *(*int32)(unsafe.Add(a, uint32(W)))
	X = 24
	Y = l1 + X
	bu = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = -64
	aa = l1 - Z
	bv = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = 28
	ac = l1 + ab
	bw = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = 68
	ae = l1 + ad
	bx = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = 32
	ag = l1 + af
	by = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = 72
	ai = l1 + ah
	bz = *(*int32)(unsafe.Add(a, uint32(ai)))
	bA = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = 36
	e = l0 + aj
	ak = l1 + aj
	bB = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = 76
	am = l1 + al
	bC = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(e))) = bB + bC
	f = l0 + af
	*(*int32)(unsafe.Add(a, uint32(f))) = by + bz
	g = l0 + ab
	*(*int32)(unsafe.Add(a, uint32(g))) = bw + bx
	h = l0 + X
	*(*int32)(unsafe.Add(a, uint32(h))) = bu + bv
	i = l0 + T
	*(*int32)(unsafe.Add(a, uint32(i))) = bs + bt
	j = l0 + P
	*(*int32)(unsafe.Add(a, uint32(j))) = bq + br
	k = l0 + K
	*(*int32)(unsafe.Add(a, uint32(k))) = bo + bp
	l = l0 + G
	*(*int32)(unsafe.Add(a, uint32(l))) = bm + bn
	n = l0 + C
	*(*int32)(unsafe.Add(a, uint32(n))) = bk + bl
	*(*int32)(unsafe.Add(a, uint32(l0))) = bj + bA
	bD = *(*int32)(unsafe.Add(a, uint32(B)))
	bE = *(*int32)(unsafe.Add(a, uint32(D)))
	bF = *(*int32)(unsafe.Add(a, uint32(F)))
	bG = *(*int32)(unsafe.Add(a, uint32(H)))
	bH = *(*int32)(unsafe.Add(a, uint32(J)))
	bI = *(*int32)(unsafe.Add(a, uint32(L)))
	bJ = *(*int32)(unsafe.Add(a, uint32(O)))
	bK = *(*int32)(unsafe.Add(a, uint32(Q)))
	bL = *(*int32)(unsafe.Add(a, uint32(S)))
	bM = *(*int32)(unsafe.Add(a, uint32(U)))
	bN = *(*int32)(unsafe.Add(a, uint32(W)))
	bO = *(*int32)(unsafe.Add(a, uint32(Y)))
	bP = *(*int32)(unsafe.Add(a, uint32(aa)))
	bQ = *(*int32)(unsafe.Add(a, uint32(ac)))
	bR = *(*int32)(unsafe.Add(a, uint32(ae)))
	bS = *(*int32)(unsafe.Add(a, uint32(ag)))
	bT = *(*int32)(unsafe.Add(a, uint32(ai)))
	bU = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = l0 + al
	bV = *(*int32)(unsafe.Add(a, uint32(am)))
	bW = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(o))) = bV - bW
	p = l0 + ah
	*(*int32)(unsafe.Add(a, uint32(p))) = bT - bS
	q = l0 + ad
	*(*int32)(unsafe.Add(a, uint32(q))) = bR - bQ
	r = l0 - Z
	*(*int32)(unsafe.Add(a, uint32(r))) = bP - bO
	s = l0 + V
	*(*int32)(unsafe.Add(a, uint32(s))) = bN - bM
	t = l0 + R
	*(*int32)(unsafe.Add(a, uint32(t))) = bL - bK
	u = l0 + N
	*(*int32)(unsafe.Add(a, uint32(u))) = bJ - bI
	v = l0 + I
	*(*int32)(unsafe.Add(a, uint32(v))) = bH - bG
	w = l0 + E
	*(*int32)(unsafe.Add(a, uint32(w))) = bF - bE
	c = l0 + d
	*(*int32)(unsafe.Add(a, uint32(c))) = bD - bU
	x = 80
	y = l0 + x
	Fn27416(m, y, l0, l2+d)
	a = m.M
	Fn27416(m, c, c, l2)
	a = m.M
	z = 120
	A = l0 + z
	Fn27416(m, A, l2+z, l1+z)
	a = m.M
	Fn27416(m, l0, l1+x, l2+x)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(n)))
	bY = *(*int32)(unsafe.Add(a, uint32(l)))
	bZ = *(*int32)(unsafe.Add(a, uint32(k)))
	b0 = *(*int32)(unsafe.Add(a, uint32(j)))
	b1 = *(*int32)(unsafe.Add(a, uint32(i)))
	b2 = *(*int32)(unsafe.Add(a, uint32(h)))
	b3 = *(*int32)(unsafe.Add(a, uint32(g)))
	b4 = *(*int32)(unsafe.Add(a, uint32(f)))
	b5 = *(*int32)(unsafe.Add(a, uint32(e)))
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	ao = *(*int32)(unsafe.Add(a, uint32(y)))
	ap = *(*int32)(unsafe.Add(a, uint32(w)))
	aq = l0 + 84
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(v)))
	at = l0 + 88
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	aw = l0 + 92
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	az = l0 + 96
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	aC = l0 + 100
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(r)))
	aF = l0 + 104
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(q)))
	aI = l0 + 108
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(p)))
	aL = l0 + 112
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	aN = *(*int32)(unsafe.Add(a, uint32(o)))
	aO = l0 + 116
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aN + aP
	*(*int32)(unsafe.Add(a, uint32(p))) = aK + aM
	*(*int32)(unsafe.Add(a, uint32(q))) = aH + aJ
	*(*int32)(unsafe.Add(a, uint32(r))) = aE + aG
	*(*int32)(unsafe.Add(a, uint32(s))) = aB + aD
	*(*int32)(unsafe.Add(a, uint32(t))) = ay + aA
	*(*int32)(unsafe.Add(a, uint32(u))) = av + ax
	*(*int32)(unsafe.Add(a, uint32(v))) = as + au
	*(*int32)(unsafe.Add(a, uint32(w))) = ap + ar
	*(*int32)(unsafe.Add(a, uint32(c))) = an + ao
	*(*int32)(unsafe.Add(a, uint32(e))) = aP - aN
	*(*int32)(unsafe.Add(a, uint32(f))) = aM - aK
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ - aH
	*(*int32)(unsafe.Add(a, uint32(h))) = aG - aE
	*(*int32)(unsafe.Add(a, uint32(i))) = aD - aB
	*(*int32)(unsafe.Add(a, uint32(j))) = aA - ay
	*(*int32)(unsafe.Add(a, uint32(k))) = ax - av
	*(*int32)(unsafe.Add(a, uint32(l))) = au - as
	*(*int32)(unsafe.Add(a, uint32(n))) = ar - ap
	*(*int32)(unsafe.Add(a, uint32(l0))) = ao - an
	aQ = l0 + 156
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	b = 1
	aS = b5 << (uint(b) % 32)
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR + aS
	aT = l0 + 152
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = b4 << (uint(b) % 32)
	*(*int32)(unsafe.Add(a, uint32(aT))) = aU + aV
	aW = l0 + 148
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = b3 << (uint(b) % 32)
	*(*int32)(unsafe.Add(a, uint32(aW))) = aX + aY
	aZ = l0 + 144
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = b2 << (uint(b) % 32)
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a0 + a1
	a2 = l0 + 140
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = b1 << (uint(b) % 32)
	*(*int32)(unsafe.Add(a, uint32(a2))) = a3 + a4
	a5 = l0 + 136
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = b0 << (uint(b) % 32)
	*(*int32)(unsafe.Add(a, uint32(a5))) = a6 + a7
	a8 = l0 + 132
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = bZ << (uint(b) % 32)
	*(*int32)(unsafe.Add(a, uint32(a8))) = a9 + ba
	bb = l0 + 128
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = bY << (uint(b) % 32)
	*(*int32)(unsafe.Add(a, uint32(bb))) = bc + bd
	be = l0 + 124
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = bX << (uint(b) % 32)
	*(*int32)(unsafe.Add(a, uint32(be))) = bf + bg
	bh = *(*int32)(unsafe.Add(a, uint32(A)))
	bi = b6 << (uint(b) % 32)
	*(*int32)(unsafe.Add(a, uint32(A))) = bh + bi
	*(*int32)(unsafe.Add(a, uint32(aL))) = aV - aU
	*(*int32)(unsafe.Add(a, uint32(aI))) = aY - aX
	*(*int32)(unsafe.Add(a, uint32(aF))) = a1 - a0
	*(*int32)(unsafe.Add(a, uint32(aC))) = a4 - a3
	*(*int32)(unsafe.Add(a, uint32(az))) = a7 - a6
	*(*int32)(unsafe.Add(a, uint32(aw))) = ba - a9
	*(*int32)(unsafe.Add(a, uint32(at))) = bd - bc
	*(*int32)(unsafe.Add(a, uint32(aq))) = bg - bf
	*(*int32)(unsafe.Add(a, uint32(y))) = bi - bh
	*(*int32)(unsafe.Add(a, uint32(aO))) = aS - aR
	return
}
func Fn27533(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, ey, f, S, bD, ay, ez, H, aa, g, ab, j, bE, I, az, eA int32
	var aA, aB, ac, eB, eC, bF, eD, J, v, w, bG, bH, bI, n, o, x int32
	var bJ, bK, bL, bM, bN, bO, bP, y, bQ, ad, T, ae, bR, aC, eE, K int32
	var af, h, ag, k, bS, L, aD, eF, aE, aF, ah, eG, eH, bT, eI, N int32
	var z, A, bU, bV, bW, p, q, B, bX, bY, bZ, b0, b1, b2, b3, C int32
	var b4, ai, b5, eJ, eK, eL, eM, b6, aG, O, eN, U, b7, eO, b8, b9 int32
	var r, eP, eQ, eR, eS, eT, ca, V, P, cb, aH, Q, eU, W, cc, eV int32
	var cd, ce, s, eW, eX, eY, eZ, e0, cf, R, aj, cg, e1, t, e2, aI int32
	var e3, ch, ci, aJ, cj, ck, aK, cl, cm, D, cn, e4, aL, c, aM, co int32
	var e5, e6, cp, e7, e8, cq, e9, fa, cr, fb, fc, cs, fd, aN, fe, ff int32
	var ak, ct, fg, al, fh, aO, l, cu, X, fi, fj, am, cv, cw, cx, aP int32
	var cy, cz, E, cA, fk, aQ, d, aR, fl, fm, fn, cB, cC, fo, cD, fp int32
	var fq, cE, fr, fs, ft, cF, cG, fu, fv, cH, cI, fw, fx, aS, fy, fz int32
	var fA, cJ, u, cK, an, fB, fC, ao, e, aT, aU, cL, aV, cM, cN, F int32
	var cO, fD, aW, b, aX, Y, cP, cQ, fE, fF, cR, cS, fG, fH, cT, cU int32
	var fI, cV, aY, cW, aZ, fJ, fK, cX, cY, fL, cZ, fM, fN, c0, c1, fO int32
	var c2, c3, c4, c5, fP, fQ, c6, c7, fR, fS, fT, fU, a0, c8, fV, fW int32
	var c9, da, fX, db, fY, fZ, dc, dd, f0, f1, de, f2, f3, df, dg, f4 int32
	var f5, dh, di, f6, f7, dj, dk, f8, f9, dl, dm, ga, dn, do, gb, gc int32
	var dp, dq, gd, ap, a1, ge, gf, a2, dr, ds, dt, gg, du, aq, a3, gh int32
	var gi, a4, dv, dw, dx, dy, gj, gk, dz, dA, gl, gm, dB, gn, dC, a5 int32
	var gp, gq, dD, dE, gr, dF, gs, gt, dG, dH, gu, dI, gv, gw, dJ, dK int32
	var gx, gy, gz, gA, dL, gB, gC, dM, gD, a6, gE, gF, gG, gH, gI, gJ int32
	var gK, a7, ar, dN, gL, dO, gM, gN, as, dP, gO, gP, gQ, at, dQ, gR int32
	var au, dR, gS, dS, gT, gU, gV, gW, dT, gX, gY, Z, av, dU, gZ, G int32
	var g0, g1, g2, g3, g4, dV, g5, a8, g6, a9, ba, dW, g7, g8, g9, aw int64
	var ha, hb, ax, dX, bb, dY, hc, dZ, bc, d0, hd, d1, d2, bd, d3, he int64
	var hf, d4, d5, be, d6, hg, bf, bg, hh, d7, bh, hi, bi, d8, hj, d9 int64
	var bj, bk, hk, bl, ea, hl, bm, eb, hm, bn, ec, hn, bo, ed, ho, bp int64
	var ee, hp, bq, ef, hq, hr, br, eg, hs, bs, ht, bt, eh, hu, bu, ei int64
	var hv, ej, ek, el, bv, em, hw, bw, en, hx, bx, eo, hy, by, ep, hz int64
	var bz, eq, hA, bA, er, hB, bB, es, hC, et, eu, ev, bC, ew, hD, hE int64
	var ex int64
	_, _ = eA, eF
	i = 0
	ey = m.G0
	f = ey - 48
	m.G0 = f
	S = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if S == i {
		goto aH
	}
	bD = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if bD == 0 {
		goto aI
	}
	bQ = bD
aJ:
	ad = bQ
aK:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	ae = 0
	if T == ae {
		goto aL
	}
	bR = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if bR == 0 {
		goto aM
	}
	b4 = bR
aN:
	ai = b4
aO:
	if base.B2i32(ad == 2)&base.B2i32(ai == 1) == 0 {
		goto aP
	}
aQ:
	eJ = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+12)))
	eK = eJ | 2048
	*(*uint16)(unsafe.Add(a, uint32(l1)+12)) = uint16(eK)
	t = 0
l:
	e2 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+12)))
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+84)))
	e3 = e2&65534 | base.B2i32(aI != 0)
	*(*uint16)(unsafe.Add(a, uint32(l1)+12)) = uint16(e3)
	g2 = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	if 4294967294 < uint64(g2) {
		goto r
	}
	g3 = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	if 4294967294 < uint64(g3) {
		goto r
	}
	if l2&512 == 0 {
		goto s
	}
	g4 = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	if uint64(g4) < 4294967295 {
		goto s
	}
r:
	aJ = 1
	cj = base.B2i32(uint32((aI-257)&65535) < 3)
aR:
	dV = 28
	ck = 0
	if f == 0 {
		goto aS
	}
	cm = Fn27977(m, 24)
	a = m.M
	if cm == 0 {
		aL = ck
		goto t
	}
	D = cm
	cn = f
aT:
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = dV
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = cn
	e4 = 1
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(e4)
	*(*uint8)(unsafe.Add(a, uint32(D)+1)) = uint8(base.B2i32(f == 0))
	aL = D
t:
	c = aL
aU:
	if c == 0 {
		goto aV
	}
	co = l2 & 1024
	if l2&256 != 0 {
		goto aW
	}
	if co != 0 {
		goto aX
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	ha = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	if 4294967295 < uint64(ha) {
		ax = aw
		goto u
	}
	if 4294967295 < uint64(aw) {
		dX = aw
		goto aY
	}
	hb = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	if uint64(hb) < 4294967296 {
		goto b
	}
	ax = aw
u:
	if uint64(ax) < 4294967295 {
		goto m
	}
	dX = ax
aY:
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if e7 != 1 {
		goto v
	}
	bb = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if 18446744073709551607 < uint64(bb) {
		goto v
	}
	dY = bb + 8
	hc = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(dY) <= uint64(hc) {
		goto aZ
	}
v:
	e8 = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(e8)
m:
	dZ = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	if 4294967295 <= uint64(dZ) {
		goto a0
	}
a1:
	d1 = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	if uint64(d1) < 4294967295 {
		goto b
	}
	d2 = d1
a2:
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if fb != 1 {
		goto w
	}
	bd = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if 18446744073709551607 < uint64(bd) {
		goto w
	}
	d3 = bd + 8
	he = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(d3) <= uint64(he) {
		goto a3
	}
w:
	fc = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(fc)
b:
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if fd != 0 {
		goto a4
	}
	aN = l0 + 8
	if aN != 0 {
		goto a5
	}
a6:
	if c != 0 {
		goto a7
	}
x:
	if t != 0 {
		goto a8
	}
j:
	G = -1
a:
	m.G0 = f + 48
	return G
y:
	eL = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+12)))
	eM = eL & 63487
	*(*uint16)(unsafe.Add(a, uint32(l1)+12)) = uint16(eM)
	if ad == 2 {
		goto a9
	}
	P = i
ba:
	if l2&256 != 0 {
		goto bb
	}
	if ai != 2 {
		goto bc
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	aH = l0 + 8
	Q = 0
	eU = m.G0
	W = eU - 16
	m.G0 = W
	cc = Fn27671(m, cb, W+12, 64, Q)
	a = m.M
	if cc == Q {
		R = Q
		goto n
	}
	eV = *(*int32)(unsafe.Add(a, uint32(W)+12))
	cd = eV + 5
	if 65536 <= uint32(cd) {
		goto bd
	}
	ce = 0
	s = Fn27516(m, ce, base.I64_extend_i32_u(cd))
	a = m.M
	if s == ce {
		goto be
	}
	Fn27523(m, s, 1)
	a = m.M
	eW = Fn27668(m, cb)
	a = m.M
	Fn27521(m, s, eW)
	a = m.M
	eX = *(*int32)(unsafe.Add(a, uint32(W)+12))
	Fn27519(m, s, cc, eX)
	a = m.M
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if eY == 0 {
		goto bf
	}
	g1 = Fn27518(m, s)
	a = m.M
	eZ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	e0 = Fn27557(m, 25461, base.I32_wrap_i64(g1)&65535, eZ)
	a = m.M
	cf = e0
bg:
	Fn27507(m, s)
	a = m.M
	R = cf
n:
	m.G0 = W + 16
	if R == 0 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = P
	t = R
	goto l
aH:
	ad = 1
	goto aK
aI:
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(S)+4)))
	if ay == 0 {
		goto bi
	}
	ez = *(*int32)(unsafe.Add(a, uint32(S)))
	H = 0
	aa = 1
	g = i
bj:
	ab = H + ez
	j = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if 0 <= base.I32_extend8_s(j) {
		goto bk
	}
	I = 1
	az = 0
	eA = base.B2i32(j&224 == 192)
	if j&224 == 192 {
		aA = az
		aB = I
		goto z
	}
	if j&240 == 224 {
		goto bl
	}
	if j&248 != 240 {
		goto bm
	}
	aA = az
	aB = 3
z:
	ac = aB + H
	if uint32(ay) <= uint32(ac) {
		goto bn
	}
	eB = int32(*(*int8)(unsafe.Add(a, uint32(ab)+1)))
	if -64 <= eB {
		goto bo
	}
	if j&224 == 192 {
		goto bp
	}
	eC = int32(*(*int8)(unsafe.Add(a, uint32(ab)+2)))
	if -65 < eC {
		goto bq
	}
	if aA != 0 {
		goto br
	}
	bF = 0
	eD = int32(*(*int8)(unsafe.Add(a, uint32(ab)+3)))
	if -64 <= eD {
		n = bF
		o = g
		x = I
		goto c
	}
	J = ac
	v = bF
	w = g
d:
	bG = J + 1
	if uint32(bG) < uint32(ay) {
		H = bG
		aa = v
		g = w
		goto bj
	}
	bH = v
	bI = w
bs:
	n = bH
	o = bI
	x = 0
c:
	switch i {
	case 0:
		goto bt
	case 1:
		goto bu
	case 2, 3:
		goto bv
	default:
		y = 4
	case 5:
		goto bw
	}
e:
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = y
	bQ = y
	goto aJ
bi:
	bH = 1
	bI = i
	goto bs
bk:
	if 31 < uint32(j) {
		J = H
		v = aa
		w = g
		goto d
	}
	if int32(1)<<(uint(j)%32)&9728 != 0 {
		goto bx
	}
	bE = 0
by:
	if bE != 0 {
		J = H
		v = aa
		w = g
		goto d
	}
	J = H
	v = aa
	w = 1
	goto d
bx:
	bE = base.B2i32(uint32(j) <= 13)
	goto by
bl:
	aA = 1
	aB = 2
	goto z
bm:
	n = az
	o = g
	x = I
	goto c
bn:
	n = 0
	o = g
	x = I
	goto c
bo:
	n = 0
	o = g
	x = I
	goto c
bp:
	J = ac
	v = 0
	w = g
	goto d
bq:
	n = 0
	o = g
	x = I
	goto c
br:
	J = ac
	v = 0
	w = g
	goto d
bw:
	y = 5
	goto e
bt:
	bM = 1
	if (n^-1|o)&bM == 0 {
		y = bM
		goto e
	}
	bN = 4
	if n&o != 0 {
		goto bz
	}
	bO = 3
bA:
	if x != 0 {
		goto bB
	}
	bP = bO
bC:
	y = bP
	goto e
bu:
	if o != 0 {
		goto bD
	}
	bK = 1
bE:
	if n != 0 {
		goto bF
	}
	bL = 5
bG:
	y = bL
	goto e
bv:
	if x != 0 {
		goto bH
	}
	bJ = 2
bI:
	y = bJ
	goto e
bH:
	bJ = 5
	goto bI
bD:
	bK = 5
	goto bE
bF:
	bL = bK
	goto bG
bz:
	bO = bN
	goto bA
bB:
	bP = bN
	goto bC
aL:
	ai = 1
	goto aO
aM:
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(T)+4)))
	if aC == 0 {
		goto bJ
	}
	eE = *(*int32)(unsafe.Add(a, uint32(T)))
	K = 0
	af = 1
	h = ae
bK:
	ag = K + eE
	k = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if 0 <= base.I32_extend8_s(k) {
		goto bL
	}
	L = 1
	aD = 0
	eF = base.B2i32(k&224 == 192)
	if k&224 == 192 {
		aE = aD
		aF = L
		goto A
	}
	if k&240 == 224 {
		goto bM
	}
	if k&248 != 240 {
		goto bN
	}
	aE = aD
	aF = 3
A:
	ah = aF + K
	if uint32(aC) <= uint32(ah) {
		goto bO
	}
	eG = int32(*(*int8)(unsafe.Add(a, uint32(ag)+1)))
	if -64 <= eG {
		goto bP
	}
	if k&224 == 192 {
		goto bQ
	}
	eH = int32(*(*int8)(unsafe.Add(a, uint32(ag)+2)))
	if -65 < eH {
		goto bR
	}
	if aE != 0 {
		goto bS
	}
	bT = 0
	eI = int32(*(*int8)(unsafe.Add(a, uint32(ag)+3)))
	if -64 <= eI {
		p = bT
		q = h
		B = L
		goto f
	}
	N = ah
	z = bT
	A = h
g:
	bU = N + 1
	if uint32(bU) < uint32(aC) {
		K = bU
		af = z
		h = A
		goto bK
	}
	bV = z
	bW = A
bT:
	p = bV
	q = bW
	B = 0
f:
	switch ae {
	case 0:
		goto bU
	case 1:
		goto bV
	case 2, 3:
		goto bW
	default:
		C = 4
	case 5:
		goto bX
	}
h:
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = C
	b4 = C
	goto aN
bJ:
	bV = 1
	bW = ae
	goto bT
bL:
	if 31 < uint32(k) {
		N = K
		z = af
		A = h
		goto g
	}
	if int32(1)<<(uint(k)%32)&9728 != 0 {
		goto bY
	}
	bS = 0
bZ:
	if bS != 0 {
		N = K
		z = af
		A = h
		goto g
	}
	N = K
	z = af
	A = 1
	goto g
bY:
	bS = base.B2i32(uint32(k) <= 13)
	goto bZ
bM:
	aE = 1
	aF = 2
	goto A
bN:
	p = aD
	q = h
	B = L
	goto f
bO:
	p = 0
	q = h
	B = L
	goto f
bP:
	p = 0
	q = h
	B = L
	goto f
bQ:
	N = ah
	z = 0
	A = h
	goto g
bR:
	p = 0
	q = h
	B = L
	goto f
bS:
	N = ah
	z = 0
	A = h
	goto g
bX:
	C = 5
	goto h
bU:
	b0 = 1
	if (p^-1|q)&b0 == 0 {
		C = b0
		goto h
	}
	b1 = 4
	if p&q != 0 {
		goto b0
	}
	b2 = 3
b1:
	if B != 0 {
		goto b2
	}
	b3 = b2
b3:
	C = b3
	goto h
bV:
	if q != 0 {
		goto b4
	}
	bY = 1
b5:
	if p != 0 {
		goto b6
	}
	bZ = 5
b7:
	C = bZ
	goto h
bW:
	if B != 0 {
		goto b8
	}
	bX = 2
b9:
	C = bX
	goto h
b8:
	bX = 5
	goto b9
b4:
	bY = 5
	goto b5
b6:
	bZ = bY
	goto b7
b0:
	b2 = b1
	goto b1
b2:
	b3 = b1
	goto b3
aP:
	b5 = 1
	if uint32(b5) < uint32(ad-b5) {
		goto y
	}
	if ai != 2 {
		goto y
	}
	goto aQ
a9:
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	aG = l0 + 8
	O = 0
	eN = m.G0
	U = eN - 16
	m.G0 = U
	b7 = Fn27671(m, b6, U+12, 64, O)
	a = m.M
	if b7 == O {
		V = O
		goto o
	}
	eO = *(*int32)(unsafe.Add(a, uint32(U)+12))
	b8 = eO + 5
	if 65536 <= uint32(b8) {
		goto ca
	}
	b9 = 0
	r = Fn27516(m, b9, base.I64_extend_i32_u(b8))
	a = m.M
	if r == b9 {
		goto cb
	}
	Fn27523(m, r, 1)
	a = m.M
	eP = Fn27668(m, b6)
	a = m.M
	Fn27521(m, r, eP)
	a = m.M
	eQ = *(*int32)(unsafe.Add(a, uint32(U)+12))
	Fn27519(m, r, b7, eQ)
	a = m.M
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if eR == 0 {
		goto cc
	}
	g0 = Fn27518(m, r)
	a = m.M
	eS = *(*int32)(unsafe.Add(a, uint32(r)+4))
	eT = Fn27557(m, 28789, base.I32_wrap_i64(g0)&65535, eS)
	a = m.M
	ca = eT
cd:
	Fn27507(m, r)
	a = m.M
	V = ca
o:
	m.G0 = U + 16
	if V == 0 {
		goto j
	}
	P = V
	goto ba
ca:
	Fn27552(m, aG, 18, 0)
	a = m.M
	V = O
	goto o
cb:
	Fn27552(m, aG, 14, 0)
	a = m.M
	V = O
	goto o
cc:
	Fn27552(m, aG, 20, 0)
	a = m.M
	ca = O
	goto cd
bb:
	t = P
	goto l
bc:
	t = P
	goto l
bd:
	Fn27552(m, aH, 18, 0)
	a = m.M
	R = Q
	goto n
be:
	Fn27552(m, aH, 14, 0)
	a = m.M
	R = Q
	goto n
bf:
	Fn27552(m, aH, 20, 0)
	a = m.M
	cf = Q
	goto bg
bh:
	if P != 0 {
		goto ce
	}
cf:
	G = -1
	goto a
ce:
	aj = P
cg:
	cg = *(*int32)(unsafe.Add(a, uint32(aj)))
	e1 = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	Fn27978(m, e1)
	a = m.M
	Fn27978(m, aj)
	a = m.M
	if cg != 0 {
		aj = cg
		goto cg
	}
	goto cf
k:
	if Z != 0 {
		goto ch
	}
B:
	G = -1
	goto a
p:
	d9 = 46
	cL = 0
	if f == 0 {
		goto ci
	}
	cN = Fn27977(m, 24)
	a = m.M
	if cN == 0 {
		aW = cL
		goto C
	}
	F = cN
	cO = f
cj:
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = d9
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = cO
	fD = 1
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(fD)
	*(*uint8)(unsafe.Add(a, uint32(F)+1)) = uint8(base.B2i32(f == 0))
	aW = F
C:
	b = aW
ck:
	if b == 0 {
		goto cl
	}
	Y = l2 & 256
	if Y != 0 {
		goto cm
	}
	cP = 9355682
cn:
	cQ = 4
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if fE != 1 {
		goto D
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bk = bj + base.I64_extend_i32_u(cQ)
	if uint64(bk) < uint64(bj) {
		goto D
	}
	hk = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(bk) <= uint64(hk) {
		goto co
	}
D:
	fF = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(fF)
E:
	if Y == 0 {
		goto cp
	}
cq:
	cV = 45
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+10)))
	if uint32(aY) <= uint32(cV) {
		goto cr
	}
	cW = aY
cs:
	if aT != 0 {
		goto ct
	}
	aZ = aY
cu:
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if fJ != 1 {
		goto F
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551613 < uint64(bm) {
		goto F
	}
	eb = bm + 2
	hm = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(eb) <= uint64(hm) {
		goto cv
	}
F:
	fK = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(fK)
G:
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+12)))
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if fM != 1 {
		goto H
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551613 < uint64(bn) {
		goto H
	}
	ec = bn + 2
	hn = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(ec) <= uint64(hn) {
		goto cw
	}
H:
	fN = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(fN)
I:
	if ao != 0 {
		goto cx
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if 4294967293 < uint32(c2) {
		goto cy
	}
	c3 = c2
cz:
	c4 = c3
cA:
	c5 = c4 & 65535
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if fP != 1 {
		goto J
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551613 < uint64(bo) {
		goto J
	}
	ed = bo + 2
	ho = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(ed) <= uint64(ho) {
		goto cB
	}
J:
	fQ = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(fQ)
K:
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if fS&8 != 0 {
		goto cC
	}
	fT = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+20)))
	fU = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+22)))
	a0 = fT
	c8 = fU
cD:
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if fV != 1 {
		goto L
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551613 < uint64(bp) {
		goto L
	}
	ee = bp + 2
	hp = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(ee) <= uint64(hp) {
		goto cE
	}
L:
	fW = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(fW)
M:
	db = c8 & 65535
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if fY != 1 {
		goto N
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551613 < uint64(bq) {
		goto N
	}
	ef = bq + 2
	hq = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(ef) <= uint64(hq) {
		goto cF
	}
N:
	fZ = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(fZ)
O:
	if ao != 0 {
		goto cG
	}
cH:
	f1 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	de = f1
cI:
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if f2 != 1 {
		goto P
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551611 < uint64(br) {
		goto P
	}
	eg = br + 4
	hs = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(eg) <= uint64(hs) {
		goto cJ
	}
P:
	f3 = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(f3)
Q:
	bs = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	if Y != 0 {
		goto cK
	}
	if 4294967294 < uint64(bs) {
		di = -1
		goto cL
	}
cM:
	di = base.I32_wrap_i64(bs)
cL:
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if f6 != 1 {
		goto R
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551611 < uint64(bu) {
		goto R
	}
	ei = bu + 4
	hv = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(ei) <= uint64(hv) {
		goto cN
	}
R:
	f7 = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(f7)
S:
	ej = 4294967295
	ek = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	if uint64(ej) <= uint64(ek) {
		goto cO
	}
	el = ek
cP:
	dk = base.I32_wrap_i64(el)
cQ:
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if f8 != 1 {
		goto T
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551611 < uint64(bv) {
		goto T
	}
	em = bv + 4
	hw = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(em) <= uint64(hw) {
		goto cR
	}
T:
	f9 = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(f9)
U:
	dm = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if dm != 0 {
		goto cS
	}
	dn = 0
cT:
	do = dn & 65535
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if gb != 1 {
		goto V
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551613 < uint64(bw) {
		goto V
	}
	en = bw + 2
	hx = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(en) <= uint64(hx) {
		goto cU
	}
V:
	gc = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(gc)
W:
	if e == 0 {
		goto cV
	}
	ap = e
	a1 = 0
cW:
	ge = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if 768&ge != 0 {
		goto cX
	}
	a2 = a1
cY:
	dr = *(*int32)(unsafe.Add(a, uint32(ap)))
	if dr != 0 {
		ap = dr
		a1 = a2
		goto cW
	}
	ds = a2
cZ:
	dt = ds & 65535
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if gg&8 != 0 {
		goto c0
	}
	du = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if du == 0 {
		goto c1
	}
	aq = du
	a3 = 0
c2:
	gh = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if l2&768&gh != 0 {
		goto c3
	}
	a4 = a3
c4:
	dv = *(*int32)(unsafe.Add(a, uint32(aq)))
	if dv != 0 {
		aq = dv
		a3 = a4
		goto c2
	}
	dw = a4
c5:
	dx = dw&65535 + dt
c6:
	dy = dx & 65535
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if gj != 1 {
		goto X
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551613 < uint64(bx) {
		goto X
	}
	eo = bx + 2
	hy = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(eo) <= uint64(hy) {
		goto c7
	}
X:
	gk = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(gk)
Y:
	if Y == 0 {
		goto c8
	}
c9:
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if gD == 0 {
		goto da
	}
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if gG == 1 {
		goto db
	}
	ex = 0
dc:
	gH = Fn27591(m, l0, f, ex)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto i
	}
	if b != 0 {
		goto dd
	}
de:
	a7 = -1
	if gH < 0 {
		goto df
	}
	dO = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if dO == 0 {
		goto Z
	}
	gM = Fn27674(m, l0, dO)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto i
	}
	if 0 <= gM {
		goto Z
	}
	if e != 0 {
		goto dg
	}
dh:
	G = a7
	goto a
aa:
	d5 = 7
	cx = 0
	if f == 0 {
		goto di
	}
	cz = Fn27977(m, 24)
	a = m.M
	if cz == 0 {
		aQ = cx
		goto ab
	}
	E = cz
	cA = f
dj:
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = d5
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = cA
	fk = 1
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(fk)
	*(*uint8)(unsafe.Add(a, uint32(E)+1)) = uint8(base.B2i32(f == 0))
	aQ = E
ab:
	d = aQ
dk:
	if d == 0 {
		goto dl
	}
	fl = 2
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if fm != 1 {
		goto ac
	}
	be = *(*int64)(unsafe.Add(a, uint32(d)+16))
	if 18446744073709551613 < uint64(be) {
		goto ac
	}
	d6 = be + 2
	hg = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if uint64(d6) <= uint64(hg) {
		goto dm
	}
ac:
	fn = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(fn)
ad:
	cD = 2
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if fp != 1 {
		goto ae
	}
	bf = *(*int64)(unsafe.Add(a, uint32(d)+16))
	bg = bf + base.I64_extend_i32_u(cD)
	if uint64(bg) < uint64(bf) {
		goto ae
	}
	hh = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if uint64(bg) <= uint64(hh) {
		goto dn
	}
ae:
	fq = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(fq)
af:
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+84)))
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if fs != 1 {
		goto ag
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	bh = d7 + 1
	if bh == 0 {
		goto ag
	}
	hi = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if uint64(bh) <= uint64(hi) {
		goto do
	}
ag:
	ft = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ft)
ah:
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+16)))
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if fu != 1 {
		goto ai
	}
	bi = *(*int64)(unsafe.Add(a, uint32(d)+16))
	if 18446744073709551613 < uint64(bi) {
		goto ai
	}
	d8 = bi + 2
	hj = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if uint64(d8) <= uint64(hj) {
		goto dp
	}
ai:
	fv = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(fv)
aj:
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if fx == 0 {
		goto dq
	}
	fA = 39169
	cJ = 7
	u = Fn27977(m, 16)
	a = m.M
	if u == 0 {
		goto dr
	}
	*(*uint16)(unsafe.Add(a, uint32(u)+10)) = uint16(cJ)
	*(*uint16)(unsafe.Add(a, uint32(u)+8)) = uint16(fA)
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 768
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	cK = Fn27592(m, f, cJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = cK
	if cK != 0 {
		goto ds
	}
	Fn27978(m, u)
	a = m.M
	an = 0
ak:
	if d != 0 {
		goto dt
	}
du:
	*(*int32)(unsafe.Add(a, uint32(an))) = am
	ao = 1
	e = an
	aT = cv
	aU = cw
	goto p
dv:
	if 2 < uint32(ch) {
		ao = 0
		e = t
		aT = i
		aU = i
		goto p
	}
	am = t
	cv = i
	cw = i
	goto aa
s:
	ch = (aI - 257) & 65535
	ci = 1280
	if l2&ci != ci {
		goto dv
	}
	aJ = i
	cj = base.B2i32(uint32(ch) < 3)
	goto aR
a4:
	al = 1
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if fh == al {
		goto dw
	}
	d4 = 0
dx:
	aO = base.I32_wrap_i64(d4) & 65535
	l = Fn27977(m, 16)
	a = m.M
	if l == 0 {
		goto dy
	}
	*(*uint16)(unsafe.Add(a, uint32(l)+10)) = uint16(aO)
	*(*uint16)(unsafe.Add(a, uint32(l)+8)) = uint16(al)
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 768
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	if aO != 0 {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 0
dA:
	X = l
al:
	if c != 0 {
		goto dB
	}
dC:
	*(*int32)(unsafe.Add(a, uint32(X))) = t
	if cj != 0 {
		am = X
		cv = aJ
		cw = al
		goto aa
	}
	ao = 0
	e = X
	aT = aJ
	aU = al
	goto p
aS:
	aK = Fn27977(m, base.I32_wrap_i64(dV))
	a = m.M
	if aK == 0 {
		aL = ck
		goto t
	}
	cl = Fn27977(m, 24)
	a = m.M
	if cl != 0 {
		D = cl
		cn = aK
		goto aT
	}
	Fn27978(m, aK)
	a = m.M
	c = 0
	goto aU
aV:
	aM = l0 + 8
	if aM != 0 {
		goto dD
	}
dE:
	goto x
dD:
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(aM))) = 14
	goto dE
aW:
	if co != 0 {
		goto dF
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	g6 = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	if 4294967295 < uint64(g6) {
		a9 = a8
		goto am
	}
	if uint64(a8) < 4294967296 {
		goto b
	}
	a9 = a8
am:
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if e5 != 1 {
		goto an
	}
	ba = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if 18446744073709551607 < uint64(ba) {
		goto an
	}
	dW = ba + 8
	g7 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(dW) <= uint64(g7) {
		goto dG
	}
an:
	e6 = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(e6)
ao:
	g8 = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	d2 = g8
	goto a2
dF:
	g5 = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	a9 = g5
	goto am
dG:
	cp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if cp == 0 {
		goto ao
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dW
	*(*int64)(unsafe.Add(a, uint32(cp+base.I32_wrap_i64(ba)))) = a9
	goto ao
aX:
	g9 = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	ax = g9
	goto u
aZ:
	cq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if cq == 0 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dY
	*(*int64)(unsafe.Add(a, uint32(cq+base.I32_wrap_i64(bb)))) = dX
	goto m
a0:
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if e9 != 1 {
		goto ap
	}
	bc = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if 18446744073709551607 < uint64(bc) {
		goto ap
	}
	d0 = bc + 8
	hd = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(d0) <= uint64(hd) {
		goto dH
	}
ap:
	fa = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(fa)
aq:
	goto a1
dH:
	cr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if cr == 0 {
		goto aq
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d0
	*(*int64)(unsafe.Add(a, uint32(cr+base.I32_wrap_i64(bc)))) = dZ
	goto aq
a3:
	cs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if cs == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d3
	*(*int64)(unsafe.Add(a, uint32(cs+base.I32_wrap_i64(bd)))) = d2
	goto b
a5:
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(aN))) = 20
	goto a6
a7:
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if fe == 1 {
		goto dI
	}
dJ:
	Fn27978(m, c)
	a = m.M
	goto x
dI:
	ff = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn27978(m, ff)
	a = m.M
	goto dJ
a8:
	ak = t
dK:
	ct = *(*int32)(unsafe.Add(a, uint32(ak)))
	fg = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	Fn27978(m, fg)
	a = m.M
	Fn27978(m, ak)
	a = m.M
	if ct != 0 {
		ak = ct
		goto dK
	}
	goto j
dw:
	hf = *(*int64)(unsafe.Add(a, uint32(c)+16))
	d4 = hf
	goto dx
dy:
	X = 0
	goto al
dz:
	cu = Fn27592(m, f, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = cu
	if cu != 0 {
		goto dA
	}
	Fn27978(m, l)
	a = m.M
	X = 0
	goto al
dB:
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if fi == 1 {
		goto dL
	}
dM:
	Fn27978(m, c)
	a = m.M
	goto dC
dL:
	fj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn27978(m, fj)
	a = m.M
	goto dM
di:
	aP = Fn27977(m, base.I32_wrap_i64(d5))
	a = m.M
	if aP == 0 {
		aQ = cx
		goto ab
	}
	cy = Fn27977(m, 24)
	a = m.M
	if cy != 0 {
		E = cy
		cA = aP
		goto dj
	}
	Fn27978(m, aP)
	a = m.M
	d = 0
	goto dk
dl:
	aR = l0 + 8
	if aR != 0 {
		goto dN
	}
dO:
	Z = am
	goto k
dN:
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(aR))) = 14
	goto dO
dm:
	cB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if cB == 0 {
		goto ad
	}
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = d6
	cC = cB + base.I32_wrap_i64(be)
	fo = 0
	*(*uint8)(unsafe.Add(a, uint32(cC)+1)) = uint8(fo)
	*(*uint8)(unsafe.Add(a, uint32(cC))) = uint8(fl)
	goto ad
dn:
	cE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if cE == 0 {
		goto af
	}
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bg
	base.MemoryCopy(m, cE+base.I32_wrap_i64(bf), int32(9117541), cD)
	goto af
do:
	cF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if cF == 0 {
		goto ah
	}
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bh
	*(*uint8)(unsafe.Add(a, uint32(cF+base.I32_wrap_i64(d7)))) = uint8(fr)
	goto ah
dp:
	cH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if cH == 0 {
		goto aj
	}
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = d8
	cI = cH + base.I32_wrap_i64(bi)
	fw = int32(uint32(cG) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(cI)+1)) = uint8(fw)
	*(*uint8)(unsafe.Add(a, uint32(cI))) = uint8(cG)
	goto aj
dq:
	aS = l0 + 8
	if aS != 0 {
		goto dP
	}
dQ:
	if d != 0 {
		goto dR
	}
dS:
	Z = am
	goto k
dP:
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(aS))) = 20
	goto dQ
dR:
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if fy == 1 {
		goto dT
	}
dU:
	Fn27978(m, d)
	a = m.M
	goto dS
dT:
	fz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn27978(m, fz)
	a = m.M
	goto dU
dr:
	an = 0
	goto ak
ds:
	an = u
	goto ak
dt:
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if fB == 1 {
		goto dV
	}
dW:
	Fn27978(m, d)
	a = m.M
	goto du
dV:
	fC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn27978(m, fC)
	a = m.M
	goto dW
ci:
	aV = Fn27977(m, base.I32_wrap_i64(d9))
	a = m.M
	if aV == 0 {
		aW = cL
		goto C
	}
	cM = Fn27977(m, 24)
	a = m.M
	if cM != 0 {
		F = cM
		cO = aV
		goto cj
	}
	Fn27978(m, aV)
	a = m.M
	b = 0
	goto ck
cl:
	aX = l0 + 8
	if aX != 0 {
		goto dX
	}
dY:
	Z = e
	goto k
dX:
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(aX))) = 14
	goto dY
cm:
	cP = 9355677
	goto cn
co:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cR == 0 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bk
	base.MemoryCopy(m, cR+base.I32_wrap_i64(bj), cP, cQ)
	goto E
cp:
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+8)))
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if fG != 1 {
		goto ar
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551613 < uint64(bl) {
		goto ar
	}
	ea = bl + 2
	hl = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(ea) <= uint64(hl) {
		goto dZ
	}
ar:
	fH = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(fH)
as:
	goto cq
dZ:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cT == 0 {
		goto as
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ea
	cU = cT + base.I32_wrap_i64(bl)
	fI = int32(uint32(cS) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(cU)+1)) = uint8(fI)
	*(*uint8)(unsafe.Add(a, uint32(cU))) = uint8(cS)
	goto as
cr:
	cW = cV
	goto cs
ct:
	aZ = cW
	goto cu
cv:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cX == 0 {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eb
	cY = cX + base.I32_wrap_i64(bm)
	fL = int32(uint32(aZ) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(cY)+1)) = uint8(fL)
	*(*uint8)(unsafe.Add(a, uint32(cY))) = uint8(aZ)
	goto G
cw:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c0 == 0 {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ec
	c1 = c0 + base.I32_wrap_i64(bn)
	fO = int32(uint32(cZ) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(c1)+1)) = uint8(fO)
	*(*uint8)(unsafe.Add(a, uint32(c1))) = uint8(cZ)
	goto I
cx:
	c4 = 99
	goto cA
cy:
	c3 = 8
	goto cz
cB:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c6 == 0 {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ed
	c7 = c6 + base.I32_wrap_i64(bo)
	fR = int32(uint32(c5) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(c7)+1)) = uint8(fR)
	*(*uint8)(unsafe.Add(a, uint32(c7))) = uint8(c5)
	goto K
cC:
	a0 = 48128
	c8 = 8600
	goto cD
cE:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c9 == 0 {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ee
	da = c9 + base.I32_wrap_i64(bp)
	fX = int32(uint32(a0) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(da)+1)) = uint8(fX)
	*(*uint8)(unsafe.Add(a, uint32(da))) = uint8(a0)
	goto M
cF:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if dc == 0 {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ef
	dd = dc + base.I32_wrap_i64(bq)
	f0 = int32(uint32(db) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(dd)+1)) = uint8(f0)
	*(*uint8)(unsafe.Add(a, uint32(dd))) = uint8(db)
	goto O
cG:
	hr = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	if uint64(hr) < 20 {
		de = 0
		goto cI
	}
	goto cH
cJ:
	df = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if df == 0 {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eg
	*(*int32)(unsafe.Add(a, uint32(df+base.I32_wrap_i64(br)))) = de
	goto Q
cK:
	if uint64(bs) <= 4294967294 {
		goto d0
	}
d1:
	dg = -1
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if f4 != 1 {
		goto at
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551611 < uint64(bt) {
		goto at
	}
	eh = bt + 4
	hu = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(eh) <= uint64(hu) {
		goto d2
	}
at:
	f5 = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(f5)
au:
	dk = dg
	goto cQ
d0:
	ht = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	if uint64(ht) < 4294967295 {
		goto cM
	}
	goto d1
d2:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if dh == 0 {
		goto au
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eh
	*(*int32)(unsafe.Add(a, uint32(dh+base.I32_wrap_i64(bt)))) = dg
	goto au
cN:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if dj == 0 {
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ei
	*(*int32)(unsafe.Add(a, uint32(dj+base.I32_wrap_i64(bu)))) = di
	goto S
cO:
	el = ej
	goto cP
cR:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if dl == 0 {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = em
	*(*int32)(unsafe.Add(a, uint32(dl+base.I32_wrap_i64(bv)))) = dk
	goto U
cS:
	ga = int32(*(*uint16)(unsafe.Add(a, uint32(dm)+4)))
	dn = ga
	goto cT
cU:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if dp == 0 {
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = en
	dq = dp + base.I32_wrap_i64(bw)
	gd = int32(uint32(do) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(dq)+1)) = uint8(gd)
	*(*uint8)(unsafe.Add(a, uint32(dq))) = uint8(do)
	goto W
cV:
	ds = 0
	goto cZ
cX:
	gf = int32(*(*uint16)(unsafe.Add(a, uint32(ap)+10)))
	a2 = a1 + gf + 4
	goto cY
c0:
	dx = dt
	goto c6
c1:
	dw = 0
	goto c5
c3:
	gi = int32(*(*uint16)(unsafe.Add(a, uint32(aq)+10)))
	a4 = a3 + gi + 4
	goto c4
c7:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if dz == 0 {
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eo
	dA = dz + base.I32_wrap_i64(bx)
	gl = int32(uint32(dy) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(dA)+1)) = uint8(gl)
	*(*uint8)(unsafe.Add(a, uint32(dA))) = uint8(dy)
	goto Y
c8:
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if gm&8 != 0 {
		goto d3
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if dB != 0 {
		goto d4
	}
	dC = 0
d5:
	a5 = dC & 65535
d6:
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if gp != 1 {
		goto av
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551613 < uint64(by) {
		goto av
	}
	ep = by + 2
	hz = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(ep) <= uint64(hz) {
		goto d7
	}
av:
	gq = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(gq)
aw:
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+60)))
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if gs != 1 {
		goto ax
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551613 < uint64(bz) {
		goto ax
	}
	eq = bz + 2
	hA = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(eq) <= uint64(hA) {
		goto d8
	}
ax:
	gt = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(gt)
ay:
	dI = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+64)))
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if gv != 1 {
		goto az
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551613 < uint64(bA) {
		goto az
	}
	er = bA + 2
	hB = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(er) <= uint64(hB) {
		goto d9
	}
az:
	gw = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(gw)
aA:
	gy = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if gz != 1 {
		goto aB
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551611 < uint64(bB) {
		goto aB
	}
	es = bB + 4
	hC = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(es) <= uint64(hC) {
		goto ea
	}
aB:
	gA = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(gA)
aC:
	et = 4294967295
	eu = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	if uint64(et) <= uint64(eu) {
		goto eb
	}
	ev = eu
ec:
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if gB != 1 {
		goto aD
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551611 < uint64(bC) {
		goto aD
	}
	ew = bC + 4
	hD = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(ew) <= uint64(hD) {
		goto ed
	}
aD:
	gC = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(gC)
aE:
	goto c9
d3:
	a5 = 0
	goto d6
d4:
	gn = int32(*(*uint16)(unsafe.Add(a, uint32(dB)+4)))
	dC = gn
	goto d5
d7:
	dD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if dD == 0 {
		goto aw
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ep
	dE = dD + base.I32_wrap_i64(by)
	gr = int32(uint32(a5) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(dE)+1)) = uint8(gr)
	*(*uint8)(unsafe.Add(a, uint32(dE))) = uint8(a5)
	goto aw
d8:
	dG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if dG == 0 {
		goto ay
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eq
	dH = dG + base.I32_wrap_i64(bz)
	gu = int32(uint32(dF) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(dH)+1)) = uint8(gu)
	*(*uint8)(unsafe.Add(a, uint32(dH))) = uint8(dF)
	goto ay
d9:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if dJ == 0 {
		goto aA
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = er
	dK = dJ + base.I32_wrap_i64(bA)
	gx = int32(uint32(dI) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(dK)+1)) = uint8(gx)
	*(*uint8)(unsafe.Add(a, uint32(dK))) = uint8(dI)
	goto aA
ea:
	dL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if dL == 0 {
		goto aC
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = es
	*(*int32)(unsafe.Add(a, uint32(dL+base.I32_wrap_i64(bB)))) = gy
	goto aC
eb:
	ev = et
	goto ec
ed:
	dM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if dM == 0 {
		goto aE
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ew
	*(*int32)(unsafe.Add(a, uint32(dM+base.I32_wrap_i64(bC)))) = base.I32_wrap_i64(ev)
	goto aE
da:
	a6 = l0 + 8
	if a6 != 0 {
		goto ee
	}
ef:
	if b != 0 {
		goto eg
	}
eh:
	Z = e
	goto k
ee:
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(a6))) = 20
	goto ef
eg:
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if gE == 1 {
		goto ei
	}
ej:
	Fn27978(m, b)
	a = m.M
	goto eh
ei:
	gF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn27978(m, gF)
	a = m.M
	goto ej
db:
	hE = *(*int64)(unsafe.Add(a, uint32(b)+16))
	ex = hE
	goto dc
i:
	return 0
dd:
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if gJ == 1 {
		goto ek
	}
el:
	Fn27978(m, b)
	a = m.M
	goto de
ek:
	gK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn27978(m, gK)
	a = m.M
	goto el
df:
	if e != 0 {
		goto em
	}
en:
	G = a7
	goto a
em:
	ar = e
eo:
	dN = *(*int32)(unsafe.Add(a, uint32(ar)))
	gL = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	Fn27978(m, gL)
	a = m.M
	Fn27978(m, ar)
	a = m.M
	if dN != 0 {
		ar = dN
		goto eo
	}
	goto en
Z:
	if e == 0 {
		goto aF
	}
	gP = Fn27564(m, l0, e, 768)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto i
	}
	if 0 <= gP {
		goto aF
	}
	if e != 0 {
		goto ep
	}
eq:
	G = a7
	goto a
dg:
	as = e
er:
	dP = *(*int32)(unsafe.Add(a, uint32(as)))
	gO = *(*int32)(unsafe.Add(a, uint32(as)+12))
	Fn27978(m, gO)
	a = m.M
	Fn27978(m, as)
	a = m.M
	if dP != 0 {
		as = dP
		goto er
	}
	goto dh
aF:
	if e != 0 {
		goto es
	}
et:
	dS = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if dS == 0 {
		goto aG
	}
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if gT&8 != 0 {
		goto aG
	}
	gU = Fn27564(m, l0, dS, l2)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto i
	}
	if gU < 0 {
		goto j
	}
aG:
	if Y != 0 {
		goto q
	}
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if gW&8 != 0 {
		goto q
	}
	dT = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if dT == 0 {
		goto q
	}
	gX = Fn27674(m, l0, dT)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto i
	}
	if gX < 0 {
		goto j
	}
q:
	G = aU
	goto a
ep:
	at = e
eu:
	dQ = *(*int32)(unsafe.Add(a, uint32(at)))
	gR = *(*int32)(unsafe.Add(a, uint32(at)+12))
	Fn27978(m, gR)
	a = m.M
	Fn27978(m, at)
	a = m.M
	if dQ != 0 {
		at = dQ
		goto eu
	}
	goto eq
es:
	au = e
ev:
	dR = *(*int32)(unsafe.Add(a, uint32(au)))
	gS = *(*int32)(unsafe.Add(a, uint32(au)+12))
	Fn27978(m, gS)
	a = m.M
	Fn27978(m, au)
	a = m.M
	if dR != 0 {
		au = dR
		goto ev
	}
	goto et
ch:
	av = Z
ew:
	dU = *(*int32)(unsafe.Add(a, uint32(av)))
	gZ = *(*int32)(unsafe.Add(a, uint32(av)+12))
	Fn27978(m, gZ)
	a = m.M
	Fn27978(m, av)
	a = m.M
	if dU != 0 {
		av = dU
		goto ew
	}
	goto B
	goto B
}
