//go:build !arm64 && !amd64

package p88

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p87"
	"unsafe"
)

func Fn1390(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var a1, e, a2, af, ag, a3, a4, p, j, ah, a5, a6, a7, a8, ai, aj int32
	var a9, ba, bb, d, b, q, ak, bc, al, am, bd, be, bf, bg, an, r int32
	var bh, ao, bi, bj, bk, ap, B, aq, ar, as, at, bl, bm, au, av, bn int32
	var bo, bp, C, bq, br, bs, f, bt, aw, bu, bv, c, D, bw, bx, E int32
	var by, ax, s, F, bz, bA, ay, G, H, bB, bC, az, aA, I, aB, k int32
	var J, bD, bE, K, bF, aC, t, L, bG, bH, aD, N, O, bI, bJ, aE int32
	var aF, P, aG, u, bK, aH, Q, aI, R, aJ, bL, l, S, bM, bN, T int32
	var bO, aK, v, U, bP, bQ, aL, V, W, bR, bS, aM, aN, X, aO, Y int32
	var bT, aP, aQ, bU, bV, Z, bW, bX, w, aR, bY, bZ, b0, aS, b1, aT int32
	var n, b2, b3, b4, b5, aU, b6, x, h, aa, y, aV, b7, b8, ab, b9 int32
	var ca, cb, cc, cd, z, ce, cf, cg, aW, ch, aX, o, ci, cj, ck, cl int32
	var aY, cm, ac, i, ad, A, aZ, cn, co, ae, cp, cq, cr, g, cs, ct int32
	var cu, a0, cv int32
	_, _ = bi, bu
	a1 = m.G0
	e = a1 - 96
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l2&1 != 0 {
		goto w
	}
	af = 25533608
x:
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = ag
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = ag
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = e + 88
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = e + 92
	a3 = Fn9560(m, a2, 9289601, e - -64)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 == -1 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = p - 16
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	if ah == 0 {
		goto y
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+92))
	ai = *(*int32)(unsafe.Add(a, uint32(a8)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai-16)))
	if aj == 0 {
		goto z
	}
	d = *(*int32)(unsafe.Add(a, uint32(ah)))
	b = *(*int32)(unsafe.Add(a, uint32(aj)))
	q = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if l2&1 != 0 {
		goto A
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if (base.B2i32(14 < uint32(ap))|int32(base.Ui32(int32(10855))>>(uint(ap)%32)))&1 == 0 {
		goto B
	}
	B = p - 12
	aq = *(*int32)(unsafe.Add(a, uint32(B)))
	if aq != 0 {
		goto C
	}
D:
	as = 9908232
E:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as)+9)))
	bl = Fn1391(m, d, b, at, 1)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl == 0 {
		goto F
	}
	if q == 0 {
		goto G
	}
	au = *(*int32)(unsafe.Add(a, uint32(q)))
	av = *(*int32)(unsafe.Add(a, uint32(au-16)))
	if av == 0 {
		goto H
	}
	C = *(*int32)(unsafe.Add(a, uint32(av)))
	bq = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if d != bq {
		goto I
	}
	if C != b {
		f = C
		goto g
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+24))
	f = bs
g:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bt != 0 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if aw == 0 {
		goto d
	}
	bu = Fn12438(m, b, aw)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(B)))
	if c == 0 {
		goto f
	}
	D = Fn1500(m, b)
	a = m.M
	if D != 0 {
		goto J
	}
K:
	E = 1
	by = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if by != E {
		I = E
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ax == 0 {
		I = E
		goto h
	}
	s = ax
L:
	F = Fn1500(m, s)
	a = m.M
	if F == 0 {
		goto i
	}
	bz = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if bz != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = c
	bA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bA + 1
i:
	ay = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if ay != 0 {
		goto M
	}
N:
	aA = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if aA != 0 {
		s = aA
		goto L
	}
	I = 1
h:
	aB = I
O:
	if aB == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if k == 0 {
		goto d
	}
	J = Fn1500(m, k)
	a = m.M
	if J != 0 {
		goto P
	}
Q:
	K = 1
	bF = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bF != K {
		P = K
		goto j
	}
	aC = *(*int32)(unsafe.Add(a, uint32(k)+44))
	if aC == 0 {
		P = K
		goto j
	}
	t = aC
R:
	L = Fn1500(m, t)
	a = m.M
	if L == 0 {
		goto k
	}
	bG = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if bG != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = c
	bH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bH + 1
k:
	aD = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if aD != 0 {
		goto S
	}
T:
	aF = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if aF != 0 {
		t = aF
		goto R
	}
	P = 1
j:
	aG = P
U:
	if aG == 0 {
		goto d
	}
	u = k
V:
	bK = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if bK == 1 {
		goto W
	}
X:
	Q = u
Y:
	aI = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	if aI != 0 {
		l = aI
		goto l
	}
	R = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	if R == b {
		goto d
	}
	if R != 0 {
		Q = R
		goto Y
	}
	aJ = 0
	Fn11869(m, aJ, 9223788, aJ)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
d:
	Y = *(*int32)(unsafe.Add(a, uint32(B)))
	if Y == 0 {
		goto f
	}
	bT = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	aP = bT + 1
	if aP == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = aP
f:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if f != 0 {
		goto Z
	}
	if aQ != 0 {
		goto aa
	}
ab:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch cd - 2 {
	case 0:
		goto ac
	case 1:
		goto ad
	default:
	case 9:
		goto ae
	}
m:
	ae = Fn12447(m, d, b)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if ae == 0 {
		goto e
	}
	cq = *(*int32)(unsafe.Add(a, uint32(d)+32))
	Fn1546(m, cq, ae)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	g = ae
c:
	Fn1506(m, g, l1, j)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
b:
	m.G0 = e + 96
	return
w:
	af = 25533656
	goto x
a:
	return
y:
	a5 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	*(*int32)(unsafe.Add(a, uint32(e))) = a6
	Fn11869(m, 0, 9034556, e)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto b
z:
	a9 = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ba
	Fn11869(m, 0, 9034556, e+16)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto b
A:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if (base.B2i32(13 < uint32(ak))|int32(base.Ui32(int32(5629))>>(uint(ak)%32)))&1 != 0 {
		goto af
	}
	if q != 0 {
		goto ag
	}
	an = 0
ah:
	r = *(*int32)(unsafe.Add(a, uint32(p-12)))
	if r == 0 {
		goto n
	}
	bh = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ao = bh + 1
	if ao == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = ao
n:
	bi = Fn1488(m, r, b, d, an)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	Fn1506(m, b, l1, j)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto b
af:
	Fn1201(m, 3, 1)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto b
ag:
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	am = *(*int32)(unsafe.Add(a, uint32(al-16)))
	if am != 0 {
		bg = *(*int32)(unsafe.Add(a, uint32(am)))
		an = bg
		goto ah
	}
	bd = *(*int32)(unsafe.Add(a, uint32(al)+16))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = be
	Fn11869(m, 0, 9034556, e+32)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
C:
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if ar != 0 {
		as = ar
		goto E
	}
	goto D
F:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
G:
	f = 0
	goto g
H:
	bn = *(*int32)(unsafe.Add(a, uint32(au)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = bo
	Fn11869(m, 0, 9034556, e+48)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto b
I:
	Fn1201(m, 8, at)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
J:
	bw = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if bw == 0 {
		*(*int32)(unsafe.Add(a, uint32(D)+4)) = c
		bx = *(*int32)(unsafe.Add(a, uint32(c)+20))
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = bx + 1
		goto K
	}
	aB = 0
	goto O
M:
	G = ay
ai:
	H = Fn1500(m, G)
	a = m.M
	if H == 0 {
		goto o
	}
	bB = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if bB != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = c
	bC = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bC + 1
o:
	az = *(*int32)(unsafe.Add(a, uint32(G)+24))
	if az != 0 {
		G = az
		goto ai
	}
	goto N
P:
	bD = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if bD == 0 {
		*(*int32)(unsafe.Add(a, uint32(J)+4)) = c
		bE = *(*int32)(unsafe.Add(a, uint32(c)+20))
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = bE + 1
		goto Q
	}
	aG = 0
	goto U
S:
	N = aD
aj:
	O = Fn1500(m, N)
	a = m.M
	if O == 0 {
		goto p
	}
	bI = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if bI != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = c
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bJ + 1
p:
	aE = *(*int32)(unsafe.Add(a, uint32(N)+24))
	if aE != 0 {
		N = aE
		goto aj
	}
	goto T
l:
	S = Fn1500(m, l)
	a = m.M
	if S != 0 {
		goto ak
	}
al:
	T = 1
	bO = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bO != T {
		X = T
		goto q
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l)+44))
	if aK == 0 {
		X = T
		goto q
	}
	v = aK
am:
	U = Fn1500(m, v)
	a = m.M
	if U == 0 {
		goto r
	}
	bP = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if bP != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = c
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bQ + 1
r:
	aL = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if aL != 0 {
		goto an
	}
ao:
	aN = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if aN != 0 {
		v = aN
		goto am
	}
	X = 1
q:
	aO = X
ap:
	if aO != 0 {
		u = l
		goto V
	}
	goto d
W:
	aH = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if aH != 0 {
		l = aH
		goto l
	}
	goto X
ak:
	bM = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if bM == 0 {
		*(*int32)(unsafe.Add(a, uint32(S)+4)) = c
		bN = *(*int32)(unsafe.Add(a, uint32(c)+20))
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = bN + 1
		goto al
	}
	aO = 0
	goto ap
an:
	V = aL
aq:
	W = Fn1500(m, V)
	a = m.M
	if W == 0 {
		goto s
	}
	bR = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if bR != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = c
	bS = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bS + 1
s:
	aM = *(*int32)(unsafe.Add(a, uint32(V)+24))
	if aM != 0 {
		V = aM
		goto aq
	}
	goto ao
e:
	a0 = 0
	Fn11869(m, a0, 8850728, a0)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	goto b
ar:
	Fn1506(m, b, l1, j)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto b
as:
	Fn1506(m, b, l1, j)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto b
Z:
	if aQ != 0 {
		goto at
	}
au:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch bV - 2 {
	case 0:
		goto av
	case 1:
		goto aw
	default:
	case 9:
		goto ax
	}
t:
	ab = Fn12445(m, f, b)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if ab == 0 {
		goto e
	}
	ca = *(*int32)(unsafe.Add(a, uint32(d)+32))
	Fn1546(m, ca, ab)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	g = ab
	goto c
at:
	Fn12449(m, b)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto au
ax:
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		goto ay
	}
az:
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	Fn1547(m, b7, h, x)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	g = h
	goto c
av:
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aS != 0 {
		goto aA
	}
	aT = 0
aB:
	n = Fn12483(m, bZ, b0, aT)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if n == 0 {
		goto u
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if b3 == 16 {
		goto u
	}
	if n == b {
		goto as
	}
	Fn12449(m, n)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	Fn396(m, n)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
u:
	aU = Fn12445(m, f, b)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if aU != 0 {
		g = aU
		goto c
	}
	goto e
aw:
	Z = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bW != 3 {
		goto aC
	}
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Z
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	w = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	aR = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aR != 0 {
		goto aE
	}
aF:
	if w == 0 {
		goto aG
	}
	bY = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if f != bY {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = b
	g = b
	goto c
aC:
	if Z == 0 {
		goto t
	}
	bX = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if bX != 3 {
		goto t
	}
	goto aD
aE:
	*(*int32)(unsafe.Add(a, uint32(aR)+24)) = b
	goto aF
aG:
	g = b
	goto c
aH:
	g = b
	goto c
aA:
	b1 = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	aT = b1
	goto aB
ay:
	aa = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if aa == 0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+24)) = h
aJ:
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = aa
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = x
	y = h
aK:
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = d
	if y == x {
		goto aL
	}
	aV = *(*int32)(unsafe.Add(a, uint32(y)+24))
	if aV != 0 {
		y = aV
		goto aK
	}
aL:
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	goto az
aI:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	goto aJ
aa:
	Fn12449(m, b)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto ab
ae:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+16))
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if i != 0 {
		goto aM
	}
aN:
	cn = *(*int32)(unsafe.Add(a, uint32(d)+32))
	Fn1547(m, cn, i, ac)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	g = i
	goto c
ac:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aW != 0 {
		goto aO
	}
	aX = 0
aP:
	o = Fn12483(m, d, cg, aX)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if o == 0 {
		goto v
	}
	cj = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if cj == 16 {
		goto v
	}
	if o == b {
		goto ar
	}
	Fn12449(m, o)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	Fn396(m, o)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
v:
	aY = Fn12447(m, d, b)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if aY == 0 {
		goto e
	}
	g = aY
	goto c
ad:
	z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if z == 0 {
		goto m
	}
	ce = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if ce != 3 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	cf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if cf != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
		*(*int32)(unsafe.Add(a, uint32(z)+24)) = b
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = b
		g = b
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	g = b
	goto c
aO:
	ch = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	aX = ch
	goto aP
aM:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ad == 0 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+24)) = i
aR:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = ad
	A = i
aS:
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = d
	if A == ac {
		goto aT
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(A)+24))
	if aZ != 0 {
		A = aZ
		goto aS
	}
aT:
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	goto aN
aQ:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	goto aR
}
func Fn2187(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, ad, b, i, t, u, k, j, ae, af, ag, ah, ai, aj, ak, al int32
	var am, an, ao, ap, E, aq, ar, as, F, G, H, c, v, w, l, I int32
	var d, at, au, av, aw, ax, ay, q, az, J, aA, K, aB, L, aC, N int32
	var O, aD, aE, aF, P, Q, R, e, x, y, n, f, aG, aH, aI, aJ int32
	var S, aK, aL, aM, T, aN, z, aO, aP, aQ, aR, aS, U, aT, aU, V int32
	var W, g, A, B, o, h, aV, aW, aX, aY, aZ, a0, p, a1, X, a2 int32
	var C, a3, r, a4, Y, Z, a5, s, aa, a6, ab, ac, a7, a8, a9, ba int32
	var bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm int32
	var bn, bo, bp, bq int64
	D = 0
	ad = m.G0
	b = ad - 160
	m.G0 = b
	base.MemoryCopy(m, b, l1, int32(128))
	bn = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bq
	i = D
	t = D
	u = b
	for {
		k = b + 128
		j = 2
		ae = *(*int32)(unsafe.Add(a, uint32(u)))
		af = int32(*(*int16)(unsafe.Add(a, uint32(i)+uint32(_consts[0]))))
		ag = *(*int32)(unsafe.Add(a, uint32(k+af<<(uint(j)%32))))
		ah = int32(*(*int16)(unsafe.Add(a, uint32(i)+uint32(_consts[1]))))
		ai = *(*int32)(unsafe.Add(a, uint32(k+ah<<(uint(j)%32))))
		aj = int32(*(*int16)(unsafe.Add(a, uint32(i)+uint32(_consts[2]))))
		ak = *(*int32)(unsafe.Add(a, uint32(k+aj<<(uint(j)%32))))
		al = int32(*(*int16)(unsafe.Add(a, uint32(i)+uint32(_consts[3]))))
		am = *(*int32)(unsafe.Add(a, uint32(k+al<<(uint(j)%32))))
		an = int32(*(*int16)(unsafe.Add(a, uint32(i)+uint32(_consts[4]))))
		ao = *(*int32)(unsafe.Add(a, uint32(k+an<<(uint(j)%32))))
		ap = int32(*(*int16)(unsafe.Add(a, uint32(i)+uint32(_consts[5]))))
		E = *(*int32)(unsafe.Add(a, uint32(k+ap<<(uint(j)%32))))
		aq = int32(*(*int16)(unsafe.Add(a, uint32(i)+uint32(_consts[6]))))
		ar = *(*int32)(unsafe.Add(a, uint32(k+aq<<(uint(j)%32))))
		as = int32(*(*int16)(unsafe.Add(a, uint32(i)+uint32(_consts[7]))))
		F = *(*int32)(unsafe.Add(a, uint32(k+as<<(uint(j)%32))))
		*(*int32)(unsafe.Add(a, uint32(k+(t^-1)&7<<(uint(j)%32)))) = ae + base.I32_rotl(ag, int32(21)) + base.I32_rotl(ai&ak^(am&ao^E&ar)^F&E^F, int32(25))
		G = i + j
		if G != 64 {
			i = G
			t = t + 1
			u = u + 4
			continue
		}
		break
		break
	}
	H = 0
	c = H
	v = 20763840
	w = H
	for {
		l = b + 128
		I = -1
		d = 2
		at = *(*int32)(unsafe.Add(a, uint32(v)))
		au = int32(*(*int16)(unsafe.Add(a, uint32(c)+uint32(_consts[8]))))
		av = *(*int32)(unsafe.Add(a, uint32(b+au<<(uint(d)%32))))
		aw = int32(*(*int16)(unsafe.Add(a, uint32(c)+uint32(_consts[0]))))
		ax = *(*int32)(unsafe.Add(a, uint32(l+aw<<(uint(d)%32))))
		ay = int32(*(*int16)(unsafe.Add(a, uint32(c)+uint32(_consts[6]))))
		q = *(*int32)(unsafe.Add(a, uint32(l+ay<<(uint(d)%32))))
		az = int32(*(*int16)(unsafe.Add(a, uint32(c)+uint32(_consts[3]))))
		J = *(*int32)(unsafe.Add(a, uint32(l+az<<(uint(d)%32))))
		aA = int32(*(*int16)(unsafe.Add(a, uint32(c)+uint32(_consts[7]))))
		K = *(*int32)(unsafe.Add(a, uint32(l+aA<<(uint(d)%32))))
		aB = int32(*(*int16)(unsafe.Add(a, uint32(c)+uint32(_consts[1]))))
		L = *(*int32)(unsafe.Add(a, uint32(l+aB<<(uint(d)%32))))
		aC = int32(*(*int16)(unsafe.Add(a, uint32(c)+uint32(_consts[4]))))
		N = *(*int32)(unsafe.Add(a, uint32(l+aC<<(uint(d)%32))))
		O = N & L
		aD = int32(*(*int16)(unsafe.Add(a, uint32(c)+uint32(_consts[5]))))
		aE = *(*int32)(unsafe.Add(a, uint32(l+aD<<(uint(d)%32))))
		aF = int32(*(*int16)(unsafe.Add(a, uint32(c)+uint32(_consts[2]))))
		P = *(*int32)(unsafe.Add(a, uint32(l+aF<<(uint(d)%32))))
		*(*int32)(unsafe.Add(a, uint32(l+(w^I)&7<<(uint(d)%32)))) = at + (av + base.I32_rotl(ax, int32(21))) + base.I32_rotl(q&(J&(K^I))^L&J^O&q^N&K^aE&q^P&q^O^P, int32(25))
		Q = c + d
		if Q != 64 {
			c = Q
			v = v + 4
			w = w + 1
			continue
		}
		break
		break
	}
	R = 0
	e = R
	x = R
	y = 20764032
	for {
		n = b + 128
		f = 2
		aG = *(*int32)(unsafe.Add(a, uint32(y)))
		aH = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[9]))))
		aI = *(*int32)(unsafe.Add(a, uint32(b+aH<<(uint(f)%32))))
		aJ = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[1]))))
		S = *(*int32)(unsafe.Add(a, uint32(n+aJ<<(uint(f)%32))))
		aK = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[5]))))
		aL = *(*int32)(unsafe.Add(a, uint32(n+aK<<(uint(f)%32))))
		aM = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[7]))))
		T = *(*int32)(unsafe.Add(a, uint32(n+aM<<(uint(f)%32))))
		aN = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[3]))))
		z = *(*int32)(unsafe.Add(a, uint32(n+aN<<(uint(f)%32))))
		aO = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[2]))))
		aP = *(*int32)(unsafe.Add(a, uint32(n+aO<<(uint(f)%32))))
		aQ = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[6]))))
		aR = *(*int32)(unsafe.Add(a, uint32(n+aQ<<(uint(f)%32))))
		aS = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[4]))))
		U = *(*int32)(unsafe.Add(a, uint32(n+aS<<(uint(f)%32))))
		aT = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[0]))))
		aU = *(*int32)(unsafe.Add(a, uint32(n+aT<<(uint(f)%32))))
		*(*int32)(unsafe.Add(a, uint32(n+(x^-1)&7<<(uint(f)%32)))) = aG + (aI + (base.I32_rotl(S&aL^T&S&z^aP&T^aR&z^U&z^U, int32(25)) + base.I32_rotl(aU, int32(21))))
		V = e + f
		if V != 64 {
			e = V
			x = x + 1
			y = y + 4
			continue
		}
		break
		break
	}
	W = 0
	g = W
	A = 20764224
	B = W
	for {
		o = b + 128
		h = 2
		aV = *(*int32)(unsafe.Add(a, uint32(A)))
		aW = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[10]))))
		aX = *(*int32)(unsafe.Add(a, uint32(b+aW<<(uint(h)%32))))
		aY = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[0]))))
		aZ = *(*int32)(unsafe.Add(a, uint32(o+aY<<(uint(h)%32))))
		a0 = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[7]))))
		p = *(*int32)(unsafe.Add(a, uint32(o+a0<<(uint(h)%32))))
		a1 = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[6]))))
		X = *(*int32)(unsafe.Add(a, uint32(o+a1<<(uint(h)%32))))
		a2 = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[1]))))
		C = *(*int32)(unsafe.Add(a, uint32(o+a2<<(uint(h)%32))))
		a3 = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[4]))))
		r = *(*int32)(unsafe.Add(a, uint32(o+a3<<(uint(h)%32))))
		a4 = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[2]))))
		Y = *(*int32)(unsafe.Add(a, uint32(o+a4<<(uint(h)%32))))
		Z = Y & p
		a5 = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[3]))))
		s = *(*int32)(unsafe.Add(a, uint32(o+a5<<(uint(h)%32))))
		aa = r & p
		a6 = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[5]))))
		ab = *(*int32)(unsafe.Add(a, uint32(o+a6<<(uint(h)%32))))
		*(*int32)(unsafe.Add(a, uint32(o+(B^-1)&7<<(uint(h)%32)))) = aV + (aX + base.I32_rotl(aZ, int32(21))) + base.I32_rotl(p&X^C&X&r^Z&C^r&Y^s&aa^s&C^r&s^p&s^ab&p^Z^aa^ab, int32(25))
		ac = g + h
		if ac != 64 {
			g = ac
			A = A + 4
			B = B + 1
			continue
		}
		break
		break
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(l0))) = a7 + a8
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a9 + ba
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bb + bc
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	be = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bd + be
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bf + bg
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bh + bi
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = bj + bk
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = bl + bm
	base.MemoryFill(m, b, int32(0), int32(128))
	m.G0 = b + 160
	return
}
func Fn3450(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aP, ab, aQ, aR, aS, n, C, e, o, ac, ad, p, b, aT, ae, D int32
	var af, f, E, ag, q, aU, ah, aV, ai, F, aj, aW, c, aX, ak, aY int32
	var G, aZ, al, a0, a1, a2, a3, am, H, an, ao, g, I, ap, r, a4 int32
	var aq, a5, ar, J, s, d, t, h, i, K, as, u, a6, at, a7, L int32
	var au, j, N, av, v, a8, aw, a9, O, ax, ay, w, az, P, ba, aA int32
	var aB, bb, aC, bc, aD, bd, be, bf, aE, Q, aF, k, R, aG, x, bg int32
	var aH, bh, aI, S, y, aJ, T, aK, z, bi, A, bj, bk, bl, bm, U int32
	var V, bn, W, X, aL, Y, l, Z, aM, B, bo, aN, bp, aO, aa int32
	_ = ba
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ab = *(*int32)(unsafe.Add(a, uint32(aP)+28))
	aQ = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if aQ != 0 {
		goto b
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if aR != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = l1
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aS
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = l1
	n = l1
d:
	C = n + 4
	if uint32(l2) < uint32(C) {
		p = n
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	o = 16843009
	ac = (e ^ 572662306 - o | (e ^ 640034342 - o | (e ^ 218959117 - o | (e - o)))) & (e ^ -1) & -2139062144
	if ac == 0 {
		n = C
		goto d
	}
	ad = 16843009
	p = C + int32(uint32((ac-1)&ad*ad)>>24) - 5
e:
	if l2 != p {
		goto f
	}
	W = l1
	X = p
g:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	l = X - W
	if uint32(aL) < uint32(Y+l) {
		goto h
	}
	aO = W
	aa = Y
i:
	if l != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = l + aa
	return X
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	return l2
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	return l2
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	return l2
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
f:
	b = p
s:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch aT {
	case 0:
		goto t
	default:
		U = b
	case 13:
		goto u
	case 34:
		goto v
	case 38:
		goto w
	}
c:
	V = U + 1
	if V != l2 {
		b = V
		goto s
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	W = bn
	X = V
	goto g
t:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if bb == 1 {
		goto x
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	k = b - aF
	if uint32(aE) < uint32(Q+k) {
		goto y
	}
	aI = aF
	S = Q
z:
	if k != 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = b + 1
	y = k + S
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = y
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(aJ) < uint32(y+3) {
		goto C
	}
	A = y
D:
	bj = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	*(*uint8)(unsafe.Add(a, uint32(A)+2)) = uint8(bj)
	bk = int32(*(*uint16)(unsafe.Add(a, _consts[12])))
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(bk)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = A + 3
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3114(m, bl, b, 45)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	U = b
	goto c
u:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	h = b + 1
	if uint32(l2) <= uint32(h) {
		goto E
	}
	j = h - t
	if uint32(s) < uint32(d+j) {
		goto F
	}
	O = d
	ax = t
G:
	if j != 0 {
		goto H
	}
I:
	ay = j + O
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ay
	w = 10
	*(*uint8)(unsafe.Add(a, uint32(ay-1))) = uint8(w)
	az = b + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = az
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	ba = base.B2i32(P == w)
	if P == w {
		goto J
	}
	aA = h
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = aA
	if P == w {
		goto L
	}
	aB = b
M:
	U = aB
	goto c
w:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	an = b + 1
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	g = an - ao
	if uint32(am) < uint32(H+g) {
		goto N
	}
	ar = ao
	J = H
O:
	if g != 0 {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 2585
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2602
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = g + J
	return an
v:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	f = b - af
	if uint32(ae) < uint32(D+f) {
		goto R
	}
	ai = af
	F = D
S:
	if f != 0 {
		goto T
	}
U:
	aj = f + F
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aj
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	c = *(*int32)(unsafe.Add(a, uint32(aW)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ak = aj - aX
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ak
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	G = Fn2981(m, aY, ak+1)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = G
	if G == 0 {
		goto V
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if al != 0 {
		goto W
	}
X:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a3 = 0
	*(*uint8)(unsafe.Add(a, uint32(a1+a2))) = uint8(a3)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2601
	return b + 1
R:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ag = f + ae - E + 4096
	q = Fn3530(m, E, ag)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = q
	if q == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = q + ag
	ah = q + (D - E)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ah
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	ai = aV
	F = ah
	goto S
a:
	return 0
T:
	base.MemoryCopy(m, F, ai, f)
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	return l2
W:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	base.MemoryCopy(m, G, a0, al)
	goto X
N:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ap = g + am - I + 4096
	r = Fn3530(m, I, ap)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = r
	if r == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = r + ap
	aq = r + (H - I)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aq
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	ar = a5
	J = aq
	goto O
P:
	base.MemoryCopy(m, J, ar, g)
	goto Q
E:
	i = b - t
	if uint32(s) < uint32(d+i) {
		goto Y
	}
	L = d
	au = t
Z:
	if i != 0 {
		goto aa
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 2585
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2521
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = L + i
	return h
Y:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	as = i + s - K + 4096
	u = Fn3530(m, K, as)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = u
	if u == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = u + as
	at = u + (d - K)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = at
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	L = at
	au = a7
	goto Z
aa:
	base.MemoryCopy(m, L, au, i)
	goto ab
F:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	av = j + s - N + 4096
	v = Fn3530(m, N, av)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = v
	if v == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = v + av
	aw = v + (d - N)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aw
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	O = aw
	ax = a9
	goto G
H:
	base.MemoryCopy(m, O, ax, j)
	goto I
J:
	aA = az
	goto K
L:
	aB = h
	goto M
x:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aD = *(*int32)(unsafe.Add(a, uint32(bc)+28))
	bd = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if bd != 0 {
		goto ac
	}
ad:
	be = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3114(m, be, aC, 16)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	return l2
ac:
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = aC
	goto ad
y:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aG = k + aE - R + 4096
	x = Fn3530(m, R, aG)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = x
	if x == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = x + aG
	aH = x + (Q - R)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aH
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aI = bh
	S = aH
	goto z
A:
	base.MemoryCopy(m, S, aI, k)
	goto B
C:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aK = aJ - T + 4099
	z = Fn3530(m, T, aK)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = z
	if z == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = z + aK
	A = z + (y - T)
	goto D
h:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aM = l + aL - Z + 4096
	B = Fn3530(m, Z, aM)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = B
	if B == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = B + aM
	aN = B + (Y - Z)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aN
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aO = bp
	aa = aN
	goto i
j:
	base.MemoryCopy(m, aa, aO, l)
	goto k
}
func Fn3615(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var L, az, b, N, w, aA, x, aB, aC, O, P, aD, j, y, z, aE int32
	var aF, Q, aG, aH, R, S, T, A, U, V, W, aI, B, C, D, E int32
	var aJ, aK, k, F, aL, aM, X, c, aN, q, aO, Y, e, Z, G, r int32
	var aP, aQ, s, aR, aa, aS, aT, aU, aV, t, ab, ac, aW, aX, ad, aY int32
	var ae, af, aZ, d, a0, ag, a1, a2, a3, l, ah, H, I, a4, a5, n int32
	var u, ai, a6, a7, aj, a8, a9, ba, ak, al, bb, o, bc, bd, i, be int32
	var am, bf, an, bg, bh, bi, f, bj, ao, bk, bl, bm, bn, J, v, bo int32
	var ap, aq, bp, ar, as, at, K, au, bq, g, br, av, bs, aw, bt, bu int32
	var bv, bw, bx, p, by, h, ax, ay, bz, bA, bB int32
	var bC int64
	_ = bb
	L = 0
	az = m.G0
	b = az - 576
	m.G0 = b
	N = 1
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = N
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(w-4) <= 4294967292 {
		goto m
	}
	x = l0 + 48
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aB == 6 {
		goto n
	}
	O = 1
	P = Fn9542(m, x, O)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if P != 0 {
		j = P
		goto e
	}
	B = x
	C = 9
	D = O
	E = 4
f:
	Fn9525(m, C, D, 0, E, B)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
b:
	m.G0 = b + 576
	return
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+572))
	if F <= 0 {
		goto o
	}
	if 1073741824 <= uint32(F) {
		goto p
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if uint32(X) < uint32(F) {
		goto q
	}
r:
	c = Fn3616(m, k, 3)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if q == 0 {
		goto s
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Y = j + 16
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = Y
	e = q + Y
	Z = aO & 7
	if Z != 0 {
		goto t
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+16))
	af = *(*int32)(unsafe.Add(a, uint32(b)+572))
	aZ = base.I32_div_u_s(q+af-1, af)
	d = Fn11257(m, aZ)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if ae != 0 {
		goto u
	}
	if d == 0 {
		goto v
	}
	aj = 1
	a8 = Fn11261(m, d, aj, aj)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 == -1 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	ak = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ak
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = al
	if ak == al {
		goto b
	}
	bb = base.B2i32(c != 22730240)
	o = 0
x:
	bc = *(*int32)(unsafe.Add(a, _consts[13]))
	if bc != 0 {
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)+32))
	i = m.T0[bd].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b+568, b+44, b+48, 128, b+40)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if o != 0 {
		goto y
	}
	J = 0
z:
	if uint32(i) <= uint32(J) {
		goto A
	}
	v = J
B:
	bo = *(*int32)(unsafe.Add(a, _consts[13]))
	if bo != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	bC = *(*int64)(unsafe.Add(a, _consts[14]))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+572))
	aq = Fn9485(m, ap+17)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = base.I64_rotl(bC, int64(32))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aq
	ar = aq + 16
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ar + ap
	as = b + 48 + v<<2
	at = *(*int32)(unsafe.Add(a, uint32(c)+36))
	K = i - v
	au = *(*int32)(unsafe.Add(a, uint32(b)+572))
	if uint32(K) < uint32(au) {
		goto C
	}
	m.T0[at].(func(*base.Module, int32, int32, int32, int32))(m, as, au, b+12, 1)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = 22
	br = *(*int32)(unsafe.Add(a, uint32(b)+572))
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	av = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = av - g - 16
	bs = 0
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(bs)
	aw = v + br
	if c != 22730240 {
		goto g
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bt == 4 {
		goto g
	}
	bu = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bu | 512
g:
	Fn9591(m, l1, g)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if uint32(aw) < uint32(i) {
		v = aw
		goto B
	}
	p = 0
d:
	by = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if by != 0 {
		o = p
		goto x
	}
	if p == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ax
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	ay = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ay - h - 16
	*(*uint8)(unsafe.Add(a, uint32(ay))) = uint8(ax)
	if c != 22730240 {
		goto h
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bz == 4 {
		goto h
	}
	bA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bA | 512
h:
	Fn9591(m, l1, h)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto b
D:
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	k = aK
	goto c
i:
	if w != 3 {
		k = y
		goto c
	}
	A = l0 + 80
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if U == 6 {
		goto D
	}
	if U == 1 {
		k = y
		goto c
	}
	V = 3
	W = Fn9542(m, A, V)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if W != 0 {
		k = W
		goto c
	}
	B = A
	C = 9
	D = V
	E = 5
	goto f
j:
	B = R
	C = S
	D = T
	E = 0
	goto f
m:
	Fn9524(m, 1, 3)
	a = m.M
	aA = m.ExcPending
	if aA == 0 {
		R = L
		S = N
		T = L
		goto j
	}
a:
	return
e:
	y = 0
	if w == 1 {
		k = y
		goto c
	}
	z = l0 - -64
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aE == 4 {
		goto E
	}
	Q = 2
	aG = Fn9548(m, z, b+572, Q)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != 0 {
		goto i
	}
	R = z
	S = 9
	T = Q
	goto j
n:
	aC = *(*int32)(unsafe.Add(a, uint32(x)))
	j = aC
	goto e
E:
	aF = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = aF
	goto i
o:
	Fn9533(m, 2, 9211844, 0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
p:
	Fn9533(m, 2, 8843647, 0)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = X
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23159960
	goto b
t:
	G = *(*int32)(unsafe.Add(a, uint32(b)+572))
	r = Z * G
	aP = base.I32_div_u_s(q, r)
	aQ = base.I32_div_u_s(G+aP-1, G)
	s = Fn11257(m, aQ)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if s == 0 {
		goto F
	}
	aa = 1
	aS = Fn11261(m, s, aa, aa)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == -1 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	aV = *(*int32)(unsafe.Add(a, uint32(b)+568))
	t = aV
H:
	if uint32(e) <= uint32(t) {
		goto b
	}
	ab = e - t
	if uint32(r) < uint32(ab) {
		goto I
	}
	ac = ab
J:
	Fn9593(m, l1, t, ac)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+568))
	ad = aX + r
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = ad
	aY = *(*int32)(unsafe.Add(a, _consts[13]))
	if aY == 0 {
		t = ad
		goto H
	}
	goto b
F:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
G:
	Fn9438(m, s)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
I:
	ac = r
	goto J
u:
	if d == 0 {
		goto K
	}
	ag = 1
	a1 = Fn11261(m, d, ag, ag)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 == -1 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
M:
	l = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if uint32(e) <= uint32(l) {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+572))
	if ah <= 0 {
		u = l
		goto k
	}
	H = l
	I = 1
N:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(ae+a4))))
	n = H + a5
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = n
	if ah <= I {
		u = n
		goto k
	}
	if uint32(n) < uint32(e) {
		H = n
		I = I + 1
		goto N
	}
	u = n
k:
	if uint32(e) < uint32(u) {
		goto O
	}
	ai = u
P:
	Fn9593(m, l1, l, ai-l)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[13]))
	if a7 == 0 {
		goto M
	}
	goto b
K:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
L:
	Fn9438(m, d)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
O:
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = e
	ai = e
	goto P
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
w:
	Fn9438(m, d)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
y:
	am = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+572))
	an = bf - o
	if uint32(i) < uint32(an) {
		goto Q
	}
	m.T0[am].(func(*base.Module, int32, int32, int32, int32))(m, b+48, an, b+12, 1)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = 22
	bj = *(*int32)(unsafe.Add(a, uint32(b)+572))
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	ao = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ao - f - 16
	bk = 0
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(bk)
	if c != 22730240 {
		goto l
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bl == 4 {
		goto l
	}
	bm = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bm | 512
l:
	Fn9591(m, l1, f)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	J = bj - o
	goto z
Q:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+44))
	m.T0[am].(func(*base.Module, int32, int32, int32, int32))(m, b+48, i, b+12, base.B2i32(bg == 0))
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	p = i + o
	goto d
A:
	p = 0
	goto d
C:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+44))
	m.T0[at].(func(*base.Module, int32, int32, int32, int32))(m, as, K, b+12, base.B2i32(bw == 0))
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	p = K
	goto d
}
func Fn3741(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var z, A, ak, al, am, an, ao, ap, J, a6, a7, aq, ar, as, at, au int32
	var av, e, f, K, b, d, g, aw, a8, j, i, a9, ba, bb, bc, o int32
	var ax, ay, L, bd, az, aA, N, O, aB, aC, h, c, aD, P, p, q int32
	var be, aE, bf, r, Q, R, S, aF, s, bg, bh, T, U, aG, bi, bj int32
	var k, aH, V, W, aI, X, aJ, Y, Z, bk, l, aa, ab, aK, ac, aL int32
	var ad, ae, bl, t, u, v, n, bm, B, C, aM, aN, aO, aP, aQ, aR int32
	var af, bn, bo, aS, aT, ag, D, w, aU, aV, bp, ah, aW, ai, aX, aY int32
	var aZ, a0, a1, a2, aj, bq, br, a3, a4, E, a5, F, G, H, I, x int32
	var y int32
	z = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(z-A) < uint32(l1) {
		goto p
	}
	as = A
	at = z
q:
	au = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if au != 0 {
		goto r
	}
	av = 0
s:
	e = l0
	f = l1
	K = av
	b = au
	d = as
	g = at
k:
	if K == 0 {
		goto t
	}
	if uint32(b-12363) < 9 {
		goto c
	}
	if b == 230 {
		goto c
	}
	if uint32(b-596) < 150 {
		goto c
	}
	if b == 12791 {
		goto c
	}
	if 29 < uint32(b-12459) {
		h = e
		c = f
		goto l
	}
c:
	j = 22409136
	i = 3
u:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if a9 == b {
		goto v
	}
	if i == 27 {
		h = e
		c = f
		goto l
	}
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(j+4))))
	if b == ba {
		goto w
	}
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(j+8))))
	if bb != b {
		goto x
	}
	o = i - 1
f:
	if f == 0 {
		goto y
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	ay = 2
	L = o + (base.B2i32(b == 596)|base.B2i32(b == 652)|base.B2i32(uint32(b-601) < uint32(ay)))&base.B2i32(ax == 769)
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(L<<(uint(ay)%32))+uint32(_consts[15]))))
	if ax == bd {
		goto z
	}
	az = L
A:
	N = e
	O = f
	aB = az<<1 + 22433088
B:
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(aB))))
	if aC != 0 {
		u = N
		v = O
		n = aC
		goto g
	}
	h = N
	c = O
l:
	aD = 0
	if uint32(b) <= 1119 {
		p = aD
		q = aD
		goto d
	}
	P = 0
	if uint32(b) < 12288 {
		r = P
		goto m
	}
	if uint32(b) < 12544 {
		p = 1
		q = -12288
		goto d
	}
	if uint32(b) < 19968 {
		r = P
		goto m
	}
	if uint32(b) < 40960 {
		p = 2
		q = -19968
		goto d
	}
	if 65280 <= uint32(b) {
		goto C
	}
	if uint32(b-64107) < 4294967204 {
		goto n
	}
	p = 4
	q = -64015
d:
	be = *(*int32)(unsafe.Add(a, uint32(p<<2)+uint32(_consts[16])))
	aE = 1
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(be+q<<(uint(aE)%32)+b<<(uint(aE)%32)))))
	r = bf
m:
	if 12287 < uint32(b-7680) {
		l = r
		goto a
	}
	if r != 0 {
		l = r
		goto a
	}
	Q = 408
	R = 0
D:
	S = Q + R
	aF = 1
	s = S >> (uint(aF) % 32)
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(S&2147483646<<(uint(aF)%32))+uint32(_consts[17]))))
	if uint32(b) < uint32(bg) {
		goto E
	}
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(S<<1|2)+uint32(_consts[17]))))
	if uint32(b&65535) <= uint32(bh) {
		goto F
	}
	T = Q
	U = s + 1
G:
	if U <= T {
		Q = T
		R = U
		goto D
	}
	k = 0
h:
	if 42663 < uint32(b-131083) {
		l = k
		goto a
	}
	if k != 0 {
		l = k
		goto a
	}
	aH = b - 131072
	V = 302
	W = 0
H:
	aI = V + W
	X = int32(uint32(aI) >> 1)
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(aI&-2)+uint32(_consts[18]))))
	if aH < aJ {
		goto I
	}
	if uint32(aH) <= uint32(aJ) {
		goto J
	}
	Y = V
	Z = X + 1
K:
	if Z <= Y {
		V = Y
		W = Z
		goto H
	}
n:
	switch b - 65093 {
	case 0:
		ag = h
		D = c
		w = 9022
		goto i
	case 1:
		goto L
	default:
	}
	if 191 < uint32(b-63773) {
		t = 0
		goto o
	}
	aa = 6
	ab = 0
M:
	aK = aa + ab
	ac = int32(uint32(aK) >> 1)
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(aK&-2)+uint32(_consts[19]))))
	if b < aL {
		goto N
	}
	if uint32(b) <= uint32(aL) {
		goto O
	}
	ad = aa
	ae = ac + 1
P:
	if ae <= ad {
		aa = ad
		ab = ae
		goto M
	}
	t = 0
o:
	if b == 0 {
		u = h
		v = c
		n = t
		goto g
	}
	if t == 0 {
		goto Q
	}
	u = h
	v = c
	n = t
g:
	if 255 < uint32(n) {
		ag = u
		D = v
		w = n
		goto i
	}
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(n)
	F = u
	G = v
	H = d + 1
	I = g
j:
	e = F
	f = G
	K = 0
	d = H
	g = I
	goto k
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(l2))) = x
	return
p:
	ak = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	al = 1
	am = z - ak - 16
	an = int32(uint32(am) >> (uint(al) % 32))
	if uint32(l1) < uint32(an) {
		goto R
	}
	ao = l1
S:
	ap = ao + am
	J = Fn9502(m, ak, al, ap, 17)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto e
	}
	if J == 0 {
		x = A
		y = z
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = J
	aq = 16
	ar = J + aq
	as = ar + (A - a7) - aq
	at = ap + ar
	goto q
R:
	ao = an
	goto S
e:
	return
T:
	av = 1
	goto s
r:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 0
	goto T
t:
	if f == 0 {
		x = d
		y = g
		goto b
	}
	aw = 1
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	e = e + 4
	f = f - aw
	K = aw
	b = a8
	goto k
U:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = b
	x = d
	y = g
	goto b
i:
	aU = int32(uint32(w)>>8) & 255
	if uint32(aU) < 95 {
		goto V
	}
	aV = 177
W:
	bp = int32(uint32(aU+511)>>1) + aV
	ah = w & 255
	if w&256 != 0 {
		goto X
	}
	aW = ah + 126
Y:
	ai = D + 2
	if uint32(g-d) < uint32(ai) {
		goto Z
	}
	E = d
	a5 = g
aa:
	*(*uint8)(unsafe.Add(a, uint32(E)+1)) = uint8(aW)
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(bp)
	F = ag
	G = D
	H = E + 2
	I = a5
	goto j
L:
	ag = h
	D = c
	w = 9021
	goto i
Q:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	Fn3932(m, b, 2753, l2)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(c) <= uint32(B-C) {
		F = h
		G = c
		H = C
		I = B
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	aN = 1
	aO = B - aM - 16
	aP = int32(uint32(aO) >> (uint(aN) % 32))
	if uint32(c) < uint32(aP) {
		goto ab
	}
	aQ = c
ac:
	aR = aQ + aO
	af = Fn9502(m, aM, aN, aR, 17)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto e
	}
	if af == 0 {
		x = C
		y = B
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = af
	aS = 16
	aT = af + aS
	F = h
	G = c
	H = aT + (C - bo) - aS
	I = aT + aR
	goto j
w:
	o = i - 2
	goto f
v:
	o = i - 3
	goto f
x:
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(j+12))))
	if b == bc {
		o = i
		goto f
	}
	j = j + 16
	i = i + 4
	goto u
z:
	aA = 1
	N = e + 4
	O = f - aA
	aB = L<<(uint(aA)%32) + 22409072
	goto B
y:
	if l3 == 0 {
		goto U
	}
	az = o
	goto A
a:
	if l != 0 {
		u = h
		v = c
		n = l
		goto g
	}
	goto n
C:
	if uint32(b) <= 65509 {
		p = 3
		q = -65280
		goto d
	}
	k = P
	goto h
F:
	aG = 0
	if s < aG {
		k = aG
		goto h
	}
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[20]))))
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(s<<2)+uint32(_consts[17]))))
	k = b + bi - bj
	goto h
E:
	T = s - 1
	U = R
	goto G
J:
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(X<<1)+uint32(_consts[21]))))
	l = bk
	goto a
I:
	Y = X - 1
	Z = W
	goto K
O:
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(ac<<1)+uint32(_consts[22]))))
	t = bl
	goto o
N:
	ad = ac - 1
	ae = ab
	goto P
ab:
	aQ = aP
	goto ac
V:
	aV = 113
	goto W
X:
	aW = ah - base.B2i32(uint32(ah) < 96) + 32
	goto Y
Z:
	aX = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	aY = 1
	aZ = g - aX - 16
	a0 = int32(uint32(aZ) >> (uint(aY) % 32))
	if uint32(ai) < uint32(a0) {
		goto ad
	}
	a1 = ai
ae:
	a2 = a1 + aZ
	aj = Fn9502(m, aX, aY, a2, 17)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto e
	}
	if aj == 0 {
		x = d
		y = g
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = aj
	a3 = 16
	a4 = aj + a3
	E = a4 + (d - br) - a3
	a5 = a4 + a2
	goto aa
ad:
	a1 = a0
	goto ae
}
func Fn4329(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bl, b, bm, Q, R, bn, bo, bp, bq, S, T, br, U, V, bs, bt int32
	var bu, W, d, bv, bw, w, X, bx, by, Y, Z, bz, bA, bB, bC, aa int32
	var ab, bD, ac, ad, bE, bF, bG, ae, e, bH, bI, x, af, bJ, bK, ag int32
	var ah, bL, bM, bN, bO, ai, aj, bP, ak, al, bQ, bR, bS, am, f, bT int32
	var bU, y, an, bV, bW, p, q, bX, bY, bZ, ao, b0, ap, b1, aq, ar int32
	var z, b2, b3, as, F, r, b4, b5, at, b6, b7, b8, b9, ca, cb, cc int32
	var cd, ce, au, av, cf, aw, ax, cg, ch, ci, ay, g, cj, ck, cl, A int32
	var G, az, cm, cn, co, cp, aA, aB, aC, cq, aD, aE, cr, cs, ct, aF int32
	var h, cu, H, cv, cw, aG, cx, aH, cy, cz, cA, aI, cB, cC, aJ, aK int32
	var cD, aL, aM, cE, cF, cG, aN, i, cH, n, s, cI, cJ, cK, aO, cL int32
	var aP, cM, aQ, aR, B, cN, cO, aS, I, t, cP, cQ, cR, l, cS, aT int32
	var cT, o, cU, aU, cV, J, K, aV, aW, aX, C, aY, D, aZ, a0, cW int32
	var a1, cX, a2, cY, u, L, a3, cZ, c0, c1, a4, c2, a5, c3, a6, a7 int32
	var E, c4, c5, a8, N, k, c6, a9, ba, c7, bb, bc, c8, c9, da, bd int32
	var j, db, dc, dd, O, P, de, be, df, bf, dg, dh, di, dj, bg, v int32
	var dk, bh, dl, dm, dn, do, bi, dp, dq, dr, ds, dt, bj, du, dv, bk int32
	var dw, c int32
	_ = cy
	bl = m.G0
	b = bl - 112
	m.G0 = b
	switch l1 - 3 {
	case 0:
		goto F
	default:
	case 5:
		goto G
	case 8:
		goto H
	case 10:
		goto I
	case 14:
		goto J
	case 16:
		goto K
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)))
	dg = *(*int32)(unsafe.Add(a, uint32(bf)+28))
	if dg != 0 {
		goto L
	}
M:
	bj = 0
	Fn4326(m, l0, bj, 9204058, 8542247)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	c = bj
b:
	m.G0 = b + 112
	return c
I:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if cA&1 != 0 {
		goto N
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if cC != 7 {
		goto O
	}
	n = 0
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if cI&4 != 0 {
		goto P
	}
	aP = *(*int32)(unsafe.Add(a, uint32(s)+16))
	cM = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+(cM|n)<<2)))
	if aQ == -1 {
		I = n
		goto j
	}
	aR = aQ
Q:
	B = aR + aP
	cN = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if cN != n {
		goto t
	}
	cO = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if cO != 0 {
		goto t
	}
	t = B
u:
	if t == 0 {
		goto R
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if cQ == 6 {
		goto S
	}
T:
	aT = 0
	Fn9532(m, l3, 8513686, aT)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	c = aT
	goto b
J:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	switch cn - 2 {
	case 0:
		goto U
	case 1:
		H = 32
		goto k
	case 2:
		goto V
	default:
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if aB == 10 {
		goto W
	}
	aD = l2
	aE = aB
X:
	switch aE&255 - 2 {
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
	case 7:
		goto af
	case 8, 9, 13, 15:
		goto ag
	case 10:
		goto ah
	case 11:
		goto ai
	case 12:
		goto aj
	case 14:
		goto ak
	case 16:
		goto al
	case 17:
		goto am
	default:
		aF = 8710061
	}
an:
	h = aF
c:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	Fn11871(m, 8680963, b - -64)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	c = 0
	goto b
K:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	switch bW - 2 {
	case 0, 1:
		goto ao
	case 2:
		goto v
	default:
	case 4:
		goto ap
	case 5:
		goto aq
	}
ar:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if au == 10 {
		goto as
	}
	aw = l2
	ax = au
at:
	switch ax&255 - 2 {
	case 0:
		goto au
	case 1:
		goto av
	case 2:
		goto aw
	case 3:
		goto ax
	case 4:
		goto ay
	case 5:
		goto az
	case 6:
		goto aA
	case 7:
		goto aB
	case 8, 9, 13, 15:
		goto aC
	case 10:
		goto aD
	case 11:
		goto aE
	case 12:
		goto aF
	case 14:
		goto aG
	case 16:
		goto aH
	case 17:
		goto aI
	default:
		ay = 8710061
	}
aJ:
	g = ay
d:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g
	Fn11871(m, 8680894, b+48)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	c = 0
	goto b
H:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	switch bK - 2 {
	case 0, 1:
		goto aK
	case 2:
		goto aL
	default:
	case 4:
		goto aM
	}
aN:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if ai == 10 {
		goto aO
	}
	ak = l2
	al = ai
aP:
	switch al&255 - 2 {
	case 0:
		goto aQ
	case 1:
		goto aR
	case 2:
		goto aS
	case 3:
		goto aT
	case 4:
		goto aU
	case 5:
		goto aV
	case 6:
		goto aW
	case 7:
		goto aX
	case 8, 9, 13, 15:
		goto aY
	case 10:
		goto aZ
	case 11:
		goto a0
	case 12:
		goto a1
	case 14:
		goto a2
	case 16:
		goto a3
	case 17:
		goto a4
	default:
		am = 8710061
	}
a5:
	f = am
e:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	Fn11871(m, 8680894, b+32)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	c = 0
	goto b
G:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	switch by - 2 {
	case 0, 1:
		goto a6
	case 2:
		goto a7
	default:
	case 4:
		goto a8
	}
a9:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if aa == 10 {
		goto ba
	}
	ac = l2
	ad = aa
bb:
	switch ad&255 - 2 {
	case 0:
		goto bc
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
	case 7:
		goto bj
	case 8, 9, 13, 15:
		goto bk
	case 10:
		goto bl
	case 11:
		goto bm
	case 12:
		goto bn
	case 14:
		goto bo
	case 16:
		goto bp
	case 17:
		goto bq
	default:
		ae = 8710061
	}
br:
	e = ae
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	Fn11871(m, 8680894, b+16)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	c = 0
	goto b
F:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	switch bm - 2 {
	case 0, 1:
		goto bs
	case 2:
		goto bt
	default:
	case 4:
		goto bu
	}
bv:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if S == 10 {
		goto bw
	}
	U = l2
	V = S
bx:
	switch V&255 - 2 {
	case 0:
		goto by
	case 1:
		goto bz
	case 2:
		goto bA
	case 3:
		goto bB
	case 4:
		goto bC
	case 5:
		goto bD
	case 6:
		goto bE
	case 7:
		goto bF
	case 8, 9, 13, 15:
		goto bG
	case 10:
		goto bH
	case 11:
		goto bI
	case 12:
		goto bJ
	case 14:
		goto bK
	case 16:
		goto bL
	case 17:
		goto bM
	default:
		W = 8710061
	}
bN:
	d = W
g:
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	Fn11871(m, 8680894, b)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	c = 0
	goto b
l:
	if uint32(w) <= 2 {
		goto bO
	}
	X = 0
	Fn9533(m, l3, 8506435, X)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	c = X
	goto b
bP:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+108))
	w = bw
	goto l
bu:
	bo = *(*int32)(unsafe.Add(a, uint32(l2)))
	bp = Fn11694(m, bo, b+108, 0)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp == 4 {
		goto bP
	}
	goto bv
bs:
	R = Fn11633(m, l2, 0)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	w = R
	goto l
bt:
	Q = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Q
	w = Q
	goto l
a:
	return 0
bL:
	W = 8704188
	goto bN
bz:
	d = 8779819
	goto g
by:
	d = 8799752
	goto g
bG:
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	d = 8493834
	goto g
bK:
	d = 8894789
	goto g
bJ:
	d = 8890053
	goto g
bD:
	d = 8414624
	goto g
bI:
	d = 8837936
	goto g
bH:
	d = 8838188
	goto g
bF:
	d = 8868385
	goto g
bC:
	d = 8757634
	goto g
bB:
	d = 8493975
	goto g
bA:
	d = 8459706
	goto g
bE:
	bs = *(*int32)(unsafe.Add(a, uint32(U)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	d = bu + 16
	goto g
bw:
	T = *(*int32)(unsafe.Add(a, uint32(l2)))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(T)+16)))
	U = T + 8
	V = br
	goto bx
bO:
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(w)
	c = 1
	goto b
m:
	if uint32(x) <= 2 {
		goto bQ
	}
	af = 0
	Fn9533(m, l3, 8506250, af)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	c = af
	goto b
bR:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+108))
	x = bI
	goto m
a8:
	bA = *(*int32)(unsafe.Add(a, uint32(l2)))
	bB = Fn11694(m, bA, b+108, 0)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB == 4 {
		goto bR
	}
	goto a9
a6:
	Z = Fn11633(m, l2, 0)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Z
	x = Z
	goto m
a7:
	Y = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y
	x = Y
	goto m
bp:
	ae = 8704188
	goto br
bd:
	e = 8779819
	goto f
bc:
	e = 8799752
	goto f
bk:
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	e = 8493834
	goto f
bo:
	e = 8894789
	goto f
bn:
	e = 8890053
	goto f
bh:
	e = 8414624
	goto f
bm:
	e = 8837936
	goto f
bl:
	e = 8838188
	goto f
bj:
	e = 8868385
	goto f
bg:
	e = 8757634
	goto f
bf:
	e = 8493975
	goto f
be:
	e = 8459706
	goto f
bi:
	bE = *(*int32)(unsafe.Add(a, uint32(ac)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	e = bG + 16
	goto f
ba:
	ab = *(*int32)(unsafe.Add(a, uint32(l2)))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+16)))
	ac = ab + 8
	ad = bD
	goto bb
bQ:
	*(*uint8)(unsafe.Add(a, uint32(l0)+21)) = uint8(x)
	c = 1
	goto b
n:
	if uint32(y) <= 2 {
		goto bS
	}
	an = 0
	Fn9533(m, l3, 8506050, an)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	c = an
	goto b
bT:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+108))
	y = bU
	goto n
aM:
	bM = *(*int32)(unsafe.Add(a, uint32(l2)))
	bN = Fn11694(m, bM, b+108, 0)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if bN == 4 {
		goto bT
	}
	goto aN
aK:
	ah = Fn11633(m, l2, 0)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ah
	y = ah
	goto n
aL:
	ag = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ag
	y = ag
	goto n
a3:
	am = 8704188
	goto a5
aR:
	f = 8779819
	goto e
aQ:
	f = 8799752
	goto e
aY:
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	f = 8493834
	goto e
a2:
	f = 8894789
	goto e
a1:
	f = 8890053
	goto e
aV:
	f = 8414624
	goto e
a0:
	f = 8837936
	goto e
aZ:
	f = 8838188
	goto e
aX:
	f = 8868385
	goto e
aU:
	f = 8757634
	goto e
aT:
	f = 8493975
	goto e
aS:
	f = 8459706
	goto e
aW:
	bQ = *(*int32)(unsafe.Add(a, uint32(ak)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	f = bS + 16
	goto e
aO:
	aj = *(*int32)(unsafe.Add(a, uint32(l2)))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+16)))
	ak = aj + 8
	al = bP
	goto aP
bS:
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(y)
	c = 1
	goto b
w:
	if G == 0 {
		goto bU
	}
	*(*uint16)(unsafe.Add(a, uint32(l0)+38)) = uint16(G)
	c = 1
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	G = A
	goto w
bV:
	ck = Fn11633(m, l2, 0)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	A = ck
	goto o
ap:
	cb = *(*int32)(unsafe.Add(a, uint32(l2)))
	cc = Fn11694(m, cb, b+108, 0)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if cc != 4 {
		goto ar
	}
	ce = *(*int32)(unsafe.Add(a, uint32(b)+108))
	G = ce
	goto w
ao:
	b9 = Fn11633(m, l2, 0)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	A = b9
	goto o
v:
	b8 = *(*int32)(unsafe.Add(a, uint32(l2)))
	A = b8
	goto o
aq:
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	q = 0
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if bX&4 != 0 {
		goto bW
	}
	ap = *(*int32)(unsafe.Add(a, uint32(p)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+(b1|q)<<2)))
	if aq == -1 {
		F = q
		goto p
	}
	ar = aq
bX:
	z = ar + ap
	b2 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if b2 != q {
		goto x
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if b3 != 0 {
		goto x
	}
	r = z
y:
	if r == 0 {
		goto q
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if b4 != 4 {
		goto q
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if b5&-2 != 8 {
		goto q
	}
	at = 0
	Fn9533(m, l3, 8853106, at)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	c = at
	goto b
q:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if b7 != 4 {
		goto bV
	}
	goto v
p:
	r = F
	goto y
bW:
	bY = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if uint32(q) < uint32(bY) {
		goto bY
	}
bZ:
	r = 0
	goto y
bY:
	bZ = *(*int32)(unsafe.Add(a, uint32(p)+16))
	ao = bZ + 0
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+8)))
	if b0 != 0 {
		F = ao
		goto p
	}
	goto bZ
b0:
	F = q
	goto p
x:
	as = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if as != -1 {
		ar = as
		goto bX
	}
	goto b0
aH:
	ay = 8704188
	goto aJ
av:
	g = 8779819
	goto d
au:
	g = 8799752
	goto d
aC:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	g = 8493834
	goto d
aG:
	g = 8894789
	goto d
aF:
	g = 8890053
	goto d
az:
	g = 8414624
	goto d
aE:
	g = 8837936
	goto d
aD:
	g = 8838188
	goto d
aB:
	g = 8868385
	goto d
ay:
	g = 8757634
	goto d
ax:
	g = 8493975
	goto d
aw:
	g = 8459706
	goto d
aA:
	cg = *(*int32)(unsafe.Add(a, uint32(aw)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+16))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	g = ci + 16
	goto d
as:
	av = *(*int32)(unsafe.Add(a, uint32(l2)))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(av)+16)))
	aw = av + 8
	ax = cf
	goto at
bU:
	az = 0
	Fn9533(m, l3, 8506114, az)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	c = az
	goto b
k:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	cw = cv&223 | H
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(cw)
	aG = 1
	cx = *(*int32)(unsafe.Add(a, uint32(l0)))
	aH = *(*int32)(unsafe.Add(a, uint32(cx)+28))
	if aH == 0 {
		c = aG
		goto b
	}
	cy = m.T0[aH].(func(*base.Module, int32, int32, int32) int32)(m, l0, 17, l2)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	c = aG
	goto b
U:
	H = 0
	goto k
V:
	co = Fn11659(m, l2)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if co != 0 {
		goto b1
	}
	aA = 0
b2:
	H = aA
	goto k
b1:
	aA = 32
	goto b2
al:
	aF = 8704188
	goto an
Z:
	h = 8779819
	goto c
Y:
	h = 8799752
	goto c
ag:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	h = 8493834
	goto c
ak:
	h = 8894789
	goto c
aj:
	h = 8890053
	goto c
ad:
	h = 8414624
	goto c
ai:
	h = 8837936
	goto c
ah:
	h = 8838188
	goto c
af:
	h = 8868385
	goto c
ac:
	h = 8757634
	goto c
ab:
	h = 8493975
	goto c
aa:
	h = 8459706
	goto c
ae:
	cr = *(*int32)(unsafe.Add(a, uint32(aD)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+16))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	h = ct + 16
	goto c
W:
	aC = *(*int32)(unsafe.Add(a, uint32(l2)))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+16)))
	aD = aC + 8
	aE = cq
	goto X
N:
	aI = 0
	Fn4326(m, l0, aI, 9209277, 8552295)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	c = aI
	goto b
O:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if aJ == 10 {
		goto b3
	}
	aL = l2
	aM = aJ
b4:
	switch aM&255 - 2 {
	case 0:
		goto b5
	case 1:
		goto b6
	case 2:
		goto b7
	case 3:
		goto b8
	case 4:
		goto b9
	case 5:
		goto ca
	case 6:
		goto cb
	case 7:
		goto cc
	case 8, 9, 13, 15:
		goto cd
	case 10:
		goto ce
	case 11:
		goto cf
	case 12:
		goto cg
	case 14:
		goto ch
	case 16:
		goto ci
	case 17:
		goto cj
	default:
		aN = 8710061
	}
ck:
	i = aN
h:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i
	Fn9532(m, l3, 8677588, b+96)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	c = 0
	goto b
ci:
	aN = 8704188
	goto ck
b6:
	i = 8779819
	goto h
b5:
	i = 8799752
	goto h
cd:
	base.Wasm_trap_unreachable()
	for {
	}
cj:
	i = 8493834
	goto h
ch:
	i = 8894789
	goto h
cg:
	i = 8890053
	goto h
ca:
	i = 8414624
	goto h
cf:
	i = 8837936
	goto h
ce:
	i = 8838188
	goto h
cc:
	i = 8868385
	goto h
b9:
	i = 8757634
	goto h
b8:
	i = 8493975
	goto h
b7:
	i = 8459706
	goto h
cb:
	cE = *(*int32)(unsafe.Add(a, uint32(aL)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+16))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	i = cG + 16
	goto h
b3:
	aK = *(*int32)(unsafe.Add(a, uint32(l2)))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+16)))
	aL = aK + 8
	aM = cD
	goto b4
j:
	t = I
	goto u
P:
	cJ = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if uint32(n) < uint32(cJ) {
		goto cl
	}
cm:
	t = 0
	goto u
cl:
	cK = *(*int32)(unsafe.Add(a, uint32(s)+16))
	aO = cK + 0
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+8)))
	if cL != 0 {
		I = aO
		goto j
	}
	goto cm
cn:
	I = n
	goto j
t:
	aS = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if aS != -1 {
		aR = aS
		goto Q
	}
	goto cn
R:
	Fn9533(m, l3, 9230487, 0)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	c = n
	goto b
co:
	o = *(*int32)(unsafe.Add(a, _consts[23]))
	if l == o {
		goto z
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if cU&1 != 0 {
		goto cp
	}
	aX = l
cq:
	C = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	aY = base.B2i32(C == o)
	if C == o {
		D = aY
		goto r
	}
	if C != 0 {
		aX = C
		goto cq
	}
	D = aY
r:
	aZ = D
cr:
	if aZ != 0 {
		goto z
	}
	a0 = 0
	Fn9532(m, l3, 8467861, a0)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	c = a0
	goto b
S:
	cR = *(*int32)(unsafe.Add(a, uint32(t)))
	l = Fn10037(m, cR)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	if l != 0 {
		goto co
	}
	goto T
z:
	a1 = *(*int32)(unsafe.Add(a, uint32(l)+188))
	if a1 == 0 {
		goto A
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+4)))
	if cX&6 != 0 {
		goto A
	}
	a2 = 0
	Fn9532(m, l3, 8583809, a2)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	c = a2
	goto b
cp:
	aU = *(*int32)(unsafe.Add(a, uint32(l)+272))
	if aU == 0 {
		goto cs
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l)+288))
	J = cV
	K = aU - 1
ct:
	aV = *(*int32)(unsafe.Add(a, uint32(J)))
	aW = base.B2i32(aV == o)
	if aV == o {
		D = aW
		goto r
	}
	if K != 0 {
		J = J + 4
		K = K - 1
		goto ct
	}
	D = aW
	goto r
cs:
	aZ = 0
	goto cr
A:
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	L = 1
	a3 = 0
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if cZ&4 != 0 {
		goto cu
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	c3 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+(c3|L)<<2)))
	if a6 == -1 {
		N = a3
		goto s
	}
	a7 = a6
cv:
	E = a7 + a5
	c4 = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if c4 != L {
		goto B
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if c5 != 0 {
		goto B
	}
	k = E
C:
	if k == 0 {
		goto D
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if c6 == 7 {
		goto D
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if a9 == 10 {
		goto cw
	}
	bb = k
	bc = a9
cx:
	switch bc&255 - 2 {
	case 0:
		goto cy
	case 1:
		goto cz
	case 2:
		goto cA
	case 3:
		goto cB
	case 4:
		goto cC
	case 5:
		goto cD
	case 6:
		goto cE
	case 7:
		goto cF
	case 8, 9, 13, 15:
		goto cG
	case 10:
		goto cH
	case 11:
		goto cI
	case 12:
		goto cJ
	case 14:
		goto cK
	case 16:
		goto cL
	case 17:
		goto cM
	default:
		bd = 8710061
	}
cN:
	j = bd
i:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	Fn9532(m, l3, 8677454, b+80)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	c = 0
	goto b
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = l
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if dc != 0 {
		goto cO
	}
cP:
	O = 1
	if k == 0 {
		c = O
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	de = *(*int32)(unsafe.Add(a, uint32(k)+4))
	be = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = be
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = de
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = P
	if be&65280 == 0 {
		c = O
		goto b
	}
	df = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = df + 1
	c = O
	goto b
s:
	k = N
	goto C
cu:
	c0 = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if uint32(L) < uint32(c0) {
		goto cQ
	}
cR:
	k = 0
	goto C
cQ:
	c1 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	a4 = c1 + 16
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+8)))
	if c2 != 0 {
		N = a4
		goto s
	}
	goto cR
cS:
	N = a3
	goto s
B:
	a8 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if a8 != -1 {
		a7 = a8
		goto cv
	}
	goto cS
cL:
	bd = 8704188
	goto cN
cz:
	j = 8779819
	goto i
cy:
	j = 8799752
	goto i
cG:
	base.Wasm_trap_unreachable()
	for {
	}
cM:
	j = 8493834
	goto i
cK:
	j = 8894789
	goto i
cJ:
	j = 8890053
	goto i
cD:
	j = 8414624
	goto i
cI:
	j = 8837936
	goto i
cH:
	j = 8838188
	goto i
cF:
	j = 8868385
	goto i
cC:
	j = 8757634
	goto i
cB:
	j = 8493975
	goto i
cA:
	j = 8459706
	goto i
cE:
	c8 = *(*int32)(unsafe.Add(a, uint32(bb)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+16))
	da = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	j = da + 16
	goto i
cw:
	ba = *(*int32)(unsafe.Add(a, uint32(k)))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+16)))
	bb = ba + 8
	bc = c7
	goto cx
cO:
	Fn11796(m, l0+72)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	goto cP
cT:
	dv = Fn27948(m, l0+32, 9209722)
	a = m.M
	if dv == 0 {
		goto cU
	}
	bk = 0
	Fn4327(m, l0, bk)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	c = bk
	goto b
L:
	dh = int32(*(*uint16)(unsafe.Add(a, _consts[24])))
	*(*uint16)(unsafe.Add(a, uint32(l0)+36)) = uint16(dh)
	di = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if dj != 0 {
		goto cV
	}
	bi = bf
cW:
	dp = *(*int32)(unsafe.Add(a, uint32(bi)+28))
	dq = m.T0[dp].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	if dq != 0 {
		goto cX
	}
	ds = *(*int32)(unsafe.Add(a, uint32(l0)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+28))
	if dt != 0 {
		goto cT
	}
	goto M
cV:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = bg
	v = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	dk = *(*int32)(unsafe.Add(a, uint32(v)))
	bh = dk - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = bh
	if bh == bg {
		goto cY
	}
	dm = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if dm&-1008 != 0 {
		goto E
	}
	Fn11207(m, v)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
	do = *(*int32)(unsafe.Add(a, uint32(l0)))
	bi = do
	goto cW
cY:
	Fn11591(m, v)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	goto E
cX:
	c = 1
	goto b
cU:
	c = 0
	goto b
}
func Fn4486(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var J, ad, b, e, ae, K, af, L, ag, ah, ai, l, n, aj, N, ak int32
	var O, w, P, q, al, am, an, r, o, p, ao, Q, ap, R, aq, S int32
	var g, ar, as, at, i, au, av, h, aw, ax, c, ay, az, j, aA, aB int32
	var aC, d, aD, aE, aF, f, aG, aH, aI, k, aJ, aK, x, y, aL, aM int32
	var z, T, A, U, s, aN, aO, aP, B, V, C, W, t, aQ, aR, aS int32
	var D, X, E, Y, u, aT, aU, aV, F, Z, G, aa, v, aW, aX, aY int32
	var H, ab, aZ, a0, ac, I int32
	var a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int64
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int64
	var bx, by, bz, bA, bB int64
	_ = ah
	J = 0
	ad = m.G0
	b = ad - 80
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch l1 - 4 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	case 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		I = J
		goto c
	case 16:
		goto n
	default:
	}
	switch l1 - 1000 {
	case 0:
		goto o
	default:
		I = J
	case 2:
		goto p
	}
c:
	m.G0 = b + 80
	return I
a:
	I = 1
	goto c
l:
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	y = 0
	if x == y {
		z = y
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(x)+256))
	if aL != 0 {
		z = y
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(x)+568))
	z = aM
d:
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	A = 0
	if T == A {
		B = A
		goto e
	}
	U = T + 580
q:
	s = *(*int32)(unsafe.Add(a, uint32(U)))
	if s == 0 {
		B = A
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aO = Fn27948(m, aN, 8761607)
	a = m.M
	if aO != 0 {
		U = s
		goto q
	}
	aP = *(*int32)(unsafe.Add(a, uint32(s)+8))
	B = aP
e:
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	C = 0
	if V == C {
		D = C
		goto f
	}
	W = V + 580
r:
	t = *(*int32)(unsafe.Add(a, uint32(W)))
	if t == 0 {
		D = C
		goto f
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aR = Fn27948(m, aQ, 8601956)
	a = m.M
	if aR != 0 {
		W = t
		goto r
	}
	aS = *(*int32)(unsafe.Add(a, uint32(t)+8))
	D = aS
f:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	E = 0
	if X == E {
		F = E
		goto g
	}
	Y = X + 580
s:
	u = *(*int32)(unsafe.Add(a, uint32(Y)))
	if u == 0 {
		F = E
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aU = Fn27948(m, aT, 8655626)
	a = m.M
	if aU != 0 {
		Y = u
		goto s
	}
	aV = *(*int32)(unsafe.Add(a, uint32(u)+8))
	F = aV
g:
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	G = 0
	if Z == G {
		H = G
		goto h
	}
	aa = Z + 580
t:
	v = *(*int32)(unsafe.Add(a, uint32(aa)))
	if v == 0 {
		H = G
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aX = Fn27948(m, aW, 8828646)
	a = m.M
	if aX != 0 {
		aa = v
		goto t
	}
	aY = *(*int32)(unsafe.Add(a, uint32(v)+8))
	H = aY
h:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z
	ab = Fn11845(m, 0, 8574207, b+32)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ab
	a0 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if a0&64 != 0 {
		goto u
	}
	ac = 262
v:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = ac
	goto a
m:
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if R == 0 {
		goto w
	}
	aq = *(*int32)(unsafe.Add(a, uint32(R)+256))
	S = aq
x:
	switch S {
	case 0, 3:
		goto y
	default:
	case 2:
		goto z
	case 4:
		goto A
	case 5:
		goto B
	case 6:
		goto C
	case 7:
		goto D
	case 10:
		goto E
	}
	k = Fn9460(m)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 64424509440
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	aK = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+31)) = uint8(aK)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = k
	bA = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = bA
	bB = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(k)+23)) = bB
	goto a
j:
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	w = 0
	if O == w {
		r = w
		goto i
	}
	P = O + 580
F:
	q = *(*int32)(unsafe.Add(a, uint32(P)))
	if q == 0 {
		r = w
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(q)+4))
	am = Fn27948(m, al, 8668354)
	a = m.M
	if am != 0 {
		P = q
		goto F
	}
	an = *(*int32)(unsafe.Add(a, uint32(q)+8))
	r = an
i:
	o = Fn27955(m, r)
	a = m.M
	p = Fn9485(m, o&-8+24)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(p))) = 94489280513
	Q = p + 16
	if o != 0 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = p
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(Q+o))) = uint8(ap)
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(b))) = 18
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 6
	ah = Fn9111(m, b - -64, 16, 8952467, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	l = Fn27955(m, b - -64)
	a = m.M
	n = Fn9485(m, l&-8+24)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	N = n + 16
	if l != 0 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(N+l))) = uint8(ak)
	goto a
p:
	ag = *(*int32)(unsafe.Add(a, uint32(e)+52))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l2))) = ag
	goto a
o:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(e)+33)))
	if af != 0 {
		goto K
	}
	L = 2
L:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = L
	goto a
n:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	if ae != 0 {
		goto M
	}
	K = 2
N:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = K
	goto a
M:
	K = 3
	goto N
K:
	L = 3
	goto L
b:
	return 0
I:
	base.MemoryCopy(m, N, b - -64, l)
	goto J
G:
	base.MemoryCopy(m, Q, r, o)
	goto H
E:
	f = Fn9464(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 176093659136
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+57)) = uint8(aH)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	bv = *(*int64)(unsafe.Add(a, _consts[28]))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bv
	bw = *(*int64)(unsafe.Add(a, _consts[29]))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bw
	bx = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = bx
	by = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = by
	bz = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = bz
	aI = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	*(*uint8)(unsafe.Add(a, uint32(f)+56)) = uint8(aI)
	goto a
C:
	d = Fn9465(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 214748364800
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+66)) = uint8(aE)
	bp = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bp
	bq = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bq
	br = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = br
	bs = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = bs
	bt = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = bt
	bu = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = bu
	aF = int32(*(*uint16)(unsafe.Add(a, _consts[40])))
	*(*uint16)(unsafe.Add(a, uint32(d)+64)) = uint16(aF)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	goto a
D:
	j = Fn9462(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 115964116992
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+43)) = uint8(aB)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = j
	bm = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = bm
	bn = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = bn
	bo = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = bo
	aC = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(j)+39)) = aC
	goto a
B:
	c = Fn9466(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	be = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = be
	bf = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bf
	bg = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bg
	bh = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bh
	bi = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bi
	bj = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = bj
	bk = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bk
	bl = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = bl
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(az)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	goto a
A:
	h = Fn9463(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 167503724544
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+55)) = uint8(ax)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = h
	a9 = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = a9
	ba = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = ba
	bb = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = bb
	bc = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = bc
	bd = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(h)+47)) = bd
	goto a
y:
	i = Fn9462(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 133143986176
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+47)) = uint8(av)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	a5 = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = a5
	a6 = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = a6
	a7 = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = a7
	a8 = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(i)+39)) = a8
	goto a
z:
	g = Fn9463(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 146028888064
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+50)) = uint8(as)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	a1 = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = a1
	a2 = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = a2
	a3 = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = a3
	a4 = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = a4
	at = int32(*(*uint16)(unsafe.Add(a, _consts[66])))
	*(*uint16)(unsafe.Add(a, uint32(g)+48)) = uint16(at)
	goto a
w:
	S = 1
	goto x
u:
	ac = 6
	goto v
}
func Fn4626(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ac, c, ad, ae, af, ag, u, ah, ai, aj, v, ak, w, al, am, an int32
	var ao, ap, x, y, aq, ar, as, at, au, av, aw, z, ax, A, ay, az int32
	var aA, aB, B, aC, C, D, aD, E, aE, aF, aG, aH, F, G, aI, aJ int32
	var aK, aL, aM, H, I, aN, J, aO, aP, aQ, k, l, aR, aS, aT, d int32
	var aU, n, aV, b, aW, aX, aY, aZ, p, a0, a1, K, a2, h, i, j int32
	var a3, a4, a5, L, a6, a7, q, a8, a9, N, ba, o, bb, bc, bd, be int32
	var bf, bg, O, bh, bi, bj, e, P, Q, R, r, bk, S, bl, bm, bn int32
	var bo, bp, bq, br, bs, T, bt, bu, f, U, V, W, s, bv, X, bw int32
	var bx, by, bz, bA, bB, bC, t, bD, bE, Y, bF, bG, bH, bI, bJ, bK int32
	var bL, bM, g, Z int32
	var aa, ab int64
	_, _ = bj, bH
	ac = m.G0
	c = ac - 112
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ae = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = c + 104
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = c + 92
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = c + 96
	af = Fn9556(m, ad, 9063035, c - -64)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	an = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = an
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = c + 104
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = c + 100
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = c + 96
	ao = Fn9556(m, am, 9063574, c+48)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = c + 96
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + 92
	aA = Fn9556(m, az, 9063036, c+32)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		goto k
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 96
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 100
	aG = Fn9556(m, aF, 9063611, c+16)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto l
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	Fn11872(m, 8682025, c)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
b:
	m.G0 = c + 112
	return
e:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+96))
	aS = Fn8907(m, aR+16)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS != 0 {
		goto m
	}
	d = *(*int32)(unsafe.Add(a, uint32(l)))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+96))
	n = aU + 16
	aV = m.G0
	b = aV - 8528
	m.G0 = b
	aW = Fn27136(m, d)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if 0 <= aW {
		goto n
	}
o:
	g = -1
c:
	m.G0 = b + 8528
	if g == -1 {
		goto p
	}
	Z = 3
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = Z
	goto b
a:
	return
i:
	u = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if u <= 0 {
		goto r
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+104))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	v = aj - 16
	ak = *(*int32)(unsafe.Add(a, uint32(v)))
	if ak != 0 {
		k = u
		l = v
		goto e
	}
	w = 0
	Fn11869(m, w, 8915501, w)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
r:
	Fn9533(m, 2, 8914128, 0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
j:
	x = *(*int32)(unsafe.Add(a, uint32(c)+100))
	y = x + 16
	aq = Fn27939(m, y, c+108, 10)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+108))
	at = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if as != y+at {
		goto s
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+104))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	z = aw - 16
	ax = *(*int32)(unsafe.Add(a, uint32(z)))
	if ax != 0 {
		k = aq
		l = z
		goto e
	}
	A = 0
	Fn11869(m, A, 8915501, A)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
s:
	Fn9533(m, 2, 8914128, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
k:
	B = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if B <= 0 {
		goto t
	}
	C = *(*int32)(unsafe.Add(a, _consts[68]))
	D = 0
	Fn8924(m, D, 8192, 8910371, D)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if C != 0 {
		goto u
	}
	E = 0
	Fn11869(m, E, 8479551, E)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
t:
	Fn9533(m, 1, 8914128, 0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
u:
	k = B
	l = C - 16
	goto e
l:
	F = *(*int32)(unsafe.Add(a, uint32(c)+100))
	G = F + 16
	aI = Fn27939(m, G, c+108, 10)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+108))
	aL = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if aK != G+aL {
		goto v
	}
	H = *(*int32)(unsafe.Add(a, _consts[68]))
	I = 0
	Fn8924(m, I, 8192, 8910371, I)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if H != 0 {
		goto w
	}
	J = 0
	Fn11869(m, J, 8479551, J)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
v:
	Fn9533(m, 1, 8914128, 0)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto b
w:
	k = aI
	l = H - 16
	goto e
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
x:
	h = -1
	i = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if i == h {
		g = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 438
	j = Fn12033(m, n, 268472320, b+48)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if 0 <= j {
		goto f
	}
	bo = *(*int32)(unsafe.Add(a, _consts[69]))
	bp = Fn27136(m, d)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if 0 <= bp {
		goto y
	}
z:
	f = d + 724
	if f != 0 {
		goto A
	}
g:
	*(*int32)(unsafe.Add(a, uint32(d)+736)) = 0
	bw = Fn27317(m, bo, b - -64, 256)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	Fn27161(m, d, 8578299, b)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	g = h
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = k
	aa = 4294967300
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = 262144
	*(*int64)(unsafe.Add(a, uint32(b)+332)) = aa
	aY = *(*int32)(unsafe.Add(a, uint32(d)+608))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	p = Fn27109(m, d, aZ, b - -64, b+8524, b+320, 2)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if p == 0 {
		goto B
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(p)+28))
	K = a1
C:
	Fn27076(m, p)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if K == 1 {
		goto x
	}
	goto o
B:
	K = 7
	goto C
D:
	bI = Fn12021(m, j)
	a = m.M
	if bI == 0 {
		goto E
	}
	bJ = *(*int32)(unsafe.Add(a, _consts[69]))
	bK = Fn27317(m, bJ, b - -64, 256)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	Fn27161(m, d, 8578266, b+32)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	g = h
	goto c
d:
	bH = Fn12021(m, j)
	a = m.M
	g = h
	goto c
F:
	if o < 0 {
		goto d
	}
	bz = Fn27136(m, d)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if bz < 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 4294967300
	bB = *(*int32)(unsafe.Add(a, uint32(d)+608))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	t = Fn27109(m, d, bC, b+8524, b+8520, b - -64, 1)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if t == 0 {
		goto G
	}
	bE = *(*int32)(unsafe.Add(a, uint32(t)+28))
	Y = bE
H:
	Fn27076(m, t)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if Y != 1 {
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	if bG == 0 {
		goto D
	}
	goto d
f:
	a4 = Fn27136(m, d)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 < 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	ab = 4294967300
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ab
	L = 8192
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = ab
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+608))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+44))
	q = Fn27110(m, d, a7, b+320, L, b+8524, 0, b - -64, 2)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if q == 0 {
		goto I
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(q)+28))
	N = a9
J:
	Fn27076(m, q)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if N != 1 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	if o <= 0 {
		goto F
	}
	bb = Fn12018(m, j, b+320, o)
	a = m.M
	if bb == o {
		goto f
	}
	bc = *(*int32)(unsafe.Add(a, _consts[69]))
	bd = Fn27136(m, d)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if 0 <= bd {
		goto K
	}
L:
	bj = Fn12021(m, j)
	a = m.M
	e = d + 724
	if e != 0 {
		goto M
	}
h:
	*(*int32)(unsafe.Add(a, uint32(d)+736)) = 0
	bl = Fn27317(m, bc, b - -64, 256)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	Fn27161(m, d, 8578266, b+16)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	g = h
	goto c
I:
	N = 7
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 4294967300
	bf = *(*int32)(unsafe.Add(a, uint32(d)+608))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	O = Fn27109(m, d, bg, b+8524, b+8520, b - -64, 1)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if O != 0 {
	}
	Fn27076(m, O)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto L
M:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if P != 24330144 {
		goto N
	}
	R = 256
	r = Fn27977(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r == 0 {
		goto O
	}
	bk = 0
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(bk)
	S = R
P:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = S
	goto h
N:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = Q
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(Q)
	goto h
O:
	*(*int32)(unsafe.Add(a, uint32(e))) = 24330144
	S = 0
	goto P
y:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = 4294967300
	br = *(*int32)(unsafe.Add(a, uint32(d)+608))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+4))
	T = Fn27109(m, d, bs, b - -64, b+8524, b+320, 1)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if T != 0 {
	}
	Fn27076(m, T)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto z
A:
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	if U != 24330144 {
		goto Q
	}
	W = 256
	s = Fn27977(m, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s == 0 {
		goto R
	}
	bv = 0
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(bv)
	X = W
S:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = X
	goto g
Q:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = V
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(V)
	goto g
R:
	*(*int32)(unsafe.Add(a, uint32(f))) = 24330144
	X = 0
	goto S
G:
	Y = 7
	goto H
E:
	g = 1
	goto c
p:
	Z = 2
	goto q
}
func Fn4675(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var bc, c, Z, aa, ab, bd, b, ac, ad, be, bf, e, ae, bg, bh, af int32
	var h, l, bi, bj, n, t, ag, u, bk, v, bl, bm, ah, bn, ai, aj int32
	var ak, bo, w, al, x, bp, y, bq, br, am, bs, an, ao, ap, bt, bu int32
	var aq, bv, bw, z, ar, A, bx, B, by, bz, as, bA, at, au, av, C int32
	var bB, D, bC, E, bD, bE, bF, F, aw, bG, f, i, bH, bI, bJ, o int32
	var bK, ax, bL, G, bM, bN, H, bO, I, bP, J, bQ, bR, bS, j, ay int32
	var bT, az, p, bU, bV, bW, aA, bX, aB, aC, aD, q, bY, bZ, b0, b1 int32
	var aE, b2, b3, b4, b5, b6, aF, K, L, b7, b8, b9, aG, ca, aH, aI int32
	var aJ, aK, N, aL, r, O, aM, aN, cb, P, cc, cd, s, aO, Q, aP int32
	var aQ, ce, R, aR, S, T, cf, cg, ch, aS, ci, aT, aU, aV, U, cj int32
	var ck, cl, aW, cm, aX, aY, aZ, a0, a1, cn, a2, a3, co, cp, cq, a4 int32
	var d, cr, cs, a5, k, a6, V, ct, W, cu, cv, a7, cw, a8, a9, ba int32
	var cx, bb, X, Y, cy, g int32
	var cz float64
	_, _, _, _, _, _, _, _, _, _, _ = bl, bq, by, bD, bQ, bV, bZ, b8, cg, ck, cu
	bc = m.G0
	c = bc - 80
	m.G0 = c
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if Z != 0 {
		goto j
	}
k:
	X = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if Y == X {
		g = X
		goto c
	}
	cy = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = cy - l5
	g = X
c:
	m.G0 = c + 80
	return g
j:
	aa = l6 & 4096
	ab = c + 79
	bd = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	b = bd
	ac = 0
	ad = Z
l:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if be&4 != 0 {
		goto m
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e = bf
	ae = b + 24
n:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if bg != 0 {
		goto o
	}
p:
	bb = ad - 1
	if bb != 0 {
		b = ae
		ac = e
		ad = bb
		goto l
	}
	goto k
m:
	e = ac
	ae = b + 16
	goto n
o:
	if e == 0 {
		goto q
	}
	af = e + 16
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aa != 0 {
		goto r
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	if w != 0 {
		goto s
	}
	y = h
t:
	bq = Fn11736(m, l1, y, 0)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	bs = *(*int32)(unsafe.Add(a, uint32(am)+12))
	an = y
	ao = am
	ap = bs
u:
	if h != 0 {
		goto v
	}
w:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = an
x:
	if l3 == 0 {
		goto e
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch bu - 2 {
	case 0, 1:
		goto f
	default:
	case 4:
		goto y
	}
e:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	if C == 0 {
		goto z
	}
	bB = *(*int32)(unsafe.Add(a, uint32(C)+12))
	D = bB + 1
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(D) < uint32(bC) {
		F = D
		aw = C
		goto A
	}
	E = D
B:
	bD = Fn11736(m, l1, E, 0)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = E
	aw = bF
A:
	bG = 61
	*(*uint8)(unsafe.Add(a, uint32(F+aw+15))) = uint8(bG)
	f = F
C:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = f
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch bH - 1 {
	case 0:
		goto D
	default:
	case 3:
		goto E
	case 4:
		goto F
	case 5:
		goto G
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if a0 == 10 {
		goto H
	}
	a2 = b
	a3 = a0
I:
	switch a3&255 - 2 {
	case 0:
		goto J
	case 1:
		goto K
	case 2:
		goto L
	case 3:
		goto M
	case 4:
		goto N
	case 5:
		goto O
	case 6:
		goto P
	case 7:
		goto Q
	case 8, 9, 13, 15:
		goto R
	case 10:
		goto S
	case 11:
		goto T
	case 12:
		goto U
	case 14:
		goto V
	case 16:
		goto W
	case 17:
		goto X
	default:
		a4 = 8710061
	}
Y:
	d = a4
b:
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	Fn11871(m, 8680171, c)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	g = -1
	goto c
q:
	Fn11873(m, 8496522, 0)
	a = m.M
	bh = m.ExcPending
	if bh == 0 {
		g = -1
		goto c
	}
a:
	return 0
r:
	l = Fn27131(m, l0, af, h)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if l == 0 {
		goto Z
	}
	n = Fn27955(m, l)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if t != 0 {
		goto aa
	}
	v = n
ab:
	bl = Fn11736(m, l1, v, 0)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	bn = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	ai = v
	aj = ah
	ak = bn
ac:
	if n != 0 {
		goto ad
	}
ae:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = ai
	Fn27978(m, l)
	a = m.M
	goto x
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e
	Fn8924(m, 0, 8, 9268395, c+32)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	g = -1
	goto c
aa:
	ag = *(*int32)(unsafe.Add(a, uint32(t)+12))
	u = ag + n
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(u) < uint32(bk) {
		ai = u
		aj = t
		ak = ag
		goto ac
	}
	v = u
	goto ab
ad:
	base.MemoryCopy(m, aj+ak+16, l, n)
	goto ae
s:
	al = *(*int32)(unsafe.Add(a, uint32(w)+12))
	x = al + h
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(x) < uint32(bp) {
		an = x
		ao = w
		ap = al
		goto u
	}
	y = x
	goto t
v:
	base.MemoryCopy(m, ao+ap+16, af, h)
	goto w
f:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if z == 0 {
		goto af
	}
	ar = *(*int32)(unsafe.Add(a, uint32(z)+12))
	A = ar + 4
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(A) < uint32(bx) {
		at = A
		au = z
		av = ar
		goto ag
	}
	B = A
ah:
	by = Fn11736(m, l1, B, 0)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	bA = *(*int32)(unsafe.Add(a, uint32(as)+12))
	at = B
	au = as
	av = bA
ag:
	*(*int32)(unsafe.Add(a, uint32(au+av)+16)) = 542329120
	f = at
	goto C
y:
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	bv = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	if bv != 4 {
		goto e
	}
	bw = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	if bw != 1280070990 {
		goto e
	}
	goto f
af:
	B = 4
	goto ah
z:
	E = 1
	goto B
g:
	if l5 != 0 {
		goto ai
	}
aj:
	cx = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(cx)+12)) = a9
	goto p
h:
	cu = Fn11736(m, l1, W, 0)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cw = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	a8 = a7
	a9 = W
	ba = cw
	goto g
d:
	a6 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	V = a6 + l5
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(V) < uint32(ct) {
		a8 = k
		a9 = V
		ba = a6
		goto g
	}
	W = V
	goto h
i:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if a5 == 0 {
		W = l5
		goto h
	}
	k = a5
	goto d
F:
	cz = *(*float64)(unsafe.Add(a, uint32(b)))
	Fn11739(m, l1, cz, 6, 0)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto i
D:
	U = f + 4
	cj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(cj) <= uint32(U) {
		goto ak
	}
	aX = i
	aY = f
al:
	*(*int32)(unsafe.Add(a, uint32(aY+aX)+16)) = 1280070990
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = U
	k = aZ
	goto d
E:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if N < 0 {
		goto am
	}
	cd = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+79)) = uint8(cd)
	s = N
	aO = ab
an:
	Q = aO - 1
	aP = 10
	aQ = base.I32_div_u_s(s, aP)
	ce = s - aQ*aP | 48
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(ce)
	if 9 < uint32(s) {
		s = aQ
		aO = Q
		goto an
	}
	R = Q
ao:
	aR = *(*int32)(unsafe.Add(a, uint32(i)+12))
	S = ab - R
	T = aR + S
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(cf) <= uint32(T) {
		goto ap
	}
	aT = aR
	aU = i
aq:
	if S != 0 {
		goto ar
	}
as:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = T
	k = aV
	goto d
G:
	if aa != 0 {
		goto at
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)))
	K = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	L = f + K
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(b7) <= uint32(L) {
		goto au
	}
	aH = f
	aI = i
av:
	if K != 0 {
		goto aw
	}
ax:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = L
	k = aK
	goto d
at:
	bI = *(*int32)(unsafe.Add(a, uint32(b)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	o = Fn9488(m, bJ, 2, 1)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)))
	bL = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	G = Fn27127(m, l0, o, ax+16, bL, c+48)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if bN == 0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	Fn8924(m, 0, 8, 8783586, c+16)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	Fn9438(m, o)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	g = -1
	goto c
ay:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	if H == 0 {
		goto az
	}
	bO = *(*int32)(unsafe.Add(a, uint32(H)+12))
	I = bO + 1
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(I) < uint32(bP) {
		j = I
		ay = H
		goto aA
	}
	J = I
aB:
	bQ = Fn11736(m, l1, J, 0)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = J
	ay = bS
aA:
	bT = 39
	*(*uint8)(unsafe.Add(a, uint32(j+ay+15))) = uint8(bT)
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = j
	p = j + G
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(bU) <= uint32(p) {
		goto aC
	}
	aB = j
	aC = az
aD:
	if G != 0 {
		goto aE
	}
aF:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = p
	q = p + 1
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(bY) <= uint32(q) {
		goto aG
	}
	aE = aD
aH:
	b2 = 39
	*(*uint8)(unsafe.Add(a, uint32(q+aE+15))) = uint8(b2)
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b3)+12)) = q
	Fn9438(m, o)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto i
az:
	J = 1
	goto aB
aC:
	bV = Fn11736(m, l1, p, 0)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	bX = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	aB = bX
	aC = aA
	goto aD
aE:
	base.MemoryCopy(m, aB+aC+16, o, G)
	goto aF
aG:
	bZ = Fn11736(m, l1, q, 0)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = b1
	goto aH
au:
	b8 = Fn11736(m, l1, L, 0)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	ca = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	aH = ca
	aI = aG
	goto av
aw:
	aJ = 16
	base.MemoryCopy(m, aH+aI+aJ, aF+aJ, K)
	goto ax
am:
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+79)) = uint8(aL)
	r = aL - N
	O = c + 78
aI:
	aM = 10
	aN = base.I32_div_u_s(r, aM)
	cb = r - aN*aM | 48
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(cb)
	P = O - 1
	if 9 < uint32(r) {
		r = aN
		O = P
		goto aI
	}
	cc = 45
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(cc)
	R = P
	goto ao
ap:
	cg = Fn11736(m, l1, T, 0)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	ci = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	aT = ci
	aU = aS
	goto aq
ar:
	base.MemoryCopy(m, aT+aU+16, R, S)
	goto as
ak:
	ck = Fn11736(m, l1, U, 0)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	cm = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	aX = aW
	aY = cm
	goto al
W:
	a4 = 8704188
	goto Y
K:
	d = 8779819
	goto b
J:
	d = 8799752
	goto b
R:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	d = 8493834
	goto b
V:
	d = 8894789
	goto b
U:
	d = 8890053
	goto b
O:
	d = 8414624
	goto b
T:
	d = 8837936
	goto b
S:
	d = 8838188
	goto b
Q:
	d = 8868385
	goto b
N:
	d = 8757634
	goto b
M:
	d = 8493975
	goto b
L:
	d = 8459706
	goto b
P:
	co = *(*int32)(unsafe.Add(a, uint32(a2)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)+16))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	d = cq + 16
	goto b
H:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+16)))
	a2 = a1 + 8
	a3 = cn
	goto I
ai:
	base.MemoryCopy(m, a8+ba+16, l4, l5)
	goto aj
}
func Fn4878(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var al, d, f, am, p, q, h, an, w, ao, x, ap, aq, ar, as, at int32
	var B, e, C, au, D, E, av, F, aw, ax, G, H, ay, I, J, az int32
	var K, aA, aB, b, aC, aD, aE, aF, aG, L, aH, aI, aJ, aK, r, N int32
	var O, P, s, aL, Q, aM, aN, R, S, aO, aP, aQ, aR, aS, aT, i int32
	var T, aU, U, aV, aW, aX, aY, aZ, V, a0, l, a1, a2, a3, y, a4 int32
	var a5, a6, a7, a8, a9, W, X, z, t, ba, bb, n, bc, bd, Y, be int32
	var g, A, bf, bg, bh, bi, bj, bk, bl, bm, Z, bn, bo, j, bp, aa int32
	var bq, ab, br, ac, bs, ad, ae, af, bt, o, bu, bv, ag, u, bw, bx int32
	var by, bz, bA, ah, bB, bC, bD, k, bE, bF, bG, bH, bI, bJ, bK, v int32
	var bL, bM, bN, bO, ai, bP, bQ, bR, aj, ak, bS, bT, bU, bV, bW, c int32
	_, _, _, _, _, _, _, _ = ar, aF, aH, aS, a7, bn, bT, bV
	al = m.G0
	d = al - 80
	m.G0 = d
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	if f == 114 {
		goto o
	}
	p = 1
p:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(l6))) = q
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	h = l1 + 16
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = Fn4877(m, h, an, q, q, l6)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = w
	x = -1
	if w == 0 {
		c = x
		goto b
	}
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	if p&ap != 1 {
		goto i
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(w)+228)))
	if aq&128 != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(d))) = l2
	ar = Fn11843(m, l6, 4096, 8751448, d)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	c = x
b:
	m.G0 = d + 80
	return c
o:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+1)))
	p = base.B2i32(am == 43)
	goto p
a:
	return 0
i:
	if l3 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = h
	bT = Fn11843(m, l6, 4096, 8391881, d+16)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	c = x
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l2
	bV = Fn11843(m, l6, 4096, 8685196, d+32)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	c = -1
	goto b
j:
	at = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	B = base.B2i32(f == 114) | at
	e = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if l5 != 0 {
		goto r
	}
	G = 0
	if B&1 == G {
		goto s
	}
t:
	I = l6
u:
	J = Fn4879(m, e, l2, l3, G, I, l7)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if J != 0 {
		b = J
		goto k
	}
	if f == 114 {
		goto f
	}
	K = 0
	aA = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	if aA != 1 {
		c = K
		goto b
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+228)))
	if aB&128 != 0 {
		c = K
		goto b
	}
f:
	c = -1
	goto b
l:
	if r&4 != 0 {
		goto v
	}
	P = r
w:
	if P&8 != 0 {
		goto x
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aP == 2 {
		goto y
	}
	if p != 0 {
		goto z
	}
	bu = Fn4882(m, b, l6, 1)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu == -1 {
		c = -1
		goto b
	}
c:
	ag = 0
	u = Fn9459(m)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(u))) = e
	bx = Fn4871(m, b, 1)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = bx
	bA = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bA == 0 {
		k = b
		goto m
	}
	ah = Fn4869(m, b)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if ah != 0 {
		k = ah
		goto m
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn9438(m, bC)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	c = -1
	goto b
A:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aJ != 0 {
		goto q
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(b)+106)))
	r = aK
	N = b + 106
	goto l
B:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(b)+106)))
	if L&2 == 0 {
		r = L
		N = b + 106
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = l2
	aH = Fn11843(m, l6, 4096, 8685099, d - -64)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	c = -1
	goto b
C:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = l2
	aF = Fn11843(m, l6, 4096, 8840283, d+48)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	c = -1
	goto b
k:
	if p == 0 {
		goto B
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+229)))
	if aC&1 == 0 {
		goto A
	}
	aD = Fn4880(m, d+76)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD != -1 {
		goto j
	}
	goto C
r:
	if B&1 == 0 {
		goto D
	}
E:
	D = l6
F:
	E = Fn4879(m, e, l2, l3, l5, D, l7)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if E != 0 {
		b = E
		goto k
	}
	if f == 114 {
		goto f
	}
	F = 0
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	if aw != 1 {
		c = F
		goto b
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(e)+228)))
	if ax&128 == 0 {
		goto f
	}
	c = F
	goto b
D:
	C = 0
	au = int32(*(*uint8)(unsafe.Add(a, uint32(e)+228)))
	if au&128 == C {
		D = C
		goto F
	}
	goto E
s:
	H = 0
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(e)+228)))
	if ay&128 == H {
		I = H
		goto u
	}
	goto t
v:
	if f == 114 {
		c = -1
		goto b
	}
	O = r & 65531
	*(*uint16)(unsafe.Add(a, uint32(N))) = uint16(O)
	P = O
	goto w
x:
	s = Fn9459(m)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	*(*int64)(unsafe.Add(a, uint32(s)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(s))) = e
	Q = 0
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+229)))
	if aM&1 != 0 {
		c = Q
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+76))
	R = 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aN + R
	S = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aO = *(*int32)(unsafe.Add(a, uint32(S)+176))
	*(*int32)(unsafe.Add(a, uint32(S)+176)) = aO + R
	c = Q
	goto b
y:
	if f == 119 {
		goto G
	}
	if f != 97 {
		goto c
	}
	aS = Fn4873(m, b, 2, 0)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto c
G:
	aQ = Fn4881(m, e, b, l6)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ != -1 {
		goto c
	}
	c = -1
	goto b
z:
	i = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if i != 0 {
		goto H
	}
I:
	if f == 119 {
		goto J
	}
	V = -1
	a0 = m.G0
	l = a0 - 16
	m.G0 = l
	a1 = Fn4882(m, b, l6, 1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 == -1 {
		o = V
		goto e
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a3 == 2 {
		o = 0
		goto e
	}
	y = Fn9183(m, 0)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if y == 0 {
		goto K
	}
	a7 = Fn4873(m, b, 0, 1)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if a9 == 0 {
		g = b
		goto d
	}
	W = b
	X = b
L:
	z = 0
	t = Fn4870(m, W)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if t == 0 {
		g = z
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(t)+92))
	if bb == 0 {
		goto M
	}
	n = Fn4870(m, t)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if n == 0 {
		g = z
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(n)+92))
	if bd == 0 {
		goto N
	}
	Y = Fn4870(m, X)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if Y != n {
		W = n
		X = Y
		goto L
	}
	g = z
d:
	if g != 0 {
		goto O
	}
	A = b
P:
	bf = Fn4871(m, A, 0)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(A)))
	bi = Fn9253(m, bf, y, bh, 0)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi != 0 {
		goto Q
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if j == 0 {
		goto R
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aa&64 != 0 {
		goto g
	}
	bq = *(*int32)(unsafe.Add(a, uint32(j)))
	ab = bq - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	if ab != 0 {
		goto g
	}
	if aa&128 != 0 {
		goto S
	}
	Fn9438(m, j)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(b)+106)))
	bs = ac << 25 >> 31 & 48
	*(*uint8)(unsafe.Add(a, uint32(b)+96)) = uint8(bs)
	ad = ac
T:
	ae = 2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = af
	bt = ad | ae
	*(*uint16)(unsafe.Add(a, uint32(b)+106)) = uint16(bt)
	o = af
e:
	m.G0 = l + 16
	if o != -1 {
		goto c
	}
	c = V
	goto b
H:
	T = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if T&64 != 0 {
		goto h
	}
	aU = *(*int32)(unsafe.Add(a, uint32(i)))
	U = aU - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = U
	if U != 0 {
		goto h
	}
	if T&128 != 0 {
		goto U
	}
	Fn9438(m, i)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(b)+106)))
	aX = aW << 25 >> 31 & 48
	*(*uint8)(unsafe.Add(a, uint32(b)+96)) = uint8(aX)
	goto I
U:
	Fn27978(m, i)
	a = m.M
	goto h
J:
	aY = Fn4881(m, e, b, l6)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY != -1 {
		goto c
	}
	c = -1
	goto b
K:
	a5 = Fn9494(m, 8831182)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = a5
	o = -1
	goto e
M:
	g = t
	goto d
N:
	g = n
	goto d
O:
	A = g
	goto P
Q:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Z = 16
	*(*int32)(unsafe.Add(a, uint32(l))) = bm + Z
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = bl + Z
	bn = Fn11843(m, l6, 4096, 8511900, l)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	o = -1
	goto e
R:
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(b)+106)))
	ad = bp
	goto T
S:
	Fn27978(m, j)
	a = m.M
	goto g
m:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(k)+107)))
	if bE&1 == 0 {
		goto V
	}
	bG = *(*int32)(unsafe.Add(a, _consts[72]))
	bH = *(*int32)(unsafe.Add(a, uint32(k)+88))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+224))
	bJ = *(*int32)(unsafe.Add(a, uint32(bG+bI*12)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(k)+100))
	v = bJ + bK<<3
	bL = *(*int32)(unsafe.Add(a, uint32(v)))
	if bL != 0 {
		goto n
	}
	bM = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if bM != 0 {
		goto n
	}
	bN = *(*int32)(unsafe.Add(a, uint32(k)+56))
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = bN
n:
	bO = *(*int32)(unsafe.Add(a, uint32(v+4)))
	ai = bO
W:
	bP = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bP)+12)) = ai
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+229)))
	if bQ&1 != 0 {
		c = ag
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aj = 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bR + aj
	ak = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bS = *(*int32)(unsafe.Add(a, uint32(ak)+176))
	*(*int32)(unsafe.Add(a, uint32(ak)+176)) = bS + aj
	c = ag
	goto b
V:
	bF = *(*int32)(unsafe.Add(a, uint32(k+56)))
	ai = bF
	goto W
}
func Fn4882(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var X, b, c, Y, s, t, j, Z, aa, f, ab, ac, u, ad, p, ae int32
	var af, k, ag, ah, ai, aj, v, ak, al, am, an, ao, ap, aq, ar, as int32
	var at, au, w, q, av, aw, ax, ay, az, aA, aB, x, y, aC, aD, aE int32
	var aF, aG, z, aH, aI, aJ, aK, A, aL, aM, aN, aO, aP, B, aQ, C int32
	var aR, g, aS, aT, aU, aV, aW, aX, D, aY, aZ, a0, r, a1, a2, a3 int32
	var a4, a5, a6, E, a7, h, a8, a9, ba, F, bb, bc, bd, be, G, H int32
	var bf, I, J, l, bg, bh, K, bi, bj, e, L, i, bk, bl, bm, N int32
	var bn, bo, bp, bq, n, br, bs, bt, bu, bv, bw, O, bx, by, bz, bA int32
	var bB, bC, bD, bE, o, bF, bG, bH, bI, P, bJ, bK, bL, bM, bN, bO int32
	var bP, bQ, Q, bR, bS, bT, bU, bV, bW, R, bX, bY, bZ, b0, b1, b2 int32
	var b3, b4, b5, b6, b7, b8, S, b9, ca, cb, cc, cd, ce, cf, cg, ch int32
	var T, ci, U, V, cj, ck, cl, W, d int32
	_, _, _, _, _, _, _, _, _, _ = aA, a1, bi, bn, bp, bJ, bX, b0, b2, b9
	X = m.G0
	b = X - 112
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if l2 == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if Y == 0 {
		goto c
	}
	s = l0
	t = l0
i:
	j = Fn4870(m, s)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if j == 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)+92))
	if aa == 0 {
		p = j
		goto e
	}
	f = Fn4870(m, j)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)+92))
	if ac == 0 {
		p = f
		goto e
	}
	u = Fn4870(m, t)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if u != f {
		s = f
		t = u
		goto i
	}
c:
	k = 0
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+106)))
	if ag&2 != 0 {
		d = k
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	switch ah {
	case 0:
		goto j
	default:
		d = k
	case 3:
		goto k
	}
b:
	m.G0 = b + 112
	return d
l:
	if l0 == p {
		goto c
	}
	ae = Fn4882(m, p, l1, 1)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		d = ae
		goto b
	}
a:
	return 0
e:
	goto l
j:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+229)))
	if am&1 == 0 {
		goto m
	}
	ao = *(*int32)(unsafe.Add(a, _consts[72]))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+224))
	aq = *(*int32)(unsafe.Add(a, uint32(ao+ap*12)))
	if aq != 0 {
		goto d
	}
n:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	as = Fn8907(m, ar+16)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto o
	}
p:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = az + 16
	aA = Fn11843(m, l1, 4096, 8764349, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	d = -1
	goto b
k:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if ai != 0 {
		d = k
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	v = 0
	ak = Fn9264(m, aj, 8990680, 16, v, v)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = ak
	d = k
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if x&61440 != 0 {
		goto q
	}
	y = x
r:
	if y == 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l0
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+229)))
	if aE&1 != 0 {
		goto u
	}
	z = c + 180
v:
	aH = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aJ = Fn4838(m, b+92, aI, l1, 1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == -1 {
		goto w
	}
	A = 0
x:
	d = A
	goto b
m:
	an = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if an == 0 {
		goto n
	}
	goto d
o:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	w = 0
	q = Fn9264(m, au+16, 8990680, 18, w, w)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+229)))
	if aw&1 == 0 {
		goto y
	}
	ax = *(*int32)(unsafe.Add(a, _consts[72]))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+224))
	*(*int32)(unsafe.Add(a, uint32(ax+ay*12))) = q
z:
	if q != 0 {
		goto d
	}
	goto p
y:
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = q
	goto z
A:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+107)))
	if aL&1 == 0 {
		goto B
	}
	aN = *(*int32)(unsafe.Add(a, _consts[72]))
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+224))
	B = aN + aP*12 + 4
C:
	aQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if aQ != 0 {
		goto f
	}
	C = Fn9183(m, 0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(g)+229)))
	if aS&1 == 0 {
		goto D
	}
	aT = *(*int32)(unsafe.Add(a, _consts[72]))
	aU = *(*int32)(unsafe.Add(a, uint32(g)+224))
	*(*int32)(unsafe.Add(a, uint32(aT+aU*12)+4)) = C
E:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+107)))
	if aV&1 != 0 {
		goto F
	}
	D = g + 184
G:
	aY = *(*int32)(unsafe.Add(a, uint32(D)))
	if aY != 0 {
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	r = 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a0 + r
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aZ + r
	a1 = Fn11843(m, l1, 4096, 9280356, b+r)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	d = -1
	goto b
q:
	y = 0
	goto r
s:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if aC&240 != 0 {
		goto A
	}
	goto t
u:
	aF = *(*int32)(unsafe.Add(a, _consts[72]))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+224))
	z = aF + aG*12
	goto v
w:
	A = -1
	goto x
f:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l0
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+229)))
	if a4&1 != 0 {
		goto H
	}
	E = c + 180
I:
	a7 = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a7
	h = -1
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a9 = Fn4838(m, b+92, a8, l1, 1)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 == -1 {
		d = h
		goto b
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+106)))
	if F&256 == 0 {
		goto J
	}
	bc = *(*int32)(unsafe.Add(a, _consts[72]))
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+224))
	G = bc + be*12 + 4
K:
	if F&2 != 0 {
		goto L
	}
	H = 16
M:
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(l0+H))))
	I = bf & 61440
	if I == 8192 {
		goto N
	}
	J = 0
O:
	if I == 4096 {
		goto P
	}
	l = J
Q:
	if l == 0 {
		goto R
	}
	e = *(*int32)(unsafe.Add(a, uint32(G)))
	L = 0
	i = Fn9149(m, l, L, L)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if i == 0 {
		goto S
	}
	bp = Fn9248(m, e, 0, 2)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+104))
	Fn9155(m, e+24, i)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+107)))
	if bs&1 == 0 {
		goto T
	}
	bu = *(*int32)(unsafe.Add(a, _consts[72]))
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+224))
	O = bu + bw*12
U:
	bx = *(*int32)(unsafe.Add(a, uint32(O)))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+107)))
	if by&1 == 0 {
		goto V
	}
	bA = *(*int32)(unsafe.Add(a, _consts[72]))
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+224))
	bD = *(*int32)(unsafe.Add(a, uint32(bA+bC*12)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	o = bD + bE<<3
	bF = *(*int32)(unsafe.Add(a, uint32(o)))
	if bF != 0 {
		goto g
	}
	bG = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if bG != 0 {
		goto g
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = bH
g:
	bI = *(*int32)(unsafe.Add(a, uint32(o+4)))
	P = bI
W:
	bJ = Fn9248(m, bx, P, 0)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bL == 0 {
		goto h
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+107)))
	if bM&1 == 0 {
		goto X
	}
	bO = *(*int32)(unsafe.Add(a, _consts[72]))
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+224))
	Q = bO + bQ*12
Y:
	bR = *(*int32)(unsafe.Add(a, uint32(Q)))
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bT = Fn9253(m, bR, e, bS, 0)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bT == 0 {
		goto h
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	R = 16
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bW + R
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bV + R
	bX = Fn11843(m, l1, 4096, 9257979, b+80)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	Fn9157(m, i)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	d = h
	goto b
B:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	B = aM + 184
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(g)+184)) = C
	goto E
F:
	aW = *(*int32)(unsafe.Add(a, _consts[72]))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+224))
	D = aW + aX*12 + 4
	goto G
H:
	a5 = *(*int32)(unsafe.Add(a, _consts[72]))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+224))
	E = a5 + a6*12
	goto I
J:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	G = bb + 184
	goto K
L:
	H = 20
	goto M
N:
	J = 8509758
	goto O
P:
	l = 8790795
	goto Q
R:
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	K = 16
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bh + K
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bg + K
	bi = Fn11843(m, l1, 4096, 9235496, b+32)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	d = h
	goto b
S:
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	N = 16
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bm + N
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bl + N
	bn = Fn11843(m, l1, 4096, 9258139, b+48)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	d = h
	goto b
T:
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	O = bt + 180
	goto U
V:
	bz = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	P = bz
	goto W
h:
	b0 = Fn9156(m, i)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = Fn9246(m, e)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	Fn9157(m, i)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+104))
	if b5 != b6-n {
		goto Z
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = cb
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+107)))
	if cc&1 == 0 {
		goto aa
	}
	cd = *(*int32)(unsafe.Add(a, _consts[72]))
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+224))
	cg = *(*int32)(unsafe.Add(a, uint32(cd+cf*12)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	T = cg + ch<<3
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(T))) = 1
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	U = ci
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = U
	V = 0
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ck = Fn4838(m, b+92, cj, l1, V)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if ck == -1 {
		goto ac
	}
	W = V
ad:
	d = W
	goto b
X:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	Q = bN + 180
	goto Y
Z:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)))
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	S = 16
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b8 + S
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b7 + S
	b9 = Fn11843(m, l1, 4096, 9257979, b - -64)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	d = h
	goto b
aa:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 1
	U = n
	goto ab
ac:
	W = -1
	goto ad
}
func Fn5102(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, al, b, E, am, an, ao, F, G, ap, aq, ar, H, as, at, c int32
	var au, av, aw, ax, ay, az, aA, I, aB, u, aC, aD, J, K, aE, L int32
	var p, v, N, aF, aG, aH, O, w, aI, aJ, aK, aL, aM, aN, aO, aP int32
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, j, aZ, x, P, a0, a1, k int32
	var Q, R, a2, a3, l, a4, a5, d, a6, a7, a8, S, a9, T, ba, U int32
	var n, bb, bc, bd, be, e, bf, bg, bh, V, bi, W, bj, bk, bl, bm int32
	var bn, bo, bp, bq, br, g, q, bs, X, bt, Y, bu, bv, bw, y, Z int32
	var bx, by, bz, bA, aa, ab, bB, bC, r, bD, ac, ad, z, h, A, o int32
	var ae, B, af, ag, s, t, ah, ai, bE, bF, C, bG, bH, i, bI, bJ int32
	var aj, bK, D, bL, ak, bM int32
	_ = av
	f = 0
	al = m.G0
	b = al - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	E = -1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	am = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	ao = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(b+40))) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b+36))) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b+32))) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b+28))) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b+24))) = b + 100
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 80
	F = 16
	*(*int32)(unsafe.Add(a, uint32(b+F))) = b + 92
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 84
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 96
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 104
	if an == 8 {
		goto o
	}
	G = f
p:
	ap = Fn9561(m, am, G, 8532382, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == -1 {
		goto q
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ar == 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+104))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if as == 8 {
		goto r
	}
s:
	au = *(*int32)(unsafe.Add(a, _consts[74]))
	av = Fn9980(m, au, 8413189, 0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 112
	return
o:
	G = l0 + F
	goto p
a:
	return
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
t:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aA != 0 {
		goto u
	}
	I = 1
v:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aB != 0 {
		goto w
	}
	u = 1
x:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if 0 <= aC|aD {
		goto y
	}
	J = u
z:
	K = J + l3
	aE = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aE != 0 {
		goto A
	}
	L = K
B:
	p = L + l2
	v = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if v == 0 {
		w = p
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if aF == 7 {
		goto C
	}
	aH = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if aH != 0 {
		goto D
	}
	O = p
E:
	w = O
g:
	Fn5440(m, b+56, w, 9020198, 4)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn5480(m, b+56, aJ, aK, c, 0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aM == 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aN == 0 {
		goto h
	}
	Fn5441(m, b+56, 9011858, 2)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn5441(m, b+56, aP, aQ)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
h:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aS < 0 {
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aT < 0 {
		goto i
	}
	Fn5441(m, b+56, 9026684, 5)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn5476(m, b+56, aV)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn5476(m, b+56, aX)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
i:
	j = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if j == 0 {
		goto c
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	switch aZ - 6 {
	case 0:
		goto F
	case 1:
		goto G
	default:
	}
	bd = Fn11646(m, j)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	e = bd
j:
	Fn5441(m, b+56, 9028331, 3)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn5441(m, b+56, e+16, bg)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if V&64 != 0 {
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	W = bi - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	if W != 0 {
		goto c
	}
	if V&128 != 0 {
		goto H
	}
	Fn9438(m, e)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
c:
	if l2 != 0 {
		goto I
	}
J:
	if l3 != 0 {
		goto K
	}
L:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bm == 0 {
		goto k
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bn == 0 {
		goto k
	}
	Fn5441(m, b+56, 9106713, 5)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn5480(m, b+56, bp, bq, c, 0)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
k:
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	q = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	if bs&2 != 0 {
		goto M
	}
	bx = Fn5446(m, c, q, g)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if 0 <= bx {
		goto l
	}
	Fn9438(m, q)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
N:
	ax = Fn5545(m, c)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if 0 <= ax {
		goto t
	}
	Fn5012(m, c)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto f
r:
	at = *(*int32)(unsafe.Add(a, uint32(H)))
	c = *(*int32)(unsafe.Add(a, uint32(at-8)))
	if c != 0 {
		goto N
	}
	goto s
u:
	I = 3
	goto v
w:
	u = I
	goto x
y:
	J = u + 3
	goto z
A:
	L = K + 2
	goto B
C:
	aG = *(*int32)(unsafe.Add(a, uint32(N)+24))
	w = aG + p
	goto g
D:
	O = p + 2
	goto E
F:
	n = *(*int32)(unsafe.Add(a, uint32(j)))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if bb&64 != 0 {
		e = n
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = bc + 1
	e = n
	goto j
G:
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	P = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if P == 0 {
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	k = a1
	Q = P
O:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(k+8))))
	if R != 6 {
		goto P
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if a4&64 != 0 {
		d = l
		goto m
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = a5 + 1
	d = l
m:
	Fn5441(m, b+56, 9028331, 3)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn5441(m, b+56, d+16, a7)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if S&64 != 0 {
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	T = a9 - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		goto d
	}
	if S&128 != 0 {
		goto Q
	}
	Fn9438(m, d)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
d:
	U = Q - 1
	if U != 0 {
		k = k + (a0<<1&8 ^ 24)
		Q = U
		goto O
	}
	goto c
P:
	if R == 0 {
		goto d
	}
	a2 = Fn11646(m, k)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	d = a2
	goto m
Q:
	Fn27978(m, d)
	a = m.M
	goto d
H:
	Fn27978(m, e)
	a = m.M
	goto c
I:
	Fn5441(m, b+56, 9125883, 4)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto J
K:
	Fn5441(m, b+56, 9135641, 5)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto L
l:
	Fn9438(m, q)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(c)+120)))
	if aa == 0 {
		goto R
	}
	if aa&2 != 0 {
		goto n
	}
	r = Fn5458(m, c, b+108)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if r != 0 {
		goto S
	}
T:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
M:
	X = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if X != 0 {
		goto U
	}
V:
	Fn11741(m, c+136, g)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+136))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+140))
	y = bw
	Z = bv
W:
	if g != 0 {
		goto X
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = g + y
	goto l
U:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+144))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if uint32(g) < uint32(bt-Y) {
		y = Y
		Z = X
		goto W
	}
	goto V
X:
	base.MemoryCopy(m, y+Z, q, g)
	goto Y
R:
	ab = 0
	bB = Fn5465(m, l0, l1, c, ab, ab)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if 0 <= bB {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
n:
	C = Fn5549(m, c)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = 3825
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+172)))
	*(*uint8)(unsafe.Add(a, uint32(C)+4)) = uint8(bH)
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if bI != 10 {
		goto Z
	}
	D = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(l1))) = D
	if ak&65280 == 0 {
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = bM + 1
	goto b
S:
	ac = 9121617
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if ad == 0 {
		goto aa
	}
	z = r + 1
	h = ac
	A = 6
	o = ad
ab:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if o != ae {
		s = h
		t = o
		goto e
	}
	if ae == 0 {
		s = h
		t = o
		goto e
	}
	if A == 0 {
		s = h
		t = o
		goto e
	}
	B = 1
	af = h + B
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if ag != 0 {
		z = z + B
		h = af
		A = A - B
		o = ag
		goto ab
	}
	s = af
	t = 0
e:
	ah = s
	ai = t
ac:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	Fn9438(m, r)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if ai-bE == 0 {
		goto n
	}
	goto T
aa:
	ah = ac
	ai = 0
	goto ac
Z:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	if aj&65280 == 0 {
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = bK + 1
	goto b
}
func Fn6316(m *base.Module) {
	a := m.M
	var cw, f, cx, cy, cz, aU, cA, aV, cB, aW, ad, k, cC, ae, af, aX int32
	var ag, aY, ah, l, n, ai, cD, cE, aZ, a0, a1, D, E, cF, cG, cH int32
	var a2, a3, cI, cJ, a4, cK, a5, cL, a6, aj, o, cM, a7, ak, al, am int32
	var a8, an, p, q, ao, cN, cO, a9, ba, bb, F, G, cP, cQ, cR, bc int32
	var bd, be, cS, bf, cT, bg, cU, bh, H, bi, bj, cV, bk, bl, bm, c int32
	var bn, cW, cX, ap, aq, cY, bo, ar, bp, I, J, cZ, bq, c0, c1, br int32
	var as, bs, at, g, bt, bu, c2, bv, bw, r, c3, c4, au, bx, c5, c6 int32
	var K, by, bz, c7, bA, bB, bC, d, bD, c8, c9, av, aw, da, bE, ax int32
	var bF, L, N, db, bG, dc, dd, bH, ay, bI, az, h, bJ, bK, de, bL int32
	var bM, bN, s, df, dg, O, aA, dh, bO, P, bP, bQ, di, bR, bS, bT int32
	var e, bU, dj, dk, aB, aC, dl, bV, aD, bW, Q, R, dm, bX, dn, do int32
	var bY, aE, bZ, aF, i, b0, b1, dp, b2, b3, b4, t, dq, dr, S, aG int32
	var ds, b5, dt, du, dv, dw, aH, dx, b6, dy, dz, dA, T, dB, dC, b7 int32
	var b8, j, b9, dD, ca, dE, cb, dF, dG, cc, cd, dH, dI, dJ, ce, dK int32
	var dL, dM, b, aI, cf, aJ, u, v, aK, dN, dO, cg, ch, ci, U, V int32
	var dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, w, dZ, d0, cj, d1, aL int32
	var ck, aM, x, y, aN, d2, d3, cl, cm, cn, W, X, d4, d5, d6, aO int32
	var co, aP, z, A, aQ, d7, d8, cp, cq, cr, Y, Z, d9, ea, eb, aR int32
	var cs, aS, B, C, aT, ec, ed, ct, cu, cv, aa, ab, ee, ef, eg, ac int32
	var eh, ei int32
	_, _, _, _ = cW, c8, dj, dW
	cw = m.G0
	f = cw - 32
	m.G0 = f
	cx = *(*int32)(unsafe.Add(a, _consts[75]))
	switch cx {
	case 0:
		goto L
	default:
	case 2:
		goto M
	}
N:
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	cT = bf ^ 1
	*(*uint8)(unsafe.Add(a, _consts[77])) = uint8(cT)
	bg = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	cU = bf | bg
	*(*uint8)(unsafe.Add(a, _consts[79])) = uint8(cU)
	bh = *(*int32)(unsafe.Add(a, _consts[80]))
	if bh == 0 {
		goto O
	}
	j = bh
P:
	b9 = j + 16
	dD = Fn27950(m, b9, 9006187)
	a = m.M
	ca = dD + b9
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	if dE != 0 {
		goto Q
	}
	cb = 0
R:
	if cb == 0 {
		goto t
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if dF&64 != 0 {
		goto d
	}
	dG = *(*int32)(unsafe.Add(a, uint32(j)))
	cc = dG - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = cc
	if cc != 0 {
		goto d
	}
	cd = j
S:
	Fn9438(m, cd)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, _consts[80])) = 0
t:
	dI = Fn6318(m)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	if dI != -1 {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, _consts[75])) = 1
	w = *(*int32)(unsafe.Add(a, _consts[80]))
	if w != 0 {
		goto V
	}
b:
	m.G0 = f + 32
	return
L:
	cz = *(*int32)(unsafe.Add(a, _consts[81]))
	aU = Fn11250(m, cz, 8604163, 20)
	a = m.M
	if aU != 0 {
		goto W
	}
	ad = 0
X:
	if ad != 0 {
		goto Y
	}
	k = 0
Z:
	cC = *(*int32)(unsafe.Add(a, _consts[82]))
	if cC != 0 {
		goto h
	}
	if k == 0 {
		goto h
	}
	ae = -128
aa:
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[83])))
	if af != 0 {
		goto ab
	}
ac:
	a2 = ae + 4
	if a2 != 0 {
		ae = a2
		goto aa
	}
	a3 = 0
	*(*int32)(unsafe.Add(a, _consts[82])) = a3
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	Fn8924(m, a3, 2, 8923723, f)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto b
M:
	Fn6317(m, 8, 8902963)
	a = m.M
	cy = m.ExcPending
	if cy == 0 {
		goto b
	}
a:
	return
W:
	cA = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(cA+20)))
	cB = *(*int32)(unsafe.Add(a, _consts[84]))
	if aV != 0 {
		goto ad
	}
	aW = cB
ae:
	ad = aW
	goto X
ad:
	aW = aV
	goto ae
Y:
	k = ad + 16
	goto Z
h:
	cJ = *(*int32)(unsafe.Add(a, _consts[81]))
	a4 = Fn11250(m, cJ, 8604112, 25)
	a = m.M
	if a4 != 0 {
		goto af
	}
	aj = 0
ag:
	if aj != 0 {
		goto ah
	}
	o = 0
ai:
	cM = *(*int32)(unsafe.Add(a, _consts[85]))
	if cM != 0 {
		goto i
	}
	if o == 0 {
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[86]))
	if a7 != 0 {
		goto aj
	}
ak:
	be = 0
	*(*int32)(unsafe.Add(a, _consts[85])) = be
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = o
	Fn8924(m, be, 2, 8923651, f+16)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto b
al:
	*(*int32)(unsafe.Add(a, _consts[82])) = af
	goto h
ab:
	aX = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = 0
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if aY == ag {
		D = aX
		E = ag
		goto j
	}
	ah = k + 1
	l = aX
	n = aY
am:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ai == 0 {
		goto an
	}
	if n == ai {
		goto u
	}
	cD = Fn27806(m, n)
	a = m.M
	cE = Fn27806(m, ai)
	a = m.M
	if cD == cE {
		goto u
	}
	D = l
	E = n
j:
	cF = Fn27806(m, E)
	a = m.M
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	cH = Fn27806(m, cG)
	a = m.M
	if cF-cH == 0 {
		goto al
	}
	goto ac
ao:
	D = a0
	E = ag
	goto j
an:
	D = l
	E = n
	goto j
u:
	aZ = 1
	a0 = l + aZ
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if a1 != 0 {
		ah = ah + aZ
		l = a0
		n = a1
		goto am
	}
	goto ao
af:
	cK = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(cK+20)))
	cL = *(*int32)(unsafe.Add(a, _consts[84]))
	if a5 != 0 {
		goto ap
	}
	a6 = cL
aq:
	aj = a6
	goto ag
ap:
	a6 = a5
	goto aq
ah:
	o = aj + 16
	goto ai
i:
	*(*int32)(unsafe.Add(a, _consts[75])) = 1
	goto N
ar:
	*(*int32)(unsafe.Add(a, _consts[85])) = al
	goto i
aj:
	ak = a7
	al = 25488208
as:
	am = 0
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if a8 == am {
		F = ak
		G = am
		goto k
	}
	an = o + 1
	p = ak
	q = a8
at:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if ao == 0 {
		goto au
	}
	if q == ao {
		goto v
	}
	cN = Fn27806(m, q)
	a = m.M
	cO = Fn27806(m, ao)
	a = m.M
	if cN == cO {
		goto v
	}
	F = p
	G = q
k:
	cP = Fn27806(m, G)
	a = m.M
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	cR = Fn27806(m, cQ)
	a = m.M
	if cP-cR == 0 {
		goto ar
	}
	bc = al + 12
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	if bd != 0 {
		ak = bd
		al = bc
		goto as
	}
	goto ak
av:
	F = ba
	G = am
	goto k
au:
	F = p
	G = q
	goto k
v:
	a9 = 1
	ba = p + a9
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if bb != 0 {
		an = an + a9
		p = ba
		q = bb
		goto at
	}
	goto av
O:
	if bg&1 == 0 {
		goto e
	}
	H = Fn11250(m, 25636192, 9113515, 7)
	a = m.M
	if H == 0 {
		goto e
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if bi == 10 {
		goto aw
	}
	bk = H
	bl = bi
ax:
	if bl&255 != 7 {
		goto e
	}
	bm = *(*int32)(unsafe.Add(a, uint32(bk)))
	c = *(*int32)(unsafe.Add(a, _consts[87]))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bn == 0 {
		goto ay
	}
	ap = bn
az:
	aq = *(*int32)(unsafe.Add(a, uint32(bm)+16))
	cY = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(aq+(cY|ap)<<2)))
	if bo == -1 {
		goto aA
	}
	ar = bo + aq
	bp = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	if bp == c {
		at = ar
		goto w
	}
	I = ar
	J = bp
aB:
	cZ = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if cZ != ap {
		goto l
	}
	if J == 0 {
		goto l
	}
	bq = *(*int32)(unsafe.Add(a, uint32(J)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bq != c0 {
		goto l
	}
	c1 = Fn27942(m, J+16, c+16, bq)
	a = m.M
	if c1 == 0 {
		at = I
		goto w
	}
l:
	br = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if br == -1 {
		goto aC
	}
	as = br + aq
	bs = *(*int32)(unsafe.Add(a, uint32(as)+20))
	if bs != c {
		I = as
		J = bs
		goto aB
	}
	at = as
w:
	g = at
x:
	if g == 0 {
		goto e
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if bt == 10 {
		goto aD
	}
	bv = g
	bw = bt
aE:
	if bw&255 != 6 {
		au = 0
		goto y
	}
	r = *(*int32)(unsafe.Add(a, uint32(bv)))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if c3&64 != 0 {
		au = r
		goto y
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = c4 + 1
	au = r
y:
	bx = 0
	*(*uint8)(unsafe.Add(a, _consts[77])) = uint8(bx)
	*(*uint8)(unsafe.Add(a, _consts[79])) = uint8(bx)
	*(*int32)(unsafe.Add(a, _consts[80])) = au
e:
	c5 = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	if c5 != 0 {
		goto c
	}
	c6 = *(*int32)(unsafe.Add(a, _consts[80]))
	if c6 == 0 {
		goto aF
	}
aG:
	dt = *(*int32)(unsafe.Add(a, _consts[88]))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(dt))))
	if du == 0 {
		goto c
	}
	dv = int32(*(*uint8)(unsafe.Add(a, _consts[89])))
	if dv == 0 {
		goto c
	}
	dw = *(*int32)(unsafe.Add(a, _consts[90]))
	aH = Fn11250(m, dw, 9059016, 12)
	a = m.M
	if aH == 0 {
		goto c
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+8)))
	if dx != 6 {
		goto c
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aH)))
	dy = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	if dy == 0 {
		goto c
	}
	dz = *(*int32)(unsafe.Add(a, _consts[88]))
	dA = Fn27963(m, b6+16, dz)
	a = m.M
	if dA != 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, _consts[80]))
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(T)+4)))
	if dB&64 != 0 {
		goto d
	}
	dC = *(*int32)(unsafe.Add(a, uint32(T)))
	b7 = dC - 1
	*(*int32)(unsafe.Add(a, uint32(T))) = b7
	if b7 == 0 {
		cd = T
		goto S
	}
	goto d
aw:
	bj = *(*int32)(unsafe.Add(a, uint32(H)))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+16)))
	bk = bj + 8
	bl = cV
	goto ax
ay:
	cW = Fn11765(m, c)
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ap = cX
	goto az
aA:
	g = 0
	goto x
aC:
	g = 0
	goto x
aD:
	bu = *(*int32)(unsafe.Add(a, uint32(g)))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+16)))
	bv = bu + 8
	bw = c2
	goto aE
c:
	b8 = *(*int32)(unsafe.Add(a, _consts[80]))
	if b8 == 0 {
		goto t
	}
	j = b8
	goto P
aF:
	K = Fn11250(m, 25636192, 9028148, 4)
	a = m.M
	if K == 0 {
		goto m
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(K)+8)))
	if by == 10 {
		goto aH
	}
	bA = K
	bB = by
aI:
	if bB&255 != 7 {
		goto m
	}
	bC = *(*int32)(unsafe.Add(a, uint32(bA)))
	d = *(*int32)(unsafe.Add(a, _consts[87]))
	bD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bD == 0 {
		goto aJ
	}
	av = bD
aK:
	aw = *(*int32)(unsafe.Add(a, uint32(bC)+16))
	da = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(aw+(da|av)<<2)))
	if bE == -1 {
		goto aL
	}
	ax = bE + aw
	bF = *(*int32)(unsafe.Add(a, uint32(ax)+20))
	if bF == d {
		az = ax
		goto z
	}
	L = ax
	N = bF
aM:
	db = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if db != av {
		goto n
	}
	if N == 0 {
		goto n
	}
	bG = *(*int32)(unsafe.Add(a, uint32(N)+12))
	dc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bG != dc {
		goto n
	}
	dd = Fn27942(m, N+16, d+16, bG)
	a = m.M
	if dd == 0 {
		az = L
		goto z
	}
n:
	bH = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if bH == -1 {
		goto aN
	}
	ay = bH + aw
	bI = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	if bI != d {
		L = ay
		N = bI
		goto aM
	}
	az = ay
z:
	h = az
A:
	if h == 0 {
		goto m
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if bJ == 10 {
		goto aO
	}
	bL = h
	bM = bJ
aP:
	if bM&255 != 6 {
		goto aQ
	}
	bN = 0
	s = *(*int32)(unsafe.Add(a, uint32(bL)))
	df = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if df&64 != 0 {
		O = s
		aA = bN
		goto B
	}
	dg = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = dg + 1
	O = s
	aA = bN
B:
	*(*uint8)(unsafe.Add(a, _consts[79])) = uint8(aA)
	*(*int32)(unsafe.Add(a, _consts[80])) = O
	bO = O
aR:
	if bO != 0 {
		goto f
	}
	P = Fn11250(m, 25636192, 9018950, 5)
	a = m.M
	if P == 0 {
		goto f
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(P)+8)))
	if bP == 10 {
		goto aS
	}
	bR = P
	bS = bP
aT:
	if bS&255 != 7 {
		goto f
	}
	bT = *(*int32)(unsafe.Add(a, uint32(bR)))
	e = *(*int32)(unsafe.Add(a, _consts[87]))
	bU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bU == 0 {
		goto aU
	}
	aB = bU
aV:
	aC = *(*int32)(unsafe.Add(a, uint32(bT)+16))
	dl = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(aC+(dl|aB)<<2)))
	if bV == -1 {
		goto aW
	}
	aD = bV + aC
	bW = *(*int32)(unsafe.Add(a, uint32(aD)+20))
	if bW == e {
		aF = aD
		goto C
	}
	Q = aD
	R = bW
aX:
	dm = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if dm != aB {
		goto o
	}
	if R == 0 {
		goto o
	}
	bX = *(*int32)(unsafe.Add(a, uint32(R)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bX != dn {
		goto o
	}
	do = Fn27942(m, R+16, e+16, bX)
	a = m.M
	if do == 0 {
		aF = Q
		goto C
	}
o:
	bY = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if bY == -1 {
		goto aY
	}
	aE = bY + aC
	bZ = *(*int32)(unsafe.Add(a, uint32(aE)+20))
	if bZ != e {
		Q = aE
		R = bZ
		goto aX
	}
	aF = aE
C:
	i = aF
D:
	if i == 0 {
		goto f
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if b0 == 10 {
		goto aZ
	}
	b2 = i
	b3 = b0
a0:
	if b3&255 != 6 {
		goto a1
	}
	b4 = 0
	t = *(*int32)(unsafe.Add(a, uint32(b2)))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if dq&64 != 0 {
		S = t
		aG = b4
		goto E
	}
	dr = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = dr + 1
	S = t
	aG = b4
E:
	*(*uint8)(unsafe.Add(a, _consts[79])) = uint8(aG)
	*(*int32)(unsafe.Add(a, _consts[80])) = S
	b5 = S
a2:
	if b5 == 0 {
		goto c
	}
	goto aG
m:
	dh = *(*int32)(unsafe.Add(a, _consts[80]))
	bO = dh
	goto aR
aH:
	bz = *(*int32)(unsafe.Add(a, uint32(K)))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+16)))
	bA = bz + 8
	bB = c7
	goto aI
aJ:
	c8 = Fn11765(m, d)
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	av = c9
	goto aK
aL:
	h = 0
	goto A
aN:
	h = 0
	goto A
aO:
	bK = *(*int32)(unsafe.Add(a, uint32(h)))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+16)))
	bL = bK + 8
	bM = de
	goto aP
aQ:
	O = 0
	aA = 1
	goto B
f:
	ds = *(*int32)(unsafe.Add(a, _consts[80]))
	b5 = ds
	goto a2
aS:
	bQ = *(*int32)(unsafe.Add(a, uint32(P)))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+16)))
	bR = bQ + 8
	bS = di
	goto aT
aU:
	dj = Fn11765(m, e)
	a = m.M
	dk = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aB = dk
	goto aV
aW:
	i = 0
	goto D
aY:
	i = 0
	goto D
aZ:
	b1 = *(*int32)(unsafe.Add(a, uint32(i)))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+16)))
	b2 = b1 + 8
	b3 = dp
	goto a0
a1:
	S = 0
	aG = 1
	goto E
Q:
	cb = ca
	goto R
g:
	eh = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	m.T0[eh].(func(*base.Module))(m)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	goto b
a3:
	aL = 0
	ck = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	if ck == aL {
		W = b
		X = aL
		goto p
	}
	aM = 8788202
	x = b
	y = ck
a4:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aN == 0 {
		goto a5
	}
	if y == aN {
		goto F
	}
	d2 = Fn27806(m, y)
	a = m.M
	d3 = Fn27806(m, aN)
	a = m.M
	if d2 == d3 {
		goto F
	}
	W = x
	X = y
p:
	d4 = Fn27806(m, X)
	a = m.M
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	d6 = Fn27806(m, d5)
	a = m.M
	if d4-d6 == 0 {
		ac = 22849176
		goto g
	}
	aO = 0
	co = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	if co == aO {
		Y = b
		Z = aO
		goto q
	}
	aP = 8806307
	z = b
	A = co
a6:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aQ == 0 {
		goto a7
	}
	if A == aQ {
		goto G
	}
	d7 = Fn27806(m, A)
	a = m.M
	d8 = Fn27806(m, aQ)
	a = m.M
	if d7 == d8 {
		goto G
	}
	Y = z
	Z = A
q:
	d9 = Fn27806(m, Z)
	a = m.M
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	eb = Fn27806(m, ea)
	a = m.M
	if d9-eb == 0 {
		ac = 22849184
		goto g
	}
	aR = 0
	cs = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	if cs == aR {
		aa = b
		ab = aR
		goto r
	}
	aS = 8842537
	B = b
	C = cs
a8:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if aT == 0 {
		goto a9
	}
	if C == aT {
		goto H
	}
	ec = Fn27806(m, C)
	a = m.M
	ed = Fn27806(m, aT)
	a = m.M
	if ec == ed {
		goto H
	}
	aa = B
	ab = C
r:
	ee = Fn27806(m, ab)
	a = m.M
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	eg = Fn27806(m, ef)
	a = m.M
	if ee-eg != 0 {
		goto b
	}
	ac = 22849192
	goto g
T:
	ce = *(*int32)(unsafe.Add(a, _consts[94]))
	dK = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	if dK == 0 {
		goto b
	}
	dL = *(*int32)(unsafe.Add(a, _consts[75]))
	if dL != 2 {
		goto b
	}
	dM = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	if dM == 0 {
		goto ba
	}
	dS = *(*int32)(unsafe.Add(a, _consts[96]))
	if dS == 0 {
		goto bb
	}
bc:
	dU = *(*int32)(unsafe.Add(a, _consts[82]))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+8))
	dW = m.T0[dV].(func(*base.Module, int32) int32)(m, 25549620)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
bd:
	*(*int32)(unsafe.Add(a, _consts[75])) = 1
	Fn6315(m, 8461658)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	goto U
ba:
	b = ce + 16
	aI = 0
	cf = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	if cf == aI {
		U = b
		V = aI
		goto s
	}
	aJ = 8968933
	u = b
	v = cf
be:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aK == 0 {
		goto bf
	}
	if v == aK {
		goto I
	}
	dN = Fn27806(m, v)
	a = m.M
	dO = Fn27806(m, aK)
	a = m.M
	if dN == dO {
		goto I
	}
	U = u
	V = v
s:
	dP = Fn27806(m, V)
	a = m.M
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	dR = Fn27806(m, dQ)
	a = m.M
	if dP-dR != 0 {
		goto a3
	}
	ac = 22849168
	goto g
bg:
	U = ch
	V = aI
	goto s
bf:
	U = u
	V = v
	goto s
I:
	cg = 1
	ch = u + cg
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if ci != 0 {
		aJ = aJ + cg
		u = ch
		v = ci
		goto be
	}
	goto bg
bb:
	dT = int32(*(*uint8)(unsafe.Add(a, _consts[98])))
	if dT&1 == 0 {
		goto bd
	}
	goto bc
V:
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if dZ&64 != 0 {
		goto J
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(w)))
	cj = d0 - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = cj
	if cj != 0 {
		goto J
	}
	Fn9438(m, w)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
J:
	*(*int32)(unsafe.Add(a, _consts[80])) = 0
	goto b
bh:
	W = cm
	X = aL
	goto p
a5:
	W = x
	X = y
	goto p
F:
	cl = 1
	cm = x + cl
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if cn != 0 {
		aM = aM + cl
		x = cm
		y = cn
		goto a4
	}
	goto bh
bi:
	Y = cq
	Z = aO
	goto q
a7:
	Y = z
	Z = A
	goto q
G:
	cp = 1
	cq = z + cp
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if cr != 0 {
		aP = aP + cp
		z = cq
		A = cr
		goto a6
	}
	goto bi
K:
	aa = cu
	ab = aR
	goto r
a9:
	aa = B
	ab = C
	goto r
H:
	ct = 1
	cu = B + ct
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if cv != 0 {
		aS = aS + ct
		B = cu
		C = cv
		goto a8
	}
	goto K
	goto K
}
func Fn7204(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, aX, d, F, aa, aY, w, ab, aZ, ac, ad, ae, af, ag, a0, x int32
	var n, a1, i, a2, a3, y, a4, ah, g, z, ai, a5, a6, a7, aj, ak int32
	var j, al, am, an, a8, ao, ap, aq, a9, ba, bb, bc, bd, G, be, bf int32
	var bg, ar, bh, as, c, at, A, bi, bj, bk, k, au, av, aw, o, ax int32
	var bl, bm, bn, t, u, bo, bp, H, bq, ay, I, J, K, az, aA, aB int32
	var L, aC, N, br, bs, bt, bu, bv, bw, bx, O, by, bz, bA, aD, B int32
	var p, aE, bB, bC, h, bD, C, aF, P, bE, bF, bG, aG, aH, b, e int32
	var f, aI, aJ, Q, aK, aL, aM, D, R, aN, aO, S, aP, bH, aQ, q int32
	var r, T, E, aR, bI, bJ, bK, l, aS, aT, aU, bL, bM, bN, U, aV int32
	var V, aW, v, bO, bP, W, X, Y, Z, bQ int32
	var bR, bS, bT, bU float64
	_, _ = bf, bz
	s = 0
	aX = m.G0
	d = aX - 16
	m.G0 = d
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(F-4) <= 4294967292 {
		goto o
	}
	w = l0 + 48
	ab = 9
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aZ != 7 {
		goto p
	}
	if F != 1 {
		goto q
	}
	B = *(*int32)(unsafe.Add(a, uint32(w)))
	p = *(*int32)(unsafe.Add(a, uint32(B)+24))
	if p != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23159960
d:
	m.G0 = d + 16
	return
f:
	Fn9525(m, Z, X, 0, Y, W)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto d
o:
	aa = 1
	Fn9524(m, aa, 3)
	a = m.M
	aY = m.ExcPending
	if aY == 0 {
		W = 0
		X = s
		Y = s
		Z = aa
		goto f
	}
a:
	return
p:
	W = w
	X = 1
	Y = 6
	Z = ab
	goto f
r:
	aE = Fn11256(m, p)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aE
	Fn11262(m, aE)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	bD = *(*int32)(unsafe.Add(a, uint32(h)+16))
	C = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aF = 4
	P = bD + C<<(uint(aF)%32)
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if bE&aF == 0 {
		goto i
	}
	bF = *(*int32)(unsafe.Add(a, uint32(B)+20))
	bG = *(*int32)(unsafe.Add(a, uint32(B)+24))
	if bF != bG {
		goto i
	}
	aG = p & 7
	aH = 0
	if 8 <= uint32(p) {
		goto t
	}
	aK = P
	aL = aH
u:
	aM = aG
	D = aK
	R = aL
v:
	*(*int32)(unsafe.Add(a, uint32(D))) = R
	*(*int32)(unsafe.Add(a, uint32(D+8))) = 4
	aN = 1
	aO = aM - aN
	if aO != 0 {
		aM = aO
		D = D + 16
		R = R + aN
		goto v
	}
w:
	v = p + C
j:
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = 0
	bO = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = v
	bP = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = bP + (v - bO)
	goto d
q:
	if F != 3 {
		x = 0
		goto g
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ac == 3 {
		x = 1
		goto g
	}
	ad = 2
	if ac != ad {
		goto x
	}
	x = 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(w)))
	a1 = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if a1 == 0 {
		goto s
	}
	i = l0 - -64
	a2 = Fn11253(m)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = a2
	y = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if x != 0 {
		goto y
	}
	if y == 0 {
		goto d
	}
	bh = *(*int32)(unsafe.Add(a, uint32(n)+16))
	as = y
	c = bh
	at = 0
	A = s
z:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if bi&4 != 0 {
		goto A
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k = bj
	au = bk
	av = A
	aw = c + 24
B:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o == 0 {
		goto b
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ax != 4 {
		goto C
	}
	if o != 4 {
		goto D
	}
	bl = *(*int32)(unsafe.Add(a, uint32(i)))
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if bl == bm {
		goto c
	}
b:
	aD = as - 1
	if aD != 0 {
		as = aD
		c = aw
		at = k
		A = av
		goto z
	}
	goto d
x:
	ae = 3
	af = l0 + 80
	ag = Fn9545(m, af, ae)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if ag == 2 {
		W = af
		X = ae
		Y = ad
		Z = ab
		goto f
	}
	x = base.B2i32(ag != 0)
	goto g
y:
	if y == 0 {
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	ah = y
	g = a4
	z = 0
	ai = s
E:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if a5&4 != 0 {
		goto F
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aj = a7
	ak = z
	j = a6
	al = g + 24
G:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch am {
	case 0:
		goto h
	default:
		ao = g
		ap = am
	case 10:
		goto H
	}
I:
	aq = ap & 255
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aq != a9 {
		goto h
	}
	if 4 <= uint32(aq) {
		goto J
	}
K:
	if j != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	G = 4
k:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = G
	be = *(*int32)(unsafe.Add(a, uint32(l1)))
	bf = Fn11301(m, be, d)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
h:
	ar = ah - 1
	if ar != 0 {
		ah = ar
		g = al
		z = ak
		ai = j
		goto E
	}
	goto d
F:
	aj = z
	ak = z + 1
	j = ai
	al = g + 16
	goto G
H:
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(an)+16)))
	ao = an + 8
	ap = a8
	goto I
J:
	ba = Fn11682(m, i, ao)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba == 0 {
		goto h
	}
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if bc&64 != 0 {
		G = 6
		goto k
	}
	bd = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = bd + 1
	G = 262
	goto k
A:
	k = at
	au = A
	av = A + 1
	aw = c + 16
	goto B
c:
	if k != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	O = 4
l:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = O
	by = *(*int32)(unsafe.Add(a, uint32(l1)))
	bz = Fn11301(m, by, d)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto b
e:
	bu = Fn11676(m, i, c)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu != 0 {
		goto b
	}
	goto c
N:
	bT = *(*float64)(unsafe.Add(a, uint32(i)))
	bU = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_eq(bT, bU) != 0 {
		goto c
	}
	goto b
O:
	bS = *(*float64)(unsafe.Add(a, uint32(c)))
	bt = *(*int32)(unsafe.Add(a, uint32(i)))
	if base.F64_ne(bS, base.F64_convert_i32_s(bt)) != 0 {
		goto b
	}
	goto c
P:
	if o != 6 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if t == u {
		goto c
	}
	bo = int32(*(*int8)(unsafe.Add(a, uint32(t)+16)))
	if bo <= 57 {
		goto Q
	}
R:
	H = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if H != bq {
		goto b
	}
	ay = 16
	I = 0
	if H == I {
		N = I
		goto m
	}
	J = t + ay
	K = u + ay
	az = H
S:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if aA == aB {
		goto T
	}
	N = aA - aB
m:
	if N == 0 {
		goto c
	}
	goto b
U:
	if o == 5 {
		goto N
	}
	if o != 4 {
		goto e
	}
	bR = *(*float64)(unsafe.Add(a, uint32(i)))
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if base.F64_eq(bR, base.F64_convert_i32_s(bn)) != 0 {
		goto c
	}
	goto b
C:
	switch ax - 5 {
	case 0:
		goto U
	case 1:
		goto P
	default:
		goto e
	}
D:
	if o == 5 {
		goto O
	}
	goto e
V:
	br = Fn11707(m, t, u)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br != 0 {
		goto c
	}
	goto b
Q:
	bp = int32(*(*int8)(unsafe.Add(a, uint32(u)+16)))
	if bp < 58 {
		goto V
	}
	goto R
T:
	L = 1
	aC = az - L
	if aC != 0 {
		J = J + L
		K = K + L
		az = aC
		goto S
	}
	N = I
	goto m
M:
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if bw&64 != 0 {
		O = 6
		goto l
	}
	bx = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = bx + 1
	O = 262
	goto l
i:
	S = *(*int32)(unsafe.Add(a, uint32(w)))
	aP = *(*int32)(unsafe.Add(a, uint32(S)+20))
	if aP == 0 {
		v = C
		goto j
	}
	bH = *(*int32)(unsafe.Add(a, uint32(S)+16))
	aQ = 0
	q = P
	r = bH
	T = C
	E = s
	aR = aP
W:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(S)+8)))
	if bI&4 != 0 {
		goto X
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(r)+20))
	bK = *(*int32)(unsafe.Add(a, uint32(r)+16))
	l = bJ
	aS = E
	aT = bK
	aU = r + 24
Y:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if bL != 0 {
		goto Z
	}
	aV = q
	V = T
aa:
	aW = aR - 1
	if aW != 0 {
		aQ = l
		q = aV
		r = aU
		T = V
		E = aS
		aR = aW
		goto W
	}
	v = V
	goto j
t:
	b = P
	e = aH
ab:
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = 4
	*(*int32)(unsafe.Add(a, uint32(b+120))) = f
	*(*int32)(unsafe.Add(a, uint32(b+112))) = e + 7
	*(*int32)(unsafe.Add(a, uint32(b+104))) = f
	*(*int32)(unsafe.Add(a, uint32(b+96))) = e + 6
	*(*int32)(unsafe.Add(a, uint32(b+88))) = f
	*(*int32)(unsafe.Add(a, uint32(b+80))) = e + 5
	*(*int32)(unsafe.Add(a, uint32(b+72))) = f
	*(*int32)(unsafe.Add(a, uint32(b - -64))) = e + f
	*(*int32)(unsafe.Add(a, uint32(b+56))) = f
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e + 3
	*(*int32)(unsafe.Add(a, uint32(b+40))) = f
	*(*int32)(unsafe.Add(a, uint32(b+32))) = e + 2
	*(*int32)(unsafe.Add(a, uint32(b+24))) = f
	*(*int32)(unsafe.Add(a, uint32(b+16))) = e + 1
	aI = 8
	*(*int32)(unsafe.Add(a, uint32(b+aI))) = f
	aJ = b + 128
	Q = e + aI
	if Q != p&-8 {
		b = aJ
		e = Q
		goto ab
	}
	if aG == 0 {
		goto w
	}
	aK = aJ
	aL = Q
	goto u
X:
	l = aQ
	aS = E + 1
	aT = E
	aU = r + 16
	goto Y
Z:
	if l != 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aT
	U = 4
n:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = U
	aV = q + 16
	V = T + 1
	goto aa
ac:
	*(*int32)(unsafe.Add(a, uint32(q))) = l
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if bM&64 != 0 {
		U = 6
		goto n
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = bN + 1
	U = 262
	goto n
}
func Fn8943(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, aZ, b, X, C, D, d, e, Y, a0, a1, Z, aa, c, ab, ac int32
	var a2, ad, ae, E, a3, a4, a5, af, t, a6, u, ag, f, a7, ah, F int32
	var a8, G, a9, ba, ai, aj, ak, v, n, al, H, bb, g, am, bc, bd int32
	var be, I, J, w, bf, bg, an, ao, ap, bh, aq, bi, ar, as, K, at int32
	var au, o, bj, bk, bl, bm, bn, bo, bp, bq, br, av, h, bs, bt, bu int32
	var x, bv, bw, p, i, bx, aw, by, bz, bA, q, L, bB, bC, ax, bD int32
	var j, N, bE, bF, ay, bG, k, bH, az, bI, bJ, bK, bL, bM, aA, aB int32
	var bN, aC, aD, bO, bP, y, aE, bQ, bR, O, bS, bT, z, bU, bV, bW int32
	var aF, aG, P, A, Q, aH, bX, bY, bZ, b0, aI, aJ, R, b1, aK, b2 int32
	var aL, b3, l, aM, b4, b5, b6, S, T, B, b7, b8, aN, aO, aP, b9 int32
	var aQ, ca, aR, aS, U, aT, aU, r, cb, cc, cd, ce, cf, cg, ch, ci int32
	var cj, aV, aW, V, aX, aY, ck, W, cl, cm, cn, co int32
	var cp, cq, cr, cs int64
	_, _, _, _, _, _, _, _, _ = a0, a5, bm, bn, bz, bV, bZ, ce, cf
	s = 0
	aZ = m.G0
	b = aZ - 8640
	m.G0 = b
	X = -1
	C = s
	D = s
	d = s
	e = s
p:
	switch X - 1 {
	case 0:
		aG = C
		P = D
		A = d
		Q = e
		goto q
	case 1:
		aa = C
		c = D
		goto r
	default:
	}
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(Y)
	a0 = 25636280
	a1 = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[99])) = b + 8384
	Z = b + 12
	if Z == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = Z
	aa = Y
	c = a1
r:
	if aa == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[99])) = c
	z = 0
f:
	bU = *(*int32)(unsafe.Add(a, _consts[102]))
	if bU == 0 {
		goto u
	}
	bV = 25636280
	bW = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[99])) = b + 4112
	aF = b + 12
	if aF == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = aF
	aG = 0
	P = c
	A = bW
	Q = z
q:
	if aG == 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, _consts[99])) = A
	aI = P
	aJ = A
	R = Q
y:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if b1 == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = aI
	aK = 1
	b2 = R & aK
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = uint8(b2)
	aL = 0
	b3 = m.G0
	l = b3 - 160
	m.G0 = l
	aM = Fn27732(m, b+16, l+156, 25709128, 25709132, aK)
	a = m.M
	if aM == -1 {
		goto c
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[108]))
	b5 = Fn27730(m, aM, b4, l+8, 0)
	a = m.M
	if b5 == -1 {
		goto c
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l)+32))
	if b6&61440 != 16384 {
		goto A
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)+156))
	T = Fn27955(m, S)
	a = m.M
	B = *(*int32)(unsafe.Add(a, _consts[108]))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if b7 != 46 {
		goto g
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	if b8 != 0 {
		goto g
	}
	aN = 1
	aO = T + aN
	aR = aO
	aS = aO
	U = aL
	aT = aN
	aU = 0
B:
	r = Fn27977(m, aR+aU+1)
	a = m.M
	if r == 0 {
		goto C
	}
	cb = 47
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(cb)
	cc = Fn27949(m, r+1, S)
	a = m.M
	if U != 0 {
		goto D
	}
E:
	if aT == 0 {
		goto F
	}
G:
	cf = 25525180
	cg = *(*int32)(unsafe.Add(a, _consts[109]))
	*(*int32)(unsafe.Add(a, _consts[109])) = r
	ch = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	if ch != 0 {
		goto H
	}
I:
	ci = 1
	*(*uint8)(unsafe.Add(a, _consts[110])) = uint8(ci)
c:
	m.G0 = l + 160
z:
	m.G0 = b + 8640
	return R & 1
a:
	cj = int32(m.ExcTag)
	cs = int64(m.ExcVals[0])
	m.ExcPending = 0
	if cj == 0 {
		goto J
	}
	m.ExcPending = 1
K:
	return 0
s:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ab = 0
	*(*uint8)(unsafe.Add(a, _consts[111])) = uint8(ab)
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ac == ab {
		goto b
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
	if a2&1 == 0 {
		goto L
	}
	h = ac
M:
	bs = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if bs == 19 {
		goto N
	}
O:
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bt != 0 {
		goto b
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if bu == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = c
	x = e & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = uint8(x)
	bv = Fn8905(m, h+16, b+4288)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = c
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = uint8(x)
	p = Fn27955(m, b+4288)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = c
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = uint8(x)
	i = Fn9485(m, p&-8+24)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	aw = i + 16
	if p != 0 {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = i
	by = 0
	*(*uint8)(unsafe.Add(a, uint32(p+aw))) = uint8(by)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = c
	bz = Fn11297(m, 25636236, i)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
b:
	q = 0
	L = *(*int32)(unsafe.Add(a, _consts[113]))
	if L == q {
		j = q
		goto h
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if bB == 0 {
		j = q
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = c
	bC = e & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = uint8(bC)
	ax = b + 8588
	Fn11754(m, ax, L)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	j = ax
h:
	N = *(*int32)(unsafe.Add(a, _consts[114]))
	if N == 0 {
		k = q
		goto i
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if bE == 0 {
		k = q
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = c
	bF = e & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = uint8(bF)
	ay = b + 8548
	Fn11754(m, ay, N)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	k = ay
i:
	bH = *(*int32)(unsafe.Add(a, _consts[115]))
	if bH != -1 {
		goto R
	}
S:
	if j == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = c
	bK = e & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = uint8(bK)
	bL = Fn11875(m, 0, j)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if bL == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[99])) = c
	aE = 0
T:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = c
	bQ = e & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = uint8(bQ)
	Fn11761(m, j)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	O = aE
U:
	if k == 0 {
		z = O
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = c
	bS = e & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = uint8(bS)
	Fn11761(m, k)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	z = O
	goto f
L:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = c
	ad = e & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = uint8(ad)
	ae = b + 16
	E = *(*int32)(unsafe.Add(a, _consts[109]))
	if ae == 0 {
		goto V
	}
	a4 = Fn27955(m, E)
	a = m.M
	if 4095 < uint32(a4+1) {
		goto W
	}
	a5 = Fn27949(m, ae, E)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = c
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = uint8(ad)
	af = 0
	t = m.G0
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	u = a6 + 16
	ag = Fn27955(m, u)
	a = m.M
	if ag == af {
		goto X
	}
	f = ag - 1
Y:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(f+u))))
	if a7 != 47 {
		goto Z
	}
	F = f + 1
	if f == 0 {
		goto aa
	}
	if uint32(f) < 32768 {
		ai = f
		aj = F
		goto k
	}
	a9 = Fn9485(m, F)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	v = f
	n = a9
	al = 1
ab:
	if v != 0 {
		goto ac
	}
ad:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(v+n))) = uint8(H)
	bb = m.G0
	g = bb - 160
	m.G0 = g
	am = Fn27732(m, n, g+156, 25709128, 25709132, 1)
	a = m.M
	if am == -1 {
		goto d
	}
	bc = *(*int32)(unsafe.Add(a, _consts[108]))
	bd = Fn27730(m, am, bc, g+8, 0)
	a = m.M
	if bd == -1 {
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if be&61440 != 16384 {
		goto ae
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)+156))
	J = Fn27955(m, I)
	a = m.M
	w = *(*int32)(unsafe.Add(a, _consts[108]))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if bf != 46 {
		goto l
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if bg != 0 {
		goto l
	}
	an = 1
	ao = J + an
	ar = ao
	as = ao
	K = H
	at = an
	au = 0
af:
	o = Fn27977(m, ar+au+1)
	a = m.M
	if o == 0 {
		goto ag
	}
	bj = 47
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(bj)
	bk = Fn27949(m, o+1, I)
	a = m.M
	if K != 0 {
		goto ah
	}
ai:
	if at == 0 {
		goto aj
	}
ak:
	bn = 25525180
	bo = *(*int32)(unsafe.Add(a, _consts[109]))
	*(*int32)(unsafe.Add(a, _consts[109])) = o
	bp = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	if bp != 0 {
		goto al
	}
am:
	bq = 1
	*(*uint8)(unsafe.Add(a, _consts[110])) = uint8(bq)
d:
	m.G0 = g + 160
	if al != 0 {
		goto an
	}
ao:
	m.G0 = t
m:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if av == 0 {
		goto b
	}
	h = av
	goto M
V:
	a3 = Fn27951(m, E)
	a = m.M
	if a3 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[69])) = 48
	goto e
W:
	*(*int32)(unsafe.Add(a, _consts[69])) = 68
	goto e
X:
	m.G0 = t
	goto m
k:
	ak = t - (aj+15)&-16
	m.G0 = ak
	v = ai
	n = ak
	al = af
	goto ab
ap:
	*(*int32)(unsafe.Add(a, _consts[69])) = 44
	m.G0 = t
	goto m
Z:
	ah = f - 1
	if ah != -1 {
		f = ah
		goto Y
	}
	goto ap
aa:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if a8 == 47 {
		goto aq
	}
	G = 0
ar:
	ai = G
	aj = G + 1
	goto k
aq:
	G = F
	goto ar
ac:
	base.MemoryCopy(m, n, u, v)
	goto ad
ae:
	*(*int32)(unsafe.Add(a, _consts[69])) = 54
	goto d
l:
	ap = J + 1
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	aq = base.B2i32(bh != 0)
	bi = Fn27955(m, w)
	a = m.M
	ar = ap + aq
	as = ap
	K = aq
	at = H
	au = bi
	goto af
ag:
	*(*int32)(unsafe.Add(a, _consts[69])) = 48
	goto d
ah:
	bl = 47
	*(*uint8)(unsafe.Add(a, uint32(o+as))) = uint8(bl)
	goto ai
aj:
	bm = Fn27949(m, bk+J+K, w)
	a = m.M
	goto ak
al:
	Fn27978(m, bo)
	a = m.M
	goto am
an:
	Fn9438(m, n)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto ao
N:
	cp = *(*int64)(unsafe.Add(a, uint32(h)+16))
	cq = *(*int64)(unsafe.Add(a, uint32(h+24)))
	cr = *(*int64)(unsafe.Add(a, uint32(h+27)))
	if cp^7237954635114312787|(cq^7142837056755886368)|(cr^7306086967038735728) == 0 {
		goto b
	}
	goto O
P:
	base.MemoryCopy(m, aw, b+4288, p)
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = c
	az = e & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = uint8(az)
	bI = Fn11410(m, 8819824, 18)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = c
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = uint8(az)
	Fn10042(m, bI)
	a = m.M
	goto S
j:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = c
	aA = e & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = uint8(aA)
	aB = Fn11875(m, l1, l0)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	aC = 0
	aD = base.B2i32(aB == aC)
	if k == aC {
		y = aD
		goto n
	}
	if aB != 0 {
		y = aD
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = c
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = uint8(aA)
	bO = Fn11875(m, 0, k)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	y = base.B2i32(bO == 0)
n:
	*(*int32)(unsafe.Add(a, _consts[99])) = c
	if j == 0 {
		O = y
		goto U
	}
	aE = y
	goto T
u:
	aI = c
	aJ = d
	R = z
	goto y
v:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = P
	aH = 1
	bX = Q & aH
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = uint8(bX)
	bY = *(*int32)(unsafe.Add(a, _consts[102]))
	bZ = Fn9976(m, bY, aH)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto x
A:
	*(*int32)(unsafe.Add(a, _consts[69])) = 54
	goto c
g:
	aP = T + 1
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	aQ = base.B2i32(b9 != 0)
	ca = Fn27955(m, B)
	a = m.M
	aR = aP + aQ
	aS = aP
	U = aQ
	aT = aL
	aU = ca
	goto B
C:
	*(*int32)(unsafe.Add(a, _consts[69])) = 48
	goto c
D:
	cd = 47
	*(*uint8)(unsafe.Add(a, uint32(r+aS))) = uint8(cd)
	goto E
F:
	ce = Fn27949(m, cc+T+U, B)
	a = m.M
	goto G
H:
	Fn27978(m, cg)
	a = m.M
	goto I
J:
	aV = int32(cs)
	m.G0 = b
	aW = *(*int32)(unsafe.Add(a, uint32(aV+4)))
	V = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = b + 12
	aY = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if aY == 0 {
		goto o
	}
	if aX == 0 {
		goto o
	}
	ck = *(*int32)(unsafe.Add(a, uint32(V)))
	if ck == aX {
		goto as
	}
	W = 0
at:
	if W != 0 {
		goto au
	}
	Fn12098(m, V, aW)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	W = aY
	goto at
au:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))))
	cn = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	X = W
	C = aW
	D = cl
	d = cn
	e = cm
	goto p
}
func Fn9328(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var cr, cs, ct, cu, cv, av, aw, ax, cw, ay, cx, cy, w, az, aA, cz int32
	var cA, cB, aB, aC, aD, cC, aE, g, U, cD, V, W, h, p, aF, cE int32
	var x, aG, aH, cF, cG, X, aI, aJ, aK, q, k, i, cH, aL, aM, f int32
	var cI, cJ, aN, cK, cL, cM, cN, aO, cO, cP, cQ, cR, aP, cS, aQ, cT int32
	var cU, aR, y, cV, cW, Y, aS, cX, cY, r, aT, cZ, c0, c1, aU, c2 int32
	var c3, aV, c4, Z, c5, aW, c6, c7, c8, c9, s, z, aX, aY, da, aZ int32
	var a0, a1, a2, j, l, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd int32
	var be, A, bf, bg, bh, B, aa, ab, bi, bj, C, ac, bk, bl, bm, bn int32
	var ad, ae, bo, bp, bq, af, br, ag, bs, bt, db, bu, b, ah, dc, dd int32
	var de, D, bv, df, dg, bw, dh, bx, by, bz, bA, ai, E, di, dj, bB int32
	var dk, dl, F, bC, dm, bD, dn, do, G, bE, bF, H, bG, t, dp, bH int32
	var bI, dq, aj, bJ, bK, dr, bL, ds, dt, I, J, bM, K, L, bN, du int32
	var bO, dv, bP, ak, al, am, bQ, bR, dw, dx, bS, dy, bT, bU, dz, bV int32
	var dA, dB, n, dC, dD, bW, N, dE, bX, o, bY, bZ, b0, O, P, b1 int32
	var dF, dG, dH, an, ao, b2, dI, b3, dJ, ap, b4, dK, b5, dL, aq, b6 int32
	var dM, b7, dN, dO, dP, dQ, dR, ar, as, b8, b9, dS, dT, dU, dV, ca int32
	var dW, d, dX, Q, cb, e, dY, dZ, d0, R, d1, S, cc, d2, cd, d3 int32
	var d4, d5, d6, u, T, ce, cf, v, cg, ch, d7, d8, d9, ea, at, ci int32
	var cj, eb, ec, ck, cl, ed, cm, c, ee, ef, cn, eg, co, eh, au, ei int32
	var cp, ej, cq int32
	cr = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if cr != 1 {
		goto b
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ct = *(*int32)(unsafe.Add(a, uint32(cs+l3<<2)))
	if ct != 0 {
		goto b
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	av = 2
	aw = cu + cv<<(uint(av)%32)
	ax = 0
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if cw&av == ax {
		g = ax
		goto c
	}
	ay = 0
	cx = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(aw)))
	w = cx + cy*56
	az = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if az == ay {
		g = ay
		goto c
	}
	aA = 0
	cz = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if aA <= cz {
		g = aA
		goto c
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	cB = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aB = 28
	aC = cA + cB*aB + az*aB
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC-4))))
	if aD != 126 {
		goto k
	}
l:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(aC-2))))
	if cC == 8 {
		goto m
	}
	aE = 0
n:
	g = aE
c:
	U = 0
o:
	cD = *(*int32)(unsafe.Add(a, uint32(l2)))
	V = *(*int32)(unsafe.Add(a, uint32(cD)))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(a, uint32(aw+U<<2)))
	p = W + h*56
	aF = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aF != 0 {
		goto p
	}
q:
	aJ = V * 56
	aK = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if aK == 0 {
		goto a
	}
	q = W + l3*56
	k = W + aJ
	i = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	cH = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aL = cH + aK
	aM = aL * 28
	f = i + aM
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(f-4))))
	switch cI - 42 {
	case 0, 120:
		goto r
	case 1, 2, 4, 5, 35, 83, 109, 110, 127, 156, 161, 166:
		goto s
	default:
	case 36, 84:
		goto t
	case 65:
		goto u
	case 145, 146, 153:
		goto v
	}
a:
	c9 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = c9 + aJ
	z = *(*int32)(unsafe.Add(a, uint32(s)+20))
	aX = z & 3
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	da = *(*int32)(unsafe.Add(a, uint32(s)+24))
	aZ = da << 2
	a0 = aY + aZ
	if uint32(z) < 4 {
		goto w
	}
	a2 = -1
	j = 0
	l = a0
	a3 = a2
	a4 = a2
x:
	a5 = j + 3
	a6 = j + 2
	a7 = j + 1
	a8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if a8 == h {
		goto y
	}
	a9 = a3
z:
	ba = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if ba == h {
		goto A
	}
	bb = a9
B:
	bc = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bc == h {
		goto C
	}
	bd = bb
D:
	be = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if be == h {
		goto E
	}
	A = bd
F:
	if l3 == a8 {
		goto G
	}
	bf = a4
H:
	if l3 == ba {
		goto I
	}
	bg = bf
J:
	if l3 == bc {
		goto K
	}
	bh = bg
L:
	if l3 == be {
		goto M
	}
	B = bh
N:
	aa = j + 4
	if aa != z&-4 {
		j = aa
		l = l + 16
		a3 = A
		a4 = B
		goto x
	}
	if aX == 0 {
		bq = A
		af = B
		goto O
	}
	ab = aa
	bi = A
	bj = B
P:
	C = ab
	ac = aY + (ab<<2 + aZ)
	bk = aX
	bl = bi
	bm = bj
Q:
	bn = *(*int32)(unsafe.Add(a, uint32(ac)))
	if bn == h {
		goto R
	}
	ad = bl
S:
	if l3 == bn {
		goto T
	}
	ae = bm
U:
	bo = 1
	bp = bk - bo
	if bp != 0 {
		C = C + bo
		ac = ac + 4
		bk = bp
		bl = ad
		bm = ae
		goto Q
	}
	bq = ad
	af = ae
O:
	br = af << 2
	ag = a0 + br
	if bq == -1 {
		goto V
	}
	bs = af ^ -1
	bt = (z + bs) << 2
	if bt != 0 {
		goto W
	}
X:
	db = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	bu = *(*int32)(unsafe.Add(a, uint32(db+V<<2)))
	if bu != 0 {
		goto Y
	}
Z:
	dz = *(*int32)(unsafe.Add(a, uint32(s)+20))
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = dz - 1
aa:
	bV = U + 1
	dA = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if uint32(bV) < uint32(dA) {
		U = bV
		goto o
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = dB + l3*56
	dC = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = dC & 2147483647
	dD = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	bW = *(*int32)(unsafe.Add(a, uint32(dD+l3<<2)))
	if bW != 0 {
		goto ab
	}
ac:
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if uint32(o) < uint32(o+bY) {
		goto ad
	}
ae:
	Fn9432(m, l1, l3)
	a = m.M
	if g == 0 {
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(g)))
	dS = *(*int32)(unsafe.Add(a, uint32(b9)))
	dT = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	if dS != dT {
		goto b
	}
	dU = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	dV = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ca = 36
	dW = *(*int32)(unsafe.Add(a, uint32(g)+12))
	d = *(*int32)(unsafe.Add(a, uint32(dU+dV*ca+dW*ca-20)))
	if d < 0 {
		goto b
	}
	dX = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	Q = dX + d<<5
	cb = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	if cb == 0 {
		goto g
	}
	e = cb
af:
	dY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if dY < 0 {
		goto ag
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(e)+56))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	u = 1
	T = d6
h:
	ce = *(*int32)(unsafe.Add(a, uint32(e)+64))
	cf = 0
	if u != 1 {
		goto ah
	}
	ci = cf
ai:
	cj = ci << 2
	eb = *(*int32)(unsafe.Add(a, uint32(ce+cj)))
	if eb != d {
		goto i
	}
	ec = *(*int32)(unsafe.Add(a, uint32(e)+56))
	*(*int32)(unsafe.Add(a, uint32(ec+cj))) = 0
i:
	if T != 0 {
		e = T
		goto af
	}
g:
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if ck <= cl {
		goto aj
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = -1
b:
	return
k:
	if aD != 78 {
		g = 0
		goto c
	}
	goto l
m:
	aE = w
	goto n
p:
	cE = *(*int32)(unsafe.Add(a, uint32(p)))
	x = cE
	aG = 0
	aH = aF
al:
	cF = *(*int32)(unsafe.Add(a, uint32(x)))
	if l3 == cF {
		goto am
	}
	X = aH
an:
	aI = aG + 1
	if uint32(aI) < uint32(X) {
		x = x + 4
		aG = aI
		aH = X
		goto al
	}
	goto q
am:
	*(*int32)(unsafe.Add(a, uint32(x))) = V
	cG = *(*int32)(unsafe.Add(a, uint32(p)+16))
	X = cG
	goto an
v:
	y = f - 28
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	cW = *(*int32)(unsafe.Add(a, uint32(f-20)))
	Y = *(*int32)(unsafe.Add(a, uint32(cV+cW<<4)))
	aS = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	if aS != 0 {
		goto ao
	}
	Z = i
ap:
	c5 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aW = f - 12
	c6 = *(*int32)(unsafe.Add(a, uint32(aW)))
	c7 = base.I32_div_s(y+c6-Z, int32(28))
	if c5 != c7 {
		goto a
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(aW))) = Z + c8*28 - y
	goto a
t:
	cR = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aP = f - 12
	cS = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = 28
	cT = base.I32_div_s(aM+cS-aQ, aQ)
	if cR != cT {
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aR = 28
	*(*int32)(unsafe.Add(a, uint32(aP))) = (cU-aL)*aR + aR
	goto a
u:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(f-12))))
	if cN&1 != 0 {
		goto a
	}
	aO = f - 20
	cO = *(*int32)(unsafe.Add(a, uint32(aO)))
	cP = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if cO != i+cP*28 {
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(aO))) = i + cQ*28
	goto a
s:
	aN = f - 20
	cK = *(*int32)(unsafe.Add(a, uint32(aN)))
	cL = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if cK != i+cL*28 {
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(aN))) = i + cM*28
	goto a
r:
	cJ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(f-24))) = i + cJ*28
	goto a
ao:
	cX = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	r = cY
	aT = aS
aq:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(r+8))))
	if cZ == 0 {
		goto j
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(r)))
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	c2 = base.I32_div_s(y+c1-aU, int32(28))
	if c0 != c2 {
		goto j
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(r))) = aU + c3*28 - y
j:
	aV = aT - 1
	if aV != 0 {
		r = r + (cX<<1&8 ^ 24)
		aT = aV
		goto aq
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	Z = c4
	goto ap
w:
	a1 = -1
	ab = 0
	bi = a1
	bj = a1
	goto P
y:
	a9 = j
	goto z
A:
	bb = a7
	goto B
C:
	bd = a6
	goto D
E:
	A = a5
	goto F
G:
	bf = j
	goto H
I:
	bg = a7
	goto J
K:
	bh = a6
	goto L
M:
	B = a5
	goto N
R:
	ad = C
	goto S
T:
	ae = C
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(ag))) = h
	goto aa
W:
	base.MemoryCopy(m, ag, ag+4, bt)
	goto X
Y:
	b = bu
ar:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 0 <= ah {
		goto as
	}
	dx = *(*int32)(unsafe.Add(a, uint32(s)+20))
	bS = (dx + bs) << 2
	if bS == 0 {
		goto d
	}
	dy = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bT = dy + br
	base.MemoryCopy(m, bT, bT+4, bS)
d:
	bU = *(*int32)(unsafe.Add(a, uint32(b)))
	if bU != 0 {
		b = bU
		goto ar
	}
	goto Z
as:
	if base.B2i32(l3 != ah)&base.B2i32(ah != h) != 0 {
		goto d
	}
	dc = *(*int32)(unsafe.Add(a, uint32(b)+44))
	dd = *(*int32)(unsafe.Add(a, uint32(b)+64))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	D = 0
	Fn9429(m, l1, dc, de, D)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	df = *(*int32)(unsafe.Add(a, uint32(b)+44))
	dg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bw = base.B2i32(D <= dg)
	if bw == D {
		goto at
	}
	bz = 1
au:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ai = D
av:
	E = *(*int32)(unsafe.Add(a, uint32(bA+ai<<2)))
	if bw == 0 {
		goto aw
	}
	dk = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	G = dl
e:
	bE = bv + E<<5
	bF = bE + 20
	H = *(*int32)(unsafe.Add(a, uint32(bE)+20))
	bG = base.B2i32(H == 0)
	if H == 0 {
		K = bF
		L = bG
		goto f
	}
	if b == H {
		K = bF
		L = bG
		goto f
	}
	t = H
ax:
	dp = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if dp < 0 {
		goto ay
	}
	dt = *(*int32)(unsafe.Add(a, uint32(t)+56))
	I = dt
az:
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	bM = base.B2i32(J == 0)
	if J == 0 {
		K = I
		L = bM
		goto f
	}
	if b != J {
		t = J
		goto ax
	}
	K = I
	L = bM
f:
	if L == 0 {
		goto aA
	}
aB:
	bN = ai + 1
	if bN != bz {
		ai = bN
		goto av
	}
	du = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bO = du
aC:
	dv = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	bP = dv + bO<<2
	ak = *(*int32)(unsafe.Add(a, uint32(bP)))
	if b != ak {
		goto aD
	}
	bQ = ak
	bR = bP
aE:
	dw = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = dw
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = -1
	*(*int32)(unsafe.Add(a, uint32(bv+df<<5)+16)) = 0
	goto d
at:
	dh = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+48))
	by = *(*int32)(unsafe.Add(a, uint32(dh+bx*56)+20))
	if by == 0 {
		bO = bx
		goto aC
	}
	bz = by
	goto au
aF:
	F = 0
	bC = bB
aG:
	dm = *(*int32)(unsafe.Add(a, uint32(F+bA)))
	if dm == E {
		goto aH
	}
	bD = bC - 1
	if bD != 0 {
		F = F + 4
		bC = bD
		goto aG
	}
	G = 0
	goto e
aw:
	di = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bB = *(*int32)(unsafe.Add(a, uint32(di+dj*56)+20))
	if bB != 0 {
		goto aF
	}
	G = 0
	goto e
aH:
	dn = *(*int32)(unsafe.Add(a, uint32(b)+56))
	do = *(*int32)(unsafe.Add(a, uint32(dn+F)))
	G = do
	goto e
ay:
	bH = 0
	bI = *(*int32)(unsafe.Add(a, uint32(t)+64))
	dq = *(*int32)(unsafe.Add(a, uint32(bI)))
	if E != dq {
		goto aI
	}
	bL = bH
aJ:
	ds = *(*int32)(unsafe.Add(a, uint32(t)+56))
	I = ds + bL<<2
	goto az
aI:
	aj = bI + 4
	bJ = bH
aK:
	bK = bJ + 1
	dr = *(*int32)(unsafe.Add(a, uint32(aj)))
	if E != dr {
		aj = aj + 4
		bJ = bK
		goto aK
	}
	bL = bK
	goto aJ
aA:
	*(*int32)(unsafe.Add(a, uint32(K))) = G
	goto aB
aD:
	al = ak
aL:
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if am != b {
		al = am
		goto aL
	}
	bQ = am
	bR = al
	goto aE
ab:
	N = bW
aM:
	dE = *(*int32)(unsafe.Add(a, uint32(N)+44))
	Fn9426(m, l1, dE)
	a = m.M
	Fn9427(m, l1, N)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(N)))
	if bX != 0 {
		N = bX
		goto aM
	}
	goto ac
ad:
	bZ = o
	b0 = bY
	O = o * 28
	P = o * 36
	b1 = o
aN:
	dF = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(dF+O+24))))
	if dG != 0 {
		goto aO
	}
	ar = bZ
	as = b0
aP:
	b8 = b1 + 1
	if uint32(b8) < uint32(ar+as) {
		bZ = ar
		b0 = as
		O = O + 28
		P = P + 36
		b1 = b8
		goto aN
	}
	goto ae
aO:
	dH = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	an = dH + P
	ao = an + 12
	b2 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 0 <= b2 {
		goto aQ
	}
aR:
	ap = an + 16
	b4 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 0 <= b4 {
		goto aS
	}
aT:
	aq = an + 20
	b6 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 0 <= b6 {
		goto aU
	}
aV:
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	dP = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	Fn9425(m, l1, dO+O, dP+P)
	a = m.M
	dQ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dR = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ar = dR
	as = dQ
	goto aP
aQ:
	Fn9426(m, l1, b2)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(ao)))
	b3 = -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = b3
	dJ = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(dJ+dI<<5)+8)) = b3
	goto aR
aS:
	Fn9426(m, l1, b4)
	a = m.M
	dK = *(*int32)(unsafe.Add(a, uint32(ap)))
	b5 = -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = b5
	dL = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(dL+dK<<5)+8)) = b5
	goto aT
aU:
	Fn9426(m, l1, b6)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(aq)))
	b7 = -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = b7
	dN = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(dN+dM<<5)+8)) = b7
	goto aV
ag:
	dZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d0 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	R = *(*int32)(unsafe.Add(a, uint32(dZ+d0*56)+20))
	if R == 0 {
		goto g
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(e)+64))
	S = 0
	cc = R
aW:
	d2 = *(*int32)(unsafe.Add(a, uint32(S+d1)))
	if d2 == d {
		goto aX
	}
	cd = cc - 1
	if cd != 0 {
		S = S + 4
		cc = cd
		goto aW
	}
	u = R
	T = 0
	goto h
aX:
	d3 = *(*int32)(unsafe.Add(a, uint32(e)+56))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3+S)))
	u = R
	T = d4
	goto h
ah:
	v = 0
	cg = cf
aY:
	ch = v + ce
	d7 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if d == d7 {
		goto aZ
	}
a0:
	d9 = *(*int32)(unsafe.Add(a, uint32(ch+4)))
	if d == d9 {
		goto a1
	}
a2:
	at = cg + 2
	if u&-2 != at {
		v = v + 8
		cg = at
		goto aY
	}
	if u&1 == 0 {
		goto i
	}
	ci = at
	goto ai
aZ:
	d8 = *(*int32)(unsafe.Add(a, uint32(e)+56))
	*(*int32)(unsafe.Add(a, uint32(d8+v))) = 0
	goto a0
a1:
	ea = *(*int32)(unsafe.Add(a, uint32(e)+56))
	*(*int32)(unsafe.Add(a, uint32(ea+v+4))) = 0
	goto a2
aj:
	ed = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	cm = cl
a3:
	c = ed + cm*36
	ee = *(*int32)(unsafe.Add(a, uint32(c)))
	if d != ee {
		goto a4
	}
	co = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = co
	eh = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = co
	au = eh
a5:
	ei = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d == ei {
		goto a6
	}
a7:
	ej = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d == ej {
		goto a8
	}
a9:
	if 0 <= au {
		cm = au
		goto a3
	}
	goto ak
a4:
	ef = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ef == d {
		goto ba
	}
	cn = 32
bb:
	eg = *(*int32)(unsafe.Add(a, uint32(c+cn)))
	au = eg
	goto a5
ba:
	cn = 28
	goto bb
a6:
	cp = -1
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cp
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cp
	goto a7
a8:
	cq = -1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cq
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cq
	goto a9
}
func Fn10117(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, ag, b, d, ah, I, w, x, y, f, k, ai, aj, l, ak, g int32
	var z, n, J, al, am, K, an, L, A, N, ao, ap, O, aq, h, ar int32
	var as, at, au, B, av, P, aw, ax, ay, az, aA, aB, aC, o, aD, aE int32
	var aF, Q, aG, aH, R, aI, S, aJ, aK, T, C, U, aL, D, aM, V int32
	var aN, aO, aP, aQ, aR, p, q, aS, aT, aU, W, aV, aW, X, E, j int32
	var F, G, r, aX, aY, Y, aZ, a0, a1, a2, a3, s, t, a4, a5, a6 int32
	var Z, a7, a8, aa, a9, ba, ab, bb, bc, bd, be, bf, u, bg, bh, bi int32
	var ac, bj, bk, bl, bm, bn, bo, bp, bq, v, br, bs, bt, ad, bu, H int32
	var bv, bw, ae, bx, by, i, bz, bA, bB, bC, af, c int32
	_, _, _, _, _ = ay, aO, a0, bc, bm
	e = 0
	ag = m.G0
	b = ag - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ah == 2 {
		goto k
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	if aW&4 != 0 {
		c = e
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if X == 0 {
		c = e
		goto a
	}
	E = e
	j = e
	F = 8
l:
	G = l0 + E
	r = G + 56
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aX != 0 {
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if uint32(j) < uint32(aY) {
		goto m
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aa = a8 + F
	a9 = Fn9660(m, b, aa-8)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	if a9 == -1 {
		goto n
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if bk == 11 {
		goto o
	}
h:
	H = G + 48
	bv = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(H))) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(r))) = bw
	ae = G + 52
	bx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(ae))) = bx
	by = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+3)))
	if by&2 == 0 {
		goto g
	}
	i = Fn9460(m)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(i))) = 111669149697
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 0
	bA = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = i
	bB = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = 778
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = bC
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bA
g:
	af = j + 1
	if X != af {
		E = E + 16
		j = af
		F = F + 20
		goto l
	}
i:
	c = 0
a:
	m.G0 = b + 16
	return c
c:
	c = -1
	goto a
k:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if I == 0 {
		goto i
	}
	w = e
	x = e
	y = e
p:
	f = l0 + w
	k = f + 56
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ai != 0 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+68))
	l = aj + x
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l+24))))
	if ak != 64 {
		goto q
	}
	g = *(*int32)(unsafe.Add(a, uint32(l+8)))
	z = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if z&255 == 11 {
		goto r
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f+48))) = D
	*(*int32)(unsafe.Add(a, uint32(k))) = z
	*(*int32)(unsafe.Add(a, uint32(f+52))) = aL
	if z&65280 == 0 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = aM + 1
d:
	V = y + 1
	if I != V {
		w = w + 16
		x = x + 28
		y = V
		goto p
	}
	goto i
q:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aO = 25636344
	aP = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aP
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	*(*int32)(unsafe.Add(a, _consts[116])) = l0
	aQ = *(*int32)(unsafe.Add(a, _consts[117]))
	Fn9536(m, aQ, y+1, 8914061, 0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[116])) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aN
	q = -1
	aS = *(*int32)(unsafe.Add(a, _consts[102]))
	if aS == 0 {
		c = q
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if aU == 1 {
		c = q
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(W)+24)))
	if aV == 149 {
		c = q
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[118])) = W
	*(*int32)(unsafe.Add(a, uint32(p))) = 25636712
	c = q
	goto a
r:
	n = *(*int32)(unsafe.Add(a, uint32(d)+36))
	J = n & 1
	if J != 0 {
		goto s
	}
	K = n
t:
	if K != 0 {
		goto u
	}
	Fn10109(m, d)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+36))
	A = L
	N = L & 1
v:
	if N != 0 {
		goto w
	}
	O = A
x:
	aq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	h = O + aq
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if ar != 0 {
		goto y
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	av = *(*int32)(unsafe.Add(a, uint32(g)+4))
	P = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if P&65280 != 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ay = 25636344
	az = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = az
	*(*int32)(unsafe.Add(a, _consts[116])) = l0
	aA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aB = Fn10028(m, b, aA)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[116])) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ax
	aD = *(*int32)(unsafe.Add(a, _consts[102]))
	if aD == 0 {
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if aF == 1 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+24)))
	if aG == 149 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[118])) = Q
	*(*int32)(unsafe.Add(a, uint32(o))) = 25636712
e:
	if aB == -1 {
		goto B
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(f+48))) = T
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(k))) = C
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(f+52))) = U
	if C&65280 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(h))) = T
	goto d
s:
	al = *(*int32)(unsafe.Add(a, _consts[119]))
	am = *(*int32)(unsafe.Add(a, uint32(al+n)))
	K = am
	goto t
u:
	A = n
	N = J
	goto v
b:
	return 0
w:
	ao = *(*int32)(unsafe.Add(a, _consts[119]))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+A)))
	O = ap
	goto x
y:
	as = *(*int32)(unsafe.Add(a, uint32(h)+4))
	at = *(*int32)(unsafe.Add(a, uint32(h)+8))
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(f+48))) = au
	*(*int32)(unsafe.Add(a, uint32(k))) = at
	*(*int32)(unsafe.Add(a, uint32(f+52))) = as
	goto d
z:
	aw = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = aw + 1
	goto A
B:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if aH == 0 {
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	aI = *(*int32)(unsafe.Add(a, uint32(R)))
	S = aI - 1
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	if S != 0 {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11795(m, aJ)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
j:
	c = -1
	goto a
m:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = Y
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	a0 = 25636344
	a1 = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = a1
	*(*int32)(unsafe.Add(a, _consts[116])) = l0
	a2 = *(*int32)(unsafe.Add(a, _consts[117]))
	Fn9536(m, a2, j+1, 8914061, Y)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[116])) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aZ
	t = -1
	a4 = *(*int32)(unsafe.Add(a, _consts[102]))
	if a4 == 0 {
		c = t
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if a6 == 1 {
		c = t
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(s)))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+24)))
	if a7 == 149 {
		c = t
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[118])) = Z
	*(*int32)(unsafe.Add(a, uint32(s))) = 25636712
	c = t
	goto a
n:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = ab
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bc = 25636344
	bd = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bd
	*(*int32)(unsafe.Add(a, _consts[116])) = l0
	be = *(*int32)(unsafe.Add(a, _consts[117]))
	Fn9536(m, be, j+1, 8640641, ab)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[116])) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bb
	bg = *(*int32)(unsafe.Add(a, _consts[102]))
	if bg == 0 {
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	if bi == 1 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(u)))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+24)))
	if bj == 149 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[118])) = ac
	*(*int32)(unsafe.Add(a, uint32(u))) = 25636712
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bm = 25636344
	bn = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bn
	*(*int32)(unsafe.Add(a, _consts[116])) = l0
	bo = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bp = Fn10028(m, b, bo)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[116])) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bl
	br = *(*int32)(unsafe.Add(a, _consts[102]))
	if br == 0 {
		goto f
	}
	bs = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	if bt == 1 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(v)))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+24)))
	if bu == 149 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[118])) = ad
	*(*int32)(unsafe.Add(a, uint32(v))) = 25636712
f:
	if bp == -1 {
		goto c
	}
	goto h
	goto h
}
func Fn10545(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, ad, ae, g, y, z, af, ag, e, ah, b, ai, aj, ak, al, l int32
	var am, A, an, B, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az int32
	var n, aA, aB, aC, aD, o, p, aE, aF, q, C, aG, aH, aI, aJ, aK int32
	var aL, D, aM, aN, aO, E, aP, F, aQ, aR, aS, G, r, aT, s, aU int32
	var aV, c, H, aW, aX, aY, aZ, I, a0, a1, a2, J, a3, K, a4, L int32
	var a5, h, a6, a7, N, t, a8, i, a9, ba, O, bb, P, bc, Q, bd int32
	var be, R, bf, bg, u, bh, S, bi, T, bj, bk, bl, bm, bn, bo, bp int32
	var bq, d, U, br, V, W, bs, bt, bu, X, bv, bw, bx, by, bz, bA int32
	var bB, bC, Y, bD, bE, bF, v, bG, Z, bH, aa, bI, bJ, bK, bL, bM int32
	var j, bN, w, bO, ab, bP, ac, bQ, bR, bS, k, bT, f, bU int32
	var bV int64
	_, _, _ = bq, bs, bw
	x = 0
	ad = m.G0
	m.G0 = ad - 32
	ae = m.G0
	if ae < x {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if y&6 != 0 {
		goto o
	}
	switch y - 1 {
	case 0:
		goto p
	default:
		e = x
	case 7:
		goto q
	}
c:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b = Fn10544(m, e, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, _consts[102]))
	if aj != 0 {
		goto r
	}
	switch b + 1 {
	case 0:
		goto s
	case 1:
		goto t
	default:
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if az != 1 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(n)+24)))
	if aA != 62 {
		goto d
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(n)+25)))
	if aB != 1 {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, _consts[120]))
	if aC != 7408 {
		goto d
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aD == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	aE = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = l0 + aF
	C = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(q))) = p
	if C&65280 == 0 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = aG + 1
l:
	Fn11617(m, b)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Fn11612(m, b)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Fn9483(m, b)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
b:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if j&6 == 0 {
		k = j
		goto g
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = l0 + bN
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(w)+9)))
	if bO == 0 {
		k = j
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(w)))
	bP = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = bP - 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	if ac != 0 {
		k = j
		goto g
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(w)))
	Fn11795(m, bQ)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	k = bS
g:
	if k&1 != 0 {
		goto u
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = bT + 28
e:
	bU = m.G0
	m.G0 = bU + 32
	return f
n:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	e = l0 + g
	goto c
q:
	z = l0 + g
	af = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if af != 0 {
		e = z
		goto c
	}
	Fn10097(m, g, l0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	e = 25636024
	goto c
p:
	e = g
	goto c
a:
	return 0
r:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if ak&6 == 0 {
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + al
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if am == 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	an = *(*int32)(unsafe.Add(a, uint32(A)))
	B = an - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	if B != 0 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn11795(m, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
h:
	if uint32(b-1) <= 4294967293 {
		goto v
	}
w:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if as&6 != 0 {
		goto x
	}
y:
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = au
	goto e
v:
	Fn11612(m, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Fn9483(m, b)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto w
x:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+at)+8)) = 0
	goto y
t:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ax == 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ay)+8)) = 2
	goto b
s:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if av == 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aw)+8)) = 3
	goto b
d:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aK != 0 {
		goto z
	}
	D = 0
A:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	E = aO + 3
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	F = aP & 776
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aR != 1 {
		goto B
	}
	G = E
C:
	r = G << 4
	aT = *(*int32)(unsafe.Add(a, _consts[121]))
	s = *(*int32)(unsafe.Add(a, _consts[122]))
	if uint32(aT-s) < uint32(r) {
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[122])) = s + r
	c = s
	H = F | 1114112
E:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aQ
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if aW&16 != 0 {
		goto F
	}
	aY = Fn10050(m)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	I = aY
G:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(c))) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a1 != 0 {
		goto H
	}
I:
	J = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if J == 0 {
		goto J
	}
	h = J
K:
	if h&1 != 0 {
		goto L
	}
	N = h
M:
	*(*int32)(unsafe.Add(a, _consts[116])) = c
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = N
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(t)+6)))
	if a8&260 != 0 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(t)+36))
	if i == 0 {
		goto i
	}
	if i&1 != 0 {
		goto N
	}
	O = i
O:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if bb == 1 {
		goto P
	}
	P = 25641160
Q:
	bc = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = O + bc<<2
	bd = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bd == 3 {
		goto i
	}
	Fn11602(m, c, Q)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
i:
	R = *(*int32)(unsafe.Add(a, _consts[120]))
	if R == 7408 {
		goto R
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bn | 131072
	m.T0[R].(func(*base.Module, int32))(m, c)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if bp&4 != 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, _consts[122])) = c
f:
	Fn11617(m, b)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	Fn11612(m, b)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	Fn9483(m, b)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, _consts[102]))
	if bC == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+24)))
	if bD != 149 {
		goto T
	}
U:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if bE&6 == 0 {
		goto j
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = l0 + bF
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(v)+9)))
	if bG == 0 {
		goto j
	}
	Z = *(*int32)(unsafe.Add(a, uint32(v)))
	bH = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = bH - 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	if aa != 0 {
		goto j
	}
	bI = *(*int32)(unsafe.Add(a, uint32(v)))
	Fn11795(m, bI)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
j:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bK&6 != 0 {
		goto V
	}
W:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = bM
	goto e
z:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = l0 + aL
	goto A
B:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+60))
	G = aS + E
	goto C
D:
	aU = Fn10053(m, r)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	c = aU
	H = F | 1376256
	goto E
F:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	I = aX
	goto G
H:
	Fn10051(m, c)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto I
J:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	K = Fn9485(m, a3)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K
	L = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if L != 0 {
		goto X
	}
Y:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	h = a5
	goto K
X:
	base.MemoryFill(m, K, int32(0), L)
	goto Y
L:
	a6 = *(*int32)(unsafe.Add(a, _consts[119]))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+h)))
	N = a7
	goto M
N:
	a9 = *(*int32)(unsafe.Add(a, _consts[119]))
	ba = *(*int32)(unsafe.Add(a, uint32(a9+i)))
	O = ba
	goto O
P:
	P = 25641164
	goto Q
R:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if bf&6 == 0 {
		goto k
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = l0 + bg
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if bh == 0 {
		goto k
	}
	S = *(*int32)(unsafe.Add(a, uint32(u)))
	bi = *(*int32)(unsafe.Add(a, uint32(S)))
	T = bi - 1
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	if T != 0 {
		goto k
	}
	bj = *(*int32)(unsafe.Add(a, uint32(u)))
	Fn11795(m, bj)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
k:
	bl = *(*int32)(unsafe.Add(a, _consts[116]))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	f = bm | 1
	goto e
S:
	bq = 25636336
	d = *(*int32)(unsafe.Add(a, _consts[123]))
	U = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, _consts[123])) = U
	bV = *(*int64)(unsafe.Add(a, uint32(U)))
	*(*int64)(unsafe.Add(a, _consts[122])) = bV
	br = *(*int32)(unsafe.Add(a, uint32(d)+4))
	V = br - d
	if V == 16384 {
		goto Z
	}
	X = *(*int32)(unsafe.Add(a, _consts[124]))
	if 31 < uint32(X) {
		goto m
	}
	bv = *(*int32)(unsafe.Add(a, _consts[125]))
	if V != bv {
		goto m
	}
	bw = 25637460
	bx = *(*int32)(unsafe.Add(a, _consts[126]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bx
	*(*int32)(unsafe.Add(a, _consts[124])) = X + 1
	*(*int32)(unsafe.Add(a, _consts[126])) = d
	goto f
Z:
	W = *(*int32)(unsafe.Add(a, _consts[127]))
	if uint32(W) <= 31 {
		goto aa
	}
	Fn9438(m, d)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto f
aa:
	bs = 25637468
	bt = *(*int32)(unsafe.Add(a, _consts[128]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bt
	*(*int32)(unsafe.Add(a, _consts[127])) = W + 1
	*(*int32)(unsafe.Add(a, _consts[128])) = d
	goto f
m:
	Fn9438(m, d)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto f
T:
	*(*int32)(unsafe.Add(a, _consts[118])) = Y
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25636712
	goto U
V:
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bL)+8)) = 0
	goto W
u:
	f = l1 + 28
	goto e
}
func Fn10579(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, c, a9, b, H, ah, ai, aj, ak, h, r, al, ba, i, I, w int32
	var bb, J, K, s, am, L, an, N, ao, O, ap, aq, ar, P, bc, as int32
	var Q, at, au, x, bd, n, be, bf, bg, bh, bi, y, R, d, g, av int32
	var bj, S, bk, bl, aw, bm, bn, bo, bp, bq, br, bs, bt, bu, T, bv int32
	var ax, bw, bx, U, by, bz, bA, bB, ay, bC, bD, bE, bF, bG, bH, bI int32
	var t, j, az, aA, aB, bJ, aC, bK, aD, bL, o, bM, bN, bO, z, bP int32
	var aE, aF, bQ, bR, p, bS, aG, aH, aI, bT, V, aJ, bU, A, bV, bW int32
	var v, aK, bX, bY, W, X, bZ, aL, b0, b1, aM, b2, b3, B, b4, b5 int32
	var aN, aO, b6, aP, aQ, b7, b8, b9, aR, e, ca, cb, f, aS, cc, cd int32
	var Y, Z, ce, aT, aa, aU, C, D, cf, aV, cg, ch, aW, ab, aX, ac int32
	var E, ci, u, cj, ck, cl, aY, cm, aZ, cn, a0, a1, F, co, cp, a2 int32
	var ad, cq, ae, cr, k, a3, a4, a5, cs, af, a6, ct, G, cu int32
	var q, a7, ag, a8 float64
	var cv, cw, cx int64
	_ = cc
	l = m.G0
	c = l + -64
	m.G0 = c
	a9 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	b = l4 + a9
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if H != 7 {
		goto w
	}
	ak = l0
x:
	h = *(*int32)(unsafe.Add(a, uint32(ak)))
	r = l1
y:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if al != 4 {
		goto z
	}
	ba = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ba
k:
	u = *(*int32)(unsafe.Add(a, uint32(c)+60))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if cj&4 != 0 {
		goto A
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cn = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+(cn|u)<<2)))
	if a0 != -1 {
		goto B
	}
C:
	ad = 0
D:
	if ad != 0 {
		k = ad
		goto h
	}
	cq = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ae = cq
l:
	Fn10080(m, ae)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	k = 25636024
h:
	a3 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if a3&65280 == 0 {
		G = k
		goto m
	}
	if a3&255 == 10 {
		goto E
	}
	af = k
F:
	a6 = *(*int32)(unsafe.Add(a, uint32(af)))
	ct = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = ct + 1
	G = af
m:
	cx = *(*int64)(unsafe.Add(a, uint32(G)))
	cu = *(*int32)(unsafe.Add(a, uint32(G)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cu
	*(*int64)(unsafe.Add(a, uint32(b))) = cx
c:
	m.G0 = c - -64
	return
n:
	k = 25636024
	goto h
e:
	aS = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aS == 0 {
		goto G
	}
	Y = aS
H:
	Z = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(Z+(ce|Y)<<2)))
	if aT == -1 {
		goto I
	}
	aa = aT + Z
	aU = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	if aU == f {
		ac = aa
		goto o
	}
	C = aa
	D = aU
J:
	cf = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if cf != Y {
		goto i
	}
	if D == 0 {
		goto i
	}
	aV = *(*int32)(unsafe.Add(a, uint32(D)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aV != cg {
		goto i
	}
	ch = Fn27942(m, D+16, f+16, aV)
	a = m.M
	if ch == 0 {
		ac = C
		goto o
	}
i:
	aW = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if aW == -1 {
		goto K
	}
	ab = aW + Z
	aX = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	if aX != f {
		C = ab
		D = aX
		goto J
	}
	ac = ab
o:
	E = ac
p:
	if E != 0 {
		k = E
		goto h
	}
	Fn10082(m, f)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto n
q:
	if R != 6 {
		goto L
	}
	d = *(*int32)(unsafe.Add(a, uint32(y)))
	g = l1
M:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if av == 4 {
		goto N
	}
	switch av {
	case 0:
		goto O
	case 1, 2, 3, 5:
		goto P
	default:
	case 6:
		goto Q
	case 10:
		goto R
	}
	Fn10092(m, g, 0)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto c
w:
	if H != 10 {
		y = l0
		R = H
		goto q
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = ah + 8
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+16)))
	if aj != 7 {
		y = ai
		R = aj
		goto q
	}
	ak = ai
	goto x
S:
	bf = Fn10089(m, h, r, l+-16, l4)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	switch bf - 4 {
	case 0:
		goto T
	default:
		goto n
	case 2:
		goto U
	}
V:
	goto S
W:
	be = *(*int32)(unsafe.Add(a, uint32(r)))
	r = be + 8
	goto y
X:
	i = *(*int32)(unsafe.Add(a, uint32(r)))
	I = int32(*(*int8)(unsafe.Add(a, uint32(i)+16)))
	if 57 < I {
		f = i
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if I <= 47 {
		goto Y
	}
Z:
	J = i + 16
	K = l + -4
	s = 0
	am = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	L = base.B2i32(am == 45)
	an = J + L
	N = int32(*(*int8)(unsafe.Add(a, uint32(an))))
	if base.B2i32(N == 48)&base.B2i32(2 <= uint32(w)) != 0 {
		n = s
		goto d
	}
	ao = w - L
	if 10 < ao {
		n = s
		goto d
	}
	if base.B2i32(ao == 10)&base.B2i32(51 <= N) != 0 {
		n = s
		goto d
	}
	O = N - 48
	*(*int32)(unsafe.Add(a, uint32(K))) = O
	if am == 45 {
		goto aa
	}
	ap = 1
ab:
	if w != ap {
		goto ac
	}
	x = O
ad:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if bd == 45 {
		goto ae
	}
	if x < 0 {
		n = s
		goto d
	}
af:
	n = 1
d:
	if n != 0 {
		goto k
	}
	f = i
	goto e
z:
	switch al - 6 {
	case 0:
		goto X
	default:
		goto V
	case 4:
		goto W
	}
Y:
	if I != 45 {
		f = i
		goto e
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if uint32((bb-58)&255) < 246 {
		f = i
		goto e
	}
	goto Z
aa:
	ap = 2
	goto ab
ac:
	aq = L ^ -1 + w
	ar = O
	P = an + 1
ag:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	as = (bc - 48) & 255
	if 9 < uint32(as) {
		n = s
		goto d
	}
	Q = ar*10 + as
	*(*int32)(unsafe.Add(a, uint32(K))) = Q
	at = 1
	au = aq - at
	if au != 0 {
		aq = au
		ar = Q
		P = P + at
		goto ag
	}
	x = Q
	goto ad
ae:
	if x-1 < 0 {
		n = s
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = 0 - x
	goto af
T:
	bi = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bi
	goto k
U:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+48))
	f = bh
	goto e
a:
	return
r:
	Fn10092(m, g, 0)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto c
s:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if b4 == 0 {
		goto ah
	}
ai:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if aN == 10 {
		goto aj
	}
	aP = B
	aQ = aN
ak:
	switch aQ&255 - 2 {
	case 0:
		goto al
	case 1:
		goto am
	case 2:
		goto an
	case 3:
		goto ao
	case 4:
		goto ap
	case 5:
		goto aq
	case 6:
		goto ar
	case 7:
		goto as
	case 8, 9, 13, 15:
		goto at
	case 10:
		goto au
	case 11:
		goto av
	case 12:
		goto aw
	case 14:
		goto ax
	case 16:
		goto ay
	case 17:
		goto az
	default:
		aR = 8710061
	}
aA:
	e = aR
b:
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	Fn11863(m, 2, 8566139, c)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto c
aB:
	Fn10091(m, l4)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	B = 25636024
	goto s
aC:
	o = *(*int32)(unsafe.Add(a, uint32(y)))
	bM = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = bM + 1
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if bN == 0 {
		goto aD
	}
	z = l1
aE:
	if l2 == 1 {
		goto aF
	}
	aF = z
aG:
	bQ = *(*int32)(unsafe.Add(a, uint32(o)+20))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+28))
	p = m.T0[bR].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, aF, 0, b)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if p != 0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
f:
	b1 = *(*int32)(unsafe.Add(a, uint32(o)))
	aM = b1 - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = aM
	if aM != 0 {
		goto c
	}
	Fn11591(m, o)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto c
L:
	switch R {
	case 0:
		goto aB
	default:
		B = y
		goto s
	case 8:
		goto aC
	}
t:
	az = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aA = 0
	if j < aA {
		goto aI
	}
	aB = j + 1
aJ:
	if uint32(az) < uint32(aB) {
		goto aK
	}
	if j < 0 {
		goto aL
	}
	aC = j
aM:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(d+aC+16))))
	aD = bK<<2 + 25641248
aN:
	bL = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(b))) = bL
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = t
	j = t
	goto t
N:
	bI = *(*int32)(unsafe.Add(a, uint32(g)))
	t = bI
	goto g
aO:
	bG = Fn11633(m, g, 0)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	t = bG
	goto g
R:
	bE = *(*int32)(unsafe.Add(a, uint32(g)))
	g = bE + 8
	goto M
j:
	if U&64 == 0 {
		goto aP
	}
aQ:
	Fn11863(m, 2, 8915913, 0)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bA&64 != 0 {
		goto u
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	ay = bB - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		goto u
	}
	Fn9438(m, d)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto c
P:
	bx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	U = bx
	goto j
O:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bs&64 == 0 {
		goto aR
	}
aS:
	Fn10093(m, l4)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if T&64 != 0 {
		U = T
		goto j
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	ax = bv - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		U = T
		goto j
	}
	Fn9438(m, d)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto c
Q:
	bj = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(bj)
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	bk = int32(*(*int8)(unsafe.Add(a, uint32(S)+16)))
	if 57 < bk {
		goto r
	}
	bl = *(*int32)(unsafe.Add(a, uint32(S)+12))
	aw = 0
	bm = Fn11629(m, S+16, bl, l+-16, aw, 1, aw, l+-4)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm != 4 {
		goto r
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	if bo == 1 {
		goto aT
	}
aU:
	br = *(*int32)(unsafe.Add(a, uint32(c)+48))
	j = br
	goto t
aT:
	bp = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bp
	Fn11863(m, 2, 9283110, l+-32)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto aU
aR:
	bt = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bt + 1
	goto aS
aP:
	by = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = by + 1
	goto aQ
u:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if bD != 5 {
		goto aO
	}
	q = *(*float64)(unsafe.Add(a, uint32(g)))
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(q)<<1) {
		t = 0
		goto g
	}
	if base.F64_lt(q, float64(-2.147483648e+09))|base.F64_gt(q, float64(2.147483647e+09)) == 0 {
		t = base.I32_trunc_sat_f64_s(q)
		goto g
	}
	a7 = float64(4.294967296e+09)
	ag = base.F64_copysign(base.F64_sub(q, base.F64_mul(base.F64_trunc(base.F64_mul(q, float64(2.3283064365386963e-10))), a7)), q)
	if base.F64_lt(ag, float64(0)) != 0 {
		goto aV
	}
	a8 = ag
aW:
	t = base.I32_trunc_sat_f64_u(a8)
	goto g
aV:
	a8 = base.F64_add(base.F64_ceil(ag), a7)
	goto aW
aI:
	aB = aA - j
	goto aJ
aK:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	Fn11863(m, 2, 8954030, l+-48)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	aD = 25641172
	goto aN
aL:
	aC = j + az
	goto aM
aD:
	Fn10093(m, l4)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	z = 25636024
	goto aE
aF:
	bP = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if bP == 1 {
		goto aX
	}
	aE = 0
aY:
	aF = z + aE
	goto aG
aX:
	aE = 16
	goto aY
aH:
	if p != b {
		goto aZ
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if bW != 10 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	if aK == 1 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aK - 1
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(W)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(W)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	if aL&65280 == 0 {
		goto f
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = b0 + 1
	goto f
aZ:
	aG = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if aG&65280 == 0 {
		A = p
		goto v
	}
	if aG&255 == 10 {
		goto a1
	}
	V = p
a2:
	aJ = *(*int32)(unsafe.Add(a, uint32(V)))
	bU = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bU + 1
	A = V
v:
	cv = *(*int64)(unsafe.Add(a, uint32(A)))
	bV = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bV
	*(*int64)(unsafe.Add(a, uint32(b))) = cv
	goto f
a1:
	aH = *(*int32)(unsafe.Add(a, uint32(p)))
	aI = aH + 8
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+17)))
	if bT == 0 {
		A = aI
		goto v
	}
	V = aI
	goto a2
a0:
	cw = *(*int64)(unsafe.Add(a, uint32(v)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bX
	*(*int64)(unsafe.Add(a, uint32(b))) = cw
	Fn9481(m, v)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto f
ah:
	Fn10093(m, l4)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto ai
ay:
	aR = 8704188
	goto aA
am:
	e = 8779819
	goto b
al:
	e = 8799752
	goto b
at:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	e = 8493834
	goto b
ax:
	e = 8894789
	goto b
aw:
	e = 8890053
	goto b
aq:
	e = 8414624
	goto b
av:
	e = 8837936
	goto b
au:
	e = 8838188
	goto b
as:
	e = 8868385
	goto b
ap:
	e = 8757634
	goto b
ao:
	e = 8493975
	goto b
an:
	e = 8459706
	goto b
ar:
	b7 = *(*int32)(unsafe.Add(a, uint32(aP)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	e = b9 + 16
	goto b
aj:
	aO = *(*int32)(unsafe.Add(a, uint32(B)))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+16)))
	aP = aO + 8
	aQ = b6
	goto ak
G:
	cc = Fn11765(m, f)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Y = cd
	goto H
I:
	E = 0
	goto p
K:
	E = 0
	goto p
A:
	ck = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(ck) <= uint32(u) {
		ae = u
		goto l
	}
	cl = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aY = cl + u<<4
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+8)))
	if cm == 0 {
		ae = u
		goto l
	}
	k = aY
	goto h
B:
	a1 = a0
a3:
	F = a1 + aZ
	co = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if co != u {
		goto a4
	}
	cp = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if cp == 0 {
		ad = F
		goto D
	}
a4:
	a2 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if a2 != -1 {
		a1 = a2
		goto a3
	}
	goto C
E:
	a4 = *(*int32)(unsafe.Add(a, uint32(k)))
	a5 = a4 + 8
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+17)))
	if cs == 0 {
		G = a5
		goto m
	}
	af = a5
	goto F
}
func Fn10984(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aR, e, aS, d, h, O, r, aT, aU, s, aV, aW, aX, g, P, aY int32
	var aZ, Q, a0, a1, t, a2, R, a3, S, a4, a5, a6, c, a7, T, U int32
	var u, v, V, a8, W, a9, X, w, Y, x, ba, Z, i, bb, bc, aa int32
	var bd, be, y, bf, ab, bg, ac, bh, bi, bj, ad, bk, ae, af, bl, bm int32
	var j, ag, bn, bo, z, A, bp, ah, B, ai, k, l, bq, aj, br, bs int32
	var ak, C, al, D, n, b, bt, am, an, ao, bu, bv, bw, ap, aq, ar int32
	var as, at, bx, by, bz, au, bA, bB, E, bC, av, bD, aw, bE, bF, bG int32
	var F, bH, bI, bJ, ax, bK, bL, G, bM, ay, bN, az, bO, bP, bQ, H int32
	var bR, bS, bT, bU, bV, bW, bX, bY, o, bZ, b0, b1, b2, b3, aA, b4 int32
	var b5, I, b6, aB, b7, aC, b8, b9, ca, cb, aD, cc, cd, J, ce, aE int32
	var cf, aF, cg, ch, ci, cj, ck, cl, cm, cn, aG, co, cp, K, cq, aH int32
	var cr, aI, cs, ct, cu, cv, cw, cx, aJ, cy, cz, L, cA, aK, cB, aL int32
	var cC, cD, cE, p, cF, cG, q, aM, aN, aO, cH, cI, cJ, cK, N, cL int32
	var aP, cM, aQ, cN, cO, f int32
	_ = bn
	aR = m.G0
	e = aR - 48
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l0+aS)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if O&6 != 0 {
		goto x
	}
	s = l0 + h
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	switch aV {
	case 0:
		goto y
	default:
		g = s
	case 10:
		goto z
	}
c:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if P != 6 {
		goto A
	}
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if a7 != 5 {
		goto o
	}
	T = c + 16
	U = 8513853
	if T == U {
		goto B
	}
	u = T
	v = U
	V = 5
C:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+uint32(_consts[129]))))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+uint32(_consts[129]))))
	if W == X {
		goto D
	}
	x = W - X
p:
	if x != 0 {
		goto o
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = l0 + ba
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(Z))) = i
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if bb&64 != 0 {
		goto E
	}
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = bc + 1
	aa = 262
F:
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = aa
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if bd&6 == 0 {
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = l0 + be
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(y)+9)))
	if bf == 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(y)))
	bg = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = bg - 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	if ac != 0 {
		goto e
	}
	bh = *(*int32)(unsafe.Add(a, uint32(y)))
	Fn11795(m, bh)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
e:
	f = l1 + 28
b:
	m.G0 = e + 48
	return f
x:
	if O == 2 {
		goto G
	}
	r = l0 + h
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if aT != 10 {
		g = r
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(r)))
	g = aU + 8
	goto c
G:
	g = l0 + h
	goto c
z:
	aX = *(*int32)(unsafe.Add(a, uint32(s)))
	g = aX + 8
	goto c
y:
	Fn10097(m, h, l0)
	a = m.M
	aW = m.ExcPending
	if aW == 0 {
		g = 25636024
		goto c
	}
a:
	return 0
A:
	Fn10063(m, P)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(l0+aZ)+8)) = Q
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if a0&6 == Q {
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = l0 + a1
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if a2 == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(t)))
	a3 = *(*int32)(unsafe.Add(a, uint32(R)))
	S = a3 - 1
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	if S != 0 {
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(t)))
	Fn11795(m, a4)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
f:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = a6
	goto b
o:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if bj&1 == 0 {
		goto q
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+176))
	if ad == 0 {
		goto q
	}
	bk = *(*int32)(unsafe.Add(a, _consts[119]))
	ae = *(*int32)(unsafe.Add(a, uint32(bk+ad)))
	if ae != 0 {
		goto H
	}
I:
	bl = Fn9563(m, d)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	j = bl
r:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ag == 0 {
		goto J
	}
	z = ag
K:
	A = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(A+(bp|z)<<2)))
	if ah == -1 {
		goto L
	}
	B = ah + A
	ai = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if ai == c {
		D = B
		goto s
	}
	k = B
	l = ai
M:
	bq = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if bq != z {
		goto g
	}
	if l == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l)+12))
	br = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aj != br {
		goto g
	}
	bs = Fn27942(m, l+16, c+16, aj)
	a = m.M
	if bs == 0 {
		D = k
		goto s
	}
g:
	ak = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if ak == -1 {
		goto N
	}
	C = ak + A
	al = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if al != c {
		k = C
		l = al
		goto M
	}
	D = C
s:
	n = D
t:
	if n != 0 {
		goto O
	}
	cv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(e))) = cv
	Fn11869(m, 0, 9030561, e)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(l0+cx)+8)) = aJ
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if cy&6 == aJ {
		goto h
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = l0 + cz
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(L)+9)))
	if cA == 0 {
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(L)))
	cB = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = cB - 1
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL
	if aL != 0 {
		goto h
	}
	cC = *(*int32)(unsafe.Add(a, uint32(L)))
	Fn11795(m, cC)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
h:
	cE = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = cE
	goto b
B:
	x = 0
	goto p
P:
	x = 0
	goto p
D:
	w = 1
	Y = V - w
	if Y != 0 {
		u = u + w
		v = v + w
		V = Y
		goto C
	}
	goto P
E:
	aa = 6
	goto F
q:
	j = d + 132
	goto r
H:
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if af != 0 {
		j = af
		goto r
	}
	goto I
u:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	cF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = l0 + cG
	aM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = cF
	*(*int32)(unsafe.Add(a, uint32(q))) = p
	if aM&65280 == 0 {
		goto v
	}
	aN = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if aN&15 != 8 {
		goto Q
	}
	aO = 0
R:
	if aO == 0 {
		goto S
	}
	Fn11800(m, q)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
v:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if cJ&6 == 0 {
		goto i
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = l0 + cK
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(N)+9)))
	if cL == 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(N)))
	cM = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = cM - 1
	*(*int32)(unsafe.Add(a, uint32(aP))) = aQ
	if aQ != 0 {
		goto i
	}
	cN = *(*int32)(unsafe.Add(a, uint32(N)))
	Fn11795(m, cN)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
i:
	f = l1 + 28
	goto b
J:
	bn = Fn11765(m, c)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = bo
	goto K
L:
	n = 0
	goto t
N:
	n = 0
	goto t
O:
	b = *(*int32)(unsafe.Add(a, uint32(n)))
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	am = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	an = 1
	ao = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ao&an != 0 {
		goto T
	}
	if ao&4 != 0 {
		goto U
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bw = Fn11567(m, bv, am)
	a = m.M
	ap = bw
V:
	aq = ap
W:
	if aq == 0 {
		goto X
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if F&2 != 0 {
		goto Y
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if H&2048 == 0 {
		o = F
		goto w
	}
	if H&16 != 0 {
		o = F
		goto w
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	if bS == 2 {
		goto Z
	}
aa:
	Fn10077(m, b, c)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	if bV == 2 {
		goto ab
	}
ac:
	bX = *(*int32)(unsafe.Add(a, _consts[102]))
	if bX != 0 {
		goto ad
	}
	bY = *(*int32)(unsafe.Add(a, uint32(d)+16))
	o = bY
w:
	if o&268435456 == 0 {
		goto d
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+308))
	if bZ == 0 {
		goto d
	}
	if o&4096 != 0 {
		goto d
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if b0 != 2 {
		goto d
	}
	b1 = Fn9565(m, d)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if b1 != -1 {
		goto d
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(l0+b3)+8)) = aA
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if b4&6 == aA {
		goto j
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = l0 + b5
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+9)))
	if b6 == 0 {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(I)))
	b7 = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = b7 - 1
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC
	if aC != 0 {
		goto j
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(I)))
	Fn11795(m, b8)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
j:
	ca = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = ca
	goto b
T:
	ap = an
	goto V
U:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aq = base.B2i32(bu == am)
	goto W
X:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ar&4 != 0 {
		goto ae
	}
	as = 8905830
af:
	if ar&1 != 0 {
		goto ag
	}
	at = as
ah:
	bx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = bx
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = at
	Fn11869(m, 0, 9030427, e+32)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	au = 0
	*(*int32)(unsafe.Add(a, uint32(l0+bz)+8)) = au
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if bA&6 == au {
		goto k
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = l0 + bB
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(E)+9)))
	if bC == 0 {
		goto k
	}
	av = *(*int32)(unsafe.Add(a, uint32(E)))
	bD = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = bD - 1
	*(*int32)(unsafe.Add(a, uint32(av))) = aw
	if aw != 0 {
		goto k
	}
	bE = *(*int32)(unsafe.Add(a, uint32(E)))
	Fn11795(m, bE)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
k:
	bG = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = bG
	goto b
ae:
	as = 8788201
	goto af
ag:
	at = 8968932
	goto ah
Y:
	bH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bH
	Fn11869(m, 0, 8401112, e+16)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(l0+bJ)+8)) = ax
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if bK&6 == ax {
		goto l
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = l0 + bL
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(G)+9)))
	if bM == 0 {
		goto l
	}
	ay = *(*int32)(unsafe.Add(a, uint32(G)))
	bN = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = bN - 1
	*(*int32)(unsafe.Add(a, uint32(ay))) = az
	if az != 0 {
		goto l
	}
	bO = *(*int32)(unsafe.Add(a, uint32(G)))
	Fn11795(m, bO)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
l:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = bQ
	goto b
d:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if cj != 11 {
		goto u
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cl = Fn9564(m, b, c, ck)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if cl == 0 {
		goto u
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(l0+cn)+8)) = aG
	co = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if co&6 == aG {
		goto m
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = l0 + cp
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(K)+9)))
	if cq == 0 {
		goto m
	}
	aH = *(*int32)(unsafe.Add(a, uint32(K)))
	cr = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = cr - 1
	*(*int32)(unsafe.Add(a, uint32(aH))) = aI
	if aI != 0 {
		goto m
	}
	cs = *(*int32)(unsafe.Add(a, uint32(K)))
	Fn11795(m, cs)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
m:
	cu = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = cu
	goto b
ad:
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(l0+cb)+8)) = aD
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if cc&6 == aD {
		goto n
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = l0 + cd
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(J)+9)))
	if ce == 0 {
		goto n
	}
	aE = *(*int32)(unsafe.Add(a, uint32(J)))
	cf = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = cf - 1
	*(*int32)(unsafe.Add(a, uint32(aE))) = aF
	if aF != 0 {
		goto n
	}
	cg = *(*int32)(unsafe.Add(a, uint32(J)))
	Fn11795(m, cg)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
n:
	ci = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = ci
	goto b
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H | 16
	goto aa
ab:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bW & -17
	goto ac
Q:
	aO = aN & 128
	goto R
S:
	cH = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = cH + 1
	goto v
}
func Fn14498(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var e, U, b, d, p, V, W, s, t, X, u, B, C, Y, v, D int32
	var E, w, Z, aa, ab, F, G, o, f, H, ac, ad, q, ae, af, ag int32
	var r, ah, i, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, g, I, J, K, aF, L int32
	var N, j, aG, aH, aI, aJ, x, O, aK, aL, P, aM, aN, aO, aP, aQ int32
	var aR, aS, aT, aU, y, Q, R, z, aV, aW, aX, aY, A, aZ, a0, a1 int32
	var a2, S, a3, a4, a5, a6, n, a7, T, h, k, l, a8, a9, ba, bb int32
	var bc, bd, be, bf, bg, bh, bi, bj, c int32
	_ = aX
	e = 0
	U = m.G0
	b = U - 256
	m.G0 = b
	if l3&2048 != 0 {
		goto j
	}
	d = 9355080
k:
	if l3&1024 != 0 {
		goto l
	}
	p = 9225550
m:
	if l2 == 0 {
		goto g
	}
	if l3&64 == 0 {
		goto g
	}
	V = Fn16293(m, l8, b+192, 32, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V <= 0 {
		c = e
		goto b
	}
	s = e
n:
	t = b + 192 + s
	X = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	u = X & 15
	if uint32(u) < 10 {
		goto o
	}
	B = u + 55
p:
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(B)
	C = t + 1
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	v = Y & 15
	if uint32(v) < 10 {
		goto q
	}
	D = v + 55
r:
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(D)
	E = s + 2
	if E != 32 {
		s = E
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+224)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = p
	Z = Fn14268(m, l0, 9283861, b+96)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z < 0 {
		c = w
		goto b
	}
	if l6 == 0 {
		goto s
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l6)))
	F = ab
t:
	if 0 < F {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+88))) = d
	*(*int32)(unsafe.Add(a, uint32(b+80))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	N = b + 192
	*(*int32)(unsafe.Add(a, uint32(b+84))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	j = 0
	aG = Fn14268(m, l0, 8558980, b - -64)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG < 0 {
		c = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = l1
	if l3&32832 != 64 {
		goto w
	}
	x = *(*int32)(unsafe.Add(a, uint32(l7)+16))
	if x != 0 {
		goto x
	}
y:
	Fn14959(m)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Fn14960(m, 8985010, 378, 8995304)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	P = 0
	Fn14961(m, 13, 202, P, P)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	c = j
b:
	m.G0 = b + 256
	return c
j:
	d = 9350794
	goto k
l:
	p = 9225569
	goto m
g:
	n = 8701452
	switch l4 - 22 {
	case 0:
		goto z
	case 1:
		h = n
		k = 8996048
		l = e
		goto d
	default:
	}
	if l4 == 786 {
		goto A
	}
	if l4 != 1059 {
		goto B
	}
	h = n
	k = 8996063
	l = e
d:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d
	a8 = Fn14268(m, l0, 8563105, b+176)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 < 0 {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = p
	ba = Fn14268(m, l0, 9155513, b+160)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba < 0 {
		c = e
		goto b
	}
	if l == 0 {
		goto C
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = h
	be = Fn14268(m, l0, 8558891, b+128)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be < 0 {
		c = e
		goto b
	}
	bg = Fn14497(m, l0, l1, l2, l3, l7)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg == 0 {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	bi = Fn14268(m, l0, 8580213, b+112)
	a = m.M
	bj = m.ExcPending
	if bj == 0 {
		c = base.B2i32(0 <= bi)
		goto b
	}
a:
	return 0
o:
	B = u | 48
	goto p
q:
	D = v | 48
	goto r
s:
	F = -1
	goto t
u:
	G = 0
	o = G
	f = G
	H = w
D:
	if H != 0 {
		goto E
	}
F:
	q = 0
	if l6 == q {
		r = q
		goto e
	}
	if o < 0 {
		r = q
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l6)))
	if ae <= o {
		r = q
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af+o<<2)))
	r = ag
e:
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	i = Fn16077(m, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if i <= 808 {
		goto G
	}
	switch i - 982 {
	case 0:
		goto H
	case 1:
		goto I
	default:
	}
	switch i - 1100 {
	case 0:
		goto J
	case 1:
		goto K
	default:
	}
	if i == 809 {
		goto L
	}
M:
	if f != 0 {
		goto N
	}
	aB = Fn14245(m, l0, 8640610)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB < 0 {
		c = 0
		goto b
	}
	g = 1
c:
	I = g
	J = 1
O:
	K = o + 1
	if l6 == 0 {
		goto P
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l6)))
	L = aF
Q:
	if K < L {
		o = K
		f = I
		H = J
		goto D
	}
	goto v
E:
	ac = Fn14245(m, l0, 9225967)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac < 0 {
		c = 0
		goto b
	}
	goto F
L:
	aD = Fn14245(m, l0, 9177895)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD < 0 {
		c = 0
		goto b
	}
	g = f
	goto c
I:
	az = Fn14245(m, l0, 9193387)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if 0 <= az {
		g = f
		goto c
	}
	c = 0
	goto b
H:
	ax = Fn14245(m, l0, 9171734)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if 0 <= ax {
		g = f
		goto c
	}
	c = 0
	goto b
R:
	av = Fn14245(m, l0, 9193194)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if 0 <= av {
		g = f
		goto c
	}
	c = 0
	goto b
S:
	at = Fn14245(m, l0, 9180224)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if 0 <= at {
		g = f
		goto c
	}
	c = 0
	goto b
T:
	ar = Fn14245(m, l0, 9171433)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if 0 <= ar {
		g = f
		goto c
	}
	c = 0
	goto b
U:
	ap = Fn14245(m, l0, 9174781)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if 0 <= ap {
		g = f
		goto c
	}
	c = 0
	goto b
G:
	switch i - 672 {
	case 0:
		goto T
	case 1:
		goto S
	case 2:
		goto R
	default:
	}
	if i == 4 {
		goto U
	}
	if i != 64 {
		goto M
	}
	aj = Fn14245(m, l0, 9200985)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if 0 <= aj {
		g = f
		goto c
	}
	c = 0
	goto b
K:
	an = Fn14245(m, l0, 9171417)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if 0 <= an {
		g = f
		goto c
	}
	c = 0
	goto b
J:
	al = Fn14245(m, l0, 9162898)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if 0 <= al {
		g = f
		goto c
	}
	c = 0
	goto b
N:
	I = 1
	J = 0
	goto O
P:
	L = -1
	goto Q
f:
	if A == 0 {
		c = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b + 192
	aZ = Fn14268(m, l0, 8559038, b+48)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ < 0 {
		c = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+32))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	a1 = Fn14268(m, l0, 8559108, b+16)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 < 0 {
		c = j
		goto b
	}
	S = 0
	a3 = Fn14497(m, l0, l1, S, S, l7)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 == 0 {
		c = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 192
	a5 = Fn14268(m, l0, 8558963, b)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	c = base.B2i32(0 <= a5)
	goto b
w:
	aI = Fn14496(m, l2, l0, l3)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	A = aI
	goto f
V:
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = l0
	aN = m.T0[O].(func(*base.Module, int32, int32, int32, int32) int32)(m, 12, b+252, l7, b+240)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN <= 0 {
		c = j
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+244))
	aQ = Fn14496(m, l2, aP, l3)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(x)+16))
	aT = m.T0[aS].(func(*base.Module, int32, int32, int32, int32) int32)(m, 13, b+252, l7, b+240)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if 0 < aT {
		goto W
	}
	y = 0
X:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if Q == l0 {
		A = y
		goto f
	}
	R = Q
Y:
	z = Fn14253(m, R)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+244))
	aX = Fn14230(m, aW)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = z
	if l0 != z {
		R = z
		goto Y
	}
	A = y
	goto f
x:
	O = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if O != 0 {
		goto V
	}
	goto y
W:
	y = aQ
	goto X
B:
	h = n
	k = 0
	l = 1
	goto d
A:
	h = 8389920
	k = 8996032
	l = e
	goto d
z:
	if l5 == 204 {
		goto Z
	}
	if l6 == 0 {
		goto i
	}
	if l6 == 0 {
		goto aa
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	T = a7
ab:
	if T <= 0 {
		goto i
	}
	h = n
	k = 8996111
	l = e
	goto d
Z:
	h = n
	k = 8453707
	l = e
	goto d
i:
	h = n
	k = 8402116
	l = e
	goto d
aa:
	T = -1
	goto ab
C:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = k
	bc = Fn14268(m, l0, 9155463, b+144)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc < 0 {
		c = e
		goto b
	}
	goto h
	goto h
}
func Fn14499(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, aP, c, b, aQ, aR, aS, aq, aT, O, aU, y, aV, aW, aX, h int32
	var z, aY, aZ, a0, P, a1, a2, ar, a3, Q, a4, R, A, a5, a6, a7 int32
	var p, B, a8, a9, ba, as, bb, q, at, r, i, bc, au, bd, av, S int32
	var aw, T, g, C, U, s, be, bf, ax, ay, V, j, W, t, az, X int32
	var aA, aB, D, E, aC, aD, bg, aE, bh, bi, aF, Y, bj, aG, bk, bl int32
	var Z, bm, bn, u, aH, aa, ab, aI, aJ, F, aK, ac, G, bo, bp, ad int32
	var bq, aL, br, bs, bt, bu, k, ae, bv, bw, v, H, I, J, aM, bx int32
	var l, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, aN, bI, bJ, bK, af int32
	var bL, K, d, ag, bM, bN, aO, bO, bP, ah, bQ, bR, ai, bS, bT, bU int32
	var w, e, bV, bW, bX, aj, bY, bZ, b0, x, ak, b1, L, b2, b3, b4 int32
	var n, al, b5, b6, b7, am, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch int32
	var ci, an, cj, ck, cl, ao, cm, cn, N, co, cp, cq, ap, cr, cs, ct int32
	var cu, f int32
	_, _, _, _ = bk, br, by, cr
	o = 0
	aP = m.G0
	c = aP - 1056
	m.G0 = c
	if l1 != 0 {
		goto r
	}
s:
	b = Fn14500(m, l0)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if b == 0 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8808652
	O = Fn16455(m, b, c+32)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	y = 0
	if b == y {
		h = y
		goto f
	}
	if O < 0 {
		h = y
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)))
	if aV <= O {
		h = y
		goto f
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(aW+O<<2)))
	h = aX
f:
	if h != 0 {
		goto u
	}
v:
	if b != 0 {
		goto w
	}
x:
	Fn16460(m, b, 9536)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Fn14960(m, 8985010, 439, 8420618)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	P = 0
	Fn14961(m, 13, 209, P, P)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	f = P
b:
	m.G0 = c + 1056
	return f
r:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto s
a:
	return 0
t:
	Fn14959(m)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Fn14960(m, 8985010, 432, 8420618)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aq = 0
	Fn14961(m, 13, 207, aq, aq)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	f = o
	goto b
y:
	a2 = Fn27948(m, z, 8921475)
	a = m.M
	if a2 == 0 {
		goto z
	}
	bA = Fn27948(m, z, 8820819)
	a = m.M
	if bA == 0 {
		goto n
	}
	bB = Fn27948(m, z, 8820796)
	a = m.M
	if bB == 0 {
		goto n
	}
	Fn14959(m)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	Fn14960(m, 8985010, 508, 8420618)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bE
	Fn14961(m, 13, 205, 8573984, c+16)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if b != 0 {
		goto A
	}
B:
	Fn16460(m, b, 9536)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	f = 0
	goto b
u:
	z = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if z != 0 {
		goto y
	}
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9535
	goto x
g:
	if b != 0 {
		goto C
	}
D:
	Fn16460(m, b, 9536)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if ag == 0 {
		goto E
	}
F:
	Fn14959(m)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	Fn14960(m, 8985010, 456, 8420618)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	ah = 0
	Fn14961(m, 13, 210, ah, ah)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	Fn16460(m, d, 9538)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	f = ah
	goto b
d:
	d = i
	ag = K
	goto g
z:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ar
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8400312
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Q = Fn16455(m, a3, c+32)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)+8))
	A = 0
	if R == A {
		p = A
		goto h
	}
	if Q < 0 {
		p = A
		goto h
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(R)))
	if a5 <= Q {
		p = A
		goto h
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+Q<<2)))
	p = a7
h:
	if p != 0 {
		goto G
	}
H:
	if b != 0 {
		goto I
	}
J:
	Fn16460(m, b, 9536)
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
	Fn14960(m, 8985010, 450, 8420618)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	as = 0
	Fn14961(m, 13, 211, as, as)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	f = ar
	goto b
K:
	q = 1
	at = 0
	r = Fn27955(m, B)
	a = m.M
	if 1024 < uint32(r) {
		d = at
		ag = q
		goto g
	}
	i = Fn16444(m)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if i != 0 {
		goto L
	}
M:
	if i == 0 {
		d = at
		ag = q
		goto g
	}
	au = Fn14247(m, l0, c+32)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if au <= 0 {
		l = o
		goto c
	}
	av = 2
	S = c + 32 | av
	aw = S + r
	T = au
	g = o
	C = o
	U = 1
	s = o
N:
	if uint32(T) < uint32(r+av) {
		goto e
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if be != 45 {
		goto e
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+33)))
	if bf != 45 {
		goto e
	}
	if r == 0 {
		goto O
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if ax == 0 {
		goto P
	}
	ay = 1
	V = S + ay
	j = B
	W = r - ay
	t = ax
Q:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if t != az {
		D = j
		E = t
		goto i
	}
	if az == 0 {
		D = j
		E = t
		goto i
	}
	if W == 0 {
		D = j
		E = t
		goto i
	}
	X = 1
	aA = j + X
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if aB != 0 {
		V = V + X
		j = aA
		W = W - X
		t = aB
		goto Q
	}
	D = aA
	E = 0
i:
	aC = D
	aD = E
R:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	aE = aD - bg
S:
	if aE != 0 {
		goto e
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if bh == 45 {
		goto T
	}
U:
	aF = 1
	v = g
	H = C
	I = aF
	J = s + aF
j:
	aM = Fn14247(m, l0, c+32)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if 0 < aM {
		T = aM
		g = v
		C = H
		U = I
		s = J
		goto N
	}
	l = v
c:
	by = Fn14230(m, l)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	K = q
	goto d
G:
	B = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if B != 0 {
		goto K
	}
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9535
	goto J
L:
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 9537
	goto M
e:
	if s&255 == 0 {
		goto V
	}
	u = T
	aH = 0
W:
	aa = 1
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c+31+u))))
	if ab == 10 {
		F = aa
		goto k
	}
	if aH != 0 {
		goto X
	}
	aI = 0
	if ab == 13 {
		F = aI
		goto k
	}
	aJ = aI
Y:
	ac = aJ
	G = u
Z:
	if U != 0 {
		goto aa
	}
	if C == 0 {
		k = g
		goto l
	}
	bt = Fn14245(m, g, 9350794)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if 0 <= bt {
		k = g
		goto l
	}
	l = g
	goto c
O:
	aE = 0
	goto S
P:
	aC = B
	aD = 0
	goto R
ab:
	if g == 0 {
		goto ac
	}
	Z = g
ad:
	bm = Fn16457(m, i, Z)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm == 0 {
		l = Z
		goto c
	}
	K = 0
	goto d
T:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+1)))
	if bi == 45 {
		goto ab
	}
	goto U
ac:
	Y = Fn14229(m, 23329356)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if Y == 0 {
		K = q
		goto d
	}
	aG = 0
	bk = Fn14237(m, Y, 130, aG, aG)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	Z = Y
	goto ad
V:
	v = g
	H = C
	I = U
	J = 0
	goto j
ae:
	ac = F
	G = 0
	goto Z
k:
	aK = 1
	if aK < u {
		u = u - aK
		aH = F
		goto W
	}
	goto ae
X:
	if ab == 13 {
		F = aa
		goto k
	}
	aJ = aa
	goto Y
l:
	ae = 0
	if G == ae {
		goto af
	}
	bv = Fn14242(m, k, c+32, G)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv != G {
		l = k
		goto c
	}
	v = k
	H = ac
	I = ae
	J = s
	goto j
aa:
	if g != 0 {
		goto ag
	}
ah:
	ad = Fn14229(m, 23329356)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if ad == 0 {
		K = q
		goto d
	}
	aL = 0
	br = Fn14237(m, ad, 130, aL, aL)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	k = ad
	goto l
ag:
	bo = Fn16457(m, i, g)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo == 0 {
		l = g
		goto c
	}
	goto ah
af:
	v = k
	H = ac
	I = ae
	J = s
	goto j
n:
	if b != 0 {
		goto ai
	}
aj:
	Fn16460(m, b, 9536)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	aN = Fn14502(m, l0, l2, l3, l4, l5)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if aN != 0 {
		f = aN
		goto b
	}
	Fn14959(m)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	Fn14960(m, 8985010, 517, 8420618)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	af = 0
	Fn14961(m, 13, 203, af, af)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	f = af
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9535
	goto B
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9535
	goto aj
C:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9535
	goto D
ak:
	ai = 0
	if d == ai {
		w = ai
		goto o
	}
	bS = *(*int32)(unsafe.Add(a, uint32(d)))
	if bS <= 1 {
		w = ai
		goto o
	}
	bT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(bT+4)))
	w = bU
o:
	e = Fn14500(m, w)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if e == 0 {
		goto al
	}
	b0 = m.G0
	x = b0 - 16
	m.G0 = x
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 8808652
	ak = Fn16455(m, e, x+4)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	L = 0
	if e == L {
		n = L
		goto m
	}
	if ak < 0 {
		n = L
		goto m
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if b2 <= ak {
		n = L
		goto m
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3+ak<<2)))
	n = b4
m:
	m.G0 = x + 16
	if n != 0 {
		goto am
	}
an:
	if e != 0 {
		goto ao
	}
ap:
	Fn16460(m, e, 9536)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	Fn14960(m, 8985010, 475, 8420618)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	am = 0
	Fn14961(m, 13, 212, am, am)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	Fn16460(m, d, 9538)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	f = am
	goto b
E:
	if d == 0 {
		goto aq
	}
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	aO = bN
ar:
	if aO == 2 {
		goto ak
	}
	goto F
aq:
	aO = -1
	goto ar
al:
	Fn14959(m)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	Fn14960(m, 8985010, 465, 8420618)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	aj = 0
	Fn14961(m, 13, 208, aj, aj)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	Fn16460(m, d, 9538)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	f = aj
	goto b
as:
	ca = Fn27948(m, al, 8802568)
	a = m.M
	if ca == 0 {
		goto p
	}
	cb = Fn27948(m, al, 8802540)
	a = m.M
	if cb == 0 {
		goto p
	}
	Fn14959(m)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	Fn14960(m, 8985010, 481, 8420618)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = ce
	Fn14961(m, 13, 213, 8573984, c)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if e != 0 {
		goto at
	}
au:
	Fn16460(m, e, 9536)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	Fn16460(m, d, 9538)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	f = 0
	goto b
am:
	al = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if al != 0 {
		goto as
	}
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 9535
	goto ap
p:
	if e != 0 {
		goto av
	}
aw:
	Fn16460(m, e, 9536)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	an = Fn14502(m, w, l2, l3, l4, l5)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if an == 0 {
		goto ax
	}
	if l1 != 0 {
		goto ay
	}
	Fn16460(m, d, 9538)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	f = an
	goto b
at:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 9535
	goto au
av:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 9535
	goto aw
ax:
	Fn14959(m)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	Fn14960(m, 8985010, 490, 8420618)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	ao = 0
	Fn14961(m, 13, 204, ao, ao)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	Fn16460(m, d, 9538)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	f = ao
	goto b
ay:
	N = 0
	if d == N {
		ap = N
		goto q
	}
	co = *(*int32)(unsafe.Add(a, uint32(d)))
	if co <= N {
		ap = N
		goto q
	}
	cp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(cp+0)))
	ap = cq
q:
	*(*int32)(unsafe.Add(a, uint32(l1))) = ap
	cr = Fn14230(m, w)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	Fn16448(m, d)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	f = an
	goto b
}
func Fn15342(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var a1, en, b, a2, a3, t, B, ab, ac, ad, a4, c, a5, a6, a7, a8 int32
	var a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, u, C int32
	var ae, bn, bo, bp, af, bq, br, ag, bs, bt int32
	var D, eo, ep, E, eq, er, F, es, et, G, bu, eu, bv, bw, ev, bx int64
	var ew, ex, H, by, ey, bz, bA, ez, bB, ah, ai, bC, bD, bE, bF, aj int64
	var bG, d, bH, bI, I, bJ, bK, bL, bM, bN, ak, bO, e, bP, bQ, J int64
	var bR, bS, bT, bU, bV, al, bW, f, bX, bY, K, bZ, b0, b1, b2, b3 int64
	var eA, b4, am, b5, eB, b6, an, b7, b8, b9, ao, ca, ap, g, cb, cc int64
	var L, cd, ce, cf, cg, ch, aq, ci, h, cj, ck, N, cl, cm, cn, co int64
	var cp, ar, cq, as, i, cr, cs, O, ct, cu, cv, cw, cx, eC, cy, at int64
	var cz, eD, cA, au, cB, eE, cC, av, cD, aw, cE, ax, j, cF, cG, P int64
	var cH, cI, cJ, cK, cL, ay, cM, k, cN, cO, Q, cP, cQ, cR, cS, cT int64
	var az, cU, aA, l, cV, cW, R, cX, cY, cZ, c0, c1, eF, c2, aB, c3 int64
	var eG, c4, aC, c5, eH, c6, aD, c7, aE, c8, aF, n, c9, da, S, db int64
	var dc, dd, de, df, aG, dg, o, dh, di, T, dj, dk, dl, dm, dn, aH int64
	var do, aI, p, dp, dq, U, dr, ds, dt, du, dv, eI, dw, dx, eJ, dy int64
	var dz, eK, dA, dB, v, w, x, y, z, A, dC, dD, dE, dF, dG, dH int64
	var aJ, dI, aK, q, dJ, dK, V, dL, dM, dN, dO, dP, aL, dQ, aM, r int64
	var dR, dS, W, dT, dU, dV, dW, dX, aN, dY, aO, s, dZ, d0, X, d1 int64
	var d2, d3, d4, d5, eL, d6, aP, d7, eM, d8, aQ, d9, eN, ea, aR, eb int64
	var Y, aS, aT, ec, ed, aU, ee, ef, aV, eg, Z, aW, eh, aa, ei, ej int64
	var aX, aY, eO, aZ, ek, eP, a0, eQ, el, em, eR int64
	a1 = 0
	D = 0
	en = m.G0
	b = en - 336
	m.G0 = b
	eo = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	ep = *(*int64)(unsafe.Add(a, uint32(l1)))
	E = eo + ep
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = E
	a2 = l1 + 40
	eq = *(*int64)(unsafe.Add(a, uint32(a2)))
	er = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	F = eq + er
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = F
	es = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	et = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	G = es + et
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = G
	bu = *(*int64)(unsafe.Add(a, uint32(l2)+32))
	eu = *(*int64)(unsafe.Add(a, uint32(l2)))
	bv = bu + eu
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bu + bv
	bw = *(*int64)(unsafe.Add(a, uint32(l2)+40))
	ev = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bx = bw + ev
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bw + bx
	ew = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	ex = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	H = ew + ex
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = H
	by = *(*int64)(unsafe.Add(a, uint32(l2)+48))
	ey = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	bz = by + ey
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = by + bz
	a3 = l2 + 56
	bA = *(*int64)(unsafe.Add(a, uint32(a3)))
	ez = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	bB = bA + ez
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bA + bB
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	bC = D
	bD = D
	bE = D
	bF = D
	t = 1
	B = a1
	ab = a2
	ac = b + 304 | 8
	ad = a1
	for {
		a4 = b + 208
		c = B << 3
		a5 = l2 + c
		aj = *(*int64)(unsafe.Add(a, uint32(a5)))
		bG = 0
		d = 32
		bH = int64(uint64(ai) >> (uint(d) % 64))
		bI = int64(uint64(aj) >> (uint(d) % 64))
		I = 4294967295
		bJ = ai & I
		bK = aj & I
		bL = bJ * bK
		bM = int64(uint64(bL)>>(uint(d)%64)) + bJ*bI
		bN = bK*bH + bM&I
		*(*int64)(unsafe.Add(a, uint32(a4)+8)) = aj*bG + bG*ai + bH*bI + int64(uint64(bM)>>(uint(d)%64)) + int64(uint64(bN)>>(uint(d)%64))
		*(*int64)(unsafe.Add(a, uint32(a4))) = bL&I | bN<<(uint(d)%64)
		a6 = b + 192
		ak = *(*int64)(unsafe.Add(a, uint32(b+272+c)))
		bO = 0
		e = 32
		bP = int64(uint64(E) >> (uint(e) % 64))
		bQ = int64(uint64(ak) >> (uint(e) % 64))
		J = 4294967295
		bR = E & J
		bS = ak & J
		bT = bR * bS
		bU = int64(uint64(bT)>>(uint(e)%64)) + bR*bQ
		bV = bS*bP + bU&J
		*(*int64)(unsafe.Add(a, uint32(a6)+8)) = ak*bO + bO*E + bP*bQ + int64(uint64(bU)>>(uint(e)%64)) + int64(uint64(bV)>>(uint(e)%64))
		*(*int64)(unsafe.Add(a, uint32(a6))) = bT&J | bV<<(uint(e)%64)
		a7 = b + 224
		al = *(*int64)(unsafe.Add(a, uint32(a5)+32))
		bW = 0
		f = 32
		bX = int64(uint64(ah) >> (uint(f) % 64))
		bY = int64(uint64(al) >> (uint(f) % 64))
		K = 4294967295
		bZ = ah & K
		b0 = al & K
		b1 = bZ * b0
		b2 = int64(uint64(b1)>>(uint(f)%64)) + bZ*bY
		b3 = b0*bX + b2&K
		*(*int64)(unsafe.Add(a, uint32(a7)+8)) = al*bW + bW*ah + bX*bY + int64(uint64(b2)>>(uint(f)%64)) + int64(uint64(b3)>>(uint(f)%64))
		*(*int64)(unsafe.Add(a, uint32(a7))) = b1&K | b3<<(uint(f)%64)
		eA = *(*int64)(unsafe.Add(a, uint32(b)+232))
		b4 = *(*int64)(unsafe.Add(a, uint32(b)+224))
		am = b4 + bE
		b5 = eA + bD + base.I64_extend_i32_u(base.B2i32(uint64(am) < uint64(b4)))
		eB = *(*int64)(unsafe.Add(a, uint32(b)+200))
		b6 = *(*int64)(unsafe.Add(a, uint32(b)+192))
		an = b6 + bC
		b7 = eB + bF + base.I64_extend_i32_u(base.B2i32(uint64(an) < uint64(b6)))
		b8 = *(*int64)(unsafe.Add(a, uint32(b)+208))
		b9 = *(*int64)(unsafe.Add(a, uint32(b)+216))
		if t == 1 {
			v = b8
			w = am
			x = b5
			y = b7
			z = an
			A = b9
		} else {
			a8 = b + 144
			a9 = c - 8
			ba = l2 + a9
			ao = *(*int64)(unsafe.Add(a, uint32(ba)))
			ca = 0
			ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
			g = 32
			cb = int64(uint64(ap) >> (uint(g) % 64))
			cc = int64(uint64(ao) >> (uint(g) % 64))
			L = 4294967295
			cd = ap & L
			ce = ao & L
			cf = cd * ce
			cg = int64(uint64(cf)>>(uint(g)%64)) + cd*cc
			ch = ce*cb + cg&L
			*(*int64)(unsafe.Add(a, uint32(a8)+8)) = ao*ca + ca*ap + cb*cc + int64(uint64(cg)>>(uint(g)%64)) + int64(uint64(ch)>>(uint(g)%64))
			*(*int64)(unsafe.Add(a, uint32(a8))) = cf&L | ch<<(uint(g)%64)
			bb = b + 176
			aq = *(*int64)(unsafe.Add(a, uint32(b+272+a9)))
			ci = 0
			h = 32
			cj = int64(uint64(F) >> (uint(h) % 64))
			ck = int64(uint64(aq) >> (uint(h) % 64))
			N = 4294967295
			cl = F & N
			cm = aq & N
			cn = cl * cm
			co = int64(uint64(cn)>>(uint(h)%64)) + cl*ck
			cp = cm*cj + co&N
			*(*int64)(unsafe.Add(a, uint32(bb)+8)) = aq*ci + ci*F + cj*ck + int64(uint64(co)>>(uint(h)%64)) + int64(uint64(cp)>>(uint(h)%64))
			*(*int64)(unsafe.Add(a, uint32(bb))) = cn&N | cp<<(uint(h)%64)
			bc = b + 160
			ar = *(*int64)(unsafe.Add(a, uint32(ba)+32))
			cq = 0
			as = *(*int64)(unsafe.Add(a, uint32(l1)+40))
			i = 32
			cr = int64(uint64(as) >> (uint(i) % 64))
			cs = int64(uint64(ar) >> (uint(i) % 64))
			O = 4294967295
			ct = as & O
			cu = ar & O
			cv = ct * cu
			cw = int64(uint64(cv)>>(uint(i)%64)) + ct*cs
			cx = cu*cr + cw&O
			*(*int64)(unsafe.Add(a, uint32(bc)+8)) = ar*cq + cq*as + cr*cs + int64(uint64(cw)>>(uint(i)%64)) + int64(uint64(cx)>>(uint(i)%64))
			*(*int64)(unsafe.Add(a, uint32(bc))) = cv&O | cx<<(uint(i)%64)
			eC = *(*int64)(unsafe.Add(a, uint32(b)+168))
			cy = *(*int64)(unsafe.Add(a, uint32(b)+160))
			at = cy + am
			cz = eC + b5 + base.I64_extend_i32_u(base.B2i32(uint64(at) < uint64(cy)))
			eD = *(*int64)(unsafe.Add(a, uint32(b)+184))
			cA = *(*int64)(unsafe.Add(a, uint32(b)+176))
			au = cA + an
			cB = eD + b7 + base.I64_extend_i32_u(base.B2i32(uint64(au) < uint64(cA)))
			eE = *(*int64)(unsafe.Add(a, uint32(b)+152))
			cC = *(*int64)(unsafe.Add(a, uint32(b)+144))
			av = cC + b8
			cD = eE + b9 + base.I64_extend_i32_u(base.B2i32(uint64(av) < uint64(cC)))
			if t == 2 {
				v = av
				w = at
				x = cz
				y = cB
				z = au
				A = cD
			} else {
				bd = b + 96
				be = c - 16
				bf = l2 + be
				aw = *(*int64)(unsafe.Add(a, uint32(bf)))
				cE = 0
				ax = *(*int64)(unsafe.Add(a, uint32(l1)+16))
				j = 32
				cF = int64(uint64(ax) >> (uint(j) % 64))
				cG = int64(uint64(aw) >> (uint(j) % 64))
				P = 4294967295
				cH = ax & P
				cI = aw & P
				cJ = cH * cI
				cK = int64(uint64(cJ)>>(uint(j)%64)) + cH*cG
				cL = cI*cF + cK&P
				*(*int64)(unsafe.Add(a, uint32(bd)+8)) = aw*cE + cE*ax + cF*cG + int64(uint64(cK)>>(uint(j)%64)) + int64(uint64(cL)>>(uint(j)%64))
				*(*int64)(unsafe.Add(a, uint32(bd))) = cJ&P | cL<<(uint(j)%64)
				bg = b + 128
				ay = *(*int64)(unsafe.Add(a, uint32(b+272+be)))
				cM = 0
				k = 32
				cN = int64(uint64(G) >> (uint(k) % 64))
				cO = int64(uint64(ay) >> (uint(k) % 64))
				Q = 4294967295
				cP = G & Q
				cQ = ay & Q
				cR = cP * cQ
				cS = int64(uint64(cR)>>(uint(k)%64)) + cP*cO
				cT = cQ*cN + cS&Q
				*(*int64)(unsafe.Add(a, uint32(bg)+8)) = ay*cM + cM*G + cN*cO + int64(uint64(cS)>>(uint(k)%64)) + int64(uint64(cT)>>(uint(k)%64))
				*(*int64)(unsafe.Add(a, uint32(bg))) = cR&Q | cT<<(uint(k)%64)
				bh = b + 112
				az = *(*int64)(unsafe.Add(a, uint32(bf)+32))
				cU = 0
				aA = *(*int64)(unsafe.Add(a, uint32(l1)+48))
				l = 32
				cV = int64(uint64(aA) >> (uint(l) % 64))
				cW = int64(uint64(az) >> (uint(l) % 64))
				R = 4294967295
				cX = aA & R
				cY = az & R
				cZ = cX * cY
				c0 = int64(uint64(cZ)>>(uint(l)%64)) + cX*cW
				c1 = cY*cV + c0&R
				*(*int64)(unsafe.Add(a, uint32(bh)+8)) = az*cU + cU*aA + cV*cW + int64(uint64(c0)>>(uint(l)%64)) + int64(uint64(c1)>>(uint(l)%64))
				*(*int64)(unsafe.Add(a, uint32(bh))) = cZ&R | c1<<(uint(l)%64)
				eF = *(*int64)(unsafe.Add(a, uint32(b)+120))
				c2 = *(*int64)(unsafe.Add(a, uint32(b)+112))
				aB = c2 + at
				c3 = eF + cz + base.I64_extend_i32_u(base.B2i32(uint64(aB) < uint64(c2)))
				eG = *(*int64)(unsafe.Add(a, uint32(b)+136))
				c4 = *(*int64)(unsafe.Add(a, uint32(b)+128))
				aC = c4 + au
				c5 = eG + cB + base.I64_extend_i32_u(base.B2i32(uint64(aC) < uint64(c4)))
				eH = *(*int64)(unsafe.Add(a, uint32(b)+104))
				c6 = *(*int64)(unsafe.Add(a, uint32(b)+96))
				aD = c6 + av
				c7 = eH + cD + base.I64_extend_i32_u(base.B2i32(uint64(aD) < uint64(c6)))
				if t == 3 {
					v = aD
					w = aB
					x = c3
					y = c5
					z = aC
					A = c7
				} else {
					bi = b + 48
					bj = c - 24
					bk = l2 + bj
					aE = *(*int64)(unsafe.Add(a, uint32(bk)))
					c8 = 0
					aF = *(*int64)(unsafe.Add(a, uint32(l1)+24))
					n = 32
					c9 = int64(uint64(aF) >> (uint(n) % 64))
					da = int64(uint64(aE) >> (uint(n) % 64))
					S = 4294967295
					db = aF & S
					dc = aE & S
					dd = db * dc
					de = int64(uint64(dd)>>(uint(n)%64)) + db*da
					df = dc*c9 + de&S
					*(*int64)(unsafe.Add(a, uint32(bi)+8)) = aE*c8 + c8*aF + c9*da + int64(uint64(de)>>(uint(n)%64)) + int64(uint64(df)>>(uint(n)%64))
					*(*int64)(unsafe.Add(a, uint32(bi))) = dd&S | df<<(uint(n)%64)
					bl = b + 80
					aG = *(*int64)(unsafe.Add(a, uint32(b+272+bj)))
					dg = 0
					o = 32
					dh = int64(uint64(H) >> (uint(o) % 64))
					di = int64(uint64(aG) >> (uint(o) % 64))
					T = 4294967295
					dj = H & T
					dk = aG & T
					dl = dj * dk
					dm = int64(uint64(dl)>>(uint(o)%64)) + dj*di
					dn = dk*dh + dm&T
					*(*int64)(unsafe.Add(a, uint32(bl)+8)) = aG*dg + dg*H + dh*di + int64(uint64(dm)>>(uint(o)%64)) + int64(uint64(dn)>>(uint(o)%64))
					*(*int64)(unsafe.Add(a, uint32(bl))) = dl&T | dn<<(uint(o)%64)
					bm = b - -64
					aH = *(*int64)(unsafe.Add(a, uint32(bk)+32))
					do = 0
					aI = *(*int64)(unsafe.Add(a, uint32(l1)+56))
					p = 32
					dp = int64(uint64(aI) >> (uint(p) % 64))
					dq = int64(uint64(aH) >> (uint(p) % 64))
					U = 4294967295
					dr = aI & U
					ds = aH & U
					dt = dr * ds
					du = int64(uint64(dt)>>(uint(p)%64)) + dr*dq
					dv = ds*dp + du&U
					*(*int64)(unsafe.Add(a, uint32(bm)+8)) = aH*do + do*aI + dp*dq + int64(uint64(du)>>(uint(p)%64)) + int64(uint64(dv)>>(uint(p)%64))
					*(*int64)(unsafe.Add(a, uint32(bm))) = dt&U | dv<<(uint(p)%64)
					eI = *(*int64)(unsafe.Add(a, uint32(b)+72))
					dw = *(*int64)(unsafe.Add(a, uint32(b)+64))
					dx = dw + aB
					eJ = *(*int64)(unsafe.Add(a, uint32(b)+88))
					dy = *(*int64)(unsafe.Add(a, uint32(b)+80))
					dz = dy + aC
					eK = *(*int64)(unsafe.Add(a, uint32(b)+56))
					dA = *(*int64)(unsafe.Add(a, uint32(b)+48))
					dB = dA + aD
					v = dB
					w = dx
					x = eI + c3 + base.I64_extend_i32_u(base.B2i32(uint64(dx) < uint64(dw)))
					y = eJ + c5 + base.I64_extend_i32_u(base.B2i32(uint64(dz) < uint64(dy)))
					z = dz
					A = eK + c7 + base.I64_extend_i32_u(base.B2i32(uint64(dB) < uint64(dA)))
				}
			}
		}
		if uint32(B) <= 2 {
			dC = v
			dD = A
			dE = w
			dF = x
			dG = y
			dH = z
			u = 0
			C = ab
			ae = ac
			for {
				bn = 32
				bo = b + bn
				aJ = *(*int64)(unsafe.Add(a, uint32(u+a3)))
				dI = 0
				aK = *(*int64)(unsafe.Add(a, uint32(C-bn)))
				q = 32
				dJ = int64(uint64(aK) >> (uint(q) % 64))
				dK = int64(uint64(aJ) >> (uint(q) % 64))
				V = 4294967295
				dL = aK & V
				dM = aJ & V
				dN = dL * dM
				dO = int64(uint64(dN)>>(uint(q)%64)) + dL*dK
				dP = dM*dJ + dO&V
				*(*int64)(unsafe.Add(a, uint32(bo)+8)) = aJ*dI + dI*aK + dJ*dK + int64(uint64(dO)>>(uint(q)%64)) + int64(uint64(dP)>>(uint(q)%64))
				*(*int64)(unsafe.Add(a, uint32(bo))) = dN&V | dP<<(uint(q)%64)
				bp = b + 16
				aL = *(*int64)(unsafe.Add(a, uint32(u+(b+264))))
				dQ = 0
				aM = *(*int64)(unsafe.Add(a, uint32(ae)))
				r = 32
				dR = int64(uint64(aM) >> (uint(r) % 64))
				dS = int64(uint64(aL) >> (uint(r) % 64))
				W = 4294967295
				dT = aM & W
				dU = aL & W
				dV = dT * dU
				dW = int64(uint64(dV)>>(uint(r)%64)) + dT*dS
				dX = dU*dR + dW&W
				*(*int64)(unsafe.Add(a, uint32(bp)+8)) = aL*dQ + dQ*aM + dR*dS + int64(uint64(dW)>>(uint(r)%64)) + int64(uint64(dX)>>(uint(r)%64))
				*(*int64)(unsafe.Add(a, uint32(bp))) = dV&W | dX<<(uint(r)%64)
				aN = *(*int64)(unsafe.Add(a, uint32(u+(b+296))))
				dY = 0
				aO = *(*int64)(unsafe.Add(a, uint32(C)))
				s = 32
				dZ = int64(uint64(aO) >> (uint(s) % 64))
				d0 = int64(uint64(aN) >> (uint(s) % 64))
				X = 4294967295
				d1 = aO & X
				d2 = aN & X
				d3 = d1 * d2
				d4 = int64(uint64(d3)>>(uint(s)%64)) + d1*d0
				d5 = d2*dZ + d4&X
				*(*int64)(unsafe.Add(a, uint32(b)+8)) = aN*dY + dY*aO + dZ*d0 + int64(uint64(d4)>>(uint(s)%64)) + int64(uint64(d5)>>(uint(s)%64))
				*(*int64)(unsafe.Add(a, uint32(b))) = d3&X | d5<<(uint(s)%64)
				eL = *(*int64)(unsafe.Add(a, uint32(b)+8))
				d6 = *(*int64)(unsafe.Add(a, uint32(b)))
				aP = d6 + dE
				d7 = eL + dF + base.I64_extend_i32_u(base.B2i32(uint64(aP) < uint64(d6)))
				eM = *(*int64)(unsafe.Add(a, uint32(b)+24))
				d8 = *(*int64)(unsafe.Add(a, uint32(b)+16))
				aQ = d8 + dH
				d9 = eM + dG + base.I64_extend_i32_u(base.B2i32(uint64(aQ) < uint64(d8)))
				eN = *(*int64)(unsafe.Add(a, uint32(b)+40))
				ea = *(*int64)(unsafe.Add(a, uint32(b)+32))
				aR = ea + dC
				eb = eN + dD + base.I64_extend_i32_u(base.B2i32(uint64(aR) < uint64(ea)))
				af = 8
				bq = u - af
				if ad+bq != -24 {
					dC = aR
					dD = eb
					dE = aP
					dF = d7
					dG = d9
					dH = aQ
					u = bq
					C = C + af
					ae = ae + af
					continue
				}
				break
				break
			}
			Y = aR
			aS = eb
			aT = aP
			ec = d7
			ed = d9
			aU = aQ
		} else {
			Y = v
			aS = A
			aT = w
			ec = x
			ed = y
			aU = z
		}
		br = l0 + c
		ee = aU - Y
		ef = 72057594037927935
		*(*int64)(unsafe.Add(a, uint32(br)+32)) = ee & ef
		aV = Y + aT
		*(*int64)(unsafe.Add(a, uint32(br))) = aV & ef
		eg = ed - aS - base.I64_extend_i32_u(base.B2i32(uint64(aU) < uint64(Y)))
		Z = 56
		aW = int64(uint64(eg) >> (uint(Z) % 64))
		eh = 8
		aa = eg<<(uint(eh)%64) | int64(uint64(ee)>>(uint(Z)%64))
		ei = base.I64_extend_i32_u(base.B2i32(uint64(aV) < uint64(aT))) + (aS + ec)
		ej = int64(uint64(ei) >> (uint(Z) % 64))
		aX = ei<<(uint(eh)%64) | int64(uint64(aV)>>(uint(Z)%64))
		ag = 8
		bs = 1
		bt = B + bs
		if bt != 4 {
			bC = aa
			bD = ej
			bE = aX
			bF = aW
			t = t + bs
			B = bt
			ab = ab + ag
			ac = ac + ag
			ad = ad - ag
			continue
		}
		break
		break
	}
	aY = aa + aX
	eO = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	aZ = aY + eO
	ek = 72057594037927935
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aZ & ek
	eP = *(*int64)(unsafe.Add(a, uint32(l0)))
	a0 = aa + eP
	*(*int64)(unsafe.Add(a, uint32(l0))) = a0 & ek
	eQ = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	el = 8
	em = 56
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = eQ + ((base.I64_extend_i32_u(base.B2i32(uint64(aZ) < uint64(aY)))+(base.I64_extend_i32_u(base.B2i32(uint64(aY) < uint64(aX)))+(ej+aW)))<<(uint(el)%64) | int64(uint64(aZ)>>(uint(em)%64)))
	eR = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eR + ((aW+base.I64_extend_i32_u(base.B2i32(uint64(a0) < uint64(aa))))<<(uint(el)%64) | int64(uint64(a0)>>(uint(em)%64)))
	m.G0 = b + 336
	return
}
func Fn17730(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, au, q, z, R, r, S, A, B, av, h, T, U, V, aw, c int32
	var C, ax, b, W, X, Y, i, D, e, ay, E, Z, F, s, aa, ab int32
	var G, t, ac, ad, ae, af, j, H, f, az, I, ag, J, u, ah, ai int32
	var K, v, aj, aA, aB, ak, al, am, an, ao, ap, k, L, w, aC, aD int32
	var N, aq, O, x, ar, as, P, at, y, aE, Q, aF, aG, aH, g int32
	var aI, aJ, aK, aL, aM, aN, l, n, aO, aP, aQ, aR, aS, aT, d, o int64
	var aU, aV int64
	_ = aA
	p = 0
	au = m.G0
	q = au - 16
	m.G0 = q
	if l0 == p {
		g = p
		goto a
	}
	z = 1
	if l1 == 0 {
		g = z
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	if R == 0 {
		g = z
		goto a
	}
	r = l1
	S = p
	A = p
	B = R
g:
	av = Fn27948(m, 8531833, B)
	a = m.M
	if av != 0 {
		goto h
	}
	if A != 0 {
		goto i
	}
	h = r
	T = r
j:
	U = r + 20
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if V != 0 {
		r = U
		S = h
		A = T
		B = V
		goto g
	}
	if h == 0 {
		g = z
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c = *(*int32)(unsafe.Add(a, uint32(h)+8))
	C = 0
	ax = m.G0
	b = ax - 80
	m.G0 = b
	if l0 == C {
		Q = C
		goto f
	}
	if aw != 48 {
		Q = C
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = X + 384
	if 4294966912 <= uint32(X) {
		goto k
	}
	Y = W
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = Y
	i = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if i == 0 {
		goto m
	}
	D = l0 + 28
	e = D + i
	if uint32(i+48) <= 63 {
		goto n
	}
	E = 64 - i
	if E != 0 {
		goto o
	}
p:
	Fn17520(m, l0, D, 1)
	a = m.M
	Z = 0
	base.MemoryFill(m, D, Z, int32(68))
	F = c + E
	s = i - 16
	aa = int32(uint32(s) >> 6)
	if aa == Z {
		goto q
	}
	Fn17520(m, l0, F, aa)
	a = m.M
	ab = F + s&-64
	G = s & 63
r:
	if G == 0 {
		goto c
	}
	t = G
	ac = ab
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = t
	if t == 0 {
		goto c
	}
	base.MemoryCopy(m, l0+28, ac, t)
c:
	l = 3906369333256140342
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ae + 320
	if 4294966976 <= uint32(ae) {
		goto t
	}
	af = ad
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = af
	j = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if j == 0 {
		goto v
	}
	H = l0 + 28
	f = H + j
	if uint32(j+40) <= 63 {
		goto w
	}
	I = 64 - j
	if I != 0 {
		goto x
	}
y:
	Fn17520(m, l0, H, 1)
	a = m.M
	ag = 0
	base.MemoryFill(m, H, ag, int32(68))
	J = b + 32 + I
	u = j - 24
	ah = int32(uint32(u) >> 6)
	if ah == ag {
		goto z
	}
	Fn17520(m, l0, J, ah)
	a = m.M
	ai = J + u&-64
	K = u & 63
A:
	if K == 0 {
		goto d
	}
	v = K
	aj = ai
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = v
	if v == 0 {
		goto d
	}
	base.MemoryCopy(m, l0+28, aj, v)
d:
	aA = Fn17522(m, b, l0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	ak = 24
	al = 0
	base.MemoryFill(m, l0+ak, al, int32(68))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 48
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 1652552819184
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(l0))) = -1167088121787636991
	aO = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+68)) = aT
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = al
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 704
	d = 6655295901103053916
	*(*int64)(unsafe.Add(a, uint32(l0)+76)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+84)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	am = 1
	Fn17520(m, l0, l0+28, am)
	a = m.M
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+84)) = o
	*(*int64)(unsafe.Add(a, uint32(l0)+76)) = o
	*(*int64)(unsafe.Add(a, uint32(l0)+68)) = o
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = o
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = ak
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = d
	an = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ao + 160
	if 4294967136 <= uint32(ao) {
		goto C
	}
	ap = an
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ap
	k = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if k == 0 {
		goto E
	}
	L = l0 + 28
	w = L + k
	if uint32(k+20) <= 63 {
		goto F
	}
	N = 64 - k
	if N != 0 {
		goto G
	}
H:
	Fn17520(m, l0, L, 1)
	a = m.M
	aq = 0
	base.MemoryFill(m, L, aq, int32(68))
	O = N + b
	x = k - 44
	ar = int32(uint32(x) >> 6)
	if ar == aq {
		goto I
	}
	Fn17520(m, l0, O, ar)
	a = m.M
	as = O + x&-64
	P = x & 63
J:
	if P == 0 {
		goto e
	}
	at = as
	y = P
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = y
	if y == 0 {
		goto e
	}
	base.MemoryCopy(m, l0+28, at, y)
e:
	Fn15844(m, b, 20)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	Q = 1
f:
	m.G0 = b + 80
	g = Q
a:
	m.G0 = q + 16
	return g
i:
	Fn14959(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	Fn14960(m, 8964095, 38, 8612664)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B
	Fn14961(m, 57, 252, 8908320, q)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	g = 0
	goto a
h:
	h = S
	T = A
	goto j
k:
	Y = W + 1
	goto l
m:
	t = 48
	ac = c
	goto s
n:
	aI = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(e))) = aN
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = ay + 48
	goto c
o:
	base.MemoryCopy(m, e, c, E)
	goto p
q:
	ab = F
	G = s
	goto r
t:
	af = ad + 1
	goto u
v:
	v = 40
	aj = b + 32
	goto B
w:
	n = 3906369333256140342
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(f))) = n
	az = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = az + 40
	goto d
x:
	base.MemoryFill(m, f, int32(54), I)
	goto y
z:
	ai = J
	K = u
	goto A
b:
	return 0
C:
	ap = an + am
	goto D
E:
	at = b
	y = 20
	goto K
F:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = aC
	aU = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(w))) = aV
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = aD + 20
	goto e
G:
	base.MemoryCopy(m, w, b, N)
	goto H
I:
	as = O
	P = x
	goto J
}
func Fn18600(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, ae, H, P, d, c, e, f, g, h, r, s, i, j, t, u int32
	var v, w, af, ag, ah, ai, Q, R, aj, K, ak, S, T, al, L, am int32
	var an, E, ao, ap, aq, x, y, z, A, k, l, B, C, n, o, p int32
	var q, U, V, F, G, I, J, N, O, W, ar, X, as, at, au, av int32
	var aw, Y, ax, Z, ay, az, aa, aA, aB, aC, aD, aE, ab, aF, ac, aG int32
	var aH, ad, aI, aJ, aK, aL, aM, aN, D int32
	b = 0
	ae = m.G0
	H = ae - 16
	m.G0 = H
	if l0 == b {
		goto m
	}
	if l1 == 0 {
		F = b
		G = b
		I = b
		J = b
		N = b
		O = b
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	if P == 0 {
		F = b
		G = b
		I = b
		J = b
		N = b
		O = b
		goto h
	}
	d = l1
	c = P
	e = b
	f = b
	g = b
	h = b
	r = b
	s = b
	i = b
	j = b
	t = b
	u = b
	v = b
	w = b
n:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch af - 100 {
	case 0:
		goto o
	default:
		x = e
		y = f
		z = g
		A = h
		k = r
		l = s
		B = i
		C = j
		n = t
		o = u
		p = v
		q = w
	case 5:
		goto p
	case 12:
		goto q
	case 15:
		goto r
	}
b:
	U = d + 20
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if V != 0 {
		d = U
		c = V
		e = x
		f = y
		g = z
		h = A
		r = k
		s = l
		i = B
		j = C
		t = n
		u = o
		v = p
		w = q
		goto n
	}
	F = k
	G = l
	I = n
	J = o
	N = p
	O = q
h:
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	if W == 0 {
		goto s
	}
	ar = *(*int32)(unsafe.Add(a, uint32(W)+4))
	X = ar
t:
	as = Fn17074(m, l0+4, N, O, X)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto u
	}
	if F == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn15843(m, au, av, 8984372, 206)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	Y = l0 + 12
	ax = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if ax == 0 {
		goto v
	}
	az = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if az == 0 {
		goto f
	}
	aa = 0
	aA = Fn15926(m, F, Y, aa, l0+16)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		D = aa
		goto c
	}
f:
	if G == 0 {
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn15843(m, aC, aD, 8984372, 206)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 0
	ab = l0 + 20
	aF = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if aF == 0 {
		goto w
	}
	aH = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if aH == 0 {
		goto g
	}
	ad = 0
	aI = Fn15926(m, G, ab, ad, l0+24)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		D = ad
		goto c
	}
g:
	if I == 0 {
		goto i
	}
	aK = Fn15907(m, I, l0+40)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK != 0 {
		goto i
	}
	D = 0
c:
	m.G0 = H + 16
	return D
m:
	D = 0
	goto c
d:
	Fn14959(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn14960(m, 8966847, E, 8612604)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = c
	Fn14961(m, 57, 252, 8908320, H)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	D = 0
	goto c
x:
	if f == 0 {
		x = e
		y = d
		z = g
		A = h
		k = r
		l = d
		B = i
		C = j
		n = t
		o = u
		p = v
		q = w
		goto b
	}
	E = 119
	goto d
e:
	x = e
	y = f
	z = g
	A = h
	k = r
	l = s
	B = i
	C = j
	n = t
	o = u
	p = v
	q = w
	goto b
r:
	an = Fn27948(m, 8473149, c+1)
	a = m.M
	if an == 0 {
		goto x
	}
	goto e
q:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	switch ak - 97 {
	case 0:
		goto y
	default:
		x = e
		y = f
		z = g
		A = h
		k = r
		l = s
		B = i
		C = j
		n = t
		o = u
		p = v
		q = w
		goto b
	case 17:
		goto z
	}
p:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	switch ah - 100 {
	case 0:
		goto A
	default:
		x = e
		y = f
		z = g
		A = h
		k = r
		l = s
		B = i
		C = j
		n = t
		o = u
		p = v
		q = w
		goto b
	case 16:
		goto B
	}
o:
	ag = Fn27948(m, 8445567, c+1)
	a = m.M
	if ag != 0 {
		goto e
	}
	if e == 0 {
		x = d
		y = f
		z = g
		A = h
		k = r
		l = s
		B = i
		C = j
		n = t
		o = u
		p = d
		q = w
		goto b
	}
	E = 52
	goto d
B:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if Q != 101 {
		goto C
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if R != 114 {
		goto D
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	K = aj
j:
	if K != 0 {
		goto e
	}
	if j == 0 {
		x = e
		y = f
		z = g
		A = h
		k = r
		l = s
		B = i
		C = d
		n = t
		o = d
		p = v
		q = w
		goto b
	}
	E = 80
	goto d
A:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if ai != 0 {
		goto e
	}
	if h == 0 {
		x = e
		y = f
		z = g
		A = d
		k = r
		l = s
		B = i
		C = j
		n = d
		o = u
		p = v
		q = w
		goto b
	}
	E = 69
	goto d
C:
	K = 101 - Q
	goto j
D:
	K = 114 - R
	goto j
z:
	am = Fn27948(m, 8549526, c+2)
	a = m.M
	if am != 0 {
		goto e
	}
	if g == 0 {
		x = e
		y = f
		z = d
		A = h
		k = r
		l = s
		B = i
		C = j
		n = t
		o = u
		p = v
		q = d
		goto b
	}
	E = 107
	goto d
y:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if S != 115 {
		goto E
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if T != 115 {
		goto F
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	L = al
k:
	if L != 0 {
		goto e
	}
	if i == 0 {
		x = e
		y = f
		z = g
		A = h
		k = d
		l = s
		B = d
		C = j
		n = t
		o = u
		p = v
		q = w
		goto b
	}
	E = 96
	goto d
E:
	L = 115 - S
	goto k
F:
	L = 115 - T
	goto k
a:
	return 0
s:
	X = 0
	goto t
u:
	D = 0
	goto c
v:
	Z = Fn15838(m, 1, 8984372, 211)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z
	if Z != 0 {
		goto f
	}
	D = 0
	goto c
w:
	ac = Fn15838(m, 1, 8984372, 211)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	if ac != 0 {
		goto g
	}
	D = 0
	goto c
i:
	if J != 0 {
		goto G
	}
l:
	D = 1
	goto c
G:
	aM = Fn15918(m, J, l0+32)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		D = 0
		goto c
	}
	goto l
	goto l
}
func Fn20255(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var L, bU, b, N, au, av, bV, O, P, bW, bX, bY, aw, bZ, Q, ax int32
	var b0, b1, b2, ay, b3, b4, b5, b6, az, aA, b7, R, S, aB, b8, b9 int32
	var ca, T, aC, aD, U, V, aE, p, aF, aG, cb, cc, cd, s, aH, ce int32
	var W, e, cf, aI, aJ, cg, C, aK, aL, aM, k, X, aN, Y, aO, aP int32
	var t, aQ, D, aR, Z, aS, aT, aa, E, aU, aV, aW, aX, aY, aZ, ch int32
	var a0, l, a1, ab, ac, F, ci, a2, q, u, ad, ae, a3, cj, g, G int32
	var a4, a5, a6, n, af, a7, ag, a8, a9, v, ba, H, bb, ah, bc, bd int32
	var ai, I, be, bf, bg, bh, bi, bj, ck, bk, i, aj, w, bl, bm, ak int32
	var bn, bo, al, cl, bp, o, bq, am, cm, br, cn, c, d, bs, co, cp int32
	var cq, cr, cs, ct, cu, cv, cw, cx, an, cy, bt, cz, cA, cB, bu, bv int32
	var bw, bx, cC, ao, cD, cE, ap, aq, cF, cG, by, cH, cI, bz, cJ, x int32
	var cK, bA, bB, j, f, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, bC int32
	var cV, bD, y, z, bE, bF, r, bG, cW, cX, h, cY int32
	var bH, ar, J, A, bI, B, bJ, bK, K, bL, cZ, c0, c1, c2, c3, c4 int64
	var c5, bM, c6, bN, c7, c8, bO, c9, da, bP, db, bQ, bR, as, at, bS int64
	var bT int64
	_, _ = cP, cR
	L = 0
	bH = 0
	bU = m.G0
	b = bU - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 1
	N = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+52)))
	if N == L {
		goto o
	}
	au = 64
	if uint32(au) <= uint32(N) {
		goto p
	}
	av = N
q:
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = bV
	ar = bH
	J = bH
r:
	P = int32(*(*int16)(unsafe.Add(a, uint32(O))))
	if P != -2 {
		goto s
	}
t:
	A = int64(1)<<(uint(ar)%64) | J
k:
	bI = ar + 1
	if base.I64_extend_i32_u(av) != bI {
		O = O + 2
		ar = bI
		J = A
		goto r
	}
	aw = 0
	if A == 0 {
		h = aw
		goto b
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bZ != 0 {
		h = aw
		goto b
	}
	Q = 0
	ax = L
u:
	b0 = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+50)) = uint16(b0)
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	b2 = b1 & 241
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(b2)
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+70)))
	if ay != 0 {
		goto v
	}
w:
	b5 = Fn20270(m, l0)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	R = b5
	S = az
	aB = base.B2i32(az == 0)
x:
	if aB != 0 {
		goto y
	}
z:
	if R == 101 {
		goto A
	}
	T = R
	aC = 20
	aD = S
B:
	if aD&255 != 0 {
		h = T
		goto b
	}
	U = T
	V = aC
C:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if U != 0 {
		y = U
		z = aE
		goto g
	}
	p = aE
	aF = 0
D:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	aG = *(*int32)(unsafe.Add(a, uint32(l2)))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+4)))
	*(*uint8)(unsafe.Add(a, uint32(b)+66)) = uint8(cb)
	cc = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cc
	Fn20012(m, l0)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if s < 0 {
		goto E
	}
	W = s + 5
	e = Fn19863(m, base.I64_extend_i32_u(W))
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if e != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	h = 7
b:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l3))) = cY
	m.G0 = b + 96
	return h
o:
	h = L
	goto b
p:
	av = au
	goto q
s:
	if P < 0 {
		A = J
		goto k
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(bX+P*12)+10)))
	if bY&32 == 0 {
		A = J
		goto k
	}
	goto t
G:
	aA = 1
	b7 = ay - aA
	*(*uint16)(unsafe.Add(a, uint32(l0)+70)) = uint16(b7)
	R = 0
	S = ax
	aB = aA
	goto x
v:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+8)))
	if b4 != 0 {
		goto G
	}
	goto w
a:
	return 0
y:
	if uint32(Q) < 9 {
		Q = Q + 1
		ax = S
		goto u
	}
	goto z
A:
	b8 = Fn20011(m, l0, b+44)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	T = b8
	aC = -1
	aD = ca
	goto B
H:
	h = bG
	goto b
l:
	if l4 != 0 {
		h = r
		goto b
	}
	if V < 0 {
		h = r
		goto b
	}
	if r != 0 {
		h = r
		goto b
	}
	if bF == 0 {
		h = r
		goto b
	}
	bG = Fn20011(m, l0, b+44)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if cX == 0 {
		U = bG
		V = -1
		goto C
	}
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	bF = f
	r = 0
	goto l
g:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z
	if y != 101 {
		goto J
	}
	bE = 0
K:
	bF = z
	r = bE
	goto l
E:
	*(*int32)(unsafe.Add(a, uint32(b))) = 8645452
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 93335
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8971073
	aH = 11
	Fn19851(m, aH, 9005116, b)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	h = aH
	goto b
d:
	cL = *(*int32)(unsafe.Add(a, _consts[130]))
	if cL != 0 {
		goto L
	}
M:
	cT = *(*int32)(unsafe.Add(a, _consts[131]))
	m.T0[cT].(func(*base.Module, int32))(m, e)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	if j != 0 {
		y = j
		z = f
		goto g
	}
	if f == 0 {
		y = j
		z = f
		goto g
	}
	bC = Fn20010(m, l0)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	if bC != 0 {
		y = bC
		z = f
		goto g
	}
	bD = aF + 1
	if V != bD {
		p = f
		aF = bD
		goto D
	}
	goto I
i:
	ci = *(*int32)(unsafe.Add(a, uint32(l2)))
	bK = int64(*(*uint16)(unsafe.Add(a, uint32(ci)+8)))
	if bK == 0 {
		goto N
	}
	q = ac
	K = 0
	u = F
	ad = 20
	ae = 0
O:
	if uint32(F) <= uint32(q) {
		goto P
	}
	g = q + e
	G = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	if 0 <= G {
		goto Q
	}
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(g)+1)))
	a5 = a4 & 255
	if 0 <= a4 {
		goto R
	}
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(g)+2)))
	if 0 <= a6 {
		goto S
	}
	n = b + 88
	af = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	a7 = base.I32_extend8_s(af)
	if 0 <= a7 {
		goto T
	}
	ag = int32(*(*int8)(unsafe.Add(a, uint32(g)+1)))
	if 0 <= ag {
		goto U
	}
	a8 = ag & 255
	a9 = int32(*(*int8)(unsafe.Add(a, uint32(g)+2)))
	v = (a9&127 | af<<14) & 2080895
	if 0 <= a9 {
		goto V
	}
	ba = int32(*(*int8)(unsafe.Add(a, uint32(g)+3)))
	H = (ba&127 | a8<<14) & 2080895
	if 0 <= ba {
		goto W
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	ah = bb | v<<14
	bc = base.I32_extend8_s(bb)
	if 0 <= bc {
		goto X
	}
	bd = int32(*(*int8)(unsafe.Add(a, uint32(g)+5)))
	ai = bd&255 | H<<14
	I = H | v<<7
	if 0 <= bd {
		goto Y
	}
	be = int32(*(*int8)(unsafe.Add(a, uint32(g)+6)))
	bf = be&255 | ah<<14
	if 0 <= be {
		goto Z
	}
	bh = int32(*(*int8)(unsafe.Add(a, uint32(g)+7)))
	bi = bh&255 | ai<<14
	bj = bf & 2080895
	if 0 <= bh {
		goto aa
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	bk = 15
	*(*int64)(unsafe.Add(a, uint32(n))) = base.I64_extend_i32_u(bi<<8&532709120|(ck|bj<<(uint(bk)%32))) | base.I64_extend_i32_u(int32(uint32(bc)>>3)&bk|I<<4)<<32
	i = 9
e:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if 4294967296 <= uint64(bL) {
		goto ab
	}
	aj = i
	w = base.I32_wrap_i64(bL)
m:
	bl = q + aj
	if uint32(w) < 128 {
		bo = bl
		al = w
		goto n
	}
	bm = bl
	ak = w
ac:
	bn = 1
	bp = bm
	o = ak
	bq = bn
	am = int32(uint32(ak-12) >> (uint(bn) % 32))
ad:
	cm = base.B2i32(uint32(am+u) <= uint32(s))
	if cm == 0 {
		goto ae
	}
	c = e + u
	d = b + 48
	switch o {
	case 0, 11:
		goto af
	case 1:
		goto ag
	case 2:
		goto ah
	case 3:
		goto ai
	case 4:
		goto aj
	case 5:
		goto ak
	case 6, 7:
		goto al
	case 8, 9:
		goto am
	case 10:
		goto an
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
	ao = 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = int32(uint32(o-12) >> (uint(ao) % 32))
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(o&ao<<(uint(ao)%32))+uint32(_consts[132]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(cD)
c:
	cE = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ap = cE + ae
	if 63 < uint64(K) {
		goto h
	}
	if int64(uint64(A)>>(uint(K)%64))&1 == 0 {
		goto h
	}
	aq = 0
	if l4 == aq {
		x = aq
		goto j
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(ap+16))))
	if cF&8 == 0 {
		goto h
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if cG&8 == 0 {
		goto h
	}
	as = *(*int64)(unsafe.Add(a, uint32(ap)))
	at = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if uint64(at) < uint64(as) {
		goto ao
	}
	bS = at - as
ap:
	if uint64(bS) < 3 {
		x = aq
		goto j
	}
h:
	by = 0
	cH = *(*int32)(unsafe.Add(a, uint32(l2)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH+ad)))
	bz = Fn20247(m, b+48, ap, cI)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if bz != 0 {
		j = by
		f = bz
		goto d
	}
	x = by
j:
	if bq != 0 {
		goto aq
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[133]))))
	bA = cK
ar:
	bB = 0
	bT = K + 1
	if uint64(bK) <= uint64(bT) {
		j = x
		f = bB
		goto d
	}
	if uint32(am+u) <= uint32(s) {
		q = bp
		K = bT
		u = bA + u
		ad = ad + 4
		ae = ae + 40
		goto O
	}
	j = x
	f = bB
	goto d
F:
	if W != 0 {
		goto as
	}
at:
	aI = 0
	aJ = Fn20070(m, l0, aI, s, e, aI)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if aJ != 0 {
		j = aJ
		f = p
		goto d
	}
	C = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if 0 <= C {
		goto au
	}
	aK = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	aL = aK & 255
	if 0 <= aK {
		goto av
	}
	aM = int32(*(*int8)(unsafe.Add(a, uint32(e)+2)))
	if 0 <= aM {
		goto aw
	}
	k = b + 88
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	aN = base.I32_extend8_s(X)
	if 0 <= aN {
		goto ax
	}
	Y = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	if 0 <= Y {
		goto ay
	}
	aO = Y & 255
	aP = int32(*(*int8)(unsafe.Add(a, uint32(e)+2)))
	t = (aP&127 | X<<14) & 2080895
	if 0 <= aP {
		goto az
	}
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(e)+3)))
	D = (aQ&127 | aO<<14) & 2080895
	if 0 <= aQ {
		goto aA
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	Z = aR | t<<14
	aS = base.I32_extend8_s(aR)
	if 0 <= aS {
		goto aB
	}
	aT = int32(*(*int8)(unsafe.Add(a, uint32(e)+5)))
	aa = aT&255 | D<<14
	E = D | t<<7
	if 0 <= aT {
		goto aC
	}
	aU = int32(*(*int8)(unsafe.Add(a, uint32(e)+6)))
	aV = aU&255 | Z<<14
	if 0 <= aU {
		goto aD
	}
	aX = int32(*(*int8)(unsafe.Add(a, uint32(e)+7)))
	aY = aX&255 | aa<<14
	aZ = aV & 2080895
	if 0 <= aX {
		goto aE
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	a0 = 15
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(aY<<8&532709120|(ch|aZ<<(uint(a0)%32))) | base.I64_extend_i32_u(int32(uint32(aS)>>3)&a0|E<<4)<<32
	l = 9
f:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if 4294967296 <= uint64(bJ) {
		goto aF
	}
	a1 = l
	ab = base.I32_wrap_i64(bJ)
aG:
	if uint32(ab) <= 98307 {
		ac = a1
		F = ab
		goto i
	}
	j = 11
	f = p
	goto d
as:
	base.MemoryFill(m, e, int32(0), W)
	goto at
au:
	ac = 1
	F = C
	goto i
av:
	ac = 2
	F = C&127<<7 | aL
	goto i
aF:
	j = 11
	f = p
	goto d
aw:
	a1 = 3
	ab = aL<<7&16256 | C&127<<14 | aM
	goto aG
ax:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(X)
	l = 1
	goto f
ay:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(Y)&255 | base.I64_extend_i32_u(aN)&127<<7
	l = 2
	goto f
az:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(t | aO<<7&16256)
	l = 3
	goto f
aA:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(D | t<<7)
	l = 4
	goto f
aB:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(Z|D<<7) | base.I64_extend_i32_u(int32(uint32(t)>>18))<<32
	l = 5
	goto f
aC:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(aa|Z<<7&266354560) | base.I64_extend_i32_u(int32(uint32(E)>>18))<<32
	l = 6
	goto f
aD:
	aW = 7
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(aV&-266354561|aa<<(uint(aW)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(E)>>11))<<32
	l = aW
	goto f
aE:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(aY&-266354561|aZ<<7) | base.I64_extend_i32_u(int32(uint32(E)>>4))<<32
	l = 8
	goto f
N:
	a2 = 0
	j = a2
	f = a2
	goto d
P:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 93366
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8645452
	a3 = 11
	Fn19851(m, a3, 9005116, b+32)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	j = a3
	f = 0
	goto d
n:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[133]))))
	bp = bo
	o = al
	bq = 0
	am = cl
	goto ad
Q:
	bo = q + 1
	al = G
	goto n
ab:
	bm = q + i
	ak = -1
	goto ac
R:
	aj = 2
	w = G&127<<7 | a5
	goto m
S:
	aj = 3
	w = a5<<7&16256 | G&127<<14 | a6
	goto m
T:
	*(*int64)(unsafe.Add(a, uint32(n))) = base.I64_extend_i32_u(af)
	i = 1
	goto e
U:
	*(*int64)(unsafe.Add(a, uint32(n))) = base.I64_extend_i32_u(ag)&255 | base.I64_extend_i32_u(a7)&127<<7
	i = 2
	goto e
V:
	*(*int64)(unsafe.Add(a, uint32(n))) = base.I64_extend_i32_u(v | a8<<7&16256)
	i = 3
	goto e
W:
	*(*int64)(unsafe.Add(a, uint32(n))) = base.I64_extend_i32_u(H | v<<7)
	i = 4
	goto e
X:
	*(*int64)(unsafe.Add(a, uint32(n))) = base.I64_extend_i32_u(ah|H<<7) | base.I64_extend_i32_u(int32(uint32(v)>>18))<<32
	i = 5
	goto e
Y:
	*(*int64)(unsafe.Add(a, uint32(n))) = base.I64_extend_i32_u(ai|ah<<7&266354560) | base.I64_extend_i32_u(int32(uint32(I)>>18))<<32
	i = 6
	goto e
Z:
	bg = 7
	*(*int64)(unsafe.Add(a, uint32(n))) = base.I64_extend_i32_u(bf&-266354561|ai<<(uint(bg)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(I)>>11))<<32
	i = bg
	goto e
aa:
	*(*int64)(unsafe.Add(a, uint32(n))) = base.I64_extend_i32_u(bi&-266354561|bj<<7) | base.I64_extend_i32_u(int32(uint32(I)>>4))<<32
	i = 8
	goto e
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93372
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8645452
	br = 11
	Fn19851(m, br, 9005116, b+16)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	x = br
	goto j
am:
	cC = 4
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(cC)
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(o - 8)
	goto c
al:
	c4 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	c5 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	bM = 16
	c6 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	bN = 24
	c7 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	c8 = int64(*(*uint8)(unsafe.Add(a, uint32(c))))
	bO = c7<<(uint(bM)%64) | c8<<(uint(bN)%64)
	c9 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	da = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	bP = 8
	db = int64(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	bQ = c4 | (c5<<(uint(bM)%64) | c6<<(uint(bN)%64) | (bO|(c9|da<<(uint(bP)%64)))<<32) | db<<(uint(bP)%64)
	if o != 6 {
		goto aH
	}
	bx = 4
aI:
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(bx)
	*(*int64)(unsafe.Add(a, uint32(d))) = bQ
	goto c
ak:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	cA = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	c0 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	c1 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	c2 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	c3 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	cB = 4
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(cB)
	*(*int64)(unsafe.Add(a, uint32(d))) = c0 | (c2<<16 | c3<<24 | c1<<8) | base.I64_extend_i32_u(cz|cA<<8)<<32
	goto c
aj:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	cy = 4
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(cy)
	bt = 8
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_s(int32(uint32((an^base.I32_rotr(an, int32(16)))&-16711936)>>(uint(bt)%32)) ^ base.I32_rotr(an, bt))
	goto c
ai:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	cw = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	cx = 4
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(cx)
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_s(cu | (cv<<8 | cw<<16))
	goto c
ah:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	cs = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	ct = 4
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(ct)
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_s(cr | cs<<8)
	goto c
ag:
	cZ = int64(*(*int8)(unsafe.Add(a, uint32(c))))
	cq = 4
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(cq)
	*(*int64)(unsafe.Add(a, uint32(d))) = cZ
	goto c
af:
	cp = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(cp)
	goto c
an:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bs
	co = 1025
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(co)
	*(*int32)(unsafe.Add(a, uint32(d))) = bs
	goto c
aH:
	bu = 8
	if bQ&4503599627370495 != 0 {
		goto aJ
	}
	bv = bu
aK:
	bR = 2146435072
	if bO&bR != bR {
		goto aL
	}
	bw = bv
aM:
	bx = bw
	goto aI
aJ:
	bv = 1
	goto aK
aL:
	bw = bu
	goto aM
ao:
	bS = as - at
	goto ap
aq:
	bA = int32(uint32(o-12) >> 1)
	goto ar
L:
	cM = *(*int32)(unsafe.Add(a, _consts[134]))
	cN = m.T0[cM].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	cP = 25702016
	cQ = *(*int32)(unsafe.Add(a, _consts[135]))
	*(*int32)(unsafe.Add(a, _consts[135])) = cQ - cN
	cR = 25702052
	cS = *(*int32)(unsafe.Add(a, _consts[136]))
	*(*int32)(unsafe.Add(a, _consts[136])) = cS - 1
	goto M
J:
	bE = y
	goto K
}
func Fn20426(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var K, L, aD, d, b, e, aE, N, O, aF, aG, P, aH, aI, B, aJ int32
	var aK, C, aL, j, Q, aM, R, D, S, T, aN, U, g, E, F, aO int32
	var aP, aQ, aR, c, V, aS, k, f, aT, aU, W, aV, aW, X, G, aX int32
	var l, n, o, Y, Z, aY, aa, ab, ac, aZ, a0, ad, p, H, a1, q int32
	var a2, r, I, ae, af, a3, ag, s, a4, ah, ai, a5, a6, aj, a7, a8 int32
	var ak, a9, al, t, u, ba, v, w, bb, am, x, bc, an, ao, bd, ap int32
	var be, bf, bg, bh, y, bi, bj, bk, bl, bm, aq, bn, ar, bo, as, at int32
	var h, bp, au, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC int32
	var bD, bE, bF, bG, bH, z, J, A, av, aw, ax, bI, ay int32
	var az, aA, aB, aC, i int64
	_, _ = bB, bD
	K = l4
	L = 0
	aD = m.G0
	d = aD - 32
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if e == L {
		goto b
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+220)))
	if aE == 1 {
		goto b
	}
	if l1 == 0 {
		goto n
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l3 == 0 {
		C = B
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aJ == B {
		j = B
		goto h
	}
	Fn19917(m, l0, 8837241, 0)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
o:
	Fn20066(m, b, l1)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	z = l3
	J = b
	A = d
i:
	if z == 0 {
		ay = A
		goto p
	}
	av = z
	aw = J
	ax = A
q:
	Fn20066(m, aw, av)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	ay = ax
p:
	m.G0 = ay + 32
	return
b:
	if l1 == 0 {
		z = l3
		J = b
		A = d
		goto i
	}
	goto o
d:
	if b != 0 {
		goto r
	}
	aQ = Fn19863(m, i)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	c = aQ
s:
	if c == 0 {
		goto b
	}
	V = base.I32_wrap_i64(i)
	if V != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	aS = *(*int32)(unsafe.Add(a, uint32(e)+48))
	k = c + 36
	f = k + g<<3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aS
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+220)))
	if 2 <= uint32(aT) {
		goto v
	}
w:
	W = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if W != 0 {
		goto x
	}
y:
	aW = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(f+aW))) = uint8(X)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	aX = int32(*(*int8)(unsafe.Add(a, uint32(G)+uint32(_consts[137]))))
	if aX < X {
		goto z
	}
A:
	a0 = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	if l1 != 0 {
		goto B
	}
	a7 = int32(*(*int16)(unsafe.Add(a, uint32(e)+34)))
	*(*int32)(unsafe.Add(a, uint32(k))) = a7 - 1
j:
	if base.B2i32(0 < g)&F != 0 {
		goto C
	}
D:
	*(*uint8)(unsafe.Add(a, uint32(c)+25)) = uint8(K)
	be = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(be)
	bf = int32(uint32(K) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(c)+26)) = uint8(bf)
	bg = *(*int32)(unsafe.Add(a, uint32(e)+60))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = Fn20100(m, bg+56, bh, c)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if c == y {
		goto E
	}
	if y != 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = c
	goto b
h:
	Q = l2 + 4
	aM = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	az = base.I64_extend_i32_u(aM + j<<3 + 37)
	R = *(*int32)(unsafe.Add(a, uint32(l3)))
	if R <= 0 {
		g = j
		E = Q
		i = az
		F = 1
		goto d
	}
	D = l3 + 12
	S = R
	aA = az
H:
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if T != 0 {
		goto I
	}
	aB = 1
J:
	aC = aA + aB
	U = S - 1
	if U != 0 {
		D = D + 16
		S = U
		aA = aC
		goto H
	}
	g = j
	E = Q
	i = aC
	F = 1
	goto d
g:
	aL = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	g = C
	E = l2 + 4
	i = base.I64_extend_i32_u(aL + C<<3 + 37)
	F = 0
	goto d
n:
	N = 1
	O = int32(*(*int16)(unsafe.Add(a, uint32(e)+34)))
	if O <= 0 {
		z = l3
		J = b
		A = d
		goto i
	}
	if l3 == 0 {
		C = N
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aF == 1 {
		j = N
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	P = 12
	aH = *(*int32)(unsafe.Add(a, uint32(aG+O*P-P)))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aH
	Fn19917(m, l0, 9029896, d+16)
	a = m.M
	aI = m.ExcPending
	if aI == 0 {
		av = l3
		aw = b
		ax = d
		goto q
	}
a:
	return
I:
	aN = Fn27955(m, T)
	a = m.M
	aB = base.I64_extend_i32_u(aN&1073741823 + 1)
	goto J
r:
	aO = Fn19876(m, b, i)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	c = aO
	goto s
t:
	base.MemoryFill(m, c, int32(0), V)
	goto u
v:
	Fn20439(m, l0, f, l2)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto w
x:
	aV = *(*int32)(unsafe.Add(a, uint32(l2)))
	base.MemoryCopy(m, f, aV, W)
	goto y
z:
	if G == 91 {
		goto K
	}
	l = G
L:
	n = 1
	o = f
M:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(n+f))))
	if l == Y {
		goto N
	}
	aa = n
	ab = Y
O:
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(ab)
	ac = 1
	n = aa + ac
	o = o + ac
	goto M
K:
	l = 93
	goto L
P:
	aZ = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(aZ)
	goto A
N:
	Z = n + 1
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(f+Z))))
	if aY != l {
		goto P
	}
	aa = Z
	ab = l
	goto O
k:
	bx = *(*int32)(unsafe.Add(a, _consts[130]))
	if bx != 0 {
		goto Q
	}
R:
	bF = *(*int32)(unsafe.Add(a, _consts[131]))
	m.T0[bF].(func(*base.Module, int32))(m, c)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto b
c:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(bq) <= uint32(c) {
		goto l
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(br) <= uint32(c) {
		goto S
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if uint32(c) < uint32(bt) {
		goto l
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(c))) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = c
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	Fn19917(m, l0, 8649180, d)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if b == 0 {
		goto k
	}
	goto c
T:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ak = a8
	goto m
B:
	if g <= 0 {
		goto j
	}
	ad = int32(*(*int16)(unsafe.Add(a, uint32(e)+34)))
	p = L
U:
	if ad <= 0 {
		goto T
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1+p<<4)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	q = 0
V:
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+q*12)))
	r = 0
W:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(r+a2))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(H+r))))
	if I == ae {
		goto X
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[138]))))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[138]))))
	if a5 != a6 {
		goto Y
	}
Z:
	r = r + 1
	goto W
aa:
	ak = H
	goto m
Y:
	aj = q + 1
	if aj != ad {
		q = aj
		goto V
	}
	goto aa
X:
	if I != 0 {
		goto Z
	}
	af = k + p<<3
	*(*int32)(unsafe.Add(a, uint32(af))) = q
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+220)))
	if uint32(a3) < 2 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	if ag == 0 {
		goto e
	}
	s = ag
ab:
	a4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if H == a4 {
		goto ac
	}
	ah = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if ah != 0 {
		s = ah
		goto ab
	}
e:
	ai = p + 1
	if ai != g {
		p = ai
		goto U
	}
	goto j
ac:
	*(*int32)(unsafe.Add(a, uint32(s))) = af
	goto e
C:
	al = f + a0
	t = 0
ad:
	u = *(*int32)(unsafe.Add(a, uint32(l3+t<<4)+12))
	if u != 0 {
		goto ae
	}
	v = 0
af:
	w = al + 1
	*(*int32)(unsafe.Add(a, uint32(k+t<<3)+4)) = w
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+220)))
	if uint32(bb) < 2 {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	if am == 0 {
		goto f
	}
	x = am
ag:
	bc = *(*int32)(unsafe.Add(a, uint32(x)))
	if u == bc {
		goto ah
	}
	an = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if an != 0 {
		x = an
		goto ag
	}
f:
	if v != 0 {
		goto ai
	}
aj:
	ao = v + w
	bd = 0
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(bd)
	ap = t + 1
	if ap != g {
		al = ao
		t = ap
		goto ad
	}
	goto D
ae:
	ba = Fn27955(m, u)
	a = m.M
	v = ba & 1073741823
	goto af
ah:
	*(*int32)(unsafe.Add(a, uint32(x))) = w
	goto f
ai:
	base.MemoryCopy(m, w, u, v)
	goto aj
E:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if bj != 0 {
		goto c
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if bk != 0 {
		goto c
	}
	bl = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+87)) = uint8(bl)
	bm = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if 0 < bm {
		goto ak
	}
al:
	aq = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+308)) = uint16(aq)
	bn = *(*int32)(unsafe.Add(a, uint32(b)+304))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bn + 1
	ar = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if ar == aq {
		goto c
	}
	Fn19917(m, ar, 8397341, 0)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = 7
	at = *(*int32)(unsafe.Add(a, uint32(as)+168))
	if at == 0 {
		goto c
	}
	h = at
am:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 7
	bp = *(*int32)(unsafe.Add(a, uint32(h)+40))
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = bp + 1
	au = *(*int32)(unsafe.Add(a, uint32(h)+168))
	if au != 0 {
		h = au
		goto am
	}
	goto c
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 1
	goto al
F:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = c
	goto G
l:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if bv == 0 {
		goto k
	}
	Fn19856(m, b, c)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto b
S:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = c
	goto b
Q:
	by = *(*int32)(unsafe.Add(a, _consts[134]))
	bz = m.T0[by].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = 25702016
	bC = *(*int32)(unsafe.Add(a, _consts[135]))
	*(*int32)(unsafe.Add(a, _consts[135])) = bC - bz
	bD = 25702052
	bE = *(*int32)(unsafe.Add(a, _consts[136]))
	*(*int32)(unsafe.Add(a, _consts[136])) = bE - 1
	goto R
}
func Fn20461(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, L, b, N, q, O, P, r, Q, R, s, e, h, S, c, T int32
	var t, U, u, V, W, i, v, j, d, w, X, Y, Z, aa, ab, x int32
	var k, y, l, z, ac, ad, ae, A, B, C, n, D, af, E, F, o int32
	var G, ag, ah, ai, H, I, aj, p, ak, al, am, J, g, f, an int32
	K = m.G0
	m.G0 = K - 32
	L = m.G0
	if L < 0 {
		goto j
	}
	b = l1
k:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = m.T0[N].(func(*base.Module, int32, int32) int32)(m, l0, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if q != 0 {
		goto l
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if P&129 != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if r == 0 {
		goto f
	}
	Q = Fn20461(m, l0, r)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto f
	}
	f = 2
c:
	an = m.G0
	m.G0 = an + 32
	return f
j:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	f = g
	goto c
b:
	g = 0
	goto d
m:
	e = *(*int32)(unsafe.Add(a, uint32(b)+20))
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if h&4096 != 0 {
		goto n
	}
	if e == 0 {
		p = h
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if F <= 0 {
		p = h
		goto g
	}
	o = e + 8
	G = F + 1
o:
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	ah = Fn20659(m, l0, ag)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto p
	}
	H = 1
	I = G - H
	if H < I {
		o = o + 16
		G = I
		goto o
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	p = aj
g:
	if p&16777216 == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+44))
	al = Fn20661(m, l0, ak, 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		goto b
	}
	f = 2
	goto c
a:
	return 0
l:
	f = q & 2
	goto c
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if s != 0 {
		b = s
		goto k
	}
	goto m
q:
	J = 2
	if t&J != 0 {
		g = J
		goto d
	}
	goto b
n:
	if e == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if S == 0 {
		goto b
	}
	c = e
r:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = m.T0[T].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if t != 0 {
		goto q
	}
	u = 2
	V = Fn20660(m, l0, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		g = u
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if i == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	if v <= 0 {
		goto h
	}
	j = v
	d = i + 8
s:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(d)+13)))
	if w&4 != 0 {
		goto t
	}
	x = w
u:
	if x&8 == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if k == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	if y <= 0 {
		goto e
	}
	l = k + 8
	z = y + 1
v:
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	ad = Fn20659(m, l0, ac)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		n = 2
		goto i
	}
	A = 1
	B = z - A
	if A < B {
		l = l + 16
		z = B
		goto v
	}
e:
	C = 1
	if C < j {
		j = j - C
		d = d + 48
		goto s
	}
h:
	n = 0
i:
	if n != 0 {
		g = u
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if D != 0 {
		goto w
	}
x:
	E = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if E != 0 {
		c = E
		goto r
	}
	goto b
t:
	X = *(*int32)(unsafe.Add(a, uint32(d)+44))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = Fn20504(m, l0, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		n = 2
		goto i
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(d)+13)))
	x = ab
	goto u
w:
	m.T0[D].(func(*base.Module, int32, int32))(m, l0, c)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto x
p:
	f = 2
	goto c
}
func Fn20466(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aj, b, c, ak, al, w, am, x, an, ao, y, z, ap, l, A, n int32
	var o, aq, ar, as, B, at, C, au, av, aw, ax, p, ay, az, aA, D int32
	var E, aB, F, aC, aD, aE, aF, q, aG, aH, aI, G, aJ, aK, d, aL int32
	var aM, f, aN, aO, H, I, J, aP, K, aQ, aR, aS, r, aT, aU, aV int32
	var L, N, aW, aX, g, aY, aZ, h, a0, a1, O, P, Q, a2, R, a3 int32
	var a4, a5, s, a6, a7, a8, S, a9, ba, bb, bc, T, t, U, bd, be int32
	var bf, V, bg, u, bh, W, X, bi, Y, bj, bk, bl, bm, bn, bo, bp int32
	var e, Z, aa, ab, ac, i, bq, br, bs, ad, ae, af, bt, ag, v, bu int32
	var ah, bv, bw, bx, j, ai, by, bz, bA, bB int32
	var k int64
	_, _, _, _ = aE, aR, a4, bv
	aj = m.G0
	b = aj - 112
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+181)))
	if ak != 0 {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+16))
	w = *(*int32)(unsafe.Add(a, uint32(al)+12))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(w)+77)))
	*(*uint8)(unsafe.Add(a, uint32(c)+84)) = uint8(am)
	x = l0 + 4
	an = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(w)+78)))
	if ao&1 == 0 {
		goto l
	}
m:
	l = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if 2 <= l {
		goto n
	}
o:
	if an&1 == 0 {
		goto p
	}
q:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+95)))
	if av == 0 {
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aw | 16
e:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if ax != 0 {
		goto b
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	p = 0
	if l4 == p {
		d = p
		goto f
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	if ay != 60 {
		goto r
	}
	aD = 118
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(aD)
	d = p
f:
	if l5 == 0 {
		g = d
		goto g
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l5))))
	if aL == 60 {
		goto s
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+228))
	aO = *(*int32)(unsafe.Add(a, uint32(l5)+24))
	H = aN + aO
	*(*int32)(unsafe.Add(a, uint32(f)+228)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 14108
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d & -134254609
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
	if d&524288 != 0 {
		goto t
	}
	J = 14107
u:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b + 48
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	K = *(*int32)(unsafe.Add(a, uint32(aP)+132))
	if K < H {
		goto v
	}
	aR = Fn20461(m, b+84, l5)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aT = *(*int32)(unsafe.Add(a, uint32(r)+228))
	aU = *(*int32)(unsafe.Add(a, uint32(l5)+24))
	*(*int32)(unsafe.Add(a, uint32(r)+228)) = aT - aU
	aV = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	L = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = aV | L&32784
	N = L | d&134254608
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	aW = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if 0 < aW {
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(r)+40))
	if 0 < aX {
		goto b
	}
	g = N
g:
	if l6 == 0 {
		goto h
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l6))))
	if aY == 60 {
		goto w
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+48))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+228))
	a1 = *(*int32)(unsafe.Add(a, uint32(l6)+24))
	O = a0 + a1
	*(*int32)(unsafe.Add(a, uint32(h)+228)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 14108
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g & -134254609
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = P
	if g&524288 != 0 {
		goto x
	}
	Q = 14107
y:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b + 48
	a2 = *(*int32)(unsafe.Add(a, uint32(h)))
	R = *(*int32)(unsafe.Add(a, uint32(a2)+132))
	if R < O {
		goto z
	}
	a4 = Fn20461(m, b+84, l6)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+84))
	a6 = *(*int32)(unsafe.Add(a, uint32(s)+228))
	a7 = *(*int32)(unsafe.Add(a, uint32(l6)+24))
	*(*int32)(unsafe.Add(a, uint32(s)+228)) = a6 - a7
	a8 = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	S = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = a8 | S&32784
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S | g&134254608
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if 0 < a9 {
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(s)+40))
	if 0 < ba {
		goto b
	}
h:
	if l3 == 0 {
		goto c
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if bb == 118 {
		goto A
	}
	T = 0
B:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = *(*int32)(unsafe.Add(a, uint32(t)+364))
	if U == 0 {
		goto c
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(t)+181)))
	if bd != 0 {
		goto c
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+220)))
	if be != 0 {
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(t)+368))
	V = 0
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	u = m.T0[U].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, bf, l1, T, V, V, bg)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if u == 1 {
		goto C
	}
	if u&-3 == 0 {
		goto D
	}
	W = 1
	X = 8651362
E:
	Fn19917(m, l0, X, 0)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = W
b:
	if l4 == 0 {
		goto F
	}
d:
	Fn19857(m, c, l4)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
F:
	if l5 != 0 {
		goto G
	}
H:
	if l6 != 0 {
		goto I
	}
i:
	m.G0 = b + 112
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ai
	by = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = by + 1
	goto b
l:
	y = 0
	z = Fn20054(m, c, y, x, y)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if z != 0 {
		ai = z
		goto j
	}
	goto m
a:
	return
n:
	A = 4
	n = l<<(uint(A)%32) - A
	o = l + 1
J:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+n)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+78)))
	if as&1 == 0 {
		goto K
	}
L:
	C = o - 1
	if 2 < uint32(C) {
		n = n - 16
		o = C
		goto J
	}
	goto o
K:
	B = Fn20054(m, c, o-2, x, 0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if B != 0 {
		ai = B
		goto j
	}
	goto L
p:
	au = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = au & -2
	goto q
M:
	aE = Fn20461(m, b+84, l4)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aG = *(*int32)(unsafe.Add(a, uint32(q)+228))
	aH = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	*(*int32)(unsafe.Add(a, uint32(q)+228)) = aG - aH
	aI = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = aI | G&32784
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if 0 < aJ {
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(q)+40))
	if 0 < aK {
		goto d
	}
	d = G
	goto f
r:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	aA = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	D = az + aA
	*(*int32)(unsafe.Add(a, uint32(l0)+228)) = D
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 14107
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 14108
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l0
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = *(*int32)(unsafe.Add(a, uint32(aB)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b + 48
	if D <= F {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	Fn19917(m, l0, 9242617, b+32)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto d
s:
	aM = 118
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(aM)
	g = d
	goto g
t:
	J = I
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = K
	Fn19917(m, f, 9242617, b+16)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto b
w:
	aZ = 118
	*(*uint8)(unsafe.Add(a, uint32(l6))) = uint8(aZ)
	goto h
x:
	Q = P
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	Fn19917(m, h, 9242617, b)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto b
c:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if Y == 0 {
		goto N
	}
	e = Y
O:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if 4 <= Z {
		goto P
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ac + 4
	i = ac + 1
Q:
	Fn20479(m, l0, l4, i)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	Fn20479(m, l0, l5, i+1)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	Fn20479(m, l0, l6, i+2)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	ad = 0
	ae = i + 3
	af = int32(*(*int16)(unsafe.Add(a, uint32(l2))))
	Fn20650(m, l0, ad, ae-af, ae, af, l2, ad)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	ag = base.B2i32(l1 == 24)
	v = *(*int32)(unsafe.Add(a, uint32(e)+108))
	bu = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if bu <= v {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = v + 1
	bx = *(*int32)(unsafe.Add(a, uint32(e)+104))
	j = bx + v*20
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(j))) = 168
	goto b
A:
	bc = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	T = bc
	goto B
D:
	if u != 0 {
		goto b
	}
	goto c
C:
	W = 23
	X = 8893576
	goto E
N:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if bj != 0 {
		goto k
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0)))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+80)))
	if bl&8 != 0 {
		goto k
	}
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	bn = bm | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(bn)
k:
	bo = Fn20048(m, l0)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	e = bo
	goto O
P:
	aa = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = Z - aa
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ab + aa
	i = ab
	goto Q
R:
	ah = 0
	bv = Fn20060(m, e, 168, ag, ah, ah)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto b
G:
	Fn19857(m, c, l5)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto H
I:
	Fn19857(m, c, l6)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn20504(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, s, b, t, f, u, v, w, e, g, c, h, i, j, x int32
	var y, z, A, B, k, C, D, E, l, n, o, F, p, d, G int32
	q = m.G0
	m.G0 = q - 32
	r = m.G0
	if r < 0 {
		goto g
	}
	if l1 == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if s == 0 {
		goto c
	}
	b = l1
h:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = m.T0[t].(func(*base.Module, int32, int32) int32)(m, l0, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if f != 0 {
		goto i
	}
	v = Fn20660(m, l0, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto j
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if e == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	if g <= 0 {
		goto d
	}
	c = e + 52
	h = g + 1
k:
	i = c - 31
	j = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if j&4 != 0 {
		goto l
	}
	k = j
m:
	if k&8 == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(c-12)))
	D = Fn20521(m, l0, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto e
	}
	d = 2
b:
	G = m.G0
	m.G0 = G + 32
	return d
g:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	d = 0
	goto b
a:
	return 0
i:
	d = f & 2
	goto b
j:
	d = 2
	goto b
d:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if o != 0 {
		goto n
	}
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if p != 0 {
		b = p
		goto h
	}
	goto c
e:
	l = 1
	n = h - l
	if l < n {
		c = c + 48
		h = n
		goto k
	}
	goto d
l:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = Fn20504(m, l0, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		B = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
		k = B
		goto m
	}
	d = 2
	goto b
n:
	m.T0[o].(func(*base.Module, int32, int32))(m, l0, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn20521(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, e, h, i, f, g int32
	if l1 == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)))
	if c <= 0 {
		goto a
	}
	a = l1 + 8
	d = c + 1
c:
	e = *(*int32)(unsafe.Add(b, uint32(a)))
	if e == 0 {
		goto b
	}
	h = Fn20461(m, l0, e)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto d
	}
	if h == 0 {
		goto b
	}
	return 2
a:
	return 0
b:
	f = 1
	g = d - f
	if f < g {
		a = a + 16
		d = g
		goto c
	}
	goto a
d:
	return 0
}
func Fn20659(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	if l1 == 0 {
		return 0
	}
	a = Fn20461(m, l0, l1)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn20660(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, i, e, j, x, y, z, k, l, n, A, B, f, o, g, p int32
	var C, D, E, q, r, s, F, G, t, H, I, J, u, K, L, c int32
	var v, h, w, N, O, P, b int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if d == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if i <= 0 {
		goto d
	}
	e = d + 8
	j = i + 1
h:
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	y = Fn20659(m, l0, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto i
	}
	k = 1
	l = j - k
	if k < l {
		e = e + 16
		j = l
		goto h
	}
d:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if n == 0 {
		goto e
	}
	A = Fn20461(m, l0, n)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto e
	}
	return 2
a:
	return 0
i:
	return 2
e:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if f == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if o <= 0 {
		goto f
	}
	g = f + 8
	p = o + 1
j:
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	D = Fn20659(m, l0, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto k
	}
	q = 1
	r = p - q
	if q < r {
		g = g + 16
		p = r
		goto j
	}
f:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if s == 0 {
		goto g
	}
	F = Fn20461(m, l0, s)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto g
	}
	return 2
k:
	return 2
g:
	t = 2
	H = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	I = Fn20521(m, l0, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		b = t
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if u != 0 {
		goto l
	}
m:
	c = 0
	v = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if v == c {
		b = c
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if h == 14086 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w != 0 {
		goto n
	}
	if h != 14114 {
		b = c
		goto b
	}
c:
	O = Fn20661(m, l0, v, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	b = O
b:
	return b
l:
	K = Fn20461(m, l0, u)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		b = t
		goto b
	}
	goto m
n:
	if h == 14114 {
		goto c
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(w)+220)))
	if 1 < uint32(N) {
		goto c
	}
	b = c
	goto b
}
func Fn20661(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, g, d, h, v, w, x, i, j, e, k, f, l, y, z int32
	var A, n, o, p, B, C, q, D, E, r, s, F, t, u int32
	if l1 == 0 {
		goto b
	}
	b = l1
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if g <= 0 {
		goto c
	}
	d = c + 8
	h = g + 1
g:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	w = Fn20659(m, l0, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto h
	}
	i = 1
	j = h - i
	if i < j {
		d = d + 16
		h = j
		goto g
	}
c:
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if e == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k <= 0 {
		goto d
	}
	f = e + 8
	l = k + 1
i:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	z = Fn20659(m, l0, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto j
	}
	n = 1
	o = l - n
	if n < o {
		f = f + 16
		l = o
		goto i
	}
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if p == 0 {
		goto e
	}
	B = Fn20461(m, l0, p)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto e
	}
	return 2
b:
	return 0
a:
	return 0
h:
	return 2
j:
	return 2
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if q == 0 {
		goto k
	}
	D = Fn20461(m, l0, q)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		return 2
	}
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if r != 0 {
		goto l
	}
	if l2 != 0 {
		goto b
	}
m:
	u = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if u != 0 {
		b = u
		goto f
	}
	goto b
l:
	s = Fn20461(m, l0, r)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if s|l2 == 0 {
		goto m
	}
	if s != 0 {
		goto n
	}
	t = 0
o:
	return t
n:
	t = 2
	goto o
}
func Fn20952(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, aA, aB, aC, aD, aE, K, b, aF, L, w, N, O, aG, P, o int32
	var Q, x, aH, aI, aJ, aK, aL, aM, aN, aO, R, aP, aQ, S, c, aR int32
	var aS, aT, aU, aV, aW, aX, aY, aZ, T, e, a0, a1, a2, a3, y, U int32
	var V, a4, W, X, a5, Y, a6, a7, a8, a9, Z, ba, aa, bb, ab, bc int32
	var bd, p, g, be, ac, bf, bg, bh, bi, ad, z, q, r, h, ae, af int32
	var A, ag, s, ah, ai, i, aj, ak, al, B, f, am, an, j, bj, ao int32
	var bk, k, bl, t, bm, bn, ap, bo, bp, bq, br, C, bs, D, bt, bu int32
	var bv, bw, bx, by, bz, E, bA, l, aq, bB, ar, bC, n, as, at, au int32
	var bD, bE, bF, d, bG, bH, av, bI, bJ, aw, bK, bL, bM, bN, u, F int32
	var ax, G, bO int32
	var ay, bP, H, I, bQ, az, J int64
	_, _, _ = bn, bq, by
	v = 0
	aA = m.G0
	m.G0 = aA - 32
	aB = m.G0
	if aB < v {
		goto q
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aE = base.I32_rem_u_s(l1, aD)
	K = *(*int32)(unsafe.Add(a, uint32(aC+aE<<2)))
	if K != 0 {
		goto r
	}
s:
	if l2 != 0 {
		goto t
	}
	G = 0
h:
	bO = m.G0
	m.G0 = bO + 32
	return G
q:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	G = ax
	goto h
t:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l2 != 1 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	x = P - Q
	aH = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if uint32(aH) <= uint32(x) {
		u = v
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(aI) <= uint32(x) {
		u = v
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[139]))
	if aJ == 0 {
		goto j
	}
	aK = *(*int32)(unsafe.Add(a, _consts[140]))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aK < aL+aM {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, _consts[141]))
	R = aN
u:
	if R == 0 {
		goto d
	}
	if uint32(x) <= uint32(Q) {
		goto d
	}
	F = 0
k:
	ax = F
	goto i
v:
	w = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if w == 0 {
		ax = b
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	O = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(O)+44))
	*(*int32)(unsafe.Add(a, uint32(O)+44)) = aG - 1
	G = b
	goto h
r:
	b = K
w:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aF == l1 {
		goto v
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if L != 0 {
		b = L
		goto w
	}
	goto s
b:
	F = u
	goto k
d:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if uint32(aP) <= uint32(P) {
		goto x
	}
y:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if S == 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(o)+48))
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(c)+14)))
	if aR != 0 {
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(aT+1) < uint32(aS) {
		goto z
	}
A:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+56))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+52))
	a3 = base.I32_rem_u_s(a1, a2)
	y = a0 + a3<<2
B:
	U = *(*int32)(unsafe.Add(a, uint32(y)))
	V = U + 16
	if U != c {
		y = V
		goto B
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(y))) = a4
	W = *(*int32)(unsafe.Add(a, uint32(c)+28))
	X = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(W)+24)) = X
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	Y = 1
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = a5 - Y
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = a6 - Y
	*(*int32)(unsafe.Add(a, uint32(X)+28)) = W
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if a7 == a8 {
		goto C
	}
	Fn20954(m, c)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
e:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if Z != 0 {
		j = Z
		goto f
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if ba != 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, _consts[142]))
	if aa == 0 {
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(bb) < 3 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, _consts[143]))
	if ab != 0 {
		goto D
	}
	p = aa
E:
	if 0 < p {
		goto F
	}
	bP = int64(*(*int32)(unsafe.Add(a, uint32(l0)+16)))
	H = bP
	I = 0 - base.I64_extend_i32_s(p)<<10
G:
	bQ = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+28)))
	az = H * bQ
	if I < az {
		goto H
	}
	J = az
I:
	if J < H {
		goto l
	}
	g = Fn19863(m, J)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = g
	ac = *(*int32)(unsafe.Add(a, _consts[144]))
	if ac != 0 {
		goto J
	}
K:
	if g == 0 {
		goto l
	}
	bg = *(*int32)(unsafe.Add(a, _consts[134]))
	bh = m.T0[bg].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = base.I32_div_s(bh, q)
	if r&1 == 0 {
		goto L
	}
	h = g + z
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ad
	ae = 1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = h + 32
	af = g + q
	A = h
	ag = r - ae
M:
	if r == 1 {
		j = A
		goto f
	}
	s = af
	ah = A
	ai = ag
N:
	i = s + z
	*(*int32)(unsafe.Add(a, uint32(i))) = s
	aj = 32
	*(*int32)(unsafe.Add(a, uint32(i+4))) = i + aj
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(i+28))) = ak
	al = 1
	*(*int32)(unsafe.Add(a, uint32(i+12))) = al
	*(*int32)(unsafe.Add(a, uint32(i+16))) = ah
	B = s + q
	f = B + z
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = f + aj
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = ak
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = al
	am = ai - 2
	if am != 0 {
		s = B + q
		ah = f
		ai = am
		goto N
	}
	j = f
f:
	bj = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = bj
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 0
	at = j
O:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = bD + 1
	d = at
P:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l0
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bH = base.I32_rem_u_s(l1, bG)
	av = bH << 2
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bJ = *(*int32)(unsafe.Add(a, uint32(av+bI)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bJ
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aw
	bK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(bK))) = aw
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = bL + 1
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(bM+av))) = d
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(l1) <= uint32(bN) {
		u = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	u = d
	goto b
j:
	aO = *(*int32)(unsafe.Add(a, _consts[145]))
	R = aO
	goto u
x:
	Fn20948(m, l0)
	a = m.M
	aQ = m.ExcPending
	if aQ == 0 {
		goto y
	}
a:
	return 0
C:
	bE = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = bE + (S - bF)
	d = c
	goto P
z:
	aU = *(*int32)(unsafe.Add(a, _consts[139]))
	if aU == 0 {
		goto m
	}
	aV = *(*int32)(unsafe.Add(a, _consts[140]))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aV < aW+aX {
		goto m
	}
	aY = *(*int32)(unsafe.Add(a, _consts[141]))
	T = aY
Q:
	if T == 0 {
		goto e
	}
	goto A
m:
	aZ = *(*int32)(unsafe.Add(a, _consts[145]))
	T = aZ
	goto Q
c:
	if l2 != 1 {
		goto n
	}
	ao = *(*int32)(unsafe.Add(a, _consts[143]))
	if ao == 0 {
		goto n
	}
	m.T0[ao].(func(*base.Module))(m)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
n:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bl = *(*int32)(unsafe.Add(a, _consts[140]))
	if bl < k {
		goto o
	}
	t = *(*int32)(unsafe.Add(a, _consts[146]))
	if t == 0 {
		goto o
	}
	bm = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, _consts[146])) = bm
	bn = 25702476
	ap = *(*int32)(unsafe.Add(a, _consts[147]))
	*(*int32)(unsafe.Add(a, _consts[147])) = ap - 1
	bo = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, _consts[141])) = base.B2i32(ap <= bo)
	bp = *(*int32)(unsafe.Add(a, _consts[149]))
	if uint32(bp) < uint32(k) {
		goto R
	}
S:
	bq = 25702020
	br = *(*int32)(unsafe.Add(a, _consts[150]))
	C = br + 1
	*(*int32)(unsafe.Add(a, _consts[150])) = C
	bs = *(*int32)(unsafe.Add(a, _consts[151]))
	if uint32(C) <= uint32(bs) {
		goto T
	}
	*(*int32)(unsafe.Add(a, _consts[151])) = C
	l = t
g:
	if l2 != 1 {
		goto p
	}
	aq = *(*int32)(unsafe.Add(a, _consts[144]))
	if aq == 0 {
		goto p
	}
	m.T0[aq].(func(*base.Module))(m)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
p:
	ar = 0
	if l == ar {
		F = ar
		goto k
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = l + bC
	as = 0
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = as
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(n))) = l
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = n + 32
	at = n
	goto O
D:
	m.T0[ab].(func(*base.Module))(m)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, _consts[142]))
	p = bd
	goto E
F:
	ay = int64(*(*int32)(unsafe.Add(a, uint32(l0)+16)))
	H = ay
	I = ay * base.I64_extend_i32_u(p)
	goto G
l:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if an == 0 {
		goto c
	}
	j = an
	goto f
H:
	J = I
	goto I
J:
	m.T0[ac].(func(*base.Module))(m)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto K
L:
	af = g
	A = ad
	ag = r
	goto M
o:
	D = Fn19863(m, base.I64_extend_i32_s(k))
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if D == 0 {
		l = 0
		goto g
	}
	bu = *(*int32)(unsafe.Add(a, _consts[134]))
	bv = m.T0[bu].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, _consts[149]))
	if uint32(bx) < uint32(k) {
		goto U
	}
V:
	by = 25702024
	bz = *(*int32)(unsafe.Add(a, _consts[152]))
	E = bz + bv
	*(*int32)(unsafe.Add(a, _consts[152])) = E
	bA = *(*int32)(unsafe.Add(a, _consts[153]))
	if uint32(bA) < uint32(E) {
		goto W
	}
X:
	l = D
	goto g
R:
	*(*int32)(unsafe.Add(a, _consts[149])) = k
	goto S
T:
	l = t
	goto g
U:
	*(*int32)(unsafe.Add(a, _consts[149])) = k
	goto V
W:
	*(*int32)(unsafe.Add(a, _consts[153])) = E
	goto X
}
func Fn21678(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var aN, b, L, aO, aP, aQ, e, aR, aS, aT, aU, N, aV, aW, aX, O int32
	var q, P, aY, aZ, a0, a1, a2, x, Q, a3, a4, R, a5, y, S, T int32
	var U, a6, V, a7, W, a8, X, a9, z, ba, bb, bc, f, bd, Y, be int32
	var bf, bg, bh, bi, bj, bk, bl, Z, bm, bn, bo, bp, bq, br, aa, bs int32
	var ab, k, bt, ac, ad, bu, bv, bw, bx, by, bz, ae, bA, af, bB, r int32
	var n, bC, o, s, ag, A, B, ah, ai, aj, C, ak, D, E, al, bD int32
	var bE, bF, am, an, bG, bH, F, G, ao, ap, aq, ar, t, bI, bJ, as int32
	var l, bK, bL, bM, bN, bO, bP, at, bQ, bR, H, d, au, bS, bT, u int32
	var v, av, I, J, aw, bU, bV, bW, ax, ay, az, aA, bX, K, bY, bZ int32
	var b0, aB, b1, b2, b3, aC, b4, b5, b6, b7, b8, b9, ca, cb, aD, cc int32
	var aE, cd, aF, ce, cf, cg, ch, ci, cj, ck, cl, aG, cm, aH, cn, co int32
	var g, cp, aI, w, aJ, aK, c, cq, p, aL, cr, h, cs, ct, cu, cv int32
	var cw, cx, aM, cy, cz, i int32
	var j int64
	_, _ = a1, bb
	aN = m.G0
	b = aN - 176
	m.G0 = b
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+20)))
	if L&1 != 0 {
		goto u
	}
v:
	aQ = L & 254
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(aQ)
	e = Fn27895(m, l4, 8622652)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aS != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 0
	N = 3
	if e == 0 {
		f = N
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if aV < 0 {
		goto y
	}
	aX = Fn27882(m, e)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if aX == 0 {
		q = O
		goto i
	}
	Fn27883(m, e)
	a = m.M
	q = O
i:
	if q < 0 {
		goto z
	}
	P = q
A:
	aY = Fn12035(m, P, b+32)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == -1 {
		goto j
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if a0&61440 != 16384 {
		goto j
	}
	a1 = Fn27885(m, e)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	f = N
h:
	if l0 == 0 {
		i = f
		goto c
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if bd&8 == 0 {
		i = f
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if Y != 0 {
		goto B
	}
	bg = *(*int32)(unsafe.Add(a, _consts[154]))
	if bg <= 0 {
		i = f
		goto c
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	Fn21455(m, l0, 9264496, b)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	i = f
c:
	m.G0 = b + 176
	return i
k:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn21558(m, l5)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	k = b + 44
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 4096
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(k))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa
	if l3 != 0 {
		goto D
	}
	ad = 0
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	bu = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bv = *(*int32)(unsafe.Add(a, _consts[155]))
	m.T0[bv].(func(*base.Module, int32))(m, bu)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	bx = *(*int32)(unsafe.Add(a, uint32(b)+80))
	by = *(*int32)(unsafe.Add(a, _consts[155]))
	m.T0[by].(func(*base.Module, int32))(m, bx)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+88)) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ae
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+89)))
	if bA != 0 {
		goto l
	}
F:
	af = Fn21679(m, b+32, 0)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if af != 0 {
		h = af
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if 7 < uint32(r) {
		H = r
		goto m
	}
	if int32(1)<<(uint(r)%32)&141 == 0 {
		H = r
		goto m
	}
	n = 0
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if bC&1 == n {
		l = n
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o != 0 {
		goto G
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if am == 0 {
		goto H
	}
	bH = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+89)) = uint8(bH)
	F = am
	G = 0
n:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ao != 0 {
		goto I
	}
	ap = G
J:
	aq = ap
	ar = F
K:
	t = 0
	bI = Fn21557(m, aq, ar, t, t, t, 3, b+84)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if bI != 0 {
		goto L
	}
	as = t
M:
	l = as
e:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bL = *(*int32)(unsafe.Add(a, _consts[155]))
	m.T0[bL].(func(*base.Module, int32))(m, bK)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	bN = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bO = *(*int32)(unsafe.Add(a, _consts[155]))
	m.T0[bO].(func(*base.Module, int32))(m, bN)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+88)) = uint8(at)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = at
	if l != 0 {
		p = l
		goto f
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+89)))
	if bQ&1 != 0 {
		p = l
		goto f
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)+60))
	H = bR
m:
	d = 0
	switch H {
	case 0:
		goto l
	default:
		c = d
	case 2:
		goto N
	case 3:
		goto O
	case 4:
		goto P
	case 5:
		goto Q
	case 6:
		goto R
	case 7:
		goto S
	}
b:
	if c != 0 {
		p = c
		goto f
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+89)))
	if cq&1 == 0 {
		goto F
	}
	p = c
f:
	if p != 0 {
		h = p
		goto d
	}
l:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aL == 0 {
		goto T
	}
	Fn21560(m, l5, aL)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	h = 0
d:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ct = *(*int32)(unsafe.Add(a, _consts[155]))
	m.T0[ct].(func(*base.Module, int32))(m, cs)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	cv = *(*int32)(unsafe.Add(a, uint32(b)+80))
	cw = *(*int32)(unsafe.Add(a, _consts[155]))
	m.T0[cw].(func(*base.Module, int32))(m, cv)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+88)) = uint8(aM)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = 0
	Fn21558(m, b+84)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	Fn21905(m, k)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	i = h
	goto c
u:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aP = Fn27948(m, l4, aO)
	a = m.M
	if aP == 0 {
		goto k
	}
	goto v
a:
	return 0
w:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = 0
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(aU)
	goto x
U:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bj = *(*int32)(unsafe.Add(a, _consts[155]))
	m.T0[bj].(func(*base.Module, int32))(m, bi)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, _consts[156]))
	Z = m.T0[bl].(func(*base.Module, int32) int32)(m, l4)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = Z
	if Z == 0 {
		goto V
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+20)))
	br = bq | 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(br)
	goto k
j:
	x = b + 12
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 16384
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(x))) = 0
W:
	Q = Fn21414(m, b+12, e, b+31)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if Q == 0 {
		goto X
	}
	W = Q
Y:
	Fn21905(m, l1)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if W == 27 {
		goto Z
	}
	X = 2
aa:
	z = X
ab:
	Fn21905(m, b+12)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = Fn27885(m, e)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if z == 0 {
		goto U
	}
	f = z
	goto h
y:
	aW = *(*int32)(unsafe.Add(a, uint32(e)+56))
	q = aW
	goto i
z:
	*(*int32)(unsafe.Add(a, _consts[69])) = 8
	P = -1
	goto A
ac:
	z = 0
	goto ab
o:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+31)))
	if a9 != 1 {
		goto W
	}
	goto ac
X:
	a4 = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a4
	R = b + 8
	a5 = *(*int32)(unsafe.Add(a, uint32(R)))
	y = a5
ad:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if base.B2i32(S != 32)&base.B2i32(S != 9) == 0 {
		goto ae
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if a6 == 35 {
		goto o
	}
	V = Fn22103(m, l1, U)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if V == 0 {
		goto o
	}
	W = V
	goto Y
ae:
	T = y + 1
	*(*int32)(unsafe.Add(a, uint32(R))) = T
	y = T
	goto ad
Z:
	X = 4
	goto aa
B:
	be = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if be <= 0 {
		i = f
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, _consts[154]))
	if 0 < bf {
		goto C
	}
	i = f
	goto c
V:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bn != 0 {
		goto af
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 0
	i = 4
	goto c
af:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)))
	bp = 0
	*(*uint8)(unsafe.Add(a, uint32(bo))) = uint8(bp)
	goto ag
D:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if bt != 0 {
		goto ah
	}
	ac = 0
ai:
	ad = ac
	goto E
ah:
	ac = l3
	goto ai
G:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		bE = 1
		*(*uint8)(unsafe.Add(a, uint32(b)+89)) = uint8(bE)
		bF = *(*int32)(unsafe.Add(a, uint32(b)+80))
		aq = o
		ar = bF
		goto K
	}
	ag = 0
	if s == ag {
		goto p
	}
	if o == 0 {
		goto p
	}
	A = s
	B = o
	ah = ag
aj:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	C = ah | base.I32_extend8_s(ai^aj)
	if aj == 0 {
		D = C
		goto q
	}
	ak = 1
	if ai != 0 {
		A = A + ak
		B = B + ak
		ah = C
		goto aj
	}
	D = C
q:
	if D != 0 {
		l = n
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+80))
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+89)) = uint8(base.B2i32(E != al))
	if E == al {
		l = n
		goto e
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b)+76))
	F = E
	G = bD
	goto n
p:
	D = base.B2i32(s|o != 0)
	goto q
H:
	an = 0
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+89)))
	if bG != 0 {
		F = an
		G = an
		goto n
	}
	l = n
	goto e
I:
	ap = ao
	goto J
L:
	as = 4
	goto M
S:
	co = *(*int32)(unsafe.Add(a, uint32(b)+40))
	g = co
g:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch cp {
	case 0:
		aK = g
		goto r
	default:
	case 10:
		goto ak
	case 13:
		goto al
	}
	g = g + 1
	goto g
R:
	aF = Fn21679(m, b+32, 1)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if aF != 0 {
		h = aF
		goto d
	}
	cf = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cf == 1 {
		goto am
	}
	cn = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(cn)
	c = d
	goto b
Q:
	aC = Fn21679(m, b+32, 1)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if aC != 0 {
		h = aC
		goto d
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if b5 == 1 {
		goto an
	}
	cd = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(cd)
	c = d
	goto b
P:
	aB = Fn21679(m, b+32, 1)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if aB != 0 {
		h = aB
		goto d
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if b2 == 1 {
		c = d
		goto b
	}
	b3 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(b3)
	c = d
	goto b
O:
	b0 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+88)) = uint8(b0)
	c = d
	goto b
N:
	au = Fn21679(m, b+32, 1)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if au != 0 {
		h = au
		goto d
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bT != 1 {
		bY = 1
		*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(bY)
		bZ = 0
		*(*uint8)(unsafe.Add(a, uint32(b)+88)) = uint8(bZ)
		c = d
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+68))
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	if u == 0 {
		goto s
	}
	if v == 0 {
		goto s
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if av != 0 {
		goto ao
	}
	aA = v
ap:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	K = base.B2i32(bX == 0)
t:
	*(*uint8)(unsafe.Add(a, uint32(b)+88)) = uint8(base.B2i32(K != 0))
	c = d
	goto b
s:
	K = base.B2i32(u|v == 0)
	goto t
ao:
	I = u + 1
	J = v
	aw = av
aq:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+uint32(_consts[157]))))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+uint32(_consts[157]))))
	if bU != bW {
		goto ar
	}
	ax = 1
	ay = J + ax
	az = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if az != 0 {
		I = I + ax
		J = ay
		aw = az
		goto aq
	}
	aA = ay
	goto ap
ar:
	K = 0
	goto t
an:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if b6&1 == 0 {
		c = d
		goto b
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	b8 = *(*int32)(unsafe.Add(a, _consts[155]))
	m.T0[b8].(func(*base.Module, int32))(m, b7)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(k)))
	cb = *(*int32)(unsafe.Add(a, _consts[156]))
	aD = m.T0[cb].(func(*base.Module, int32) int32)(m, ca)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aD
	if aD != 0 {
		goto as
	}
	aE = 4
at:
	c = aE
	goto b
as:
	aE = 0
	goto at
am:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if cg&1 == 0 {
		c = d
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ci = *(*int32)(unsafe.Add(a, _consts[155]))
	m.T0[ci].(func(*base.Module, int32))(m, ch)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(k)))
	cl = *(*int32)(unsafe.Add(a, _consts[156]))
	aG = m.T0[cl].(func(*base.Module, int32) int32)(m, ck)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aG
	if aG != 0 {
		goto au
	}
	aH = 4
av:
	c = aH
	goto b
au:
	aH = 0
	goto av
r:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aK
	c = d
	goto b
ak:
	aI = g
aw:
	w = aI + 1
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aJ == 13 {
		aI = w
		goto aw
	}
	if aJ != 10 {
		g = w
		goto g
	}
	aK = w
	goto r
al:
	g = g + 1
	goto g
T:
	h = 1
	goto d
}
func Fn21963(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var a7, c, ad, a8, ae, a9, ba, bb, bc, bd, D, be, bf, bg, bh, bi int32
	var i, bj, bk, n, bl, bm, af, bn, bo, E, bp, bq, ag, br, f, F int32
	var bs, bt, ah, bu, bv, u, bw, bx, ai, by, o, G, aj, H, ak, I int32
	var bz, bA, al, J, bB, bC, am, an, ao, v, ap, bD, bE, aq, ar, as int32
	var bF, w, K, at, L, N, au, av, p, bG, b, j, aw, ax, x, ay int32
	var bH, bI, az, aA, aB, bJ, O, bK, P, Q, bL, bM, aC, bN, bO, bP int32
	var aD, R, bQ, k, S, T, aE, bR, aF, U, bS, q, bT, aG, bU, bV int32
	var bW, bX, bY, bZ, r, b0, aH, aI, aJ, aK, aL, aM, aN, y, aO, b1 int32
	var l, b2, aP, b3, z, V, aQ, W, X, aR, aS, s, b4, b5, b6, h int32
	var aT, Y, Z, b7, b8, b9, ca, cb, cc, cd, ce, aa, aU, cf, aV, aW int32
	var A, cg, ch, B, ci, cj, ck, g, aX, t, cl, aY, cm, cn, co, aZ int32
	var a0, C, a1, cp, cq, a2, a3, a4, cr, cs, ct, a5, cu, cv, cw, cx int32
	var cy, cz, cA, cB, cC, d, a6, e int32
	var ab, ac, cD int64
	a7 = m.G0
	c = a7 - 80
	m.G0 = c
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l0 == 0 {
		goto d
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if a8&8 == 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if ae != 0 {
		goto r
	}
	bb = *(*int32)(unsafe.Add(a, _consts[158]))
	if bb <= 0 {
		goto d
	}
s:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l4
	Fn21457(m, l0, 9240056, c+48)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
d:
	if l2&1 != 0 {
		goto t
	}
u:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if D == 0 {
		goto v
	}
	be = *(*int32)(unsafe.Add(a, uint32(D)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+16))
	bg = m.T0[bf].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, D, l2, l3, l4)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	e = bg
b:
	m.G0 = c + 80
	return e
r:
	a9 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if a9 <= 0 {
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, _consts[158]))
	if 0 < ba {
		goto s
	}
	goto d
a:
	return 0
w:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = Fn21941(m, bi, 8673060)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if i == 0 {
		goto x
	}
	if l4 == 0 {
		goto n
	}
	n = Fn21277(m, ad+16, l3, l4, c - -64)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if n == 0 {
		goto n
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if bm&8 == 0 {
		e = n
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if af != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = n
	Fn21450(m, l0, 8954984, c+32)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	e = n
	goto b
t:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1035)))
	if bd&16 == 0 {
		goto w
	}
	goto u
v:
	e = 23
	goto b
x:
	Fn21447(m, l0, 8608669, 0)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	e = 2
	goto b
n:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if E == 0 {
		goto A
	}
	bp = *(*int32)(unsafe.Add(a, uint32(E)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+20))
	ag = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, l0, E)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if ag != 0 {
		e = ag
		goto b
	}
	f = ad + 16
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if F == 0 {
		goto B
	}
	bs = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ah = base.B2i32(uint32(bt) <= uint32(bs))
C:
	if ah != 0 {
		goto o
	}
D:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+204)))
	if bu&1 != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = l2
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bv
	u = Fn21956(m, i+8, l0, f, c - -64)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if u != 0 {
		goto E
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if I == 0 {
		goto F
	}
	bz = *(*int32)(unsafe.Add(a, uint32(I)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(I)+12))
	al = base.B2i32(uint32(bA) <= uint32(bz))
G:
	if al == 0 {
		goto D
	}
o:
	if l2&128 == 0 {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if J == 0 {
		goto H
	}
	bB = *(*int32)(unsafe.Add(a, uint32(J)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(J)+12))
	am = base.B2i32(uint32(bC) <= uint32(bB))
I:
	if am != 0 {
		goto k
	}
	an = 0
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if ao == an {
		goto J
	}
	v = ao
	ap = an
K:
	bD = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aq = bD + ap - bE
	ar = *(*int32)(unsafe.Add(a, uint32(v)))
	if ar != 0 {
		v = ar
		ap = aq
		goto K
	}
	as = aq
L:
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	Fn21447(m, l0, 8759277, c)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	e = 56
	goto b
y:
	bn = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if bn <= 0 {
		e = n
		goto b
	}
	goto z
A:
	e = 23
	goto b
k:
	w = 0
	if l0 == w {
		p = w
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if K == 0 {
		p = w
		goto f
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(K)+84)))
	if at == 0 {
		p = w
		goto f
	}
	L = K + 86
	N = at - 1
M:
	au = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	av = base.B2i32(16383 < uint32(au))
	if 16383 < uint32(au) {
		p = av
		goto f
	}
	if N != 0 {
		L = L + 2
		N = N - 1
		goto M
	}
	p = av
f:
	bG = m.G0
	b = bG - 48
	m.G0 = b
	j = i + 128
	aw = 0
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	if ax == aw {
		goto N
	}
	x = ax
	ay = aw
O:
	bH = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(x)+8))
	az = bH + ay - bI
	aA = *(*int32)(unsafe.Add(a, uint32(x)))
	if aA != 0 {
		x = aA
		ay = az
		goto O
	}
	aB = az
P:
	bJ = *(*int32)(unsafe.Add(a, uint32(i)+152))
	if uint32(bJ) <= uint32(aB) {
		goto p
	}
	O = Fn21958(m, l0, i)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if O == 81 {
		goto p
	}
	if O != 0 {
		d = O
		goto c
	}
p:
	P = 0
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if Q == P {
		goto Q
	}
	bL = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	aC = base.B2i32(uint32(bM) <= uint32(bL))
R:
	if aC != 0 {
		d = P
		goto c
	}
	bN = Fn21281(m, j, b+44, b+40)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if bN != 0 {
		goto q
	}
S:
	d = P
c:
	m.G0 = b + 48
	if d != 81 {
		goto T
	}
	a6 = 0
U:
	e = a6
	goto b
B:
	ah = 1
	goto C
E:
	if u == 81 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = u
	Fn21447(m, l0, 8954753, c+16)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if ai != 0 {
		goto V
	}
W:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 0
	e = u
	goto b
V:
	by = *(*int32)(unsafe.Add(a, uint32(f)+8))
	G = ai
	H = by
	o = G
	aj = H
X:
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aj
	if ak != 0 {
		G = ak
		H = o
		o = G
		aj = H
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	goto W
F:
	al = 1
	goto G
H:
	am = 1
	goto I
J:
	as = 0
	goto L
N:
	aB = 0
	goto P
Q:
	aC = 1
	goto R
q:
	if p != 0 {
		goto Y
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1029)))
	if b3&1 == 0 {
		goto Z
	}
aa:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	b6 = m.G0
	h = b6 - 16
	m.G0 = h
	aT = b + 36
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(aT))) = Y
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = Y
	if l0 == Y {
		goto ab
	}
	Z = 1
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1029)))
	if b7&Z == 0 {
		goto ac
	}
	b9 = Fn21385(m, l0, h+12)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if b9 == -1 {
		goto ad
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cc == 0 {
		goto ae
	}
af:
	aa = 0
	aU = Fn21330(m, l0, aa, b4, b5, aa, aT)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if aU != 0 {
		goto ag
	}
	aV = aa
ah:
	if aU == 81 {
		goto ai
	}
	aW = aV
aj:
	A = aW
l:
	m.G0 = h + 16
	g = A
g:
	if g == 0 {
		goto ak
	}
	aX = 81
	if g != aX {
		goto al
	}
	if l0 == 0 {
		d = aX
		goto c
	}
am:
	t = 81
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if cl&8 == 0 {
		d = t
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if aY != 0 {
		goto an
	}
	co = *(*int32)(unsafe.Add(a, _consts[159]))
	if co <= 0 {
		d = t
		goto c
	}
ao:
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a0 == aZ {
		goto ap
	}
	C = a0
	a1 = aZ
aq:
	cp = *(*int32)(unsafe.Add(a, uint32(C)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(C)+8))
	a2 = cp + a1 - cq
	a3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if a3 != 0 {
		C = a3
		a1 = a2
		goto aq
	}
	a4 = a2
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a4
	Fn21461(m, l0, 8609472, b+16)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	d = t
	goto c
ak:
	if l0 == 0 {
		goto e
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if ct&8 == 0 {
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if a5 != 0 {
		goto as
	}
	cw = *(*int32)(unsafe.Add(a, _consts[159]))
	if cw <= 0 {
		goto e
	}
at:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cx
	Fn21461(m, l0, 8539984, b+32)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
e:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn21282(m, j, cz)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = Fn21281(m, j, b+44, b+40)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	if cB != 0 {
		goto q
	}
	goto S
al:
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	Fn21447(m, l0, 8954634, b)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	d = g
	goto c
Y:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	R = 0
	bQ = m.G0
	k = bQ - 16
	m.G0 = k
	if l0 == R {
		l = R
		goto h
	}
	if aD == 0 {
		l = R
		goto h
	}
	S = aD
	T = bP
au:
	aE = Fn21898(m, l0, T, S, 0, k+12)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if aE != 0 {
		l = aE
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(k)+12))
	U = S - aF
	if U == 0 {
		goto av
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(bS)+216))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if bT&8 == 0 {
		goto i
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if aG != 0 {
		goto aw
	}
	bW = *(*int32)(unsafe.Add(a, _consts[159]))
	if bW <= 0 {
		goto i
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(k))) = U
	Fn21461(m, l0, 8883246, k)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
i:
	bY = Fn21693(m, l0)
	a = m.M
	ab = Fn21381(m, l0, bY)
	a = m.M
	if ab < 0 {
		aO = 8836303
		goto ay
	}
	if q == -1 {
		goto az
	}
	if ab == 0 {
		goto aA
	}
	ac = ab
aB:
	bZ = m.G0
	r = bZ - 32
	m.G0 = r
	if -1&q == -1 {
		goto aC
	}
	if q != -1 {
		goto aD
	}
	aI = 0
aE:
	aJ = Fn21789(m, r, aI, ac)
	a = m.M
	if aJ <= 0 {
		y = aJ
		goto m
	}
	aK = 0
	if q == -1 {
		y = aK
		goto m
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(r+0)+6)))
	aM = aK | aL&2
	if aL&29184 != 0 {
		goto aF
	}
	aN = aM
aG:
	y = aN
m:
	m.G0 = r + 32
	if 0 <= y {
		S = U
		T = T + aF
		goto au
	}
	aO = 8836353
ay:
	Fn21447(m, l0, aO, 0)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
az:
	l = 55
h:
	m.G0 = k + 16
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if l != 0 {
		goto aH
	}
	aP = b2
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aP
	g = l
	goto g
av:
	l = 0
	goto h
aw:
	bU = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	if bU <= 0 {
		goto i
	}
	bV = *(*int32)(unsafe.Add(a, _consts[159]))
	if 0 < bV {
		goto ax
	}
	goto i
aA:
	ac = 500
	goto aB
aC:
	b0 = Fn22137(m, ac)
	a = m.M
	y = b0
	goto m
aD:
	aH = r + 0
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = 514
	*(*int32)(unsafe.Add(a, uint32(aH))) = q
	aI = 1
	goto aE
aF:
	aN = aM | 4
	goto aG
aH:
	aP = 0
	goto aI
aJ:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ch = *(*int32)(unsafe.Add(a, uint32(b)+40))
	B = Fn21898(m, l0, cg, ch, 0, b+36)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if B != 0 {
		g = B
		goto g
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if cj != 0 {
		g = B
		goto g
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ck != 0 {
		goto am
	}
	g = B
	goto g
Z:
	z = 0
	if l0 == z {
		s = z
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if V == 0 {
		s = z
		goto j
	}
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(V)+84)))
	if aQ == 0 {
		s = z
		goto j
	}
	W = V + 86
	X = aQ - 1
aK:
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	aS = base.B2i32(16383 < uint32(aR))
	if 16383 < uint32(aR) {
		s = aS
		goto j
	}
	if X != 0 {
		W = W + 2
		X = X - 1
		goto aK
	}
	s = aS
j:
	if s == 0 {
		goto aJ
	}
	goto aa
ab:
	A = 43
	goto l
ac:
	Fn21447(m, l0, 8916739, 0)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	A = Z
	goto l
ad:
	cD = *(*int64)(unsafe.Add(a, uint32(l0)+1528))
	*(*int64)(unsafe.Add(a, uint32(h))) = cD
	Fn21447(m, l0, 8885514, h)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	A = Z
	goto l
ae:
	cd = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn21644(m, l0, cd, 1)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto af
ag:
	aV = 55
	goto ah
ai:
	aW = 81
	goto aj
an:
	cm = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	if cm <= 0 {
		d = t
		goto c
	}
	cn = *(*int32)(unsafe.Add(a, _consts[159]))
	if 0 < cn {
		goto ao
	}
	d = t
	goto c
ap:
	a4 = 0
	goto ar
as:
	cu = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	if cu <= 0 {
		goto e
	}
	cv = *(*int32)(unsafe.Add(a, _consts[159]))
	if 0 < cv {
		goto at
	}
	goto e
T:
	a6 = d
	goto U
}
func Fn22412(m *base.Module, l0 int32) {
	a := m.M
	var af, E, F, ag, ah, ai, G, H, j, k, aj, ak, I, al, am, an int32
	var l, d, J, ao, ap, aq, K, n, e, L, N, ar, as, at, O, o int32
	var f, P, Q, au, av, aw, h, b, R, S, ax, ay, az, p, z, c int32
	var T, U, aA, aB, aC, i, q, V, aD, aE, aF, aG, W, r, X, g int32
	var s, Y, A, B, t, Z, aH, aI int32
	var aa, C, D, u, v, w, x, ab, ac, y, ad, ae int64
	af = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	switch af {
	case 0:
		goto c
	case 1:
		goto d
	case 2, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		goto e
	case 3:
		goto f
	case 4:
		goto g
	case 5:
		goto h
	default:
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(Z)+20)) = 9
	aH = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.T0[aH].(func(*base.Module, int32))(m, l0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	return
c:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if T != 100 {
		goto i
	}
j:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = i
	q = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = q
	if uint32(q-11) <= 4294967285 {
		goto k
	}
	r = q
l:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if r != 1 {
		goto m
	}
	B = i
n:
	t = X + B*84
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(t))) = B
b:
	return
h:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if R != 100 {
		goto o
	}
p:
	p = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = p
	z = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = z
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = 21474836484
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = z
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(c)+268)) = ab
	ac = 8589934594
	*(*int64)(unsafe.Add(a, uint32(c)+260)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = p
	y = 4294967297
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = y
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = y
	*(*int64)(unsafe.Add(a, uint32(c)+92)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ab
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	return
g:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if P != 100 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = 1
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = 17179869188
	b = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = h
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+268)) = w
	x = 4294967297
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 75
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 89
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 77
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(b))) = 67
	return
f:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if L != 100 {
		goto s
	}
t:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = O
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = 12884901891
	o = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = o
	f = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = o
	v = 4294967297
	*(*int64)(unsafe.Add(a, uint32(f)+184)) = v
	*(*int64)(unsafe.Add(a, uint32(f)+176)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+168)) = 3
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = o
	*(*int64)(unsafe.Add(a, uint32(f)+100)) = v
	*(*int64)(unsafe.Add(a, uint32(f)+92)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+84)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = O
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 8589934594
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	return
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	if ak != 0 {
		goto u
	}
	if k != 100 {
		goto v
	}
w:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = K
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = 12884901891
	n = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = n
	e = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = n
	u = 4294967297
	*(*int64)(unsafe.Add(a, uint32(e)+184)) = u
	*(*int64)(unsafe.Add(a, uint32(e)+176)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+168)) = 3
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = n
	*(*int64)(unsafe.Add(a, uint32(e)+100)) = u
	*(*int64)(unsafe.Add(a, uint32(e)+92)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = 2
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = K
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 8589934594
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	return
d:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if E != 100 {
		goto x
	}
y:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = G
	aa = 4294967297
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = aa
	H = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = H
	j = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = G
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	return
x:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = 20
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.T0[ah].(func(*base.Module, int32))(m, l0)
	a = m.M
	ai = m.ExcPending
	if ai == 0 {
		goto y
	}
a:
	return
u:
	if k != 100 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = 1
	l = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = l
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = 8589934595
	d = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = l
	C = 0
	*(*int64)(unsafe.Add(a, uint32(d)+184)) = C
	D = 4294967297
	*(*int64)(unsafe.Add(a, uint32(d)+176)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = 66
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+100)) = C
	*(*int64)(unsafe.Add(a, uint32(d)+92)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = 71
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = C
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(d))) = 82
	return
z:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = 20
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.T0[am].(func(*base.Module, int32))(m, l0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto A
v:
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = 20
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	m.T0[ap].(func(*base.Module, int32))(m, l0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto w
s:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = 20
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	m.T0[as].(func(*base.Module, int32))(m, l0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto t
q:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = 20
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	m.T0[av].(func(*base.Module, int32))(m, l0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto r
o:
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(S)+24)) = R
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = 20
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	m.T0[ay].(func(*base.Module, int32))(m, l0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto p
i:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(U)+24)) = T
	*(*int32)(unsafe.Add(a, uint32(U)+20)) = 20
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	m.T0[aB].(func(*base.Module, int32))(m, l0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto j
k:
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(V)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = 26
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aD)+28)) = 10
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	m.T0[aF].(func(*base.Module, int32))(m, l0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if W <= 0 {
		goto b
	}
	r = W
	goto l
m:
	g = X
	s = i
B:
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(g+108))) = Y
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(g+100))) = ad
	ae = 4294967297
	*(*int64)(unsafe.Add(a, uint32(g+92))) = ae
	*(*int32)(unsafe.Add(a, uint32(g+84))) = s + 1
	*(*int32)(unsafe.Add(a, uint32(g+24))) = Y
	*(*int64)(unsafe.Add(a, uint32(g+16))) = ad
	*(*int64)(unsafe.Add(a, uint32(g+8))) = ae
	A = s + 2
	if A != r&-2 {
		g = g + 168
		s = A
		goto B
	}
	if r&1 == 0 {
		goto b
	}
	B = A
	goto n
}
func Fn22865(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, bn, b, bo, bp, bq, br, bs, bt, bu, bv, bw, e, bx, by, bz int32
	var bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, v, Z, aa, bL, bM int32
	var bN, d, bO, ab, bP, bQ, w, bR, bS, ac, bT, ad, bU, x, ae, bV int32
	var af, ag, bW, bX, ah, bY, j, bZ, y, ai, aj, ak, al, z, b0, b1 int32
	var am, b2, b3, an, A, ao, k, b4, ap, B, C, f, r, s, aq, ar int32
	var b5, D, E, as, at, au, av, b6, b7, b8, b9, ca, cb, cc, cd, ce int32
	var aw, ax, ay, cf, az, aA, aB, cg, ch, ci, aC, cj, ck, aD, F, G int32
	var aE, aF, l, t, H, I, n, aG, aH, J, aI, K, L, N, aJ, O int32
	var P, aK, aL, aM, aN, Q, aO, o, R, aP, aQ, aR, aS, aT, cl, S int32
	var p, cm, cn, co, cp, T, aU, U, q, cq, cr, cs, ct, cu, cv, aV int32
	var V, aW, aX, aY, aZ, cw, a0, cx, a1, cy, cz, cA, a2, cB, a3, W int32
	var X, h, i, cC, cD, Y, a4, cE, a5, a6, a7, u, a8, a9, cF, c int32
	var ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm int64
	g = 0
	bn = m.G0
	b = bn - 32
	m.G0 = b
	bo = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g < bo {
		c = g
		goto a
	}
	if l1 != 3 {
		goto h
	}
	bp = int32(*(*int8)(unsafe.Add(a, uint32(l0)+101)))
	bq = int32(*(*int8)(unsafe.Add(a, uint32(l0)+117)))
	if bq < bp {
		goto h
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	e = br
o:
	bx = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+119)) = uint8(bx)
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = e
	if 5368710 <= e {
		goto p
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if by&8 != 0 {
		goto i
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+102)))
	if bz != 0 {
		goto i
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+123)))
	if bA == 0 {
		goto q
	}
i:
	bB = *(*int32)(unsafe.Add(a, uint32(l0)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+140))
	bD = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, l0, l2)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bF <= 0 {
		v = bD
		goto j
	}
	c = g
a:
	m.G0 = b + 32
	return c
h:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+172))
	bu = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, l0, l2)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < bw {
		c = g
		goto a
	}
	e = bu
	goto o
b:
	return 0
p:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	c = g
	goto a
j:
	Z = base.B2i32(l1 == 8) | base.B2i32(l1&-2 == 4)
	if Z != 0 {
		goto r
	}
	aa = 0
s:
	bL = *(*int32)(unsafe.Add(a, uint32(l0)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+160))
	ba = m.T0[bM].(func(*base.Module, int32, int32, int32, int32, int32) int64)(m, l0, e, aa, Z, l2)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto b
	}
	d = base.I32_wrap_i64(ba)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	bO = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < bO {
		c = g
		goto a
	}
	switch l1 - 5 {
	case 0:
		goto t
	case 1:
		goto u
	default:
	}
	bb = 32
	bc = base.I64_rem_s((ba<<(uint(bb)%64)+4294967296)>>(uint(bb)%64)+1, int64(7))
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+141)))
	ah = 0
	bY = m.G0
	j = bY - 16
	m.G0 = j
	bZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ah < bZ {
		k = ah
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 0
	y = int32(*(*int8)(unsafe.Add(a, uint32(l0)+107)))
	ai = int32(*(*int8)(unsafe.Add(a, uint32(l0)+118)))
	if ai != 0 {
		goto v
	}
w:
	if y <= 0 {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = al
	z = 0
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+141)))
	b1 = Fn25721(m, al, z-int32(uint32(b0)>>3)&15, j+12)
	a = m.M
	if b1 == z {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	k = z
d:
	m.G0 = j + 16
	b4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < b4 {
		c = g
		goto a
	}
	if bc < 0 {
		goto x
	}
	ap = 1
y:
	B = int32(uint32(bX)>>3) & 15
	C = (base.I32_wrap_i64(bc)+ap)&255 - B
	if C < 0 {
		goto z
	}
	f = C
A:
	r = k - f
	s = r + 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	if l1 == 8 {
		goto B
	}
	if l1 != 3 {
		h = d
		i = f
		goto c
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if cg&8 == 0 {
		goto C
	}
D:
	ci = 23885392
	aC = *(*int32)(unsafe.Add(a, _consts[160]))
	if aC == -1 {
		goto E
	}
	cj = int32(*(*int8)(unsafe.Add(a, uint32(l0)+104)))
	ck = int32(*(*int8)(unsafe.Add(a, uint32(l0)+105)))
	aD = aC
	F = 23885396
	G = 0
F:
	aE = ci + G*384
	aF = 0
	l = aD
	t = 24
	H = F
	I = aF
	n = aF
G:
	aG = base.B2i32(31 < l) << 2
	aH = *(*int32)(unsafe.Add(a, uint32(aG+(aE+I<<5))))
	if aH == -1 {
		goto H
	}
	J = 0
	aI = aH
	K = aG + H
I:
	L = int32(*(*int8)(unsafe.Add(a, uint32(aI+(l0+100)))))
	if L == 0 {
		o = t
		R = n
		goto k
	}
	if L < J {
		goto J
	}
	N = L
K:
	aJ = *(*int32)(unsafe.Add(a, uint32(K)))
	if aJ != -1 {
		J = N
		aI = aJ
		K = K + 4
		goto I
	}
	O = N
L:
	if O <= n {
		o = t
		R = n
		goto k
	}
	if l < 32 {
		goto M
	}
	P = l & 31
	aK = base.B2i32(P != 5) | base.B2i32(base.I32_extend8_s(cj) < base.I32_extend8_s(ck))
	if aK != 0 {
		goto N
	}
	aL = t
O:
	if aK != 0 {
		goto P
	}
	aM = 5
Q:
	aN = aM
	Q = aL
R:
	if aN == Q {
		goto S
	}
	aO = n
T:
	o = Q
	R = aO
k:
	aP = I + 1
	aQ = *(*int32)(unsafe.Add(a, uint32(aE+aP<<5)))
	if aQ != -1 {
		l = aQ
		t = o
		H = H + 32
		I = aP
		n = R
		goto G
	}
	aR = G + 1
	aS = *(*int32)(unsafe.Add(a, uint32(aR*384)+uint32(_consts[160])))
	if aS != -1 {
		goto U
	}
V:
	aT = o
W:
	if aT == 17 {
		h = d
		i = f
		goto c
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+117)))
	if cl == 1 {
		h = d
		i = f
		goto c
	}
X:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = 0
	cm = *(*int32)(unsafe.Add(a, uint32(l0)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+160))
	bf = m.T0[cn].(func(*base.Module, int32, int32, int32, int32, int32) int64)(m, l0, e+1, p, p, l2)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto b
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < cp {
		c = p
		goto a
	}
	T = base.I32_wrap_i64(bf)
	bg = 32
	bh = base.I64_rem_s((bf<<(uint(bg)%64)+4294967296)>>(uint(bg)%64)+1, int64(7))
	if S == 1 {
		goto Y
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l0)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+80))
	ct = m.T0[cs].(func(*base.Module, int32, int32) int32)(m, l0, 3)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto b
	}
	if S < ct {
		h = d
		i = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+143)))
	if 7-f < cv {
		goto Z
	}
	V = s
aa:
	bi = base.I64_extend_i32_s(int32(7)) * base.I64_extend_i32_s(S-1)
	*(*uint32)(unsafe.Add(a, uint32(b+16))) = uint32(bi)
	if uint64(bi-2147483648) < 18446744069414584320 {
		goto f
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aX = aW + V
	*(*int32)(unsafe.Add(a, uint32(b+20))) = aX
	if base.B2i32(V < 0)^base.B2i32(aX < aW) != 0 {
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aZ = d + aY
	*(*int32)(unsafe.Add(a, uint32(b+20))) = aZ
	if base.B2i32(aY < 0)^base.B2i32(aZ < d) != 0 {
		goto f
	}
	cw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if cw <= T {
		h = d
		i = f
		goto c
	}
	a0 = e + -1
	*(*int32)(unsafe.Add(a, uint32(b+12))) = a0
	if 1^base.B2i32(a0 < e) == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	c = p
	goto a
q:
	bG = *(*int32)(unsafe.Add(a, uint32(l0)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+196))
	bI = m.T0[bH].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, l2)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < bK {
		c = g
		goto a
	}
	v = bI
	goto j
r:
	aa = v
	goto s
u:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ag = af + d
	*(*int32)(unsafe.Add(a, uint32(b+24))) = ag
	if base.B2i32(d < 0)^base.B2i32(ag < af) != 0 {
		goto ac
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b)+24))
	c = bW
	goto a
t:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+105)))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if ab|bP&8 != 0 {
		goto ad
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+200))
	ac = m.T0[bS].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, e, v, l2)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ac
	ad = 0
	bU = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ad < bU {
		c = ad
		goto a
	}
	x = ac
ae:
	ae = x + d
	*(*int32)(unsafe.Add(a, uint32(b+24))) = ae
	if base.B2i32(d < 0)^base.B2i32(ae < x) != 0 {
		goto af
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b)+24))
	c = bV
	goto a
ad:
	if 0 < base.I32_extend8_s(ab) {
		goto ag
	}
	w = 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	x = w
	goto ae
ag:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	w = bQ
	goto ah
af:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	c = 0
	goto a
ac:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	c = g
	goto a
e:
	b3 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	an = 7
	A = base.I32_rem_s(b3, an)
	if A < 0 {
		goto ai
	}
	ao = A
aj:
	k = ao
	goto d
ak:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = am
	b2 = Fn25721(m, am, -1, j+12)
	a = m.M
	if b2 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	k = 0
	goto d
v:
	aj = 0
	if aj < y {
		goto al
	}
	ak = aj
am:
	if ak < ai {
		goto ak
	}
	goto w
al:
	ak = y
	goto am
ai:
	ao = A + an
	goto aj
x:
	ap = 8
	goto y
z:
	f = C + 7
	goto A
l:
	c = p
	goto a
g:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a9 = u + a8
	*(*int32)(unsafe.Add(a, uint32(b+28))) = a9
	if base.B2i32(a8 < 0)^base.B2i32(a9 < u) != 0 {
		goto an
	}
	cF = *(*int32)(unsafe.Add(a, uint32(b)+28))
	c = cF
	goto a
B:
	if 2147483647 <= uint32(r) {
		goto ao
	}
	ar = s
ap:
	b5 = int32(*(*int8)(unsafe.Add(a, uint32(l0)+108)))
	if 0 < b5 {
		goto aq
	}
	as = 1
ar:
	bd = base.I64_extend_i32_s(as-1) * base.I64_extend_i32_s(int32(7))
	*(*uint32)(unsafe.Add(a, uint32(b+20))) = uint32(bd)
	if base.B2i32(uint64(bd-2147483648) < 18446744069414584320) == 0 {
		goto as
	}
at:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	c = 0
	goto a
ao:
	aq = r + 8
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aq
	ar = aq
	goto ap
au:
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+144))
	b8 = m.T0[b7].(func(*base.Module, int32, int32, int32) int32)(m, l0, 0, l2)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto b
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l0)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+164))
	cc = m.T0[cb].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, e, b8, l2)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto b
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < ce {
		c = D
		goto a
	}
	aw = base.I32_div_s(cc-ar, int32(7))
	ax = E + 1
	ay = aw + ax
	*(*int32)(unsafe.Add(a, uint32(b+20))) = ay
	if base.B2i32(ax < 0)^base.B2i32(ay < aw) != 0 {
		goto m
	}
	cf = *(*int32)(unsafe.Add(a, uint32(b)+20))
	be = base.I64_extend_i32_s(int32(7)) * base.I64_extend_i32_s(cf)
	*(*uint32)(unsafe.Add(a, uint32(b+20))) = uint32(be)
	if uint64(be-2147483648) < 18446744069414584320 {
		goto m
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aB = az + aA
	*(*int32)(unsafe.Add(a, uint32(b+24))) = aB
	if base.B2i32(aA < 0)^base.B2i32(aB < az) == 0 {
		u = d
		goto g
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	c = D
	goto a
aq:
	D = 0
	E = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if E < D {
		goto au
	}
	as = E
	goto ar
as:
	at = *(*int32)(unsafe.Add(a, uint32(b)+24))
	au = *(*int32)(unsafe.Add(a, uint32(b)+20))
	av = at + au
	*(*int32)(unsafe.Add(a, uint32(b+24))) = av
	if base.B2i32(au < 0)^base.B2i32(av < at) == 0 {
		u = d
		goto g
	}
	goto at
c:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+143)))
	if 7-i < cC {
		goto av
	}
aw:
	Y = *(*int32)(unsafe.Add(a, uint32(l0+4+l1<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Y
	a4 = Y + -1
	*(*int32)(unsafe.Add(a, uint32(b+20))) = a4
	if 1^base.B2i32(a4 < Y) != 0 {
		goto n
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bm = base.I64_extend_i32_s(cE) * base.I64_extend_i32_s(int32(7))
	*(*uint32)(unsafe.Add(a, uint32(b+20))) = uint32(bm)
	if uint64(bm-2147483648) < 18446744069414584320 {
		goto n
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a7 = a5 + a6
	*(*int32)(unsafe.Add(a, uint32(b+24))) = a7
	if base.B2i32(a6 < 0)^base.B2i32(a7 < a5) == 0 {
		u = h
		goto g
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	c = 0
	goto a
C:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+117)))
	if ch == 0 {
		goto X
	}
	goto D
E:
	aT = 24
	goto W
H:
	O = 0
	goto L
J:
	N = J
	goto K
M:
	aN = l
	Q = l
	goto R
N:
	aL = P
	goto O
P:
	aM = P
	goto Q
S:
	aO = O
	goto T
U:
	if o == 24 {
		aD = aS
		F = F + 384
		G = aR
		goto F
	}
	goto V
Y:
	if bh < 0 {
		goto ax
	}
	aU = 1
ay:
	U = (base.I32_wrap_i64(bh)+aU)&255 - B
	if U < 0 {
		goto az
	}
	q = U
aA:
	if q <= 0 {
		h = d
		i = f
		goto c
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+143)))
	if 7-q < cq {
		h = d
		i = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k - q + 1
	h = T
	i = q
	goto c
ax:
	aU = 8
	goto ay
az:
	q = U + 7
	goto aA
Z:
	aV = r + 8
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aV
	V = aV
	goto aa
ab:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a1 = 0
	cy = *(*int32)(unsafe.Add(a, uint32(l0)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+160))
	bj = m.T0[cz].(func(*base.Module, int32, int32, int32, int32, int32) int64)(m, l0, cx, a1, a1, l2)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto b
	}
	a2 = base.I32_wrap_i64(bj)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a2
	cB = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < cB {
		goto l
	}
	bk = 32
	bl = base.I64_rem_s((bj<<(uint(bk)%64)+4294967296)>>(uint(bk)%64)+1, int64(7))
	if bl < 0 {
		goto aB
	}
	a3 = 1
aC:
	W = (a3+base.I32_wrap_i64(bl))&255 - B
	if W < 0 {
		goto aD
	}
	X = W
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k - X + 1
	h = a2
	i = X
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto l
aB:
	a3 = 8
	goto aC
aD:
	X = W + 7
	goto aE
av:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cD + 7
	goto aw
an:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	c = 0
	goto a
}
func Fn22870(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var H, az, aA, aB, o, aC, d, aD, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, f, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, I int32
	var bg, bh, bi, bj, bk, bl, bm, c, bn, bo, bp, g, bq, w, br, t int32
	var bs, bt, bu, b, bv, bw, J, bx, by, bz, bA, K, L, N, bB, O int32
	var bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, P int32
	var Q, bR, R, p, h, x, S, y, z, A, B, T, C, U, D, V int32
	var W, X, Y, u, Z, aa, ab, ac, bS, ad, E, ae, af, i, bT, bU int32
	var bV, bW, ag, bX, bY, bZ, b0, ah, b1, ai, aj, ak, b2, al, b3, b4 int32
	var b5, b6, am, b7, b8, b9, an, ca, cb, j, k, F, v, cc, cd, ce int32
	var q, ao, cf, ap, cg, ch, ci, aq, cj, ar, as, at, au, ck, av, cl int32
	var cm, cn, aw, co, cp, cq, ax, cr, cs, l, n, G, r, ct, cu, cv int32
	var s, ay, e, cw int32
	H = 0
	az = m.G0
	m.G0 = az - 32
	aA = m.G0
	if aA < H {
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aB <= 0 {
		goto j
	}
	ay = 0
k:
	e = ay
b:
	cw = m.G0
	m.G0 = cw + 32
	return e
i:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	if 24 <= uint32(l1) {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch l1 - 5 {
	case 0:
		goto m
	case 1:
		goto n
	case 2, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16:
		goto o
	default:
	case 18:
		goto p
	}
	bm = *(*int32)(unsafe.Add(a, uint32(o)+80))
	c = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+64))
	g = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	w = 0
	br = m.G0
	t = br - 16
	m.G0 = t
	bs = *(*int32)(unsafe.Add(a, uint32(l2)))
	if w < bs {
		s = w
		goto f
	}
	if 24 <= uint32(l1) {
		goto q
	}
	if c == g {
		goto r
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	b = m.T0[bu].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if b == 0 {
		goto s
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < bw {
		goto c
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if J&1 == 0 {
		goto t
	}
	O = J
u:
	if O&2 != 0 {
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+128))
	m.T0[bD].(func(*base.Module, int32, int32))(m, b, l2)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < bF {
		goto c
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	bH = bG | 6
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(bH)
c:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	bJ = bI | 16
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(bJ)
	bK = *(*int32)(unsafe.Add(a, uint32(b)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+148))
	m.T0[bL].(func(*base.Module, int32, int32, int32, int32))(m, b, l1, base.B2i32(g <= c), l2)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if bN&8 != 0 {
		goto v
	}
w:
	P = b + l1<<2
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = c
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	if Q == 127 {
		goto x
	}
	E = Q
y:
	ae = 4
	af = P + ae
	i = 1
	bT = E + i
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(bT)
	*(*uint8)(unsafe.Add(a, uint32(l1+b)+100)) = uint8(E)
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	bV = bU & 244
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(bV)
	bW = base.B2i32(c < g)
	ag = 0
	bX = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ag < bX {
		j = i
		k = ag
		goto d
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+124))
	m.T0[bZ].(func(*base.Module, int32, int32))(m, b, l2)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	ah = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ah < b1 {
		j = i
		k = ah
		goto d
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if ai&20 == 4 {
		goto z
	}
	aj = -12
A:
	ak = aj & ai
	b2 = ak | 1
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(b2)
	al = 0
	b3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if al < b3 {
		j = i
		k = al
		goto d
	}
	if ak&2 == 0 {
		goto B
	}
C:
	cb = *(*int32)(unsafe.Add(a, uint32(af)))
	j = 0
	k = cb
d:
	if bW&(base.B2i32(l1 != ae)&base.B2i32(k != c)) != 0 {
		goto D
	}
	if j != 0 {
		goto E
	}
	if c < g {
		goto F
	}
	F = -1
G:
	v = c
H:
	cc = *(*int32)(unsafe.Add(a, uint32(b)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+28))
	m.T0[cd].(func(*base.Module, int32, int32, int32, int32))(m, b, l1, F, l2)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	q = 1
	ao = 0
	cf = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ao < cf {
		l = q
		n = ao
		goto e
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if ap&1 == 0 {
		goto I
	}
	av = ap
J:
	if av&2 == 0 {
		goto K
	}
h:
	cs = *(*int32)(unsafe.Add(a, uint32(af)))
	l = 0
	n = cs
e:
	G = v + F
	if n != G {
		r = v
		goto g
	}
	if l != 0 {
		r = v
		goto g
	}
	if g != G {
		v = G
		goto H
	}
	r = g
g:
	ct = *(*int32)(unsafe.Add(a, uint32(b)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	m.T0[cu].(func(*base.Module, int32))(m, b)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	s = r
f:
	m.G0 = t + 16
	ay = s
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	e = 0
	goto b
p:
	bd = *(*int32)(unsafe.Add(a, uint32(o)+112))
	be = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, l0, l2)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	if be != 0 {
		goto L
	}
	bj = *(*int32)(unsafe.Add(a, uint32(I)+80))
	bk = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, l0, 23)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	e = bk
	goto b
o:
	ba = *(*int32)(unsafe.Add(a, uint32(o)+64))
	bb = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	e = bb
	goto b
n:
	aU = *(*int32)(unsafe.Add(a, uint32(o)+12))
	f = m.T0[aU].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if f == 0 {
		goto M
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+140)))
	aX = aW | 16
	*(*uint8)(unsafe.Add(a, uint32(f)+140)) = uint8(aX)
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+148))
	m.T0[aZ].(func(*base.Module, int32, int32, int32, int32))(m, f, 6, 0, l2)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = Fn22823(m, f, 19, l2)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+168))
	a5 = m.T0[a4].(func(*base.Module, int32, int32, int32) int32)(m, l0, a1, l2)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(f)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	m.T0[a8].(func(*base.Module, int32))(m, f)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	e = a5
	goto b
m:
	aC = *(*int32)(unsafe.Add(a, uint32(o)+12))
	d = m.T0[aC].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if d == 0 {
		goto N
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+140)))
	aF = aE | 16
	*(*uint8)(unsafe.Add(a, uint32(d)+140)) = uint8(aF)
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+148))
	m.T0[aH].(func(*base.Module, int32, int32, int32, int32))(m, d, 5, 0, l2)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = Fn22823(m, d, 19, l2)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = Fn22823(m, d, 2, l2)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+164))
	aP = m.T0[aO].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, aJ, aL, l2)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	m.T0[aS].(func(*base.Module, int32))(m, d)
	a = m.M
	aT = m.ExcPending
	if aT == 0 {
		e = aP
		goto b
	}
a:
	return 0
N:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	e = 0
	goto b
M:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	e = 0
	goto b
L:
	bg = *(*int32)(unsafe.Add(a, uint32(I)+64))
	bh = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, l0, 23)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	e = bh
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	s = w
	goto f
r:
	s = c
	goto f
s:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	s = c
	goto f
t:
	bx = *(*int32)(unsafe.Add(a, uint32(b)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+124))
	m.T0[by].(func(*base.Module, int32, int32))(m, b, l2)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < bA {
		goto c
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if K&20 == 4 {
		goto O
	}
	L = -12
P:
	N = L&K | 1
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(N)
	bB = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < bB {
		goto c
	}
	O = N
	goto u
O:
	L = -10
	goto P
v:
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 0
	bO = *(*int32)(unsafe.Add(a, uint32(b)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+128))
	m.T0[bP].(func(*base.Module, int32, int32))(m, b, t+12)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto w
x:
	bR = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(bR)
	R = H
Q:
	p = int32(*(*int8)(unsafe.Add(a, uint32(b)+124)))
	h = 0
	x = 127
	S = -1
R:
	y = h + b
	z = int32(*(*int8)(unsafe.Add(a, uint32(y+102))))
	A = int32(*(*int8)(unsafe.Add(a, uint32(y+101))))
	B = int32(*(*int8)(unsafe.Add(a, uint32(y+100))))
	T = base.B2i32(p < B) & base.B2i32(B < x)
	if T != 0 {
		goto S
	}
	C = x
T:
	U = base.B2i32(p < A) & base.B2i32(A < C)
	if U != 0 {
		goto U
	}
	D = C
V:
	V = base.B2i32(p < z) & base.B2i32(z < D)
	if V != 0 {
		goto W
	}
	W = D
X:
	if T != 0 {
		goto Y
	}
	X = S
Z:
	if U != 0 {
		goto aa
	}
	Y = X
ab:
	if V != 0 {
		goto ac
	}
	u = Y
ad:
	Z = h + 3
	if Z != 24 {
		h = Z
		x = W
		S = u
		goto R
	}
	if u < 0 {
		ad = p
		goto ae
	}
	aa = 1
	ab = p + aa
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(ab)
	*(*uint8)(unsafe.Add(a, uint32(u+(b+100)))) = uint8(ab)
	ac = R + aa
	if ac != 24 {
		R = ac
		goto Q
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	ad = bS
ae:
	E = ad + 1
	goto y
S:
	C = B
	goto T
U:
	D = A
	goto V
W:
	W = z
	goto X
Y:
	X = h
	goto Z
aa:
	Y = h + 1
	goto ab
ac:
	u = h + 2
	goto ad
z:
	aj = -10
	goto A
B:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+128))
	m.T0[b5].(func(*base.Module, int32, int32))(m, b, l2)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	am = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if am < b7 {
		j = i
		k = am
		goto d
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	b9 = b8 | 6
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(b9)
	an = 0
	ca = *(*int32)(unsafe.Add(a, uint32(l2)))
	if an < ca {
		j = i
		k = an
		goto d
	}
	goto C
D:
	r = c
	goto g
E:
	r = c
	goto g
F:
	F = 1
	goto G
I:
	cg = *(*int32)(unsafe.Add(a, uint32(b)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+124))
	m.T0[ch].(func(*base.Module, int32, int32))(m, b, l2)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	aq = 0
	cj = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aq < cj {
		l = q
		n = aq
		goto e
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if ar&20 == 4 {
		goto af
	}
	as = -12
ag:
	at = as&ar | 1
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(at)
	au = 0
	ck = *(*int32)(unsafe.Add(a, uint32(l2)))
	if au < ck {
		l = q
		n = au
		goto e
	}
	av = at
	goto J
af:
	as = -10
	goto ag
K:
	cl = *(*int32)(unsafe.Add(a, uint32(b)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+128))
	m.T0[cm].(func(*base.Module, int32, int32))(m, b, l2)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	aw = 0
	co = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aw < co {
		l = q
		n = aw
		goto e
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	cq = cp | 6
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(cq)
	ax = 0
	cr = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ax < cr {
		l = q
		n = ax
		goto e
	}
	goto h
	goto h
}
func Fn24058(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var d, at, b, au, K, L, c, av, aw, ax, ay, az, aA, aB, p, aC int32
	var r, aD, aE, aF, aG, aH, aI, aJ, aK, aL, z, aM, s, aN, A, aO int32
	var t, aP, aQ, N, B, aR, O, P, aS, Q, R, h, aT, aU, aV, aW int32
	var S, aX, aY, g, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba int32
	var bb, bc, bd, be, bf, bg, bh, bi, bj, T, bk, bl, bm, C, bn, bo int32
	var D, bp, u, bq, br, U, E, bs, V, W, bt, X, Y, i, bu, bv int32
	var bw, bx, Z, by, bz, n, bA, aa, bB, bC, bD, bE, bF, bG, ab, bH int32
	var bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX int32
	var bY, bZ, b0, b1, b2, b3, b4, b5, ac, b6, b7, b8, F, b9, ca, G int32
	var cb, v, cc, cd, ad, H, ce, ae, af, cf, ag, ah, j, cg, ch, ci int32
	var cj, ai, ck, cl, o, cm, cn, co, cp, cq, aj, cr, cs, ct, cu, cv int32
	var cw, cx, cy, cz, I, cA, cB, cC, ak, cD, cE, cF, cG, cH, cI, cJ int32
	var cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, f, e, J, cU, cV, cW int32
	var cX, cY, cZ, al, k, l, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9 int32
	var da, db int32
	var am int64
	var q, an, ao, w, dc, dd, ap, aq, x, de, df, ar, as, y, dg float64
	_, _, _, _, _, _, _ = a4, bF, cp, cX, c0, c2, da
	d = 0
	at = m.G0
	b = at - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l3))) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	*(*int32)(unsafe.Add(a, uint32(l4))) = d
	au = *(*int32)(unsafe.Add(a, uint32(l5)))
	if au <= d {
		goto o
	}
p:
	m.G0 = b + 192
	return
o:
	K = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+124)) = uint16(K)
	L = 24307284
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = L
	*(*uint16)(unsafe.Add(a, uint32(b)+60)) = uint16(K)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	c = b + 32
	am = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = am
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = am
	*(*int32)(unsafe.Add(a, uint32(c))) = 23941220
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+56))
	ax = m.T0[aw].(func(*base.Module, int32, float64, int32, int32) int32)(m, l0, l1, 0, c)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax != 0 {
		goto q
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l0)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+60))
	cI = m.T0[cH].(func(*base.Module, int32, float64, int32, int32) int32)(m, l0, l1, 1, c)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if cI != 0 {
		goto r
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+24))
	m.T0[cR].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, l0, l1, 0, b+188, b+184, l5)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < cT {
		k = d
		l = d
		goto c
	}
	f = d
	e = d
b:
	J = Fn25405(m, 76)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	if J != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l2))) = J
	if e == 0 {
		goto u
	}
	if f == 0 {
		goto v
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if cZ != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = e
	*(*int32)(unsafe.Add(a, uint32(l4))) = f
x:
	al = 0
	k = al
	l = al
c:
	c0 = Fn24915(m, c)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	c2 = Fn26647(m, b+56)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	if l != 0 {
		goto y
	}
z:
	if k != 0 {
		goto A
	}
g:
	da = Fn26647(m, b+120)
	a = m.M
	db = m.ExcPending
	if db == 0 {
		goto p
	}
a:
	return
q:
	az = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Fn24878(m, az, b+120)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	p = *(*int32)(unsafe.Add(a, uint32(aB)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = p
	aC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = *(*int32)(unsafe.Add(a, uint32(aC)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = r
	q = *(*float64)(unsafe.Add(a, uint32(c)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+72))
	if aE == 0 {
		goto B
	}
C:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+72))
	if aI == 0 {
		f = d
		e = d
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+72))
	if base.F64_gt(base.F64_add(l1, float64(3.1536e+10)), q) == 0 {
		f = d
		e = d
		goto b
	}
	if aK != 0 {
		f = d
		e = d
		goto b
	}
D:
	an = base.F64_add(base.F64_add(q, base.F64_convert_i32_s(p)), base.F64_convert_i32_s(r))
	aL = m.G0
	z = aL - 16
	m.G0 = z
	aM = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < aM {
		goto h
	}
	ao = float64(8.64e+07)
	w = base.F64_floor(base.F64_div(an, ao))
	*(*int32)(unsafe.Add(a, uint32(b+24))) = base.I32_trunc_sat_f64_s(base.F64_sub(base.F64_floor(an), base.F64_mul(w, ao)))
	if base.F64_lt(w, float64(-2.147483648e+09))|base.F64_gt(w, float64(2.147483647e+09)) != 0 {
		goto E
	}
	Fn23281(m, base.I32_trunc_sat_f64_s(w), b+28, b+23, b+22, b+21, z+14, l5)
	a = m.M
h:
	m.G0 = z + 16
	s = 0
	aN = *(*int32)(unsafe.Add(a, uint32(l5)))
	if s < aN {
		k = d
		l = s
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aO = int32(*(*int8)(unsafe.Add(a, uint32(b)+23)))
	t = int32(*(*int8)(unsafe.Add(a, uint32(b)+22)))
	if uint32(t-22) <= 6 {
		goto F
	}
	P = 7
	aS = base.I32_div_s(t+6, P)
	if uint32(t-29) < uint32(P) {
		goto G
	}
	Q = aS
H:
	R = Q
I:
	h = Fn25405(m, 32)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if h != 0 {
		goto J
	}
K:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Fn24878(m, aX, b+56)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	g = Fn25405(m, 88)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if g != 0 {
		goto L
	}
M:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+68))
	if p != a7 {
		goto d
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+56))
	ba = m.T0[a9].(func(*base.Module, int32, float64, int32, int32) int32)(m, l0, q, 0, c)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba == 0 {
		goto d
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+72))
	if bd == 0 {
		goto N
	}
O:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if bh == 0 {
		goto d
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+72))
	if bj != 0 {
		goto d
	}
P:
	dc = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_lt(dc, base.F64_add(q, float64(3.1536e+10))) == 0 {
		goto d
	}
	dd = *(*float64)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(T)+68))
	bl = *(*int32)(unsafe.Add(a, uint32(T)+72))
	ap = base.F64_add(base.F64_add(dd, base.F64_convert_i32_s(bk)), base.F64_convert_i32_s(bl))
	bm = m.G0
	C = bm - 16
	m.G0 = C
	bn = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < bn {
		goto i
	}
	aq = float64(8.64e+07)
	x = base.F64_floor(base.F64_div(ap, aq))
	*(*int32)(unsafe.Add(a, uint32(b+24))) = base.I32_trunc_sat_f64_s(base.F64_sub(base.F64_floor(ap), base.F64_mul(x, aq)))
	if base.F64_lt(x, float64(-2.147483648e+09))|base.F64_gt(x, float64(2.147483647e+09)) != 0 {
		goto Q
	}
	Fn23281(m, base.I32_trunc_sat_f64_s(x), b+28, b+23, b+22, b+21, C+14, l5)
	a = m.M
i:
	m.G0 = C + 16
	bo = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < bo {
		k = g
		l = s
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bp = int32(*(*int8)(unsafe.Add(a, uint32(b)+23)))
	u = int32(*(*int8)(unsafe.Add(a, uint32(b)+22)))
	if uint32(u-22) <= 6 {
		goto R
	}
	W = 7
	bt = base.I32_div_s(u+6, W)
	if uint32(u-29) < uint32(W) {
		goto S
	}
	X = bt
T:
	Y = X
U:
	i = Fn25405(m, 32)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if i != 0 {
		goto V
	}
W:
	by = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Fn24878(m, by, b+56)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	n = Fn25405(m, 88)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if n != 0 {
		goto X
	}
Y:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(ab)+68))
	bI = *(*int32)(unsafe.Add(a, uint32(ab)+72))
	bJ = *(*int32)(unsafe.Add(a, uint32(n)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+40))
	bL = m.T0[bK].(func(*base.Module, int32, float64, int32, int32, int32, int32) int32)(m, n, l1, bH, bI, 1, b+8)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if bL == 0 {
		goto e
	}
	de = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if base.F64_gt(de, l1) != 0 {
		goto e
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+68))
	if p != bO {
		goto e
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+72))
	if r == bQ {
		ak = n
		goto j
	}
e:
	bR = *(*int32)(unsafe.Add(a, uint32(n)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	m.T0[bS].(func(*base.Module, int32))(m, n)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
d:
	bU = *(*int32)(unsafe.Add(a, uint32(l0)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+60))
	bW = m.T0[bV].(func(*base.Module, int32, float64, int32, int32) int32)(m, l0, l1, 1, c)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if bW == 0 {
		goto f
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+72))
	if bZ == 0 {
		goto Z
	}
aa:
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+72))
	if b3 == 0 {
		goto f
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+72))
	if b5 != 0 {
		goto f
	}
ab:
	df = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(ac)+68))
	b7 = *(*int32)(unsafe.Add(a, uint32(ac)+72))
	ar = base.F64_add(base.F64_add(df, base.F64_convert_i32_s(b6)), base.F64_convert_i32_s(b7))
	b8 = m.G0
	F = b8 - 16
	m.G0 = F
	b9 = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < b9 {
		goto k
	}
	as = float64(8.64e+07)
	y = base.F64_floor(base.F64_div(ar, as))
	*(*int32)(unsafe.Add(a, uint32(b+24))) = base.I32_trunc_sat_f64_s(base.F64_sub(base.F64_floor(ar), base.F64_mul(y, as)))
	if base.F64_lt(y, float64(-2.147483648e+09))|base.F64_gt(y, float64(2.147483647e+09)) != 0 {
		goto ac
	}
	Fn23281(m, base.I32_trunc_sat_f64_s(y), b+28, b+23, b+22, b+21, F+14, l5)
	a = m.M
k:
	m.G0 = F + 16
	ca = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < ca {
		k = g
		l = s
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cb = int32(*(*int8)(unsafe.Add(a, uint32(b)+23)))
	v = int32(*(*int8)(unsafe.Add(a, uint32(b)+22)))
	if uint32(v-22) <= 6 {
		goto ad
	}
	af = 7
	cf = base.I32_div_s(v+6, af)
	if uint32(v-29) < uint32(af) {
		goto ae
	}
	ag = cf
af:
	ah = ag
ag:
	j = Fn25405(m, 32)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if j != 0 {
		goto ah
	}
ai:
	ck = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Fn24878(m, ck, b+56)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	o = Fn25405(m, 88)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if o != 0 {
		goto aj
	}
ak:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cr = *(*int32)(unsafe.Add(a, uint32(aj)+68))
	cs = *(*int32)(unsafe.Add(a, uint32(aj)+72))
	ct = *(*int32)(unsafe.Add(a, uint32(o)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+36))
	cv = m.T0[cu].(func(*base.Module, int32, float64, int32, int32, int32, int32) int32)(m, o, l1, cr, cs, 0, b+8)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if cv != 0 {
		goto al
	}
am:
	cx = *(*int32)(unsafe.Add(a, uint32(o)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	m.T0[cy].(func(*base.Module, int32))(m, o)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
f:
	I = 0
	if g == I {
		goto an
	}
	cA = *(*int32)(unsafe.Add(a, uint32(g)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	m.T0[cB].(func(*base.Module, int32))(m, g)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	f = I
	e = 0
	goto b
ao:
	if base.F64_gt(base.F64_add(l1, float64(3.1536e+10)), q) == 0 {
		f = d
		e = d
		goto b
	}
	goto D
B:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+72))
	if aG != 0 {
		goto ao
	}
	goto C
E:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	goto h
F:
	if A&3 != 0 {
		B = 0
		goto l
	}
	aP = base.I32_rem_s(A, int32(100))
	if aP != 0 {
		B = 12
		goto l
	}
	aQ = base.I32_rem_s(A, int32(400))
	if aQ != 0 {
		goto ap
	}
	N = 12
aq:
	B = N
l:
	aR = int32(*(*int8)(unsafe.Add(a, uint32(B+aO)+uint32(_consts[161]))))
	if aR < t+7 {
		goto ar
	}
	O = 4
as:
	R = O
	goto I
ap:
	N = 0
	goto aq
ar:
	O = -1
	goto as
G:
	Q = -1
	goto H
J:
	aU = int32(*(*int8)(unsafe.Add(a, uint32(b)+23)))
	aV = int32(*(*int8)(unsafe.Add(a, uint32(b)+21)))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+24))
	S = 0
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = S
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 1
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aW
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aV
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(h))) = 23919604
	goto K
L:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a3 = *(*int32)(unsafe.Add(a, _consts[162]))
	a4 = Fn24888(m, g, b+56, p, a1, h, a2, a3)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto M
j:
	Fn24878(m, g, b+120)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, uint32(g)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(g)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cF
	f = ak
	e = g
	goto b
N:
	be = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+72))
	if bf != 0 {
		goto P
	}
	goto O
Q:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	goto i
R:
	if D&3 != 0 {
		E = 0
		goto m
	}
	bq = base.I32_rem_s(D, int32(100))
	if bq != 0 {
		E = 12
		goto m
	}
	br = base.I32_rem_s(D, int32(400))
	if br != 0 {
		goto at
	}
	U = 12
au:
	E = U
m:
	bs = int32(*(*int8)(unsafe.Add(a, uint32(E+bp)+uint32(_consts[161]))))
	if bs < u+7 {
		goto av
	}
	V = 4
aw:
	Y = V
	goto U
at:
	U = 0
	goto au
av:
	V = -1
	goto aw
S:
	X = -1
	goto T
V:
	bv = int32(*(*int8)(unsafe.Add(a, uint32(b)+23)))
	bw = int32(*(*int8)(unsafe.Add(a, uint32(b)+21)))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = Z
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 1
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = bx
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = bw
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = bv
	*(*int32)(unsafe.Add(a, uint32(i))) = 23919604
	goto W
X:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bB = *(*int32)(unsafe.Add(a, uint32(aa)+68))
	bC = *(*int32)(unsafe.Add(a, uint32(aa)+72))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bE = *(*int32)(unsafe.Add(a, _consts[162]))
	bF = Fn24888(m, n, b+56, bB, bC, i, bD-1, bE)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto Y
Z:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+72))
	if b1 != 0 {
		goto ab
	}
	goto aa
ac:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	goto k
ad:
	if G&3 != 0 {
		H = 0
		goto n
	}
	cc = base.I32_rem_s(G, int32(100))
	if cc != 0 {
		H = 12
		goto n
	}
	cd = base.I32_rem_s(G, int32(400))
	if cd != 0 {
		goto ax
	}
	ad = 12
ay:
	H = ad
n:
	ce = int32(*(*int8)(unsafe.Add(a, uint32(H+cb)+uint32(_consts[161]))))
	if ce < v+7 {
		goto az
	}
	ae = 4
aA:
	ah = ae
	goto ag
ax:
	ad = 0
	goto ay
az:
	ae = -1
	goto aA
ae:
	ag = -1
	goto af
ah:
	ch = int32(*(*int8)(unsafe.Add(a, uint32(b)+23)))
	ci = int32(*(*int8)(unsafe.Add(a, uint32(b)+21)))
	cj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = ai
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 1
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = cj
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ci
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ch
	*(*int32)(unsafe.Add(a, uint32(j))) = 23919604
	goto ai
aj:
	cn = *(*int32)(unsafe.Add(a, uint32(g)+80))
	co = *(*int32)(unsafe.Add(a, _consts[162]))
	cp = Fn24888(m, o, b+56, p, r, j, cn-1, co)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto ak
al:
	dg = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if base.F64_le(dg, q) == 0 {
		ak = o
		goto j
	}
	goto am
an:
	f = I
	e = 0
	goto b
r:
	cK = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Fn24878(m, cK, b+120)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cP
	f = d
	e = d
	goto b
s:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+188))
	cW = *(*int32)(unsafe.Add(a, uint32(b)+184))
	cX = Fn24881(m, J, b+120, cV, cW)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	goto t
u:
	k = e
	l = f
	goto c
v:
	k = e
	l = f
	goto c
w:
	*(*int32)(unsafe.Add(a, uint32(l4))) = e
	*(*int32)(unsafe.Add(a, uint32(l3))) = f
	goto x
y:
	c4 = *(*int32)(unsafe.Add(a, uint32(l)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+4))
	m.T0[c5].(func(*base.Module, int32))(m, l)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto z
A:
	c7 = *(*int32)(unsafe.Add(a, uint32(k)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	m.T0[c8].(func(*base.Module, int32))(m, k)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn24185(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var d, a9, b, ba, bb, u, H, j, ae, bc, af, bd, e, v, w, ag int32
	var ah, ai, aj, ak, al, am, an, I, J, ao, ap, aq, ar, as, x, y int32
	var be, K, L, i, N, at, au, av, O, bf, P, aw, k, ax, ay, bg int32
	var bh, az, Q, aA, c, R, S, f, aB, aC, T, aD, g, h, aE, U int32
	var aF, bi, aG, aH, aI, aJ, V, aK, aL, bj, l, aM, aN, W, aO, bk int32
	var aP, aQ, aR, X, bl, Y, aS, n, aT, o, z, p, A, q, B, aU int32
	var bm, C, aV, D, aW, Z, bn, aa, aX, ab, aY, aZ, ac, r, s, a0 int32
	var E, F, ad, a1, bo, bp, a2, a3, a4, a5, t, bq, br, G, bs, bt int32
	var bu, bv, a6, bw, bx, a7, a8, by int32
	d = 0
	a9 = m.G0
	b = a9 - 256
	m.G0 = b
	ba = *(*int32)(unsafe.Add(a, uint32(l5)))
	if d < ba {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = 0
	switch l2 {
	case 0:
		goto a
	case 1:
		goto k
	default:
	}
l:
	base.MemoryFill(m, b, int32(0), int32(256))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	j = u + H<<1
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(j+28))))
	if ae != 0 {
		goto m
	}
n:
	af = int32(*(*uint16)(unsafe.Add(a, uint32(j+30))))
	if af != 0 {
		goto o
	}
p:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if l2 <= 0 {
		x = d
		goto f
	}
	if l2 != 1 {
		goto q
	}
	ao = d
	ap = d
r:
	aq = *(*int32)(unsafe.Add(a, uint32(l1+ao<<2)))
	ar = 4096
	if aq&-8 == ar {
		goto s
	}
	as = 0
t:
	x = as | ap
f:
	y = int32(*(*uint16)(unsafe.Add(a, uint32(e+v<<1-2))))
	be = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	K = j
	L = d
	i = be
u:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	if N == 0 {
		k = i
		goto g
	}
	if int32(uint32(x)>>(uint(L)%32))&1 != 0 {
		k = i
		goto g
	}
	at = e + N<<1
	au = int32(*(*uint16)(unsafe.Add(a, uint32(at))))
	av = 255
	if uint32(au&av) < uint32(i&av) {
		goto v
	}
	O = i
w:
	bf = int32(uint32(O) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(N+b))) = uint8(bf)
	P = 65280
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(at+2))))
	k = O&P + (aw&P - au&P | aw&255)
g:
	ax = L + 1
	if ax != 8 {
		K = K + 2
		L = ax
		i = k
		goto u
	}
	ay = 0
	if x != 0 {
		goto c
	}
	if l3 != 0 {
		goto c
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bg != 25 {
		goto c
	}
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(u)+50)))
	az = int32(*(*uint16)(unsafe.Add(a, uint32(e+bh<<1))))
	Q = az
	aA = (az - k) & 65280
x:
	if l2 <= 0 {
		o = Q
		z = ay
		p = y
		goto b
	}
	c = Q
	R = l1
	S = 0
y:
	f = *(*int32)(unsafe.Add(a, uint32(R)))
	if f != -1 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
a:
	m.G0 = b + 256
	return
k:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bb == 103 {
		goto a
	}
	goto l
m:
	bc = 255
	*(*uint8)(unsafe.Add(a, uint32(ae+b))) = uint8(bc)
	goto n
o:
	bd = 255
	*(*uint8)(unsafe.Add(a, uint32(af+b))) = uint8(bd)
	goto p
q:
	w = l1
	ag = d
	ah = d
A:
	ai = *(*int32)(unsafe.Add(a, uint32(w+4)))
	aj = 4096
	if ai&-8 == aj {
		goto B
	}
	ak = 0
C:
	al = *(*int32)(unsafe.Add(a, uint32(w)))
	am = 4096
	if al&-8 == am {
		goto D
	}
	an = 0
E:
	I = ak | (an | ah)
	J = ag + 2
	if l2&2147483646 != J {
		w = w + 8
		ag = J
		ah = I
		goto A
	}
	if l2&1 == 0 {
		x = I
		goto f
	}
	ao = J
	ap = I
	goto r
B:
	ak = int32(1) << (uint(ai-aj) % 32)
	goto C
D:
	an = int32(1) << (uint(al-am) % 32)
	goto E
s:
	as = int32(1) << (uint(aq-ar) % 32)
	goto t
v:
	O = i + 256
	goto w
c:
	Q = k
	aA = 0
	goto x
b:
	if 3 <= v {
		goto F
	}
	ac = o
G:
	if ac <= p {
		goto H
	}
	if ac-aA <= p {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 15
	goto a
J:
	o = n
	z = ay
	p = y
	goto b
K:
	if f < 0 {
		n = c
		goto d
	}
	if f < H {
		goto L
	}
	if f&2147483640 != 4096 {
		n = c
		goto d
	}
	aN = j + f<<1 + -8192
M:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(aN))))
	if W == 0 {
		n = c
		goto d
	}
	aO = W + b
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if bk != 0 {
		goto N
	}
	aP = e + W<<1
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(aP))))
	aR = 255
	if uint32(aQ&aR) < uint32(c&aR) {
		goto O
	}
	X = c
P:
	bl = int32(uint32(X) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(aO))) = uint8(bl)
	Y = 65280
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(aP+2))))
	n = X&Y + (aS&Y - aQ&Y | aS&255)
d:
	aT = S + 1
	if l2 != aT {
		c = n
		R = R + 4
		S = aT
		goto y
	}
	goto J
z:
	if f != 103 {
		goto K
	}
	aB = 1
	aC = S + aB
	if l2 <= aC {
		o = c
		z = aB
		p = y
		goto b
	}
	T = l2<<2 + l1 - 4
	aD = l2
	g = y
Q:
	h = *(*int32)(unsafe.Add(a, uint32(T)))
	if base.B2i32(h != 103)&base.B2i32(h != -1) == 0 {
		goto R
	}
	if h < 0 {
		l = g
		goto e
	}
	if h < H {
		goto S
	}
	if h&2147483640 != 4096 {
		l = g
		goto e
	}
	aE = j + h<<1 + -8192
T:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
	if U == 0 {
		l = g
		goto e
	}
	aF = U + b
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if bi != 0 {
		goto U
	}
	aG = e + U<<1
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(aG+2))))
	aI = 255
	if uint32(g&aI) < uint32(aH&aI) {
		goto V
	}
	aJ = g
W:
	V = 65280
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(aG))))
	aL = aJ&V + (aK&V - aH&V)
	bj = int32(uint32(aL) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(bj)
	l = aL | aK&255
e:
	aM = aD - 1
	if aC < aM {
		T = T - 4
		aD = aM
		g = l
		goto Q
	}
	o = c
	z = 1
	p = l
	goto b
R:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	goto a
S:
	aE = u + h<<1
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	goto a
V:
	aJ = g + 65280
	goto W
L:
	aN = u + f<<1
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	goto a
O:
	X = c + 256
	goto P
F:
	A = b | 1
	q = o
	B = e + 4
	aU = v - 2
X:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if bm == 0 {
		goto Y
	}
	ab = q
Z:
	aY = 1
	aZ = aU - aY
	if aZ != 0 {
		A = A + aY
		q = ab
		B = B + 2
		aU = aZ
		goto X
	}
	ac = ab
	goto G
Y:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(B-2))))
	if C < q {
		goto aa
	}
	aV = C
ab:
	if z != 0 {
		goto ac
	}
	D = aV
ad:
	aW = 255
	if uint32(C&aW) < uint32(D&aW) {
		goto ae
	}
	Z = D
af:
	bn = int32(uint32(Z) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(bn)
	aa = 65280
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	ab = Z&aa + (aX&aa - C&aa | aX&255)
	goto Z
aa:
	aV = q
	goto ab
ac:
	D = q
	goto ad
ae:
	Z = D + 256
	goto af
H:
	r = 1
	s = 0
	a0 = v
ag:
	E = a0 - 1
	if E <= r {
		goto ah
	}
	F = r
	ad = r << 1
ai:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(F+b))))
	if a1 == 255 {
		goto h
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(bo+ad)+1)))
	a2 = a1 - bp
	if a2 == s {
		goto h
	}
	a5 = a2
	t = F
aj:
	if base.B2i32(s == 0)&base.B2i32(E <= t) != 0 {
		goto i
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	br = int32(*(*uint16)(unsafe.Add(a, uint32(bq+t<<1))))
	G = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if -1 <= G {
		goto ak
	}
al:
	bt = Fn27028(m, l4, G+1, l5)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto j
	}
	if bt == 0 {
		goto i
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	a6 = bv
am:
	bw = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	*(*int32)(unsafe.Add(a, uint32(bw+a6<<2))) = s&65535 | br<<16
	bx = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = bx + 1
i:
	a7 = 1
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if t != a8-a7 {
		r = t + a7
		s = a5
		a0 = a8
		goto ag
	}
	goto a
ah:
	a4 = r
an:
	a5 = s
	t = a4
	goto aj
ao:
	a4 = E
	goto an
h:
	a3 = F + 1
	if E != a3 {
		F = a3
		ad = ad + 2
		goto ai
	}
	goto ao
ak:
	bs = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if G < bs {
		a6 = G
		goto am
	}
	goto al
j:
	return
I:
	Fn24185(m, l0, l1, l2, 1, l4, l5)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto j
	}
	goto a
	goto a
}
func Fn24376(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, a8, l, aa, ab, a9, ba, bb, bc, bd, be, bf, bg, E, q, ac int32
	var F, g, e, ad, ae, bh, bi, bj, af, G, H, ag, n, ah, ai, aj int32
	var ak, al, am, bk, bl, bm, bn, bo, bp, bq, br, bs, r, s, an, f int32
	var I, J, ao, ap, bt, bu, aq, t, ar, u, as, v, at, au, K, av int32
	var aw, ax, L, N, ay, az, aA, aB, aC, aD, aE, aF, bv, bw, bx, by int32
	var bz, bA, bB, bC, aG, O, P, bD, bE, bF, o, c, aH, bG, bH, bI int32
	var aI, bJ, aJ, h, bK, aK, bL, bM, bN, bO, bP, aL, w, aM, aN, x int32
	var y, bQ, aO, Q, bR, bS, bT, b, z, bU, aP, R, bV, bW, bX, S int32
	var aQ, bY, bZ, b0, b1, aR, i, b2, b3, b4, b5, b6, b7, aS, A, b8 int32
	var T, aT, b9, aU, ca, B, cb, aV, cc, j, cd, aW, U, C, aX, aY int32
	var V, aZ, W, a0, X, Y, ce, cf, cg, ch, ci, a1, d int32
	var a2, D, a3, a4, Z, k, a5, a6, cj, ck, cl, cm, cn, a7 int64
	_, _, _, _ = bL, b3, ce, ch
	p = 0
	a8 = m.G0
	l = a8 + -64
	m.G0 = l
	aa = 192
	if l1&aa != aa {
		goto p
	}
	switch l1&15 - 5 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	default:
		d = l1
	}
b:
	m.G0 = l - -64
	return d
p:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(ab)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	a2 = m.T0[ba].(func(*base.Module, int32, int32) int64)(m, ab, l1)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if a2 == 4311744768 {
		d = l1
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bd = Fn24370(m, bc, a2, l0+264)
	a = m.M
	be = m.ExcPending
	if be == 0 {
		d = bd
		goto b
	}
a:
	return 0
s:
	bC = *(*int32)(unsafe.Add(a, uint32(l0)))
	aG = bC + 60
	O = int32(uint32(l1) >> 13)
	P = 0
	if O < P {
		o = P
		goto e
	}
	bD = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	if bD <= O {
		o = P
		goto e
	}
	bE = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(bE+O<<2)))
	o = bF
e:
	c = l0 + 264
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(o)+68))
	bH = Fn24376(m, l0, bG)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	aI = -1
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	if 0 < bJ {
		w = aI
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(aH)+64))
	if 524288 <= aJ {
		goto t
	}
	h = Fn25405(m, 88)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if h != 0 {
		goto u
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < bN {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 7
g:
	Fn27005(m, aH+60, h, c)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < bP {
		goto v
	}
	aL = aJ
w:
	w = aL
f:
	aM = w<<13 | 199
	aN = *(*int32)(unsafe.Add(a, uint32(o)+84))
	if aN < 0 {
		d = aM
		goto b
	}
	x = aN
	y = w
x:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	aO = bQ + 60
	Q = 0
	if x < Q {
		b = Q
		goto h
	}
	bR = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	if bR <= x {
		b = Q
		goto h
	}
	bS = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(bS+x<<2)))
	b = bT
h:
	z = b + 4
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aP = bU + 60
	R = 0
	if y < R {
		S = R
		goto i
	}
	bV = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	if bV <= y {
		S = R
		goto i
	}
	bW = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(bW+y<<2)))
	S = bX
i:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bZ = Fn24376(m, l0, bY)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	if 0 < b1 {
		A = -1
		goto j
	}
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+64))
	if 524288 <= aR {
		goto y
	}
	i = Fn25405(m, 88)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if i != 0 {
		goto z
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < b5 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 7
k:
	Fn27005(m, aQ+60, i, c)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < b7 {
		goto A
	}
	aS = aR
B:
	A = aS
j:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = int32(*(*int16)(unsafe.Add(a, uint32(b)+8)))
	if T < 0 {
		goto C
	}
	aT = T >> 5
D:
	if aT != 0 {
		goto E
	}
	B = 65536
F:
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aV = 2147483647
	cc = m.G0
	j = cc - 16
	m.G0 = j
	cd = *(*int32)(unsafe.Add(a, uint32(z)+8))
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(z)+4)))
	U = base.I32_extend16_s(aW)
	if U < 0 {
		goto G
	}
	C = U >> 5
H:
	if B < C {
		goto I
	}
	aX = C
J:
	aY = 0
	if aY <= B {
		goto K
	}
	V = aY
L:
	if aW&17 == 0 {
		goto M
	}
N:
	X = -2
	Y = b + 10
l:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = Y + V<<1
	ce = Fn26636(m, l, 0, j+12, X)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = cf
	m.G0 = j + 16
	Fn26567(m, cb+304, l)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = Fn26647(m, l)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(S)+84)) = A
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if 0 <= a1 {
		x = a1
		y = A
		goto x
	}
	d = aM
	goto b
r:
	br = *(*int32)(unsafe.Add(a, uint32(l0)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+56))
	r = bs + int32(uint32(l1)>>13)<<3
	s = int32(uint32(l1)>>8) & 31
	if s == 0 {
		goto m
	}
	an = l0 + 16
	f = 0
	I = p
	J = p
O:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ap = f << 3
	a5 = *(*int64)(unsafe.Add(a, uint32(r+ap)))
	bt = *(*int32)(unsafe.Add(a, uint32(ao)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+16))
	a6 = m.T0[bu].(func(*base.Module, int32, int64) int64)(m, ao, a5)
	a = m.M
	if a6 == 4311744768 {
		goto P
	}
	if I&255 != 0 {
		goto d
	}
	if f == 0 {
		goto d
	}
	aq = 0
	if 4 <= uint32(f) {
		goto Q
	}
	av = aq
R:
	aw = 3
	ax = av << (uint(aw) % 32)
	L = r + ax
	N = ax + an
	ay = J & aw
S:
	cn = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(N))) = cn
	az = 8
	aA = ay - 1
	if aA != 0 {
		L = L + az
		N = N + az
		ay = aA
		goto S
	}
d:
	a7 = a6
T:
	*(*int64)(unsafe.Add(a, uint32(ap+an))) = a7
	aB = 0
	aC = 1
U:
	aD = 1
	aE = f + aD
	if aE != s {
		f = aE
		I = aC
		J = J + aD
		goto O
	}
	if aB != 0 {
		goto m
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(aF)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+16))
	bx = m.T0[bw].(func(*base.Module, int32, int32, int32, int32) int32)(m, aF, l0+16, s, l0+264)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	d = bx
	goto b
q:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+36))
	E = bg + int32(uint32(l1)>>11)&2097148
	q = int32(uint32(l1)>>8) & 31
	if q == 0 {
		goto n
	}
	ac = l0 + 16
	F = p
	g = p
V:
	e = *(*int32)(unsafe.Add(a, uint32(E+g<<2)))
	ad = 192
	if e&ad != ad {
		goto W
	}
X:
	if F&255 == 0 {
		goto Y
	}
	af = e & 255
	if uint32(af) <= 191 {
		goto Z
	}
	a3 = base.I64_extend_i32_u(e & -256)
	if e&15 != 1 {
		k = a3
		goto c
	}
	k = a3<<32 | 83887360
c:
	*(*int64)(unsafe.Add(a, uint32(ac+g<<3))) = k
	aj = 1
	ak = 0
aa:
	al = g + 1
	if al != q {
		F = aj
		g = al
		goto V
	}
	if ak != 0 {
		goto n
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(am)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+16))
	bm = m.T0[bl].(func(*base.Module, int32, int32, int32, int32) int32)(m, am, l0+16, q, l0+264)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	d = bm
	goto b
n:
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bp = Fn24373(m, bo, E, q, l0+264)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	d = bp
	goto b
ab:
	if F&255 != 0 {
		k = D
		goto c
	}
	if g == 0 {
		k = D
		goto c
	}
	G = ac
	H = E
	ag = g
ac:
	n = *(*int32)(unsafe.Add(a, uint32(H)))
	ah = n & 255
	if uint32(ah) <= 191 {
		goto ad
	}
	a4 = base.I64_extend_i32_u(n & -256)
	if n&15 != 1 {
		Z = a4
		goto o
	}
	Z = a4<<32 | 83887360
o:
	*(*int64)(unsafe.Add(a, uint32(G))) = Z
	ai = ag - 1
	if ai != 0 {
		G = G + 8
		H = H + 4
		ag = ai
		goto ac
	}
	k = D
	goto c
W:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(ae)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	D = m.T0[bi].(func(*base.Module, int32, int32) int64)(m, ae, e)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if D != 4311744768 {
		goto ab
	}
	goto X
Y:
	aj = 0
	ak = 1
	goto aa
Z:
	k = base.I64_extend_i32_u(af<<8) | (base.I64_extend_i32_u(e<<16&-16777216) | base.I64_extend_i32_u(e&-65536)<<32)
	goto c
ad:
	Z = base.I64_extend_i32_u(ah<<8) | (base.I64_extend_i32_u(n<<16&-16777216) | base.I64_extend_i32_u(n&-65536)<<32)
	goto o
m:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bA = Fn24372(m, bz, r, s, l0+264)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	d = bA
	goto b
P:
	if I&255 != 0 {
		a7 = a5
		goto T
	}
	aB = 1
	aC = 0
	goto U
Q:
	t = 0
	ar = aq
ae:
	u = l0 + t
	as = 16
	v = t + r
	cj = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(u+as))) = cj
	at = 24
	ck = *(*int64)(unsafe.Add(a, uint32(v+8)))
	*(*int64)(unsafe.Add(a, uint32(u+at))) = ck
	au = 32
	cl = *(*int64)(unsafe.Add(a, uint32(v+as)))
	*(*int64)(unsafe.Add(a, uint32(u+au))) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(v+at)))
	*(*int64)(unsafe.Add(a, uint32(u+40))) = cm
	K = ar + 4
	if f&-4 != K {
		t = t + au
		ar = K
		goto ae
	}
	if f&3 == 0 {
		goto d
	}
	av = K
	goto R
t:
	*(*int32)(unsafe.Add(a, uint32(c))) = 15
	w = aI
	goto f
u:
	aK = 4
	bL = Fn26640(m, h+aK, o+aK)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(h)+80)) = -1
	*(*int64)(unsafe.Add(a, uint32(h)+72)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = bH
	goto g
v:
	aL = -1
	goto w
y:
	*(*int32)(unsafe.Add(a, uint32(c))) = 15
	A = -1
	goto j
z:
	b3 = Fn26640(m, i+4, z)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(i)+80)) = -1
	*(*int64)(unsafe.Add(a, uint32(i)+72)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(i)+68)) = bZ
	goto k
A:
	aS = -1
	goto B
C:
	aT = b8
	goto D
E:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if T&2 != 0 {
		goto af
	}
	aU = b9
ag:
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(aU))))
	B = ca + 1
	goto F
af:
	aU = b + 10
	goto ag
G:
	C = cd
	goto H
I:
	aX = B
	goto J
K:
	V = aX
	goto L
M:
	aZ = C - V
	if aV < aZ {
		goto ah
	}
	W = aZ
ai:
	if U&2 != 0 {
		goto aj
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if a0 != 0 {
		X = W
		Y = a0
		goto l
	}
	goto N
ah:
	W = aV
	goto ai
aj:
	X = W
	Y = b + 10
	goto l
}
func Fn25091(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Q, bm, b, j, k, R, S, x, bn, p, T, bo, U, bp, V, bq int32
	var W, X, Y, y, Z, z, f, br, aa, ab, l, bs, q, g, ac, bt int32
	var ad, bu, ae, bv, r, bw, af, bx, ag, n, ah, by, ai, aj, bz, bA int32
	var bB, bC, bD, bE, bF, bG, bH, bI, ak, A, bJ, s, al, bK, am, bL int32
	var an, bM, ao, ap, B, bN, C, aq, bO, ar, as, bP, at, au, bQ, av int32
	var aw, d, bR, D, bS, ax, ay, h, bT, E, F, bU, G, az, e, aA int32
	var aB, aC, i, o, bV, aD, aE, aF, bW, aG, bX, bY, bZ, H, aH, b0 int32
	var aI, b1, b2, b3, aJ, I, b4, aK, aL, J, b5, aM, aN, b6, b7, K int32
	var b8, b9, ca, cb, aO, L, cc, t, aP, cd, aQ, ce, aR, cf, aS, aT int32
	var cg, ch, aU, N, ci, u, aV, cj, aW, ck, aX, cl, aY, aZ, cm, a0 int32
	var a1, cn, a2, a3, a4, co, cp, O, cq, a5, a6, a7, cr, a8, a9, cs int32
	var ct, ba, cu, bb, bc, cv, cw, cx, bd, be, bf, cy, bg, bh, bi, cz int32
	var cA, bj, cB, bk, bl, cC, cD, c, cE, v, w, cF, cG, cH, cI, cJ int32
	var cK, cL, cM, P, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bH, b2, b6, b8, ca, cg, co, cv, cC, cF, cH, cJ, cL, cN, cP, cR
	_, _ = cT, cV
	Q = 0
	bm = m.G0
	b = bm - 496
	m.G0 = b
	j = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+436)) = uint16(j)
	k = 24307284
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = k
	*(*uint16)(unsafe.Add(a, uint32(b)+372)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = k
	*(*uint16)(unsafe.Add(a, uint32(b)+308)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = k
	*(*uint16)(unsafe.Add(a, uint32(b)+244)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = k
	*(*uint16)(unsafe.Add(a, uint32(b)+180)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = k
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	x = base.I32_extend16_s(S)
	if S&17 != 0 {
		p = Q
		goto h
	}
	if x&2 != 0 {
		p = l0 + 6
		goto h
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = bn
h:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if x < 0 {
		goto s
	}
	U = x >> 5
t:
	bp = Fn25707(m, p+T<<1, U-T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = (bp - p) >> 1
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	W = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if W < 0 {
		goto u
	}
	X = W >> 5
v:
	if V == X {
		goto c
	}
	Y = V
	y = Q
w:
	Z = Y
	z = 0
x:
	f = Z
y:
	br = *(*int32)(unsafe.Add(a, uint32(b)+184))
	aa = int32(*(*int16)(unsafe.Add(a, uint32(b)+180)))
	if aa < 0 {
		goto z
	}
	ab = aa >> 5
A:
	if ab != 0 {
		goto i
	}
	l = f + 1
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if q < 0 {
		goto B
	}
	g = q >> 5
C:
	if g <= l {
		goto j
	}
	if uint32(g) <= uint32(f) {
		goto j
	}
	ac = 1
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if q&2 != 0 {
		goto D
	}
	ad = bt
E:
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(f<<(uint(ac)%32)+ad))))
	if bu == 91 {
		n = ac
		goto d
	}
j:
	if g < f+5 {
		goto e
	}
	if uint32(g) <= uint32(f) {
		goto e
	}
	ae = 0
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if q&2 != 0 {
		goto F
	}
	r = bv
G:
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(r+f<<1))))
	switch bw - 91 {
	case 0:
		goto H
	case 1:
		goto I
	default:
		n = ae
	}
d:
	ah = n
J:
	if ah == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = -1
	by = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 23988876
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ai
	aj = Fn26602(m, b+8, l0, b+164, ai, b+160)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if 0 < bA {
		goto K
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l1)))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+168))
	bD = *(*int32)(unsafe.Add(a, uint32(l0)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	m.T0[bE].(func(*base.Module, int32, int32, int32, int32))(m, l0, bB, bC, b+176)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bG
	bH = Fn26540(m, aj)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	A = base.I32_extend16_s(ak)
	if ak&17 != 0 {
		s = 0
		goto k
	}
	if A&2 != 0 {
		s = l0 + 6
		goto k
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = bJ
k:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if A < 0 {
		goto L
	}
	am = A >> 5
M:
	bL = Fn25707(m, s+al<<1, am-al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = (bL - s) >> 1
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ao = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if ao < 0 {
		goto N
	}
	ap = ao >> 5
O:
	if an != ap {
		f = an
		goto y
	}
c:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+440))
	a0 = int32(*(*int16)(unsafe.Add(a, uint32(b)+436)))
	if a0 < 0 {
		goto P
	}
	a1 = a0 >> 5
Q:
	if a1 != 0 {
		goto R
	}
S:
	O = int32(*(*int16)(unsafe.Add(a, uint32(b)+308)))
	cq = *(*int32)(unsafe.Add(a, uint32(b)+376))
	a5 = int32(*(*int16)(unsafe.Add(a, uint32(b)+372)))
	if a5 < 0 {
		goto T
	}
	a6 = a5 >> 5
U:
	if a6 == 0 {
		goto V
	}
	bd = O
	be = 1
W:
	bf = 0
	cy = *(*int32)(unsafe.Add(a, uint32(b)+312))
	bg = base.I32_extend16_s(bd)
	if bg < bf {
		goto X
	}
	bh = bg >> 5
Y:
	if bh == 0 {
		goto Z
	}
aa:
	c = Fn25405(m, 264)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if c == 0 {
		P = bf
		goto l
	}
	v = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+200)) = uint16(v)
	*(*uint16)(unsafe.Add(a, uint32(c)+136)) = uint16(v)
	*(*uint16)(unsafe.Add(a, uint32(c)+72)) = uint16(v)
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(v)
	w = 24307284
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	cF = Fn26653(m, c+4, b+368)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	cH = Fn26653(m, c+68, b+304)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	cJ = Fn26653(m, c+132, b+240)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+260)) = uint8(be)
	cL = Fn26653(m, c+196, b+176)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	P = c
l:
	cN = Fn26647(m, b+176)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	cP = Fn26647(m, b+240)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	cR = Fn26647(m, b+304)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	cT = Fn26647(m, b+368)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	cV = Fn26647(m, b+432)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	m.G0 = b + 496
	return P
s:
	U = bo
	goto t
m:
	P = 0
	goto l
u:
	X = bq
	goto v
n:
	*(*int32)(unsafe.Add(a, uint32(l1))) = B + 1
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	N = base.I32_extend16_s(aU)
	if aU&17 != 0 {
		u = 0
		goto o
	}
	if N&2 != 0 {
		u = l0 + 6
		goto o
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = ci
o:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if N < 0 {
		goto ab
	}
	aW = N >> 5
ac:
	ck = Fn25707(m, u+aV<<1, aW-aV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = (ck - u) >> 1
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aY = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if aY < 0 {
		goto ad
	}
	aZ = aY >> 5
ae:
	if aX != aZ {
		Z = aX
		z = as
		goto x
	}
	goto c
K:
	*(*int32)(unsafe.Add(a, uint32(l1))) = R
	cg = Fn26540(m, aj)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto m
i:
	if z == 0 {
		goto af
	}
ag:
	d = b + 8
	bR = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(bR)
	*(*int32)(unsafe.Add(a, uint32(d))) = 24307284
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ax = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if ax < 0 {
		goto ah
	}
	ay = ax >> 5
ai:
	if ay <= D {
		J = D
		goto p
	}
	h = D
aj:
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	E = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if E < 0 {
		goto ak
	}
	F = E >> 5
al:
	if uint32(F) <= uint32(h) {
		i = 65535
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if E&2 != 0 {
		goto am
	}
	G = bU
an:
	az = G + h<<1
	e = int32(*(*uint16)(unsafe.Add(a, uint32(az))))
	if e&63488 != 55296 {
		i = e
		goto b
	}
	if e&1024 == 0 {
		goto ao
	}
	if h <= 0 {
		i = e
		goto b
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(az-2))))
	if aC&64512 != 55296 {
		i = e
		goto b
	}
	i = e + aC<<10 - 56613888
b:
	o = i
ap:
	bV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aD = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if aD < 0 {
		goto aq
	}
	aE = aD >> 5
ar:
	if aE == 0 {
		goto as
	}
	aI = 1
	b1 = Fn26047(m, o, aI)
	a = m.M
	if int32(uint32(b1)>>25)&aI == 0 {
		J = h
		goto p
	}
at:
	b2 = Fn26658(m, d, o)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if uint32(o) < 65536 {
		goto au
	}
	aJ = 2
av:
	I = aJ + h
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aK = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if aK < 0 {
		goto aw
	}
	aL = aK >> 5
ax:
	if I < aL {
		h = I
		goto aj
	}
	J = I
p:
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
f:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aM = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if aM < 0 {
		goto ay
	}
	aN = aM >> 5
az:
	if aN == 0 {
		goto aA
	}
	switch z - 45 {
	case 0:
		goto aB
	case 1:
		goto aC
	case 2:
		goto aD
	default:
	}
	K = b + 432
q:
	b8 = Fn26653(m, K, b+8)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ca = Fn26647(m, b+8)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	L = base.I32_extend16_s(aO)
	if aO&17 != 0 {
		t = 0
		goto r
	}
	if L&2 != 0 {
		t = l0 + 6
		goto r
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = cc
r:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if L < 0 {
		goto aE
	}
	aQ = L >> 5
aF:
	ce = Fn25707(m, t+aP<<1, aQ-aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = (ce - t) >> 1
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aS = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if aS < 0 {
		goto aG
	}
	aT = aS >> 5
aH:
	if aR != aT {
		Y = aR
		y = y + 1
		goto w
	}
	goto c
z:
	ab = br
	goto A
B:
	g = bs
	goto C
D:
	ad = l0 + 6
	goto E
I:
	if uint32(g) <= uint32(l) {
		n = ae
		goto d
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(r+l<<1))))
	n = base.B2i32(ag&65503 == 80) | base.B2i32(ag == 78)
	goto d
e:
	ah = 0
	goto J
H:
	if uint32(g) <= uint32(l) {
		goto e
	}
	af = 1
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(r+l<<(uint(af)%32)))))
	if bx == 58 {
		n = af
		goto d
	}
	goto e
F:
	r = l0 + 6
	goto G
a:
	return 0
L:
	am = bK
	goto M
N:
	ap = bM
	goto O
af:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if C < 0 {
		goto aI
	}
	aq = C >> 5
aJ:
	if uint32(aq) <= uint32(B) {
		goto g
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if C&2 != 0 {
		goto aK
	}
	ar = bO
aL:
	as = int32(*(*uint16)(unsafe.Add(a, uint32(B<<1+ar))))
	switch as - 45 {
	case 0:
		goto aM
	default:
	case 2:
		goto aN
	}
g:
	if y != 0 {
		goto c
	}
	goto ag
aI:
	aq = bN
	goto aJ
aM:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+312))
	av = int32(*(*int16)(unsafe.Add(a, uint32(b)+308)))
	if av < 0 {
		goto aO
	}
	aw = av >> 5
aP:
	if aw == 0 {
		goto n
	}
	goto g
aN:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+248))
	at = int32(*(*int16)(unsafe.Add(a, uint32(b)+244)))
	if at < 0 {
		goto aQ
	}
	au = at >> 5
aR:
	if au != 0 {
		goto g
	}
	goto n
aK:
	ar = l0 + 6
	goto aL
aQ:
	au = bP
	goto aR
aO:
	aw = bQ
	goto aP
ah:
	ay = bS
	goto ai
ak:
	F = bT
	goto al
am:
	G = l0 + 6
	goto an
ao:
	aA = h + 1
	if aA == F {
		i = e
		goto b
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(G+aA<<1))))
	if aB&64512 != 56320 {
		i = e
		goto b
	}
	o = e<<10 + aB - 56613888
	goto ap
aq:
	aE = bV
	goto ar
as:
	aF = 1
	bW = Fn26047(m, o, aF)
	a = m.M
	if int32(uint32(bW)>>24)&aF != 0 {
		goto at
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if aG&1 != 0 {
		goto aS
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = base.I32_extend16_s(aG)
	if H < 0 {
		goto aT
	}
	aH = H >> 5
aU:
	if aH == 0 {
		goto f
	}
	b0 = H & 30
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(b0)
	goto f
aS:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bX&1 != 0 {
		goto aV
	}
aW:
	goto f
aV:
	bY = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(bY)
	goto aW
aT:
	aH = bZ
	goto aU
au:
	aJ = 1
	goto av
aw:
	aL = b4
	goto ax
ay:
	aN = b5
	goto az
aA:
	b6 = Fn26647(m, b+8)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto c
aC:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	K = b + 240
	goto q
aB:
	K = b + 304
	goto q
aE:
	aQ = cd
	goto aF
aG:
	aT = cf
	goto aH
ab:
	aW = cj
	goto ac
ad:
	aZ = cl
	goto ae
P:
	a1 = cm
	goto Q
R:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+312))
	a2 = int32(*(*int16)(unsafe.Add(a, uint32(b)+308)))
	if a2 < 0 {
		goto aX
	}
	a3 = a2 >> 5
aY:
	if a3 != 0 {
		goto aZ
	}
	a4 = b + 304
a0:
	co = Fn26653(m, a4, b+432)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto S
aX:
	a3 = cn
	goto aY
aZ:
	a4 = b + 368
	goto a0
T:
	a6 = cq
	goto U
V:
	a7 = 0
	cr = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if O < a7 {
		goto a1
	}
	a8 = O >> 5
a2:
	if a8 == 0 {
		goto a3
	}
	a9 = b + 368
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+4)))
	if cs&1 != 0 {
		goto a4
	}
a5:
	ba = 0
	cu = *(*int32)(unsafe.Add(a, uint32(b)+376))
	bb = int32(*(*int16)(unsafe.Add(a, uint32(b)+372)))
	if bb < ba {
		goto a6
	}
	bc = bb >> 5
a7:
	cv = Fn26644(m, b+368, ba, bc, 23943282, 0, 3)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(b)+308)))
	bd = cx
	be = a7
	goto W
a1:
	a8 = cr
	goto a2
a3:
	*(*int32)(unsafe.Add(a, uint32(l1))) = R
	goto m
a4:
	ct = 2
	*(*uint16)(unsafe.Add(a, uint32(a9)+4)) = uint16(ct)
	goto a5
a6:
	bc = cu
	goto a7
X:
	bh = cy
	goto Y
Z:
	bi = b + 304
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+4)))
	if cz&1 != 0 {
		goto a8
	}
a9:
	bj = 0
	cB = *(*int32)(unsafe.Add(a, uint32(b)+312))
	bk = int32(*(*int16)(unsafe.Add(a, uint32(b)+308)))
	if bk < bj {
		goto ba
	}
	bl = bk >> 5
bb:
	cC = Fn26644(m, b+304, bj, bl, 23943282, 0, 3)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	goto aa
a8:
	cA = 2
	*(*uint16)(unsafe.Add(a, uint32(bi)+4)) = uint16(cA)
	goto a9
ba:
	bl = cB
	goto bb
}
func Fn25694(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var z, bs, an, ao, ap, aq, ar, e, as, at, au, w, av, A, B, C int32
	var D, E, aw, q, c, h, r, F, k, ax, bt, bu, ay, bv, s, az int32
	var aA, l, bw, bx, G, by, aB, bz, aC, aD, P, aE, aF, bA, Q, aG int32
	var aH, bB, aI, bC, aJ, bD, R, bE, H, b, d, f, bF, aK, i, t int32
	var aL, u, aM, bG, aN, S, bH, aO, T, I, U, V, W, bI, aP, aQ int32
	var aR, J, x, X, Y, aS, aT, aU, aV, aW, Z, aa, ab, aX, aY, bJ int32
	var aZ, a0, n, K, a1, ac, bK, j, g, a2, a3, ad, o, bL, bM, a4 int32
	var a5, a6, ae, af, bN, bO, bP, a7, v, L, ag, ah, bQ, a8, a9, ba int32
	var ai, aj, bb, bR, bS, bT, bU, bV, N, bW, bc, bX, bd, be, ak, bf int32
	var bg, bY, al, bh, bi, bZ, bj, b0, bk, b1, b2, O, y, b3, am, b4 int32
	var bl, bm, b5, bn, bo, b6, bp, bq, br, p, b7, b8, b9 int32
	z = 0
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	an = bs + l2<<1
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if an != ao {
		goto n
	}
o:
	return
n:
	ap = an
	aq = ao
	ar = z
	e = z
	as = z
	at = z
p:
	au = e + 6
	w = e + 2
	av = e + 4
	A = ap
	B = aq
	C = ar
	D = as
	E = at
c:
	aw = E & 255
	q = A
	c = B
	h = C
	r = D
d:
	F = q + 2
	k = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	if k&63488 != 55296 {
		goto q
	}
	ay = 0
	if base.B2i32(k&1024 == ay)&base.B2i32(F != c) == ay {
		goto r
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	az = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	if az&64512 != 56320 {
		R = s
		goto g
	}
	aA = q + 4
	l = k<<10 + az - 56613888
	bw = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if bw <= l {
		goto s
	}
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(s)+22)))
	if by != 0 {
		goto t
	}
	aB = 2040
u:
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(G+l>>14<<1+aB))))
	aC = int32(*(*int16)(unsafe.Add(a, uint32(G+int32(uint32(l)>>8)&62+bz<<1))))
	aD = aC & 65535
	P = int32(uint32(l) >> 4)
	aE = P & 31
	if 0 <= aC {
		goto v
	}
	Q = 1
	aG = 2
	aH = G + aD&32767<<(uint(Q)%32) + P&24<<(uint(Q)%32) + int32(uint32(aE)>>(uint(aG)%32))&6
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(aH))))
	aI = P & 7 << (uint(Q) % 32)
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(aH+aI)+2)))
	aJ = bB<<(uint(aI+aG)%32)&196608 | bC
w:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	H = aJ + l&15
	b = aA
	d = l
	f = bD
e:
	bF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aK = 1
	i = int32(*(*uint16)(unsafe.Add(a, uint32(bF+H<<(uint(aK)%32)))))
	if 64511 < uint32(i) {
		goto x
	}
	t = 0
y:
	aL = t & 255
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if 65024 < uint32(i) {
		goto a
	}
	if uint32(i) < uint32(u) {
		goto a
	}
	if h == 0 {
		goto a
	}
	aM = 0
	if base.B2i32(aw == aM)|base.B2i32(uint32(aw) < uint32(aL)) == aM {
		goto a
	}
	if i == 65024 {
		goto z
	}
	if uint32(d) <= 13311 {
		goto A
	}
	aZ = d << 6 & 65472
	a0 = (int32(uint32(d)>>9) + 13312) & 65534
	n = h
h:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if uint32(K) < uint32(a0) {
		goto B
	}
	if a0 != K&32766 {
		goto a
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(n)+2)))
	if uint32(ac) < uint32(aZ) {
		goto C
	}
	if aZ != ac&65472 {
		goto a
	}
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(n)+4)))
	j = bK | ac<<16&4128768
i:
	g = int32(uint32(j) >> 1)
	a2 = 65536
	a3 = g - a2
	if uint32(d) < uint32(a2) {
		goto D
	}
	ad = -4
E:
	o = b + ad
	if r != 0 {
		goto F
	}
	if uint32(a3) <= 1048575 {
		goto G
	}
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(g)
	a7 = o
H:
	v = a7
	L = 0
j:
	if uint32(v) < uint32(b) {
		goto I
	}
	if b == c {
		p = c
		goto b
	}
	ai = b
	aj = c
J:
	bb = 0
	if j&1 == bb {
		q = ai
		c = aj
		h = bb
		r = L
		goto d
	}
	bR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if uint32(j) <= 131071 {
		goto K
	}
	if uint32(j) <= 2228223 {
		goto L
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	O = b2 - 1
	y = u
f:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	am = int32(*(*uint16)(unsafe.Add(a, uint32(bR+O<<1))))
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	if uint32(am) < uint32(y) {
		goto M
	}
	bl = b4 + (am - y)
N:
	bm = b3 + bl&65534
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(bm))))
	q = ai
	c = aj
	h = bm + b5&31<<1 + 2
	r = L
	goto d
O:
	b7 = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+24)) = uint8(b7)
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = p
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = p
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = b9 + (b8-p)>>1
	goto o
b:
	goto O
P:
	if b == c {
		p = c
		goto b
	}
	if aL == 0 {
		goto Q
	}
	if l3 != 0 {
		goto R
	}
	br = h
S:
	A = b
	B = c
	C = br
	D = r
	E = t
	goto c
q:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bt = *(*int32)(unsafe.Add(a, uint32(ax)))
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(bt+int32(uint32(k)>>5)&2046))))
	H = bu + k&63
	b = F
	d = k
	f = ax
	goto e
g:
	bE = *(*int32)(unsafe.Add(a, uint32(R)+12))
	H = bE - 1
	b = F
	d = k
	f = R
	goto e
r:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	R = bv
	goto g
s:
	bx = *(*int32)(unsafe.Add(a, uint32(s)+12))
	H = bx - 2
	b = aA
	d = l
	f = s
	goto e
t:
	aB = 128
	goto u
v:
	aF = 1
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(G+aE<<(uint(aF)%32)+aD<<(uint(aF)%32)))))
	aJ = bA
	goto w
x:
	t = int32(uint32(i) >> (uint(aK) % 32))
	goto y
a:
	goto P
z:
	if 4518 < uint32(d) {
		goto T
	}
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	aN = bG - 4352
	if 18 < uint32(aN&65535) {
		goto U
	}
	S = (d+aN*21)*28 - 15004
	if b == c {
		T = S
		I = b
		goto k
	}
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	aO = bH - 4519
	if 27 < uint32(aO&65535) {
		T = S
		I = b
		goto k
	}
	T = aO + S
	I = b + 2
k:
	U = b - 2
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(T)
	if uint32(c) <= uint32(I) {
		goto V
	}
	V = I
	W = U
W:
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	*(*uint16)(unsafe.Add(a, uint32(W))) = uint16(bI)
	aP = 2
	aQ = W + aP
	aR = V + aP
	if uint32(aR) < uint32(c) {
		V = aR
		W = aQ
		goto W
	}
	J = U
	x = aQ
l:
	if J != x {
		q = J
		c = x
		h = 0
		goto d
	}
	p = x
	goto b
T:
	J = b
	x = c
	goto l
U:
	J = b
	x = c
	goto l
V:
	p = U
	goto b
A:
	X = d << 1
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if uint32(X) <= uint32(Y) {
		goto X
	}
	aS = Y
	aT = h
Y:
	aU = 1
	aV = aT + aS&aU<<(uint(aU)%32)
	aW = aV + 4
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(aV)+4)))
	if uint32(Z) < uint32(X) {
		aS = Z
		aT = aW
		goto Y
	}
	aa = Z
	ab = aW
Z:
	if X != aa&32766 {
		goto a
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(ab)+2)))
	if aa&1 == 0 {
		j = aX
		goto i
	}
	aY = aX << 16
	if aY < 0 {
		goto a
	}
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(ab)+4)))
	j = aY | bJ
	goto i
X:
	aa = Y
	ab = h
	goto Z
B:
	a1 = 1
	n = n + K&a1<<(uint(a1)%32) + 4
	goto h
C:
	if base.I32_extend16_s(K) < 0 {
		goto a
	}
	n = n + 6
	goto h
D:
	ad = -2
	goto E
F:
	if uint32(a3) <= 1048575 {
		goto aa
	}
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(g)
	if uint32(o) <= uint32(av) {
		goto m
	}
	a4 = b + ad
	if uint32(au) < uint32(a4) {
		goto ab
	}
	a5 = au
ac:
	a6 = (a5+(-5-e))&-2 + 2
	if a6 == 0 {
		goto m
	}
	base.MemoryCopy(m, w, av, a6)
m:
	a7 = o - 2
	goto H
aa:
	bL = g&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(bL)
	bM = int32(uint32(j)>>11) - 10304
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(bM)
	v = o
	L = 1
	goto j
ab:
	a5 = a4
	goto ac
G:
	if uint32(w) < uint32(o) {
		goto ad
	}
ae:
	bO = int32(uint32(j)>>11) - 10304
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(bO)
	bP = g&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(bP)
	v = o + 2
	L = 1
	goto j
ad:
	ae = o
af:
	af = ae - 2
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(af))))
	*(*uint16)(unsafe.Add(a, uint32(ae))) = uint16(bN)
	if uint32(w) < uint32(af) {
		ae = af
		goto af
	}
	goto ae
I:
	if uint32(c) <= uint32(b) {
		goto ag
	}
	ag = v
	ah = b
ah:
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(ah))))
	*(*uint16)(unsafe.Add(a, uint32(ag))) = uint16(bQ)
	a8 = 2
	a9 = ag + a8
	ba = ah + a8
	if uint32(ba) < uint32(c) {
		ag = a9
		ah = ba
		goto ah
	}
	ai = v
	aj = a9
	goto J
ag:
	p = v
	goto b
K:
	bS = *(*int32)(unsafe.Add(a, uint32(f)))
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(bS+int32(uint32(j)>>6)&67108862))))
	O = bT + g&63
	y = u
	goto f
L:
	bU = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if bU <= g {
		goto ai
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+22)))
	if bW != 0 {
		goto aj
	}
	bc = 2040
ak:
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(N+g>>14<<1+bc))))
	bd = int32(*(*int16)(unsafe.Add(a, uint32(N+int32(uint32(g)>>8)&62+bX<<1))))
	be = bd & 65535
	ak = int32(uint32(g) >> 4)
	bf = ak & 31
	if 0 <= bd {
		goto al
	}
	al = 1
	bh = 2
	bi = N + be&32767<<(uint(al)%32) + ak&24<<(uint(al)%32) + int32(uint32(bf)>>(uint(bh)%32))&6
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(bi))))
	bj = ak & 7 << (uint(al) % 32)
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(bi+bj)+2)))
	bk = bZ<<(uint(bj+bh)%32)&196608 | b0
am:
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	O = bk + g&15
	y = b1
	goto f
ai:
	bV = *(*int32)(unsafe.Add(a, uint32(f)+12))
	O = bV - 2
	y = u
	goto f
aj:
	bc = 128
	goto ak
al:
	bg = 1
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(N+bf<<(uint(bg)%32)+be<<(uint(bg)%32)))))
	bk = bY
	goto am
M:
	bl = am
	goto N
Q:
	bn = 0
	if uint32((i+1024)&65535) < 1026 {
		A = b
		B = c
		C = bn
		D = r
		E = t
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if bo == 0 {
		A = b
		B = c
		C = bn
		D = r
		E = t
		goto c
	}
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	if uint32(i) < uint32(u) {
		goto an
	}
	bp = b6 + (i - u)
ao:
	if uint32(d) < 65536 {
		goto ap
	}
	bq = -4
aq:
	ap = b
	aq = c
	ar = bo + bp&65534
	e = b + bq
	as = base.B2i32(65535 < uint32(d))
	at = t
	goto p
an:
	bp = i
	goto ao
ap:
	bq = -2
	goto aq
R:
	br = 0
	goto S
}
func Fn26149(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bO, b, l, C, D, x, bP, j, E, ab, bQ, bR, F, bS, bT, G int32
	var aT, aU, bU, aV, aW, bV, ac, aX, ad, aY, n, e, o, r, bW, c int32
	var bX, aZ, ae, bY, a0, bZ, a1, a2, H, af, a3, s, b0, I, b1, ag int32
	var ah, a4, a5, J, a6, y, t, ai, a7, a8, aj, b2, a9, d, K, ba int32
	var ak, b3, bb, bc, bd, al, b4, be, b5, bf, bg, am, b6, bh, an, bi int32
	var b7, ao, bj, bk, b8, bl, ap, bm, b9, ca, cb, aq, bn, cc, p, bo int32
	var bp, ar, L, as, z, at, A, cd, bq, br, bs, N, O, P, Q, R int32
	var ce, f, q, g, cf, cg, S, ch, au, bt, av, bu, T, ci, cj, U int32
	var V, W, bv, aw, u, ax, ay, az, aA, ck, aB, aC, X, aD, aE, aF int32
	var aG, aH, cl, aI, aJ, aK, Y, aL, aM, aN, aO, aP, B, Z, k, bw int32
	var bx, aQ, by, aR, cm, aS, bz, bA, bB, bC, bD, bE, h, bF, i, cn int32
	var bG, co, bH, cp, bI, cq, bJ, cr, bK, cs, bL, ct, bM, cu, aa, bN int32
	var cv, v, w, cw int32
	_ = cd
	bO = m.G0
	b = bO - 16
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(E)+40))
	bQ = *(*int32)(unsafe.Add(a, uint32(E)+64))
	if bQ == 1 {
		goto s
	}
	ac = *(*int32)(unsafe.Add(a, uint32(j)+52))
	aX = int32(*(*int8)(unsafe.Add(a, uint32(j)+35)))
	ad = *(*int32)(unsafe.Add(a, uint32(ab)+24))
	aY = *(*int32)(unsafe.Add(a, uint32(j)+56))
	if aY == 0 {
		goto h
	}
	if uint32(l) <= uint32(C) {
		goto h
	}
	L = aY
	as = C
	z = x
	at = ac
t:
	if uint32(D) <= uint32(z) {
		N = L
		O = as
		P = z
		Q = at
		R = 0
		goto e
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	cd = base.B2i32(A&64512 == 56320)
	if A&64512 == 56320 {
		goto u
	}
	bq = L
v:
	if A&64512 == 56320 {
		goto w
	}
	br = 0
x:
	if A&64512 == 56320 {
		goto y
	}
	bs = 12
z:
	N = bq
	O = as
	P = z + br
	Q = at
	R = bs
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = R
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(ce)+56)) = N
	f = O
	q = P
	g = Q
c:
	cf = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < cf {
		v = f
		w = g
		goto b
	}
	if g&255 == 0 {
		v = f
		w = g
		goto b
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if cg == 0 {
		v = f
		w = g
		goto b
	}
	if uint32(q) < uint32(D) {
		v = f
		w = g
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(S)+56))
	if ch != 0 {
		v = f
		w = g
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bt = q - au
	av = bt >> 1
	if av <= 0 {
		goto A
	}
	bu = 1
	T = av - bu
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(au+T<<(uint(bu)%32)))))
	if ci&64512 != 56320 {
		U = T
		goto f
	}
	if T != 0 {
		goto B
	}
C:
	U = av - 2
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	V = 24280516
	W = 1
	bv = b + 12
	aw = b + 8
	u = *(*int32)(unsafe.Add(a, uint32(bv)))
	if aw == 0 {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if ax == 0 {
		goto i
	}
	if uint32(u) < uint32(l) {
		goto D
	}
	aM = V
	aN = u
	aO = W
	aP = ax
j:
	*(*int32)(unsafe.Add(a, uint32(aw))) = aP
	B = aM
	Z = aN
	k = aO
g:
	*(*int32)(unsafe.Add(a, uint32(bv))) = Z
	if 0 < k {
		goto E
	}
F:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+12))
	v = cv
	w = 0
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(cw)+52)) = base.I32_extend8_s(w)
G:
	m.G0 = b + 16
	return
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ab
	bR = *(*int32)(unsafe.Add(a, uint32(j)+56))
	*(*int32)(unsafe.Add(a, uint32(ab)+56)) = bR
	Fn26289(m, l0, l1)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(E)+40))
	bS = *(*int32)(unsafe.Add(a, uint32(F)+56))
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bT == 15 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	goto G
H:
	G = int32(*(*int8)(unsafe.Add(a, uint32(F)+63)))
	if 0 < G {
		goto J
	}
	aV = F
	aW = G
K:
	*(*uint8)(unsafe.Add(a, uint32(j)+63)) = uint8(aW)
	bV = 0
	*(*uint8)(unsafe.Add(a, uint32(aV)+63)) = uint8(bV)
	goto I
J:
	if G != 0 {
		goto L
	}
M:
	aU = *(*int32)(unsafe.Add(a, uint32(E)+40))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+63)))
	aV = aU
	aW = bU
	goto K
L:
	aT = 76
	base.MemoryCopy(m, j+aT, F+aT, G)
	goto M
h:
	if uint32(D) <= uint32(x) {
		goto N
	}
	n = x
	e = C
	o = ac
	r = x + 2
O:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 65535
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(e) < uint32(bW) {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	f = e
	q = n
	g = o
	goto c
N:
	f = C
	q = x
	g = ac
	goto c
k:
	ar = n + 2
	if c&63488 != 55296 {
		N = c
		O = e
		P = ar
		Q = o
		R = 10
		goto e
	}
	if c&1024 == 0 {
		L = c
		as = e
		z = ar
		at = o
		goto t
	}
	N = c
	O = e
	P = ar
	Q = o
	R = 12
	goto e
Q:
	f = p
	q = n + 2
	g = ai
	goto c
a:
	bo = 2
	bp = n + bo
	if uint32(bp) < uint32(D) {
		n = bp
		e = p
		o = ai
		r = r + bo
		goto O
	}
	goto Q
l:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	p = d
	goto a
R:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bn = int32(*(*int8)(unsafe.Add(a, uint32(aq)+63)))
	cc = bn + 1
	*(*uint8)(unsafe.Add(a, uint32(aq)+63)) = uint8(cc)
	*(*uint8)(unsafe.Add(a, uint32(aq+bn+76))) = uint8(K)
	goto l
P:
	c = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if 31 < uint32(c) {
		goto S
	}
	if int32(1)<<(uint(c)%32)&134266880 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = 12
		bX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*int32)(unsafe.Add(a, uint32(bX)+56)) = c
		f = e
		q = n + 2
		g = o
		goto c
	}
S:
	aZ = 1
	ae = 2
	bY = *(*int32)(unsafe.Add(a, uint32(ad)+188))
	a0 = *(*int32)(unsafe.Add(a, uint32(ad)+52))
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(a0+int32(uint32(c)>>9)&126))))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+int32(uint32(c)>>(uint(ae)%32))&252+bZ<<(uint(ae)%32))))
	a2 = c & 15
	H = int32(*(*uint16)(unsafe.Add(a, uint32(bY+a1<<5&2097120+a2<<(uint(aZ)%32)))))
	if uint32(H) < 256 {
		goto T
	}
	af = ae
U:
	if int32(uint32(a1)>>(uint(a2)%32))&65536 != 0 {
		goto V
	}
	if base.B2i32(aX == 0)&base.B2i32(uint32((c+1792)&65535) < 59136) != 0 {
		goto m
	}
	if H == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H
	y = af
n:
	if uint32(y-3) < 4294967294 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if base.B2i32(y == 1)&base.B2i32(127 < uint32(t)) != 0 {
		goto d
	}
	if y != 2 {
		goto o
	}
	if 23901 < uint32((t+24159)&65534) {
		goto d
	}
	if uint32((t+95)&254) < 94 {
		goto o
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 65535
	goto k
T:
	af = aZ
	goto U
o:
	if t == 65535 {
		goto k
	}
	ai = base.B2i32(255 < uint32(t))
	if base.I32_extend8_s(o) == ai {
		d = e
		goto p
	}
	if 255 < uint32(t) {
		goto W
	}
	a7 = 15
X:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(a7)
	a8 = e + 1
	aj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aj == 0 {
		d = a8
		goto p
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a9 = 1
	*(*int32)(unsafe.Add(a, uint32(aj))) = (r-b2)>>(uint(a9)%32) - a9
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aj + 4
	d = a8
p:
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(K) <= 255 {
		goto Y
	}
	bc = int32(uint32(K)>>8) ^ -128
	if uint32(d) < uint32(l) {
		goto Z
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bj = int32(*(*int8)(unsafe.Add(a, uint32(ao)+63)))
	bk = 1
	b8 = bj + bk
	*(*uint8)(unsafe.Add(a, uint32(ao)+63)) = uint8(b8)
	bl = 76
	*(*uint8)(unsafe.Add(a, uint32(ao+bj+bl))) = uint8(bc)
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bm = int32(*(*int8)(unsafe.Add(a, uint32(ap)+63)))
	b9 = bm + bk
	*(*uint8)(unsafe.Add(a, uint32(ap)+63)) = uint8(b9)
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	cb = ca ^ 128
	*(*uint8)(unsafe.Add(a, uint32(bm+ap+bl))) = uint8(cb)
	goto l
V:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H
	y = af
	goto n
m:
	a3 = *(*int32)(unsafe.Add(a, uint32(ad)+224))
	if a3 == 0 {
		goto d
	}
	s = 0
	b0 = m.G0
	I = b0 - 16
	m.G0 = I
	b1 = Fn26181(m, a3, c, s, s, s, s, I+12, aX, 1)
	a = m.M
	if b1 < 2 {
		J = s
		goto q
	}
	ag = *(*int32)(unsafe.Add(a, uint32(I)+12))
	ah = int32(uint32(ag)>>24) & 31
	if 3 < uint32(ah) {
		J = s
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = ag & 16777215
	a4 = 0
	if ag < a4 {
		goto aa
	}
	a5 = a4 - ah
ab:
	J = a5
q:
	m.G0 = I + 16
	a6 = J >> 31
	y = J ^ a6 - a6
	goto n
aa:
	a5 = ah
	goto ab
W:
	a7 = 14
	goto X
Y:
	if uint32(l) <= uint32(d) {
		goto R
	}
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(K)
	ba = d + 1
	ak = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ak == 0 {
		p = ba
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bb = 1
	*(*int32)(unsafe.Add(a, uint32(ak))) = (r-b3)>>(uint(bb)%32) - bb
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ak + 4
	p = ba
	goto a
Z:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bc)
	bd = d + 1
	al = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if al != 0 {
		goto ac
	}
ad:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	bf = b5 ^ -128
	if uint32(bd) < uint32(l) {
		goto ae
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bi = int32(*(*int8)(unsafe.Add(a, uint32(an)+63)))
	b7 = bi + 1
	*(*uint8)(unsafe.Add(a, uint32(an)+63)) = uint8(b7)
	*(*uint8)(unsafe.Add(a, uint32(an+bi+76))) = uint8(bf)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	p = bd
	goto a
ac:
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	be = 1
	*(*int32)(unsafe.Add(a, uint32(al))) = (r-b4)>>(uint(be)%32) - be
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = al + 4
	goto ad
ae:
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(bf)
	bg = d + 2
	am = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if am == 0 {
		p = bg
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bh = 1
	*(*int32)(unsafe.Add(a, uint32(am))) = (r-b6)>>(uint(bh)%32) - bh
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = am + 4
	p = bg
	goto a
u:
	bq = A + L<<10 - 56613888
	goto v
w:
	br = 2
	goto x
y:
	bs = 10
	goto z
A:
	U = -1
	goto f
B:
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(au+bt-4))))
	if cj&64512 != 55296 {
		U = T
		goto f
	}
	goto C
D:
	aE = V
	aF = W
	aG = u
	aH = ax
af:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(cl)
	*(*int32)(unsafe.Add(a, uint32(aH))) = U
	aI = 1
	aJ = aF - aI
	aK = aH + 4
	Y = aG + aI
	aL = aE + aI
	if uint32(aF) < 2 {
		aM = aL
		aN = Y
		aO = aJ
		aP = aK
		goto j
	}
	if uint32(Y) < uint32(l) {
		aE = aL
		aF = aJ
		aG = Y
		aH = aK
		goto af
	}
	aM = aL
	aN = Y
	aO = aJ
	aP = aK
	goto j
i:
	if uint32(l) <= uint32(u) {
		goto ag
	}
	ay = V
	az = W
	aA = u
ah:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(ck)
	aB = 1
	aC = az - aB
	X = aA + aB
	aD = ay + aB
	if uint32(az) < 2 {
		B = aD
		Z = X
		k = aC
		goto g
	}
	if uint32(X) < uint32(l) {
		ay = aD
		az = aC
		aA = X
		goto ah
	}
	B = aD
	Z = X
	k = aC
	goto g
ag:
	B = V
	Z = u
	k = W
	goto g
E:
	if S == 0 {
		goto r
	}
	*(*uint8)(unsafe.Add(a, uint32(S)+63)) = uint8(k)
	bw = S + 76
	bx = k & 7
	if bx == 0 {
		goto ai
	}
	aQ = B
	by = bx
	aR = bw
aj:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(cm)
	aS = 1
	bz = aR + aS
	bA = aQ + aS
	bB = by - aS
	if bB != 0 {
		aQ = bA
		by = bB
		aR = bz
		goto aj
	}
	bC = bA
	bD = bz
	bE = k & -8
ak:
	if uint32(k) < 8 {
		goto r
	}
	h = bC
	bF = bE + 8
	i = bD
al:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(cn)
	bG = 1
	co = int32(*(*uint8)(unsafe.Add(a, uint32(h+bG))))
	*(*uint8)(unsafe.Add(a, uint32(i+bG))) = uint8(co)
	bH = 2
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(h+bH))))
	*(*uint8)(unsafe.Add(a, uint32(i+bH))) = uint8(cp)
	bI = 3
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(h+bI))))
	*(*uint8)(unsafe.Add(a, uint32(i+bI))) = uint8(cq)
	bJ = 4
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(h+bJ))))
	*(*uint8)(unsafe.Add(a, uint32(i+bJ))) = uint8(cr)
	bK = 5
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(h+bK))))
	*(*uint8)(unsafe.Add(a, uint32(i+bK))) = uint8(cs)
	bL = 6
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(h+bL))))
	*(*uint8)(unsafe.Add(a, uint32(i+bL))) = uint8(ct)
	bM = 7
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(h+bM))))
	*(*uint8)(unsafe.Add(a, uint32(i+bM))) = uint8(cu)
	aa = 8
	bN = bF - aa
	if aa < bN {
		h = h + aa
		bF = bN
		i = i + aa
		goto al
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	goto F
ai:
	bC = B
	bD = bw
	bE = k
	goto ak
}
func Fn26254(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aA, c, aB, aC, aD, O, aE, g, bI, aF, aG, aH, aI, ae, t, e int32
	var j, af, ag, P, ah, aJ, aK, aL, ai, Q, A, u, B, C, D, aj int32
	var aM, ak, al, aN, aO, R, S, T, U, k, am, V, an, W, bJ, X int32
	var ao, Y, aP, aQ, ap, aR, aS, aT, aU, aV, aW, aX, l, n, aY, aZ int32
	var aq, E, Z, aa, d, o, f, F, b, p, h, q, a0, v, i, r int32
	var a1, ab, G, a2, a3, s, a4, H, w, a5, a6, ar, a7, a8, I, bK int32
	var as, a9, at, au, ba, bb, bc, bd, ac, bL, be, bf, bM, bg, bh, bi int32
	var bj, bk, ad, bl, bm, av, bn, aw, J, bN, bo, bp, bO, bq, br, bs int32
	var bt, bu, ax, ay, az, x, y, K, L, z, N, bP, bv, bw, bx, by int32
	var bz, bA, bB, bC, bD, bE, bF, bG, bH int32
	aA = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aB = c + 37
	aC = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aC != 0 {
		goto t
	}
	aD = 64
u:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aF = int32(*(*int8)(unsafe.Add(a, uint32(c)+36)))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aH = aG & 3
	if aH == 0 {
		goto f
	}
	if aF <= 0 {
		goto f
	}
	if uint32(aE) < uint32(O) {
		goto v
	}
f:
	aI = 0
w:
	ae = aI
	t = bI
	e = aE
	j = aD
	af = aA
	ag = aH
	P = aF
	ah = aA
	aJ = O
	aK = aG
g:
	if ae == 0 {
		goto x
	}
	k = t
	am = ag
	V = P
	an = aK >> 2
y:
	if uint32(g) <= uint32(k) {
		x = k
		y = e
		K = j
		L = am
		z = V
		N = an
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	*(*uint8)(unsafe.Add(a, uint32(aB+base.I32_extend8_s(V)))) = uint8(W)
	if uint32(W) <= 32 {
		goto z
	}
	X = W - 13
A:
	ao = am - 1
	switch ao {
	case 0:
		Y = X
		goto h
	case 1:
		goto B
	default:
	}
	Y = X * 59049
h:
	aP = V + 1
	if Y < 0 {
		goto C
	}
	aQ = k + 1
	ap = Y + an
	if ao != 0 {
		k = aQ
		am = ao
		V = aP
		an = ap
		goto y
	}
	aR = 0
	aS = j + ap
	if 1114111 < uint32(aS) {
		goto D
	}
	aT = 1
	aU = aQ
	aV = e
	aW = j
	aX = aS
	l = 0
	n = aR
	aY = ap
	aZ = e
E:
	aq = aT
	E = aU
	Z = aV
	aa = aW
	d = aX
	o = aY
	f = aZ
i:
	if aq == 0 {
		goto F
	}
	if 4294924444 <= uint32(d-55204) {
		goto G
	}
	aw = d&2147483520 | 64
	if 65535 < uint32(d) {
		goto H
	}
	J = aw
b:
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(d)
	bt = f + 2
	bu = J
I:
	aq = 0
	Z = bt
	aa = bu
	goto i
t:
	aD = aC
	goto u
v:
	aI = 1
	goto w
j:
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(bG)
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bH
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bF
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bE
	return
k:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bA
	bE = by
	bF = bz
	bG = bC
	bH = bD<<2 | bB
	goto j
l:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 64
	bE = bv
	bF = bw
	bG = bx
	bH = 0
	goto j
a:
	bP = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bP != 12 {
		by = x
		bz = y
		bA = K
		bB = L
		bC = z
		bD = N
		goto k
	}
	bv = x
	bw = y
	bx = z
	goto l
J:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	bv = ax
	bw = ay
	bx = az
	goto l
d:
	goto J
x:
	aL = (aJ - e) >> 1
	ai = g - t
	if aL < ai {
		goto K
	}
	Q = ai
L:
	if Q <= 0 {
		R = t
		S = e
		T = j
		U = Q
		goto e
	}
	A = t
	u = e
	B = j
	C = Q
M:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if 0 <= base.I32_extend8_s(D-80) {
		goto N
	}
	if 32 < uint32(D) {
		R = A
		S = u
		T = B
		U = C
		goto e
	}
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(D)
	if D != 32 {
		goto O
	}
	aM = B
P:
	ak = aM
Q:
	al = 1
	aN = A + al
	aO = u + 2
	if al < C {
		A = aN
		u = aO
		B = ak
		C = C - al
		goto M
	}
	R = aN
	S = aO
	T = ak
	U = 0
e:
	aT = 0
	aU = R
	aV = S
	aW = T
	aX = af
	l = U
	n = P
	aY = ai
	aZ = ah
	goto E
K:
	Q = aL
	goto L
N:
	aj = D + B - 144
	if 12287 < aj {
		R = A
		S = u
		T = B
		U = C
		goto e
	}
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(aj)
	ak = aj&-128 | 64
	goto Q
O:
	aM = 64
	goto P
D:
	ax = k + 1
	ay = e
	az = aR
	goto d
C:
	ax = k + 1
	ay = e
	az = aP
	goto d
z:
	bJ = int32(*(*int8)(unsafe.Add(a, uint32(W)+uint32(_consts[163]))))
	X = bJ
	goto A
B:
	Y = X * 243
	goto h
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	by = bq
	bz = br
	bA = bs
	bB = l
	bC = n
	bD = o
	goto k
F:
	if uint32(g) <= uint32(E) {
		x = E
		y = Z
		K = aa
		L = l
		z = n
		N = o
		goto a
	}
	F = E
	b = Z
	p = aa
R:
	if uint32(O) <= uint32(b) {
		bq = F
		br = b
		bs = p
		goto m
	}
	h = F + 1
	q = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if base.I32_extend8_s(q-80) < 0 {
		goto S
	}
	a6 = q
	ar = h
	a7 = p
	a8 = p - 144
T:
	I = a8 + a6&255
	if 12287 < I {
		goto U
	}
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(I)
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ae = 0
	t = ar
	e = b + 2
	j = I&-128 | 64
	af = I
	ag = l
	P = n
	ah = f
	aJ = bK
	goto g
V:
	x = ad
	y = bn
	K = av
	L = l
	z = n
	N = o
	goto a
n:
	bm = bk & 255
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(bm)
	if bm != 32 {
		goto W
	}
	av = bl
X:
	bn = b + 2
	if uint32(ad) < uint32(g) {
		F = ad
		b = bn
		p = av
		goto R
	}
	goto V
o:
	aq = 1
	E = bg
	Z = b
	aa = bh
	d = bi
	o = bj
	f = b
	goto i
p:
	ba = as & 255
	if 143 < uint32(ba) {
		goto Y
	}
	bb = -19504
Z:
	bc = ba*243 + bb
	bd = a9 + 2
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if 33 <= uint32(ac) {
		goto aa
	}
	bL = int32(*(*int8)(unsafe.Add(a, uint32(ac)+uint32(_consts[163]))))
	if int64(1)<<(uint(base.I64_extend_i32_u(ac))%64)&4496359297 != 0 {
		goto q
	}
	be = bL
ab:
	bf = at + bc + be
	if 1114112 <= uint32(bf) {
		goto q
	}
	bg = bd
	bh = at
	bi = bf
	bj = bc
	goto o
S:
	a0 = q & 255
	if uint32(a0) < 33 {
		goto ac
	}
	if 213 < uint32((q-37)&255) {
		goto r
	}
	if uint32(g) <= uint32(h) {
		goto r
	}
	as = q
	a9 = F
	at = p
	au = h
	goto p
ac:
	bk = q
	ad = h
	bl = p
	goto n
r:
	if a0 != 255 {
		goto ad
	}
	v = 64
	if uint32(g) <= uint32(h) {
		goto ae
	}
	i = h
af:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if 0 <= base.I32_extend8_s(r-80) {
		goto ag
	}
	a1 = r & 255
	if uint32(a1) <= 32 {
		goto ah
	}
	ab = i + 1
	if 213 < uint32((r-37)&255) {
		goto s
	}
	if uint32(g) <= uint32(ab) {
		goto s
	}
	as = r
	a9 = i
	at = v
	au = i + 1
	goto p
ad:
	G = q
	a2 = p
	a3 = h
ai:
	*(*uint8)(unsafe.Add(a, uint32(aB))) = uint8(G)
	s = G & 255
	if 80 <= uint32(s) {
		goto aj
	}
	if 37 <= uint32(s) {
		goto ak
	}
	if G&255 == 33 {
		H = -14536567
		w = 3
		goto c
	}
	a4 = s*59049 - 2195326
al:
	H = a4
	w = 2
c:
	a5 = 1
	ae = a5
	t = a3
	e = b
	j = a2
	af = d
	ag = w
	P = a5
	ah = f
	aK = w | H<<2
	goto g
ae:
	x = h
	y = b
	K = v
	L = l
	z = n
	N = o
	goto a
am:
	G = r
	a2 = v
	a3 = i + 1
	goto ai
ag:
	a6 = r
	ar = i + 1
	a7 = v
	a8 = -80
	goto T
ah:
	bk = r
	ad = i + 1
	bl = v
	goto n
s:
	if a1 != 255 {
		goto am
	}
	if uint32(g) <= uint32(ab) {
		x = ab
		y = b
		K = v
		L = l
		z = n
		N = o
		goto a
	}
	i = ab
	goto af
aj:
	if uint32(s) <= 250 {
		goto an
	}
	if G&255 == 254 {
		H = 187660
		w = 3
		goto c
	}
	a4 = s*59049 - 14810786
	goto al
an:
	H = s*243 - 50480
	w = 1
	goto c
ak:
	H = s*243 - 19504
	w = 1
	goto c
U:
	bg = ar
	bh = a7
	bi = I
	bj = o
	goto o
Y:
	bb = -50480
	goto Z
q:
	*(*uint8)(unsafe.Add(a, uint32(c)+37)) = uint8(as)
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	*(*uint8)(unsafe.Add(a, uint32(c)+38)) = uint8(bM)
	ax = bd
	ay = b
	az = 2
	goto d
aa:
	be = ac - 13
	goto ab
W:
	av = 64
	goto X
H:
	bN = int32(uint32(d)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(bN)
	bo = d&1023 | -9216
	bp = f + 2
	if uint32(bp) < uint32(O) {
		goto ao
	}
	bO = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+65)) = uint8(bO)
	*(*uint16)(unsafe.Add(a, uint32(c)+116)) = uint16(bo)
	bq = E
	br = bp
	bs = aw
	goto m
G:
	if uint32(d) < 12448 {
		J = 12400
		goto b
	}
	if uint32(d-19968) < 20902 {
		J = 30481
		goto b
	}
	if 44031 < uint32(d) {
		J = 49617
		goto b
	}
	J = d&65408 | 64
	goto b
ao:
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(bo)
	bt = f + 4
	bu = aw
	goto I
}
func Fn26873(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var O, b4, f, b5, aJ, aK, aL, aM, aN, aO, S, T, U, V, W, X int32
	var Y, Z, aa, ab, ac, ad, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int32
	var P, aZ, ae, af, ag, ah, ai, aj, ak, al, n, am, an, y, z, A int32
	var B, ao, a0, a1, a2, ap, a3, aq, a4, b6, b7, s, d, h, o, q int32
	var C, D, E, ar, a5, a6, a7, as, a8, at, a9, b8, b9, t, g, e int32
	var p, r, ba, bb, au, bc, Q, bd, be, ca, bf, bg, bh, b, cb, bi int32
	var bj, bk, c, av, bl, cc, bm, cd, ce, cf, F, G, bn, u, bo, k int32
	var bp, bq, aw, br, bs, bt, bu, cg, bv, ch, ci, ax, bw, bx, by, cj int32
	var bz, ck, cl, H, bA, i, bB, cm, bC, bD, bE, bF, bG, bH, ay, cn int32
	var bI, co, cp, az, bJ, aA, aB, bK, cq, bL, cr, cs, ct, I, J, bM int32
	var v, bN, l, bO, bP, aC, bQ, bR, bS, bT, cu, bU, cv, cw, aD, bV int32
	var bW, bX, cx, bY, cy, cz, K, bZ, j, b0, cA, aE, aF, aG, R, cB int32
	var b1, cC, cD, aH, b2, cE, cF, L, cG, cH, w, x, N, b3, aI int32
	_ = cb
	O = 0
	b4 = m.G0
	f = b4 - 192
	m.G0 = f
	b5 = *(*int32)(unsafe.Add(a, uint32(l7)))
	if O < b5 {
		aI = O
		goto m
	}
	if l5 != 0 {
		goto G
	}
H:
	if l3 != -1 {
		goto I
	}
	aK = 0
J:
	if l1 != -1 {
		goto K
	}
	aL = 0
L:
	aM = l4 & 4096
	aN = 8
	aO = 0
	S = aO
	T = aO
	U = l2
	V = l0
	W = aK
	X = aL
	Y = l2
	Z = l0
	aa = l2
	ab = l0
	ac = O
	ad = O
n:
	aP = S
	aQ = T
	aR = U
	aS = -1
	aT = V
	aU = W
	aV = X
	aW = Y
	aX = Z
	aY = aa
	P = ac
	aZ = ad
M:
	ae = aP
	af = aQ
	ag = aR
	ah = aS
	ai = -1
	aj = aT
	ak = aU
	al = aV
	n = aW
	am = aX
	an = aY
	y = aZ
N:
	if 0 <= ai {
		s = ae
		d = ai
		h = aj
		o = al
		q = am
		goto o
	}
	z = ae
	A = aj
	B = al
	ao = am
O:
	if A != B {
		goto P
	}
Q:
	if z != 0 {
		goto R
	}
	s = 0
	d = -1
	h = A
	o = B
	q = ao
o:
	if 0 <= ah {
		t = af
		g = ag
		e = ah
		p = ak
		r = an
		goto p
	}
	C = af
	D = ag
	E = ak
	ar = an
S:
	if D != E {
		goto T
	}
U:
	if C != 0 {
		goto V
	}
	t = 0
	g = D
	e = -1
	p = E
	r = ar
p:
	if e == d {
		goto W
	}
	if d < 0 {
		N = -1
		goto f
	}
	if e < 0 {
		N = 1
		goto f
	}
	ca = base.B2i32(d&2147481600 != 55296)
	if d&2147481600 != 55296 {
		b = d
		goto c
	}
	if d&1024 == 0 {
		goto X
	}
	bg = h - 4
	if uint32(bg) < uint32(q) {
		b = d
		goto c
	}
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(bg))))
	if bh&64512 != 55296 {
		b = d
		goto c
	}
	b = d + bh<<10 - 56613888
c:
	cb = base.B2i32(e&2147481600 != 55296)
	if e&2147481600 != 55296 {
		c = e
		goto d
	}
	if e&1024 == 0 {
		goto Y
	}
	bj = g - 4
	if uint32(bj) < uint32(r) {
		c = e
		goto d
	}
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(bj))))
	if bk&64512 != 55296 {
		c = e
		goto d
	}
	c = e + bk<<10 - 56613888
d:
	if s != 0 {
		goto q
	}
	av = f + 188
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(av))) = bl
	if uint32(b) <= 55295 {
		goto Z
	}
	if uint32(b) <= 65535 {
		goto aa
	}
	if 1114111 < uint32(b) {
		F = 3596
		goto g
	}
	if 919551 < uint32(b) {
		F = 13540
		goto g
	}
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[164]))))
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&126+ce<<1)+uint32(_consts[165]))))
	F = b&31 + cf<<2
g:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[165]))))
	if G&8 == 0 {
		goto ab
	}
	bn = int32(uint32(G)>>3) & 8190
	u = bn + 24075186
	bo = int32(*(*int16)(unsafe.Add(a, uint32(bn)+uint32(_consts[166]))))
	k = bo & 65535
	if bo < 0 {
		goto ac
	}
	if k&128 == 0 {
		goto h
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(k&127)+uint32(_consts[167]))))
	bq = 2
	if k&256 != 0 {
		goto ad
	}
	aw = u + bp<<1
ae:
	br = int32(*(*uint16)(unsafe.Add(a, uint32(aw))))
	bs = int32(uint32(br)>>4) & 15
	if bs == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aw + br&15<<1 + 2
	i = bs
a:
	if i < 0 {
		goto q
	}
	if ca == 0 {
		goto af
	}
	bC = g
	bD = e
	bE = n
ag:
	bF = bC
	bG = bD
	bH = bE
	ay = h
ah:
	*(*int32)(unsafe.Add(a, uint32(f)+168)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+164)) = ay
	*(*int32)(unsafe.Add(a, uint32(f)+160)) = q
	if uint32(i) <= 31 {
		goto ai
	}
	if uint32(i) <= 65535 {
		goto aj
	}
	co = i&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(f)+66)) = uint16(co)
	cp = int32(uint32(i)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(f)+64)) = uint16(cp)
	az = 2
r:
	bJ = 1
	aA = f - -64
	aP = bJ
	aQ = t
	aR = bF
	aS = bG
	aT = aA
	aU = p
	aV = aA + az<<(uint(bJ)%32)
	aW = bH
	aX = aA
	aY = r
	P = ay
	aZ = y
	goto M
m:
	m.G0 = f + 192
	return aI
G:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(l5))) = aJ
	*(*int32)(unsafe.Add(a, uint32(l6))) = aJ
	goto H
I:
	aK = l2 + l3<<1
	goto J
K:
	aL = l0 + l1<<1
	goto L
f:
	if l5 == 0 {
		aI = N
		goto m
	}
	b3 = 1
	*(*int32)(unsafe.Add(a, uint32(l5))) = (ab - l0) >> (uint(b3) % 32)
	*(*int32)(unsafe.Add(a, uint32(l6))) = (n - l2) >> (uint(b3) % 32)
	aI = N
	goto m
ak:
	if l4&32768 == 0 {
		w = e
		x = d
		goto e
	}
	if uint32(d) < 55296 {
		w = e
		x = d
		goto e
	}
	if uint32(e) < 55296 {
		w = e
		x = d
		goto e
	}
	if 56319 < uint32(d) {
		goto s
	}
	if h == o {
		goto s
	}
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if cE&64512 == 56320 {
		L = d
		goto t
	}
s:
	if d&2147482624 != 56320 {
		goto u
	}
	if q == h-2 {
		goto u
	}
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(h-4))))
	if cF&64512 == 55296 {
		L = d
		goto t
	}
u:
	L = d - 10240
t:
	if 56319 < uint32(e) {
		goto v
	}
	if g == p {
		goto v
	}
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if cG&64512 == 56320 {
		w = e
		x = L
		goto e
	}
v:
	if e&2147482624 != 56320 {
		goto w
	}
	if r == g-2 {
		goto w
	}
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(g-4))))
	if cH&64512 == 55296 {
		w = e
		x = L
		goto e
	}
w:
	w = e - 10240
	x = L
e:
	N = x - w
	goto f
al:
	s = z
	d = a0
	h = A + 2
	o = B
	q = ao
	goto o
x:
	goto al
P:
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	if a0 != 0 {
		goto x
	}
	a1 = 0
	if base.B2i32(aM == a1)&base.B2i32(B != a1) != 0 {
		goto x
	}
	goto Q
R:
	a2 = z
	ap = f + 160 | aN + z*12
am:
	a3 = a2 - 1
	aq = ap - 12
	a4 = *(*int32)(unsafe.Add(a, uint32(ap-20)))
	if a4 == 0 {
		a2 = a3
		ap = aq
		goto am
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aq-4)))
	b7 = *(*int32)(unsafe.Add(a, uint32(aq)))
	z = a3
	A = b6
	B = b7
	ao = a4
	goto O
an:
	t = C
	g = D + 2
	e = a5
	p = E
	r = ar
	goto p
y:
	goto an
T:
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	if a5 != 0 {
		goto y
	}
	a6 = 0
	if base.B2i32(aM == a6)&base.B2i32(E != a6) != 0 {
		goto y
	}
	goto U
V:
	a7 = C
	as = f + 128 | aN + C*12
ao:
	a8 = a7 - 1
	at = as - 12
	a9 = *(*int32)(unsafe.Add(a, uint32(as-20)))
	if a9 == 0 {
		a7 = a8
		as = at
		goto ao
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(at-4)))
	b9 = *(*int32)(unsafe.Add(a, uint32(at)))
	C = a8
	D = b8
	E = b9
	ar = a9
	goto S
W:
	ba = 0
	if d < ba {
		N = ba
		goto f
	}
	if h == o {
		goto ap
	}
	bb = 0
aq:
	if s != 0 {
		goto ar
	}
	au = h
as:
	if au == 0 {
		S = s
		T = t
		U = g
		V = h
		W = p
		X = o
		Y = n
		Z = q
		aa = r
		ac = P
		ad = y
		goto n
	}
	if g == p {
		goto at
	}
	bc = 0
au:
	if t != 0 {
		goto av
	}
	Q = g
aw:
	if Q != 0 {
		goto ax
	}
	bd = ab
ay:
	if Q != 0 {
		goto az
	}
	be = n
aA:
	S = s
	T = t
	U = g
	V = h
	W = p
	X = o
	Y = be
	Z = q
	aa = r
	ab = bd
	ac = P
	ad = y
	goto n
ap:
	bb = P
	goto aq
ar:
	au = bb
	goto as
at:
	bc = y
	goto au
av:
	Q = bc
	goto aw
ax:
	bd = au
	goto ay
az:
	be = Q
	goto aA
X:
	if h == o {
		b = d
		goto c
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if bf&64512 != 56320 {
		b = d
		goto c
	}
	b = d<<10 + bf - 56613888
	goto c
Y:
	if g == p {
		c = e
		goto d
	}
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if bi&64512 != 56320 {
		c = e
		goto d
	}
	c = e<<10 + bi - 56613888
	goto d
q:
	if t != 0 {
		goto z
	}
	aB = f + 188
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(aB))) = bK
	if uint32(c) <= 55295 {
		goto aB
	}
	if uint32(c) <= 65535 {
		goto aC
	}
	if 1114111 < uint32(c) {
		I = 3596
		goto i
	}
	if 919551 < uint32(c) {
		I = 13540
		goto i
	}
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[164]))))
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&126+cs<<1)+uint32(_consts[165]))))
	I = c&31 + ct<<2
i:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(I<<1)+uint32(_consts[165]))))
	if J&8 == 0 {
		goto aD
	}
	bM = int32(uint32(J)>>3) & 8190
	v = bM + 24075186
	bN = int32(*(*int16)(unsafe.Add(a, uint32(bM)+uint32(_consts[166]))))
	l = bN & 65535
	if bN < 0 {
		goto aE
	}
	if l&128 == 0 {
		goto j
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l&127)+uint32(_consts[167]))))
	bP = 2
	if l&256 != 0 {
		goto aF
	}
	aC = v + bO<<1
aG:
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(aC))))
	bR = int32(uint32(bQ)>>4) & 15
	if bR == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC + bQ&15<<1 + 2
	j = bR
b:
	if j < 0 {
		goto z
	}
	if e&2147481600 != 55296 {
		aE = d
		aF = h
		aG = n
		R = g
		goto A
	}
	if e&1024 == 0 {
		aE = d
		aF = h
		aG = n
		R = g + 2
		goto A
	}
	b0 = 2
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(h-4))))
	aE = cA
	aF = h - b0
	aG = n - b0
	R = g
A:
	*(*int32)(unsafe.Add(a, uint32(f)+136)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+132)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+128)) = r
	if uint32(j) <= 31 {
		goto aH
	}
	if uint32(j) <= 65535 {
		goto aI
	}
	cC = j&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(cC)
	cD = int32(uint32(j)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(cD)
	aH = 2
B:
	b2 = 1
	ae = s
	af = b2
	ag = f
	ah = -1
	ai = aE
	aj = aF
	ak = f + aH<<(uint(b2)%32)
	al = o
	n = aG
	am = q
	an = f
	y = R
	goto N
aJ:
	i = b ^ -1
	goto a
k:
	if H == b {
		goto aK
	}
	bA = bl
aL:
	i = bA ^ H
	goto a
Z:
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454)+uint32(_consts[165]))))
	F = b&31 + cc<<2
	goto g
aa:
	if uint32(b) < 56320 {
		goto aM
	}
	bm = 0
aN:
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454+bm)+uint32(_consts[165]))))
	F = b&31 + cd<<2
	goto g
aM:
	bm = 640
	goto aN
ab:
	if G&2 == 0 {
		H = b
		goto k
	}
	H = b + base.I32_extend16_s(G)>>7
	goto k
h:
	if k&512 != 0 {
		goto aO
	}
	if G&2 == 0 {
		goto C
	}
	if k&16 == 0 {
		goto C
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(k&15)+uint32(_consts[167]))))
	bu = 0
	if k&256 == bu {
		goto aP
	}
	bv = u + bt<<2
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(bv))))
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(bv)+2)))
	ax = ch<<16 | ci
aQ:
	if k&1024 != 0 {
		goto aR
	}
	bw = ax
aS:
	i = bw + b
	goto a
ac:
	if l4&7 == 0 {
		goto aT
	}
	if b == 73 {
		goto aU
	}
	if b != 304 {
		goto h
	}
	i = 105
	goto a
aT:
	if b == 73 {
		goto aV
	}
	if b != 304 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = 24073536
	i = 2
	goto a
aV:
	i = 105
	goto a
aU:
	i = 305
	goto a
ad:
	aw = u + bp<<(uint(bq)%32) + bq
	goto ae
aO:
	i = b ^ -1
	goto a
C:
	if k&2 != 0 {
		goto aW
	}
	if k&1 == 0 {
		goto aJ
	}
	bx = 0
aX:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(int32(-1)<<(uint(bx)%32))^int64(int32(-1)))&k)+uint32(_consts[167]))))
	if k&256 == 0 {
		goto aY
	}
	bz = u + by<<2
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(bz))))
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(bz)+2)))
	H = ck<<16 | cl
	goto k
aP:
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(u+bt<<1))))
	ax = cg
	goto aQ
aR:
	bw = bu - ax
	goto aS
aW:
	bx = 1
	goto aX
aY:
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(u+by<<1))))
	H = cj
	goto k
aK:
	bA = -1
	goto aL
af:
	if d&1024 == 0 {
		bF = g
		bG = e
		bH = n
		ay = h + 2
		goto ah
	}
	bB = 2
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(g-4))))
	bC = g - bB
	bD = cm
	bE = n - bB
	goto ag
ai:
	cn = *(*int32)(unsafe.Add(a, uint32(f)+188))
	if i <= 0 {
		goto D
	}
	bI = i << 1
	if bI == 0 {
		goto D
	}
	base.MemoryCopy(m, f - -64, cn, bI)
D:
	az = i
	goto r
aj:
	*(*uint16)(unsafe.Add(a, uint32(f)+64)) = uint16(i)
	az = 1
	goto r
z:
	goto ak
aZ:
	j = c ^ -1
	goto b
l:
	if K == c {
		goto a0
	}
	bZ = bK
a1:
	j = bZ ^ K
	goto b
aB:
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[165]))))
	I = c&31 + cq<<2
	goto i
aC:
	if uint32(c) < 56320 {
		goto a2
	}
	bL = 0
a3:
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454+bL)+uint32(_consts[165]))))
	I = c&31 + cr<<2
	goto i
a2:
	bL = 640
	goto a3
aD:
	if J&2 == 0 {
		K = c
		goto l
	}
	K = c + base.I32_extend16_s(J)>>7
	goto l
j:
	if l&512 != 0 {
		goto a4
	}
	if J&2 == 0 {
		goto E
	}
	if l&16 == 0 {
		goto E
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l&15)+uint32(_consts[167]))))
	bT = 0
	if l&256 == bT {
		goto a5
	}
	bU = v + bS<<2
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(bU))))
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(bU)+2)))
	aD = cv<<16 | cw
a6:
	if l&1024 != 0 {
		goto a7
	}
	bV = aD
a8:
	j = bV + c
	goto b
aE:
	if l4&7 == 0 {
		goto a9
	}
	if c == 73 {
		goto ba
	}
	if c != 304 {
		goto j
	}
	j = 105
	goto b
a9:
	if c == 73 {
		goto bb
	}
	if c != 304 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = 24073536
	j = 2
	goto b
bb:
	j = 105
	goto b
ba:
	j = 305
	goto b
aF:
	aC = v + bO<<(uint(bP)%32) + bP
	goto aG
a4:
	j = c ^ -1
	goto b
E:
	if l&2 != 0 {
		goto bc
	}
	if l&1 == 0 {
		goto aZ
	}
	bW = 0
bd:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(int32(-1)<<(uint(bW)%32))^int64(int32(-1)))&l)+uint32(_consts[167]))))
	if l&256 == 0 {
		goto be
	}
	bY = v + bX<<2
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(bY))))
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(bY)+2)))
	K = cy<<16 | cz
	goto l
a5:
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(v+bS<<1))))
	aD = cu
	goto a6
a7:
	bV = bT - aD
	goto a8
bc:
	bW = 1
	goto bd
be:
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(v+bX<<1))))
	K = cx
	goto l
a0:
	bZ = -1
	goto a1
aH:
	cB = *(*int32)(unsafe.Add(a, uint32(f)+188))
	if j <= 0 {
		goto F
	}
	b1 = j << 1
	if b1 == 0 {
		goto F
	}
	base.MemoryCopy(m, f, cB, b1)
F:
	aH = j
	goto B
aI:
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(j)
	aH = 1
	goto B
}
